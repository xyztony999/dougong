package k8smgmt

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/api"
	authapi "github.com/dougong/dougong/backend/internal/api/auth"
	auditsvc "github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	k8ssvc "github.com/dougong/dougong/backend/internal/service/k8smgmt"
	"github.com/dougong/dougong/backend/internal/store"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
	"github.com/gin-gonic/gin"
)

func TestK8sHTTPDoesNotEchoKubeconfig(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const token = "TOKEN-SENTINEL-http"
	cluster := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+token {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.URL.Path != "/api/v1/namespaces" {
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, `{"items":[{"metadata":{"name":"default"},"status":{"phase":"Active"}}]}`)
	}))
	t.Cleanup(cluster.Close)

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
	svc, err := k8ssvc.New(db, t.TempDir(), auditSvc)
	if err != nil {
		t.Fatal(err)
	}
	svc.SetFileCandidates(nil)
	server := api.NewServer()
	server.RegisterModules(authapi.NewModule(authSvc, auditSvc, false), NewModule(authSvc, svc))
	ts := httptest.NewServer(server.Handler())
	t.Cleanup(ts.Close)

	admin := login(t, ts.URL, "admin")
	status := httpDo(t, ts.URL, http.MethodGet, "/k8s/status", admin, nil)
	if !strings.Contains(status, `"configured":false`) {
		t.Fatalf("status = %s", status)
	}
	raw := "apiVersion: v1\nkind: Config\ncurrent-context: demo\nclusters:\n- name: demo\n  cluster:\n    server: " +
		cluster.URL + "\ncontexts:\n- name: demo\n  context:\n    cluster: demo\n    user: me\nusers:\n- name: me\n  user:\n    token: " +
		token + "\n"
	saved := httpDo(t, ts.URL, http.MethodPost, "/k8s/config/save", admin, map[string]any{"kubeconfig": raw})
	if strings.Contains(saved, token) || strings.Contains(saved, "client-key") {
		t.Fatalf("save echoed kubeconfig: %s", saved)
	}
	if !strings.Contains(saved, `"source":"stored"`) || !strings.Contains(saved, cluster.URL) {
		t.Fatalf("save = %s", saved)
	}
	listed := httpDo(t, ts.URL, http.MethodGet, "/k8s/namespace/list", admin, nil)
	if !strings.Contains(listed, `"default"`) {
		t.Fatalf("namespaces = %s", listed)
	}

	readonly := createReadonly(t, ts.URL, admin)
	n := 1
	denied := httpDo(t, ts.URL, http.MethodPost, "/k8s/deployment/scale", readonly, map[string]any{
		"namespace": "default", "name": "web", "replicas": n,
	})
	if !strings.Contains(denied, "AUTH_008") {
		t.Fatalf("readonly scale = %s", denied)
	}
	anonReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/k8s/status", nil)
	anonResp, err := http.DefaultClient.Do(anonReq)
	if err != nil {
		t.Fatal(err)
	}
	defer anonResp.Body.Close()
	anonBody, _ := io.ReadAll(anonResp.Body)
	if !strings.Contains(string(anonBody), "AUTH_001") {
		t.Fatalf("anon = %s", anonBody)
	}
}

type sess struct{ cookie, csrf string }

func login(t *testing.T, base, username string) sess {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"username": username, "password": "dougong-k8s-test-only"})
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
		"username": "watcher", "password": "dougong-k8s-test-only", "role": "readonly",
	})
	if !strings.Contains(out, `"code":0`) {
		t.Fatalf("create readonly: %s", out)
	}
	body, _ := json.Marshal(map[string]string{"username": "watcher", "password": "dougong-k8s-test-only"})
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
