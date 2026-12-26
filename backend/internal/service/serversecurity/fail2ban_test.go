package serversecurity

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func setupFail2banRunning(e *testEnv) {
	e.sysd.setUnit(Fail2banUnit, "active", "running", "enabled")
	e.runner.set("fail2ban-client --version", "Fail2ban v1.0.2\n", nil)
	e.runner.set("fail2ban-client status", "Status\n|- Number of jail:\t1\n`- Jail list:\tsshd\n", nil)
	e.runner.set("fail2ban-client status sshd",
		"Status for the jail: sshd\n|- Currently banned:\t1\n|- Total banned:\t1\n`- Banned IP list:\t203.0.113.10\n", nil)
}

func TestFail2banStatus(t *testing.T) {
	e := newTestEnv(t)
	setupFail2banRunning(e)
	st, err := e.svc.Fail2banStatus(context.Background())
	if err != nil {
		t.Fatalf("Fail2banStatus: %v", err)
	}
	if !st.Installed || st.Version == nil || *st.Version != "1.0.2" {
		t.Fatalf("status = %+v", st)
	}
	if !st.JailsAvailable || len(st.Jails) != 1 || st.Jails[0].Name != "sshd" ||
		st.Jails[0].BannedCount == nil || *st.Jails[0].BannedCount != 1 {
		t.Fatalf("jails = %+v", st.Jails)
	}

	// 未安装：installed=false + jailsReason，不报错。
	notInstalled := newTestEnv(t)
	notInstalled.runner.setMissing(Fail2banClientBin)
	st2, err := notInstalled.svc.Fail2banStatus(context.Background())
	if err != nil {
		t.Fatalf("status not installed: %v", err)
	}
	if st2.Installed || st2.JailsAvailable || st2.JailsReason == nil {
		t.Fatalf("status = %+v", st2)
	}
}

func TestFail2banLogs(t *testing.T) {
	e := newTestEnv(t)
	setupFail2banRunning(e)
	e.fs.putFile(Fail2banLogFile, []byte("line1\nline2\nline3\n"), 0o644, 0, 0)
	logs, err := e.svc.Fail2banLogs(context.Background(), "2")
	if err != nil {
		t.Fatalf("Fail2banLogs: %v", err)
	}
	if logs.Unavailable || logs.Source == nil || *logs.Source != "file" || len(logs.Lines) != 2 || logs.Lines[1] != "line3" {
		t.Fatalf("logs = %+v", logs)
	}
	// 非法 lines → SEC_001。
	if _, err := e.svc.Fail2banLogs(context.Background(), "0"); asErrCode(err) != "SEC_001" {
		t.Fatalf("err = %v, want SEC_001", err)
	}
	// 文件不可读 → journal 回退。
	e2 := newTestEnv(t, withJournal(&fakeJournal{}))
	setupFail2banRunning(e2)
	e2.journal.entries = jsonxEntry("journal-1", "journal-2")
	logs2, err := e2.svc.Fail2banLogs(context.Background(), "")
	if err != nil {
		t.Fatalf("logs journal: %v", err)
	}
	if logs2.Unavailable || logs2.Source == nil || *logs2.Source != "journal" || len(logs2.Lines) != 2 {
		t.Fatalf("logs = %+v", logs2)
	}
	// journal 也失败 → unavailable + reason。
	e3 := newTestEnv(t, withJournal(&fakeJournal{err: errors.New("no journal")}))
	setupFail2banRunning(e3)
	logs3, err := e3.svc.Fail2banLogs(context.Background(), "")
	if err != nil {
		t.Fatalf("logs unavailable: %v", err)
	}
	if !logs3.Unavailable || logs3.Source != nil || logs3.Reason == nil {
		t.Fatalf("logs = %+v", logs3)
	}
}

