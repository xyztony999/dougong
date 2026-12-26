package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	migsvc "github.com/dougong/dougong/backend/internal/service/migration"
)

func newMigrateCLIEnv(t *testing.T) (cliEnv, *bytes.Buffer, string) {
	t.Helper()
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "dougong.json")
	buf := &bytes.Buffer{}
	env := cliEnv{
		configPath: cfgPath,
		getenv:     func(string) string { return "" },
		stdout:     buf,
		operator:   "tester",
	}
	return env, buf, cfgPath
}

// TestMigrateCLIUsageAndPrecheck 覆盖用法级校验（退出码 2 且不执行任何动作：
// 不打开数据目录、不创建任务）。
func TestMigrateCLIUsageAndPrecheck(t *testing.T) {
	env, buf, cfgPath := newMigrateCLIEnv(t)
	cases := []struct {
		args []string
		want int
	}{
		{[]string{}, cliExitUsage},
		{[]string{"bogus"}, cliExitUsage},
		{[]string{"standard-switch"}, cliExitUsage},
		{[]string{"standard-switch", "bogus"}, cliExitUsage},
		{[]string{"standard-switch", "preview"}, cliExitUsage},
		{[]string{"standard-switch", "apply", "-service", "nginx"}, cliExitUsage},
		{[]string{"standard-switch", "rollback", "-service", "nginx"}, cliExitUsage},
		{[]string{"apply", "-items", "x"}, cliExitUsage},
		{[]string{"apply", "-yes"}, cliExitUsage},
		{[]string{"rollback", "-task", "1"}, cliExitUsage},
		{[]string{"rollback", "-yes"}, cliExitUsage},
		{[]string{"cleanup", "-items", "cleanup:service:bt"}, cliExitUsage},
		{[]string{"cleanup", "-confirm", "清理宝塔残留"}, cliExitUsage},
		{[]string{"cleanup-restore", "-task", "1"}, cliExitUsage},
		{[]string{"cleanup-restore", "-yes"}, cliExitUsage},
	}
	for _, tc := range cases {
		buf.Reset()
		if got := runMigrateBT(context.Background(), env, tc.args); got != tc.want {
			t.Fatalf("args=%v exit=%d want %d (out=%s)", tc.args, got, tc.want, buf.String())
		}
		if out := buf.String(); !strings.Contains(out, "MIG_001") && !strings.Contains(out, "用法") {
			t.Fatalf("args=%v output=%q", tc.args, out)
		}
	}
	// 用法级拒绝不得打开/创建数据库文件。
	if _, err := os.Stat(filepath.Join(filepath.Dir(cfgPath), "dougong.db")); !os.IsNotExist(err) {
		t.Fatalf("precheck must not touch db: %v", err)
	}
	// 未知 flag → 2。
	env2, buf2, _ := newMigrateCLIEnv(t)
	if got := runMigrateBT(context.Background(), env2, []string{"scan", "-bogus"}); got != cliExitUsage {
		t.Fatalf("unknown flag exit = %d out=%s", got, buf2.String())
	}
}

