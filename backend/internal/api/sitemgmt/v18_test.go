package sitemgmt

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/phpfpm"
	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	sitesvc "github.com/dougong/dougong/backend/internal/service/sitemgmt"
)

type apiPHPSource struct {
	facts sitesvc.PhpVersionFacts
	err   error
}

func (f *apiPHPSource) InstalledPhpVersions(context.Context) (sitesvc.PhpVersionFacts, error) {
	return f.facts, f.err
}

type apiPoolSysd struct {
	units    map[string]sysd.UnitDetail
	restarts []string
}

func (f *apiPoolSysd) GetUnit(_ context.Context, name string) (sysd.UnitDetail, error) {
	if d, ok := f.units[name]; ok {
		return d, nil
	}
	return sysd.UnitDetail{Name: name, LoadState: "not-found"}, nil
}

func (f *apiPoolSysd) RestartUnit(_ context.Context, name string) (sysd.JobResult, error) {
	f.restarts = append(f.restarts, name)
	return sysd.JobResult{Succeeded: true, Reason: "done"}, nil
}

func decodeMap(t *testing.T, raw json.RawMessage) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("decode map: %v (%s)", err, raw)
	}
	return m
}

// v3.5 PHP-FPM pool 管理 / 站点 PHP 版本切换 HTTP 全栈（api-site-mgmt.md v3.5）。
func TestPHPPoolRoutesHTTP(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)
	ro := loginAndCreateReadonly(t, app, admin)
	app.svc.SetPhpVersionSource(&apiPHPSource{facts: sitesvc.PhpVersionFacts{
		Versions: []string{"8.2", "8.3"}, Default: "8.3", MultiVersionSupported: true,
	}})
	sysdFake := &apiPoolSysd{units: map[string]sysd.UnitDetail{
		"php8.2-fpm.service": {Name: "php8.2-fpm.service", LoadState: "loaded", ActiveState: "active"},
		"php8.3-fpm.service": {Name: "php8.3-fpm.service", LoadState: "loaded", ActiveState: "active"},
	}}
	app.svc.SetSysdGateway(sysdFake)
	poolDir := filepath.Join(t.TempDir(), "8.2", "fpm", "pool.d")
	if err := os.MkdirAll(poolDir, 0o755); err != nil {
		t.Fatal(err)
	}
	app.php.dirs = map[string]string{"8.2": poolDir}
	app.php.files = map[string]string{}

	// 权限：readonly 可看 list/detail，写接口 AUTH_008。
	env := get(t, app, ro, "/sites/php-pools/list")
	wantCode(t, env, "0")
	body := map[string]any{
		"phpVersion": "8.2", "name": "app", "user": "www-data", "group": "www-data",
		"pm": "dynamic", "pmMaxChildren": 10, "pmStartServers": 2,
		"pmMinSpare": 1, "pmMaxSpare": 4,
		"uploadMaxFilesize": "64M", "postMaxSize": "64M",
		"memoryLimit": "256M", "maxExecutionTime": 30,
	}
	env = post(t, app, ro, "/sites/php-pools/create", body)
	wantCode(t, env, "AUTH_008")
	env = post(t, app, ro, "/sites/php-pools/update", body)
	wantCode(t, env, "AUTH_008")
	env = post(t, app, ro, "/sites/php-pools/delete", map[string]any{"phpVersion": "8.2", "pool": "app"})
	wantCode(t, env, "AUTH_008")

	// admin 创建：FlexString 接受字符串/数字；成功返回 pool / file / serviceRestarted。
	env = post(t, app, admin, "/sites/php-pools/create", body)
	wantCode(t, env, "0")
	data := decodeMap(t, env.Data)
	if data["pool"] != "app" || data["phpVersion"] != "8.2" || data["serviceRestarted"] != true {
		t.Fatalf("create data = %v", data)
	}
	file := filepath.Join(poolDir, "app.conf")
	content, ok := app.php.files[file]
	if !ok || !strings.Contains(content, "; dougong: pool php=8.2") ||
		!strings.Contains(content, "listen = /run/php/php8.2-fpm-app.sock") ||
		!strings.Contains(content, "php_admin_value[memory_limit] = 256M") {
		t.Fatalf("pool file = %q (%v)", content, ok)
	}
	if len(sysdFake.restarts) == 0 || sysdFake.restarts[0] != "php8.2-fpm.service" {
		t.Fatalf("restarts = %v", sysdFake.restarts)
	}

	// 列表 / 详情（readonly）。
	app.php.details = []phpfpm.PoolDetail{{PhpVersion: "8.2", Name: "app", Socket: "/run/php/php8.2-fpm-app.sock",
		File: file, Managed: true, User: "www-data", Group: "www-data", PM: "dynamic",
		PMValues: map[string]string{"pm.max_children": "10"},
		Limits:   map[string]string{"memory_limit": "256M"}}}
	env = get(t, app, ro, "/sites/php-pools/list?phpVersion=8.2")
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"name":"app"`) ||
		!strings.Contains(string(env.Data), `"versionSourceAvailable":true`) {
		t.Fatalf("list data = %s", env.Data)
	}
	env = get(t, app, ro, "/sites/php-pools/detail?phpVersion=8.2&pool=app")
	wantCode(t, env, "0")
	det := decodeMap(t, env.Data)
	if det["pool"] != "app" || det["managed"] != true ||
		!strings.Contains(strings.TrimSpace(string(env.Data)), "; dougong: pool php=8.2") {
		t.Fatalf("detail data = %s", env.Data)
	}
	env = get(t, app, ro, "/sites/php-pools/detail?pool=missing")
	wantCode(t, env, "SITE_009")

	// 更新（动态 → 静态）+ 删除。
	upd := map[string]any{
		"phpVersion": "8.2", "name": "app", "pm": "static", "pmMaxChildren": 20,
		"uploadMaxFilesize": "64M", "postMaxSize": "64M", "memoryLimit": "256M", "maxExecutionTime": 30,
	}
	env = post(t, app, admin, "/sites/php-pools/update", upd)
	wantCode(t, env, "0")
	ud := decodeMap(t, env.Data)
	if ud["pool"] != "app" || !strings.Contains(string(env.Data), `"pm.max_children"`) ||
		!strings.Contains(app.php.files[file], "pm = static") ||
		!strings.Contains(app.php.files[file], "pm.max_children = 20") {
		t.Fatalf("update data = %s file=%q", env.Data, app.php.files[file])
	}
	env = post(t, app, admin, "/sites/php-pools/delete", map[string]any{"phpVersion": "8.2", "pool": "app"})
	wantCode(t, env, "0")
	if _, ok := app.php.files[file]; ok {
		t.Fatal("pool file should be removed after delete")
	}

	// 站点 PHP 版本切换 HTTP（unix: 前缀保留 + 审计）。
	conf := app.writeConf(t, "php-site.conf",
		"server {\n    listen 80;\n    server_name php.example.com;\n    location ~ \\.php$ {\n        fastcgi_pass unix:/run/php/php8.2-fpm-app.sock;\n    }\n}\n")
	app.php.details = []phpfpm.PoolDetail{
		{PhpVersion: "8.2", Name: "app", Socket: "/run/php/php8.2-fpm-app.sock", File: file, Managed: true},
		{PhpVersion: "8.3", Name: "app", Socket: "/run/php/php8.3-fpm-app.sock", Managed: true},
	}
	env = post(t, app, admin, "/sites/site/php-switch",
		map[string]any{"siteId": conf + "#0", "pool": "app", "phpVersion": "8.3"})
	wantCode(t, env, "0")
	sd := decodeMap(t, env.Data)
	if sd["phpVersion"] != "8.3" || sd["pool"] != "app" || sd["changedLocations"] != float64(1) ||
		sd["fastcgiPass"] != "unix:/run/php/php8.3-fpm-app.sock" {
		t.Fatalf("switch data = %v", sd)
	}
	b, _ := os.ReadFile(conf)
	if !strings.Contains(string(b), "fastcgi_pass unix:/run/php/php8.3-fpm-app.sock;") {
		t.Fatalf("switched conf:\n%s", b)
	}
	env = post(t, app, admin, "/sites/site/php-switch", map[string]any{"siteId": "bad", "pool": "app"})
	wantCode(t, env, "SITE_001")
}
