package serversecurity

import (
	"errors"
	"io"

	"github.com/dougong/dougong/backend/internal/api/middleware"
	"github.com/dougong/dougong/backend/internal/api/response"
	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	secsvc "github.com/dougong/dougong/backend/internal/service/serversecurity"
	"github.com/gin-gonic/gin"
)

// Handler 聚合 server-security 接口的 service 依赖（handler 薄壳：绑定 →
// 身份 → service → 包络）。
type Handler struct {
	svc *secsvc.Service
}

// NewHandler 构造 handler。
func NewHandler(svc *secsvc.Service) *Handler { return &Handler{svc: svc} }

// bindJSON 绑定 POST 请求体（空体视为零值——可选字段由 service 校验；绑定失败
// → SEC_001 data.fields）。
func bindJSON(c *gin.Context, req any) *errcode.Error {
	if c.Request == nil || c.Request.Body == nil {
		return nil
	}
	err := c.ShouldBindJSON(req)
	if err == nil {
		return nil
	}
	if errors.Is(err, io.EOF) {
		return nil // 空请求体：按零值处理（如 {confirmDanger?} 接口允许缺省空体）
	}
	return errcode.ErrSecInvalidParam.WithFields(errcode.Field("body", "请求体不是合法 JSON 或字段类型不正确", "request body is not valid JSON or has wrong field types"))
}

// identity 读取当前认证身份（AuthRequired 链路下必达；防御性返回 AUTH_001）。
func identity(c *gin.Context) (*authsvc.Identity, bool) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return nil, false
	}
	return id, true
}

// ok / fail 响应辅助。
func ok(c *gin.Context, data any)    { response.OK(c, data) }
func fail(c *gin.Context, err error) { response.Fail(c, err) }

// ---------- 读接口（15 GET） ----------

