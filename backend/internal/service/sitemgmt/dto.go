package sitemgmt

import (
	"encoding/json"
	"time"
)

// ---- site/list · site/detail（§4.2.4）----

// SiteListData 是 GET /sites/site/list 的 data（实时投影 D-01；duplicates[]
// 重复定义呈现 D-03；nginx 缺席时空列表 + false，I-06 空态非错误。v0.7：
// +coverage〔配置加载目录检测结论 D-22〕与 +unmanagedItems〔已移出清单
// D-26〕——nginx 二进制不可用时两者照常返回）。
type SiteListData struct {
	NginxAvailable bool            `json:"nginxAvailable"`
	Items          []SiteItem      `json:"items"`
	Duplicates     []Duplicate     `json:"duplicates"`
	Coverage       CoverageData    `json:"coverage"`
	UnmanagedItems []UnmanagedItem `json:"unmanagedItems"`
	// v3.6（D-35）：Web 服务器后端探测与能力矩阵（固定 nginx/apache/caddy 顺序）。
	WebServers  []WebServerStatus `json:"webServers"`
	GeneratedAt string            `json:"generatedAt"`
}

// WebServerStatus 是后端探测结果与能力矩阵项（v3.6 D-35）。
type WebServerStatus struct {
	Type         string          `json:"type"`
	Available    bool            `json:"available"`
	Reason       *string         `json:"reason"`
	Version      *string         `json:"version"`
	ConfigRoot   *string         `json:"configRoot"`
	Capabilities map[string]bool `json:"capabilities"`
}

// CoverageData 是配置加载目录检测结论（v0.7 D-22，恒为对象；reason 为服务端
// 给出的自然语言原因可直接呈现、status=ok 时 null；fallback=true 表示未能按
// 加载结论择定、沿用既有固定优先级）。
type CoverageData struct {
	Status          string        `json:"status"`
	MainConf        string        `json:"mainConf"`
	Reason          *string       `json:"reason"`
	WritableDir     *string       `json:"writableDir"`
	Fallback        bool          `json:"fallback"`
	Dirs            []CoverageDir `json:"dirs"`
	OtherLoadedDirs []string      `json:"otherLoadedDirs"`
}

// CoverageDir 是单个惯例目录的检测结论项（dirs 按 SCAN_DIR_PRIORITY 序）。
type CoverageDir struct {
	Dir        string `json:"dir"`
	Loaded     bool   `json:"loaded"`
	AcceptsNew bool   `json:"acceptsNew"`
	Exists     bool   `json:"exists"`
	Writable   bool   `json:"writable"`
}

// UnmanagedItem 是已移出管理的站点清单项（v0.7 D-26，两角色可看；按移出
// 时间倒序）。
type UnmanagedItem struct {
	ID          int64    `json:"id"`
	SourceFile  string   `json:"sourceFile"`
	ServerNames []string `json:"serverNames"`
	MovedAt     string   `json:"movedAt"`
}

// SiteItem 是 list 项（v2.0 D-17 聚合条目：同源文件且 server_name 全集相同
// 的多个 server 块合并——listen 合并去重、enabled=任一块生效、证书状态=组内
// 最优〔443/ssl 块优先〕、root=首个非空、proxy=组内首个反代段；寻址经
// blocks[].siteId，全部写接口仍单块寻址。v0.7：+origin/legacy/siteType/loaded
// ——均读时推导，D-22/D-24）。
type SiteItem struct {
	ServerNames []string    `json:"serverNames"`
	Listen      []string    `json:"listen"`
	Root        string      `json:"root"`
	Enabled     string      `json:"enabled"`
	CertRef     *string     `json:"certRef"`
	CertID      *int64      `json:"certId,omitempty"`
	CertStatus  *string     `json:"certStatus,omitempty"`
	Proxy       *ProxyDTO   `json:"proxy,omitempty"`
	SourceFile  string      `json:"sourceFile"`
	Origin      string      `json:"origin"`
	Legacy      bool        `json:"legacy"`
	SiteType    *string     `json:"siteType"`
	Loaded      *bool       `json:"loaded"`
	Blocks      []SiteBlock `json:"blocks"`
	// v3.5 PHP 版本 / pool 读时推导（组内首个 PHP 处理块；非 PHP 站点 null）。
	PHPVersion *string `json:"phpVersion"`
	PHPPool    *string `json:"phpPool"`
	// v3.6（D-35）：站点所属 Web 服务器后端（nginx/apache/caddy，不可修改）。
	WebServer string `json:"webServer"`
}

// SiteBlock 是聚合条目的块级子清单项（单块条目为 1 元素数组，结构统一）。
type SiteBlock struct {
	SiteID     string   `json:"siteId"`
	Listen     []string `json:"listen"`
	Enabled    string   `json:"enabled"`
	CertRef    *string  `json:"certRef"`
	CertID     *int64   `json:"certId,omitempty"`
	CertStatus *string  `json:"certStatus,omitempty"`
	// v3.5 块级 PHP 版本 / pool 读时推导。
	PHPVersion *string `json:"phpVersion"`
	PHPPool    *string `json:"phpPool"`
	// v3.6（D-35）：块所属后端。
	WebServer string `json:"webServer"`
}

