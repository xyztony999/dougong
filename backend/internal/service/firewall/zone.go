package firewall

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/firewallx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// zone.go 承载区域配置投影与切换编排（v1.1 §4.4，仅 firewalld）：
// ZoneProjector（全部区域运行态 + 默认区域 + 网卡归属 + allowsPanelPort 判定
// 〔服务端口集按请求缓存〕）与 ZoneService（切换编排：校验 → 能力面 → 存在性
// → 目标状态判定 → 涉险保护〔运行态 + 永久配置双层评估〕→ 双写 → 审计）。
// 面板只读取区域配置与切换区域归属，不提供区域内服务 / 端口 / 富规则的增删
//（I-18）。

// 区域名形态外的 firewalld 目标动作原值（透传不枚举化；放行判定口径 D-17）。
const (
	zoneTargetAccept    = "ACCEPT"
	zoneTargetDrop      = "DROP"
	zoneTargetDropToken = "%%DROP%%"
)

// ZoneList GET /firewall/zone/list（admin+readonly）：后端可用前置 → 能力面
// （FW_013）→ 全部区域运行态 + 默认区域 → 主机网卡清单合并所属区域 →
// allowsPanelPort 判定（运行态；解析失败为 null=无法判定）。
func (s *Service) ZoneList(ctx context.Context) (*ZoneListData, error) {
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	if !hasCapability(info.Type, CapZone) {
		return nil, errcode.ErrFwFeatureNotSupported
	}
	zones, err := s.gw.ListZones(ctx, false)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	defaultZone, err := s.gw.DefaultZone(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	panelPort, err := s.panel.GetListenPort()
	if err != nil {
		return nil, fmt.Errorf("firewall panel listen port: %w", err)
	}
	portCache := newServicePortCache(s)
	items := make([]ZoneItem, 0, len(zones))
	for _, z := range zones {
		items = append(items, ZoneItem{
			Name:            z.Name,
			IsDefault:       z.Name == defaultZone,
			Active:          z.Active(),
			Target:          z.Target,
			Interfaces:      derefStrings(z.Interfaces),
			Sources:         derefStrings(z.Sources),
			Services:        derefStrings(z.Services),
			Ports:           derefStrings(z.Ports),
			RichRules:       derefStrings(z.RichRules),
			AllowsPanelPort: zoneAllowsPanelPort(z, int(panelPort), portCache),
		})
	}
	// 排序：区域名字典序，默认区域排首（§4.4.4）。
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].IsDefault != items[j].IsDefault {
			return items[i].IsDefault
		}
		return items[i].Name < items[j].Name
	})
	// 主机网卡清单合并所属区域（D-16；netlisten 同源通道）。
	hostIfaces := []HostInterface{}
	if s.ifaces != nil {
		names, err := s.ifaces.ListNames(ctx)
		if err != nil {
			return nil, fmt.Errorf("firewall host interfaces: %w", err)
		}
		hostIfaces = make([]HostInterface, 0, len(names))
		for _, name := range names {
			item := HostInterface{Name: name, Zone: nil}
			for _, z := range zones {
				for _, bound := range z.Interfaces {
					if bound == name {
						v := z.Name
						item.Zone = &v
					}
				}
			}
			hostIfaces = append(hostIfaces, item)
		}
	}
	return &ZoneListData{
		DefaultZone: defaultZone,
		Items:       items, Total: len(items),
		Interfaces:  hostIfaces,
		Backend:     BackendSummary{Backend: info.Type, Active: info.Active},
		GeneratedAt: s.now(),
	}, nil
}

