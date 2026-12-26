package migration

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/dougong/dougong/backend/internal/errcode"
	storemig "github.com/dougong/dougong/backend/internal/store/migration"
)

// worker_cleanup.go 是残留清理与恢复执行链（D-11/D-12；S-95）：
//   - cleanup：停用宝塔面板服务并移除自启 → 移动（非删除）面板程序/残留到隔离
//     目录 → 写 manifest.json（与 cleanup_manifest 同内容，含每项 sha256）→ 逐项
//     结果；受保护路径永不触碰（I-24）；隔离目录不自动删除（I-27）。
//   - cleanup_restore：按清理清单校验 sha256 并从隔离目录还原原路径 + 恢复自启
//     （是否启动服务尊重 serviceActiveBefore 并如实说明）；隔离目录保留。

func (s *Service) runCleanupWorker(ctx context.Context, task storemig.Task, ring *outputRing) finishSpec {
	plan, err := s.buildCleanupPlan(ctx)
	if err != nil {
		return finishSpec{
			status: StatusFailed, failedStage: "cleanup",
			errorText: taskErrorText(errcode.ErrMigCleanupFailed, err.Error()), errorCode: taskErrorCode(errcode.ErrMigCleanupFailed),
		}
	}
	qdir := s.quarantineDir(task.ID)
	qdirReady := true
	if mkErr := s.fs.MkdirAll(qdir, 0o700); mkErr != nil {
		qdirReady = false
		ring.append("[cleanup] 创建隔离目录失败: " + sanitizeReason(mkErr.Error()))
	}
	now := s.nowUTC().Format("2006-01-02T15:04:05Z07:00")
	results := make([]storemig.ItemResult, 0, len(task.Items))
	entries := make([]CleanupManifestEntry, 0, len(task.Items))
	usedNames := map[string]bool{}

	for _, ti := range task.Items {
		itemID := derefStr(ti.ItemID)
		name := ti.Name
		if itemID == "" {
			reason := "清理项缺少 itemId"
			results = append(results, itemResult(ti.ItemID, ti.Category, ti.Kind, name, ResultFailed, &reason, nil))
			continue
		}
		if ctx.Err() != nil {
			reason := "任务执行超时"
			results = append(results, itemResult(ti.ItemID, ti.Category, ti.Kind, name, ResultFailed, &reason, nil))
			ring.append("[cleanup] " + name + ": failed（任务执行超时）")
			continue
		}
		if !qdirReady {
			reason := "隔离目录不可用"
			results = append(results, itemResult(ti.ItemID, ti.Category, ti.Kind, name, ResultFailed, &reason, nil))
			continue
		}
		target, ok := plan.Targets[itemID]
		if !ok {
			reason := "清理项已不存在或已清理（幂等跳过）"
			results = append(results, itemResult(ti.ItemID, ti.Category, ti.Kind, name, ResultSkipped, &reason, nil))
			ring.append("[cleanup] " + name + ": skipped（" + reason + "）")
			continue
		}
		if !target.Item.Cleanable {
			reason := defaultReason(derefStr(target.Item.BlockReason), "该项当前不可清理")
			results = append(results, itemResult(ti.ItemID, ti.Category, ti.Kind, target.Item.Name, ResultSkipped, &reason, nil))
			ring.append("[cleanup] " + target.Item.Name + ": skipped（" + reason + "）")
			continue
		}
		res, entry, why := s.cleanupOneTarget(ctx, task, qdir, target, usedNames)
		r := itemResult(ti.ItemID, ti.Category, ti.Kind, target.Item.Name, res, nil, nil)
		if why != "" {
			r.Reason = &why
		}
		if entry != nil {
			entries = append(entries, *entry)
		}
		results = append(results, r)
		ring.append(fmt.Sprintf("[cleanup] %s: %s%s", target.Item.Name, res, reasonSuffix(why)))
	}

	manifest := &storemig.CleanupManifest{
		QuarantineDir: qdir,
		Entries:       entries,
		CleanedAt:     now,
		Operator:      task.RequestedBy,
	}
	manifestWriteErr := ""
	if qdirReady && len(entries) > 0 {
		if werr := writeJSONFile(s.fs, filepath.Join(qdir, CleanupQuarantineManifestName), manifest); werr != nil {
			manifestWriteErr = "写入隔离目录清理清单失败: " + sanitizeReason(werr.Error())
			ring.append("[cleanup] " + manifestWriteErr)
		} else {
			ring.append("[cleanup] 清理清单已写入 " + filepath.Join(qdir, CleanupQuarantineManifestName))
		}
	}

	status, succ, fail, skip, _ := summarizeResults(results, false)
	if manifestWriteErr != "" {
		return finishSpec{
			status: StatusFailed, results: results, manifest: manifest, failedStage: "cleanup",
			errorText: taskErrorText(errcode.ErrMigCleanupFailed, manifestWriteErr), errorCode: taskErrorCode(errcode.ErrMigCleanupFailed),
		}
	}
	if len(results) == 0 {
		return finishSpec{
			status: StatusFailed, results: results, manifest: manifest, failedStage: "cleanup",
			errorText: taskErrorText(errcode.ErrMigCleanupFailed, "无可执行清理项"), errorCode: taskErrorCode(errcode.ErrMigCleanupFailed),
		}
	}
	if status == StatusSucceeded {
		return finishSpec{status: status, results: results, manifest: manifest}
	}
	reason := fmt.Sprintf("清理项未全部成功（成功 %d / 失败 %d / 跳过 %d）", succ, fail, skip)
	if fr := firstFailureReason(results, false); fr != "" {
		reason += "；首个失败原因: " + fr
	}
	return finishSpec{
		status: status, results: results, manifest: manifest, failedStage: "cleanup",
		errorText: taskErrorText(errcode.ErrMigCleanupFailed, reason), errorCode: taskErrorCode(errcode.ErrMigCleanupFailed),
	}
}

