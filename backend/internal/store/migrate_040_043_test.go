package store

import (
	"context"
	"strings"
	"testing"
)

// migrate_040_043_test.go 覆盖 v0.8.1 B2 增量迁移 040~043 的升级测试要求
// （api-env-mgmt.md v1.11 E 节、api-app-mgmt.md v1.8 D 节 / 5.3）：
//   - 带数据从 039 升级：新表建成、既有行逐值不变、新列取默认值 / NULL；
//   - 部分唯一索引、CHECK 约束与唯一约束；
//   - 幂等重放；全新安装与升级后表结构一致。

func TestMigration040To043UpgradeWithData(t *testing.T) {
	ctx := context.Background()
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	applyMigrationsUpTo(t, db, "039")

	// 旧版数据：quick_deploy_app 一行 + env_install_task 一行（环境级任务）。
	if _, err := db.ExecContext(ctx, `INSERT INTO quick_deploy_app
		(project, template_id, directory, host_port, domain, https, site_id, db_instance_id, db_name, db_user, created_by, created_at, updated_at)
		VALUES ('demo', 'wordpress', '/opt/demo', 8080, 'demo.example.com', 1, 's1', 3, 'qd_demo', 'qd_demo', 'admin', '2026-12-19T00:00:00Z', '2026-12-19T00:00:00Z')`); err != nil {
		t.Fatalf("seed quick_deploy_app: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO env_install_task
		(env_type, action, status, output_tail, error, requested_by, created_at, updated_at)
		VALUES ('nginx', 'install', 'succeeded', '', NULL, 'admin', '2026-12-19T00:00:00Z', '2026-12-19T00:00:00Z')`); err != nil {
		t.Fatalf("seed env_install_task: %v", err)
	}
	var before int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&before); err != nil {
		t.Fatal(err)
	}

	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate to latest: %v", err)
	}
	tables := tableNames(t, db)
	for _, want := range []string{"deploy_template", "deploy_app_task", "deploy_app_backup"} {
		if !tables[want] {
			t.Fatalf("table %s missing after upgrade (have %v)", want, tables)
		}
	}
	for _, idx := range []string{
		"idx_deploy_app_task_project_status", "idx_deploy_app_task_created",
		"idx_deploy_app_task_inflight", "idx_deploy_app_backup_project_created",
		"idx_deploy_app_backup_task", "idx_deploy_app_backup_file",
	} {
		if indexCount(t, db, idx) != 1 {
			t.Fatalf("index %s missing after upgrade", idx)
		}
	}
	// 043：快速部署既有行补列取默认值，其余字段逐值不变。
	var project, templateID, domain, siteID, image, cpuLimit string
	var hostPort, https, memLimit int
	if err := db.QueryRow(`SELECT project, template_id, host_port, domain, https, site_id, image, memory_limit_mb, cpu_limit
		FROM quick_deploy_app WHERE project = 'demo'`).Scan(&project, &templateID, &hostPort, &domain, &https, &siteID, &image, &memLimit, &cpuLimit); err != nil {
		t.Fatal(err)
	}
	if project != "demo" || templateID != "wordpress" || hostPort != 8080 || domain != "demo.example.com" ||
		https != 1 || siteID != "s1" || image != "" || memLimit != 0 || cpuLimit != "" {
		t.Fatalf("quick_deploy_app row changed: %s %s %d %s %d %s image=%q mem=%d cpu=%q",
			project, templateID, hostPort, domain, https, siteID, image, memLimit, cpuLimit)
	}
	// 040：既有任务 target_version 为 NULL；原字段不变。
	var envType, action, status string
	var target *string
	if err := db.QueryRow(`SELECT env_type, action, status, target_version FROM env_install_task`).
		Scan(&envType, &action, &status, &target); err != nil {
		t.Fatal(err)
	}
	if envType != "nginx" || action != "install" || status != "succeeded" || target != nil {
		t.Fatalf("env_install_task row changed: %s %s %s target=%v", envType, action, status, target)
	}
	// 040 CHECK：非 php_fpm 行写非空 target_version 被拒绝；php_fpm 行可写。
	if _, err := db.ExecContext(ctx, `INSERT INTO env_install_task
		(env_type, action, status, requested_by, created_at, updated_at, target_version)
		VALUES ('nginx', 'install', 'pending', 'admin', '2026-12-20T00:00:00Z', '2026-12-20T00:00:00Z', '8.2')`); err == nil {
		t.Fatal("non-php_fpm task with target_version must violate CHECK")
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO env_install_task
		(env_type, action, status, requested_by, created_at, updated_at, target_version)
		VALUES ('php_fpm', 'install', 'pending', 'admin', '2026-12-20T00:00:00Z', '2026-12-20T00:00:00Z', '8.2')`); err != nil {
		t.Fatalf("php_fpm task with target_version: %v", err)
	}
	// schema_migrations 补齐到 043。
	var versions int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&versions); err != nil {
		t.Fatal(err)
	}
	all, _ := Migrations()
	if versions != len(all) || versions < before+4 {
		t.Fatalf("schema_migrations rows = %d (before %d, embedded %d)", versions, before, len(all))
	}
	for _, v := range []string{"040_env_mgmt_php_version", "041_deploy_template", "042_deploy_app_task", "043_quick_deploy_app_enhance"} {
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = ?`, v).Scan(&n); err != nil || n != 1 {
			t.Fatalf("schema_migrations missing %s (n=%d err=%v)", v, n, err)
		}
	}
	// 幂等重放。
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate again: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM quick_deploy_app`).Scan(&before); err != nil || before != 1 {
		t.Fatalf("quick_deploy_app rows after replay = %d err=%v", before, err)
	}

	// 041/042 列齐备。
	for table, cols := range map[string][]string{
		"deploy_template": {"id", "slug", "name", "description", "category", "container_port",
			"default_host_port", "requires_database", "database_engine", "image", "compose_content",
			"created_by", "created_at", "updated_at"},
		"deploy_app_task": {"id", "project", "action", "status", "output_tail", "error_code",
			"reason", "requested_by", "created_at", "updated_at", "started_at", "finished_at"},
		"deploy_app_backup": {"id", "project", "task_id", "file_path", "size_bytes", "has_data",
			"has_database", "status", "created_by", "created_at"},
	} {
		have := "," + strings.Join(columnNames(t, db, table), ",") + ","
		for _, c := range cols {
			if !strings.Contains(have, ","+c+",") {
				t.Fatalf("%s missing column %s (%s)", table, c, have)
			}
		}
	}
}

