package quickdeploy

// deploy_app_status 取值域（api-app-mgmt.md v1.7 §B；实时推导，不落库）。
const (
	StatusRunning     = "running"
	StatusPartial     = "partial"
	StatusStopped     = "stopped"
	StatusMissing     = "missing"
	StatusUnavailable = "unavailable"
)

// 模板来源取值（v1.8 deploy_template_source）。
const (
	TemplateSourceBuiltin = "builtin"
	TemplateSourceCustom  = "custom"
)

// 已部署应用变更任务动作（v1.8 deploy_app_task_action）。
const (
	DeployTaskActionUpgrade = "upgrade"
	DeployTaskActionBackup  = "backup"
)

// deploy_app_task 状态（复用 app_task_status 取值域）。
const (
	DeployTaskPending   = "pending"
	DeployTaskRunning   = "running"
	DeployTaskSucceeded = "succeeded"
	DeployTaskFailed    = "failed"
)

// 备份记录状态（复用 app_task_status 三值）。
const (
	BackupStatusRunning   = "running"
	BackupStatusSucceeded = "succeeded"
	BackupStatusFailed    = "failed"
)

// 审计动作码（api-app-mgmt.md v1.8 D-31；detail 均不含密码）。
const (
	AuditActionCreated  = "quick_deploy_app_created"
	AuditActionOperated = "quick_deploy_app_operated"
	AuditActionRemoved  = "quick_deploy_app_removed"

	AuditActionTemplateCreated = "deploy_template_created"
	AuditActionTemplateUpdated = "deploy_template_updated"
	AuditActionTemplateDeleted = "deploy_template_deleted"
	AuditActionAppUpdated      = "quick_deploy_app_updated"
	AuditActionAppUpgraded     = "quick_deploy_app_upgraded"
	AuditActionAppBackedUp     = "quick_deploy_app_backed_up"
	AuditActionBackupDeleted   = "quick_deploy_app_backup_deleted"

	auditObjectType         = "quick_deploy_app"
	auditObjectTypeTemplate = "deploy_template"
)

// 部署警告 kind（api-app-mgmt.md v1.7 §B create / v1.8 D-25 / D-28）。
const (
	WarnHTTPSNoCertificate = "https_no_certificate"
	WarnHTTPSAttachFailed  = "https_attach_failed"
	WarnServiceNotRunning  = "service_not_running"
)

// v1.8 业务常量（api-app-mgmt.md §3.4）。
const (
	ComposeContentMaxBytes    = 65536
	DeployTaskKeep            = 100
	BackupKeep                = 5
	BackupDirName             = "app-backups"
	BackupTaskTimeoutSeconds  = 3600
	UpgradeTaskTimeoutSecs    = 1800
	DeployTaskOutputTailLines = 200
)

// DeployTemplateItem 是 GET /app/deploy/templates 条目（v1.8：+source / composeContent）。
type DeployTemplateItem struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	Summary          string  `json:"summary"`
	Description      string  `json:"description"`
	Category         string  `json:"category"`
	Image            string  `json:"image"`
	ContainerPort    int     `json:"containerPort"`
	DefaultHostPort  int     `json:"defaultHostPort"`
	RequiresDatabase bool    `json:"requiresDatabase"`
	DatabaseEngine   string  `json:"databaseEngine"`
	Source           string  `json:"source"`
	ComposeContent   *string `json:"composeContent,omitempty"`
}

// TemplateList 是 GET /app/deploy/templates data。
type TemplateList struct {
	Items []DeployTemplateItem `json:"items"`
}

// TemplateRequest 是 POST /app/deploy/template-create / template-update 请求。
type TemplateRequest struct {
	Slug             string `json:"slug"`
	Name             string `json:"name"`
	Description      string `json:"description"`
	Category         string `json:"category"`
	ContainerPort    int    `json:"containerPort"`
	DefaultHostPort  int    `json:"defaultHostPort"`
	RequiresDatabase bool   `json:"requiresDatabase"`
	DatabaseEngine   string `json:"databaseEngine"`
	Image            string `json:"image"`
	ComposeContent   string `json:"composeContent"`
}

// TemplateData 是 template-create / template-update 响应 data。
type TemplateData struct {
	Template DeployTemplateItem `json:"template"`
}

