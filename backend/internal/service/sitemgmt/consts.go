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
	"time"

	"github.com/dougong/dougong/internal/adapter/acme"
	"github.com/dougong/dougong/internal/adapter/nginxx"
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
)

// 审计对象类型（object_type 取值，api §3.4）。
const (
	ObjectTypeSite          = "site"
	ObjectTypeCertificate   = "certificate"
	ObjectTypeDnsCredential = "dns_credential" // v2.0（D-20）
)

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
