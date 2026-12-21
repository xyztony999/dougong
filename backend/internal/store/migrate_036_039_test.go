package store

import (
	"context"
	"database/sql"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// migrate_036_039_test.go 覆盖 v0.8.1 B1 增量迁移 036~039 的升级测试要求
// （api-cron-backup.md v2.4 U6~U10、api-monitoring.md v1.5 U1~U5、
// api-panel-core.md v3.8 迁移 039）：
//   - 带数据从 035 升级：新表建成、既有行逐值不变、037 单行表迁移后为空（W-05）；
//   - 幂等重放；全新安装表结构一致；
//   - 部分唯一索引（全机单还原）、主键唯一性、CHECK 约束与列默认值。

// applyMigrationsUpTo 仅执行版本号 ≤ maxID 的迁移（模拟旧版二进制建库到该版本）。
func applyMigrationsUpTo(t *testing.T, db *sql.DB, maxID string) {
	t.Helper()
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT PRIMARY KEY, applied_at DATETIME NOT NULL)`); err != nil {
		t.Fatalf("create schema_migrations: %v", err)
	}
	names, err := fs.Glob(migrationsFS, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(names)
	for _, name := range names {
		version := strings.TrimSuffix(filepath.Base(name), ".sql")
		// 迁移编号 = 文件名前 3 位数字（"036_..." → "036"）。
		if len(version) < 3 || version[:3] > maxID {
			continue
		}
		body, err := migrationsFS.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, string(body)); err != nil {
			t.Fatalf("apply %s: %v", version, err)
		}
		if _, err := db.ExecContext(ctx, `INSERT INTO schema_migrations(version, applied_at) VALUES(?, ?)`,
			version, "2026-12-19T00:00:00Z"); err != nil {
			t.Fatalf("record %s: %v", version, err)
		}
	}
}

func tableNames(t *testing.T, db *sql.DB) map[string]bool {
	t.Helper()
	rows, err := db.Query(`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		out[n] = true
	}
	return out
}

