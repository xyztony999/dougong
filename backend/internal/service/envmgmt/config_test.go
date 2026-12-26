package envmgmt

import (
	"context"
	"io/fs"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/envpack"
	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	"github.com/dougong/dougong/backend/internal/store"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
)

func TestCaptureValue(t *testing.T) {
	src := "user www-data;\nworker_processes auto;\nevents {\n    worker_connections 768;\n}\n"
	re := regexp.MustCompile(`(?m)^(\s*)worker_processes\s+\S+;`)
	if got := captureValue(re, src); got != "auto" {
		t.Fatalf("capture worker_processes = %q", got)
	}
	re2 := regexp.MustCompile(`(?m)^(\s*)worker_connections\s+\S+;`)
	if got := captureValue(re2, src); got != "768" {
		t.Fatalf("capture worker_connections = %q", got)
	}
}

func TestCaptureApacheKeepAlive(t *testing.T) {
	src := "Timeout 300\nKeepAlive On\nMaxKeepAliveRequests 100\nKeepAliveTimeout 5\n"
	re := regexp.MustCompile(`(?m)^(\s*)KeepAlive\s+\S+`)
	if got := captureValue(re, src); got != "On" {
		t.Fatalf("KeepAlive = %q", got)
	}
}

func TestSanitizeSettingValue(t *testing.T) {
	if _, err := sanitizeSettingValue("64m"); err != nil {
		t.Fatal(err)
	}
	if _, err := sanitizeSettingValue("0.0.0.0"); err != nil {
		t.Fatal(err)
	}
	if _, err := sanitizeSettingValue("auto"); err != nil {
		t.Fatal(err)
	}
	if _, err := sanitizeSettingValue("1; rm"); err == nil {
		t.Fatal("must reject")
	}
}

func TestSettingsSaveNginxRoundTrip(t *testing.T) {
	files := map[string]string{
		"/etc/nginx/nginx.conf": "user www-data;\nworker_processes auto;\nevents {\n    worker_connections 768;\n}\nhttp {\n    gzip off;\n}\n",
	}
	var mu sync.Mutex
	var ran []string
	cfs := &ConfigFS{
		Exists: func(p string) bool {
			mu.Lock()
			defer mu.Unlock()
			_, ok := files[p]
			return ok
		},
		ReadFile: func(p string) ([]byte, error) {
			mu.Lock()
			defer mu.Unlock()
			return []byte(files[p]), nil
		},
		WriteFile: func(p string, b []byte, _ fs.FileMode) error {
			mu.Lock()
			defer mu.Unlock()
			files[p] = string(b)
			return nil
		},
		LookPath: func(name string) (string, error) { return "/usr/sbin/" + name, nil },
		Run: func(_ context.Context, name string, args []string) (string, error) {
			mu.Lock()
			defer mu.Unlock()
			ran = append(ran, name+" "+strings.Join(args, " "))
			return "ok", nil
		},
	}
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	run := fakeDpkg(map[string]string{"nginx": "install ok installed 1.24.0-1"})
	svc := New(
		envpack.NewGatewayWithRunners(func(string) (string, error) { return "/usr/bin/apt", nil }, run),
		sysd.NewGateway(0), storeenv.New(db), Options{ConfigFS: cfs})
	actor := &authsvc.Identity{UserID: 1, Username: "admin", Role: storeauth.RoleAdmin}
	_, err = svc.SettingsSave(context.Background(), actor, storeenv.EnvNginx, map[string]string{
		"worker_processes": "4",
		"gzip":             "on",
	})
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	got := files["/etc/nginx/nginx.conf"]
	if !strings.Contains(got, "worker_processes 4;") {
		t.Fatalf("worker_processes not applied:\n%s", got)
	}
	if !strings.Contains(got, "gzip on;") {
		t.Fatalf("gzip not applied:\n%s", got)
	}
	joined := strings.Join(ran, ";")
	if !strings.Contains(joined, "nginx -t") {
		t.Fatalf("expected nginx -t, ran %v", ran)
	}
}

