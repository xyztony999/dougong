// Package backupx 是备份执行适配器（api-cron-backup.md §3.2 BackupExecutor
// 进程内契约承载）：tar 打包（纯 Go archive/tar）+ 数据库导出流 gzip（经
// database-mgmt OHS DumpSource——凭据解密在其域内完成 ⚠️A18）+ 产物写目标
// （本地目录 / rsync 推送）+ manifest 写入（D-10）+ 产物拉回/清理（download
// 与轮转清理通道）。
//
// rsync 一律 exec.CommandContext 字面量参数数组（R-08）；-e 的端口参数为
// 服务端校验后的整数（fmt %d 无注入面，T07 人工核对登记）。
package backupx

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	dbmgmtsvc "github.com/dougong/dougong/backend/internal/service/dbmgmt"
)

// 源/目标类型（backup_source_type / backup_target_type 枚举）。
const (
	KindSiteDir  = "site_dir"
	KindDatabase = "database"
	TypeLocal    = "local"
	TypeRsync    = "rsync"
)

// ErrArtifactMissing 产物文件缺失（面板外被删）→ CB_009。
var ErrArtifactMissing = errors.New("backupx: artifact missing")

// SourceSpec 是执行期源项（service 从 job 定义+实例档案组装；整实例全库项
// Database 为空，执行期经 DumpSource.DatabaseNames 展开，A-C6；v2.0：Engine
// 驱动 database 项执行分流——mysql/mariadb=mysqldump 流、mongodb=mongodump
// 归档〔整实例单归档不逐库展开，D-17〕；v2.3：postgres=pg_dump 直接落
// db-{实例名}-{库名}.sql.gz，整实例按 DatabaseNames 逐库展开，D-20；
// 存量 manifest 无 engine 字段读为 null——空值 omitempty）。
// Ref 是契约引用字段（§4.1.4 sourceSummary/§4.2.4 detail sources 共用形状
// {type, ref}，Gate 2 E1 修复）：site_dir→目录路径 / database→「实例名·库名」
// ——manifest 快照落盘，detail.sources 经 manifest 语义外发（A-C5）。
type SourceSpec struct {
	Kind         string `json:"type"`
	Ref          string `json:"ref"`
	Path         string `json:"path,omitempty"`
	InstanceID   int64  `json:"instanceId,omitempty"`
	InstanceName string `json:"instanceName,omitempty"` // 档案显示名（产物命名用）
	Database     string `json:"database,omitempty"`
	Engine       string `json:"engine,omitempty"` // db_engine（v2.0；mysql|mariadb|mongodb；v2.3 +postgres）
}

// SourceRef 组装 site_dir 项引用串（目录路径原样，E1）。
func SourceRef(path string) string { return path }

// DBRef 组装 database 项引用串（实例名·库名；库名缺省=* 整实例语义，E1）。
func DBRef(instanceName, database string) string {
	if database == "" {
		database = "*"
	}
	return instanceName + "·" + database
}

// TargetSpec 是执行期目标值对象（D-06：无凭据字段——ssh 免密由运行环境提供）。
type TargetSpec struct {
	Type string `json:"type"`
	Path string `json:"path"` // local 绝对路径 / rsync 远端根路径
	Host string `json:"host,omitempty"`
	User string `json:"user,omitempty"`
	Port int    `json:"port,omitempty"`
}

// JobSpec 是执行编排输入（trigger 时 job 定义快照，A-C10——执行期不回读
// job 行，运行中删除不中断执行）。
type JobSpec struct {
	JobID          int64
	Name           string
	Sources        []SourceSpec
	Target         TargetSpec
	RetentionCount int
}

// FileEntry 是产物清单项（manifest files 与 run.files 快照共用形态）。
type FileEntry struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

// Manifest 是产物自描述清单（D-10：{jobId, jobName, sources[], startedAt,
// finishedAt, files:[{name,size}]}——恢复时的核对依据）。
type Manifest struct {
	JobID      int64        `json:"jobId"`
	JobName    string       `json:"jobName"`
	Sources    []SourceSpec `json:"sources"`
	StartedAt  string       `json:"startedAt"`
	FinishedAt string       `json:"finishedAt"`
	Files      []FileEntry  `json:"files"`
}

// ManifestFileName manifest 文件名（产物目录内）。
const ManifestFileName = "manifest.json"

