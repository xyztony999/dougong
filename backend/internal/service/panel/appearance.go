package panel

import (
	"context"

	"github.com/dougong/dougong/internal/errcode"
)

// 外观选择（v0.8 D0 第 1 节）。按账号存在 user_pref，键 panel.theme。
// 没有记过时视为跟随系统，explicit=false，调用方保留浏览器上的选择。
const (
	ThemeSystem  = "system"
	ThemeLight   = "light"
	ThemeDark    = "dark"
	prefKeyTheme = "panel.theme"
)

// PrefStore 是用户偏好读写（store/monitoring.PrefRepo 已实现；面板外观复用同一张表）。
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

// AppearanceView 是外观接口的响应。
type AppearanceView struct {
	Theme    string `json:"theme"`
	Explicit bool   `json:"explicit"`
}

func validTheme(theme string) bool {
	return theme == ThemeSystem || theme == ThemeLight || theme == ThemeDark
}

// Appearance 读取该账号的外观。无记录或值损坏时返回跟随系统且 explicit=false。
func (s *Service) Appearance(ctx context.Context, userID int64) (*AppearanceView, error) {
	if s.prefs == nil {
		return &AppearanceView{Theme: ThemeSystem, Explicit: false}, nil
	}
	value, ok, err := s.prefs.GetPref(ctx, userID, prefKeyTheme)
	if err != nil {
		return nil, errcode.ErrInternal
	}
	if !ok || !validTheme(value) {
		return &AppearanceView{Theme: ThemeSystem, Explicit: false}, nil
	}
	return &AppearanceView{Theme: value, Explicit: true}, nil
}

// UpdateAppearance 保存该账号的外观。取值非法返回 AUTH_012。
func (s *Service) UpdateAppearance(ctx context.Context, userID int64, theme string) (*AppearanceView, error) {
	if !validTheme(theme) {
		return nil, errcode.ErrValidation.WithFields(errcode.FieldError{
			Field: "theme", Message: "只能选择跟随系统、浅色或深色",
		})
	}
	if s.prefs == nil {
		return nil, errcode.ErrInternal
	}
	if err := s.prefs.PutPref(ctx, userID, prefKeyTheme, theme); err != nil {
		return nil, errcode.ErrInternal
	}
	return &AppearanceView{Theme: theme, Explicit: true}, nil
}