// SiteDetailData 是 GET /sites/site/detail 的 data（list 项全字段 + locations
// /Raw 块，§4.2.4；v0.7 +securityHeaders——块级读时推导 D-27）。
type SiteDetailData struct {
	SiteItem
	Locations       []LocationDTO        `json:"locations"`
	RawBlocks       []RawBlockDTO        `json:"rawBlocks"`
	SecurityHeaders SecurityHeadersState `json:"securityHeaders"`
	// v3.5（D-29）：fastcgi_pass 非约定形态/无匹配 pool → phpCustom；块内多个
	// PHP 处理 location 推导不一致 → phpInconsistent。
	PHPCustom       bool `json:"phpCustom"`
	PHPInconsistent bool `json:"phpInconsistent"`
	// v3.6（D-34）：TLS/OCSP 状态（仅 nginx 且已启用 HTTPS 时非 null）。
	Tls *TlsState `json:"tls"`
}

// SecurityHeadersState 是安全响应头当前状态（v0.7 D-27 读时推导零存储）：
// enabled=块内存在 HSTS 响应头；panelManaged=该头取值为面板预设。v3.6 扩
// items[]（四项规范顺序）。
type SecurityHeadersState struct {
	Enabled      bool                 `json:"enabled"`
	PanelManaged bool                 `json:"panelManaged"`
	Items        []SecurityHeaderItem `json:"items"`
}

// SecurityHeaderItem 是安全响应头读时推导项（v3.6 D-33）。
type SecurityHeaderItem struct {
	Name    string  `json:"name"`
	Value   *string `json:"value"`
	Enabled bool    `json:"enabled"`
	Managed bool    `json:"managed"`
}

// SecurityHeaderItemInput 是 security-headers items[] 请求项（v3.6 D-33）。
type SecurityHeaderItemInput struct {
	Name    string `json:"name"`
	Value   string `json:"value"`
	Enabled bool   `json:"enabled"`
}

// ProxyDTO 是主反代段参数（§4.2.1 proxy 值对象；非反代站点为 null）。
type ProxyDTO struct {
	Upstream   string `json:"upstream"`
	HostHeader string `json:"hostHeader"`
	Websocket  bool   `json:"websocket"`
}

// LocationDTO 是 location 清单项（§4.2.1 locations）。
type LocationDTO struct {
	Path        string `json:"path"`
	ProxyPass   string `json:"proxyPass,omitempty"`
	FastCGIPass string `json:"fastcgiPass,omitempty"`
}

// RawBlockDTO 是 Raw 未识别指令块原文（R-07/A-SM4）。
type RawBlockDTO struct {
	Line int    `json:"line"`
	Text string `json:"text"`
}

// Duplicate 是重复定义组（同签名 server 块多文件/多处并存，D-03/A-SM17）。
type Duplicate struct {
	ServerNames []string `json:"serverNames"`
	Listen      []string `json:"listen"`
	Files       []string `json:"files"`
	WebServer   string   `json:"webServer"`
}

// ---- site/create（§4.2.4）----

// CreateSiteRequest 是 POST /sites/site/create 请求（三模板，FR-14~16）。
type CreateSiteRequest struct {
	Type        string   `json:"type"`
	ServerNames []string `json:"serverNames"`
	Listen      string   `json:"listen"`
	Root        string   `json:"root"`
	PoolName    string   `json:"poolName"`
	PHPVersion  string   `json:"phpVersion"`
	Upstream    string   `json:"upstream"`
	HostHeader  string   `json:"hostHeader"`
	Websocket   *bool    `json:"websocket"`
	// v3.6（D-35）：可选后端，缺省 nginx。
	WebServer string `json:"webServer"`
}

// CreateSiteData 是 create 响应（v0.7：+sourceDir 实际写入目录，D-22 择定；
// v3.6：+webServer）。
type CreateSiteData struct {
	SiteID      string   `json:"siteId"`
	Type        string   `json:"type"`
	ServerNames []string `json:"serverNames"`
	Listen      string   `json:"listen"`
	SourceFile  string   `json:"sourceFile"`
	SourceDir   string   `json:"sourceDir"`
	WebServer   string   `json:"webServer"`
}

// ---- site/update · proxy/update（§4.2.4）----

// UpdateSiteRequest 是 POST /sites/site/update 请求（结构化编辑）。
type UpdateSiteRequest struct {
	SiteID      string   `json:"siteId"`
	ServerNames []string `json:"serverNames"`
	Listen      []string `json:"listen"`
	Root        string   `json:"root"`
}

