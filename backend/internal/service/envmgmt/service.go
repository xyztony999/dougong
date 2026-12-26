// Package envmgmt 是环境管理（env-mgmt，v0.1.2 用户反馈第 4 项新模块）应用
// 服务（api-env-mgmt.md）：EnvCatalog 编译期目录与映射（D-02）、实时探测投影
// （D-01）、异步变更任务（D-04：创建即触发 worker、同环境互斥 I-01、重启恢复
// I-04）、升级=重装幂等（D-05）、官方仓库代配（D-06）、卸载保守（D-07）、
// 输出尾部采集（D-08）、服务操作复用 SysdGateway（D-09）、超时与最小权限
// （D-10）。env_install_task 为唯一持久化聚合根（store/envmgmt）；环境条目
// 实况零台账。
package envmgmt

import (
	"context"
	"fmt"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/envpack"
	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
)

// SysdGateway 是 systemd 通道契约（service-mgmt SysdGateway 共享适配层，D-09；
// 接口随消费者——*sysd.Gateway 实现，接口化供测试注入替身，沿 app-mgmt 先例）。
type SysdGateway interface {
	GetUnit(ctx context.Context, name string) (sysd.UnitDetail, error)
	ListUnits(ctx context.Context) ([]sysd.UnitSnapshot, error)
	StartUnit(ctx context.Context, name string) (sysd.JobResult, error)
	StopUnit(ctx context.Context, name string) (sysd.JobResult, error)
	RestartUnit(ctx context.Context, name string) (sysd.JobResult, error)
	EnableUnit(ctx context.Context, name string) error
	DisableUnit(ctx context.Context, name string) error
}

// Service 是环境管理门面（10 接口业务承载）。
type Service struct {
	pack       *envpack.Gateway
	sysd       SysdGateway
	store      *storeenv.Store
	clock      func() time.Time
	taskOutput *outputRing      // 采集回调（worker 内存态 ring 挂钩，D-08）
	bootstrap  BootstrapGateway // db-mgmt 安装后配置就绪 OHS（v1.2，D-15；nil=未装配）
	cfs        configFS         // 配置文件 IO（测试注入；生产 os/exec）
	taskPins   sync.Map         // taskID → taskPin（指定版本 / 跨大版本 / 清数据路径；面板重启时在途任务会标 failed，不必落库）
	pkgPins    sync.Map         // package taskID → pkgTaskPin（v1.12 pecl 通道按 PHP 版本寻址；重启后不续跑）
	upgCache   *upgradeCache    // C5 新版本检测结论缓存（D-24：TTL 600s + 单飞合并）
	// panelUsage 面板依赖包卸载警示的在用判定读契约（v1.9 D-30；nil=未装配 →
	// 保守按在用）。启动期经 SetPanelUsage 注入，其后只读。
	panelUsage PanelUsageGateway
	// goos 运行平台（runtime.GOOS）——仅 profile.packageSupported 一个字段用到
	// （非 Linux 隐藏「包与扩展」页签，D-32），接口侧不做平台特判。
	goos string
	// phpUsage PHP 版本卸载在用守卫读契约（v1.11 D-35；site-mgmt 提供，main 装配
	// 注入；nil=未装配 → 保守按 usage_unknown 拒绝）。
	phpUsage PhpVersionUsageGateway
	// dataDir 面板数据目录（B.2-1 外部环境登记侧车文件 env-external-registry.json
	// 落位；main/CLI 经 Options.DataDir 或 SetDataDir 注入，空=仅内存态不落盘）。
	dataDir string
	// extMu 保护外部环境登记侧车文件的读改写（进程内串行；跨进程靠原子 rename）。
	extMu sync.Mutex
}

// Options 构造选项（taskOutput 为测试注入钩子，生产用默认内存 ring；Bootstrap
// 为 db-mgmt OHS 消费注入，v1.2；DataDir 为 B.2-1 外部环境登记侧车落位）。
type Options struct {
	Clock           func() time.Time
	TaskOutput      *outputRing
	Bootstrap       BootstrapGateway
	ConfigFS        *ConfigFS
	PhpVersionUsage PhpVersionUsageGateway
	DataDir         string
}