// zoneAllowsPanelPort 区域「是否放行面板端口」判定（D-17，读取时派生）：
// 目标动作为 ACCEPT → true；DROP / %%DROP%% → false；其余（default / %%REJECT%%
// / REJECT 及未显式设置）→ 面板端口 ∈ 区域端口 ∪ 区域各服务的端口集 ∪ 放行类
// 端口富规则 → true，否则 false；任一服务端口集 / 端口形解析失败 → null
// （无法判定）。
func zoneAllowsPanelPort(z firewallx.BackendZone, panelPort int, cache *servicePortCache) *bool {
	if panelPort <= 0 {
		f := false
		return &f
	}
	switch strings.TrimSpace(z.Target) {
	case zoneTargetAccept:
		t := true
		return &t
	case zoneTargetDrop, zoneTargetDropToken:
		f := false
		return &f
	}
	// 区域端口（原值如 "8080/tcp"）。
	for _, p := range z.Ports {
		portPart, proto, ok := strings.Cut(p, "/")
		if !ok || (proto != "tcp" && proto != "udp" && proto != "tcp6" && proto != "udp6") {
			return nil // 不可解析：无法判定（从严）
		}
		spans, ok := parseRulePortSpans(portPart)
		if !ok {
			return nil
		}
		if spansCover(spans, panelPort) {
			t := true
			return &t
		}
	}
	// 区域各服务的端口集（解析失败 → null）。
	for _, svc := range z.Services {
		protoList, ok := cache.spans(svc)
		if !ok {
			return nil
		}
		for _, ps := range protoList {
			if spansCover(ps.spans, panelPort) {
				t := true
				return &t
			}
		}
	}
	// 放行类端口富规则（面板不解析的高级形态只在放行判定里认端口+accept；
	// 其余富规则形态不参与）。
	for _, rich := range z.RichRules {
		f, ok := parseRichRuleText(rich)
		if !ok || f.port == "" || f.verb != "accept" || (f.proto != "tcp" && f.proto != "udp") {
			continue
		}
		spans, ok := parseRulePortSpans(f.port)
		if !ok {
			return nil // 富规则端口形不可解析：无法判定（从严）
		}
		if spansCover(spans, panelPort) {
			t := true
			return &t
		}
	}
	f := false
	return &f
}

// validateZoneName 区域名形态与非空（FW_014 校验依据第一层：形态白名单）。
func validateZoneName(zone string) bool {
	return namePatternCompiled.MatchString(zone)
}

// validateInterfaceName 网卡名形态（FW_015 校验依据第一层：Linux 网卡名——
// 字母数字及 `_ . : -`，≤15 字符——ifnames 语义；存在性在主机网卡清单复核）。
func validateInterfaceName(iface string) bool {
	if iface == "" || len(iface) > 15 {
		return false
	}
	for _, r := range iface {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '_' || r == '.' || r == ':' || r == '-':
		default:
			return false
		}
	}
	return true
}

// SetDefaultZoneParams 是 zone/set-default 请求参数（§4.4.4）。
type SetDefaultZoneParams struct {
	Zone          string
	ConfirmDanger bool
}

