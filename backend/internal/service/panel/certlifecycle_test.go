package panel

// v3.4 面板证书生命周期增量测试（D-P26，F1~F8）：防重按域名（F2）、
// cert/status 的 domainMismatch/certDomains 三态（F1）、cert/deploy 成功与
// 四类拒绝（F3）、cert/detach 三态与幂等（F4）、detail https.bootMode/
// restartPending（F6①）、续期跳过域名不符（F7）、指纹供给（D-P26⑥）。

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	storepanel "github.com/dougong/dougong/backend/internal/store/panel"
)

// genSANCert 生成自签证书与私钥 PEM（SAN 注入；deploy/防重/指纹判定用——
// 材料真实可配对，指纹=DER SHA-256）。
func genSANCert(t *testing.T, sans []string, notAfter time.Time) (certPEM, keyPEM string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(7),
		Subject:      pkix.Name{CommonName: sans[0]},
		NotBefore:    notAfter.Add(-24 * time.Hour),
		NotAfter:     notAfter,
		DNSNames:     sans,
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create certificate: %v", err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("marshal key: %v", err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})),
		string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}))
}

// certPEMFingerprint 测试侧独立计算指纹（叶证书 DER SHA-256 小写 hex）。
func certPEMFingerprint(t *testing.T, certPEM string) string {
	t.Helper()
	cert, err := parseCertificatePEM(certPEM)
	if err != nil {
		t.Fatalf("parse cert pem: %v", err)
	}
	sum := sha256.Sum256(cert.Raw)
	return hex.EncodeToString(sum[:])
}

// seedAcmePair 直插带真实 SAN 的 acme 证书行（域名判定类测试用；lastError 非 nil
// → 经 UpdateAcmeResult 落 renew_failed，D-P13）。
func (e *acmeTestEnv) seedAcmePair(t *testing.T, sans []string, notAfter time.Time, lastError *string) (certPEM, keyPEM string) {
	t.Helper()
	certPEM, keyPEM = genSANCert(t, sans, notAfter)
	ctx := context.Background()
	err := e.svc.st.Cert().Upsert(ctx, storepanel.Cert{
		CertPEM: certPEM, KeyPEM: keyPEM, Source: storepanel.CertSourceAcme,
		Issuer: ptr("Test CA"), NotBefore: ptr(notAfter.Add(-24 * time.Hour)), NotAfter: ptr(notAfter),
	}, time.Now())
	if err != nil {
		t.Fatalf("seed acme pair: %v", err)
	}
	if lastError != nil {
		if err := e.svc.st.Cert().UpdateAcmeResult(ctx, nil, nil, nil, lastError, time.Now()); err != nil {
			t.Fatalf("seed last error: %v", err)
		}
	}
	return certPEM, keyPEM
}

// seedImportedRow 直插 imported 证书行。
func seedImportedRow(t *testing.T, svc *Service, certPEM, keyPEM string, notAfter time.Time) {
	t.Helper()
	err := svc.st.Cert().Upsert(context.Background(), storepanel.Cert{
		CertPEM: certPEM, KeyPEM: keyPEM, Source: storepanel.CertSourceImported,
		Issuer: ptr("Import CA"), NotBefore: ptr(notAfter.Add(-24 * time.Hour)), NotAfter: ptr(notAfter),
	}, time.Now())
	if err != nil {
		t.Fatalf("seed imported row: %v", err)
	}
}

// fakeCertRecordReader PanelCertRecordReader 桩（记录 certID；可注入错误）。
type fakeCertRecordReader struct {
	rec    PanelInstallRecord
	err    error
	calls  int
	certID int64
}

func (f *fakeCertRecordReader) GetForPanelInstall(_ context.Context, certID int64) (PanelInstallRecord, error) {
	f.calls++
	f.certID = certID
	if f.err != nil {
		return PanelInstallRecord{}, f.err
	}
	return f.rec, nil
}

// ---- 防重按域名（F2/D-P26②）----

