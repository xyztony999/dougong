package quickdeploy

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/dockerx"
	"github.com/dougong/dougong/backend/internal/api"
	authapi "github.com/dougong/dougong/backend/internal/api/auth"
	"github.com/dougong/dougong/backend/internal/i18n"
	qsvc "github.com/dougong/dougong/backend/internal/service/appmgmt/quickdeploy"
	auditsvc "github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	"github.com/dougong/dougong/backend/internal/store"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
	storequick "github.com/dougong/dougong/backend/internal/store/quickdeploy"
	"github.com/gin-gonic/gin"
)

const testPass = "dougong-quick-test-only"

// ---- 替身 ----

type apiCompose struct {
	verbs     []string
	facts     []dockerx.ComposeProjectFact
	listErr   error
	logsLines []string
	logsErr   error
	logsTail  int
}

func (f *apiCompose) Run(_ context.Context, _ dockerx.ComposeProjectFact, verb string) error {
	f.verbs = append(f.verbs, verb)
	return nil
}

func (f *apiCompose) ListProjectFacts(context.Context) ([]dockerx.ComposeProjectFact, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.facts, nil
}

func (f *apiCompose) Logs(_ context.Context, _ dockerx.ComposeProjectFact, tail int) ([]string, error) {
	f.logsTail = tail
	if f.logsErr != nil {
		return nil, f.logsErr
	}
	return f.logsLines, nil
}

type apiDB struct {
	ops   []string
	port  int
	calls []string
}

func (f *apiDB) ValidateInstance(_ context.Context, id int64) (qsvc.DatabaseInstance, error) {
	f.ops = append(f.ops, "validate")
	port := f.port
	if port == 0 {
		port = 3306
	}
	return qsvc.DatabaseInstance{ID: id, Port: port, Engine: "mysql"}, nil
}

func (f *apiDB) CreateDatabase(_ context.Context, _ *authsvc.Identity, _ int64, name, charset string) error {
	f.ops = append(f.ops, "create_db")
	f.calls = append(f.calls, "db:"+name+":"+charset)
	return nil
}

func (f *apiDB) CreateDBUser(_ context.Context, _ *authsvc.Identity, _ int64, username, host, password string) error {
	f.ops = append(f.ops, "create_user")
	f.calls = append(f.calls, "user:"+username+":"+host+":"+password)
	return nil
}

func (f *apiDB) GrantDBUser(_ context.Context, _ *authsvc.Identity, _ int64, username, host, database, level string) error {
	f.ops = append(f.ops, "grant")
	f.calls = append(f.calls, "grant:"+username+":"+host+":"+database+":"+level)
	return nil
}

func (f *apiDB) DeleteDBUser(_ context.Context, _ *authsvc.Identity, _ int64, username, host string) error {
	f.ops = append(f.ops, "delete_user")
	return nil
}

func (f *apiDB) DeleteDatabase(_ context.Context, _ *authsvc.Identity, _ int64, name string) error {
	f.ops = append(f.ops, "delete_db")
	return nil
}

type apiSite struct {
	ops   []string
	certs []qsvc.CertInfo
}

func (f *apiSite) CreateReverseProxySite(_ context.Context, _ *authsvc.Identity, p qsvc.SiteCreateParams) (string, error) {
	f.ops = append(f.ops, "create_site:"+p.Domain)
	return "site-api-1", nil
}

func (f *apiSite) CertList(context.Context) ([]qsvc.CertInfo, error) {
	f.ops = append(f.ops, "cert_list")
	return f.certs, nil
}

func (f *apiSite) UpdateSite(_ context.Context, _ *authsvc.Identity, p qsvc.SiteUpdateParams) error {
	f.ops = append(f.ops, "update_site:"+strings.Join(p.Listen, ","))
	return nil
}

func (f *apiSite) CertDeploy(_ context.Context, _ *authsvc.Identity, _ int64, _ string) error {
	f.ops = append(f.ops, "cert_deploy")
	return nil
}

func (f *apiSite) DeleteSite(_ context.Context, _ *authsvc.Identity, siteID string) error {
	f.ops = append(f.ops, "delete_site:"+siteID)
	return nil
}

