package panel

import (
	"encoding/json"
	"testing"
)

// ---- v0.8.0 重发：界面语言偏好 + 外观配色主题 + 错误消息语言 ----

type languageData struct {
	Lang     string `json:"lang"`
	Explicit bool   `json:"explicit"`
	Default  string `json:"default"`
}

type appearanceData struct {
	Theme           string `json:"theme"`
	Explicit        bool   `json:"explicit"`
	Palette         string `json:"palette"`
	PaletteExplicit bool   `json:"paletteExplicit"`
}

type fieldData struct {
	Fields []struct {
		Field   string `json:"field"`
		Message string `json:"message"`
	} `json:"fields"`
}

func decodeData[T any](t *testing.T, raw json.RawMessage) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode data %s: %v", raw, err)
	}
	return out
}

// TestLanguagePreferenceOverHTTP 覆盖 D-P27 两接口与错误消息语言解析：
// 未登录按面板默认、已登录按账号偏好（各账号互不影响）、切换后下一次请求生效、
// 非法值 AUTH_012 fields(field=lang)、两角色可改自己的、init/check.lang。
func TestLanguagePreferenceOverHTTP(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)

	// 未登录错误走面板默认语言（默认 zh-CN）。
	env, _ := do(t, app.ts, "GET", "/panel/config/detail", nil, nil, false)
	wantCode(t, env, "AUTH_001")
	if env.Message != "未登录或会话无效" {
		t.Fatalf("unauthenticated AUTH_001 message = %q, want zh-CN", env.Message)
	}

	// 默认识别：无账号偏好 → 面板默认 zh-CN，explicit=false。
	env, _ = do(t, app.ts, "GET", "/panel/language/get", nil, &admin, false)
	wantCode(t, env, "0")
	got := decodeData[languageData](t, env.Data)
	if got.Lang != "zh-CN" || got.Explicit || got.Default != "zh-CN" {
		t.Fatalf("language default = %+v", got)
	}

	// 建 readonly 账号（自己的语言偏好互不影响）。
	env, _ = do(t, app.ts, "POST", "/auth/user/create", map[string]any{
		"username": "watcher", "password": testCred, "role": "readonly",
	}, &admin, true)
	wantCode(t, env, "0")
	ro := login(t, app, "watcher")

	// 管理员改自己的语言为 en-US → 返回同形视图 explicit=true。
	env, _ = do(t, app.ts, "POST", "/panel/language/update", map[string]any{"lang": "en-US"}, &admin, true)
	wantCode(t, env, "0")
	got = decodeData[languageData](t, env.Data)
	if got.Lang != "en-US" || !got.Explicit || got.Default != "zh-CN" {
		t.Fatalf("language update = %+v", got)
	}
	env, _ = do(t, app.ts, "GET", "/panel/language/get", nil, &admin, false)
	wantCode(t, env, "0")
	got = decodeData[languageData](t, env.Data)
	if got.Lang != "en-US" || !got.Explicit || got.Default != "zh-CN" {
		t.Fatalf("language read back = %+v", got)
	}

	// 管理员后续请求立即按 en-US 输出错误文案（message / fields[].message）。
	env, _ = do(t, app.ts, "POST", "/panel/language/update", map[string]any{"lang": "fr-FR"}, &admin, true)
	wantCode(t, env, "AUTH_012")
	if env.Message != "Invalid parameters" {
		t.Fatalf("en-US AUTH_012 message = %q", env.Message)
	}
	fd := decodeData[fieldData](t, env.Data)
	if len(fd.Fields) != 1 || fd.Fields[0].Field != "lang" || fd.Fields[0].Message != "Must be zh-CN or en-US" {
		t.Fatalf("en-US lang field = %+v", fd.Fields)
	}

	env, _ = do(t, app.ts, "POST", "/panel/config/update", map[string]any{"listenPort": 80}, &admin, true)
	wantCode(t, env, "AUTH_012")
	if env.Message != "Invalid parameters" {
		t.Fatalf("en-US config AUTH_012 message = %q", env.Message)
	}
	fd = decodeData[fieldData](t, env.Data)
	if len(fd.Fields) != 1 || fd.Fields[0].Field != "listenPort" ||
		fd.Fields[0].Message != "Listen port must be within 1024..65535" {
		t.Fatalf("en-US listenPort field = %+v", fd.Fields)
	}
	env, _ = do(t, app.ts, "POST", "/panel/config/update", map[string]any{"listenScope": "custom"}, &admin, true)
	wantCode(t, env, "PANEL_001")
	if env.Message != "A valid listen address is required when listen scope is custom" {
		t.Fatalf("en-US PANEL_001 message = %q", env.Message)
	}
	// 缺 CSRF（已登录身份仍可解析，AUTH_003 按账号偏好 en-US）。
	env, _ = do(t, app.ts, "POST", "/panel/language/update", map[string]any{"lang": "zh-CN"}, &admin, false)
	wantCode(t, env, "AUTH_003")
	if env.Message != "Request rejected: CSRF validation failed" {
		t.Fatalf("en-US AUTH_003 message = %q", env.Message)
	}

	// readonly 仍按 zh-CN（未选偏好、面板默认 zh-CN）：越界 AUTH_008 中文。
	env, _ = do(t, app.ts, "POST", "/panel/config/update", map[string]any{"updateCheck": true}, &ro, true)
	wantCode(t, env, "AUTH_008")
	if env.Message != "权限不足" {
		t.Fatalf("readonly zh-CN AUTH_008 message = %q", env.Message)
	}
	// readonly 可改自己的语言偏好，不影响管理员。
	env, _ = do(t, app.ts, "POST", "/panel/language/update", map[string]any{"lang": "en-US"}, &ro, true)
	wantCode(t, env, "0")
	got = decodeData[languageData](t, env.Data)
	if got.Lang != "en-US" || !got.Explicit || got.Default != "zh-CN" {
		t.Fatalf("readonly language update = %+v", got)
	}
	env, _ = do(t, app.ts, "POST", "/panel/config/update", map[string]any{"updateCheck": true}, &ro, true)
	wantCode(t, env, "AUTH_008")
	if env.Message != "Insufficient permissions" {
		t.Fatalf("readonly en-US AUTH_008 message = %q", env.Message)
	}
	// 管理员仍是 en-US。
	env, _ = do(t, app.ts, "GET", "/panel/language/get", nil, &admin, false)
	wantCode(t, env, "0")
	if got = decodeData[languageData](t, env.Data); got.Lang != "en-US" || !got.Explicit {
		t.Fatalf("admin preference changed by readonly: %+v", got)
	}

	// 面板全局默认语言改为 en-US（config/update）：未登录请求与 init/check 跟随。
	env, _ = do(t, app.ts, "POST", "/panel/config/update", map[string]any{"lang": "en-US"}, &admin, true)
	wantCode(t, env, "0")
	env, _ = do(t, app.ts, "GET", "/auth/init/check", nil, nil, false)
	wantCode(t, env, "0")
	var initSt struct {
		Initialized bool   `json:"initialized"`
		AllowWizard bool   `json:"allowWizard"`
		Lang        string `json:"lang"`
	}
	if err := json.Unmarshal(env.Data, &initSt); err != nil || !initSt.Initialized || initSt.AllowWizard || initSt.Lang != "en-US" {
		t.Fatalf("init/check after panel lang en-US = %s", env.Data)
	}
	// 未登录 AUTH_001 与登录失败 AUTH_005 按面板默认 en-US。
	env, _ = do(t, app.ts, "GET", "/panel/config/detail", nil, nil, false)
	wantCode(t, env, "AUTH_001")
	if env.Message != "Not logged in or session invalid" {
		t.Fatalf("unauthenticated AUTH_001 under panel en-US = %q", env.Message)
	}
	env, _ = do(t, app.ts, "POST", "/auth/session/login", map[string]any{
		"username": "admin", "password": "wrong-password",
	}, nil, false)
	wantCode(t, env, "AUTH_005")
	if env.Message != "Invalid username or password" {
		t.Fatalf("unauthenticated AUTH_005 under panel en-US = %q", env.Message)
	}
	// 显式 zh-CN 偏好覆盖面板 en-US。
	env, _ = do(t, app.ts, "POST", "/panel/language/update", map[string]any{"lang": "zh-CN"}, &ro, true)
	wantCode(t, env, "0")
	got = decodeData[languageData](t, env.Data)
	if got.Lang != "zh-CN" || !got.Explicit || got.Default != "en-US" {
		t.Fatalf("explicit zh-CN override view = %+v", got)
	}
	env, _ = do(t, app.ts, "POST", "/panel/config/update", map[string]any{"updateCheck": true}, &ro, true)
	wantCode(t, env, "AUTH_008")
	if env.Message != "权限不足" {
		t.Fatalf("explicit zh-CN override AUTH_008 = %q", env.Message)
	}
}

