// Package sitemgmt 是网站管理（site-mgmt，核心卖点）应用服务（api-site-mgmt.md）：
// SiteScanner 实时扫描投影（D-01）、SiteProjector 组装、SiteEditService/
// SiteCreateService/SiteToggleService 结构化写回（D-16）、SourceEditService
// 乐观锁源码编辑（D-06）、LogTailService 日志尾部（D-07）、WritePipeline 安全
// 写入管线（R-06 四步 + R-16 隔离，D-04）、CertStatusCalculator 读时推算
// （D-08）、CertReferencedResolver 引用推导（D-11）、证书六接口编排与
// RenewalScheduler 每日续期调度（4.1.3）。
//
// site 为配置文件实时投影零持久化（I-07）；certificate 为唯一持久化聚合根
// （store/sitemgmt）。文件系统侧动作审计走 AuditService.Record（D-12 常规），
// certificate 表写与审计同事务（D-12 例外）。
package sitemgmt

import (
	"path/filepath"
	"regexp"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/acme"
	"github.com/dougong/dougong/backend/internal/adapter/nginxx"
	"github.com/dougong/dougong/backend/internal/adapter/phpfpm"
)

// 业务常量（api-site-mgmt.md §3.4 操作参数与阈值，编译期常量非配置键）。
const (
	// CertExpiringDays expiring_soon 推算阈值（ADR-024 拍板固定不可配，D-08）。
	CertExpiringDays = 30
	// LogTailDefault / LogTailMax 日志尾部默认行数/上限（D-07）。
	LogTailDefault = 100
	LogTailMax     = 1000
	// ACMETimeout 签发/续期同步等待上限，超时转 renew_failed（D-09）。
	ACMETimeout = 120 * time.Second
	// ConfBackupKeep 每来源文件 conf.backup 快照保留份数（D-04）。
	ConfBackupKeep = 20
	// SourceSizeLimit 源码编辑大小上限（SITE_014；file-manager D-05 同值先例）。
	SourceSizeLimit = 1 << 20
	// NewSiteFilePrefix 新建站点配置文件名前缀（D-03）。
	NewSiteFilePrefix = "dougong-"
	// BackupDirName 快照根目录名（R-06：conf.backup/时间戳/，挂面板数据目录下）。
	BackupDirName = "conf.backup"
	// CertBackupKeep 每证书替换前原文件保留份数（v1.2，D-18：cert-backup/{certId}/）。
	CertBackupKeep = 5
	// CertPemSizeLimit cert/replace 证书 PEM 大小上限（v1.2，CERT_008；沿
	// SourceSizeLimit 同值先例）。
	CertPemSizeLimit = 1 << 20
	// IncludeMaxDepth/IncludeMaxFiles/IncludeFileSizeLimit include 链展开的
	// 深度、文件数与单文件大小上限（v0.7 D-22；超限按 partial 结论处理）。
	IncludeMaxDepth      = nginxx.IncludeMaxDepth
	IncludeMaxFiles      = nginxx.IncludeMaxFiles
	IncludeFileSizeLimit = nginxx.IncludeFileSizeLimit
	// WriteDirProbeName 「目录可放入新站点配置」判定的假想文件名（v0.7 D-22，
	// 模式基名匹配不落盘）。
	WriteDirProbeName = nginxx.WriteDirProbeName
)

// ScanDirNames 惯例目录优先级（D-03 SCAN_DIR_PRIORITY：sites-enabled >
// conf.d > vhost.d；多目录消重与新建落点同序）。
var ScanDirNames = []string{"sites-enabled", "conf.d", "vhost.d"}

// NonSiteConfNames 面板自有配置块（非站点配置文件）名单（v0.7 D-23）：扫描
// 投影层整体排除——不提取站点、不进列表/详情、不参与存量证书识别与引用推导；
// 与 db-tools ToolLandingConfName 的一致性由测试锁定（api-db-tools.md）。
var NonSiteConfNames = []string{"dougong-tools.conf"}

