package backupx

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// restore_test.go 覆盖备份还原适配器（api-cron-backup.md v2.4 D-24 / D-25）：
// 站点目录同盘暂存解压的越界条目拒绝、改名换入与失败回退、快照打包往返、产物
// 命名同构、MySQL 经 RestoreSink 的流式导入，以及 mongorestore / psql 参数数组
// 通道（测试主进程 helper 模式替身，同 mongo_test.go / pg_test.go）。

// tarEntry 是测试归档条目（name 以 / 分隔；typ 缺省常规文件；link 为链接目标）。
type tarEntry struct {
	name, body, link string
	typ              byte
}

// writeTarGz 生成测试用 tar.gz（相对路径条目，含目录条目）。
func writeTarGz(t *testing.T, path string, entries []tarEntry) {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, e := range entries {
		hdr := &tar.Header{Name: e.name, Mode: 0o644, Typeflag: e.typ}
		if e.typ == 0 {
			hdr.Typeflag = tar.TypeReg
		}
		if hdr.Typeflag == tar.TypeDir {
			hdr.Name += "/"
			hdr.Mode = 0o755
		}
		if hdr.Typeflag == tar.TypeReg {
			hdr.Size = int64(len(e.body))
		}
		if hdr.Typeflag == tar.TypeSymlink || hdr.Typeflag == tar.TypeLink {
			hdr.Linkname = e.link
			hdr.Size = 0
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("write header %s: %v", e.name, err)
		}
		if hdr.Typeflag == tar.TypeReg {
			if _, err := tw.Write([]byte(e.body)); err != nil {
				t.Fatalf("write body %s: %v", e.name, err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func newRestoreExecutor() *Executor {
	return NewExecutor("", "", "", &fakeDump{}).WithRestoreTools("", "", nil)
}

func TestExtractSiteDirValidArchive(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "site-1.tar.gz")
	writeTarGz(t, archive, []tarEntry{
		{name: "sub", typ: tar.TypeDir},
		{name: "index.html", body: "<h1>new</h1>"},
		{name: "sub/app.js", body: "console.log(1)"},
	})
	staging := filepath.Join(dir, "staging")
	if err := os.MkdirAll(staging, 0o755); err != nil {
		t.Fatal(err)
	}
	n, err := newRestoreExecutor().ExtractSiteDir(context.Background(), archive, staging)
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if n != 3 {
		t.Fatalf("entries = %d, want 3", n)
	}
	b, err := os.ReadFile(filepath.Join(staging, "sub", "app.js"))
	if err != nil || string(b) != "console.log(1)" {
		t.Fatalf("nested file = %q %v", b, err)
	}
	if _, err := os.Stat(filepath.Join(staging, "index.html")); err != nil {
		t.Fatalf("index.html missing: %v", err)
	}
}

// D-24：绝对路径、上跳路径、符号链接、硬链接、设备等非常规条目一律整体拒绝。
func TestExtractSiteDirRejectsUnsafeEntries(t *testing.T) {
	cases := []struct {
		name    string
		entries []tarEntry
		want    string
	}{
		{"absolute path", []tarEntry{{name: "ok.txt", body: "x"}, {name: "/etc/passwd", body: "x"}}, "absolute path"},
		{"parent traversal", []tarEntry{{name: "../escape.txt", body: "x"}}, "parent traversal"},
		{"nested traversal", []tarEntry{{name: "a/../../escape.txt", body: "x"}}, "parent traversal"},
		{"symlink", []tarEntry{{name: "link", typ: tar.TypeSymlink, link: "/etc/passwd"}}, "link entries"},
		{"hardlink", []tarEntry{{name: "hl", typ: tar.TypeLink, link: "ok.txt"}}, "link entries"},
		{"char device", []tarEntry{{name: "dev", typ: tar.TypeChar}}, "unsupported entry type"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			archive := filepath.Join(dir, "a.tar.gz")
			writeTarGz(t, archive, tc.entries)
			staging := filepath.Join(dir, "staging")
			if err := os.MkdirAll(staging, 0o755); err != nil {
				t.Fatal(err)
			}
			_, err := newRestoreExecutor().ExtractSiteDir(context.Background(), archive, staging)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want contains %q", err, tc.want)
			}
			if tc.name == "absolute path" {
				// 绝对路径条目不得写到暂存目录之下。
				if _, serr := os.Stat(filepath.Join(staging, "etc")); serr == nil {
					t.Fatal("absolute entry must not be written under staging")
				}
			}
		})
	}
}

func TestExtractSiteDirTruncatedArchive(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "a.tar.gz")
	writeTarGz(t, archive, []tarEntry{{name: "a.txt", body: strings.Repeat("x", 64<<10)}})
	raw, err := os.ReadFile(archive)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(archive, raw[:len(raw)/2], 0o644); err != nil { // 截断到一半：条目数据不完整
		t.Fatal(err)
	}
	staging := filepath.Join(dir, "staging")
	if err := os.MkdirAll(staging, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := newRestoreExecutor().ExtractSiteDir(context.Background(), archive, staging); err == nil {
		t.Fatal("truncated archive must fail")
	}
}

func TestSwapInDirReplacesAndRecovers(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "site")
	staging := filepath.Join(dir, "staging")
	old := filepath.Join(dir, "old")
	for _, d := range []string{filepath.Join(target, "keep"), staging} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(target, "keep", "old.txt"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(staging, "new.txt"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	e := newRestoreExecutor()
	if err := e.SwapInDir(context.Background(), target, staging, old); err != nil {
		t.Fatalf("swap: %v", err)
	}
	if b, err := os.ReadFile(filepath.Join(target, "new.txt")); err != nil || string(b) != "new" {
		t.Fatalf("target after swap = %q %v", b, err)
	}
	if _, err := os.Stat(filepath.Join(target, "keep")); err == nil {
		t.Fatal("old content must be replaced")
	}
	if _, err := os.Stat(old); err == nil {
		t.Fatal("old dir must be removed after successful swap")
	}
	if _, err := os.Stat(staging); err == nil {
		t.Fatal("staging dir must be consumed by rename")
	}

	// 第二次改名失败（暂存目录不存在）→ 原目录改回，目标保持原状。
	if err := e.SwapInDir(context.Background(), target, filepath.Join(dir, "missing-staging"), old); err == nil {
		t.Fatal("missing staging must fail")
	}
	if b, err := os.ReadFile(filepath.Join(target, "new.txt")); err != nil || string(b) != "new" {
		t.Fatalf("original must be restored after failed swap: %q %v", b, err)
	}
}

func TestSnapshotSiteDirRoundTrip(t *testing.T) {
	dir := t.TempDir()
	site := filepath.Join(dir, "site", "www")
	if err := os.MkdirAll(filepath.Join(site, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(site, "index.html"), []byte("v1"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(site, "assets", "a.css"), []byte("body{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	snap := filepath.Join(dir, "restore-snapshots", "1", "0.tar.gz")
	if err := os.MkdirAll(filepath.Dir(snap), 0o700); err != nil {
		t.Fatal(err)
	}
	size, err := newRestoreExecutor().SnapshotSiteDir(context.Background(), site, snap)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if size <= 0 {
		t.Fatalf("snapshot size = %d", size)
	}
	staging := filepath.Join(dir, "staging")
	if err := os.MkdirAll(staging, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := newRestoreExecutor().ExtractSiteDir(context.Background(), snap, staging); err != nil {
		t.Fatalf("extract snapshot: %v", err)
	}
	if b, err := os.ReadFile(filepath.Join(staging, "assets", "a.css")); err != nil || string(b) != "body{}" {
		t.Fatalf("round trip = %q %v", b, err)
	}
	if _, err := os.Stat(filepath.Join(staging, "manifest.json")); err == nil {
		t.Fatal("snapshot tar must contain only the site directory itself")
	}
}

// 产物命名与执行器命名同构（D-10/D-17/D-20）：还原侧据此定位产物文件。
func TestArtifactNameForMatchesExecutorNaming(t *testing.T) {
	cases := []struct {
		src     SourceSpec
		ordinal int
		want    string
	}{
		{SourceSpec{Kind: "site_dir"}, 2, "site-2.tar.gz"},
		{SourceSpec{Kind: "database", InstanceName: "local", Database: "shop", Engine: "mysql"}, 0, "db-local-shop.sql.gz"},
		{SourceSpec{Kind: "database", InstanceName: "local", Database: "shop", Engine: "postgres"}, 0, "db-local-shop.sql.gz"},
		{SourceSpec{Kind: "database", InstanceName: "Mongo 主", Database: "shop", Engine: "mongodb"}, 0, "mongo-Mongo__-shop.archive.gz"},
		{SourceSpec{Kind: "database", InstanceName: "mg", Engine: "mongodb"}, 0, "mongo-mg.archive.gz"},
	}
	for _, tc := range cases {
		if got := ArtifactNameFor(tc.src, tc.ordinal); got != tc.want {
			t.Errorf("ArtifactNameFor(%+v) = %s, want %s", tc.src, got, tc.want)
		}
	}
}

// fakeSink 记录 RestoreStream 收到的 SQL 流。
type fakeSink struct {
	got      strings.Builder
	instance int64
	database string
	calls    int
	failWith error
}

func (f *fakeSink) RestoreStream(_ context.Context, instanceID int64, database string, r io.Reader) error {
	f.calls++
	f.instance, f.database = instanceID, database
	if f.failWith != nil {
		return f.failWith
	}
	_, err := io.Copy(&f.got, r)
	return err
}

func TestRestoreMySQLStreamsGunzippedSQL(t *testing.T) {
	dir := t.TempDir()
	dump := filepath.Join(dir, "db-local-shop.sql.gz")
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write([]byte("CREATE TABLE t(id int);\n")); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dump, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	// 未装配 sink → 明确失败（fail-closed）。
	if err := NewExecutor("", "", "", &fakeDump{}).RestoreMySQL(context.Background(), 7, "shop", dump); err == nil {
		t.Fatal("restore without sink must fail")
	}
	sink := &fakeSink{}
	e := NewExecutor("", "", "", &fakeDump{}).WithRestoreTools("", "", sink)
	if err := e.RestoreMySQL(context.Background(), 7, "shop", dump); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if sink.calls != 1 || sink.instance != 7 || sink.database != "shop" || sink.got.String() != "CREATE TABLE t(id int);\n" {
		t.Fatalf("sink = %+v got=%q", sink, sink.got.String())
	}
	sink.failWith = io.ErrUnexpectedEOF
	if err := e.RestoreMySQL(context.Background(), 7, "shop", dump); err == nil {
		t.Fatal("sink error must propagate")
	}
	// 缺失工具：mongorestore / psql 不在时对应引擎如实失败（不 panic）。
	missing := NewExecutor("", "", "", &fakeDump{}).WithRestoreTools(
		filepath.Join(dir, "no-such-mongorestore"), filepath.Join(dir, "no-such-psql"), nil)
	if err := missing.RestorePostgres(context.Background(), 7, "shop", dump); err == nil || !strings.Contains(err.Error(), "psql") {
		t.Fatalf("psql missing err = %v", err)
	}
	if err := missing.RestoreMongoDB(context.Background(), 7, dump); err == nil || !strings.Contains(err.Error(), "mongorestore") {
		t.Fatalf("mongorestore missing err = %v", err)
	}
}

func TestPgQuoteIdent(t *testing.T) {
	if got, _ := pgQuoteIdent(`sh"op`); got != `"sh""op"` {
		t.Fatalf("quote = %s", got)
	}
	if _, err := pgQuoteIdent(""); err == nil {
		t.Fatal("empty ident must fail")
	}
	if _, err := pgQuoteIdent("a\x00b"); err == nil {
		t.Fatal("NUL ident must fail")
	}
}

// ---- 命令行还原通道（mongorestore / psql）测试替身 ----

// restoreObs 是 psql / mongorestore 替身记录的逐次调用观测。
type restoreObs struct {
	Args   []string `json:"args"`
	Stdin  string   `json:"stdin"`
	PGPass string   `json:"pgpass"`
}

func appendRestoreObs(o restoreObs) {
	path := os.Getenv("RESTORE_HELPER_OBS")
	if path == "" {
		return
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		os.Exit(6)
	}
	defer func() { _ = f.Close() }()
	b, _ := json.Marshal(o)
	_, _ = f.Write(append(b, '\n'))
}

func readRestoreObs(t *testing.T, path string) []restoreObs {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read obs: %v", err)
	}
	var out []restoreObs
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if line == "" {
			continue
		}
		var o restoreObs
		if err := json.Unmarshal([]byte(line), &o); err != nil {
			t.Fatalf("obs line %q: %v", line, err)
		}
		out = append(out, o)
	}
	return out
}

// runMongorestoreHelper 模拟 mongorestore（BE_MONGORESTORE_HELPER=1 时由 TestMain
// 调用）：校验 --archive 指向的文件存在并记录参数；RESTORE_HELPER_FAIL=1 时 stderr
// 首行 + 退出码 3。
func runMongorestoreHelper() {
	archive := ""
	for _, a := range os.Args[1:] {
		if strings.HasPrefix(a, "--archive=") {
			archive = strings.TrimPrefix(a, "--archive=")
		}
	}
	if _, err := os.Stat(archive); err != nil {
		fmt.Fprintln(os.Stderr, "helper: --archive file missing")
		os.Exit(2)
	}
	appendRestoreObs(restoreObs{Args: os.Args[1:]})
	if os.Getenv("RESTORE_HELPER_FAIL") == "1" {
		fmt.Fprintln(os.Stderr, os.Getenv("RESTORE_HELPER_STDERR"))
		os.Exit(3)
	}
	os.Exit(0)
}

// runPsqlHelper 模拟 psql（BE_PSQL_HELPER=1）：记录参数 + stdin + PGPASSFILE；
// 属主查询回 "shopper"；RESTORE_HELPER_FAIL_STAGE=drop 时删库命令失败、=import 时
// --file=- 导入失败。
func runPsqlHelper() {
	args := os.Args[1:]
	stdin, _ := io.ReadAll(os.Stdin)
	if os.Getenv("PGPASSFILE") == "" {
		fmt.Fprintln(os.Stderr, "helper: PGPASSFILE not set")
		os.Exit(5)
	}
	appendRestoreObs(restoreObs{Args: args, Stdin: string(stdin), PGPass: os.Getenv("PGPASSFILE")})
	stage := os.Getenv("RESTORE_HELPER_FAIL_STAGE")
	for _, a := range args {
		if strings.HasPrefix(a, "--command=SELECT pg_get_userbyid") {
			fmt.Fprintln(os.Stdout, "shopper")
		}
		if stage == "drop" && strings.HasPrefix(a, "--command=") && strings.Contains(a, "DROP DATABASE") {
			fmt.Fprintln(os.Stderr, "ERROR: database is being accessed by other users")
			os.Exit(3)
		}
		if stage == "import" && a == "--file=-" {
			fmt.Fprintln(os.Stderr, `ERROR: relation "t" already exists`)
			os.Exit(3)
		}
	}
	os.Exit(0)
}

func TestRestoreMongoDBArgsAndRelease(t *testing.T) {
	dir := t.TempDir()
	d, released := fakeDumpForMongo(t)
	archive := filepath.Join(dir, "mongo-localhost-27017.archive.gz")
	if err := os.WriteFile(archive, []byte("mongo-archive-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	obsPath := filepath.Join(dir, "obs.jsonl")
	t.Setenv("BE_MONGORESTORE_HELPER", "1")
	t.Setenv("RESTORE_HELPER_OBS", obsPath)
	e := NewExecutor("", "", "", d).WithRestoreTools(helperExec(t), "", nil)
	if err := e.RestoreMongoDB(context.Background(), 5, archive); err != nil {
		t.Fatalf("restore: %v", err)
	}
	obs := readRestoreObs(t, obsPath)
	if len(obs) != 1 {
		t.Fatalf("calls = %d", len(obs))
	}
	args := obs[0].Args
	joined := strings.Join(args, " ")
	for _, want := range []string{"--host 127.0.0.1", "--port 27017", "--username dg",
		"--authenticationDatabase admin", "--config ", "--archive=" + archive, "--gzip", "--drop"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("args missing %q: %v", want, args)
		}
	}
	if strings.Contains(joined, "password:") {
		t.Fatalf("password file content must not appear in argv: %v", args)
	}
	if !*released {
		t.Fatal("Release not called after mongorestore exit")
	}
	// 失败：stderr 首行成为可读原因。
	t.Setenv("RESTORE_HELPER_FAIL", "1")
	t.Setenv("RESTORE_HELPER_STDERR", "2026-12-20T10:00:00 E QUERY [main] auth error")
	if err := e.RestoreMongoDB(context.Background(), 5, archive); err == nil || !strings.Contains(err.Error(), "auth error") {
		t.Fatalf("failure err = %v", err)
	}
}

func TestRestorePostgresDropRecreateImport(t *testing.T) {
	dir := t.TempDir()
	pf := filepath.Join(dir, "pgpass.conf")
	if err := os.WriteFile(pf, []byte("127.0.0.1:5432:*:root:test-only-secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	released := false
	d := &fakeDump{pgOverride: &PgDumpTarget{
		Engine: "postgres", Host: "localhost", Port: 5432, Username: "root",
		InstanceName: "localhost-5432", PasswordFile: pf,
		Release: func() { released = true },
	}}
	dump := filepath.Join(dir, "db-local-shop.sql.gz")
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write([]byte("CREATE TABLE t (id int);\n")); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dump, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	obsPath := filepath.Join(dir, "obs.jsonl")
	t.Setenv("BE_PSQL_HELPER", "1")
	t.Setenv("RESTORE_HELPER_OBS", obsPath)
	e := NewExecutor("", "", "", d).WithRestoreTools("", helperExec(t), nil)
	const db = `sh"op`
	if err := e.RestorePostgres(context.Background(), 5, db, dump); err != nil {
		t.Fatalf("restore: %v", err)
	}
	obs := readRestoreObs(t, obsPath)
	if len(obs) != 4 {
		t.Fatalf("psql calls = %d, want 4 (owner/drop/create/import): %+v", len(obs), obs)
	}
	for i, o := range obs {
		if o.PGPass != pf {
			t.Fatalf("call %d PGPASSFILE = %q, want %q", i, o.PGPass, pf)
		}
		joined := strings.Join(o.Args, " ")
		if strings.Contains(joined, "test-only-secret") || strings.Contains(joined, "--password") && !strings.Contains(joined, "--no-password") {
			t.Fatalf("call %d leaked password into argv: %v", i, o.Args)
		}
		if !strings.Contains(joined, "--set=ON_ERROR_STOP=1") || !strings.Contains(joined, "--no-password") {
			t.Fatalf("call %d missing safety flags: %v", i, o.Args)
		}
	}
	if j := strings.Join(obs[0].Args, " "); !strings.Contains(j, "--dbname=postgres") || !strings.Contains(j, "pg_get_userbyid") || !strings.Contains(j, `datname = 'sh"op'`) {
		t.Fatalf("owner query args = %v", obs[0].Args)
	}
	if j := strings.Join(obs[1].Args, " "); !strings.Contains(j, "pg_terminate_backend") || !strings.Contains(j, `DROP DATABASE IF EXISTS "sh""op";`) {
		t.Fatalf("drop args = %v", obs[1].Args)
	}
	if j := strings.Join(obs[2].Args, " "); !strings.Contains(j, `--command=CREATE DATABASE "sh""op" OWNER "shopper"`) {
		t.Fatalf("create args = %v", obs[2].Args)
	}
	if j := strings.Join(obs[3].Args, " "); !strings.Contains(j, `--dbname=sh"op`) || !strings.Contains(j, "--file=-") || obs[3].Stdin != "CREATE TABLE t (id int);\n" {
		t.Fatalf("import args = %v stdin=%q", obs[3].Args, obs[3].Stdin)
	}
	if !released {
		t.Fatal("Release not called after psql exit")
	}

	// 删库失败 → 错误注明阶段（不进入导入）。
	t.Setenv("RESTORE_HELPER_FAIL_STAGE", "drop")
	if err := e.RestorePostgres(context.Background(), 5, "shop", dump); err == nil || !strings.Contains(err.Error(), "删除目标库") || !strings.Contains(err.Error(), "other users") {
		t.Fatalf("drop failure err = %v", err)
	}
	// 导入失败 → ON_ERROR_STOP 失败原因透出。
	t.Setenv("RESTORE_HELPER_FAIL_STAGE", "import")
	if err := e.RestorePostgres(context.Background(), 5, "shop", dump); err == nil || !strings.Contains(err.Error(), "导入") || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("import failure err = %v", err)
	}
}
