package migration

import "github.com/dougong/dougong/backend/internal/store/migration"

// dto.go 定义本模块全部请求/响应 DTO（api-migration.md §3.5 / §4；字段 camelCase；
// 可空字段一律显式 *T 无 omitempty —— JSON null ≠ TS undefined；时间 RFC3339 UTC）。

// ---- 请求 ----

// ApplyRequest 是 POST /migration/task/apply 请求体。
type ApplyRequest struct {
	Items             []string `json:"items" binding:"required"`
	PruneOldSnapshots bool     `json:"pruneOldSnapshots"`
}

// RollbackRequest 是 POST /migration/task/rollback 请求体。
type RollbackRequest struct {
	TaskID int64 `json:"taskId" binding:"required"`
}

// SwitchApplyRequest 是 POST /migration/switch/apply 请求体。
type SwitchApplyRequest struct {
	Service string `json:"service" binding:"required"`
}

// SwitchRollbackRequest 是 POST /migration/switch/rollback 请求体
// （uninstallStandardPackage 缺省 false）。
type SwitchRollbackRequest struct {
	Service                  string `json:"service" binding:"required"`
	UninstallStandardPackage bool   `json:"uninstallStandardPackage"`
}

// CleanupApplyRequest 是 POST /migration/cleanup/apply 请求体。
type CleanupApplyRequest struct {
	ItemIDs     []string `json:"itemIds" binding:"required"`
	ConfirmText string   `json:"confirmText" binding:"required"`
}

// CleanupRestoreRequest 是 POST /migration/cleanup/restore 请求体
// （itemIds 缺省=全部清理项；显式空数组非法）。
type CleanupRestoreRequest struct {
	TaskID  int64     `json:"taskId" binding:"required"`
	ItemIDs *[]string `json:"itemIds"`
}

// ---- 迁移预览投影（§4.2.1） ----

// PreviewSource 是宝塔源信息（preview/list.source）。
type PreviewSource struct {
	PanelPath    string  `json:"panelPath"`
	PanelVersion *string `json:"panelVersion"`
	PanelRunning *bool   `json:"panelRunning"`
	MetadataRead bool    `json:"metadataRead"`
	MetadataNote *string `json:"metadataNote"`
}

// PreviewSummary 是预览统计（基于全量扫描结果）。
type PreviewSummary struct {
	Total        int `json:"total"`
	Migratable   int `json:"migratable"`
	Manual       int `json:"manual"`
	Unmigratable int `json:"unmigratable"`
	Processed    int `json:"processed"`
}

// MigrationItem 是迁移项投影（api §4.2.1 字段表）。
type MigrationItem struct {
	ItemID          string  `json:"itemId"`
	Category        string  `json:"category"`
	Kind            string  `json:"kind"`
	Name            string  `json:"name"`
	SourcePath      *string `json:"sourcePath"`
	Version         *string `json:"version"`
	Summary         string  `json:"summary"`
	Feasibility     string  `json:"feasibility"`
	Risk            *string `json:"risk"`
	Reason          *string `json:"reason"`
	Guidance        *string `json:"guidance"`
	Processed       bool    `json:"processed"`
	SuggestedOrder  int     `json:"suggestedOrder"`
	CredentialReady *bool   `json:"credentialReady"`
	Detail          any     `json:"detail"`

	// 扫描/判定内部标记（不序列化、不下发）。
	forceManual     bool
	forceReason     string
	forceGuidance   string
	forceRisk       string
	cronParseFailed bool
}

// SnapshotInfo 是 preview/list 的快照统计（snapshots）。
type SnapshotInfo struct {
	Count       int  `json:"count"`
	Keep        int  `json:"keep"`
	PruneNeeded bool `json:"pruneNeeded"`
}

// PreviewListData 是 GET /migration/preview/list data。
type PreviewListData struct {
	SourceState   string          `json:"sourceState"`
	Source        PreviewSource   `json:"source"`
	Summary       PreviewSummary  `json:"summary"`
	Items         []MigrationItem `json:"items"`
	Snapshots     SnapshotInfo    `json:"snapshots"`
	RunningTaskID *int64          `json:"runningTaskId"`
	ScannedAt     string          `json:"scannedAt"`
}

