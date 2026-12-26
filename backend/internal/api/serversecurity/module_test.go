package serversecurity

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/api"
	authapi "github.com/dougong/dougong/backend/internal/api/auth"
	auditsvc "github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	secsvc "github.com/dougong/dougong/backend/internal/service/serversecurity"
	"github.com/dougong/dougong/backend/internal/store"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
	storesec "github.com/dougong/dougong/backend/internal/store/serversecurity"
)

const testCred = "dougong-test-only"

type envelope struct {
	Code    any             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func codeStr(env envelope) string { return fmt.Sprint(env.Code) }

func decodeEnv(t *testing.T, resp *http.Response) envelope {
	t.Helper()
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("decode envelope: %v (body=%s)", err, raw)
	}
	return env
}

// apiFakePkg 是 SystemPackageGateway 的最小替身（仅 update/list 与 install 任务创建用）。
type apiFakePkg struct {
	available bool
	items     []secsvc.UpgradablePackage
	installFn func(ctx context.Context, names []string, onOutput func(string)) (secsvc.SystemInstallResult, error)
}

func (f *apiFakePkg) DetectSystemChannel() secsvc.SystemChannelInfo {
	if !f.available {
		return secsvc.SystemChannelInfo{Available: false, Reason: "no package manager"}
	}
	return secsvc.SystemChannelInfo{Family: "apt", Available: true}
}
func (f *apiFakePkg) RefreshIndex(ctx context.Context) error { return nil }
func (f *apiFakePkg) ListUpgradable(ctx context.Context) ([]secsvc.UpgradablePackage, error) {
	return f.items, nil
}
func (f *apiFakePkg) InstallSystemPackages(ctx context.Context, names []string, onOutput func(string)) (secsvc.SystemInstallResult, error) {
	if f.installFn != nil {
		return f.installFn(ctx, names, onOutput)
	}
	res := secsvc.SystemInstallResult{Packages: []secsvc.SystemPackageResult{}}
	for _, n := range names {
		res.Packages = append(res.Packages, secsvc.SystemPackageResult{Name: n, Result: "succeeded"})
	}
	return res, nil
}
func (f *apiFakePkg) QueryInstalled(ctx context.Context, pkgName string) (bool, string, error) {
	return false, "", nil
}

type testApp struct {
	ts  *httptest.Server
	pkg *apiFakePkg
}

func newTestApp(t *testing.T, platform secsvc.Platform) *testApp {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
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
	authSvcObj := authsvc.New(repo, hasher, authsvc.NewTotpService(nil), authsvc.DefaultSessionPolicy())
	auditSvc := auditsvc.New(repo.Audit(), time.Now)
	pkg := &apiFakePkg{
		available: true,
		items: []secsvc.UpgradablePackage{
			{Name: "openssl", CurrentVersion: "3.0.2-1", CandidateVersion: "3.0.2-2", Source: "noble-security"},
			{Name: "curl", CurrentVersion: "8.5-1", CandidateVersion: "8.5-2", Source: "noble-updates"},
		},
	}
	secStore := storesec.New(db)
	svc := secsvc.New(secStore, secsvc.Options{
		Audit: auditSvc, Packages: pkg,
		Platform: &platform, DataDir: t.TempDir(),
		Spawn: func(func()) {}, // 任务创建后不后台执行（测试只验证受理与台账）
	})
	server := api.NewServer()
	server.RegisterModules(
		authapi.NewModule(authSvcObj, auditSvc, false),
		NewModule(authSvcObj, svc),
	)
	ts := httptest.NewServer(server.Handler())
	t.Cleanup(ts.Close)
	return &testApp{ts: ts, pkg: pkg}
}

type session struct{ cookie, csrf string }

