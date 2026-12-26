package migration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// buildCleanBT 构造仅含宝塔面板自身残留的布局（无在用服务/站点/计划任务 → 依赖
// 检测不阻断），用于验证可清理对象/清单/隔离/恢复全链路。
func (e *testEnv) buildCleanBT() {
	e.writeBT("panel/main.py", "print('panel')\n")
	e.writeBT("panel/data/version.pl", "8.0.5\n")
	e.writeBT("panel/logs/panel.log", "boot log\n")
	e.sysd.setUnit("bt", "active", "enabled")
}

func findCleanupItem(items []CleanupItem, kind string) *CleanupItem {
	for i := range items {
		if items[i].Kind == kind {
			return &items[i]
		}
	}
	return nil
}

func TestCleanupPreviewClean(t *testing.T) {
	e := newTestEnv(t)
	e.buildCleanBT()
	pv, err := e.svc.CleanupPreview(ctxBG())
	mustOK(t, err)
	if pv.DefaultKeep != true || pv.ConfirmPhrase != CleanupConfirmPhrase || pv.QuarantineAvailable != true || pv.QuarantineReason != nil {
		t.Fatalf("preview meta = %+v", pv)
	}
	if pv.DependencyCheck.Blocked || len(pv.DependencyCheck.Findings) != 0 {
		t.Fatalf("dependency check = %+v", pv.DependencyCheck)
	}
	if len(pv.Items) != 3 {
		t.Fatalf("items = %+v", pv.Items)
	}
	if pv.Items[0].Kind != CleanupKindService || pv.Items[1].Kind != CleanupKindAutostart || pv.Items[2].Kind != CleanupKindDirectory {
		t.Fatalf("item order = %s,%s,%s", pv.Items[0].Kind, pv.Items[1].Kind, pv.Items[2].Kind)
	}
	for _, it := range pv.Items {
		if !it.Cleanable || it.BlockReason != nil || it.ItemID == "" || it.Description == "" {
			t.Fatalf("cleanable item = %+v", it)
		}
	}
	dirItem := pv.Items[2]
	if dirItem.Path == nil || *dirItem.Path != filepath.Join(e.btRoot, "panel") || dirItem.SizeBytes == nil || *dirItem.SizeBytes <= 0 {
		t.Fatalf("directory item = %+v", dirItem)
	}
	// 受保护对象清单（常量 + 无站点 → 5 项）。
	if len(pv.ProtectedItems) != len(ProtectedCleanupPaths) {
		t.Fatalf("protected items = %+v", pv.ProtectedItems)
	}
	for _, p := range pv.ProtectedItems {
		if p.Path == "" || p.Reason == "" || p.Kind == "" {
			t.Fatalf("protected item incomplete: %+v", p)
		}
	}
}

func TestCleanupBlockedByDependencies(t *testing.T) {
	e := newTestEnv(t, withCredReady())
	e.buildCleanBT()
	// 引入未迁移的宝塔装 nginx 与站点 → 依赖阻断。
	e.writeBT("nginx/sbin/nginx", "#!/bin/sh\n")
	e.writeBT("nginx/conf/nginx.conf", "events {}\n")
	e.writeBT("panel/vhost/nginx/site.example.com.conf", "server {\n  listen 80;\n  server_name site.example.com;\n  root /www/wwwroot/site;\n}\n")
	pv, err := e.svc.CleanupPreview(ctxBG())
	mustOK(t, err)
	if !pv.DependencyCheck.Blocked || len(pv.DependencyCheck.Findings) < 2 {
		t.Fatalf("dependency check = %+v", pv.DependencyCheck)
	}
	kinds := map[string]bool{}
	for _, f := range pv.DependencyCheck.Findings {
		kinds[f.Kind] = true
	}
	if !kinds["external_env"] || !kinds["site_config_ref"] {
		t.Fatalf("finding kinds = %+v", pv.DependencyCheck.Findings)
	}
	for _, it := range pv.Items {
		if it.Cleanable || it.BlockReason == nil || !strings.Contains(*it.BlockReason, "未迁移依赖") {
			t.Fatalf("blocked item = %+v", it)
		}
	}
	actor := Actor{Name: "admin", Source: SourceWeb}
	_, err = e.svc.CleanupApply(ctxBG(), actor, CleanupApplyRequest{ItemIDs: []string{"cleanup:service:bt"}, ConfirmText: CleanupConfirmPhrase})
	ec := wantMigErr(t, err, "MIG_016")
	if m, ok := ec.Data().(map[string]any); !ok {
		t.Fatalf("MIG_016 data = %#v", ec.Data())
	} else if f, ok := m["findings"].([]CleanupFinding); !ok || len(f) < 2 {
		t.Fatalf("MIG_016 findings = %#v", m["findings"])
	}
}

