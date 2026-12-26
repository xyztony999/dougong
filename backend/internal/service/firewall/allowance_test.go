package firewall

import (
	"context"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/firewallx"
	"github.com/dougong/dougong/backend/internal/adapter/netlisten"
)

func TestPortAllowStatusAndListenPortComparison(t *testing.T) {
	gw := &fakeGateway{
		detect: activeUFW(),
		list: []firewallx.BackendRule{
			rule("r-allow-2222", "2222", "tcp", ActionAllow, nil),
			rule("r-allow-range", "8080-8090", "tcp", ActionAllow, nil),
			rule("r-deny-3306", "3306", "tcp", ActionDeny, nil),
		},
	}
	listen := &fakeListen{ports: []netlisten.ListenPort{
		{Proto: "tcp", Port: 22, Addr: "0.0.0.0", Name: "sshd"},
		{Proto: "tcp", Port: 2222, Addr: "0.0.0.0"},
		{Proto: "tcp", Port: 9090, Addr: "127.0.0.1"},
	}}
	svc := newTestService(gw, listen, &fakeRecorder{})
	ctx := context.Background()

	res, err := svc.PortAllowStatus(ctx, []AllowancePortCheck{
		{Port: 2222, Protocol: "tcp"}, {Port: 22, Protocol: "tcp"}, {Port: 8085, Protocol: "tcp"}, {Port: 3306, Protocol: "tcp"},
	})
	if err != nil {
		t.Fatalf("PortAllowStatus: %v", err)
	}
	if len(res) != 4 {
		t.Fatalf("results = %d, want 4", len(res))
	}
	if !res[0].Allowed || res[0].Backend != firewallx.BackendUFW || len(res[0].MatchedRules) != 1 {
		t.Fatalf("2222 result = %+v", res[0])
	}
	if res[1].Allowed || len(res[1].MatchedRules) != 0 {
		t.Fatalf("22 result = %+v", res[1])
	}
	if !res[2].Allowed {
		t.Fatalf("8085 in range result = %+v", res[2])
	}
	if res[3].Allowed {
		t.Fatalf("deny rule must not count as allowed: %+v", res[3])
	}

	cmp, err := svc.ListenPortComparison(ctx)
	if err != nil {
		t.Fatalf("ListenPortComparison: %v", err)
	}
	if cmp.BackendType != firewallx.BackendUFW || !cmp.FirewallActive || len(cmp.Items) != 3 {
		t.Fatalf("comparison = %+v", cmp)
	}
	if cmp.Items[0].Allowed || cmp.Items[0].Process == nil || *cmp.Items[0].Process != "sshd" {
		t.Fatalf("item22 = %+v", cmp.Items[0])
	}
	if !cmp.Items[1].Allowed || cmp.Items[1].RuleSummary == nil || *cmp.Items[1].RuleSummary == "" {
		t.Fatalf("item2222 = %+v", cmp.Items[1])
	}
	if cmp.Items[2].Allowed {
		t.Fatalf("item9090 = %+v", cmp.Items[2])
	}

	// 无后端：如实返回未放行 + Backend=none（不虚构放行结论）。
	gwNone := &fakeGateway{detect: firewallx.BackendInfo{Type: firewallx.BackendNone}}
	svcNone := newTestService(gwNone, listen, &fakeRecorder{})
	res2, err := svcNone.PortAllowStatus(ctx, []AllowancePortCheck{{Port: 22, Protocol: "tcp"}})
	if err != nil || len(res2) != 1 || res2[0].Allowed || res2[0].Backend != firewallx.BackendNone {
		t.Fatalf("none result = %+v err=%v", res2, err)
	}
	cmp2, err := svcNone.ListenPortComparison(ctx)
	if err != nil || cmp2.FirewallActive || cmp2.BackendType != firewallx.BackendNone || len(cmp2.Items) != 3 || cmp2.Items[0].Allowed {
		t.Fatalf("none comparison = %+v err=%v", cmp2, err)
	}
}
