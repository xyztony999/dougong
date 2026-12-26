package serversecurity

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storesec "github.com/dougong/dougong/backend/internal/store/serversecurity"
)

// task.go 承载 security_task 聚合根读接口（task/list、task/detail）、任务
// 创建同事务（写入 pending 任务行 + security_task_created 审计）、后台 worker（逐包
// 执行 → 终态定格 + security_task_finished 审计同事务）与启动恢复 I-04。

// TaskList GET /security/task/list（FR-02）：筛选/分页 + inFlightTaskId。
// 仅读 SQLite 台账，不返回 SEC_002（D-25）。
func (s *Service) TaskList(ctx context.Context, actionFilter, statusFilter, pageRaw, pageSizeRaw string) (*TaskListData, error) {
	var errs []errcode.FieldError
	action := strings.TrimSpace(actionFilter)
	switch action {
	case "", TaskActionFail2banInstall, TaskActionSecurityUpdateInstall:
	default:
		errs = append(errs, fieldErr("action", "action 须为 fail2ban_install 或 security_update_install", "action must be fail2ban_install or security_update_install"))
	}
	status := strings.TrimSpace(statusFilter)
	switch status {
	case "", TaskStatusPending, TaskStatusRunning, TaskStatusSucceeded, TaskStatusFailed:
	default:
		errs = append(errs, fieldErr("status", "status 须为 pending / running / succeeded / failed 之一", "status must be one of pending / running / succeeded / failed"))
	}
	page, pageSize, perr := parsePage(pageRaw, pageSizeRaw)
	if perr != nil {
		return nil, perr
	}
	if len(errs) > 0 {
		return nil, invalidParam(errs...)
	}
	tasks, total, err := s.store.Task().List(ctx, storesec.TaskFilter{
		Action: action, Status: status, Limit: pageSize, Offset: (page - 1) * pageSize,
	})
	if err != nil {
		return nil, fmt.Errorf("security task list: %w", err)
	}
	items := make([]TaskSummary, 0, len(tasks))
	for _, t := range tasks {
		items = append(items, s.taskSummaryOf(t))
	}
	var inFlightID *int64
	if in, ierr := s.store.Task().InFlight(ctx); ierr != nil {
		return nil, fmt.Errorf("security task in-flight: %w", ierr)
	} else if in != nil {
		id := in.ID
		inFlightID = &id
	}
	return &TaskListData{
		Items: items, Total: total, Page: page, PageSize: pageSize,
		InFlightTaskID: inFlightID, GeneratedAt: s.now(),
	}, nil
}

// TaskDetail GET /security/task/detail（FR-02）：逐包结果/输出尾部/失败原因/重启提示。
func (s *Service) TaskDetail(ctx context.Context, taskIDRaw string) (*TaskDetail, error) {
	raw := strings.TrimSpace(taskIDRaw)
	if raw == "" || !isAllDigits(raw) {
		return nil, invalidParam(fieldErr("taskId", "taskId 须为正整数", "taskId must be a positive integer"))
	}
	id, perr := strconv.ParseInt(raw, 10, 64)
	if perr != nil || id <= 0 {
		return nil, invalidParam(fieldErr("taskId", "taskId 须为正整数", "taskId must be a positive integer"))
	}
	t, err := s.store.Task().GetByID(ctx, id)
	if errors.Is(err, storesec.ErrNotFound) {
		return nil, errcode.ErrSecTaskNotFound.WithData(map[string]any{"taskId": id})
	}
	if err != nil {
		return nil, fmt.Errorf("security task detail: %w", err)
	}
	summary := s.taskSummaryOf(t)
	detail := &TaskDetail{
		ID: summary.ID, Action: summary.Action, Status: summary.Status,
		RequestedBy: summary.RequestedBy, PackageCount: summary.PackageCount,
		SucceededCount: summary.SucceededCount, FailedCount: summary.FailedCount,
		RebootRequired: summary.RebootRequired, CreatedAt: summary.CreatedAt,
		StartedAt: summary.StartedAt, FinishedAt: summary.FinishedAt, Error: summary.Error,
		PackageNames: append([]string{}, t.PackageNames...), PackageResults: []TaskPackageResult{},
		OutputTail: t.OutputTail,
	}
	if detail.PackageNames == nil {
		detail.PackageNames = []string{}
	}
	if result, rerr := storesec.ParseResult(t.Result); rerr == nil && result != nil {
		for _, p := range result.Packages {
			detail.PackageResults = append(detail.PackageResults, TaskPackageResult{
				Name: p.Name, CurrentVersion: p.CurrentVersion, TargetVersion: p.TargetVersion,
				Result: p.Result, Error: p.Error,
			})
		}
	}
	return detail, nil
}

