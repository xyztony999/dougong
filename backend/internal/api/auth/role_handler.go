package auth

import (
	"github.com/dougong/dougong/backend/internal/api/middleware"
	"github.com/dougong/dougong/backend/internal/api/response"
	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	"github.com/gin-gonic/gin"
)

// role_handler.go 是 v2.12 角色与权限管理五接口薄壳（api-account-auth.md
// v2.12 §A/B）：role/list、permission/list（GET）、role/create·update·delete
// （POST+CSRF）；权限守卫 account.role.manage（保留，仅内置 admin）。

func (h *Handler) RoleList(c *gin.Context) {
	data, err := h.svc.ListRoles(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

func (h *Handler) PermissionList(c *gin.Context) {
	data, err := h.svc.ListPermissions(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

func (h *Handler) RoleCreate(c *gin.Context) {
	var req authsvc.RoleCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	data, err := h.svc.CreateRole(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

func (h *Handler) RoleUpdate(c *gin.Context) {
	var req authsvc.RoleUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	data, err := h.svc.UpdateRole(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

func (h *Handler) RoleDelete(c *gin.Context) {
	var req struct {
		RoleID int64 `json:"roleId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	data, err := h.svc.DeleteRole(c.Request.Context(), id, req.RoleID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}
