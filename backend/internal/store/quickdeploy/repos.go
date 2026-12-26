package quickdeploy

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
)

// Tx 是事务绑定的仓储视图（任务创建+审计 / 任务终态+备份回写+审计同事务）。
type Tx struct{ tx *sql.Tx }

// Commit 提交事务。
func (t *Tx) Commit() error {
	if err := t.tx.Commit(); err != nil {
		return fmt.Errorf("store/quickdeploy: commit: %w", err)
	}
	return nil
}

// Rollback 回滚事务。
func (t *Tx) Rollback() error {
	if err := t.tx.Rollback(); err != nil {
		return fmt.Errorf("store/quickdeploy: rollback: %w", err)
	}
	return nil
}

// App 返回事务内已部署应用仓储。
func (t *Tx) App() *AppRepo { return &AppRepo{x: t.tx} }

// Template 返回事务内自定义模板仓储。
func (t *Tx) Template() *TemplateRepo { return &TemplateRepo{x: t.tx} }

// DeployTask 返回事务内任务仓储。
func (t *Tx) DeployTask() *DeployTaskRepo { return &DeployTaskRepo{x: t.tx} }

// DeployBackup 返回事务内备份记录仓储。
func (t *Tx) DeployBackup() *DeployBackupRepo { return &DeployBackupRepo{x: t.tx} }

// Audit 返回事务内 audit_log 仓储（跨模块复用 store/auth）。
func (t *Tx) Audit() *storeauth.AuditRepo { return storeauth.NewAuditRepo(t.tx) }

// ---- deploy_template（v1.8，迁移 041）----

// TemplateRepo 实现 deploy_template 表访问（SQL 仅本包）。
type TemplateRepo struct{ x Executor }

const templateCols = `id, slug, name, description, category, container_port, default_host_port,
	requires_database, database_engine, image, compose_content, created_by, created_at, updated_at`

// Create 插入自定义模板（slug UNIQUE 冲突由服务层预查并兜底）。
func (r *TemplateRepo) Create(ctx context.Context, t Template) (int64, error) {
	now := formatTime(time.Now().UTC())
	res, err := r.x.ExecContext(ctx,
		`INSERT INTO deploy_template (slug, name, description, category, container_port,
		  default_host_port, requires_database, database_engine, image, compose_content,
		  created_by, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.Slug, t.Name, t.Description, t.Category, t.ContainerPort, t.DefaultHostPort,
		boolInt(t.RequiresDatabase), t.DatabaseEngine, t.Image, t.ComposeContent,
		t.CreatedBy, now, now)
	if err != nil {
		return 0, wrapErr("template create", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("store/quickdeploy: template create last id: %w", err)
	}
	return id, nil
}

// Update 按 slug 更新自定义模板（slug 不可改）。
func (r *TemplateRepo) Update(ctx context.Context, t Template) error {
	res, err := r.x.ExecContext(ctx,
		`UPDATE deploy_template SET name = ?, description = ?, category = ?, container_port = ?,
		  default_host_port = ?, requires_database = ?, database_engine = ?, image = ?,
		  compose_content = ?, updated_at = ? WHERE slug = ?`,
		t.Name, t.Description, t.Category, t.ContainerPort, t.DefaultHostPort,
		boolInt(t.RequiresDatabase), t.DatabaseEngine, t.Image, t.ComposeContent,
		formatTime(time.Now().UTC()), t.Slug)
	if err != nil {
		return wrapErr("template update", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrTemplateNotFound
	}
	return nil
}

// Delete 按 slug 删除自定义模板。
func (r *TemplateRepo) Delete(ctx context.Context, slug string) error {
	res, err := r.x.ExecContext(ctx, `DELETE FROM deploy_template WHERE slug = ?`, slug)
	if err != nil {
		return wrapErr("template delete", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrTemplateNotFound
	}
	return nil
}

// GetBySlug 按标识取单行；不存在 ErrTemplateNotFound。
func (r *TemplateRepo) GetBySlug(ctx context.Context, slug string) (Template, error) {
	row := r.x.QueryRowContext(ctx,
		`SELECT `+templateCols+` FROM deploy_template WHERE slug = ?`, slug)
	t, err := scanTemplate(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Template{}, ErrTemplateNotFound
	}
	return t, wrapErr("template get", err)
}

// List 全量自定义模板（created_at 倒序，同时间按 id 倒序）。
func (r *TemplateRepo) List(ctx context.Context) ([]Template, error) {
	rows, err := r.x.QueryContext(ctx,
		`SELECT `+templateCols+` FROM deploy_template ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, wrapErr("template list", err)
	}
	defer rows.Close()
	out := []Template{}
	for rows.Next() {
		t, err := scanTemplate(rows)
		if err != nil {
			return nil, fmt.Errorf("store/quickdeploy: template list scan: %w", err)
		}
		out = append(out, t)
	}
	return out, wrapErr("template list rows", rows.Err())
}

