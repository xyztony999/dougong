package firewallx

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// v12_test.go 覆盖防火墙后端 v1.2 扩展解析与命令拼装（D-22~D-29）：
// 全部经 NewWithRunner 注入命令通道，零实机依赖。

type fwCall struct {
	name string
	args []string
}

type fwRunner struct {
	backend string
	calls   []fwCall
	resp    func(name string, args []string) (string, string, error)
}

func (r *fwRunner) look(name string) (string, error) {
	if name == r.backend || (r.backend == "firewalld" && name == "firewall-cmd") || (r.backend == "ufw" && name == "ufw") {
		return "/usr/bin/" + name, nil
	}
	return "", errors.New("not found")
}

func (r *fwRunner) run(_ context.Context, name string, args ...string) (string, string, error) {
	r.calls = append(r.calls, fwCall{name: name, args: append([]string(nil), args...)})
	if r.resp != nil {
		return r.resp(name, args)
	}
	return "", "", nil
}

func newFwGateway(backend string, resp func(string, []string) (string, string, error)) (*Gateway, *fwRunner) {
	r := &fwRunner{backend: backend, resp: resp}
	return NewWithRunner(r.look, r.run), r
}

func TestForwardPortParseAndDualWrite(t *testing.T) {
	rules := parseForwardPorts("port=8080:proto=tcp:toport=80:toaddr=203.0.113.10\nport=8443-8450:proto=udp:toport=53\n")
	if len(rules) != 2 || rules[0].SourcePort != "8080" || rules[0].Protocol != "tcp" ||
		rules[0].ToPort != "80" || rules[0].ToAddr == nil || *rules[0].ToAddr != "203.0.113.10" ||
		rules[1].SourcePort != "8443-8450" || rules[1].ToAddr != nil {
		t.Fatalf("forward parse = %+v", rules)
	}
	if got := buildForwardSpec(ForwardSpec{Port: "8080", Protocol: "tcp", ToPort: "80", ToAddr: "203.0.113.10"}); got != "port=8080:proto=tcp:toport=80:toaddr=203.0.113.10" {
		t.Fatalf("spec = %s", got)
	}
	gw, r := newFwGateway("firewalld", func(_ string, args []string) (string, string, error) {
		return "", "", nil
	})
	res, err := gw.AddForwardPort(context.Background(), ForwardSpec{Port: "8080", Protocol: "tcp", ToPort: "80"})
	if err != nil || !res.PermanentOK || !res.RuntimeOK || res.RuleKey != "port=8080:proto=tcp:toport=80" {
		t.Fatalf("add = %+v err=%v", res, err)
	}
	if len(r.calls) != 2 || strings.Join(r.calls[0].args, " ") != "--permanent --add-forward-port=port=8080:proto=tcp:toport=80" ||
		strings.Join(r.calls[1].args, " ") != "--add-forward-port=port=8080:proto=tcp:toport=80" {
		t.Fatalf("calls = %+v", r.calls)
	}
	// runtime 失败 → 双层结果；重复 → ErrAlreadyExists。
	gw2, _ := newFwGateway("firewalld", func(_ string, args []string) (string, string, error) {
		if len(args) == 1 {
			return "", "boom", errors.New("exit 1")
		}
		return "", "", nil
	})
	res, err = gw2.AddForwardPort(context.Background(), ForwardSpec{Port: "8080", Protocol: "tcp", ToPort: "80"})
	if err != nil || !res.PermanentOK || res.RuntimeOK {
		t.Fatalf("partial add = %+v err=%v", res, err)
	}
	gw3, _ := newFwGateway("firewalld", func(_ string, _ []string) (string, string, error) {
		return "Error: ALREADY_ENABLED", "", errors.New("exit 1")
	})
	if _, err := gw3.AddForwardPort(context.Background(), ForwardSpec{Port: "8080", Protocol: "tcp", ToPort: "80"}); !errors.Is(err, ErrAlreadyExists) {
		t.Fatalf("want ErrAlreadyExists, got %v", err)
	}
}

func TestMasqueradeAndIcmp(t *testing.T) {
	gw, r := newFwGateway("firewalld", func(_ string, args []string) (string, string, error) {
		switch args[0] {
		case "--query-masquerade":
			return "yes\n", "", nil
		case "--list-icmp-blocks":
			return "echo-request\n", "", nil
		case "--get-icmptypes":
			return "echo-request\ntimestamp-request\n", "", nil
		}
		return "", "", nil
	})
	on, err := gw.QueryMasquerade(context.Background())
	if err != nil || !on {
		t.Fatalf("query masq = %v err=%v", on, err)
	}
	res, err := gw.SetMasquerade(context.Background(), true)
	if err != nil || !res.PermanentOK || !res.RuntimeOK {
		t.Fatalf("set masq = %+v err=%v", res, err)
	}
	blocks, err := gw.ListIcmpBlocks(context.Background())
	if err != nil || len(blocks) != 1 || blocks[0] != "echo-request" {
		t.Fatalf("icmp blocks = %v err=%v", blocks, err)
	}
	types, err := gw.AvailableIcmpTypes(context.Background())
	if err != nil || len(types) != 2 || types[0] != "echo-request" || types[1] != "timestamp-request" {
		t.Fatalf("icmp types = %v err=%v", types, err)
	}
	add, err := gw.AddIcmpBlock(context.Background(), "echo-request")
	if err != nil || add.RuleKey != "icmp:echo-request" {
		t.Fatalf("add icmp = %+v err=%v", add, err)
	}
	if len(r.calls) == 0 {
		t.Fatal("no calls recorded")
	}
}

