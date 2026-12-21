package cronback

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// RestoreRepo 是 restore_run 仓储（api-cron-backup.md v2.4 §4.4.5 RestoreRunRepository；
// SQL 清单 #12~#18）。append + 终态一次转移（I-14：仅 running 可转移）；running
// 期间仅更新 sources 列承载逐源进度（SQL #13）；快照状态更新对非 running 记录
// 生效（SQL #16）。
type RestoreRepo struct {
	x Executor
}

const restoreColumns = `id, run_id, job_id, job_name, rollback_of, status, requested_by,
	sources, error_message, started_at, finished_at`

// Create 插入 running 还原记录（SQL #12）。idx_restore_running 部分唯一索引冲突
// （I-13 并发提交后到者）返回 ErrRestoreMutex。
func (r *RestoreRepo) Create(ctx context.Context, run RestoreRun, startedAt time.Time) (int64, error) {
	sourcesJSON, err := marshalRestoreSources(run.Sources)
	if err != nil {
		return 0, err
	}
	var rollbackOf any
	if run.RollbackOf != nil {
		rollbackOf = *run.RollbackOf
	}
	res, err := r.x.ExecContext(ctx,
		`INSERT INTO restore_run (run_id, job_id, job_name, rollback_of, status, requested_by, sources, started_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		run.RunID, run.JobID, run.JobName, rollbackOf, RestoreStatusRunning,
		run.RequestedBy, sourcesJSON, formatTime(startedAt))
	if err != nil {
		if isConstraintErr(err) {
			return 0, ErrRestoreMutex
		}
		return 0, fmt.Errorf("cronback: create restore run: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("cronback: create restore run last id: %w", err)
	}
	return id, nil
}

// UpdateProgress 逐源进度写入（SQL #13；仅 running 记录可更新）。返回受影响行数。
func (r *RestoreRepo) UpdateProgress(ctx context.Context, id int64, sources []RestoreSource) (int64, error) {
	sourcesJSON, err := marshalRestoreSources(sources)
	if err != nil {
		return 0, err
	}
	res, err := r.x.ExecContext(ctx,
		`UPDATE restore_run SET sources = ? WHERE id = ? AND status = ?`,
		sourcesJSON, id, RestoreStatusRunning)
	if err != nil {
		return 0, fmt.Errorf("cronback: update restore progress %d: %w", id, err)
	}
	return rowsOf(res, id)
}

// Finish 终态一次性转移（SQL #14；I-14：仅 running 可转移；终态回写与审计同事务由
// 调用方保证）。errorMessage 为 nil 时写 NULL。返回受影响行数。
func (r *RestoreRepo) Finish(ctx context.Context, id int64, status string, sources []RestoreSource,
	errorMessage *string, finishedAt time.Time) (int64, error) {
	sourcesJSON, err := marshalRestoreSources(sources)
	if err != nil {
		return 0, err
	}
	var msg any
	if errorMessage != nil {
		msg = *errorMessage
	}
	res, err := r.x.ExecContext(ctx,
		`UPDATE restore_run SET status = ?, sources = ?, error_message = ?, finished_at = ?
		 WHERE id = ? AND status = ?`,
		status, sourcesJSON, msg, formatTime(finishedAt), id, RestoreStatusRunning)
	if err != nil {
		return 0, fmt.Errorf("cronback: finish restore run %d: %w", id, err)
	}
	return rowsOf(res, id)
}

// UpdateSnapshots 快照状态更新（SQL #16：手动删除置 deleted / 到期清理置 expired；
// 仅非 running 记录）。返回受影响行数。
func (r *RestoreRepo) UpdateSnapshots(ctx context.Context, id int64, sources []RestoreSource) (int64, error) {
	sourcesJSON, err := marshalRestoreSources(sources)
	if err != nil {
		return 0, err
	}
	res, err := r.x.ExecContext(ctx,
		`UPDATE restore_run SET sources = ? WHERE id = ? AND status <> ?`,
		sourcesJSON, id, RestoreStatusRunning)
	if err != nil {
		return 0, fmt.Errorf("cronback: update restore snapshots %d: %w", id, err)
	}
	return rowsOf(res, id)
}

// GetByID 按 id 取还原记录；不存在返回 nil, nil（CB_010 由 service 判定）。
func (r *RestoreRepo) GetByID(ctx context.Context, id int64) (*RestoreRun, error) {
	row := r.x.QueryRowContext(ctx,
		`SELECT `+restoreColumns+` FROM restore_run WHERE id = ?`, id)
	run, err := scanRestoreRun(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return run, nil
}

// ListRunning 取全部 running 记录（启动恢复与互斥判据）。
func (r *RestoreRepo) ListRunning(ctx context.Context) ([]RestoreRun, error) {
	rows, err := r.x.QueryContext(ctx,
		`SELECT `+restoreColumns+` FROM restore_run WHERE status = ? ORDER BY id`, RestoreStatusRunning)
	if err != nil {
		return nil, fmt.Errorf("cronback: list running restores: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []RestoreRun
	for rows.Next() {
		run, err := scanRestoreRun(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *run)
	}
	return out, rows.Err()
}

// CountByRun 以某执行记录为来源的还原记录数（SQL #18，backup-run/detail 的
// restoreCount 读时派生）。
func (r *RestoreRepo) CountByRun(ctx context.Context, runID int64) (int64, error) {
	var n int64
	if err := r.x.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM restore_run WHERE run_id = ?`, runID).Scan(&n); err != nil {
		return 0, fmt.Errorf("cronback: count restores of run %d: %w", runID, err)
	}
	return n, nil
}

