package firewallx

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// v12.go 承载防火墙后端 v1.2 扩展的网关契约与实现（api-firewall.md v1.2 §F，
// D-22~D-29）：端口转发 / 地址伪装 / ICMP 阻断 / 出站规则 / 地区封禁
// （ipset+富规则） / ufw 应用配置规则。全部命令经 run 通道（R-08 字面量参数
// 数组，单命令 ≤30s，LANG=C）；富规则/ipset 名称/直规则由服务端模板 + 已校验
// 字段拼装并作为独立 argv 元素；firewalld 永久先写（失败尽量回滚由服务层编排）。

// BackendForwardRule 端口转发规则投影（ruleKey=原生转发串）。
type BackendForwardRule struct {
	RuleKey    string
	SourcePort string
	Protocol   string
	ToPort     string
	ToAddr     *string
	RawSpec    string
}

// ForwardSpec 端口转发写入入参。
type ForwardSpec struct {
	Port     string // 来源端口/端口段
	Protocol string
	ToPort   string
	ToAddr   string // 空=本机
}

// BackendOutboundRule 出站规则投影。
type BackendOutboundRule struct {
	RuleKey     string
	Port        string
	Protocol    string
	Destination *string
	Action      string
	RawSpec     string
}

// OutboundSpec 出站规则写入入参。
type OutboundSpec struct {
	Port        string
	Protocol    string
	Destination string // 空=任意目标
	Action      string // allow | deny | reject
}

// AppRuleSpec ufw 应用配置规则写入入参。
type AppRuleSpec struct {
	App    string
	Source string // 空=任意来源
	Action string // allow | deny | reject
}

// BackendAppRule ufw 应用配置规则投影。
type BackendAppRule struct {
	RuleKey string
	App     string
	Source  *string
	Action  string
	RawSpec string
}

// ---------- 端口转发（firewalld） ----------

// ListForwardPorts 默认区域端口转发规则投影（--list-forward-ports）。
func (g *Gateway) ListForwardPorts(ctx context.Context) ([]BackendForwardRule, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return nil, ErrNoBackend
	}
	out, errOut, err := g.run(ctx, fwcmdBin, "--list-forward-ports")
	if err != nil {
		if strings.Contains(out+errOut, fwcNotRunning) {
			return nil, ErrNotActive
		}
		return nil, fmt.Errorf("firewall-cmd --list-forward-ports: %w: %s", err, strings.TrimSpace(errOut))
	}
	return parseForwardPorts(out), nil
}

// parseForwardPorts 解析 --list-forward-ports 输出（每行
// `port=8080:proto=tcp:toport=80[:toaddr=1.2.3.4]`）。
func parseForwardPorts(out string) []BackendForwardRule {
	var rules []BackendForwardRule
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		r, ok := parseForwardSpec(line)
		if !ok {
			continue
		}
		r.RuleKey = line
		r.RawSpec = line
		rules = append(rules, r)
	}
	return rules
}

func parseForwardSpec(line string) (BackendForwardRule, bool) {
	var r BackendForwardRule
	for _, part := range strings.Split(line, ":") {
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		switch k {
		case "port":
			r.SourcePort = v
		case "proto":
			r.Protocol = v
		case "toport":
			r.ToPort = v
		case "toaddr":
			addr := v
			r.ToAddr = &addr
		}
	}
	if r.SourcePort == "" || r.Protocol == "" || r.ToPort == "" {
		return BackendForwardRule{}, false
	}
	if r.Protocol != "tcp" && r.Protocol != "udp" {
		return BackendForwardRule{}, false
	}
	return r, true
}

// buildForwardSpec 组装原生转发串（字段经服务层校验后作为独立 argv 元素）。
func buildForwardSpec(spec ForwardSpec) string {
	s := "port=" + spec.Port + ":proto=" + spec.Protocol + ":toport=" + spec.ToPort
	if spec.ToAddr != "" {
		s += ":toaddr=" + spec.ToAddr
	}
	return s
}

// AddForwardPort 添加端口转发（permanent 先写、运行态后应用，D-08/D-22）。
func (g *Gateway) AddForwardPort(ctx context.Context, spec ForwardSpec) (AddResult, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return AddResult{}, ErrNoBackend
	}
	fwd := buildForwardSpec(spec)
	flag := "--add-forward-port=" + fwd
	out, errOut, err := g.run(ctx, fwcmdBin, "--permanent", flag)
	if strings.Contains(out+errOut, fwcAlreadyOn) {
		return AddResult{}, ErrAlreadyExists
	}
	if err != nil {
		return AddResult{}, fmt.Errorf("firewall-cmd --permanent %s: %w: %s", flag, err, strings.TrimSpace(errOut))
	}
	out2, errOut2, err2 := g.run(ctx, fwcmdBin, flag)
	if err2 != nil && !strings.Contains(out2+errOut2, fwcAlreadyOn) {
		return AddResult{RuleKey: fwd, PermanentOK: true, RuntimeOK: false,
			Reason: strings.TrimSpace(err2.Error() + ": " + errOut2)}, nil
	}
	return AddResult{RuleKey: fwd, PermanentOK: true, RuntimeOK: true}, nil
}

