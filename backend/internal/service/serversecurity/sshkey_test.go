package serversecurity

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"strings"
	"testing"
)

// makeTestPublicKey 构造合法格式的测试公钥（算法名 + 随机负载）。
func makeTestPublicKey(ktype, comment string) (line string, fingerprint string) {
	blob := make([]byte, 0, 64)
	var l [4]byte
	binary.BigEndian.PutUint32(l[:], uint32(len(ktype)))
	blob = append(blob, l[:]...)
	blob = append(blob, []byte(ktype)...)
	blob = append(blob, []byte("test-key-payload-"+ktype+"-"+comment)...)
	b64 := base64.StdEncoding.EncodeToString(blob)
	sum := sha256.Sum256(blob)
	fp := "SHA256:" + base64.RawStdEncoding.EncodeToString(sum[:])
	line = ktype + " " + b64
	if comment != "" {
		line += " " + comment
	}
	return line, fp
}

func TestParsePublicKeyForAdd(t *testing.T) {
	valid, fp := makeTestPublicKey("ssh-ed25519", "alice@example.com")
	pk, err := parsePublicKeyForAdd(valid)
	if err != nil {
		t.Fatalf("valid key rejected: %v", err)
	}
	if pk.Type != "ssh-ed25519" || pk.Fingerprint != fp || pk.Comment != "alice@example.com" {
		t.Fatalf("parsed = %+v", pk)
	}
	if len(pk.Normalized) == 0 || strings.Contains(pk.Normalized, "\n") {
		t.Fatalf("normalized = %q", pk.Normalized)
	}

	long := "ssh-ed25519 " + strings.Repeat("A", 4100)
	cases := []struct {
		name   string
		raw    string
		reason string
	}{
		{"too long", long, "too_long"},
		{"multiline", valid + "\n" + valid, "invalid_format"},
		{"garbage", "not-a-key", "invalid_format"},
		{"cert", "ssh-rsa-cert-v01@openssh.com AAAA", "cert_not_allowed"},
		{"ssh-dss", "ssh-dss AAAA", "unsupported_type"},
		{"unsupported", "ssh-foo AAAA", "unsupported_type"},
		{"options", `command="echo hi" ` + valid, "options_not_allowed"},
		{"bad base64", "ssh-ed25519 !!!!", "invalid_format"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, e := parsePublicKeyForAdd(tc.raw)
			if e == nil || e.Symbol() != "SEC_014" {
				t.Fatalf("err = %v, want SEC_014", e)
			}
			if got := asErrData(e)["reason"]; got != tc.reason {
				t.Fatalf("reason = %v, want %s", got, tc.reason)
			}
		})
	}
}

func TestSshKeyListAndPermissions(t *testing.T) {
	e := newTestEnv(t)
	rootKey, rootFP := makeTestPublicKey("ssh-ed25519", "admin@example.com")
	e.fs.putFile("/root/.ssh/authorized_keys", []byte("# comment\n\n"+rootKey+"\n"), 0o600, 0, 0)
	// alice：.ssh 755、authorized_keys 644、属主 root（不合规）。
	e.fs.putDir("/home/alice/.ssh", 0o755, 0, 0)
	aliceKey, _ := makeTestPublicKey("ssh-rsa", "alice@example.com")
	e.fs.putFile("/home/alice/.ssh/authorized_keys", []byte(aliceKey+"\n"), 0o644, 0, 0)
	// bob：无 .ssh → 合规。

	res, err := e.svc.SshKeyList(context.Background(), "")
	if err != nil {
		t.Fatalf("SshKeyList: %v", err)
	}
	if len(res.Users) != 3 { // root, alice, bob（sshd/nobody 不可管理）
		t.Fatalf("users = %d: %+v", len(res.Users), res.Users)
	}
	byName := map[string]SshKeyUser{}
	for _, u := range res.Users {
		byName[u.User] = u
	}
	root := byName["root"]
	if len(root.Keys) != 1 || root.Keys[0].Fingerprint != rootFP || root.Keys[0].Line != 3 || root.Keys[0].Comment != "admin@example.com" {
		t.Fatalf("root keys = %+v", root.Keys)
	}
	if !root.Permission.Compliant || !root.Permission.OwnerOK || root.Permission.SshDirMode == nil || *root.Permission.SshDirMode != "700" {
		t.Fatalf("root permission = %+v", root.Permission)
	}
	alice := byName["alice"]
	if alice.Permission.Compliant || alice.Permission.OwnerOK {
		t.Fatalf("alice permission = %+v, want non-compliant", alice.Permission)
	}
	if alice.Permission.SshDirMode == nil || *alice.Permission.SshDirMode != "755" ||
		alice.Permission.AuthorizedKeysMode == nil || *alice.Permission.AuthorizedKeysMode != "644" {
		t.Fatalf("alice modes = %+v", alice.Permission)
	}
	bob := byName["bob"]
	if !bob.Permission.Compliant || bob.Permission.SshDirExists {
		t.Fatalf("bob permission = %+v", bob.Permission)
	}

	// 指定用户过滤：系统账号 → SEC_024；不存在 → SEC_023。
	if _, err := e.svc.SshKeyList(context.Background(), "sshd"); asErrCode(err) != "SEC_024" {
		t.Fatalf("err = %v, want SEC_024", err)
	}
	if _, err := e.svc.SshKeyList(context.Background(), "ghost"); asErrCode(err) != "SEC_023" {
		t.Fatalf("err = %v, want SEC_023", err)
	}
}

