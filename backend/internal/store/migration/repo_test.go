package migration_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/store"
	storemig "github.com/dougong/dougong/backend/internal/store/migration"
)

func openMigDB(t *testing.T) (*sql.DB, context.Context) {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := store.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db, ctx
}

func strp(s string) *string { return &s }
func i64p(v int64) *int64   { return &v }

// TestMigrate049Schema 验证迁移 049 全新安装后表/索引/CHECK/互斥唯一索引。
func TestMigrate049Schema(t *testing.T) {
	db, ctx := openMigDB(t)
	// 表存在且为空。
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM migration_task`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("migration_task count = %d err=%v", n, err)
	}
	for _, idx := range []string{"idx_migration_task_status", "idx_migration_task_created",
		"idx_migration_task_related", "idx_migration_task_inflight"} {
		var c int
		if err := db.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = ?`, idx).Scan(&c); err != nil || c != 1 {
			t.Fatalf("index %s missing (c=%d err=%v)", idx, c, err)
		}
	}
	repo := storemig.New(db).Task()
	now := time.Now().UTC()
	id1, err := repo.Create(ctx, storemig.Task{Action: storemig.ActionApply, RequestedBy: "admin", CreatedAt: now})
	if err != nil || id1 <= 0 {
		t.Fatalf("create pending: id=%d err=%v", id1, err)
	}
	// 第二条 pending 被部分唯一索引拒绝（全机单任务互斥 I-01）。
	if _, err := repo.Create(ctx, storemig.Task{Action: storemig.ActionCleanup, RequestedBy: "admin", CreatedAt: now}); err == nil {
		t.Fatal("second pending insert must fail due to inflight unique index")
	}
	// CHECK 约束：非法 action / status / source 被拒。
	for _, tc := range []storemig.Task{
		{Action: "bogus", RequestedBy: "admin"},
		{Action: storemig.ActionApply, Source: "bogus", RequestedBy: "admin"},
	} {
		task := tc
		task.Status = storemig.StatusSucceeded
		if _, err := repo.Create(ctx, task); err == nil {
			t.Fatalf("check constraint not enforced for %+v", tc)
		}
	}
	// 终态后新任务可创建（互斥释放）。
	if err := repo.MarkRunning(ctx, id1, now); err != nil {
		t.Fatalf("mark running: %v", err)
	}
	if err := repo.Finish(ctx, id1, storemig.FinishPayload{Status: storemig.StatusSucceeded, FinishedAt: now}); err != nil {
		t.Fatalf("finish: %v", err)
	}
	if _, err := repo.Create(ctx, storemig.Task{Action: storemig.ActionCleanup, RequestedBy: "admin", CreatedAt: now}); err != nil {
		t.Fatalf("create after terminal: %v", err)
	}
}

