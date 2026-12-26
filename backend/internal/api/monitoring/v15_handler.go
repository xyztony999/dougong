package monitoring

import (
	"strconv"

	"github.com/dougong/dougong/backend/internal/api/middleware"
	"github.com/dougong/dougong/backend/internal/api/response"
	"github.com/dougong/dougong/backend/internal/errcode"
	monsvc "github.com/dougong/dougong/backend/internal/service/monitoring"
	"github.com/gin-gonic/gin"
)

// v15_handler.go 是 v0.8.1 B1 增量接口薄壳（api-monitoring.md v1.5 §4.1.4 / §4.5.4 /
// §4.6.4 / §4.7）：历史保留设置、进程优先级、通知渠道与发送记录。

// GetRetention GET /monitoring/history/retention（admin+readonly；查看类不写审计）。
func (h *Handler) GetRetention(c *gin.Context) {
	data, err := h.svc.GetRetention(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// UpdateRetention POST /monitoring/history/retention-update（admin + CSRF）。
func (h *Handler) UpdateRetention(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.Fail(c, errcode.ErrInternal)
		return
	}
	var body monsvc.RetentionUpdateBody
	if err := readJSON(c, &body); err != nil {
		response.Fail(c, err)
		return
	}
	data, err := h.svc.UpdateRetention(c.Request.Context(), id, body)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// SetProcessPriority POST /monitoring/process/priority（admin + CSRF；D-14）。
func (h *Handler) SetProcessPriority(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.Fail(c, errcode.ErrInternal)
		return
	}
	var body monsvc.PriorityBody
	if err := readJSON(c, &body); err != nil {
		response.Fail(c, err)
		return
	}
	data, err := h.svc.SetProcessPriority(c.Request.Context(), id, body)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// ListNotifyChannels GET /monitoring/notify-channel/list（admin+readonly；机密不可见）。
func (h *Handler) ListNotifyChannels(c *gin.Context) {
	data, err := h.svc.ListNotifyChannels(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// GetNotifyChannel GET /monitoring/notify-channel/detail（admin+readonly；query {channelId}）。
func (h *Handler) GetNotifyChannel(c *gin.Context) {
	channelID, err := strconv.ParseInt(c.Query("channelId"), 10, 64)
	if err != nil || channelID <= 0 {
		response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
			"channelId", "channelId 须为正整数", "channelId must be a positive integer")))
		return
	}
	data, derr := h.svc.GetNotifyChannel(c.Request.Context(), channelID)
	if derr != nil {
		response.Fail(c, derr)
		return
	}
	response.OK(c, data)
}

// CreateNotifyChannel POST /monitoring/notify-channel/create（admin + CSRF）。
func (h *Handler) CreateNotifyChannel(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.Fail(c, errcode.ErrInternal)
		return
	}
	var body monsvc.NotifyChannelBody
	if err := readJSON(c, &body); err != nil {
		response.Fail(c, err)
		return
	}
	data, err := h.svc.CreateNotifyChannel(c.Request.Context(), id, body)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// UpdateNotifyChannel POST /monitoring/notify-channel/update（admin + CSRF）。
func (h *Handler) UpdateNotifyChannel(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.Fail(c, errcode.ErrInternal)
		return
	}
	var body monsvc.NotifyChannelBody
	if err := readJSON(c, &body); err != nil {
		response.Fail(c, err)
		return
	}
	data, err := h.svc.UpdateNotifyChannel(c.Request.Context(), id, body)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// DeleteNotifyChannel POST /monitoring/notify-channel/delete（admin + CSRF）。
func (h *Handler) DeleteNotifyChannel(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.Fail(c, errcode.ErrInternal)
		return
	}
	var body monsvc.NotifyChannelBody
	if err := readJSON(c, &body); err != nil {
		response.Fail(c, err)
		return
	}
	data, err := h.svc.DeleteNotifyChannel(c.Request.Context(), id, body.ChannelID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// TestNotifyChannel POST /monitoring/notify-channel/test（admin + CSRF；同步发送）。
func (h *Handler) TestNotifyChannel(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.Fail(c, errcode.ErrInternal)
		return
	}
	var body monsvc.NotifyChannelBody
	if err := readJSON(c, &body); err != nil {
		response.Fail(c, err)
		return
	}
	data, err := h.svc.TestNotifyChannel(c.Request.Context(), id, body.ChannelID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// ListNotifyLogs GET /monitoring/notify-log/list（admin+readonly；分页筛选，id 倒序）。
func (h *Handler) ListNotifyLogs(c *gin.Context) {
	var q monsvc.NotifyLogQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
			"query", err.Error(), err.Error())))
		return
	}
	data, err := h.svc.ListNotifyLogs(c.Request.Context(), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}
