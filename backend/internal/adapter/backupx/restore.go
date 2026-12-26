package backupx

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/i18n"
	dbmgmtsvc "github.com/dougong/dougong/backend/internal/service/dbmgmt"
)

// restore.go 是备份还原适配器（api-cron-backup.md v2.4 §3.2 RestoreExecutor）：
// 站点目录同盘暂存解压 + 改名换入（D-24）、数据库按引擎分流导入（D-25：
// MySQL/MariaDB 经 database-mgmt RestoreStream、PostgreSQL 删库重建后 psql 导入、
// MongoDB mongorestore --drop）。外部命令一律参数数组（R-08），密码仅经临时
// 密码文件（--config / PGPASSFILE），不进 argv。

// RestoreSink 是 database-mgmt OHS RestoreStream 消费契约（v2.4 D-25 / api-
// database-mgmt.md v2.10 §4.10 ⑤）：MySQL/MariaDB 以产物 SQL 流为输入、用其
// 已存凭据建连覆盖导入（库不存在先建库；凭据解密在其域内完成）。
type RestoreSink interface {
	RestoreStream(ctx context.Context, instanceID int64, database string, sqlStream io.Reader) error
}

// WithRestoreTools 装配还原通道：mongorestore / psql 二进制（配置键
// cron.mongorestore_bin / cron.psql_bin，经 exec.LookPath 预解析——缺失不阻断
// 其他引擎源还原，对应源执行时如实失败）与 RestoreSink（database-mgmt OHS）。
// 返回同一实例（链式装配）。
func (e *Executor) WithRestoreTools(mongorestoreBin, psqlBin string, sink RestoreSink) *Executor {
	if mongorestoreBin == "" {
		mongorestoreBin = "mongorestore"
	}
	if psqlBin == "" {
		psqlBin = "psql"
	}
	e.mongorestoreBin, e.psqlBin, e.restore = mongorestoreBin, psqlBin, sink
	if p, err := exec.LookPath(mongorestoreBin); err != nil {
		e.mongoRestoreLookupErr = err
	} else {
		e.mongorestoreBin = p
	}
	if p, err := exec.LookPath(psqlBin); err != nil {
		e.psqlLookupErr = err
	} else {
		e.psqlBin = p
	}
	return e
}

// ArtifactNameFor 返回 manifest 源项对应的产物文件名（与 executeStaging 命名
// 同构，D-10/D-17/D-20）。siteOrdinal 为该项在全部 site_dir 项中的序号（从 1 起）；
// 数据库项须为展开后的逐库项（Database 非空）。
func ArtifactNameFor(src SourceSpec, siteOrdinal int) string {
	switch src.Kind {
	case KindSiteDir:
		return fmt.Sprintf("site-%d.tar.gz", siteOrdinal)
	case KindDatabase:
		if src.Engine == "mongodb" {
			if src.Database != "" {
				return fmt.Sprintf("mongo-%s-%s.archive.gz", sanitizeLabel(src.InstanceName), sanitizeLabel(src.Database))
			}
			return fmt.Sprintf("mongo-%s.archive.gz", sanitizeLabel(src.InstanceName))
		}
		return fmt.Sprintf("db-%s-%s.sql.gz", sanitizeLabel(src.InstanceName), sanitizeLabel(src.Database))
	}
	return ""
}

// ExtractSiteDir 把站点目录产物 tar.gz 解压到同盘暂存目录（D-24）。先整卷扫描
// 归档拒绝越界条目（绝对路径、上跳路径、符号链接、硬链接与其他非常规类型），
// 再落盘；任一条目非法整体失败，暂存目录内容不完整（调用方清理）。
func (e *Executor) ExtractSiteDir(ctx context.Context, archivePath, stagingDir string) (int, error) {
	f, err := os.Open(archivePath)
	if err != nil {
		return 0, fmt.Errorf("open archive: %w", err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return 0, fmt.Errorf("open gzip: %w", err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	count := 0
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return count, fmt.Errorf("read archive entry: %w", err)
		}
		if err := validateTarEntry(hdr); err != nil {
			return count, err
		}
		rel := filepath.FromSlash(hdr.Name)
		dst := filepath.Join(stagingDir, rel)
		if !withinDir(stagingDir, dst) {
			return count, fmt.Errorf("archive entry %q escapes staging dir", hdr.Name)
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(dst, 0o755); err != nil {
				return count, fmt.Errorf("mkdir %s: %w", hdr.Name, err)
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return count, fmt.Errorf("mkdir parent of %s: %w", hdr.Name, err)
			}
			out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, permOf(hdr))
			if err != nil {
				return count, fmt.Errorf("create %s: %w", hdr.Name, err)
			}
			if _, cerr := io.Copy(out, tr); cerr != nil {
				out.Close()
				return count, fmt.Errorf("write %s: %w", hdr.Name, cerr)
			}
			if cerr := out.Close(); cerr != nil {
				return count, fmt.Errorf("close %s: %w", hdr.Name, cerr)
			}
			_ = os.Chtimes(dst, time.Now(), hdr.ModTime)
		}
		count++
	}
	return count, nil
}

