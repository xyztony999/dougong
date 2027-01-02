package panel

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	panelsvc "github.com/dougong/dougong/backend/internal/service/panel"
	"github.com/gin-gonic/gin"
)

// releaseStub 是可控的 GitHub Releases latest 替身（状态码 / 响应体 / 请求计数）。
type releaseStub struct {
	mu     sync.Mutex
	status int
	body   string
	hits   int32
}

func (s *releaseStub) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	atomic.AddInt32(&s.hits, 1)
	s.mu.Lock()
	status, body := s.status, s.body
	s.mu.Unlock()
	if status != 0 && status != http.StatusOK {
		w.WriteHeader(status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(body))
}

func (s *releaseStub) set(status int, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status, s.body = status, body
}

func (s *releaseStub) requestCount() int { return int(atomic.LoadInt32(&s.hits)) }

// updateCheckData 是 POST /panel/system/update-check 的 data（旧 5 字段 + v3.12
// additive 3 字段，D-P37）。
type updateCheckData struct {
	CurrentVersion        string  `json:"currentVersion"`
	LatestVersion         *string `json:"latestVersion"`
	UpdateAvailable       bool    `json:"updateAvailable"`
	CheckedAt             string  `json:"checkedAt"`
	CanDownload           bool    `json:"canDownload"`
	ReleaseNotes          *string `json:"releaseNotes"`
	ReleaseNotesTruncated bool    `json:"releaseNotesTruncated"`
	ReleaseURL            *string `json:"releaseUrl"`
}

// auditTotal 读取审计日志总数（无审计副作用断言用）。
func auditTotal(t *testing.T, app *testApp, sess *session) int64 {
	t.Helper()
	env, _ := do(t, app.ts, "GET", "/auth/audit-log/list", nil, sess, false)
	wantCode(t, env, "0")
	var list struct {
		Total int64 `json:"total"`
	}
	if err := json.Unmarshal(env.Data, &list); err != nil {
		t.Fatalf("audit list decode: %v", err)
	}
	return list.Total
}

