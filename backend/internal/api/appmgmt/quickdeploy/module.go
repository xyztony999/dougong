// Package quickdeploy 是一键部署的 HTTP 入口（v0.8）。挂在 /deploy：
// 浏览器打开页面走 SPA，接口走 JSON。
package quickdeploy

import (
	"github.com/dougong/dougong/internal/api"
	"github.com/dougong/dougong/internal/api/middleware"
	"github.com/dougong/dougong/internal/api/response"
	"github.com/dougong/dougong/internal/errcode"
	qsvc "github.com/dougong/dougong/internal/service/appmgmt/quickdeploy"
	authsvc "github.com/dougong/dougong/internal/service/auth"
	"github.com/gin-gonic/gin"
)

// Module 是一键部署路由（清单两角色可看，启动仅管理员）。
type Module struct {
	auth  *authsvc.Service
	quick *qsvc.QuickDeploy
}

// NewModule 构造模块。
func NewModule(auth *authsvc.Service, quick *qsvc.QuickDeploy) *Module {
	return &Module{auth: auth, quick: quick}
}

// Prefix 挂载前缀 /deploy。
func (m *Module) Prefix() string { return "/deploy" }

// Register 注册模板清单与启动。
func (m *Module) Register(rg *gin.RouterGroup) {
	rg.Use(middleware.InitGuard(m.auth))
	read := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.RequireRole(authsvc.RoleAdmin, authsvc.RoleReadonly))
	read.GET("/templates", m.templates)

	write := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.CsrfGuard(), middleware.RequireRole(authsvc.RoleAdmin))
	write.POST("/up", m.up)
}

func (m *Module) templates(c *gin.Context) {
	response.OK(c, m.quick.Templates())
}

func (m *Module) up(c *gin.Context) {
	var req qsvc.QuickDeployRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
			"body", "请求格式不正确", "Invalid request format")))
		return
	}
	id, _ := middleware.Identity(c)
	data, err := m.quick.Deploy(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

var _ api.Module = (*Module)(nil)
