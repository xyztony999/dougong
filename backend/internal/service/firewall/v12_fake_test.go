package firewall

import (
	"context"

	"github.com/dougong/dougong/backend/internal/adapter/firewallx"
)

// v12_fake_test.go 为 fakeGateway 补齐 v1.2 Gateway 扩展方法（测试替身状态）。

type fakeV12 struct {
	forward        []firewallx.BackendForwardRule
	forwardErr     error
	forwardAdd     []firewallx.ForwardSpec
	forwardDel     []string
	addRes         *firewallx.AddResult
	addErr         error
	delRes         *firewallx.DelResult
	delErr         error
	masq           bool
	masqErr        error
	masqSet        []bool
	masqSetRes     *firewallx.DualResult
	icmpBlocks     []string
	icmpTypes      []string
	icmpErr        error
	icmpAdd        []string
	icmpDel        []string
	outbound       []firewallx.BackendOutboundRule
	outboundErr    error
	outAdd         []firewallx.OutboundSpec
	outDel         []string
	geoRules       []string
	geoErr         error
	ipsetCounts    map[string]int
	ipsetErr       error
	ipsetCreate    []string
	ipsetDelete    []string
	geoAdd         []string
	geoDel         []string
	geoAddErr      error
	appRules       []firewallx.BackendAppRule
	appAvail       []string
	appPorts       map[string][]firewallx.PortSpec
	appPortsErr    error
	appAdd         []firewallx.AppRuleSpec
	appDel         []string
	appErr         error
	ipsetCreateRes *firewallx.DualResult
	ipsetCreateErr error
}

func (f *fakeGateway) v12Add(ruleKey string) firewallx.AddResult {
	if f.v12.addErr != nil {
		return firewallx.AddResult{}
	}
	if f.v12.addRes != nil {
		return *f.v12.addRes
	}
	return firewallx.AddResult{RuleKey: ruleKey, PermanentOK: true, RuntimeOK: true}
}

func (f *fakeGateway) v12Del() firewallx.DelResult {
	if f.v12.delErr != nil {
		return firewallx.DelResult{}
	}
	if f.v12.delRes != nil {
		return *f.v12.delRes
	}
	return firewallx.DelResult{PermanentOK: true, RuntimeOK: true}
}

func (f *fakeGateway) ListForwardPorts(context.Context) ([]firewallx.BackendForwardRule, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]firewallx.BackendForwardRule(nil), f.v12.forward...), f.v12.forwardErr
}

func (f *fakeGateway) AddForwardPort(_ context.Context, spec firewallx.ForwardSpec) (firewallx.AddResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.v12.forwardAdd = append(f.v12.forwardAdd, spec)
	if f.v12.addErr != nil {
		return firewallx.AddResult{}, f.v12.addErr
	}
	return f.v12Add("port=" + spec.Port + ":proto=" + spec.Protocol + ":toport=" + spec.ToPort), nil
}

func (f *fakeGateway) DeleteForwardPort(_ context.Context, ruleKey string) (firewallx.DelResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.v12.forwardDel = append(f.v12.forwardDel, ruleKey)
	if f.v12.delErr != nil {
		return firewallx.DelResult{}, f.v12.delErr
	}
	return f.v12Del(), nil
}

func (f *fakeGateway) QueryMasquerade(context.Context) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.v12.masq, f.v12.masqErr
}

func (f *fakeGateway) SetMasquerade(_ context.Context, enabled bool) (firewallx.DualResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.v12.masqSet = append(f.v12.masqSet, enabled)
	if f.v12.masqSetRes != nil {
		return *f.v12.masqSetRes, nil
	}
	return firewallx.DualResult{PermanentOK: true, RuntimeOK: true}, nil
}

func (f *fakeGateway) ListIcmpBlocks(context.Context) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.v12.icmpBlocks...), f.v12.icmpErr
}

func (f *fakeGateway) AvailableIcmpTypes(context.Context) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.v12.icmpTypes...), f.v12.icmpErr
}

func (f *fakeGateway) AddIcmpBlock(_ context.Context, icmpType string) (firewallx.AddResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.v12.icmpAdd = append(f.v12.icmpAdd, icmpType)
	if f.v12.addErr != nil {
		return firewallx.AddResult{}, f.v12.addErr
	}
	return f.v12Add("icmp:" + icmpType), nil
}

func (f *fakeGateway) DeleteIcmpBlock(_ context.Context, icmpType string) (firewallx.DelResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.v12.icmpDel = append(f.v12.icmpDel, icmpType)
	if f.v12.delErr != nil {
		return firewallx.DelResult{}, f.v12.delErr
	}
	return f.v12Del(), nil
}