// UpdateSiteData 是 update 响应（新值）。
type UpdateSiteData struct {
	SiteID      string   `json:"siteId"`
	ServerNames []string `json:"serverNames"`
	Listen      []string `json:"listen"`
	Root        string   `json:"root"`
}

// UpdateProxyRequest 是 POST /sites/proxy/update 请求（M3 验收主场景）。
type UpdateProxyRequest struct {
	SiteID     string `json:"siteId"`
	Upstream   string `json:"upstream"`
	HostHeader string `json:"hostHeader"`
	Websocket  *bool  `json:"websocket"`
}

// UpdateProxyData 是 proxy/update 响应。
type UpdateProxyData struct {
	SiteID string   `json:"siteId"`
	Proxy  ProxyDTO `json:"proxy"`
}

// ---- site/source · source-save（§4.2.4，D-06 乐观锁）----

// SourceData 是 GET /sites/site/source 响应（Monaco 打开；baseMtime 基线）。
type SourceData struct {
	SiteID     string `json:"siteId"`
	SourceFile string `json:"sourceFile"`
	Content    string `json:"content"`
	BaseMtime  string `json:"baseMtime"`
	Size       int64  `json:"size"`
}

// SourceSaveRequest 是 POST /sites/site/source-save 请求。
type SourceSaveRequest struct {
	SiteID    string `json:"siteId"`
	Content   string `json:"content"`
	BaseMtime string `json:"baseMtime"`
}

// SourceSaveData 是 source-save 响应（新基线）。
type SourceSaveData struct {
	SiteID    string `json:"siteId"`
	BaseMtime string `json:"baseMtime"`
}

// ---- site/enable · site/disable（§4.2.4，D-16）----

// ToggleData 是启停响应（新投影值）。
type ToggleData struct {
	SiteID  string `json:"siteId"`
	Enabled string `json:"enabled"`
}

// ---- log/tail（§4.2.4，D-07）----

// LogTailData 是 GET /sites/log/tail 响应。
type LogTailData struct {
	SiteID    string    `json:"siteId"`
	Type      string    `json:"type"`
	LogPath   string    `json:"logPath"`
	Lines     []LogLine `json:"lines"`
	Truncated bool      `json:"truncated"`
}

// LogLine 是日志行（ts? 可选——无时间戳行原样呈现）。
type LogLine struct {
	TS   *string `json:"ts,omitempty"`
	Text string  `json:"text"`
}

// ---- nginx/reload（§4.2.4，D-05）----

// ReloadData 是 POST /sites/nginx/reload 响应。
type ReloadData struct {
	Reloaded bool `json:"reloaded"`
}

// ---- php-pools/list·detail·create·update·delete 与 site/php-switch（§4.2.4，v3.5）----

// PhpVersionBrief 是 php-pools/list 顶层 phpVersions[] 项。
type PhpVersionBrief struct {
	Version string `json:"version"`
	Default bool   `json:"default"`
}

// PhpPoolsData 是 GET /sites/php-pools/list 响应（v3.5 扩展）。
type PhpPoolsData struct {
	Pools                  []PhpPoolDTO      `json:"pools"`
	PHPVersions            []PhpVersionBrief `json:"phpVersions"`
	DefaultPHPVersion      *string           `json:"defaultPhpVersion"`
	MultiVersionSupported  bool              `json:"multiVersionSupported"`
	VersionSourceAvailable bool              `json:"versionSourceAvailable"`
	GeneratedAt            string            `json:"generatedAt"`
}

// PoolLimitsDTO 是 pool 限额解析值。
type PoolLimitsDTO struct {
	UploadMaxFilesize string `json:"uploadMaxFilesize"`
	PostMaxSize       string `json:"postMaxSize"`
	MemoryLimit       string `json:"memoryLimit"`
	MaxExecutionTime  string `json:"maxExecutionTime"`
}

// PoolReference 是 pool 引用站点（全量扫描 fastcgi_pass 匹配；nonSite=面板
// 自有配置块）。
type PoolReference struct {
	SiteID      string   `json:"siteId"`
	ServerNames []string `json:"serverNames"`
	SourceFile  string   `json:"sourceFile"`
	NonSite     bool     `json:"nonSite"`
}

// PhpPoolDTO 是 pool 清单条目（v3.5 扩展；name/socket 为 v1.0 既有字段）。
type PhpPoolDTO struct {
	Name                 string          `json:"name"`
	Socket               string          `json:"socket"`
	PHPVersion           *string         `json:"phpVersion"`
	Managed              bool            `json:"managed"`
	File                 string          `json:"file"`
	User                 string          `json:"user"`
	Group                string          `json:"group"`
	PM                   string          `json:"pm"`
	PMMaxChildren        *int            `json:"pmMaxChildren"`
	PMStartServers       *int            `json:"pmStartServers"`
	PMMinSpare           *int            `json:"pmMinSpare"`
	PMMaxSpare           *int            `json:"pmMaxSpare"`
	PMMaxRequests        *int            `json:"pmMaxRequests"`
	PMProcessIdleTimeout *string         `json:"pmProcessIdleTimeout"`
	Limits               PoolLimitsDTO   `json:"limits"`
	Reserved             bool            `json:"reserved"`
	References           []PoolReference `json:"references"`
	SiteCount            int             `json:"siteCount"`
}

