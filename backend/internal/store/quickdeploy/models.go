// Package quickdeploy 是 app-mgmt 一键部署应用目录的数据访问层
// （api-app-mgmt.md v1.7/v1.8 §D，迁移 035/041/042/043）。SQL 只允许出现在本包；
// quick_deploy_app 不存任何密码，https 为 0/1 布尔，db_instance_id 弱引用无外键；
// deploy_template（自定义模板）、deploy_app_task（升级/备份任务台账）、
// deploy_app_backup（备份记录）为 v1.8 新增三表。
package quickdeploy

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/dougong/dougong/backend/internal/store"
)

// Executor 是 store.Executor 的别名（*sql.DB 与 *sql.Tx 共同满足）。
type Executor = store.Executor

// ErrNotFound 应用登记记录不存在（QD_007 语义）。
var ErrNotFound = errors.New("store/quickdeploy: quick deploy app not found")

// ErrTemplateNotFound 自定义模板不存在（QD_001 data.kind=custom 语义）。
var ErrTemplateNotFound = errors.New("store/quickdeploy: deploy template not found")

// ErrTaskNotFound 升级/备份任务不存在（task-detail APP_008 data.kind=deploy 语义）。
var ErrTaskNotFound = errors.New("store/quickdeploy: deploy app task not found")

// ErrBackupNotFound 备份记录不存在（QD_017 语义）。
var ErrBackupNotFound = errors.New("store/quickdeploy: deploy app backup not found")

// App 对应 quick_deploy_app 表一行（api §D；不含任何密码）。
type App struct {
	ID            int64
	Project       string
	TemplateID    string
	Directory     string
	HostPort      int
	Domain        string
	HTTPS         bool
	SiteID        string
	DBInstanceID  *int64
	DBName        string
	DBUser        string
	CreatedBy     string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	Image         string // v1.8（迁移 043）：部署镜像快照，空串=未知
	MemoryLimitMB int    // v1.8：0=未设置
	CPULimit      string // v1.8：空串=未设置
}

// AppConfigUpdate 是配置修改回写字段集合（api §5.2 SQL #34 + site_id 同步）。
type AppConfigUpdate struct {
	HostPort      int
	Domain        string
	HTTPS         bool
	SiteID        string
	MemoryLimitMB int
	CPULimit      string
}

// Template 对应 deploy_template 表一行（v1.8，迁移 041；compose 明文）。
type Template struct {
	ID               int64
	Slug             string
	Name             string
	Description      string
	Category         string
	ContainerPort    int
	DefaultHostPort  int
	RequiresDatabase bool
	DatabaseEngine   string
	Image            string
	ComposeContent   string
	CreatedBy        string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// DeployTask 对应 deploy_app_task 表一行（v1.8，迁移 042；四态复用
// app_task_status 取值域）。
type DeployTask struct {
	ID          int64
	Project     string
	Action      string // upgrade | backup
	Status      string // pending | running | succeeded | failed
	OutputTail  string
	ErrorCode   string
	Reason      string
	RequestedBy string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	StartedAt   *time.Time
	FinishedAt  *time.Time
}

// DeployBackup 对应 deploy_app_backup 表一行（v1.8，迁移 042）。
type DeployBackup struct {
	ID          int64
	Project     string
	TaskID      int64
	FilePath    *string
	SizeBytes   int64
	HasData     bool
	HasDatabase bool
	Status      string // running | succeeded | failed
	CreatedBy   string
	CreatedAt   time.Time
}

// Store 聚合 quick_deploy_app / deploy_template / deploy_app_task /
// deploy_app_backup 仓储。
type Store struct{ db *sql.DB }

// New 构造仓储聚合。
func New(db *sql.DB) *Store { return &Store{db: db} }

// App 返回已部署应用登记仓储。
func (s *Store) App() *AppRepo { return &AppRepo{x: s.db} }

// Template 返回自定义模板仓储。
func (s *Store) Template() *TemplateRepo { return &TemplateRepo{x: s.db} }

// DeployTask 返回升级/备份任务仓储。
func (s *Store) DeployTask() *DeployTaskRepo { return &DeployTaskRepo{x: s.db} }

// DeployBackup 返回备份记录仓储。
func (s *Store) DeployBackup() *DeployBackupRepo { return &DeployBackupRepo{x: s.db} }

// BeginTx 开启事务视图（任务创建+审计、任务终态+备份回写+审计同事务）。
func (s *Store) BeginTx(ctx context.Context) (*Tx, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("store/quickdeploy: begin tx: %w", err)
	}
	return &Tx{tx: tx}, nil
}

// ---- 委托方法（供只注入 *Store 的调用方直接满足服务层仓储接口）----

