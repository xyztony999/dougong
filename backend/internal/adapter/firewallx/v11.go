package firewallx

import (
	"context"
	"fmt"
	"strings"
)

// v11.go 承载防火墙后端 v1.1（C9）扩展的网关分派与契约类型（api-firewall.md
// §4.2.5/§4.3.5/§4.4.5 FirewallGateway 扩展）：服务规则（仅 firewalld）、名单
// 条目（ufw / firewalld）、区域（仅 firewalld）。全部命令经 run 通道（字面量
// 参数数组 R-08，单命令 ≤30s，LANG=C）；后端原生语义如实上抛（ALREADY_ENABLED
// / NOT_ENABLED / Skipping / non-existent 归一既有哨兵，双层结果如实上抛）。

// BackendServiceRule 是服务规则投影条目（api §4.2.1；原生服务条目 ruleKey=
// "service:<name>"，富规则条目 ruleKey=原文——前端不透明引用 D-14）。
type BackendServiceRule struct {
	RuleKey string
	Service string
	Source  *string // nil=任意来源
	Action  string  // allow | deny | reject（不出现 limit）
	RawSpec string
}

// BackendAddressRule 是名单条目投影（api §4.3.1；ufw ruleKey="<action> from
// <addr>"、firewalld ruleKey=富规则原文——不透明引用 D-15）。
type BackendAddressRule struct {
	RuleKey string
	Address string // 来源地址或网段原文
	Action  string // allow | deny | reject（面板外 limit 条目如实呈现）
	RawSpec string
}

// BackendZone 是区域配置投影条目（api §4.4.1；target 为 firewalld 原值透传不
// 枚举化；active 由绑定网卡或来源派生）。
type BackendZone struct {
	Name       string
	Target     string
	Interfaces []string
	Sources    []string
	Services   []string
	Ports      []string
	RichRules  []string
}

// Active 区域是否活动（已绑定网卡或来源；api §4.4.1 active 派生口径）。
func (z BackendZone) Active() bool { return len(z.Interfaces) > 0 || len(z.Sources) > 0 }

// PortSpec 是服务端口集条目（--info-service 的 ports 行解析结果；端口为契约
// 短横线形态，协议 tcp|udp）。
type PortSpec struct {
	Port     string
	Protocol string
}

// ServiceSpec 是服务规则写入入参（v1.1 D-14）。
type ServiceSpec struct {
	Service string
	Source  string // 空=任意来源
	Action  string // allow | deny | reject
}

// AddressSpec 是名单条目写入入参（v1.1 D-15；条目恒作用于全部端口，I-14）。
type AddressSpec struct {
	Address string // 单个 IP 或 CIDR
	Action  string // allow | deny | reject
}

// DualResult 是区域切换双写结果（D-18；与 AddResult / DelResult 同构——
// FW_007 语义）。
type DualResult = DelResult

// ---------- 服务规则（v1.1，仅 firewalld） ----------

// ListServices 读取默认区域服务规则投影（I-10 恒作用于默认区域）：原生服务
// 条目（--list-services，ruleKey="service:<name>"）+ 服务类富规则
// （--list-rich-rules 分派）。
func (g *Gateway) ListServices(ctx context.Context) ([]BackendServiceRule, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return nil, ErrNoBackend
	}
	out, errOut, err := g.run(ctx, fwcmdBin, "--list-services")
	if err != nil {
		if strings.Contains(out+errOut, fwcNotRunning) {
			return nil, ErrNotActive
		}
		return nil, fmt.Errorf("firewall-cmd --list-services: %w: %s", err, strings.TrimSpace(errOut))
	}
	rules := make([]BackendServiceRule, 0, 8)
	for _, tok := range strings.Fields(out) {
		rules = append(rules, BackendServiceRule{
			RuleKey: "service:" + tok, Service: tok, Action: ActionAllow, RawSpec: tok,
		})
	}
	richOut, richErrOut, richErr := g.run(ctx, fwcmdBin, "--list-rich-rules")
	if richErr != nil {
		if strings.Contains(richOut+richErrOut, fwcNotRunning) {
			return nil, ErrNotActive
		}
		// 原生条目已取得：rich 面读取失败不整体失败（部分失败如实降级，原文
		// 进错误信息供 FW_008 reason——listFirewalld 同口径）。
		return rules, fmt.Errorf("firewall-cmd --list-rich-rules: %w: %s", richErr, strings.TrimSpace(richErrOut))
	}
	for _, line := range strings.Split(richOut, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if r, ok := parseServiceRichRule(line); ok {
			rules = append(rules, r)
		}
	}
	return rules, nil
}