func scanTemplate(row interface{ Scan(...any) error }) (Template, error) {
	var t Template
	var requiresDB int
	var createdAt, updatedAt any
	if err := row.Scan(&t.ID, &t.Slug, &t.Name, &t.Description, &t.Category,
		&t.ContainerPort, &t.DefaultHostPort, &requiresDB, &t.DatabaseEngine,
		&t.Image, &t.ComposeContent, &t.CreatedBy, &createdAt, &updatedAt); err != nil {
		return Template{}, err
	}
	t.RequiresDatabase = requiresDB != 0
	var err error
	if t.CreatedAt, err = scanTime(createdAt); err != nil {
		return Template{}, fmt.Errorf("scan template created_at: %w", err)
	}
	if t.UpdatedAt, err = scanTime(updatedAt); err != nil {
		return Template{}, fmt.Errorf("scan template updated_at: %w", err)
	}
	return t, nil
}

// ---- deploy_app_task（v1.8，迁移 042）----

// DeployTaskRepo 实现 deploy_app_task 表访问（SQL 仅本包）。
type DeployTaskRepo struct{ x Executor }

const deployTaskCols = `id, project, action, status, output_tail, error_code, reason,
	requested_by, created_at, updated_at, started_at, finished_at`

// Create 插入 pending 任务（部分唯一索引承载同应用在途互斥）。
func (r *DeployTaskRepo) Create(ctx context.Context, t DeployTask) (int64, error) {
	now := formatTime(time.Now().UTC())
	res, err := r.x.ExecContext(ctx,
		`INSERT INTO deploy_app_task (project, action, status, output_tail, error_code, reason,
		  requested_by, created_at, updated_at)
		 VALUES (?, ?, 'pending', '', '', '', ?, ?, ?)`,
		t.Project, t.Action, t.RequestedBy, now, now)
	if err != nil {
		return 0, wrapErr("deploy task create", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("store/quickdeploy: deploy task create last id: %w", err)
	}
	return id, nil
}

// GetByID 按 id 取单行；不存在 ErrTaskNotFound。
func (r *DeployTaskRepo) GetByID(ctx context.Context, id int64) (DeployTask, error) {
	row := r.x.QueryRowContext(ctx,
		`SELECT `+deployTaskCols+` FROM deploy_app_task WHERE id = ?`, id)
	t, err := scanDeployTask(row)
	if errors.Is(err, sql.ErrNoRows) {
		return DeployTask{}, ErrTaskNotFound
	}
	return t, wrapErr("deploy task get", err)
}

// InFlightByProject 同应用在途任务（pending/running；部分唯一索引兜底）。
func (r *DeployTaskRepo) InFlightByProject(ctx context.Context, project string) (*DeployTask, error) {
	row := r.x.QueryRowContext(ctx,
		`SELECT `+deployTaskCols+` FROM deploy_app_task
		 WHERE project = ? AND status IN ('pending','running') ORDER BY id DESC LIMIT 1`, project)
	t, err := scanDeployTask(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, wrapErr("deploy task in-flight", err)
	}
	return &t, nil
}

// ListInFlight 全部在途任务（应用列表 runningTaskId 归组）。
func (r *DeployTaskRepo) ListInFlight(ctx context.Context) ([]DeployTask, error) {
	rows, err := r.x.QueryContext(ctx,
		`SELECT `+deployTaskCols+` FROM deploy_app_task
		 WHERE status IN ('pending','running') ORDER BY id ASC`)
	if err != nil {
		return nil, wrapErr("deploy task list in-flight", err)
	}
	defer rows.Close()
	out := []DeployTask{}
	for rows.Next() {
		t, err := scanDeployTask(rows)
		if err != nil {
			return nil, fmt.Errorf("store/quickdeploy: deploy task in-flight scan: %w", err)
		}
		out = append(out, t)
	}
	return out, wrapErr("deploy task list in-flight rows", rows.Err())
}

// MarkRunning 执行开始。
func (r *DeployTaskRepo) MarkRunning(ctx context.Context, id int64) error {
	now := formatTime(time.Now().UTC())
	_, err := r.x.ExecContext(ctx,
		`UPDATE deploy_app_task SET status = 'running', started_at = ?, updated_at = ? WHERE id = ?`,
		now, now, id)
	return wrapErr("deploy task mark running", err)
}

// AppendOutput 输出尾部追加/定格。
func (r *DeployTaskRepo) AppendOutput(ctx context.Context, id int64, tail string) error {
	_, err := r.x.ExecContext(ctx,
		`UPDATE deploy_app_task SET output_tail = ?, updated_at = ? WHERE id = ?`,
		tail, formatTime(time.Now().UTC()), id)
	return wrapErr("deploy task append output", err)
}

// Finish 终态回写（SQL #24）。
func (r *DeployTaskRepo) Finish(ctx context.Context, id int64, status, errorCode, reason, outputTail string) error {
	now := formatTime(time.Now().UTC())
	_, err := r.x.ExecContext(ctx,
		`UPDATE deploy_app_task SET status = ?, error_code = ?, reason = ?, output_tail = ?,
		  finished_at = ?, updated_at = ? WHERE id = ?`,
		status, errorCode, reason, outputTail, now, now, id)
	return wrapErr("deploy task finish", err)
}

// Count 任务总条数（保留最近 DEPLOY_TASK_KEEP 条）。
func (r *DeployTaskRepo) Count(ctx context.Context) (int, error) {
	var n int
	if err := r.x.QueryRowContext(ctx, `SELECT COUNT(*) FROM deploy_app_task`).Scan(&n); err != nil {
		return 0, wrapErr("deploy task count", err)
	}
	return n, nil
}

// DeleteOldestTerminal 删除最旧的 n 条终态记录（SQL #26；仅在途/终态区分，
// 不删在途行）。
func (r *DeployTaskRepo) DeleteOldestTerminal(ctx context.Context, n int) error {
	if n <= 0 {
		return nil
	}
	_, err := r.x.ExecContext(ctx,
		`DELETE FROM deploy_app_task WHERE id IN (
			SELECT id FROM deploy_app_task WHERE status IN ('succeeded','failed')
			ORDER BY created_at ASC, id ASC LIMIT ?)`, n)
	return wrapErr("deploy task prune", err)
}

// List 筛选分页清单（created_at 倒序；api D-28 ①）。
func (r *DeployTaskRepo) List(ctx context.Context, project, action, status string, limit, offset int) ([]DeployTask, int, error) {
	where := " WHERE 1=1"
	args := []any{}
	if project != "" {
		where += " AND project = ?"
		args = append(args, project)
	}
	if action != "" {
		where += " AND action = ?"
		args = append(args, action)
	}
	if status != "" {
		where += " AND status = ?"
		args = append(args, status)
	}
	var total int
	if err := r.x.QueryRowContext(ctx, `SELECT COUNT(*) FROM deploy_app_task`+where, args...).Scan(&total); err != nil {
		return nil, 0, wrapErr("deploy task list count", err)
	}
	rows, err := r.x.QueryContext(ctx,
		`SELECT `+deployTaskCols+` FROM deploy_app_task`+where+
			` ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`,
		append(args, limit, offset)...)
	if err != nil {
		return nil, 0, wrapErr("deploy task list", err)
	}
	defer rows.Close()
	out := []DeployTask{}
	for rows.Next() {
		t, err := scanDeployTask(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("store/quickdeploy: deploy task list scan: %w", err)
		}
		out = append(out, t)
	}
	return out, total, wrapErr("deploy task list rows", rows.Err())
}

// FailInFlight 重启恢复（SQL #25）：按动作终态化 pending/running → failed。
func (r *DeployTaskRepo) FailInFlight(ctx context.Context, action, errorCode, reason string) (int64, error) {
	now := formatTime(time.Now().UTC())
	res, err := r.x.ExecContext(ctx,
		`UPDATE deploy_app_task SET status = 'failed', error_code = ?, reason = ?,
		  finished_at = ?, updated_at = ? WHERE action = ? AND status IN ('pending','running')`,
		errorCode, reason, now, now, action)
	if err != nil {
		return 0, wrapErr("deploy task fail in-flight", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

func scanDeployTask(row interface{ Scan(...any) error }) (DeployTask, error) {
	var t DeployTask
	var createdAt, updatedAt any
	var startedAt, finishedAt any
	if err := row.Scan(&t.ID, &t.Project, &t.Action, &t.Status, &t.OutputTail,
		&t.ErrorCode, &t.Reason, &t.RequestedBy, &createdAt, &updatedAt, &startedAt, &finishedAt); err != nil {
		return DeployTask{}, err
	}
	var err error
	if t.CreatedAt, err = scanTime(createdAt); err != nil {
		return DeployTask{}, fmt.Errorf("scan task created_at: %w", err)
	}
	if t.UpdatedAt, err = scanTime(updatedAt); err != nil {
		return DeployTask{}, fmt.Errorf("scan task updated_at: %w", err)
	}
	if t.StartedAt, err = scanTimePtr(startedAt); err != nil {
		return DeployTask{}, fmt.Errorf("scan task started_at: %w", err)
	}
	if t.FinishedAt, err = scanTimePtr(finishedAt); err != nil {
		return DeployTask{}, fmt.Errorf("scan task finished_at: %w", err)
	}
	return t, nil
}

// ---- deploy_app_backup（v1.8，迁移 042）----

// DeployBackupRepo 实现 deploy_app_backup 表访问（SQL 仅本包）。
type DeployBackupRepo struct{ x Executor }

const backupCols = `id, project, task_id, file_path, size_bytes, has_data, has_database,
	status, created_by, created_at`

// Create 插入备份记录（发起时 status=running、file_path=NULL）。
func (r *DeployBackupRepo) Create(ctx context.Context, b DeployBackup) (int64, error) {
	now := formatTime(time.Now().UTC())
	var filePath any
	if b.FilePath != nil {
		filePath = *b.FilePath
	}
	res, err := r.x.ExecContext(ctx,
		`INSERT INTO deploy_app_backup (project, task_id, file_path, size_bytes, has_data,
		  has_database, status, created_by, created_at)
		 VALUES (?, ?, ?, 0, 0, 0, 'running', ?, ?)`,
		b.Project, b.TaskID, filePath, b.CreatedBy, now)
	if err != nil {
		return 0, wrapErr("backup create", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("store/quickdeploy: backup create last id: %w", err)
	}
	return id, nil
}

// GetByID 按 id 取单行；不存在 ErrBackupNotFound。
func (r *DeployBackupRepo) GetByID(ctx context.Context, id int64) (DeployBackup, error) {
	row := r.x.QueryRowContext(ctx, `SELECT `+backupCols+` FROM deploy_app_backup WHERE id = ?`, id)
	b, err := scanBackup(row)
	if errors.Is(err, sql.ErrNoRows) {
		return DeployBackup{}, ErrBackupNotFound
	}
	return b, wrapErr("backup get", err)
}

// GetByTaskID 按来源任务取单行（任务详情关联备份）；不存在 ErrBackupNotFound。
func (r *DeployBackupRepo) GetByTaskID(ctx context.Context, taskID int64) (DeployBackup, error) {
	row := r.x.QueryRowContext(ctx,
		`SELECT `+backupCols+` FROM deploy_app_backup WHERE task_id = ? ORDER BY id DESC LIMIT 1`, taskID)
	b, err := scanBackup(row)
	if errors.Is(err, sql.ErrNoRows) {
		return DeployBackup{}, ErrBackupNotFound
	}
	return b, wrapErr("backup get by task", err)
}

// List 备份记录清单（project? 筛选；created_at 倒序）。
func (r *DeployBackupRepo) List(ctx context.Context, project string) ([]DeployBackup, error) {
	q := `SELECT ` + backupCols + ` FROM deploy_app_backup`
	args := []any{}
	if project != "" {
		q += ` WHERE project = ?`
		args = append(args, project)
	}
	q += ` ORDER BY created_at DESC, id DESC`
	rows, err := r.x.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, wrapErr("backup list", err)
	}
	defer rows.Close()
	out := []DeployBackup{}
	for rows.Next() {
		b, err := scanBackup(rows)
		if err != nil {
			return nil, fmt.Errorf("store/quickdeploy: backup list scan: %w", err)
		}
		out = append(out, b)
	}
	return out, wrapErr("backup list rows", rows.Err())
}

// FinishSuccess 成功终态回写（任务终态与备份回写同事务由 Tx 保证）。
func (r *DeployBackupRepo) FinishSuccess(ctx context.Context, id int64, filePath string, size int64, hasData, hasDatabase bool) error {
	_, err := r.x.ExecContext(ctx,
		`UPDATE deploy_app_backup SET status = 'succeeded', file_path = ?, size_bytes = ?,
		  has_data = ?, has_database = ? WHERE id = ?`,
		filePath, size, boolInt(hasData), boolInt(hasDatabase), id)
	return wrapErr("backup finish success", err)
}

// FinishFailed 失败终态回写（file_path 保持 NULL）。
func (r *DeployBackupRepo) FinishFailed(ctx context.Context, id int64) error {
	_, err := r.x.ExecContext(ctx,
		`UPDATE deploy_app_backup SET status = 'failed', file_path = NULL WHERE id = ?`, id)
	return wrapErr("backup finish failed", err)
}

// Delete 删除记录；不存在 ErrBackupNotFound。
func (r *DeployBackupRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.x.ExecContext(ctx, `DELETE FROM deploy_app_backup WHERE id = ?`, id)
	if err != nil {
		return wrapErr("backup delete", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrBackupNotFound
	}
	return nil
}

// ListSucceeded 某应用的成功备份（created_at 倒序；保留策略轮转用）。
func (r *DeployBackupRepo) ListSucceeded(ctx context.Context, project string) ([]DeployBackup, error) {
	rows, err := r.x.QueryContext(ctx,
		`SELECT `+backupCols+` FROM deploy_app_backup
		 WHERE project = ? AND status = 'succeeded' ORDER BY created_at DESC, id DESC`, project)
	if err != nil {
		return nil, wrapErr("backup list succeeded", err)
	}
	defer rows.Close()
	out := []DeployBackup{}
	for rows.Next() {
		b, err := scanBackup(rows)
		if err != nil {
			return nil, fmt.Errorf("store/quickdeploy: backup list succeeded scan: %w", err)
		}
		out = append(out, b)
	}
	return out, wrapErr("backup list succeeded rows", rows.Err())
}

// FailRunningAll 重启恢复：仍在 running 的备份记录置 failed。
func (r *DeployBackupRepo) FailRunningAll(ctx context.Context) (int64, error) {
	res, err := r.x.ExecContext(ctx,
		`UPDATE deploy_app_backup SET status = 'failed' WHERE status = 'running'`)
	if err != nil {
		return 0, wrapErr("backup fail running all", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

func scanBackup(row interface{ Scan(...any) error }) (DeployBackup, error) {
	var b DeployBackup
	var filePath sql.NullString
	var hasData, hasDatabase int64
	var createdAt any
	if err := row.Scan(&b.ID, &b.Project, &b.TaskID, &filePath, &b.SizeBytes,
		&hasData, &hasDatabase, &b.Status, &b.CreatedBy, &createdAt); err != nil {
		return DeployBackup{}, err
	}
	if filePath.Valid {
		v := filePath.String
		b.FilePath = &v
	}
	b.HasData = hasData != 0
	b.HasDatabase = hasDatabase != 0
	var err error
	if b.CreatedAt, err = scanTime(createdAt); err != nil {
		return DeployBackup{}, fmt.Errorf("scan backup created_at: %w", err)
	}
	return b, nil
}
