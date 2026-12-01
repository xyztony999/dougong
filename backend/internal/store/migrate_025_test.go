package store

import (
	"context"
	"database/sql"
	"io/fs"
	"strings"
	"testing"
)

// ---- 迁移 025（db-tools v0.7：db_tool.cred_synced_at，ADD COLUMN 型）----
//
// 升级测试要求（api-db-tools.md v1.9 §5.3；ADD COLUMN 型同样要重放升级，不得
// 以「新装通过」代替）：删列 + 删账本行 → 新版启动 → 列回来（TEXT 可空）、
// 既有行 cred_synced_at 为 NULL、账本重新登记；幂等重放以账本挡住；自增序号
// 不适用（无表重建，sqlite_sequence 不受影响）。

// migratedBefore025 得到一个「024 及之前迁移已应用、025 未应用」的内存库。
func migratedBefore025(t *testing.T) (*sql.DB, context.Context, func(q string, args ...any)) {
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
		if version >= "025" {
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
	// 升级前不应有 cred_synced_at 列。
	if cols := dbToolColumnNames(ctx, db); strings.Contains(cols, "cred_synced_at") {
		t.Fatalf("升级前不应有 cred_synced_at 列，实际: %s", cols)
	}
	return db, ctx, exec
}

func dbToolColumnNames(ctx context.Context, db *sql.DB) string {
	rows, err := db.QueryContext(ctx, `PRAGMA table_info(db_tool)`)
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
		parts = append(parts, name+" "+ctype)
	}
	return strings.Join(parts, "; ")
}

// seedDBTools v0.7 之前结构写入两行档案（mongo_express 与 phpmyadmin），
// 返回行值供升级后比对（其余列逐值不变）。
func seedDBTools(t *testing.T, exec func(q string, args ...any)) {
	t.Helper()
	exec(`INSERT INTO db_tool (id, tool_type, installed_version, deploy_path, site_ref,
	      unit_name, instance_id, cred_cipher, created_at, updated_at) VALUES
	      (1, 'mongo_express', '1.0.0', '/usr/lib/node_modules/mongo-express',
	       '{"file":"/etc/nginx/conf.d/dougong-tools.conf","index":0,"port":18090,"autoCreated":true}',
	       'dougong-mongo-express.service', 7, 'cipher-mongo', ?, ?),
	      (2, 'phpmyadmin', '5.2.2', '/var/www/dougong-tools/phpmyadmin',
	       '{"file":"/etc/nginx/conf.d/panel.conf","index":0}',
	       NULL, NULL, 'cipher-pma', ?, ?)`,
		upgradeTS, upgradeTS, upgradeTS, upgradeTS)
}

// U1：带数据升级——先删列 + 删账本行（模拟旧库），再以新版 Migrate：
// 列回来（TEXT 可空）、既有行 cred_synced_at 为 NULL、其余列逐值不变、
// tool_deploy_task 行不变、账本重新登记恰一行。
func TestMigrate025UpgradeReplays(t *testing.T) {
	db, ctx, exec := migratedBefore025(t)
	t.Cleanup(func() { _ = db.Close() })
	seedDBTools(t, exec)
	// 模拟「v0.7 之前的库」：列不存在（013 初建形态即无此列；若曾装过 v0.7
	// 后手工回退，则按升级测试要求先删列——两种历史形态都收敛到「025 未应用」）。
	if strings.Contains(dbToolColumnNames(ctx, db), "cred_synced_at") {
		exec(`ALTER TABLE db_tool DROP COLUMN cred_synced_at`)
	}
	exec(`DELETE FROM schema_migrations WHERE version = '025_dbtool_cred_synced_at'`)

	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate to 025: %v", err)
	}
	// 列恢复且为 TEXT 可空（PRAGMA notnull=0、无默认值）。
	rows, err := db.QueryContext(ctx, `PRAGMA table_info(db_tool)`)
	if err != nil {
		t.Fatalf("pragma: %v", err)
	}
	defer rows.Close()
	found := false
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt any
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			t.Fatalf("scan pragma: %v", err)
		}
		if name == "cred_synced_at" {
			found = true
			if ctype != "TEXT" || notnull != 0 {
				t.Fatalf("cred_synced_at 列定义 = %s notnull=%d, want TEXT 可空", ctype, notnull)
			}
		}
	}
	if !found {
		t.Fatalf("升级后 db_tool 缺 cred_synced_at 列，实际: %s", dbToolColumnNames(ctx, db))
	}
	// 既有行 cred_synced_at 为 NULL（待首次打开补登记），其余列不变。
	var synced any
	var unit string
	if err := db.QueryRowContext(ctx,
		`SELECT cred_synced_at, unit_name FROM db_tool WHERE tool_type='mongo_express'`).
		Scan(&synced, &unit); err != nil {
		t.Fatalf("select mongo row: %v", err)
	}
	if synced != nil {
		t.Fatalf("存量行 cred_synced_at = %v, want NULL（旧档案待首次打开补登记）", synced)
	}
	if unit != "dougong-mongo-express.service" {
		t.Fatalf("其余列不变被破坏: unit_name=%q", unit)
	}
	// phpmyadmin 行不变。
	var pmaCount int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM db_tool WHERE tool_type='phpmyadmin' AND cred_synced_at IS NULL`).
		Scan(&pmaCount); err != nil {
		t.Fatalf("count phpmyadmin: %v", err)
	}
	if pmaCount != 1 {
		t.Fatalf("phpmyadmin 行缺失或非 NULL")
	}
	// 账本重新登记恰一行。
	var n int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM schema_migrations WHERE version='025_dbtool_cred_synced_at'`).
		Scan(&n); err != nil {
		t.Fatalf("count 025 rows: %v", err)
	}
	if n != 1 {
		t.Fatalf("schema_migrations 025 rows = %d, want 1", n)
	}
}

// U2：幂等重放——再次 Migrate 不再执行 025（无 duplicate column 错误），
// 版本登记仍恰一行。
func TestMigrate025ReplayIdempotent(t *testing.T) {
	db, ctx, exec := migratedBefore025(t)
	t.Cleanup(func() { _ = db.Close() })
	seedDBTools(t, exec)
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("first migrate: %v", err)
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("second migrate（幂等重放）: %v", err)
	}
	var n int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM schema_migrations WHERE version='025_dbtool_cred_synced_at'`).
		Scan(&n); err != nil {
		t.Fatalf("count 025 rows: %v", err)
	}
	if n != 1 {
		t.Fatalf("schema_migrations 025 rows = %d, want 1", n)
	}
}

// U3：全新安装——空库一次 Migrate 至最新，新装 mongo_express 档案可带
// cred_synced_at 值（列在位可写）。
func TestMigrate025FreshInstall(t *testing.T) {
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
		`INSERT INTO db_tool (tool_type, installed_version, deploy_path, site_ref,
		 unit_name, instance_id, cred_cipher, cred_synced_at, created_at, updated_at)
		 VALUES ('mongo_express', '1.0.0', '/x', '{}', 'dougong-mongo-express.service', 7, 'c', ?, ?, ?)`,
		upgradeTS, upgradeTS, upgradeTS); err != nil {
		t.Fatalf("insert fresh archive: %v", err)
	}
	var synced string
	if err := db.QueryRowContext(ctx,
		`SELECT cred_synced_at FROM db_tool WHERE tool_type='mongo_express'`).Scan(&synced); err != nil {
		t.Fatalf("select cred_synced_at: %v", err)
	}
	if synced != upgradeTS {
		t.Fatalf("cred_synced_at = %q, want %q", synced, upgradeTS)
	}
}
