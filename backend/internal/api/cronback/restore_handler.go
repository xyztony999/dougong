package cronback

import (
	"strconv"

	"github.com/dougong/dougong/backend/internal/api/response"
	"github.com/dougong/dougong/backend/internal/errcode"
	cronbacksvc "github.com/dougong/dougong/backend/internal/service/cronback"
	"github.com/gin-gonic/gin"
)

// restore_handler.go 是备份还原接口薄壳（api-cron-backup.md v2.4 §4.4.4；资源
// backup-restore 六接口）：GET preview〔admin〕、POST execute / rollback /
// snapshot-delete〔admin+CSRF〕、GET list / detail〔两角色〕。绑定 → service →
// 包络响应，无业务逻辑。

// RestorePreview GET /cron/backup-restore/preview（admin；query {runId} 正整数——
// 形态错误 CB_001 data.fields；无副作用）。
func (h *Handler) RestorePreview(c *gin.Context) {
	runID, err := strconv.ParseInt(c.Query("runId"), 10, 64)
	if err != nil || runID <= 0 {
		response.Fail(c, errcode.ErrCBValidation.WithFields(errcode.Field(
			"runId", "runId 须为正整数", "runId must be a positive integer")))
		return
	}
	data, derr := h.svc.PreviewRestore(c.Request.Context(), runID)
	if derr != nil {
		response.Fail(c, derr)
		return
	}
	response.OK(c, data)
}

// RestoreExecute POST /cron/backup-restore/execute（admin+CSRF；异步返回
// restoreRunId，D-26）。
func (h *Handler) RestoreExecute(c *gin.Context) {
	var req cronbacksvc.RestoreExecuteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	data, err := h.svc.ExecuteRestore(c.Request.Context(), identity(c), &req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// RestoreRollback POST /cron/backup-restore/rollback（admin+CSRF；强确认=还原记录
// 编号，D-22）。
func (h *Handler) RestoreRollback(c *gin.Context) {
	var req cronbacksvc.RestoreRollbackReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	data, err := h.svc.RollbackRestore(c.Request.Context(), identity(c), &req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// RestoreSnapshotDelete POST /cron/backup-restore/snapshot-delete（admin+CSRF；
// 幂等——无 available 快照时 removed=0 且不写审计）。
func (h *Handler) RestoreSnapshotDelete(c *gin.Context) {
	var req cronbacksvc.RestoreRunIDReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	data, err := h.svc.DeleteSnapshots(c.Request.Context(), identity(c), req.RestoreRunID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// RestoreList GET /cron/backup-restore/list（两角色；公共分页 + 筛选，id 倒序）。
func (h *Handler) RestoreList(c *gin.Context) {
	var q cronbacksvc.RestoreQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	data, err := h.svc.ListRestores(c.Request.Context(), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// RestoreDetail GET /cron/backup-restore/detail（两角色；query {restoreRunId}）。
func (h *Handler) RestoreDetail(c *gin.Context) {
	restoreRunID, err := strconv.ParseInt(c.Query("restoreRunId"), 10, 64)
	if err != nil || restoreRunID <= 0 {
		response.Fail(c, errcode.ErrCBValidation.WithFields(errcode.Field(
			"restoreRunId", "restoreRunId 须为正整数", "restoreRunId must be a positive integer")))
		return
	}
	data, derr := h.svc.RestoreDetail(c.Request.Context(), restoreRunID)
	if derr != nil {
		response.Fail(c, derr)
		return
	}
	response.OK(c, data)
}