// New 构造服务。
func New(pack *envpack.Gateway, sysdGw SysdGateway, store *storeenv.Store, opts Options) *Service {
	s := &Service{pack: pack, sysd: sysdGw, store: store, clock: time.Now, taskOutput: opts.TaskOutput, bootstrap: opts.Bootstrap,
		upgCache: newUpgradeCache(), goos: runtime.GOOS, phpUsage: opts.PhpVersionUsage, dataDir: opts.DataDir}
	if s.clock == nil {
		s.clock = time.Now
	}
	if s.taskOutput == nil {
		s.taskOutput = newOutputRing()
	}
	s.cfs = prodConfigFS()
	if opts.ConfigFS != nil {
		s.cfs = opts.ConfigFS.asFS()
	}
	return s
}

// ---- 目录（D-02 编译期常量，⚠️A1/A7；v1.1 七环境+多候选+单元全名）----

// CatalogEntry 是环境目录条目（显示元数据 + 发行版映射）。
type CatalogEntry struct {
	Type                string
	DisplayName         string
	Description         string
	UnitByFamily        map[string]string   // family → systemd 单元规范全名（⚠️A8/D-13：含 .service 后缀——EnableUnitFiles DBus 契约无后缀补全）
	UnitPatternByFamily map[string]string   // family → 版本化单元解析正则（php-fpm apt 系 phpX.Y-fpm.service；空=无）
	PkgByFamily         map[string][]string // family → 有序候选包名（D-02 v1.1：检测任一命中/安装取首选/卸载移除命中者）
	ExtraPkgsByFamily   map[string][]string // family → 附加包（install/upgrade 随主包一并安装，best-effort；v0.1.15：PHP-FPM 必需扩展 mysqli/mbstring/zip/gd/curl，phpMyAdmin 依赖）
	VendorRepo          map[string]bool     // family → 是否需第三方官方源代配（D-06）
}

