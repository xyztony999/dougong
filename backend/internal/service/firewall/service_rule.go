package firewall

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/firewallx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// service_rule.go 承载服务规则投影与写编排（v1.1 §4.2，仅 firewalld）：
// ServiceRuleProjector（清单 + 服务端口集按请求缓存 + isPanelPort 标注）与
// ServiceRuleService（校验 → 后端可用 → 能力面 → 存在性 → 涉险 → 双写 →
// 审计）。读取与增删恒作用于默认区域（D-12）。

// namePatternCompiled 区域名 / 服务名 / 网卡名形态白名单（FW_012/014/015 校验
// 依据第一层；api §3.4 业务常量）。
var namePatternCompiled = regexp.MustCompile(namePattern)

// ServiceRuleList GET /firewall/service-rule/list（admin+readonly）：后端可用
// 前置（FW_009/FW_010）→ 能力面（FW_013）→ 读取默认区域服务规则（I-10）→
// isPanelPort 标注（服务端口集按请求缓存解析；失败置 null=无法判定，从严按
// 可能命中处理）→ 服务名候选（字典序升序）。
func (s *Service) ServiceRuleList(ctx context.Context) (*ServiceRuleListData, error) {
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	if !hasCapability(info.Type, CapServiceRule) {
		return nil, errcode.ErrFwFeatureNotSupported // 不返回空清单（D-19）
	}
	rules, err := s.gw.ListServices(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	available, err := s.gw.AvailableServices(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	panelPort, err := s.panel.GetListenPort()
	if err != nil {
		return nil, fmt.Errorf("firewall panel listen port: %w", err)
	}
	portCache := newServicePortCache(s)
	items := make([]ServiceRuleItem, 0, len(rules))
	for _, r := range rules {
		items = append(items, ServiceRuleItem{
			RuleKey:     r.RuleKey,
			Service:     r.Service,
			Source:      r.Source,
			Action:      r.Action,
			RawSpec:     r.RawSpec,
			IsPanelPort: serviceRuleCoversPanelPort(r, int(panelPort), portCache),
		})
	}
	return &ServiceRuleListData{
		Items: items, Total: len(items),
		Backend:           s.backendSummary(ctx, info),
		AvailableServices: available,
		GeneratedAt:       s.now(),
	}, nil
}

// serviceRuleCoversPanelPort isPanelPort 标注（D-16 端口维度：该服务的端口集
// 是否覆盖面板端口；解析失败为 null=无法判定）。端口集按请求缓存（cache 为
// nil 时零缓存直查——涉险判定等单点调用场景）。
func serviceRuleCoversPanelPort(r firewallx.BackendServiceRule, panelPort int, cache *servicePortCache) *bool {
	if panelPort <= 0 {
		f := false
		return &f
	}
	spans, ok := cache.spans(r.Service)
	if !ok {
		return nil // 无法判定（从严按可能命中处理）
	}
	for _, sp := range spans {
		if spansCover(sp.spans, panelPort) {
			t := true
			return &t
		}
	}
	f := false
	return &f
}

// spans 返回服务端口集（按协议族归并；ok=false=解析失败「无法判定」；cache
// 为 nil 时零缓存直查）。
func (c *servicePortCache) spans(service string) ([]protoSpans, bool) {
	if c == nil {
		return nil, false // 防御：无缓存载体且无宿主——按「无法判定」从严
	}
	if e, hit := c.mu[service]; hit {
		return byProtoToSpans(e.byProto), e.ok
	}
	byProto, ok := c.s.servicePortSpans(service)
	c.mu[service] = protoEntry{byProto: byProto, ok: ok}
	return byProtoToSpans(byProto), ok
}

func byProtoToSpans(byProto map[string][]portSpan) []protoSpans {
	out := make([]protoSpans, 0, len(byProto))
	for proto, spans := range byProto {
		out = append(out, protoSpans{proto: proto, spans: spans})
	}
	return out
}

// protoSpans 是协议族归并后的端口区间集。
type protoSpans struct {
	proto string // tcp | udp（protoBase 归并后）
	spans []portSpan
}

// servicePortCache 服务端口集按请求缓存（D-20/D-17：同一服务只解析一次；解析
// 失败同样缓存（ok=false），避免逐条重试）。
type servicePortCache struct {
	s  *Service
	mu map[string]protoEntry
}

type protoEntry struct {
	byProto map[string][]portSpan
	ok      bool
}

func newServicePortCache(s *Service) *servicePortCache {
	return &servicePortCache{s: s, mu: map[string]protoEntry{}}
}

// servicePortSpans 解析服务端口集并按协议族归并（解析失败 ok=false——调用方
// 按「无法判定」从严处理）。
func (s *Service) servicePortSpans(service string) (map[string][]portSpan, bool) {
	specs, err := s.gw.ServicePorts(context.Background(), service)
	if err != nil {
		return nil, false
	}
	byProto := map[string][]portSpan{}
	for _, sp := range specs {
		spans, ok := parseRulePortSpans(sp.Port)
		if !ok {
			return nil, false // 端口形不可解析：无法判定（从严）
		}
		base := protoBase(sp.Protocol)
		byProto[base] = append(byProto[base], spans...)
	}
	return byProto, true
}

// CreateServiceParams 是 service-rule/create 请求参数（§4.2.4）。
type CreateServiceParams struct {
	Service       string
	Source        string
	Action        string
	ConfirmDanger bool
}

// CreateServiceRule POST /firewall/service-rule/create（admin）。校验顺序
// （§4.2.4）：参数值域（service 形态 FW_012 / source FW_002 / action ∈ 三值
// FW_001）→ 后端可用（FW_009/FW_010）→ 能力面（FW_013）→ 服务存在于候选清单
// （FW_012）→ 面板端口涉险（FW_005 hit=panel_port）→ 后端执行（FW_006/007/008）。
// 审计：firewall_service_rule_created（FW_005 拒绝未发生变更不记，I-12）。
func (s *Service) CreateServiceRule(ctx context.Context, actor *authsvc.Identity, req CreateServiceParams) (*ServiceRuleCreateData, error) {
	detail := func(src any) map[string]any {
		return map[string]any{
			"service": req.Service, "source": src,
			"action": req.Action, "confirmDanger": req.ConfirmDanger,
		}
	}
	fail := func(err error) (*ServiceRuleCreateData, error) {
		var src any
		if req.Source != "" {
			src = req.Source
		}
		s.auditMutationObj(ctx, actor, AuditActionServiceRuleCreated, ObjectTypeServiceRule,
			req.Service, audit.ResultFailure, withErr(detail(src), err))
		return nil, err
	}

	// ① 参数值域（R-14）。
	if !namePatternCompiled.MatchString(req.Service) {
		return fail(errcode.ErrFwInvalidService)
	}
	if e := validateSource(req.Source); e != nil {
		return fail(e)
	}
	if !validTriActions[req.Action] {
		return fail(errcode.ErrFwInvalidRuleParam)
	}
	// ② 后端可用 + 能力面（I-09：ufw/none 访问 FW_013，不返回空清单语义）。
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return fail(mapGatewayError(err))
	}
	if e := ensureUsable(info); e != nil {
		return fail(e)
	}
	if !hasCapability(info.Type, CapServiceRule) {
		return fail(errcode.ErrFwFeatureNotSupported)
	}
	// ③ 服务存在于候选清单（FW_012：形态白名单已过 + --get-services 存在性）。
	available, err := s.gw.AvailableServices(ctx)
	if err != nil {
		return fail(mapGatewayError(err))
	}
	found := false
	for _, n := range available {
		if n == req.Service {
			found = true
			break
		}
	}
	if !found {
		return fail(errcode.ErrFwInvalidService)
	}
	// ④ 面板端口涉险（I-11 端口维度：action ∈ {deny, reject} 且服务端口集覆盖
	//    面板端口或无法判定且未确认）。
	if req.Action == ActionDeny || req.Action == ActionReject {
		port, err := s.panel.GetListenPort()
		if err != nil {
			return nil, fmt.Errorf("firewall panel listen port: %w", err)
		}
		marked := serviceRuleCoversPanelPort(firewallx.BackendServiceRule{Service: req.Service},
			int(port), newServicePortCache(s))
		if (marked == nil || *marked) && !req.ConfirmDanger {
			return nil, errcode.ErrFwPanelPortAtRisk.WithData(DangerData{
				Hit: HitPanelPort, PanelPort: int(port), RulePort: nil,
				Action: req.Action, Service: &req.Service, Hint: i18n.T(ctx, DangerHint, DangerHintEn),
			}) // FW_005 拒绝未发生变更不记审计（I-07/I-12）
		}
	}
	// ⑤ 后端执行（I-03 唯一出口）。
	res, err := s.gw.AddService(ctx, firewallx.ServiceSpec{
		Service: req.Service, Source: req.Source, Action: req.Action,
	})
	if err != nil {
		if errors.Is(err, firewallx.ErrAlreadyExists) {
			return fail(errcode.ErrFwRuleAlreadyExists)
		}
		if errors.Is(err, firewallx.ErrNoBackend) || errors.Is(err, firewallx.ErrNotActive) {
			return fail(mapGatewayError(err))
		}
		return fail(errcode.ErrFwBackendExecFailed.WithData(ReasonData{Reason: err.Error()}))
	}
	if !res.PermanentOK || !res.RuntimeOK {
		return fail(errcode.ErrFwRuntimeApplyFailed.WithData(DualLayerData{
			Permanent: LayerWritten, Runtime: LayerFailed, Reason: res.Reason}))
	}
	// ⑥ 成功审计（恰好一条）。
	var src any
	if req.Source != "" {
		src = req.Source
	}
	s.auditMutationObj(ctx, actor, AuditActionServiceRuleCreated, ObjectTypeServiceRule,
		res.RuleKey, audit.ResultSuccess, detail(src))
	var srcPtr *string
	if req.Source != "" {
		v := req.Source
		srcPtr = &v
	}
	return &ServiceRuleCreateData{RuleKey: res.RuleKey, Service: req.Service,
		Source: srcPtr, Action: req.Action}, nil
}

// DeleteServiceRule POST /firewall/service-rule/delete（admin）：ruleKey 非空
// （FW_001）→ 后端可用 → 能力面（FW_013）→ 存在性实况复核（FW_003）→ 涉险
// （allow 族且覆盖面板端口或无法判定，FW_005）→ 执行。审计：
// firewall_service_rule_deleted（detail={ruleKey, service}）。
func (s *Service) DeleteServiceRule(ctx context.Context, actor *authsvc.Identity, ruleKey string, confirmDanger bool) (*DeleteData, error) {
	fail := func(err error) (*DeleteData, error) {
		s.auditMutationObj(ctx, actor, AuditActionServiceRuleDeleted, ObjectTypeServiceRule,
			ruleKey, audit.ResultFailure, withErr(map[string]any{"ruleKey": ruleKey}, err))
		return nil, err
	}
	// ① ruleKey 非空。
	if strings.TrimSpace(ruleKey) == "" {
		return fail(errcode.ErrFwInvalidRuleParam)
	}
	// ② 后端可用 + 能力面。
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return fail(mapGatewayError(err))
	}
	if e := ensureUsable(info); e != nil {
		return fail(e)
	}
	if !hasCapability(info.Type, CapServiceRule) {
		return fail(errcode.ErrFwFeatureNotSupported)
	}
	// ③ 存在性实况复核（FW_003）。
	rules, err := s.gw.ListServices(ctx)
	if err != nil {
		return fail(mapGatewayError(err))
	}
	var target *firewallx.BackendServiceRule
	for i := range rules {
		if rules[i].RuleKey == ruleKey {
			target = &rules[i]
			break
		}
	}
	if target == nil {
		return fail(errcode.ErrFwRuleNotFound)
	}
	// ④ 涉险（allow 族且服务端口集覆盖面板端口或无法判定且未确认）。
	if isAllowFamily(target.Action) && !confirmDanger {
		port, err := s.panel.GetListenPort()
		if err != nil {
			return nil, fmt.Errorf("firewall panel listen port: %w", err)
		}
		marked := serviceRuleCoversPanelPort(*target, int(port), newServicePortCache(s))
		if marked == nil || *marked {
			svc := target.Service
			return nil, errcode.ErrFwPanelPortAtRisk.WithData(DangerData{
				Hit: HitPanelPort, PanelPort: int(port), RulePort: nil,
				Action: target.Action, Service: &svc, Hint: i18n.T(ctx, DangerHint, DangerHintEn),
			})
		}
	}
	// ⑤ 执行。
	res, err := s.gw.DeleteService(ctx, ruleKey)
	if err != nil {
		if errors.Is(err, firewallx.ErrRuleNotFound) {
			return fail(errcode.ErrFwRuleNotFound)
		}
		if errors.Is(err, firewallx.ErrNoBackend) || errors.Is(err, firewallx.ErrNotActive) {
			return fail(mapGatewayError(err))
		}
		return fail(errcode.ErrFwBackendExecFailed.WithData(ReasonData{Reason: err.Error()}))
	}
	if !res.PermanentOK || !res.RuntimeOK {
		return fail(errcode.ErrFwRuntimeApplyFailed.WithData(DualLayerData{
			Permanent: LayerWritten, Runtime: LayerFailed, Reason: res.Reason}))
	}
	// ⑥ 成功审计。
	s.auditMutationObj(ctx, actor, AuditActionServiceRuleDeleted, ObjectTypeServiceRule,
		ruleKey, audit.ResultSuccess, map[string]any{"ruleKey": ruleKey, "service": target.Service})
	return &DeleteData{Deleted: true, RuleKey: ruleKey}, nil
}
