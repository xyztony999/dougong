package cronback

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/backupx"
	"github.com/dougong/dougong/backend/internal/i18n"
	storecron "github.com/dougong/dougong/backend/internal/store/cronback"
)

// restore_exec.go 是还原执行器（RestoreExecutor，2.3 还原编排 / 回退编排）、启动
// 恢复善后与快照到期清理。逐源：取回产物 → 创建恢复前快照（失败即 failure 且
// 目标未被改动，I-16）→ 还原（站点目录同盘暂存换入 D-24；数据库按引擎分流
// D-25）；终态判定 D-26：全部 success→success / 无一源成功→failure / 其余→partial。

// restoreContext 是一次还原执行的来源上下文（还原记录 + 来源执行记录 + S3 模式下
// 的重建源清单——dir/{i} 序号依据）。
type restoreContext struct {
	run      *storecron.RestoreRun
	src      *storecron.Run
	s3       bool
	resolved []backupx.SourceSpec
}

// localArtifactPath 本地产物路径（缺失→ErrArtifactMissing）。
func (rc *restoreContext) localArtifactPath(name string) (string, error) {
	if rc.src == nil || rc.src.ArtifactPath == nil {
		return "", fmt.Errorf("%w: %s", backupx.ErrArtifactMissing, name)
	}
	p := filepath.Join(*rc.src.ArtifactPath, name)
	if _, err := os.Stat(p); err != nil {
		return "", fmt.Errorf("%w: %s", backupx.ErrArtifactMissing, name)
	}
	return p, nil
}

// runRestoreSafely 单次还原执行（panic 隔离；ctx=进程生命周期，不随请求取消）。
func (s *Service) runRestoreSafely(id int64) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("cronback: restore executor panic", "restoreRunId", id, "panic", r)
			s.failRestoreDirect(context.Background(), id, i18n.T(context.Background(),
				"还原器内部错误（panic 已隔离）", "Internal restore executor error (panic isolated)"))
		}
	}()
	ctx := context.Background()
	if err := s.executeRestoreRun(ctx, id); err != nil {
		slog.ErrorContext(ctx, "cronback: execute restore run", "restoreRunId", id, "err", err)
		s.failRestoreDirect(ctx, id, err.Error())
	}
}

// failRestoreDirect 基础设施失败时的兜底终态（逐源未完成项置 failure）。
func (s *Service) failRestoreDirect(ctx context.Context, id int64, msg string) {
	run, err := s.store.Restore().GetByID(ctx, id)
	if err != nil || run == nil {
		return
	}
	if run.Status != storecron.RestoreStatusRunning {
		return
	}
	for i := range run.Sources {
		if run.Sources[i].Status == storecron.RestoreItemPending || run.Sources[i].Status == storecron.RestoreItemRunning {
			run.Sources[i].Status = storecron.RestoreItemFailure
			run.Sources[i].Error = msg
		}
	}
	now := s.clock()
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Restore().Finish(ctx, id, storecron.RestoreStatusFailure, run.Sources, &msg, now); err != nil {
		return
	}
	_ = tx.Audit().Append(ctx, systemAuditEntry(ActionBackupRestoreFinished, ObjectTypeRestoreRun,
		strconv.FormatInt(id, 10), restoreFinishedDetail(id, storecron.RestoreStatusFailure, run.Sources), now), now)
	_ = tx.Commit()
}

// snapshotsDir 某还原记录的快照目录 {数据目录}/restore-snapshots/{restoreRunId}/。
func (s *Service) snapshotsDir(restoreRunID int64) string {
	return filepath.Join(s.dataDir, restoreSnapshotsSubdir, strconv.FormatInt(restoreRunID, 10))
}

// stagingDir 某还原记录的产物暂存目录 {数据目录}/restore-staging/{restoreRunId}/。
func (s *Service) stagingDir(restoreRunID int64) string {
	return filepath.Join(s.dataDir, restoreStagingSubdir, strconv.FormatInt(restoreRunID, 10))
}

