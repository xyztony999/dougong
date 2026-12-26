package envpack

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/i18n"
)

// v1.9 包与扩展管理（api-env-mgmt.md §4.1.5 EnvPackGateway 扩展段，D-27~D-32）：
// PHP 扩展包（distro）/ pip / npm·bun·pnpm 全局包的清单与装卸。全部只读清单
// 命令走 pkgListTimeout（PKG_LIST_TIMEOUT=30s）；变更命令沿统一 run 通道
// （OpTimeout=600s）；命令一律字面量参数数组（R-08），包名与版本串由调用方
// 先过白名单。

// pkgListTimeout 只读清单命令超时（api §3.4 PKG_LIST_TIMEOUT，D-27）。
const pkgListTimeout = 30 * time.Second

// PkgEntry 已装包条目（清单查询结果）。
type PkgEntry struct {
	Name    string
	Version string
}

// ErrListUnparsed 清单命令已执行完成但输出不可解析（bun pm ls -g 无稳定 JSON、
// 格式随版本漂移）——调用方按「空清单 + note」如实处理，不归清单查询失败。
var ErrListUnparsed = errors.New("envpack: package list output unparsed")

// ListNote 清单查询的如实注记（如 npm ls 非 0 退出但输出可解析）：条目随注记
// 一并带回，不构成失败；调用方经 errors.As 取出后随响应 note 下发。
type ListNote struct {
	Entries []PkgEntry
	Note    string
}

func (n *ListNote) Error() string { return n.Note }

// ErrPackageNotFound npm 源里没有这个包（注册表 404，D-31）。
var ErrPackageNotFound = errors.New("envpack: package not found in registry")

// ErrPnpmHomeUnresolved pnpm 全局目录无法确定（服务环境未设置 PNPM_HOME 与
// HOME，D-32）——调用方归 ENV_009。
var ErrPnpmHomeUnresolved = errors.New("envpack: PNPM_HOME and HOME both unset")

// ListInstalledPhpPackages 已装 php-* 扩展包查询（D-27①）。apt 系必须带
// ${Status} 并只保留已装两态——通配查询会把包数据库里「已知但未装」「已卸载
// 留配置」的包名一并返回；rpm 系无状态列按名全列。基础包排除与 apt 系元包
// 不单列的呈现过滤在 service 层。
func (g *Gateway) ListInstalledPhpPackages(ctx context.Context, family string) ([]PkgEntry, error) {
	if family == "" {
		return nil, errors.New("envpack: channel unavailable")
	}
	env := map[string]string{"LC_ALL": "C"}
	if family == "apt" {
		out, err := g.runListEnv(ctx, env, "dpkg-query", "-W", "-f=${Package}|${Status}|${Version}\\n", "php-*")
		if err != nil {
			if strings.Contains(out, "no packages found matching") {
				return []PkgEntry{}, nil // 包数据库里没有任何 php-* 条目=空清单
			}
			return nil, cmdErr("envpack: dpkg-query php packages", out, err)
		}
		return parseDpkgPhpList(out), nil
	}
	out, err := g.runListEnv(ctx, env, "rpm", "-qa", "--qf", "%{NAME} %{VERSION}-%{RELEASE}\\n", "php-*")
	if err != nil {
		if code, ok := exitCodeOf(err); ok && code == 1 && strings.TrimSpace(out) == "" {
			return []PkgEntry{}, nil // 无匹配包：rpm -qa 对无命中模式返回 1 且无输出
		}
		return nil, cmdErr("envpack: rpm -qa php packages", out, err)
	}
	return parseRpmPhpList(out), nil
}

// cmdErr 清单命令失败错误：命令错误 + 输出末个非空行（排障线索；无输出则只有
// 命令错误）。
func cmdErr(prefix, out string, err error) error {
	if l := lastLine(out); l != "" {
		return fmt.Errorf("%s: %w (%s)", prefix, err, l)
	}
	return fmt.Errorf("%s: %w", prefix, err)
}

