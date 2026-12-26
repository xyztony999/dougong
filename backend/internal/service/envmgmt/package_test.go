package envmgmt

// v1.9 包与扩展管理服务层测试（api-env-mgmt.md D-27~D-32）：前置链、白名单、
// 清单呈现过滤与在用判定。任务与版本部分见 package_task_test.go。全部经
// envpack 注入面伪化（零 runner 实况依赖）。

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/envpack"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/store"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
)

// svcExit 带退出码的命令错误替身。
type svcExit struct{ code int }

func (e *svcExit) Error() string { return fmt.Sprintf("exit status %d", e.code) }
func (e *svcExit) ExitCode() int { return e.code }

// recRun 记录型伪执行器：输出按「命令 参数」预置命中，未命中返回错误；全部
// 调用记入 calls / envs 供命令序列断言（请求协程与 worker 协程都会调用，加锁）。
type recRun struct {
	mu    sync.Mutex
	resp  map[string]recResp
	calls []string
	envs  []map[string]string
	// extra 附加分支（优先于预置输出）：版本比较等需要按参数计算结果的命令。
	extra func(env map[string]string, name string, args []string) (string, error, bool)
}

type recResp struct {
	out string
	err error
}

func (r *recRun) run(_ context.Context, env map[string]string, name string, args []string) (string, error) {
	key := name + " " + strings.Join(args, " ")
	r.mu.Lock()
	r.calls = append(r.calls, key)
	r.envs = append(r.envs, env)
	extra := r.extra
	v, ok := r.resp[key]
	r.mu.Unlock()
	if extra != nil {
		if out, err, hit := extra(env, name, args); hit {
			return out, err
		}
	}
	if !ok {
		return "", errors.New("recRun: unexpected call: " + key)
	}
	return v.out, v.err
}

func (r *recRun) snapshot() ([]string, []map[string]string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.calls...), append([]map[string]string(nil), r.envs...)
}

func (r *recRun) set(key string, v recResp) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.resp[key] = v
}

const (
	dpkgInstalledFmt  = "-f=${Status} ${Version}"
	dpkgInstalledCmd  = "dpkg-query -W " + dpkgInstalledFmt + " "
	dpkgPhpListCmd    = `dpkg-query -W -f=${Package}|${Status}|${Version}\n php-*`
	pipListCmd        = "python3 -m pip list --format=json --disable-pip-version-check"
	pipStdlibCmd      = `python3 -c import sysconfig; print(sysconfig.get_path("stdlib"))`
	npmListCmd        = "npm ls -g --depth=0 --json"
	bunListCmd        = "bun pm ls -g"
	pnpmListCmd       = "pnpm list -g --depth=0 --json"
	pipVersionProbe   = "python3 -m pip --version"
	aptInstallPrefix  = "apt-get -y -o Dpkg::Options::=--force-confdef -o Dpkg::Options::=--force-confold install"
	aptOnlyUpgradeCmd = aptInstallPrefix + " --only-upgrade "
)

// baseResp 环境已装探测与常用探测的预置输出（三类包管理环境均已装）。
func baseResp() map[string]recResp {
	m := map[string]recResp{}
	for _, p := range []string{"php-fpm", "python3", "nodejs"} {
		m[dpkgInstalledCmd+p] = recResp{out: "install ok installed 1.0\n"}
	}
	m["node --version"] = recResp{out: "v22.1.0\n"}
	m[pipVersionProbe] = recResp{out: "pip 24.0 from /usr/lib/python3/dist-packages/pip (python 3.12)\n"}
	m["npm --version"] = recResp{out: "11.4.2\n"}
	m["bun --version"] = recResp{out: "1.4.3\n"}
	m["pnpm --version"] = recResp{out: "12.14.0\n"}
	return m
}

// newPkgService 组装被测服务：apt 通道可用 + 指定的包管理器二进制可检出。
func newPkgService(t *testing.T, r *recRun, bins []string, vio *envpack.VendorIO) (*Service, *sql.DB) {
	t.Helper()
	return newPkgServiceFam(t, r, []string{"apt"}, bins, vio)
}

