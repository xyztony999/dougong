package serversecurity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/netlisten"
	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

func testActor() *authsvc.Identity {
	return &authsvc.Identity{UserID: 1, Username: "admin", Role: "admin"}
}

// sshdRunner 构造 sshd 相关伪命令：-V 版本、-t 校验、-T 返回按调用次序的生效值。
func sshdRunner(e *testEnv, tOuts []string, tErr error) {
	e.runner.set("sshd -V", "OpenSSH_9.6p1 Ubuntu-3ubuntu13.5", nil)
	e.runner.set("sshd -t", "", tErr)
	e.runner.set("who", "", nil)
	e.runner.set("getenforce", "Disabled", nil)
	if len(tOuts) == 0 {
		tOuts = []string{sshTOutput(nil)}
	}
	idx := 0
	prev := e.runner.runFn
	e.runner.runFn = func(name string, args []string) (string, error) {
		if name == "sshd" && len(args) == 1 && args[0] == "-T" {
			if tErr != nil {
				return "", tErr
			}
			i := idx
			if i >= len(tOuts) {
				i = len(tOuts) - 1
			}
			idx++
			return tOuts[i], nil
		}
		if prev != nil {
			return prev(name, args)
		}
		return "", fmt.Errorf("unexpected command %s %v", name, args)
	}
}