// PoolSettingsDTO 是 pool 详情表单管理键解析值。
type PoolSettingsDTO struct {
	User                 string `json:"user"`
	Group                string `json:"group"`
	PM                   string `json:"pm"`
	PMMaxChildren        *int   `json:"pmMaxChildren"`
	PMStartServers       *int   `json:"pmStartServers"`
	PMMinSpare           *int   `json:"pmMinSpare"`
	PMMaxSpare           *int   `json:"pmMaxSpare"`
	PMMaxRequests        *int   `json:"pmMaxRequests"`
	PMProcessIdleTimeout string `json:"pmProcessIdleTimeout"`
	UploadMaxFilesize    string `json:"uploadMaxFilesize"`
	PostMaxSize          string `json:"postMaxSize"`
	MemoryLimit          string `json:"memoryLimit"`
	MaxExecutionTime     string `json:"maxExecutionTime"`
}

// PhpPoolDetailData 是 GET /sites/php-pools/detail 响应。
type PhpPoolDetailData struct {
	PHPVersion  *string         `json:"phpVersion"`
	Pool        string          `json:"pool"`
	File        string          `json:"file"`
	Managed     bool            `json:"managed"`
	Reserved    bool            `json:"reserved"`
	Content     *string         `json:"content"`
	TooLarge    bool            `json:"tooLarge"`
	Settings    PoolSettingsDTO `json:"settings"`
	References  []PoolReference `json:"references"`
	GeneratedAt string          `json:"generatedAt"`
}

// FlexString JSON 字符串/数字兼容绑定（pool 限额与时间值前端可能传数字）。
type FlexString string

// UnmarshalJSON 接受 JSON 字符串或裸数字。
func (f *FlexString) UnmarshalJSON(b []byte) error {
	s := string(b)
	if s == "null" {
		*f = ""
		return nil
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		var v string
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		*f = FlexString(v)
		return nil
	}
	*f = FlexString(s)
	return nil
}

// PoolWriteRequest 是 php-pools/create·update 请求（create 用 name；update 用
// name/phpVersion 作寻址键）。
type PoolWriteRequest struct {
	PHPVersion           string     `json:"phpVersion"`
	Name                 string     `json:"name"`
	Pool                 string     `json:"pool"`
	User                 string     `json:"user"`
	Group                string     `json:"group"`
	PM                   string     `json:"pm"`
	PMMaxChildren        *int       `json:"pmMaxChildren"`
	PMStartServers       *int       `json:"pmStartServers"`
	PMMinSpare           *int       `json:"pmMinSpare"`
	PMMaxSpare           *int       `json:"pmMaxSpare"`
	PMMaxRequests        *int       `json:"pmMaxRequests"`
	PMProcessIdleTimeout FlexString `json:"pmProcessIdleTimeout"`
	UploadMaxFilesize    FlexString `json:"uploadMaxFilesize"`
	PostMaxSize          FlexString `json:"postMaxSize"`
	MemoryLimit          FlexString `json:"memoryLimit"`
	MaxExecutionTime     FlexString `json:"maxExecutionTime"`
}

// PhpPoolCreatedData 是 php-pools/create 响应。
type PhpPoolCreatedData struct {
	PHPVersion       string        `json:"phpVersion"`
	Pool             string        `json:"pool"`
	File             string        `json:"file"`
	ServiceRestarted bool          `json:"serviceRestarted"`
	Warnings         []WarningItem `json:"warnings"`
}

// PhpPoolUpdatedData 是 php-pools/update 响应。
type PhpPoolUpdatedData struct {
	PHPVersion       string        `json:"phpVersion"`
	Pool             string        `json:"pool"`
	File             string        `json:"file"`
	Changed          []string      `json:"changed"`
	ServiceRestarted bool          `json:"serviceRestarted"`
	Warnings         []WarningItem `json:"warnings"`
}

// PoolRefRequest 是 php-pools/delete 与 site/php-switch 共用请求形态。
type PoolRefRequest struct {
	PHPVersion string `json:"phpVersion"`
	Pool       string `json:"pool"`
	SiteID     string `json:"siteId"`
}

// PhpPoolDeletedData 是 php-pools/delete 响应。
type PhpPoolDeletedData struct {
	PHPVersion       string        `json:"phpVersion"`
	Pool             string        `json:"pool"`
	ServiceRestarted bool          `json:"serviceRestarted"`
	Warnings         []WarningItem `json:"warnings"`
}