// TemplateDeleteRequest 是 POST /app/deploy/template-delete 请求。
type TemplateDeleteRequest struct {
	Slug string `json:"slug"`
}

// TemplateDeleteData 是 template-delete 响应 data。
type TemplateDeleteData struct {
	Slug    string `json:"slug"`
	Deleted bool   `json:"deleted"`
}

// ContainerCount 是已部署应用容器统计（running 计运行；paused/exited/created 不计）。
type ContainerCount struct {
	Total   int `json:"total"`
	Running int `json:"running"`
}

// DeployedAppItem 是已部署应用清单条目（§B；不含任何密码；v1.8 additive 字段）。
type DeployedAppItem struct {
	Project          string         `json:"project"`
	TemplateID       string         `json:"templateId"`
	TemplateName     string         `json:"templateName"`
	Directory        string         `json:"directory"`
	HostPort         int            `json:"hostPort"`
	Domain           string         `json:"domain"`
	HTTPS            bool           `json:"https"`
	SiteID           string         `json:"siteId"`
	DBInstanceID     *int64         `json:"dbInstanceId"`
	DBName           string         `json:"dbName"`
	DBUser           string         `json:"dbUser"`
	Status           string         `json:"status"`
	Containers       ContainerCount `json:"containers"`
	AccessURL        string         `json:"accessUrl"`
	CreatedBy        string         `json:"createdBy"`
	CreatedAt        string         `json:"createdAt"`
	Image            string         `json:"image"`
	TemplateImage    string         `json:"templateImage"`
	UpgradeAvailable bool           `json:"upgradeAvailable"`
	RunningTaskID    *int64         `json:"runningTaskId"`
	MemoryLimitMb    *int           `json:"memoryLimitMb"`
	CPULimit         *string        `json:"cpuLimit"`
}

// AppListData 是 GET /app/deploy/apps data。
type AppListData struct {
	Items       []DeployedAppItem `json:"items"`
	GeneratedAt string            `json:"generatedAt"`
}

// LogsData 是 GET /app/deploy/logs data。
type LogsData struct {
	Lines       []string `json:"lines"`
	GeneratedAt string   `json:"generatedAt"`
}

// CreateRequest 是 POST /app/deploy/create 请求。
type CreateRequest struct {
	TemplateID    string   `json:"templateId"`
	Directory     string   `json:"directory"`
	HostPort      int      `json:"hostPort"`
	Domain        string   `json:"domain"`
	HTTPS         bool     `json:"https"`
	DBInstanceID  *int64   `json:"dbInstanceId"`
	MemoryLimitMB *int     `json:"memoryLimitMb"`
	CPULimit      *float64 `json:"cpuLimit"`
}

// DatabaseCredentials 是容器内连接应用的数据库凭据（只返回一次，不落库/不入审计）。
type DatabaseCredentials struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Name     string `json:"name"`
	User     string `json:"user"`
	Password string `json:"password"`
}

// AdminCredentials 是自动生成的应用管理员凭据（仅 Nextcloud / 含占位符的自定义模板；只返回一次）。
type AdminCredentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Credentials 是创建响应凭证块（database 需要数据库时、admin 仅 Nextcloud 或含 ADMIN_PASSWORD 占位符）。
type Credentials struct {
	Database *DatabaseCredentials `json:"database,omitempty"`
	Admin    *AdminCredentials    `json:"admin,omitempty"`
}

// WarningItem 是部署警告条目（kind + 用户可读文案）。
type WarningItem struct {
	Kind    string `json:"kind"`
	Message string `json:"message"`
}

// CreateData 是 POST /app/deploy/create data。
type CreateData struct {
	App         DeployedAppItem `json:"app"`
	Credentials Credentials     `json:"credentials"`
	Warnings    []WarningItem   `json:"warnings"`
}

// ActionRequest 是 POST /app/deploy/{start|stop|restart|upgrade} 请求。
type ActionRequest struct {
	Project string `json:"project"`
}

// ActionData 是 start/stop/restart data。
type ActionData struct {
	Project string `json:"project"`
	Action  string `json:"action"`
	Done    bool   `json:"done"`
}

// RemoveRequest 是 POST /app/deploy/remove 请求（deleteData 缺省 false）。
type RemoveRequest struct {
	Project    string `json:"project"`
	DeleteData bool   `json:"deleteData"`
}

