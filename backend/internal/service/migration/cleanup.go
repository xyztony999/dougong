package migration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
	storemig "github.com/dougong/dougong/backend/internal/store/migration"
)

// cleanup.go 实现宝塔残留清理（S-95；api-migration.md §4.4）：
//   - cleanup/preview：可清理对象 + 受保护对象 + 未迁移依赖检测 + 确认短语 + 隔离目录可用性；
//   - cleanup/apply：确认短语服务端校验（MIG_017）+ 清理项校验（MIG_018）+ 依赖阻断
//     （MIG_016）+ 隔离目录（MIG_025）→ 创建 cleanup 任务；
//   - cleanup/restore：清单一致性 + sha256 校验（MIG_020）+ 原路径冲突预检（MIG_021）
//     → 创建 cleanup_restore 任务。默认保留、移动而非删除、不触碰在用服务与数据。

// cleanupTarget 是清理预览项的 worker 侧描述（不落库；worker 实时复算）。
type cleanupTarget struct {
	Item     CleanupItem
	Kind     string
	Path     string
	Service  string
	IsBTCron bool
}

// cleanupPlan 是一次清理预览计算的完整结果。
type cleanupPlan struct {
	Data     CleanupPreviewData
	Targets  map[string]cleanupTarget
	Scan     *scanResult
	PanelDir string
	InitPath string
}

