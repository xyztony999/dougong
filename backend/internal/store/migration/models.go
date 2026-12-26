// Package migration 是迁移（migration）模块的数据访问层（api-migration.md v1.0
// §4.1.5 / §5.2 / §5.3；SQL 只允许出现在本包）。唯一持久化聚合根为 migration_task
// （迁移 049）：逐项结果 / 迁移前快照 / 清理清单 / 选中项选集以内嵌 JSON 列承载；
// related_task_id 为同域弱引用（无 FK）。全机单迁移任务互斥由部分唯一表达式索引
// idx_migration_task_inflight + 创建事务内判定双保险承载（I-01）。
package migration

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/dougong/dougong/backend/internal/store"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
)

// Executor 是 store.Executor 的别名（*sql.DB 与 *sql.Tx 共同满足）。
type Executor = store.Executor

// 任务动作（migration_task_action 枚举池定稿，DDL CHECK 兜底）。
const (
	ActionApply                  = "apply"
	ActionRollback               = "rollback"
	ActionSwitchStandard         = "switch_standard"
	ActionSwitchStandardRollback = "switch_standard_rollback"
	ActionCleanup                = "cleanup"
	ActionCleanupRestore         = "cleanup_restore"
)

// 任务状态（migration_task_status 枚举池定稿五态机，DDL CHECK 兜底）。
const (
	StatusPending   = "pending"
	StatusRunning   = "running"
	StatusSucceeded = "succeeded"
	StatusPartial   = "partial"
	StatusFailed    = "failed"
)

// 任务来源（编译期常量，DDL CHECK 兜底；审计 source 取任务创建来源）。
const (
	SourceWeb = "web"
	SourceCLI = "cli"
)

// 逐项/分步结果（migration_item_result 枚举池定稿）。
const (
	ResultSucceeded = "succeeded"
	ResultFailed    = "failed"
	ResultSkipped   = "skipped"
	ResultManual    = "manual"
)

// 迁移项类别（migration_item_category 枚举池定稿）。
const (
	CategorySiteCert     = "site_cert"
	CategoryDatabase     = "database"
	CategoryCronFirewall = "cron_firewall"
	CategoryEnvContainer = "env_container"
)

// 迁移项可行性（migration_item_feasibility 枚举池定稿）。
const (
	FeasibilityMigratable   = "migratable"
	FeasibilityManual       = "manual"
	FeasibilityUnmigratable = "unmigratable"
)

// 迁移源存在状态（migration_source_state 枚举池定稿）。
const (
	SourceStatePresent     = "present"
	SourceStateUninstalled = "uninstalled"
	SourceStateAbsent      = "absent"
)

// 标准版切换预检结论（migration_switch_conclusion 枚举池定稿）。
const (
	ConclusionSwitchable  = "switchable"
	ConclusionManual      = "manual"
	ConclusionUnsupported = "unsupported"
)

// 宝塔残留清理对象类型（migration_cleanup_kind 枚举池定稿）。
const (
	CleanupKindService   = "service"
	CleanupKindAutostart = "autostart"
	CleanupKindDirectory = "directory"
	CleanupKindCron      = "cron"
)

// env_type 枚举（既有定稿十值）。
const (
	EnvNginx      = "nginx"
	EnvApache     = "apache"
	EnvDocker     = "docker"
	EnvMySQL      = "mysql"
	EnvRedis      = "redis"
	EnvPHPFPM     = "php_fpm"
	EnvMongoDB    = "mongodb"
	EnvNode       = "node"
	EnvPython     = "python"
	EnvPostgreSQL = "postgresql"
)

// db_engine / db_conn_mode / firewall_backend / container_status 既有枚举引用。
const (
	DBEngineMySQL    = "mysql"
	DBEngineMariaDB  = "mariadb"
	DBEngineRedis    = "redis"
	DBEngineMongoDB  = "mongodb"
	DBEnginePostgres = "postgres"

	ConnModeSocket = "socket"
	ConnModeTCP    = "tcp"

	FirewallUFW       = "ufw"
	FirewallFirewalld = "firewalld"
	FirewallNone      = "none"

	ContainerRunning = "running"
	ContainerStopped = "stopped"
	ContainerPaused  = "paused"
)

// ErrNotFound 任务不存在（MIG_005 语义）。
var ErrNotFound = errors.New("store/migration: task not found")

// ErrStateConflict 任务状态条件更新未命中（I-07 状态机非法变更 / 重复终态回写）。
var ErrStateConflict = errors.New("store/migration: task state conflict")

// TaskItem 是 migration_task.items 内嵌 JSON 数组元素（api §4.1.1 items[]）。
type TaskItem struct {
	ItemID        *string `json:"itemId"`
	Category      *string `json:"category"`
	Kind          *string `json:"kind"`
	Name          string  `json:"name"`
	SourcePath    *string `json:"sourcePath"`
	Service       *string `json:"service"`
	FromVersion   *string `json:"fromVersion"`
	TargetVersion *string `json:"targetVersion"`
	Detail        *string `json:"detail"`
}

