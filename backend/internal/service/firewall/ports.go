// Package firewall 是防火墙应用服务（api-firewall.md §4.1）：BackendDetector
// 结论组装（D-01 权威动作面）、RuleProjector（投影+筛选排序+isPanelPort
// 标注）、PortComparisonService（监听×规则对照 D-04）、RuleMutationService
// （写编排：校验→涉险保护→命令执行→审计，I-05/I-07/D-09）。零持久化
// （D-10）：无表无 SQL，投影恒为当次后端读取快照（I-01 无缓存层）。
package firewall

import (
	"context"

	"github.com/dougong/dougong/backend/internal/adapter/firewallx"
	"github.com/dougong/dougong/backend/internal/adapter/netlisten"
	"github.com/dougong/dougong/backend/internal/service/audit"
)

// Gateway 是 ufw/firewalld 命令网关契约（api §4.1.5 FirewallGateway + v1.1
// §4.2.5/§4.3.5/§4.4.5 扩展；接口定义在消费方，实现为
// internal/adapter/firewallx.Gateway，main 装配注入——backend-01 §1）。全部
// 方法 ctx 首参（backend-rules §1.1）；错误以包级哨兵表达（ErrNoBackend/
// ErrNotActive/ErrAlreadyExists/ErrRuleNotFound，其余如实包装原文）；测试以
// fake 实现注入（CLI 交互不出本模块单测边界）。
type Gateway interface {
	// Detect 即时探测（D-01：ufw 优先→firewalld→none；只读）。
	Detect(ctx context.Context) (firewallx.BackendInfo, error)
	// ListRules 端口级规则实况投影（I-01/I-02；含原文语义）。
	ListRules(ctx context.Context) ([]firewallx.BackendRule, error)
	// AddRule 添加（ufw 四动作；firewalld permanent+runtime 双写 D-08；
	// v1.1 D-13：firewalld 下 deny/reject/带来源经富规则）。
	AddRule(ctx context.Context, spec firewallx.RuleSpec) (firewallx.AddResult, error)
	// DeleteRule 删除（ruleKey=后端原生定位串 D-03）。
	DeleteRule(ctx context.Context, ruleKey string) (firewallx.DelResult, error)

	// —— v1.1 扩展：服务规则（仅 firewalld，D-14）——
	// ListServices 默认区域服务规则投影（原生条目 ruleKey="service:<name>" +
	// 服务类富规则）。
	ListServices(ctx context.Context) ([]firewallx.BackendServiceRule, error)
	// AvailableServices 可添加服务名候选（--get-services；字典序升序）。
	AvailableServices(ctx context.Context) ([]string, error)
	// ServicePorts 服务端口集（--info-service；解析失败 → error，调用方按
	// 「无法判定」从严处理）。
	ServicePorts(ctx context.Context, name string) ([]firewallx.PortSpec, error)
	// AddService 添加（无来源 ∧ allow → 原生 --add-service；其余 → 富规则；
	// permanent 先写、runtime 后应用，D-08）。
	AddService(ctx context.Context, spec firewallx.ServiceSpec) (firewallx.AddResult, error)
	// DeleteService 删除（ruleKey 以 "service:" 开头 → --remove-service；否则
	// → --remove-rich-rule；双写）。
	DeleteService(ctx context.Context, ruleKey string) (firewallx.DelResult, error)

	// —— v1.1 扩展：名单条目（ufw / firewalld，D-15）——
	// ListAddresses 来源规则投影（ufw：To=Anywhere 的来源行；firewalld：仅含
	// source 的富规则）。
	ListAddresses(ctx context.Context) ([]firewallx.BackendAddressRule, error)
	// AddAddress 添加（ufw：<action> from <addr>；firewalld：富规则双写）。
	AddAddress(ctx context.Context, spec firewallx.AddressSpec) (firewallx.AddResult, error)
	// DeleteAddress 删除（ruleKey 寻址；ufw：delete <action> from <addr>）。
	DeleteAddress(ctx context.Context, ruleKey string) (firewallx.DelResult, error)

	// —— v1.1 扩展：区域（仅 firewalld，D-17/D-18）——
	// ListZones 区域配置投影（[--permanent] --list-all-zones；permanent=false
	// 为运行态）。
	ListZones(ctx context.Context, permanent bool) ([]firewallx.BackendZone, error)
	// DefaultZone 当前默认区域（--get-default-zone）。
	DefaultZone(ctx context.Context) (string, error)
	// SetDefaultZone 切换默认区域（permanent 先写、runtime 后应用，D-18）。
	SetDefaultZone(ctx context.Context, zone string) (firewallx.DualResult, error)
	// BindInterface 调整网卡所属区域（permanent 先写、runtime 后应用）。
	BindInterface(ctx context.Context, zone, iface string) (firewallx.DualResult, error)

	// —— v1.12 扩展（api-firewall.md v1.2 §F，D-22~D-29）——
	// 端口转发（firewalld）
	ListForwardPorts(ctx context.Context) ([]firewallx.BackendForwardRule, error)
	AddForwardPort(ctx context.Context, spec firewallx.ForwardSpec) (firewallx.AddResult, error)
	DeleteForwardPort(ctx context.Context, ruleKey string) (firewallx.DelResult, error)
	// 地址伪装（firewalld）
	QueryMasquerade(ctx context.Context) (bool, error)
	SetMasquerade(ctx context.Context, enabled bool) (firewallx.DualResult, error)
	// ICMP 阻断（firewalld）
	ListIcmpBlocks(ctx context.Context) ([]string, error)
	AvailableIcmpTypes(ctx context.Context) ([]string, error)
	AddIcmpBlock(ctx context.Context, icmpType string) (firewallx.AddResult, error)
	DeleteIcmpBlock(ctx context.Context, icmpType string) (firewallx.DelResult, error)
	// 出站规则（ufw / firewalld）
	ListOutboundRules(ctx context.Context) ([]firewallx.BackendOutboundRule, error)
	AddOutboundRule(ctx context.Context, spec firewallx.OutboundSpec) (firewallx.AddResult, error)
	DeleteOutboundRule(ctx context.Context, ruleKey string) (firewallx.DelResult, error)
	// 地区封禁（firewalld）
	ListGeoCidrs(ctx context.Context) ([]string, error)
	IpSetEntries(ctx context.Context, name string) (int, error)
	CreateIpSet(ctx context.Context, name, family, cidrFile string) (firewallx.DualResult, error)
	DeleteIpSet(ctx context.Context, name string) (firewallx.DualResult, error)
	AddGeoDropRule(ctx context.Context, cidrSet string, ipv6 bool) (firewallx.AddResult, error)
	DeleteGeoDropRule(ctx context.Context, cidrSet string, ipv6 bool) (firewallx.DelResult, error)
	// 应用配置规则（ufw）
	AvailableAppProfiles(ctx context.Context) ([]string, error)
	AppProfilePorts(ctx context.Context, app string) ([]firewallx.PortSpec, error)
	ListAppRules(ctx context.Context) ([]firewallx.BackendAppRule, error)
	AddAppRule(ctx context.Context, spec firewallx.AppRuleSpec) (firewallx.AddResult, error)
	DeleteAppRule(ctx context.Context, ruleKey string) (firewallx.DelResult, error)
}

