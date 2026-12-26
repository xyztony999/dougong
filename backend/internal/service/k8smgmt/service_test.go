package k8smgmt

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	"github.com/dougong/dougong/backend/internal/store"
)

type memAudit struct{ entries []audit.Entry }

func (m *memAudit) Record(_ context.Context, e audit.Entry) error {
	m.entries = append(m.entries, e)
	return nil
}

func testActor() *authsvc.Identity { return &authsvc.Identity{Username: "admin"} }

func newDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "k8s.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	return db
}

func newSvc(t *testing.T, aud ChangeAudit) *Service {
	t.Helper()
	svc, err := New(newDB(t), t.TempDir(), aud)
	if err != nil {
		t.Fatal(err)
	}
	svc.SetFileCandidates(nil)
	return svc
}

func kubeYAML(server, token, caB64, certB64, keyB64 string) string {
	var b strings.Builder
	b.WriteString("apiVersion: v1\nkind: Config\ncurrent-context: demo\nclusters:\n- name: demo\n  cluster:\n")
	b.WriteString("    server: " + server + "\n")
	if caB64 != "" {
		b.WriteString("    certificate-authority-data: " + caB64 + "\n")
	}
	b.WriteString("contexts:\n- name: demo\n  context:\n    cluster: demo\n    user: me\nusers:\n- name: me\n  user:\n")
	if token != "" {
		b.WriteString("    token: " + token + "\n")
	}
	if certB64 != "" {
		b.WriteString("    client-certificate-data: " + certB64 + "\n")
		b.WriteString("    client-key-data: " + keyB64 + "\n")
	}
	return b.String()
}

func TestParseKubeconfigTokenAndCert(t *testing.T) {
	certPEM, keyPEM := testPair(t)
	cfg, err := parseKubeconfig(kubeYAML("https://10.0.0.2:6443", "tok-1", "",
		base64.StdEncoding.EncodeToString(certPEM), base64.StdEncoding.EncodeToString(keyPEM)))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.server != "https://10.0.0.2:6443" || cfg.token != "tok-1" || !cfg.hasClient || cfg.contextName != "demo" {
		t.Fatalf("cfg server=%s token=%s cert=%v ctx=%s", cfg.server, cfg.token, cfg.hasClient, cfg.contextName)
	}

	onlyToken, err := parseKubeconfig(kubeYAML("http://127.0.0.1:1", "tok-2", "", "", ""))
	if err != nil || onlyToken.hasClient || onlyToken.token != "tok-2" {
		t.Fatalf("token only: %v %+v", err, onlyToken.token)
	}
}

func TestParseKubeconfigRejectsUnsupported(t *testing.T) {
	cases := []string{
		"current-context: c\n",
		kubeYAML("ftp://example.com", "t", "", "", ""),
		kubeYAML("https://user:pass@example.com", "t", "", "", ""),
		"current-context: c\nclusters:\n- name: c\n  cluster:\n    server: https://example.com\n    certificate-authority: /etc/kubernetes/pki/ca.crt\ncontexts:\n- name: c\n  context:\n    cluster: c\n    user: u\nusers:\n- name: u\n  user:\n    token: t\n",
		"current-context: c\nclusters:\n- name: c\n  cluster:\n    server: https://example.com\ncontexts:\n- name: c\n  context:\n    cluster: c\n    user: u\nusers:\n- name: u\n  user:\n    exec:\n      command: aws\n",
	}
	for _, raw := range cases {
		if _, err := parseKubeconfig(raw); err == nil {
			t.Fatalf("want error for %s", raw)
		}
	}
}

