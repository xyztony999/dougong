package firewall

import (
	"context"
	"fmt"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/firewallx"
	"github.com/dougong/dougong/backend/internal/adapter/netlisten"
)

// allowance.go 实现跨模块只读 OHS `FirewallAllowanceGateway`（B.3：
// api-firewall.md v1.4 增量 / api-server-security.md §3.6 B.3）。零新增/修改
// 规则写入路径：仅复用既有后端探测、规则读取与监听端口对照口径（S-43-02）。

// AllowancePortCheck 是端口放行查询入参（B.3：Port + Protocol tcp|udp）。
type AllowancePortCheck struct {
	Port     uint16
	Protocol string
}

// AllowancePortResult 是单端口放行查询结果（B.3：含匹配规则摘要）。
type AllowancePortResult struct {
	Port         uint16
	Protocol     string
	Allowed      bool
	Backend      string
	MatchedRules []string
}

// PortComparisonItem 是监听端口与防火墙放行对照条目（B.3 / S-43-02 口径）。
type PortComparisonItem struct {
	Port        int
	Protocol    string
	Address     string
	Process     *string
	Allowed     bool
	Backend     string
	RuleSummary *string
}

// FirewallPortComparison 是监听端口与放行对照结果（B.3）。
type FirewallPortComparison struct {
	BackendType    string
	FirewallActive bool
	Items          []PortComparisonItem
}

// PortAllowStatus 按端口/协议查询当前后端是否放行（含匹配规则摘要）；只读。
// 后端 none / 未启用时如实返回 Allowed=false + Backend（不虚构放行结论）；
// 读取失败返回错误，由消费方按「防火墙状态未知」处理（不硬拒正常保存）。
func (s *Service) PortAllowStatus(ctx context.Context, checks []AllowancePortCheck) ([]AllowancePortResult, error) {
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	out := make([]AllowancePortResult, 0, len(checks))
	if info.Type == firewallx.BackendNone || !info.Active {
		backend := info.Type
		if backend == "" {
			backend = firewallx.BackendNone
		}
		for _, c := range checks {
			proto := normalizeProto(c.Protocol)
			out = append(out, AllowancePortResult{
				Port: c.Port, Protocol: proto, Allowed: false,
				Backend: backend, MatchedRules: []string{},
			})
		}
		return out, nil
	}
	rules, err := s.gw.ListRules(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	idx := buildAllowIndex(rules)
	if info.Type == firewallx.BackendFirewalld {
		s.mergeServicePortsIntoIndex(ctx, idx)
	}
	for _, c := range checks {
		proto := normalizeProto(c.Protocol)
		allowed := spansCover(idx[protoBase(proto)], int(c.Port))
		out = append(out, AllowancePortResult{
			Port: c.Port, Protocol: proto, Allowed: allowed,
			Backend: info.Type, MatchedRules: matchingRuleSummaries(rules, int(c.Port), protoBase(proto)),
		})
	}
	return out, nil
}

// ListenPortComparison 返回监听端口与防火墙放行对照（复用 S-43-02 口径：
// 监听实况来自 netlisten 只读通道；后端未启用/无后端时如实返回未放行 +
// FirewallActive=false，不虚构放行）。
func (s *Service) ListenPortComparison(ctx context.Context) (FirewallPortComparison, error) {
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return FirewallPortComparison{}, mapGatewayError(err)
	}
	listeners, err := s.listen.List(ctx)
	if err != nil {
		return FirewallPortComparison{}, fmt.Errorf("firewall listen ports: %w", err)
	}
	cmp := FirewallPortComparison{
		BackendType:    info.Type,
		FirewallActive: info.Active && info.Type != firewallx.BackendNone,
		Items:          make([]PortComparisonItem, 0, len(listeners)),
	}
	if !cmp.FirewallActive {
		for _, lp := range listeners {
			cmp.Items = append(cmp.Items, PortComparisonItem{
				Port: lp.Port, Protocol: protoBase(lp.Proto), Address: lp.Addr,
				Process: processNameOf(lp), Allowed: false, Backend: info.Type,
			})
		}
		return cmp, nil
	}
	rules, err := s.gw.ListRules(ctx)
	if err != nil {
		return FirewallPortComparison{}, mapGatewayError(err)
	}
	idx := buildAllowIndex(rules)
	if info.Type == firewallx.BackendFirewalld {
		s.mergeServicePortsIntoIndex(ctx, idx)
	}
	for _, lp := range listeners {
		base := protoBase(lp.Proto)
		allowed := spansCover(idx[base], lp.Port)
		var summary *string
		if matched := matchingRuleSummaries(rules, lp.Port, base); len(matched) > 0 {
			joined := strings.Join(matched, "; ")
			summary = &joined
		}
		cmp.Items = append(cmp.Items, PortComparisonItem{
			Port: lp.Port, Protocol: base, Address: lp.Addr,
			Process: processNameOf(lp), Allowed: allowed, Backend: info.Type, RuleSummary: summary,
		})
	}
	return cmp, nil
}

// normalizeProto 归一枚举入参协议（空=tcp；非 tcp/udp 原样透传由调用方校验）。
func normalizeProto(proto string) string {
	p := strings.ToLower(strings.TrimSpace(proto))
	if p == "" {
		return "tcp"
	}
	return p
}

// processNameOf 取监听进程名（取不到返回 nil，不虚构）。
func processNameOf(lp netlisten.ListenPort) *string {
	if lp.Name == "" {
		return nil
	}
	name := lp.Name
	return &name
}

// matchingRuleSummaries 返回命中端口/协议族的放行类规则摘要（只读展示）。
func matchingRuleSummaries(rules []firewallx.BackendRule, port int, proto string) []string {
	out := make([]string, 0)
	for _, r := range rules {
		if !isAllowFamily(r.Action) {
			continue
		}
		if protoBase(r.Protocol) != proto {
			continue
		}
		spans, ok := parseRulePortSpans(r.Port)
		if !ok || !spansCover(spans, port) {
			continue
		}
		summary := fmt.Sprintf("%s %s/%s", r.Action, r.Port, r.Protocol)
		if r.Source != nil && *r.Source != "" {
			summary += " from " + *r.Source
		}
		out = append(out, summary)
	}
	return out
}