// buildCleanupPlan 实时计算清理预览（preview 与 apply 共用；apply 实时复算校验）。
func (s *Service) buildCleanupPlan(ctx context.Context) (*cleanupPlan, error) {
	sc, err := s.scanSource(ctx)
	if err != nil {
		return nil, errcode.ErrMigScanFailed.WithData(map[string]string{"reason": err.Error()})
	}
	btRoot := s.btRootDir()
	panelDir := cleanJoin(btRoot, "panel")
	initPath := ""
	if fileExistsInFS(s.fs, btInitScriptPath) {
		initPath = btInitScriptPath
	}

	// 受保护对象：常量服务/数据目录 + 站点根目录动态保护（取自扫描实况）。
	protected := make([]CleanupProtectedItem, 0, len(ProtectedCleanupPaths)+4)
	seenProtected := map[string]bool{}
	for _, p := range ProtectedCleanupPaths {
		kind := "service_dir"
		if strings.HasSuffix(p, "/data") || strings.HasSuffix(p, "/mongodb") {
			kind = "data_dir"
		}
		if seenProtected[p] {
			continue
		}
		seenProtected[p] = true
		protected = append(protected, CleanupProtectedItem{
			Kind: kind, Path: p, Reason: "已被接管在用的服务或数据目录，永不清理",
		})
	}
	for _, it := range sc.Items {
		if it.Kind != "site" {
			continue
		}
		d, ok := it.Detail.(*SiteDetail)
		if !ok || d.RootPath == nil || *d.RootPath == "" {
			continue
		}
		root := filepath.Clean(*d.RootPath)
		if seenProtected[root] || isProtectedCleanupPath(root) {
			continue
		}
		seenProtected[root] = true
		protected = append(protected, CleanupProtectedItem{
			Kind: "site_root", Path: root, Reason: "站点根目录，永不清理",
		})
	}

	// 未迁移依赖检测（存在未迁移依赖时阻断清理；读取失败保守阻断）。
	findings := make([]CleanupFinding, 0)
	if !sc.FactsOK {
		findings = append(findings, CleanupFinding{
			Kind: "read_failed", Name: "面板既有登记实况",
			Reason: "读取面板既有登记实况失败，保守阻断清理",
		})
	}
	for _, it := range sc.Items {
		if it.Processed {
			continue
		}
		switch it.Kind {
		case "env_service":
			findings = append(findings, CleanupFinding{
				Kind: "external_env", Name: it.Name,
				Reason: "外部（宝塔装）环境 " + it.Name + " 仍在使用，清理前请先完成迁移或标准版切换",
			})
		case "site":
			findings = append(findings, CleanupFinding{
				Kind: "site_config_ref", Name: it.Name,
				Reason: "站点 " + it.Name + " 尚未纳管，清理面板目录前请先完成迁移",
			})
		case "cert":
			d, ok := it.Detail.(*CertDetail)
			if ok && d.RenewalScriptPath != nil {
				findings = append(findings, CleanupFinding{
					Kind: "cert_renewal_ref", Name: it.Name,
					Reason: "证书 " + it.Name + " 仍引用宝塔自动续期脚本，清理前请人工确认续期方式",
				})
			}
		case "cron_job":
			d, ok := it.Detail.(*CronJobDetail)
			if ok && d.DependsOnPanelPath {
				findings = append(findings, CleanupFinding{
					Kind: "cron_ref", Name: it.Name,
					Reason: "计划任务 " + it.Name + " 引用宝塔路径，清理前请先完成迁移或改为斗拱路径",
				})
			}
		case "node_project":
			findings = append(findings, CleanupFinding{
				Kind: "node_project_ref", Name: it.Name,
				Reason: "Node 项目 " + it.Name + " 尚未接管，清理前请先完成迁移",
			})
		}
	}
	blocked := len(findings) > 0

	quarantineAvailable, quarantineReason := s.checkQuarantineAvailable()

	// 可清理对象：服务 / 开机自启 / 面板程序目录 / 面板级计划任务。
	items := make([]CleanupItem, 0, 6)
	targets := map[string]cleanupTarget{}
	servicePresent := s.btUnitPresent(ctx) || dirExistsInFS(s.fs, panelDir) || pathExists(s.fs, btInitScriptPath)
	if servicePresent {
		var pathPtr *string
		var sizePtr *int64
		if initPath != "" {
			p := initPath
			pathPtr = &p
			if info, err := s.fs.Lstat(initPath); err == nil {
				sz := info.Size()
				sizePtr = &sz
			}
		}
		svc := btServiceUnit
		it := CleanupItem{
			ItemID: "cleanup:service:" + btServiceUnit, Kind: CleanupKindService,
			Name: "宝塔面板服务", Path: pathPtr, Service: &svc, SizeBytes: sizePtr,
			Description: "停用宝塔面板服务并移除开机自启（保留原文件可恢复）",
			Cleanable:   true,
		}
		items = append(items, it)
		targets[it.ItemID] = cleanupTarget{Item: it, Kind: CleanupKindService, Path: initPath, Service: btServiceUnit}

		svc2 := btServiceUnit
		auto := CleanupItem{
			ItemID: "cleanup:autostart:" + btServiceUnit, Kind: CleanupKindAutostart,
			Name: "宝塔面板开机自启", Path: nil, Service: &svc2, SizeBytes: nil,
			Description: "移除宝塔面板服务的开机自启（不触碰在用业务服务）",
			Cleanable:   true,
		}
		items = append(items, auto)
		targets[auto.ItemID] = cleanupTarget{Item: auto, Kind: CleanupKindAutostart, Service: btServiceUnit}
	}
	if dirExistsInFS(s.fs, panelDir) {
		size := dirSize(s.fs, panelDir)
		p := panelDir
		sz := size
		it := CleanupItem{
			ItemID: "cleanup:directory:" + panelDir, Kind: CleanupKindDirectory,
			Name: "宝塔面板程序目录", Path: &p, Service: nil, SizeBytes: &sz,
			Description: "宝塔面板程序、配置与日志目录（移动至隔离目录，不删除）",
			Cleanable:   true,
		}
		items = append(items, it)
		targets[it.ItemID] = cleanupTarget{Item: it, Kind: CleanupKindDirectory, Path: panelDir}
	}
	for _, it := range sc.Items {
		if it.Kind != "cron_job" {
			continue
		}
		d, ok := it.Detail.(*CronJobDetail)
		if !ok {
			continue
		}
		if d.Origin != "panel_data" && !strings.Contains(d.Command, "/www/server/panel") {
			continue
		}
		itemID := "cleanup:cron:" + strings.TrimPrefix(it.ItemID, "cron_firewall:cron_job:")
		reason := "计划任务条目需人工确认后清理（不自动修改 crontab）"
		ci := CleanupItem{
			ItemID: itemID, Kind: CleanupKindCron, Name: "面板级计划任务：" + it.Name,
			Path: copyStrPtr(it.SourcePath), Service: nil, SizeBytes: nil,
			Description: "宝塔面板自身计划任务条目（需人工确认后清理）",
			Cleanable:   false, BlockReason: &reason,
		}
		items = append(items, ci)
		targets[itemID] = cleanupTarget{Item: ci, Kind: CleanupKindCron, Path: derefStr(ci.Path), IsBTCron: true}
	}
	sort.SliceStable(items, func(i, j int) bool { return cleanupKindRank(items[i].Kind) < cleanupKindRank(items[j].Kind) })

	if blocked {
		reason := "存在未迁移依赖，已阻断清理"
		for i := range items {
			if items[i].Cleanable {
				items[i].Cleanable = false
				items[i].BlockReason = &reason
			}
		}
		for id, t := range targets {
			t.Item = items[indexOfCleanupItem(items, id)]
			targets[id] = t
		}
	}

	data := CleanupPreviewData{
		Items:               items,
		ProtectedItems:      protected,
		DependencyCheck:     CleanupDependencyCheck{Blocked: blocked, Findings: findings},
		DefaultKeep:         true,
		ConfirmPhrase:       CleanupConfirmPhrase,
		QuarantineAvailable: quarantineAvailable,
		QuarantineReason:    quarantineReason,
		ScannedAt:           s.nowUTC().Format(time.RFC3339),
	}
	return &cleanupPlan{Data: data, Targets: targets, Scan: sc, PanelDir: panelDir, InitPath: initPath}, nil
}

