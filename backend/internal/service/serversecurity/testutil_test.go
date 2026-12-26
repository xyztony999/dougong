package serversecurity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/journalx"
	"github.com/dougong/dougong/backend/internal/adapter/netlisten"
	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	"github.com/dougong/dougong/backend/internal/service/audit"
	storesec "github.com/dougong/dougong/backend/internal/store/serversecurity"
)

// testutil_test.go 提供与 OS 无关的测试替身（memFS / fakeRunner / fakeSysd /
// fakeFirewall / fakePkg / fakeJournal / fakeAudit / 可推进时钟），使测试在
// Windows/Linux 上均零实况依赖。

type journalxEntry = journalx.Entry

func jsonRaw(s string) json.RawMessage { return json.RawMessage(s) }

func strPtr(s string) *string { return &s }

// ---------- memFS ----------

type memFile struct {
	data          []byte
	mode          fs.FileMode
	uid           int
	gid           int
	hasOwner      bool
	isDir         bool
	symlinkTarget string
}

type memFS struct {
	mu    sync.Mutex
	files map[string]*memFile
}

func newMemFS() *memFS { return &memFS{files: make(map[string]*memFile)} }

func memClean(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return path.Clean(p)
}

func (m *memFS) putFile(p string, data []byte, mode fs.FileMode, uid, gid int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p = memClean(p)
	// 确保父目录存在（默认 0755 root:root）。
	dir := path.Dir(p)
	for d := dir; d != "/" && d != "."; d = path.Dir(d) {
		if _, ok := m.files[d]; !ok {
			m.files[d] = &memFile{mode: 0o755, uid: 0, gid: 0, hasOwner: true, isDir: true}
		}
	}
	m.files[p] = &memFile{data: append([]byte{}, data...), mode: mode, uid: uid, gid: gid, hasOwner: true}
}

func (m *memFS) putDir(p string, mode fs.FileMode, uid, gid int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p = memClean(p)
	for d := p; d != "/" && d != "."; d = path.Dir(d) {
		if _, ok := m.files[d]; !ok {
			m.files[d] = &memFile{mode: 0o755, uid: 0, gid: 0, hasOwner: true, isDir: true}
		}
	}
	m.files[p] = &memFile{mode: mode, uid: uid, gid: gid, hasOwner: true, isDir: true}
}

func (m *memFS) putSymlink(p, target string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p = memClean(p)
	m.files[p] = &memFile{mode: fs.ModeSymlink | 0o777, symlinkTarget: target}
}

func (m *memFS) setOwner(p string, uid, gid int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if f, ok := m.files[memClean(p)]; ok {
		f.uid, f.gid, f.hasOwner = uid, gid, true
	}
}

func (m *memFS) content(p string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.files[memClean(p)]
	if !ok || f.isDir {
		return "", false
	}
	return string(f.data), true
}

func (m *memFS) metaOf(p string) (*memFile, bool) {
	p = memClean(p)
	f, ok := m.files[p]
	return f, ok
}

func (m *memFS) resolveLocked(p string) (string, error) {
	p = memClean(p)
	for i := 0; i < 8; i++ {
		f, ok := m.files[p]
		if !ok {
			return "", fmt.Errorf("memfs: %w: %s", fs.ErrNotExist, p)
		}
		if f.symlinkTarget == "" {
			return p, nil
		}
		if strings.HasPrefix(f.symlinkTarget, "/") {
			p = memClean(f.symlinkTarget)
		} else {
			p = memClean(path.Join(path.Dir(p), f.symlinkTarget))
		}
	}
	return "", fmt.Errorf("memfs: too many symlinks: %s", p)
}

func (m *memFS) ReadFile(p string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rp, err := m.resolveLocked(p)
	if err != nil {
		return nil, err
	}
	f := m.files[rp]
	if f.isDir {
		return nil, fmt.Errorf("memfs: is a directory: %s", p)
	}
	return append([]byte{}, f.data...), nil
}

func (m *memFS) ReadFileTail(p string, maxBytes int64) ([]byte, error) {
	data, err := m.ReadFile(p)
	if err != nil {
		return nil, err
	}
	if maxBytes > 0 && int64(len(data)) > maxBytes {
		data = data[int64(len(data))-maxBytes:]
	}
	return data, nil
}

