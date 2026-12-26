package serversecurity

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// TaskRepo 实现 security_task 表访问（api-server-security.md §5.2 SQL #1~#8；
// 全部参数绑定，无字符串拼接 SQL）。
type TaskRepo struct{ x Executor }

const taskCols = `id, action, status, package_names, output_tail, error, result,
	requested_by, created_at, updated_at, started_at, finished_at`

// Create 插入 pending 任务（SQL#1）；命中全机单在途部分唯一索引时返回
// ErrStateConflict（调用方映射 SEC_041 并回查在途任务）。
func (r *TaskRepo) Create(ctx context.Context, t Task) (int64, error) {
	now := t.CreatedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}
	status := t.Status
	if status == "" {
		status = StatusPending
	}
	names, err := marshalNames(t.PackageNames)
	if err != nil {
		return 0, fmt.Errorf("store/serversecurity: marshal package names: %w", err)
	}
	res, err := r.x.ExecContext(ctx,
		`INSERT INTO security_task (action, status, package_names, requested_by, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		t.Action, status, names, t.RequestedBy, formatTime(now), formatTime(now))
	if err != nil {
		if isInflightConflict(err) {
			return 0, ErrStateConflict
		}
		return 0, fmt.Errorf("store/serversecurity: task create: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("store/serversecurity: task create last id: %w", err)
	}
	return id, nil
}

// GetByID 按 id 取单行（SQL#2）；不存在返回 ErrNotFound（→ SEC_042）。
func (r *TaskRepo) GetByID(ctx context.Context, id int64) (Task, error) {
	row := r.x.QueryRowContext(ctx,
		`SELECT `+taskCols+` FROM security_task WHERE id = ?`, id)
	t, err := scanTask(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Task{}, ErrNotFound
	}
	if err != nil {
		return Task{}, fmt.Errorf("store/serversecurity: task get by id: %w", err)
	}
	return t, nil
}

// List 筛选分页清单（SQL#3/#4：action/status 可选筛选 + created_at DESC, id DESC）。
func (r *TaskRepo) List(ctx context.Context, f TaskFilter) ([]Task, int64, error) {
	var total int64
	if err := r.x.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM security_task WHERE (? = '' OR action = ?) AND (? = '' OR status = ?)`,
		f.Action, f.Action, f.Status, f.Status).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("store/serversecurity: task count: %w", err)
	}
	rows, err := r.x.QueryContext(ctx,
		`SELECT `+taskCols+` FROM security_task
		 WHERE (? = '' OR action = ?) AND (? = '' OR status = ?)
		 ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`,
		f.Action, f.Action, f.Status, f.Status, f.Limit, f.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("store/serversecurity: task list: %w", err)
	}
	defer rows.Close()
	out := make([]Task, 0)
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("store/serversecurity: task list scan: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("store/serversecurity: task list rows: %w", err)
	}
	return out, total, nil
}

// InFlight 当前在途任务（SQL#5：status IN ('pending','running')，至多一条 I-01）。
func (r *TaskRepo) InFlight(ctx context.Context) (*Task, error) {
	row := r.x.QueryRowContext(ctx,
		`SELECT `+taskCols+` FROM security_task
		 WHERE status IN ('pending','running') ORDER BY id DESC LIMIT 1`)
	t, err := scanTask(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store/serversecurity: task in-flight: %w", err)
	}
	return &t, nil
}

// MarkRunning 执行开始（SQL#6：pending→running 条件更新，防重复执行）。
func (r *TaskRepo) MarkRunning(ctx context.Context, id int64, at time.Time) error {
	res, err := r.x.ExecContext(ctx,
		`UPDATE security_task SET status = 'running', started_at = ?, updated_at = ?
		 WHERE id = ? AND status = 'pending'`, formatTime(at), formatTime(at), id)
	if err != nil {
		return fmt.Errorf("store/serversecurity: task mark running: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store/serversecurity: task mark running rows: %w", err)
	}
	if n == 0 {
		return ErrStateConflict
	}
	return nil
}

// Finish 终态定格（SQL#7：running→终态 + result/error/output_tail/finished_at；
// 条件 WHERE status='running' 保证终态不可逆 I-03）。
func (r *TaskRepo) Finish(ctx context.Context, id int64, p FinishPayload) error {
	res, err := r.x.ExecContext(ctx,
		`UPDATE security_task SET status = ?, result = ?, error = ?, output_tail = ?,
		 finished_at = ?, updated_at = ?
		 WHERE id = ? AND status = 'running'`,
		p.Status, p.Result, p.Error, p.OutputTail,
		formatTime(p.FinishedAt), formatTime(p.FinishedAt), id)
	if err != nil {
		return fmt.Errorf("store/serversecurity: task finish: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store/serversecurity: task finish rows: %w", err)
	}
	if n == 0 {
		return ErrStateConflict
	}
	return nil
}

