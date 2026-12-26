package firewall

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/firewallx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// v12.go 承载 v1.2 六类新对象服务编排（api-firewall.md v1.2，D-21~D-30）：
// 端口转发 / 地址伪装 / ICMP 阻断 / 出站规则 / 地区封禁 / ufw 应用配置规则。
// 通用写校验顺序（D-21/D-30）：参数值域 → 后端可用 → 能力面（FW_013）→
// 存在性/等价性 → 目标状态 → FW_005 → FW_016 → 执行 → 审计。

func (s *Service) simpleBackend(info firewallx.BackendInfo) BackendSimple {
	return BackendSimple{Backend: info.Type, Active: info.Active}
}

func highRiskGuard(ctx context.Context, confirmed bool, action, zh, en string) error {
	if confirmed {
		return nil
	}
	return errcode.ErrFwHighRiskConfirm.WithData(HighRiskData{
		Action: action, Risk: HighRiskFlag, Hint: i18n.T(ctx, zh, en),
	})
}

func validateSinglePort(port string) error {
	if !createPortPattern.MatchString(port) || strings.Contains(port, "-") {
		return errcode.ErrFwInvalidRuleParam
	}
	if _, _, ok := parsePortRange(port); !ok {
		return errcode.ErrFwInvalidRuleParam
	}
	return nil
}

func validateSingleIP(addr string) error {
	if strings.TrimSpace(addr) == "" {
		return nil
	}
	if net.ParseIP(addr) == nil || strings.Contains(addr, "/") {
		return errcode.ErrFwInvalidAddress
	}
	return nil
}

func spansCoverPanel(port string, panelPort int) bool {
	spans, ok := parseRulePortSpans(port)
	return ok && panelPort > 0 && spansCover(spans, panelPort)
}

// ---------- 端口转发 ----------

type ForwardCreateParams struct {
	Port          string
	Protocol      string
	ToPort        string
	ToAddr        string
	ConfirmDanger bool
}

