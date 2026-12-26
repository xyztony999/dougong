package response

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/gin-gonic/gin"
)

func newLocaleContext(t *testing.T, lang string) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest("POST", "/panel/language/update", nil)
	ctx := context.Background()
	if lang != "" {
		ctx = i18n.WithLanguage(ctx, lang)
	}
	c.Request = req.WithContext(ctx)
	return c, w
}

type envelopeDecoded struct {
	Code    any    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Fields []struct {
			Field   string `json:"field"`
			Message string `json:"message"`
		} `json:"fields"`
		Reason string `json:"reason"`
		Port   int    `json:"port"`
	} `json:"data"`
}

func decodeEnvelope(t *testing.T, body []byte) envelopeDecoded {
	t.Helper()
	var env envelopeDecoded
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("decode envelope: %v (body=%s)", err, body)
	}
	return env
}

func TestFailSelectsLanguage(t *testing.T) {
	ec := errcode.ErrValidation.WithFields(errcode.Field("lang", "只能选择 zh-CN 或 en-US", "Must be zh-CN or en-US"))

	// 中文请求：现有文案逐字不变。
	c, w := newLocaleContext(t, "")
	Fail(c, ec)
	zh := decodeEnvelope(t, w.Body.Bytes())
	if zh.Code != "AUTH_012" || zh.Message != "参数错误" || len(zh.Data.Fields) != 1 ||
		zh.Data.Fields[0].Field != "lang" || zh.Data.Fields[0].Message != "只能选择 zh-CN 或 en-US" {
		t.Fatalf("zh envelope = %s", w.Body.String())
	}

	// 英文请求：message 与 fields[].message 输出英文，code 不变。
	c, w = newLocaleContext(t, i18n.LangEnUS)
	Fail(c, ec)
	en := decodeEnvelope(t, w.Body.Bytes())
	if en.Code != "AUTH_012" || en.Message != "Invalid parameters" || len(en.Data.Fields) != 1 ||
		en.Data.Fields[0].Message != "Must be zh-CN or en-US" {
		t.Fatalf("en envelope = %s", w.Body.String())
	}
	if strings.Contains(w.Body.String(), "MessageEn") {
		t.Fatalf("internal field leaked: %s", w.Body.String())
	}
}

func TestFailWithAndStatusSelectLanguage(t *testing.T) {
	c, w := newLocaleContext(t, i18n.LangEnUS)
	FailWith(c, errcode.ErrForbidden)
	if env := decodeEnvelope(t, w.Body.Bytes()); env.Code != "AUTH_008" || env.Message != "Insufficient permissions" {
		t.Fatalf("FailWith en = %s", w.Body.String())
	}

	c, w = newLocaleContext(t, i18n.LangEnUS)
	FailWithStatus(c, 403, errcode.ErrUnauthenticated)
	if w.Code != 403 {
		t.Fatalf("status = %d", w.Code)
	}
	if env := decodeEnvelope(t, w.Body.Bytes()); env.Code != "AUTH_001" || env.Message != "Not logged in or session invalid" {
		t.Fatalf("FailWithStatus en = %s", w.Body.String())
	}

	// 未知错误脱敏 INTERNAL 同样按语言选字。
	c, w = newLocaleContext(t, i18n.LangEnUS)
	Fail(c, context.Canceled)
	if env := decodeEnvelope(t, w.Body.Bytes()); env.Code != "INTERNAL" || env.Message != "Internal error" {
		t.Fatalf("internal en = %s", w.Body.String())
	}
}

func TestEnvelopeForLocalizesExplanationData(t *testing.T) {
	ec := errcode.ErrPanelNginxUnavailable.WithData(map[string]any{
		"reason": i18n.B("面板证书 ACME 通道未装配", "The panel certificate ACME channel is not configured"),
		"port":   80,
	})
	data := map[string]any{"reason": i18n.B("面板证书 ACME 通道未装配", "The panel certificate ACME channel is not configured"), "port": 80}

	c, _ := newLocaleContext(t, i18n.LangEnUS)
	env := EnvelopeFor(c, ec, data)
	raw, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	dec := decodeEnvelope(t, raw)
	if dec.Message != "nginx not found or port 80 not listening" || dec.Data.Reason != "The panel certificate ACME channel is not configured" || dec.Data.Port != 80 {
		t.Fatalf("EnvelopeFor en = %s", raw)
	}
	if strings.Contains(string(raw), `"Zh"`) {
		t.Fatalf("bilingual struct leaked: %s", raw)
	}
}
