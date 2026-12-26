// Package migration 是迁移（migration）模块应用服务（api-migration.md v1.0）：
// 宝塔 → 斗拱同机迁移的只读扫描与三分类判定 / 预览投影（S-92/S-93）、迁移任务
// 台账与五态状态机（C-17）、标准版切换预检与执行（S-94）、宝塔残留清理与恢复
// （S-95）。service 不感知 HTTP/gin；全部外部依赖（systemd、包管理器通道、提供方
// OHS、文件系统、本机只读数据源）经接口注入（ports.go），生产由 main 装配，测试
// 注入替身；外部命令一律由适配器以字面量参数数组执行（R-08）；零外部网络（R-09）。
package migration

import (
	"time"

	"github.com/dougong/dougong/backend/internal/store/migration"
)

// 业务常量（api-migration.md §3.4，编译期常量，非配置项；D-20）。
const (
	// PanelRoot / PanelDir 是宝塔默认安装路径基准（/www/server 与 /www/server/panel）。
	PanelRoot = "/www/server"
	PanelDir  = "/www/server/panel"
	// SnapshotRoot 是迁移前快照根目录（{面板数据目录}/migration-snapshots/{taskId}/）。
	SnapshotRoot = "migration-snapshots"
	// SnapshotKeepBatches 是快照默认保留最近批次数（不自动删除；超出经确认后裁剪）。
	SnapshotKeepBatches = 3
	// QuarantineRoot 是残留隔离目录根（{面板数据目录}/migration-quarantine/{taskId}/）。
	QuarantineRoot = "migration-quarantine"
	// CleanupConfirmPhrase 是清理执行服务端确认短语（cleanup/preview 下发；apply 校验）。
	CleanupConfirmPhrase = "清理宝塔残留"
	// OutputTailLines 是任务输出尾部行数上限（终态定格，脱敏）。
	OutputTailLines = 200
	// MaxItemsPerTask 是单次 apply 勾选项上限。
	MaxItemsPerTask = 500
	// MaxCleanupItems 是单次 cleanup 勾选清理项上限。
	MaxCleanupItems = 200
	// FailedStageInterrupted 是面板重启中断标记（启动恢复写入 failed_stage）。
	FailedStageInterrupted = "interrupted"
	// InterruptedError 是面板重启中断错误文本（无 MIG_ 前缀）。
	InterruptedError = "面板重启中断"
	// ListPageSizeDefault / ListPageSizeMax 是任务列表分页默认 / 上限。
	ListPageSizeDefault = 20
	ListPageSizeMax     = 100
	// 任务超时与提供方调用超时（编译期常量）。
	ProviderCallTimeout  = 60 * time.Second
	TaskTimeout          = 1800 * time.Second
	SwitchInstallTimeout = 600 * time.Second
	// CleanupQuarantineManifestName 是隔离目录清单文件名（与 cleanup_manifest 同内容）。
	CleanupQuarantineManifestName = "manifest.json"
	// SnapshotMetaName 是快照目录内元数据文件名。
	SnapshotMetaName = "snapshot.json"
	// MaxItemIDLen 是 itemId query 参数上限（防御超长输入）。
	MaxItemIDLen = 512
	// MaxTaskIDValue 是 taskId 上限保护（防溢出/异常大数）。
	MaxTaskIDValue = 1<<62 - 1
)

