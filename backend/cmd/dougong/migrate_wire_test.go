package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/appx"
	"github.com/dougong/dougong/backend/internal/adapter/cronx"
	"github.com/dougong/dougong/backend/internal/adapter/dbmongo"
	"github.com/dougong/dougong/backend/internal/adapter/dbmysql"
	"github.com/dougong/dougong/backend/internal/adapter/dbredis"
	"github.com/dougong/dougong/backend/internal/adapter/envpack"
	"github.com/dougong/dougong/backend/internal/adapter/firewallx"
	"github.com/dougong/dougong/backend/internal/adapter/netlisten"
	"github.com/dougong/dougong/backend/internal/adapter/pmx"
	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	"github.com/dougong/dougong/backend/internal/config"
	appsvc "github.com/dougong/dougong/backend/internal/service/appmgmt"
	cronbacksvc "github.com/dougong/dougong/backend/internal/service/cronback"
	dbmgmtsvc "github.com/dougong/dougong/backend/internal/service/dbmgmt"
	envsvc "github.com/dougong/dougong/backend/internal/service/envmgmt"
	firewallsvc "github.com/dougong/dougong/backend/internal/service/firewall"
	migsvc "github.com/dougong/dougong/backend/internal/service/migration"
	sitesvc "github.com/dougong/dougong/backend/internal/service/sitemgmt"
	"github.com/dougong/dougong/backend/internal/store"
	storeapp "github.com/dougong/dougong/backend/internal/store/appmgmt"
	storedbmgmt "github.com/dougong/dougong/backend/internal/store/dbmgmt"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
	storemig "github.com/dougong/dougong/backend/internal/store/migration"
)

// assemblySysd 是最小 SysdGateway 替身（装配级用例零 systemd 实况依赖）。
type assemblySysd struct{ active string }

func (s *assemblySysd) GetUnit(_ context.Context, name string) (sysd.UnitDetail, error) {
	st := "inactive"
	if s.active == "" || s.active == name {
		st = "active"
	}
	return sysd.UnitDetail{Name: name, LoadState: "loaded", ActiveState: st, EnabledState: "enabled"}, nil
}
func (s *assemblySysd) StartUnit(_ context.Context, _ string) (sysd.JobResult, error) {
	return sysd.JobResult{Succeeded: true, Reason: "done"}, nil
}
func (s *assemblySysd) StopUnit(_ context.Context, _ string) (sysd.JobResult, error) {
	return sysd.JobResult{Succeeded: true, Reason: "done"}, nil
}
func (s *assemblySysd) RestartUnit(_ context.Context, _ string) (sysd.JobResult, error) {
	return sysd.JobResult{Succeeded: true, Reason: "done"}, nil
}
func (s *assemblySysd) EnableUnit(_ context.Context, _ string) error  { return nil }
func (s *assemblySysd) DisableUnit(_ context.Context, _ string) error { return nil }
func (s *assemblySysd) ListUnits(context.Context) ([]sysd.UnitSnapshot, error) {
	return []sysd.UnitSnapshot{{Name: "nginx.service", LoadState: "loaded", ActiveState: "active"}}, nil
}

type assemblyCrontab struct{}

func (assemblyCrontab) Read(context.Context) (string, error) { return "", nil }

type assemblyFirewallBackend struct{}

func (assemblyFirewallBackend) Backend(context.Context) (string, error) {
	return migsvc.FirewallNone, nil
}

