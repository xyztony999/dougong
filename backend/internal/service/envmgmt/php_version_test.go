package envmgmt

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/envpack"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	"github.com/dougong/dougong/backend/internal/store"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
)

const (
	phpVersionListCmd = `dpkg-query -W -f=${Package}|${Status}|${Version}\n php[0-9]*.[0-9]*-fpm`
	phpPkgListPrefix  = `dpkg-query -W -f=${Package}|${Status}|${Version}\n php`
	suryListPath      = "/etc/apt/sources.list.d/dougong-php.list"
)

const debianBookwormOS = "ID=debian\nVERSION_CODENAME=bookworm\nVERSION_ID=\"12\"\n"

type fakePHPUsage struct {
	inUse map[string]bool
	sites map[string][]string
	err   error
	calls []string
}

func (f *fakePHPUsage) VersionInUse(_ context.Context, v string) (bool, []string, error) {
	f.calls = append(f.calls, v)
	if f.err != nil {
		return false, nil, f.err
	}
	return f.inUse[v], f.sites[v], nil
}

type phpEnv struct {
	svc    *Service
	db     *sql.DB
	run    *recRun
	sysd   *fakeSysd
	files  map[string]string
	httpN  int
	keyN   int
	usage  *fakePHPUsage
	theEnv map[string]string
}

func newPHPService(t *testing.T, osRelease string) *phpEnv {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	r := &recRun{resp: map[string]recResp{
		dpkgInstalledCmd + "php-fpm": recResp{out: "install ok installed 2:8.2+93\n"},
		"apt-get update":             recResp{},
	}}
	env := &phpEnv{db: db, run: r, files: map[string]string{"/etc/os-release": osRelease}}
	env.sysd = newFakeSysd()
	usage := &fakePHPUsage{inUse: map[string]bool{}, sites: map[string][]string{}}
	env.usage = usage
	vio := &envpack.VendorIO{
		ReadFile: func(p string) ([]byte, error) {
			if c, ok := env.files[p]; ok {
				return []byte(c), nil
			}
			return nil, fs.ErrNotExist
		},
		WriteFile: func(p string, b []byte, _ fs.FileMode) error {
			env.files[p] = string(b)
			return nil
		},
		MkdirAll: func(string, fs.FileMode) error { return nil },
		HTTPGet: func(_ context.Context, _ string) ([]byte, error) {
			env.httpN++
			return []byte("-----BEGIN PGP PUBLIC KEY BLOCK-----\nKEY\n"), nil
		},
	}
	probe := func(n string) (string, error) {
		switch n {
		case "apt", "apt-get", "apt-cache", "dpkg", "rpm":
			return "/usr/bin/" + n, nil
		}
		return "", errors.New("not found: " + n)
	}
	env.svc = New(envpack.NewGatewayWithVendorIO(probe, r.run, vio), env.sysd, storeenv.New(db), Options{})
	env.svc.SetPhpVersionUsage(usage)
	return env
}

func setPhpInstallOutputs(r *recRun, out, pkg string) {
	r.set(phpVersionListCmd, recResp{out: out})
	r.set("apt-get update", recResp{})
	r.set(aptInstallPrefix+" "+pkg, recResp{})
}

