package firewall

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/firewallx"
)

// migration_ohs.go 实现 migration 跨模块契约登记（api-firewall.md 增量 v1.3）：
// 防火墙规则导入 OHS（B.2-6）——在当前后端（ufw / firewalld）能力内幂等导入
// 宝塔放行规则；不可映射项标需人工且不删除原规则；命中面板端口沿用面板端口
// 保护（S-44-03，不自动放行）；移除仅删除本次导入的规则（不删既有等价规则）。

// BtFirewallRule 是防火墙规则导入载荷（B.2-6）。
type BtFirewallRule struct {
	PortRange string `json:"portRange"`
	Protocol  string `json:"protocol"`
	Source    string `json:"source"`
	Action    string `json:"action"`
}

// FirewallRuleImportResult 是防火墙规则导入结果。
type FirewallRuleImportResult struct {
	PortRange string `json:"portRange"`
	Protocol  string `json:"protocol"`
	Source    string `json:"source"`
	Result    string `json:"result"`
	Reason    string `json:"reason"`
}

// FirewallRuleRef 是移除本次导入规则的引用。
type FirewallRuleRef struct {
	PortRange string `json:"portRange"`
	Protocol  string `json:"protocol"`
	Source    string `json:"source"`
}

const (
	fwImportResultSucceeded = "succeeded"
	fwImportResultSkipped   = "skipped"
	fwImportResultManual    = "manual"
	fwImportResultFailed    = "failed"
)

// normalizeBTFirewallSource 归一宝塔来源字段（all/any/空 → 任意来源；其余须
// 合法单个 CIDR）。
func normalizeBTFirewallSource(raw string) (string, bool) {
	src := strings.TrimSpace(raw)
	if src == "" || strings.EqualFold(src, "all") || strings.EqualFold(src, "any") {
		return "", true
	}
	if validateSource(src) != nil {
		return "", false
	}
	return src, true
}

// splitBTFirewallPorts 拆分宝塔端口范围（单端口 / 区间 / 逗号多组；冒号区间
// 归一为短横线契约形态）；任一段不合法返回 false。
func splitBTFirewallPorts(spec string) ([]string, bool) {
	parts := strings.Split(strings.TrimSpace(spec), ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			return nil, false
		}
		p = strings.ReplaceAll(p, ":", "-")
		if validatePort(p) != nil {
			return nil, false
		}
		out = append(out, p)
	}
	if len(out) == 0 {
		return nil, false
	}
	return out, true
}

func sameFirewallSource(existing *string, want string) bool {
	got := ""
	if existing != nil {
		got = strings.TrimSpace(*existing)
	}
	return got == strings.TrimSpace(want)
}

// ImportBtFirewallRules 实现 B.2-6：逐条映射导入并返回逐项结果。
func (s *Service) ImportBtFirewallRules(ctx context.Context, rules []BtFirewallRule) ([]FirewallRuleImportResult, error) {
	if cerr := ctx.Err(); cerr != nil {
		return nil, cerr
	}
	results := make([]FirewallRuleImportResult, 0, len(rules))
	info, derr := s.gw.Detect(ctx)
	if derr != nil {
		return nil, fmt.Errorf("读取防火墙后端状态失败: %w", derr)
	}
	if info.Type == firewallx.BackendNone || !info.Active {
		reason := "当前主机未检测到可用防火墙后端（ufw/firewalld），需人工处理（不删除原规则）"
		for _, r := range rules {
			results = append(results, FirewallRuleImportResult{
				PortRange: r.PortRange, Protocol: r.Protocol, Source: r.Source,
				Result: fwImportResultManual, Reason: reason,
			})
		}
		return results, nil
	}
	existing, lerr := s.gw.ListRules(ctx)
	if lerr != nil {
		return nil, fmt.Errorf("读取现有防火墙规则失败: %w", lerr)
	}
	panelPort, perr := s.panel.GetListenPort()
	if perr != nil {
		return nil, fmt.Errorf("读取面板监听端口失败: %w", perr)
	}
	for _, rule := range rules {
		results = append(results, s.importOneBtFirewallRule(ctx, info.Type, int(panelPort), rule, &existing))
	}
	return results, nil
}

