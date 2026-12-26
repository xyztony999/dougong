package firewall

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/firewallx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// v12_test.go 是防火墙 v1.2 服务层测试（D-21~D-30）：高风险确认（FW_016）与
// 面板端口保护（FW_005）顺序、幂等、能力面、校验链、地区封禁来源维度/缓存/
// 回滚与 12 个审计动作码。

type fakeGeoSource struct {
	cidrs map[string][]string
	err   map[string]error
	calls []string
}

func (f *fakeGeoSource) Fetch(_ context.Context, cc string) ([]string, error) {
	f.calls = append(f.calls, cc)
	if err := f.err[strings.ToLower(cc)]; err != nil {
		return nil, err
	}
	if v, ok := f.cidrs[strings.ToLower(cc)]; ok {
		return v, nil
	}
	return nil, errors.New("no data for " + cc)
}

func newV12Service(t *testing.T, gw *fakeGateway, opts ...Option) (*Service, *fakeRecorder) {
	t.Helper()
	rec := &fakeRecorder{}
	base := []Option{WithDataDir(t.TempDir())}
	s := New(gw, &fakeListen{}, StaticPanelListen(8443), rec, append(base, opts...)...)
	return s, rec
}

func fwAdmin() *authsvc.Identity { return &authsvc.Identity{UserID: 1, Username: "admin"} }

func auditHas(entries []audit.Entry, action, objType, objID string) bool {
	for _, e := range entries {
		if e.Action == action && e.ObjectType == objType && (objID == "" || e.ObjectID == objID) {
			return true
		}
	}
	return false
}