func TestConfigFileSaveRollsBackOnValidateFail(t *testing.T) {
	orig := "worker_processes auto;\n"
	files := map[string]string{"/etc/nginx/nginx.conf": orig}
	cfs := &ConfigFS{
		Exists:    func(p string) bool { return p == "/etc/nginx/nginx.conf" },
		ReadFile:  func(p string) ([]byte, error) { return []byte(files[p]), nil },
		WriteFile: func(p string, b []byte, _ fs.FileMode) error { files[p] = string(b); return nil },
		LookPath:  func(name string) (string, error) { return "/usr/sbin/" + name, nil },
		Run: func(_ context.Context, name string, args []string) (string, error) {
			if len(args) > 0 && args[0] == "-t" {
				return "nginx: [emerg] unexpected }", errValidate
			}
			return "", nil
		},
	}
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	run := fakeDpkg(map[string]string{"nginx": "install ok installed 1.24.0-1"})
	svc := New(
		envpack.NewGatewayWithRunners(func(string) (string, error) { return "/usr/bin/apt", nil }, run),
		sysd.NewGateway(0), storeenv.New(db), Options{ConfigFS: cfs})
	actor := &authsvc.Identity{UserID: 1, Username: "admin", Role: storeauth.RoleAdmin}
	_, err = svc.ConfigFileSave(context.Background(), actor, storeenv.EnvNginx, "main", "this is bad")
	if err == nil {
		t.Fatal("want validate fail")
	}
	if files["/etc/nginx/nginx.conf"] != orig {
		t.Fatalf("must roll back, got %q", files["/etc/nginx/nginx.conf"])
	}
}

var errValidate = errString("nginx -t failed")

type errString string

func (e errString) Error() string { return string(e) }

// v1.10：大小类字段的「数字 + 固定单位」往返——正整数读时剥单位、存时补单位；
// 0（=不限制）、-1、异单位（1G/512k）等特殊形态原样进出，由前端回退文本框。
func TestSettingUnitDisplayAndStore(t *testing.T) {
	cases := []struct {
		unit, read, wantDisplay, save, wantStore string
	}{
		{"M", "128M", "128", "256", "256M"},
		{"M", "128m", "128", "0", "0"},
		{"M", "1G", "1G", "-1", "-1"},
		{"m", "64m", "64", "64", "64m"},
		{"mb", "256mb", "256", "256", "256mb"},
		{"mb", "0", "0", "0", "0"},
		{"", "128M", "128M", "256", "256"},
		{"M", "512k", "512k", "512k", "512k"},
		{"M", "", "", "", ""},
	}
	for _, c := range cases {
		if got := displaySettingValue(c.unit, c.read); got != c.wantDisplay {
			t.Errorf("display(%q, %q) = %q, want %q", c.unit, c.read, got, c.wantDisplay)
		}
		if got := storeSettingValue(c.unit, c.save); got != c.wantStore {
			t.Errorf("store(%q, %q) = %q, want %q", c.unit, c.save, got, c.wantStore)
		}
	}
}

// v1.10：保存路径的接线——client_max_body_size 保存正整数落盘为 256m，0 保持裸值。
func TestSettingsSaveSizeUnitRoundTrip(t *testing.T) {
	files := map[string]string{
		"/etc/nginx/nginx.conf": "user www-data;\nhttp {\n    client_max_body_size 64m;\n}\n",
	}
	var mu sync.Mutex
	cfs := &ConfigFS{
		Exists: func(p string) bool {
			mu.Lock()
			defer mu.Unlock()
			_, ok := files[p]
			return ok
		},
		ReadFile: func(p string) ([]byte, error) {
			mu.Lock()
			defer mu.Unlock()
			return []byte(files[p]), nil
		},
		WriteFile: func(p string, b []byte, _ fs.FileMode) error {
			mu.Lock()
			defer mu.Unlock()
			files[p] = string(b)
			return nil
		},
		LookPath: func(name string) (string, error) { return "/usr/sbin/" + name, nil },
		Run:      func(context.Context, string, []string) (string, error) { return "ok", nil },
	}
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	run := fakeDpkg(map[string]string{"nginx": "install ok installed 1.24.0-1"})
	svc := New(
		envpack.NewGatewayWithRunners(func(string) (string, error) { return "/usr/bin/apt", nil }, run),
		sysd.NewGateway(0), storeenv.New(db), Options{ConfigFS: cfs})
	actor := &authsvc.Identity{UserID: 1, Username: "admin", Role: storeauth.RoleAdmin}

	if _, err = svc.SettingsSave(context.Background(), actor, storeenv.EnvNginx,
		map[string]string{"client_max_body_size": "256"}); err != nil {
		t.Fatalf("save 256: %v", err)
	}
	if !strings.Contains(files["/etc/nginx/nginx.conf"], "client_max_body_size 256m;") {
		t.Fatalf("单位没有自动补：\n%s", files["/etc/nginx/nginx.conf"])
	}
	if _, err = svc.SettingsSave(context.Background(), actor, storeenv.EnvNginx,
		map[string]string{"client_max_body_size": "0"}); err != nil {
		t.Fatalf("save 0: %v", err)
	}
	if !strings.Contains(files["/etc/nginx/nginx.conf"], "client_max_body_size 0;") {
		t.Fatalf("0 应保持裸值：\n%s", files["/etc/nginx/nginx.conf"])
	}
}
