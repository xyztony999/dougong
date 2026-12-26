package envmgmt

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/envpack"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	storedbt "github.com/dougong/dougong/backend/internal/store/dbtools"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
)

// v1.9 包与扩展管理（api-env-mgmt.md D-27~D-32，⚠️A23）：php_fpm（distro）/
// python（pip）/ node（npm·bun·pnpm）三类环境的包级清单、装卸与指定版本——清单
// 实时查询零台账（包数据库 / pip 元数据 / 全局目录为事实源，I-06 同哲学），
// 变更走 env_package_task 异步任务（package_task.go）。全部外部命令经 envpack
// 字面量参数数组（R-08）；包名与版本串先过白名单再入库入 argv（D-29）。

// 业务常量（api §3.4 v1.9）。
const (
	// PkgBatchUninstallMax 批量卸载单次包数上限（D-28；安装/升级恒单包）。
	PkgBatchUninstallMax = 20
	// PkgVersionsMax 可用版本列表单次返回上限（D-31；新→旧截取）。
	PkgVersionsMax = 100
	// PkgVersionQueryTimeout 可用版本列表查询超时（D-31；pip index versions 命令
	// 与 npm 源元数据 HTTP 请求）。
	PkgVersionQueryTimeout = 15 * time.Second
	// PkgBatchMax 批量安装/批量升级单次包数上限（v1.12，D-38；与卸载上限同值）。
	PkgBatchMax = 20
	// PkgUpdateCheckTimeout 包更新检测命令超时（v1.12，D-37）。
	PkgUpdateCheckTimeout = 30 * time.Second
	// PkgTreeMaxDepth / PkgTreeMaxNodes 依赖树深度与节点上限（v1.12，D-39）。
	PkgTreeMaxDepth = 10
	PkgTreeMaxNodes = 500
	// ConfigHistoryKeep 每「环境+文件+PHP 版本」保留的配置历史快照份数（D-40）。
	ConfigHistoryKeep = 20
)

// PanelUsageGateway 面板依赖包在用判定的读契约（api §4.1.5 v1.9 用户裁决增补，
// D-30；进程内单向 env-mgmt→app-mgmt/db-tools——消费方定义接口、main 装配注入，
// 沿 BootstrapGateway 先例，Go 包依赖方向不变；测试注入替身）。
type PanelUsageGateway interface {
	HasNodeProjects(ctx context.Context) (bool, error)
	ToolDeployed(ctx context.Context, toolType string) (bool, error)
}

// SetPanelUsage 注入面板使用情况读契约（main 装配期调用；未注入=读契约不可用，
// 在用判定保守按「在用」）。
func (s *Service) SetPanelUsage(gw PanelUsageGateway) { s.panelUsage = gw }

// packageManagersByEnv 环境→包管理器候选集（编译期，R-14 组合校验；D-27）。
// 候选首项为该环境的默认管理器（请求省略 manager 时取用）。
var packageManagersByEnv = map[string][]string{
	storeenv.EnvPHPFPM: {storeenv.ManagerDistro, storeenv.ManagerPecl},
	storeenv.EnvPython: {storeenv.ManagerPip},
	storeenv.EnvNode:   {storeenv.ManagerNpm, storeenv.ManagerBun, storeenv.ManagerPnpm},
}

// peclNamePattern PECL 包名白名单（v1.12 D-38；首字符字母杜绝 - 选项注入）。
var peclNamePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.-]{0,63}$`)

// npmPackageNameRe npm 系包名白名单。首字符类排除 `-`：api D-29 给出的正则
// 首字符类写作 [a-z0-9-~]（含连字符），与其「首字符恒非 -」的自述矛盾——
// "-typescript" 这类名字会原样进入 argv 被当成 npm 选项；实现按不变量收窄
// （见 tasks.md 偏差登记）。
var npmPackageNameRe = regexp.MustCompile(`^(@[a-z0-9~][a-z0-9-._~]*/)?[a-z0-9~][a-z0-9-._~]*$`)

// packageNamePatterns 包名白名单（D-29 PACKAGE_NAME_PATTERNS；首字符恒非 `-`，
// 杜绝 argv 选项注入——进入命令参数前收窄，R-08 沿 ValidPkgVersion 先例）。
var packageNamePatterns = map[string]*regexp.Regexp{
	storeenv.ManagerPip:    regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9._-]*[A-Za-z0-9])?$`),
	storeenv.ManagerNpm:    npmPackageNameRe,
	storeenv.ManagerBun:    npmPackageNameRe,
	storeenv.ManagerPnpm:   npmPackageNameRe,
	storeenv.ManagerDistro: regexp.MustCompile(`^php([0-9.]+)?-[a-z0-9][a-z0-9.+-]{0,63}$`),
	storeenv.ManagerPecl:   peclNamePattern,
}