// taskSummaryOf 由任务行派生计数与重启提示（未终态 rebootRequired=null）。
func (s *Service) taskSummaryOf(t storesec.Task) TaskSummary {
	item := TaskSummary{
		ID: t.ID, Action: t.Action, Status: t.Status, RequestedBy: t.RequestedBy,
		PackageCount: len(t.PackageNames),
		CreatedAt:    t.CreatedAt.UTC().Format(time.RFC3339),
		StartedAt:    formatTimePtr(t.StartedAt),
		FinishedAt:   formatTimePtr(t.FinishedAt),
		Error:        strPtrOrNil(t.Error),
	}
	inFlight := isInFlightStatus(t.Status)
	// result 解析失败按空处理：基础摘要字段仍照常返回。
	result, _ := storesec.ParseResult(t.Result)
	if result != nil {
		for _, p := range result.Packages {
			switch p.Result {
			case storesec.PackageResultSucceeded:
				item.SucceededCount++
			case storesec.PackageResultFailed:
				item.FailedCount++
			}
		}
		if !inFlight {
			reboot := result.RebootRequired
			item.RebootRequired = &reboot
		}
	} else if !inFlight {
		reboot := false
		item.RebootRequired = &reboot
	}
	return item
}

func isInFlightStatus(status string) bool {
	return status == storesec.StatusPending || status == storesec.StatusRunning
}

