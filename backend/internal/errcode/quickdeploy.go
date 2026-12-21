package errcode

// 一键部署应用目录错误码（api-app-mgmt.md v1.7 §C，QD_001~QD_012；全部双语）。
var (
	// ErrQuickDeployTemplateNotFound QD_001 没有这个模板。
	ErrQuickDeployTemplateNotFound = New("QD_001", "没有这个模板", "Template not found")
	// ErrQuickDeployDirInvalid QD_002 安装目录不可用（data.reason）。
	ErrQuickDeployDirInvalid = New("QD_002", "安装目录不可用", "Deployment directory is unavailable")
	// ErrQuickDeployHostPortInvalid QD_003 宿主机端口不合法（1~65535）。
	ErrQuickDeployHostPortInvalid = New("QD_003", "宿主机端口不合法", "Invalid host port")
	// ErrQuickDeployConflict QD_004 目录或项目已被占用（data.reason）。
	ErrQuickDeployConflict = New("QD_004", "目录或项目已被占用", "Directory or project is already in use")
	// ErrQuickDeployComposeFailed QD_005 应用启动或操作失败（data.reason）。
	ErrQuickDeployComposeFailed = New("QD_005", "应用启动或操作失败", "Failed to start or operate the application")
	// ErrQuickDeployComposeUnavailable QD_006 本机不能执行 docker compose（data.reason）。
	ErrQuickDeployComposeUnavailable = New("QD_006", "本机不能执行 docker compose", "docker compose cannot be executed on this host")
	// ErrQuickDeployAppNotFound QD_007 应用不存在（project 无记录）。
	ErrQuickDeployAppNotFound = New("QD_007", "应用不存在", "Application not found")
	// ErrQuickDeployDatabaseUnavailable QD_008 数据库实例不可用（data.reason）。
	ErrQuickDeployDatabaseUnavailable = New("QD_008", "数据库实例不可用", "Database instance is unavailable")
	// ErrQuickDeployDatabaseFailed QD_009 应用数据库操作失败（data.reason 含上游原因）。
	ErrQuickDeployDatabaseFailed = New("QD_009", "应用数据库操作失败", "Failed to provision the application database")
	// ErrQuickDeploySiteLinkFailed QD_010 自动建站失败（data.reason）。
	ErrQuickDeploySiteLinkFailed = New("QD_010", "自动建站失败", "Failed to create the reverse proxy site")
	// ErrQuickDeployDomainInvalid QD_011 域名不合法（格式非法或 https=true 但域名为空）。
	ErrQuickDeployDomainInvalid = New("QD_011", "域名不合法", "Invalid domain")
	// ErrQuickDeployRemoveFailed QD_012 移除已部署应用失败（data.reason；记录保留可重试）。
	ErrQuickDeployRemoveFailed = New("QD_012", "移除已部署应用失败", "Failed to remove the deployed application")
	// ErrQuickDeployTemplateContentInvalid QD_013 自定义模板内容未通过保存校验（v1.8，D-23）：
	// data.reason ∈ syntax / docker_unavailable / placeholder / guard / builtin。
	ErrQuickDeployTemplateContentInvalid = New("QD_013", "自定义模板内容未通过保存校验", "Custom template content failed validation")
	// ErrQuickDeployTemplateIDConflict QD_014 模板标识与内置模板 id 或既有自定义模板重名（data.slug）。
	ErrQuickDeployTemplateIDConflict = New("QD_014", "该模板标识已被占用，请换一个", "This template identifier is already taken; please choose another")
	// ErrQuickDeployTemplateInUse QD_015 模板仍被已部署应用引用，不能删除（data.apps[]）。
	ErrQuickDeployTemplateInUse = New("QD_015", "以下应用正在使用该模板，请先移除后再删除模板", "The following applications use this template; remove them before deleting the template")
	// ErrQuickDeployAppTaskInFlight QD_016 该应用已有在途任务，或任务在途期间不可执行该操作（data={taskId, action}）。
	ErrQuickDeployAppTaskInFlight = New("QD_016", "该应用已有在途任务，请稍后再试", "This application already has a task in progress; please try again later")
	// ErrQuickDeployBackupNotFound QD_017 备份记录不存在，或备份未成功、归档文件已缺失（data.backupId）。
	ErrQuickDeployBackupNotFound = New("QD_017", "备份记录不存在或备份文件不可用", "Backup record not found or backup file unavailable")
	// ErrQuickDeployAppUpdateFailed QD_018 已部署应用配置修改后重建失败（data.reason；编排已写入、记录保留、可重试）。
	ErrQuickDeployAppUpdateFailed = New("QD_018", "配置修改后重建失败", "Rebuild failed after configuration update")
	// ErrQuickDeployAppUpgradeFailed QD_019 升级任务失败写入 deploy_app_task.error_code 的分类码（异步终态分类）。
	ErrQuickDeployAppUpgradeFailed = New("QD_019", "升级失败", "Upgrade failed")
	// ErrQuickDeployAppBackupFailed QD_020 备份任务失败写入 deploy_app_task.error_code 的分类码（异步终态分类）；
	// 发起前根目录不可写同步返回 data.reason=backup_root_unwritable。
	ErrQuickDeployAppBackupFailed = New("QD_020", "备份失败", "Backup failed")
)