// cleanupOneTarget 执行单个清理项（服务停用/自启移除/目录移动）；返回结果、清单
// 条目（仅成功项）与原因。
func (s *Service) cleanupOneTarget(ctx context.Context, task storemig.Task, qdir string, target cleanupTarget, usedNames map[string]bool) (string, *CleanupManifestEntry, string) {
	now := s.nowUTC().Format("2006-01-02T15:04:05Z07:00")
	switch target.Kind {
	case CleanupKindService:
		var activeBefore, autostartBefore *bool
		if s.sysd != nil {
			if d, err := s.sysd.GetUnit(ctx, btServiceUnit); err == nil {
				a := d.ActiveState == "active"
				e := d.EnabledState == "enabled"
				activeBefore = &a
				autostartBefore = &e
			}
		}
		if s.sysd == nil {
			return ResultFailed, nil, "systemd 通道未装配"
		}
		job, err := s.sysd.StopUnit(ctx, btServiceUnit)
		if err != nil {
			return ResultFailed, nil, "停用宝塔面板服务失败: " + sanitizeErr(err)
		}
		if !job.Succeeded {
			return ResultFailed, nil, "停用宝塔面板服务失败: " + defaultReason(job.Reason, "systemd 作业未成功")
		}
		if err := s.sysd.DisableUnit(ctx, btServiceUnit); err != nil {
			return ResultFailed, nil, "移除宝塔面板开机自启失败: " + sanitizeErr(err)
		}
		entry := &CleanupManifestEntry{
			ItemID: target.Item.ItemID, Kind: CleanupKindService, Name: target.Item.Name,
			MovedAt: now, ServiceActiveBefore: activeBefore, AutostartEnabledBefore: autostartBefore,
			QuarantinePath: "", OriginalPath: "",
		}
		if target.Path != "" && pathExists(s.fs, target.Path) {
			sha, size, derr := digestPath(s.fs, target.Path, CleanupKindService)
			if derr != nil {
				return ResultFailed, nil, "计算服务脚本摘要失败: " + sanitizeReason(derr.Error())
			}
			qname := uniqueQuarantineName(usedNames, "bt-init")
			dst := filepath.Join(qdir, qname)
			if merr := movePath(s.fs, target.Path, dst, CleanupKindService); merr != nil {
				return ResultFailed, nil, "移动服务脚本失败: " + sanitizeReason(merr.Error())
			}
			entry.OriginalPath = target.Path
			entry.QuarantinePath = qname
			entry.SizeBytes = size
			entry.Sha256 = sha
		}
		return ResultSucceeded, entry, ""
	case CleanupKindAutostart:
		var autostartBefore *bool
		if s.sysd != nil {
			if d, err := s.sysd.GetUnit(ctx, btServiceUnit); err == nil {
				e := d.EnabledState == "enabled"
				autostartBefore = &e
			}
		}
		if s.sysd == nil {
			return ResultFailed, nil, "systemd 通道未装配"
		}
		if err := s.sysd.DisableUnit(ctx, btServiceUnit); err != nil {
			return ResultFailed, nil, "移除宝塔面板开机自启失败: " + sanitizeErr(err)
		}
		entry := &CleanupManifestEntry{
			ItemID: target.Item.ItemID, Kind: CleanupKindAutostart, Name: target.Item.Name,
			OriginalPath: btAutostartMarker, QuarantinePath: "",
			SizeBytes: 0, Sha256: emptySHA256, MovedAt: now,
			ServiceActiveBefore: nil, AutostartEnabledBefore: autostartBefore,
		}
		return ResultSucceeded, entry, ""
	case CleanupKindDirectory:
		src := target.Path
		if src == "" || !pathExists(s.fs, src) {
			return ResultSkipped, nil, "目录不存在（幂等跳过）"
		}
		if isProtectedCleanupPath(src) {
			return ResultFailed, nil, "目标位于受保护路径，拒绝清理"
		}
		sha, size, derr := digestPath(s.fs, src, CleanupKindDirectory)
		if derr != nil {
			return ResultFailed, nil, "计算目录摘要失败: " + sanitizeReason(derr.Error())
		}
		qname := uniqueQuarantineName(usedNames, baseName(src))
		dst := filepath.Join(qdir, qname)
		if merr := movePath(s.fs, src, dst, CleanupKindDirectory); merr != nil {
			return ResultFailed, nil, "移动残留目录失败: " + sanitizeReason(merr.Error())
		}
		entry := &CleanupManifestEntry{
			ItemID: target.Item.ItemID, Kind: CleanupKindDirectory, Name: target.Item.Name,
			OriginalPath: src, QuarantinePath: qname, SizeBytes: size, Sha256: sha, MovedAt: now,
		}
		return ResultSucceeded, entry, ""
	case CleanupKindCron:
		return ResultSkipped, nil, defaultReason(derefStr(target.Item.BlockReason), "计划任务条目需人工确认后清理")
	}
	return ResultFailed, nil, "未知清理对象类型: " + target.Kind
}

