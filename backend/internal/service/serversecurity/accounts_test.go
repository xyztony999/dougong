package serversecurity

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestUserListFiltersAndPagination(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	res, err := e.svc.UserList(ctx, "", "", "", "")
	if err != nil {
		t.Fatalf("UserList: %v", err)
	}
	if res.Total != 5 || len(res.Items) != 5 || !res.ShadowAvailable {
		t.Fatalf("list = %+v", res)
	}
	// 按 UID 升序：root, sshd(105), alice(1001), bob(1002), nobody(65534)。
	if res.Items[0].Username != "root" || res.Items[2].Username != "alice" || res.Items[3].Username != "bob" {
		t.Fatalf("order = %+v", res.Items)
	}
	if !res.Items[0].IsProtected || !res.Items[2].IsRegular || res.Items[2].IsProtected {
		t.Fatalf("flags = %+v", res.Items)
	}
	if res.Items[2].Locked == nil || !*res.Items[2].Locked || res.Items[2].EmptyPassword == nil || *res.Items[2].EmptyPassword {
		t.Fatalf("alice shadow flags = %+v", res.Items[2])
	}
	// filter=regular → alice,bob；locked → alice/sshd/nobody；system → root/sshd/nobody。
	regular, err := e.svc.UserList(ctx, "", "regular", "", "")
	if err != nil || regular.Total != 2 {
		t.Fatalf("regular = %+v err=%v", regular, err)
	}
	locked, err := e.svc.UserList(ctx, "", "locked", "", "")
	if err != nil || locked.Total != 3 {
		t.Fatalf("locked = %+v err=%v", locked, err)
	}
	system, err := e.svc.UserList(ctx, "", "system", "", "")
	if err != nil || system.Total != 3 {
		t.Fatalf("system = %+v err=%v", system, err)
	}
	// keyword 与分页。
	kw, err := e.svc.UserList(ctx, "ali", "all", "1", "1")
	if err != nil || kw.Total != 1 || kw.Items[0].Username != "alice" {
		t.Fatalf("keyword = %+v err=%v", kw, err)
	}
	page2, err := e.svc.UserList(ctx, "", "all", "2", "2")
	if err != nil || page2.Total != 5 || len(page2.Items) != 2 || page2.Items[0].Username != "alice" {
		t.Fatalf("page2 = %+v err=%v", page2, err)
	}
	// 非法参数。
	for _, args := range [][4]string{{"", "bogus", "", ""}, {"", "", "0", ""}, {"", "", "", "101"}, {strings.Repeat("k", 65), "", "", ""}} {
		if _, err := e.svc.UserList(ctx, args[0], args[1], args[2], args[3]); asErrCode(err) != "SEC_001" {
			t.Fatalf("args %v err = %v, want SEC_001", args, err)
		}
	}
	// shadow 不可读 → shadowAvailable=false，口令派生字段 null。
	e.fs.Remove(shadowFile)
	noShadow, err := e.svc.UserList(ctx, "", "all", "", "")
	if err != nil {
		t.Fatalf("UserList no shadow: %v", err)
	}
	if noShadow.ShadowAvailable || noShadow.Items[0].Locked != nil || noShadow.Items[0].PasswordSet != nil {
		t.Fatalf("no-shadow item = %+v", noShadow)
	}
	// filter=locked 且 shadow 不可读 → 无匹配。
	if locked2, err := e.svc.UserList(ctx, "", "locked", "", ""); err != nil || locked2.Total != 0 {
		t.Fatalf("locked no shadow = %+v err=%v", locked2, err)
	}
}