// stagingPaths 站点目录同盘暂存/旧目录路径（D-24；带源序号防同父目录多源冲突）。
func stagingPaths(run *storecron.RestoreRun, src *storecron.RestoreSource) (target, staging, old string) {
	target = *src.Path
	parent := filepath.Dir(target)
	staging = filepath.Join(parent, restoreStagingPrefix+strconv.FormatInt(run.ID, 10)+"-"+strconv.Itoa(src.Index))
	old = filepath.Join(parent, restoreOldPrefix+strconv.FormatInt(run.ID, 10)+"-"+strconv.Itoa(src.Index))
	return
}

func restoreFinishedDetail(id int64, status string, sources []storecron.RestoreSource) map[string]any {
	sum := summarizeRestore(sources)
	return map[string]any{"restoreRunId": id, "status": status,
		"success": sum.Success, "failure": sum.Failure, "skipped": sum.Skipped}
}

// executeRestoreRun 逐源执行编排（2.3）。
func (s *Service) executeRestoreRun(ctx context.Context, id int64) error {
	run, err := s.store.Restore().GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("cronback: load restore run: %w", err)
	}
	if run == nil || run.Status != storecron.RestoreStatusRunning {
		return nil // 已被启动恢复等先行转移
	}
	sources := run.Sources
	rc := &restoreContext{run: run}
	if srcRun, err := s.store.Run().GetByID(ctx, run.RunID); err == nil && srcRun != nil {
		rc.src = srcRun
		rc.s3 = srcRun.ArtifactPath != nil && strings.HasPrefix(*srcRun.ArtifactPath, s3Scheme)
		if rc.s3 {
			rc.resolved, _ = s.resolveS3RunSources(ctx, srcRun)
		}
	}
	for i := range sources {
		if sources[i].Status != storecron.RestoreItemPending {
			continue
		}
		sources[i].Status = storecron.RestoreItemRunning
		s.progress(ctx, id, sources)
		sctx, cancel := context.WithTimeout(ctx, RestoreSourceTimeout)
		stage, serr := s.restoreOne(sctx, rc, &sources, i)
		cancel()
		if serr != nil {
			if errors.Is(serr, context.DeadlineExceeded) {
				serr = errors.New(i18n.T(ctx, "超过单源还原时限（6 小时），已中止",
					"Exceeded the per-source restore time limit (6 hours); aborted"))
			}
			sources[i].Status = storecron.RestoreItemFailure
			sources[i].Stage = stage
			// D-22：error 注明失败阶段（[snapshot] … 时目标未被改动，I-16）。
			sources[i].Error = fmt.Sprintf("[%s] %s", stageLabel(stage), serr.Error())
			slog.WarnContext(ctx, "cronback: restore source failed",
				"restoreRunId", id, "sourceIndex", i, "stage", stage, "err", serr.Error())
		} else {
			sources[i].Status = storecron.RestoreItemSuccess
			sources[i].Error, sources[i].Stage = "", ""
		}
		s.progress(ctx, id, sources)
	}
	sum := summarizeRestore(sources)
	status := storecron.RestoreStatusSuccess
	switch {
	case sum.Success == 0:
		status = storecron.RestoreStatusFailure
	case sum.Failure > 0 || sum.Skipped > 0:
		status = storecron.RestoreStatusPartial
	}
	var errMsg *string
	if status == storecron.RestoreStatusFailure {
		m := i18n.T(ctx, "没有任何源还原成功", "No source was restored successfully")
		errMsg = &m
	}
	finishedAt := s.clock()
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("cronback: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Restore().Finish(ctx, id, status, sources, errMsg, finishedAt); err != nil {
		return fmt.Errorf("cronback: finish restore run: %w", err)
	}
	if err := tx.Audit().Append(ctx, systemAuditEntry(ActionBackupRestoreFinished, ObjectTypeRestoreRun,
		strconv.FormatInt(id, 10), restoreFinishedDetail(id, status, sources), finishedAt), finishedAt); err != nil {
		return fmt.Errorf("cronback: audit backup_restore_finished: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("cronback: commit: %w", err)
	}
	_ = os.RemoveAll(s.stagingDir(id))
	// 回退终态 success：删除原记录快照并置 deleted（D-22）；partial/failure 保留以便重试。
	if run.RollbackOf != nil && status == storecron.RestoreStatusSuccess {
		if err := s.setSnapshotsDeleted(ctx, *run.RollbackOf); err != nil {
			slog.WarnContext(ctx, "cronback: drop rolled-back snapshots", "restoreRunId", *run.RollbackOf, "err", err)
		}
	}
	return nil
}