func metaFromMem(f *memFile) FileMeta {
	return FileMeta{
		Mode: f.mode, Size: int64(len(f.data)), IsDir: f.isDir,
		IsRegular: !f.isDir && f.symlinkTarget == "", IsSymlink: f.symlinkTarget != "",
		OwnerUID: f.uid, OwnerGID: f.gid, HasOwner: f.hasOwner,
	}
}

func (m *memFS) Stat(p string) (FileMeta, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rp, err := m.resolveLocked(p)
	if err != nil {
		return FileMeta{}, err
	}
	return metaFromMem(m.files[rp]), nil
}

func (m *memFS) Lstat(p string) (FileMeta, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.metaOf(p)
	if !ok {
		return FileMeta{}, fmt.Errorf("memfs: %w: %s", fs.ErrNotExist, p)
	}
	return metaFromMem(f), nil
}

func (m *memFS) ReadDir(p string) ([]DirEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p = memClean(p)
	f, ok := m.files[p]
	if !ok {
		return nil, fmt.Errorf("memfs: %w: %s", fs.ErrNotExist, p)
	}
	if !f.isDir {
		return nil, fmt.Errorf("memfs: not a directory: %s", p)
	}
	seen := map[string]bool{}
	names := make([]string, 0)
	for k := range m.files {
		if k == p {
			continue
		}
		if path.Dir(k) == p {
			n := path.Base(k)
			if !seen[n] {
				seen[n] = true
				names = append(names, n)
			}
		}
	}
	sort.Strings(names)
	out := make([]DirEntry, 0, len(names))
	for _, n := range names {
		child := m.files[path.Join(p, n)]
		out = append(out, DirEntry{
			Name: n, IsDir: child.isDir,
			IsRegular: child.symlinkTarget == "" && !child.isDir,
			IsSymlink: child.symlinkTarget != "",
		})
	}
	return out, nil
}

func (m *memFS) WriteFile(p string, data []byte, perm fs.FileMode) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	p = memClean(p)
	f, ok := m.files[p]
	if !ok {
		uid, gid := 0, 0
		m.files[p] = &memFile{data: append([]byte{}, data...), mode: perm, uid: uid, gid: gid, hasOwner: true}
		return nil
	}
	if f.isDir {
		return fmt.Errorf("memfs: is a directory: %s", p)
	}
	f.data = append([]byte{}, data...)
	f.mode = perm
	return nil
}

func (m *memFS) WriteFileAtomic(p string, data []byte, perm fs.FileMode) error {
	return m.WriteFile(p, data, perm)
}

func (m *memFS) MkdirAll(p string, perm fs.FileMode) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	p = memClean(p)
	for d := p; d != "/" && d != "."; d = path.Dir(d) {
		if f, ok := m.files[d]; ok {
			if !f.isDir {
				return fmt.Errorf("memfs: not a directory: %s", d)
			}
			if d == p {
				f.mode = perm
			}
			continue
		}
		m.files[d] = &memFile{mode: perm, uid: 0, gid: 0, hasOwner: true, isDir: true}
	}
	return nil
}

func (m *memFS) Chmod(p string, mode fs.FileMode) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.metaOf(p)
	if !ok {
		return fmt.Errorf("memfs: %w: %s", fs.ErrNotExist, p)
	}
	f.mode = mode
	return nil
}

func (m *memFS) Chown(p string, uid, gid int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.metaOf(p)
	if !ok {
		return fmt.Errorf("memfs: %w: %s", fs.ErrNotExist, p)
	}
	f.uid, f.gid, f.hasOwner = uid, gid, true
	return nil
}

func (m *memFS) Remove(p string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	p = memClean(p)
	if _, ok := m.files[p]; !ok {
		return fmt.Errorf("memfs: %w: %s", fs.ErrNotExist, p)
	}
	delete(m.files, p)
	return nil
}

func (m *memFS) RemoveAll(p string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	p = memClean(p)
	for k := range m.files {
		if k == p || strings.HasPrefix(k, p+"/") {
			delete(m.files, k)
		}
	}
	return nil
}

func (m *memFS) Rename(oldpath, newpath string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	oldC, newC := memClean(oldpath), memClean(newpath)
	f, ok := m.files[oldC]
	if !ok {
		return fmt.Errorf("memfs: %w: %s", fs.ErrNotExist, oldpath)
	}
	delete(m.files, oldC)
	m.files[newC] = f
	return nil
}