// Search 条件分页检索（SQL #15：job_id?/run_id?/status?/rollback_of IS NOT NULL?/
// 时间窗，id 倒序）。动态 WHERE 为静态条件串拼接 + ? 参数数组（G-02）。
func (r *RestoreRepo) Search(ctx context.Context, f RestoreFilter, offset, limit int) ([]RestoreRun, int64, error) {
	where, args := restoreWhere(f)
	var total int64
	if err := r.x.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM restore_run`+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("cronback: count restore runs: %w", err)
	}
	rows, err := r.x.QueryContext(ctx,
		`SELECT `+restoreColumns+` FROM restore_run`+where+` ORDER BY id DESC LIMIT ? OFFSET ?`,
		append(append([]any{}, args...), limit, offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("cronback: search restore runs: %w", err)
	}
	defer func() { _ = rows.Close() }()
	runs := make([]RestoreRun, 0, limit)
	for rows.Next() {
		run, err := scanRestoreRun(rows)
		if err != nil {
			return nil, 0, err
		}
		runs = append(runs, *run)
	}
	return runs, total, rows.Err()
}

// MarkOrphanFailed 启动恢复（SQL #17）：进程启动时把全部 running 还原记录置
// failure（面板重启中断）。返回被转移的记录（其 sources 内含暂存/旧目录定位，供
// 调用方善后与同事务审计）。
func (r *RestoreRepo) MarkOrphanFailed(ctx context.Context, now time.Time, reason string) ([]RestoreRun, error) {
	orphans, err := r.ListRunning(ctx)
	if err != nil {
		return nil, err
	}
	if len(orphans) == 0 {
		return nil, nil
	}
	sourcesJSONs := make([]any, 0, len(orphans))
	ids := make([]any, 0, len(orphans))
	for i := range orphans {
		for j := range orphans[i].Sources {
			if orphans[i].Sources[j].Status == RestoreItemPending || orphans[i].Sources[j].Status == RestoreItemRunning {
				orphans[i].Sources[j].Status = RestoreItemFailure
			}
		}
		b, err := marshalRestoreSources(orphans[i].Sources)
		if err != nil {
			return nil, err
		}
		orphans[i].Status = RestoreStatusFailure
		orphans[i].FinishedAt = &now
		sourcesJSONs = append(sourcesJSONs, b)
		ids = append(ids, orphans[i].ID)
	}
	// 逐行回写（行数=启动时孤儿数，个位数）；条件带 status='running' 防与在途转移竞态。
	for i, id := range ids {
		if _, err := r.x.ExecContext(ctx,
			`UPDATE restore_run SET status = ?, sources = ?, error_message = ?, finished_at = ?
			 WHERE id = ? AND status = ?`,
			RestoreStatusFailure, sourcesJSONs[i], reason, formatTime(now), id, RestoreStatusRunning); err != nil {
			return nil, fmt.Errorf("cronback: mark orphan restore %v failed: %w", id, err)
		}
	}
	return orphans, nil
}

func restoreWhere(f RestoreFilter) (string, []any) {
	conds := make([]string, 0, 6)
	args := make([]any, 0, 6)
	if f.JobID != nil {
		conds = append(conds, "job_id = ?")
		args = append(args, *f.JobID)
	}
	if f.RunID != nil {
		conds = append(conds, "run_id = ?")
		args = append(args, *f.RunID)
	}
	if f.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, f.Status)
	}
	if f.RollbackOnly {
		conds = append(conds, "rollback_of IS NOT NULL")
	}
	if f.From != nil {
		conds = append(conds, "started_at >= ?")
		args = append(args, formatTime(*f.From))
	}
	if f.To != nil {
		conds = append(conds, "started_at <= ?")
		args = append(args, formatTime(*f.To))
	}
	if len(conds) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

// rollbackOfPtr 扫描可空的 rollback_of 整数列（NULL → nil）。
func rollbackOfPtr(src any) *int64 {
	switch v := src.(type) {
	case int64:
		n := v
		return &n
	case int:
		n := int64(v)
		return &n
	case []byte:
		var n int64
		if _, err := fmt.Sscanf(string(v), "%d", &n); err == nil {
			return &n
		}
	}
	return nil
}

func marshalRestoreSources(items []RestoreSource) (string, error) {
	if items == nil {
		items = []RestoreSource{}
	}
	b, err := json.Marshal(items)
	if err != nil {
		return "", fmt.Errorf("cronback: marshal restore sources: %w", err)
	}
	return string(b), nil
}

func unmarshalRestoreSources(raw string) ([]RestoreSource, error) {
	var items []RestoreSource
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return nil, fmt.Errorf("cronback: unmarshal restore sources: %w", err)
	}
	return items, nil
}

// scanRestoreRun 逐列扫描 restore_run 行并反序列化 sources JSON。
func scanRestoreRun(row scanner) (*RestoreRun, error) {
	var (
		run          RestoreRun
		sourcesRaw   string
		startedRaw   string
		finishedRaw  any
		rollbackOf   any
		errorMessage any
	)
	if err := row.Scan(&run.ID, &run.RunID, &run.JobID, &run.JobName, &rollbackOf, &run.Status,
		&run.RequestedBy, &sourcesRaw, &errorMessage, &startedRaw, &finishedRaw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		return nil, fmt.Errorf("cronback: scan restore run: %w", err)
	}
	startedAt, err := time.Parse(time.RFC3339, startedRaw)
	if err != nil {
		return nil, fmt.Errorf("cronback: parse restore started_at %q: %w", startedRaw, err)
	}
	run.StartedAt = startedAt
	if run.FinishedAt, err = scanTimePtr(finishedRaw); err != nil {
		return nil, err
	}
	run.RollbackOf = rollbackOfPtr(rollbackOf)
	run.ErrorMessage = stringPtr(errorMessage)
	if run.Sources, err = unmarshalRestoreSources(sourcesRaw); err != nil {
		return nil, err
	}
	return &run, nil
}