// createTask 在单事务内完成：在途互斥判定 → 写入 pending 任务行 → security_task_created
// 审计 → 提交 → 派发 worker（I-01/I-02）。互斥冲突返回 SEC_041（data.taskId）。
func (s *Service) createTask(ctx context.Context, actor *authsvc.Identity, action string, names []string) (int64, error) {
	if s.store == nil {
		return 0, fmt.Errorf("security task store not wired")
	}
	now := s.clock().UTC()
	tx, err := s.store.BeginTx()
	if err != nil {
		return 0, fmt.Errorf("security task begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	inflight, ierr := tx.Task().InFlight(ctx)
	if ierr != nil {
		return 0, fmt.Errorf("security task inflight check: %w", ierr)
	}
	if inflight != nil {
		return 0, errcode.ErrSecTaskInFlight.WithData(map[string]any{"taskId": inflight.ID})
	}
	task := storesec.Task{
		Action: action, Status: storesec.StatusPending, PackageNames: names,
		RequestedBy: actorName(actor), CreatedAt: now, UpdatedAt: now,
	}
	id, cerr := tx.Task().Create(ctx, task)
	if cerr != nil {
		if errors.Is(cerr, storesec.ErrStateConflict) {
			d := map[string]any{}
			// 在途查询失败不阻断互斥错误返回：data.taskId 仅作提示。
			if cur, _ := s.store.Task().InFlight(ctx); cur != nil {
				d["taskId"] = cur.ID
			}
			return 0, errcode.ErrSecTaskInFlight.WithData(d)
		}
		return 0, fmt.Errorf("security task create: %w", cerr)
	}
	detail := map[string]any{
		"taskId": id, "action": action, "packageNames": names, "packageCount": len(names),
	}
	entry := auditEntryOf(actor, "system", AuditActionSecurityTaskCreated, ObjectTypeSecurityTask,
		strconv.FormatInt(id, 10), detail, audit.ResultSuccess)
	if aerr := tx.Audit().Append(ctx, entry, now); aerr != nil {
		return 0, fmt.Errorf("security task create audit: %w", aerr)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("security task create commit: %w", err)
	}
	s.dispatchTask(id)
	return id, nil
}

// taskExecSpec 是 worker 终态定格载荷。
type taskExecSpec struct {
	status         string
	packages       []storesec.PackageResult
	succeeded      int
	failed         int
	rebootRequired bool
	rebootNote     *string
	errorText      string
	errorCode      string
}

// dispatchTask 创建即触发有限时后台任务：worker 上下文独立于请求并受
// installTimeout 约束（超时即退出），panic 隔离并尽力终态化为 failed（G-06）。
func (s *Service) dispatchTask(taskID int64) {
	run := func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("security: task worker panic", "task", taskID, "panic", r)
				s.recoverPanickedTask(taskID)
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

// runTask 单任务执行链：pending→running → 调系统包通道 → 终态定格 + 审计同事务。
func (s *Service) runTask(taskID int64) {
	ctx, cancel := context.WithTimeout(context.Background(), s.installTimeout)
	defer cancel()
	task, err := s.store.Task().GetByID(ctx, taskID)
	if err != nil {
		slog.Error("security: worker load task", "task", taskID, "err", err)
		return
	}
	if task.Status != storesec.StatusPending {
		return
	}
	if err := s.store.Task().MarkRunning(ctx, taskID, s.clock().UTC()); err != nil {
		if !errors.Is(err, storesec.ErrStateConflict) {
			slog.Error("security: worker mark running", "task", taskID, "err", err)
		}
		return
	}
	ring := newOutputRing(TaskOutputTailLines, TaskOutputTailMaxBytes)
	spec := s.executeTask(ctx, task, ring)
	if err := s.finishTask(task, spec, ring.String()); err != nil {
		slog.Error("security: worker finish task", "task", taskID, "err", err)
	}
}

// executeTask 调系统包通道执行并组装终态载荷。
func (s *Service) executeTask(ctx context.Context, task storesec.Task, ring *outputRing) taskExecSpec {
	prefix, code := taskFailurePrefix(task.Action)
	failAll := func(reason string) taskExecSpec {
		msg := sanitizeText(reason, 200)
		pkgs := make([]storesec.PackageResult, 0, len(task.PackageNames))
		for _, name := range task.PackageNames {
			e := msg
			pkgs = append(pkgs, storesec.PackageResult{Name: name, Result: storesec.PackageResultFailed, Error: &e})
		}
		return taskExecSpec{
			status: storesec.StatusFailed, packages: pkgs, failed: len(pkgs),
			errorCode: code, errorText: formatTaskError(code, prefix, reason),
		}
	}
	ch := s.pkg.DetectSystemChannel()
	if !ch.Available {
		return failAll(ch.Reason)
	}
	res, err := s.pkg.InstallSystemPackages(ctx, task.PackageNames, func(chunk string) {
		ring.append(chunk)
	})
	if ring.Len() == 0 && strings.TrimSpace(res.OutputTail) != "" {
		ring.append(res.OutputTail)
	}
	byName := make(map[string]SystemPackageResult, len(res.Packages))
	for _, p := range res.Packages {
		byName[p.Name] = p
	}
	packages := make([]storesec.PackageResult, 0, len(task.PackageNames))
	for _, name := range task.PackageNames {
		p, ok := byName[name]
		if !ok {
			if err != nil {
				e := sanitizeText(err.Error(), 200)
				packages = append(packages, storesec.PackageResult{Name: name, Result: storesec.PackageResultFailed, Error: &e})
			} else {
				packages = append(packages, storesec.PackageResult{Name: name, Result: storesec.PackageResultSucceeded})
			}
			continue
		}
		item := storesec.PackageResult{
			Name: name, CurrentVersion: nilStr(p.CurrentVersion), TargetVersion: nilStr(p.TargetVersion),
			Result: normalizePackageResult(p.Result),
		}
		if item.Result == "" {
			if err != nil {
				item.Result = storesec.PackageResultFailed
			} else {
				item.Result = storesec.PackageResultSucceeded
			}
		}
		if s := sanitizeText(p.Error, 200); s != "" {
			e := s
			item.Error = &e
		}
		packages = append(packages, item)
	}
	spec := taskExecSpec{packages: packages}
	firstErr := ""
	for _, p := range packages {
		switch p.Result {
		case storesec.PackageResultFailed:
			spec.failed++
			if firstErr == "" && p.Error != nil {
				firstErr = *p.Error
			}
		case storesec.PackageResultSucceeded:
			spec.succeeded++
		}
	}
	if err != nil || spec.failed > 0 {
		spec.status = storesec.StatusFailed
		spec.errorCode = code
		reason := firstErr
		if reason == "" && err != nil {
			reason = sanitizeText(err.Error(), 200)
		}
		if reason == "" && spec.failed > 0 {
			reason = "包管理器返回失败，请查看输出或重试"
		}
		spec.errorText = formatTaskError(code, prefix, reason)
	} else {
		spec.status = storesec.StatusSucceeded
	}
	// 重启需求判定（仅安全更新安装任务终态；绝不自动重启，I-28）。
	if task.Action == TaskActionSecurityUpdateInstall {
		required, note := s.detectRebootRequired(ctx)
		spec.rebootRequired = required
		spec.rebootNote = note
	}
	return spec
}

// taskFailurePrefix 返回任务动作对应的错误码与固定中文消息（D-04）。
func taskFailurePrefix(action string) (prefix, code string) {
	if action == TaskActionFail2banInstall {
		return "fail2ban 安装失败", "SEC_043"
	}
	return "安全更新安装失败", "SEC_044"
}

// formatTaskError 组装 task.error 文本：`SEC_043/044: 固定消息[: reason]`（≤512 字节，脱敏）。
func formatTaskError(code, prefix, reason string) string {
	base := code + ": " + prefix
	if r := sanitizeText(reason, 200); r != "" {
		base += ": " + r
	}
	return truncateUTF8Bytes(base, 512)
}

func nilStr(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	v := s
	return &v
}

func normalizePackageResult(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case storesec.PackageResultSucceeded:
		return storesec.PackageResultSucceeded
	case storesec.PackageResultFailed:
		return storesec.PackageResultFailed
	case storesec.PackageResultSkipped:
		return storesec.PackageResultSkipped
	}
	return ""
}

// detectRebootRequired 判定是否需要重启（尽力而为）：
// Debian/Ubuntu 检查 /var/run/reboot-required 存在；RHEL 系执行
// `dnf needs-restarting -r`（退出码 1 表示需要重启）；工具缺失/命令失败 →
// false + rebootNote 说明。绝不自动重启。
func (s *Service) detectRebootRequired(ctx context.Context) (bool, *string) {
	if _, err := s.fs.Stat("/var/run/reboot-required"); err == nil {
		return true, nil
	} else if !errIsNotExist(err) {
		note := "无法检查 /var/run/reboot-required：" + sanitizeText(err.Error(), 120)
		return false, &note
	}
	if s.pkg == nil {
		return false, nil
	}
	ch := s.pkg.DetectSystemChannel()
	if !ch.Available || (ch.Family != PackageManagerDnf && ch.Family != PackageManagerYum) {
		return false, nil
	}
	out, err := s.runCmd(ctx, 0, map[string]string{"LC_ALL": "C"}, ch.Family, "needs-restarting", "-r")
	if err == nil {
		return false, nil
	}
	if code, ok := exitCodeOfErr(err); ok && code == 1 {
		return true, nil
	}
	note := "无法通过 needs-restarting 判断是否需要重启：" + firstLineOf(out, err.Error(), 120)
	return false, &note
}

// exitCodeOfErr 从命令错误提取退出码（*exec.ExitError 或测试替身实现 ExitCode()）。
func exitCodeOfErr(err error) (int, bool) {
	var coder interface{ ExitCode() int }
	if errors.As(err, &coder) {
		return coder.ExitCode(), true
	}
	return 0, false
}

// finishTask 终态定格与 security_task_finished 审计同事务（I-03）。
func (s *Service) finishTask(task storesec.Task, spec taskExecSpec, outputTail string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	now := s.clock().UTC()
	if spec.status == "" {
		spec.status = storesec.StatusFailed
	}
	packages := spec.packages
	if packages == nil {
		packages = []storesec.PackageResult{}
	}
	resultJSON, err := storesec.MarshalResult(storesec.TaskResult{
		Packages: packages, SucceededCount: spec.succeeded, FailedCount: spec.failed,
		RebootRequired: spec.rebootRequired, RebootNote: spec.rebootNote,
	})
	if err != nil {
		return fmt.Errorf("security task marshal result: %w", err)
	}
	outputTail = truncateUTF8Bytes(outputTail, TaskOutputTailMaxBytes)
	spec.errorText = truncateUTF8Bytes(spec.errorText, 512)
	tx, err := s.store.BeginTx()
	if err != nil {
		return fmt.Errorf("security task finish tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := tx.Task().Finish(ctx, task.ID, storesec.FinishPayload{
		Status: spec.status, Result: resultJSON, Error: spec.errorText,
		OutputTail: outputTail, FinishedAt: now,
	}); err != nil {
		return fmt.Errorf("security task finish: %w", err)
	}
	detail := map[string]any{
		"taskId": task.ID, "action": task.Action, "status": spec.status,
		"packageCount": len(task.PackageNames), "succeededCount": spec.succeeded,
		"failedCount": spec.failed, "rebootRequired": spec.rebootRequired,
	}
	if spec.errorCode != "" {
		detail["errorCode"] = spec.errorCode
	}
	result := audit.ResultSuccess
	if spec.status != storesec.StatusSucceeded {
		result = audit.ResultFailure
	}
	entry := audit.Entry{
		ActorName: actorNameFromString(task.RequestedBy), Category: audit.CategoryChange,
		Action: AuditActionSecurityTaskFinished, ObjectType: ObjectTypeSecurityTask,
		ObjectID: strconv.FormatInt(task.ID, 10), Detail: detail, Result: result,
		Source: audit.SourceWeb,
	}
	if err := tx.Audit().Append(ctx, entry, now); err != nil {
		return fmt.Errorf("security task finish audit: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("security task finish commit: %w", err)
	}
	return nil
}

// recoverPanickedTask worker panic 隔离：尽力把任务终态化为 failed。
func (s *Service) recoverPanickedTask(taskID int64) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	task, err := s.store.Task().GetByID(ctx, taskID)
	if err != nil || !isInFlightStatus(task.Status) {
		return
	}
	if task.Status == storesec.StatusPending {
		if merr := s.store.Task().MarkRunning(ctx, taskID, s.clock().UTC()); merr != nil {
			return
		}
	}
	prefix, code := taskFailurePrefix(task.Action)
	msg := "任务执行中断，请重试；如仍失败请查看面板日志"
	pkgs := make([]storesec.PackageResult, 0, len(task.PackageNames))
	for _, name := range task.PackageNames {
		e := msg
		pkgs = append(pkgs, storesec.PackageResult{Name: name, Result: storesec.PackageResultFailed, Error: &e})
	}
	spec := taskExecSpec{
		status: storesec.StatusFailed, packages: pkgs, failed: len(pkgs),
		errorCode: code, errorText: formatTaskError(code, prefix, msg),
	}
	if err := s.finishTask(task, spec, ""); err != nil {
		slog.Error("security: recover panicked task finish", "task", taskID, "err", err)
	}
}

// RecoverInFlight 启动恢复（I-04）：扫描 pending/running → failed（error=「面板重启中断」）
// 并在同事务写 security_task_finished 审计（failure）；不自动重试。
func (s *Service) RecoverInFlight(ctx context.Context) (int, error) {
	if s.store == nil {
		return 0, nil
	}
	tasks, err := s.store.Task().ListPendingOrRunning(ctx)
	if err != nil {
		return 0, fmt.Errorf("security: list in-flight tasks: %w", err)
	}
	recovered := 0
	for _, t := range tasks {
		now := s.clock().UTC()
		tx, terr := s.store.BeginTx()
		if terr != nil {
			return recovered, fmt.Errorf("security: recover tx: %w", terr)
		}
		rerr := tx.Task().RecoverOne(ctx, t.ID, now, ErrTextInterrupted)
		if errors.Is(rerr, storesec.ErrStateConflict) {
			_ = tx.Rollback()
			continue
		}
		if rerr != nil {
			_ = tx.Rollback()
			return recovered, fmt.Errorf("security: recover task %d: %w", t.ID, rerr)
		}
		detail := map[string]any{
			"taskId": t.ID, "action": t.Action, "status": storesec.StatusFailed,
			"packageCount": len(t.PackageNames), "succeededCount": 0, "failedCount": 0,
			"rebootRequired": false, "errorCode": "interrupted",
		}
		entry := audit.Entry{
			ActorName: actorNameFromString(t.RequestedBy), Category: audit.CategoryChange,
			Action: AuditActionSecurityTaskFinished, ObjectType: ObjectTypeSecurityTask,
			ObjectID: strconv.FormatInt(t.ID, 10), Detail: detail,
			Result: audit.ResultFailure, Source: audit.SourceWeb,
		}
		if aerr := tx.Audit().Append(ctx, entry, now); aerr != nil {
			_ = tx.Rollback()
			return recovered, fmt.Errorf("security: recover audit %d: %w", t.ID, aerr)
		}
		if cerr := tx.Commit(); cerr != nil {
			return recovered, fmt.Errorf("security: recover commit %d: %w", t.ID, cerr)
		}
		recovered++
	}
	return recovered, nil
}

func actorNameFromString(name string) string {
	if strings.TrimSpace(name) == "" {
		return "system"
	}
	return name
}

// outputRing 是任务输出尾部内存采集（≤maxLines 行且 ≤maxBytes 字节，保留尾部；
// 逐行清理控制字符，脱敏后排入）。
type outputRing struct {
	lines    []string
	maxLines int
	maxBytes int
}

func newOutputRing(maxLines, maxBytes int) *outputRing {
	if maxLines <= 0 {
		maxLines = TaskOutputTailLines
	}
	if maxBytes <= 0 {
		maxBytes = TaskOutputTailMaxBytes
	}
	return &outputRing{lines: []string{}, maxLines: maxLines, maxBytes: maxBytes}
}

func (r *outputRing) append(chunk string) {
	if strings.TrimSpace(chunk) == "" {
		return
	}
	for _, raw := range strings.Split(strings.ReplaceAll(chunk, "\r\n", "\n"), "\n") {
		line := sanitizeText(raw, 4096)
		if line == "" {
			continue
		}
		r.lines = append(r.lines, line)
	}
	if len(r.lines) > r.maxLines {
		r.lines = append([]string{}, r.lines[len(r.lines)-r.maxLines:]...)
	}
	for len(r.lines) > 1 && len(strings.Join(r.lines, "\n")) > r.maxBytes {
		r.lines = r.lines[1:]
	}
	if len(r.lines) == 1 && len(r.lines[0]) > r.maxBytes {
		// 保留最后 maxBytes 字节并回退到 UTF-8 合法边界。
		r.lines[0] = tailUTF8Bytes(r.lines[0], r.maxBytes)
	}
}

func (r *outputRing) Len() int       { return len(r.lines) }
func (r *outputRing) String() string { return strings.Join(r.lines, "\n") }

// tailUTF8Bytes 取字符串末尾不超过 max 字节且保持 UTF-8 合法。
func tailUTF8Bytes(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	start := len(s) - max
	for start < len(s) && (s[start]&0xC0) == 0x80 {
		start++
	}
	return s[start:]
}
