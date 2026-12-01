// ratelimit_test.go 访问频次管控回归（v0.7 D-P24，S-70）：双桶（global/auth）
// 令牌判定、豁免集合（内部回环通道/assets/页面导航）、429+Retry-After+包络
// RATE_LIMITED、来源地址解析与 gin ClientIP 同算法。真实网关（Entry→Host→
// RateLimit→引擎）回归见 internal/api/v07_gateway_ratelimit_test.go。
package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// newTestLimiter 构造小阈值限流器（测试毫秒级回填速率=阈值/60 每秒，短窗口
// 内近似不回填——断言容量即上限）。
func newTestLimiter(t *testing.T, global, auth int, trusted []string) http.Handler {
	t.Helper()
	return RateLimitHandler(RateLimitOptions{
		GlobalPerMinute: global,
		AuthPerMinute:   auth,
		TrustedProxies:  trusted,
		ModulePrefixes:  []string{"/panel", "/auth", "/dbtool", "/terminal"},
	}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("next"))
	}))
}

func doRLReq(h http.Handler, method, target, ip string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, nil)
	r.RemoteAddr = ip + ":12345"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// TestRateLimitGlobalBucket 全局桶：容量=每分钟阈值，超额请求 429+Retry-After
// +包络 RATE_LIMITED（data.scope=global）；其它来源不受影响。
func TestRateLimitGlobalBucket(t *testing.T) {
	h := newTestLimiter(t, 3, 100, nil)
	for i := 0; i < 3; i++ {
		if w := doRLReq(h, http.MethodPost, "/panel/config/update", "10.0.0.1"); w.Code != http.StatusOK {
			t.Fatalf("req %d: status = %d, want 200（容量内放行）", i, w.Code)
		}
	}
	w := doRLReq(h, http.MethodPost, "/panel/config/update", "10.0.0.1")
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("超限 status = %d, want 429", w.Code)
	}
	if ra := w.Header().Get("Retry-After"); ra == "" || ra == "0" {
		t.Fatalf("Retry-After = %q, want ≥1（向上取整）", ra)
	}
	var env struct {
		Code    any    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			RetryAfterSeconds int    `json:"retryAfterSeconds"`
			Scope             string `json:"scope"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("包络解析失败: %v（body=%s）", err, w.Body.String())
	}
	if env.Code != "RATE_LIMITED" || env.Data.Scope != "global" || env.Data.RetryAfterSeconds < 1 {
		t.Fatalf("包络 = %+v, want code=RATE_LIMITED scope=global retryAfterSeconds≥1", env)
	}
	// 其它来源不受影响。
	if w := doRLReq(h, http.MethodPost, "/panel/config/update", "10.0.0.2"); w.Code != http.StatusOK {
		t.Fatalf("其它来源 status = %d, want 200", w.Code)
	}
}

// TestRateLimitAuthBucket 认证入口更严桶：认证入口同时消耗 global 与 auth
// 两桶——auth（20/分，此处 2/分）先耗尽 → scope=auth；普通接口只耗 global。
func TestRateLimitAuthBucket(t *testing.T) {
	h := newTestLimiter(t, 100, 2, nil)
	for i := 0; i < 2; i++ {
		if w := doRLReq(h, http.MethodPost, "/auth/session/login", "10.0.0.1"); w.Code != http.StatusOK {
			t.Fatalf("login req %d: status = %d, want 200", i, w.Code)
		}
	}
	w := doRLReq(h, http.MethodPost, "/auth/session/login", "10.0.0.1")
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("auth 超限 status = %d, want 429", w.Code)
	}
	var env struct {
		Data struct {
			Scope string `json:"scope"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &env)
	if env.Data.Scope != "auth" {
		t.Fatalf("scope = %q, want auth（更严桶先耗尽）", env.Data.Scope)
	}
	// 认证入口耗尽不误伤同来源普通接口（auth 桶独立、拒绝时未消耗 global）。
	if w := doRLReq(h, http.MethodPost, "/panel/config/update", "10.0.0.1"); w.Code != http.StatusOK {
		t.Fatalf("普通接口 status = %d, want 200（auth 拒绝未连带 global）", w.Code)
	}
}