// PHPSwitchData 是 POST /sites/site/php-switch 响应。
type PHPSwitchData struct {
	SiteID           string        `json:"siteId"`
	PHPVersion       string        `json:"phpVersion"`
	Pool             string        `json:"pool"`
	FastCGIPass      string        `json:"fastcgiPass"`
	ChangedLocations int           `json:"changedLocations"`
	ServiceRunning   *bool         `json:"serviceRunning"`
	Warnings         []WarningItem `json:"warnings"`
}

// ---- cert/*（§4.1.4）----

// CertListData 是 GET /sites/cert/list 响应（读时推算 D-08 + 引用推导 D-11；
// storage_path/acme_account_ref 不下发——内部实现细节）。
type CertListData struct {
	Items       []CertItem `json:"items"`
	GeneratedAt string     `json:"generatedAt"`
}

// CertItem 是证书清单项（v3.2：+installedOnPanel——行证书指纹〔DER SHA-256〕
// 与 panel-core 当前证书指纹比对得出；「安装到面板 / 从面板解除」行操作与
// 行内详情的数据源，两角色可见）。
type CertItem struct {
	ID               int64     `json:"id"`
	PrimaryDomain    string    `json:"primaryDomain"`
	Domains          []string  `json:"domains"`
	Issuer           string    `json:"issuer"`
	Source           string    `json:"source"`
	Status           string    `json:"status"`
	Challenge        *string   `json:"challenge,omitempty"`
	NotBefore        *string   `json:"notBefore,omitempty"`
	NotAfter         *string   `json:"notAfter,omitempty"`
	OriginPath       *string   `json:"originPath,omitempty"`
	LastError        *string   `json:"lastError,omitempty"`
	ReferencedSites  []SiteRef `json:"referencedSites"`
	InstalledOnPanel bool      `json:"installedOnPanel"`
	CreatedAt        string    `json:"createdAt"`
}

// SiteRef 是引用站点的推导结果（D-11）。
type SiteRef struct {
	SiteID      string   `json:"siteId"`
	ServerNames []string `json:"serverNames"`
	WebServer   string   `json:"webServer"`
}

// CertRequestRequest 是 POST /sites/cert/request 请求（v2.0 扩展：域名来源
// siteId 与 domains 二选一——domains 支持手动指定含泛域名 *.domain〔CERT_010〕；
// challenge=dns_01 时 dnsCredentialId 必填〔CERT_009〕）。
type CertRequestRequest struct {
	SiteID          string   `json:"siteId"`
	Domains         []string `json:"domains"`
	Challenge       string   `json:"challenge"`
	DNSCredentialID *int64   `json:"dnsCredentialId"`
}

// CertRequestData 是签发成功响应（同步终态，D-09）。
type CertRequestData struct {
	CertID   int64  `json:"certId"`
	Status   string `json:"status"`
	NotAfter string `json:"notAfter"`
}

// CertRefRequest 是 deploy/undeploy 共用请求。
type CertRefRequest struct {
	CertID int64  `json:"certId"`
	SiteID string `json:"siteId"`
}

// CertRefData 是 deploy/undeploy 响应（certRef=新引用值/恢复后的原引用值）。
type CertRefData struct {
	CertID  int64  `json:"certId"`
	SiteID  string `json:"siteId"`
	CertRef string `json:"certRef"`
}

// CertIDRequest 是 retry-renewal/delete 共用请求。
type CertIDRequest struct {
	CertID int64 `json:"certId"`
}

// CertDeleteData 是 delete 响应。
type CertDeleteData struct {
	CertID int64 `json:"certId"`
}

// ---- cert/renew · cert/replace（v1.2，D-18）----

// CertRenewData 是 cert/renew 响应（与 CertRequestData 同形）。
type CertRenewData = CertRequestData

// CertReplaceRequest 是 POST /sites/cert/replace 请求（imported 文件替换）。
type CertReplaceRequest struct {
	CertID  int64  `json:"certId"`
	CertPEM string `json:"certPem"`
}

// CertReplaceData 是 replace 响应（新证书读时解析元数据；域名差异由前端呈现）。
type CertReplaceData struct {
	CertID    int64    `json:"certId"`
	NotBefore *string  `json:"notBefore,omitempty"`
	NotAfter  *string  `json:"notAfter,omitempty"`
	Issuer    string   `json:"issuer"`
	Domains   []string `json:"domains"`
}

// ---- dns-credential（v2.0，⚠️A20/D-20）----

// DnsCredentialItem 是凭证清单项（凭据材料零回显 I-D01）。
type DnsCredentialItem struct {
	ID                  int64  `json:"id"`
	Name                string `json:"name"`
	Provider            string `json:"provider"`
	CreatedAt           string `json:"createdAt"`
	ReferencedCertCount int    `json:"referencedCertCount"`
}

// DnsCredentialListData 是 GET /sites/dns-credential/list 响应。
type DnsCredentialListData struct {
	Items []DnsCredentialItem `json:"items"`
}

