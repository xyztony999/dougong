// Package quickdeploy 是一键部署应用目录的 HTTP 入口（api-app-mgmt.md
// v1.7/v1.8）：路由收在既有 /app 前缀下的 /deploy 子资源（/app/deploy/*，全部
// 三段式）。v1.8 新增 11 个动作（模板管理 / 配置修改 / 升级 / 备份 / 备份下载
// 与删除 / 任务台账与详情）。
package quickdeploy

import (
	"strconv"
	"strings"

	"github.com/dougong/dougong/backend/internal/api"
	"github.com/dougong/dougong/backend/internal/api/middleware"
	"github.com/dougong/dougong/backend/internal/api/response"
	"github.com/dougong/dougong/backend/internal/errcode"
	qsvc "github.com/dougong/dougong/backend/internal/service/appmgmt/quickdeploy"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	"github.com/gin-gonic/gin"
)

// 日志 query tail 缺省与取值域（api §B：缺省 500，1~2000）。
const (
	defaultLogTail = 500
	minLogTail     = 1
	maxLogTail     = 2000
)

// Module 是一键部署路由（清单/已部署清单/日志/备份/任务两角色可看；备份下载
// 仅管理员；全部写动作仅管理员 + CSRF）。
type Module struct {
	auth  *authsvc.Service
	quick *qsvc.QuickDeploy
}

// NewModule 构造模块。
func NewModule(auth *authsvc.Service, quick *qsvc.QuickDeploy) *Module {
	return &Module{auth: auth, quick: quick}
}

// Prefix 挂载前缀 /app（与 api/appmgmt 模块共存；deploy 子资源路径三段式）。
func (m *Module) Prefix() string { return "/app" }

// Register 注册 /app/deploy 19 接口（权限矩阵：5 GET 两角色 + 1 GET 仅管理员
// 〔backup-download〕+ 13 POST admin+CSRF）。
func (m *Module) Register(rg *gin.RouterGroup) {
	rg.Use(middleware.InitGuard(m.auth))
	read := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.RequirePerm(authsvc.PermAppView))
	read.GET("/deploy/templates", m.templates)
	read.GET("/deploy/apps", m.apps)
	read.GET("/deploy/logs", m.logs)
	read.GET("/deploy/backups", m.backups)
	read.GET("/deploy/task-list", m.taskList)
	read.GET("/deploy/task-detail", m.taskDetail)

	// 备份下载仅管理员（归档内编排含库密码，D-31）。
	adminRead := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.RequirePerm(authsvc.PermAppManage))
	adminRead.GET("/deploy/backup-download", m.backupDownload)

	write := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.CsrfGuard(), middleware.RequirePerm(authsvc.PermAppManage))
	write.POST("/deploy/create", m.create)
	write.POST("/deploy/start", m.action("start"))
	write.POST("/deploy/stop", m.action("stop"))
	write.POST("/deploy/restart", m.action("restart"))
	write.POST("/deploy/remove", m.remove)
	write.POST("/deploy/template-create", m.templateCreate)
	write.POST("/deploy/template-update", m.templateUpdate)
	write.POST("/deploy/template-delete", m.templateDelete)
	write.POST("/deploy/update", m.update)
	write.POST("/deploy/upgrade", m.upgrade)
	write.POST("/deploy/backup", m.backup)
	write.POST("/deploy/backup-delete", m.backupDelete)
}

func (m *Module) templates(c *gin.Context) {
	data, err := m.quick.Templates(c.Request.Context(), strings.TrimSpace(c.Query("category")))
	respond(c, data, err)
}

func (m *Module) apps(c *gin.Context) {
	data, err := m.quick.List(c.Request.Context())
	respond(c, data, err)
}

func (m *Module) logs(c *gin.Context) {
	project := strings.TrimSpace(c.Query("project"))
	if project == "" {
		response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
			"project", "project 必填", "project is required")))
		return
	}
	tail := defaultLogTail
	if raw := strings.TrimSpace(c.Query("tail")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < minLogTail || n > maxLogTail {
			response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
				"tail", "tail 须为 1~2000 的整数", "tail must be an integer between 1 and 2000")))
			return
		}
		tail = n
	}
	data, err := m.quick.Logs(c.Request.Context(), project, tail)
	respond(c, data, err)
}

func (m *Module) create(c *gin.Context) {
	var req qsvc.CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError())
		return
	}
	data, err := m.quick.Create(c.Request.Context(), identity(c), req)
	respond(c, data, err)
}

