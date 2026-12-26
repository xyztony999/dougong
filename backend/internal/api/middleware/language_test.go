package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	"github.com/gin-gonic/gin"
)

type fakeLangResolver struct {
	panel string
	users map[int64]string
}

func (f fakeLangResolver) PanelLanguage(context.Context) string { return f.panel }

func (f fakeLangResolver) UserLanguage(_ context.Context, userID int64) string {
	if v, ok := f.users[userID]; ok {
		return v
	}
	return f.panel
}

type fakeTokenVerifier struct {
	resolver fakeLangResolver
}

func (f fakeTokenVerifier) VerifyToken(_ context.Context, raw string) (*authsvc.Identity, error) {
	switch raw {
	case "ok":
		return &authsvc.Identity{UserID: 7, Username: "admin", Role: authsvc.RoleAdmin, CsrfToken: "csrf"}, nil
	case "expired":
		return nil, errcode.ErrSessionExpired
	default:
		return nil, errcode.ErrUnauthenticated
	}
}

func (f fakeTokenVerifier) UserLanguage(ctx context.Context, userID int64) string {
	return f.resolver.UserLanguage(ctx, userID)
}

// RequestLanguage 入口按面板默认语言挂载；AuthRequired 成功后按账号偏好覆盖；
// 会话无效/过期发生在身份识别之前 → 仍用面板默认语言。
func TestRequestLanguageAndAuthOverride(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resolver := fakeLangResolver{panel: "en-US", users: map[int64]string{7: "zh-CN"}}
	tv := fakeTokenVerifier{resolver: resolver}
	r := gin.New()
	r.Use(RequestLanguage(resolver))
	r.GET("/public", func(c *gin.Context) {
		c.String(200, i18n.FromContext(c.Request.Context()))
	})
	r.GET("/private", AuthRequired(tv), func(c *gin.Context) {
		lang := i18n.FromContext(c.Request.Context())
		// 用不同错误码的本地化文案同时断言账号语言已覆盖上下文。
		c.String(200, lang+":"+errcode.ErrForbidden.Localized(lang).Message())
	})

	// 未登录：面板默认 en-US。
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/public", nil))
	if w.Body.String() != "en-US" {
		t.Fatalf("public lang = %q, want en-US", w.Body.String())
	}

	// 无 cookie → AUTH_001 用面板默认 en-US。
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/private", nil))
	env := decodeTestEnvelope(t, w.Body.Bytes())
	if env.Code != "AUTH_001" || env.Message != "Not logged in or session invalid" {
		t.Fatalf("unauthenticated envelope en = %s", w.Body.String())
	}

	// 会话过期 → AUTH_002 用面板默认 en-US。
	req := httptest.NewRequest("GET", "/private", nil)
	req.AddCookie(&http.Cookie{Name: authsvc.SessionCookieName, Value: "expired"})
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	env = decodeTestEnvelope(t, w.Body.Bytes())
	if env.Code != "AUTH_002" || env.Message != "Session expired, please log in again" {
		t.Fatalf("expired envelope en = %s", w.Body.String())
	}

	// 有效会话：账号偏好 zh-CN 覆盖面板默认 en-US。
	req = httptest.NewRequest("GET", "/private", nil)
	req.AddCookie(&http.Cookie{Name: authsvc.SessionCookieName, Value: "ok"})
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Body.String() != "zh-CN:权限不足" {
		t.Fatalf("authenticated language override = %q", w.Body.String())
	}
}

func decodeTestEnvelope(t *testing.T, body []byte) struct {
	Code    any    `json:"code"`
	Message string `json:"message"`
} {
	t.Helper()
	var env struct {
		Code    any    `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("decode envelope: %v (body=%s)", err, body)
	}
	return env
}

// 边缘限流（身份识别之前）按面板默认语言输出 RATE_LIMITED 文案。
func TestRateLimitedUsesPanelLanguage(t *testing.T) {
	h := RateLimitHandler(RateLimitOptions{
		GlobalPerMinute: 1,
		AuthPerMinute:   1,
		ModulePrefixes:  []string{"/panel", "/auth"},
		PanelLanguage:   func(context.Context) string { return "en-US" },
	}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	if w := doRLReq(h, http.MethodPost, "/auth/session/login", "10.0.0.9"); w.Code != http.StatusOK {
		t.Fatalf("first status = %d", w.Code)
	}
	w := doRLReq(h, http.MethodPost, "/auth/session/login", "10.0.0.9")
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("second status = %d, want 429", w.Code)
	}
	env := decodeTestEnvelope(t, w.Body.Bytes())
	if env.Code != "RATE_LIMITED" || env.Message != "Too many requests, please try again later" {
		t.Fatalf("rate limited envelope = %s", w.Body.String())
	}
	// 中文默认（未注入面板语言）保持原中文文案。
	hZh := RateLimitHandler(RateLimitOptions{
		GlobalPerMinute: 1,
		AuthPerMinute:   1,
		ModulePrefixes:  []string{"/panel"},
	}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }))
	_ = doRLReq(hZh, http.MethodPost, "/panel/config/update", "10.0.0.8")
	w = doRLReq(hZh, http.MethodPost, "/panel/config/update", "10.0.0.8")
	if env := decodeTestEnvelope(t, w.Body.Bytes()); env.Message != "请求过于频繁，请稍后再试" {
		t.Fatalf("zh rate limited message = %q", env.Message)
	}
}
