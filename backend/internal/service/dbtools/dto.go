package dbtools

// ---- DTO（api §4.1.4/§4.2.4；可空纪律：JSON null ≠ TS undefined，可空字段
// 显式 *T 无 omitempty——沿 database-mgmt v2.3 AL-003 先例）----

// DepMissing 依赖缺失项（DBT_001 data.missing / tool/list depsMissing）。
type DepMissing struct {
	Kind string `json:"kind"` // env | extension
	Name string `json:"name"`
}

// ToolItem 工具全景条目（目录+实况+依赖就绪度；探测失败字段 null，D-02/I-11）。
type ToolItem struct {
	ToolType         string       `json:"toolType"`
	DisplayName      string       `json:"displayName"`
	Description      string       `json:"description"`
	TargetEngines    []string     `json:"targetEngines"`
	CatalogVersion   string       `json:"catalogVersion"`
	Installed        bool         `json:"installed"`
	InstalledVersion *string      `json:"installedVersion"`
	BoundInstanceID  *int64       `json:"boundInstanceId"`
	Running          *bool        `json:"running"`
	DepsReady        bool         `json:"depsReady"`
	DepsMissing      []DepMissing `json:"depsMissing"`
	RunningTaskID    *int64       `json:"runningTaskId"`
	// v1.3 additive 可空（D-19/I-14）：siteRef.port/autoCreated 投影——
	// 未装（无档案）=null/null；已装=落点端口（自动块=18090，既有 80/443
	// 块=0）与是否自动创建（旧格式档案缺省 0/false，不虚构非零端口）。
	LandingPort *int  `json:"landingPort"`
	AutoCreated *bool `json:"autoCreated"`
	// v1.4 additive 可空（D-24）：自动落地块 HTTPS 端口投影——HTTPS 面板
	// 且面板证书可用=2087（工具 URL 走 https://域名:2087）；未装/既有块/
	// 面板非 HTTPS 或证书未配=null（不虚构）。
	LandingTLSPort *int `json:"landingTlsPort"`
	// v0.7 additive 可空（D-27⑨，语义收窄）：访问配置同步状态投影——未装=
	// null；已装=staleCheck 结论（gate 回环地址或 signon 回调非规范路径〔旧
	// 装机带入口前缀，待迁移〕/scheme 过期/config.inc.php SignonURL 入口前缀
	// 过期=true），true 表示工具访问配置待同步、打开工具时自动同步。
	EntryPathStale *bool `json:"entryPathStale"`
	// v0.7 additive 可空（D-28③）：连接信息同步状态投影——未装=null；
	// phpmyadmin 恒 null（signon 实时取 vault 无同步语义）；mongo_express=
	// 档案 cred_synced_at ≠ 当前 CredentialsUpdatedAt 计 true（档案 NULL 旧
	// 档案、实例未配置登录信息〔当前值 null〕均 true）；比对只读、不解密
	// 凭据、不触发刷新；就绪结论读取失败=null 不虚构（D-02）。
	CredentialStale *bool `json:"credentialStale"`
	// v1.9 additive 可空（D-19⑨）：落地块加载状态投影——未装、落点为既有
	// 面板域块（autoCreated=false）或加载结论 partial/unknown=null（不下结
	// 论）；自动落地块且结论 ok=其所在文件是否在 nginx 已加载文件集合内
	// （沿用 site-mgmt 加载检测结论）。false=页面提示「工具配置所在目录未被
	// nginx 加载，工具当前不可达」（只提示、不搬移、无迁移动作）。
	LandingLoaded *bool `json:"landingLoaded"`
}

// ToolListData GET /dbtool/tool/list 响应。
type ToolListData struct {
	Items       []ToolItem `json:"items"`
	GeneratedAt string     `json:"generatedAt"`
}

// TaskCreatedData install/upgrade/uninstall 响应。
type TaskCreatedData struct {
	TaskID int64  `json:"taskId"`
	Action string `json:"action"`
}

// TaskItem 任务清单项。
type TaskItem struct {
	ID          int64   `json:"id"`
	ToolType    string  `json:"toolType"`
	Action      string  `json:"action"`
	Status      string  `json:"status"`
	InstanceID  *int64  `json:"instanceId"`
	RequestedBy string  `json:"requestedBy"`
	CreatedAt   string  `json:"createdAt"`
	StartedAt   *string `json:"startedAt"`
	FinishedAt  *string `json:"finishedAt"`
	Error       *string `json:"error"`
}

// TaskListData GET /dbtool/task/list 响应。
type TaskListData struct {
	Items []TaskItem `json:"items"`
	Total int        `json:"total"`
}

// TaskDetailData GET /dbtool/task/detail 响应（+输出尾部）。
type TaskDetailData struct {
	TaskItem
	OutputTail string `json:"outputTail"`
}

// OpenData POST /dbtool/access/open 响应（令牌明文仅此次响应下发 admin
// 浏览器用于 signon 重定向；凭据永不下发 I-02）。
type OpenData struct {
	ToolType       string  `json:"toolType"`
	URL            string  `json:"url"`
	TokenExpiresAt *string `json:"tokenExpiresAt"`
}

// RotateData POST /dbtool/access/rotate 响应（无口令字段，零回显）。
type RotateData struct {
	ToolType  string `json:"toolType"`
	RotatedAt string `json:"rotatedAt"`
}

// ToolStatusInfo 进程内 OHS ToolStatusForEngine 返回（5.1：database-mgmt
// 高级管理入口状态源）。
type ToolStatusInfo struct {
	ToolType        string `json:"toolType"`
	Installed       bool   `json:"installed"`
	Running         bool   `json:"running"`
	Openable        bool   `json:"openable"`
	BoundInstanceID *int64 `json:"boundInstanceId"`
}

// SignonVerifyData POST /dbtool/signon/verify 成功响应（仅 loopback 服务端
// 通道，永不进浏览器；+host/port 为 phpMyAdmin 建连必需，tasks.md A-DBT4）。
type SignonVerifyData struct {
	User     string `json:"user"`
	Password string `json:"password"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
}