func TestPhpVersionsList(t *testing.T) {
	env := newPHPService(t, debianBookwormOS)
	setPhpInstallOutputs(env.run, "php8.2-fpm|install ok installed|8.2.20-1\nphp8.3-fpm|install ok installed|8.3.10-1\nphp7.4-fpm|install ok installed|7.4.3-1\n", "php8.3-fpm")
	env.svc.clock = func() time.Time { return time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC) }
	env.usage.inUse["8.3"] = true
	env.usage.sites["8.3"] = []string{"site.example.com"}
	ctx := context.Background()
	data, err := env.svc.PhpVersions(ctx)
	if err != nil {
		t.Fatalf("versions: %v", err)
	}
	if !data.Supported || data.SupportedReason != nil || !data.Channel.Available || data.Channel.Family != "apt" {
		t.Fatalf("platform = %+v", data)
	}
	if data.DefaultVersion == nil || *data.DefaultVersion != "8.3" {
		t.Fatalf("default = %v", data.DefaultVersion)
	}
	if strings.Join(data.Tracks, ",") != "8.1,8.2,8.3,8.4" {
		t.Fatalf("tracks = %v", data.Tracks)
	}
	byVer := map[string]PhpVersionItem{}
	for _, it := range data.Versions {
		byVer[it.Version] = it
	}
	if it := byVer["8.1"]; it.Installed == nil || *it.Installed || !it.InTrack || !it.Installable || it.InstallBlock != nil {
		t.Fatalf("8.1 = %+v", it)
	}
	if it := byVer["8.2"]; it.Installed == nil || !*it.Installed || it.Installable || it.IsDefault ||
		it.InstallBlock == nil || *it.InstallBlock != "installed" {
		t.Fatalf("8.2 = %+v", it)
	}
	if it := byVer["8.3"]; it.Installed == nil || !*it.Installed || !it.IsDefault ||
		it.InUseBySites == nil || !*it.InUseBySites || it.ServiceRunning == nil || !*it.ServiceRunning {
		t.Fatalf("8.3 = %+v", it)
	}
	// 轨道外已装版本追加末尾、inTrack=false。
	last := data.Versions[len(data.Versions)-1]
	if last.Version != "7.4" || last.InTrack || last.Installable || last.InstallBlock == nil ||
		*last.InstallBlock != "installed" {
		t.Fatalf("last = %+v", last)
	}

	// 不支持的发行版：RHEL + dnf → supported=false, reason=unsupported_distro。
	rhel := newPHPService(t, "ID=rhel\nVERSION_ID=\"9.4\"\n")
	rhel.svc.pack = envpack.NewGatewayWithVendorIO(
		func(n string) (string, error) {
			if n == "dnf" || n == "rpm" {
				return "/usr/bin/" + n, nil
			}
			return "", errors.New("not found")
		}, rhel.run.run, &envpack.VendorIO{
			ReadFile: func(p string) ([]byte, error) {
				if p == "/etc/os-release" {
					return []byte("ID=rhel\nVERSION_ID=\"9.4\"\n"), nil
				}
				return nil, fs.ErrNotExist
			},
		})
	rd, err := rhel.svc.PhpVersions(ctx)
	if err != nil {
		t.Fatalf("rhel versions: %v", err)
	}
	if rd.Supported || rd.SupportedReason == nil || *rd.SupportedReason != "unsupported_distro" {
		t.Fatalf("rhel data = %+v", rd)
	}
	if _, err := rhel.svc.PhpInstall(ctx, v07Actor(), "8.2"); wantCode(t, err, "ENV_014") == nil {
		t.Fatal("unreachable")
	}
}

