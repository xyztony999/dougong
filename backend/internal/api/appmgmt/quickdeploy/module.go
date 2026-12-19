// Package quickdeploy 是一键部署应用目录的 HTTP 入口（api-app-mgmt.md v1.7）：
// 路由收在既有 /app 前缀下的 /deploy 子资源（/app/deploy/*，全部三段式）。
// 3 个 GET 两角色可看；5 个 POST 仅管理员（+ CSRF）。
package quickdeploy

import (
	"strconv"
	"strings"

	"github.com/dougong/dougong/internal/api"
	"github.com/dougong/dougong/internal/api/middleware"
	"github.com/dougong/dougong/internal/api/response"
	"github.com/dougong/dougong/internal/errcode"
	qsvc "github.com/dougong/dougong/internal/service/appmgmt/quickdeploy"
	authsvc "github.com/dougong/dougong/internal/service/auth"
	"github.com/gin-gonic/gin"
)

// 日志 query tail 缺省与取值域（api §B：缺省 500，1~2000）。
const (
	defaultLogTail = 500
	minLogTail     = 1
	maxLogTail     = 2000
)

// Module 是一键部署路由（清单/已部署清单/日志两角色可看；部署/启停/移除仅管理员）。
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

// Register 注册 /app/deploy 8 接口（权限矩阵：3 GET 两角色 + 5 POST admin+CSRF）。
func (m *Module) Register(rg *gin.RouterGroup) {
	rg.Use(middleware.InitGuard(m.auth))
	read := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.RequireRole(authsvc.RoleAdmin, authsvc.RoleReadonly))
	read.GET("/deploy/templates", m.templates)
	read.GET("/deploy/apps", m.apps)
	read.GET("/deploy/logs", m.logs)

	write := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.CsrfGuard(), middleware.RequireRole(authsvc.RoleAdmin))
	write.POST("/deploy/create", m.create)
	write.POST("/deploy/start", m.action("start"))
	write.POST("/deploy/stop", m.action("stop"))
	write.POST("/deploy/restart", m.action("restart"))
	write.POST("/deploy/remove", m.remove)
}

func (m *Module) templates(c *gin.Context) {
	response.OK(c, m.quick.Templates())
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