// SiteMarkerPrefix 面板创建站点的配置文件首行标记前缀（v0.7 D-24）；模板
// 形态 `# dougong: site type=<site_type>` + 空行（I-17：标记行后必留空行，
// 且 nginxx 注释分组遇标记行断组）。
const SiteMarkerPrefix = nginxx.MarkerCommentPrefix + " site"

// nginx 默认日志路径回退（⚠️A15：server 块无 access_log/error_log 指令时）。
const (
	NginxDefaultAccessLog = "/var/log/nginx/access.log"
	NginxDefaultErrorLog  = "/var/log/nginx/error.log"
)

// site_type / site_enabled / cert_source / cert_status / acme_challenge /
// site_log_type / site_origin / include_coverage_status 枚举取值（引用池定稿，
// api §3.4；列值同 store/sitemgmt 常量）。
const (
	SiteTypeStatic      = "static"
	SiteTypePHPFPM      = "php_fpm"
	SiteTypeReverseProx = "reverse_proxy"

	SiteEnabled  = "enabled"
	SiteDisabled = "disabled"

	LogTypeAccess = "access"
	LogTypeError  = "error"

	// SiteOriginPanel / SiteOriginExisting 站点来源（v0.7 D-24 site_origin）。
	SiteOriginPanel    = "panel"
	SiteOriginExisting = "existing"

	// 覆盖结论状态（v0.7 D-22 include_coverage_status；取值同 nginxx 常量）。
	CoverageStatusOK      = nginxx.CoverageOK
	CoverageStatusPartial = nginxx.CoveragePartial
	CoverageStatusUnknown = nginxx.CoverageUnknown
)

// 审计动作码（api §3.4 业务常量：action 列存此码；category=change）。
const (
	AuditActionSiteCreated        = "site_created"
	AuditActionSiteUpdated        = "site_updated"
	AuditActionProxyUpdated       = "proxy_updated"
	AuditActionSiteSourceSaved    = "site_source_saved"
	AuditActionSiteEnabled        = "site_enabled"
	AuditActionSiteDisabled       = "site_disabled"
	AuditActionNginxReloaded      = "nginx_reloaded"
	AuditActionSiteDeleted        = "site_deleted"                  // v0.7（D-25）
	AuditActionSiteUnmanaged      = "site_unmanaged"                // v0.7（D-26）
	AuditActionSiteManaged        = "site_managed"                  // v0.7（D-26）
	AuditActionSecurityHeaders    = "site_security_headers_updated" // v0.7（D-27）
	AuditActionCertRequested      = "cert_requested"
	AuditActionCertDeployed       = "cert_deployed"
	AuditActionCertUndeployed     = "cert_undeployed"
	AuditActionCertRenewalRetried = "cert_renewal_retried"
	AuditActionCertDeleted        = "cert_deleted"
	AuditActionCertRenewed        = "cert_renewed"
	AuditActionCertManualRenewed  = "cert_manual_renewed"    // v1.2（D-18）
	AuditActionCertReplaced       = "cert_replaced"          // v1.2（D-18）
	AuditActionDnsCredCreated     = "dns_credential_created" // v2.0（D-20）
	AuditActionDnsCredDeleted     = "dns_credential_deleted" // v2.0（D-20）
	// v3.5（D-31）PHP-FPM pool 管理与站点 PHP 版本切换。
	AuditActionPHPPoolCreated  = "php_pool_created"
	AuditActionPHPPoolUpdated  = "php_pool_updated"
	AuditActionPHPPoolDeleted  = "php_pool_deleted"
	AuditActionSitePHPSwitched = "site_php_switched"
	// v3.6（D-37）新增 4 码（登记 api-account-auth.md §3.4 字典 v2.11）。
	AuditActionCertExported       = "cert_exported" // category=security
	AuditActionSiteTLSUpdated     = "site_tls_updated"
	AuditActionSiteOCSPUpdated    = "site_ocsp_updated"
	AuditActionSiteConfigMigrated = "site_config_migrated"
)

// 审计对象类型（object_type 取值，api §3.4）。
const (
	ObjectTypeSite          = "site"
	ObjectTypeCertificate   = "certificate"
	ObjectTypeDnsCredential = "dns_credential" // v2.0（D-20）
	ObjectTypePHPPool       = "php_fpm_pool"   // v3.5（D-31）
)