func indexCount(t *testing.T, db *sql.DB, name string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name=?`, name).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func columnNames(t *testing.T, db *sql.DB, table string) []string {
	t.Helper()
	rows, err := db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var cid, notNull, pk int
		var name, typ string
		var dflt any
		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
			t.Fatal(err)
		}
		out = append(out, name)
	}
	return out
}

// U1/U2：带数据从 035 升级到 039；幂等重放。
func TestMigration036To039UpgradeWithData(t *testing.T) {
	ctx := context.Background()
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	applyMigrationsUpTo(t, db, "035")

	// 旧版数据：panel_config 单例 + 告警规则 + schema_migrations 35 行。
	if _, err := db.ExecContext(ctx, `INSERT INTO panel_config
		(id, listen_scope, listen_address, listen_port, entry_path_enabled, entry_path, bind_domain, https_mode, update_check, lang, updated_at)
		VALUES (1, 'custom', '127.0.0.1', 8688, 1, 'EntryPath123', NULL, 'off', 1, 'zh-CN', '2026-12-19T00:00:00Z')`); err != nil {
		t.Fatalf("seed panel_config: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO monitoring_alert_rule (metric, threshold, duration_minutes, enabled, created_at, updated_at)
		VALUES ('cpu', 90, 5, 1, '2026-12-19T00:00:00Z', '2026-12-19T00:00:00Z')`); err != nil {
		t.Fatalf("seed alert rule: %v", err)
	}
	var before int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&before); err != nil {
		t.Fatal(err)
	}

	// 升级：Migrate 只补跑 036~039。
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate to latest: %v", err)
	}
	tables := tableNames(t, db)
	for _, want := range []string{
		"restore_run",
		"monitoring_history_setting", "monitoring_minute", "monitoring_minute_mount",
		"monitoring_minute_disk", "monitoring_minute_net",
		"monitoring_notify_channel", "monitoring_notify_log",
	} {
		if !tables[want] {
			t.Fatalf("table %s missing after upgrade (have %v)", want, tables)
		}
	}
	for _, idx := range []string{
		"idx_restore_run", "idx_restore_job", "idx_restore_running",
		"idx_minute_disk_ts", "idx_minute_net_ts", "idx_notify_log_created", "idx_notify_log_channel",
	} {
		if indexCount(t, db, idx) != 1 {
			t.Fatalf("index %s missing after upgrade", idx)
		}
	}
	// 037 单行表迁移后为空表（W-05：迁移不含种子行）；面板启动 EnsureSingleton 才写入。
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM monitoring_history_setting`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("monitoring_history_setting rows after migrate = %d err=%v, want 0 (no seed row, W-05)", n, err)
	}
	// 既有数据逐值不变。
	var scope, lang, updated string
	var port int
	if err := db.QueryRow(`SELECT listen_scope, listen_port, lang, updated_at FROM panel_config WHERE id = 1`).Scan(&scope, &port, &lang, &updated); err != nil {
		t.Fatal(err)
	}
	if scope != "custom" || port != 8688 || lang != "zh-CN" || updated != "2026-12-19T00:00:00Z" {
		t.Fatalf("panel_config row changed by upgrade: %s %d %s %s", scope, port, lang, updated)
	}
	// 039 加列默认值 0（存量装机升级后在线更新保持关闭）：但旧行不受影响。
	var onlineUpdate int
	if err := db.QueryRow(`SELECT online_update FROM panel_config WHERE id = 1`).Scan(&onlineUpdate); err != nil || onlineUpdate != 0 {
		t.Fatalf("panel_config.online_update after upgrade = %d err=%v, want 0", onlineUpdate, err)
	}
	var rules int
	if err := db.QueryRow(`SELECT COUNT(*) FROM monitoring_alert_rule`).Scan(&rules); err != nil || rules != 1 {
		t.Fatalf("monitoring_alert_rule rows = %d err=%v", rules, err)
	}
	// schema_migrations 补齐到 039。
	var versions int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&versions); err != nil {
		t.Fatal(err)
	}
	all, _ := Migrations()
	if versions != len(all) || versions <= before+4 {
		t.Fatalf("schema_migrations rows = %d (before %d, embedded %d)", versions, before, len(all))
	}

	// 幂等重放：再次 Migrate 不再执行任何迁移、数据不变。
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate again: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&versions); err != nil || versions != len(all) {
		t.Fatalf("schema_migrations rows after replay = %d err=%v", versions, err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM panel_config`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("panel_config rows after replay = %d err=%v", n, err)
	}
}

// U3：全新安装（空库一次 Migrate）表结构与升级结果一致（表集合 + 新表列集合）。
func TestMigration036To039FreshInstallMatchesUpgrade(t *testing.T) {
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
	applyMigrationsUpTo(t, upgraded, "035")
	if err := Migrate(ctx, upgraded); err != nil {
		t.Fatalf("upgrade migrate: %v", err)
	}
	fa, ua := tableNames(t, fresh), tableNames(t, upgraded)
	if len(fa) != len(ua) {
		t.Fatalf("table set differs: fresh=%v upgraded=%v", fa, ua)
	}
	for name := range fa {
		if !ua[name] {
			t.Fatalf("table %s only in fresh install", name)
		}
	}
	for _, table := range []string{
		"restore_run", "monitoring_history_setting", "monitoring_minute", "monitoring_minute_mount",
		"monitoring_minute_disk", "monitoring_minute_net", "monitoring_notify_channel",
		"monitoring_notify_log", "panel_config",
	} {
		fc, uc := strings.Join(columnNames(t, fresh, table), ","), strings.Join(columnNames(t, upgraded, table), ",")
		if fc != uc {
			t.Fatalf("columns of %s differ: fresh=[%s] upgraded=[%s]", table, fc, uc)
		}
	}
}

