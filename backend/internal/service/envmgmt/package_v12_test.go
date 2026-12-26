package envmgmt

// v1.12 包管理增强与配置历史服务层测试（api-env-mgmt.md v1.12）：pecl 通道
// 批量安装/升级/卸载、更新检测、依赖树、CSV 导出审计、配置历史留存/回看/裁剪。

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/envpack"
	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	"github.com/dougong/dougong/backend/internal/store"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
)

const debianBookwormOSV12 = "ID=debian\nVERSION_CODENAME=bookworm\nVERSION_ID=\"12\"\n"

type v12Env struct {
	svc   *Service
	db    *sql.DB
	run   *recRun
	files map[string]string
	mu    sync.Mutex
}

func newV12Env(t *testing.T, osRelease string, hasBins map[string]bool, resp map[string]recResp, files map[string]string) *v12Env {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(context.Background(), db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	env := &v12Env{db: db, run: &recRun{resp: resp}, files: files}
	if env.files == nil {
		env.files = map[string]string{}
	}
	if _, ok := env.files["/etc/os-release"]; !ok && osRelease != "" {
		env.files["/etc/os-release"] = osRelease
	}
	env.mu.Lock()
	probe := func(n string) (string, error) {
		if hasBins[n] {
			return "/usr/bin/" + n, nil
		}
		return "", errors.New("not found: " + n)
	}
	vio := &envpack.VendorIO{
		ReadFile: func(p string) ([]byte, error) {
			env.mu.Lock()
			defer env.mu.Unlock()
			if c, ok := env.files[p]; ok {
				return []byte(c), nil
			}
			return nil, fs.ErrNotExist
		},
		WriteFile: func(p string, b []byte, _ fs.FileMode) error {
			env.mu.Lock()
			defer env.mu.Unlock()
			env.files[p] = string(b)
			return nil
		},
		MkdirAll: func(string, fs.FileMode) error { return nil },
		RemoveFile: func(p string) error {
			env.mu.Lock()
			defer env.mu.Unlock()
			if _, ok := env.files[p]; !ok {
				return fs.ErrNotExist
			}
			delete(env.files, p)
			return nil
		},
		PeclGet: func(_ context.Context, _ string) ([]byte, error) {
			return []byte(`<r><r><v>3.3.1</v></r><r><v>3.2.0</v></r></r>`), nil
		},
	}
	env.mu.Unlock()
	env.svc = New(envpack.NewGatewayWithVendorIO(probe, env.run.run, vio), newFakeSysd(), storeenv.New(db), Options{})
	return env
}

func peclBaseResp() map[string]recResp {
	return map[string]recResp{
		dpkgInstalledCmd + "php-fpm":                 {out: "install ok installed 8.3.6\n"},
		"dpkg-query -W -f=${Status} ${Version} pecl": {out: "install ok installed 1.0\n"},
		phpVersionListCmd:                            {out: "php8.3-fpm|install ok installed|8.3.6\n"},
		"pecl list":                                  {out: "Package Version State\nredis 6.1.0 stable\nxdebug 3.3.1 stable\n"},
		aptInstallPrefix + " php-pear":               {},
		aptInstallPrefix + " php8.3-dev":             {},
		"pecl install redis":                         {out: "Installing '/tmp/pear/install/redis.so'\ninstall ok"},
		"pecl install xdebug":                        {out: "Installing '/tmp/pear/install/xdebug.so'\ninstall ok"},
		"pecl upgrade redis":                         {out: "Installing '/tmp/pear/install/redis.so'"},
		"pecl upgrade xdebug":                        {out: "Installing '/tmp/pear/install/xdebug.so'"},
		"pecl uninstall redis":                       {out: "uninstall ok"},
	}
}

func TestPeclBatchInstallUpgradeUninstall(t *testing.T) {
	ctx := context.Background()
	env := newV12Env(t, debianBookwormOSV12, map[string]bool{
		"apt": true, "apt-get": true, "dpkg": true, "pecl": true, "cc": true, "make": true,
	}, peclBaseResp(), nil)
	actor := &authsvc.Identity{UserID: 1, Username: "admin", Role: "admin"}

	// pecl 清单（phpVersion=8.3）。
	list, err := env.svc.PackageList(ctx, storeenv.EnvPHPFPM, "pecl", "8.3")
	if err != nil {
		t.Fatalf("package list pecl: %v", err)
	}
	if list.Manager != "pecl" || len(list.Packages) != 2 || list.Packages[0].Name != "redis" {
		t.Fatalf("list = %+v", list)
	}
	if len(list.Managers) != 2 || list.Managers[1].Manager != "pecl" || !list.Managers[1].Available {
		t.Fatalf("managers = %+v", list.Managers)
	}
	// pecl 可用版本（PECL REST 元数据注入）。
	vers, err := env.svc.PackageVersions(ctx, storeenv.EnvPHPFPM, "pecl", "redis", "8.3")
	if err != nil {
		t.Fatalf("versions: %v", err)
	}
	if len(vers.Versions) != 2 || vers.Versions[0].Version != "3.3.1" || vers.Current == nil || *vers.Current != "6.1.0" {
		t.Fatalf("versions = %+v", vers)
	}

	// 批量安装（≤20；单任务逐包串行；pecl 前置补装 + 启用 ini）。
	created, err := env.svc.PackageInstallBatch(ctx, actor, storeenv.EnvPHPFPM, "pecl", []string{"redis", "xdebug"}, "8.3")
	if err != nil {
		t.Fatalf("batch install: %v", err)
	}
	if created.Action != storeenv.ActionInstall {
		t.Fatalf("action = %s", created.Action)
	}
	task := waitPackageTask(t, env.svc, created.TaskID)
	if task.Status != storeenv.TaskSucceeded {
		t.Fatalf("task = %+v err=%s", task, errText(task.Error))
	}
	if len(task.PackageNames) != 2 || task.Version != "" {
		t.Fatalf("task names/version = %+v %q", task.PackageNames, task.Version)
	}
	env.mu.Lock()
	iniFPM := env.files["/etc/php/8.3/fpm/conf.d/99-dougong-redis.ini"]
	iniCLI := env.files["/etc/php/8.3/cli/conf.d/99-dougong-xdebug.ini"]
	env.mu.Unlock()
	if iniFPM != "extension=redis.so\n" || iniCLI != "extension=xdebug.so\n" {
		t.Fatalf("ini files = %q / %q", iniFPM, iniCLI)
	}
	if !strings.Contains(task.OutputTail, "[pkg redis]") || !strings.Contains(task.OutputTail, "[pecl]") {
		t.Fatalf("output tail = %q", task.OutputTail)
	}
	rows := auditRows(t, env.db)
	var foundStart bool
	for _, r := range rows {
		if r.action == AuditActionEnvPackageInstallStarted && strings.Contains(r.detail, `"manager":"pecl"`) &&
			strings.Contains(r.detail, `"packageNames":["redis","xdebug"]`) {
			foundStart = true
		}
	}
	if !foundStart {
		t.Fatalf("audit rows missing pecl install detail: %+v", rows)
	}

	// 批量升级（前置全部已装）。
	up, err := env.svc.PackageUpgradeBatch(ctx, actor, storeenv.EnvPHPFPM, "pecl", []string{"redis", "xdebug"}, "8.3")
	if err != nil {
		t.Fatalf("batch upgrade: %v", err)
	}
	utask := waitPackageTask(t, env.svc, up.TaskID)
	if utask.Status != storeenv.TaskSucceeded || utask.Action != storeenv.ActionUpgrade {
		t.Fatalf("upgrade task = %+v err=%s", utask, errText(utask.Error))
	}
	// 批量升级任一未装 → ENV_012 data.packageName。
	env.run.set("pecl list", recResp{out: "Package Version State\nredis 6.1.0 stable\n"})
	_, err = env.svc.PackageUpgradeBatch(ctx, actor, storeenv.EnvPHPFPM, "pecl", []string{"redis", "xdebug"}, "8.3")
	if ec := wantCode(t, err, "ENV_012"); dataOf(ec)["packageName"] != "xdebug" {
		t.Fatalf("ENV_012 data = %v", dataOf(ec))
	}
	// 批量卸载：先移除 ini 再 pecl uninstall。
	env.run.set("pecl list", recResp{out: "Package Version State\nredis 6.1.0 stable\n"})
	del, err := env.svc.PackageUninstall(ctx, actor, storeenv.EnvPHPFPM, "pecl", []string{"redis"}, "8.3")
	if err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	dtask := waitPackageTask(t, env.svc, del.TaskID)
	if dtask.Status != storeenv.TaskSucceeded {
		t.Fatalf("uninstall task = %+v err=%s", dtask, errText(dtask.Error))
	}
	env.mu.Lock()
	_, stillThere := env.files["/etc/php/8.3/fpm/conf.d/99-dougong-redis.ini"]
	env.mu.Unlock()
	if stillThere {
		t.Fatal("pecl uninstall must remove version-level ini")
	}
}

func TestPackageBatchAndPeclValidation(t *testing.T) {
	ctx := context.Background()
	actor := &authsvc.Identity{Username: "admin"}
	env := newV12Env(t, debianBookwormOSV12, map[string]bool{
		"apt": true, "apt-get": true, "dpkg": true, "pecl": true, "cc": true, "make": true,
	}, peclBaseResp(), nil)
	// 批量上限与空数组 → AUTH_012 field=packageNames。
	if f := fieldOf(wantCode(t, func() error {
		_, err := env.svc.PackageInstallBatch(ctx, actor, storeenv.EnvPHPFPM, "pecl", []string{}, "8.3")
		return err
	}(), "AUTH_012")); f != "packageNames" {
		t.Fatalf("empty field = %s", f)
	}
	many := make([]string, 21)
	for i := range many {
		many[i] = "pkg" + strconv.Itoa(i)
	}
	if f := fieldOf(wantCode(t, func() error {
		_, err := env.svc.PackageInstallBatch(ctx, actor, storeenv.EnvPHPFPM, "pecl", many, "8.3")
		return err
	}(), "AUTH_012")); f != "packageNames" {
		t.Fatalf("over field = %s", f)
	}
	// pecl 包名白名单（首字符非字母 → AUTH_012 field=packageName）。
	_, err := env.svc.PackageInstall(ctx, actor, storeenv.EnvPHPFPM, "pecl", "-evil", "", "8.3")
	if f := fieldOf(wantCode(t, err, "AUTH_012")); f != "packageName" {
		t.Fatalf("pecl name field = %s", f)
	}
	// pecl 仅 php_fpm（node + pecl → AUTH_012 field=manager）。
	_, err = env.svc.PackageInstall(ctx, actor, storeenv.EnvNode, "pecl", "redis", "")
	if f := fieldOf(wantCode(t, err, "AUTH_012")); f != "manager" {
		t.Fatalf("node pecl field = %s", f)
	}
	// RHEL 系 → ENV_016 unsupported_distro。
	rhel := newV12Env(t, "ID=rhel\nVERSION_ID=\"9.4\"\n", map[string]bool{
		"apt": true, "dpkg": true, "pecl": true, "cc": true, "make": true,
	}, peclBaseResp(), nil)
	_, err = rhel.svc.PackageInstall(ctx, actor, storeenv.EnvPHPFPM, "pecl", "redis", "", "8.3")
	if ec := wantCode(t, err, "ENV_016"); dataOf(ec)["reason"] != "unsupported_distro" {
		t.Fatalf("rhel data = %v", dataOf(ec))
	}
	// 缺失构建工具链 → ENV_016 build_tools_missing。
	noCC := newV12Env(t, debianBookwormOSV12, map[string]bool{
		"apt": true, "apt-get": true, "dpkg": true, "pecl": true, "cc": true,
	}, peclBaseResp(), nil)
	_, err = noCC.svc.PackageInstall(ctx, actor, storeenv.EnvPHPFPM, "pecl", "redis", "", "8.3")
	if ec := wantCode(t, err, "ENV_016"); dataOf(ec)["reason"] != "build_tools_missing" {
		t.Fatalf("no make data = %v", dataOf(ec))
	}
	// 所选 PHP 版本未装 → ENV_016 version_not_installed（pecl 同步前置，D-38）。
	_, err = env.svc.PackageInstall(ctx, actor, storeenv.EnvPHPFPM, "pecl", "redis", "", "8.1")
	if ec := wantCode(t, err, "ENV_016"); dataOf(ec)["reason"] != "version_not_installed" || dataOf(ec)["phpVersion"] != "8.1" {
		t.Fatalf("ENV_016 data = %v", dataOf(ec))
	}
}

func TestUpgradeCheckTreeExportDistro(t *testing.T) {
	ctx := context.Background()
	r := &recRun{resp: baseResp()}
	r.set(phpVersionListCmd, recResp{out: "php8.3-fpm|install ok installed|8.3.6\n"})
	r.set(dpkgPhpListCmd, recResp{out: "php8.3-curl|install ok installed|8.3.6\nphp8.3-gd|install ok installed|8.3.6\n"})
	r.set("apt list --upgradable", recResp{out: "php8.3-curl/noble-updates 8.3.6-2 amd64 [upgradable from: 8.3.6]\n"})
	r.set("dpkg-query -W "+dpkgInstalledFmt+" php8.3-curl", recResp{out: "install ok installed 8.3.6\n"})
	r.set("apt-cache depends php8.3-curl", recResp{out: "  Depends: libc6\n  PreDepends: libssl3\n"})
	s, _ := newPkgService(t, r, []string{"php"}, nil)

	up, err := s.PackageUpgradeCheck(ctx, storeenv.EnvPHPFPM, "", "8.3")
	if err != nil {
		t.Fatalf("upgrade check: %v", err)
	}
	if !up.IndexBased || up.Note == nil || len(up.Items) != 2 || up.PHPVersion == nil || *up.PHPVersion != "8.3" {
		t.Fatalf("upgrade check = %+v", up)
	}
	if up.Items[0].PackageName != "php8.3-curl" || up.Items[0].UpgradeAvailable == nil || !*up.Items[0].UpgradeAvailable {
		t.Fatalf("curl item = %+v", up.Items[0])
	}
	if up.Items[1].PackageName != "php8.3-gd" || up.Items[1].UpgradeAvailable == nil || *up.Items[1].UpgradeAvailable {
		t.Fatalf("gd item = %+v", up.Items[1])
	}
	// 依赖树。
	tree, err := s.PackageTree(ctx, storeenv.EnvPHPFPM, "", "php8.3-curl", "8.3")
	if err != nil {
		t.Fatalf("tree: %v", err)
	}
	if tree.Root.Name != "php8.3-curl" || len(tree.Root.Dependencies) != 2 || tree.Note == nil || !strings.Contains(*tree.Note, "一层") {
		t.Fatalf("tree = %+v", tree)
	}
	if _, err := s.PackageTree(ctx, storeenv.EnvPHPFPM, "", "php8.3-nope", "8.3"); wantCode(t, err, "ENV_012") == nil {
		t.Fatal("unreachable")
	}
	if f := fieldOf(wantCode(t, func() error {
		_, err := s.PackageTree(ctx, storeenv.EnvPHPFPM, "", "bad name!", "8.3")
		return err
	}(), "AUTH_012")); f != "packageName" {
		t.Fatalf("tree field = %s", f)
	}
	r.set("apt-cache depends php8.3-curl", recResp{err: errors.New("apt broken")})
	_, err = s.PackageTree(ctx, storeenv.EnvPHPFPM, "", "php8.3-curl", "8.3")
	if ec := wantCode(t, err, "ENV_017"); dataOf(ec)["packageName"] != "php8.3-curl" {
		t.Fatalf("ENV_017 data = %v", dataOf(ec))
	}

	// CSV 导出（复用清单查询；按包名升序；写审计 env_package_exported）。
	actor := &authsvc.Identity{UserID: 1, Username: "admin", Role: "admin"}
	res, err := s.PackageExport(ctx, actor, storeenv.EnvPHPFPM, "", "8.3")
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	csvText := string(res.Content)
	if !strings.HasPrefix(csvText, "envType,manager,packageName,version\n") ||
		!strings.Contains(csvText, "php_fpm,distro,php8.3-curl,8.3.6") ||
		strings.Index(csvText, "php8.3-curl") > strings.Index(csvText, "php8.3-gd") {
		t.Fatalf("csv = %q", csvText)
	}
	if !strings.HasPrefix(res.Filename, "dougong-packages-php_fpm-distro-") || !strings.HasSuffix(res.Filename, ".csv") {
		t.Fatalf("filename = %s", res.Filename)
	}
}

func TestConfigHistoryRecordListContentTrim(t *testing.T) {
	ctx := context.Background()
	files := map[string]string{
		"/etc/nginx/nginx.conf": "user www-data;\nworker_processes auto;\nevents {\n    worker_connections 768;\n}\nhttp {\n    gzip off;\n}\n",
	}
	var mu sync.Mutex
	cfs := &ConfigFS{
		Exists: func(p string) bool {
			mu.Lock()
			defer mu.Unlock()
			_, ok := files[p]
			return ok
		},
		ReadFile: func(p string) ([]byte, error) {
			mu.Lock()
			defer mu.Unlock()
			return []byte(files[p]), nil
		},
		WriteFile: func(p string, b []byte, _ fs.FileMode) error {
			mu.Lock()
			defer mu.Unlock()
			files[p] = string(b)
			return nil
		},
		Glob:     func(string) ([]string, error) { return nil, nil },
		LookPath: func(name string) (string, error) { return "/usr/sbin/" + name, nil },
		Run:      func(_ context.Context, name string, args []string) (string, error) { return "ok", nil },
	}
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	run := fakeDpkg(map[string]string{"nginx": "install ok installed 1.24.0-1"})
	svc := New(envpack.NewGatewayWithRunners(func(string) (string, error) { return "/usr/bin/apt", nil }, run),
		sysd.NewGateway(0), storeenv.New(db), Options{ConfigFS: cfs})
	svc.clock = func() time.Time { return time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC) }
	actor := &authsvc.Identity{UserID: 1, Username: "admin", Role: "admin"}

	saved, err := svc.ConfigFileSave(ctx, actor, storeenv.EnvNginx, "main", "user www-data;\nworker_processes 4;\n")
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if !saved.HistoryRecorded {
		t.Fatal("historyRecorded should be true")
	}
	// 常用设置保存（source=settings）。
	if _, err := svc.SettingsSave(ctx, actor, storeenv.EnvNginx, map[string]string{"worker_processes": "8"}); err != nil {
		t.Fatalf("settings save: %v", err)
	}
	list, err := svc.ConfigHistoryList(ctx, storeenv.EnvNginx, "main", "")
	if err != nil {
		t.Fatalf("history list: %v", err)
	}
	if list.Total != 2 || list.Items[0].Source != "settings" || list.Items[1].Source != "config_file" {
		t.Fatalf("history list = %+v", list)
	}
	if len(list.Items[0].Sha256) != 64 || list.Items[0].SavedBy != "admin" || list.Items[0].SizeBytes <= 0 {
		t.Fatalf("meta = %+v", list.Items[0])
	}
	// 单版本内容（第一份=config_file 提交内容）。
	first := list.Items[1]
	content, err := svc.ConfigHistoryContent(ctx, storeenv.EnvNginx, "main", "", first.ID)
	if err != nil {
		t.Fatalf("history content: %v", err)
	}
	if !strings.Contains(content.Content, "worker_processes 4;") || content.HistoryID != first.ID {
		t.Fatalf("content = %+v", content)
	}
	// 不存在/跨文件 → ENV_019；未知文件 → ENV_007；非 php_fpm 带 phpVersion → AUTH_012。
	_, err = svc.ConfigHistoryContent(ctx, storeenv.EnvNginx, "main", "", 9999)
	if ec := wantCode(t, err, "ENV_019"); dataOf(ec)["historyId"].(int64) != 9999 {
		t.Fatalf("ENV_019 data = %v", dataOf(ec))
	}
	if _, err := svc.ConfigHistoryList(ctx, storeenv.EnvNginx, "nope", ""); wantCode(t, err, "ENV_007") == nil {
		t.Fatal("unreachable")
	}
	if f := fieldOf(wantCode(t, func() error {
		_, err := svc.ConfigHistoryList(ctx, storeenv.EnvNginx, "main", "8.3")
		return err
	}(), "AUTH_012")); f != "phpVersion" {
		t.Fatalf("phpVersion field = %s", f)
	}
	// 裁剪：连续保存 22 次后仅保留最近 20 份。
	for i := 0; i < 22; i++ {
		if _, err := svc.ConfigFileSave(ctx, actor, storeenv.EnvNginx, "main", "worker_processes "+strconv.Itoa(i)+";\n"); err != nil {
			t.Fatalf("save %d: %v", i, err)
		}
	}
	list, err = svc.ConfigHistoryList(ctx, storeenv.EnvNginx, "main", "")
	if err != nil || list.Total != ConfigHistoryKeep {
		t.Fatalf("trimmed total = %d err=%v", list.Total, err)
	}
	// 快照事务失败不回滚已落盘文件，historyRecorded=false。
	closedDB, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Migrate(ctx, closedDB); err != nil {
		t.Fatal(err)
	}
	svc2 := New(envpack.NewGatewayWithRunners(func(string) (string, error) { return "/usr/bin/apt", nil }, run),
		sysd.NewGateway(0), storeenv.New(closedDB), Options{ConfigFS: cfs})
	_ = closedDB.Close()
	saved2, err2 := svc2.ConfigFileSave(ctx, actor, storeenv.EnvNginx, "main", "worker_processes 2;\n")
	if err2 != nil {
		t.Fatalf("save with snapshot failure must still succeed: %v", err2)
	}
	if saved2.HistoryRecorded {
		t.Fatal("historyRecorded should be false when snapshot tx fails")
	}
	mu.Lock()
	got := files["/etc/nginx/nginx.conf"]
	mu.Unlock()
	if !strings.Contains(got, "worker_processes 2;") {
		t.Fatalf("file not saved despite snapshot failure: %q", got)
	}
}