// 任务动作 / 状态 / 来源 / 逐项结果 / 迁移项类别 / 可行性 / 清理对象类型 / 切换
// 结论的取值域（与 store/migration 枚举池常量同值，单一事实源在 store 层）。
const (
	ActionApply                  = migration.ActionApply
	ActionRollback               = migration.ActionRollback
	ActionSwitchStandard         = migration.ActionSwitchStandard
	ActionSwitchStandardRollback = migration.ActionSwitchStandardRollback
	ActionCleanup                = migration.ActionCleanup
	ActionCleanupRestore         = migration.ActionCleanupRestore

	StatusPending   = migration.StatusPending
	StatusRunning   = migration.StatusRunning
	StatusSucceeded = migration.StatusSucceeded
	StatusPartial   = migration.StatusPartial
	StatusFailed    = migration.StatusFailed

	SourceWeb = migration.SourceWeb
	SourceCLI = migration.SourceCLI

	ResultSucceeded = migration.ResultSucceeded
	ResultFailed    = migration.ResultFailed
	ResultSkipped   = migration.ResultSkipped
	ResultManual    = migration.ResultManual

	CategorySiteCert     = migration.CategorySiteCert
	CategoryDatabase     = migration.CategoryDatabase
	CategoryCronFirewall = migration.CategoryCronFirewall
	CategoryEnvContainer = migration.CategoryEnvContainer

	FeasibilityMigratable   = migration.FeasibilityMigratable
	FeasibilityManual       = migration.FeasibilityManual
	FeasibilityUnmigratable = migration.FeasibilityUnmigratable

	SourceStatePresent     = migration.SourceStatePresent
	SourceStateUninstalled = migration.SourceStateUninstalled
	SourceStateAbsent      = migration.SourceStateAbsent

	ConclusionSwitchable  = migration.ConclusionSwitchable
	ConclusionManual      = migration.ConclusionManual
	ConclusionUnsupported = migration.ConclusionUnsupported

	CleanupKindService   = migration.CleanupKindService
	CleanupKindAutostart = migration.CleanupKindAutostart
	CleanupKindDirectory = migration.CleanupKindDirectory
	CleanupKindCron      = migration.CleanupKindCron

	EnvNginx      = migration.EnvNginx
	EnvApache     = migration.EnvApache
	EnvDocker     = migration.EnvDocker
	EnvMySQL      = migration.EnvMySQL
	EnvRedis      = migration.EnvRedis
	EnvPHPFPM     = migration.EnvPHPFPM
	EnvMongoDB    = migration.EnvMongoDB
	EnvNode       = migration.EnvNode
	EnvPython     = migration.EnvPython
	EnvPostgreSQL = migration.EnvPostgreSQL

	DBEngineMySQL    = migration.DBEngineMySQL
	DBEngineMariaDB  = migration.DBEngineMariaDB
	DBEngineRedis    = migration.DBEngineRedis
	DBEngineMongoDB  = migration.DBEngineMongoDB
	DBEnginePostgres = migration.DBEnginePostgres

	ConnModeSocket = migration.ConnModeSocket
	ConnModeTCP    = migration.ConnModeTCP

	FirewallUFW       = migration.FirewallUFW
	FirewallFirewalld = migration.FirewallFirewalld
	FirewallNone      = migration.FirewallNone

	ContainerRunning = migration.ContainerRunning
	ContainerStopped = migration.ContainerStopped
	ContainerPaused  = migration.ContainerPaused
)

// 内部来源值（ExternalEnv.Source 编译期常量）。
const (
	EnvSourceExternalBT = "external_bt"
	EnvSourceStandard   = "standard"
)

// AllEnvTypes 是 env_type 枚举十值（顺序沿枚举池）。
var AllEnvTypes = []string{EnvNginx, EnvApache, EnvDocker, EnvMySQL, EnvRedis, EnvPHPFPM, EnvMongoDB, EnvNode, EnvPython, EnvPostgreSQL}

// AllActions 是 migration_task_action 六值。
var AllActions = []string{ActionApply, ActionRollback, ActionSwitchStandard, ActionSwitchStandardRollback, ActionCleanup, ActionCleanupRestore}

// AllStatuses 是 migration_task_status 五值。
var AllStatuses = []string{StatusPending, StatusRunning, StatusSucceeded, StatusPartial, StatusFailed}

// AllCategories 是 migration_item_category 四值。
var AllCategories = []string{CategorySiteCert, CategoryDatabase, CategoryCronFirewall, CategoryEnvContainer}

// AllFeasibilities 是 migration_item_feasibility 三值。
var AllFeasibilities = []string{FeasibilityMigratable, FeasibilityManual, FeasibilityUnmigratable}

// SupportedSwitchServices 是标准版切换首批六类（Debian/Ubuntu apt）。
var SupportedSwitchServices = []string{EnvNginx, EnvMySQL, EnvRedis, EnvPHPFPM, EnvMongoDB, EnvNode}

// ProtectedCleanupPaths 是受保护清理路径常量（永不触碰；D-11）。站点根目录动态
// 保护在 cleanup 预览计算时叠加（取自站点实况）。
var ProtectedCleanupPaths = []string{
	"/www/server/nginx",
	"/www/server/mysql",
	"/www/server/php",
	"/www/server/data",
	"/www/server/mongodb",
}