func TestRequestCertGuardDomainAware(t *testing.T) {
	env := newAcmeTestEnv(t, testConf)
	ctx := context.Background()
	now := time.Now()
	env.bindDomain(t, "panel.example.com")
	env.acme.result = issueResultOf(now)

	// 域名不符（证书 SAN=旧域名）→ 放行替换式重签（不 PANEL_011）。
	oldPEM, _ := env.seedAcmePair(t, []string{"old.example.com"}, now.Add(60*24*time.Hour), nil)
	if oldPEM == "" {
		t.Fatal("seed")
	}
	if _, err := env.svc.RequestCert(ctx, adminActor()); err != nil {
		t.Fatalf("mismatched cert must allow re-request: %v", err)
	}
	if env.acme.calls != 1 || env.acme.domains[0] != "panel.example.com" {
		t.Fatalf("issuance calls=%d domains=%v", env.acme.calls, env.acme.domains)
	}

	// 同域名覆盖（SAN 含绑定域名）且 valid → PANEL_011（防重仍生效）。
	env.seedAcmePair(t, []string{"panel.example.com"}, now.Add(60*24*time.Hour), nil)
	_, err := env.svc.RequestCert(ctx, adminActor())
	wantSymbol(t, err, "PANEL_011")

	// 材料不可解析（SAN 未知）不满足「覆盖绑定域名」→ 不拦截（放行）。
	env.seedAcmeCert(t, now.Add(60*24*time.Hour), nil)
	if _, err := env.svc.RequestCert(ctx, adminActor()); err != nil {
		t.Fatalf("unknown-SAN cert must not block re-request: %v", err)
	}
}

// ---- cert/status 扩展（F1/D-P26①）----

func TestCertStatusDomainFields(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	now := time.Now()
	certPEM, keyPEM := genSANCert(t, []string{"old.example.com", "alt.example.com"}, now.Add(60*24*time.Hour))
	seedImportedRow(t, svc, certPEM, keyPEM, now.Add(60*24*time.Hour))

	// 相符：SAN 含绑定域名 → mismatch=false，certDomains 全集下发。
	bind := "old.example.com"
	bindForTest(t, svc, &bind)
	res, err := svc.CertStatus(ctx)
	if err != nil {
		t.Fatalf("cert status: %v", err)
	}
	if res.BindDomain == nil || *res.BindDomain != "old.example.com" {
		t.Fatalf("bindDomain = %v", res.BindDomain)
	}
	if res.Cert == nil || res.Cert.DomainMismatch {
		t.Fatalf("mismatch = %+v", res.Cert)
	}
	if len(res.Cert.CertDomains) != 2 || res.Cert.CertDomains[0] != "old.example.com" ||
		res.Cert.CertDomains[1] != "alt.example.com" {
		t.Fatalf("certDomains = %v", res.Cert.CertDomains)
	}

	// 不符：换绑定域名 → mismatch=true（「证书属于旧域名」）。
	bind = "new.example.com"
	bindForTest(t, svc, &bind)
	res, err = svc.CertStatus(ctx)
	if err != nil {
		t.Fatalf("cert status: %v", err)
	}
	if res.Cert == nil || !res.Cert.DomainMismatch {
		t.Fatalf("mismatch must be true: %+v", res.Cert)
	}

	// 未绑定：bindDomain=null 视为相符（mismatch=false）、bindDomain=null。
	bindForTest(t, svc, nil)
	res, err = svc.CertStatus(ctx)
	if err != nil {
		t.Fatalf("cert status: %v", err)
	}
	if res.BindDomain != nil {
		t.Fatalf("bindDomain must be null: %v", res.BindDomain)
	}
	if res.Cert == nil || res.Cert.DomainMismatch {
		t.Fatalf("unbound must count as matching: %+v", res.Cert)
	}

	// 无证书行：cert=null（domainMismatch 恒 false）。
	if err := svc.st.Cert().Delete(ctx); err != nil {
		t.Fatalf("delete cert: %v", err)
	}
	res, err = svc.CertStatus(ctx)
	if err != nil {
		t.Fatalf("cert status: %v", err)
	}
	if res.Cert != nil {
		t.Fatalf("cert must be null: %+v", res.Cert)
	}
}