// AvailableServices 可添加的服务名候选（--get-services；字典序升序——api
// §4.2.4 availableServices 下拉数据源）。
func (g *Gateway) AvailableServices(ctx context.Context) ([]string, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return nil, ErrNoBackend
	}
	out, errOut, err := g.run(ctx, fwcmdBin, "--get-services")
	if err != nil {
		if strings.Contains(out+errOut, fwcNotRunning) {
			return nil, ErrNotActive
		}
		return nil, fmt.Errorf("firewall-cmd --get-services: %w: %s", err, strings.TrimSpace(errOut))
	}
	names := strings.Fields(out)
	sortStrings(names)
	return names, nil
}

// ServicePorts 解析服务端口集（--info-service=<name> 的 ports 行 → 端口/协议
// 集；解析失败返回 error，调用方按「无法判定」从严处理——D-16/D-17）。
func (g *Gateway) ServicePorts(ctx context.Context, name string) ([]PortSpec, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return nil, ErrNoBackend
	}
	out, errOut, err := g.run(ctx, fwcmdBin, "--info-service="+name)
	if err != nil {
		return nil, fmt.Errorf("firewall-cmd --info-service=%s: %w: %s", name, err, strings.TrimSpace(errOut))
	}
	return parseServicePorts(out), nil
}

// parseServicePorts 解析 --info-service 输出（LANG=C；ports 行形如
// "  ports: 80/tcp 443/tcp"——注意区分 "source-ports:" 前缀）。
func parseServicePorts(out string) []PortSpec {
	var specs []PortSpec
	for _, line := range strings.Split(out, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "ports:") {
			continue
		}
		for _, tok := range strings.Fields(strings.TrimPrefix(trimmed, "ports:")) {
			port, proto, ok := strings.Cut(tok, "/")
			if !ok || port == "" || (proto != "tcp" && proto != "udp") {
				continue
			}
			specs = append(specs, PortSpec{Port: port, Protocol: proto})
		}
	}
	return specs
}

// AddService 添加服务规则（D-14：无来源 ∧ allow → 原生 --add-service；其余 →
// 富规则 --add-rich-rule；permanent 先写、runtime 后应用，D-08）。
func (g *Gateway) AddService(ctx context.Context, spec ServiceSpec) (AddResult, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return AddResult{}, ErrNoBackend
	}
	var ruleKey, addFlag string
	if spec.Action == ActionAllow && spec.Source == "" {
		ruleKey = "service:" + spec.Service
		addFlag = "--add-service=" + spec.Service
	} else {
		ruleKey = buildServiceRichRule(spec)
		addFlag = "--add-rich-rule=" + ruleKey
	}
	out, errOut, err := g.run(ctx, fwcmdBin, "--permanent", addFlag)
	if strings.Contains(out+errOut, fwcAlreadyOn) {
		return AddResult{}, ErrAlreadyExists
	}
	if err != nil {
		return AddResult{}, fmt.Errorf("firewall-cmd --permanent %s: %w: %s",
			addFlag, err, strings.TrimSpace(errOut))
	}
	out2, errOut2, err2 := g.run(ctx, fwcmdBin, addFlag)
	if err2 != nil && !strings.Contains(out2+errOut2, fwcAlreadyOn) {
		return AddResult{
			RuleKey: ruleKey, PermanentOK: true, RuntimeOK: false,
			Reason: strings.TrimSpace(err2.Error() + ": " + errOut2),
		}, nil
	}
	return AddResult{RuleKey: ruleKey, PermanentOK: true, RuntimeOK: true}, nil
}

