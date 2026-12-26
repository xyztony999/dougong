package dbmgmt

import (
	"context"
	"errors"
	"net"
	"testing"

	storedb "github.com/dougong/dougong/backend/internal/store/dbmgmt"
)

// TestExternalInstanceRegistryOHS 覆盖 B.2-4：外部实例登记（凭据密文落库、
// 幂等、三态结果）与移除仅撤销本次新建档案（不动既有纳管）。
func TestExternalInstanceRegistryOHS(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t)
	env.svc.SetDataDir(t.TempDir())

	reg := ExternalInstanceRegistration{
		Engine:      storedb.EngineMySQL,
		ConnMode:    storedb.ConnModeTCP,
		Host:        "127.0.0.1",
		Port:        3307,
		Version:     "8.0.36",
		DataDir:     "/www/server/data",
		DisplayName: "MySQL 127.0.0.1:3307",
		Source:      "external_bt",
		Credentials: &ExternalInstanceCredentials{Username: "root", Password: "bt-secret"},
	}
	res, err := env.svc.RegisterExternalInstance(ctx, reg)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if res.Status != InstanceStatusRegistered || res.InstanceID <= 0 {
		t.Fatalf("register result = %+v", res)
	}
	if env.mysql.lastCreds.Username != "root" || env.mysql.lastCreds.Password != "bt-secret" {
		t.Fatalf("ping creds = %+v", env.mysql.lastCreds)
	}
	key := BuildIdentityKey(storedb.EngineMySQL, storedb.ConnModeTCP, "", "127.0.0.1", 3307)
	row, err := env.svc.store.Instance().GetByIdentity(ctx, key)
	if err != nil || row == nil {
		t.Fatalf("registered row = %+v err=%v", row, err)
	}
	if row.CredCipher == nil || *row.CredCipher == "bt-secret" {
		t.Fatalf("credential must be encrypted at rest, cipher=%v", row.CredCipher)
	}
	if dec, derr := env.vault.Decrypt(*row.CredCipher); derr != nil || dec != "bt-secret" {
		t.Fatalf("decrypt cipher = %q err=%v", dec, derr)
	}

	// 幂等：同 identity 已登记且有凭据 → already_exists（同一 ID）。
	res2, err := env.svc.RegisterExternalInstance(ctx, reg)
	if err != nil || res2.Status != InstanceStatusAlreadyExists || res2.InstanceID != res.InstanceID {
		t.Fatalf("second register = %+v err=%v", res2, err)
	}

	// 连接验证失败 → unreachable（不写无效凭据）。
	env.mysql.pingErr = errors.New("auth failed")
	regFail := reg
	regFail.Port = 3308
	resFail, err := env.svc.RegisterExternalInstance(ctx, regFail)
	if err != nil || resFail.Status != InstanceStatusUnreachable {
		t.Fatalf("unreachable register = %+v err=%v", resFail, err)
	}
	if rowBad, _ := env.svc.store.Instance().GetByIdentity(ctx, BuildIdentityKey(storedb.EngineMySQL, storedb.ConnModeTCP, "", "127.0.0.1", 3308)); rowBad != nil {
		t.Fatalf("unreachable instance should not be registered: %+v", rowBad)
	}
	env.mysql.pingErr = nil

	// 凭据缺失：可达实例 → credential_missing（登记无凭据档案）；不可达 → unreachable。
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	noCred := ExternalInstanceRegistration{
		Engine: storedb.EngineRedis, ConnMode: storedb.ConnModeTCP,
		Host: "127.0.0.1", Port: port, Version: "7.2.4", Source: "external_bt",
	}
	resNoCred, err := env.svc.RegisterExternalInstance(ctx, noCred)
	if err != nil || resNoCred.Status != InstanceStatusCredentialMissing || resNoCred.InstanceID <= 0 {
		t.Fatalf("credential_missing = %+v err=%v", resNoCred, err)
	}
	closedLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closedPort := closedLn.Addr().(*net.TCPAddr).Port
	closedLn.Close()
	unreach := ExternalInstanceRegistration{
		Engine: storedb.EngineRedis, ConnMode: storedb.ConnModeTCP,
		Host: "127.0.0.1", Port: closedPort, Source: "external_bt",
	}
	resUnreach, err := env.svc.RegisterExternalInstance(ctx, unreach)
	if err != nil || resUnreach.Status != InstanceStatusUnreachable {
		t.Fatalf("unreachable = %+v err=%v", resUnreach, err)
	}

	// 移除：迁移侧传扫描器 canonical 形态（engine:host:port）→ 删除本次新建档案。
	if err := env.svc.RemoveExternalInstanceRegistration(ctx, storedb.EngineMySQL, "mysql:127.0.0.1:3307"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if row, err := env.svc.store.Instance().GetByIdentity(ctx, key); err != nil || row != nil {
		t.Fatalf("row after remove = %+v err=%v", row, err)
	}
	if err := env.svc.RemoveExternalInstanceRegistration(ctx, storedb.EngineMySQL, "mysql:127.0.0.1:3307"); err != nil {
		t.Fatalf("remove idempotent: %v", err)
	}

	// 既有纳管保护：非本次迁移新建的档案（已存在且带凭据）移除为 no-op。
	existing, err := env.svc.RegisterExternalInstance(ctx, ExternalInstanceRegistration{
		Engine: storedb.EngineMySQL, ConnMode: storedb.ConnModeTCP, Host: "127.0.0.1", Port: 3309,
		Credentials: &ExternalInstanceCredentials{Username: "u", Password: "p"},
	})
	if err != nil {
		t.Fatal(err)
	}
	// 模拟既有纳管：清掉迁移台账中的登记记录。
	env.svc.extRegMu.Lock()
	regs, rerr := env.svc.loadExternalRegsLocked()
	if rerr != nil {
		env.svc.extRegMu.Unlock()
		t.Fatal(rerr)
	}
	delete(regs, BuildIdentityKey(storedb.EngineMySQL, storedb.ConnModeTCP, "", "127.0.0.1", 3309))
	if serr := env.svc.saveExternalRegsLocked(regs); serr != nil {
		env.svc.extRegMu.Unlock()
		t.Fatal(serr)
	}
	env.svc.extRegMu.Unlock()
	if err := env.svc.RemoveExternalInstanceRegistration(ctx, storedb.EngineMySQL, "mysql:127.0.0.1:3309"); err != nil {
		t.Fatalf("remove pre-existing: %v", err)
	}
	if row, err := env.svc.store.Instance().GetByID(ctx, existing.InstanceID); err != nil || row == nil {
		t.Fatalf("pre-existing instance must remain: row=%+v err=%v", row, err)
	}
}
