package cronback

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/backupx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storecron "github.com/dougong/dougong/backend/internal/store/cronback"
	"github.com/shirou/gopsutil/v4/disk"
)

// restore.go 是备份自动还原编排（api-cron-backup.md v2.4，ADR-035）：预检
// （RestorePreflight，D-21）/ 执行（D-26 异步提交）/ 回退（D-22）/ 快照删除 /
// 记录检索与详情。仅管理员可发起（路由层 RoleRequired）；恢复前快照保留 7 天
// 可回退；全机单还原由 idx_restore_running 部分唯一索引承载（I-13/D-23）。

// ---- v2.4 档位常量（§3.4，编译期，不入库不配置）----

const (
	// SnapshotRetention 恢复前快照保留期（SNAPSHOT_RETENTION=7d，D-22；设计默认待复核）。
	SnapshotRetention = 7 * 24 * time.Hour
	// RestoreSourceTimeout 单源执行超时（RESTORE_SOURCE_TIMEOUT=6h；超时该源 failure
	// 并中止其子进程，D-26）。
	RestoreSourceTimeout = 6 * time.Hour
	// SnapshotCleanupTick 快照到期清理调度周期（每日；启动时距上次超过 24h 补跑）。
	SnapshotCleanupTick = 24 * time.Hour
	// longRunningThreshold 预检提醒「预计超过 10 分钟」阈值。
	longRunningThreshold = 10 * time.Minute
	// restoreEstimateBytesPerSec 预估时长口径（50MB/s 经验值，仅用于提醒）。
	restoreEstimateBytesPerSec = int64(50 << 20)

	restoreStagingSubdir   = "restore-staging"
	restoreSnapshotsSubdir = "restore-snapshots"
	// 同盘暂存/旧目录名（D-24；带源序号防同父目录多源冲突；启动恢复善后按前缀识别）。
	restoreStagingPrefix = ".dougong-restore-"
	restoreOldPrefix     = ".dougong-restore-old-"
)

// ---- v2.4 审计动作码（object_type=restore_run，§3.4）----

const (
	// ActionBackupRestoreStarted 发起还原或回退（detail={restoreRunId, runId, sources 数, rollbackOf?}）。
	ActionBackupRestoreStarted = "backup_restore_started"
	// ActionBackupRestoreFinished 终态回写同事务（detail={restoreRunId, status, 逐源计数}；
	// 启动恢复中断亦用此码 result=failure）。
	ActionBackupRestoreFinished = "backup_restore_finished"
	// ActionBackupRestoreRolledBack 发起回退（detail={restoreRunId, rollbackOf}）。
	ActionBackupRestoreRolledBack = "backup_restore_rolled_back"
	// ActionBackupSnapshotRemoved 手动删除恢复前快照（detail={restoreRunId, count}）。
	ActionBackupSnapshotRemoved = "backup_snapshot_removed"
	// ActionBackupSnapshotsExpired 到期清理（source=system，detail={count}）。
	ActionBackupSnapshotsExpired = "backup_snapshots_expired"

	// ObjectTypeRestoreRun 审计对象类型。
	ObjectTypeRestoreRun = "restore_run"
)

// ---- 阻断/提醒原因（§4.4.4）----

const (
	blockerArtifactMissing = "artifact_missing"
	reasonPathMissing      = "path_missing"
	reasonPathNotDir       = "path_not_dir"
	reasonInstanceRemoved  = "instance_removed"
	reasonEngineMismatch   = "engine_mismatch"
	reasonSnapshotSpace    = "snapshot_space"
	reasonTargetSpace      = "target_space"

	warnBackupRunning = "backup_running"
	warnLongRunning   = "long_running"
)

// ---- DTO（§4.4.4）----

// RestoreBlocker 是预检阻断项 {code, sourceIndex?, reason?, message}；
// RequiredBytes/FreeBytes 为 snapshot_space / target_space 时的附加量（additive）。
type RestoreBlocker struct {
	Code          string  `json:"code"`
	SourceIndex   *int    `json:"sourceIndex"`
	Reason        *string `json:"reason"`
	Message       string  `json:"message"`
	RequiredBytes *int64  `json:"requiredBytes,omitempty"`
	FreeBytes     *int64  `json:"freeBytes,omitempty"`
}

// RestoreWarning 是预检提醒项 {code, message}。
type RestoreWarning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// RestorePreviewSource 是预检逐源落点视图。
type RestorePreviewSource struct {
	Index             int     `json:"index"`
	Type              string  `json:"type"`
	Ref               string  `json:"ref"`
	Engine            *string `json:"engine"`
	Path              *string `json:"path,omitempty"`
	InstanceID        *int64  `json:"instanceId,omitempty"`
	InstanceName      *string `json:"instanceName,omitempty"`
	Database          *string `json:"database,omitempty"`
	ArtifactAvailable bool    `json:"artifactAvailable"`
	TargetAvailable   bool    `json:"targetAvailable"`
}

// RestorePreviewData 是 GET /cron/backup-restore/preview data。
type RestorePreviewData struct {
	RunID                int64                  `json:"runId"`
	JobID                int64                  `json:"jobId"`
	JobName              string                 `json:"jobName"`
	Restorable           bool                   `json:"restorable"`
	Blockers             []RestoreBlocker       `json:"blockers"`
	Warnings             []RestoreWarning       `json:"warnings"`
	Sources              []RestorePreviewSource `json:"sources"`
	SnapshotSpaceBytes   int64                  `json:"snapshotSpaceBytes"`
	FreeSpaceBytes       int64                  `json:"freeSpaceBytes"`
	EstimatedDurationSec int64                  `json:"estimatedDurationSec"`
}