// DeleteForwardPort 删除端口转发（ruleKey=原生转发串，双写）。
func (g *Gateway) DeleteForwardPort(ctx context.Context, ruleKey string) (DelResult, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return DelResult{}, ErrNoBackend
	}
	return g.removeFirewalldDual(ctx, "--remove-forward-port="+ruleKey)
}

// ---------- 地址伪装（firewalld） ----------

// QueryMasquerade 查询默认区域地址伪装状态（--query-masquerade）。
func (g *Gateway) QueryMasquerade(ctx context.Context) (bool, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return false, ErrNoBackend
	}
	out, errOut, err := g.run(ctx, fwcmdBin, "--query-masquerade")
	if err != nil {
		if strings.Contains(out+errOut, fwcNotRunning) {
			return false, ErrNotActive
		}
		return false, fmt.Errorf("firewall-cmd --query-masquerade: %w: %s", err, strings.TrimSpace(errOut))
	}
	return strings.TrimSpace(out) == "yes", nil
}

// SetMasquerade 开启/关闭地址伪装（双写，D-23）。
func (g *Gateway) SetMasquerade(ctx context.Context, enabled bool) (DualResult, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return DualResult{}, ErrNoBackend
	}
	verb := "--add-masquerade"
	if !enabled {
		verb = "--remove-masquerade"
	}
	out, errOut, err := g.run(ctx, fwcmdBin, "--permanent", verb)
	if err != nil {
		if strings.Contains(out+errOut, fwcNotEnabled) {
			return DualResult{}, ErrRuleNotFound
		}
		return DualResult{}, fmt.Errorf("firewall-cmd --permanent %s: %w: %s", verb, err, strings.TrimSpace(errOut))
	}
	out2, errOut2, err2 := g.run(ctx, fwcmdBin, verb)
	if err2 != nil && !strings.Contains(out2+errOut2, fwcNotEnabled) {
		return DualResult{PermanentOK: true, RuntimeOK: false,
			Reason: strings.TrimSpace(err2.Error() + ": " + errOut2)}, nil
	}
	return DualResult{PermanentOK: true, RuntimeOK: true}, nil
}

// ---------- ICMP 阻断（firewalld） ----------

// ListIcmpBlocks 已阻断 ICMP 类型（--list-icmp-blocks）。
func (g *Gateway) ListIcmpBlocks(ctx context.Context) ([]string, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return nil, ErrNoBackend
	}
	out, errOut, err := g.run(ctx, fwcmdBin, "--list-icmp-blocks")
	if err != nil {
		if strings.Contains(out+errOut, fwcNotRunning) {
			return nil, ErrNotActive
		}
		return nil, fmt.Errorf("firewall-cmd --list-icmp-blocks: %w: %s", err, strings.TrimSpace(errOut))
	}
	return strings.Fields(out), nil
}

// AvailableIcmpTypes 可选 ICMP 类型候选（--get-icmptypes）。
func (g *Gateway) AvailableIcmpTypes(ctx context.Context) ([]string, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return nil, ErrNoBackend
	}
	out, errOut, err := g.run(ctx, fwcmdBin, "--get-icmptypes")
	if err != nil {
		if strings.Contains(out+errOut, fwcNotRunning) {
			return nil, ErrNotActive
		}
		return nil, fmt.Errorf("firewall-cmd --get-icmptypes: %w: %s", err, strings.TrimSpace(errOut))
	}
	types := strings.Fields(out)
	sortStrings(types)
	return types, nil
}