// newPkgServiceFam 以指定的发行版族（apt / dnf·yum）组装被测服务。
func newPkgServiceFam(t *testing.T, r *recRun, families, bins []string,
	vio *envpack.VendorIO) (*Service, *sql.DB) {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(context.Background(), db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	have := map[string]bool{"dpkg": true, "rpm": true}
	for _, f := range families {
		have[f] = true
		switch f {
		case "apt":
			have["apt-get"], have["apt-cache"] = true, true
		case "dnf", "yum":
			have["apt-get"] = true
		}
	}
	for _, b := range bins {
		have[b] = true
	}
	probe := func(n string) (string, error) {
		if have[n] {
			return "/usr/bin/" + n, nil
		}
		return "", errors.New("not found: " + n)
	}
	if vio == nil {
		vio = &envpack.VendorIO{}
	}
	s := New(envpack.NewGatewayWithVendorIO(probe, r.run, vio), newFakeSysd(), storeenv.New(db), Options{})
	return s, db
}

// fakeUsage 面板使用情况读契约替身（在用判定：在用 / 不在用 / 读取失败）。
type fakeUsage struct {
	node, mongo, pma bool
	fail             bool
}

func (f *fakeUsage) HasNodeProjects(context.Context) (bool, error) {
	if f.fail {
		return false, errors.New("boom")
	}
	return f.node, nil
}

func (f *fakeUsage) ToolDeployed(_ context.Context, toolType string) (bool, error) {
	if f.fail {
		return false, errors.New("boom")
	}
	switch toolType {
	case "mongo_express":
		return f.mongo, nil
	case "phpmyadmin":
		return f.pma, nil
	}
	return false, fmt.Errorf("unexpected tool type %q", toolType)
}

func wantCode(t *testing.T, err error, symbol string) *errcode.Error {
	t.Helper()
	var ec *errcode.Error
	if !errors.As(err, &ec) || ec.Symbol() != symbol {
		t.Fatalf("err = %v, want %s", err, symbol)
	}
	return ec
}

// dataOf 错误的 map 形态 data 载荷。
func dataOf(ec *errcode.Error) map[string]any {
	d, _ := ec.Data().(map[string]any)
	return d
}

// fieldOf AUTH_012 的首个字段名。
func fieldOf(ec *errcode.Error) string {
	vd, _ := ec.Data().(errcode.ValidationData)
	if len(vd.Fields) == 0 {
		return ""
	}
	return vd.Fields[0].Field
}

// markedNames 包名序列；带警示（warning 非空）的包名后缀 *。
func markedNames(items []PackageEntryDTO) string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		if it.Warning != nil {
			out = append(out, it.Name+"*")
		} else {
			out = append(out, it.Name)
		}
	}
	return strings.Join(out, ",")
}

// ---- 前置链（ENV_002 → ENV_009〔环境不支持〕→ ENV_004 → AUTH_012 manager →
// ENV_009〔管理器未检出〕→ ENV_001）----

func TestPackagePreconditionChain(t *testing.T) {
	ctx := context.Background()
	r := &recRun{resp: baseResp()}
	s, _ := newPkgService(t, r, []string{"npm"}, nil)

	_, err := s.PackageList(ctx, "nope", "")
	wantCode(t, err, "ENV_002")

	_, err = s.PackageList(ctx, storeenv.EnvNginx, "")
	if d := dataOf(wantCode(t, err, "ENV_009")); d["reason"] != "该环境不提供包与扩展管理" {
		t.Fatalf("reason = %v", d)
	}

	// 环境已装、manager 与环境不符 → AUTH_012 field=manager。
	_, err = s.PackageList(ctx, storeenv.EnvPHPFPM, "npm")
	if f := fieldOf(wantCode(t, err, "AUTH_012")); f != "manager" {
		t.Fatalf("field = %q, want manager", f)
	}

	// 管理器二进制未检出 → ENV_009（data 指明环境与管理器）。
	_, err = s.PackageList(ctx, storeenv.EnvNode, "bun")
	if d := dataOf(wantCode(t, err, "ENV_009")); d["manager"] != "bun" || d["envType"] != "node" ||
		!strings.Contains(d["reason"].(string), "bun") {
		t.Fatalf("data = %v", d)
	}

	// 环境未装 → ENV_004（查看与变更同样拒绝）。
	r.set(dpkgInstalledCmd+"nodejs", recResp{out: "dpkg-query: no packages found matching nodejs", err: &svcExit{1}})
	_, err = s.PackageList(ctx, storeenv.EnvNode, "")
	wantCode(t, err, "ENV_004")
	_, err = s.PackageInstall(ctx, nil, storeenv.EnvNode, "npm", "pm2", "")
	wantCode(t, err, "ENV_004")
	_, err = s.PackageVersions(ctx, storeenv.EnvNode, "npm", "pm2")
	wantCode(t, err, "ENV_004")
}

