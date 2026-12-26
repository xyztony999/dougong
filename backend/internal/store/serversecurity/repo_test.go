package serversecurity

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/store"
)

func openTestDB(t *testing.T) (*sql.DB, context.Context) {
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

func tableExists(t *testing.T, db *sql.DB, name string) bool {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, name).Scan(&n); err != nil {
		t.Fatalf("query sqlite_master: %v", err)
	}
	return n == 1
}

func indexExists(t *testing.T, db *sql.DB, name string) bool {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name=?`, name).Scan(&n); err != nil {
		t.Fatalf("query sqlite_master index: %v", err)
	}
	return n == 1
}

func TestMigrate050Schema(t *testing.T) {
	db, ctx := openTestDB(t)
	if !tableExists(t, db, "security_task") {
		t.Fatal("security_task table missing")
	}
	for _, idx := range []string{"idx_security_task_status", "idx_security_task_created", "idx_security_task_inflight"} {
		if !indexExists(t, db, idx) {
			t.Fatalf("index %s missing", idx)
		}
	}
	// 空表。
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM security_task`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("fresh table rows = %d err=%v", n, err)
	}
	ts := "2026-12-26T08:00:00Z"
	// CHECK 约束：非法 action / status 被拒。
	if _, err := db.ExecContext(ctx, `INSERT INTO security_task (action, status, package_names, requested_by, created_at, updated_at)
		VALUES ('bogus', 'pending', '[]', 'admin', ?, ?)`, ts, ts); err == nil {
		t.Fatal("invalid action must be rejected by CHECK")
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO security_task (action, status, package_names, requested_by, created_at, updated_at)
		VALUES ('fail2ban_install', 'bogus', '[]', 'admin', ?, ?)`, ts, ts); err == nil {
		t.Fatal("invalid status must be rejected by CHECK")
	}
	// 首条 pending 成功；第二条 pending 被部分唯一表达式索引拒绝。
	if _, err := db.ExecContext(ctx, `INSERT INTO security_task (action, status, package_names, requested_by, created_at, updated_at)
		VALUES ('fail2ban_install', 'pending', '["fail2ban"]', 'admin', ?, ?)`, ts, ts); err != nil {
		t.Fatalf("insert pending: %v", err)
	}
	_, err := db.ExecContext(ctx, `INSERT INTO security_task (action, status, package_names, requested_by, created_at, updated_at)
		VALUES ('security_update_install', 'pending', '["openssl"]', 'admin', ?, ?)`, ts, ts)
	if err == nil || !strings.Contains(err.Error(), "idx_security_task_inflight") {
		t.Fatalf("second pending err = %v, want inflight unique violation", err)
	}
	// 终态后互斥释放：新任务可创建，且 terminal 不占互斥。
	if _, err := db.ExecContext(ctx, `UPDATE security_task SET status = 'succeeded', finished_at = ? WHERE id = 1`, ts); err != nil {
		t.Fatalf("finish row: %v", err)
	}
	res, err := db.ExecContext(ctx, `INSERT INTO security_task (action, status, package_names, requested_by, created_at, updated_at)
		VALUES ('security_update_install', 'running', '["openssl"]', 'admin', ?, ?)`, ts, ts)
	if err != nil {
		t.Fatalf("insert after terminal: %v", err)
	}
	if id, _ := res.LastInsertId(); id != 2 {
		t.Fatalf("new id = %d, want 2", id)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO security_task (action, status, package_names, requested_by, created_at, updated_at)
		VALUES ('security_update_install', 'pending', '["curl"]', 'admin', ?, ?)`, ts, ts); err == nil {
		t.Fatal("pending while running must be rejected by inflight index")
	}
	// 迁移重放幂等 + 050 重放不破坏既有表（模拟升级/重放）。
	if err := store.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate replay: %v", err)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM schema_migrations WHERE version LIKE '050_%'`); err != nil {
		t.Fatalf("clear 050 version: %v", err)
	}
	if _, err := db.ExecContext(ctx, `DROP TABLE security_task`); err != nil {
		t.Fatalf("drop table: %v", err)
	}
	if err := store.Migrate(ctx, db); err != nil {
		t.Fatalf("re-apply 050: %v", err)
	}
	if !tableExists(t, db, "security_task") || !tableExists(t, db, "panel_user") {
		t.Fatal("re-apply 050 must recreate security_task and keep other tables")
	}
}

