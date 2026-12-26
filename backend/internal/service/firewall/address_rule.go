package firewall

import (
	"context"
	"errors"
	"net"
	"sort"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/firewallx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// address_rule.go 承载 IP 黑白名单投影与写编排（v1.1 §4.3，ufw / firewalld）：
// AddressRuleProjector（清单 + 筛选 + family/listType 派生 + isClientSource
// 标注）与 AddressRuleService（校验 → 后端可用 → 来源维度涉险 → 执行 → 审计）。
// 条目恒作用于全部端口——create 请求无端口参数（I-14）。

// AddressRuleList GET /firewall/address-rule/list（admin+readonly）：query
// {action?} 多值逗号分隔 → 后端可用前置 → 读取来源规则投影（I-13）→ 筛选 +
// 排序（family 升序、同族按地址字典序）→ isClientSource 标注（无法归因到具体
// 访客地址时从严为 true，D-16）。
func (s *Service) AddressRuleList(ctx context.Context, cs ClientSource, actionFilter string) (*AddressRuleListData, error) {
	acts, err := parseEnumFilter(actionFilter, validActions)
	if err != nil {
		return nil, err
	}
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	if e := ensureUsable(info); e != nil {
		return nil, e
	}
	rules, err := s.gw.ListAddresses(ctx)
	if err != nil {
		return nil, mapGatewayError(err)
	}
	marked := make([]firewallx.BackendAddressRule, 0, len(rules))
	for _, r := range rules {
		if acts != nil && !acts[r.Action] {
			continue
		}
		marked = append(marked, r)
	}
	sort.SliceStable(marked, func(i, j int) bool {
		fi, fj := addressFamily(marked[i].Address), addressFamily(marked[j].Address)
		if fi != fj {
			return fi < fj
		}
		return marked[i].Address < marked[j].Address
	})
	items := make([]AddressRuleItem, 0, len(marked))
	for _, r := range marked {
		items = append(items, AddressRuleItem{
			RuleKey:        r.RuleKey,
			Address:        r.Address,
			Family:         addressFamily(r.Address),
			Action:         r.Action,
			ListType:       listTypeOf(r.Action),
			RawSpec:        r.RawSpec,
			IsClientSource: s.clientSourceMarked(cs, r.Address),
		})
	}
	return &AddressRuleListData{
		Items: items, Total: len(items),
		Backend:     s.backendSummary(ctx, info),
		GeneratedAt: s.now(),
	}, nil
}

// addressFamily 地址族派生（§3.4：由地址解析派生；IPv4 文本含冒号判 v6——
// net.ParseIP 的 4-in-6 形态按原文文本判定，与后端原值一致）。
func addressFamily(addr string) string {
	if strings.Contains(addr, ":") {
		return FamilyIPv6
	}
	return FamilyIPv4
}

// listTypeOf 名单类型派生（allow 族→白名单；deny / reject→黑名单）。
func listTypeOf(action string) string {
	if isAllowFamily(action) {
		return ListTypeWhitelist
	}
	return ListTypeBlacklist
}

// validateAddress 名单条目地址校验（FW_011：单个 IPv4 / IPv6 地址或 CIDR 网段
// ——net.ParseIP / net.ParseCIDR，api §3.4 业务常量）。
func validateAddress(addr string) error {
	if addr == "" {
		return errcode.ErrFwInvalidAddress
	}
	if _, _, err := net.ParseCIDR(addr); err == nil {
		return nil
	}
	if net.ParseIP(addr) == nil {
		return errcode.ErrFwInvalidAddress
	}
	return nil
}

// CreateAddressParams 是 address-rule/create 请求参数（§4.3.4：{address, action,
// confirmDanger?}——无端口参数，I-14）。
type CreateAddressParams struct {
	Address       string
	Action        string
	ConfirmDanger bool
}

// CreateAddressRule POST /firewall/address-rule/create（admin）。校验顺序
// （§4.3.4）：address（FW_011）→ action ∈ {allow, deny, reject}（FW_001）→
// 后端可用（FW_009/FW_010）→ 来源维度涉险（FW_005 hit=client_source）→ 后端
// 执行（FW_006/007/008）。审计：firewall_address_rule_created。
func (s *Service) CreateAddressRule(ctx context.Context, actor *authsvc.Identity, cs ClientSource, req CreateAddressParams) (*AddressRuleCreateData, error) {
	detail := func() map[string]any {
		return map[string]any{"address": req.Address, "action": req.Action,
			"confirmDanger": req.ConfirmDanger}
	}
	fail := func(err error) (*AddressRuleCreateData, error) {
		s.auditMutationObj(ctx, actor, AuditActionAddressRuleCreated, ObjectTypeAddressRule,
			req.Address, audit.ResultFailure, withErr(detail(), err))
		return nil, err
	}
	// ① 参数值域。
	if e := validateAddress(req.Address); e != nil {
		return fail(e)
	}
	if !validTriActions[req.Action] {
		return fail(errcode.ErrFwInvalidRuleParam)
	}
	// ② 后端可用。
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return fail(mapGatewayError(err))
	}
	if e := ensureUsable(info); e != nil {
		return fail(e)
	}
	// ③ 来源维度涉险（I-15：deny/reject 且地址范围覆盖当前请求者或无法归因
	//    ——未携 confirmDanger=true 必拒；FW_005 拒绝未发生变更不记审计）。
	if req.Action == ActionDeny || req.Action == ActionReject {
		if atRisk, clientIP := s.clientSourceDanger(cs, req.Address, req.Action, req.ConfirmDanger); atRisk {
			port, perr := s.panel.GetListenPort()
			if perr != nil {
				return nil, perr
			}
			return nil, errcode.ErrFwPanelPortAtRisk.WithData(DangerData{
				Hit: HitClientSource, PanelPort: int(port), RulePort: nil,
				Action: req.Action, Address: &req.Address, ClientIP: clientIP,
				Hint: s.clientSourceHint(ctx, cs),
			})
		}
	}
	// ④ 后端执行。
	res, err := s.gw.AddAddress(ctx, firewallx.AddressSpec{Address: req.Address, Action: req.Action})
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
	// ⑤ 成功审计。
	s.auditMutationObj(ctx, actor, AuditActionAddressRuleCreated, ObjectTypeAddressRule,
		res.RuleKey, audit.ResultSuccess, detail())
	return &AddressRuleCreateData{RuleKey: res.RuleKey, Address: req.Address, Action: req.Action}, nil
}

