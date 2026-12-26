package monitoring

import (
	"github.com/dougong/dougong/backend/internal/api"
	"github.com/dougong/dougong/backend/internal/api/middleware"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	monsvc "github.com/dougong/dougong/backend/internal/service/monitoring"
	"github.com/gin-gonic/gin"
)

// Module 是系统监控路由模块（实现 api.Module，挂载 /monitoring 前缀）。
// 中间件链（api-monitoring.md §3.1）：InitGuard → AuthRequired → RequirePerm。
// 只读查询两角色可用。布局保存两角色 + CSRF。告警规则改写与进程信号仅管理员 + CSRF。
type Module struct {
	auth *authsvc.Service // account-auth 中间件契约实现（InitGuard/AuthRequired 消费）
	svc  *monsvc.Service
	h    *Handler
}

// NewModule 构造模块。
func NewModule(auth *authsvc.Service, svc *monsvc.Service) *Module {
	return &Module{auth: auth, svc: svc, h: NewHandler(svc)}
}

// Prefix 挂载前缀 /monitoring。
func (m *Module) Prefix() string { return "/monitoring" }

// Register 注册监控接口。查询两角色可看；规则改写与进程信号仅管理员。
func (m *Module) Register(rg *gin.RouterGroup) {
	rg.Use(middleware.InitGuard(m.auth))

	// 会话组（未登录一律 AUTH_001；查询两角色同权，无访客可达面）。
	sess := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.RequirePerm(authsvc.PermMonitoringView))
	sess.GET("/metrics/snapshot", m.h.Snapshot)
	sess.GET("/metrics/history", m.h.History)
	sess.GET("/processes/top", m.h.TopProcesses)
	sess.GET("/system/info", m.h.SystemInfo)
	sess.GET("/layout", m.h.GetLayout)
	sess.GET("/alert/rules", m.h.ListAlertRules)
	sess.GET("/alerts", m.h.ListAlerts)
	// v1.5（v0.8.1 B1）：历史保留设置 / 通知渠道（机密不可见）/ 发送记录（查看类两角色）。
	sess.GET("/history/retention", m.h.GetRetention)
	sess.GET("/notify-channel/list", m.h.ListNotifyChannels)
	sess.GET("/notify-channel/detail", m.h.GetNotifyChannel)
	sess.GET("/notify-log/list", m.h.ListNotifyLogs)

	// 布局偏好（v1.3，按用户读写自身视图；两角色 + CSRF）。
	write := sess.Group("", middleware.CsrfGuard())
	write.POST("/layout", m.h.PutLayout)

	// 管理员变更（CSRF + admin）：告警规则、进程信号。
	admin := sess.Group("", middleware.CsrfGuard(), middleware.RequirePerm(authsvc.PermMonitoringManage))
	admin.POST("/alert/rule/create", m.h.CreateAlertRule)
	admin.POST("/alert/rule/update", m.h.UpdateAlertRule)
	admin.POST("/alert/rule/delete", m.h.DeleteAlertRule)
	admin.POST("/process/signal", m.h.SignalProcess)
	// v1.5（v0.8.1 B1）：进程优先级、保留天数修改、通知渠道增删改与测试。
	admin.POST("/process/priority", m.h.SetProcessPriority)
	admin.POST("/history/retention-update", m.h.UpdateRetention)
	admin.POST("/notify-channel/create", m.h.CreateNotifyChannel)
	admin.POST("/notify-channel/update", m.h.UpdateNotifyChannel)
	admin.POST("/notify-channel/delete", m.h.DeleteNotifyChannel)
	admin.POST("/notify-channel/test", m.h.TestNotifyChannel)
}

// 编译期断言：Module 实现 api.Module 契约。
var _ api.Module = (*Module)(nil)
