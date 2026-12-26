package dbmgmt

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/dbconn"
	storedb "github.com/dougong/dougong/backend/internal/store/dbmgmt"
)

// migration_ohs.go 实现 migration 跨模块契约登记（api-database-mgmt.md 增量
// v2.11）：外部实例登记与凭据接管 OHS（B.2-4）——验证连通后登记纳管清单
// （复用既有 db_instance 档案表与凭据保险库，零 DDL / 零迁移）；结果三态
// registered / already_exists / credential_missing / unreachable；凭据仅内存
// 态传入、密文落库、零回显；移除仅撤销本次迁移新登记的档案（不动既有纳管、
// 不删数据）。

const (
	// InstanceStatusRegistered 本次登记成功。
	InstanceStatusRegistered = "registered"
	// InstanceStatusAlreadyExists 同 identity 实例已登记且已有凭据（幂等跳过）。
	InstanceStatusAlreadyExists = "already_exists"
	// InstanceStatusCredentialMissing 实例可达但缺少可用凭据（需人工配置）。
	InstanceStatusCredentialMissing = "credential_missing"
	// InstanceStatusUnreachable 实例不可达或凭据验证失败。
	InstanceStatusUnreachable = "unreachable"

	migrationExternalInstancesFile = "db-external-registrations.json"
)

// ExternalInstanceCredentials 是外部实例凭据（仅内存态传入；不打日志/不序列化）。
type ExternalInstanceCredentials struct {
	Username string `json:"-"`
	Password string `json:"-"`
}

// ExternalInstanceRegistration 是外部实例登记与凭据接管载荷（B.2-4）。
type ExternalInstanceRegistration struct {
	Engine      string                       `json:"engine"`
	ConnMode    string                       `json:"connMode"`
	Host        string                       `json:"host"`
	Port        int                          `json:"port"`
	SocketPath  string                       `json:"socketPath"`
	Version     string                       `json:"version"`
	DataDir     string                       `json:"dataDir"`
	DisplayName string                       `json:"displayName"`
	Source      string                       `json:"source"`
	Credentials *ExternalInstanceCredentials `json:"-"`
}

// InstanceRegistrationResult 是外部实例登记结果。
type InstanceRegistrationResult struct {
	Status     string `json:"status"`
	InstanceID int64  `json:"instanceId"`
	Reason     string `json:"reason"`
}

// externalInstanceRecord 是迁移登记台账条目（仅记录本次迁移创建的档案，用于
// 回滚时区分既有纳管；不改变 db_instance 表结构）。
type externalInstanceRecord struct {
	IdentityKey string `json:"identityKey"`
	Created     bool   `json:"created"`
}

func (s *Service) externalRegFile() string {
	if strings.TrimSpace(s.dataDir) == "" {
		return ""
	}
	return filepath.Join(s.dataDir, migrationExternalInstancesFile)
}

func (s *Service) loadExternalRegsLocked() (map[string]externalInstanceRecord, error) {
	out := map[string]externalInstanceRecord{}
	path := s.externalRegFile()
	if path == "" {
		return out, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return out, nil
		}
		return nil, fmt.Errorf("读取迁移实例登记台账失败: %w", err)
	}
	if len(strings.TrimSpace(string(b))) == 0 {
		return out, nil
	}
	var list []externalInstanceRecord
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, fmt.Errorf("解析迁移实例登记台账失败: %w", err)
	}
	for _, r := range list {
		out[r.IdentityKey] = r
	}
	return out, nil
}

func (s *Service) saveExternalRegsLocked(m map[string]externalInstanceRecord) error {
	path := s.externalRegFile()
	if path == "" {
		return nil
	}
	list := make([]externalInstanceRecord, 0, len(m))
	for _, r := range m {
		list = append(list, r)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].IdentityKey < list[j].IdentityKey })
	b, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return fmt.Errorf("编码迁移实例登记台账失败: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("创建迁移实例登记台账目录失败: %w", err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return fmt.Errorf("写入迁移实例登记台账失败: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("落盘迁移实例登记台账失败: %w", err)
	}
	return nil
}

