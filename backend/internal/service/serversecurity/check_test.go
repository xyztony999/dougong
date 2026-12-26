package serversecurity

import (
	"context"
	"strings"
	"testing"
)

func TestCheckScanTwelveItems(t *testing.T) {
	e := newTestEnv(t, withSeedFS(func(m *memFS) {
		// 空口令账号 eva + 多余 UID 0 账号 toor。
		pw, _ := m.content(passwdFile)
		m.putFile(passwdFile, []byte(pw+"eva:x:1005:1005::/home/eva:/bin/bash\ntoor:x:0:0::/root:/bin/bash\n"), 0o644, 0, 0)
		sh, _ := m.content(shadowFile)
		m.putFile(shadowFile, []byte(sh+"eva::19000:0:99999:7:::\ntoor:$6$h:19000:0:99999:7:::\n"), 0o640, 0, 0)
		// AppArmor 启用。
		m.putFile("/sys/module/apparmor/parameters/enabled", []byte("Y\n"), 0o644, 0, 0)
		// alice 公钥权限不合规。
		m.putDir("/home/alice/.ssh", 0o755, 0, 0)
		m.putFile("/home/alice/.ssh/authorized_keys", []byte("x\n"), 0o644, 0, 0)
	}))
	e.runner.set("sshd -V", "OpenSSH_9.6p1", nil)
	e.runner.set("sshd -T", sshTOutput(map[string]string{
		"permitrootlogin": "yes", "passwordauthentication": "yes",
		"permitemptypasswords": "yes", "maxauthtries": "8", "port": "22",
	}), nil)
	e.runner.set("who", "", nil)
	e.runner.setMissing(Fail2banClientBin)
	e.pkg.upgradable = []UpgradablePackage{{Name: "openssl", Source: "noble-security"}}
	e.fw.comparison = FirewallPortComparison{
		BackendType: "ufw", FirewallActive: true,
		Items: []PortComparisonItem{
			{Port: 22, Protocol: "tcp", Address: "0.0.0.0", Allowed: true},
			{Port: 8888, Protocol: "tcp", Address: "0.0.0.0", Allowed: false},
			{Port: 9090, Protocol: "tcp", Address: "127.0.0.1", Allowed: false},
		},
	}

	scan, err := e.svc.CheckScan(context.Background())
	if err != nil {
		t.Fatalf("CheckScan: %v", err)
	}
	if len(scan.Items) != 12 {
		t.Fatalf("items = %d, want 12", len(scan.Items))
	}
	byID := map[string]SecurityCheckItem{}
	for _, it := range scan.Items {
		byID[it.ID] = it
		if it.Name == "" || it.Evidence == "" || it.Suggestion == "" {
			t.Fatalf("incomplete item %+v", it)
		}
	}
	wants := map[string]string{
		"empty_password":             CheckStatusRisk,
		"uid_zero_extra":             CheckStatusRisk,
		"root_ssh_login":             CheckStatusRisk,
		"password_auth_enabled":      CheckStatusRisk,
		"permit_empty_passwords":     CheckStatusRisk,
		"max_auth_tries":             CheckStatusInfo,
		"ssh_port":                   CheckStatusInfo,
		"open_ports_firewall":        CheckStatusRisk,
		"security_updates":           CheckStatusRisk,
		"selinux_apparmor":           CheckStatusPass,
		"fail2ban_status":            CheckStatusRisk,
		"authorized_keys_permission": CheckStatusRisk,
	}
	for id, want := range wants {
		if byID[id].Status != want {
			t.Fatalf("%s status = %s, want %s (evidence=%s reason=%v)", id, byID[id].Status, want, byID[id].Evidence, byID[id].Reason)
		}
	}
	sum := scan.Summary.Risk + scan.Summary.Info + scan.Summary.Pass + scan.Summary.Unknown
	if sum != 12 {
		t.Fatalf("summary = %+v, sum=%d", scan.Summary, sum)
	}
	if scan.Summary.Risk != 9 || scan.Summary.Info != 2 || scan.Summary.Pass != 1 || scan.Summary.Unknown != 0 {
		t.Fatalf("summary = %+v, want 9/2/1/0", scan.Summary)
	}
	if !byID["root_ssh_login"].Fixable || byID["root_ssh_login"].FixAction == nil || *byID["root_ssh_login"].FixAction != "set_permit_root_login" {
		t.Fatalf("root_ssh_login fixable flags = %+v", byID["root_ssh_login"])
	}
	if byID["fail2ban_status"].Fixable || byID["fail2ban_status"].FixAction != nil {
		t.Fatalf("fail2ban not installed must be non-fixable: %+v", byID["fail2ban_status"])
	}
	if byID["empty_password"].Fixable {
		t.Fatalf("empty_password must not be fixable: %+v", byID["empty_password"])
	}
	if !strings.Contains(byID["open_ports_firewall"].Evidence, "8888/tcp") || strings.Contains(byID["open_ports_firewall"].Evidence, "9090") {
		t.Fatalf("open_ports_firewall evidence = %s", byID["open_ports_firewall"].Evidence)
	}
	if !strings.Contains(byID["authorized_keys_permission"].Evidence, "alice") {
		t.Fatalf("authorized_keys evidence = %s", byID["authorized_keys_permission"].Evidence)
	}
}