// U6~U10（036）：restore_run 形状、状态 CHECK、全机单还原部分唯一索引与终态可多条。
func TestMigration036RestoreRunConstraint(t *testing.T) {
	ctx := context.Background()
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	insert := func(status string) error {
		_, e := db.ExecContext(ctx, `INSERT INTO restore_run
			(run_id, job_id, job_name, rollback_of, status, requested_by, sources, error_message, started_at, finished_at)
			VALUES (1, 2, 'nightly', NULL, ?, 'admin', '[]', NULL, '2026-12-20T00:00:00Z', NULL)`, status)
		return e
	}
	if err := insert("running"); err != nil {
		t.Fatalf("insert running: %v", err)
	}
	// 全机单还原（I-13）：第二条 running 被部分唯一索引拒绝。
	if err := insert("running"); err == nil {
		t.Fatal("second running restore_run must violate idx_restore_running")
	}
	// 终态 can 多条。
	for _, st := range []string{"success", "partial", "failure"} {
		if err := insert(st); err != nil {
			t.Fatalf("insert terminal %s: %v", st, err)
		}
	}
	// 终态后互斥解除：可再插入 running。
	if _, err := db.ExecContext(ctx, `UPDATE restore_run SET status = 'success', finished_at = '2026-12-20T00:01:00Z' WHERE status = 'running'`); err != nil {
		t.Fatal(err)
	}
	if err := insert("running"); err != nil {
		t.Fatalf("running after prior finished: %v", err)
	}
	// 状态 CHECK 拒绝非法取值。
	if err := insert("done"); err == nil {
		t.Fatal("invalid status must violate CHECK")
	}
	// 列齐备。
	cols := strings.Join(columnNames(t, db, "restore_run"), ",")
	for _, c := range []string{"id", "run_id", "job_id", "job_name", "rollback_of", "status", "requested_by", "sources", "error_message", "started_at", "finished_at"} {
		if !strings.Contains(","+cols+",", ","+c+",") {
			t.Fatalf("restore_run missing column %s (%s)", c, cols)
		}
	}
}