func (s *Service) recordExternalInstance(ctx context.Context, key string, created bool) {
	s.extRegMu.Lock()
	defer s.extRegMu.Unlock()
	m, err := s.loadExternalRegsLocked()
	if err != nil {
		slog.WarnContext(ctx, "dbmgmt: load migration instance registry failed", "err", err)
		return
	}
	if prev, ok := m[key]; ok && !prev.Created {
		// 已作为既有纳管记录：保持不删除语义。
		return
	}
	m[key] = externalInstanceRecord{IdentityKey: key, Created: created}
	if serr := s.saveExternalRegsLocked(m); serr != nil {
		// 台账写入失败不回滚已完成的档案登记（回滚时按未命中保护既有纳管）。
		slog.WarnContext(ctx, "dbmgmt: save migration instance registry failed", "err", serr)
	}
}

// normalizeExternalRegistration 校验登记载荷并返回连接目标与 identity_key。
func normalizeExternalRegistration(reg ExternalInstanceRegistration) (dbconn.Target, string, error) {
	engine := strings.TrimSpace(reg.Engine)
	switch engine {
	case storedb.EngineMySQL, storedb.EngineMariaDB, storedb.EngineRedis, storedb.EngineMongoDB:
	case "":
		return dbconn.Target{}, "", errors.New("外部实例登记缺少引擎类型")
	default:
		return dbconn.Target{}, "", fmt.Errorf("外部实例登记暂不支持引擎 %s（支持 mysql/mariadb/redis/mongodb）", engine)
	}
	mode := strings.TrimSpace(reg.ConnMode)
	if mode == "" {
		if strings.TrimSpace(reg.SocketPath) != "" {
			mode = storedb.ConnModeSocket
		} else {
			mode = storedb.ConnModeTCP
		}
	}
	target := dbconn.Target{Engine: engine, ConnMode: mode}
	switch mode {
	case storedb.ConnModeSocket:
		target.SocketPath = strings.TrimSpace(reg.SocketPath)
		if target.SocketPath == "" {
			return dbconn.Target{}, "", errors.New("socket 方式登记实例缺少 socketPath")
		}
		key := BuildIdentityKey(engine, mode, target.SocketPath, "", 0)
		return target, key, nil
	case storedb.ConnModeTCP:
		target.Host = strings.TrimSpace(reg.Host)
		if target.Host == "" {
			target.Host = "127.0.0.1"
		}
		target.Port = reg.Port
		if target.Port <= 0 || target.Port > 65535 {
			return dbconn.Target{}, "", errors.New("tcp 方式登记实例缺少合法端口（1~65535）")
		}
		key := BuildIdentityKey(engine, mode, "", target.Host, target.Port)
		return target, key, nil
	default:
		return dbconn.Target{}, "", fmt.Errorf("外部实例登记 connMode 非法: %s", mode)
	}
}

func (s *Service) pingExternalTarget(ctx context.Context, target dbconn.Target, creds dbconn.Creds) error {
	switch {
	case storedb.IsMySQLEngine(target.Engine):
		if s.mysql == nil {
			return errors.New("MySQL 通道未装配")
		}
		return s.mysql.Ping(ctx, target, creds)
	case storedb.IsMongoEngine(target.Engine):
		if s.mongo == nil {
			return errors.New("MongoDB 通道未装配")
		}
		return s.mongo.Ping(ctx, target, creds)
	default:
		if s.redis == nil {
			return errors.New("Redis 通道未装配")
		}
		return s.redis.Ping(ctx, target, creds)
	}
}

func (s *Service) versionExternalTarget(ctx context.Context, target dbconn.Target, creds dbconn.Creds) string {
	switch {
	case storedb.IsMySQLEngine(target.Engine):
		if s.mysql != nil {
			if v, err := s.mysql.ServerVersion(ctx, target, creds); err == nil {
				return v
			}
		}
	case storedb.IsMongoEngine(target.Engine):
		if s.mongo != nil {
			if v, err := s.mongo.ServerVersion(ctx, target, creds); err == nil {
				return v
			}
		}
	default:
		if s.redis != nil {
			if v, err := s.redis.ServerVersion(ctx, target, creds); err == nil {
				return v
			}
		}
	}
	return ""
}

