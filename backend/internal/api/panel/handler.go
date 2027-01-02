// Package panel 是面板基座（panel-core）模块 HTTP 传输层（10 接口，薄壳：
// 绑定 → service → 包络响应；业务逻辑一律在 service，api-panel-core.md v2.0 §4.1.4）。
package panel

import (
	"github.com/dougong/dougong/backend/internal/api/middleware"
	"github.com/dougong/dougong/backend/internal/api/response"
	"github.com/dougong/dougong/backend/internal/errcode"
	panelsvc "github.com/dougong/dougong/backend/internal/service/panel"
	"github.com/gin-gonic/gin"
)

// Handler 聚合 panel-core 接口的 service 依赖。
type Handler struct {
	svc *panelsvc.Service
}

// NewHandler 构造 handler。
func NewHandler(svc *panelsvc.Service) *Handler { return &Handler{svc: svc} }

// ---- 配置（4） ----

// ConfigDetail GET /panel/config/detail（admin+readonly）：配置单例全量读取
// （含生效状态、会话时长与访问频次只读透传）。clientIp=本次请求识别出的来源
// 地址（D-P25：gin c.ClientIP()，供管理员核对反向代理/CDN 部署下的来源识别）。
func (h *Handler) ConfigDetail(c *gin.Context) {
	view, err := h.svc.Detail(c.Request.Context(), c.ClientIP())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, view)
}

// ConfigUpdate POST /panel/config/update（admin）：配置项部分更新
// （生效分类判定；响应为更新后配置视图）。
func (h *Handler) ConfigUpdate(c *gin.Context) {
	var req panelsvc.UpdateConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcodeUnauthenticated())
		return
	}
	view, err := h.svc.UpdateConfig(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, view)
}

// ConfigUpdateSession POST /panel/config/update-session（admin，v0.7 D-P23/B6）：
// 会话时长设置（写配置文件、重启生效；环境变量接管态 PANEL_013、写失败
// PANEL_014；响应含运行值与待生效值并呈）。
func (h *Handler) ConfigUpdateSession(c *gin.Context) {
	var req panelsvc.UpdateSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcodeUnauthenticated())
		return
	}
	res, err := h.svc.UpdateSession(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, res)
}

// RegenerateEntryPath POST /panel/config/regenerate-entry-path（admin）：
// 重新生成随机安全入口路径。
func (h *Handler) RegenerateEntryPath(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcodeUnauthenticated())
		return
	}
	res, err := h.svc.RegenerateEntryPath(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, res)
}

// UploadCertificate POST /panel/config/upload-certificate（admin）：
// 导入证书与私钥（PEM 文本 JSON 字段，D-P05）。
func (h *Handler) UploadCertificate(c *gin.Context) {
	var req panelsvc.UploadCertificateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcodeUnauthenticated())
		return
	}
	res, err := h.svc.UploadCertificate(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, res)
}

// ---- 面板证书（3，v2.0 ADR-029） ----

// CertStatus GET /panel/cert/status（admin+readonly）：面板证书状态视图
// （来源/推算状态/失败原因/ACME 概要，D-P13）。
func (h *Handler) CertStatus(c *gin.Context) {
	res, err := h.svc.CertStatus(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, res)
}

// CertRequest POST /panel/cert/request（admin）：面板证书 ACME 申请（HTTP-01
// 经已有 nginx，同步终态 ≤120s，D-P13/D-P15）。
func (h *Handler) CertRequest(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcodeUnauthenticated())
		return
	}
	var req panelsvc.CertRequestInput
	if c.Request.Body != nil && c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Fail(c, bindError(err))
			return
		}
	}
	res, err := h.svc.RequestCert(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, res)
}

// RetryRenewal POST /panel/cert/retry-renewal（admin）：renew_failed 手动重试
// （4.1.3 同一通道，同步终态）。
func (h *Handler) RetryRenewal(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcodeUnauthenticated())
		return
	}
	res, err := h.svc.RetryRenewal(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, res)
}

