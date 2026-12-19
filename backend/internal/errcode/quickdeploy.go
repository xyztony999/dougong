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
)
