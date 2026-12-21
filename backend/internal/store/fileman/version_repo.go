package fileman

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// FileVersionRepo 实现 file_version 表访问（api-file-manager.md v1.3 §4.4
// 仓储契约；SQL 清单 #8~#12/#14，全参数化）。
type FileVersionRepo struct{ x Executor }

// NewFileVersionRepo 构造绑定给定执行器的版本仓储。
func NewFileVersionRepo(x Executor) *FileVersionRepo { return &FileVersionRepo{x: x} }

const fileVersionCols = `id, file_path, size, storage_relpath, operator_id, operator_name, created_at`

// Insert 写入版本快照行（SQL #8），回填 ID。
func (r *FileVersionRepo) Insert(ctx context.Context, v *FileVersion) error {
	var opID any
	if v.OperatorID != nil {
		opID = *v.OperatorID
	}
	at := v.CreatedAt
	if at.IsZero() {
		at = time.Now().UTC()
	}
	res, err := r.x.ExecContext(ctx,
		`INSERT INTO file_version (file_path, size, storage_relpath, operator_id, operator_name, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		v.FilePath, v.Size, v.StorageRelpath, opID, v.OperatorName, formatTime(at))
	if err != nil {
		return wrapErr("file version insert", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("store/fileman: file version last id: %w", err)
	}
	v.ID = id
	v.CreatedAt = at
	return nil
}

// GetByID 按 id 读取版本记录；不存在返回包装后的 sql.ErrNoRows。
func (r *FileVersionRepo) GetByID(ctx context.Context, id int64) (FileVersion, error) {
	row := r.x.QueryRowContext(ctx, `SELECT `+fileVersionCols+` FROM file_version WHERE id = ?`, id)
	v, err := scanFileVersion(row)
	return v, wrapErr("file version get by id", err)
}

// ListByPath 按文件列版本（SQL #9：created_at DESC, id DESC）。
func (r *FileVersionRepo) ListByPath(ctx context.Context, filePath string) ([]FileVersion, error) {
	rows, err := r.x.QueryContext(ctx,
		`SELECT `+fileVersionCols+` FROM file_version WHERE file_path = ?
		 ORDER BY created_at DESC, id DESC`, filePath)
	if err != nil {
		return nil, wrapErr("file version list by path", err)
	}
	return scanFileVersions(rows, "file version list by path")
}

// ListAll 全表版本（按 created_at ASC, id ASC 最旧在前；裁剪消费）。
func (r *FileVersionRepo) ListAll(ctx context.Context) ([]FileVersion, error) {
	rows, err := r.x.QueryContext(ctx,
		`SELECT `+fileVersionCols+` FROM file_version ORDER BY created_at ASC, id ASC`)
	if err != nil {
		return nil, wrapErr("file version list all", err)
	}
	return scanFileVersions(rows, "file version list all")
}

// Oldest 取最旧的 limit 条（SQL #10；全局容量裁剪消费）。
func (r *FileVersionRepo) Oldest(ctx context.Context, limit int) ([]FileVersion, error) {
	if limit <= 0 {
		return nil, nil
	}
	rows, err := r.x.QueryContext(ctx,
		`SELECT `+fileVersionCols+` FROM file_version ORDER BY created_at ASC, id ASC LIMIT ?`, limit)
	if err != nil {
		return nil, wrapErr("file version oldest", err)
	}
	return scanFileVersions(rows, "file version oldest")
}

// UpdatePath 路径精确跟随（SQL #12 首句；rename 单文件）。
func (r *FileVersionRepo) UpdatePath(ctx context.Context, oldPath, newPath string) error {
	_, err := r.x.ExecContext(ctx,
		`UPDATE file_version SET file_path = ? WHERE file_path = ?`, newPath, oldPath)
	return wrapErr("file version update path", err)
}

// UpdatePathPrefix 目录移动路径前缀跟随（SQL #12 次句：newPrefix || substr(file_path, len(oldPrefix)+1)）。
func (r *FileVersionRepo) UpdatePathPrefix(ctx context.Context, oldPrefix, newPrefix string) error {
	sep := string(filepath.Separator)
	if err := r.UpdatePath(ctx, oldPrefix, newPrefix); err != nil {
		return err
	}
	pattern := escapeLike(oldPrefix) + sep + "%"
	_, err := r.x.ExecContext(ctx,
		`UPDATE file_version SET file_path = ? || substr(file_path, ?) WHERE file_path LIKE ? ESCAPE '!'`,
		newPrefix, len(oldPrefix)+1, pattern)
	return wrapErr("file version update path prefix", err)
}

// DeleteByID 删除单条版本记录（裁剪/清理删除内容文件后调用）。
func (r *FileVersionRepo) DeleteByID(ctx context.Context, id int64) error {
	_, err := r.x.ExecContext(ctx, `DELETE FROM file_version WHERE id = ?`, id)
	return wrapErr("file version delete by id", err)
}

// ListByPathPrefix 列出 file_path 等于 prefix 或位于其下的版本（目录清理用）。
func (r *FileVersionRepo) ListByPathPrefix(ctx context.Context, prefix string) ([]FileVersion, error) {
	all, err := r.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]FileVersion, 0)
	for _, v := range all {
		if sameOrUnder(v.FilePath, prefix) {
			out = append(out, v)
		}
	}
	return out, nil
}

// DeleteByPathPrefix 删除 file_path 等于 prefix 或位于其下的版本记录
// （SQL #11 次句语义；先删内容文件后调用，I-13）。
func (r *FileVersionRepo) DeleteByPathPrefix(ctx context.Context, prefix string) (int64, error) {
	sep := string(filepath.Separator)
	pattern := escapeLike(prefix) + sep + "%"
	res, err := r.x.ExecContext(ctx,
		`DELETE FROM file_version WHERE file_path = ? OR file_path LIKE ? ESCAPE '!'`, prefix, pattern)
	if err != nil {
		return 0, wrapErr("file version delete by path prefix", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("store/fileman: file version delete rows: %w", err)
	}
	return n, nil
}

// SumSize 全表版本内容总字节数（SQL #14）。
func (r *FileVersionRepo) SumSize(ctx context.Context) (int64, error) {
	var total int64
	if err := r.x.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(size),0) FROM file_version`).Scan(&total); err != nil {
		return 0, wrapErr("file version sum size", err)
	}
	return total, nil
}