// TestMigrateCLIReadCommands 覆盖 scan/preview/status/cleanup 预览在空源下的输出、
// JSON 形状与退出码（Windows 开发机 /www/server 不存在 → sourceState=absent；
// 非 Linux/无 systemd 时读命令如实 MIG_023 退出 1）。
func TestMigrateCLIReadCommands(t *testing.T) {
	ctx := context.Background()
	env, buf, _ := newMigrateCLIEnv(t)

	// status 台账读取不依赖平台：空台账返回 0；不存在 MIG_005 → 1；非法 task → 2。
	buf.Reset()
	if got := runMigrateBT(ctx, env, []string{"status", "-json"}); got != cliExitOK {
		t.Fatalf("status list exit=%d out=%s", got, buf.String())
	}
	var list migsvc.TaskListData
	if err := json.Unmarshal(buf.Bytes(), &list); err != nil || list.Total != 0 || list.Items == nil || list.Page != 1 || list.PageSize != 20 {
		t.Fatalf("status json = %s err=%v", buf.String(), err)
	}
	buf.Reset()
	if got := runMigrateBT(ctx, env, []string{"status", "-task", "1"}); got != cliExitFail || !strings.Contains(buf.String(), "MIG_005") {
		t.Fatalf("status missing exit=%d out=%s", got, buf.String())
	}
	buf.Reset()
	if got := runMigrateBT(ctx, env, []string{"status", "-task", "0"}); got != cliExitUsage || !strings.Contains(buf.String(), "MIG_001") {
		t.Fatalf("status invalid task exit=%d out=%s", got, buf.String())
	}

	if !migsvc.DefaultPlatform().Supported() {
		// 非 Linux / 无 systemd：scan/preview/cleanup/switch 等平台前置如实 MIG_023 退出 1。
		for _, args := range [][]string{
			{"scan", "-json"}, {"preview", "-json"}, {"cleanup", "-json"},
			{"apply", "-items", "all", "-yes"}, {"rollback", "-task", "1", "-yes"},
			{"cleanup", "-items", "cleanup:service:bt", "-confirm", migsvc.CleanupConfirmPhrase},
			{"cleanup-restore", "-task", "1", "-yes"},
			{"standard-switch", "list", "-json"},
		} {
			buf.Reset()
			if got := runMigrateBT(ctx, env, args); got != cliExitFail || !strings.Contains(buf.String(), "MIG_023") {
				t.Fatalf("args=%v exit=%d out=%s (want MIG_023 exit 1)", args, got, buf.String())
			}
		}
		return
	}
	if _, err := os.Stat("/www/server"); err == nil {
		t.Skip("本机存在 /www/server，跳过 absent 源 CLI 断言（Linux 实机）")
	}

	// scan -json：sourceState=absent、summary 全 0。
	buf.Reset()
	if got := runMigrateBT(ctx, env, []string{"scan", "-json"}); got != cliExitOK {
		t.Fatalf("scan -json exit = %d out=%s", got, buf.String())
	}
	var scan migsvc.ScanSummaryData
	if err := json.Unmarshal(buf.Bytes(), &scan); err != nil || scan.SourceState != migsvc.SourceStateAbsent || scan.Summary.Total != 0 {
		t.Fatalf("scan json = %s err=%v", buf.String(), err)
	}
	buf.Reset()
	if got := runMigrateBT(ctx, env, []string{"scan"}); got != cliExitOK || !strings.Contains(buf.String(), "宝塔存在形态: absent") {
		t.Fatalf("scan text exit=%d out=%s", got, buf.String())
	}

	// preview -json / -dry-run / 筛选参数非法。
	buf.Reset()
	if got := runMigrateBT(ctx, env, []string{"preview", "-dry-run", "-json"}); got != cliExitOK {
		t.Fatalf("preview exit=%d out=%s", got, buf.String())
	}
	var pv migsvc.PreviewListData
	if err := json.Unmarshal(buf.Bytes(), &pv); err != nil || pv.SourceState != migsvc.SourceStateAbsent || pv.Items == nil || len(pv.Items) != 0 {
		t.Fatalf("preview json = %s err=%v", buf.String(), err)
	}
	buf.Reset()
	if got := runMigrateBT(ctx, env, []string{"preview", "-category", "bogus"}); got != cliExitUsage || !strings.Contains(buf.String(), "MIG_001") {
		t.Fatalf("preview invalid category exit=%d out=%s", got, buf.String())
	}

	// cleanup 预览：默认保留/确认短语/依赖不阻断；执行确认短语不符 → 2（MIG_017）。
	buf.Reset()
	if got := runMigrateBT(ctx, env, []string{"cleanup", "-json"}); got != cliExitOK {
		t.Fatalf("cleanup preview exit=%d out=%s", got, buf.String())
	}
	var cp migsvc.CleanupPreviewData
	if err := json.Unmarshal(buf.Bytes(), &cp); err != nil || !cp.DefaultKeep || cp.ConfirmPhrase != migsvc.CleanupConfirmPhrase ||
		cp.DependencyCheck.Blocked || cp.Items == nil {
		t.Fatalf("cleanup preview json = %s err=%v", buf.String(), err)
	}
	buf.Reset()
	if got := runMigrateBT(ctx, env, []string{"cleanup", "-items", "cleanup:service:bt", "-confirm", "wrong"}); got != cliExitUsage || !strings.Contains(buf.String(), "MIG_017") {
		t.Fatalf("cleanup confirm mismatch exit=%d out=%s", got, buf.String())
	}
	buf.Reset()
	if got := runMigrateBT(ctx, env, []string{"cleanup", "-items", "all", "-confirm", migsvc.CleanupConfirmPhrase}); got != cliExitFail {
		t.Fatalf("cleanup all no items exit=%d out=%s", got, buf.String())
	}

	// 写命令业务拒绝：apply 空源 item 不存在 MIG_003 → 1；apply all 无可迁项 → 1。
	buf.Reset()
	if got := runMigrateBT(ctx, env, []string{"apply", "-items", "site_cert:site:/x#0", "-yes"}); got != cliExitFail || !strings.Contains(buf.String(), "MIG_003") {
		t.Fatalf("apply invalid selection exit=%d out=%s", got, buf.String())
	}
	buf.Reset()
	if got := runMigrateBT(ctx, env, []string{"apply", "-items", "all", "-yes"}); got != cliExitFail {
		t.Fatalf("apply all absent exit=%d out=%s", got, buf.String())
	}
	buf.Reset()
	if got := runMigrateBT(ctx, env, []string{"rollback", "-task", "1", "-yes"}); got != cliExitFail || !strings.Contains(buf.String(), "MIG_005") {
		t.Fatalf("rollback missing exit=%d out=%s", got, buf.String())
	}
	buf.Reset()
	if got := runMigrateBT(ctx, env, []string{"cleanup-restore", "-task", "1", "-yes"}); got != cliExitFail || !strings.Contains(buf.String(), "MIG_005") {
		t.Fatalf("cleanup-restore missing exit=%d out=%s", got, buf.String())
	}

	// standard-switch：提供方 OHS 已装配，空源下候选列表为空（退出 0），
	// 其余操作按业务拒绝退出 1（不虚构成功）。
	buf.Reset()
	if got := runMigrateBT(ctx, env, []string{"standard-switch", "list", "-json"}); got != cliExitOK {
		t.Fatalf("standard-switch list exit=%d out=%s", got, buf.String())
	}
	var sw migsvc.SwitchListData
	if err := json.Unmarshal(buf.Bytes(), &sw); err != nil || sw.Items == nil || len(sw.Items) != 0 {
		t.Fatalf("standard-switch list json = %s err=%v", buf.String(), err)
	}
	for _, args := range [][]string{
		{"standard-switch", "preview", "-service", "nginx"},
		{"standard-switch", "apply", "-service", "nginx", "-yes"},
		{"standard-switch", "rollback", "-service", "nginx", "-yes"},
	} {
		buf.Reset()
		if got := runMigrateBT(ctx, env, args); got != cliExitFail {
			t.Fatalf("args=%v exit=%d out=%s", args, got, buf.String())
		}
		if !strings.Contains(buf.String(), "执行失败") && !strings.Contains(buf.String(), "MIG_") {
			t.Fatalf("args=%v output=%q", args, buf.String())
		}
	}
}

func TestMigrateBTWhitelistedInMainAndCLI(t *testing.T) {
	// main.go 子命令白名单 + cli.go 分发双注册（沿既有 I-07 教训）：
	// runCLI 收到 migrate-bt 时进入 migration 分发（无参数 → 用法退出 2）。
	env, buf, _ := newMigrateCLIEnv(t)
	code := runCLI([]string{"migrate-bt"}, env)
	if code != cliExitUsage {
		t.Fatalf("runCLI migrate-bt exit = %d out=%s", code, buf.String())
	}
	if !strings.Contains(buf.String(), "migrate-bt") || !strings.Contains(buf.String(), "scan") {
		t.Fatalf("migrate-bt usage output = %q", buf.String())
	}
}
