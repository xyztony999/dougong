package firewall

import (
	"context"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/firewallx"
	"github.com/dougong/dougong/backend/internal/adapter/netlisten"
	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// v11_test.go 是防火墙 v1.1（C9）的服务层测试：capabilities / supportedActions
// 扩展、服务规则与名单与区域三组编排（校验链 / 能力面 / 三维度涉险 / 双写 /
// 审计）、来源归因判定（D-16 / Gate 1 W-02）与纯函数判定。后端命令不出本包
// 单测边界（fake Gateway 注入）。

func newV11Service(gw *fakeGateway, opts ...Option) *Service {
	return New(gw, &fakeListen{}, StaticPanelListen(8443), &fakeRecorder{}, opts...)
}

func firewalldActive() firewallx.BackendInfo {
	v := "1.3.4"
	return firewallx.BackendInfo{Type: firewallx.BackendFirewalld, Active: true, Version: &v}
}

func sym(err error) string {
	var ec *errcode.Error
	if asFwErr(err, &ec) {
		return ec.Symbol()
	}
	return ""
}

func asFwErr(err error, tgt **errcode.Error) bool {
	for err != nil {
		if e, ok := err.(*errcode.Error); ok {
			*tgt = e
			return true
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}

// ---------- 能力面与动作面（D-01/D-19） ----------

// TestCapabilitiesMatrix capabilities 权威面：firewalld 全四值 / ufw 两值 /
// none 空；FW_004 收窄至 limit（deny/reject 经富规则支持——Gate 1 W-01 订正
// 后口径）。
func TestCapabilitiesMatrix(t *testing.T) {
	// v1.2 能力面扩项：firewalld 九项 / ufw 四项（含 app_rule / outbound_rule）。
	if caps := Capabilities(firewallx.BackendFirewalld); len(caps) != 9 {
		t.Fatalf("firewalld capabilities = %v, want 9 值", caps)
	}
	if caps := Capabilities(firewallx.BackendUFW); len(caps) != 4 ||
		caps[0] != CapPortRule || caps[1] != CapAddressRule ||
		caps[2] != CapAppRule || caps[3] != CapOutboundRule {
		t.Fatalf("ufw capabilities = %v", caps)
	}
	if caps := Capabilities(firewallx.BackendNone); len(caps) != 0 {
		t.Fatalf("none capabilities = %v", caps)
	}
	fwActs := SupportedActions(firewallx.BackendFirewalld)
	if len(fwActs) != 3 {
		t.Fatalf("firewalld supportedActions = %v, want [allow deny reject]（limit 不支持）", fwActs)
	}
	if ufwActs := SupportedActions(firewallx.BackendUFW); len(ufwActs) != 4 {
		t.Fatalf("ufw supportedActions = %v", ufwActs)
	}
}

// TestBackendStatusShape status 响应含 capabilities；ufw 清单 backend.zone 为
// null（D-12）。
func TestBackendStatusShape(t *testing.T) {
	gw := &fakeGateway{detect: firewalldActive()}
	gw.v11.defaultZone = "public"
	s := newV11Service(gw)
	data, err := s.BackendStatus(context.Background())
	if err != nil {
		t.Fatalf("status = %v", err)
	}
	if len(data.Capabilities) != 9 {
		t.Fatalf("capabilities = %v", data.Capabilities)
	}
	// ufw：zone=null。
	gw2 := &fakeGateway{detect: activeUFW()}
	s2 := newV11Service(gw2)
	rules, err := s2.RuleList(context.Background(), "", "")
	if err != nil {
		t.Fatalf("rule list = %v", err)
	}
	if rules.Backend.Zone != nil {
		t.Fatalf("ufw zone = %v, want null", *rules.Backend.Zone)
	}
	// firewalld：zone=默认区域名。
	gw.v11.zones = map[bool][]firewallx.BackendZone{false: {{Name: "public"}}}
	rl, err := s.RuleList(context.Background(), "", "")
	if err != nil {
		t.Fatalf("rule list fw = %v", err)
	}
	if rl.Backend.Zone == nil || *rl.Backend.Zone != "public" {
		t.Fatalf("firewalld zone = %v, want public", rl.Backend.Zone)
	}
}

// ---------- 服务规则（§4.2） ----------

func serviceRuleGW() *fakeGateway {
	gw := &fakeGateway{detect: firewalldActive()}
	gw.v11.available = []string{"ftp", "http", "ssh"}
	gw.v11.servicePorts = map[string][]firewallx.PortSpec{
		"http": {{Port: "80", Protocol: "tcp"}, {Port: "443", Protocol: "tcp"}},
		"ssh":  {{Port: "22", Protocol: "tcp"}},
	}
	gw.addRes = firewallx.AddResult{RuleKey: "service:http", PermanentOK: true, RuntimeOK: true}
	gw.delRes = firewallx.DelResult{PermanentOK: true, RuntimeOK: true}
	return gw
}

// TestServiceRuleListCapability ufw 后端访问服务规则 → FW_013（不返回空清单）。
func TestServiceRuleListCapability(t *testing.T) {
	gw := &fakeGateway{detect: activeUFW()}
	s := newV11Service(gw)
	if _, err := s.ServiceRuleList(context.Background()); sym(err) != "FW_013" {
		t.Fatalf("ufw 服务规则 = %v, want FW_013", err)
	}
	gw.detect = firewallx.BackendInfo{Type: firewallx.BackendNone}
	if _, err := s.ServiceRuleList(context.Background()); sym(err) != "FW_009" {
		t.Fatalf("none = %v, want FW_009（FW_009 先于 FW_013——后端可用前置）", err)
	}
}

// TestServiceRuleListProjection 清单投影：原生条目 ruleKey=service:<name>、
// isPanelPort 标注（覆盖 8443 → true；不覆盖 → false；解析失败 → null）、
// availableServices 随行。
func TestServiceRuleListProjection(t *testing.T) {
	gw := serviceRuleGW()
	gw.v11.services = []firewallx.BackendServiceRule{
		{RuleKey: "service:http", Service: "http", Action: "allow", RawSpec: "http"},
	}
	gw.v11.defaultZone = "public"
	gw.v11.serviceFail = map[string]bool{"broken": true}
	s := newV11Service(gw)
	data, err := s.ServiceRuleList(context.Background())
	if err != nil {
		t.Fatalf("list = %v", err)
	}
	if data.Backend.Zone == nil || *data.Backend.Zone != "public" {
		t.Fatalf("zone = %v", data.Backend.Zone)
	}
	if len(data.AvailableServices) != 3 || data.AvailableServices[0] != "ftp" {
		t.Fatalf("availableServices = %v（字典序）", data.AvailableServices)
	}
	item := data.Items[0]
	if item.RuleKey != "service:http" || item.IsPanelPort == nil || *item.IsPanelPort {
		t.Fatalf("http 条目 = %+v（80/443 不覆盖 8443 → false）", item)
	}
	// 面板端口命中的服务。
	gw.v11.servicePorts["webpanel"] = []firewallx.PortSpec{{Port: "8443", Protocol: "tcp"}}
	gw.v11.services = append(gw.v11.services,
		firewallx.BackendServiceRule{RuleKey: "service:webpanel", Service: "webpanel", Action: "allow"})
	// 解析失败 → null（从严按可能命中处理）。
	gw.v11.services = append(gw.v11.services,
		firewallx.BackendServiceRule{RuleKey: "service:broken", Service: "broken", Action: "allow"})
	data, err = s.ServiceRuleList(context.Background())
	if err != nil {
		t.Fatalf("list2 = %v", err)
	}
	byName := map[string]*bool{}
	for _, it := range data.Items {
		byName[it.Service] = it.IsPanelPort
	}
	if byName["webpanel"] == nil || !*byName["webpanel"] {
		t.Fatalf("webpanel isPanelPort = %v, want true", byName["webpanel"])
	}
	if byName["broken"] != nil {
		t.Fatalf("broken isPanelPort = %v, want null", byName["broken"])
	}
}

// TestCreateServiceRuleValidation 校验链：FW_012（形态/不存在）→ FW_001
// （limit）→ 成功走原生 --add-service。
func TestCreateServiceRuleValidation(t *testing.T) {
	gw := serviceRuleGW()
	s := newV11Service(gw)
	ctx := context.Background()
	actor := &authsvc.Identity{UserID: 1, Username: "admin"}
	if _, err := s.CreateServiceRule(ctx, actor, CreateServiceParams{Service: "bad name!", Action: "allow"}); sym(err) != "FW_012" {
		t.Fatalf("形态 = %v, want FW_012", err)
	}
	if _, err := s.CreateServiceRule(ctx, actor, CreateServiceParams{Service: "mysql", Action: "allow"}); sym(err) != "FW_012" {
		t.Fatalf("不在候选 = %v, want FW_012", err)
	}
	if _, err := s.CreateServiceRule(ctx, actor, CreateServiceParams{Service: "http", Action: "limit"}); sym(err) != "FW_001" {
		t.Fatalf("limit = %v, want FW_001（服务规则动作面固定三值）", err)
	}
	data, err := s.CreateServiceRule(ctx, actor, CreateServiceParams{Service: "http", Action: "allow"})
	if err != nil {
		t.Fatalf("成功 = %v", err)
	}
	if data.RuleKey != "service:http" {
		t.Fatalf("ruleKey = %s", data.RuleKey)
	}
	calls := gw.addServiceCallsSnapshot()
	if len(calls) != 1 || calls[0].Service != "http" || calls[0].Action != "allow" || calls[0].Source != "" {
		t.Fatalf("addService 调用 = %+v", calls)
	}
}

// TestCreateServiceRuleDenyDanger deny 服务命中面板端口 → FW_005
// hit=panel_port（data.service）；confirmDanger 后放行；无法判定（解析失败）
// 从严涉险。
func TestCreateServiceRuleDenyDanger(t *testing.T) {
	gw := serviceRuleGW()
	gw.v11.available = append(gw.v11.available, "webpanel", "opaque")
	gw.v11.servicePorts["webpanel"] = []firewallx.PortSpec{{Port: "8443", Protocol: "tcp"}}
	gw.v11.serviceFail = map[string]bool{"opaque": true}
	s := newV11Service(gw)
	ctx := context.Background()
	actor := &authsvc.Identity{UserID: 1, Username: "admin"}
	_, err := s.CreateServiceRule(ctx, actor, CreateServiceParams{Service: "webpanel", Action: "deny"})
	if sym(err) != "FW_005" {
		t.Fatalf("= %v, want FW_005", err)
	}
	var ec *errcode.Error
	asFwErr(err, &ec)
	if d, ok := ec.Data().(DangerData); !ok || d.Hit != HitPanelPort || d.PanelPort != 8443 ||
		d.Service == nil || *d.Service != "webpanel" || d.RulePort != nil {
		t.Fatalf("FW_005 data = %+v", ec.Data())
	}
	if _, err := s.CreateServiceRule(ctx, actor, CreateServiceParams{Service: "webpanel",
		Action: "deny", ConfirmDanger: true}); err != nil {
		t.Fatalf("确认后 = %v, want 放行", err)
	}
	// allow 服务即使命中面板端口也不涉险（放行不封锁入口）。
	gw.addRes = firewallx.AddResult{RuleKey: "service:webpanel", PermanentOK: true, RuntimeOK: true}
	if _, err := s.CreateServiceRule(ctx, actor, CreateServiceParams{Service: "webpanel", Action: "allow"}); err != nil {
		t.Fatalf("allow = %v, want nil", err)
	}
	// 无法判定 → 从严涉险。
	if _, err := s.CreateServiceRule(ctx, actor, CreateServiceParams{Service: "opaque", Action: "reject"}); sym(err) != "FW_005" {
		t.Fatalf("无法判定 = %v, want FW_005（从严）", err)
	}
}

// TestDeleteServiceRule 不存在 FW_003；allow 族命中面板端口 FW_005；成功审计。
func TestDeleteServiceRule(t *testing.T) {
	gw := serviceRuleGW()
	gw.v11.services = []firewallx.BackendServiceRule{
		{RuleKey: "service:webpanel", Service: "webpanel", Action: "allow"},
		{RuleKey: "service:http", Service: "http", Action: "allow"},
	}
	gw.v11.servicePorts["webpanel"] = []firewallx.PortSpec{{Port: "8443", Protocol: "tcp"}}
	s := newV11Service(gw)
	ctx := context.Background()
	actor := &authsvc.Identity{UserID: 1, Username: "admin"}
	if _, err := s.DeleteServiceRule(ctx, actor, "service:ghost", false); sym(err) != "FW_003" {
		t.Fatalf("不存在 = %v, want FW_003", err)
	}
	_, err := s.DeleteServiceRule(ctx, actor, "service:webpanel", false)
	if sym(err) != "FW_005" {
		t.Fatalf("allow 族命中 = %v, want FW_005", err)
	}
	data, err := s.DeleteServiceRule(ctx, actor, "service:webpanel", true)
	if err != nil || !data.Deleted {
		t.Fatalf("确认删除 = %v", err)
	}
	if calls := gw.v11.delServiceCalls; len(calls) != 1 || calls[0] != "service:webpanel" {
		t.Fatalf("delService 调用 = %v", calls)
	}
}

// ---------- 名单条目（§4.3） ----------

func addressRuleGW() *fakeGateway {
	gw := &fakeGateway{detect: activeUFW()}
	gw.addRes = firewallx.AddResult{RuleKey: "allow from 198.51.100.7", PermanentOK: true, RuntimeOK: true}
	gw.delRes = firewallx.DelResult{PermanentOK: true, RuntimeOK: true}
	return gw
}

// TestAddressRuleListProjection 名单投影：family/listType 派生、isClientSource
// 标注（覆盖请求者 → true；无法归因 → 全部从严 true）、action 筛选、排序。
func TestAddressRuleListProjection(t *testing.T) {
	gw := addressRuleGW()
	gw.v11.addresses = []firewallx.BackendAddressRule{
		{RuleKey: "deny from 203.0.113.9", Address: "203.0.113.9", Action: "deny"},
		{RuleKey: "allow from fd00::5", Address: "fd00::5", Action: "allow"},
		{RuleKey: "allow from 198.51.100.0/24", Address: "198.51.100.0/24", Action: "allow"},
	}
	s := newV11Service(gw)
	// 请求者 198.51.100.77（直连、可归因）——落进 198.51.100.0/24。
	cs := ClientSource{ClientIP: "198.51.100.77", PeerIP: "198.51.100.77"}
	data, err := s.AddressRuleList(context.Background(), cs, "")
	if err != nil {
		t.Fatalf("list = %v", err)
	}
	marked := map[string]bool{}
	for _, it := range data.Items {
		marked[it.Address] = it.IsClientSource
		fam := addressFamily(it.Address)
		switch it.Address {
		case "fd00::5":
			if fam != FamilyIPv6 || it.ListType != ListTypeWhitelist {
				t.Fatalf("v6 whitelist 条目 = %+v", it)
			}
		case "203.0.113.9":
			if it.ListType != ListTypeBlacklist {
				t.Fatalf("blacklist 条目 = %+v", it)
			}
		}
	}
	if !marked["198.51.100.0/24"] {
		t.Fatal("覆盖请求者的条目 isClientSource 应为 true")
	}
	if marked["203.0.113.9"] {
		t.Fatal("不覆盖请求者的条目 isClientSource 应为 false")
	}
	// 白名单筛选 action=allow。
	data, err = s.AddressRuleList(context.Background(), cs, "allow")
	if err != nil {
		t.Fatalf("filter = %v", err)
	}
	for _, it := range data.Items {
		if it.Action != "allow" {
			t.Fatalf("筛选泄漏: %+v", it)
		}
	}
	// 无法归因（同机 nginx 未透传 XFF：client==peer==127.0.0.1，127.0.0.1 ∈
	// 默认可信代理）→ 全部从严 true。
	csUnattr := ClientSource{ClientIP: "127.0.0.1", PeerIP: "127.0.0.1"}
	sTrusted := newV11Service(gw, WithTrustedProxies([]string{"127.0.0.1", "::1"}))
	data, err = sTrusted.AddressRuleList(context.Background(), csUnattr, "")
	if err != nil {
		t.Fatalf("list unattr = %v", err)
	}
	for _, it := range data.Items {
		if !it.IsClientSource {
			t.Fatalf("无法归因时 %s isClientSource 应从严 true", it.Address)
		}
	}
}

// TestCreateAddressRuleValidationAndDanger FW_011/FW_001 校验；黑名单覆盖请求
// 者 → FW_005 hit=client_source（data.clientIp）；无法归因 → clientIp=null +
// 从严文案；确认后放行。
func TestCreateAddressRuleValidationAndDanger(t *testing.T) {
	gw := addressRuleGW()
	s := newV11Service(gw, WithTrustedProxies([]string{"127.0.0.1"}))
	ctx := context.Background()
	actor := &authsvc.Identity{UserID: 1, Username: "admin"}
	cs := ClientSource{ClientIP: "198.51.100.77", PeerIP: "198.51.100.77"}

	if _, err := s.CreateAddressRule(ctx, actor, cs,
		CreateAddressParams{Address: "999.1.2.3", Action: "deny"}); sym(err) != "FW_011" {
		t.Fatalf("非法地址 = %v, want FW_011", err)
	}
	if _, err := s.CreateAddressRule(ctx, actor, cs,
		CreateAddressParams{Address: "198.51.100.7", Action: "limit"}); sym(err) != "FW_001" {
		t.Fatalf("limit = %v, want FW_001", err)
	}
	// 黑名单覆盖请求者 → FW_005（clientIp 携带）。
	_, err := s.CreateAddressRule(ctx, actor, cs,
		CreateAddressParams{Address: "198.51.100.0/24", Action: "deny"})
	if sym(err) != "FW_005" {
		t.Fatalf("覆盖 = %v, want FW_005", err)
	}
	var ec *errcode.Error
	asFwErr(err, &ec)
	if d, ok := ec.Data().(DangerData); !ok || d.Hit != HitClientSource ||
		d.ClientIP == nil || *d.ClientIP != "198.51.100.77" || d.RulePort != nil ||
		d.Address == nil || *d.Address != "198.51.100.0/24" || d.PanelPort != 8443 {
		t.Fatalf("FW_005 data = %+v", ec.Data())
	}
	if d := ec.Data().(DangerData); d.Hint == "" || strings.Contains(d.Hint, "无法确定") {
		t.Fatalf("可归因时 hint = %q, want 覆盖口径文案", d.Hint)
	}
	// 确认后放行（ufw 命令参数数组形态由网关拼装——ruleKey <action> from <addr>）。
	gw.addRes = firewallx.AddResult{RuleKey: "deny from 198.51.100.0/24", PermanentOK: true, RuntimeOK: true}
	data, err := s.CreateAddressRule(ctx, actor, cs,
		CreateAddressParams{Address: "198.51.100.0/24", Action: "deny", ConfirmDanger: true})
	if err != nil || data.RuleKey != "deny from 198.51.100.0/24" {
		t.Fatalf("确认后 = %v (%+v)", err, data)
	}
	if calls := gw.addAddressCallsSnapshot(); len(calls) != 1 ||
		calls[0] != (firewallx.AddressSpec{Address: "198.51.100.0/24", Action: "deny"}) {
		t.Fatalf("addAddress = %+v", calls)
	}
	// 无法归因 + 黑名单 → FW_005 且 clientIp=null、从严文案。
	csLocal := ClientSource{ClientIP: "127.0.0.1", PeerIP: "127.0.0.1"}
	_, err = s.CreateAddressRule(ctx, actor, csLocal,
		CreateAddressParams{Address: "0.0.0.0/0", Action: "deny"})
	if sym(err) != "FW_005" {
		t.Fatalf("无法归因 = %v, want FW_005", err)
	}
	asFwErr(err, &ec)
	d := ec.Data().(DangerData)
	if d.ClientIP != nil {
		t.Fatalf("无法归因时 clientIp = %v, want null", *d.ClientIP)
	}
	if !strings.Contains(d.Hint, "无法确定你当前的访问地址") {
		t.Fatalf("从严 hint = %q", d.Hint)
	}
	// 白名单（allow）不触发来源维度涉险。
	gw.addRes = firewallx.AddResult{RuleKey: "allow from 198.51.100.0/24", PermanentOK: true, RuntimeOK: true}
	if _, err := s.CreateAddressRule(ctx, actor, cs,
		CreateAddressParams{Address: "198.51.100.0/24", Action: "allow"}); err != nil {
		t.Fatalf("allow 不涉险 = %v", err)
	}
}

// TestDeleteAddressRule 白名单条目覆盖请求者 → FW_005；不存在 FW_003。
func TestDeleteAddressRule(t *testing.T) {
	gw := addressRuleGW()
	gw.v11.addresses = []firewallx.BackendAddressRule{
		{RuleKey: "allow from 198.51.100.0/24", Address: "198.51.100.0/24", Action: "allow"},
		{RuleKey: "deny from 203.0.113.9", Address: "203.0.113.9", Action: "deny"},
	}
	s := newV11Service(gw, WithTrustedProxies([]string{"127.0.0.1"}))
	ctx := context.Background()
	actor := &authsvc.Identity{UserID: 1, Username: "admin"}
	cs := ClientSource{ClientIP: "198.51.100.77", PeerIP: "198.51.100.77"}
	if _, err := s.DeleteAddressRule(ctx, actor, cs, "allow from ghost", false); sym(err) != "FW_003" {
		t.Fatalf("不存在 = %v, want FW_003", err)
	}
	if _, err := s.DeleteAddressRule(ctx, actor, cs, "allow from 198.51.100.0/24", false); sym(err) != "FW_005" {
		t.Fatalf("白名单覆盖请求者 = %v, want FW_005", err)
	}
	data, err := s.DeleteAddressRule(ctx, actor, cs, "allow from 198.51.100.0/24", true)
	if err != nil || !data.Deleted {
		t.Fatalf("确认删除 = %v", err)
	}
	// 黑名单条目删除不涉险（移除限制不会把自己挡在外面）。
	if _, err := s.DeleteAddressRule(ctx, actor, cs, "deny from 203.0.113.9", false); err != nil {
		t.Fatalf("黑名单删除 = %v", err)
	}
}

// ---------- 来源归因判定（D-16 / Gate 1 W-02） ----------

// TestSourceAttributable 归因判定表：XFF 取到非对端地址=归因成立；回退到可信
// 代理=不成立（同机 nginx 未透传 XFF 主场景）；回环/不可路由对端=不成立；
// 直连公网/局域网对端=成立。
func TestSourceAttributable(t *testing.T) {
	s := newV11Service(&fakeGateway{}, WithTrustedProxies([]string{"127.0.0.1", "::1", "10.0.0.9"}))
	cases := []struct {
		name string
		cs   ClientSource
		want bool
	}{
		{"xff resolved", ClientSource{ClientIP: "203.0.113.5", PeerIP: "127.0.0.1"}, true},
		{"direct public", ClientSource{ClientIP: "203.0.113.5", PeerIP: "203.0.113.5"}, true},
		{"direct lan", ClientSource{ClientIP: "192.168.1.9", PeerIP: "192.168.1.9"}, true},
		{"nginx no xff", ClientSource{ClientIP: "127.0.0.1", PeerIP: "127.0.0.1"}, false},
		{"trusted proxy fallback v6", ClientSource{ClientIP: "::1", PeerIP: "::1"}, false},
		{"unregistered proxy fallback", ClientSource{ClientIP: "10.0.0.9", PeerIP: "10.0.0.9"}, false},
		{"loopback untrusted", ClientSource{ClientIP: "127.0.0.1", PeerIP: "127.0.0.1"}, false},
		{"linklocal", ClientSource{ClientIP: "169.254.3.4", PeerIP: "169.254.3.4"}, false},
		{"unparseable", ClientSource{ClientIP: "", PeerIP: "127.0.0.1"}, false},
	}
	for _, tc := range cases {
		if got := s.sourceAttributable(tc.cs); got != tc.want {
			t.Fatalf("%s: attributable = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// TestAddressCoversAddress 地址范围覆盖判定（单 IP / CIDR / v6 / 族不匹配）。
func TestAddressCoversAddress(t *testing.T) {
	cases := []struct {
		entry, target string
		want          bool
	}{
		{"198.51.100.7", "198.51.100.7", true},
		{"198.51.100.7", "198.51.100.8", false},
		{"198.51.100.0/24", "198.51.100.77", true},
		{"198.51.100.0/24", "203.0.113.1", false},
		{"fd00::/8", "fd42::5", true},
		{"198.51.100.0/24", "fd42::5", false},
	}
	for _, tc := range cases {
		if got := addressCoversAddress(tc.entry, tc.target); got != tc.want {
			t.Fatalf("covers(%q, %q) = %v, want %v", tc.entry, tc.target, got, tc.want)
		}
	}
}

// ---------- 区域（§4.4） ----------

func zoneGW() *fakeGateway {
	gw := &fakeGateway{detect: firewalldActive()}
	gw.v11.defaultZone = "public"
	gw.v11.zones = map[bool][]firewallx.BackendZone{
		false: {
			{Name: "block", Target: "%%REJECT%%"},
			{Name: "public", Target: "default", Interfaces: []string{"eth0"},
				Services: []string{"ssh"}, Ports: []string{}},
			{Name: "dropzone", Target: "%%DROP%%"},
			{Name: "wide", Target: "default", Ports: []string{"8443/tcp"}},
		},
		true: {
			{Name: "block", Target: "%%REJECT%%"},
			{Name: "public", Target: "default", Services: []string{"ssh"}},
			{Name: "dropzone", Target: "%%DROP%%"},
			{Name: "wide", Target: "default", Ports: []string{"8443/tcp"}},
		},
	}
	gw.delRes = firewallx.DelResult{PermanentOK: true, RuntimeOK: true}
	gw.v11.setDefaultRes = firewallx.DualResult{PermanentOK: true, RuntimeOK: true}
	gw.v11.bindRes = firewallx.DualResult{PermanentOK: true, RuntimeOK: true}
	return gw
}

// TestZoneListProjection 区域投影：默认区域排首、allowsPanelPort 判定
// （DROP→false；端口覆盖→true；均不含→false）、interfaces 归属映射。
func TestZoneListProjection(t *testing.T) {
	gw := zoneGW()
	s := newV11Service(gw, WithInterfaces(fakeIfaces{names: []string{"lo", "eth0", "eth1"}}))
	data, err := s.ZoneList(context.Background())
	if err != nil {
		t.Fatalf("zone list = %v", err)
	}
	if data.DefaultZone != "public" || data.Items[0].Name != "public" || !data.Items[0].IsDefault {
		t.Fatalf("default 排首失败: %+v", data.Items)
	}
	byName := map[string]ZoneItem{}
	for _, it := range data.Items {
		byName[it.Name] = it
	}
	if ap := byName["dropzone"].AllowsPanelPort; ap == nil || *ap {
		t.Fatalf("dropzone allowsPanelPort = %v, want false（%%DROP%%）", ap)
	}
	if ap := byName["wide"].AllowsPanelPort; ap == nil || !*ap {
		t.Fatalf("wide allowsPanelPort = %v, want true（端口覆盖）", ap)
	}
	if ap := byName["public"].AllowsPanelPort; ap == nil || *ap {
		t.Fatalf("public allowsPanelPort = %v, want false（仅 ssh 22）", ap)
	}
	if ap := byName["block"].AllowsPanelPort; ap == nil || *ap {
		t.Fatalf("block allowsPanelPort = %v, want false（%%REJECT%% 走端口并集且不含）", ap)
	}
	if len(data.Interfaces) != 3 {
		t.Fatalf("interfaces = %+v", data.Interfaces)
	}
	if data.Interfaces[1].Zone == nil || *data.Interfaces[1].Zone != "public" {
		t.Fatalf("eth0 归属 = %+v", data.Interfaces[1])
	}
	if data.Interfaces[2].Zone != nil {
		t.Fatalf("eth1 未绑定应为 null: %+v", data.Interfaces[2])
	}
}

// TestZoneAllowsPanelPortPure 纯函数判定表（ACCEPT / DROP / 服务端口集 / 解析
// 失败 → null）。
func TestZoneAllowsPanelPortPure(t *testing.T) {
	cache := newServicePortCache(&Service{
		gw: zonePortsGW(),
	})
	cases := []struct {
		name string
		z    firewallx.BackendZone
		want *bool
	}{
		{"accept", firewallx.BackendZone{Target: "ACCEPT"}, boolPtr(true)},
		{"drop", firewallx.BackendZone{Target: "DROP"}, boolPtr(false)},
		{"drop token", firewallx.BackendZone{Target: "%%DROP%%"}, boolPtr(false)},
		{"reject no ports", firewallx.BackendZone{Target: "%%REJECT%%", Services: []string{"ssh"}}, boolPtr(false)},
		{"service covers", firewallx.BackendZone{Target: "", Services: []string{"webpanel"}}, boolPtr(true)},
		{"service fail", firewallx.BackendZone{Target: "", Services: []string{"opaque"}}, nil},
		{"rich accept port", firewallx.BackendZone{Target: "default",
			RichRules: []string{`rule family="ipv4" port port="8443" protocol="tcp" accept`}}, boolPtr(true)},
		{"rich deny port", firewallx.BackendZone{Target: "default",
			RichRules: []string{`rule family="ipv4" port port="8443" protocol="tcp" drop`}}, boolPtr(false)},
		{"port unparseable", firewallx.BackendZone{Target: "default", Ports: []string{"bogus"}}, nil},
	}
	for _, tc := range cases {
		got := zoneAllowsPanelPort(tc.z, 8443, cache)
		if !boolEq(got, tc.want) {
			t.Fatalf("%s: allowsPanelPort = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func zonePortsGW() *fakeGateway {
	gw := &fakeGateway{detect: firewalldActive()}
	gw.v11.servicePorts = map[string][]firewallx.PortSpec{
		"webpanel": {{Port: "8443", Protocol: "tcp"}},
		"ssh":      {{Port: "22", Protocol: "tcp"}},
	}
	gw.v11.serviceFail = map[string]bool{"opaque": true}
	return gw
}

func boolPtr(b bool) *bool { return &b }

func boolEq(a, b *bool) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// TestSetDefaultZone 幂等 changed:false（不执行不审计）；涉险（任一层未放行
// → FW_005 hit=zone_switch）；确认后双写；permanent 失败如实 FW_008；未知区域
// FW_014。
func TestSetDefaultZone(t *testing.T) {
	gw := zoneGW()
	s := newV11Service(gw, WithInterfaces(fakeIfaces{names: []string{"eth0"}}))
	ctx := context.Background()
	actor := &authsvc.Identity{UserID: 1, Username: "admin"}
	// 未知区域。
	if _, err := s.SetDefaultZone(ctx, actor, SetDefaultZoneParams{Zone: "ghost"}); sym(err) != "FW_014" {
		t.Fatalf("未知区域 = %v, want FW_014", err)
	}
	// 已是默认区域 → changed:false 不执行不审计。
	rec := &fakeRecorder{}
	sRec := New(gw, &fakeListen{}, StaticPanelListen(8443), rec,
		WithInterfaces(fakeIfaces{names: []string{"eth0"}}))
	data, err := sRec.SetDefaultZone(ctx, actor, SetDefaultZoneParams{Zone: "public"})
	if err != nil || data.Changed {
		t.Fatalf("幂等 = %v (%+v)", err, data)
	}
	if len(gw.setDefaultCallsSnapshot()) != 0 || len(rec.snapshot()) != 0 {
		t.Fatalf("幂等不应执行/记审计: calls=%v audits=%d", gw.setDefaultCallsSnapshot(), len(rec.snapshot()))
	}
	// 涉险：public 运行态放行（默认区域仅 ssh 22 → false）… dropzone 双层
	// %%DROP%% → false → FW_005。
	_, err = s.SetDefaultZone(ctx, actor, SetDefaultZoneParams{Zone: "dropzone"})
	if sym(err) != "FW_005" {
		t.Fatalf("dropzone = %v, want FW_005", err)
	}
	var ec *errcode.Error
	asFwErr(err, &ec)
	if d, ok := ec.Data().(DangerData); !ok || d.Hit != HitZoneSwitch || d.Zone == nil ||
		*d.Zone != "dropzone" || d.RulePort != nil || d.Action != "set-default" {
		t.Fatalf("FW_005 data = %+v", ec.Data())
	}
	// 确认后双写执行。
	data, err = s.SetDefaultZone(ctx, actor, SetDefaultZoneParams{Zone: "dropzone", ConfirmDanger: true})
	if err != nil || !data.Changed {
		t.Fatalf("确认切换 = %v (%+v)", err, data)
	}
	if calls := gw.setDefaultCallsSnapshot(); len(calls) != 1 || calls[0] != "dropzone" {
		t.Fatalf("setDefault 调用 = %v", calls)
	}
	// 永久层放行、运行层未放行的从严涉险（public 永久层仅 ssh、运行层加端口
	// ——切到 public：运行层 false → 涉险）。
	gw.v11.zones[true] = []firewallx.BackendZone{{Name: "openperman", Target: "default", Ports: []string{"8443/tcp"}}}
	gw.v11.zones[false] = []firewallx.BackendZone{{Name: "openperman", Target: "%%DROP%%"}}
	if _, err := s.SetDefaultZone(ctx, actor, SetDefaultZoneParams{Zone: "openperman"}); sym(err) != "FW_005" {
		t.Fatalf("双层从严 = %v, want FW_005（任一层未放行即涉险）", err)
	}
}

// TestBindInterface FW_015 未知网卡；已属目标区域 changed:false；涉险 + 确认
// 双写；审计 detail 含 from。
func TestBindInterface(t *testing.T) {
	gw := zoneGW()
	gw.v11.zones[false] = append(gw.v11.zones[false],
		firewallx.BackendZone{Name: "trusted", Target: "ACCEPT", Interfaces: []string{"eth1"}})
	s := newV11Service(gw, WithInterfaces(fakeIfaces{names: []string{"eth0", "eth1"}}))
	ctx := context.Background()
	actor := &authsvc.Identity{UserID: 1, Username: "admin"}
	if _, err := s.BindInterface(ctx, actor, BindInterfaceParams{Zone: "public", Interface: "eth9"}); sym(err) != "FW_015" {
		t.Fatalf("未知网卡 = %v, want FW_015", err)
	}
	if _, err := s.BindInterface(ctx, actor, BindInterfaceParams{Zone: "public", Interface: "bad name"}); sym(err) != "FW_015" {
		t.Fatalf("形态 = %v, want FW_015", err)
	}
	// 已属目标区域 → changed:false。
	data, err := s.BindInterface(ctx, actor, BindInterfaceParams{Zone: "trusted", Interface: "eth1"})
	if err != nil || data.Changed {
		t.Fatalf("幂等 = %v (%+v)", err, data)
	}
	// eth0（现属 public）→ dropzone：涉险。
	_, err = s.BindInterface(ctx, actor, BindInterfaceParams{Zone: "dropzone", Interface: "eth0"})
	if sym(err) != "FW_005" {
		t.Fatalf("涉险 = %v, want FW_005", err)
	}
	var ec *errcode.Error
	asFwErr(err, &ec)
	if d := ec.Data().(DangerData); d.Action != "bind-interface" || d.Interface == nil || *d.Interface != "eth0" {
		t.Fatalf("FW_005 data = %+v", ec.Data())
	}
	data, err = s.BindInterface(ctx, actor, BindInterfaceParams{Zone: "dropzone", Interface: "eth0", ConfirmDanger: true})
	if err != nil || !data.Changed {
		t.Fatalf("确认绑定 = %v (%+v)", err, data)
	}
	if calls := gw.bindCallsSnapshot(); len(calls) != 1 || calls[0] != "dropzone|eth0" {
		t.Fatalf("bind 调用 = %v", calls)
	}
}

// TestPortListMergesServiceRules D-20：放行类服务规则端口并入 allow 索引
// （放行了 http 服务 → 80 端口对照 allowed_by_rule；deny 类服务不并入）。
func TestPortListMergesServiceRules(t *testing.T) {
	gw := &fakeGateway{detect: firewalldActive(), list: []firewallx.BackendRule{}}
	gw.v11.defaultZone = "public"
	gw.v11.services = []firewallx.BackendServiceRule{
		{RuleKey: "service:http", Service: "http", Action: "allow"},
		{RuleKey: "rule ... drop", Service: "blockedsvc", Action: "deny"},
	}
	gw.v11.servicePorts = map[string][]firewallx.PortSpec{
		"http":       {{Port: "80", Protocol: "tcp"}},
		"blockedsvc": {{Port: "8443", Protocol: "tcp"}},
	}
	lw := &fakeListen{ports: []netlisten.ListenPort{
		{Proto: "tcp", Addr: "0.0.0.0", Port: 80},
		{Proto: "tcp", Addr: "0.0.0.0", Port: 8443},
	}}
	s := newTestService(gw, lw, &fakeRecorder{})
	data, err := s.PortList(context.Background())
	if err != nil {
		t.Fatalf("port list = %v", err)
	}
	byPort := map[int]string{}
	for _, it := range data.Items {
		byPort[it.Port] = it.OpenState
	}
	if byPort[80] != OpenAllowedByRule {
		t.Fatalf("80 = %s, want allowed_by_rule（服务规则并入）", byPort[80])
	}
	if byPort[8443] != OpenNoAllowRule {
		t.Fatalf("8443 = %s, want no_allow_rule（deny 类服务不并入）", byPort[8443])
	}
}
