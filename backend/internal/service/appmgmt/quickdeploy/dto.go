package quickdeploy

// deploy_app_status 取值域（api-app-mgmt.md v1.7 §B；实时推导，不落库）。
const (
	StatusRunning     = "running"
	StatusPartial     = "partial"
	StatusStopped     = "stopped"
	StatusMissing     = "missing"
	StatusUnavailable = "unavailable"
)

// 审计动作码（api-account-auth.md v2.8 字典 180）。
const (
	AuditActionCreated  = "quick_deploy_app_created"
	AuditActionOperated = "quick_deploy_app_operated"
	AuditActionRemoved  = "quick_deploy_app_removed"

	auditObjectType = "quick_deploy_app"
)

// 部署警告 kind（api-app-mgmt.md v1.7 §B create）。
const (
	WarnHTTPSNoCertificate = "https_no_certificate"
	WarnHTTPSAttachFailed  = "https_attach_failed"
)

// DeployTemplateItem 是 GET /app/deploy/templates 条目（§B）。
type DeployTemplateItem struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Summary          string `json:"summary"`
	Description      string `json:"description"`
	Category         string `json:"category"`
	Image            string `json:"image"`
	ContainerPort    int    `json:"containerPort"`
	DefaultHostPort  int    `json:"defaultHostPort"`
	RequiresDatabase bool   `json:"requiresDatabase"`
	DatabaseEngine   string `json:"databaseEngine"`
}

// TemplateList 是 GET /app/deploy/templates data。
type TemplateList struct {
	Items []DeployTemplateItem `json:"items"`
}

// ContainerCount 是已部署应用容器统计（running 计运行；paused/exited/created 不计）。
type ContainerCount struct {
	Total   int `json:"total"`
	Running int `json:"running"`
}

// DeployedAppItem 是已部署应用清单条目（§B；不含任何密码）。
type DeployedAppItem struct {
	Project      string         `json:"project"`
	TemplateID   string         `json:"templateId"`
	TemplateName string         `json:"templateName"`
	Directory    string         `json:"directory"`
	HostPort     int            `json:"hostPort"`
	Domain       string         `json:"domain"`
	HTTPS        bool           `json:"https"`
	SiteID       string         `json:"siteId"`
	DBInstanceID *int64         `json:"dbInstanceId"`
	DBName       string         `json:"dbName"`
	DBUser       string         `json:"dbUser"`
	Status       string         `json:"status"`
	Containers   ContainerCount `json:"containers"`
	AccessURL    string         `json:"accessUrl"`
	CreatedBy    string         `json:"createdBy"`
	CreatedAt    string         `json:"createdAt"`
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

// AdminCredentials 是自动生成的应用管理员凭据（仅 Nextcloud；只返回一次）。
type AdminCredentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Credentials 是创建响应凭证块（database 需要数据库时、admin 仅 Nextcloud）。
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

// ActionRequest 是 POST /app/deploy/{start|stop|restart} 请求。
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