// ---- v3.5 PHP-FPM pool 管理常量（api §3.4 业务常量表）----

const (
	// PoolListenTemplate 面板创建 pool 的 socket 路径模板。
	PoolListenTemplate = "/run/php/php{X.Y}-fpm-{pool}.sock"
	// PoolMarkerPrefix 面板创建 pool 文件首行标记前缀。
	PoolMarkerPrefix = phpfpm.PoolMarkerPrefix
	// PoolListenMode listen.mode 固定值（D-28 ③⑤）。
	PoolListenMode = "0660"
	// PoolBackupDirName pool 写前快照目录名（{面板数据目录}/pool.backup/）。
	PoolBackupDirName = "pool.backup"
	// PoolBackupKeep 每 pool 文件快照保留份数。
	PoolBackupKeep = 20
	// PHPFPMTestBinTemplate 配置检测二进制路径模板（/usr/sbin/php-fpm{X.Y}）。
	PHPFPMTestBinTemplate = "/usr/sbin/php-fpm{X.Y}"
	// PHPFPMUnitTemplate 版本化服务单元模板。
	PHPFPMUnitTemplate = "php{X.Y}-fpm.service"
	// PoolContentMaxBytes php-pools/detail 读取配置文件内容上限（64 KiB）。
	PoolContentMaxBytes = 65536
	// WarnServiceNotRunning pool 变更 / 版本切换时目标版本服务未运行的警告 kind。
	WarnServiceNotRunning = "service_not_running"
)

