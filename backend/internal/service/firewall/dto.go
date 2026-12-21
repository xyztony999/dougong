package firewall

// DTO 是接口契约载荷（api-firewall.md §4.1.4；字段与设计文档逐一对齐，
// handler 薄壳直接包络透出）。时间字段 ISO-8601 UTC（公共约定），
// generatedAt 为投影生成时刻。

// BackendStatusData GET /firewall/backend/status 响应（D-01：即时探测结论
// + 服务端权威动作面；v1.1 +capabilities 权威能力面 D-19；backend=none 时
// active=false/version=null/supportedActions=[]/capabilities=[]——前端据此
// 渲染引导页，不调规则面）。
type BackendStatusData struct {
	Backend          string   `json:"backend"`
	Active           bool     `json:"active"`
	Version          *string  `json:"version"`
	SupportedActions []string `json:"supportedActions"`
	Capabilities     []string `json:"capabilities"`
	GeneratedAt      string   `json:"generatedAt"`
}

// RuleItem 规则投影条目（api §4.1.1 投影字段清单；isPanelPort 服务端标注）。
type RuleItem struct {
	RuleKey     string  `json:"ruleKey"`
	Port        string  `json:"port"`
	Protocol    string  `json:"protocol"`
	Direction   string  `json:"direction"`
	Source      *string `json:"source"`
	Action      string  `json:"action"`
	RawSpec     string  `json:"rawSpec"`
	IsPanelPort bool    `json:"isPanelPort"`
}

// BackendSummary 规则清单随行后端摘要（宿主 S-42-01 页头结论；v1.1 D-12
// +zone：firewalld 默认区域名，ufw 为 null）。
type BackendSummary struct {
	Backend string  `json:"backend"`
	Active  bool    `json:"active"`
	Zone    *string `json:"zone"`
}

// RuleListData GET /firewall/rule/list 响应（D-02：全量返回不分页，服务端
// 筛选+排序：端口数值升序、同端口按 ruleKey 字典序）。
type RuleListData struct {
	Items       []RuleItem     `json:"items"`
	Total       int            `json:"total"`
	Backend     BackendSummary `json:"backend"`
	GeneratedAt string         `json:"generatedAt"`
}

// ProcessInfo 监听进程（取不到时 process 整体 null；pid/name 字段各自
// 可 null——不虚构，monitoring system_info 同口径）。
type ProcessInfo struct {
	Pid  *int    `json:"pid"`
	Name *string `json:"name"`
}

// PortItem 监听端口对照条目（D-04：openState 读取时派生两态；external 服务
// 端计算）。
type PortItem struct {
	Proto     string       `json:"proto"`
	Addr      string       `json:"addr"`
	Port      int          `json:"port"`
	Process   *ProcessInfo `json:"process"`
	External  bool         `json:"external"`
	OpenState string       `json:"openState"`
}

// PortListData GET /firewall/port/list 响应（对照仅入站方向，出站 OUT-3）。
type PortListData struct {
	Items       []PortItem `json:"items"`
	Total       int        `json:"total"`
	GeneratedAt string     `json:"generatedAt"`
}

// CreateData POST /firewall/rule/create 成功响应（写入后定位引用）。
type CreateData struct {
	RuleKey  string `json:"ruleKey"`
	Port     string `json:"port"`
	Protocol string `json:"protocol"`
	Action   string `json:"action"`
}

// DeleteData POST /firewall/rule/delete 成功响应（delete 非幂等：不存在
// FW_003 不静默成功，D-07）。
type DeleteData struct {
	Deleted bool   `json:"deleted"`
	RuleKey string `json:"ruleKey"`
}