func indexOfCleanupItem(items []CleanupItem, id string) int {
	for i := range items {
		if items[i].ItemID == id {
			return i
		}
	}
	return 0
}

func cleanupKindRank(kind string) int {
	switch kind {
	case CleanupKindService:
		return 1
	case CleanupKindAutostart:
		return 2
	case CleanupKindDirectory:
		return 3
	case CleanupKindCron:
		return 4
	}
	return 9
}

// checkQuarantineAvailable 校验隔离目录可用性（可写/路径合法/不位于受保护路径）。
func (s *Service) checkQuarantineAvailable() (bool, *string) {
	if strings.TrimSpace(s.dataDir) == "" {
		return false, strPtr("面板数据目录未配置，隔离目录不可用")
	}
	qroot := cleanJoin(s.dataDir, QuarantineRoot)
	for _, p := range ProtectedCleanupPaths {
		if pathInside(qroot, p) || qroot == p {
			return false, strPtr("隔离目录位于受保护路径：" + qroot)
		}
	}
	if err := s.fs.MkdirAll(qroot, 0o700); err != nil {
		return false, strPtr("隔离目录不可写：" + sanitizeErr(err))
	}
	probe := filepath.Join(qroot, fmt.Sprintf(".write-test-%d", s.nowUTC().UnixNano()))
	if err := s.fs.WriteFile(probe, []byte("ok"), 0o600); err != nil {
		return false, strPtr("隔离目录不可写：" + sanitizeErr(err))
	}
	_ = s.fs.Remove(probe)
	return true, nil
}

// pathInside 判断 path 是否位于 root 之下（含相等）。
func pathInside(path, root string) bool {
	p := filepath.Clean(path)
	r := filepath.Clean(root)
	if p == r {
		return true
	}
	sep := string(filepath.Separator)
	return strings.HasPrefix(p, r+sep)
}

// isProtectedCleanupPath 判断路径是否命中受保护清理路径常量（永不触碰）。
func isProtectedCleanupPath(path string) bool {
	for _, p := range ProtectedCleanupPaths {
		if pathInside(path, p) {
			return true
		}
	}
	return false
}

// dirSize 统计目录下普通文件大小合计（失败返回 0）。
func dirSize(fs FileOps, root string) int64 {
	var total int64
	var walk func(dir string)
	walk = func(dir string) {
		items, err := fs.ReadDir(dir)
		if err != nil {
			return
		}
		for _, it := range items {
			full := filepath.Join(dir, it.Name())
			if it.Type()&os.ModeSymlink != 0 {
				continue
			}
			if it.IsDir() {
				walk(full)
				continue
			}
			if it.Type().IsRegular() {
				if info, err := it.Info(); err == nil {
					total += info.Size()
				}
			}
		}
	}
	walk(root)
	return total
}