// ListPendingOrRunning 列出全部在途（pending/running）任务（启动恢复 I-04 用）。
func (r *TaskRepo) ListPendingOrRunning(ctx context.Context) ([]Task, error) {
	rows, err := r.x.QueryContext(ctx,
		`SELECT `+taskCols+` FROM security_task
		 WHERE status IN ('pending','running') ORDER BY id ASC`)
	if err != nil {
		return nil, fmt.Errorf("store/serversecurity: list pending or running: %w", err)
	}
	defer rows.Close()
	out := make([]Task, 0)
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, fmt.Errorf("store/serversecurity: list pending or running scan: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store/serversecurity: list pending or running rows: %w", err)
	}
	return out, nil
}

// RecoverOne 启动恢复单任务（SQL#8：pending/running→failed，error=面板重启中断；
// 条件更新保证仅一次终态化）。
func (r *TaskRepo) RecoverOne(ctx context.Context, id int64, at time.Time, reason string) error {
	res, err := r.x.ExecContext(ctx,
		`UPDATE security_task SET status = 'failed', error = ?, finished_at = ?, updated_at = ?
		 WHERE id = ? AND status IN ('running','pending')`,
		reason, formatTime(at), formatTime(at), id)
	if err != nil {
		return fmt.Errorf("store/serversecurity: recover task: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store/serversecurity: recover task rows: %w", err)
	}
	if n == 0 {
		return ErrStateConflict
	}
	return nil
}

// RecoverInFlightOnStart 启动扫描：全部 pending/running → failed（error=面板重启中断，
// I-04）；返回实际恢复条数。审计同事务由调用方（service）在 TxStore 内追加。
func (r *TaskRepo) RecoverInFlightOnStart(ctx context.Context, at time.Time, reason string) (int, error) {
	res, err := r.x.ExecContext(ctx,
		`UPDATE security_task SET status = 'failed', error = ?, finished_at = ?, updated_at = ?
		 WHERE status IN ('running','pending')`,
		reason, formatTime(at), formatTime(at))
	if err != nil {
		return 0, fmt.Errorf("store/serversecurity: recover in-flight: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("store/serversecurity: recover in-flight rows: %w", err)
	}
	return int(n), nil
}

// MarshalResult 编码任务结果为 JSON 文本（result 列）。
func MarshalResult(r TaskResult) (string, error) {
	if r.Packages == nil {
		r.Packages = []PackageResult{}
	}
	b, err := json.Marshal(r)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ParseResult 解析任务结果 JSON 文本（空串返回 nil, nil——未终态/无 result）。
func ParseResult(raw string) (*TaskResult, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var r TaskResult
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, err
	}
	if r.Packages == nil {
		r.Packages = []PackageResult{}
	}
	return &r, nil
}

func marshalNames(names []string) (string, error) {
	if names == nil {
		names = []string{}
	}
	b, err := json.Marshal(names)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func scanTask(row interface{ Scan(...any) error }) (Task, error) {
	var t Task
	var namesRaw sql.NullString
	var startedAt, finishedAt, createdAt, updatedAt any
	if err := row.Scan(&t.ID, &t.Action, &t.Status, &namesRaw, &t.OutputTail, &t.Error,
		&t.Result, &t.RequestedBy, &createdAt, &updatedAt, &startedAt, &finishedAt); err != nil {
		return Task{}, err
	}
	if namesRaw.Valid && namesRaw.String != "" {
		if err := json.Unmarshal([]byte(namesRaw.String), &t.PackageNames); err != nil {
			return Task{}, fmt.Errorf("scan package_names: %w", err)
		}
	}
	if t.PackageNames == nil {
		t.PackageNames = []string{}
	}
	var err error
	if t.CreatedAt, err = scanTime(createdAt); err != nil {
		return Task{}, fmt.Errorf("scan created_at: %w", err)
	}
	if t.UpdatedAt, err = scanTime(updatedAt); err != nil {
		return Task{}, fmt.Errorf("scan updated_at: %w", err)
	}
	if t.StartedAt, err = scanTimePtr(startedAt); err != nil {
		return Task{}, fmt.Errorf("scan started_at: %w", err)
	}
	if t.FinishedAt, err = scanTimePtr(finishedAt); err != nil {
		return Task{}, fmt.Errorf("scan finished_at: %w", err)
	}
	return t, nil
}

func formatTime(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func scanTime(src any) (time.Time, error) {
	switch v := src.(type) {
	case string:
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return time.Time{}, fmt.Errorf("parse time %q: %w", v, err)
		}
		return t.UTC(), nil
	case time.Time:
		return v.UTC(), nil
	case []byte:
		return scanTime(string(v))
	case nil:
		return time.Time{}, fmt.Errorf("unexpected nil time column")
	default:
		return time.Time{}, fmt.Errorf("unexpected time column type %T", src)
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

func isInflightConflict(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint failed") &&
		strings.Contains(msg, "idx_security_task_inflight")
}