func (m *memFS) EvalSymlinks(p string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.resolveLocked(p)
}

func (m *memFS) WritableDir(p string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.metaOf(p)
	if !ok || !f.isDir {
		return false
	}
	return f.mode.Perm()&0o200 != 0
}

// ---------- fakeRunner ----------

type cmdCall struct {
	Name  string
	Args  []string
	Env   map[string]string
	Stdin string
}

type cmdResp struct {
	out string
	err error
}

type fakeRunner struct {
	mu      sync.Mutex
	calls   []cmdCall
	missing map[string]bool
	outputs map[string]cmdResp
	runFn   func(name string, args []string) (string, error)
	stdinFn func(name string, args []string, stdin string) (string, error)
}

func newFakeRunner() *fakeRunner {
	return &fakeRunner{missing: map[string]bool{}, outputs: map[string]cmdResp{}}
}

func cmdKey(name string, args []string) string {
	if len(args) == 0 {
		return name
	}
	return name + " " + strings.Join(args, " ")
}

func (r *fakeRunner) set(key string, out string, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.outputs[key] = cmdResp{out: out, err: err}
}

func (r *fakeRunner) setMissing(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.missing[name] = true
}

func (r *fakeRunner) setPresent(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.missing, name)
}

func (r *fakeRunner) Run(ctx context.Context, env map[string]string, name string, args ...string) (string, error) {
	r.mu.Lock()
	r.calls = append(r.calls, cmdCall{Name: name, Args: append([]string{}, args...), Env: env})
	r.mu.Unlock()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if resp, ok := r.outputs[cmdKey(name, args)]; ok {
		return resp.out, resp.err
	}
	if r.runFn != nil {
		return r.runFn(name, args)
	}
	return "", fmt.Errorf("unexpected command: %s", cmdKey(name, args))
}

func (r *fakeRunner) RunStdin(ctx context.Context, env map[string]string, name string, args []string, stdin string) (string, error) {
	r.mu.Lock()
	r.calls = append(r.calls, cmdCall{Name: name, Args: append([]string{}, args...), Env: env, Stdin: stdin})
	r.mu.Unlock()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if r.stdinFn != nil {
		return r.stdinFn(name, args, stdin)
	}
	if resp, ok := r.outputs[cmdKey(name, args)]; ok {
		return resp.out, resp.err
	}
	return "", fmt.Errorf("unexpected stdin command: %s", cmdKey(name, args))
}

func (r *fakeRunner) LookPath(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.missing[name] {
		return fmt.Errorf("not found: %s", name)
	}
	return nil
}

func (r *fakeRunner) callNames() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.calls))
	for _, c := range r.calls {
		out = append(out, c.Name)
	}
	return out
}

func (r *fakeRunner) findCall(name string) (cmdCall, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, c := range r.calls {
		if c.Name == name {
			return c, true
		}
	}
	return cmdCall{}, false
}

// ---------- fakeSysd ----------

type fakeSysd struct {
	mu         sync.Mutex
	units      map[string]sysd.UnitDetail
	unitErr    map[string]error
	reloadErr  error
	reloadFail bool
	restartErr error
	startErr   error
	stopErr    error
	enableErr  error
	disableErr error
	calls      []string
}

func newFakeSysd() *fakeSysd {
	return &fakeSysd{units: map[string]sysd.UnitDetail{}, unitErr: map[string]error{}}
}

func (f *fakeSysd) setUnit(name string, active, sub, enabled string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.units[name] = sysd.UnitDetail{Name: name, ActiveState: active, SubState: sub, EnabledState: enabled}
}

func (f *fakeSysd) GetUnit(ctx context.Context, name string) (sysd.UnitDetail, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.unitErr[name]; err != nil {
		return sysd.UnitDetail{}, err
	}
	if u, ok := f.units[name]; ok {
		return u, nil
	}
	return sysd.UnitDetail{}, sysd.ErrUnitNotFound
}

func (f *fakeSysd) record(name string) { f.calls = append(f.calls, name) }

func (f *fakeSysd) StartUnit(ctx context.Context, name string) (sysd.JobResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("StartUnit " + name)
	if f.startErr != nil {
		return sysd.JobResult{}, f.startErr
	}
	f.setUnitLocked(name, "active", "running", "enabled")
	return sysd.JobResult{Succeeded: true, Reason: "done", ActiveState: "active", SubState: "running"}, nil
}