func TestUserDetail(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	// sudo 授权（面板管理文件）+ 公钥 + 会话 + 最后登录。
	e.fs.putFile("/etc/sudoers.d/dougong-user-alice",
		[]byte(SudoersManagedMarker+"\nalice ALL=(ALL) NOPASSWD: /usr/bin/systemctl\n"), 0o440, 0, 0)
	e.fs.putFile("/etc/sudoers.d/legacy-devops",
		[]byte("%devops ALL=(ALL) /usr/bin/journalctl\n"), 0o440, 0, 0)
	keyLine, fp := makeTestPublicKey("ssh-ed25519", "alice@example.com")
	e.fs.putDir("/home/alice/.ssh", 0o700, 1001, 1001)
	e.fs.putFile("/home/alice/.ssh/authorized_keys", []byte(keyLine+"\n"), 0o600, 1001, 1001)
	e.runner.set("who", "alice    pts/0        2026-12-26 07:30 (203.0.113.10)\nbob pts/1 2026-12-26 07:31 (203.0.113.11)\n", nil)
	e.runner.set("lastlog -u alice", "Username         Port     From             Latest\nalice            pts/0    203.0.113.10     Sat Dec 26 07:30:00 +0000 2026\n", nil)

	d, err := e.svc.UserDetail(ctx, "alice")
	if err != nil {
		t.Fatalf("UserDetail: %v", err)
	}
	if d.Username != "alice" || d.UID != 1001 || !d.IsRegular || d.IsProtected {
		t.Fatalf("detail = %+v", d)
	}
	if len(d.Groups) != 2 || d.Groups[0].Name != "alice" || !d.Groups[0].Primary || d.Groups[1].Name != "devops" || d.Groups[1].Primary {
		t.Fatalf("groups = %+v", d.Groups)
	}
	if len(d.SudoSources) != 2 {
		t.Fatalf("sudoSources = %+v", d.SudoSources)
	}
	if d.SudoSources[0].FileName != "dougong-user-alice" || !d.SudoSources[0].Managed || !d.SudoSources[0].Nopasswd ||
		d.SudoSources[0].Commands[0] != "/usr/bin/systemctl" {
		t.Fatalf("sudoSources[0] = %+v", d.SudoSources[0])
	}
	if d.SudoSources[1].FileName != "legacy-devops" || d.SudoSources[1].Managed || d.SudoSources[1].CommandsAll {
		t.Fatalf("sudoSources[1] = %+v", d.SudoSources[1])
	}
	if d.SSHKeys == nil || d.SSHKeys.Count != 1 || d.SSHKeys.Keys[0].Fingerprint != fp {
		t.Fatalf("sshKeys = %+v", d.SSHKeys)
	}
	if len(d.Sessions) != 1 || d.Sessions[0].Tty == nil || *d.Sessions[0].Tty != "pts/0" || d.Sessions[0].From != "203.0.113.10" ||
		d.Sessions[0].LoginAt == nil || *d.Sessions[0].LoginAt != "2026-12-26T07:30:00Z" {
		t.Fatalf("sessions = %+v", d.Sessions)
	}
	if d.LastLogin == nil || *d.LastLogin != "2026-12-26T07:30:00Z" {
		t.Fatalf("lastLogin = %v", d.LastLogin)
	}
	// 按 UID 查询。
	byUID, err := e.svc.UserDetail(ctx, "1001")
	if err != nil || byUID.Username != "alice" {
		t.Fatalf("by uid = %+v err=%v", byUID, err)
	}
	// 不存在 → SEC_023；空/非法 → SEC_001。
	if _, err := e.svc.UserDetail(ctx, "ghost"); asErrCode(err) != "SEC_023" {
		t.Fatalf("err = %v, want SEC_023", err)
	}
	if _, err := e.svc.UserDetail(ctx, ""); asErrCode(err) != "SEC_001" {
		t.Fatalf("err = %v, want SEC_001", err)
	}
	// 系统账号 sshd：sshKeys=null。
	sd, err := e.svc.UserDetail(ctx, "sshd")
	if err != nil || sd.SSHKeys != nil {
		t.Fatalf("sshd detail = %+v err=%v", sd, err)
	}
}

