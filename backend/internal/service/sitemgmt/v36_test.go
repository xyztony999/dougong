package sitemgmt

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	storesitemgmt "github.com/dougong/dougong/backend/internal/store/sitemgmt"
)

func v36Err(t *testing.T, err error, symbol string) *errcode.Error {
	t.Helper()
	wantSymbol(t, err, symbol)
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatalf("not errcode: %v", err)
	}
	return ec
}

// v0.8.1 B3 网站管理增强（api-site-mgmt.md v3.6）：证书导出 / 安全响应头逐项
// 自定义 / TLS 与 OCSP / 多 Web 服务器适配 / 未加载配置块迁移。

type v36Fixture struct {
	apacheRoot  string
	caddyRoot   string
	apacheBin   string
	caddyBin    string
	resolvPath  string
	validateBad bool
	calls       []string
	sysd        *fakePoolSysd
}

func writeExecutableFile(t *testing.T, dir, name string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func setupV36Env(t *testing.T) (*testEnv, *v36Fixture) {
	t.Helper()
	env := newEnv(t)
	fx := &v36Fixture{}
	binDir := t.TempDir()
	fx.apacheBin = writeExecutableFile(t, binDir, "apache2ctl")
	fx.caddyBin = writeExecutableFile(t, binDir, "caddy")
	fx.apacheRoot = t.TempDir()
	if err := os.MkdirAll(filepath.Join(fx.apacheRoot, "sites-enabled"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(fx.apacheRoot, "apache2.conf"),
		"IncludeOptional sites-enabled/*.conf\n")
	fx.caddyRoot = t.TempDir()
	if err := os.MkdirAll(filepath.Join(fx.caddyRoot, "conf.d"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(fx.caddyRoot, "Caddyfile"), "import conf.d/*.caddy\n")
	fx.resolvPath = filepath.Join(t.TempDir(), "resolv.conf")
	writeTestFile(t, fx.resolvPath, "nameserver 203.0.113.53\nnameserver ::1\n")
	fx.sysd = &fakePoolSysd{}
	env.svc.sysd = fx.sysd
	env.svc.webServers = newWebServerRegistry(env.svc, Options{
		DataDir:   env.dataDir,
		ApacheBin: fx.apacheBin, ApacheConfRoot: fx.apacheRoot,
		CaddyBin: fx.caddyBin, CaddyConfRoot: fx.caddyRoot,
		ResolvConfPath: fx.resolvPath,
		WebServerCommand: func(_ context.Context, bin string, args []string) (string, int, error) {
			fx.calls = append(fx.calls, filepath.Base(bin)+" "+strings.Join(args, " "))
			if len(args) > 0 && (args[0] == "-v" || args[0] == "version") {
				if strings.Contains(bin, "caddy") {
					return "v2.8.4 h1:test", 0, nil
				}
				return "Server version: Apache/2.4.58 (Unix)", 0, nil
			}
			if fx.validateBad {
				return "syntax error on line 3", 1, nil
			}
			return "Syntax OK", 0, nil
		},
		LookPath: func(file string) (string, error) { return "/usr/sbin/" + file, nil },
	})
	env.svc.resolvConf = fx.resolvPath
	return env, fx
}

func findSiteItem(list *SiteListData, primary string) *SiteItem {
	for i := range list.Items {
		if len(list.Items[i].ServerNames) > 0 && list.Items[i].ServerNames[0] == primary {
			return &list.Items[i]
		}
	}
	return nil
}

func TestV36WebServersProbeAndLifecycle(t *testing.T) {
	env, fx := setupV36Env(t)
	ctx := context.Background()
	siteRoot := t.TempDir()
	writeTestFile(t, filepath.Join(siteRoot, "index.html"), "hello")

	list, err := env.svc.ListSites(ctx, "")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list.WebServers) != 3 {
		t.Fatalf("webServers len = %d", len(list.WebServers))
	}
	for i, want := range []string{"nginx", "apache", "caddy"} {
		if list.WebServers[i].Type != want {
			t.Fatalf("webServers[%d].type = %s want %s", i, list.WebServers[i].Type, want)
		}
		if !list.WebServers[i].Available || list.WebServers[i].Reason != nil || list.WebServers[i].ConfigRoot == nil {
			t.Fatalf("webServers[%d] = %+v", i, list.WebServers[i])
		}
		if len(list.WebServers[i].Capabilities) != 16 {
			t.Fatalf("capabilities keys = %d", len(list.WebServers[i].Capabilities))
		}
	}
	apCaps := list.WebServers[1].Capabilities
	if !apCaps["create"] || !apCaps["static"] || !apCaps["reverse_proxy"] || !apCaps["enable_disable"] ||
		!apCaps["proxy_update"] || !apCaps["cert_deploy"] || !apCaps["delete"] || !apCaps["reload"] {
		t.Fatalf("apache capabilities missing true keys: %+v", apCaps)
	}
	if apCaps["php_fpm"] || apCaps["tls"] || apCaps["ocsp"] || apCaps["security_headers"] ||
		apCaps["source_edit"] || apCaps["basic_edit"] || apCaps["log_tail"] || apCaps["migrate"] {
		t.Fatalf("apache capabilities must be false: %+v", apCaps)
	}
	if list.WebServers[0].Capabilities["php_fpm"] != true || list.WebServers[0].Capabilities["migrate"] != true {
		t.Fatalf("nginx capabilities = %+v", list.WebServers[0].Capabilities)
	}

	// invalid webServer → AUTH_012 field=webServer。
	_, err = env.svc.CreateSite(ctx, adminActor(), CreateSiteRequest{
		Type: SiteTypeStatic, ServerNames: []string{"bad.example.com"}, Listen: "80", Root: siteRoot, WebServer: "iis"})
	wantSymbol(t, err, "AUTH_012")
	if f := fieldNameOf(t, err); f != "webServer" {
		t.Fatalf("field = %s want webServer", f)
	}
	// Apache php_fpm → SITE_029 capability=php_fpm。
	_, err = env.svc.CreateSite(ctx, adminActor(), CreateSiteRequest{
		Type: SiteTypePHPFPM, ServerNames: []string{"php.example.com"}, Listen: "80", PoolName: "www", WebServer: "apache"})
	d := errDataOf(t, err, "SITE_029")
	if d["capability"] != "php_fpm" || d["backend"] != "apache" {
		t.Fatalf("SITE_029 data = %+v", d)
	}

	// Apache 静态站点创建。
	apData, err := env.svc.CreateSite(ctx, adminActor(), CreateSiteRequest{
		Type: SiteTypeStatic, ServerNames: []string{"a.example.com", "www.a.example.com"},
		Listen: "80", Root: siteRoot, WebServer: "apache"})
	if err != nil {
		t.Fatalf("create apache site: %v", err)
	}
	apFile := filepath.Join(fx.apacheRoot, "sites-enabled", "dougong-a.example.com.conf")
	if apData.WebServer != "apache" || filepath.Clean(apData.SourceFile) != filepath.Clean(apFile) {
		t.Fatalf("apache create data = %+v", apData)
	}
	if content := readConf(t, apFile); !strings.Contains(content, "# dougong: site type=static webServer=apache") ||
		!strings.Contains(content, "ServerName a.example.com") {
		t.Fatalf("apache file = %s", content)
	}
	if len(fx.sysd.restarts) == 0 || fx.sysd.restarts[0] != "apache2.service" {
		t.Fatalf("sysd restarts = %v", fx.sysd.restarts)
	}

	// Caddy 反代站点创建。
	caddyData, err := env.svc.CreateSite(ctx, adminActor(), CreateSiteRequest{
		Type: SiteTypeReverseProx, ServerNames: []string{"b.example.com"}, Listen: "8080",
		Upstream: "http://127.0.0.1:9000", WebServer: "caddy"})
	if err != nil {
		t.Fatalf("create caddy site: %v", err)
	}
	caddyFile := filepath.Join(fx.caddyRoot, "conf.d", "dougong-b.example.com.caddy")
	if caddyData.WebServer != "caddy" || filepath.Clean(caddyData.SourceFile) != filepath.Clean(caddyFile) {
		t.Fatalf("caddy create data = %+v", caddyData)
	}
	if content := readConf(t, caddyFile); !strings.Contains(content, "reverse_proxy http://127.0.0.1:9000") {
		t.Fatalf("caddy file = %s", content)
	}

	// 列表覆盖两后端：webServer/loaded=true/origin=panel/siteType。
	list, err = env.svc.ListSites(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	apItem := findSiteItem(list, "a.example.com")
	if apItem == nil || apItem.WebServer != "apache" || apItem.Loaded == nil || !*apItem.Loaded ||
		apItem.Origin != SiteOriginPanel || apItem.SiteType == nil || *apItem.SiteType != SiteTypeStatic {
		t.Fatalf("apache item = %+v", apItem)
	}
	if len(apItem.Blocks) != 1 || apItem.Blocks[0].WebServer != "apache" {
		t.Fatalf("apache blocks = %+v", apItem.Blocks)
	}
	caddyItem := findSiteItem(list, "b.example.com")
	if caddyItem == nil || caddyItem.WebServer != "caddy" || caddyItem.Proxy == nil ||
		caddyItem.Proxy.Upstream != "http://127.0.0.1:9000" {
		t.Fatalf("caddy item = %+v", caddyItem)
	}

	// 跨后端防重：同域名+端口 → SITE_005 data.webServer 命中后端。
	_, err = env.svc.CreateSite(ctx, adminActor(), CreateSiteRequest{
		Type: SiteTypeStatic, ServerNames: []string{"b.example.com"}, Listen: "8080", Root: siteRoot})
	ecDup := v36Err(t, err, "SITE_005")
	dup := ecDup.Data().(ExistingSiteData)
	if dup.WebServer != "caddy" {
		t.Fatalf("SITE_005 data = %+v", dup)
	}

	// 迁移不支持外部后端（SITE_031 unsupported_backend）。
	_, err = env.svc.MigrateConfig(ctx, adminActor(), MigrateConfigRequest{SiteID: apData.SiteID})
	if dd := errDataOf(t, err, "SITE_031"); dd["reason"] != "unsupported_backend" || dd["otherBackend"] != "apache" {
		t.Fatalf("migrate external data = %+v", dd)
	}

	// 详情：非 nginx tls=null、securityHeaders 空态 items=[]、无 PHP。
	det, err := env.svc.SiteDetail(ctx, apData.SiteID)
	if err != nil {
		t.Fatalf("detail apache: %v", err)
	}
	if det.WebServer != "apache" || det.Tls != nil || det.PHPVersion != nil || det.PHPPool != nil ||
		det.SecurityHeaders.Enabled || len(det.SecurityHeaders.Items) != 0 || det.Root != siteRoot {
		t.Fatalf("apache detail = %+v", det)
	}

	// 不支持的读写能力 → SITE_029。
	_, err = env.svc.UpdateSite(ctx, adminActor(), UpdateSiteRequest{SiteID: apData.SiteID, ServerNames: []string{"a.example.com"}, Listen: []string{"80"}, Root: siteRoot})
	if dd := errDataOf(t, err, "SITE_029"); dd["capability"] != "basic_edit" {
		t.Fatalf("update site cap = %+v", dd)
	}
	_, err = env.svc.ReadSource(ctx, apData.SiteID)
	if dd := errDataOf(t, err, "SITE_029"); dd["capability"] != "source_edit" {
		t.Fatalf("source cap = %+v", dd)
	}
	_, err = env.svc.TailLog(ctx, apData.SiteID, LogTypeAccess, "")
	if dd := errDataOf(t, err, "SITE_029"); dd["capability"] != "log_tail" {
		t.Fatalf("log cap = %+v", dd)
	}
	_, err = env.svc.SetSecurityHeaders(ctx, adminActor(), SecurityHeadersRequest{SiteID: apData.SiteID, Enabled: true})
	if dd := errDataOf(t, err, "SITE_029"); dd["capability"] != "security_headers" {
		t.Fatalf("security headers cap = %+v", dd)
	}
	_, err = env.svc.SetTLS(ctx, adminActor(), TLSRequest{SiteID: apData.SiteID, OCSPStapling: boolPtrTest(true)})
	if dd := errDataOf(t, err, "SITE_029"); dd["capability"] != "ocsp" {
		t.Fatalf("tls cap = %+v", dd)
	}

	// 反代参数更新（Caddy）。
	if _, err := env.svc.UpdateProxy(ctx, adminActor(), UpdateProxyRequest{
		SiteID: caddyData.SiteID, Upstream: "http://127.0.0.1:9100", HostHeader: "example.com"}); err != nil {
		t.Fatalf("update proxy caddy: %v", err)
	}
	if content := readConf(t, caddyFile); !strings.Contains(content, "reverse_proxy http://127.0.0.1:9100") {
		t.Fatalf("caddy file after proxy update = %s", content)
	}
	detC, err := env.svc.SiteDetail(ctx, caddyData.SiteID)
	if err != nil || detC.Proxy == nil || detC.Proxy.Upstream != "http://127.0.0.1:9100" || detC.Proxy.HostHeader != "example.com" {
		t.Fatalf("caddy detail after proxy = %+v err=%v", detC, err)
	}

	// 启停（Apache）：禁用后块内注释、重新启用恢复。
	if _, err := env.svc.DisableSite(ctx, adminActor(), apData.SiteID); err != nil {
		t.Fatalf("disable apache: %v", err)
	}
	disabledContent := readConf(t, apFile)
	if !strings.Contains(disabledContent, "enabled=0") || !strings.Contains(disabledContent, "# <VirtualHost") {
		t.Fatalf("disabled apache content = %s", disabledContent)
	}
	list3, _ := env.svc.ListSites(ctx, "")
	apDisabled := findSiteItem(list3, "a.example.com")
	if apDisabled == nil || apDisabled.Enabled != SiteDisabled {
		t.Fatalf("disabled apache item = %+v", apDisabled)
	}
	if _, err := env.svc.EnableSite(ctx, adminActor(), apData.SiteID); err != nil {
		t.Fatalf("enable apache: %v", err)
	}
	if content := readConf(t, apFile); strings.Contains(content, "enabled=0") || strings.Contains(content, "# <VirtualHost") {
		t.Fatalf("enabled apache content = %s", content)
	}

	// 证书部署 / 解除（Apache 适配器 + 审计 detail webServer + referencedSites webServer）。
	certDir := t.TempDir()
	certPEM, _ := genPairPEM(t, "a.example.com", env.now.Add(90*24*time.Hour))
	storage := filepath.Join(certDir, "a-fullchain.pem")
	writeTestFile(t, storage, certPEM)
	writeTestFile(t, filepath.Join(certDir, "a-key.pem"), "KEY")
	notAfter := env.now.Add(90 * 24 * time.Hour)
	challenge := storesitemgmt.ChallengeHTTP01
	certID, err := env.store.Cert().Create(ctx, storesitemgmt.Certificate{
		PrimaryDomain: "a.example.com", Domains: []string{"a.example.com"},
		Source: storesitemgmt.SourceAcme, Status: storesitemgmt.StatusValid,
		Challenge: &challenge, StoragePath: &storage, NotAfter: &notAfter,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.CertDeploy(ctx, adminActor(), CertRefRequest{CertID: certID, SiteID: apData.SiteID}); err != nil {
		t.Fatalf("cert deploy apache: %v", err)
	}
	if content := readConf(t, apFile); !strings.Contains(content, "SSLCertificateFile "+storage) {
		t.Fatalf("apache cert file = %s", content)
	}
	foundDeployAudit := false
	for _, e := range env.rec.snapshot() {
		if e.Action == AuditActionCertDeployed {
			if m, ok := e.Detail.(map[string]any); ok && m["webServer"] == "apache" {
				foundDeployAudit = true
			}
		}
	}
	if !foundDeployAudit {
		t.Fatal("cert_deployed audit missing webServer=apache")
	}
	certs, err := env.svc.CertList(ctx, "", "")
	if err != nil || len(certs.Items) != 1 || len(certs.Items[0].ReferencedSites) != 1 ||
		certs.Items[0].ReferencedSites[0].WebServer != "apache" {
		t.Fatalf("cert list referencedSites = %+v err=%v", certs, err)
	}
	if _, err := env.svc.CertUndeploy(ctx, adminActor(), CertRefRequest{CertID: certID, SiteID: apData.SiteID}); err != nil {
		t.Fatalf("cert undeploy apache: %v", err)
	}
	if content := readConf(t, apFile); strings.Contains(content, "SSLCertificateFile") {
		t.Fatalf("apache cert not removed = %s", content)
	}

	// 删除 Apache 站点（适配器删除 + 审计 detail webServer）。
	delData, err := env.svc.DeleteSite(ctx, adminActor(), SiteDeleteRequest{SiteID: apData.SiteID})
	if err != nil {
		t.Fatalf("delete apache site: %v", err)
	}
	if delData.SiteID != apData.SiteID || !delData.Reloaded || delData.BackupFile == "" {
		t.Fatalf("delete apache data = %+v", delData)
	}
	if _, err := os.Stat(apFile); !os.IsNotExist(err) {
		t.Fatalf("apache file should be removed, stat err=%v", err)
	}
	foundDeleteAudit := false
	for _, e := range env.rec.snapshot() {
		if e.Action == AuditActionSiteDeleted {
			if m, ok := e.Detail.(map[string]any); ok && m["webServer"] == "apache" {
				foundDeleteAudit = true
			}
		}
	}
	if !foundDeleteAudit {
		t.Fatal("site_deleted audit missing webServer=apache")
	}

	// 删除 Caddy 站点。
	if _, err := env.svc.DeleteSite(ctx, adminActor(), SiteDeleteRequest{SiteID: caddyData.SiteID}); err != nil {
		t.Fatalf("delete caddy site: %v", err)
	}

	// 不可用后端 → SITE_030（移除 Caddy 主配置使其 fragment_dir_not_included）。
	if err := os.Remove(filepath.Join(fx.caddyRoot, "Caddyfile")); err != nil {
		t.Fatal(err)
	}
	_, err = env.svc.CreateSite(ctx, adminActor(), CreateSiteRequest{
		Type: SiteTypeStatic, ServerNames: []string{"c.example.com"}, Listen: "80", Root: siteRoot, WebServer: "caddy"})
	unav := errDataOf(t, err, "SITE_030")
	if unav["backend"] != "caddy" || unav["reason"] != "fragment_dir_not_included" {
		t.Fatalf("SITE_030 data = %+v", unav)
	}
}

func TestV36CertExport(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	dir := t.TempDir()
	certPEM, keyPEM := genPairPEM(t, "export.example.com", env.now.Add(90*24*time.Hour))
	storage := filepath.Join(dir, "export.example.com-fullchain.pem")
	keyFile := filepath.Join(dir, "export.example.com-key.pem")
	writeTestFile(t, storage, certPEM)
	writeTestFile(t, keyFile, keyPEM)
	notBefore := env.now.Add(-24 * time.Hour)
	notAfter := env.now.Add(90 * 24 * time.Hour)
	challenge := storesitemgmt.ChallengeHTTP01
	id, err := env.store.Cert().Create(ctx, storesitemgmt.Certificate{
		PrimaryDomain: "export.example.com", Domains: []string{"export.example.com", "www.export.example.com"},
		Issuer: "Test CA", Source: storesitemgmt.SourceAcme, Status: storesitemgmt.StatusValid,
		Challenge: &challenge, StoragePath: &storage, NotBefore: &notBefore, NotAfter: &notAfter,
	})
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := env.svc.CertExport(ctx, adminActor(), id)
	if err != nil {
		t.Fatalf("cert export: %v", err)
	}
	if bundle.FileName != "export.example.com-cert-bundle.zip" {
		t.Fatalf("file name = %s", bundle.FileName)
	}
	zr, err := zip.NewReader(bytes.NewReader(bundle.Data), int64(len(bundle.Data)))
	if err != nil {
		t.Fatalf("zip: %v", err)
	}
	members := map[string]string{}
	for _, f := range zr.File {
		rc, rerr := f.Open()
		if rerr != nil {
			t.Fatal(rerr)
		}
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(rc)
		_ = rc.Close()
		members[f.Name] = buf.String()
	}
	if len(members) != 3 || members["fullchain.pem"] != certPEM || members["privkey.pem"] != keyPEM {
		t.Fatalf("zip members = %v", len(members))
	}
	var meta certExportMeta
	if err := json.Unmarshal([]byte(members["meta.json"]), &meta); err != nil {
		t.Fatalf("meta json: %v", err)
	}
	if meta.ID != id || meta.PrimaryDomain != "export.example.com" || meta.Source != "acme" ||
		meta.Issuer != "Test CA" || meta.Challenge == nil || *meta.Challenge != "http_01" ||
		meta.NotAfter == nil || meta.ExportedAt == "" || len(meta.Domains) != 2 {
		t.Fatalf("meta = %+v", meta)
	}
	// security 审计。
	found := false
	for _, e := range env.rec.snapshot() {
		if e.Action == AuditActionCertExported {
			if e.Category != "security" || e.ObjectType != ObjectTypeCertificate ||
				e.ObjectID == "" {
				t.Fatalf("cert_exported audit = %+v", e)
			}
			if m, ok := e.Detail.(map[string]any); ok && m["format"] == "zip" && m["includesKey"] == true {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("cert_exported security audit missing")
	}
	// 私钥缺失 → CERT_011 reason=acme_material_missing。
	if err := os.Remove(keyFile); err != nil {
		t.Fatal(err)
	}
	_, err = env.svc.CertExport(ctx, adminActor(), id)
	if dd := errDataOf(t, err, "CERT_011"); dd["reason"] != "acme_material_missing" {
		t.Fatalf("CERT_011 data = %+v", dd)
	}
	// imported 证书无 ssl_certificate_key → imported_key_missing。
	origin := filepath.Join(dir, "origin.pem")
	writeTestFile(t, origin, certPEM)
	env.writeConf(t, "sites-enabled", "imp.conf",
		"server {\n    listen 443 ssl;\n    server_name imp.example.com;\n    ssl_certificate "+filepath.ToSlash(origin)+";\n}\n")
	impID, err := env.store.Cert().Create(ctx, storesitemgmt.Certificate{
		PrimaryDomain: "imp.example.com", Domains: []string{"imp.example.com"},
		Source: storesitemgmt.SourceImported, Status: storesitemgmt.StatusValid, OriginPath: &origin,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = env.svc.CertExport(ctx, adminActor(), impID)
	if dd := errDataOf(t, err, "CERT_011"); dd["reason"] != "imported_key_missing" {
		t.Fatalf("CERT_011 imported data = %+v", dd)
	}
	// 补上 ssl_certificate_key → 导出成功。
	originKey := filepath.Join(dir, "origin.key")
	writeTestFile(t, originKey, keyPEM)
	env.writeConf(t, "sites-enabled", "imp.conf",
		"server {\n    listen 443 ssl;\n    server_name imp.example.com;\n    ssl_certificate "+filepath.ToSlash(origin)+";\n"+
			"    ssl_certificate_key "+filepath.ToSlash(originKey)+";\n}\n")
	bundle2, err := env.svc.CertExport(ctx, adminActor(), impID)
	if err != nil || len(bundle2.Data) == 0 {
		t.Fatalf("imported export: %v", err)
	}
	// 证书不存在 → CERT_001。
	_, err = env.svc.CertExport(ctx, adminActor(), 99999)
	wantSymbol(t, err, "CERT_001")
}

func TestV36TLSAndOCSP(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	dir := t.TempDir()
	resolvFile := filepath.Join(dir, "resolv.conf")
	writeTestFile(t, resolvFile, "nameserver 203.0.113.53\nnameserver ::1\n")
	env.svc.resolvConf = resolvFile
	cert1 := genCertPEM(t, "tls.example.com", env.now.Add(-time.Hour), env.now.Add(90*24*time.Hour))
	cert2 := genCertPEM(t, "issuer.example.com", env.now.Add(-time.Hour), env.now.Add(365*24*time.Hour))
	chainPath := filepath.Join(dir, "chain.pem")
	writeTestFile(t, chainPath, cert1+cert2)
	keyPath := filepath.Join(dir, "key.pem")
	writeTestFile(t, keyPath, "KEY")
	env.writeConf(t, "sites-enabled", "tls.conf",
		"server {\n    listen 443 ssl;\n    server_name tls.example.com;\n"+
			"    ssl_certificate "+filepath.ToSlash(chainPath)+";\n"+
			"    ssl_certificate_key "+filepath.ToSlash(keyPath)+";\n}\n")
	tlsFile := filepath.Join(env.gw.PriorityDirs()[0], "tls.conf")
	siteID := buildSiteID(tlsFile, 0)
	env.writeConf(t, "conf.d", "plain.conf",
		"server {\n    listen 80;\n    server_name plain.example.com;\n}\n")
	plainID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[1], "plain.conf"), 0)

	// 字段校验。
	_, err := env.svc.SetTLS(ctx, adminActor(), TLSRequest{SiteID: siteID})
	if f := fieldNameOf(t, err); f != "values" {
		t.Fatalf("at least one field = %s", f)
	}
	_, err = env.svc.SetTLS(ctx, adminActor(), TLSRequest{SiteID: siteID, Protocols: []string{}})
	if f := fieldNameOf(t, err); f != "protocols" {
		t.Fatalf("empty protocols field = %s", f)
	}
	_, err = env.svc.SetTLS(ctx, adminActor(), TLSRequest{SiteID: siteID, Protocols: []string{"tls10"}})
	if f := fieldNameOf(t, err); f != "protocols" {
		t.Fatalf("invalid protocol field = %s", f)
	}
	_, err = env.svc.SetTLS(ctx, adminActor(), TLSRequest{SiteID: siteID, Protocols: []string{"tls12", "tls12"}})
	if f := fieldNameOf(t, err); f != "protocols" {
		t.Fatalf("dup protocol field = %s", f)
	}
	presetBad := "weird"
	_, err = env.svc.SetTLS(ctx, adminActor(), TLSRequest{SiteID: siteID, CipherPreset: &presetBad})
	if f := fieldNameOf(t, err); f != "cipherPreset" {
		t.Fatalf("invalid preset field = %s", f)
	}
	custom := TLSCipherCustom
	_, err = env.svc.SetTLS(ctx, adminActor(), TLSRequest{SiteID: siteID, CipherPreset: &custom, CipherString: "bad;drop"})
	if f := fieldNameOf(t, err); f != "cipherString" {
		t.Fatalf("bad custom cipher field = %s", f)
	}
	_, err = env.svc.SetTLS(ctx, adminActor(), TLSRequest{SiteID: siteID, CipherPreset: &custom})
	if f := fieldNameOf(t, err); f != "cipherString" {
		t.Fatalf("missing custom cipher field = %s", f)
	}
	modern := TLSCipherModern
	_, err = env.svc.SetTLS(ctx, adminActor(), TLSRequest{SiteID: siteID, CipherPreset: &modern, CipherString: "ECDHE-RSA-AES128-GCM-SHA256"})
	if f := fieldNameOf(t, err); f != "cipherString" {
		t.Fatalf("non-custom cipher field = %s", f)
	}
	// HTTP 站点 → SITE_027。
	_, err = env.svc.SetTLS(ctx, adminActor(), TLSRequest{SiteID: plainID, Protocols: []string{"tls12"}})
	if dd := v36Err(t, err, "SITE_027").Data().(ReasonData); dd.Reason != "no_https" {
		t.Fatalf("SITE_027 data = %+v", dd)
	}
	// detail：HTTP 站点 tls=null；HTTPS 站点 tls 对象。
	detPlain, err := env.svc.SiteDetail(ctx, plainID)
	if err != nil || detPlain.Tls != nil {
		t.Fatalf("plain detail tls = %+v err=%v", detPlain, err)
	}
	detTLS, err := env.svc.SiteDetail(ctx, siteID)
	if err != nil || detTLS.Tls == nil || !detTLS.Tls.HTTPS || detTLS.Tls.ProtocolsSource != "default" ||
		detTLS.Tls.CipherPreset != "default" || detTLS.Tls.OCSPStapling.Enabled {
		t.Fatalf("tls detail = %+v err=%v", detTLS, err)
	}

	// protocols + modern 预设写入。
	reloadBefore := env.gw.reloadCalls
	data, err := env.svc.SetTLS(ctx, adminActor(), TLSRequest{
		SiteID: siteID, Protocols: []string{"tls13", "tls12"}, CipherPreset: &modern})
	if err != nil {
		t.Fatalf("set tls: %v", err)
	}
	content := readConf(t, tlsFile)
	if !strings.Contains(content, "ssl_protocols TLSv1.2 TLSv1.3;") ||
		!strings.Contains(content, "ssl_ciphers \""+TLSCipherPresets[TLSCipherModern]+"\";") {
		t.Fatalf("tls file = %s", content)
	}
	if data.Tls.ProtocolsSource != "panel" || len(data.Tls.Protocols) != 2 ||
		data.Tls.Protocols[0] != "tls12" || data.Tls.Protocols[1] != "tls13" ||
		data.Tls.CipherPreset != "modern" || data.Tls.CipherString == nil {
		t.Fatalf("tls response = %+v", data.Tls)
	}
	if env.gw.reloadCalls != reloadBefore+1 {
		t.Fatalf("reload calls = %d want %d", env.gw.reloadCalls, reloadBefore+1)
	}
	if countAudit(env.rec.snapshot(), AuditActionSiteTLSUpdated) != 1 {
		t.Fatal("site_tls_updated audit missing")
	}
	// 零变更幂等：不 reload、不审计。
	reloadBefore = env.gw.reloadCalls
	if _, err := env.svc.SetTLS(ctx, adminActor(), TLSRequest{
		SiteID: siteID, Protocols: []string{"tls12", "tls13"}, CipherPreset: &modern}); err != nil {
		t.Fatal(err)
	}
	if env.gw.reloadCalls != reloadBefore || countAudit(env.rec.snapshot(), AuditActionSiteTLSUpdated) != 1 {
		t.Fatal("zero-change tls call must not reload/audit")
	}

	// OCSP 前置检查。
	// 1) 无 ssl_certificate → no_certificate。
	env.writeConf(t, "sites-enabled", "nocert.conf",
		"server {\n    listen 443 ssl;\n    server_name nocert.example.com;\n}\n")
	nocertID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[0], "nocert.conf"), 0)
	_, err = env.svc.SetTLS(ctx, adminActor(), TLSRequest{SiteID: nocertID, OCSPStapling: boolPtrTest(true)})
	if dd := errDataOf(t, err, "SITE_028"); dd["reason"] != "no_certificate" {
		t.Fatalf("no_certificate data = %+v", dd)
	}
	// 2) 证书文件不可读 → cert_unreadable。
	env.writeConf(t, "sites-enabled", "missingcert.conf",
		"server {\n    listen 443 ssl;\n    server_name missingcert.example.com;\n"+
			"    ssl_certificate "+filepath.ToSlash(filepath.Join(dir, "missing.pem"))+";\n}\n")
	missingCertID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[0], "missingcert.conf"), 0)
	_, err = env.svc.SetTLS(ctx, adminActor(), TLSRequest{SiteID: missingCertID, OCSPStapling: boolPtrTest(true)})
	if dd := errDataOf(t, err, "SITE_028"); dd["reason"] != "cert_unreadable" {
		t.Fatalf("cert_unreadable data = %+v", dd)
	}
	// 3) 链不足 2 张 → chain_incomplete。
	singlePath := filepath.Join(dir, "single.pem")
	writeTestFile(t, singlePath, cert1)
	env.writeConf(t, "sites-enabled", "single.conf",
		"server {\n    listen 443 ssl;\n    server_name single.example.com;\n"+
			"    ssl_certificate "+filepath.ToSlash(singlePath)+";\n}\n")
	singleID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[0], "single.conf"), 0)
	_, err = env.svc.SetTLS(ctx, adminActor(), TLSRequest{SiteID: singleID, OCSPStapling: boolPtrTest(true)})
	if dd := errDataOf(t, err, "SITE_028"); dd["reason"] != "chain_incomplete" {
		t.Fatalf("chain_incomplete data = %+v", dd)
	}
	// 4) 无可用 resolver → no_resolver。
	emptyResolv := filepath.Join(t.TempDir(), "empty-resolv.conf")
	writeTestFile(t, emptyResolv, "# no nameserver\n")
	savedResolv := env.svc.resolvConf
	env.svc.resolvConf = emptyResolv
	_, err = env.svc.SetTLS(ctx, adminActor(), TLSRequest{SiteID: siteID, OCSPStapling: boolPtrTest(true)})
	if dd := errDataOf(t, err, "SITE_028"); dd["reason"] != "no_resolver" {
		t.Fatalf("no_resolver data = %+v", dd)
	}
	env.svc.resolvConf = savedResolv

	// 开启 OCSP 装订（补写 resolver valid=300s）。
	ocspData, err := env.svc.SetTLS(ctx, adminActor(), TLSRequest{SiteID: siteID, OCSPStapling: boolPtrTest(true)})
	if err != nil {
		t.Fatalf("enable ocsp: %v", err)
	}
	content = readConf(t, tlsFile)
	for _, want := range []string{
		"ssl_stapling on;", "ssl_stapling_verify on;",
		"ssl_trusted_certificate " + filepath.ToSlash(chainPath) + ";",
		"resolver 203.0.113.53 ::1 valid=300s;",
	} {
		if !strings.Contains(content, want) {
			t.Fatalf("ocsp missing %q:\n%s", want, content)
		}
	}
	if !ocspData.Tls.OCSPStapling.Enabled || !ocspData.Tls.OCSPStapling.Verify ||
		ocspData.Tls.OCSPStapling.TrustedCertificate == nil || !ocspData.Tls.OCSPStapling.ResolverConfigured {
		t.Fatalf("ocsp state = %+v", ocspData.Tls.OCSPStapling)
	}
	if countAudit(env.rec.snapshot(), AuditActionSiteOCSPUpdated) != 1 {
		t.Fatal("site_ocsp_updated audit missing")
	}
	// 关闭 OCSP：仅移除 stapling 两行，保留 trusted/resolver。
	offData, err := env.svc.SetTLS(ctx, adminActor(), TLSRequest{SiteID: siteID, OCSPStapling: boolPtrTest(false)})
	if err != nil {
		t.Fatalf("disable ocsp: %v", err)
	}
	content = readConf(t, tlsFile)
	if strings.Contains(content, "ssl_stapling on;") || strings.Contains(content, "ssl_stapling_verify on;") {
		t.Fatalf("stapling lines not removed:\n%s", content)
	}
	if !strings.Contains(content, "ssl_trusted_certificate") || !strings.Contains(content, "resolver 203.0.113.53") {
		t.Fatalf("trusted/resolver should remain:\n%s", content)
	}
	if offData.Tls.OCSPStapling.Enabled || offData.Tls.OCSPStapling.Verify ||
		offData.Tls.OCSPStapling.TrustedCertificate == nil || !offData.Tls.OCSPStapling.ResolverConfigured {
		t.Fatalf("ocsp off state = %+v", offData.Tls.OCSPStapling)
	}
	// cipherPreset=default 移除 ssl_ciphers；custom 自定义。
	def := TLSCipherDefault
	if _, err := env.svc.SetTLS(ctx, adminActor(), TLSRequest{SiteID: siteID, CipherPreset: &def}); err != nil {
		t.Fatal(err)
	}
	if content := readConf(t, tlsFile); strings.Contains(content, "ssl_ciphers") {
		t.Fatalf("ssl_ciphers should be removed:\n%s", content)
	}
	cust := TLSCipherCustom
	if data, err := env.svc.SetTLS(ctx, adminActor(), TLSRequest{
		SiteID: siteID, CipherPreset: &cust, CipherString: "ECDHE-RSA-AES128-GCM-SHA256"}); err != nil {
		t.Fatal(err)
	} else if data.Tls.CipherPreset != "custom" || data.Tls.CipherString == nil ||
		*data.Tls.CipherString != "ECDHE-RSA-AES128-GCM-SHA256" {
		t.Fatalf("custom cipher state = %+v", data.Tls)
	}
}

func TestV36SecurityHeadersItems(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	env.writeConf(t, "sites-enabled", "hdr.conf",
		"server {\n    listen 443 ssl;\n    server_name hdr.example.com;\n    ssl_certificate /etc/ssl/a.pem;\n}\n")
	hdrFile := filepath.Join(env.gw.PriorityDirs()[0], "hdr.conf")
	siteID := buildSiteID(hdrFile, 0)
	env.writeConf(t, "conf.d", "httponly.conf",
		"server {\n    listen 80;\n    server_name http.example.com;\n}\n")
	httpID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[1], "httponly.conf"), 0)

	itemsReq := func(site string, items ...SecurityHeaderItemInput) SecurityHeadersRequest {
		return SecurityHeadersRequest{SiteID: site, FromJSON: true, itemsSet: true, Items: items}
	}
	// 四项开启。
	data, err := env.svc.SetSecurityHeaders(ctx, adminActor(), itemsReq(siteID,
		SecurityHeaderItemInput{Name: "strict-transport-security", Value: "max-age=63072000; includeSubDomains", Enabled: true},
		SecurityHeaderItemInput{Name: "X-Content-Type-Options", Value: "nosniff", Enabled: true},
		SecurityHeaderItemInput{Name: "X-Frame-Options", Value: "DENY", Enabled: true},
		SecurityHeaderItemInput{Name: "Referrer-Policy", Value: "no-referrer", Enabled: true},
	))
	if err != nil {
		t.Fatalf("items enable: %v", err)
	}
	if len(data.Applied) != 4 || len(data.Updated) != 0 || len(data.Removed) != 0 || len(data.Kept) != 0 || !data.Enabled {
		t.Fatalf("items enable data = %+v", data)
	}
	if len(data.Items) != 4 {
		t.Fatalf("response items = %+v", data.Items)
	}
	for _, it := range data.Items {
		if !it.Enabled || !it.Managed || it.Value == nil {
			t.Fatalf("item = %+v", it)
		}
	}
	content := readConf(t, hdrFile)
	for _, want := range []string{
		`add_header Strict-Transport-Security "max-age=63072000; includeSubDomains" always;`,
		`add_header X-Content-Type-Options "nosniff" always;`,
		`add_header X-Frame-Options "DENY" always;`,
		`add_header Referrer-Policy "no-referrer" always;`,
	} {
		if !strings.Contains(content, want) {
			t.Fatalf("missing %q:\n%s", want, content)
		}
	}
	// 审计 detail 含 mode/updated/enabled[]。
	foundAudit := false
	for _, e := range env.rec.snapshot() {
		if e.Action == AuditActionSecurityHeaders {
			if m, ok := e.Detail.(map[string]any); ok && m["mode"] == "items" {
				if arr, ok := m["enabled"].([]string); ok && len(arr) == 4 {
					foundAudit = true
				}
			}
		}
	}
	if !foundAudit {
		t.Fatal("security headers audit detail mode/enabled[] missing")
	}

	// 更新 HSTS 取值 + 关闭 X-Content-Type-Options。
	data2, err := env.svc.SetSecurityHeaders(ctx, adminActor(), itemsReq(siteID,
		SecurityHeaderItemInput{Name: "Strict-Transport-Security", Value: "max-age=31536000", Enabled: true},
		SecurityHeaderItemInput{Name: "X-Content-Type-Options", Value: "nosniff", Enabled: false},
		SecurityHeaderItemInput{Name: "X-Frame-Options", Value: "DENY", Enabled: true},
		SecurityHeaderItemInput{Name: "Referrer-Policy", Value: "no-referrer", Enabled: true},
	))
	if err != nil {
		t.Fatalf("items update: %v", err)
	}
	if len(data2.Updated) != 1 || data2.Updated[0] != "Strict-Transport-Security" ||
		len(data2.Removed) != 1 || data2.Removed[0] != "X-Content-Type-Options" || len(data2.Applied) != 0 {
		t.Fatalf("items update data = %+v", data2)
	}
	content = readConf(t, hdrFile)
	if !strings.Contains(content, `add_header Strict-Transport-Security "max-age=31536000" always;`) ||
		strings.Contains(content, "X-Content-Type-Options") {
		t.Fatalf("after update:\n%s", content)
	}

	// 非面板同名行（无 always）不覆盖、计入 kept；detail items managed=false。
	env.writeConf(t, "sites-enabled", "manual.conf",
		"server {\n    listen 443 ssl;\n    server_name manual.example.com;\n"+
			"    ssl_certificate /etc/ssl/a.pem;\n    add_header X-Frame-Options DENY;\n}\n")
	manualID := buildSiteID(filepath.Join(env.gw.PriorityDirs()[0], "manual.conf"), 0)
	data3, err := env.svc.SetSecurityHeaders(ctx, adminActor(), itemsReq(manualID,
		SecurityHeaderItemInput{Name: "X-Frame-Options", Value: "SAMEORIGIN", Enabled: true}))
	if err != nil {
		t.Fatal(err)
	}
	if len(data3.Kept) != 1 || data3.Kept[0] != "X-Frame-Options" || len(data3.Applied) != 0 {
		t.Fatalf("manual header kept = %+v", data3)
	}
	if content := readConf(t, filepath.Join(env.gw.PriorityDirs()[0], "manual.conf")); !strings.Contains(content, "add_header X-Frame-Options DENY;") {
		t.Fatalf("manual header overwritten:\n%s", content)
	}
	det, err := env.svc.SiteDetail(ctx, manualID)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range det.SecurityHeaders.Items {
		if it.Name == "X-Frame-Options" {
			if !it.Enabled || it.Managed || it.Value == nil || *it.Value != "DENY" {
				t.Fatalf("manual item read = %+v", it)
			}
		}
	}
	// 关闭仅有非面板同名行 → kept，不移除。
	data4, err := env.svc.SetSecurityHeaders(ctx, adminActor(), itemsReq(manualID,
		SecurityHeaderItemInput{Name: "X-Frame-Options", Value: "SAMEORIGIN", Enabled: false}))
	if err != nil || len(data4.Kept) != 1 || len(data4.Removed) != 0 {
		t.Fatalf("manual disable = %+v err=%v", data4, err)
	}

	// HTTPS 前置：仅 HSTS enabled=true 要求 HTTPS；其他头允许。
	_, err = env.svc.SetSecurityHeaders(ctx, adminActor(), itemsReq(httpID,
		SecurityHeaderItemInput{Name: "Strict-Transport-Security", Value: "max-age=31536000", Enabled: true}))
	if dd := v36Err(t, err, "SITE_015").Data().(ReasonData); dd.Reason != "no_https" {
		t.Fatalf("HSTS on http data = %+v", dd)
	}
	if _, err := env.svc.SetSecurityHeaders(ctx, adminActor(), itemsReq(httpID,
		SecurityHeaderItemInput{Name: "X-Frame-Options", Value: "SAMEORIGIN", Enabled: true})); err != nil {
		t.Fatalf("non-HSTS on http should pass: %v", err)
	}

	// 校验错误。
	_, err = env.svc.SetSecurityHeaders(ctx, adminActor(), itemsReq(siteID,
		SecurityHeaderItemInput{Name: "X-Powered-By", Value: "x", Enabled: true}))
	if f := fieldNameOf(t, err); f != "items[0].name" {
		t.Fatalf("bad name field = %s", f)
	}
	_, err = env.svc.SetSecurityHeaders(ctx, adminActor(), itemsReq(siteID,
		SecurityHeaderItemInput{Name: "X-Frame-Options", Value: "SAMEORIGIN", Enabled: true},
		SecurityHeaderItemInput{Name: "x-frame-options", Value: "DENY", Enabled: false}))
	if f := fieldNameOf(t, err); f != "items[1].name" {
		t.Fatalf("dup name field = %s", f)
	}
	_, err = env.svc.SetSecurityHeaders(ctx, adminActor(), itemsReq(siteID,
		SecurityHeaderItemInput{Name: "X-Frame-Options", Value: "ALLOW", Enabled: true}))
	if f := fieldNameOf(t, err); f != "items[0].value" {
		t.Fatalf("bad value field = %s", f)
	}
	_, err = env.svc.SetSecurityHeaders(ctx, adminActor(), itemsReq(siteID,
		SecurityHeaderItemInput{Name: "Strict-Transport-Security", Value: "includeSubDomains", Enabled: true}))
	if f := fieldNameOf(t, err); f != "items[0].value" {
		t.Fatalf("bad HSTS value field = %s", f)
	}
	_, err = env.svc.SetSecurityHeaders(ctx, adminActor(), itemsReq(siteID,
		SecurityHeaderItemInput{Name: "Referrer-Policy", Value: strings.Repeat("a", 257), Enabled: true}))
	if f := fieldNameOf(t, err); f != "items[0].value" {
		t.Fatalf("too long value field = %s", f)
	}
	// 互斥：both / neither。
	_, err = env.svc.SetSecurityHeaders(ctx, adminActor(), SecurityHeadersRequest{
		SiteID: siteID, FromJSON: true, enabledSet: true, itemsSet: true, Enabled: true})
	if f := fieldNameOf(t, err); f != "items" {
		t.Fatalf("both fields = %s", f)
	}
	_, err = env.svc.SetSecurityHeaders(ctx, adminActor(), SecurityHeadersRequest{
		SiteID: siteID, FromJSON: true})
	if f := fieldNameOf(t, err); f != "exceptions" {
		t.Fatalf("neither field = %s", f)
	}
	// 零变更不 reload/不审计。
	reloadBefore := env.gw.reloadCalls
	auditBefore := countAudit(env.rec.snapshot(), AuditActionSecurityHeaders)
	same, err := env.svc.SetSecurityHeaders(ctx, adminActor(), itemsReq(siteID,
		SecurityHeaderItemInput{Name: "Strict-Transport-Security", Value: "max-age=31536000", Enabled: true}))
	if err != nil || len(same.Applied)+len(same.Updated)+len(same.Removed) != 0 {
		t.Fatalf("zero change = %+v err=%v", same, err)
	}
	if env.gw.reloadCalls != reloadBefore || countAudit(env.rec.snapshot(), AuditActionSecurityHeaders) != auditBefore {
		t.Fatal("zero-change security headers must not reload/audit")
	}
}

