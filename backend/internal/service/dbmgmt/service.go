package dbmgmt

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/dbconn"
	"github.com/dougong/dougong/backend/internal/adapter/dbmongo"
	"github.com/dougong/dougong/backend/internal/adapter/dbmysql"
	"github.com/dougong/dougong/backend/internal/adapter/dbpostgres"
	"github.com/dougong/dougong/backend/internal/adapter/dbredis"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storedb "github.com/dougong/dougong/backend/internal/store/dbmgmt"
)

// Service 是数据库管理应用服务（门面：instance/mysql/database/dbuser/
// backup/redis/key/mongo 全部接口编排；分层纪律——不感知 HTTP）。
type Service struct {
	mysql    MySQLGateway
	redis    RedisGateway
	mongo    MongoGateway
	postgres PostgresGateway
	store    StoreAPI
	audit    AuditRecorder
	vault    *CredentialVault
	prober   *InstanceProber
	busy     *BusyTable
	clock    clockNow

	// dataDir 面板数据目录（v0.7 MongoDumpTarget / v2.8 PgDumpTarget 临时密码
	// 文件专用子目录的落位基准，§4.10；SetDataDir 由 main 装配注入；测试可注入
	// 临时目录）。
	dataDir string

	// 引擎引导窄接口（v2.2 安装后配置就绪 OHS，§4.6；SetBootstrapAdapters 注入，
	// 与治理网关同一适配器实例；测试注入替身）。
	mysqlBoot        MySQLBootstrap
	redisBoot        RedisBootstrap
	mongoBoot        MongoBootstrap
	bootReadyTimeout time.Duration // 引导就绪等待上限（0=默认 BootstrapReadyTimeout；测试可缩短）

	discoverOnce sync.Once // 进程内首次探测触发器（D-07：任一角色首次 list）

	// 登录信息变更通知（v2.5/v2.6 §4.9/D-29/D-30：main 装配期 db-tools 注册，
	// 登记表运行期只读；互斥锁仅护装配并发）。
	credMu   sync.Mutex
	credSubs []CredentialChangeSubscriber

	// extRegMu 保护迁移外部实例登记台账侧车文件（B.2-4；回滚时区分本次新建
	// 与既有纳管，不动既有纳管）。
	extRegMu sync.Mutex
}

// New 构造服务（装配：store/mysql/redis/mongo/vault/audit；探测与 busy 表内建）。
func New(store StoreAPI, mysql MySQLGateway, redis RedisGateway, mongo MongoGateway,
	vault *CredentialVault, auditRec AuditRecorder) *Service {
	s := &Service{
		mysql: mysql, redis: redis, mongo: mongo, store: store,
		audit: auditRec, vault: vault,
		busy:  NewBusyTable(),
		clock: time.Now,
	}
	s.prober = NewProber(store, mysql, redis, mongo, vault, nil)
	s.SetPostgresGateway(dbpostgres.NewGateway())
	return s
}

// SetPostgresGateway 替换 PostgreSQL 通道（生产由 New 装入 pgx；测试注入替身）。
func (s *Service) SetPostgresGateway(g PostgresGateway) {
	s.postgres = g
	if s.prober != nil {
		s.prober.postgres = g
	}
}

// ---- I-05 统一前置链 ----

// parseInstanceID instanceId 形态校验（DBM_001，R-14）。
func parseInstanceID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errcode.ErrDBMInvalidInstanceID
	}
	return id, nil
}

// loadInstance 档案存在性（DBM_002）。
func (s *Service) loadInstance(ctx context.Context, id int64) (*storedb.Instance, error) {
	inst, err := s.store.Instance().GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if inst == nil {
		return nil, errcode.ErrDBMInstanceNotFound
	}
	return inst, nil
}

// dbFamily 是接口引擎族要求（I-05 前置链三族判定——v0.1.4 反馈第 3 项
// 由布尔二值重构：mongodb 入列后「redis 族=其余全部」不再成立）。
type dbFamily int

const (
	familyMySQL dbFamily = iota
	familyRedis
	familyMongo
	familyPostgres // v2.8：PostgreSQL 备份 OHS/PgDumpTarget 前置链（D-31）
)