func TestUserCreateValidationAndSuccess(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	base := UserCreateRequest{Username: "alice2", Shell: "/bin/bash", ConfirmDanger: true}
	// 字段/约束校验。
	bad := []struct {
		req  UserCreateRequest
		code string
	}{
		{UserCreateRequest{Username: "Bad Name", Shell: "/bin/bash", ConfirmDanger: true}, "SEC_001"},
		{UserCreateRequest{Username: "alice2", Shell: "", ConfirmDanger: true}, "SEC_001"},
		{UserCreateRequest{Username: "alice", Shell: "/bin/bash", ConfirmDanger: true}, "SEC_025"},
		{UserCreateRequest{Username: "alice2", Shell: "/bin/zsh", ConfirmDanger: true}, "SEC_026"},
		{UserCreateRequest{Username: "alice2", Shell: "/bin/bash", PrimaryGroup: strPtr("sudo"), ConfirmDanger: true}, "SEC_028"},
		{UserCreateRequest{Username: "alice2", Shell: "/bin/bash", PrimaryGroup: strPtr("ghost"), ConfirmDanger: true}, "SEC_027"},
		{UserCreateRequest{Username: "alice2", Shell: "/bin/bash", Groups: []string{"ghost"}, ConfirmDanger: true}, "SEC_027"},
		{UserCreateRequest{Username: "alice2", Shell: "/bin/bash", Groups: []string{"sudo"}, ConfirmDanger: true}, "SEC_028"},
		{UserCreateRequest{Username: "alice2", Shell: "/bin/bash", ConfirmDanger: false}, "SEC_004"},
	}
	for _, tc := range bad {
		_, err := e.svc.UserCreate(ctx, testActor(), tc.req)
		if asErrCode(err) != tc.code {
			t.Fatalf("req %+v: err = %v, want %s", tc.req, err, tc.code)
		}
	}
	// 成功：useradd 伪执行器落库新用户。
	e.runner.runFn = func(name string, args []string) (string, error) {
		if name == "useradd" {
			pw, _ := e.fs.content(passwdFile)
			e.fs.putFile(passwdFile, []byte(pw+"alice2:x:1003:1003:Alice2:/home/alice2:/bin/bash\n"), 0o644, 0, 0)
			gr, _ := e.fs.content(groupFile)
			e.fs.putFile(groupFile, []byte(gr+"alice2:x:1003:\n"), 0o644, 0, 0)
			return "", nil
		}
		return "", errors.New("unexpected " + cmdKey(name, args))
	}
	req := base
	req.Groups = []string{"devops"}
	res, err := e.svc.UserCreate(ctx, testActor(), req)
	if err != nil {
		t.Fatalf("UserCreate: %v", err)
	}
	if res.User.Username != "alice2" || res.User.UID != 1003 || !res.User.IsRegular {
		t.Fatalf("created user = %+v", res.User)
	}
	call, ok := e.runner.findCall("useradd")
	if !ok {
		t.Fatal("expected useradd call")
	}
	if got := strings.Join(call.Args, " "); got != "-m -s /bin/bash -U -G devops alice2" {
		t.Fatalf("useradd args = %q", got)
	}
	entry, ok := e.audit.find(AuditActionSystemUserCreated)
	if !ok || entry.ObjectType != ObjectTypeSystemUser || entry.ObjectID != "alice2" {
		t.Fatalf("audit = %+v", entry)
	}
	// createHome=false + primaryGroup 指定 → -M 与 -g（不传 -U）。
	e2 := newTestEnv(t)
	e2.runner.runFn = func(name string, args []string) (string, error) {
		if name == "useradd" {
			pw, _ := e2.fs.content(passwdFile)
			e2.fs.putFile(passwdFile, []byte(pw+"carol:x:1004:2000:Carol:/home/carol:/bin/bash\n"), 0o644, 0, 0)
			return "", nil
		}
		return "", errors.New("unexpected")
	}
	noHome := false
	pg := "devops"
	if _, err := e2.svc.UserCreate(ctx, testActor(), UserCreateRequest{
		Username: "carol", CreateHome: &noHome, Shell: "/bin/bash", PrimaryGroup: &pg, ConfirmDanger: true,
	}); err != nil {
		t.Fatalf("UserCreate carol: %v", err)
	}
	call2, _ := e2.runner.findCall("useradd")
	if got := strings.Join(call2.Args, " "); got != "-M -s /bin/bash -g devops carol" {
		t.Fatalf("useradd args = %q", got)
	}
}