// RestoreExecuteReq 是 POST /cron/backup-restore/execute 请求体（强确认=执行记录编号）。
type RestoreExecuteReq struct {
	RunID        int64 `json:"runId"`
	ConfirmRunID int64 `json:"confirmRunId"`
	Sources      []int `json:"sources"`
}

// RestoreRollbackReq 是 POST /cron/backup-restore/rollback 请求体。
type RestoreRollbackReq struct {
	RestoreRunID        int64 `json:"restoreRunId"`
	ConfirmRestoreRunID int64 `json:"confirmRestoreRunId"`
}

// RestoreRunIDReq 是 snapshot-delete 请求体。
type RestoreRunIDReq struct {
	RestoreRunID int64 `json:"restoreRunId"`
}

// RestoreRunIDData 是 execute / rollback 成功 data。
type RestoreRunIDData struct {
	RestoreRunID int64 `json:"restoreRunId"`
}

// RestoreSnapshotDeleteData 是 snapshot-delete 成功 data。
type RestoreSnapshotDeleteData struct {
	RestoreRunID int64 `json:"restoreRunId"`
	Removed      int   `json:"removed"`
}

// RestoreQuery 是 list query 绑定形态。
type RestoreQuery struct {
	JobID        int64  `form:"jobId"`
	RunID        int64  `form:"runId"`
	Status       string `form:"status"`
	RollbackOnly bool   `form:"rollbackOnly"`
	From         string `form:"from"`
	To           string `form:"to"`
	Page         int    `form:"page"`
	PageSize     int    `form:"pageSize"`
}

// RestoreSummary 是列表项逐源计数摘要。
type RestoreSummary struct {
	Success int `json:"success"`
	Failure int `json:"failure"`
	Skipped int `json:"skipped"`
}

// RestoreRunItem 是 list items 元素。
type RestoreRunItem struct {
	ID                int64          `json:"id"`
	RunID             int64          `json:"runId"`
	JobID             int64          `json:"jobId"`
	JobName           string         `json:"jobName"`
	RollbackOf        *int64         `json:"rollbackOf"`
	Status            string         `json:"status"`
	RequestedBy       string         `json:"requestedBy"`
	StartedAt         string         `json:"startedAt"`
	FinishedAt        *string        `json:"finishedAt"`
	DurationMs        *int64         `json:"durationMs"`
	Summary           RestoreSummary `json:"summary"`
	SnapshotAvailable bool           `json:"snapshotAvailable"`
}

// RestoreRunListData 是 GET /cron/backup-restore/list data。
type RestoreRunListData struct {
	Items []RestoreRunItem `json:"items"`
	Total int64            `json:"total"`
}

// RestoreSnapshotView 是 detail sources[].snapshot 的接口形态 {size, state}（不含
// 快照物理定位，§4.4.1「快照物理路径不外发」）。
type RestoreSnapshotView struct {
	Size  int64  `json:"size"`
	State string `json:"state"`
}

// RestoreSourceView 是 detail sources[] 元素的接口形态（§4.4.4）：与 store 的
// RestoreSource 同形，但剔除下划线内部字段（快照路径 / 回退来源路径 / 阶段 / 源类别）。
type RestoreSourceView struct {
	Index        int                  `json:"index"`
	Type         string               `json:"type"`
	Ref          string               `json:"ref"`
	Engine       *string              `json:"engine"`
	Path         *string              `json:"path,omitempty"`
	InstanceID   *int64               `json:"instanceId,omitempty"`
	InstanceName *string              `json:"instanceName,omitempty"`
	Database     *string              `json:"database,omitempty"`
	Artifact     storecron.FileEntry  `json:"artifact"`
	Status       string               `json:"status"`
	Error        string               `json:"error,omitempty"`
	Snapshot     *RestoreSnapshotView `json:"snapshot,omitempty"`
}

// RestoreRunDetail 是 GET /cron/backup-restore/detail data。
type RestoreRunDetail struct {
	ID                int64               `json:"id"`
	RunID             int64               `json:"runId"`
	JobID             int64               `json:"jobId"`
	JobName           string              `json:"jobName"`
	RollbackOf        *int64              `json:"rollbackOf"`
	Status            string              `json:"status"`
	RequestedBy       string              `json:"requestedBy"`
	StartedAt         string              `json:"startedAt"`
	FinishedAt        *string             `json:"finishedAt"`
	DurationMs        *int64              `json:"durationMs"`
	ErrorMessage      *string             `json:"errorMessage"`
	Sources           []RestoreSourceView `json:"sources"`
	SnapshotAvailable bool                `json:"snapshotAvailable"`
	CanRollback       bool                `json:"canRollback"`
}

// ---- 来源解析（D-21：以执行记录 sources 快照为准）----

// restorableTargetType 推断执行记录目标类型（backup_run 不存目标类型：s3 以
// artifact_path 协议头判定；rsync 以任务定义判定——任务已删则按 local）。
func (s *Service) restorableTargetType(ctx context.Context, run *storecron.Run) string {
	if run.ArtifactPath != nil && strings.HasPrefix(*run.ArtifactPath, s3Scheme) {
		return storecron.TargetS3
	}
	job, err := s.store.Job().GetByID(ctx, run.JobID)
	if err == nil && job != nil && job.TargetType == storecron.TargetRsync {
		return storecron.TargetRsync
	}
	return storecron.TargetLocal
}