func (s *Service) ForwardRuleList(ctx context.Context) (*ForwardRuleListData, error) {
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	if !hasCapability(info.Type, CapForwardPort) {
		return nil, errcode.ErrFwFeatureNotSupported
	}
	rules, err := s.gw.ListForwardPorts(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	panelPort, err := s.panel.GetListenPort()
	if err != nil {
		return nil, fmt.Errorf("firewall panel listen port: %w", err)
	}
	items := make([]ForwardRuleItem, 0, len(rules))
	for _, r := range rules {
		items = append(items, ForwardRuleItem{
			RuleKey: r.RuleKey, SourcePort: r.SourcePort, Protocol: r.Protocol,
			ToPort: r.ToPort, ToAddr: r.ToAddr, RawSpec: r.RawSpec,
			IsPanelPort: spansCoverPanel(r.SourcePort, int(panelPort)),
		})
	}
	return &ForwardRuleListData{Items: items, Total: len(items),
		Backend: s.backendSummary(ctx, info), GeneratedAt: s.now()}, nil
}

func (s *Service) CreateForwardRule(ctx context.Context, actor *authsvc.Identity, req ForwardCreateParams) (*ForwardRuleCreateData, error) {
	if e := validatePort(req.Port); e != nil {
		return nil, e
	}
	if e := validateProtocol(req.Protocol); e != nil {
		return nil, e
	}
	if e := validateSinglePort(req.ToPort); e != nil {
		return nil, e
	}
	if e := validateSingleIP(req.ToAddr); e != nil {
		return nil, e
	}
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	if !hasCapability(info.Type, CapForwardPort) {
		return nil, errcode.ErrFwFeatureNotSupported
	}
	// 等价性（FW_006）前置（D-21 顺序：存在性/等价性先于 FW_005/FW_016）。
	rules, err := s.gw.ListForwardPorts(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	for _, r := range rules {
		toAddr := ""
		if r.ToAddr != nil {
			toAddr = *r.ToAddr
		}
		if strings.ReplaceAll(r.SourcePort, ":", "-") == strings.ReplaceAll(req.Port, ":", "-") &&
			r.Protocol == req.Protocol && r.ToPort == req.ToPort && toAddr == req.ToAddr {
			return nil, errcode.ErrFwRuleAlreadyExists
		}
	}
	panelPort, err := s.panel.GetListenPort()
	if err != nil {
		return nil, fmt.Errorf("firewall panel listen port: %w", err)
	}
	summary := s.backendSummary(ctx, info)
	// FW_005 端口维度：来源端口命中面板端口（先报 FW_005）。
	if spansCoverPanel(req.Port, int(panelPort)) && !req.ConfirmDanger {
		return nil, errcode.ErrFwPanelPortAtRisk.WithData(DangerData{
			Hit: HitPanelPort, PanelPort: int(panelPort), RulePort: &req.Port,
			Action: "create", Hint: i18n.T(ctx, DangerHint, DangerHintEn), Zone: summary.Zone,
		})
	}
	// FW_016 高风险确认。
	if err := highRiskGuard(ctx, req.ConfirmDanger, RiskActionForwardAdd, HighRiskHintForwardAdd, HighRiskHintForwardAddEn); err != nil {
		return nil, err
	}
	detail := map[string]any{
		"sourcePort": req.Port, "protocol": req.Protocol, "toPort": req.ToPort, "toAddr": nil,
	}
	if req.ToAddr != "" {
		detail["toAddr"] = req.ToAddr
	}
	fail := func(err error) (*ForwardRuleCreateData, error) {
		s.auditMutationObj(ctx, actor, AuditActionForwardRuleCreated, ObjectTypeForwardRule,
			resRuleKeyOr("forward", req), audit.ResultFailure, withErr(detail, err))
		return nil, err
	}
	res, err := s.gw.AddForwardPort(ctx, firewallx.ForwardSpec{
		Port: req.Port, Protocol: req.Protocol, ToPort: req.ToPort, ToAddr: req.ToAddr,
	})
	if err != nil {
		if errors.Is(err, firewallx.ErrAlreadyExists) {
			return nil, errcode.ErrFwRuleAlreadyExists
		}
		if errors.Is(err, firewallx.ErrNoBackend) || errors.Is(err, firewallx.ErrNotActive) {
			return nil, mapGatewayError(err)
		}
		return fail(errcode.ErrFwBackendExecFailed.WithData(ReasonData{Reason: err.Error()}))
	}
	if !res.PermanentOK || !res.RuntimeOK {
		return fail(errcode.ErrFwRuntimeApplyFailed.WithData(DualLayerData{
			Permanent: LayerWritten, Runtime: LayerFailed, Reason: res.Reason}))
	}
	var toAddrPtr *string
	if req.ToAddr != "" {
		v := req.ToAddr
		toAddrPtr = &v
	}
	s.auditMutationObj(ctx, actor, AuditActionForwardRuleCreated, ObjectTypeForwardRule,
		res.RuleKey, audit.ResultSuccess, detail)
	return &ForwardRuleCreateData{RuleKey: res.RuleKey, SourcePort: req.Port, Protocol: req.Protocol,
		ToPort: req.ToPort, ToAddr: toAddrPtr}, nil
}

func resRuleKeyOr(prefix string, req ForwardCreateParams) string {
	return prefix + ":" + req.Port + "/" + req.Protocol
}

func (s *Service) DeleteForwardRule(ctx context.Context, actor *authsvc.Identity, ruleKey string, confirmDanger bool) (*DeleteData, error) {
	if strings.TrimSpace(ruleKey) == "" {
		return nil, errcode.ErrFwInvalidRuleParam
	}
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	if !hasCapability(info.Type, CapForwardPort) {
		return nil, errcode.ErrFwFeatureNotSupported
	}
	rules, err := s.gw.ListForwardPorts(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	var target *firewallx.BackendForwardRule
	for i := range rules {
		if rules[i].RuleKey == ruleKey {
			target = &rules[i]
			break
		}
	}
	if target == nil {
		return nil, errcode.ErrFwRuleNotFound
	}
	panelPort, err := s.panel.GetListenPort()
	if err != nil {
		return nil, fmt.Errorf("firewall panel listen port: %w", err)
	}
	summary := s.backendSummary(ctx, info)
	srcPort := strings.ReplaceAll(target.SourcePort, ":", "-")
	if spansCoverPanel(srcPort, int(panelPort)) && !confirmDanger {
		return nil, errcode.ErrFwPanelPortAtRisk.WithData(DangerData{
			Hit: HitPanelPort, PanelPort: int(panelPort), RulePort: &srcPort,
			Action: "delete", Hint: i18n.T(ctx, DangerHint, DangerHintEn), Zone: summary.Zone,
		})
	}
	if err := highRiskGuard(ctx, confirmDanger, RiskActionForwardDelete, HighRiskHintForwardDel, HighRiskHintForwardDelEn); err != nil {
		return nil, err
	}
	fail := func(err error) (*DeleteData, error) {
		s.auditMutationObj(ctx, actor, AuditActionForwardRuleDeleted, ObjectTypeForwardRule,
			ruleKey, audit.ResultFailure, withErr(map[string]any{"ruleKey": ruleKey}, err))
		return nil, err
	}
	res, err := s.gw.DeleteForwardPort(ctx, ruleKey)
	if err != nil {
		if errors.Is(err, firewallx.ErrRuleNotFound) {
			return nil, errcode.ErrFwRuleNotFound
		}
		if errors.Is(err, firewallx.ErrNoBackend) || errors.Is(err, firewallx.ErrNotActive) {
			return nil, mapGatewayError(err)
		}
		return fail(errcode.ErrFwBackendExecFailed.WithData(ReasonData{Reason: err.Error()}))
	}
	if !res.PermanentOK || !res.RuntimeOK {
		return fail(errcode.ErrFwRuntimeApplyFailed.WithData(DualLayerData{
			Permanent: LayerWritten, Runtime: LayerFailed, Reason: res.Reason}))
	}
	s.auditMutationObj(ctx, actor, AuditActionForwardRuleDeleted, ObjectTypeForwardRule,
		ruleKey, audit.ResultSuccess, map[string]any{"ruleKey": ruleKey})
	return &DeleteData{Deleted: true, RuleKey: ruleKey}, nil
}

// ---------- 地址伪装 ----------

func (s *Service) MasqueradeStatus(ctx context.Context) (*MasqueradeStatusData, error) {
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	if !hasCapability(info.Type, CapMasquerade) {
		return nil, errcode.ErrFwFeatureNotSupported
	}
	enabled, err := s.gw.QueryMasquerade(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	return &MasqueradeStatusData{Enabled: enabled, Backend: s.simpleBackend(info), GeneratedAt: s.now()}, nil
}

func (s *Service) SetMasquerade(ctx context.Context, actor *authsvc.Identity, enabled, confirmDanger bool) (*MasqueradeSetData, error) {
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	if !hasCapability(info.Type, CapMasquerade) {
		return nil, errcode.ErrFwFeatureNotSupported
	}
	current, err := s.gw.QueryMasquerade(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if current == enabled {
		return &MasqueradeSetData{Enabled: enabled, Changed: false}, nil // 幂等：不执行不记审计不要求确认
	}
	riskAction, zh, en := RiskActionMasqueradeOn, HighRiskHintMasqEnable, HighRiskHintMasqEn
	auditAction := AuditActionMasqueradeEnabled
	if !enabled {
		riskAction, zh, en = RiskActionMasqueradeOff, HighRiskHintMasqDisable, HighRiskHintMasqDisEn
		auditAction = AuditActionMasqueradeDisabled
	}
	if err := highRiskGuard(ctx, confirmDanger, riskAction, zh, en); err != nil {
		return nil, err
	}
	zone := ""
	summary := s.backendSummary(ctx, info)
	if summary.Zone != nil {
		zone = *summary.Zone
	}
	fail := func(err error) (*MasqueradeSetData, error) {
		s.auditMutationObj(ctx, actor, auditAction, ObjectTypeMasqueradeState,
			zone, audit.ResultFailure, withErr(map[string]any{"enabled": enabled, "changed": true}, err))
		return nil, err
	}
	res, err := s.gw.SetMasquerade(ctx, enabled)
	if err != nil {
		if errors.Is(err, firewallx.ErrNoBackend) || errors.Is(err, firewallx.ErrNotActive) {
			return nil, mapGatewayError(err)
		}
		return fail(errcode.ErrFwBackendExecFailed.WithData(ReasonData{Reason: err.Error()}))
	}
	if !res.PermanentOK || !res.RuntimeOK {
		return fail(errcode.ErrFwRuntimeApplyFailed.WithData(DualLayerData{
			Permanent: LayerWritten, Runtime: LayerFailed, Reason: res.Reason}))
	}
	s.auditMutationObj(ctx, actor, auditAction, ObjectTypeMasqueradeState,
		zone, audit.ResultSuccess, map[string]any{"enabled": enabled, "changed": true})
	return &MasqueradeSetData{Enabled: enabled, Changed: true}, nil
}

// ---------- ICMP 阻断 ----------

func (s *Service) IcmpRuleList(ctx context.Context) (*IcmpRuleListData, error) {
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	if !hasCapability(info.Type, CapIcmpBlock) {
		return nil, errcode.ErrFwFeatureNotSupported
	}
	blocks, err := s.gw.ListIcmpBlocks(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	available, err := s.gw.AvailableIcmpTypes(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	items := make([]IcmpRuleItem, 0, len(blocks))
	for _, t := range blocks {
		items = append(items, IcmpRuleItem{RuleKey: "icmp:" + t, IcmpType: t, RawSpec: t})
	}
	return &IcmpRuleListData{Items: items, Total: len(items), AvailableTypes: available,
		Backend: s.simpleBackend(info), GeneratedAt: s.now()}, nil
}

func (s *Service) CreateIcmpRule(ctx context.Context, actor *authsvc.Identity, icmpType string, confirmDanger bool) (*IcmpRuleCreateData, error) {
	_ = confirmDanger
	icmpType = strings.TrimSpace(icmpType)
	if icmpType == "" {
		return nil, errcode.ErrFwIcmpTypeInvalid.WithData(map[string]any{"icmpType": icmpType})
	}
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	if !hasCapability(info.Type, CapIcmpBlock) {
		return nil, errcode.ErrFwFeatureNotSupported
	}
	available, err := s.gw.AvailableIcmpTypes(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	found := false
	for _, t := range available {
		if t == icmpType {
			found = true
			break
		}
	}
	if !found {
		return nil, errcode.ErrFwIcmpTypeInvalid.WithData(map[string]any{"icmpType": icmpType})
	}
	blocks, err := s.gw.ListIcmpBlocks(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	for _, t := range blocks {
		if t == icmpType {
			return nil, errcode.ErrFwRuleAlreadyExists
		}
	}
	detail := map[string]any{"icmpType": icmpType}
	fail := func(err error) (*IcmpRuleCreateData, error) {
		s.auditMutationObj(ctx, actor, AuditActionIcmpRuleCreated, ObjectTypeIcmpRule,
			"icmp:"+icmpType, audit.ResultFailure, withErr(detail, err))
		return nil, err
	}
	res, err := s.gw.AddIcmpBlock(ctx, icmpType)
	if err != nil {
		if errors.Is(err, firewallx.ErrAlreadyExists) {
			return nil, errcode.ErrFwRuleAlreadyExists
		}
		if errors.Is(err, firewallx.ErrNoBackend) || errors.Is(err, firewallx.ErrNotActive) {
			return nil, mapGatewayError(err)
		}
		return fail(errcode.ErrFwBackendExecFailed.WithData(ReasonData{Reason: err.Error()}))
	}
	if !res.PermanentOK || !res.RuntimeOK {
		return fail(errcode.ErrFwRuntimeApplyFailed.WithData(DualLayerData{
			Permanent: LayerWritten, Runtime: LayerFailed, Reason: res.Reason}))
	}
	s.auditMutationObj(ctx, actor, AuditActionIcmpRuleCreated, ObjectTypeIcmpRule,
		res.RuleKey, audit.ResultSuccess, detail)
	return &IcmpRuleCreateData{RuleKey: res.RuleKey, IcmpType: icmpType}, nil
}

func (s *Service) DeleteIcmpRule(ctx context.Context, actor *authsvc.Identity, ruleKey string, confirmDanger bool) (*DeleteData, error) {
	_ = confirmDanger
	if strings.TrimSpace(ruleKey) == "" {
		return nil, errcode.ErrFwInvalidRuleParam
	}
	icmpType := strings.TrimPrefix(ruleKey, "icmp:")
	if !strings.HasPrefix(ruleKey, "icmp:") || icmpType == "" {
		return nil, errcode.ErrFwIcmpTypeInvalid.WithData(map[string]any{"icmpType": ruleKey})
	}
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	if !hasCapability(info.Type, CapIcmpBlock) {
		return nil, errcode.ErrFwFeatureNotSupported
	}
	blocks, err := s.gw.ListIcmpBlocks(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	found := false
	for _, t := range blocks {
		if t == icmpType {
			found = true
			break
		}
	}
	if !found {
		return nil, errcode.ErrFwRuleNotFound
	}
	fail := func(err error) (*DeleteData, error) {
		s.auditMutationObj(ctx, actor, AuditActionIcmpRuleDeleted, ObjectTypeIcmpRule,
			ruleKey, audit.ResultFailure, withErr(map[string]any{"ruleKey": ruleKey, "icmpType": icmpType}, err))
		return nil, err
	}
	res, err := s.gw.DeleteIcmpBlock(ctx, icmpType)
	if err != nil {
		if errors.Is(err, firewallx.ErrRuleNotFound) {
			return nil, errcode.ErrFwRuleNotFound
		}
		if errors.Is(err, firewallx.ErrNoBackend) || errors.Is(err, firewallx.ErrNotActive) {
			return nil, mapGatewayError(err)
		}
		return fail(errcode.ErrFwBackendExecFailed.WithData(ReasonData{Reason: err.Error()}))
	}
	if !res.PermanentOK || !res.RuntimeOK {
		return fail(errcode.ErrFwRuntimeApplyFailed.WithData(DualLayerData{
			Permanent: LayerWritten, Runtime: LayerFailed, Reason: res.Reason}))
	}
	s.auditMutationObj(ctx, actor, AuditActionIcmpRuleDeleted, ObjectTypeIcmpRule,
		ruleKey, audit.ResultSuccess, map[string]any{"ruleKey": ruleKey, "icmpType": icmpType})
	return &DeleteData{Deleted: true, RuleKey: ruleKey}, nil
}

// ---------- 出站规则 ----------

type OutboundCreateParams struct {
	Port          string
	Protocol      string
	Destination   string
	Action        string
	ConfirmDanger bool
}

func (s *Service) OutboundRuleList(ctx context.Context) (*OutboundRuleListData, error) {
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	if !hasCapability(info.Type, CapOutboundRule) {
		return nil, errcode.ErrFwFeatureNotSupported
	}
	rules, err := s.gw.ListOutboundRules(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	items := make([]OutboundRuleItem, 0, len(rules))
	for _, r := range rules {
		items = append(items, OutboundRuleItem{
			RuleKey: r.RuleKey, Port: r.Port, Protocol: r.Protocol,
			Destination: r.Destination, Action: r.Action, RawSpec: r.RawSpec,
		})
	}
	return &OutboundRuleListData{Items: items, Total: len(items),
		Backend: s.backendSummary(ctx, info), GeneratedAt: s.now()}, nil
}

func (s *Service) CreateOutboundRule(ctx context.Context, actor *authsvc.Identity, req OutboundCreateParams) (*OutboundRuleCreateData, error) {
	if e := validatePort(req.Port); e != nil {
		return nil, e
	}
	if e := validateProtocol(req.Protocol); e != nil {
		return nil, e
	}
	if !validTriActions[req.Action] {
		return nil, errcode.ErrFwInvalidRuleParam
	}
	if e := validateSource(req.Destination); e != nil {
		return nil, e
	}
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	if !hasCapability(info.Type, CapOutboundRule) {
		return nil, errcode.ErrFwFeatureNotSupported
	}
	rules, err := s.gw.ListOutboundRules(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	for _, r := range rules {
		dest := ""
		if r.Destination != nil {
			dest = *r.Destination
		}
		if r.Port == req.Port && r.Protocol == req.Protocol && dest == req.Destination && r.Action == req.Action {
			return nil, errcode.ErrFwRuleAlreadyExists
		}
	}
	detail := map[string]any{
		"port": req.Port, "protocol": req.Protocol, "destination": nil, "action": req.Action,
	}
	if req.Destination != "" {
		detail["destination"] = req.Destination
	}
	fail := func(err error) (*OutboundRuleCreateData, error) {
		s.auditMutationObj(ctx, actor, AuditActionOutboundRuleCreated, ObjectTypeOutboundRule,
			"outbound:"+req.Port+"/"+req.Protocol, audit.ResultFailure, withErr(detail, err))
		return nil, err
	}
	res, err := s.gw.AddOutboundRule(ctx, firewallx.OutboundSpec{
		Port: req.Port, Protocol: req.Protocol, Destination: req.Destination, Action: req.Action,
	})
	if err != nil {
		if errors.Is(err, firewallx.ErrAlreadyExists) {
			return nil, errcode.ErrFwRuleAlreadyExists
		}
		if errors.Is(err, firewallx.ErrNoBackend) || errors.Is(err, firewallx.ErrNotActive) {
			return nil, mapGatewayError(err)
		}
		return fail(errcode.ErrFwBackendExecFailed.WithData(ReasonData{Reason: err.Error()}))
	}
	if !res.PermanentOK || !res.RuntimeOK {
		return fail(errcode.ErrFwRuntimeApplyFailed.WithData(DualLayerData{
			Permanent: LayerWritten, Runtime: LayerFailed, Reason: res.Reason}))
	}
	var destPtr *string
	if req.Destination != "" {
		v := req.Destination
		destPtr = &v
	}
	s.auditMutationObj(ctx, actor, AuditActionOutboundRuleCreated, ObjectTypeOutboundRule,
		res.RuleKey, audit.ResultSuccess, detail)
	return &OutboundRuleCreateData{RuleKey: res.RuleKey, Port: req.Port, Protocol: req.Protocol,
		Destination: destPtr, Action: req.Action}, nil
}

func (s *Service) DeleteOutboundRule(ctx context.Context, actor *authsvc.Identity, ruleKey string, confirmDanger bool) (*DeleteData, error) {
	_ = confirmDanger
	if strings.TrimSpace(ruleKey) == "" {
		return nil, errcode.ErrFwInvalidRuleParam
	}
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	if !hasCapability(info.Type, CapOutboundRule) {
		return nil, errcode.ErrFwFeatureNotSupported
	}
	rules, err := s.gw.ListOutboundRules(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	found := false
	for _, r := range rules {
		if r.RuleKey == ruleKey {
			found = true
			break
		}
	}
	if !found {
		return nil, errcode.ErrFwRuleNotFound
	}
	fail := func(err error) (*DeleteData, error) {
		s.auditMutationObj(ctx, actor, AuditActionOutboundRuleDeleted, ObjectTypeOutboundRule,
			ruleKey, audit.ResultFailure, withErr(map[string]any{"ruleKey": ruleKey}, err))
		return nil, err
	}
	res, err := s.gw.DeleteOutboundRule(ctx, ruleKey)
	if err != nil {
		if errors.Is(err, firewallx.ErrRuleNotFound) {
			return nil, errcode.ErrFwRuleNotFound
		}
		if errors.Is(err, firewallx.ErrNoBackend) || errors.Is(err, firewallx.ErrNotActive) {
			return nil, mapGatewayError(err)
		}
		return fail(errcode.ErrFwBackendExecFailed.WithData(ReasonData{Reason: err.Error()}))
	}
	if !res.PermanentOK || !res.RuntimeOK {
		return fail(errcode.ErrFwRuntimeApplyFailed.WithData(DualLayerData{
			Permanent: LayerWritten, Runtime: LayerFailed, Reason: res.Reason}))
	}
	s.auditMutationObj(ctx, actor, AuditActionOutboundRuleDeleted, ObjectTypeOutboundRule,
		ruleKey, audit.ResultSuccess, map[string]any{"ruleKey": ruleKey})
	return &DeleteData{Deleted: true, RuleKey: ruleKey}, nil
}

// ---------- 地区封禁 ----------

func countryName(ctx context.Context, c Country) string {
	return i18n.T(ctx, c.NameZh, c.NameEn)
}

func (s *Service) geoListItems(ctx context.Context, rules []string, panelPort int) []GeoRuleItem {
	byCC := map[string]*GeoRuleItem{}
	order := []string{}
	for _, line := range rules {
		cc, ipv6, ok := firewallx.GeoRuleLine(line)
		if !ok {
			continue
		}
		item, exists := byCC[cc]
		if !exists {
			country, _ := LookupCountry(cc)
			item = &GeoRuleItem{RuleKey: "geo:" + cc, CountryCode: cc,
				CountryName: countryName(ctx, country), RawSpec: line}
			byCC[cc] = item
			order = append(order, cc)
		}
		if !ipv6 && item.V4EntryCount == nil {
			if n, err := s.gw.IpSetEntries(ctx, "dougong-geo-"+strings.ToLower(cc)); err == nil {
				v := n
				item.V4EntryCount = &v
			}
			item.RawSpec = line
		}
		if ipv6 && item.V6EntryCount == nil {
			if n, err := s.gw.IpSetEntries(ctx, "dougong-geo-"+strings.ToLower(cc)+"-v6"); err == nil {
				v := n
				item.V6EntryCount = &v
			}
		}
	}
	_ = panelPort
	sort.Strings(order)
	items := make([]GeoRuleItem, 0, len(order))
	for _, cc := range order {
		items = append(items, *byCC[cc])
	}
	return items
}

func (s *Service) GeoRuleList(ctx context.Context) (*GeoRuleListData, error) {
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	if !hasCapability(info.Type, CapGeoBlock) {
		return nil, errcode.ErrFwFeatureNotSupported
	}
	rules, err := s.gw.ListGeoCidrs(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	items := s.geoListItems(ctx, rules, 0)
	countries := make([]CountryOption, 0, len(firewallCountryCodes))
	for _, c := range firewallCountryCodes {
		countries = append(countries, CountryOption{Code: c.Code, Name: countryName(ctx, c)})
	}
	return &GeoRuleListData{Items: items, Total: len(items),
		AvailableCountries: countries, Backend: s.backendSummary(ctx, info), GeneratedAt: s.now()}, nil
}

func (s *Service) geoGuardClient(ctx context.Context, cs ClientSource, cc string, cidrs []string,
	operation string, confirmDanger bool, zone *string) error {
	if confirmDanger {
		return nil
	}
	hit := false
	var clientIP *string
	if !s.sourceAttributable(cs) {
		hit = true // 无法归因到具体访客地址：从严
	} else if len(cidrs) == 0 || geoCidrsCoverIP(cidrs, cs.ClientIP) {
		hit = true
		if cs.ClientIP != "" {
			v := cs.ClientIP
			clientIP = &v
		}
	}
	if !hit {
		return nil
	}
	return errcode.ErrFwPanelPortAtRisk.WithData(DangerData{
		Hit: HitClientSource, PanelPort: 0, RulePort: nil, Action: operation,
		Hint:        i18n.T(ctx, DangerHintGeo, DangerHintGeoEn),
		CountryCode: &cc, ClientIP: clientIP, Zone: zone,
	})
}

func (s *Service) GeoRuleCreate(ctx context.Context, actor *authsvc.Identity, cs ClientSource, countryCode string, confirmDanger bool) (*GeoRuleCreateData, error) {
	cc := strings.ToUpper(strings.TrimSpace(countryCode))
	country, ok := LookupCountry(cc)
	if !ok {
		return nil, errcode.ErrFwInvalidCountryCode.WithData(map[string]any{"countryCode": countryCode})
	}
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	if !hasCapability(info.Type, CapGeoBlock) {
		return nil, errcode.ErrFwFeatureNotSupported
	}
	existing, err := s.gw.ListGeoCidrs(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	for _, line := range existing {
		if ecc, _, ok := firewallx.GeoRuleLine(line); ok && ecc == cc {
			return nil, errcode.ErrFwRuleAlreadyExists
		}
	}
	cidrs, ferr := s.fetchGeoCidrs(ctx, cc, true)
	if ferr != nil {
		return nil, errcode.ErrFwGeoSourceFailed.WithData(map[string]any{
			"countryCode": cc,
			"reason": i18n.T(ctx, "国家地址段列表拉取或校验失败："+firstLineOf(ferr.Error()),
				"Failed to fetch or validate the country address list: "+firstLineOf(ferr.Error()))})
	}
	v4, v6 := splitGeoFamilies(cidrs)
	if len(v4) == 0 && len(v6) == 0 {
		return nil, errcode.ErrFwGeoSourceFailed.WithData(map[string]any{
			"countryCode": cc, "reason": i18n.T(ctx, "地址段列表为空", "The address list is empty")})
	}
	summary := s.backendSummary(ctx, info)
	if err := s.geoGuardClient(ctx, cs, cc, cidrs, "create", confirmDanger, summary.Zone); err != nil {
		return nil, err
	}
	if err := highRiskGuard(ctx, confirmDanger, RiskActionGeoAdd, HighRiskHintGeoAdd, HighRiskHintGeoAddEn); err != nil {
		return nil, err
	}
	// 校验后缓存（临时文件 + rename 原子写，0600）。
	if werr := s.writeGeoCache(cc, cidrs); werr != nil {
		return nil, errcode.ErrFwBackendExecFailed.WithData(ReasonData{
			Reason: i18n.T(ctx, "写入地区地址段缓存失败："+werr.Error(),
				"Failed to write the country address cache: "+werr.Error())})
	}
	totalV4, totalV6 := len(v4), len(v6)
	detail := map[string]any{"countryCode": cc, "v4EntryCount": totalV4, "v6EntryCount": totalV6}
	ruleKey := "geo:" + cc
	var writtenSets []string
	var writtenRules [][2]any // {set, ipv6}
	rollback := func() (residue bool) {
		for _, wr := range writtenRules {
			set := wr[0].(string)
			ipv6 := wr[1].(bool)
			if _, rerr := s.gw.DeleteGeoDropRule(ctx, set, ipv6); rerr != nil {
				residue = true
			}
		}
		for _, set := range writtenSets {
			if _, rerr := s.gw.DeleteIpSet(ctx, set); rerr != nil {
				residue = true
			}
		}
		return residue
	}
	fail := func(err *errcode.Error) (*GeoRuleCreateData, error) {
		s.auditMutationObj(ctx, actor, AuditActionGeoRuleCreated, ObjectTypeGeoRule,
			ruleKey, audit.ResultFailure, withErr(detail, err))
		return nil, err
	}
	writeSet := func(setName, family string, entries []string) (runtimeOK bool, err *errcode.Error) {
		dir := filepath.Dir(s.geoCachePath(cc))
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return false, errcode.ErrFwBackendExecFailed.WithData(ReasonData{Reason: err.Error()})
		}
		tmp, terr := os.CreateTemp(dir, ".geo-cidr-*.txt")
		if terr != nil {
			return false, errcode.ErrFwBackendExecFailed.WithData(ReasonData{Reason: terr.Error()})
		}
		tmpName := tmp.Name()
		defer func() { _ = os.Remove(tmpName) }()
		_, werr := tmp.WriteString(strings.Join(entries, "\n") + "\n")
		cerr := tmp.Close()
		if werr != nil || cerr != nil {
			return false, errcode.ErrFwBackendExecFailed.WithData(ReasonData{Reason: "write cidr temp file failed"})
		}
		res, rerr := s.gw.CreateIpSet(ctx, setName, family, tmpName)
		if rerr != nil {
			writtenSets = append(writtenSets, setName)
			rb := rollback()
			msg := "write ipset failed: " + rerr.Error()
			if rb {
				msg += " (some permanent entries may remain)"
			}
			return false, errcode.ErrFwBackendExecFailed.WithData(ReasonData{Reason: msg})
		}
		writtenSets = append(writtenSets, setName)
		return res.PermanentOK && res.RuntimeOK, nil
	}
	if len(v4) > 0 {
		set := "dougong-geo-" + strings.ToLower(cc)
		rtOK, werr := writeSet(set, "ipv4", v4)
		if werr != nil {
			return fail(werr)
		}
		res, rerr := s.gw.AddGeoDropRule(ctx, set, false)
		if rerr != nil {
			if errors.Is(rerr, firewallx.ErrAlreadyExists) {
				return nil, errcode.ErrFwRuleAlreadyExists
			}
			rb := rollback()
			msg := "write geo rule failed: " + rerr.Error()
			if rb {
				msg += " (some permanent entries may remain)"
			}
			return fail(errcode.ErrFwBackendExecFailed.WithData(ReasonData{Reason: msg}))
		}
		writtenRules = append(writtenRules, [2]any{set, false})
		rtOK = rtOK && res.PermanentOK && res.RuntimeOK
		if !rtOK {
			return fail(errcode.ErrFwRuntimeApplyFailed.WithData(DualLayerData{
				Permanent: LayerWritten, Runtime: LayerFailed, Reason: "runtime apply failed for geo ipset/rule"}))
		}
	}
	if len(v6) > 0 {
		set := "dougong-geo-" + strings.ToLower(cc) + "-v6"
		rtOK, werr := writeSet(set, "ipv6", v6)
		if werr != nil {
			return fail(werr)
		}
		res, rerr := s.gw.AddGeoDropRule(ctx, set, true)
		if rerr != nil {
			if errors.Is(rerr, firewallx.ErrAlreadyExists) {
				return nil, errcode.ErrFwRuleAlreadyExists
			}
			rb := rollback()
			msg := "write geo rule failed: " + rerr.Error()
			if rb {
				msg += " (some permanent entries may remain)"
			}
			return fail(errcode.ErrFwBackendExecFailed.WithData(ReasonData{Reason: msg}))
		}
		writtenRules = append(writtenRules, [2]any{set, true})
		rtOK = rtOK && res.PermanentOK && res.RuntimeOK
		if !rtOK {
			return fail(errcode.ErrFwRuntimeApplyFailed.WithData(DualLayerData{
				Permanent: LayerWritten, Runtime: LayerFailed, Reason: "runtime apply failed for geo ipset/rule"}))
		}
	}
	s.auditMutationObj(ctx, actor, AuditActionGeoRuleCreated, ObjectTypeGeoRule,
		ruleKey, audit.ResultSuccess, detail)
	return &GeoRuleCreateData{RuleKey: ruleKey, CountryCode: cc, CountryName: countryName(ctx, country),
		V4EntryCount: totalV4, V6EntryCount: totalV6}, nil
}

func (s *Service) GeoRuleDelete(ctx context.Context, actor *authsvc.Identity, cs ClientSource, ruleKey string, confirmDanger bool) (*DeleteData, error) {
	if strings.TrimSpace(ruleKey) == "" {
		return nil, errcode.ErrFwInvalidRuleParam
	}
	cc := strings.ToUpper(strings.TrimPrefix(ruleKey, "geo:"))
	country, ok := LookupCountry(cc)
	if !strings.HasPrefix(ruleKey, "geo:") || !ok {
		return nil, errcode.ErrFwRuleNotFound
	}
	ruleKey = "geo:" + cc
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	if !hasCapability(info.Type, CapGeoBlock) {
		return nil, errcode.ErrFwFeatureNotSupported
	}
	rules, err := s.gw.ListGeoCidrs(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	hasV4, hasV6 := false, false
	for _, line := range rules {
		if rcc, ipv6, ok := firewallx.GeoRuleLine(line); ok && rcc == cc {
			if ipv6 {
				hasV6 = true
			} else {
				hasV4 = true
			}
		}
	}
	if !hasV4 && !hasV6 {
		return nil, errcode.ErrFwRuleNotFound
	}
	// FW_005 来源维度：读取缓存/拉取 CIDR 判定是否覆盖当前请求者（失败从严）。
	var cidrs []string
	if cached, ok := s.readGeoCache(cc); ok {
		cidrs = cached
	} else if fetched, ferr := s.fetchGeoCidrs(ctx, cc, true); ferr == nil {
		cidrs = fetched
	}
	summary := s.backendSummary(ctx, info)
	if err := s.geoGuardClient(ctx, cs, cc, cidrs, "delete", confirmDanger, summary.Zone); err != nil {
		return nil, err
	}
	if err := highRiskGuard(ctx, confirmDanger, RiskActionGeoDelete, HighRiskHintGeoDel, HighRiskHintGeoDelEn); err != nil {
		return nil, err
	}
	detail := map[string]any{"ruleKey": ruleKey, "countryCode": cc}
	fail := func(err *errcode.Error) (*DeleteData, error) {
		s.auditMutationObj(ctx, actor, AuditActionGeoRuleDeleted, ObjectTypeGeoRule,
			ruleKey, audit.ResultFailure, withErr(detail, err))
		return nil, err
	}
	sets := []string{}
	if hasV4 {
		sets = append(sets, "dougong-geo-"+strings.ToLower(cc))
	}
	if hasV6 {
		sets = append(sets, "dougong-geo-"+strings.ToLower(cc)+"-v6")
	}
	runtimeFailed := false
	for _, set := range sets {
		ipv6 := strings.HasSuffix(set, "-v6")
		res, derr := s.gw.DeleteGeoDropRule(ctx, set, ipv6)
		if derr != nil && !errors.Is(derr, firewallx.ErrRuleNotFound) {
			if errors.Is(derr, firewallx.ErrNoBackend) || errors.Is(derr, firewallx.ErrNotActive) {
				return nil, mapGatewayError(derr)
			}
			return fail(errcode.ErrFwBackendExecFailed.WithData(ReasonData{Reason: derr.Error()}))
		}
		if derr == nil && (!res.PermanentOK || !res.RuntimeOK) {
			runtimeFailed = true
		}
	}
	for _, set := range sets {
		res, derr := s.gw.DeleteIpSet(ctx, set)
		if derr != nil && !errors.Is(derr, firewallx.ErrRuleNotFound) {
			if errors.Is(derr, firewallx.ErrNoBackend) || errors.Is(derr, firewallx.ErrNotActive) {
				return nil, mapGatewayError(derr)
			}
			return fail(errcode.ErrFwBackendExecFailed.WithData(ReasonData{Reason: derr.Error()}))
		}
		if derr == nil && (!res.PermanentOK || !res.RuntimeOK) {
			runtimeFailed = true
		}
	}
	if runtimeFailed {
		return fail(errcode.ErrFwRuntimeApplyFailed.WithData(DualLayerData{
			Permanent: LayerWritten, Runtime: LayerFailed, Reason: "runtime removal failed for geo rule/ipset"}))
	}
	s.auditMutationObj(ctx, actor, AuditActionGeoRuleDeleted, ObjectTypeGeoRule,
		ruleKey, audit.ResultSuccess, detail)
	_ = country
	return &DeleteData{Deleted: true, RuleKey: ruleKey}, nil
}

// ---------- ufw 应用配置规则 ----------

type AppCreateParams struct {
	App           string
	Source        string
	Action        string
	ConfirmDanger bool
}

func appRulePanelPortCovers(s *Service, app string, panelPort int) *bool {
	if panelPort <= 0 {
		f := false
		return &f
	}
	specs, err := s.gw.AppProfilePorts(context.Background(), app)
	if err != nil {
		return nil // 解析失败=无法判定（从严）
	}
	for _, sp := range specs {
		spans, ok := parseRulePortSpans(sp.Port)
		if !ok {
			return nil
		}
		if spansCover(spans, panelPort) {
			t := true
			return &t
		}
	}
	f := false
	return &f
}

func (s *Service) AppRuleList(ctx context.Context) (*AppRuleListData, error) {
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	if !hasCapability(info.Type, CapAppRule) {
		return nil, errcode.ErrFwFeatureNotSupported
	}
	rules, err := s.gw.ListAppRules(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	apps, err := s.gw.AvailableAppProfiles(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	panelPort, err := s.panel.GetListenPort()
	if err != nil {
		return nil, fmt.Errorf("firewall panel listen port: %w", err)
	}
	cache := map[string]*bool{}
	items := make([]AppRuleItem, 0, len(rules))
	for _, r := range rules {
		marked, ok := cache[r.App]
		if !ok {
			marked = appRulePanelPortCovers(s, r.App, int(panelPort))
			cache[r.App] = marked
		}
		items = append(items, AppRuleItem{
			RuleKey: r.RuleKey, App: r.App, Source: r.Source,
			Action: r.Action, RawSpec: r.RawSpec, IsPanelPort: marked,
		})
	}
	return &AppRuleListData{Items: items, Total: len(items), AvailableApps: apps,
		Backend: s.simpleBackend(info), GeneratedAt: s.now()}, nil
}

func (s *Service) CreateAppRule(ctx context.Context, actor *authsvc.Identity, req AppCreateParams) (*AppRuleCreateData, error) {
	if strings.TrimSpace(req.App) == "" {
		return nil, errcode.ErrFwInvalidAppProfile.WithData(map[string]any{"app": req.App})
	}
	if e := validateSource(req.Source); e != nil {
		return nil, e
	}
	if !validTriActions[req.Action] {
		return nil, errcode.ErrFwInvalidRuleParam
	}
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	if !hasCapability(info.Type, CapAppRule) {
		return nil, errcode.ErrFwFeatureNotSupported
	}
	apps, err := s.gw.AvailableAppProfiles(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	found := false
	for _, a := range apps {
		if a == req.App {
			found = true
			break
		}
	}
	if !found {
		return nil, errcode.ErrFwInvalidAppProfile.WithData(map[string]any{"app": req.App})
	}
	rules, err := s.gw.ListAppRules(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	for _, r := range rules {
		src := ""
		if r.Source != nil {
			src = *r.Source
		}
		if r.App == req.App && src == req.Source && r.Action == req.Action {
			return nil, errcode.ErrFwRuleAlreadyExists
		}
	}
	if req.Action == ActionDeny || req.Action == ActionReject {
		panelPort, err := s.panel.GetListenPort()
		if err != nil {
			return nil, fmt.Errorf("firewall panel listen port: %w", err)
		}
		summary := s.backendSummary(ctx, info)
		marked := appRulePanelPortCovers(s, req.App, int(panelPort))
		if (marked == nil || *marked) && !req.ConfirmDanger {
			appName := req.App
			return nil, errcode.ErrFwPanelPortAtRisk.WithData(DangerData{
				Hit: HitPanelPort, PanelPort: int(panelPort), RulePort: nil,
				Action: "create", Service: &appName,
				Hint: i18n.T(ctx, DangerHint, DangerHintEn), Zone: summary.Zone,
			})
		}
	}
	var srcDetail any
	if req.Source != "" {
		srcDetail = req.Source
	}
	detail := map[string]any{"app": req.App, "source": srcDetail, "action": req.Action}
	fail := func(err error) (*AppRuleCreateData, error) {
		s.auditMutationObj(ctx, actor, AuditActionAppRuleCreated, ObjectTypeAppRule,
			"app:"+req.App, audit.ResultFailure, withErr(detail, err))
		return nil, err
	}
	res, err := s.gw.AddAppRule(ctx, firewallx.AppRuleSpec{
		App: req.App, Source: req.Source, Action: req.Action,
	})
	if err != nil {
		if errors.Is(err, firewallx.ErrAlreadyExists) {
			return nil, errcode.ErrFwRuleAlreadyExists
		}
		if errors.Is(err, firewallx.ErrNoBackend) || errors.Is(err, firewallx.ErrNotActive) {
			return nil, mapGatewayError(err)
		}
		return fail(errcode.ErrFwBackendExecFailed.WithData(ReasonData{Reason: err.Error()}))
	}
	if !res.PermanentOK || !res.RuntimeOK {
		return fail(errcode.ErrFwRuntimeApplyFailed.WithData(DualLayerData{
			Permanent: LayerWritten, Runtime: LayerFailed, Reason: res.Reason}))
	}
	var srcPtr *string
	if req.Source != "" {
		v := req.Source
		srcPtr = &v
	}
	s.auditMutationObj(ctx, actor, AuditActionAppRuleCreated, ObjectTypeAppRule,
		res.RuleKey, audit.ResultSuccess, detail)
	return &AppRuleCreateData{RuleKey: res.RuleKey, App: req.App, Source: srcPtr, Action: req.Action}, nil
}

func (s *Service) DeleteAppRule(ctx context.Context, actor *authsvc.Identity, ruleKey string, confirmDanger bool) (*DeleteData, error) {
	if strings.TrimSpace(ruleKey) == "" {
		return nil, errcode.ErrFwInvalidRuleParam
	}
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	if !hasCapability(info.Type, CapAppRule) {
		return nil, errcode.ErrFwFeatureNotSupported
	}
	rules, err := s.gw.ListAppRules(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	var target *firewallx.BackendAppRule
	for i := range rules {
		if rules[i].RuleKey == ruleKey {
			target = &rules[i]
			break
		}
	}
	if target == nil {
		return nil, errcode.ErrFwRuleNotFound
	}
	if isAllowFamily(target.Action) && !confirmDanger {
		panelPort, err := s.panel.GetListenPort()
		if err != nil {
			return nil, fmt.Errorf("firewall panel listen port: %w", err)
		}
		summary := s.backendSummary(ctx, info)
		marked := appRulePanelPortCovers(s, target.App, int(panelPort))
		if marked == nil || *marked {
			appName := target.App
			return nil, errcode.ErrFwPanelPortAtRisk.WithData(DangerData{
				Hit: HitPanelPort, PanelPort: int(panelPort), RulePort: nil,
				Action: "delete", Service: &appName,
				Hint: i18n.T(ctx, DangerHint, DangerHintEn), Zone: summary.Zone,
			})
		}
	}
	detail := map[string]any{"ruleKey": ruleKey, "app": target.App}
	fail := func(err error) (*DeleteData, error) {
		s.auditMutationObj(ctx, actor, AuditActionAppRuleDeleted, ObjectTypeAppRule,
			ruleKey, audit.ResultFailure, withErr(detail, err))
		return nil, err
	}
	res, err := s.gw.DeleteAppRule(ctx, ruleKey)
	if err != nil {
		if errors.Is(err, firewallx.ErrRuleNotFound) {
			return nil, errcode.ErrFwRuleNotFound
		}
		if errors.Is(err, firewallx.ErrNoBackend) || errors.Is(err, firewallx.ErrNotActive) {
			return nil, mapGatewayError(err)
		}
		return fail(errcode.ErrFwBackendExecFailed.WithData(ReasonData{Reason: err.Error()}))
	}
	if !res.PermanentOK || !res.RuntimeOK {
		return fail(errcode.ErrFwRuntimeApplyFailed.WithData(DualLayerData{
			Permanent: LayerWritten, Runtime: LayerFailed, Reason: res.Reason}))
	}
	s.auditMutationObj(ctx, actor, AuditActionAppRuleDeleted, ObjectTypeAppRule,
		ruleKey, audit.ResultSuccess, detail)
	return &DeleteData{Deleted: true, RuleKey: ruleKey}, nil
}

func firstLineOf(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return strings.TrimSpace(s)
}
