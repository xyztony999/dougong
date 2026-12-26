package firewall

import "github.com/dougong/dougong/backend/internal/adapter/firewallx"

// 枚举取值（workspace/01-solution/04-business-enum.md，D2 定稿引用无新增）。
const (
	// firewall_rule_action：allow | deny | reject | limit。
	ActionAllow  = "allow"
	ActionDeny   = "deny"
	ActionReject = "reject"
	ActionLimit  = "limit"

	// firewall_rule_protocol：tcp | udp。
	ProtocolTCP = "tcp"
	ProtocolUDP = "udp"

	// listen_port_state（D-04 两态对照）。
	OpenAllowedByRule = "allowed_by_rule"
	OpenNoAllowRule   = "no_allow_rule"

	// 方向固定入站（MVP 单值维度，非枚举池条目；响应呈现用，D-05）。
	DirectionIngress = "ingress"
)

// 审计业务常量（api §3.4：操作审计细粒度动作码与对象类型，非枚举池条目；
// 端口规则 object_id=ruleKey、区域切换 object_id=区域名）。
const (
	AuditActionRuleCreated = "firewall_rule_created"
	AuditActionRuleDeleted = "firewall_rule_deleted"
	ObjectTypeFirewallRule = "firewall_rule"

	// v1.1 审计动作（api-firewall.md v1.1 §3.4 审计动作 +6）。
	AuditActionServiceRuleCreated = "firewall_service_rule_created"
	AuditActionServiceRuleDeleted = "firewall_service_rule_deleted"
	ObjectTypeServiceRule         = "firewall_service_rule"

	AuditActionAddressRuleCreated = "firewall_address_rule_created"
	AuditActionAddressRuleDeleted = "firewall_address_rule_deleted"
	ObjectTypeAddressRule         = "firewall_address_rule"

	AuditActionZoneDefaultChanged   = "firewall_zone_default_changed"
	AuditActionZoneInterfaceChanged = "firewall_zone_interface_changed"
	ObjectTypeZone                  = "firewall_zone"

	// v1.2 审计动作码（api-firewall.md v1.2 §D：+12 码）。
	AuditActionForwardRuleCreated = "firewall_forward_rule_created"
	AuditActionForwardRuleDeleted = "firewall_forward_rule_deleted"
	ObjectTypeForwardRule         = "firewall_forward_rule"

	AuditActionMasqueradeEnabled  = "firewall_masquerade_enabled"
	AuditActionMasqueradeDisabled = "firewall_masquerade_disabled"
	ObjectTypeMasqueradeState     = "firewall_masquerade_state"

	AuditActionIcmpRuleCreated = "firewall_icmp_rule_created"
	AuditActionIcmpRuleDeleted = "firewall_icmp_rule_deleted"
	ObjectTypeIcmpRule         = "firewall_icmp_rule"

	AuditActionOutboundRuleCreated = "firewall_outbound_rule_created"
	AuditActionOutboundRuleDeleted = "firewall_outbound_rule_deleted"
	ObjectTypeOutboundRule         = "firewall_outbound_rule"

	AuditActionGeoRuleCreated = "firewall_geo_rule_created"
	AuditActionGeoRuleDeleted = "firewall_geo_rule_deleted"
	ObjectTypeGeoRule         = "firewall_geo_rule"

	AuditActionAppRuleCreated = "firewall_app_rule_created"
	AuditActionAppRuleDeleted = "firewall_app_rule_deleted"
	ObjectTypeAppRule         = "firewall_app_rule"
)