// TestUpdateCheckReleaseHTTP 覆盖 v3.12（D-P37/D-P38）update-check 响应 additive
// 扩展的 HTTP 全栈：路由表 23 接口不变、update_check=0 零外呼 PANEL_004、权限
// （admin-only / CSRF / readonly / 自定义角色 AUTH_008）、5 旧字段 + 3 新字段恒
// 下发（JSON 8 键）、同一响应仅 1 次外呼、online_update 门控旧语义不变、无新版本
// 三字段 null/false/null、超长截断透传、版本源失败 PANEL_005 不重试、不写审计。
func TestUpdateCheckReleaseHTTP(t *testing.T) {
	stub := &releaseStub{}
	stub.set(http.StatusOK, `{"tag_name":"v0.0.1","body":"## 更新内容\n- 登录后弹窗提醒","html_url":"https://github.com/xyztony999/dougong/releases/tag/v0.0.1"}`)
	srv := httptest.NewServer(stub)
	defer srv.Close()

	app := newTestApp(t, panelsvc.WithVersionSource(&panelsvc.GitHubReleaseSource{BaseURL: srv.URL}))
	admin := initWizardAndLogin(t, app)

	// 路由表 23 接口不变（v3.12 零新增 HTTP 路由）。
	engine := gin.New()
	NewModule(app.auth, app.svc).Register(engine.Group("/panel"))
	if got := len(engine.Routes()); got != 23 {
		t.Fatalf("panel routes = %d, want 23", got)
	}

	// 建 readonly 与自定义角色账号（权限边界：仅 admin 可调用 update-check）。
	env, _ := do(t, app.ts, "POST", "/auth/user/create", map[string]any{
		"username": "watcher", "password": testCred, "role": "readonly",
	}, &admin, true)
	wantCode(t, env, "0")
	ro := login(t, app, "watcher")
	env, _ = do(t, app.ts, "POST", "/auth/role/create", map[string]any{
		"name": "MonitorOnly", "description": "仅监控", "permissions": []string{authsvc.PermMonitoringView},
	}, &admin, true)
	wantCode(t, env, "0")
	var roleResp struct {
		Role struct {
			Code string `json:"code"`
		} `json:"role"`
	}
	if err := json.Unmarshal(env.Data, &roleResp); err != nil || roleResp.Role.Code == "" {
		t.Fatalf("role create = %s", env.Data)
	}
	env, _ = do(t, app.ts, "POST", "/auth/user/create", map[string]any{
		"username": "monuser", "password": testCred, "role": roleResp.Role.Code,
	}, &admin, true)
	wantCode(t, env, "0")
	cust := login(t, app, "monuser")

	// 未登录 → AUTH_001。
	env, _ = do(t, app.ts, "POST", "/panel/system/update-check", nil, nil, false)
	wantCode(t, env, "AUTH_001")

	// 默认 update_check=0 → PANEL_004 且零外呼（不触达版本源）。
	env, _ = do(t, app.ts, "POST", "/panel/system/update-check", nil, &admin, true)
	wantCode(t, env, "PANEL_004")
	if got := stub.requestCount(); got != 0 {
		t.Fatalf("update_check=0 outbound requests = %d, want 0", got)
	}

	// 开启更新检查（写审计 panel_config_changed）。
	env, _ = do(t, app.ts, "POST", "/panel/config/update", map[string]any{"updateCheck": true}, &admin, true)
	wantCode(t, env, "0")

	// 缺 CSRF → AUTH_003。
	env, _ = do(t, app.ts, "POST", "/panel/system/update-check", nil, &admin, false)
	wantCode(t, env, "AUTH_003")

	// readonly 与自定义角色 → AUTH_008（权限边界不变，不触达版本源）。
	env, _ = do(t, app.ts, "POST", "/panel/system/update-check", nil, &ro, true)
	wantCode(t, env, "AUTH_008")
	env, _ = do(t, app.ts, "POST", "/panel/system/update-check", nil, &cust, true)
	wantCode(t, env, "AUTH_008")
	if got := stub.requestCount(); got != 0 {
		t.Fatalf("rejected calls must not reach version source, requests = %d", got)
	}

	// admin + CSRF：响应恒含 5 旧字段 + 3 additive 字段（8 键）；同一响应仅 1 次外呼。
	auditBefore := auditTotal(t, app, &admin)
	env, _ = do(t, app.ts, "POST", "/panel/system/update-check", nil, &admin, true)
	wantCode(t, env, "0")
	if got := stub.requestCount(); got != 1 {
		t.Fatalf("version source requests = %d, want 1", got)
	}
	var rawKeys map[string]json.RawMessage
	if err := json.Unmarshal(env.Data, &rawKeys); err != nil {
		t.Fatalf("data decode: %v (%s)", err, env.Data)
	}
	wantKeys := []string{"currentVersion", "latestVersion", "updateAvailable", "checkedAt", "canDownload", "releaseNotes", "releaseNotesTruncated", "releaseUrl"}
	if len(rawKeys) != len(wantKeys) {
		t.Fatalf("response keys = %v, want %v", rawKeys, wantKeys)
	}
	for _, k := range wantKeys {
		if _, ok := rawKeys[k]; !ok {
			t.Fatalf("missing key %q in %s", k, env.Data)
		}
	}
	got := decodeData[updateCheckData](t, env.Data)
	if got.CurrentVersion != "dev" || got.LatestVersion == nil || *got.LatestVersion != "v0.0.1" || !got.UpdateAvailable {
		t.Fatalf("legacy fields = %+v", got)
	}
	if _, err := time.Parse(time.RFC3339, got.CheckedAt); err != nil {
		t.Fatalf("checkedAt = %q not RFC3339: %v", got.CheckedAt, err)
	}
	if got.CanDownload {
		t.Fatal("canDownload = true, want false (online_update=0)")
	}
	if got.ReleaseNotes == nil || *got.ReleaseNotes != "## 更新内容\n- 登录后弹窗提醒" || got.ReleaseNotesTruncated {
		t.Fatalf("releaseNotes fields = %+v", got)
	}
	if got.ReleaseURL == nil || *got.ReleaseURL != "https://github.com/xyztony999/dougong/releases/tag/v0.0.1" {
		t.Fatalf("releaseUrl = %v", got.ReleaseURL)
	}
	// 无审计写入（update-check 触发与结果不落审计）。
	if after := auditTotal(t, app, &admin); after != auditBefore {
		t.Fatalf("audit total changed by update-check: %d -> %d", auditBefore, after)
	}

	// 开启在线更新后 canDownload=true（旧字段语义不变）。
	env, _ = do(t, app.ts, "POST", "/panel/config/update", map[string]any{"onlineUpdate": true}, &admin, true)
	wantCode(t, env, "0")
	env, _ = do(t, app.ts, "POST", "/panel/system/update-check", nil, &admin, true)
	wantCode(t, env, "0")
	got = decodeData[updateCheckData](t, env.Data)
	if !got.CanDownload || !got.UpdateAvailable {
		t.Fatalf("canDownload with online_update=1 = %+v", got)
	}

	// 无新版本（latest=v0.0.0 → 当前 dev 视作 0.0.0）：三字段恒 null / false / null。
	stub.set(http.StatusOK, `{"tag_name":"v0.0.0","body":"仍有说明","html_url":"https://github.com/xyztony999/dougong/releases/tag/v0.0.0"}`)
	env, _ = do(t, app.ts, "POST", "/panel/system/update-check", nil, &admin, true)
	wantCode(t, env, "0")
	got = decodeData[updateCheckData](t, env.Data)
	if got.UpdateAvailable || got.CanDownload || got.ReleaseNotes != nil || got.ReleaseNotesTruncated || got.ReleaseURL != nil {
		t.Fatalf("no-new-version response = %+v (raw %s)", got, env.Data)
	}
	for _, want := range []string{`"releaseNotes":null`, `"releaseNotesTruncated":false`, `"releaseUrl":null`} {
		if !strings.Contains(string(env.Data), want) {
			t.Fatalf("no-new-version response missing %s: %s", want, env.Data)
		}
	}

	// 超长发布说明：截断至 8000 码点且 releaseNotesTruncated=true 经 HTTP 透传。
	longNotes := strings.Repeat("更", panelsvc.UpdateCheckReleaseNotesMaxChars+7)
	body, err := json.Marshal(map[string]string{
		"tag_name": "v0.0.2", "body": longNotes,
		"html_url": "https://github.com/xyztony999/dougong/releases/tag/v0.0.2",
	})
	if err != nil {
		t.Fatalf("marshal stub body: %v", err)
	}
	stub.set(http.StatusOK, string(body))
	env, _ = do(t, app.ts, "POST", "/panel/system/update-check", nil, &admin, true)
	wantCode(t, env, "0")
	got = decodeData[updateCheckData](t, env.Data)
	if got.ReleaseNotes == nil || utf8.RuneCountInString(*got.ReleaseNotes) != panelsvc.UpdateCheckReleaseNotesMaxChars || !got.ReleaseNotesTruncated {
		n := -1
		if got.ReleaseNotes != nil {
			n = utf8.RuneCountInString(*got.ReleaseNotes)
		}
		t.Fatalf("truncated notes over HTTP = runes %d, truncated %v, want %d / true", n, got.ReleaseNotesTruncated, panelsvc.UpdateCheckReleaseNotesMaxChars)
	}

	// 版本源 500 → PANEL_005（不重试）。
	beforeFail := stub.requestCount()
	stub.set(http.StatusInternalServerError, "")
	env, _ = do(t, app.ts, "POST", "/panel/system/update-check", nil, &admin, true)
	wantCode(t, env, "PANEL_005")
	if got := stub.requestCount(); got != beforeFail+1 {
		t.Fatalf("failed update-check requests = %d, want %d (no retry)", got, beforeFail+1)
	}
}
