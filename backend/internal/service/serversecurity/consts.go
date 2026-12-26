// Package serversecurity 是服务器安全（server-security）模块应用服务
// （api-server-security.md v1.0）：SSH 安全防护、authorized_keys 公钥管理、
// fail2ban 登录防护、Linux 系统用户与用户组、sudoers.d 授权管理、安全基线
// 巡检与一键修复、系统安全更新，以及承载耗时变更的 security_task 异步任务
// 台账（迁移 050）。service 不感知 HTTP/gin；本机文件、外部命令、systemd、
// journal、firewall OHS、系统包通道 OHS、审计均经接口注入，测试注入替身；
// 外部命令一律参数数组（R-08 禁 shell 拼接）；零外部网络（除管理员显式
// 刷新软件源索引经 env-mgmt 通道，R-09 用户主动例外）。
package serversecurity

import (
	"time"

	"github.com/dougong/dougong/backend/internal/store/serversecurity"
)

// 业务常量（api-server-security.md §3.4，编译期常量，非配置项；D-22）。
const (
	// BackupRoot 是写前备份根目录名（{面板数据目录}/security-backup）。
	BackupRoot = "security-backup"
	// BackupKeep 是每目标文件保留最近备份份数。
	BackupKeep = 20
	// SshMainConfig 是 sshd 主配置（白名单路径）。
	SshMainConfig = "/etc/ssh/sshd_config"
	// SshDropInDir / SshDropInFile 是 SSH drop-in 目录与受管文件。
	SshDropInDir  = "/etc/ssh/sshd_config.d"
	SshDropInFile = "00-dougong.conf"
	// SshManagedBegin / SshManagedEnd 是主配置受控块标记。
	SshManagedBegin = "# BEGIN dougong managed"
	SshManagedEnd   = "# END dougong managed"
	// SshRawMaxFileBytes / SshRawMaxTotalBytes 是配置原文读取上限。
	SshRawMaxFileBytes  = 131072
	SshRawMaxTotalBytes = 262144
	// AuthorizedKeysMaxBytes 是 authorized_keys 读取上限（1 MiB）。
	AuthorizedKeysMaxBytes = 1048576
	// Fail2banUnit / Fail2banClientBin 是 fail2ban 服务单元与客户端命令名。
	Fail2banUnit      = "fail2ban.service"
	Fail2banClientBin = "fail2ban-client"
	// Fail2banJailName 是唯一受管 jail 名。
	Fail2banJailName = "sshd"
	// Fail2banJailFile 是 sshd jail 受管落点。
	Fail2banJailFile = "/etc/fail2ban/jail.d/99-dougong-sshd.local"
	// Fail2banLogFile 是日志优先读取文件（白名单）。
	Fail2banLogFile = "/var/log/fail2ban.log"
	// Fail2banLogMaxLines / Fail2banLogMaxReadBytes 是日志尾部行数/字节上限。
	Fail2banLogMaxLines     = 200
	Fail2banLogMaxReadBytes = 2097152
	// SudoersDir / SudoersManagedMarker 是 sudoers 目录与面板管理文件首行标记。
	SudoersDir           = "/etc/sudoers.d"
	SudoersManagedMarker = "# dougong: managed sudoers"
	// SudoersMaxFileBytes / SudoersMaxCommands 是 sudoers 单文件大小/命令数上限。
	SudoersMaxFileBytes = 65536
	SudoersMaxCommands  = 16
	// TaskOutputTailLines / TaskOutputTailMaxBytes 是任务输出尾部上限。
	TaskOutputTailLines    = 200
	TaskOutputTailMaxBytes = 16384
	// InstallTimeout 是任务安装步骤超时。
	InstallTimeout = 600 * time.Second
	// CmdTimeout 是单条外部命令超时。
	CmdTimeout = 10 * time.Second
	// ScanTotalTimeout / ScanItemTimeout 是巡检整体/单依赖超时。
	ScanTotalTimeout = 30 * time.Second
	ScanItemTimeout  = 5 * time.Second
	// MaxUpdatePackages 是单次安全更新安装包数上限。
	MaxUpdatePackages = 200
	// ListPageSizeDefault / ListPageSizeMax 是列表分页默认/上限。
	ListPageSizeDefault = 20
	ListPageSizeMax     = 100
	// UserReservedName 是 root 保留名。
	UserReservedName = "root"
	// RegularUIDMin / RegularUIDMaxExclusive 是普通登录用户 UID 区间。
	RegularUIDMin          = 1000
	RegularUIDMaxExclusive = 65534
	// RegularGIDMin 是非系统用户组 GID 下限。
	RegularGIDMin = 1000
	// PasswordMin / PasswordMax 是系统用户密码长度范围（UTF-8 码点）。
	PasswordMin = 8
	PasswordMax = 128
	// ErrTextInterrupted 是面板重启中断错误文本（无 SEC_ 前缀，I-04）。
	ErrTextInterrupted = serversecurity.InterruptedError
)

