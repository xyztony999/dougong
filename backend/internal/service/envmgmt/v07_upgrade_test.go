package envmgmt

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/envpack"
	"github.com/dougong/dougong/backend/internal/store"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
)

// ---- C5 新版本检测（upgrade-check / versions 扩展 / relation）----

// newUpgServiceWithRun 以自定义 run 承载 UpgradeCheck/CompareVersions 命令形态
// 断言（apt 通道可用；dpkg-query 报 nginx 已装 1.24.0）。
func newUpgServiceWithRun(t *testing.T, run func(ctx context.Context, name string, args []string) (string, error)) *Service {
	t.Helper()
	pack := envpack.NewGatewayWithRunners(
		func(name string) (string, error) {
			if strings.HasPrefix(name, "apt") || name == "dpkg" {
				return "/usr/bin/" + name, nil
			}
			return "", errors.New("not found: " + name)
		},
		func(ctx context.Context, env map[string]string, name string, args []string) (string, error) {
			return run(ctx, name, args)
		},
	)
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(context.Background(), db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return New(pack, newFakeSysd(), storeenv.New(db), Options{Clock: testClockV07()})
}

// TestUpgradeCheckAptShapes（C5）：apt 系只读 apt-cache policy 判定、有更新时
// latest/upgradeAvailable/checkedAt 就位。
func TestUpgradeCheckAptShapes(t *testing.T) {
	policy := "nginx:\n  Installed: 1.24.0\n  Candidate: 1.26.0\n  Version table:\n"
	runs := 0
	s := newUpgServiceWithRun(t, func(_ context.Context, name string, args []string) (string, error) {
		runs++
		switch {
		case name == "apt-cache" && len(args) >= 1 && args[0] == "policy":
			return policy, nil
		case name == "dpkg" && args[0] == "--compare-versions":
			// 1.24.0 < 1.26.0
			if args[2] == "lt" {
				return "", nil
			}
			return "", execExit(1)
		case name == "dpkg-query":
			return "install ok installed 1.24.0", nil
		}
		return "", errors.New("unexpected: " + name)
	})
	data, err := s.UpgradeCheck(context.Background())
	if err != nil {
		t.Fatalf("upgrade-check: %v", err)
	}
	var item *UpgradeCheckItem
	for i := range data.Items {
		if data.Items[i].EnvType == storeenv.EnvNginx {
			item = &data.Items[i]
		}
	}
	if item == nil {
		t.Fatal("items 应覆盖 nginx 条目")
	}
	if item.UpgradeAvailable == nil || !*item.UpgradeAvailable {
		t.Fatalf("upgradeAvailable = %v, want true", item.UpgradeAvailable)
	}
	if item.Latest == nil || *item.Latest != "1.26.0" {
		t.Fatalf("latest = %v, want 1.26.0", item.Latest)
	}
	if item.Current == nil || *item.Current != "1.24.0" {
		t.Fatalf("current = %v", item.Current)
	}
	if item.Note != nil {
		t.Fatalf("有结论时 note 应为 null, got %q", *item.Note)
	}
	if item.CheckedAt == nil {
		t.Fatal("checkedAt 应有值")
	}
	if runs == 0 {
		t.Fatal("应执行检测命令")
	}
}

// TestUpgradeCheckUpToDateAndUninstalled：candidate==installed → false；未装
// 环境不执行检测命令（upgradeAvailable=null note=未安装）。
func TestUpgradeCheckUpToDateAndUninstalled(t *testing.T) {
	policy := "nginx:\n  Installed: 1.24.0\n  Candidate: 1.24.0\n"
	detectRuns := 0
	s := newUpgServiceWithRun(t, func(_ context.Context, name string, args []string) (string, error) {
		switch {
		case name == "apt-cache" && args[0] == "policy":
			return policy, nil
		case name == "dpkg-query":
			if len(args) >= 3 && args[2] == "nginx" {
				return "install ok installed 1.24.0", nil
			}
			return "unknown ok not-installed", nil
		}
		detectRuns++
		return "", errors.New("unexpected: " + name)
	})
	data, err := s.UpgradeCheck(context.Background())
	if err != nil {
		t.Fatalf("upgrade-check: %v", err)
	}
	for i := range data.Items {
		it := data.Items[i]
		switch it.EnvType {
		case storeenv.EnvNginx:
			if it.UpgradeAvailable == nil || *it.UpgradeAvailable {
				t.Fatalf("同版本 upgradeAvailable = %v, want false", it.UpgradeAvailable)
			}
		case storeenv.EnvApache:
			if it.Installed == nil || *it.Installed {
				t.Fatalf("未装环境 installed = %v, want false", it.Installed)
			}
			if it.UpgradeAvailable != nil {
				t.Fatalf("未装环境 upgradeAvailable = %v, want null", it.UpgradeAvailable)
			}
			if it.Note == nil || *it.Note != "未安装" {
				t.Fatalf("未装环境 note = %v, want 未安装", it.Note)
			}
		}
	}
	if detectRuns != 0 {
		t.Fatalf("未装环境不应执行检测命令（误执行 %d 次）", detectRuns)
	}
}

// TestUpgradeCheckCacheTTLAndInvalidate（D-24 ③）：结论缓存 600 秒（同环境第
// 二次请求不重复执行命令）；任务终态失效钩子后重新执行。
func TestUpgradeCheckCacheTTLAndInvalidate(t *testing.T) {
	policyRuns := 0
	s := newUpgServiceWithRun(t, func(_ context.Context, name string, args []string) (string, error) {
		if name == "apt-cache" && args[0] == "policy" {
			policyRuns++
			return "nginx:\n  Installed: 1.24.0\n  Candidate: 1.26.0\n", nil
		}
		if name == "dpkg" && args[0] == "--compare-versions" {
			if args[2] == "lt" {
				return "", nil // 1.24.0 < 1.26.0
			}
			return "", execExit(1) // eq / gt 不成立
		}
		if name == "dpkg-query" {
			return "install ok installed 1.24.0", nil
		}
		return "", errors.New("unexpected: " + name)
	})
	if _, err := s.UpgradeCheck(context.Background()); err != nil {
		t.Fatalf("first: %v", err)
	}
	first := policyRuns
	if first == 0 {
		t.Fatal("首次应执行检测命令")
	}
	if _, err := s.UpgradeCheck(context.Background()); err != nil {
		t.Fatalf("second: %v", err)
	}
	if policyRuns != first {
		t.Fatalf("缓存期内重复执行（%d → %d）", first, policyRuns)
	}
	s.invalidateUpgradeCache(storeenv.EnvNginx)
	if _, err := s.UpgradeCheck(context.Background()); err != nil {
		t.Fatalf("after invalidate: %v", err)
	}
	if policyRuns <= first {
		t.Fatalf("失效后应重新执行（%d → %d）", first, policyRuns)
	}
}

// TestVersionsRelation（v1.8 W-10）：versions[] 每项 relation 由服务端按版本
// 比较给出（newer/same/older）。
func TestVersionsRelation(t *testing.T) {
	s := newUpgServiceWithRun(t, func(_ context.Context, name string, args []string) (string, error) {
		switch {
		case name == "dpkg-query" && len(args) == 3:
			// nginx 已装 1.24.0；apache2 未装
			if args[2] == "nginx" {
				return "install ok installed 1.24.0", nil
			}
			return "unknown ok not-installed", nil
		case name == "apt-cache" && args[0] == "madison":
			return "nginx | 1.26.0 | repo\nnginx | 1.24.0 | repo\nnginx | 1.22.0 | repo\n", nil
		case name == "apt-cache" && args[0] == "policy":
			return "nginx:\n  Installed: 1.24.0\n  Candidate: 1.26.0\n", nil
		case name == "dpkg" && args[0] == "--compare-versions":
			// 被比较对象 = args[1]（版本列表项），op = args[2]，基准 = args[3]（当前版本）
			cmpV, op := args[1], args[2]
			switch {
			case cmpV == "1.26.0" && op == "gt":
				return "", nil
			case cmpV == "1.22.0" && op == "lt":
				return "", nil
			case cmpV == "1.24.0" && op == "lt":
				return "", nil // 检测 verdict：已装 1.24.0 < 候选 1.26.0
			}
			return "", execExit(1)
		}
		return "", errors.New("unexpected: " + name + " " + strings.Join(args, " "))
	})
	data, err := s.ListVersions(context.Background(), storeenv.EnvNginx)
	if err != nil {
		t.Fatalf("versions: %v", err)
	}
	rels := map[string]*string{}
	for _, it := range data.Versions {
		rels[it.Version] = it.Relation
	}
	if r := rels["1.24.0"]; r == nil || *r != "same" {
		t.Fatalf("1.24.0 relation = %v, want same", r)
	}
	if r := rels["1.26.0"]; r == nil || *r != "newer" {
		t.Fatalf("1.26.0 relation = %v, want newer", r)
	}
	if r := rels["1.22.0"]; r == nil || *r != "older" {
		t.Fatalf("1.22.0 relation = %v, want older", r)
	}
	if data.UpgradeAvailable == nil || !*data.UpgradeAvailable {
		t.Fatalf("versions.upgradeAvailable = %v, want true", data.UpgradeAvailable)
	}
	if data.Latest == nil || *data.Latest != "1.26.0" {
		t.Fatalf("versions.latest = %v, want 1.26.0", data.Latest)
	}
	// 未装环境：relation 全为 null。
	empty, err := s.ListVersions(context.Background(), storeenv.EnvApache)
	if err != nil {
		t.Fatalf("versions apache: %v", err)
	}
	for _, it := range empty.Versions {
		if it.Relation != nil {
			t.Fatalf("未装环境 relation 应为 null, got %q（%s）", *it.Relation, it.Version)
		}
	}
}

// TestVersionsRelationPinnedCurrentSame：当前版本不在列表时置顶补入且
// relation="same"（W-10 硬要求）。
func TestVersionsRelationPinnedCurrentSame(t *testing.T) {
	s := newUpgServiceWithRun(t, func(_ context.Context, name string, args []string) (string, error) {
		switch {
		case name == "dpkg-query":
			return "install ok installed 1.25.0-custom", nil
		case name == "apt-cache" && args[0] == "madison":
			return "nginx | 1.26.0 | repo\n", nil
		case name == "apt-cache" && args[0] == "policy":
			return "nginx:\n  Installed: 1.25.0-custom\n  Candidate: 1.26.0\n", nil
		case name == "dpkg" && args[0] == "--compare-versions":
			return "", execExit(1) // 关系判定失败 → 非 pinned 项 relation=null
		}
		return "", errors.New("unexpected: " + name)
	})
	data, err := s.ListVersions(context.Background(), storeenv.EnvNginx)
	if err != nil {
		t.Fatalf("versions: %v", err)
	}
	if len(data.Versions) != 2 {
		t.Fatalf("versions 数 = %d, want 2（置顶补入 1 项）", len(data.Versions))
	}
	pinned := data.Versions[0]
	if !pinned.Current || pinned.Version != "1.25.0-custom" {
		t.Fatalf("置顶项 = %+v", pinned)
	}
	if pinned.Relation == nil || *pinned.Relation != "same" {
		t.Fatalf("置顶补入项 relation = %v, want same", pinned.Relation)
	}
}

// execExit 构造带退出码的命令替身错误（ExitCode/Exit 实现供 errors.As 判别）。
func execExit(code int) error {
	return &exitErr{code: code}
}

type exitErr struct{ code int }

func (e *exitErr) Error() string { return "exit status" }
func (e *exitErr) ExitCode() int { return e.code }
func (e *exitErr) Exit() bool    { return true }
