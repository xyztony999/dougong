package firewall

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/firewallx"
	fwsvc "github.com/dougong/dougong/backend/internal/service/firewall"
)

// v12_test.go 是防火墙 v1.2 新增 17 接口 HTTP 全栈测试（api-firewall.md v1.2）：
// 路由可达性与角色/权限边界、严格未知字段拒绝、FW_016/FW_005/FW_017/FW_019/
// FW_020/FW_013、幂等、审计动作码与自定义角色权限键挂接。

type apiFakeGeo struct {
	cidrs map[string][]string
	calls []string
}

func (f *apiFakeGeo) Fetch(_ context.Context, cc string) ([]string, error) {
	f.calls = append(f.calls, cc)
	if v, ok := f.cids()[strings.ToLower(cc)]; ok {
		return v, nil
	}
	return nil, errors.New("geo fetch failed for " + cc)
}

func (f *apiFakeGeo) cids() map[string][]string {
	if f.cidrs == nil {
		f.cidrs = map[string][]string{"us": {"203.0.113.0/24", "2001:db8::/32"}}
	}
	return f.cidrs
}

func firewalldV12App(t *testing.T) (*testApp, *apiFakeGeo) {
	t.Helper()
	geo := &apiFakeGeo{}
	app := newTestApp(t, fwsvc.WithDataDir(t.TempDir()), fwsvc.WithGeoCidrSource(geo))
	app.gw.mu.Lock()
	app.gw.detect = firewallx.BackendInfo{Type: firewallx.BackendFirewalld, Active: true}
	app.gw.v11.defaultZone = "public"
	app.gw.v11.available = []string{"ftp", "http", "ssh"}
	app.gw.v11.servicePorts = map[string][]firewallx.PortSpec{
		"http": {{Port: "80", Protocol: "tcp"}},
	}
	app.gw.v12.masq = true
	app.gw.v12.icmpTypes = []string{"echo-request", "timestamp-request"}
	app.gw.v12.icmpBlocks = []string{"echo-request"}
	app.gw.v12.forward = []firewallx.BackendForwardRule{}
	app.gw.v12.outbound = []firewallx.BackendOutboundRule{}
	app.gw.mu.Unlock()
	return app, geo
}