// 任务动作 / 状态 / 逐包结果（单一事实源在 store 层，与枚举池一致）。
const (
	TaskActionFail2banInstall       = serversecurity.ActionFail2banInstall
	TaskActionSecurityUpdateInstall = serversecurity.ActionSecurityUpdateInstall

	TaskStatusPending   = serversecurity.StatusPending
	TaskStatusRunning   = serversecurity.StatusRunning
	TaskStatusSucceeded = serversecurity.StatusSucceeded
	TaskStatusFailed    = serversecurity.StatusFailed

	PackageResultSucceeded = serversecurity.PackageResultSucceeded
	PackageResultFailed    = serversecurity.PackageResultFailed
	PackageResultSkipped   = serversecurity.PackageResultSkipped
)

// 枚举取值（引用 04-business-enum.md；非枚举池的编译期常量在下方单列）。
const (
	// security_check_status（巡检项状态）。
	CheckStatusPass    = "pass"
	CheckStatusInfo    = "info"
	CheckStatusRisk    = "risk"
	CheckStatusUnknown = "unknown"

	// security_check_fix_result（巡检修复逐项结果）。
	FixResultSucceeded = "succeeded"
	FixResultFailed    = "failed"
	FixResultSkipped   = "skipped"
	FixResultManual    = "manual"

	// ssh_permit_root_login 取值域。
	PermitRootYes                = "yes"
	PermitRootNo                 = "no"
	PermitRootProhibitPassword   = "prohibit-password"
	PermitRootForcedCommandsOnly = "forced-commands-only"

	// package_manager_family。
	PackageManagerApt = "apt"
	PackageManagerDnf = "dnf"
	PackageManagerYum = "yum"
)

// 审计动作码 / 对象类型（api-server-security.md §3.4；已登记 audit 字典）。
const (
	AuditActionSshdConfigUpdated            = "sshd_config_updated"
	AuditActionSSHKeyAdded                  = "ssh_key_added"
	AuditActionSSHKeyDeleted                = "ssh_key_deleted"
	AuditActionSSHKeyPermissionFixed        = "ssh_key_permission_fixed"
	AuditActionFail2banJailUpdated          = "fail2ban_jail_updated"
	AuditActionFail2banServiceChanged       = "fail2ban_service_changed"
	AuditActionFail2banBanRemoved           = "fail2ban_ban_removed"
	AuditActionSystemUserCreated            = "system_user_created"
	AuditActionSystemUserDeleted            = "system_user_deleted"
	AuditActionSystemUserLocked             = "system_user_locked"
	AuditActionSystemUserUnlocked           = "system_user_unlocked"
	AuditActionSystemUserPasswordReset      = "system_user_password_reset"
	AuditActionSystemGroupCreated           = "system_group_created"
	AuditActionSystemGroupDeleted           = "system_group_deleted"
	AuditActionSystemGroupMemberAdded       = "system_group_member_added"
	AuditActionSystemGroupMemberRemoved     = "system_group_member_removed"
	AuditActionSudoGrantCreated             = "sudo_grant_created"
	AuditActionSudoGrantUpdated             = "sudo_grant_updated"
	AuditActionSudoGrantDeleted             = "sudo_grant_deleted"
	AuditActionSecurityCheckFixed           = "security_check_fixed"
	AuditActionSecurityUpdateIndexRefreshed = "security_update_index_refreshed"
	AuditActionSecurityTaskCreated          = "security_task_created"
	AuditActionSecurityTaskFinished         = "security_task_finished"

	ObjectTypeSshdConfig         = "sshd_config"
	ObjectTypeSSHAuthorizedKey   = "ssh_authorized_key"
	ObjectTypeFail2banJail       = "fail2ban_jail"
	ObjectTypeFail2banService    = "fail2ban_service"
	ObjectTypeFail2banBan        = "fail2ban_ban"
	ObjectTypeSystemUser         = "system_user"
	ObjectTypeSystemGroup        = "system_group"
	ObjectTypeSudoGrant          = "sudo_grant"
	ObjectTypeSecurityCheck      = "security_check"
	ObjectTypeSystemPackageIndex = "system_package_index"
	ObjectTypeSecurityTask       = "security_task"
)

// 受管 SSH 安全项（12 键，顺序即展示/渲染顺序）。
var sshManagedKeys = []string{
	"port", "permitRootLogin", "passwordAuthentication", "pubkeyAuthentication",
	"permitEmptyPasswords", "maxAuthTries", "maxSessions", "loginGraceTime",
	"clientAliveInterval", "clientAliveCountMax", "allowUsers", "denyUsers",
}

