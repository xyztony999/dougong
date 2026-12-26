package cronback

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/backupx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storecron "github.com/dougong/dougong/backend/internal/store/cronback"
)

// run.go 是 backup_run 编排：立即执行（D-07 异步提交）/执行 worker（A-C9）/
// 历史检索（D-11/D-12）/详情/产物下载（D-10/D-16）/启动恢复（D-08）。

// ListBackupJobs GET /cron/backup-job/list（含最近执行结论读时派生 D-11 与
// nextFireAt 调度器推算；v2.0：+enabled，停用任务 nextFireAt 恒 null——I-11；
// +sourceSummary[].engine，实例已移除时 null）。
func (s *Service) ListBackupJobs(ctx context.Context) (*BackupJobListData, error) {
	jobs, err := s.store.Job().List(ctx)
	if err != nil {
		return nil, fmt.Errorf("cronback: list jobs: %w", err)
	}
	now := s.clock()
	items := make([]BackupJobItem, 0, len(jobs))
	for _, j := range jobs {
		item := BackupJobItem{
			ID: j.ID, Name: j.Name, SourceSummary: s.toSourceDTOs(ctx, j.SourceItems),
			TargetType: j.TargetType, TargetBrief: targetBrief(j),
			RetentionCount: j.RetentionCount, ScheduleCron: j.ScheduleCron,
			Enabled: j.Enabled,
		}
		if j.Enabled { // 停用任务不解析、不推算下次触发点（D-13 v2.0/D-16）
			if next := NextFireStr(j.ScheduleCron, now); next != "" {
				item.NextFireAt = &next
			}
		}
		last, err := s.store.Run().LatestByJob(ctx, j.ID)
		if err != nil {
			return nil, fmt.Errorf("cronback: latest run of job %d: %w", j.ID, err)
		}
		if last != nil {
			item.LastRun = &LastRunSummary{
				ID: last.ID, Status: last.Status, Trigger: last.Trigger,
				StartedAt: fmtTime(last.StartedAt), FinishedAt: fmtTimePtr(last.FinishedAt),
			}
		}
		items = append(items, item)
	}
	return &BackupJobListData{Items: items}, nil
}

// BackupJobDetail GET /cron/backup-job/detail（v2.0/D-15：编辑回填的唯一来源
// ——结构化 sourceItems/targetConfig + enabled + 读时派生 nextFireAt/lastRun；
// 读时派生零写副作用；悬空实例 engine=null 如实）。
func (s *Service) BackupJobDetail(ctx context.Context, jobID int64) (*BackupJobDetailData, error) {
	job, err := s.store.Job().GetByID(ctx, jobID)
	if err != nil {
		return nil, fmt.Errorf("cronback: load job: %w", err)
	}
	if job == nil {
		return nil, errcode.ErrBackupJobNotFound
	}
	detail := &BackupJobDetailData{
		ID: job.ID, Name: job.Name,
		SourceItems:    s.toDetailSourceDTOs(ctx, job.SourceItems),
		TargetType:     job.TargetType,
		TargetConfig:   detailTargetConfig(job),
		RetentionCount: job.RetentionCount, ScheduleCron: job.ScheduleCron,
		Enabled:   job.Enabled,
		CreatedAt: fmtTime(job.CreatedAt), UpdatedAt: fmtTime(job.UpdatedAt),
	}
	if job.Enabled {
		if next := NextFireStr(job.ScheduleCron, s.clock()); next != "" {
			detail.NextFireAt = &next
		}
	}
	last, err := s.store.Run().LatestByJob(ctx, job.ID)
	if err != nil {
		return nil, fmt.Errorf("cronback: latest run of job %d: %w", job.ID, err)
	}
	if last != nil {
		detail.LastRun = &LastRunSummary{
			ID: last.ID, Status: last.Status, Trigger: last.Trigger,
			StartedAt: fmtTime(last.StartedAt), FinishedAt: fmtTimePtr(last.FinishedAt),
		}
	}
	return detail, nil
}

