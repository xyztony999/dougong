// Package monitoring 存储层：监控模块的持久化设施。监控指标本身零持久化
// （ADR-014 环形缓冲在内存），本包只承载**用户级视图偏好**（迁移 028 user_pref；
// 首个消费者=监控概览卡片布局，d0-clarification-monitoring-layout-2026-12-10.md）。
package monitoring

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// PrefRepo 用户偏好仓库（user_pref 表）：按 (user_id, pref_key) 隔离；值为 JSON
// 文本（形状与大小由服务层校验）；用户删除随 panel_user 级联清理。
type PrefRepo struct {
	db *sql.DB
}

// NewPrefRepo 构造仓库。
func NewPrefRepo(db *sql.DB) *PrefRepo { return &PrefRepo{db: db} }

// GetPref 读取一条偏好；不存在返回 (\"\", false, nil)。
func (r *PrefRepo) GetPref(ctx context.Context, userID int64, key string) (string, bool, error) {
	const q = `SELECT value FROM user_pref WHERE user_id = ? AND pref_key = ?`
	var v string
	err := r.db.QueryRowContext(ctx, q, userID, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("store/monitoring: get pref: %w", err)
	}
	return v, true, nil
}

// PutPref 写入（upsert）一条偏好并刷新 updated_at（UTC RFC3339，001 时间口径）。
func (r *PrefRepo) PutPref(ctx context.Context, userID int64, key, value string) error {
	const q = `INSERT INTO user_pref (user_id, pref_key, value, updated_at) VALUES (?, ?, ?, ?)
		ON CONFLICT(user_id, pref_key)
		DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`
	_, err := r.db.ExecContext(ctx, q, userID, key, value, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("store/monitoring: put pref: %w", err)
	}
	return nil
}