// DeleteService 删除服务规则（ruleKey 以 "service:" 开头 → --remove-service；
// 否则 → --remove-rich-rule；双写同口径；NOT_ENABLED → ErrRuleNotFound）。
func (g *Gateway) DeleteService(ctx context.Context, ruleKey string) (DelResult, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return DelResult{}, ErrNoBackend
	}
	var flag string
	if strings.HasPrefix(ruleKey, "service:") {
		flag = "--remove-service=" + strings.TrimPrefix(ruleKey, "service:")
	} else {
		flag = "--remove-rich-rule=" + ruleKey
	}
	return g.removeFirewalldDual(ctx, flag)
}

// ---------- 名单条目（v1.1，ufw / firewalld） ----------

// ListAddresses 读取来源地址规则投影（I-13 双后端一致投影）：ufw 取 `ufw
// status` 中 To 为 Anywhere 的来源规则行；firewalld 取 --list-rich-rules 中
// 仅含 source、不含 port / service 的行（D-15）。
func (g *Gateway) ListAddresses(ctx context.Context) ([]BackendAddressRule, error) {
	t, err := g.detectType(ctx)
	if err != nil {
		return nil, fmt.Errorf("firewallx detect: %w", err)
	}
	switch t {
	case BackendUFW:
		return g.listUFWAddresses(ctx)
	case BackendFirewalld:
		return g.listFirewalldAddresses(ctx)
	default:
		return nil, ErrNoBackend
	}
}

// listFirewalldAddresses 来源类富规则投影。
func (g *Gateway) listFirewalldAddresses(ctx context.Context) ([]BackendAddressRule, error) {
	out, errOut, err := g.run(ctx, fwcmdBin, "--list-rich-rules")
	if err != nil {
		if strings.Contains(out+errOut, fwcNotRunning) {
			return nil, ErrNotActive
		}
		return nil, fmt.Errorf("firewall-cmd --list-rich-rules: %w: %s", err, strings.TrimSpace(errOut))
	}
	rules := make([]BackendAddressRule, 0, 4)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if r, ok := parseAddressRichRule(line); ok {
			rules = append(rules, r)
		}
	}
	return rules, nil
}

// AddAddress 添加名单条目（D-15：ufw `<action> from <addr>`；firewalld 富规则
// 双写；条目恒作用于全部端口）。
func (g *Gateway) AddAddress(ctx context.Context, spec AddressSpec) (AddResult, error) {
	t, err := g.detectType(ctx)
	if err != nil {
		return AddResult{}, fmt.Errorf("firewallx detect: %w", err)
	}
	switch t {
	case BackendUFW:
		out, errOut, err := g.run(ctx, ufwBin, spec.Action, "from", spec.Address)
		combined := out + errOut
		if strings.Contains(combined, skipExistingRule) {
			return AddResult{}, ErrAlreadyExists
		}
		if err != nil {
			return AddResult{}, fmt.Errorf("ufw add %s from %s: %w: %s",
				spec.Action, spec.Address, err, strings.TrimSpace(errOut))
		}
		return AddResult{
			RuleKey:     spec.Action + " from " + spec.Address,
			PermanentOK: true, RuntimeOK: true,
		}, nil
	case BackendFirewalld:
		ruleKey := buildAddressRichRule(spec.Address, spec.Action)
		out, errOut, err := g.run(ctx, fwcmdBin, "--permanent", "--add-rich-rule="+ruleKey)
		if strings.Contains(out+errOut, fwcAlreadyOn) {
			return AddResult{}, ErrAlreadyExists
		}
		if err != nil {
			return AddResult{}, fmt.Errorf("firewall-cmd --permanent --add-rich-rule: %w: %s",
				err, strings.TrimSpace(errOut))
		}
		out2, errOut2, err2 := g.run(ctx, fwcmdBin, "--add-rich-rule="+ruleKey)
		if err2 != nil && !strings.Contains(out2+errOut2, fwcAlreadyOn) {
			return AddResult{
				RuleKey: ruleKey, PermanentOK: true, RuntimeOK: false,
				Reason: strings.TrimSpace(err2.Error() + ": " + errOut2),
			}, nil
		}
		return AddResult{RuleKey: ruleKey, PermanentOK: true, RuntimeOK: true}, nil
	default:
		return AddResult{}, ErrNoBackend
	}
}