func (s *Store) Create(ctx context.Context, a App) (int64, error) { return s.App().Create(ctx, a) }
func (s *Store) GetByProject(ctx context.Context, project string) (App, error) {
	return s.App().GetByProject(ctx, project)
}
func (s *Store) List(ctx context.Context) ([]App, error) { return s.App().List(ctx) }
func (s *Store) DeleteByProject(ctx context.Context, project string) error {
	return s.App().DeleteByProject(ctx, project)
}
func (s *Store) UpdateImage(ctx context.Context, project, image string) error {
	return s.App().UpdateImage(ctx, project, image)
}
func (s *Store) UpdateConfig(ctx context.Context, project string, u AppConfigUpdate) error {
	return s.App().UpdateConfig(ctx, project, u)
}
func (s *Store) ListProjectsByTemplate(ctx context.Context, templateID string) ([]string, error) {
	return s.App().ListProjectsByTemplate(ctx, templateID)
}
func (s *Store) CreateTemplate(ctx context.Context, t Template) (int64, error) {
	return s.Template().Create(ctx, t)
}
func (s *Store) UpdateTemplate(ctx context.Context, t Template) error {
	return s.Template().Update(ctx, t)
}
func (s *Store) DeleteTemplate(ctx context.Context, slug string) error {
	return s.Template().Delete(ctx, slug)
}
func (s *Store) GetTemplateBySlug(ctx context.Context, slug string) (Template, error) {
	return s.Template().GetBySlug(ctx, slug)
}
func (s *Store) ListTemplates(ctx context.Context) ([]Template, error) {
	return s.Template().List(ctx)
}

// AppRepo 实现 quick_deploy_app 表访问（全参数化；SQL 仅本包）。
type AppRepo struct{ x Executor }

// NewAppRepo 构造绑定给定执行器的仓储（供事务视图复用）。
func NewAppRepo(x Executor) *AppRepo { return &AppRepo{x: x} }

const appCols = `id, project, template_id, directory, host_port, domain, https, site_id,
	db_instance_id, db_name, db_user, created_by, created_at, updated_at,
	image, memory_limit_mb, cpu_limit`

// Create 插入已部署应用登记（project UNIQUE 冲突由调用方预查并兜底）。
func (r *AppRepo) Create(ctx context.Context, a App) (int64, error) {
	now := formatTime(time.Now().UTC())
	var dbInstanceID any
	if a.DBInstanceID != nil {
		dbInstanceID = *a.DBInstanceID
	}
	res, err := r.x.ExecContext(ctx,
		`INSERT INTO quick_deploy_app (project, template_id, directory, host_port, domain,
		  https, site_id, db_instance_id, db_name, db_user, created_by, created_at, updated_at,
		  image, memory_limit_mb, cpu_limit)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.Project, a.TemplateID, a.Directory, a.HostPort, a.Domain,
		boolInt(a.HTTPS), a.SiteID, dbInstanceID, a.DBName, a.DBUser, a.CreatedBy,
		now, now, a.Image, a.MemoryLimitMB, a.CPULimit)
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

// UpdateImage 升级后回写部署镜像（api §5.2 SQL #33）。
func (r *AppRepo) UpdateImage(ctx context.Context, project, image string) error {
	res, err := r.x.ExecContext(ctx,
		`UPDATE quick_deploy_app SET image = ?, updated_at = ? WHERE project = ?`,
		image, formatTime(time.Now().UTC()), project)
	if err != nil {
		return wrapErr("app update image", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// UpdateConfig 配置修改回写记录（api §5.2 SQL #34 + site_id 同步）。
func (r *AppRepo) UpdateConfig(ctx context.Context, project string, u AppConfigUpdate) error {
	res, err := r.x.ExecContext(ctx,
		`UPDATE quick_deploy_app SET host_port = ?, domain = ?, https = ?, site_id = ?,
		  memory_limit_mb = ?, cpu_limit = ?, updated_at = ? WHERE project = ?`,
		u.HostPort, u.Domain, boolInt(u.HTTPS), u.SiteID, u.MemoryLimitMB, u.CPULimit,
		formatTime(time.Now().UTC()), project)
	if err != nil {
		return wrapErr("app update config", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ListProjectsByTemplate 模板被引用判定（api §5.2 SQL #18：QD_015 data.apps[]）。
func (r *AppRepo) ListProjectsByTemplate(ctx context.Context, templateID string) ([]string, error) {
	rows, err := r.x.QueryContext(ctx,
		`SELECT project FROM quick_deploy_app WHERE template_id = ? ORDER BY project ASC`, templateID)
	if err != nil {
		return nil, wrapErr("app list by template", err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, fmt.Errorf("store/quickdeploy: app list by template scan: %w", err)
		}
		out = append(out, p)
	}
	return out, wrapErr("app list by template rows", rows.Err())
}

func scanApp(row interface{ Scan(...any) error }) (App, error) {
	var a App
	var https int64
	var dbInstanceID sql.NullInt64
	var createdAt, updatedAt any
	if err := row.Scan(&a.ID, &a.Project, &a.TemplateID, &a.Directory, &a.HostPort,
		&a.Domain, &https, &a.SiteID, &dbInstanceID, &a.DBName, &a.DBUser,
		&a.CreatedBy, &createdAt, &updatedAt, &a.Image, &a.MemoryLimitMB, &a.CPULimit); err != nil {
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

func wrapErr(op string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("store/quickdeploy: %s: %w", op, err)
}