func TestTaskRepoLifecycleAndJSONRoundTrip(t *testing.T) {
	db, ctx := openTestDB(t)
	st := New(db)
	repo := st.Task()
	now := time.Date(2026, 12, 26, 8, 0, 0, 0, time.UTC)
	id, err := repo.Create(ctx, Task{
		Action: ActionFail2banInstall, PackageNames: []string{"fail2ban"},
		RequestedBy: "admin", CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if id != 1 {
		t.Fatalf("id = %d", id)
	}
	// 互斥：第二条在途冲突。
	if _, err := repo.Create(ctx, Task{
		Action: ActionSecurityUpdateInstall, PackageNames: []string{"openssl"},
		RequestedBy: "admin", CreatedAt: now, UpdatedAt: now,
	}); !errors.Is(err, ErrStateConflict) {
		t.Fatalf("inflight create err = %v, want ErrStateConflict", err)
	}
	got, err := repo.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Status != StatusPending || len(got.PackageNames) != 1 || got.RequestedBy != "admin" ||
		!got.CreatedAt.Equal(now) || got.StartedAt != nil || got.FinishedAt != nil {
		t.Fatalf("created task = %+v", got)
	}
	in, err := repo.InFlight(ctx)
	if err != nil || in == nil || in.ID != id {
		t.Fatalf("InFlight = %+v err=%v", in, err)
	}
	if err := repo.MarkRunning(ctx, id, now.Add(time.Second)); err != nil {
		t.Fatalf("MarkRunning: %v", err)
	}
	if err := repo.MarkRunning(ctx, id, now.Add(2*time.Second)); !errors.Is(err, ErrStateConflict) {
		t.Fatalf("second MarkRunning err = %v, want ErrStateConflict", err)
	}
	cur := "3.0.2-1"
	target := "3.0.2-2"
	result := TaskResult{
		Packages: []PackageResult{
			{Name: "openssl", CurrentVersion: &cur, TargetVersion: &target, Result: PackageResultSucceeded},
			{Name: "curl", CurrentVersion: &cur, TargetVersion: nil, Result: PackageResultFailed, Error: strp("dpkg error")},
		},
		SucceededCount: 1, FailedCount: 1, RebootRequired: true, RebootNote: strp("reboot needed"),
	}
	resultJSON, err := MarshalResult(result)
	if err != nil {
		t.Fatalf("MarshalResult: %v", err)
	}
	finishAt := now.Add(3 * time.Second)
	if err := repo.Finish(ctx, id, FinishPayload{
		Status: StatusFailed, Result: resultJSON, Error: "SEC_043: fail2ban 安装失败",
		OutputTail: "line1\nline2", FinishedAt: finishAt,
	}); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if err := repo.Finish(ctx, id, FinishPayload{Status: StatusSucceeded, FinishedAt: finishAt}); !errors.Is(err, ErrStateConflict) {
		t.Fatalf("second Finish err = %v, want ErrStateConflict", err)
	}
	done, err := repo.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("GetByID finished: %v", err)
	}
	if done.Status != StatusFailed || done.Error != "SEC_043: fail2ban 安装失败" || done.OutputTail != "line1\nline2" ||
		done.FinishedAt == nil || !done.FinishedAt.Equal(finishAt) {
		t.Fatalf("finished task = %+v", done)
	}
	parsed, err := ParseResult(done.Result)
	if err != nil || parsed == nil {
		t.Fatalf("ParseResult = %+v err=%v", parsed, err)
	}
	if len(parsed.Packages) != 2 || parsed.Packages[0].Name != "openssl" || *parsed.Packages[0].TargetVersion != "3.0.2-2" ||
		parsed.Packages[1].Result != PackageResultFailed || *parsed.Packages[1].Error != "dpkg error" ||
		parsed.SucceededCount != 1 || parsed.FailedCount != 1 || !parsed.RebootRequired || *parsed.RebootNote != "reboot needed" {
		t.Fatalf("parsed result = %+v", parsed)
	}
	if in, err := repo.InFlight(ctx); err != nil || in != nil {
		t.Fatalf("InFlight after terminal = %+v err=%v", in, err)
	}
	if _, err := repo.GetByID(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetByID missing err = %v, want ErrNotFound", err)
	}
	if p, err := ParseResult(""); err != nil || p != nil {
		t.Fatalf("ParseResult empty = %+v err=%v", p, err)
	}
}

func strp(s string) *string { return &s }

func TestTaskRepoListFilterOrderAndRecovery(t *testing.T) {
	db, ctx := openTestDB(t)
	st := New(db)
	repo := st.Task()
	base := time.Date(2026, 12, 26, 8, 0, 0, 0, time.UTC)

	// 依次创建并终态化三条（不同 created_at / action / status）。
	specs := []struct {
		action string
		status string
		at     time.Time
	}{
		{ActionFail2banInstall, StatusSucceeded, base},
		{ActionSecurityUpdateInstall, StatusFailed, base.Add(time.Minute)},
		{ActionFail2banInstall, StatusFailed, base.Add(2 * time.Minute)},
	}
	for i, sp := range specs {
		id, err := repo.Create(ctx, Task{
			Action: sp.action, PackageNames: []string{"pkg"}, RequestedBy: "admin",
			CreatedAt: sp.at, UpdatedAt: sp.at,
		})
		if err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
		if err := repo.MarkRunning(ctx, id, sp.at); err != nil {
			t.Fatalf("mark running %d: %v", i, err)
		}
		if err := repo.Finish(ctx, id, FinishPayload{Status: sp.status, FinishedAt: sp.at}); err != nil {
			t.Fatalf("finish %d: %v", i, err)
		}
	}
	all, total, err := repo.List(ctx, TaskFilter{Limit: 10})
	if err != nil || total != 3 || len(all) != 3 {
		t.Fatalf("list all total=%d len=%d err=%v", total, len(all), err)
	}
	if all[0].ID != 3 || all[1].ID != 2 || all[2].ID != 1 {
		t.Fatalf("order = %d,%d,%d want 3,2,1 (created_at DESC)", all[0].ID, all[1].ID, all[2].ID)
	}
	failed, total, err := repo.List(ctx, TaskFilter{Status: StatusFailed, Limit: 10})
	if err != nil || total != 2 || len(failed) != 2 {
		t.Fatalf("failed filter total=%d len=%d err=%v", total, len(failed), err)
	}
	filtered, total, err := repo.List(ctx, TaskFilter{Action: ActionFail2banInstall, Status: StatusFailed, Limit: 10})
	if err != nil || total != 1 || len(filtered) != 1 || filtered[0].ID != 3 {
		t.Fatalf("action+status filter = %+v total=%d err=%v", filtered, total, err)
	}
	page2, total, err := repo.List(ctx, TaskFilter{Limit: 1, Offset: 1})
	if err != nil || total != 3 || len(page2) != 1 || page2[0].ID != 2 {
		t.Fatalf("pagination = %+v total=%d err=%v", page2, total, err)
	}

	// 启动恢复：pending/running → failed（error=面板重启中断）。
	id, err := repo.Create(ctx, Task{
		Action: ActionSecurityUpdateInstall, PackageNames: []string{"openssl", "curl"},
		RequestedBy: "admin", CreatedAt: base.Add(3 * time.Minute), UpdatedAt: base.Add(3 * time.Minute),
	})
	if err != nil {
		t.Fatalf("create inflight: %v", err)
	}
	if err := repo.MarkRunning(ctx, id, base.Add(3*time.Minute)); err != nil {
		t.Fatalf("mark running: %v", err)
	}
	pending, err := repo.ListPendingOrRunning(ctx)
	if err != nil || len(pending) != 1 || pending[0].ID != id {
		t.Fatalf("pending or running = %+v err=%v", pending, err)
	}
	recoverAt := base.Add(4 * time.Minute)
	if err := repo.RecoverOne(ctx, id, recoverAt, InterruptedError); err != nil {
		t.Fatalf("RecoverOne: %v", err)
	}
	if err := repo.RecoverOne(ctx, id, recoverAt, InterruptedError); !errors.Is(err, ErrStateConflict) {
		t.Fatalf("second RecoverOne err = %v, want ErrStateConflict", err)
	}
	rec, err := repo.GetByID(ctx, id)
	if err != nil || rec.Status != StatusFailed || rec.Error != InterruptedError || rec.FinishedAt == nil || !rec.FinishedAt.Equal(recoverAt) {
		t.Fatalf("recovered task = %+v err=%v", rec, err)
	}
	// 恢复后互斥释放；RecoverInFlightOnStart 批量接口可用。
	if n, err := repo.RecoverInFlightOnStart(ctx, recoverAt, InterruptedError); err != nil || n != 0 {
		t.Fatalf("RecoverInFlightOnStart = %d err=%v", n, err)
	}
	if _, err := repo.Create(ctx, Task{
		Action: ActionFail2banInstall, PackageNames: []string{"fail2ban"},
		RequestedBy: "admin", CreatedAt: recoverAt, UpdatedAt: recoverAt,
	}); err != nil {
		t.Fatalf("create after recovery: %v", err)
	}
	if n, err := repo.RecoverInFlightOnStart(ctx, recoverAt.Add(time.Minute), InterruptedError); err != nil || n != 1 {
		t.Fatalf("RecoverInFlightOnStart = %d err=%v", n, err)
	}
}

func TestTaskRepoCreateValidation(t *testing.T) {
	db, ctx := openTestDB(t)
	repo := New(db).Task()
	// 空 PackageNames 规范化为 []（非 null）；nil 也合法。
	id, err := repo.Create(ctx, Task{Action: ActionFail2banInstall, RequestedBy: "admin"})
	if err != nil {
		t.Fatalf("Create nil names: %v", err)
	}
	got, err := repo.GetByID(ctx, id)
	if err != nil || got.PackageNames == nil || len(got.PackageNames) != 0 {
		t.Fatalf("task = %+v err=%v", got, err)
	}
	// 非法 action 被 CHECK 拒绝（原样返回错误）。
	if _, err := repo.Create(ctx, Task{Action: "bogus", RequestedBy: "admin"}); err == nil {
		t.Fatal("invalid action must fail")
	}
}