func TestV12RoutesAndBoundaries(t *testing.T) {
	app, _ := firewalldV12App(t)
	admin := initWizardAndLogin(t, app)
	ro := loginAndCreateReadonly(t, app, admin)

	// 读接口（firewalld）：5 接口两角色 0；app-rule/list 越面 FW_013（不返回空清单）。
	for _, path := range []string{
		"/firewall/forward-rule/list", "/firewall/masquerade/status",
		"/firewall/icmp-rule/list", "/firewall/outbound-rule/list", "/firewall/geo-rule/list",
	} {
		for _, s := range []*session{&admin, &ro} {
			if env := get(t, app, path, s); codeStr(env) != "0" {
				t.Fatalf("%s code = %s want 0 (msg=%s)", path, codeStr(env), env.Message)
			}
		}
	}
	if env := get(t, app, "/firewall/app-rule/list", &admin); codeStr(env) != "FW_013" {
		t.Fatalf("firewalld app-rule/list = %s, want FW_013", codeStr(env))
	}
	// 写接口 11 个：readonly → AUTH_008（带 CSRF 到达权限层）；admin 缺 CSRF → AUTH_003。
	writes := []struct {
		path string
		body map[string]any
	}{
		{"/firewall/forward-rule/create", map[string]any{"port": "8080", "protocol": "tcp", "toPort": "80"}},
		{"/firewall/forward-rule/delete", map[string]any{"ruleKey": "x"}},
		{"/firewall/masquerade/set", map[string]any{"enabled": false}},
		{"/firewall/icmp-rule/create", map[string]any{"icmpType": "timestamp-request"}},
		{"/firewall/icmp-rule/delete", map[string]any{"ruleKey": "icmp:echo-request"}},
		{"/firewall/outbound-rule/create", map[string]any{"port": "443", "protocol": "tcp", "action": "allow"}},
		{"/firewall/outbound-rule/delete", map[string]any{"ruleKey": "x"}},
		{"/firewall/geo-rule/create", map[string]any{"countryCode": "US"}},
		{"/firewall/geo-rule/delete", map[string]any{"ruleKey": "geo:US"}},
		{"/firewall/app-rule/create", map[string]any{"app": "x", "action": "allow"}},
		{"/firewall/app-rule/delete", map[string]any{"ruleKey": "x"}},
	}
	for _, w := range writes {
		if env := post(t, app, w.path, &ro, w.body, ro.csrf, app.ts.URL); codeStr(env) != "AUTH_008" {
			t.Fatalf("%s readonly = %s, want AUTH_008", w.path, codeStr(env))
		}
		if env := post(t, app, w.path, &admin, w.body, "", app.ts.URL); codeStr(env) != "AUTH_003" {
			t.Fatalf("%s no-csrf = %s, want AUTH_003", w.path, codeStr(env))
		}
	}
	// 严格未知字段（D-30）→ AUTH_012。
	env := post(t, app, "/firewall/icmp-rule/create", &admin,
		map[string]any{"icmpType": "echo-request", "unknown": 1}, admin.csrf, app.ts.URL)
	if codeStr(env) != "AUTH_012" {
		t.Fatalf("unknown field code = %s, want AUTH_012", codeStr(env))
	}
	// masquerade/set 缺 enabled → AUTH_012 field=enabled。
	env = post(t, app, "/firewall/masquerade/set", &admin, map[string]any{}, admin.csrf, app.ts.URL)
	if codeStr(env) != "AUTH_012" || !strings.Contains(string(env.Data), `"field":"enabled"`) {
		t.Fatalf("missing enabled = %s %s", codeStr(env), env.Data)
	}

	// ufw 后端：app-rule/list 两角色 0；forward-rule/list 越面 FW_013。
	app.gw.mu.Lock()
	app.gw.detect = firewallx.BackendInfo{Type: firewallx.BackendUFW, Active: true}
	app.gw.v12.appAvail = []string{"OpenSSH"}
	app.gw.v12.appPorts = map[string][]firewallx.PortSpec{"OpenSSH": {{Port: "22", Protocol: "tcp"}}}
	app.gw.mu.Unlock()
	for _, s := range []*session{&admin, &ro} {
		if env := get(t, app, "/firewall/app-rule/list", s); codeStr(env) != "0" {
			t.Fatalf("ufw app-rule/list code = %s want 0", codeStr(env))
		}
	}
	if env := get(t, app, "/firewall/forward-rule/list", &admin); codeStr(env) != "FW_013" {
		t.Fatalf("ufw forward-rule/list = %s, want FW_013", codeStr(env))
	}
}