// parseDpkgPhpList 解析 dpkg-query「包名|状态|版本」输出，只留已装两态。
func parseDpkgPhpList(out string) []PkgEntry {
	entries := []PkgEntry{}
	for _, line := range strings.Split(out, "\n") {
		parts := strings.Split(strings.TrimSpace(line), "|")
		if len(parts) != 3 {
			continue
		}
		status := strings.TrimSpace(parts[1])
		if status != "install ok installed" && status != "hold ok installed" {
			continue // unknown ok not-installed / deinstall ok config-files 等=未装
		}
		name := strings.TrimSpace(parts[0])
		if name == "" {
			continue
		}
		entries = append(entries, PkgEntry{Name: name, Version: strings.TrimSpace(parts[2])})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	return entries
}

// parseRpmPhpList 解析 rpm -qa「包名 版本-发行号」输出。
func parseRpmPhpList(out string) []PkgEntry {
	entries := []PkgEntry{}
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		entries = append(entries, PkgEntry{Name: fields[0], Version: fields[1]})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	return entries
}

// PhpLoadedModules php -m 已加载扩展（D-27① 参考区；与 toolx.PhpExtensions 同
// 口径：30s/小写归一/段标题与空行剔除——envpack 自持实现不跨适配器借用）。
// php CLI 缺席=错误如实，调用方 loadedExtensions=null。
func (g *Gateway) PhpLoadedModules(ctx context.Context) ([]string, error) {
	if _, err := g.lookPath("php"); err != nil {
		return nil, fmt.Errorf("envpack: php not found: %w", err)
	}
	out, err := g.runList(ctx, "php", "-m")
	if err != nil {
		return nil, cmdErr("envpack: php -m", out, err)
	}
	return parsePhpModules(out), nil
}

// parsePhpModules 解析 php -m 输出（剔除 [PHP Modules] 等段标题行）。
func parsePhpModules(out string) []string {
	seen := map[string]bool{}
	mods := []string{}
	for _, line := range strings.Split(out, "\n") {
		m := strings.ToLower(strings.TrimSpace(line))
		if m == "" || strings.HasPrefix(m, "[") {
			continue
		}
		if seen[m] {
			continue
		}
		seen[m] = true
		mods = append(mods, m)
	}
	return mods
}

// ExternallyManagedPython PEP 668 标记探测（D-29）：以 python3 自报的标准库目录
// 为准，目录下存在 EXTERNALLY-MANAGED 即受保护（覆盖 /usr/lib 与 /usr/lib64 两种
// 布局）。命令失败或标记不存在=false。
func (g *Gateway) ExternallyManagedPython(ctx context.Context) bool {
	out, err := g.runList(ctx, "python3", "-c", `import sysconfig; print(sysconfig.get_path("stdlib"))`)
	if err != nil {
		return false
	}
	dir := strings.TrimSpace(firstLine(out))
	if dir == "" {
		return false
	}
	if _, err := g.readFile(dir + "/EXTERNALLY-MANAGED"); err != nil {
		return false
	}
	return true
}

// PipList pip 包清单（D-27②：python3 -m pip list --format=json；解析容错——剥离
// pip 可能前置输出的警告行再取 JSON）。
func (g *Gateway) PipList(ctx context.Context) ([]PkgEntry, error) {
	out, err := g.runList(ctx, "python3", "-m", "pip", "list", "--format=json", "--disable-pip-version-check")
	entries, perr := parsePipList(out)
	if err != nil {
		if perr != nil {
			return nil, cmdErr("envpack: pip list", out, err)
		}
		return entries, &ListNote{Entries: entries, Note: i18n.T(ctx,
			"pip list 命令返回了非 0 退出码，清单可能不完整",
			"pip list exited with a non-zero status; the list may be incomplete")}
	}
	if perr != nil {
		return nil, perr
	}
	return entries, nil
}

// parsePipList 解析 pip list --format=json 输出（[{name, version}]；JSON 之前
// 的警告行跳过）。
func parsePipList(out string) ([]PkgEntry, error) {
	i := strings.IndexByte(out, '[')
	if i < 0 {
		return nil, fmt.Errorf("%w: pip list", ErrListUnparsed)
	}
	var rows []struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	if err := json.NewDecoder(strings.NewReader(out[i:])).Decode(&rows); err != nil {
		return nil, fmt.Errorf("%w: pip list: %v", ErrListUnparsed, err)
	}
	entries := make([]PkgEntry, 0, len(rows))
	for _, r := range rows {
		if r.Name == "" {
			continue
		}
		entries = append(entries, PkgEntry{Name: r.Name, Version: r.Version})
	}
	return entries, nil
}

// PipInstall pip 安装/升级（D-29：[-U] <pkg>，受保护系统附加 --break-system-
// packages；pkg 已过白名单）。
func (g *Gateway) PipInstall(ctx context.Context, pkg string, upgrade, breakSystemPackages bool) (string, error) {
	args := []string{"-m", "pip", "install"}
	if upgrade {
		args = append(args, "-U")
	}
	args = append(args, pkg)
	if breakSystemPackages {
		args = append(args, "--break-system-packages")
	}
	return g.run(ctx, "python3", args...)
}

// PipInstallVersion pip 指定版本安装（D-31：<pkg>==<version>）。
func (g *Gateway) PipInstallVersion(ctx context.Context, pkg, version string, breakSystemPackages bool) (string, error) {
	args := []string{"-m", "pip", "install", pkg + "==" + version}
	if breakSystemPackages {
		args = append(args, "--break-system-packages")
	}
	return g.run(ctx, "python3", args...)
}

// PipUninstall pip 卸载（-y 无人值守）。
func (g *Gateway) PipUninstall(ctx context.Context, pkg string, breakSystemPackages bool) (string, error) {
	args := []string{"-m", "pip", "uninstall", "-y", pkg}
	if breakSystemPackages {
		args = append(args, "--break-system-packages")
	}
	return g.run(ctx, "python3", args...)
}

// PipIndexError pip index versions 失败：包在源里不存在与源不可达同为非 0 退出，
// Detail 为输出末个非空行（排障线索，空串=无输出）。
type PipIndexError struct {
	Err    error
	Detail string
}

func (e *PipIndexError) Error() string {
	if e.Detail == "" {
		return fmt.Sprintf("envpack: pip index versions: %v", e.Err)
	}
	return fmt.Sprintf("envpack: pip index versions: %v (%s)", e.Err, e.Detail)
}

func (e *PipIndexError) Unwrap() error { return e.Err }

// PipListVersions pip 可用版本查询（D-31：python3 -m pip index versions；输出为
// 「包名 (最新版)」+「Available versions: …」两段，返回新→旧；超时由调用方 ctx
// 承载。包在源里不存在与源不可达同为非 0 退出，错误携带输出尾行如实上抛）。
func (g *Gateway) PipListVersions(ctx context.Context, pkg string) ([]string, error) {
	out, err := g.run(ctx, "python3", "-m", "pip", "index", "versions", pkg, "--disable-pip-version-check")
	if err != nil {
		return nil, &PipIndexError{Err: err, Detail: lastLine(out)}
	}
	return parsePipVersions(out)
}

var pipAvailableLineRe = regexp.MustCompile(`(?m)^Available versions:\s*(.+)$`)
var pipLatestLineRe = regexp.MustCompile(`^(\S+) \(([^()\s]+)\)\s*$`)

// parsePipVersions 解析 pip index versions 输出：首段「包名 (最新版)」+ Available
// versions 行（其余版本，已按新→旧排列）。
func parsePipVersions(out string) ([]string, error) {
	vers := []string{}
	for _, line := range strings.Split(out, "\n") {
		// 首段「包名 (最新版)」——包名回显源里的规范名，大小写可能与输入不同。
		if m := pipLatestLineRe.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			vers = append(vers, m[2])
			break
		}
	}
	if m := pipAvailableLineRe.FindStringSubmatch(out); m != nil {
		for _, v := range strings.Split(m[1], ",") {
			if v = strings.TrimSpace(v); v != "" {
				vers = append(vers, v)
			}
		}
	}
	if len(vers) == 0 {
		return nil, fmt.Errorf("%w: pip index versions", ErrListUnparsed)
	}
	return vers, nil
}