// DnsCredentialPayload 是凭据材料（按 provider 形态；明文仅本请求到达 service
// 即加密，任何响应不回显）。
type DnsCredentialPayload struct {
	APIToken        string `json:"apiToken,omitempty"`        // cloudflare
	AccessKeyID     string `json:"accessKeyId,omitempty"`     // aliyun
	AccessKeySecret string `json:"accessKeySecret,omitempty"` // aliyun
	SecretID        string `json:"secretId,omitempty"`        // dnspod
	SecretKey       string `json:"secretKey,omitempty"`       // dnspod
}

// DnsCredentialCreateRequest 是 POST /sites/dns-credential/create 请求。
type DnsCredentialCreateRequest struct {
	Name       string               `json:"name"`
	Provider   string               `json:"provider"`
	Credential DnsCredentialPayload `json:"credential"`
}

// DnsCredentialCreateData 是 create 响应（零凭据材料）。
type DnsCredentialCreateData struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Provider string `json:"provider"`
}

// DnsCredentialDeleteData 是 delete 响应（referencedCerts 引用警示不硬阻断，I-C01）。
type DnsCredentialDeleteData struct {
	ID              int64            `json:"id"`
	ReferencedCerts []DnsCertRefItem `json:"referencedCerts"`
}

// DnsCertRefItem 是凭证删除时的引用证书呈现项（I-C02 实时推导）。
type DnsCertRefItem struct {
	CertID        int64  `json:"certId"`
	PrimaryDomain string `json:"primaryDomain"`
}

// ---- 错误 data 载荷（§3.4）----

// SiteErrorData 是 SITE_003/SITE_004 的 data（errors[]+diff / output）。
type SiteErrorData struct {
	Errors []string `json:"errors,omitempty"`
	Diff   string   `json:"diff,omitempty"`
	Output string   `json:"output,omitempty"`
}

// ReasonData 是单 reason 载荷（SITE_010 currentMtime / SITE_012 reason /
// SITE_013 reason / CERT_004 reason 等）。
type ReasonData struct {
	Reason       string `json:"reason,omitempty"`
	CurrentMtime string `json:"currentMtime,omitempty"`
	Status       string `json:"status,omitempty"` // v1.2：cert/renew 失败迁移后状态（D-18 分流）
}

// ExistingSiteData 是 SITE_005 载荷（data.existingSiteId；v3.1：+unmanaged——
// 命中「已移出管理」站点时为 true，此时 existingSiteId 为 null，界面提示
// 「这个站点之前被移出管理」并给「查看已移出的站点」入口，不自动重新纳入）。
type ExistingSiteData struct {
	ExistingSiteID *string `json:"existingSiteId"`
	Unmanaged      bool    `json:"unmanaged"`
	WebServer      string  `json:"webServer"`
}

// ExistingCertData 是 CERT_003 载荷（data.existingCertId）。
type ExistingCertData struct {
	ExistingCertID int64 `json:"existingCertId"`
}

// StatusData 是 CERT_002 载荷（data.currentStatus；v2.0：acme 调用 replace
// 时附 reason=source）。
type StatusData struct {
	CurrentStatus string `json:"currentStatus"`
	Reason        string `json:"reason,omitempty"`
}

// CertRefSitesData 是 CERT_005 载荷（data.sites[] 含 siteId/serverNames）。
type CertRefSitesData struct {
	Sites []SiteRef `json:"sites"`
}

// ---- v0.7：remove-preview / delete / unmanage / manage / security-headers
//      （api-site-mgmt.md v3.0 §4.2.4，D-24~D-27）----

// RemovePreviewData 是 GET /sites/site/remove-preview 的 data（移除预检，
// D-24/D-25/D-26；只读，执行时服务端按同一函数重新校验，不信任预检）。
type RemovePreviewData struct {
	SiteID               string        `json:"siteId"`
	Origin               string        `json:"origin"`
	Legacy               bool          `json:"legacy"`
	SiteType             *string       `json:"siteType"`
	SourceFile           string        `json:"sourceFile"`
	ServerNames          []string      `json:"serverNames"`
	Action               string        `json:"action"`
	FileShared           bool          `json:"fileShared"`
	OtherSites           []SiteRef     `json:"otherSites"`
	Root                 *string       `json:"root"`
	RootTrashable        bool          `json:"rootTrashable"`
	RootTrashableReason  *string       `json:"rootTrashableReason"`
	RootTrashableCause   *string       `json:"rootTrashableCause"`
	RootTrashableMessage *string       `json:"rootTrashableMessage"`
	DeployedCerts        []CertRefItem `json:"deployedCerts"`
	UnmanageBlocked      bool          `json:"unmanageBlocked"`
}

// removePreviewAction 删除/移出管理动作取值（由 origin 决定）。
const (
	RemoveActionDelete   = "delete"
	RemoveActionUnmanage = "unmanage"
)