// ExecResult 是执行成功产物定位（run 终态回写载荷，I-04）。
type ExecResult struct {
	ArtifactPath string
	ArtifactSize int64
	Files        []FileEntry
}

// DumpSource 是 database-mgmt OHS 消费契约（§3.2 DbGateway.DumpDatabase 消费
// 登记：导出流 + 实况库清单；v2.0 扩 MongoDumpTarget——MongoDB 连接信息与
// 0600 临时密码文件，§4.10 OHS；v2.3 扩 PgDumpTarget——PostgreSQL 连接信息
// 与 0600 临时密码文件（PGPASSFILE 形态），D-20/D-31；实现=service/dbmgmt.Service，
// main 装配注入）。
type DumpSource interface {
	// DumpStream 单库导出流（凭据解密在 database-mgmt 域内完成）。
	DumpStream(ctx context.Context, instanceID int64, database string) (io.ReadCloser, error)
	// DatabaseNames 实况库清单（整实例全库展开，已滤系统库；v2.3 扩 postgres）。
	DatabaseNames(ctx context.Context, instanceID int64) ([]string, error)
	// MongoDumpTarget MongoDB 连接信息与登录信息（临时密码文件形态：路径跨
	// 边界、内容不跨边界——调用方把 PasswordFile 传给 mongodump --config，
	// 进程退出后必须调用 Release，D-17）。
	MongoDumpTarget(ctx context.Context, instanceID int64) (MongoDumpTarget, error)
	// PgDumpTarget PostgreSQL 连接信息与登录信息（临时密码文件形态：调用方
	// 以环境变量 PGPASSFILE 传路径给 pg_dump，进程退出后必须调用 Release，
	// D-20/D-31）。
	PgDumpTarget(ctx context.Context, instanceID int64) (PgDumpTarget, error)
}

// MongoDumpTarget 别名引用提供方定义（单一定义在 dbmgmt——§4.10 OHS 契约块；
// dbtools ReadyInfo 先例）。
type MongoDumpTarget = dbmgmtsvc.MongoDumpTarget

// PgDumpTarget 别名引用提供方定义（单一定义在 dbmgmt——§4.10 OHS 契约块，
// D-31）。
type PgDumpTarget = dbmgmtsvc.PgDumpTarget

// Executor 是 BackupExecutor 实现。
type Executor struct {
	rsyncBin       string
	mongodumpBin   string // mongodump 二进制（配置键 cron.mongodump_bin；LookPath 预解析）
	mongoLookupErr error  // mongodump 未检出原因（MongoDB 源执行时如实失败，不预阻断）
	pgDumpBin      string // pg_dump 二进制（配置键 cron.pg_dump_bin；LookPath 预解析）
	pgLookupErr    error  // pg_dump 未检出原因（PostgreSQL 源执行时如实失败，不预阻断）
	// v2.4 备份还原通道（WithRestoreTools 装配）。
	mongorestoreBin       string      // mongorestore 二进制（配置键 cron.mongorestore_bin）
	mongoRestoreLookupErr error       // mongorestore 未检出原因（MongoDB 源还原时如实失败）
	psqlBin               string      // psql 二进制（配置键 cron.psql_bin）
	psqlLookupErr         error       // psql 未检出原因（PostgreSQL 源还原时如实失败）
	restore               RestoreSink // database-mgmt RestoreStream OHS（MySQL 族覆盖导入）
	dump                  DumpSource
	clock                 func() time.Time
}

// NewExecutor 构造（rsyncBin 默认 "rsync"；mongodumpBin 默认 "mongodump"、
// pgDumpBin 默认 "pg_dump"，均经 exec.LookPath 预解析——缺失不阻断其他引擎
// 源备份，D-17/D-20；dump 为 database-mgmt OHS 视图）。
func NewExecutor(rsyncBin, mongodumpBin, pgDumpBin string, dump DumpSource) *Executor {
	if rsyncBin == "" {
		rsyncBin = "rsync"
	}
	if mongodumpBin == "" {
		mongodumpBin = "mongodump"
	}
	if pgDumpBin == "" {
		pgDumpBin = "pg_dump"
	}
	e := &Executor{
		rsyncBin: rsyncBin, mongodumpBin: mongodumpBin, pgDumpBin: pgDumpBin,
		dump: dump, clock: time.Now,
	}
	if p, err := exec.LookPath(mongodumpBin); err != nil {
		e.mongoLookupErr = err
	} else {
		e.mongodumpBin = p
	}
	if p, err := exec.LookPath(pgDumpBin); err != nil {
		e.pgLookupErr = err
	} else {
		e.pgDumpBin = p
	}
	return e
}

