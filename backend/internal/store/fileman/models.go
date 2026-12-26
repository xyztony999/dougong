// Package fileman 是 file-manager 模块的数据访问层（SQL 只允许出现在本包及
// internal/store 基座）。行结构体即领域持久化模型，供 service 层引用
// （依赖方向：api → service → store，本包不感知 HTTP 与业务编排）。
package fileman

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/dougong/dougong/backend/internal/store"
)

// Executor 是 store.Executor 的别名（*sql.DB 与 *sql.Tx 共同满足），
// 仓储以它绑定连接池或事务。
type Executor = store.Executor

// trash_entry.status 取值（trash_entry_status 枚举，api-file-manager §3.4）。
const (
	TrashStatusInTrash  = "in_trash"
	TrashStatusRestored = "restored"
	TrashStatusPurged   = "purged"
)

// trash_entry.entry_type 取值（仅两值；符号链接按 file 归类，§4.1.1）。
const (
	EntryTypeFile      = "file"
	EntryTypeDirectory = "directory"
)

// trash_entry.source 取值域（api-file-manager.md v1.2 §3.4 TRASH_ENTRY_SOURCES，
// 模块常量非枚举池条目）：file_manager=本模块 HTTP 删除入站（缺省值，进程内
// 调用方不得传）；site_mgmt=站点管理删除站点时的根目录入站；新调用方须先登记。
const (
	TrashSourceFileManager = "file_manager"
	TrashSourceSiteMgmt    = "site_mgmt"
)

// TrashEntry 对应 trash_entry 行（聚合根，I-01~I-05/I-12 不变量见 §4.1.1）。
type TrashEntry struct {
	ID           int64
	OriginalPath string
	TrashName    string
	EntryType    string // file | directory
	Size         int64
	OperatorID   *int64
	OperatorName string // 冗余快照（D-12：落库后不随用户变化）
	Status       string // in_trash | restored | purged
	DeletedAt    time.Time
	ResolvedAt   *time.Time
	Source       string  // 来源标记（v1.2 D-19；TRASH_ENTRY_SOURCES 取值域）
	SourceRef    *string // 来源补充标识（v1.2 D-19；可空，如站点主域名）
}

// PathScope 对应 fs_path_scope 单行（id=1，D-02）。
type PathScope struct {
	RootPath     string
	ExcludedDirs []string // 逗号分隔存储，加载时拆分
	UpdatedAt    time.Time
}

// TrashCleanup 对应 trash_cleanup 单行（id=1，迁移 031）。
// Enabled 默认关；RetainDays 合法范围 1–90，默认 7。
type TrashCleanup struct {
	Enabled    bool
	RetainDays int
	UpdatedAt  time.Time
}

// FileVersion 对应 file_version 行（v1.3 D-22 版本快照记录）。
type FileVersion struct {
	ID             int64
	FilePath       string
	Size           int64
	StorageRelpath string
	OperatorID     *int64
	OperatorName   string
	CreatedAt      time.Time
}

// FileVersionSetting 对应 file_version_setting 单行（id=1，v1.3 D-22）。
type FileVersionSetting struct {
	KeepPerFile   int
	CapacityBytes int64
	UpdatedAt     time.Time
}

// quota_status 枚举取值（api-file-manager.md v1.3 §3.4 入池）。
const (
	QuotaStatusOK          = "ok"
	QuotaStatusWarning     = "warning"
	QuotaStatusExceeded    = "exceeded"
	QuotaStatusUnavailable = "unavailable"
)

// quota_alert_level 枚举取值（api-file-manager.md v1.3 §3.4 入池）。
const (
	QuotaAlertWarning   = "warning"
	QuotaAlertExceeded  = "exceeded"
	QuotaAlertRecovered = "recovered"
)

// DirQuota 对应 dir_quota 行（v1.3 D-23 配额定义 + 最近评估结论）。
type DirQuota struct {
	ID              int64
	Path            string
	LimitBytes      int64
	WarnPercent     int
	Enabled         bool
	LastStatus      *string
	LastUsedBytes   *int64
	LastFileCount   *int64
	LastDirCount    *int64
	LastPartial     bool
	LastError       *string
	LastEvaluatedAt *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// DirQuotaAlert 对应 dir_quota_alert 行（v1.3 D-24 只增告警账本）。
type DirQuotaAlert struct {
	ID          int64
	QuotaID     int64
	Path        string
	Level       string
	UsedBytes   int64
	LimitBytes  int64
	UsedPercent float64
	CreatedAt   time.Time
}

// ---- 时间映射：DDL 中 DATETIME 列以 TEXT(RFC3339, UTC) 存储，
// 字典序即时间序（与 store/auth 同口径）。 ----

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func formatTimePtr(t *time.Time) any {
	if t == nil {
		return nil
	}
	return formatTime(*t)
}

func scanTime(src any) (time.Time, error) {
	switch v := src.(type) {
	case string:
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return time.Time{}, fmt.Errorf("store/fileman: parse time %q: %w", v, err)
		}
		return t, nil
	case time.Time:
		// modernc.org/sqlite 对声明类型 DATETIME 的 TEXT 列会返回 time.Time。
		return v, nil
	default:
		return time.Time{}, fmt.Errorf("store/fileman: unexpected time column type %T", src)
	}
}

func scanTimePtr(src any) (*time.Time, error) {
	if src == nil {
		return nil, nil
	}
	t, err := scanTime(src)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// wrapErr 统一包装仓储错误（保持 %w 解链；sql.ErrNoRows 由调用方判语义）。
func wrapErr(op string, err error) error {
	if err == nil {
		return nil
	}
	if err == sql.ErrNoRows {
		return fmt.Errorf("store/fileman: %s: %w", op, err)
	}
	return fmt.Errorf("store/fileman: %s: %w", op, err)
}
