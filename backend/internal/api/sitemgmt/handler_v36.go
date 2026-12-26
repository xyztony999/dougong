package sitemgmt

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/dougong/dougong/backend/internal/api/response"
	"github.com/dougong/dougong/backend/internal/errcode"
	sitesvc "github.com/dougong/dougong/backend/internal/service/sitemgmt"
	"github.com/gin-gonic/gin"
)

// ---- v3.6（B3）：证书导出 / TLS 与 OCSP / 未加载配置块迁移 ----

// CertExport GET /sites/cert/export（admin；GET 数据取出含私钥，写响应头前
// 已记 security 审计）。
func (h *Handler) CertExport(c *gin.Context) {
	id, err := strconv.ParseInt(c.Query("certId"), 10, 64)
	if err != nil || id <= 0 {
		response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
			"certId", "certId 须为正整数", "certId must be a positive integer")))
		return
	}
	bundle, berr := h.svc.CertExport(c.Request.Context(), identity(c), id)
	if berr != nil {
		response.Fail(c, berr)
		return
	}
	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", `attachment; filename="`+bundle.FileName+`"`)
	c.Status(http.StatusOK)
	if _, werr := c.Writer.Write(bundle.Data); werr != nil {
		slog.WarnContext(c.Request.Context(), "site-mgmt: cert export stream interrupted",
			"cert", id, "err", werr)
	}
}

// SetTLS POST /sites/site/tls（admin+CSRF）：TLS 版本/加密套件 + OCSP 装订。
func (h *Handler) SetTLS(c *gin.Context) {
	var req sitesvc.TLSRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	data, err := h.svc.SetTLS(c.Request.Context(), identity(c), req)
	h.respond(c, data, err)
}

// MigrateConfig POST /sites/site/migrate-config（admin+CSRF）：未加载配置块迁移。
func (h *Handler) MigrateConfig(c *gin.Context) {
	var req sitesvc.MigrateConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	data, err := h.svc.MigrateConfig(c.Request.Context(), identity(c), req)
	h.respond(c, data, err)
}