// AddIcmpBlock 新增 ICMP 阻断（双写；ruleKey=icmp:<type>）。
func (g *Gateway) AddIcmpBlock(ctx context.Context, icmpType string) (AddResult, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return AddResult{}, ErrNoBackend
	}
	flag := "--add-icmp-block=" + icmpType
	out, errOut, err := g.run(ctx, fwcmdBin, "--permanent", flag)
	if strings.Contains(out+errOut, fwcAlreadyOn) {
		return AddResult{}, ErrAlreadyExists
	}
	if err != nil {
		return AddResult{}, fmt.Errorf("firewall-cmd --permanent %s: %w: %s", flag, err, strings.TrimSpace(errOut))
	}
	out2, errOut2, err2 := g.run(ctx, fwcmdBin, flag)
	if err2 != nil && !strings.Contains(out2+errOut2, fwcAlreadyOn) {
		return AddResult{RuleKey: "icmp:" + icmpType, PermanentOK: true, RuntimeOK: false,
			Reason: strings.TrimSpace(err2.Error() + ": " + errOut2)}, nil
	}
	return AddResult{RuleKey: "icmp:" + icmpType, PermanentOK: true, RuntimeOK: true}, nil
}

// DeleteIcmpBlock 删除 ICMP 阻断（双写）。
func (g *Gateway) DeleteIcmpBlock(ctx context.Context, icmpType string) (DelResult, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return DelResult{}, ErrNoBackend
	}
	return g.removeFirewalldDual(ctx, "--remove-icmp-block="+icmpType)
}

// ---------- 出站规则（ufw / firewalld） ----------

// ListOutboundRules 出站规则投影。
func (g *Gateway) ListOutboundRules(ctx context.Context) ([]BackendOutboundRule, error) {
	t, err := g.detectType(ctx)
	if err != nil {
		return nil, fmt.Errorf("firewallx detect: %w", err)
	}
	switch t {
	case BackendUFW:
		out, errOut, err := g.run(ctx, ufwBin, "status")
		if err != nil {
			return nil, fmt.Errorf("ufw status: %w: %s", err, strings.TrimSpace(errOut))
		}
		if !strings.Contains(out, ufwStatusActive) && strings.TrimSpace(out) != "" {
			// 非 active 状态由 service 层 ensureUsable 前置拦截；此处仍解析空表。
		}
		return parseUFWOutboundRules(out), nil
	case BackendFirewalld:
		out, errOut, err := g.run(ctx, fwcmdBin, "--direct", "--get-all-rules")
		if err != nil {
			if strings.Contains(out+errOut, fwcNotRunning) {
				return nil, ErrNotActive
			}
			return nil, fmt.Errorf("firewall-cmd --direct --get-all-rules: %w: %s", err, strings.TrimSpace(errOut))
		}
		return parseFirewalldOutboundRules(out), nil
	default:
		return nil, ErrNoBackend
	}
}

var ufwPortPartRe = regexp.MustCompile(`^[0-9,:]+$`)

// parseUFWOutboundRules 解析 ufw status 中 `* OUT` 行（D-25）。
func parseUFWOutboundRules(out string) []BackendOutboundRule {
	var rules []BackendOutboundRule
	seen := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		actionIdx := -1
		for i, f := range fields {
			switch strings.ToUpper(f) {
			case "ALLOW", "DENY", "REJECT", "LIMIT":
				actionIdx = i
			}
		}
		if actionIdx < 1 || actionIdx+1 >= len(fields) {
			continue
		}
		if strings.ToUpper(fields[actionIdx+1]) != "OUT" {
			continue
		}
		action := strings.ToLower(fields[actionIdx])
		if action == ActionLimit {
			continue // 出站动作面固定 allow/deny/reject
		}
		var toTokens []string
		for _, f := range fields[:actionIdx] {
			if f != "(v6)" {
				toTokens = append(toTokens, f)
			}
		}
		if len(toTokens) == 0 {
			continue
		}
		toSpec := toTokens[len(toTokens)-1]
		portPart, proto, hasProto := strings.Cut(toSpec, "/")
		if portPart == "" || !ufwPortPartRe.MatchString(portPart) || (hasProto && proto != "tcp" && proto != "udp") {
			continue
		}
		if !hasProto {
			proto = "tcp"
		}
		var dest string
		if len(toTokens) > 1 {
			d := strings.Join(toTokens[:len(toTokens)-1], " ")
			if d != "Anywhere" && d != "Anywhere (v6)" {
				dest = d
			}
		}
		from := strings.Join(fields[actionIdx+2:], " ")
		if from != "" && from != "Anywhere" && from != "Anywhere (v6)" {
			continue // 带来源限定的出站行不可忠实映射（未投影）
		}
		key := action + " out"
		if dest != "" {
			key += " to " + dest
		}
		key += " " + toSpec
		if seen[key] {
			continue
		}
		seen[key] = true
		displayPort := strings.ReplaceAll(portPart, ":", "-")
		var destPtr *string
		if dest != "" {
			d := dest
			destPtr = &d
		}
		rules = append(rules, BackendOutboundRule{
			RuleKey: key, Port: displayPort, Protocol: proto, Destination: destPtr,
			Action: action, RawSpec: strings.TrimSpace(line),
		})
	}
	return rules
}