func TestCleanupApplyConfirmAndValidate(t *testing.T) {
	e := newTestEnv(t)
	e.buildCleanBT()
	actor := Actor{Name: "admin", Source: SourceWeb}
	// 确认短语不一致 → MIG_017（不执行任何动作、不暴露正确短语）。
	_, err := e.svc.CleanupApply(ctxBG(), actor, CleanupApplyRequest{ItemIDs: []string{"cleanup:service:bt"}, ConfirmText: "清理"})
	ec := wantMigErr(t, err, "MIG_017")
	if d, ok := ec.Data().(map[string]string); !ok || strings.Contains(d["reason"], CleanupConfirmPhrase) {
		t.Fatalf("MIG_017 data must not leak phrase: %#v", ec.Data())
	}
	// 参数校验。
	_, err = e.svc.CleanupApply(ctxBG(), actor, CleanupApplyRequest{ItemIDs: []string{}, ConfirmText: CleanupConfirmPhrase})
	wantMigErr(t, err, "MIG_001")
	_, err = e.svc.CleanupApply(ctxBG(), actor, CleanupApplyRequest{ItemIDs: make([]string, MaxCleanupItems+1), ConfirmText: CleanupConfirmPhrase})
	wantMigErr(t, err, "MIG_001")
	_, err = e.svc.CleanupApply(ctxBG(), actor, CleanupApplyRequest{ItemIDs: []string{"cleanup:service:bt"}, ConfirmText: "  "})
	wantMigErr(t, err, "MIG_001")
	// 清理项不存在 → MIG_018（data.items 列出原因）。
	_, err = e.svc.CleanupApply(ctxBG(), actor, CleanupApplyRequest{
		ItemIDs: []string{"cleanup:service:bt", "cleanup:directory:/nonexistent"}, ConfirmText: CleanupConfirmPhrase,
	})
	ec18 := wantMigErr(t, err, "MIG_018")
	if m, ok := ec18.Data().(map[string]any); !ok {
		t.Fatalf("MIG_018 data = %#v", ec18.Data())
	} else if refs, ok := m["items"].([]CleanupItemRef); !ok || len(refs) != 1 || refs[0].Reason != "not_found" {
		t.Fatalf("MIG_018 items = %#v", m["items"])
	}
	// 未创建任何任务。
	list, err := e.svc.TaskList(ctxBG(), "", "", "", "")
	mustOK(t, err)
	if list.Total != 0 {
		t.Fatalf("rejected cleanup must not create task: %+v", list)
	}
	// 隔离目录不可用 → MIG_025。
	e2 := newTestEnv(t, withFS(failFS{failMkdirContain: QuarantineRoot}))
	e2.buildCleanBT()
	pv, err := e2.svc.CleanupPreview(ctxBG())
	mustOK(t, err)
	if pv.QuarantineAvailable || pv.QuarantineReason == nil || *pv.QuarantineReason == "" {
		t.Fatalf("quarantine unavailable preview = %+v", pv)
	}
	_, err = e2.svc.CleanupApply(ctxBG(), actor, CleanupApplyRequest{ItemIDs: []string{"cleanup:service:bt"}, ConfirmText: CleanupConfirmPhrase})
	wantMigErr(t, err, "MIG_025")
}

