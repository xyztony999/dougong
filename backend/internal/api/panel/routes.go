package panel

import (
	"github.com/dougong/dougong/internal/api"
	"github.com/dougong/dougong/internal/api/middleware"
	"github.com/dougong/dougong/internal/errcode"
	"github.com/dougong/dougong/internal/i18n"
	authsvc "github.com/dougong/dougong/internal/service/auth"
	panelsvc "github.com/dougong/dougong/internal/service/panel"
	"github.com/gin-gonic/gin"
)

// Module 是 panel-core 路由模块（实现 api.Module，挂载 /panel 前缀）。
// 中间件链（api v2.0 §3.1 顺序固定）：EntryPathGuard → HostGuard（main 以
// net/http 包装器挂在 gin engine 之外）→ InitGuard → AuthRequired →
// CsrfGuard(POST) → RoleRequired。
type Module struct {
	auth *authsvc.Service // account-auth 中间件契约实现（InitGuard/AuthRequired 消费）
	svc  *panelsvc.Service
	h    *Handler
}

// NewModule 构造模块。
func NewModule(auth *authsvc.Service, svc *panelsvc.Service) *Module {
	return &Module{auth: auth, svc: svc, h: NewHandler(svc)}
}

// Prefix 挂载前缀 /panel。
func (m *Module) Prefix() string { return "/panel" }

// Register 注册 17 接口（api v3.7 §3.3 权限矩阵：GET 6 项两角色，POST 2 项为
// 两角色改自己偏好 +CSRF（v3.7 +appearance/update·language/update），POST 9 项
// admin+CSRF——v0.7 +config/update-session；v3.4 +cert/deploy·cert/detach；
// D-P11 全部要求会话、无公开端点）。
func (m *Module) Register(rg *gin.RouterGroup) {
	rg.Use(middleware.InitGuard(m.auth))

	// 会话组（D-P11：未登录一律 AUTH_001）。
	sess := rg.Group("", middleware.AuthRequired(m.auth))
	sess.GET("/config/detail", m.h.ConfigDetail)
	sess.GET("/cert/status", m.h.CertStatus)
	sess.GET("/menu/list", m.h.MenuList)
	sess.GET("/system/version", m.h.Version)
	sess.GET("/appearance/get", m.h.AppearanceGet) // v3.7（D-P28）：路径统一三段式
	sess.GET("/language/get", m.h.LanguageGet)     // v3.7（D-P27）

	// 外观与界面语言按账号保存，两角色都能改自己的（不进 admin 写组）。
	own := sess.Group("", middleware.CsrfGuard())
	own.POST("/appearance/update", m.h.AppearanceUpdate)
	own.POST("/language/update", m.h.LanguageUpdate)

	// 变更组（CsrfGuard → RoleRequired(admin)，§3.1 链序）。
	write := sess.Group("", middleware.CsrfGuard(), middleware.RequireRole(authsvc.RoleAdmin))
	write.POST("/config/update", m.h.ConfigUpdate)
	write.POST("/config/update-session", m.h.ConfigUpdateSession)
	write.POST("/config/regenerate-entry-path", m.h.RegenerateEntryPath)
	write.POST("/config/upload-certificate", m.h.UploadCertificate)
	write.POST("/cert/request", m.h.CertRequest)
	write.POST("/cert/retry-renewal", m.h.RetryRenewal)
	write.POST("/cert/deploy", m.h.CertDeploy) // v3.4（D-P26/F3）
	write.POST("/cert/detach", m.h.CertDetach) // v3.4（D-P26/F4）
	write.POST("/system/update-check", m.h.UpdateCheck)
}

// LanguageResolver 供全局请求语言中间件解析面板默认 / 账号语言（v0.8.0）。
func (m *Module) LanguageResolver() i18n.Resolver { return m.svc }

// 编译期断言：Module 实现 api.Module 契约。
var _ api.Module = (*Module)(nil)

// bindError 将 gin 绑定错误转 AUTH_012（body 字段级提示）。
func bindError(err error) *errcode.Error {
	// 绑定错误原文为技术信息（Go/encoding-json 输出），中英请求同文原样透出。
	return errcode.ErrValidation.WithFields(errcode.Field("body", err.Error(), err.Error()))
}

// errcodeUnauthenticated 返回 AUTH_001（身份缺失兜底；正常链路下
// AuthRequired 已拦截，防御性双保险）。
func errcodeUnauthenticated() *errcode.Error { return errcode.ErrUnauthenticated }
