package envpack

// v1.9 包与扩展管理（packages.go）单测：命令形态字面量断言（R-08）、各通道
// 输出解析分支、环境注入、npm 源元数据解析——全部经注入面伪化，零实况依赖
// （输出样本取自本机 WSL 隔离目录实测：bun 1.4.3 / pnpm 12.14.0）。

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
)

// pkgExit 带退出码的命令错误替身。
type pkgExit struct{ code int }

func (e *pkgExit) Error() string { return "exit status " + strconv.Itoa(e.code) }
func (e *pkgExit) ExitCode() int { return e.code }

// pkgRun 按「命令 + 参数」预置输出的伪执行器，并记录每次调用。
type pkgRun struct {
	calls []pkgCall
	resp  map[string]pkgResp
}

type pkgCall struct {
	env  map[string]string
	name string
	args []string
}

type pkgResp struct {
	out string
	err error
}

func (f *pkgRun) run(_ context.Context, env map[string]string, name string, args []string) (string, error) {
	f.calls = append(f.calls, pkgCall{env: env, name: name, args: args})
	key := name + " " + strings.Join(args, " ")
	r, ok := f.resp[key]
	if !ok {
		return "", errors.New("pkgRun: unexpected call: " + key)
	}
	return r.out, r.err
}

func newPkgGateway(run *pkgRun, vio *VendorIO) *Gateway {
	if vio == nil {
		vio = &VendorIO{}
	}
	if vio.ReadFile == nil {
		vio.ReadFile = func(string) ([]byte, error) { return nil, errors.New("not found") }
	}
	return NewGatewayWithVendorIO(func(string) (string, error) { return "/usr/bin/found", nil }, run.run, vio)
}

func TestPostgresInitDBArgv(t *testing.T) {
	run := &pkgRun{resp: map[string]pkgResp{"postgresql-setup --initdb": {}}}
	if _, err := newPkgGateway(run, nil).PostgresInitDB(context.Background()); err != nil {
		t.Fatal(err)
	}
	got := run.last()
	if got.name != "postgresql-setup" || strings.Join(got.args, " ") != "--initdb" {
		t.Fatalf("argv = %s %v", got.name, got.args)
	}
}

func (f *pkgRun) last() pkgCall {
	if len(f.calls) == 0 {
		return pkgCall{}
	}
	return f.calls[len(f.calls)-1]
}

const dpkgPhpFormat = "-f=${Package}|${Status}|${Version}\\n"

// dpkg-query 通配查询输出（含「已知未装」「已卸载留配置」「保留版本」三态）——
// 只能留下已装两态。
const dpkgPhpSample = `php8.3-cli|install ok installed|8.3.6-0ubuntu0.24.04.1
php-curl|install ok installed|2:8.3+93ubuntu2
php8.3-curl|install ok installed|8.3.6-0ubuntu0.24.04.1
php-redis|unknown ok not-installed|
php-bcmath|deinstall ok config-files|8.3.6
php8.3-fpm|hold ok installed|8.3.6
`