// progress 逐源进度落库（失败只记日志，不中断执行——终态回写为唯一事实载体）。
func (s *Service) progress(ctx context.Context, id int64, sources []storecron.RestoreSource) {
	if _, err := s.store.Restore().UpdateProgress(ctx, id, sources); err != nil {
		slog.WarnContext(ctx, "cronback: update restore progress", "restoreRunId", id, "err", err)
	}
}

// restoreOne 还原单个源；返回失败阶段（snapshot/fetch/extract/import）。
func (s *Service) restoreOne(ctx context.Context, rc *restoreContext, sources *[]storecron.RestoreSource, i int) (string, error) {
	src := &(*sources)[i]
	rollback := rc.run.RollbackOf != nil
	if src.SiteDir {
		return s.restoreSiteDir(ctx, rc, sources, i, rollback)
	}
	return s.restoreDatabase(ctx, rc, sources, i, rollback)
}

func snapshotMissing(ctx context.Context) error {
	return errors.New(i18n.T(ctx, "恢复前快照文件缺失", "Pre-restore snapshot file is missing"))
}

// restoreSiteDir 站点目录源：取回 → 快照 → 解压换入（D-24）。
func (s *Service) restoreSiteDir(ctx context.Context, rc *restoreContext, sources *[]storecron.RestoreSource, i int, rollback bool) (string, error) {
	run := rc.run
	src := &(*sources)[i]
	target, staging, old := stagingPaths(run, src)
	_ = os.RemoveAll(staging)
	_ = os.RemoveAll(old)
	var archive string // 本地 tar.gz（S3 目录源直接取回到暂存目录，无 tar）
	switch {
	case rollback:
		archive = src.SourceSnapshotPath
		if st, err := os.Stat(archive); err != nil || st.IsDir() {
			return storecron.RestoreStageFetch, snapshotMissing(ctx)
		}
	case rc.s3:
		if err := os.MkdirAll(staging, 0o755); err != nil {
			return storecron.RestoreStageFetch, err
		}
		if _, err := s.fetchS3Dir(ctx, rc.src, dirOrdinalOf(rc.resolved, i), staging); err != nil {
			_ = os.RemoveAll(staging)
			return storecron.RestoreStageFetch, err
		}
	default:
		var err error
		if archive, err = rc.localArtifactPath(src.Artifact.Name); err != nil {
			return storecron.RestoreStageFetch, err
		}
	}
	// 恢复前快照（先快照后覆盖；回退不创建新快照，D-22）。
	if !rollback {
		snapPath := filepath.Join(s.snapshotsDir(run.ID), strconv.Itoa(src.Index)+".tar.gz")
		if err := os.MkdirAll(filepath.Dir(snapPath), 0o700); err != nil {
			return storecron.RestoreStageSnapshot, err
		}
		size, err := s.restore.SnapshotSiteDir(ctx, target, snapPath)
		if err != nil {
			_ = os.Remove(snapPath)
			return storecron.RestoreStageSnapshot, err
		}
		src.Snapshot = &storecron.RestoreSnapshot{Size: size, State: storecron.SnapshotAvailable, Path: snapPath, Dir: snapPath}
		s.progress(ctx, run.ID, *sources) // 快照定位先落库：换入后中断仍可回退
	}
	// 解压换入。
	if archive != "" {
		if err := os.MkdirAll(staging, 0o755); err != nil {
			return storecron.RestoreStageExtract, err
		}
		if _, err := s.restore.ExtractSiteDir(ctx, archive, staging); err != nil {
			_ = os.RemoveAll(staging)
			return storecron.RestoreStageExtract, err
		}
	}
	if err := s.restore.SwapInDir(ctx, target, staging, old); err != nil {
		_ = os.RemoveAll(staging)
		return storecron.RestoreStageExtract, err
	}
	return "", nil
}

