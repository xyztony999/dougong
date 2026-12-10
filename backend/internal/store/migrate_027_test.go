package store

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"strings"
	"testing"
	"time"
)

// ---- 迁移 027（env-mgmt v0.7.1：env_package_task 包与扩展任务台账，纯建新表）----
//
// 两个情形：空库建表；带数据升级——026 及之前的库（已有 env_install_task 台账）
// 升级后旧表数据与自增序号不动、新表可用、重复执行幂等。

// migratedBefore027 得到一个「026 及之前迁移已应用、027 未应用」的内存库。
func migratedBefore027(t *testing.T) (*sql.DB, context.Context) {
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
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version    TEXT PRIMARY KEY,
		applied_at DATETIME NOT NULL
	)`); err != nil {
		t.Fatalf("create version table: %v", err)
	}
	for _, name := range names {
		version := strings.TrimSuffix(name, ".sql")
		version = version[strings.LastIndex(version, "/")+1:]
		if version >= "027" {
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
	if tableExists027(ctx, db, "env_package_task") {
		t.Fatal("升级前不应有 env_package_task 表")
	}
	return db, ctx
}

// tableExists027 表是否存在（sqlite_master 查询）。
func tableExists027(ctx context.Context, db *sql.DB, table string) bool {
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&n); err != nil {
		return false
	}
	return n > 0
}

// TestMigrate027FreshDB 空库建表：全量迁移后新表与两索引存在、两索引名列正确。
func TestMigrate027FreshDB(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if !tableExists027(ctx, db, "env_package_task") {
		t.Fatal("迁移后应有 env_package_task 表")
	}
	rows, err := db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type='index' AND tbl_name='env_package_task' ORDER BY name`)
	if err != nil {
		t.Fatalf("query indexes: %v", err)
	}
	defer rows.Close()
	var idx []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatalf("scan: %v", err)
		}
		idx = append(idx, n)
	}
	// INTEGER PRIMARY KEY 是 rowid 别名，不产生 autoindex——恰两条显式索引。
	want := "idx_env_pkg_task_created, idx_env_pkg_task_env_mgr_status"
	if got := strings.Join(idx, ", "); got != want {
		t.Fatalf("索引 = %q, want %q", got, want)
	}
	// version 列：NOT NULL 默认空串（指定版本增补列，D-31）。
	if _, err := db.ExecContext(ctx, `INSERT INTO env_package_task (env_type, manager, action, package_names, status, output_tail, requested_by, created_at, updated_at)
		VALUES ('node', 'npm', 'install', '["typescript"]', 'pending', '', 'admin', ?, ?)`,
		time.Now().UTC().Format(time.RFC3339), time.Now().UTC().Format(time.RFC3339)); err != nil {
		t.Fatalf("省略 version 插入应取默认空串: %v", err)
	}
	var version string
	if err := db.QueryRowContext(ctx, `SELECT version FROM env_package_task`).Scan(&version); err != nil || version != "" {
		t.Fatalf("version = %q err=%v, want 空串", version, err)
	}
}

// TestMigrate027UpgradeWithData 带数据升级：026 库里已有的 env_install_task 台账
// 逐值不变、自增序号不回退（已删 id 不被重新发放）、新表可用、二次迁移幂等。
func TestMigrate027UpgradeWithData(t *testing.T) {
	db, ctx := migratedBefore027(t)
	t.Cleanup(func() { _ = db.Close() })
	ts := time.Now().UTC().Format(time.RFC3339)
	// 旧表写入 2 行后删掉 id=2：自增序号应停在 2，升级后下一条仍是 3。
	for _, q := range []string{
		`INSERT INTO env_install_task (env_type, action, status, output_tail, error, requested_by, created_at, updated_at)
		 VALUES ('nginx', 'install', 'succeeded', 'ok', NULL, 'admin', '` + ts + `', '` + ts + `')`,
		`INSERT INTO env_install_task (env_type, action, status, output_tail, error, requested_by, created_at, updated_at)
		 VALUES ('node', 'install', 'failed', '', 'boom', 'admin', '` + ts + `', '` + ts + `')`,
		`DELETE FROM env_install_task WHERE id = 2`,
	} {
		if _, err := db.ExecContext(ctx, q); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	seqBefore := querySeq(t, ctx, db, "env_install_task")
	if seqBefore != 2 {
		t.Fatalf("升级前自增序号 = %d, want 2", seqBefore)
	}

	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if !tableExists027(ctx, db, "env_package_task") {
		t.Fatal("升级后应有 env_package_task 表")
	}
	var envType, action, status, outputTail string
	var reqBy string
	if err := db.QueryRowContext(ctx,
		`SELECT env_type, action, status, output_tail, requested_by FROM env_install_task WHERE id = 1`).
		Scan(&envType, &action, &status, &outputTail, &reqBy); err != nil {
		t.Fatalf("read old row: %v", err)
	}
	if envType != "nginx" || action != "install" || status != "succeeded" || outputTail != "ok" || reqBy != "admin" {
		t.Fatalf("旧表数据被改动: %s %s %s %q %s", envType, action, status, outputTail, reqBy)
	}
	if got := querySeq(t, ctx, db, "env_install_task"); got != 2 {
		t.Fatalf("升级后自增序号 = %d, want 2（不回退）", got)
	}
	// 新表可写可读，且与旧表互不影响。
	if _, err := db.ExecContext(ctx, `INSERT INTO env_package_task (env_type, manager, action, package_names, version, status, output_tail, requested_by, created_at, updated_at)
		VALUES ('php_fpm', 'distro', 'install', '["php-redis"]', '', 'pending', '', 'admin', ?, ?)`, ts, ts); err != nil {
		t.Fatalf("新表写入: %v", err)
	}
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM env_install_task`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("旧表行数 = %d err=%v, want 1", n, err)
	}
	// 二次迁移幂等（版本已登记，不重复建表）。
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("re-migrate: %v", err)
	}
	var applied int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM schema_migrations WHERE version='027_env_package_task'`).Scan(&applied); err != nil || applied != 1 {
		t.Fatalf("027 登记 = %d err=%v, want 1", applied, err)
	}
}

// querySeq 读表的自增序号（sqlite_sequence；无行时返回 0）。
func querySeq(t *testing.T, ctx context.Context, db *sql.DB, table string) int64 {
	t.Helper()
	var seq int64
	err := db.QueryRowContext(ctx, `SELECT seq FROM sqlite_sequence WHERE name=?`, table).Scan(&seq)
	if errors.Is(err, sql.ErrNoRows) {
		return 0
	}
	if err != nil {
		t.Fatalf("read seq %s: %v", table, err)
	}
	return seq
}