// DeleteAddressRule POST /firewall/address-rule/delete（admin）：ruleKey 非空
// （FW_001）→ 后端可用 → 存在性实况复核（FW_003）→ 来源维度涉险（allow 族，
// FW_005）→ 执行。审计：firewall_address_rule_deleted（detail={ruleKey,
// address}；detail 不含请求者来源地址以外的个人信息，I-16）。
func (s *Service) DeleteAddressRule(ctx context.Context, actor *authsvc.Identity, cs ClientSource, ruleKey string, confirmDanger bool) (*DeleteData, error) {
	fail := func(err error) (*DeleteData, error) {
		s.auditMutationObj(ctx, actor, AuditActionAddressRuleDeleted, ObjectTypeAddressRule,
			ruleKey, audit.ResultFailure, withErr(map[string]any{"ruleKey": ruleKey}, err))
		return nil, err
	}
	// ① ruleKey 非空。
	if strings.TrimSpace(ruleKey) == "" {
		return fail(errcode.ErrFwInvalidRuleParam)
	}
	// ② 后端可用。
	info, err := s.gw.Detect(ctx)
	if err != nil {
		return fail(mapGatewayError(err))
	}
	if e := ensureUsable(info); e != nil {
		return fail(e)
	}
	// ③ 存在性实况复核。
	rules, err := s.gw.ListAddresses(ctx)
	if err != nil {
		return fail(mapGatewayError(err))
	}
	var target *firewallx.BackendAddressRule
	for i := range rules {
		if rules[i].RuleKey == ruleKey {
			target = &rules[i]
			break
		}
	}
	if target == nil {
		return fail(errcode.ErrFwRuleNotFound)
	}
	// ④ 来源维度涉险（allow 族且地址范围覆盖当前请求者或无法归因）。
	if isAllowFamily(target.Action) {
		if atRisk, clientIP := s.clientSourceDanger(cs, target.Address, target.Action, confirmDanger); atRisk {
			port, perr := s.panel.GetListenPort()
			if perr != nil {
				return nil, perr
			}
			return nil, errcode.ErrFwPanelPortAtRisk.WithData(DangerData{
				Hit: HitClientSource, PanelPort: int(port), RulePort: nil,
				Action: target.Action, Address: &target.Address, ClientIP: clientIP,
				Hint: s.clientSourceHint(ctx, cs),
			})
		}
	}
	// ⑤ 执行。
	res, err := s.gw.DeleteAddress(ctx, ruleKey)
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
	s.auditMutationObj(ctx, actor, AuditActionAddressRuleDeleted, ObjectTypeAddressRule,
		ruleKey, audit.ResultSuccess,
		map[string]any{"ruleKey": ruleKey, "address": target.Address})
	return &DeleteData{Deleted: true, RuleKey: ruleKey}, nil
}

// clientSourceHint 来源维度警示文案（无法归因时文案改为「无法确定你当前的
// 访问地址……」——Gate 1 W-03 裁定口径）。
func (s *Service) clientSourceHint(ctx context.Context, cs ClientSource) string {
	if s.sourceAttributable(cs) {
		return i18n.T(ctx, DangerHintClientSource, DangerHintClientSourceEn)
	}
	return i18n.T(ctx, DangerHintClientSourceUnknown, DangerHintClientSourceUnknownEn)
}