// restoreDatabase 数据库源：取回 → 快照转储 → 按引擎导入（D-25）。
func (s *Service) restoreDatabase(ctx context.Context, rc *restoreContext, sources *[]storecron.RestoreSource, i int, rollback bool) (string, error) {
	run := rc.run
	src := &(*sources)[i]
	engine := deref(src.Engine)
	instanceID := int64(0)
	if src.InstanceID != nil {
		instanceID = *src.InstanceID
	}
	database := deref(src.Database)
	var artifact string
	var cleanup func()
	switch {
	case rollback:
		artifact = src.SourceSnapshotPath
		if st, err := os.Stat(artifact); err != nil || st.IsDir() {
			return storecron.RestoreStageFetch, snapshotMissing(ctx)
		}
	case rc.s3:
		local, c, err := s.pullS3(ctx, run.RunID, "db/"+src.Artifact.Name)
		if err != nil {
			return storecron.RestoreStageFetch, err
		}
		artifact, cleanup = local, c
	default:
		var err error
		if artifact, err = rc.localArtifactPath(src.Artifact.Name); err != nil {
			return storecron.RestoreStageFetch, err
		}
	}
	if cleanup != nil {
		defer cleanup()
	}
	// 恢复前快照：经备份执行同一通道转储当前库（MySQL=DumpStream / PostgreSQL=
	// pg_dump / MongoDB=mongodump）。
	if !rollback {
		snapDir := filepath.Join(s.snapshotsDir(run.ID), strconv.Itoa(src.Index))
		_ = os.RemoveAll(snapDir)
		spec := backupx.JobSpec{
			JobID: run.JobID, Name: "snapshot", RetentionCount: 1,
			Sources: []backupx.SourceSpec{{
				Kind: storecron.SourceDatabase, Ref: src.Ref, InstanceID: instanceID,
				InstanceName: deref(src.InstanceName), Database: database, Engine: engine,
			}},
			Target: backupx.TargetSpec{Type: backupx.TypeLocal, Path: snapDir},
		}
		res, err := s.exec.Execute(ctx, spec, s.clock())
		if err != nil {
			_ = os.RemoveAll(snapDir)
			return storecron.RestoreStageSnapshot, err
		}
		if len(res.Files) == 0 {
			_ = os.RemoveAll(snapDir)
			return storecron.RestoreStageSnapshot, errors.New(i18n.T(ctx, "快照转储未产生文件", "Snapshot dump produced no file"))
		}
		file := filepath.Join(res.ArtifactPath, res.Files[0].Name)
		src.Snapshot = &storecron.RestoreSnapshot{Size: res.Files[0].Size, State: storecron.SnapshotAvailable, Path: file, Dir: snapDir}
		s.progress(ctx, run.ID, *sources)
	}
	// 导入（D-25：逐库产物逐个导入，任一库失败→该源 failure 并写明库名）。
	var err error
	switch engine {
	case "mysql", "mariadb":
		err = s.restore.RestoreMySQL(ctx, instanceID, database, artifact)
	case "postgres":
		err = s.restore.RestorePostgres(ctx, instanceID, database, artifact)
	case "mongodb":
		err = s.restore.RestoreMongoDB(ctx, instanceID, artifact)
	default:
		err = fmt.Errorf(i18n.T(ctx, "不支持的还原引擎 %q", "Unsupported restore engine %q"), engine)
	}
	if err != nil {
		return storecron.RestoreStageImport, fmt.Errorf("%s: %w", restoreTargetLabel(src, database), err)
	}
	return "", nil
}

