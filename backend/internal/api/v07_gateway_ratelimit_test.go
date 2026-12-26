// v07_gateway_ratelimit_test.go 限流与可信代理的真实网关回归（v0.7 D-P24/
// D-P25；范本 internal/api/entry_stale_prefix_test.go）：打穿 EntryPathHandler
// → HostGuard → RateLimitHandler → gin 引擎全链——
//
//	① 内部回环通道（/dbtool/gate/、/dbtool/signon/）在限流器饱和后仍落在
//	   专用路由、不被 429（v0.6.11 教训的延续：内部端点必须始终可达其防护
//	   链，nginx 以其状态码为放行信号——429/404 形态变化都不得伪造放行）；
//	② 入口路径前缀下的认证入口与裸路径计入同一桶（剥前缀后的规范路径分桶）；
//	③ 入口关闭时带旧前缀的内部端点仍标准 404（限流器不得改变收口语义）。
package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dougong/dougong/backend/internal/api/middleware"
	"github.com/gin-gonic/gin"
)

// newGateChain 构造真实链序：EntryPathHandler → HostGuard → RateLimitHandler
// → gin 引擎；引擎内注册 db-tools 内部端点的专用路由（模拟生产形态）与其余
// 路径的页面兜底（SPA 首页文档）——内部端点必须始终落在专用路由，不得因限
// 流器饱和被 429、更不得落入页面兜底被伪造放行（v0.6.11 教训）。
func newGateChain(t *testing.T, global, auth int) http.Handler {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.GET("/dbtool/gate/verify", func(c *gin.Context) { c.String(200, "gate-dedicated") })
	engine.POST("/dbtool/signon/verify", func(c *gin.Context) { c.String(200, "signon-dedicated") })
	engine.NoRoute(func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(200, "<!DOCTYPE html><html>fallback-index</html>")
	})
	rl := middleware.RateLimitHandler(middleware.RateLimitOptions{
		GlobalPerMinute: global,
		AuthPerMinute:   auth,
		TrustedProxies:  []string{"127.0.0.1", "::1"},
		ModulePrefixes:  []string{"/auth", "/panel", "/dbtool", "/terminal"},
	}, engine)
	return middleware.EntryPathHandler(fakeEntrySource{enabled: false}, rl)
}

func chainReq(h http.Handler, method, target, ip string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, nil)
	r.RemoteAddr = ip + ":20000"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// TestGatewayRateLimitInternalEndpointsExempt 限流器饱和后内部端点仍走专用
// 路由（豁免集合）：gate/verify 不吃 429——其响应状态始终由防护链决定；
// signon/verify 同理。带旧入口前缀的内部路径在入口关闭态仍标准 404（收口
// 语义不被限流中间件改变）。
func TestGatewayRateLimitInternalEndpointsExempt(t *testing.T) {
	h := newGateChain(t, 1, 1) // 阈值 1：任何计入请求即饱和
	// 先耗尽同来源全局额度（页面兜底路径，计入 global）。
	if w := chainReq(h, http.MethodPost, "/panel/config/update", "9.9.9.9"); w.Code != http.StatusOK {
		t.Fatalf("预热请求 status = %d, want 200", w.Code)
	}
	if w := chainReq(h, http.MethodPost, "/panel/config/update", "9.9.9.9"); w.Code != http.StatusTooManyRequests {
		t.Fatalf("第二条 status = %d, want 429（全局桶已饱和）", w.Code)
	}
	// 内部端点不被 429 且落在专用路由（非页面兜底文档）。
	if w := chainReq(h, http.MethodGet, "/dbtool/gate/verify", "9.9.9.9"); w.Code != http.StatusOK || w.Body.String() != "gate-dedicated" {
		t.Fatalf("GET gate/verify = %d %q, want 200 专用路由响应（限流器饱和后仍豁免）", w.Code, w.Body.String())
	}
	if w := chainReq(h, http.MethodPost, "/dbtool/signon/verify", "9.9.9.9"); w.Code != http.StatusOK || w.Body.String() != "signon-dedicated" {
		t.Fatalf("POST signon/verify = %d %q, want 200 专用路由响应", w.Code, w.Body.String())
	}
	// 页面兜底路径此刻仍应 429（限流器在位）。
	if w := chainReq(h, http.MethodPost, "/panel/config/update", "9.9.9.9"); w.Code != http.StatusTooManyRequests {
		t.Fatalf("饱和后普通路径 status = %d, want 429", w.Code)
	}
	// 入口关闭 + 带旧前缀的内部端点：标准 404（D-P22③ 收口语义保持）。
	if w := chainReq(h, http.MethodGet, "/old-entry/dbtool/gate/verify", "9.9.9.9"); w.Code != http.StatusNotFound {
		t.Fatalf("旧前缀内部端点 status = %d, want 标准 404", w.Code)
	}
}

// TestGatewayRateLimitEntryPrefixCanonicalBucketing 入口前缀剥除后的规范路径
// 分桶：开启入口形态下，/{entry}/auth/session/login 按剥前缀后的规范路径计入
// auth 桶（前缀形态不产生第二份额度）。
func TestGatewayRateLimitEntryPrefixCanonicalBucketing(t *testing.T) {
	s := useSPAFixture(t)
	src := fakeEntrySource{enabled: true, path: "secret9"}
	rl := middleware.RateLimitHandler(middleware.RateLimitOptions{
		GlobalPerMinute: 100, AuthPerMinute: 2,
		TrustedProxies: []string{"127.0.0.1"},
		ModulePrefixes: []string{"/auth", "/panel", "/dbtool"},
	}, s.engine)
	h := middleware.EntryPathHandler(src, rl)
	// 两次带前缀的认证入口（剥前缀后命中 auth 桶）。
	for i := 0; i < 2; i++ {
		if w := chainReq(h, http.MethodPost, "/secret9/auth/session/login", "9.9.9.9"); w.Code != http.StatusOK {
			t.Fatalf("带前缀 login #%d: status = %d, want 200", i, w.Code)
		}
	}
	// 第三次同前缀请求被更严桶拒绝——剥前缀后的规范路径 /auth/session/login
	// 计入 auth 桶（前缀形态不产生第二份额度；裸路径分桶由中间件单元测试
	// TestRateLimitAuthBucket 锁定）。
	w := chainReq(h, http.MethodPost, "/secret9/auth/session/login", "9.9.9.9")
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("login 第三条 status = %d, want 429（auth 更严桶已耗尽）", w.Code)
	}
	var env struct {
		Code string `json:"code"`
		Data struct {
			Scope string `json:"scope"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("包络解析: %v（body=%s）", err, w.Body.String())
	}
	if env.Code != "RATE_LIMITED" || env.Data.Scope != "auth" {
		t.Fatalf("包络 = %s（scope=%s）, want RATE_LIMITED/auth", env.Code, env.Data.Scope)
	}
}