func TestForwardRuleGuardsAndFlow(t *testing.T) {
	ctx := context.Background()
	gw := &fakeGateway{detect: firewalldActive()}
	gw.v11.defaultZone = "public"
	s, rec := newV12Service(t, gw)
	actor := fwAdmin()

	// 非面板端口：先 FW_016（forward_add），确认后成功并写审计。
	_, err := s.CreateForwardRule(ctx, actor, ForwardCreateParams{Port: "8080", Protocol: "tcp", ToPort: "80"})
	if ec, ok := asErrCode(err); !ok || ec.Symbol() != "FW_016" {
		t.Fatalf("want FW_016 forward_add, got %v", err)
	} else if hd, ok := ec.Data().(HighRiskData); !ok || hd.Action != RiskActionForwardAdd || hd.Risk != HighRiskFlag {
		t.Fatalf("FW_016 data = %#v", ec.Data())
	}
	if len(rec.snapshot()) != 0 {
		t.Fatalf("FW_016 rejection must not audit: %+v", rec.snapshot())
	}
	created, err := s.CreateForwardRule(ctx, actor, ForwardCreateParams{Port: "8080", Protocol: "tcp", ToPort: "80", ConfirmDanger: true})
	if err != nil || created.RuleKey == "" || created.SourcePort != "8080" {
		t.Fatalf("create = %+v err=%v", created, err)
	}
	if !auditHas(rec.snapshot(), AuditActionForwardRuleCreated, ObjectTypeForwardRule, created.RuleKey) {
		t.Fatalf("missing forward created audit: %+v", rec.snapshot())
	}
	// 面板端口（8443）：先 FW_005（hit=panel_port + zone），确认后成功（同一
	// confirmDanger 同时满足两层）。
	_, err = s.CreateForwardRule(ctx, actor, ForwardCreateParams{Port: "8443", Protocol: "tcp", ToPort: "8080"})
	ec, ok := asErrCode(err)
	if !ok || ec.Symbol() != "FW_005" {
		t.Fatalf("want FW_005 panel_port, got %v", err)
	} else if dd, ok := ec.Data().(DangerData); !ok || dd.Hit != HitPanelPort || dd.Action != "create" || dd.Zone == nil || *dd.Zone != "public" {
		t.Fatalf("FW_005 data = %#v", ec.Data())
	}
	if _, err := s.CreateForwardRule(ctx, actor, ForwardCreateParams{Port: "8443", Protocol: "tcp", ToPort: "8080", ConfirmDanger: true}); err != nil {
		t.Fatalf("confirmed panel-port forward: %v", err)
	}
	// 等价规则 → FW_006（先于 FW_005/FW_016）。
	gw.v12.forward = []firewallx.BackendForwardRule{{RuleKey: "port=9090:proto=tcp:toport=90", SourcePort: "9090", Protocol: "tcp", ToPort: "90"}}
	if _, err := s.CreateForwardRule(ctx, actor, ForwardCreateParams{Port: "9090", Protocol: "tcp", ToPort: "90"}); sym(err) != "FW_006" {
		t.Fatalf("duplicate forward = %v, want FW_006", err)
	}
	// 校验：非法端口 / 协议 / toAddr CIDR。
	if _, err := s.CreateForwardRule(ctx, actor, ForwardCreateParams{Port: "0", Protocol: "tcp", ToPort: "80"}); sym(err) != "FW_001" {
		t.Fatalf("bad port = %v", err)
	}
	if _, err := s.CreateForwardRule(ctx, actor, ForwardCreateParams{Port: "8080", Protocol: "tcp", ToPort: "80", ToAddr: "203.0.113.0/24"}); sym(err) != "FW_011" {
		t.Fatalf("bad toAddr = %v", err)
	}
	// 删除：面板端口来源 → FW_005 action=delete；非面板无 confirm → FW_016；
	// 确认后成功；不存在 → FW_003。
	gw.v12.forward = []firewallx.BackendForwardRule{
		{RuleKey: "port=8443:proto=tcp:toport=80", SourcePort: "8443", Protocol: "tcp", ToPort: "80"},
		{RuleKey: "port=8080:proto=tcp:toport=80", SourcePort: "8080", Protocol: "tcp", ToPort: "80"},
	}
	_, err = s.DeleteForwardRule(ctx, actor, "port=8443:proto=tcp:toport=80", false)
	if ec, ok := asErrCode(err); !ok || ec.Symbol() != "FW_005" {
		t.Fatalf("delete panel port = %v", err)
	} else if dd, ok := ec.Data().(DangerData); !ok || dd.Action != "delete" || dd.Hit != HitPanelPort {
		t.Fatalf("delete FW_005 data = %#v", ec.Data())
	}
	if _, err := s.DeleteForwardRule(ctx, actor, "port=8080:proto=tcp:toport=80", false); sym(err) != "FW_016" {
		t.Fatalf("delete no confirm = %v", err)
	}
	if _, err := s.DeleteForwardRule(ctx, actor, "port=8080:proto=tcp:toport=80", true); err != nil {
		t.Fatalf("delete confirmed: %v", err)
	}
	if !auditHas(rec.snapshot(), AuditActionForwardRuleDeleted, ObjectTypeForwardRule, "port=8080:proto=tcp:toport=80") {
		t.Fatal("missing forward deleted audit")
	}
	if _, err := s.DeleteForwardRule(ctx, actor, "nope", true); sym(err) != "FW_003" {
		t.Fatalf("delete missing = %v", err)
	}
}