// TestMigrationMainAssemblyApplyAndSwitchList 是 main 装配级用例：使用主装配
// 同一组迁移适配器（migrate_wire.go）注入真实提供方 OHS（不再回落 Unwired*）：
//   - apply 登记宝塔装 nginx 外部环境，结果写入 env-mgmt 外部环境登记；
//   - switch/list 读到该候选（非 MIG/Unwired 错误），switch/preview 可切换；
//   - switch/apply 真实走通六步（包管理器通道经 env-mgmt OHS 复用、不触发引导）
//     并切换环境来源为 standard。
func TestMigrationMainAssemblyApplyAndSwitchList(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	btRoot := filepath.Join(root, "wwwserver")
	if err := os.MkdirAll(filepath.Join(btRoot, "nginx", "sbin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(btRoot, "nginx", "conf"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(btRoot, "nginx", "sbin", "nginx"), []byte("bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(btRoot, "nginx", "conf", "nginx.conf"), []byte("http {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// env-mgmt 真实服务：包通道伪造（apt 通道可用，nginx 未装；apt-get/apt-cache 可控）。
	var mu sync.Mutex
	installed := map[string]bool{}
	run := func(_ context.Context, _ map[string]string, name string, args []string) (string, error) {
		mu.Lock()
		defer mu.Unlock()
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
	envSvc := envsvc.New(
		envpack.NewGatewayWithRunners(func(string) (string, error) { return "/usr/bin/apt", nil }, run),
		&assemblySysd{}, storeenv.New(db), envsvc.Options{DataDir: dataDir})
	sysdGw := &assemblySysd{}
	vault, verr := dbmgmtsvc.OpenVault(dataDir)
	if verr != nil {
		t.Fatalf("open vault: %v", verr)
	}
	dbSvc := dbmgmtsvc.New(dbmgmtsvc.AdaptStore(storedbmgmt.New(db)),
		dbmysql.NewGateway("", ""), dbredis.NewGateway(""), dbmongo.NewGateway(), vault, nil)
	dbSvc.SetDataDir(dataDir)
	siteReg := sitesvc.NewNginxAdoptionRegistry(dataDir)
	cronSvc := cronbacksvc.New(cronx.New(""), nil, nil, nil, nil, nil, nil, dataDir)
	fwSvc := firewallsvc.New(firewallx.New(), netlisten.New(), firewallsvc.StaticPanelListen(0), nil)
	appSvc := appsvc.New(appx.New(), sysdGw, storeapp.New(db), appsvc.Options{
		EnvReady: envSvc, Node: appx.New(), PM2: pmx.New(), DataDir: dataDir,
	})

	platform := migsvc.Platform{GOOS: "linux", Family: "apt", Systemd: true, Distro: "ubuntu"}
	migSvc := migsvc.New(storemig.New(db), migsvc.Options{
		DataDir:          dataDir,
		BTRoot:           btRoot,
		Platform:         &platform,
		FS:               migsvc.OSFileOps{},
		Sysd:             sysdGw,
		EnvRegistry:      migrateEnvAdapter{svc: envSvc},
		Packages:         migratePackageAdapter{svc: envSvc},
		SiteRegistry:     migrateSiteAdapter{reg: siteReg},
		DBRegistry:       migrateDBAdapter{svc: dbSvc},
		CronImporter:     migrateCronAdapter{svc: cronSvc},
		FirewallImporter: migrateFirewallAdapter{svc: fwSvc},
		NodeAdopter:      migrateNodeAdapter{svc: appSvc},
		Facts:            &migrateFactsAdapter{sites: nil, envs: envSvc},
		Crontab:          assemblyCrontab{},
		FirewallBackend:  assemblyFirewallBackend{},
		CredentialProbe:  func(context.Context, string, string, int, string) bool { return false },
		Spawn:            func(f func()) { f() },
	})
	migSvc.SetSwitchOps(assemblySwitchOps{})

	// 预览确认宝塔 nginx 环境服务项可迁。
	pv, err := migSvc.PreviewList(ctx, "", "", "")
	if err != nil {
		t.Fatalf("preview list: %v", err)
	}
	targetID := ""
	for _, it := range pv.Items {
		if it.Kind == "env_service" && it.Name == "nginx" {
			targetID = it.ItemID
			if it.Feasibility != migsvc.FeasibilityMigratable {
				t.Fatalf("nginx item feasibility = %s (%v)", it.Feasibility, it.Reason)
			}
		}
	}
	if targetID == "" {
		t.Fatalf("nginx env_service item not scanned: %+v", pv.Items)
	}

	// apply：经真实 env-mgmt OHS 登记外部环境（不再 Unwired）。
	created, err := migSvc.TaskApply(ctx, migsvc.Actor{Name: "tester", Source: migsvc.SourceCLI}, migsvc.ApplyRequest{Items: []string{targetID}})
	if err != nil {
		t.Fatalf("task apply: %v", err)
	}
	detail, err := migSvc.TaskDetailByID(ctx, created.TaskID)
	if err != nil {
		t.Fatalf("task detail: %v", err)
	}
	if detail.Status != migsvc.StatusSucceeded {
		t.Fatalf("apply task status = %s error=%v results=%+v", detail.Status, detail.Error, detail.ItemResults)
	}
	envs, err := envSvc.ListExternalEnvs(ctx)
	if err != nil || len(envs) != 1 {
		t.Fatalf("provider external envs = %+v err=%v", envs, err)
	}
	if envs[0].EnvType != "nginx" || envs[0].Source != envsvc.ExternalEnvSourceBT || envs[0].InstallRoot == "" {
		t.Fatalf("registered env = %+v", envs[0])
	}

	// switch/list：真实读 env-mgmt 外部环境登记，返回 nginx 候选（非错误回落）。
	list, err := migSvc.SwitchList(ctx)
	if err != nil {
		t.Fatalf("switch list: %v", err)
	}
	if len(list.Items) != 1 || list.Items[0].Service != "nginx" || !list.Items[0].Supported {
		t.Fatalf("switch list = %+v", list)
	}
	preview, err := migSvc.SwitchPreview(ctx, "nginx")
	if err != nil {
		t.Fatalf("switch preview: %v", err)
	}
	if preview.Conclusion != migsvc.ConclusionSwitchable || preview.TargetVersion == nil || *preview.TargetVersion != "1.24.0-1" {
		t.Fatalf("switch preview = %+v", preview)
	}

	// switch/apply：包通道经 env-mgmt OHS 复用（不触发 bootstrap）→ 来源切换 standard。
	sw, err := migSvc.SwitchApply(ctx, migsvc.Actor{Name: "tester", Source: migsvc.SourceCLI}, "nginx")
	if err != nil {
		t.Fatalf("switch apply: %v", err)
	}
	swDetail, err := migSvc.TaskDetailByID(ctx, sw.TaskID)
	if err != nil {
		t.Fatalf("switch detail: %v", err)
	}
	if swDetail.Status != migsvc.StatusSucceeded {
		t.Fatalf("switch task status = %s error=%v results=%+v", swDetail.Status, swDetail.Error, swDetail.ItemResults)
	}
	envsAfter, err := envSvc.ListExternalEnvs(ctx)
	if err != nil || len(envsAfter) != 1 || envsAfter[0].Source != envsvc.ExternalEnvSourceStandard {
		t.Fatalf("env after switch = %+v err=%v", envsAfter, err)
	}
	mu.Lock()
	installedNow := installed["nginx"]
	mu.Unlock()
	if !installedNow {
		t.Fatal("standard package install was not invoked via env-mgmt OHS")
	}
	// 切换后策略：switch/list 不再把该服务列为外部（宝塔装）候选。
	listAfter, err := migSvc.SwitchList(ctx)
	if err != nil {
		t.Fatalf("switch list after: %v", err)
	}
	if len(listAfter.Items) != 0 {
		t.Fatalf("switch list after switch = %+v", listAfter.Items)
	}
	// 端到端输出尾部含各步骤中文进度（无内部英文错误）。
	if !strings.Contains(swDetail.OutputTail, "install_standard") {
		t.Fatalf("switch output tail = %q", swDetail.OutputTail)
	}
}

// assemblySwitchOps 是迁移切换服务操作替身（配置映射/标准版与回滚校验通过）。
type assemblySwitchOps struct{}

func (assemblySwitchOps) MapConfig(_ context.Context, _, installRoot, backupDir string) (string, error) {
	return "数据目录原地复用；宝塔原配置备份于 " + backupDir, nil
}
func (assemblySwitchOps) VerifyStandard(context.Context, string) (string, error) {
	return "标准版服务运行中", nil
}
func (assemblySwitchOps) VerifyRollback(context.Context, string, string) (string, error) {
	return "宝塔版服务运行中", nil
}

// TestMigrationCLIFactsProcessed 覆盖第 2 轮 Gate 2 W-02：CLI 装配
// （newMigrationCLIService）注入 ProviderFacts，使 preview 的 processed 推导与
// Web 主装配一致（已登记外部环境对应迁移项显示已处理，而非空快照）。
func TestMigrationCLIFactsProcessed(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	btRoot := filepath.Join(root, "wwwserver")
	if err := os.MkdirAll(filepath.Join(btRoot, "nginx", "sbin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(btRoot, "nginx", "conf"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(btRoot, "nginx", "sbin", "nginx"), []byte("bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	// 预置 env-mgmt 外部环境登记（模拟已完成的迁移 apply）。
	envRecord := envsvc.ExternalEnv{
		EnvType: "nginx", BinaryPath: filepath.Join(btRoot, "nginx", "sbin", "nginx"),
		ConfigRoot: filepath.Join(btRoot, "nginx", "conf"), ServiceUnit: "nginx",
		Version: "1.24.0", Source: envsvc.ExternalEnvSourceBT,
		InstallRoot: filepath.Join(btRoot, "nginx"),
	}
	payload, merr := json.Marshal([]envsvc.ExternalEnv{envRecord})
	if merr != nil {
		t.Fatal(merr)
	}
	if werr := os.WriteFile(filepath.Join(dataDir, "env-external-registry.json"), payload, 0o600); werr != nil {
		t.Fatal(werr)
	}

	cfg := config.Defaults()
	cfg.Sites.NginxBin = filepath.Join(root, "no-nginx")
	cfg.Sites.ConfRoot = filepath.Join(root, "no-nginx-conf")
	cfg.Cron.CrontabBin = filepath.Join(root, "no-crontab")
	svc := newMigrationCLIService(&cfg, db, dataDir)
	platform := migsvc.Platform{GOOS: "linux", Family: "apt", Systemd: true}
	svc.SetPlatform(platform)
	svc.SetBTRoot(btRoot)

	pv, err := svc.PreviewList(ctx, "", "", "")
	if err != nil {
		t.Fatalf("preview list: %v", err)
	}
	found := false
	for _, it := range pv.Items {
		if it.Kind == "env_service" && it.Name == "nginx" {
			found = true
			if !it.Processed {
				t.Fatalf("CLI preview nginx env item Processed=false, want true (facts injected): %+v", it)
			}
		}
	}
	if !found {
		t.Fatalf("nginx env_service item not found in CLI preview: %+v", pv.Items)
	}
}
