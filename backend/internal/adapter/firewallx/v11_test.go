package firewallx

import (
	"strings"
	"testing"
)

// v11_test.go 是 v1.1（C9）扩展的解析器测试（firewalld 富规则三分派 / 服务
// 端口集 / 区域块 / ufw 来源行 / D-13 动词映射）。后端命令执行依赖真实
// firewall-cmd / ufw（Linux 实机），本层只覆盖确定性解析与拼装。

// TestRichFieldsDispatch 富规则三分派：端口类 / 服务类 / 来源类互斥投影。
func TestRichFieldsDispatch(t *testing.T) {
	portLine := `rule family="ipv4" source address="10.0.0.0/8" port port="80" protocol="tcp" accept`
	svcLine := `rule family="ipv4" source address="10.0.0.0/8" service name="http" drop`
	addrLine := `rule family="ipv6" source address="2001:db8::/32" reject`
	// 端口类只进端口投影。
	if r, ok := parseRichRule(portLine); !ok || r.Action != "allow" || r.Port != "80" {
		t.Fatalf("parseRichRule(port) = %+v ok=%v", r, ok)
	}
	if r, ok := parseRichRule(svcLine); ok {
		t.Fatalf("服务类富规则不应进端口投影: %+v", r)
	}
	// 服务类只进服务投影（deny→drop 映射回 deny）。
	if r, ok := parseServiceRichRule(svcLine); !ok || r.Service != "http" ||
		r.Action != ActionDeny || r.Source == nil || *r.Source != "10.0.0.0/8" {
		t.Fatalf("parseServiceRichRule = %+v ok=%v", r, ok)
	}
	if r, ok := parseServiceRichRule(portLine); ok {
		t.Fatalf("端口类富规则不应进服务投影: %+v", r)
	}
	// 来源类只进名单投影（reject 原样；family ipv6 由地址解析）。
	if r, ok := parseAddressRichRule(addrLine); !ok || r.Address != "2001:db8::/32" ||
		r.Action != ActionReject {
		t.Fatalf("parseAddressRichRule = %+v ok=%v", r, ok)
	}
	if r, ok := parseAddressRichRule(portLine); ok {
		t.Fatalf("端口类富规则不应进名单投影: %+v", r)
	}
	if r, ok := parseAddressRichRule(svcLine); ok {
		t.Fatalf("服务类富规则不应进名单投影: %+v", r)
	}
	// 高级形态（log / mark）整行跳过。
	if _, ok := parseRichFields(`rule family="ipv4" source address="1.2.3.4" log prefix="x"`); ok {
		t.Fatal("log 形态应跳过（动作词不在白名单）")
	}
}

// TestVerbMapping D-13 动词映射：allow→accept / deny→drop / reject→reject。
func TestVerbMapping(t *testing.T) {
	cases := map[string]string{ActionAllow: "accept", ActionDeny: "drop", ActionReject: "reject"}
	for action, verb := range cases {
		if got := actionToVerb(action); got != verb {
			t.Fatalf("actionToVerb(%s) = %s, want %s", action, got, verb)
		}
		if got := verbToAction(verb); got != action {
			t.Fatalf("verbToAction(%s) = %s, want %s", verb, got, action)
		}
	}
}

// TestBuildPortRichRuleDeny deny 端口规则经富规则表达（drop 动词 + 来源可缺省）。
func TestBuildPortRichRuleDeny(t *testing.T) {
	got := buildPortRichRule(RuleSpec{Port: "8080", Protocol: "tcp", Action: ActionDeny,
		Source: "192.168.1.0/24"})
	want := `rule family="ipv4" source address="192.168.1.0/24" port port="8080" protocol="tcp" drop`
	if got != want {
		t.Fatalf("buildPortRichRule deny = %q, want %q", got, want)
	}
}

// TestBuildServiceRichRule 服务规则模板（带/不带来源）。
func TestBuildServiceRichRule(t *testing.T) {
	withSrc := buildServiceRichRule(ServiceSpec{Service: "http", Source: "10.0.0.0/8", Action: ActionReject})
	want := `rule family="ipv4" source address="10.0.0.0/8" service name="http" reject`
	if withSrc != want {
		t.Fatalf("service rich = %q, want %q", withSrc, want)
	}
	noSrc := buildServiceRichRule(ServiceSpec{Service: "ssh", Action: ActionDeny})
	wantNo := `rule service name="ssh" drop`
	if noSrc != wantNo {
		t.Fatalf("service rich no-src = %q, want %q", noSrc, wantNo)
	}
}

