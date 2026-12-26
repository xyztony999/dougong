// v07_test.go v0.7 增量回归（api-account-auth.md v2.4 §4.7 / D-11 / D-12）：
// B5① 用户名可用性只读探测（GET /auth/user/check——admin 专属、三态、不落审计）、
// B5② 会话清单下发 userAgent（旧会话 NULL → null）、B5③ 用户清单下发
// totpConfirmedAt（未启用或无行为 → null）、恢复码剩余数量查询路径
// GET /auth/recovery-codes/count（旧 GET /auth/recovery-codes 不留）。
package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/api"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	"github.com/dougong/dougong/backend/internal/store"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
)

// newV07Server 与 newTestServer 同构装配（真实 :memory: SQLite + 完整中间件链），
// 额外返回底层 DB：null 分支（userAgent/totpConfirmedAt 为 null）需要直接构造
// 库中 NULL 列值，接口契约的 string|null 两侧形态都要覆盖。
func newV07Server(t *testing.T) (*httptest.Server, *sql.DB) {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() {
		if cerr := db.Close(); cerr != nil {
			t.Errorf("close db: %v", cerr)
		}
	})
	ctx := context.Background()
	if err := store.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	repo := storeauth.New(db)
	if err := repo.Init().EnsureRow(ctx); err != nil {
		t.Fatalf("ensure init row: %v", err)
	}
	hasher, err := authsvc.NewBcryptHasher(10)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}
	svc := authsvc.New(repo, hasher, authsvc.NewTotpService(nil), authsvc.DefaultSessionPolicy())
	auditSvc := audit.New(repo.Audit(), time.Now)
	server := api.NewServer()
	server.RegisterModules(NewModule(svc, auditSvc, false))
	ts := httptest.NewServer(server.Handler())
	t.Cleanup(ts.Close)
	return ts, db
}

// v07AdminLogin 以向导完成初始化并登录 admin（ua 记入会话 user_agent），
// 返回会话 Cookie 与 CSRF token。
func v07AdminLogin(t *testing.T, ts *httptest.Server, ua string) (string, string) {
	t.Helper()
	env, resp := do(t, ts, "POST", "/auth/init/wizard", loginBody("admin"),
		map[string]string{"User-Agent": ua})
	wantCode(t, env, "0")
	var wiz struct {
		CsrfToken string `json:"csrfToken"`
	}
	if err := json.Unmarshal(env.Data, &wiz); err != nil || wiz.CsrfToken == "" {
		t.Fatalf("wizard data=%s", env.Data)
	}
	return extractCookie(t, resp, authsvc.SessionCookieName), wiz.CsrfToken
}

// v07ListItems 以 admin 会话拉取 *_/list 的 items 原始行。
func v07ListItems(t *testing.T, ts *httptest.Server, path, cookie string) []map[string]any {
	t.Helper()
	env, _ := do(t, ts, "GET", path, nil, cookieOnly(cookie))
	wantCode(t, env, "0")
	var page struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(env.Data, &page); err != nil {
		t.Fatalf("%s decode: %v (data=%s)", path, err, env.Data)
	}
	return page.Items
}

