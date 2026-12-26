package cronback

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/i18n"
)

// langResolver 固定面板默认语言（测试中可切换 en-US / zh-CN）。
type langResolver struct{ panel string }

func (r *langResolver) PanelLanguage(context.Context) string { return r.panel }
func (r *langResolver) UserLanguage(context.Context, int64) string {
	return r.panel
}

type fieldsData struct {
	Fields []struct {
		Field   string `json:"field"`
		Message string `json:"message"`
	} `json:"fields"`
}

func fieldMessages(env envelope) map[string]string {
	var fd fieldsData
	_ = json.Unmarshal(env.Data, &fd)
	out := make(map[string]string, len(fd.Fields))
	for _, f := range fd.Fields {
		out[f.Field] = f.Message
	}
	return out
}

// TestBackupValidationBilingualHTTP：CB_001 逐字段校验说明与 CB_002 表达式
// 段位错误在 en-US 请求下输出英文，切回 zh-CN 后中文原文逐字不变。
func TestBackupValidationBilingualHTTP(t *testing.T) {
	app := newTestApp(t)
	resolver := &langResolver{panel: i18n.LangEnUS}
	app.auth.SetLanguageResolver(resolver)
	admin := initWizardAndLogin(t, app)

	badJob := map[string]any{
		"name": "nightly",
		"sourceItems": []map[string]any{
			{"type": "site_dir", "path": "relative/site"},
		},
		"targetType":     "local",
		"targetConfig":   map[string]any{"path": "relative/backup"},
		"retentionCount": 101,
		"scheduleCron":   "0 3 * * *",
	}
	env := doReq(t, app, "POST", "/cron/backup-job/create", &admin, badJob, true)
	wantCode(t, env, "CB_001")
	if env.Message != "Invalid parameters" {
		t.Fatalf("en CB_001 message = %q", env.Message)
	}
	fields := fieldMessages(env)
	wantEn := map[string]string{
		"sourceItems":       "Site directory item path must be absolute",
		"targetConfig.path": "Local target path must be absolute",
		"retentionCount":    "Retention count must be within 1..100",
	}
	for k, want := range wantEn {
		if fields[k] != want {
			t.Fatalf("en CB_001 field %s = %q, want %q (all=%v)", k, fields[k], want, fields)
		}
	}

	// CB_002：表达式段位错误（英文）。
	env = doReq(t, app, "POST", "/cron/job/validate", &admin, map[string]any{"expr": "99 * * * *"}, true)
	wantCode(t, env, "CB_002")
	if env.Message != "Invalid cron expression" {
		t.Fatalf("en CB_002 message = %q", env.Message)
	}
	var exprErrs struct {
		Errors []string `json:"errors"`
	}
	if err := json.Unmarshal(env.Data, &exprErrs); err != nil || len(exprErrs.Errors) == 0 {
		t.Fatalf("en CB_002 data = %s (%v)", env.Data, err)
	}
	if !strings.Contains(exprErrs.Errors[0], "minute field") ||
		!strings.Contains(exprErrs.Errors[0], "out of range") {
		t.Fatalf("en CB_002 errors[0] = %q", exprErrs.Errors[0])
	}

	// 切回中文：message / fields / errors 与原有中文原文一致。
	resolver.panel = i18n.LangZhCN
	env = doReq(t, app, "POST", "/cron/backup-job/create", &admin, badJob, true)
	wantCode(t, env, "CB_001")
	if env.Message != "参数错误" {
		t.Fatalf("zh CB_001 message = %q", env.Message)
	}
	fields = fieldMessages(env)
	wantZh := map[string]string{
		"sourceItems":       "站点目录项 path 须为绝对路径",
		"targetConfig.path": "本地目标须为绝对路径",
		"retentionCount":    "保留份数须在 1..100",
	}
	for k, want := range wantZh {
		if fields[k] != want {
			t.Fatalf("zh CB_001 field %s = %q, want %q (all=%v)", k, fields[k], want, fields)
		}
	}
	env = doReq(t, app, "POST", "/cron/job/validate", &admin, map[string]any{"expr": "99 * * * *"}, true)
	wantCode(t, env, "CB_002")
	if env.Message != "cron 表达式非法" {
		t.Fatalf("zh CB_002 message = %q", env.Message)
	}
	exprErrs.Errors = nil
	if err := json.Unmarshal(env.Data, &exprErrs); err != nil || len(exprErrs.Errors) == 0 {
		t.Fatalf("zh CB_002 data = %s (%v)", env.Data, err)
	}
	if !strings.Contains(exprErrs.Errors[0], "分钟段") || !strings.Contains(exprErrs.Errors[0], "取值越界") {
		t.Fatalf("zh CB_002 errors[0] = %q", exprErrs.Errors[0])
	}
}