// bindForTest 直改绑定域名（""=解绑）。
func bindForTest(t *testing.T, svc *Service, domain *string) {
	t.Helper()
	ch := storepanel.ConfigChanges{}
	if domain == nil {
		empty := ""
		ch.BindDomain = &empty
	} else {
		ch.BindDomain = domain
	}
	if err := svc.withTx(context.Background(), func(tx *storepanel.TxStore) error {
		return tx.Config().Update(context.Background(), ch, time.Now())
	}); err != nil {
		t.Fatalf("bind for test: %v", err)
	}
}

// ---- cert/deploy（F3/D-P26③）----

func TestCertDeploySuccess(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	now := time.Now()
	bind := "panel.example.com"
	bindForTest(t, svc, &bind)

	reader := &fakeCertRecordReader{}
	svc.SetCertRecordReader(reader)

	// acme 证书安装：panel_cert 整行替换 + https_mode=acme + 审计 + restartRequired。
	certPEM, keyPEM := genSANCert(t, []string{"panel.example.com"}, now.Add(60*24*time.Hour))
	reader.rec = PanelInstallRecord{
		Source: "acme", Domains: []string{"panel.example.com"}, Status: "valid",
		CertPEM: certPEM, KeyPEM: keyPEM,
	}
	res, err := svc.CertDeploy(ctx, adminActor(), 7)
	if err != nil {
		t.Fatalf("deploy: %v", err)
	}
	if reader.calls != 1 || reader.certID != 7 {
		t.Fatalf("reader calls=%d id=%d", reader.calls, reader.certID)
	}
	if res.Cert.Source != "acme" || res.Cert.Status != "valid" || res.HTTPSMode != "acme" {
		t.Fatalf("result = %+v", res)
	}
	if !res.RestartRequired { // 启动时模式=off（Bootstrap 记录），联动 acme ≠ off
		t.Fatalf("restartRequired must be true (boot off → acme)")
	}
	row, err := svc.st.Cert().Get(ctx)
	if err != nil || row.CertPEM != certPEM || row.KeyPEM != keyPEM || row.Source != "acme" || row.LastError != nil {
		t.Fatalf("cert row = %+v (%v)", row, err)
	}
	cfg, err := svc.st.Config().Get(ctx)
	if err != nil || cfg.HTTPSMode != storepanel.HTTPSModeAcme {
		t.Fatalf("https_mode = %v (%v)", cfg.HTTPSMode, err)
	}
	detail := lastAuditDetail(t, db, ActionPanelCertDeployed)
	for _, sub := range []string{`"certId":7`, `"source":"acme"`, `"httpsModeBefore":"off"`, `"httpsModeAfter":"acme"`} {
		if !strings.Contains(detail, sub) {
			t.Fatalf("audit detail missing %s: %s", sub, detail)
		}
	}

	// imported 证书安装：source 随行 → imported、https_mode=imported。
	impPEM, impKey := genSANCert(t, []string{"panel.example.com", "alt.example.com"}, now.Add(30*24*time.Hour))
	reader.rec = PanelInstallRecord{
		Source: "imported", Domains: []string{"panel.example.com", "alt.example.com"}, Status: "expiring_soon",
		CertPEM: impPEM, KeyPEM: impKey,
	}
	res, err = svc.CertDeploy(ctx, adminActor(), 9)
	if err != nil {
		t.Fatalf("deploy imported: %v", err)
	}
	if res.Cert.Source != "imported" || res.HTTPSMode != "imported" || !res.RestartRequired {
		t.Fatalf("imported result = %+v", res)
	}
	cfg, err = svc.st.Config().Get(ctx)
	if err != nil || cfg.HTTPSMode != storepanel.HTTPSModeImported {
		t.Fatalf("https_mode imported = %v (%v)", cfg.HTTPSMode, err)
	}
	// 未绑定域名：视为相符，可安装（bindDomain=null 不产生域名拒绝态）。
	bindForTest(t, svc, nil)
	reader.rec.Domains = []string{"anything.example.com"}
	if _, err := svc.CertDeploy(ctx, adminActor(), 9); err != nil {
		t.Fatalf("deploy with unbound domain must pass: %v", err)
	}
}