// runRestorable 来源可还原性判定（I-15）：status=success 且 target_type ∈ {local, s3}。
func (s *Service) runRestorable(ctx context.Context, run *storecron.Run) (bool, string) {
	if run.Status != storecron.StatusSuccess {
		return false, "not_success"
	}
	if s.restorableTargetType(ctx, run) == storecron.TargetRsync {
		return false, "target_not_readable"
	}
	return true, ""
}

// resolveRunSources 返回执行记录的源清单快照（manifest 语义；local 实读 manifest，
// s3 取回 manifest 或自任务定义与产物清单重建）。
func (s *Service) resolveRunSources(ctx context.Context, run *storecron.Run) ([]backupx.SourceSpec, error) {
	if run.ArtifactPath != nil && strings.HasPrefix(*run.ArtifactPath, s3Scheme) {
		return s.resolveS3RunSources(ctx, run)
	}
	port := s.jobPortHint(ctx, run.JobID)
	m, err := s.exec.ReadManifestPath(ctx, *run.ArtifactPath, port)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, backupx.ErrArtifactMissing
	}
	return m.Sources, nil
}

// artifactNameFor 产物文件名（与执行器命名同构；siteOrdinal 为 site_dir 项序号）。
func artifactNameFor(src backupx.SourceSpec, siteOrdinal int) string {
	return backupx.ArtifactNameFor(src, siteOrdinal)
}

// siteOrdinalOf 计算 sources 中第 idx 项若为 site_dir 的序号（从 1 起）。
func siteOrdinalOf(sources []backupx.SourceSpec, idx int) int {
	n := 0
	for i := 0; i <= idx && i < len(sources); i++ {
		if sources[i].Kind == storecron.SourceSiteDir {
			n++
		}
	}
	return n
}

// ---- 预检（RestorePreflight：阻断项 / 提醒项 / 逐源落点与空间）----

type preflight struct {
	blockers    []RestoreBlocker
	warnings    []RestoreWarning
	sources     []RestorePreviewSource
	snapBytes   int64
	estimateSec int64
}

func intPtrOf(n int64) *int64 { return &n }
func idxPtrOf(n int) *int     { return &n }

// freeBytesOf 路径所在文件系统可用空间（gopsutil 跨平台；失败返回 -1=未知）。
func freeBytesOf(path string) int64 {
	u, err := disk.Usage(path)
	if err != nil {
		return -1
	}
	return int64(u.Free)
}

// dirSizeOf 目录递归字节数（读失败按 0 计，仅用于空间预估）。
func dirSizeOf(root string) int64 {
	var total int64
	_ = filepath.WalkDir(root, func(_ string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if info, ierr := d.Info(); ierr == nil && info.Mode().IsRegular() {
			total += info.Size()
		}
		return nil
	})
	return total
}

