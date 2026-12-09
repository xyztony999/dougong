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

	storesitemgmt "github.com/dougong/dougong/internal/store/sitemgmt"
)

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