// RemoveData 是 POST /app/deploy/remove data。
type RemoveData struct {
	Project         string `json:"project"`
	Removed         bool   `json:"removed"`
	DataDeleted     bool   `json:"dataDeleted"`
	SiteRemoved     bool   `json:"siteRemoved"`
	DatabaseRemoved bool   `json:"databaseRemoved"`
}

// UpdateAppRequest 是 POST /app/deploy/update 请求（至少一项；指针区分未提供）。
type UpdateAppRequest struct {
	Project       string   `json:"project"`
	HostPort      *int     `json:"hostPort"`
	Domain        *string  `json:"domain"`
	HTTPS         *bool    `json:"https"`
	MemoryLimitMB *int     `json:"memoryLimitMb"`
	CPULimit      *float64 `json:"cpuLimit"`
}

// UpdateAppData 是 POST /app/deploy/update data。
type UpdateAppData struct {
	Project   string        `json:"project"`
	Changed   []string      `json:"changed"`
	Warnings  []WarningItem `json:"warnings"`
	SiteID    *string       `json:"siteId"`
	UpdatedAt string        `json:"updatedAt"`
}

// UpgradeData 是 POST /app/deploy/upgrade data。
type UpgradeData struct {
	TaskID int64  `json:"taskId"`
	Action string `json:"action"`
}

// BackupRequest 是 POST /app/deploy/backup 请求。
type BackupRequest struct {
	Project     string `json:"project"`
	IncludeData bool   `json:"includeData"`
}

// BackupCreateData 是 POST /app/deploy/backup data。
type BackupCreateData struct {
	TaskID   int64  `json:"taskId"`
	BackupID int64  `json:"backupId"`
	Action   string `json:"action"`
}

// BackupItem 是 GET /app/deploy/backups 条目（不含绝对路径）。
type BackupItem struct {
	ID          int64  `json:"id"`
	Project     string `json:"project"`
	TaskID      int64  `json:"taskId"`
	FileName    string `json:"fileName"`
	SizeBytes   int64  `json:"sizeBytes"`
	HasData     bool   `json:"hasData"`
	HasDatabase bool   `json:"hasDatabase"`
	Status      string `json:"status"`
	CreatedBy   string `json:"createdBy"`
	CreatedAt   string `json:"createdAt"`
}

// BackupListData 是 GET /app/deploy/backups data。
type BackupListData struct {
	Items       []BackupItem `json:"items"`
	GeneratedAt string       `json:"generatedAt"`
}

// BackupDeleteRequest 是 POST /app/deploy/backup-delete 请求。
type BackupDeleteRequest struct {
	BackupID int64 `json:"backupId"`
}

// BackupDeleteData 是 POST /app/deploy/backup-delete data。
type BackupDeleteData struct {
	BackupID int64 `json:"backupId"`
	Deleted  bool  `json:"deleted"`
}

// DeployTaskItem 是 GET /app/deploy/task-list 条目。
type DeployTaskItem struct {
	ID          int64   `json:"id"`
	Project     string  `json:"project"`
	Action      string  `json:"action"`
	Status      string  `json:"status"`
	RequestedBy string  `json:"requestedBy"`
	CreatedAt   string  `json:"createdAt"`
	StartedAt   *string `json:"startedAt"`
	FinishedAt  *string `json:"finishedAt"`
	ErrorCode   string  `json:"errorCode"`
	Reason      string  `json:"reason"`
	DurationMs  *int64  `json:"durationMs"`
}

// DeployTaskListData 是 GET /app/deploy/task-list data。
type DeployTaskListData struct {
	Items []DeployTaskItem `json:"items"`
	Total int              `json:"total"`
}

// BackupRef 是任务详情关联备份摘要。
type BackupRef struct {
	BackupID  int64  `json:"backupId"`
	FileName  string `json:"fileName"`
	SizeBytes int64  `json:"sizeBytes"`
}

// DeployTaskDetailData 是 GET /app/deploy/task-detail data。
type DeployTaskDetailData struct {
	DeployTaskItem
	OutputTail string     `json:"outputTail"`
	Backup     *BackupRef `json:"backup,omitempty"`
}
