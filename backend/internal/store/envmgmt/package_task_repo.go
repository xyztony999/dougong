package envmgmt

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// PackageRepo 实现 env_package_task 表访问（api §5.2 SQL #10~#18 全参数化；
// v0.7.1 包与扩展管理，D-28）。
type PackageRepo struct{ x Executor }

const packageTaskCols = `id, env_type, manager, action, package_names, version, status, output_tail,
 error, requested_by, created_at, updated_at, started_at, finished_at`

// Create 插入 pending 包任务（SQL #10；与发起审计同事务由 TxStore 保证 I-15）。
func (r *PackageRepo) Create(ctx context.Context, t PackageTask) (int64, error) {
	names, err := json.Marshal(t.PackageNames)
	if err != nil {
		return 0, fmt.Errorf("store/envmgmt: package task create names: %w", err)
	}
	now := formatTime(time.Now().UTC())
	res, err := r.x.ExecContext(ctx,
		`INSERT INTO env_package_task (env_type, manager, action, package_names, version,
		 status, output_tail, error, requested_by, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.EnvType, t.Manager, t.Action, string(names), t.Version, TaskPending, "",
		strPtrArg(t.Error), t.RequestedBy, now, now)
	if err != nil {
		return 0, wrapErr("package task create", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("store/envmgmt: package task create last id: %w", err)
	}
	return id, nil
}

// InFlight 同环境+同管理器在途包任务（SQL #11：pending/running；I-13 包级互斥
// 判定——创建事务内调用）。
func (r *PackageRepo) InFlight(ctx context.Context, envType, manager string) (*PackageTask, error) {
	row := r.x.QueryRowContext(ctx,
		`SELECT `+packageTaskCols+` FROM env_package_task
		 WHERE env_type = ? AND manager = ? AND status IN ('pending','running')
		 ORDER BY id DESC LIMIT 1`, envType, manager)
	t, err := scanPackageTask(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, wrapErr("package task in-flight", err)
	}
	return &t, nil
}

// InFlightByEnv 同环境在途包任务（任一管理器；SQL #12——环境级任务创建的反向
// 互斥判定，I-14）。
func (r *PackageRepo) InFlightByEnv(ctx context.Context, envType string) (*PackageTask, error) {
	row := r.x.QueryRowContext(ctx,
		`SELECT `+packageTaskCols+` FROM env_package_task
		 WHERE env_type = ? AND status IN ('pending','running')
		 ORDER BY id DESC LIMIT 1`, envType)
	t, err := scanPackageTask(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, wrapErr("package task in-flight by env", err)
	}
	return &t, nil
}

// GetByID 按 id 取单行（SQL #13）；不存在返回 ErrTaskNotFound。
func (r *PackageRepo) GetByID(ctx context.Context, id int64) (PackageTask, error) {
	row := r.x.QueryRowContext(ctx,
		`SELECT `+packageTaskCols+` FROM env_package_task WHERE id = ?`, id)
	t, err := scanPackageTask(row)
	if errors.Is(err, sql.ErrNoRows) {
		return PackageTask{}, ErrTaskNotFound
	}
	return t, wrapErr("package task get by id", err)
}

// List 筛选分页清单（SQL #14：envType?/manager?/status?，created_at 倒序）。
func (r *PackageRepo) List(ctx context.Context, envType, manager, status string, limit, offset int) ([]PackageTask, int, error) {
	where := " WHERE 1=1"
	args := []any{}
	if envType != "" {
		where += " AND env_type = ?"
		args = append(args, envType)
	}
	if manager != "" {
		where += " AND manager = ?"
		args = append(args, manager)
	}
	if status != "" {
		where += " AND status = ?"
		args = append(args, status)
	}
	var total int
	if err := r.x.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM env_package_task`+where, args...).Scan(&total); err != nil {
		return nil, 0, wrapErr("package task count", err)
	}
	q := `SELECT ` + packageTaskCols + ` FROM env_package_task` + where +
		` ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`
	rows, err := r.x.QueryContext(ctx, q, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, wrapErr("package task list", err)
	}
	defer rows.Close()
	var out []PackageTask
	for rows.Next() {
		t, err := scanPackageTask(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("store/envmgmt: package task list scan: %w", err)
		}
		out = append(out, t)
	}
	return out, total, wrapErr("package task list rows", rows.Err())
}

