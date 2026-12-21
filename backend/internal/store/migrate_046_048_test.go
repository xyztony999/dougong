package store

import (
	"context"
	"testing"
)

// migrate_046_048_test.go 覆盖 v0.8.1 B4 增量迁移 046/047/048：
// 046 env_package_task 表重建扩 pecl（台账保留 + 序号高水位）；047 env_config_history
// 新表；048 role 表 + panel_user.custom_role_id；升级重放幂等与约束校验。

func TestMigration046_048UpgradeWithData(t *testing.T) {
	ctx := context.Background()
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	applyMigrationsUpTo(t, db, "045")
	const ts = "2026-12-20T00:00:00Z"

	// 046 前：既有包任务台账（含删除过的较大 id 以检验序列高水位）。
	for _, row := range []struct {
		id      int
		manager string
		name    string
	}{
		{1, "npm", "typescript"}, {2, "distro", "php8.3-curl"}, {5, "pip", "flask"},
	} {
		if _, err := db.ExecContext(ctx, `INSERT INTO env_package_task
			(id, env_type, manager, action, package_names, version, status, output_tail, requested_by, created_at, updated_at)
			VALUES (?, 'node', ?, 'install', ?, '', 'succeeded', 'ok', 'admin', ?, ?)`,
			row.id, row.manager, `["`+row.name+`"]`, ts, ts); err != nil {
			t.Fatalf("seed task: %v", err)
		}
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM env_package_task WHERE id = 5`); err != nil {
		t.Fatal(err)
	}
	// 048 前：既有用户与既有表（零变更断言）。
	if _, err := db.ExecContext(ctx, `INSERT INTO panel_user
		(username, password_hash, role, status, fail_count, created_at, updated_at)
		VALUES ('admin', 'hash', 'admin', 'active', 0, ?, ?)`, ts, ts); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO panel_user
		(username, password_hash, role, status, fail_count, created_at, updated_at)
		VALUES ('viewer', 'hash', 'readonly', 'active', 0, ?, ?)`, ts, ts); err != nil {
		t.Fatal(err)
	}
	// 047 前 env_install_task 既有行（047/048 不应改变既有表数据）。
	if _, err := db.ExecContext(ctx, `INSERT INTO env_install_task
		(env_type, action, status, output_tail, requested_by, created_at, updated_at)
		VALUES ('nginx', 'install', 'succeeded', '', 'admin', ?, ?)`, ts, ts); err != nil {
		t.Fatal(err)
	}

	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	tables := tableNames(t, db)
	for _, want := range []string{"env_package_task", "env_config_history", "role"} {
		if !tables[want] {
			t.Fatalf("table %s missing after upgrade", want)
		}
	}
	for _, idx := range []string{
		"idx_env_pkg_task_env_mgr_status", "idx_env_pkg_task_created",
		"idx_env_cfg_hist_file", "idx_env_cfg_hist_created",
		"idx_role_code", "idx_panel_user_custom_role",
	} {
		if indexCount(t, db, idx) != 1 {
			t.Fatalf("index %s missing after upgrade", idx)
		}
	}
	// 046：既有台账保留。
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM env_package_task`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("env_package_task rows = %d err=%v", n, err)
	}
	var mgr, names, status string
	if err := db.QueryRow(`SELECT manager, package_names, status FROM env_package_task WHERE id = 2`).
		Scan(&mgr, &names, &status); err != nil || mgr != "distro" || names != `["php8.3-curl"]` || status != "succeeded" {
		t.Fatalf("row 2 changed: %s %s %s err=%v", mgr, names, status, err)
	}
	// 046：序号高水位不回退（原 seq=5，删除后重建仍发 6）。
	if _, err := db.ExecContext(ctx, `INSERT INTO env_package_task
		(env_type, manager, action, package_names, version, status, output_tail, requested_by, created_at, updated_at)
		VALUES ('php_fpm', 'pecl', 'install', '["xdebug"]', '', 'pending', '', 'admin', ?, ?)`, ts, ts); err != nil {
		t.Fatalf("insert pecl task: %v", err)
	}
	var newID int
	if err := db.QueryRow(`SELECT id FROM env_package_task WHERE manager = 'pecl'`).Scan(&newID); err != nil || newID <= 5 {
		t.Fatalf("new pecl task id = %d err=%v (want > 5, seq preserved)", newID, err)
	}
	// 046：非法 manager 被 CHECK 拒绝。
	if _, err := db.ExecContext(ctx, `INSERT INTO env_package_task
		(env_type, manager, action, package_names, version, status, output_tail, requested_by, created_at, updated_at)
		VALUES ('node', 'bogus', 'install', '["x"]', '', 'pending', '', 'admin', ?, ?)`, ts, ts); err == nil {
		t.Fatal("invalid manager must violate CHECK")
	}
	// 047：新表结构（列齐备）。
	cols := map[string]bool{}
	for _, c := range columnNames(t, db, "env_config_history") {
		cols[c] = true
	}
	for _, c := range []string{"id", "env_type", "file_id", "php_version", "file_path", "content",
		"size_bytes", "sha256", "source", "saved_by", "saved_at"} {
		if !cols[c] {
			t.Fatalf("env_config_history missing column %s", c)
		}
	}
	// 047：env_type CHECK 十值（含 postgresql，与迁移 034 / store/envmgmt 一致）。
	if _, err := db.ExecContext(ctx, `INSERT INTO env_config_history
		(env_type, file_id, php_version, file_path, content, size_bytes, sha256, source, saved_by, saved_at)
		VALUES ('postgresql', 'main', '', '/etc/postgresql/16/main/postgresql.conf', 'x', 1, 'h', 'config_file', 'admin', ?)`, ts); err != nil {
		t.Fatalf("insert postgresql config history: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO env_config_history
		(env_type, file_id, php_version, file_path, content, size_bytes, sha256, source, saved_by, saved_at)
		VALUES ('bogus', 'main', '', '/x', 'x', 1, 'h', 'config_file', 'admin', ?)`, ts); err == nil {
		t.Fatal("invalid env_type must violate CHECK")
	}
	// 047：既有表零变更（env_install_task 行保留）。
	if err := db.QueryRow(`SELECT COUNT(*) FROM env_install_task`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("env_install_task rows = %d err=%v", n, err)
	}
	// 048：panel_user 新列存在且既有用户全 NULL；既有角色不受影响。
	colSet := map[string]bool{}
	for _, c := range columnNames(t, db, "panel_user") {
		colSet[c] = true
	}
	if !colSet["custom_role_id"] {
		t.Fatal("panel_user missing custom_role_id")
	}
	var nullCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM panel_user WHERE custom_role_id IS NULL`).Scan(&nullCount); err != nil || nullCount != 2 {
		t.Fatalf("custom_role_id null count = %d err=%v", nullCount, err)
	}
	var role string
	if err := db.QueryRow(`SELECT role FROM panel_user WHERE username = 'viewer'`).Scan(&role); err != nil || role != "readonly" {
		t.Fatalf("existing user role = %q err=%v", role, err)
	}
	// 048：role 表 name 大小写不敏感唯一 + code 唯一。
	if _, err := db.ExecContext(ctx, `INSERT INTO role (code, name, description, permissions, created_by, created_at, updated_at)
		VALUES ('custom-1', 'Ops', '', '["env.view"]', 'admin', ?, ?)`, ts, ts); err != nil {
		t.Fatalf("insert role: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO role (code, name, description, permissions, created_by, created_at, updated_at)
		VALUES ('custom-2', 'ops', '', '[]', 'admin', ?, ?)`, ts, ts); err == nil {
		t.Fatal("duplicate role name (case-insensitive) must fail UNIQUE")
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO role (code, name, description, permissions, created_by, created_at, updated_at)
		VALUES ('custom-1', 'Other', '', '[]', 'admin', ?, ?)`, ts, ts); err == nil {
		t.Fatal("duplicate role code must fail UNIQUE")
	}
	// schema_migrations 补齐 + 幂等重放。
	for _, v := range []string{"046_env_mgmt_package_pecl", "047_env_mgmt_config_history", "048_account_auth_roles"} {
		var c int
		if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = ?`, v).Scan(&c); err != nil || c != 1 {
			t.Fatalf("schema_migrations missing %s (n=%d err=%v)", v, c, err)
		}
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate again: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM env_package_task`).Scan(&n); err != nil || n != 3 {
		t.Fatalf("env_package_task rows after replay = %d err=%v", n, err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM role`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("role rows after replay = %d err=%v", n, err)
	}
}
