package migration

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// TaskRepo 实现 migration_task 表访问（api-migration.md §5.2 SQL #1~#9 全参数化；
// 动态筛选与分页全部走 ? 占位，无字符串拼接 SQL）。
type TaskRepo struct{ x Executor }

const taskCols = `id, action, status, source, requested_by, target_service, related_task_id,
	items, item_results, snapshot, cleanup_manifest, failed_stage, error, output_tail,
	created_at, updated_at, started_at, finished_at`

// Create 插入 pending 任务（SQL#1；与 started 审计同事务由调用方 TxStore 保证
// I-02；唯一部分索引冲突由 SQLite 拒绝并映射为 ErrStateConflict）。
func (r *TaskRepo) Create(ctx context.Context, t Task) (int64, error) {
	now := t.CreatedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}
	items, err := marshalItems(t.Items)
	if err != nil {
		return 0, fmt.Errorf("store/migration: marshal items: %w", err)
	}
	status := t.Status
	if status == "" {
		status = StatusPending
	}
	source := t.Source
	if source == "" {
		source = SourceWeb
	}
	res, err := r.x.ExecContext(ctx,
		`INSERT INTO migration_task (action, status, source, requested_by, target_service,
		 related_task_id, items, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.Action, status, source, t.RequestedBy, strPtrArg(t.TargetService),
		int64PtrArg(t.RelatedTaskID), items,
		formatTime(now), formatTime(now))
	if err != nil {
		if isInflightConflict(err) {
			return 0, ErrStateConflict
		}
		return 0, fmt.Errorf("store/migration: task create: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("store/migration: task create last id: %w", err)
	}
	return id, nil
}

// GetByID 按 id 取单行（SQL#2）；不存在返回 ErrNotFound（→ MIG_005）。
func (r *TaskRepo) GetByID(ctx context.Context, id int64) (Task, error) {
	row := r.x.QueryRowContext(ctx,
		`SELECT `+taskCols+` FROM migration_task WHERE id = ?`, id)
	t, err := scanTask(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Task{}, ErrNotFound
	}
	if err != nil {
		return Task{}, fmt.Errorf("store/migration: task get by id: %w", err)
	}
	return t, nil
}

// List 筛选分页清单（SQL#3/#4：action/status 可选筛选 + created_at DESC, id DESC）。
func (r *TaskRepo) List(ctx context.Context, f Filter) ([]Task, int64, error) {
	var total int64
	if err := r.x.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM migration_task WHERE (? = '' OR action = ?) AND (? = '' OR status = ?)`,
		f.Action, f.Action, f.Status, f.Status).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("store/migration: task count: %w", err)
	}
	rows, err := r.x.QueryContext(ctx,
		`SELECT `+taskCols+` FROM migration_task
		 WHERE (? = '' OR action = ?) AND (? = '' OR status = ?)
		 ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`,
		f.Action, f.Action, f.Status, f.Status, f.Limit, f.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("store/migration: task list: %w", err)
	}
	defer rows.Close()
	out := make([]Task, 0)
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("store/migration: task list scan: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("store/migration: task list rows: %w", err)
	}
	return out, total, nil
}

// InFlight 当前在途任务（SQL#5：status IN ('pending','running')；I-01 全机互斥
// 判定——在创建事务内调用，SQLite 单连接写串行保证原子）。
func (r *TaskRepo) InFlight(ctx context.Context) (*Task, error) {
	row := r.x.QueryRowContext(ctx,
		`SELECT `+taskCols+` FROM migration_task
		 WHERE status IN ('pending','running') ORDER BY id DESC LIMIT 1`)
	t, err := scanTask(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store/migration: task in-flight: %w", err)
	}
	return &t, nil
}