// MarkRunning 执行开始（SQL #15）。
func (r *PackageRepo) MarkRunning(ctx context.Context, id int64) error {
	now := formatTime(time.Now().UTC())
	_, err := r.x.ExecContext(ctx,
		`UPDATE env_package_task SET status = 'running', started_at = ?, updated_at = ?
		 WHERE id = ?`, now, now, id)
	return wrapErr("package task mark running", err)
}

// AppendOutput 输出尾部追加/定格（SQL #16；service 层截尾 ≤200 行后整列覆写）。
func (r *PackageRepo) AppendOutput(ctx context.Context, id int64, tail string) error {
	_, err := r.x.ExecContext(ctx,
		`UPDATE env_package_task SET output_tail = ?, updated_at = ? WHERE id = ?`,
		tail, formatTime(time.Now().UTC()), id)
	return wrapErr("package task append output", err)
}

// Finish 终态回写（SQL #17；与终态审计同事务）。
func (r *PackageRepo) Finish(ctx context.Context, id int64, status string, taskErr *string) error {
	now := formatTime(time.Now().UTC())
	_, err := r.x.ExecContext(ctx,
		`UPDATE env_package_task SET status = ?, error = ?, finished_at = ?, updated_at = ?
		 WHERE id = ?`, status, strPtrArg(taskErr), now, now, id)
	return wrapErr("package task finish", err)
}

// FailRunningAll 重启恢复（SQL #18：running 与遗留 pending 一并终态化为 failed
// 「面板重启中断」，I-15——worker 重启后不续跑 pending）。
func (r *PackageRepo) FailRunningAll(ctx context.Context, reason string) (int64, error) {
	now := formatTime(time.Now().UTC())
	res, err := r.x.ExecContext(ctx,
		`UPDATE env_package_task SET status = 'failed', error = ?, finished_at = ?, updated_at = ?
		 WHERE status IN ('running','pending')`, reason, now, now)
	if err != nil {
		return 0, wrapErr("package task fail running all", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

func scanPackageTask(row interface{ Scan(...any) error }) (PackageTask, error) {
	var t PackageTask
	var names string
	var taskErr sql.NullString
	var createdAt, updatedAt any
	var startedAt, finishedAt any
	if err := row.Scan(&t.ID, &t.EnvType, &t.Manager, &t.Action, &names, &t.Version, &t.Status,
		&t.OutputTail, &taskErr, &t.RequestedBy, &createdAt, &updatedAt, &startedAt, &finishedAt); err != nil {
		return PackageTask{}, err
	}
	if err := json.Unmarshal([]byte(names), &t.PackageNames); err != nil {
		return PackageTask{}, fmt.Errorf("store/envmgmt: package task names %q: %w", names, err)
	}
	if t.PackageNames == nil {
		t.PackageNames = []string{}
	}
	if taskErr.Valid {
		v := taskErr.String
		t.Error = &v
	}
	var err error
	if t.CreatedAt, err = scanTime(createdAt); err != nil {
		return PackageTask{}, fmt.Errorf("scan created_at: %w", err)
	}
	if t.UpdatedAt, err = scanTime(updatedAt); err != nil {
		return PackageTask{}, fmt.Errorf("scan updated_at: %w", err)
	}
	if t.StartedAt, err = scanTimePtr(startedAt); err != nil {
		return PackageTask{}, fmt.Errorf("scan started_at: %w", err)
	}
	if t.FinishedAt, err = scanTimePtr(finishedAt); err != nil {
		return PackageTask{}, fmt.Errorf("scan finished_at: %w", err)
	}
	return t, nil
}