func (f *fakeSysd) setUnitLocked(name, active, sub, enabled string) {
	prev := f.units[name]
	if enabled == "" {
		enabled = prev.EnabledState
	}
	f.units[name] = sysd.UnitDetail{Name: name, ActiveState: active, SubState: sub, EnabledState: enabled}
}

func (f *fakeSysd) StopUnit(ctx context.Context, name string) (sysd.JobResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("StopUnit " + name)
	if f.stopErr != nil {
		return sysd.JobResult{}, f.stopErr
	}
	f.setUnitLocked(name, "inactive", "dead", "")
	return sysd.JobResult{Succeeded: true, Reason: "done", ActiveState: "inactive", SubState: "dead"}, nil
}

func (f *fakeSysd) RestartUnit(ctx context.Context, name string) (sysd.JobResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("RestartUnit " + name)
	if f.restartErr != nil {
		return sysd.JobResult{}, f.restartErr
	}
	f.setUnitLocked(name, "active", "running", "")
	return sysd.JobResult{Succeeded: true, Reason: "done", ActiveState: "active", SubState: "running"}, nil
}

func (f *fakeSysd) ReloadUnit(ctx context.Context, name string) (sysd.JobResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("ReloadUnit " + name)
	if f.reloadErr != nil {
		return sysd.JobResult{}, f.reloadErr
	}
	if f.reloadFail {
		return sysd.JobResult{Succeeded: false, Reason: "failed"}, nil
	}
	return sysd.JobResult{Succeeded: true, Reason: "done", ActiveState: "active", SubState: "running"}, nil
}

func (f *fakeSysd) EnableUnit(ctx context.Context, name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("EnableUnit " + name)
	if f.enableErr != nil {
		return f.enableErr
	}
	f.setUnitLocked(name, "", "", "enabled")
	return nil
}

func (f *fakeSysd) DisableUnit(ctx context.Context, name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("DisableUnit " + name)
	if f.disableErr != nil {
		return f.disableErr
	}
	f.setUnitLocked(name, "", "", "disabled")
	return nil
}

func (f *fakeSysd) hasCall(want string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.calls {
		if c == want {
			return true
		}
	}
	return false
}

// ---------- fakeFirewall ----------

type fakeFirewall struct {
	allow      map[string]bool
	allowErr   error
	comparison FirewallPortComparison
	compareErr error
}

func newFakeFirewall() *fakeFirewall {
	return &fakeFirewall{allow: map[string]bool{}, comparison: FirewallPortComparison{Items: []PortComparisonItem{}}}
}

func (f *fakeFirewall) PortAllowStatus(ctx context.Context, checks []AllowancePortCheck) ([]AllowancePortResult, error) {
	if f.allowErr != nil {
		return nil, f.allowErr
	}
	out := make([]AllowancePortResult, 0, len(checks))
	for _, c := range checks {
		key := fmt.Sprintf("%d/%s", c.Port, c.Protocol)
		out = append(out, AllowancePortResult{
			Port: c.Port, Protocol: c.Protocol, Allowed: f.allow[key], Backend: "ufw",
		})
	}
	return out, nil
}

func (f *fakeFirewall) ListenPortComparison(ctx context.Context) (FirewallPortComparison, error) {
	if f.compareErr != nil {
		return FirewallPortComparison{}, f.compareErr
	}
	return f.comparison, nil
}

// ---------- fakePkg ----------

type fakePkg struct {
	mu           sync.Mutex
	channel      SystemChannelInfo
	upgradable   []UpgradablePackage
	listErr      error
	refreshErr   error
	installFn    func(ctx context.Context, names []string, onOutput func(string)) (SystemInstallResult, error)
	installCalls [][]string
}

func newFakePkg(family string) *fakePkg {
	return &fakePkg{channel: SystemChannelInfo{Family: family, Available: true}}
}

func (f *fakePkg) DetectSystemChannel() SystemChannelInfo { return f.channel }

func (f *fakePkg) RefreshIndex(ctx context.Context) error { return f.refreshErr }

func (f *fakePkg) ListUpgradable(ctx context.Context) ([]UpgradablePackage, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.upgradable, nil
}