// SwitchStep 是切换计划步骤定义（编译期常量，api §4.3.1 / §4.3.4）。
type SwitchStep struct {
	Step        string `json:"step"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Impact      string `json:"impact"`
	VerifyPoint string `json:"verifyPoint"`
	Reversible  bool   `json:"reversible"`
}

// SwitchSteps 是 switch_standard 固定步骤序列（MIGRATION_SWITCH_STEPS 六步）。
var SwitchSteps = []SwitchStep{
	{Step: "backup", Title: "备份配置与数据", Description: "备份宝塔装服务的配置与数据（配置备份至快照目录，数据目录原地复用）", Impact: "无（只读备份）", VerifyPoint: "备份文件完整", Reversible: true},
	{Step: "stop_bt", Title: "停止宝塔版服务", Description: "停止宝塔装服务并禁用开机自启，保留二进制与配置目录不删除", Impact: "服务短暂中断", VerifyPoint: "原服务已停止且二进制与配置保留", Reversible: true},
	{Step: "install_standard", Title: "安装发行版标准版", Description: "经环境管理包管理器通道安装发行版标准版（不触发安装后配置就绪引导）", Impact: "磁盘写入；不触发安装后配置就绪", VerifyPoint: "标准版包已安装", Reversible: true},
	{Step: "map_config", Title: "映射配置与数据", Description: "按计划映射配置根并保留宝塔原配置备份，数据目录原地复用", Impact: "标准版使用既有配置/数据目录（保留宝塔原配置备份）", VerifyPoint: "配置校验通过", Reversible: true},
	{Step: "verify", Title: "启动并校验", Description: "启动标准版服务并校验配置/服务运行/端口监听/已纳管对象可用性", Impact: "服务切换为标准版运行", VerifyPoint: "服务 active、端口监听、已纳管对象可用", Reversible: true},
	{Step: "register", Title: "切换环境登记来源", Description: "环境登记由「外部（宝塔装）」切换为「标准版（系统包管理器）」", Impact: "环境页来源变更", VerifyPoint: "环境实况显示标准版", Reversible: true},
}

// switchRollbackSteps 是 switch_standard_rollback 固定步骤序列。
var switchRollbackSteps = []SwitchStep{
	{Step: "stop_standard", Title: "停止标准版服务", Description: "停止标准版服务并禁用其开机自启（保留标准版包与配置）", Impact: "标准版服务中断", VerifyPoint: "标准版服务已停止", Reversible: true},
	{Step: "restore_bt", Title: "恢复宝塔版服务", Description: "启动宝塔版服务并恢复开机自启（原二进制/配置根/启停方式）", Impact: "服务回到宝塔版运行", VerifyPoint: "宝塔版服务已启动", Reversible: true},
	{Step: "handle_standard", Title: "处理标准版安装", Description: "按确认策略停用并解除标准版登记：缺省保留包与配置，确认卸载时卸载标准版包（不删业务数据）", Impact: "解除标准版登记；可能卸载标准版包", VerifyPoint: "标准版登记已解除", Reversible: true},
	{Step: "verify", Title: "校验宝塔版可用性", Description: "校验宝塔版服务与已纳管对象可用性", Impact: "无（只读校验）", VerifyPoint: "宝塔版服务 active", Reversible: true},
	{Step: "register_bt", Title: "恢复环境登记来源", Description: "环境登记来源恢复为「外部（宝塔装）」", Impact: "环境页来源变更", VerifyPoint: "环境实况显示外部（宝塔装）", Reversible: true},
}

// switchStepByName 返回 switch_standard 步骤定义。
func switchStepByName(step string) SwitchStep {
	for _, s := range SwitchSteps {
		if s.Step == step {
			return s
		}
	}
	return SwitchStep{Step: step, Title: step}
}

// switchRollbackStepByName 返回 switch_standard_rollback 步骤定义。
func switchRollbackStepByName(step string) SwitchStep {
	for _, s := range switchRollbackSteps {
		if s.Step == step {
			return s
		}
	}
	return SwitchStep{Step: step, Title: step}
}

// followUpAction 返回动作对应的后续任务动作（apply→rollback；
// switch_standard→switch_standard_rollback；cleanup→cleanup_restore；其余无）。
func followUpAction(action string) string {
	switch action {
	case ActionApply:
		return ActionRollback
	case ActionSwitchStandard:
		return ActionSwitchStandardRollback
	case ActionCleanup:
		return ActionCleanupRestore
	}
	return ""
}

// isSupportedSwitchService 判断服务是否在首批标准版切换支持六类内。
func isSupportedSwitchService(service string) bool {
	for _, s := range SupportedSwitchServices {
		if s == service {
			return true
		}
	}
	return false
}

// envTypeDisplayName 是 env_type 的中文展示名（候选列表 displayName）。
func envTypeDisplayName(service string) string {
	switch service {
	case EnvNginx:
		return "Nginx"
	case EnvMySQL:
		return "MySQL"
	case EnvRedis:
		return "Redis"
	case EnvPHPFPM:
		return "PHP-FPM"
	case EnvMongoDB:
		return "MongoDB"
	case EnvNode:
		return "Node.js"
	case EnvApache:
		return "Apache"
	case EnvDocker:
		return "Docker"
	case EnvPython:
		return "Python"
	case EnvPostgreSQL:
		return "PostgreSQL"
	}
	return service
}

// standardUnit 返回标准版包管理的 systemd 单元名（空串=运行时型无单元）。
func standardUnit(service string) string {
	switch service {
	case EnvNginx:
		return "nginx"
	case EnvMySQL:
		return "mysql"
	case EnvRedis:
		return "redis-server"
	case EnvPHPFPM:
		return "php-fpm"
	case EnvMongoDB:
		return "mongod"
	}
	return ""
}

// btCleanupUser 是宝塔面板服务的 systemd 单元 / init 脚本名。
const (
	btServiceUnit     = "bt"
	btInitScriptPath  = "/etc/init.d/bt"
	btAutostartMarker = "systemd:bt"
)