// parseFirewalldOutboundRules 解析 firewalld --direct --get-all-rules 中 filter
// OUTPUT 链 prio 0 的可忠实映射子集（D-25）。
func parseFirewalldOutboundRules(out string) []BackendOutboundRule {
	var rules []BackendOutboundRule
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if r, ok := parseDirectOutboundRule(line); ok {
			rules = append(rules, r)
		}
	}
	return rules
}

func parseDirectOutboundRule(line string) (BackendOutboundRule, bool) {
	fields := strings.Fields(line)
	if len(fields) < 8 {
		return BackendOutboundRule{}, false
	}
	family := fields[0]
	if family != "ipv4" && family != "ipv6" {
		return BackendOutboundRule{}, false
	}
	if fields[1] != "filter" || fields[2] != "OUTPUT" || fields[3] != "0" {
		return BackendOutboundRule{}, false
	}
	var dest, port, proto, verb string
	for i := 4; i+1 < len(fields); i++ {
		switch fields[i] {
		case "-d":
			dest = fields[i+1]
		case "-p":
			proto = fields[i+1]
		case "--dport":
			port = fields[i+1]
		case "-j":
			verb = fields[i+1]
		}
	}
	if port == "" || (proto != "tcp" && proto != "udp") || verb == "" {
		return BackendOutboundRule{}, false
	}
	if !ufwPortPartRe.MatchString(port) && !regexp.MustCompile(`^[0-9]+(-[0-9]+)?$`).MatchString(port) {
		return BackendOutboundRule{}, false
	}
	action := verbToAction(strings.ToLower(verb))
	if strings.ToLower(verb) != "accept" && strings.ToLower(verb) != "drop" && strings.ToLower(verb) != "reject" {
		return BackendOutboundRule{}, false
	}
	var destPtr *string
	if dest != "" {
		d := dest
		destPtr = &d
	}
	return BackendOutboundRule{
		RuleKey: line, Port: strings.ReplaceAll(port, ":", "-"), Protocol: proto,
		Destination: destPtr, Action: action, RawSpec: line,
	}, true
}

func outboundVerb(action string) string {
	switch action {
	case ActionDeny:
		return "DROP"
	case ActionReject:
		return "REJECT"
	default:
		return "ACCEPT"
	}
}

// AddOutboundRule 新增出站规则（ufw / firewalld 双写）。
func (g *Gateway) AddOutboundRule(ctx context.Context, spec OutboundSpec) (AddResult, error) {
	t, err := g.detectType(ctx)
	if err != nil {
		return AddResult{}, fmt.Errorf("firewallx detect: %w", err)
	}
	switch t {
	case BackendUFW:
		portPart := strings.ReplaceAll(spec.Port, "-", ":")
		toSpec := portPart + "/" + spec.Protocol
		args := []string{spec.Action, "out"}
		if spec.Destination != "" {
			args = append(args, "to", spec.Destination)
		}
		args = append(args, toSpec)
		out, errOut, rerr := g.run(ctx, ufwBin, args...)
		combined := out + errOut
		if strings.Contains(combined, skipExistingRule) {
			return AddResult{}, ErrAlreadyExists
		}
		if rerr != nil {
			return AddResult{}, fmt.Errorf("ufw %s: %w: %s", strings.Join(args, " "), rerr, strings.TrimSpace(errOut))
		}
		key := spec.Action + " out"
		if spec.Destination != "" {
			key += " to " + spec.Destination
		}
		key += " " + toSpec
		return AddResult{RuleKey: key, PermanentOK: true, RuntimeOK: true}, nil
	case BackendFirewalld:
		ruleKey := buildDirectOutboundRule(spec)
		args := append([]string{"--permanent", "--direct", "--add-rule"}, strings.Fields(ruleKey)...)
		out, errOut, rerr := g.run(ctx, fwcmdBin, args...)
		combined := out + errOut
		if strings.Contains(combined, fwcAlreadyOn) || strings.Contains(strings.ToLower(combined), "already") {
			return AddResult{}, ErrAlreadyExists
		}
		if rerr != nil {
			return AddResult{}, fmt.Errorf("firewall-cmd --direct --add-rule: %w: %s", rerr, strings.TrimSpace(errOut))
		}
		rtArgs := append([]string{"--direct", "--add-rule"}, strings.Fields(ruleKey)...)
		out2, errOut2, err2 := g.run(ctx, fwcmdBin, rtArgs...)
		if err2 != nil && !strings.Contains(out2+errOut2, fwcAlreadyOn) {
			return AddResult{RuleKey: ruleKey, PermanentOK: true, RuntimeOK: false,
				Reason: strings.TrimSpace(err2.Error() + ": " + errOut2)}, nil
		}
		return AddResult{RuleKey: ruleKey, PermanentOK: true, RuntimeOK: true}, nil
	default:
		return AddResult{}, ErrNoBackend
	}
}