func TestMasqueradeIcmpAndOutboundFlow(t *testing.T) {
	ctx := context.Background()
	gw := &fakeGateway{detect: firewalldActive()}
	gw.v11.defaultZone = "public"
	gw.v12.masq = true
	gw.v12.icmpTypes = []string{"echo-request", "timestamp-request"}
	gw.v12.icmpBlocks = []string{"echo-request"}
	s, rec := newV12Service(t, gw)
	actor := fwAdmin()

	st, err := s.MasqueradeStatus(ctx)
	if err != nil || !st.Enabled || st.Backend.Backend != "firewalld" {
		t.Fatalf("masq status = %+v err=%v", st, err)
	}
	// 已为目标态 → changed:false 不执行不记审计不要求确认。
	res, err := s.SetMasquerade(ctx, actor, true, false)
	if err != nil || res.Changed || len(rec.snapshot()) != 0 || len(gw.v12.masqSet) != 0 {
		t.Fatalf("idempotent masq = %+v err=%v audits=%v calls=%v", res, err, rec.snapshot(), gw.v12.masqSet)
	}
	// 关闭未确认 → FW_016 masquerade_disable；确认后审计 firewall_masquerade_disabled。
	if _, err := s.SetMasquerade(ctx, actor, false, false); sym(err) != "FW_016" {
		t.Fatalf("masq off no confirm = %v", err)
	}
	res, err = s.SetMasquerade(ctx, actor, false, true)
	if err != nil || !res.Changed || res.Enabled {
		t.Fatalf("masq off = %+v err=%v", res, err)
	}
	if !auditHas(rec.snapshot(), AuditActionMasqueradeDisabled, ObjectTypeMasqueradeState, "public") {
		t.Fatal("missing masquerade disabled audit")
	}
	// ICMP：清单；未知类型 FW_019；已存在 FW_006；新增/删除审计。
	list, err := s.IcmpRuleList(ctx)
	if err != nil || len(list.Items) != 1 || len(list.AvailableTypes) != 2 || list.Backend.Backend != "firewalld" {
		t.Fatalf("icmp list = %+v err=%v", list, err)
	}
	if _, err := s.CreateIcmpRule(ctx, actor, "bogus", false); sym(err) != "FW_019" {
		t.Fatalf("bad icmp = %v", err)
	}
	if _, err := s.CreateIcmpRule(ctx, actor, "echo-request", false); sym(err) != "FW_006" {
		t.Fatalf("dup icmp = %v", err)
	}
	if _, err := s.CreateIcmpRule(ctx, actor, "timestamp-request", false); err != nil {
		t.Fatalf("create icmp: %v", err)
	}
	if !auditHas(rec.snapshot(), AuditActionIcmpRuleCreated, ObjectTypeIcmpRule, "icmp:timestamp-request") {
		t.Fatal("missing icmp created audit")
	}
	if _, err := s.DeleteIcmpRule(ctx, actor, "icmp:bogus", false); sym(err) != "FW_003" {
		t.Fatalf("delete missing icmp = %v", err)
	}
	if _, err := s.DeleteIcmpRule(ctx, actor, "icmp:echo-request", false); err != nil {
		t.Fatalf("delete icmp: %v", err)
	}
	if !auditHas(rec.snapshot(), AuditActionIcmpRuleDeleted, ObjectTypeIcmpRule, "icmp:echo-request") {
		t.Fatal("missing icmp deleted audit")
	}

	// 出站规则（firewalld）：校验 + 新增 + 重复 + 删除。
	if _, err := s.CreateOutboundRule(ctx, actor, OutboundCreateParams{Port: "443", Protocol: "tcp", Destination: "not-cidr", Action: "allow"}); sym(err) != "FW_002" {
		t.Fatalf("bad destination = %v", err)
	}
	if _, err := s.CreateOutboundRule(ctx, actor, OutboundCreateParams{Port: "443", Protocol: "tcp", Action: "limit"}); sym(err) != "FW_001" {
		t.Fatalf("bad action = %v", err)
	}
	out, err := s.CreateOutboundRule(ctx, actor, OutboundCreateParams{Port: "443", Protocol: "tcp", Destination: "203.0.113.0/24", Action: "allow"})
	if err != nil || out.RuleKey == "" {
		t.Fatalf("create outbound = %+v err=%v", out, err)
	}
	if !auditHas(rec.snapshot(), AuditActionOutboundRuleCreated, ObjectTypeOutboundRule, out.RuleKey) {
		t.Fatal("missing outbound created audit")
	}
	// 重复检测（列表含同形规则）。
	gw.v12.outbound = []firewallx.BackendOutboundRule{{
		RuleKey: "ipv4 filter OUTPUT 0 -d 203.0.113.0/24 -p tcp --dport 443 -j ACCEPT",
		Port:    "443", Protocol: "tcp", Destination: strPtrT("203.0.113.0/24"), Action: "allow",
	}}
	if _, err := s.CreateOutboundRule(ctx, actor, OutboundCreateParams{Port: "443", Protocol: "tcp", Destination: "203.0.113.0/24", Action: "allow"}); sym(err) != "FW_006" {
		t.Fatalf("dup outbound = %v", err)
	}
	if _, err := s.DeleteOutboundRule(ctx, actor, "missing", false); sym(err) != "FW_003" {
		t.Fatalf("delete missing outbound = %v", err)
	}
	if _, err := s.DeleteOutboundRule(ctx, actor, "ipv4 filter OUTPUT 0 -d 203.0.113.0/24 -p tcp --dport 443 -j ACCEPT", false); err != nil {
		t.Fatalf("delete outbound: %v", err)
	}
}