// Execute 执行一次备份（2.3 执行编排的逐源执行段）：产物目录
// {目标根}/{job 名}/{yyyyMMdd-HHmmss}/（D-10），每源一份产物文件+manifest；
// 任一源失败→整体失败（I-04），错误前缀列明失败源；失败时 best-effort 清理
// 半成品（local 直接删 / rsync 远端删）。
func (e *Executor) Execute(ctx context.Context, spec JobSpec, startedAt time.Time) (ExecResult, error) {
	ts := startedAt.UTC().Format("20060102-150405")
	staging, finalDir, err := e.prepareStaging(spec, spec.Name+"/"+ts)
	if err != nil {
		return ExecResult{}, err
	}
	res, execErr := e.executeStaging(ctx, spec, staging, startedAt)
	if execErr != nil {
		e.cleanupPartial(ctx, spec, staging, finalDir)
		return ExecResult{}, execErr
	}
	if spec.Target.Type == TypeRsync {
		if err := e.pushDir(ctx, spec.Target, staging, finalDir); err != nil {
			e.cleanupPartial(ctx, spec, staging, finalDir)
			return ExecResult{}, fmt.Errorf("rsync push: %w", err)
		}
		_ = os.RemoveAll(staging) // 推送完成暂存即弃（产物已在远端）
	}
	res.ArtifactPath = finalDir // local=绝对路径 / rsync=远端路径（I-04 终态定位）
	return res, nil
}

// prepareStaging 建立产物目录：local=目标内直接建（MkdirAll 0755）；rsync=
// 本地暂存目录（推送后即弃）。
func (e *Executor) prepareStaging(spec JobSpec, rel string) (staging, finalDir string, err error) {
	if spec.Target.Type == TypeLocal {
		dir := filepath.Join(spec.Target.Path, filepath.FromSlash(rel))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", "", fmt.Errorf("create artifact dir %s: %w", dir, err)
		}
		return dir, dir, nil
	}
	tmp, err := os.MkdirTemp("", "dougong-backup-*")
	if err != nil {
		return "", "", fmt.Errorf("create staging dir: %w", err)
	}
	return tmp, path.Join(spec.Target.Path, rel), nil // 远端路径恒 POSIX（path.Join）
}