// RegisterExternalInstance 验证连通后登记外部实例与凭据（B.2-4）。
func (s *Service) RegisterExternalInstance(ctx context.Context, reg ExternalInstanceRegistration) (InstanceRegistrationResult, error) {
	if cerr := ctx.Err(); cerr != nil {
		return InstanceRegistrationResult{}, cerr
	}
	target, key, err := normalizeExternalRegistration(reg)
	if err != nil {
		return InstanceRegistrationResult{}, err
	}
	existing, err := s.store.Instance().GetByIdentity(ctx, key)
	if err != nil {
		return InstanceRegistrationResult{}, fmt.Errorf("查询实例档案失败: %w", err)
	}
	if existing != nil && existing.CredentialsSet() {
		return InstanceRegistrationResult{
			Status:     InstanceStatusAlreadyExists,
			InstanceID: existing.ID,
			Reason:     "实例已登记且已配置凭据，跳过重复登记",
		}, nil
	}

	var username, password string
	if reg.Credentials != nil {
		username = strings.TrimSpace(reg.Credentials.Username)
		password = reg.Credentials.Password
	}

	// 凭据缺失分支：可达则登记无凭据档案并如实返回 credential_missing（需人工
	// 配置凭据）；不可达返回 unreachable（不写档案）。
	if username == "" || password == "" {
		if !targetReachable(target) {
			id := int64(0)
			if existing != nil {
				id = existing.ID
			}
			return InstanceRegistrationResult{
				Status:     InstanceStatusUnreachable,
				InstanceID: id,
				Reason:     "实例不可达，请确认地址、端口或 socket 路径与实例运行状态",
			}, nil
		}
		if existing != nil {
			return InstanceRegistrationResult{
				Status:     InstanceStatusCredentialMissing,
				InstanceID: existing.ID,
				Reason:     "缺少可用凭据，请在数据库管理配置登录信息",
			}, nil
		}
		var versionPtr *string
		if strings.TrimSpace(reg.Version) != "" {
			v := strings.TrimSpace(reg.Version)
			versionPtr = &v
		}
		inst := storedb.Instance{IdentityKey: key, Engine: target.Engine, ConnMode: target.ConnMode}
		if target.ConnMode == storedb.ConnModeSocket {
			sp := target.SocketPath
			inst.SocketPath = &sp
		} else {
			host, port := target.Host, target.Port
			inst.Host, inst.Port = &host, &port
		}
		id, rerr := s.upsertExternalInstance(ctx, inst, versionPtr, "", "", false)
		if rerr != nil {
			return InstanceRegistrationResult{}, rerr
		}
		// 无凭据档案不记入迁移登记台账的回滚删除集合（result=manual，不自动回滚）。
		return InstanceRegistrationResult{
			Status:     InstanceStatusCredentialMissing,
			InstanceID: id,
			Reason:     "缺少可用凭据，请在数据库管理配置登录信息",
		}, nil
	}

	creds := dbconn.Creds{Username: username, Password: password}
	if perr := s.pingExternalTarget(ctx, target, creds); perr != nil {
		id := int64(0)
		if existing != nil {
			id = existing.ID
		}
		return InstanceRegistrationResult{
			Status:     InstanceStatusUnreachable,
			InstanceID: id,
			Reason:     "实例连接验证失败，请检查地址、端口与账号密码",
		}, nil
	}
	version := s.versionExternalTarget(ctx, target, creds)
	if strings.TrimSpace(version) == "" {
		version = strings.TrimSpace(reg.Version)
	}
	var versionPtr *string
	if version != "" {
		v := version
		versionPtr = &v
	}
	if s.vault == nil {
		return InstanceRegistrationResult{}, errors.New("凭据保险库未装配，无法保存实例凭据")
	}
	cipher, cerr := s.vault.Encrypt(password)
	if cerr != nil {
		return InstanceRegistrationResult{}, fmt.Errorf("加密实例凭据失败: %w", cerr)
	}
	inst := storedb.Instance{IdentityKey: key, Engine: target.Engine, ConnMode: target.ConnMode}
	if target.ConnMode == storedb.ConnModeSocket {
		sp := target.SocketPath
		inst.SocketPath = &sp
	} else {
		host, port := target.Host, target.Port
		inst.Host, inst.Port = &host, &port
	}
	id, rerr := s.upsertExternalInstance(ctx, inst, versionPtr, username, cipher, true)
	if rerr != nil {
		return InstanceRegistrationResult{}, rerr
	}
	s.recordExternalInstance(ctx, key, existing == nil)
	return InstanceRegistrationResult{Status: InstanceStatusRegistered, InstanceID: id}, nil
}