// appStubModule 与 quickdeploy 模块同用 Prefix "/app"（验证 gin 下两个同前缀
// 模块可共存且路由互不覆盖）。
type appStubModule struct{}

func (appStubModule) Prefix() string { return "/app" }
func (appStubModule) Register(rg *gin.RouterGroup) {
	rg.GET("/stub/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"pong": true})
	})
}

// langResolver 可切换面板默认语言（验证英文错误消息与警告文案）。
type langResolver struct{ panel string }

func (r *langResolver) PanelLanguage(context.Context) string { return r.panel }
func (r *langResolver) UserLanguage(context.Context, int64) string {
	if r.panel == "" {
		return i18n.LangZhCN
	}
	return r.panel
}

type testEnv struct {
	ts       *httptest.Server
	resolver *langResolver
	compose  *apiCompose
	db       *apiDB
	site     *apiSite
	store    *storequick.Store
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := store.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	repo := storeauth.New(db)
	if err := repo.Init().EnsureRow(ctx); err != nil {
		t.Fatal(err)
	}
	hasher, err := authsvc.NewBcryptHasher(10)
	if err != nil {
		t.Fatal(err)
	}
	authSvc := authsvc.New(repo, hasher, authsvc.NewTotpService(nil), authsvc.DefaultSessionPolicy())
	resolver := &langResolver{panel: i18n.LangZhCN}
	authSvc.SetLanguageResolver(resolver)
	auditSvc := auditsvc.New(repo.Audit(), time.Now)
	quickStore := storequick.New(db)
	compose := &apiCompose{}
	dbFake := &apiDB{port: 3306}
	siteFake := &apiSite{}
	panelDir := filepath.Join(t.TempDir(), "panel-data")
	quick := qsvc.NewQuickDeploy(compose, dbFake, siteFake, quickStore, auditSvc,
		qsvc.WithPanelDataDir(panelDir))
	server := api.NewServer()
	server.RegisterModules(
		authapi.NewModule(authSvc, auditSvc, false),
		appStubModule{},
		NewModule(authSvc, quick),
	)
	ts := httptest.NewServer(server.Handler())
	t.Cleanup(ts.Close)
	return &testEnv{ts: ts, resolver: resolver, compose: compose, db: dbFake, site: siteFake, store: quickStore}
}

type sess struct{ cookie, csrf string }