func TestV36MigrateConfig(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	// 主配置只 include conf.d/*.conf：sites-enabled 下的站点未加载。
	writeTestFile(t, filepath.Join(env.gw.root, "nginx.conf"), "http {\n    include conf.d/*.conf;\n}\n")
	oldPath := env.writeConf(t, "sites-enabled", "dougong-m.example.com.conf",
		"server {\n    listen 80;\n    server_name m.example.com;\n    root /tmp/site;\n}\n")
	oldID := buildSiteID(oldPath, 0)
	// 证书行含旧 siteId 的 deploy_prev_refs 键（待重映射）。
	challenge := storesitemgmt.ChallengeHTTP01
	storage := "/certs/m-fullchain.pem"
	notAfter := env.now.Add(90 * 24 * time.Hour)
	certID, err := env.store.Cert().Create(ctx, storesitemgmt.Certificate{
		PrimaryDomain: "m.example.com", Domains: []string{"m.example.com"},
		Source: storesitemgmt.SourceAcme, Status: storesitemgmt.StatusValid,
		Challenge: &challenge, StoragePath: &storage, NotAfter: &notAfter,
		DeployPrevRefs: map[string]storesitemgmt.DeployRef{
			oldID: {Cert: "/old/cert.pem", Key: "/old/key.pem"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	origContent := readConf(t, oldPath)

	data, err := env.svc.MigrateConfig(ctx, adminActor(), MigrateConfigRequest{SiteID: oldID})
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	toFile := filepath.Join(env.gw.PriorityDirs()[1], "dougong-m.example.com.conf")
	newID := buildSiteID(toFile, 0)
	if data.OldSiteID != oldID || data.NewSiteID != newID || filepath.Clean(data.FromFile) != filepath.Clean(oldPath) ||
		filepath.Clean(data.ToFile) != filepath.Clean(toFile) || filepath.Clean(data.TargetDir) != filepath.Clean(env.gw.PriorityDirs()[1]) ||
		!data.Reloaded || len(data.Warnings) != 0 {
		t.Fatalf("migrate data = %+v", data)
	}
	if len(data.Mappings) != 1 || data.Mappings[0].OldSiteID != oldID || data.Mappings[0].NewSiteID != newID {
		t.Fatalf("mappings = %+v", data.Mappings)
	}
	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Fatalf("old file should be moved, stat err=%v", err)
	}
	if got := readConf(t, toFile); got != origContent {
		t.Fatalf("migrated content changed:\n%s\nwant:\n%s", got, origContent)
	}
	if _, err := os.Stat(data.BackupFile); err != nil {
		t.Fatalf("backup file missing: %v", err)
	}
	// 证书 deploy_prev_refs 键重映射。
	row, err := env.store.Cert().GetByID(ctx, certID)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := row.DeployPrevRefs[oldID]; ok {
		t.Fatalf("old siteId key still present: %+v", row.DeployPrevRefs)
	}
	if ref, ok := row.DeployPrevRefs[newID]; !ok || ref.Cert != "/old/cert.pem" || ref.Key != "/old/key.pem" {
		t.Fatalf("remapped refs = %+v", row.DeployPrevRefs)
	}
	// 审计。
	found := false
	for _, e := range env.rec.snapshot() {
		if e.Action == AuditActionSiteConfigMigrated {
			if m, ok := e.Detail.(map[string]any); ok && m["oldSiteId"] == oldID && m["newSiteId"] == newID && m["reloaded"] == true {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("site_config_migrated audit missing")
	}
	// 列表新路径 loaded=true。
	list, err := env.svc.ListSites(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	item := findSiteItem(list, "m.example.com")
	if item == nil || item.Loaded == nil || !*item.Loaded || filepath.Clean(item.SourceFile) != filepath.Clean(toFile) {
		t.Fatalf("migrated item = %+v", item)
	}
	// 第二次迁移 → already_loaded。
	_, err = env.svc.MigrateConfig(ctx, adminActor(), MigrateConfigRequest{SiteID: newID})
	if dd := errDataOf(t, err, "SITE_031"); dd["reason"] != "already_loaded" {
		t.Fatalf("already_loaded data = %+v", dd)
	}
	// 旧 siteId 不再可用 → SITE_002。
	_, err = env.svc.MigrateConfig(ctx, adminActor(), MigrateConfigRequest{SiteID: oldID})
	wantSymbol(t, err, "SITE_002")

	// file_shared：同文件两个站点块。
	sharedPath := env.writeConf(t, "sites-enabled", "shared.conf",
		"server {\n    listen 80;\n    server_name s1.example.com;\n}\n\nserver {\n    listen 80;\n    server_name s2.example.com;\n}\n")
	sharedID := buildSiteID(sharedPath, 0)
	_, err = env.svc.MigrateConfig(ctx, adminActor(), MigrateConfigRequest{SiteID: sharedID})
	dd := errDataOf(t, err, "SITE_031")
	if dd["reason"] != "file_shared" || dd["otherSites"] == nil {
		t.Fatalf("file_shared data = %+v", dd)
	}
	// target_exists：目标目录同名文件已存在。
	dupSrc := env.writeConf(t, "sites-enabled", "dup.example.com.conf",
		"server {\n    listen 80;\n    server_name dup.example.com;\n}\n")
	writeTestFile(t, filepath.Join(env.gw.PriorityDirs()[1], "dup.example.com.conf"),
		"server {\n    listen 80;\n    server_name dup.example.com;\n}\n")
	_, err = env.svc.MigrateConfig(ctx, adminActor(), MigrateConfigRequest{SiteID: buildSiteID(dupSrc, 0)})
	if dd := errDataOf(t, err, "SITE_031"); dd["reason"] != "target_exists" || dd["toFile"] == nil {
		t.Fatalf("target_exists data = %+v", dd)
	}
	// panel_owned：面板自有配置块。
	toolsPath := env.writeConf(t, "sites-enabled", "dougong-tools.conf",
		"server {\n    listen 80;\n    server_name tools.example.com;\n}\n")
	_, err = env.svc.MigrateConfig(ctx, adminActor(), MigrateConfigRequest{SiteID: buildSiteID(toolsPath, 0)})
	if dd := errDataOf(t, err, "SITE_031"); dd["reason"] != "panel_owned" {
		t.Fatalf("panel_owned data = %+v", dd)
	}
	// nginx -t 失败：移回原位置并 SITE_003。
	rbPath := env.writeConf(t, "sites-enabled", "rb.example.com.conf",
		"server {\n    listen 80;\n    server_name rb.example.com;\n}\n")
	rbOrig := readConf(t, rbPath)
	env.gw.testOK = false
	_, err = env.svc.MigrateConfig(ctx, adminActor(), MigrateConfigRequest{SiteID: buildSiteID(rbPath, 0)})
	wantSymbol(t, err, "SITE_003")
	if got := readConf(t, rbPath); got != rbOrig {
		t.Fatalf("rollback content changed:\n%s", got)
	}
	if _, serr := os.Stat(filepath.Join(env.gw.PriorityDirs()[1], "rb.example.com.conf")); !os.IsNotExist(serr) {
		t.Fatalf("target should not remain after rollback, stat err=%v", serr)
	}
	env.gw.testOK = true

	// coverage_not_ok：主配置缺失 → unknown。
	if err := os.Remove(filepath.Join(env.gw.root, "nginx.conf")); err != nil {
		t.Fatal(err)
	}
	covPath := env.writeConf(t, "sites-enabled", "cov.example.com.conf",
		"server {\n    listen 80;\n    server_name cov.example.com;\n}\n")
	_, err = env.svc.MigrateConfig(ctx, adminActor(), MigrateConfigRequest{SiteID: buildSiteID(covPath, 0)})
	if dd := errDataOf(t, err, "SITE_031"); dd["reason"] != "coverage_not_ok" || dd["coverageStatus"] != "unknown" {
		t.Fatalf("coverage_not_ok data = %+v", dd)
	}

	// no_writable_dir：conf.d 目录缺失。
	writeTestFile(t, filepath.Join(env.gw.root, "nginx.conf"), "http {\n    include conf.d/*.conf;\n}\n")
	if err := os.RemoveAll(env.gw.PriorityDirs()[1]); err != nil {
		t.Fatal(err)
	}
	nowPath := env.writeConf(t, "sites-enabled", "nw.example.com.conf",
		"server {\n    listen 80;\n    server_name nw.example.com;\n}\n")
	_, err = env.svc.MigrateConfig(ctx, adminActor(), MigrateConfigRequest{SiteID: buildSiteID(nowPath, 0)})
	if dd := errDataOf(t, err, "SITE_031"); dd["reason"] != "no_writable_dir" || dd["mainConf"] == nil {
		t.Fatalf("no_writable_dir data = %+v", dd)
	}

	// 目标文件名不被接受时改用 dougong-{域名}.conf。
	if err := os.MkdirAll(env.gw.PriorityDirs()[1], 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(env.gw.root, "nginx.conf"), "http {\n    include conf.d/dougong-*.conf;\n}\n")
	legacyPath := env.writeConf(t, "sites-enabled", "legacy-site.conf",
		"server {\n    listen 80;\n    server_name rename.example.com;\n}\n")
	ren, err := env.svc.MigrateConfig(ctx, adminActor(), MigrateConfigRequest{SiteID: buildSiteID(legacyPath, 0)})
	if err != nil {
		t.Fatalf("rename migrate: %v", err)
	}
	wantTo := filepath.Join(env.gw.PriorityDirs()[1], "dougong-rename.example.com.conf")
	if filepath.Clean(ren.ToFile) != filepath.Clean(wantTo) || !ren.Reloaded {
		t.Fatalf("renamed migrate data = %+v want to=%s", ren, wantTo)
	}
}

func boolPtrTest(v bool) *bool { return &v }
