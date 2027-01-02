package panel

import (
	"encoding/json"
	"time"
)

// DTO（camelCase JSON；时间 RFC3339 UTC 由 time.Time 默认编码满足）。
// 结构与 api-panel-core.md §4.1.4 接口详情逐字段对齐，禁止自行增删。

// DetailView 是 GET /panel/config/detail 与 POST /panel/config/update 的
// data 结构（配置单例全量视图，含生效分类与会话透传）。
type DetailView struct {
	Listen      ListenView      `json:"listen"`
	EntryPath   EntryPathView   `json:"entryPath"`
	BindDomain  BindDomainView  `json:"bindDomain"`
	HTTPS       HTTPSView       `json:"https"`
	UpdateCheck UpdateCheckView `json:"updateCheck"`
	// OnlineUpdate 在线更新开关组（v3.8 D-P29/D-P34：panel_config.online_update 的只读
	// 呈现，修改经本接口 onlineUpdate 字段；与 GET /panel/update/status 同值）。
	OnlineUpdate   OnlineUpdateView `json:"onlineUpdate"`
	Lang           LangView         `json:"lang"`
	Session        SessionView      `json:"session"`
	RateLimit      RateLimitView    `json:"rateLimit"`
	PendingRestart bool             `json:"pendingRestart"`
}

// ListenView 监听配置组（唯一 restart_required 组，D-P02）。
type ListenView struct {
	Scope      string  `json:"scope"`
	Address    *string `json:"address"`
	Port       int     `json:"port"`
	EffectMode string  `json:"effectMode"`
}

// EntryPathView 安全入口组（修改即时生效——EntryPathGuard 下一请求即用新值）。
type EntryPathView struct {
	Enabled    bool    `json:"enabled"`
	Path       *string `json:"path"`
	EffectMode string  `json:"effectMode"`
}

// BindDomainView 域名绑定组（v2.0，D-P12/ADR-028）：value=null=未绑定；
// 绑定/解绑即时生效（HostGuard 下一请求即用，D-P16）；值对 readonly 可见
// （ADR-018 全可看，与 entryPath 同口径）。
type BindDomainView struct {
	Value      *string `json:"value"`
	EffectMode string  `json:"effectMode"`
}

// CertSummary 证书摘要（I-P06：仅 source/issuer/有效期，key_pem 永不下发）。
type CertSummary struct {
	Source    string     `json:"source"`
	Issuer    *string    `json:"issuer"`
	NotBefore *time.Time `json:"notBefore"`
	NotAfter  *time.Time `json:"notAfter"`
}

// HTTPSView 面板自身 HTTPS 组（v3.4 D-P26 订正 A-P3：https_mode 任何切换均为
// 「配置即时保存、监听随重启生效」——bootMode=进程启动时读取的模式（TLS/明文
// 监听形态据此决定），restartPending=当前配置 ≠ 启动时模式（改模式后未重启
// 期间 true，重启后消失，不落库）。
type HTTPSView struct {
	Mode           string       `json:"mode"`
	BootMode       string       `json:"bootMode"`
	RestartPending bool         `json:"restartPending"`
	Cert           *CertSummary `json:"cert"`
	EffectMode     string       `json:"effectMode"`
}

// UpdateCheckView 更新检查开关组（默认关，R-09/I-P05）。
type UpdateCheckView struct {
	Enabled    bool   `json:"enabled"`
	EffectMode string `json:"effectMode"`
}

// LangView 界面语言组（v3.7：zh-CN / en-US；value 为面板级默认语言，I-P08/D-P27）。
type LangView struct {
	Value      string   `json:"value"`
	Supported  []string `json:"supported"`
	EffectMode string   `json:"effectMode"`
}