func uniqueQuarantineName(used map[string]bool, base string) string {
	if base == "" || base == "." || base == "/" || base == `\` {
		base = "item"
	}
	name := base
	for i := 2; used[name]; i++ {
		name = fmt.Sprintf("%s-%d", base, i)
	}
	used[name] = true
	return name
}

func (s *Service) runCleanupRestoreWorker(ctx context.Context, task storemig.Task, ring *outputRing) finishSpec {
	fail := func(reason string) finishSpec {
		ring.append("[cleanup-restore] " + reason)
		return finishSpec{
			status: StatusFailed, failedStage: "restore",
			errorText: taskErrorText(errcode.ErrMigRestoreFailed, reason), errorCode: taskErrorCode(errcode.ErrMigRestoreFailed),
		}
	}
	if task.RelatedTaskID == nil {
		return fail("恢复任务缺少清理任务引用")
	}
	src, err := s.store.Task().GetByID(ctx, *task.RelatedTaskID)
	if err != nil {
		return fail("原清理任务不存在")
	}
	manifest := src.CleanupManifest
	if manifest == nil || len(manifest.Entries) == 0 {
		return fail("清理清单缺失或为空")
	}
	byID := make(map[string]CleanupManifestEntry, len(manifest.Entries))
	for _, e := range manifest.Entries {
		byID[e.ItemID] = e
	}
	type restoreWork struct {
		taskItem TaskItem
		entry    CleanupManifestEntry
		hasEntry bool
	}
	works := make([]restoreWork, 0, len(manifest.Entries))
	if len(task.Items) > 0 {
		for _, ti := range task.Items {
			id := derefStr(ti.ItemID)
			e, ok := byID[id]
			works = append(works, restoreWork{taskItem: ti, entry: e, hasEntry: ok})
		}
	} else {
		for _, e := range manifest.Entries {
			works = append(works, restoreWork{entry: e, hasEntry: true})
		}
	}
	results := make([]storemig.ItemResult, 0, len(works))
	for _, w := range works {
		var itemIDPtr, kindPtr *string
		name := w.entry.Name
		if !w.hasEntry {
			itemIDPtr = copyStrPtr(w.taskItem.ItemID)
			kindPtr = copyStrPtr(w.taskItem.Kind)
			name = w.taskItem.Name
			reason := "清理清单中不存在该项"
			results = append(results, itemResult(itemIDPtr, w.taskItem.Category, kindPtr, name, ResultFailed, &reason, nil))
			ring.append("[cleanup-restore] " + name + ": failed（" + reason + "）")
			continue
		}
		id := w.entry.ItemID
		k := w.entry.Kind
		itemIDPtr, kindPtr = &id, &k
		if ctx.Err() != nil {
			reason := "任务执行超时"
			results = append(results, itemResult(itemIDPtr, nil, kindPtr, name, ResultFailed, &reason, nil))
			ring.append("[cleanup-restore] " + name + ": failed（任务执行超时）")
			continue
		}
		res, why := s.restoreOneEntry(ctx, manifest, w.entry, ring)
		r := itemResult(itemIDPtr, nil, kindPtr, name, res, nil, nil)
		if why != "" {
			r.Reason = &why
		}
		results = append(results, r)
		ring.append(fmt.Sprintf("[cleanup-restore] %s: %s%s", name, res, reasonSuffix(why)))
	}
	if len(results) == 0 {
		return fail("无可恢复项")
	}
	status, succ, failed, _, _ := summarizeResults(results, false)
	if status == StatusSucceeded {
		return finishSpec{status: status, results: results}
	}
	reason := fmt.Sprintf("恢复项未全部成功（成功 %d / 失败 %d）", succ, failed)
	if fr := firstFailureReason(results, false); fr != "" {
		reason += "；首个失败原因: " + fr
	}
	return finishSpec{
		status: status, results: results, failedStage: "restore",
		errorText: taskErrorText(errcode.ErrMigRestoreFailed, reason), errorCode: taskErrorCode(errcode.ErrMigRestoreFailed),
	}
}

// restoreOneEntry 还原单个清理清单条目（sha256 校验 + 移动回原路径 + 恢复自启/服务）。
func (s *Service) restoreOneEntry(ctx context.Context, manifest *storemig.CleanupManifest, e CleanupManifestEntry, ring *outputRing) (string, string) {
	// 虚拟自启条目：恢复开机自启（清理时已移除自启，恢复即重新启用）。
	if isVirtualAutostartEntry(e) {
		if s.sysd == nil {
			return ResultFailed, "systemd 通道未装配"
		}
		if err := s.sysd.EnableUnit(ctx, btServiceUnit); err != nil {
			return ResultFailed, "恢复宝塔面板开机自启失败: " + sanitizeErr(err)
		}
		return ResultSucceeded, ""
	}
	// 纯服务条目：无文件移动，仅恢复服务状态/自启。
	if isServiceOnlyEntry(e) {
		return s.restoreBTServiceFlags(ctx, e)
	}
	qpath := filepath.Join(manifest.QuarantineDir, filepath.FromSlash(e.QuarantinePath))
	if !pathExists(s.fs, qpath) {
		return ResultFailed, "隔离目录条目缺失: " + e.QuarantinePath
	}
	sha, _, derr := digestPath(s.fs, qpath, e.Kind)
	if derr != nil {
		return ResultFailed, "隔离目录条目不可读: " + sanitizeReason(derr.Error())
	}
	if !strings.EqualFold(sha, e.Sha256) {
		return ResultFailed, "隔离目录条目摘要与清单不符"
	}
	if pathExists(s.fs, e.OriginalPath) {
		return ResultFailed, "原路径已存在，不覆盖: " + e.OriginalPath
	}
	parent := parentDir(e.OriginalPath)
	if parent == "" || !dirExistsInFS(s.fs, parent) {
		return ResultFailed, "原路径父目录不存在: " + parent
	}
	if merr := movePath(s.fs, qpath, e.OriginalPath, e.Kind); merr != nil {
		return ResultFailed, "还原到原路径失败: " + sanitizeReason(merr.Error())
	}
	if e.Kind == CleanupKindService {
		if res, why := s.restoreBTServiceFlags(ctx, e); res != ResultSucceeded {
			return res, "文件已还原，但" + why
		}
	}
	return ResultSucceeded, ""
}

// restoreBTServiceFlags 按清理前记录恢复宝塔面板服务自启/运行态（如实说明）。
func (s *Service) restoreBTServiceFlags(ctx context.Context, e CleanupManifestEntry) (string, string) {
	wantEnable := e.AutostartEnabledBefore != nil && *e.AutostartEnabledBefore
	wantStart := e.ServiceActiveBefore != nil && *e.ServiceActiveBefore
	if !wantEnable && !wantStart {
		return ResultSucceeded, "清理前服务未启用自启/未运行，按原状态仅还原文件"
	}
	if s.sysd == nil {
		return ResultFailed, "systemd 通道未装配"
	}
	if wantEnable {
		if err := s.sysd.EnableUnit(ctx, btServiceUnit); err != nil {
			return ResultFailed, "恢复宝塔面板开机自启失败: " + sanitizeErr(err)
		}
	}
	if wantStart {
		job, err := s.sysd.StartUnit(ctx, btServiceUnit)
		if err != nil {
			return ResultFailed, "启动宝塔面板服务失败: " + sanitizeErr(err)
		}
		if !job.Succeeded {
			return ResultFailed, "启动宝塔面板服务失败: " + defaultReason(job.Reason, "systemd 作业未成功")
		}
	}
	return ResultSucceeded, ""
}
