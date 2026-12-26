// Package migration 是迁移（migration）模块 HTTP 传输层（13 接口薄壳：绑定 →
// service → 包络；业务逻辑一律在 service；api-migration.md §3.1/§3.3/§4）。
package migration

import (
	"github.com/dougong/dougong/backend/internal/api"
	"github.com/dougong/dougong/backend/internal/api/middleware"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	migsvc "github.com/dougong/dougong/backend/internal/service/migration"
	"github.com/gin-gonic/gin"
)

// Module 是迁移路由模块（挂载 /migration 前缀）。
type Module struct {
	auth *authsvc.Service
	svc  *migsvc.Service
}

// NewModule 构造模块。
func NewModule(auth *authsvc.Service, svc *migsvc.Service) *Module {
	return &Module{auth: auth, svc: svc}
}

// Prefix 挂载前缀 /migration。
func (m *Module) Prefix() string { return "/migration" }

// Register 注册 13 接口（§3.3 权限矩阵：读 7 GET 两角色 migration.view；
// 写 6 POST admin migration.manage + CSRF）。
func (m *Module) Register(rg *gin.RouterGroup) {
	rg.Use(middleware.InitGuard(m.auth))

	readBoth := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.RequirePerm(authsvc.PermMigrationView))
	readBoth.GET("/preview/list", m.previewList)
	readBoth.GET("/preview/detail", m.previewDetail)
	readBoth.GET("/task/list", m.taskList)
	readBoth.GET("/task/detail", m.taskDetail)
	readBoth.GET("/switch/list", m.switchList)
	readBoth.GET("/switch/preview", m.switchPreview)
	readBoth.GET("/cleanup/preview", m.cleanupPreview)

	write := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.CsrfGuard(), middleware.RequirePerm(authsvc.PermMigrationManage))
	write.POST("/task/apply", m.taskApply)
	write.POST("/task/rollback", m.taskRollback)
	write.POST("/switch/apply", m.switchApply)
	write.POST("/switch/rollback", m.switchRollback)
	write.POST("/cleanup/apply", m.cleanupApply)
	write.POST("/cleanup/restore", m.cleanupRestore)
}

func (m *Module) previewList(c *gin.Context) {
	data, err := m.svc.PreviewList(c.Request.Context(),
		c.Query("category"), c.Query("feasibility"), c.Query("processed"))
	respond(c, data, err)
}

func (m *Module) previewDetail(c *gin.Context) {
	data, err := m.svc.PreviewDetail(c.Request.Context(), c.Query("itemId"))
	respond(c, data, err)
}

func (m *Module) taskList(c *gin.Context) {
	data, err := m.svc.TaskList(c.Request.Context(),
		c.Query("action"), c.Query("status"), c.Query("page"), c.Query("pageSize"))
	respond(c, data, err)
}

func (m *Module) taskDetail(c *gin.Context) {
	data, err := m.svc.TaskDetail(c.Request.Context(), c.Query("taskId"))
	respond(c, data, err)
}

func (m *Module) switchList(c *gin.Context) {
	data, err := m.svc.SwitchList(c.Request.Context())
	respond(c, data, err)
}

func (m *Module) switchPreview(c *gin.Context) {
	data, err := m.svc.SwitchPreview(c.Request.Context(), c.Query("service"))
	respond(c, data, err)
}

func (m *Module) cleanupPreview(c *gin.Context) {
	data, err := m.svc.CleanupPreview(c.Request.Context())
	respond(c, data, err)
}

func (m *Module) taskApply(c *gin.Context) {
	var req migsvc.ApplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, nil, bindError(c, err))
		return
	}
	data, err := m.svc.TaskApply(c.Request.Context(), actorOf(c), req)
	respond(c, data, err)
}

func (m *Module) taskRollback(c *gin.Context) {
	var req migsvc.RollbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, nil, bindError(c, err))
		return
	}
	data, err := m.svc.TaskRollback(c.Request.Context(), actorOf(c), req.TaskID)
	respond(c, data, err)
}

func (m *Module) switchApply(c *gin.Context) {
	var req migsvc.SwitchApplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, nil, bindError(c, err))
		return
	}
	data, err := m.svc.SwitchApply(c.Request.Context(), actorOf(c), req.Service)
	respond(c, data, err)
}

func (m *Module) switchRollback(c *gin.Context) {
	var req migsvc.SwitchRollbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, nil, bindError(c, err))
		return
	}
	data, err := m.svc.SwitchRollback(c.Request.Context(), actorOf(c), req.Service, req.UninstallStandardPackage)
	respond(c, data, err)
}

func (m *Module) cleanupApply(c *gin.Context) {
	var req migsvc.CleanupApplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, nil, bindError(c, err))
		return
	}
	data, err := m.svc.CleanupApply(c.Request.Context(), actorOf(c), req)
	respond(c, data, err)
}

func (m *Module) cleanupRestore(c *gin.Context) {
	var req migsvc.CleanupRestoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, nil, bindError(c, err))
		return
	}
	data, err := m.svc.CleanupRestore(c.Request.Context(), actorOf(c), req)
	respond(c, data, err)
}

// 编译期断言：Module 实现 api.Module 契约。
var _ api.Module = (*Module)(nil)
