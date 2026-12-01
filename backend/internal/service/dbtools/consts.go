// Package dbtools 是数据库工具集成（db-tools，D0 Q1~Q3 拍板 2026-11-19）
// 应用服务（api-db-tools.md v1.3）：ToolCatalog 编译期目录（D-13）、实时探测
// 投影（D-02）、异步部署任务（D-04：同工具互斥 I-06、终态档案同事务 I-C01、
// 重启恢复 I-09）、下载钉版本+sha256 强制（D-05）、phpMyAdmin signon 桥接
// （D-06/D-09）、mongo-express systemd+env 注入（D-07）、basic auth 服务端
// 注入与轮换（D-08）、面板域 nginx location 注入（D-03）、会话 gating 与
// 内部端点三重防护（D-11）、落地自动供给（v1.3 D-19：0 匹配自动建块
// dougong-tools.conf listen 18090/幂等复用/卸载清块）+域名联动（D-20：
// 钩子主通道+惰性兜底）+打开 URL 端口分支（D-23）+任务失败 reason 可见
// （D-22）。安全底线：工具仅绑 localhost、自动块每请求 gating、凭据 vault
// 永不回显（I-02）、卸载不删数据库数据（I-C03）、零遥测（R-09）。
package dbtools

import "time"

// 编译期常量表（api §3.4 D-13；⚠️A1/A12 非用户可配）。
const (
	// PHPMyAdminVersion 钉死版本（官方 tarball）。
	PHPMyAdminVersion = "5.2.2"
	// PHPMyAdminSha256 官方发布页取证（tasks.md A-DBT2①：curl
	// files.phpmyadmin.net/phpMyAdmin/5.2.2/…tar.gz.sha256 原文，2026-11-19）。
	PHPMyAdminSha256 = "8551c8bf3b166f232d5cf64bac877472e9d0cb8f2fe1858fab24f975e7d765b6"
	// PHPMyAdminTarballURL 官方 tarball URL（镜像前缀拼接式覆盖，D-05）。
	PHPMyAdminTarballURL = "https://files.phpmyadmin.net/phpMyAdmin/" + PHPMyAdminVersion +
		"/phpMyAdmin-" + PHPMyAdminVersion + "-all-languages.tar.gz"
	// MongoExpressVersion npm 精确版本（registry 取证存在，tasks.md A-DBT2②）。
	MongoExpressVersion = "1.0.0"
	// MongoExpressPackage npm 包名。
	MongoExpressPackage = "mongo-express"
	// MongoExpressPort 监听端口（编译期定死，⚠️A6）。
	MongoExpressPort = 8081
	// MongoExpressConfigFileName mongo-express 包根 config.js 覆盖文件名
	// （v1.5 D-07：bind host 无 env 支持，钉死 127.0.0.1 回环；npm install
	// 覆盖包目录后由 install/upgrade 重写，0644）。
	MongoExpressConfigFileName = "config.js"
	// MongoExpressBind 绑定地址（仅 localhost，⚠️A6 安全底线）。
	MongoExpressBind = "127.0.0.1"
	// MongoExpressUnitName systemd 单元全名（D-07）。
	MongoExpressUnitName = "dougong-mongo-express.service"
	// MongoExpressUnitPath 单元文件落点（秘密文件通道 0600）。
	MongoExpressUnitPath = "/etc/systemd/system/" + MongoExpressUnitName
	// NodeBinaryPath NodeSource nodejs 包二进制路径（ExecStart 用）。
	NodeBinaryPath = "/usr/bin/node"

	// ToolPathPrefixPHPMyAdmin 面板域工具路径前缀（D-03）。
	ToolPathPrefixPHPMyAdmin = "/dbtool/phpmyadmin/"
	// ToolPathPrefixMongoExpress 同上（ME_CONFIG_SITE_BASEURL）。
	ToolPathPrefixMongoExpress = "/dbtool/mongo-express/"
	// GateLocationPath 内部 gate location（internal 指令，D-11）。
	GateLocationPath = "/dbtool-gate-internal"
	// GateVerifyPath 面板后端 gate 校验端点路径（回环子请求规范路径，v1.9
	// D-27 收窄：不带入口前缀，走 panel-core INTERNAL_EXEMPT_PREFIXES 豁免）。
	GateVerifyPath = "/dbtool/gate/verify"
	// SignonVerifyPath 面板后端 signon 校验端点路径（SignonScript loopback
	// 回调规范路径，同上）。
	SignonVerifyPath = "/dbtool/signon/verify"
	// SignonReopenPath SignonURL 重认证落地路径（v1.2 W3）。
	SignonReopenPath = "/dbtool/access/reopen"
	// ToolInstanceCookie 非敏感实例标识 cookie（HttpOnly，Path=工具路径，
	// SameSite=Lax；仅 db_instance.id 非凭据，D-06）。
	ToolInstanceCookie = "dg_tool_instance"

	// SignonTokenTTL signon 令牌时效（D-09）。
	SignonTokenTTL = 60 * time.Second
	// TokenSweepInterval 令牌消费台账 TTL 清扫间隔（goroutine 入 wg）。
	TokenSweepInterval = 30 * time.Second
	// SignonKeyBytes signon 密钥随机字节数（crypto/rand）。
	SignonKeyBytes = 32
	// BasicAuthPasswordBytes basic auth 口令随机字节数（→base64url 32 字符）。
	BasicAuthPasswordBytes = 24
	// BasicAuthUsername basic auth 固定用户名（D-08）。
	BasicAuthUsername = "dougong"

	// ToolLandingPort 自动落地块监听端口（v1.3，D-19，编译期常量不可用户配
	// OUT；占用→DBT_012 reason；安装成功提示放行）。
	ToolLandingPort = 18090
	// ToolLandingTLSPort 自动落地块 HTTPS 监听端口（v1.4，D-24，编译期常量
	// 不可用户配 OUT）：Cloudflare 代理仅转发固定 HTTPS 端口集（443/2053/
	// 2083/2087/2096/8443），18090 永远到不了源站；2083 已被面板监听占用，
	// 取 2087。HTTPS 面板形态（面板证书可用）自动块追加 listen 2087 ssl，
	// 工具 URL 改走 https://域名:2087；灰云直连同端口亦可达。
	ToolLandingTLSPort = 2087
	// LandingCertFileName 面板证书落盘文件名（toolDir 下，0600，D-24：
	// panel_cert 单行 PEM 经 WriteSecretFile 物化，nginx ssl_certificate
	// 引用；nginx master 以 root 读，面板进程属主）。
	LandingCertFileName = "landing-cert.pem"
	// LandingKeyFileName 面板私钥落盘文件名（toolDir 下，0600，D-24）。
	LandingKeyFileName = "landing-key.pem"
	// ToolWebDirDefault 网页可见的工具程序目录根（v1.6 D-26）：phpMyAdmin
	// 程序树须被 nginx worker 与 PHP-FPM worker（非 root 身份）读取，不能
	// 留在 0700 的面板数据目录——install.sh 每次运行（含升级）都把数据目录
	// 强制 0700，www-data 穿不进去即 403（v0.6.9 实机复发）。与 ACME webroot
	// （/var/www/dougong-acme）同族：公开可读（目录 0755/文件 0644，程序
	// 文件无秘密）；秘密文件（internal-secret/mongo-express-auth.conf/凭据
	// 密钥/落地证书）仍留 {dataDir}/tools 0600。config.inc.php/signon.php
	// 随程序树（PHP-FPM worker 须读；内含 blowfish 密钥与内部秘密头——
	// 后者在 nginx 注入配置里本就是 0644 可读，D-11 三重防护不依赖其保密）。
	// 测试经 Options.WebDir 注入隔离。
	ToolWebDirDefault = "/var/www/dougong-tools"
	// ToolLandingConfName 自动落地块文件名（v1.3，D-19；目录=nginxx
	// PriorityDirs() 首个实存可写目录；块标记=文件名+listen 18090 判定，
	// 幂等复用）。
	ToolLandingConfName = "dougong-tools.conf"
	// ToolLandingBind 自动落地块绑定地址（v1.3，D-19 设计钉死 0.0.0.0——
	// IP 直连可达；安全边界=每请求 auth_request gating，工具本体仍仅
	// localhost。nginx `listen 18090;` 缺省即绑全部地址，模板不显式携带）。
	ToolLandingBind = "0.0.0.0"

	// TaskOutputTailLines 任务输出尾部采集行数（终态定格）。
	TaskOutputTailLines = 200
	// DeployOpTimeout 单部署命令超时（npm/解压/服务操作）。
	DeployOpTimeout = 600 * time.Second
	// DownloadTimeout tarball 下载超时。
	DownloadTimeout = 300 * time.Second
	// TaskListPageSize 任务列表默认分页。
	TaskListPageSize = 50
	// CredentialRefreshReadyTimeout mongo-express 凭据刷新后就绪等待上限
	// （v0.7 D-28：重启单元后轮询本机 127.0.0.1:8081 TCP 可连；超时不阻断、
	// 记日志——单元已 active，仅应用层尚未监听；远低于提供方单订阅方 30s
	// 等待上限 CREDENTIAL_NOTIFY_TIMEOUT）。
	CredentialRefreshReadyTimeout = 5 * time.Second

	// CredKeyFile 工具凭据密钥文件（dataDir 下，0600，沿 db-cred.key 先例）。
	CredKeyFile = "dbtool-cred.key"
	// InternalSecretName 内部秘密文件名（tools 目录下，0600，D-11）。
	InternalSecretName = "internal-secret"
	// MongoExpressAuthConfName basic auth 注入秘密文件（0600，D-08）。
	MongoExpressAuthConfName = "mongo-express-auth.conf"
	// PHPMyAdminFastCGIConfName FastCGI 参数模板文件（0644）。
	PHPMyAdminFastCGIConfName = "phpmyadmin-fastcgi.conf"
	// InternalSecretHeader 内部秘密头（nginx/SignonScript 注入，D-11）。
	InternalSecretHeader = "X-Dbtool-Internal"
)

