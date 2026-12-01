package firewall

import (
	"net"
	"strings"
)

// source.go 承载来源维度判定（v1.1 D-16 / Gate 1 W-02 裁定）：当前请求者来
// 源地址能否归因到具体访客地址，以及「条目地址范围是否覆盖当前请求者」的
// 统一判定（isClientSource 标注与涉险判定共用同一函数——§4.3.4 跨接口复用
// 规则）。判定口径与 panel-core 来源地址解析（api-panel-core.md D-P25）同源：
// 对端在可信代理列表 → 解析 X-Forwarded-For 自右向左取首个非可信地址，缺失
// 或全部非法 → 取对端地址；对端不在列表 → 直接取对端地址。

// ClientSource 是当前请求者来源地址（api 层组装：ClientIP=c.ClientIP() 解析
// 结果、PeerIP=c.RemoteIP() 直连对端；判定在本模块服务端完成，不新增
// panel-core 契约——D-16）。
type ClientSource struct {
	ClientIP string
	PeerIP   string
}

// Attributable 判定来源地址能否归因到具体访客地址（D-16/Gate 1 W-02 裁定）。
// 「无法归因」= 解析结果回退到直连对端地址（ClientIP==PeerIP：XFF 缺失或其
// 中除可信代理外无有效地址），且直连对端为可信代理本身（同机 nginx 未透传
// XFF——取到的是代理地址）或回环 / 面板自身 / 不可路由地址；此时从严视为
// 命中、一律二次确认。经未登记的远端代理 / CDN 回源时来源为代理地址、归因
// 成立（管理员可在面板设置页核对本次识别结果——D-P25 已知局限）。
func (s *Service) sourceAttributable(cs ClientSource) bool {
	if strings.TrimSpace(cs.ClientIP) == "" || strings.TrimSpace(cs.PeerIP) == "" {
		return false // 解析不可得：从严
	}
	client, peer := net.ParseIP(cs.ClientIP), net.ParseIP(cs.PeerIP)
	if client != nil && peer != nil && !client.Equal(peer) {
		return true // XFF 解析取到非对端地址——归因成立
	}
	// 解析回退到对端地址（两分支：对端非可信代理的直连 / 可信代理 XFF 缺失）。
	if peer == nil {
		return false // 对端不可解析=不可路由口径，从严
	}
	if s.isTrustedPeer(peer) {
		return false // 回退分支取到的是可信代理（代理/同机 nginx）地址，非访客
	}
	if peer.IsLoopback() || peer.IsUnspecified() || peer.IsLinkLocalUnicast() ||
		peer.IsLinkLocalMulticast() || peer.IsMulticast() {
		return false // 回环 / 面板自身 / 不可路由——非访客地址
	}
	return true // 直连对端即访客地址
}

// isTrustedPeer 判定对端是否在可信代理列表（D-P25 同源口径：逐项 IP 或
// CIDR；解析失败的配置项跳过——启动期已校验，此处防御）。
func (s *Service) isTrustedPeer(peer net.IP) bool {
	for _, item := range s.trustedProxies {
		if ip := net.ParseIP(item); ip != nil {
			if ip.Equal(peer) {
				return true
			}
			continue
		}
		if _, ipnet, err := net.ParseCIDR(item); err == nil && ipnet.Contains(peer) {
			return true
		}
	}
	return false
}

// addressCoversAddress 判定名单条目地址范围是否覆盖目标地址（「地址范围覆盖」
// 统一实现——isClientSource 标注与涉险判定共用；条目为单个 IP 或 CIDR）。
func addressCoversAddress(entry, target string) bool {
	if entry == "" || target == "" {
		return false
	}
	ip := net.ParseIP(target)
	if ip == nil {
		return false
	}
	if _, cidr, err := net.ParseCIDR(entry); err == nil {
		return cidr.Contains(ip)
	}
	entryIP := net.ParseIP(entry)
	return entryIP != nil && entryIP.Equal(ip)
}

// clientSourceMarked isClientSource 标注（§4.3.1：条目地址范围覆盖当前请求者
// 的来源地址；无法归因到具体访客地址时从严为 true——预警线索宁可多提醒）。
func (s *Service) clientSourceMarked(cs ClientSource, address string) bool {
	if !s.sourceAttributable(cs) {
		return true
	}
	return addressCoversAddress(address, cs.ClientIP)
}

// clientSourceDanger 来源维度涉险判定（I-15：create 的 action ∈ {deny, reject}、
// delete 的目标为 allow 族——且条目地址范围覆盖当前请求者来源地址，或来源无
// 法归因到具体访客地址〔从严〕）。返回 clientIp 载荷（无法归因为 null）。
func (s *Service) clientSourceDanger(cs ClientSource, address, action string, confirmDanger bool) (bool, *string) {
	if !s.sourceAttributable(cs) {
		return !confirmDanger, nil // 从严：一律视为命中
	}
	if addressCoversAddress(address, cs.ClientIP) {
		ip := cs.ClientIP
		return !confirmDanger, &ip
	}
	return false, nil
}
