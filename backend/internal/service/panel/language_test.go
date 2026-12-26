package panel

import (
	"context"
	"errors"
	"testing"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
)

func TestLanguagePreferenceAndResolution(t *testing.T) {
	ctx := context.Background()
	svc, db := newTestService(t)
	prefs := newMemPrefs()
	svc.prefs = prefs

	// 1) 默认：无账号偏好、面板默认 zh-CN。
	view, err := svc.Language(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if view.Lang != LangZhCN || view.Explicit || view.Default != LangZhCN {
		t.Fatalf("default language view = %+v", view)
	}
	if got := svc.UserLanguage(ctx, 1); got != LangZhCN {
		t.Fatalf("UserLanguage default = %q", got)
	}
	if got := svc.PanelLanguage(ctx); got != LangZhCN {
		t.Fatalf("PanelLanguage default = %q", got)
	}

	// 2) 保存账号偏好 en-US：返回同形显式视图；不写审计。
	saved, err := svc.UpdateLanguage(ctx, 1, LangEnUS)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Lang != LangEnUS || !saved.Explicit || saved.Default != LangZhCN {
		t.Fatalf("saved language view = %+v", saved)
	}
	again, err := svc.Language(ctx, 1)
	if err != nil || *again != *saved {
		t.Fatalf("read back language = %+v err=%v", again, err)
	}
	if got := svc.UserLanguage(ctx, 1); got != LangEnUS {
		t.Fatalf("UserLanguage after save = %q", got)
	}
	if got := svc.UserLanguage(ctx, 2); got != LangZhCN {
		t.Fatalf("other user UserLanguage = %q, want panel default zh-CN", got)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM audit_log`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("language pref update must not write audit: n=%d err=%v", n, err)
	}

	// 3) 非法值：AUTH_012 fields(field=lang)，中英双语文案，不写入。
	_, err = svc.UpdateLanguage(ctx, 1, "fr-FR")
	fields := validationFields(t, err)
	if len(fields) != 1 || fields[0].Field != "lang" ||
		fields[0].Message != "只能选择 zh-CN 或 en-US" || fields[0].MessageEn != "Must be zh-CN or en-US" {
		t.Fatalf("invalid lang fields = %+v", fields)
	}
	if got := svc.UserLanguage(ctx, 1); got != LangEnUS {
		t.Fatalf("invalid update must not change pref: %q", got)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM audit_log`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("invalid language update must not write audit: n=%d err=%v", n, err)
	}

	// 4) 面板全局默认改为 en-US：无偏好账号回落面板默认；显式 zh-CN 账号覆盖之。
	if _, err := svc.UpdateConfig(ctx, adminActor(), UpdateConfigRequest{Lang: ptr(LangEnUS)}); err != nil {
		t.Fatalf("config update lang en-US: %v", err)
	}
	if got := svc.PanelLanguage(ctx); got != LangEnUS {
		t.Fatalf("PanelLanguage after config update = %q", got)
	}
	noPref, err := svc.Language(ctx, 2)
	if err != nil || noPref.Lang != LangEnUS || noPref.Explicit || noPref.Default != LangEnUS {
		t.Fatalf("no-pref user under panel en-US = %+v err=%v", noPref, err)
	}
	if got := svc.UserLanguage(ctx, 2); got != LangEnUS {
		t.Fatalf("UserLanguage no-pref = %q, want panel default en-US", got)
	}
	if _, err := svc.UpdateLanguage(ctx, 3, LangZhCN); err != nil {
		t.Fatalf("user 3 set zh-CN: %v", err)
	}
	if got := svc.UserLanguage(ctx, 3); got != LangZhCN {
		t.Fatalf("explicit zh-CN preference must override panel en-US, got %q", got)
	}
	prefZh, err := svc.Language(ctx, 3)
	if err != nil || prefZh.Lang != LangZhCN || !prefZh.Explicit || prefZh.Default != LangEnUS {
		t.Fatalf("explicit zh-CN view = %+v err=%v", prefZh, err)
	}

	// 5) 损坏的账号偏好视为未选，回落面板默认。
	prefs.values[prefs.key(4, prefKeyLang)] = "ja-JP"
	if got := svc.UserLanguage(ctx, 4); got != LangEnUS {
		t.Fatalf("invalid pref should fall back to panel default en-US, got %q", got)
	}
	badPrefView, err := svc.Language(ctx, 4)
	if err != nil || badPrefView.Lang != LangEnUS || badPrefView.Explicit {
		t.Fatalf("invalid pref view = %+v err=%v", badPrefView, err)
	}

	// 6) 面板全局值损坏时回落 zh-CN（不会被当作有效语言输出）。
	if _, err := db.Exec(`UPDATE panel_config SET lang = 'ja-JP' WHERE id = 1`); err != nil {
		t.Fatalf("set invalid panel lang: %v", err)
	}
	if got := svc.PanelLanguage(ctx); got != LangZhCN {
		t.Fatalf("invalid panel lang must fall back zh-CN, got %q", got)
	}
	if got := svc.UserLanguage(ctx, 4); got != LangZhCN {
		t.Fatalf("invalid pref + invalid panel lang must fall back zh-CN, got %q", got)
	}

	// 7) config/update 仅接受 zh-CN / en-US，其余 PANEL_006（双语已补）。
	_, err = svc.UpdateConfig(ctx, adminActor(), UpdateConfigRequest{Lang: ptr("ja-JP")})
	wantSymbol(t, err, "PANEL_006")
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatalf("want errcode, got %v", err)
	}
	if ec.Message() != "界面语言取值不受支持" || ec.Localized("en-US").Message() != "Unsupported interface language value" {
		t.Fatalf("PANEL_006 messages = %q / %q", ec.Message(), ec.Localized("en-US").Message())
	}
}

