package panel

import (
	"time"

	"github.com/dougong/dougong/backend/internal/i18n"
)

// 配置生效方式（config_effect_mode 枚举，D1 AA 附录C：仅 listen.* 为
// restart_required，其余全部 immediate——api-panel-core.md §3.4）。
const (
	EffectImmediate       = "immediate"
	EffectRestartRequired = "restart_required"
)

// 监听端口范围（I-P02；与 DDL CHECK 同值）。
const (
	ListenPortMin = 1024
	ListenPortMax = 65535
)

// 界面语言（I-P08 v3.7：zh-CN / en-US；面板级默认 panel_config.lang，
// 账号偏好存 user_pref 键 panel.lang，D-P27）。
const (
	LangZhCN = i18n.LangZhCN
	LangEnUS = i18n.LangEnUS
)

// SupportedLangs 是 lang.supported 响应值（detail 只读下发：zh-CN / en-US）。
var SupportedLangs = []string{LangZhCN, LangEnUS}

// 安全入口路径（I-P03：生成器输出空间 ^[A-Za-z0-9_-]{8,32}$）。
const (
	entryPathLen = 16 // 字符集 64 项 → 96 bit 熵（模 256 无偏）
)

// 自签证书参数（D-P06：切换 self_signed 即时生成；825 天为自签证书常规
// 有效期，非契约值——到期经「重新生成/重新导入」更换）。
const selfSignedValidity = 825 * 24 * time.Hour

// UpdateCheckTimeout 更新检查外呼超时上限（编译期常量，api §3.2 N1：
// 待 B 阶段实测校准；单次触发单次请求，无自动重试——D-P09/R-09）。
const UpdateCheckTimeout = 10 * time.Second

// 更新检查响应发布信息与上限（v3.12，D-P37；api §3.4 业务常量，编译期常量
// 不可配，不提供绕过上限或 https 校验的配置）。
const (
	// UpdateCheckReleaseNotesMaxChars 发布说明（Unicode 码点）截断上限：超出
	// 截断至 8000 字符并置 releaseNotesTruncated=true（不追加省略号）。
	UpdateCheckReleaseNotesMaxChars = 8000
	// UpdateCheckResponseMaxBytes 版本源 latest 响应体读取上限（1 MiB，
	// io.LimitReader）：超出或解码失败按版本源响应异常处理 → PANEL_005（不重试）。
	UpdateCheckResponseMaxBytes = 1048576
	// UpdateCheckReleaseURLMaxLen 发布链接长度上限（字符）：仅接受 https://
	// 绝对 URL（scheme=https 且 host 非空），非法 / 空 / 超长 → null。
	UpdateCheckReleaseURLMaxLen = 2048
)

// 会话时长允许范围（v0.7 api §3.4 常量 SESSION_TIMEOUT_MIN/MAX，D-P23：
// update-session 两项的允许范围上下限；另约束 idleTimeout ≤ absoluteTimeout）。
const (
	SessionTimeoutMin = 60 * time.Second
	SessionTimeoutMax = 30 * 24 * time.Hour
)

// v0.7 新增审计动作码（api §3.4：update-session 专用，D-P23）。
const (
	// ActionPanelSessionTimeoutChanged 会话时长变更（change，source=web，
	// object_type=panel_config，detail={field,before,after}[]，值为秒数整数）。
	ActionPanelSessionTimeoutChanged = "panel_session_timeout_changed"
)

// 面板证书生命周期审计动作码（v3.4，D-P26；中文释义已同步 api-account-auth
// §3.4 字典 170→173）。
const (
	// ActionPanelCertDeployed cert/deploy 安装面板证书（change，
	// object_type=panel_cert，source=web，detail={certId, source,
	// httpsModeBefore, httpsModeAfter}）。
	ActionPanelCertDeployed = "panel_cert_deployed"
	// ActionPanelCertDetached 解除面板证书（change，object_type=panel_cert，
	// web/cli 双源共用码，detail={httpsModeBefore}——HTTP cert/detach 与 CLI
	// cert-detach 共用，来源字段区分）。
	ActionPanelCertDetached = "panel_cert_detached"
	// ActionPanelHTTPSForcedOff CLI https-off 强制关闭面板 HTTPS（change，
	// object_type=panel_config，source=cli，detail={httpsModeBefore}——与面板内
	// https_mode 手动切换落 panel_config_changed 区分救援场景）。
	ActionPanelHTTPSForcedOff = "panel_https_forced_off"
)

// 面板证书 ACME 常量（v2.0，api §3.4 业务常量表，ADR-029）。
const (
	// AcmeTimeout ACME 签发/续期同步等待上限，超时即失败（D-P13；
	// 值沿 site-mgmt D-09 同值先例）。
	AcmeTimeout = 120 * time.Second
	// CertExpiringDays expiring_soon 推算阈值（D-P13；ADR-024 阈值同值，不可配）。
	CertExpiringDays = 30
	// ChallengePanelCert 是面板证书的默认挑战方式（HTTP-01）。
	ChallengePanelCert = "http_01"
	// ChallengeDNS01 使用网站管理里已有的 DNS 凭据。通配符只能走这一条。
	ChallengeDNS01 = "dns_01"
)

// 审计细粒度动作码与对象类型（api-panel-core.md v2.0 §3.4 业务常量，
// category=audit_action.change）。
const (
	ActionPanelConfigChanged        = "panel_config_changed"
	ActionPanelCertUpdated          = "panel_cert_updated"
	ActionPanelEntryPathRegenerated = "panel_entry_path_regenerated"
	ActionPanelCertRequested        = "panel_cert_requested"       // v2.0（D-P13）
	ActionPanelCertRenewed          = "panel_cert_renewed"         // v2.0（source=system 后台动作）
	ActionPanelCertRenewalRetried   = "panel_cert_renewal_retried" // v2.0（手动重试）

	ObjectTypePanelConfig = "panel_config"
	ObjectTypePanelCert   = "panel_cert"

	// SingletonObjectID 单行表对象标识（id=1）。
	SingletonObjectID = "1"
)