// executeStaging 逐源写产物到 staging 目录并落 manifest（local/rsync 共用）。
func (e *Executor) executeStaging(ctx context.Context, spec JobSpec, staging string, startedAt time.Time) (ExecResult, error) {
	files := make([]FileEntry, 0, 8)
	sources := make([]SourceSpec, 0, len(spec.Sources)*2)
	siteSeq := 0
	for _, src := range spec.Sources {
		switch src.Kind {
		case KindSiteDir:
			siteSeq++
			if src.Ref == "" { // 兜底（正常由 service 投影层填，E1）：manifest 完备
				src.Ref = SourceRef(src.Path)
			}
			name := fmt.Sprintf("site-%d.tar.gz", siteSeq)
			size, err := tarGzDir(staging, name, src.Path)
			if err != nil {
				return ExecResult{}, fmt.Errorf("site_dir %s: %w", src.Path, err)
			}
			files = append(files, FileEntry{Name: name, Size: size})
			sources = append(sources, src)
		case KindDatabase:
			// v2.0（D-17）：MongoDB 源执行分流——mongodump 归档，指定库项
			// mongo-{实例名}-{库名}.archive.gz、整实例项单归档（不逐库展开）；
			// v2.3（D-20）：PostgreSQL 源走 pg_dump 直接落盘
			// db-{实例名}-{库名}.sql.gz（整实例按 DatabaseNames 逐库展开，与
			// MySQL 族同口径）；其余引擎沿既有逐库导出流（A-C6）。
			if src.Engine == "mongodb" {
				db := src.Database
				name := fmt.Sprintf("mongo-%s.archive.gz", sanitizeLabel(src.InstanceName))
				if db != "" {
					name = fmt.Sprintf("mongo-%s-%s.archive.gz", sanitizeLabel(src.InstanceName), sanitizeLabel(db))
				}
				size, err := e.mongoDumpOne(ctx, staging, name, src.InstanceID, db)
				if err != nil {
					return ExecResult{}, fmt.Errorf("database %s: %w", src.InstanceName, err)
				}
				files = append(files, FileEntry{Name: name, Size: size})
				executed := src
				executed.Ref = DBRef(src.InstanceName, db) // 整实例 ref={实例名}·*（D-10）
				sources = append(sources, executed)
				continue
			}
			dbs := []string{src.Database}
			if src.Database == "" { // 整实例全库：执行期展开（A-C6）
				names, err := e.dump.DatabaseNames(ctx, src.InstanceID)
				if err != nil {
					// 实例未就绪（提供方 DBM 语义）等：errcode 原因按 ctx 语言展开。
					var ec *errcode.Error
					if errors.As(err, &ec) {
						return ExecResult{}, fmt.Errorf("database %s: list databases: %s",
							src.InstanceName, localizedErrMessage(ctx, err))
					}
					return ExecResult{}, fmt.Errorf("database %s: list databases: %w", src.InstanceName, err)
				}
				if len(names) == 0 {
					return ExecResult{}, fmt.Errorf("database %s: instance has no databases", src.InstanceName)
				}
				dbs = names
			}
			for _, db := range dbs {
				name := fmt.Sprintf("db-%s-%s.sql.gz", sanitizeLabel(src.InstanceName), sanitizeLabel(db))
				var size int64
				var err error
				if src.Engine == "postgres" {
					size, err = e.pgDumpOne(ctx, staging, name, src.InstanceID, db)
				} else {
					size, err = e.dumpOne(ctx, staging, name, src.InstanceID, db)
				}
				if err != nil {
					return ExecResult{}, fmt.Errorf("database %s/%s: %w", src.InstanceName, db, err)
				}
				files = append(files, FileEntry{Name: name, Size: size})
				executed := src
				executed.Database = db
				executed.Ref = DBRef(src.InstanceName, db) // 展开后逐库引用（E1）
				sources = append(sources, executed)
			}
		default:
			return ExecResult{}, fmt.Errorf("source kind %q invalid", src.Kind)
		}
	}
	finished := e.clock().UTC()
	manifest := Manifest{
		JobID: spec.JobID, JobName: spec.Name, Sources: sources,
		StartedAt:  startedAt.UTC().Format(time.RFC3339),
		FinishedAt: finished.Format(time.RFC3339),
		Files:      files,
	}
	if err := writeJSONFile(filepath.Join(staging, ManifestFileName), manifest); err != nil {
		return ExecResult{}, fmt.Errorf("write manifest: %w", err)
	}
	var total int64
	for _, f := range files {
		total += f.Size
	}
	mStat, err := os.Stat(filepath.Join(staging, ManifestFileName))
	if err != nil {
		return ExecResult{}, fmt.Errorf("stat manifest: %w", err)
	}
	return ExecResult{Files: files, ArtifactSize: total + mStat.Size()}, nil
}

// mongoDumpOne MongoDB 归档（v2.0/D-17）：取 MongoDumpTarget（登录信息在
// database-mgmt 域内解密并落 0600 临时密码文件）→ mongodump 参数数组执行
// （密码仅经 --config，不进 argv/env）→ 进程退出（含失败）后 Release 删除
// 临时文件。失败原因可辨：未找到 mongodump / 版本过旧（不支持 --config，需
// database tools 100.3 及以上）/ 实例未就绪（提供方 DBM 语义）/ stderr 首行。
func (e *Executor) mongoDumpOne(ctx context.Context, staging, name string, instanceID int64, database string) (int64, error) {
	if e.mongoLookupErr != nil {
		return 0, fmt.Errorf(i18n.T(ctx,
			"mongodump 不可用（未在 PATH 检出 %q，请安装 MongoDB Database Tools 100.3 及以上）: %v",
			"mongodump is unavailable (not found in PATH: %q; install MongoDB Database Tools 100.3 or later): %v"),
			e.mongodumpBin, e.mongoLookupErr)
	}
	t, err := e.dump.MongoDumpTarget(ctx, instanceID)
	if err != nil {
		return 0, fmt.Errorf(i18n.T(ctx,
			"获取 MongoDB 连接信息: %v", "get MongoDB connection info: %v"),
			localizedErrMessage(ctx, err))
	}
	if t.Release != nil {
		defer t.Release() // 进程退出（含失败）后删除临时密码文件（D-17 边界义务）
	}
	out := filepath.Join(staging, name)
	args := []string{
		"--host", t.Host,
		"--port", strconv.Itoa(t.Port),
		"--username", t.Username,
		"--authenticationDatabase", t.AuthDatabase,
		"--config", t.PasswordFile,
	}
	if database != "" {
		args = append(args, "--db", database)
	}
	args = append(args, "--archive", out, "--gzip")
	cmd := exec.CommandContext(ctx, e.mongodumpBin, args...) // 字面量参数数组（R-08）
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return 0, classifyMongoDumpFailure(ctx, err, stderr.String())
	}
	st, err := os.Stat(out)
	if err != nil {
		return 0, fmt.Errorf("stat archive: %w", err)
	}
	return st.Size(), nil
}

