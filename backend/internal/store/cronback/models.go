// Package cronback 是计划任务与备份（cron-backup）模块的存储层：backup_job
// 主数据 + backup_run 执行历史两表（api-cron-backup.md §5.3；cron_job 零台账
// 不落库——D2 口径-1）。SQL 只出现在本包，全部参数化（G-02）。
//
// 事务组合：BackupExecutor 终态回写 + 轮转 DELETE + audit backup_rotated 同
// 事务原子提交（D-09）；手动触发 INSERT run 与 audit backup_run_triggered 同
// 事务（R-03/A-C3）——事务视图经 BeginTx 提供。
package cronback

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	store "github.com/dougong/dougong/backend/internal/store"
)

// Executor 是 *sql.DB 与 *sql.Tx 共同满足的最小执行接口（store 基座别名；
// 同一仓储即可绑定连接池、也可绑定事务，I-05 同事务组合）。
type Executor = store.Executor

// 备份源类型（backup_source_type 枚举，§3.4）。
const (
	SourceSiteDir  = "site_dir"
	SourceDatabase = "database"
)

// 备份目标类型（backup_target_type 枚举）。
const (
	TargetLocal = "local"
	TargetRsync = "rsync"
	TargetS3    = "s3"
)

// run 触发方式（backup_trigger 枚举）。
const (
	TriggerCron   = "cron"
	TriggerManual = "manual"
)

// run 状态机（backup_run_status 枚举，ADR-016）。
const (
	StatusRunning = "running"
	StatusSuccess = "success"
	StatusFailure = "failure"
)

// 哨兵错误（service 层翻译为 CB_* 错误码）。
var (
	// ErrJobNameTaken name 唯一索引冲突（I-06 → CB_005）。
	ErrJobNameTaken = errors.New("cronback: backup job name taken")
	// ErrRunMutex idx_run_running 部分唯一索引冲突（I-01 → CB_006 手动侧/调度侧跳过）。
	ErrRunMutex = errors.New("cronback: backup job already running")
	// ErrRestoreMutex idx_restore_running 部分唯一索引冲突（v2.4 I-13 → CB_013 全机单还原）。
	ErrRestoreMutex = errors.New("cronback: a restore run is already running")
)

// 还原记录状态机（restore_run_status 枚举，v2.4，ADR-035）。
const (
	RestoreStatusRunning = "running"
	RestoreStatusSuccess = "success"
	RestoreStatusPartial = "partial"
	RestoreStatusFailure = "failure"
)

// 逐源还原结果（restore_item_status 枚举，v2.4；终态记录内不出现 pending/running）。
const (
	RestoreItemPending = "pending"
	RestoreItemRunning = "running"
	RestoreItemSuccess = "success"
	RestoreItemFailure = "failure"
	RestoreItemSkipped = "skipped"
)

// 恢复前快照状态（snapshot.state：事实标注非状态机，v2.4）。
const (
	SnapshotAvailable = "available"
	SnapshotDeleted   = "deleted"
	SnapshotExpired   = "expired"
)

// 还原失败阶段（restore_item_status=failure 时 error 所注阶段，v2.4 §3.4）。
const (
	RestoreStageSnapshot = "snapshot" // 恢复前快照创建失败（目标未被改动）
	RestoreStageFetch    = "fetch"    // 产物取回
	RestoreStageExtract  = "extract"  // 解压换入
	RestoreStageImport   = "import"   // 导入
)

// RestoreSnapshot 是恢复前快照内嵌值对象：接口形态 {size, state}；Path/Dir 为快照
// 物理定位，随 sources JSON 持久化（下划线键名=内部字段），不外发——service 以
// 视图类型（RestoreSourceView）输出，不经本类型直接序列化到响应。
type RestoreSnapshot struct {
	Size  int64  `json:"size"`
	State string `json:"state"`
	Path  string `json:"_path,omitempty"` // 快照文件（站点=tar.gz；数据库=转储文件）
	Dir   string `json:"_dir,omitempty"`  // 删除单位（站点=同一文件；数据库=该源快照目录）
}

