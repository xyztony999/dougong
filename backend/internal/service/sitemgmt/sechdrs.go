package sitemgmt

import (
	"context"
	"fmt"
	"strings"

	"github.com/dougong/dougong/internal/adapter/nginxx"
	"github.com/dougong/dougong/internal/errcode"
	authsvc "github.com/dougong/dougong/internal/service/auth"
)

// SecurityHeadersService（v0.7 D-27，S-67-01）：按 server 块开关固定预设四项
// 安全响应头（HSTS / X-Content-Type-Options / X-Frame-Options / Referrer-Policy，
// 均带 always；默认关；不开放自定义——OUT-13）。
//
// 读（零存储，读时推导）：enabled=块内存在 add_header 且首参 EqualFold
// Strict-Transport-Security（锚点头）；panelManaged=该指令参数归一后恰为预设。
// 写：editTarget（active/dormant 双形态，停用站点同样可开关）+ span 定点原语
// （首条原位/无则块体首部插入/整行移除——edit.go setDirectives 同族）→
// WritePipeline（R-06）→ reload；未编辑字节恒不变（I-09/I-10）。
//
// 开启=enabled 前置：块内任一 listen 声明含 ssl 词元或存在 ssl_certificate
// 指令，否则 SITE_015（data.reason=no_https）；对四项中「块内无同名」的项各
// 插入预设，已有同名项不动（kept，不覆盖操作者原值）；重复开启只补齐缺失项。
// 关闭=仅移除「同名且取值==预设」的项，取值不同者保留（kept）；零插入且零
// 移除 → 不经管线、不 reload、不记审计。
//
// 已知限制（界面固定提示，不代为改写）：某 location 内自声明 add_header 时，
// 该 location 的响应不继承 server 级响应头（nginx 继承规则）。

// readSecurityHeadersState 块级状态读时推导（detail 呈现 + 开关后回读）。
func readSecurityHeadersState(block *nginxx.Node) SecurityHeadersState {
	st := SecurityHeadersState{}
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

// SetSecurityHeaders POST /sites/site/security-headers：读当前块内 add_header
// 状态 → 按开关插入/移除 → 零变更直接返回当前状态 → 有写回经 WritePipeline
// → 审计 → reload。停用中的站点（dormant 块）同样可开关；聚合条目的 80 与
// 443 块各自独立（按 siteId 作用一个 server 块）。
func (s *Service) SetSecurityHeaders(ctx context.Context, actor *authsvc.Identity, req SecurityHeadersRequest) (*SecurityHeadersData, error) {
	if err := s.requireNginx(); err != nil { // I-12
		return nil, err
	}
	tgt, _, err := s.openEdit(ctx, req.SiteID) // I-08（含在管视图过滤）
	if err != nil {
		return nil, err
	}
	if req.Enabled && !blockHasHTTPS(tgt.block) {
		return nil, errcode.ErrSiteNotHTTPS.WithData(ReasonData{Reason: "no_https"})
	}
	var applied, removed, kept []string
	for _, p := range securityHeaderPresets {
		node := findAddHeader(tgt.block, p.Name)
		if req.Enabled {
			if node != nil {
				kept = append(kept, p.Name) // 已有同名项不动（不覆盖操作者原值）
				continue
			}
			if err := s.insertAddHeader(tgt.tree, tgt.block, p); err != nil {
				return nil, fmt.Errorf("site-mgmt: add security header %s: %w", p.Name, err)
			}
			applied = append(applied, p.Name)
			continue
		}
		// 关闭：仅移除「同名且取值==预设」的项；取值不同的（手工编写）保留。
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
	if applied == nil {
		applied = []string{}
	}
	if removed == nil {
		removed = []string{}
	}
	if kept == nil {
		kept = []string{}
	}
	// 零插入且零移除：不经管线、不 reload、不记审计（幂等成功）。
	if len(applied) == 0 && len(removed) == 0 {
		return &SecurityHeadersData{SiteID: req.SiteID, Enabled: readSecurityHeadersState(tgt.block).Enabled,
			Applied: applied, Removed: removed, Kept: kept}, nil
	}
	cr, err := s.commitEdit(ctx, actor, AuditActionSecurityHeaders, req.SiteID, tgt,
		map[string]any{"enabled": req.Enabled, "applied": applied, "removed": removed, "kept": kept})
	if err != nil {
		return nil, err
	}
	// 写后状态：applied/kept 中含 HSTS → enabled=true（关闭后手工编写值被
	// 保留时仍为 true，D-27「写后状态」口径）。
	enabledAfter := false
	for _, n := range applied {
		if strings.EqualFold(n, hstsHeaderName) {
			enabledAfter = true
		}
	}
	if !enabledAfter {
		for _, n := range kept {
			if strings.EqualFold(n, hstsHeaderName) {
				enabledAfter = true
			}
		}
	}
	return &SecurityHeadersData{SiteID: req.SiteID, Enabled: enabledAfter,
		Applied: applied, Removed: removed, Kept: kept}, cr.err()
}

// insertAddHeader 在块体首部插入一条预设 add_header（自包含整行——与
// setDirectives 插入路径同语义）。
func (s *Service) insertAddHeader(t *nginxx.Tree, block *nginxx.Node, p SecurityHeader) error {
	indent := indentOfBlock(t, block)
	line := indent + renderDirective("add_header", p.Name, `"`+p.Value+`"`, securityHeadersAlways)
	pos := insertPos(t, block)
	return t.Apply(pos, pos, line+"\n")
}
