package sitemgmt

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/phpfpm"
	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
)

type fakePHPSource struct {
	facts PhpVersionFacts
	err   error
}

func (f *fakePHPSource) InstalledPhpVersions(context.Context) (PhpVersionFacts, error) {
	return f.facts, f.err
}

type fakePoolSysd struct {
	units      map[string]sysd.UnitDetail
	restarts   []string
	restartErr error
	restartRes *sysd.JobResult
}

func (f *fakePoolSysd) GetUnit(_ context.Context, name string) (sysd.UnitDetail, error) {
	if d, ok := f.units[name]; ok {
		return d, nil
	}
	return sysd.UnitDetail{Name: name, LoadState: "not-found"}, nil
}

func (f *fakePoolSysd) RestartUnit(_ context.Context, name string) (sysd.JobResult, error) {
	f.restarts = append(f.restarts, name)
	if f.restartErr != nil {
		return sysd.JobResult{}, f.restartErr
	}
	if f.restartRes != nil {
		return *f.restartRes, nil
	}
	return sysd.JobResult{Succeeded: true, Reason: "done"}, nil
}

func errDataOf(t *testing.T, err error, symbol string) map[string]any {
	t.Helper()
	wantSymbol(t, err, symbol)
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatalf("not errcode: %v", err)
	}
	d, _ := ec.Data().(map[string]any)
	return d
}

func fieldNameOf(t *testing.T, err error) string {
	t.Helper()
	wantSymbol(t, err, "AUTH_012")
	var ec *errcode.Error
	errors.As(err, &ec)
	if vd, ok := ec.Data().(errcode.ValidationData); ok && len(vd.Fields) > 0 {
		return vd.Fields[0].Field
	}
	return ""
}

func auditActions(env *testEnv) []string {
	var out []string
	for _, e := range env.rec.snapshot() {
		out = append(out, e.Action)
	}
	return out
}

func setupPHPEnv(t *testing.T) (*testEnv, *fakePoolSysd) {
	t.Helper()
	env := newEnv(t)
	env.php.files = map[string]string{}
	env.php.dirs = map[string]string{}
	env.svc.SetPhpVersionSource(&fakePHPSource{facts: PhpVersionFacts{
		Versions: []string{"8.2", "8.3"}, Default: "8.3", MultiVersionSupported: true,
	}})
	sysdFake := &fakePoolSysd{units: map[string]sysd.UnitDetail{
		"php8.2-fpm.service": {Name: "php8.2-fpm.service", LoadState: "loaded", ActiveState: "active"},
		"php8.3-fpm.service": {Name: "php8.3-fpm.service", LoadState: "loaded", ActiveState: "active"},
	}}
	env.svc.SetSysdGateway(sysdFake)
	env.svc.poolUserExists = func(string) bool { return true }
	env.svc.poolGroupExists = func(string) bool { return true }
	return env, sysdFake
}

func poolFileContent(version, name string, pm string, children ...string) string {
	var b strings.Builder
	b.WriteString("; dougong: pool php=" + version + "\n")
	b.WriteString("[" + name + "]\n")
	for _, l := range children {
		b.WriteString(l + "\n")
	}
	return b.String()
}

