package errcode

// server-security 模块错误码（api-server-security.md v1.0 §3.4，SEC_001~SEC_044；
// 鉴权/CSRF/越界复用 AUTH 码族，访问频次超限复用 panel-core RATE_LIMITED）。
// 字段级校验统一 SEC_001（data.fields 定位字段，data.reason 可附原因）；
// 执行期失败 SEC_043/044 写入 task.error 文本（非同步包络错误）。
var (
	// ErrSecInvalidParam SEC_001 参数错误（body/query 绑定失败、必填缺失、
	// 字段校验失败 data.fields、枚举/筛选值非法、分页越界等）。
	ErrSecInvalidParam = New("SEC_001", "参数错误", "Invalid parameters")
	// ErrSecUnsupportedPlatform SEC_002 非 Linux / 无 systemd 环境不支持。
	ErrSecUnsupportedPlatform = New("SEC_002", "当前系统不支持该操作（仅支持 Linux + systemd 环境）", "This operation is not supported on this system (Linux with systemd required)")
	// ErrSecOperationInProgress SEC_003 同一写作用域已有写操作进行中（data.scope）。
	ErrSecOperationInProgress = New("SEC_003", "同类写操作正在进行中，请稍后重试", "Another write operation in the same scope is in progress; retry later")
	// ErrSecConfirmRequired SEC_004 高风险操作需强确认（data.risks 为服务端风险列表）。
	ErrSecConfirmRequired = New("SEC_004", "该操作风险较高，请确认后再提交", "This operation is risky; confirmation required")
	// ErrSecBackupFailed SEC_005 改前备份失败（不写入正式文件、不重载）。
	ErrSecBackupFailed = New("SEC_005", "修改前备份失败，未写入配置文件", "Backup before modification failed; configuration was not written")
	// ErrSecFileIOFailed SEC_006 白名单配置文件/系统账号文件读写失败。
	ErrSecFileIOFailed = New("SEC_006", "配置文件或系统账号文件读写失败", "Failed to read or write configuration or system account file")
	// ErrSecValidationFailedRolledBack SEC_007 配置校验失败并已自动回滚。
	ErrSecValidationFailedRolledBack = New("SEC_007", "配置校验失败，已自动回滚到修改前状态", "Configuration validation failed; rolled back to the previous state")
	// ErrSecReloadFailedRolledBack SEC_008 重载/重启失败并已自动回滚。
	ErrSecReloadFailedRolledBack = New("SEC_008", "服务重载失败，已自动回滚到修改前状态", "Service reload failed; rolled back to the previous state")
	// ErrSecNotEffectiveRolledBack SEC_009 生效值复核不一致并已自动回滚。
	ErrSecNotEffectiveRolledBack = New("SEC_009", "配置未按预期生效，已自动回滚到修改前状态", "Configuration did not take effect as expected; rolled back to the previous state")
	// ErrSecRollbackFailed SEC_010 自动回滚失败，需人工介入。
	ErrSecRollbackFailed = New("SEC_010", "自动回滚失败，请人工检查配置与服务状态", "Automatic rollback failed; inspect the configuration and service manually")
	// ErrSecSSHLockoutRefused SEC_011 SSH 防锁死硬拒绝（密码与公钥同时关闭）。
	ErrSecSSHLockoutRefused = New("SEC_011", "无法同时关闭密码登录和公钥登录，请至少保留一种登录方式", "Cannot disable both password and public-key login; keep at least one method")
	// ErrSecSSHPortConflict SEC_012 SSH 新端口被占用或等于面板监听端口。
	ErrSecSSHPortConflict = New("SEC_012", "SSH 端口不可用（已被占用或与面板监听端口冲突）", "SSH port is unavailable (already in use or conflicts with the panel port)")
	// ErrSecSshdNotInstalled SEC_013 sshd 未安装或服务单元不可用。
	ErrSecSshdNotInstalled = New("SEC_013", "未检测到 sshd 服务，无法修改 SSH 配置", "sshd is not available; cannot modify SSH configuration")
	// ErrSecSSHKeyInvalid SEC_014 公钥格式无效 / 类型不支持 / 含 options / 证书。
	ErrSecSSHKeyInvalid = New("SEC_014", "SSH 公钥格式无效", "Invalid SSH public key format")
	// ErrSecSSHKeyDuplicate SEC_015 目标用户已存在同 SHA256 指纹公钥。
	ErrSecSSHKeyDuplicate = New("SEC_015", "该公钥已存在于目标用户的 authorized_keys 中", "This public key already exists in the target user's authorized_keys")
	// ErrSecSSHKeyNotFound SEC_016 指定指纹公钥不存在。
	ErrSecSSHKeyNotFound = New("SEC_016", "未找到指定指纹的 SSH 公钥", "No SSH public key found with the specified fingerprint")
	// ErrSecSSHKeyPathInvalid SEC_017 公钥路径异常（符号链接/越界/过大）。
	ErrSecSSHKeyPathInvalid = New("SEC_017", "SSH 公钥路径异常（符号链接、路径越界或文件过大）", "SSH key path is invalid (symlink, path escape or file too large)")
	// ErrSecFail2banNotInstalled SEC_018 fail2ban 未安装。
	ErrSecFail2banNotInstalled = New("SEC_018", "尚未安装 fail2ban", "fail2ban is not installed")
	// ErrSecFail2banNotRunning SEC_019 fail2ban 服务未运行。
	ErrSecFail2banNotRunning = New("SEC_019", "fail2ban 服务未运行", "fail2ban service is not running")
	// ErrSecFail2banCmdFailed SEC_020 fail2ban-client 执行或输出解析失败。
	ErrSecFail2banCmdFailed = New("SEC_020", "fail2ban 命令执行或结果解析失败", "fail2ban command execution or output parsing failed")
	// ErrSecBanNotFound SEC_021 解封 IP 不在 sshd jail 当前封禁列表。
	ErrSecBanNotFound = New("SEC_021", "该 IP 不在 sshd jail 当前封禁列表中", "The IP is not in the sshd jail ban list")
	// ErrSecFail2banServiceFailed SEC_022 fail2ban 服务启停/重启/自启操作失败。
	ErrSecFail2banServiceFailed = New("SEC_022", "fail2ban 服务操作失败", "fail2ban service operation failed")
	// ErrSecUserNotFound SEC_023 系统用户不存在。
	ErrSecUserNotFound = New("SEC_023", "系统用户不存在", "System user not found")
	// ErrSecUserProtected SEC_024 受保护账号或不在可管理范围。
	ErrSecUserProtected = New("SEC_024", "该账号受保护或不在可管理范围内", "This account is protected or outside the manageable range")
	// ErrSecUserExists SEC_025 用户名已存在（含同名组冲突）。
	ErrSecUserExists = New("SEC_025", "用户名已存在", "Username already exists")
	// ErrSecShellInvalid SEC_026 登录 shell 不在 /etc/shells。
	ErrSecShellInvalid = New("SEC_026", "登录 shell 不在系统 /etc/shells 清单中", "Login shell is not listed in /etc/shells")
	// ErrSecGroupNotFound SEC_027 用户组不存在。
	ErrSecGroupNotFound = New("SEC_027", "用户组不存在", "User group not found")
	// ErrSecGroupProtected SEC_028 系统用户组受保护。
	ErrSecGroupProtected = New("SEC_028", "系统用户组受保护，不可修改", "System group is protected and cannot be modified")
	// ErrSecGroupExists SEC_029 用户组已存在或与现有用户同名冲突。
	ErrSecGroupExists = New("SEC_029", "用户组已存在或与现有用户重名", "Group already exists or conflicts with an existing username")
	// ErrSecGroupNotEmpty SEC_030 组非空/为任何用户主组/移除主组成员。
	ErrSecGroupNotEmpty = New("SEC_030", "用户组非空或仍是某用户的主组，无法删除或移除成员", "Group is not empty or is a user's primary group; cannot delete or remove member")
	// ErrSecUserOpFailed SEC_031 系统账号/组命令执行失败。
	ErrSecUserOpFailed = New("SEC_031", "系统账号或用户组命令执行失败", "System account or group command failed")
	// ErrSecSudoFileNotManaged SEC_032 sudoers.d 文件非面板管理或目录不可用。
	ErrSecSudoFileNotManaged = New("SEC_032", "该 sudoers 文件不由面板管理，无法修改", "This sudoers file is not managed by the panel and cannot be modified")
	// ErrSecSudoFileNotFound SEC_033 sudoers.d 目标文件不存在。
	ErrSecSudoFileNotFound = New("SEC_033", "sudoers 目标文件不存在", "Target sudoers file does not exist")
	// ErrSecSudoPrincipalInvalid SEC_034 授权主体不存在或名称不合法。
	ErrSecSudoPrincipalInvalid = New("SEC_034", "sudo 授权主体不存在或名称不合法", "Sudo principal does not exist or its name is invalid")
	// ErrSecCheckItemNotFixable SEC_035 巡检修复请求项不可修复/未知/当前 fixable=false。
	ErrSecCheckItemNotFixable = New("SEC_035", "所选巡检项当前不可一键修复", "Selected check item cannot be fixed automatically")
	// ErrSecPackageChannelUnavailable SEC_036 系统包通道不可用。
	ErrSecPackageChannelUnavailable = New("SEC_036", "系统包管理器通道不可用", "System package channel is unavailable")
	// ErrSecPackageQueryFailed SEC_037 包管理器查询/解析失败。
	ErrSecPackageQueryFailed = New("SEC_037", "软件包查询失败", "Package query failed")
	// ErrSecIndexRefreshFailed SEC_038 刷新软件源索引失败。
	ErrSecIndexRefreshFailed = New("SEC_038", "刷新软件源索引失败", "Failed to refresh package index")
	// ErrSecNoSecurityUpdates SEC_039 当前没有可安装的安全更新。
	ErrSecNoSecurityUpdates = New("SEC_039", "当前没有可安装的安全更新", "No security updates are currently available")
	// ErrSecSecurityUpdateInvalid SEC_040 请求包名不合法或不在当前安全更新列表。
	ErrSecSecurityUpdateInvalid = New("SEC_040", "请求的安全更新包不合法或不在当前安全更新列表中", "Requested security update package is invalid or not in the current security update list")
	// ErrSecTaskInFlight SEC_041 已存在在途安全任务。
	ErrSecTaskInFlight = New("SEC_041", "已有安全任务正在执行，请等待其完成", "A security task is already in progress; wait for it to finish")
	// ErrSecTaskNotFound SEC_042 taskId 不存在。
	ErrSecTaskNotFound = New("SEC_042", "安全任务不存在", "Security task not found")
	// ErrSecFail2banInstallFailed SEC_043 fail2ban 安装任务执行失败（写入 task.error）。
	ErrSecFail2banInstallFailed = New("SEC_043", "fail2ban 安装失败", "fail2ban installation failed")
	// ErrSecSecurityUpdateInstallFailed SEC_044 安全更新安装任务执行失败（写入 task.error）。
	ErrSecSecurityUpdateInstallFailed = New("SEC_044", "安全更新安装失败", "Security update installation failed")
)
