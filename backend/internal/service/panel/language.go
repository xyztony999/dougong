package panel

import (
	"context"
	"log/slog"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
)

// 界面语言偏好（v0.8.0，api-panel-core.md v3.7 D-P27 / api-account-auth.md
// v2.7 §3.4）：账号偏好存 user_pref 键 panel.lang（zh-CN / en-US）；面板全局
// panel_config.lang 作为未登录页面与无账号偏好账号的默认语言。读取顺序：
// 账号偏好（合法）→ panel_config.lang（合法）→ zh-CN。
const prefKeyLang = "panel.lang"

// LanguageView 是 GET /panel/language/get 与 POST /panel/language/update 响应。
type LanguageView struct {
	Lang     string `json:"lang"`
	Explicit bool   `json:"explicit"`
	Default  string `json:"default"`
}

// UpdateLanguageRequest 是 POST /panel/language/update 入参。
type UpdateLanguageRequest struct {
	Lang string `json:"lang"`
}

// PanelLanguage 实现 i18n.Resolver：返回面板全局默认语言 panel_config.lang
// （读取失败/未设置/非法取值回落 zh-CN）。
func (s *Service) PanelLanguage(ctx context.Context) string {
	if s.st == nil {
		return LangZhCN
	}
	cfg, err := s.st.Config().Get(ctx)
	if err != nil {
		slog.DebugContext(ctx, "panel: read panel language", "err", err)
		return LangZhCN
	}
	if i18n.Valid(cfg.Lang) {
		return cfg.Lang
	}
	return LangZhCN
}

// UserLanguage 实现 i18n.Resolver：返回该账号的有效界面语言——账号偏好
// panel.lang（合法）→ 面板全局默认 → zh-CN。偏好读取失败按无偏好回落。
func (s *Service) UserLanguage(ctx context.Context, userID int64) string {
	if s.prefs != nil {
		v, ok, err := s.prefs.GetPref(ctx, userID, prefKeyLang)
		if err != nil {
			slog.WarnContext(ctx, "panel: read user language preference", "err", err)
		} else if ok && i18n.Valid(v) {
			return v
		}
	}
	return s.PanelLanguage(ctx)
}

// Language 读取该账号的界面语言视图（GET /panel/language/get）：
// lang=有效值；explicit=是否存在合法账号偏好；default=面板全局语言当前值。
func (s *Service) Language(ctx context.Context, userID int64) (*LanguageView, error) {
	def := s.PanelLanguage(ctx)
	view := &LanguageView{Lang: def, Explicit: false, Default: def}
	if s.prefs == nil {
		return view, nil
	}
	v, ok, err := s.prefs.GetPref(ctx, userID, prefKeyLang)
	if err != nil {
		return nil, errcode.ErrInternal
	}
	if ok && i18n.Valid(v) {
		view.Lang = v
		view.Explicit = true
	}
	return view, nil
}

// UpdateLanguage 保存该账号的界面语言偏好（POST /panel/language/update）：
// lang ∈ {zh-CN, en-US}，非法返回 AUTH_012 fields（field=lang）；写 user_pref
// 键 panel.lang（不写审计）；成功返回与 GET 同形（explicit=true）。下一次
// 请求即按新语言解析错误文案。
func (s *Service) UpdateLanguage(ctx context.Context, userID int64, lang string) (*LanguageView, error) {
	if !i18n.Valid(lang) {
		return nil, invalid(errcode.Field("lang", "只能选择 zh-CN 或 en-US", "Must be zh-CN or en-US"))
	}
	if s.prefs == nil {
		return nil, errcode.ErrInternal
	}
	if err := s.prefs.PutPref(ctx, userID, prefKeyLang, lang); err != nil {
		return nil, errcode.ErrInternal
	}
	def := s.PanelLanguage(ctx)
	return &LanguageView{Lang: lang, Explicit: true, Default: def}, nil
}
