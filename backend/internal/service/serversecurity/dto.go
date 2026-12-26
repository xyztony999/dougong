package serversecurity

import "encoding/json"

// dto.go 定义 server-security 模块全部请求/响应 DTO（api-server-security.md
// v1.0 §4.1~§4.6 / §5.1；字段 camelCase，可空字段显式指针（JSON null），
// 数组字段始终非 nil 数组——D-02/D-20）。

// ---------- 请求体 ----------

// SshUpdateRequest 是 POST /security/ssh/update 请求体（changes 为受管键子集；
// 原始 JSON 由服务层逐键严格解析与校验）。
type SshUpdateRequest struct {
	Changes           json.RawMessage `json:"changes"`
	ConfirmDanger     bool            `json:"confirmDanger"`
	AcknowledgeNoKeys bool            `json:"acknowledgeNoKeys"`
}

// SshKeyAddRequest 是 POST /security/ssh-key/add 请求体。
type SshKeyAddRequest struct {
	User          string `json:"user"`
	PublicKey     string `json:"publicKey"`
	ConfirmDanger bool   `json:"confirmDanger"`
}

// SshKeyDeleteRequest 是 POST /security/ssh-key/delete 请求体。
type SshKeyDeleteRequest struct {
	User          string `json:"user"`
	Fingerprint   string `json:"fingerprint"`
	ConfirmDanger bool   `json:"confirmDanger"`
}

// SshKeyFixRequest 是 POST /security/ssh-key/fix-permissions 请求体。
type SshKeyFixRequest struct {
	User          string `json:"user"`
	ConfirmDanger bool   `json:"confirmDanger"`
}

// ConfirmRequest 是 `{confirmDanger?: boolean}` 形状写接口的通用请求体。
type ConfirmRequest struct {
	ConfirmDanger bool `json:"confirmDanger"`
}

// JailUpdateRequest 是 POST /security/jail/update 请求体。
type JailUpdateRequest struct {
	Params        json.RawMessage `json:"params"`
	ConfirmDanger bool            `json:"confirmDanger"`
}

// BanUnbanRequest 是 POST /security/ban/unban 请求体。
type BanUnbanRequest struct {
	IP            string `json:"ip"`
	ConfirmDanger bool   `json:"confirmDanger"`
}

// UserCreateRequest 是 POST /security/user/create 请求体。
type UserCreateRequest struct {
	Username      string   `json:"username"`
	CreateHome    *bool    `json:"createHome"`
	Shell         string   `json:"shell"`
	PrimaryGroup  *string  `json:"primaryGroup"`
	Groups        []string `json:"groups"`
	ConfirmDanger bool     `json:"confirmDanger"`
}

// UserDeleteRequest 是 POST /security/user/delete 请求体。
type UserDeleteRequest struct {
	Username          string `json:"username"`
	RemoveHome        bool   `json:"removeHome"`
	ConfirmDanger     bool   `json:"confirmDanger"`
	ConfirmRemoveHome bool   `json:"confirmRemoveHome"`
}

// UserLockRequest 是 user/lock 与 user/unlock 共用请求体。
type UserLockRequest struct {
	Username      string `json:"username"`
	ConfirmDanger bool   `json:"confirmDanger"`
}

// UserResetPasswordRequest 是 POST /security/user/reset-password 请求体
// （请求体仅服务端内存态处理，不落日志/审计/库）。
type UserResetPasswordRequest struct {
	Username      string `json:"username"`
	NewPassword   string `json:"newPassword"`
	ConfirmDanger bool   `json:"confirmDanger"`
}

// GroupCreateRequest 是 POST /security/group/create 请求体。
type GroupCreateRequest struct {
	GroupName     string `json:"groupName"`
	ConfirmDanger bool   `json:"confirmDanger"`
}

// GroupDeleteRequest 是 POST /security/group/delete 请求体。
type GroupDeleteRequest struct {
	GroupName     string `json:"groupName"`
	ConfirmDanger bool   `json:"confirmDanger"`
}

// GroupMemberRequest 是 group/add-member 与 group/remove-member 共用请求体。
type GroupMemberRequest struct {
	GroupName     string `json:"groupName"`
	Username      string `json:"username"`
	ConfirmDanger bool   `json:"confirmDanger"`
}