// validatePackageName 包名是否通过该管理器的白名单（不合 → AUTH_012
// field=packageName）。
func validatePackageName(manager, name string) bool {
	re, ok := packageNamePatterns[manager]
	if !ok || !re.MatchString(name) {
		return false
	}
	switch manager {
	case storeenv.ManagerPip:
		return len(name) <= 128 // PEP 503 规范名
	case storeenv.ManagerNpm, storeenv.ManagerBun, storeenv.ManagerPnpm:
		return len(name) <= 214
	}
	return true
}

// phpBaseExtNames PHP 运行时基础包（按去版本段后的扩展名匹配，D-27①）——主包
// 卸载属「环境卸载」不属扩展管理：不出现在清单、不可经包页签卸载（服务端拒绝）。
var phpBaseExtNames = map[string]bool{
	"common": true, "cli": true, "fpm": true, "cgi": true, "dev": true,
	"pear": true, "phpdbg": true, "embed": true,
}

// phpExtName 取 php-* 包去版本段后的扩展名与是否带版本段：php8.3-curl →
// (curl, true)；php-curl → (curl, false)；主包 php 与无扩展名的版本段包 → ("", …)。
func phpExtName(pkg string) (ext string, versioned bool) {
	name := strings.TrimPrefix(pkg, "php")
	if name == "" {
		return "", false
	}
	if name[0] >= '0' && name[0] <= '9' {
		i := strings.IndexByte(name, '-')
		if i < 0 {
			return "", true
		}
		return name[i+1:], true
	}
	return strings.TrimPrefix(name, "-"), false
}

// isPhpBasePackage 是否 PHP 运行时基础包（卸载目标命中 → AUTH_012 拒绝）。
func isPhpBasePackage(pkg string) bool {
	ext, _ := phpExtName(pkg)
	return ext == "" || phpBaseExtNames[ext]
}

// phpDisplayPackage 清单呈现过滤：滤基础包；apt 系只保留带版本段的真实扩展包
// （不带版本段的元包是指向真实包的空壳，单列会让同一扩展出现两行、卸掉空壳后
// 扩展仍在）；rpm 系无元包层按名全列。
func phpDisplayPackage(family, pkg string) bool {
	ext, versioned := phpExtName(pkg)
	if ext == "" || phpBaseExtNames[ext] {
		return false
	}
	return family != "apt" || versioned
}

// phpPanelDependencyExts phpMyAdmin 运行依赖的扩展（去版本段后的扩展名；apt
// 真实包 phpX.Y-mysql、元包 php-mysql，rpm 系 php-mysqlnd / php-pecl-zip）。
var phpPanelDependencyExts = map[string]bool{
	"mysql": true, "mysqli": true, "mysqlnd": true, "mbstring": true,
	"zip": true, "pecl-zip": true, "gd": true, "curl": true,
}

