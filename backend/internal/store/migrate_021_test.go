package store

import (
	"context"
	"database/sql"
	"io/fs"
	"strings"
	"testing"
)

// ---- 迁移 021（cron-backup v0.7：backup_job.enabled，ADD COLUMN 型）----
//
// 升级测试要求（api-cron-backup.md v2.0 §5.3 U1~U5；U4 自增序号不适用——
// 无表重建，sqlite_sequence 不受影响）。

// migratedBefore021 得到一个「020 及之前迁移已应用、021 未应用」的内存库。
func migratedBefore021(t *testing.T) (*sql.DB, context.Context, func(q string, args ...any)) {
	t.Helper()
	names, err := fs.Glob(migrationsFS, "migrations/*.sql")
	if err != nil {
		t.Fatalf("glob migrations: %v", err)
	}
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	ctx := context.Background()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q, args...); err != nil {
			t.Fatalf("exec failed: %v\n%s", err, q)
		}
	}
	exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version    TEXT PRIMARY KEY,
		applied_at DATETIME NOT NULL
	)`)
	for _, name := range names {
		version := strings.TrimSuffix(name, ".sql")
		version = version[strings.LastIndex(version, "/")+1:]
		if version >= "021" {
			continue
		}
		body, err := migrationsFS.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if err := applyMigration(ctx, db, version, string(body)); err != nil {
			t.Fatalf("apply %s: %v", version, err)
		}
	}
	// 升级前不应有 enabled 列。
	if cols := backupJobColumnDefs(ctx, db); strings.Contains(cols, "enabled") {
		t.Fatalf("升级前不应有 enabled 列，实际: %s", cols)
	}
	return db, ctx, exec
}

func backupJobColumnDefs(ctx context.Context, db *sql.DB) string {
	rows, err := db.QueryContext(ctx, `PRAGMA table_info(backup_job)`)
	if err != nil {
		return "pragma-error: " + err.Error()
	}
	defer rows.Close()
	var parts []string
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt any
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			continue
		}
		p := name + " " + ctype
		if notnull == 1 {
			p += " NOT NULL"
		}
		if dflt != nil {
			p += " DEFAULT " + stringifySQLValue(dflt)
		}
		parts = append(parts, p)
	}
	return strings.Join(parts, "; ")
}

func stringifySQLValue(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case []byte:
		return string(x)
	default:
		return "nonstring"
	}
}

// seedBackupJobs 006 旧结构下写入两条任务（不同 target_type）与两条 run
// （success/running 各一），返回各自行值供升级后比对。
func seedBackupJobs(t *testing.T, exec func(q string, args ...any)) {
	t.Helper()
	exec(`INSERT INTO backup_job (id, name, source_items, target_type, target_config, retention_count, schedule_cron, created_at, updated_at) VALUES
		(1, 'nightly-site', '[{"type":"site_dir","path":"/var/www/a"}]', 'local', '{"path":"/var/backups"}', 3, '0 3 * * *', ?, ?),
		(2, 'hourly-db', '[{"type":"database","instanceId":7,"database":"shop"}]', 'rsync', '{"host":"db.example.com","user":"root","port":22,"path":"/vol/bk"}', 5, '15 * * * *', ?, ?)`,
		upgradeTS, upgradeTS, upgradeTS, upgradeTS)
	exec(`INSERT INTO backup_run (id, job_id, job_name, trigger, status, started_at, finished_at, artifact_path, artifact_size, files) VALUES
		(1, 1, 'nightly-site', 'cron', 'success', ?, ?, '/var/backups/nightly-site/20261120-030000', 42, '[{"name":"site-1.tar.gz","size":42}]'),
		(2, 2, 'hourly-db', 'manual', 'running', ?, NULL, NULL, NULL, NULL)`,
		upgradeTS, upgradeTS, upgradeTS)
}

// U1：带数据升级——enabled 列回来（NOT NULL DEFAULT 1）、存量行全为 1、
// 其余列逐值不变、run 行不变、idx_run_running 部分唯一索引仍在。
func TestMigrate021UpgradeWithData(t *testing.T) {
	db, ctx, exec := migratedBefore021(t)
	t.Cleanup(func() { _ = db.Close() })
	seedBackupJobs(t, exec)
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate to 021: %v", err)
	}

	// 列定义：enabled INTEGER NOT NULL DEFAULT 1。
	cols := backupJobColumnDefs(ctx, db)
	var enabledDef string
	for _, c := range strings.Split(cols, "; ") {
		if strings.HasPrefix(c, "enabled ") {
			enabledDef = c
		}
	}
	if enabledDef == "" {
		t.Fatalf("升级后 backup_job 缺 enabled 列，实际: %s", cols)
	}
	if !strings.Contains(enabledDef, "NOT NULL") || !strings.Contains(enabledDef, "DEFAULT 1") {
		t.Fatalf("enabled 列定义 = %q, want NOT NULL + DEFAULT 1", enabledDef)
	}

	// 存量行：enabled 全为 1，其余列逐值不变。
	type jobRow struct {
		id      int64
		name    string
		enabled int64
		target  string
	}
	rows, err := db.QueryContext(ctx,
		`SELECT id, name, enabled, target_config FROM backup_job ORDER BY id`)
	if err != nil {
		t.Fatalf("select jobs: %v", err)
	}
	defer rows.Close()
	var got []jobRow
	for rows.Next() {
		var r jobRow
		if err := rows.Scan(&r.id, &r.name, &r.enabled, &r.target); err != nil {
			t.Fatalf("scan job: %v", err)
		}
		got = append(got, r)
	}
	if len(got) != 2 {
		t.Fatalf("job rows = %d, want 2", len(got))
	}
	wantTargets := map[int64]string{1: `{"path":"/var/backups"}`, 2: `{"host":"db.example.com","user":"root","port":22,"path":"/vol/bk"}`}
	for _, r := range got {
		if r.enabled != 1 {
			t.Fatalf("存量 job %d enabled = %d, want 1（存量一律启用）", r.id, r.enabled)
		}
		if r.target != wantTargets[r.id] {
			t.Fatalf("job %d target_config = %q, want %q（其余列不变）", r.id, r.target, wantTargets[r.id])
		}
	}

	// run 行不变（2 条，含 running 孤儿）。
	var runCount, runningCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*), SUM(status='running') FROM backup_run`).Scan(&runCount, &runningCount); err != nil {
		t.Fatalf("count runs: %v", err)
	}
	if runCount != 2 || runningCount != 1 {
		t.Fatalf("runs = %d (running %d), want 2 (running 1)", runCount, runningCount)
	}

	// idx_run_running 部分唯一索引仍在。
	var idxCount int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name='idx_run_running'`).Scan(&idxCount); err != nil {
		t.Fatalf("check index: %v", err)
	}
	if idxCount != 1 {
		t.Fatalf("idx_run_running 丢失")
	}
}

// U2：幂等重放——再次 Migrate 不再执行 021（无 duplicate column 错误），
// 版本登记恰一行。
func TestMigrate021ReplayIdempotent(t *testing.T) {
	db, ctx, exec := migratedBefore021(t)
	t.Cleanup(func() { _ = db.Close() })
	seedBackupJobs(t, exec)
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("first migrate: %v", err)
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("second migrate（幂等重放）: %v", err)
	}
	var n int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM schema_migrations WHERE version='021_cron_backup_job_enabled'`).Scan(&n); err != nil {
		t.Fatalf("count 021 rows: %v", err)
	}
	if n != 1 {
		t.Fatalf("schema_migrations 021 rows = %d, want 1", n)
	}
}

// U3：全新安装——空库一次 Migrate 至最新，新建任务 enabled 落库为 1。
func TestMigrate021FreshInstallDefaultEnabled(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO backup_job (name, source_items, target_type, target_config, retention_count, schedule_cron, created_at, updated_at)
		 VALUES ('new-job', '[]', 'local', '{"path":"/b"}', 3, '0 3 * * *', ?, ?)`,
		upgradeTS, upgradeTS); err != nil {
		t.Fatalf("insert fresh job: %v", err)
	}
	var enabled int64
	if err := db.QueryRowContext(ctx,
		`SELECT enabled FROM backup_job WHERE name='new-job'`).Scan(&enabled); err != nil {
		t.Fatalf("select enabled: %v", err)
	}
	if enabled != 1 {
		t.Fatalf("fresh job enabled = %d, want 1", enabled)
	}
}