func TestCertDeployRejections(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	now := time.Now()
	bind := "panel.example.com"
	bindForTest(t, svc, &bind)

	// ① 行不存在 → CERT_001（site-mgmt 码族复用）。
	reader := &fakeCertRecordReader{err: errcode.ErrCertNotFound}
	svc.SetCertRecordReader(reader)
	_, err := svc.CertDeploy(ctx, adminActor(), 404)
	wantSymbol(t, err, "CERT_001")

	// ② 状态不可用（expired）→ PANEL_015。
	goodPEM, goodKey := genSANCert(t, []string{"panel.example.com"}, now.Add(60*24*time.Hour))
	reader.err = nil
	reader.rec = PanelInstallRecord{Source: "acme", Status: "expired", CertPEM: goodPEM, KeyPEM: goodKey}
	_, err = svc.CertDeploy(ctx, adminActor(), 1)
	wantSymbol(t, err, "PANEL_015")

	// ③ 材料/配对不可用 → PANEL_015。
	reader.rec = PanelInstallRecord{Source: "acme", Status: "valid",
		CertPEM: goodPEM, KeyPEM: "NOT-A-KEY"}
	_, err = svc.CertDeploy(ctx, adminActor(), 1)
	wantSymbol(t, err, "PANEL_015")

	// ④ 域名不覆盖 → PANEL_015，data={certDomains, bindDomain}。
	misPEM, misKey := genSANCert(t, []string{"old.example.com", "a.example.com"}, now.Add(60*24*time.Hour))
	reader.rec = PanelInstallRecord{Source: "imported", Status: "valid", CertPEM: misPEM, KeyPEM: misKey}
	_, err = svc.CertDeploy(ctx, adminActor(), 2)
	wantSymbol(t, err, "PANEL_015")
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatal("want errcode")
	}
	d := ec.Data().(InstallableCertData)
	if d.BindDomain == nil || *d.BindDomain != "panel.example.com" ||
		len(d.CertDomains) != 2 || d.CertDomains[0] != "old.example.com" {
		t.Fatalf("PANEL_015 data = %+v", d)
	}

	// ⑤ 读取通道未装配 → fail-closed PANEL_015（bindDomain=null 形态）。
	bindForTest(t, svc, nil)
	bare := New(svc.st)
	if _, err := bare.CertDeploy(ctx, adminActor(), 3); err == nil {
		t.Fatal("unwired reader must fail closed")
	} else if !errors.As(err, &ec) || ec.Symbol() != "PANEL_015" {
		t.Fatalf("unwired reader err = %v", err)
	}
}

// ---- cert/detach（F4/D-P26④）----

func TestCertDetachStates(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	now := time.Now()
	svc.SetBootHTTPSMode("acme") // 模拟进程以 TLS 启动（restartRequired=true 形态）

	// 常规：有行（imported）+ https_mode=acme（模拟换证后残留）→ 解除。
	certPEM, keyPEM := genSANCert(t, []string{"panel.example.com"}, now.Add(24*time.Hour))
	seedImportedRow(t, svc, certPEM, keyPEM, now.Add(24*time.Hour))
	bindForTest(t, svc, nil)
	if err := svc.withTx(ctx, func(tx *storepanel.TxStore) error {
		mode := storepanel.HTTPSModeAcme
		return tx.Config().Update(ctx, storepanel.ConfigChanges{HTTPSMode: &mode}, now)
	}); err != nil {
		t.Fatal(err)
	}
	res, err := svc.CertDetach(ctx, adminActor())
	if err != nil {
		t.Fatalf("detach: %v", err)
	}
	if res.HTTPSMode != "off" || !res.RestartRequired { // off ≠ boot(acme) → 待重启
		t.Fatalf("result = %+v", res)
	}
	if _, gerr := svc.st.Cert().Get(ctx); !errors.Is(gerr, sql.ErrNoRows) {
		t.Fatalf("cert row must be deleted, got %v", gerr)
	}
	cfg, gerr := svc.st.Config().Get(ctx)
	if gerr != nil || cfg.HTTPSMode != storepanel.HTTPSModeOff {
		t.Fatalf("mode = %v (%v)", cfg.HTTPSMode, gerr)
	}
	detail := lastAuditDetail(t, db, ActionPanelCertDetached)
	if !strings.Contains(detail, `"httpsModeBefore":"acme"`) {
		t.Fatalf("audit detail = %s", detail)
	}

	// 幂等：无行且已 off → 零写零审计（响应如实：off ≠ boot → restartRequired=true）。
	before := countAudit(t, db, ActionPanelCertDetached)
	res, err = svc.CertDetach(ctx, adminActor())
	if err != nil {
		t.Fatalf("detach idempotent: %v", err)
	}
	if !res.RestartRequired { // boot 仍 acme：待重启态如实
		t.Fatalf("restartRequired must follow boot mode: %+v", res)
	}
	if after := countAudit(t, db, ActionPanelCertDetached); after != before {
		t.Fatalf("idempotent detach must not audit (%d→%d)", before, after)
	}

	// 残留态：无行但 mode=acme → 仅置 off 并审计。
	if err := svc.withTx(ctx, func(tx *storepanel.TxStore) error {
		mode := storepanel.HTTPSModeAcme
		return tx.Config().Update(ctx, storepanel.ConfigChanges{HTTPSMode: &mode}, now)
	}); err != nil {
		t.Fatal(err)
	}
	res, err = svc.CertDetach(ctx, adminActor())
	if err != nil {
		t.Fatalf("detach residual: %v", err)
	}
	if res.HTTPSMode != "off" {
		t.Fatalf("residual result = %+v", res)
	}
	if after := countAudit(t, db, ActionPanelCertDetached); after != before+1 {
		t.Fatalf("residual detach must audit (%d→%d)", before, after+1)
	}
}