// PreviewDetailData 是 GET /migration/preview/detail data。
type PreviewDetailData struct {
	Item          MigrationItem `json:"item"`
	RunningTaskID *int64        `json:"runningTaskId"`
	ScannedAt     string        `json:"scannedAt"`
}

// ScanSummaryData 是 CLI scan 的 JSON 载荷（preview 顶层子集）。
type ScanSummaryData struct {
	SourceState string         `json:"sourceState"`
	Source      PreviewSource  `json:"source"`
	Summary     PreviewSummary `json:"summary"`
	ScannedAt   string         `json:"scannedAt"`
}

// ---- 迁移项 detail（按 kind；api §4.2.1 表，不含凭据/私钥） ----

// SiteDetail 是 kind=site 的 detail。
type SiteDetail struct {
	ConfigFile        string   `json:"configFile"`
	Domains           []string `json:"domains"`
	Listen            []string `json:"listen"`
	RootPath          *string  `json:"rootPath"`
	ProxyUpstreams    []string `json:"proxyUpstreams"`
	CertPath          *string  `json:"certPath"`
	CertExpiresAt     *string  `json:"certExpiresAt"`
	RenewalScriptPath *string  `json:"renewalScriptPath"`
}

// CertDetail 是 kind=cert 的 detail（不返回私钥内容；keyPathPresent 仅存在性）。
type CertDetail struct {
	Domains           []string `json:"domains"`
	CertPath          string   `json:"certPath"`
	KeyPathPresent    bool     `json:"keyPathPresent"`
	Issuer            *string  `json:"issuer"`
	NotAfter          *string  `json:"notAfter"`
	Source            string   `json:"source"`
	ReferencedBy      []string `json:"referencedBy"`
	RenewalScriptPath *string  `json:"renewalScriptPath"`
}

// DBInstanceDetail 是 kind=db_instance 的 detail（凭据值不返回）。
type DBInstanceDetail struct {
	Engine          string   `json:"engine"`
	ConnMode        string   `json:"connMode"`
	Host            *string  `json:"host"`
	Port            *int     `json:"port"`
	SocketPath      *string  `json:"socketPath"`
	DataDir         *string  `json:"dataDir"`
	ServiceUnit     *string  `json:"serviceUnit"`
	Databases       []string `json:"databases"`
	Users           []string `json:"users"`
	CredentialReady bool     `json:"credentialReady"`
}

// CronJobDetail 是 kind=cron_job 的 detail。
type CronJobDetail struct {
	CronExpr           string  `json:"cronExpr"`
	Command            string  `json:"command"`
	Origin             string  `json:"origin"`
	DependsOnPanelPath bool    `json:"dependsOnPanelPath"`
	ScriptPath         *string `json:"scriptPath"`
}

// FirewallRuleDetail 是 kind=firewall_rule 的 detail。
type FirewallRuleDetail struct {
	PortRange  string  `json:"portRange"`
	Protocol   string  `json:"protocol"`
	Source     *string `json:"source"`
	Action     string  `json:"action"`
	Backend    string  `json:"backend"`
	Mappable   bool    `json:"mappable"`
	MappedNote *string `json:"mappedNote"`
}

// EnvServiceDetail 是 kind=env_service 的 detail。
type EnvServiceDetail struct {
	EnvType               string  `json:"envType"`
	BinaryPath            string  `json:"binaryPath"`
	ConfigRoot            string  `json:"configRoot"`
	DataDir               *string `json:"dataDir"`
	ServiceUnit           *string `json:"serviceUnit"`
	Running               *bool   `json:"running"`
	ConflictsWithStandard bool    `json:"conflictsWithStandard"`
}