// restoreTargetLabel 数据库源的还原目标标签（库名；整实例 MongoDB 源为其实例 ref）。
func restoreTargetLabel(src *storecron.RestoreSource, database string) string {
	if database != "" {
		return database
	}
	return src.Ref
}

// stageLabel 失败阶段标签（空阶段兜底为 restore）。
func stageLabel(stage string) string {
	switch stage {
	case storecron.RestoreStageSnapshot, storecron.RestoreStageFetch, storecron.RestoreStageExtract, storecron.RestoreStageImport:
		return stage
	}
	return "restore"
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// ---- 启动恢复善后（2.3）----

// RecoverRestoreOrphans 启动恢复：全部 running 还原记录置 failure（面板重启中断；
// 已换入的源不自动撤回）+ 同事务审计；善后残留暂存/旧目录（旧目录在而目标缺失
// → 改回；其余残留清理）。返回受影响记录数。
func (s *Service) RecoverRestoreOrphans(ctx context.Context) (int64, error) {
	now := s.clock()
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return 0, fmt.Errorf("cronback: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	orphans, err := tx.Restore().MarkOrphanFailed(ctx, now, OrphanRunMessage)
	if err != nil {
		return 0, fmt.Errorf("cronback: mark orphan restores: %w", err)
	}
	for _, o := range orphans {
		if err := tx.Audit().Append(ctx, systemAuditEntry(ActionBackupRestoreFinished, ObjectTypeRestoreRun,
			strconv.FormatInt(o.ID, 10), restoreFinishedDetail(o.ID, storecron.RestoreStatusFailure, o.Sources), now), now); err != nil {
			return 0, fmt.Errorf("cronback: audit restore interrupted: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("cronback: commit: %w", err)
	}
	for _, o := range orphans {
		for i := range o.Sources {
			if !o.Sources[i].SiteDir || o.Sources[i].Path == nil {
				continue
			}
			s.tidyRestoreDirs(o.ID, &o.Sources[i])
		}
		_ = os.RemoveAll(s.stagingDir(o.ID))
	}
	return int64(len(orphans)), nil
}

// tidyRestoreDirs 单源暂存/旧目录善后（D-24：两次改名之间进程中断的恢复）。
func (s *Service) tidyRestoreDirs(restoreRunID int64, src *storecron.RestoreSource) {
	target, staging, old := stagingPaths(&storecron.RestoreRun{ID: restoreRunID}, src)
	_, tgtErr := os.Stat(target)
	_, oldErr := os.Stat(old)
	if oldErr == nil && tgtErr != nil {
		// 旧目录仍在而目标缺失：改回（目标内容以旧目录为准）。
		if err := os.Rename(old, target); err != nil {
			slog.Warn("cronback: restore dir recovery failed", "target", target, "old", old, "err", err)
			return // 改回失败：保留现状待人工处置，勿删任何残留
		}
	} else if oldErr == nil {
		_ = os.RemoveAll(old)
	}
	if _, err := os.Stat(staging); err == nil {
		_ = os.RemoveAll(staging)
	}
}

// ---- 快照到期清理（2.3 快照清理编排）----

// RunSnapshotCleanup 快照到期清理调度：启动即执行一次（幂等、廉价），此后每
// SnapshotCleanupTick 一次；ctx 取消退出。
func (s *Service) RunSnapshotCleanup(ctx context.Context) error {
	s.runSnapshotCleanupPass(ctx)
	ticker := time.NewTicker(SnapshotCleanupTick)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			s.runSnapshotCleanupPass(ctx)
		}
	}
}

func (s *Service) runSnapshotCleanupPass(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			slog.ErrorContext(ctx, "cronback: snapshot cleanup panic", "panic", r)
		}
	}()
	n, err := s.cleanupExpiredSnapshots(ctx)
	if err != nil {
		slog.WarnContext(ctx, "cronback: snapshot cleanup", "err", err)
		return
	}
	if n > 0 {
		slog.InfoContext(ctx, "cronback: expired restore snapshots", "count", n)
	}
}