// MarkRunning 执行开始（SQL#6：pending→running，条件更新防重复执行 I-07）。
func (r *TaskRepo) MarkRunning(ctx context.Context, id int64, at time.Time) error {
	res, err := r.x.ExecContext(ctx,
		`UPDATE migration_task SET status = 'running', started_at = ?, updated_at = ?
		 WHERE id = ? AND status = 'pending'`, formatTime(at), formatTime(at), id)
	if err != nil {
		return fmt.Errorf("store/migration: task mark running: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrStateConflict
	}
	return nil
}

// Finish 终态定格（SQL#7：running→终态 + item_results/snapshot/cleanup_manifest/
// failed_stage/error/output_tail/finished_at；与 finished 审计同事务 I-03；
// 条件 WHERE status='running' 保证终态不可逆 I-07）。
func (r *TaskRepo) Finish(ctx context.Context, id int64, p FinishPayload) error {
	results, err := marshalResults(p.ItemResults)
	if err != nil {
		return fmt.Errorf("store/migration: marshal item_results: %w", err)
	}
	snapshot, err := marshalSnapshot(p.Snapshot)
	if err != nil {
		return fmt.Errorf("store/migration: marshal snapshot: %w", err)
	}
	manifest, err := marshalManifest(p.CleanupManifest)
	if err != nil {
		return fmt.Errorf("store/migration: marshal cleanup_manifest: %w", err)
	}
	at := p.FinishedAt
	if at.IsZero() {
		at = time.Now().UTC()
	}
	res, err := r.x.ExecContext(ctx,
		`UPDATE migration_task SET status = ?, item_results = ?, snapshot = ?, cleanup_manifest = ?,
		 failed_stage = ?, error = ?, output_tail = ?, finished_at = ?, updated_at = ?
		 WHERE id = ? AND status = 'running'`,
		p.Status, results, snapshot, manifest, p.FailedStage, p.Error, p.OutputTail,
		formatTime(at), formatTime(at), id)
	if err != nil {
		return fmt.Errorf("store/migration: task finish: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrStateConflict
	}
	return nil
}

// FindFollowUp 最新后续任务（SQL#9：related_task_id=? AND action=?；用于
// followUpTaskId/followUpDone/rollbackable 派生 I-10）；无则返回 nil。
func (r *TaskRepo) FindFollowUp(ctx context.Context, sourceTaskID int64, action string) (*Task, error) {
	row := r.x.QueryRowContext(ctx,
		`SELECT `+taskCols+` FROM migration_task
		 WHERE related_task_id = ? AND action = ? ORDER BY id DESC LIMIT 1`, sourceTaskID, action)
	t, err := scanTask(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store/migration: find follow-up: %w", err)
	}
	return &t, nil
}

// ListByStatus 按状态列出任务（启动恢复扫描 running 任务 / 遗留 pending 用）。
func (r *TaskRepo) ListByStatus(ctx context.Context, status string) ([]Task, error) {
	rows, err := r.x.QueryContext(ctx,
		`SELECT `+taskCols+` FROM migration_task WHERE status = ? ORDER BY id ASC`, status)
	if err != nil {
		return nil, fmt.Errorf("store/migration: list by status: %w", err)
	}
	defer rows.Close()
	out := make([]Task, 0)
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, fmt.Errorf("store/migration: list by status scan: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store/migration: list by status rows: %w", err)
	}
	return out, nil
}

// RecoverOne 启动恢复单任务（SQL#8 语义：running→failed，failed_stage=interrupted，
// error=面板重启中断；条件更新仅影响仍在 running 的行）。
func (r *TaskRepo) RecoverOne(ctx context.Context, id int64, at time.Time, reason string) error {
	res, err := r.x.ExecContext(ctx,
		`UPDATE migration_task SET status = 'failed', failed_stage = 'interrupted', error = ?,
		 finished_at = ?, updated_at = ? WHERE id = ? AND status = 'running'`,
		reason, formatTime(at), formatTime(at), id)
	if err != nil {
		return fmt.Errorf("store/migration: recover one: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrStateConflict
	}
	return nil
}

// RecoverPendingOne 启动恢复遗留 pending 任务（工单创建后进程崩溃遗留；与
// env-mgmt A-P45 先例同构，防全机互斥死锁；error=面板重启中断）。
func (r *TaskRepo) RecoverPendingOne(ctx context.Context, id int64, at time.Time, reason string) error {
	res, err := r.x.ExecContext(ctx,
		`UPDATE migration_task SET status = 'failed', failed_stage = 'interrupted', error = ?,
		 finished_at = ?, updated_at = ? WHERE id = ? AND status = 'pending'`,
		reason, formatTime(at), formatTime(at), id)
	if err != nil {
		return fmt.Errorf("store/migration: recover pending one: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrStateConflict
	}
	return nil
}

// RecoverInFlightOnStart 启动扫描批量恢复 running 任务（SQL#8：running→failed
// error=面板重启中断，failed_stage=interrupted），返回影响条数（契约
// MigrationTaskRepo.RecoverInFlightOnStart）。
func (r *TaskRepo) RecoverInFlightOnStart(ctx context.Context, at time.Time, reason string) (int, error) {
	res, err := r.x.ExecContext(ctx,
		`UPDATE migration_task SET status = 'failed', failed_stage = 'interrupted', error = ?,
		 finished_at = ?, updated_at = ? WHERE status = 'running'`,
		reason, formatTime(at), formatTime(at))
	if err != nil {
		return 0, fmt.Errorf("store/migration: recover in-flight on start: %w", err)
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

// LatestSucceededSwitch 该目标服务最近一次成功的 switch_standard 任务（switch/
// rollback 前置校验）；无则返回 nil。
func (r *TaskRepo) LatestSucceededSwitch(ctx context.Context, service string) (*Task, error) {
	row := r.x.QueryRowContext(ctx,
		`SELECT `+taskCols+` FROM migration_task
		 WHERE action = ? AND status = 'succeeded' AND target_service = ?
		 ORDER BY id DESC LIMIT 1`, ActionSwitchStandard, service)
	t, err := scanTask(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store/migration: latest succeeded switch: %w", err)
	}
	return &t, nil
}

// ---- JSON 列编解码与扫描 ----

func marshalItems(items []TaskItem) (string, error) {
	if len(items) == 0 {
		return "[]", nil
	}
	b, err := json.Marshal(items)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func marshalResults(results []ItemResult) (string, error) {
	if len(results) == 0 {
		return "[]", nil
	}
	b, err := json.Marshal(results)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func marshalSnapshot(s *Snapshot) (string, error) {
	if s == nil {
		return "", nil
	}
	if s.Files == nil {
		s.Files = []SnapshotFile{}
	}
	b, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func marshalManifest(m *CleanupManifest) (string, error) {
	if m == nil {
		return "", nil
	}
	if m.Entries == nil {
		m.Entries = []CleanupManifestEntry{}
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func scanTask(row interface{ Scan(...any) error }) (Task, error) {
	var t Task
	var targetService, itemsRaw, resultsRaw, snapshotRaw, manifestRaw sql.NullString
	var relatedID sql.NullInt64
	var startedAt, finishedAt any
	var createdAt, updatedAt any
	if err := row.Scan(&t.ID, &t.Action, &t.Status, &t.Source, &t.RequestedBy,
		&targetService, &relatedID, &itemsRaw, &resultsRaw, &snapshotRaw, &manifestRaw,
		&t.FailedStage, &t.Error, &t.OutputTail, &createdAt, &updatedAt, &startedAt, &finishedAt); err != nil {
		return Task{}, err
	}
	if targetService.Valid {
		v := targetService.String
		t.TargetService = &v
	}
	if relatedID.Valid {
		v := relatedID.Int64
		t.RelatedTaskID = &v
	}
	if itemsRaw.Valid && itemsRaw.String != "" {
		if err := json.Unmarshal([]byte(itemsRaw.String), &t.Items); err != nil {
			return Task{}, fmt.Errorf("scan items: %w", err)
		}
	}
	if t.Items == nil {
		t.Items = []TaskItem{}
	}
	if resultsRaw.Valid && resultsRaw.String != "" {
		if err := json.Unmarshal([]byte(resultsRaw.String), &t.ItemResults); err != nil {
			return Task{}, fmt.Errorf("scan item_results: %w", err)
		}
	}
	if t.ItemResults == nil {
		t.ItemResults = []ItemResult{}
	}
	if snapshotRaw.Valid && snapshotRaw.String != "" {
		var s Snapshot
		if err := json.Unmarshal([]byte(snapshotRaw.String), &s); err != nil {
			return Task{}, fmt.Errorf("scan snapshot: %w", err)
		}
		if s.Files == nil {
			s.Files = []SnapshotFile{}
		}
		t.Snapshot = &s
	}
	if manifestRaw.Valid && manifestRaw.String != "" {
		var m CleanupManifest
		if err := json.Unmarshal([]byte(manifestRaw.String), &m); err != nil {
			return Task{}, fmt.Errorf("scan cleanup_manifest: %w", err)
		}
		if m.Entries == nil {
			m.Entries = []CleanupManifestEntry{}
		}
		t.CleanupManifest = &m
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
		return t, nil
	case time.Time:
		return v.UTC(), nil
	case []byte:
		return scanTime(string(v))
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

func strPtrArg(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

func int64PtrArg(v *int64) any {
	if v == nil {
		return nil
	}
	return *v
}

func isInflightConflict(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint failed") && strings.Contains(msg, "idx_migration_task_inflight")
}