// DangerData FW_005 data 载荷（I-05/D-06：命中详情驱动前端警示与二次确认；
// confirmDanger=true 后重提交放行——保护不阻止操作本身。v1.1 三维度共用：
// hit ∈ panel_port / client_source / zone_switch，address / zone / service /
// interface / clientIp 可空字段；rulePort 在来源 / 区域维度为 null）。
type DangerData struct {
	Hit       string  `json:"hit"`
	PanelPort int     `json:"panelPort"`
	RulePort  *string `json:"rulePort"`
	Action    string  `json:"action"`
	Hint      string  `json:"hint"`
	Address   *string `json:"address"`
	Zone      *string `json:"zone"`
	Service   *string `json:"service"`
	Interface *string `json:"interface"`
	ClientIP  *string `json:"clientIp"`
	// v1.12：地区封禁来源维度附 countryCode（zone 沿用既有字段）。
	CountryCode *string `json:"countryCode,omitempty"`
}

// ---------- v1.1 服务规则（§4.2） ----------

// ServiceRuleItem 服务规则投影条目（api §4.2.1；isPanelPort 为 boolean 或
// null——服务端口集解析失败=无法判定）。
type ServiceRuleItem struct {
	RuleKey     string  `json:"ruleKey"`
	Service     string  `json:"service"`
	Source      *string `json:"source"`
	Action      string  `json:"action"`
	RawSpec     string  `json:"rawSpec"`
	IsPanelPort *bool   `json:"isPanelPort"`
}

// ServiceRuleListData GET /firewall/service-rule/list 响应（availableServices
// 为可添加服务名候选，字典序升序——表单下拉数据源，D-14）。
type ServiceRuleListData struct {
	Items             []ServiceRuleItem `json:"items"`
	Total             int               `json:"total"`
	Backend           BackendSummary    `json:"backend"`
	AvailableServices []string          `json:"availableServices"`
	GeneratedAt       string            `json:"generatedAt"`
}

// ServiceRuleCreateData POST /firewall/service-rule/create 成功响应。
type ServiceRuleCreateData struct {
	RuleKey string  `json:"ruleKey"`
	Service string  `json:"service"`
	Source  *string `json:"source"`
	Action  string  `json:"action"`
}

// ---------- v1.1 名单条目（§4.3） ----------

// AddressRuleItem 名单条目投影（api §4.3.1；family/listType 为服务端派生展示
// 值；isClientSource 为「覆盖当前请求者」预警标注——无法归因到具体访客地址时
// 从严为 true，D-16）。
type AddressRuleItem struct {
	RuleKey        string `json:"ruleKey"`
	Address        string `json:"address"`
	Family         string `json:"family"`
	Action         string `json:"action"`
	ListType       string `json:"listType"`
	RawSpec        string `json:"rawSpec"`
	IsClientSource bool   `json:"isClientSource"`
}

// AddressRuleListData GET /firewall/address-rule/list 响应。
type AddressRuleListData struct {
	Items       []AddressRuleItem `json:"items"`
	Total       int               `json:"total"`
	Backend     BackendSummary    `json:"backend"`
	GeneratedAt string            `json:"generatedAt"`
}

// AddressRuleCreateData POST /firewall/address-rule/create 成功响应。
type AddressRuleCreateData struct {
	RuleKey string `json:"ruleKey"`
	Address string `json:"address"`
	Action  string `json:"action"`
}

// ---------- v1.1 区域（§4.4） ----------

// ZoneItem 区域配置投影条目（api §4.4.1；allowsPanelPort 为 boolean 或 null
// ——服务端口集解析失败=无法判定；target 为 firewalld 原值透传不枚举化）。
type ZoneItem struct {
	Name            string   `json:"name"`
	IsDefault       bool     `json:"isDefault"`
	Active          bool     `json:"active"`
	Target          string   `json:"target"`
	Interfaces      []string `json:"interfaces"`
	Sources         []string `json:"sources"`
	Services        []string `json:"services"`
	Ports           []string `json:"ports"`
	RichRules       []string `json:"richRules"`
	AllowsPanelPort *bool    `json:"allowsPanelPort"`
}

