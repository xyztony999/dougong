package firewall

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/firewallx"
	fwsvc "github.com/dougong/dougong/backend/internal/service/firewall"
)

// v11_test.go 是防火墙 v1.1（C9）9 个新端点的 HTTP 全栈测试：路由可达性与
// 角色边界、能力面（capabilities / FW_013 不返回空清单）、FW_005 三维度
// 命中详情（hit / clientIp 可空）、isClientSource 标注、区域切换幂等与
// changed:false、审计动作码落库。

func firewalldV11App(t *testing.T) *testApp {
	t.Helper()
	app := newTestApp(t, fwsvc.WithInterfaces(apiFakeIfaces{names: []string{"lo", "eth0", "eth1"}}))
	app.gw.mu.Lock()
	app.gw.detect = firewallx.BackendInfo{Type: firewallx.BackendFirewalld, Active: true}
	v := "1.3.4"
	app.gw.detect.Version = &v
	app.gw.v11.defaultZone = "public"
	app.gw.v11.available = []string{"ftp", "http", "ssh", "webpanel"}
	app.gw.v11.servicePorts = map[string][]firewallx.PortSpec{
		"webpanel": {{Port: "8443", Protocol: "tcp"}},
	}
	app.gw.v11.zones = map[bool][]firewallx.BackendZone{
		false: {
			{Name: "public", Target: "default", Interfaces: []string{"eth0"}, Services: []string{"ssh"}},
			{Name: "dropzone", Target: "%%DROP%%"},
		},
		true: {
			{Name: "public", Target: "default", Services: []string{"ssh"}},
			{Name: "dropzone", Target: "%%DROP%%"},
		},
	}
	app.gw.addRes = firewallx.AddResult{RuleKey: "service:webpanel", PermanentOK: true, RuntimeOK: true}
	app.gw.v11.setDefault = firewallx.DualResult{PermanentOK: true, RuntimeOK: true}
	app.gw.v11.bind = firewallx.DualResult{PermanentOK: true, RuntimeOK: true}
	app.gw.mu.Unlock()
	return app
}

// TestV11RoutesAndBoundaries 9 端点可达性与角色边界：读六接口两角色、写六
// 接口 admin 专属（readonly AUTH_008）+ CSRF。
func TestV11RoutesAndBoundaries(t *testing.T) {
	app := firewalldV11App(t)
	admin := initWizardAndLogin(t, app)
	readonly := loginAndCreateReadonly(t, app, admin)

	for _, path := range []string{
		"/firewall/service-rule/list", "/firewall/address-rule/list", "/firewall/zone/list",
	} {
		env := get(t, app, path, &admin)
		wantCode(t, env, "0")
		env = get(t, app, path, &readonly)
		wantCode(t, env, "0")
	}
	for _, path := range []string{
		"/firewall/service-rule/create", "/firewall/service-rule/delete",
		"/firewall/address-rule/create", "/firewall/address-rule/delete",
		"/firewall/zone/set-default", "/firewall/zone/bind-interface",
	} {
		env := post(t, app, path, &readonly, map[string]any{"x": 1}, readonly.csrf, app.ts.URL)
		wantCode(t, env, "AUTH_008")
		// admin 无 CSRF → AUTH_003（CsrfGuard）。
		env = post(t, app, path, &admin, map[string]any{"x": 1}, "", app.ts.URL)
		wantCode(t, env, "AUTH_003")
	}
}

