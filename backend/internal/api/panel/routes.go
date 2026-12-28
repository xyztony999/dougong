package panel

import (
	"github.com/dougong/dougong/backend/internal/api"
	"github.com/dougong/dougong/backend/internal/api/middleware"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	panelsvc "github.com/dougong/dougong/backend/internal/service/panel"
	"github.com/gin-gonic/gin"
)

// Module 是 panel-core 路由模块（实现 api.Module，挂载 /panel 前缀）。
// 中间件链（api v2.0 §3.1 顺序固定）：EntryPathGuard → HostGuard（main 以
// net/http 包装器挂在 gin engine 之外）→ InitGuard → AuthRequired →
// CsrfGuard(POST) → RequirePerm。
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

// Register 注册 23 接口（api v3.11 §3.3 权限矩阵：GET 8 项两角色〔+update/status；
// v3.11 +menu-prefs/get〕，POST 3 项为两角色 / 自定义角色改自己偏好 +CSRF
// （v3.7 +appearance/update·language/update；v3.11 +menu-prefs/update），
// POST 13 项 admin+CSRF——v0.7 +config/update-session；v3.4 +cert/deploy·cert/detach；
// v3.8 +update/download·install·rollback；D-P11 全部要求会话、无公开端点）。
func (m *Module) Register(rg *gin.RouterGroup) {
	rg.Use(middleware.InitGuard(m.auth))

	// 会话组（D-P11：未登录一律 AUTH_001）。v2.12：读写守卫按权限键
	// （RequirePerm）——自助偏好/菜单/会话仅需登录；查看类 panel.view。
	sess := rg.Group("", middleware.AuthRequired(m.auth))
	sess.GET("/config/detail", middleware.RequirePerm(authsvc.PermPanelView), m.h.ConfigDetail)
	sess.GET("/cert/status", middleware.RequirePerm(authsvc.PermPanelView), m.h.CertStatus)
	sess.GET("/menu/list", m.h.MenuList)
	sess.GET("/system/version", middleware.RequirePerm(authsvc.PermPanelView), m.h.Version)
	sess.GET("/appearance/get", m.h.AppearanceGet) // v3.7（D-P28）：路径统一三段式
	sess.GET("/language/get", m.h.LanguageGet)     // v3.7（D-P27）
	// v3.11（D-P35/D-P36）：侧栏菜单显示偏好——登录会话即可，仅读写本人偏好，
	// 不挂 RequirePerm（admin / readonly / 自定义角色均可访问）。
	sess.GET("/menu-prefs/get", m.h.MenuPrefsGet)
	// v3.8（D-P34）：更新状态视图两角色全可看（readonly 持 panel.view，v2.12
	// 映射按 panel.view 保持只读行为不变）。
	sess.GET("/update/status", middleware.RequirePerm(authsvc.PermPanelView), m.h.UpdateStatus)

	// 外观、界面语言与菜单显示按账号保存，两角色与自定义角色都能改自己的
	// （不进 admin 写组；v3.11 +menu-prefs/update）。
	own := sess.Group("", middleware.CsrfGuard())
	own.POST("/appearance/update", m.h.AppearanceUpdate)
	own.POST("/language/update", m.h.LanguageUpdate)
	own.POST("/menu-prefs/update", m.h.MenuPrefsUpdate)

	// 变更组（CsrfGuard → RequirePerm(panel.settings / panel.cert / panel.update)，
	// §3.1 链序；v2.12 按 §D 映射）。
	settings := sess.Group("", middleware.CsrfGuard(), middleware.RequirePerm(authsvc.PermPanelSettings))
	settings.POST("/config/update", m.h.ConfigUpdate)
	settings.POST("/config/update-session", m.h.ConfigUpdateSession)
	settings.POST("/config/regenerate-entry-path", m.h.RegenerateEntryPath)
	cert := sess.Group("", middleware.CsrfGuard(), middleware.RequirePerm(authsvc.PermPanelCert))
	cert.POST("/config/upload-certificate", m.h.UploadCertificate)
	cert.POST("/cert/request", m.h.CertRequest)
	cert.POST("/cert/retry-renewal", m.h.RetryRenewal)
	cert.POST("/cert/deploy", m.h.CertDeploy) // v3.4（D-P26/F3）
	cert.POST("/cert/detach", m.h.CertDetach) // v3.4（D-P26/F4）
	update := sess.Group("", middleware.CsrfGuard(), middleware.RequirePerm(authsvc.PermPanelUpdate))
	update.POST("/system/update-check", m.h.UpdateCheck)
	// v3.8（D-P34，ADR-037）：在线更新下载 / 安装 / 回滚（admin+CSRF；online_update=0 时
	// 一律 PANEL_016）。
	update.POST("/update/download", m.h.UpdateDownload)
	update.POST("/update/install", m.h.UpdateInstall)
	update.POST("/update/rollback", m.h.UpdateRollback)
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