func TestUserDeleteConfirmations(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	// 受保护账号 → SEC_024。
	if _, err := e.svc.UserDelete(ctx, testActor(), UserDeleteRequest{Username: "root", ConfirmDanger: true}); asErrCode(err) != "SEC_024" {
		t.Fatalf("err = %v, want SEC_024", err)
	}
	// 不存在 → SEC_023。
	if _, err := e.svc.UserDelete(ctx, testActor(), UserDeleteRequest{Username: "ghost", ConfirmDanger: true}); asErrCode(err) != "SEC_023" {
		t.Fatalf("err = %v, want SEC_023", err)
	}
	e.runner.set("who", "alice pts/0 2026-12-26 07:30 (203.0.113.10)\n", nil)
	// 基础确认：带活跃会话风险。
	_, err := e.svc.UserDelete(ctx, testActor(), UserDeleteRequest{Username: "alice"})
	if asErrCode(err) != "SEC_004" {
		t.Fatalf("err = %v, want SEC_004", err)
	}
	risks, _ := asErrData(err)["risks"].([]map[string]any)
	codes := map[string]bool{}
	for _, r := range risks {
		codes[r["code"].(string)] = true
	}
	if !codes["user_delete"] || !codes["active_sessions"] {
		t.Fatalf("risks = %#v", codes)
	}
	// removeHome=true 且缺 confirmRemoveHome → SEC_004 + needRemoveHomeConfirm。
	_, err = e.svc.UserDelete(ctx, testActor(), UserDeleteRequest{Username: "alice", RemoveHome: true, ConfirmDanger: true})
	if asErrCode(err) != "SEC_004" || asErrData(err)["needRemoveHomeConfirm"] != true {
		t.Fatalf("err = %v data=%#v", err, asErrData(err))
	}
	// 成功删除（保留家目录）。
	e.runner.set("userdel alice", "", nil)
	res, err := e.svc.UserDelete(ctx, testActor(), UserDeleteRequest{Username: "alice", ConfirmDanger: true})
	if err != nil {
		t.Fatalf("UserDelete: %v", err)
	}
	if !res.Deleted || res.UID != 1001 || res.HomeRemoved {
		t.Fatalf("result = %+v", res)
	}
	call, _ := e.runner.findCall("userdel")
	if got := strings.Join(call.Args, " "); got != "alice" {
		t.Fatalf("userdel args = %q", got)
	}
	if _, ok := e.audit.find(AuditActionSystemUserDeleted); !ok {
		t.Fatal("expected system_user_deleted audit")
	}
	// removeHome + confirmRemoveHome → userdel -r。
	e2 := newTestEnv(t)
	e2.runner.set("userdel -r bob", "", nil)
	if _, err := e2.svc.UserDelete(ctx, testActor(), UserDeleteRequest{
		Username: "bob", RemoveHome: true, ConfirmDanger: true, ConfirmRemoveHome: true,
	}); err != nil {
		t.Fatalf("UserDelete bob: %v", err)
	}
	call2, _ := e2.runner.findCall("userdel")
	if got := strings.Join(call2.Args, " "); got != "-r bob" {
		t.Fatalf("userdel args = %q", got)
	}
}

