package errcode

// site-mgmt（网站管理）模块错误码（api-site-mgmt.md §3.4，SITE_001~020 +
// CERT_001~010 共 30 个；v0.7 +SITE_015~020；鉴权/CSRF/越界/参数绑定复用
// AUTH 码族）。symbol 即契约 code 列原值，经响应包络 code 字段上线符号串。
var (
	// ErrSiteInvalidID SITE_001 siteId 形态非法（非「文件路径#序号」结构，R-14/D-02）。
	ErrSiteInvalidID = New("SITE_001", "siteId 形态非法（须为 文件路径#序号）", "Invalid siteId format (must be file path#index)")
	// ErrSiteNotFound SITE_002 站点不存在（扫描实况校验：文件已删/server 块已移除/序号越界，D-01）。
	ErrSiteNotFound = New("SITE_002", "站点不存在", "Site not found")
	// ErrNginxTestFailed SITE_003 `nginx -t` 校验失败且写回已自动回滚（R-06）；data.errors[]+data.diff。
	ErrNginxTestFailed = New("SITE_003", "nginx -t 校验失败，写回已自动回滚", "nginx -t validation failed; changes were rolled back automatically")
	// ErrReloadFailed SITE_004 reload 失败：配置保留（D-05，nginx -t 已通过）；data.output。
	ErrReloadFailed = New("SITE_004", "reload 失败（配置已保留，请检查环境后手动重试）", "reload failed (configuration preserved; check the environment and retry manually)")
	// ErrSiteExists SITE_005 同主域名+监听端口的 server 块已存在（D-15）；data.existingSiteId。
	ErrSiteExists = New("SITE_005", "同主域名与监听端口的站点已存在", "A site with the same primary domain and listen port already exists")
	// ErrSiteInvalidListen SITE_006 监听端口非法（非 1~65535/与地址组合形态非法，R-14）。
	ErrSiteInvalidListen = New("SITE_006", "监听声明非法（端口须为 1~65535）", "Invalid listen declaration (port must be 1~65535)")
	// ErrSiteInvalidDomain SITE_007 server_name 形态非法（空/含空格/通配符越界，R-14）。
	ErrSiteInvalidDomain = New("SITE_007", "域名形态非法", "Invalid domain format")
	// ErrSiteInvalidUpstream SITE_008 反代上游地址非法（非 http(s)://host[:port] 形态，R-14）。
	ErrSiteInvalidUpstream = New("SITE_008", "反向代理上游地址非法（须为 http(s)://host[:port]）", "Invalid reverse proxy upstream address (must be http(s)://host[:port])")
	// ErrPoolNotFound SITE_009 指定 php-fpm pool 不存在（实况校验，D-14）。
	ErrPoolNotFound = New("SITE_009", "指定的 php-fpm pool 不存在", "Specified php-fpm pool does not exist")
	// ErrSourceStale SITE_010 源码编辑基线过期（D-06）；data.currentMtime，重新加载后编辑。
	ErrSourceStale = New("SITE_010", "文件已被外部修改，请重新加载后再编辑", "File was modified externally; reload before editing again")
	// ErrLogNotFound SITE_011 日志文件不存在/不可读（⚠️A15 回退链穷尽，D-07）。
	ErrLogNotFound = New("SITE_011", "日志文件不存在或不可读", "Log file does not exist or is unreadable")
	// ErrNginxUnavailable SITE_012 nginx 未检出或 `nginx -t` 通道不可用（D-15 空态）；data.reason。
	ErrNginxUnavailable = New("SITE_012", "nginx 未检出或无法执行 nginx -t", "nginx not found or unable to run nginx -t")
	// ErrSiteBackupFailed SITE_013 写前快照失败：本次写入整体不执行（FR-01，配置未动）；data.reason。
	ErrSiteBackupFailed = New("SITE_013", "写前备份失败，本次写入未执行", "Pre-write backup failed; this write was not performed")
	// ErrSiteInvalidSource SITE_014 源码内容非法：超 1MiB 上限或非 UTF-8（R-14）。
	ErrSiteInvalidSource = New("SITE_014", "源码内容非法（超 1MiB 或非 UTF-8）", "Invalid source content (exceeds 1MiB or not UTF-8)")
	// ErrSiteNotHTTPS SITE_015 站点未启用 HTTPS，不能开启安全响应头（v0.7 D-27）；
	// data.reason=no_https。
	ErrSiteNotHTTPS = New("SITE_015", "该站点未启用 HTTPS，无法开启安全响应头", "This site does not have HTTPS enabled; cannot enable security response headers")
	// ErrSiteOriginMismatch SITE_016 站点来源与动作不符（v0.7 D-24：存量导入
	// 站点调用 delete / 面板创建站点调用 unmanage）；data.origin/expected/action。
	ErrSiteOriginMismatch = New("SITE_016", "面板创建的站点请使用删除，手动导入的站点请使用移出管理", "Use delete for panel-created sites, or remove from management for manually imported sites")
	// ErrSiteFileShared SITE_017 站点配置文件内还含其他站点的 server 块，不能
	// 整文件删除（v0.7 D-25）；data.otherSites[]。
	ErrSiteFileShared = New("SITE_017", "该配置文件内还包含其他站点，不能整文件删除；请先在源码编辑中拆分", "This configuration file also contains other sites and cannot be deleted as a whole; split it in source view first")
	// ErrSiteRootNotTrashable SITE_018 网站根目录不满足移入回收站的条件（v0.7
	// D-25，2026-11-30 用户裁决修订语义）；data.reason/cause/message。
	ErrSiteRootNotTrashable = New("SITE_018", "网站根目录不满足移入回收站的条件，已保留在原位置", "Site root directory does not meet trash conditions and was kept in place")
	// ErrSiteCertDeployed SITE_019 站点仍部署着面板证书，移出管理前须先解除
	// 部署（v0.7 D-26）；data.certs[]。
	ErrSiteCertDeployed = New("SITE_019", "该站点仍部署着面板证书，请先解除部署再移出管理", "The panel certificate is still deployed on this site; undeploy it before removing from management")
	// ErrNginxNoWritableLoadedDir SITE_020 nginx 主配置已确认未加载任何可写的
	// 面板站点目录，无法新建站点或面板自有配置块（v0.7 D-22）；data.mainConf/dirs[]。
	ErrNginxNoWritableLoadedDir = New("SITE_020", "nginx 没有加载任何可用于写入站点配置的目录，请在 nginx 主配置的 http 段加入对应目录的 include 后刷新", "nginx has not loaded any directory writable for site configurations; add an include for the directory under http in nginx main config and refresh")
	// ErrPhpPoolNotManaged SITE_021 该 pool 不是面板创建的 pool，不能编辑 / 删除（v3.5 D-28）；
	// data={phpVersion, pool}。
	ErrPhpPoolNotManaged = New("SITE_021", "该 pool 不是面板创建的，请在服务器上的配置文件中手动处理", "This pool was not created by the panel; manage it manually in the server configuration files")
	// ErrPhpPoolInUse SITE_022 该 pool 仍被站点使用，不能删除（v3.5 D-28）；
	// data.sites[] + data.references[]。
	ErrPhpPoolInUse = New("SITE_022", "该 pool 仍被以下站点使用，请先在站点详情切换 PHP 版本 / pool", "This pool is still used by sites; switch their PHP version / pool in the site details first")
	// ErrPhpPoolConfigInvalid SITE_023 pool 配置未能保存（v3.5 D-28）：检测失败已恢复写前内容，
	// 或未写入即拒绝（data.reason=pool_dir_missing/test_binary_missing/backup_failed）。
	ErrPhpPoolConfigInvalid = New("SITE_023", "pool 配置未能保存", "Pool configuration could not be saved")
	// ErrPhpPoolReloadFailed SITE_024 pool 配置已写入且检测通过，但重启该版本 PHP-FPM 服务失败（v3.5 D-28）；
	// 配置保留；data={unit, reason}。
	ErrPhpPoolReloadFailed = New("SITE_024", "配置已保存，但 PHP-FPM 服务未能重启", "Configuration was saved, but the PHP-FPM service could not be restarted")
	// ErrPhpVersionUnavailable SITE_025 目标 PHP 版本未安装或不可用（v3.5 D-29）；
	// data={phpVersion, hint, reason?}（reason=version_source_unavailable）。
	ErrPhpVersionUnavailable = New("SITE_025", "该 PHP 版本未安装，请先到环境管理安装该版本", "This PHP version is not installed; install it in Environment Management first")
	// ErrSiteNotPHP SITE_026 该站点不是 PHP-FPM 站点，无法切换 PHP 版本（v3.5 D-29）；data={siteId}。
	ErrSiteNotPHP = New("SITE_026", "该站点没有使用 PHP-FPM，无需切换 PHP 版本", "This site does not use PHP-FPM; there is no PHP version to switch")
	// ErrTLSRequiresHTTPS SITE_027 该站点未启用 HTTPS，无法配置 TLS 或开启 OCSP 装订
	// （v3.6 D-34）；data={reason:"no_https"}。
	ErrTLSRequiresHTTPS = New("SITE_027", "该站点未启用 HTTPS，无法配置 TLS 或开启 OCSP 装订", "This site does not have HTTPS enabled; cannot configure TLS or enable OCSP stapling")
	// ErrOCSPPrerequisite SITE_028 开启 OCSP 装订的前置条件不满足（v3.6 D-34）；
	// data={reason: no_certificate|cert_unreadable|chain_incomplete|no_resolver, hint}。
	ErrOCSPPrerequisite = New("SITE_028", "开启 OCSP 装订的前置条件不满足", "Prerequisites for enabling OCSP stapling are not met")
	// ErrWebServerCapability SITE_029 当前 Web 服务器后端不支持该操作（v3.6 D-35）；
	// data={backend, capability, message}。
	ErrWebServerCapability = New("SITE_029", "当前 Web 服务器不支持该功能", "The current web server does not support this feature")
	// ErrWebServerUnavailable SITE_030 所选 Web 服务器后端不可用（v3.6 D-35）；
	// data={backend, reason}。
	ErrWebServerUnavailable = New("SITE_030", "所选 Web 服务器不可用", "The selected web server is unavailable")
	// ErrConfigMigrationRejected SITE_031 未加载配置块迁移的前置条件不满足（v3.6 D-36）；
	// data={reason, ...}。
	ErrConfigMigrationRejected = New("SITE_031", "未加载配置块迁移的前置条件不满足", "Prerequisites for migrating an unloaded configuration block are not met")
	// ErrConfigMigrationFailed SITE_032 未加载配置块迁移执行失败（v3.6 D-36）；
	// data={reason, fromFile?, toFile?, message}。
	ErrConfigMigrationFailed = New("SITE_032", "未加载配置块迁移执行失败", "Failed to migrate the unloaded configuration block")
	// ErrCertNotFound CERT_001 证书不存在（certificate 表实况）。
	ErrCertNotFound = New("CERT_001", "证书不存在", "Certificate not found")
	// ErrCertInvalidState CERT_002 证书状态不允许该操作；data.currentStatus。
	ErrCertInvalidState = New("CERT_002", "证书当前状态不允许该操作", "Certificate current state does not allow this operation")
	// ErrCertDuplicate CERT_003 同域名集合已有 acme 源 active 或任意来源 pending
	// 证书（D-10 v2.1 接管语义：imported 源放行=ACME 接管入口）；data.existingCertId。
	ErrCertDuplicate = New("CERT_003", "同域名集合已有生效中的 ACME 证书或进行中申请", "An active ACME certificate or pending request already exists for the same domain set")
	// ErrAcmeFailed CERT_004 ACME 签发/续期失败（挑战不通/CA 拒绝/超时）；data.reason。
	ErrAcmeFailed = New("CERT_004", "ACME 签发/续期失败", "ACME issuance/renewal failed")
	// ErrCertReferenced CERT_005 证书仍被站点引用，先解除部署（D-11）；data.sites[]。
	ErrCertReferenced = New("CERT_005", "证书仍被站点引用，请先解除部署", "Certificate is still referenced by sites; undeploy it first")
	// ErrUndeployNotDeployed CERT_006 该站点当前未部署此证书（I-05 引用一致性校验）。
	ErrUndeployNotDeployed = New("CERT_006", "该站点未部署此证书", "This site has not deployed this certificate")
	// ErrInvalidChallenge CERT_007 challenge 不在 acme_challenge 取值内（R-14；v2.0 扩 dns_01）。
	ErrInvalidChallenge = New("CERT_007", "challenge 取值非法（http_01|tls_alpn|dns_01）", "Invalid challenge value (http_01|tls_alpn|dns_01)")
	// ErrCertInvalidPEM CERT_008 certPem 非法：x509 PEM 解析失败/超 1MiB（R-14，v1.2，cert/replace）。
	ErrCertInvalidPEM = New("CERT_008", "证书 PEM 非法（解析失败或超 1MiB）", "Invalid certificate PEM (parse failed or exceeds 1MiB)")
	// ErrDnsCredentialNotFound CERT_009 DNS 凭证不存在或已删除（v2.0 ⚠️A20；request dns_01 前置与凭证接口实况）。
	ErrDnsCredentialNotFound = New("CERT_009", "DNS 凭证不存在", "DNS credential not found")
	// ErrCertInvalidDomainInput CERT_010 域名输入非法（v2.0）：siteId/domains 二选一违反；domains 形态非法（泛域名仅 *.domain 前缀形态）。
	ErrCertInvalidDomainInput = New("CERT_010", "域名输入非法（siteId 与 domains 二选一；泛域名须为 *.domain 形态）", "Invalid domain input (choose either siteId or domains; wildcard domains must be in *.domain form)")
	// ErrCertExportUnavailable CERT_011 证书导出材料不可用（v3.6 D-32）；data={reason, hint}。
	ErrCertExportUnavailable = New("CERT_011", "证书或私钥文件不可用，无法导出", "Certificate or private key files are unavailable for export")
)
