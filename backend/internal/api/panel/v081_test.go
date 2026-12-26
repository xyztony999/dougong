package panel

import (
	"encoding/json"
	"strings"
	"testing"

	panelsvc "github.com/dougong/dougong/backend/internal/service/panel"
)

// TestUpdateRoutesGuardsHTTP 在线更新四接口的权限矩阵与同步门控（api-panel-core.md
// v3.8 D-P34）：GET /panel/update/status 两角色；POST download / install / rollback
// admin+CSRF；online_update=0（默认）一律 PANEL_016；config/update onlineUpdate 即
// 时生效并回显 detail.onlineUpdate。
func TestUpdateRoutesGuardsHTTP(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)
	env, _ := do(t, app.ts, "POST", "/auth/user/create", map[string]any{
		"username": "watcher", "password": testCred, "role": "readonly",
	}, &admin, true)
	wantCode(t, env, "0")
	ro := login(t, app, "watcher")

	// 未登录 → AUTH_001。
	env, _ = do(t, app.ts, "GET", "/panel/update/status", nil, nil, false)
	wantCode(t, env, "AUTH_001")

	// 两角色可看 status（默认关闭、state=idle、envCheck 四项齐备）。
	for _, sess := range []*session{&admin, &ro} {
		env, _ = do(t, app.ts, "GET", "/panel/update/status", nil, sess, false)
		wantCode(t, env, "0")
		var v panelsvc.UpdateStatusView
		if err := json.Unmarshal(env.Data, &v); err != nil {
			t.Fatalf("decode status: %v (%s)", err, env.Data)
		}
		if v.OnlineUpdate.Enabled || v.State != panelsvc.UpdateStateIdle || len(v.EnvCheck.Items) != 4 || v.Source.APIBaseURL != "https://api.example.com" {
			t.Fatalf("status = %+v", v)
		}
	}

	// readonly：三个写接口越界 → AUTH_008。
	for _, p := range []string{"/panel/update/download", "/panel/update/install", "/panel/update/rollback"} {
		env, _ = do(t, app.ts, "POST", p, map[string]any{"version": "0.9.0"}, &ro, true)
		wantCode(t, env, "AUTH_008")
	}
	// 缺 CSRF → AUTH_003。
	env, _ = do(t, app.ts, "POST", "/panel/update/download", nil, &admin, false)
	wantCode(t, env, "AUTH_003")

	// online_update=0（默认）：download / install / rollback 一律 PANEL_016。
	env, _ = do(t, app.ts, "POST", "/panel/update/download", nil, &admin, true)
	wantCode(t, env, "PANEL_016")
	env, _ = do(t, app.ts, "POST", "/panel/update/install", map[string]any{"version": "0.9.0"}, &admin, true)
	wantCode(t, env, "PANEL_016")
	env, _ = do(t, app.ts, "POST", "/panel/update/rollback", map[string]any{"version": "0.8.0"}, &admin, true)
	wantCode(t, env, "PANEL_016")

	// 强确认字段校验先于开关门控：缺失 / 非字符串 → AUTH_012（field=version）。
	env, _ = do(t, app.ts, "POST", "/panel/update/install", map[string]any{}, &admin, true)
	wantCode(t, env, "AUTH_012")
	if !strings.Contains(string(env.Data), `"field":"version"`) {
		t.Fatalf("missing version data = %s", env.Data)
	}
	env, _ = do(t, app.ts, "POST", "/panel/update/rollback", map[string]any{"version": 123}, &admin, true)
	wantCode(t, env, "AUTH_012")
	if !strings.Contains(string(env.Data), `"field":"version"`) {
		t.Fatalf("non-string version data = %s", env.Data)
	}

	// 开启在线更新：POST /panel/config/update {"onlineUpdate": true} → detail 回显 +
	// status 同步；update-check 的 canDownload 字段存在（默认 update_check=0 → PANEL_004）。
	env, _ = do(t, app.ts, "POST", "/panel/config/update", map[string]any{"onlineUpdate": true}, &admin, true)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"onlineUpdate":{"enabled":true,"effectMode":"immediate"}`) {
		t.Fatalf("detail onlineUpdate = %s", env.Data)
	}
	env, _ = do(t, app.ts, "GET", "/panel/update/status", nil, &ro, false)
	if !strings.Contains(string(env.Data), `"onlineUpdate":{"enabled":true,"effectMode":"immediate"}`) {
		t.Fatalf("status onlineUpdate = %s (code=%v msg=%s)", env.Data, env.Code, env.Message)
	}
	// 开启后无暂存版本 → install 走到暂存校验 PANEL_018；无上一版 → rollback PANEL_023。
	env, _ = do(t, app.ts, "POST", "/panel/update/install", map[string]any{"version": "0.9.0"}, &admin, true)
	wantCode(t, env, "PANEL_018")
	env, _ = do(t, app.ts, "POST", "/panel/update/rollback", map[string]any{"version": "0.8.0"}, &admin, true)
	wantCode(t, env, "PANEL_023")
	// 关闭在线更新仍可看 status，但写接口回到 PANEL_016。
	env, _ = do(t, app.ts, "POST", "/panel/config/update", map[string]any{"onlineUpdate": false}, &admin, true)
	wantCode(t, env, "0")
	env, _ = do(t, app.ts, "POST", "/panel/update/install", map[string]any{"version": "0.9.0"}, &admin, true)
	wantCode(t, env, "PANEL_016")
}
