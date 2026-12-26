package serversecurity

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestSudoersRenderAndParse(t *testing.T) {
	content := renderSudoersContent("user", "alice", false, []string{"/usr/bin/systemctl", "/usr/bin/apt-get"}, true)
	want := "# dougong: managed sudoers\nalice ALL=(ALL) NOPASSWD: /usr/bin/systemctl, /usr/bin/apt-get\n"
	if content != want {
		t.Fatalf("content = %q, want %q", content, want)
	}
	managed, grants, parseErr := parseSudoersContent(content)
	if !managed || parseErr != "" || len(grants) != 1 {
		t.Fatalf("parsed managed=%v grants=%+v err=%q", managed, grants, parseErr)
	}
	g := grants[0]
	if g.PrincipalType != "user" || g.Principal != "alice" || !g.Nopasswd || g.CommandsAll || len(g.Commands) != 2 {
		t.Fatalf("grant = %+v", g)
	}
	group := renderSudoersContent("group", "devops", true, nil, false)
	if group != "# dougong: managed sudoers\n%devops ALL=(ALL) ALL\n" {
		t.Fatalf("group content = %q", group)
	}
	managed2, grants2, err2 := parseSudoersContent(group)
	if !managed2 || err2 != "" || len(grants2) != 1 || grants2[0].PrincipalType != "group" || !grants2[0].CommandsAll || grants2[0].Commands == nil {
		t.Fatalf("group parsed = %+v", grants2)
	}
	// 非管理文件、Defaults 忽略、无法解析行记 parseError。
	ext := "Defaults env_reset\n# comment\n%ops ALL=(ALL) /usr/bin/journalctl\nbad line here\n"
	managed3, grants3, err3 := parseSudoersContent(ext)
	if managed3 || err3 == "" || len(grants3) != 1 || grants3[0].Principal != "ops" {
		t.Fatalf("external parsed managed=%v grants=%+v err=%q", managed3, grants3, err3)
	}
}

func TestSudoList(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	e.fs.putFile("/etc/sudoers.d/dougong-user-alice",
		[]byte(renderSudoersContent("user", "alice", false, []string{"/usr/bin/systemctl"}, true)), 0o440, 0, 0)
	e.fs.putFile("/etc/sudoers.d/legacy-ops",
		[]byte("%devops ALL=(ALL) /usr/bin/journalctl\n"), 0o440, 0, 0)
	e.fs.putSymlink("/etc/sudoers.d/symlinked", "/etc/passwd")
	e.fs.putFile("/etc/sudoers.d/broken", []byte("not a sudoers line\n"), 0o440, 0, 0)
	e.fs.putFile("/etc/sudoers.d/huge", []byte(strings.Repeat("x", SudoersMaxFileBytes+1)), 0o440, 0, 0)

	res, err := e.svc.SudoList(ctx)
	if err != nil {
		t.Fatalf("SudoList: %v", err)
	}
	if !res.DirAvailable || len(res.Items) != 4 {
		t.Fatalf("items = %d: %+v", len(res.Items), res.Items)
	}
	byName := map[string]SudoFileItem{}
	for _, it := range res.Items {
		byName[it.FileName] = it
	}
	if _, ok := byName["symlinked"]; ok {
		t.Fatal("symlink file must be skipped")
	}
	managed := byName["dougong-user-alice"]
	if !managed.Managed || managed.Mode == nil || *managed.Mode != "0440" || managed.Owner == nil || *managed.Owner != "root:root" {
		t.Fatalf("managed item = %+v", managed)
	}
	if managed.Grants == nil || len(managed.Grants) != 1 || !managed.Grants[0].Nopasswd {
		t.Fatalf("managed grants = %+v", managed.Grants)
	}
	ext := byName["legacy-ops"]
	if ext.Managed || ext.Grants == nil || len(ext.Grants) != 1 || ext.Grants[0].PrincipalType != "group" {
		t.Fatalf("external item = %+v", ext)
	}
	broken := byName["broken"]
	if broken.ParseError == nil || broken.Grants != nil {
		t.Fatalf("broken item = %+v", broken)
	}
	huge := byName["huge"]
	if huge.ParseError == nil || *huge.ParseError != "file_too_large" || huge.Grants != nil {
		t.Fatalf("huge item = %+v", huge)
	}
}

