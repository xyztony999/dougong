package sitemgmt

import (
	"context"
	"fmt"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/nginxx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// SecurityHeadersService（v0.7 D-27；v3.6 D-33 扩逐项自定义）：安全响应头
// 读写。legacy 模式（仅 enabled:boolean）保持 v3.0 行为；items 模式（全量
// 期望集）逐项增/改/删，四项白名单值校验，非面板同名行保留 kept，仅 HSTS
// enabled=true 要求 HTTPS，零变更不写回不审计；仅 nginx（其他后端 SITE_029）。

// readSecurityHeadersState 块级状态读时推导（detail 呈现 + 开关后回读）。
func readSecurityHeadersState(block *nginxx.Node) SecurityHeadersState {
	items := readSecurityHeaderItems(block)
	st := SecurityHeadersState{Items: items}
	for _, ch := range block.Children {
		if ch.Kind != nginxx.KindDirective || !strings.EqualFold(ch.Name, "add_header") || len(ch.Args) == 0 {
			continue
		}
		if !strings.EqualFold(ch.Args[0], hstsHeaderName) {
			continue
		}
		st.Enabled = true
		if addHeaderIsPreset(ch.Args) {
			st.PanelManaged = true
		}
	}
	return st
}

// readSecurityHeaderItems 四项规范顺序读时推导（v3.6 D-33）。
func readSecurityHeaderItems(block *nginxx.Node) []SecurityHeaderItem {
	items := make([]SecurityHeaderItem, 0, len(SecurityHeaderNames))
	for _, name := range SecurityHeaderNames {
		it := SecurityHeaderItem{Name: name}
		if node := findAddHeader(block, name); node != nil {
			it.Enabled = true
			if len(node.Args) >= 2 {
				v := node.Args[1]
				it.Value = &v
			}
			it.Managed = len(node.Args) == 3 && node.Args[2] == securityHeadersAlways
		}
		items = append(items, it)
	}
	return items
}

// addHeaderIsPreset 判定 add_header 参数归一后是否恰为面板预设
// （`<name> <value> always`；名字谓词由调用方保证）。
func addHeaderIsPreset(args []string) bool {
	if len(args) != 3 || args[2] != securityHeadersAlways {
		return false
	}
	for _, p := range securityHeaderPresets {
		if strings.EqualFold(args[0], p.Name) && args[1] == p.Value {
			return true
		}
	}
	return false
}

// blockHasHTTPS 块是否已启用 HTTPS（任一 listen 声明含 ssl 词元，或存在
// ssl_certificate 指令——D-27 开启前置）。
func blockHasHTTPS(block *nginxx.Node) bool {
	if block == nil {
		return false
	}
	for _, ch := range block.Children {
		if ch.Kind != nginxx.KindDirective {
			continue
		}
		switch ch.Name {
		case "listen":
			for _, a := range ch.Args {
				for _, f := range strings.Fields(a) {
					if strings.EqualFold(f, "ssl") {
						return true
					}
				}
			}
		case "ssl_certificate":
			return true
		}
	}
	return false
}

// findAddHeader 取块内首条指定响应头名的 add_header 指令（名不区分大小写）。
func findAddHeader(block *nginxx.Node, name string) *nginxx.Node {
	for _, ch := range block.Children {
		if ch.Kind == nginxx.KindDirective && strings.EqualFold(ch.Name, "add_header") &&
			len(ch.Args) > 0 && strings.EqualFold(ch.Args[0], name) {
			return ch
		}
	}
	return nil
}

// findPanelAddHeader 取块内首条面板形态 add_header（3 参数且第三参 always）。
func findPanelAddHeader(block *nginxx.Node, name string) *nginxx.Node {
	for _, ch := range block.Children {
		if ch.Kind == nginxx.KindDirective && strings.EqualFold(ch.Name, "add_header") &&
			len(ch.Args) == 3 && ch.Args[2] == securityHeadersAlways &&
			strings.EqualFold(ch.Args[0], name) {
			return ch
		}
	}
	return nil
}

// canonicalSecurityHeaderName 头名白名单归一（不区分大小写 → 规范名）。
func canonicalSecurityHeaderName(name string) (string, bool) {
	for _, n := range SecurityHeaderNames {
		if strings.EqualFold(strings.TrimSpace(name), n) {
			return n, true
		}
	}
	return "", false
}

// validateSecurityHeaderValue 取值校验（D-33 长度/控制字符/按头名白名单）。
func validateSecurityHeaderValue(name, value string) error {
	if value == "" || len(value) > SecurityHeaderValueMax {
		return fmt.Errorf("value must be 1~%d characters", SecurityHeaderValueMax)
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("value contains control characters")
		}
	}
	if name == hstsHeaderName {
		if !hstsValuePattern.MatchString(value) {
			return fmt.Errorf("invalid HSTS value")
		}
		return nil
	}
	allowed, ok := securityHeaderValues[name]
	if !ok || !allowed[value] {
		return fmt.Errorf("value not allowed for %s", name)
	}
	return nil
}

