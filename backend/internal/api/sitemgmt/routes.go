// Package sitemgmt 是网站管理（site-mgmt，核心卖点）模块 HTTP 传输层
// （18 接口薄壳：绑定 → service → 包络响应；业务逻辑一律在 service，
// api-site-mgmt.md §3.1/§4.2.4/§4.1.4）。
package sitemgmt

import (
	"github.com/dougong/dougong/backend/internal/api"
	"github.com/dougong/dougong/backend/internal/api/middleware"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	sitesvc "github.com/dougong/dougong/backend/internal/service/sitemgmt"
	"github.com/gin-gonic/gin"
)

// Module 是网站管理路由模块（实现 api.Module，挂载 /sites 前缀）。
// 中间件链（api §3.1）：InitGuard → AuthRequired → [GET 两角色 / GET admin
// 专属] / [POST → CsrfGuard → RequirePerm(admin)]；WritePipeline 与 nginx
// 可用性预检为服务层编排（§3.1 明文「非中间件」）。
type Module struct {
	auth *authsvc.Service
	svc  *sitesvc.Service
	h    *Handler
}

// NewModule 构造模块。
func NewModule(auth *authsvc.Service, svc *sitesvc.Service) *Module {
	return &Module{auth: auth, svc: svc, h: NewHandler(svc)}
}

// Prefix 挂载前缀 /sites（api §3.1 域段）。
func (m *Module) Prefix() string { return "/sites" }

// Register 注册 36 接口（§3.3 权限矩阵：site/list·site/detail·cert/list·
// log/tail 两角色（D0 口径+ADR-018 全可看）；编辑前置读取 site/source、
// 建站候选 php-pools/list、移除预检 site/remove-preview〔v0.7〕随写接口
// admin；全部写 admin+CSRF）。
func (m *Module) Register(rg *gin.RouterGroup) {
	rg.Use(middleware.InitGuard(m.auth))

	// 读组 A（GET；两角色同等——查看类，D0 口径 + ADR-018）。v3.5：php-pools
	// list/detail 放开两角色（pool 清单成为查看面）。
	readBoth := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.RequirePerm(authsvc.PermSiteView))
	readBoth.GET("/site/list", m.h.List)
	readBoth.GET("/site/detail", m.h.Detail)
	readBoth.GET("/log/tail", m.h.TailLog)
	readBoth.GET("/cert/list", m.h.ListCerts)
	readBoth.GET("/php-pools/list", m.h.ListPhpPools)
	readBoth.GET("/php-pools/detail", m.h.PoolDetail)

	// 读组 B（GET；admin 专属——编辑前置读取与建站候选，§3.3 矩阵）。
	readManage := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.RequirePerm(authsvc.PermSiteManage))
	readManage.GET("/site/source", m.h.ReadSource)
	readManage.GET("/dns-credential/list", m.h.DnsCredentialList) // v2.0 D-20（敏感配置最小暴露）
	readManage.GET("/site/remove-preview", m.h.RemovePreview)     // v0.7（删除/移出管理前置读取）
	readAdmin := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.RequirePerm(authsvc.PermSiteCertExport))
	readAdmin.GET("/cert/export", m.h.CertExport) // v3.6（证书导出：数据取出含私钥，保留权限仅内置 admin）

	// 写组（POST 全部 admin 专属 + CSRF，R-02）。
	write := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.CsrfGuard(), middleware.RequirePerm(authsvc.PermSiteManage))
	write.POST("/site/create", m.h.Create)
	write.POST("/site/update", m.h.Update)
	write.POST("/proxy/update", m.h.UpdateProxy)
	write.POST("/site/source-save", m.h.SaveSource)
	write.POST("/site/enable", m.h.Enable)
	write.POST("/site/disable", m.h.Disable)
	write.POST("/nginx/reload", m.h.Reload)
	write.POST("/site/delete", m.h.DeleteSite)                // v0.7 D-25
	write.POST("/site/unmanage", m.h.UnmanageSite)            // v0.7 D-26
	write.POST("/site/manage", m.h.ManageSite)                // v0.7 D-26
	write.POST("/site/security-headers", m.h.SecurityHeaders) // v0.7 D-27
	write.POST("/cert/request", m.h.CertRequest)
	write.POST("/cert/deploy", m.h.CertDeploy)
	write.POST("/cert/undeploy", m.h.CertUndeploy)
	write.POST("/cert/retry-renewal", m.h.CertRetryRenewal)
	write.POST("/cert/renew", m.h.CertRenew)                      // v1.2 D-18
	write.POST("/cert/replace", m.h.CertReplace)                  // v1.2 D-18
	write.POST("/dns-credential/create", m.h.DnsCredentialCreate) // v2.0 D-20
	write.POST("/dns-credential/delete", m.h.DnsCredentialDelete) // v2.0 D-20
	write.POST("/cert/delete", m.h.CertDelete)
	// v3.5（D-28/D-29）：PHP-FPM pool 管理 + 站点 PHP 版本切换。
	write.POST("/php-pools/create", m.h.PoolCreate)
	write.POST("/php-pools/update", m.h.PoolUpdate)
	write.POST("/php-pools/delete", m.h.PoolDelete)
	write.POST("/site/php-switch", m.h.PHPSwitch)
	// v3.6（D-34/D-36）：TLS/OCSP 与未加载配置块迁移。
	write.POST("/site/tls", m.h.SetTLS)
	write.POST("/site/migrate-config", m.h.MigrateConfig)
}

// 编译期断言：Module 实现 api.Module 契约。
var _ api.Module = (*Module)(nil)