func TestV12FirewalldHTTPFlow(t *testing.T) {
	app, geo := firewalldV12App(t)
	admin := initWizardAndLogin(t, app)
	origin := app.ts.URL

	// 地址伪装：目标态已达成（enabled=true）→ changed:false 不要求确认。
	env := post(t, app, "/firewall/masquerade/set", &admin, map[string]any{"enabled": true}, admin.csrf, origin)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"changed":false`) {
		t.Fatalf("idempotent masq = %s", env.Data)
	}
	env = post(t, app, "/firewall/masquerade/set", &admin, map[string]any{"enabled": false}, admin.csrf, origin)
	wantCode(t, env, "FW_016")
	if !strings.Contains(string(env.Data), `"action":"masquerade_disable"`) ||
		!strings.Contains(string(env.Data), `"risk":"high_risk"`) {
		t.Fatalf("FW_016 data = %s", env.Data)
	}
	env = post(t, app, "/firewall/masquerade/set", &admin,
		map[string]any{"enabled": false, "confirmDanger": true}, admin.csrf, origin)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"changed":true`) {
		t.Fatalf("masq set = %s", env.Data)
	}

	// 端口转发：未确认 FW_016 → 确认创建 → 清单 → 删除。
	env = post(t, app, "/firewall/forward-rule/create", &admin,
		map[string]any{"port": "8080", "protocol": "tcp", "toPort": "80"}, admin.csrf, origin)
	wantCode(t, env, "FW_016")
	env = post(t, app, "/firewall/forward-rule/create", &admin,
		map[string]any{"port": "8080", "protocol": "tcp", "toPort": "80", "confirmDanger": true}, admin.csrf, origin)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"ruleKey":"port=8080:proto=tcp:toport=80"`) {
		t.Fatalf("forward create = %s", env.Data)
	}
	app.gw.mu.Lock()
	app.gw.v12.forward = []firewallx.BackendForwardRule{{
		RuleKey: "port=8080:proto=tcp:toport=80", SourcePort: "8080", Protocol: "tcp", ToPort: "80",
	}}
	app.gw.mu.Unlock()
	env = get(t, app, "/firewall/forward-rule/list", &admin)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"isPanelPort":false`) || !strings.Contains(string(env.Data), `"zone":"public"`) {
		t.Fatalf("forward list = %s", env.Data)
	}
	env = post(t, app, "/firewall/forward-rule/delete", &admin,
		map[string]any{"ruleKey": "port=8080:proto=tcp:toport=80", "confirmDanger": true}, admin.csrf, origin)
	wantCode(t, env, "0")

	// ICMP：清单/创建/非法/删除。
	env = get(t, app, "/firewall/icmp-rule/list", &admin)
	if !strings.Contains(string(env.Data), `"availableTypes":["echo-request","timestamp-request"]`) ||
		!strings.Contains(string(env.Data), `"ruleKey":"icmp:echo-request"`) {
		t.Fatalf("icmp list = %s", env.Data)
	}
	env = post(t, app, "/firewall/icmp-rule/create", &admin,
		map[string]any{"icmpType": "bogus"}, admin.csrf, origin)
	wantCode(t, env, "FW_019")
	env = post(t, app, "/firewall/icmp-rule/create", &admin,
		map[string]any{"icmpType": "timestamp-request"}, admin.csrf, origin)
	wantCode(t, env, "0")
	env = post(t, app, "/firewall/icmp-rule/delete", &admin,
		map[string]any{"ruleKey": "icmp:echo-request"}, admin.csrf, origin)
	wantCode(t, env, "0")

	// 出站规则：清单/创建/删除。
	env = post(t, app, "/firewall/outbound-rule/create", &admin,
		map[string]any{"port": "443", "protocol": "tcp", "destination": "203.0.113.0/24", "action": "allow"},
		admin.csrf, origin)
	wantCode(t, env, "0")
	app.gw.mu.Lock()
	app.gw.v12.outbound = []firewallx.BackendOutboundRule{{
		RuleKey: "ipv4 filter OUTPUT 0 -d 203.0.113.0/24 -p tcp --dport 443 -j ACCEPT",
		Port:    "443", Protocol: "tcp", Destination: strPtr("203.0.113.0/24"), Action: "allow",
	}}
	app.gw.mu.Unlock()
	env = get(t, app, "/firewall/outbound-rule/list", &admin)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"destination":"203.0.113.0/24"`) {
		t.Fatalf("outbound list = %s", env.Data)
	}
	env = post(t, app, "/firewall/outbound-rule/delete", &admin,
		map[string]any{"ruleKey": "ipv4 filter OUTPUT 0 -d 203.0.113.0/24 -p tcp --dport 443 -j ACCEPT"},
		admin.csrf, origin)
	wantCode(t, env, "0")

	// 地区封禁：非法国家 FW_017；拉取+FW_005（httptest 回环来源不可归因→从严）
	// → 确认后创建成功（v4/v6 计数）；已存在 FW_006；确认删除。
	env = post(t, app, "/firewall/geo-rule/create", &admin,
		map[string]any{"countryCode": "ZZ", "confirmDanger": true}, admin.csrf, origin)
	wantCode(t, env, "FW_017")
	env = post(t, app, "/firewall/geo-rule/create", &admin,
		map[string]any{"countryCode": "US"}, admin.csrf, origin)
	wantCode(t, env, "FW_005")
	if !strings.Contains(string(env.Data), `"hit":"client_source"`) ||
		!strings.Contains(string(env.Data), `"countryCode":"US"`) {
		t.Fatalf("geo FW_005 data = %s", env.Data)
	}
	if len(geo.calls) == 0 {
		t.Fatal("geo source must be fetched")
	}
	env = post(t, app, "/firewall/geo-rule/create", &admin,
		map[string]any{"countryCode": "US", "confirmDanger": true}, admin.csrf, origin)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"v4EntryCount":1`) || !strings.Contains(string(env.Data), `"v6EntryCount":1`) {
		t.Fatalf("geo create = %s", env.Data)
	}
	app.gw.mu.Lock()
	app.gw.v12.geoRules = []string{
		`rule source ipset="dougong-geo-us" drop`,
		`rule family="ipv6" source ipset="dougong-geo-us-v6" drop`,
	}
	app.gw.v12.ipsetCounts = map[string]int{"dougong-geo-us": 5}
	app.gw.mu.Unlock()
	env = get(t, app, "/firewall/geo-rule/list", &admin)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"countryCode":"US"`) ||
		!strings.Contains(string(env.Data), `"v4EntryCount":5`) ||
		!strings.Contains(string(env.Data), `"availableCountries":[`) {
		t.Fatalf("geo list = %s", env.Data)
	}
	env = post(t, app, "/firewall/geo-rule/delete", &admin,
		map[string]any{"ruleKey": "geo:US"}, admin.csrf, origin)
	wantCode(t, env, "FW_005")
	env = post(t, app, "/firewall/geo-rule/delete", &admin,
		map[string]any{"ruleKey": "geo:US", "confirmDanger": true}, admin.csrf, origin)
	wantCode(t, env, "0")

	// 审计动作码落库（成功路径）。
	entries := app.rec.snapshot()
	wantActions := []string{
		"firewall_masquerade_disabled", "firewall_forward_rule_created", "firewall_forward_rule_deleted",
		"firewall_icmp_rule_created", "firewall_icmp_rule_deleted",
		"firewall_outbound_rule_created", "firewall_outbound_rule_deleted",
		"firewall_geo_rule_created", "firewall_geo_rule_deleted",
	}
	got := map[string]bool{}
	for _, e := range entries {
		got[e.Action] = true
	}
	for _, a := range wantActions {
		if !got[a] {
			t.Fatalf("missing audit action %s in %+v", a, entries)
		}
	}
}

func TestV12UfwAppRuleFlowAndCustomRolePermission(t *testing.T) {
	app := newTestApp(t, fwsvc.WithDataDir(t.TempDir()))
	admin := initWizardAndLogin(t, app)
	origin := app.ts.URL
	app.gw.mu.Lock()
	app.gw.detect = firewallx.BackendInfo{Type: firewallx.BackendUFW, Active: true}
	app.gw.v12.appAvail = []string{"OpenSSH", "WebPanel"}
	app.gw.v12.appPorts = map[string][]firewallx.PortSpec{
		"OpenSSH":  {{Port: "22", Protocol: "tcp"}},
		"WebPanel": {{Port: "8443", Protocol: "tcp"}},
	}
	app.gw.mu.Unlock()

	env := post(t, app, "/firewall/app-rule/create", &admin,
		map[string]any{"app": "Nope", "action": "allow"}, admin.csrf, origin)
	wantCode(t, env, "FW_020")
	env = post(t, app, "/firewall/app-rule/create", &admin,
		map[string]any{"app": "WebPanel", "action": "deny"}, admin.csrf, origin)
	wantCode(t, env, "FW_005")
	env = post(t, app, "/firewall/app-rule/create", &admin,
		map[string]any{"app": "WebPanel", "action": "deny", "confirmDanger": true}, admin.csrf, origin)
	wantCode(t, env, "0")
	app.gw.mu.Lock()
	app.gw.v12.appRules = []firewallx.BackendAppRule{{
		RuleKey: "allow app WebPanel", App: "WebPanel", Action: "allow", RawSpec: "WebPanel ALLOW IN Anywhere",
	}}
	app.gw.mu.Unlock()
	env = get(t, app, "/firewall/app-rule/list", &admin)
	got := map[string]any{}
	_ = json.Unmarshal(env.Data, &got)
	if !strings.Contains(string(env.Data), `"isPanelPort":true`) {
		t.Fatalf("app list isPanelPort = %s", env.Data)
	}
	env = post(t, app, "/firewall/app-rule/delete", &admin,
		map[string]any{"ruleKey": "allow app WebPanel", "confirmDanger": true}, admin.csrf, origin)
	wantCode(t, env, "0")

	// 自定义角色细粒度权限端到端：firewall.view 可读不可写（AUTH_008 +
	// missingPermission=firewall.manage）；菜单/会话 user.permissions 同源。
	env = post(t, app, "/auth/role/create", &admin, map[string]any{
		"name": "防火墙查看者", "description": "仅查看防火墙", "permissions": []string{"firewall.view"},
	}, admin.csrf, origin)
	wantCode(t, env, "0")
	var roleResp struct {
		Role struct {
			Code string `json:"code"`
		} `json:"role"`
	}
	if err := json.Unmarshal(env.Data, &roleResp); err != nil || roleResp.Role.Code == "" {
		t.Fatalf("role create data = %s err=%v", env.Data, err)
	}
	env = post(t, app, "/auth/user/create", &admin, map[string]any{
		"username": "fwviewer", "password": "viewer12345", "role": roleResp.Role.Code,
	}, admin.csrf, origin)
	wantCode(t, env, "0")
	body, _ := json.Marshal(map[string]string{"username": "fwviewer", "password": "viewer12345"})
	resp, err := http.Post(app.ts.URL+"/auth/session/login", "application/json", strings.NewReader(string(body)))
	if err != nil {
		t.Fatal(err)
	}
	loginEnv := decodeEnv(t, resp)
	wantCode(t, loginEnv, "0")
	var loginData struct {
		CSRFToken string `json:"csrfToken"`
		User      struct {
			Role        string   `json:"role"`
			RoleName    string   `json:"roleName"`
			Permissions []string `json:"permissions"`
		} `json:"user"`
	}
	_ = json.Unmarshal(loginEnv.Data, &loginData)
	if loginData.User.Role != roleResp.Role.Code || loginData.User.RoleName != "防火墙查看者" ||
		len(loginData.User.Permissions) != 1 || loginData.User.Permissions[0] != "firewall.view" {
		t.Fatalf("login user = %+v", loginData.User)
	}
	var cs cookieCSRF
	for _, c := range resp.Cookies() {
		if c.Name == "dg_session" {
			cs.cookie = c.Value
		}
	}
	cs.csrf = loginData.CSRFToken
	userSess := session{cookie: cs.cookie, csrf: cs.csrf}
	// firewall.view：读 0；写 403 AUTH_008 且附 missingPermission。
	if env := get(t, app, "/firewall/app-rule/list", &userSess); codeStr(env) != "0" {
		t.Fatalf("custom role read = %s", codeStr(env))
	}
	env = post(t, app, "/firewall/app-rule/create", &userSess,
		map[string]any{"app": "OpenSSH", "action": "allow"}, userSess.csrf, origin)
	wantCode(t, env, "AUTH_008")
	if !strings.Contains(string(env.Data), `"missingPermission":"firewall.manage"`) {
		t.Fatalf("AUTH_008 data = %s", env.Data)
	}
}

type cookieCSRF struct{ cookie, csrf string }

func strPtr(s string) *string { return &s }