func TestSshKeyAddDelete(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	keyLine, fp := makeTestPublicKey("ssh-ed25519", "alice@example.com")

	// 未确认 → SEC_004。
	_, err := e.svc.SshKeyAdd(ctx, testActor(), SshKeyAddRequest{User: "alice", PublicKey: keyLine})
	if asErrCode(err) != "SEC_004" {
		t.Fatalf("err = %v, want SEC_004", err)
	}
	// 受保护账号 → SEC_024（先于确认）。
	if _, err := e.svc.SshKeyAdd(ctx, testActor(), SshKeyAddRequest{User: "sshd", PublicKey: keyLine, ConfirmDanger: true}); asErrCode(err) != "SEC_024" {
		t.Fatalf("err = %v, want SEC_024", err)
	}
	res, err := e.svc.SshKeyAdd(ctx, testActor(), SshKeyAddRequest{User: "alice", PublicKey: keyLine, ConfirmDanger: true})
	if err != nil {
		t.Fatalf("SshKeyAdd: %v", err)
	}
	if !res.Added || res.Key.Fingerprint != fp || res.Key.Line != 1 || res.Key.Comment != "alice@example.com" {
		t.Fatalf("result = %+v", res)
	}
	if !res.Permission.Compliant || res.Permission.SshDirMode == nil || *res.Permission.SshDirMode != "700" ||
		res.Permission.AuthorizedKeysMode == nil || *res.Permission.AuthorizedKeysMode != "600" {
		t.Fatalf("permission = %+v", res.Permission)
	}
	if _, ok := e.audit.find(AuditActionSSHKeyAdded); !ok {
		t.Fatal("expected ssh_key_added audit")
	}
	// 同指纹重复 → SEC_015。
	if _, err := e.svc.SshKeyAdd(ctx, testActor(), SshKeyAddRequest{User: "alice", PublicKey: keyLine, ConfirmDanger: true}); asErrCode(err) != "SEC_015" {
		t.Fatalf("duplicate err = %v, want SEC_015", err)
	}
	// 第二把不同公钥 → 行号 2。
	key2, _ := makeTestPublicKey("ssh-ed25519", "second@example.com")
	res2, err := e.svc.SshKeyAdd(ctx, testActor(), SshKeyAddRequest{User: "alice", PublicKey: key2, ConfirmDanger: true})
	if err != nil {
		t.Fatalf("SshKeyAdd second: %v", err)
	}
	if res2.Key.Line != 2 {
		t.Fatalf("second line = %d, want 2", res2.Key.Line)
	}
	// 删除第一把。
	del, err := e.svc.SshKeyDelete(ctx, testActor(), SshKeyDeleteRequest{User: "alice", Fingerprint: fp, ConfirmDanger: true})
	if err != nil {
		t.Fatalf("SshKeyDelete: %v", err)
	}
	if !del.Deleted || del.RemainingCount != 1 {
		t.Fatalf("delete result = %+v", del)
	}
	if _, ok := e.audit.find(AuditActionSSHKeyDeleted); !ok {
		t.Fatal("expected ssh_key_deleted audit")
	}
	// 删除不存在指纹 → SEC_016；非法指纹 → SEC_001。
	if _, err := e.svc.SshKeyDelete(ctx, testActor(), SshKeyDeleteRequest{User: "alice", Fingerprint: fp, ConfirmDanger: true}); asErrCode(err) != "SEC_016" {
		t.Fatalf("err = %v, want SEC_016", err)
	}
	if _, err := e.svc.SshKeyDelete(ctx, testActor(), SshKeyDeleteRequest{User: "alice", Fingerprint: "bad", ConfirmDanger: true}); asErrCode(err) != "SEC_001" {
		t.Fatalf("err = %v, want SEC_001", err)
	}
	content, _ := e.fs.content("/home/alice/.ssh/authorized_keys")
	if strings.Contains(content, "alice@example.com") || !strings.Contains(content, "second@example.com") {
		t.Fatalf("authorized_keys after delete = %q", content)
	}
}

