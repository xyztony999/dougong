package phpfpm

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func exitError(t *testing.T) error {
	t.Helper()
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "exit 1")
	} else {
		cmd = exec.Command("sh", "-c", "exit 1")
	}
	err := cmd.Run()
	if err == nil {
		t.Fatal("expected non-zero exit")
	}
	return err
}

func TestListPoolsByVersionAndCRUD(t *testing.T) {
	root := t.TempDir()
	poolDir := filepath.Join(root, "8.2", "fpm", "pool.d")
	if err := os.MkdirAll(poolDir, 0o755); err != nil {
		t.Fatal(err)
	}
	appConf := `; dougong: pool php=8.2
[app]
user = www-data
group = www-data
listen = /run/php/php8.2-fpm-app.sock
listen.owner = www-data
listen.group = www-data
listen.mode = 0660
pm = dynamic
pm.max_children = 10
pm.start_servers = 2
pm.min_spare_servers = 1
pm.max_spare_servers = 4
pm.max_requests = 500
php_admin_value[memory_limit] = 256M
php_admin_value[upload_max_filesize] = 64M
php_admin_value[max_execution_time] = 30
`
	if err := os.WriteFile(filepath.Join(poolDir, "app.conf"), []byte(appConf), 0o644); err != nil {
		t.Fatal(err)
	}
	wwwConf := `[www]
user = www-data
listen = /run/php/php8.2-fpm.sock
pm = static
pm.max_children = 5
`
	if err := os.WriteFile(filepath.Join(poolDir, "www.conf"), []byte(wwwConf), 0o644); err != nil {
		t.Fatal(err)
	}
	legacyDir := filepath.Join(root, "legacy")
	if err := os.MkdirAll(legacyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyDir, "old.conf"),
		[]byte("[legacy]\nuser = apache\nlisten = /run/php-fpm/legacy.sock\npm = ondemand\npm.process_idle_timeout = 10s\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	g := NewGateway()
	g.SetPHPRoot(root)
	g.SetLegacyRoots([]string{legacyDir})
	ctx := context.Background()
	details, err := g.ListPoolsByVersion(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(details) != 3 {
		t.Fatalf("details = %+v", details)
	}
	byKey := map[string]PoolDetail{}
	for _, d := range details {
		byKey[d.PhpVersion+":"+d.Name] = d
	}
	app := byKey["8.2:app"]
	if !app.Managed || app.Reserved || app.User != "www-data" || app.Group != "www-data" ||
		app.PM != "dynamic" || app.Socket != "/run/php/php8.2-fpm-app.sock" ||
		app.PMValues["pm.max_children"] != "10" || app.PMValues["pm.start_servers"] != "2" ||
		app.PMValues["pm.min_spare_servers"] != "1" || app.PMValues["pm.max_spare_servers"] != "4" ||
		app.PMValues["pm.max_requests"] != "500" || app.Limits["memory_limit"] != "256M" ||
		app.Limits["upload_max_filesize"] != "64M" || app.Limits["max_execution_time"] != "30" ||
		filepath.Base(app.File) != "app.conf" {
		t.Fatalf("app detail = %+v", app)
	}
	www := byKey["8.2:www"]
	if www.Managed || !www.Reserved || www.PM != "static" || www.PMValues["pm.max_children"] != "5" {
		t.Fatalf("www detail = %+v", www)
	}
	legacy := byKey[":legacy"]
	if legacy.PhpVersion != "" || legacy.Managed || legacy.Reserved || legacy.User != "apache" ||
		legacy.PM != "ondemand" || legacy.PMValues["pm.process_idle_timeout"] != "10s" {
		t.Fatalf("legacy detail = %+v", legacy)
	}

	// PoolDir。
	if dir, ok := g.PoolDir("8.2"); !ok || dir != poolDir {
		t.Fatalf("PoolDir(8.2) = %q %v", dir, ok)
	}
	if _, ok := g.PoolDir("8.3"); ok {
		t.Fatal("8.3 pool dir should not exist")
	}

	// Read / Write / Remove pool file。
	content, size, err := g.ReadPoolFile(ctx, app.File)
	if err != nil || !strings.Contains(content, "[app]") || size != int64(len(appConf)) {
		t.Fatalf("read = %d err=%v", size, err)
	}
	newFile := filepath.Join(poolDir, "new.conf")
	if err := g.WritePoolFile(ctx, newFile, "; dougong: pool php=8.2\n[new]\n"); err != nil {
		t.Fatalf("write: %v", err)
	}
	st, err := os.Stat(newFile)
	if err != nil || (runtime.GOOS != "windows" && st.Mode().Perm() != 0o644) {
		t.Fatalf("written mode = %v err=%v", st.Mode().Perm(), err)
	}
	if err := g.RemovePoolFile(ctx, newFile); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if _, err := os.Stat(newFile); !os.IsNotExist(err) {
		t.Fatalf("file should be removed: %v", err)
	}
	if err := g.RemovePoolFile(ctx, newFile); err != nil { // 不存在视为已清理
		t.Fatalf("remove missing: %v", err)
	}
}

func TestTestPoolConfig(t *testing.T) {
	binDir := t.TempDir()
	bin := filepath.Join(binDir, "php-fpm8.2")
	if err := os.WriteFile(bin, []byte("fake"), 0o755); err != nil {
		t.Fatal(err)
	}
	g := NewGateway()
	g.testBinDir = binDir
	ctx := context.Background()
	g.runCmd = func(_ context.Context, name string, args []string) (string, error) {
		if name != bin || len(args) != 1 || args[0] != "-t" {
			t.Fatalf("cmd = %s %v", name, args)
		}
		return "Configuration file test is successful", nil
	}
	ok, output, err := g.TestPoolConfig(ctx, "8.2")
	if err != nil || !ok || !strings.Contains(output, "successful") {
		t.Fatalf("test cfg ok = %v/%q/%v", ok, output, err)
	}

	g.runCmd = func(context.Context, string, []string) (string, error) {
		return "ERROR: failed to open configuration file", exitError(t)
	}
	ok, output, err = g.TestPoolConfig(ctx, "8.2")
	if err != nil || ok || !strings.Contains(output, "ERROR") {
		t.Fatalf("test cfg fail = %v/%q/%v", ok, output, err)
	}

	// 二进制缺席 → ErrTestBinaryMissing。
	g.lookPath = func(string) (string, error) { return "", errors.New("not found") }
	_, _, err = g.TestPoolConfig(ctx, "9.9")
	if !errors.Is(err, ErrTestBinaryMissing) {
		t.Fatalf("missing binary err = %v", err)
	}
}