// TestAppearanceHTTP 覆盖 D-P28：GET 三段式路径、palette 默认/显式/校验、
// theme?/palette? 部分更新、两角色可改自己的、非法值 AUTH_012 fields。
func TestAppearanceHTTP(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)

	env, _ := do(t, app.ts, "GET", "/panel/appearance/get", nil, &admin, false)
	wantCode(t, env, "0")
	got := decodeData[appearanceData](t, env.Data)
	if got.Theme != "system" || got.Explicit || got.Palette != "indigo" || got.PaletteExplicit {
		t.Fatalf("appearance defaults = %+v", got)
	}

	// 只改 palette：theme 保持默认。
	env, _ = do(t, app.ts, "POST", "/panel/appearance/update", map[string]any{"palette": "bright"}, &admin, true)
	wantCode(t, env, "0")
	got = decodeData[appearanceData](t, env.Data)
	if got.Theme != "system" || got.Explicit || got.Palette != "bright" || !got.PaletteExplicit {
		t.Fatalf("palette update = %+v", got)
	}

	// 只改 theme：palette 保持不变。
	env, _ = do(t, app.ts, "POST", "/panel/appearance/update", map[string]any{"theme": "dark"}, &admin, true)
	wantCode(t, env, "0")
	got = decodeData[appearanceData](t, env.Data)
	if got.Theme != "dark" || !got.Explicit || got.Palette != "bright" || !got.PaletteExplicit {
		t.Fatalf("theme update = %+v", got)
	}
	env, _ = do(t, app.ts, "GET", "/panel/appearance/get", nil, &admin, false)
	wantCode(t, env, "0")
	got = decodeData[appearanceData](t, env.Data)
	if got.Theme != "dark" || !got.Explicit || got.Palette != "bright" || !got.PaletteExplicit {
		t.Fatalf("appearance read back = %+v", got)
	}

	// 两项同时提交。
	env, _ = do(t, app.ts, "POST", "/panel/appearance/update",
		map[string]any{"theme": "system", "palette": "wood"}, &admin, true)
	wantCode(t, env, "0")
	got = decodeData[appearanceData](t, env.Data)
	if got.Theme != "system" || !got.Explicit || got.Palette != "wood" || !got.PaletteExplicit {
		t.Fatalf("both update = %+v", got)
	}

	// 中文请求下非法值字段文案保持原中文；fields[].field=theme/palette。
	env, _ = do(t, app.ts, "POST", "/panel/appearance/update", map[string]any{"theme": "blue"}, &admin, true)
	wantCode(t, env, "AUTH_012")
	if env.Message != "参数错误" {
		t.Fatalf("zh-CN AUTH_012 message = %q", env.Message)
	}
	fd := decodeData[fieldData](t, env.Data)
	if len(fd.Fields) != 1 || fd.Fields[0].Field != "theme" || fd.Fields[0].Message != "只能选择跟随系统、浅色或深色" {
		t.Fatalf("zh-CN theme field = %+v", fd.Fields)
	}
	env, _ = do(t, app.ts, "POST", "/panel/appearance/update", map[string]any{"palette": "neon"}, &admin, true)
	wantCode(t, env, "AUTH_012")
	fd = decodeData[fieldData](t, env.Data)
	if len(fd.Fields) != 1 || fd.Fields[0].Field != "palette" || fd.Fields[0].Message != "只能选择木构、靛蓝、明亮、松林、暮色或墨纸主题" {
		t.Fatalf("zh-CN palette field = %+v", fd.Fields)
	}
	env, _ = do(t, app.ts, "POST", "/panel/appearance/update", map[string]any{"theme": "blue", "palette": "neon"}, &admin, true)
	wantCode(t, env, "AUTH_012")
	fd = decodeData[fieldData](t, env.Data)
	if len(fd.Fields) != 2 || fd.Fields[0].Field != "theme" || fd.Fields[1].Field != "palette" {
		t.Fatalf("both invalid fields = %+v", fd.Fields)
	}
	env, _ = do(t, app.ts, "POST", "/panel/appearance/update", map[string]any{}, &admin, true)
	wantCode(t, env, "AUTH_012")
	fd = decodeData[fieldData](t, env.Data)
	if len(fd.Fields) != 1 || fd.Fields[0].Field != "body" {
		t.Fatalf("empty appearance req fields = %+v", fd.Fields)
	}

	// 管理员切到 en-US 后非法值字段文案输出英文。
	env, _ = do(t, app.ts, "POST", "/panel/language/update", map[string]any{"lang": "en-US"}, &admin, true)
	wantCode(t, env, "0")
	env, _ = do(t, app.ts, "POST", "/panel/appearance/update", map[string]any{"palette": "neon"}, &admin, true)
	wantCode(t, env, "AUTH_012")
	if env.Message != "Invalid parameters" {
		t.Fatalf("en-US AUTH_012 message = %q", env.Message)
	}
	fd = decodeData[fieldData](t, env.Data)
	if len(fd.Fields) != 1 || fd.Fields[0].Field != "palette" || fd.Fields[0].Message != "Must be wood, indigo, bright, forest, dusk or ink" {
		t.Fatalf("en-US palette field = %+v", fd.Fields)
	}

	// 两角色可改自己的、互不影响；缺 CSRF → AUTH_003。
	env, _ = do(t, app.ts, "GET", "/panel/appearance/get", nil, &admin, false)
	wantCode(t, env, "0")
	adminView := decodeData[appearanceData](t, env.Data)
	env, _ = do(t, app.ts, "POST", "/auth/user/create", map[string]any{
		"username": "watcher", "password": testCred, "role": "readonly",
	}, &admin, true)
	wantCode(t, env, "0")
	ro := login(t, app, "watcher")
	env, _ = do(t, app.ts, "GET", "/panel/appearance/get", nil, &ro, false)
	wantCode(t, env, "0")
	if roView := decodeData[appearanceData](t, env.Data); roView.Theme != "system" || roView.Palette != "indigo" || roView.PaletteExplicit {
		t.Fatalf("readonly appearance default = %+v", roView)
	}
	env, _ = do(t, app.ts, "POST", "/panel/appearance/update", map[string]any{"palette": "indigo"}, &ro, true)
	wantCode(t, env, "0")
	if roView := decodeData[appearanceData](t, env.Data); roView.Palette != "indigo" || !roView.PaletteExplicit {
		t.Fatalf("readonly palette update = %+v", roView)
	}
	env, _ = do(t, app.ts, "GET", "/panel/appearance/get", nil, &admin, false)
	wantCode(t, env, "0")
	if after := decodeData[appearanceData](t, env.Data); after != adminView {
		t.Fatalf("admin appearance changed by readonly: %+v -> %+v", adminView, after)
	}
	env, _ = do(t, app.ts, "POST", "/panel/appearance/update", map[string]any{"palette": "wood"}, &admin, false)
	wantCode(t, env, "AUTH_003")
}