func TestCleanupApplyRestoreFlow(t *testing.T) {
	e := newTestEnv(t)
	e.buildCleanBT()
	actor := Actor{Name: "admin", Source: SourceWeb}
	pv, err := e.svc.CleanupPreview(ctxBG())
	mustOK(t, err)
	ids := []string{}
	for _, it := range pv.Items {
		ids = append(ids, it.ItemID)
	}
	panelDir := filepath.Join(e.btRoot, "panel")
	origSha, origSize, _, err := treeDigest(OSFileOps{}, panelDir)
	mustOK(t, err)

	created, err := e.svc.CleanupApply(ctxBG(), actor, CleanupApplyRequest{ItemIDs: ids, ConfirmText: CleanupConfirmPhrase})
	mustOK(t, err)
	detail, err := e.svc.TaskDetailByID(ctxBG(), created.TaskID)
	mustOK(t, err)
	if detail.Status != StatusSucceeded || detail.Error != nil || detail.FailedStage != nil {
		t.Fatalf("cleanup detail = status=%s err=%v stage=%v", detail.Status, detail.Error, detail.FailedStage)
	}
	if len(detail.ItemResults) != 3 || detail.SucceededCount != 3 {
		t.Fatalf("cleanup results = %+v", detail.TaskSummary)
	}
	manifest := detail.CleanupManifest
	if manifest == nil || manifest.QuarantineDir != e.svc.quarantineDir(created.TaskID) || manifest.Operator != "admin" || manifest.CleanedAt == "" {
		t.Fatalf("cleanup manifest = %+v", manifest)
	}
	if len(manifest.Entries) != 3 {
		t.Fatalf("manifest entries = %+v", manifest.Entries)
	}
	// 服务/自启条目：无 init 脚本文件 → 仅记录服务前置状态；自启虚拟条目。
	svcEntry, autoEntry, dirEntry := manifest.Entries[0], manifest.Entries[1], manifest.Entries[2]
	if svcEntry.Kind != CleanupKindService || svcEntry.ServiceActiveBefore == nil || !*svcEntry.ServiceActiveBefore ||
		svcEntry.AutostartEnabledBefore == nil || !*svcEntry.AutostartEnabledBefore {
		t.Fatalf("service manifest entry = %+v", svcEntry)
	}
	if autoEntry.Kind != CleanupKindAutostart || autoEntry.OriginalPath != btAutostartMarker || autoEntry.AutostartEnabledBefore == nil || autoEntry.MovedAt == "" {
		t.Fatalf("autostart manifest entry = %+v", autoEntry)
	}
	if dirEntry.Kind != CleanupKindDirectory || dirEntry.OriginalPath != panelDir || dirEntry.QuarantinePath != "panel" ||
		dirEntry.Sha256 != origSha || dirEntry.SizeBytes != origSize || dirEntry.MovedAt == "" {
		t.Fatalf("directory manifest entry = %+v (want sha=%s size=%d)", dirEntry, origSha, origSize)
	}
	// 原目录已移入隔离目录（移动而非删除；源不存在、目标内容一致）。
	if _, err := os.Stat(panelDir); !os.IsNotExist(err) {
		t.Fatalf("original panel dir should be moved away: %v", err)
	}
	movedDir := filepath.Join(manifest.QuarantineDir, "panel")
	movedSha, _, _, err := treeDigest(OSFileOps{}, movedDir)
	mustOK(t, err)
	if movedSha != origSha {
		t.Fatalf("quarantine dir digest = %s, want %s", movedSha, origSha)
	}
	// manifest.json 与 cleanup_manifest 同内容。
	raw, err := os.ReadFile(filepath.Join(manifest.QuarantineDir, CleanupQuarantineManifestName))
	mustOK(t, err)
	var disk CleanupManifest
	if err := json.Unmarshal(raw, &disk); err != nil || !manifestsEqual(manifest, &disk) {
		t.Fatalf("manifest.json mismatch: err=%v disk=%+v", err, disk)
	}
	// sysd 调用：stop:bt + 至少两次 disable:bt。
	stopCount, disableCount := 0, 0
	for _, c := range e.sysd.calls {
		if c == "stop:bt" {
			stopCount++
		}
		if c == "disable:bt" {
			disableCount++
		}
	}
	if stopCount != 1 || disableCount < 2 {
		t.Fatalf("sysd calls = %v", e.sysd.calls)
	}
	// 审计。
	starts := e.findAudit("migration_cleanup_started")
	fins := e.findAudit("migration_cleanup_finished")
	if len(starts) != 1 || len(fins) != 1 || fins[0].Result != "success" ||
		!strings.Contains(deref(derefAudit(starts[0].Detail)), `"itemCount":3`) {
		t.Fatalf("cleanup audit start=%+v finish=%+v", starts, fins)
	}
	// 清理任务可恢复：rollbackable=true。
	if !detail.Rollbackable {
		t.Fatalf("cleanup task should be rollbackable: %+v", detail.TaskSummary)
	}

	// 清理恢复：全量还原 + 服务自启/运行恢复（尊重 serviceActiveBefore= true）。
	rb, err := e.svc.CleanupRestore(ctxBG(), actor, CleanupRestoreRequest{TaskID: created.TaskID})
	mustOK(t, err)
	if rb.SourceTaskID != created.TaskID {
		t.Fatalf("restore source = %d", rb.SourceTaskID)
	}
	rbDetail, err := e.svc.TaskDetailByID(ctxBG(), rb.TaskID)
	mustOK(t, err)
	if rbDetail.Status != StatusSucceeded || len(rbDetail.ItemResults) != 3 {
		t.Fatalf("restore detail = status=%s results=%d err=%v", rbDetail.Status, len(rbDetail.ItemResults), rbDetail.Error)
	}
	for _, r := range rbDetail.ItemResults {
		if r.Result != ResultSucceeded {
			t.Fatalf("restore result = %+v", r)
		}
	}
	// 原路径已还原且内容一致；隔离目录保留（不自动删除）。
	restoredSha, _, _, err := treeDigest(OSFileOps{}, panelDir)
	mustOK(t, err)
	if restoredSha != origSha {
		t.Fatalf("restored digest = %s, want %s", restoredSha, origSha)
	}
	if _, err := os.Stat(movedDir); !os.IsNotExist(err) {
		t.Fatalf("restored dir should be moved out of quarantine: %v", err)
	}
	if _, err := os.Stat(filepath.Join(manifest.QuarantineDir, CleanupQuarantineManifestName)); err != nil {
		t.Fatalf("quarantine manifest must remain: %v", err)
	}
	enableCount, startCount := 0, 0
	for _, c := range e.sysd.calls {
		if c == "enable:bt" {
			enableCount++
		}
		if c == "start:bt" {
			startCount++
		}
	}
	if enableCount < 2 || startCount != 1 {
		t.Fatalf("sysd calls after restore = %v", e.sysd.calls)
	}
	if len(e.findAudit("migration_cleanup_restore_started")) != 1 || len(e.findAudit("migration_cleanup_restore_finished")) != 1 {
		t.Fatal("cleanup restore audit missing")
	}
	origTask, err := e.svc.TaskDetailByID(ctxBG(), created.TaskID)
	mustOK(t, err)
	if origTask.FollowUpTaskID == nil || *origTask.FollowUpTaskID != rb.TaskID || !origTask.FollowUpDone || origTask.Rollbackable {
		t.Fatalf("cleanup followUp = %+v", origTask.TaskSummary)
	}
	// 重复恢复：隔离目录条目已还原出队 → 条目缺失 → MIG_020（不虚构恢复）。
	_, err = e.svc.CleanupRestore(ctxBG(), actor, CleanupRestoreRequest{TaskID: created.TaskID, ItemIDs: &[]string{dirEntry.ItemID}})
	wantMigErr(t, err, "MIG_020")
}