// NpmListGlobal npm 全局包清单（D-27③：npm ls -g --depth=0 --json；退出码非 0
// 但输出可解析时容忍并附 ListNote）。
func (g *Gateway) NpmListGlobal(ctx context.Context) ([]PkgEntry, error) {
	out, err := g.runList(ctx, "npm", "ls", "-g", "--depth=0", "--json")
	entries, perr := parseNpmList(out)
	if perr != nil {
		if err != nil {
			return nil, cmdErr("envpack: npm ls -g", out, err)
		}
		return nil, perr
	}
	if err != nil {
		return entries, &ListNote{Entries: entries, Note: i18n.T(ctx,
			"npm list 命令返回了非 0 退出码，清单可能不完整",
			"npm list exited with a non-zero status; the list may be incomplete")}
	}
	return entries, nil
}

// parseNpmList 解析 npm ls --json 输出（dependencies: 名称 → {version}）；
// missing 标记或缺版本条的包不视为已装。
func parseNpmList(out string) ([]PkgEntry, error) {
	i := strings.IndexByte(out, '{')
	if i < 0 {
		return nil, fmt.Errorf("%w: npm ls", ErrListUnparsed)
	}
	var doc struct {
		Dependencies map[string]struct {
			Version string `json:"version"`
			Missing bool   `json:"missing"`
		} `json:"dependencies"`
	}
	if err := json.NewDecoder(strings.NewReader(out[i:])).Decode(&doc); err != nil {
		return nil, fmt.Errorf("%w: npm ls: %v", ErrListUnparsed, err)
	}
	names := make([]string, 0, len(doc.Dependencies))
	for n, d := range doc.Dependencies {
		if n == "" || d.Missing || d.Version == "" {
			continue
		}
		names = append(names, n)
	}
	sort.Strings(names)
	entries := make([]PkgEntry, 0, len(names))
	for _, n := range names {
		entries = append(entries, PkgEntry{Name: n, Version: doc.Dependencies[n].Version})
	}
	return entries, nil
}

