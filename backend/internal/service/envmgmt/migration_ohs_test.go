package envmgmt

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/envpack"
	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	"github.com/dougong/dougong/backend/internal/store"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
)

// TestExternalEnvRegistrySourceDimension 覆盖 B.2-1：外部环境登记幂等/持久化/
// 撤销 + EnvList 来源维度呈现（external_bt 即便系统包数据库未装也按已装呈现，
// 并接入外部 ServiceUnit 的服务运行态）与 B.2-2 标准版包通道复用。
func TestExternalEnvRegistrySourceDimension(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	var mu sync.Mutex
	var commands []string
	installed := map[string]bool{}
	run := func(_ context.Context, _ map[string]string, name string, args []string) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		commands = append(commands, name+" "+strings.Join(args, " "))
		switch name {
		case "dpkg-query":
			pkg := args[len(args)-1]
			if installed[pkg] {
				return "install ok installed 1.24.0-1", nil
			}
			return "dpkg-query: no packages found matching " + pkg, errors.New("exit status 1")
		case "apt-cache":
			return " nginx | 1.24.0-1 | http://deb.debian.org stable/main amd64 Packages", nil
		case "apt-get":
			for i, a := range args {
				if i+1 >= len(args) {
					continue
				}
				switch a {
				case "install":
					installed[args[i+1]] = true
				case "remove":
					delete(installed, args[i+1])
				}
			}
			return "ok", nil
		}
		return "", nil
	}
	dataDir := t.TempDir()
	sysdGw := newFakeSysd()
	sysdGw.detail = sysd.UnitDetail{
		Name: "nginx-bt.service", LoadState: "loaded", ActiveState: "active", EnabledState: "enabled",
	}
	svc := New(
		envpack.NewGatewayWithRunners(func(string) (string, error) { return "/usr/bin/apt", nil }, run),
		sysdGw, storeenv.New(db), Options{DataDir: dataDir})

	// EnvList 初始：nginx 未装、无来源维度。
	before, err := svc.EnvList(ctx)
	if err != nil {
		t.Fatalf("env list before: %v", err)
	}
	if it := envItemOf(t, before, storeenv.EnvNginx); it.Installed == nil || *it.Installed || it.Source != nil {
		t.Fatalf("before register nginx = installed %v source %v", it.Installed, it.Source)
	}

	env := ExternalEnv{
		EnvType: storeenv.EnvNginx, BinaryPath: "/www/server/nginx/sbin/nginx",
		ConfigRoot: "/www/server/nginx/conf", DataDir: "/www/server/nginx",
		ServiceUnit: "nginx-bt.service", Version: "1.24.0", InitMode: "systemd",
		Source: ExternalEnvSourceBT, InstallRoot: "/www/server/nginx",
	}
	if err := svc.RegisterExternalEnv(ctx, env); err != nil {
		t.Fatalf("register: %v", err)
	}
	// 幂等：同 envType+installRoot 重复登记按后写更新。
	env2 := env
	env2.Version = "1.24.0-2"
	if err := svc.RegisterExternalEnv(ctx, env2); err != nil {
		t.Fatalf("register idempotent: %v", err)
	}
	list, err := svc.ListExternalEnvs(ctx)
	if err != nil || len(list) != 1 || list[0].Version != "1.24.0-2" {
		t.Fatalf("list = %+v err=%v", list, err)
	}
	// 进程重启/CLI 共享：同一 dataDir 新建服务可见侧车文件登记。
	svc2 := New(
		envpack.NewGatewayWithRunners(func(string) (string, error) { return "/usr/bin/apt", nil }, run),
		sysdGw, storeenv.New(db), Options{DataDir: dataDir})
	list2, err := svc2.ListExternalEnvs(ctx)
	if err != nil || len(list2) != 1 || list2[0].ServiceUnit != "nginx-bt.service" {
		t.Fatalf("persisted list = %+v err=%v", list2, err)
	}

	// EnvList：external_bt 来源 + 已装 + 外部版本 + 外部服务单元运行态。
	after, err := svc.EnvList(ctx)
	if err != nil {
		t.Fatalf("env list after: %v", err)
	}
	it := envItemOf(t, after, storeenv.EnvNginx)
	if it.Installed == nil || !*it.Installed {
		t.Fatalf("external env installed = %v, want true", it.Installed)
	}
	if it.Source == nil || *it.Source != ExternalEnvSourceBT {
		t.Fatalf("external env source = %v, want external_bt", it.Source)
	}
	if it.Version == nil || *it.Version != "1.24.0-2" {
		t.Fatalf("external env version = %v", it.Version)
	}
	if it.UnitName != "nginx-bt.service" {
		t.Fatalf("unitName = %q, want nginx-bt.service", it.UnitName)
	}
	if it.ServiceRunning == nil || !*it.ServiceRunning {
		t.Fatalf("serviceRunning = %v, want true（外部单元探测）", it.ServiceRunning)
	}
	installedFlag, ver, probeOK := svc.EnvStatus(ctx, storeenv.EnvNginx)
	if !installedFlag || ver != "1.24.0-2" || !probeOK {
		t.Fatalf("EnvStatus = (%v,%q,%v)", installedFlag, ver, probeOK)
	}

	// B.2-2：候选版本 / 不触发 bootstrap 的标准版安装 / 卸载。
	ver, err = svc.CandidateVersion(ctx, storeenv.EnvNginx)
	if err != nil || ver != "1.24.0-1" {
		t.Fatalf("CandidateVersion = %q err=%v", ver, err)
	}
	if err := svc.InstallStandardEnv(ctx, storeenv.EnvNginx, StandardInstallOptions{SkipPostInstallBootstrap: true}); err != nil {
		t.Fatalf("InstallStandardEnv: %v", err)
	}
	mu.Lock()
	cmds := append([]string(nil), commands...)
	mu.Unlock()
	if !containsCommand(cmds, "apt-get -y -o Dpkg::Options::=--force-confdef -o Dpkg::Options::=--force-confold install nginx") {
		t.Fatalf("install command missing: %v", cmds)
	}
	if err := svc.UninstallStandardEnv(ctx, storeenv.EnvNginx); err != nil {
		t.Fatalf("UninstallStandardEnv: %v", err)
	}
	mu.Lock()
	cmds = append([]string(nil), commands...)
	mu.Unlock()
	if !containsCommand(cmds, "apt-get remove -y nginx") {
		t.Fatalf("remove command missing: %v", cmds)
	}

	// 撤销登记：仅撤销登记，不删除文件/服务；Envs 恢复未装无来源。
	if err := svc.RemoveExternalEnvRegistration(ctx, storeenv.EnvNginx, "/www/server/nginx"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if err := svc.RemoveExternalEnvRegistration(ctx, storeenv.EnvNginx, "/www/server/nginx"); err != nil {
		t.Fatalf("remove idempotent: %v", err)
	}
	gone, err := svc2.ListExternalEnvs(ctx)
	if err != nil || len(gone) != 0 {
		t.Fatalf("after remove list = %+v err=%v", gone, err)
	}
	// 非法登记输入被拒绝。
	if err := svc.RegisterExternalEnv(ctx, ExternalEnv{EnvType: "bogus"}); err == nil {
		t.Fatal("register bogus envType should fail")
	}
	if err := svc.RegisterExternalEnv(ctx, ExternalEnv{EnvType: storeenv.EnvNginx, Source: "bogus"}); err == nil {
		t.Fatal("register bogus source should fail")
	}
}

func envItemOf(t *testing.T, data *EnvListData, envType string) EnvItem {
	t.Helper()
	for _, it := range data.Items {
		if it.EnvType == envType {
			return it
		}
	}
	t.Fatalf("env item %s not found", envType)
	return EnvItem{}
}

func containsCommand(cmds []string, want string) bool {
	for _, c := range cmds {
		if c == want {
			return true
		}
	}
	return false
}