// NodeProjectDetail 是 kind=node_project 的 detail。
type NodeProjectDetail struct {
	ProjectDir     string   `json:"projectDir"`
	NodeVersion    *string  `json:"nodeVersion"`
	StartMode      string   `json:"startMode"`
	PM2ProcessName *string  `json:"pm2ProcessName"`
	PM2Detected    bool     `json:"pm2Detected"`
	Port           *int     `json:"port"`
	Domains        []string `json:"domains"`
}

// DockerContainerDetail 是 kind=docker_container 的 detail。
type DockerContainerDetail struct {
	ContainerID    string  `json:"containerId"`
	ContainerName  string  `json:"containerName"`
	Image          string  `json:"image"`
	State          string  `json:"state"`
	ComposeProject *string `json:"composeProject"`
}

// ComposeProjectDetail 是 kind=compose_project 的 detail。
type ComposeProjectDetail struct {
	ProjectName    string   `json:"projectName"`
	WorkDir        string   `json:"workDir"`
	ComposeFile    string   `json:"composeFile"`
	ContainerNames []string `json:"containerNames"`
}

// ---- 迁移任务台账（§4.1.4） ----

// TaskItem 是任务内嵌 items 的 DTO（与 store 同形）。
type TaskItem = migration.TaskItem

// TaskItemResult 是任务内嵌 item_results 的 DTO（与 store 同形）。
type TaskItemResult = migration.ItemResult

// TaskSummary 是任务列表项 / 详情公共字段（MigrationTaskSummary）。
type TaskSummary struct {
	ID             int64   `json:"id"`
	Action         string  `json:"action"`
	Status         string  `json:"status"`
	Source         string  `json:"source"`
	RequestedBy    string  `json:"requestedBy"`
	CreatedAt      string  `json:"createdAt"`
	StartedAt      *string `json:"startedAt"`
	FinishedAt     *string `json:"finishedAt"`
	ItemCount      int     `json:"itemCount"`
	SucceededCount int     `json:"succeededCount"`
	FailedCount    int     `json:"failedCount"`
	SkippedCount   int     `json:"skippedCount"`
	ManualCount    int     `json:"manualCount"`
	RelatedTaskID  *int64  `json:"relatedTaskId"`
	TargetService  *string `json:"targetService"`
	Error          *string `json:"error"`
	FollowUpTaskID *int64  `json:"followUpTaskId"`
	FollowUpDone   bool    `json:"followUpDone"`
	Rollbackable   bool    `json:"rollbackable"`
}

// TaskSnapshot 是任务详情快照 DTO（只回 dir/createdAt/totalBytes/fileCount；
// 不回 files[] 明细 —— W-01）。
type TaskSnapshot struct {
	Dir        string `json:"dir"`
	CreatedAt  string `json:"createdAt"`
	TotalBytes int64  `json:"totalBytes"`
	FileCount  int    `json:"fileCount"`
}

// CleanupManifest 与 CleanupManifestEntry 复用 store 同形 JSON（与 manifest.json 同内容）。
type CleanupManifest = migration.CleanupManifest
type CleanupManifestEntry = migration.CleanupManifestEntry

// TaskDetail 是 GET /migration/task/detail data（MigrationTaskDetail）。
type TaskDetail struct {
	TaskSummary
	FailedStage     *string          `json:"failedStage"`
	OutputTail      string           `json:"outputTail"`
	Items           []TaskItem       `json:"items"`
	ItemResults     []TaskItemResult `json:"itemResults"`
	Snapshot        *TaskSnapshot    `json:"snapshot"`
	CleanupManifest *CleanupManifest `json:"cleanupManifest"`
}

// TaskListData 是 GET /migration/task/list data。
type TaskListData struct {
	Items          []TaskSummary `json:"items"`
	Total          int64         `json:"total"`
	Page           int           `json:"page"`
	PageSize       int           `json:"pageSize"`
	InFlightTaskID *int64        `json:"inFlightTaskId"`
	GeneratedAt    string        `json:"generatedAt"`
}

// TaskCreated 是写接口创建任务响应（apply / switch apply / cleanup apply）。
type TaskCreated struct {
	TaskID int64  `json:"taskId"`
	Status string `json:"status"`
}

