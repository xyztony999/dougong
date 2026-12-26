package backupx

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
)

// ---- v2.3 PostgreSQL 备份（pg_dump 分支）测试 ----
//
// pg_dump 二进制与 mongodump 同法以「测试主进程 helper 模式」替身：
// BE_PGDUMP_HELPER=1 时 TestMain 拦截（mongo_test.go），本文件实现
// runPgDumpHelper：`--version` 输出版本行；导出调用校验 PGPASSFILE 环境变量
// 并把参数/PGPASSFILE 路径写入 PGDUMP_HELPER_OBS（JSON），向 stdout 输出 SQL；
// PGDUMP_HELPER_FAIL=1 时先写半成品再向 stderr 输出首行并以码 3 退出。

type pgDumpObservation struct {
	Args       []string `json:"args"`
	PGPassFile string   `json:"pgpassfile"`
}

func runPgDumpHelper() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		version := os.Getenv("PGDUMP_HELPER_VERSION")
		if version == "" {
			version = "pg_dump (PostgreSQL) 16.4"
		}
		fmt.Fprintln(os.Stdout, version)
		os.Exit(0)
	}
	args := os.Args[1:]
	db := ""
	for _, a := range args {
		if strings.HasPrefix(a, "--dbname=") {
			db = strings.TrimPrefix(a, "--dbname=")
		}
	}
	if db == "" {
		fmt.Fprintln(os.Stderr, "helper: missing --dbname")
		os.Exit(2)
	}
	pgpass := os.Getenv("PGPASSFILE")
	if pgpass == "" {
		fmt.Fprintln(os.Stderr, "helper: PGPASSFILE not set")
		os.Exit(5)
	}
	if obsPath := os.Getenv("PGDUMP_HELPER_OBS"); obsPath != "" {
		raw, _ := json.Marshal(pgDumpObservation{Args: args, PGPassFile: pgpass})
		if err := os.WriteFile(obsPath, raw, 0o600); err != nil {
			fmt.Fprintf(os.Stderr, "helper: write observation: %v\n", err)
			os.Exit(6)
		}
	}
	if os.Getenv("PGDUMP_HELPER_FAIL") == "1" {
		fmt.Fprintln(os.Stdout, "-- partial sql before failure")
		fmt.Fprintln(os.Stderr, os.Getenv("PGDUMP_HELPER_STDERR"))
		fmt.Fprintln(os.Stderr, "second stderr line")
		os.Exit(3)
	}
	fmt.Fprintf(os.Stdout, "-- pg dump of %s\nCREATE TABLE t (id int);\n", db)
	os.Exit(0)
}