func TestPhpInstallSuryAndDistroBuiltin(t *testing.T) {
	env := newPHPService(t, debianBookwormOS)
	ctx := context.Background()
	actor := v07Actor()

	// 校验：格式 / 轨道外已装 / 轨道外未装。
	if _, err := env.svc.PhpInstall(ctx, actor, "8"); wantCode(t, err, "AUTH_012") == nil {
		t.Fatal("unreachable")
	}
	env.run.set(phpVersionListCmd, recResp{out: "php7.4-fpm|install ok installed|7.4.3-1\n"})
	ec := wantCode(t, env.svc.svc2errInstall(ctx, actor, "7.4"), "ENV_014")
	if dataOf(ec)["reason"] != "out_of_track" {
		t.Fatalf("out_of_track data = %v", dataOf(ec))
	}
	ec = wantCode(t, env.svc.svc2errInstall(ctx, actor, "8.0"), "ENV_014")
	if dataOf(ec)["reason"] != "unsupported_version" {
		t.Fatalf("unsupported_version data = %v", dataOf(ec))
	}

	// 轨道内非发行版自带版本（8.3 ≠ bookworm 8.2）→ sury 代配 → 索引刷新 → 安装。
	setPhpInstallOutputs(env.run, "php8.2-fpm|install ok installed|8.2.20-1\n", "php8.3-fpm")
	out, err := env.svc.PhpInstall(ctx, actor, "8.3")
	if err != nil {
		t.Fatalf("install 8.3: %v", err)
	}
	if out.Action != storeenv.ActionInstall || out.PHPVersion != "8.3" || out.TaskID == 0 {
		t.Fatalf("install out = %+v", out)
	}
	task := waitEnvTask(t, env.svc, out.TaskID)
	if task.Status != storeenv.TaskSucceeded || task.TargetVersion == nil || *task.TargetVersion != "8.3" {
		t.Fatalf("task = %+v", task)
	}
	if env.httpN != 1 || !strings.Contains(env.files[suryListPath], "packages.sury.org/php/ bookworm main") ||
		!strings.Contains(env.files[suryListPath], "signed-by=/usr/share/keyrings/sury-php.asc") {
		t.Fatalf("sury files: http=%d list=%q", env.httpN, env.files[suryListPath])
	}
	calls, _ := env.run.snapshot()
	joined := strings.Join(calls, "\n")
	if !strings.Contains(joined, "apt-get update") || !strings.Contains(joined, "install php8.3-fpm") {
		t.Fatalf("worker calls = %v", calls)
	}
	rows := auditRows(t, env.db)
	var actions []string
	for _, r := range rows {
		actions = append(actions, r.action)
	}
	wantStart, wantRepo, wantDone := false, false, false
	for _, r := range rows {
		switch r.action {
		case AuditActionEnvPHPVersionInstallStarted:
			wantStart = true
			det := detailOf(t, r.detail)
			if det["phpVersion"] != "8.3" || det["action"] != "install" {
				t.Fatalf("start detail = %v", det)
			}
		case AuditActionEnvRepoConfigured:
			wantRepo = true
			if detailOf(t, r.detail)["repo"] != "sury" {
				t.Fatalf("repo detail = %s", r.detail)
			}
		case AuditActionEnvTaskFinished:
			wantDone = true
			if detailOf(t, r.detail)["targetVersion"] != "8.3" {
				t.Fatalf("finish detail = %s", r.detail)
			}
		}
	}
	if !wantStart || !wantRepo || !wantDone {
		t.Fatalf("audit actions = %v", actions)
	}

	// 发行版自带版本（8.2）→ 不代配 sury，直接刷新索引 + 安装。
	beforeHTTP := env.httpN
	setPhpInstallOutputs(env.run, "php8.2-fpm|install ok installed|8.2.20-1\n", "php8.2-fpm")
	out2, err := env.svc.PhpInstall(ctx, actor, "8.2")
	if err != nil {
		t.Fatalf("install 8.2: %v", err)
	}
	if out2.Action != storeenv.ActionUpgrade {
		t.Fatalf("installed version action = %s, want upgrade", out2.Action)
	}
	task2 := waitEnvTask(t, env.svc, out2.TaskID)
	if task2.Status != storeenv.TaskSucceeded {
		t.Fatalf("task2 = %+v", task2)
	}
	if env.httpN != beforeHTTP {
		t.Fatalf("distro builtin version must not configure sury (http %d→%d)", beforeHTTP, env.httpN)
	}

	// 互斥 ENV_003（php_fpm 在途任务）。
	pid, err := env.svc.store.Task().Create(ctx, storeenv.Task{EnvType: storeenv.EnvPHPFPM, Action: storeenv.ActionInstall, RequestedBy: "admin"})
	if err != nil {
		t.Fatal(err)
	}
	ec = wantCode(t, env.svc.svc2errInstall(ctx, actor, "8.3"), "ENV_003")
	if dataOf(ec)["taskScope"] != "env" || dataOf(ec)["taskId"] == nil {
		t.Fatalf("env in-flight data = %v", dataOf(ec))
	}
	_ = env.svc.store.Task().Finish(ctx, pid, storeenv.TaskFailed, nil, nil, nil)

	// 任务列表 / 详情 +targetVersion。
	list, err := env.svc.TaskList(ctx, storeenv.EnvPHPFPM, "", 1, 10)
	if err != nil || len(list.Items) == 0 {
		t.Fatalf("task list: %+v err=%v", list, err)
	}
	foundTarget := false
	for _, it := range list.Items {
		if it.ID == out.TaskID {
			if it.TargetVersion == nil || *it.TargetVersion != "8.3" {
				t.Fatalf("task item targetVersion = %v", it.TargetVersion)
			}
			foundTarget = true
		}
	}
	if !foundTarget {
		t.Fatal("php task missing targetVersion in list")
	}
}

func (s *Service) svc2errInstall(ctx context.Context, actor *authsvc.Identity, v string) error {
	_, err := s.PhpInstall(ctx, actor, v)
	return err
}