// TestConfigLangEnUSOverHTTP：config/update 接受 en-US、PANEL_006 保留、
// detail.lang.supported 两项。
func TestConfigLangEnUSOverHTTP(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)

	env, _ := do(t, app.ts, "GET", "/panel/config/detail", nil, &admin, false)
	wantCode(t, env, "0")
	var detail struct {
		Lang struct {
			Value     string   `json:"value"`
			Supported []string `json:"supported"`
		} `json:"lang"`
	}
	if err := json.Unmarshal(env.Data, &detail); err != nil {
		t.Fatalf("detail decode: %v", err)
	}
	if len(detail.Lang.Supported) != 2 || detail.Lang.Supported[0] != "zh-CN" || detail.Lang.Supported[1] != "en-US" {
		t.Fatalf("detail lang.supported = %v", detail.Lang.Supported)
	}

	// 非法取值 → PANEL_006（中文请求中文文案）。
	env, _ = do(t, app.ts, "POST", "/panel/config/update", map[string]any{"lang": "fr-FR"}, &admin, true)
	wantCode(t, env, "PANEL_006")
	if env.Message != "界面语言取值不受支持" {
		t.Fatalf("zh-CN PANEL_006 message = %q", env.Message)
	}

	// en-US 接受并落库；响应同 detail 结构。
	env, _ = do(t, app.ts, "POST", "/panel/config/update", map[string]any{"lang": "en-US"}, &admin, true)
	wantCode(t, env, "0")
	if err := json.Unmarshal(env.Data, &detail); err != nil || detail.Lang.Value != "en-US" {
		t.Fatalf("lang update response = %s", env.Data)
	}
	// 管理员仍在 zh-CN 请求上下文下（账号无偏好，面板默认已变更 → 后续请求默认 en-US）。
	env, _ = do(t, app.ts, "GET", "/panel/config/detail", nil, &admin, false)
	wantCode(t, env, "0")
	if err := json.Unmarshal(env.Data, &detail); err != nil || detail.Lang.Value != "en-US" {
		t.Fatalf("detail after lang update = %s", env.Data)
	}
	// 面板默认 en-US 下 PANEL_006 输出英文。
	env, _ = do(t, app.ts, "POST", "/panel/config/update", map[string]any{"lang": "fr-FR"}, &admin, true)
	wantCode(t, env, "PANEL_006")
	if env.Message != "Unsupported interface language value" {
		t.Fatalf("en-US PANEL_006 message = %q", env.Message)
	}
}