// upsertExternalInstance 在事务内登记/更新档案与凭据（withCred=true 时写入
// 密文凭据）；返回档案 ID。
func (s *Service) upsertExternalInstance(ctx context.Context, inst storedb.Instance, version *string, username, cipher string, withCred bool) (int64, error) {
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return 0, fmt.Errorf("开启实例登记事务失败: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, uerr := tx.Instance().UpsertDiscovered(ctx, inst, storedb.ConnStateReachable, version); uerr != nil {
		return 0, fmt.Errorf("登记实例档案失败: %w", uerr)
	}
	row, gerr := tx.Instance().GetByIdentity(ctx, inst.IdentityKey)
	if gerr != nil {
		return 0, fmt.Errorf("读取实例档案失败: %w", gerr)
	}
	if row == nil {
		return 0, errors.New("实例档案登记后未能读回")
	}
	if withCred {
		if cerr := tx.Instance().UpdateCredentials(ctx, row.ID, username, cipher, version); cerr != nil {
			return 0, fmt.Errorf("写入实例凭据失败: %w", cerr)
		}
	}
	if cerr := tx.Commit(); cerr != nil {
		return 0, fmt.Errorf("提交实例登记事务失败: %w", cerr)
	}
	return row.ID, nil
}

// normalizeMigrationIdentity 归一化迁移侧传入的 identityKey：
//   - dbmgmt 形态：engine|tcp:host:port / engine|socket:path；
//   - 扫描器 canonical 形态：engine:host:port / engine:unix:socket。
func normalizeMigrationIdentity(engine, identityKey string) string {
	engine = strings.TrimSpace(engine)
	key := strings.TrimSpace(identityKey)
	if engine == "" || key == "" {
		return ""
	}
	if strings.Contains(key, "|") {
		return key
	}
	rest := key
	if strings.HasPrefix(rest, engine+":") {
		rest = strings.TrimPrefix(rest, engine+":")
	}
	if strings.HasPrefix(rest, "unix:") {
		return BuildIdentityKey(engine, storedb.ConnModeSocket, strings.TrimPrefix(rest, "unix:"), "", 0)
	}
	if strings.Count(rest, ":") >= 1 {
		idx := strings.LastIndex(rest, ":")
		host, portStr := rest[:idx], rest[idx+1:]
		if port, err := strconv.Atoi(portStr); err == nil && port > 0 {
			return BuildIdentityKey(engine, storedb.ConnModeTCP, "", host, port)
		}
	}
	return key
}

// RemoveExternalInstanceRegistration 仅移除本次迁移新建的实例档案与凭据
// （不删除数据、不动既有纳管）。
func (s *Service) RemoveExternalInstanceRegistration(ctx context.Context, engine, identityKey string) error {
	if cerr := ctx.Err(); cerr != nil {
		return cerr
	}
	key := normalizeMigrationIdentity(engine, identityKey)
	if key == "" {
		return errors.New("移除外部实例登记缺少标识")
	}
	s.extRegMu.Lock()
	regs, rerr := s.loadExternalRegsLocked()
	if rerr != nil {
		s.extRegMu.Unlock()
		return rerr
	}
	rec, tracked := regs[key]
	if !tracked || !rec.Created {
		s.extRegMu.Unlock()
		return nil // 非本次迁移新建（既有纳管/无台账）：保守不动
	}
	delete(regs, key)
	if serr := s.saveExternalRegsLocked(regs); serr != nil {
		s.extRegMu.Unlock()
		return serr
	}
	s.extRegMu.Unlock()

	existing, err := s.store.Instance().GetByIdentity(ctx, key)
	if err != nil {
		return fmt.Errorf("查询实例档案失败: %w", err)
	}
	if existing == nil {
		return nil
	}
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("开启实例移除事务失败: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if derr := tx.Instance().Delete(ctx, existing.ID); derr != nil {
		return fmt.Errorf("移除实例档案失败: %w", derr)
	}
	if cerr := tx.Commit(); cerr != nil {
		return fmt.Errorf("提交实例移除事务失败: %w", cerr)
	}
	return nil
}

// 编译期断言：Service 实现迁移侧消费契约（B.2-4）。
var _ interface {
	RegisterExternalInstance(ctx context.Context, reg ExternalInstanceRegistration) (InstanceRegistrationResult, error)
	RemoveExternalInstanceRegistration(ctx context.Context, engine, identityKey string) error
} = (*Service)(nil)