// SessionView 会话时长组（v0.7 D-P23 修订：原「只读透传」扩为可修改——修改
// 经 POST /panel/config/update-session；运行中生效值与待生效值并呈）。值为
// 秒数整数——tasks.md 裁定 A-P2；effectMode 恒为 restart_required（配置文件
// 项）；pending 与运行值一致或文件不存在时为 null；lockedByEnv=会话时长被
// 服务启动环境变量接管（页面禁用修改）。
type SessionView struct {
	AbsoluteTimeout int64           `json:"absoluteTimeout"`
	IdleTimeout     int64           `json:"idleTimeout"`
	EffectMode      string          `json:"effectMode"`
	Pending         *SessionPending `json:"pending"`
	LockedByEnv     bool            `json:"lockedByEnv"`
}

// SessionPending 配置文件中的待生效值（P2 派生展示态：与运行值不一致时成立，
// 重启后消失，不落库，D-P23）。
type SessionPending struct {
	AbsoluteTimeout int64 `json:"absoluteTimeout"`
	IdleTimeout     int64 `json:"idleTimeout"`
}

// RateLimitView 访问频次与可信代理只读透传组（v0.7 D-P24/D-P25 新增；配置
// 文件项、无修改接口）。clientIp=本次请求识别出的来源地址（供管理员核对反向
// 代理/CDN 部署下的来源识别）；trustedProxiesFromEnv=true 表示可信代理列表
// 来自环境变量 DOUGONG_TRUSTED_PROXIES 覆盖（此时改配置文件不生效）；两阈值
// 为启动时读入的生效值；effectMode 恒为 restart_required（api v3.3 W-01）。
type RateLimitView struct {
	GlobalPerMinute       int      `json:"globalPerMinute"`
	AuthPerMinute         int      `json:"authPerMinute"`
	TrustedProxies        []string `json:"trustedProxies"`
	TrustedProxiesFromEnv bool     `json:"trustedProxiesFromEnv"`
	ClientIP              string   `json:"clientIp"`
	EffectMode            string   `json:"effectMode"`
}

// UpdateConfigRequest POST /panel/config/update 入参：部分字段集（nil/缺省
// = 不更新）；entry_path 值不可经此接口设置（仅 regenerate，api 4.1.4）；
// bindDomain 携带 null/空串=解绑、非空合法域名=绑定、未携带=不变（D-P12——
// null 与缺省语义不同，经 RawMessage 区分）；携带 session 字段即拒（D-P08）。
type UpdateConfigRequest struct {
	ListenScope      *string `json:"listenScope"`
	ListenAddress    *string `json:"listenAddress"`
	ListenPort       *int    `json:"listenPort"`
	EntryPathEnabled *bool   `json:"entryPathEnabled"`
	HTTPSMode        *string `json:"httpsMode"`
	UpdateCheck      *bool   `json:"updateCheck"`
	OnlineUpdate     *bool   `json:"onlineUpdate"` // v3.8（D-P29）：在线更新开关（0/1，默认 0）
	Lang             *string `json:"lang"`
	// BindDomain 捕获请求中是否出现 bindDomain 字段（null/空串=解绑，未携带=
	// 不变——非指针 RawMessage：JSON null 落为字面 "null" 字节而非 nil，方可与
	// 缺省区分，D-P12）。
	BindDomain json.RawMessage `json:"bindDomain"`
	// Session 捕获请求中是否出现 session 字段（出现即 AUTH_012，不解析内容）。
	Session *json.RawMessage `json:"session"`
}

// AnySet 报告是否携带至少一个可更新字段。
func (r *UpdateConfigRequest) AnySet() bool {
	return r.ListenScope != nil || r.ListenAddress != nil || r.ListenPort != nil ||
		r.EntryPathEnabled != nil || r.HTTPSMode != nil || r.UpdateCheck != nil ||
		r.OnlineUpdate != nil || r.Lang != nil || r.BindDomain != nil
}

// RegenerateEntryPathResult POST /panel/config/regenerate-entry-path 响应。
type RegenerateEntryPathResult struct {
	EntryPath string `json:"entryPath"`
}