// 面板依赖包加重警示文案（D-30①，服务端单点维护——前端只呈现不复制）。
const (
	warnPM2             = "PM2 由面板随 Node 安装，用于应用管理的 Node 项目托管；卸载后 Node 项目将无法启动，可在环境管理升级 Node 补装"
	warnMongoExpress    = "mongo-express 是数据库工具集成部署的组件；卸载后该工具不可用，可到数据库工具页重新安装"
	warnNpm             = "npm 是 Node 自带的包管理器；卸载后无法再管理全局包，重新安装 Node 可恢复"
	warnManagerBody     = "%s 是经 npm 安装的包管理器；卸载后用它装的全局包无法再经面板管理，重新安装可恢复"
	warnPhpExt          = "该扩展是数据库工具 phpMyAdmin 的运行依赖；卸载后 phpMyAdmin 将不可用"
	warnPythonPackaging = "卸载后 Python 包管理本身将不可用"

	warnPM2En             = "PM2 is installed with Node by the panel to host Node projects in App Management; after uninstalling it Node projects cannot start — upgrade Node in Environment Management to add it back"
	warnMongoExpressEn    = "mongo-express is a component deployed by DB Tools; after uninstalling it that tool is unavailable — reinstall it on the DB Tools page"
	warnNpmEn             = "npm is Node's built-in package manager; after uninstalling it global packages can no longer be managed — reinstall Node to restore it"
	warnManagerBodyEn     = "%s is a package manager installed via npm; after uninstalling it global packages installed by it can no longer be managed in the panel — reinstall it to restore"
	warnPhpExtEn          = "This extension is a runtime dependency of the DB Tool phpMyAdmin; after uninstalling it phpMyAdmin will be unavailable"
	warnPythonPackagingEn = "After uninstalling it Python package management itself will be unavailable"
)

// packageContext 包管理请求的解析结论（前置链 D-27④：ENV_002 → ENV_009〔环境
// 不支持〕→ ENV_004 → AUTH_012 manager → ENV_009〔管理器未检出〕→ ENV_001
// 〔distro〕）。
type packageContext struct {
	entry      *CatalogEntry
	manager    string   // 解析后的管理器（入参为空取默认）
	candidates []string // 该环境的管理器候选集（managers[] 下发用）
	family     string   // distro 通道的发行版族（apt/dnf/yum）；其余管理器为空
	phpVersion string   // pecl 通道解析后的 PHP 版本（X.Y）；其余管理器为空
}

// resolvePackageContext 包管理请求前置链（list/install/upgrade/uninstall/
// versions 共用，PackageManagerResolver）。v1.12：manager=pecl 走 pecl 前置
// （仅 Debian/Ubuntu 且所选 PHP 版本已装 ENV_016，D-38）。
func (s *Service) resolvePackageContext(ctx context.Context, envType, manager, phpVersion string) (*packageContext, *errcode.Error) {
	entry := CatalogByType(envType)
	if entry == nil {
		return nil, errcodeInvalidEnvType()
	}
	cands := packageManagersByEnv[envType]
	if cands == nil {
		return nil, errcodePackageManagerUnavailable(envType, manager, i18n.T(ctx,
			"该环境不提供包与扩展管理", "This environment does not provide package and extension management"))
	}
	ch := s.pack.DetectChannel()
	if ch.Available {
		if _, inst, ok := s.probeInstalled(ctx, entry, ch.Family); ok && !inst {
			return nil, errcodeNotInstalled()
		}
	}
	if manager == "" {
		manager = cands[0]
	}
	if !strIn(cands, manager) {
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"manager", "包管理器与该环境不匹配", "Package manager does not match this environment"))
	}
	pc := &packageContext{entry: entry, manager: manager, candidates: cands}
	if manager == storeenv.ManagerDistro {
		if !ch.Available {
			return nil, errcodeChannelUnavailable(ctx, "包管理器不可用（未检出 apt/dnf/yum）")
		}
		pc.family = ch.Family
		return pc, nil
	}
	if manager == storeenv.ManagerPecl {
		ver, ec := s.ensurePeclReady(ctx, envType, phpVersion)
		if ec != nil {
			return nil, ec
		}
		pc.phpVersion = ver
		return pc, nil
	}
	if _, ok := s.packageManagerVersion(ctx, manager); !ok {
		zh := "未检出 " + manager + "（命令不在 PATH 中）"
		en := "Command not found: " + manager + " (not in PATH)"
		if manager == storeenv.ManagerPip {
			zh = "未检出 pip（python3 -m pip 不可用，可先升级 Python 环境补齐）"
			en = "pip not found (python3 -m pip is unavailable; upgrade the Python environment to add it)"
		}
		return nil, errcodePackageManagerUnavailable(envType, manager, i18n.T(ctx, zh, en))
	}
	return pc, nil
}