// U4（037）：主表与明细子表主键唯一（同 ts / 同 (ts, 设备) 二次写入被拒或 IGNORE
// 跳过，不产生重复行）；设置单行 CHECK。
func TestMigration037HistoryConstraints(t *testing.T) {
	ctx := context.Background()
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	ts := "2026-12-20T10:00:00Z"
	if _, err := db.ExecContext(ctx, `INSERT INTO monitoring_minute (ts, cpu_total) VALUES (?, 12.5)`, ts); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO monitoring_minute (ts, cpu_total) VALUES (?, 99)`, ts); err == nil {
		t.Fatal("duplicate monitoring_minute ts must violate PRIMARY KEY")
	}
	if _, err := db.ExecContext(ctx, `INSERT OR IGNORE INTO monitoring_minute (ts, cpu_total) VALUES (?, 99)`, ts); err != nil {
		t.Fatal(err)
	}
	var cpu float64
	var n int
	if err := db.QueryRow(`SELECT COUNT(*), MAX(cpu_total) FROM monitoring_minute`).Scan(&n, &cpu); err != nil || n != 1 || cpu != 12.5 {
		t.Fatalf("minute rows=%d cpu=%v err=%v", n, cpu, err)
	}
	// 明细子表复合主键。
	if _, err := db.ExecContext(ctx, `INSERT INTO monitoring_minute_mount (ts, mount, total_bytes, used_bytes) VALUES (?, '/', 1, 1)`, ts); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO monitoring_minute_mount (ts, mount, total_bytes, used_bytes) VALUES (?, '/', 2, 2)`, ts); err == nil {
		t.Fatal("duplicate (ts, mount) must violate PRIMARY KEY")
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO monitoring_minute_disk (ts, device, read_bps, write_bps) VALUES (?, 'sda', 1, 1)`, ts); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO monitoring_minute_disk (ts, device, read_bps, write_bps) VALUES (?, 'sda', 2, 2)`, ts); err == nil {
		t.Fatal("duplicate (ts, device) must violate PRIMARY KEY")
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO monitoring_minute_net (ts, interface, up_bps, down_bps) VALUES (?, 'eth0', 1, 1)`, ts); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO monitoring_minute_net (ts, interface, up_bps, down_bps) VALUES (?, 'eth0', 2, 2)`, ts); err == nil {
		t.Fatal("duplicate (ts, interface) must violate PRIMARY KEY")
	}
	// 设置单行 CHECK：id 仅允许 1；retention_days 7..365（CHECK 约束兜底）。
	if _, err := db.ExecContext(ctx, `INSERT INTO monitoring_history_setting (id, retention_days, updated_at) VALUES (1, 30, ?)`, ts); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO monitoring_history_setting (id, retention_days, updated_at) VALUES (2, 30, ?)`, ts); err == nil {
		t.Fatal("id=2 must violate CHECK (id = 1)")
	}
	for _, bad := range []int{6, 366} {
		if _, err := db.ExecContext(ctx, `UPDATE monitoring_history_setting SET retention_days = ? WHERE id = 1`, bad); err == nil {
			t.Fatalf("retention_days=%d must violate CHECK 7..365", bad)
		}
	}
}

// U（038）：通知渠道类型 CHECK / name 唯一 / 默认值；发送记录枚举 CHECK 与可空引用。
func TestMigration038NotifyConstraints(t *testing.T) {
	ctx := context.Background()
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	ts := "2026-12-20T10:00:00Z"
	if _, err := db.ExecContext(ctx, `INSERT INTO monitoring_notify_channel (name, type, config, created_at, updated_at) VALUES ('a', 'smtp', '{}', ?, ?)`, ts, ts); err != nil {
		t.Fatal(err)
	}
	var enabled, recover int
	var ruleIDs string
	if err := db.QueryRow(`SELECT enabled, notify_recover, rule_ids FROM monitoring_notify_channel WHERE name = 'a'`).Scan(&enabled, &recover, &ruleIDs); err != nil {
		t.Fatal(err)
	}
	if enabled != 1 || recover != 1 || ruleIDs != "[]" {
		t.Fatalf("defaults = enabled:%d recover:%d rule_ids:%s", enabled, recover, ruleIDs)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO monitoring_notify_channel (name, type, config, created_at, updated_at) VALUES ('a', 'webhook', '{}', ?, ?)`, ts, ts); err == nil {
		t.Fatal("duplicate name must violate UNIQUE")
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO monitoring_notify_channel (name, type, config, created_at, updated_at) VALUES ('b', 'slack', '{}', ?, ?)`, ts, ts); err == nil {
		t.Fatal("invalid channel type must violate CHECK")
	}
	// 发送记录：kind / status CHECK；rule_id 可空（kind=test）。
	if _, err := db.ExecContext(ctx, `INSERT INTO monitoring_notify_log
		(kind, channel_id, channel_name, channel_type, rule_id, rule_label, status, attempts, http_status, error_summary, duration_ms, created_at)
		VALUES ('test', 1, 'a', 'smtp', NULL, NULL, 'success', 1, NULL, NULL, 5, ?)`, ts); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO monitoring_notify_log (kind, channel_id, channel_name, channel_type, status, attempts, duration_ms, created_at) VALUES ('bogus', 1, 'a', 'smtp', 'success', 1, 1, ?)`, ts); err == nil {
		t.Fatal("invalid log kind must violate CHECK")
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO monitoring_notify_log (kind, channel_id, channel_name, channel_type, status, attempts, duration_ms, created_at) VALUES ('alert', 1, 'a', 'smtp', 'pending', 1, 1, ?)`, ts); err == nil {
		t.Fatal("invalid log status must violate CHECK")
	}
}

// 039：panel_config.online_update 加列 NOT NULL DEFAULT 0（INSERT 省略时取 0）。
func TestMigration039OnlineUpdateColumn(t *testing.T) {
	ctx := context.Background()
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO panel_config (id, listen_port, updated_at) VALUES (1, 8687, '2026-12-20T00:00:00Z')`); err != nil {
		t.Fatalf("insert panel_config without online_update: %v", err)
	}
	var v int
	if err := db.QueryRow(`SELECT online_update FROM panel_config WHERE id = 1`).Scan(&v); err != nil || v != 0 {
		t.Fatalf("online_update default = %d err=%v, want 0", v, err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE panel_config SET online_update = 1 WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
}
