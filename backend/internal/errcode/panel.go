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
	// ErrOnlineUpdateDisabled PANEL_016 online_update=0（默认）时调用
	// /panel/update/{download,install,rollback} 被拒（v3.8，I-P11/D-P29；状态查看不受限）。
	ErrOnlineUpdateDisabled = New("PANEL_016", "面板内在线更新未开启，请先在面板设置中开启", "In-panel online update is disabled; enable it in panel settings first")
	// ErrUpdateInProgress PANEL_017 同一时刻只允许一个更新任务（v3.8，D-P33）；
	// data.state=当前任务状态。
	ErrUpdateInProgress = New("PANEL_017", "已有更新任务正在进行，请等待其结束", "An update task is already in progress; please wait for it to finish")
	// ErrUpdateStagedNotFound PANEL_018 install 前置：无暂存版本或尚未校验通过（v3.8，D-P30）。
	ErrUpdateStagedNotFound = New("PANEL_018", "没有已校验通过的暂存版本，请先下载并校验", "No verified staged version; download and verify first")
	// ErrUpdateVerifyFailed PANEL_019 安装包校验未通过（sha256/Sigstore/包结构/
	// 可执行性；回滚安全不通过为 PANEL_025），data={stage, reason}；异步任务失败态，
	// 经 GET /panel/update/status 的 error 呈现（v3.8，D-P30）。
	ErrUpdateVerifyFailed = New("PANEL_019", "安装包校验未通过", "Update package verification failed")
	// ErrUpdateDownloadFailed PANEL_020 发布源不可达、下载中断、超时或超出大小上限，
	// 或发布中没有适用于当前架构的安装包；data={stage, reason}；异步任务失败态
	// （v3.8，D-P30）。
	ErrUpdateDownloadFailed = New("PANEL_020", "更新包下载失败", "Failed to download the update package")
	// ErrUpdateEnvUnsupported PANEL_021 当前运行环境不支持在面板内安装（非 Linux /
	// 非 systemd 托管 / 安装位置不可写 / 当前二进制路径无法定位），data.items 逐项
	// 说明（v3.8，D-P32）。
	ErrUpdateEnvUnsupported = New("PANEL_021", "当前运行环境不支持在面板内安装更新", "The current runtime environment does not support installing updates from within the panel")
	// ErrUpdateConfirmMismatch PANEL_022 输入的版本号与暂存版本（回滚时为上一版版本号）
	// 不一致——强确认失败；data.expected（v3.8，D-P34）。
	ErrUpdateConfirmMismatch = New("PANEL_022", "输入的版本号与暂存版本不一致，请核对后重新输入", "The entered version does not match the staged version; check and re-enter it")
	// ErrUpdateRollbackUnavailable PANEL_023 没有可回退的版本——无上一版，或上一版已在
	// 自动回滚中用掉；data.reason（v3.8，D-P32/D-P33）。
	ErrUpdateRollbackUnavailable = New("PANEL_023", "没有可回退的版本", "No version available to roll back to")
	// ErrUpdateSwapFailed PANEL_024 面板程序替换失败，已恢复原状，面板继续以当前版本
	// 运行；data.reason（v3.8，D-P32）。
	ErrUpdateSwapFailed = New("PANEL_024", "面板程序替换失败，已恢复原状，面板继续以当前版本运行", "Replacing the panel binary failed; the original state was restored and the panel keeps running the current version")
	// ErrUpdateNotRollbackSafe PANEL_025 目标版本相对当前新增的迁移含非纯新增语句，
	// 不允许在面板内安装；data={version, migrations:[{id, kind}]}（v3.8，D-P31）。
	ErrUpdateNotRollbackSafe = New("PANEL_025", "该版本的数据库变更不能在面板内回退，请在服务器终端执行安装脚本升级", "The database changes in this version cannot be rolled back from within the panel; upgrade by running the install script in the server terminal")
)