// packageManagerVersion 管理器检出与版本（D-27③：LookPath + --version；pip 经
// ProbePipAvailable——不依赖 pip3 独立可执行名，version 为 nil）。
func (s *Service) packageManagerVersion(ctx context.Context, manager string) (version *string, available bool) {
	switch manager {
	case storeenv.ManagerNpm, storeenv.ManagerBun, storeenv.ManagerPnpm:
		if v, ok := s.pack.ProbeManagerVersion(ctx, manager); ok {
			return &v, true
		}
	case storeenv.ManagerPip:
		if ok, err := s.pack.ProbePipAvailable(ctx); err == nil && ok {
			return nil, true
		}
	}
	return nil, false
}

// resolveListFallback 清单请求省略 manager 且默认管理器未检出时的回退：依次试其余
// 候选管理器，取第一个检出的（如 npm 缺席而 bun 在）；都不可用返回原错误。只用于
// 清单——变更类接口省略 manager 即默认管理器，不替用户换通道装包。
func (s *Service) resolveListFallback(ctx context.Context, envType string, orig *errcode.Error) (*packageContext, *errcode.Error) {
	cands := packageManagersByEnv[envType]
	if len(cands) < 2 || orig.Symbol() != errcode.ErrEnvPackageManagerUnavailable.Symbol() {
		return nil, orig
	}
	for _, m := range cands[1:] {
		if pc, ec := s.resolvePackageContext(ctx, envType, m, ""); ec == nil {
			return pc, nil
		}
	}
	return nil, orig
}

// rawPackageEntries 未过滤的已装包条目（清单与已装判定的同一事实源——已装校验
// 不经显示过滤后的清单，元包/基础包在包数据库里同样算已装，D-27①/D-29）。
// note 为如实注记（清单命令非 0 退出但输出可解析等），无注记为空串。
func (s *Service) rawPackageEntries(ctx context.Context, pc *packageContext) (entries []envpack.PkgEntry, note string, err error) {
	switch pc.manager {
	case storeenv.ManagerDistro:
		entries, err = s.pack.ListInstalledPhpPackages(ctx, pc.family)
	case storeenv.ManagerPip:
		entries, err = s.pack.PipList(ctx)
	case storeenv.ManagerNpm:
		entries, err = s.pack.NpmListGlobal(ctx)
	case storeenv.ManagerBun:
		entries, err = s.pack.BunListGlobal(ctx)
	case storeenv.ManagerPnpm:
		entries, err = s.pack.PnpmListGlobal(ctx)
	case storeenv.ManagerPecl:
		entries, err = s.pack.ListPeclPackages(ctx, pc.phpVersion)
	}
	var ln *envpack.ListNote
	if errors.As(err, &ln) {
		return ln.Entries, ln.Note, nil
	}
	return entries, "", err
}

// pipCanonicalName PEP 503 规范名（小写；_ . 归一为 -，连续分隔符合并）——pip
// 清单回显的名称大小写可能与安装时输入不同，已装判定按规范名比对。
func pipCanonicalName(name string) string {
	lower := strings.ToLower(name)
	for _, sep := range []string{"_", "."} {
		lower = strings.ReplaceAll(lower, sep, "-")
	}
	for strings.Contains(lower, "--") {
		lower = strings.ReplaceAll(lower, "--", "-")
	}
	return lower
}

// installedPackageVersion 包已装判定与当前版本（升级/卸载/切换前置 ENV_012；
// 版本列表的 relation 基准）。查询失败按未装处理（变更前置保守拒绝）。
func (s *Service) installedPackageVersion(ctx context.Context, pc *packageContext, name string) (string, bool) {
	if pc.manager == storeenv.ManagerDistro {
		v, inst, err := s.pack.QueryInstalled(ctx, pc.family, name)
		return v, err == nil && inst
	}
	entries, _, err := s.rawPackageEntries(ctx, pc)
	if err != nil {
		return "", false
	}
	if pc.manager == storeenv.ManagerPip {
		want := pipCanonicalName(name)
		for _, e := range entries {
			if pipCanonicalName(e.Name) == want {
				return e.Version, true
			}
		}
		return "", false
	}
	for _, e := range entries {
		if e.Name == name {
			return e.Version, true
		}
	}
	return "", false
}

// ---- DTO（api §4.3.4）----

// PackageManagerDTO GET /env/package/list 的 managers[] 项（恒下发全候选集含
// 不可用项——前端二级页签只渲染 available 项；distro/pip 的版本不经二进制查询
// 为 null）。
type PackageManagerDTO struct {
	Manager   string  `json:"manager"`
	Available bool    `json:"available"`
	Version   *string `json:"version"`
}