func TestUserLockUnlockIdempotent(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	if _, err := e.svc.UserLock(ctx, testActor(), UserLockRequest{Username: "root", ConfirmDanger: true}); asErrCode(err) != "SEC_024" {
		t.Fatalf("err = %v, want SEC_024", err)
	}
	if _, err := e.svc.UserLock(ctx, testActor(), UserLockRequest{Username: "alice"}); asErrCode(err) != "SEC_004" {
		t.Fatalf("err = %v, want SEC_004", err)
	}
	// alice 已锁定 → changed=false，不执行命令。
	res, err := e.svc.UserLock(ctx, testActor(), UserLockRequest{Username: "alice", ConfirmDanger: true})
	if err != nil || !res.Locked || res.Changed {
		t.Fatalf("lock alice = %+v err=%v", res, err)
	}
	if _, ok := e.runner.findCall("usermod"); ok {
		t.Fatal("idempotent lock must not run usermod")
	}
	// 解锁 alice → usermod -U。
	e.runner.set("usermod -U alice", "", nil)
	res2, err := e.svc.UserUnlock(ctx, testActor(), UserLockRequest{Username: "alice", ConfirmDanger: true})
	if err != nil || res2.Locked || !res2.Changed {
		t.Fatalf("unlock alice = %+v err=%v", res2, err)
	}
	call, _ := e.runner.findCall("usermod")
	if got := strings.Join(call.Args, " "); got != "-U alice" {
		t.Fatalf("usermod args = %q", got)
	}
	if _, ok := e.audit.find(AuditActionSystemUserUnlocked); !ok {
		t.Fatal("expected system_user_unlocked audit")
	}
	// 锁定 bob → usermod -L。
	e.runner.set("usermod -L bob", "", nil)
	res3, err := e.svc.UserLock(ctx, testActor(), UserLockRequest{Username: "bob", ConfirmDanger: true})
	if err != nil || !res3.Changed || !res3.Locked {
		t.Fatalf("lock bob = %+v err=%v", res3, err)
	}
	if _, ok := e.audit.find(AuditActionSystemUserLocked); !ok {
		t.Fatal("expected system_user_locked audit")
	}
	// shadow 不可读 → SEC_006 shadow_unavailable。
	e.fs.Remove(shadowFile)
	_, err = e.svc.UserLock(ctx, testActor(), UserLockRequest{Username: "bob", ConfirmDanger: true})
	if asErrCode(err) != "SEC_006" || asErrData(err)["reason"] != "shadow_unavailable" {
		t.Fatalf("err = %v data=%#v", err, asErrData(err))
	}
}

func TestUserResetPasswordStdinAndSanitize(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	badPw := []string{"short", "12345678\n", "        ", "a\x00bcdefgh"}
	for _, pw := range badPw {
		req := UserResetPasswordRequest{Username: "bob", NewPassword: pw, ConfirmDanger: true}
		_, err := e.svc.UserResetPassword(ctx, testActor(), req)
		if asErrCode(err) != "SEC_001" {
			t.Fatalf("pw %q err = %v, want SEC_001", pw, err)
		}
		vd, ok := asErrDataRaw(err)
		if !ok || !strings.Contains(vd, `"field":"newPassword"`) || strings.Contains(vd, pw) {
			t.Fatalf("fields = %s", vd)
		}
	}
	// 受保护账号。
	if _, err := e.svc.UserResetPassword(ctx, testActor(), UserResetPasswordRequest{
		Username: "root", NewPassword: "NewPass1234", ConfirmDanger: true,
	}); asErrCode(err) != "SEC_024" {
		t.Fatalf("err = %v, want SEC_024", err)
	}
	// 未确认 → SEC_004（risks 不含密码）。
	_, err := e.svc.UserResetPassword(ctx, testActor(), UserResetPasswordRequest{
		Username: "bob", NewPassword: "NewPass1234",
	})
	if asErrCode(err) != "SEC_004" {
		t.Fatalf("err = %v, want SEC_004", err)
	}
	// 成功：密码仅经 stdin 输入，不进 argv/env。
	var gotStdin string
	var gotArgs []string
	var gotEnv map[string]string
	e.runner.stdinFn = func(name string, args []string, stdin string) (string, error) {
		if name != "chpasswd" {
			return "", errors.New("unexpected " + name)
		}
		gotStdin, gotArgs, gotEnv = stdin, append([]string{}, args...), map[string]string{"LC_ALL": "C"}
		return "", nil
	}
	res, err := e.svc.UserResetPassword(ctx, testActor(), UserResetPasswordRequest{
		Username: "bob", NewPassword: "NewPass1234", ConfirmDanger: true,
	})
	if err != nil {
		t.Fatalf("UserResetPassword: %v", err)
	}
	if !res.PasswordReset || gotStdin != "bob:NewPass1234\n" || len(gotArgs) != 0 {
		t.Fatalf("res=%+v stdin=%q args=%v env=%v", res, gotStdin, gotArgs, gotEnv)
	}
	auditEntry, ok := e.audit.find(AuditActionSystemUserPasswordReset)
	if !ok {
		t.Fatal("expected system_user_password_reset audit")
	}
	if detail, _ := auditEntry.Detail.(map[string]any); detail["username"] != "bob" || detail["result"] != "success" {
		t.Fatalf("audit detail = %#v", auditEntry.Detail)
	}
	if strings.Contains(strings.Join([]string{toString(auditEntry.Detail)}, " "), "NewPass1234") {
		t.Fatal("audit detail must not contain password")
	}
	// 失败：错误摘要脱敏不含密码。
	e.runner.stdinFn = func(name string, args []string, stdin string) (string, error) {
		return "", errors.New("chpasswd: line 1: password 'NewPass1234' rejected")
	}
	_, err = e.svc.UserResetPassword(ctx, testActor(), UserResetPasswordRequest{
		Username: "bob", NewPassword: "NewPass1234", ConfirmDanger: true,
	})
	if asErrCode(err) != "SEC_031" {
		t.Fatalf("err = %v, want SEC_031", err)
	}
	reason, _ := asErrData(err)["reason"].(string)
	if strings.Contains(reason, "NewPass1234") || !strings.Contains(reason, "***") {
		t.Fatalf("sanitized reason = %q", reason)
	}
}

