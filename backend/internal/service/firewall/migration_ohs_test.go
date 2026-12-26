package firewall

import (
	"context"
	"errors"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/firewallx"
)

// TestBtFirewallRuleImporterOHS 覆盖 B.2-6：当前后端能力内幂等导入、不可映射
// 项标需人工（不删除原规则）、命中面板端口保护、移除仅删匹配规则。
func TestBtFirewallRuleImporterOHS(t *testing.T) {
	ctx := context.Background()
	gw := &fakeGateway{
		detect: activeUFW(),
		addRes: firewallx.AddResult{RuleKey: "new-key", PermanentOK: true, RuntimeOK: true},
		delRes: firewallx.DelResult{PermanentOK: true, RuntimeOK: true},
	}
	svc := newTestService(gw, &fakeListen{}, &fakeRecorder{})

	// 正常放行 + 同批重复（幂等跳过）；不可映射/面板端口保护标需人工。
	rules := []BtFirewallRule{
		{PortRange: "8080", Protocol: "tcp", Source: "any", Action: "allow"},
		{PortRange: "8080", Protocol: "tcp", Source: "all", Action: "allow"},
		{PortRange: "8000-8010", Protocol: "udp", Source: "", Action: "allow"},
		{PortRange: "8443", Protocol: "tcp", Source: "", Action: "allow"},         // 面板端口保护
		{PortRange: "9000", Protocol: "icmp", Source: "", Action: "allow"},        // 协议不可识别
		{PortRange: "7000", Protocol: "tcp", Source: "bad-cidr", Action: "allow"}, // 来源不可映射
		{PortRange: "7001", Protocol: "tcp", Source: "", Action: "allow"},
	}
	res, err := svc.ImportBtFirewallRules(ctx, rules)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if len(res) != len(rules) {
		t.Fatalf("results = %d, want %d", len(res), len(rules))
	}
	if res[0].Result != "succeeded" {
		t.Fatalf("rule0 = %+v, want succeeded", res[0])
	}
	if res[1].Result != "skipped" {
		t.Fatalf("rule1 duplicate = %+v, want skipped", res[1])
	}
	if res[2].Result != "succeeded" {
		t.Fatalf("rule2 range = %+v, want succeeded", res[2])
	}
	for _, i := range []int{3, 4, 5} {
		if res[i].Result != "manual" {
			t.Fatalf("rule%d = %+v, want manual", i, res[i])
		}
	}
	// AddRule 调用：8080/tcp/allow（无来源）、8000-8010/udp/allow、7001/tcp/allow；8443 不调用。
	wantCalls := []firewallx.RuleSpec{
		{Port: "8080", Protocol: "tcp", Action: "allow", Source: ""},
		{Port: "8000-8010", Protocol: "udp", Action: "allow", Source: ""},
		{Port: "7001", Protocol: "tcp", Action: "allow", Source: ""},
	}
	if len(gw.addCalls) != len(wantCalls) {
		t.Fatalf("add calls = %+v, want %+v", gw.addCalls, wantCalls)
	}
	for i := range wantCalls {
		if gw.addCalls[i] != wantCalls[i] {
			t.Fatalf("add call %d = %+v, want %+v", i, gw.addCalls[i], wantCalls[i])
		}
	}

	// 已存在等价规则 → skipped（不重复添加）。
	gw2 := &fakeGateway{
		detect: activeUFW(),
		list:   []firewallx.BackendRule{rule("k-existing", "9090", "tcp", "allow", nil)},
		addRes: firewallx.AddResult{RuleKey: "x", PermanentOK: true, RuntimeOK: true},
	}
	svc2 := newTestService(gw2, &fakeListen{}, &fakeRecorder{})
	dupRes, err := svc2.ImportBtFirewallRules(ctx, []BtFirewallRule{
		{PortRange: "9090", Protocol: "tcp", Source: "any", Action: "allow"},
	})
	if err != nil || len(dupRes) != 1 || dupRes[0].Result != "skipped" || len(gw2.addCalls) != 0 {
		t.Fatalf("existing rule import = %+v err=%v calls=%+v", dupRes, err, gw2.addCalls)
	}

	// firewalld：允许 allow；deny 不可映射需人工；带来源允许（rich rule）。
	gw3 := &fakeGateway{detect: activeFirewalld()}
	gw3.addRes = firewallx.AddResult{RuleKey: "fw-k", PermanentOK: true, RuntimeOK: true}
	svc3 := newTestService(gw3, &fakeListen{}, &fakeRecorder{})
	fwRes, err := svc3.ImportBtFirewallRules(ctx, []BtFirewallRule{
		{PortRange: "8080:8090", Protocol: "tcp", Source: "10.0.0.0/8", Action: "allow"},
		{PortRange: "8081", Protocol: "tcp", Source: "", Action: "deny"},
	})
	if err != nil || len(fwRes) != 2 {
		t.Fatalf("firewalld import = %+v err=%v", fwRes, err)
	}
	if fwRes[0].Result != "succeeded" || len(gw3.addCalls) != 1 || gw3.addCalls[0].Port != "8080-8090" || gw3.addCalls[0].Source != "10.0.0.0/8" {
		t.Fatalf("firewalld allow = %+v calls=%+v", fwRes[0], gw3.addCalls)
	}
	if fwRes[1].Result != "manual" {
		t.Fatalf("firewalld deny = %+v, want manual", fwRes[1])
	}

	// 无可用后端：直接标需人工（不删除原规则）。
	gw4 := &fakeGateway{detect: firewallx.BackendInfo{Type: firewallx.BackendNone}}
	svc4 := newTestService(gw4, &fakeListen{}, &fakeRecorder{})
	noneRes, err := svc4.ImportBtFirewallRules(ctx, []BtFirewallRule{
		{PortRange: "80", Protocol: "tcp", Source: "", Action: "allow"},
	})
	if err != nil || len(noneRes) != 1 || noneRes[0].Result != "manual" || len(gw4.addCalls) != 0 {
		t.Fatalf("no backend import = %+v err=%v", noneRes, err)
	}

	// 移除：仅删除与引用匹配的规则；不存在视为已撤销。
	gw5 := &fakeGateway{
		detect: activeUFW(),
		list: []firewallx.BackendRule{
			rule("k-8080", "8080", "tcp", "allow", nil),
			rule("k-9999", "9999", "tcp", "allow", nil),
		},
		delRes: firewallx.DelResult{PermanentOK: true, RuntimeOK: true},
	}
	svc5 := newTestService(gw5, &fakeListen{}, &fakeRecorder{})
	if err := svc5.RemoveImportedFirewallRules(ctx, []FirewallRuleRef{
		{PortRange: "8080", Protocol: "tcp", Source: "any"},
		{PortRange: "7777", Protocol: "tcp", Source: ""},
	}); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if len(gw5.delCalls) != 1 || gw5.delCalls[0] != "k-8080" {
		t.Fatalf("del calls = %+v, want [k-8080]", gw5.delCalls)
	}
	if err := svc5.RemoveImportedFirewallRules(ctx, []FirewallRuleRef{{PortRange: "8080", Protocol: "tcp", Source: ""}}); err != nil {
		t.Fatalf("remove idempotent: %v", err)
	}
}

// TestBtFirewallRuleImporterRemoveWrapsGatewayError 覆盖第 2 轮 W-03：移除规则时
// 网关错误必须 %w 包装（errors.Is 可解链），标志位失败保留现文案。
func TestBtFirewallRuleImporterRemoveWrapsGatewayError(t *testing.T) {
	ctx := context.Background()
	injected := errors.New("firewall backend offline")
	gw := &fakeGateway{
		detect: activeUFW(),
		list:   []firewallx.BackendRule{rule("k-8080", "8080", "tcp", "allow", nil)},
		delErr: injected,
	}
	svc := newTestService(gw, &fakeListen{}, &fakeRecorder{})
	err := svc.RemoveImportedFirewallRules(ctx, []FirewallRuleRef{{PortRange: "8080", Protocol: "tcp", Source: ""}})
	if err == nil {
		t.Fatal("remove with gateway error returned nil")
	}
	if !errors.Is(err, injected) {
		t.Fatalf("error %v does not wrap injected gateway error", err)
	}
}