// Catalog 八环境静态目录（⚠️A1；v1.1 六→七 +MongoDB；v1.3 七→八 +Node
// 〔prd FR-08/⚠️A16〕；扩展走面板版本迭代）。
var Catalog = []CatalogEntry{
	{Type: storeenv.EnvNginx, DisplayName: "nginx",
		Description:  "高性能 Web 服务器与反向代理",
		UnitByFamily: map[string]string{"apt": "nginx.service", "dnf": "nginx.service", "yum": "nginx.service"},
		PkgByFamily:  map[string][]string{"apt": {"nginx"}, "dnf": {"nginx"}, "yum": {"nginx"}}},
	{Type: storeenv.EnvApache, DisplayName: "Apache",
		Description:  "Apache HTTP 服务器（httpd）",
		UnitByFamily: map[string]string{"apt": "apache2.service", "dnf": "httpd.service", "yum": "httpd.service"},
		PkgByFamily:  map[string][]string{"apt": {"apache2"}, "dnf": {"httpd"}, "yum": {"httpd"}}},
	{Type: storeenv.EnvDocker, DisplayName: "Docker",
		Description:  "容器运行时",
		UnitByFamily: map[string]string{"apt": "docker.service", "dnf": "docker.service", "yum": "docker.service"},
		PkgByFamily: map[string][]string{
			// 首选发行版原生 docker.io（W4 拍板）；检测兼容官方源自装 docker-ce 形态（D-02）。
			"apt": {"docker.io", "docker-ce"}, "dnf": {"docker-ce", "docker"}, "yum": {"docker-ce", "docker"}},
		VendorRepo: map[string]bool{"apt": false, "dnf": true, "yum": true}},
	{Type: storeenv.EnvMySQL, DisplayName: "MySQL",
		Description:  "MySQL 数据库服务器",
		UnitByFamily: map[string]string{"apt": "mysql.service", "dnf": "mysqld.service", "yum": "mysqld.service"},
		PkgByFamily: map[string][]string{
			// W3 拍板：MySQL 官方源不代配；检测兼容 mysql-community-server 自装形态。
			// mariadb-server 只作已装探测（发行版默认 MariaDB）。安装仍取首选 mysql-server。
			"apt": {"mysql-server", "mysql-community-server", "mariadb-server"},
			"dnf": {"mysql-server", "mysql-community-server", "mariadb-server"},
			"yum": {"mysql-server", "mysql-community-server", "mariadb-server"}}},
	{Type: storeenv.EnvRedis, DisplayName: "Redis",
		Description:  "Redis 内存数据库",
		UnitByFamily: map[string]string{"apt": "redis-server.service", "dnf": "redis.service", "yum": "redis.service"},
		PkgByFamily:  map[string][]string{"apt": {"redis-server"}, "dnf": {"redis"}, "yum": {"redis"}}},
	{Type: storeenv.EnvPHPFPM, DisplayName: "PHP-FPM",
		Description:  "PHP FastCGI 进程管理器",
		UnitByFamily: map[string]string{"apt": "php-fpm.service", "dnf": "php-fpm.service", "yum": "php-fpm.service"},
		// Ubuntu/Debian 实际单元带主版本号（php8.1-fpm.service 等）——GetUnit 落空时按
		// 前缀扫描 systemd ListUnits 全集解析（D-02 v1.1）。
		UnitPatternByFamily: map[string]string{"apt": `^php[0-9][0-9.]*-fpm\.service$`},
		PkgByFamily:         map[string][]string{"apt": {"php-fpm"}, "dnf": {"php-fpm"}, "yum": {"php-fpm"}},
		// phpMyAdmin 必需扩展（v0.1.15 实机修复：仅装 php-fpm 缺扩展致 DBT_001）。
		// apt 用元包（拉默认版本扩展）；RHEL 系 mysqli 经 php-mysqlnd，zip/curl 多内置
		// 于 php-common（best-effort 安装，缺失发行版包不阻断主包，worker 记日志）。
		// v0.7.1 订正（api D-30 代码对齐）：apt 系首项原写 php-mysqli——Ubuntu/Debian
		// 官方源无此包（真实元包为 php-mysql），自 v0.1.15 起一直 best-effort 失败。
		ExtraPkgsByFamily: map[string][]string{
			"apt": {"php-mysql", "php-mbstring", "php-zip", "php-gd", "php-curl"},
			"dnf": {"php-mysqlnd", "php-mbstring", "php-gd"},
			"yum": {"php-mysqlnd", "php-mbstring", "php-gd"},
		}},
	{Type: storeenv.EnvMongoDB, DisplayName: "MongoDB",
		Description:  "MongoDB 文档数据库",
		UnitByFamily: map[string]string{"apt": "mongod.service", "dnf": "mongod.service", "yum": "mongod.service"},
		PkgByFamily:  map[string][]string{"apt": {"mongodb-org"}, "dnf": {"mongodb-org"}, "yum": {"mongodb-org"}},
		// mongodb-org 不在任何发行版官方源——三系均需第三方官方仓库代配（⚠️A10，W1/W2 拍板）。
		VendorRepo: map[string]bool{"apt": true, "dnf": true, "yum": true}},
	{Type: storeenv.EnvNode, DisplayName: "Node.js",
		Description: "Node.js 运行时（LTS 22.x 轨道，npm 随包供给）",
		// ⚠️A17 运行时型无服务单元：单元映射空——EnvList 不发起单元查询、
		// 服务态/自启态 null 如实；ServiceOp 对 node 如实拒绝（不在操作对象集）。
		UnitByFamily: map[string]string{},
		// nodejs 三系包名同（NodeSource 仓库）；npm 随 nodejs 包不单独安装（FR-08①）。
		PkgByFamily: map[string][]string{"apt": {"nodejs"}, "dnf": {"nodejs"}, "yum": {"nodejs"}},
		// NodeSource 官方源三系代配（⚠️A16，沿 ⚠️A10 同构机制；LTS 轨道编译期钉死）。
		VendorRepo: map[string]bool{"apt": true, "dnf": true, "yum": true}},
	// v1.4 Python 环境条目（prd FR-09/⚠️A18：八→九环境；发行版仓库包无第三方
	// 源代配——探测候选 apt python3/python3-venv/python3-pip 三包〔Debian 系 venv
	// 支撑需 python3-venv〕、rpm 系 python3 自含；运行时型 ⚠️A17 同构；venv/pip
	// 能力位经 PythonReadiness OHS 供 app-mgmt 消费）。v1.4a 缺陷修复（实机 RHEL：
	// python3 预装→「已装」态 pip 永远缺位）：主包 PkgByFamily 仅承载探测候选
	// （安装取首选 python3）；venv/pip 支撑包移入 ExtraPkgsByFamily（worker
	// install/upgrade 后 best-effort 补装——「已装但不完整」经升级动作即可补齐，
	// 沿 phpMyAdmin PHP 扩展先例）。
	{Type: storeenv.EnvPython, DisplayName: "Python",
		Description:  "Python 运行时（发行版仓库包，含 venv/pip 支撑）",
		UnitByFamily: map[string]string{},
		PkgByFamily: map[string][]string{
			"apt": {"python3"}, "dnf": {"python3"}, "yum": {"python3"}},
		ExtraPkgsByFamily: map[string][]string{
			"apt": {"python3-venv", "python3-pip"},
			"dnf": {"python3-pip"}, "yum": {"python3-pip"}}},
	// v0.8 PostgreSQL：发行版仓库包，不代配第三方源（与 MySQL 同口径）。
	// apt 的服务器元包就是 postgresql。dnf/yum 上 postgresql 只是客户端，
	// 装它起不了服务，所以安装首选 postgresql-server。
	{Type: envPostgreSQL, DisplayName: "PostgreSQL",
		Description:  "PostgreSQL 数据库服务器",
		UnitByFamily: map[string]string{"apt": "postgresql.service", "dnf": "postgresql.service", "yum": "postgresql.service"},
		PkgByFamily: map[string][]string{
			"apt": {"postgresql"},
			"dnf": {"postgresql-server"},
			"yum": {"postgresql-server"}}},
}