func buildDirectOutboundRule(spec OutboundSpec) string {
	family := "ipv4"
	if strings.Contains(spec.Destination, ":") {
		family = "ipv6"
	}
	parts := []string{family, "filter", "OUTPUT", "0"}
	if spec.Destination != "" {
		parts = append(parts, "-d", spec.Destination)
	}
	parts = append(parts, "-p", spec.Protocol, "--dport", spec.Port, "-j", outboundVerb(spec.Action))
	return strings.Join(parts, " ")
}

// DeleteOutboundRule 删除出站规则。
func (g *Gateway) DeleteOutboundRule(ctx context.Context, ruleKey string) (DelResult, error) {
	t, err := g.detectType(ctx)
	if err != nil {
		return DelResult{}, fmt.Errorf("firewallx detect: %w", err)
	}
	switch t {
	case BackendUFW:
		out, errOut, rerr := g.run(ctx, ufwBin, ufwDeleteArgs(ruleKey)...)
		combined := out + errOut
		if strings.Contains(combined, deleteMissingHint) {
			return DelResult{}, ErrRuleNotFound
		}
		if rerr != nil {
			return DelResult{}, fmt.Errorf("ufw delete %q: %w: %s", ruleKey, rerr, strings.TrimSpace(errOut))
		}
		return DelResult{PermanentOK: true, RuntimeOK: true}, nil
	case BackendFirewalld:
		spec := strings.Fields(ruleKey)
		perm := append([]string{"--permanent", "--direct", "--remove-rule"}, spec...)
		out, errOut, rerr := g.run(ctx, fwcmdBin, perm...)
		combined := out + errOut
		if strings.Contains(combined, fwcNotEnabled) || strings.Contains(strings.ToLower(combined), "not found") {
			return DelResult{}, ErrRuleNotFound
		}
		if rerr != nil {
			return DelResult{}, fmt.Errorf("firewall-cmd --direct --remove-rule: %w: %s", rerr, strings.TrimSpace(errOut))
		}
		rt := append([]string{"--direct", "--remove-rule"}, spec...)
		out2, errOut2, err2 := g.run(ctx, fwcmdBin, rt...)
		if err2 != nil && !strings.Contains(out2+errOut2, fwcNotEnabled) {
			return DelResult{PermanentOK: true, RuntimeOK: false,
				Reason: strings.TrimSpace(err2.Error() + ": " + errOut2)}, nil
		}
		return DelResult{PermanentOK: true, RuntimeOK: true}, nil
	default:
		return DelResult{}, ErrNoBackend
	}
}

// ---------- 地区封禁（firewalld：ipset + 富规则） ----------

var geoRuleLineRe = regexp.MustCompile(`^rule\s+(?:family="ipv6"\s+)?source ipset="dougong-geo-([a-z]{2})(-v6)?"\s+drop$`)

// ListGeoCidrs 默认区域 dougong-geo-* ipset 丢弃富规则（--list-rich-rules
// + --get-ipsets 校验 ipset 存在）。
func (g *Gateway) ListGeoCidrs(ctx context.Context) ([]string, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return nil, ErrNoBackend
	}
	out, errOut, err := g.run(ctx, fwcmdBin, "--list-rich-rules")
	if err != nil {
		if strings.Contains(out+errOut, fwcNotRunning) {
			return nil, ErrNotActive
		}
		return nil, fmt.Errorf("firewall-cmd --list-rich-rules: %w: %s", err, strings.TrimSpace(errOut))
	}
	ipsOut, ipsErrOut, ierr := g.run(ctx, fwcmdBin, "--get-ipsets")
	if ierr != nil && strings.Contains(ipsOut+ipsErrOut, fwcNotRunning) {
		return nil, ErrNotActive
	}
	ipsets := map[string]bool{}
	if ierr == nil {
		for _, n := range strings.Fields(ipsOut) {
			ipsets[n] = true
		}
	}
	var rules []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		m := geoRuleLineRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		if ierr == nil && len(ipsets) > 0 {
			name := geoIpSetName(m[1], m[2] != "")
			if !ipsets[name] {
				continue
			}
		}
		rules = append(rules, line)
	}
	return rules, nil
}

func geoIpSetName(cc string, ipv6 bool) string {
	n := "dougong-geo-" + cc
	if ipv6 {
		n += "-v6"
	}
	return n
}