// SudoSaveRequest 是 POST /security/sudo/save 请求体（commands 为 "ALL" 或
// 绝对路径命令数组，原始 JSON 由服务层严格解析）。
type SudoSaveRequest struct {
	PrincipalType string          `json:"principalType"`
	Principal     string          `json:"principal"`
	Commands      json.RawMessage `json:"commands"`
	Nopasswd      bool            `json:"nopasswd"`
	ConfirmDanger bool            `json:"confirmDanger"`
}

// SudoDeleteRequest 是 POST /security/sudo/delete 请求体。
type SudoDeleteRequest struct {
	FileName      string `json:"fileName"`
	ConfirmDanger bool   `json:"confirmDanger"`
}

// CheckFixRequest 是 POST /security/check/fix 请求体。
type CheckFixRequest struct {
	Items             []string `json:"items"`
	ConfirmDanger     bool     `json:"confirmDanger"`
	AcknowledgeNoKeys bool     `json:"acknowledgeNoKeys"`
}

// UpdateInstallRequest 是 POST /security/update/install 请求体。
type UpdateInstallRequest struct {
	PackageNames  []string `json:"packageNames"`
	All           bool     `json:"all"`
	ConfirmDanger bool     `json:"confirmDanger"`
}

// ---------- security_task ----------

// TaskSummary 是任务列表条目（task/list items[]）。
type TaskSummary struct {
	ID             int64   `json:"id"`
	Action         string  `json:"action"`
	Status         string  `json:"status"`
	RequestedBy    string  `json:"requestedBy"`
	PackageCount   int     `json:"packageCount"`
	SucceededCount int     `json:"succeededCount"`
	FailedCount    int     `json:"failedCount"`
	RebootRequired *bool   `json:"rebootRequired"`
	CreatedAt      string  `json:"createdAt"`
	StartedAt      *string `json:"startedAt"`
	FinishedAt     *string `json:"finishedAt"`
	Error          *string `json:"error"`
}

// TaskListData 是 GET /security/task/list 响应 data。
type TaskListData struct {
	Items          []TaskSummary `json:"items"`
	Total          int64         `json:"total"`
	Page           int           `json:"page"`
	PageSize       int           `json:"pageSize"`
	InFlightTaskID *int64        `json:"inFlightTaskId"`
	GeneratedAt    string        `json:"generatedAt"`
}

// TaskPackageResult 是任务逐包结果 DTO（域内对象-实体 安全任务包结果）。
type TaskPackageResult struct {
	Name           string  `json:"name"`
	CurrentVersion *string `json:"currentVersion"`
	TargetVersion  *string `json:"targetVersion"`
	Result         string  `json:"result"`
	Error          *string `json:"error"`
}

// TaskDetail 是 GET /security/task/detail 响应 data。
type TaskDetail struct {
	ID             int64               `json:"id"`
	Action         string              `json:"action"`
	Status         string              `json:"status"`
	RequestedBy    string              `json:"requestedBy"`
	PackageCount   int                 `json:"packageCount"`
	SucceededCount int                 `json:"succeededCount"`
	FailedCount    int                 `json:"failedCount"`
	RebootRequired *bool               `json:"rebootRequired"`
	CreatedAt      string              `json:"createdAt"`
	StartedAt      *string             `json:"startedAt"`
	FinishedAt     *string             `json:"finishedAt"`
	Error          *string             `json:"error"`
	PackageNames   []string            `json:"packageNames"`
	PackageResults []TaskPackageResult `json:"packageResults"`
	OutputTail     string              `json:"outputTail"`
}

// ---------- SSH ----------

// SshdInfo 是 sshd 安装与服务态投影。
type SshdInfo struct {
	Installed    bool    `json:"installed"`
	Version      *string `json:"version"`
	UnitName     *string `json:"unitName"`
	ActiveState  *string `json:"activeState"`
	SubState     *string `json:"subState"`
	EnabledState *string `json:"enabledState"`
}

// SshInclude 是主配置 Include 解析结果。
type SshInclude struct {
	Detected          bool     `json:"detected"`
	DropInDir         string   `json:"dropInDir"`
	DropInDirWritable bool     `json:"dropInDirWritable"`
	Files             []string `json:"files"`
}

// SshManagedItem 是单个受管安全项生效值。
type SshManagedItem struct {
	Key            string `json:"key"`
	EffectiveValue string `json:"effectiveValue"`
	Source         string `json:"source"`
}