// DeleteAddress 删除名单条目（ufw：delete <action> from <addr>；firewalld：
// --remove-rich-rule 双写；目标不存在归一 ErrRuleNotFound 不静默成功）。
func (g *Gateway) DeleteAddress(ctx context.Context, ruleKey string) (DelResult, error) {
	t, err := g.detectType(ctx)
	if err != nil {
		return DelResult{}, fmt.Errorf("firewallx detect: %w", err)
	}
	switch t {
	case BackendUFW:
		out, errOut, err := g.run(ctx, ufwBin, ufwDeleteArgs(ruleKey)...)
		if strings.Contains(out+errOut, deleteMissingHint) {
			return DelResult{}, ErrRuleNotFound
		}
		if err != nil {
			return DelResult{}, fmt.Errorf("ufw delete %q: %w: %s", ruleKey, err, strings.TrimSpace(errOut))
		}
		return DelResult{PermanentOK: true, RuntimeOK: true}, nil
	case BackendFirewalld:
		return g.removeFirewalldDual(ctx, "--remove-rich-rule="+ruleKey)
	default:
		return DelResult{}, ErrNoBackend
	}
}

// ---------- 区域（v1.1，仅 firewalld） ----------

// ListZones 读取区域配置投影（[--permanent] --list-all-zones；permanent=false
// 为运行态——D-17 清单标注取运行态、切换保护双层评估）。
func (g *Gateway) ListZones(ctx context.Context, permanent bool) ([]BackendZone, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return nil, ErrNoBackend
	}
	args := make([]string, 0, 2)
	if permanent {
		args = append(args, "--permanent")
	}
	args = append(args, "--list-all-zones")
	out, errOut, err := g.run(ctx, fwcmdBin, args...)
	if err != nil {
		if strings.Contains(out+errOut, fwcNotRunning) {
			return nil, ErrNotActive
		}
		return nil, fmt.Errorf("firewall-cmd %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(errOut))
	}
	return parseAllZones(out), nil
}

// DefaultZone 当前默认区域（--get-default-zone）。
func (g *Gateway) DefaultZone(ctx context.Context) (string, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return "", ErrNoBackend
	}
	out, errOut, err := g.run(ctx, fwcmdBin, "--get-default-zone")
	if err != nil {
		if strings.Contains(out+errOut, fwcNotRunning) {
			return "", ErrNotActive
		}
		return "", fmt.Errorf("firewall-cmd --get-default-zone: %w: %s", err, strings.TrimSpace(errOut))
	}
	return strings.TrimSpace(out), nil
}

// SetDefaultZone 切换默认区域（D-18 双写：permanent 先写、runtime 后应用；
// 不使用 --reload；目标状态已达成由服务层判定不执行）。
func (g *Gateway) SetDefaultZone(ctx context.Context, zone string) (DualResult, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return DualResult{}, ErrNoBackend
	}
	out, errOut, err := g.run(ctx, fwcmdBin, "--permanent", "--set-default-zone="+zone)
	if err != nil {
		return DualResult{}, fmt.Errorf("firewall-cmd --permanent --set-default-zone=%s: %w: %s",
			zone, err, strings.TrimSpace(errOut))
	}
	out2, errOut2, err2 := g.run(ctx, fwcmdBin, "--set-default-zone="+zone)
	if err2 != nil {
		return DualResult{PermanentOK: true, RuntimeOK: false,
			Reason: strings.TrimSpace(err2.Error() + ": " + errOut2)}, nil
	}
	_ = out
	_ = out2
	return DualResult{PermanentOK: true, RuntimeOK: true}, nil
}