// FollowUpCreated 是后续任务创建响应（rollback / switch rollback / cleanup restore）。
type FollowUpCreated struct {
	TaskID       int64  `json:"taskId"`
	SourceTaskID int64  `json:"sourceTaskId"`
	Status       string `json:"status"`
}

// ---- 标准版切换（§4.3.4） ----

// SwitchCandidate 是已接管外部宝塔装服务候选（switch/list.items[]）。
type SwitchCandidate struct {
	Service           string  `json:"service"`
	DisplayName       string  `json:"displayName"`
	Engine            *string `json:"engine"`
	Version           *string `json:"version"`
	Running           *bool   `json:"running"`
	InstallRoot       *string `json:"installRoot"`
	Supported         bool    `json:"supported"`
	UnsupportedReason *string `json:"unsupportedReason"`
}

// SwitchListData 是 GET /migration/switch/list data。
type SwitchListData struct {
	Items       []SwitchCandidate `json:"items"`
	GeneratedAt string            `json:"generatedAt"`
}

// SwitchPlan 是切换计划（MigrationSwitchPreviewData.plan）。
type SwitchPlan struct {
	Steps          []SwitchStep `json:"steps"`
	BackupRequired bool         `json:"backupRequired"`
	DowntimeHint   string       `json:"downtimeHint"`
	RollbackPlan   string       `json:"rollbackPlan"`
}

// SwitchPreviewData 是 GET /migration/switch/preview data。
type SwitchPreviewData struct {
	Service           string      `json:"service"`
	Conclusion        string      `json:"conclusion"`
	Reasons           []string    `json:"reasons"`
	CurrentVersion    *string     `json:"currentVersion"`
	TargetVersion     *string     `json:"targetVersion"`
	SupportedPlatform bool        `json:"supportedPlatform"`
	Plan              *SwitchPlan `json:"plan"`
	GeneratedAt       string      `json:"generatedAt"`
}

// ---- 宝塔残留清理（§4.4.4） ----

// CleanupItem 是 cleanup/preview.items[]。
type CleanupItem struct {
	ItemID      string  `json:"itemId"`
	Kind        string  `json:"kind"`
	Name        string  `json:"name"`
	Path        *string `json:"path"`
	Service     *string `json:"service"`
	SizeBytes   *int64  `json:"sizeBytes"`
	Description string  `json:"description"`
	Cleanable   bool    `json:"cleanable"`
	BlockReason *string `json:"blockReason"`
}

// CleanupProtectedItem 是 cleanup/preview.protectedItems[]。
type CleanupProtectedItem struct {
	Kind   string `json:"kind"`
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// CleanupFinding 是依赖检测发现项。
type CleanupFinding struct {
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

// CleanupDependencyCheck 是 cleanup/preview.dependencyCheck。
type CleanupDependencyCheck struct {
	Blocked  bool             `json:"blocked"`
	Findings []CleanupFinding `json:"findings"`
}

// CleanupPreviewData 是 GET /migration/cleanup/preview data。
type CleanupPreviewData struct {
	Items               []CleanupItem          `json:"items"`
	ProtectedItems      []CleanupProtectedItem `json:"protectedItems"`
	DependencyCheck     CleanupDependencyCheck `json:"dependencyCheck"`
	DefaultKeep         bool                   `json:"defaultKeep"`
	ConfirmPhrase       string                 `json:"confirmPhrase"`
	QuarantineAvailable bool                   `json:"quarantineAvailable"`
	QuarantineReason    *string                `json:"quarantineReason"`
	ScannedAt           string                 `json:"scannedAt"`
}

// CleanupItemRef 是 MIG_018 data.items[] 元素。
type CleanupItemRef struct {
	ItemID string `json:"itemId"`
	Reason string `json:"reason"`
}

// SelectionItemRef 是 MIG_003 data.items[] 元素。
type SelectionItemRef struct {
	ItemID      string  `json:"itemId"`
	Reason      string  `json:"reason"`
	Feasibility *string `json:"feasibility,omitempty"`
}
