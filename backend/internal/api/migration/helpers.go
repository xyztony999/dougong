package migration

import (
	"log/slog"

	"github.com/dougong/dougong/backend/internal/api/middleware"
	"github.com/dougong/dougong/backend/internal/api/response"
	"github.com/dougong/dougong/backend/internal/errcode"
	migsvc "github.com/dougong/dougong/backend/internal/service/migration"
	"github.com/gin-gonic/gin"
)

// actorOf 从认证身份构造任务发起者（Web 会话用户名 + source=web）。
func actorOf(c *gin.Context) migsvc.Actor {
	if id, ok := middleware.Identity(c); ok && id != nil {
		return migsvc.Actor{Name: id.Username, Source: migsvc.SourceWeb}
	}
	return migsvc.Actor{Name: "unknown", Source: migsvc.SourceWeb}
}

// bindError 请求体绑定失败 → MIG_001（含 data.reason；不泄漏底层技术细节）。
// 原始绑定错误只进结构化日志，便于排查字段名/类型问题。
func bindError(c *gin.Context, err error) *errcode.Error {
	if c != nil && c.Request != nil {
		slog.WarnContext(c.Request.Context(), "migration: request body bind failed", "err", err)
	}
	return errcode.ErrMigInvalidParam.WithData(map[string]any{
		"reason": "请求体参数格式不正确",
		"fields": []string{"body"},
	})
}

// respond 统一收尾：错误按 errcode 包络输出（data 载荷自动保留），成功 code=0。
func respond(c *gin.Context, data any, err error) {
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}