// PoolNamePattern / POOL_RESERVED_NAMES / POOL_PM_MODES / POOL_PM_COUNT_RANGE /
// POOL_SIZE_VALUE_PATTERN / FASTCGI_SOCKET_PATTERN（编译期常量）。
var (
	PoolNamePattern         = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,31}$`)
	PoolReservedNames       = map[string]bool{"www": true}
	PoolPMModes             = map[string]bool{"static": true, "dynamic": true, "ondemand": true}
	PoolSizeValuePattern    = regexp.MustCompile(`^[0-9]+[KMG]?$`)
	FastCGISocketPattern    = regexp.MustCompile(`^/run/php/php([0-9]+\.[0-9]+)-fpm(-([a-z0-9][a-z0-9_-]{0,31}))?\.sock$`)
	poolPMCountMin          = 1
	poolPMCountMax          = 10000
	poolMaxRequestsMax      = 1000000
	poolMaxExecutionTimeMax = 86400
	phpVersionFmtPattern    = regexp.MustCompile(`^[0-9]+\.[0-9]+$`)
	poolIdleTimeoutPattern  = regexp.MustCompile(`^([0-9]+)(s|m|h)?$`)
)

// PoolManagedKeys 表单管理键集（D-28 ③；编辑只替换这些键，文件内其余行
// 原样保留）。
var PoolManagedKeys = []string{
	"user", "group", "pm",
	"pm.max_children", "pm.start_servers", "pm.min_spare_servers",
	"pm.max_spare_servers", "pm.max_requests", "pm.process_idle_timeout",
	"listen", "listen.owner", "listen.group", "listen.mode",
	"php_admin_value[upload_max_filesize]", "php_admin_value[post_max_size]",
	"php_admin_value[memory_limit]", "php_admin_value[max_execution_time]",
}

// poolTemplateKeyOrder 新建 pool 文件模板键序（api-site-mgmt.md v3.5 B 节：
// marker → [name] → user/group → listen 组 → pm 组 → 限额组；缺键补入同序）。
var poolTemplateKeyOrder = []string{
	"user", "group",
	"listen", "listen.owner", "listen.group", "listen.mode",
	"pm", "pm.max_children", "pm.start_servers", "pm.min_spare_servers",
	"pm.max_spare_servers", "pm.max_requests", "pm.process_idle_timeout",
	"php_admin_value[upload_max_filesize]", "php_admin_value[post_max_size]",
	"php_admin_value[memory_limit]", "php_admin_value[max_execution_time]",
}

// defaultHostHeader 反代 Host 头默认值（模板内置默认，api 1.3 D-03）。
const defaultHostHeader = "$host"

// SecurityHeader 是一条安全响应头预设（v0.7 D-27 SECURITY_HEADERS：四项固定
// 预设，顺序固定，均带 always；编译期常量不开放自定义——OUT-13）。
type SecurityHeader struct {
	Name  string // add_header 首参（响应头名）
	Value string // 响应头取值（渲染时加引号）
}

// securityHeaderPresets 预设组（HSTS 不带 includeSubDomains/preload——影响
// 子域且预加载近乎不可逆，固定预设不冒进，D-27）。
var securityHeaderPresets = []SecurityHeader{
	{Name: "Strict-Transport-Security", Value: "max-age=31536000"},
	{Name: "X-Content-Type-Options", Value: "nosniff"},
	{Name: "X-Frame-Options", Value: "SAMEORIGIN"},
	{Name: "Referrer-Policy", Value: "strict-origin-when-cross-origin"},
}

// hstsHeaderName HSTS 响应头名（enabled 读时推导的锚点头，D-27）。
const hstsHeaderName = "Strict-Transport-Security"

// securityHeadersAlways 预设固定携带的 always 参数（错误响应同样携带）。
const securityHeadersAlways = "always"

// ---- v3.6（B3）安全响应头逐项自定义 / TLS / OCSP / Web 服务器 / 导出 / 迁移常量 ----

const (
	// SecurityHeaderValueMax 安全响应头取值最大长度（D-33）。
	SecurityHeaderValueMax = 256
	// TLSProtocolTLS12 / TLSProtocolTLS13 tls_protocol 枚举取值（D-34）。
	TLSProtocolTLS12 = "tls12"
	TLSProtocolTLS13 = "tls13"
	// TLSCipherDefault / Modern / Intermediate / Custom tls_cipher_preset 枚举（D-34）。
	TLSCipherDefault      = "default"
	TLSCipherModern       = "modern"
	TLSCipherIntermediate = "intermediate"
	TLSCipherCustom       = "custom"
	// OCSPResolverValid 补写 resolver 指令的 valid 参数（D-34）。
	OCSPResolverValid = "300s"
	// OCSPResolvConf 默认 DNS 解析配置路径（D-34；测试可经 Options 注入）。
	OCSPResolvConf = "/etc/resolv.conf"
	// OCSPMinCertChain 开启 OCSP 装订要求的最少证书链张数（D-34）。
	OCSPMinCertChain = 2
	// CERTMaterialSizeLimit 证书导出材料单文件读取上限 1MiB（D-32）。
	CERTMaterialSizeLimit = 1 << 20
	// WebServerNginx / Apache / Caddy web_server 枚举取值（D-35）。
	WebServerNginx  = "nginx"
	WebServerApache = "apache"
	WebServerCaddy  = "caddy"
)

// SecurityHeaderNames 四项安全响应头规范顺序（D-33）。
var SecurityHeaderNames = []string{
	"Strict-Transport-Security",
	"X-Content-Type-Options",
	"X-Frame-Options",
	"Referrer-Policy",
}

// securityHeaderValues 其余三项头的值白名单（D-33）。
var securityHeaderValues = map[string]map[string]bool{
	"X-Content-Type-Options": {"nosniff": true},
	"X-Frame-Options":        {"DENY": true, "SAMEORIGIN": true},
	"Referrer-Policy": {
		"no-referrer": true, "no-referrer-when-downgrade": true, "origin": true,
		"origin-when-cross-origin": true, "same-origin": true, "strict-origin": true,
		"strict-origin-when-cross-origin": true, "unsafe-url": true,
	},
}

// hstsValuePattern HSTS 取值白名单（D-33）。
var hstsValuePattern = regexp.MustCompile(`^max-age=[0-9]+(\s*;\s*includeSubDomains)?(\s*;\s*preload)?$`)

// TLSProtocolTokens tls_protocol 值 → nginx ssl_protocols 记号映射（固定序）。
var TLSProtocolTokens = map[string]string{
	TLSProtocolTLS12: "TLSv1.2",
	TLSProtocolTLS13: "TLSv1.3",
}

// TLSCipherPresets 内置套件字符串（D-34）。
var TLSCipherPresets = map[string]string{
	TLSCipherModern:       "ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-ECDSA-CHACHA20-POLY1305:ECDHE-RSA-CHACHA20-POLY1305",
	TLSCipherIntermediate: "ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-ECDSA-CHACHA20-POLY1305:ECDHE-RSA-CHACHA20-POLY1305:DHE-RSA-AES128-GCM-SHA256:DHE-RSA-AES256-GCM-SHA384",
}

// TLSCipherStringPattern 自定义套件字符串白名单（D-34）。
var TLSCipherStringPattern = regexp.MustCompile(`^[A-Za-z0-9:_\-!+.,= ]{1,512}$`)

// WebServerTypes 后端取值域与探测输出固定顺序（D-35）。
var WebServerTypes = []string{WebServerNginx, WebServerApache, WebServerCaddy}

// webServerCapabilityKeys 能力矩阵键集（D-35）。
var webServerCapabilityKeys = []string{
	"create", "static", "reverse_proxy", "php_fpm", "enable_disable",
	"proxy_update", "cert_deploy", "delete", "source_edit", "basic_edit",
	"log_tail", "security_headers", "tls", "ocsp", "migrate", "reload",
}

// externalWSFullCapabilities Apache/Caddy 能力矩阵（D-35：仅首批范围 true）。
var externalWSFullCapabilities = map[string]bool{
	"create": true, "static": true, "reverse_proxy": true, "php_fpm": false,
	"enable_disable": true, "proxy_update": true, "cert_deploy": true,
	"delete": true, "source_edit": false, "basic_edit": false, "log_tail": false,
	"security_headers": false, "tls": false, "ocsp": false, "migrate": false,
	"reload": true,
}

// WebServerCapabilities 返回指定后端的能力矩阵（固定键集全量填充）。
func WebServerCapabilities(ws string) map[string]bool {
	out := make(map[string]bool, len(webServerCapabilityKeys))
	for _, k := range webServerCapabilityKeys {
		if ws == WebServerNginx {
			out[k] = true
		} else {
			out[k] = externalWSFullCapabilities[k]
		}
	}
	return out
}

// 外部后端文件布局常量（D-35；发行版差异为实现期核对项）。
const (
	ApacheSiteFilePrefix  = NewSiteFilePrefix // dougong-
	ApacheSiteFileSuffix  = ".conf"
	CaddySiteFileSuffix   = ".caddy"
	apacheDebianFragDir   = "sites-enabled"
	apacheRHELFragDir     = "conf.d"
	caddyFragmentDir      = "conf.d"
	externalSiteMarkerFmt = SiteMarkerPrefix + " type=%s webServer=%s listen=%s"
)

// AcmeChallengeDir 面板证书验证目录（/var/www/dougong-acme；acme.DefaultWebrootDir
// 单一事实源——webroot 缺省与 PANEL_OWNED_DIRS 同源）。
const AcmeChallengeDir = acme.DefaultWebrootDir

// ToolsProgramDir 数据库工具程序目录（/var/www/dougong-tools；与 db-tools
// ToolWebDirDefault 同值——面板自身目录判定单点登记）。
const ToolsProgramDir = "/var/www/dougong-tools"

// PanelOwnedDirs 面板自身目录清单（v0.7 D-25 PANEL_OWNED_DIRS）：网站根目录
// 移入回收站时禁止命中的目录（等值、为其上级或下级均拒绝，reason=protected
// cause=site_mgmt）。系统关键目录清单归 file-manager（TRASH_PROTECTED_DIRS），
// 本模块不重复维护。装配期由 main 注入 file-manager TrashIntake 保护集。
func PanelOwnedDirs(confRoot, dataDir string) []string {
	return []string{
		confRoot,                              // nginx 配置根
		dataDir,                               // 面板数据目录
		filepath.Join(dataDir, BackupDirName), // conf.backup 快照
		filepath.Join(dataDir, "certs"),       // 托管证书
		AcmeChallengeDir,                      // 证书验证目录
		ToolsProgramDir,                       // 数据库工具程序目录
	}
}