func TestPoolListDetailAndDerivation(t *testing.T) {
	env, _ := setupPHPEnv(t)
	ctx := context.Background()
	app82 := "/run/php/php8.2-fpm-app.sock"
	app83 := "/run/php/php8.3-fpm-app.sock"
	www82 := "/run/php/php8.2-fpm.sock"
	env.php.details = []phpfpm.PoolDetail{
		{PhpVersion: "8.2", Name: "www", Socket: www82, File: "/etc/php/8.2/fpm/pool.d/www.conf",
			Reserved: true, User: "www-data", Group: "www-data", PM: "static",
			PMValues: map[string]string{"pm.max_children": "5"},
			Limits:   map[string]string{"memory_limit": "256M"}},
		{PhpVersion: "8.2", Name: "app", Socket: app82, File: "/etc/php/8.2/fpm/pool.d/app.conf",
			Managed: true, User: "www-data", Group: "www-data", PM: "dynamic",
			PMValues: map[string]string{"pm.max_children": "10", "pm.start_servers": "2", "pm.max_spare_servers": "4", "pm.min_spare_servers": "1"},
			Limits:   map[string]string{"upload_max_filesize": "64M", "post_max_size": "64M", "memory_limit": "256M", "max_execution_time": "30"}},
		{PhpVersion: "8.3", Name: "app", Socket: app83, File: "/etc/php/8.3/fpm/pool.d/app.conf",
			Managed: true, User: "www-data", PM: "ondemand", PMValues: map[string]string{"pm.process_idle_timeout": "10s"}},
		{PhpVersion: "", Name: "legacy", Socket: "/run/php-fpm/legacy.sock", File: "/etc/php-fpm.d/legacy.conf",
			PM: "static", PMValues: map[string]string{"pm.max_children": "2"}},
	}
	env.php.files["/etc/php/8.2/fpm/pool.d/app.conf"] = poolFileContent("8.2", "app", "dynamic", "user = www-data")
	env.php.files["/etc/php/8.2/fpm/pool.d/www.conf"] = "[www]\nlisten = " + www82 + "\n"

	// 站点配置：A=8.2 app；B=块内多 PHP 指向不一致；C=自定义；D=约定形态 poolMissing；
	// 面板自有配置块 tools 指向 8.3 app。
	confA := env.writeConf(t, "sites-enabled", "a.conf",
		"server {\n    listen 80;\n    server_name a.example.com;\n    location ~ \\.php$ {\n        fastcgi_pass unix:"+app82+";\n    }\n}\n")
	env.writeConf(t, "sites-enabled", "b.conf",
		"server {\n    listen 80;\n    server_name b.example.com;\n    location ~ \\.php$ {\n        fastcgi_pass unix:"+app82+";\n    }\n    location /api {\n        fastcgi_pass unix:"+app83+";\n    }\n}\n")
	env.writeConf(t, "sites-enabled", "c.conf",
		"server {\n    listen 80;\n    server_name c.example.com;\n    location ~ \\.php$ {\n        fastcgi_pass unix:/tmp/custom.sock;\n    }\n}\n")
	env.writeConf(t, "sites-enabled", "d.conf",
		"server {\n    listen 80;\n    server_name d.example.com;\n    location ~ \\.php$ {\n        fastcgi_pass unix:/run/php/php8.4-fpm-ghost.sock;\n    }\n}\n")
	env.writeConf(t, "sites-enabled", "dougong-tools.conf",
		"server {\n    listen 127.0.0.1:18888;\n    server_name _;\n    location ~ \\.php$ {\n        fastcgi_pass unix:"+app83+";\n    }\n}\n")

	// php-pools/list。
	data, err := env.svc.ListPhpPools(ctx)
	if err != nil {
		t.Fatalf("list pools: %v", err)
	}
	if !data.VersionSourceAvailable || len(data.PHPVersions) != 2 || data.PHPVersions[1].Version != "8.3" ||
		!data.PHPVersions[1].Default || data.DefaultPHPVersion == nil || *data.DefaultPHPVersion != "8.3" ||
		!data.MultiVersionSupported {
		t.Fatalf("list meta = %+v", data)
	}
	if len(data.Pools) != 4 {
		t.Fatalf("pools = %+v", data.Pools)
	}
	// 排序：8.2 www 在前、8.2 app、8.3 app、legacy（phpVersion null）最后。
	if data.Pools[0].Name != "www" || data.Pools[0].PHPVersion == nil || *data.Pools[0].PHPVersion != "8.2" ||
		data.Pools[1].Name != "app" || *data.Pools[1].PHPVersion != "8.2" ||
		data.Pools[2].Name != "app" || *data.Pools[2].PHPVersion != "8.3" ||
		data.Pools[3].Name != "legacy" || data.Pools[3].PHPVersion != nil {
		t.Fatalf("pool order = %+v", data.Pools)
	}
	app2 := data.Pools[1]
	if app2.SiteCount != 2 || len(app2.References) != 2 || app2.PMMaxChildren == nil || *app2.PMMaxChildren != 10 ||
		app2.Limits.MemoryLimit != "256M" {
		t.Fatalf("8.2 app dto = %+v", app2)
	}
	app3 := data.Pools[2]
	if app3.PMProcessIdleTimeout == nil || *app3.PMProcessIdleTimeout != "10s" || app3.SiteCount != 2 {
		t.Fatalf("8.3 app dto = %+v", app3)
	}
	sawNonSite := false
	for _, r := range app3.References {
		if r.NonSite && strings.HasSuffix(r.SourceFile, "dougong-tools.conf") {
			sawNonSite = true
		}
	}
	if !sawNonSite {
		t.Fatalf("8.3 app refs missing nonSite: %+v", app3.References)
	}
	// 版本筛选 + 非法筛选。
	filtered, err := env.svc.ListPhpPools(ctx, "8.3")
	if err != nil || len(filtered.Pools) != 1 || filtered.Pools[0].Name != "app" {
		t.Fatalf("filtered = %+v err=%v", filtered, err)
	}
	if f := fieldNameOf(t, errOf(env.svc.ListPhpPools(ctx, "8"))); f != "phpVersion" {
		t.Fatalf("bad filter field = %s", f)
	}

	// 版本清单读取失败：versionSourceAvailable=false、phpVersions 空数组、pool 清单照常。
	env.svc.SetPhpVersionSource(&fakePHPSource{err: errors.New("env mgmt down")})
	failData, err := env.svc.ListPhpPools(ctx)
	if err != nil || failData.VersionSourceAvailable || failData.PHPVersions == nil ||
		len(failData.PHPVersions) != 0 || len(failData.Pools) != 4 {
		t.Fatalf("version source failed list = %+v err=%v", failData, err)
	}
	env.svc.SetPhpVersionSource(&fakePHPSource{facts: PhpVersionFacts{
		Versions: []string{"8.2", "8.3"}, Default: "8.3", MultiVersionSupported: true,
	}})

	// pool detail：内容 / settings / 引用；跨版本同名缺 phpVersion → AUTH_012；不存在 → SITE_009。
	d, err := env.svc.PoolDetail(ctx, "8.2", "app")
	if err != nil {
		t.Fatalf("pool detail: %v", err)
	}
	if d.PHPVersion == nil || *d.PHPVersion != "8.2" || !d.Managed || d.Reserved ||
		d.Content == nil || !strings.Contains(*d.Content, "[app]") || d.TooLarge ||
		d.Settings.PMMaxChildren == nil || *d.Settings.PMMaxChildren != 10 ||
		d.Settings.User != "www-data" || len(d.References) != 2 {
		t.Fatalf("pool detail = %+v", d)
	}
	if f := fieldNameOf(t, errOf(env.svc.PoolDetail(ctx, "", "app"))); f != "phpVersion" {
		t.Fatalf("ambiguous detail field = %s", f)
	}
	ed := errDataOf(t, errOf(env.svc.PoolDetail(ctx, "", "nope")), "SITE_009")
	if ed["pool"] != "nope" {
		t.Fatalf("site009 data = %v", ed)
	}
	// 超 64 KiB → content=null、tooLarge=true。
	env.php.files["/etc/php/8.2/fpm/pool.d/app.conf"] = strings.Repeat("a", PoolContentMaxBytes+1)
	big, err := env.svc.PoolDetail(ctx, "8.2", "app")
	if err != nil || big.Content != nil || !big.TooLarge {
		t.Fatalf("tooLarge = %+v err=%v", big, err)
	}
	env.php.files["/etc/php/8.2/fpm/pool.d/app.conf"] = poolFileContent("8.2", "app", "dynamic", "user = www-data")

	// 站点列表 / 详情读时推导。
	list, err := env.svc.ListSites(ctx, "")
	if err != nil {
		t.Fatalf("site list: %v", err)
	}
	byName := map[string]SiteItem{}
	for _, it := range list.Items {
		if len(it.ServerNames) > 0 {
			byName[it.ServerNames[0]] = it
		}
	}
	if it := byName["a.example.com"]; it.PHPVersion == nil || *it.PHPVersion != "8.2" ||
		it.PHPPool == nil || *it.PHPPool != "app" ||
		it.Blocks[0].PHPVersion == nil || *it.Blocks[0].PHPVersion != "8.2" {
		t.Fatalf("site a derivation = %+v", it)
	}
	if it := byName["c.example.com"]; it.PHPVersion != nil || it.PHPPool != nil {
		t.Fatalf("site c should be custom nil, got %+v", it)
	}
	if it := byName["d.example.com"]; it.PHPVersion == nil || *it.PHPVersion != "8.4" ||
		it.PHPPool == nil || *it.PHPPool != "ghost" {
		t.Fatalf("site d pattern derivation = %+v", it)
	}

	dt, err := env.svc.SiteDetail(ctx, confA+"#0")
	if err != nil {
		t.Fatalf("detail a: %v", err)
	}
	if dt.PHPVersion == nil || *dt.PHPVersion != "8.2" || dt.PHPPool == nil || *dt.PHPPool != "app" ||
		dt.PHPCustom || dt.PHPInconsistent {
		t.Fatalf("detail a = %+v", dt)
	}
	dtB, err := env.svc.SiteDetail(ctx, filepath.Join(env.gw.root, "sites-enabled", "b.conf")+"#0")
	if err != nil {
		t.Fatalf("detail b: %v", err)
	}
	if !dtB.PHPInconsistent || dtB.PHPCustom {
		t.Fatalf("detail b inconsistent = %+v", dtB)
	}
	dtC, err := env.svc.SiteDetail(ctx, filepath.Join(env.gw.root, "sites-enabled", "c.conf")+"#0")
	if err != nil {
		t.Fatalf("detail c: %v", err)
	}
	if !dtC.PHPCustom || dtC.PHPVersion != nil || dtC.PHPPool != nil || dtC.PHPInconsistent {
		t.Fatalf("detail c custom = %+v", dtC)
	}

	// VersionInUse（全量扫描含面板自有配置块；多 location 任一句中即保守计入）。
	inUse, sites, err := env.svc.VersionInUse(ctx, "8.2")
	if err != nil || !inUse || len(sites) != 2 {
		t.Fatalf("VersionInUse(8.2) = %v %v err=%v", inUse, sites, err)
	}
	inUse, sites, err = env.svc.VersionInUse(ctx, "8.3")
	if err != nil || !inUse || len(sites) != 2 {
		t.Fatalf("VersionInUse(8.3) = %v %v err=%v", inUse, sites, err)
	}
	foundTools := false
	for _, s := range sites {
		if s == "dougong-tools.conf" {
			foundTools = true
		}
	}
	if !foundTools {
		t.Fatalf("VersionInUse(8.3) sites missing nonSite file: %v", sites)
	}
	if inUse, _, err := env.svc.VersionInUse(ctx, "8.1"); err != nil || inUse {
		t.Fatalf("VersionInUse(8.1) = %v err=%v", inUse, err)
	}
	if inUse, _, err := env.svc.VersionInUse(ctx, "8.4"); err != nil || !inUse {
		t.Fatalf("VersionInUse(8.4 poolMissing) = %v err=%v", inUse, err)
	}
}