func TestSudoSaveValidationAndWriteChain(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	e.runner.set("visudo -cf /etc/sudoers.d/dougong-user-alice.dougong.tmp", "", nil)
	e.runner.set("visudo -c", "", nil)

	bad := []struct {
		req  SudoSaveRequest
		code string
	}{
		{SudoSaveRequest{PrincipalType: "other", Principal: "alice", Commands: jsonRaw(`"ALL"`), ConfirmDanger: true}, "SEC_001"},
		{SudoSaveRequest{PrincipalType: "user", Principal: "Alice", Commands: jsonRaw(`"ALL"`), ConfirmDanger: true}, "SEC_001"},
		{SudoSaveRequest{PrincipalType: "user", Principal: "alice", Commands: jsonRaw(`"all"`), ConfirmDanger: true}, "SEC_001"},
		{SudoSaveRequest{PrincipalType: "user", Principal: "alice", Commands: jsonRaw(`["systemctl"]`), ConfirmDanger: true}, "SEC_001"},
		{SudoSaveRequest{PrincipalType: "user", Principal: "alice", Commands: jsonRaw(`[]`), ConfirmDanger: true}, "SEC_001"},
		{SudoSaveRequest{PrincipalType: "user", Principal: "ghost", Commands: jsonRaw(`"ALL"`), ConfirmDanger: true}, "SEC_034"},
		{SudoSaveRequest{PrincipalType: "group", Principal: "ghostgrp", Commands: jsonRaw(`"ALL"`), ConfirmDanger: true}, "SEC_034"},
		{SudoSaveRequest{PrincipalType: "user", Principal: "alice", Commands: jsonRaw(`"ALL"`)}, "SEC_004"},
	}
	for _, tc := range bad {
		_, err := e.svc.SudoSave(ctx, testActor(), tc.req)
		if asErrCode(err) != tc.code {
			t.Fatalf("req %+v: err = %v, want %s", tc.req, err, tc.code)
		}
	}
	// commands 非法含 data.reason=invalid_commands。
	_, err := e.svc.SudoSave(ctx, testActor(), SudoSaveRequest{
		PrincipalType: "user", Principal: "alice", Commands: jsonRaw(`["systemctl"]`), ConfirmDanger: true,
	})
	if errReason(err) != "invalid_commands" {
		t.Fatalf("reason = %q, want invalid_commands (err=%v)", errReason(err), err)
	}

	// 外部维护同名文件（无标记）→ SEC_032。
	e.fs.putFile("/etc/sudoers.d/dougong-user-bob", []byte("bob ALL=(ALL) ALL\n"), 0o440, 0, 0)
	_, err = e.svc.SudoSave(ctx, testActor(), SudoSaveRequest{
		PrincipalType: "user", Principal: "bob", Commands: jsonRaw(`"ALL"`), ConfirmDanger: true,
	})
	if asErrCode(err) != "SEC_032" {
		t.Fatalf("err = %v, want SEC_032", err)
	}

	// 新建面板管理文件。
	req := SudoSaveRequest{
		PrincipalType: "user", Principal: "alice", Commands: jsonRaw(`["/usr/bin/systemctl"]`),
		Nopasswd: true, ConfirmDanger: true,
	}
	res, err := e.svc.SudoSave(ctx, testActor(), req)
	if err != nil {
		t.Fatalf("SudoSave: %v", err)
	}
	if res.FileName != "dougong-user-alice" || !res.Created || !res.Changed {
		t.Fatalf("result = %+v", res)
	}
	content, _ := e.fs.content("/etc/sudoers.d/dougong-user-alice")
	if content != "# dougong: managed sudoers\nalice ALL=(ALL) NOPASSWD: /usr/bin/systemctl\n" {
		t.Fatalf("file content = %q", content)
	}
	if res.File.Managed != true || res.File.Grants == nil || len(res.File.Grants) != 1 {
		t.Fatalf("file item = %+v", res.File)
	}
	if _, ok := e.fs.content("/etc/sudoers.d/dougong-user-alice.dougong.tmp"); ok {
		t.Fatal("temp file must be removed after rename")
	}
	if _, ok := e.audit.find(AuditActionSudoGrantCreated); !ok {
		t.Fatal("expected sudo_grant_created audit")
	}
	// 重复相同内容 → changed=false created=false，不记新审计。
	before := e.audit.count()
	res2, err := e.svc.SudoSave(ctx, testActor(), req)
	if err != nil {
		t.Fatalf("idempotent SudoSave: %v", err)
	}
	if res2.Created || res2.Changed || e.audit.count() != before {
		t.Fatalf("idempotent result = %+v", res2)
	}
	// 更新内容 → sudo_grant_updated。
	req.Nopasswd = false
	res3, err := e.svc.SudoSave(ctx, testActor(), req)
	if err != nil {
		t.Fatalf("update SudoSave: %v", err)
	}
	if res3.Created || !res3.Changed {
		t.Fatalf("update result = %+v", res3)
	}
	if _, ok := e.audit.find(AuditActionSudoGrantUpdated); !ok {
		t.Fatal("expected sudo_grant_updated audit")
	}
}