// sshDirectiveOf 是 API 键 → sshd 指令名映射。
var sshDirectiveOf = map[string]string{
	"port":                   "Port",
	"permitRootLogin":        "PermitRootLogin",
	"passwordAuthentication": "PasswordAuthentication",
	"pubkeyAuthentication":   "PubkeyAuthentication",
	"permitEmptyPasswords":   "PermitEmptyPasswords",
	"maxAuthTries":           "MaxAuthTries",
	"maxSessions":            "MaxSessions",
	"loginGraceTime":         "LoginGraceTime",
	"clientAliveInterval":    "ClientAliveInterval",
	"clientAliveCountMax":    "ClientAliveCountMax",
	"allowUsers":             "AllowUsers",
	"denyUsers":              "DenyUsers",
}

// sshKeyTypes 是公钥类型白名单（ssh_key_type 枚举 7 值）。
var sshKeyTypes = map[string]bool{
	"ssh-ed25519":                        true,
	"ssh-rsa":                            true,
	"ecdsa-sha2-nistp256":                true,
	"ecdsa-sha2-nistp384":                true,
	"ecdsa-sha2-nistp521":                true,
	"sk-ssh-ed25519@openssh.com":         true,
	"sk-ecdsa-sha2-nistp256@openssh.com": true,
}

// sshDefaults 是受管 12 键默认回显（SECURITY_SSH_DEFAULTS，§4.2.1 已定稿）。
var sshDefaults = sshValues{
	Port:                   22,
	PermitRootLogin:        PermitRootProhibitPassword,
	PasswordAuthentication: true,
	PubkeyAuthentication:   true,
	PermitEmptyPasswords:   false,
	MaxAuthTries:           6,
	MaxSessions:            10,
	LoginGraceTime:         120,
	ClientAliveInterval:    0,
	ClientAliveCountMax:    3,
	AllowUsers:             []string{},
	DenyUsers:              []string{},
}

// fail2banDefaultParams 是受管文件缺省时的回显默认值（SECURITY_FAIL2BAN_DEFAULT_PARAMS）。
var fail2banDefaultParams = JailParams{
	Enabled: false, Maxretry: 5, Findtime: 600, Bantime: 600, IgnoreIP: []string{},
}

// CheckIDs 是 12 项巡检标识（SECURITY_CHECK_IDS，顺序即下发顺序）。
var CheckIDs = []string{
	"empty_password", "uid_zero_extra", "root_ssh_login", "password_auth_enabled",
	"permit_empty_passwords", "max_auth_tries", "ssh_port", "open_ports_firewall",
	"security_updates", "selinux_apparmor", "fail2ban_status", "authorized_keys_permission",
}

// checkNames 是 12 项巡检展示名（服务端权威下发）。
var checkNames = map[string]string{
	"empty_password":             "空口令账号",
	"uid_zero_extra":             "多余 UID 0 账号",
	"root_ssh_login":             "root SSH 登录",
	"password_auth_enabled":      "SSH 密码登录",
	"permit_empty_passwords":     "SSH 允许空口令",
	"max_auth_tries":             "SSH 最大认证尝试次数",
	"ssh_port":                   "SSH 端口",
	"open_ports_firewall":        "开放端口与防火墙对照",
	"security_updates":           "待更新安全补丁",
	"selinux_apparmor":           "SELinux/AppArmor 状态",
	"fail2ban_status":            "fail2ban 登录防护",
	"authorized_keys_permission": "公钥目录与文件权限",
}

// checkFixableIDs 是 5 项可一键修复标识 → fixAction 常量（§4.5.1）。
var checkFixableIDs = map[string]string{
	"root_ssh_login":             "set_permit_root_login",
	"password_auth_enabled":      "disable_password_auth",
	"permit_empty_passwords":     "disable_empty_passwords",
	"fail2ban_status":            "enable_fail2ban_sshd_jail",
	"authorized_keys_permission": "fix_authorized_keys_permission",
}

// 写互斥作用域（SEC_003 data.scope）。
const (
	LockScopeSSH      = "ssh"
	LockScopeSSHKey   = "ssh-key"
	LockScopeFail2ban = "fail2ban"
	LockScopeSudoers  = "sudoers"
	LockScopeAccount  = "account"
)

// 刷新索引与安全更新安装的固定风险提示文案。
const (
	riskMsgInstallPackage = "将通过系统包管理器安装 fail2ban"
	riskMsgRefreshIndex   = "将联网刷新本机软件源索引（需要网络连接）"
	riskMsgUpdateInstall  = "系统包更新不可自动回滚、可能影响运行中的服务，且安装后不会自动重启系统或服务"
)