// CertDeploy POST /panel/cert/deploy（admin，v3.4 D-P26/F3）：证书表已有证书
// 安装到面板（PANEL_015 不可安装 / CERT_001 不存在语义见 service）。
func (h *Handler) CertDeploy(c *gin.Context) {
	var req panelsvc.CertDeployRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	if req.CertID <= 0 { // 单必填字段（I-05：AUTH_012 fields 通道）
		response.FailWith(c, errcode.ErrValidation.WithFields(errcode.Field(
			"certId", "certId 必填且须为正整数", "certId is required and must be a positive integer")))
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcodeUnauthenticated())
		return
	}
	res, err := h.svc.CertDeploy(c.Request.Context(), id, req.CertID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, res)
}

// CertDetach POST /panel/cert/detach（admin，v3.4 D-P26/F4）：解除面板证书
// （删 panel_cert 行 + https_mode=off；无前置条件，幂等语义见 service）。
func (h *Handler) CertDetach(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcodeUnauthenticated())
		return
	}
	res, err := h.svc.CertDetach(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, res)
}

// ---- 菜单与系统（3） ----

// MenuList GET /panel/menu/list（admin+readonly）：菜单树（按操作者角色
// 服务端过滤，D-P07）。
func (h *Handler) MenuList(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcodeUnauthenticated())
		return
	}
	response.OK(c, gin.H{"items": h.svc.MenuListFor(id.Role, id.Permissions)})
}

// Version GET /panel/system/version（admin+readonly）：版本与构建信息
// （构建期 ldflags 注入，FR-03）。
func (h *Handler) Version(c *gin.Context) {
	response.OK(c, panelsvc.GetVersionInfo())
}

// UpdateCheck POST /panel/system/update-check（admin）：触发一次版本检查
// （双重门控，I-P05；v3.12 D-P37/D-P38：亦由管理员登录后自动检查一次复用，
// 响应 additive 扩展 releaseNotes / releaseNotesTruncated / releaseUrl；失败
// 不自动重试，D-P09）。
func (h *Handler) UpdateCheck(c *gin.Context) {
	res, err := h.svc.UpdateCheck(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, res)
}

// AppearanceGet GET /panel/appearance/get（两角色，v3.7 D-P28 路径统一三段式）：
// 该账号的明暗模式与配色主题（theme/explicit/palette/paletteExplicit）。
func (h *Handler) AppearanceGet(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcodeUnauthenticated())
		return
	}
	view, err := h.svc.Appearance(c.Request.Context(), id.UserID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, view)
}

// AppearanceUpdate POST /panel/appearance/update（两角色 + CSRF，v3.7 D-P28）：
// 保存该账号的明暗模式与/或配色主题（至少一项；未提供项不变）。
func (h *Handler) AppearanceUpdate(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcodeUnauthenticated())
		return
	}
	var req panelsvc.UpdateAppearanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	view, err := h.svc.UpdateAppearance(c.Request.Context(), id.UserID, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, view)
}

// LanguageGet GET /panel/language/get（两角色，v3.7 D-P27）：该账号的界面
// 语言偏好视图 {lang, explicit, default}。
func (h *Handler) LanguageGet(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcodeUnauthenticated())
		return
	}
	view, err := h.svc.Language(c.Request.Context(), id.UserID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, view)
}

// LanguageUpdate POST /panel/language/update（两角色 + CSRF，v3.7 D-P27）：
// 保存该账号的界面语言偏好（zh-CN / en-US；非法值 AUTH_012 fields field=lang；
// 不写审计）。成功后下一次请求即按新语言解析错误文案。
func (h *Handler) LanguageUpdate(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcodeUnauthenticated())
		return
	}
	var req panelsvc.UpdateLanguageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	view, err := h.svc.UpdateLanguage(c.Request.Context(), id.UserID, req.Lang)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, view)
}
