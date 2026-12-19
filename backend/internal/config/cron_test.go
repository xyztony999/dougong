package config

import (
	"os"
	"path/filepath"
	"testing"
)

// v0.7：cron.mongodump_bin 配置键（api-cron-backup.md v2.0 §3.4）——默认值、
// 环境变量 DOUGONG_MONGODUMP_BIN 覆盖、空值启动校验失败（与 cron.* 其余
// 二进制键同口径）。
func TestCronMongodumpBin(t *testing.T) {
	def := Defaults()
	if def.Cron.MongodumpBin != "mongodump" {
		t.Fatalf("default mongodump_bin = %q, want mongodump", def.Cron.MongodumpBin)
	}

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "dougong.json")
	if err := os.WriteFile(cfgPath, []byte(`{"cron":{"mongodump_bin":"/opt/tools/mongodump"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Cron.MongodumpBin != "/opt/tools/mongodump" {
		t.Fatalf("file mongodump_bin = %q", cfg.Cron.MongodumpBin)
	}

	t.Setenv("DOUGONG_MONGODUMP_BIN", "mongodump-100.9")
	cfg2, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("load with env: %v", err)
	}
	if cfg2.Cron.MongodumpBin != "mongodump-100.9" {
		t.Fatalf("env mongodump_bin = %q, want override", cfg2.Cron.MongodumpBin)
	}

	// 空值 → 启动校验失败（fail-fast；先清掉本测试先前注入的环境变量覆盖）。
	if err := os.Unsetenv("DOUGONG_MONGODUMP_BIN"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, []byte(`{"cron":{"mongodump_bin":""}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(cfgPath); err == nil {
		t.Fatalf("empty mongodump_bin must fail validation")
	}
}

// v0.8.0：cron.pg_dump_bin 配置键（api-cron-backup.md v2.3 §3.4）——默认值、
// 环境变量 DOUGONG_PG_DUMP_BIN 覆盖、空值启动校验失败（与 cron.* 其余
// 二进制键同口径）。
func TestCronPgDumpBin(t *testing.T) {
	def := Defaults()
	if def.Cron.PgDumpBin != "pg_dump" {
		t.Fatalf("default pg_dump_bin = %q, want pg_dump", def.Cron.PgDumpBin)
	}

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "dougong.json")
	if err := os.WriteFile(cfgPath, []byte(`{"cron":{"pg_dump_bin":"/opt/pg/bin/pg_dump"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Cron.PgDumpBin != "/opt/pg/bin/pg_dump" {
		t.Fatalf("file pg_dump_bin = %q", cfg.Cron.PgDumpBin)
	}

	t.Setenv("DOUGONG_PG_DUMP_BIN", "pg_dump-16")
	cfg2, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("load with env: %v", err)
	}
	if cfg2.Cron.PgDumpBin != "pg_dump-16" {
		t.Fatalf("env pg_dump_bin = %q, want override", cfg2.Cron.PgDumpBin)
	}

	// 空值 → 启动校验失败（fail-fast；先清掉本测试先前注入的环境变量覆盖）。
	t.Setenv("DOUGONG_PG_DUMP_BIN", "")
	if err := os.WriteFile(cfgPath, []byte(`{"cron":{"pg_dump_bin":""}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(cfgPath); err == nil {
		t.Fatalf("empty pg_dump_bin must fail validation")
	}
}