// CleanupPreview 实现 GET /migration/cleanup/preview。
func (s *Service) CleanupPreview(ctx context.Context) (*CleanupPreviewData, error) {
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	plan, err := s.buildCleanupPlan(ctx)
	if err != nil {
		return nil, err
	}
	return &plan.Data, nil
}

// CleanupApply 实现 POST /migration/cleanup/apply。
func (s *Service) CleanupApply(ctx context.Context, actor Actor, req CleanupApplyRequest) (*TaskCreated, error) {
	if len(req.ItemIDs) == 0 {
		return nil, invalidParam("itemIds 不能为空", "itemIds")
	}
	if len(req.ItemIDs) > MaxCleanupItems {
		return nil, invalidParam(fmt.Sprintf("itemIds 数量超过上限 %d", MaxCleanupItems), "itemIds")
	}
	ids := make([]string, 0, len(req.ItemIDs))
	seen := map[string]bool{}
	for _, raw := range req.ItemIDs {
		id := strings.TrimSpace(raw)
		if id == "" || len(id) > MaxItemIDLen {
			return nil, invalidParam("itemIds 含非法清理项标识", "itemIds")
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	if strings.TrimSpace(req.ConfirmText) == "" {
		return nil, invalidParam("confirmText 必填", "confirmText")
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	if err := s.rejectIfInFlight(ctx); err != nil {
		return nil, err
	}
	if req.ConfirmText != CleanupConfirmPhrase {
		return nil, errcode.ErrMigCleanupConfirmMismatch.WithData(map[string]string{
			"reason": "确认文本与服务端确认短语不一致",
		})
	}
	plan, err := s.buildCleanupPlan(ctx)
	if err != nil {
		return nil, err
	}
	if plan.Data.DependencyCheck.Blocked {
		return nil, errcode.ErrMigCleanupBlocked.WithData(map[string]any{
			"findings": plan.Data.DependencyCheck.Findings,
		})
	}
	if !plan.Data.QuarantineAvailable {
		return nil, errcode.ErrMigQuarantineUnavailable.WithData(map[string]string{
			"reason": derefStr(plan.Data.QuarantineReason),
		})
	}
	invalid := make([]CleanupItemRef, 0)
	selected := make([]cleanupTarget, 0, len(ids))
	for _, id := range ids {
		t, ok := plan.Targets[id]
		if !ok {
			invalid = append(invalid, CleanupItemRef{ItemID: id, Reason: "not_found"})
			continue
		}
		if !t.Item.Cleanable {
			invalid = append(invalid, CleanupItemRef{ItemID: id, Reason: "not_cleanable"})
			continue
		}
		selected = append(selected, t)
	}
	if len(invalid) > 0 {
		return nil, errcode.ErrMigCleanupItemInvalid.WithData(map[string]any{"items": invalid})
	}
	items := make([]TaskItem, 0, len(selected))
	for _, t := range selected {
		itemID := t.Item.ItemID
		kind := t.Item.Kind
		desc := t.Item.Description
		items = append(items, TaskItem{
			ItemID:     &itemID,
			Category:   nil,
			Kind:       &kind,
			Name:       t.Item.Name,
			SourcePath: copyStrPtr(t.Item.Path),
			Detail:     &desc,
		})
	}
	id, err := s.createTask(ctx, actor, taskCreateSpec{
		Action:      ActionCleanup,
		Items:       items,
		AuditAction: audit.ActionMigrationCleanupStarted,
		AuditDetail: func(taskID int64) map[string]any {
			return map[string]any{"taskId": taskID, "action": ActionCleanup, "itemCount": len(items)}
		},
	})
	if err != nil {
		return nil, err
	}
	return &TaskCreated{TaskID: id, Status: StatusPending}, nil
}

// CleanupRestore 实现 POST /migration/cleanup/restore。
func (s *Service) CleanupRestore(ctx context.Context, actor Actor, req CleanupRestoreRequest) (*FollowUpCreated, error) {
	if err := validatePositiveID(req.TaskID, "taskId"); err != nil {
		return nil, err
	}
	var wanted []string
	if req.ItemIDs != nil {
		if len(*req.ItemIDs) == 0 {
			return nil, invalidParam("itemIds 不能为空数组（缺省表示全部清理项）", "itemIds")
		}
		seen := map[string]bool{}
		for _, raw := range *req.ItemIDs {
			id := strings.TrimSpace(raw)
			if id == "" || len(id) > MaxItemIDLen {
				return nil, invalidParam("itemIds 含非法清理项标识", "itemIds")
			}
			if seen[id] {
				continue
			}
			seen[id] = true
			wanted = append(wanted, id)
		}
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	if err := s.rejectIfInFlight(ctx); err != nil {
		return nil, err
	}
	src, err := s.store.Task().GetByID(ctx, req.TaskID)
	if err != nil {
		if errors.Is(err, storemig.ErrNotFound) {
			return nil, errcode.ErrMigTaskNotFound.WithData(map[string]any{"taskId": req.TaskID})
		}
		return nil, fmt.Errorf("migration: get cleanup task: %w", err)
	}
	if src.Action != ActionCleanup {
		return nil, errcode.ErrMigTaskStateConflict.WithData(map[string]string{"reason": "仅 cleanup 任务支持恢复"})
	}
	if src.Status != StatusSucceeded && src.Status != StatusPartial {
		return nil, errcode.ErrMigTaskStateConflict.WithData(map[string]string{"reason": "仅成功或部分成功的清理任务支持恢复"})
	}
	if src.CleanupManifest == nil || src.CleanupManifest.QuarantineDir == "" || len(src.CleanupManifest.Entries) == 0 {
		return nil, errcode.ErrMigRestoreUnavailable.WithData(map[string]string{"reason": "清理清单缺失或为空"})
	}
	manifest := src.CleanupManifest
	// 隔离目录 manifest.json 存在/可读且与任务 cleanup_manifest 同内容（I-08/I-26）。
	manifestPath := filepath.Join(manifest.QuarantineDir, CleanupQuarantineManifestName)
	raw, rerr := s.fs.ReadFile(manifestPath)
	if rerr != nil {
		return nil, errcode.ErrMigRestoreUnavailable.WithData(map[string]string{
			"reason": "隔离目录清单不可读：" + sanitizeReason(rerr.Error()),
		})
	}
	var diskManifest CleanupManifest
	if jerr := json.Unmarshal(raw, &diskManifest); jerr != nil {
		return nil, errcode.ErrMigRestoreUnavailable.WithData(map[string]string{"reason": "隔离目录清单格式非法"})
	}
	if !manifestsEqual(manifest, &diskManifest) {
		return nil, errcode.ErrMigRestoreUnavailable.WithData(map[string]string{
			"reason": "隔离目录清单与任务清理清单不一致",
		})
	}
	// 选定恢复项（itemIds 缺省=全部）。
	selected := make([]CleanupManifestEntry, 0, len(manifest.Entries))
	if len(wanted) == 0 {
		selected = append(selected, manifest.Entries...)
	} else {
		byID := make(map[string]CleanupManifestEntry, len(manifest.Entries))
		for _, e := range manifest.Entries {
			byID[e.ItemID] = e
		}
		for _, id := range wanted {
			e, ok := byID[id]
			if !ok {
				return nil, errcode.ErrMigRestoreUnavailable.WithData(map[string]string{
					"reason": "itemId 不在清理清单：" + id,
				})
			}
			selected = append(selected, e)
		}
	}
	// 恢复前置：按清单重算隔离目录条目 sha256 校验（不符 → MIG_020） + 原路径冲突预检（MIG_021）。
	for _, e := range selected {
		if isVirtualAutostartEntry(e) || isServiceOnlyEntry(e) {
			continue
		}
		if e.QuarantinePath == "" {
			return nil, errcode.ErrMigRestoreUnavailable.WithData(map[string]string{
				"reason": "清理清单条目缺少隔离路径：" + e.ItemID,
			})
		}
		qpath := filepath.Join(manifest.QuarantineDir, filepath.FromSlash(e.QuarantinePath))
		if !pathExists(s.fs, qpath) {
			return nil, errcode.ErrMigRestoreUnavailable.WithData(map[string]string{
				"reason": "隔离目录条目缺失：" + e.ItemID,
			})
		}
		sha, _, derr := digestPath(s.fs, qpath, e.Kind)
		if derr != nil {
			return nil, errcode.ErrMigRestoreUnavailable.WithData(map[string]string{
				"reason": "隔离目录条目不可读：" + e.ItemID,
			})
		}
		if !strings.EqualFold(sha, e.Sha256) {
			return nil, errcode.ErrMigRestoreUnavailable.WithData(map[string]string{
				"reason": "隔离目录条目摘要与清单不符：" + e.ItemID,
			})
		}
		if isProtectedCleanupPath(e.OriginalPath) {
			return nil, errcode.ErrMigRestoreUnavailable.WithData(map[string]string{
				"reason": "清理清单条目位于受保护路径：" + e.OriginalPath,
			})
		}
		if pathExists(s.fs, e.OriginalPath) {
			return nil, errcode.ErrMigRestoreConflict.WithData(map[string]any{
				"reason": "原路径已存在，不覆盖：" + e.OriginalPath, "itemId": e.ItemID,
			})
		}
		parent := parentDir(e.OriginalPath)
		if parent == "" || !dirExistsInFS(s.fs, parent) {
			return nil, errcode.ErrMigRestoreConflict.WithData(map[string]any{
				"reason": "原路径父目录不存在：" + parent, "itemId": e.ItemID,
			})
		}
	}
	items := make([]TaskItem, 0, len(selected))
	for _, e := range selected {
		itemID := e.ItemID
		kind := e.Kind
		orig := e.OriginalPath
		items = append(items, TaskItem{
			ItemID:     &itemID,
			Category:   nil,
			Kind:       &kind,
			Name:       e.Name,
			SourcePath: strPtrOrNil(orig),
		})
	}
	srcID := src.ID
	newID, err := s.createTask(ctx, actor, taskCreateSpec{
		Action:        ActionCleanupRestore,
		RelatedTaskID: &srcID,
		Items:         items,
		AuditAction:   audit.ActionMigrationCleanupRestoreStarted,
		AuditDetail: func(taskID int64) map[string]any {
			return map[string]any{
				"taskId": taskID, "action": ActionCleanupRestore,
				"sourceTaskId": src.ID, "itemCount": len(items),
			}
		},
	})
	if err != nil {
		return nil, err
	}
	return &FollowUpCreated{TaskID: newID, SourceTaskID: src.ID, Status: StatusPending}, nil
}

// isVirtualAutostartEntry 判断是否为虚拟自启条目（无文件移动，仅恢复自启）。
func isVirtualAutostartEntry(e CleanupManifestEntry) bool {
	return strings.HasPrefix(e.OriginalPath, "systemd:")
}

// isServiceOnlyEntry 判断是否为纯服务条目（未移动 init 脚本，仅需恢复服务状态）。
func isServiceOnlyEntry(e CleanupManifestEntry) bool {
	return e.Kind == CleanupKindService && (e.OriginalPath == "" || e.QuarantinePath == "")
}

// manifestsEqual 比较任务清理清单与隔离目录 manifest.json 是否同内容（I-08/I-26）。
func manifestsEqual(a, b *CleanupManifest) bool {
	if a == nil || b == nil {
		return false
	}
	if a.QuarantineDir != b.QuarantineDir || a.CleanedAt != b.CleanedAt || a.Operator != b.Operator {
		return false
	}
	if len(a.Entries) != len(b.Entries) {
		return false
	}
	for i := range a.Entries {
		x, y := a.Entries[i], b.Entries[i]
		if x.ItemID != y.ItemID || x.Kind != y.Kind || x.Name != y.Name ||
			x.OriginalPath != y.OriginalPath || x.QuarantinePath != y.QuarantinePath ||
			x.SizeBytes != y.SizeBytes || !strings.EqualFold(x.Sha256, y.Sha256) {
			return false
		}
	}
	return true
}