// ---- 清单：distro 呈现过滤 + php -m 参考区 + 在用判定 ----

const dpkgPhpSample = `php8.3-cli|install ok installed|8.3.6-0ubuntu0.24.04.1
php-curl|install ok installed|2:8.3+93ubuntu2
php8.3-curl|install ok installed|8.3.6-0ubuntu0.24.04.1
php8.3-mysql|install ok installed|8.3.6-0ubuntu0.24.04.1
php8.3-redis|install ok installed|6.1.0-1
php-redis|unknown ok not-installed|
php-bcmath|deinstall ok config-files|8.3.6
php8.3-fpm|hold ok installed|8.3.6
`

func TestPackageListDistroFilterAndUsage(t *testing.T) {
	ctx := context.Background()
	r := &recRun{resp: baseResp()}
	r.set(dpkgPhpListCmd, recResp{out: dpkgPhpSample})
	r.set("php -m", recResp{out: "[PHP Modules]\nCore\ncurl\n[Zend Modules]\n"})
	s, _ := newPkgService(t, r, []string{"php"}, nil)

	// 读契约未装配：保守按在用——依赖扩展带加重警示。
	data, err := s.PackageList(ctx, storeenv.EnvPHPFPM, "")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	// 呈现过滤：基础包（cli/fpm）滤除；apt 系不带版本段的元包（php-curl）不单列；
	// 「已知未装」「已卸载留配置」在适配器内已剔除。
	if got := markedNames(data.Packages); got != "php8.3-curl*,php8.3-mysql*,php8.3-redis" {
		t.Fatalf("packages = %s（* = 带警示）", got)
	}
	// v1.12：php_fpm 候选集扩为 {distro, pecl}（managers 恒下发全候选集含不可用项）。
	if data.Manager != "distro" || len(data.Managers) != 2 || data.Managers[0].Manager != "distro" ||
		!data.Managers[0].Available || data.Managers[0].Version != nil ||
		data.Managers[1].Manager != "pecl" || data.Managers[1].Available {
		t.Fatalf("managers = %+v manager=%s", data.Managers, data.Manager)
	}
	if strings.Join(data.LoadedExtensions, ",") != "core,curl" {
		t.Fatalf("loadedExtensions = %v", data.LoadedExtensions)
	}
	if data.ExternallyManaged != nil || data.Note != nil {
		t.Fatalf("externallyManaged=%v note=%v, want nil/nil", data.ExternallyManaged, data.Note)
	}
	if w := data.Packages[0].Warning; w == nil || !strings.Contains(*w, "phpMyAdmin") {
		t.Fatalf("curl 警示 = %v", w)
	}
	// php CLI 缺席：参考区 null，不影响包清单（不归 ENV_009）。
	r.set("php -m", recResp{err: errors.New("php not found")})
	data, err = s.PackageList(ctx, storeenv.EnvPHPFPM, "")
	if err != nil || data.LoadedExtensions != nil || len(data.Packages) != 3 {
		t.Fatalf("php CLI 缺席：loaded=%v packages=%d err=%v", data.LoadedExtensions, len(data.Packages), err)
	}
	// phpMyAdmin 未部署：依赖扩展不再加重警示（用户裁决「按实际使用情况判断」）。
	s.SetPanelUsage(&fakeUsage{})
	data, err = s.PackageList(ctx, storeenv.EnvPHPFPM, "")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if got := markedNames(data.Packages); got != "php8.3-curl,php8.3-mysql,php8.3-redis" {
		t.Fatalf("phpMyAdmin 未部署时不应有警示：%s", got)
	}
	// 读契约读取失败：保守按在用。
	s.SetPanelUsage(&fakeUsage{fail: true})
	data, _ = s.PackageList(ctx, storeenv.EnvPHPFPM, "")
	if got := markedNames(data.Packages); got != "php8.3-curl*,php8.3-mysql*,php8.3-redis" {
		t.Fatalf("读取失败应保守按在用：%s", got)
	}
	// 清单为空：packages=[] + note（非错误）。
	r.set(dpkgPhpListCmd, recResp{out: "dpkg-query: no packages found matching php-*", err: &svcExit{1}})
	data, err = s.PackageList(ctx, storeenv.EnvPHPFPM, "")
	if err != nil || data.Packages == nil || len(data.Packages) != 0 || data.Note == nil || *data.Note != "清单为空" {
		t.Fatalf("空清单：data=%+v err=%v", data, err)
	}
	// 清单命令真失败 → ENV_010。
	r.set(dpkgPhpListCmd, recResp{out: "dpkg-query: error: dbd open failed", err: &svcExit{2}})
	if d := dataOf(wantCode(t, listErr(s), "ENV_010")); !strings.Contains(d["reason"].(string), "dbd open failed") {
		t.Fatalf("reason = %v", d)
	}
}