// NpmUninstallGlobal npm 全局卸载。
func (g *Gateway) NpmUninstallGlobal(ctx context.Context, pkg string) (string, error) {
	return g.run(ctx, "npm", "uninstall", "-g", pkg)
}

// NpmInstallGlobalVersion npm 全局指定版本安装（D-31：<pkg>@<version>；其余
// 参数同 NpmInstallGlobal）。
func (g *Gateway) NpmInstallGlobalVersion(ctx context.Context, pkg, version string) (string, error) {
	args := []string{"install", "-g", pkg + "@" + version, "--no-audit", "--no-fund"}
	if g.npmRegistry != "" {
		args = append(args, "--registry", g.npmRegistry)
	}
	return g.run(ctx, "npm", args...)
}

// BunListGlobal bun 全局包清单（D-27③：bun pm ls -g 文本解析——bun 无稳定 JSON
// 输出，格式随版本漂移；解析失败 → ErrListUnparsed，调用方空清单+note 不虚构）。
// 全局目录为空时 bun 退出码 1 且报 No package.json was found——按空清单处理。
func (g *Gateway) BunListGlobal(ctx context.Context) ([]PkgEntry, error) {
	out, err := g.runEnv(ctx, g.bunEnv(), "bun", "pm", "ls", "-g")
	if err != nil {
		if strings.Contains(out, "No package.json was found") {
			return []PkgEntry{}, nil
		}
		return nil, cmdErr("envpack: bun pm ls -g", out, err)
	}
	return parseBunList(out)
}

// bunListLineRe 「名@版本」行：scoped 包的 @scope/ 前缀单列（名称按最后一个 @
// 切分）。
var bunListLineRe = regexp.MustCompile(`^(@[^@/\s]+/)?([^@\s]+)@([^@\s]+)$`)

// parseBunList 解析 bun pm ls -g 输出：首行「<全局目录> node_modules (N installed)」，
// 其后每行「│── 名@版本」（scoped 包名含 @，按最后一个 @ 切分）。
func parseBunList(out string) ([]PkgEntry, error) {
	entries := []PkgEntry{}
	for _, raw := range strings.Split(out, "\n") {
		// 清单输出的树形前缀用转义写：只用于解析，不进界面字体语料
		line := strings.TrimLeft(raw, " \t\u2502\u2500")
		if line == "" || strings.Contains(line, " node_modules (") {
			continue
		}
		m := bunListLineRe.FindStringSubmatch(line)
		if m == nil {
			return nil, fmt.Errorf("%w: bun pm ls -g", ErrListUnparsed)
		}
		entries = append(entries, PkgEntry{Name: m[1] + m[2], Version: m[3]})
	}
	return entries, nil
}