// TestRateLimitExemptions 豁免集合（D-P24③）：内部回环通道、/assets/ 哈希
// 资源、非模块前缀 GET/HEAD 页面导航不计入；模块前缀下未知路径（404 包络）
// 与 GET /terminal/session/connect 握手计入 global。
func TestRateLimitExemptions(t *testing.T) {
	h := newTestLimiter(t, 1, 100, nil)
	// 内部回环通道豁免（连续多次不受阈值 1 限制）。
	for i := 0; i < 5; i++ {
		if w := doRLReq(h, http.MethodGet, "/dbtool/gate/verify", "10.0.0.1"); w.Code != http.StatusOK {
			t.Fatalf("gate/verify req %d: status = %d, want 200（内部通道豁免）", i, w.Code)
		}
	}
	if w := doRLReq(h, http.MethodPost, "/dbtool/signon/verify", "10.0.0.1"); w.Code != http.StatusOK {
		t.Fatalf("signon/verify status = %d, want 200（内部通道豁免）", w.Code)
	}
	// /assets/ 哈希资源豁免。
	if w := doRLReq(h, http.MethodGet, "/assets/index-abc123.js", "10.0.0.2"); w.Code != http.StatusOK {
		t.Fatalf("/assets status = %d, want 200", w.Code)
	}
	// 非模块前缀 GET 页面导航豁免（SPA 深链）。
	if w := doRLReq(h, http.MethodGet, "/sites/12", "10.0.0.2"); w.Code != http.StatusOK {
		t.Fatalf("SPA 深链 status = %d, want 200", w.Code)
	}
	// 模块前缀未知路径计入（404 包络形态的请求也占额度）。
	if w := doRLReq(h, http.MethodGet, "/panel/nope", "10.0.0.2"); w.Code != http.StatusOK {
		t.Fatalf("模块未知路径 status = %d, want 200（next 放行语义）", w.Code)
	}
	if w := doRLReq(h, http.MethodGet, "/panel/nope2", "10.0.0.2"); w.Code != http.StatusTooManyRequests {
		t.Fatalf("模块未知路径第二条 status = %d, want 429（计入 global）", w.Code)
	}
	// terminal 握手（GET，模块前缀下）计入 global——不豁免（code-rounds R4）。
	if w := doRLReq(h, http.MethodGet, "/terminal/session/connect", "10.0.0.3"); w.Code != http.StatusOK {
		t.Fatalf("terminal 握手 status = %d, want 200", w.Code)
	}
	if w := doRLReq(h, http.MethodGet, "/terminal/session/connect", "10.0.0.3"); w.Code != http.StatusTooManyRequests {
		t.Fatalf("terminal 握手第二条 status = %d, want 429（握手计一次，不豁免）", w.Code)
	}
}