func (m *Module) action(action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req qsvc.ActionRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Fail(c, bindError())
			return
		}
		var (
			data *qsvc.ActionData
			err  error
		)
		switch action {
		case "start":
			data, err = m.quick.Start(c.Request.Context(), identity(c), req.Project)
		case "stop":
			data, err = m.quick.Stop(c.Request.Context(), identity(c), req.Project)
		case "restart":
			data, err = m.quick.Restart(c.Request.Context(), identity(c), req.Project)
		default:
			response.Fail(c, errcode.ErrNotFound)
			return
		}
		respond(c, data, err)
	}
}

func (m *Module) remove(c *gin.Context) {
	var req qsvc.RemoveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError())
		return
	}
	data, err := m.quick.Remove(c.Request.Context(), identity(c), req)
	respond(c, data, err)
}

// ---- v1.8 模板管理 / 配置修改 / 升级 / 备份 / 任务 ----

func (m *Module) templateCreate(c *gin.Context) {
	var req qsvc.TemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError())
		return
	}
	data, err := m.quick.TemplateCreate(c.Request.Context(), identity(c), req)
	respond(c, data, err)
}

func (m *Module) templateUpdate(c *gin.Context) {
	var req qsvc.TemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError())
		return
	}
	data, err := m.quick.TemplateUpdate(c.Request.Context(), identity(c), req)
	respond(c, data, err)
}

func (m *Module) templateDelete(c *gin.Context) {
	var req qsvc.TemplateDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError())
		return
	}
	data, err := m.quick.TemplateDelete(c.Request.Context(), identity(c), req.Slug)
	respond(c, data, err)
}

func (m *Module) update(c *gin.Context) {
	var req qsvc.UpdateAppRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError())
		return
	}
	data, err := m.quick.Update(c.Request.Context(), identity(c), req)
	respond(c, data, err)
}

func (m *Module) upgrade(c *gin.Context) {
	var req qsvc.ActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError())
		return
	}
	data, err := m.quick.Upgrade(c.Request.Context(), identity(c), req.Project)
	respond(c, data, err)
}

func (m *Module) backup(c *gin.Context) {
	var req qsvc.BackupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError())
		return
	}
	data, err := m.quick.Backup(c.Request.Context(), identity(c), req)
	respond(c, data, err)
}

func (m *Module) backups(c *gin.Context) {
	data, err := m.quick.Backups(c.Request.Context(), strings.TrimSpace(c.Query("project")))
	respond(c, data, err)
}

func (m *Module) backupDownload(c *gin.Context) {
	backupID, perr := queryInt64(c, "backupId")
	if perr != nil {
		response.Fail(c, perr)
		return
	}
	path, fileName, err := m.quick.BackupDownload(c.Request.Context(), backupID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	c.Header("Content-Type", "application/gzip")
	c.FileAttachment(path, fileName)
}

func (m *Module) backupDelete(c *gin.Context) {
	var req qsvc.BackupDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError())
		return
	}
	data, err := m.quick.BackupDelete(c.Request.Context(), identity(c), req.BackupID)
	respond(c, data, err)
}

func (m *Module) taskList(c *gin.Context) {
	page, perr := queryOptionalInt(c, "page")
	if perr != nil {
		response.Fail(c, perr)
		return
	}
	pageSize, perr := queryOptionalInt(c, "pageSize")
	if perr != nil {
		response.Fail(c, perr)
		return
	}
	data, err := m.quick.TaskList(c.Request.Context(),
		strings.TrimSpace(c.Query("project")),
		strings.TrimSpace(c.Query("action")),
		strings.TrimSpace(c.Query("status")),
		page, pageSize)
	respond(c, data, err)
}

func (m *Module) taskDetail(c *gin.Context) {
	taskID, perr := queryInt64(c, "taskId")
	if perr != nil {
		response.Fail(c, perr)
		return
	}
	data, err := m.quick.TaskDetail(c.Request.Context(), taskID)
	respond(c, data, err)
}

func queryInt64(c *gin.Context, key string) (int64, *errcode.Error) {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return 0, errcode.ErrValidation.WithFields(errcode.Field(key, key+" 必填", key+" is required"))
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v <= 0 {
		return 0, errcode.ErrValidation.WithFields(errcode.Field(key, key+" 须为正整数",
			key+" must be a positive integer"))
	}
	return v, nil
}

func queryOptionalInt(c *gin.Context, key string) (int, *errcode.Error) {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return 0, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return 0, errcode.ErrValidation.WithFields(errcode.Field(key, key+" 须为正整数",
			key+" must be a positive integer"))
	}
	return v, nil
}

func identity(c *gin.Context) *authsvc.Identity {
	id, _ := middleware.Identity(c)
	return id
}

func bindError() *errcode.Error {
	return errcode.ErrValidation.WithFields(errcode.Field(
		"body", "请求格式不正确", "Invalid request format"))
}

func respond(c *gin.Context, data any, err error) {
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

var _ api.Module = (*Module)(nil)