// preflightRun 对一条可还原执行记录做预检。sel 为参与还原的源序号（nil=全部源；
// execute 的 sources 子集只对该子集判定）。checkMutex=false 用于 execute 时刻
// （互斥由 ListRunning + 部分唯一索引承载，不重复报阻断项）。
func (s *Service) preflightRun(ctx context.Context, run *storecron.Run, sources []backupx.SourceSpec, sel []int, checkMutex bool) (*preflight, error) {
	pf := &preflight{
		blockers: []RestoreBlocker{}, warnings: []RestoreWarning{},
		sources: make([]RestorePreviewSource, 0, len(sources)),
	}
	if sel == nil {
		sel = make([]int, len(sources))
		for i := range sel {
			sel[i] = i
		}
	}
	s3 := s.restorableTargetType(ctx, run) == storecron.TargetS3
	for _, i := range sel {
		src := sources[i]
		ps := RestorePreviewSource{
			Index: i, Type: src.Kind, Ref: src.Ref, Engine: strPtrOf(src.Engine),
		}
		if src.Kind == storecron.SourceSiteDir {
			ps.Path = strPtrOf(src.Path)
		} else {
			id := src.InstanceID
			ps.InstanceID = &id
			ps.InstanceName = strPtrOf(src.InstanceName)
			ps.Database = strPtrOf(src.Database)
		}
		// ① 产物齐备。
		name := artifactNameFor(src, siteOrdinalOf(sources, i))
		ok, size, aerr := s.artifactAvailable(ctx, run, s3, src, i, name, sources)
		if aerr != nil {
			return nil, aerr
		}
		ps.ArtifactAvailable = ok
		if !ok {
			pf.blockers = append(pf.blockers, RestoreBlocker{
				Code: errcode.ErrArtifactMissing.Symbol(), SourceIndex: idxPtrOf(i), Reason: strPtrOf(blockerArtifactMissing),
				Message: i18n.T(ctx, "产物缺失："+name, "Artifact missing: "+name),
			})
		}
		// ② 落点可用。
		available, reason, msg := s.targetAvailable(ctx, src)
		ps.TargetAvailable = available
		if !available {
			pf.blockers = append(pf.blockers, RestoreBlocker{
				Code: errcode.ErrRestoreTargetInvalid.Symbol(), SourceIndex: idxPtrOf(i), Reason: strPtrOf(reason), Message: msg,
			})
		}
		// ③ 快照空间估算（站点目录=当前大小；数据库源=按产物大小）。
		if ok {
			if src.Kind == storecron.SourceSiteDir {
				pf.snapBytes += dirSizeOf(src.Path)
			} else {
				pf.snapBytes += size
			}
		}
		// 站点目录暂存空间（目标所在文件系统，D-24 同盘暂存）。
		if src.Kind == storecron.SourceSiteDir && available {
			need := dirSizeOf(src.Path)
			free := freeBytesOf(filepath.Dir(src.Path))
			if free >= 0 && free < need {
				pf.blockers = append(pf.blockers, RestoreBlocker{
					Code: errcode.ErrRestoreTargetInvalid.Symbol(), SourceIndex: idxPtrOf(i), Reason: strPtrOf(reasonTargetSpace),
					Message: i18n.T(ctx, "目标所在文件系统可用空间不足以暂存还原内容："+src.Path,
						"Not enough free space on the target filesystem to stage the restore: "+src.Path),
					RequiredBytes: intPtrOf(need), FreeBytes: intPtrOf(free),
				})
			}
		}
		pf.sources = append(pf.sources, ps)
	}
	// ③ 快照空间（面板数据目录）。
	if pf.snapBytes > 0 {
		free := freeBytesOf(s.dataDir)
		if free >= 0 && free < pf.snapBytes {
			pf.blockers = append(pf.blockers, RestoreBlocker{
				Code: errcode.ErrRestoreTargetInvalid.Symbol(), Reason: strPtrOf(reasonSnapshotSpace),
				Message: i18n.T(ctx, "面板数据目录可用空间不足，无法创建恢复前快照",
					"Not enough free space in the panel data directory for pre-restore snapshots"),
				RequiredBytes: intPtrOf(pf.snapBytes), FreeBytes: intPtrOf(free),
			})
		}
	}
	// ④ 互斥。
	if checkMutex {
		running, err := s.store.Restore().ListRunning(ctx)
		if err != nil {
			return nil, fmt.Errorf("cronback: list running restores: %w", err)
		}
		if len(running) > 0 {
			pf.blockers = append(pf.blockers, RestoreBlocker{
				Code:    errcode.ErrRestoreBusy.Symbol(),
				Message: i18n.T(ctx, "已有还原任务进行中", "A restore task is already in progress"),
			})
		}
	}
	// 提醒项：同任务有备份进行中；预计超过 10 分钟。
	if runs, _, err := s.store.Run().Search(ctx, storecron.RunFilter{JobID: &run.JobID, Status: storecron.StatusRunning}, 0, 1); err == nil && len(runs) > 0 {
		pf.warnings = append(pf.warnings, RestoreWarning{Code: warnBackupRunning,
			Message: i18n.T(ctx, "同一任务有备份正在执行，还原期间产物可能变化",
				"A backup of the same job is running; artifacts may change during restore")})
	}
	pf.estimateSec = estimateRestoreSec(pf.snapBytes)
	if time.Duration(pf.estimateSec)*time.Second > longRunningThreshold {
		pf.warnings = append(pf.warnings, RestoreWarning{Code: warnLongRunning,
			Message: i18n.T(ctx, "预计耗时超过 10 分钟", "Expected to take more than 10 minutes")})
	}
	return pf, nil
}

func estimateRestoreSec(bytes int64) int64 {
	sec := bytes / restoreEstimateBytesPerSec
	if sec < 60 {
		sec = 60
	}
	return sec
}

// artifactAvailable 产物齐备判定（local：manifest files 内文件存在；s3：对象存在
// ——目录源按重建清单逐代际解析）。返回（是否齐备，产物字节数，错误）。
func (s *Service) artifactAvailable(ctx context.Context, run *storecron.Run, s3 bool,
	src backupx.SourceSpec, idx int, name string, sources []backupx.SourceSpec) (bool, int64, error) {
	if !s3 {
		p := filepath.Join(*run.ArtifactPath, name)
		st, err := os.Stat(p)
		if err != nil {
			return false, 0, nil
		}
		return true, st.Size(), nil
	}
	if src.Kind == storecron.SourceDatabase {
		return s.s3ObjectAvailable(ctx, run.ID, "db/"+name)
	}
	plan, err := s.planS3Dir(ctx, run, dirOrdinalOf(sources, idx))
	if err != nil {
		return false, 0, nil
	}
	var total int64
	for _, f := range plan {
		ok, size, err := s.s3ObjectAvailable(ctx, f.gen, f.name)
		if err != nil {
			return false, 0, err
		}
		if !ok {
			return false, 0, nil
		}
		total += size
	}
	return true, total, nil
}

// dirOrdinalOf site_dir 项在全部 site_dir 项中的序号（S3 布局 dir/{i} 的 i，从 0 起）。
func dirOrdinalOf(sources []backupx.SourceSpec, idx int) int {
	n := 0
	for i := 0; i < idx && i < len(sources); i++ {
		if sources[i].Kind == storecron.SourceSiteDir {
			n++
		}
	}
	return n
}

// targetAvailable 落点可用判定（站点目录：存在且为目录；数据库：实例仍在纳管且
// 引擎一致）。返回（可用, reason, message）。
func (s *Service) targetAvailable(ctx context.Context, src backupx.SourceSpec) (bool, string, string) {
	if src.Kind == storecron.SourceSiteDir {
		st, err := os.Stat(src.Path)
		switch {
		case err != nil:
			return false, reasonPathMissing, i18n.T(ctx, "站点目录不存在："+src.Path, "Site directory does not exist: "+src.Path)
		case !st.IsDir():
			return false, reasonPathNotDir, i18n.T(ctx, "路径不是目录："+src.Path, "Path is not a directory: "+src.Path)
		}
		return true, "", ""
	}
	if s.instArchive == nil {
		return false, reasonInstanceRemoved, i18n.T(ctx, "实例档案服务未装配", "Instance archive service is not configured")
	}
	arch, err := s.instArchive.InstanceArchive(ctx, src.InstanceID)
	if err != nil {
		return false, reasonInstanceRemoved, i18n.T(ctx, "实例档案读取失败", "Failed to read instance archive")
	}
	if !arch.Found {
		return false, reasonInstanceRemoved, fmt.Sprintf(i18n.T(ctx, "数据库实例已移除纳管（#%d）",
			"Database instance is no longer managed (#%d)"), src.InstanceID)
	}
	if src.Engine != "" && arch.Engine != src.Engine {
		return false, reasonEngineMismatch, fmt.Sprintf(i18n.T(ctx, "实例引擎与备份时不一致（%s → %s）",
			"Instance engine differs from backup time (%s → %s)"), src.Engine, arch.Engine)
	}
	return true, "", ""
}

