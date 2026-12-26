package dbmgmt

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/dbconn"
	"github.com/dougong/dougong/backend/internal/adapter/dbmysql"
	"github.com/dougong/dougong/backend/internal/store"
	storedb "github.com/dougong/dougong/backend/internal/store/dbmgmt"
)

// ---- v0.7 增量（MongoDumpTarget / ReadyInfo.CredentialsUpdatedAt /
// CredentialChangeNotifier / D-29③ 四写点推进 cred_updated_at）----

// seedMongoSocket 直落一条 socket 形态的可达 mongo 档案（带凭据）。
func (e *testEnv) seedMongoSocket(t *testing.T) *storedb.Instance {
	t.Helper()
	cipher, err := e.vault.Encrypt("secret-old")
	if err != nil {
		t.Fatal(err)
	}
	inst := storedb.Instance{
		IdentityKey: BuildIdentityKey(storedb.EngineMongoDB, storedb.ConnModeSocket, "/tmp/mongodb-27017.sock", "", 0),
		Engine:      storedb.EngineMongoDB, ConnMode: storedb.ConnModeSocket,
		SocketPath: strPtrOf("/tmp/mongodb-27017.sock"),
		ConnState:  storedb.ConnStateReachable,
	}
	if _, err := e.svc.store.Instance().UpsertDiscovered(context.Background(), inst, storedb.ConnStateReachable, nil); err != nil {
		t.Fatal(err)
	}
	row, err := e.svc.store.Instance().GetByIdentity(context.Background(), inst.IdentityKey)
	if err != nil || row == nil {
		t.Fatalf("seed socket: %v %v", row, err)
	}
	tx, err := e.svc.store.BeginTx(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Instance().UpdateCredentials(context.Background(), row.ID, "root", cipher, nil); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	got, _ := e.svc.store.Instance().GetByID(context.Background(), row.ID)
	return got
}

// TestMongoDumpTargetTCPWritesPasswordFile TCP 实例：连接信息 + 0600 临时密码
// 文件（YAML password 项）+ Release 幂等删除。
func TestMongoDumpTargetTCPWritesPasswordFile(t *testing.T) {
	e := newTestEnv(t)
	e.svc.SetDataDir(t.TempDir())
	inst := e.seedInstance(t, storedb.EngineMongoDB)

	target, err := e.svc.MongoDumpTarget(context.Background(), inst.ID)
	if err != nil {
		t.Fatalf("mongo dump target: %v", err)
	}
	if target.Engine != "mongodb" || target.Host != "localhost" || target.Port != 3306 {
		t.Fatalf("connection fields = %+v", target)
	}
	if target.AuthDatabase != "admin" || target.Username != "root" {
		t.Fatalf("auth fields = %+v", target)
	}
	if target.InstanceName != "localhost-3306" {
		t.Fatalf("instanceName = %q", target.InstanceName)
	}
	raw, err := os.ReadFile(target.PasswordFile)
	if err != nil {
		t.Fatalf("read password file: %v", err)
	}
	if !strings.HasPrefix(string(raw), `password: "secret-old"`) {
		t.Fatalf("password file content = %q", string(raw))
	}
	if runtime.GOOS != "windows" {
		st, _ := os.Stat(target.PasswordFile)
		if st.Mode().Perm() != 0o600 {
			t.Fatalf("password file mode = %o, want 600", st.Mode().Perm())
		}
	}
	// Release 幂等：两次调用无错误（文件已删）。
	target.Release()
	target.Release()
	if _, err := os.Stat(target.PasswordFile); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("password file still present: %v", err)
	}
}

// TestMongoDumpTargetSocketRejectedDBM030 socket 形态 mongo → DBM_030
// （data.reason=socket_mode，零文件生成——已裁决不支持，D0 §8.1）。
func TestMongoDumpTargetSocketRejectedDBM030(t *testing.T) {
	e := newTestEnv(t)
	dataDir := t.TempDir()
	e.svc.SetDataDir(dataDir)
	inst := e.seedMongoSocket(t)

	_, err := e.svc.MongoDumpTarget(context.Background(), inst.ID)
	if errCode(t, err) != "DBM_030" {
		t.Fatalf("socket mongo want DBM_030, got %v", err)
	}
	// 零文件生成：专用临时子目录不存在（或为空）。
	entries, _ := os.ReadDir(filepath.Join(dataDir, mongoDumpTempSubdir))
	if len(entries) != 0 {
		t.Fatalf("socket rejection must not create files: %v", entries)
	}
}

