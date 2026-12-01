package firewallx

import (
	"fmt"
	"strings"
)

// rich.go 承载 firewalld 富规则的共享解析与拼装（v1.1 D-13/D-14/D-15）：
// 清单解析（端口类 / 服务类 / 来源类三分派）与写侧模板（服务端拼装、字段经
// 校验后作为独立参数元素 --add-rich-rule=<rule> 传入，不拼接任何未经校验的
// 用户输入——R-08）。

// 富规则动作词（firewalld 原生）与投影动作（firewall_rule_action）互转：
// allow→accept / deny→drop / reject→reject（D-13 动词映射；limit 不支持——
// FW_004 由服务层动作支持面前置）。
const (
	richVerbAccept = "accept"
	richVerbDrop   = "drop"
	richVerbReject = "reject"
)

// actionToVerb 投影动作 → 富规则动词。
func actionToVerb(action string) string {
	switch action {
	case ActionDeny:
		return richVerbDrop
	case ActionReject:
		return richVerbReject
	default:
		return richVerbAccept // allow（支持面前置后仅 allow/deny/reject 可达）
	}
}

// verbToAction 富规则动词 → 投影动作（清单解析）。
func verbToAction(verb string) string {
	switch verb {
	case richVerbDrop:
		return ActionDeny
	case richVerbReject:
		return ActionReject
	default:
		return ActionAllow
	}
}

// richFields 是单条富规则的结构化解析结果（原始行保留为 raw——ruleKey 与
// 删除入参恒为原文，D-03）。
type richFields struct {
	family  string // ipv4 | ipv6（缺省=未显式声明）
	address string // source address（空=无来源限定）
	port    string // port port="80" 的端口形（"80" / "8080-8090"）
	proto   string // tcp | udp
	service string // service name="http" 的服务名
	verb    string // accept | drop | reject（末词元；解析失败为空）
	raw     string // 原文
}

// parseRichFields 解析单条富规则（面板关心的四类元素：family/source/port/
// service 与动作词；log/limit/forward/mark 等高级形态动作词不在白名单、
// 整行跳过不投影——与 v1.0 parseRichRule「不可忠实解析不投影」同判）。
func parseRichFields(line string) (richFields, bool) {
	f := richFields{raw: line}
	fields := strings.Fields(line)
	if len(fields) == 0 || fields[0] != "rule" {
		return f, false
	}
	switch fields[len(fields)-1] {
	case richVerbAccept, richVerbDrop, richVerbReject:
		f.verb = fields[len(fields)-1]
	default:
		return f, false
	}
	f.family = quotedValue(line, "family=")
	f.address = quotedValue(line, "address=")
	f.port = quotedValue(line, "port=")
	f.proto = quotedValue(line, "protocol=")
	f.service = quotedValue(line, "name=")
	return f, true
}

// familyOf 地址族推导（富规则 family 缺省时按地址文本含冒号判 ipv6；v1.0
// buildRichRule 同口径）。
func familyOf(addr string) string {
	if strings.Contains(addr, ":") {
		return "ipv6"
	}
	return "ipv4"
}

// buildPortRichRule 组装来源限制端口规则的富规则串（v1.1 D-13：动词按动作
// 映射——allow→accept / deny→drop / reject→reject）。
func buildPortRichRule(spec RuleSpec) string {
	return fmt.Sprintf("rule family=%q source address=%q port port=%q protocol=%q %s",
		familyOf(spec.Source), spec.Source, spec.Port, spec.Protocol, actionToVerb(spec.Action))
}

// buildServiceRichRule 组装服务规则的富规则串（v1.1 D-14：服务名 + 可选来源
// + 动作词）。
func buildServiceRichRule(spec ServiceSpec) string {
	family := ""
	if spec.Source != "" {
		family = fmt.Sprintf("family=%q ", familyOf(spec.Source))
	}
	source := ""
	if spec.Source != "" {
		source = fmt.Sprintf("source address=%q ", spec.Source)
	}
	return fmt.Sprintf("rule %s%sservice name=%q %s", family, source, spec.Service, actionToVerb(spec.Action))
}

// buildAddressRichRule 组装名单条目的富规则串（v1.1 D-15：仅 source + 动作词
// ——作用于全部端口）。
func buildAddressRichRule(addr, action string) string {
	return fmt.Sprintf("rule family=%q source address=%q %s", familyOf(addr), addr, actionToVerb(action))
}

// parseRichRule 解析单条富规则为端口级规则投影（v1.0 口径保持：仅 port 类
// 富规则进入端口级投影；服务类 / 来源类由 v1.1 各自清单分派，A-W8）。
func parseRichRule(line string) (BackendRule, bool) {
	f, ok := parseRichFields(line)
	if !ok {
		return BackendRule{RuleKey: line, RawSpec: line}, false
	}
	if f.port == "" || (f.proto != "tcp" && f.proto != "udp") {
		return BackendRule{RuleKey: line, RawSpec: line}, false
	}
	r := BackendRule{
		RuleKey:  line,
		Port:     f.port,
		Protocol: f.proto,
		Action:   verbToAction(f.verb),
		RawSpec:  line,
	}
	if f.address != "" {
		addr := f.address
		r.Source = &addr
	}
	return r, true
}

// parseServiceRichRule 服务类富规则 → 服务规则投影条目（ruleKey=原文）。
func parseServiceRichRule(line string) (BackendServiceRule, bool) {
	f, ok := parseRichFields(line)
	if !ok || f.service == "" {
		return BackendServiceRule{}, false
	}
	r := BackendServiceRule{
		RuleKey: line, Service: f.service, Action: verbToAction(f.verb), RawSpec: line,
	}
	if f.address != "" {
		addr := f.address
		r.Source = &addr
	}
	return r, true
}

// parseAddressRichRule 来源类富规则 → 名单条目投影（仅含 source、不含 port /
// service / forward 等其他元素的行，D-15）。
func parseAddressRichRule(line string) (BackendAddressRule, bool) {
	f, ok := parseRichFields(line)
	if !ok || f.address == "" || f.port != "" || f.service != "" {
		return BackendAddressRule{}, false
	}
	return BackendAddressRule{
		RuleKey: line, Address: f.address, Action: verbToAction(f.verb), RawSpec: line,
	}, true
}

// RichRulePortShape 提取富规则的端口/协议/动作词三元组（v1.1 服务层放行判定
// D-17 消费——区域富规则原文里的「放行类端口富规则」识别；ok=false=动作词不
// 在 accept/drop/reject 白名单内〔log/limit/mark 等高级形态〕）。
func RichRulePortShape(line string) (port, proto, verb string, ok bool) {
	f, parsed := parseRichFields(line)
	if !parsed {
		return "", "", "", false
	}
	return f.port, f.proto, f.verb, true
}

// quotedValue 提取 `key="value"` 形态的引号值（首个匹配；rich rule 中
// `port port="80"` 的子串 `port="` 唯一命中第二个词元）。
func quotedValue(s, key string) string {
	i := strings.Index(s, key+"\"")
	if i < 0 {
		return ""
	}
	rest := s[i+len(key)+1:]
	if j := strings.IndexByte(rest, '"'); j >= 0 {
		return rest[:j]
	}
	return ""
}