// TestUserCheckThreeStatesOverHTTP B5① 三态与角色边界（D-11）：
// 已占用（含大小写不同写法，I-06）/ 可用 / 格式不合法（AUTH_012 fields.username，
// 与 create 共用校验）；readonly → AUTH_008、未认证 → AUTH_001。
func TestUserCheckThreeStatesOverHTTP(t *testing.T) {
	ts, _ := newV07Server(t)
	cookie, csrf := v07AdminLogin(t, ts, "Go-http-client/1.1")

	// 建 readonly 并登录（对照角色）。
	env, _ := do(t, ts, "POST", "/auth/user/create",
		map[string]string{"username": "viewer", "password": testCred, "role": "readonly"},
		sessionHeaders(ts, cookie, csrf))
	wantCode(t, env, "0")
	env, vresp := do(t, ts, "POST", "/auth/session/login", loginBody("viewer"), nil)
	wantCode(t, env, "0")
	var vlogin struct {
		CsrfToken string `json:"csrfToken"`
	}
	if err := json.Unmarshal(env.Data, &vlogin); err != nil {
		t.Fatalf("viewer login data: %v", err)
	}
	viewerCookie := extractCookie(t, vresp, authsvc.SessionCookieName)

	// admin：已占用（原样与大小写不同写法同判，I-06 同通道）。
	env, _ = do(t, ts, "GET", "/auth/user/check?username=admin", nil, cookieOnly(cookie))
	wantCode(t, env, "0")
	var chk struct {
		Available bool `json:"available"`
	}
	if err := json.Unmarshal(env.Data, &chk); err != nil || chk.Available {
		t.Fatalf("occupied check data=%s (want available=false)", env.Data)
	}
	env, _ = do(t, ts, "GET", "/auth/user/check?username=ADMIN", nil, cookieOnly(cookie))
	wantCode(t, env, "0")
	if err := json.Unmarshal(env.Data, &chk); err != nil || chk.Available {
		t.Fatalf("case-insensitive check data=%s (want available=false)", env.Data)
	}

	// admin：可用（合法且未占用）。
	env, _ = do(t, ts, "GET", "/auth/user/check?username=fresh.name-1", nil, cookieOnly(cookie))
	wantCode(t, env, "0")
	if err := json.Unmarshal(env.Data, &chk); err != nil || !chk.Available {
		t.Fatalf("free check data=%s (want available=true)", env.Data)
	}

	// admin：格式不合法 → AUTH_012 且 fields 指向 username（R-14）。
	for _, bad := range []string{"bad%20name!", "a%2Fb", ""} {
		env, _ = do(t, ts, "GET", "/auth/user/check?username="+bad, nil, cookieOnly(cookie))
		wantCode(t, env, "AUTH_012")
		var fields struct {
			Fields []struct {
				Field string `json:"field"`
			} `json:"fields"`
		}
		if err := json.Unmarshal(env.Data, &fields); err != nil {
			t.Fatalf("AUTH_012 data=%s", env.Data)
		}
		hit := false
		for _, f := range fields.Fields {
			if f.Field == "username" {
				hit = true
			}
		}
		if !hit {
			t.Fatalf("AUTH_012 fields not pointing at username: %s", env.Data)
		}
	}

	// readonly → AUTH_008（admin 专属，负空间；未认证 → AUTH_001）。
	env, _ = do(t, ts, "GET", "/auth/user/check?username=x", nil, cookieOnly(viewerCookie))
	wantCode(t, env, "AUTH_008")
	env, _ = do(t, ts, "GET", "/auth/user/check?username=x", nil, nil)
	wantCode(t, env, "AUTH_001")
}

// TestUserCheckNoAudit 只读探测不落审计（D-11）：多次调用（含失败态）前后
// 审计清单 total 不变。
func TestUserCheckNoAuditOverHTTP(t *testing.T) {
	ts, _ := newV07Server(t)
	cookie, _ := v07AdminLogin(t, ts, "Go-http-client/1.1")

	auditTotal := func() int64 {
		t.Helper()
		env, _ := do(t, ts, "GET", "/auth/audit-log/list?page=1&pageSize=1", nil, cookieOnly(cookie))
		wantCode(t, env, "0")
		var page struct {
			Total int64 `json:"total"`
		}
		if err := json.Unmarshal(env.Data, &page); err != nil {
			t.Fatalf("audit total decode: %v (data=%s)", err, env.Data)
		}
		return page.Total
	}
	before := auditTotal()

	for _, q := range []string{
		"/auth/user/check?username=admin",       // 已占用
		"/auth/user/check?username=nobody-here", // 可用
		"/auth/user/check?username=%21bad",      // 格式不合法 → AUTH_012
	} {
		do(t, ts, "GET", q, nil, cookieOnly(cookie))
	}

	if after := auditTotal(); after != before {
		t.Fatalf("user/check 落了审计：total %d → %d（应为只读探测不落审计）", before, after)
	}
}

// TestSessionListUserAgentExposed B5②（D-12）：清单行下发 userAgent；
// 旧会话 NULL 列 → null（键存在、值 null）；新会话为登录请求头原值。
func TestSessionListUserAgentExposed(t *testing.T) {
	ts, db := newV07Server(t)
	cookie, _ := v07AdminLogin(t, ts, "Go-http-client/1.1")

	// 旧行为形态：库中 user_agent 置 NULL（旧版本会话无该记录）。
	if _, err := db.ExecContext(context.Background(),
		`UPDATE panel_session SET user_agent = NULL`); err != nil {
		t.Fatalf("null out user_agent: %v", err)
	}
	// 新登录（携带业务 UA）→ 第二个会话。
	const ua2 = "Mozilla/5.0 DougongV07SessionTest"
	env, resp := do(t, ts, "POST", "/auth/session/login", loginBody("admin"),
		map[string]string{"User-Agent": ua2})
	wantCode(t, env, "0")
	c2 := extractCookie(t, resp, authsvc.SessionCookieName)
	_ = c2

	items := v07ListItems(t, ts, "/auth/session/list", cookie)
	if len(items) != 2 {
		t.Fatalf("session items = %d, want 2", len(items))
	}
	seenUA, seenNull := false, false
	for _, it := range items {
		v, ok := it["userAgent"]
		if !ok {
			t.Fatalf("session item missing key userAgent: %v", it)
		}
		if s, isStr := v.(string); isStr && s == ua2 {
			seenUA = true
		} else if v == nil {
			seenNull = true
		} else {
			t.Fatalf("userAgent unexpected value: %v", v)
		}
	}
	if !seenUA || !seenNull {
		t.Fatalf("want one UA row and one null row (seenUA=%v seenNull=%v): %v", seenUA, seenNull, items)
	}
}