func listErr(s *Service) error {
	_, err := s.PackageList(context.Background(), storeenv.EnvPHPFPM, "")
	return err
}

// ---- 清单：node 多管理器 + 在用判定 ----

const npmListSample = `{"path":"/usr/lib/node_modules","dependencies":{
 "pm2":{"version":"5.4.2"},"npm":{"version":"11.4.2"},"corepack":{"version":"0.32.0"},
 "mongo-express":{"version":"1.0.2"}}}`

func TestPackageListNodeManagersAndUsage(t *testing.T) {
	ctx := context.Background()
	r := &recRun{resp: baseResp()}
	r.set(npmListCmd, recResp{out: npmListSample})
	// 只有 npm 可检出（bun/pnpm 未装）：managers 恒下发全候选集含不可用项。
	s, _ := newPkgService(t, r, []string{"npm"}, nil)
	s.SetPanelUsage(&fakeUsage{node: true, mongo: true})
	data, err := s.PackageList(ctx, storeenv.EnvNode, "")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if len(data.Managers) != 3 {
		t.Fatalf("managers = %+v", data.Managers)
	}
	for i, want := range []struct {
		name string
		ok   bool
		ver  string
	}{{"npm", true, "11.4.2"}, {"bun", false, ""}, {"pnpm", false, ""}} {
		m := data.Managers[i]
		if m.Manager != want.name || m.Available != want.ok || (m.Version != nil) != want.ok ||
			(m.Version != nil && *m.Version != want.ver) {
			t.Fatalf("managers[%d] = %+v, want %+v", i, m, want)
		}
	}
	// 在用：pm2（有 Node 项目）/ mongo-express（已部署）/ npm 自身恒在用。
	if got := markedNames(data.Packages); got != "corepack,mongo-express*,npm*,pm2*" {
		t.Fatalf("packages = %s", got)
	}
	// 没有 Node 项目、mongo-express 未部署：两者的警示消失；npm 自身恒在用。
	s.SetPanelUsage(&fakeUsage{})
	data, _ = s.PackageList(ctx, storeenv.EnvNode, "")
	if got := markedNames(data.Packages); got != "corepack,mongo-express,npm*,pm2" {
		t.Fatalf("packages = %s", got)
	}
	// 默认管理器：省略 manager 取候选首项（npm）。
	if data.Manager != "npm" || data.LoadedExtensions != nil || data.ExternallyManaged != nil {
		t.Fatalf("manager = %s loaded=%v ext=%v", data.Manager, data.LoadedExtensions, data.ExternallyManaged)
	}
	// bun/pnpm 本体在 npm 清单里：警示恒在用（经 npm 安装的包管理器）。
	r.set(npmListCmd, recResp{out: `{"dependencies":{"bun":{"version":"1.4.3"},"pnpm":{"version":"12.14.0"}}}`})
	data, _ = s.PackageList(ctx, storeenv.EnvNode, "npm")
	if got := markedNames(data.Packages); got != "bun*,pnpm*" {
		t.Fatalf("packages = %s", got)
	}
	if w := data.Packages[0].Warning; !strings.HasPrefix(*w, "bun 是经 npm 安装的包管理器") {
		t.Fatalf("bun 警示 = %q", *w)
	}
}

// ---- 清单：pip + PEP 668 ----