// classifyMongoDumpFailure mongodump 退出码/stderr 归一为可读失败原因
// （MongoDumper 领域服务语义，§4.2.1；--config 不被识别=database tools 过旧）。
func classifyMongoDumpFailure(ctx context.Context, runErr error, stderr string) error {
	line := stderr
	if i := strings.IndexByte(line, '\n'); i >= 0 {
		line = line[:i]
	}
	line = strings.TrimSpace(line)
	if line != "" {
		low := strings.ToLower(line)
		if strings.Contains(low, "config") && (strings.Contains(low, "unknown") ||
			strings.Contains(low, "unrecognized") || strings.Contains(low, "parse") ||
			strings.Contains(low, "not supported") || strings.Contains(low, "invalid option")) {
			return fmt.Errorf(i18n.T(ctx,
				"mongodump 版本过旧（不支持 --config），需 MongoDB Database Tools 100.3 及以上: %s",
				"mongodump is too old (does not support --config); MongoDB Database Tools 100.3 or later is required: %s"), line)
		}
		return fmt.Errorf(i18n.T(ctx, "mongodump 失败: %s", "mongodump failed: %s"), line)
	}
	return fmt.Errorf(i18n.T(ctx, "mongodump 失败: %v", "mongodump failed: %v"), runErr)
}

// pgDumpOne PostgreSQL 单库备份（v2.3/D-20）：取 PgDumpTarget（登录信息在
// database-mgmt 域内解密并落 0600 临时密码文件）→ pg_dump --version 探测
// （主版本 < 14 拒绝）→ 参数数组执行 pg_dump（R-08；PGPASSFILE 环境变量仅
// 传文件路径，密码不进 argv/env 值/日志）→ stdout 经 gzip 落产物 → 进程
// 退出（含失败）后 Release 删除临时文件；失败清理半成品。失败原因可辨且
// 双语：未找到 pg_dump / 版本不适 / 实例未就绪（提供方 DBM 语义）/ stderr 首行。
func (e *Executor) pgDumpOne(ctx context.Context, staging, name string, instanceID int64, database string) (int64, error) {
	if e.pgLookupErr != nil {
		return 0, errors.New(i18n.T(ctx,
			"未找到 pg_dump，请安装 postgresql-client",
			"pg_dump not found, please install postgresql-client"))
	}
	t, err := e.dump.PgDumpTarget(ctx, instanceID)
	if err != nil {
		return 0, fmt.Errorf(i18n.T(ctx, "获取 PostgreSQL 连接信息: %v", "get PostgreSQL connection info: %v"),
			localizedErrMessage(ctx, err))
	}
	if t.Release != nil {
		defer t.Release() // 进程退出（含失败）后删除临时密码文件（D-20 边界义务）
	}
	if err := e.checkPgDumpVersion(ctx); err != nil {
		return 0, err
	}
	out := filepath.Join(staging, name)
	outFile, err := os.Create(out)
	if err != nil {
		return 0, fmt.Errorf("create artifact: %w", err)
	}
	gz := gzip.NewWriter(outFile)
	args := []string{
		"--no-password",
		"--host=127.0.0.1",
		"--port=" + strconv.Itoa(t.Port),
		"--username=" + t.Username,
		"--dbname=" + database,
		"--no-owner",
		"--no-privileges",
	}
	cmd := exec.CommandContext(ctx, e.pgDumpBin, args...) // 字面量参数数组（R-08）
	cmd.Env = append(os.Environ(), "PGPASSFILE="+t.PasswordFile)
	cmd.Stdout = gz
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	gzErr := gz.Close()
	closeErr := outFile.Close()
	if runErr != nil {
		_ = os.Remove(out) // 失败清理半成品（I-04 failure 不可下载）
		return 0, classifyPgDumpFailure(ctx, runErr, stderr.String())
	}
	if gzErr != nil {
		_ = os.Remove(out)
		return 0, fmt.Errorf("gzip close: %w", gzErr)
	}
	if closeErr != nil {
		_ = os.Remove(out)
		return 0, fmt.Errorf("close artifact: %w", closeErr)
	}
	st, err := os.Stat(out)
	if err != nil {
		return 0, fmt.Errorf("stat artifact: %w", err)
	}
	return st.Size(), nil
}