// TaskList GET /security/task/list
func (h *Handler) TaskList(c *gin.Context) {
	data, err := h.svc.TaskList(c.Request.Context(), c.Query("action"), c.Query("status"), c.Query("page"), c.Query("pageSize"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// TaskDetail GET /security/task/detail
func (h *Handler) TaskDetail(c *gin.Context) {
	data, err := h.svc.TaskDetail(c.Request.Context(), c.Query("taskId"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// SshStatus GET /security/ssh/status
func (h *Handler) SshStatus(c *gin.Context) {
	data, err := h.svc.SshStatus(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// SshConfig GET /security/ssh/config
func (h *Handler) SshConfig(c *gin.Context) {
	data, err := h.svc.SshConfig(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// SshKeyList GET /security/ssh-key/list
func (h *Handler) SshKeyList(c *gin.Context) {
	data, err := h.svc.SshKeyList(c.Request.Context(), c.Query("user"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// Fail2banStatus GET /security/fail2ban/status
func (h *Handler) Fail2banStatus(c *gin.Context) {
	data, err := h.svc.Fail2banStatus(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// Fail2banLogs GET /security/fail2ban/logs
func (h *Handler) Fail2banLogs(c *gin.Context) {
	data, err := h.svc.Fail2banLogs(c.Request.Context(), c.Query("lines"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// JailGet GET /security/jail/get
func (h *Handler) JailGet(c *gin.Context) {
	data, err := h.svc.JailGet(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// BanList GET /security/ban/list
func (h *Handler) BanList(c *gin.Context) {
	data, err := h.svc.BanList(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// UserList GET /security/user/list
func (h *Handler) UserList(c *gin.Context) {
	data, err := h.svc.UserList(c.Request.Context(), c.Query("keyword"), c.Query("filter"), c.Query("page"), c.Query("pageSize"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// UserDetail GET /security/user/detail
func (h *Handler) UserDetail(c *gin.Context) {
	data, err := h.svc.UserDetail(c.Request.Context(), c.Query("user"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// GroupList GET /security/group/list
func (h *Handler) GroupList(c *gin.Context) {
	data, err := h.svc.GroupList(c.Request.Context(), c.Query("keyword"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// SudoList GET /security/sudo/list
func (h *Handler) SudoList(c *gin.Context) {
	data, err := h.svc.SudoList(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// CheckScan GET /security/check/scan
func (h *Handler) CheckScan(c *gin.Context) {
	data, err := h.svc.CheckScan(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// UpdateList GET /security/update/list
func (h *Handler) UpdateList(c *gin.Context) {
	data, err := h.svc.UpdateList(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// ---------- 写接口（26 POST） ----------

// SshUpdate POST /security/ssh/update
func (h *Handler) SshUpdate(c *gin.Context) {
	var req secsvc.SshUpdateRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.SshUpdate(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// SshKeyAdd POST /security/ssh-key/add
func (h *Handler) SshKeyAdd(c *gin.Context) {
	var req secsvc.SshKeyAddRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.SshKeyAdd(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// SshKeyDelete POST /security/ssh-key/delete
func (h *Handler) SshKeyDelete(c *gin.Context) {
	var req secsvc.SshKeyDeleteRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.SshKeyDelete(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// SshKeyFixPermissions POST /security/ssh-key/fix-permissions
func (h *Handler) SshKeyFixPermissions(c *gin.Context) {
	var req secsvc.SshKeyFixRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.SshKeyFixPermissions(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// Fail2banInstall POST /security/fail2ban/install
func (h *Handler) Fail2banInstall(c *gin.Context) {
	var req secsvc.ConfirmRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.Fail2banInstall(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// fail2banServiceOp 是 start/stop/restart/enable/disable 共用绑定与调用。
func (h *Handler) fail2banServiceOp(c *gin.Context, action string) {
	var req secsvc.ConfirmRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.Fail2banServiceOp(c.Request.Context(), actor, action, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// Fail2banStart POST /security/fail2ban/start
func (h *Handler) Fail2banStart(c *gin.Context) { h.fail2banServiceOp(c, "start") }

// Fail2banStop POST /security/fail2ban/stop
func (h *Handler) Fail2banStop(c *gin.Context) { h.fail2banServiceOp(c, "stop") }

// Fail2banRestart POST /security/fail2ban/restart
func (h *Handler) Fail2banRestart(c *gin.Context) { h.fail2banServiceOp(c, "restart") }

// Fail2banEnable POST /security/fail2ban/enable
func (h *Handler) Fail2banEnable(c *gin.Context) { h.fail2banServiceOp(c, "enable") }

// Fail2banDisable POST /security/fail2ban/disable
func (h *Handler) Fail2banDisable(c *gin.Context) { h.fail2banServiceOp(c, "disable") }

// JailUpdate POST /security/jail/update
func (h *Handler) JailUpdate(c *gin.Context) {
	var req secsvc.JailUpdateRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.JailUpdate(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// BanUnban POST /security/ban/unban
func (h *Handler) BanUnban(c *gin.Context) {
	var req secsvc.BanUnbanRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.BanUnban(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// UserCreate POST /security/user/create
func (h *Handler) UserCreate(c *gin.Context) {
	var req secsvc.UserCreateRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.UserCreate(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// UserDelete POST /security/user/delete
func (h *Handler) UserDelete(c *gin.Context) {
	var req secsvc.UserDeleteRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.UserDelete(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// UserLock POST /security/user/lock
func (h *Handler) UserLock(c *gin.Context) {
	var req secsvc.UserLockRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.UserLock(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// UserUnlock POST /security/user/unlock
func (h *Handler) UserUnlock(c *gin.Context) {
	var req secsvc.UserLockRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.UserUnlock(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// UserResetPassword POST /security/user/reset-password
func (h *Handler) UserResetPassword(c *gin.Context) {
	var req secsvc.UserResetPasswordRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.UserResetPassword(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// GroupCreate POST /security/group/create
func (h *Handler) GroupCreate(c *gin.Context) {
	var req secsvc.GroupCreateRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.GroupCreate(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// GroupDelete POST /security/group/delete
func (h *Handler) GroupDelete(c *gin.Context) {
	var req secsvc.GroupDeleteRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.GroupDelete(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// GroupAddMember POST /security/group/add-member
func (h *Handler) GroupAddMember(c *gin.Context) {
	var req secsvc.GroupMemberRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.GroupAddMember(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// GroupRemoveMember POST /security/group/remove-member
func (h *Handler) GroupRemoveMember(c *gin.Context) {
	var req secsvc.GroupMemberRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.GroupRemoveMember(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// SudoSave POST /security/sudo/save
func (h *Handler) SudoSave(c *gin.Context) {
	var req secsvc.SudoSaveRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.SudoSave(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// SudoDelete POST /security/sudo/delete
func (h *Handler) SudoDelete(c *gin.Context) {
	var req secsvc.SudoDeleteRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.SudoDelete(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// CheckFix POST /security/check/fix
func (h *Handler) CheckFix(c *gin.Context) {
	var req secsvc.CheckFixRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.CheckFix(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// UpdateRefresh POST /security/update/refresh
func (h *Handler) UpdateRefresh(c *gin.Context) {
	var req secsvc.ConfirmRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.UpdateRefresh(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

// UpdateInstall POST /security/update/install
func (h *Handler) UpdateInstall(c *gin.Context) {
	var req secsvc.UpdateInstallRequest
	if berr := bindJSON(c, &req); berr != nil {
		fail(c, berr)
		return
	}
	actor, okID := identity(c)
	if !okID {
		return
	}
	data, err := h.svc.UpdateInstall(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}