// SetDefaultZone POST /firewall/zone/set-default（admin）。校验顺序（§4.4.4）：
// zone 形态与非空（FW_014）→ 后端可用 → 能力面（FW_013）→ 区域存在（区域清单
// 实况复核 FW_014）→ 目标状态判定（已是默认区域 → changed:false，不执行不记
// 审计 I-20/I-21）→ 面板端口涉险（目标区域在运行态或永久配置下任一
// allowsPanelPort 为 false 或 null 且未确认 → FW_005 hit=zone_switch）→ 双写
// 执行（runtime 失败 FW_007；permanent 失败 FW_008）。审计：
// firewall_zone_default_changed detail={from, to, confirmDanger}。
func (s *Service) SetDefaultZone(ctx context.Context, actor *authsvc.Identity, req SetDefaultZoneParams) (*ZoneSetDefaultData, error) {
	detail := func(from string) map[string]any {
		var f any
		if from != "" {
			f = from
		}
		return map[string]any{"from": f, "to": req.Zone, "confirmDanger": req.ConfirmDanger}
	}
	fail := func(err error, from string) (*ZoneSetDefaultData, error) {
		s.auditMutationObj(ctx, actor, AuditActionZoneDefaultChanged, ObjectTypeZone,
			req.Zone, audit.ResultFailure, withErr(detail(from), err))
		return nil, err
	}
	// ① zone 形态与非空（FW_014）。
	if !validateZoneName(req.Zone) {
		return nil, errcode.ErrFwZoneNotFound
	}
	// ② 后端可用 + 能力面。
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	if !hasCapability(info.Type, CapZone) {
		return nil, errcode.ErrFwFeatureNotSupported
	}
	// ③ 区域存在（区域清单实况复核）。
	runtimeZones, err := s.gw.ListZones(ctx, false)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if !zoneExists(runtimeZones, req.Zone) {
		return nil, errcode.ErrFwZoneNotFound
	}
	// ④ 目标状态判定（已是默认区域 → changed:false 不执行不记审计）。
	current, err := s.gw.DefaultZone(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if current == req.Zone {
		return &ZoneSetDefaultData{Zone: req.Zone, Changed: false}, nil
	}
	// ⑤ 涉险保护（I-19：运行态与永久配置各评估一次，任一 false 或 null 即涉险
	//    ——从严禁漏判 D-17）。
	if e := s.guardZoneSwitch(ctx, runtimeZones, req.Zone, req.ConfirmDanger, "set-default", ""); e != nil {
		return nil, e
	}
	// ⑥ 双写执行（D-18）。
	res, err := s.gw.SetDefaultZone(ctx, req.Zone)
	if err != nil {
		return fail(mapGatewayError(err), current)
	}
	if !res.PermanentOK { // permanent 失败 → FW_008（如实反馈）
		return fail(errcode.ErrFwBackendExecFailed.WithData(ReasonData{Reason: res.Reason}), current)
	}
	if !res.RuntimeOK { // permanent 已写、runtime 应用失败 → FW_007（不回滚，D-08）
		return fail(errcode.ErrFwRuntimeApplyFailed.WithData(DualLayerData{
			Permanent: LayerWritten, Runtime: LayerFailed, Reason: res.Reason}), current)
	}
	// ⑦ 成功审计（changed=false 的未执行调用不记，I-21）。
	s.auditMutationObj(ctx, actor, AuditActionZoneDefaultChanged, ObjectTypeZone,
		req.Zone, audit.ResultSuccess, detail(current))
	return &ZoneSetDefaultData{Zone: req.Zone, Changed: true}, nil
}

// BindInterfaceParams 是 zone/bind-interface 请求参数（§4.4.4）。
type BindInterfaceParams struct {
	Zone          string
	Interface     string
	ConfirmDanger bool
}

// BindInterface POST /firewall/zone/bind-interface（admin）。校验顺序（§4.4.4）：
// zone 形态（FW_014）→ interface 形态与存在于主机网卡清单（FW_015）→ 后端可用
// → 能力面 → 区域存在（FW_014）→ 目标状态判定（网卡已属目标区域 → changed:false）
// → 涉险（同 set-default，data 附 interface）→ 双写。审计：
// firewall_zone_interface_changed detail={interface, from, to, confirmDanger}。
func (s *Service) BindInterface(ctx context.Context, actor *authsvc.Identity, req BindInterfaceParams) (*ZoneBindData, error) {
	detail := func(from *string) map[string]any {
		var f any
		if from != nil {
			f = *from
		}
		return map[string]any{"interface": req.Interface, "from": f, "to": req.Zone,
			"confirmDanger": req.ConfirmDanger}
	}
	fail := func(err error, from *string) (*ZoneBindData, error) {
		s.auditMutationObj(ctx, actor, AuditActionZoneInterfaceChanged, ObjectTypeZone,
			req.Zone, audit.ResultFailure, withErr(detail(from), err))
		return nil, err
	}
	// ① zone / interface 形态（FW_014 / FW_015）。
	if !validateZoneName(req.Zone) {
		return nil, errcode.ErrFwZoneNotFound
	}
	if !validateInterfaceName(req.Interface) {
		return nil, errcode.ErrFwInterfaceNotFound
	}
	// ② 后端可用 + 能力面。
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	if !hasCapability(info.Type, CapZone) {
		return nil, errcode.ErrFwFeatureNotSupported
	}
	// ③ 网卡存在于主机网卡清单（FW_015；netlisten 同源通道，取数失败如实报错）。
	var hostNames []string
	if s.ifaces == nil {
		return nil, errcode.ErrFwInterfaceNotFound
	}
	if hostNames, err = s.ifaces.ListNames(ctx); err != nil {
		return nil, fmt.Errorf("firewall host interfaces: %w", err)
	}
	ifaceFound := false
	for _, n := range hostNames {
		if n == req.Interface {
			ifaceFound = true
			break
		}
	}
	if !ifaceFound {
		return nil, errcode.ErrFwInterfaceNotFound
	}
	// ④ 区域存在（区域清单实况复核）。
	runtimeZones, err := s.gw.ListZones(ctx, false)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if !zoneExists(runtimeZones, req.Zone) {
		return nil, errcode.ErrFwZoneNotFound
	}
	// ⑤ 目标状态判定（网卡已属目标区域 → changed:false 不执行不记审计）。
	from := interfaceZoneOf(runtimeZones, req.Interface)
	if from != nil && *from == req.Zone {
		return &ZoneBindData{Zone: req.Zone, Interface: req.Interface, Changed: false}, nil
	}
	// ⑥ 涉险保护（同 set-default）。
	if e := s.guardZoneSwitch(ctx, runtimeZones, req.Zone, req.ConfirmDanger, "bind-interface", req.Interface); e != nil {
		return nil, e
	}
	// ⑦ 双写执行。
	res, err := s.gw.BindInterface(ctx, req.Zone, req.Interface)
	if err != nil {
		return fail(mapGatewayError(err), from)
	}
	if !res.PermanentOK {
		return fail(errcode.ErrFwBackendExecFailed.WithData(ReasonData{Reason: res.Reason}), from)
	}
	if !res.RuntimeOK {
		return fail(errcode.ErrFwRuntimeApplyFailed.WithData(DualLayerData{
			Permanent: LayerWritten, Runtime: LayerFailed, Reason: res.Reason}), from)
	}
	// ⑧ 成功审计。
	s.auditMutationObj(ctx, actor, AuditActionZoneInterfaceChanged, ObjectTypeZone,
		req.Zone, audit.ResultSuccess, detail(from))
	return &ZoneBindData{Zone: req.Zone, Interface: req.Interface, Changed: true}, nil
}

// guardZoneSwitch 区域维度涉险判定（I-19/D-17：目标区域在运行态与永久配置下
// 任一 allowsPanelPort 为 false 或 null 且未携 confirmDanger=true → FW_005
// hit=zone_switch；确认后放行——保护不阻止操作本身）。
func (s *Service) guardZoneSwitch(ctx context.Context, runtimeZones []firewallx.BackendZone,
	zone string, confirmDanger bool, action, iface string) error {
	if confirmDanger {
		return nil
	}
	port, err := s.panel.GetListenPort()
	if err != nil {
		return fmt.Errorf("firewall panel listen port: %w", err)
	}
	permanentZones, err := s.gw.ListZones(ctx, true)
	if err != nil {
		return mapGatewayError(err)
	}
	for _, layer := range [][]firewallx.BackendZone{runtimeZones, permanentZones} {
		var found *firewallx.BackendZone
		for i := range layer {
			if layer[i].Name == zone {
				found = &layer[i]
				break
			}
		}
		allowed := (*bool)(nil)
		if found != nil {
			allowed = zoneAllowsPanelPort(*found, int(port), newServicePortCache(s))
		}
		if allowed == nil || !*allowed { // false 或 null（无法判定）即涉险
			data := DangerData{
				Hit: HitZoneSwitch, PanelPort: int(port), RulePort: nil,
				Action: action, Zone: &zone, Hint: i18n.T(ctx, DangerHintZoneSwitch, DangerHintZoneSwitchEn),
			}
			if iface != "" {
				data.Interface = &iface
			}
			return errcode.ErrFwPanelPortAtRisk.WithData(data) // FW_005 拒绝不记审计
		}
	}
	return nil
}

// zoneExists 区域存在性（区域清单实况复核，FW_014 判据）。
func zoneExists(zones []firewallx.BackendZone, name string) bool {
	for _, z := range zones {
		if z.Name == name {
			return true
		}
	}
	return false
}

// interfaceZoneOf 网卡当前所属区域（未绑定为 nil=跟随默认区域）。
func interfaceZoneOf(zones []firewallx.BackendZone, iface string) *string {
	for _, z := range zones {
		for _, bound := range z.Interfaces {
			if bound == iface {
				v := z.Name
				return &v
			}
		}
	}
	return nil
}

// derefStrings nil 切片转空切片（JSON [] 非 null——可空字段口径之外的清单
// 字段恒为数组）。
func derefStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

// guardZoneSwitch 依赖的 parseRichRuleText：把适配器侧解析端口富规则的判定
// 收敛在服务层（firewallx.RichRulePortShape——仅取 port/proto/verb 三元组）。
func parseRichRuleText(line string) (struct{ port, proto, verb string }, bool) {
	port, proto, verb, ok := firewallx.RichRulePortShape(line)
	if !ok {
		return struct{ port, proto, verb string }{}, false
	}
	return struct{ port, proto, verb string }{port, proto, verb}, true
}