// HostInterfaceSource 是主机网卡清单取数契约（v1.1 D-16；实现为
// adapter/netlisten 同源通道——与监听端口取数统一 gopsutil 纯库直读；取数
// 失败如实报错、不返回虚构清单。方法名 ListNames 与同源通道的监听端口 List
// 区分——两者由同一 *netlisten.Source 实现，main 装配传同一实例）。
type HostInterfaceSource interface {
	ListNames(ctx context.Context) ([]string, error)
}

// ListenPortSource 是监听端口实况取数契约（api §4.1.5；实现为
// internal/adapter/netlisten.Source——与系统监控采集统一 gopsutil 来源，
// D1 口径-3 单一只读通道）。
type ListenPortSource interface {
	List(ctx context.Context) ([]netlisten.ListenPort, error)
}

// PanelListenConfig 是面板监听端口读取契约（api §4.1.5；D-06 涉险判定
// 基准。设计文假设 internal/config 直读；实际监听值在 panel_config 落库且
// DOUGONG_ADDR 可覆盖——A-W9 裁定 main 装配期解析进程实际绑定端口注入
// 静态实现，保持「进程内直读、非 HTTP 自调用」语义）。
type PanelListenConfig interface {
	GetListenPort() (uint16, error)
}

// staticPanelPort 是 PanelListenConfig 的静态值实现（main 装配注入；纯内存
// 读无 IO，故无 ctx 参数——backend-rules §1.1 IO 语境）。
type staticPanelPort uint16

// GetListenPort 返回装配期解析的面板实际监听端口。
func (p staticPanelPort) GetListenPort() (uint16, error) { return uint16(p), nil }

// StaticPanelListen 以固定端口构造 PanelListenConfig（main 装配用）。
func StaticPanelListen(port uint16) PanelListenConfig { return staticPanelPort(port) }

// AuditRecorder 是审计写入契约（account-auth OHS：AuditService.Record，R-03；
// D-09 降级语义：重试一次仍失败记面板运行日志，不影响操作结果返回）。
type AuditRecorder interface {
	Record(ctx context.Context, e audit.Entry) error
}
