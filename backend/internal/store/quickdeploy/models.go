// Package quickdeploy 是 app-mgmt 一键部署应用目录的数据访问层
// （api-app-mgmt.md v1.7 §D，迁移 035）。quick_deploy_app 为本模块唯一持久化
// 对象（SQL 只允许出现在本包；不存任何密码，https 为 0/1 布尔，db_instance_id
// 弱引用无外键）。
package quickdeploy

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/dougong/dougong/internal/store"
)

// Executor 是 store.Executor 的别名（*sql.DB 与 *sql.Tx 共同满足）。
type Executor = store.Executor

// ErrNotFound 应用登记记录不存在（QD_007 语义）。
var ErrNotFound = errors.New("store/quickdeploy: quick deploy app not found")

// App 对应 quick_deploy_app 表一行（api §D；不含任何密码）。
type App struct {
	ID           int64
	Project      string
	TemplateID   string
	Directory    string
	HostPort     int
	Domain       string
	HTTPS        bool
	SiteID       string
	DBInstanceID *int64
	DBName       string
	DBUser       string
	CreatedBy    string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Store 聚合 quick_deploy_app 仓储。
type Store struct{ db *sql.DB }

// New 构造仓储聚合。
func New(db *sql.DB) *Store { return &Store{db: db} }

// App 返回已部署应用登记仓储。
func (s *Store) App() *AppRepo { return &AppRepo{x: s.db} }

// Create 委托给 AppRepo（供只注入 *Store 的调用方直接满足仓储接口）。
func (s *Store) Create(ctx context.Context, a App) (int64, error) {
	return s.App().Create(ctx, a)
}

// GetByProject 委托给 AppRepo。
func (s *Store) GetByProject(ctx context.Context, project string) (App, error) {
	return s.App().GetByProject(ctx, project)
}

// List 委托给 AppRepo。
func (s *Store) List(ctx context.Context) ([]App, error) {
	return s.App().List(ctx)
}

// DeleteByProject 委托给 AppRepo。
func (s *Store) DeleteByProject(ctx context.Context, project string) error {
	return s.App().DeleteByProject(ctx, project)
}

// AppRepo 实现 quick_deploy_app 表访问（全参数化；SQL 仅本包）。
type AppRepo struct{ x Executor }

// NewAppRepo 构造绑定给定执行器的仓储（供事务视图复用）。
func NewAppRepo(x Executor) *AppRepo { return &AppRepo{x: x} }

const appCols = `id, project, template_id, directory, host_port, domain, https, site_id,
	db_instance_id, db_name, db_user, created_by, created_at, updated_at`

// Create 插入已部署应用登记（project UNIQUE 冲突由调用方预查并兜底）。
func (r *AppRepo) Create(ctx context.Context, a App) (int64, error) {
	now := formatTime(time.Now().UTC())
	var dbInstanceID any
	if a.DBInstanceID != nil {
		dbInstanceID = *a.DBInstanceID
	}
	res, err := r.x.ExecContext(ctx,
		`INSERT INTO quick_deploy_app (project, template_id, directory, host_port, domain,
		  https, site_id, db_instance_id, db_name, db_user, created_by, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.Project, a.TemplateID, a.Directory, a.HostPort, a.Domain,
		boolInt(a.HTTPS), a.SiteID, dbInstanceID, a.DBName, a.DBUser, a.CreatedBy,
		now, now)
	if err != nil {
		return 0, wrapErr("app create", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("store/quickdeploy: app create last id: %w", err)
	}
	return id, nil
}

// GetByProject 按项目名取登记记录；不存在 ErrNotFound。
func (r *AppRepo) GetByProject(ctx context.Context, project string) (App, error) {
	row := r.x.QueryRowContext(ctx,
		`SELECT `+appCols+` FROM quick_deploy_app WHERE project = ?`, project)
	a, err := scanApp(row)
	if errors.Is(err, sql.ErrNoRows) {
		return App{}, ErrNotFound
	}
	return a, wrapErr("app get by project", err)
}

// List 全量已部署应用清单（created_at 倒序，同时间按 id 倒序——api §B）。
func (r *AppRepo) List(ctx context.Context) ([]App, error) {
	rows, err := r.x.QueryContext(ctx,
		`SELECT `+appCols+` FROM quick_deploy_app ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, wrapErr("app list", err)
	}
	defer rows.Close()
	out := []App{}
	for rows.Next() {
		a, err := scanApp(rows)
		if err != nil {
			return nil, fmt.Errorf("store/quickdeploy: app list scan: %w", err)
		}
		out = append(out, a)
	}
	return out, wrapErr("app list rows", rows.Err())
}

// DeleteByProject 按项目名删除登记记录；不存在 ErrNotFound。
func (r *AppRepo) DeleteByProject(ctx context.Context, project string) error {
	res, err := r.x.ExecContext(ctx,
		`DELETE FROM quick_deploy_app WHERE project = ?`, project)
	if err != nil {
		return wrapErr("app delete", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store/quickdeploy: app delete rows: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func scanApp(row interface{ Scan(...any) error }) (App, error) {
	var a App
	var https int64
	var dbInstanceID sql.NullInt64
	var createdAt, updatedAt any
	if err := row.Scan(&a.ID, &a.Project, &a.TemplateID, &a.Directory, &a.HostPort,
		&a.Domain, &https, &a.SiteID, &dbInstanceID, &a.DBName, &a.DBUser,
		&a.CreatedBy, &createdAt, &updatedAt); err != nil {
		return App{}, err
	}
	a.HTTPS = https != 0
	if dbInstanceID.Valid {
		v := dbInstanceID.Int64
		a.DBInstanceID = &v
	}
	var err error
	if a.CreatedAt, err = scanTime(createdAt); err != nil {
		return App{}, fmt.Errorf("scan created_at: %w", err)
	}
	if a.UpdatedAt, err = scanTime(updatedAt); err != nil {
		return App{}, fmt.Errorf("scan updated_at: %w", err)
	}
	return a, nil
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func formatTime(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func scanTime(src any) (time.Time, error) {
	switch v := src.(type) {
	case time.Time:
		return v.UTC(), nil
	case string:
		return time.Parse(time.RFC3339, v)
	case []byte:
		return time.Parse(time.RFC3339, string(v))
	default:
		return time.Time{}, fmt.Errorf("store/quickdeploy: unsupported time type %T", src)
	}
}

func wrapErr(op string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("store/quickdeploy: %s: %w", op, err)
}