func strPtrT(s string) *string { return &s }

func TestAppRuleUfwAndCapability(t *testing.T) {
	ctx := context.Background()
	// ufw 后端：应用配置规则；firewalld 访问 → FW_013。
	ufw := &fakeGateway{detect: activeUFW()}
	ufw.v12.appAvail = []string{"OpenSSH", "WebPanel"}
	ufw.v12.appPorts = map[string][]firewallx.PortSpec{
		"OpenSSH":  {{Port: "22", Protocol: "tcp"}},
		"WebPanel": {{Port: "8443", Protocol: "tcp"}},
	}
	s, rec := newV12Service(t, ufw)
	actor := fwAdmin()
	list, err := s.AppRuleList(ctx)
	if err != nil || len(list.AvailableApps) != 2 || list.Backend.Backend != "ufw" {
		t.Fatalf("app list = %+v err=%v", list, err)
	}
	// firewalld 访问 app-rule → FW_013（不返回空清单）。
	fw := &fakeGateway{detect: firewalldActive()}
	fs, _ := newV12Service(t, fw)
	if _, err := fs.AppRuleList(ctx); sym(err) != "FW_013" {
		t.Fatalf("firewalld app list = %v", err)
	}
	// ufw 访问 forward-rule → FW_013。
	if _, err := s.ForwardRuleList(ctx); sym(err) != "FW_013" {
		t.Fatalf("ufw forward list = %v", err)
	}
	// 应用名不在候选 → FW_020。
	if _, err := s.CreateAppRule(ctx, actor, AppCreateParams{App: "Nope", Action: "allow"}); sym(err) != "FW_020" {
		t.Fatalf("bad app = %v", err)
	}
	// deny 命中面板端口（WebPanel 8443）→ FW_005；确认后成功 + 审计。
	_, err = s.CreateAppRule(ctx, actor, AppCreateParams{App: "WebPanel", Action: "deny"})
	ec, ok := asErrCode(err)
	if !ok || ec.Symbol() != "FW_005" {
		t.Fatalf("app FW_005 = %v", err)
	} else if dd, ok := ec.Data().(DangerData); !ok || dd.Hit != HitPanelPort || dd.Action != "create" || dd.Service == nil || *dd.Service != "WebPanel" {
		t.Fatalf("app FW_005 data = %#v", ec.Data())
	}
	if _, err := s.CreateAppRule(ctx, actor, AppCreateParams{App: "WebPanel", Action: "deny", ConfirmDanger: true}); err != nil {
		t.Fatalf("confirmed app rule: %v", err)
	}
	if !auditHas(rec.snapshot(), AuditActionAppRuleCreated, ObjectTypeAppRule, "deny app WebPanel") {
		t.Fatalf("missing app created audit: %+v", rec.snapshot())
	}
	// 删除放行类命中面板端口的规则 → FW_005 action=delete；确认成功。
	ufw.v12.appRules = []firewallx.BackendAppRule{{
		RuleKey: "allow app WebPanel", App: "WebPanel", Action: "allow", RawSpec: "WebPanel ALLOW IN Anywhere",
	}}
	_, err = s.DeleteAppRule(ctx, actor, "allow app WebPanel", false)
	if ec, ok := asErrCode(err); !ok || ec.Symbol() != "FW_005" {
		t.Fatalf("app delete FW_005 = %v", err)
	} else if dd, ok := ec.Data().(DangerData); !ok || dd.Action != "delete" {
		t.Fatalf("app delete FW_005 data = %#v", ec.Data())
	}
	if _, err := s.DeleteAppRule(ctx, actor, "allow app WebPanel", true); err != nil {
		t.Fatalf("confirmed delete app: %v", err)
	}
	if !auditHas(rec.snapshot(), AuditActionAppRuleDeleted, ObjectTypeAppRule, "allow app WebPanel") {
		t.Fatal("missing app deleted audit")
	}
	// 列表 isPanelPort 标注（WebPanel 覆盖 8443 → true；OpenSSH false）。
	ufw.v12.appRules = []firewallx.BackendAppRule{
		{RuleKey: "allow app WebPanel", App: "WebPanel", Action: "allow"},
		{RuleKey: "allow app OpenSSH", App: "OpenSSH", Action: "allow"},
	}
	list, err = s.AppRuleList(ctx)
	if err != nil || len(list.Items) != 2 || list.Items[0].IsPanelPort == nil || !*list.Items[0].IsPanelPort ||
		list.Items[1].IsPanelPort == nil || *list.Items[1].IsPanelPort {
		t.Fatalf("app list marks = %+v err=%v", list, err)
	}
}

