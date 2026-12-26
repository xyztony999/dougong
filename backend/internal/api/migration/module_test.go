package migration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/api"
	authapi "github.com/dougong/dougong/backend/internal/api/auth"
	auditsvc "github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	migsvc "github.com/dougong/dougong/backend/internal/service/migration"
	"github.com/dougong/dougong/backend/internal/store"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
	storemig "github.com/dougong/dougong/backend/internal/store/migration"
	"github.com/gin-gonic/gin"
)

// module_test.go 是 migration 13 接口 HTTP 全栈测试：权限矩阵（7 GET 两角色
// migration.view；6 POST admin migration.manage + CSRF）、AUTH_008/AUTH_003/
// AUTH_001、请求体绑定 MIG_001（data.reason）与同步前置拒绝码。

const testCred = "dougong-migration-test-only"

type emptyEnvRegistry struct{}

func (emptyEnvRegistry) RegisterExternalEnv(ctx context.Context, env migsvc.ExternalEnv) error {
	_ = ctx
	_ = env
	return nil
}
func (emptyEnvRegistry) RemoveExternalEnvRegistration(ctx context.Context, envType, installRoot string) error {
	_ = ctx
	_ = envType
	_ = installRoot
	return nil
}
func (emptyEnvRegistry) ListExternalEnvs(ctx context.Context) ([]migsvc.ExternalEnv, error) {
	_ = ctx
	return []migsvc.ExternalEnv{}, nil
}

type testApp struct{ ts *httptest.Server }
type session struct{ cookie, csrf string }

func newTestApp(t *testing.T) *testApp {
	t.Helper()
	gin.SetMode(gin.TestMode)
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
		t.Fatalf("ensure init: %v", err)
	}
	hasher, err := authsvc.NewBcryptHasher(10)
	if err != nil {
		t.Fatal(err)
	}
	authSvcObj := authsvc.New(repo, hasher, authsvc.NewTotpService(nil), authsvc.DefaultSessionPolicy())
	auditSvc := auditsvc.New(repo.Audit(), time.Now)
	root := t.TempDir()
	p := migsvc.Platform{GOOS: "linux", Family: "apt", Systemd: true}
	migSvc := migsvc.New(storemig.New(db), migsvc.Options{
		DataDir:     filepath.Join(root, "data"),
		BTRoot:      filepath.Join(root, "absent-www"),
		Platform:    &p,
		EnvRegistry: emptyEnvRegistry{},
		Spawn:       func(f func()) { f() },
	})
	server := api.NewServer()
	server.RegisterModules(
		authapi.NewModule(authSvcObj, auditSvc, false),
		NewModule(authSvcObj, migSvc),
	)
	ts := httptest.NewServer(server.Handler())
	t.Cleanup(ts.Close)
	return &testApp{ts: ts}
}

type envelope struct {
	Code    any             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func decodeEnv(t *testing.T, raw string) envelope {
	t.Helper()
	var env envelope
	if err := json.Unmarshal([]byte(raw), &env); err != nil {
		t.Fatalf("decode envelope: %v (body=%s)", err, raw)
	}
	return env
}

func codeStr(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		return "0"
	case nil:
		return ""
	}
	return ""
}

func wantCode(t *testing.T, env envelope, want string) {
	t.Helper()
	if got := codeStr(env.Code); got != want {
		t.Fatalf("code = %v, want %s (body=%+v data=%s)", env.Code, want, env, env.Data)
	}
}