// ---- detail https.bootMode / restartPending（F6①）----

func TestDetailHTTPSBootAndRestartPending(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	actor := adminActor()

	// 启动时模式 off（Bootstrap 记录）→ detail.https.bootMode=off、restartPending=false。
	d, err := svc.Detail(ctx, "")
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	if d.HTTPS.BootMode != "off" || d.HTTPS.RestartPending {
		t.Fatalf("https view = %+v", d.HTTPS)
	}
	// 切 self_signed：配置即时保存、监听随重启生效 → restartPending=true。
	if _, err := svc.UpdateConfig(ctx, actor, UpdateConfigRequest{HTTPSMode: ptr("self_signed")}); err != nil {
		t.Fatalf("update https mode: %v", err)
	}
	d, err = svc.Detail(ctx, "")
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	if d.HTTPS.Mode != "self_signed" || d.HTTPS.BootMode != "off" || !d.HTTPS.RestartPending {
		t.Fatalf("pending view = %+v", d.HTTPS)
	}
}

// ---- 续期跳过域名不符（F7/D-P26④）----

func TestRenewalSkipsMismatchedDomain(t *testing.T) {
	env := newAcmeTestEnv(t, testConf)
	ctx := context.Background()
	now := time.Now()
	env.bindDomain(t, "new.example.com")
	// expiring_soon 且 SAN=旧域名 → 不发起续期、不落 last_error。
	expiring := now.Add(10 * 24 * time.Hour)
	env.seedAcmePair(t, []string{"old.example.com"}, expiring, nil)
	env.acme.result = issueResultOf(now)

	env.svc.runPanelRenewalPass(ctx)
	if env.acme.calls != 0 {
		t.Fatalf("mismatched cert must skip renewal (calls=%d)", env.acme.calls)
	}
	row, err := env.svc.st.Cert().Get(ctx)
	if err != nil || row.LastError != nil {
		t.Fatalf("skip must not record last_error: %+v (%v)", row.LastError, err)
	}

	// 域名相符（SAN 含绑定域名）→ 正常发起。
	bind := "old.example.com"
	bindForTest(t, env.svc, &bind)
	env.svc.runPanelRenewalPass(ctx)
	if env.acme.calls != 1 {
		t.Fatalf("matching cert must renew (calls=%d)", env.acme.calls)
	}
}

// ---- 指纹供给（D-P26⑥）----