// IpSetEntries 统计 ipset 条目数（--ipset=<name> --get-entries；失败如实错误）。
func (g *Gateway) IpSetEntries(ctx context.Context, name string) (int, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return 0, ErrNoBackend
	}
	out, errOut, err := g.run(ctx, fwcmdBin, "--ipset="+name, "--get-entries")
	if err != nil {
		return 0, fmt.Errorf("firewall-cmd --ipset=%s --get-entries: %w: %s", name, err, strings.TrimSpace(errOut))
	}
	return len(strings.Fields(out)), nil
}

// CreateIpSet 创建 ipset 并导入条目（永久先写 → 运行态，D-26/D-29）。
func (g *Gateway) CreateIpSet(ctx context.Context, name, family, cidrFile string) (DualResult, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return DualResult{}, ErrNoBackend
	}
	newArgs := []string{"--new-ipset=" + name, "--type=hash:net"}
	if family == "ipv6" {
		newArgs = append(newArgs, "--option=family=inet6")
	}
	permNew := append([]string{"--permanent"}, newArgs...)
	out, errOut, err := g.run(ctx, fwcmdBin, permNew...)
	if err != nil && !strings.Contains(out+errOut, fwcAlreadyOn) && !strings.Contains(strings.ToLower(out+errOut), "already") {
		return DualResult{}, fmt.Errorf("firewall-cmd --permanent --new-ipset=%s: %w: %s", name, err, strings.TrimSpace(errOut))
	}
	out, errOut, err = g.run(ctx, fwcmdBin, "--permanent", "--ipset="+name, "--add-entries-from-file="+cidrFile)
	if err != nil {
		return DualResult{}, fmt.Errorf("firewall-cmd --permanent --add-entries-from-file: %w: %s", err, strings.TrimSpace(errOut))
	}
	out2, errOut2, err2 := g.run(ctx, fwcmdBin, newArgs...)
	if err2 != nil && !strings.Contains(out2+errOut2, fwcAlreadyOn) && !strings.Contains(strings.ToLower(out2+errOut2), "already") {
		return DualResult{PermanentOK: true, RuntimeOK: false,
			Reason: strings.TrimSpace(err2.Error() + ": " + errOut2)}, nil
	}
	out2, errOut2, err2 = g.run(ctx, fwcmdBin, "--ipset="+name, "--add-entries-from-file="+cidrFile)
	if err2 != nil {
		return DualResult{PermanentOK: true, RuntimeOK: false,
			Reason: strings.TrimSpace(err2.Error() + ": " + errOut2)}, nil
	}
	return DualResult{PermanentOK: true, RuntimeOK: true}, nil
}

// DeleteIpSet 删除 ipset（永久 + 运行态，D-26）。
func (g *Gateway) DeleteIpSet(ctx context.Context, name string) (DualResult, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return DualResult{}, ErrNoBackend
	}
	flag := "--delete-ipset=" + name
	out, errOut, err := g.run(ctx, fwcmdBin, "--permanent", flag)
	combined := out + errOut
	if strings.Contains(combined, fwcNotEnabled) || strings.Contains(strings.ToLower(combined), "not exist") {
		return DualResult{}, ErrRuleNotFound
	}
	if err != nil {
		return DualResult{}, fmt.Errorf("firewall-cmd --permanent %s: %w: %s", flag, err, strings.TrimSpace(errOut))
	}
	out2, errOut2, err2 := g.run(ctx, fwcmdBin, flag)
	if err2 != nil && !strings.Contains(out2+errOut2, fwcNotEnabled) {
		return DualResult{PermanentOK: true, RuntimeOK: false,
			Reason: strings.TrimSpace(err2.Error() + ": " + errOut2)}, nil
	}
	return DualResult{PermanentOK: true, RuntimeOK: true}, nil
}

func geoDropRule(cidrSet string, ipv6 bool) string {
	if ipv6 {
		return fmt.Sprintf("rule family=\"ipv6\" source ipset=%q drop", cidrSet)
	}
	return fmt.Sprintf("rule source ipset=%q drop", cidrSet)
}