// checkPgDumpVersion 以 `pg_dump --version` 探测主版本；< 14 或无法识别 →
// 版本不适（D-20 失败原因可辨）。每次执行探测（本地快速、无状态缓存——避免
// 二进制替换后沿用旧结论）。
func (e *Executor) checkPgDumpVersion(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, e.pgDumpBin, "--version")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf(i18n.T(ctx, "查询 pg_dump 版本失败: %v", "failed to query pg_dump version: %v"), err)
	}
	major, ok := parsePgDumpMajorVersion(string(out))
	if !ok || major < 14 {
		return errors.New(i18n.T(ctx,
			"pg_dump 版本不适，需 14 及以上",
			"pg_dump version is not supported; version 14 or later is required"))
	}
	return nil
}

var pgDumpVersionRe = regexp.MustCompile(`(?i)pg_dump\s*\(PostgreSQL\)\s*(\d+)`)

// parsePgDumpMajorVersion 从 `pg_dump --version` 输出解析主版本（典型形态
// `pg_dump (PostgreSQL) 16.4`；无法匹配时退化为扫描首个 `数字.` 段）。
func parsePgDumpMajorVersion(out string) (int, bool) {
	if m := pgDumpVersionRe.FindStringSubmatch(out); len(m) == 2 {
		if n, err := strconv.Atoi(m[1]); err == nil {
			return n, true
		}
	}
	for i := 0; i < len(out); i++ {
		if out[i] < '0' || out[i] > '9' {
			continue
		}
		j := i
		for j < len(out) && out[j] >= '0' && out[j] <= '9' {
			j++
		}
		if j < len(out) && out[j] == '.' {
			if n, err := strconv.Atoi(out[i:j]); err == nil {
				return n, true
			}
		}
		i = j - 1
	}
	return 0, false
}

// classifyPgDumpFailure pg_dump 退出码/stderr 归一为可读失败原因（PgDumper
// 领域语义；stderr 首行原样透传——外部命令原始输出不翻译，前缀按请求语言）。
func classifyPgDumpFailure(ctx context.Context, runErr error, stderr string) error {
	line := stderr
	if i := strings.IndexByte(line, '\n'); i >= 0 {
		line = line[:i]
	}
	line = strings.TrimSpace(line)
	if line != "" {
		return fmt.Errorf(i18n.T(ctx, "pg_dump 失败: %s", "pg_dump failed: %s"), line)
	}
	return fmt.Errorf(i18n.T(ctx, "pg_dump 失败: %v", "pg_dump failed: %v"), runErr)
}

// localizedErrMessage 将提供方 errcode 按 ctx 语言展开（保留 symbol 便于
// 失败原因仍是机器可辨的 DBM 码；非 errcode 原样返回）。外部命令原始输出等
// 仍按原文透传。
func localizedErrMessage(ctx context.Context, err error) string {
	var ec *errcode.Error
	if errors.As(err, &ec) {
		loc := ec.Localized(i18n.FromContext(ctx))
		return loc.Symbol() + ": " + loc.Message()
	}
	return err.Error()
}

// cleanupPartial 失败清理（best-effort）：暂存目录连同其 job 级父目录（local；
// I-01 互斥保证同 job 无并发产物，父目录属本 run 专属）+ rsync 远端删——
// 半成品不残留为可下载假象（I-04 failure 不可下载）。
func (e *Executor) cleanupPartial(ctx context.Context, spec JobSpec, staging, finalDir string) {
	if spec.Target.Type == TypeRsync {
		_ = os.RemoveAll(staging)
		if err := e.removeRemote(ctx, spec.Target, finalDir); err != nil {
			slogWarn(ctx, "backupx: cleanup partial remote artifact", "path", finalDir, "err", err)
		}
		return
	}
	_ = os.RemoveAll(filepath.Dir(staging)) // {目标根}/{job 名} 整组（本 run 专属）
}