// HostInterface 网卡归属条目（zone/list 随行载荷，过程数据；zone 为该网卡
// 当前绑定的区域，null=未绑定跟随默认区域）。
type HostInterface struct {
	Name string  `json:"name"`
	Zone *string `json:"zone"`
}

// ZoneListData GET /firewall/zone/list 响应（items 按区域名字典序，默认区域
// 排首；allowsPanelPort 为预警线索——切换时的权威判定在写接口）。
type ZoneListData struct {
	DefaultZone string          `json:"defaultZone"`
	Items       []ZoneItem      `json:"items"`
	Total       int             `json:"total"`
	Interfaces  []HostInterface `json:"interfaces"`
	Backend     BackendSummary  `json:"backend"`
	GeneratedAt string          `json:"generatedAt"`
}

// ZoneSetDefaultData POST /firewall/zone/set-default 响应（目标状态已达成 →
// changed:false，不执行不记审计——D-18 幂等）。
type ZoneSetDefaultData struct {
	Zone    string `json:"zone"`
	Changed bool   `json:"changed"`
}

// ZoneBindData POST /firewall/zone/bind-interface 响应。
type ZoneBindData struct {
	Zone      string `json:"zone"`
	Interface string `json:"interface"`
	Changed   bool   `json:"changed"`
}

// DualLayerData FW_007 data 载荷（D-08：两层状态明示；不回滚 permanent）。
type DualLayerData struct {
	Permanent string `json:"permanent"`
	Runtime   string `json:"runtime"`
	Reason    string `json:"reason,omitempty"`
}

// ReasonData FW_008 data 载荷（后端命令失败原因如实携带）。
type ReasonData struct {
	Reason string `json:"reason"`
}

// ---------- v1.2 新增六类对象（api-firewall.md v1.2 §B） ----------

// HighRiskData FW_016 data 载荷（D-21）：{action, risk:"high_risk", hint}。
type HighRiskData struct {
	Action string `json:"action"`
	Risk   string `json:"risk"`
	Hint   string `json:"hint"`
}

// BackendSimple 随行后端摘要（无 zone 字段形态：masquerade/status、icmp-rule/list、
// app-rule/list 的 backend:{backend, active}）。
type BackendSimple struct {
	Backend string `json:"backend"`
	Active  bool   `json:"active"`
}

// ForwardRuleItem 端口转发规则投影条目。
type ForwardRuleItem struct {
	RuleKey     string  `json:"ruleKey"`
	SourcePort  string  `json:"sourcePort"`
	Protocol    string  `json:"protocol"`
	ToPort      string  `json:"toPort"`
	ToAddr      *string `json:"toAddr"`
	RawSpec     string  `json:"rawSpec"`
	IsPanelPort bool    `json:"isPanelPort"`
}

// ForwardRuleListData GET /firewall/forward-rule/list 响应。
type ForwardRuleListData struct {
	Items       []ForwardRuleItem `json:"items"`
	Total       int               `json:"total"`
	Backend     BackendSummary    `json:"backend"`
	GeneratedAt string            `json:"generatedAt"`
}

// ForwardRuleCreateData POST /firewall/forward-rule/create 响应。
type ForwardRuleCreateData struct {
	RuleKey    string  `json:"ruleKey"`
	SourcePort string  `json:"sourcePort"`
	Protocol   string  `json:"protocol"`
	ToPort     string  `json:"toPort"`
	ToAddr     *string `json:"toAddr"`
}

// MasqueradeStatusData GET /firewall/masquerade/status 响应。
type MasqueradeStatusData struct {
	Enabled     bool          `json:"enabled"`
	Backend     BackendSimple `json:"backend"`
	GeneratedAt string        `json:"generatedAt"`
}

// MasqueradeSetData POST /firewall/masquerade/set 响应（changed:false 幂等）。
type MasqueradeSetData struct {
	Enabled bool `json:"enabled"`
	Changed bool `json:"changed"`
}

// IcmpRuleItem ICMP 阻断条目投影。
type IcmpRuleItem struct {
	RuleKey  string `json:"ruleKey"`
	IcmpType string `json:"icmpType"`
	RawSpec  string `json:"rawSpec"`
}

