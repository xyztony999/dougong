package panel

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/store"
	storepanel "github.com/dougong/dougong/backend/internal/store/panel"
)

// update_test.go 覆盖面板内在线更新（api-panel-core.md v3.8 D-P29 ~ D-P34）：
// 开关门控、下载与校验链（sha256 / Sigstore / 包结构 / 可执行性 / 回滚安全）、
// 原子换入与恢复原状、安装 / 回滚前置校验、守护（健康收尾 / 自动回滚 / 失败）、
// 启动自检钩子与状态派生。网络层用 httptest TLS 服务器；目标二进制以假探针替代
// （真实 ELF 由发布流水线与验收环境验证）；真实 Sigstore 离线校验见
// internal/adapter/sigstorex 测试。

const oldBinaryContent = "OLD-BINARY-0.8.0"

type updateFixture struct {
	svc        *Service
	db         *sql.DB
	dataDir    string
	install    string
	cfgPath    string
	guardMu    sync.Mutex
	guardCalls [][]string
	guardErr   error
}

func newUpdateFixture(t *testing.T) *updateFixture {
	t.Helper()
	orig := buildVersion
	buildVersion = "0.8.0"
	t.Cleanup(func() { buildVersion = orig })

	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := store.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	dataDir := t.TempDir()
	unitDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(unitDir, updateUnitName), []byte("[Unit]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	installDir := filepath.Join(t.TempDir(), "bin")
	if err := os.MkdirAll(installDir, 0o755); err != nil {
		t.Fatal(err)
	}
	install := filepath.Join(installDir, "dougong")
	if err := os.WriteFile(install, []byte(oldBinaryContent), 0o755); err != nil {
		t.Fatal(err)
	}
	svc := New(storepanel.New(db))
	if _, err := svc.Bootstrap(ctx); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	svc.clock = func() time.Time { return time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC) }
	fx := &updateFixture{svc: svc, db: db, dataDir: dataDir, install: install, cfgPath: filepath.Join(dataDir, "dougong.json")}
	svc.upd.dataDir = dataDir
	svc.upd.apiBaseURL = "https://api.example.com"
	svc.upd.downloadBaseURL = ""
	svc.upd.configPath = fx.cfgPath
	svc.upd.repo = DefaultUpdateRepo
	svc.upd.env = UpdateEnvProbe{
		GOOS:        "linux",
		UnitDirs:    []string{unitDir},
		Executable:  func() (string, error) { return install, nil },
		EvalSymlink: func(p string) (string, error) { return p, nil },
		LookPath:    func(name string) (string, error) { return "/usr/bin/" + name, nil },
	}.withDefaults()
	svc.upd.launcher = func(_ context.Context, guardBin string, guardArgs []string) error {
		fx.guardMu.Lock()
		defer fx.guardMu.Unlock()
		fx.guardCalls = append(fx.guardCalls, append([]string{guardBin}, guardArgs...))
		return fx.guardErr
	}
	svc.upd.probeBinary = fakeUpdateProbe
	svc.upd.finalizeDelay = 20 * time.Millisecond
	return fx
}

func (fx *updateFixture) enableOnlineUpdate(t *testing.T) {
	t.Helper()
	if _, err := fx.svc.UpdateConfig(context.Background(), adminActor(), UpdateConfigRequest{OnlineUpdate: ptr(true)}); err != nil {
		t.Fatalf("enable online update: %v", err)
	}
}

func (fx *updateFixture) guardCallCount() int {
	fx.guardMu.Lock()
	defer fx.guardMu.Unlock()
	return len(fx.guardCalls)
}

func (fx *updateFixture) lastGuardCall() []string {
	fx.guardMu.Lock()
	defer fx.guardMu.Unlock()
	if len(fx.guardCalls) == 0 {
		return nil
	}
	return fx.guardCalls[len(fx.guardCalls)-1]
}

// fakeUpdateProbe 目标版本二进制预检替身：文件内容 "FAKEBIN|{version}|{id}:{kind},..."。
func fakeUpdateProbe(_ context.Context, binPath string, args ...string) (string, error) {
	b, err := os.ReadFile(binPath)
	if err != nil {
		return "", err
	}
	content := strings.TrimSpace(string(b))
	if !strings.HasPrefix(content, "FAKEBIN|") {
		return "", errors.New("not a runnable target binary")
	}
	parts := strings.SplitN(content, "|", 3)
	ver, migs := parts[1], ""
	if len(parts) > 2 {
		migs = parts[2]
	}
	switch args[0] {
	case "version":
		return fmt.Sprintf("dougong %s (commit abc123, built 2026-12-20T00:00:00Z)\n", ver), nil
	case "migrations-list":
		var sb strings.Builder
		for _, item := range strings.Split(migs, ",") {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			kv := strings.SplitN(item, ":", 2)
			kind := "create_table"
			if len(kv) == 2 {
				kind = kv[1]
			}
			fmt.Fprintf(&sb, "%s\t%s\n", kv[0], kind)
		}
		return sb.String(), nil
	default:
		return "", fmt.Errorf("unexpected args %v", args)
	}
}

// fakeUpdateVerifier 签名包校验替身（按 digest/identity/issuer 断言）。
type fakeUpdateVerifier struct {
	wantDigest   string
	wantIdentity string
	failWith     error
}

func (f fakeUpdateVerifier) VerifyBlobDigest(_ context.Context, bundle []byte, digestHex, identity, issuer string) error {
	if f.failWith != nil {
		return f.failWith
	}
	if string(bundle) != "BUNDLE:"+digestHex {
		return errors.New("bundle does not cover the artifact digest")
	}
	if digestHex != f.wantDigest {
		return errors.New("artifact digest mismatch")
	}
	if identity != f.wantIdentity {
		return fmt.Errorf("certificate identity mismatch: %s", identity)
	}
	if issuer != sigstoreGitHubIssuer {
		return fmt.Errorf("certificate issuer mismatch: %s", issuer)
	}
	return nil
}