// envPostgreSQL 环境目录取值（迁移 034 起任务台账可以记录它）。
const envPostgreSQL = storeenv.EnvPostgreSQL

// CatalogByType 目录索引。
func CatalogByType(envType string) *CatalogEntry {
	for i := range Catalog {
		if Catalog[i].Type == envType {
			return &Catalog[i]
		}
	}
	return nil
}

// installedPkg 多候选已装探测（D-02/D-14）：逐候选查询，任一命中返回该候选
// 包名与版本（found=true）；全部候选确定性未装 found=false/probeOK=true；
// 任一候选探测真错误且无命中 probeOK=false（条目级「探测不可用」，非未装）。
func (s *Service) installedPkg(ctx context.Context, e *CatalogEntry, family string) (pkg, version string, found, probeOK bool) {
	anyErr := false
	for _, p := range e.PkgByFamily[family] {
		v, inst, err := s.pack.QueryInstalled(ctx, family, p)
		if err != nil {
			anyErr = true // 真错误（超时/通道异常）——不与「未装」混同（W1 缺陷 2）
			continue
		}
		if inst {
			return p, v, true, true
		}
	}
	return "", "", false, !anyErr
}

// probeInstalled installedPkg 的投影（EnvList/Install/ServiceOp/EnvStatus 用）。
// version 为指针（nil=版本不可知如实——Node 运行时型版本经 node --version
// 查询〔FR-08②〕，二进制缺席不虚构版本；包数据库版本非运行时呈现口径）。
func (s *Service) probeInstalled(ctx context.Context, e *CatalogEntry, family string) (version *string, installed, ok bool) {
	_, v, found, probeOK := s.installedPkg(ctx, e, family)
	if !found || !probeOK {
		return nil, found, probeOK
	}
	if e.Type == storeenv.EnvNode {
		if bv, err := s.pack.BinaryVersion(ctx, "node"); err == nil {
			bv = strings.TrimPrefix(strings.TrimSpace(bv), "v")
			return &bv, true, true
		}
		return nil, true, true // 已装（包数据库判定）但版本查询不可用→null 如实
	}
	if e.Type == storeenv.EnvPHPFPM {
		// v1.11 D-33 ⑥：已装 = 元包 php-fpm 已装 ∪ 任一 phpX.Y-fpm 已装。
		// 元包已命中时不追加额外探测命令（version 由 EnvList 的 phpVersions
		// 分支以已装最高版本覆盖）；元包未命中或探测失败时再查版本化包。
		if found && probeOK {
			return &v, true, true
		}
		if facts, lerr := s.pack.ListPhpVersions(ctx, family); lerr == nil && len(facts) > 0 {
			hv := facts[0].Version
			for _, f := range facts[1:] {
				if comparePHPVersionStrings(f.Version, hv) > 0 {
					hv = f.Version
				}
			}
			return &hv, true, true
		}
	}
	return &v, true, true
}