// CertRefItem 是「将解除部署的证书」呈现项（remove-preview deployedCerts 与
// SITE_019 data.certs 同形——统一判据同一函数，Gate 1 W-02）。
type CertRefItem struct {
	CertID        int64  `json:"certId"`
	PrimaryDomain string `json:"primaryDomain"`
}

// SiteDeleteRequest 是 POST /sites/site/delete 请求（trashRoot 缺省 false——
// true=同时把网站根目录移入文件管理的回收站）。
type SiteDeleteRequest struct {
	SiteID    string `json:"siteId"`
	TrashRoot bool   `json:"trashRoot"`
}

// SiteDeleteData 是 delete 响应（含 SITE_004 部分成功路径的 data——output
// 随错误一并上浮，重载失败时 rootTrashed 恒 false）。
type SiteDeleteData struct {
	SiteID            string        `json:"siteId"`
	SourceFile        string        `json:"sourceFile"`
	DeletedBlockIDs   []string      `json:"deletedBlockIds"`
	BackupFile        string        `json:"backupFile"`
	ReleasedCerts     []CertRefItem `json:"releasedCerts"`
	Reloaded          bool          `json:"reloaded"`
	RootTrashed       bool          `json:"rootTrashed"`
	TrashID           *int64        `json:"trashId"`
	TrashOriginalPath *string       `json:"trashOriginalPath"`
	TrashSize         *int64        `json:"trashSize"`
	Output            string        `json:"output,omitempty"` // 仅 SITE_004 路径（reload 输出）
	Warnings          []WarningItem `json:"warnings"`
}

// WarningItem 是删除编排的非致命告警（kind ∈ root_trash_failed /
// root_not_exists / root_trash_skipped / cert_ref_clear_failed；message 为
// 面向用户的自然语言）。
type WarningItem struct {
	Kind    string `json:"kind"`
	Message string `json:"message"`
}

// 删除编排告警 kind（api §4.2.4 site/delete warnings）。
const (
	WarnRootTrashFailed  = "root_trash_failed"
	WarnRootNotExists    = "root_not_exists"
	WarnRootTrashSkipped = "root_trash_skipped"
	WarnCertRefClearFail = "cert_ref_clear_failed"
)

// SiteUnmanageData 是 POST /sites/site/unmanage 响应（幂等：重复移出成功，
// 同一 exclusionId）。
type SiteUnmanageData struct {
	SiteID      string   `json:"siteId"`
	SourceFile  string   `json:"sourceFile"`
	ServerNames []string `json:"serverNames"`
	ExclusionID int64    `json:"exclusionId"`
}

// SiteManageRequest 是 POST /sites/site/manage 请求（id=int64，自
// unmanagedItems[].id 取得）。
type SiteManageRequest struct {
	ID int64 `json:"id"`
}

// SiteManageData 是 manage 响应（影响 0 行 → restored=false，幂等成功）。
type SiteManageData struct {
	ID       int64 `json:"id"`
	Restored bool  `json:"restored"`
}

// SecurityHeadersRequest 是 POST /sites/site/security-headers 请求（D-27；
// v3.6 D-33 扩 items[] 逐项模式——与 enabled 互斥，legacy 兼容）。
type SecurityHeadersRequest struct {
	SiteID  string                    `json:"siteId"`
	Enabled bool                      `json:"enabled"`
	Items   []SecurityHeaderItemInput `json:"items"`
	// JSON 绑定记录字段出现性（legacy 结构体字面量二者均为 false → 按 Enabled 走 legacy）。
	enabledSet bool
	itemsSet   bool
	// FromJSON 由 UnmarshalJSON 置 true（HTTP 请求路径必须显式提供 enabled 或 items）。
	FromJSON bool `json:"-"`
}

// UnmarshalJSON 记录 enabled/items 出现性以执行互斥校验（v3.6 D-33）。
func (r *SecurityHeadersRequest) UnmarshalJSON(b []byte) error {
	r.FromJSON = true
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	if v, ok := raw["siteId"]; ok {
		if err := json.Unmarshal(v, &r.SiteID); err != nil {
			return err
		}
	}
	if v, ok := raw["enabled"]; ok {
		r.enabledSet = true
		if err := json.Unmarshal(v, &r.Enabled); err != nil {
			return err
		}
	}
	if v, ok := raw["items"]; ok {
		r.itemsSet = true
		if err := json.Unmarshal(v, &r.Items); err != nil {
			return err
		}
	}
	return nil
}

// SecurityHeadersData 是 security-headers 响应（enabled=写后状态；applied/
// removed/kept 为本次插入/移除/保留〔同名不覆盖、非预设值关闭时保留〕的
// 响应头名；v3.6 扩 items/updated）。
type SecurityHeadersData struct {
	SiteID  string               `json:"siteId"`
	Enabled bool                 `json:"enabled"`
	Items   []SecurityHeaderItem `json:"items"`
	Applied []string             `json:"applied"`
	Updated []string             `json:"updated"`
	Removed []string             `json:"removed"`
	Kept    []string             `json:"kept"`
}