// PHPMyAdminRequiredExts PHP 扩展必需清单（D-06/D-13，php -m 比对）。
var PHPMyAdminRequiredExts = []string{"mysqli", "mbstring", "zip", "gd", "json", "curl", "openssl"}

// 审计动作码（D-16，R-03 同事务脱敏；category 均 change；detail 不含
// 凭据/口令/令牌明文）。gating 逐请求校验不落审计（⚠️A11 防写放大）。
const (
	AuditActionInstallStarted    = "dbt_install_started"
	AuditActionUpgradeStarted    = "dbt_upgrade_started"
	AuditActionUninstallStarted  = "dbt_uninstall_started"
	AuditActionTaskFinished      = "dbt_task_finished"
	AuditActionToolAccessed      = "dbt_tool_accessed"
	AuditActionCredentialRotated = "dbt_credential_rotated"
	// AuditActionCredentialRefreshed mongo-express 登录信息刷新（v0.7 D-28⑥：
	// change，object_type=db_tool，detail={toolType:"mongo_express", instanceId,
	// trigger:"hook"|"lazy"}，不含凭据；通知触发 source=system，惰性触发
	// source=web、actor=打开者）。
	AuditActionCredentialRefreshed = "dbt_credential_refreshed"
)

// 审计对象类型（audit_log.object_type 业务扩展取值）。
const (
	ObjectTypeTool     = "db_tool"
	ObjectTypeToolTask = "tool_deploy_task"
)

// 注入标记（A-DBT8：span 注入/撤除 byte 级还原锚点）。
const (
	markerBeginPrefix = "# BEGIN dougong-dbtool "
	markerEndPrefix   = "# END dougong-dbtool "
	markerKeyGate     = "gate"
	// markerKeyLanding 自动落地块整体标记（v1.3，D-19：幂等复用判定锚点，
	// 包裹整文件；清块经 ConfigRemove 整块移除非 span 撤除）。
	markerKeyLanding = "landing"
)