// TestTaskRepoLifecycle 覆盖 SQL#1~#9：创建/互斥/取出/终态/列表/后续任务/启动恢复。
func TestTaskRepoLifecycle(t *testing.T) {
	db, ctx := openMigDB(t)
	st := storemig.New(db)
	repo := st.Task()
	now := time.Now().UTC().Truncate(time.Second)

	items := []storemig.TaskItem{{ItemID: strp("env_container:env_service:/www/server/nginx"), Category: strp("env_container"),
		Kind: strp("env_service"), Name: "nginx", SourcePath: strp("/www/server/nginx/sbin/nginx")}}
	id, err := repo.Create(ctx, storemig.Task{
		Action: storemig.ActionApply, Source: storemig.SourceWeb, RequestedBy: "admin",
		Items: items, CreatedAt: now,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	inflight, err := repo.InFlight(ctx)
	if err != nil || inflight == nil || inflight.ID != id || inflight.Status != storemig.StatusPending {
		t.Fatalf("inflight = %+v err=%v", inflight, err)
	}
	got, err := repo.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(got.Items) != 1 || got.Items[0].Name != "nginx" || got.Items[0].ItemID == nil || *got.Items[0].ItemID == "" {
		t.Fatalf("items round trip = %+v", got.Items)
	}
	if _, err := repo.GetByID(ctx, 9999); !errors.Is(err, storemig.ErrNotFound) {
		t.Fatalf("get missing = %v, want ErrNotFound", err)
	}
	if err := repo.MarkRunning(ctx, id, now.Add(time.Second)); err != nil {
		t.Fatalf("mark running: %v", err)
	}
	if err := repo.MarkRunning(ctx, id, now.Add(2*time.Second)); !errors.Is(err, storemig.ErrStateConflict) {
		t.Fatalf("second mark running = %v, want ErrStateConflict", err)
	}
	ok := true
	snap := &storemig.Snapshot{Dir: "/tmp/migration-snapshots/1", CreatedAt: now.Format(time.RFC3339), TotalBytes: 10,
		Files: []storemig.SnapshotFile{{OriginalPath: "/www/server/nginx/conf/nginx.conf", BackupPath: "files/0-nginx.conf", SizeBytes: 10, Sha256: "abc"}}}
	manifest := &storemig.CleanupManifest{QuarantineDir: "/tmp/migration-quarantine/1", CleanedAt: now.Format(time.RFC3339), Operator: "admin",
		Entries: []storemig.CleanupManifestEntry{{ItemID: "cleanup:directory:/www/server/panel", Kind: "directory", Name: "宝塔面板程序目录",
			OriginalPath: "/www/server/panel", QuarantinePath: "panel", SizeBytes: 5, Sha256: "def", MovedAt: now.Format(time.RFC3339),
			ServiceActiveBefore: &ok, AutostartEnabledBefore: nil}}}
	results := []storemig.ItemResult{{ItemID: items[0].ItemID, Category: items[0].Category, Kind: items[0].Kind,
		Name: "nginx", Result: storemig.ResultSucceeded, ProviderRef: strp("env:nginx:/www/server/nginx")}}
	fin := now.Add(3 * time.Second)
	if err := repo.Finish(ctx, id, storemig.FinishPayload{
		Status: storemig.StatusSucceeded, ItemResults: results, Snapshot: snap, CleanupManifest: manifest,
		OutputTail: "line1\nline2", FinishedAt: fin,
	}); err != nil {
		t.Fatalf("finish: %v", err)
	}
	if err := repo.Finish(ctx, id, storemig.FinishPayload{Status: storemig.StatusFailed, FinishedAt: fin}); !errors.Is(err, storemig.ErrStateConflict) {
		t.Fatalf("second finish = %v, want ErrStateConflict", err)
	}
	if inflight, err := repo.InFlight(ctx); err != nil || inflight != nil {
		t.Fatalf("inflight after finish = %+v err=%v", inflight, err)
	}
	got, err = repo.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("get terminal: %v", err)
	}
	if got.Status != storemig.StatusSucceeded || got.StartedAt == nil || got.FinishedAt == nil || got.OutputTail != "line1\nline2" {
		t.Fatalf("terminal task = %+v", got)
	}
	if got.Snapshot == nil || len(got.Snapshot.Files) != 1 || got.Snapshot.Files[0].Sha256 != "abc" {
		t.Fatalf("snapshot round trip = %+v", got.Snapshot)
	}
	if got.CleanupManifest == nil || len(got.CleanupManifest.Entries) != 1 || got.CleanupManifest.Entries[0].ServiceActiveBefore == nil ||
		!*got.CleanupManifest.Entries[0].ServiceActiveBefore || got.CleanupManifest.Entries[0].AutostartEnabledBefore != nil {
		t.Fatalf("manifest round trip = %+v", got.CleanupManifest)
	}
	if len(got.ItemResults) != 1 || got.ItemResults[0].ProviderRef == nil || *got.ItemResults[0].ProviderRef != "env:nginx:/www/server/nginx" {
		t.Fatalf("results round trip = %+v", got.ItemResults)
	}

	// List 筛选 + 分页（created_at DESC, id DESC）。
	second, err := repo.Create(ctx, storemig.Task{Action: storemig.ActionCleanup, RequestedBy: "admin", CreatedAt: now.Add(10 * time.Second)})
	if err != nil {
		t.Fatalf("create second: %v", err)
	}
	list, total, err := repo.List(ctx, storemig.Filter{Limit: 10, Offset: 0})
	if err != nil || total != 2 || len(list) != 2 || list[0].ID != second || list[1].ID != id {
		t.Fatalf("list = total=%d len=%d err=%v", total, len(list), err)
	}
	list, total, err = repo.List(ctx, storemig.Filter{Action: storemig.ActionApply, Status: storemig.StatusSucceeded, Limit: 10})
	if err != nil || total != 1 || len(list) != 1 || list[0].ID != id {
		t.Fatalf("filtered list = total=%d len=%d err=%v", total, len(list), err)
	}
	list, total, err = repo.List(ctx, storemig.Filter{Limit: 1, Offset: 1})
	if err != nil || total != 2 || len(list) != 1 || list[0].ID != id {
		t.Fatalf("paged list = total=%d len=%d err=%v", total, len(list), err)
	}

	// 先结束第二项任务（释放全机互斥）再创建后续任务。
	if err := repo.MarkRunning(ctx, second, now.Add(11*time.Second)); err != nil {
		t.Fatalf("mark second running: %v", err)
	}
	if err := repo.Finish(ctx, second, storemig.FinishPayload{Status: storemig.StatusFailed, FinishedAt: now.Add(12 * time.Second)}); err != nil {
		t.Fatalf("finish second: %v", err)
	}
	// FindFollowUp：最新后续任务（related_task_id + action）。
	fuID, err := repo.Create(ctx, storemig.Task{Action: storemig.ActionRollback, RelatedTaskID: i64p(id), RequestedBy: "admin"})
	if err != nil {
		t.Fatalf("create follow-up: %v", err)
	}
	fu, err := repo.FindFollowUp(ctx, id, storemig.ActionRollback)
	if err != nil || fu == nil || fu.ID != fuID || fu.RelatedTaskID == nil || *fu.RelatedTaskID != id {
		t.Fatalf("find follow-up = %+v err=%v", fu, err)
	}
	// 结束 rollback 任务（释放互斥）供后续 switch 用例创建任务。
	_ = repo.MarkRunning(ctx, fuID, now.Add(13*time.Second))
	_ = repo.Finish(ctx, fuID, storemig.FinishPayload{Status: storemig.StatusSucceeded, FinishedAt: now.Add(14 * time.Second)})
	if fu, err := repo.FindFollowUp(ctx, id, storemig.ActionCleanupRestore); err != nil || fu != nil {
		t.Fatalf("no follow-up = %+v err=%v", fu, err)
	}

	// LatestSucceededSwitch（target_service + action + succeeded）。
	sw1, _ := repo.Create(ctx, storemig.Task{Action: storemig.ActionSwitchStandard, TargetService: strp("nginx"), RequestedBy: "admin"})
	_ = repo.MarkRunning(ctx, sw1, now)
	_ = repo.Finish(ctx, sw1, storemig.FinishPayload{Status: storemig.StatusFailed, FinishedAt: now})
	sw2, _ := repo.Create(ctx, storemig.Task{Action: storemig.ActionSwitchStandard, TargetService: strp("nginx"), RequestedBy: "admin"})
	_ = repo.MarkRunning(ctx, sw2, now)
	_ = repo.Finish(ctx, sw2, storemig.FinishPayload{Status: storemig.StatusSucceeded, FinishedAt: now})
	latest, err := repo.LatestSucceededSwitch(ctx, "nginx")
	if err != nil || latest == nil || latest.ID != sw2 {
		t.Fatalf("latest succeeded switch = %+v err=%v", latest, err)
	}
	if latest, _ := repo.LatestSucceededSwitch(ctx, "redis"); latest != nil {
		t.Fatalf("unexpected switch record for redis: %+v", latest)
	}
}

// TestTaskRepoRecovery 覆盖 SQL#8 启动恢复（running→failed interrupted）与遗留 pending 恢复。
func TestTaskRepoRecovery(t *testing.T) {
	db, ctx := openMigDB(t)
	repo := storemig.New(db).Task()
	now := time.Now().UTC().Truncate(time.Second)

	id, err := repo.Create(ctx, storemig.Task{Action: storemig.ActionApply, RequestedBy: "admin", CreatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.MarkRunning(ctx, id, now); err != nil {
		t.Fatal(err)
	}
	running, err := repo.ListByStatus(ctx, storemig.StatusRunning)
	if err != nil || len(running) != 1 || running[0].ID != id {
		t.Fatalf("list running = %+v err=%v", running, err)
	}
	if err := repo.RecoverOne(ctx, id, now.Add(time.Second), "面板重启中断"); err != nil {
		t.Fatalf("recover one: %v", err)
	}
	got, _ := repo.GetByID(ctx, id)
	if got.Status != storemig.StatusFailed || got.FailedStage != "interrupted" || got.Error != "面板重启中断" || got.FinishedAt == nil {
		t.Fatalf("recovered task = %+v", got)
	}
	if err := repo.RecoverOne(ctx, id, now, "x"); !errors.Is(err, storemig.ErrStateConflict) {
		t.Fatalf("recover terminal = %v, want ErrStateConflict", err)
	}
	// 遗留 pending 恢复（防互斥死锁）。
	pid, err := repo.Create(ctx, storemig.Task{Action: storemig.ActionCleanup, RequestedBy: "admin", CreatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.RecoverPendingOne(ctx, pid, now.Add(2*time.Second), "面板重启中断"); err != nil {
		t.Fatalf("recover pending: %v", err)
	}
	pgot, _ := repo.GetByID(ctx, pid)
	if pgot.Status != storemig.StatusFailed || pgot.FailedStage != "interrupted" || pgot.Error != "面板重启中断" {
		t.Fatalf("recovered pending = %+v", pgot)
	}
	// 批量 RecoverInFlightOnStart（SQL#8）。
	rid, _ := repo.Create(ctx, storemig.Task{Action: storemig.ActionApply, RequestedBy: "admin", CreatedAt: now})
	_ = repo.MarkRunning(ctx, rid, now)
	n, err := repo.RecoverInFlightOnStart(ctx, now.Add(3*time.Second), "面板重启中断")
	if err != nil || n != 1 {
		t.Fatalf("recover in-flight on start = %d err=%v", n, err)
	}
	got, _ = repo.GetByID(ctx, rid)
	if got.Status != storemig.StatusFailed || got.FailedStage != "interrupted" {
		t.Fatalf("bulk recovered task = %+v", got)
	}
	// audit 仓储可用（同事务复用）。
	tx, err := storemig.New(db).BeginTx(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if tx.Audit() == nil || tx.Task() == nil {
		t.Fatal("tx store repositories must be non-nil")
	}
}