func TestSshKeySymlinkBlocked(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	e.fs.putSymlink("/home/alice/.ssh", "/etc")
	keyLine, _ := makeTestPublicKey("ssh-ed25519", "")
	if _, err := e.svc.SshKeyAdd(ctx, testActor(), SshKeyAddRequest{User: "alice", PublicKey: keyLine, ConfirmDanger: true}); asErrCode(err) != "SEC_017" {
		t.Fatalf("err = %v, want SEC_017", err)
	}
	list, err := e.svc.SshKeyList(ctx, "alice")
	if err != nil {
		t.Fatalf("SshKeyList: %v", err)
	}
	if !list.Users[0].Permission.SymlinkBlocked || list.Users[0].Error == nil {
		t.Fatalf("alice list = %+v", list.Users[0])
	}
}

func TestSshKeyFixPermissions(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	e.fs.putDir("/home/alice/.ssh", 0o755, 0, 0)
	e.fs.putFile("/home/alice/.ssh/authorized_keys", []byte("x\n"), 0o644, 0, 0)
	e.fs.putSymlink("/home/bob/.ssh", "/etc")

	if _, err := e.svc.SshKeyFixPermissions(ctx, testActor(), SshKeyFixRequest{}); asErrCode(err) != "SEC_004" {
		t.Fatalf("err = %v, want SEC_004", err)
	}
	res, err := e.svc.SshKeyFixPermissions(ctx, testActor(), SshKeyFixRequest{ConfirmDanger: true})
	if err != nil {
		t.Fatalf("SshKeyFixPermissions: %v", err)
	}
	if !res.Changed || len(res.Fixed) != 1 || res.Fixed[0].User != "alice" {
		t.Fatalf("result = %+v", res)
	}
	changes := strings.Join(res.Fixed[0].Changes, ",")
	if !strings.Contains(changes, "ssh_dir_mode:755->700") || !strings.Contains(changes, "authorized_keys_mode:644->600") ||
		!strings.Contains(changes, "owner:alice:alice") {
		t.Fatalf("changes = %v", res.Fixed[0].Changes)
	}
	if len(res.Skipped) != 1 || res.Skipped[0].User != "bob" || res.Skipped[0].Reason != "symlink_or_invalid" {
		t.Fatalf("skipped = %+v", res.Skipped)
	}
	if _, ok := e.audit.find(AuditActionSSHKeyPermissionFixed); !ok {
		t.Fatal("expected ssh_key_permission_fixed audit")
	}
	// 再次执行：已合规（bob 仍符号链接 skipped）→ changed=false。
	res2, err := e.svc.SshKeyFixPermissions(ctx, testActor(), SshKeyFixRequest{User: "alice", ConfirmDanger: true})
	if err != nil {
		t.Fatalf("second fix: %v", err)
	}
	if res2.Changed || len(res2.Fixed) != 0 || len(res2.Skipped) != 0 {
		t.Fatalf("second result = %+v", res2)
	}
}
