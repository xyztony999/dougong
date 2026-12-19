package i18n

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

func TestLanguageContext(t *testing.T) {
	if Valid("zh-CN") != true || Valid("en-US") != true || Valid("fr-FR") || Valid("") {
		t.Fatal("Valid mismatch")
	}
	if Normalize("en-US") != "en-US" || Normalize("fr-FR") != "zh-CN" || Normalize("") != "zh-CN" {
		t.Fatal("Normalize mismatch")
	}
	if FromContext(context.Background()) != "zh-CN" {
		t.Fatal("default context language must be zh-CN")
	}
	ctx := WithLanguage(context.Background(), "en-US")
	if got := FromContext(ctx); got != "en-US" {
		t.Fatalf("FromContext = %q", got)
	}
	if got := FromContext(WithLanguage(context.Background(), "ja-JP")); got != "zh-CN" {
		t.Fatalf("invalid lang should normalize to zh-CN, got %q", got)
	}
}

func TestTAndTextSelection(t *testing.T) {
	if got := T(context.Background(), "中文", "English"); got != "中文" {
		t.Fatalf("T zh = %q", got)
	}
	if got := T(WithLanguage(context.Background(), "en-US"), "中文", "English"); got != "English" {
		t.Fatalf("T en = %q", got)
	}

	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(prev)
	// 英文缺失回落中文并记录告警。
	if got := B("只有中文", "").For("en-US"); got != "只有中文" {
		t.Fatalf("fallback = %q", got)
	}
	if !strings.Contains(buf.String(), "missing en-US translation") {
		t.Fatalf("fallback must be logged: %s", buf.String())
	}
}

func TestLocalizeValue(t *testing.T) {
	type payload struct {
		Reason any   `json:"reason"`
		Count  int   `json:"count"`
		List   []any `json:"list"`
	}
	in := map[string]any{
		"reason": B("中文原因", "English reason"),
		"count":  7,
		"nested": payload{
			Reason: B("嵌套", "nested"),
			Count:  2,
			List:   []any{B("甲", "A"), "plain", 3},
		},
	}
	out, ok := LocalizeValue(in, "en-US").(map[string]any)
	if !ok {
		t.Fatalf("localized type = %T", LocalizeValue(in, "en-US"))
	}
	if out["reason"] != "English reason" || out["count"] != 7 {
		t.Fatalf("en map = %+v", out)
	}
	nested, ok := out["nested"].(payload)
	if !ok || nested.Reason != "nested" || nested.Count != 2 {
		t.Fatalf("en nested = %+v (%T)", out["nested"], out["nested"])
	}
	list := nested.List
	if len(list) != 3 || list[0] != "A" || list[1] != "plain" || list[2] != 3 {
		t.Fatalf("en nested list = %+v", nested.List)
	}
	// 中文保持原文；原 map 不被修改。
	if zh, ok := LocalizeValue(in, "zh-CN").(map[string]any); !ok || zh["reason"] != "中文原因" {
		t.Fatalf("zh map = %+v", zh)
	}
	if _, stillText := in["reason"].(Text); !stillText {
		t.Fatalf("LocalizeValue mutated input: %T", in["reason"])
	}
	// 指针与 nil 边界。
	if LocalizeValue(nil, "en-US") != nil {
		t.Fatal("nil should stay nil")
	}
	var p *Text
	if LocalizeValue(p, "en-US") != nil {
		t.Fatal("nil *Text should stay nil")
	}
}
