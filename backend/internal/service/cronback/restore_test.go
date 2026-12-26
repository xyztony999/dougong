package cronback

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/backupx"
	auditsvc "github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storecron "github.com/dougong/dougong/backend/internal/store/cronback"
)

// restore_test.go 覆盖备份自动还原（api-cron-backup.md v2.4）：仓储互斥与状态机、
// 预检阻断项 / 提醒项、execute / rollback / snapshot-delete 校验链与审计、站点
// 目录同盘暂存换入执行与回退、失败阶段标注、启动恢复善后、快照到期清理，以及
// §4.2.6 S3 代际轮转回归（保留记录可达对象不丢、不可达对象删除、预检不阻断）。

func testActor() *authsvc.Identity {
	return &authsvc.Identity{Username: "admin", Role: authsvc.RoleAdmin}
}

func i64s(n int64) string { return strconv.FormatInt(n, 10) }

// realRestoreOps 真实还原适配器（站点目录通道只需 backupx 自身，无需数据库网关）。
func realRestoreOps() *backupx.Executor {
	return backupx.NewExecutor("", "", "", nil).WithRestoreTools("", "", nil)
}

// tarSpec 是手工归档条目（symlink 等非常规类型用例）。
type tarSpec struct {
	name, body, link string
	typ              byte
}

// writeSiteTar 把 files（相对路径 → 内容）打为 tar.gz（目录项自动补齐）。
func writeSiteTar(t *testing.T, path string, files map[string]string) {
	t.Helper()
	entries := make([]tarSpec, 0, len(files))
	for name, body := range files {
		entries = append(entries, tarSpec{name: name, body: body})
	}
	writeRawTar(t, path, entries)
}

