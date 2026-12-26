package sitemgmt

// v3.2 面板证书生命周期跨模块契约测试（api-site-mgmt.md §4.1.5/§4.1.4，D0 §4）：
// cert/list 的 installedOnPanel 指纹比对（CertPanelInstalledResolver）与 OHS
// GetForPanelInstall（证书行实况与 cert/key 材料只读读取）。

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storesitemgmt "github.com/dougong/dougong/backend/internal/store/sitemgmt"
)

// recordingPanelSync 记录回写调用（续期/替换成功后是否带上变更前指纹）。
type recordingPanelSync struct {
	calls []panelSyncCall
}

type panelSyncCall struct {
	id      int64
	fp      string
	trigger string
	user    string
}

func (r *recordingPanelSync) SyncIfFingerprint(_ context.Context, certID int64, beforeFingerprint string, actor *authsvc.Identity, trigger string) error {
	user := ""
	if actor != nil {
		user = actor.Username
	}
	r.calls = append(r.calls, panelSyncCall{id: certID, fp: beforeFingerprint, trigger: trigger, user: user})
	return nil
}

// fakePanelFP PanelCertFingerprinter 桩（注入固定指纹/错误）。
type fakePanelFP struct {
	fp  string
	err error
}

func (f *fakePanelFP) CurrentPanelCertFingerprint(_ context.Context) (string, error) {
	return f.fp, f.err
}

// genPairPEM 生成带 SAN 的自签证书 PEM 与占位私钥文件内容（本模块读取侧不解析
// 私钥；指纹=叶证书 DER SHA-256）。
func genPairPEM(t *testing.T, cn string, notAfter time.Time) (certPEM, keyPEM string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(9),
		Subject:      pkix.Name{CommonName: cn},
		NotBefore:    notAfter.Add(-24 * time.Hour),
		NotAfter:     notAfter,
		DNSNames:     []string{cn},
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})),
		string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}))
}

