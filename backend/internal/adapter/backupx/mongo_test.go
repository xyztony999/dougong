package backupx

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ---- v0.7 MongoDB 备份（mongodump 归档）测试 ----
//
// mongodump 二进制以「测试主进程 helper 模式」替身（exec 自己 re-exec 测试
// 二进制——跨平台稳定，无 shell 脚本；BE_MONGODUMP_HELPER=1 时 TestMain 拦截，
// 解析 mongodump 形态参数并按注入环境变量行动）。

func TestMain(m *testing.M) {
	if os.Getenv("BE_MONGODUMP_HELPER") == "1" {
		runMongodumpHelper()
		return
	}
	if os.Getenv("BE_PGDUMP_HELPER") == "1" {
		runPgDumpHelper()
		return
	}
	if os.Getenv("BE_MONGORESTORE_HELPER") == "1" {
		runMongorestoreHelper()
		return
	}
	if os.Getenv("BE_PSQL_HELPER") == "1" {
		runPsqlHelper()
		return
	}
	os.Exit(m.Run())
}

// runMongodumpHelper 模拟 mongodump：从参数提取 --archive 路径写产物文件；
// MONGO_HELPER_FAIL=1 时向 stderr 输出 MONGO_HELPER_STDERR 首行并以码 3 退出。
func runMongodumpHelper() {
	archive := ""
	for i, a := range os.Args {
		if a == "--archive" && i+1 < len(os.Args) {
			archive = os.Args[i+1]
		}
	}
	if archive == "" {
		fmt.Fprintln(os.Stderr, "helper: no --archive argument")
		os.Exit(2)
	}
	if err := os.WriteFile(archive, []byte("mongo-archive-bytes"), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "helper: write archive: %v\n", err)
		os.Exit(4)
	}
	if os.Getenv("MONGO_HELPER_FAIL") == "1" {
		fmt.Fprintln(os.Stderr, os.Getenv("MONGO_HELPER_STDERR"))
		os.Exit(3)
	}
	os.Exit(0)
}

// helperExec 可执行的替身 mongodump（=测试二进制自身 + helper 环境变量）。
func helperExec(t *testing.T) string {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	return exe
}

// mongoSpec 单 MongoDB 源任务快照。
func mongoSpec(root string, instanceID int64, database string) JobSpec {
	src := SourceSpec{Kind: KindDatabase, InstanceID: instanceID,
		InstanceName: "localhost-27017", Engine: "mongodb", Database: database,
		Ref: DBRef("localhost-27017", database)}
	return JobSpec{
		JobID: 10, Name: "mongojob",
		Sources:        []SourceSpec{src},
		Target:         TargetSpec{Type: TypeLocal, Path: root},
		RetentionCount: 3,
	}
}

