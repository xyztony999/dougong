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

	"github.com/dougong/dougong/backend/internal/adapter/dbpostgres"
	storedb "github.com/dougong/dougong/backend/internal/store/dbmgmt"
)

// ---- v2.8 PostgreSQL 备份分支（PgDumpTarget / DatabaseNames postgres / D-31）----

// seedPostgresSocket 直落一条 socket 形态的可达 postgres 档案（带凭据）。
func (e *testEnv) seedPostgresSocket(t *testing.T) *storedb.Instance {
	t.Helper()
	cipher, err := e.vault.Encrypt("secret-old")
	if err != nil {
		t.Fatal(err)
	}
	inst := storedb.Instance{
		IdentityKey: BuildIdentityKey(storedb.EnginePostgres, storedb.ConnModeSocket, "/var/run/postgresql/.s.PGSQL.5432", "", 0),
		Engine:      storedb.EnginePostgres, ConnMode: storedb.ConnModeSocket,
		SocketPath: strPtrOf("/var/run/postgresql/.s.PGSQL.5432"),
		ConnState:  storedb.ConnStateReachable,
	}
	if _, err := e.svc.store.Instance().UpsertDiscovered(context.Background(), inst, storedb.ConnStateReachable, nil); err != nil {
		t.Fatal(err)
	}
	row, err := e.svc.store.Instance().GetByIdentity(context.Background(), inst.IdentityKey)
	if err != nil || row == nil {
		t.Fatalf("seed postgres socket: %v %v", row, err)
	}
	tx, err := e.svc.store.BeginTx(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Instance().UpdateCredentials(context.Background(), row.ID, "postgres", cipher, nil); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	got, _ := e.svc.store.Instance().GetByID(context.Background(), row.ID)
	return got
}

// TestPgDumpTargetTCPWritesPasswordFile TCP 实例：连接信息 + 0600 临时密码
// 文件（libpq 行 127.0.0.1:port:*:user:password）+ Release 幂等删除。
func TestPgDumpTargetTCPWritesPasswordFile(t *testing.T) {
	e := newTestEnv(t)
	dataDir := t.TempDir()
	e.svc.SetDataDir(dataDir)
	inst := e.seedInstance(t, storedb.EnginePostgres)

	target, err := e.svc.PgDumpTarget(context.Background(), inst.ID)
	if err != nil {
		t.Fatalf("pg dump target: %v", err)
	}
	if target.Engine != "postgres" || target.Host != "localhost" || target.Port != 5432 {
		t.Fatalf("connection fields = %+v", target)
	}
	if target.Username != "root" || target.InstanceName != "localhost-5432" {
		t.Fatalf("identity fields = %+v", target)
	}
	if !filepath.IsAbs(target.PasswordFile) {
		t.Fatalf("password file path must be absolute: %q", target.PasswordFile)
	}
	if dir := filepath.Dir(target.PasswordFile); dir != filepath.Join(dataDir, pgDumpTempSubdir) {
		t.Fatalf("password file dir = %q, want tmp-pg-dump under data dir", dir)
	}
	raw, err := os.ReadFile(target.PasswordFile)
	if err != nil {
		t.Fatalf("read password file: %v", err)
	}
	if got, want := string(raw), "127.0.0.1:5432:*:root:secret-old\n"; got != want {
		t.Fatalf("password file content = %q, want %q", got, want)
	}
	if runtime.GOOS != "windows" {
		st, err := os.Stat(target.PasswordFile)
		if err != nil {
			t.Fatal(err)
		}
		if st.Mode().Perm() != 0o600 {
			t.Fatalf("password file mode = %o, want 600", st.Mode().Perm())
		}
		dst, err := os.Stat(filepath.Join(dataDir, pgDumpTempSubdir))
		if err != nil {
			t.Fatal(err)
		}
		if dst.Mode().Perm() != 0o700 {
			t.Fatalf("temp dir mode = %o, want 700", dst.Mode().Perm())
		}
	}
	// Release 幂等：两次调用无错误（文件已删）。
	target.Release()
	target.Release()
	if _, err := os.Stat(target.PasswordFile); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("password file still present: %v", err)
	}
}

// TestPgDumpTargetSocketRejectedDBM030 socket 形态 postgres → DBM_030
// （data.reason=socket_mode，零文件生成）。
func TestPgDumpTargetSocketRejectedDBM030(t *testing.T) {
	e := newTestEnv(t)
	dataDir := t.TempDir()
	e.svc.SetDataDir(dataDir)
	inst := e.seedPostgresSocket(t)

	_, err := e.svc.PgDumpTarget(context.Background(), inst.ID)
	if errCode(t, err) != "DBM_030" {
		t.Fatalf("socket postgres want DBM_030, got %v", err)
	}
	// 零文件生成：专用临时子目录不存在（或为空）。
	entries, _ := os.ReadDir(filepath.Join(dataDir, pgDumpTempSubdir))
	if len(entries) != 0 {
		t.Fatalf("socket rejection must not create files: %v", entries)
	}
}