// PreviewRestore GET /cron/backup-restore/preview（admin；无副作用——不写库不写审计）。
func (s *Service) PreviewRestore(ctx context.Context, runID int64) (*RestorePreviewData, error) {
	run, err := s.store.Run().GetByID(ctx, runID)
	if err != nil {
		return nil, fmt.Errorf("cronback: load run: %w", err)
	}
	if run == nil {
		return nil, errcode.ErrBackupRunNotFound
	}
	if ok, reason := s.runRestorable(ctx, run); !ok {
		return nil, errcode.ErrRunNotRestorable.WithData(map[string]any{"reason": reason})
	}
	data := &RestorePreviewData{
		RunID: run.ID, JobID: run.JobID, JobName: run.JobName,
		Blockers: []RestoreBlocker{}, Warnings: []RestoreWarning{}, Sources: []RestorePreviewSource{},
		FreeSpaceBytes: freeBytesOf(s.dataDir),
	}
	sources, err := s.resolveRunSources(ctx, run)
	if err != nil {
		data.Blockers = append(data.Blockers, RestoreBlocker{
			Code:    errcode.ErrArtifactMissing.Symbol(),
			Message: i18n.T(ctx, "产物清单缺失或不可读，无法还原", "Artifact manifest is missing or unreadable; cannot restore"),
		})
		return data, nil
	}
	if s.restore == nil {
		data.Blockers = append(data.Blockers, RestoreBlocker{
			Code:    errcode.ErrInternal.Symbol(),
			Message: i18n.T(ctx, "还原执行通道未装配", "Restore executor is not configured"),
		})
		return data, nil
	}
	pf, err := s.preflightRun(ctx, run, sources, nil, true)
	if err != nil {
		return nil, err
	}
	data.Blockers, data.Warnings, data.Sources = pf.blockers, pf.warnings, pf.sources
	data.SnapshotSpaceBytes, data.EstimatedDurationSec = pf.snapBytes, pf.estimateSec
	data.Restorable = len(pf.blockers) == 0
	return data, nil
}

// ExecuteRestore POST /cron/backup-restore/execute（强确认 → 互斥 → 落点/空间
// 执行时刻实况再校验 → INSERT restore_run(running) + 审计同事务 → 异步执行，
// 立即返回 restoreRunId，D-26）。
func (s *Service) ExecuteRestore(ctx context.Context, actor *authsvc.Identity, req *RestoreExecuteReq) (*RestoreRunIDData, error) {
	run, err := s.store.Run().GetByID(ctx, req.RunID)
	if err != nil {
		return nil, fmt.Errorf("cronback: load run: %w", err)
	}
	if run == nil {
		return nil, errcode.ErrBackupRunNotFound
	}
	if ok, reason := s.runRestorable(ctx, run); !ok {
		return nil, errcode.ErrRunNotRestorable.WithData(map[string]any{"reason": reason})
	}
	if req.ConfirmRunID != req.RunID { // 强确认：手工输入执行记录编号（D-21）
		return nil, errcode.ErrRestoreConfirmMismatch.WithFields(errcode.Field("confirmRunId",
			"确认编号与所选执行记录不一致", "Confirmation number does not match the selected run"))
	}
	if s.restore == nil { // 装配缺陷（fail-closed；校验链之后的内部错误）
		return nil, errcode.ErrInternal.WithData(map[string]any{"reason": "restore executor not configured"})
	}
	sources, err := s.resolveRunSources(ctx, run)
	if err != nil {
		if errors.Is(err, backupx.ErrArtifactMissing) {
			return nil, errcode.ErrArtifactMissing
		}
		return nil, fmt.Errorf("cronback: resolve run sources: %w", err)
	}
	sel, ec := selectRestoreSources(len(sources), req.Sources)
	if ec != nil {
		return nil, ec
	}
	// 互斥（I-13；idx_restore_running 部分唯一索引为最终保证，此处前置给出可读错误）。
	if running, err := s.store.Restore().ListRunning(ctx); err != nil {
		return nil, fmt.Errorf("cronback: list running restores: %w", err)
	} else if len(running) > 0 {
		return nil, errcode.ErrRestoreBusy.WithData(map[string]any{"runningRestoreRunId": running[0].ID})
	}
	// 落点与空间按执行时刻实况再校验（预检结论不缓存——不信任前端，R-14；只对所选
	// 源判定）。
	pf, err := s.preflightRun(ctx, run, sources, sel, false)
	if err != nil {
		return nil, err
	}
	if len(pf.blockers) > 0 {
		return nil, blockerError(pf.blockers[0])
	}
	rs := make([]storecron.RestoreSource, 0, len(sel))
	for _, i := range sel {
		src := sources[i]
		item := storecron.RestoreSource{
			Index: i, Type: src.Kind, Ref: src.Ref, Engine: strPtrOf(src.Engine),
			Artifact: storecron.FileEntry{Name: artifactNameFor(src, siteOrdinalOf(sources, i))},
			Status:   storecron.RestoreItemPending, SiteDir: src.Kind == storecron.SourceSiteDir,
		}
		if src.Kind == storecron.SourceSiteDir {
			item.Path = strPtrOf(src.Path)
		} else {
			id := src.InstanceID
			item.InstanceID, item.InstanceName, item.Database = &id, strPtrOf(src.InstanceName), strPtrOf(src.Database)
		}
		rs = append(rs, item)
	}
	now := s.clock()
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("cronback: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	id, err := tx.Restore().Create(ctx, storecron.RestoreRun{
		RunID: run.ID, JobID: run.JobID, JobName: run.JobName, RequestedBy: actorNameOf(actor), Sources: rs,
	}, now)
	if err != nil {
		if errors.Is(err, storecron.ErrRestoreMutex) {
			return nil, errcode.ErrRestoreBusy
		}
		return nil, fmt.Errorf("cronback: create restore run: %w", err)
	}
	if err := tx.Audit().Append(ctx, auditEntry(actor, ActionBackupRestoreStarted,
		ObjectTypeRestoreRun, fmt.Sprintf("%d", id),
		map[string]any{"restoreRunId": id, "runId": run.ID, "sources": len(rs)}, true), now); err != nil {
		return nil, fmt.Errorf("cronback: audit backup_restore_started: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("cronback: commit: %w", err)
	}
	go s.runRestoreSafely(id)
	return &RestoreRunIDData{RestoreRunID: id}, nil
}