// dumpOne 单库导出：OHS 流 → gzip → 产物文件。
func (e *Executor) dumpOne(ctx context.Context, staging, name string, instanceID int64, db string) (int64, error) {
	stream, err := e.dump.DumpStream(ctx, instanceID, db)
	if err != nil {
		return 0, fmt.Errorf("dump open: %s", localizedErrMessage(ctx, err))
	}
	defer func() { _ = stream.Close() }()
	out, err := os.Create(filepath.Join(staging, name))
	if err != nil {
		return 0, fmt.Errorf("create artifact: %w", err)
	}
	gz := gzip.NewWriter(out)
	_, copyErr := io.Copy(gz, stream)
	gzErr := gz.Close()
	if cerr := out.Close(); cerr != nil {
		return 0, fmt.Errorf("close artifact: %w", cerr)
	}
	if copyErr != nil {
		return 0, fmt.Errorf("dump copy: %w", copyErr)
	}
	if gzErr != nil {
		return 0, fmt.Errorf("gzip close: %w", gzErr)
	}
	st, err := os.Stat(filepath.Join(staging, name))
	if err != nil {
		return 0, fmt.Errorf("stat artifact: %w", err)
	}
	return st.Size(), nil
}

// tarGzDir 站点目录打包（纯 Go：目录/常规文件内容 + 符号链接条目不跟随——
// 防逃逸；其余类型跳过）。返回产物字节数。
func tarGzDir(staging, name, srcDir string) (int64, error) {
	out, err := os.Create(filepath.Join(staging, name))
	if err != nil {
		return 0, fmt.Errorf("create archive: %w", err)
	}
	gz := gzip.NewWriter(out)
	tw := tar.NewWriter(gz)
	walkErr := filepath.WalkDir(srcDir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(srcDir, p)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		hdr, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		hdr.Name = filepath.ToSlash(rel)
		switch {
		case d.IsDir():
			hdr.Typeflag = tar.TypeDir
			if err := tw.WriteHeader(hdr); err != nil {
				return fmt.Errorf("write dir header %s: %w", rel, err)
			}
		case info.Mode()&os.ModeSymlink != 0:
			link, lerr := os.Readlink(p)
			if lerr != nil {
				return fmt.Errorf("read link %s: %w", rel, lerr)
			}
			hdr.Typeflag = tar.TypeSymlink
			hdr.Linkname = filepath.ToSlash(link)
			hdr.Size = 0
			if err := tw.WriteHeader(hdr); err != nil {
				return fmt.Errorf("write link header %s: %w", rel, err)
			}
		case info.Mode().IsRegular():
			if err := tw.WriteHeader(hdr); err != nil {
				return fmt.Errorf("write file header %s: %w", rel, err)
			}
			f, ferr := os.Open(p)
			if ferr != nil {
				return fmt.Errorf("open %s: %w", rel, ferr)
			}
			_, cerr := io.Copy(tw, f)
			_ = f.Close()
			if cerr != nil {
				return fmt.Errorf("copy %s: %w", rel, cerr)
			}
		default: // socket/device/fifo 等：跳过（打包语义外，如实不含）
			return nil
		}
		return nil
	})
	twErr := tw.Close()
	gzErr := gz.Close()
	if cerr := out.Close(); cerr != nil {
		return 0, fmt.Errorf("close archive: %w", cerr)
	}
	if walkErr != nil {
		return 0, fmt.Errorf("walk %s: %w", srcDir, walkErr)
	}
	if twErr != nil {
		return 0, fmt.Errorf("tar close: %w", twErr)
	}
	if gzErr != nil {
		return 0, fmt.Errorf("gzip close: %w", gzErr)
	}
	st, err := os.Stat(filepath.Join(staging, name))
	if err != nil {
		return 0, fmt.Errorf("stat archive: %w", err)
	}
	return st.Size(), nil
}

// writeJSONFile 写 JSON 文件（0644）。
func writeJSONFile(p string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	return os.WriteFile(p, append(b, '\n'), 0o644)
}

// sanitizeLabel 文件名安全化（实例名/库名可能含 ':'、'/'、空格等——socket
// 路径形态实例名）。
func sanitizeLabel(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9',
			r == '.', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "x"
	}
	return b.String()
}

// slogWarn 结构化日志（log/slog 标准库，adapter 无请求语义仍携带 ctx）。
func slogWarn(ctx context.Context, msg string, args ...any) {
	slog.WarnContext(ctx, msg, args...)
}