func writeRawTar(t *testing.T, path string, entries []tarSpec) {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	seenDirs := map[string]bool{}
	addDirs := func(name string) {
		parts := strings.Split(name, "/")
		for i := 1; i < len(parts); i++ {
			d := strings.Join(parts[:i], "/")
			if d == "" || seenDirs[d] {
				continue
			}
			seenDirs[d] = true
			if err := tw.WriteHeader(&tar.Header{Name: d + "/", Mode: 0o755, Typeflag: tar.TypeDir}); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, e := range entries {
		typ := e.typ
		if typ == 0 {
			typ = tar.TypeReg
		}
		hdr := &tar.Header{Name: e.name, Mode: 0o644, Typeflag: typ}
		if typ == tar.TypeReg {
			addDirs(e.name)
			hdr.Size = int64(len(e.body))
		}
		if typ == tar.TypeSymlink || typ == tar.TypeLink {
			hdr.Linkname = e.link
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("tar header %s: %v", e.name, err)
		}
		if typ == tar.TypeReg {
			if _, err := tw.Write([]byte(e.body)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeFileT(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// waitFor 轮询等待异步后置步骤（如终态提交后的 S3 轮转产物清理）收敛。
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for %s", what)
}

// seedJob 直接在仓储落一条备份任务行（绕过 HTTP 层路径校验——测试使用本机临时
// 真实目录，形态不同于目标环境的 POSIX 绝对路径）。
func seedJob(t *testing.T, env *testEnv, name string, sources []storecron.SourceItem, targetType string, cfg storecron.TargetConfig, retention int) int64 {
	t.Helper()
	id, err := env.st.Job().Create(context.Background(), &storecron.Job{
		Name: name, SourceItems: sources, TargetType: targetType, TargetConfig: cfg,
		RetentionCount: retention, ScheduleCron: "0 3 * * *",
	}, time.Now().UTC())
	if err != nil {
		t.Fatalf("seed job: %v", err)
	}
	return id
}

// seedRun 直接落一条执行记录（success 带产物路径与清单；failure 带错误消息）。
func seedRun(t *testing.T, env *testEnv, jobID int64, status, artifactPath string, files []storecron.FileEntry) int64 {
	t.Helper()
	ctx := context.Background()
	now := time.Now().UTC()
	id, err := env.st.Run().Create(ctx, jobID, "nightly", storecron.TriggerManual, now)
	if err != nil {
		t.Fatalf("create run: %v", err)
	}
	switch status {
	case storecron.StatusSuccess:
		if _, err := env.st.Run().FinishSuccess(ctx, id, now.Add(time.Second), artifactPath, 10, files); err != nil {
			t.Fatalf("finish success: %v", err)
		}
	case storecron.StatusFailure:
		if _, err := env.st.Run().FinishFailure(ctx, id, now.Add(time.Second), "boom"); err != nil {
			t.Fatalf("finish failure: %v", err)
		}
	}
	return id
}

// waitRestore 轮询等待还原记录进入终态。
func waitRestore(t *testing.T, env *testEnv, id int64) *storecron.RestoreRun {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		r, err := env.st.Restore().GetByID(context.Background(), id)
		if err == nil && r != nil && r.Status != storecron.RestoreStatusRunning {
			return r
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("restore run %d did not reach terminal state in time", id)
	return nil
}

func mustDataMap(t *testing.T, ec interface{ Data() any }) map[string]any {
	t.Helper()
	m, ok := ec.Data().(map[string]any)
	if !ok {
		t.Fatalf("error data = %#v, want map", ec.Data())
	}
	return m
}

// ---- 仓储：互斥（部分唯一索引）与终态一次转移 ----

func TestRestoreRepoLifecycleAndMutex(t *testing.T) {
	env := newEnv(t, t.TempDir())
	ctx := context.Background()
	repo := env.st.Restore()
	now := time.Now().UTC()
	src := func(status string) []storecron.RestoreSource {
		return []storecron.RestoreSource{{
			Index: 0, Type: storecron.SourceSiteDir, Ref: "/srv/site", Path: strPtrOf("/srv/site"),
			Status: status, SiteDir: true,
			Artifact: storecron.FileEntry{Name: "site-1.tar.gz"},
		}}
	}
	id1, err := repo.Create(ctx, storecron.RestoreRun{RunID: 5, JobID: 2, JobName: "j", RequestedBy: "admin", Sources: src(storecron.RestoreItemPending)}, now)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	// I-13：第二条 running 记录被部分唯一索引拒绝。
	if _, err := repo.Create(ctx, storecron.RestoreRun{RunID: 5, JobID: 2, JobName: "j", RequestedBy: "admin", Sources: src(storecron.RestoreItemPending)}, now); !errors.Is(err, storecron.ErrRestoreMutex) {
		t.Fatalf("second running create err = %v, want ErrRestoreMutex", err)
	}
	running, err := repo.ListRunning(ctx)
	if err != nil || len(running) != 1 || running[0].ID != id1 {
		t.Fatalf("list running = %+v %v", running, err)
	}
	// 进度更新（running 态）与内部字段持久化（SiteDir 等供回退/善后还原）。
	progress := src(storecron.RestoreItemSuccess)
	progress[0].Stage = storecron.RestoreStageSnapshot
	if n, err := repo.UpdateProgress(ctx, id1, progress); err != nil || n != 1 {
		t.Fatalf("update progress n=%d err=%v", n, err)
	}
	reloaded, err := repo.GetByID(ctx, id1)
	if err != nil || reloaded == nil || !reloaded.Sources[0].SiteDir || reloaded.Sources[0].Stage != storecron.RestoreStageSnapshot {
		t.Fatalf("reloaded = %+v err=%v", reloaded, err)
	}
	// 终态一次转移（I-14）：success 后不能再转移，running 名单清空。
	if n, err := repo.Finish(ctx, id1, storecron.RestoreStatusSuccess, progress, nil, now.Add(time.Minute)); err != nil || n != 1 {
		t.Fatalf("finish n=%d err=%v", n, err)
	}
	if n, err := repo.Finish(ctx, id1, storecron.RestoreStatusFailure, progress, strPtrOf("late"), now.Add(2*time.Minute)); err != nil || n != 0 {
		t.Fatalf("second finish n=%d err=%v, want 0", n, err)
	}
	if n, err := repo.UpdateProgress(ctx, id1, progress); err != nil || n != 0 {
		t.Fatalf("update progress after finish n=%d err=%v, want 0", n, err)
	}
	if running, _ := repo.ListRunning(ctx); len(running) != 0 {
		t.Fatalf("running after finish = %+v", running)
	}
	// 终态后可再建下一条（互斥解除）。
	rb := int64(id1)
	id2, err := repo.Create(ctx, storecron.RestoreRun{RunID: 5, JobID: 2, JobName: "j", RollbackOf: &rb, RequestedBy: "admin", Sources: src(storecron.RestoreItemPending)}, now.Add(3*time.Minute))
	if err != nil {
		t.Fatalf("create after finish: %v", err)
	}
	if n, err := repo.Finish(ctx, id2, storecron.RestoreStatusPartial, src(storecron.RestoreItemSuccess), strPtrOf("partial"), now.Add(4*time.Minute)); err != nil || n != 1 {
		t.Fatalf("finish partial n=%d err=%v", n, err)
	}
	// Search 过滤：runID / jobID / status / rollbackOnly / 时间窗 + 倒序。
	runs, total, err := repo.Search(ctx, storecron.RestoreFilter{RunID: &[]int64{5}[0]}, 0, 10)
	if err != nil || total != 2 || len(runs) != 2 || runs[0].ID != id2 {
		t.Fatalf("search by run = %+v total=%d err=%v", runs, total, err)
	}
	if runs, total, _ := repo.Search(ctx, storecron.RestoreFilter{Status: storecron.RestoreStatusSuccess}, 0, 10); total != 1 || runs[0].ID != id1 {
		t.Fatalf("search by status = %+v total=%d", runs, total)
	}
	if runs, total, _ := repo.Search(ctx, storecron.RestoreFilter{RollbackOnly: true}, 0, 10); total != 1 || runs[0].ID != id2 || runs[0].RollbackOf == nil || *runs[0].RollbackOf != id1 {
		t.Fatalf("search rollbackOnly = %+v total=%d", runs, total)
	}
	from := now.Add(2 * time.Minute)
	if _, total, _ := repo.Search(ctx, storecron.RestoreFilter{From: &from}, 0, 10); total != 1 {
		t.Fatalf("search from total = %d", total)
	}
	if n, err := repo.CountByRun(ctx, 5); err != nil || n != 2 {
		t.Fatalf("count by run = %d %v", n, err)
	}
	// UpdateSnapshots 仅对非 running 记录生效。
	if n, err := repo.UpdateSnapshots(ctx, id1, src(storecron.RestoreItemSuccess)); err != nil || n != 1 {
		t.Fatalf("update snapshots n=%d err=%v", n, err)
	}
	// 孤儿占用：running 行由 MarkOrphanFailed 一次性置 failure。
	id3, _ := repo.Create(ctx, storecron.RestoreRun{RunID: 6, JobID: 2, JobName: "j", RequestedBy: "admin", Sources: src(storecron.RestoreItemRunning)}, now.Add(5*time.Minute))
	orphans, err := repo.MarkOrphanFailed(ctx, now.Add(6*time.Minute), OrphanRunMessage)
	if err != nil || len(orphans) != 1 || orphans[0].ID != id3 {
		t.Fatalf("mark orphans = %+v %v", orphans, err)
	}
	r3, _ := repo.GetByID(ctx, id3)
	if r3.Status != storecron.RestoreStatusFailure || r3.ErrorMessage == nil || *r3.ErrorMessage != OrphanRunMessage || r3.Sources[0].Status != storecron.RestoreItemFailure || r3.FinishedAt == nil {
		t.Fatalf("orphan after mark = %+v", r3)
	}
	if orphans, _ := repo.MarkOrphanFailed(ctx, now.Add(7*time.Minute), OrphanRunMessage); len(orphans) != 0 {
		t.Fatalf("second mark orphans = %+v", orphans)
	}
}

// ---- 预检与校验链 ----

func TestRestorePreviewAndValidation(t *testing.T) {
	env := newEnv(t, t.TempDir())
	env.svc.SetRestoreOps(realRestoreOps())
	ctx := context.Background()
	actor := testActor()

	siteDir := t.TempDir()
	art := t.TempDir()
	writeSiteTar(t, filepath.Join(art, "site-1.tar.gz"), map[string]string{"index.html": "new"})
	writeFileT(t, filepath.Join(art, "db-local-shop.sql.gz"), "dump")

	jobID := seedJob(t, env, "nightly", []storecron.SourceItem{
		{Type: storecron.SourceSiteDir, Path: siteDir}, {Type: storecron.SourceDatabase, InstanceID: 7, Database: "shop"},
	}, storecron.TargetLocal, storecron.TargetConfig{Path: "/var/backups"}, 3)
	manifest := func(inst int64, engine string) *backupx.Manifest {
		return &backupx.Manifest{Sources: []backupx.SourceSpec{
			{Kind: storecron.SourceSiteDir, Ref: siteDir, Path: siteDir},
			{Kind: storecron.SourceDatabase, Ref: "local·shop", InstanceID: inst, InstanceName: "local", Database: "shop", Engine: engine},
		}}
	}
	env.exec.manifest = manifest(7, "mysql")
	files := []storecron.FileEntry{{Name: "site-1.tar.gz", Size: 10}, {Name: "db-local-shop.sql.gz", Size: 4}}
	runID := seedRun(t, env, jobID, storecron.StatusSuccess, art, files)

	// ① 全部就绪：restorable=true、无阻断项、逐源产物与落点可用。
	pv, err := env.svc.PreviewRestore(ctx, runID)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if !pv.Restorable || len(pv.Blockers) != 0 || len(pv.Sources) != 2 {
		t.Fatalf("preview ok = %+v", pv)
	}
	for _, s := range pv.Sources {
		if !s.ArtifactAvailable || !s.TargetAvailable {
			t.Fatalf("preview source not available: %+v", s)
		}
	}
	if pv.Sources[0].Path == nil || *pv.Sources[0].Path != siteDir || pv.Sources[1].Engine == nil || *pv.Sources[1].Engine != "mysql" {
		t.Fatalf("preview sources shape = %+v", pv.Sources)
	}
	if pv.EstimatedDurationSec < 60 || pv.SnapshotSpaceBytes < 0 {
		t.Fatalf("preview estimates = %+v", pv)
	}
	// 预检无副作用（不写库、不写审计）。
	if runs, _ := env.st.Restore().ListRunning(ctx); len(runs) != 0 {
		t.Fatalf("preview must not write restore rows: %+v", runs)
	}

	// ② 产物缺失 → 阻断项 CB_009(sourceIndex=1)，全量返回。
	if err := os.Remove(filepath.Join(art, "db-local-shop.sql.gz")); err != nil {
		t.Fatal(err)
	}
	pv, err = env.svc.PreviewRestore(ctx, runID)
	if err != nil || pv.Restorable || len(pv.Blockers) != 1 {
		t.Fatalf("preview missing artifact = %+v %v", pv, err)
	}
	if b := pv.Blockers[0]; b.Code != "CB_009" || b.SourceIndex == nil || *b.SourceIndex != 1 || pv.Sources[1].ArtifactAvailable {
		t.Fatalf("missing artifact blocker = %+v", b)
	}
	// execute 执行时刻再校验：同样 CB_009（不依赖前端预检结论）。
	if _, err := env.svc.ExecuteRestore(ctx, actor, &RestoreExecuteReq{RunID: runID, ConfirmRunID: runID}); mustEC(t, err).Symbol() != "CB_009" {
		t.Fatalf("execute with missing artifact = %v", err)
	}
	writeFileT(t, filepath.Join(art, "db-local-shop.sql.gz"), "dump")

	// ③ 落点不可用：path_missing / path_not_dir。
	gone := siteDir + ".gone"
	if err := os.Rename(siteDir, gone); err != nil {
		t.Fatal(err)
	}
	pv, _ = env.svc.PreviewRestore(ctx, runID)
	if pv.Restorable || len(pv.Blockers) != 1 || pv.Blockers[0].Code != "CB_015" ||
		pv.Blockers[0].SourceIndex == nil || *pv.Blockers[0].SourceIndex != 0 || pv.Blockers[0].Reason == nil || *pv.Blockers[0].Reason != "path_missing" {
		t.Fatalf("path_missing blocker = %+v", pv.Blockers)
	}
	if _, err := env.svc.ExecuteRestore(ctx, actor, &RestoreExecuteReq{RunID: runID, ConfirmRunID: runID}); mustEC(t, err).Symbol() != "CB_015" {
		t.Fatalf("execute with missing path = %v", err)
	}
	writeFileT(t, siteDir, "not a dir")
	pv, _ = env.svc.PreviewRestore(ctx, runID)
	if pv.Restorable || len(pv.Blockers) != 1 || pv.Blockers[0].Reason == nil || *pv.Blockers[0].Reason != "path_not_dir" {
		t.Fatalf("path_not_dir blocker = %+v", pv.Blockers)
	}
	if err := os.Remove(siteDir); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(gone, siteDir); err != nil {
		t.Fatal(err)
	}

	// ④ 数据库落点：instance_removed / engine_mismatch。
	env.exec.manifest = manifest(42, "mysql")
	pv, _ = env.svc.PreviewRestore(ctx, runID)
	if pv.Restorable || len(pv.Blockers) != 1 || pv.Blockers[0].Code != "CB_015" || *pv.Blockers[0].SourceIndex != 1 || *pv.Blockers[0].Reason != "instance_removed" {
		t.Fatalf("instance_removed blocker = %+v", pv.Blockers)
	}
	env.exec.manifest = manifest(7, "postgres")
	pv, _ = env.svc.PreviewRestore(ctx, runID)
	if pv.Restorable || len(pv.Blockers) != 1 || *pv.Blockers[0].Reason != "engine_mismatch" || pv.Sources[1].TargetAvailable {
		t.Fatalf("engine_mismatch blocker = %+v", pv.Blockers)
	}
	env.exec.manifest = manifest(7, "mysql")

	// ⑤ 互斥：已有 running 还原记录 → 阻断项 CB_013；execute 返回 CB_013 + runningRestoreRunId。
	runningID, err := env.st.Restore().Create(ctx, storecron.RestoreRun{RunID: runID, JobID: jobID, JobName: "nightly",
		RequestedBy: "admin", Sources: []storecron.RestoreSource{}}, time.Now().UTC())
	if err != nil {
		t.Fatalf("seed running: %v", err)
	}
	pv, _ = env.svc.PreviewRestore(ctx, runID)
	if pv.Restorable || len(pv.Blockers) != 1 || pv.Blockers[0].Code != "CB_013" {
		t.Fatalf("busy blocker = %+v", pv.Blockers)
	}
	ec := mustEC(t, func() error {
		_, e := env.svc.ExecuteRestore(ctx, actor, &RestoreExecuteReq{RunID: runID, ConfirmRunID: runID})
		return e
	}())
	if ec.Symbol() != "CB_013" || mustDataMap(t, ec)["runningRestoreRunId"] == nil {
		t.Fatalf("execute busy = %v data=%v", ec, ec.Data())
	}
	if _, err := env.st.Restore().Finish(ctx, runningID, storecron.RestoreStatusFailure, []storecron.RestoreSource{}, nil, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}

	// ⑥ execute 校验链：CB_007 → CB_011 → CB_012 → CB_001(sources)。
	if _, err := env.svc.ExecuteRestore(ctx, actor, &RestoreExecuteReq{RunID: 9999, ConfirmRunID: 9999}); mustEC(t, err).Symbol() != "CB_007" {
		t.Fatalf("execute missing run = %v", err)
	}
	if _, err := env.svc.PreviewRestore(ctx, 9999); mustEC(t, err).Symbol() != "CB_007" {
		t.Fatalf("preview missing run = %v", err)
	}
	ec = mustEC(t, func() error {
		_, e := env.svc.ExecuteRestore(ctx, actor, &RestoreExecuteReq{RunID: runID, ConfirmRunID: runID + 1})
		return e
	}())
	if ec.Symbol() != "CB_012" {
		t.Fatalf("confirm mismatch = %v", ec)
	}
	ec = mustEC(t, func() error {
		_, e := env.svc.ExecuteRestore(ctx, actor, &RestoreExecuteReq{RunID: runID, ConfirmRunID: runID, Sources: []int{5}})
		return e
	}())
	if ec.Symbol() != "CB_001" {
		t.Fatalf("sources out of range = %v", ec)
	}
	ec = mustEC(t, func() error {
		_, e := env.svc.ExecuteRestore(ctx, actor, &RestoreExecuteReq{RunID: runID, ConfirmRunID: runID, Sources: []int{0, 0}})
		return e
	}())
	if ec.Symbol() != "CB_001" {
		t.Fatalf("sources duplicate = %v", ec)
	}
	// 失败记录不可还原（CB_011 not_success）。
	failRun := seedRun(t, env, jobID, storecron.StatusFailure, "", nil)
	ec = mustEC(t, func() error { _, e := env.svc.PreviewRestore(ctx, failRun); return e }())
	if ec.Symbol() != "CB_011" || mustDataMap(t, ec)["reason"] != "not_success" {
		t.Fatalf("preview failure run = %v data=%v", ec, ec.Data())
	}
	ec = mustEC(t, func() error {
		_, e := env.svc.ExecuteRestore(ctx, actor, &RestoreExecuteReq{RunID: failRun, ConfirmRunID: failRun})
		return e
	}())
	if ec.Symbol() != "CB_011" || mustDataMap(t, ec)["reason"] != "not_success" {
		t.Fatalf("execute failure run = %v data=%v", ec, ec.Data())
	}
	// rsync 目标不可回读（CB_011 target_not_readable）。
	rsyncJobID := seedJob(t, env, "rsyncjob", []storecron.SourceItem{{Type: storecron.SourceSiteDir, Path: siteDir}},
		storecron.TargetRsync, storecron.TargetConfig{Host: "203.0.113.10", Path: "/backups", User: "bk", Port: 22}, 3)
	rsyncRun := seedRun(t, env, rsyncJobID, storecron.StatusSuccess, art, files)
	ec = mustEC(t, func() error { _, e := env.svc.PreviewRestore(ctx, rsyncRun); return e }())
	if ec.Symbol() != "CB_011" || mustDataMap(t, ec)["reason"] != "target_not_readable" {
		t.Fatalf("preview rsync run = %v data=%v", ec, ec.Data())
	}
	if rd, err := env.svc.BackupRunDetail(ctx, rsyncRun); err != nil || rd.Restorable {
		t.Fatalf("rsync run detail restorable = %+v %v", rd, err)
	}
	// restore_run 不存在的 CB_010（rollback / snapshot-delete / detail）。
	if _, err := env.svc.RollbackRestore(ctx, actor, &RestoreRollbackReq{RestoreRunID: 404, ConfirmRestoreRunID: 404}); mustEC(t, err).Symbol() != "CB_010" {
		t.Fatalf("rollback missing = %v", err)
	}
	if _, err := env.svc.DeleteSnapshots(ctx, actor, 404); mustEC(t, err).Symbol() != "CB_010" {
		t.Fatalf("snapshot-delete missing = %v", err)
	}
	if _, err := env.svc.RestoreDetail(ctx, 404); mustEC(t, err).Symbol() != "CB_010" {
		t.Fatalf("detail missing = %v", err)
	}
	// list：status 非法 → CB_001；from 非 RFC3339 → CB_001。
	if _, err := env.svc.ListRestores(ctx, RestoreQuery{Status: "done"}); mustEC(t, err).Symbol() != "CB_001" {
		t.Fatalf("list bad status = %v", err)
	}
	if _, err := env.svc.ListRestores(ctx, RestoreQuery{From: "yesterday"}); mustEC(t, err).Symbol() != "CB_001" {
		t.Fatalf("list bad from = %v", err)
	}
	if lst, err := env.svc.ListRestores(ctx, RestoreQuery{}); err != nil || lst.Total != 1 || len(lst.Items) != 1 || lst.Items[0].Status != storecron.RestoreStatusFailure {
		t.Fatalf("list = %+v %v", lst, err)
	}

	// ⑦ execute 成功提交：仅还原所选源（sources=[0]）→ 异步完成 → full success。
	data, err := env.svc.ExecuteRestore(ctx, actor, &RestoreExecuteReq{RunID: runID, ConfirmRunID: runID, Sources: []int{0}})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if rows := auditRows(t, env.audit, ActionBackupRestoreStarted); len(rows) != 1 {
		t.Fatalf("backup_restore_started rows = %d", len(rows))
	}
	done := waitRestore(t, env, data.RestoreRunID)
	if done.Status != storecron.RestoreStatusSuccess || len(done.Sources) != 1 || done.Sources[0].Index != 0 || done.Sources[0].Status != storecron.RestoreItemSuccess {
		t.Fatalf("restore result = %+v", done)
	}
	if done.RequestedBy != "admin" {
		t.Fatalf("requestedBy = %q", done.RequestedBy)
	}
	if rows := auditRows(t, env.audit, ActionBackupRestoreFinished); len(rows) != 1 {
		t.Fatalf("backup_restore_finished rows = %d", len(rows))
	}
	if b, err := os.ReadFile(filepath.Join(siteDir, "index.html")); err != nil || string(b) != "new" {
		t.Fatalf("site content after restore = %q %v", b, err)
	}
}

// ---- 站点目录还原执行、回退与快照删除 ----

func TestRestoreExecuteSiteDirRollbackAndSnapshots(t *testing.T) {
	dataDir := t.TempDir()
	env := newEnv(t, dataDir)
	env.svc.SetRestoreOps(realRestoreOps())
	ctx := context.Background()
	actor := testActor()

	parent := t.TempDir()
	target := filepath.Join(parent, "site")
	writeFileT(t, filepath.Join(target, "old.txt"), "old")
	writeFileT(t, filepath.Join(target, "keep", "k.txt"), "keep")

	art := t.TempDir()
	writeSiteTar(t, filepath.Join(art, "site-1.tar.gz"), map[string]string{"new.txt": "new", "sub/n.txt": "n"})

	jobID := seedJob(t, env, "nightly", []storecron.SourceItem{{Type: storecron.SourceSiteDir, Path: target}},
		storecron.TargetLocal, storecron.TargetConfig{Path: "/var/backups"}, 3)
	env.exec.manifest = &backupx.Manifest{Sources: []backupx.SourceSpec{{Kind: storecron.SourceSiteDir, Ref: target, Path: target}}}
	runID := seedRun(t, env, jobID, storecron.StatusSuccess, art, []storecron.FileEntry{{Name: "site-1.tar.gz", Size: 10}})

	// 发起还原（强确认=执行记录编号）。
	res, err := env.svc.ExecuteRestore(ctx, actor, &RestoreExecuteReq{RunID: runID, ConfirmRunID: runID})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	done := waitRestore(t, env, res.RestoreRunID)
	if done.Status != storecron.RestoreStatusSuccess || done.FinishedAt == nil {
		t.Fatalf("restore = %+v", done)
	}
	// 目录已换入：新内容在、旧内容不在；同盘暂存/旧目录已清理。
	if b, err := os.ReadFile(filepath.Join(target, "new.txt")); err != nil || string(b) != "new" {
		t.Fatalf("new.txt = %q %v", b, err)
	}
	if _, err := os.Stat(filepath.Join(target, "old.txt")); err == nil {
		t.Fatal("old.txt must be gone after swap-in")
	}
	if _, err := os.Stat(filepath.Join(target, "keep")); err == nil {
		t.Fatal("old keep dir must be gone after swap-in")
	}
	entries, _ := os.ReadDir(parent)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".dougong-restore") {
			t.Fatalf("staging/old dir left behind: %s", e.Name())
		}
	}
	// 恢复前快照：{数据目录}/restore-snapshots/{restoreRunId}/0.tar.gz 且为旧内容。
	snapPath := filepath.Join(dataDir, "restore-snapshots", i64s(res.RestoreRunID), "0.tar.gz")
	if _, err := os.Stat(snapPath); err != nil {
		t.Fatalf("snapshot missing: %v", err)
	}
	extractDir := t.TempDir()
	if _, err := realRestoreOps().ExtractSiteDir(ctx, snapPath, extractDir); err != nil {
		t.Fatalf("snapshot extract: %v", err)
	}
	if b, err := os.ReadFile(filepath.Join(extractDir, "old.txt")); err != nil || string(b) != "old" {
		t.Fatalf("snapshot content = %q %v", b, err)
	}

	// 审计：started + finished 各 1 行。
	if rows := auditRows(t, env.audit, ActionBackupRestoreStarted); len(rows) != 1 {
		t.Fatalf("backup_restore_started rows = %d", len(rows))
	}
	if rows := auditRows(t, env.audit, ActionBackupRestoreFinished); len(rows) != 1 {
		t.Fatalf("backup_restore_finished rows = %d", len(rows))
	}

	// 详情：接口形态不含快照物理路径 / 内部字段（§4.4.1）。
	detail, err := env.svc.RestoreDetail(ctx, res.RestoreRunID)
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	if detail.Status != storecron.RestoreStatusSuccess || !detail.SnapshotAvailable || !detail.CanRollback || len(detail.Sources) != 1 {
		t.Fatalf("detail = %+v", detail)
	}
	src := detail.Sources[0]
	if src.Index != 0 || src.Type != storecron.SourceSiteDir || src.Path == nil || *src.Path != target ||
		src.Status != storecron.RestoreItemSuccess || src.Snapshot == nil || src.Snapshot.State != storecron.SnapshotAvailable || src.Snapshot.Size <= 0 ||
		src.Artifact.Name != "site-1.tar.gz" {
		t.Fatalf("detail source = %+v", src)
	}
	raw, _ := json.Marshal(detail)
	for _, leak := range []string{"restore-snapshots", `"_path"`, `"_dir"`, `"_siteDir"`, `"_sourceSnapshotPath"`, `"_stage"`} {
		if strings.Contains(string(raw), leak) {
			t.Fatalf("detail JSON leaked %q: %s", leak, raw)
		}
	}
	// backup-run/detail：v2.4 additive 字段 restorable / restoreCount。
	rd, err := env.svc.BackupRunDetail(ctx, runID)
	if err != nil || !rd.Restorable || rd.RestoreCount != 1 {
		t.Fatalf("run detail = %+v %v", rd, err)
	}
	// 列表：倒序、摘要计数、snapshotAvailable、筛选。
	lst, err := env.svc.ListRestores(ctx, RestoreQuery{JobID: jobID, RunID: runID, Status: storecron.RestoreStatusSuccess})
	if err != nil || lst.Total != 1 || len(lst.Items) != 1 {
		t.Fatalf("list = %+v %v", lst, err)
	}
	if it := lst.Items[0]; it.ID != res.RestoreRunID || it.Summary.Success != 1 || !it.SnapshotAvailable || it.DurationMs == nil || it.RollbackOf != nil || it.RequestedBy != "admin" {
		t.Fatalf("list item = %+v", it)
	}

	// snapshot-delete：running 记录不可删（CB_013 data.reason=restore_running）。
	waitingID, err := env.st.Restore().Create(ctx, storecron.RestoreRun{RunID: 9999, JobID: jobID, JobName: "nightly",
		RequestedBy: "admin", Sources: []storecron.RestoreSource{}}, time.Now().UTC())
	if err != nil {
		t.Fatalf("seed running restore: %v", err)
	}
	ec := mustEC(t, func() error { _, e := env.svc.DeleteSnapshots(ctx, actor, waitingID); return e }())
	if ec.Symbol() != "CB_013" || mustDataMap(t, ec)["reason"] != "restore_running" {
		t.Fatalf("delete running snapshots = %v data=%v", ec, ec.Data())
	}
	if _, err := env.st.Restore().Finish(ctx, waitingID, storecron.RestoreStatusFailure, []storecron.RestoreSource{}, nil, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}

	// 回退：强确认不一致 → CB_012；一致 → 新记录 rollback_of=原记录，以快照换回旧内容。
	if _, err := env.svc.RollbackRestore(ctx, actor, &RestoreRollbackReq{RestoreRunID: res.RestoreRunID, ConfirmRestoreRunID: res.RestoreRunID + 3}); mustEC(t, err).Symbol() != "CB_012" {
		t.Fatalf("rollback confirm mismatch = %v", err)
	}
	rb, err := env.svc.RollbackRestore(ctx, actor, &RestoreRollbackReq{RestoreRunID: res.RestoreRunID, ConfirmRestoreRunID: res.RestoreRunID})
	if err != nil {
		t.Fatalf("rollback: %v", err)
	}
	if rows := auditRows(t, env.audit, ActionBackupRestoreRolledBack); len(rows) != 1 {
		t.Fatalf("backup_restore_rolled_back rows = %d", len(rows))
	}
	rbDone := waitRestore(t, env, rb.RestoreRunID)
	if rbDone.Status != storecron.RestoreStatusSuccess || rbDone.RollbackOf == nil || *rbDone.RollbackOf != res.RestoreRunID {
		t.Fatalf("rollback result = %+v", rbDone)
	}
	if rows := auditRows(t, env.audit, ActionBackupRestoreFinished); len(rows) != 2 {
		t.Fatalf("backup_restore_finished rows = %d, want 2 (restore + rollback)", len(rows))
	}
	// 旧内容恢复、新内容移除。
	if b, err := os.ReadFile(filepath.Join(target, "old.txt")); err != nil || string(b) != "old" {
		t.Fatalf("old.txt after rollback = %q %v", b, err)
	}
	if _, err := os.Stat(filepath.Join(target, "new.txt")); err == nil {
		t.Fatal("new.txt must be gone after rollback")
	}
	// 回退终态 success → 原快照删除并置 deleted；原记录不可再回退（CB_014）。
	// 原快照清理在回退终态提交之后执行：等待其收敛。
	waitFor(t, "rolled-back snapshots deleted", func() bool {
		orig, _ := env.st.Restore().GetByID(ctx, res.RestoreRunID)
		return orig != nil && orig.Sources[0].Snapshot != nil && orig.Sources[0].Snapshot.State == storecron.SnapshotDeleted
	})
	orig, _ := env.st.Restore().GetByID(ctx, res.RestoreRunID)
	if orig.Sources[0].Snapshot == nil || orig.Sources[0].Snapshot.State != storecron.SnapshotDeleted {
		t.Fatalf("orig snapshot after rollback = %+v", orig.Sources[0].Snapshot)
	}
	if _, err := os.Stat(snapPath); err == nil {
		t.Fatal("orig snapshot file must be deleted after successful rollback")
	}
	if _, err := env.svc.RollbackRestore(ctx, actor, &RestoreRollbackReq{RestoreRunID: res.RestoreRunID, ConfirmRestoreRunID: res.RestoreRunID}); mustEC(t, err).Symbol() != "CB_014" {
		t.Fatalf("rollback after deleted = %v", err)
	}
	// 回退记录自身无快照：snapshot-delete 幂等成功 removed=0 且不写审计。
	del, err := env.svc.DeleteSnapshots(ctx, actor, rb.RestoreRunID)
	if err != nil || del.Removed != 0 {
		t.Fatalf("delete rollback snapshots = %+v %v", del, err)
	}
	if rows := auditRows(t, env.audit, ActionBackupSnapshotRemoved); len(rows) != 0 {
		t.Fatalf("idempotent delete wrote audit rows: %d", len(rows))
	}
	// restoreCount 计入回退记录（run_id 同源）。
	if rd, _ := env.svc.BackupRunDetail(ctx, runID); rd.RestoreCount != 2 {
		t.Fatalf("restoreCount = %d, want 2", rd.RestoreCount)
	}
	// rollbackOnly 过滤。
	if lst, _ := env.svc.ListRestores(ctx, RestoreQuery{RollbackOnly: true}); lst.Total != 1 || lst.Items[0].ID != rb.RestoreRunID || lst.Items[0].RollbackOf == nil || *lst.Items[0].RollbackOf != res.RestoreRunID {
		t.Fatalf("rollbackOnly list = %+v", lst)
	}
}

func TestRestoreSnapshotDeleteAndExpiry(t *testing.T) {
	dataDir := t.TempDir()
	env := newEnv(t, dataDir)
	env.svc.SetRestoreOps(realRestoreOps())
	ctx := context.Background()
	actor := testActor()

	target := filepath.Join(t.TempDir(), "site")
	writeFileT(t, filepath.Join(target, "old.txt"), "old")
	art := t.TempDir()
	writeSiteTar(t, filepath.Join(art, "site-1.tar.gz"), map[string]string{"new.txt": "new"})
	jobID := seedJob(t, env, "nightly", []storecron.SourceItem{{Type: storecron.SourceSiteDir, Path: target}},
		storecron.TargetLocal, storecron.TargetConfig{Path: "/var/backups"}, 3)
	env.exec.manifest = &backupx.Manifest{Sources: []backupx.SourceSpec{{Kind: storecron.SourceSiteDir, Ref: target, Path: target}}}
	runID := seedRun(t, env, jobID, storecron.StatusSuccess, art, []storecron.FileEntry{{Name: "site-1.tar.gz", Size: 10}})

	res, err := env.svc.ExecuteRestore(ctx, actor, &RestoreExecuteReq{RunID: runID, ConfirmRunID: runID})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if done := waitRestore(t, env, res.RestoreRunID); done.Status != storecron.RestoreStatusSuccess {
		t.Fatalf("restore = %+v", done)
	}
	snapDir := filepath.Join(dataDir, "restore-snapshots", i64s(res.RestoreRunID))
	if _, err := os.Stat(snapDir); err != nil {
		t.Fatalf("snapshot dir missing: %v", err)
	}

	// 手动删除快照：removed=1、目录删除、状态 deleted、审计 1 行；再次删除幂等 removed=0。
	del, err := env.svc.DeleteSnapshots(ctx, actor, res.RestoreRunID)
	if err != nil || del.Removed != 1 || del.RestoreRunID != res.RestoreRunID {
		t.Fatalf("delete snapshots = %+v %v", del, err)
	}
	if _, err := os.Stat(snapDir); err == nil {
		t.Fatal("snapshot dir must be removed")
	}
	if rows := auditRows(t, env.audit, ActionBackupSnapshotRemoved); len(rows) != 1 {
		t.Fatalf("backup_snapshot_removed rows = %d", len(rows))
	}
	detail, _ := env.svc.RestoreDetail(ctx, res.RestoreRunID)
	if detail.SnapshotAvailable || detail.CanRollback || detail.Sources[0].Snapshot == nil || detail.Sources[0].Snapshot.State != storecron.SnapshotDeleted {
		t.Fatalf("detail after delete = %+v", detail)
	}
	if del2, err := env.svc.DeleteSnapshots(ctx, actor, res.RestoreRunID); err != nil || del2.Removed != 0 {
		t.Fatalf("idempotent delete = %+v %v", del2, err)
	}
	if rows := auditRows(t, env.audit, ActionBackupSnapshotRemoved); len(rows) != 1 {
		t.Fatalf("idempotent delete must not write audit, rows = %d", len(rows))
	}
	// 手动删除后回退 → CB_014。
	if _, err := env.svc.RollbackRestore(ctx, actor, &RestoreRollbackReq{RestoreRunID: res.RestoreRunID, ConfirmRestoreRunID: res.RestoreRunID}); mustEC(t, err).Symbol() != "CB_014" {
		t.Fatalf("rollback after delete = %v", err)
	}

	// 到期清理：终态距今 ≥7 天的 available 快照 → expired + 文件删除 + 审计；未到期的不动。
	now := time.Now().UTC()
	freshSnap := filepath.Join(dataDir, "restore-snapshots", "900", "0.tar.gz")
	writeFileT(t, freshSnap, "fresh")
	oldSnap := filepath.Join(dataDir, "restore-snapshots", "901", "0.tar.gz")
	writeFileT(t, oldSnap, "old")
	mkDone := func(runID int64, snapPath, state string, finished time.Time) int64 {
		id, err := env.st.Restore().Create(ctx, storecron.RestoreRun{RunID: runID, JobID: 1, JobName: "j", RequestedBy: "admin", Sources: []storecron.RestoreSource{
			{Index: 0, Type: storecron.SourceSiteDir, Ref: "/srv/s", Path: strPtrOf("/srv/s"), Status: storecron.RestoreItemSuccess, SiteDir: true,
				Snapshot: &storecron.RestoreSnapshot{Size: 5, State: state, Path: snapPath, Dir: snapPath}},
		}}, finished.Add(-time.Minute))
		if err != nil {
			t.Fatalf("seed restore: %v", err)
		}
		if _, err := env.st.Restore().Finish(ctx, id, storecron.RestoreStatusSuccess, []storecron.RestoreSource{
			{Index: 0, Type: storecron.SourceSiteDir, Ref: "/srv/s", Path: strPtrOf("/srv/s"), Status: storecron.RestoreItemSuccess, SiteDir: true,
				Snapshot: &storecron.RestoreSnapshot{Size: 5, State: state, Path: snapPath, Dir: snapPath}},
		}, nil, finished); err != nil {
			t.Fatalf("finish seed restore: %v", err)
		}
		return id
	}
	oldID := mkDone(51, oldSnap, storecron.SnapshotAvailable, now.Add(-8*24*time.Hour))
	freshID := mkDone(52, freshSnap, storecron.SnapshotAvailable, now.Add(-6*24*time.Hour))
	n, err := env.svc.cleanupExpiredSnapshots(ctx)
	if err != nil || n != 1 {
		t.Fatalf("cleanup expired n=%d err=%v", n, err)
	}
	oldRun, _ := env.st.Restore().GetByID(ctx, oldID)
	if oldRun.Sources[0].Snapshot.State != storecron.SnapshotExpired {
		t.Fatalf("old snapshot state = %+v", oldRun.Sources[0].Snapshot)
	}
	if _, err := os.Stat(oldSnap); err == nil {
		t.Fatal("expired snapshot file must be removed")
	}
	freshRun, _ := env.st.Restore().GetByID(ctx, freshID)
	if freshRun.Sources[0].Snapshot.State != storecron.SnapshotAvailable {
		t.Fatalf("fresh snapshot state = %+v", freshRun.Sources[0].Snapshot)
	}
	if _, err := os.Stat(freshSnap); err != nil {
		t.Fatalf("fresh snapshot must be kept: %v", err)
	}
	if rows := auditRows(t, env.audit, ActionBackupSnapshotsExpired); len(rows) != 1 {
		t.Fatalf("backup_snapshots_expired rows = %d", len(rows))
	}
	// 详情：expired 快照不再可回退。
	if d, _ := env.svc.RestoreDetail(ctx, oldID); d.SnapshotAvailable || d.CanRollback {
		t.Fatalf("expired detail = %+v", d)
	}
}

// ---- 失败阶段标注（D-22 / D-24：拒绝符号链接条目 → [extract]，目标未被改动）----

func TestRestoreExtractStageFailureKeepsTarget(t *testing.T) {
	env := newEnv(t, t.TempDir())
	env.svc.SetRestoreOps(realRestoreOps())
	ctx := context.Background()
	actor := testActor()

	parent := t.TempDir()
	target := filepath.Join(parent, "site")
	writeFileT(t, filepath.Join(target, "old.txt"), "old")
	art := t.TempDir()
	writeRawTar(t, filepath.Join(art, "site-1.tar.gz"), []tarSpec{
		{name: "new.txt", body: "new"},
		{name: "escape", typ: tar.TypeSymlink, link: "/etc/passwd"},
	})
	jobID := seedJob(t, env, "nightly", []storecron.SourceItem{{Type: storecron.SourceSiteDir, Path: target}},
		storecron.TargetLocal, storecron.TargetConfig{Path: "/var/backups"}, 3)
	env.exec.manifest = &backupx.Manifest{Sources: []backupx.SourceSpec{{Kind: storecron.SourceSiteDir, Ref: target, Path: target}}}
	runID := seedRun(t, env, jobID, storecron.StatusSuccess, art, []storecron.FileEntry{{Name: "site-1.tar.gz", Size: 10}})

	// 预检不阻断（产物存在、落点可用），失败发生在执行期 extract 阶段。
	res, err := env.svc.ExecuteRestore(ctx, actor, &RestoreExecuteReq{RunID: runID, ConfirmRunID: runID})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	done := waitRestore(t, env, res.RestoreRunID)
	if done.Status != storecron.RestoreStatusFailure || done.ErrorMessage == nil {
		t.Fatalf("restore = %+v", done)
	}
	src := done.Sources[0]
	if src.Status != storecron.RestoreItemFailure || src.Stage != storecron.RestoreStageExtract ||
		!strings.HasPrefix(src.Error, "[extract] ") || !strings.Contains(src.Error, "link entries") {
		t.Fatalf("failed source = %+v", src)
	}
	// 目标未被改动（先快照后换入：解压失败发生在换入之前）。
	if b, err := os.ReadFile(filepath.Join(target, "old.txt")); err != nil || string(b) != "old" {
		t.Fatalf("target modified on extract failure: %q %v", b, err)
	}
	if _, err := os.Stat(filepath.Join(target, "new.txt")); err == nil {
		t.Fatal("partial staging content must not be swapped in")
	}
	// 暂存目录已清理；快照仍 available（可对失败记录发起回退）。
	if entries, _ := os.ReadDir(parent); len(entries) != 1 || entries[0].Name() != "site" {
		t.Fatalf("leftover staging dirs: %v", entries)
	}
	detail, err := env.svc.RestoreDetail(ctx, res.RestoreRunID)
	if err != nil || detail.Status != storecron.RestoreStatusFailure || !detail.SnapshotAvailable || !detail.CanRollback {
		t.Fatalf("detail = %+v %v", detail, err)
	}
	if detail.ErrorMessage == nil || detail.Sources[0].Status != storecron.RestoreItemFailure {
		t.Fatalf("detail error = %+v", detail)
	}
}

// ---- 启动恢复善后（2.3：孤儿 running → failure + 审计 + 残留目录善后）----

func TestRecoverRestoreOrphansAndTidyDirs(t *testing.T) {
	dataDir := t.TempDir()
	env := newEnv(t, dataDir)
	ctx := context.Background()
	parent := t.TempDir()
	target := filepath.Join(parent, "site")
	writeFileT(t, filepath.Join(target, "old.txt"), "old")
	srcOf := func(path, status string) []storecron.RestoreSource {
		return []storecron.RestoreSource{{
			Index: 0, Type: storecron.SourceSiteDir, Ref: path, Path: strPtrOf(path),
			Status: status, SiteDir: true, Artifact: storecron.FileEntry{Name: "site-1.tar.gz"},
		}}
	}

	id, err := env.st.Restore().Create(ctx, storecron.RestoreRun{RunID: 1, JobID: 1, JobName: "j", RequestedBy: "admin",
		Sources: srcOf(target, storecron.RestoreItemRunning)}, time.Now().UTC().Add(-time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	// 模拟两次改名之间进程中断：旧目录在、目标缺失、同盘暂存残留。
	old := filepath.Join(parent, restoreOldPrefix+i64s(id)+"-0")
	staging := filepath.Join(parent, restoreStagingPrefix+i64s(id)+"-0")
	if err := os.Rename(target, old); err != nil {
		t.Fatal(err)
	}
	writeFileT(t, filepath.Join(staging, "partial.txt"), "partial")

	n, err := env.svc.RecoverRestoreOrphans(ctx)
	if err != nil || n != 1 {
		t.Fatalf("recover n=%d err=%v", n, err)
	}
	r, _ := env.st.Restore().GetByID(ctx, id)
	if r.Status != storecron.RestoreStatusFailure || r.ErrorMessage == nil || *r.ErrorMessage != OrphanRunMessage ||
		r.FinishedAt == nil || r.Sources[0].Status != storecron.RestoreItemFailure {
		t.Fatalf("orphan record = %+v", r)
	}
	rows := auditRows(t, env.audit, ActionBackupRestoreFinished)
	if len(rows) != 1 || rows[0].Source != auditsvc.SourceSystem || rows[0].Result != auditsvc.ResultSuccess || rows[0].Category != auditsvc.CategoryChange {
		t.Fatalf("orphan audit = %+v", rows)
	}
	// 旧目录改回目标（内容保持）；暂存清理。
	if b, err := os.ReadFile(filepath.Join(target, "old.txt")); err != nil || string(b) != "old" {
		t.Fatalf("target recovered = %q %v", b, err)
	}
	if _, err := os.Stat(old); err == nil {
		t.Fatal("old dir must be renamed back to target")
	}
	if _, err := os.Stat(staging); err == nil {
		t.Fatal("staging dir must be removed")
	}
	if orphans, _ := env.st.Restore().ListRunning(ctx); len(orphans) != 0 {
		t.Fatalf("running after recover = %+v", orphans)
	}
	// 再次调用幂等：无孤儿、无新审计。
	if n2, err := env.svc.RecoverRestoreOrphans(ctx); err != nil || n2 != 0 {
		t.Fatalf("second recover n=%d err=%v", n2, err)
	}
	if rows := auditRows(t, env.audit, ActionBackupRestoreFinished); len(rows) != 1 {
		t.Fatalf("idempotent recover must not add audit rows: %d", len(rows))
	}

	// 第二种残留：旧目录存在且目标仍在（换入完成后清理失败）、暂存残留 → 旧目录与暂存清理，
	// 目标保持当前内容。
	target2 := filepath.Join(parent, "site2")
	writeFileT(t, filepath.Join(target2, "cur.txt"), "cur")
	id2, err := env.st.Restore().Create(ctx, storecron.RestoreRun{RunID: 2, JobID: 1, JobName: "j", RequestedBy: "admin",
		Sources: srcOf(target2, storecron.RestoreItemPending)}, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	old2 := filepath.Join(parent, restoreOldPrefix+i64s(id2)+"-0")
	writeFileT(t, filepath.Join(old2, "stale.txt"), "stale")
	staging2 := filepath.Join(parent, restoreStagingPrefix+i64s(id2)+"-0")
	writeFileT(t, filepath.Join(staging2, "x.txt"), "x")
	if n, err := env.svc.RecoverRestoreOrphans(ctx); err != nil || n != 1 {
		t.Fatalf("second phase recover n=%d err=%v", n, err)
	}
	if _, err := os.Stat(old2); err == nil {
		t.Fatal("stale old dir must be removed when target exists")
	}
	if _, err := os.Stat(staging2); err == nil {
		t.Fatal("staging dir must be removed")
	}
	if b, err := os.ReadFile(filepath.Join(target2, "cur.txt")); err != nil || string(b) != "cur" {
		t.Fatalf("target2 must be kept: %q %v", b, err)
	}
}

// ---- §4.2.6 S3 代际轮转回归 ----

// failDeleteS3 包装 memS3：对包含 failSub 的键 Delete 返回错误（删除失败注入）。
type failDeleteS3 struct {
	*memS3
	failSub string
}

func (f *failDeleteS3) Delete(ctx context.Context, key string) error {
	if f.failSub != "" && strings.Contains(key, f.failSub) {
		return errors.New("simulated delete failure")
	}
	return f.memS3.Delete(ctx, key)
}

// s3SiteJobEnv 装配 S3 站点目录任务 + 真实还原通道（s3Dial 注入 memS3）。
func s3SiteJobEnv(t *testing.T, dataDir, src string, retention int) (*testEnv, *memS3, int64) {
	t.Helper()
	env := newEnv(t, dataDir)
	mem := &memS3{}
	env.svc.s3Dial = func(s3Conn) (s3API, error) { return mem, nil }
	env.svc.SetRestoreOps(realRestoreOps())
	enc, err := env.svc.sealSecret("test-only-secret")
	if err != nil {
		t.Fatalf("seal s3 secret: %v", err)
	}
	jobID := seedJob(t, env, "s3site", []storecron.SourceItem{{Type: storecron.SourceSiteDir, Path: src}},
		storecron.TargetS3, storecron.TargetConfig{
			Endpoint: "https://s3.example.com", Bucket: "demo-bucket", Region: "us-east-1",
			AccessKey: "AKIDEXAMPLE", SecretEnc: enc,
		}, retention)
	return env, mem, jobID
}

func TestS3RotationKeepsReachableObjects(t *testing.T) {
	src := t.TempDir()
	writeFileT(t, filepath.Join(src, "a.txt"), "a") // 跨代际未变化
	writeFileT(t, filepath.Join(src, "b.txt"), "b1")
	env, mem, jobID := s3SiteJobEnv(t, t.TempDir(), src, 2)
	ctx := context.Background()

	wctx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- env.svc.RunExecutor(wctx) }()
	defer func() {
		cancel()
		if err := <-done; err != nil {
			t.Fatalf("RunExecutor returned %v", err)
		}
	}()
	runOnce := func(n int, b string) int64 {
		t.Helper()
		writeFileT(t, filepath.Join(src, "b.txt"), b)
		res, err := env.svc.RunBackupJob(ctx, nil, jobID)
		if err != nil {
			t.Fatalf("run %d: %v", n, err)
		}
		waitForRunStatus(t, env, res.RunID, storecron.StatusSuccess)
		return res.RunID
	}
	run1 := runOnce(1, "b1")
	run2 := runOnce(2, "b2")
	run3 := runOnce(3, "b3")
	if env.exec.calls != 0 {
		t.Fatalf("dir-only s3 job must not call the database executor: calls=%d", env.exec.calls)
	}
	countSuffix := func(suffix string) int {
		n := 0
		for _, k := range mem.keys() {
			if strings.HasSuffix(k, suffix) {
				n++
			}
		}
		return n
	}
	// 轮转产物清理在终态提交之后执行（cleanupArtifacts）：等待不可达对象删除收敛。
	waitFor(t, "s3 rotation after 3rd run", func() bool {
		rec, err := env.svc.readS3RunRecord(run1)
		return err == nil && len(rec.Keys) == 1
	})
	// 轮转后保留 run2 / run3（保留份数 2），run1 记录已删。
	runs, _, err := env.st.Run().Search(ctx, storecron.RunFilter{JobID: &jobID}, 0, 10)
	if err != nil || len(runs) != 2 || runs[0].ID != run3 || runs[1].ID != run2 {
		t.Fatalf("retained runs = %+v total=%d err=%v", runs, len(runs), err)
	}
	// ① 保留记录的可达对象全部仍在：a.txt 仅由被删代际 run1 持有 → 保留；b.txt / index.json 各两代。
	if n := countSuffix("/dir/0/a.txt"); n != 1 {
		t.Fatalf("a.txt objects = %d, want 1 (kept from rotated generation): %v", n, mem.keys())
	}
	if n := countSuffix("/dir/0/b.txt"); n != 2 {
		t.Fatalf("b.txt objects = %d, want 2: %v", n, mem.keys())
	}
	if n := countSuffix("/index.json"); n != 2 {
		t.Fatalf("index.json objects = %d, want 2: %v", n, mem.keys())
	}
	// ② 不可达对象已删除：run1 的 b.txt 与 index.json；run1 记录收窄为仅 [a.txt]。
	rec1, err := env.svc.readS3RunRecord(run1)
	if err != nil {
		t.Fatalf("orphan record run1: %v", err)
	}
	if len(rec1.Keys) != 1 || !strings.HasSuffix(rec1.Keys[0], "/dir/0/a.txt") {
		t.Fatalf("run1 record keys after rotation = %v, want only a.txt", rec1.Keys)
	}
	prefix1 := rec1.Prefix
	if _, ok := mem.objects[prefix1+"/dir/0/b.txt"]; ok {
		t.Fatal("unreachable b.txt of rotated generation must be deleted")
	}
	if _, ok := mem.objects[prefix1+"/index.json"]; ok {
		t.Fatal("unreachable index.json of rotated generation must be deleted")
	}
	if _, ok := mem.objects[prefix1+"/dir/0/a.txt"]; !ok {
		t.Fatal("reachable a.txt of rotated generation must be kept")
	}
	// ③ 保留记录 preview：restorable=true、无 artifact_missing 阻断项。
	for _, id := range []int64{run2, run3} {
		pv, err := env.svc.PreviewRestore(ctx, id)
		if err != nil {
			t.Fatalf("preview run %d: %v", id, err)
		}
		if !pv.Restorable || len(pv.Blockers) != 0 || len(pv.Sources) != 1 || !pv.Sources[0].ArtifactAvailable {
			t.Fatalf("preview run %d = %+v", id, pv)
		}
	}
	// 还原取回（代际清单重建）：run3 的完整站点目录 = a.txt（来自 run1 代际）+ b.txt（run3 代际）。
	run3Row, _ := env.st.Run().GetByID(ctx, run3)
	staging := t.TempDir()
	if n, err := env.svc.fetchS3Dir(ctx, run3Row, 0, staging); err != nil || n != 2 {
		t.Fatalf("fetchS3Dir n=%d err=%v", n, err)
	}
	if b, _ := os.ReadFile(filepath.Join(staging, "a.txt")); string(b) != "a" {
		t.Fatalf("a.txt via generational plan = %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(staging, "b.txt")); string(b) != "b3" {
		t.Fatalf("b.txt via generational plan = %q", b)
	}

	// ④ 第四代：run2 成为 victim，其 b.txt / index.json 均不可达 → 删除并移除孤儿记录；
	// a.txt 仍由 run1 孤儿记录持有 → 保留。
	run4 := runOnce(4, "b4")
	waitFor(t, "s3 rotation after 4th run", func() bool {
		_, err := env.svc.readS3RunRecord(run2)
		return os.IsNotExist(err)
	})
	if n := countSuffix("/dir/0/a.txt"); n != 1 {
		t.Fatalf("a.txt objects after 4th run = %d: %v", n, mem.keys())
	}
	if n := countSuffix("/dir/0/b.txt"); n != 2 {
		t.Fatalf("b.txt objects after 4th run = %d: %v", n, mem.keys())
	}
	if n := countSuffix("/index.json"); n != 2 {
		t.Fatalf("index.json objects after 4th run = %d: %v", n, mem.keys())
	}
	if _, err := env.svc.readS3RunRecord(run2); !os.IsNotExist(err) {
		t.Fatalf("run2 record must be removed once all its objects are unreachable: %v", err)
	}
	if pv, err := env.svc.PreviewRestore(ctx, run4); err != nil || !pv.Restorable || len(pv.Blockers) != 0 {
		t.Fatalf("preview run4 = %+v %v", pv, err)
	}
	if pv, err := env.svc.PreviewRestore(ctx, run3); err != nil || !pv.Restorable || len(pv.Blockers) != 0 {
		t.Fatalf("preview run3 after 4th run = %+v %v", pv, err)
	}
	// 启动收敛：孤儿记录（run1）触发一次可达性收敛（幂等，不误删可达对象）。
	if n, err := env.svc.RecoverS3Orphans(ctx); err != nil || n != 1 {
		t.Fatalf("recover s3 orphans n=%d err=%v", n, err)
	}
	if n := countSuffix("/dir/0/a.txt"); n != 1 {
		t.Fatalf("a.txt after convergence = %d: %v", n, mem.keys())
	}
	if rows := auditRows(t, env.audit, ActionBackupRotated); len(rows) != 2 {
		t.Fatalf("backup_rotated rows = %d, want 2", len(rows))
	}
}

// 删除失败收敛：轮转中部分对象删除失败 → 记录保持原样（下次重试）；再次收敛后删除剩余
// 不可达对象并收窄记录。
func TestS3RotationDeleteFailureConvergesLater(t *testing.T) {
	src := t.TempDir()
	writeFileT(t, filepath.Join(src, "a.txt"), "a")
	writeFileT(t, filepath.Join(src, "b.txt"), "b1")
	env, mem, jobID := s3SiteJobEnv(t, t.TempDir(), src, 2)
	ctx := context.Background()
	failing := &failDeleteS3{memS3: mem, failSub: "/index.json"}
	var mu sync.Mutex
	useFailing := false
	env.svc.s3Dial = func(s3Conn) (s3API, error) {
		mu.Lock()
		defer mu.Unlock()
		if useFailing {
			return failing, nil
		}
		return mem, nil
	}
	wctx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- env.svc.RunExecutor(wctx) }()
	defer func() { cancel(); <-done }()
	runOnce := func(n int, b string) int64 {
		t.Helper()
		writeFileT(t, filepath.Join(src, "b.txt"), b)
		res, err := env.svc.RunBackupJob(ctx, nil, jobID)
		if err != nil {
			t.Fatalf("run %d: %v", n, err)
		}
		waitForRunStatus(t, env, res.RunID, storecron.StatusSuccess)
		return res.RunID
	}
	run1 := runOnce(1, "b1")
	rec1Initial, err := env.svc.readS3RunRecord(run1)
	if err != nil {
		t.Fatalf("run1 record: %v", err)
	}
	runOnce(2, "b2")
	mu.Lock()
	useFailing = true
	mu.Unlock()
	runOnce(3, "b3")
	waitFor(t, "partial s3 rotation under delete failure", func() bool {
		mem.mu.Lock()
		defer mem.mu.Unlock()
		_, ok := mem.objects[rec1Initial.Prefix+"/dir/0/b.txt"]
		return !ok
	})

	// 删除 index.json 失败：b.txt 已删，index.json 残留；记录保持原样（3 键）。
	rec1, err := env.svc.readS3RunRecord(run1)
	if err != nil {
		t.Fatalf("run1 record: %v", err)
	}
	if len(rec1.Keys) != 3 {
		t.Fatalf("run1 record keys = %v, want 3 (kept for retry)", rec1.Keys)
	}
	if _, ok := mem.objects[rec1.Prefix+"/index.json"]; !ok {
		t.Fatal("failed delete must leave index.json in place")
	}
	if _, ok := mem.objects[rec1.Prefix+"/dir/0/b.txt"]; ok {
		t.Fatal("b.txt delete should have succeeded")
	}
	// 恢复后启动收敛：残留的不可达 index.json 删除、记录收窄为 [a.txt]。
	mu.Lock()
	useFailing = false
	mu.Unlock()
	if n, err := env.svc.RecoverS3Orphans(ctx); err != nil || n != 1 {
		t.Fatalf("recover s3 orphans n=%d err=%v", n, err)
	}
	rec1, _ = env.svc.readS3RunRecord(run1)
	if len(rec1.Keys) != 1 || !strings.HasSuffix(rec1.Keys[0], "/dir/0/a.txt") {
		t.Fatalf("run1 keys after convergence = %v", rec1.Keys)
	}
	if _, ok := mem.objects[rec1.Prefix+"/index.json"]; ok {
		t.Fatal("index.json must be deleted after convergence")
	}
	if _, ok := mem.objects[rec1.Prefix+"/dir/0/a.txt"]; !ok {
		t.Fatal("reachable a.txt must survive convergence")
	}
}