// TestUserListTotpConfirmedAtExposed B5③（D-12）：清单行下发 totpConfirmedAt；
// 未绑定 → null；绑定（首次验证通过）→ RFC3339 时间；解绑后回到 null。
func TestUserListTotpConfirmedAtExposed(t *testing.T) {
	ts, _ := newV07Server(t)
	cookie, csrf := v07AdminLogin(t, ts, "Go-http-client/1.1")
	h := sessionHeaders(ts, cookie, csrf)

	assertConfirmedAt := func(wantNull bool, stage string) {
		t.Helper()
		items := v07ListItems(t, ts, "/auth/user/list", cookie)
		if len(items) != 1 {
			t.Fatalf("user items = %d, want 1", len(items))
		}
		v, ok := items[0]["totpConfirmedAt"]
		if !ok {
			t.Fatalf("user item missing key totpConfirmedAt: %v", items[0])
		}
		if wantNull {
			if v != nil {
				t.Fatalf("%s: totpConfirmedAt = %v, want null", stage, v)
			}
			return
		}
		s, isStr := v.(string)
		if !isStr || s == "" {
			t.Fatalf("%s: totpConfirmedAt = %v, want RFC3339 string", stage, v)
		}
		if _, err := time.Parse(time.RFC3339, s); err != nil {
			t.Fatalf("%s: totpConfirmedAt %q not RFC3339: %v", stage, s, err)
		}
	}

	assertConfirmedAt(true, "未绑定")

	// 绑定：setup → 正码 enable。
	env, _ := do(t, ts, "POST", "/auth/user/totp-setup", nil, h)
	wantCode(t, env, "0")
	var setup struct {
		Secret string `json:"secret"`
	}
	if err := json.Unmarshal(env.Data, &setup); err != nil || setup.Secret == "" {
		t.Fatalf("totp setup data=%s", env.Data)
	}
	code, err := authsvc.GenerateCode(setup.Secret, time.Now())
	if err != nil {
		t.Fatalf("generate code: %v", err)
	}
	env, _ = do(t, ts, "POST", "/auth/user/totp-enable", map[string]string{"code": code}, h)
	wantCode(t, env, "0")
	assertConfirmedAt(false, "已绑定")

	// 解绑（删除行）→ 回到 null。
	env, _ = do(t, ts, "POST", "/auth/user/totp-disable",
		map[string]string{"password": testCred}, h)
	wantCode(t, env, "0")
	assertConfirmedAt(true, "解绑后")
}

// TestRecoveryCodesCountPath 恢复码剩余数量查询路径（api v2.2 订正）：
// GET /auth/recovery-codes/count 三段式；旧 GET /auth/recovery-codes 不保留
// （前后端同版本发布，404 属预期）。
func TestRecoveryCodesCountPath(t *testing.T) {
	ts, _ := newV07Server(t)
	cookie, csrf := v07AdminLogin(t, ts, "Go-http-client/1.1")

	remaining := func() int {
		t.Helper()
		env, _ := do(t, ts, "GET", "/auth/recovery-codes/count", nil, cookieOnly(cookie))
		wantCode(t, env, "0")
		var res struct {
			Remaining int `json:"remaining"`
		}
		if err := json.Unmarshal(env.Data, &res); err != nil {
			t.Fatalf("count decode: %v (data=%s)", err, env.Data)
		}
		return res.Remaining
	}
	if n := remaining(); n != 0 {
		t.Fatalf("initial remaining = %d, want 0", n)
	}
	env, _ := do(t, ts, "POST", "/auth/recovery-codes/generate", nil,
		sessionHeaders(ts, cookie, csrf))
	wantCode(t, env, "0")
	var gen struct {
		Codes []string `json:"codes"`
	}
	if err := json.Unmarshal(env.Data, &gen); err != nil || len(gen.Codes) != 10 {
		t.Fatalf("generate data=%s", env.Data)
	}
	if n := remaining(); n != 10 {
		t.Fatalf("remaining after generate = %d, want 10", n)
	}

	// 旧路径不留：NOT_FOUND 包络（API 前缀未命中走 404 包络契约，HTTP 一律 200）。
	env, _ = do(t, ts, "GET", "/auth/recovery-codes", nil, cookieOnly(cookie))
	if got := codeStr(env); got != "NOT_FOUND" {
		t.Fatalf("旧路径 /auth/recovery-codes 应已移除（want code=NOT_FOUND, got %s）", got)
	}
}
