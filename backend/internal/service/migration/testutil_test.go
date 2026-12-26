package migration

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/store"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
	storemig "github.com/dougong/dougong/backend/internal/store/migration"
)

// testutil_test.go 提供 migration service 全注入替身（平台/文件系统/systemd/
// 提供方 OHS/包管理器/切换操作/事实源/只读数据源），测试在临时 BT 布局上跑真实
// 扫描与 worker 执行链（环境无关）。

type testEnv struct {
	t        *testing.T
	svc      *Service
	db       *sql.DB
	store    *storemig.Store
	dataDir  string
	btRoot   string
	clock    time.Time
	platform Platform

	sysd      *fakeSysd
	envs      *fakeEnvRegistry
	sites     *fakeSiteRegistry
	dbs       *fakeDBRegistry
	crons     *fakeCronImporter
	firewalls *fakeFirewallImporter
	nodes     *fakeNodeAdopter
	pkg       *fakePackageGateway
	switchOps *fakeSwitchOps
	facts     *fakeFacts
	crontab   *fakeCrontab
	fwBackend *fakeFirewallBackend
	docker    *fakeDocker
	credReady bool
	fs        FileOps

	queuedMu sync.Mutex
	queued   []func()
}

type envOption func(*testConfig)

type testConfig struct {
	queueWorkers bool
	platform     *Platform
	fs           FileOps
	credReady    bool
	docker       *fakeDocker
	facts        *fakeFacts
	btRootEmpty  bool
}

func withQueuedWorkers() envOption { return func(c *testConfig) { c.queueWorkers = true } }
func withPlatform(p Platform) envOption {
	return func(c *testConfig) { c.platform = &p }
}
func withFS(fs FileOps) envOption { return func(c *testConfig) { c.fs = fs } }
func withCredReady() envOption    { return func(c *testConfig) { c.credReady = true } }
func withDocker(d *fakeDocker) envOption {
	return func(c *testConfig) { c.docker = d }
}
func withFacts(f *fakeFacts) envOption { return func(c *testConfig) { c.facts = f } }
func withEmptyBTRoot() envOption       { return func(c *testConfig) { c.btRootEmpty = true } }

