package quickdeploy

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
	"testing"
	"time"

	"github.com/dougong/dougong/internal/adapter/dockerx"
	"github.com/dougong/dougong/internal/api"
	authapi "github.com/dougong/dougong/internal/api/auth"
	qsvc "github.com/dougong/dougong/internal/service/appmgmt/quickdeploy"
	auditsvc "github.com/dougong/dougong/internal/service/audit"
	authsvc "github.com/dougong/dougong/internal/service/auth"
	"github.com/dougong/dougong/internal/store"
	storeauth "github.com/dougong/dougong/internal/store/auth"
	"github.com/gin-gonic/gin"
)

const testPass = "dougong-quick-test-only"

type apiCompose struct{ calls int }

func (f *apiCompose) Run(context.Context, dockerx.ComposeProjectFact, string) error {
	f.calls++
	return nil
}

func TestQuickDeployHTTP(t *testing.T) {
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
	auditSvc := auditsvc.New(repo.Audit(), time.Now)
	runner := &apiCompose{}
	server := api.NewServer()
	server.RegisterModules(
		authapi.NewModule(authSvc, auditSvc, false),
		NewModule(authSvc, qsvc.NewQuickDeploy(runner, auditSvc)),
	)
	ts := httptest.NewServer(server.Handler())
	t.Cleanup(ts.Close)

	admin := login(t, ts.URL, "admin")
	readonly := createReadonly(t, ts.URL, admin)

	body := httpDo(t, ts.URL, http.MethodGet, "/deploy/templates", admin, nil)
	if !strings.Contains(body, `"whoami"`) || !strings.Contains(body, `"nginx"`) {
		t.Fatalf("templates = %s", body)
	}
	if !strings.Contains(httpDo(t, ts.URL, http.MethodGet, "/deploy/templates", readonly, nil), `"echo"`) {
		t.Fatal("readonly should see templates")
	}
	dir := filepath.Join(t.TempDir(), "whoami")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	payload := map[string]any{"templateId": "whoami", "directory": dir, "hostPort": 8088}
	denied := httpDo(t, ts.URL, http.MethodPost, "/deploy/up", readonly, payload)
	if !strings.Contains(denied, "AUTH_008") || runner.calls != 0 {
		t.Fatalf("readonly up = %s calls=%d", denied, runner.calls)
	}
	ok := httpDo(t, ts.URL, http.MethodPost, "/deploy/up", admin, payload)
	if !strings.Contains(ok, `"code":0`) || !strings.Contains(ok, `"started":true`) || runner.calls != 1 {
		t.Fatalf("admin up = %s calls=%d", ok, runner.calls)
	}
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/deploy/templates", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(raw), "AUTH_001") {
		t.Fatalf("anon = %s", raw)
	}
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
	req.Header.Set("X-CSRF-Token", s.csrf)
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