func TestOutboundParsersAndWrites(t *testing.T) {
	ufwSample := `Status: active

To                         Action      From
--                         ------      ----
443/tcp                    ALLOW OUT   Anywhere
203.0.113.0/24 53/udp      DENY OUT    Anywhere
8080/tcp                   ALLOW IN    Anywhere
OpenSSH                    ALLOW IN    Anywhere
`
	out := parseUFWOutboundRules(ufwSample)
	if len(out) != 2 {
		t.Fatalf("ufw outbound = %+v", out)
	}
	if out[0].Port != "443" || out[0].Action != "allow" || out[0].Destination != nil ||
		out[1].Port != "53" || out[1].Protocol != "udp" || out[1].Action != "deny" ||
		out[1].Destination == nil || *out[1].Destination != "203.0.113.0/24" {
		t.Fatalf("ufw outbound detail = %+v", out)
	}
	uv := parseUFWStatus(ufwSample)
	if len(uv) != 1 || uv[0].Port != "8080" {
		t.Fatalf("parseUFWStatus should skip app profile rows: %+v", uv)
	}

	gw, r := newFwGateway("ufw", func(string, []string) (string, string, error) { return "", "", nil })
	res, err := gw.AddOutboundRule(context.Background(), OutboundSpec{
		Port: "443", Protocol: "tcp", Destination: "203.0.113.0/24", Action: "allow",
	})
	if err != nil || res.RuleKey != "allow out to 203.0.113.0/24 443/tcp" {
		t.Fatalf("ufw add outbound = %+v err=%v", res, err)
	}
	if got := strings.Join(r.calls[0].args, " "); got != "allow out to 203.0.113.0/24 443/tcp" {
		t.Fatalf("ufw args = %s", got)
	}

	fwSample := `ipv4 filter OUTPUT 0 -p tcp --dport 443 -j ACCEPT
ipv4 filter OUTPUT 0 -d 203.0.113.0/24 -p udp --dport 53 -j DROP
ipv6 filter OUTPUT 0 -p tcp --dport 80 -j REJECT
ipv4 filter INPUT 0 -p tcp --dport 22 -j ACCEPT
ipv4 filter OUTPUT 1 -p tcp --dport 443 -j ACCEPT
ipv4 filter OUTPUT 0 -j ACCEPT
`
	fwo := parseFirewalldOutboundRules(fwSample)
	if len(fwo) != 3 {
		t.Fatalf("firewalld outbound = %+v", fwo)
	}
	if fwo[0].Port != "443" || fwo[0].Action != "allow" || fwo[1].Action != "deny" ||
		fwo[1].Destination == nil || *fwo[1].Destination != "203.0.113.0/24" || fwo[2].Action != "reject" {
		t.Fatalf("firewalld outbound detail = %+v", fwo)
	}
	fg, fr := newFwGateway("firewalld", func(string, []string) (string, string, error) { return "", "", nil })
	fres, err := fg.AddOutboundRule(context.Background(), OutboundSpec{
		Port: "8443", Protocol: "tcp", Destination: "203.0.113.0/24", Action: "deny",
	})
	if err != nil || !fres.PermanentOK || !fres.RuntimeOK {
		t.Fatalf("fw add outbound = %+v err=%v", fres, err)
	}
	if fres.RuleKey != "ipv4 filter OUTPUT 0 -d 203.0.113.0/24 -p tcp --dport 8443 -j DROP" {
		t.Fatalf("direct rule = %s", fres.RuleKey)
	}
	if len(fr.calls) != 2 || fr.calls[0].args[0] != "--permanent" || fr.calls[1].args[0] != "--direct" {
		t.Fatalf("fw calls = %+v", fr.calls)
	}
}

