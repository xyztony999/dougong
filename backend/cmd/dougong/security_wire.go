package main

import (
	"context"

	envsvc "github.com/dougong/dougong/backend/internal/service/envmgmt"
	firewallsvc "github.com/dougong/dougong/backend/internal/service/firewall"
	secsvc "github.com/dougong/dougong/backend/internal/service/serversecurity"
)

// secFirewallAllowanceAdapter 把 firewall 服务只读放行查询适配为 server-security
// 消费的 FirewallAllowanceGateway（B.3；接口定义在消费方，main 单向装配）。
type secFirewallAllowanceAdapter struct{ svc *firewallsvc.Service }

// PortAllowStatus 按端口/协议查询防火墙放行状态（只读）。
func (a secFirewallAllowanceAdapter) PortAllowStatus(ctx context.Context, checks []secsvc.AllowancePortCheck) ([]secsvc.AllowancePortResult, error) {
	in := make([]firewallsvc.AllowancePortCheck, 0, len(checks))
	for _, c := range checks {
		in = append(in, firewallsvc.AllowancePortCheck{Port: c.Port, Protocol: c.Protocol})
	}
	out, err := a.svc.PortAllowStatus(ctx, in)
	if err != nil {
		return nil, err
	}
	res := make([]secsvc.AllowancePortResult, 0, len(out))
	for _, r := range out {
		res = append(res, secsvc.AllowancePortResult{
			Port: r.Port, Protocol: r.Protocol, Allowed: r.Allowed,
			Backend: r.Backend, MatchedRules: r.MatchedRules,
		})
	}
	return res, nil
}

// ListenPortComparison 返回监听端口与防火墙放行对照（只读）。
func (a secFirewallAllowanceAdapter) ListenPortComparison(ctx context.Context) (secsvc.FirewallPortComparison, error) {
	cmp, err := a.svc.ListenPortComparison(ctx)
	if err != nil {
		return secsvc.FirewallPortComparison{}, err
	}
	out := secsvc.FirewallPortComparison{
		BackendType: cmp.BackendType, FirewallActive: cmp.FirewallActive,
		Items: make([]secsvc.PortComparisonItem, 0, len(cmp.Items)),
	}
	for _, it := range cmp.Items {
		out.Items = append(out.Items, secsvc.PortComparisonItem{
			Port: it.Port, Protocol: it.Protocol, Address: it.Address,
			Process: it.Process, Allowed: it.Allowed, Backend: it.Backend, RuleSummary: it.RuleSummary,
		})
	}
	return out, nil
}

// secPackageAdapter 把 env-mgmt 的 SystemPackageGateway OHS（B.5）适配为
// server-security 消费接口类型（接口定义在消费方）。
type secPackageAdapter struct{ gw *envsvc.SystemPackageGateway }

// DetectSystemChannel 探测系统包管理器通道。
func (a secPackageAdapter) DetectSystemChannel() secsvc.SystemChannelInfo {
	ch := a.gw.DetectSystemChannel()
	return secsvc.SystemChannelInfo{Family: ch.Family, Available: ch.Available, Reason: ch.Reason}
}

// RefreshIndex 刷新本机软件源索引。
func (a secPackageAdapter) RefreshIndex(ctx context.Context) error { return a.gw.RefreshIndex(ctx) }

// ListUpgradable 只读本机索引列出可升级包。
func (a secPackageAdapter) ListUpgradable(ctx context.Context) ([]secsvc.UpgradablePackage, error) {
	items, err := a.gw.ListUpgradable(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]secsvc.UpgradablePackage, 0, len(items))
	for _, it := range items {
		out = append(out, secsvc.UpgradablePackage{
			Name: it.Name, CurrentVersion: it.CurrentVersion, CandidateVersion: it.CandidateVersion,
			Source: it.Source, Origin: it.Origin, IsSecurity: it.IsSecurity, Summary: it.Summary,
		})
	}
	return out, nil
}

// InstallSystemPackages 安装/升级系统包。
func (a secPackageAdapter) InstallSystemPackages(ctx context.Context, names []string, onOutput func(string)) (secsvc.SystemInstallResult, error) {
	res, err := a.gw.InstallSystemPackages(ctx, names, onOutput)
	if err != nil {
		return secsvc.SystemInstallResult{}, err
	}
	out := secsvc.SystemInstallResult{
		OutputTail: res.OutputTail,
		Packages:   make([]secsvc.SystemPackageResult, 0, len(res.Packages)),
	}
	for _, p := range res.Packages {
		out.Packages = append(out.Packages, secsvc.SystemPackageResult{
			Name: p.Name, CurrentVersion: p.CurrentVersion, TargetVersion: p.TargetVersion,
			Result: p.Result, Error: p.Error,
		})
	}
	return out, nil
}

// QueryInstalled 查询系统包安装态。
func (a secPackageAdapter) QueryInstalled(ctx context.Context, pkgName string) (bool, string, error) {
	return a.gw.QueryInstalled(ctx, pkgName)
}