func TestJailGetAndUpdate(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	// 未安装 → installed=false params=null。
	e.runner.setMissing(Fail2banClientBin)
	g0, err := e.svc.JailGet(ctx)
	if err != nil || g0.Installed || g0.Params != nil {
		t.Fatalf("jail get not installed = %+v err=%v", g0, err)
	}

	e.runner.setPresent(Fail2banClientBin)
	setupFail2banRunning(e)
	e.runner.set("fail2ban-client -t", "OK\n", nil)
	g1, err := e.svc.JailGet(ctx)
	if err != nil || !g1.Installed || g1.Params == nil || g1.ManagedFileExists {
		t.Fatalf("jail get = %+v err=%v", g1, err)
	}
	if g1.Params.Maxretry != 5 || g1.Params.Enabled || len(g1.Params.IgnoreIP) != 0 {
		t.Fatalf("default params = %+v", g1.Params)
	}

	update := JailUpdateRequest{
		Params:        jsonRaw(`{"enabled":true,"maxretry":5,"bantime":3600,"ignoreip":["127.0.0.1/8","::1"]}`),
		ConfirmDanger: false,
	}
	if _, err := e.svc.JailUpdate(ctx, testActor(), update); asErrCode(err) != "SEC_004" {
		t.Fatalf("err = %v, want SEC_004", err)
	}
	update.ConfirmDanger = true
	res, err := e.svc.JailUpdate(ctx, testActor(), update)
	if err != nil {
		t.Fatalf("JailUpdate: %v", err)
	}
	if !res.Changed || res.BackupFile != nil || res.Unit == nil || res.Unit.UnitName != Fail2banUnit {
		t.Fatalf("result = %+v", res)
	}
	if res.Params.Findtime != 600 || !res.Params.Enabled || len(res.Params.IgnoreIP) != 2 {
		t.Fatalf("params = %+v", res.Params)
	}
	content, ok := e.fs.content(Fail2banJailFile)
	if !ok || !strings.Contains(content, "[sshd]") || !strings.Contains(content, "enabled = true") ||
		!strings.Contains(content, "ignoreip = 127.0.0.1/8 ::1") {
		t.Fatalf("jail file = %q", content)
	}
	if _, ok := e.audit.find(AuditActionFail2banJailUpdated); !ok {
		t.Fatal("expected fail2ban_jail_updated audit")
	}
	// 幂等：同内容 → changed=false（不写不重启不记审计）。
	auditBefore := e.audit.count()
	res2, err := e.svc.JailUpdate(ctx, testActor(), update)
	if err != nil {
		t.Fatalf("idempotent JailUpdate: %v", err)
	}
	if res2.Changed || res2.BackupFile != nil {
		t.Fatalf("idempotent result = %+v", res2)
	}
	if e.audit.count() != auditBefore {
		t.Fatal("idempotent update must not write audit")
	}

	// 校验失败 → 回滚（新文件删除）并 SEC_007。
	e2 := newTestEnv(t)
	setupFail2banRunning(e2)
	e2.runner.set("fail2ban-client -t", "ERROR\n", errors.New("exit status 255"))
	_, err = e2.svc.JailUpdate(ctx, testActor(), JailUpdateRequest{
		Params: jsonRaw(`{"enabled":true}`), ConfirmDanger: true,
	})
	if asErrCode(err) != "SEC_007" || asErrData(err)["target"] != "fail2ban_jail" {
		t.Fatalf("err = %v data=%#v", err, asErrData(err))
	}
	if _, ok := e2.fs.content(Fail2banJailFile); ok {
		t.Fatal("new jail file must be removed on validation failure")
	}
}

func TestJailUpdateInvalidParams(t *testing.T) {
	e := newTestEnv(t)
	setupFail2banRunning(e)
	bad := []string{
		`{}`,
		`{"unknown":1}`,
		`{"maxretry":0}`,
		`{"bantime":-1}`,
		`{"findtime":59}`,
		`{"ignoreip":["bad host"]}`,
		`{"ignoreip":["example.com"]}`,
		`{"enabled":"yes"}`,
	}
	for _, raw := range bad {
		_, err := e.svc.JailUpdate(context.Background(), testActor(), JailUpdateRequest{
			Params: jsonRaw(raw), ConfirmDanger: true,
		})
		if asErrCode(err) != "SEC_001" {
			t.Fatalf("raw %s: err = %v, want SEC_001", raw, err)
		}
	}
}

