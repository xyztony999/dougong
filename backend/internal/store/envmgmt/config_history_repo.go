package envmgmt

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ConfigHistoryRepo 实现 env_config_history 表访问（api §5.2 SQL #19~#22
// 全参数化；v1.12 配置历史快照，D-40）。php_version 空串与 NULL 归一为同一桶
// （COALESCE 比较）。
type ConfigHistoryRepo struct{ x Executor }

// Insert 写入一条快照（SQL #19）；php_version 空串落 NULL。
func (r *ConfigHistoryRepo) Insert(ctx context.Context, h ConfigHistory) (int64, error) {
	var pv any
	if h.PHPVersion != nil && *h.PHPVersion != "" {
		pv = *h.PHPVersion
	}
	now := h.SavedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}
	res, err := r.x.ExecContext(ctx,
		`INSERT INTO env_config_history (env_type, file_id, php_version, file_path,
		 content, size_bytes, sha256, source, saved_by, saved_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		h.EnvType, h.FileID, pv, h.FilePath, h.Content, h.SizeBytes, h.Sha256,
		h.Source, h.SavedBy, formatTime(now))
	if err != nil {
		return 0, wrapErr("config history insert", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("store/envmgmt: config history last id: %w", err)
	}
	return id, nil
}

// Trim 保留最近 keep 份、裁剪更旧记录（SQL #22；与 Insert 同一 DB 事务）。
func (r *ConfigHistoryRepo) Trim(ctx context.Context, envType, fileID, phpVersion string, keep int) error {
	if keep < 0 {
		keep = 0
	}
	_, err := r.x.ExecContext(ctx,
		`DELETE FROM env_config_history WHERE id IN (
		   SELECT id FROM env_config_history
		    WHERE env_type = ? AND file_id = ?
		      AND COALESCE(php_version,'') = COALESCE(?, '')
		    ORDER BY saved_at DESC, id DESC LIMIT -1 OFFSET ?)`,
		envType, fileID, phpVersion, keep)
	return wrapErr("config history trim", err)
}

// ListByFile 按「环境+文件+PHP 版本」查询最近 limit 条元数据（SQL #20，
// saved_at DESC, id DESC；不含 content）。
func (r *ConfigHistoryRepo) ListByFile(ctx context.Context, envType, fileID, phpVersion string, limit int) ([]ConfigHistoryMeta, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := r.x.QueryContext(ctx,
		`SELECT id, saved_at, saved_by, source, size_bytes, sha256
		   FROM env_config_history
		  WHERE env_type = ? AND file_id = ?
		    AND COALESCE(php_version,'') = COALESCE(?, '')
		  ORDER BY saved_at DESC, id DESC LIMIT ?`,
		envType, fileID, phpVersion, limit)
	if err != nil {
		return nil, wrapErr("config history list", err)
	}
	defer rows.Close()
	out := []ConfigHistoryMeta{}
	for rows.Next() {
		var m ConfigHistoryMeta
		var savedAt any
		if err := rows.Scan(&m.ID, &savedAt, &m.SavedBy, &m.Source, &m.SizeBytes, &m.Sha256); err != nil {
			return nil, fmt.Errorf("store/envmgmt: config history list scan: %w", err)
		}
		t, err := scanTime(savedAt)
		if err != nil {
			return nil, fmt.Errorf("store/envmgmt: config history saved_at: %w", err)
		}
		m.SavedAt = t
		out = append(out, m)
	}
	return out, wrapErr("config history list rows", rows.Err())
}

// GetContent 查询单版本内容（SQL #21；须属于所查环境+文件+PHP 版本，否则
// ErrConfigHistoryNotFound → ENV_019）。
func (r *ConfigHistoryRepo) GetContent(ctx context.Context, envType, fileID, phpVersion string, historyID int64) (ConfigHistory, error) {
	row := r.x.QueryRowContext(ctx,
		`SELECT id, env_type, file_id, php_version, file_path, content, size_bytes, sha256,
		        source, saved_by, saved_at
		   FROM env_config_history
		  WHERE id = ? AND env_type = ? AND file_id = ?
		    AND COALESCE(php_version,'') = COALESCE(?, '')`,
		historyID, envType, fileID, phpVersion)
	var h ConfigHistory
	var pv sql.NullString
	var savedAt any
	err := row.Scan(&h.ID, &h.EnvType, &h.FileID, &pv, &h.FilePath, &h.Content,
		&h.SizeBytes, &h.Sha256, &h.Source, &h.SavedBy, &savedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ConfigHistory{}, ErrConfigHistoryNotFound
	}
	if err != nil {
		return ConfigHistory{}, wrapErr("config history get content", err)
	}
	if pv.Valid {
		v := pv.String
		h.PHPVersion = &v
	}
	t, err := scanTime(savedAt)
	if err != nil {
		return ConfigHistory{}, fmt.Errorf("store/envmgmt: config history saved_at: %w", err)
	}
	h.SavedAt = t
	return h, nil
}