// bunEnv bun 全局命令的环境注入：bun 开箱可用，仅当服务环境缺 HOME 时补上
// （bun 的全局目录 <HOME>/.bun/install/global 依赖它，D-32③）；HOME 已有或
// 解析不出则不注入。
func (g *Gateway) bunEnv() map[string]string {
	if g.getenv("HOME") != "" {
		return nil
	}
	if home := g.homeDir(); home != "" {
		return map[string]string{"HOME": home}
	}
	return nil
}

// BunInstallGlobal bun 全局安装（重装即升级语义）。
func (g *Gateway) BunInstallGlobal(ctx context.Context, pkg string) (string, error) {
	return g.runEnv(ctx, g.bunEnv(), "bun", "add", "-g", pkg)
}

// BunInstallGlobalVersion bun 全局指定版本安装（D-31）。
func (g *Gateway) BunInstallGlobalVersion(ctx context.Context, pkg, version string) (string, error) {
	return g.runEnv(ctx, g.bunEnv(), "bun", "add", "-g", pkg+"@"+version)
}

// BunUninstallGlobal bun 全局卸载。
func (g *Gateway) BunUninstallGlobal(ctx context.Context, pkg string) (string, error) {
	return g.runEnv(ctx, g.bunEnv(), "bun", "remove", "-g", pkg)
}

// PnpmGlobalEnv pnpm 全局命令的环境变量注入（D-32②，返回「K=V」形态）：
// PNPM_HOME（服务环境已设置则原样使用，否则取 pnpm 自身默认目录
// <HOME>/.local/share/pnpm）+ PATH 前置 ${PNPM_HOME}/bin——pnpm 全局 add/remove
// 要求全局 bin 目录在 PATH 里。HOME 与 PNPM_HOME 都取不到 → ErrPnpmHomeUnresolved。
// 不执行 pnpm setup（会联网下载独立可执行包并改写 shell 配置）。
func (g *Gateway) PnpmGlobalEnv(ctx context.Context) ([]string, error) {
	kv, err := g.pnpmEnv()
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(kv))
	for _, k := range []string{"PNPM_HOME", "PATH"} {
		out = append(out, k+"="+kv[k])
	}
	return out, nil
}

// pnpmEnv PnpmGlobalEnv 的 map 形态（runCmd 注入点入参）。
func (g *Gateway) pnpmEnv() (map[string]string, error) {
	home := g.getenv("PNPM_HOME")
	if home == "" {
		h := g.homeDir()
		if h == "" {
			return nil, ErrPnpmHomeUnresolved
		}
		home = strings.TrimSuffix(h, "/") + "/.local/share/pnpm"
	}
	bin := strings.TrimSuffix(home, "/") + "/bin"
	return map[string]string{
		"PNPM_HOME": home,
		"PATH":      bin + string(os.PathListSeparator) + g.getenv("PATH"),
	}, nil
}

// homeDir 当前用户主目录：优先 HOME 环境变量，缺失时回退口令库登记值
// （systemd 系统服务可能不设 HOME）。
func (g *Gateway) homeDir() string {
	if h := g.getenv("HOME"); h != "" {
		return h
	}
	return g.userHome()
}

// PnpmListGlobal pnpm 全局包清单（D-27③：pnpm list -g --depth=0 --json，输出为
// 数组，依赖在首项的 dependencies）。
func (g *Gateway) PnpmListGlobal(ctx context.Context) ([]PkgEntry, error) {
	env, err := g.pnpmEnv()
	if err != nil {
		return nil, err
	}
	out, err := g.runListEnv(ctx, env, "pnpm", "list", "-g", "--depth=0", "--json")
	entries, perr := parsePnpmList(out)
	if perr != nil {
		if err != nil {
			return nil, cmdErr("envpack: pnpm list -g", out, err)
		}
		return nil, perr
	}
	if err != nil {
		return entries, &ListNote{Entries: entries, Note: i18n.T(ctx,
			"pnpm list 命令返回了非 0 退出码，清单可能不完整",
			"pnpm list exited with a non-zero status; the list may be incomplete")}
	}
	return entries, nil
}