func TestKubeAPIAgainstFakeCluster(t *testing.T) {
	const token = "TOKEN-SENTINEL-9f3a"
	var got struct {
		auth    string
		scale   string
		restart string
		deleted string
		method  string
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/namespaces", func(w http.ResponseWriter, r *http.Request) {
		got.auth = r.Header.Get("Authorization")
		_, _ = io.WriteString(w, `{"items":[{"metadata":{"name":"prod"},"status":{"phase":"Active"}},{"metadata":{"name":"default"},"status":{"phase":"Active"}}]}`)
	})
	mux.HandleFunc("/apis/apps/v1/namespaces/default/deployments", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"items":[{"metadata":{"name":"web"},"spec":{"replicas":2,"template":{"spec":{"containers":[{"image":"nginx:1.27-alpine"}]}}},"status":{"readyReplicas":1}}]}`)
	})
	mux.HandleFunc("/apis/apps/v1/namespaces/default/deployments/web/scale", func(w http.ResponseWriter, r *http.Request) {
		got.method = r.Method
		body, _ := io.ReadAll(r.Body)
		got.scale = r.Header.Get("Content-Type") + " " + string(body)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	})
	mux.HandleFunc("/apis/apps/v1/namespaces/default/deployments/web", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got.restart = r.Header.Get("Content-Type") + " " + string(body)
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{}`)
	})
	mux.HandleFunc("/api/v1/namespaces/default/pods", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"items":[{"metadata":{"name":"web-abc"},"spec":{"nodeName":"node-a"},"status":{"phase":"Running","containerStatuses":[{"ready":true,"restartCount":3}]}}]}`)
	})
	mux.HandleFunc("/api/v1/namespaces/default/pods/web-abc/log", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("tailLines") != "5" {
			t.Errorf("tailLines = %s", r.URL.Query().Get("tailLines"))
		}
		_, _ = io.WriteString(w, "line-1\nline-2\n")
	})
	mux.HandleFunc("/api/v1/namespaces/default/pods/missing", func(w http.ResponseWriter, r *http.Request) {
		got.deleted = r.Method
		http.NotFound(w, r)
	})
	mux.HandleFunc("/api/v1/namespaces/default/pods/web-abc", func(w http.ResponseWriter, r *http.Request) {
		got.deleted = r.Method
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"kind":"Pod"}`)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	aud := &memAudit{}
	svc := newSvc(t, aud)
	raw := kubeYAML(srv.URL, token, "", "", "")
	st, err := svc.Save(context.Background(), testActor(), raw)
	if err != nil {
		t.Fatal(err)
	}
	blob, _ := json.Marshal(st)
	if strings.Contains(string(blob), token) || strings.Contains(string(blob), "kubeconfig") {
		t.Fatalf("status echoed secret: %s", blob)
	}
	if st.Source != "stored" || st.Server != srv.URL {
		t.Fatalf("status = %+v", st)
	}
	var cipher string
	if err := svc.db.QueryRow(`SELECT cipher FROM k8s_kubeconfig WHERE id=1`).Scan(&cipher); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(cipher, token) || cipher == raw {
		t.Fatal("cipher stored plaintext")
	}

	ns, err := svc.Namespaces(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.auth != "Bearer "+token {
		t.Fatalf("auth = %s", got.auth)
	}
	if len(ns.Items) != 2 || ns.Items[0].Name != "default" || ns.Items[1].Name != "prod" {
		t.Fatalf("namespaces = %+v", ns.Items)
	}
	deps, err := svc.Deployments(context.Background(), "default")
	if err != nil || len(deps.Items) != 1 || deps.Items[0].Replicas != 2 || deps.Items[0].Ready != 1 || deps.Items[0].Image != "nginx:1.27-alpine" {
		t.Fatalf("deps = %+v err=%v", deps, err)
	}
	pods, err := svc.Pods(context.Background(), "default")
	if err != nil || len(pods.Items) != 1 || pods.Items[0].Ready != "1/1" || pods.Items[0].Restarts != 3 || pods.Items[0].Node != "node-a" {
		t.Fatalf("pods = %+v err=%v", pods, err)
	}
	logs, err := svc.PodLogs(context.Background(), "default", "web-abc", 5)
	if err != nil || len(logs.Lines) != 2 || logs.Lines[0] != "line-1" {
		t.Fatalf("logs = %+v err=%v", logs, err)
	}
	n := 3
	scaled, err := svc.Scale(context.Background(), testActor(), ScaleRequest{Namespace: "default", Name: "web", Replicas: &n})
	if err != nil || scaled.Replicas != 3 {
		t.Fatalf("scale = %+v err=%v", scaled, err)
	}
	if got.method != http.MethodPatch || !strings.Contains(got.scale, "application/merge-patch+json") || !strings.Contains(got.scale, `"replicas":3`) {
		t.Fatalf("scale request = %s %s", got.method, got.scale)
	}
	restarted, err := svc.Restart(context.Background(), testActor(), RestartRequest{Namespace: "default", Name: "web"})
	if err != nil || restarted.RestartedAt == "" {
		t.Fatalf("restart = %+v err=%v", restarted, err)
	}
	if !strings.Contains(got.restart, "application/strategic-merge-patch+json") || !strings.Contains(got.restart, "kubectl.kubernetes.io/restartedAt") {
		t.Fatalf("restart body = %s", got.restart)
	}
	del, err := svc.DeletePod(context.Background(), testActor(), DeletePodRequest{Namespace: "default", Name: "web-abc"})
	if err != nil || !del.Deleted || got.deleted != http.MethodDelete {
		t.Fatalf("delete = %+v method=%s err=%v", del, got.deleted, err)
	}
	if _, err := svc.DeletePod(context.Background(), testActor(), DeletePodRequest{Namespace: "default", Name: "missing"}); err == nil || symbol(err) != "K8S_005" {
		t.Fatalf("missing pod err = %v", err)
	}
	if _, err := svc.Deployments(context.Background(), "../etc"); err == nil || symbol(err) != "K8S_004" {
		t.Fatalf("bad ns err = %v", err)
	}
	if _, err := svc.Save(context.Background(), testActor(), "not: ["); symbol(err) != "K8S_002" {
		t.Fatalf("bad save = %v", err)
	}
	var nRow int
	_ = svc.db.QueryRow(`SELECT COUNT(*) FROM k8s_kubeconfig`).Scan(&nRow)
	if nRow != 1 {
		t.Fatalf("bad save should not add a row, rows=%d", nRow)
	}
	if len(aud.entries) < 3 {
		t.Fatalf("audit entries = %d", len(aud.entries))
	}
}