// TestBackendStatusCapabilitiesV11 status 增 capabilities；firewalld
// supportedActions 三值（FW_004 收窄至 limit——Gate 1 W-01 订正口径）。
func TestBackendStatusCapabilitiesV11(t *testing.T) {
	app := firewalldV11App(t)
	admin := initWizardAndLogin(t, app)
	env := get(t, app, "/firewall/backend/status", &admin)
	wantCode(t, env, "0")
	var data struct {
		Backend          string   `json:"backend"`
		SupportedActions []string `json:"supportedActions"`
		Capabilities     []string `json:"capabilities"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode: %v (%s)", err, env.Data)
	}
	if data.Backend != "firewalld" || len(data.SupportedActions) != 3 {
		t.Fatalf("supportedActions = %v（v1.1 allow/deny/reject）", data.SupportedActions)
	}
	// v1.2 能力面扩六项（firewalld 九项：含 forward_port / masquerade / icmp_block /
	// geo_block / outbound_rule）。
	if len(data.Capabilities) != 9 {
		t.Fatalf("capabilities = %v", data.Capabilities)
	}
}

// TestServiceRuleFlow 清单（zone 随行 + availableServices）→ create 校验链
// （FW_012 / limit FW_001 / deny 命中 FW_005 hit=panel_port）→ 确认创建 →
// 删除 → 审计动作码 firewall_service_rule_created。
func TestServiceRuleFlow(t *testing.T) {
	app := firewalldV11App(t)
	admin := initWizardAndLogin(t, app)

	env := get(t, app, "/firewall/service-rule/list", &admin)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"zone":"public"`) ||
		!strings.Contains(string(env.Data), `"availableServices":["ftp","http","ssh","webpanel"]`) {
		t.Fatalf("清单随行字段缺失: %s", env.Data)
	}
	// 服务名不在候选 → FW_012。
	env = post(t, app, "/firewall/service-rule/create", &admin, map[string]any{
		"service": "nope", "action": "allow"}, admin.csrf, app.ts.URL)
	wantCode(t, env, "FW_012")
	// limit → FW_001（服务规则动作面固定三值）。
	env = post(t, app, "/firewall/service-rule/create", &admin, map[string]any{
		"service": "http", "action": "limit"}, admin.csrf, app.ts.URL)
	wantCode(t, env, "FW_001")
	// deny 命中面板端口（webpanel=8443）→ FW_005 hit=panel_port + service。
	env = post(t, app, "/firewall/service-rule/create", &admin, map[string]any{
		"service": "webpanel", "action": "deny"}, admin.csrf, app.ts.URL)
	wantCode(t, env, "FW_005")
	if !strings.Contains(string(env.Data), `"hit":"panel_port"`) ||
		!strings.Contains(string(env.Data), `"service":"webpanel"`) {
		t.Fatalf("FW_005 data = %s", env.Data)
	}
	// 确认后创建成功。
	env = post(t, app, "/firewall/service-rule/create", &admin, map[string]any{
		"service": "webpanel", "action": "deny", "confirmDanger": true}, admin.csrf, app.ts.URL)
	wantCode(t, env, "0")
	// 审计。
	found := false
	for _, e := range app.rec.snapshot() {
		if e.Action == "firewall_service_rule_created" && e.ObjectType == "firewall_service_rule" {
			found = true
		}
	}
	if !found {
		t.Fatal("缺少 firewall_service_rule_created 审计")
	}
	// 删除（规则面板外已删 → FW_003）。
	env = post(t, app, "/firewall/service-rule/delete", &admin, map[string]any{
		"ruleKey": "service:ghost"}, admin.csrf, app.ts.URL)
	wantCode(t, env, "FW_003")
}

