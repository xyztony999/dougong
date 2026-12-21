package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// RoleRepo 实现 role 表访问（api-account-auth.md v2.12 §4.5；SQL 只允许在
// store 包）。code=custom-<id> 在事务内先取序列生成再 INSERT（单一口径）。
type RoleRepo struct{ x Executor }

const roleCols = `id, code, name, description, permissions, created_by, created_at, updated_at`

func scanRole(row interface{ Scan(...any) error }) (Role, error) {
	var r Role
	var perms string
	var createdAt, updatedAt any
	if err := row.Scan(&r.ID, &r.Code, &r.Name, &r.Description, &perms, &r.CreatedBy, &createdAt, &updatedAt); err != nil {
		return Role{}, err
	}
	if err := json.Unmarshal([]byte(perms), &r.Permissions); err != nil {
		return Role{}, fmt.Errorf("store/auth: role permissions %q: %w", perms, err)
	}
	if r.Permissions == nil {
		r.Permissions = []string{}
	}
	var err error
	if r.CreatedAt, err = scanTime(createdAt); err != nil {
		return Role{}, fmt.Errorf("scan role created_at: %w", err)
	}
	if r.UpdatedAt, err = scanTime(updatedAt); err != nil {
		return Role{}, fmt.Errorf("scan role updated_at: %w", err)
	}
	return r, nil
}

// List 全部自定义角色（按 id 升序）。
func (r *RoleRepo) List(ctx context.Context) ([]Role, error) {
	rows, err := r.x.QueryContext(ctx, `SELECT `+roleCols+` FROM role ORDER BY id ASC`)
	if err != nil {
		return nil, wrapErr("role list", err)
	}
	defer closeRows(rows)
	var out []Role
	for rows.Next() {
		role, err := scanRole(rows)
		if err != nil {
			return nil, fmt.Errorf("role list scan: %w", err)
		}
		out = append(out, role)
	}
	return out, wrapErr("role list rows", rows.Err())
}

// GetByID 按主键取角色；不存在返回包装 sql.ErrNoRows。
func (r *RoleRepo) GetByID(ctx context.Context, id int64) (Role, error) {
	role, err := scanRole(r.x.QueryRowContext(ctx, `SELECT `+roleCols+` FROM role WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Role{}, fmt.Errorf("role id=%d: %w", id, sql.ErrNoRows)
	}
	return role, wrapErr("role get by id", err)
}

// GetByCode 按 code 取角色（custom-<id>）；不存在返回包装 sql.ErrNoRows。
func (r *RoleRepo) GetByCode(ctx context.Context, code string) (Role, error) {
	role, err := scanRole(r.x.QueryRowContext(ctx, `SELECT `+roleCols+` FROM role WHERE code = ?`, code))
	if errors.Is(err, sql.ErrNoRows) {
		return Role{}, fmt.Errorf("role code=%q: %w", code, sql.ErrNoRows)
	}
	return role, wrapErr("role get by code", err)
}

// Count 自定义角色总数（上限 50）。
func (r *RoleRepo) Count(ctx context.Context) (int64, error) {
	var n int64
	err := r.x.QueryRowContext(ctx, `SELECT COUNT(*) FROM role`).Scan(&n)
	return n, wrapErr("role count", err)
}

// NameExists 名称是否已被占用（大小写不敏感；excludeID>0 时排除自身）。
func (r *RoleRepo) NameExists(ctx context.Context, name string, excludeID int64) (bool, error) {
	var n int64
	err := r.x.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM role WHERE name = ? COLLATE NOCASE AND id != ?`, name, excludeID).Scan(&n)
	return n > 0, wrapErr("role name exists", err)
}

// Create 事务内先取序列生成 code（custom-<id>）再 INSERT（显式 id 与 code
// 同源；单一口径，api v2.12 §B / SQL#11）。
func (r *RoleRepo) Create(ctx context.Context, role Role, now time.Time) (Role, error) {
	var seq int64
	if err := r.x.QueryRowContext(ctx,
		`SELECT COALESCE((SELECT seq FROM sqlite_sequence WHERE name = 'role'), 0)`).Scan(&seq); err != nil {
		return Role{}, wrapErr("role next id", err)
	}
	id := seq + 1
	code := fmt.Sprintf("custom-%d", id)
	perms, err := json.Marshal(role.Permissions)
	if err != nil {
		return Role{}, fmt.Errorf("store/auth: role create permissions: %w", err)
	}
	if _, err := r.x.ExecContext(ctx,
		`INSERT INTO role (id, code, name, description, permissions, created_by, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, code, role.Name, role.Description, string(perms), role.CreatedBy,
		formatTime(now), formatTime(now)); err != nil {
		return Role{}, wrapErr("role create", err)
	}
	role.ID = id
	role.Code = code
	role.CreatedAt = now
	role.UpdatedAt = now
	return role, nil
}

// Update 更新角色名称/说明/权限集合与 updated_at。
func (r *RoleRepo) Update(ctx context.Context, role Role, now time.Time) error {
	perms, err := json.Marshal(role.Permissions)
	if err != nil {
		return fmt.Errorf("store/auth: role update permissions: %w", err)
	}
	_, err = r.x.ExecContext(ctx,
		`UPDATE role SET name = ?, description = ?, permissions = ?, updated_at = ? WHERE id = ?`,
		role.Name, role.Description, string(perms), formatTime(now), role.ID)
	return wrapErr("role update", err)
}

// Delete 物理删除角色（调用方前置使用人数校验）。
func (r *RoleRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.x.ExecContext(ctx, `DELETE FROM role WHERE id = ?`, id)
	return wrapErr("role delete", err)
}

// CountUsers 统计使用该自定义角色的用户数（SELECT COUNT(*) FROM panel_user
// WHERE custom_role_id=?）。
func (r *RoleRepo) CountUsers(ctx context.Context, roleID int64) (int64, error) {
	var n int64
	err := r.x.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM panel_user WHERE custom_role_id = ?`, roleID).Scan(&n)
	return n, wrapErr("role count users", err)
}