// fingerprintOf 测试侧独立计算证书 PEM 指纹（叶证书 DER SHA-256 小写 hex）。
func fingerprintOf(t *testing.T, certPEM string) string {
	t.Helper()
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil {
		t.Fatal("bad pem")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(cert.Raw)
	return hex.EncodeToString(sum[:])
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func removeTestFile(t *testing.T, path string) error {
	t.Helper()
	if err := os.Remove(path); err != nil {
		return err
	}
	return nil
}

func TestCertListInstalledOnPanel(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	dir := t.TempDir()

	certA, keyA := genPairPEM(t, "panel.example.com", env.now.Add(60*24*time.Hour))
	pathA := filepath.Join(dir, "a-fullchain.pem")
	writeTestFile(t, pathA, certA)
	writeTestFile(t, filepath.Join(dir, "a-key.pem"), keyA)

	certB, _ := genPairPEM(t, "other.example.com", env.now.Add(90*24*time.Hour))
	pathB := filepath.Join(dir, "b-fullchain.pem")
	writeTestFile(t, pathB, certB)

	idA, err := env.svc.store.Cert().Create(ctx, storesitemgmt.Certificate{
		PrimaryDomain: "panel.example.com", Domains: []string{"panel.example.com"},
		Source: storesitemgmt.SourceAcme, Status: storesitemgmt.StatusValid,
		Challenge:   func() *string { s := storesitemgmt.ChallengeHTTP01; return &s }(),
		StoragePath: &pathA,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.store.Cert().Create(ctx, storesitemgmt.Certificate{
		PrimaryDomain: "other.example.com", Domains: []string{"other.example.com"},
		Source: storesitemgmt.SourceImported, Status: storesitemgmt.StatusValid,
		OriginPath: &pathB,
	}); err != nil {
		t.Fatal(err)
	}

	fpB := fingerprintOf(t, certB)

	cases := []struct {
		name  string
		fp    string
		fpErr error
		wantA bool
		wantB bool
	}{
		{"面板证书=A 行 → A true B false", fingerprintOf(t, certA), nil, true, false},
		{"面板证书=B 行 → B true A false", fpB, nil, false, true},
		{"无面板证书（空指纹）→ 全 false", "", nil, false, false},
		{"供给不可用（错误）→ 全 false", "", context.DeadlineExceeded, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env.svc.panelFP = &fakePanelFP{fp: tc.fp, err: tc.fpErr}
			lst, err := env.svc.CertList(ctx, "", "")
			if err != nil {
				t.Fatalf("cert list: %v", err)
			}
			byID := map[int64]bool{}
			for _, it := range lst.Items {
				byID[it.ID] = it.InstalledOnPanel
			}
			if byID[idA] != tc.wantA {
				t.Fatalf("row A installedOnPanel = %v, want %v", byID[idA], tc.wantA)
			}
			var gotB bool
			found := false
			for _, it := range lst.Items {
				if it.ID != idA {
					gotB, found = it.InstalledOnPanel, true
				}
			}
			if !found || gotB != tc.wantB {
				t.Fatalf("row B installedOnPanel = %v (found=%v), want %v", gotB, found, tc.wantB)
			}
		})
	}

	// 行材料不可读 → 如实 false（即便指纹一致）。
	env.svc.panelFP = &fakePanelFP{fp: fingerprintOf(t, certA)}
	if err := os.Remove(pathA); err != nil {
		t.Fatalf("remove material: %v", err)
	}
	lst, err := env.svc.CertList(ctx, "", "")
	if err != nil {
		t.Fatalf("cert list: %v", err)
	}
	for _, it := range lst.Items {
		if it.InstalledOnPanel {
			t.Fatalf("unreadable material must be false: %+v", it)
		}
	}
}

func TestGetForPanelInstall(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	dir := t.TempDir()

	// acme 行：托管目录成对文件（storage_path 与 -key.pem）。
	certA, keyA := genPairPEM(t, "panel.example.com", env.now.Add(60*24*time.Hour))
	storage := filepath.Join(dir, "panel.example.com-fullchain.pem")
	keyFile := filepath.Join(dir, "panel.example.com-key.pem")
	writeTestFile(t, storage, certA)
	writeTestFile(t, keyFile, keyA)
	idA, err := env.svc.store.Cert().Create(ctx, storesitemgmt.Certificate{
		PrimaryDomain: "panel.example.com", Domains: []string{"panel.example.com"},
		Source: storesitemgmt.SourceAcme, Status: storesitemgmt.StatusValid,
		Challenge:   func() *string { s := storesitemgmt.ChallengeHTTP01; return &s }(),
		StoragePath: &storage,
	})
	if err != nil {
		t.Fatal(err)
	}
	rec, err := env.svc.GetForPanelInstall(ctx, idA)
	if err != nil {
		t.Fatalf("get for panel install: %v", err)
	}
	if rec.Source != storesitemgmt.SourceAcme || rec.Status != storesitemgmt.StatusValid ||
		len(rec.Domains) != 1 || rec.Domains[0] != "panel.example.com" ||
		rec.CertPEM != certA || rec.KeyPEM != keyA {
		t.Fatalf("record = %+v", rec)
	}

	// imported 行：origin_path + 扫描到的站点配置 ssl_certificate_key。
	origin := filepath.Join(dir, "origin.pem")
	originKey := filepath.Join(dir, "origin.key")
	certB, _ := genPairPEM(t, "legacy.example.com", env.now.Add(90*24*time.Hour))
	writeTestFile(t, origin, certB)
	writeTestFile(t, originKey, "ORIGIN-KEY-PEM")
	env.writeConf(t, "sites-enabled", "legacy.conf",
		"server {\n    listen 80;\n    server_name legacy.example.com;\n"+
			"    ssl_certificate "+filepath.ToSlash(origin)+";\n"+
			"    ssl_certificate_key "+filepath.ToSlash(originKey)+";\n}\n")
	idB, err := env.svc.store.Cert().Create(ctx, storesitemgmt.Certificate{
		PrimaryDomain: "legacy.example.com", Domains: []string{"legacy.example.com"},
		Source: storesitemgmt.SourceImported, Status: storesitemgmt.StatusValid,
		OriginPath: &origin,
	})
	if err != nil {
		t.Fatal(err)
	}
	rec, err = env.svc.GetForPanelInstall(ctx, idB)
	if err != nil {
		t.Fatalf("get imported: %v", err)
	}
	if rec.Source != storesitemgmt.SourceImported || rec.CertPEM != certB ||
		rec.KeyPEM != "ORIGIN-KEY-PEM" || rec.Status != storesitemgmt.StatusValid {
		t.Fatalf("imported record = %+v", rec)
	}

	// 行不存在 → CERT_001（消费方复用登记）。
	_, err = env.svc.GetForPanelInstall(ctx, 99999)
	wantSymbol(t, err, "CERT_001")

	// 私钥材料缺失 → 明确错误（面板侧映射 PANEL_015）。
	if err := removeTestFile(t, keyFile); err != nil {
		t.Fatal(err)
	}
	_, err = env.svc.GetForPanelInstall(ctx, idA)
	if err == nil || !strings.Contains(err.Error(), "读取私钥文件失败") {
		t.Fatalf("missing key err = %v", err)
	}
	// 证书材料缺失 → 明确错误。
	if err := removeTestFile(t, storage); err != nil {
		t.Fatal(err)
	}
	_, err = env.svc.GetForPanelInstall(ctx, idA)
	if err == nil || !strings.Contains(err.Error(), "读取证书文件失败") {
		t.Fatalf("missing cert err = %v", err)
	}
}

// TestReplaceSyncsInstalledPanelCert 已安装到面板的导入证书被替换后，
// 回写通道拿到的是替换前的指纹；没装到面板的不回写。
func TestReplaceSyncsInstalledPanelCert(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	origDir := filepath.Join(env.gw.root, "imported")
	if err := os.MkdirAll(origDir, 0o755); err != nil {
		t.Fatal(err)
	}
	origPath := filepath.Join(origDir, "old.pem")
	oldPEM, _ := genPairPEM(t, "i.example.com", env.now.Add(60*24*time.Hour))
	if err := os.WriteFile(origPath, []byte(oldPEM), 0o644); err != nil {
		t.Fatal(err)
	}
	id, err := env.store.Cert().Create(ctx, storesitemgmt.Certificate{
		PrimaryDomain: "i.example.com", Domains: []string{"i.example.com"},
		Source: storesitemgmt.SourceImported, Status: storesitemgmt.StatusValid,
		OriginPath: &origPath,
	})
	if err != nil {
		t.Fatal(err)
	}
	row, err := env.store.Cert().GetByID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	fp := env.svc.certFileFingerprint(row)
	if fp == "" {
		t.Fatal("old cert fingerprint empty")
	}
	sync := &recordingPanelSync{}
	env.svc.panelFP = &fakePanelFP{fp: fp}
	env.svc.SetPanelCertSync(sync)

	nextPEM := selfSignedPEM(t, "i.example.com", 90)
	if _, err := env.svc.CertReplace(ctx, adminActor(), CertReplaceRequest{CertID: id, CertPEM: nextPEM}); err != nil {
		t.Fatalf("replace: %v", err)
	}
	if len(sync.calls) != 1 || sync.calls[0].id != id || sync.calls[0].fp != fp ||
		sync.calls[0].trigger != "replace" || sync.calls[0].user != adminActorName {
		t.Fatalf("sync calls = %+v", sync.calls)
	}

	// 指纹对不上：替换成功，但不回写。
	env.svc.panelFP = &fakePanelFP{fp: "deadbeef"}
	third := selfSignedPEM(t, "i.example.com", 80)
	if _, err := env.svc.CertReplace(ctx, adminActor(), CertReplaceRequest{CertID: id, CertPEM: third}); err != nil {
		t.Fatalf("replace unmatched: %v", err)
	}
	if len(sync.calls) != 1 {
		t.Fatalf("unmatched replace must not sync, calls = %+v", sync.calls)
	}
}

// TestRenewSyncsInstalledPanelCert 自动/手动续期走同一条 renewCertWith：
// 续期前指纹与面板一致时，成功后续写；不一致不回写。
func TestRenewSyncsInstalledPanelCert(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	full, _ := env.svc.certStoragePaths("renew-panel.example.com")
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	oldPEM, _ := genPairPEM(t, "renew-panel.example.com", env.now.Add(5*24*time.Hour))
	if err := os.WriteFile(full, []byte(oldPEM), 0o644); err != nil {
		t.Fatal(err)
	}
	row := storesitemgmt.Certificate{
		PrimaryDomain: "renew-panel.example.com", Domains: []string{"renew-panel.example.com"},
		Source: storesitemgmt.SourceAcme, Status: storesitemgmt.StatusValid,
		Challenge:   strpLocal(storesitemgmt.ChallengeHTTP01),
		NotAfter:    tmPtr(env.now.Add(5 * 24 * time.Hour)),
		StoragePath: &full,
	}
	id, err := env.store.Cert().Create(ctx, row)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := env.store.Cert().GetByID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	fp := env.svc.certFileFingerprint(stored)
	if fp == "" {
		t.Fatal("fingerprint empty")
	}
	sync := &recordingPanelSync{}
	env.svc.panelFP = &fakePanelFP{fp: fp}
	env.svc.SetPanelCertSync(sync)
	env.acmeGw.res = issueResult(env.now.Add(90 * 24 * time.Hour))

	if _, err := env.svc.CertRenew(ctx, adminActor(), id); err != nil {
		t.Fatalf("renew: %v", err)
	}
	if len(sync.calls) != 1 || sync.calls[0].id != id || sync.calls[0].fp != fp || sync.calls[0].trigger != "renew" {
		t.Fatalf("sync calls = %+v", sync.calls)
	}

	env.svc.panelFP = &fakePanelFP{fp: "not-this"}
	env.acmeGw.res = issueResult(env.now.Add(100 * 24 * time.Hour))
	if _, err := env.svc.CertRenew(ctx, adminActor(), id); err != nil {
		t.Fatalf("renew unmatched: %v", err)
	}
	if len(sync.calls) != 1 {
		t.Fatalf("unmatched renew must not sync, calls = %+v", sync.calls)
	}
}
