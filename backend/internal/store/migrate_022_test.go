package store

import (
	"context"
	"database/sql"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// ---- 带数据升级（迁移 022：app 表重建，健康检查三列）----
//
// 对应已部署主机的升级路径：库里已有 018 形态的项目与任务，再升到 022。
// 硬要求（api-app-mgmt v1.3 E 节）：自增序号必须带到新表——缺这一步的重建会使
// 升级前已删除项目的 id 被重新发放（app_task 永久保留，新项目会挂上旧项目
// 的历史任务）；变异检验：去掉 sqlite_sequence 两条语句，TestMigrate022*
// 必须变红。

// upgradedDB22 得到一个「旧版库（≤021）升级到当前」的内存库：先逐个应用 022
// 之前的迁移，用 seed 写入旧版形态的数据，再跑完整迁移（此时只剩 022 及之后
// 未应用）。
func upgradedDB22(t *testing.T, seed func(exec func(q string, args ...any))) (*sql.DB, context.Context) {
	t.Helper()
	names, err := fs.Glob(migrationsFS, "migrations/*.sql")
	if err != nil {
		t.Fatalf("glob migrations: %v", err)
	}
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() {
		if cerr := db.Close(); cerr != nil {
			t.Errorf("close: %v", cerr)
		}
	})
	ctx := context.Background()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q, args...); err != nil {
			t.Fatalf("exec failed: %v\n%s", err, q)
		}
	}
	// 版本表平时由 MigrateFS 先建；这里直接用 applyMigration，所以先建出来。
	exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version    TEXT PRIMARY KEY,
		applied_at DATETIME NOT NULL
	)`)
	for _, name := range names {
		version := strings.TrimSuffix(filepath.Base(name), ".sql")
		if version >= "022" {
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
	if cols := appColumnDefs(ctx, db); strings.Contains(cols, "health_url") {
		t.Fatalf("升级前不应有 health_url 列，实际: %s", cols)
	}
	if seed != nil {
		seed(exec)
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db, ctx
}

// TestMigrate022PreservesExistingApps 带数据升级主场景：既有项目（两种运行时
// 三种启动方式）、任务台账一行不丢且逐字段不变；health 三列取缺省（NULL/30/200）；
// 自增序号不回落；新 CHECK 约束生效；integrity_check ok；版本表含 022。
func TestMigrate022PreservesExistingApps(t *testing.T) {
	db, ctx := upgradedDB22(t, func(exec func(q string, args ...any)) {
		// 018 形态数据：preset_fastapi / custom / node_file 各一（覆盖两种运行时）。
		exec(`INSERT INTO app (id, name, dir, entry, runtime, start_mode, start_spec, listen_port, unit_name, created_by, created_at, updated_at) VALUES
			(1, 'nim-proxy', '/opt/nim', 'app.py', 'python', 'preset_fastapi', '{"module":"app","app":"app"}', 8100, 'dougong-app-nim-proxy.service', 'admin', ?, ?),
			(2, 'leg-worker', '/opt/leg', 'main.py', 'python', 'custom', '{"command":".venv/bin/python main.py"}', 8090, 'dougong-app-leg-worker.service', 'admin', ?, ?),
			(3, 'web-node', '/opt/web', 'server.js', 'node', 'node_file', '{"file":"server.js"}', 8080, 'dougong-app-web-node.service', 'admin', ?, ?)`,
			upgradeTS, upgradeTS, upgradeTS, upgradeTS, upgradeTS, upgradeTS)
		// id 更大的项目已被删除：自增序号停在 5。
		exec(`INSERT INTO app (id, name, dir, entry, runtime, start_mode, start_spec, listen_port, unit_name, created_by, created_at, updated_at) VALUES
			(5, 'gone', '/opt/gone', 'x.py', 'python', 'preset_fastapi', '{"module":"x","app":"x"}', 8070, 'dougong-app-gone.service', 'admin', ?, ?)`,
			upgradeTS, upgradeTS)
		exec(`DELETE FROM app WHERE id = 5`)
		exec(`INSERT INTO app_task (id, app_id, app_name, action, status, requested_by, created_at, updated_at) VALUES
			(1, 1, 'nim-proxy', 'create', 'succeeded', 'admin', ?, ?),
			(2, 3, 'web-node', 'create', 'succeeded', 'admin', ?, ?)`,
			upgradeTS, upgradeTS, upgradeTS, upgradeTS)
	})
	t.Cleanup(func() { _ = db.Close() })

	// 既有行逐字段保留；health 三列缺省（health_url NULL / 30 / 200）。
	got := dumpHealthRows(t, ctx, db, `SELECT id, name, dir, entry, runtime, start_mode, start_spec,
		listen_port, unit_name, health_url, health_interval_seconds, health_expected_status,
		created_by, created_at, updated_at FROM app ORDER BY id`)
	want := [][]string{
		{"1", "nim-proxy", "/opt/nim", "app.py", "python", "preset_fastapi", `{"module":"app","app":"app"}`, "8100", "dougong-app-nim-proxy.service", "NULL", "30", "200", "admin", upgradeTS, upgradeTS},
		{"2", "leg-worker", "/opt/leg", "main.py", "python", "custom", `{"command":".venv/bin/python main.py"}`, "8090", "dougong-app-leg-worker.service", "NULL", "30", "200", "admin", upgradeTS, upgradeTS},
		{"3", "web-node", "/opt/web", "server.js", "node", "node_file", `{"file":"server.js"}`, "8080", "dougong-app-web-node.service", "NULL", "30", "200", "admin", upgradeTS, upgradeTS},
	}
	if len(got) != len(want) {
		t.Fatalf("升级后 app 行数 = %d, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if strings.Join(got[i], "|") != strings.Join(want[i], "|") {
			t.Errorf("app 第 %d 行升级后变了:\n got  %v\n want %v", i, got[i], want[i])
		}
	}

	// 任务台账不受重建影响。
	if n := queryCount(ctx, db, `SELECT COUNT(*) FROM app_task WHERE status = 'succeeded'`); n != 2 {
		t.Fatalf("app_task 行数 = %d, want 2", n)
	}

	// 自增序号不回落：下一个 id = 6（已删除的 id=5 不被重新发放）。
	if id := insertApp(t, ctx, db, "new-app", 3000); id != 6 {
		t.Fatalf("升级后新建项目的 id = %d, want 6（自增序号回落了）", id)
	}

	// 新 CHECK 约束生效：间隔 5/4000、状态码 99/600 被拒；health_url 可为 NULL
	// （insertApp 未带 health_url 即写入成功，已隐式覆盖）。
	for name, q := range map[string]string{
		"interval 下越界":      `INSERT INTO app (name, dir, entry, runtime, start_mode, listen_port, unit_name, health_url, health_interval_seconds, health_expected_status, created_by, created_at, updated_at) VALUES ('bad1', '/x', 'a.py', 'python', 'custom', 9001, 'dougong-app-bad1.service', 'http://127.0.0.1:9/p', 5, 200, 'admin', ?, ?)`,
		"interval 上越界":      `INSERT INTO app (name, dir, entry, runtime, start_mode, listen_port, unit_name, health_url, health_interval_seconds, health_expected_status, created_by, created_at, updated_at) VALUES ('bad2', '/x', 'a.py', 'python', 'custom', 9002, 'dougong-app-bad2.service', 'http://127.0.0.1:9/p', 4000, 200, 'admin', ?, ?)`,
		"status 下越界":        `INSERT INTO app (name, dir, entry, runtime, start_mode, listen_port, unit_name, health_url, health_interval_seconds, health_expected_status, created_by, created_at, updated_at) VALUES ('bad3', '/x', 'a.py', 'python', 'custom', 9003, 'dougong-app-bad3.service', 'http://127.0.0.1:9/p', 30, 99, 'admin', ?, ?)`,
		"status 上越界":        `INSERT INTO app (name, dir, entry, runtime, start_mode, listen_port, unit_name, health_url, health_interval_seconds, health_expected_status, created_by, created_at, updated_at) VALUES ('bad4', '/x', 'a.py', 'python', 'custom', 9004, 'dougong-app-bad4.service', 'http://127.0.0.1:9/p', 30, 600, 'admin', ?, ?)`,
		"health_url 为 NULL": `INSERT INTO app (name, dir, entry, runtime, start_mode, listen_port, unit_name, health_interval_seconds, health_expected_status, created_by, created_at, updated_at) VALUES ('oknull', '/x', 'a.py', 'python', 'custom', 9005, 'dougong-app-oknull.service', 30, 200, 'admin', ?, ?)`,
	} {
		if strings.HasPrefix(name, "health_url") {
			if _, err := db.ExecContext(ctx, q, upgradeTS, upgradeTS); err != nil {
				t.Errorf("%s：合法写入被拒: %v", name, err)
			}
			continue
		}
		if _, err := db.ExecContext(ctx, q, upgradeTS, upgradeTS); err == nil {
			t.Errorf("%s：应被拒绝的写入成功了", name)
		}
	}

	// 列定义：三列带 NOT NULL 与缺省值；health_url 可空。
	cols := appColumnDefs(ctx, db)
	for _, frag := range []string{
		"health_url TEXT notnull=0",
		"health_interval_seconds INTEGER notnull=1 dflt=[30]",
		"health_expected_status INTEGER notnull=1 dflt=[200]",
	} {
		if !strings.Contains(cols, frag) {
			t.Fatalf("列定义缺 %q: %s", frag, cols)
		}
	}

	// 库完整性与版本登记。
	if integrity := queryScalar(ctx, db, `PRAGMA integrity_check`); integrity != "ok" {
		t.Fatalf("integrity_check = %q", integrity)
	}
	if applied := queryCount(ctx, db, `SELECT COUNT(*) FROM schema_migrations WHERE version = '022_app_health'`); applied != 1 {
		t.Fatalf("schema_migrations 022 登记 = %d, want 1", applied)
	}
}

// TestMigrate022KeepsAutoincrementHighWaterMark 自增序号两端：表里的项目全部
// 删除过（序号停在更大的数上）、从未建过项目。
func TestMigrate022KeepsAutoincrementHighWaterMark(t *testing.T) {
	const fiveApps = `INSERT INTO app (id, name, dir, entry, runtime, start_mode, start_spec, listen_port, unit_name, created_by, created_at, updated_at) VALUES
		(1, 'a1', '/opt/a1', 'app.py', 'python', 'preset_fastapi', '{"module":"app","app":"app"}', 8101, 'dougong-app-a1.service', 'admin', ?, ?),
		(2, 'a2', '/opt/a2', 'app.py', 'python', 'preset_fastapi', '{"module":"app","app":"app"}', 8102, 'dougong-app-a2.service', 'admin', ?, ?),
		(3, 'a3', '/opt/a3', 'app.py', 'python', 'preset_fastapi', '{"module":"app","app":"app"}', 8103, 'dougong-app-a3.service', 'admin', ?, ?),
		(4, 'a4', '/opt/a4', 'app.py', 'node', 'node_file', '{"file":"index.js"}', 8104, 'dougong-app-a4.service', 'admin', ?, ?),
		(5, 'a5', '/opt/a5', 'app.py', 'node', 'npm_script', '{"script":"start"}', 8105, 'dougong-app-a5.service', 'admin', ?, ?)`

	t.Run("项目全部删除后升级：新项目不沿用已删除的 id", func(t *testing.T) {
		db, ctx := upgradedDB22(t, func(exec func(q string, args ...any)) {
			exec(fiveApps, upgradeTS, upgradeTS, upgradeTS, upgradeTS, upgradeTS,
				upgradeTS, upgradeTS, upgradeTS, upgradeTS, upgradeTS)
			exec(`DELETE FROM app`)
		})
		t.Cleanup(func() { _ = db.Close() })
		if n := queryCount(ctx, db, `SELECT COUNT(*) FROM app`); n != 0 {
			t.Fatalf("升级后 app 行数 = %d, want 0", n)
		}
		if id := insertApp(t, ctx, db, "fresh", 3001); id != 6 {
			t.Fatalf("升级后新建项目的 id = %d, want 6（已删除项目的 id 被重新发放）", id)
		}
	})

	t.Run("从未建过项目：新项目从 1 开始", func(t *testing.T) {
		db, ctx := upgradedDB22(t, nil)
		t.Cleanup(func() { _ = db.Close() })
		if id := insertApp(t, ctx, db, "first", 3002); id != 1 {
			t.Fatalf("空库升级后新建项目的 id = %d, want 1", id)
		}
	})
}

// TestMigrate022Idempotent 已在 022 的库再次执行迁移：无变更、无错误（迁移
// 框架按文件名登记幂等）。
func TestMigrate022Idempotent(t *testing.T) {
	db, ctx := upgradedDB22(t, nil)
	t.Cleanup(func() { _ = db.Close() })
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	if applied := queryCount(ctx, db, `SELECT COUNT(*) FROM schema_migrations WHERE version = '022_app_health'`); applied != 1 {
		t.Fatalf("022 登记 = %d, want 1（幂等）", applied)
	}
	// 重建后新库上正常写入不受影响（空库首个项目 id=1）。
	if id := insertApp(t, ctx, db, "again", 3003); id != 1 {
		t.Fatalf("幂等重跑后再写入 id = %d, want 1", id)
	}
}

// dumpHealthRows 查询结果取字符串矩阵（NULL 显式记为 "NULL"——health_url 的
// 缺省形态是断言对象，不能像 dumpRows 那样把 NULL 当失败）。
func dumpHealthRows(t *testing.T, ctx context.Context, db *sql.DB, q string) [][]string {
	t.Helper()
	rows, err := db.QueryContext(ctx, q)
	if err != nil {
		t.Fatalf("query failed: %v\n%s", err, q)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		t.Fatalf("columns: %v", err)
	}
	var out [][]string
	for rows.Next() {
		vals := make([]sql.NullString, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			t.Fatalf("scan: %v", err)
		}
		row := make([]string, len(cols))
		for i, v := range vals {
			if !v.Valid {
				row[i] = "NULL"
				continue
			}
			row[i] = v.String
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
	return out
}
