package store

import (
	"context"
	"testing"
)

// TestMigration035QuickDeployApp 迁移 035 形状（api-app-mgmt.md v1.7 §D）：
// quick_deploy_app 列齐备、project 唯一、https 为 0/1、db_instance_id 可空弱引用、
// 索引 idx_quick_deploy_app_created 存在；重复迁移幂等。
func TestMigration035QuickDeployApp(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	cols := map[string]bool{}
	rows, err := db.QueryContext(ctx, `PRAGMA table_info(quick_deploy_app)`)
	if err != nil {
		t.Fatalf("table_info: %v", err)
	}
	for rows.Next() {
		var cid, notNull, pk int
		var name, typ string
		var dflt any
		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
			rows.Close()
			t.Fatalf("scan: %v", err)
		}
		cols[name] = true
	}
	rows.Close()
	want := []string{"id", "project", "template_id", "directory", "host_port", "domain",
		"https", "site_id", "db_instance_id", "db_name", "db_user", "created_by",
		"created_at", "updated_at", "image", "memory_limit_mb", "cpu_limit"}
	for _, c := range want {
		if !cols[c] {
			t.Fatalf("missing column %s (have %v)", c, cols)
		}
	}
	if len(cols) != len(want) {
		t.Fatalf("column count = %d, want %d", len(cols), len(want))
	}

	var idx int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name='idx_quick_deploy_app_created'`,
	).Scan(&idx); err != nil || idx != 1 {
		t.Fatalf("index idx_quick_deploy_app_created count=%d err=%v", idx, err)
	}

	if _, err := db.ExecContext(ctx,
		`INSERT INTO quick_deploy_app (project, template_id, directory, host_port, created_by, created_at, updated_at)
		 VALUES ('demo', 'halo', '/opt/demo', 8090, 'admin', '2026-12-19T00:00:00Z', '2026-12-19T00:00:00Z')`,
	); err != nil {
		t.Fatalf("insert minimal row: %v", err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO quick_deploy_app (project, template_id, directory, host_port, created_by, created_at, updated_at)
		 VALUES ('demo', 'halo', '/opt/demo2', 8091, 'admin', '2026-12-19T00:00:00Z', '2026-12-19T00:00:00Z')`,
	); err == nil {
		t.Fatal("duplicate project must violate UNIQUE")
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate again: %v", err)
	}
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM quick_deploy_app`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("rows after re-migrate = %d err=%v", n, err)
	}
}
