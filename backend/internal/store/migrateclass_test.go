package store

import (
	"strings"
	"testing"
)

// migrateclass_test.go 覆盖回滚安全门槛的机械分类（api-panel-core.md v3.8 D-P31）。
func TestClassifyMigrationMechanical(t *testing.T) {
	cases := []struct {
		name string
		sql  string
		want string
	}{
		{"create table", `CREATE TABLE IF NOT EXISTS t (id INTEGER PRIMARY KEY, name TEXT);`, MigrationCreateTable},
		{"create table with default literal containing keywords", `CREATE TABLE t (a TEXT DEFAULT 'DROP; RENAME');`, MigrationCreateTable},
		{"add column", `ALTER TABLE panel_config ADD COLUMN online_update INTEGER NOT NULL DEFAULT 0;`, MigrationAddColumn},
		{"add column without column keyword", `ALTER TABLE t ADD flag INTEGER NOT NULL DEFAULT 0;`, MigrationAddColumn},
		{"add column with trailing comment", "-- note\nALTER TABLE t ADD COLUMN x TEXT; -- trailing", MigrationAddColumn},
		{"create index", `CREATE INDEX IF NOT EXISTS idx_t ON t(a);`, MigrationCreateIndex},
		{"create unique index", `CREATE UNIQUE INDEX idx_u ON t(a) WHERE a IS NOT NULL;`, MigrationCreateIndex},
		{"create view", `CREATE VIEW v AS SELECT 1;`, MigrationCreateView},
		{"mixed additive", `CREATE TABLE a (id INT); CREATE INDEX idx_a ON a(id); ALTER TABLE t ADD COLUMN x TEXT;`, MigrationAdditiveKind},
		{"add column with default containing comma", `ALTER TABLE t ADD COLUMN x TEXT DEFAULT 'a,b';`, MigrationAddColumn},
		// 非纯新增一律 other。
		{"drop table", `DROP TABLE t;`, MigrationOther},
		{"drop column", `ALTER TABLE t DROP COLUMN x;`, MigrationOther},
		{"rename column", `ALTER TABLE t RENAME COLUMN a TO b;`, MigrationOther},
		{"rename table", `ALTER TABLE t RENAME TO t2;`, MigrationOther},
		{"multi action alter", `ALTER TABLE t ADD COLUMN a TEXT, ADD COLUMN b TEXT;`, MigrationOther},
		{"update data", `UPDATE t SET a = 1;`, MigrationOther},
		{"delete data", `DELETE FROM t WHERE a = 1;`, MigrationOther},
		{"insert seed row", `INSERT INTO t (a) VALUES (1);`, MigrationOther},
		{"create trigger", `CREATE TRIGGER trg AFTER INSERT ON t BEGIN UPDATE t SET a = 1; END;`, MigrationOther},
		{"table rebuild (create+insert+drop+rename)", `CREATE TABLE t_new (id INT); INSERT INTO t_new SELECT id FROM t; DROP TABLE t; ALTER TABLE t_new RENAME TO t;`, MigrationOther},
		{"mixed additive with non-additive", `CREATE TABLE a (id INT); DROP TABLE b;`, MigrationOther},
		{"empty", `-- only a comment`, MigrationOther},
		{"pragma", `PRAGMA foreign_keys = ON;`, MigrationOther},
	}
	for _, tc := range cases {
		if got := ClassifyMigration(tc.sql); got != tc.want {
			t.Errorf("%s: ClassifyMigration = %q, want %q", tc.name, got, tc.want)
		}
	}
}

// 内嵌迁移清单：v0.8.1 B1 新增的 036~039 必须为纯新增（面板内更新/回滚安全的
// 自洽前提——回滚安全门槛对同版本/纯新增迁移放行）。
func TestMigrationsListB1AreAdditive(t *testing.T) {
	migs, err := Migrations()
	if err != nil {
		t.Fatalf("Migrations: %v", err)
	}
	byID := map[string]string{}
	for _, m := range migs {
		byID[m.ID] = ClassifyMigration(m.SQL)
	}
	want := map[string]string{
		"036_cron_backup_restore_run":   MigrationAdditiveKind,
		"037_monitoring_metric_history": MigrationAdditiveKind,
		"038_monitoring_notify":         MigrationAdditiveKind,
		"039_panel_core_online_update":  MigrationAddColumn,
	}
	for id, kind := range want {
		got, ok := byID[id]
		if !ok {
			t.Fatalf("embedded migration %s missing", id)
		}
		if got != kind || !MigrationAdditive(got) {
			t.Fatalf("%s classified %q, want %q (additive)", id, got, kind)
		}
	}
	// 清单按文件名序升序且 ID 无 .sql 后缀。
	for i, m := range migs {
		if strings.HasSuffix(m.ID, ".sql") || m.ID == "" {
			t.Fatalf("bad migration id %q", m.ID)
		}
		if i > 0 && migs[i-1].ID >= m.ID {
			t.Fatalf("migrations not sorted: %s >= %s", migs[i-1].ID, m.ID)
		}
	}
}