// UpdateSessionRequest POST /panel/config/update-session 入参（v0.7 D-P23）：
// 两项必填、单位秒、整体替换（跨字段校验须成对）。
type UpdateSessionRequest struct {
	AbsoluteTimeout *int64 `json:"absoluteTimeout"`
	IdleTimeout     *int64 `json:"idleTimeout"`
}

// UpdateSessionResult POST /panel/config/update-session 响应（v0.7 D-P23）：
// absoluteTimeout/idleTimeout 仍为运行中生效值，pending 为刚写入的待生效值
// （与运行值一致时为 null——前端据此显示「已保存，重启服务后生效」与两组值）。
type UpdateSessionResult struct {
	Session SessionView `json:"session"`
}

// UploadCertificateRequest POST /panel/config/upload-certificate 入参
// （PEM 文本 JSON 字段，D-P05）。
type UploadCertificateRequest struct {
	CertPEM string `json:"certPem" binding:"required"`
	KeyPEM  string `json:"keyPem" binding:"required"`
}

// UploadCertificateResult 证书导入响应（摘要，无 PEM 材料）。
type UploadCertificateResult struct {
	Cert CertSummary `json:"cert"`
}

// UpdateCheckResult POST /panel/system/update-check 响应（过程数据不落库）。
type UpdateCheckResult struct {
	CurrentVersion  string    `json:"currentVersion"`
	LatestVersion   *string   `json:"latestVersion"`
	UpdateAvailable bool      `json:"updateAvailable"`
	CheckedAt       time.Time `json:"checkedAt"`
	// CanDownload v3.8 additive：=updateAvailable 且 panel_config.online_update=1
	// （页面据此决定是否出现「下载并校验」入口，D-P29/D-P34）。
	CanDownload bool `json:"canDownload"`
	// ReleaseNotes v3.12 additive（D-P37，恒下发）：发布说明（GitHub Releases
	// latest 同一响应 body，去首尾空白；空 / 缺失 / 无新版本 → null；非空时按
	// Unicode 码点截断至 UpdateCheckReleaseNotesMaxChars）；不落库。
	ReleaseNotes *string `json:"releaseNotes"`
	// ReleaseNotesTruncated v3.12 additive（恒下发）：releaseNotes 是否因超长被
	// 截断至上限（未截断 / releaseNotes=null / 无新版本恒 false）。
	ReleaseNotesTruncated bool `json:"releaseNotesTruncated"`
	// ReleaseURL v3.12 additive（恒下发）：发布链接（同一响应 html_url，仅接受
	// https:// 绝对 URL 且 ≤ UpdateCheckReleaseURLMaxLen 字符，否则 null；
	// 无新版本 → null）。
	ReleaseURL *string `json:"releaseUrl"`
}

// ---- v2.0 面板证书（ADR-029）----

// CertStatusResult GET /panel/cert/status 响应：cert=null 即未配置证书；
// status 由读时推算（D-P13：source≠acme 时 null——自签/导入无续期语义）。
// v3.4（D-P26/F1，additive）：bindDomain=panel_config.bind_domain 当前值
// （null=未绑定，恒下发便于消费方单次取全）。
type CertStatusResult struct {
	Cert       *CertStatusCert `json:"cert"`
	Acme       CertAcmeInfo    `json:"acme"`
	BindDomain *string         `json:"bindDomain"`
}

// CertStatusCert 面板证书状态视图（I-P06：仅摘要与失败原因，无 PEM 材料）。
// v3.4（D-P26/F1，additive）：certDomains=证书 SAN 全集（解析自 cert_pem，
// 不可解析为空数组）；domainMismatch=SAN 不包含当前 bind_domain（无绑定域名
// 视为相符；true 表示「证书属于旧域名，需要为新域名单独申请」）。
type CertStatusCert struct {
	Source         string     `json:"source"`
	Status         *string    `json:"status"`
	Issuer         *string    `json:"issuer"`
	NotBefore      *time.Time `json:"notBefore"`
	NotAfter       *time.Time `json:"notAfter"`
	LastError      *string    `json:"lastError"`
	DomainMismatch bool       `json:"domainMismatch"`
	CertDomains    []string   `json:"certDomains"`
}