func TestPhpUninstallGuardsAndWorker(t *testing.T) {
	env := newPHPService(t, debianBookwormOS)
	ctx := context.Background()
	actor := v07Actor()
	env.run.set(phpVersionListCmd, recResp{out: "php8.2-fpm|install ok installed|8.2.20-1\nphp8.3-fpm|install ok installed|8.3.10-1\n"})

	// 格式 / 未装。
	if _, err := env.svc.PhpUninstall(ctx, actor, "bad"); wantCode(t, err, "AUTH_012") == nil {
		t.Fatal("unreachable")
	}
	ec := wantCode(t, env.svc.svc2errUninstall(ctx, actor, "8.1"), "ENV_004")
	if dataOf(ec)["phpVersion"] != "8.1" || dataOf(ec)["installed"] != false {
		t.Fatalf("not installed data = %v", dataOf(ec))
	}

	// 在用守卫 → ENV_015 in_use + sites。
	env.usage.inUse["8.3"] = true
	env.usage.sites["8.3"] = []string{"a.example.com", "b.example.com"}
	ec = wantCode(t, env.svc.svc2errUninstall(ctx, actor, "8.3"), "ENV_015")
	if dataOf(ec)["reason"] != "in_use" {
		t.Fatalf("in_use data = %v", dataOf(ec))
	}
	if sites, _ := dataOf(ec)["sites"].([]string); len(sites) != 2 || sites[1] != "b.example.com" {
		t.Fatalf("in_use sites = %v", dataOf(ec)["sites"])
	}
	// 读取失败保守拒绝。
	env.usage.inUse["8.3"] = false
	env.usage.err = errors.New("scan failed")
	ec = wantCode(t, env.svc.svc2errUninstall(ctx, actor, "8.3"), "ENV_015")
	if dataOf(ec)["reason"] != "usage_unknown" {
		t.Fatalf("usage_unknown data = %v", dataOf(ec))
	}
	env.usage.err = nil

	// 最后版本守卫。
	env.run.set(phpVersionListCmd, recResp{out: "php8.2-fpm|install ok installed|8.2.20-1\n"})
	ec = wantCode(t, env.svc.svc2errUninstall(ctx, actor, "8.2"), "ENV_015")
	if dataOf(ec)["reason"] != "last_installed" {
		t.Fatalf("last_installed data = %v", dataOf(ec))
	}
	env.run.set(phpVersionListCmd, recResp{out: "php8.2-fpm|install ok installed|8.2.20-1\nphp8.3-fpm|install ok installed|8.3.10-1\n"})

	// 成功卸载：逐包显式移除（不 autoremove）。
	env.run.set(phpPkgListPrefix+"8.3-*", recResp{out: "php8.3-fpm|install ok installed|8.3.10-1\nphp8.3-cli|install ok installed|8.3.10-1\nphp8.3-common|deinstall ok config-files|8.3.10-1\n"})
	env.run.set("apt-get remove -y php8.3-cli", recResp{})
	env.run.set("apt-get remove -y php8.3-fpm", recResp{})
	out, err := env.svc.PhpUninstall(ctx, actor, "8.3")
	if err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if out.Action != storeenv.ActionUninstall || out.PHPVersion != "8.3" {
		t.Fatalf("uninstall out = %+v", out)
	}
	task := waitEnvTask(t, env.svc, out.TaskID)
	if task.Status != storeenv.TaskSucceeded || task.TargetVersion == nil || *task.TargetVersion != "8.3" {
		t.Fatalf("uninstall task = %+v", task)
	}
	calls, _ := env.run.snapshot()
	joined := strings.Join(calls, "\n")
	if !strings.Contains(joined, "apt-get remove -y php8.3-cli") ||
		!strings.Contains(joined, "apt-get remove -y php8.3-fpm") ||
		strings.Contains(joined, "autoremove") {
		t.Fatalf("uninstall calls = %v", calls)
	}
	rows := auditRows(t, env.db)
	sawUninstallStart := false
	for _, r := range rows {
		if r.action == AuditActionEnvPHPVersionUninstallStarted {
			sawUninstallStart = true
			if detailOf(t, r.detail)["phpVersion"] != "8.3" {
				t.Fatalf("uninstall start detail = %s", r.detail)
			}
		}
	}
	if !sawUninstallStart {
		t.Fatal("missing env_php_version_uninstall_started audit")
	}

	// worker 执行前二次复查：任务已创建后站点改为在用 → failed，零变更。
	env.usage.inUse["8.3"] = false
	taskID, err := env.svc.createPHPVersionTask(ctx, actor, storeenv.ActionUninstall, "8.3",
		AuditActionEnvPHPVersionUninstallStarted, map[string]any{"envType": storeenv.EnvPHPFPM, "phpVersion": "8.3"})
	if err != nil {
		t.Fatal(err)
	}
	env.usage.inUse["8.3"] = true
	env.svc.runTask(taskID)
	task, _ = env.svc.store.Task().GetByID(ctx, taskID)
	if task.Status != storeenv.TaskFailed || task.Error == nil || !strings.Contains(*task.Error, "执行前复查未通过") ||
		!strings.Contains(task.OutputTail, "[guard] in_use") {
		t.Fatalf("worker guard task = %+v", task)
	}
	env.usage.inUse["8.3"] = false

	// 最后版本复查：目标版本被外部卸载后任务 failed。
	taskID2, err := env.svc.createPHPVersionTask(ctx, actor, storeenv.ActionUninstall, "8.3",
		AuditActionEnvPHPVersionUninstallStarted, map[string]any{"envType": storeenv.EnvPHPFPM, "phpVersion": "8.3"})
	if err != nil {
		t.Fatal(err)
	}
	env.run.set(phpVersionListCmd, recResp{out: "php8.3-fpm|install ok installed|8.3.10-1\n"})
	env.svc.runTask(taskID2)
	task2, _ := env.svc.store.Task().GetByID(ctx, taskID2)
	if task2.Status != storeenv.TaskFailed || !strings.Contains(task2.OutputTail, "[guard] last_installed") {
		errStr := ""
		if task2.Error != nil {
			errStr = *task2.Error
		}
		t.Fatalf("worker last-installed guard task = %+v err=%q", task2, errStr)
	}
}