func TestPackageListPip(t *testing.T) {
	ctx := context.Background()
	r := &recRun{resp: baseResp()}
	r.set(pipListCmd, recResp{out: `[{"name":"Flask","version":"3.0.0"},{"name":"pip","version":"24.0"},{"name":"setuptools","version":"69.5.1"}]`})
	stdlib := map[string][]byte{}
	vio := &envpack.VendorIO{ReadFile: func(p string) ([]byte, error) {
		if b, ok := stdlib[p]; ok {
			return b, nil
		}
		return nil, errors.New("not found")
	}}
	s, _ := newPkgService(t, r, []string{"python3"}, vio)
	data, err := s.PackageList(ctx, storeenv.EnvPython, "")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if data.Manager != "pip" || data.ExternallyManaged == nil || *data.ExternallyManaged {
		t.Fatalf("manager=%s externallyManaged=%v, want pip/false", data.Manager, data.ExternallyManaged)
	}
	if got := markedNames(data.Packages); got != "Flask,pip*,setuptools*" {
		t.Fatalf("packages = %s", got)
	}
	// PEP 668 标记存在（python3 自报的标准库目录）→ externallyManaged=true。
	r.set(pipStdlibCmd, recResp{out: "/usr/lib/python3.12\n"})
	stdlib["/usr/lib/python3.12/EXTERNALLY-MANAGED"] = []byte("[externally-managed]")
	data, _ = s.PackageList(ctx, storeenv.EnvPython, "")
	if data.ExternallyManaged == nil || !*data.ExternallyManaged {
		t.Fatalf("externallyManaged = %v, want true", data.ExternallyManaged)
	}
	// pip 不可用（python3 在、pip 缺位）→ ENV_009。
	r.set(pipVersionProbe, recResp{err: &svcExit{1}})
	_, err = s.PackageList(ctx, storeenv.EnvPython, "")
	if d := dataOf(wantCode(t, err, "ENV_009")); !strings.Contains(d["reason"].(string), "pip") {
		t.Fatalf("reason = %v", d)
	}
	// 清单命令失败 → ENV_010。
	r.set(pipVersionProbe, baseResp()[pipVersionProbe])
	r.set(pipListCmd, recResp{out: "error", err: &svcExit{1}})
	wantCode(t, listErr(s), "ENV_010")
}

// ---- 清单：bun 空目录 / 格式不识别 / pnpm 目录无法确定 / pnpm 环境注入 ----

func TestPackageListBunAndPnpmDegraded(t *testing.T) {
	ctx := context.Background()
	r := &recRun{resp: baseResp()}
	r.set(bunListCmd, recResp{out: "error: No package.json was found", err: &svcExit{1}})
	s, _ := newPkgService(t, r, []string{"bun", "pnpm"}, nil)
	// 全局目录为空：空清单 + note（非错误）。
	data, err := s.PackageList(ctx, storeenv.EnvNode, "bun")
	if err != nil || len(data.Packages) != 0 || data.Note == nil || *data.Note != "清单为空" {
		t.Fatalf("空目录：data=%+v err=%v", data, err)
	}
	// 格式不识别：空清单 + note「未能解析包清单输出」，不虚构。
	r.set(bunListCmd, recResp{out: "some future format\n"})
	data, err = s.PackageList(ctx, storeenv.EnvNode, "bun")
	if err != nil || data.Note == nil || *data.Note != "未能解析包清单输出" {
		t.Fatalf("格式不识别：note=%v err=%v", data.Note, err)
	}
	// bun 真失败 → ENV_010。
	r.set(bunListCmd, recResp{out: "error: bun panicked", err: &svcExit{101}})
	wantCode(t, func() error {
		_, err := s.PackageList(ctx, storeenv.EnvNode, "bun")
		return err
	}(), "ENV_010")

	// pnpm：服务环境既无 PNPM_HOME 也无 HOME → ENV_009（无法确定全局目录）。
	env := map[string]string{}
	r2 := &recRun{resp: baseResp()}
	vio := &envpack.VendorIO{Getenv: func(k string) string { return env[k] }, UserHome: func() string { return env["HOME"] }}
	s2, _ := newPkgService(t, r2, []string{"pnpm"}, vio)
	_, err = s2.PackageList(ctx, storeenv.EnvNode, "pnpm")
	if d := dataOf(wantCode(t, err, "ENV_009")); !strings.Contains(d["reason"].(string), "PNPM_HOME") {
		t.Fatalf("reason = %v", d)
	}
	// HOME 可取：注入 PNPM_HOME=<HOME>/.local/share/pnpm 与 PATH 前置其 bin。
	env["HOME"], env["PATH"] = "/root", "/usr/bin:/bin"
	r2.set(pnpmListCmd, recResp{out: `[{"path":"/root/.local/share/pnpm/global/v11","private":true,"dependencies":{"is-odd":{"version":"3.0.1"}}}]`})
	data, err = s2.PackageList(ctx, storeenv.EnvNode, "pnpm")
	if err != nil || markedNames(data.Packages) != "is-odd" {
		t.Fatalf("pnpm list：data=%+v err=%v", data, err)
	}
	_, envs := r2.snapshot()
	if e := envs[len(envs)-1]; e["PNPM_HOME"] != "/root/.local/share/pnpm" ||
		e["PATH"] != "/root/.local/share/pnpm/bin:/usr/bin:/bin" {
		t.Fatalf("pnpm 环境注入 = %v", e)
	}
}

