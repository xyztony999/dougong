package envpack

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// ---- C5 UpgradeCheck（D-24：只读本机索引、--cacheonly、三态、缓存过期标记）----

// exitErr 带退出码的命令错误替身（ExitCode 供 exitCodeOf 识别）。
type testExitErr struct{ code int }

func (e *testExitErr) Error() string { return "exit status" }
func (e *testExitErr) ExitCode() int { return e.code }

// TestUpgradeCheckRpmCacheOnlyArgv（W-04）：rpm 系检测命令必须带 --cacheonly
// （长格式，dnf/yum 通用），且退出码 0/100 映射为无更新/有更新。
func TestUpgradeCheckRpmCacheOnlyArgv(t *testing.T) {
	var sawName string
	var sawArgs []string
	g := NewGatewayWithRunners(func(name string) (string, error) { return "/usr/bin/" + name, nil },
		func(_ context.Context, _ map[string]string, name string, args []string) (string, error) {
			sawName, sawArgs = name, append([]string(nil), args...)
			return "", nil // 退出码 0 = 无更新
		})
	v, err := g.UpgradeCheck(context.Background(), "dnf", "nginx", "1.24.0-1.el9")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if sawName != "dnf" {
		t.Fatalf("bin = %q", sawName)
	}
	if strings.Join(sawArgs, " ") != "check-update nginx --cacheonly" {
		t.Fatalf("argv = %v, want check-update nginx --cacheonly（W-04）", sawArgs)
	}
	if v.Available == nil || *v.Available {
		t.Fatalf("退出码 0 应为无更新, got %v", v.Available)
	}

	// 退出码 100 = 有更新，latest 取输出版本（去 epoch）。
	g = NewGatewayWithRunners(func(name string) (string, error) { return "/usr/bin/" + name, nil },
		func(_ context.Context, _ map[string]string, name string, args []string) (string, error) {
			return "nginx.x86_64    1:1.26.0-1.el9    appstream", &testExitErr{code: 100}
		})
	v, err = g.UpgradeCheck(context.Background(), "yum", "nginx", "1.24.0-1.el9")
	if err != nil {
		t.Fatalf("check(100): %v", err)
	}
	if v.Available == nil || !*v.Available {
		t.Fatalf("退出码 100 应为有更新, got %v", v.Available)
	}
	if v.Latest != "1.26.0-1.el9" {
		t.Fatalf("latest = %q, want 1.26.0-1.el9（去 epoch）", v.Latest)
	}
}

// TestUpgradeCheckRpmCacheStale（W-04）：--cacheonly 下元数据过期 → 结论 null
// + CacheStale 标记 + note 提示缓存可能过期，不自动刷新。
func TestUpgradeCheckRpmCacheStale(t *testing.T) {
	g := NewGatewayWithRunners(func(name string) (string, error) { return "/usr/bin/" + name, nil },
		func(_ context.Context, _ map[string]string, name string, args []string) (string, error) {
			return "Error: The following repositories have expired metadata", &testExitErr{code: 1}
		})
	v, err := g.UpgradeCheck(context.Background(), "dnf", "nginx", "1.24.0-1.el9")
	if err != nil {
		t.Fatalf("缓存过期不应作为错误返回: %v", err)
	}
	if v.Available != nil {
		t.Fatalf("缓存过期结论应为 null, got %v", *v.Available)
	}
	if !v.CacheStale {
		t.Fatal("CacheStale 应为 true")
	}
	if v.Note == "" || !strings.Contains(v.Note, "缓存可能过期") {
		t.Fatalf("note = %q, want 提示缓存可能过期", v.Note)
	}
}

// TestUpgradeCheckAptPolicyParse：apt 系解析 Installed/Candidate，candidate 与
// installed 相同 → false；candidate 缺失 → nil + note。
func TestUpgradeCheckAptPolicyParse(t *testing.T) {
	g := NewGatewayWithRunners(func(name string) (string, error) { return "/usr/bin/" + name, nil },
		func(_ context.Context, _ map[string]string, name string, args []string) (string, error) {
			if name == "apt-cache" && args[0] == "policy" {
				return "nginx:\n  Installed: 1.24.0\n  Candidate: 1.24.0\n", nil
			}
			return "", errors.New("unexpected: " + name)
		})
	v, err := g.UpgradeCheck(context.Background(), "apt", "nginx", "1.24.0")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if v.Available == nil || *v.Available {
		t.Fatalf("同版本应为 false, got %v", v.Available)
	}

	g = NewGatewayWithRunners(func(name string) (string, error) { return "/usr/bin/" + name, nil },
		func(_ context.Context, _ map[string]string, name string, args []string) (string, error) {
			return "nginx:\n  Installed: 1.24.0\n  Candidate: (none)\n", nil
		})
	v, err = g.UpgradeCheck(context.Background(), "apt", "nginx", "1.24.0")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if v.Available != nil || v.Note == "" {
		t.Fatalf("candidate 缺失应为 nil+note, got %v/%q", v.Available, v.Note)
	}
}