func (s *Service) svc2errUninstall(ctx context.Context, actor *authsvc.Identity, v string) error {
	_, err := s.PhpUninstall(ctx, actor, v)
	return err
}

func TestPHPAdditiveVersionAddressing(t *testing.T) {
	env := newPHPService(t, debianBookwormOS)
	ctx := context.Background()
	actor := v07Actor()
	env.run.set(phpVersionListCmd, recResp{out: "php8.2-fpm|install ok installed|8.2.20-1\nphp8.3-fpm|install ok installed|8.3.10-1\n"})

	// profile / config-file / save-config-file / save-settings 按版本寻址。
	files := map[string]string{
		"/etc/php/8.3/fpm/php.ini":         "memory_limit = 128M\nupload_max_filesize = 32M\n",
		"/etc/php/8.3/fpm/pool.d/www.conf": "pm.max_children = 5\n",
		"/etc/php/8.2/fpm/php.ini":         "memory_limit = 64M\n",
		"/etc/php/8.2/fpm/pool.d/www.conf": "pm.max_children = 3\n",
	}
	env.svc.cfs = (&ConfigFS{
		Exists: func(p string) bool { _, ok := files[p]; return ok },
		ReadFile: func(p string) ([]byte, error) {
			c, ok := files[p]
			if !ok {
				return nil, fs.ErrNotExist
			}
			return []byte(c), nil
		},
		WriteFile: func(p string, b []byte, _ fs.FileMode) error { files[p] = string(b); return nil },
		Glob: func(p string) ([]string, error) {
			if _, ok := files[p]; ok {
				return []string{p}, nil
			}
			return nil, nil
		},
		FileSize: func(p string) (int64, error) { return int64(len(files[p])), nil },
	}).asFS()

	prof, err := env.svc.EnvProfile(ctx, storeenv.EnvPHPFPM, "8.3")
	if err != nil {
		t.Fatalf("profile: %v", err)
	}
	if prof.PHPVersion == nil || *prof.PHPVersion != "8.3" || prof.DefaultPHPVersion == nil ||
		*prof.DefaultPHPVersion != "8.3" || prof.MultiVersionSupported == nil || !*prof.MultiVersionSupported {
		t.Fatalf("profile php fields = %+v", prof)
	}
	if len(prof.PHPVersions) != 2 || !prof.PHPVersions[1].Default || prof.PHPVersions[0].Version != "8.2" {
		t.Fatalf("profile phpVersions = %+v", prof.PHPVersions)
	}
	if prof.ConfigFiles[0].Path != "/etc/php/8.3/fpm/php.ini" || prof.ConfigFiles[1].Path != "/etc/php/8.3/fpm/pool.d/www.conf" {
		t.Fatalf("profile configFiles = %+v", prof.ConfigFiles)
	}
	foundMem := false
	for _, st := range prof.Settings {
		if st.Key == "memory_limit" {
			foundMem = true
			if st.Value != "128" {
				t.Fatalf("memory_limit value = %q, want 128 (8.3)", st.Value)
			}
		}
	}
	if !foundMem {
		t.Fatal("memory_limit setting missing")
	}
	// 缺省 phpVersion = 默认版本（8.3）。
	profDefault, err := env.svc.EnvProfile(ctx, storeenv.EnvPHPFPM)
	if err != nil || profDefault.PHPVersion == nil || *profDefault.PHPVersion != "8.3" {
		t.Fatalf("profile default version = %+v err=%v", profDefault, err)
	}
	// 未安装版本 → ENV_004；非 php_fpm 环境带 phpVersion → AUTH_012。
	ec := wantCode(t, env.svc.svc2errProfile(ctx, storeenv.EnvPHPFPM, "8.1"), "ENV_004")
	if dataOf(ec)["phpVersion"] != "8.1" {
		t.Fatalf("profile not installed data = %v", dataOf(ec))
	}
	if f := fieldOf(wantCode(t, env.svc.svc2errProfile(ctx, storeenv.EnvNginx, "8.3"), "AUTH_012")); f != "phpVersion" {
		t.Fatalf("profile non-php field = %s", f)
	}
	// 非 php_fpm profile 三字段为 null / 空数组。
	np, err := env.svc.EnvProfile(ctx, storeenv.EnvNginx)
	if err != nil || np.PHPVersion != nil || np.DefaultPHPVersion != nil || np.MultiVersionSupported != nil ||
		np.PHPVersions == nil || len(np.PHPVersions) != 0 {
		t.Fatalf("nginx profile php fields = %+v err=%v", np, err)
	}

	// config-file 读取 8.3 / 保存并生效到 php8.3-fpm.service。
	cf, err := env.svc.ConfigFileGet(ctx, storeenv.EnvPHPFPM, "phpini", "8.3")
	if err != nil || cf.Path != "/etc/php/8.3/fpm/php.ini" || !strings.Contains(cf.Content, "128M") {
		t.Fatalf("config file get = %+v err=%v", cf, err)
	}
	saved, err := env.svc.ConfigFileSave(ctx, actor, storeenv.EnvPHPFPM, "phpini", "memory_limit = 256M\n", "8.3")
	if err != nil {
		t.Fatalf("config save: %v", err)
	}
	if saved.Apply.Outcome != "applied" || saved.Apply.Action == nil || *saved.Apply.Action != "restart" {
		t.Fatalf("config save apply = %+v", saved.Apply)
	}
	if len(env.sysd.restarts) != 1 || env.sysd.restarts[0] != "php8.3-fpm.service" {
		t.Fatalf("restarts = %v", env.sysd.restarts)
	}
	if !strings.Contains(files["/etc/php/8.3/fpm/php.ini"], "memory_limit = 256M") ||
		!strings.Contains(files["/etc/php/8.2/fpm/php.ini"], "memory_limit = 64M") {
		t.Fatalf("files changed wrongly: %v", files)
	}
	env.sysd.restarts = nil
	ss, err := env.svc.SettingsSave(ctx, actor, storeenv.EnvPHPFPM, map[string]string{"memory_limit": "512"}, "8.3")
	if err != nil {
		t.Fatalf("settings save: %v", err)
	}
	if ss.Apply.Outcome != "applied" || !strings.Contains(files["/etc/php/8.3/fpm/php.ini"], "memory_limit = 512M") {
		t.Fatalf("settings apply=%+v file=%q", ss.Apply, files["/etc/php/8.3/fpm/php.ini"])
	}

	// service 操作按版本寻址单元。
	env.sysd.restarts = nil
	so, err := env.svc.ServiceOp(ctx, actor, storeenv.EnvPHPFPM, "restart", "8.3")
	if err != nil || so.Unit != "php8.3-fpm.service" || len(env.sysd.restarts) != 1 || env.sysd.restarts[0] != "php8.3-fpm.service" {
		t.Fatalf("service op = %+v err=%v restarts=%v", so, err, env.sysd.restarts)
	}
	if ec := wantCode(t, env.svc.svc2errServiceOp(ctx, actor, storeenv.EnvPHPFPM, "restart", "8.1"), "ENV_004"); dataOf(ec)["phpVersion"] != "8.1" {
		t.Fatalf("service op not installed data = %v", dataOf(ec))
	}
	if f := fieldOf(wantCode(t, env.svc.svc2errServiceOp(ctx, actor, storeenv.EnvNginx, "restart", "8.3"), "AUTH_012")); f != "phpVersion" {
		t.Fatalf("service op non-php field = %s", f)
	}

	// package/list·versions·install 按版本寻址（D-36 ④）。
	env.run.set(dpkgPhpListCmd, recResp{out: "php8.2-curl|install ok installed|1\nphp8.3-curl|install ok installed|1\nphp-curl|install ok installed|1\n"})
	list, err := env.svc.PackageList(ctx, storeenv.EnvPHPFPM, "", "8.3")
	if err != nil {
		t.Fatalf("package list: %v", err)
	}
	if len(list.Packages) != 1 || list.Packages[0].Name != "php8.3-curl" {
		t.Fatalf("package list = %+v", list.Packages)
	}
	if ec := wantCode(t, env.svc.svc2errPackageList(ctx, storeenv.EnvPHPFPM, "8.1"), "ENV_004"); dataOf(ec)["phpVersion"] != "8.1" {
		t.Fatalf("package list not installed data = %v", dataOf(ec))
	}
	if f := fieldOf(wantCode(t, env.svc.svc2errPackageList(ctx, storeenv.EnvNode, "8.3"), "AUTH_012")); f != "phpVersion" {
		t.Fatalf("package list non-php field = %s", f)
	}
	// 带 phpVersion 的包操作要求版本化包名。
	if f := fieldOf(wantCode(t, env.svc.svc2errPackageInstall(ctx, actor, "php-curl", "8.3"), "AUTH_012")); f != "packageName" {
		t.Fatalf("package install mismatch field = %s", f)
	}
	env.run.set(aptInstallPrefix+" php8.3-curl", recResp{})
	pi, err := env.svc.PackageInstall(ctx, actor, storeenv.EnvPHPFPM, "", "php8.3-curl", "", "8.3")
	if err != nil {
		t.Fatalf("package install versioned: %v", err)
	}
	pt := waitPackageTask(t, env.svc, pi.TaskID)
	if pt.Status != storeenv.TaskSucceeded {
		t.Fatalf("package task = %+v", pt)
	}
	if f := fieldOf(wantCode(t, env.svc.svc2errPackageVersions(ctx, "php-curl", "8.3"), "AUTH_012")); f != "packageName" {
		t.Fatalf("package versions mismatch field = %s", f)
	}
}

func (s *Service) svc2errProfile(ctx context.Context, envType, pv string) error {
	_, err := s.EnvProfile(ctx, envType, pv)
	return err
}

func (s *Service) svc2errServiceOp(ctx context.Context, actor *authsvc.Identity, envType, op, pv string) error {
	_, err := s.ServiceOp(ctx, actor, envType, op, pv)
	return err
}

func (s *Service) svc2errPackageList(ctx context.Context, envType, pv string) error {
	_, err := s.PackageList(ctx, envType, "", pv)
	return err
}

func (s *Service) svc2errPackageInstall(ctx context.Context, actor *authsvc.Identity, pkg, pv string) error {
	_, err := s.PackageInstall(ctx, actor, storeenv.EnvPHPFPM, "", pkg, "", pv)
	return err
}

func (s *Service) svc2errPackageVersions(ctx context.Context, pkg, pv string) error {
	_, err := s.PackageVersions(ctx, storeenv.EnvPHPFPM, "", pkg, pv)
	return err
}
