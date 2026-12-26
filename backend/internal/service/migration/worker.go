package migration

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/service/audit"
	storemig "github.com/dougong/dougong/backend/internal/store/migration"
)

// worker.go 是异步任务执行框架（D-04 / I-03 / I-07）：
//   - 创建即触发有限时 goroutine（spawn 可注入同步执行供 CLI / 测试使用）；
//   - running 条件更新（pending→running，防重复执行）；
//   - 各 action 执行链返回 finishSpec；
//   - 终态定格（item_results/snapshot/manifest/error/output_tail）与 finished 审计同事务；
//   - panic 隔离：单任务 panic 记日志并尽力终态化为 failed（不击穿进程）。

// finishSpec 是 worker 终态定格载荷。
type finishSpec struct {
	status         string
	results        []storemig.ItemResult
	snapshot       *storemig.Snapshot
	manifest       *storemig.CleanupManifest
	failedStage    string
	errorText      string
	errorCode      string
	autoRolledBack bool
}

// outputRing 是任务输出尾部内存采集（≤ OutputTailLines 行；单任务单 worker 串行写）。
type outputRing struct {
	lines []string
}

func newOutputRing() *outputRing { return &outputRing{lines: []string{}} }

func (r *outputRing) append(s string) {
	if s == "" {
		return
	}
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		r.lines = append(r.lines, sanitizeLine(l))
	}
	if len(r.lines) > OutputTailLines {
		r.lines = append([]string(nil), r.lines[len(r.lines)-OutputTailLines:]...)
	}
}

func (r *outputRing) String() string { return strings.Join(r.lines, "\n") }

// dispatchWorker 创建即触发任务执行（ctx 独立于请求；任务总超时由 TaskTimeout 约束）。
func (s *Service) dispatchWorker(taskID int64) {
	run := func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("migration: worker panic", "task", taskID, "panic", r)
				s.recoverPanickedWorker(taskID, r)
			}
		}()
		s.runTask(taskID)
	}
	if s.spawn != nil {
		s.spawn(run)
		return
	}
	go run()
}

// RunTaskSync 同步执行任务至终态（CLI 写命令 / 测试使用；与异步共用同一执行链）。
func (s *Service) RunTaskSync(ctx context.Context, taskID int64) {
	_ = ctx
	defer func() {
		if r := recover(); r != nil {
			slog.Error("migration: worker panic (sync)", "task", taskID, "panic", r)
			s.recoverPanickedWorker(taskID, r)
		}
	}()
	s.runTask(taskID)
}

// runTask 单任务执行链。
func (s *Service) runTask(taskID int64) {
	baseCtx := context.Background()
	ctx, cancel := context.WithTimeout(baseCtx, s.taskTimeout)
	defer cancel()
	task, err := s.store.Task().GetByID(ctx, taskID)
	if err != nil {
		slog.Error("migration: worker load task", "task", taskID, "err", err)
		return
	}
	if task.Status != StatusPending {
		return // 已被恢复流程终态化 / 重复触发：不执行
	}
	if err := s.store.Task().MarkRunning(ctx, taskID, s.nowUTC()); err != nil {
		if !errors.Is(err, storemig.ErrStateConflict) {
			slog.Error("migration: worker mark running", "task", taskID, "err", err)
		}
		return
	}
	pin := s.loadPin(taskID)
	ring := newOutputRing()
	var spec finishSpec
	switch task.Action {
	case ActionApply:
		spec = s.runApplyWorker(ctx, task, pin, ring)
	case ActionRollback:
		spec = s.runRollbackWorker(ctx, task, ring)
	case ActionSwitchStandard:
		spec = s.runSwitchWorker(ctx, task, pin, ring)
	case ActionSwitchStandardRollback:
		spec = s.runSwitchRollbackWorker(ctx, task, pin, ring)
	case ActionCleanup:
		spec = s.runCleanupWorker(ctx, task, ring)
	case ActionCleanupRestore:
		spec = s.runCleanupRestoreWorker(ctx, task, ring)
	default:
		spec = finishSpec{status: StatusFailed, errorText: "未知任务动作: " + task.Action}
	}
	if spec.status == "" {
		spec.status = StatusFailed
	}
	if err := s.finishTask(ctx, task, spec, ring.String()); err != nil {
		slog.Error("migration: worker finish task", "task", taskID, "err", err)
	}
}