// toDetailSourceDTOs 源清单 → detail 结构化形态（D-15：{type, path?}|
// {type, instanceId, database?, engine}——database 仅指定库时下发；engine 读时
// 经档案 OHS 解析，悬空/异常 null）。
func (s *Service) toDetailSourceDTOs(ctx context.Context, items []storecron.SourceItem) []SourceDetailDTO {
	out := make([]SourceDetailDTO, 0, len(items))
	for _, it := range items {
		dto := SourceDetailDTO{Type: it.Type}
		switch it.Type {
		case storecron.SourceSiteDir:
			dto.Path = strPtrOf(it.Path)
		case storecron.SourceDatabase:
			id := it.InstanceID
			dto.InstanceID = &id
			if it.Database != "" { // 整实例项无该键（与 create 请求形态一致）
				dto.Database = strPtrOf(it.Database)
			}
			if s.instArchive != nil {
				if arch, err := s.instArchive.InstanceArchive(ctx, it.InstanceID); err == nil && arch.Found {
					dto.Engine = strPtrOf(arch.Engine)
				}
			}
		}
		out = append(out, dto)
	}
	return out
}

// detailTargetConfig 目标值对象 → detail 形态（rsync 形态恒含 port——存储值
// 0〔缺省〕回填为 22；local 形态仅 path；s3 回连接参数，不回密钥）。
func detailTargetConfig(j *storecron.Job) TargetConfigDetail {
	tc := TargetConfigDetail{}
	switch j.TargetType {
	case storecron.TargetRsync:
		host, user, path := j.TargetConfig.Host, j.TargetConfig.User, j.TargetConfig.Path
		port := j.TargetConfig.Port
		if port == 0 {
			port = 22
		}
		tc.Host, tc.User, tc.Path, tc.Port = &host, &user, &path, &port
	case storecron.TargetS3:
		endpoint, bucket, region, accessKey := j.TargetConfig.Endpoint, j.TargetConfig.Bucket, j.TargetConfig.Region, j.TargetConfig.AccessKey
		tc.Endpoint, tc.Bucket, tc.Region, tc.AccessKey = &endpoint, &bucket, &region, &accessKey
		tc.SecretSet = j.TargetConfig.SecretEnc != ""
	default:
		path := j.TargetConfig.Path
		tc.Path = &path
	}
	return tc
}

// SetBackupJobEnabled 启用/停用编排（D-16：幂等——标记已一致=无操作返回，
// 不写库不写审计；否则与审计同事务 UPDATE，R-03；在途 run 不受影响；停用
// 任务自下一 tick 起不再触发、启用自当时刻重算下次触发——调度器逐 tick 读表）。
func (s *Service) SetBackupJobEnabled(ctx context.Context, actor *authsvc.Identity, jobID int64, enable bool) (*BackupJobEnabledData, error) {
	job, err := s.store.Job().GetByID(ctx, jobID)
	if err != nil {
		return nil, fmt.Errorf("cronback: load job: %w", err)
	}
	if job == nil {
		return nil, errcode.ErrBackupJobNotFound
	}
	if job.Enabled != enable {
		now := s.clock()
		tx, err := s.store.BeginTx(ctx)
		if err != nil {
			return nil, fmt.Errorf("cronback: begin tx: %w", err)
		}
		defer func() { _ = tx.Rollback() }()
		if err := tx.Job().SetEnabled(ctx, job.ID, enable, now); err != nil {
			return nil, translateJobErr(err)
		}
		action := ActionBackupJobDisabled
		if enable {
			action = ActionBackupJobEnabled
		}
		if err := tx.Audit().Append(ctx, auditEntry(actor, action,
			ObjectTypeBackupJob, fmt.Sprintf("%d", job.ID),
			map[string]any{"name": job.Name, "enabled": enable}, true), now); err != nil {
			return nil, fmt.Errorf("cronback: audit %s: %w", action, err)
		}
		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("cronback: commit: %w", err)
		}
	}
	return &BackupJobEnabledData{JobID: job.ID, Enabled: enable}, nil
}