func asErrDataRaw(err error) (string, bool) {
	var ec interface {
		Symbol() string
		Data() any
	}
	if !errors.As(err, &ec) {
		return "", false
	}
	switch d := ec.Data().(type) {
	case secValidationData:
		var b strings.Builder
		for _, f := range d.Fields {
			b.WriteString(`{"field":"` + f.Field + `"}`)
		}
		return b.String(), true
	}
	return "", false
}

func toString(v any) string {
	if m, ok := v.(map[string]any); ok {
		var b strings.Builder
		for k, val := range m {
			b.WriteString(k + "=" + strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(toString(val), "\n", " "), "\t", " ")) + ";")
		}
		return b.String()
	}
	return ""
}

func TestGroupListAndCRUD(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	list, err := e.svc.GroupList(ctx, "")
	if err != nil {
		t.Fatalf("GroupList: %v", err)
	}
	if list.Total != 6 || list.Items[0].Name != "root" || !list.Items[1].IsSystem {
		t.Fatalf("list = %+v", list)
	}
	byName := map[string]SecurityGroupItem{}
	for _, it := range list.Items {
		byName[it.Name] = it
	}
	devops := byName["devops"]
	if devops.GID != 2000 || devops.IsSystem || len(devops.Members) != 1 || devops.Members[0] != "alice" {
		t.Fatalf("devops = %+v", devops)
	}
	aliceG := byName["alice"]
	if len(aliceG.PrimaryOf) != 1 || aliceG.PrimaryOf[0] != "alice" {
		t.Fatalf("alice group = %+v", aliceG)
	}
	// keyword 过滤（组名/成员名子串）。
	kw, err := e.svc.GroupList(ctx, "dev")
	if err != nil || kw.Total != 1 || kw.Items[0].Name != "devops" {
		t.Fatalf("keyword dev = %+v err=%v", kw, err)
	}
	kw2, err := e.svc.GroupList(ctx, "ali")
	if err != nil || kw2.Total != 2 {
		t.Fatalf("keyword ali = %+v err=%v", kw2, err)
	}

	// 创建：非法名 / 已存在 / 未确认。
	if _, err := e.svc.GroupCreate(ctx, testActor(), GroupCreateRequest{GroupName: "Bad Name", ConfirmDanger: true}); asErrCode(err) != "SEC_001" {
		t.Fatalf("err = %v, want SEC_001", err)
	}
	if _, err := e.svc.GroupCreate(ctx, testActor(), GroupCreateRequest{GroupName: "alice", ConfirmDanger: true}); asErrCode(err) != "SEC_029" {
		t.Fatalf("err = %v, want SEC_029", err)
	}
	if _, err := e.svc.GroupCreate(ctx, testActor(), GroupCreateRequest{GroupName: "qa"}); asErrCode(err) != "SEC_004" {
		t.Fatalf("err = %v, want SEC_004", err)
	}
	e.runner.runFn = func(name string, args []string) (string, error) {
		if name == "groupadd" && len(args) == 1 {
			gr, _ := e.fs.content(groupFile)
			switch args[0] {
			case "qa":
				e.fs.putFile(groupFile, []byte(gr+"qa:x:2001:\n"), 0o644, 0, 0)
			case "sysfoo":
				e.fs.putFile(groupFile, []byte(gr+"sysfoo:x:500:\n"), 0o644, 0, 0)
			}
			return "", nil
		}
		if name == "groupdel" {
			gr, _ := e.fs.content(groupFile)
			var kept []string
			for _, line := range strings.Split(gr, "\n") {
				if !strings.HasPrefix(line, args[0]+":") && line != "" {
					kept = append(kept, line)
				}
			}
			e.fs.putFile(groupFile, []byte(strings.Join(kept, "\n")+"\n"), 0o644, 0, 0)
			return "", nil
		}
		return "", errors.New("unexpected " + cmdKey(name, args))
	}
	created, err := e.svc.GroupCreate(ctx, testActor(), GroupCreateRequest{GroupName: "qa", ConfirmDanger: true})
	if err != nil {
		t.Fatalf("GroupCreate: %v", err)
	}
	if created.Group.Name != "qa" || created.Group.GID != 2001 || created.Group.IsSystem {
		t.Fatalf("created = %+v", created.Group)
	}
	if _, ok := e.audit.find(AuditActionSystemGroupCreated); !ok {
		t.Fatal("expected system_group_created audit")
	}
	// 系统 GID 分配 → 尽力 groupdel 回滚 + SEC_031 reason=system_gid_allocated。
	_, err = e.svc.GroupCreate(ctx, testActor(), GroupCreateRequest{GroupName: "sysfoo", ConfirmDanger: true})
	if asErrCode(err) != "SEC_031" || asErrData(err)["reason"] != "system_gid_allocated" {
		t.Fatalf("err = %v data=%#v", err, asErrData(err))
	}
	foundDel := false
	for _, c := range e.runner.calls {
		if c.Name == "groupdel" {
			foundDel = true
		}
	}
	if !foundDel {
		t.Fatal("expected rollback groupdel call")
	}

	// 删除：系统组 → SEC_028；非空 → SEC_030 not_empty；主组 → SEC_030 primary_group。
	if _, err := e.svc.GroupDelete(ctx, testActor(), GroupDeleteRequest{GroupName: "sudo", ConfirmDanger: true}); asErrCode(err) != "SEC_028" {
		t.Fatalf("err = %v, want SEC_028", err)
	}
	_, err = e.svc.GroupDelete(ctx, testActor(), GroupDeleteRequest{GroupName: "devops", ConfirmDanger: true})
	if asErrCode(err) != "SEC_030" || asErrData(err)["reason"] != "not_empty" {
		t.Fatalf("err = %v data=%#v", err, asErrData(err))
	}
	_, err = e.svc.GroupDelete(ctx, testActor(), GroupDeleteRequest{GroupName: "alice", ConfirmDanger: true})
	if asErrCode(err) != "SEC_030" || asErrData(err)["reason"] != "primary_group" {
		t.Fatalf("err = %v data=%#v", err, asErrData(err))
	}
	if _, err := e.svc.GroupDelete(ctx, testActor(), GroupDeleteRequest{GroupName: "ghost", ConfirmDanger: true}); asErrCode(err) != "SEC_027" {
		t.Fatalf("err = %v, want SEC_027", err)
	}
	if _, err := e.svc.GroupDelete(ctx, testActor(), GroupDeleteRequest{GroupName: "qa", ConfirmDanger: true}); err != nil {
		t.Fatalf("GroupDelete qa: %v", err)
	}
	if _, ok := e.audit.find(AuditActionSystemGroupDeleted); !ok {
		t.Fatal("expected system_group_deleted audit")
	}
}