// SetSecurityHeaders POST /sites/site/security-headers：legacy（enabled）或
// items 逐项模式（v3.6 D-33）。
func (s *Service) SetSecurityHeaders(ctx context.Context, actor *authsvc.Identity, req SecurityHeadersRequest) (*SecurityHeadersData, error) {
	mode := "legacy"
	if req.FromJSON || req.enabledSet || req.itemsSet {
		if req.enabledSet && req.itemsSet {
			return nil, errcode.ErrValidation.WithFields(errcode.Field(
				"items", "enabled 与 items 不能同时提供", "enabled and items cannot be provided together"))
		}
		if !req.enabledSet && !req.itemsSet {
			return nil, errcode.ErrValidation.WithFields(errcode.Field(
				"exceptions", "enabled 与 items 必须提供其一", "Provide either enabled or items"))
		}
		if req.itemsSet {
			mode = "items"
		}
	}
	// 后端能力守卫（仅 nginx）。
	entry, err := s.resolveSite(ctx, req.SiteID)
	if err != nil {
		return nil, err
	}
	if webServerOf(entry) != WebServerNginx {
		return nil, s.capabilityUnsupported(webServerOf(entry), "security_headers")
	}
	if err := s.requireNginx(); err != nil { // I-12
		return nil, err
	}
	tgt, _, err := s.openEdit(ctx, req.SiteID) // I-08（含在管视图过滤）
	if err != nil {
		return nil, err
	}
	applied, updated, removed, kept := []string{}, []string{}, []string{}, []string{}
	if mode == "legacy" {
		if req.Enabled && !blockHasHTTPS(tgt.block) {
			return nil, errcode.ErrSiteNotHTTPS.WithData(ReasonData{Reason: "no_https"})
		}
		for _, p := range securityHeaderPresets {
			node := findAddHeader(tgt.block, p.Name)
			if req.Enabled {
				if node != nil {
					kept = append(kept, p.Name)
					continue
				}
				if err := s.insertAddHeader(tgt.tree, tgt.block, p); err != nil {
					return nil, fmt.Errorf("site-mgmt: add security header %s: %w", p.Name, err)
				}
				applied = append(applied, p.Name)
				continue
			}
			if node == nil {
				continue
			}
			if addHeaderIsPreset(node.Args) {
				if err := tgt.tree.Apply(node.Start, tgt.tree.LineEnd(node), ""); err != nil {
					return nil, fmt.Errorf("site-mgmt: remove security header %s: %w", p.Name, err)
				}
				removed = append(removed, p.Name)
			} else {
				kept = append(kept, p.Name)
			}
		}
	} else {
		// items 模式校验（字段级 AUTH_012）。
		seen := map[string]bool{}
		normItems := make([]SecurityHeaderItemInput, 0, len(req.Items))
		for i, it := range req.Items {
			canon, ok := canonicalSecurityHeaderName(it.Name)
			if !ok {
				return nil, errcode.ErrValidation.WithFields(errcode.Field(
					fmt.Sprintf("items[%d].name", i), "不支持的响应头名称", "Unsupported header name"))
			}
			if seen[canon] {
				return nil, errcode.ErrValidation.WithFields(errcode.Field(
					fmt.Sprintf("items[%d].name", i), "响应头名称重复", "Duplicate header name"))
			}
			seen[canon] = true
			if verr := validateSecurityHeaderValue(canon, it.Value); verr != nil {
				return nil, errcode.ErrValidation.WithFields(errcode.Field(
					fmt.Sprintf("items[%d].value", i), "响应头取值非法："+verr.Error(),
					"Invalid header value: "+verr.Error()))
			}
			if it.Enabled && canon == hstsHeaderName && !blockHasHTTPS(tgt.block) {
				return nil, errcode.ErrSiteNotHTTPS.WithData(ReasonData{Reason: "no_https"})
			}
			normItems = append(normItems, SecurityHeaderItemInput{Name: canon, Value: it.Value, Enabled: it.Enabled})
		}
		for _, it := range normItems {
			panelNode := findPanelAddHeader(tgt.block, it.Name)
			anyNode := findAddHeader(tgt.block, it.Name)
			if it.Enabled {
				if panelNode != nil {
					if len(panelNode.Args) >= 2 && panelNode.Args[1] == it.Value {
						continue
					}
					repl := renderDirective("add_header", it.Name, `"`+it.Value+`"`, securityHeadersAlways)
					if err := tgt.tree.Apply(panelNode.Start, panelNode.End, repl); err != nil {
						return nil, fmt.Errorf("site-mgmt: update security header %s: %w", it.Name, err)
					}
					updated = append(updated, it.Name)
					continue
				}
				if anyNode != nil {
					kept = append(kept, it.Name)
					continue
				}
				if err := s.insertAddHeaderValue(tgt.tree, tgt.block, it.Name, it.Value); err != nil {
					return nil, fmt.Errorf("site-mgmt: add security header %s: %w", it.Name, err)
				}
				applied = append(applied, it.Name)
				continue
			}
			if panelNode != nil {
				if err := tgt.tree.Apply(panelNode.Start, tgt.tree.LineEnd(panelNode), ""); err != nil {
					return nil, fmt.Errorf("site-mgmt: remove security header %s: %w", it.Name, err)
				}
				removed = append(removed, it.Name)
			} else if anyNode != nil {
				kept = append(kept, it.Name)
			}
		}
	}
	// 零变更：不经管线、不 reload、不记审计（幂等成功）。
	if len(applied) == 0 && len(updated) == 0 && len(removed) == 0 {
		st := readSecurityHeadersState(tgt.block)
		return &SecurityHeadersData{
			SiteID: req.SiteID, Enabled: st.Enabled, Items: st.Items,
			Applied: applied, Updated: updated, Removed: removed, Kept: kept,
		}, nil
	}
	enabledAfterNames := enabledHeaderNamesAfter(applied, updated, removed, kept, readSecurityHeaderItems(tgt.block))
	detail := map[string]any{
		"mode": mode, "enabled": enabledAfterNames,
		"applied": applied, "updated": updated, "removed": removed, "kept": kept,
	}
	cr, err := s.commitEdit(ctx, actor, AuditActionSecurityHeaders, req.SiteID, tgt, detail)
	if err != nil {
		return nil, err
	}
	enabled, items := s.postSecurityHeaders(ctx, req.SiteID)
	if mode == "legacy" {
		enabled = postEnabledLegacy(applied, kept)
	}
	return &SecurityHeadersData{
		SiteID: req.SiteID, Enabled: enabled, Items: items,
		Applied: applied, Updated: updated, Removed: removed, Kept: kept,
	}, cr.err()
}