// RunBackupJob POST /cron/backup-job/run：互斥（I-01 由部分唯一索引承载——
// 竞态不可能）→ INSERT run(running, manual) + audit 同事务（A-C3）→ 入队
// 异步执行 → 立即返回 runId（D-07）。
func (s *Service) RunBackupJob(ctx context.Context, actor *authsvc.Identity, jobID int64) (*BackupRunIDData, error) {
	job, err := s.store.Job().GetByID(ctx, jobID)
	if err != nil {
		return nil, fmt.Errorf("cronback: load job: %w", err)
	}
	if job == nil {
		return nil, errcode.ErrBackupJobNotFound
	}
	now := s.clock()
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("cronback: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	runID, err := tx.Run().Create(ctx, job.ID, job.Name, storecron.TriggerManual, now)
	if err != nil {
		if errors.Is(err, storecron.ErrRunMutex) {
			return nil, errcode.ErrBackupJobRunning
		}
		return nil, fmt.Errorf("cronback: create run: %w", err)
	}
	if err := tx.Audit().Append(ctx, auditEntry(actor, ActionBackupRunTriggered,
		ObjectTypeBackupRun, fmt.Sprintf("%d", runID),
		map[string]any{"jobId": job.ID, "jobName": job.Name, "trigger": storecron.TriggerManual},
		true), now); err != nil {
		return nil, fmt.Errorf("cronback: audit backup_run_triggered: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("cronback: commit: %w", err)
	}
	it, werr := s.makeWork(job, runID, now)
	if werr != nil {
		s.failRunDirect(ctx, runID, now, i18n.T(ctx, "对象存储密钥无法解密", "Cannot decrypt object storage secret"))
		return &BackupRunIDData{RunID: runID}, nil
	}
	if !s.enqueue(it) {
		// 队列满（A-C9）：如实置失败——run 是唯一事实载体。
		s.failRunDirect(ctx, runID, now, i18n.T(ctx, "执行队列已满，请稍后重试", "Execution queue is full; please try again later"))
	}
	return &BackupRunIDData{RunID: runID}, nil
}

// enqueue 非阻塞入队（队列满返回 false）。
func (s *Service) enqueue(it workItem) bool {
	select {
	case s.queue <- it:
		return true
	default:
		return false
	}
}

// failRunDirect 直接置 run 失败（入队失败的补偿路径；孤儿恢复同语义兜底）。
func (s *Service) failRunDirect(ctx context.Context, runID int64, now time.Time, msg string) {
	n, err := s.store.Run().FinishFailure(ctx, runID, now, msg)
	if err != nil {
		slog.ErrorContext(ctx, "cronback: fail run direct", "runId", runID, "err", err)
		return
	}
	if n == 0 {
		slog.WarnContext(ctx, "cronback: run already terminal on direct fail", "runId", runID)
	}
}

// ListBackupRuns GET /cron/backup-run/list（筛选+公共分页，id 倒序 D-11）。
func (s *Service) ListBackupRuns(ctx context.Context, q RunQuery) (*BackupRunListData, error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 {
		q.PageSize = 20
	}
	if q.PageSize > 100 {
		q.PageSize = 100
	}
	filter := storecron.RunFilter{Status: q.Status, Trigger: q.Trigger}
	if q.JobID > 0 {
		filter.JobID = &q.JobID
	}
	if q.From != "" {
		t, err := time.Parse(time.RFC3339, q.From)
		if err != nil {
			return nil, errcode.ErrCBValidation.WithFields(
				errcode.Field("from", "from 须为 RFC3339 时间", "from must be an RFC3339 time"))
		}
		filter.From = &t
	}
	if q.To != "" {
		t, err := time.Parse(time.RFC3339, q.To)
		if err != nil {
			return nil, errcode.ErrCBValidation.WithFields(
				errcode.Field("to", "to 须为 RFC3339 时间", "to must be an RFC3339 time"))
		}
		filter.To = &t
	}
	if filter.Status != "" && filter.Status != storecron.StatusRunning &&
		filter.Status != storecron.StatusSuccess && filter.Status != storecron.StatusFailure {
		return nil, errcode.ErrCBValidation.WithFields(
			errcode.Field("status", "status 非法（running|success|failure）",
				"Invalid status (running|success|failure)"))
	}
	if filter.Trigger != "" && filter.Trigger != storecron.TriggerCron &&
		filter.Trigger != storecron.TriggerManual {
		return nil, errcode.ErrCBValidation.WithFields(
			errcode.Field("trigger", "trigger 非法（cron|manual）",
				"Invalid trigger (cron|manual)"))
	}
	runs, total, err := s.store.Run().Search(ctx, filter, (q.Page-1)*q.PageSize, q.PageSize)
	if err != nil {
		return nil, fmt.Errorf("cronback: search runs: %w", err)
	}
	items := make([]BackupRunItem, 0, len(runs))
	for _, r := range runs {
		items = append(items, BackupRunItem{
			ID: r.ID, JobID: r.JobID, JobName: r.JobName, Trigger: r.Trigger,
			Status: r.Status, StartedAt: fmtTime(r.StartedAt), FinishedAt: fmtTimePtr(r.FinishedAt),
			DurationMs:   durationMs(r.StartedAt, r.FinishedAt),
			ArtifactSize: r.ArtifactSize, ErrorBrief: briefPtr(r.ErrorMessage, ErrorBriefLength),
		})
	}
	return &BackupRunListData{Items: items, Total: total}, nil
}

// BackupRunDetail GET /cron/backup-run/detail（CB_007；sources 来自 manifest
// 语义 A-C5——success+local 实读，running/failure/rsync 为 null）。
func (s *Service) BackupRunDetail(ctx context.Context, runID int64) (*BackupRunDetail, error) {
	run, err := s.store.Run().GetByID(ctx, runID)
	if err != nil {
		return nil, fmt.Errorf("cronback: load run: %w", err)
	}
	if run == nil {
		return nil, errcode.ErrBackupRunNotFound
	}
	detail := &BackupRunDetail{
		ID: run.ID, JobID: run.JobID, JobName: run.JobName, Trigger: run.Trigger,
		Status: run.Status, StartedAt: fmtTime(run.StartedAt), FinishedAt: fmtTimePtr(run.FinishedAt),
		DurationMs:   durationMs(run.StartedAt, run.FinishedAt),
		ArtifactPath: run.ArtifactPath, ArtifactSize: run.ArtifactSize,
		Files: run.Files, ErrorMessage: run.ErrorMessage,
	}
	// v2.4 读时派生（零写副作用）：restorable=来源可还原性（I-15）；restoreCount=以该
	// 记录为来源的还原记录数（SQL #18）。计数失败不阻断详情（按 0 呈现并记日志）。
	detail.Restorable, _ = s.runRestorable(ctx, run)
	if n, cerr := s.store.Restore().CountByRun(ctx, run.ID); cerr == nil {
		detail.RestoreCount = n
	} else {
		slog.WarnContext(ctx, "cronback: count restores of run", "runId", run.ID, "err", cerr)
	}
	if run.Status == storecron.StatusSuccess && run.ArtifactPath != nil && !strings.HasPrefix(*run.ArtifactPath, s3Scheme) {
		port := s.jobPortHint(ctx, run.JobID)
		m, merr := s.exec.ReadManifestPath(ctx, *run.ArtifactPath, port)
		switch {
		case merr == nil && m != nil:
			detail.Sources = m.Sources
		case errors.Is(merr, backupx.ErrRemoteManifest):
			// rsync 目标 MVP 不拉流（A-C5）：files 清单已完整呈现。
		case merr == nil:
			// manifest 为空（不可达防御）：如实置 null。
		default:
			slog.WarnContext(ctx, "cronback: read manifest", "runId", run.ID, "err", merr)
		}
	}
	return detail, nil
}

// DownloadArtifact GET /cron/backup-run/download 校验链（CB_007 → CB_008 →
// file ∈ files（否则 CB_001）→ 文件存在 CB_009）；全过才开流（D-16 流式响应
// 账同判）。审计 backup_artifact_downloaded（security，数据取出口径）。
func (s *Service) DownloadArtifact(ctx context.Context, actor *authsvc.Identity, runID int64, file string) (*DownloadTarget, error) {
	run, err := s.store.Run().GetByID(ctx, runID)
	if err != nil {
		return nil, fmt.Errorf("cronback: load run: %w", err)
	}
	if run == nil {
		return nil, errcode.ErrBackupRunNotFound
	}
	if run.Status != storecron.StatusSuccess || run.ArtifactPath == nil {
		return nil, errcode.ErrRunNotDownloadable
	}
	if file == "" || !inFiles(run.Files, file) {
		return nil, errcode.ErrCBValidation.WithFields(
			errcode.Field("file", "file 必须为产物清单内的文件名",
				"file must be a file name from the artifact manifest"))
	}
	var local string
	var cleanup func()
	if strings.HasPrefix(*run.ArtifactPath, s3Scheme) {
		local, cleanup, err = s.pullS3(ctx, run.ID, file)
	} else {
		port := s.jobPortHint(ctx, run.JobID)
		local, cleanup, err = s.exec.PullFile(ctx, *run.ArtifactPath, file, port)
	}
	if err != nil {
		if errors.Is(err, backupx.ErrArtifactMissing) {
			return nil, errcode.ErrArtifactMissing
		}
		return nil, fmt.Errorf("cronback: pull artifact: %w", err)
	}
	if cleanup == nil {
		cleanup = func() {}
	}
	st, err := statSize(local)
	if err != nil {
		cleanup()
		return nil, fmt.Errorf("cronback: stat artifact: %w", err)
	}
	s.recordAudit(ctx, downloadAuditEntry(actor, run.ID, file, st))
	return &DownloadTarget{Name: file, Size: st, Path: local, Cleanup: cleanup}, nil
}

// jobPortHint 已删/未知任务的 rsync 产物按默认端口 22 拉回（A-C14：非默认
// 端口任务的 job 删除后下载将以连接错误如实呈现）。
func (s *Service) jobPortHint(ctx context.Context, jobID int64) int {
	job, err := s.store.Job().GetByID(ctx, jobID)
	if err != nil || job == nil {
		return 0
	}
	if job.TargetType == storecron.TargetRsync {
		return job.TargetConfig.Port
	}
	return 0
}

// downloadAuditEntry 下载审计（category=security——数据取出口径对齐
// file-manager file_downloaded 先例，§4.2.4）。
func downloadAuditEntry(actor *authsvc.Identity, runID int64, file string, size int64) audit.Entry {
	e := auditEntry(actor, ActionBackupArtifactDownloaded, ObjectTypeBackupRun,
		fmt.Sprintf("%d", runID),
		map[string]any{"runId": runID, "file": file, "sizeBytes": size}, true)
	e.Category = audit.CategorySecurity
	return e
}

// RunExecutor 是执行 worker 主循环（main 编排启动，A-C9；ctx 取消退出——
// G-06；单条执行 panic 由 worker 隔离）。
func (s *Service) RunExecutor(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case it := <-s.queue:
			s.runOneSafely(ctx, it)
		}
	}
}