// checkEngine 引擎匹配（DBM_018：mysql 族接口要求 engine∈mysql/mariadb；
// redis 族接口要求 engine=redis；mongo 族接口要求 engine=mongodb；
// postgres 族接口要求 engine=postgres）。
func checkEngine(inst *storedb.Instance, family dbFamily) error {
	switch family {
	case familyMySQL:
		if !storedb.IsMySQLEngine(inst.Engine) {
			return errcode.ErrDBMEngineMismatch
		}
	case familyRedis:
		if inst.Engine != storedb.EngineRedis {
			return errcode.ErrDBMEngineMismatch
		}
	case familyMongo:
		if inst.Engine != storedb.EngineMongoDB {
			return errcode.ErrDBMEngineMismatch
		}
	case familyPostgres:
		if !storedb.IsPostgresEngine(inst.Engine) {
			return errcode.ErrDBMEngineMismatch
		}
	}
	return nil
}

// governTarget 治理/观测统一前置（I-05 全链，query string 形态入口——GET
// 接口用；DBM_001 形态判定在此发生）。
func (s *Service) governTarget(ctx context.Context, instanceID string, family dbFamily) (
	*storedb.Instance, dbconn.Target, dbconn.Creds, error) {
	id, err := parseInstanceID(instanceID)
	if err != nil {
		return nil, dbconn.Target{}, dbconn.Creds{}, err
	}
	return s.governTargetByID(ctx, id, family)
}

// governTargetByID 同前置链（POST 体数值形态入口）。
func (s *Service) governTargetByID(ctx context.Context, id int64, family dbFamily) (
	*storedb.Instance, dbconn.Target, dbconn.Creds, error) {
	inst, err := s.loadInstance(ctx, id)
	if err != nil {
		return nil, dbconn.Target{}, dbconn.Creds{}, err
	}
	if err := checkEngine(inst, family); err != nil {
		return nil, dbconn.Target{}, dbconn.Creds{}, err
	}
	if inst.ConnState != storedb.ConnStateReachable {
		return nil, dbconn.Target{}, dbconn.Creds{},
			errcode.ErrDBMInstanceUnreachable.WithData(map[string]string{
				"reason": i18n.T(ctx, "连接状态 unreachable；实例启停归服务管理模块",
					"Connection state is unreachable; instance start/stop is managed by Service Management")})
	}
	if !inst.CredentialsSet() {
		return nil, dbconn.Target{}, dbconn.Creds{},
			errcode.ErrDBMCredentialsNotSet.WithData(map[string]string{"hint": "credentials"})
	}
	creds, err := decryptCreds(s.vault, inst)
	if err != nil {
		return nil, dbconn.Target{}, dbconn.Creds{}, err
	}
	return inst, targetOf(inst), creds, nil
}

// decryptCreds 解密档案凭据（I-02：仅建连路径；redis username 固定 default，
// A-DB6；解密失败按内部错误脱敏——密文/密钥不外泄）。
func decryptCreds(vault *CredentialVault, inst *storedb.Instance) (dbconn.Creds, error) {
	if vault == nil || inst.CredCipher == nil || inst.CredUsername == nil {
		return dbconn.Creds{}, errors.New("dbmgmt: credentials unavailable")
	}
	password, err := vault.Decrypt(*inst.CredCipher)
	if err != nil {
		slog.ErrorContext(context.Background(), "dbmgmt: decrypt credentials failed",
			"instanceId", inst.ID, "err", err) // 细节进日志（不含密文），响应脱敏
		return dbconn.Creds{}, errcode.ErrInternal
	}
	return dbconn.Creds{Username: *inst.CredUsername, Password: password}, nil
}

// ---- 网关错误翻译（引擎方言 → DBM 语义，§4.1.5 约束）----

// reasonOf 提取哨兵错误的原因文本（"prefix: reason" 的 reason 段）。
func reasonOf(err error) string {
	msg := err.Error()
	for i := 0; i < len(msg); i++ {
		if msg[i] == ':' {
			return msg[i+2:]
		}
	}
	return msg
}