func TestListInstalledPhpPackagesApt(t *testing.T) {
	run := &pkgRun{resp: map[string]pkgResp{
		"dpkg-query -W " + dpkgPhpFormat + " php-*": {out: dpkgPhpSample},
	}}
	g := newPkgGateway(run, nil)
	got, err := g.ListInstalledPhpPackages(context.Background(), "apt")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	// 命令形态：字面量参数数组 + LC_ALL=C 注入（不进 argv）。
	c := run.last()
	if c.name != "dpkg-query" || strings.Join(c.args, " ") != "-W "+dpkgPhpFormat+" php-*" || c.env["LC_ALL"] != "C" {
		t.Fatalf("argv = %s %v env=%v", c.name, c.args, c.env)
	}
	want := []PkgEntry{
		{"php-curl", "2:8.3+93ubuntu2"}, {"php8.3-cli", "8.3.6-0ubuntu0.24.04.1"},
		{"php8.3-curl", "8.3.6-0ubuntu0.24.04.1"}, {"php8.3-fpm", "8.3.6"},
	}
	if len(got) != len(want) {
		t.Fatalf("entries = %+v, want %d 条（仅已装两态）", got, len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("entries[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestListInstalledPhpPackagesRpmAndEmpty(t *testing.T) {
	ctx := context.Background()
	run := &pkgRun{resp: map[string]pkgResp{
		"rpm -qa --qf %{NAME} %{VERSION}-%{RELEASE}\\n php-*": {out: "php-mysqlnd 8.3.6-1.el9\nphp-fpm 8.3.6-1.el9\n"},
	}}
	g := newPkgGateway(run, nil)
	got, err := g.ListInstalledPhpPackages(ctx, "dnf")
	if err != nil || len(got) != 2 || got[0] != (PkgEntry{"php-fpm", "8.3.6-1.el9"}) {
		t.Fatalf("rpm entries = %+v err=%v", got, err)
	}
	if c := run.last(); c.env["LC_ALL"] != "C" || c.args[0] != "-qa" {
		t.Fatalf("rpm argv = %v env=%v", c.args, c.env)
	}
	// 包数据库里没有任何 php-* 条目：dpkg-query 非 0 但属「未装」语义=空清单。
	run = &pkgRun{resp: map[string]pkgResp{
		"dpkg-query -W " + dpkgPhpFormat + " php-*": {out: "dpkg-query: no packages found matching php-*", err: &pkgExit{1}},
	}}
	if got, err := newPkgGateway(run, nil).ListInstalledPhpPackages(ctx, "apt"); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("apt 空清单 = %+v err=%v, want []", got, err)
	}
	// rpm 对无命中模式：退出码 1 且无输出=空清单；有输出的非 0 退出才是错误。
	run = &pkgRun{resp: map[string]pkgResp{
		"rpm -qa --qf %{NAME} %{VERSION}-%{RELEASE}\\n php-*": {err: &pkgExit{1}},
	}}
	if got, err := newPkgGateway(run, nil).ListInstalledPhpPackages(ctx, "yum"); err != nil || len(got) != 0 {
		t.Fatalf("rpm 空清单 = %+v err=%v", got, err)
	}
	run = &pkgRun{resp: map[string]pkgResp{
		"rpm -qa --qf %{NAME} %{VERSION}-%{RELEASE}\\n php-*": {out: "error: rpmdb open failed", err: &pkgExit{1}},
	}}
	if _, err := newPkgGateway(run, nil).ListInstalledPhpPackages(ctx, "yum"); err == nil {
		t.Fatal("rpm 真错误应如实返回")
	}
	// 通道不可用。
	if _, err := newPkgGateway(&pkgRun{}, nil).ListInstalledPhpPackages(ctx, ""); err == nil {
		t.Fatal("family 为空应报通道不可用")
	}
}

func TestPhpLoadedModules(t *testing.T) {
	ctx := context.Background()
	run := &pkgRun{resp: map[string]pkgResp{
		"php -m": {out: "[PHP Modules]\nCore\n\nctype\ncurl\nJSON\n[Zend Modules]\n"},
	}}
	g := newPkgGateway(run, nil)
	g.lookPath = func(string) (string, error) { return "", errors.New("not found") }
	if _, err := g.PhpLoadedModules(ctx); err == nil {
		t.Fatal("php CLI 缺席应如实报错（调用方 loadedExtensions=null）")
	}
	g.lookPath = func(string) (string, error) { return "/usr/bin/php", nil }
	got, err := g.PhpLoadedModules(ctx)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if strings.Join(got, ",") != "core,ctype,curl,json" {
		t.Fatalf("modules = %v, want 小写归一且剔除段标题与空行", got)
	}
}

func TestExternallyManagedPython(t *testing.T) {
	ctx := context.Background()
	stdlib := map[string][]byte{"/usr/lib/python3.12/EXTERNALLY-MANAGED": []byte("[externally-managed]")}
	run := &pkgRun{resp: map[string]pkgResp{
		`python3 -c import sysconfig; print(sysconfig.get_path("stdlib"))`: {out: "/usr/lib/python3.12\n"},
	}}
	vio := &VendorIO{ReadFile: func(p string) ([]byte, error) {
		if b, ok := stdlib[p]; ok {
			return b, nil
		}
		return nil, errors.New("not found")
	}}
	g := newPkgGateway(run, vio)
	if !g.ExternallyManagedPython(ctx) {
		t.Fatal("标记存在于 python3 自报的标准库目录，应为 true")
	}
	delete(stdlib, "/usr/lib/python3.12/EXTERNALLY-MANAGED")
	if g.ExternallyManagedPython(ctx) {
		t.Fatal("标记不存在应为 false")
	}
	// 自报目录换成 /usr/lib64 布局（RHEL 系）同样以自报目录为准。
	stdlib["/usr/lib64/python3.9/EXTERNALLY-MANAGED"] = []byte("x")
	run.resp[`python3 -c import sysconfig; print(sysconfig.get_path("stdlib"))`] =
		pkgResp{out: "/usr/lib64/python3.9\n"}
	if !g.ExternallyManagedPython(ctx) {
		t.Fatal("/usr/lib64 布局下标记存在，应为 true（不写死 glob）")
	}
	// 命令失败=false（不附加 --break-system-packages）。
	run.resp[`python3 -c import sysconfig; print(sysconfig.get_path("stdlib"))`] =
		pkgResp{err: &pkgExit{1}}
	if g.ExternallyManagedPython(ctx) {
		t.Fatal("探测命令失败应为 false")
	}
}

const pipListSample = `WARNING: Ignoring invalid distribution -
[{"name": "Flask", "version": "3.0.0"}, {"name": "pip", "version": "24.0"}, {"name": "", "version": "x"}]
`

func TestPipList(t *testing.T) {
	ctx := context.Background()
	run := &pkgRun{resp: map[string]pkgResp{
		"python3 -m pip list --format=json --disable-pip-version-check": {out: pipListSample},
	}}
	got, err := newPkgGateway(run, nil).PipList(ctx)
	if err != nil || len(got) != 2 || got[0] != (PkgEntry{"Flask", "3.0.0"}) {
		t.Fatalf("pip list = %+v err=%v（剥离前置警告行）", got, err)
	}
	// 非 0 退出但输出可解析：条目带回 + ListNote 注记。
	run.resp["python3 -m pip list --format=json --disable-pip-version-check"] =
		pkgResp{out: pipListSample, err: &pkgExit{1}}
	got, err = newPkgGateway(run, nil).PipList(ctx)
	var ln *ListNote
	if !errors.As(err, &ln) || len(got) != 2 || ln.Note == "" {
		t.Fatalf("degraded = %+v err=%v, want 条目 + ListNote", got, err)
	}
	// 命令失败且输出不可解析：返回命令错误（失败原因比解析结论更有信息量）。
	run.resp["python3 -m pip list --format=json --disable-pip-version-check"] =
		pkgResp{out: "some error", err: &pkgExit{1}}
	if _, err := newPkgGateway(run, nil).PipList(ctx); err == nil || errors.Is(err, ErrListUnparsed) {
		t.Fatalf("失败且不可解析应返回命令错误，实际 %v", err)
	}
}

func TestPipCommands(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name string
		call func(g *Gateway) (string, error)
		want string
	}{
		{"install", func(g *Gateway) (string, error) { return g.PipInstall(ctx, "flask", false, false) },
			"python3 -m pip install flask"},
		{"install upgrade", func(g *Gateway) (string, error) { return g.PipInstall(ctx, "flask", true, false) },
			"python3 -m pip install -U flask"},
		{"install break-system", func(g *Gateway) (string, error) { return g.PipInstall(ctx, "flask", false, true) },
			"python3 -m pip install flask --break-system-packages"},
		{"install version", func(g *Gateway) (string, error) {
			return g.PipInstallVersion(ctx, "flask", "2.3.0", true)
		}, "python3 -m pip install flask==2.3.0 --break-system-packages"},
		{"uninstall", func(g *Gateway) (string, error) { return g.PipUninstall(ctx, "flask", true) },
			"python3 -m pip uninstall -y flask --break-system-packages"},
	} {
		run := &pkgRun{}
		g := newPkgGateway(run, nil)
		_, _ = tc.call(g) // 伪执行器未命中会返回错误；此处只断言命令形态
		if len(run.calls) == 0 {
			t.Fatalf("%s: 未执行命令", tc.name)
		}
		if got := run.last().name + " " + strings.Join(run.last().args, " "); got != tc.want {
			t.Fatalf("%s: argv = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestPipListVersions(t *testing.T) {
	ctx := context.Background()
	key := "python3 -m pip index versions flask --disable-pip-version-check"
	run := &pkgRun{resp: map[string]pkgResp{key: {out: "flask (3.0.3)\nAvailable versions: 3.0.2, 3.0.1, 2.3.3\n"}}}
	got, err := newPkgGateway(run, nil).PipListVersions(ctx, "flask")
	if err != nil || strings.Join(got, ",") != "3.0.3,3.0.2,3.0.1,2.3.3" {
		t.Fatalf("versions = %v err=%v, want 新→旧（首行最新版 + Available 行）", got, err)
	}
	// 源里没有该包与源不可达同为非 0 退出——错误携带输出尾行如实上抛。
	run.resp[key] = pkgResp{out: "ERROR: No matching distribution found for flask", err: &pkgExit{1}}
	_, err = newPkgGateway(run, nil).PipListVersions(ctx, "flask")
	if err == nil || !strings.Contains(err.Error(), "No matching distribution found") {
		t.Fatalf("err = %v, want 携带输出尾行", err)
	}
	// 退出 0 但输出形态不识别 → ErrListUnparsed。
	run.resp[key] = pkgResp{out: "nothing recognizable"}
	if _, err := newPkgGateway(run, nil).PipListVersions(ctx, "flask"); !errors.Is(err, ErrListUnparsed) {
		t.Fatalf("不可解析应为 ErrListUnparsed，实际 %v", err)
	}
}

const npmListSample = `{
  "path": "/usr/lib/node_modules",
  "dependencies": {
    "pm2": {"version": "5.4.2"},
    "npm": {"version": "11.4.2"},
    "corepack": {"version": "0.32.0"},
    "broken": {"missing": true, "required": {"version": "1.0.0"}},
    "noversion": {}
  }
}
`

func TestNpmListAndCommands(t *testing.T) {
	ctx := context.Background()
	key := "npm ls -g --depth=0 --json"
	run := &pkgRun{resp: map[string]pkgResp{key: {out: npmListSample}}}
	got, err := newPkgGateway(run, nil).NpmListGlobal(ctx)
	if err != nil || len(got) != 3 || got[0] != (PkgEntry{"corepack", "0.32.0"}) || got[2] != (PkgEntry{"pm2", "5.4.2"}) {
		t.Fatalf("npm list = %+v err=%v, want 3 条（missing 与缺版本条不算已装）", got, err)
	}
	// 非 0 退出但输出可解析：条目 + ListNote（npm ls 对缺失依赖树会非 0 退出）。
	run.resp[key] = pkgResp{out: npmListSample, err: &pkgExit{1}}
	if _, err := newPkgGateway(run, nil).NpmListGlobal(ctx); err == nil {
		t.Fatal("非 0 退出应带回 ListNote")
	} else {
		var ln *ListNote
		if !errors.As(err, &ln) || len(ln.Entries) != 3 {
			t.Fatalf("err = %v, want ListNote 携带条目", err)
		}
	}
	run.resp[key] = pkgResp{out: "npm error code ELIFECYCLE", err: &pkgExit{1}}
	if _, err := newPkgGateway(run, nil).NpmListGlobal(ctx); err == nil || errors.Is(err, ErrListUnparsed) {
		t.Fatalf("失败且不可解析应返回命令错误，实际 %v", err)
	}

	run = &pkgRun{resp: map[string]pkgResp{"npm uninstall -g pm2": {}}}
	if _, err := newPkgGateway(run, nil).NpmUninstallGlobal(ctx, "pm2"); err != nil {
		t.Fatal(err)
	}
	if got := run.last().name + " " + strings.Join(run.last().args, " "); got != "npm uninstall -g pm2" {
		t.Fatalf("uninstall argv = %q", got)
	}
	// 指定版本：其余参数同 NpmInstallGlobal（含 --registry 镜像）。
	run = &pkgRun{resp: map[string]pkgResp{"npm install -g typescript@5.6.3 --no-audit --no-fund --registry https://mirror.example/npm": {}}}
	g := newPkgGateway(run, nil)
	g.SetNpmRegistry("https://mirror.example/npm")
	if _, err := g.NpmInstallGlobalVersion(ctx, "typescript", "5.6.3"); err != nil {
		t.Fatal(err)
	}
}

// bun pm ls -g 实测输出（bun 1.4.3，--json 输出相同文本）。
const bunListSample = `/home/u/.bun/install/global node_modules (3 installed)
│── @eslint/js@10.0.1
│── is-odd@3.0.1
`

func TestBunList(t *testing.T) {
	ctx := context.Background()
	key := "bun pm ls -g"
	run := &pkgRun{resp: map[string]pkgResp{key: {out: bunListSample}}}
	got, err := newPkgGateway(run, nil).BunListGlobal(ctx)
	if err != nil || len(got) != 2 || got[0] != (PkgEntry{"@eslint/js", "10.0.1"}) || got[1] != (PkgEntry{"is-odd", "3.0.1"}) {
		t.Fatalf("bun list = %+v err=%v, want scoped 包按最后一个 @ 切分", got, err)
	}
	// 全局目录为空：退出码 1 且报 No package.json was found——按空清单处理。
	run.resp[key] = pkgResp{out: "error: No package.json was found for directory \"/root/.bun/install/global\"\nnote: Run \"bun init\" to initialize a project", err: &pkgExit{1}}
	if got, err := newPkgGateway(run, nil).BunListGlobal(ctx); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("空目录 = %+v err=%v, want 空清单非错误", got, err)
	}
	// 其余非 0 退出=命令错误。
	run.resp[key] = pkgResp{out: "error: something else", err: &pkgExit{1}}
	if _, err := newPkgGateway(run, nil).BunListGlobal(ctx); err == nil {
		t.Fatal("bun 其它失败应如实报错")
	}
	// 格式漂移（行不识别）→ ErrListUnparsed，调用方空清单 + note 不虚构。
	run.resp[key] = pkgResp{out: "some future format v9\nfoo\n"}
	if _, err := newPkgGateway(run, nil).BunListGlobal(ctx); !errors.Is(err, ErrListUnparsed) {
		t.Fatalf("格式不识别应为 ErrListUnparsed，实际 %v", err)
	}
}

func TestBunCommandsAndHomeInjection(t *testing.T) {
	ctx := context.Background()
	run := &pkgRun{resp: map[string]pkgResp{
		"bun add -g is-odd": {}, "bun add -g is-odd@3.0.0": {}, "bun remove -g is-odd": {},
	}}
	env := map[string]string{"HOME": "/root"}
	g := newPkgGateway(run, &VendorIO{Getenv: func(k string) string { return env[k] }})
	if _, err := g.BunInstallGlobal(ctx, "is-odd"); err != nil {
		t.Fatal(err)
	}
	if run.last().env != nil {
		t.Fatalf("HOME 已有则不注入，实际 env=%v", run.last().env)
	}
	if _, err := g.BunInstallGlobalVersion(ctx, "is-odd", "3.0.0"); err != nil {
		t.Fatal(err)
	}
	if got := run.last().name + " " + strings.Join(run.last().args, " "); got != "bun add -g is-odd@3.0.0" {
		t.Fatalf("version argv = %q", got)
	}
	if _, err := g.BunUninstallGlobal(ctx, "is-odd"); err != nil {
		t.Fatal(err)
	}
	if got := run.last().name + " " + strings.Join(run.last().args, " "); got != "bun remove -g is-odd" {
		t.Fatalf("remove argv = %q", got)
	}
	// 服务环境缺 HOME（systemd 系统服务可能不设）：回退口令库主目录并注入。
	delete(env, "HOME")
	g.userHome = func() string { return "/root" }
	if _, err := g.BunInstallGlobal(ctx, "is-odd"); err != nil {
		t.Fatal(err)
	}
	if run.last().env["HOME"] != "/root" {
		t.Fatalf("缺 HOME 应注入回退主目录，实际 env=%v", run.last().env)
	}
	// 命令目录（D-32④：任务输出告知用）。
	if dir, err := g.GlobalCommandDir(ctx, "bun"); err != nil || dir != "/root/.bun/bin" {
		t.Fatalf("bun 命令目录 = %q err=%v", dir, err)
	}
}

// pnpm list -g --depth=0 --json 实测输出（pnpm 12.14.0）：数组，依赖在首项。
const pnpmListSample = `[
  {
    "path": "/root/.local/share/pnpm/global/v11",
    "private": true,
    "dependencies": {
      "is-odd": {"from": "is-odd", "version": "3.0.1"},
      "@scope/pkg": {"version": "1.0.0"}
    }
  }
]
`

func TestPnpmListAndEnvInjection(t *testing.T) {
	ctx := context.Background()
	key := "pnpm list -g --depth=0 --json"
	run := &pkgRun{resp: map[string]pkgResp{key: {out: pnpmListSample}}}
	env := map[string]string{"HOME": "/root", "PATH": "/usr/bin:/bin"} // PNPM_HOME 未设置
	g := newPkgGateway(run, &VendorIO{Getenv: func(k string) string { return env[k] }})
	got, err := g.PnpmListGlobal(ctx)
	if err != nil || len(got) != 2 || got[1] != (PkgEntry{"is-odd", "3.0.1"}) {
		t.Fatalf("pnpm list = %+v err=%v, want 数组首项 dependencies", got, err)
	}
	// 默认全局目录 = <HOME>/.local/share/pnpm；PATH 前置其 bin 子目录。
	if e := run.last().env; e["PNPM_HOME"] != "/root/.local/share/pnpm" ||
		e["PATH"] != "/root/.local/share/pnpm/bin:/usr/bin:/bin" {
		t.Fatalf("pnpm env = %v", e)
	}
	// 服务环境已设置 PNPM_HOME：原样使用。
	env["PNPM_HOME"] = "/opt/pnpm/"
	if _, err := g.PnpmListGlobal(ctx); err != nil {
		t.Fatal(err)
	}
	if e := run.last().env; e["PNPM_HOME"] != "/opt/pnpm/" || !strings.HasPrefix(e["PATH"], "/opt/pnpm/bin:") {
		t.Fatalf("已有 PNPM_HOME 应原样使用，实际 env=%v", e)
	}
	// PnpmGlobalEnv 对外形态：K=V 列表。
	kv, err := g.PnpmGlobalEnv(ctx)
	if err != nil || strings.Join(kv, ";") != "PNPM_HOME=/opt/pnpm/;PATH=/opt/pnpm/bin:/usr/bin:/bin" {
		t.Fatalf("PnpmGlobalEnv = %v err=%v", kv, err)
	}
	// 增删命令同样注入。
	run.resp["pnpm add -g is-odd"] = pkgResp{}
	run.resp["pnpm add -g is-odd@3.0.0"] = pkgResp{}
	run.resp["pnpm remove -g is-odd"] = pkgResp{}
	for name, call := range map[string]func() (string, error){
		"add":        func() (string, error) { return g.PnpmInstallGlobal(ctx, "is-odd") },
		"addVersion": func() (string, error) { return g.PnpmInstallGlobalVersion(ctx, "is-odd", "3.0.0") },
		"remove":     func() (string, error) { return g.PnpmUninstallGlobal(ctx, "is-odd") },
	} {
		if _, err := call(); err != nil {
			t.Fatalf("%s: %v（伪执行器未命中=命令形态变了）", name, err)
		}
		if run.last().env["PNPM_HOME"] != "/opt/pnpm/" {
			t.Fatalf("%s 未注入 PNPM_HOME", name)
		}
	}
	// 空目录：dependencies 为空对象。
	run.resp[key] = pkgResp{out: "[\n  {\n    \"path\": \"/x/global/v11\",\n    \"private\": true,\n    \"dependencies\": {}\n  }\n]\n"}
	if got, err := g.PnpmListGlobal(ctx); err != nil || len(got) != 0 {
		t.Fatalf("空目录 = %+v err=%v", got, err)
	}
}

func TestPnpmHomeUnresolved(t *testing.T) {
	ctx := context.Background()
	g := newPkgGateway(&pkgRun{}, &VendorIO{
		Getenv:   func(string) string { return "" },
		UserHome: func() string { return "" },
	})
	if _, err := g.PnpmListGlobal(ctx); !errors.Is(err, ErrPnpmHomeUnresolved) {
		t.Fatalf("PNPM_HOME 与 HOME 都取不到应为 ErrPnpmHomeUnresolved，实际 %v", err)
	}
	if _, err := g.PnpmInstallGlobal(ctx, "x"); !errors.Is(err, ErrPnpmHomeUnresolved) {
		t.Fatalf("add 同样拒绝，实际 %v", err)
	}
	// HOME 缺失时回退口令库主目录。
	g.userHome = func() string { return "/var/lib/dougong-home" }
	kv, err := g.PnpmGlobalEnv(ctx)
	if err != nil || kv[0] != "PNPM_HOME=/var/lib/dougong-home/.local/share/pnpm" {
		t.Fatalf("回退主目录 = %v err=%v", kv, err)
	}
	if dir, err := g.GlobalCommandDir(ctx, "pnpm"); err != nil ||
		dir != "/var/lib/dougong-home/.local/share/pnpm/bin" {
		t.Fatalf("pnpm 命令目录 = %q err=%v", dir, err)
	}
	if dir, err := g.GlobalCommandDir(ctx, "npm"); err != nil || dir != "" {
		t.Fatalf("npm 无命令目录注记 = %q err=%v", dir, err)
	}
}

func TestProbeManagerVersion(t *testing.T) {
	ctx := context.Background()
	run := &pkgRun{resp: map[string]pkgResp{
		"pnpm --version": {out: "12.14.0\n"},
		"npm --version":  {out: "11.4.2\n"},
		"bun --version":  {err: &pkgExit{1}},
	}}
	g := newPkgGateway(run, nil)
	if v, ok := g.ProbeManagerVersion(ctx, "pnpm"); !ok || v != "12.14.0" {
		t.Fatalf("pnpm = %q %v", v, ok)
	}
	if v, ok := g.ProbeManagerVersion(ctx, "bun"); ok || v != "" {
		t.Fatalf("--version 失败应为不可用，实际 %q %v", v, ok)
	}
	// 二进制缺席=false 非错误。
	g.lookPath = func(n string) (string, error) { return "", errors.New("not found: " + n) }
	if v, ok := g.ProbeManagerVersion(ctx, "npm"); ok || v != "" {
		t.Fatalf("缺席应为不可用，实际 %q %v", v, ok)
	}
	if len(run.calls) != 2 { // 缺席后不应再执行 --version
		t.Fatalf("calls = %d, want 2", len(run.calls))
	}
}

func TestInstallOnlyUpgradeArgv(t *testing.T) {
	ctx := context.Background()
	for family, want := range map[string]string{
		"apt": "apt-get -y -o Dpkg::Options::=--force-confdef -o Dpkg::Options::=--force-confold install --only-upgrade php8.3-curl",
		"dnf": "dnf update -y php8.3-curl",
		"yum": "yum update -y php8.3-curl",
	} {
		run := &pkgRun{}
		newPkgGateway(run, nil).InstallOnlyUpgrade(ctx, family, "php8.3-curl")
		if got := run.last().name + " " + strings.Join(run.last().args, " "); got != want {
			t.Fatalf("%s argv = %q, want %q", family, got, want)
		}
		if family == "apt" && run.last().env["DEBIAN_FRONTEND"] != "noninteractive" {
			t.Fatalf("apt 无人值守三保险缺 DEBIAN_FRONTEND：%v", run.last().env)
		}
	}
	if _, err := newPkgGateway(&pkgRun{}, nil).InstallOnlyUpgrade(ctx, "", "x"); err == nil {
		t.Fatal("通道不可用应报错")
	}
}

const registryDoc = `{
  "dist-tags": {"latest": "2.0.0", "next": "3.0.0-beta.1"},
  "versions": {
    "1.0.0": {"name": "x"},
    "1.10.0": {"name": "x"},
    "2.0.0": {"name": "x"},
    "2.0.0-beta.1": {"name": "x"},
    "2.0.0-beta.2": {"name": "x"},
    "2.0.0-beta.11": {"name": "x"},
    "3.0.0-beta.1": {"name": "x"},
    "1.0.0+build.1": {"name": "x"},
    "not-semver": {"name": "x"}
  }
}`

func TestNpmRegistryVersions(t *testing.T) {
	ctx := context.Background()
	var gotURL []string
	vio := &VendorIO{RegistryGet: func(_ context.Context, url string) ([]byte, error) {
		gotURL = append(gotURL, url)
		return []byte(registryDoc), nil
	}}
	g := newPkgGateway(&pkgRun{}, vio)
	g.SetNpmRegistry("https://mirror.example/npm/")
	got, err := g.NpmRegistryVersions(ctx, "@scope/pkg")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	// URL：源地址去尾斜杠；scoped 包的 / 转 %2f。
	if len(gotURL) != 1 || gotURL[0] != "https://mirror.example/npm/@scope%2fpkg" {
		t.Fatalf("url = %v", gotURL)
	}
	want := []string{"1.0.0", "1.0.0+build.1", "1.10.0", "2.0.0-beta.1", "2.0.0-beta.2",
		"2.0.0-beta.11", "2.0.0", "3.0.0-beta.1", "not-semver"}
	if strings.Join(got.Versions, ",") != strings.Join(want, ",") {
		t.Fatalf("versions = %v\nwant 升序（semver 序，预发布先于正式版，非 semver 排末尾）\n%v", got.Versions, want)
	}
	if got.Latest != "2.0.0" {
		t.Fatalf("latest = %q, want dist-tags.latest", got.Latest)
	}
	// 源未配置=官方源。
	g.npmRegistry = ""
	if _, err := g.NpmRegistryVersions(ctx, "typescript"); err != nil {
		t.Fatal(err)
	}
	if gotURL[len(gotURL)-1] != "https://registry.npmjs.org/typescript" {
		t.Fatalf("默认源 url = %q", gotURL[len(gotURL)-1])
	}
	// 404=源里没有这个包；其它非 2xx=查询失败。
	g.registryGet = func(context.Context, string) ([]byte, error) { return nil, &HTTPStatusError{Code: 404} }
	if _, err := g.NpmRegistryVersions(ctx, "nope"); !errors.Is(err, ErrPackageNotFound) {
		t.Fatalf("404 应为 ErrPackageNotFound，实际 %v", err)
	}
	g.registryGet = func(context.Context, string) ([]byte, error) { return nil, &HTTPStatusError{Code: 503} }
	if _, err := g.NpmRegistryVersions(ctx, "x"); err == nil || errors.Is(err, ErrPackageNotFound) {
		t.Fatalf("503 应为普通错误，实际 %v", err)
	}
	// dist-tags.latest 不在 versions 里时取最高的合法 semver；文档损坏如实报错。
	if r, err := parseNpmRegistry([]byte(`{"versions":{"1.0.0":{},"2.0.0":{},"bad-x":{}}}`)); err != nil || r.Latest != "2.0.0" {
		t.Fatalf("latest 回退 = %+v err=%v", r, err)
	}
	if _, err := parseNpmRegistry([]byte(`<html>`)); err == nil {
		t.Fatal("非 JSON 文档应报错")
	}
}

func TestCompareSemver(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want int
		ok   bool
	}{
		{"1.2.3", "1.2.3", 0, true},
		{"1.10.0", "1.9.9", 1, true},
		{"1.0.0", "1.0.0-rc.1", 1, true}, // 无预发布 > 有预发布
		{"2.0.0-beta.2", "2.0.0-beta.11", -1, true},
		{"2.0.0-beta.1", "2.0.0-alpha.9", 1, true},
		{"1.0.0-alpha", "1.0.0-alpha.1", -1, true},  // 标识段少者更旧
		{"1.0.0-1", "1.0.0-alpha", -1, true},        // 数值段 < 字母数字段
		{"1.2.3+build.7", "1.2.3+build.1", 0, true}, // 构建元数据忽略
		{"1.2", "1.2.3", 0, false},
		{"v1.2.3", "1.2.3", 0, false},
		{"01.2.3", "1.2.3", 0, false},
		{"1.2.3-rc.1", "latest", 0, false},
	} {
		got, ok := CompareSemver(tc.a, tc.b)
		if got != tc.want || ok != tc.ok {
			t.Fatalf("CompareSemver(%q, %q) = %d %v, want %d %v", tc.a, tc.b, got, ok, tc.want, tc.ok)
		}
	}
}
