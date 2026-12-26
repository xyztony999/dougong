package firewall

import (
	"context"

	"github.com/dougong/dougong/backend/internal/adapter/firewallx"
)

// v11_fake_test.go 为既有 fakeGateway（api 层）扩展 v1.1（C9）Gateway 方法
//（字段与实现只服务新增用例；mu 复用外层互斥；与 service 层同名替身各自独立）。

type apiFakeV11 struct {
	services     []firewallx.BackendServiceRule
	available    []string
	servicePorts map[string][]firewallx.PortSpec
	serviceFail  map[string]bool

	addresses []firewallx.BackendAddressRule

	zones       map[bool][]firewallx.BackendZone
	defaultZone string
	setDefault  firewallx.DualResult
	bind        firewallx.DualResult
}

func (f *fakeGateway) ListServices(context.Context) ([]firewallx.BackendServiceRule, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]firewallx.BackendServiceRule(nil), f.v11.services...), nil
}

func (f *fakeGateway) AvailableServices(context.Context) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.v11.available...), nil
}

func (f *fakeGateway) ServicePorts(_ context.Context, name string) ([]firewallx.PortSpec, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.v11.serviceFail[name] {
		return nil, &stubErr{"ports unavailable"}
	}
	return append([]firewallx.PortSpec(nil), f.v11.servicePorts[name]...), nil
}

func (f *fakeGateway) AddService(context.Context, firewallx.ServiceSpec) (firewallx.AddResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.addRes, f.addErr
}

func (f *fakeGateway) DeleteService(_ context.Context, ruleKey string) (firewallx.DelResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.delCalls = append(f.delCalls, ruleKey)
	return firewallx.DelResult{PermanentOK: true, RuntimeOK: true}, nil
}

func (f *fakeGateway) ListAddresses(context.Context) ([]firewallx.BackendAddressRule, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]firewallx.BackendAddressRule(nil), f.v11.addresses...), nil
}

func (f *fakeGateway) AddAddress(context.Context, firewallx.AddressSpec) (firewallx.AddResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.addRes, f.addErr
}

func (f *fakeGateway) DeleteAddress(_ context.Context, ruleKey string) (firewallx.DelResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.delCalls = append(f.delCalls, ruleKey)
	return firewallx.DelResult{PermanentOK: true, RuntimeOK: true}, nil
}

func (f *fakeGateway) ListZones(_ context.Context, permanent bool) ([]firewallx.BackendZone, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]firewallx.BackendZone(nil), f.v11.zones[permanent]...), nil
}

func (f *fakeGateway) DefaultZone(context.Context) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.v11.defaultZone, nil
}

func (f *fakeGateway) SetDefaultZone(context.Context, string) (firewallx.DualResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.v11.setDefault, nil
}

func (f *fakeGateway) BindInterface(context.Context, string, string) (firewallx.DualResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.v11.bind, nil
}

// apiFakeIfaces 是 HostInterfaceSource 替身（api 层）。
type apiFakeIfaces struct{ names []string }

func (f apiFakeIfaces) ListNames(context.Context) ([]string, error) { return f.names, nil }

type stubErr struct{ msg string }

func (e *stubErr) Error() string { return e.msg }