func errOf(_ any, err error) error { return err }

func TestPoolCreateUpdateDelete(t *testing.T) {
	env, sysdFake := setupPHPEnv(t)
	ctx := context.Background()
	actor := adminActor()
	poolDir := filepath.Join(t.TempDir(), "8.2", "fpm", "pool.d")
	if err := os.MkdirAll(poolDir, 0o755); err != nil {
		t.Fatal(err)
	}
	env.php.dirs["8.2"] = poolDir

	baseReq := func() PoolWriteRequest {
		return PoolWriteRequest{
			PHPVersion: "8.2", Name: "app", PM: "dynamic",
			PMMaxChildren: intpLocal(10), PMStartServers: intpLocal(2),
			PMMinSpare: intpLocal(1), PMMaxSpare: intpLocal(4),
			UploadMaxFilesize: "64M", PostMaxSize: "64M", MemoryLimit: "256M", MaxExecutionTime: "30",
		}
	}

	if f := fieldNameOf(t, errOf(env.svc.PoolCreate(ctx, actor, PoolWriteRequest{PHPVersion: "8", Name: "app", PM: "static"}))); f != "phpVersion" {
		t.Fatalf("bad version field = %s", f)
	}
	ed := errDataOf(t, errOf(env.svc.PoolCreate(ctx, actor, func() PoolWriteRequest {
		r := baseReq()
		r.PHPVersion = "8.1"
		return r
	}())), "SITE_025")
	if ed["phpVersion"] != "8.1" {
		t.Fatalf("SITE_025 data = %v", ed)
	}
	ed = errDataOf(t, errOf(env.svc.PoolCreate(ctx, actor, func() PoolWriteRequest {
		r := baseReq()
		r.PHPVersion = "8.3"
		return r
	}())), "SITE_023")
	if ed["reason"] != "pool_dir_missing" {
		t.Fatalf("pool_dir_missing data = %v", ed)
	}
	if f := fieldNameOf(t, errOf(env.svc.PoolCreate(ctx, actor, func() PoolWriteRequest {
		r := baseReq()
		r.Name = "www"
		return r
	}()))); f != "name" {
		t.Fatalf("reserved name field = %s", f)
	}
	if f := fieldNameOf(t, errOf(env.svc.PoolCreate(ctx, actor, func() PoolWriteRequest {
		r := baseReq()
		r.Name = "Bad_Name"
		return r
	}()))); f != "name" {
		t.Fatalf("bad name field = %s", f)
	}
	// 同名文件已存在。
	if err := os.WriteFile(filepath.Join(poolDir, "app.conf"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if f := fieldNameOf(t, errOf(env.svc.PoolCreate(ctx, actor, baseReq()))); f != "name" {
		t.Fatalf("existing file field = %s", f)
	}
	_ = os.Remove(filepath.Join(poolDir, "app.conf"))
	// 用户不存在 / 动态参数约束 / 限额格式 / post < upload。
	env.svc.poolUserExists = func(u string) bool { return u != "nouser" }
	if f := fieldNameOf(t, errOf(env.svc.PoolCreate(ctx, actor, func() PoolWriteRequest {
		r := baseReq()
		r.User = "nouser"
		return r
	}()))); f != "user" {
		t.Fatalf("user field = %s", f)
	}
	env.svc.poolUserExists = func(string) bool { return true }
	if f := fieldNameOf(t, errOf(env.svc.PoolCreate(ctx, actor, func() PoolWriteRequest {
		r := baseReq()
		r.PMMinSpare = intpLocal(5)
		return r
	}()))); f != "pm.min_spare_servers" {
		t.Fatalf("pm combo field = %s", f)
	}
	if f := fieldNameOf(t, errOf(env.svc.PoolCreate(ctx, actor, func() PoolWriteRequest {
		r := baseReq()
		r.UploadMaxFilesize, r.PostMaxSize = "128M", "64M"
		return r
	}()))); f != "postMaxSize" {
		t.Fatalf("post size field = %s", f)
	}
	if f := fieldNameOf(t, errOf(env.svc.PoolCreate(ctx, actor, func() PoolWriteRequest {
		r := baseReq()
		r.PM = "ondemand"
		return r
	}()))); f != "pm.process_idle_timeout" {
		t.Fatalf("ondemand field = %s", f)
	}
	// nginx 不可用 → SITE_012。
	env.gw.availErr = errors.New("nginx missing")
	errDataOf(t, errOf(env.svc.PoolCreate(ctx, actor, baseReq())), "SITE_012")
	env.gw.availErr = nil

	// 创建成功（dynamic）：文件内容 / 重启 / 审计。
	out, err := env.svc.PoolCreate(ctx, actor, baseReq())
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	file := filepath.Join(poolDir, "app.conf")
	if out.PHPVersion != "8.2" || out.Pool != "app" || out.File != file || !out.ServiceRestarted ||
		len(out.Warnings) != 0 || len(sysdFake.restarts) == 0 || sysdFake.restarts[0] != "php8.2-fpm.service" {
		t.Fatalf("create out = %+v restarts=%v", out, sysdFake.restarts)
	}
	content := env.php.files[file]
	createdContent := content
	for _, want := range []string{
		"; dougong: pool php=8.2\n[app]\n", "user = www-data\n", "group = www-data\n",
		"listen = /run/php/php8.2-fpm-app.sock\n", "listen.owner = www-data\n",
		"listen.group = www-data\n", "listen.mode = 0660\n",
		"pm = dynamic\n", "pm.max_children = 10\n", "pm.start_servers = 2\n",
		"pm.min_spare_servers = 1\n", "pm.max_spare_servers = 4\n",
		"php_admin_value[upload_max_filesize] = 64M\n",
		"php_admin_value[post_max_size] = 64M\n",
		"php_admin_value[memory_limit] = 256M\n",
		"php_admin_value[max_execution_time] = 30\n",
	} {
		if !strings.Contains(content, want) {
			t.Fatalf("pool content missing %q:\n%s", want, content)
		}
	}
	if !containsAudit(env, AuditActionPHPPoolCreated) {
		t.Fatal("missing php_pool_created audit")
	}
	env.php.details = []phpfpm.PoolDetail{{
		PhpVersion: "8.2", Name: "app", Socket: "/run/php/php8.2-fpm-app.sock",
		File: file, Managed: true, PM: "dynamic", Reserved: false,
	}}

	// 测试失败 → SITE_023 + 已恢复（新建文件被删除）。
	env.php.testOK, env.php.testOutput = false, "ERROR: failed"
	errDataOf(t, errOf(env.svc.PoolCreate(ctx, actor, func() PoolWriteRequest {
		r := baseReq()
		r.Name = "broken"
		return r
	}())), "SITE_023")
	if _, ok := env.php.files[filepath.Join(poolDir, "broken.conf")]; ok {
		t.Fatal("failed pool create must remove new file")
	}
	// 检测二进制缺失 → SITE_023 reason=test_binary_missing。
	env.php.testOutput = ""
	env.php.testErr = phpfpm.ErrTestBinaryMissing
	ed = errDataOf(t, errOf(env.svc.PoolCreate(ctx, actor, func() PoolWriteRequest {
		r := baseReq()
		r.Name = "nobin"
		return r
	}())), "SITE_023")
	if ed["reason"] != "test_binary_missing" {
		t.Fatalf("test_binary_missing data = %v", ed)
	}
	env.php.testErr = nil
	env.php.testOK = true

	// 重启失败 → SITE_024（配置保留）。
	sysdFake.restartRes = &sysd.JobResult{Succeeded: false, Reason: "exit-code"}
	before := env.php.files[file]
	updReq := func() PoolWriteRequest {
		return PoolWriteRequest{
			PHPVersion: "8.2", Name: "app", PM: "static", PMMaxChildren: intpLocal(20),
			UploadMaxFilesize: "64M", PostMaxSize: "64M", MemoryLimit: "256M", MaxExecutionTime: "30",
		}
	}
	ed = errDataOf(t, errOf(env.svc.PoolUpdate(ctx, actor, updReq())), "SITE_024")
	if ed["unit"] != "php8.2-fpm.service" || ed["reason"] != "exit-code" {
		t.Fatalf("SITE_024 data = %v", ed)
	}
	if env.php.files[file] == before || !strings.Contains(env.php.files[file], "pm = static") {
		t.Fatalf("restart failure must preserve new config: %q", env.php.files[file])
	}
	sysdFake.restartRes = nil

	// 更新：动态 → 静态，保留未知行，记录 changed 与备份快照。
	env.php.details = []phpfpm.PoolDetail{{
		PhpVersion: "8.2", Name: "app", Socket: "/run/php/php8.2-fpm-app.sock",
		File: file, Managed: true, PM: "static", Reserved: false,
	}}
	env.php.files[file] = createdContent + "custom_key = keep\n"

	// 重新读回 managed 详情（更新由 rewritePoolFile 读写文件内容）。
	upd, err := env.svc.PoolUpdate(ctx, actor, func() PoolWriteRequest {
		r := updReq()
		r.PMMaxRequests = intpLocal(100)
		return r
	}())
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if upd.PHPVersion != "8.2" || upd.Pool != "app" || !upd.ServiceRestarted ||
		!containsStrLocal(upd.Changed, "pm") || !containsStrLocal(upd.Changed, "pm.max_children") ||
		!containsStrLocal(upd.Changed, "pm.max_requests") || !containsStrLocal(upd.Changed, "pm.start_servers") {
		t.Fatalf("update out = %+v", upd)
	}
	updated := env.php.files[file]
	for _, want := range []string{"pm = static", "pm.max_children = 20", "pm.max_requests = 100", "custom_key = keep"} {
		if !strings.Contains(updated, want) {
			t.Fatalf("updated content missing %q:\n%s", want, updated)
		}
	}
	for _, notWant := range []string{"pm.start_servers", "pm.min_spare_servers", "pm.max_spare_servers"} {
		if strings.Contains(updated, notWant) {
			t.Fatalf("updated content should remove %q:\n%s", notWant, updated)
		}
	}
	backups, _ := filepath.Glob(filepath.Join(env.dataDir, PoolBackupDirName, "8.2", "app.*.conf"))
	if len(backups) == 0 {
		t.Fatalf("missing pool backup snapshot in %s", filepath.Join(env.dataDir, PoolBackupDirName, "8.2"))
	}
	if !containsAudit(env, AuditActionPHPPoolUpdated) {
		t.Fatal("missing php_pool_updated audit")
	}
	// 无变化 → AUTH_012 field=values。
	env.php.details[0].PM = "static"
	nochange := updReq()
	nochange.PMMaxRequests = intpLocal(100)
	if f := fieldNameOf(t, errOf(env.svc.PoolUpdate(ctx, actor, nochange))); f != "values" {
		t.Fatalf("no-change field = %s", f)
	}
	// 存量 / 不存在。
	env.php.details[0].Managed = false
	errDataOf(t, errOf(env.svc.PoolUpdate(ctx, actor, updReq())), "SITE_021")
	env.php.details[0].Managed = true
	errDataOf(t, errOf(env.svc.PoolUpdate(ctx, actor, func() PoolWriteRequest {
		r := updReq()
		r.Name = "missing"
		return r
	}())), "SITE_009")

	// 删除：引用守卫 → SITE_022；无引用成功删除 + 审计。
	env.php.details = []phpfpm.PoolDetail{{
		PhpVersion: "8.2", Name: "app", Socket: "/run/php/php8.2-fpm-app.sock",
		File: file, Managed: true,
	}}
	env.writeConf(t, "sites-enabled", "use.conf",
		"server {\n    listen 80;\n    server_name use.example.com;\n    location ~ \\.php$ {\n        fastcgi_pass unix:/run/php/php8.2-fpm-app.sock;\n    }\n}\n")
	ed = errDataOf(t, errOf(env.svc.PoolDelete(ctx, actor, "8.2", "app")), "SITE_022")
	if sites, _ := ed["sites"].([]string); len(sites) != 1 || sites[0] != "use.example.com" {
		t.Fatalf("SITE_022 data = %v", ed)
	}
	if refs, _ := ed["references"].([]PoolReference); len(refs) != 1 || refs[0].NonSite {
		t.Fatalf("SITE_022 refs = %v", ed["references"])
	}
	// 移除引用站点配置后删除成功。
	_ = os.Remove(filepath.Join(env.gw.root, "sites-enabled", "use.conf"))
	beforeRestarts := len(sysdFake.restarts)
	del, err := env.svc.PoolDelete(ctx, actor, "8.2", "app")
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if del.PHPVersion != "8.2" || del.Pool != "app" || !del.ServiceRestarted ||
		len(sysdFake.restarts) != beforeRestarts+1 {
		t.Fatalf("delete out = %+v", del)
	}
	if _, ok := env.php.files[file]; ok {
		t.Fatal("pool file should be removed")
	}
	if !containsAudit(env, AuditActionPHPPoolDeleted) {
		t.Fatal("missing php_pool_deleted audit")
	}

	// 服务未运行 → serviceRestarted=false + warning service_not_running。
	sysdFake.units = map[string]sysd.UnitDetail{}
	env.php.files[file] = poolFileContent("8.2", "app", "dynamic")
	warnOut, err := env.svc.PoolUpdate(ctx, actor, func() PoolWriteRequest {
		r := updReq()
		r.PMMaxChildren = intpLocal(5)
		return r
	}())
	if err != nil || warnOut.ServiceRestarted || len(warnOut.Warnings) != 1 ||
		warnOut.Warnings[0].Kind != WarnServiceNotRunning {
		t.Fatalf("not-running update = %+v err=%v", warnOut, err)
	}
}

func intpLocal(v int) *int { return &v }

func containsAudit(env *testEnv, action string) bool {
	for _, e := range env.rec.snapshot() {
		if e.Action == action {
			return true
		}
	}
	return false
}

func containsStrLocal(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func TestSitePHPSwitchAndCreateVersioned(t *testing.T) {
	env, sysdFake := setupPHPEnv(t)
	ctx := context.Background()
	actor := adminActor()
	env.php.details = []phpfpm.PoolDetail{
		{PhpVersion: "8.2", Name: "www", Socket: "/run/php/php8.2-fpm.sock", Reserved: true, Managed: false},
		{PhpVersion: "8.2", Name: "app", Socket: "/run/php/php8.2-fpm-app.sock", Managed: true},
		{PhpVersion: "8.3", Name: "app", Socket: "/run/php/php8.3-fpm-app.sock", Managed: true},
		{PhpVersion: "8.1", Name: "app", Socket: "/run/php/php8.1-fpm-app.sock", Managed: true},
	}
	conf := env.writeConf(t, "sites-enabled", "app.conf",
		"server {\n    listen 80;\n    server_name app.example.com;\n    location ~ \\.php$ {\n        fastcgi_pass unix:/run/php/php8.2-fpm-app.sock;\n        fastcgi_index index.php;\n    }\n}\n")
	siteID := conf + "#0"

	out, err := env.svc.SitePHPSwitch(ctx, actor, PoolRefRequest{SiteID: siteID, Pool: "app", PHPVersion: "8.3"})
	if err != nil {
		t.Fatalf("switch: %v", err)
	}
	if out.PHPVersion != "8.3" || out.Pool != "app" || out.FastCGIPass != "unix:/run/php/php8.3-fpm-app.sock" ||
		out.ChangedLocations != 1 || out.ServiceRunning == nil || !*out.ServiceRunning || len(out.Warnings) != 0 {
		t.Fatalf("switch out = %+v", out)
	}
	content := readConf(t, conf)
	if !strings.Contains(content, "fastcgi_pass unix:/run/php/php8.3-fpm-app.sock;") ||
		!strings.Contains(content, "fastcgi_index index.php;") ||
		strings.Contains(content, "php8.2-fpm-app") {
		t.Fatalf("switched content:\n%s", content)
	}
	// 审计 detail from/to。
	var swEntry *audit.Entry
	for _, e := range env.rec.snapshot() {
		if e.Action == AuditActionSitePHPSwitched {
			cp := e
			swEntry = &cp
		}
	}
	if swEntry == nil {
		t.Fatal("missing site_php_switched audit")
	}
	det, _ := swEntry.Detail.(map[string]any)
	from, _ := det["from"].(map[string]any)
	to, _ := det["to"].(map[string]any)
	if from["phpVersion"] != "8.2" || from["pool"] != "app" || to["phpVersion"] != "8.3" || to["pool"] != "app" {
		t.Fatalf("switch audit detail = %v", det)
	}

	// 目标 pool 不存在 → SITE_009；跨版本同名未指定 → AUTH_012；目标版本未装 → SITE_025。
	ed := errDataOf(t, errOf(env.svc.SitePHPSwitch(ctx, actor, PoolRefRequest{SiteID: siteID, Pool: "nope", PHPVersion: "8.3"})), "SITE_009")
	if ed["pool"] != "nope" || ed["phpVersion"] != "8.3" {
		t.Fatalf("SITE_009 data = %v", ed)
	}
	if f := fieldNameOf(t, errOf(env.svc.SitePHPSwitch(ctx, actor, PoolRefRequest{SiteID: siteID, Pool: "app"}))); f != "phpVersion" {
		t.Fatalf("ambiguous pool field = %s", f)
	}
	ed = errDataOf(t, errOf(env.svc.SitePHPSwitch(ctx, actor, PoolRefRequest{SiteID: siteID, Pool: "app", PHPVersion: "8.1"})), "SITE_025")
	if ed["phpVersion"] != "8.1" {
		t.Fatalf("SITE_025 data = %v", ed)
	}
	env.svc.SetPhpVersionSource(&fakePHPSource{err: errors.New("down")})
	ed = errDataOf(t, errOf(env.svc.SitePHPSwitch(ctx, actor, PoolRefRequest{SiteID: siteID, Pool: "app", PHPVersion: "8.3"})), "SITE_025")
	if ed["reason"] != "version_source_unavailable" {
		t.Fatalf("SITE_025 unavailable data = %v", ed)
	}
	env.svc.SetPhpVersionSource(&fakePHPSource{facts: PhpVersionFacts{
		Versions: []string{"8.2", "8.3"}, Default: "8.3", MultiVersionSupported: true,
	}})

	// 非 PHP 站点 → SITE_026。
	nonPHP := env.writeConf(t, "sites-enabled", "static.conf",
		"server {\n    listen 80;\n    server_name static.example.com;\n    root /var/www;\n}\n")
	ed = errDataOf(t, errOf(env.svc.SitePHPSwitch(ctx, actor, PoolRefRequest{SiteID: nonPHP + "#0", Pool: "app", PHPVersion: "8.3"})), "SITE_026")
	if ed["siteId"] != nonPHP+"#0" {
		t.Fatalf("SITE_026 data = %v", ed)
	}

	// 目标版本服务未运行：warning 放行 serviceRunning=false；原裸 socket 写法保留。
	env.writeConf(t, "sites-enabled", "bare.conf",
		"server {\n    listen 80;\n    server_name bare.example.com;\n    location ~ \\.php$ {\n        fastcgi_pass /run/php/php8.2-fpm-app.sock;\n    }\n}\n")
	// 覆盖详情：旧 fastcgi 值匹配 8.2 app（bare 形态）。
	sysdFake.units = map[string]sysd.UnitDetail{}
	bareConf := filepath.Join(env.gw.root, "sites-enabled", "bare.conf")
	out2, err := env.svc.SitePHPSwitch(ctx, actor, PoolRefRequest{SiteID: bareConf + "#0", Pool: "app", PHPVersion: "8.3"})
	if err != nil || out2.ServiceRunning == nil || *out2.ServiceRunning || len(out2.Warnings) != 1 ||
		out2.Warnings[0].Kind != WarnServiceNotRunning || out2.FastCGIPass != "/run/php/php8.3-fpm-app.sock" {
		t.Fatalf("not running switch = %+v err=%v", out2, err)
	}
	if content := readConf(t, bareConf); !strings.Contains(content, "fastcgi_pass /run/php/php8.3-fpm-app.sock;") {
		t.Fatalf("bare socket not preserved:\n%s", content)
	}

	// site/create 按版本选 pool：跨版本同名未指定 → AUTH_012；指定版本成功；唯一 poolName 成功。
	createReq := CreateSiteRequest{
		Type: SiteTypePHPFPM, ServerNames: []string{"c1.example.com"}, Listen: "80", PoolName: "app",
	}
	if f := fieldNameOf(t, errOf(env.svc.CreateSite(ctx, actor, createReq))); f != "phpVersion" {
		t.Fatalf("create ambiguous field = %s", f)
	}
	createReq.PHPVersion = "8.3"
	created, err := env.svc.CreateSite(ctx, actor, createReq)
	if err != nil {
		t.Fatalf("create php site: %v", err)
	}
	if content := readConf(t, created.SourceFile); !strings.Contains(content, "fastcgi_pass /run/php/php8.3-fpm-app.sock;") {
		t.Fatalf("created site not bound to 8.3 socket:\n%s", content)
	}
	createReq2 := CreateSiteRequest{
		Type: SiteTypePHPFPM, ServerNames: []string{"c2.example.com"}, Listen: "80", PoolName: "www",
	}
	if created2, err := env.svc.CreateSite(ctx, actor, createReq2); err != nil ||
		!strings.Contains(readConf(t, created2.SourceFile), "fastcgi_pass /run/php/php8.2-fpm.sock;") {
		t.Fatalf("create with unique pool = %v err=%v", created2, err)
	}
}