func newTestEnv(t *testing.T, opts ...envOption) *testEnv {
	t.Helper()
	cfg := testConfig{}
	for _, o := range opts {
		o(&cfg)
	}
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := store.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	btRoot := filepath.Join(root, "wwwserver")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(btRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if cfg.btRootEmpty {
		// 模拟未发现宝塔痕迹：使用不存在目录。
		btRoot = filepath.Join(root, "absent-www")
	}
	platform := Platform{GOOS: "linux", Family: "apt", Systemd: true, Distro: "ubuntu"}
	if cfg.platform != nil {
		platform = *cfg.platform
	}
	e := &testEnv{
		t: t, db: db, store: storemig.New(db), dataDir: dataDir, btRoot: btRoot,
		clock:     time.Date(2026, 12, 25, 8, 0, 0, 0, time.UTC),
		platform:  platform,
		sysd:      newFakeSysd(),
		envs:      newFakeEnvRegistry(),
		sites:     &fakeSiteRegistry{},
		dbs:       &fakeDBRegistry{nextID: 12},
		crons:     &fakeCronImporter{},
		firewalls: &fakeFirewallImporter{},
		nodes:     &fakeNodeAdopter{},
		pkg:       &fakePackageGateway{candidate: "1.24.0"},
		switchOps: &fakeSwitchOps{},
		facts:     cfg.facts,
		crontab:   &fakeCrontab{text: ""},
		fwBackend: &fakeFirewallBackend{backend: FirewallNone},
		docker:    cfg.docker,
		credReady: cfg.credReady,
		fs:        OSFileOps{},
	}
	if cfg.fs != nil {
		e.fs = cfg.fs
	}
	if e.facts == nil {
		e.facts = &fakeFacts{snap: FactsSnapshot{Envs: map[string]EnvFact{}}}
	}
	spawn := func(f func()) { f() }
	if cfg.queueWorkers {
		spawn = func(f func()) {
			e.queuedMu.Lock()
			e.queued = append(e.queued, f)
			e.queuedMu.Unlock()
		}
	}
	var dockerReader DockerReader
	if e.docker != nil {
		dockerReader = e.docker
	}
	e.svc = New(e.store, Options{
		DataDir:          e.dataDir,
		BTRoot:           e.btRoot,
		Clock:            func() time.Time { return e.clock },
		Platform:         &e.platform,
		FS:               e.fs,
		Sysd:             e.sysd,
		EnvRegistry:      e.envs,
		Packages:         e.pkg,
		SiteRegistry:     e.sites,
		DBRegistry:       e.dbs,
		CronImporter:     e.crons,
		FirewallImporter: e.firewalls,
		NodeAdopter:      e.nodes,
		Facts:            e.facts,
		SwitchOps:        e.switchOps,
		Crontab:          e.crontab,
		FirewallBackend:  e.fwBackend,
		Docker:           dockerReader,
		CredentialProbe: func(ctx context.Context, engine, host string, port int, socket string) bool {
			return e.credReady
		},
		Spawn: spawn,
	})
	return e
}

func (e *testEnv) drainQueue() {
	e.queuedMu.Lock()
	fs := e.queued
	e.queued = nil
	e.queuedMu.Unlock()
	for _, f := range fs {
		f()
	}
}

func (e *testEnv) writeBT(rel, content string) string {
	e.t.Helper()
	p := filepath.Join(e.btRoot, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		e.t.Fatalf("mkdir %s: %v", p, err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		e.t.Fatalf("write %s: %v", p, err)
	}
	return p
}

func (e *testEnv) mkdirBT(rel string) string {
	e.t.Helper()
	p := filepath.Join(e.btRoot, filepath.FromSlash(rel))
	if err := os.MkdirAll(p, 0o755); err != nil {
		e.t.Fatalf("mkdir %s: %v", p, err)
	}
	return p
}

// seedPanelDB 创建宝塔面板数据库（default.db）并写入指定行。
func (e *testEnv) seedPanelDB(withFirewallDB bool) {
	e.t.Helper()
	dataDir := filepath.Join(e.btRoot, "panel", "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		e.t.Fatal(err)
	}
	dbPath := filepath.Join(dataDir, "default.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		e.t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	stmts := []string{
		`CREATE TABLE sites (id INTEGER, name TEXT, path TEXT, ps TEXT)`,
		`INSERT INTO sites VALUES (1, 'site.example.com', '/www/wwwroot/site.example.com', '测试站点')`,
		`CREATE TABLE crontab (id INTEGER, name TEXT, type TEXT, where_hour TEXT, where_minute TEXT, sBody TEXT)`,
		`INSERT INTO crontab VALUES (1, '每日备份', 'day', '2', '30', 'cd /www/server/panel && sh backup.sh')`,
		`CREATE TABLE nodejs (id INTEGER, name TEXT, project_dir TEXT, node_version TEXT, start_mode TEXT, pm2_process_name TEXT, port INTEGER, domains TEXT)`,
		`INSERT INTO nodejs VALUES (1, 'api', '/www/wwwroot/api', 'v18.12.0', 'start', 'api-pm2', 3000, 'api.example.com')`,
	}
	for _, q := range stmts {
		if _, err := db.Exec(q); err != nil {
			e.t.Fatalf("seed %q: %v", q, err)
		}
	}
	if withFirewallDB {
		fw, err := sql.Open("sqlite", filepath.Join(dataDir, "firewall.db"))
		if err != nil {
			e.t.Fatal(err)
		}
		defer func() { _ = fw.Close() }()
		for _, q := range []string{
			`CREATE TABLE firewall (id INTEGER, port TEXT, protocol TEXT, address TEXT, types TEXT)`,
			`INSERT INTO firewall VALUES (1, '8080', 'tcp', 'all', 'allow')`,
		} {
			if _, err := fw.Exec(q); err != nil {
				e.t.Fatalf("seed fw %q: %v", q, err)
			}
		}
	}
	if err := os.WriteFile(filepath.Join(dataDir, "version.pl"), []byte("8.0.5\n"), 0o644); err != nil {
		e.t.Fatal(err)
	}
}

// buildRichBT 构造完整宝塔布局（nginx 站点/证书 + mysql/redis/php/mongodb + node 项目 + cron + 防火墙）。
func (e *testEnv) buildRichBT() {
	e.writeBT("nginx/sbin/nginx", "#!/bin/sh\n")
	e.writeBT("nginx/conf/nginx.conf", "http {\n  include /www/server/panel/vhost/nginx/*.conf;\n}\n")
	e.writeBT("nginx/conf/version.pl", "1.24.0\n")
	e.writeBT("panel/vhost/nginx/site.example.com.conf", `server {
  listen 80;
  server_name site.example.com www.site.example.com;
  root /www/wwwroot/site.example.com;
  location /api/ { proxy_pass http://127.0.0.1:3000; }
}`+"\n")
	certBase := filepath.ToSlash(filepath.Join(e.btRoot, "panel", "vhost", "cert", "secure.example.com"))
	conf := "server {\n  listen 443 ssl;\n  server_name secure.example.com;\n  root /www/wwwroot/secure.example.com;\n  ssl_certificate " + certBase + "/fullchain.pem;\n  ssl_certificate_key " + certBase + "/privkey.pem;\n}\n"
	e.writeBT("panel/vhost/nginx/secure.example.com.conf", conf)
	e.writeBT("panel/vhost/cert/secure.example.com/fullchain.pem", "-----BEGIN CERTIFICATE-----\nnot-a-real-cert\n-----END CERTIFICATE-----\n")
	e.writeBT("panel/vhost/cert/secure.example.com/privkey.pem", "-----BEGIN PRIVATE KEY-----\nsecret\n-----END PRIVATE KEY-----\n")
	e.writeBT("mysql/bin/mysqld", "#!/bin/sh\n")
	e.writeBT("mysql/my.cnf", "[mysqld]\nport = 3306\nbind-address = 127.0.0.1\ndatadir = /www/server/data\n")
	e.writeBT("redis/redis.conf", "port 6379\nbind 127.0.0.1\ndir /www/server/redis/data\n")
	e.writeBT("redis/src/redis-server", "#!/bin/sh")
	e.writeBT("php/74/sbin/php-fpm", "#!/bin/sh\n")
	e.writeBT("php/74/etc/php-fpm.conf", "[global]\n")
	e.writeBT("mongodb/bin/mongod", "#!/bin/sh\n")
	e.writeBT("mongodb/mongodb.conf", "port: 27017\nbindIp: 127.0.0.1\ndbPath: /www/server/mongodb/data\n")
	e.writeBT("panel/data/version.pl", "8.0.5\n")
	e.seedPanelDB(true)
}

// ---- fakes ----

func wantMigErr(t *testing.T, err error, symbol string) *errcode.Error {
	t.Helper()
	var ec *errcode.Error
	if !errors.As(err, &ec) || ec.Symbol() != symbol {
		t.Fatalf("err = %v, want %s", err, symbol)
	}
	return ec
}

func mustOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func ctxBG() context.Context { return context.Background() }

type fakeSysd struct {
	mu        sync.Mutex
	units     map[string]*sysd.UnitDetail
	calls     []string
	failStart bool
	failStop  bool
	failEn    bool
	failDis   bool
}

func newFakeSysd() *fakeSysd {
	return &fakeSysd{units: map[string]*sysd.UnitDetail{
		"bt": {Name: "bt", ActiveState: "inactive", EnabledState: "disabled", LoadState: "loaded"},
	}}
}

func (f *fakeSysd) setUnit(name, active, enabled string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.units[name] = &sysd.UnitDetail{Name: name, ActiveState: active, EnabledState: enabled, LoadState: "loaded"}
}

func (f *fakeSysd) GetUnit(ctx context.Context, name string) (sysd.UnitDetail, error) {
	_ = ctx
	f.mu.Lock()
	defer f.mu.Unlock()
	if u, ok := f.units[name]; ok {
		return *u, nil
	}
	return sysd.UnitDetail{Name: name, LoadState: "not-found", ActiveState: "inactive"}, nil
}

func (f *fakeSysd) record(s string) {
	f.mu.Lock()
	f.calls = append(f.calls, s)
	f.mu.Unlock()
}

func (f *fakeSysd) setActive(name, state string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if u, ok := f.units[name]; ok {
		u.ActiveState = state
	}
}

func (f *fakeSysd) setEnabled(name, state string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if u, ok := f.units[name]; ok {
		u.EnabledState = state
	}
}

func (f *fakeSysd) StartUnit(ctx context.Context, name string) (sysd.JobResult, error) {
	_ = ctx
	f.record("start:" + name)
	if f.failStart {
		return sysd.JobResult{}, errors.New("start failed")
	}
	f.setActive(name, "active")
	return sysd.JobResult{Succeeded: true, ActiveState: "active"}, nil
}

func (f *fakeSysd) StopUnit(ctx context.Context, name string) (sysd.JobResult, error) {
	_ = ctx
	f.record("stop:" + name)
	if f.failStop {
		return sysd.JobResult{}, errors.New("stop failed")
	}
	f.setActive(name, "inactive")
	return sysd.JobResult{Succeeded: true, ActiveState: "inactive"}, nil
}

func (f *fakeSysd) RestartUnit(ctx context.Context, name string) (sysd.JobResult, error) {
	_ = ctx
	f.record("restart:" + name)
	return sysd.JobResult{Succeeded: true, ActiveState: "active"}, nil
}

func (f *fakeSysd) EnableUnit(ctx context.Context, name string) error {
	_ = ctx
	f.record("enable:" + name)
	if f.failEn {
		return errors.New("enable failed")
	}
	f.setEnabled(name, "enabled")
	return nil
}

func (f *fakeSysd) DisableUnit(ctx context.Context, name string) error {
	_ = ctx
	f.record("disable:" + name)
	if f.failDis {
		return errors.New("disable failed")
	}
	f.setEnabled(name, "disabled")
	return nil
}

type fakeEnvRegistry struct {
	mu        sync.Mutex
	envs      []ExternalEnv
	regErr    error
	removeErr error
	listErr   error
	removes   []string
}

func newFakeEnvRegistry() *fakeEnvRegistry { return &fakeEnvRegistry{} }

func (f *fakeEnvRegistry) RegisterExternalEnv(ctx context.Context, env ExternalEnv) error {
	_ = ctx
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.regErr != nil {
		return f.regErr
	}
	for i := range f.envs {
		if f.envs[i].EnvType == env.EnvType && f.envs[i].InstallRoot == env.InstallRoot {
			f.envs[i] = env
			return nil
		}
	}
	f.envs = append(f.envs, env)
	return nil
}

func (f *fakeEnvRegistry) RemoveExternalEnvRegistration(ctx context.Context, envType, installRoot string) error {
	_ = ctx
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.removeErr != nil {
		return f.removeErr
	}
	f.removes = append(f.removes, envType+"|"+installRoot)
	out := f.envs[:0]
	for _, e := range f.envs {
		if e.EnvType == envType && e.InstallRoot == installRoot {
			continue
		}
		out = append(out, e)
	}
	f.envs = out
	return nil
}

func (f *fakeEnvRegistry) ListExternalEnvs(ctx context.Context) ([]ExternalEnv, error) {
	_ = ctx
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.listErr != nil {
		return nil, f.listErr
	}
	out := make([]ExternalEnv, len(f.envs))
	copy(out, f.envs)
	return out, nil
}

type fakeSiteRegistry struct {
	registers []NginxAdoptionSource
	removes   []string
	regErr    error
	removeErr error
}

func (f *fakeSiteRegistry) RegisterNginxAdoptionSource(ctx context.Context, src NginxAdoptionSource) error {
	_ = ctx
	f.registers = append(f.registers, src)
	return f.regErr
}

func (f *fakeSiteRegistry) RemoveNginxAdoptionSource(ctx context.Context, confRoot string) error {
	_ = ctx
	f.removes = append(f.removes, confRoot)
	return f.removeErr
}

type fakeDBRegistry struct {
	regs      []ExternalInstanceRegistration
	removes   []string
	regErr    error
	removeErr error
	status    string
	nextID    int64
}

func (f *fakeDBRegistry) RegisterExternalInstance(ctx context.Context, reg ExternalInstanceRegistration) (InstanceRegistrationResult, error) {
	_ = ctx
	f.regs = append(f.regs, reg)
	if f.regErr != nil {
		return InstanceRegistrationResult{}, f.regErr
	}
	status := f.status
	if status == "" {
		status = InstanceRegistered
	}
	f.nextID++
	return InstanceRegistrationResult{Status: status, InstanceID: f.nextID}, nil
}

func (f *fakeDBRegistry) RemoveExternalInstanceRegistration(ctx context.Context, engine, identityKey string) error {
	_ = ctx
	f.removes = append(f.removes, engine+"|"+identityKey)
	return f.removeErr
}

type fakeCronImporter struct {
	imports   [][]BtCronImport
	removes   []string
	importErr error
	removeErr error
	results   []CronImportResult
}

func (f *fakeCronImporter) ImportBtCronJobs(ctx context.Context, jobs []BtCronImport) ([]CronImportResult, error) {
	_ = ctx
	f.imports = append(f.imports, jobs)
	if f.importErr != nil {
		return nil, f.importErr
	}
	if f.results != nil {
		return f.results, nil
	}
	out := make([]CronImportResult, 0, len(jobs))
	for _, j := range jobs {
		out = append(out, CronImportResult{ItemID: j.Signature, Result: ResultSucceeded, TaskSignature: j.Signature})
	}
	return out, nil
}

func (f *fakeCronImporter) RemoveImportedCronJob(ctx context.Context, signature string) error {
	_ = ctx
	f.removes = append(f.removes, signature)
	return f.removeErr
}

type fakeFirewallImporter struct {
	imports   [][]BtFirewallRule
	removes   [][]FirewallRuleRef
	importErr error
	removeErr error
	results   []FirewallRuleImportResult
}

func (f *fakeFirewallImporter) ImportBtFirewallRules(ctx context.Context, rules []BtFirewallRule) ([]FirewallRuleImportResult, error) {
	_ = ctx
	f.imports = append(f.imports, rules)
	if f.importErr != nil {
		return nil, f.importErr
	}
	if f.results != nil {
		return f.results, nil
	}
	out := make([]FirewallRuleImportResult, 0, len(rules))
	for _, r := range rules {
		out = append(out, FirewallRuleImportResult{PortRange: r.PortRange, Protocol: r.Protocol, Source: r.Source, Result: ResultSucceeded})
	}
	return out, nil
}

func (f *fakeFirewallImporter) RemoveImportedFirewallRules(ctx context.Context, refs []FirewallRuleRef) error {
	_ = ctx
	f.removes = append(f.removes, refs)
	return f.removeErr
}

type fakeNodeAdopter struct {
	adopted    []BtNodeProject
	released   []string
	adoptErr   error
	releaseErr error
	result     NodeProjectAdoptionResult
}

func (f *fakeNodeAdopter) AdoptNodeProject(ctx context.Context, p BtNodeProject) (NodeProjectAdoptionResult, error) {
	_ = ctx
	f.adopted = append(f.adopted, p)
	if f.adoptErr != nil {
		return NodeProjectAdoptionResult{}, f.adoptErr
	}
	if f.result.Status != "" {
		return f.result, nil
	}
	return NodeProjectAdoptionResult{Status: "adopted"}, nil
}

func (f *fakeNodeAdopter) ReleaseNodeProjectAdoption(ctx context.Context, name string) error {
	_ = ctx
	f.released = append(f.released, name)
	return f.releaseErr
}

type fakePackageGateway struct {
	candidate    string
	candidateErr error
	installErr   error
	uninstallErr error
	installs     []string
	uninstalls   []string
	installOpts  []StandardInstallOptions
}

func (f *fakePackageGateway) CandidateVersion(ctx context.Context, envType string) (string, error) {
	_ = ctx
	_ = envType
	if f.candidateErr != nil {
		return "", f.candidateErr
	}
	return f.candidate, nil
}

func (f *fakePackageGateway) InstallStandardEnv(ctx context.Context, envType string, opts StandardInstallOptions) error {
	_ = ctx
	f.installs = append(f.installs, envType)
	f.installOpts = append(f.installOpts, opts)
	return f.installErr
}

func (f *fakePackageGateway) UninstallStandardEnv(ctx context.Context, envType string) error {
	_ = ctx
	f.uninstalls = append(f.uninstalls, envType)
	return f.uninstallErr
}

type fakeSwitchOps struct {
	mapErr            error
	verifyErr         error
	verifyRollbackErr error
	mapCalls          []string
	verifyCalls       []string
	rollbackCalls     []string
}

func (f *fakeSwitchOps) MapConfig(ctx context.Context, service, installRoot, backupDir string) (string, error) {
	_ = ctx
	f.mapCalls = append(f.mapCalls, service+"|"+installRoot+"|"+backupDir)
	if f.mapErr != nil {
		return "", f.mapErr
	}
	return "映射完成", nil
}

func (f *fakeSwitchOps) VerifyStandard(ctx context.Context, service string) (string, error) {
	_ = ctx
	f.verifyCalls = append(f.verifyCalls, service)
	if f.verifyErr != nil {
		return "", f.verifyErr
	}
	return "标准版运行中", nil
}

func (f *fakeSwitchOps) VerifyRollback(ctx context.Context, service, serviceUnit string) (string, error) {
	_ = ctx
	f.rollbackCalls = append(f.rollbackCalls, service+"|"+serviceUnit)
	if f.verifyRollbackErr != nil {
		return "", f.verifyRollbackErr
	}
	return "宝塔版运行中", nil
}

type fakeFacts struct {
	snap FactsSnapshot
	err  error
}

func (f *fakeFacts) Load(ctx context.Context) (FactsSnapshot, error) {
	_ = ctx
	if f.err != nil {
		return FactsSnapshot{}, f.err
	}
	return f.snap, nil
}

type fakeCrontab struct {
	text string
	err  error
}

func (f *fakeCrontab) Read(ctx context.Context) (string, error) {
	_ = ctx
	return f.text, f.err
}

type fakeFirewallBackend struct {
	backend string
	err     error
}

func (f *fakeFirewallBackend) Backend(ctx context.Context) (string, error) {
	_ = ctx
	if f.err != nil {
		return FirewallNone, f.err
	}
	return f.backend, nil
}

type fakeDocker struct {
	containers []DockerContainerFact
	compose    []ComposeProjectFact
	err        error
}

func (f *fakeDocker) Containers(ctx context.Context) ([]DockerContainerFact, error) {
	_ = ctx
	if f.err != nil {
		return nil, f.err
	}
	return f.containers, nil
}

func (f *fakeDocker) ComposeProjects(ctx context.Context) ([]ComposeProjectFact, error) {
	_ = ctx
	if f.err != nil {
		return nil, f.err
	}
	return f.compose, nil
}

// failFS 在 OSFileOps 上注入指定路径操作失败（用于备份/移动失败分支测试）。
type failFS struct {
	OSFileOps
	failMkdirContain  string
	failRenameContain string
	failWriteContain  string
	failOpenContain   string
}

func (f failFS) Open(path string) (*os.File, error) {
	if f.failOpenContain != "" && strings.Contains(path, f.failOpenContain) {
		return nil, fmt.Errorf("injected open failure: %s", path)
	}
	return f.OSFileOps.Open(path)
}

func (f failFS) MkdirAll(path string, perm os.FileMode) error {
	if f.failMkdirContain != "" && strings.Contains(path, f.failMkdirContain) {
		return fmt.Errorf("injected mkdir failure: %s", path)
	}
	return f.OSFileOps.MkdirAll(path, perm)
}

func (f failFS) Rename(oldpath, newpath string) error {
	if f.failRenameContain != "" && strings.Contains(oldpath, f.failRenameContain) {
		return fmt.Errorf("injected rename failure: %s", oldpath)
	}
	return f.OSFileOps.Rename(oldpath, newpath)
}

func (f failFS) WriteFile(path string, data []byte, perm os.FileMode) error {
	if f.failWriteContain != "" && strings.Contains(path, f.failWriteContain) {
		return fmt.Errorf("injected write failure: %s", path)
	}
	return f.OSFileOps.WriteFile(path, data, perm)
}

// auditList 读取最近审计（按 id 升序便于断言）。
func (e *testEnv) auditList() []storeauth.AuditRecord {
	e.t.Helper()
	recs, _, err := storeauth.New(e.db).Audit().Search(ctxBG(), storeauth.AuditCondition{}, 0, 1000)
	if err != nil {
		e.t.Fatalf("query audit: %v", err)
	}
	// Search 为倒序；反转为时间顺序。
	for i, j := 0, len(recs)-1; i < j; i, j = i+1, j-1 {
		recs[i], recs[j] = recs[j], recs[i]
	}
	return recs
}

func (e *testEnv) findAudit(action string) []storeauth.AuditRecord {
	var out []storeauth.AuditRecord
	for _, r := range e.auditList() {
		if r.Action == action {
			out = append(out, r)
		}
	}
	return out
}

// createFinishedTask 直接插入并终态化一条任务（为快照裁剪测试准备旧批次）。
func (e *testEnv) createFinishedTask(action string, created time.Time) int64 {
	e.t.Helper()
	ctx := ctxBG()
	repo := e.store.Task()
	id, err := repo.Create(ctx, storemig.Task{Action: action, RequestedBy: "fixture", CreatedAt: created})
	if err != nil {
		e.t.Fatalf("fixture create task: %v", err)
	}
	if err := repo.MarkRunning(ctx, id, created); err != nil {
		e.t.Fatalf("fixture mark running: %v", err)
	}
	if err := repo.Finish(ctx, id, storemig.FinishPayload{Status: StatusSucceeded, FinishedAt: created}); err != nil {
		e.t.Fatalf("fixture finish: %v", err)
	}
	return id
}

// previewItem 在预览清单中按 kind/name 查找 item。
func (e *testEnv) previewItem(pv *PreviewListData, kind, name string) *MigrationItem {
	for i := range pv.Items {
		if pv.Items[i].Kind == kind && (name == "" || pv.Items[i].Name == name) {
			return &pv.Items[i]
		}
	}
	return nil
}
