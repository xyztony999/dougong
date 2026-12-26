package monitoring

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	monsvc "github.com/dougong/dougong/backend/internal/service/monitoring"
)

// ---- 布局偏好 HTTP 层回归（api-monitoring v1.3）：鉴权/CSRF/用户隔离/校验 ----

const layoutAllJSON = `{"v":1,"cards":[` + allCards + `],"modules":[` + allModules + `]}`

const allCards = `{"id":"compute","hidden":false},{"id":"storage","hidden":false},` +
	`{"id":"system","hidden":false},{"id":"processes","hidden":false}`
const allModules = `{"id":"sites","hidden":false},{"id":"databases","hidden":false},` +
	`{"id":"containers","hidden":false},{"id":"apps","hidden":false},{"id":"envs","hidden":false}`

func layoutAllReordered() string {
	return `{"v":1,"cards":[{"id":"system","hidden":false},{"id":"compute","hidden":false},` +
		`{"id":"processes","hidden":false},{"id":"storage","hidden":false}],"modules":[` + allModules + `]}`
}

// put 执行带 CSRF 的 PUT 并解析包络。
func put(t *testing.T, app *testApp, path string, sess session, body string) envelope {
	t.Helper()
	req, err := http.NewRequest("POST", app.ts.URL+path, bytes.NewReader([]byte(body)))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", authsvc.SessionCookieName+"="+sess.cookie)
	req.Header.Set(authsvc.CSRFHeader, sess.csrf)
	req.Header.Set("Origin", app.ts.URL)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("put %s: %v", path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("put decode %s: %v (body=%s)", path, err, raw)
	}
	return env
}

// TestLayoutHTTP 流程：默认序 → admin 保存重排（CSRF）→ 读回一致 →
// readonly 各自读写互不覆盖 → 无 CSRF → 校验失败 → 未登录 401。
func TestLayoutHTTP(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)
	createReadonly(t, app, admin)
	watcher := login(t, app, "watcher")

	// 默认序（无偏好）
	env := get(t, app, "/monitoring/layout", &admin)
	wantCode(t, env, "0")
	var data monsvc.LayoutData
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(data.Cards) != 4 || data.Cards[0].ID != "compute" {
		t.Fatalf("默认布局: %+v", data)
	}

	// admin 保存重排（PUT 带 CSRF）→ 读回一致
	wantCode(t, put(t, app, "/monitoring/layout", admin, layoutAllReordered()), "0")
	env = get(t, app, "/monitoring/layout", &admin)
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if data.Cards[0].ID != "system" {
		t.Fatalf("保存后应读到重排布局: %+v", data)
	}

	// readonly 读写自己的偏好；与 admin 互不影响
	wantCode(t, put(t, app, "/monitoring/layout", watcher, layoutAllJSON), "0")
	env = get(t, app, "/monitoring/layout", &watcher)
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if data.Cards[0].ID != "compute" {
		t.Fatalf("watcher 应拿自己保存的布局: %+v", data)
	}
	env = get(t, app, "/monitoring/layout", &admin)
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if data.Cards[0].ID != "system" {
		t.Fatalf("watcher 保存不应覆盖 admin: %+v", data)
	}

	// 无 CSRF → AUTH_003（CsrfGuard）
	req, err := http.NewRequest("POST", app.ts.URL+"/monitoring/layout", strings.NewReader(layoutAllJSON))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", authsvc.SessionCookieName+"="+admin.cookie)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("put no-csrf: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var envNoCsrf envelope
	if err := json.Unmarshal(raw, &envNoCsrf); err != nil {
		t.Fatalf("decode: %v", err)
	}
	wantCode(t, envNoCsrf, "AUTH_003")

	// 校验失败（未知 id）→ AUTH_012
	wantCode(t, put(t, app, "/monitoring/layout", admin,
		`{"v":1,"cards":[{"id":"nope","hidden":false}],"modules":[]}`), "AUTH_012")

	// 未登录 → AUTH_001
	anon := get(t, app, "/monitoring/layout", nil)
	wantCode(t, anon, "AUTH_001")
}