// SshStatusData 是 GET /security/ssh/status 响应 data。
type SshStatusData struct {
	Sshd         SshdInfo         `json:"sshd"`
	Include      SshInclude       `json:"include"`
	DropInFile   string           `json:"dropInFile"`
	ManagedItems []SshManagedItem `json:"managedItems"`
	GeneratedAt  string           `json:"generatedAt"`
}

// SshConfigFile 是配置原文文件条目。
type SshConfigFile struct {
	Path      string `json:"path"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	SizeBytes int64  `json:"sizeBytes"`
	Truncated bool   `json:"truncated"`
}

// SshConfigData 是 GET /security/ssh/config 响应 data。
type SshConfigData struct {
	Files          []SshConfigFile `json:"files"`
	TotalSizeBytes int64           `json:"totalSizeBytes"`
	GeneratedAt    string          `json:"generatedAt"`
}

// UnitStatus 是 systemd 单元状态投影（fail2ban/sshd 共用形状）。
type UnitStatus struct {
	UnitName     string  `json:"unitName"`
	ActiveState  *string `json:"activeState"`
	SubState     *string `json:"subState"`
	EnabledState *string `json:"enabledState"`
}

// SshUpdateResult 是 POST /security/ssh/update 响应 data。
type SshUpdateResult struct {
	Changed        bool             `json:"changed"`
	AppliedKeys    []string         `json:"appliedKeys"`
	BackupFile     *string          `json:"backupFile"`
	Reloaded       bool             `json:"reloaded"`
	ServiceState   *UnitStatus      `json:"serviceState"`
	EffectiveItems []SshManagedItem `json:"effectiveItems"`
}

// SshKeyItem 是公钥条目（仅类型/指纹/注释/行号，永不返回公钥原文）。
type SshKeyItem struct {
	Type        string `json:"type"`
	Fingerprint string `json:"fingerprint"`
	Comment     string `json:"comment"`
	Line        int    `json:"line"`
}

// SshKeyPermission 是公钥目录与文件权限状态。
type SshKeyPermission struct {
	SshDirExists         bool    `json:"sshDirExists"`
	SshDirMode           *string `json:"sshDirMode"`
	AuthorizedKeysExists bool    `json:"authorizedKeysExists"`
	AuthorizedKeysMode   *string `json:"authorizedKeysMode"`
	OwnerOK              bool    `json:"ownerOk"`
	Compliant            bool    `json:"compliant"`
	SymlinkBlocked       bool    `json:"symlinkBlocked"`
}

// SshKeyUser 是单个可管理用户的公钥投影。
type SshKeyUser struct {
	User       string           `json:"user"`
	UID        int              `json:"uid"`
	Home       string           `json:"home"`
	Keys       []SshKeyItem     `json:"keys"`
	Permission SshKeyPermission `json:"permission"`
	Error      *string          `json:"error"`
}

// SshKeyListData 是 GET /security/ssh-key/list 响应 data。
type SshKeyListData struct {
	Users       []SshKeyUser `json:"users"`
	GeneratedAt string       `json:"generatedAt"`
}

// SshKeyAddResult 是 POST /security/ssh-key/add 响应 data。
type SshKeyAddResult struct {
	User       string           `json:"user"`
	Added      bool             `json:"added"`
	Key        SshKeyItem       `json:"key"`
	Permission SshKeyPermission `json:"permission"`
}

// SshKeyDeleteResult 是 POST /security/ssh-key/delete 响应 data。
type SshKeyDeleteResult struct {
	User           string `json:"user"`
	Deleted        bool   `json:"deleted"`
	Fingerprint    string `json:"fingerprint"`
	RemainingCount int    `json:"remainingCount"`
}

// SshKeyFixItem 是权限修正成功条目。
type SshKeyFixItem struct {
	User    string   `json:"user"`
	Changes []string `json:"changes"`
}

// SshKeySkipItem 是权限修正跳过条目。
type SshKeySkipItem struct {
	User   string `json:"user"`
	Reason string `json:"reason"`
}

// SshKeyFixResult 是 POST /security/ssh-key/fix-permissions 响应 data。
type SshKeyFixResult struct {
	Changed bool             `json:"changed"`
	Fixed   []SshKeyFixItem  `json:"fixed"`
	Skipped []SshKeySkipItem `json:"skipped"`
}

// ---------- fail2ban ----------

// Fail2banJailItem 是 jail 概览条目。
type Fail2banJailItem struct {
	Name        string `json:"name"`
	Enabled     *bool  `json:"enabled"`
	BannedCount *int   `json:"bannedCount"`
}

// Fail2banStatusData 是 GET /security/fail2ban/status 响应 data。
type Fail2banStatusData struct {
	Installed      bool               `json:"installed"`
	Version        *string            `json:"version"`
	Unit           UnitStatus         `json:"unit"`
	Jails          []Fail2banJailItem `json:"jails"`
	JailsAvailable bool               `json:"jailsAvailable"`
	JailsReason    *string            `json:"jailsReason"`
	GeneratedAt    string             `json:"generatedAt"`
}

// Fail2banLogData 是 GET /security/fail2ban/logs 响应 data。
type Fail2banLogData struct {
	Source      *string  `json:"source"`
	Lines       []string `json:"lines"`
	Unavailable bool     `json:"unavailable"`
	Reason      *string  `json:"reason"`
	GeneratedAt string   `json:"generatedAt"`
}

// Fail2banInstallResult 是 POST /security/fail2ban/install 响应 data。
type Fail2banInstallResult struct {
	Installed        bool    `json:"installed"`
	AlreadyInstalled bool    `json:"alreadyInstalled"`
	TaskID           *int64  `json:"taskId"`
	Action           *string `json:"action"`
	Status           *string `json:"status"`
}

// Fail2banServiceResult 是 fail2ban 服务操作响应 data。
type Fail2banServiceResult struct {
	Action string     `json:"action"`
	Unit   UnitStatus `json:"unit"`
}

// JailParams 是 sshd jail 受管 5 参数。
type JailParams struct {
	Enabled  bool     `json:"enabled"`
	Maxretry int      `json:"maxretry"`
	Findtime int      `json:"findtime"`
	Bantime  int      `json:"bantime"`
	IgnoreIP []string `json:"ignoreip"`
}

// JailGetData 是 GET /security/jail/get 响应 data。
type JailGetData struct {
	Installed         bool        `json:"installed"`
	Jail              string      `json:"jail"`
	Params            *JailParams `json:"params"`
	ManagedFile       string      `json:"managedFile"`
	ManagedFileExists bool        `json:"managedFileExists"`
	GeneratedAt       string      `json:"generatedAt"`
}

// JailUpdateResult 是 POST /security/jail/update 响应 data。
type JailUpdateResult struct {
	Changed    bool        `json:"changed"`
	Params     JailParams  `json:"params"`
	BackupFile *string     `json:"backupFile"`
	Unit       *UnitStatus `json:"unit"`
}

// Fail2banSshdBans 是 sshd jail 封禁列表。
type Fail2banSshdBans struct {
	Name        string   `json:"name"`
	BannedIPs   []string `json:"bannedIps"`
	BannedCount int      `json:"bannedCount"`
}

// Fail2banBanListData 是 GET /security/ban/list 响应 data。
type Fail2banBanListData struct {
	Installed   bool               `json:"installed"`
	Running     bool               `json:"running"`
	Sshd        Fail2banSshdBans   `json:"sshd"`
	Jails       []Fail2banJailItem `json:"jails"`
	GeneratedAt string             `json:"generatedAt"`
}

// BanUnbanResult 是 POST /security/ban/unban 响应 data。
type BanUnbanResult struct {
	IP        string   `json:"ip"`
	Unbanned  bool     `json:"unbanned"`
	BannedIPs []string `json:"bannedIps"`
}

// ---------- 系统用户 / 用户组 / sudo ----------

// SecurityUserItem 是系统用户列表条目（口令状态仅派生布尔，不含哈希）。
type SecurityUserItem struct {
	Username      string `json:"username"`
	UID           int    `json:"uid"`
	GID           int    `json:"gid"`
	Comment       string `json:"comment"`
	Home          string `json:"home"`
	Shell         string `json:"shell"`
	IsRegular     bool   `json:"isRegular"`
	IsProtected   bool   `json:"isProtected"`
	Locked        *bool  `json:"locked"`
	PasswordSet   *bool  `json:"passwordSet"`
	EmptyPassword *bool  `json:"emptyPassword"`
}

// SecurityUserListData 是 GET /security/user/list 响应 data。
type SecurityUserListData struct {
	Items           []SecurityUserItem `json:"items"`
	Total           int                `json:"total"`
	Page            int                `json:"page"`
	PageSize        int                `json:"pageSize"`
	ShadowAvailable bool               `json:"shadowAvailable"`
	GeneratedAt     string             `json:"generatedAt"`
}

// UserGroupMembership 是用户所属组成员关系。
type UserGroupMembership struct {
	Name    string `json:"name"`
	GID     int    `json:"gid"`
	Primary bool   `json:"primary"`
}

// SudoSource 是用户详情中的 sudo 授权来源摘要。
type SudoSource struct {
	FileName    string   `json:"fileName"`
	Managed     bool     `json:"managed"`
	Nopasswd    bool     `json:"nopasswd"`
	CommandsAll bool     `json:"commandsAll"`
	Commands    []string `json:"commands"`
}

// SSHKeySummaryItem 是用户详情中的公钥摘要条目（不含原文）。
type SSHKeySummaryItem struct {
	Type        string `json:"type"`
	Fingerprint string `json:"fingerprint"`
	Comment     string `json:"comment"`
	Line        int    `json:"line"`
}

// SSHKeySummary 是用户详情中的 SSH 公钥摘要。
type SSHKeySummary struct {
	Count int                 `json:"count"`
	Keys  []SSHKeySummaryItem `json:"keys"`
}

// UserSession 是用户当前登录会话（who 解析尽力而为）。
type UserSession struct {
	Tty     *string `json:"tty"`
	From    string  `json:"from"`
	LoginAt *string `json:"loginAt"`
}

// SecurityUserDetail 是 GET /security/user/detail 响应 data（也用于 create 响应 user）。
type SecurityUserDetail struct {
	Username      string                `json:"username"`
	UID           int                   `json:"uid"`
	GID           int                   `json:"gid"`
	Comment       string                `json:"comment"`
	Home          string                `json:"home"`
	Shell         string                `json:"shell"`
	IsRegular     bool                  `json:"isRegular"`
	IsProtected   bool                  `json:"isProtected"`
	Locked        *bool                 `json:"locked"`
	PasswordSet   *bool                 `json:"passwordSet"`
	EmptyPassword *bool                 `json:"emptyPassword"`
	Groups        []UserGroupMembership `json:"groups"`
	SudoSources   []SudoSource          `json:"sudoSources"`
	SSHKeys       *SSHKeySummary        `json:"sshKeys"`
	Sessions      []UserSession         `json:"sessions"`
	LastLogin     *string               `json:"lastLogin"`
	GeneratedAt   string                `json:"generatedAt"`
}

// UserCreateResult 是 POST /security/user/create 响应 data。
type UserCreateResult struct {
	User SecurityUserDetail `json:"user"`
}

// UserDeleteResult 是 POST /security/user/delete 响应 data。
type UserDeleteResult struct {
	Username    string `json:"username"`
	UID         int    `json:"uid"`
	Deleted     bool   `json:"deleted"`
	HomeRemoved bool   `json:"homeRemoved"`
}

// UserLockResult 是 user/lock 与 user/unlock 响应 data。
type UserLockResult struct {
	Username string `json:"username"`
	Locked   bool   `json:"locked"`
	Changed  bool   `json:"changed"`
}

// UserResetPasswordResult 是 POST /security/user/reset-password 响应 data。
type UserResetPasswordResult struct {
	Username      string `json:"username"`
	PasswordReset bool   `json:"passwordReset"`
}

// SecurityGroupItem 是用户组条目。
type SecurityGroupItem struct {
	Name      string   `json:"name"`
	GID       int      `json:"gid"`
	Members   []string `json:"members"`
	IsSystem  bool     `json:"isSystem"`
	PrimaryOf []string `json:"primaryOf"`
}

// SecurityGroupListData 是 GET /security/group/list 响应 data。
type SecurityGroupListData struct {
	Items       []SecurityGroupItem `json:"items"`
	Total       int                 `json:"total"`
	GeneratedAt string              `json:"generatedAt"`
}

// GroupCreateResult 是 POST /security/group/create 响应 data。
type GroupCreateResult struct {
	Group SecurityGroupItem `json:"group"`
}

// GroupDeleteResult 是 POST /security/group/delete 响应 data。
type GroupDeleteResult struct {
	GroupName string `json:"groupName"`
	Deleted   bool   `json:"deleted"`
}

// GroupMemberResult 是 group/add-member 与 group/remove-member 响应 data。
type GroupMemberResult struct {
	GroupName string `json:"groupName"`
	Username  string `json:"username"`
	Changed   bool   `json:"changed"`
}

// SudoGrant 是 sudo 授权条目。
type SudoGrant struct {
	PrincipalType string   `json:"principalType"`
	Principal     string   `json:"principal"`
	Nopasswd      bool     `json:"nopasswd"`
	CommandsAll   bool     `json:"commandsAll"`
	Commands      []string `json:"commands"`
}

// SudoFileItem 是 sudoers.d 单文件摘要。
type SudoFileItem struct {
	FileName   string      `json:"fileName"`
	Managed    bool        `json:"managed"`
	Mode       *string     `json:"mode"`
	Owner      *string     `json:"owner"`
	Grants     []SudoGrant `json:"grants"`
	ParseError *string     `json:"parseError"`
}

// SudoListData 是 GET /security/sudo/list 响应 data。
type SudoListData struct {
	DirAvailable bool           `json:"dirAvailable"`
	Items        []SudoFileItem `json:"items"`
	GeneratedAt  string         `json:"generatedAt"`
}

// SudoSaveResult 是 POST /security/sudo/save 响应 data。
type SudoSaveResult struct {
	FileName string       `json:"fileName"`
	Created  bool         `json:"created"`
	Changed  bool         `json:"changed"`
	File     SudoFileItem `json:"file"`
}

// SudoDeleteResult 是 POST /security/sudo/delete 响应 data。
type SudoDeleteResult struct {
	FileName string `json:"fileName"`
	Deleted  bool   `json:"deleted"`
}

// ---------- 巡检 ----------

// SecurityCheckItem 是单个巡检项。
type SecurityCheckItem struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Status     string  `json:"status"`
	Evidence   string  `json:"evidence"`
	Suggestion string  `json:"suggestion"`
	Fixable    bool    `json:"fixable"`
	FixAction  *string `json:"fixAction"`
	Reason     *string `json:"reason"`
}

// CheckSummary 是巡检汇总计数（四项之和=12）。
type CheckSummary struct {
	Risk    int `json:"risk"`
	Info    int `json:"info"`
	Pass    int `json:"pass"`
	Unknown int `json:"unknown"`
}

// SecurityCheckScanData 是 GET /security/check/scan 响应 data。
type SecurityCheckScanData struct {
	Items     []SecurityCheckItem `json:"items"`
	Summary   CheckSummary        `json:"summary"`
	ScannedAt string              `json:"scannedAt"`
}

// CheckFixItemResult 是巡检修复逐项结果。
type CheckFixItemResult struct {
	ID         string `json:"id"`
	Result     string `json:"result"`
	Message    string `json:"message"`
	RolledBack bool   `json:"rolledBack"`
}

// CheckFixResult 是 POST /security/check/fix 响应 data。
type CheckFixResult struct {
	Results []CheckFixItemResult  `json:"results"`
	Scan    SecurityCheckScanData `json:"scan"`
}

// ---------- 安全更新 ----------

// SecurityUpdatePackage 是安全更新包条目。
type SecurityUpdatePackage struct {
	Name             string  `json:"name"`
	CurrentVersion   string  `json:"currentVersion"`
	CandidateVersion string  `json:"candidateVersion"`
	Source           string  `json:"source"`
	Summary          *string `json:"summary"`
}

// SecurityUpdateListData 是 GET /security/update/list 与 POST /security/update/refresh 响应 data。
type SecurityUpdateListData struct {
	Manager              string                  `json:"manager"`
	SecurityUpdates      []SecurityUpdatePackage `json:"securityUpdates"`
	OtherUpgradableCount int                     `json:"otherUpgradableCount"`
	CheckedAt            string                  `json:"checkedAt"`
}

// UpdateInstallResult 是 POST /security/update/install 响应 data。
type UpdateInstallResult struct {
	TaskID       int64    `json:"taskId"`
	Action       string   `json:"action"`
	Status       string   `json:"status"`
	PackageNames []string `json:"packageNames"`
}