// IcmpRuleListData GET /firewall/icmp-rule/list 响应。
type IcmpRuleListData struct {
	Items          []IcmpRuleItem `json:"items"`
	Total          int            `json:"total"`
	AvailableTypes []string       `json:"availableTypes"`
	Backend        BackendSimple  `json:"backend"`
	GeneratedAt    string         `json:"generatedAt"`
}

// IcmpRuleCreateData POST /firewall/icmp-rule/create 响应。
type IcmpRuleCreateData struct {
	RuleKey  string `json:"ruleKey"`
	IcmpType string `json:"icmpType"`
}

// OutboundRuleItem 出站规则投影条目。
type OutboundRuleItem struct {
	RuleKey     string  `json:"ruleKey"`
	Port        string  `json:"port"`
	Protocol    string  `json:"protocol"`
	Destination *string `json:"destination"`
	Action      string  `json:"action"`
	RawSpec     string  `json:"rawSpec"`
}

// OutboundRuleListData GET /firewall/outbound-rule/list 响应。
type OutboundRuleListData struct {
	Items       []OutboundRuleItem `json:"items"`
	Total       int                `json:"total"`
	Backend     BackendSummary     `json:"backend"`
	GeneratedAt string             `json:"generatedAt"`
}

// OutboundRuleCreateData POST /firewall/outbound-rule/create 响应。
type OutboundRuleCreateData struct {
	RuleKey     string  `json:"ruleKey"`
	Port        string  `json:"port"`
	Protocol    string  `json:"protocol"`
	Destination *string `json:"destination"`
	Action      string  `json:"action"`
}

// CountryOption 可选国家/地区条目（availableCountries[] 项）。
type CountryOption struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// GeoRuleItem 地区封禁规则投影条目。
type GeoRuleItem struct {
	RuleKey      string `json:"ruleKey"`
	CountryCode  string `json:"countryCode"`
	CountryName  string `json:"countryName"`
	V4EntryCount *int   `json:"v4EntryCount"`
	V6EntryCount *int   `json:"v6EntryCount"`
	RawSpec      string `json:"rawSpec"`
}

// GeoRuleListData GET /firewall/geo-rule/list 响应。
type GeoRuleListData struct {
	Items              []GeoRuleItem   `json:"items"`
	Total              int             `json:"total"`
	AvailableCountries []CountryOption `json:"availableCountries"`
	Backend            BackendSummary  `json:"backend"`
	GeneratedAt        string          `json:"generatedAt"`
}

// GeoRuleCreateData POST /firewall/geo-rule/create 响应。
type GeoRuleCreateData struct {
	RuleKey      string `json:"ruleKey"`
	CountryCode  string `json:"countryCode"`
	CountryName  string `json:"countryName"`
	V4EntryCount int    `json:"v4EntryCount"`
	V6EntryCount int    `json:"v6EntryCount"`
}

// AppRuleItem ufw 应用配置规则投影条目。
type AppRuleItem struct {
	RuleKey     string  `json:"ruleKey"`
	App         string  `json:"app"`
	Source      *string `json:"source"`
	Action      string  `json:"action"`
	RawSpec     string  `json:"rawSpec"`
	IsPanelPort *bool   `json:"isPanelPort"`
}

// AppRuleListData GET /firewall/app-rule/list 响应。
type AppRuleListData struct {
	Items         []AppRuleItem `json:"items"`
	Total         int           `json:"total"`
	AvailableApps []string      `json:"availableApps"`
	Backend       BackendSimple `json:"backend"`
	GeneratedAt   string        `json:"generatedAt"`
}

// AppRuleCreateData POST /firewall/app-rule/create 响应。
type AppRuleCreateData struct {
	RuleKey string  `json:"ruleKey"`
	App     string  `json:"app"`
	Source  *string `json:"source"`
	Action  string  `json:"action"`
}