// EnvStatus 环境实况读契约 OHS（v1.3 提供，prd FR-08⑤/api-db-tools D-18：
// db-tools 依赖就绪度数据源——PHP-FPM/Node/nginx 已装态与版本，进程内单向
// 被消费）。probeOK=false=通道不可用/探测真错误（调用方按「就绪不可确认」
// 保守处理，不与「未装」混同，D-01 三态同口径）。
func (s *Service) EnvStatus(ctx context.Context, envType string) (installed bool, version string, probeOK bool) {
	entry := CatalogByType(envType)
	if entry == nil {
		return false, "", false
	}
	// v1.14 B.2-1：外部（宝塔装）登记环境纳入环境实况读契约（即便系统包数据库
	// 无对应包，已接管的外部服务仍按已装呈现）。
	if ext, ok := s.externalEnvFor(ctx, envType); ok {
		return true, ext.Version, true
	}
	ch := s.pack.DetectChannel()
	if !ch.Available {
		return false, "", false
	}
	ver, inst, ok := s.probeInstalled(ctx, entry, ch.Family)
	if !ok {
		return false, "", false
	}
	if ver != nil {
		return inst, *ver, true
	}
	return inst, "", true
}

// unitFor 解析环境在目标族的实际 systemd 单元（规范全名）：字面映射名 GetUnit
// 命中即用；php-fpm apt 系版本化单元经 ListUnits 正则扫描解析；解析失败仍
// 返回映射全名（下发供呈现，操作时 systemd 如实报 ENV_006）。
func (s *Service) unitFor(ctx context.Context, e *CatalogEntry, family string) (unit string, detail sysd.UnitDetail, ok bool) {
	// v1.14 B.2-1：外部环境登记携带的启停单元优先（宝塔装服务单元名与发行版
	// 标准单元可能不同，纳入观测与服务运维须用被接管服务的真实单元）。
	if extUnit := s.externalUnitFor(ctx, e.Type); extUnit != "" {
		if d, err := s.sysd.GetUnit(ctx, extUnit); err == nil {
			if d.LoadState != "not-found" && d.LoadState != "" {
				return extUnit, d, true
			}
			return extUnit, d, false
		}
		return extUnit, sysd.UnitDetail{}, false
	}
	lit := e.UnitByFamily[family]
	if alt := s.mariadbUnit(ctx, e, family); alt != "" {
		lit = alt
	}
	var litDetail sysd.UnitDetail
	litErr := true
	if lit != "" {
		if d, err := s.sysd.GetUnit(ctx, lit); err == nil {
			litDetail, litErr = d, false
		}
	}
	pattern := e.UnitPatternByFamily[family]
	var units []sysd.UnitSnapshot
	if pattern != "" {
		if u, err := s.sysd.ListUnits(ctx); err == nil {
			units = u
		}
	}
	name, found := resolveUnitName(lit, litDetail, litErr, pattern, units)
	if !found {
		return lit, sysd.UnitDetail{}, false
	}
	if name == lit && !litErr {
		return lit, litDetail, true
	}
	if d, err := s.sysd.GetUnit(ctx, name); err == nil {
		return name, d, true
	}
	return name, sysd.UnitDetail{}, false
}