// enabledHeaderNamesAfter 写后启用头名清单（审计 detail.enabled[]）。
func enabledHeaderNamesAfter(applied, updated, removed, kept []string, _ []SecurityHeaderItem) []string {
	names := map[string]bool{}
	for _, n := range applied {
		names[n] = true
	}
	for _, n := range updated {
		names[n] = true
	}
	for _, n := range kept {
		names[n] = true
	}
	for _, n := range removed {
		delete(names, n)
	}
	out := make([]string, 0, len(SecurityHeaderNames))
	for _, n := range SecurityHeaderNames {
		if names[n] {
			out = append(out, n)
		}
	}
	return out
}

// postSecurityHeaders 写后回读块内安全头状态（走盘上实况）。
func (s *Service) postSecurityHeaders(ctx context.Context, siteID string) (bool, []SecurityHeaderItem) {
	e, err := s.resolveSite(ctx, siteID)
	if err != nil {
		return false, []SecurityHeaderItem{}
	}
	st := readSecurityHeadersState(e.Block.Node)
	return st.Enabled, st.Items
}

// postEnabledLegacy legacy 写后 HSTS 兼容状态（applied/kept 含 HSTS 即 true）。
func postEnabledLegacy(applied, kept []string) bool {
	for _, n := range applied {
		if strings.EqualFold(n, hstsHeaderName) {
			return true
		}
	}
	for _, n := range kept {
		if strings.EqualFold(n, hstsHeaderName) {
			return true
		}
	}
	return false
}

// insertAddHeader 在块体首部插入一条预设 add_header（自包含整行——与
// setDirectives 插入路径同语义）。
func (s *Service) insertAddHeader(t *nginxx.Tree, block *nginxx.Node, p SecurityHeader) error {
	return s.insertAddHeaderValue(t, block, p.Name, p.Value)
}

func (s *Service) insertAddHeaderValue(t *nginxx.Tree, block *nginxx.Node, name, value string) error {
	indent := indentOfBlock(t, block)
	line := indent + renderDirective("add_header", name, `"`+value+`"`, securityHeadersAlways)
	pos := insertPos(t, block)
	return t.Apply(pos, pos, line+"\n")
}

// capabilityUnsupported 构造 SITE_029 载荷。
func (s *Service) capabilityUnsupported(backend, capability string) error {
	return errcode.ErrWebServerCapability.WithData(map[string]any{
		"backend":    backend,
		"capability": capability,
		"message": i18n.B(
			fmt.Sprintf("当前 Web 服务器（%s）不支持该功能", backend),
			fmt.Sprintf("The current web server (%s) does not support this feature", backend)),
	})
}