func login(t *testing.T, base, username string) sess {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"username": username, "password": testPass})
	resp, err := http.Post(base+"/auth/init/wizard", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var env struct {
		Code int `json:"code"`
		Data struct {
			CSRFToken string `json:"csrfToken"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil || env.Code != 0 {
		t.Fatalf("wizard: %s", raw)
	}
	for _, c := range resp.Cookies() {
		if c.Name == authsvc.SessionCookieName {
			return sess{cookie: c.Value, csrf: env.Data.CSRFToken}
		}
	}
	t.Fatal("missing cookie")
	return sess{}
}

func createReadonly(t *testing.T, base string, admin sess) sess {
	t.Helper()
	out := httpDo(t, base, http.MethodPost, "/auth/user/create", admin, map[string]any{
		"username": "watcher", "password": testPass, "role": "readonly",
	})
	if !strings.Contains(out, `"code":0`) {
		t.Fatalf("create readonly: %s", out)
	}
	body, _ := json.Marshal(map[string]string{"username": "watcher", "password": testPass})
	resp, err := http.Post(base+"/auth/session/login", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var env struct {
		Data struct {
			CSRFToken string `json:"csrfToken"`
		} `json:"data"`
	}
	_ = json.Unmarshal(raw, &env)
	for _, c := range resp.Cookies() {
		if c.Name == authsvc.SessionCookieName {
			return sess{cookie: c.Value, csrf: env.Data.CSRFToken}
		}
	}
	t.Fatal("readonly cookie")
	return sess{}
}

func httpDo(t *testing.T, base, method, path string, s sess, payload any) string {
	t.Helper()
	return httpDoOpts(t, base, method, path, s, payload, true)
}

func httpDoNoCSRF(t *testing.T, base, method, path string, s sess, payload any) string {
	t.Helper()
	return httpDoOpts(t, base, method, path, s, payload, false)
}

func httpDoOpts(t *testing.T, base, method, path string, s sess, payload any, withCSRF bool) string {
	t.Helper()
	var body io.Reader
	if payload != nil {
		b, _ := json.Marshal(payload)
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, base+path, body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Cookie", authsvc.SessionCookieName+"="+s.cookie)
	if withCSRF {
		req.Header.Set("X-CSRF-Token", s.csrf)
	}
	req.Header.Set("Origin", base)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return string(raw)
}

func decodeData(t *testing.T, body string, dest any) {
	t.Helper()
	var env struct {
		Code any             `json:"code"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &env); err != nil {
		t.Fatalf("decode envelope: %v (%s)", err, body)
	}
	if err := json.Unmarshal(env.Data, dest); err != nil {
		t.Fatalf("decode data: %v (%s)", err, env.Data)
	}
}

func TestQuickDeployHTTPFlow(t *testing.T) {
	env := newTestEnv(t)
	base := env.ts.URL
	admin := login(t, base, "admin")
	readonly := createReadonly(t, base, admin)

	// 同前缀模块共存：/app/stub/ping（appStubModule）与 /app/deploy/* 均可达。
	resp, err := http.Get(base + "/app/stub/ping")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(raw), `"pong":true`) {
		t.Fatalf("stub module route = %s", raw)
	}

	// GET /app/deploy/templates 两角色可见，8 模板固定顺序与字段。
	for _, s := range []sess{admin, readonly} {
		out := httpDo(t, base, http.MethodGet, "/app/deploy/templates", s, nil)
		if !strings.Contains(out, `"code":0`) {
			t.Fatalf("templates: %s", out)
		}
		var data struct {
			Items []qsvc.DeployTemplateItem `json:"items"`
		}
		decodeData(t, out, &data)
		if len(data.Items) != 16 {
			t.Fatalf("templates = %d", len(data.Items))
		}
		ids := make([]string, 0, 16)
		for _, it := range data.Items {
			ids = append(ids, it.ID)
		}
		if got := strings.Join(ids, ","); got != "wordpress,cloudreve,halo,typecho,alist,gitea,wikijs,nextcloud,uptime-kuma,vaultwarden,n8n,ghost,memos,syncthing,nocodb,freshrss" {
			t.Fatalf("template order = %s", got)
		}
		wp := data.Items[0]
		if wp.Name != "WordPress" || wp.Summary != "WordPress 博客与内容站点" ||
			!strings.HasPrefix(wp.Description, "开源博客与内容管理系统") ||
			wp.Category != "blog" || wp.Image != "wordpress:6-apache" ||
			wp.ContainerPort != 80 || wp.DefaultHostPort != 8080 ||
			!wp.RequiresDatabase || wp.DatabaseEngine != "mysql" {
			t.Fatalf("wordpress template = %+v", wp)
		}
	}

	// 旧 v0.8 /deploy 路径删除不留。
	oldTemplates := httpDo(t, base, http.MethodGet, "/deploy/templates", admin, nil)
	if strings.Contains(oldTemplates, `"defaultHostPort"`) || strings.Contains(oldTemplates, `"whoami"`) {
		t.Fatalf("old /deploy/templates should be gone: %.200s", oldTemplates)
	}
	oldUp := httpDo(t, base, http.MethodPost, "/deploy/up", admin, map[string]any{
		"templateId": "whoami", "directory": "/tmp/whoami", "hostPort": 8088,
	})
	if strings.Contains(oldUp, `"code":0`) || len(env.compose.verbs) != 0 {
		t.Fatalf("old /deploy/up should be gone: %.200s verbs=%v", oldUp, env.compose.verbs)
	}

	// GET /app/deploy/apps 两角色可看，空清单。
	for _, s := range []sess{admin, readonly} {
		out := httpDo(t, base, http.MethodGet, "/app/deploy/apps", s, nil)
		if !strings.Contains(out, `"code":0`) || !strings.Contains(out, `"items":[]`) ||
			!strings.Contains(out, `"generatedAt"`) {
			t.Fatalf("apps empty: %s", out)
		}
	}

	// logs 参数校验（AUTH_012 fields）与未找到（QD_007，只读也可调用）。
	if out := httpDo(t, base, http.MethodGet, "/app/deploy/logs", readonly, nil); !strings.Contains(out, `"AUTH_012"`) ||
		!strings.Contains(out, `"field":"project"`) {
		t.Fatalf("logs missing project: %s", out)
	}
	for _, tail := range []string{"0", "2001", "abc"} {
		out := httpDo(t, base, http.MethodGet, "/app/deploy/logs?project=x&tail="+tail, readonly, nil)
		if !strings.Contains(out, `"AUTH_012"`) || !strings.Contains(out, `"field":"tail"`) {
			t.Fatalf("logs tail=%s: %s", tail, out)
		}
	}
	if out := httpDo(t, base, http.MethodGet, "/app/deploy/logs?project=ghost", readonly, nil); !strings.Contains(out, `"QD_007"`) {
		t.Fatalf("logs unknown project: %s", out)
	}

	// 权限矩阵：readonly 对 5 个 POST 全部 AUTH_008；CSRF 缺失 AUTH_003。
	dir := filepath.Join(t.TempDir(), "wp-demo")
	createPayload := map[string]any{
		"templateId": "wordpress", "directory": dir, "hostPort": 8089, "dbInstanceId": 3,
	}
	if out := httpDo(t, base, http.MethodPost, "/app/deploy/create", readonly, createPayload); !strings.Contains(out, `"AUTH_008"`) {
		t.Fatalf("readonly create: %s", out)
	}
	if len(env.compose.verbs) != 0 || len(env.db.ops) != 0 {
		t.Fatalf("side effects after readonly create: %v %v", env.compose.verbs, env.db.ops)
	}
	if out := httpDoNoCSRF(t, base, http.MethodPost, "/app/deploy/create", admin, createPayload); !strings.Contains(out, `"AUTH_003"`) {
		t.Fatalf("missing csrf: %s", out)
	}
	if out := httpDo(t, base, http.MethodPost, "/app/deploy/create", admin, "{bad"); !strings.Contains(out, `"AUTH_012"`) ||
		!strings.Contains(out, `"field":"body"`) {
		t.Fatalf("invalid body: %s", out)
	}

	// admin 创建 wordpress（DB 配套 + compose up + 记录 + 审计）。
	env.compose.facts = []dockerx.ComposeProjectFact{{
		Project: "wp-demo", WorkingDir: dir, ConfigFile: filepath.Join(dir, "docker-compose.yml"),
		Locatable: true,
		Containers: []dockerx.ComposeContainerRef{
			{ContainerID: "c1", Name: "wp-demo-app-1", State: dockerx.StatusRunning},
		},
	}}
	createdRaw := httpDo(t, base, http.MethodPost, "/app/deploy/create", admin, createPayload)
	if !strings.Contains(createdRaw, `"code":0`) {
		t.Fatalf("admin create: %s", createdRaw)
	}
	var created struct {
		App         qsvc.DeployedAppItem `json:"app"`
		Credentials struct {
			Database *qsvc.DatabaseCredentials `json:"database"`
			Admin    *qsvc.AdminCredentials    `json:"admin"`
		} `json:"credentials"`
		Warnings []qsvc.WarningItem `json:"warnings"`
	}
	decodeData(t, createdRaw, &created)
	if created.App.Project != "wp-demo" || created.App.TemplateName != "WordPress" ||
		created.App.Status != qsvc.StatusRunning || created.App.AccessURL != "" ||
		created.App.DBInstanceID == nil || *created.App.DBInstanceID != 3 ||
		created.App.DBName != "qd_wp_demo" || created.App.CreatedBy != "admin" {
		t.Fatalf("created app = %+v", created.App)
	}
	if created.Credentials.Database == nil || created.Credentials.Database.Host != "host.docker.internal" ||
		created.Credentials.Database.Port != 3306 || created.Credentials.Database.Name != "qd_wp_demo" ||
		created.Credentials.Database.User != "qd_wp_demo" || len(created.Credentials.Database.Password) != 24 {
		t.Fatalf("credentials = %+v", created.Credentials.Database)
	}
	if created.Credentials.Admin != nil || created.Warnings == nil || len(created.Warnings) != 0 {
		t.Fatalf("admin/warnings = %+v %+v", created.Credentials.Admin, created.Warnings)
	}
	dbPassword := created.Credentials.Database.Password
	for _, op := range []string{"validate", "create_db", "create_user", "grant"} {
		found := false
		for _, got := range env.db.ops {
			if got == op {
				found = true
			}
		}
		if !found {
			t.Fatalf("db ops missing %s: %v", op, env.db.ops)
		}
	}
	if len(env.compose.verbs) != 1 || env.compose.verbs[0] != dockerx.VerbUp {
		t.Fatalf("compose verbs = %v", env.compose.verbs)
	}

	// apps 两角色可看，不泄漏密码。
	for _, s := range []sess{admin, readonly} {
		out := httpDo(t, base, http.MethodGet, "/app/deploy/apps", s, nil)
		if !strings.Contains(out, `"code":0`) || !strings.Contains(out, `"project":"wp-demo"`) ||
			!strings.Contains(out, `"templateName":"WordPress"`) || !strings.Contains(out, `"status":"running"`) {
			t.Fatalf("apps after create: %s", out)
		}
		if strings.Contains(out, dbPassword) || strings.Contains(strings.ToLower(out), "password") {
			t.Fatalf("apps leaked password: %s", out)
		}
	}

	// logs 两角色可看（running 项目返回聚合日志；tail 生效）。
	env.compose.logsLines = []string{"hello", "world"}
	logsOut := httpDo(t, base, http.MethodGet, "/app/deploy/logs?project=wp-demo", readonly, nil)
	if !strings.Contains(logsOut, `"code":0`) || !strings.Contains(logsOut, `"hello"`) ||
		!strings.Contains(logsOut, `"world"`) {
		t.Fatalf("logs readonly: %s", logsOut)
	}
	httpDo(t, base, http.MethodGet, "/app/deploy/logs?project=wp-demo&tail=200", admin, nil)
	if env.compose.logsTail != 200 {
		t.Fatalf("logs tail = %d, want 200", env.compose.logsTail)
	}

	// 创建审计存在且 detail 不含密码。
	audCreate := httpDo(t, base, http.MethodGet,
		"/auth/audit-log/list?action=quick_deploy_app_created&page=1&pageSize=10", admin, nil)
	if !strings.Contains(audCreate, "quick_deploy_app_created") {
		t.Fatalf("create audit missing: %.400s", audCreate)
	}
	if strings.Contains(audCreate, dbPassword) || strings.Contains(strings.ToLower(audCreate), "password") {
		t.Fatalf("audit leaked password: %s", audCreate)
	}

	// start/stop/restart：readonly AUTH_008；admin 成功并审计 operated。
	for _, act := range []struct {
		path string
		verb string
	}{{"start", dockerx.VerbUp}, {"stop", dockerx.VerbStop}, {"restart", dockerx.VerbRestart}} {
		if out := httpDo(t, base, http.MethodPost, "/app/deploy/"+act.path, readonly,
			map[string]any{"project": "wp-demo"}); !strings.Contains(out, `"AUTH_008"`) {
			t.Fatalf("readonly %s: %s", act.path, out)
		}
		out := httpDo(t, base, http.MethodPost, "/app/deploy/"+act.path, admin,
			map[string]any{"project": "wp-demo"})
		if !strings.Contains(out, `"code":0`) || !strings.Contains(out, `"done":true`) ||
			!strings.Contains(out, `"action":"`+act.path+`"`) {
			t.Fatalf("admin %s: %s", act.path, out)
		}
		if len(env.compose.verbs) == 0 || env.compose.verbs[len(env.compose.verbs)-1] != act.verb {
			t.Fatalf("%s compose verbs = %v", act.path, env.compose.verbs)
		}
	}
	audOperated := httpDo(t, base, http.MethodGet,
		"/auth/audit-log/list?action=quick_deploy_app_operated&page=1&pageSize=10", admin, nil)
	if !strings.Contains(audOperated, "quick_deploy_app_operated") {
		t.Fatalf("operated audit missing: %.400s", audOperated)
	}

	// remove：readonly AUTH_008；admin deleteData=false 保留目录/数据库，删站点（无）与记录。
	if out := httpDo(t, base, http.MethodPost, "/app/deploy/remove", readonly,
		map[string]any{"project": "wp-demo"}); !strings.Contains(out, `"AUTH_008"`) {
		t.Fatalf("readonly remove: %s", out)
	}
	removeOut := httpDo(t, base, http.MethodPost, "/app/deploy/remove", admin,
		map[string]any{"project": "wp-demo"})
	if !strings.Contains(removeOut, `"code":0`) || !strings.Contains(removeOut, `"removed":true`) ||
		!strings.Contains(removeOut, `"dataDeleted":false`) || !strings.Contains(removeOut, `"siteRemoved":false`) ||
		!strings.Contains(removeOut, `"databaseRemoved":false`) {
		t.Fatalf("remove: %s", removeOut)
	}
	if len(env.compose.verbs) == 0 || env.compose.verbs[len(env.compose.verbs)-1] != dockerx.VerbDown {
		t.Fatalf("remove compose verbs = %v", env.compose.verbs)
	}
	if _, err := env.store.GetByProject(context.Background(), "wp-demo"); err == nil {
		t.Fatal("record should be removed")
	}
	audRemoved := httpDo(t, base, http.MethodGet,
		"/auth/audit-log/list?action=quick_deploy_app_removed&page=1&pageSize=10", admin, nil)
	if !strings.Contains(audRemoved, "quick_deploy_app_removed") {
		t.Fatalf("removed audit missing: %.400s", audRemoved)
	}

	// 未认证访问 AUTH_001。
	req, _ := http.NewRequest(http.MethodGet, base+"/app/deploy/templates", nil)
	resp2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	anon, _ := io.ReadAll(resp2.Body)
	if !strings.Contains(string(anon), "AUTH_001") {
		t.Fatalf("anon = %s", anon)
	}
}