// resolveUnitName 纯函数单元名解析（v0.1.15 实机修复可测缝）：字面映射名装载态
// 有效（loaded，非 not-found/空）即用；否则按版本化正则在 ListUnits 全集扫描首个
// 匹配名。**关键：LoadUnit 对不存在的单元也返回对象路径（LoadState="not-found"，
// err==nil）——须排除 not-found/空，否则字面名「假命中」跳过版本化扫描**（apt
// php-fpm.service 不存在〔真实单元 phpX.Y-fpm.service〕致 StartUnit unit not found）。
// litErr=GetUnit(lit) 是否出错。返回解析名与是否命中（命中后调用方再 GetUnit 取详情）。
func resolveUnitName(lit string, litDetail sysd.UnitDetail, litErr bool, pattern string, units []sysd.UnitSnapshot) (string, bool) {
	if lit != "" && !litErr && litDetail.LoadState != "not-found" && litDetail.LoadState != "" {
		return lit, true
	}
	if pattern != "" {
		if re, cerr := regexp.Compile(pattern); cerr == nil {
			for _, un := range units {
				if re.MatchString(un.Name) {
					return un.Name, true
				}
			}
		}
	}
	return lit, false
}

// unitServiceStates 由单元详情映射服务态指针（纯函数可测）。
// LoadUnit 对系统上不存在的单元也返回对象路径（LoadState="not-found"、
// ActiveState="inactive"）——此形态服务态如实为 null（v0.1.4 实机教训：
// 未装环境曾因此显示「已停止/自启关」）；已装载单元正常映射运行/自启指针。
func unitServiceStates(d sysd.UnitDetail) (running, enabled *bool) {
	if d.LoadState == "not-found" || d.LoadState == "" {
		return nil, nil
	}
	r, e := d.ActiveState == "active", d.EnabledState == "enabled"
	return &r, &e
}

// ---- EnvList（D-01 实时探测投影；v1.1 三态如实）----

