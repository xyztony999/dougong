package migration

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/errcode"
)

// TestProviderUnwiredReadableMapping 覆盖 W-05 末尾条款：未装配路径不直出内部
// 英文（ErrProviderUnwired 映射为可读中文 + 合适 MIG 码）。
func TestProviderUnwiredReadableMapping(t *testing.T) {
	if got := sanitizeErr(ErrProviderUnwired); got == "" || strings.Contains(got, "not wired") || !strings.Contains(got, "未装配") {
		t.Fatalf("sanitizeErr(Unwired) = %q, want readable Chinese", got)
	}
	if got := sanitizeErr(ErrManualRequired); got != "需人工处理" {
		t.Fatalf("sanitizeErr(ManualRequired) = %q", got)
	}
	if got := sanitizeErr(errors.New("raw provider failure")); got != "raw provider failure" {
		t.Fatalf("sanitizeErr(other) = %q", got)
	}

	// 未注入 env registry 的 Service（默认 Unwired 占位）：switch/list 返回
	// MIG_010 + 中文 reason，而非英文内部错误。
	e := newTestEnv(t)
	e.svc.envRegistry = UnwiredEnvRegistry{}
	_, err := e.svc.SwitchList(context.Background())
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatalf("SwitchList err = %v, want *errcode.Error", err)
	}
	if ec.Symbol() != "MIG_010" {
		t.Fatalf("symbol = %s, want MIG_010", ec.Symbol())
	}
	if strings.Contains(ec.Error(), "not wired") {
		t.Fatalf("error leaks internal English: %v", ec.Error())
	}
	data, ok := ec.Data().(map[string]string)
	if !ok || !strings.Contains(data["reason"], "未装配") {
		t.Fatalf("data.reason = %#v, want readable Chinese", ec.Data())
	}
}