// blockerError 首个阻断项 → 接口错误（CB_009 / CB_015 / CB_013）；preview 的全部阻断项
// 经 data.blockers 返回，execute 只需以首项作错误码与 data。
func blockerError(b RestoreBlocker) *errcode.Error {
	switch b.Code {
	case errcode.ErrArtifactMissing.Symbol():
		data := map[string]any{"reason": blockerArtifactMissing}
		if b.SourceIndex != nil {
			data["sourceIndex"] = *b.SourceIndex
		}
		return errcode.ErrArtifactMissing.WithData(data)
	case errcode.ErrRestoreBusy.Symbol():
		return errcode.ErrRestoreBusy.WithData(map[string]any{"reason": "restore_running"})
	case errcode.ErrInternal.Symbol():
		return errcode.ErrInternal
	}
	// CB_015：data={sourceIndex?, reason}；空间类阻断附 requiredBytes / freeBytes（additive）。
	data := map[string]any{}
	if b.SourceIndex != nil {
		data["sourceIndex"] = *b.SourceIndex
	}
	if b.Reason != nil {
		data["reason"] = *b.Reason
	}
	if b.RequiredBytes != nil {
		data["requiredBytes"] = *b.RequiredBytes
	}
	if b.FreeBytes != nil {
		data["freeBytes"] = *b.FreeBytes
	}
	return errcode.ErrRestoreTargetInvalid.WithData(data)
}

// selectRestoreSources 校验 sources 源序号数组（越界或重复→CB_001；缺省=全部）。
func selectRestoreSources(n int, sel []int) ([]int, *errcode.Error) {
	if len(sel) == 0 {
		out := make([]int, n)
		for i := range out {
			out[i] = i
		}
		return out, nil
	}
	seen := make(map[int]bool, len(sel))
	out := make([]int, 0, len(sel))
	for _, i := range sel {
		if i < 0 || i >= n || seen[i] {
			return nil, errcode.ErrCBValidation.WithFields(errcode.Field("sources",
				"sources 含越界或重复的源序号", "sources contains an out-of-range or duplicate source index"))
		}
		seen[i] = true
		out = append(out, i)
	}
	sort.Ints(out)
	return out, nil
}

