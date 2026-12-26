package firewall

import (
	"context"

	"github.com/dougong/dougong/backend/internal/adapter/firewallx"
)

// v12_fake_test.go 为 api 层 fakeGateway 补齐 v1.2 Gateway 扩展方法。

type apiFakeV12 struct {
	forward     []firewallx.BackendForwardRule
	masq        bool
	icmpBlocks  []string
	icmpTypes   []string
	outbound    []firewallx.BackendOutboundRule
	geoRules    []string
	ipsetCounts map[string]int
	appRules    []firewallx.BackendAppRule
	appAvail    []string
	appPorts    map[string][]firewallx.PortSpec
}

func (f *fakeGateway) ListForwardPorts(context.Context) ([]firewallx.BackendForwardRule, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]firewallx.BackendForwardRule(nil), f.v12.forward...), nil
}

func (f *fakeGateway) AddForwardPort(_ context.Context, spec firewallx.ForwardSpec) (firewallx.AddResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.addErr != nil {
		return firewallx.AddResult{}, f.addErr
	}
	return firewallx.AddResult{RuleKey: "port=" + spec.Port + ":proto=" + spec.Protocol + ":toport=" + spec.ToPort,
		PermanentOK: true, RuntimeOK: true}, nil
}

func (f *fakeGateway) DeleteForwardPort(_ context.Context, ruleKey string) (firewallx.DelResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.delCalls = append(f.delCalls, ruleKey)
	return firewallx.DelResult{PermanentOK: true, RuntimeOK: true}, nil
}

func (f *fakeGateway) QueryMasquerade(context.Context) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.v12.masq, nil
}

func (f *fakeGateway) SetMasquerade(_ context.Context, enabled bool) (firewallx.DualResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.v12.masq = enabled
	return firewallx.DualResult{PermanentOK: true, RuntimeOK: true}, nil
}

func (f *fakeGateway) ListIcmpBlocks(context.Context) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.v12.icmpBlocks...), nil
}

func (f *fakeGateway) AvailableIcmpTypes(context.Context) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.v12.icmpTypes...), nil
}

func (f *fakeGateway) AddIcmpBlock(_ context.Context, icmpType string) (firewallx.AddResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return firewallx.AddResult{RuleKey: "icmp:" + icmpType, PermanentOK: true, RuntimeOK: true}, nil
}

func (f *fakeGateway) DeleteIcmpBlock(_ context.Context, icmpType string) (firewallx.DelResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.delCalls = append(f.delCalls, "icmp:"+icmpType)
	return firewallx.DelResult{PermanentOK: true, RuntimeOK: true}, nil
}

func (f *fakeGateway) ListOutboundRules(context.Context) ([]firewallx.BackendOutboundRule, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]firewallx.BackendOutboundRule(nil), f.v12.outbound...), nil
}

func (f *fakeGateway) AddOutboundRule(_ context.Context, spec firewallx.OutboundSpec) (firewallx.AddResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return firewallx.AddResult{RuleKey: spec.Action + " out " + spec.Port + "/" + spec.Protocol,
		PermanentOK: true, RuntimeOK: true}, nil
}

func (f *fakeGateway) DeleteOutboundRule(_ context.Context, ruleKey string) (firewallx.DelResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.delCalls = append(f.delCalls, ruleKey)
	return firewallx.DelResult{PermanentOK: true, RuntimeOK: true}, nil
}

func (f *fakeGateway) ListGeoCidrs(context.Context) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.v12.geoRules...), nil
}

func (f *fakeGateway) IpSetEntries(_ context.Context, name string) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if v, ok := f.v12.ipsetCounts[name]; ok {
		return v, nil
	}
	return 0, nil
}

func (f *fakeGateway) CreateIpSet(context.Context, string, string, string) (firewallx.DualResult, error) {
	return firewallx.DualResult{PermanentOK: true, RuntimeOK: true}, nil
}

func (f *fakeGateway) DeleteIpSet(context.Context, string) (firewallx.DualResult, error) {
	return firewallx.DualResult{PermanentOK: true, RuntimeOK: true}, nil
}

func (f *fakeGateway) AddGeoDropRule(context.Context, string, bool) (firewallx.AddResult, error) {
	return firewallx.AddResult{RuleKey: "geo rule", PermanentOK: true, RuntimeOK: true}, nil
}

func (f *fakeGateway) DeleteGeoDropRule(context.Context, string, bool) (firewallx.DelResult, error) {
	return firewallx.DelResult{PermanentOK: true, RuntimeOK: true}, nil
}

func (f *fakeGateway) AvailableAppProfiles(context.Context) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.v12.appAvail...), nil
}

func (f *fakeGateway) AppProfilePorts(_ context.Context, app string) ([]firewallx.PortSpec, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if specs, ok := f.v12.appPorts[app]; ok {
		return append([]firewallx.PortSpec(nil), specs...), nil
	}
	return nil, &stubErr{msg: "ports unavailable"}
}

func (f *fakeGateway) ListAppRules(context.Context) ([]firewallx.BackendAppRule, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]firewallx.BackendAppRule(nil), f.v12.appRules...), nil
}

func (f *fakeGateway) AddAppRule(_ context.Context, spec firewallx.AppRuleSpec) (firewallx.AddResult, error) {
	return firewallx.AddResult{RuleKey: spec.Action + " app " + spec.App, PermanentOK: true, RuntimeOK: true}, nil
}

func (f *fakeGateway) DeleteAppRule(_ context.Context, ruleKey string) (firewallx.DelResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.delCalls = append(f.delCalls, ruleKey)
	return firewallx.DelResult{PermanentOK: true, RuntimeOK: true}, nil
}