// TestBuildAddressRichRule 名单条目模板（仅 source + 动作——作用于全部端口）。
func TestBuildAddressRichRule(t *testing.T) {
	got := buildAddressRichRule("203.0.113.9", ActionAllow)
	want := `rule family="ipv4" source address="203.0.113.9" accept`
	if got != want {
		t.Fatalf("address rich = %q, want %q", got, want)
	}
	if !strings.HasPrefix(buildAddressRichRule("fd00::5", ActionDeny), `rule family="ipv6"`) {
		t.Fatal("IPv6 地址应推导 family=ipv6")
	}
}

// TestParseServicePorts --info-service 的 ports 行解析（区分 source-ports）。
func TestParseServicePorts(t *testing.T) {
	out := "http\n" +
		"------\n" +
		"  ports: 80/tcp 8080-8090/tcp\n" +
		"  protocols: \n" +
		"  source-ports: \n" +
		"  modules: \n" +
		"  destination: \n"
	specs := parseServicePorts(out)
	if len(specs) != 2 || specs[0].Port != "80" || specs[0].Protocol != "tcp" ||
		specs[1].Port != "8080-8090" {
		t.Fatalf("parseServicePorts = %+v", specs)
	}
	if specs := parseServicePorts("  ports: \n"); len(specs) != 0 {
		t.Fatalf("空 ports = %+v", specs)
	}
}

// TestParseAllZones --list-all-zones 块解析（区域名/active 后缀/target/列表
// 字段/rich rules 逐行）。
func TestParseAllZones(t *testing.T) {
	out := `block
  target: %%REJECT%%
  icmp-block-inversion: no
  interfaces: 
  sources: 
  services: 
  ports: 
  protocols: 
  forward: no
  masquerade: no
  forward-ports: 
  source-ports: 
  icmp-blocks: 
  rich rules: 

home (active)
  target: default
  interfaces: eth0
  sources: 192.168.1.0/24
  services: ssh http
  ports: 8080/tcp
  rich rules:
    rule family="ipv4" source address="10.0.0.0/8" accept
`
	zones := parseAllZones(out)
	if len(zones) != 2 {
		t.Fatalf("zones = %d, want 2", len(zones))
	}
	if zones[0].Name != "block" || zones[0].Target != "%%REJECT%%" || zones[0].Active() {
		t.Fatalf("block = %+v", zones[0])
	}
	home := zones[1]
	if home.Name != "home" || !home.Active() || home.Target != "default" {
		t.Fatalf("home = %+v", home)
	}
	if len(home.Interfaces) != 1 || home.Interfaces[0] != "eth0" {
		t.Fatalf("interfaces = %v", home.Interfaces)
	}
	if len(home.Sources) != 1 || home.Sources[0] != "192.168.1.0/24" {
		t.Fatalf("sources = %v", home.Sources)
	}
	if len(home.Services) != 2 || home.Services[0] != "ssh" || home.Services[1] != "http" {
		t.Fatalf("services = %v", home.Services)
	}
	if len(home.Ports) != 1 || home.Ports[0] != "8080/tcp" {
		t.Fatalf("ports = %v", home.Ports)
	}
	if len(home.RichRules) != 1 ||
		home.RichRules[0] != `rule family="ipv4" source address="10.0.0.0/8" accept` {
		t.Fatalf("richRules = %v", home.RichRules)
	}
}

// TestParseUFWAddressRules ufw 来源行解析（To=Anywhere；v6 复制行去重；
// From=Anywhere 不投影；OUT/接口绑定不投影）。
func TestParseUFWAddressRules(t *testing.T) {
	out := `Status: active

To                         Action      From
--                         ------      ----
22/tcp                     ALLOW IN    Anywhere
Anywhere                   ALLOW IN    192.168.1.5
Anywhere                   DENY IN     203.0.113.9
Anywhere (v6)              ALLOW IN    fd42::5
Anywhere                   REJECT IN   Anywhere
Anywhere                   ALLOW OUT   10.0.0.5
Anywhere on eth0           ALLOW IN    10.0.0.6
`
	rules := parseUFWAddressRules(out)
	got := map[string]string{}
	for _, r := range rules {
		got[r.RuleKey] = r.Action
	}
	want := map[string]string{
		"allow from 192.168.1.5": "allow",
		"deny from 203.0.113.9":  "deny",
		"allow from fd42::5":     "allow",
	}
	if len(got) != len(want) {
		t.Fatalf("rules = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("ruleKey %q = %q, want %q", k, got[k], v)
		}
	}
}