// failErrReason 供 last_error 落库与审计 detail：双语静态原因取中文默认
// （服务端记录不随请求语言翻译），外部命令原始输出原样返回。
func TestFailErrReasonKeepsDefaultLanguage(t *testing.T) {
	e := errcode.ErrPanelNginxUnavailable.WithData(ReasonData{
		Reason: i18n.B("面板证书 ACME 通道未装配", "The panel certificate ACME channel is not configured"),
	})
	if got := failErrReason(e); got != "面板证书 ACME 通道未装配" {
		t.Fatalf("failErrReason bilingual = %q, want zh-CN default", got)
	}
	raw := errcode.ErrPanelAcmeFailed.WithData(ReasonData{Reason: "acme: connection refused"})
	if got := failErrReason(raw); got != "acme: connection refused" {
		t.Fatalf("failErrReason raw = %q", got)
	}
	// 响应层按请求语言输出英文（Localized 展开 data.reason 中的双语 Text）。
	en := e.Localized("en-US").Data().(ReasonData)
	if en.Reason != "The panel certificate ACME channel is not configured" {
		t.Fatalf("Localized en reason = %#v", en.Reason)
	}
	zh := e.Localized("zh-CN").Data().(ReasonData)
	if zh.Reason != "面板证书 ACME 通道未装配" {
		t.Fatalf("Localized zh reason = %#v", zh.Reason)
	}
	// 动态双语原因（reasonError）：日志/审计取中文默认，响应按语言选字。
	perr := reasonErr("未发现监听 80 端口的 server 块（x）", "No server block listening on port 80 was found (x)")
	dyn := errcode.ErrPanelNginxUnavailable.WithData(ReasonData{Reason: reasonValue(perr)})
	if got := failErrReason(dyn); got != "未发现监听 80 端口的 server 块（x）" {
		t.Fatalf("dynamic failErrReason = %q, want zh default", got)
	}
	if en := dyn.Localized("en-US").Data().(ReasonData); en.Reason != "No server block listening on port 80 was found (x)" {
		t.Fatalf("dynamic en reason = %#v", en.Reason)
	}
}

func TestLanguagePrefsUnavailable(t *testing.T) {
	ctx := context.Background()
	svc, _ := newTestService(t) // 未注入 PrefStore
	view, err := svc.Language(ctx, 1)
	if err != nil || view.Lang != LangZhCN || view.Explicit || view.Default != LangZhCN {
		t.Fatalf("no prefs Language = %+v err=%v", view, err)
	}
	_, err = svc.UpdateLanguage(ctx, 1, LangEnUS)
	wantSymbol(t, err, "INTERNAL")
	// 独立构造（无 store）时面板默认同样回落 zh-CN。
	bare := New(nil, WithPrefStore(newMemPrefs()))
	if got := bare.PanelLanguage(ctx); got != LangZhCN {
		t.Fatalf("bare PanelLanguage = %q", got)
	}
}