func (f *fakePkg) InstallSystemPackages(ctx context.Context, names []string, onOutput func(string)) (SystemInstallResult, error) {
	f.mu.Lock()
	f.installCalls = append(f.installCalls, append([]string{}, names...))
	f.mu.Unlock()
	if f.installFn != nil {
		return f.installFn(ctx, names, onOutput)
	}
	out := SystemInstallResult{Packages: make([]SystemPackageResult, 0, len(names))}
	for _, n := range names {
		out.Packages = append(out.Packages, SystemPackageResult{Name: n, Result: "succeeded"})
	}
	return out, nil
}

func (f *fakePkg) QueryInstalled(ctx context.Context, pkgName string) (bool, string, error) {
	return false, "", nil
}

// ---------- fakeJournal ----------

type fakeJournal struct {
	entries []journalx.Entry
	err     error
}

func (f *fakeJournal) Read(ctx context.Context, unit, afterCursor string, limit int) ([]journalx.Entry, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.entries, nil
}

// ---------- fakeListeners ----------

type fakeListeners struct{ ports []netlisten.ListenPort }

func (f *fakeListeners) List(ctx context.Context) ([]netlisten.ListenPort, error) {
	return f.ports, nil
}

func withListeners(l ListenPortSource) envOpt {
	return func(o *Options, e *testEnv) { o.Listeners = l }
}

// ---------- fakeAudit ----------

type fakeAudit struct {
	mu      sync.Mutex
	entries []audit.Entry
}

func (f *fakeAudit) Record(ctx context.Context, e audit.Entry) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.entries = append(f.entries, e)
	return nil
}

func (f *fakeAudit) all() []audit.Entry {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]audit.Entry(nil), f.entries...)
}

func (f *fakeAudit) find(action string) (audit.Entry, bool) {
	for _, e := range f.all() {
		if e.Action == action {
			return e, true
		}
	}
	return audit.Entry{}, false
}

func (f *fakeAudit) count() int { return len(f.all()) }

// ---------- fakeClock ----------