func TestMigration041To043Constraints(t *testing.T) {
	ctx := context.Background()
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	ts := "2026-12-21T00:00:00Z"

	// 041 deploy_template：slug UNIQUE、端口 CHECK。
	if _, err := db.ExecContext(ctx, `INSERT INTO deploy_template
		(slug, name, description, category, container_port, default_host_port, requires_database, database_engine, image, compose_content, created_by, created_at, updated_at)
		VALUES ('my-app', 'My App', '', 'custom', 8080, 8080, 0, '', '', 'services: {}', 'admin', ?, ?)`, ts, ts); err != nil {
		t.Fatalf("insert deploy_template: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO deploy_template
		(slug, name, container_port, default_host_port, compose_content, created_by, created_at, updated_at)
		VALUES ('my-app', 'Dup', 8080, 8080, 'x', 'admin', ?, ?)`, ts, ts); err == nil {
		t.Fatal("duplicate slug must violate UNIQUE")
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO deploy_template
		(slug, name, container_port, default_host_port, compose_content, created_by, created_at, updated_at)
		VALUES ('bad-port', 'Bad', 70000, 8080, 'x', 'admin', ?, ?)`, ts, ts); err == nil {
		t.Fatal("container_port 70000 must violate CHECK")
	}

	// 042 deploy_app_task：同 project 同应用在途互斥（部分唯一索引）；终态后可再插入。
	insertTask := func(project, action, status string) error {
		_, e := db.ExecContext(ctx, `INSERT INTO deploy_app_task
			(project, action, status, requested_by, created_at, updated_at)
			VALUES (?, ?, ?, 'admin', ?, ?)`, project, action, status, ts, ts)
		return e
	}
	if err := insertTask("demo", "upgrade", "pending"); err != nil {
		t.Fatalf("insert pending task: %v", err)
	}
	if err := insertTask("demo", "backup", "running"); err == nil {
		t.Fatal("second in-flight task for same project must violate idx_deploy_app_task_inflight")
	}
	if _, err := db.ExecContext(ctx, `UPDATE deploy_app_task SET status='succeeded', finished_at=? WHERE project='demo'`, ts); err != nil {
		t.Fatal(err)
	}
	if err := insertTask("demo", "backup", "pending"); err != nil {
		t.Fatalf("task after terminal state: %v", err)
	}
	// 不同项目可并行。
	if err := insertTask("other", "upgrade", "pending"); err != nil {
		t.Fatalf("other project in-flight task: %v", err)
	}
	if err := insertTask("demo", "restart", "pending"); err == nil {
		t.Fatal("invalid action must violate CHECK")
	}
	if err := insertTask("x", "upgrade", "runningx"); err == nil {
		t.Fatal("invalid status must violate CHECK")
	}

	// 042 deploy_app_backup：两条 file_path=NULL 允许并存；相同非空 file_path 拒绝。
	insertBackup := func(taskID int64, filePath any) error {
		_, e := db.ExecContext(ctx, `INSERT INTO deploy_app_backup
			(project, task_id, file_path, status, created_by, created_at)
			VALUES ('demo', ?, ?, 'running', 'admin', ?)`, taskID, filePath, ts)
		return e
	}
	if err := insertBackup(1, nil); err != nil {
		t.Fatalf("backup NULL path 1: %v", err)
	}
	if err := insertBackup(2, nil); err != nil {
		t.Fatalf("backup NULL path 2: %v", err)
	}
	if err := insertBackup(3, "/data/app-backups/demo/a.tar.gz"); err != nil {
		t.Fatalf("backup path 1: %v", err)
	}
	if err := insertBackup(4, "/data/app-backups/demo/a.tar.gz"); err == nil {
		t.Fatal("duplicate non-null file_path must violate idx_deploy_app_backup_file")
	}
	if err := insertBackup(5, "/data/app-backups/demo/b.tar.gz"); err != nil {
		t.Fatalf("backup path 2: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO deploy_app_backup (project, task_id, status, created_by, created_at)
		VALUES ('demo', 6, 'done', 'admin', ?)`, ts); err == nil {
		t.Fatal("invalid backup status must violate CHECK")
	}
}

func TestMigration040To043FreshInstallMatchesUpgrade(t *testing.T) {
	ctx := context.Background()
	fresh, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = fresh.Close() })
	if err := Migrate(ctx, fresh); err != nil {
		t.Fatalf("fresh migrate: %v", err)
	}
	upgraded, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = upgraded.Close() })
	applyMigrationsUpTo(t, upgraded, "039")
	if err := Migrate(ctx, upgraded); err != nil {
		t.Fatalf("upgrade migrate: %v", err)
	}
	for _, table := range []string{
		"deploy_template", "deploy_app_task", "deploy_app_backup",
		"quick_deploy_app", "env_install_task",
	} {
		fc, uc := strings.Join(columnNames(t, fresh, table), ","), strings.Join(columnNames(t, upgraded, table), ",")
		if fc != uc {
			t.Fatalf("columns of %s differ: fresh=[%s] upgraded=[%s]", table, fc, uc)
		}
	}
}
