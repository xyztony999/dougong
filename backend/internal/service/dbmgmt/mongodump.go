package dbmgmt

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/dougong/dougong/backend/internal/errcode"
	storedb "github.com/dougong/dougong/backend/internal/store/dbmgmt"
)

// mongodump.go 是 BackupInstanceGateway 的 MongoDB 分支（api-database-mgmt.md
// §4.10/D-28，v0.7 迭代）：MongoDumpTarget——登录信息解密后写入 0600 临时密码
// 文件（mongodump --config 可读的 YAML password 项），以「路径跨边界、内容不
// 跨边界」形态供给 cron-backup（I-15：明文不出服务端进程边界）。调用方在
// mongodump 进程退出（含失败）后调用 Release 删除文件；Release 幂等，删除
// 失败仅记运行日志（启动清扫兜底）。

// MongoDumpTarget 是 MongoDB 备份连接信息与登录信息载体（§4.10 OHS 签名块；
// PasswordFile 内容为本域生成，调用方不得读取、复制或记录）。
type MongoDumpTarget struct {
	Engine       string // 恒 "mongodb"
	Host         string // TCP 主机（档案 host）
	Port         int    // TCP 端口（档案 port）
	Username     string // 登录账户名
	AuthDatabase string // 恒 "admin"（D-16：authSource=admin 固定）
	InstanceName string // 显示名（产物命名标签；hostPortLabel 既有口径）
	PasswordFile string // 0600 临时密码文件绝对路径
	Release      func() // 删除临时密码文件（幂等；mongodump 退出后必须调用）
}

// mongoDumpTempSubdir 面板数据目录下专用临时子目录名（目录 0700）。
const mongoDumpTempSubdir = "tmp-mongo-dump"

// MongoDumpTarget MongoDB 连接信息与登录信息供给（§4.10 编排）：I-05 前置链
// （familyMongo：档案 DBM_002 → 引擎 DBM_018 → 可达 DBM_003 → 已配置登录信息
// DBM_004）→ conn_mode=socket 则 DBM_030（零文件生成）→ 解密 → 0600 临时密码
// 文件 → 返回连接参数与文件路径。可备份判定不写死在本方法——InstanceArchive
// 只如实返回引擎与连接方式，规则由消费方（cron-backup D-18）实现。
func (s *Service) MongoDumpTarget(ctx context.Context, instanceID int64) (MongoDumpTarget, error) {
	inst, target, creds, err := s.governTargetByID(ctx, instanceID, familyMongo)
	if err != nil {
		return MongoDumpTarget{}, err
	}
	if inst.ConnMode == storedb.ConnModeSocket {
		// DBM_030：socket 连接方式的 MongoDB 实例不支持备份（D0 §8.1 已裁决
		// 不支持，不放宽；mongodump 经 unix socket 建连的参数形态未经实机验证）。
		return MongoDumpTarget{}, errcode.ErrDBMBackupTargetUnsupported.
			WithData(map[string]string{"reason": "socket_mode"})
	}
	pf, err := s.writeMongoDumpPasswordFile(creds.Password)
	if err != nil {
		return MongoDumpTarget{}, err
	}
	return MongoDumpTarget{
		Engine:       storedb.EngineMongoDB,
		Host:         target.Host,
		Port:         target.Port,
		Username:     creds.Username,
		AuthDatabase: "admin",
		InstanceName: hostPortLabel(target),
		PasswordFile: pf,
		Release:      releaseMongoDumpPasswordFile(pf),
	}, nil
}

// writeMongoDumpPasswordFile 在专用临时子目录（数据目录下，0700）创建随机名
// 0600 文件并写入 YAML `password:` 项（已 YAML 转义）。文件创建/写入失败即
// 清理半成品后返回错误。
func (s *Service) writeMongoDumpPasswordFile(password string) (string, error) {
	if s.dataDir == "" {
		return "", errors.New("dbmgmt: data dir not configured for mongo dump password file")
	}
	dir := filepath.Join(s.dataDir, mongoDumpTempSubdir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("dbmgmt: create mongo dump temp dir: %w", err)
	}
	f, err := os.CreateTemp(dir, "dump-*.conf")
	if err != nil {
		return "", fmt.Errorf("dbmgmt: create mongo dump password file: %w", err)
	}
	name := f.Name()
	cleanup := func() {
		if rmErr := os.Remove(name); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
			slog.Warn("dbmgmt: remove mongo dump password file after failure", "err", rmErr)
		}
	}
	// os.CreateTemp 已按 0600 创建；显式 Chmod 兜底 umask 差异（I-15 前提）。
	if err := os.Chmod(name, 0o600); err != nil {
		_ = f.Close()
		cleanup()
		return "", fmt.Errorf("dbmgmt: chmod mongo dump password file: %w", err)
	}
	if _, err := f.WriteString("password: " + yamlDoubleQuoted(password) + "\n"); err != nil {
		_ = f.Close()
		cleanup()
		return "", fmt.Errorf("dbmgmt: write mongo dump password file: %w", err)
	}
	if err := f.Close(); err != nil {
		cleanup()
		return "", fmt.Errorf("dbmgmt: close mongo dump password file: %w", err)
	}
	return name, nil
}

// releaseMongoDumpPasswordFile 构造幂等 Release（ErrNotExist 视为已删；其余
// 失败仅记运行日志——启动清扫兜底，§4.10 编排）。
func releaseMongoDumpPasswordFile(path string) func() {
	return func() {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			slog.Warn("dbmgmt: release mongo dump password file failed (startup sweep will retry)",
				"path", path, "err", err)
		}
	}
}

// SweepMongoDumpTempFiles 启动清扫（§3.2/PRD N2）：进程启动时清除上次运行
// 遗留的临时密码文件（崩溃/重启窗口的兜底，不阻塞启动）。
func (s *Service) SweepMongoDumpTempFiles() {
	if s.dataDir == "" {
		return
	}
	dir := filepath.Join(s.dataDir, mongoDumpTempSubdir)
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
			slog.Warn("dbmgmt: sweep mongo dump temp file failed", "path", p, "err", err)
		}
	}
}

// yamlDoubleQuoted 以 YAML 双引号标量编码（mongodump --config 为 YAML 解析）：
// 转义反斜杠、双引号与控制字符，保证任意密码字节安全还原。
func yamlDoubleQuoted(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 {
				fmt.Fprintf(&b, `\x%02x`, r)
				continue
			}
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