// runOneSafely 单条执行 panic 隔离（backend-03 §5）。
func (s *Service) runOneSafely(ctx context.Context, it workItem) {
	defer func() {
		if r := recover(); r != nil {
			slog.ErrorContext(ctx, "cronback: executor panic", "runId", it.runID, "panic", r)
			s.failRunDirect(context.Background(), it.runID, s.clock(),
				i18n.T(context.Background(), "执行器内部错误（panic 已隔离）",
					"Internal executor error (panic isolated)"))
		}
	}()
	if err := s.executeRun(ctx, it); err != nil {
		slog.ErrorContext(ctx, "cronback: execute run", "runId", it.runID, "err", err)
	}
}

// executeRun 执行编排落库段（2.3）：BackupExecutor 逐源执行 → 同事务（终态
// 回写 + 轮转 DELETE + audit backup_rotated〔成功且确有删除时〕，D-09）→
// 事务后产物清理（best-effort，A-C4）。
func (s *Service) executeRun(ctx context.Context, it workItem) error {
	var res backupx.ExecResult
	var execErr error
	if it.s3 != nil {
		res, execErr = s.executeS3(ctx, it)
	} else {
		res, execErr = s.exec.Execute(ctx, it.spec, it.startedAt)
	}
	finishedAt := s.clock()
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if execErr != nil {
		if _, ferr := tx.Run().FinishFailure(ctx, it.runID, finishedAt, execErr.Error()); ferr != nil {
			return fmt.Errorf("finish failure: %w", ferr)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit failure: %w", err)
		}
		slog.WarnContext(ctx, "cronback: backup run failed",
			"runId", it.runID, "jobId", it.spec.JobID, "err", execErr.Error())
		return nil
	}
	if _, err := tx.Run().FinishSuccess(ctx, it.runID, finishedAt,
		res.ArtifactPath, res.ArtifactSize, toStoreFiles(res.Files)); err != nil {
		return fmt.Errorf("finish success: %w", err)
	}
	victims, err := tx.Run().Rotate(ctx, it.spec.JobID, it.spec.RetentionCount)
	if err != nil {
		return fmt.Errorf("rotate: %w", err)
	}
	if len(victims) > 0 { // 删除真实数据须留痕（D-09：system 审计 backup_rotated）
		if err := tx.Audit().Append(ctx, systemAuditEntry(ActionBackupRotated,
			ObjectTypeBackupRun, fmt.Sprintf("%d", it.spec.JobID),
			map[string]any{
				"jobId": it.spec.JobID, "jobName": it.spec.Name,
				"deletedRuns": len(victims), "deletedIds": victimIDs(victims),
			}, finishedAt), finishedAt); err != nil {
			return fmt.Errorf("audit backup_rotated: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit success: %w", err)
	}
	s.cleanupArtifacts(ctx, it.spec.JobID, victims)
	return nil
}

// cleanupArtifacts 事务后产物清理（D-09/A-C4：失败 slog 记录、孤儿留存，
// 不阻塞新执行）。S3 目标按 §4.2.6 可达性收敛：只删除不被任何保留记录引用的对象，
// 仍被引用的对象连同收窄后的 s3-runs 记录保留为孤儿记录（D-27 代际清单重建的
// 输入），不再整代删除。
func (s *Service) cleanupArtifacts(ctx context.Context, jobID int64, victims []storecron.RotateVictim) {
	var s3Victims []int64
	for _, v := range victims {
		if v.ArtifactPath == "" {
			continue
		}
		if strings.HasPrefix(v.ArtifactPath, s3Scheme) {
			s3Victims = append(s3Victims, v.ID)
			continue
		}
		if err := s.exec.RemoveArtifactPath(ctx, v.ArtifactPath, 0); err != nil {
			slog.WarnContext(ctx, "cronback: artifact cleanup deferred (orphan kept)",
				"path", v.ArtifactPath, "err", err)
		}
	}
	if len(s3Victims) == 0 {
		return
	}
	if err := s.deleteS3Unreachable(ctx, jobID, s3Victims); err != nil {
		slog.WarnContext(ctx, "cronback: s3 artifact cleanup deferred (orphan kept)",
			"jobId", jobID, "runIds", s3Victims, "err", err)
	}
}

// RecoverOrphans 启动恢复编排（2.3/D-08）：进程启动时全部 running 必为孤儿
// （执行器随进程消亡）→ 置 failure + system 审计（A-C13 backup_run_interrupted）。
func (s *Service) RecoverOrphans(ctx context.Context) (int64, error) {
	now := s.clock()
	n, err := s.store.Run().MarkOrphanFailed(ctx, now, OrphanRunMessage)
	if err != nil {
		return 0, fmt.Errorf("cronback: mark orphan failed: %w", err)
	}
	if n > 0 {
		s.recordAudit(ctx, systemAuditEntry(ActionBackupRunInterrupted,
			ObjectTypeBackupRun, "all",
			map[string]any{"count": n, "message": OrphanRunMessage}, now))
	}
	return n, nil
}

// systemAuditEntry system 来源审计（调度侧/恢复侧）。
func systemAuditEntry(action, objectType, objectID string, detail any, at time.Time) audit.Entry {
	return audit.Entry{
		ActorName: "system", Category: audit.CategoryChange,
		Action: action, ObjectType: objectType, ObjectID: objectID,
		Detail: detail, Result: audit.ResultSuccess, Source: audit.SourceSystem,
	}
}

// ---- 装配辅助 ----

// jobSpecOf job 定义 → 执行快照（site 项原样；database 项补实例显示名）。
func (s *Service) jobSpecOf(j *storecron.Job) backupx.JobSpec {
	spec := backupx.JobSpec{
		JobID: j.ID, Name: j.Name,
		Target: backupx.TargetSpec{
			Type: j.TargetType, Path: j.TargetConfig.Path,
			Host: j.TargetConfig.Host, User: j.TargetConfig.User, Port: j.TargetConfig.Port,
		},
		RetentionCount: j.RetentionCount,
	}
	ctx := context.Background()
	for _, it := range j.SourceItems {
		ss := backupx.SourceSpec{
			Kind: it.Type, Path: it.Path,
			InstanceID: it.InstanceID, Database: it.Database,
		}
		switch it.Type {
		case storecron.SourceSiteDir:
			ss.Ref = backupx.SourceRef(it.Path)
		case storecron.SourceDatabase:
			name := "#" + strconv.FormatInt(it.InstanceID, 10)
			if s.instArchive != nil {
				if arch, err := s.instArchive.InstanceArchive(ctx, it.InstanceID); err == nil && arch.Found {
					name = arch.InstanceName
					ss.Engine = arch.Engine // v2.0：执行期引擎分流（mysql 族导出流 / mongodb mongodump 归档）
				}
			}
			ss.InstanceName, ss.Ref = name, backupx.DBRef(name, it.Database)
		}
		spec.Sources = append(spec.Sources, ss)
	}
	return spec
}

// toSourceDTOs 源清单值集合 → list 概要形态（契约 {type, ref, engine}，v2.0
// +engine）：site_dir→目录路径；database→「实例名·库名」——实例名经档案 OHS
// 解析（hostPortLabel 显示名）；悬空（已删实例，D-12 弱引用合法态）→
// 「#<id>」前缀如实可辨且 engine=null。D-15：path/instanceId/database 不入
// list 契约（编辑回填一律走 detail）。
func (s *Service) toSourceDTOs(ctx context.Context, items []storecron.SourceItem) []SourceSummaryDTO {
	out := make([]SourceSummaryDTO, 0, len(items))
	for _, it := range items {
		dto := SourceSummaryDTO{Type: it.Type}
		switch it.Type {
		case storecron.SourceSiteDir:
			dto.Ref = backupx.SourceRef(it.Path)
		case storecron.SourceDatabase:
			dto.Ref = backupx.DBRef(s.instanceLabel(ctx, it.InstanceID), it.Database)
			if s.instArchive != nil {
				if arch, err := s.instArchive.InstanceArchive(ctx, it.InstanceID); err == nil && arch.Found {
					dto.Engine = strPtrOf(arch.Engine)
				}
			}
		}
		out = append(out, dto)
	}
	return out
}

// instanceLabel 解析实例显示名（档案 OHS；悬空/异常→#<id>，E1）。
func (s *Service) instanceLabel(ctx context.Context, instanceID int64) string {
	if s.instArchive != nil {
		if arch, err := s.instArchive.InstanceArchive(ctx, instanceID); err == nil && arch.Found {
			return arch.InstanceName
		}
	}
	return "#" + strconv.FormatInt(instanceID, 10)
}

// targetBrief 目标简述（local=路径；rsync=[user@]host:path；s3=桶 @ 服务地址，不含密钥）。
func targetBrief(j storecron.Job) string {
	switch j.TargetType {
	case storecron.TargetLocal:
		return j.TargetConfig.Path
	case storecron.TargetS3:
		return j.TargetConfig.Bucket + " @ " + j.TargetConfig.Endpoint
	default:
		host := j.TargetConfig.Host
		if j.TargetConfig.User != "" {
			host = j.TargetConfig.User + "@" + host
		}
		return host + ":" + j.TargetConfig.Path
	}
}

// makeWork 组装执行快照。s3 目标在入队前解开密钥，避免执行时再读已改过的任务行。
func (s *Service) makeWork(job *storecron.Job, runID int64, now time.Time) (workItem, error) {
	it := workItem{runID: runID, startedAt: now, spec: s.jobSpecOf(job)}
	if job.TargetType != storecron.TargetS3 {
		return it, nil
	}
	secret, err := s.unsealSecret(job.TargetConfig.SecretEnc)
	if err != nil {
		return workItem{}, err
	}
	it.s3 = &s3Snap{
		Endpoint: job.TargetConfig.Endpoint, Bucket: job.TargetConfig.Bucket,
		Region: job.TargetConfig.Region, AccessKey: job.TargetConfig.AccessKey,
		Secret: secret, SecretEnc: job.TargetConfig.SecretEnc,
	}
	return it, nil
}

// toStoreFiles 执行结果清单 → 存储形态。
func toStoreFiles(files []backupx.FileEntry) []storecron.FileEntry {
	out := make([]storecron.FileEntry, 0, len(files))
	for _, f := range files {
		out = append(out, storecron.FileEntry{Name: f.Name, Size: f.Size})
	}
	return out
}

// inFiles 判定 file 是否在产物清单（裸名精确匹配——manifest 名即枚举依据）。
func inFiles(files []storecron.FileEntry, name string) bool {
	for _, f := range files {
		if f.Name == name {
			return true
		}
	}
	return false
}

// briefPtr 可空摘要截断（rune 级）。
func briefPtr(s *string, n int) *string {
	if s == nil {
		return nil
	}
	runes := []rune(*s)
	if len(runes) <= n {
		return s
	}
	brief := string(runes[:n]) + "…"
	return &brief
}

// victimIds 轮转删除 id 清单（审计 detail）。
func victimIDs(victims []storecron.RotateVictim) []int64 {
	ids := make([]int64, 0, len(victims))
	for _, v := range victims {
		ids = append(ids, v.ID)
	}
	return ids
}

// strPtrOf 非空串 → 指针（空串 → nil，detail 可空字段显式 null）。
func strPtrOf(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