func TestBanListAndUnban(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	setupFail2banRunning(e)
	list, err := e.svc.BanList(ctx)
	if err != nil {
		t.Fatalf("BanList: %v", err)
	}
	if !list.Installed || !list.Running || list.Sshd.BannedCount != 1 || list.Sshd.BannedIPs[0] != "203.0.113.10" {
		t.Fatalf("ban list = %+v", list)
	}
	if len(list.Jails) != 1 || list.Jails[0].BannedCount == nil || *list.Jails[0].BannedCount != 1 {
		t.Fatalf("jails = %+v", list.Jails)
	}

	// 字段校验：非法 IP → SEC_001。
	if _, err := e.svc.BanUnban(ctx, testActor(), BanUnbanRequest{IP: "203.0.113.10/32", ConfirmDanger: true}); asErrCode(err) != "SEC_001" {
		t.Fatalf("err = %v, want SEC_001", err)
	}
	// 未确认 → SEC_004。
	if _, err := e.svc.BanUnban(ctx, testActor(), BanUnbanRequest{IP: "203.0.113.10"}); asErrCode(err) != "SEC_004" {
		t.Fatalf("err = %v, want SEC_004", err)
	}
	// 不在列表 → SEC_021。
	if _, err := e.svc.BanUnban(ctx, testActor(), BanUnbanRequest{IP: "198.51.100.7", ConfirmDanger: true}); asErrCode(err) != "SEC_021" {
		t.Fatalf("err = %v, want SEC_021", err)
	}
	// 成功解封：删除 outputs 中 sshd 状态，用 runFn 按调用切换（解封前含 IP，解封后为空）。
	delete(e.runner.outputs, "fail2ban-client status sshd")
	calls := 0
	e.runner.set("fail2ban-client set sshd unbanip 203.0.113.10", "1\n", nil)
	e.runner.runFn = func(name string, args []string) (string, error) {
		if name == Fail2banClientBin && len(args) == 2 && args[0] == "status" && args[1] == "sshd" {
			calls++
			if calls == 1 {
				return "Currently banned:\t1\nBanned IP list:\t203.0.113.10\n", nil
			}
			return "Currently banned:\t0\nBanned IP list:\t\n", nil
		}
		return "", errors.New("unexpected " + cmdKey(name, args))
	}
	res, err := e.svc.BanUnban(ctx, testActor(), BanUnbanRequest{IP: "203.0.113.10", ConfirmDanger: true})
	if err != nil {
		t.Fatalf("BanUnban: %v", err)
	}
	if !res.Unbanned || len(res.BannedIPs) != 0 {
		t.Fatalf("result = %+v", res)
	}
	foundUnban := false
	for _, c := range e.runner.calls {
		if c.Name == Fail2banClientBin && strings.Contains(strings.Join(c.Args, " "), "unbanip 203.0.113.10") {
			foundUnban = true
		}
	}
	if !foundUnban {
		t.Fatalf("expected unbanip command call, got %+v", e.runner.calls)
	}
	if _, ok := e.audit.find(AuditActionFail2banBanRemoved); !ok {
		t.Fatal("expected fail2ban_ban_removed audit")
	}
}

func TestFail2banServiceOps(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	setupFail2banRunning(e)
	// 未确认。
	if _, err := e.svc.Fail2banServiceOp(ctx, testActor(), "restart", ConfirmRequest{}); asErrCode(err) != "SEC_004" {
		t.Fatalf("err = %v, want SEC_004", err)
	}
	res, err := e.svc.Fail2banServiceOp(ctx, testActor(), "restart", ConfirmRequest{ConfirmDanger: true})
	if err != nil {
		t.Fatalf("restart: %v", err)
	}
	if res.Action != "restart" || res.Unit.UnitName != Fail2banUnit || res.Unit.ActiveState == nil {
		t.Fatalf("result = %+v", res)
	}
	if _, err := e.svc.Fail2banServiceOp(ctx, testActor(), "enable", ConfirmRequest{ConfirmDanger: true}); err != nil {
		t.Fatalf("enable: %v", err)
	}
	if !e.sysd.hasCall("RestartUnit "+Fail2banUnit) || !e.sysd.hasCall("EnableUnit "+Fail2banUnit) {
		t.Fatalf("sysd calls = %v", e.sysd.calls)
	}
	if _, ok := e.audit.find(AuditActionFail2banServiceChanged); !ok {
		t.Fatal("expected fail2ban_service_changed audit")
	}
	// 未安装 → SEC_018。
	e2 := newTestEnv(t)
	e2.runner.setMissing(Fail2banClientBin)
	if _, err := e2.svc.Fail2banServiceOp(ctx, testActor(), "start", ConfirmRequest{ConfirmDanger: true}); asErrCode(err) != "SEC_018" {
		t.Fatalf("err = %v, want SEC_018", err)
	}
	// sysd 失败 → SEC_022 data.action。
	e3 := newTestEnv(t)
	setupFail2banRunning(e3)
	e3.sysd.startErr = errors.New("boom")
	_, err = e3.svc.Fail2banServiceOp(ctx, testActor(), "start", ConfirmRequest{ConfirmDanger: true})
	if asErrCode(err) != "SEC_022" || asErrData(err)["action"] != "start" {
		t.Fatalf("err = %v data=%#v", err, asErrData(err))
	}
}

