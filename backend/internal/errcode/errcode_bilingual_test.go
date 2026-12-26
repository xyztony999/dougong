package errcode

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"unicode"

	"github.com/dougong/dougong/backend/internal/i18n"
)

func containsHan(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

// 全部业务 sentinel 必须补齐英文 message（api-account-auth.md v2.7 §3.4：
// 新增/修改用户可见错误文案必须同时提供中英两份）。
func TestAllSentinelsBilingual(t *testing.T) {
	all := All()
	if len(all) < 241 {
		t.Fatalf("registered errcode sentinels = %d, want ≥241", len(all))
	}
	var missing []string
	for _, ec := range all {
		if strings.HasPrefix(ec.Symbol(), "TEST_") {
			continue // 测试内临时构造（非业务 sentinel）
		}
		if ec.Symbol() == "" || ec.Message() == "" {
			t.Fatalf("incomplete sentinel: %+v", ec)
		}
		if strings.TrimSpace(ec.MessageEn()) == "" {
			missing = append(missing, ec.Symbol())
			continue
		}
		if containsHan(ec.MessageEn()) {
			t.Errorf("sentinel %s English message contains Chinese: %q", ec.Symbol(), ec.MessageEn())
		}
	}
	if len(missing) > 0 {
		t.Fatalf("sentinels missing English message: %v", missing)
	}
}

func TestLocalizedMessageAndValidationFields(t *testing.T) {
	orig := ErrValidation
	ec := orig.WithFields(
		Field("lang", "只能选择 zh-CN 或 en-US", "Must be zh-CN or en-US"),
		FieldError{Field: "legacy", Message: "只有中文"},
	)
	// 原 sentinel 不被 Localized 污染。
	if orig.Message() != "参数错误" || orig.MessageEn() != "Invalid parameters" {
		t.Fatalf("sentinel mutated: %q / %q", orig.Message(), orig.MessageEn())
	}

	zh := ec.Localized(i18n.LangZhCN)
	if zh.Symbol() != "AUTH_012" || zh.Message() != "参数错误" {
		t.Fatalf("zh localized = %s / %q", zh.Symbol(), zh.Message())
	}
	zhFields := zh.Data().(ValidationData).Fields
	if len(zhFields) != 2 || zhFields[0].Message != "只能选择 zh-CN 或 en-US" || zhFields[1].Message != "只有中文" {
		t.Fatalf("zh fields = %+v", zhFields)
	}

	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(prev)
	en := ec.Localized(i18n.LangEnUS)
	if en.Symbol() != "AUTH_012" || en.Message() != "Invalid parameters" {
		t.Fatalf("en localized = %s / %q", en.Symbol(), en.Message())
	}
	enFields := en.Data().(ValidationData).Fields
	if len(enFields) != 2 || enFields[0].Message != "Must be zh-CN or en-US" || enFields[1].Message != "只有中文" {
		t.Fatalf("en fields = %+v", enFields)
	}
	if !strings.Contains(buf.String(), "missing en-US field message") {
		t.Fatalf("missing English field fallback must be logged: %s", buf.String())
	}
	// JSON 形状不变：仅 field/message 两键（MessageEn 不进入响应结构）。
	raw, err := json.Marshal(en.Data())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "MessageEn") || strings.Contains(string(raw), "legacy") && strings.Contains(string(raw), `"message":"")`) {
		t.Fatalf("unexpected field JSON: %s", raw)
	}
	if !strings.Contains(string(raw), `"message":"Must be zh-CN or en-US"`) {
		t.Fatalf("en field JSON missing English message: %s", raw)
	}
}

func TestLocalizedDataExplanationFields(t *testing.T) {
	type reasonPayload struct {
		Reason any    `json:"reason"`
		Hint   string `json:"hint"`
		Count  int    `json:"count"`
	}
	ec := ErrPanelNginxUnavailable.WithData(reasonPayload{
		Reason: i18n.B("面板证书 ACME 通道未装配", "The panel certificate ACME channel is not configured"),
		Hint:   "machine-hint",
		Count:  3,
	})
	zh := ec.Localized(i18n.LangZhCN)
	zhData := zh.Data().(reasonPayload)
	if zhData.Reason != "面板证书 ACME 通道未装配" || zhData.Hint != "machine-hint" || zhData.Count != 3 {
		t.Fatalf("zh data = %+v", zhData)
	}
	en := ec.Localized(i18n.LangEnUS)
	enData := en.Data().(reasonPayload)
	if enData.Reason != "The panel certificate ACME channel is not configured" || enData.Hint != "machine-hint" || enData.Count != 3 {
		t.Fatalf("en data = %+v", enData)
	}
	if en.Message() != "nginx not found or port 80 not listening" {
		t.Fatalf("en message = %q", en.Message())
	}
	raw, err := json.Marshal(en.Data())
	if err != nil || !strings.Contains(string(raw), "The panel certificate ACME channel is not configured") {
		t.Fatalf("en data JSON = %s err=%v", raw, err)
	}

	// map 载荷里的双语说明同样展开；机器字段不变。
	mp := ErrPanelAcmeFailed.WithData(map[string]any{
		"reason": i18n.B("读取 DNS 凭据失败", "Failed to read DNS credential"),
		"port":   8080,
	})
	if mp.Localized(i18n.LangEnUS).Data().(map[string]any)["reason"] != "Failed to read DNS credential" {
		t.Fatal("map reason not localized")
	}
	if mp.Localized(i18n.LangZhCN).Data().(map[string]any)["port"] != 8080 {
		t.Fatal("machine field changed")
	}
}

func TestMissingEnglishMessageFallsBackAndLogs(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(prev)
	ec := New("TEST_001", "只有中文")
	en := ec.Localized(i18n.LangEnUS)
	if en.Message() != "只有中文" {
		t.Fatalf("fallback message = %q", en.Message())
	}
	if !strings.Contains(buf.String(), "missing en-US error message") || !strings.Contains(buf.String(), "TEST_001") {
		t.Fatalf("fallback must log symbol: %s", buf.String())
	}
}
