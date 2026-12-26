// Package serversecurity 是 server-security 模块 HTTP 传输层（41 接口薄壳：
// 绑定 → service → 包络响应；业务逻辑一律在 service，api-server-security.md
// v1.0 §3.1/§3.3/§5.1）。
package serversecurity

import (
	"github.com/dougong/dougong/backend/internal/api"
	"github.com/dougong/dougong/backend/internal/api/middleware"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	secsvc "github.com/dougong/dougong/backend/internal/service/serversecurity"
	"github.com/gin-gonic/gin"
)

// Module 是服务器安全路由模块（实现 api.Module，挂载 /security 前缀）。
// 中间件链（§3.1）：InitGuard → AuthRequired → CsrfGuard(POST) →
// RequirePerm（读=security.view；写=security.manage + CSRF）。
type Module struct {
	auth *authsvc.Service
	svc  *secsvc.Service
	h    *Handler
}

// NewModule 构造模块。
func NewModule(auth *authsvc.Service, svc *secsvc.Service) *Module {
	return &Module{auth: auth, svc: svc, h: NewHandler(svc)}
}

// Prefix 挂载前缀 /security（§3.1 域段）。
func (m *Module) Prefix() string { return "/security" }

// Register 注册 41 接口（读 15 GET + 写 26 POST；§3.3 权限矩阵）。
func (m *Module) Register(rg *gin.RouterGroup) {
	rg.Use(middleware.InitGuard(m.auth))

	// 读组（GET 豁免 CSRF；admin + readonly 两角色可看，敏感字段服务端脱敏）。
	read := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.RequirePerm(authsvc.PermSecurityView))
	read.GET("/task/list", m.h.TaskList)
	read.GET("/task/detail", m.h.TaskDetail)
	read.GET("/ssh/status", m.h.SshStatus)
	read.GET("/ssh/config", m.h.SshConfig)
	read.GET("/ssh-key/list", m.h.SshKeyList)
	read.GET("/fail2ban/status", m.h.Fail2banStatus)
	read.GET("/fail2ban/logs", m.h.Fail2banLogs)
	read.GET("/jail/get", m.h.JailGet)
	read.GET("/ban/list", m.h.BanList)
	read.GET("/user/list", m.h.UserList)
	read.GET("/user/detail", m.h.UserDetail)
	read.GET("/group/list", m.h.GroupList)
	read.GET("/sudo/list", m.h.SudoList)
	read.GET("/check/scan", m.h.CheckScan)
	read.GET("/update/list", m.h.UpdateList)

	// 写组（POST 全部 admin 专属 + CSRF 双重校验）。
	write := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.CsrfGuard(), middleware.RequirePerm(authsvc.PermSecurityManage))
	write.POST("/ssh/update", m.h.SshUpdate)
	write.POST("/ssh-key/add", m.h.SshKeyAdd)
	write.POST("/ssh-key/delete", m.h.SshKeyDelete)
	write.POST("/ssh-key/fix-permissions", m.h.SshKeyFixPermissions)
	write.POST("/fail2ban/install", m.h.Fail2banInstall)
	write.POST("/fail2ban/start", m.h.Fail2banStart)
	write.POST("/fail2ban/stop", m.h.Fail2banStop)
	write.POST("/fail2ban/restart", m.h.Fail2banRestart)
	write.POST("/fail2ban/enable", m.h.Fail2banEnable)
	write.POST("/fail2ban/disable", m.h.Fail2banDisable)
	write.POST("/jail/update", m.h.JailUpdate)
	write.POST("/ban/unban", m.h.BanUnban)
	write.POST("/user/create", m.h.UserCreate)
	write.POST("/user/delete", m.h.UserDelete)
	write.POST("/user/lock", m.h.UserLock)
	write.POST("/user/unlock", m.h.UserUnlock)
	write.POST("/user/reset-password", m.h.UserResetPassword)
	write.POST("/group/create", m.h.GroupCreate)
	write.POST("/group/delete", m.h.GroupDelete)
	write.POST("/group/add-member", m.h.GroupAddMember)
	write.POST("/group/remove-member", m.h.GroupRemoveMember)
	write.POST("/sudo/save", m.h.SudoSave)
	write.POST("/sudo/delete", m.h.SudoDelete)
	write.POST("/check/fix", m.h.CheckFix)
	write.POST("/update/refresh", m.h.UpdateRefresh)
	write.POST("/update/install", m.h.UpdateInstall)
}

// 编译期断言：Module 实现 api.Module 契约。
var _ api.Module = (*Module)(nil)