// CertAcmeInfo ACME 概要（domain=bind_domain 当前值，null=未绑定；
// autoRenew=内置每日调度固定开启，4.1.3）。
type CertAcmeInfo struct {
	Domain          *string `json:"domain"`
	Challenge       string  `json:"challenge"`
	AutoRenew       bool    `json:"autoRenew"`
	DNSCredentialID *int64  `json:"dnsCredentialId,omitempty"`
}

// CertRequestInput 是 POST /panel/cert/request 的可选字段。
// challenge 为空时按 http_01。dns_01 必须带网站管理里的凭据 id。
type CertRequestInput struct {
	Challenge       string `json:"challenge"`
	DNSCredentialID int64  `json:"dnsCredentialId"`
}

// CertAcmeResult POST /panel/cert/{request,retry-renewal} 响应（形态相同，
// api 4.1.4）：成功后 status=valid（推算）、httpsMode=acme（联动，D-P14）。
type CertAcmeResult struct {
	Cert      CertAcmeResultCert `json:"cert"`
	HTTPSMode string             `json:"httpsMode"`
}

// CertAcmeResultCert 签发/续期成功后的证书摘要。
type CertAcmeResultCert struct {
	Source    string     `json:"source"`
	Status    string     `json:"status"`
	Issuer    *string    `json:"issuer"`
	NotBefore *time.Time `json:"notBefore"`
	NotAfter  *time.Time `json:"notAfter"`
}

// ReasonData PANEL_008/009 的 data.reason 载荷（沿 site-mgmt 同形先例）。
// Reason 为 any：静态原因可放 i18n.Text（错误响应的 data.reason 按请求语言
// 选字，审计 detail/last_error 取中文默认），外部命令原始输出保持原字符串。
type ReasonData struct {
	Reason any `json:"reason"`
}

// CurrentSourceData PANEL_010 data.currentSource 载荷（无行时 null）。
type CurrentSourceData struct {
	CurrentSource *string `json:"currentSource"`
}

// CurrentStatusData PANEL_010 data.currentStatus 载荷。
type CurrentStatusData struct {
	CurrentStatus string `json:"currentStatus"`
}

// NotAfterData PANEL_011 data.notAfter 载荷（既有 acme 证书有效期至）。
type NotAfterData struct {
	NotAfter time.Time `json:"notAfter"`
}

// InstallableCertData PANEL_015 data 载荷（v3.4 D-P26/F3）：bindDomain 可为
// null（未绑定域名时不产生域名不符态）；certDomains=候选证书 SAN 全集。
type InstallableCertData struct {
	CertDomains []string `json:"certDomains"`
	BindDomain  *string  `json:"bindDomain"`
}

// CertDeployRequest POST /panel/cert/deploy 入参（site-mgmt certificate 行 id）。
type CertDeployRequest struct {
	CertID int64 `json:"certId"`
}

// CertDeployResult POST /panel/cert/deploy 响应（v3.4 D-P26③）：restartRequired
// =联动后 https_mode ≠ 启动时模式（A-P3——HTTPS 关闭状态下安装证书不会立即
// 开启 TLS 监听，需重启生效）。
type CertDeployResult struct {
	Cert            CertAcmeResultCert `json:"cert"`
	HTTPSMode       string             `json:"httpsMode"`
	RestartRequired bool               `json:"restartRequired"`
}

// CertDetachResult POST /panel/cert/detach 响应（v3.4 D-P26④）：restartRequired
// =off ≠ 启动时模式（重启前 TLS 监听若在跑则继续按启动时方式提供服务）。
type CertDetachResult struct {
	HTTPSMode       string `json:"httpsMode"`
	RestartRequired bool   `json:"restartRequired"`
}