// TestPanelDataReasonEnglishHTTP：错误载荷中面向用户的 data.reason 按请求
// 语言输出英文；机器字段不变。
func TestPanelDataReasonEnglishHTTP(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)

	// 管理员切 en-US。
	env, _ := do(t, app.ts, "POST", "/panel/language/update", map[string]any{"lang": "en-US"}, &admin, true)
	wantCode(t, env, "0")

	// 绑定域名后触发 cert/request：通道未装配 → PANEL_008 data.reason。
	env, _ = do(t, app.ts, "POST", "/panel/config/update",
		map[string]any{"bindDomain": "panel.example.com"}, &admin, true)
	wantCode(t, env, "0")
	const host = "panel.example.com"
	env = doWithHost(t, app.ts, "POST", "/panel/cert/request", nil, &admin, true, host)
	wantCode(t, env, "PANEL_008")
	if env.Message != "nginx not found or port 80 not listening" {
		t.Fatalf("en-US PANEL_008 message = %q", env.Message)
	}
	var payload struct {
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal(env.Data, &payload); err != nil {
		t.Fatalf("PANEL_008 data decode: %s", env.Data)
	}
	if payload.Reason != "The panel certificate ACME channel is not configured" {
		t.Fatalf("en-US PANEL_008 data.reason = %q", payload.Reason)
	}
}