// ---- CompareVersions（v1.8 W-10 relation 计算）----

// TestCompareVersionsAptDpkg：apt 系经 dpkg --compare-versions 三关系判定。
func TestCompareVersionsAptDpkg(t *testing.T) {
	var sawArgs []string
	g := NewGatewayWithRunners(func(name string) (string, error) { return "/usr/bin/" + name, nil },
		func(_ context.Context, _ map[string]string, name string, args []string) (string, error) {
			sawArgs = append([]string(nil), args...)
			// 简化实现：按字典序模拟（1.22 < 1.24 < 1.26）
			v1, op, v2 := args[1], args[2], args[3]
			cmp := strings.Compare(v1, v2)
			hit := (op == "eq" && cmp == 0) || (op == "lt" && cmp < 0) || (op == "gt" && cmp > 0)
			if hit {
				return "", nil
			}
			return "", &testExitErr{code: 1}
		})
	for _, tc := range []struct {
		v1, v2 string
		want   int
	}{{"1.22.0", "1.24.0", -1}, {"1.24.0", "1.24.0", 0}, {"1.26.0", "1.24.0", 1}} {
		got, err := g.CompareVersions(context.Background(), "apt", tc.v1, tc.v2)
		if err != nil {
			t.Fatalf("compare(%s,%s): %v", tc.v1, tc.v2, err)
		}
		if got != tc.want {
			t.Fatalf("compare(%s,%s) = %d, want %d", tc.v1, tc.v2, got, tc.want)
		}
	}
	_ = sawArgs
}

// TestCompareVersionsRpmLuaShape：rpm 系优先 rpm Lua vercmp（输出 -1/0/1），
// 版本白名单外操作数拒绝（不进命令参数）。
func TestCompareVersionsRpmLuaShape(t *testing.T) {
	var sawArgs []string
	g := NewGatewayWithRunners(func(name string) (string, error) { return "/usr/bin/" + name, nil },
		func(_ context.Context, _ map[string]string, name string, args []string) (string, error) {
			sawArgs = append([]string(nil), args...)
			if name == "rpm" && len(args) == 2 && args[0] == "--eval" {
				// 脚本形如 %{lua:print(rpm.vercmp('a','b'))}——按字典序模拟
				seg := args[1]
				i := strings.Index(seg, "vercmp('")
				rest := seg[i+len("vercmp('"):]
				j := strings.Index(rest, "','")
				v1 := rest[:j]
				v2 := rest[j+3 : strings.Index(rest[j+3:], "')")+j+3]
				switch strings.Compare(v1, v2) {
				case -1:
					return "-1", nil
				case 0:
					return "0", nil
				default:
					return "1", nil
				}
			}
			return "", errors.New("unexpected: " + name)
		})
	got, err := g.CompareVersions(context.Background(), "dnf", "1.26.0", "1.24.0")
	if err != nil {
		t.Fatalf("compare: %v", err)
	}
	if got != 1 {
		t.Fatalf("compare = %d, want 1", got)
	}
	if len(sawArgs) == 0 || sawArgs[0] != "--eval" {
		t.Fatalf("argv = %v, want rpm --eval（Lua rpm.vercmp）", sawArgs)
	}
	// 完全相等短路（不发起命令）。
	sawArgs = nil
	if _, err := g.CompareVersions(context.Background(), "dnf", "1.24.0", "1.24.0"); err != nil {
		t.Fatalf("equal: %v", err)
	}
	if len(sawArgs) != 0 {
		t.Fatal("完全相等应短路不发命令")
	}
	// 白名单外操作数拒绝。
	if _, err := g.CompareVersions(context.Background(), "dnf", "1.0;rm", "2.0"); err == nil {
		t.Fatal("非法版本操作数应拒绝")
	}
}

// TestListVersionsRpmCacheOnly（W-04）：rpm 系版本列表命令同样带 --cacheonly。
func TestListVersionsRpmCacheOnly(t *testing.T) {
	var sawArgs []string
	g := NewGatewayWithRunners(func(name string) (string, error) { return "/usr/bin/" + name, nil },
		func(_ context.Context, _ map[string]string, name string, args []string) (string, error) {
			sawArgs = append([]string(nil), args...)
			return "nginx.x86_64  1.24.0-1.el9  appstream", nil
		})
	if _, err := g.ListVersions(context.Background(), "yum", "nginx"); err != nil {
		t.Fatalf("list: %v", err)
	}
	if !strings.HasSuffix(strings.Join(sawArgs, " "), "--cacheonly") {
		t.Fatalf("argv = %v, want 末位 --cacheonly", sawArgs)
	}
}
