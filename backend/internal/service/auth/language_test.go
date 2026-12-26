package auth

import (
	"context"
	"testing"

	"github.com/dougong/dougong/backend/internal/i18n"
)

type fakeLanguageResolver struct {
	panel string
	prefs map[int64]string
}

func (f *fakeLanguageResolver) PanelLanguage(context.Context) string { return f.panel }

func (f *fakeLanguageResolver) UserLanguage(_ context.Context, userID int64) string {
	if v, ok := f.prefs[userID]; ok {
		return v
	}
	return f.panel
}

func TestInitCheckLangAndLanguageResolver(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := newTestService(t)

	// 未注入解析器：PanelLanguage 回落 zh-CN；InitCheck.lang=zh-CN。
	if got := svc.PanelLanguage(ctx); got != "zh-CN" {
		t.Fatalf("PanelLanguage without resolver = %q", got)
	}
	st, err := svc.InitCheck(ctx)
	if err != nil || st.Lang != "zh-CN" {
		t.Fatalf("InitCheck without resolver = %+v err=%v", st, err)
	}
	if svc.LanguageResolver() != nil {
		t.Fatal("resolver should be nil before injection")
	}
	if got := svc.UserLanguage(i18n.WithLanguage(ctx, "en-US"), 1); got != "en-US" {
		t.Fatalf("UserLanguage without resolver should keep ctx language, got %q", got)
	}

	// 注入解析器：init/check.lang = 面板全局默认语言（未设置/非法回落 zh-CN）。
	r := &fakeLanguageResolver{panel: "en-US", prefs: map[int64]string{1: "zh-CN"}}
	svc.SetLanguageResolver(r)
	if svc.LanguageResolver() != r {
		t.Fatal("LanguageResolver did not return injected resolver")
	}
	st, err = svc.InitCheck(ctx)
	if err != nil || st.Lang != "en-US" {
		t.Fatalf("InitCheck with panel en-US = %+v err=%v", st, err)
	}
	if got := svc.PanelLanguage(ctx); got != "en-US" {
		t.Fatalf("PanelLanguage with resolver = %q", got)
	}
	// 账号偏好优先于面板默认。
	if got := svc.UserLanguage(ctx, 1); got != "zh-CN" {
		t.Fatalf("UserLanguage account pref = %q, want zh-CN", got)
	}
	// 无账号偏好回落面板默认。
	if got := svc.UserLanguage(ctx, 2); got != "en-US" {
		t.Fatalf("UserLanguage fallback = %q, want en-US", got)
	}
	// 解析器给出非法值：PanelLanguage 归一 zh-CN；UserLanguage 回落当前上下文语言。
	r.panel = "ja-JP"
	if got := svc.PanelLanguage(ctx); got != "zh-CN" {
		t.Fatalf("PanelLanguage invalid = %q, want zh-CN", got)
	}
	if got := svc.UserLanguage(i18n.WithLanguage(ctx, "en-US"), 2); got != "en-US" {
		t.Fatalf("UserLanguage invalid resolver value fallback = %q, want ctx en-US", got)
	}
	st, err = svc.InitCheck(ctx)
	if err != nil || st.Lang != "zh-CN" {
		t.Fatalf("InitCheck invalid panel lang = %+v err=%v", st, err)
	}
}