func TestParseSshChangesValidation(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		code string
	}{
		{"empty object", `{}`, "SEC_001"},
		{"unknown key", `{"bogus":1}`, "SEC_001"},
		{"port out of range", `{"port":70000}`, "SEC_001"},
		{"port string", `{"port":"22"}`, "SEC_001"},
		{"permitRootLogin invalid", `{"permitRootLogin":"maybe"}`, "SEC_001"},
		{"bool wrong type", `{"passwordAuthentication":"no"}`, "SEC_001"},
		{"maxAuthTries float", `{"maxAuthTries":6.5}`, "SEC_001"},
		{"allowUsers invalid entry", `{"allowUsers":["bad user"]}`, "SEC_001"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseSshChanges(json.RawMessage(tc.raw))
			if err == nil || err.Symbol() != tc.code {
				t.Fatalf("err = %v, want %s", err, tc.code)
			}
			vd, ok := err.Data().(secValidationData)
			if !ok || len(vd.Fields) == 0 {
				t.Fatalf("data = %#v, want fields", err.Data())
			}
		})
	}
	// 合法：空白分隔 allowUsers 规范化为数组。
	ch, err := parseSshChanges(json.RawMessage(`{"port":2222,"permitRootLogin":"prohibit-password","passwordAuthentication":false,"allowUsers":"alice bob"}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ch.present["port"] || *ch.port != 2222 || len(ch.allowUsers) != 2 || ch.allowUsers[1] != "bob" {
		t.Fatalf("parsed changes = %+v", ch)
	}
}

func TestSshStatusAndConfig(t *testing.T) {
	e := newTestEnv(t)
	e.sysd.setUnit("ssh.service", "active", "running", "enabled")
	e.fs.putFile("/etc/ssh/sshd_config.d/50-cloud-init.conf", []byte("PasswordAuthentication no\n"), 0o644, 0, 0)
	sshdRunner(e, []string{sshTOutput(map[string]string{
		"port": "2222", "permitrootlogin": "prohibit-password", "maxauthtries": "4",
	})}, nil)

	st, err := e.svc.SshStatus(context.Background())
	if err != nil {
		t.Fatalf("SshStatus: %v", err)
	}
	if !st.Sshd.Installed || st.Sshd.Version == nil || *st.Sshd.Version != "OpenSSH_9.6p1" {
		t.Fatalf("sshd info = %+v", st.Sshd)
	}
	if st.Sshd.UnitName == nil || *st.Sshd.UnitName != "ssh.service" || st.Sshd.ActiveState == nil || *st.Sshd.ActiveState != "active" {
		t.Fatalf("unit info = %+v", st.Sshd)
	}
	if !st.Include.Detected || !st.Include.DropInDirWritable || len(st.Include.Files) != 1 {
		t.Fatalf("include = %+v", st.Include)
	}
	items := map[string]SshManagedItem{}
	for _, it := range st.ManagedItems {
		items[it.Key] = it
	}
	if len(st.ManagedItems) != 12 {
		t.Fatalf("managed items = %d, want 12", len(st.ManagedItems))
	}
	if items["port"].EffectiveValue != "2222" || items["port"].Source != "file" {
		t.Fatalf("port item = %+v", items["port"])
	}
	if items["permitRootLogin"].EffectiveValue != "prohibit-password" {
		t.Fatalf("permitRootLogin item = %+v", items["permitRootLogin"])
	}

	cfg, err := e.svc.SshConfig(context.Background())
	if err != nil {
		t.Fatalf("SshConfig: %v", err)
	}
	if len(cfg.Files) != 2 || cfg.Files[0].Role != "main" || cfg.Files[1].Role != "dropin" {
		t.Fatalf("config files = %+v", cfg.Files)
	}
	if cfg.Files[1].Path != "/etc/ssh/sshd_config.d/50-cloud-init.conf" {
		t.Fatalf("dropin path = %s", cfg.Files[1].Path)
	}
}

func TestSshStatusNotInstalled(t *testing.T) {
	e := newTestEnv(t)
	e.runner.setMissing("sshd")
	st, err := e.svc.SshStatus(context.Background())
	if err != nil {
		t.Fatalf("SshStatus: %v", err)
	}
	if st.Sshd.Installed || st.Sshd.Version != nil {
		t.Fatalf("sshd info = %+v", st.Sshd)
	}
	if len(st.ManagedItems) != 12 {
		t.Fatalf("managed items = %d, want 12 defaults", len(st.ManagedItems))
	}
	for _, it := range st.ManagedItems {
		if it.Source != "default" {
			t.Fatalf("item source = %+v, want default", it)
		}
	}
}

func TestSshUpdateIdempotent(t *testing.T) {
	e := newTestEnv(t)
	e.sysd.setUnit("ssh.service", "active", "running", "enabled")
	sshdRunner(e, nil, nil)

	res, err := e.svc.SshUpdate(context.Background(), testActor(), SshUpdateRequest{
		Changes: json.RawMessage(`{"maxAuthTries":6}`),
	})
	if err != nil {
		t.Fatalf("SshUpdate: %v", err)
	}
	if res.Changed || len(res.AppliedKeys) != 0 || res.BackupFile != nil || res.Reloaded {
		t.Fatalf("result = %+v, want idempotent", res)
	}
	if e.audit.count() != 0 {
		t.Fatalf("audit entries = %d, want 0", e.audit.count())
	}
	if _, ok := e.runner.findCall("sshd"); !ok {
		t.Fatal("expected sshd -T read")
	}
	if e.sysd.hasCall("ReloadUnit ssh.service") || e.sysd.hasCall("RestartUnit ssh.service") {
		t.Fatal("idempotent update must not reload")
	}
}

func TestSshUpdateRisksConfirmAndSuccess(t *testing.T) {
	e := newTestEnv(t)
	e.sysd.setUnit("ssh.service", "active", "running", "enabled")
	// 既有两个 drop-in 文件（验证未修改键保留 + 备份路径）。
	e.fs.putFile("/etc/ssh/sshd_config.d/00-dougong.conf", []byte("MaxSessions 5\n"), 0o644, 0, 0)
	// 防火墙未放行 2222；无可用公钥（root authorized_keys 为空）。
	// 生效值仅在 sshd -t 校验通过后切换为新值（模拟真实 sshd 重载）。
	e.runner.set("sshd -V", "OpenSSH_9.6p1", nil)
	e.runner.set("who", "", nil)
	e.runner.set("getenforce", "Disabled", nil)
	effective := sshTOutput(nil)
	e.runner.runFn = func(name string, args []string) (string, error) {
		if name == "sshd" && len(args) == 1 {
			switch args[0] {
			case "-t":
				effective = sshTOutput(map[string]string{
					"port": "2222", "passwordauthentication": "no", "permitrootlogin": "prohibit-password",
				})
				return "", nil
			case "-T":
				return effective, nil
			}
		}
		return "", fmt.Errorf("unexpected %s %v", name, args)
	}

	req := SshUpdateRequest{
		Changes: json.RawMessage(`{"port":2222,"passwordAuthentication":false,"permitRootLogin":"prohibit-password"}`),
	}
	_, err := e.svc.SshUpdate(context.Background(), testActor(), req)
	if asErrCode(err) != "SEC_004" {
		t.Fatalf("err = %v, want SEC_004", err)
	}
	data := asErrData(err)
	if data == nil || data["needNoKeysAck"] != true {
		t.Fatalf("data = %#v, want needNoKeysAck", data)
	}
	risks, _ := data["risks"].([]map[string]any)
	codes := map[string]bool{}
	for _, r := range risks {
		if c, ok := r["code"].(string); ok {
			codes[c] = true
		}
	}
	for _, want := range []string{"port_changed", "firewall_not_allowing_port", "disable_password_auth", "no_usable_keys", "disable_root_login"} {
		if !codes[want] {
			t.Fatalf("risks missing %s: %#v", want, codes)
		}
	}
	// 仅 confirmDanger 但缺 acknowledgeNoKeys 仍拒绝。
	req.ConfirmDanger = true
	if _, err := e.svc.SshUpdate(context.Background(), testActor(), req); asErrCode(err) != "SEC_004" {
		t.Fatalf("err without no-keys ack = %v, want SEC_004", err)
	}
	req.AcknowledgeNoKeys = true
	res, err := e.svc.SshUpdate(context.Background(), testActor(), req)
	if err != nil {
		t.Fatalf("SshUpdate: %v", err)
	}
	if !res.Changed || !res.Reloaded || len(res.AppliedKeys) != 3 {
		t.Fatalf("result = %+v", res)
	}
	if res.BackupFile == nil || !strings.HasSuffix(*res.BackupFile, "00-dougong.conf") {
		t.Fatalf("backupFile = %v", res.BackupFile)
	}
	if res.ServiceState == nil || res.ServiceState.UnitName != "ssh.service" {
		t.Fatalf("serviceState = %+v", res.ServiceState)
	}
	dropin, ok := e.fs.content("/etc/ssh/sshd_config.d/00-dougong.conf")
	if !ok || !strings.Contains(dropin, "MaxSessions 5") || !strings.Contains(dropin, "Port 2222") ||
		!strings.Contains(dropin, "PasswordAuthentication no") || !strings.Contains(dropin, "PermitRootLogin prohibit-password") {
		t.Fatalf("dropin content = %q", dropin)
	}
	if !e.sysd.hasCall("ReloadUnit ssh.service") {
		t.Fatal("expected ReloadUnit call")
	}
	if _, ok := e.audit.find(AuditActionSshdConfigUpdated); !ok {
		t.Fatal("expected sshd_config_updated audit")
	}
}

func TestSshUpdateHardRejectLockout(t *testing.T) {
	e := newTestEnv(t)
	e.sysd.setUnit("ssh.service", "active", "running", "enabled")
	sshdRunner(e, nil, nil)
	_, err := e.svc.SshUpdate(context.Background(), testActor(), SshUpdateRequest{
		Changes:       json.RawMessage(`{"passwordAuthentication":false,"pubkeyAuthentication":false}`),
		ConfirmDanger: true,
	})
	if asErrCode(err) != "SEC_011" {
		t.Fatalf("err = %v, want SEC_011", err)
	}
}

func TestSshUpdatePortConflicts(t *testing.T) {
	e := newTestEnv(t, withListeners(&fakeListeners{ports: []netlisten.ListenPort{{Proto: "tcp", Port: 2222, Addr: "0.0.0.0"}}}))
	e.sysd.setUnit("ssh.service", "active", "running", "enabled")
	sshdRunner(e, []string{sshTOutput(nil), sshTOutput(map[string]string{"maxauthtries": "4"})}, nil)

	// 等于面板端口 8443 → panel_port。
	_, err := e.svc.SshUpdate(context.Background(), testActor(), SshUpdateRequest{
		Changes: json.RawMessage(`{"port":8443}`), ConfirmDanger: true,
	})
	if asErrCode(err) != "SEC_012" || asErrData(err)["reason"] != "panel_port" {
		t.Fatalf("err = %v data=%#v", err, asErrData(err))
	}
	// 被监听占用 → in_use。
	_, err = e.svc.SshUpdate(context.Background(), testActor(), SshUpdateRequest{
		Changes: json.RawMessage(`{"port":2222}`), ConfirmDanger: true,
	})
	if asErrCode(err) != "SEC_012" || asErrData(err)["reason"] != "in_use" {
		t.Fatalf("err = %v data=%#v", err, asErrData(err))
	}
}

func TestSshUpdateValidationRollback(t *testing.T) {
	e := newTestEnv(t)
	e.sysd.setUnit("ssh.service", "active", "running", "enabled")
	orig := "/etc/ssh/sshd_config"
	sshdRunner(e, nil, nil)
	// sshd -t 失败；其余 -T 正常（输出表优先于 runFn，直接覆盖输出表）。
	e.runner.set("sshd -t", "Bad configuration option: foo\n", errors.New("exit status 255"))
	origContent, _ := e.fs.content(orig)
	_, err := e.svc.SshUpdate(context.Background(), testActor(), SshUpdateRequest{
		Changes: json.RawMessage(`{"maxAuthTries":4}`), ConfirmDanger: true,
	})
	if asErrCode(err) != "SEC_007" {
		t.Fatalf("err = %v, want SEC_007", err)
	}
	if asErrData(err)["target"] != "ssh" {
		t.Fatalf("data = %#v", asErrData(err))
	}
	after, _ := e.fs.content(orig)
	if after != origContent {
		t.Fatal("main config must be restored after sshd -t failure")
	}
	if _, ok := e.fs.content("/etc/ssh/sshd_config.d/00-dougong.conf"); ok {
		t.Fatal("new dropin must be removed on rollback")
	}
	if e.audit.count() != 0 {
		t.Fatalf("audit entries = %d, want 0", e.audit.count())
	}
}

func TestSshUpdateReloadRollback(t *testing.T) {
	e := newTestEnv(t)
	e.sysd.setUnit("ssh.service", "active", "running", "enabled")
	e.sysd.reloadFail = true
	e.sysd.restartErr = errors.New("restart failed")
	sshdRunner(e, nil, nil)
	_, err := e.svc.SshUpdate(context.Background(), testActor(), SshUpdateRequest{
		Changes: json.RawMessage(`{"maxAuthTries":4}`), ConfirmDanger: true,
	})
	if asErrCode(err) != "SEC_008" {
		t.Fatalf("err = %v, want SEC_008 (data=%#v)", err, asErrData(err))
	}
	if _, ok := e.fs.content("/etc/ssh/sshd_config.d/00-dougong.conf"); ok {
		t.Fatal("dropin must be removed after reload failure rollback")
	}
	if !e.sysd.hasCall("ReloadUnit ssh.service") || !e.sysd.hasCall("RestartUnit ssh.service") {
		t.Fatalf("calls = %v, want ReloadUnit then RestartUnit fallback", e.sysd.calls)
	}
}

func TestSshUpdateNotEffectiveRollback(t *testing.T) {
	e := newTestEnv(t)
	e.sysd.setUnit("ssh.service", "active", "running", "enabled")
	// 两次 sshd -T 都返回旧值 → 复核不一致。
	sshdRunner(e, []string{sshTOutput(nil), sshTOutput(nil)}, nil)
	_, err := e.svc.SshUpdate(context.Background(), testActor(), SshUpdateRequest{
		Changes: json.RawMessage(`{"maxAuthTries":4}`), ConfirmDanger: true,
	})
	if asErrCode(err) != "SEC_009" {
		t.Fatalf("err = %v, want SEC_009", err)
	}
	if asErrData(err)["target"] != "sshd_config" {
		t.Fatalf("data = %#v", asErrData(err))
	}
	if _, ok := e.fs.content("/etc/ssh/sshd_config.d/00-dougong.conf"); ok {
		t.Fatal("dropin must be removed after verify mismatch rollback")
	}
}

func TestSshUpdateMainConfigManagedBlock(t *testing.T) {
	e := newTestEnv(t)
	e.sysd.setUnit("sshd.service", "active", "running", "enabled")
	// 主配置无 Include：回退主配置受控块。
	e.fs.putFile(SshMainConfig, []byte("Port 22\nPermitRootLogin yes\nPasswordAuthentication yes\n"), 0o644, 0, 0)
	var effective = sshTOutput(nil)
	prev := e.runner
	prev.set("sshd -V", "OpenSSH_9.6p1", nil)
	prev.set("who", "", nil)
	prev.set("getenforce", "Disabled", nil)
	prev.runFn = func(name string, args []string) (string, error) {
		if name == "sshd" && len(args) == 1 && args[0] == "-t" {
			// 写入后模拟生效值变更。
			content, _ := e.fs.content(SshMainConfig)
			if strings.Contains(content, "MaxAuthTries 4") {
				effective = sshTOutput(map[string]string{"maxauthtries": "4"})
			}
			return "", nil
		}
		if name == "sshd" && len(args) == 1 && args[0] == "-T" {
			return effective, nil
		}
		return "", fmt.Errorf("unexpected %s %v", name, args)
	}
	res, err := e.svc.SshUpdate(context.Background(), testActor(), SshUpdateRequest{
		Changes: json.RawMessage(`{"maxAuthTries":4}`), ConfirmDanger: true,
	})
	if err != nil {
		t.Fatalf("SshUpdate: %v", err)
	}
	if !res.Changed {
		t.Fatal("expected changed=true")
	}
	content, _ := e.fs.content(SshMainConfig)
	if !strings.Contains(content, SshManagedBegin) || !strings.Contains(content, "MaxAuthTries 4") || !strings.Contains(content, SshManagedEnd) {
		t.Fatalf("main config managed block missing: %q", content)
	}
	if !strings.Contains(content, "Port 22") || !strings.Contains(content, "PermitRootLogin yes") {
		t.Fatalf("existing main config lines must be preserved: %q", content)
	}
	// 受控块损坏（重复 begin）→ SEC_006 managed_block_corrupt。
	e.fs.putFile(SshMainConfig, []byte(SshManagedBegin+"\n"+SshManagedBegin+"\n"+SshManagedEnd+"\n"), 0o644, 0, 0)
	_, err = e.svc.SshUpdate(context.Background(), testActor(), SshUpdateRequest{
		Changes: json.RawMessage(`{"maxAuthTries":5}`), ConfirmDanger: true,
	})
	if asErrCode(err) != "SEC_006" {
		t.Fatalf("err = %v, want SEC_006", err)
	}
}

func TestSshUpdateNotInstalled(t *testing.T) {
	e := newTestEnv(t)
	e.runner.setMissing("sshd")
	_, err := e.svc.SshUpdate(context.Background(), testActor(), SshUpdateRequest{
		Changes: json.RawMessage(`{"maxAuthTries":4}`), ConfirmDanger: true,
	})
	if asErrCode(err) != "SEC_013" {
		t.Fatalf("err = %v, want SEC_013", err)
	}
}

func TestSshStatusUnsupportedPlatform(t *testing.T) {
	e := newTestEnv(t)
	e.svc.platform = Platform{Supported: false, Reason: "unsupported_os"}
	_, err := e.svc.SshStatus(context.Background())
	if asErrCode(err) != "SEC_002" {
		t.Fatalf("err = %v, want SEC_002", err)
	}
}

func TestSshWriteLockConflict(t *testing.T) {
	e := newTestEnv(t)
	e.sysd.setUnit("ssh.service", "active", "running", "enabled")
	sshdRunner(e, nil, nil)
	unlock, err := e.svc.lockScope(LockScopeSSH)
	if err != nil {
		t.Fatalf("lock: %v", err)
	}
	_, uerr := e.svc.SshUpdate(context.Background(), testActor(), SshUpdateRequest{
		Changes: json.RawMessage(`{"maxAuthTries":4}`), ConfirmDanger: true,
	})
	unlock()
	if asErrCode(uerr) != "SEC_003" || asErrData(uerr)["scope"] != "ssh" {
		t.Fatalf("err = %v data=%#v", uerr, asErrData(uerr))
	}
}

func TestSshUnitCallErrors(t *testing.T) {
	e := newTestEnv(t)
	e.sysd.unitErr["sshd.service"] = sysd.ErrUnavailable
	e.sysd.unitErr["ssh.service"] = sysd.ErrUnavailable
	_, err := e.svc.SshUpdate(context.Background(), testActor(), SshUpdateRequest{
		Changes: json.RawMessage(`{"maxAuthTries":4}`), ConfirmDanger: true,
	})
	if asErrCode(err) != "SEC_013" {
		t.Fatalf("err = %v, want SEC_013 when unit unavailable", err)
	}
	_ = errcode.ErrSecConfirmRequired
}