// parsePnpmList 解析 pnpm list --json 输出（数组，取首项 dependencies）。
func parsePnpmList(out string) ([]PkgEntry, error) {
	i := strings.IndexByte(out, '[')
	if i < 0 {
		return nil, fmt.Errorf("%w: pnpm list", ErrListUnparsed)
	}
	var doc []struct {
		Dependencies map[string]struct {
			Version string `json:"version"`
		} `json:"dependencies"`
	}
	if err := json.NewDecoder(strings.NewReader(out[i:])).Decode(&doc); err != nil {
		return nil, fmt.Errorf("%w: pnpm list: %v", ErrListUnparsed, err)
	}
	entries := []PkgEntry{}
	if len(doc) == 0 {
		return entries, nil
	}
	names := make([]string, 0, len(doc[0].Dependencies))
	for n := range doc[0].Dependencies {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		entries = append(entries, PkgEntry{Name: n, Version: doc[0].Dependencies[n].Version})
	}
	return entries, nil
}

// PnpmInstallGlobal pnpm 全局安装（重装即升级语义；环境注入同 PnpmGlobalEnv）。
func (g *Gateway) PnpmInstallGlobal(ctx context.Context, pkg string) (string, error) {
	env, err := g.pnpmEnv()
	if err != nil {
		return "", err
	}
	return g.runEnv(ctx, env, "pnpm", "add", "-g", pkg)
}

// PnpmInstallGlobalVersion pnpm 全局指定版本安装（D-31）。
func (g *Gateway) PnpmInstallGlobalVersion(ctx context.Context, pkg, version string) (string, error) {
	env, err := g.pnpmEnv()
	if err != nil {
		return "", err
	}
	return g.runEnv(ctx, env, "pnpm", "add", "-g", pkg+"@"+version)
}

// PnpmUninstallGlobal pnpm 全局卸载。
func (g *Gateway) PnpmUninstallGlobal(ctx context.Context, pkg string) (string, error) {
	env, err := g.pnpmEnv()
	if err != nil {
		return "", err
	}
	return g.runEnv(ctx, env, "pnpm", "remove", "-g", pkg)
}

// GlobalCommandDir 包管理器全局命令目录（D-32④：代装任务成功后在任务输出里
// 告知——该目录默认不在管理员终端的 PATH 上，面板不改写 shell 配置）：
// bun=<HOME>/.bun/bin；pnpm=${PNPM_HOME}/bin；其余为空串。
func (g *Gateway) GlobalCommandDir(ctx context.Context, manager string) (string, error) {
	switch manager {
	case "bun":
		if home := g.homeDir(); home != "" {
			return strings.TrimSuffix(home, "/") + "/.bun/bin", nil
		}
		return "", ErrPnpmHomeUnresolved
	case "pnpm":
		kv, err := g.pnpmEnv()
		if err != nil {
			return "", err
		}
		return strings.TrimSuffix(kv["PNPM_HOME"], "/") + "/bin", nil
	}
	return "", nil
}

// ProbeManagerVersion 包管理器检出与版本（LookPath + --version；缺席或不可执行
// =false 非错误，D-27③）。
func (g *Gateway) ProbeManagerVersion(ctx context.Context, bin string) (string, bool) {
	if _, err := g.lookPath(bin); err != nil {
		return "", false
	}
	out, err := g.runList(ctx, bin, "--version")
	if err != nil {
		return "", false
	}
	v := strings.TrimPrefix(strings.TrimSpace(firstLine(out)), "v")
	if v == "" {
		return "", false
	}
	return v, true
}

// InstallOnlyUpgrade 仅升级已装包（distro 通道包升级，调用方先 RefreshIndex）：
// apt install --only-upgrade（无人值守三保险沿 D-05）/ dnf·yum update -y。
func (g *Gateway) InstallOnlyUpgrade(ctx context.Context, family, pkgName string) (string, error) {
	switch family {
	case "apt":
		return g.runEnv(ctx, map[string]string{"DEBIAN_FRONTEND": "noninteractive"},
			"apt-get", "-y",
			"-o", "Dpkg::Options::=--force-confdef",
			"-o", "Dpkg::Options::=--force-confold",
			"install", "--only-upgrade", pkgName)
	case "dnf":
		return g.run(ctx, "dnf", "update", "-y", pkgName)
	case "yum":
		return g.run(ctx, "yum", "update", "-y", pkgName)
	}
	return "", errors.New("envpack: channel unavailable")
}

// NpmRegistryVersions npm 源包元数据里的版本集合（D-31）。
type NpmRegistryVersions struct {
	Versions []string // 升序（合法 semver 在前，非 semver 形态排末尾）
	Latest   string   // dist-tags.latest（缺失时取最高的合法 semver）
}