func TestGeoRuleCreateDeleteAndGuards(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	gw := &fakeGateway{detect: firewalldActive()}
	gw.v11.defaultZone = "public"
	src := &fakeGeoSource{
		cidrs: map[string][]string{
			"us": {"203.0.113.0/24", "2001:db8::/32"},
			"de": {"198.51.100.0/24"},
		},
		err: map[string]error{"fr": errors.New("timeout")},
	}
	rec := &fakeRecorder{}
	s := New(gw, &fakeListen{}, StaticPanelListen(8443), rec,
		WithDataDir(dir), WithGeoCidrSource(src))
	actor := fwAdmin()
	safeClient := ClientSource{ClientIP: "198.51.100.5", PeerIP: "198.51.100.5"}

	// 非法国家代码 → FW_017。
	if _, err := s.GeoRuleCreate(ctx, actor, safeClient, "zz", true); sym(err) != "FW_017" {
		t.Fatalf("bad country = %v", err)
	}
	// 拉取失败 → FW_018 data.countryCode。
	_, ferr := s.GeoRuleCreate(ctx, actor, safeClient, "fr", true)
	if ec, ok := asErrCode(ferr); !ok || ec.Symbol() != "FW_018" {
		t.Fatalf("fetch failure = %v", ferr)
	} else if m, ok := ec.Data().(map[string]any); !ok || m["countryCode"] != "FR" {
		t.Fatalf("FW_018 data = %#v", ec.Data())
	}
	// 非高风险未确认 → FW_016 geo_add（safeClient 不在 US 段）。
	if _, err := s.GeoRuleCreate(ctx, actor, safeClient, "us", false); sym(err) != "FW_016" {
		t.Fatalf("geo no confirm = %v", err)
	}
	// 确认后创建：缓存文件 + v4/v6 ipset 与富规则 + 响应计数 + 审计。
	created, err := s.GeoRuleCreate(ctx, actor, safeClient, "us", true)
	if err != nil || created.CountryCode != "US" || created.V4EntryCount != 1 || created.V6EntryCount != 1 ||
		created.RuleKey != "geo:US" {
		t.Fatalf("geo create = %+v err=%v", created, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "firewall-geo", "us.zone")); err != nil {
		t.Fatalf("geo cache file missing: %v", err)
	}
	if len(gw.v12.ipsetCreate) != 2 || gw.v12.ipsetCreate[0] != "dougong-geo-us|ipv4" ||
		gw.v12.ipsetCreate[1] != "dougong-geo-us-v6|ipv6" {
		t.Fatalf("ipset creates = %v", gw.v12.ipsetCreate)
	}
	if len(gw.v12.geoAdd) != 2 || gw.v12.geoAdd[0] != "dougong-geo-us" || gw.v12.geoAdd[1] != "dougong-geo-us-v6|v6" {
		t.Fatalf("geo adds = %v", gw.v12.geoAdd)
	}
	if !auditHas(rec.snapshot(), AuditActionGeoRuleCreated, ObjectTypeGeoRule, "geo:US") {
		t.Fatalf("missing geo created audit: %+v", rec.snapshot())
	}
	// 已存在 → FW_006。
	gw.v12.geoRules = []string{`rule source ipset="dougong-geo-us" drop`}
	if _, err := s.GeoRuleCreate(ctx, actor, safeClient, "us", true); sym(err) != "FW_006" {
		t.Fatalf("dup geo = %v", err)
	}
	// FW_005 来源维度：来源地址命中封禁段 → hit=client_source + countryCode；确认放行。
	covered := ClientSource{ClientIP: "203.0.113.7", PeerIP: "203.0.113.7"}
	gw.v12.geoRules = nil
	gw.v12.ipsetCreate = nil
	gw.v12.geoAdd = nil
	_, err = s.GeoRuleCreate(ctx, actor, covered, "us", false)
	ec, ok := asErrCode(err)
	if !ok || ec.Symbol() != "FW_005" {
		t.Fatalf("geo client source FW_005 = %v", err)
	} else if dd, ok := ec.Data().(DangerData); !ok || dd.Hit != HitClientSource ||
		dd.CountryCode == nil || *dd.CountryCode != "US" || dd.Action != "create" {
		t.Fatalf("geo FW_005 data = %#v", ec.Data())
	}
	// 无法归因（回环对端）→ 从严 FW_005。
	loop := ClientSource{ClientIP: "127.0.0.1", PeerIP: "127.0.0.1"}
	if _, err := s.GeoRuleCreate(ctx, actor, loop, "us", false); sym(err) != "FW_005" {
		t.Fatalf("geo unattributable = %v", err)
	}
	// 确认后成功。
	if _, err := s.GeoRuleCreate(ctx, actor, covered, "us", true); err != nil {
		t.Fatalf("geo confirmed covered: %v", err)
	}
	// 永久失败回滚：CreateIpSet 失败 → FW_008 且调用 DeleteIpSet 清理尝试项。
	gw.v12.geoRules = nil
	gw.v12.ipsetDelete = nil
	gw.v12.ipsetCreateErr = errors.New("permanent failed")
	if _, err := s.GeoRuleCreate(ctx, actor, safeClient, "de", true); sym(err) != "FW_008" {
		t.Fatalf("geo ipset fail = %v", err)
	}
	if len(gw.v12.ipsetDelete) == 0 {
		t.Fatal("permanent failure must attempt rollback DeleteIpSet")
	}
	gw.v12.ipsetCreateErr = nil

	// 删除：存在性 FW_003 → FW_016 geo_delete → 确认后移除规则与 ipset + 审计。
	gw.v12.geoRules = []string{
		`rule source ipset="dougong-geo-us" drop`,
		`rule family="ipv6" source ipset="dougong-geo-us-v6" drop`,
	}
	gw.v12.geoDel = nil
	gw.v12.ipsetDelete = nil
	if _, err := s.GeoRuleDelete(ctx, actor, safeClient, "geo:fr", true); sym(err) != "FW_003" {
		t.Fatalf("delete missing geo = %v", err)
	}
	if _, err := s.GeoRuleDelete(ctx, actor, safeClient, "geo:us", false); sym(err) != "FW_016" {
		t.Fatalf("delete geo no confirm = %v", err)
	}
	if _, err := s.GeoRuleDelete(ctx, actor, safeClient, "geo:us", true); err != nil {
		t.Fatalf("delete geo: %v", err)
	}
	if len(gw.v12.geoDel) != 2 || len(gw.v12.ipsetDelete) != 2 {
		t.Fatalf("geo delete calls = %v / %v", gw.v12.geoDel, gw.v12.ipsetDelete)
	}
	if !auditHas(rec.snapshot(), AuditActionGeoRuleDeleted, ObjectTypeGeoRule, "geo:US") {
		t.Fatal("missing geo deleted audit")
	}
	// 清单：已封禁国家 + 计数。
	gw.v12.geoRules = []string{`rule source ipset="dougong-geo-us" drop`}
	gw.v12.ipsetCounts = map[string]int{"dougong-geo-us": 1234}
	list, err := s.GeoRuleList(ctx)
	if err != nil || len(list.Items) != 1 || list.Items[0].CountryCode != "US" ||
		list.Items[0].V4EntryCount == nil || *list.Items[0].V4EntryCount != 1234 ||
		len(list.AvailableCountries) != 249 {
		t.Fatalf("geo list = %+v err=%v", list, err)
	}
}

func asErrCode(err error) (*errcode.Error, bool) {
	var ec *errcode.Error
	if asFwErr(err, &ec) {
		return ec, true
	}
	return nil, false
}

func dataMap(ec *errcode.Error) map[string]any {
	if ec == nil {
		return nil
	}
	switch d := ec.Data().(type) {
	case map[string]any:
		return d
	default:
		return nil
	}
}