// TestMongoDumpTargetPrechain I-05 前置链：引擎不匹配 DBM_018 / 不可达 DBM_003
// / 未配置登录信息 DBM_004。
func TestMongoDumpTargetPrechain(t *testing.T) {
	e := newTestEnv(t)
	e.svc.SetDataDir(t.TempDir())
	ctx := context.Background()

	// mysql 实例走 mongo 前置链 → DBM_018。
	mysql := e.seedInstance(t, storedb.EngineMySQL)
	if _, err := e.svc.MongoDumpTarget(ctx, mysql.ID); errCode(t, err) != "DBM_018" {
		t.Fatalf("mysql on mongo gateway want DBM_018, got %v", err)
	}

	// mongo 档案不可达 → DBM_003（改 conn_state 后还原）。
	mongo := e.seedInstance(t, storedb.EngineMongoDB)
	tx, err := e.svc.store.BeginTx(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Instance().UpdateConnState(ctx, mongo.ID, storedb.ConnStateUnreachable, nil); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.MongoDumpTarget(ctx, mongo.ID); errCode(t, err) != "DBM_003" {
		t.Fatalf("unreachable want DBM_003, got %v", err)
	}
	tx2, _ := e.svc.store.BeginTx(ctx)
	_ = tx2.Instance().UpdateConnState(ctx, mongo.ID, storedb.ConnStateReachable, nil)
	_ = tx2.Commit()
	if _, err := e.svc.MongoDumpTarget(ctx, mongo.ID); err != nil {
		t.Fatalf("restore reachable: %v", err)
	}

	// 未配置登录信息 → DBM_004。
	bare := storedb.Instance{
		IdentityKey: BuildIdentityKey(storedb.EngineMongoDB, storedb.ConnModeTCP, "", "localhost", 27018),
		Engine:      storedb.EngineMongoDB, ConnMode: storedb.ConnModeTCP,
		Host: strPtrOf("localhost"), Port: intPtrOf(27018),
		ConnState: storedb.ConnStateReachable,
	}
	if _, err := e.svc.store.Instance().UpsertDiscovered(ctx, bare, storedb.ConnStateReachable, nil); err != nil {
		t.Fatal(err)
	}
	row, _ := e.svc.store.Instance().GetByIdentity(ctx, bare.IdentityKey)
	if _, err := e.svc.MongoDumpTarget(ctx, row.ID); errCode(t, err) != "DBM_004" {
		t.Fatalf("no creds want DBM_004, got %v", err)
	}
}

// TestYAMLDoubleQuotedEscaping YAML 双引号标量编码：反斜杠/双引号/换行/控制
// 字符（mongodump --config YAML 解析任意密码字节安全）。
func TestYAMLDoubleQuotedEscaping(t *testing.T) {
	cases := map[string]string{
		`a"b\c`:   `"a\"b\\c"`,
		"l1\nl2":  `"l1\nl2"`,
		"t\tx":    `"t\tx"`,
		"c\x01d":  `"c\x01d"`,
		"p@ss wd": `"p@ss wd"`,
	}
	for in, want := range cases {
		if got := yamlDoubleQuoted(in); got != want {
			t.Fatalf("yamlDoubleQuoted(%q) = %s, want %s", in, got, want)
		}
	}
}

// TestReadyInfoCredentialsUpdatedAt §4.9 义务③：就绪结论附带 cred_updated_at
// （RFC3339）；从未配置为 nil。
func TestReadyInfoCredentialsUpdatedAt(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	inst := e.seedInstance(t, storedb.EngineMySQL) // seedInstance 走 UpdateCredentials → cred_updated_at=now

	info, err := e.svc.InstanceReadyForTool(ctx, inst.ID)
	if err != nil || !info.Ready {
		t.Fatalf("ready: %v %+v", err, info)
	}
	if info.CredentialsUpdatedAt == nil {
		t.Fatalf("CredentialsUpdatedAt = nil, want cred_updated_at")
	}
	if _, err := time.Parse(time.RFC3339, *info.CredentialsUpdatedAt); err != nil {
		t.Fatalf("CredentialsUpdatedAt = %q not RFC3339: %v", *info.CredentialsUpdatedAt, err)
	}

	// 未配置登录信息的实例 → nil（档位列 NULL）。
	bare := storedb.Instance{
		IdentityKey: BuildIdentityKey(storedb.EngineMySQL, storedb.ConnModeTCP, "", "localhost", 3307),
		Engine:      storedb.EngineMySQL, ConnMode: storedb.ConnModeTCP,
		Host: strPtrOf("localhost"), Port: intPtrOf(3307),
		ConnState: storedb.ConnStateReachable,
	}
	if _, err := e.svc.store.Instance().UpsertDiscovered(ctx, bare, storedb.ConnStateReachable, nil); err != nil {
		t.Fatal(err)
	}
	row, _ := e.svc.store.Instance().GetByIdentity(ctx, bare.IdentityKey)
	info2, err := e.svc.InstanceReadyForTool(ctx, row.ID)
	if err != nil {
		t.Fatal(err)
	}
	if info2.Ready || info2.CredentialsUpdatedAt != nil {
		t.Fatalf("not-configured instance: ready=%v updatedAt=%v, want false/nil", info2.Ready, info2.CredentialsUpdatedAt)
	}
}

// ctxProbeSubscriber 记录调用时 ctx 是否已取消（D-30 ⑤ 探针）。
type ctxProbeSubscriber struct {
	called      bool
	sawCanceled bool
}

func (c *ctxProbeSubscriber) OnInstanceCredentialsChanged(ctx context.Context, instanceID int64) error {
	c.called = true
	c.sawCanceled = ctx.Err() != nil
	return nil
}

// recordingSubscriber 记录调用序；可注入错误 / panic / 阻塞。
type recordingSubscriber struct {
	calls   []int64
	err     error
	panicAt int // 第几次调用 panic（1 起；0=不 panic）
}

func (r *recordingSubscriber) OnInstanceCredentialsChanged(_ context.Context, instanceID int64) error {
	r.calls = append(r.calls, instanceID)
	if r.panicAt > 0 && len(r.calls) == r.panicAt {
		panic("subscriber boom")
	}
	return r.err
}

// TestCredentialChangeNotifierOnWritePoints D-29/D-30：三写点提交成功后同步
// 通知（载荷只含实例标识）；前置失败不通知；错误/panic 隔离不阻断；父 ctx
// 取消不影响通知 ctx；响应结果不受订阅方失败影响。
func TestCredentialChangeNotifierOnWritePoints(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	inst := e.seedInstance(t, storedb.EngineMySQL)
	actor := testActor()

	ok1 := &recordingSubscriber{}
	ok2 := &recordingSubscriber{err: fmt.Errorf("refresh failed")}
	ok3 := &recordingSubscriber{panicAt: 1}
	e.svc.RegisterCredentialChangeSubscriber(ok1)
	e.svc.RegisterCredentialChangeSubscriber(ok2)
	e.svc.RegisterCredentialChangeSubscriber(ok3)

	// 写点①：instance/credentials 成功 → 三个订阅方各一次（登记顺序）。
	if _, err := e.svc.SetCredentials(ctx, actor, CredentialsRequest{
		InstanceID: inst.ID, Username: "root", Password: "secret-new"}); err != nil {
		t.Fatalf("set credentials: %v", err)
	}
	if len(ok1.calls) != 1 || ok1.calls[0] != inst.ID {
		t.Fatalf("subscriber calls = %+v, want [%d]", ok1.calls, inst.ID)
	}
	if len(ok2.calls) != 1 || len(ok3.calls) != 1 {
		t.Fatalf("error/panic subscriber must still be called once each: %+v %+v", ok2.calls, ok3.calls)
	}

	// 前置失败（DBM_005 认证被拒）→ 不通知（提交失败不调用）。
	e.mysql.pingErr = dbmysql.ErrAuthRejected
	if _, err := e.svc.SetCredentials(ctx, actor, CredentialsRequest{
		InstanceID: inst.ID, Username: "root", Password: "bad"}); errCode(t, err) != "DBM_005" {
		t.Fatalf("want DBM_005, got %v", err)
	}
	e.mysql.pingErr = nil
	if len(ok1.calls) != 1 {
		t.Fatalf("failed write must not notify: calls=%+v", ok1.calls)
	}

	// 写点②：mysql/root-password 成功 → 通知。
	if _, err := e.svc.ChangeRootPassword(ctx, actor, PasswordRequest{
		InstanceID: inst.ID, NewPassword: "secret-newer"}); err != nil {
		t.Fatalf("root password: %v", err)
	}
	if n := len(ok1.calls); n != 2 {
		t.Fatalf("root-password notify calls = %d, want 2", n)
	}

	// 写点③：redis/password 成功 → 通知。
	redis := e.seedInstance(t, storedb.EngineRedis)
	if _, err := e.svc.SetRedisPassword(ctx, actor, PasswordRequest{
		InstanceID: redis.ID, NewPassword: "redis-new"}); err != nil {
		t.Fatalf("redis password: %v", err)
	}
	if n := len(ok1.calls); n != 3 || ok1.calls[2] != redis.ID {
		t.Fatalf("redis-password notify calls = %+v, want last=%d", ok1.calls, redis.ID)
	}

	// D-30 ⑤：父 ctx 取消（浏览器断开语义）不传导到通知 ctx——订阅方观察到的
	// ctx 不得已取消（WithTimeout 派生自 WithoutCancel）。用隔离 Service 只挂
	// ctx 探针订阅方。
	probe := &ctxProbeSubscriber{}
	solo := &Service{credSubs: []CredentialChangeSubscriber{probe}}
	parent, cancel := context.WithCancel(context.Background())
	cancel()
	solo.notifyCredentialsChanged(parent, inst.ID)
	if probe.sawCanceled {
		t.Fatalf("subscriber ctx was canceled by parent (D-30 ⑤: notify ctx must outlive browser disconnect)")
	}
	if !probe.called {
		t.Fatalf("probe subscriber not called")
	}
}

// TestBootstrapFirstWriteAdvancesCredUpdatedAt D-29③ 写点④：安装后配置就绪
// 首次写入推进 cred_updated_at（且不发通知——新实例尚无工具绑定，§4.9 触发
// 写点表）。
func TestBootstrapFirstWriteAdvancesCredUpdatedAt(t *testing.T) {
	e := newTestEnv(t)
	notified := &recordingSubscriber{}
	e.svc.RegisterCredentialChangeSubscriber(notified)

	cipher, err := e.vault.Encrypt("boot-pwd")
	if err != nil {
		t.Fatal(err)
	}
	target := dbconn.Target{Engine: storedb.EngineMongoDB, ConnMode: storedb.ConnModeTCP,
		Host: "localhost", Port: 27017}
	id, err := e.svc.registerBootstrapped(context.Background(),
		target, "mongodb|tcp:localhost:27017", "dgroot", cipher, "7.0.14", "admin")
	if err != nil {
		t.Fatalf("registerBootstrapped: %v", err)
	}
	inst, err := e.svc.store.Instance().GetByID(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if inst.CredUpdatedAt == nil {
		t.Fatalf("bootstrap first write did not advance cred_updated_at")
	}
	if _, err := time.Parse(time.RFC3339, inst.CredUpdatedAt.UTC().Format(time.RFC3339)); err != nil {
		t.Fatalf("cred_updated_at = %v not RFC3339: %v", inst.CredUpdatedAt, err)
	}
	if len(notified.calls) != 0 {
		t.Fatalf("bootstrap must not notify (new instance has no tool binding): %+v", notified.calls)
	}
}

// TestProbeUpdatesDontAdvanceCredUpdatedAt D-29③ 不推进清单：探测状态整值
// 刷新 / 探测登记不触碰 cred_updated_at（store 层直证——SQL 不含该列）。
func TestProbeUpdatesDontAdvanceCredUpdatedAt(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	repo := storedb.NewInstanceRepo(db)
	inst := storedb.Instance{
		IdentityKey: BuildIdentityKey("mysql", "tcp", "", "localhost", 3306),
		Engine:      "mysql", ConnMode: "tcp",
		Host: strPtrOf("localhost"), Port: intPtrOf(3306),
		ConnState: storedb.ConnStateReachable,
	}
	if _, err := repo.UpsertDiscovered(ctx, inst, storedb.ConnStateReachable, nil); err != nil {
		t.Fatal(err)
	}
	row, _ := repo.GetByIdentity(ctx, inst.IdentityKey)
	if row.CredUpdatedAt != nil {
		t.Fatalf("fresh probe row cred_updated_at = %v, want NULL", row.CredUpdatedAt)
	}
	if err := repo.UpdateCredentials(ctx, row.ID, "root", "cipher", nil); err != nil {
		t.Fatal(err)
	}
	afterCreds, _ := repo.GetByID(ctx, row.ID)
	if afterCreds.CredUpdatedAt == nil {
		t.Fatalf("UpdateCredentials must advance cred_updated_at")
	}
	// 探测整值刷新（rescan 路径）不推进。
	if err := repo.UpdateConnState(ctx, row.ID, storedb.ConnStateUnreachable, nil); err != nil {
		t.Fatal(err)
	}
	afterProbe, _ := repo.GetByID(ctx, row.ID)
	if !afterCreds.CredUpdatedAt.Equal(*afterProbe.CredUpdatedAt) {
		t.Fatalf("probe refresh advanced cred_updated_at: %v -> %v", afterCreds.CredUpdatedAt, afterProbe.CredUpdatedAt)
	}
	// UpsertDiscovered（幂等探测登记）同样不推进。
	if _, err := repo.UpsertDiscovered(ctx, inst, storedb.ConnStateReachable, strPtrOf("8.0.36")); err != nil {
		t.Fatal(err)
	}
	afterUpsert, _ := repo.GetByID(ctx, row.ID)
	if !afterCreds.CredUpdatedAt.Equal(*afterUpsert.CredUpdatedAt) {
		t.Fatalf("upsert-discovered advanced cred_updated_at")
	}
}