// DangerHint FW_005 data.hint 固定文案（两段式确认引导，I-05/D-06；v1.1 三
// 维度各配固定文案——命中详情与确认方式一致，页面按 data.hit 分流）。
const (
	DangerHint = "该操作命中面板自身监听端口，可能使面板失去访问入口；如确认继续，请重新提交并携带 confirmDanger=true"
	// DangerHintClientSource 来源维度（名单条目）：地址范围覆盖当前请求者。
	DangerHintClientSource = "这条名单规则作用于全部端口，且其地址范围包含你当前访问面板所用的地址，确认后可能把自己挡在面板之外；如确认继续，请重新提交并携带 confirmDanger=true"
	// DangerHintClientSourceUnknown 来源维度：无法归因到具体访客地址（D-16 从严）。
	DangerHintClientSourceUnknown = "无法确定你当前的访问地址，这条名单规则可能把你挡在面板之外；如确认继续，请重新提交并携带 confirmDanger=true"
	// DangerHintZoneSwitch 区域维度：目标区域可能不放行面板端口。
	DangerHintZoneSwitch = "目标区域可能不放行面板端口，切换后可能使面板失去访问入口；如确认继续，请重新提交并携带 confirmDanger=true"

	// DangerHint*En 是上述中文警示文案的英文版本（v0.8.0 双语）。
	DangerHintEn                    = "This operation hits a port the panel itself is listening on and may cut off access to the panel; if you are sure, resubmit with confirmDanger=true"
	DangerHintClientSourceEn        = "This list rule applies to all ports, and its address range covers the address you are currently using to access the panel; once confirmed it may lock you out of the panel; if you are sure, resubmit with confirmDanger=true"
	DangerHintClientSourceUnknownEn = "Unable to determine your current access address; this list rule may lock you out of the panel; if you are sure, resubmit with confirmDanger=true"
	DangerHintZoneSwitchEn          = "The target zone may not allow the panel port, and switching may cut off access to the panel; if you are sure, resubmit with confirmDanger=true"

	// v1.2 FW_016 高风险动作二次确认提示（D-21）。
	HighRiskHintForwardAdd   = "端口转发会改变主机入站流量的去向，属于高风险操作；如确认继续，请重新提交并携带 confirmDanger=true"
	HighRiskHintForwardDel   = "删除端口转发规则会改变主机入站流量去向，属于高风险操作；如确认继续，请重新提交并携带 confirmDanger=true"
	HighRiskHintMasqEnable   = "开启地址伪装会使主机成为路由/NAT 网关，属于高风险操作；如确认继续，请重新提交并携带 confirmDanger=true"
	HighRiskHintMasqDisable  = "关闭地址伪装会影响现有 NAT 转发，属于高风险操作；如确认继续，请重新提交并携带 confirmDanger=true"
	HighRiskHintGeoAdd       = "按国家/地区封禁会丢弃来自该地区的全部流量，可能影响正常访问；如确认继续，请重新提交并携带 confirmDanger=true"
	HighRiskHintGeoDel       = "删除国家/地区封禁会放行该地区的全部流量，属于高风险操作；如确认继续，请重新提交并携带 confirmDanger=true"
	HighRiskHintForwardAddEn = "Port forwarding changes where inbound traffic is routed and is a high-risk operation; if you are sure, resubmit with confirmDanger=true"
	HighRiskHintForwardDelEn = "Deleting a port-forwarding rule changes inbound traffic routing and is a high-risk operation; if you are sure, resubmit with confirmDanger=true"
	HighRiskHintMasqEn       = "Changing IP masquerading changes whether the host acts as a NAT gateway and is a high-risk operation; if you are sure, resubmit with confirmDanger=true"
	HighRiskHintMasqDisEn    = "Disabling IP masquerading affects existing NAT forwarding and is a high-risk operation; if you are sure, resubmit with confirmDanger=true"
	HighRiskHintGeoAddEn     = "Banning a country/region drops all traffic from that region and may affect legitimate access; if you are sure, resubmit with confirmDanger=true"
	HighRiskHintGeoDelEn     = "Removing a country/region ban allows all traffic from that region and is a high-risk operation; if you are sure, resubmit with confirmDanger=true"

	// DangerHintGeo 地区封禁来源维度警示（D-26）。
	DangerHintGeo   = "封禁该国家/地区会丢弃来自其地址段的全部流量，且可能覆盖你当前访问面板所用的地址；如确认继续，请重新提交并携带 confirmDanger=true"
	DangerHintGeoEn = "Banning this country/region drops all traffic from its address ranges and may cover the address you are currently using to access the panel; if you are sure, resubmit with confirmDanger=true"
)

// FW_016 data.action 取值域（D-21）。
const (
	RiskActionForwardAdd    = "forward_add"
	RiskActionForwardDelete = "forward_delete"
	RiskActionMasqueradeOn  = "masquerade_enable"
	RiskActionMasqueradeOff = "masquerade_disable"
	RiskActionGeoAdd        = "geo_add"
	RiskActionGeoDelete     = "geo_delete"
	HighRiskFlag            = "high_risk"
)