// ---- 清单：默认管理器未检出时的回退 ----

// 省略 manager 且 npm 未检出：清单退到第一个检出的候选管理器（响应 manager 如实，
// managers[] 仍是全候选集）；显式指定 npm 与变更类接口都不回退；全部未检出保留
// 默认管理器的 ENV_009。
func TestPackageListDefaultManagerFallback(t *testing.T) {
	ctx := context.Background()
	r := &recRun{resp: baseResp()}
	// 样本为 bun pm ls -g 的真实首行形态「<全局目录> node_modules (N installed)」。
	r.set(bunListCmd, recResp{out: "/root/.bun/install/global node_modules (2 installed)\nis-odd@3.0.1\n@scope/pkg@1.0.0\n"})
	s, _ := newPkgService(t, r, []string{"bun", "pnpm"}, nil)
	data, err := s.PackageList(ctx, storeenv.EnvNode, "")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	// 候选顺序：bun 在就取 bun，不跳到后面的 pnpm。
	if data.Manager != "bun" || len(data.Managers) != 3 || data.Managers[0].Available ||
		!data.Managers[1].Available {
		t.Fatalf("manager=%s managers=%+v", data.Manager, data.Managers)
	}
	if got := markedNames(data.Packages); got != "is-odd,@scope/pkg" {
		calls, _ := r.snapshot()
		t.Fatalf("packages = %q note=%v calls=%q", got, data.Note, calls)
	}
	// 显式指定 npm：不回退，如实 ENV_009。
	_, err = s.PackageList(ctx, storeenv.EnvNode, "npm")
	if d := dataOf(wantCode(t, err, "ENV_009")); d["manager"] != "npm" {
		t.Fatalf("data = %v", d)
	}
	// 变更类接口省略 manager：仍按默认管理器解析，不替用户换通道。
	_, err = s.PackageInstall(ctx, nil, storeenv.EnvNode, "", "is-odd", "")
	if d := dataOf(wantCode(t, err, "ENV_009")); d["manager"] != "npm" {
		t.Fatalf("install data = %v", d)
	}
	// bun 也没装才轮到 pnpm（pnpm 在但全局目录无法确定 → 如实 ENV_009）。
	r2 := &recRun{resp: baseResp()}
	s2, _ := newPkgService(t, r2, []string{"pnpm"},
		&envpack.VendorIO{Getenv: func(string) string { return "" }, UserHome: func() string { return "" }})
	_, err = s2.PackageList(ctx, storeenv.EnvNode, "")
	if d := dataOf(wantCode(t, err, "ENV_009")); d["manager"] != "pnpm" ||
		!strings.Contains(d["reason"].(string), "PNPM_HOME") {
		t.Fatalf("pnpm data = %v", d)
	}
	// 全部未检出：保留默认管理器的 ENV_009。
	s3, _ := newPkgService(t, &recRun{resp: baseResp()}, nil, nil)
	_, err = s3.PackageList(ctx, storeenv.EnvNode, "")
	if d := dataOf(wantCode(t, err, "ENV_009")); d["manager"] != "npm" {
		t.Fatalf("all missing data = %v", d)
	}
}

// ---- 包名白名单（D-29）----

