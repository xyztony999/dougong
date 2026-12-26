package fileman

import (
	"strconv"

	"github.com/dougong/dougong/backend/internal/api/response"
	"github.com/dougong/dougong/backend/internal/errcode"
	filemansvc "github.com/dougong/dougong/backend/internal/service/fileman"
	"github.com/gin-gonic/gin"
)

// ---- v1.3（B3）：搜索 / 路径解析 / 版本历史 / 磁盘配额 ----

func parseIDField(c *gin.Context, raw string) (int64, bool) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
			"id", "id 须为正整数", "id must be a positive integer")))
		return 0, false
	}
	return id, true
}

// Search GET /files/entry/search（admin+readonly）：query {path, q, recursive?}。
func (h *Handler) Search(c *gin.Context) {
	recursive := true
	if raw := c.Query("recursive"); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
				"recursive", "recursive 须为布尔值", "recursive must be a boolean")))
			return
		}
		recursive = v
	}
	data, err := h.svc.Search(c.Request.Context(), c.Query("path"), c.Query("q"), recursive)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// Resolve GET /files/entry/resolve（admin+readonly）：query {path}。
func (h *Handler) Resolve(c *gin.Context) {
	data, err := h.svc.Resolve(c.Request.Context(), c.Query("path"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// VersionList GET /files/version/list（admin）：query {path}。
func (h *Handler) VersionList(c *gin.Context) {
	data, err := h.svc.VersionList(c.Request.Context(), c.Query("path"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// VersionContent GET /files/version/content（admin）：query {id}。
func (h *Handler) VersionContent(c *gin.Context) {
	id, ok := parseIDField(c, c.Query("id"))
	if !ok {
		return
	}
	data, err := h.svc.VersionContent(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// versionIDRequest 是 version/restore 与 quota/delete·refresh 共用请求体。
type versionIDRequest struct {
	ID int64 `json:"id"`
}

// VersionRestore POST /files/version/restore（admin+CSRF）：req {id}。
func (h *Handler) VersionRestore(c *gin.Context) {
	var req versionIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	actor, ok := identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	if req.ID <= 0 {
		response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
			"id", "id 须为正整数", "id must be a positive integer")))
		return
	}
	data, err := h.svc.VersionRestore(c.Request.Context(), actor, req.ID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// VersionSetting GET /files/version/setting（admin）。
func (h *Handler) VersionSetting(c *gin.Context) {
	data, err := h.svc.VersionSetting(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// versionSettingSaveRequest 是 version/setting-save 请求体。
type versionSettingSaveRequest struct {
	KeepPerFile   *int   `json:"keepPerFile"`
	CapacityBytes *int64 `json:"capacityBytes"`
}

// VersionSettingSave POST /files/version/setting-save（admin+CSRF）。
func (h *Handler) VersionSettingSave(c *gin.Context) {
	var req versionSettingSaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	actor, ok := identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	if req.KeepPerFile == nil || req.CapacityBytes == nil {
		var fields []errcode.FieldError
		if req.KeepPerFile == nil {
			fields = append(fields, errcode.Field("keepPerFile", "必填", "Required"))
		}
		if req.CapacityBytes == nil {
			fields = append(fields, errcode.Field("capacityBytes", "必填", "Required"))
		}
		response.Fail(c, errcode.ErrValidation.WithFields(fields...))
		return
	}
	data, err := h.svc.VersionSettingSave(c.Request.Context(), actor, *req.KeepPerFile, *req.CapacityBytes)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// QuotaList GET /files/quota/list（admin+readonly）。
func (h *Handler) QuotaList(c *gin.Context) {
	data, err := h.svc.QuotaList(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// QuotaUsage GET /files/quota/usage（admin+readonly）：query {path}。
func (h *Handler) QuotaUsage(c *gin.Context) {
	data, err := h.svc.QuotaUsage(c.Request.Context(), c.Query("path"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// QuotaAlertList GET /files/quota/alert-list（admin+readonly）：query {limit?}。
func (h *Handler) QuotaAlertList(c *gin.Context) {
	limit := 0
	if raw := c.Query("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
				"limit", "limit 须为整数", "limit must be an integer")))
			return
		}
		limit = n
	}
	data, err := h.svc.QuotaAlertList(c.Request.Context(), limit)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// QuotaCreate POST /files/quota/create（admin+CSRF）。
func (h *Handler) QuotaCreate(c *gin.Context) {
	var req filemansvc.QuotaCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	actor, ok := identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	data, err := h.svc.QuotaCreate(c.Request.Context(), actor, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// QuotaUpdate POST /files/quota/update（admin+CSRF）。
func (h *Handler) QuotaUpdate(c *gin.Context) {
	var req filemansvc.QuotaUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	actor, ok := identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	if req.ID <= 0 {
		response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
			"id", "id 须为正整数", "id must be a positive integer")))
		return
	}
	data, err := h.svc.QuotaUpdate(c.Request.Context(), actor, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// QuotaDelete POST /files/quota/delete（admin+CSRF）：req {id}。
func (h *Handler) QuotaDelete(c *gin.Context) {
	var req versionIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	actor, ok := identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	if req.ID <= 0 {
		response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
			"id", "id 须为正整数", "id must be a positive integer")))
		return
	}
	data, err := h.svc.QuotaDelete(c.Request.Context(), actor, req.ID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// QuotaRefresh POST /files/quota/refresh（admin+CSRF）：req {id}。
func (h *Handler) QuotaRefresh(c *gin.Context) {
	var req versionIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	if _, ok := identity(c); !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	if req.ID <= 0 {
		response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
			"id", "id 须为正整数", "id must be a positive integer")))
		return
	}
	data, err := h.svc.QuotaRefresh(c.Request.Context(), req.ID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}