func initWizard(t *testing.T, app *testApp) session {
	t.Helper()
	body := `{"username":"admin","password":"` + testCred + `"}`
	resp, err := http.Post(app.ts.URL+"/auth/init/wizard", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	env := decodeEnv(t, string(raw))
	wantCode(t, env, "0")
	var data struct {
		CSRFToken string `json:"csrfToken"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatal(err)
	}
	for _, c := range resp.Cookies() {
		if c.Name == authsvc.SessionCookieName {
			return session{cookie: c.Value, csrf: data.CSRFToken}
		}
	}
	t.Fatal("missing session cookie")
	return session{}
}

func login(t *testing.T, app *testApp, username string) session {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"username": username, "password": testCred})
	resp, err := http.Post(app.ts.URL+"/auth/session/login", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	env := decodeEnv(t, string(raw))
	wantCode(t, env, "0")
	var data struct {
		CSRFToken string `json:"csrfToken"`
	}
	_ = json.Unmarshal(env.Data, &data)
	for _, c := range resp.Cookies() {
		if c.Name == authsvc.SessionCookieName {
			return session{cookie: c.Value, csrf: data.CSRFToken}
		}
	}
	t.Fatal("missing session cookie")
	return session{}
}

func doGet(t *testing.T, app *testApp, s *session, path string) string {
	t.Helper()
	req, _ := http.NewRequest("GET", app.ts.URL+path, nil)
	if s != nil {
		req.Header.Set("Cookie", authsvc.SessionCookieName+"="+s.cookie)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return string(raw)
}

func doPost(t *testing.T, app *testApp, s *session, path, body string, withCSRF bool) string {
	t.Helper()
	req, _ := http.NewRequest("POST", app.ts.URL+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if s != nil {
		req.Header.Set("Cookie", authsvc.SessionCookieName+"="+s.cookie)
		if withCSRF {
			req.Header.Set("X-CSRF-Token", s.csrf)
			req.Header.Set("Origin", app.ts.URL)
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return string(raw)
}

func TestMigrationPermissionsAndEnvelopes(t *testing.T) {
	app := newTestApp(t)
	admin := initWizard(t, app)
	// 创建 readonly 用户并登录（读接口两角色可看；写接口 AUTH_008）。
	out := doPost(t, app, &admin, "/auth/user/create",
		`{"username":"watcher","password":"`+testCred+`","role":"readonly"}`, true)
	wantCode(t, decodeEnv(t, out), "0")
	ro := login(t, app, "watcher")

	// 未登录 → AUTH_001。
	wantCode(t, decodeEnv(t, doGet(t, app, nil, "/migration/preview/list")), "AUTH_001")

	// 读 7 接口：admin 与 readonly 均 code=0。
	readPaths := []string{
		"/migration/preview/list",
		"/migration/preview/detail?itemId=site_cert:site:/x#0",
		"/migration/task/list",
		"/migration/task/detail?taskId=1",
		"/migration/switch/list",
		"/migration/switch/preview?service=nginx",
		"/migration/cleanup/preview",
	}
	for _, p := range readPaths {
		if p == "/migration/preview/detail?itemId=site_cert:site:/x#0" {
			// 空源下 item 不存在 → MIG_002（证明已通过权限守卫进入业务）。
			wantCode(t, decodeEnv(t, doGet(t, app, &ro, p)), "MIG_002")
			wantCode(t, decodeEnv(t, doGet(t, app, &admin, p)), "MIG_002")
			continue
		}
		if p == "/migration/task/detail?taskId=1" {
			wantCode(t, decodeEnv(t, doGet(t, app, &ro, p)), "MIG_005")
			wantCode(t, decodeEnv(t, doGet(t, app, &admin, p)), "MIG_005")
			continue
		}
		if p == "/migration/switch/preview?service=nginx" {
			wantCode(t, decodeEnv(t, doGet(t, app, &ro, p)), "MIG_010")
			wantCode(t, decodeEnv(t, doGet(t, app, &admin, p)), "MIG_010")
			continue
		}
		roEnv := decodeEnv(t, doGet(t, app, &ro, p))
		wantCode(t, roEnv, "0")
		if p == "/migration/preview/list" {
			var data migsvc.PreviewListData
			if err := json.Unmarshal(roEnv.Data, &data); err != nil || data.SourceState != migsvc.SourceStateAbsent || data.Items == nil {
				t.Fatalf("preview list ro data = %s err=%v", roEnv.Data, err)
			}
		}
		if p == "/migration/switch/list" {
			var data migsvc.SwitchListData
			if err := json.Unmarshal(roEnv.Data, &data); err != nil || data.Items == nil {
				t.Fatalf("switch list ro data = %s err=%v", roEnv.Data, err)
			}
		}
		if p == "/migration/cleanup/preview" {
			var data migsvc.CleanupPreviewData
			if err := json.Unmarshal(roEnv.Data, &data); err != nil || !data.DefaultKeep || data.ConfirmPhrase != migsvc.CleanupConfirmPhrase {
				t.Fatalf("cleanup preview ro data = %s err=%v", roEnv.Data, err)
			}
		}
		wantCode(t, decodeEnv(t, doGet(t, app, &admin, p)), "0")
	}

	// 写 6 接口：readonly → AUTH_008（missingPermission migration.manage）。
	writes := []struct{ path, body string }{
		{"/migration/task/apply", `{"items":["x"]}`},
		{"/migration/task/rollback", `{"taskId":1}`},
		{"/migration/switch/apply", `{"service":"nginx"}`},
		{"/migration/switch/rollback", `{"service":"nginx"}`},
		{"/migration/cleanup/apply", `{"itemIds":["x"],"confirmText":"清理宝塔残留"}`},
		{"/migration/cleanup/restore", `{"taskId":1}`},
	}
	for _, w := range writes {
		env := decodeEnv(t, doPost(t, app, &ro, w.path, w.body, true))
		wantCode(t, env, "AUTH_008")
		if !strings.Contains(string(env.Data), `"missingPermission":"migration.manage"`) {
			t.Fatalf("%s readonly data = %s", w.path, env.Data)
		}
	}

	// admin 缺 CSRF → AUTH_003；未登录 POST → AUTH_001。
	wantCode(t, decodeEnv(t, doPost(t, app, &admin, "/migration/task/apply", `{"items":["x"]}`, false)), "AUTH_003")
	wantCode(t, decodeEnv(t, doPost(t, app, nil, "/migration/task/apply", `{"items":["x"]}`, false)), "AUTH_001")

	// admin 请求体绑定失败 → MIG_001（data.reason）。
	for _, w := range []struct{ path, body string }{
		{"/migration/task/apply", `{bad json`},
		{"/migration/task/apply", `{}`},
		{"/migration/task/rollback", `{}`},
		{"/migration/switch/apply", `{}`},
		{"/migration/switch/rollback", `{}`},
		{"/migration/cleanup/apply", `{}`},
		{"/migration/cleanup/restore", `{}`},
	} {
		env := decodeEnv(t, doPost(t, app, &admin, w.path, w.body, true))
		wantCode(t, env, "MIG_001")
		if !strings.Contains(string(env.Data), `"reason"`) {
			t.Fatalf("%s bind error data missing reason: %s", w.path, env.Data)
		}
	}

	// 同步业务校验码（admin + CSRF）。
	// apply：空源下 item 不存在 → MIG_003（整体拒绝）。
	env := decodeEnv(t, doPost(t, app, &admin, "/migration/task/apply", `{"items":["site_cert:site:/nonexistent#0"]}`, true))
	wantCode(t, env, "MIG_003")
	if !strings.Contains(string(env.Data), `"reason":"not_found"`) {
		t.Fatalf("MIG_003 data = %s", env.Data)
	}
	// rollback：任务不存在 → MIG_005。
	wantCode(t, decodeEnv(t, doPost(t, app, &admin, "/migration/task/rollback", `{"taskId":123}`, true)), "MIG_005")
	// switch/apply：非法枚举 → MIG_001；未登记外部环境 → MIG_010。
	wantCode(t, decodeEnv(t, doPost(t, app, &admin, "/migration/switch/apply", `{"service":"bogus"}`, true)), "MIG_001")
	wantCode(t, decodeEnv(t, doPost(t, app, &admin, "/migration/switch/apply", `{"service":"nginx"}`, true)), "MIG_010")
	// switch/rollback：当前非标准版 → MIG_013（data.service）。
	env = decodeEnv(t, doPost(t, app, &admin, "/migration/switch/rollback", `{"service":"nginx"}`, true))
	wantCode(t, env, "MIG_013")
	if !strings.Contains(string(env.Data), `"service":"nginx"`) {
		t.Fatalf("MIG_013 data = %s", env.Data)
	}
	// cleanup/apply：确认短语不一致 → MIG_017（data.reason 不含正确短语）。
	env = decodeEnv(t, doPost(t, app, &admin, "/migration/cleanup/apply", `{"itemIds":["cleanup:service:bt"],"confirmText":"清理"}`, true))
	wantCode(t, env, "MIG_017")
	if strings.Contains(string(env.Data), migsvc.CleanupConfirmPhrase) {
		t.Fatalf("MIG_017 data leaked phrase: %s", env.Data)
	}
	// cleanup/restore：任务不存在 → MIG_005。
	wantCode(t, decodeEnv(t, doPost(t, app, &admin, "/migration/cleanup/restore", `{"taskId":123}`, true)), "MIG_005")

	// query 参数校验（MIG_001）与任务列表默认分页。
	env = decodeEnv(t, doGet(t, app, &admin, "/migration/preview/list?category=bogus"))
	wantCode(t, env, "MIG_001")
	env = decodeEnv(t, doGet(t, app, &admin, "/migration/preview/list?processed=maybe"))
	wantCode(t, env, "MIG_001")
	env = decodeEnv(t, doGet(t, app, &admin, "/migration/task/list?page=0"))
	wantCode(t, env, "MIG_001")
	env = decodeEnv(t, doGet(t, app, &admin, "/migration/task/detail?taskId=abc"))
	wantCode(t, env, "MIG_001")
	env = decodeEnv(t, doGet(t, app, &admin, "/migration/switch/preview"))
	wantCode(t, env, "MIG_001")
	env = decodeEnv(t, doGet(t, app, &admin, "/migration/task/list"))
	wantCode(t, env, "0")
	var list migsvc.TaskListData
	if err := json.Unmarshal(env.Data, &list); err != nil || list.Page != 1 || list.PageSize != 20 || list.Total != 0 || list.Items == nil {
		t.Fatalf("task list default = %s err=%v", env.Data, err)
	}
	// 成功响应的包络形状：code=0、message=ok、data 存在。
	if env.Message != "ok" {
		t.Fatalf("success message = %q", env.Message)
	}
}

// ---- W-07：HTTP 全链路用例（apply → list/detail → rollback）----

// recordingEnvRegistry 是记录型外部环境登记替身（验证 apply / rollback 真实
// 调用提供方 OHS 并回写登记状态）。
type recordingEnvRegistry struct {
	mu   sync.Mutex
	envs map[string]migsvc.ExternalEnv
}

func newRecordingEnvRegistry() *recordingEnvRegistry {
	return &recordingEnvRegistry{envs: map[string]migsvc.ExternalEnv{}}
}

func (r *recordingEnvRegistry) RegisterExternalEnv(_ context.Context, env migsvc.ExternalEnv) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.envs[env.EnvType+"\x00"+env.InstallRoot] = env
	return nil
}

func (r *recordingEnvRegistry) RemoveExternalEnvRegistration(_ context.Context, envType, installRoot string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.envs, envType+"\x00"+installRoot)
	return nil
}

func (r *recordingEnvRegistry) ListExternalEnvs(context.Context) ([]migsvc.ExternalEnv, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]migsvc.ExternalEnv, 0, len(r.envs))
	for _, e := range r.envs {
		out = append(out, e)
	}
	return out, nil
}

func (r *recordingEnvRegistry) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.envs)
}

func newChainTestApp(t *testing.T) (*testApp, *recordingEnvRegistry) {
	t.Helper()
	gin.SetMode(gin.TestMode)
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
		t.Fatalf("ensure init: %v", err)
	}
	hasher, err := authsvc.NewBcryptHasher(10)
	if err != nil {
		t.Fatal(err)
	}
	authSvcObj := authsvc.New(repo, hasher, authsvc.NewTotpService(nil), authsvc.DefaultSessionPolicy())
	auditSvc := auditsvc.New(repo.Audit(), time.Now)
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	btRoot := filepath.Join(root, "wwwserver")
	if err := os.MkdirAll(filepath.Join(btRoot, "nginx", "sbin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(btRoot, "nginx", "conf"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(btRoot, "nginx", "sbin", "nginx"), []byte("bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(btRoot, "nginx", "conf", "nginx.conf"), []byte("http {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	reg := newRecordingEnvRegistry()
	p := migsvc.Platform{GOOS: "linux", Family: "apt", Systemd: true}
	migSvc := migsvc.New(storemig.New(db), migsvc.Options{
		DataDir:     dataDir,
		BTRoot:      btRoot,
		Platform:    &p,
		FS:          migsvc.OSFileOps{},
		EnvRegistry: reg,
		Spawn:       func(f func()) { f() },
	})
	server := api.NewServer()
	server.RegisterModules(
		authapi.NewModule(authSvcObj, auditSvc, false),
		NewModule(authSvcObj, migSvc),
	)
	ts := httptest.NewServer(server.Handler())
	t.Cleanup(ts.Close)
	return &testApp{ts: ts}, reg
}

// TestMigrationHTTPApplyAndRollbackChain 覆盖 HTTP 全链路成功流：权限 + CSRF
// 通过后写请求创建 apply 任务（同步 worker 执行调用提供方 OHS）→ task/list 与
// task/detail 轮询态字段（status/finishedAt/itemResults/rollbackable）→
// task/rollback 创建回滚任务并撤销登记。
func TestMigrationHTTPApplyAndRollbackChain(t *testing.T) {
	app, reg := newChainTestApp(t)
	admin := initWizard(t, app)

	// 从预览取宝塔 nginx 环境服务项（可迁移）。
	pvOut := doGet(t, app, &admin, "/migration/preview/list")
	pvEnv := decodeEnv(t, pvOut)
	wantCode(t, pvEnv, "0")
	var pv migsvc.PreviewListData
	if err := json.Unmarshal(pvEnv.Data, &pv); err != nil {
		t.Fatalf("preview list = %s err=%v", pvEnv.Data, err)
	}
	targetID := ""
	for _, it := range pv.Items {
		if it.Kind == "env_service" && it.Name == "nginx" && it.Feasibility == migsvc.FeasibilityMigratable {
			targetID = it.ItemID
		}
	}
	if targetID == "" {
		t.Fatalf("preview missing migratable nginx env_service: %+v", pv.Items)
	}

	// apply（admin + CSRF）→ 同步执行至终态，登记写入提供方 OHS。
	applyBody, err := json.Marshal(map[string]any{"items": []string{targetID}})
	if err != nil {
		t.Fatal(err)
	}
	applyOut := doPost(t, app, &admin, "/migration/task/apply", string(applyBody), true)
	applyEnv := decodeEnv(t, applyOut)
	wantCode(t, applyEnv, "0")
	var applyCreated migsvc.TaskCreated
	if err := json.Unmarshal(applyEnv.Data, &applyCreated); err != nil || applyCreated.TaskID <= 0 {
		t.Fatalf("apply created = %s err=%v", applyEnv.Data, err)
	}
	if reg.count() != 1 {
		t.Fatalf("apply did not register external env via provider OHS: count=%d", reg.count())
	}

	// task/detail 轮询态字段：终态 succeeded + 逐项结果 + 可回滚。
	detailOut := doGet(t, app, &admin, "/migration/task/detail?taskId="+itoa10(applyCreated.TaskID))
	detailEnv := decodeEnv(t, detailOut)
	wantCode(t, detailEnv, "0")
	var detail migsvc.TaskDetail
	if err := json.Unmarshal(detailEnv.Data, &detail); err != nil {
		t.Fatalf("detail json: %v data=%s", err, detailEnv.Data)
	}
	if detail.Status != migsvc.StatusSucceeded || detail.FinishedAt == nil || len(detail.ItemResults) != 1 ||
		detail.ItemResults[0].Result != migsvc.ResultSucceeded || !detail.Rollbackable {
		t.Fatalf("apply detail = %+v", detail)
	}
	if detail.Snapshot == nil || detail.Snapshot.Dir == "" {
		t.Fatalf("apply detail snapshot missing: %+v", detail.Snapshot)
	}

	// task/list：台账可见、无在途任务、统计计数一致。
	listOut := doGet(t, app, &admin, "/migration/task/list")
	listEnv := decodeEnv(t, listOut)
	wantCode(t, listEnv, "0")
	var list migsvc.TaskListData
	if err := json.Unmarshal(listEnv.Data, &list); err != nil {
		t.Fatalf("list json: %v data=%s", err, listEnv.Data)
	}
	if list.Total != 1 || len(list.Items) != 1 || list.Items[0].Status != migsvc.StatusSucceeded ||
		list.InFlightTaskID != nil || list.Items[0].SucceededCount != 1 || list.Items[0].FollowUpTaskID != nil {
		t.Fatalf("task list = %+v", list)
	}

	// rollback（admin + CSRF）→ 新任务撤销 apply 登记；原任务 followUp 标量刷新。
	rbOut := doPost(t, app, &admin, "/migration/task/rollback", `{"taskId":`+itoa10(applyCreated.TaskID)+`}`, true)
	rbEnv := decodeEnv(t, rbOut)
	wantCode(t, rbEnv, "0")
	var rbCreated migsvc.FollowUpCreated
	if err := json.Unmarshal(rbEnv.Data, &rbCreated); err != nil || rbCreated.TaskID <= 0 || rbCreated.SourceTaskID != applyCreated.TaskID {
		t.Fatalf("rollback created = %s err=%v", rbEnv.Data, err)
	}
	if reg.count() != 0 {
		t.Fatalf("rollback did not remove external env registration: count=%d", reg.count())
	}
	rbDetailOut := doGet(t, app, &admin, "/migration/task/detail?taskId="+itoa10(rbCreated.TaskID))
	rbDetailEnv := decodeEnv(t, rbDetailOut)
	wantCode(t, rbDetailEnv, "0")
	var rbDetail migsvc.TaskDetail
	if err := json.Unmarshal(rbDetailEnv.Data, &rbDetail); err != nil {
		t.Fatalf("rollback detail json: %v", err)
	}
	if rbDetail.Status != migsvc.StatusSucceeded || rbDetail.Action != migsvc.ActionRollback || rbDetail.RelatedTaskID == nil ||
		*rbDetail.RelatedTaskID != applyCreated.TaskID || len(rbDetail.ItemResults) != 1 || rbDetail.ItemResults[0].RollbackResult == nil ||
		*rbDetail.ItemResults[0].RollbackResult != migsvc.ResultSucceeded {
		t.Fatalf("rollback detail = %+v", rbDetail)
	}
	// 回滚后再查原任务：followUpTaskId 指向回滚任务且 followUpDone=true。
	origOut := doGet(t, app, &admin, "/migration/task/detail?taskId="+itoa10(applyCreated.TaskID))
	origEnv := decodeEnv(t, origOut)
	wantCode(t, origEnv, "0")
	var orig migsvc.TaskDetail
	if err := json.Unmarshal(origEnv.Data, &orig); err != nil {
		t.Fatalf("orig detail: %v", err)
	}
	if orig.FollowUpTaskID == nil || *orig.FollowUpTaskID != rbCreated.TaskID || !orig.FollowUpDone {
		t.Fatalf("orig followUp = %+v", orig.TaskSummary)
	}
}

func itoa10(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
