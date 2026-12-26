// Package monitoring 是系统监控模块 HTTP 传输层（只读查询 + 布局偏好，
// v0.8 起增加告警规则与进程信号）。薄壳：绑定 → service → 包络响应。
package monitoring

import (
	"encoding/json"
	"io"

	"github.com/dougong/dougong/backend/internal/api/middleware"
	"github.com/dougong/dougong/backend/internal/api/response"
	"github.com/dougong/dougong/backend/internal/errcode"
	monsvc "github.com/dougong/dougong/backend/internal/service/monitoring"
	"github.com/gin-gonic/gin"
)

// Handler 聚合监控接口的 service 依赖。
type Handler struct {
	svc *monsvc.Service
}

// NewHandler 构造 handler。
func NewHandler(svc *monsvc.Service) *Handler { return &Handler{svc: svc} }

// Snapshot GET /monitoring/metrics/snapshot（admin+readonly）：实时快照——
// 最新采样全量（processes 同源同响应，§4.1.4）。
func (h *Handler) Snapshot(c *gin.Context) {
	data, err := h.svc.Snapshot(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// History GET /monitoring/metrics/history（admin+readonly）：query
// {window, dimension, scope?, device?, from?, to?}（v1.5 扩参）——枚举校验、读取
// 源选择与序列投影均在 service（ParamsGuard）。
func (h *Handler) History(c *gin.Context) {
	data, err := h.svc.QueryHistory(c.Request.Context(), monsvc.HistoryParams{
		Window: c.Query("window"), Dimension: c.Query("dimension"), Scope: c.Query("scope"),
		Device: c.Query("device"), From: c.Query("from"), To: c.Query("to"),
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// TopProcesses GET /monitoring/processes/top（admin+readonly）：TOP 进程清单
// （最新轮，≤50 降序，I-06；v1.3 起 TopN 10→50，前端默认仍展示 10）。
func (h *Handler) TopProcesses(c *gin.Context) {
	data, err := h.svc.TopProcesses(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// SystemInfo GET /monitoring/system/info（admin+readonly）：系统信息实时投影
// （静态+运行信息单响应，§4.2.4）。
func (h *Handler) SystemInfo(c *gin.Context) {
	data, err := h.svc.SystemInfo(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// GetLayout GET /monitoring/layout（admin+readonly，按用户）：概览布局偏好——
// 无偏好返回全显默认序（v1.3，d0-clarification-monitoring-layout-2026-12-10.md）。
func (h *Handler) GetLayout(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.Fail(c, errcode.ErrInternal)
		return
	}
	data, err := h.svc.GetLayout(c.Request.Context(), id.UserID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// PutLayout POST /monitoring/layout（CsrfGuard 写组；动作名沿用 Put 语义）：保存概览布局偏好——
// 体积与形状校验在 service（AUTH_012 字段级）；视图偏好不写审计（D0 §2）。
func (h *Handler) PutLayout(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.Fail(c, errcode.ErrInternal)
		return
	}
	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, monsvc.LayoutValueMaxBytes+1))
	if err != nil {
		response.Fail(c, errcode.ErrInternal)
		return
	}
	data, err := h.svc.SetLayout(c.Request.Context(), id.UserID, raw)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// ListAlertRules GET /monitoring/alert/rules（admin+readonly）。
func (h *Handler) ListAlertRules(c *gin.Context) {
	data, err := h.svc.ListAlertRules(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// ListAlerts GET /monitoring/alerts（admin+readonly）：当前告警 + 内存事件。
func (h *Handler) ListAlerts(c *gin.Context) {
	response.OK(c, h.svc.Alerts())
}

// CreateAlertRule POST /monitoring/alert/rule/create（admin + CSRF）。
func (h *Handler) CreateAlertRule(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.Fail(c, errcode.ErrInternal)
		return
	}
	var body monsvc.AlertRuleBody
	if err := readJSON(c, &body); err != nil {
		response.Fail(c, err)
		return
	}
	data, err := h.svc.CreateAlertRule(c.Request.Context(), id, body)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// UpdateAlertRule POST /monitoring/alert/rule/update（admin + CSRF）。
func (h *Handler) UpdateAlertRule(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.Fail(c, errcode.ErrInternal)
		return
	}
	var body monsvc.AlertRuleBody
	if err := readJSON(c, &body); err != nil {
		response.Fail(c, err)
		return
	}
	data, err := h.svc.UpdateAlertRule(c.Request.Context(), id, body)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// DeleteAlertRule POST /monitoring/alert/rule/delete（admin + CSRF）。
func (h *Handler) DeleteAlertRule(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.Fail(c, errcode.ErrInternal)
		return
	}
	var body struct {
		ID int64 `json:"id"`
	}
	if err := readJSON(c, &body); err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.DeleteAlertRule(c.Request.Context(), id, body.ID); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"id": body.ID})
}

// SignalProcess POST /monitoring/process/signal（admin + CSRF）。
func (h *Handler) SignalProcess(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.Fail(c, errcode.ErrInternal)
		return
	}
	var body monsvc.SignalBody
	if err := readJSON(c, &body); err != nil {
		response.Fail(c, err)
		return
	}
	data, err := h.svc.SignalProcess(c.Request.Context(), id, body)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

const monitoringBodyLimit = 4096

func readJSON(c *gin.Context, dst any) error {
	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, monitoringBodyLimit+1))
	if err != nil {
		return errcode.ErrInternal
	}
	if len(raw) > monitoringBodyLimit {
		return errcode.ErrValidation.WithFields(errcode.Field(
			"body", "请求体过大", "Request body is too large"))
	}
	if len(raw) == 0 {
		return errcode.ErrValidation.WithFields(errcode.Field(
			"body", "请求体为空", "Request body is empty"))
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return errcode.ErrValidation.WithFields(errcode.Field(
			"body", "请求体不是合法的 JSON", "Request body is not valid JSON"))
	}
	return nil
}