// fakeDumpForPG 返回指向真实临时密码文件的 PgDumpTarget 替身，并记录
// Release 调用；passwordFile 为临时密码文件路径（用于断言 PGPASSFILE）。
func fakeDumpForPG(t *testing.T) (*fakeDump, *bool, string) {
	t.Helper()
	dir := t.TempDir()
	pf := filepath.Join(dir, "pgdump-pw.conf")
	if err := os.WriteFile(pf, []byte("127.0.0.1:5432:*:root:secret-old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	released := false
	d := &fakeDump{}
	d.pgOverride = &PgDumpTarget{
		Engine: "postgres", Host: "localhost", Port: 5432,
		Username: "root", InstanceName: "localhost-5432",
		PasswordFile: pf,
		Release:      func() { released = true },
	}
	return d, &released, pf
}

// pgSpec 单 PostgreSQL 源任务快照。
func pgSpec(root string, instanceID int64, database string) JobSpec {
	src := SourceSpec{Kind: KindDatabase, InstanceID: instanceID,
		InstanceName: "localhost-5432", Engine: "postgres", Database: database,
		Ref: DBRef("localhost-5432", database)}
	return JobSpec{
		JobID: 20, Name: "pgjob",
		Sources:        []SourceSpec{src},
		Target:         TargetSpec{Type: TypeLocal, Path: root},
		RetentionCount: 3,
	}
}

func readGzipFile(t *testing.T, p string) string {
	t.Helper()
	f, err := os.Open(p)
	if err != nil {
		t.Fatalf("open artifact: %v", err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatalf("gzip reader: %v", err)
	}
	defer gz.Close()
	b, err := io.ReadAll(gz)
	if err != nil {
		t.Fatalf("read gzip: %v", err)
	}
	return string(b)
}

// TestPgDumpWholeInstanceExpandsDatabases 整实例项经 DatabaseNames 逐库展开，
// 产物 db-{实例名}-{库名}.sql.gz，内容为 pg_dump stdout 的 gzip。
func TestPgDumpWholeInstanceExpandsDatabases(t *testing.T) {
	root := t.TempDir()
	d, released, _ := fakeDumpForPG(t)
	d.dbs = []string{"appdb", "shopdb"}
	e := NewExecutor("", "", helperExec(t), d)
	t.Setenv("BE_PGDUMP_HELPER", "1")
	ctx := i18n.WithLanguage(context.Background(), i18n.LangZhCN)
	res, err := e.Execute(ctx, pgSpec(root, 9, ""), time.Now())
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if len(res.Files) != 2 {
		t.Fatalf("files = %+v, want 2 expanded databases", res.Files)
	}
	wantNames := map[string]string{
		"db-localhost-5432-appdb.sql.gz":  "-- pg dump of appdb",
		"db-localhost-5432-shopdb.sql.gz": "-- pg dump of shopdb",
	}
	for _, f := range res.Files {
		want, ok := wantNames[f.Name]
		if !ok {
			t.Fatalf("unexpected artifact %q (files=%+v)", f.Name, res.Files)
		}
		if f.Size == 0 {
			t.Fatalf("artifact %s empty", f.Name)
		}
		body := readGzipFile(t, filepath.Join(res.ArtifactPath, f.Name))
		if !strings.Contains(body, want) || !strings.Contains(body, "CREATE TABLE t") {
			t.Fatalf("artifact %s content = %q", f.Name, body)
		}
	}
	if !*released {
		t.Fatalf("Release not called after pg_dump exit")
	}
	m, err := e.ReadManifestPath(context.Background(), res.ArtifactPath, 0)
	if err != nil {
		t.Fatalf("manifest: %v", err)
	}
	if len(m.Sources) != 2 {
		t.Fatalf("manifest sources = %+v", m.Sources)
	}
	refs := map[string]bool{}
	for _, s := range m.Sources {
		if s.Engine != "postgres" {
			t.Fatalf("manifest source engine = %q, want postgres", s.Engine)
		}
		refs[s.Ref] = true
	}
	if !refs["localhost-5432·appdb"] || !refs["localhost-5432·shopdb"] {
		t.Fatalf("manifest refs = %v", refs)
	}
}

// TestPgDumpNamedDatabaseArgsAndEnv 指定库项：参数数组精确符合 R-08/D-20，
// PGPASSFILE 仅传密码文件路径（密码不进 argv），产物单文件。
func TestPgDumpNamedDatabaseArgsAndEnv(t *testing.T) {
	root := t.TempDir()
	d, released, pf := fakeDumpForPG(t)
	obsPath := filepath.Join(t.TempDir(), "obs.json")
	e := NewExecutor("", "", helperExec(t), d)
	t.Setenv("BE_PGDUMP_HELPER", "1")
	t.Setenv("PGDUMP_HELPER_OBS", obsPath)
	res, err := e.Execute(context.Background(), pgSpec(root, 5, "shopdb"), time.Now())
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if len(res.Files) != 1 || res.Files[0].Name != "db-localhost-5432-shopdb.sql.gz" {
		t.Fatalf("files = %+v, want single db-localhost-5432-shopdb.sql.gz", res.Files)
	}
	body := readGzipFile(t, filepath.Join(res.ArtifactPath, res.Files[0].Name))
	if !strings.Contains(body, "-- pg dump of shopdb") {
		t.Fatalf("artifact content = %q", body)
	}
	raw, err := os.ReadFile(obsPath)
	if err != nil {
		t.Fatalf("read observation: %v", err)
	}
	var obs pgDumpObservation
	if err := json.Unmarshal(raw, &obs); err != nil {
		t.Fatalf("parse observation: %v (%s)", err, raw)
	}
	wantArgs := []string{
		"--no-password",
		"--host=127.0.0.1",
		"--port=5432",
		"--username=root",
		"--dbname=shopdb",
		"--no-owner",
		"--no-privileges",
	}
	if strings.Join(obs.Args, " ") != strings.Join(wantArgs, " ") {
		t.Fatalf("pg_dump args = %v, want %v", obs.Args, wantArgs)
	}
	for _, a := range obs.Args {
		if strings.Contains(a, "secret-old") || strings.Contains(a, pf) {
			t.Fatalf("password or password file leaked into argv: %v", obs.Args)
		}
	}
	if obs.PGPassFile != pf {
		t.Fatalf("PGPASSFILE = %q, want %q", obs.PGPassFile, pf)
	}
	if !*released {
		t.Fatalf("Release not called after pg_dump exit")
	}
	m, _ := e.ReadManifestPath(context.Background(), res.ArtifactPath, 0)
	if len(m.Sources) != 1 || m.Sources[0].Ref != "localhost-5432·shopdb" ||
		m.Sources[0].Database != "shopdb" || m.Sources[0].Engine != "postgres" {
		t.Fatalf("manifest source = %+v", m.Sources)
	}
}

// TestPgDumpFailureStderrFirstLine 执行失败 → stderr 首行归一为可读原因（中英
// 双语前缀），Release 仍被调，半成品清理。
func TestPgDumpFailureStderrFirstLine(t *testing.T) {
	root := t.TempDir()
	d, released, _ := fakeDumpForPG(t)
	e := NewExecutor("", "", helperExec(t), d)
	t.Setenv("BE_PGDUMP_HELPER", "1")
	t.Setenv("PGDUMP_HELPER_FAIL", "1")
	t.Setenv("PGDUMP_HELPER_STDERR", "pg_dump: error: connection to server failed")
	_, err := e.Execute(context.Background(), pgSpec(root, 5, "shopdb"), time.Now())
	if err == nil {
		t.Fatal("want failure")
	}
	if !strings.Contains(err.Error(), "pgjob") && !strings.Contains(err.Error(), "localhost-5432") {
		t.Fatalf("error must identify failing source: %v", err)
	}
	if !strings.Contains(err.Error(), "pg_dump 失败") ||
		!strings.Contains(err.Error(), "connection to server failed") {
		t.Fatalf("error must carry stderr first line: %v", err)
	}
	if strings.Contains(err.Error(), "second stderr line") {
		t.Fatalf("error must carry only stderr first line: %v", err)
	}
	if !*released {
		t.Fatalf("Release must be called on failure path too")
	}
	entries, _ := os.ReadDir(root)
	if len(entries) != 0 {
		t.Fatalf("partial artifacts not cleaned: %v", entries)
	}

	// 英文语境：失败前缀与错误分类按请求语言输出。
	root2 := t.TempDir()
	d2, released2, _ := fakeDumpForPG(t)
	e2 := NewExecutor("", "", helperExec(t), d2)
	ctxEn := i18n.WithLanguage(context.Background(), i18n.LangEnUS)
	_, err = e2.Execute(ctxEn, pgSpec(root2, 5, "shopdb"), time.Now())
	if err == nil || !strings.Contains(err.Error(), "pg_dump failed:") ||
		!strings.Contains(err.Error(), "connection to server failed") {
		t.Fatalf("en failure err = %v", err)
	}
	if !*released2 {
		t.Fatalf("en failure Release not called")
	}
}

// TestPgDumpVersionTooOld --version 探测主版本 < 14 → 版本不适专文案（中英），
// Release 仍被调，不产生产物。
func TestPgDumpVersionTooOld(t *testing.T) {
	root := t.TempDir()
	d, released, _ := fakeDumpForPG(t)
	e := NewExecutor("", "", helperExec(t), d)
	t.Setenv("BE_PGDUMP_HELPER", "1")
	t.Setenv("PGDUMP_HELPER_VERSION", "pg_dump (PostgreSQL) 13.9 (Debian 13.9-1)")
	_, err := e.Execute(context.Background(), pgSpec(root, 5, "shopdb"), time.Now())
	if err == nil || !strings.Contains(err.Error(), "pg_dump 版本不适，需 14 及以上") {
		t.Fatalf("old version err = %v", err)
	}
	if !*released {
		t.Fatalf("Release must be called when version rejected")
	}
	entries, _ := os.ReadDir(root)
	if len(entries) != 0 {
		t.Fatalf("old version must not leave artifacts: %v", entries)
	}

	// 英文语境版本不适文案。
	root2 := t.TempDir()
	d2, _, _ := fakeDumpForPG(t)
	e2 := NewExecutor("", "", helperExec(t), d2)
	ctxEn := i18n.WithLanguage(context.Background(), i18n.LangEnUS)
	_, err = e2.Execute(ctxEn, pgSpec(root2, 5, "shopdb"), time.Now())
	if err == nil || !strings.Contains(err.Error(), "pg_dump version is not supported; version 14 or later is required") {
		t.Fatalf("en old version err = %v", err)
	}

	// 版本解析表。
	cases := []struct {
		out  string
		want int
		ok   bool
	}{
		{"pg_dump (PostgreSQL) 16.4", 16, true},
		{"pg_dump (PostgreSQL) 14.10 (Ubuntu 14.10-0ubuntu0.22.04.1)", 14, true},
		{"pg_dump (PostgreSQL) 13.9", 13, true},
		{"pg_dump 15.2", 15, true},
		{"garbage", 0, false},
	}
	for _, tc := range cases {
		got, ok := parsePgDumpMajorVersion(tc.out)
		if got != tc.want || ok != tc.ok {
			t.Fatalf("parsePgDumpMajorVersion(%q) = (%d,%v), want (%d,%v)", tc.out, got, ok, tc.want, tc.ok)
		}
	}
}

// TestPgDumpBinaryMissingReason pg_dump 未检出（LookPath 预解析失败）→ PostgreSQL
// 源执行时如实失败并提示安装 postgresql-client（中英）。
func TestPgDumpBinaryMissingReason(t *testing.T) {
	root := t.TempDir()
	d, _, _ := fakeDumpForPG(t)
	e := NewExecutor("", "", "dougong-definitely-absent-pg_dump", d)
	_, err := e.Execute(context.Background(), pgSpec(root, 5, "shopdb"), time.Now())
	if err == nil || !strings.Contains(err.Error(), "未找到 pg_dump，请安装 postgresql-client") {
		t.Fatalf("missing binary err = %v, want install hint", err)
	}
	ctxEn := i18n.WithLanguage(context.Background(), i18n.LangEnUS)
	_, err = e.Execute(ctxEn, pgSpec(root, 5, "shopdb"), time.Now())
	if err == nil || !strings.Contains(err.Error(), "pg_dump not found, please install postgresql-client") {
		t.Fatalf("en missing binary err = %v, want install hint", err)
	}
}

// TestPgDumpTargetNotReady Passthrough：PgDumpTarget 返回 DBM 语义错误（实例
// 未就绪）→ 原因透传且按 ctx 语言展开。
func TestPgDumpTargetNotReady(t *testing.T) {
	root := t.TempDir()
	d, _, _ := fakeDumpForPG(t)
	d.pgErr = errcode.ErrDBMInstanceUnreachable
	e := NewExecutor("", "", helperExec(t), d)
	_, err := e.Execute(context.Background(), pgSpec(root, 5, "shopdb"), time.Now())
	if err == nil || !strings.Contains(err.Error(), "获取 PostgreSQL 连接信息") ||
		!strings.Contains(err.Error(), "DBM_003") || !strings.Contains(err.Error(), "实例连接不可达") {
		t.Fatalf("target err passthrough = %v", err)
	}
	ctxEn := i18n.WithLanguage(context.Background(), i18n.LangEnUS)
	_, err = e.Execute(ctxEn, pgSpec(root, 5, "shopdb"), time.Now())
	if err == nil || !strings.Contains(err.Error(), "get PostgreSQL connection info") ||
		!strings.Contains(err.Error(), "Instance connection unreachable") {
		t.Fatalf("en target err passthrough = %v", err)
	}
}

// TestPgDumpWholeInstanceListError 整实例展开 DatabaseNames 失败（实例未就绪）
// → 原因透传且按 ctx 语言展开。
func TestPgDumpWholeInstanceListError(t *testing.T) {
	d, _, _ := fakeDumpForPG(t)
	d.listErr = errcode.ErrDBMInstanceUnreachable
	e := NewExecutor("", "", helperExec(t), d)
	root := t.TempDir()
	_, err := e.Execute(context.Background(), pgSpec(root, 5, ""), time.Now())
	if err == nil || !strings.Contains(err.Error(), "list databases") ||
		!strings.Contains(err.Error(), "DBM_003") || !strings.Contains(err.Error(), "实例连接不可达") {
		t.Fatalf("list err passthrough = %v", err)
	}
	ctxEn := i18n.WithLanguage(context.Background(), i18n.LangEnUS)
	_, err = e.Execute(ctxEn, pgSpec(root, 5, ""), time.Now())
	if err == nil || !strings.Contains(err.Error(), "Instance connection unreachable") {
		t.Fatalf("en list err passthrough = %v", err)
	}
}