// RestoreSource 是 restore_run.sources JSON 元素（§4.4.1：逐源还原结果 + 恢复前
// 快照清单）。接口形态 {index, type, ref, engine, path?, instanceId?,
// instanceName?, database?, artifact:{name,size}, status, error?, snapshot?}；
// 下划线键名为编排内部字段（回退与启动善后须自库还原，故持久化）不外发。
type RestoreSource struct {
	Index        int              `json:"index"`
	Type         string           `json:"type"`
	Ref          string           `json:"ref"`
	Engine       *string          `json:"engine"`
	Path         *string          `json:"path,omitempty"`
	InstanceID   *int64           `json:"instanceId,omitempty"`
	InstanceName *string          `json:"instanceName,omitempty"`
	Database     *string          `json:"database,omitempty"`
	Artifact     FileEntry        `json:"artifact"`
	Status       string           `json:"status"`
	Error        string           `json:"error,omitempty"`
	Snapshot     *RestoreSnapshot `json:"snapshot,omitempty"`
	// Stage 失败阶段（snapshot/fetch/extract/import）；对外以 error 文本「[阶段] 原因」呈现。
	Stage string `json:"_stage,omitempty"`
	// SiteDir 站点目录源（还原目标=Path；按源类型而非任务定义判定）。
	SiteDir bool `json:"_siteDir"`
	// SourceSnapshotPath 回退来源=原记录快照文件路径（回退记录专用）。
	SourceSnapshotPath string `json:"_sourceSnapshotPath,omitempty"`
}

// RestoreRun 是 restore_run 行（v2.4，迁移 036；sources 在读写边界与 JSON 文本列互转）。
type RestoreRun struct {
	ID           int64
	RunID        int64
	JobID        int64
	JobName      string
	RollbackOf   *int64
	Status       string
	RequestedBy  string
	Sources      []RestoreSource
	ErrorMessage *string
	StartedAt    time.Time
	FinishedAt   *time.Time
}

// RestoreFilter 是还原记录检索条件（§4.4.4 list query）。
type RestoreFilter struct {
	JobID        *int64
	RunID        *int64
	Status       string
	RollbackOnly bool
	From         *time.Time
	To           *time.Time
}

// SourceItem 是备份源清单项（source_items JSON 值集合元素，§4.1.1）：
// site_dir 项只填 Path；database 项填 InstanceID，Database 可缺省=整实例全库
// （执行期逐库展开，A-C6）。
type SourceItem struct {
	Type       string `json:"type"`
	Path       string `json:"path,omitempty"`
	InstanceID int64  `json:"instanceId,omitempty"`
	Database   string `json:"database,omitempty"`
}

// TargetConfig 是备份目标值对象（target_config JSON）：
// local 填 Path；rsync 填 Host/User/Port?/Path（ssh 免密，凭据由运行环境提供）；
// s3 填 Endpoint/Bucket/Region/AccessKey，SecretEnc 为访问密钥密文（接口不回显明文）。
type TargetConfig struct {
	Path      string `json:"path,omitempty"`
	Host      string `json:"host,omitempty"`
	User      string `json:"user,omitempty"`
	Port      int    `json:"port,omitempty"`
	Endpoint  string `json:"endpoint,omitempty"`
	Bucket    string `json:"bucket,omitempty"`
	Region    string `json:"region,omitempty"`
	AccessKey string `json:"accessKey,omitempty"`
	SecretEnc string `json:"secretEnc,omitempty"`
}

// FileEntry 是产物清单项（files JSON：[{name,size}]，D-10 manifest files 快照）。
type FileEntry struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

