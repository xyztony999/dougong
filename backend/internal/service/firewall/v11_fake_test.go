package firewall

import (
	"context"

	"github.com/dougong/dougong/backend/internal/adapter/firewallx"
)

// v11_fake_test.go 为既有 fakeGateway 扩展 v1.1（C9）Gateway 方法（字段与本
// 文件内实现均只服务新增用例；mu 复用外层互斥）。

// fakeV11 是 fakeGateway 的 v1.1 状态（字段挂在既有 struct 上）。
type fakeV11 struct {
	services     []firewallx.BackendServiceRule
	servicesErr  error
	available    []string
	availableErr error
	servicePorts map[string][]firewallx.PortSpec
	serviceFail  map[string]bool

	addresses    []firewallx.BackendAddressRule
	addressesErr error

	addServiceCalls []firewallx.ServiceSpec
	delServiceCalls []string
	addAddressCalls []firewallx.AddressSpec
	delAddressCalls []string

	zones       map[bool][]firewallx.BackendZone // false=运行态 true=永久
	zonesErr    map[bool]error
	defaultZone string

	setDefaultCalls []string
	setDefaultRes   firewallx.DualResult
	setDefaultErr   error
	bindCalls       []string // "zone|iface"
	bindRes         firewallx.DualResult
	bindErr         error
}

// v11 fake 方法（Gateway 契约 v1.1 扩展——service 层 fakeGateway 补齐）。

func (f *fakeGateway) ListServices(context.Context) ([]firewallx.BackendServiceRule, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]firewallx.BackendServiceRule(nil), f.v11.services...), f.v11.servicesErr
}

func (f *fakeGateway) AvailableServices(context.Context) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.v11.available...), f.v11.availableErr
}

func (f *fakeGateway) ServicePorts(_ context.Context, name string) ([]firewallx.PortSpec, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.v11.serviceFail[name] {
		return nil, &errStub{msg: "service ports unavailable"}
	}
	return append([]firewallx.PortSpec(nil), f.v11.servicePorts[name]...), nil
}

func (f *fakeGateway) AddService(_ context.Context, spec firewallx.ServiceSpec) (firewallx.AddResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.v11.addServiceCalls = append(f.v11.addServiceCalls, spec)
	return f.addRes, f.addErr
}

func (f *fakeGateway) DeleteService(_ context.Context, ruleKey string) (firewallx.DelResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.v11.delServiceCalls = append(f.v11.delServiceCalls, ruleKey)
	return f.delRes, f.delErr
}

func (f *fakeGateway) ListAddresses(context.Context) ([]firewallx.BackendAddressRule, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]firewallx.BackendAddressRule(nil), f.v11.addresses...), f.v11.addressesErr
}

func (f *fakeGateway) AddAddress(_ context.Context, spec firewallx.AddressSpec) (firewallx.AddResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.v11.addAddressCalls = append(f.v11.addAddressCalls, spec)
	return f.addRes, f.addErr
}

func (f *fakeGateway) DeleteAddress(_ context.Context, ruleKey string) (firewallx.DelResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.v11.delAddressCalls = append(f.v11.delAddressCalls, ruleKey)
	return f.delRes, f.delErr
}

func (f *fakeGateway) ListZones(_ context.Context, permanent bool) ([]firewallx.BackendZone, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if e, ok := f.v11.zonesErr[permanent]; ok && e != nil {
		return nil, e
	}
	return append([]firewallx.BackendZone(nil), f.v11.zones[permanent]...), nil
}

func (f *fakeGateway) DefaultZone(context.Context) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.v11.defaultZone, nil
}

func (f *fakeGateway) SetDefaultZone(_ context.Context, zone string) (firewallx.DualResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.v11.setDefaultCalls = append(f.v11.setDefaultCalls, zone)
	return f.v11.setDefaultRes, f.v11.setDefaultErr
}

func (f *fakeGateway) BindInterface(_ context.Context, zone, iface string) (firewallx.DualResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.v11.bindCalls = append(f.v11.bindCalls, zone+"|"+iface)
	return f.v11.bindRes, f.v11.bindErr
}

// fakeGateway v1.1 可观测快照。

func (f *fakeGateway) addServiceCallsSnapshot() []firewallx.ServiceSpec {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]firewallx.ServiceSpec(nil), f.v11.addServiceCalls...)
}

func (f *fakeGateway) addAddressCallsSnapshot() []firewallx.AddressSpec {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]firewallx.AddressSpec(nil), f.v11.addAddressCalls...)
}

func (f *fakeGateway) setDefaultCallsSnapshot() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.v11.setDefaultCalls...)
}

func (f *fakeGateway) bindCallsSnapshot() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.v11.bindCalls...)
}

// fakeIfaces 是 HostInterfaceSource 替身。
type fakeIfaces struct{ names []string }

func (f fakeIfaces) ListNames(context.Context) ([]string, error) {
	return f.names, nil
}

// errStub 简易通道错误。
type errStub struct{ msg string }

func (e *errStub) Error() string { return e.msg }