func TestSudoSaveRollbackPaths(t *testing.T) {
	ctx := context.Background()
	// visudo -cf 失败：临时文件删除，正式文件未动 → SEC_007。
	e := newTestEnv(t)
	e.runner.set("visudo -cf /etc/sudoers.d/dougong-group-devops.dougong.tmp", "syntax error\n", errors.New("exit status 1"))
	_, err := e.svc.SudoSave(ctx, testActor(), SudoSaveRequest{
		PrincipalType: "group", Principal: "devops", Commands: jsonRaw(`"ALL"`), ConfirmDanger: true,
	})
	if asErrCode(err) != "SEC_007" || asErrData(err)["target"] != "sudoers" {
		t.Fatalf("err = %v data=%#v", err, asErrData(err))
	}
	if _, ok := e.fs.content("/etc/sudoers.d/dougong-group-devops"); ok {
		t.Fatal("target must not exist after visudo -cf failure")
	}
	if _, ok := e.fs.content("/etc/sudoers.d/dougong-group-devops.dougong.tmp"); ok {
		t.Fatal("temp file must be removed after visudo -cf failure")
	}

	// visudo -c 失败：恢复既有文件 → SEC_007。
	e2 := newTestEnv(t)
	orig := renderSudoersContent("group", "devops", true, nil, false)
	e2.fs.putFile("/etc/sudoers.d/dougong-group-devops", []byte(orig), 0o440, 0, 0)
	e2.runner.set("visudo -cf /etc/sudoers.d/dougong-group-devops.dougong.tmp", "", nil)
	// 第一次 visudo -c 失败，恢复后的重校验调用用 runFn 控制。
	calls := 0
	e2.runner.outputs["visudo -c"] = cmdResp{out: "", err: nil}
	delete(e2.runner.outputs, "visudo -c")
	e2.runner.runFn = func(name string, args []string) (string, error) {
		if name == "visudo" && len(args) == 1 && args[0] == "-c" {
			calls++
			if calls == 1 {
				return "visudo: /etc/sudoers: syntax error\n", errors.New("exit status 1")
			}
			return "", nil
		}
		return "", errors.New("unexpected " + cmdKey(name, args))
	}
	_, err = e2.svc.SudoSave(ctx, testActor(), SudoSaveRequest{
		PrincipalType: "group", Principal: "devops", Commands: jsonRaw(`["/usr/bin/journalctl"]`), ConfirmDanger: true,
	})
	if asErrCode(err) != "SEC_007" {
		t.Fatalf("err = %v, want SEC_007", err)
	}
	after, _ := e2.fs.content("/etc/sudoers.d/dougong-group-devops")
	if after != orig {
		t.Fatalf("file must be restored: %q", after)
	}
}