// TestAddressRuleFlow 名单流：清单 isClientSource 标注（覆盖请求者 / 无法归因
// 从严）→ create 黑名单覆盖请求者 FW_005 hit=client_source（clientIp）→ 无法
// 归因 clientIp=null → 确认创建 → FW_006 等价 → 删除审计。
func TestAddressRuleFlow(t *testing.T) {
	app := newTestApp(t)
	app.gw.mu.Lock()
	app.gw.v11.addresses = []firewallx.BackendAddressRule{
		{RuleKey: "allow from 198.51.100.0/24", Address: "198.51.100.0/24", Action: "allow"},
	}
	app.gw.mu.Unlock()
	admin := initWizardAndLogin(t, app)

	// HTTP 全栈经 httptest——请求者为 127.0.0.1（直连回环=无法归因到具体访客
	// 地址），isClientSource 从严全 true。
	env := get(t, app, "/firewall/address-rule/list", &admin)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"isClientSource":true`) {
		t.Fatalf("isClientSource = %s（无法归因应从严 true）", env.Data)
	}
	if !strings.Contains(string(env.Data), `"family":"ipv4"`) ||
		!strings.Contains(string(env.Data), `"listType":"whitelist"`) {
		t.Fatalf("family/listType 派生缺失: %s", env.Data)
	}
	// 非法地址 FW_011。
	env = post(t, app, "/firewall/address-rule/create", &admin, map[string]any{
		"address": "not-an-ip", "action": "deny"}, admin.csrf, app.ts.URL)
	wantCode(t, env, "FW_011")
	// 无法归因 + 黑名单 → FW_005 hit=client_source、clientIp=null。
	env = post(t, app, "/firewall/address-rule/create", &admin, map[string]any{
		"address": "0.0.0.0/0", "action": "deny"}, admin.csrf, app.ts.URL)
	wantCode(t, env, "FW_005")
	if !strings.Contains(string(env.Data), `"hit":"client_source"`) ||
		strings.Contains(string(env.Data), `"clientIp":`) &&
			!strings.Contains(string(env.Data), `"clientIp":null`) {
		t.Fatalf("FW_005 data = %s（clientIp 应为 null）", env.Data)
	}
	// 确认后创建。
	app.gw.mu.Lock()
	app.gw.addRes = firewallx.AddResult{RuleKey: "deny from 0.0.0.0/0", PermanentOK: true, RuntimeOK: true}
	app.gw.mu.Unlock()
	env = post(t, app, "/firewall/address-rule/create", &admin, map[string]any{
		"address": "0.0.0.0/0", "action": "deny", "confirmDanger": true}, admin.csrf, app.ts.URL)
	wantCode(t, env, "0")
	// 等价条目 FW_006。
	app.gw.mu.Lock()
	app.gw.addErr = firewallx.ErrAlreadyExists
	app.gw.mu.Unlock()
	env = post(t, app, "/firewall/address-rule/create", &admin, map[string]any{
		"address": "10.9.9.9", "action": "deny", "confirmDanger": true}, admin.csrf, app.ts.URL)
	wantCode(t, env, "FW_006")
	// 删除（存在性复核 FW_003）。
	env = post(t, app, "/firewall/address-rule/delete", &admin, map[string]any{
		"ruleKey": "deny from ghost", "confirmDanger": true}, admin.csrf, app.ts.URL)
	wantCode(t, env, "FW_003")
	found := false
	for _, e := range app.rec.snapshot() {
		if e.Action == "firewall_address_rule_created" && e.ObjectType == "firewall_address_rule" {
			found = true
		}
	}
	if !found {
		t.Fatal("缺少 firewall_address_rule_created 审计")
	}
}

// TestZoneFlow 区域流：清单（defaultZone 排首 + interfaces 归属 +
// allowsPanelPort）→ ufw 后端 FW_013 → set-default 未知区域 FW_014 → 幂等
// changed:false → dropzone 涉险 FW_005 hit=zone_switch → 确认切换 changed:true
// → bind-interface FW_015 / 确认绑定 → 审计动作码。
func TestZoneFlow(t *testing.T) {
	app := firewalldV11App(t)
	admin := initWizardAndLogin(t, app)

	env := get(t, app, "/firewall/zone/list", &admin)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"defaultZone":"public"`) ||
		!strings.Contains(string(env.Data), `"allowsPanelPort":false`) ||
		!strings.Contains(string(env.Data), `"zone":"public"`) {
		t.Fatalf("zone list 载荷缺失: %s", env.Data)
	}
	// ufw 后端 → FW_013。
	app.gw.mu.Lock()
	app.gw.detect = activeUFWInfo()
	app.gw.mu.Unlock()
	env = get(t, app, "/firewall/zone/list", &admin)
	wantCode(t, env, "FW_013")
	app.gw.mu.Lock()
	app.gw.detect = firewalldV11AppDetect()
	app.gw.mu.Unlock()
	// 未知区域 FW_014。
	env = post(t, app, "/firewall/zone/set-default", &admin, map[string]any{"zone": "ghost"}, admin.csrf, app.ts.URL)
	wantCode(t, env, "FW_014")
	// 幂等 changed:false。
	env = post(t, app, "/firewall/zone/set-default", &admin, map[string]any{"zone": "public"}, admin.csrf, app.ts.URL)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"changed":false`) {
		t.Fatalf("幂等响应 = %s", env.Data)
	}
	// dropzone（%%DROP%%）→ FW_005 hit=zone_switch。
	env = post(t, app, "/firewall/zone/set-default", &admin, map[string]any{"zone": "dropzone"}, admin.csrf, app.ts.URL)
	wantCode(t, env, "FW_005")
	if !strings.Contains(string(env.Data), `"hit":"zone_switch"`) ||
		!strings.Contains(string(env.Data), `"zone":"dropzone"`) {
		t.Fatalf("FW_005 data = %s", env.Data)
	}
	// 确认切换。
	env = post(t, app, "/firewall/zone/set-default", &admin, map[string]any{
		"zone": "dropzone", "confirmDanger": true}, admin.csrf, app.ts.URL)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"changed":true`) {
		t.Fatalf("切换响应 = %s", env.Data)
	}
	// bind-interface：未知网卡 FW_015。
	env = post(t, app, "/firewall/zone/bind-interface", &admin, map[string]any{
		"zone": "public", "interface": "eth9"}, admin.csrf, app.ts.URL)
	wantCode(t, env, "FW_015")
	// 确认绑定（eth1 未绑定任一区域 → 实际执行；eth0 已属 public → 幂等
	// changed:false 不执行不记审计——I-20/I-21）。
	env = post(t, app, "/firewall/zone/bind-interface", &admin, map[string]any{
		"zone": "public", "interface": "eth1", "confirmDanger": true}, admin.csrf, app.ts.URL)
	wantCode(t, env, "0")
	found := map[string]bool{}
	for _, e := range app.rec.snapshot() {
		switch e.Action {
		case "firewall_zone_default_changed":
			if e.ObjectType != "firewall_zone" {
				t.Fatalf("zone 审计 objectType = %s", e.ObjectType)
			}
			found["default"] = true
		case "firewall_zone_interface_changed":
			found["iface"] = true
		}
	}
	if !found["default"] || !found["iface"] {
		t.Fatalf("区域审计缺失: %+v", found)
	}
}

// firewalldV11AppDetect 重组 firewalld 探测结论（用例中切后端后复位）。
func firewalldV11AppDetect() firewallx.BackendInfo {
	v := "1.3.4"
	return firewallx.BackendInfo{Type: firewallx.BackendFirewalld, Active: true, Version: &v}
}

// TestPortListZoneSuffix V1.1 清单随行 zone 字段在 rule/list 生效（firewalld
// → "public"；ufw → null）。
func TestPortListZoneSuffix(t *testing.T) {
	app := firewalldV11App(t)
	admin := initWizardAndLogin(t, app)
	env := get(t, app, "/firewall/rule/list", &admin)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"zone":"public"`) {
		t.Fatalf("rule/list backend.zone = %s", env.Data)
	}
	// ufw → null。
	app.gw.mu.Lock()
	app.gw.detect = activeUFWInfo()
	app.gw.mu.Unlock()
	env = get(t, app, "/firewall/rule/list", &admin)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"zone":null`) {
		t.Fatalf("ufw backend.zone = %s（应为 null）", env.Data)
	}
}