// AddGeoDropRule 新增地区封禁丢弃富规则（双写）。
func (g *Gateway) AddGeoDropRule(ctx context.Context, cidrSet string, ipv6 bool) (AddResult, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return AddResult{}, ErrNoBackend
	}
	rule := geoDropRule(cidrSet, ipv6)
	flag := "--add-rich-rule=" + rule
	out, errOut, err := g.run(ctx, fwcmdBin, "--permanent", flag)
	if strings.Contains(out+errOut, fwcAlreadyOn) {
		return AddResult{}, ErrAlreadyExists
	}
	if err != nil {
		return AddResult{}, fmt.Errorf("firewall-cmd --permanent %s: %w: %s", flag, err, strings.TrimSpace(errOut))
	}
	out2, errOut2, err2 := g.run(ctx, fwcmdBin, flag)
	if err2 != nil && !strings.Contains(out2+errOut2, fwcAlreadyOn) {
		return AddResult{RuleKey: rule, PermanentOK: true, RuntimeOK: false,
			Reason: strings.TrimSpace(err2.Error() + ": " + errOut2)}, nil
	}
	return AddResult{RuleKey: rule, PermanentOK: true, RuntimeOK: true}, nil
}

// DeleteGeoDropRule 删除地区封禁丢弃富规则（双写）。
func (g *Gateway) DeleteGeoDropRule(ctx context.Context, cidrSet string, ipv6 bool) (DelResult, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return DelResult{}, ErrNoBackend
	}
	return g.removeFirewalldDual(ctx, "--remove-rich-rule="+geoDropRule(cidrSet, ipv6))
}

// ---------- ufw 应用配置规则 ----------

// AvailableAppProfiles ufw 应用配置候选（ufw app list）。
func (g *Gateway) AvailableAppProfiles(ctx context.Context) ([]string, error) {
	if t, _ := g.detectType(ctx); t != BackendUFW {
		return nil, ErrNoBackend
	}
	out, errOut, err := g.run(ctx, ufwBin, "app", "list")
	if err != nil {
		return nil, fmt.Errorf("ufw app list: %w: %s", err, strings.TrimSpace(errOut))
	}
	return parseUfwAppList(out), nil
}

func parseUfwAppList(out string) []string {
	var apps []string
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "Available applications:") || strings.HasPrefix(line, "---") {
			continue
		}
		apps = append(apps, line)
	}
	sort.Strings(apps)
	return apps
}

// AppProfilePorts 解析 ufw app info <app> 的端口定义（解析失败→error，调用方
// 按无法判定从严处理，D-28）。
func (g *Gateway) AppProfilePorts(ctx context.Context, app string) ([]PortSpec, error) {
	if t, _ := g.detectType(ctx); t != BackendUFW {
		return nil, ErrNoBackend
	}
	out, errOut, err := g.run(ctx, ufwBin, "app", "info", app)
	if err != nil {
		return nil, fmt.Errorf("ufw app info %s: %w: %s", app, err, strings.TrimSpace(errOut))
	}
	specs, ok := parseUfwAppPorts(out)
	if !ok || len(specs) == 0 {
		return nil, fmt.Errorf("firewallx: cannot parse ports for ufw app profile %q", app)
	}
	return specs, nil
}

var ufwPortNumRe = regexp.MustCompile(`^[0-9]+(-[0-9]+)?$`)

func parseUfwAppPorts(out string) ([]PortSpec, bool) {
	var specs []PortSpec
	inPorts := false
	for _, raw := range strings.Split(out, "\n") {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "Port:") || strings.HasPrefix(trimmed, "Ports:") {
			inPorts = true
			_, rest, _ := strings.Cut(trimmed, ":")
			specs = append(specs, parseUfwPortTokens(rest)...)
			continue
		}
		indented := raw != "" && (raw[0] == ' ' || raw[0] == '\t')
		if inPorts {
			if !indented && strings.Contains(trimmed, ":") {
				break // 下一个键值行
			}
			if !indented {
				break
			}
			specs = append(specs, parseUfwPortTokens(trimmed)...)
		}
	}
	// 去重
	seen := map[string]bool{}
	uniq := specs[:0]
	for _, sp := range specs {
		k := sp.Port + "/" + sp.Protocol
		if !seen[k] {
			seen[k] = true
			uniq = append(uniq, sp)
		}
	}
	return uniq, len(uniq) > 0
}

func parseUfwPortTokens(s string) []PortSpec {
	var specs []PortSpec
	for _, tok := range strings.Fields(s) {
		if tok == "" || tok == "/" {
			continue
		}
		portPart, proto, has := strings.Cut(tok, "/")
		if has {
			proto = strings.ToLower(proto)
			if proto != "tcp" && proto != "udp" {
				continue
			}
		}
		for _, rawPort := range strings.Split(portPart, ",") {
			port := strings.ReplaceAll(strings.TrimSpace(rawPort), ":", "-")
			if !ufwPortNumRe.MatchString(port) {
				continue
			}
			if has {
				specs = append(specs, PortSpec{Port: port, Protocol: proto})
				continue
			}
			specs = append(specs, PortSpec{Port: port, Protocol: "tcp"}, PortSpec{Port: port, Protocol: "udp"})
		}
	}
	return specs
}