// ItemResult 是 migration_task.item_results 内嵌 JSON 数组元素
// （api §4.1.1 item_results[]；终态定格）。
type ItemResult struct {
	ItemID         *string `json:"itemId"`
	Step           *string `json:"step"`
	Category       *string `json:"category"`
	Kind           *string `json:"kind"`
	Name           string  `json:"name"`
	Result         string  `json:"result"`
	Reason         *string `json:"reason"`
	ProviderRef    *string `json:"providerRef"`
	RollbackResult *string `json:"rollbackResult"`
}

// SnapshotFile 是迁移前快照文件明细（仅落库供回滚校验 MIG_026，不向页面暴露 W-01）。
type SnapshotFile struct {
	OriginalPath string `json:"originalPath"`
	BackupPath   string `json:"backupPath"`
	SizeBytes    int64  `json:"sizeBytes"`
	Sha256       string `json:"sha256"`
}

// Snapshot 是 migration_task.snapshot DB JSON 列形状（api §4.1.1）。
type Snapshot struct {
	Dir        string         `json:"dir"`
	CreatedAt  string         `json:"createdAt"`
	TotalBytes int64          `json:"totalBytes"`
	Files      []SnapshotFile `json:"files"`
}

// CleanupManifestEntry 是清理清单条目（api §4.4.1；sha256 口径 P2）。
type CleanupManifestEntry struct {
	ItemID                 string `json:"itemId"`
	Kind                   string `json:"kind"`
	Name                   string `json:"name"`
	OriginalPath           string `json:"originalPath"`
	QuarantinePath         string `json:"quarantinePath"`
	SizeBytes              int64  `json:"sizeBytes"`
	Sha256                 string `json:"sha256"`
	MovedAt                string `json:"movedAt"`
	ServiceActiveBefore    *bool  `json:"serviceActiveBefore"`
	AutostartEnabledBefore *bool  `json:"autostartEnabledBefore"`
}

// CleanupManifest 是 migration_task.cleanup_manifest DB JSON 列形状，与隔离目录
// manifest.json 同内容（api §4.1.1 / §4.4.1）。
type CleanupManifest struct {
	QuarantineDir string                 `json:"quarantineDir"`
	Entries       []CleanupManifestEntry `json:"entries"`
	CleanedAt     string                 `json:"cleanedAt"`
	Operator      string                 `json:"operator"`
}

// Task 对应 migration_task 一行（聚合根 migration_task，api §4.1.1 字段清单）。
type Task struct {
	ID              int64
	Action          string
	Status          string
	Source          string
	RequestedBy     string
	TargetService   *string
	RelatedTaskID   *int64
	Items           []TaskItem
	ItemResults     []ItemResult
	Snapshot        *Snapshot
	CleanupManifest *CleanupManifest
	FailedStage     string
	Error           string
	OutputTail      string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	StartedAt       *time.Time
	FinishedAt      *time.Time
}

// Filter 是任务列表筛选与分页参数（api §4.1.4 task/list）。
type Filter struct {
	Action string
	Status string
	Limit  int
	Offset int
}

// FinishPayload 是终态定格回写载荷（SQL#7；与 finished 审计同事务 I-03）。
type FinishPayload struct {
	Status          string
	ItemResults     []ItemResult
	Snapshot        *Snapshot
	CleanupManifest *CleanupManifest
	FailedStage     string
	Error           string
	OutputTail      string
	FinishedAt      time.Time
}

// Store 聚合 migration 仓储 + 复用 account-auth audit_log 仓储（任务创建/终态
// 变更与审计同事务 I-02/I-03）。
type Store struct{ db *sql.DB }

// New 构造仓储聚合。
func New(db *sql.DB) *Store { return &Store{db: db} }

// Task 返回任务仓储。
func (s *Store) Task() *TaskRepo { return &TaskRepo{x: s.db} }

// Audit 返回 audit_log 仓储（非事务场景）。
func (s *Store) Audit() *storeauth.AuditRepo { return storeauth.NewAuditRepo(s.db) }

// TxStore 是事务视图（任务创建+发起审计 / 终态+终态审计 / 重启恢复+审计 同事务）。
type TxStore struct{ tx *sql.Tx }

// BeginTx 开启事务视图。
func (s *Store) BeginTx(ctx context.Context) (*TxStore, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("store/migration: begin tx: %w", err)
	}
	return &TxStore{tx: tx}, nil
}

// Commit 提交事务。
func (t *TxStore) Commit() error {
	if err := t.tx.Commit(); err != nil {
		return fmt.Errorf("store/migration: commit: %w", err)
	}
	return nil
}

// Rollback 回滚事务（已结束时错误由调用方按语义忽略）。
func (t *TxStore) Rollback() error {
	if err := t.tx.Rollback(); err != nil {
		return fmt.Errorf("store/migration: rollback: %w", err)
	}
	return nil
}

// Task 返回事务内任务仓储。
func (t *TxStore) Task() *TaskRepo { return &TaskRepo{x: t.tx} }

// Audit 返回事务内 audit_log 仓储（I-02/I-03 同事务脱敏审计）。
func (t *TxStore) Audit() *storeauth.AuditRepo { return storeauth.NewAuditRepo(t.tx) }

// Tx 暴露底层事务（仅本包与仓库测试使用，供同事务构造 audit 仓储跨包复用）。
func (t *TxStore) Tx() *sql.Tx { return t.tx }
