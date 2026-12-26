package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	panelsvc "github.com/dougong/dougong/backend/internal/service/panel"
	"github.com/dougong/dougong/backend/internal/store"
)

// cli_update_test.go 覆盖 v3.8 新增两条非 HTTP CLI 入口（api-panel-core.md D-P34）：
// `dougong migrations-list`（可执行性预检的只读清单）与 `dougong update-guard`
// （安装守护，健康收尾路径；自动回滚路径见 service 层 RunUpdateGuard 测试）。

func TestCLIMigrationsList(t *testing.T) {
	e := newCLITestEnv(t)
	if code := runCLIArgs(t, e, "migrations-list"); code != cliExitOK {
		t.Fatalf("exit code = %d, want 0 (out=%s)", code, e.out.String())
	}
	out := e.out.String()
	for _, want := range []string{
		"036_cron_backup_restore_run.sql\tadditive",
		"037_monitoring_metric_history.sql\tadditive",
		"038_monitoring_notify.sql\tadditive",
		"039_panel_core_online_update.sql\tadd_column",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("migrations-list missing %q", want)
		}
	}
	// 每行 "{id}\t{kind}"，行数与内嵌迁移清单一致。
	migs, err := store.Migrations()
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != len(migs) {
		t.Fatalf("lines = %d, want %d", len(lines), len(migs))
	}
	for _, line := range lines {
		fields := strings.Split(line, "\t")
		if len(fields) != 2 || fields[0] == "" || fields[1] == "" {
			t.Fatalf("malformed line %q", line)
		}
		if !store.MigrationAdditive(fields[1]) && fields[1] != store.MigrationOther {
			t.Fatalf("unknown kind %q in line %q", fields[1], line)
		}
	}
	// 多余参数不校验（沿 CLI 表约定）：仍退出码 0。
	e2 := newCLITestEnv(t)
	if code := runCLIArgs(t, e2, "migrations-list", "extra"); code != cliExitOK {
		t.Fatalf("extra args exit = %d, want 0", code)
	}
}

func TestCLIUpdateGuardHealthyFinalize(t *testing.T) {
	e := newCLITestEnv(t)
	// 先建库（审计通道需要 schema；Migrate 幂等）。
	db := e.open(t)
	_ = db
	dataDir := filepath.Dir(e.dbPath)
	// 用与守护相同的文件布局准备夹具：安装标记 + 暂存 + 健康标记（模拟新进程已健康）。
	updDir := filepath.Join(dataDir, "update")
	for _, d := range []string{filepath.Join(updDir, "staging"), filepath.Join(updDir, "previous")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(updDir, "install.marker"), []byte(`{"toVersion":"0.9.0","fromVersion":"0.8.0","at":"2026-12-21T10:00:00Z"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(updDir, "health.marker"), []byte(`{"version":"0.9.0","at":"2026-12-21T10:00:01Z"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(updDir, "staging", "dougong"), []byte("staged"), 0o755); err != nil {
		t.Fatal(err)
	}

	start := time.Now()
	code := runCLIArgs(t, e, "update-guard")
	if code != cliExitOK {
		t.Fatalf("update-guard exit = %d, want 0 (out=%s)", code, e.out.String())
	}
	// 宽限期 5s（UPDATE_GUARD_RESPONSE_GRACE）后执行 systemctl restart dougong.service。
	if time.Since(start) < panelsvc.UpdateGuardResponseGrace-200*time.Millisecond {
		t.Fatalf("guard restarted too early: %s (grace %s)", time.Since(start), panelsvc.UpdateGuardResponseGrace)
	}
	if len(e.fake.calls) != 1 || strings.Join(e.fake.calls[0], " ") != "restart dougong.service" {
		t.Fatalf("systemctl calls = %v, want [restart dougong.service]", e.fake.calls)
	}
	// 健康收尾：标记与暂存清理、result.json outcome=success。
	for _, gone := range []string{"install.marker", "health.marker", "staging"} {
		if _, err := os.Stat(filepath.Join(updDir, gone)); err == nil {
			t.Fatalf("%s must be removed after healthy finalize", gone)
		}
	}
	raw, err := os.ReadFile(filepath.Join(updDir, "result.json"))
	if err != nil {
		t.Fatalf("result.json: %v", err)
	}
	if !strings.Contains(string(raw), `"outcome":"success"`) || !strings.Contains(string(raw), `"fromVersion":"0.8.0"`) || !strings.Contains(string(raw), `"toVersion":"0.9.0"`) {
		t.Fatalf("result.json = %s", raw)
	}
	wantOut(t, e.out, "update-guard: done")
	// 额外参数 → 参数错误退出码 2（不进入宽限期）。
	e2 := newCLITestEnv(t)
	if code := runCLIArgs(t, e2, "update-guard", "extra"); code != cliExitUsage {
		t.Fatalf("extra args exit = %d, want 2", code)
	}
	// 安装标记缺失 → 退出码 2（不等待宽限期）。
	e3 := newCLITestEnv(t)
	start3 := time.Now()
	if code := runCLIArgs(t, e3, "update-guard"); code != cliExitUsage {
		t.Fatalf("missing marker exit = %d, want 2 (out=%s)", code, e3.out.String())
	}
	if time.Since(start3) > 2*time.Second {
		t.Fatalf("missing marker must fail fast without grace wait: %s", time.Since(start3))
	}
}

// 两处独立入口（main.go 白名单与 cli.go runCLI switch）都必须登记 v3.8 新子命令
// （Gate 1 订正 I-07 的回归守护）。
func TestUpdateCLISubcommandsRegisteredInBothEntries(t *testing.T) {
	mainSrc, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatalf("read main.go: %v", err)
	}
	cliSrc, err := os.ReadFile("cli.go")
	if err != nil {
		t.Fatalf("read cli.go: %v", err)
	}
	for _, sub := range []string{"migrations-list", "update-guard"} {
		if !strings.Contains(string(mainSrc), `"`+sub+`"`) {
			t.Fatalf("main.go subcommand whitelist missing %q", sub)
		}
		if !strings.Contains(string(cliSrc), `case "`+sub+`":`) {
			t.Fatalf("cli.go runCLI switch missing case %q", sub)
		}
	}
}
