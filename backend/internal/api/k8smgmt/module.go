// Package k8smgmt 是 Kubernetes 接管的 HTTP 层。只读两角色可看，改操作仅管理员。
package k8smgmt

import (
	"strconv"

	"github.com/dougong/dougong/backend/internal/api"
	"github.com/dougong/dougong/backend/internal/api/middleware"
	"github.com/dougong/dougong/backend/internal/api/response"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	k8ssvc "github.com/dougong/dougong/backend/internal/service/k8smgmt"
	"github.com/gin-gonic/gin"
)

// Module 是 Kubernetes 路由模块（前缀 /k8s）。
type Module struct {
	auth *authsvc.Service
	svc  *k8ssvc.Service
}

// NewModule 构造模块。
func NewModule(auth *authsvc.Service, svc *k8ssvc.Service) *Module {
	return &Module{auth: auth, svc: svc}
}

// Prefix 挂载前缀 /k8s。
func (m *Module) Prefix() string { return "/k8s" }

// Register 注册查看与变更。变更带 CSRF，且仅管理员。
func (m *Module) Register(rg *gin.RouterGroup) {
	rg.Use(middleware.InitGuard(m.auth))

	read := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.RequirePerm(authsvc.PermK8sView))
	read.GET("/status", m.status)
	read.GET("/namespace/list", m.namespaces)
	read.GET("/deployment/list", m.deployments)
	read.GET("/pod/list", m.pods)
	read.GET("/pod/logs", m.logs)

	write := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.CsrfGuard(), middleware.RequirePerm(authsvc.PermK8sManage))
	write.POST("/config/save", m.save)
	write.POST("/config/clear", m.clear)
	write.POST("/deployment/scale", m.scale)
	write.POST("/deployment/restart", m.restart)
	write.POST("/pod/delete", m.deletePod)
}

func (m *Module) status(c *gin.Context) {
	data, err := m.svc.Status(c.Request.Context())
	respond(c, data, err)
}

func (m *Module) namespaces(c *gin.Context) {
	data, err := m.svc.Namespaces(c.Request.Context())
	respond(c, data, err)
}

func (m *Module) deployments(c *gin.Context) {
	data, err := m.svc.Deployments(c.Request.Context(), c.Query("namespace"))
	respond(c, data, err)
}

func (m *Module) pods(c *gin.Context) {
	data, err := m.svc.Pods(c.Request.Context(), c.Query("namespace"))
	respond(c, data, err)
}

func (m *Module) logs(c *gin.Context) {
	tail := k8ssvc.DefaultTail
	if raw := c.Query("tail"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			response.Fail(c, errcode.New("K8S_004", "参数不合法", "Invalid parameters").WithData(map[string]any{
				"reason": i18n.B("日志行数须在 1 到 2000 之间",
					"Log lines must be between 1 and 2000")}))
			return
		}
		tail = n
	}
	data, err := m.svc.PodLogs(c.Request.Context(), c.Query("namespace"), c.Query("name"), tail)
	respond(c, data, err)
}

func (m *Module) save(c *gin.Context) {
	var req struct {
		Kubeconfig string `json:"kubeconfig"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
			"body", "请求格式不正确", "Invalid request format")))
		return
	}
	data, err := m.svc.Save(c.Request.Context(), identity(c), req.Kubeconfig)
	respond(c, data, err)
}

func (m *Module) clear(c *gin.Context) {
	data, err := m.svc.Clear(c.Request.Context(), identity(c))
	respond(c, data, err)
}

func (m *Module) scale(c *gin.Context) {
	var req k8ssvc.ScaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
			"body", "请求格式不正确", "Invalid request format")))
		return
	}
	data, err := m.svc.Scale(c.Request.Context(), identity(c), req)
	respond(c, data, err)
}

func (m *Module) restart(c *gin.Context) {
	var req k8ssvc.RestartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
			"body", "请求格式不正确", "Invalid request format")))
		return
	}
	data, err := m.svc.Restart(c.Request.Context(), identity(c), req)
	respond(c, data, err)
}

func (m *Module) deletePod(c *gin.Context) {
	var req k8ssvc.DeletePodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
			"body", "请求格式不正确", "Invalid request format")))
		return
	}
	data, err := m.svc.DeletePod(c.Request.Context(), identity(c), req)
	respond(c, data, err)
}

func identity(c *gin.Context) *authsvc.Identity {
	id, ok := middleware.Identity(c)
	if !ok {
		return nil
	}
	return id
}

func respond(c *gin.Context, data any, err error) {
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

var _ api.Module = (*Module)(nil)