// TestRateLimitClientIPTrustedProxy 来源地址解析（D-P25，与 gin ClientIP 同
// 算法）：对端可信时自右向左取首个非可信地址；对端不可信时忽略 XFF（来访方
// 自填无效）；链上任一项非法=整头无效退对端。
func TestRateLimitClientIPTrustedProxy(t *testing.T) {
	r := newClientIPResolver([]string{"127.0.0.1", "::1", "10.0.0.0/8"})
	cases := []struct {
		remote, xff, want string
	}{
		{"127.0.0.1:1000", "203.0.113.7, 10.0.0.2", "203.0.113.7"}, // 可信链自右向左取首个非可信
		{"127.0.0.1:1000", "", "127.0.0.1"},                        // 无 XFF 退对端
		{"192.168.9.9:1000", "1.2.3.4", "192.168.9.9"},             // 对端不可信→忽略 XFF（防伪造）
		{"127.0.0.1:1000", "not-an-ip", "127.0.0.1"},               // 非法项=整头无效退对端
		{"203.0.113.99:1000", "", "203.0.113.99"},                  // 不可信对端直取
		{"[::1]:1000", "198.51.100.5, 127.0.0.1", "198.51.100.5"},  // IPv6 可信对端
	}
	for _, tc := range cases {
		if got := r.ClientIP(tc.remote, tc.xff); got != tc.want {
			t.Fatalf("ClientIP(%q, %q) = %q, want %q", tc.remote, tc.xff, got, tc.want)
		}
	}
	// 限流分桶按解析后的来源地址——经可信代理转发的访客按 XFF 里的真实来源
	// 计数（不同访客不同桶），对端不可信时按对端计数。
	h := newTestLimiter(t, 1, 100, []string{"127.0.0.1"})
	doXFF := func(ip, xff, target string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, target, nil)
		r.RemoteAddr = ip + ":1000"
		r.Header.Set("X-Forwarded-For", xff)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := doXFF("127.0.0.1", "203.0.113.7", "/panel/config/update"); w.Code != http.StatusOK {
		t.Fatalf("可信代理转发访客 A status = %d, want 200", w.Code)
	}
	if w := doXFF("127.0.0.1", "203.0.113.8", "/panel/config/update"); w.Code != http.StatusOK {
		t.Fatalf("可信代理转发访客 B status = %d, want 200（按真实来源分桶，不合并计数）", w.Code)
	}
	if w := doXFF("127.0.0.1", "203.0.113.7", "/panel/config/update"); w.Code != http.StatusTooManyRequests {
		t.Fatalf("访客 A 第二条 status = %d, want 429", w.Code)
	}
}

// TestRateLimitTrackedEviction 跟踪来源地址上限：达到上限后新来源仍可计数
// （最久未活跃项被淘汰——防护自身不成为内存放大面）。
func TestRateLimitTrackedEviction(t *testing.T) {
	st := newBucketStore(1000)
	st.mu.Lock()
	for i := 0; i < rateLimitTrackedMax; i++ {
		st.entries[fmtIP(i)] = &bucketState{tokens: 1, last: st.now().Add(-time.Hour)}
	}
	st.mu.Unlock()
	// 第 10001 个来源 take：淘汰最久未活跃项后放行（新桶满容量语义）。
	ok, _ := st.take("10.9.9.9")
	if !ok {
		t.Fatalf("跟踪上限后新来源 take 失败, want 淘汰最久未活跃项后放行")
	}
	st.mu.Lock()
	n := len(st.entries)
	st.mu.Unlock()
	if n > rateLimitTrackedMax {
		t.Fatalf("entries = %d, want ≤ %d", n, rateLimitTrackedMax)
	}
}

func fmtIP(i int) string {
	return "10.1." + itoaPrefix(i/256) + "." + itoaPrefix(i%256)
}

func itoaPrefix(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

// TestAuthRateLimitPathsLocked 认证入口集合字面量锁定（api-panel-core §3.4
// AUTH_RATE_LIMIT_PATHS：路径以 account-auth 文档为准，六个均 POST）。
func TestAuthRateLimitPathsLocked(t *testing.T) {
	want := []string{
		"/auth/session/login",
		"/auth/session/totp-verify",
		"/auth/session/passkey-verify",
		"/auth/webauthn/login-begin",
		"/auth/webauthn/login-finish",
		"/auth/session/recovery-login",
	}
	if len(AuthRateLimitPaths) != len(want) {
		t.Fatalf("AUTH_RATE_LIMIT_PATHS = %v, want %v", AuthRateLimitPaths, want)
	}
	for i, p := range want {
		if AuthRateLimitPaths[i] != p || !strings.HasPrefix(p, "/auth/") {
			t.Fatalf("AUTH_RATE_LIMIT_PATHS[%d] = %q, want %q", i, AuthRateLimitPaths[i], p)
		}
	}
}