func TestCheckScanDegradesToUnknown(t *testing.T) {
	e := newTestEnv(t)
	e.runner.setMissing("sshd")
	e.runner.setMissing(Fail2banClientBin)
	e.fw.compareErr = errTest("firewall down")
	e.pkg.listErr = errTest("pkg query failed")
	// 无 shadow、无 AppArmor 参数文件 → 相关项 unknown；巡检整体不报错。
	e.fs.Remove(shadowFile)
	scan, err := e.svc.CheckScan(context.Background())
	if err != nil {
		t.Fatalf("CheckScan: %v", err)
	}
	byID := map[string]SecurityCheckItem{}
	for _, it := range scan.Items {
		byID[it.ID] = it
	}
	unknowns := []string{"empty_password", "root_ssh_login", "open_ports_firewall", "security_updates", "selinux_apparmor"}
	for _, id := range unknowns {
		if byID[id].Status != CheckStatusUnknown {
			t.Fatalf("%s status = %s, want unknown (evidence=%s)", id, byID[id].Status, byID[id].Evidence)
		}
		if byID[id].Reason == nil {
			t.Fatalf("%s reason must be set", id)
		}
	}
	if scan.Summary.Unknown < len(unknowns) {
		t.Fatalf("summary = %+v", scan.Summary)
	}
}

type errTest string

func (e errTest) Error() string { return string(e) }

