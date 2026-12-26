// Package serversecurity 是 server-security 模块的 SQLite 仓储（security_task
// 聚合根，迁移 050；api-server-security.md v1.0 §5.2/§5.3）。
//
// 职责边界：仅承载 security_task 单表访问与本模块事务视图内的审计写入
// （account-auth AuditRepo 同事务）；全部 SQL 参数化（? 占位，无动态拼接）；
// 任务创建/终态/恢复的审计同事务语义由 service 层经 TxStore 编排（I-02/I-03/I-04）。
package serversecurity

import (
	"database/sql"
	"errors"
	"time"

	"github.com/dougong/dougong/backend/internal/store"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
)

// 任务动作（security_task_action 枚举：fail2ban_install | security_update_install）。
const (
	ActionFail2banInstall       = "fail2ban_install"
	ActionSecurityUpdateInstall = "security_update_install"
)

// 任务状态（security_task_status 枚举：pending | running | succeeded | failed）。
const (
	StatusPending   = "pending"
	StatusRunning   = "running"
	StatusSucceeded = "succeeded"
	StatusFailed    = "failed"
)

// 逐包结果（security_task_package_result 枚举：succeeded | failed | skipped）。
const (
	PackageResultSucceeded = "succeeded"
	PackageResultFailed    = "failed"
	PackageResultSkipped   = "skipped"
)

// 启动恢复错误文本（I-04：无 SEC_ 前缀）。
const InterruptedError = "面板重启中断"

// 仓储哨兵错误。
var (
	// ErrNotFound 任务行不存在（service 映射 SEC_042）。
	ErrNotFound = errors.New("store/serversecurity: task not found")
	// ErrStateConflict 状态条件更新冲突（非法状态流转 / 全机单在途互斥）。
	// Create 命中 idx_security_task_inflight 部分唯一索引时同样映射为本错误。
	ErrStateConflict = errors.New("store/serversecurity: task state conflict")
)

// PackageResult 是任务逐包结果（域内对象-实体 安全任务包结果；内嵌 result.packages[]）。
type PackageResult struct {
	Name           string  `json:"name"`
	CurrentVersion *string `json:"currentVersion"`
	TargetVersion  *string `json:"targetVersion"`
	Result         string  `json:"result"`
	Error          *string `json:"error"`
}

// TaskResult 是任务结果摘要（result 列 JSON；仅终态非空）。
type TaskResult struct {
	Packages       []PackageResult `json:"packages"`
	SucceededCount int             `json:"succeededCount"`
	FailedCount    int             `json:"failedCount"`
	RebootRequired bool            `json:"rebootRequired"`
	RebootNote     *string         `json:"rebootNote"`
}

// Task 是 security_task 聚合根行模型。
type Task struct {
	ID           int64
	Action       string
	Status       string
	PackageNames []string
	OutputTail   string
	Error        string
	Result       string
	RequestedBy  string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	StartedAt    *time.Time
	FinishedAt   *time.Time
}

// TaskFilter 是任务列表筛选与分页（action/status 可选；offset/limit 由服务层换算）。
type TaskFilter struct {
	Action string
	Status string
	Limit  int
	Offset int
}

// FinishPayload 是终态定格载荷（SQL#7）。
type FinishPayload struct {
	Status     string
	Result     string
	Error      string
	OutputTail string
	FinishedAt time.Time
}

// Executor 是 *sql.DB 与 *sql.Tx 共同满足的最小执行接口（store.Executor 别名）。
type Executor = store.Executor

// Store 绑定 *sql.DB：提供任务仓储、审计仓储与显式事务视图。
type Store struct{ db *sql.DB }

// New 构造仓储入口。
func New(db *sql.DB) *Store { return &Store{db: db} }

// Task 返回绑定连接池的任务仓储（只读查询 / 条件更新）。
func (s *Store) Task() *TaskRepo { return &TaskRepo{x: s.db} }

// Audit 返回绑定连接池的审计仓储（独立事务场景）。
func (s *Store) Audit() *storeauth.AuditRepo { return storeauth.NewAuditRepo(s.db) }

// TxStore 是事务视图：任务仓储与审计仓储共享同一 *sql.Tx（I-02/I-03/I-04
// 同事务原子语义）。
type TxStore struct{ tx *sql.Tx }

// BeginTx 开启事务（调用方负责 Commit/Rollback）。
func (s *Store) BeginTx() (*TxStore, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	return &TxStore{tx: tx}, nil
}

// Commit 提交事务。
func (t *TxStore) Commit() error { return t.tx.Commit() }

// Rollback 回滚事务（已提交/已回滚时忽略 sql.ErrTxDone）。
func (t *TxStore) Rollback() error {
	if err := t.tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
		return err
	}
	return nil
}

// Task 返回事务内任务仓储。
func (t *TxStore) Task() *TaskRepo { return &TaskRepo{x: t.tx} }

// Audit 返回事务内审计仓储（同事务写审计 I-02/I-03/I-04）。
func (t *TxStore) Audit() *storeauth.AuditRepo { return storeauth.NewAuditRepo(t.tx) }