func TestQuickDeployEnglishAndWarnings(t *testing.T) {
	env := newTestEnv(t)
	base := env.ts.URL
	admin := login(t, base, "admin")
	env.resolver.panel = i18n.LangEnUS

	// 英文错误消息：QD_007。
	out := httpDo(t, base, http.MethodGet, "/app/deploy/logs?project=ghost", admin, nil)
	if !strings.Contains(out, `"QD_007"`) || !strings.Contains(out, `"Application not found"`) {
		t.Fatalf("english QD_007: %s", out)
	}
	// 英文错误消息：QD_011（https=true 但域名为空）。
	dirBad := filepath.Join(t.TempDir(), "cr-bad")
	out = httpDo(t, base, http.MethodPost, "/app/deploy/create", admin, map[string]any{
		"templateId": "cloudreve", "directory": dirBad, "hostPort": 5212, "https": true,
	})
	if !strings.Contains(out, `"QD_011"`) || !strings.Contains(out, `"Invalid domain"`) {
		t.Fatalf("english QD_011: %s", out)
	}

	// 英文警告：无可用证书保持 HTTP，并自动建站。
	dir := filepath.Join(t.TempDir(), "cr-api")
	env.compose.facts = []dockerx.ComposeProjectFact{{
		Project: "cr-api", WorkingDir: dir, ConfigFile: filepath.Join(dir, "docker-compose.yml"),
		Locatable: true,
		Containers: []dockerx.ComposeContainerRef{
			{ContainerID: "c1", Name: "cr-api-app-1", State: dockerx.StatusRunning},
		},
	}}
	created := httpDo(t, base, http.MethodPost, "/app/deploy/create", admin, map[string]any{
		"templateId": "cloudreve", "directory": dir, "hostPort": 5212,
		"domain": "app.example.com", "https": true,
	})
	if !strings.Contains(created, `"code":0`) {
		t.Fatalf("create with domain: %s", created)
	}
	var data struct {
		App      qsvc.DeployedAppItem `json:"app"`
		Warnings []qsvc.WarningItem   `json:"warnings"`
	}
	decodeData(t, created, &data)
	if len(data.Warnings) != 1 || data.Warnings[0].Kind != qsvc.WarnHTTPSNoCertificate ||
		!strings.Contains(data.Warnings[0].Message, "No usable certificate") {
		t.Fatalf("warnings = %+v", data.Warnings)
	}
	if data.App.SiteID != "site-api-1" || data.App.HTTPS || data.App.AccessURL != "http://app.example.com" {
		t.Fatalf("app = %+v", data.App)
	}
	if got := strings.Join(env.site.ops, ","); got != "create_site:app.example.com,cert_list" {
		t.Fatalf("site ops = %s", got)
	}
}