func TestGeoRuleAndIpSet(t *testing.T) {
	rule := `rule source ipset="dougong-geo-us" drop`
	rule6 := `rule family="ipv6" source ipset="dougong-geo-us-v6" drop`
	if cc, ipv6, ok := GeoRuleLine(rule); !ok || cc != "US" || ipv6 {
		t.Fatalf("geo parse = %s %v %v", cc, ipv6, ok)
	}
	if cc, ipv6, ok := GeoRuleLine(rule6); !ok || cc != "US" || !ipv6 {
		t.Fatalf("geo6 parse = %s %v %v", cc, ipv6, ok)
	}
	if cc, _, ok := GeoRuleLine(`rule source address="1.2.3.4" drop`); ok {
		t.Fatalf("non geo parsed as %s", cc)
	}
	gw, r := newFwGateway("firewalld", func(_ string, args []string) (string, string, error) {
		switch {
		case args[0] == "--list-rich-rules":
			return rule + "\n" + rule6 + "\n", "", nil
		case args[0] == "--get-ipsets":
			return "dougong-geo-us dougong-geo-us-v6\n", "", nil
		case len(args) >= 2 && args[0] == "--ipset=dougong-geo-us" && args[1] == "--get-entries":
			return "1.0.0.0/8\n2.0.0.0/8\n", "", nil
		}
		return "", "", nil
	})
	lines, err := gw.ListGeoCidrs(context.Background())
	if err != nil || len(lines) != 2 {
		t.Fatalf("geo lines = %v err=%v", lines, err)
	}
	n, err := gw.IpSetEntries(context.Background(), "dougong-geo-us")
	if err != nil || n != 2 {
		t.Fatalf("entries = %d err=%v", n, err)
	}
	res, err := gw.CreateIpSet(context.Background(), "dougong-geo-us-v6", "ipv6", "/tmp/entries.txt")
	if err != nil || !res.PermanentOK || !res.RuntimeOK {
		t.Fatalf("create ipset = %+v err=%v", res, err)
	}
	if len(r.calls) < 4 {
		t.Fatalf("calls = %+v", r.calls)
	}
	// 永久阶段含 --new-ipset + --add-entries-from-file（独立 argv）。
	if strings.Join(r.calls[len(r.calls)-4].args, " ") != "--permanent --new-ipset=dougong-geo-us-v6 --type=hash:net --option=family=inet6" {
		t.Fatalf("new-ipset args = %v", r.calls[len(r.calls)-4].args)
	}
	if _, err := gw.AddGeoDropRule(context.Background(), "dougong-geo-us", false); err != nil {
		t.Fatalf("add geo rule: %v", err)
	}
	if _, err := gw.DeleteGeoDropRule(context.Background(), "dougong-geo-us", false); err != nil {
		t.Fatalf("delete geo rule: %v", err)
	}
}

func TestAppProfileParseAndRules(t *testing.T) {
	listOut := `Available applications:
  Nginx Full
  OpenSSH
`
	apps := parseUfwAppList(listOut)
	if strings.Join(apps, ",") != "Nginx Full,OpenSSH" {
		t.Fatalf("apps = %v", apps)
	}
	infoOut := `Profile: OpenSSH
Title: Secure shell server

Port:
  22/tcp
`
	specs, ok := parseUfwAppPorts(infoOut)
	if !ok || len(specs) != 1 || specs[0].Port != "22" || specs[0].Protocol != "tcp" {
		t.Fatalf("ports = %+v ok=%v", specs, ok)
	}
	specs, ok = parseUfwAppPorts("Profile: Web\nPort: 80,443/tcp\n  8080:8090/tcp\n")
	if !ok || len(specs) != 3 || specs[2].Port != "8080-8090" {
		t.Fatalf("ports inline = %+v ok=%v", specs, ok)
	}
	status := `Status: active

To                         Action      From
--                         ------      ----
OpenSSH                    ALLOW IN    Anywhere
Nginx Full                 DENY IN     203.0.113.0/24
22/tcp                     ALLOW IN    Anywhere
`
	rules := parseUfwAppRules(status, []string{"Nginx Full", "OpenSSH"})
	if len(rules) != 2 || rules[0].App != "OpenSSH" || rules[0].Source != nil ||
		rules[1].App != "Nginx Full" || rules[1].Source == nil || *rules[1].Source != "203.0.113.0/24" {
		t.Fatalf("app rules = %+v", rules)
	}
	if rules[1].RuleKey != "deny from 203.0.113.0/24 to any app Nginx Full" {
		t.Fatalf("app key = %s", rules[1].RuleKey)
	}
	gw, r := newFwGateway("ufw", func(_ string, args []string) (string, string, error) {
		if len(args) >= 2 && args[0] == "app" && args[1] == "info" {
			return infoOut, "", nil
		}
		return "", "", nil
	})
	if _, err := gw.AppProfilePorts(context.Background(), "OpenSSH"); err != nil {
		t.Fatalf("profile ports: %v", err)
	}
	res, err := gw.AddAppRule(context.Background(), AppRuleSpec{App: "OpenSSH", Action: "allow", Source: "203.0.113.0/24"})
	if err != nil || res.RuleKey != "allow from 203.0.113.0/24 to any app OpenSSH" {
		t.Fatalf("add app = %+v err=%v", res, err)
	}
	if got := strings.Join(r.calls[len(r.calls)-1].args, " "); got != "allow from 203.0.113.0/24 to any app OpenSSH" {
		t.Fatalf("app args = %s", got)
	}
}