type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{t: time.Date(2026, 12, 26, 8, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

// ---------- 测试环境 ----------

type testEnv struct {
	fs      *memFS
	runner  *fakeRunner
	sysd    *fakeSysd
	fw      *fakeFirewall
	pkg     *fakePkg
	journal *fakeJournal
	audit   *fakeAudit
	clock   *fakeClock
	svc     *Service
}

type envOpt func(*Options, *testEnv)

func withPkg(p *fakePkg) envOpt {
	return func(o *Options, e *testEnv) { e.pkg = p; o.Packages = p }
}

func withFirewall(f *fakeFirewall) envOpt {
	return func(o *Options, e *testEnv) { e.fw = f; o.Firewall = f }
}

func withJournal(j *fakeJournal) envOpt {
	return func(o *Options, e *testEnv) { e.journal = j; o.Journal = j }
}

func withSeedFS(fn func(*memFS)) envOpt {
	return func(o *Options, e *testEnv) { fn(e.fs) }
}

func withSpawn(fn func(func())) envOpt {
	return func(o *Options, e *testEnv) { o.Spawn = fn }
}

func newTestEnv(t *testing.T, opts ...envOpt) *testEnv {
	t.Helper()
	return buildTestEnv(t, nil, opts...)
}

func buildTestEnv(t *testing.T, store *storesec.Store, opts ...envOpt) *testEnv {
	t.Helper()
	e := &testEnv{
		fs:      newMemFS(),
		runner:  newFakeRunner(),
		sysd:    newFakeSysd(),
		fw:      newFakeFirewall(),
		pkg:     newFakePkg("apt"),
		journal: &fakeJournal{},
		audit:   &fakeAudit{},
		clock:   newFakeClock(),
	}
	seedBaseSystem(e.fs)
	o := Options{
		Audit: e.audit, Sysd: e.sysd, Journal: e.journal, Firewall: e.fw, Packages: e.pkg,
		Runner: e.runner, FS: e.fs, PanelPort: 8443, DataDir: "/data",
		Clock: e.clock.Now, Platform: &Platform{Supported: true},
	}
	for _, opt := range opts {
		opt(&o, e)
	}
	e.svc = New(store, o)
	return e
}

// seedBaseSystem 写入测试用系统账号文件与默认 sshd 配置。
func seedBaseSystem(m *memFS) {
	m.putFile(passwdFile, []byte(
		"root:x:0:0:root:/root:/bin/bash\n"+
			"sshd:x:105:65534::/run/sshd:/usr/sbin/nologin\n"+
			"alice:x:1001:1001:Alice:/home/alice:/bin/bash\n"+
			"bob:x:1002:1002:Bob:/home/bob:/bin/bash\n"+
			"nobody:x:65534:65534:nobody:/nonexistent:/usr/sbin/nologin\n"), 0o644, 0, 0)
	m.putFile(groupFile, []byte(
		"root:x:0:\n"+
			"sudo:x:27:\n"+
			"sshd:x:105:\n"+
			"alice:x:1001:\n"+
			"bob:x:1002:\n"+
			"devops:x:2000:alice\n"), 0o644, 0, 0)
	m.putFile(shadowFile, []byte(
		"root:$6$hashroot:19000:0:99999:7:::\n"+
			"alice:!$6$hashalice:19000:0:99999:7:::\n"+
			"bob:$6$hashbob:19000:0:99999:7:::\n"+
			"sshd:*:19000:0:99999:7:::\n"+
			"nobody:*:19000:0:99999:7:::\n"), 0o640, 0, 0)
	m.putFile(shellsFile, []byte("/bin/sh\n/bin/bash\n/usr/bin/bash\n"), 0o644, 0, 0)
	m.putDir("/root", 0o700, 0, 0)
	m.putDir("/root/.ssh", 0o700, 0, 0)
	m.putFile("/root/.ssh/authorized_keys", []byte(""), 0o600, 0, 0)
	m.putDir("/home/alice", 0o755, 1001, 1001)
	m.putDir("/home/bob", 0o755, 1002, 1002)
	m.putDir("/etc/ssh", 0o755, 0, 0)
	m.putDir(SshDropInDir, 0o755, 0, 0)
	m.putFile(SshMainConfig, []byte(
		"Include /etc/ssh/sshd_config.d/*.conf\n"+
			"Port 22\n"+
			"PermitRootLogin yes\n"+
			"PasswordAuthentication yes\n"+
			"PubkeyAuthentication yes\n"+
			"PermitEmptyPasswords no\n"+
			"MaxAuthTries 6\n"+
			"MaxSessions 10\n"+
			"LoginGraceTime 120\n"+
			"ClientAliveInterval 0\n"+
			"ClientAliveCountMax 3\n"), 0o644, 0, 0)
	m.putDir("/etc/fail2ban", 0o755, 0, 0)
	m.putDir("/etc/fail2ban/jail.d", 0o755, 0, 0)
	m.putDir(SudoersDir, 0o750, 0, 0)
}

// sshTOutput 构造 sshd -T 输出（基于测试默认值）。
func sshTOutput(overrides map[string]string) string {
	vals := map[string]string{
		"port": "22", "permitrootlogin": "yes", "passwordauthentication": "yes",
		"pubkeyauthentication": "yes", "permitemptypasswords": "no", "maxauthtries": "6",
		"maxsessions": "10", "logingracetime": "120", "clientaliveinterval": "0",
		"clientalivecountmax": "3",
	}
	order := []string{"port", "permitrootlogin", "passwordauthentication", "pubkeyauthentication",
		"permitemptypasswords", "maxauthtries", "maxsessions", "logingracetime",
		"clientaliveinterval", "clientalivecountmax"}
	for k, v := range overrides {
		vals[k] = v
	}
	var b strings.Builder
	for _, k := range order {
		b.WriteString(k + " " + vals[k] + "\n")
	}
	for k, v := range overrides {
		if k == "allowusers" || k == "denyusers" {
			b.WriteString(k + " " + v + "\n")
		}
	}
	return b.String()
}

func asErrCode(err error) string {
	var ec interface{ Symbol() string }
	if errors.As(err, &ec) {
		return ec.Symbol()
	}
	return ""
}

func asErrData(err error) map[string]any {
	var ec interface {
		Symbol() string
		Data() any
	}
	if errors.As(err, &ec) {
		if m, ok := ec.Data().(map[string]any); ok {
			return m
		}
	}
	return nil
}

// errReason 提取 SEC_ 错误 data.reason（支持 map 与 secValidationData 两种载荷）。
func errReason(err error) string {
	var ec interface {
		Symbol() string
		Data() any
	}
	if !errors.As(err, &ec) {
		return ""
	}
	switch d := ec.Data().(type) {
	case map[string]any:
		if r, ok := d["reason"].(string); ok {
			return r
		}
	case secValidationData:
		return d.Reason
	}
	return ""
}