func TestPackageNameWhitelist(t *testing.T) {
	for _, tc := range []struct{ manager, name string }{
		{"pip", "flask"}, {"pip", "Flask"}, {"pip", "a"}, {"pip", "a.b_c-1"}, {"pip", "zope.interface"},
		{"pip", strings.Repeat("a", 128)},
		{"npm", "typescript"}, {"npm", "@scope/pkg"}, {"npm", "@scope/pkg.name"}, {"npm", "pnpm"},
		{"npm", strings.Repeat("a", 214)},
		{"bun", "is-odd"}, {"pnpm", "is-odd"},
		{"distro", "php-redis"}, {"distro", "php8.3-redis"}, {"distro", "php-pecl-zip"},
	} {
		if !validatePackageName(tc.manager, tc.name) {
			t.Fatalf("%s/%q 应通过白名单", tc.manager, tc.name)
		}
	}
	for _, tc := range []struct{ manager, name string }{
		{"pip", "-x"}, {"pip", "x-"}, {"pip", "flask==1.0"}, {"pip", "a b"}, {"pip", "flask[async]"},
		{"pip", "-U"}, {"pip", strings.Repeat("a", 129)},
		{"npm", "-typescript"}, {"npm", "--registry=x"}, {"npm", "TypeScript"}, {"npm", "@scope/"},
		{"npm", "a/b"}, {"npm", "pkg@1.0.0"}, {"npm", strings.Repeat("a", 215)},
		{"distro", "-php-redis"}, {"distro", "php-"}, {"distro", "php8.3-"}, {"distro", "php"},
		{"distro", "nginx"}, {"distro", "php-Redis"}, {"distro", "php-redis;rm"}, {"distro", "php_"},
		{"yarn", "x"},
	} {
		if validatePackageName(tc.manager, tc.name) {
			t.Fatalf("%s/%q 应被白名单拒绝", tc.manager, tc.name)
		}
	}
}

func TestPhpPackageNameRules(t *testing.T) {
	for pkg, want := range map[string][2]string{
		"php8.3-curl":  {"curl", "true"},
		"php-curl":     {"curl", "false"},
		"php-pecl-zip": {"pecl-zip", "false"},
	} {
		ext, versioned := phpExtName(pkg)
		if ext != want[0] || strconv.FormatBool(versioned) != want[1] {
			t.Fatalf("phpExtName(%s) = %q %v", pkg, ext, versioned)
		}
	}
	for _, base := range []string{"php8.3-common", "php-fpm", "php-cli", "php8.3-fpm", "php8.3", "php-pear"} {
		if !isPhpBasePackage(base) {
			t.Fatalf("%s 应为基础包", base)
		}
	}
	if isPhpBasePackage("php8.3-curl") || isPhpBasePackage("php-curl") {
		t.Fatal("扩展包不应被判为基础包")
	}
	// apt 系：元包不单列、只留带版本段的真实包；rpm 系按名全列。
	if phpDisplayPackage("apt", "php-curl") || !phpDisplayPackage("apt", "php8.3-curl") ||
		phpDisplayPackage("apt", "php8.3-common") {
		t.Fatal("apt 呈现过滤异常")
	}
	if !phpDisplayPackage("dnf", "php-curl") || phpDisplayPackage("dnf", "php-fpm") {
		t.Fatal("rpm 呈现过滤异常")
	}
}

func TestPanelDependencyWarningTexts(t *testing.T) {
	use := panelUsageSnapshot{nodeProjects: true, mongoExpress: true, phpMyAdmin: true}
	idle := panelUsageSnapshot{}
	for _, tc := range []struct {
		manager, name string
		snap          panelUsageSnapshot
		wantSub       string
	}{
		{"npm", "pm2", use, "PM2"}, {"bun", "pm2", idle, ""},
		{"npm", "mongo-express", use, "mongo-express"}, {"pnpm", "mongo-express", idle, ""},
		{"npm", "npm", idle, "npm 是 Node 自带"},
		{"npm", "bun", idle, "bun 是经 npm 安装"}, {"npm", "pnpm", idle, "pnpm 是经 npm 安装"},
		{"pip", "pip", idle, "Python 包管理"}, {"pip", "setuptools", idle, "Python 包管理"},
		{"pip", "flask", idle, ""},
		{"distro", "php8.3-mysql", use, "phpMyAdmin"}, {"distro", "php-curl", use, "phpMyAdmin"},
		{"distro", "php-mysql", use, "phpMyAdmin"}, {"distro", "php8.3-mysql", idle, ""},
		{"distro", "php8.3-redis", use, ""},
		{"npm", "typescript", use, ""},
	} {
		w := panelDependencyWarning(tc.manager, tc.name, tc.snap)
		if tc.wantSub == "" {
			if w != nil {
				t.Fatalf("%s/%s 不应警示：%q", tc.manager, tc.name, *w)
			}
		} else if w == nil || !strings.Contains(*w, tc.wantSub) {
			t.Fatalf("%s/%s 警示 = %v, want 含 %q", tc.manager, tc.name, w, tc.wantSub)
		}
	}
}