// EnvList GET /env/env/list：通道探测 → 逐条目实况探测（版本/服务状态）→
// 在途任务标记（I-01 查询）。三态（D-01/⚠️A9）：通道不可用=全条目
// installed/version=null（页头横幅承载语义）；条目级探测真错误=该条目 null；
// 未装（含包名不在包数据库形态）=installed=false。
func (s *Service) EnvList(ctx context.Context) (*EnvListData, error) {
	ch := s.pack.DetectChannel()
	inFlight := map[string]int64{}
	if tasks, err := s.store.Task().InFlightAll(ctx); err == nil {
		for _, t := range tasks {
			inFlight[t.EnvType] = t.ID
		}
	}
	items := make([]EnvItem, 0, len(Catalog))
	for i := range Catalog {
		e := &Catalog[i]
		item := EnvItem{
			EnvType: e.Type, DisplayName: e.DisplayName, Description: e.Description,
			Installed: nil, Version: nil, ServiceRunning: nil, ServiceEnabled: nil,
			PHPVersions: []string{},
		}
		if id, ok := inFlight[e.Type]; ok {
			v := id
			item.RunningTaskID = &v
		}
		if ch.Available {
			if ver, inst, ok := s.probeInstalled(ctx, e, ch.Family); !ok {
				// 探测真错误：保持 nil（条目级「探测不可用」，D-14/I-06）。
			} else if inst {
				installed := true
				item.Installed = &installed
				item.Version = ver
			} else {
				installed := false
				item.Installed = &installed
			}
		}
		// v1.14 B.2-1：环境来源维度（external_bt / standard）与环境实况合并。
		// 已接管的外部（宝塔装）服务即使不在系统包数据库也按已装呈现；标准版
		// 包探测已装为 standard；未装/探测不可用保持 null。
		if ext, hasExt := s.externalEnvFor(ctx, e.Type); hasExt {
			src := ext.Source
			item.Source = &src
			installed := true
			item.Installed = &installed
			if strings.TrimSpace(ext.Version) != "" {
				v := strings.TrimSpace(ext.Version)
				item.Version = &v
			}
			if item.UnitName == "" && strings.TrimSpace(ext.ServiceUnit) != "" {
				item.UnitName = strings.TrimSpace(ext.ServiceUnit)
			}
		} else if item.Installed != nil && *item.Installed {
			src := ExternalEnvSourceStandard
			item.Source = &src
		}
		if e.Type == storeenv.EnvPHPFPM {
			// v1.11 D-33 ⑦：php_fpm 条目 +phpVersions / defaultPhpVersion / multiVersionSupported。
			platSupported := false
			if ch.Available {
				if facts, lerr := s.pack.ListPhpVersions(ctx, ch.Family); lerr == nil && len(facts) > 0 {
					versions := phpFactsVersions(facts)
					item.PHPVersions = versions
					hv := phpHighestVersion(facts)
					if hv != "" {
						v := hv
						item.DefaultPHPVersion = &v
						if item.Installed != nil && *item.Installed {
							item.Version = &v // 条目 version = 默认版本（已装最高，D-33 ⑥）
						}
					}
				}
			}
			plat := s.phpPlatform(ctx)
			platSupported = plat.Supported
			item.MultiVersionSupported = &platSupported
		}
		if item.Installed != nil && *item.Installed {
			item.DisplayName = s.mysqlDisplayName(ctx, e, ch.Family)
		}
		if unit, d, ok := s.unitFor(ctx, e, ch.Family); unit != "" {
			item.UnitName = unit
			if ok {
				running, enabled := unitServiceStates(d)
				if running != nil {
					item.ServiceRunning, item.ServiceEnabled = running, enabled
				}
			}
			// 单元不可解析（非 service 等）：ServiceRunning/Enabled 保持 nil——
			// 探测失败≠false（如实区分）。
		}
		items = append(items, item)
	}
	return &EnvListData{
		Channel: ChannelDTO{Family: ch.Family, Available: ch.Available},
		Items:   items, GeneratedAt: formatTS(s.clock()),
	}, nil
}

// ---- Install / Uninstall（D-04 异步任务）----

// Install POST /env/env/install：通道（ENV_001）→ envType（ENV_002）→ 互斥
// （ENV_003）→ action 实况判定（D-05）→ 创建 pending 与发起审计同事务 →
// worker goroutine 异步执行（创建即触发，非轮询调度）。
func (s *Service) Install(ctx context.Context, actor *authsvc.Identity, envType, version string) (*TaskCreatedData, error) {
	entry := CatalogByType(envType)
	if entry == nil {
		return nil, errcodeInvalidEnvType()
	}
	if version != "" && !envpack.ValidPkgVersion(version) {
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"version", "版本号不合法", "Invalid version"))
	}
	ch := s.pack.DetectChannel()
	if !ch.Available {
		return nil, errcodeChannelUnavailable(ctx, "包管理器不可用（未检出 apt/dnf/yum）")
	}
	action := storeenv.ActionInstall
	if _, inst, ok := s.probeInstalled(ctx, entry, ch.Family); ok && inst {
		action = storeenv.ActionUpgrade // D-05：已装（多候选任一命中）=升级
	}
	detail := map[string]any{"envType": envType, "action": action}
	if version != "" {
		detail["version"] = version
	}
	taskID, err := s.createTask(ctx, actor, envType, action,
		auditActionFor(action, false), detail)
	if err != nil {
		return nil, err
	}
	if version != "" {
		s.rememberPin(taskID, taskPin{Version: version})
	}
	s.dispatchWorker(taskID)
	return &TaskCreatedData{TaskID: taskID, Action: action}, nil
}