// Job 是 backup_job 行（源清单/目标在读写边界与 JSON 文本列互转）。
// Enabled 是调度参与标记（v2.0 迁移 021：1=参与定时调度 0=停用；非状态机
// D-16——手动执行不读此标记，在途 run 不受影响）。
type Job struct {
	ID             int64
	Name           string
	SourceItems    []SourceItem
	TargetType     string
	TargetConfig   TargetConfig
	RetentionCount int
	ScheduleCron   string
	Enabled        bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Run 是 backup_run 行（files 在读写边界与 JSON 文本列互转；终态字段可空）。
type Run struct {
	ID           int64
	JobID        int64
	JobName      string
	Trigger      string
	Status       string
	StartedAt    time.Time
	FinishedAt   *time.Time
	ArtifactPath *string
	ArtifactSize *int64
	ErrorMessage *string
	Files        []FileEntry
}

// RunFilter 是历史检索条件（§4.2.4：jobId?/status?/trigger?/from?/to?；jobId
// 对已删任务仍有效——弱引用归组，D-12）。
type RunFilter struct {
	JobID   *int64
	Status  string
	Trigger string
	From    *time.Time
	To      *time.Time
}

// RotateVictim 是轮转将删除的记录（事务内先 SELECT 收集产物定位，DELETE 后
// 供事务外产物清理使用，D-09/A-C4）。
type RotateVictim struct {
	ID           int64
	ArtifactPath string
}

// marshalSourceItems 序列化源清单值集合。
func marshalSourceItems(items []SourceItem) (string, error) {
	b, err := json.Marshal(items)
	if err != nil {
		return "", fmt.Errorf("cronback: marshal source items: %w", err)
	}
	return string(b), nil
}

// unmarshalSourceItems 反序列化源清单值集合。
func unmarshalSourceItems(raw string) ([]SourceItem, error) {
	var items []SourceItem
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return nil, fmt.Errorf("cronback: unmarshal source items: %w", err)
	}
	return items, nil
}

// marshalTargetConfig 序列化目标值对象。
func marshalTargetConfig(t TargetConfig) (string, error) {
	b, err := json.Marshal(t)
	if err != nil {
		return "", fmt.Errorf("cronback: marshal target config: %w", err)
	}
	return string(b), nil
}

// unmarshalTargetConfig 反序列化目标值对象。
func unmarshalTargetConfig(raw string) (TargetConfig, error) {
	var t TargetConfig
	if err := json.Unmarshal([]byte(raw), &t); err != nil {
		return TargetConfig{}, fmt.Errorf("cronback: unmarshal target config: %w", err)
	}
	return t, nil
}

// marshalFiles 序列化产物清单。
func marshalFiles(files []FileEntry) (string, error) {
	b, err := json.Marshal(files)
	if err != nil {
		return "", fmt.Errorf("cronback: marshal files: %w", err)
	}
	return string(b), nil
}

// unmarshalFiles 反序列化产物清单（空串/NULL → nil）。
func unmarshalFiles(raw *string) ([]FileEntry, error) {
	if raw == nil || *raw == "" {
		return nil, nil
	}
	var files []FileEntry
	if err := json.Unmarshal([]byte(*raw), &files); err != nil {
		return nil, fmt.Errorf("cronback: unmarshal files: %w", err)
	}
	return files, nil
}

// formatTime/scanTime 等时间辅助与 store/auth、store/dbmgmt 同法（RFC3339
// UTC 文本列；DATETIME 列经 any 扫描兼容 string/[]byte/time.Time 三形态）。
func formatTime(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func scanTime(src any) (time.Time, error) {
	switch v := src.(type) {
	case time.Time:
		return v.UTC(), nil
	case string:
		return time.Parse(time.RFC3339, v)
	case []byte:
		return time.Parse(time.RFC3339, string(v))
	default:
		return time.Time{}, fmt.Errorf("cronback: unsupported time column %T", src)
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

func stringPtr(src any) *string {
	if src == nil {
		return nil
	}
	switch v := src.(type) {
	case string:
		s := v
		return &s
	case []byte:
		s := string(v)
		return &s
	default:
		return nil
	}
}

func int64Ptr(src any) *int64 {
	if src == nil {
		return nil
	}
	switch v := src.(type) {
	case int64:
		n := v
		return &n
	default:
		return nil
	}
}