func TestCleanupRestoreConflict(t *testing.T) {
	e := newTestEnv(t)
	e.buildCleanBT()
	actor := Actor{Name: "admin", Source: SourceWeb}
	pv, err := e.svc.CleanupPreview(ctxBG())
	mustOK(t, err)
	var dirID string
	for _, it := range pv.Items {
		if it.Kind == CleanupKindDirectory {
			dirID = it.ItemID
		}
	}
	created, err := e.svc.CleanupApply(ctxBG(), actor, CleanupApplyRequest{ItemIDs: []string{dirID}, ConfirmText: CleanupConfirmPhrase})
	mustOK(t, err)
	detail, err := e.svc.TaskDetailByID(ctxBG(), created.TaskID)
	mustOK(t, err)
	entry := detail.CleanupManifest.Entries[0]
	// 原路径被新建占用（冲突）→ 缺省拒绝不覆盖（MIG_021，data.itemId）。
	if err := os.MkdirAll(entry.OriginalPath, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(entry.OriginalPath, "new.txt"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = e.svc.CleanupRestore(ctxBG(), actor, CleanupRestoreRequest{TaskID: created.TaskID})
	ec := wantMigErr(t, err, "MIG_021")
	m, ok := ec.Data().(map[string]any)
	if !ok || m["itemId"] != entry.ItemID || !strings.Contains(m["reason"].(string), "已存在") {
		t.Fatalf("MIG_021 data = %#v", ec.Data())
	}
	// 原路径文件未被覆盖。
	b, _ := os.ReadFile(filepath.Join(entry.OriginalPath, "new.txt"))
	if string(b) != "new" {
		t.Fatalf("conflict target overwritten: %q", b)
	}
}

func TestCleanupRestoreSubsetAndPreconditions(t *testing.T) {
	e := newTestEnv(t)
	e.buildCleanBT()
	actor := Actor{Name: "admin", Source: SourceWeb}
	pv, err := e.svc.CleanupPreview(ctxBG())
	mustOK(t, err)
	var dirID string
	for _, it := range pv.Items {
		if it.Kind == CleanupKindDirectory {
			dirID = it.ItemID
		}
	}
	created, err := e.svc.CleanupApply(ctxBG(), actor, CleanupApplyRequest{
		ItemIDs: []string{"cleanup:service:bt", dirID}, ConfirmText: CleanupConfirmPhrase,
	})
	mustOK(t, err)
	// 仅恢复目录子集（itemIds 指定）。
	rb, err := e.svc.CleanupRestore(ctxBG(), actor, CleanupRestoreRequest{TaskID: created.TaskID, ItemIDs: &[]string{dirID}})
	mustOK(t, err)
	rbDetail, err := e.svc.TaskDetailByID(ctxBG(), rb.TaskID)
	mustOK(t, err)
	if rbDetail.Status != StatusSucceeded || len(rbDetail.ItemResults) != 1 || rbDetail.ItemResults[0].Result != ResultSucceeded {
		t.Fatalf("subset restore = status=%s results=%+v", rbDetail.Status, rbDetail.ItemResults)
	}
	// 仅目录被还原；服务未被重新启动（子集未选服务项）。
	startCount := 0
	for _, c := range e.sysd.calls {
		if c == "start:bt" {
			startCount++
		}
	}
	if startCount != 0 {
		t.Fatalf("subset restore must not start service: %v", e.sysd.calls)
	}

	// 参数校验 / 前置错误。
	_, err = e.svc.CleanupRestore(ctxBG(), actor, CleanupRestoreRequest{TaskID: created.TaskID, ItemIDs: &[]string{}})
	wantMigErr(t, err, "MIG_001")
	_, err = e.svc.CleanupRestore(ctxBG(), actor, CleanupRestoreRequest{TaskID: 0})
	wantMigErr(t, err, "MIG_001")
	_, err = e.svc.CleanupRestore(ctxBG(), actor, CleanupRestoreRequest{TaskID: 999})
	wantMigErr(t, err, "MIG_005")
	applyID := e.createFinishedTask(ActionApply, e.clock.Add(2e9))
	_, err = e.svc.CleanupRestore(ctxBG(), actor, CleanupRestoreRequest{TaskID: applyID})
	wantMigErr(t, err, "MIG_006")
	// itemId 不在清单 → MIG_020。
	_, err = e.svc.CleanupRestore(ctxBG(), actor, CleanupRestoreRequest{TaskID: created.TaskID, ItemIDs: &[]string{"cleanup:bogus:x"}})
	wantMigErr(t, err, "MIG_020")
}

func TestCleanupRestoreManifestAndDigestGuards(t *testing.T) {
	actor := Actor{Name: "admin", Source: SourceWeb}
	// 摘要不符（隔离目录文件被篡改）→ MIG_020。
	e := newTestEnv(t)
	e.buildCleanBT()
	pv, err := e.svc.CleanupPreview(ctxBG())
	mustOK(t, err)
	var dirID string
	for _, it := range pv.Items {
		if it.Kind == CleanupKindDirectory {
			dirID = it.ItemID
		}
	}
	created, err := e.svc.CleanupApply(ctxBG(), actor, CleanupApplyRequest{ItemIDs: []string{dirID}, ConfirmText: CleanupConfirmPhrase})
	mustOK(t, err)
	detail, err := e.svc.TaskDetailByID(ctxBG(), created.TaskID)
	mustOK(t, err)
	qfile := filepath.Join(detail.CleanupManifest.QuarantineDir, "panel", "main.py")
	if err := os.WriteFile(qfile, []byte("tampered\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = e.svc.CleanupRestore(ctxBG(), actor, CleanupRestoreRequest{TaskID: created.TaskID})
	ec := wantMigErr(t, err, "MIG_020")
	if d, ok := ec.Data().(map[string]string); !ok || !strings.Contains(d["reason"], "摘要") {
		t.Fatalf("MIG_020 digest data = %#v", ec.Data())
	}

	// manifest.json 缺失 → MIG_020；内容不一致 → MIG_020。
	e2 := newTestEnv(t)
	e2.buildCleanBT()
	pv2, err := e2.svc.CleanupPreview(ctxBG())
	mustOK(t, err)
	var dirID2 string
	for _, it := range pv2.Items {
		if it.Kind == CleanupKindDirectory {
			dirID2 = it.ItemID
		}
	}
	created2, err := e2.svc.CleanupApply(ctxBG(), actor, CleanupApplyRequest{ItemIDs: []string{dirID2}, ConfirmText: CleanupConfirmPhrase})
	mustOK(t, err)
	d2, err := e2.svc.TaskDetailByID(ctxBG(), created2.TaskID)
	mustOK(t, err)
	mp := filepath.Join(d2.CleanupManifest.QuarantineDir, CleanupQuarantineManifestName)
	orig, err := os.ReadFile(mp)
	mustOK(t, err)
	// 内容不一致：篡改 operator 字段。
	var m CleanupManifest
	if err := json.Unmarshal(orig, &m); err != nil {
		t.Fatal(err)
	}
	m.Operator = "tampered"
	tampered, _ := json.Marshal(&m)
	if err := os.WriteFile(mp, tampered, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = e2.svc.CleanupRestore(ctxBG(), actor, CleanupRestoreRequest{TaskID: created2.TaskID})
	ec2 := wantMigErr(t, err, "MIG_020")
	if d, ok := ec2.Data().(map[string]string); !ok || !strings.Contains(d["reason"], "不一致") {
		t.Fatalf("MIG_020 mismatch data = %#v", ec2.Data())
	}
	// manifest.json 缺失。
	if err := os.Remove(mp); err != nil {
		t.Fatal(err)
	}
	_, err = e2.svc.CleanupRestore(ctxBG(), actor, CleanupRestoreRequest{TaskID: created2.TaskID})
	wantMigErr(t, err, "MIG_020")
}

func TestCleanupPartialFailureAndRestore(t *testing.T) {
	fs := failFS{failOpenContain: "panel"}
	e := newTestEnv(t, withFS(fs))
	e.buildCleanBT()
	// 预览阶段目录摘要（dirSize 不经过 Open；预览可用）；执行阶段目录摘要读文件失败。
	pv, err := e.svc.CleanupPreview(ctxBG())
	mustOK(t, err)
	if !pv.QuarantineAvailable {
		t.Fatalf("preview quarantine = %+v", pv)
	}
	var dirID string
	for _, it := range pv.Items {
		if it.Kind == CleanupKindDirectory {
			dirID = it.ItemID
		}
	}
	actor := Actor{Name: "admin", Source: SourceWeb}
	created, err := e.svc.CleanupApply(ctxBG(), actor, CleanupApplyRequest{
		ItemIDs: []string{"cleanup:service:bt", dirID}, ConfirmText: CleanupConfirmPhrase,
	})
	mustOK(t, err)
	detail, err := e.svc.TaskDetailByID(ctxBG(), created.TaskID)
	mustOK(t, err)
	if detail.Status != StatusPartial {
		t.Fatalf("partial cleanup status = %s (%v)", detail.Status, detail.Error)
	}
	if detail.Error == nil || !strings.HasPrefix(*detail.Error, "MIG_019: 清理宝塔残留失败") {
		t.Fatalf("partial cleanup error = %v", detail.Error)
	}
	if detail.SucceededCount != 1 || detail.FailedCount != 1 {
		t.Fatalf("partial cleanup counts = %+v", detail.TaskSummary)
	}
	if detail.CleanupManifest == nil || len(detail.CleanupManifest.Entries) != 1 {
		t.Fatalf("partial manifest = %+v", detail.CleanupManifest)
	}
	// 目录仍在原位（失败保留原状）；清理任务仍可恢复（partial）。
	if _, err := os.Stat(filepath.Join(e.btRoot, "panel")); err != nil {
		t.Fatalf("failed directory must remain: %v", err)
	}
	if !detail.Rollbackable {
		t.Fatal("partial cleanup task should be rollbackable")
	}
	// 恢复 partial 任务（清单仅含已成功的服务条目）。
	rb, err := e.svc.CleanupRestore(ctxBG(), actor, CleanupRestoreRequest{TaskID: created.TaskID})
	mustOK(t, err)
	rbDetail, err := e.svc.TaskDetailByID(ctxBG(), rb.TaskID)
	mustOK(t, err)
	if rbDetail.Status != StatusSucceeded {
		t.Fatalf("restore partial cleanup = status=%s err=%v", rbDetail.Status, rbDetail.Error)
	}
}
