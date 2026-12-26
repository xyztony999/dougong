package auth

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/api"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	"github.com/dougong/dougong/backend/internal/store"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
)

type panelLangResolver struct {
	panel string
	prefs map[int64]string
}

func (r *panelLangResolver) PanelLanguage(context.Context) string { return r.panel }

func (r *panelLangResolver) UserLanguage(_ context.Context, userID int64) string {
	if v, ok := r.prefs[userID]; ok {
		return v
	}
	return r.panel
}

// account-auth 注入面板语言解析器后：init/check.lang 返回面板默认语言；
// 未登录登录错误按面板默认语言输出英文；错误码/结构不变。
func TestInitCheckLangAndEnglishErrorsHTTP(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := store.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	repo := storeauth.New(db)
	if err := repo.Init().EnsureRow(ctx); err != nil {
		t.Fatalf("ensure init row: %v", err)
	}
	hasher, err := authsvc.NewBcryptHasher(10)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}
	svc := authsvc.New(repo, hasher, authsvc.NewTotpService(nil), authsvc.DefaultSessionPolicy())
	resolver := &panelLangResolver{panel: "en-US", prefs: map[int64]string{}}
	svc.SetLanguageResolver(resolver)
	auditSvc := audit.New(repo.Audit(), time.Now)
	server := api.NewServer()
	server.RegisterModules(NewModule(svc, auditSvc, false))
	ts := httptest.NewServer(server.Handler())
	t.Cleanup(ts.Close)

	// init/check.lang = 面板全局默认语言 en-US。
	env, _ := do(t, ts, "GET", "/auth/init/check", nil, nil)
	wantCode(t, env, "0")
	var st struct {
		Initialized bool   `json:"initialized"`
		AllowWizard bool   `json:"allowWizard"`
		Lang        string `json:"lang"`
	}
	if err := json.Unmarshal(env.Data, &st); err != nil || st.Lang != "en-US" || st.Initialized || !st.AllowWizard {
		t.Fatalf("init/check = %s err=%v", env.Data, err)
	}

	// 初始化向导（英文面板默认下，字段校验说明输出英文）。
	env, resp := do(t, ts, "POST", "/auth/init/wizard",
		map[string]string{"username": "admin", "password": "short"}, nil)
	wantCode(t, env, "AUTH_012")
	if env.Message != "Invalid parameters" {
		t.Fatalf("wizard validation message = %q", env.Message)
	}
	var fields struct {
		Fields []struct {
			Field   string `json:"field"`
			Message string `json:"message"`
		} `json:"fields"`
	}
	if err := json.Unmarshal(env.Data, &fields); err != nil || len(fields.Fields) == 0 ||
		fields.Fields[0].Field != "password" || fields.Fields[0].Message != "Password must be at least 8 characters" {
		t.Fatalf("wizard fields = %s", env.Data)
	}
	_ = resp

	// 未初始化时登录被 InitGuard 拦截 AUTH_009（英文面板默认）。
	env, _ = do(t, ts, "POST", "/auth/session/login", loginBody("admin"), nil)
	wantCode(t, env, "AUTH_009")
	if env.Message != "Operation not allowed in the current initialization state" {
		t.Fatalf("AUTH_009 message = %q", env.Message)
	}

	// 面板默认非法值回落 zh-CN（init/check.lang 同步）。
	resolver.panel = "fr-FR"
	env, _ = do(t, ts, "GET", "/auth/init/check", nil, nil)
	wantCode(t, env, "0")
	if err := json.Unmarshal(env.Data, &st); err != nil || st.Lang != i18n.LangZhCN {
		t.Fatalf("init/check fallback = %s", env.Data)
	}
}