// Uninstall POST /env/env/uninstall：已装前置（ENV_004，多候选任一命中；探测
// 失败同样拒绝——破坏性操作保守）→ 创建任务（强确认归前端 D-07；服务端知情
// 决策不硬阻断）。
func (s *Service) Uninstall(ctx context.Context, actor *authsvc.Identity, envType string) (*TaskCreatedData, error) {
	entry := CatalogByType(envType)
	if entry == nil {
		return nil, errcodeInvalidEnvType()
	}
	ch := s.pack.DetectChannel()
	if !ch.Available {
		return nil, errcodeChannelUnavailable(ctx, "包管理器不可用（未检出 apt/dnf/yum）")
	}
	if _, _, found, ok := s.installedPkg(ctx, entry, ch.Family); !ok || !found {
		return nil, errcodeNotInstalled()
	}
	taskID, err := s.createTask(ctx, actor, envType, storeenv.ActionUninstall,
		auditActionFor(storeenv.ActionUninstall, false), map[string]any{"envType": envType})
	if err != nil {
		return nil, err
	}
	s.dispatchWorker(taskID)
	return &TaskCreatedData{TaskID: taskID, Action: storeenv.ActionUninstall}, nil
}

// createTask 互斥判定与任务创建+发起审计同事务（I-01/I-03；SQLite 单连接写
// 串行保证原子——互斥 SELECT 与 INSERT 事务内完成）。
func (s *Service) createTask(ctx context.Context, actor *authsvc.Identity, envType, action, auditAction string,
	detail map[string]any) (int64, error) {
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return 0, fmt.Errorf("envmgmt: create task tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if inflight, err := tx.Task().InFlight(ctx, envType); err != nil {
		return 0, fmt.Errorf("envmgmt: in-flight check: %w", err)
	} else if inflight != nil {
		return 0, errcodeTaskInFlightScoped(inflight.ID, "env")
	}
	// 环境级与包级双向互斥（v1.9 I-14）：同环境在途包任务（任一管理器）同样
	// 拒绝——同一包管理器通道不能并发变更。
	if inflight, err := tx.PackageTask().InFlightByEnv(ctx, envType); err != nil {
		return 0, fmt.Errorf("envmgmt: package in-flight check: %w", err)
	} else if inflight != nil {
		return 0, errcodeTaskInFlightScoped(inflight.ID, "package")
	}
	id, err := tx.Task().Create(ctx, storeenv.Task{
		EnvType: envType, Action: action, RequestedBy: actorName(actor),
	})
	if err != nil {
		return 0, fmt.Errorf("envmgmt: task create: %w", err)
	}
	if err := tx.Audit().Append(ctx, auditEntry(actor, auditAction, "env_install_task",
		fmtAppendID(id), detail), s.clock()); err != nil {
		return 0, fmt.Errorf("envmgmt: task create audit: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("envmgmt: task create commit: %w", err)
	}
	return id, nil
}

// actorName 发起者（nil 防御——AuthRequired 链路下不可达）。
func actorName(actor *authsvc.Identity) string {
	if actor == nil {
		return "unknown"
	}
	return actor.Username
}

func fmtAppendID(id int64) string { return fmt.Sprintf("%d", id) }

// audit 非事务审计写入（服务操作等；任务创建/终态走 TxStore 同事务）。
func (s *Service) audit(ctx context.Context, e audit.Entry) error {
	return s.store.Audit().Append(ctx, e, s.clock())
}