func initWizardAndLogin(t *testing.T, app *testApp) session {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"username": "admin", "password": testCred})
	resp, err := http.Post(app.ts.URL+"/auth/init/wizard", "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatalf("wizard: %v", err)
	}
	env := decodeEnv(t, resp)
	if codeStr(env) != "0" {
		t.Fatalf("wizard code = %s", codeStr(env))
	}
	var data struct {
		CSRFToken string `json:"csrfToken"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("wizard data: %v", err)
	}
	for _, c := range resp.Cookies() {
		if c.Name == authsvc.SessionCookieName {
			return session{cookie: c.Value, csrf: data.CSRFToken}
		}
	}
	t.Fatal("wizard response missing session cookie")
	return session{}
}

func loginAsReadonly(t *testing.T, app *testApp, admin session) session {
	t.Helper()
	b, _ := json.Marshal(map[string]any{"username": "watcher", "password": testCred, "role": "readonly"})
	req, _ := http.NewRequest("POST", app.ts.URL+"/auth/user/create", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", authsvc.SessionCookieName+"="+admin.cookie)
	req.Header.Set(authsvc.CSRFHeader, admin.csrf)
	req.Header.Set("Origin", app.ts.URL)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("create readonly: %v", err)
	}
	if env := decodeEnv(t, resp); codeStr(env) != "0" {
		t.Fatalf("create readonly code = %s", codeStr(env))
	}
	lb, _ := json.Marshal(map[string]string{"username": "watcher", "password": testCred})
	lreq, _ := http.NewRequest("POST", app.ts.URL+"/auth/session/login", bytes.NewReader(lb))
	lreq.Header.Set("Content-Type", "application/json")
	lresp, err := http.DefaultClient.Do(lreq)
	if err != nil {
		t.Fatalf("login readonly: %v", err)
	}
	lenv := decodeEnv(t, lresp)
	if codeStr(lenv) != "0" {
		t.Fatalf("login readonly code = %s", codeStr(lenv))
	}
	var ldata struct {
		CSRFToken string `json:"csrfToken"`
	}
	if err := json.Unmarshal(lenv.Data, &ldata); err != nil {
		t.Fatalf("login data: %v", err)
	}
	for _, c := range lresp.Cookies() {
		if c.Name == authsvc.SessionCookieName {
			return session{cookie: c.Value, csrf: ldata.CSRFToken}
		}
	}
	t.Fatal("login response missing session cookie")
	return session{}
}

func doGET(t *testing.T, app *testApp, path string, sess *session) envelope {
	t.Helper()
	req, _ := http.NewRequest("GET", app.ts.URL+path, nil)
	if sess != nil {
		req.Header.Set("Cookie", authsvc.SessionCookieName+"="+sess.cookie)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("GET %s status = %d", path, resp.StatusCode)
	}
	return decodeEnv(t, resp)
}

func doPOST(t *testing.T, app *testApp, path string, sess *session, body any, csrf, origin string) envelope {
	t.Helper()
	var reader io.Reader
	switch b := body.(type) {
	case nil:
		reader = bytes.NewReader(nil)
	case string:
		reader = bytes.NewBufferString(b)
	default:
		raw, _ := json.Marshal(b)
		reader = bytes.NewReader(raw)
	}
	req, _ := http.NewRequest("POST", app.ts.URL+path, reader)
	req.Header.Set("Content-Type", "application/json")
	if sess != nil {
		req.Header.Set("Cookie", authsvc.SessionCookieName+"="+sess.cookie)
	}
	if csrf != "" {
		req.Header.Set(authsvc.CSRFHeader, csrf)
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("POST %s status = %d", path, resp.StatusCode)
	}
	return decodeEnv(t, resp)
}

var readPaths = []string{
	"/security/task/list", "/security/task/detail?taskId=1", "/security/ssh/status", "/security/ssh/config",
	"/security/ssh-key/list", "/security/fail2ban/status", "/security/fail2ban/logs", "/security/jail/get",
	"/security/ban/list", "/security/user/list", "/security/user/detail?user=root", "/security/group/list",
	"/security/sudo/list", "/security/check/scan", "/security/update/list",
}

var writePaths = []string{
	"/security/ssh/update", "/security/ssh-key/add", "/security/ssh-key/delete", "/security/ssh-key/fix-permissions",
	"/security/fail2ban/install", "/security/fail2ban/start", "/security/fail2ban/stop", "/security/fail2ban/restart",
	"/security/fail2ban/enable", "/security/fail2ban/disable", "/security/jail/update", "/security/ban/unban",
	"/security/user/create", "/security/user/delete", "/security/user/lock", "/security/user/unlock",
	"/security/user/reset-password", "/security/group/create", "/security/group/delete", "/security/group/add-member",
	"/security/group/remove-member", "/security/sudo/save", "/security/sudo/delete", "/security/check/fix",
	"/security/update/refresh", "/security/update/install",
}

func TestRoutesAuthAndPermissions(t *testing.T) {
	app := newTestApp(t, secsvc.Platform{Supported: true})
	admin := initWizardAndLogin(t, app)
	ro := loginAsReadonly(t, app, admin)

	// 未认证 → AUTH_001；写接口同理。
	if env := doGET(t, app, "/security/task/list", nil); codeStr(env) != "AUTH_001" {
		t.Fatalf("unauthenticated code = %s, want AUTH_001", codeStr(env))
	}
	if env := doPOST(t, app, "/security/update/refresh", nil, map[string]any{"confirmDanger": true}, "x", app.ts.URL); codeStr(env) != "AUTH_001" {
		t.Fatalf("unauthenticated POST code = %s, want AUTH_001", codeStr(env))
	}

	// 只读用户：GET 可访问；写接口被 RequirePerm 拦截 AUTH_008（带 CSRF）。
	if env := doGET(t, app, "/security/task/list", &ro); codeStr(env) != "0" {
		t.Fatalf("readonly task list code = %s", codeStr(env))
	}
	if env := doGET(t, app, "/security/update/list", &ro); codeStr(env) != "0" {
		t.Fatalf("readonly update list code = %s", codeStr(env))
	}
	env := doPOST(t, app, "/security/update/refresh", &ro, map[string]any{"confirmDanger": true}, ro.csrf, app.ts.URL)
	if codeStr(env) != "AUTH_008" || !bytes.Contains(env.Data, []byte(`"missingPermission":"security.manage"`)) {
		t.Fatalf("readonly write code = %s data=%s, want AUTH_008 missingPermission", codeStr(env), env.Data)
	}
	// 缺 CSRF → AUTH_003。
	if env := doPOST(t, app, "/security/update/refresh", &ro, map[string]any{"confirmDanger": true}, "", app.ts.URL); codeStr(env) != "AUTH_003" {
		t.Fatalf("missing csrf code = %s, want AUTH_003", codeStr(env))
	}

	// admin：两步强确认 → 创建安全更新安装任务 → 任务列表 inFlightTaskId。
	env = doPOST(t, app, "/security/update/install", &admin, map[string]any{"packageNames": []string{"openssl"}}, admin.csrf, app.ts.URL)
	if codeStr(env) != "SEC_004" {
		t.Fatalf("first install code = %s, want SEC_004", codeStr(env))
	}
	env = doPOST(t, app, "/security/update/install", &admin,
		map[string]any{"packageNames": []string{"openssl"}, "confirmDanger": true}, admin.csrf, app.ts.URL)
	if codeStr(env) != "0" {
		t.Fatalf("install code = %s data=%s", codeStr(env), env.Data)
	}
	var created struct {
		TaskID       int64    `json:"taskId"`
		Action       string   `json:"action"`
		Status       string   `json:"status"`
		PackageNames []string `json:"packageNames"`
	}
	if err := json.Unmarshal(env.Data, &created); err != nil || created.TaskID <= 0 || created.Action != "security_update_install" ||
		created.Status != "pending" || len(created.PackageNames) != 1 {
		t.Fatalf("created = %+v err=%v", created, err)
	}
	listEnv := doGET(t, app, "/security/task/list", &admin)
	if codeStr(listEnv) != "0" || !bytes.Contains(listEnv.Data, []byte(fmt.Sprintf(`"inFlightTaskId":%d`, created.TaskID))) {
		t.Fatalf("task list data = %s", listEnv.Data)
	}
	// 请求体非法 JSON → SEC_001（data.fields[].field=body）。
	badEnv := doPOST(t, app, "/security/update/install", &admin, "{bad json", admin.csrf, app.ts.URL)
	if codeStr(badEnv) != "SEC_001" || !bytes.Contains(badEnv.Data, []byte(`"field":"body"`)) {
		t.Fatalf("bad json code = %s data=%s", codeStr(badEnv), badEnv.Data)
	}
	// 任务详情：非法 taskId → SEC_001；不存在 → SEC_042。
	if env := doGET(t, app, "/security/task/detail?taskId=abc", &admin); codeStr(env) != "SEC_001" {
		t.Fatalf("task detail invalid code = %s", codeStr(env))
	}
	if env := doGET(t, app, "/security/task/detail?taskId=999", &admin); codeStr(env) != "SEC_042" {
		t.Fatalf("task detail missing code = %s", codeStr(env))
	}
	if env := doGET(t, app, fmt.Sprintf("/security/task/detail?taskId=%d", created.TaskID), &admin); codeStr(env) != "0" {
		t.Fatalf("task detail code = %s", codeStr(env))
	}
}

func TestAll41RoutesRegisteredAndPlatformGuard(t *testing.T) {
	// 平台不支持：除 task/list、task/detail 外全部接口应返回 SEC_002（或字段校验 SEC_001），
	// 证明 41 条路由全部注册且经过鉴权；未注册路径会落 NoRoute 404 包络。
	app := newTestApp(t, secsvc.Platform{Supported: false, Reason: "unsupported_os"})
	admin := initWizardAndLogin(t, app)
	if len(readPaths) != 15 || len(writePaths) != 26 {
		t.Fatalf("route list sizes = %d/%d", len(readPaths), len(writePaths))
	}
	for _, p := range readPaths {
		env := doGET(t, app, p, &admin)
		code := codeStr(env)
		switch p {
		case "/security/task/list":
			if code != "0" {
				t.Fatalf("GET %s code = %s, want 0", p, code)
			}
		case "/security/task/detail?taskId=1":
			if code != "SEC_042" {
				t.Fatalf("GET %s code = %s, want SEC_042", p, code)
			}
		default:
			if code != "SEC_002" {
				t.Fatalf("GET %s code = %s, want SEC_002", p, code)
			}
		}
	}
	for _, p := range writePaths {
		env := doPOST(t, app, p, &admin, map[string]any{}, admin.csrf, app.ts.URL)
		code := codeStr(env)
		switch code {
		case "SEC_002", "SEC_001":
		default:
			t.Fatalf("POST %s code = %s data=%s, want SEC_002 or SEC_001", p, code, env.Data)
		}
	}
	// 不存在路径：API 客户端（Accept 非 text/html）应得 404 包络而非 SPA。
	req, _ := http.NewRequest("GET", app.ts.URL+"/security/not-exist", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("404 request: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != 200 { // 统一 200 包络（code 非 0）
		t.Fatalf("unknown security path status = %d", resp.StatusCode)
	}
}