// translateGatewayErr 将 MySQL/Redis 网关哨兵翻译为 DBM 错误码；errcode
// 原样透传，其余 wrap 原样（response 兜底 INTERNAL）。
//
// v0.1.4 修复轮补齐：ErrUnavailable（客户端二进制未检出）→ DBM_021——
// 此前无映射落 default 透传，response 层兜底为裸 INTERNAL（用户凭据验证
// 被阻断的实发缺陷：MySQL 跑容器/他机时宿主机无 mysql 客户端即触发）。
func translateGatewayErr(err error) error {
	if err == nil {
		return nil
	}
	var ec *errcode.Error
	if errors.As(err, &ec) {
		return err
	}
	switch {
	case errors.Is(err, dbmysql.ErrAuthRejected), errors.Is(err, dbredis.ErrAuthRejected),
		errors.Is(err, dbmongo.ErrAuthRejected), errors.Is(err, dbpostgres.ErrAuthRejected):
		return errcode.ErrDBMCredentialsInvalid.WithData(map[string]string{"reason": reasonOf(err)})
	case errors.Is(err, dbmysql.ErrConnFailed), errors.Is(err, dbredis.ErrConnFailed),
		errors.Is(err, dbmongo.ErrConnFailed), errors.Is(err, dbpostgres.ErrConnFailed):
		return errcode.ErrDBMConnTestFailed.WithData(map[string]string{"reason": reasonOf(err)})
	case errors.Is(err, dbmysql.ErrUnavailable), errors.Is(err, dbredis.ErrUnavailable):
		return errcode.ErrDBMChannelUnavailable.WithData(map[string]string{"reason": reasonOf(err)})
	case errors.Is(err, dbmongo.ErrUnauthorized), errors.Is(err, dbpostgres.ErrUnauthorized):
		// DBM_029：身份对但无权执行（区别 DBM_005 认证被拒；A-DB13 编号裁定）。
		return errcode.ErrDBMEngineUnauthorized.WithData(map[string]string{"reason": reasonOf(err)})
	case errors.Is(err, dbmysql.ErrDatabaseExists), errors.Is(err, dbpostgres.ErrDatabaseExists):
		return errcode.ErrDBMDatabaseExists
	case errors.Is(err, dbmysql.ErrDatabaseNotFound), errors.Is(err, dbpostgres.ErrDatabaseNotFound):
		return errcode.ErrDBMDatabaseNotFound
	case errors.Is(err, dbmysql.ErrUserExists), errors.Is(err, dbmongo.ErrUserExists):
		return errcode.ErrDBMDBUserExists
	case errors.Is(err, dbmysql.ErrUserNotFound), errors.Is(err, dbmongo.ErrUserNotFound):
		return errcode.ErrDBMDBUserNotFound
	case errors.Is(err, dbmysql.ErrGrantMissing):
		return errcode.ErrDBMGrantNotFound
	case errors.Is(err, dbredis.ErrKeyNotFound):
		return errcode.ErrDBMKeyNotFound
	case errors.Is(err, dbmysql.ErrDumpFailed):
		return errcode.ErrDBMDumpFailed.WithData(map[string]string{"reason": reasonOf(err)})
	case errors.Is(err, dbmysql.ErrImportFailed):
		return errcode.ErrDBMImportFailed.WithData(map[string]string{"reason": reasonOf(err)})
	// v2.3 表级/集合文档治理哨兵（D-22/D-23）。
	case errors.Is(err, dbmysql.ErrTableNotFound), errors.Is(err, dbpostgres.ErrTableNotFound):
		return errcode.ErrDBMTableNotFound
	case errors.Is(err, dbmysql.ErrTableExists):
		return errcode.ErrDBMTableExists
	case errors.Is(err, dbmongo.ErrCollectionNotFound):
		return errcode.ErrDBMCollectionNotFound
	case errors.Is(err, dbmongo.ErrCollectionExists):
		// DBM_008 语义复用（同名集合已存在，data.reason 引擎原文）。
		return errcode.ErrDBMDatabaseExists.WithData(map[string]string{"reason": reasonOf(err)})
	case errors.Is(err, dbmongo.ErrDocumentExists):
		// DBM_008 语义复用（_id 冲突，data.reason 引擎原文）。
		return errcode.ErrDBMDatabaseExists.WithData(map[string]string{"reason": reasonOf(err)})
	default:
		return err
	}
}

