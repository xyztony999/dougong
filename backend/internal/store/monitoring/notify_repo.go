package monitoring

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// notify_repo.go 是告警通知仓储（迁移 038；api-monitoring.md v1.5 §4.5.5 /
// §4.6.5）：通知渠道 CRUD（聚合根 monitoring_notify_channel，机密列为整体加密
// 密文 BLOB）与发送记录追加 / 分页检索 / 30 天清理（monitoring_notify_log）。
// 发送记录对渠道与规则为写入时快照引用，渠道 / 规则删除不级联（I-11）。

var (
	// ErrNotifyChannelNotFound 渠道不存在（更新 / 删除 / 测试）。
	ErrNotifyChannelNotFound = errors.New("store/monitoring: notify channel not found")
	// ErrNotifyChannelNameTaken 渠道名称已存在（I-17，唯一约束）。
	ErrNotifyChannelNameTaken = errors.New("store/monitoring: notify channel name taken")
)

// NotifyChannel 是 monitoring_notify_channel 一行（secret_cipher 为密文，不外发）。
type NotifyChannel struct {
	ID            int64
	Name          string
	Type          string
	Enabled       bool
	RuleIDs       []int64
	NotifyRecover bool
	Config        string // JSON 非机密配置
	SecretCipher  []byte // 机密密文（AES-256-GCM）；nil=未设置
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// NotifyLog 是 monitoring_notify_log 一行（发送记录，只追加）。
type NotifyLog struct {
	ID           int64
	Kind         string
	ChannelID    int64
	ChannelName  string
	ChannelType  string
	RuleID       *int64
	RuleLabel    *string
	Status       string
	Attempts     int
	HTTPStatus   *int64
	ErrorSummary *string
	DurationMs   int64
	CreatedAt    time.Time
}

// NotifyLogFilter 是发送记录检索条件（全部可选）。
type NotifyLogFilter struct {
	ChannelID *int64
	Status    string
	Kind      string
	From      *time.Time
	To        *time.Time
}

// NotifyChannelRepo 通知渠道仓储。
type NotifyChannelRepo struct{ db *sql.DB }

// NotifyLogRepo 发送记录仓储。
type NotifyLogRepo struct{ db *sql.DB }

// NewNotifyChannelRepo 构造渠道仓储。
func NewNotifyChannelRepo(db *sql.DB) *NotifyChannelRepo { return &NotifyChannelRepo{db: db} }

// NewNotifyLogRepo 构造发送记录仓储。
func NewNotifyLogRepo(db *sql.DB) *NotifyLogRepo { return &NotifyLogRepo{db: db} }

// NotifyChannels 从偏好仓库的同一连接打开渠道仓储（main 只注入 PrefRepo）。
func (r *PrefRepo) NotifyChannels() *NotifyChannelRepo { return NewNotifyChannelRepo(r.db) }

// NotifyLogs 从偏好仓库的同一连接打开发送记录仓储。
func (r *PrefRepo) NotifyLogs() *NotifyLogRepo { return NewNotifyLogRepo(r.db) }

const notifyChannelCols = `id, name, type, enabled, rule_ids, notify_recover, config, secret_cipher, created_at, updated_at`

// List 按 id 升序返回全部渠道（上限 10，不分页）。
func (r *NotifyChannelRepo) List(ctx context.Context) ([]NotifyChannel, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT `+notifyChannelCols+` FROM monitoring_notify_channel ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("store/monitoring: list notify channels: %w", err)
	}
	defer rows.Close()
	out := []NotifyChannel{}
	for rows.Next() {
		ch, err := scanNotifyChannel(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, ch)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store/monitoring: list notify channels: %w", err)
	}
	return out, nil
}