// Count 全表版本条数（SQL #14）。
func (r *FileVersionRepo) Count(ctx context.Context) (int64, error) {
	var n int64
	if err := r.x.QueryRowContext(ctx, `SELECT COUNT(*) FROM file_version`).Scan(&n); err != nil {
		return 0, wrapErr("file version count", err)
	}
	return n, nil
}

func scanFileVersion(row interface{ Scan(...any) error }) (FileVersion, error) {
	var v FileVersion
	var opID sql.NullInt64
	var createdAt any
	if err := row.Scan(&v.ID, &v.FilePath, &v.Size, &v.StorageRelpath, &opID, &v.OperatorName, &createdAt); err != nil {
		return FileVersion{}, err
	}
	if opID.Valid {
		id := opID.Int64
		v.OperatorID = &id
	}
	t, err := scanTime(createdAt)
	if err != nil {
		return FileVersion{}, fmt.Errorf("scan file_version created_at: %w", err)
	}
	v.CreatedAt = t
	return v, nil
}

func scanFileVersions(rows *sql.Rows, op string) ([]FileVersion, error) {
	defer func() { _ = rows.Close() }()
	var out []FileVersion
	for rows.Next() {
		v, err := scanFileVersion(rows)
		if err != nil {
			return nil, fmt.Errorf("store/fileman: %s scan: %w", op, err)
		}
		out = append(out, v)
	}
	return out, wrapErr(op+" rows", rows.Err())
}

