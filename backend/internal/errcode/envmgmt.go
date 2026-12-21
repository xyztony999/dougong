package errcode

// env-mgmt 错误码（api-env-mgmt.md §3.4，ENV_001~013；鉴权/CSRF/越界复用
// account-auth 码族——AUTH_001/002/003/008，见 auth.go）。
var (
	// ErrEnvChannelUnavailable ENV_001 包管理器通道不可用（非 Linux / apt 与
	// dnf·yum 皆未检出，D-03）；data.reason；变更接口前置拒绝，列表不报错。
	ErrEnvChannelUnavailable = New("ENV_001", "包管理器不可用", "Package manager unavailable")
	// ErrEnvInvalidType ENV_002 envType 不在 env_type 六值目录内（R-14）。
	ErrEnvInvalidType = New("ENV_002", "环境类型非法", "Invalid environment type")
	// ErrEnvTaskInFlight ENV_003 同环境在途任务互斥（D-04/I-01）；data.taskId。
	ErrEnvTaskInFlight = New("ENV_003", "该环境已有任务进行中", "A task is already in progress for this environment")
	// ErrEnvNotInstalled ENV_004 环境未安装（uninstall/service 前置）；data.installed。
	ErrEnvNotInstalled = New("ENV_004", "环境未安装", "Environment is not installed")
	// ErrEnvTaskNotFound ENV_005 任务不存在（台账实况）。
	ErrEnvTaskNotFound = New("ENV_005", "任务不存在", "Task not found")
	// ErrEnvUnitOpFailed ENV_006 systemd 服务操作失败（D-09）；data.reason。
	ErrEnvUnitOpFailed = New("ENV_006", "服务操作失败", "Service operation failed")
	// ErrEnvConfigUnavailable ENV_007 配置文件不存在或环境未安装，无法读写。
	ErrEnvConfigUnavailable = New("ENV_007", "配置文件不可用", "Configuration file unavailable")
	// ErrEnvConfigInvalid ENV_008 配置写入后校验失败（如 nginx -t）或取值不合法。
	ErrEnvConfigInvalid = New("ENV_008", "配置未能保存", "Configuration could not be saved")
	// ErrEnvPackageManagerUnavailable ENV_009 包管理器不可用（v1.9，D-27）：环境
	// 不支持包与扩展管理 / 管理器二进制未检出 / pnpm 全局目录无法确定；
	// data={envType, manager, reason}。
	ErrEnvPackageManagerUnavailable = New("ENV_009", "包管理器不可用", "Package manager unavailable")
	// ErrEnvPackageListFailed ENV_010 包清单查询失败（v1.9，D-27）；data.reason。
	ErrEnvPackageListFailed = New("ENV_010", "包清单查询失败", "Failed to query package list")
	// ErrEnvPackageTaskInFlight ENV_011 同环境同包管理器在途包任务互斥（v1.9，
	// D-28）；data.taskId。
	ErrEnvPackageTaskInFlight = New("ENV_011", "该包管理器已有任务进行中", "A task is already in progress for this package manager")
	// ErrEnvPackageNotInstalled ENV_012 包未安装（v1.9，D-29；卸载/升级前置）；
	// data.packageName。
	ErrEnvPackageNotInstalled = New("ENV_012", "包未安装", "Package is not installed")
	// ErrEnvPackageVersionListFailed ENV_013 查不到可用版本（v1.9，D-31）；
	// data={envType, manager, packageName, reason}。
	ErrEnvPackageVersionListFailed = New("ENV_013", "查不到可用版本", "No available versions found")
	// ErrEnvPHPVersionUnsupported ENV_014 PHP 版本不受支持（v1.11，D-33/D-34）；
	// data={phpVersion, reason}：unsupported_distro / unsupported_version / out_of_track。
	ErrEnvPHPVersionUnsupported = New("ENV_014", "PHP 版本不受支持", "PHP version is not supported")
	// ErrEnvPHPVersionInUse ENV_015 PHP 版本不可卸载（v1.11，D-35，硬阻断）；
	// data={phpVersion, reason, sites?}：in_use / usage_unknown / last_installed。
	ErrEnvPHPVersionInUse = New("ENV_015", "PHP 版本不可卸载", "PHP version cannot be uninstalled")
)

// v1.12 错误码（api-env-mgmt.md v1.12 §D；本模块 15→19）。
var (
	// ErrEnvPeclUnavailable ENV_016 pecl 通道不可用（v1.12，D-38）：
	// data={envType, phpVersion, reason}。
	ErrEnvPeclUnavailable = New("ENV_016", "pecl 通道不可用", "PECL channel is unavailable")
	// ErrEnvPackageTreeFailed ENV_017 依赖树查询失败（v1.12，D-39）。
	ErrEnvPackageTreeFailed = New("ENV_017", "依赖树查询失败", "Failed to query dependency tree")
	// ErrEnvPackageUpdateCheckFailed ENV_018 包更新检测失败（v1.12，D-37）。
	ErrEnvPackageUpdateCheckFailed = New("ENV_018", "包更新检测失败", "Failed to check for package updates")
	// ErrEnvConfigHistoryNotFound ENV_019 配置历史版本不存在（v1.12，D-40）。
	ErrEnvConfigHistoryNotFound = New("ENV_019", "配置历史版本不存在", "Configuration history version not found")
)