func (f *fakeGateway) ListOutboundRules(context.Context) ([]firewallx.BackendOutboundRule, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]firewallx.BackendOutboundRule(nil), f.v12.outbound...), f.v12.outboundErr
}

func (f *fakeGateway) AddOutboundRule(_ context.Context, spec firewallx.OutboundSpec) (firewallx.AddResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.v12.outAdd = append(f.v12.outAdd, spec)
	if f.v12.addErr != nil {
		return firewallx.AddResult{}, f.v12.addErr
	}
	return f.v12Add("outbound"), nil
}

func (f *fakeGateway) DeleteOutboundRule(_ context.Context, ruleKey string) (firewallx.DelResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.v12.outDel = append(f.v12.outDel, ruleKey)
	if f.v12.delErr != nil {
		return firewallx.DelResult{}, f.v12.delErr
	}
	return f.v12Del(), nil
}

func (f *fakeGateway) ListGeoCidrs(context.Context) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.v12.geoRules...), f.v12.geoErr
}

func (f *fakeGateway) IpSetEntries(_ context.Context, name string) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.v12.ipsetErr != nil {
		return 0, f.v12.ipsetErr
	}
	if v, ok := f.v12.ipsetCounts[name]; ok {
		return v, nil
	}
	return 0, nil
}

func (f *fakeGateway) CreateIpSet(_ context.Context, name, family, _ string) (firewallx.DualResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.v12.ipsetCreate = append(f.v12.ipsetCreate, name+"|"+family)
	if f.v12.ipsetCreateErr != nil {
		return firewallx.DualResult{}, f.v12.ipsetCreateErr
	}
	if f.v12.ipsetCreateRes != nil {
		return *f.v12.ipsetCreateRes, nil
	}
	return firewallx.DualResult{PermanentOK: true, RuntimeOK: true}, nil
}

func (f *fakeGateway) DeleteIpSet(_ context.Context, name string) (firewallx.DualResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.v12.ipsetDelete = append(f.v12.ipsetDelete, name)
	return firewallx.DualResult{PermanentOK: true, RuntimeOK: true}, nil
}

func (f *fakeGateway) AddGeoDropRule(_ context.Context, cidrSet string, ipv6 bool) (firewallx.AddResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := cidrSet
	if ipv6 {
		key += "|v6"
	}
	f.v12.geoAdd = append(f.v12.geoAdd, key)
	if f.v12.geoAddErr != nil {
		return firewallx.AddResult{}, f.v12.geoAddErr
	}
	if f.v12.addErr != nil {
		return firewallx.AddResult{}, f.v12.addErr
	}
	return f.v12Add("rule source ipset=" + cidrSet), nil
}

func (f *fakeGateway) DeleteGeoDropRule(_ context.Context, cidrSet string, ipv6 bool) (firewallx.DelResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := cidrSet
	if ipv6 {
		key += "|v6"
	}
	f.v12.geoDel = append(f.v12.geoDel, key)
	if f.v12.delErr != nil {
		return firewallx.DelResult{}, f.v12.delErr
	}
	return f.v12Del(), nil
}

func (f *fakeGateway) AvailableAppProfiles(context.Context) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.v12.appAvail...), f.v12.appErr
}

func (f *fakeGateway) AppProfilePorts(_ context.Context, app string) ([]firewallx.PortSpec, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.v12.appPortsErr != nil {
		return nil, f.v12.appPortsErr
	}
	specs, ok := f.v12.appPorts[app]
	if !ok {
		return nil, &errStub{msg: "ports unavailable"}
	}
	return append([]firewallx.PortSpec(nil), specs...), nil
}

func (f *fakeGateway) ListAppRules(context.Context) ([]firewallx.BackendAppRule, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]firewallx.BackendAppRule(nil), f.v12.appRules...), f.v12.appErr
}

func (f *fakeGateway) AddAppRule(_ context.Context, spec firewallx.AppRuleSpec) (firewallx.AddResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.v12.appAdd = append(f.v12.appAdd, spec)
	if f.v12.appErr != nil {
		return firewallx.AddResult{}, f.v12.appErr
	}
	if f.v12.addErr != nil {
		return firewallx.AddResult{}, f.v12.addErr
	}
	return f.v12Add(spec.Action + " app " + spec.App), nil
}

func (f *fakeGateway) DeleteAppRule(_ context.Context, ruleKey string) (firewallx.DelResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.v12.appDel = append(f.v12.appDel, ruleKey)
	if f.v12.delErr != nil {
		return firewallx.DelResult{}, f.v12.delErr
	}
	return f.v12Del(), nil
}
