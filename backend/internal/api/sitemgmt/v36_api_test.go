package sitemgmt

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storesitemgmt "github.com/dougong/dougong/backend/internal/store/sitemgmt"
)

func TestV36HTTPEndpoints(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)
	ro := loginAndCreateReadonly(t, app, admin)

	// site/list 顶层 webServers[3]（固定顺序与能力矩阵）。
	env := get(t, app, admin, "/sites/site/list")
	wantCode(t, env, "0")
	var listData struct {
		WebServers []struct {
			Type         string          `json:"type"`
			Available    bool            `json:"available"`
			Capabilities map[string]bool `json:"capabilities"`
		} `json:"webServers"`
	}
	if err := json.Unmarshal(env.Data, &listData); err != nil {
		t.Fatal(err)
	}
	if len(listData.WebServers) != 3 || listData.WebServers[0].Type != "nginx" ||
		listData.WebServers[1].Type != "apache" || listData.WebServers[2].Type != "caddy" ||
		!listData.WebServers[0].Available || !listData.WebServers[0].Capabilities["php_fpm"] ||
		listData.WebServers[1].Capabilities["php_fpm"] {
		t.Fatalf("webServers = %+v", listData.WebServers)
	}

	// HTTPS 站点。
	conf := app.writeConf(t, "https.conf",
		"server {\n    listen 443 ssl;\n    server_name https.example.com;\n    ssl_certificate /etc/ssl/a.pem;\n}\n")
	siteID := confEscape(conf + "#0")

	// 安全响应头 items 模式。
	env = post(t, app, admin, "/sites/site/security-headers", map[string]any{
		"siteId": conf + "#0",
		"items": []map[string]any{
			{"name": "Strict-Transport-Security", "value": "max-age=31536000", "enabled": true},
			{"name": "X-Frame-Options", "value": "DENY", "enabled": true},
		},
	})
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"updated":[]`) || !strings.Contains(string(env.Data), `"items"`) {
		t.Fatalf("security headers response = %s", env.Data)
	}
	// 互斥校验（AUTH_012）。
	env = post(t, app, admin, "/sites/site/security-headers", map[string]any{
		"siteId": conf + "#0", "enabled": true,
		"items": []map[string]any{{"name": "X-Frame-Options", "value": "DENY", "enabled": true}},
	})
	wantCode(t, env, "AUTH_012")

	// site/tls protocols + cipherPreset。
	env = post(t, app, admin, "/sites/site/tls", map[string]any{
		"siteId": conf + "#0", "protocols": []string{"tls12", "tls13"}, "cipherPreset": "intermediate",
	})
	wantCode(t, env, "0")
	var tlsResp struct {
		SiteID string `json:"siteId"`
		Tls    struct {
			Supported       bool     `json:"supported"`
			HTTPS           bool     `json:"https"`
			Protocols       []string `json:"protocols"`
			ProtocolsSource string   `json:"protocolsSource"`
			CipherPreset    string   `json:"cipherPreset"`
		} `json:"tls"`
	}
	if err := json.Unmarshal(env.Data, &tlsResp); err != nil {
		t.Fatal(err)
	}
	if tlsResp.SiteID != conf+"#0" || !tlsResp.Tls.Supported || !tlsResp.Tls.HTTPS ||
		tlsResp.Tls.ProtocolsSource != "panel" || tlsResp.Tls.CipherPreset != "intermediate" ||
		len(tlsResp.Tls.Protocols) != 2 {
		t.Fatalf("tls response = %+v", tlsResp)
	}
	// 字段校验。
	env = post(t, app, admin, "/sites/site/tls", map[string]any{
		"siteId": conf + "#0", "protocols": []string{"tls10"},
	})
	wantCode(t, env, "AUTH_012")

	// site/detail 返回 webServer/tls/securityHeaders.items[]。
	env = get(t, app, admin, "/sites/site/detail?siteId="+siteID)
	wantCode(t, env, "0")
	var detail struct {
		WebServer string `json:"webServer"`
		Tls       *struct {
			HTTPS  bool   `json:"https"`
			Cipher string `json:"cipherPreset"`
		} `json:"tls"`
		SecurityHeaders struct {
			Enabled bool `json:"enabled"`
			Items   []struct {
				Name    string  `json:"name"`
				Value   *string `json:"value"`
				Enabled bool    `json:"enabled"`
				Managed bool    `json:"managed"`
			} `json:"items"`
		} `json:"securityHeaders"`
	}
	if err := json.Unmarshal(env.Data, &detail); err != nil {
		t.Fatal(err)
	}
	if detail.WebServer != "nginx" || detail.Tls == nil || !detail.Tls.HTTPS ||
		detail.Tls.Cipher != "intermediate" || len(detail.SecurityHeaders.Items) != 4 {
		t.Fatalf("detail = %+v", detail)
	}
	// readonly 可看列表/详情新字段。
	env = get(t, app, ro, "/sites/site/detail?siteId="+siteID)
	wantCode(t, env, "0")
	// readonly 对 v3.6 写/数据取出接口越界 → AUTH_008。
	env = post(t, app, ro, "/sites/site/tls", map[string]any{"siteId": conf + "#0", "protocols": []string{"tls12"}})
	wantCode(t, env, "AUTH_008")
	env = post(t, app, ro, "/sites/site/migrate-config", map[string]any{"siteId": conf + "#0"})
	wantCode(t, env, "AUTH_008")
	env = get(t, app, ro, "/sites/cert/export?certId=1")
	wantCode(t, env, "AUTH_008")
	env = get(t, app, admin, "/sites/cert/export?certId=abc")
	wantCode(t, env, "AUTH_012")

	// migrate-config：主配置 include conf.d/*.conf，sites-enabled 下站点未加载。
	if err := os.WriteFile(filepath.Join(app.gw.root, "nginx.conf"),
		[]byte("http {\n    include conf.d/*.conf;\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	oldPath := app.writeConf(t, "unloaded.conf",
		"server {\n    listen 80;\n    server_name unloaded.example.com;\n}\n")
	env = post(t, app, admin, "/sites/site/migrate-config", map[string]any{"siteId": oldPath + "#0"})
	wantCode(t, env, "0")
	var mig struct {
		OldSiteID string `json:"oldSiteId"`
		NewSiteID string `json:"newSiteId"`
		FromFile  string `json:"fromFile"`
		ToFile    string `json:"toFile"`
		Reloaded  bool   `json:"reloaded"`
	}
	if err := json.Unmarshal(env.Data, &mig); err != nil {
		t.Fatal(err)
	}
	wantTo := filepath.Join(app.gw.root, "conf.d", "unloaded.conf")
	if mig.OldSiteID != oldPath+"#0" || mig.NewSiteID != wantTo+"#0" ||
		filepath.Clean(mig.FromFile) != filepath.Clean(oldPath) ||
		filepath.Clean(mig.ToFile) != filepath.Clean(wantTo) || !mig.Reloaded {
		t.Fatalf("migrate response = %+v", mig)
	}

	// 证书导出：创建 acme 证书行与材料文件，GET 返回 ZIP + 头。
	certPEM := "-----BEGIN CERTIFICATE-----\nTEST\n-----END CERTIFICATE-----\n"
	keyPEM := "-----BEGIN PRIVATE KEY-----\nKEY\n-----END PRIVATE KEY-----\n"
	storage := filepath.Join(t.TempDir(), "export.example.com-fullchain.pem")
	keyFile := strings.TrimSuffix(storage, "-fullchain.pem") + "-key.pem"
	if err := os.WriteFile(storage, []byte(certPEM), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyFile, []byte(keyPEM), 0o644); err != nil {
		t.Fatal(err)
	}
	notAfter := time.Now().UTC().Add(90 * 24 * time.Hour)
	challenge := storesitemgmt.ChallengeHTTP01
	certID, err := app.store.Cert().Create(context.Background(), storesitemgmt.Certificate{
		PrimaryDomain: "export.example.com", Domains: []string{"export.example.com"},
		Issuer: "Test CA", Source: storesitemgmt.SourceAcme, Status: storesitemgmt.StatusValid,
		Challenge: &challenge, StoragePath: &storage, NotAfter: &notAfter,
	})
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest("GET", app.ts.URL+"/sites/cert/export?certId="+itoaAPI(certID), nil)
	req.Header.Set("Cookie", authsvc.SessionCookieName+"="+admin.cookie)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "application/zip" ||
		!strings.Contains(resp.Header.Get("Content-Disposition"), "export.example.com-cert-bundle.zip") {
		t.Fatalf("cert export headers = %d %q %q", resp.StatusCode, resp.Header.Get("Content-Type"), resp.Header.Get("Content-Disposition"))
	}
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatalf("zip body: %v", err)
	}
	names := map[string]bool{}
	for _, f := range zr.File {
		names[f.Name] = true
	}
	if len(names) != 3 || !names["fullchain.pem"] || !names["privkey.pem"] || !names["meta.json"] {
		t.Fatalf("zip members = %v", names)
	}
}

func itoaAPI(v int64) string { return strconv.FormatInt(v, 10) }
