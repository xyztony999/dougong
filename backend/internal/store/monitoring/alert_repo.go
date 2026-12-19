package monitoring

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ErrAlertRuleNotFound 更新或删除时目标行不存在。
var ErrAlertRuleNotFound = errors.New("store/monitoring: alert rule not found")

// AlertRule 是 monitoring_alert_rule 的一行（时间 UTC）。
type AlertRule struct {
	ID          int64
	Metric      string
	Threshold   float64
	DurationMin int
	Enabled     bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// AlertRepo 告警规则仓库（迁移 030）。事件不落库。
type AlertRepo struct {
	db *sql.DB
}

// NewAlertRepo 构造仓库。
func NewAlertRepo(db *sql.DB) *AlertRepo { return &AlertRepo{db: db} }

// AlertRepo 从偏好仓库的同一连接打开告警规则仓库（main 只注入 PrefRepo）。
func (r *PrefRepo) AlertRepo() *AlertRepo { return NewAlertRepo(r.db) }

// SharedDB 返回连接，供同库审计写入（不另开库）。
func (r *PrefRepo) SharedDB() *sql.DB { return r.db }

// ListAlertRules 按 id 升序返回全部规则。
func (r *AlertRepo) ListAlertRules(ctx context.Context) ([]AlertRule, error) {
	const q = `SELECT id, metric, threshold, duration_minutes, enabled, created_at, updated_at
		FROM monitoring_alert_rule ORDER BY id`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("store/monitoring: list alert rules: %w", err)
	}
	defer rows.Close()
	out := []AlertRule{}
	for rows.Next() {
		rule, err := scanAlertRule(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, rule)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store/monitoring: list alert rules: %w", err)
	}
	return out, nil
}

// InsertAlertRule 新增一条规则并返回落库后的行。
func (r *AlertRepo) InsertAlertRule(ctx context.Context, metric string, threshold float64, durationMin int, enabled bool) (AlertRule, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO monitoring_alert_rule (metric, threshold, duration_minutes, enabled, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		metric, threshold, durationMin, boolInt(enabled), now, now)
	if err != nil {
		return AlertRule{}, fmt.Errorf("store/monitoring: insert alert rule: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return AlertRule{}, fmt.Errorf("store/monitoring: insert alert rule id: %w", err)
	}
	ts, err := time.Parse(time.RFC3339, now)
	if err != nil {
		return AlertRule{}, err
	}
	return AlertRule{
		ID: id, Metric: metric, Threshold: threshold, DurationMin: durationMin,
		Enabled: enabled, CreatedAt: ts, UpdatedAt: ts,
	}, nil
}

// UpdateAlertRule 按 id 覆盖规则。不存在返回 ErrAlertRuleNotFound。
func (r *AlertRepo) UpdateAlertRule(ctx context.Context, id int64, metric string, threshold float64, durationMin int, enabled bool) error {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := r.db.ExecContext(ctx,
		`UPDATE monitoring_alert_rule
		 SET metric = ?, threshold = ?, duration_minutes = ?, enabled = ?, updated_at = ?
		 WHERE id = ?`,
		metric, threshold, durationMin, boolInt(enabled), now, id)
	if err != nil {
		return fmt.Errorf("store/monitoring: update alert rule: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store/monitoring: update alert rule rows: %w", err)
	}
	if n == 0 {
		return ErrAlertRuleNotFound
	}
	return nil
}

// DeleteAlertRule 按 id 删除。不存在返回 ErrAlertRuleNotFound。
func (r *AlertRepo) DeleteAlertRule(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM monitoring_alert_rule WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("store/monitoring: delete alert rule: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store/monitoring: delete alert rule rows: %w", err)
	}
	if n == 0 {
		return ErrAlertRuleNotFound
	}
	return nil
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

type scanner func(dest ...any) error

func scanAlertRule(scan scanner) (AlertRule, error) {
	var rule AlertRule
	var enabled int64
	var created, updated any
	if err := scan(&rule.ID, &rule.Metric, &rule.Threshold, &rule.DurationMin, &enabled, &created, &updated); err != nil {
		return AlertRule{}, fmt.Errorf("store/monitoring: scan alert rule: %w", err)
	}
	rule.Enabled = enabled != 0
	var err error
	if rule.CreatedAt, err = flexTime(created); err != nil {
		return AlertRule{}, fmt.Errorf("store/monitoring: alert created_at: %w", err)
	}
	if rule.UpdatedAt, err = flexTime(updated); err != nil {
		return AlertRule{}, fmt.Errorf("store/monitoring: alert updated_at: %w", err)
	}
	return rule, nil
}

func flexTime(v any) (time.Time, error) {
	switch t := v.(type) {
	case time.Time:
		return t.UTC(), nil
	case string:
		return time.Parse(time.RFC3339, t)
	case []byte:
		return time.Parse(time.RFC3339, string(t))
	default:
		return time.Time{}, fmt.Errorf("unsupported time type %T", v)
	}
}
