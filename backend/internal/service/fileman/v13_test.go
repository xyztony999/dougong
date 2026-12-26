package fileman_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	. "github.com/dougong/dougong/backend/internal/service/fileman"
)

// v0.8.1 B3 文件管理增强（api-file-manager.md v1.3）：搜索/路径解析、版本
// 历史、磁盘配额。

func TestSearchAndResolveV13(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	mustMkdir := func(p string) {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	mustMkdir(filepath.Join(env.root, "sub", "deep"))
	mustMkdir(filepath.Join(env.root, TrashDirName))
	sub := filepath.Join(env.root, "sub")
	if err := os.WriteFile(filepath.Join(env.root, "alpha.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "Beta.TXT"), []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "deep", "gamma.txt"), []byte("c"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(env.root, TrashDirName, "hidden.txt"), []byte("t"), 0o644); err != nil {
		t.Fatal(err)
	}
	// 排除目录内的文件不应命中。
	if err := os.WriteFile(filepath.Join(env.root, "excluded", "skip.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := env.svc.Search(ctx, env.root, "txt", true)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if !res.Recursive || res.Total != 3 || len(res.Items) != 3 {
		t.Fatalf("search result = %+v", res)
	}
	// 按 path 升序。
	for i := 1; i < len(res.Items); i++ {
		if res.Items[i-1].Path > res.Items[i].Path {
			t.Fatalf("items not sorted: %v", res.Items)
		}
	}
	for _, it := range res.Items {
		if strings.Contains(it.Path, TrashDirName) || strings.Contains(it.Path, "excluded") {
			t.Fatalf("excluded/trash path matched: %s", it.Path)
		}
	}
	if res.ScannedCount == 0 || res.GeneratedAt == "" {
		t.Fatalf("scanned/generatedAt missing: %+v", res)
	}
	// 非递归只匹配直接子项。
	res2, err := env.svc.Search(ctx, env.root, "txt", false)
	if err != nil || res2.Total != 1 || res2.Items[0].Name != "alpha.txt" {
		t.Fatalf("non-recursive search = %+v err=%v", res2, err)
	}
	// q 校验（AUTH_012 field=q）。
	if _, err := env.svc.Search(ctx, env.root, "   ", true); err == nil {
		t.Fatal("empty q must fail")
	} else {
		wantFileErr(t, err, "AUTH_012")
	}
	if _, err := env.svc.Search(ctx, env.root, strings.Repeat("a", SearchQueryMax+1), true); err == nil {
		t.Fatal("too long q must fail")
	} else {
		wantFileErr(t, err, "AUTH_012")
	}
	// 搜索起始路径为文件 → FILE_012。
	if _, err := env.svc.Search(ctx, filepath.Join(env.root, "alpha.txt"), "a", true); err == nil {
		t.Fatal("search file path must fail")
	} else {
		wantFileErr(t, err, "FILE_012")
	}
	// 受管根外 → FILE_002。
	if _, err := env.svc.Search(ctx, env.outside, "a", true); err == nil {
		t.Fatal("search outside must fail")
	} else {
		wantFileErr(t, err, "FILE_002")
	}

	// Resolve：文件 / 目录 / 受管根 / 异常形态。
	rd, err := env.svc.Resolve(ctx, filepath.Join(env.root, "alpha.txt"))
	if err != nil {
		t.Fatalf("resolve file: %v", err)
	}
	if rd.EntryType != TypeFile || rd.Name != "alpha.txt" || rd.ParentPath == nil ||
		filepath.Clean(*rd.ParentPath) != filepath.Clean(env.root) {
		t.Fatalf("resolve file = %+v", rd)
	}
	rd2, err := env.svc.Resolve(ctx, sub)
	if err != nil {
		t.Fatalf("resolve dir: %v", err)
	}
	if rd2.EntryType != TypeDirectory || rd2.Name != "sub" || rd2.ParentPath == nil ||
		filepath.Clean(*rd2.ParentPath) != filepath.Clean(env.root) {
		t.Fatalf("resolve dir = %+v", rd2)
	}
	rdRoot, err := env.svc.Resolve(ctx, env.root)
	if err != nil {
		t.Fatalf("resolve root: %v", err)
	}
	if rdRoot.EntryType != TypeDirectory || rdRoot.ParentPath != nil {
		t.Fatalf("resolve root = %+v", rdRoot)
	}
	// `..` 段 → FILE_001；越界 → FILE_002；不存在 → FILE_003。
	if _, err := env.svc.Resolve(ctx, env.root+string(filepath.Separator)+"sub"+string(filepath.Separator)+".."); err == nil {
		t.Fatal("dotdot segment must fail")
	} else {
		wantFileErr(t, err, "FILE_001")
	}
	if _, err := env.svc.Resolve(ctx, env.outside); err == nil {
		t.Fatal("outside must fail")
	} else {
		wantFileErr(t, err, "FILE_002")
	}
	if _, err := env.svc.Resolve(ctx, filepath.Join(env.root, "missing.txt")); err == nil {
		t.Fatal("missing must fail")
	} else {
		wantFileErr(t, err, "FILE_003")
	}
}

func TestVersionHistoryV13(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	p := filepath.Join(env.root, "doc.txt")
	writeFileT(t, p, "version-one")

	save1, err := env.svc.ContentSave(ctx, testActor, p, "version-two")
	if err != nil {
		t.Fatalf("save1: %v", err)
	}
	if !save1.VersionRecorded || save1.VersionID == nil {
		t.Fatalf("save1 version = %+v", save1)
	}
	v1 := *save1.VersionID
	// 首次 save 时旧内容留存为 v1。
	list, err := env.svc.VersionList(ctx, p)
	if err != nil {
		t.Fatalf("version list: %v", err)
	}
	if list.Total != 1 || list.Items[0].ID != v1 || list.Items[0].Size != int64(len("version-one")) ||
		list.Items[0].OperatorName != "admin" {
		t.Fatalf("version list = %+v", list)
	}
	if list.Retention.KeepPerFile != VersionKeepDefault || list.Retention.CapacityBytes != VersionCapacityDefault ||
		list.Retention.VersionCount != 1 || list.Retention.UsedBytes != int64(len("version-one")) {
		t.Fatalf("retention = %+v", list.Retention)
	}
	content, err := env.svc.VersionContent(ctx, v1)
	if err != nil {
		t.Fatalf("version content: %v", err)
	}
	if content.Content != "version-one" || content.Binary || content.Path != p {
		t.Fatalf("version content = %+v", content)
	}
	// 第二次保存留存 v2（version-two）。
	save2, err := env.svc.ContentSave(ctx, testActor, p, "version-three")
	if err != nil || !save2.VersionRecorded || save2.VersionID == nil {
		t.Fatalf("save2: %+v err=%v", save2, err)
	}
	v2 := *save2.VersionID
	if v2 == v1 {
		t.Fatalf("version ids must differ")
	}
	// 恢复 v1：当前 version-three 留存为 previousVersionId，文件写回 version-one。
	restored, err := env.svc.VersionRestore(ctx, testActor, v1)
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if !restored.Changed || restored.PreviousVersionID == nil || restored.Size != int64(len("version-one")) ||
		restored.RestoredVersionID != v1 {
		t.Fatalf("restore = %+v", restored)
	}
	if b, _ := os.ReadFile(p); string(b) != "version-one" {
		t.Fatalf("file after restore = %q", b)
	}
	list2, _ := env.svc.VersionList(ctx, p)
	if list2.Total != 3 {
		t.Fatalf("versions after restore = %d", list2.Total)
	}
	// 再次恢复同一版本（当前内容相同）→ 幂等 changed=false 不新增版本。
	again, err := env.svc.VersionRestore(ctx, testActor, v1)
	if err != nil || again.Changed || again.PreviousVersionID != nil {
		t.Fatalf("idempotent restore = %+v err=%v", again, err)
	}
	if list3, _ := env.svc.VersionList(ctx, p); list3.Total != 3 {
		t.Fatalf("versions after idempotent restore = %d", list3.Total)
	}
	// 恢复不存在的版本 → FILE_018；未知配额类错误不混用。
	if _, err := env.svc.VersionRestore(ctx, testActor, 999999); err == nil {
		t.Fatal("missing version must fail")
	} else {
		wantFileErr(t, err, "FILE_018")
	}
	if _, err := env.svc.VersionContent(ctx, 999999); err == nil {
		t.Fatal("missing version content must fail")
	} else {
		wantFileErr(t, err, "FILE_018")
	}
	// 审计 file_version_restored 仅 changed=true 时一条。
	restoredAudits := env.rec.byAction(ActionFileVersionRestored)
	if len(restoredAudits) != 1 || restoredAudits[0].Category != "change" {
		t.Fatalf("restore audits = %+v", restoredAudits)
	}

	// 版本设置：范围校验 + 保存 + 立即裁剪。
	if _, err := env.svc.VersionSettingSave(ctx, testActor, 0, VersionCapacityDefault); err == nil {
		t.Fatal("keepPerFile=0 must fail")
	} else {
		wantFileErr(t, err, "AUTH_012")
	}
	if _, err := env.svc.VersionSettingSave(ctx, testActor, 20, VersionCapacityMin-1); err == nil {
		t.Fatal("capacity below min must fail")
	} else {
		wantFileErr(t, err, "AUTH_012")
	}
	saved, err := env.svc.VersionSettingSave(ctx, testActor, 1, VersionCapacityDefault)
	if err != nil {
		t.Fatalf("setting save: %v", err)
	}
	if saved.KeepPerFile != 1 || saved.PrunedCount != 2 || saved.VersionCount != 1 {
		t.Fatalf("setting save = %+v", saved)
	}
	setting, err := env.svc.VersionSetting(ctx)
	if err != nil || setting.KeepPerFile != 1 || setting.VersionCount != 1 {
		t.Fatalf("setting = %+v err=%v", setting, err)
	}
	settingAudits := env.rec.byAction(ActionFileVersionSettingUpdated)
	if len(settingAudits) == 0 {
		t.Fatal("missing file_version_setting_updated audit")
	}

	// 二进制版本内容预览：binary=true, content=""。
	rel := "deadbeef/1.bin"
	blobDir := filepath.Join(env.dataDir, VersionStorageDirName, "deadbeef")
	if err := os.MkdirAll(blobDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(env.dataDir, VersionStorageDirName, filepath.FromSlash(rel)), []byte{0, 1, 2}, 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := env.db.Exec(`INSERT INTO file_version (file_path, size, storage_relpath, operator_id, operator_name, created_at)
		VALUES (?, 3, ?, 1, 'admin', ?)`, p, rel, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		t.Fatal(err)
	}
	binID, _ := res.LastInsertId()
	bc, err := env.svc.VersionContent(ctx, binID)
	if err != nil || !bc.Binary || bc.Content != "" {
		t.Fatalf("binary version content = %+v err=%v", bc, err)
	}
}

func TestVersionPathFollowAndCleanupV13(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	sub := filepath.Join(env.root, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(env.root, "move.txt")
	writeFileT(t, p, "one")
	if _, err := env.svc.ContentSave(ctx, testActor, p, "two"); err != nil {
		t.Fatal(err)
	}
	// 重命名：版本随路径更新。
	renamed := filepath.Join(env.root, "renamed.txt")
	if _, err := env.svc.Rename(ctx, testActor, p, "renamed.txt"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	lst, err := env.svc.VersionList(ctx, renamed)
	if err != nil || lst.Total != 1 {
		t.Fatalf("versions after rename = %+v err=%v", lst, err)
	}
	// 移动：版本随路径更新。
	moved := filepath.Join(sub, "renamed.txt")
	if _, err := env.svc.Move(ctx, testActor, renamed, sub, ""); err != nil {
		t.Fatalf("move: %v", err)
	}
	lst2, err := env.svc.VersionList(ctx, moved)
	if err != nil || lst2.Total != 1 {
		t.Fatalf("versions after move = %+v err=%v", lst2, err)
	}
	// 删除入回收站保留版本；清空回收站清理版本记录与内容文件。
	if _, err := env.svc.ContentSave(ctx, testActor, moved, "three"); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.Delete(ctx, testActor, moved); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if n := countFileVersions(t, env, moved); n != 2 {
		t.Fatalf("versions after trash delete = %d, want 2", n)
	}
	if _, err := env.svc.TrashPurge(ctx, testActor); err != nil {
		t.Fatalf("purge: %v", err)
	}
	if n := countFileVersions(t, env, moved); n != 0 {
		t.Fatalf("versions after purge = %d, want 0", n)
	}
	// 覆盖写通道清理旧版本（Upload overwrite）。
	p2 := filepath.Join(env.root, "over.txt")
	writeFileT(t, p2, "old")
	if _, err := env.svc.ContentSave(ctx, testActor, p2, "new"); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.Upload(ctx, testActor, env.root, []UploadPayload{{Name: "over.txt", Size: 5, Data: []byte("fresh")}}, ConflictOverwrite); err != nil {
		t.Fatalf("upload overwrite: %v", err)
	}
	if n := countFileVersions(t, env, p2); n != 0 {
		t.Fatalf("versions after upload overwrite = %d, want 0", n)
	}
}

func countFileVersions(t *testing.T, env *testEnv, path string) int {
	t.Helper()
	var n int
	if err := env.db.QueryRow(`SELECT COUNT(*) FROM file_version WHERE file_path = ?`, path).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestQuotaV13(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	qdir := filepath.Join(env.root, "quota")
	if err := os.MkdirAll(filepath.Join(qdir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFileT(t, filepath.Join(qdir, "a.bin"), strings.Repeat("x", 100))
	writeFileT(t, filepath.Join(qdir, "sub", "b.bin"), strings.Repeat("y", 50))

	// 创建校验。
	if _, err := env.svc.QuotaCreate(ctx, testActor, QuotaCreateRequest{Path: qdir}); err == nil {
		t.Fatal("missing limit must fail")
	} else {
		wantFileErr(t, err, "AUTH_012")
	}
	if _, err := env.svc.QuotaCreate(ctx, testActor, QuotaCreateRequest{Path: qdir, LimitBytes: ptrInt64(QuotaLimitMin - 1)}); err == nil {
		t.Fatal("limit below min must fail")
	} else {
		wantFileErr(t, err, "AUTH_012")
	}
	if _, err := env.svc.QuotaCreate(ctx, testActor, QuotaCreateRequest{Path: qdir, LimitBytes: ptrInt64(QuotaLimitMin), WarnPercent: ptrInt(0)}); err == nil {
		t.Fatal("warnPercent out of range must fail")
	} else {
		wantFileErr(t, err, "AUTH_012")
	}
	if _, err := env.svc.QuotaCreate(ctx, testActor, QuotaCreateRequest{Path: filepath.Join(env.root, "missing"), LimitBytes: ptrInt64(QuotaLimitMin)}); err == nil {
		t.Fatal("missing dir must fail")
	} else {
		wantFileErr(t, err, "FILE_003")
	}
	if _, err := env.svc.QuotaCreate(ctx, testActor, QuotaCreateRequest{Path: filepath.Join(qdir, "a.bin"), LimitBytes: ptrInt64(QuotaLimitMin)}); err == nil {
		t.Fatal("file path must fail")
	} else {
		wantFileErr(t, err, "FILE_012")
	}

	item, err := env.svc.QuotaCreate(ctx, testActor, QuotaCreateRequest{
		Path: qdir, LimitBytes: ptrInt64(QuotaLimitMin), WarnPercent: ptrInt(80), Enabled: ptrBool(true),
	})
	if err != nil {
		t.Fatalf("quota create: %v", err)
	}
	if item.ID == 0 || item.Status != nil || item.UsedBytes != nil || item.Partial || item.Path != qdir {
		t.Fatalf("created quota = %+v", item)
	}
	// 重复路径 → FILE_020 data.path。
	if _, err := env.svc.QuotaCreate(ctx, testActor, QuotaCreateRequest{Path: qdir, LimitBytes: ptrInt64(QuotaLimitMin)}); err == nil {
		t.Fatal("duplicate quota must fail")
	} else {
		wantFileErr(t, err, "FILE_020")
	}
	// 同事务审计 quota_created。
	if n := countAuditRows(t, env, "quota_created"); n != 1 {
		t.Fatalf("quota_created audit rows = %d", n)
	}

	// 即时占用统计。
	usage, err := env.svc.QuotaUsage(ctx, qdir)
	if err != nil {
		t.Fatalf("quota usage: %v", err)
	}
	if usage.UsedBytes != 150 || usage.FileCount != 2 || usage.DirCount != 1 || usage.Partial || usage.Error != nil {
		t.Fatalf("usage = %+v", usage)
	}
	// 刷新：ok。
	ref, err := env.svc.QuotaRefresh(ctx, item.ID)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if ref.Item.Status == nil || *ref.Item.Status != "ok" || len(ref.AlertsAdded) != 0 ||
		ref.Item.UsedPercent == nil || *ref.Item.UsedBytes != 150 {
		t.Fatalf("refresh ok = %+v", ref)
	}
	// 超过阈值 → warning（稀疏文件 900KiB / 1MiB = 85.8%）。
	big := filepath.Join(qdir, "big.bin")
	if err := os.WriteFile(big, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(big, 900*1024); err != nil {
		t.Fatal(err)
	}
	ref2, err := env.svc.QuotaRefresh(ctx, item.ID)
	if err != nil {
		t.Fatalf("refresh warning: %v", err)
	}
	if ref2.Item.Status == nil || *ref2.Item.Status != "warning" || len(ref2.AlertsAdded) != 1 ||
		ref2.AlertsAdded[0].Level != "warning" || ref2.AlertsAdded[0].UsedPercent <= 80 {
		t.Fatalf("refresh warning = %+v", ref2)
	}
	// 再次刷新无跃迁不再告警。
	ref3, _ := env.svc.QuotaRefresh(ctx, item.ID)
	if len(ref3.AlertsAdded) != 0 {
		t.Fatalf("no transition must not add alerts: %+v", ref3.AlertsAdded)
	}
	// 超限 → exceeded。
	if err := os.Truncate(big, 2*1024*1024); err != nil {
		t.Fatal(err)
	}
	ref4, _ := env.svc.QuotaRefresh(ctx, item.ID)
	if ref4.Item.Status == nil || *ref4.Item.Status != "exceeded" || len(ref4.AlertsAdded) != 1 ||
		ref4.AlertsAdded[0].Level != "exceeded" {
		t.Fatalf("refresh exceeded = %+v", ref4)
	}
	// 恢复 → recovered。
	if err := os.Remove(big); err != nil {
		t.Fatal(err)
	}
	ref5, _ := env.svc.QuotaRefresh(ctx, item.ID)
	if ref5.Item.Status == nil || *ref5.Item.Status != "ok" || len(ref5.AlertsAdded) != 1 ||
		ref5.AlertsAdded[0].Level != "recovered" {
		t.Fatalf("refresh recovered = %+v", ref5)
	}
	// 告警列表（倒序）。
	alerts, err := env.svc.QuotaAlertList(ctx, 0)
	if err != nil || alerts.Total != 3 {
		t.Fatalf("alert list = %+v err=%v", alerts, err)
	}
	if alerts.Items[0].Level != "recovered" || alerts.Items[2].Level != "warning" {
		t.Fatalf("alert order = %+v", alerts.Items)
	}
	if _, err := env.svc.QuotaAlertList(ctx, 201); err == nil {
		t.Fatal("limit 201 must fail")
	} else {
		wantFileErr(t, err, "AUTH_012")
	}
	// 更新：无变化幂等不审计；改阈值产生 quota_updated 审计。
	noChange, err := env.svc.QuotaUpdate(ctx, testActor, QuotaUpdateRequest{ID: item.ID, WarnPercent: ptrInt(80)})
	if err != nil || noChange.WarnPercent != 80 {
		t.Fatalf("no-change update = %+v err=%v", noChange, err)
	}
	if n := countAuditRows(t, env, "quota_updated"); n != 0 {
		t.Fatalf("no-change update audited: %d", n)
	}
	upd, err := env.svc.QuotaUpdate(ctx, testActor, QuotaUpdateRequest{ID: item.ID, WarnPercent: ptrInt(90), Enabled: ptrBool(false)})
	if err != nil || upd.WarnPercent != 90 || upd.Enabled {
		t.Fatalf("update = %+v err=%v", upd, err)
	}
	if n := countAuditRows(t, env, "quota_updated"); n != 1 {
		t.Fatalf("quota_updated audit rows = %d", n)
	}
	// 配额清单 totals。
	list, err := env.svc.QuotaList(ctx)
	if err != nil || list.Totals.Count != 1 || list.Totals.OKCount != 1 || len(list.Items) != 1 {
		t.Fatalf("quota list = %+v err=%v", list, err)
	}
	// 删除级联告警同事务审计。
	del, err := env.svc.QuotaDelete(ctx, testActor, item.ID)
	if err != nil || del.DeletedAlerts != 3 {
		t.Fatalf("delete = %+v err=%v", del, err)
	}
	if n := countAuditRows(t, env, "quota_deleted"); n != 1 {
		t.Fatalf("quota_deleted audit rows = %d", n)
	}
	var remaining int
	if err := env.db.QueryRow(`SELECT COUNT(*) FROM dir_quota_alert`).Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("alerts after delete = %d err=%v", remaining, err)
	}
	if _, err := env.svc.QuotaRefresh(ctx, item.ID); err == nil {
		t.Fatal("refresh missing quota must fail")
	} else {
		wantFileErr(t, err, "FILE_019")
	}
}

func TestQuotaEvaluatorBackgroundV13(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	qdir := filepath.Join(env.root, "bg")
	if err := os.MkdirAll(qdir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFileT(t, filepath.Join(qdir, "f"), "hello")
	item, err := env.svc.QuotaCreate(ctx, testActor, QuotaCreateRequest{Path: qdir, LimitBytes: ptrInt64(QuotaLimitMin)})
	if err != nil {
		t.Fatal(err)
	}
	env.svc.SetQuotaEvaluatorTiming(5*time.Millisecond, 10*time.Millisecond, time.Second)
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		_ = env.svc.RunQuotaEvaluator(runCtx)
		close(done)
	}()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		list, _ := env.svc.QuotaList(ctx)
		if len(list.Items) == 1 && list.Items[0].Status != nil {
			cancel()
			<-done
			if *list.Items[0].Status != "ok" || list.Items[0].UsedBytes == nil || *list.Items[0].UsedBytes != 5 {
				t.Fatalf("evaluated by background = %+v", list.Items[0])
			}
			_ = item
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	<-done
	t.Fatal("background quota evaluator did not evaluate in time")
}

func TestQuotaAlertPruneV13(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	qdir := filepath.Join(env.root, "prune")
	if err := os.MkdirAll(qdir, 0o755); err != nil {
		t.Fatal(err)
	}
	item, err := env.svc.QuotaCreate(ctx, testActor, QuotaCreateRequest{Path: qdir, LimitBytes: ptrInt64(QuotaLimitMin)})
	if err != nil {
		t.Fatal(err)
	}
	// 直接写入 205 条告警，再把配额置为 warning、目录超限触发一次跃迁。
	ts := time.Now().UTC().Format(time.RFC3339)
	for i := 0; i < 205; i++ {
		if _, err := env.db.Exec(`INSERT INTO dir_quota_alert
			(quota_id, path, level, used_bytes, limit_bytes, used_percent, created_at)
			VALUES (?, ?, 'warning', 1, ?, 1, ?)`, item.ID, qdir, QuotaLimitMin, ts); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := env.db.Exec(`UPDATE dir_quota SET last_status = 'warning' WHERE id = ?`, item.ID); err != nil {
		t.Fatal(err)
	}
	big := filepath.Join(qdir, "big.bin")
	if err := os.WriteFile(big, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(big, 2*1024*1024); err != nil {
		t.Fatal(err)
	}
	ref, err := env.svc.QuotaRefresh(ctx, item.ID)
	if err != nil {
		t.Fatalf("refresh prune: %v", err)
	}
	if ref.Item.Status == nil || *ref.Item.Status != "exceeded" || len(ref.AlertsAdded) != 1 {
		t.Fatalf("refresh = %+v", ref)
	}
	alerts, err := env.svc.QuotaAlertList(ctx, 200)
	if err != nil {
		t.Fatal(err)
	}
	if alerts.Total != QuotaAlertKeep {
		t.Fatalf("alerts after prune = %d, want %d", alerts.Total, QuotaAlertKeep)
	}
	if alerts.Items[0].Level != "exceeded" {
		t.Fatalf("newest alert = %+v", alerts.Items[0])
	}
}

func TestQuotaCapacityPruneAndSettingsV13(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	// 直接插入两条超容量版本记录（不写内容文件——删除时缺失视为成功）。
	const tsOld = "2026-12-20T00:00:00Z"
	const tsNew = "2026-12-20T00:00:01Z"
	if _, err := env.db.Exec(`INSERT INTO file_version (file_path, size, storage_relpath, operator_id, operator_name, created_at)
		VALUES ('/no/such/a', 40*1024*1024, 'aa/old.bin', 1, 'admin', ?), ('/no/such/b', 40*1024*1024, 'bb/new.bin', 1, 'admin', ?)`, tsOld, tsNew); err != nil {
		t.Fatal(err)
	}
	saved, err := env.svc.VersionSettingSave(ctx, testActor, 20, VersionCapacityMin)
	if err != nil {
		t.Fatalf("setting save: %v", err)
	}
	// 两个 40MiB 版本超 64MiB 上限 → 删最旧一条。
	if saved.PrunedCount != 1 || saved.VersionCount != 1 || saved.UsedBytes != 40*1024*1024 {
		t.Fatalf("capacity prune = %+v", saved)
	}
	var remainPath string
	if err := env.db.QueryRow(`SELECT file_path FROM file_version`).Scan(&remainPath); err != nil {
		t.Fatal(err)
	}
	if remainPath != "/no/such/b" {
		t.Fatalf("remaining version = %s, want newest /no/such/b", remainPath)
	}
}

func ptrInt64(v int64) *int64 { return &v }
func ptrInt(v int) *int       { return &v }
func ptrBool(v bool) *bool    { return &v }

func countAuditRows(t *testing.T, env *testEnv, action string) int {
	t.Helper()
	var n int
	if err := env.db.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE action = ?`, action).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

var _ = bytes.Equal
