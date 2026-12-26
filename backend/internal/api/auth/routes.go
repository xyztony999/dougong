package auth

import (
	"github.com/dougong/dougong/backend/internal/api"
	"github.com/dougong/dougong/backend/internal/api/middleware"
	"github.com/dougong/dougong/backend/internal/i18n"
	auditsvc "github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	"github.com/gin-gonic/gin"
)

// Module 是 account-auth 路由模块（实现 api.Module，挂载 /auth 前缀）。
// 中间件链（§3.1）：InitGuard → AuthRequired → CsrfGuard(POST) → RequirePerm。
type Module struct {
	svc    *authsvc.Service
	audits *auditsvc.Service
	h      *Handler
}

// NewModule 构造模块（cookieSecure：HTTPS 部署置 true）。
func NewModule(svc *authsvc.Service, audits *auditsvc.Service, cookieSecure bool) *Module {
	return &Module{svc: svc, audits: audits, h: NewHandler(svc, audits, cookieSecure)}
}

// Prefix 挂载前缀 /auth。
func (m *Module) Prefix() string { return "/auth" }

// Register 注册 29 接口（§3.3 权限矩阵）：
// 公开 8（init/check、init/wizard、session/login、session/totp-verify；
// 登录安全增量：webauthn/login-begin、webauthn/login-finish、session/passkey-verify、
// session/recovery-login）；
// 会话 8 GET（current、session/list、user/list、user/check[admin v0.7]、
// audit-log/list、audit-log/export[admin]、webauthn/list、recovery-codes/count）；
// 会话+CSRF 13 POST（logout、revoke[admin]、password-change、totp-setup/enable/disable、
// user/create|delete|reset-password[admin]；登录安全增量：webauthn/register-begin、
// register-finish、webauthn/delete、recovery-codes/generate）。
func (m *Module) Register(rg *gin.RouterGroup) {
	rg.Use(middleware.InitGuard(m.svc))

	// 公开组（无会话；login/totp-verify 仅已初始化可达——InitGuard 保证 I-01）。
	pub := rg.Group("")
	pub.GET("/init/check", m.h.InitCheck)
	pub.POST("/init/wizard", m.h.InitWizard)
	pub.POST("/session/login", m.h.Login)
	pub.POST("/session/totp-verify", m.h.TOTPVerify)
	// 登录安全增量（v0.7.0）：passkey 无密码流 + 二因素 + 恢复码登录（公开）。
	pub.POST("/webauthn/login-begin", m.h.WebAuthnLoginBegin)
	pub.POST("/webauthn/login-finish", m.h.WebAuthnLoginFinish)
	pub.POST("/session/passkey-verify", m.h.PasskeyVerify)
	pub.POST("/session/recovery-login", m.h.RecoveryLogin)

	// 会话组（AuthRequired：I-11 校验 + 滑动续期）。
	sess := rg.Group("", middleware.AuthRequired(m.svc))
	sess.GET("/session/current", m.h.CurrentSession)
	sess.GET("/session/list", middleware.RequirePerm(authsvc.PermAccountUserView), m.h.ListSessions)
	sess.GET("/user/list", middleware.RequirePerm(authsvc.PermAccountUserView), m.h.ListUsers)
	// admin 专属 GET：用户名可用性只读探测（v0.7 B5①/D-11；v2.12 权限键
	// account.user.manage 保留）。
	sess.GET("/user/check", middleware.RequirePerm(authsvc.PermAccountUserManage), m.h.CheckUsername)
	sess.GET("/audit-log/list", middleware.RequirePerm(authsvc.PermAccountAuditView), m.h.AuditList)
	// admin 专属 GET：审计导出（解释性决策，ADR-018；v2.12 权限键保留）。
	sess.GET("/audit-log/export", middleware.RequirePerm(authsvc.PermAccountAuditExport), m.h.AuditExport)
	// v2.12 角色管理（admin 专属，保留权限 account.role.manage）。
	sess.GET("/role/list", middleware.RequirePerm(authsvc.PermAccountRoleManage), m.h.RoleList)
	sess.GET("/permission/list", middleware.RequirePerm(authsvc.PermAccountRoleManage), m.h.PermissionList)
	// 登录安全增量：passkey/恢复码 查询（会话）。
	sess.GET("/webauthn/list", m.h.WebAuthnList)
	// 恢复码剩余数量（v2.2 订正：两段式 → 三段式 /recovery-codes/count，
	// 旧路径不留——前后端同版本发布）。
	sess.GET("/recovery-codes/count", m.h.RecoveryCount)

	// 变更组（CsrfGuard：POST 一律 CSRF 校验，R-02）。
	write := sess.Group("", middleware.CsrfGuard())
	write.POST("/session/logout", m.h.Logout)
	write.POST("/session/revoke", middleware.RequirePerm(authsvc.PermAccountUserManage), m.h.RevokeSession)
	write.POST("/user/password-change", m.h.ChangePassword)
	write.POST("/user/totp-setup", m.h.TOTPSetup)
	write.POST("/user/totp-enable", m.h.TOTPEnable)
	write.POST("/user/totp-disable", m.h.TOTPDisable)
	write.POST("/user/create", middleware.RequirePerm(authsvc.PermAccountUserManage), m.h.CreateUser)
	write.POST("/user/delete", middleware.RequirePerm(authsvc.PermAccountUserManage), m.h.DeleteUser)
	write.POST("/user/reset-password", middleware.RequirePerm(authsvc.PermAccountUserManage), m.h.ResetPassword)
	// v2.12 角色 CRUD（admin+CSRF；保留权限 account.role.manage）。
	write.POST("/role/create", middleware.RequirePerm(authsvc.PermAccountRoleManage), m.h.RoleCreate)
	write.POST("/role/update", middleware.RequirePerm(authsvc.PermAccountRoleManage), m.h.RoleUpdate)
	write.POST("/role/delete", middleware.RequirePerm(authsvc.PermAccountRoleManage), m.h.RoleDelete)
	// 登录安全增量：passkey 注册/管理 + 恢复码生成（会话+CSRF）。
	write.POST("/webauthn/register-begin", m.h.WebAuthnRegisterBegin)
	write.POST("/webauthn/register-finish", m.h.WebAuthnRegisterFinish)
	write.POST("/webauthn/delete", m.h.WebAuthnDelete)
	write.POST("/recovery-codes/generate", m.h.RecoveryGenerate)
}

// LanguageResolver 供全局请求语言中间件解析面板默认 / 账号语言（v0.8.0；
// 返回已注入的 panel-core 解析器，未注入时为 nil）。
func (m *Module) LanguageResolver() i18n.Resolver { return m.svc.LanguageResolver() }

// 编译期断言：Module 实现 api.Module 契约（后续模块同构挂载）。
var _ api.Module = (*Module)(nil)
