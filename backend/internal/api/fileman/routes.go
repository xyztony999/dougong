// Package fileman 是文件管理器模块 HTTP 传输层（薄壳：绑定 → service
// → 包络响应；业务逻辑一律在 service，api-file-manager.md §3.1/§3.3/§4）。
package fileman

import (
	"github.com/dougong/dougong/backend/internal/api"
	"github.com/dougong/dougong/backend/internal/api/middleware"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	filemansvc "github.com/dougong/dougong/backend/internal/service/fileman"
	"github.com/gin-gonic/gin"
)

// Module 是文件管理器路由模块（实现 api.Module，挂载 /files 前缀）。
// 中间件链（api §3.1）：InitGuard → AuthRequired → CsrfGuard(POST) →
// RequirePerm（entry/list 与 trash/list 两角色「全可看」ADR-018；白名单
// 配置/全部写/下载/编辑读取 admin 专属）。
type Module struct {
	auth *authsvc.Service // account-auth 中间件契约实现（InitGuard/AuthRequired 消费）
	svc  *filemansvc.Service
	h    *Handler
}

// NewModule 构造模块。
func NewModule(auth *authsvc.Service, svc *filemansvc.Service) *Module {
	return &Module{auth: auth, svc: svc, h: NewHandler(svc)}
}

// Prefix 挂载前缀 /files（api §3.1 域段）。
func (m *Module) Prefix() string { return "/files" }

// Register 注册接口（§3.3 权限矩阵：读组两角色含回收站设置；目录打包下载与
// 单文件下载同为数据取出，归 admin 读组（ADR-018 只读禁上传下载）；分块状态
// admin 只读；写组 admin 专属 + CSRF。readonly 越界由 RequirePerm
// 拦截返回 AUTH_008，接口层不自建权限分支）。
func (m *Module) Register(rg *gin.RouterGroup) {
	rg.Use(middleware.InitGuard(m.auth))

	// 读组·两角色（GET 豁免 CSRF；ADR-018 全可看；v2.12 权限键 file.view）。
	both := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.RequirePerm(authsvc.PermFileView))
	both.GET("/entry/list", m.h.List)
	// v1.3（B3）：搜索 / 路径解析 / 配额查看（查看类两角色）。
	both.GET("/entry/search", m.h.Search)
	both.GET("/entry/resolve", m.h.Resolve)
	both.GET("/quota/list", m.h.QuotaList)
	both.GET("/quota/usage", m.h.QuotaUsage)
	both.GET("/quota/alert-list", m.h.QuotaAlertList)
	both.GET("/trash/list", m.h.TrashList)
	both.GET("/trash/cleanup", m.h.TrashCleanupGet)

	// 下载类（v2.12 权限键 file.download，敏感可授予；readonly 无）。
	download := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.RequirePerm(authsvc.PermFileDownload))
	download.GET("/entry/download", m.h.Download)
	download.GET("/entry/archive-download", m.h.ArchiveDownload)
	download.GET("/entry/content", m.h.Content)
	// v1.3（B3）：版本历史（版本内容下载归 file.download；清单与设置归 file.manage）。
	download.GET("/version/content", m.h.VersionContent)

	// 管理读组（安全配置/编辑前置/chown 候选/分块续传查询；v2.12 file.manage，
	// 保持 readonly 不可达与既有边界）。
	adminRead := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.RequirePerm(authsvc.PermFileManage))
	adminRead.GET("/path-scope/get", m.h.ScopeGet)
	adminRead.GET("/system-accounts/list", m.h.SystemAccounts)
	adminRead.GET("/upload/chunk-status", m.h.ChunkStatus)
	adminRead.GET("/version/list", m.h.VersionList)
	adminRead.GET("/version/setting", m.h.VersionSetting)

	// 写组·admin 专属 + CSRF（R-02；v2.12 file.manage）。
	write := rg.Group("", middleware.AuthRequired(m.auth),
		middleware.CsrfGuard(), middleware.RequirePerm(authsvc.PermFileManage))
	write.POST("/path-scope/update", m.h.ScopeUpdate)
	write.POST("/entry/upload", m.h.Upload)
	write.POST("/upload/chunk-init", m.h.ChunkInit)
	write.POST("/upload/chunk", m.h.ChunkUpload)
	write.POST("/upload/chunk-complete", m.h.ChunkComplete)
	write.POST("/entry/content-save", m.h.ContentSave)
	write.POST("/entry/create", m.h.Create)
	write.POST("/entry/rename", m.h.Rename)
	write.POST("/entry/move", m.h.Move)
	write.POST("/entry/delete", m.h.Delete)
	write.POST("/entry/chmod", m.h.Chmod)
	write.POST("/entry/chown", m.h.Chown)
	write.POST("/entry/archive", m.h.Archive)
	write.POST("/entry/unarchive", m.h.Unarchive)
	write.POST("/trash/restore", m.h.TrashRestore)
	write.POST("/trash/purge", m.h.TrashPurge)
	write.POST("/trash/cleanup/update", m.h.TrashCleanupUpdate)
	// v1.3（B3）：版本恢复/设置与配额写接口（admin+CSRF）。
	write.POST("/version/restore", m.h.VersionRestore)
	write.POST("/version/setting-save", m.h.VersionSettingSave)
	write.POST("/quota/create", m.h.QuotaCreate)
	write.POST("/quota/update", m.h.QuotaUpdate)
	write.POST("/quota/delete", m.h.QuotaDelete)
	write.POST("/quota/refresh", m.h.QuotaRefresh)
}

// 编译期断言：Module 实现 api.Module 契约。
var _ api.Module = (*Module)(nil)