// TestPgDumpTargetPrechain I-05 前置链：引擎不匹配 DBM_018 / 不可达 DBM_003
// / 未配置登录信息 DBM_004。
func TestPgDumpTargetPrechain(t *testing.T) {
	e := newTestEnv(t)
	e.svc.SetDataDir(t.TempDir())
	ctx := context.Background()

	// mysql 实例走 postgres 前置链 → DBM_018。
	mysql := e.seedInstance(t, storedb.EngineMySQL)
	if _, err := e.svc.PgDumpTarget(ctx, mysql.ID); errCode(t, err) != "DBM_018" {
		t.Fatalf("mysql on pg gateway want DBM_018, got %v", err)
	}

	// postgres 档案不可达 → DBM_003（改 conn_state 后还原）。
	pg := e.seedInstance(t, storedb.EnginePostgres)
	tx, err := e.svc.store.BeginTx(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Instance().UpdateConnState(ctx, pg.ID, storedb.ConnStateUnreachable, nil); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.PgDumpTarget(ctx, pg.ID); errCode(t, err) != "DBM_003" {
		t.Fatalf("unreachable want DBM_003, got %v", err)
	}
	tx2, _ := e.svc.store.BeginTx(ctx)
	_ = tx2.Instance().UpdateConnState(ctx, pg.ID, storedb.ConnStateReachable, nil)
	_ = tx2.Commit()
	if _, err := e.svc.PgDumpTarget(ctx, pg.ID); err != nil {
		t.Fatalf("restore reachable: %v", err)
	}

	// 未配置登录信息 → DBM_004。
	bare := storedb.Instance{
		IdentityKey: BuildIdentityKey(storedb.EnginePostgres, storedb.ConnModeTCP, "", "localhost", 5433),
		Engine:      storedb.EnginePostgres, ConnMode: storedb.ConnModeTCP,
		Host: strPtrOf("localhost"), Port: intPtrOf(5433),
		ConnState: storedb.ConnStateReachable,
	}
	if _, err := e.svc.store.Instance().UpsertDiscovered(ctx, bare, storedb.ConnStateReachable, nil); err != nil {
		t.Fatal(err)
	}
	row, _ := e.svc.store.Instance().GetByIdentity(ctx, bare.IdentityKey)
	if _, err := e.svc.PgDumpTarget(ctx, row.ID); errCode(t, err) != "DBM_004" {
		t.Fatalf("no creds want DBM_004, got %v", err)
	}
}

// TestLibpqEscape libpq 密码文件字段转义：反斜杠与冒号加反斜杠。
func TestLibpqEscape(t *testing.T) {
	cases := map[string]string{
		"secret-old":     "secret-old",
		"p:a":            `p\:a`,
		`p\a`:            `p\\a`,
		`a:b\c`:          `a\:b\\c`,
		"*":              "*",
		"colon:two\\end": `colon\:two\\end`,
	}
	for in, want := range cases {
		if got := libpqEscape(in); got != want {
			t.Fatalf("libpqEscape(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestPgDumpSpecialPasswordEscaped 密码含冒号/反斜杠时写入文件按 libpq 规则转义。
func TestPgDumpSpecialPasswordEscaped(t *testing.T) {
	e := newTestEnv(t)
	e.svc.SetDataDir(t.TempDir())
	ctx := context.Background()
	inst := e.seedInstance(t, storedb.EnginePostgres)
	cipher, err := e.vault.Encrypt(`pa:ss\wd`)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := e.svc.store.BeginTx(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Instance().UpdateCredentials(ctx, inst.ID, "app:user", cipher, nil); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	target, err := e.svc.PgDumpTarget(ctx, inst.ID)
	if err != nil {
		t.Fatalf("pg dump target: %v", err)
	}
	defer target.Release()
	raw, err := os.ReadFile(target.PasswordFile)
	if err != nil {
		t.Fatal(err)
	}
	if want := `127.0.0.1:5432:*:app\:user:pa\:ss\\wd` + "\n"; string(raw) != want {
		t.Fatalf("password file = %q, want %q", raw, want)
	}
}

// TestSweepPgDumpTempFiles 启动清扫删除遗留临时密码文件。
func TestSweepPgDumpTempFiles(t *testing.T) {
	e := newTestEnv(t)
	dataDir := t.TempDir()
	e.svc.SetDataDir(dataDir)
	dir := filepath.Join(dataDir, pgDumpTempSubdir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	leftover := filepath.Join(dir, "pgdump-leftover.conf")
	if err := os.WriteFile(leftover, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	e.svc.SweepPgDumpTempFiles()
	if _, err := os.Stat(leftover); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("leftover password file not swept: %v", err)
	}
	// 无目录/无数据目录均不 panic（常态）。
	e.svc.SweepPgDumpTempFiles()
	e2 := newTestEnv(t)
	e2.svc.SweepPgDumpTempFiles()
}

// TestDatabaseNamesPostgres postgres 分支：滤 postgres/template0/template1、
// 按名字典序；错误经网关翻译；mysql 族路径不变。
func TestDatabaseNamesPostgres(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	inst := e.seedInstance(t, storedb.EnginePostgres)
	e.postgres.dbs = map[string]string{
		"postgres":  "UTF8",
		"template0": "UTF8",
		"template1": "UTF8",
		"shop":      "UTF8",
		"app":       "UTF8",
		"alpha":     "UTF8",
	}
	names, err := e.svc.DatabaseNames(ctx, inst.ID)
	if err != nil {
		t.Fatalf("database names: %v", err)
	}
	if got, want := strings.Join(names, ","), "alpha,app,shop"; got != want {
		t.Fatalf("postgres database names = %q, want %q", got, want)
	}

	// 错误分支：ListDatabases 失败经 translateGatewayErr（连接失败 → DBM_006）。
	e.postgres.listDBErr = fmt.Errorf("%w: dial refused", dbpostgres.ErrConnFailed)
	if _, err := e.svc.DatabaseNames(ctx, inst.ID); errCode(t, err) != "DBM_006" {
		t.Fatalf("postgres database names error want DBM_006, got %v", err)
	}
	e.postgres.listDBErr = nil

	// 非 postgres 引擎仍走 MySQL 族前置链（redis → DBM_018）。
	redisInst := e.seedInstance(t, storedb.EngineRedis)
	if _, err := e.svc.DatabaseNames(ctx, redisInst.ID); errCode(t, err) != "DBM_018" {
		t.Fatalf("redis database names want DBM_018, got %v", err)
	}
}
