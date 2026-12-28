package panel

import (
	"context"

	"github.com/dougong/dougong/backend/internal/errcode"
)

// 外观偏好（v0.8 D0 第 1 节 / api-panel-core.md v3.7 D-P28）：按账号存
// user_pref，两个相互独立的键——panel.theme（明暗模式，默认跟随系统）与
// panel.palette（配色主题，默认 indigo 预装）。无记录/值损坏视为未显式选择。
const (
	ThemeSystem  = "system"
	ThemeLight   = "light"
	ThemeDark    = "dark"
	prefKeyTheme = "panel.theme"

	PaletteWood   = "wood"
	PaletteIndigo = "indigo"
	PaletteBright = "bright"
	PaletteForest = "forest"
	PaletteDusk   = "dusk"
	PaletteInk    = "ink"
	// DefaultPalette 配色主题预装默认（D-P28：indigo）。
	DefaultPalette = PaletteIndigo
	prefKeyPalette = "panel.palette"
)

// PrefStore 是用户偏好读写（store/monitoring.PrefRepo 已实现；面板外观与
// 界面语言偏好复用同一张表 user_pref）。
type PrefStore interface {
	GetPref(ctx context.Context, userID int64, key string) (string, bool, error)
	PutPref(ctx context.Context, userID int64, key, value string) error
}

// WithPrefStore 注入用户偏好存储。未注入时读取视为未设置，写入拒绝。
func WithPrefStore(p PrefStore) Option {
	return func(s *Service) {
		if p != nil {
			s.prefs = p
		}
	}
}

// AppearanceView 是外观接口的响应（GET /panel/appearance/get 与
// POST /panel/appearance/update 同形，api-panel-core.md v3.7 D-P28）。
type AppearanceView struct {
	Theme           string `json:"theme"`
	Explicit        bool   `json:"explicit"`
	Palette         string `json:"palette"`
	PaletteExplicit bool   `json:"paletteExplicit"`
}

// UpdateAppearanceRequest 是 POST /panel/appearance/update 入参：theme /
// palette 至少提供一项；未提供项不变（nil 与缺省同义；非法值 AUTH_012
// fields〔field=theme / palette〕）。
type UpdateAppearanceRequest struct {
	Theme   *string `json:"theme"`
	Palette *string `json:"palette"`
}

func validTheme(theme string) bool {
	return theme == ThemeSystem || theme == ThemeLight || theme == ThemeDark
}

func validPalette(palette string) bool {
	return palette == PaletteWood || palette == PaletteIndigo || palette == PaletteBright ||
		palette == PaletteForest || palette == PaletteDusk || palette == PaletteInk
}

// Appearance 读取该账号的外观偏好：明暗模式无记录/损坏→system、explicit=false；
// 配色主题无记录/损坏→indigo（预装默认）、paletteExplicit=false。
func (s *Service) Appearance(ctx context.Context, userID int64) (*AppearanceView, error) {
	view := &AppearanceView{Theme: ThemeSystem, Palette: DefaultPalette}
	if s.prefs == nil {
		return view, nil
	}
	theme, ok, err := s.prefs.GetPref(ctx, userID, prefKeyTheme)
	if err != nil {
		return nil, errcode.ErrInternal
	}
	if ok && validTheme(theme) {
		view.Theme = theme
		view.Explicit = true
	}
	palette, ok, err := s.prefs.GetPref(ctx, userID, prefKeyPalette)
	if err != nil {
		return nil, errcode.ErrInternal
	}
	if ok && validPalette(palette) {
		view.Palette = palette
		view.PaletteExplicit = true
	}
	return view, nil
}

// UpdateAppearance 保存该账号的外观偏好：逐项校验（theme / palette），至少
// 提供一项；未提供项保持当前值；被改项 explicit/paletteExplicit=true。
// 取值非法返回 AUTH_012（fields 逐项）。
func (s *Service) UpdateAppearance(ctx context.Context, userID int64, req UpdateAppearanceRequest) (*AppearanceView, error) {
	if req.Theme == nil && req.Palette == nil {
		return nil, invalid(errcode.Field("body", "至少提供 theme 或 palette 之一", "Provide at least one of theme or palette"))
	}
	var fields []errcode.FieldError
	if req.Theme != nil && !validTheme(*req.Theme) {
		fields = append(fields, errcode.Field("theme", "只能选择跟随系统、浅色或深色", "Must be system, light or dark"))
	}
	if req.Palette != nil && !validPalette(*req.Palette) {
		fields = append(fields, errcode.Field("palette", "只能选择木构、靛蓝、明亮、松林、暮色或墨纸主题", "Must be wood, indigo, bright, forest, dusk or ink"))
	}
	if len(fields) > 0 {
		return nil, invalid(fields...)
	}
	if s.prefs == nil {
		return nil, errcode.ErrInternal
	}
	cur, err := s.Appearance(ctx, userID)
	if err != nil {
		return nil, err
	}
	view := &AppearanceView{
		Theme:           cur.Theme,
		Explicit:        cur.Explicit,
		Palette:         cur.Palette,
		PaletteExplicit: cur.PaletteExplicit,
	}
	if req.Theme != nil {
		if err := s.prefs.PutPref(ctx, userID, prefKeyTheme, *req.Theme); err != nil {
			return nil, errcode.ErrInternal
		}
		view.Theme = *req.Theme
		view.Explicit = true
	}
	if req.Palette != nil {
		if err := s.prefs.PutPref(ctx, userID, prefKeyPalette, *req.Palette); err != nil {
			return nil, errcode.ErrInternal
		}
		view.Palette = *req.Palette
		view.PaletteExplicit = true
	}
	return view, nil
}