// translatePingErr 凭据验证（Ping）语境的错误翻译：在 translateGatewayErr
// 之上，将未分类引擎失败（ErrQueryFailed/ErrCommandFailed——SELECT 1/PING
// 语境下一切非认证失败均为连接类）归 DBM_006（data.reason 如实呈现），
// 不再裸落 INTERNAL（v0.1.4 凭据验证 INTERNAL bug 修复：契约 D-03 要求
// 连接类失败一律业务码）。
func translatePingErr(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, dbmysql.ErrQueryFailed), errors.Is(err, dbredis.ErrCommandFailed),
		errors.Is(err, dbmongo.ErrQueryFailed), errors.Is(err, dbpostgres.ErrQueryFailed):
		return errcode.ErrDBMConnTestFailed.WithData(map[string]string{"reason": reasonOf(err)})
	}
	return translateGatewayErr(err)
}

// ---- 审计（D-13：13 动作码 category=change；detail 不含密码/密文/密钥）----

// auditEntry 组装四要素审计载荷（actor 来自会话身份；R-03）。
func auditEntry(actor *authsvc.Identity, action, objectType, objectID string, detail any, success bool) audit.Entry {
	result := audit.ResultSuccess
	if !success {
		result = audit.ResultFailure
	}
	e := audit.Entry{
		Category:   audit.CategoryChange,
		Action:     action,
		ObjectType: objectType,
		ObjectID:   objectID,
		Detail:     detail,
		Result:     result,
		Source:     audit.SourceWeb,
	}
	if actor != nil {
		uid := actor.UserID
		e.ActorID = &uid
		e.ActorName = actor.Username
	} else { // 防御：AuthRequired 链路下不可达
		e.ActorName = "unknown"
	}
	return e
}

// recordAudit 独立事务审计写入（引擎侧动作场景；失败重试一次，仍失败降级
// 运行日志，不影响操作结果——sitemgmt auditAction 同法）。
func (s *Service) recordAudit(ctx context.Context, e audit.Entry) {
	if err := s.audit.Record(ctx, e); err != nil {
		if err := s.audit.Record(ctx, e); err != nil {
			slog.WarnContext(ctx, "dbmgmt: audit record degraded to runtime log",
				"action", e.Action, "object", e.ObjectID, "result", e.Result, "err", err)
		}
	}
}

// txAudit 同事务审计写入（档案变更场景：credentials/remove/rescan；
// R-03 同事务原子性——失败整体回滚）。
func (s *Service) txAudit(ctx context.Context, tx TxAPI, e audit.Entry) error {
	if err := tx.Audit().Append(ctx, e, s.clock()); err != nil {
		return err
	}
	return nil
}

// txAuditOnly 引擎侧治理动作审计独立事务写入（v2.3 零台账动作无档案变更，
// 事务内唯一写入=审计行——R-03 同事务语义，A-DB16）。失败返回错误不虚构
// 成功：引擎侧动作已执行的事实进运行日志可追溯（D-05「不虚构原子性」哲学
// 同构），响应如实报错。
func (s *Service) txAuditOnly(ctx context.Context, e audit.Entry) error {
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("dbmgmt: audit begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // Commit 后为 no-op
	if err := s.txAudit(ctx, tx, e); err != nil {
		slog.ErrorContext(ctx, "dbmgmt: engine action succeeded but audit append failed",
			"action", e.Action, "object", e.ObjectID, "err", err)
		return fmt.Errorf("dbmgmt: audit %s: %w", e.Action, err)
	}
	if err := tx.Commit(); err != nil {
		slog.ErrorContext(ctx, "dbmgmt: engine action succeeded but audit commit failed",
			"action", e.Action, "object", e.ObjectID, "err", err)
		return fmt.Errorf("dbmgmt: audit %s commit: %w", e.Action, err)
	}
	return nil
}

// instanceObjectID 审计对象标识（instanceId 字符串形态）。
func instanceObjectID(id int64) string { return strconv.FormatInt(id, 10) }