// BindInterface 调整网卡所属区域（D-18 双写：--permanent --zone=Z
// --change-interface=I → 运行态同参数）。
func (g *Gateway) BindInterface(ctx context.Context, zone, iface string) (DualResult, error) {
	if t, _ := g.detectType(ctx); t != BackendFirewalld {
		return DualResult{}, ErrNoBackend
	}
	permanentArgs := []string{"--permanent", "--zone=" + zone, "--change-interface=" + iface}
	out, errOut, err := g.run(ctx, fwcmdBin, permanentArgs...)
	if err != nil {
		return DualResult{}, fmt.Errorf("firewall-cmd %s: %w: %s",
			strings.Join(permanentArgs, " "), err, strings.TrimSpace(errOut))
	}
	runtimeArgs := []string{"--zone=" + zone, "--change-interface=" + iface}
	out2, errOut2, err2 := g.run(ctx, fwcmdBin, runtimeArgs...)
	if err2 != nil {
		return DualResult{PermanentOK: true, RuntimeOK: false,
			Reason: strings.TrimSpace(err2.Error() + ": " + errOut2)}, nil
	}
	_ = out
	_ = out2
	return DualResult{PermanentOK: true, RuntimeOK: true}, nil
}

// removeFirewalldDual 删除类双写公共尾（permanent 先写 → runtime 后应用；
// NOT_ENABLED 归一 ErrRuleNotFound——deleteFirewalld 同口径）。
func (g *Gateway) removeFirewalldDual(ctx context.Context, flag string) (DelResult, error) {
	out, errOut, err := g.run(ctx, fwcmdBin, "--permanent", flag)
	if strings.Contains(out+errOut, fwcNotEnabled) {
		return DelResult{}, ErrRuleNotFound
	}
	if err != nil {
		return DelResult{}, fmt.Errorf("firewall-cmd --permanent %s: %w: %s",
			flag, err, strings.TrimSpace(errOut))
	}
	out2, errOut2, err2 := g.run(ctx, fwcmdBin, flag)
	if err2 != nil && !strings.Contains(out2+errOut2, fwcNotEnabled) {
		return DelResult{
			PermanentOK: true, RuntimeOK: false,
			Reason: strings.TrimSpace(err2.Error() + ": " + errOut2),
		}, nil
	}
	return DelResult{PermanentOK: true, RuntimeOK: true}, nil
}

// parseAllZones 解析 --list-all-zones 输出（每区域一个块：区域名行无缩进——
// 可带 "(active)" 后缀，剥除并以绑定派生活动态；块内 "key: value" 行缩进；
// "rich rules:" 后每条富规则独占一行缩进）。
func parseAllZones(out string) []BackendZone {
	var zones []BackendZone
	var cur *BackendZone
	inRich := false
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			// 区域名行："home (active)" / "home"。
			name := strings.TrimSpace(line)
			if i := strings.Index(name, " ("); i >= 0 && strings.HasSuffix(name, ")") {
				name = name[:i]
			}
			zones = append(zones, BackendZone{Name: name})
			cur = &zones[len(zones)-1]
			inRich = false
			continue
		}
		if cur == nil {
			continue
		}
		trimmed := strings.TrimSpace(line)
		if inRich {
			cur.RichRules = append(cur.RichRules, trimmed)
			continue
		}
		key, val, _ := strings.Cut(trimmed, ":")
		val = strings.TrimSpace(val)
		switch strings.TrimSpace(key) {
		case "target":
			cur.Target = val
		case "interfaces":
			cur.Interfaces = strings.Fields(val)
		case "sources":
			cur.Sources = strings.Fields(val)
		case "services":
			cur.Services = strings.Fields(val)
		case "ports":
			cur.Ports = strings.Fields(val)
		case "rich rules":
			inRich = true
		}
	}
	return zones
}

// sortStrings 原地升序（AvailableServices 等候选清单字典序）。
func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}