func sha256Of(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

type tarItem struct {
	name, body string
	typ        byte
	link       string
}

func makeTarGz(t *testing.T, items []tarItem) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, it := range items {
		typ := it.typ
		if typ == 0 {
			typ = tar.TypeReg
		}
		hdr := &tar.Header{Name: it.name, Mode: 0o755, Typeflag: typ}
		if typ == tar.TypeReg {
			hdr.Size = int64(len(it.body))
		}
		if typ == tar.TypeSymlink || typ == tar.TypeLink {
			hdr.Linkname = it.link
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if typ == tar.TypeReg {
			if _, err := tw.Write([]byte(it.body)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func updatePkgName() string { return fmt.Sprintf(updateReleaseAssetFmt, runtime.GOARCH) }

// updateBinaryName 是发布包 tar.gz 根目录内的唯一文件名（与 release.yml 一致：
// tar -czf dougong-linux-<arch>.tar.gz dougong-linux-<arch>）。
func updateBinaryName() string { return strings.TrimSuffix(updatePkgName(), ".tar.gz") }

// goodUpdateFixture 构造一套完整可用的发布物：安装包（单文件假二进制）、
// sha256sums.txt 与（替身）签名包。
func goodUpdateFixture(t *testing.T, tag, binContent string) (files map[string][]byte, digest string, identity string) {
	t.Helper()
	pkgName := updatePkgName()
	pkg := makeTarGz(t, []tarItem{{name: updateBinaryName(), body: binContent}})
	digest = sha256Of(pkg)
	files = map[string][]byte{
		pkgName:                      pkg,
		updateSHA256SumsName:         []byte(fmt.Sprintf("%s  %s\n", digest, pkgName)),
		pkgName + updateBundleSuffix: []byte("BUNDLE:" + digest),
	}
	identity = fmt.Sprintf(sigstoreIdentityFmt, DefaultUpdateRepo, tag)
	return files, digest, identity
}

// releaseServer 提供 GitHub Releases latest 元数据与资产下载（httptest TLS）。
func releaseServer(t *testing.T, tag string, files map[string][]byte, gate <-chan struct{}, advertise []string) *httptest.Server {
	t.Helper()
	var srv *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/"+DefaultUpdateRepo+"/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		names := advertise
		if names == nil {
			for n := range files {
				names = append(names, n)
			}
			sort.Strings(names)
		}
		assets := make([]map[string]any, 0, len(names))
		for _, n := range names {
			assets = append(assets, map[string]any{"name": n, "browser_download_url": srv.URL + "/assets/" + n})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"tag_name": tag, "assets": assets})
	})
	mux.HandleFunc("/assets/", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/assets/")
		if strings.Contains(name, "oversize") {
			w.Header().Set("Content-Length", fmt.Sprintf("%d", UpdatePackageMaxBytes+1024))
			w.WriteHeader(http.StatusOK)
			return
		}
		if gate != nil && name == updatePkgName() {
			select {
			case <-gate:
			case <-r.Context().Done():
				return
			}
		}
		b, ok := files[name]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(b)
	})
	srv = httptest.NewTLSServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// wireRelease 把发布源与下载客户端指向测试服务器（并注入签名校验替身）。
func (fx *updateFixture) wireRelease(srv *httptest.Server, tag, digest string, verr error) {
	fx.svc.source = &GitHubReleaseSource{BaseURL: srv.URL, Repo: DefaultUpdateRepo, Client: srv.Client()}
	fx.svc.upd.httpClient = srv.Client()
	fx.svc.setUpdVerifier(fakeUpdateVerifier{
		wantDigest: digest, wantIdentity: fmt.Sprintf(sigstoreIdentityFmt, DefaultUpdateRepo, tag), failWith: verr,
	})
}

func waitUpdateState(t *testing.T, fx *updateFixture, want ...string) *UpdateStatusView {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for {
		v, err := fx.svc.UpdateStatus(context.Background())
		if err != nil {
			t.Fatalf("update status: %v", err)
		}
		for _, w := range want {
			if v.State == w {
				return v
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("timeout waiting for update state %v (have %s, err=%+v)", want, v.State, v.Error)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func waitCondition(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if cond() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timeout waiting for %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func readFileMust(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

func auditRowCount(t *testing.T, db *sql.DB, action string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE action = ?`, action).Scan(&n); err != nil {
		t.Fatalf("count audit %s: %v", action, err)
	}
	return n
}

// ---- 主流程：开关门控 → 下载校验 → 安装 → 启动自检收尾 → 回滚 ----

func TestUpdateDownloadInstallFinalizeRollback(t *testing.T) {
	fx := newUpdateFixture(t)
	svc := fx.svc
	ctx := context.Background()

	// 默认关闭：status 可看（两角色），下载 / 安装 / 回滚一律 PANEL_016。
	v, err := svc.UpdateStatus(ctx)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if v.OnlineUpdate.Enabled || v.OnlineUpdate.EffectMode != EffectImmediate || v.State != UpdateStateIdle ||
		v.CurrentVersion != "0.8.0" || !v.EnvCheck.Supported || v.Source.APIBaseURL != "https://api.example.com" {
		t.Fatalf("initial status = %+v", v)
	}
	for _, call := range []func() error{
		func() error { _, e := svc.StartUpdateDownload(ctx, adminActor()); return e },
		func() error {
			_, e := svc.InstallUpdate(ctx, adminActor(), UpdateVersionRequest{Version: ptr("0.9.0")})
			return e
		},
		func() error {
			_, e := svc.RollbackUpdate(ctx, adminActor(), UpdateVersionRequest{Version: ptr("0.8.0")})
			return e
		},
	} {
		wantSymbol(t, call(), "PANEL_016")
	}

	// update-check：canDownload = updateAvailable && online_update（两个开关相互独立）。
	var checkSrv *httptest.Server
	checkSrv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v0.9.0"}`))
	}))
	defer checkSrv.Close()
	svc.source = &GitHubReleaseSource{BaseURL: checkSrv.URL, Repo: DefaultUpdateRepo}
	if _, err := svc.UpdateConfig(ctx, adminActor(), UpdateConfigRequest{UpdateCheck: ptr(true)}); err != nil {
		t.Fatalf("enable update check: %v", err)
	}
	res, err := svc.UpdateCheck(ctx)
	if err != nil || !res.UpdateAvailable || res.CanDownload {
		t.Fatalf("update check with online_update off: %+v err=%v", res, err)
	}

	// 开启在线更新（config/update.onlineUpdate）：detail.onlineUpdate 回显 + canDownload=true。
	detail, err := svc.UpdateConfig(ctx, adminActor(), UpdateConfigRequest{OnlineUpdate: ptr(true)})
	if err != nil || !detail.OnlineUpdate.Enabled || detail.OnlineUpdate.EffectMode != EffectImmediate {
		t.Fatalf("enable online update: %+v err=%v", detail, err)
	}
	if res, err := svc.UpdateCheck(ctx); err != nil || !res.CanDownload || !res.UpdateAvailable {
		t.Fatalf("update check with online_update on: %+v err=%v", res, err)
	}
	if detail := lastAuditDetail(t, fx.db, ActionPanelConfigChanged); !strings.Contains(detail, `"field":"onlineUpdate"`) {
		t.Fatalf("onlineUpdate change audit = %s", detail)
	}
	if v, _ := svc.UpdateStatus(ctx); !v.OnlineUpdate.Enabled {
		t.Fatal("status onlineUpdate.enabled must be true after enabling")
	}

	// 下载：受理即返回（此刻 state=downloading），异步任务完成后 ready。
	binContent := "FAKEBIN|0.9.0|036_cron_backup_restore_run:create_table,040_new_tbl:create_table,040b_idx:create_index"
	files, digest, _ := goodUpdateFixture(t, "v0.9.0", binContent)
	gate := make(chan struct{})
	srv := releaseServer(t, "v0.9.0", files, gate, nil)
	fx.wireRelease(srv, "v0.9.0", digest, nil)

	accepted, err := svc.StartUpdateDownload(ctx, adminActor())
	if err != nil {
		t.Fatalf("start download: %v", err)
	}
	if accepted.State != UpdateStateDownloading || accepted.Progress == nil {
		t.Fatalf("accepted view = %+v (want downloading with progress)", accepted)
	}
	close(gate)
	ready := waitUpdateState(t, fx, UpdateStateReady)
	if ready.Staged == nil || ready.Staged.Version != "0.9.0" || ready.Staged.SHA256 != digest ||
		ready.Staged.SizeBytes != int64(len(files[updatePkgName()])) || ready.Staged.VerifiedAt == "" ||
		!ready.Staged.Checks.SHA256 || !ready.Staged.Checks.Sigstore || !ready.Staged.Checks.Package ||
		!ready.Staged.Checks.Executable || !ready.Staged.Checks.RollbackSafe {
		t.Fatalf("ready staged = %+v", ready.Staged)
	}
	if ready.Error != nil || ready.Migrations != nil || ready.Progress != nil || ready.LastResult != nil || ready.Previous != nil {
		t.Fatalf("ready view stray fields = %+v", ready)
	}
	if auditRowCount(t, fx.db, ActionPanelUpdateDownloaded) != 1 {
		t.Fatalf("panel_update_downloaded audits = %d", auditRowCount(t, fx.db, ActionPanelUpdateDownloaded))
	}
	if d := lastAuditDetail(t, fx.db, ActionPanelUpdateDownloaded); !strings.Contains(d, `"version":"0.9.0"`) || !strings.Contains(d, digest) {
		t.Fatalf("downloaded audit = %s", d)
	}

	// install：强确认版本号不一致 → PANEL_022 data.expected；字段缺失 → AUTH_012 field version。
	_, err = svc.InstallUpdate(ctx, adminActor(), UpdateVersionRequest{Version: ptr("0.9.9")})
	wantSymbol(t, err, "PANEL_022")
	if _, err := svc.InstallUpdate(ctx, adminActor(), UpdateVersionRequest{}); err == nil {
		t.Fatal("missing version must fail")
	} else {
		wantSymbol(t, err, "AUTH_012")
	}

	// 安装成功：原子换入 + 上一版留存 + 安装标记 + 审计 + 守护启动（上一版二进制）。
	installed, err := svc.InstallUpdate(ctx, adminActor(), UpdateVersionRequest{Version: ptr("v0.9.0")})
	if err != nil {
		t.Fatalf("install: %v", err)
	}
	if installed.State != UpdateStateInstalling || installed.FromVersion != "0.8.0" || installed.ToVersion != "0.9.0" || !installed.RestartExpected {
		t.Fatalf("install result = %+v", installed)
	}
	if got := readFileMust(t, fx.install); got != binContent {
		t.Fatalf("installed binary = %q, want new content", got)
	}
	prevBin := svc.upd.previousBinaryPath()
	if got := readFileMust(t, prevBin); got != oldBinaryContent {
		t.Fatalf("previous binary = %q, want old content", got)
	}
	pm := svc.upd.previousMarker()
	if pm == nil || pm.Version != "0.8.0" || !pm.Available {
		t.Fatalf("previous marker = %+v", pm)
	}
	im := svc.upd.installMarker()
	if im == nil || im.FromVersion != "0.8.0" || im.ToVersion != "0.9.0" {
		t.Fatalf("install marker = %+v", im)
	}
	if n := fx.guardCallCount(); n != 1 {
		t.Fatalf("guard launcher calls = %d, want 1", n)
	}
	gc := fx.lastGuardCall()
	if gc[0] != prevBin || len(gc) != 4 || gc[1] != "update-guard" || gc[2] != "-config" || gc[3] != fx.cfgPath {
		t.Fatalf("guard launcher call = %v (want previous binary + update-guard -config)", gc)
	}
	if auditRowCount(t, fx.db, ActionPanelUpdateInstalled) != 1 {
		t.Fatalf("panel_update_installed audits = %d", auditRowCount(t, fx.db, ActionPanelUpdateInstalled))
	}
	if d := lastAuditDetail(t, fx.db, ActionPanelUpdateInstalled); !strings.Contains(d, `"fromVersion":"0.8.0"`) || !strings.Contains(d, `"toVersion":"0.9.0"`) {
		t.Fatalf("installed audit = %s", d)
	}

	// 安装中：状态派生 installing；单任务互斥 PANEL_017（data.state）。
	v, _ = svc.UpdateStatus(ctx)
	if v.State != UpdateStateInstalling || v.Previous == nil || v.Previous.Version != "0.8.0" || !v.Previous.Available {
		t.Fatalf("status after install = %+v", v)
	}
	_, err = svc.StartUpdateDownload(ctx, adminActor())
	wantSymbol(t, err, "PANEL_017")
	if _, ok := errDataOf(t, err)["state"]; !ok {
		t.Fatalf("PANEL_017 data missing state: %v", err)
	}
	_, err = svc.InstallUpdate(ctx, adminActor(), UpdateVersionRequest{Version: ptr("0.9.0")})
	wantSymbol(t, err, "PANEL_017")

	// 模拟新进程启动：OnPanelStarted 写健康标记 → 延迟兜底收尾（守护不在时自行收尾）。
	svc.OnPanelStarted(ctx)
	if _, err := os.Stat(svc.upd.healthMarkerPath()); err != nil {
		t.Fatalf("health marker not written: %v", err)
	}
	waitCondition(t, "fallback finalize", func() bool { return svc.upd.installMarker() == nil })
	if _, err := os.Stat(svc.upd.stagingDir()); err == nil {
		t.Fatal("staging must be cleaned after finalize")
	}
	final, _ := svc.UpdateStatus(ctx)
	if final.State != UpdateStateIdle || final.Staged != nil || final.LastResult == nil ||
		final.LastResult.Outcome != UpdateOutcomeSuccess || final.LastResult.FromVersion != "0.8.0" || final.LastResult.ToVersion != "0.9.0" {
		t.Fatalf("status after finalize = %+v last=%+v", final, final.LastResult)
	}

	// 回滚（模拟新进程已以 0.9.0 运行）：版本号不符 → PANEL_022；正确确认 → 换入上一版
	// （被换下的当前版本 0.9.0 成为新上一版）。
	buildVersion = "0.9.0"
	_, err = svc.RollbackUpdate(ctx, adminActor(), UpdateVersionRequest{Version: ptr("0.8.1")})
	wantSymbol(t, err, "PANEL_022")
	rolled, err := svc.RollbackUpdate(ctx, adminActor(), UpdateVersionRequest{Version: ptr("0.8.0")})
	if err != nil {
		t.Fatalf("rollback: %v", err)
	}
	if rolled.State != UpdateStateInstalling || rolled.FromVersion != "0.9.0" || rolled.ToVersion != "0.8.0" || !rolled.RestartExpected {
		t.Fatalf("rollback result = %+v", rolled)
	}
	if got := readFileMust(t, fx.install); got != oldBinaryContent {
		t.Fatalf("binary after rollback = %q, want old content", got)
	}
	if got := readFileMust(t, prevBin); got != binContent {
		t.Fatalf("previous after rollback = %q, want swapped-out 0.9.0", got)
	}
	pm = svc.upd.previousMarker()
	if pm == nil || pm.Version != "0.9.0" || !pm.Available {
		t.Fatalf("previous marker after rollback = %+v", pm)
	}
	if im := svc.upd.installMarker(); im == nil || im.ToVersion != "0.8.0" {
		t.Fatalf("install marker after rollback = %+v", im)
	}
	if auditRowCount(t, fx.db, ActionPanelUpdateRolledBack) != 1 {
		t.Fatalf("panel_update_rolled_back audits = %d", auditRowCount(t, fx.db, ActionPanelUpdateRolledBack))
	}
	if fx.guardCallCount() != 2 {
		t.Fatalf("guard calls after rollback = %d, want 2", fx.guardCallCount())
	}
}

func errDataOf(t *testing.T, err error) map[string]any {
	t.Helper()
	type dataCarrier interface{ Data() any }
	dc, ok := err.(dataCarrier)
	if !ok {
		t.Fatalf("err %T has no Data()", err)
	}
	m, _ := dc.Data().(map[string]any)
	return m
}

// ---- 下载校验链失败态（PANEL_019 / PANEL_020 / PANEL_025）----

func TestUpdateDownloadFailures(t *testing.T) {
	cases := []struct {
		name       string
		build      func(t *testing.T) (files map[string][]byte, tag string, adv []string, verr error)
		wantStage  string
		wantCode   string
		wantReason string
	}{
		{
			name: "sha256 mismatch",
			build: func(t *testing.T) (map[string][]byte, string, []string, error) {
				files, _, _ := goodUpdateFixture(t, "v0.9.0", "FAKEBIN|0.9.0|")
				files[updateSHA256SumsName] = []byte(strings.Repeat("0", 64) + "  " + updatePkgName() + "\n")
				return files, "v0.9.0", nil, nil
			},
			wantStage: UpdateStageSHA256, wantCode: "PANEL_019",
		},
		{
			name: "sigstore verification failed",
			build: func(t *testing.T) (map[string][]byte, string, []string, error) {
				files, _, _ := goodUpdateFixture(t, "v0.9.0", "FAKEBIN|0.9.0|")
				return files, "v0.9.0", nil, errors.New("certificate identity mismatch")
			},
			wantStage: UpdateStageSigstore, wantCode: "PANEL_019",
		},
		{
			name: "package root entry uses asset filename instead of binary name",
			build: func(t *testing.T) (map[string][]byte, string, []string, error) {
				pkgName := updatePkgName()
				pkg := makeTarGz(t, []tarItem{{name: pkgName, body: "FAKEBIN|0.9.0|"}})
				digest := sha256Of(pkg)
				return map[string][]byte{
					pkgName: pkg, updateSHA256SumsName: []byte(fmt.Sprintf("%s  %s\n", digest, pkgName)),
					pkgName + updateBundleSuffix: []byte("BUNDLE:" + digest),
				}, "v0.9.0", nil, nil
			},
			wantStage: UpdateStagePackage, wantCode: "PANEL_019",
		},
		{
			name: "package has extra entry",
			build: func(t *testing.T) (map[string][]byte, string, []string, error) {
				pkgName := updatePkgName()
				pkg := makeTarGz(t, []tarItem{{name: updateBinaryName(), body: "FAKEBIN|0.9.0|"}, {name: "extra.txt", body: "x"}})
				digest := sha256Of(pkg)
				return map[string][]byte{
					pkgName: pkg, updateSHA256SumsName: []byte(fmt.Sprintf("%s  %s\n", digest, pkgName)),
					pkgName + updateBundleSuffix: []byte("BUNDLE:" + digest),
				}, "v0.9.0", nil, nil
			},
			wantStage: UpdateStagePackage, wantCode: "PANEL_019",
		},
		{
			name: "package contains symlink",
			build: func(t *testing.T) (map[string][]byte, string, []string, error) {
				pkgName := updatePkgName()
				pkg := makeTarGz(t, []tarItem{{name: updateBinaryName(), typ: tar.TypeSymlink, link: "/etc/passwd"}})
				digest := sha256Of(pkg)
				return map[string][]byte{
					pkgName: pkg, updateSHA256SumsName: []byte(fmt.Sprintf("%s  %s\n", digest, pkgName)),
					pkgName + updateBundleSuffix: []byte("BUNDLE:" + digest),
				}, "v0.9.0", nil, nil
			},
			wantStage: UpdateStagePackage, wantCode: "PANEL_019",
		},
		{
			name: "executable version mismatch",
			build: func(t *testing.T) (map[string][]byte, string, []string, error) {
				files, _, _ := goodUpdateFixture(t, "v0.9.0", "FAKEBIN|0.8.9|")
				return files, "v0.9.0", nil, nil
			},
			wantStage: UpdateStageExecutable, wantCode: "PANEL_019",
		},
		{
			name: "release missing arch asset",
			build: func(t *testing.T) (map[string][]byte, string, []string, error) {
				files, _, _ := goodUpdateFixture(t, "v0.9.0", "FAKEBIN|0.9.0|")
				return files, "v0.9.0", []string{updateSHA256SumsName}, nil
			},
			wantStage: UpdateStageDownload, wantCode: "PANEL_020",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fx := newUpdateFixture(t)
			fx.enableOnlineUpdate(t)
			files, tag, adv, verr := tc.build(t)
			pkgName := updatePkgName()
			digest := sha256Of(files[pkgName])
			srv := releaseServer(t, tag, files, nil, adv)
			fx.wireRelease(srv, tag, digest, verr)
			if _, err := fx.svc.StartUpdateDownload(context.Background(), adminActor()); err != nil {
				t.Fatalf("start download: %v", err)
			}
			v := waitUpdateState(t, fx, UpdateStateFailed)
			if v.Error == nil || v.Error.Stage != tc.wantStage || v.Error.Code != tc.wantCode || v.Error.Reason == "" {
				t.Fatalf("failed view error = %+v, want stage=%s code=%s", v.Error, tc.wantStage, tc.wantCode)
			}
			if v.Staged != nil {
				t.Fatalf("failed download must not keep staged: %+v", v.Staged)
			}
			if _, err := os.Stat(fx.svc.upd.stagingDir()); err == nil {
				t.Fatal("staging must be cleaned on failure")
			}
			if n := auditRowCount(t, fx.db, ActionPanelUpdateDownloaded); n != 0 {
				t.Fatalf("failed download must not write downloaded audit: %d", n)
			}
			// 失败后可再次发起下载（单任务互斥已解除）。
			if _, err := fx.svc.StartUpdateDownload(context.Background(), adminActor()); err != nil {
				t.Fatalf("retry download after failure: %v", err)
			}
			waitUpdateState(t, fx, UpdateStateFailed)
		})
	}
}

// 回滚安全门槛（PANEL_025）：新增迁移含非纯新增 → 暂存保留供查看结论、install 同步
// 拒绝；重启后仍呈现 failed/PANEL_025；下次下载清理旧暂存。
func TestUpdateRollbackSafetyGate(t *testing.T) {
	fx := newUpdateFixture(t)
	fx.enableOnlineUpdate(t)
	ctx := context.Background()
	files, digest, _ := goodUpdateFixture(t, "v0.9.0", "FAKEBIN|0.9.0|040_new_a:create_table,041_rebuild_b:other")
	srv := releaseServer(t, "v0.9.0", files, nil, nil)
	fx.wireRelease(srv, "v0.9.0", digest, nil)
	if _, err := fx.svc.StartUpdateDownload(ctx, adminActor()); err != nil {
		t.Fatalf("start download: %v", err)
	}
	v := waitUpdateState(t, fx, UpdateStateFailed)
	if v.Error == nil || v.Error.Code != "PANEL_025" || v.Error.Stage != UpdateStageRollbackSafe {
		t.Fatalf("rollback-unsafe error = %+v", v.Error)
	}
	if len(v.Migrations) != 2 || v.Migrations[0].ID != "040_new_a" || v.Migrations[0].Kind != "create_table" ||
		v.Migrations[1].ID != "041_rebuild_b" || v.Migrations[1].Kind != "other" {
		t.Fatalf("migrations = %+v", v.Migrations)
	}
	if v.Staged == nil || v.Staged.Version != "0.9.0" || v.Staged.Checks.RollbackSafe || !v.Staged.Checks.Sigstore {
		t.Fatalf("retained staged = %+v", v.Staged)
	}
	if _, err := os.Stat(fx.svc.upd.stagedBinaryPath()); err != nil {
		t.Fatalf("rollback-unsafe staged binary must be retained: %v", err)
	}
	// 安装同一暂存版本同步拒绝（PANEL_025 data={version, migrations}）。
	_, err := fx.svc.InstallUpdate(ctx, adminActor(), UpdateVersionRequest{Version: ptr("0.9.0")})
	wantSymbol(t, err, "PANEL_025")
	// 安装标记被写入之前，互斥未占用（仍为 failed 而非 installing）。
	if fx.guardCallCount() != 0 {
		t.Fatal("guard must not be launched for rollback-unsafe version")
	}
	// 模拟重启：OnPanelStarted 仅清理无 STAGED 残留 —— PANEL_025 暂存保留，状态仍呈现。
	fx.svc.OnPanelStarted(ctx)
	v2, _ := fx.svc.UpdateStatus(ctx)
	if v2.State != UpdateStateFailed || v2.Error == nil || v2.Error.Code != "PANEL_025" || len(v2.Migrations) != 2 {
		t.Fatalf("status after restart = %+v", v2)
	}
	// 下次下载清理旧暂存：改投一个校验通过的版本。
	files2, digest2, _ := goodUpdateFixture(t, "v0.9.1", "FAKEBIN|0.9.1|040_new_a:create_table")
	srv2 := releaseServer(t, "v0.9.1", files2, nil, nil)
	fx.wireRelease(srv2, "v0.9.1", digest2, nil)
	if _, err := fx.svc.StartUpdateDownload(ctx, adminActor()); err != nil {
		t.Fatalf("second download: %v", err)
	}
	ready := waitUpdateState(t, fx, UpdateStateReady)
	if ready.Staged == nil || ready.Staged.Version != "0.9.1" || !ready.Staged.Checks.RollbackSafe || ready.Migrations != nil {
		t.Fatalf("ready after cleanup = %+v", ready)
	}
}

// ---- 环境预检 / 前置校验 / 换入失败恢复原状 ----

func TestUpdateEnvCheckAndPreconditions(t *testing.T) {
	fx := newUpdateFixture(t)
	fx.enableOnlineUpdate(t)
	ctx := context.Background()
	svc := fx.svc

	// 无暂存版本 → PANEL_018；无上一版 → PANEL_023。
	_, err := svc.InstallUpdate(ctx, adminActor(), UpdateVersionRequest{Version: ptr("0.9.0")})
	wantSymbol(t, err, "PANEL_018")
	_, err = svc.RollbackUpdate(ctx, adminActor(), UpdateVersionRequest{Version: ptr("0.8.0")})
	wantSymbol(t, err, "PANEL_023")

	// 环境预检四项：逐项失败原因（非 Linux / 无 systemd 单元 / 不可定位 / 不可写）。
	baseEnv := svc.upd.env
	svc.upd.env.GOOS = "windows"
	svc.upd.env.UnitDirs = []string{t.TempDir()}
	svc.upd.env.Executable = func() (string, error) { return "", errors.New("no executable") }
	ec := svc.envCheck()
	if ec.Supported || len(ec.Items) != 4 {
		t.Fatalf("env check items = %+v", ec)
	}
	for i, key := range []string{"linux", "systemd", "binaryPath", "writable"} {
		if ec.Items[i].Key != key || ec.Items[i].OK || ec.Items[i].Reason == nil || *ec.Items[i].Reason == "" {
			t.Fatalf("env item %d = %+v (want key=%s not ok with reason)", i, ec.Items[i], key)
		}
	}
	svc.upd.env = baseEnv
	if ec := svc.envCheck(); !ec.Supported {
		t.Fatalf("env should be supported: %+v", ec)
	}

	// 准备好一个已校验暂存版本后，逐项触发 install 前置：PANEL_021 / PANEL_022 / 正常路径。
	files, digest, _ := goodUpdateFixture(t, "v0.9.0", "FAKEBIN|0.9.0|")
	srv := releaseServer(t, "v0.9.0", files, nil, nil)
	fx.wireRelease(srv, "v0.9.0", digest, nil)
	if _, err := svc.StartUpdateDownload(ctx, adminActor()); err != nil {
		t.Fatal(err)
	}
	waitUpdateState(t, fx, UpdateStateReady)
	// 环境不支持 → PANEL_021 data.items。
	svc.upd.env.GOOS = "windows"
	_, err = svc.InstallUpdate(ctx, adminActor(), UpdateVersionRequest{Version: ptr("0.9.0")})
	wantSymbol(t, err, "PANEL_021")
	if items, ok := errDataOf(t, err)["items"]; !ok || items == nil {
		t.Fatalf("PANEL_021 data missing items: %v", err)
	}
	svc.upd.env = baseEnv

	// 换入失败（无法复制当前二进制）→ PANEL_024 且原状保持。
	// 把安装位置换成目录（copy 读取失败）。
	if err := os.Remove(fx.install); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(fx.install, 0o755); err != nil {
		t.Fatal(err)
	}
	_, err = svc.InstallUpdate(ctx, adminActor(), UpdateVersionRequest{Version: ptr("0.9.0")})
	wantSymbol(t, err, "PANEL_024")
	if svc.upd.installMarker() != nil {
		t.Fatal("install marker must be cleaned after swap failure")
	}
	if _, err := os.Stat(svc.upd.previousBinaryPath()); err == nil {
		t.Fatal("previous must not be touched when swap fails before replace")
	}
	// 还原安装位置为普通文件后继续：守护启动失败 → 换回原二进制并清理上一版（PANEL_024）。
	if err := os.RemoveAll(fx.install); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fx.install, []byte(oldBinaryContent), 0o755); err != nil {
		t.Fatal(err)
	}
	fx.guardErr = errors.New("systemd-run: unit failed")
	_, err = svc.InstallUpdate(ctx, adminActor(), UpdateVersionRequest{Version: ptr("0.9.0")})
	wantSymbol(t, err, "PANEL_024")
	if got := readFileMust(t, fx.install); got != oldBinaryContent {
		t.Fatalf("binary must be restored after guard launch failure: %q", got)
	}
	if svc.upd.installMarker() != nil {
		t.Fatal("install marker must be cleaned after guard failure")
	}
	if _, err := os.Stat(svc.upd.previousBinaryPath()); err == nil {
		t.Fatal("previous must be cleaned when previous == running version")
	}
	if v, _ := svc.UpdateStatus(ctx); v.State != UpdateStateReady {
		t.Fatalf("state after failed install = %+v (want ready: staging intact)", v)
	}
	// 恢复守护后重试成功。
	fx.guardErr = nil
	if _, err := svc.InstallUpdate(ctx, adminActor(), UpdateVersionRequest{Version: ptr("0.9.0")}); err != nil {
		t.Fatalf("install retry: %v", err)
	}
	if got := readFileMust(t, fx.install); !strings.HasPrefix(got, "FAKEBIN|0.9.0|") {
		t.Fatalf("installed content = %q", got)
	}
}

// ---- 守护：健康收尾 / 自动回滚 / 回滚后仍不健康 ----

func writeGuardFixture(t *testing.T) (dataDir, install string) {
	t.Helper()
	dataDir = t.TempDir()
	u := &updateManager{dataDir: dataDir}
	for _, d := range []string{u.previousDir(), u.stagingDir()} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(u.previousBinaryPath(), []byte("PREVIOUS-0.8.0"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeJSONFile(u.previousMarkerPath(), updatePreviousMarker{Version: "0.8.0", Available: true}); err != nil {
		t.Fatal(err)
	}
	if err := writeJSONFile(u.installMarkerPath(), updateInstallMarkerData{FromVersion: "0.8.0", ToVersion: "0.9.0", At: "2026-12-21T10:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(u.stagedBinaryPath(), []byte("NEW-0.9.0"), 0o755); err != nil {
		t.Fatal(err)
	}
	installDir := t.TempDir()
	install = filepath.Join(installDir, "dougong")
	if err := os.WriteFile(install, []byte("NEW-0.9.0"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dataDir, install
}

func TestRunUpdateGuard(t *testing.T) {
	now := func() time.Time { return time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC) }
	healthyMarker := func(dataDir string) {
		u := &updateManager{dataDir: dataDir}
		_ = writeJSONFile(u.healthMarkerPath(), updateHealthMarkerData{Version: "0.9.0", At: "2026-12-21T10:00:05Z"})
	}

	t.Run("healthy new version finalizes", func(t *testing.T) {
		dataDir, install := writeGuardFixture(t)
		restarts := 0
		opts := UpdateGuardOptions{
			DataDir: dataDir, InstallPath: install, Now: now,
			Grace: time.Millisecond, Timeout: 200 * time.Millisecond, Poll: 5 * time.Millisecond,
			Systemctl: func(ctx context.Context, args ...string) error {
				if strings.Join(args, " ") != "restart "+updateUnitName {
					t.Errorf("systemctl args = %v", args)
				}
				restarts++
				healthyMarker(dataDir) // 模拟新进程健康启动后写健康标记
				return nil
			},
		}
		if err := RunUpdateGuard(context.Background(), opts); err != nil {
			t.Fatalf("guard: %v", err)
		}
		if restarts != 1 {
			t.Fatalf("restarts = %d, want 1", restarts)
		}
		u := &updateManager{dataDir: dataDir}
		if u.installMarker() != nil {
			t.Fatal("install marker must be removed after healthy finalize")
		}
		if _, err := os.Stat(u.healthMarkerPath()); err == nil {
			t.Fatal("health marker must be removed after finalize")
		}
		if _, err := os.Stat(u.stagingDir()); err == nil {
			t.Fatal("staging must be cleaned after finalize")
		}
		r := u.readResult()
		if r == nil || r.Outcome != UpdateOutcomeSuccess || r.FromVersion != "0.8.0" || r.ToVersion != "0.9.0" {
			t.Fatalf("result = %+v", r)
		}
	})

	t.Run("unhealthy new version auto rolls back", func(t *testing.T) {
		dataDir, install := writeGuardFixture(t)
		var audits []string
		restarts := 0
		opts := UpdateGuardOptions{
			DataDir: dataDir, InstallPath: install, Now: now,
			Grace: time.Millisecond, Timeout: 30 * time.Millisecond, Poll: 5 * time.Millisecond,
			Systemctl: func(ctx context.Context, args ...string) error {
				restarts++
				if restarts == 2 {
					healthyMarker(dataDir) // 回滚后的旧版本健康启动
				}
				return nil
			},
			RecordAudit: func(_ context.Context, action string, detail map[string]any) error {
				audits = append(audits, action)
				if detail["fromVersion"] != "0.8.0" || detail["toVersion"] != "0.9.0" || detail["reason"] == "" {
					t.Errorf("audit detail = %v", detail)
				}
				return nil
			},
		}
		if err := RunUpdateGuard(context.Background(), opts); err != nil {
			t.Fatalf("guard: %v", err)
		}
		if restarts != 2 {
			t.Fatalf("restarts = %d, want 2 (restart + rollback restart)", restarts)
		}
		u := &updateManager{dataDir: dataDir}
		if got := readFileMust(t, install); got != "PREVIOUS-0.8.0" {
			t.Fatalf("binary after auto rollback = %q", got)
		}
		if got := readFileMust(t, u.failedBinaryPath()); got != "NEW-0.9.0" {
			t.Fatalf("failed binary retained = %q", got)
		}
		if _, err := os.Stat(u.failedMarkerPath()); err != nil {
			t.Fatalf("FAILED marker missing: %v", err)
		}
		pm := u.previousMarker()
		if pm == nil || pm.Available || pm.Reason == "" {
			t.Fatalf("previous marker after auto rollback = %+v", pm)
		}
		if u.installMarker() != nil {
			t.Fatal("install marker must be removed after rollback finalize")
		}
		r := u.readResult()
		if r == nil || r.Outcome != UpdateOutcomeRolledBack || r.FromVersion != "0.8.0" || r.ToVersion != "0.9.0" || r.Reason == "" {
			t.Fatalf("result = %+v", r)
		}
		if len(audits) != 1 || audits[0] != ActionPanelUpdateAutoRolledBack {
			t.Fatalf("audits = %v", audits)
		}
		// 自动回滚后 previous 不可用（PANEL_023 依据）。
		installPathCheck(t, dataDir, pm)
	})

	t.Run("rollback still unhealthy fails", func(t *testing.T) {
		dataDir, install := writeGuardFixture(t)
		opts := UpdateGuardOptions{
			DataDir: dataDir, InstallPath: install, Now: now,
			Grace: time.Millisecond, Timeout: 20 * time.Millisecond, Poll: 5 * time.Millisecond,
			Systemctl: func(ctx context.Context, args ...string) error { return nil },
		}
		if err := RunUpdateGuard(context.Background(), opts); err == nil {
			t.Fatal("guard must fail when rollback is still unhealthy")
		}
		u := &updateManager{dataDir: dataDir}
		r := u.readResult()
		if r == nil || r.Outcome != UpdateOutcomeFailed || r.Reason == "" {
			t.Fatalf("result = %+v", r)
		}
		if got := readFileMust(t, install); got != "PREVIOUS-0.8.0" {
			t.Fatalf("binary must remain rolled back: %q", got)
		}
	})

	t.Run("is-failed triggers rollback early", func(t *testing.T) {
		dataDir, install := writeGuardFixture(t)
		restarts := 0
		opts := UpdateGuardOptions{
			DataDir: dataDir, InstallPath: install, Now: now,
			Grace: time.Millisecond, Timeout: 5 * time.Second, Poll: 5 * time.Millisecond,
			Systemctl: func(ctx context.Context, args ...string) error {
				restarts++
				if restarts == 2 {
					healthyMarker(dataDir)
				}
				return nil
			},
			IsFailed: func(context.Context) bool { return restarts == 1 },
		}
		start := time.Now()
		if err := RunUpdateGuard(context.Background(), opts); err != nil {
			t.Fatalf("guard: %v", err)
		}
		if restarts != 2 || time.Since(start) > 2*time.Second {
			t.Fatalf("is-failed must trigger rollback without waiting full timeout (restarts=%d, elapsed=%s)", restarts, time.Since(start))
		}
	})

	t.Run("missing install marker and missing previous", func(t *testing.T) {
		empty := t.TempDir()
		opts := UpdateGuardOptions{DataDir: empty, InstallPath: filepath.Join(empty, "dougong"), Grace: time.Millisecond, Timeout: 10 * time.Millisecond, Poll: 2 * time.Millisecond}
		if err := RunUpdateGuard(context.Background(), opts); err == nil {
			t.Fatal("missing install marker must fail")
		}
		if r := (&updateManager{dataDir: empty}).readResult(); r == nil || r.Outcome != UpdateOutcomeFailed {
			t.Fatalf("result = %+v", r)
		}
		// 安装标记存在但无 previous → 写 failed 结果。
		dataDir, install := writeGuardFixture(t)
		u := &updateManager{dataDir: dataDir}
		_ = os.RemoveAll(u.previousDir())
		opts = UpdateGuardOptions{
			DataDir: dataDir, InstallPath: install, Grace: time.Millisecond, Timeout: 10 * time.Millisecond, Poll: 2 * time.Millisecond,
			Systemctl: func(context.Context, ...string) error { return nil },
		}
		if err := RunUpdateGuard(context.Background(), opts); err == nil {
			t.Fatal("missing previous must fail")
		}
		if r := u.readResult(); r == nil || r.Outcome != UpdateOutcomeFailed || !strings.Contains(r.Reason, "上一版") {
			t.Fatalf("result = %+v", r)
		}
	})
}

func installPathCheck(t *testing.T, dataDir string, pm *updatePreviousMarker) {
	t.Helper()
	if pm == nil || pm.Available {
		t.Fatalf("previous marker = %+v, want unavailable after auto rollback", pm)
	}
}

// ---- 状态视图字段形状（JSON 键名与 null 语义）----

func TestUpdateStatusJSONShape(t *testing.T) {
	fx := newUpdateFixture(t)
	v, err := fx.svc.UpdateStatus(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(v)
	s := string(raw)
	for _, key := range []string{
		`"onlineUpdate":{"enabled":false,"effectMode":"immediate"}`,
		`"currentVersion":"0.8.0"`, `"state":"idle"`, `"progress":null`, `"error":null`,
		`"migrations":null`, `"staged":null`, `"previous":null`, `"lastResult":null`,
		`"envCheck":{"supported":true,"items":[`,
		`"source":{"apiBaseUrl":"https://api.example.com","downloadBaseUrl":""}`,
	} {
		if !strings.Contains(s, key) {
			t.Fatalf("status JSON missing %s: %s", key, s)
		}
	}
	for _, key := range []string{`"key":"linux"`, `"key":"systemd"`, `"key":"writable"`, `"key":"binaryPath"`} {
		if !strings.Contains(s, key) {
			t.Fatalf("envCheck items missing %s: %s", key, s)
		}
	}
}