func (s *Service) importOneBtFirewallRule(ctx context.Context, backend string, panelPort int, rule BtFirewallRule, existing *[]firewallx.BackendRule) FirewallRuleImportResult {
	base := FirewallRuleImportResult{PortRange: rule.PortRange, Protocol: rule.Protocol, Source: rule.Source}
	manual := func(reason string) FirewallRuleImportResult {
		base.Result = fwImportResultManual
		base.Reason = reason
		return base
	}
	protocol := strings.TrimSpace(rule.Protocol)
	if !validProtocols[protocol] {
		return manual("规则协议无法识别（仅支持 tcp/udp），需人工确认")
	}
	action := strings.TrimSpace(rule.Action)
	if action == "" {
		action = ActionAllow
	}
	if !validActions[action] {
		return manual("规则动作无法识别，需人工确认")
	}
	if backend == firewallx.BackendFirewalld && action != ActionAllow {
		return manual("当前 firewalld 后端仅支持导入放行（allow）规则，需人工处理")
	}
	src, ok := normalizeBTFirewallSource(rule.Source)
	if !ok {
		return manual("规则来源不是单个 IP/CIDR 网段，超出当前后端可映射能力，需人工处理")
	}
	ports, pok := splitBTFirewallPorts(rule.PortRange)
	if !pok {
		return manual("规则端口范围不合法或含多端口组，超出当前后端可映射能力，需人工处理")
	}
	for _, p := range ports {
		if spansCoverPanel(p, panelPort) {
			return manual("规则命中面板自身监听端口保护，需人工确认后手动放行")
		}
	}

	added := 0
	skipped := 0
	for _, p := range ports {
		if findMatchingFirewallRule(*existing, p, protocol, action, src) >= 0 {
			skipped++
			continue
		}
		res, err := s.gw.AddRule(ctx, firewallx.RuleSpec{
			Port: p, Protocol: protocol, Action: action, Source: src,
		})
		if err != nil {
			base.Result = fwImportResultFailed
			base.Reason = "写入防火墙规则失败，请确认后端可用后重试"
			return base
		}
		if !res.PermanentOK || !res.RuntimeOK {
			base.Result = fwImportResultFailed
			base.Reason = "防火墙规则未完整生效（永久规则与运行态至少一层失败）"
			return base
		}
		added++
		*existing = append(*existing, firewallx.BackendRule{
			RuleKey: res.RuleKey, Port: p, Protocol: protocol, Action: action,
			Source: strPtrOrNil(src),
		})
	}
	switch {
	case added > 0:
		base.Result = fwImportResultSucceeded
		return base
	case skipped == len(ports):
		base.Result = fwImportResultSkipped
		base.Reason = "等价规则已存在，跳过重复导入"
		return base
	default:
		return manual("规则未能导入，需人工确认")
	}
}

func strPtrOrNil(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	v := s
	return &v
}

func findMatchingFirewallRule(rules []firewallx.BackendRule, port, protocol, action, source string) int {
	for i := range rules {
		r := &rules[i]
		if r.Port != port || r.Protocol != protocol {
			continue
		}
		if action != "" && r.Action != action {
			continue
		}
		if sameFirewallSource(r.Source, source) {
			return i
		}
	}
	return -1
}

// RemoveImportedFirewallRules 实现 B.2-6：仅移除与引用匹配的规则（幂等）。
func (s *Service) RemoveImportedFirewallRules(ctx context.Context, refs []FirewallRuleRef) error {
	if cerr := ctx.Err(); cerr != nil {
		return cerr
	}
	info, derr := s.gw.Detect(ctx)
	if derr != nil {
		return fmt.Errorf("读取防火墙后端状态失败: %w", derr)
	}
	if info.Type == firewallx.BackendNone || !info.Active {
		return errors.New("当前主机未检测到可用防火墙后端，无法移除导入的防火墙规则")
	}
	rules, err := s.gw.ListRules(ctx)
	if err != nil {
		return fmt.Errorf("读取现有防火墙规则失败: %w", err)
	}
	for _, ref := range refs {
		protocol := strings.TrimSpace(ref.Protocol)
		src, ok := normalizeBTFirewallSource(ref.Source)
		if !ok {
			continue
		}
		ports, pok := splitBTFirewallPorts(ref.PortRange)
		if !pok {
			continue
		}
		for _, p := range ports {
			idx := findMatchingFirewallRule(rules, p, protocol, "", src)
			if idx < 0 {
				continue // 不存在视为已撤销（幂等）
			}
			rule := rules[idx]
			del, derr := s.gw.DeleteRule(ctx, rule.RuleKey)
			if derr != nil {
				return fmt.Errorf("移除导入的防火墙规则失败（端口 %s）: %w", p, derr)
			}
			if !del.PermanentOK || !del.RuntimeOK {
				return fmt.Errorf("移除导入的防火墙规则失败（端口 %s）", p)
			}
			rules = append(rules[:idx], rules[idx+1:]...)
		}
	}
	return nil
}

// 编译期断言：Service 实现迁移侧消费契约（B.2-6）。
var _ interface {
	ImportBtFirewallRules(ctx context.Context, rules []BtFirewallRule) ([]FirewallRuleImportResult, error)
	RemoveImportedFirewallRules(ctx context.Context, refs []FirewallRuleRef) error
} = (*Service)(nil)