// sameOrUnder path 是否等于 ancestor 或位于其下（路径前缀判定）。
func sameOrUnder(path, ancestor string) bool {
	anc := filepath.Clean(ancestor)
	p := filepath.Clean(path)
	if p == anc {
		return true
	}
	return strings.HasPrefix(p, anc+string(filepath.Separator))
}

// escapeLike 转义 LIKE 通配符（ESCAPE '!' 口径）。
func escapeLike(s string) string {
	s = strings.ReplaceAll(s, "!", "!!")
	s = strings.ReplaceAll(s, "%", "!%")
	s = strings.ReplaceAll(s, "_", "!_")
	return s
}

// ---- file_version_setting 单行配置（id=1） ----

// FileVersionSettingRepo 读写 file_version_setting 单行表（api §4.4 SQL #13）。
type FileVersionSettingRepo struct{ x Executor }

// NewFileVersionSettingRepo 构造绑定给定执行器的设置仓储。
func NewFileVersionSettingRepo(x Executor) *FileVersionSettingRepo {
	return &FileVersionSettingRepo{x: x}
}

// Get 读取单行；行不存在返回包装的 sql.ErrNoRows。
func (r *FileVersionSettingRepo) Get(ctx context.Context) (FileVersionSetting, error) {
	var s FileVersionSetting
	var updatedAt any
	err := r.x.QueryRowContext(ctx,
		`SELECT keep_per_file, capacity_bytes, updated_at FROM file_version_setting WHERE id = 1`).
		Scan(&s.KeepPerFile, &s.CapacityBytes, &updatedAt)
	if err != nil {
		return FileVersionSetting{}, wrapErr("file version setting get", err)
	}
	t, err := scanTime(updatedAt)
	if err != nil {
		return FileVersionSetting{}, wrapErr("file version setting updated_at", err)
	}
	s.UpdatedAt = t
	return s, nil
}

// GetOrDefault 读取单行；不存在时返回默认值（keep=20/capacity=512MiB）。
func (r *FileVersionSettingRepo) GetOrDefault(ctx context.Context, defKeep int, defCap int64) (FileVersionSetting, error) {
	s, err := r.Get(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return FileVersionSetting{KeepPerFile: defKeep, CapacityBytes: defCap}, nil
		}
		return FileVersionSetting{}, err
	}
	return s, nil
}

// EnsureSingleton 启动幂等写入默认单行（INSERT OR IGNORE；不覆盖用户已改值）。
func (r *FileVersionSettingRepo) EnsureSingleton(ctx context.Context, keep int, capacity int64, at time.Time) error {
	_, err := r.x.ExecContext(ctx,
		`INSERT OR IGNORE INTO file_version_setting (id, keep_per_file, capacity_bytes, updated_at)
		 VALUES (1, ?, ?, ?)`, keep, capacity, formatTime(at))
	return wrapErr("file version setting ensure", err)
}

// Upsert 保存设置（先 UPDATE，未命中则 INSERT）。
func (r *FileVersionSettingRepo) Upsert(ctx context.Context, keep int, capacity int64, at time.Time) error {
	res, err := r.x.ExecContext(ctx,
		`UPDATE file_version_setting SET keep_per_file = ?, capacity_bytes = ?, updated_at = ? WHERE id = 1`,
		keep, capacity, formatTime(at))
	if err != nil {
		return wrapErr("file version setting update", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store/fileman: file version setting rows: %w", err)
	}
	if n > 0 {
		return nil
	}
	_, err = r.x.ExecContext(ctx,
		`INSERT INTO file_version_setting (id, keep_per_file, capacity_bytes, updated_at)
		 VALUES (1, ?, ?, ?)`, keep, capacity, formatTime(at))
	return wrapErr("file version setting insert", err)
}