// GetByID 按 id 取渠道；不存在返回 (nil, nil)（MON_009 由服务层判定）。
func (r *NotifyChannelRepo) GetByID(ctx context.Context, id int64) (*NotifyChannel, error) {
	row := r.db.QueryRowContext(ctx, `SELECT `+notifyChannelCols+` FROM monitoring_notify_channel WHERE id = ?`, id)
	ch, err := scanNotifyChannel(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &ch, nil
}

// GetByName 按名称取渠道（唯一性校验排除自身）；不存在返回 (nil, nil)。
func (r *NotifyChannelRepo) GetByName(ctx context.Context, name string) (*NotifyChannel, error) {
	row := r.db.QueryRowContext(ctx, `SELECT `+notifyChannelCols+` FROM monitoring_notify_channel WHERE name = ?`, name)
	ch, err := scanNotifyChannel(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &ch, nil
}

// Count 渠道数（上限 10 判定，SQL #8）。
func (r *NotifyChannelRepo) Count(ctx context.Context) (int, error) {
	var n int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM monitoring_notify_channel`).Scan(&n); err != nil {
		return 0, fmt.Errorf("store/monitoring: count notify channels: %w", err)
	}
	return n, nil
}

// Create 新增渠道并返回 id；名称唯一约束冲突 → ErrNotifyChannelNameTaken。
func (r *NotifyChannelRepo) Create(ctx context.Context, ch NotifyChannel, now time.Time) (int64, error) {
	ruleIDs, err := json.Marshal(nonNilIDs(ch.RuleIDs))
	if err != nil {
		return 0, fmt.Errorf("store/monitoring: marshal rule_ids: %w", err)
	}
	var cipher any
	if ch.SecretCipher != nil {
		cipher = ch.SecretCipher
	}
	ts := fmtDBTime(now)
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO monitoring_notify_channel (name, type, enabled, rule_ids, notify_recover, config, secret_cipher, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		ch.Name, ch.Type, boolInt(ch.Enabled), string(ruleIDs), boolInt(ch.NotifyRecover), ch.Config, cipher, ts, ts)
	if err != nil {
		if isUniqueErr(err) {
			return 0, ErrNotifyChannelNameTaken
		}
		return 0, fmt.Errorf("store/monitoring: create notify channel: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("store/monitoring: create notify channel id: %w", err)
	}
	return id, nil
}

// Update 覆盖渠道（名称 / 启用 / rule_ids / notify_recover / config / 密文 / updated_at；
// type 创建后不可改）。不存在 → ErrNotifyChannelNotFound；名称冲突 → ErrNotifyChannelNameTaken。
func (r *NotifyChannelRepo) Update(ctx context.Context, ch NotifyChannel, now time.Time) error {
	ruleIDs, err := json.Marshal(nonNilIDs(ch.RuleIDs))
	if err != nil {
		return fmt.Errorf("store/monitoring: marshal rule_ids: %w", err)
	}
	var cipher any
	if ch.SecretCipher != nil {
		cipher = ch.SecretCipher
	}
	res, err := r.db.ExecContext(ctx,
		`UPDATE monitoring_notify_channel
		 SET name = ?, enabled = ?, rule_ids = ?, notify_recover = ?, config = ?, secret_cipher = ?, updated_at = ?
		 WHERE id = ?`,
		ch.Name, boolInt(ch.Enabled), string(ruleIDs), boolInt(ch.NotifyRecover), ch.Config, cipher, fmtDBTime(now), ch.ID)
	if err != nil {
		if isUniqueErr(err) {
			return ErrNotifyChannelNameTaken
		}
		return fmt.Errorf("store/monitoring: update notify channel: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store/monitoring: update notify channel rows: %w", err)
	}
	if n == 0 {
		return ErrNotifyChannelNotFound
	}
	return nil
}

// Delete 删除渠道行（发送记录不级联，I-11）。不存在 → ErrNotifyChannelNotFound。
func (r *NotifyChannelRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM monitoring_notify_channel WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("store/monitoring: delete notify channel: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store/monitoring: delete notify channel rows: %w", err)
	}
	if n == 0 {
		return ErrNotifyChannelNotFound
	}
	return nil
}

// RemoveRuleFromChannels 从所有渠道的 rule_ids 移除指定规则标识（SQL #9，I-10）。
// 返回被更新的渠道数。供规则删除编排在调用方事务外单独调用（同库）。
func (r *NotifyChannelRepo) RemoveRuleFromChannels(ctx context.Context, ruleID int64, now time.Time) (int64, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, rule_ids FROM monitoring_notify_channel`)
	if err != nil {
		return 0, fmt.Errorf("store/monitoring: scan channels for rule unbind: %w", err)
	}
	type pair struct {
		id      int64
		ruleIDs []int64
	}
	var todo []pair
	for rows.Next() {
		var id int64
		var raw string
		if err := rows.Scan(&id, &raw); err != nil {
			rows.Close()
			return 0, fmt.Errorf("store/monitoring: scan channel rule_ids: %w", err)
		}
		ids := decodeRuleIDs(raw)
		if containsID(ids, ruleID) {
			todo = append(todo, pair{id: id, ruleIDs: removeID(ids, ruleID)})
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, fmt.Errorf("store/monitoring: scan channels for rule unbind: %w", err)
	}
	rows.Close()
	var n int64
	for _, p := range todo {
		b, err := json.Marshal(p.ruleIDs)
		if err != nil {
			return n, fmt.Errorf("store/monitoring: marshal rule_ids: %w", err)
		}
		if _, err := r.db.ExecContext(ctx,
			`UPDATE monitoring_notify_channel SET rule_ids = ?, updated_at = ? WHERE id = ?`,
			string(b), fmtDBTime(now), p.id); err != nil {
			return n, fmt.Errorf("store/monitoring: unbind rule from channel %d: %w", p.id, err)
		}
		n++
	}
	return n, nil
}

// DeleteAlertRuleAndUnbindChannels 规则删除编排（2.3，I-10）：同事务删除规则行
// 并从所有渠道 rule_ids 移除该标识（不阻断删除）。规则不存在 → ErrAlertRuleNotFound。
func (r *AlertRepo) DeleteAlertRuleAndUnbindChannels(ctx context.Context, id int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store/monitoring: begin rule delete: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, `DELETE FROM monitoring_alert_rule WHERE id = ?`, id)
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
	rows, err := tx.QueryContext(ctx, `SELECT id, rule_ids FROM monitoring_notify_channel`)
	if err != nil {
		return fmt.Errorf("store/monitoring: list channels for unbind: %w", err)
	}
	type pair struct {
		id      int64
		ruleIDs []int64
	}
	var todo []pair
	for rows.Next() {
		var cid int64
		var raw string
		if err := rows.Scan(&cid, &raw); err != nil {
			rows.Close()
			return fmt.Errorf("store/monitoring: scan channel rule_ids: %w", err)
		}
		ids := decodeRuleIDs(raw)
		if containsID(ids, id) {
			todo = append(todo, pair{id: cid, ruleIDs: removeID(ids, id)})
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("store/monitoring: scan channels for unbind: %w", err)
	}
	rows.Close()
	now := fmtDBTime(time.Now().UTC())
	for _, p := range todo {
		b, err := json.Marshal(p.ruleIDs)
		if err != nil {
			return fmt.Errorf("store/monitoring: marshal rule_ids: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE monitoring_notify_channel SET rule_ids = ?, updated_at = ? WHERE id = ?`,
			string(b), now, p.id); err != nil {
			return fmt.Errorf("store/monitoring: unbind rule from channel %d: %w", p.id, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store/monitoring: commit rule delete: %w", err)
	}
	return nil
}

// AppendLog 追加一条发送记录（SQL #10；只追加，无 UPDATE 路径）。
func (r *NotifyLogRepo) Append(ctx context.Context, l NotifyLog) (int64, error) {
	var ruleID, ruleLabel, httpStatus, errSummary any
	if l.RuleID != nil {
		ruleID = *l.RuleID
	}
	if l.RuleLabel != nil {
		ruleLabel = *l.RuleLabel
	}
	if l.HTTPStatus != nil {
		httpStatus = *l.HTTPStatus
	}
	if l.ErrorSummary != nil {
		errSummary = *l.ErrorSummary
	}
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO monitoring_notify_log
		 (kind, channel_id, channel_name, channel_type, rule_id, rule_label, status, attempts, http_status, error_summary, duration_ms, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		l.Kind, l.ChannelID, l.ChannelName, l.ChannelType, ruleID, ruleLabel, l.Status, l.Attempts,
		httpStatus, errSummary, l.DurationMs, fmtDBTime(l.CreatedAt))
	if err != nil {
		return 0, fmt.Errorf("store/monitoring: append notify log: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("store/monitoring: append notify log id: %w", err)
	}
	return id, nil
}

// Search 发送记录分页检索（SQL #11：channel_id? / status? / kind? / 时间窗，id 倒序）。
func (r *NotifyLogRepo) Search(ctx context.Context, f NotifyLogFilter, offset, limit int) ([]NotifyLog, int64, error) {
	conds := make([]string, 0, 5)
	args := make([]any, 0, 5)
	if f.ChannelID != nil {
		conds = append(conds, "channel_id = ?")
		args = append(args, *f.ChannelID)
	}
	if f.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, f.Status)
	}
	if f.Kind != "" {
		conds = append(conds, "kind = ?")
		args = append(args, f.Kind)
	}
	if f.From != nil {
		conds = append(conds, "created_at >= ?")
		args = append(args, fmtDBTime(*f.From))
	}
	if f.To != nil {
		conds = append(conds, "created_at <= ?")
		args = append(args, fmtDBTime(*f.To))
	}
	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}
	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM monitoring_notify_log`+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("store/monitoring: count notify logs: %w", err)
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, kind, channel_id, channel_name, channel_type, rule_id, rule_label, status, attempts,
		        http_status, error_summary, duration_ms, created_at
		 FROM monitoring_notify_log`+where+` ORDER BY id DESC LIMIT ? OFFSET ?`,
		append(append([]any{}, args...), limit, offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("store/monitoring: search notify logs: %w", err)
	}
	defer rows.Close()
	out := make([]NotifyLog, 0, limit)
	for rows.Next() {
		l, err := scanNotifyLog(rows.Scan)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, l)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("store/monitoring: search notify logs: %w", err)
	}
	return out, total, nil
}

// PurgeBefore 发送记录 30 天清理（SQL #12；不写审计）。
func (r *NotifyLogRepo) PurgeBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	res, err := r.db.ExecContext(ctx, `DELETE FROM monitoring_notify_log WHERE created_at < ?`, fmtDBTime(cutoff))
	if err != nil {
		return 0, fmt.Errorf("store/monitoring: purge notify logs: %w", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

func scanNotifyChannel(scan scanner) (NotifyChannel, error) {
	var ch NotifyChannel
	var enabled, recover int64
	var ruleRaw string
	var cipher []byte
	var created, updated any
	if err := scan(&ch.ID, &ch.Name, &ch.Type, &enabled, &ruleRaw, &recover, &ch.Config, &cipher, &created, &updated); err != nil {
		return NotifyChannel{}, err
	}
	ch.Enabled = enabled != 0
	ch.NotifyRecover = recover != 0
	ch.RuleIDs = decodeRuleIDs(ruleRaw)
	ch.SecretCipher = cipher
	var err error
	if ch.CreatedAt, err = flexTime(created); err != nil {
		return NotifyChannel{}, fmt.Errorf("store/monitoring: notify channel created_at: %w", err)
	}
	if ch.UpdatedAt, err = flexTime(updated); err != nil {
		return NotifyChannel{}, fmt.Errorf("store/monitoring: notify channel updated_at: %w", err)
	}
	return ch, nil
}

func scanNotifyLog(scan scanner) (NotifyLog, error) {
	var l NotifyLog
	var ruleID, httpStatus any
	var ruleLabel, errSummary any
	var created any
	if err := scan(&l.ID, &l.Kind, &l.ChannelID, &l.ChannelName, &l.ChannelType, &ruleID, &ruleLabel,
		&l.Status, &l.Attempts, &httpStatus, &errSummary, &l.DurationMs, &created); err != nil {
		return NotifyLog{}, fmt.Errorf("store/monitoring: scan notify log: %w", err)
	}
	l.RuleID = toInt64Ptr(ruleID)
	l.HTTPStatus = toInt64Ptr(httpStatus)
	l.RuleLabel = flexStringPtr(ruleLabel)
	l.ErrorSummary = flexStringPtr(errSummary)
	var err error
	if l.CreatedAt, err = flexTime(created); err != nil {
		return NotifyLog{}, fmt.Errorf("store/monitoring: notify log created_at: %w", err)
	}
	return l, nil
}

func toInt64Ptr(v any) *int64 {
	switch n := v.(type) {
	case int64:
		x := n
		return &x
	case int:
		x := int64(n)
		return &x
	case []byte:
		var x int64
		if _, err := fmt.Sscan(string(n), &x); err == nil {
			return &x
		}
	case string:
		var x int64
		if _, err := fmt.Sscan(n, &x); err == nil {
			return &x
		}
	}
	return nil
}

func decodeRuleIDs(raw string) []int64 {
	out := []int64{}
	if raw == "" {
		return out
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return []int64{}
	}
	if out == nil {
		out = []int64{}
	}
	return out
}

func nonNilIDs(ids []int64) []int64 {
	if ids == nil {
		return []int64{}
	}
	return ids
}

func containsID(ids []int64, id int64) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}

func removeID(ids []int64, id int64) []int64 {
	out := make([]int64, 0, len(ids))
	for _, v := range ids {
		if v != id {
			out = append(out, v)
		}
	}
	return out
}

func isUniqueErr(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}