func TestSudoDelete(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	e.fs.putFile("/etc/sudoers.d/dougong-user-alice",
		[]byte(renderSudoersContent("user", "alice", true, nil, false)), 0o440, 0, 0)
	e.fs.putFile("/etc/sudoers.d/legacy-ops", []byte("%ops ALL=(ALL) ALL\n"), 0o440, 0, 0)
	e.runner.set("visudo -c", "", nil)

	if _, err := e.svc.SudoDelete(ctx, testActor(), SudoDeleteRequest{FileName: "../x", ConfirmDanger: true}); asErrCode(err) != "SEC_001" {
		t.Fatalf("err = %v, want SEC_001", err)
	}
	if _, err := e.svc.SudoDelete(ctx, testActor(), SudoDeleteRequest{FileName: "ghost", ConfirmDanger: true}); asErrCode(err) != "SEC_033" {
		t.Fatalf("err = %v, want SEC_033", err)
	}
	if _, err := e.svc.SudoDelete(ctx, testActor(), SudoDeleteRequest{FileName: "legacy-ops", ConfirmDanger: true}); asErrCode(err) != "SEC_032" {
		t.Fatalf("err = %v, want SEC_032", err)
	}
	if _, err := e.svc.SudoDelete(ctx, testActor(), SudoDeleteRequest{FileName: "dougong-user-alice"}); asErrCode(err) != "SEC_004" {
		t.Fatalf("err = %v, want SEC_004", err)
	}
	res, err := e.svc.SudoDelete(ctx, testActor(), SudoDeleteRequest{FileName: "dougong-user-alice", ConfirmDanger: true})
	if err != nil {
		t.Fatalf("SudoDelete: %v", err)
	}
	if !res.Deleted {
		t.Fatalf("result = %+v", res)
	}
	if _, ok := e.fs.content("/etc/sudoers.d/dougong-user-alice"); ok {
		t.Fatal("file must be removed")
	}
	if _, ok := e.audit.find(AuditActionSudoGrantDeleted); !ok {
		t.Fatal("expected sudo_grant_deleted audit")
	}

	// visudo -c 失败 → 恢复文件 + SEC_007。
	e2 := newTestEnv(t)
	content := renderSudoersContent("user", "alice", true, nil, false)
	e2.fs.putFile("/etc/sudoers.d/dougong-user-alice", []byte(content), 0o440, 0, 0)
	e2.runner.set("visudo -c", "syntax error\n", errors.New("exit status 1"))
	_, err = e2.svc.SudoDelete(ctx, testActor(), SudoDeleteRequest{FileName: "dougong-user-alice", ConfirmDanger: true})
	if asErrCode(err) != "SEC_007" {
		t.Fatalf("err = %v, want SEC_007", err)
	}
	restored, ok := e2.fs.content("/etc/sudoers.d/dougong-user-alice")
	if !ok || restored != content {
		t.Fatalf("file must be restored after visudo -c failure: %q", restored)
	}
}

func TestSudoDirUnavailable(t *testing.T) {
	e := newTestEnv(t, withSeedFS(func(m *memFS) {
		_ = m.RemoveAll("/etc/sudoers.d")
	}))
	ctx := context.Background()
	list, err := e.svc.SudoList(ctx)
	if err != nil || list.DirAvailable || len(list.Items) != 0 {
		t.Fatalf("list = %+v err=%v", list, err)
	}
	_, err = e.svc.SudoSave(ctx, testActor(), SudoSaveRequest{
		PrincipalType: "user", Principal: "alice", Commands: jsonRaw(`"ALL"`), ConfirmDanger: true,
	})
	if asErrCode(err) != "SEC_032" || asErrData(err)["reason"] != "dir_unavailable" {
		t.Fatalf("err = %v data=%#v", err, asErrData(err))
	}
}
