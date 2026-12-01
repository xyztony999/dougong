package response

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// captureLog 换装默认 slog（DEBUG 起录）跑一次请求级 Fail 输出，返回日志文本。
func captureLog(t *testing.T, err error) string {
	t.Helper()
	gin.SetMode(gin.TestMode)
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(prev)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/app/app/list", nil)
	Fail(c, err)
	return buf.String()
}

// 客户端断开（context.Canceled 及其包装链）不按未处理错误记 ERROR——降 DEBUG
// 保留线索；对外响应语义不变（仍是 INTERNAL 包络）。
func TestFailCanceledByClientDowngraded(t *testing.T) {
	log := captureLog(t, fmt.Errorf("appmgmt: app list: store/appmgmt: app list: %w", context.Canceled))
	if strings.Contains(log, "level=ERROR") || strings.Contains(log, "unhandled error") {
		t.Fatalf("客户端取消不应记 ERROR:\n%s", log)
	}
	if !strings.Contains(log, "level=DEBUG msg=\"request canceled by client\"") {
		t.Fatalf("取消应有 DEBUG 线索:\n%s", log)
	}
	// errors.Is 契约：未包装的哨兵同样命中。
	log = captureLog(t, context.Canceled)
	if strings.Contains(log, "level=ERROR") {
		t.Fatalf("裸 context.Canceled 不应记 ERROR:\n%s", log)
	}
}

// 对照组：真正的未知错误仍记 ERROR（unhandled error），脱敏 INTERNAL 包络不变。
func TestFailUnknownErrorStillLogged(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(prev)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/app/app/list", nil)
	Fail(c, errors.New("disk on fire"))
	if !strings.Contains(buf.String(), "level=ERROR msg=\"unhandled error\"") {
		t.Fatalf("未知错误应记 ERROR:\n%s", buf.String())
	}
	if !strings.Contains(w.Body.String(), `"code":"INTERNAL"`) {
		t.Fatalf("对外包络应为 INTERNAL: %s", w.Body.String())
	}
}