// fakeDumpForMongo 返回指向真实临时密码文件的 MongoDumpTarget 替身，并记录
// Release 调用。
func fakeDumpForMongo(t *testing.T) (*fakeDump, *bool) {
	t.Helper()
	dir := t.TempDir()
	pf := filepath.Join(dir, "pw.conf")
	if err := os.WriteFile(pf, []byte("password: \"x\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	released := false
	d := &fakeDump{}
	d.mongoOverride = &MongoDumpTarget{
		Engine: "mongodb", Host: "127.0.0.1", Port: 27017,
		Username: "dg", AuthDatabase: "admin", InstanceName: "localhost-27017",
		PasswordFile: pf,
		Release:      func() { released = true },
	}
	return d, &released
}

// TestMongoDumpWholeInstanceSingleArchive 整实例项单归档（D-17：不逐库展开，
// 文件名 mongo-{实例名}.archive.gz；参数含 --host/--port/--username/
// --authenticationDatabase/--config/--archive/--gzip；进程退出后 Release 被调）。
func TestMongoDumpWholeInstanceSingleArchive(t *testing.T) {
	root := t.TempDir()
	d, released := fakeDumpForMongo(t)
	e := NewExecutor("", helperExec(t), "", d)
	t.Setenv("BE_MONGODUMP_HELPER", "1")
	res, err := e.Execute(context.Background(), mongoSpec(root, 5, ""), time.Now())
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if len(res.Files) != 1 || res.Files[0].Name != "mongo-localhost-27017.archive.gz" {
		t.Fatalf("files = %+v, want single mongo-localhost-27017.archive.gz", res.Files)
	}
	if res.Files[0].Size == 0 {
		t.Fatalf("archive empty")
	}
	if !*released {
		t.Fatalf("Release not called after mongodump exit")
	}
	// manifest sources：整实例 ref={实例名}·* + engine=mongodb。
	m, err := e.ReadManifestPath(context.Background(), res.ArtifactPath, 0)
	if err != nil {
		t.Fatalf("manifest: %v", err)
	}
	if len(m.Sources) != 1 || m.Sources[0].Ref != "localhost-27017·*" || m.Sources[0].Engine != "mongodb" {
		t.Fatalf("manifest source = %+v", m.Sources)
	}
}

// TestMongoDumpNamedDatabaseArchive 指定库项：mongo-{实例名}-{库名}.archive.gz
// + 参数含 --db。
func TestMongoDumpNamedDatabaseArchive(t *testing.T) {
	root := t.TempDir()
	d, _ := fakeDumpForMongo(t)
	e := NewExecutor("", helperExec(t), "", d)
	t.Setenv("BE_MONGODUMP_HELPER", "1")
	res, err := e.Execute(context.Background(), mongoSpec(root, 5, "shopdb"), time.Now())
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if len(res.Files) != 1 || res.Files[0].Name != "mongo-localhost-27017-shopdb.archive.gz" {
		t.Fatalf("files = %+v, want mongo-localhost-27017-shopdb.archive.gz", res.Files)
	}
	m, _ := e.ReadManifestPath(context.Background(), res.ArtifactPath, 0)
	if m.Sources[0].Ref != "localhost-27017·shopdb" || m.Sources[0].Database != "shopdb" {
		t.Fatalf("manifest source = %+v", m.Sources[0])
	}
}

// TestMongoDumpFailureStderrFirstLine 执行失败（退出码非 0）→ 整体失败 +
// stderr 首行归一为可读原因。
func TestMongoDumpFailureStderrFirstLine(t *testing.T) {
	root := t.TempDir()
	d, released := fakeDumpForMongo(t)
	e := NewExecutor("", helperExec(t), "", d)
	t.Setenv("BE_MONGODUMP_HELPER", "1")
	t.Setenv("MONGO_HELPER_FAIL", "1")
	t.Setenv("MONGO_HELPER_STDERR", "2026-11-30T10:00:00.123+0800 E QUERY  [main] error running auth")
	_, err := e.Execute(context.Background(), mongoSpec(root, 5, ""), time.Now())
	if err == nil {
		t.Fatal("want failure")
	}
	if !strings.Contains(err.Error(), "mongojob") && !strings.Contains(err.Error(), "localhost-27017") {
		t.Fatalf("error must identify failing source: %v", err)
	}
	if !strings.Contains(err.Error(), "mongodump 失败") ||
		!strings.Contains(err.Error(), "error running auth") {
		t.Fatalf("error must carry stderr first line: %v", err)
	}
	if !*released {
		t.Fatalf("Release must be called on failure path too")
	}
	// 半成品清理：失败不留可下载假象（I-04）。
	entries, _ := os.ReadDir(root)
	if len(entries) != 0 {
		t.Fatalf("partial artifacts not cleaned: %v", entries)
	}
}

// TestMongoDumpVersionTooOldClassified --config 不被识别 → 版本过旧专文案
// （需 database tools ≥ 100.3）。
func TestMongoDumpVersionTooOldClassified(t *testing.T) {
	err := classifyMongoDumpFailure(context.Background(), fmt.Errorf("exit status 2"),
		"Error parsing command line: unknown long option --config\ntry 'mongodump --help'")
	if !strings.Contains(err.Error(), "版本过旧") || !strings.Contains(err.Error(), "100.3") {
		t.Fatalf("classify = %v, want version-too-old message", err)
	}
	// 普通 stderr → 首行直出。
	err = classifyMongoDumpFailure(context.Background(), fmt.Errorf("exit status 14"), "authentication failed\nextra")
	if !strings.Contains(err.Error(), "mongodump 失败: authentication failed") {
		t.Fatalf("classify = %v", err)
	}
	// 无 stderr → 回落运行错误。
	err = classifyMongoDumpFailure(context.Background(), fmt.Errorf("exit status 1"), "")
	if !strings.Contains(err.Error(), "mongodump 失败") {
		t.Fatalf("classify = %v", err)
	}
}

// TestMongoDumpBinaryMissingReason mongodump 未检出（LookPath 预解析失败）→
// MongoDB 源执行时如实失败（非 Mongo 源不受影响）。
func TestMongoDumpBinaryMissingReason(t *testing.T) {
	root := t.TempDir()
	d, _ := fakeDumpForMongo(t)
	e := NewExecutor("", "dougong-definitely-absent-mongodump", "", d)
	_, err := e.Execute(context.Background(), mongoSpec(root, 5, ""), time.Now())
	if err == nil || !strings.Contains(err.Error(), "mongodump") || !strings.Contains(err.Error(), "100.3") {
		t.Fatalf("missing binary err = %v, want install hint", err)
	}
	// MongoDumpTarget 替身失败（实例未就绪类，DBM 语义）→ 原因透传。
	d2, _ := fakeDumpForMongo(t)
	d2.mongoErr = fmt.Errorf("DBM_003: 实例连接不可达")
	e2 := NewExecutor("", helperExec(t), "", d2)
	_, err = e2.Execute(context.Background(), mongoSpec(root, 5, ""), time.Now())
	if err == nil || !strings.Contains(err.Error(), "获取 MongoDB 连接信息") {
		t.Fatalf("target err passthrough = %v", err)
	}
}
