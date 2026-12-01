package firewallx

import (
	"context"
	"fmt"
	"strings"
)

// firewalld 输出/语义标记（LANG=C 确定性文案）。
const (
	fwcStateRunning = "running"
	fwcNotRunning   = "not running"
	fwcAlreadyOn    = "ALREADY_ENABLED"
	fwcNotEnabled   = "NOT_ENABLED"
	fwcActionAllow  = ActionAllow // firewalld 端口原生条目恒为放行（--list-ports）
)

// detectFirewalld 探测 firewalld：--version 取版本、--state 取运行状态；
// 读取失败不报错（结论仍返回，D-01/I-01；--state 非 0 退出=not running）。
func (g *Gateway) detectFirewalld(ctx context.Context) (BackendInfo, error) {
	info := BackendInfo{Type: BackendFirewalld}
	if out, _, err := g.run(ctx, fwcmdBin, "--version"); err == nil {
		if fields := strings.Fields(strings.TrimSpace(out)); len(fields) > 0 {
			v := fields[0]
			info.Version = &v
		}
	}
	if out, _, err := g.run(ctx, fwcmdBin, "--state"); err == nil {
		info.Active = strings.TrimSpace(out) == fwcStateRunning
	}
	return info, nil
}

// listFirewalld 读取 firewalld 端口级规则投影：--list-ports（端口规则，
// runtime 实况——面板写侧恒双写，runtime 即生效面）+ --list-rich-rules
// （来源限制规则，A-W7）；服务类规则（--list-services）非端口级不进投影
// （A-W8）。
func (g *Gateway) listFirewalld(ctx context.Context) ([]BackendRule, error) {
	out, errOut, err := g.run(ctx, fwcmdBin, "--list-ports")
	if err != nil {
		combined := out + errOut
		if strings.Contains(combined, fwcNotRunning) {
			return nil, ErrNotActive
		}
		return nil, fmt.Errorf("firewall-cmd --list-ports: %w: %s", err, strings.TrimSpace(errOut))
	}
	rules := parsePortTokens(out)
	richOut, richErrOut, richErr := g.run(ctx, fwcmdBin, "--list-rich-rules")
	if richErr != nil {
		combined := richOut + richErrOut
		if strings.Contains(combined, fwcNotRunning) {
			return nil, ErrNotActive
		}
		// 端口规则已取得：rich 面读取失败不整体失败（部分失败如实降级，
		// 端口级主投影可用；原文进错误信息供 FW_008 reason）。
		return rules, fmt.Errorf("firewall-cmd --list-rich-rules: %w: %s", richErr, strings.TrimSpace(richErrOut))
	}
	return append(rules, parseRichRules(richOut)...), nil
}

// parsePortTokens 解析 --list-ports 输出（空白分隔端口串，如
// "80/tcp 53/udp 8080-8090/tcp"）→ 端口规则投影（action 恒 allow，
// firewalld 端口规则无来源维度）。
func parsePortTokens(out string) []BackendRule {
	var rules []BackendRule
	for _, tok := range strings.Fields(out) {
		port, proto, ok := strings.Cut(tok, "/")
		if !ok || port == "" || (proto != "tcp" && proto != "udp") {
			continue
		}
		rules = append(rules, BackendRule{
			RuleKey:  tok, // D-03：firewalld 端口串即原生定位串
			Port:     port,
			Protocol: proto,
			Action:   fwcActionAllow,
			RawSpec:  tok,
		})
	}
	return rules
}

// parseRichRules 解析 --list-rich-rules 输出（每行一条原生 rich rule）。
func parseRichRules(out string) []BackendRule {
	var rules []BackendRule
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if r, ok := parseRichRule(line); ok {
			rules = append(rules, r)
		}
	}
	return rules
}

// parseRichRule / quotedValue / buildRichRule / parseRichFields 迁至 rich.go
//（v1.1 起端口类 / 服务类 / 来源类富规则共享同一解析与拼装——D-13/D-14/D-15）。

// buildRichRule 组装来源限制规则的原生 rich rule 串（A-W7：--add-port 无
// source 入参，来源维度走原生 rich rule；family 按 CIDR 地址族推导；动词按
// 动作映射——v1.1 D-13）。
func buildRichRule(spec RuleSpec) string {
	return buildPortRichRule(spec)
}

// addFirewalld D-08 双写两步：permanent 先写（--permanent --add-port=/
// --add-rich-rule=）→ runtime 后应用（无 --permanent）两条独立命令。
// permanent 成功 + runtime 失败 → PermanentOK=true/RuntimeOK=false（不回滚
// permanent——写入是用户意图，重启后仍生效；service→FW_007）；
// ALREADY_ENABLED（permanent 层）→ ErrAlreadyExists；runtime 层
// ALREADY_ENABLED 视为已达成（runtime 已开放）。
//
// v1.1 D-13 动作面扩展：allow ∧ 无来源 → 原生 --add-port（不变）；其余
// （allow ∧ 有来源〔v1.0 既有〕、deny、reject，含带来源）→ 富规则，动作映射
// allow→accept / deny→drop / reject→reject；limit 不支持（FW_004 服务层前置）。
func (g *Gateway) addFirewalld(ctx context.Context, spec RuleSpec) (AddResult, error) {
	var ruleKey, addFlag string
	if spec.Action == ActionAllow && spec.Source == "" {
		ruleKey = spec.Port + "/" + spec.Protocol
		addFlag = "--add-port=" + ruleKey
	} else {
		ruleKey = buildPortRichRule(spec)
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

// deleteFirewalld D-08 双写同口径：permanent --remove-port=/--remove-rich-rule=
// → runtime 同参数；NOT_ENABLED（permanent 层）→ ErrRuleNotFound；
// runtime 失败 → 双层结果（service→FW_007）。
func (g *Gateway) deleteFirewalld(ctx context.Context, ruleKey string) (DelResult, error) {
	var flag string
	if strings.ContainsAny(ruleKey, " \t") {
		flag = "--remove-rich-rule=" + ruleKey // 含空白=rich rule 原文（A-W7）
	} else {
		flag = "--remove-port=" + ruleKey
	}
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