func TestCheckFixConfirmAndRun(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	e.sysd.setUnit("ssh.service", "active", "running", "enabled")
	e.runner.set("sshd -V", "OpenSSH_9.6p1", nil)
	e.runner.set("who", "", nil)
	e.runner.set("getenforce", "Disabled", nil)
	// 生效值由 drop-in 内容驱动（sshd -t 校验成功后切换）。
	eff := map[string]string{
		"permitrootlogin": "yes", "passwordauthentication": "yes", "permitemptypasswords": "yes",
	}
	e.runner.runFn = func(name string, args []string) (string, error) {
		if name != "sshd" || len(args) != 1 {
			return "", errTest("unexpected " + cmdKey(name, args))
		}
		switch args[0] {
		case "-t":
			content, _ := e.fs.content("/etc/ssh/sshd_config.d/00-dougong.conf")
			if strings.Contains(content, "PermitRootLogin prohibit-password") {
				eff["permitrootlogin"] = "prohibit-password"
			}
			if strings.Contains(content, "PasswordAuthentication no") {
				eff["passwordauthentication"] = "no"
			}
			if strings.Contains(content, "PermitEmptyPasswords no") {
				eff["permitemptypasswords"] = "no"
			}
			return "", nil
		case "-T":
			return sshTOutput(eff), nil
		}
		return "", errTest("unexpected sshd " + args[0])
	}

	// 字段校验。
	if _, err := e.svc.CheckFix(ctx, testActor(), CheckFixRequest{Items: []string{}, ConfirmDanger: true}); asErrCode(err) != "SEC_001" {
		t.Fatalf("empty items err = %v, want SEC_001", err)
	}
	if _, err := e.svc.CheckFix(ctx, testActor(), CheckFixRequest{Items: []string{"bogus"}, ConfirmDanger: true}); asErrCode(err) != "SEC_001" {
		t.Fatalf("bogus item err = %v, want SEC_001", err)
	}
	// 不可修复项 → SEC_035 data.items。
	_, err := e.svc.CheckFix(ctx, testActor(), CheckFixRequest{Items: []string{"empty_password"}, ConfirmDanger: true})
	if asErrCode(err) != "SEC_035" {
		t.Fatalf("err = %v, want SEC_035", err)
	}
	itemsData, _ := asErrData(err)["items"].([]map[string]any)
	if len(itemsData) != 1 || itemsData[0]["reason"] != "not_fixable" {
		t.Fatalf("items data = %#v", asErrData(err)["items"])
	}
	// fail2ban 未安装 → fixable=false → SEC_035。
	e.runner.setMissing(Fail2banClientBin)
	if _, err := e.svc.CheckFix(ctx, testActor(), CheckFixRequest{Items: []string{"fail2ban_status"}, ConfirmDanger: true}); asErrCode(err) != "SEC_035" {
		t.Fatalf("err = %v, want SEC_035", err)
	}

	// 未确认 → SEC_004（含 needNoKeysAck，因无可用公钥）。
	var noKeys *bool
	_ = noKeys
	_, err = e.svc.CheckFix(ctx, testActor(), CheckFixRequest{
		Items: []string{"root_ssh_login", "permit_empty_passwords", "password_auth_enabled"},
	})
	if asErrCode(err) != "SEC_004" {
		t.Fatalf("err = %v, want SEC_004", err)
	}
	if asErrData(err)["needNoKeysAck"] != true {
		t.Fatalf("data = %#v, want needNoKeysAck", asErrData(err))
	}
	// 有 confirmDanger 但无 acknowledgeNoKeys → 仍 SEC_004。
	if _, err := e.svc.CheckFix(ctx, testActor(), CheckFixRequest{
		Items: []string{"password_auth_enabled"}, ConfirmDanger: true,
	}); asErrCode(err) != "SEC_004" {
		t.Fatalf("err = %v, want SEC_004", err)
	}

	// 确认后执行：3 项成功 + 复扫更新。
	res, err := e.svc.CheckFix(ctx, testActor(), CheckFixRequest{
		Items:         []string{"root_ssh_login", "permit_empty_passwords", "password_auth_enabled"},
		ConfirmDanger: true, AcknowledgeNoKeys: true,
	})
	if err != nil {
		t.Fatalf("CheckFix: %v", err)
	}
	if len(res.Results) != 3 {
		t.Fatalf("results = %+v", res.Results)
	}
	for _, r := range res.Results {
		if r.Result != FixResultSucceeded || r.RolledBack || r.Message == "" {
			t.Fatalf("result item = %+v", r)
		}
	}
	post := map[string]SecurityCheckItem{}
	for _, it := range res.Scan.Items {
		post[it.ID] = it
	}
	for _, id := range []string{"root_ssh_login", "permit_empty_passwords", "password_auth_enabled"} {
		if post[id].Status != CheckStatusPass {
			t.Fatalf("post scan %s = %s, want pass", id, post[id].Status)
		}
	}
	auditEntry, ok := e.audit.find(AuditActionSecurityCheckFixed)
	if !ok || auditEntry.ObjectType != ObjectTypeSecurityCheck || auditEntry.ObjectID != "batch" {
		t.Fatalf("audit = %+v", auditEntry)
	}
	if detail, _ := auditEntry.Detail.(map[string]any); detail["succeededCount"] != 3 {
		t.Fatalf("audit detail = %#v", auditEntry.Detail)
	}
	// 再次执行同样项 → 全部 skipped（仍写一次审计）。
	before := e.audit.count()
	res2, err := e.svc.CheckFix(ctx, testActor(), CheckFixRequest{
		Items:         []string{"root_ssh_login", "permit_empty_passwords", "password_auth_enabled"},
		ConfirmDanger: true, AcknowledgeNoKeys: true,
	})
	if err != nil {
		t.Fatalf("second CheckFix: %v", err)
	}
	for _, r := range res2.Results {
		if r.Result != FixResultSkipped {
			t.Fatalf("second result = %+v", r)
		}
	}
	if e.audit.count() != before+1 {
		t.Fatal("check/fix must write exactly one audit even when all skipped")
	}
}

func TestCheckFail2banStatusFix(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	// fail2ban 已安装但未运行、sshd jail 未启用。
	e.sysd.setUnit(Fail2banUnit, "inactive", "dead", "enabled")
	e.runner.set("fail2ban-client -t", "OK\n", nil)
	e.runner.set("fail2ban-client status", "Status\n`- Jail list:\tsshd\n", nil)
	e.runner.set("fail2ban-client status sshd", "Currently banned:\t0\nBanned IP list:\t\n", nil)
	e.runner.set("getenforce", "Disabled", nil)
	e.fs.putFile("/sys/module/apparmor/parameters/enabled", []byte("Y\n"), 0o644, 0, 0)
	e.runner.setMissing("sshd")

	res, err := e.svc.CheckFix(ctx, testActor(), CheckFixRequest{Items: []string{"fail2ban_status"}, ConfirmDanger: true})
	if err != nil {
		t.Fatalf("CheckFix: %v", err)
	}
	if len(res.Results) != 1 || res.Results[0].Result != FixResultSucceeded {
		t.Fatalf("results = %+v", res.Results)
	}
	content, ok := e.fs.content(Fail2banJailFile)
	if !ok || !strings.Contains(content, "enabled = true") {
		t.Fatalf("jail file = %q", content)
	}
	for _, it := range res.Scan.Items {
		if it.ID == "fail2ban_status" && it.Status != CheckStatusPass {
			t.Fatalf("post scan fail2ban_status = %+v", it)
		}
	}
}
