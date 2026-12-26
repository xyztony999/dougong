package panel

import (
	"encoding/json"
	"io"
	"strings"

	"github.com/dougong/dougong/backend/internal/api/middleware"
	"github.com/dougong/dougong/backend/internal/api/response"
	"github.com/dougong/dougong/backend/internal/errcode"
	panelsvc "github.com/dougong/dougong/backend/internal/service/panel"
	"github.com/gin-gonic/gin"
)

// update_handler.go 是在线更新接口薄壳（api-panel-core.md v3.8 D-P34，资源 update
// 四接口）：GET /panel/update/status（两角色）、POST download / install / rollback
// （admin+CSRF）。

// UpdateStatus GET /panel/update/status（admin+readonly）：更新状态视图（开关 /
// 当前版本 / 任务状态与进度 / 暂存版本 / 上一版与环境预检结论 / 最近一次结果）。
func (h *Handler) UpdateStatus(c *gin.Context) {
	view, err := h.svc.UpdateStatus(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, view)
}

// UpdateDownload POST /panel/update/download（admin+CSRF）：无 req；异步受理并立即
// 返回更新状态视图（此刻 state=downloading）。
func (h *Handler) UpdateDownload(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcodeUnauthenticated())
		return
	}
	view, err := h.svc.StartUpdateDownload(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, view)
}

// UpdateInstall POST /panel/update/install（admin+CSRF）：req `{version}`（目标版本号
// 强确认，忽略首尾空白与前导 v）→ 原子换入并启动守护。
func (h *Handler) UpdateInstall(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcodeUnauthenticated())
		return
	}
	req, ferr := bindUpdateVersion(c)
	if ferr != nil {
		response.Fail(c, ferr)
		return
	}
	res, err := h.svc.InstallUpdate(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, res)
}

// UpdateRollback POST /panel/update/rollback（admin+CSRF）：req `{version}`（上一版
// 版本号确认）→ 回滚到上一版并启动守护。
func (h *Handler) UpdateRollback(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcodeUnauthenticated())
		return
	}
	req, ferr := bindUpdateVersion(c)
	if ferr != nil {
		response.Fail(c, ferr)
		return
	}
	res, err := h.svc.RollbackUpdate(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, res)
}

// bindUpdateVersion 绑定 `{version:string}`：缺失 / null / 非字符串一律 AUTH_012
// data.fields[{field:"version"}]（R-14；非字符串不落到 body 级泛化错误）。
func bindUpdateVersion(c *gin.Context) (panelsvc.UpdateVersionRequest, *errcode.Error) {
	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, 64<<10))
	if err != nil {
		return panelsvc.UpdateVersionRequest{}, errcode.ErrValidation.WithFields(errcode.Field(
			"body", "请求体读取失败", "Failed to read request body"))
	}
	var body struct {
		Version json.RawMessage `json:"version"`
	}
	if len(strings.TrimSpace(string(raw))) > 0 {
		if jerr := json.Unmarshal(raw, &body); jerr != nil {
			return panelsvc.UpdateVersionRequest{}, errcode.ErrValidation.WithFields(errcode.Field(
				"body", "请求体不是合法的 JSON", "Request body is not valid JSON"))
		}
	}
	verr := errcode.Field("version", "请填写目标版本号", "Target version is required")
	trimmed := strings.TrimSpace(string(body.Version))
	if trimmed == "" || trimmed == "null" {
		return panelsvc.UpdateVersionRequest{}, errcode.ErrValidation.WithFields(verr)
	}
	var v string
	if jerr := json.Unmarshal(body.Version, &v); jerr != nil {
		return panelsvc.UpdateVersionRequest{}, errcode.ErrValidation.WithFields(errcode.Field(
			"version", "version 须为字符串", "version must be a string"))
	}
	return panelsvc.UpdateVersionRequest{Version: &v}, nil
}