// PackageEntryDTO packages[] 项（warning=命中面板依赖包且面板实际在用时的加重
// 警示文案，未命中或不在用为 null——D-30，用户裁决「按实际使用情况判断」）。
type PackageEntryDTO struct {
	Name    string  `json:"name"`
	Version string  `json:"version"`
	Warning *string `json:"warning"`
}

// PackageListData GET /env/package/list 响应。
type PackageListData struct {
	EnvType  string              `json:"envType"`
	Manager  string              `json:"manager"`
	Managers []PackageManagerDTO `json:"managers"`
	Packages []PackageEntryDTO   `json:"packages"`
	// LoadedExtensions php_fpm 的 php -m 已加载扩展清单；非 php_fpm 或 php CLI
	// 缺席为 null（不归 ENV_009，不影响包清单）。
	LoadedExtensions []string `json:"loadedExtensions"`
	// ExternallyManaged PEP 668 标记探测结论：python 为 true/false，其余环境 null。
	ExternallyManaged *bool   `json:"externallyManaged"`
	Note              *string `json:"note"`
	GeneratedAt       string  `json:"generatedAt"`
}

// PackageList GET /env/package/list（D-27）：管理器候选集探测 → 按解析出的管理器
// 查询清单 → distro 呈现过滤 → 面板依赖包警示（按实际使用情况）→ php -m 参考区
// 与 PEP 668 结论。清单为空 → packages=[] + note（非错误）。
func (s *Service) PackageList(ctx context.Context, envType, manager string, phpVersion ...string) (*PackageListData, error) {
	if CatalogByType(envType) == nil {
		return nil, errcodeInvalidEnvType()
	}
	pv, pvErr := s.validatePackagePHPVersionFor(ctx, envType, manager, firstOpt(phpVersion))
	if pvErr != nil {
		return nil, pvErr
	}
	pc, ec := s.resolvePackageContext(ctx, envType, manager, pv)
	if ec != nil && manager == "" {
		// 省略 manager 且默认管理器未检出：退到第一个检出的候选管理器
		pc, ec = s.resolveListFallback(ctx, envType, ec)
	}
	if ec != nil {
		return nil, ec
	}
	managers := make([]PackageManagerDTO, 0, len(pc.candidates))
	for _, m := range pc.candidates {
		item := PackageManagerDTO{Manager: m}
		switch m {
		case storeenv.ManagerDistro:
			item.Available = pc.family != ""
		case storeenv.ManagerPecl:
			item.Available = s.peclAvailable(ctx, pv)
		default:
			item.Version, item.Available = s.packageManagerVersion(ctx, m)
		}
		managers = append(managers, item)
	}
	entries, note, err := s.rawPackageEntries(ctx, pc)
	switch {
	case errors.Is(err, envpack.ErrListUnparsed):
		entries, note = nil, i18n.T(ctx, "未能解析包清单输出", "Failed to parse package list output") // bun 文本格式不识别：空清单 + note 不虚构
	case errors.Is(err, envpack.ErrPnpmHomeUnresolved):
		return nil, errcodePackageManagerUnavailable(envType, pc.manager, i18n.T(ctx,
			"服务环境未设置 PNPM_HOME，无法确定 pnpm 全局目录",
			"The service environment does not set PNPM_HOME; cannot determine the pnpm global directory"))
	case err != nil:
		return nil, errcode.ErrEnvPackageListFailed.WithData(map[string]any{
			"reason": i18n.T(ctx,
				"包清单命令执行失败或超时："+firstLineOf(err.Error()),
				"Package list command failed or timed out: "+firstLineOf(err.Error()))})
	}
	snap := s.panelUsageSnapshotOf(ctx)
	packages := make([]PackageEntryDTO, 0, len(entries))
	for _, e := range entries {
		if pc.manager == storeenv.ManagerDistro && !phpDisplayPackage(pc.family, e.Name) {
			continue
		}
		// v1.11 D-36 ④：带 phpVersion 时 distro 清单限定为该版本（php{X.Y}-*）。
		if pc.manager == storeenv.ManagerDistro && pv != "" && !strings.HasPrefix(e.Name, "php"+pv+"-") {
			continue
		}
		packages = append(packages, PackageEntryDTO{
			Name: e.Name, Version: e.Version,
			Warning: panelDependencyWarningCtx(ctx, pc.manager, e.Name, snap),
		})
	}
	if len(packages) == 0 && note == "" {
		note = i18n.T(ctx, "清单为空", "The list is empty")
	}
	data := &PackageListData{
		EnvType: envType, Manager: pc.manager, Managers: managers, Packages: packages,
		GeneratedAt: formatTS(s.clock()),
	}
	if note != "" {
		data.Note = &note
	}
	if envType == storeenv.EnvPHPFPM {
		if mods, err := s.pack.PhpLoadedModules(ctx); err == nil {
			data.LoadedExtensions = mods
		}
	}
	if envType == storeenv.EnvPython {
		em := s.pack.ExternallyManagedPython(ctx)
		data.ExternallyManaged = &em
	}
	return data, nil
}