// finishTask 终态定格与 finished 审计同事务（I-03；succeeded/partial/failed 均记）。
func (s *Service) finishTask(ctx context.Context, task storemig.Task, spec finishSpec, outputTail string) error {
	now := s.nowUTC()
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("migration: finish tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := tx.Task().Finish(ctx, task.ID, storemig.FinishPayload{
		Status:          spec.status,
		ItemResults:     spec.results,
		Snapshot:        spec.snapshot,
		CleanupManifest: spec.manifest,
		FailedStage:     spec.failedStage,
		Error:           spec.errorText,
		OutputTail:      sanitizeOutput(outputTail),
		FinishedAt:      now,
	}); err != nil {
		return fmt.Errorf("migration: finish task update: %w", err)
	}
	taskWithResults := task
	taskWithResults.ItemResults = spec.results
	result := audit.ResultSuccess
	if spec.status != StatusSucceeded {
		result = audit.ResultFailure
	}
	source := task.Source
	if source != SourceWeb && source != SourceCLI {
		source = SourceWeb
	}
	entry := audit.Entry{
		ActorName:  task.RequestedBy,
		Category:   audit.CategoryChange,
		Action:     finishedAuditAction(task.Action),
		ObjectType: audit.ObjectTypeMigrationTask,
		ObjectID:   strconv.FormatInt(task.ID, 10),
		Detail:     finishedAuditDetail(taskWithResults, spec.status, spec.failedStage, spec.autoRolledBack, spec.errorCode),
		Result:     result,
		Source:     source,
	}
	if err := tx.Audit().Append(ctx, entry, now); err != nil {
		return fmt.Errorf("migration: finish audit: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("migration: finish commit: %w", err)
	}
	return nil
}

// recoverPanickedWorker 任务 panic 后尽力终态化 failed（不泄漏互斥占用）。
func (s *Service) recoverPanickedWorker(taskID int64, panicVal any) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	task, err := s.store.Task().GetByID(ctx, taskID)
	if err != nil || (task.Status != StatusPending && task.Status != StatusRunning) {
		return
	}
	spec := finishSpec{
		status:      StatusFailed,
		errorText:   taskErrorText(nil, fmt.Sprintf("任务执行异常: %v", panicVal)),
		failedStage: "panic",
	}
	if err := s.finishTask(ctx, task, spec, ""); err != nil {
		slog.Error("migration: recover panicked worker finish", "task", taskID, "err", err)
	}
}

// ---- worker 通用辅助 ----

func itemResult(itemID, category, kind *string, name, result string, reason, providerRef *string) storemig.ItemResult {
	return storemig.ItemResult{
		ItemID:      copyStrPtr(itemID),
		Category:    copyStrPtr(category),
		Kind:        copyStrPtr(kind),
		Name:        name,
		Result:      result,
		Reason:      copyStrPtr(reason),
		ProviderRef: copyStrPtr(providerRef),
	}
}

func stepResult(step, title, result string, reason *string) storemig.ItemResult {
	s := step
	k := "step"
	return storemig.ItemResult{
		Step:   &s,
		Kind:   &k,
		Name:   title,
		Result: result,
		Reason: copyStrPtr(reason),
	}
}

// summarizeResults 计算逐项结果计数并给出通用终态：
// 全部 succeeded/skipped → succeeded；无成功且无跳过 → failed；否则 partial。
func summarizeResults(results []storemig.ItemResult, useRollback bool) (status string, succ, fail, skip, manual int) {
	for _, r := range results {
		res := r.Result
		if useRollback {
			res = derefStr(r.RollbackResult)
		}
		switch res {
		case ResultSucceeded:
			succ++
		case ResultFailed:
			fail++
		case ResultSkipped:
			skip++
		case ResultManual:
			manual++
		}
	}
	total := len(results)
	switch {
	case total > 0 && succ+skip == total && fail == 0 && manual == 0:
		status = StatusSucceeded
	case fail+manual == total && total > 0:
		status = StatusFailed
	case succ == 0 && skip == 0 && manual > 0:
		status = StatusFailed
	default:
		status = StatusPartial
	}
	return status, succ, fail, skip, manual
}

func firstFailureReason(results []storemig.ItemResult, useRollback bool) string {
	for _, r := range results {
		res := r.Result
		if useRollback {
			res = derefStr(r.RollbackResult)
		}
		if (res == ResultFailed || res == ResultManual) && r.Reason != nil && *r.Reason != "" {
			return *r.Reason
		}
	}
	return ""
}

func derefInt(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func copyBoolPtr(p *bool) *bool {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

// providerErrorsAsManual 判断错误是否标记需人工（ErrManualRequired）。
func providerErrorsAsManual(err error) bool {
	return errors.Is(err, ErrManualRequired)
}