// ListAppRules 读取 ufw status 中 To 列命中应用配置名的规则投影（D-28）。
func (g *Gateway) ListAppRules(ctx context.Context) ([]BackendAppRule, error) {
	if t, _ := g.detectType(ctx); t != BackendUFW {
		return nil, ErrNoBackend
	}
	apps, err := g.AvailableAppProfiles(ctx)
	if err != nil {
		return nil, err
	}
	out, errOut, rerr := g.run(ctx, ufwBin, "status")
	if rerr != nil {
		return nil, fmt.Errorf("ufw status: %w: %s", rerr, strings.TrimSpace(errOut))
	}
	return parseUfwAppRules(out, apps), nil
}

func parseUfwAppRules(out string, apps []string) []BackendAppRule {
	appSet := map[string]bool{}
	for _, a := range apps {
		appSet[a] = true
	}
	var rules []BackendAppRule
	seen := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		actionIdx := -1
		for i, f := range fields {
			switch strings.ToUpper(f) {
			case "ALLOW", "DENY", "REJECT", "LIMIT":
				actionIdx = i
			}
		}
		if actionIdx < 1 {
			continue
		}
		action := strings.ToLower(fields[actionIdx])
		if actionIdx+1 >= len(fields) || strings.ToUpper(fields[actionIdx+1]) != "IN" {
			continue
		}
		var toTokens []string
		for _, f := range fields[:actionIdx] {
			if f != "(v6)" {
				toTokens = append(toTokens, f)
			}
		}
		toText := strings.Join(toTokens, " ")
		if !appSet[toText] {
			continue
		}
		from := strings.Join(fields[actionIdx+2:], " ")
		if strings.Contains(from, " on ") {
			continue
		}
		var source *string
		switch from {
		case "", "Anywhere", "Anywhere (v6)":
			source = nil
		default:
			s := from
			source = &s
		}
		key := appRuleKey(action, toText, source)
		if seen[key] {
			continue
		}
		seen[key] = true
		rules = append(rules, BackendAppRule{
			RuleKey: key, App: toText, Source: source, Action: action, RawSpec: strings.TrimSpace(line),
		})
	}
	return rules
}

func appRuleKey(action, app string, source *string) string {
	key := action
	if source != nil && *source != "" {
		key += " from " + *source + " to any"
	}
	return key + " app " + app
}

// AddAppRule 新增 ufw 应用配置规则（`ufw <action> [from <src> to any] app <app>`）。
func (g *Gateway) AddAppRule(ctx context.Context, spec AppRuleSpec) (AddResult, error) {
	if t, _ := g.detectType(ctx); t != BackendUFW {
		return AddResult{}, ErrNoBackend
	}
	args := []string{spec.Action}
	if spec.Source != "" {
		args = append(args, "from", spec.Source, "to", "any")
	}
	args = append(args, "app", spec.App)
	out, errOut, err := g.run(ctx, ufwBin, args...)
	combined := out + errOut
	if strings.Contains(combined, skipExistingRule) {
		return AddResult{}, ErrAlreadyExists
	}
	if err != nil {
		return AddResult{}, fmt.Errorf("ufw %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(errOut))
	}
	var src *string
	if spec.Source != "" {
		s := spec.Source
		src = &s
	}
	return AddResult{RuleKey: appRuleKey(spec.Action, spec.App, src), PermanentOK: true, RuntimeOK: true}, nil
}

// DeleteAppRule 删除 ufw 应用配置规则（ufw delete <spec>）。
func (g *Gateway) DeleteAppRule(ctx context.Context, ruleKey string) (DelResult, error) {
	if t, _ := g.detectType(ctx); t != BackendUFW {
		return DelResult{}, ErrNoBackend
	}
	out, errOut, err := g.run(ctx, ufwBin, ufwDeleteArgs(ruleKey)...)
	combined := out + errOut
	if strings.Contains(combined, deleteMissingHint) {
		return DelResult{}, ErrRuleNotFound
	}
	if err != nil {
		return DelResult{}, fmt.Errorf("ufw delete %q: %w: %s", ruleKey, err, strings.TrimSpace(errOut))
	}
	return DelResult{PermanentOK: true, RuntimeOK: true}, nil
}

// GeoRuleLine 解析 geo 富规则行（服务层投影用；ok=false=非 geo 形态）。
func GeoRuleLine(line string) (cc string, ipv6 bool, ok bool) {
	m := geoRuleLineRe.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		return "", false, false
	}
	return strings.ToUpper(m[1]), m[2] != "", true
}