// validateTarEntry 拒绝绝对路径、上跳路径、符号链接/硬链接条目与其他非常规
// 类型（D-24 防逃逸）。
func validateTarEntry(hdr *tar.Header) error {
	name := path.Clean(filepath.ToSlash(hdr.Name))
	if name == "" || name == "." {
		return nil // 归档根条目（打包时 rel="." 已跳过；容错）
	}
	if strings.HasPrefix(name, "/") || strings.HasPrefix(filepath.ToSlash(hdr.Name), "/") {
		return fmt.Errorf("archive entry %q: absolute path rejected", hdr.Name)
	}
	if name == ".." || strings.HasPrefix(name, "../") {
		return fmt.Errorf("archive entry %q: parent traversal rejected", hdr.Name)
	}
	switch hdr.Typeflag {
	case tar.TypeDir, tar.TypeReg:
		return nil
	case tar.TypeSymlink, tar.TypeLink:
		return fmt.Errorf("archive entry %q: link entries rejected", hdr.Name)
	default:
		return fmt.Errorf("archive entry %q: unsupported entry type %q", hdr.Name, string(hdr.Typeflag))
	}
}

// withinDir 判定 target 是否位于 base 目录之内（ filepath.EvalSymlinks 之前的
// 词法判定；暂存目录由本进程新建，无符号链接前置）。
func withinDir(base, target string) bool {
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// permOf 归档文件权限（仅保留 rwx 位与可执行位，常规文件不设 setuid 等特殊位）。
func permOf(hdr *tar.Header) os.FileMode {
	return hdr.FileInfo().Mode().Perm() & 0o777
}

// SwapInDir 改名换入（D-24：目标 → old，暂存 → 目标，两次 rename；第二次失败
// 时把 old 改回目标以恢复原状）。成功后删除 old 目录（best-effort）。
func (e *Executor) SwapInDir(ctx context.Context, target, staging, old string) error {
	if err := os.Rename(target, old); err != nil {
		return fmt.Errorf("move current dir aside: %w", err)
	}
	if err := os.Rename(staging, target); err != nil {
		if berr := os.Rename(old, target); berr != nil {
			return fmt.Errorf("swap in: %v (restore original failed: %v)", err, berr)
		}
		return fmt.Errorf("swap in: %w", err)
	}
	if err := os.RemoveAll(old); err != nil {
		slogWarn(ctx, "backupx: remove replaced directory deferred", "path", old, "err", err)
	}
	return nil
}

// SnapshotSiteDir 站点目录恢复前快照（D-22：tar.gz 打包当前目录，与备份打包
// 同一通道）。返回快照字节数。
func (e *Executor) SnapshotSiteDir(ctx context.Context, srcDir, outFile string) (int64, error) {
	return tarGzDir(filepath.Dir(outFile), filepath.Base(outFile), srcDir)
}

// RestoreMySQL MySQL/MariaDB 覆盖导入（D-25）：产物 sql.gz 解压为流 → database-
// mgmt RestoreStream（已存凭据建连、库不存在先建库、字符集沿转储文件、实例忙锁
// 覆盖还原任务）。
func (e *Executor) RestoreMySQL(ctx context.Context, instanceID int64, database, sqlGzPath string) error {
	if e.restore == nil {
		return errors.New("restore sink not configured")
	}
	f, err := os.Open(sqlGzPath)
	if err != nil {
		return fmt.Errorf("open dump: %w", err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("open gzip: %w", err)
	}
	defer gz.Close()
	return e.restore.RestoreStream(ctx, instanceID, database, gz)
}

// RestorePostgreSQL PostgreSQL 删库重建后导入（D-25）：记录原属主 → 终止目标库
// 活动连接 → DROP DATABASE → 按原属主 CREATE DATABASE → psql 以 ON_ERROR_STOP=1
// 导入纯 SQL 转储；密码经 PGPASSFILE 临时文件（PgDumpTarget，进程退出后 Release）。
// pg_dump 纯 SQL 转储不含清理语句，故须先清库（设计默认，待复核）。
func (e *Executor) RestorePostgres(ctx context.Context, instanceID int64, database, sqlGzPath string) error {
	if e.psqlLookupErr != nil {
		return fmt.Errorf(i18n.T(ctx,
			"未找到 psql，请安装 postgresql-client（%v）",
			"psql not found, please install postgresql-client (%v)"), e.psqlLookupErr)
	}
	t, err := e.dump.PgDumpTarget(ctx, instanceID)
	if err != nil {
		return fmt.Errorf(i18n.T(ctx, "获取 PostgreSQL 连接信息: %v", "get PostgreSQL connection info: %v"),
			localizedErrMessage(ctx, err))
	}
	if t.Release != nil {
		defer t.Release()
	}
	ident, err := pgQuoteIdent(database)
	if err != nil {
		return err
	}
	lit := strings.ReplaceAll(database, "'", "''")
	base := []string{
		"--no-password",
		"--host=127.0.0.1",
		"--port=" + strconv.Itoa(t.Port),
		"--username=" + t.Username,
		"--no-psqlrc",
		"--set=ON_ERROR_STOP=1",
	}
	run := func(dbname string, stdin io.Reader, extra ...string) (stdout, stderr string, runErr error) {
		args := append(append([]string{}, base...), "--dbname="+dbname)
		args = append(args, extra...)
		cmd := exec.CommandContext(ctx, e.psqlBin, args...) // 字面量参数数组（R-08）
		cmd.Env = append(os.Environ(), "PGPASSFILE="+t.PasswordFile)
		var out, errb strings.Builder
		cmd.Stdout, cmd.Stderr = &out, &errb
		if stdin != nil {
			cmd.Stdin = stdin
		}
		runErr = cmd.Run()
		return out.String(), errb.String(), runErr
	}
	// ① 记录原属主（库不存在或查询失败时为空——CREATE DATABASE 不带 OWNER）。
	out, _, oerr := run("postgres", nil, "--quiet", "--tuples-only", "--no-align",
		"--command=SELECT pg_get_userbyid(datdba) FROM pg_database WHERE datname = '"+lit+"'")
	owner := ""
	if oerr == nil {
		owner = firstLineOf(out)
	}
	// ② 终止活动连接 + 删库（在 postgres 维护库上执行）。
	if _, serr, derr := run("postgres", nil, "--quiet",
		"--command=SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = '"+lit+
			"' AND pid <> pg_backend_pid(); DROP DATABASE IF EXISTS "+ident+";"); derr != nil {
		return fmt.Errorf(i18n.T(ctx, "删除目标库 %s: %v", "drop target database %s: %v"),
			database, firstLineOf(serr))
	}
	// ③ 按原属主重建。
	create := "CREATE DATABASE " + ident
	if owner != "" {
		create += " OWNER " + mustPgQuoteIdent(owner)
	}
	if _, serr, cerr := run("postgres", nil, "--quiet", "--command="+create); cerr != nil {
		return fmt.Errorf(i18n.T(ctx, "重建目标库 %s: %v", "recreate target database %s: %v"),
			database, firstLineOf(serr))
	}
	// ④ 导入纯 SQL 转储。
	f, err := os.Open(sqlGzPath)
	if err != nil {
		return fmt.Errorf("open dump: %w", err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("open gzip: %w", err)
	}
	defer gz.Close()
	if _, serr, ierr := run(database, gz, "--file=-"); ierr != nil {
		return fmt.Errorf(i18n.T(ctx, "导入 %s: %v", "import %s: %v"), database, firstLineOf(serr))
	}
	return nil
}

// RestoreMongoDB MongoDB 覆盖导入（D-25）：mongorestore --archive=<产物> --gzip
// --drop（归档内命名空间即原库；连接信息沿 MongoDumpTarget、密码经 --config 临时
// 文件，进程退出后 Release）。
func (e *Executor) RestoreMongoDB(ctx context.Context, instanceID int64, archiveGzPath string) error {
	if e.mongoRestoreLookupErr != nil {
		return fmt.Errorf(i18n.T(ctx,
			"未找到 mongorestore，请安装 MongoDB Database Tools（%v）",
			"mongorestore not found, please install MongoDB Database Tools (%v)"), e.mongoRestoreLookupErr)
	}
	t, err := e.dump.MongoDumpTarget(ctx, instanceID)
	if err != nil {
		return fmt.Errorf("获取 MongoDB 连接信息: %s", localizedErrMessage(ctx, err))
	}
	if t.Release != nil {
		defer t.Release()
	}
	args := []string{
		"--host", t.Host,
		"--port", strconv.Itoa(t.Port),
		"--username", t.Username,
		"--authenticationDatabase", t.AuthDatabase,
		"--config", t.PasswordFile,
		"--archive=" + archiveGzPath,
		"--gzip",
		"--drop",
	}
	cmd := exec.CommandContext(ctx, e.mongorestoreBin, args...) // 字面量参数数组（R-08）
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf(i18n.T(ctx, "mongorestore 失败: %s",
			"mongorestore failed: %s"), firstLineOf(stderr.String()))
	}
	return nil
}

// pgQuoteIdent PostgreSQL 标识符加引号（内嵌双引号翻倍；拒绝 NUL 与空名）。
func pgQuoteIdent(s string) (string, error) {
	if s == "" {
		return "", fmt.Errorf("database name is empty")
	}
	if strings.ContainsRune(s, 0) {
		return "", fmt.Errorf("database name contains NUL")
	}
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`, nil
}

func mustPgQuoteIdent(s string) string {
	q, err := pgQuoteIdent(s)
	if err != nil {
		return `""`
	}
	return q
}

func stderrTrim(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	return "\n" + s
}

// 编译期：database-mgmt 服务满足 RestoreSink（main 装配同一实例）。
var _ RestoreSink = (*dbmgmtsvc.Service)(nil)

// firstLineOf 取多行文本首行并去首尾空白（外部命令 stderr 摘要）。
func firstLineOf(s string) string {
	if i := strings.IndexByte(s, byte(10)); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}
