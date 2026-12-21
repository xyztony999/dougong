package store

import (
	"context"
	"testing"
)

// migrate_044_045_test.go 覆盖 v0.8.1 B3 增量迁移 044/045（api-file-manager.md
// v1.3 §5.3 升级测试要求）：带数据升级、纯结构无种子行、幂等重放、约束与索引。

func TestMigration044_045UpgradeWithData(t *testing.T) {
	ctx := context.Background()
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	applyMigrationsUpTo(t, db, "043")

	// 旧版数据：trash_entry + fs_path_scope 一行。
	if _, err := db.ExecContext(ctx, `INSERT INTO trash_entry
		(original_path, trash_name, entry_type, size, operator_id, operator_name, status, deleted_at, resolved_at, source, source_ref)
		VALUES ('/srv/a.txt', '100-abc', 'file', 12, 1, 'admin', 'in_trash', '2026-12-20T00:00:00Z', NULL, 'file_manager', NULL)`); err != nil {
		t.Fatalf("seed trash_entry: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO fs_path_scope
		(id, root_path, excluded_dirs, updated_at) VALUES (1, '/srv', '/srv/proc', '2026-12-20T00:00:00Z')`); err != nil {
		t.Fatalf("seed fs_path_scope: %v", err)
	}

	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	tables := tableNames(t, db)
	for _, want := range []string{"file_version", "file_version_setting", "dir_quota", "dir_quota_alert"} {
		if !tables[want] {
			t.Fatalf("table %s missing after upgrade", want)
		}
	}
	for _, idx := range []string{
		"idx_file_version_path", "idx_file_version_created",
		"idx_quota_alert_created", "idx_quota_alert_quota",
	} {
		if indexCount(t, db, idx) != 1 {
			t.Fatalf("index %s missing after upgrade", idx)
		}
	}
	// 既有行逐字段不变。
	var origPath, trashName, source string
	if err := db.QueryRow(`SELECT original_path, trash_name, source FROM trash_entry WHERE id = 1`).
		Scan(&origPath, &trashName, &source); err != nil {
		t.Fatal(err)
	}
	if origPath != "/srv/a.txt" || trashName != "100-abc" || source != "file_manager" {
		t.Fatalf("trash_entry row changed: %s %s %s", origPath, trashName, source)
	}
	var rootPath string
	if err := db.QueryRow(`SELECT root_path FROM fs_path_scope WHERE id = 1`).Scan(&rootPath); err != nil {
		t.Fatal(err)
	}
	if rootPath != "/srv" {
		t.Fatalf("fs_path_scope row changed: %s", rootPath)
	}
	// 纯结构迁移：单行配置表迁移后为空（EnsureSingleton 启动写入）。
	var settingRows int
	if err := db.QueryRow(`SELECT COUNT(*) FROM file_version_setting`).Scan(&settingRows); err != nil {
		t.Fatal(err)
	}
	if settingRows != 0 {
		t.Fatalf("file_version_setting should be empty after migration, got %d", settingRows)
	}
	// 列齐备。
	for table, cols := range map[string][]string{
		"file_version":         {"id", "file_path", "size", "storage_relpath", "operator_id", "operator_name", "created_at"},
		"file_version_setting": {"id", "keep_per_file", "capacity_bytes", "updated_at"},
		"dir_quota": {"id", "path", "limit_bytes", "warn_percent", "enabled", "last_status",
			"last_used_bytes", "last_file_count", "last_dir_count", "last_partial", "last_error",
			"last_evaluated_at", "created_at", "updated_at"},
		"dir_quota_alert": {"id", "quota_id", "path", "level", "used_bytes", "limit_bytes", "used_percent", "created_at"},
	} {
		got := map[string]bool{}
		for _, c := range columnNames(t, db, table) {
			got[c] = true
		}
		for _, c := range cols {
			if !got[c] {
				t.Fatalf("table %s missing column %s", table, c)
			}
		}
	}
	// schema_migrations 补齐。
	for _, v := range []string{"044_file_manager_version", "045_file_manager_quota"} {
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = ?`, v).Scan(&n); err != nil || n != 1 {
			t.Fatalf("schema_migrations missing %s (n=%d err=%v)", v, n, err)
		}
	}
	// 幂等重放。
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate again: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM trash_entry`).Scan(&settingRows); err != nil || settingRows != 1 {
		t.Fatalf("trash_entry rows after replay = %d err=%v", settingRows, err)
	}
}

func TestMigration044_045Constraints(t *testing.T) {
	ctx := context.Background()
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	const ts = "2026-12-21T00:00:00Z"
	// file_version.storage_relpath UNIQUE。
	if _, err := db.ExecContext(ctx, `INSERT INTO file_version
		(file_path, size, storage_relpath, operator_id, operator_name, created_at)
		VALUES ('/srv/a', 1, 'abc/1.bin', 1, 'admin', ?)`, ts); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO file_version
		(file_path, size, storage_relpath, operator_id, operator_name, created_at)
		VALUES ('/srv/b', 1, 'abc/1.bin', 1, 'admin', ?)`, ts); err == nil {
		t.Fatal("duplicate storage_relpath must fail UNIQUE")
	}
	// file_version_setting 单例 PK。
	if _, err := db.ExecContext(ctx, `INSERT INTO file_version_setting
		(id, keep_per_file, capacity_bytes, updated_at) VALUES (1, 20, 536870912, ?)`, ts); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO file_version_setting
		(id, keep_per_file, capacity_bytes, updated_at) VALUES (1, 10, 536870912, ?)`, ts); err == nil {
		t.Fatal("second file_version_setting row must fail PK")
	}
	// dir_quota.path UNIQUE + last_status CHECK。
	if _, err := db.ExecContext(ctx, `INSERT INTO dir_quota
		(path, limit_bytes, warn_percent, enabled, last_partial, created_at, updated_at)
		VALUES ('/srv/a', 1048576, 80, 1, 0, ?, ?)`, ts, ts); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO dir_quota
		(path, limit_bytes, warn_percent, enabled, last_partial, created_at, updated_at)
		VALUES ('/srv/a', 1048576, 80, 1, 0, ?, ?)`, ts, ts); err == nil {
		t.Fatal("duplicate dir_quota.path must fail UNIQUE")
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO dir_quota
		(path, limit_bytes, warn_percent, enabled, last_status, last_partial, created_at, updated_at)
		VALUES ('/srv/b', 1048576, 80, 1, 'bogus', 0, ?, ?)`, ts, ts); err == nil {
		t.Fatal("invalid dir_quota.last_status must violate CHECK")
	}
	// dir_quota_alert.level CHECK + nullable used_percent etc.
	if _, err := db.ExecContext(ctx, `INSERT INTO dir_quota_alert
		(quota_id, path, level, used_bytes, limit_bytes, used_percent, created_at)
		VALUES (1, '/srv/a', 'bogus', 10, 1048576, 0.01, ?)`, ts); err == nil {
		t.Fatal("invalid dir_quota_alert.level must violate CHECK")
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO dir_quota_alert
		(quota_id, path, level, used_bytes, limit_bytes, used_percent, created_at)
		VALUES (1, '/srv/a', 'warning', 10, 1048576, 0.01, ?)`, ts); err != nil {
		t.Fatalf("valid dir_quota_alert: %v", err)
	}
}