// panelUsageSnapshot 一次清单请求内的面板使用情况快照（D-30②）。
type panelUsageSnapshot struct {
	nodeProjects bool
	mongoExpress bool
	phpMyAdmin   bool
}

// panelUsageSnapshotOf 读取面板使用情况：读契约未装配或读取失败 → 对应项保守
// 按「在用」（宁多警示不漏警示）。
func (s *Service) panelUsageSnapshotOf(ctx context.Context) panelUsageSnapshot {
	snap := panelUsageSnapshot{nodeProjects: true, mongoExpress: true, phpMyAdmin: true}
	if s.panelUsage == nil {
		return snap
	}
	if v, err := s.panelUsage.HasNodeProjects(ctx); err == nil {
		snap.nodeProjects = v
	}
	if v, err := s.panelUsage.ToolDeployed(ctx, storedbt.ToolMongoExpress); err == nil {
		snap.mongoExpress = v
	}
	if v, err := s.panelUsage.ToolDeployed(ctx, storedbt.ToolPHPMyAdmin); err == nil {
		snap.phpMyAdmin = v
	}
	return snap
}

// panelDependencyWarning 面板依赖包加重警示（PanelDependencyJudge，D-30）：命中
// 编译期清单**且面板实际在用**才给文案——pm2 ⇔ 存在 Node 项目；mongo-express /
// PHP 扩展 ⇔ 对应数据库工具已部署；包管理器自身与本体恒在用。仅加重警示，
// 服务端不硬阻断（知情决策沿 ⚠️A6）。
func panelDependencyWarning(manager, name string, snap panelUsageSnapshot) *string {
	return panelDependencyWarningCtx(context.Background(), manager, name, snap)
}

func panelDependencyWarningCtx(ctx context.Context, manager, name string, snap panelUsageSnapshot) *string {
	var text string
	inUse := false
	switch manager {
	case storeenv.ManagerNpm, storeenv.ManagerBun, storeenv.ManagerPnpm:
		switch name {
		case "pm2":
			text, inUse = i18n.T(ctx, warnPM2, warnPM2En), snap.nodeProjects
		case "mongo-express":
			text, inUse = i18n.T(ctx, warnMongoExpress, warnMongoExpressEn), snap.mongoExpress
		case "npm":
			text, inUse = i18n.T(ctx, warnNpm, warnNpmEn), true
		case "bun":
			text, inUse = i18n.T(ctx,
				fmt.Sprintf(warnManagerBody, "bun"), fmt.Sprintf(warnManagerBodyEn, "bun")), true
		case "pnpm":
			text, inUse = i18n.T(ctx,
				fmt.Sprintf(warnManagerBody, "pnpm"), fmt.Sprintf(warnManagerBodyEn, "pnpm")), true
		}
	case storeenv.ManagerPip:
		if name == "pip" || name == "setuptools" {
			text, inUse = i18n.T(ctx, warnPythonPackaging, warnPythonPackagingEn), true
		}
	case storeenv.ManagerDistro:
		if ext, _ := phpExtName(name); phpPanelDependencyExts[ext] {
			text, inUse = i18n.T(ctx, warnPhpExt, warnPhpExtEn), snap.phpMyAdmin
		}
	}
	if text == "" || !inUse {
		return nil
	}
	return &text
}

func strIn(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func firstLineOf(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return strings.TrimSpace(s)
}