// NpmRegistryVersions 读取 npm 源包元数据（GET {tools.npm_registry}/{pkg}；
// scoped 包的 / 转 %2f；404=ErrPackageNotFound）。npm/bun/pnpm 三通道共用——
// 不调用各管理器自带的查询子命令（bun 的 view/info 在无 package.json 的目录
// 直接报错）。超时由调用方 ctx 承载。
func (g *Gateway) NpmRegistryVersions(ctx context.Context, pkg string) (NpmRegistryVersions, error) {
	base := strings.TrimSuffix(g.npmRegistry, "/")
	if base == "" {
		base = "https://registry.npmjs.org"
	}
	body, err := g.registryGet(ctx, base+"/"+strings.ReplaceAll(pkg, "/", "%2f"))
	if err != nil {
		var se *HTTPStatusError
		if errors.As(err, &se) && se.Code == http.StatusNotFound {
			return NpmRegistryVersions{}, fmt.Errorf("%w: %s", ErrPackageNotFound, pkg)
		}
		return NpmRegistryVersions{}, fmt.Errorf("envpack: npm registry %s: %w", pkg, err)
	}
	return parseNpmRegistry(body)
}

// parseNpmRegistry 解析 packument：versions 对象的键 + dist-tags.latest。
func parseNpmRegistry(body []byte) (NpmRegistryVersions, error) {
	var doc struct {
		Versions map[string]json.RawMessage `json:"versions"`
		DistTags map[string]string          `json:"dist-tags"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return NpmRegistryVersions{}, fmt.Errorf("envpack: npm registry doc: %w", err)
	}
	vers := make([]string, 0, len(doc.Versions))
	for v := range doc.Versions {
		vers = append(vers, v)
	}
	sort.Slice(vers, func(i, j int) bool {
		_, aOK := parseSemver(vers[i])
		_, bOK := parseSemver(vers[j])
		if aOK != bOK {
			return aOK
		}
		if !aOK {
			return vers[i] < vers[j]
		}
		c, _ := CompareSemver(vers[i], vers[j])
		if c == 0 {
			return vers[i] < vers[j] // 构建元数据不参与比较：按串序定序，输出稳定
		}
		return c < 0
	})
	latest := doc.DistTags["latest"]
	if _, ok := doc.Versions[latest]; !ok {
		latest = ""
		for i := len(vers) - 1; i >= 0; i-- {
			if _, ok := parseSemver(vers[i]); ok {
				latest = vers[i]
				break
			}
		}
	}
	return NpmRegistryVersions{Versions: vers, Latest: latest}, nil
}

// runList/runListEnv 只读清单命令执行（pkgListTimeout；经 runCmd 注入点路由）。
func (g *Gateway) runList(ctx context.Context, name string, args ...string) (string, error) {
	return g.runListEnv(ctx, nil, name, args...)
}

func (g *Gateway) runListEnv(ctx context.Context, env map[string]string, name string, args ...string) (string, error) {
	cctx, cancel := context.WithTimeout(ctx, pkgListTimeout)
	defer cancel()
	return g.runCmd(cctx, env, name, args)
}

// registryDocMaxBytes npm 源包元数据读取上限（完整 packument 可达数 MB，大于
// fetchURL 的 1 MiB 公钥上限）。
const registryDocMaxBytes = 32 << 20

// fetchRegistryDoc 生产 npm 源包元数据下载（registryGet 注入点默认实现）：
// 请求精简元数据形态（Accept: application/vnd.npm.install-v1+json——仅含各版本
// dist 信息与 dist-tags，体积约为完整文档的十分之一）；超时由调用方 ctx 承载
// （PKG_VERSION_QUERY_TIMEOUT），内置 30s 兜底；非 2xx → *HTTPStatusError。
func fetchRegistryDoc(ctx context.Context, url string) ([]byte, error) {
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.npm.install-v1+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }() //nolint:errcheck // teardown 弃错：读取完成后关闭，错误不影响主流程
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, &HTTPStatusError{Code: resp.StatusCode}
	}
	return io.ReadAll(io.LimitReader(resp.Body, registryDocMaxBytes))
}

// lastLine 取文本末个非空行（截断到换行后；无内容返回空串）。
func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if l := strings.TrimSpace(lines[i]); l != "" {
			return l
		}
	}
	return ""
}