// FW_005 data.hit 涉险维度标识（D-16）。
const (
	HitPanelPort    = "panel_port"
	HitClientSource = "client_source"
	HitZoneSwitch   = "zone_switch"
)

// v1.1 业务常量（api-firewall.md v1.1 §3.4：capabilities / listType / family /
// 区域名与网卡名形态；非枚举池条目）。
const (
	// capabilities 取值（backend/status 响应 capabilities 字段，服务端权威能力面 D-19；
	// v1.2 扩六项 D-27）。
	CapPortRule     = "port_rule"
	CapAddressRule  = "address_rule"
	CapServiceRule  = "service_rule"
	CapZone         = "zone"
	CapForwardPort  = "forward_port"
	CapMasquerade   = "masquerade"
	CapIcmpBlock    = "icmp_block"
	CapGeoBlock     = "geo_block"
	CapOutboundRule = "outbound_rule"
	CapAppRule      = "app_rule"

	// 名单类型 listType（由 action 派生的展示值）。
	ListTypeWhitelist = "whitelist"
	ListTypeBlacklist = "blacklist"

	// 地址族 family（由地址解析派生）。
	FamilyIPv4 = "ipv4"
	FamilyIPv6 = "ipv6"

	// 区域名/网卡名/服务名形态白名单（FW_012/014/015 校验依据第一层）。
	namePattern = `^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`
)

// 双层状态固定值（FW_007 data；D-08 不回滚 permanent——写入是用户意图）。
const (
	LayerWritten = "written"
	LayerFailed  = "failed"
)

// validActions / validProtocols 枚举值域（R-14 服务端校验依据，D-05）。
var (
	validActions = map[string]bool{
		ActionAllow: true, ActionDeny: true, ActionReject: true, ActionLimit: true,
	}
	validProtocols = map[string]bool{
		ProtocolTCP: true, ProtocolUDP: true,
	}
	// validTriActions 服务规则与名单条目的动作面（固定三值，两后端一致——不
	// 提供 limit，D-14/D-15）。
	validTriActions = map[string]bool{
		ActionAllow: true, ActionDeny: true, ActionReject: true,
	}
)

// SupportedActions 返回后端端口规则动作支持面（D-01 服务端权威计算：ufw→全
// 四值 / firewalld→allow、deny、reject〔v1.1 修订：deny/reject 经富规则表达，
// limit 不支持——FW_004〕/ none→空；前端添加入口照此渲染，不自行推断）。
func SupportedActions(backendType string) []string {
	switch backendType {
	case firewallx.BackendUFW:
		return []string{ActionAllow, ActionDeny, ActionReject, ActionLimit}
	case firewallx.BackendFirewalld:
		return []string{ActionAllow, ActionDeny, ActionReject}
	default:
		return []string{}
	}
}

// Capabilities 返回后端能力面（v1.1 D-19 服务端权威计算：firewalld→全四值 /
// ufw→端口与名单 / none→空；前端页签照此渲染，不自行推断）。
func Capabilities(backendType string) []string {
	switch backendType {
	case firewallx.BackendFirewalld:
		return []string{CapPortRule, CapAddressRule, CapServiceRule, CapZone,
			CapForwardPort, CapMasquerade, CapIcmpBlock, CapGeoBlock, CapOutboundRule}
	case firewallx.BackendUFW:
		return []string{CapPortRule, CapAddressRule, CapAppRule, CapOutboundRule}
	default:
		return []string{}
	}
}

// hasCapability 后端是否具备该能力面（FW_013 判定——越面访问拒绝，不返回空
// 清单：后端不支持 ≠ 无规则，D-19）。
func hasCapability(backendType, capName string) bool {
	for _, c := range Capabilities(backendType) {
		if c == capName {
			return true
		}
	}
	return false
}

// isAllowFamily allow 族判定（allow/limit——D-04 对照命中族与 I-05 删除涉险族）。
func isAllowFamily(action string) bool {
	return action == ActionAllow || action == ActionLimit
}