func TestCurrentPanelCertFingerprint(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	// 无行 → 空串。
	fp, err := svc.CurrentPanelCertFingerprint(ctx)
	if err != nil || fp != "" {
		t.Fatalf("empty = %q, %v", fp, err)
	}
	// 有行 → 叶证书 DER SHA-256。
	now := time.Now()
	certPEM, keyPEM := genSANCert(t, []string{"panel.example.com"}, now.Add(24*time.Hour))
	seedImportedRow(t, svc, certPEM, keyPEM, now.Add(24*time.Hour))
	fp, err = svc.CurrentPanelCertFingerprint(ctx)
	if err != nil {
		t.Fatalf("fingerprint: %v", err)
	}
	if want := certPEMFingerprint(t, certPEM); fp != want {
		t.Fatalf("fingerprint = %s, want %s", fp, want)
	}
	// 材料不可解析 → 空串（不虚构）。
	if err := svc.st.Cert().Upsert(ctx, storepanel.Cert{
		CertPEM: "BROKEN", KeyPEM: "BROKEN", Source: storepanel.CertSourceAcme,
	}, time.Now()); err != nil {
		t.Fatal(err)
	}
	fp, err = svc.CurrentPanelCertFingerprint(ctx)
	if err != nil || fp != "" {
		t.Fatalf("broken pem = %q, %v", fp, err)
	}
}

// TestSyncIfFingerprint 网站证书续期/替换后的回写：指纹仍一致才覆盖材料，
// 已换成别的证书或调用方没带指纹则不动。
func TestSyncIfFingerprint(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	now := time.Now()
	oldPEM, oldKey := genSANCert(t, []string{"panel.example.com"}, now.Add(20*24*time.Hour))
	seedImportedRow(t, svc, oldPEM, oldKey, now.Add(20*24*time.Hour))
	oldFP := certPEMFingerprint(t, oldPEM)

	newPEM, newKey := genSANCert(t, []string{"panel.example.com"}, now.Add(80*24*time.Hour))
	reader := &fakeCertRecordReader{rec: PanelInstallRecord{
		Source: "acme", Status: "valid", CertPEM: newPEM, KeyPEM: newKey,
		Domains: []string{"panel.example.com"},
	}}
	svc.SetCertRecordReader(reader)

	if err := svc.SyncIfFingerprint(ctx, 7, oldFP, adminActor(), "renew"); err != nil {
		t.Fatalf("sync: %v", err)
	}
	if reader.calls != 1 || reader.certID != 7 {
		t.Fatalf("reader calls=%d id=%d", reader.calls, reader.certID)
	}
	row, err := svc.st.Cert().Get(ctx)
	if err != nil || row.CertPEM != newPEM || row.KeyPEM != newKey || row.Source != "acme" {
		t.Fatalf("synced row = %+v (%v)", row, err)
	}
	cfg, err := svc.st.Config().Get(ctx)
	if err != nil || cfg.HTTPSMode != storepanel.HTTPSModeAcme {
		t.Fatalf("https_mode = %v (%v)", cfg.HTTPSMode, err)
	}
	detail := lastAuditDetail(t, db, ActionPanelCertUpdated)
	for _, sub := range []string{`"certId":7`, `"trigger":"renew"`, `"source":"acme"`} {
		if !strings.Contains(detail, sub) {
			t.Fatalf("audit detail missing %s: %s", sub, detail)
		}
	}
	var source string
	if err := db.QueryRow(`SELECT source FROM audit_log WHERE action = ? ORDER BY id DESC LIMIT 1`, ActionPanelCertUpdated).Scan(&source); err != nil {
		t.Fatal(err)
	}
	if source != "web" {
		t.Fatalf("audit source = %s, want web", source)
	}

	// 指纹已不是回写前那张：跳过，材料保持刚才写入的新证书。
	reader.calls = 0
	if err := svc.SyncIfFingerprint(ctx, 7, oldFP, adminActor(), "replace"); err != nil {
		t.Fatalf("stale fingerprint sync: %v", err)
	}
	if reader.calls != 0 {
		t.Fatalf("stale fingerprint must not read site cert, calls=%d", reader.calls)
	}

	// 空指纹：调用方表示当时没装在面板上。
	if err := svc.SyncIfFingerprint(ctx, 7, "", adminActor(), "renew"); err != nil {
		t.Fatalf("empty fingerprint: %v", err)
	}
	if reader.calls != 0 {
		t.Fatalf("empty fingerprint must not read site cert")
	}
}
