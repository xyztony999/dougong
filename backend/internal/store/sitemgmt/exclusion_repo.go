package sitemgmt

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ErrExclusionNotFound 登记记录不存在（manage 幂等语义：影响 0 行 = restored
// false，service 层消费；本哨兵供 GetByID 类扩展使用）。
var ErrExclusionNotFound = errors.New("store/sitemgmt: site exclusion not found")

// SiteExclusion 对应 site_exclusion 表一行（v0.7 D-26，迁移 023）：移出管理
// 例外登记（无状态机、无聚合根守门；UNIQUE(source_file, server_names)）。
type SiteExclusion struct {
	ID          int64
	SourceFile  string
	ServerNames string // 归一化域名集合键（小写、排序、\x00 连接）
	CreatedAt   time.Time
}

// SiteExclusionRepo 实现 site_exclusion 登记表访问（api §4.2.1 仓储契约
// InsertIgnore/Delete/List/IsExcluded；§5.2 SQL #10~#12 全参数化——标识符
// 全部静态字面量，G-02；单语句读写，不与 nginx 操作同事务）。
type SiteExclusionRepo struct{ x Executor }

const exclusionCols = `id, source_file, server_names, created_at`

// InsertIgnore 幂等插入（SQL #10：INSERT OR IGNORE；UNIQUE 冲突即幂等成功）。
// 返回记录 id（新插入或既有行的 id）与是否已存在。
func (r *SiteExclusionRepo) InsertIgnore(ctx context.Context, e SiteExclusion) (int64, bool, error) {
	res, err := r.x.ExecContext(ctx,
		`INSERT OR IGNORE INTO site_exclusion(source_file, server_names, created_at) VALUES(?, ?, ?)`,
		e.SourceFile, e.ServerNames, formatTime(e.CreatedAt))
	if err != nil {
		return 0, false, wrapErr("exclusion insert ignore", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return 0, false, wrapErr("exclusion insert affected", err)
	}
	if affected > 0 {
		id, err := res.LastInsertId()
		if err != nil {
			return 0, false, wrapErr("exclusion insert last id", err)
		}
		return id, false, nil
	}
	// 已存在：取既有行 id（幂等返回同一 exclusionId，D-26）。
	row := r.x.QueryRowContext(ctx,
		`SELECT `+exclusionCols+` FROM site_exclusion WHERE source_file = ? AND server_names = ?`,
		e.SourceFile, e.ServerNames)
	got, err := scanExclusion(row)
	if err != nil {
		return 0, true, wrapErr("exclusion select existing", err)
	}
	return got.ID, true, nil
}

// Delete 删除登记（SQL #11；影响 0 行 = 记录已不存在，幂等成功由 service 呈现）。
func (r *SiteExclusionRepo) Delete(ctx context.Context, id int64) (int64, error) {
	res, err := r.x.ExecContext(ctx, `DELETE FROM site_exclusion WHERE id = ?`, id)
	if err != nil {
		return 0, wrapErr("exclusion delete", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return 0, wrapErr("exclusion delete affected", err)
	}
	return affected, nil
}

// List 全表清单（SQL #12：created_at 倒序——已移出清单呈现序）。
func (r *SiteExclusionRepo) List(ctx context.Context) ([]SiteExclusion, error) {
	rows, err := r.x.QueryContext(ctx,
		`SELECT `+exclusionCols+` FROM site_exclusion ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, wrapErr("exclusion list", err)
	}
	defer rows.Close()
	var out []SiteExclusion
	for rows.Next() {
		e, err := scanExclusion(rows)
		if err != nil {
			return nil, fmt.Errorf("store/sitemgmt: exclusion list scan: %w", err)
		}
		out = append(out, e)
	}
	return out, wrapErr("exclusion list rows", rows.Err())
}

// IsExcluded 命中判定（sourceFile + 归一化域名集合键；在管视图过滤用）。
func (r *SiteExclusionRepo) IsExcluded(ctx context.Context, sourceFile, serverNames string) bool {
	var n int
	err := r.x.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM site_exclusion WHERE source_file = ? AND server_names = ?`,
		sourceFile, serverNames).Scan(&n)
	if err != nil {
		return false // 查询失败按未登记处理（保守放行在管视图；错误已由 List 通道呈现）
	}
	return n > 0
}

// scanExclusion 统一行扫描（*sql.Row 与 *sql.Rows 共同满足）。
func scanExclusion(row interface{ Scan(...any) error }) (SiteExclusion, error) {
	var e SiteExclusion
	var createdAt any
	if err := row.Scan(&e.ID, &e.SourceFile, &e.ServerNames, &createdAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return SiteExclusion{}, ErrExclusionNotFound
		}
		return SiteExclusion{}, err
	}
	t, err := scanTime(createdAt)
	if err != nil {
		return SiteExclusion{}, fmt.Errorf("store/sitemgmt: scan exclusion created_at: %w", err)
	}
	e.CreatedAt = t
	return e, nil
}
