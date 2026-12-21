package fileman

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// DirQuotaRepo 实现 dir_quota / dir_quota_alert 表访问（api-file-manager.md
// v1.3 §4.5 仓储契约；SQL 清单 #15~#21，全参数化）。
type DirQuotaRepo struct{ x Executor }

// NewDirQuotaRepo 构造绑定给定执行器的配额仓储。
func NewDirQuotaRepo(x Executor) *DirQuotaRepo { return &DirQuotaRepo{x: x} }

const dirQuotaCols = `id, path, limit_bytes, warn_percent, enabled, last_status,
	last_used_bytes, last_file_count, last_dir_count, last_partial, last_error,
	last_evaluated_at, created_at, updated_at`

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Insert 新建配额（SQL #15；last_* 为 NULL/0），回填 ID。
func (r *DirQuotaRepo) Insert(ctx context.Context, q *DirQuota, at time.Time) error {
	enabled := q.Enabled
	res, err := r.x.ExecContext(ctx,
		`INSERT INTO dir_quota (path, limit_bytes, warn_percent, enabled, last_partial, created_at, updated_at)
		 VALUES (?, ?, ?, ?, 0, ?, ?)`,
		q.Path, q.LimitBytes, q.WarnPercent, boolInt(enabled), formatTime(at), formatTime(at))
	if err != nil {
		return wrapErr("dir quota insert", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("store/fileman: dir quota last id: %w", err)
	}
	q.ID = id
	q.CreatedAt = at
	q.UpdatedAt = at
	return nil
}

// GetByID 按 id 取配额；不存在返回包装的 sql.ErrNoRows。
func (r *DirQuotaRepo) GetByID(ctx context.Context, id int64) (DirQuota, error) {
	row := r.x.QueryRowContext(ctx, `SELECT `+dirQuotaCols+` FROM dir_quota WHERE id = ?`, id)
	q, err := scanDirQuota(row)
	return q, wrapErr("dir quota get by id", err)
}

// GetByPath 按真实路径取配额（重复检查）；不存在返回包装的 sql.ErrNoRows。
func (r *DirQuotaRepo) GetByPath(ctx context.Context, path string) (DirQuota, error) {
	row := r.x.QueryRowContext(ctx, `SELECT `+dirQuotaCols+` FROM dir_quota WHERE path = ?`, path)
	q, err := scanDirQuota(row)
	return q, wrapErr("dir quota get by path", err)
}

// List 配额清单（SQL #16：ORDER BY id ASC）。
func (r *DirQuotaRepo) List(ctx context.Context) ([]DirQuota, error) {
	rows, err := r.x.QueryContext(ctx, `SELECT `+dirQuotaCols+` FROM dir_quota ORDER BY id ASC`)
	if err != nil {
		return nil, wrapErr("dir quota list", err)
	}
	defer func() { _ = rows.Close() }()
	var out []DirQuota
	for rows.Next() {
		q, err := scanDirQuota(rows)
		if err != nil {
			return nil, fmt.Errorf("store/fileman: dir quota list scan: %w", err)
		}
		out = append(out, q)
	}
	return out, wrapErr("dir quota list rows", rows.Err())
}

// Update 编辑配额（SQL #17）。
func (r *DirQuotaRepo) Update(ctx context.Context, q DirQuota, at time.Time) error {
	_, err := r.x.ExecContext(ctx,
		`UPDATE dir_quota SET limit_bytes = ?, warn_percent = ?, enabled = ?, updated_at = ? WHERE id = ?`,
		q.LimitBytes, q.WarnPercent, boolInt(q.Enabled), formatTime(at), q.ID)
	return wrapErr("dir quota update", err)
}

// UpdateEval 评估结论落库（SQL #18）。
func (r *DirQuotaRepo) UpdateEval(ctx context.Context, id int64, status string,
	usedBytes, fileCount, dirCount int64, partial bool, lastErr *string, at time.Time) error {
	var errArg any
	if lastErr != nil {
		errArg = *lastErr
	}
	_, err := r.x.ExecContext(ctx,
		`UPDATE dir_quota SET last_status = ?, last_used_bytes = ?, last_file_count = ?,
		 last_dir_count = ?, last_partial = ?, last_error = ?, last_evaluated_at = ? WHERE id = ?`,
		status, usedBytes, fileCount, dirCount, boolInt(partial), errArg, formatTime(at), id)
	return wrapErr("dir quota update eval", err)
}

// Delete 删除配额（SQL #19 次句）。
func (r *DirQuotaRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.x.ExecContext(ctx, `DELETE FROM dir_quota WHERE id = ?`, id)
	return wrapErr("dir quota delete", err)
}

// DeleteAlerts 删除某配额的全部告警（SQL #19 首句；级联删除由事务保证）。
func (r *DirQuotaRepo) DeleteAlerts(ctx context.Context, quotaID int64) (int64, error) {
	res, err := r.x.ExecContext(ctx, `DELETE FROM dir_quota_alert WHERE quota_id = ?`, quotaID)
	if err != nil {
		return 0, wrapErr("dir quota delete alerts", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("store/fileman: dir quota delete alerts rows: %w", err)
	}
	return n, nil
}

// InsertAlert 追加告警记录（SQL #20 首句），回填 ID。
func (r *DirQuotaRepo) InsertAlert(ctx context.Context, a *DirQuotaAlert, at time.Time) error {
	res, err := r.x.ExecContext(ctx,
		`INSERT INTO dir_quota_alert (quota_id, path, level, used_bytes, limit_bytes, used_percent, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		a.QuotaID, a.Path, a.Level, a.UsedBytes, a.LimitBytes, a.UsedPercent, formatTime(at))
	if err != nil {
		return wrapErr("dir quota alert insert", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("store/fileman: dir quota alert last id: %w", err)
	}
	a.ID = id
	a.CreatedAt = at
	return nil
}

// ListAlerts 告警记录列表（SQL #21：created_at DESC, id DESC LIMIT ?）。
func (r *DirQuotaRepo) ListAlerts(ctx context.Context, limit int) ([]DirQuotaAlert, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.x.QueryContext(ctx,
		`SELECT id, quota_id, path, level, used_bytes, limit_bytes, used_percent, created_at
		 FROM dir_quota_alert ORDER BY created_at DESC, id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, wrapErr("dir quota alert list", err)
	}
	defer func() { _ = rows.Close() }()
	var out []DirQuotaAlert
	for rows.Next() {
		var a DirQuotaAlert
		var createdAt any
		if err := rows.Scan(&a.ID, &a.QuotaID, &a.Path, &a.Level, &a.UsedBytes, &a.LimitBytes, &a.UsedPercent, &createdAt); err != nil {
			return nil, fmt.Errorf("store/fileman: dir quota alert list scan: %w", err)
		}
		t, err := scanTime(createdAt)
		if err != nil {
			return nil, fmt.Errorf("store/fileman: dir quota alert created_at: %w", err)
		}
		a.CreatedAt = t
		out = append(out, a)
	}
	return out, wrapErr("dir quota alert list rows", rows.Err())
}

// PruneAlerts 全局裁剪至最近 keep 条（SQL #20 次句）。
func (r *DirQuotaRepo) PruneAlerts(ctx context.Context, keep int) (int64, error) {
	if keep < 0 {
		keep = 0
	}
	res, err := r.x.ExecContext(ctx,
		`DELETE FROM dir_quota_alert WHERE id IN (
		   SELECT id FROM dir_quota_alert ORDER BY created_at DESC, id DESC LIMIT -1 OFFSET ?)`, keep)
	if err != nil {
		return 0, wrapErr("dir quota alert prune", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("store/fileman: dir quota alert prune rows: %w", err)
	}
	return n, nil
}

func scanDirQuota(row interface{ Scan(...any) error }) (DirQuota, error) {
	var q DirQuota
	var enabled, partial int
	var lastStatus, lastError sql.NullString
	var lastUsed, lastFiles, lastDirs sql.NullInt64
	var lastEval, createdAt, updatedAt any
	if err := row.Scan(&q.ID, &q.Path, &q.LimitBytes, &q.WarnPercent, &enabled,
		&lastStatus, &lastUsed, &lastFiles, &lastDirs, &partial, &lastError,
		&lastEval, &createdAt, &updatedAt); err != nil {
		return DirQuota{}, err
	}
	q.Enabled = enabled != 0
	q.LastPartial = partial != 0
	if lastStatus.Valid {
		v := lastStatus.String
		q.LastStatus = &v
	}
	if lastUsed.Valid {
		v := lastUsed.Int64
		q.LastUsedBytes = &v
	}
	if lastFiles.Valid {
		v := lastFiles.Int64
		q.LastFileCount = &v
	}
	if lastDirs.Valid {
		v := lastDirs.Int64
		q.LastDirCount = &v
	}
	if lastError.Valid {
		v := lastError.String
		q.LastError = &v
	}
	var err error
	if q.LastEvaluatedAt, err = scanTimePtr(lastEval); err != nil {
		return DirQuota{}, fmt.Errorf("scan dir_quota last_evaluated_at: %w", err)
	}
	if q.CreatedAt, err = scanTime(createdAt); err != nil {
		return DirQuota{}, fmt.Errorf("scan dir_quota created_at: %w", err)
	}
	if q.UpdatedAt, err = scanTime(updatedAt); err != nil {
		return DirQuota{}, fmt.Errorf("scan dir_quota updated_at: %w", err)
	}
	return q, nil
}