// cleanupExpiredSnapshots 终态距今 ≥7 天且仍有 available 快照的记录：删除快照 →
// 状态置 expired → 审计 backup_snapshots_expired（system）。文件删除失败则状态
// 不变、下次重试。返回到期的源数。
func (s *Service) cleanupExpiredSnapshots(ctx context.Context) (int, error) {
	cutoff := s.clock().Add(-SnapshotRetention)
	count := 0
	for page := 0; ; page++ {
		runs, _, err := s.store.Restore().Search(ctx, storecron.RestoreFilter{}, page*200, 200)
		if err != nil {
			return count, fmt.Errorf("cronback: search restores for cleanup: %w", err)
		}
		for i := range runs {
			r := runs[i]
			if r.Status == storecron.RestoreStatusRunning || r.FinishedAt == nil || r.FinishedAt.After(cutoff) {
				continue
			}
			idx := availableSnapshots(&r)
			if len(idx) == 0 {
				continue
			}
			expired := make([]int, 0, len(idx))
			for _, j := range idx {
				if err := os.RemoveAll(r.Sources[j].Snapshot.Dir); err != nil && !os.IsNotExist(err) {
					slog.WarnContext(ctx, "cronback: remove expired snapshot", "restoreRunId", r.ID, "err", err)
					continue
				}
				expired = append(expired, j)
			}
			if len(expired) == 0 {
				continue
			}
			_ = os.Remove(s.snapshotsDir(r.ID)) // 仅在该记录快照目录已空时删除
			if err := s.setSnapshotState(ctx, r.ID, r.Sources, expired, storecron.SnapshotExpired); err != nil {
				return count, err
			}
			s.recordAudit(ctx, systemAuditEntry(ActionBackupSnapshotsExpired, ObjectTypeRestoreRun,
				strconv.FormatInt(r.ID, 10), map[string]any{"count": len(expired)}, s.clock()))
			count += len(expired)
		}
		if len(runs) < 200 {
			break
		}
	}
	return count, nil
}

// setSnapshotsDeleted 回退成功后把原记录的 available 快照置 deleted 并删除文件。
func (s *Service) setSnapshotsDeleted(ctx context.Context, restoreRunID int64) error {
	run, err := s.store.Restore().GetByID(ctx, restoreRunID)
	if err != nil || run == nil {
		return err
	}
	idx := availableSnapshots(run)
	if len(idx) == 0 {
		return nil
	}
	for _, j := range idx {
		if err := os.RemoveAll(run.Sources[j].Snapshot.Dir); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("cronback: remove snapshot %d/%d: %w", restoreRunID, j, err)
		}
	}
	_ = os.Remove(s.snapshotsDir(restoreRunID)) // 仅在该记录快照目录已空时删除
	return s.setSnapshotState(ctx, run.ID, run.Sources, idx, storecron.SnapshotDeleted)
}

// setSnapshotState 把指定源的快照状态更新（仅改 sources 内状态，不改记录 status）。
func (s *Service) setSnapshotState(ctx context.Context, id int64, sources []storecron.RestoreSource, idx []int, state string) error {
	for _, j := range idx {
		if sources[j].Snapshot != nil {
			sources[j].Snapshot.State = state
		}
	}
	_, err := s.store.Restore().UpdateSnapshots(ctx, id, sources)
	if err != nil {
		return fmt.Errorf("cronback: update snapshots: %w", err)
	}
	return nil
}
