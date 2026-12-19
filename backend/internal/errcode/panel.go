package errcode

// panel-core 模块错误码（api-panel-core.md v2.1 §3.4，PANEL_001~012；PANEL_ 前缀
// 为本模块新增，鉴权/CSRF/参数校验复用 AUTH 码族）。symbol 即契约 code 列
// 原值，经响应包络 code 字段上线符号串。PANEL_007~011 为 v2.0 增量（ADR-028/029）；
// PANEL_012 为 v2.1 增量（ADR-030/D-P17 CLI 通道）。
var (
	// ErrCustomAddressRequired PANEL_001 listen_scope=custom 但监听地址缺失/非法（I-P02）。
	ErrCustomAddressRequired = New("PANEL_001", "监听范围为 custom 时必须提供合法监听地址", "A valid listen address is required when listen scope is custom")
	// ErrCertInvalid PANEL_002 证书 PEM 解析失败或证书/私钥不配对（I-P04，R-14）。
	ErrCertInvalid = New("PANEL_002", "证书解析失败或与私钥不配对，请检查 PEM 内容", "Failed to parse certificate or certificate/private key mismatch; check the PEM content")
	// ErrCertRequired PANEL_003 https_mode 切至 imported/acme 但尚无对应来源的可用证书行（I-P04；v2.0 扩展 acme 分支，D-P14）。
	ErrCertRequired = New("PANEL_003", "尚无对应来源的可用证书，请先上传/申请证书", "No usable certificate for the requested source; upload or request a certificate first")
	// ErrUpdateCheckDisabled PANEL_004 update_check=0（默认）时触发检查被拒（I-P05，R-09）。
	ErrUpdateCheckDisabled = New("PANEL_004", "更新检查未开启", "Update check is disabled")
	// ErrUpdateCheckFailed PANEL_005 版本源不可达/超时/清单格式不符；不自动重试（D-P09）。
	ErrUpdateCheckFailed = New("PANEL_005", "版本源不可达或清单格式不符", "Version source unreachable or manifest format invalid")
	// ErrLangNotSupported PANEL_006 语言取值不受支持（MVP 仅 zh-CN，I-P08）。
	ErrLangNotSupported = New("PANEL_006", "界面语言取值不受支持", "Unsupported interface language value")
	// ErrBindDomainRequired PANEL_007 cert/request·retry-renewal 前置 bind_domain 未绑定（D-P12/D-P13，ADR-028）。
	ErrBindDomainRequired = New("PANEL_007", "尚未绑定域名，请先在面板设置中绑定域名", "No domain bound yet; bind a domain in panel settings first")
	// ErrPanelNginxUnavailable PANEL_008 nginx 未检出或 80 挑战通道不可用（D-P15；
	// 变体名避开 site-mgmt SITE_012 同名哨兵）。
	ErrPanelNginxUnavailable = New("PANEL_008", "nginx 未检出或 80 端口未监听", "nginx not found or port 80 not listening")
	// ErrPanelAcmeFailed PANEL_009 ACME 签发/续期失败（挑战不通/CA 拒绝/超时，D-P13；
	// 变体名避开 site-mgmt CERT_004 同名哨兵）。
	ErrPanelAcmeFailed = New("PANEL_009", "ACME 签发或续期失败", "ACME issuance or renewal failed")
	// ErrAcmeStateInvalid PANEL_010 证书非 acme 来源或当前状态不允许该操作（D-P13）。
	ErrAcmeStateInvalid = New("PANEL_010", "证书当前状态不允许该操作", "Certificate current state does not allow this operation")
	// ErrAcmeCertExists PANEL_011 已有 valid/expiring_soon 的 acme 证书再次申请（防 CA 配额浪费）。
	ErrAcmeCertExists = New("PANEL_011", "已有有效的 ACME 证书，请使用续期功能", "A valid ACME certificate already exists; use renewal instead")
	// ErrInitPasswordMissing PANEL_012 CLI reset-password 未设置 DOUGONG_INIT_PASSWORD
	// 环境变量（v2.1，ADR-030/D-P17：新密码仅经环境变量注入、不经 argv，同 init
	// 口径；CLI 退出码 2）。
	ErrInitPasswordMissing = New("PANEL_012", "未设置 DOUGONG_INIT_PASSWORD 环境变量（新密码仅经环境变量注入，不经命令行参数）", "DOUGONG_INIT_PASSWORD environment variable is not set (new passwords are injected only via environment variables, not command-line arguments)")
	// ErrSessionEnvLocked PANEL_013 update-session 在会话时长被服务启动环境变量
	// 接管时拒绝写入（v3.0，D-P23）；data.lockedBy 列出被接管的项。
	ErrSessionEnvLocked = New("PANEL_013", "会话时长已由服务启动环境变量指定，请在服务环境中修改后重启", "Session timeouts are set by service startup environment variables; modify them in the service environment and restart")
	// ErrConfigFileWriteFailed PANEL_014 update-session 写配置文件失败（v3.0，
	// D-P23）；data.reason；配置文件保持原值。
	ErrConfigFileWriteFailed = New("PANEL_014", "会话时长保存失败，配置文件保持原值", "Failed to save session timeouts; configuration file remains unchanged")
	// ErrCertNotInstallable PANEL_015 证书无法安装到面板（v3.4，D-P26/F3）：
	// cert/deploy 前置校验——证书当前不可用（状态非 valid/expiring_soon、材料
	// 不可读、配对校验失败）或其覆盖域名不含当前绑定域名；data={certDomains,
	// bindDomain}（bindDomain 可为 null——未绑定域名时服务端视为相符，不产生
	// 域名不符拒绝态）。
	ErrCertNotInstallable = New("PANEL_015", "所选证书无法安装到面板：证书尚未签发成功或已失效，或其覆盖的域名不包含面板当前绑定的域名", "The selected certificate cannot be installed on the panel: it has not been issued successfully or has expired, or its domains do not include the panel's currently bound domain")
)