func TestGroupMembers(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	// 组校验：系统组 → SEC_028；用户保护 → SEC_024。
	if _, err := e.svc.GroupAddMember(ctx, testActor(), GroupMemberRequest{GroupName: "sudo", Username: "alice", ConfirmDanger: true}); asErrCode(err) != "SEC_028" {
		t.Fatalf("err = %v, want SEC_028", err)
	}
	if _, err := e.svc.GroupAddMember(ctx, testActor(), GroupMemberRequest{GroupName: "devops", Username: "sshd", ConfirmDanger: true}); asErrCode(err) != "SEC_024" {
		t.Fatalf("err = %v, want SEC_024", err)
	}
	if _, err := e.svc.GroupAddMember(ctx, testActor(), GroupMemberRequest{GroupName: "devops", Username: "bob"}); asErrCode(err) != "SEC_004" {
		t.Fatalf("err = %v, want SEC_004", err)
	}
	// 伪 gpasswd：维护 group 文件成员列表。
	e.runner.runFn = func(name string, args []string) (string, error) {
		if name != "gpasswd" {
			return "", errors.New("unexpected " + name)
		}
		flag, user, group := args[0], args[1], args[2]
		if flag != "-a" && flag != "-d" {
			return "", errors.New("unexpected flag")
		}
		gr, _ := e.fs.content(groupFile)
		lines := strings.Split(gr, "\n")
		for i, line := range lines {
			parts := strings.Split(line, ":")
			if len(parts) == 4 && parts[0] == group {
				members := []string{}
				for _, m := range strings.Split(parts[3], ",") {
					if m != "" && m != user {
						members = append(members, m)
					}
				}
				if flag == "-a" {
					members = append(members, user)
				}
				parts[3] = strings.Join(members, ",")
				lines[i] = strings.Join(parts, ":")
			}
		}
		e.fs.putFile(groupFile, []byte(strings.Join(lines, "\n")), 0o644, 0, 0)
		return "", nil
	}
	res, err := e.svc.GroupAddMember(ctx, testActor(), GroupMemberRequest{GroupName: "devops", Username: "bob", ConfirmDanger: true})
	if err != nil || !res.Changed {
		t.Fatalf("add bob = %+v err=%v", res, err)
	}
	// 幂等：已是成员 → changed=false。
	res2, err := e.svc.GroupAddMember(ctx, testActor(), GroupMemberRequest{GroupName: "devops", Username: "bob", ConfirmDanger: true})
	if err != nil || res2.Changed {
		t.Fatalf("add bob again = %+v err=%v", res2, err)
	}
	// 移除成员。
	res3, err := e.svc.GroupRemoveMember(ctx, testActor(), GroupMemberRequest{GroupName: "devops", Username: "alice", ConfirmDanger: true})
	if err != nil || !res3.Changed {
		t.Fatalf("remove alice = %+v err=%v", res3, err)
	}
	// 移除主组成员 → SEC_030 primary_group。
	_, err = e.svc.GroupRemoveMember(ctx, testActor(), GroupMemberRequest{GroupName: "alice", Username: "alice", ConfirmDanger: true})
	if asErrCode(err) != "SEC_030" || asErrData(err)["reason"] != "primary_group" {
		t.Fatalf("err = %v data=%#v", err, asErrData(err))
	}
	if _, ok := e.audit.find(AuditActionSystemGroupMemberAdded); !ok {
		t.Fatal("expected system_group_member_added audit")
	}
	if _, ok := e.audit.find(AuditActionSystemGroupMemberRemoved); !ok {
		t.Fatal("expected system_group_member_removed audit")
	}
}