// RollbackRestore POST /cron/backup-restore/rollback：以原记录快照为来源再执行一次
// 还原（新 restore_run，rollback_of 指向原记录；不创建新快照，D-22）。
func (s *Service) RollbackRestore(ctx context.Context, actor *authsvc.Identity, req *RestoreRollbackReq) (*RestoreRunIDData, error) {
	orig, err := s.store.Restore().GetByID(ctx, req.RestoreRunID)
	if err != nil {
		return nil, fmt.Errorf("cronback: load restore run: %w", err)
	}
	if orig == nil {
		return nil, errcode.ErrRestoreRunNotFound
	}
	// 原记录须为终态且至少一个源快照 available（在途记录不可回退，D-26；检查顺序
	// CB_010 → CB_014 → CB_012 → CB_013，§4.4.4）。
	if orig.Status == storecron.RestoreStatusRunning || len(availableSnapshots(orig)) == 0 {
		return nil, errcode.ErrRestoreSnapshotMissing
	}
	if req.ConfirmRestoreRunID != req.RestoreRunID {
		return nil, errcode.ErrRestoreConfirmMismatch.WithFields(errcode.Field("confirmRestoreRunId",
			"确认编号与所选还原记录不一致", "Confirmation number does not match the selected restore record"))
	}
	if s.restore == nil { // 装配缺陷（fail-closed）
		return nil, errcode.ErrInternal.WithData(map[string]any{"reason": "restore executor not configured"})
	}
	if running, err := s.store.Restore().ListRunning(ctx); err != nil {
		return nil, fmt.Errorf("cronback: list running restores: %w", err)
	} else if len(running) > 0 {
		return nil, errcode.ErrRestoreBusy.WithData(map[string]any{"runningRestoreRunId": running[0].ID})
	}
	rs := make([]storecron.RestoreSource, 0, len(orig.Sources))
	for _, o := range orig.Sources {
		item := o
		item.Snapshot = nil // 回退不创建新快照
		item.Error, item.Stage = "", ""
		if o.Snapshot != nil && o.Snapshot.State == storecron.SnapshotAvailable {
			item.Status = storecron.RestoreItemPending
			if st, err := os.Stat(o.Snapshot.Path); err == nil {
				item.Artifact = storecron.FileEntry{Name: filepath.Base(o.Snapshot.Path), Size: snapshotSize(st, o)}
			}
		} else {
			item.Status = storecron.RestoreItemSkipped
			item.Error = i18n.T(ctx, "该源快照不可用，已跳过", "Snapshot for this source is unavailable; skipped")
		}
		if o.Snapshot != nil {
			item.SourceSnapshotPath = o.Snapshot.Path
		}
		item.SiteDir = o.SiteDir
		rs = append(rs, item)
	}
	now := s.clock()
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("cronback: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	rollbackOf := orig.ID
	id, err := tx.Restore().Create(ctx, storecron.RestoreRun{
		RunID: orig.RunID, JobID: orig.JobID, JobName: orig.JobName, RollbackOf: &rollbackOf,
		RequestedBy: actorNameOf(actor), Sources: rs,
	}, now)
	if err != nil {
		if errors.Is(err, storecron.ErrRestoreMutex) {
			return nil, errcode.ErrRestoreBusy
		}
		return nil, fmt.Errorf("cronback: create rollback run: %w", err)
	}
	if err := tx.Audit().Append(ctx, auditEntry(actor, ActionBackupRestoreRolledBack,
		ObjectTypeRestoreRun, fmt.Sprintf("%d", id),
		map[string]any{"restoreRunId": id, "rollbackOf": orig.ID}, true), now); err != nil {
		return nil, fmt.Errorf("cronback: audit backup_restore_rolled_back: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("cronback: commit: %w", err)
	}
	go s.runRestoreSafely(id)
	return &RestoreRunIDData{RestoreRunID: id}, nil
}

func snapshotSize(st os.FileInfo, src storecron.RestoreSource) int64 {
	if st.IsDir() {
		return dirSizeOf(src.Snapshot.Path)
	}
	return st.Size()
}

// availableSnapshots 返回快照状态为 available 且快照文件仍在的源下标（回退 / 手动
// 删除 / 详情派生标记的共同判据，I-16：回退仅对 available 快照执行）。
func availableSnapshots(run *storecron.RestoreRun) []int {
	var out []int
	for i := range run.Sources {
		if snapshotFileExists(&run.Sources[i]) && run.Sources[i].Snapshot.State == storecron.SnapshotAvailable {
			out = append(out, i)
		}
	}
	return out
}

// snapshotAvailableAny 任一源快照 available（列表/详情派生标记）。
func snapshotAvailableAny(run *storecron.RestoreRun) bool {
	return len(availableSnapshots(run)) > 0
}

// DeleteSnapshots POST /cron/backup-restore/snapshot-delete：删除恢复前快照
// （此后不可回退）。running 中不可删（CB_013 reason=restore_running）；无 available
// 快照时无操作成功（幂等，不写审计）；否则删目录 + 状态置 deleted + 审计同事务。
func (s *Service) DeleteSnapshots(ctx context.Context, actor *authsvc.Identity, restoreRunID int64) (*RestoreSnapshotDeleteData, error) {
	run, err := s.store.Restore().GetByID(ctx, restoreRunID)
	if err != nil {
		return nil, fmt.Errorf("cronback: load restore run: %w", err)
	}
	if run == nil {
		return nil, errcode.ErrRestoreRunNotFound
	}
	if run.Status == storecron.RestoreStatusRunning {
		return nil, errcode.ErrRestoreBusy.WithData(map[string]any{"reason": "restore_running"})
	}
	idx := availableSnapshots(run)
	if len(idx) == 0 {
		return &RestoreSnapshotDeleteData{RestoreRunID: run.ID, Removed: 0}, nil
	}
	sources := run.Sources
	removed := 0
	for _, i := range idx {
		if err := os.RemoveAll(sources[i].Snapshot.Dir); err != nil && !os.IsNotExist(err) {
			return nil, fmt.Errorf("cronback: remove snapshot %d/%d: %w", run.ID, i, err)
		}
		sources[i].Snapshot.State = storecron.SnapshotDeleted
		removed++
	}
	_ = os.Remove(s.snapshotsDir(run.ID)) // 仅在该记录快照目录已空时删除
	now := s.clock()
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("cronback: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Restore().UpdateSnapshots(ctx, run.ID, sources); err != nil {
		return nil, fmt.Errorf("cronback: update snapshots: %w", err)
	}
	if err := tx.Audit().Append(ctx, auditEntry(actor, ActionBackupSnapshotRemoved,
		ObjectTypeRestoreRun, fmt.Sprintf("%d", run.ID),
		map[string]any{"restoreRunId": run.ID, "count": removed}, true), now); err != nil {
		return nil, fmt.Errorf("cronback: audit backup_snapshot_removed: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("cronback: commit: %w", err)
	}
	return &RestoreSnapshotDeleteData{RestoreRunID: run.ID, Removed: removed}, nil
}

// ListRestores GET /cron/backup-restore/list（筛选+公共分页，id 倒序）。
func (s *Service) ListRestores(ctx context.Context, q RestoreQuery) (*RestoreRunListData, error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 {
		q.PageSize = 20
	}
	if q.PageSize > 100 {
		q.PageSize = 100
	}
	filter := storecron.RestoreFilter{Status: q.Status, RollbackOnly: q.RollbackOnly}
	if q.JobID > 0 {
		filter.JobID = &q.JobID
	}
	if q.RunID > 0 {
		filter.RunID = &q.RunID
	}
	var err error
	if filter.From, err = parseOptTime(q.From, "from"); err != nil {
		return nil, err
	}
	if filter.To, err = parseOptTime(q.To, "to"); err != nil {
		return nil, err
	}
	switch filter.Status {
	case "", storecron.RestoreStatusRunning, storecron.RestoreStatusSuccess, storecron.RestoreStatusPartial, storecron.RestoreStatusFailure:
	default:
		return nil, errcode.ErrCBValidation.WithFields(errcode.Field("status",
			"status 非法（running|success|partial|failure）", "Invalid status (running|success|partial|failure)"))
	}
	runs, total, err := s.store.Restore().Search(ctx, filter, (q.Page-1)*q.PageSize, q.PageSize)
	if err != nil {
		return nil, fmt.Errorf("cronback: search restores: %w", err)
	}
	items := make([]RestoreRunItem, 0, len(runs))
	for _, r := range runs {
		items = append(items, RestoreRunItem{
			ID: r.ID, RunID: r.RunID, JobID: r.JobID, JobName: r.JobName, RollbackOf: r.RollbackOf,
			Status: r.Status, RequestedBy: r.RequestedBy,
			StartedAt: fmtTime(r.StartedAt), FinishedAt: fmtTimePtr(r.FinishedAt),
			DurationMs: durationMs(r.StartedAt, r.FinishedAt), Summary: summarizeRestore(r.Sources),
			SnapshotAvailable: snapshotAvailableAny(&r),
		})
	}
	return &RestoreRunListData{Items: items, Total: total}, nil
}

func parseOptTime(raw, field string) (*time.Time, error) {
	if raw == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, errcode.ErrCBValidation.WithFields(errcode.Field(field,
			field+" 须为 RFC3339 时间", field+" must be an RFC3339 time"))
	}
	return &t, nil
}

func summarizeRestore(sources []storecron.RestoreSource) RestoreSummary {
	var sum RestoreSummary
	for _, src := range sources {
		switch src.Status {
		case storecron.RestoreItemSuccess:
			sum.Success++
		case storecron.RestoreItemFailure:
			sum.Failure++
		case storecron.RestoreItemSkipped:
			sum.Skipped++
		}
	}
	return sum
}

// RestoreDetail GET /cron/backup-restore/detail（逐源进度 / 结果 / 快照状态；
// canRollback=终态且任一源快照 available）。
func (s *Service) RestoreDetail(ctx context.Context, restoreRunID int64) (*RestoreRunDetail, error) {
	run, err := s.store.Restore().GetByID(ctx, restoreRunID)
	if err != nil {
		return nil, fmt.Errorf("cronback: load restore run: %w", err)
	}
	if run == nil {
		return nil, errcode.ErrRestoreRunNotFound
	}
	sources := make([]RestoreSourceView, len(run.Sources))
	for i := range run.Sources {
		src := &run.Sources[i]
		sources[i] = restoreSourceView(*src)
		if src.Snapshot != nil && src.Snapshot.State == storecron.SnapshotAvailable && !snapshotFileExists(src) {
			// 记录为 available 而文件已缺失：如实按不可用呈现（不可回退，CB_014 语义）。
			sources[i].Snapshot = &RestoreSnapshotView{Size: src.Snapshot.Size, State: storecron.SnapshotDeleted}
		}
	}
	snapshotAvailable := len(availableSnapshots(run)) > 0
	detail := &RestoreRunDetail{
		ID: run.ID, RunID: run.RunID, JobID: run.JobID, JobName: run.JobName, RollbackOf: run.RollbackOf,
		Status: run.Status, RequestedBy: run.RequestedBy,
		StartedAt: fmtTime(run.StartedAt), FinishedAt: fmtTimePtr(run.FinishedAt),
		DurationMs: durationMs(run.StartedAt, run.FinishedAt), ErrorMessage: run.ErrorMessage,
		Sources: sources, SnapshotAvailable: snapshotAvailable,
	}
	detail.CanRollback = run.Status != storecron.RestoreStatusRunning && snapshotAvailable
	return detail, nil
}

// restoreSourceView store → 接口视图（剔除内部字段）。
func restoreSourceView(src storecron.RestoreSource) RestoreSourceView {
	v := RestoreSourceView{
		Index: src.Index, Type: src.Type, Ref: src.Ref, Engine: src.Engine, Path: src.Path,
		InstanceID: src.InstanceID, InstanceName: src.InstanceName, Database: src.Database,
		Artifact: src.Artifact, Status: src.Status, Error: src.Error,
	}
	if src.Snapshot != nil {
		v.Snapshot = &RestoreSnapshotView{Size: src.Snapshot.Size, State: src.Snapshot.State}
	}
	return v
}

func snapshotFileExists(src *storecron.RestoreSource) bool {
	return src.Snapshot != nil && src.Snapshot.Path != "" && func() bool {
		_, err := os.Stat(src.Snapshot.Path)
		return err == nil
	}()
}

// actorNameOf 发起者用户名快照（会话上下文留痕）。
func actorNameOf(actor *authsvc.Identity) string {
	if actor != nil && actor.Username != "" {
		return actor.Username
	}
	return "unknown"
}