func TestStoredKubeconfigBeatsFile(t *testing.T) {
	fileToken := "file-token-aaa"
	storedToken := "stored-token-bbb"
	var seen string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Header.Get("Authorization")
		_, _ = io.WriteString(w, `{"items":[]}`)
	}))
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	path := filepath.Join(dir, "config")
	if err := os.WriteFile(path, []byte(kubeYAML(srv.URL, fileToken, "", "", "")), 0o600); err != nil {
		t.Fatal(err)
	}
	svc := newSvc(t, nil)
	svc.SetFileCandidates([]string{path})
	st, err := svc.Status(context.Background())
	if err != nil || st.Source != "file" || st.Server != srv.URL {
		t.Fatalf("file status = %+v err=%v", st, err)
	}
	if _, err := svc.Namespaces(context.Background()); err != nil {
		t.Fatal(err)
	}
	if seen != "Bearer "+fileToken {
		t.Fatalf("file auth = %s", seen)
	}
	if _, err := svc.Save(context.Background(), testActor(), kubeYAML(srv.URL, storedToken, "", "", "")); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Namespaces(context.Background()); err != nil {
		t.Fatal(err)
	}
	if seen != "Bearer "+storedToken {
		t.Fatalf("stored should win, auth = %s", seen)
	}
	st, err = svc.Clear(context.Background(), testActor())
	if err != nil || st.Source != "file" {
		t.Fatalf("after clear = %+v err=%v", st, err)
	}
	empty := newSvc(t, nil)
	empty.SetFileCandidates(nil)
	st, err = empty.Status(context.Background())
	if err != nil || st.Configured || st.Source != "none" {
		t.Fatalf("none = %+v err=%v", st, err)
	}
}

func TestTLSUsesCertificateAuthorityData(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tls-token" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		_, _ = io.WriteString(w, `{"items":[{"metadata":{"name":"default"},"status":{"phase":"Active"}}]}`)
	}))
	t.Cleanup(srv.Close)
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw})
	svc := newSvc(t, nil)
	raw := kubeYAML(srv.URL, "tls-token", base64.StdEncoding.EncodeToString(caPEM), "", "")
	if _, err := svc.Save(context.Background(), testActor(), raw); err != nil {
		t.Fatal(err)
	}
	ns, err := svc.Namespaces(context.Background())
	if err != nil || len(ns.Items) != 1 {
		t.Fatalf("tls list = %+v err=%v", ns, err)
	}

	bad := newSvc(t, nil)
	if _, err := bad.Save(context.Background(), testActor(), kubeYAML(srv.URL, "tls-token", "", "", "")); err != nil {
		t.Fatal(err)
	}
	if _, err := bad.Namespaces(context.Background()); symbol(err) != "K8S_003" {
		t.Fatalf("missing CA should fail, err=%v", err)
	}
}

func symbol(err error) string {
	var ec *errcode.Error
	if errorsAs(err, &ec) {
		return ec.Symbol()
	}
	return ""
}

func errorsAs(err error, dest **errcode.Error) bool {
	e, ok := err.(*errcode.Error)
	if ok {
		*dest = e
	}
	return ok
}

func testPair(t *testing.T) (certPEM, keyPEM []byte) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "client"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	certPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	keyPEM = pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	if _, err := tls.X509KeyPair(certPEM, keyPEM); err != nil {
		t.Fatal(err)
	}
	return certPEM, keyPEM
}