// ---- v3.6（B3）：TLS/OCSP、证书导出、未加载迁移、Web 服务器 ----

// TlsState 是 TLS 传输安全状态（v3.6 D-34，读时自 server 块指令推导）。
type TlsState struct {
	Supported       bool              `json:"supported"`
	HTTPS           bool              `json:"https"`
	Protocols       []string          `json:"protocols"`
	ProtocolsSource string            `json:"protocolsSource"`
	CipherPreset    string            `json:"cipherPreset"`
	CipherString    *string           `json:"cipherString"`
	OCSPStapling    OCSPStaplingState `json:"ocspStapling"`
}

// OCSPStaplingState 是 OCSP 装订状态。
type OCSPStaplingState struct {
	Enabled            bool    `json:"enabled"`
	Verify             bool    `json:"verify"`
	TrustedCertificate *string `json:"trustedCertificate"`
	ResolverConfigured bool    `json:"resolverConfigured"`
}

// TLSRequest 是 POST /sites/site/tls 请求（v3.6 D-34）。
type TLSRequest struct {
	SiteID       string   `json:"siteId"`
	Protocols    []string `json:"protocols"`
	CipherPreset *string  `json:"cipherPreset"`
	CipherString string   `json:"cipherString"`
	OCSPStapling *bool    `json:"ocspStapling"`
}

// TLSData 是 POST /sites/site/tls 响应。
type TLSData struct {
	SiteID string   `json:"siteId"`
	Tls    TlsState `json:"tls"`
}

// MigrateConfigRequest 是 POST /sites/site/migrate-config 请求（v3.6 D-36）。
type MigrateConfigRequest struct {
	SiteID string `json:"siteId"`
}

// SiteIDMapping 是迁移前后块标识映射项。
type SiteIDMapping struct {
	OldSiteID string `json:"oldSiteId"`
	NewSiteID string `json:"newSiteId"`
}

// MigrateConfigData 是 POST /sites/site/migrate-config 响应（v3.6 D-36）。
type MigrateConfigData struct {
	OldSiteID  string          `json:"oldSiteId"`
	NewSiteID  string          `json:"newSiteId"`
	Mappings   []SiteIDMapping `json:"mappings"`
	FromFile   string          `json:"fromFile"`
	ToFile     string          `json:"toFile"`
	TargetDir  string          `json:"targetDir"`
	BackupFile string          `json:"backupFile"`
	Reloaded   bool            `json:"reloaded"`
	Warnings   []WarningItem   `json:"warnings"`
	Output     string          `json:"output,omitempty"` // SITE_004 路径 reload 输出
}

// ---- v0.7 错误 data 载荷（SITE_016~020）----

// OriginMismatchData 是 SITE_016 载荷（来源与动作错配）。
type OriginMismatchData struct {
	Origin   string `json:"origin"`
	Expected string `json:"expected"`
	Action   string `json:"action"`
}

// FileSharedData 是 SITE_017 载荷（文件内其他站点的块）。
type FileSharedData struct {
	OtherSites []SiteRef `json:"otherSites"`
}

// CertDeployedData 是 SITE_019 载荷（data.certs[{certId, primaryDomain}]——
// 引导先 cert/undeploy 再移出管理）。
type CertDeployedData struct {
	Certs []CertRefItem `json:"certs"`
}

// SITE_018 data.reason 取值（api §3.4；结构性与面板自身目录两类）。
const (
	RootReasonNoRoot        = "no_root"
	RootReasonMultipleRoots = "multiple_roots"
	RootReasonSharedRoot    = "shared_root"
	RootReasonProtected     = "protected"
	RootReasonSymlink       = "symlink"
	RootReasonMountPoint    = "mount_point"
	RootReasonCrossDevice   = "cross_device"
	RootReasonInvalidPath   = "invalid_path"
	RootReasonNotDirectory  = "not_directory"
	RootReasonNotExists     = "not_exists"
	RootCauseSiteMgmt       = "site_mgmt"
)

// RootTrashData 是 SITE_018 载荷（reason 码 + 上游错误码 + 面向用户的自然
// 语言说明；message 可直接呈现）。
type RootTrashData struct {
	Reason  string `json:"reason"`
	Cause   string `json:"cause,omitempty"`
	Message string `json:"message,omitempty"`
}

// NoWritableDirData 是 SITE_020 载荷（主配置路径 + 各惯例目录结论）。
type NoWritableDirData struct {
	MainConf string        `json:"mainConf"`
	Dirs     []CoverageDir `json:"dirs"`
}

// formatTS 统一 RFC3339 UTC 字符串（api §3.1 时间格式）。
func formatTS(t time.Time) string { return t.UTC().Format(time.RFC3339) }