func TestFail2banInstallTask(t *testing.T) {
	env := newTaskTestEnv(t, withSpawn(func(func()) {}))
	e := env.env
	ctx := context.Background()
	// 已安装：幂等返回（不要求确认、不建任务、不记审计）。
	e.sysd.setUnit(Fail2banUnit, "active", "running", "enabled")
	res, err := e.svc.Fail2banInstall(ctx, testActor(), ConfirmRequest{})
	if err != nil {
		t.Fatalf("already installed: %v", err)
	}
	if !res.Installed || !res.AlreadyInstalled || res.TaskID != nil {
		t.Fatalf("result = %+v", res)
	}
	env.close()

	// 未安装：确认 → 通道 → 建任务 + 审计。
	env2 := newTaskTestEnv(t, withSpawn(func(func()) {}))
	defer env2.close()
	e2 := env2.env
	e2.runner.setMissing(Fail2banClientBin)
	if _, err := e2.svc.Fail2banInstall(ctx, testActor(), ConfirmRequest{}); asErrCode(err) != "SEC_004" {
		t.Fatalf("err = %v, want SEC_004", err)
	}
	// 通道不可用 → SEC_036。
	e2.pkg.channel = SystemChannelInfo{Available: false, Reason: "no package manager"}
	if _, err := e2.svc.Fail2banInstall(ctx, testActor(), ConfirmRequest{ConfirmDanger: true}); asErrCode(err) != "SEC_036" {
		t.Fatalf("err = %v, want SEC_036", err)
	}
	e2.pkg.channel = SystemChannelInfo{Family: "apt", Available: true}
	res2, err := e2.svc.Fail2banInstall(ctx, testActor(), ConfirmRequest{ConfirmDanger: true})
	if err != nil {
		t.Fatalf("install: %v", err)
	}
	if res2.Installed || res2.AlreadyInstalled || res2.TaskID == nil || *res2.Action != TaskActionFail2banInstall || *res2.Status != TaskStatusPending {
		t.Fatalf("result = %+v", res2)
	}
	// 在途互斥 → SEC_041 data.taskId。
	_, err = e2.svc.Fail2banInstall(ctx, testActor(), ConfirmRequest{ConfirmDanger: true})
	if asErrCode(err) != "SEC_041" {
		t.Fatalf("err = %v, want SEC_041", err)
	}
	if asErrData(err)["taskId"] != *res2.TaskID {
		t.Fatalf("data = %#v, want taskId %d", asErrData(err), *res2.TaskID)
	}
	// 审计 security_task_created 已落库（同事务）。
	var n int
	if err := env2.db.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE action = ?`, AuditActionSecurityTaskCreated).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audit_log count = %d err=%v", n, err)
	}
	var name, typ, result string
	if err := env2.db.QueryRow(`SELECT actor_name, object_type, result FROM audit_log WHERE action = ?`, AuditActionSecurityTaskCreated).
		Scan(&name, &typ, &result); err != nil || name != "admin" || typ != ObjectTypeSecurityTask || result != "success" {
		t.Fatalf("audit row = %s/%s/%s err=%v", name, typ, result, err)
	}
}

// jsonxEntry 辅助避免测试文件直接依赖 journalx 类型名冲突（journalx.Entry）。
func jsonxEntry(msgs ...string) []journalxEntry {
	out := make([]journalxEntry, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, journalxEntry{Message: m})
	}
	return out
}
