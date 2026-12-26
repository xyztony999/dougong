package dbmgmt

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/dougong/dougong/backend/internal/errcode"
	storedb "github.com/dougong/dougong/backend/internal/store/dbmgmt"
)

// pgdump.go 是 BackupInstanceGateway 的 PostgreSQL 分支（api-database-mgmt.md
// §4.10/D-31，v2.8）：PgDumpTarget——登录信息解密后写入 0600 临时密码文件
// （libpq PGPASSFILE 行 `127.0.0.1:port:*:user:password`），以「路径跨边界、
// 内容不跨边界」形态供给 cron-backup（I-15：明文不出服务端进程边界）。
// 调用方在 pg_dump 进程退出（含失败）后调用 Release 删除文件；Release 幂等，
// 删除失败仅记运行日志（启动清扫兜底）。

// PgDumpTarget 是 PostgreSQL 备份连接信息与登录信息载体（§4.10 OHS 签名块；
// PasswordFile 内容为本域生成，调用方不得读取、复制或记录）。
type PgDumpTarget struct {
	Engine       string // 恒 "postgres"
	Host         string // TCP 主机（档案 host）
	Port         int    // TCP 端口（档案 port）
	Username     string // 登录账户名
	InstanceName string // 显示名（产物命名标签；hostPortLabel 既有口径）
	PasswordFile string // 0600 临时密码文件绝对路径（PGPASSFILE 格式）
	Release      func() // 删除临时密码文件（幂等；pg_dump 退出后必须调用）
}

// pgDumpTempSubdir 面板数据目录下专用临时子目录名（目录 0700）。
const pgDumpTempSubdir = "tmp-pg-dump"

// PgDumpTarget PostgreSQL 连接信息与登录信息供给（§4.10 编排）：I-05 前置链
// （familyPostgres：档案 DBM_002 → 引擎 DBM_018 → 可达 DBM_003 → 已配置登录
// 信息 DBM_004）→ conn_mode=socket 则 DBM_030（零文件生成；socket+peer 认证
// 无法经 pg_dump 用已存凭据连接）→ 解密 → 0600 临时密码文件 → 返回连接参数
// 与文件路径。可备份判定不写死在本方法——InstanceArchive 只如实返回引擎与
// 连接方式，规则由消费方（cron-backup D-18）实现。
func (s *Service) PgDumpTarget(ctx context.Context, instanceID int64) (PgDumpTarget, error) {
	inst, target, creds, err := s.governTargetByID(ctx, instanceID, familyPostgres)
	if err != nil {
		return PgDumpTarget{}, err
	}
	if inst.ConnMode == storedb.ConnModeSocket {
		// DBM_030：socket 连接方式的 PostgreSQL 实例不支持备份（与 MongoDB
		// socket 同口径：无法经 pg_dump 用已存凭据走 peer 认证）。
		return PgDumpTarget{}, errcode.ErrDBMBackupTargetUnsupported.
			WithData(map[string]string{"reason": "socket_mode"})
	}
	pf, err := s.writePgDumpPasswordFile(target.Port, creds.Username, creds.Password)
	if err != nil {
		return PgDumpTarget{}, err
	}
	return PgDumpTarget{
		Engine:       storedb.EnginePostgres,
		Host:         target.Host,
		Port:         target.Port,
		Username:     creds.Username,
		InstanceName: hostPortLabel(target),
		PasswordFile: pf,
		Release:      releasePgDumpPasswordFile(pf),
	}, nil
}

// writePgDumpPasswordFile 在专用临时子目录（数据目录下，0700）创建随机名
// 0600 文件并写入 libpq 密码文件行 `127.0.0.1:port:*:user:password`
// （字段内 `\` 与 `:` 按 libpq 规则反斜杠转义）。文件创建/写入失败即清理
// 半成品后返回错误。
func (s *Service) writePgDumpPasswordFile(port int, username, password string) (string, error) {
	if s.dataDir == "" {
		return "", errors.New("dbmgmt: data dir not configured for pg dump password file")
	}
	dir := filepath.Join(s.dataDir, pgDumpTempSubdir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("dbmgmt: create pg dump temp dir: %w", err)
	}
	// 既有目录可能是旧版本/外部放宽权限创建：显式收紧到 0700（I-15 前提）。
	if err := os.Chmod(dir, 0o700); err != nil {
		return "", fmt.Errorf("dbmgmt: chmod pg dump temp dir: %w", err)
	}
	f, err := os.CreateTemp(dir, "pgdump-*.conf")
	if err != nil {
		return "", fmt.Errorf("dbmgmt: create pg dump password file: %w", err)
	}
	name := f.Name()
	cleanup := func() {
		if rmErr := os.Remove(name); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
			slog.Warn("dbmgmt: remove pg dump password file after failure", "err", rmErr)
		}
	}
	// os.CreateTemp 已按 0600 创建；显式 Chmod 兜底 umask 差异（I-15 前提）。
	if err := os.Chmod(name, 0o600); err != nil {
		_ = f.Close()
		cleanup()
		return "", fmt.Errorf("dbmgmt: chmod pg dump password file: %w", err)
	}
	line := "127.0.0.1:" + strconv.Itoa(port) + ":*:" +
		libpqEscape(username) + ":" + libpqEscape(password) + "\n"
	if _, err := f.WriteString(line); err != nil {
		_ = f.Close()
		cleanup()
		return "", fmt.Errorf("dbmgmt: write pg dump password file: %w", err)
	}
	if err := f.Close(); err != nil {
		cleanup()
		return "", fmt.Errorf("dbmgmt: close pg dump password file: %w", err)
	}
	return name, nil
}

// releasePgDumpPasswordFile 构造幂等 Release（ErrNotExist 视为已删；其余
// 失败仅记运行日志——启动清扫兜底，§4.10 编排）。
func releasePgDumpPasswordFile(path string) func() {
	return func() {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			slog.Warn("dbmgmt: release pg dump password file failed (startup sweep will retry)",
				"path", path, "err", err)
		}
	}
}

// SweepPgDumpTempFiles 启动清扫（§3.2/PRD N2）：进程启动时清除上次运行遗留
// 的临时密码文件（崩溃/重启窗口的兜底，不阻塞启动）。
func (s *Service) SweepPgDumpTempFiles() {
	if s.dataDir == "" {
		return
	}
	dir := filepath.Join(s.dataDir, pgDumpTempSubdir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return // 目录不存在=无遗留，常态
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		p := filepath.Join(dir, e.Name())
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			slog.Warn("dbmgmt: sweep pg dump temp file failed", "path", p, "err", err)
		}
	}
}

// libpqEscape 按 libpq 密码文件规则转义字段：反斜杠与冒号前加反斜杠
// （pgpass 行以未转义冒号分隔五段，反斜杠为转义符）。普通字符原样保留。
func libpqEscape(s string) string {
	if !strings.ContainsAny(s, `\:`) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + 2)
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\\' || c == ':' {
			b.WriteByte('\\')
		}
		b.WriteByte(c)
	}
	return b.String()
}
