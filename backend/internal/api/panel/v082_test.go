package panel

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	panelsvc "github.com/dougong/dougong/backend/internal/service/panel"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
)

// menuPrefsData 是 GET /panel/menu-prefs/get 与 POST /panel/menu-prefs/update 的 data。
type menuPrefsData struct {
	Hidden   []string `json:"hidden"`
	Explicit bool     `json:"explicit"`
}

// wantField 断言 AUTH_012 首个字段错误的 field 名。
func wantField(t *testing.T, env envelope, field string) {
	t.Helper()
	fd := decodeData[fieldData](t, env.Data)
	if len(fd.Fields) == 0 || fd.Fields[0].Field != field {
		t.Fatalf("fields = %+v, want first field=%s", fd.Fields, field)
	}
}

// doRawBody 发送原始请求体（非法 JSON 等 bindError 断言用）并解析包络。
func doRawBody(t *testing.T, ts *httptest.Server, method, path, raw string, sess *session, withCSRF bool) envelope {
	t.Helper()
	req, err := http.NewRequest(method, ts.URL+path, bytes.NewReader([]byte(raw)))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if sess != nil {
		req.Header.Set("Cookie", authsvc.SessionCookieName+"="+sess.cookie)
		if withCSRF {
			req.Header.Set(authsvc.CSRFHeader, sess.csrf)
			req.Header.Set("Origin", ts.URL)
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do raw body %s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var env envelope
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("decode envelope %s %s: %v (body=%s)", method, path, err, body)
	}
	return env
}

// TestMenuPrefsHTTP 覆盖 v3.11 两接口的 HTTP 形态：鉴权 / CSRF / 默认值与
// 响应形状 / 保存校验（字段形态、保护项、未知项、非法 JSON）/ clearAll /
// 重复去重 / /panel/menu/list 零变化 / 不写审计。
func TestMenuPrefsHTTP(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)

	// 未登录 → AUTH_001。
	env, _ := do(t, app.ts, "GET", "/panel/menu-prefs/get", nil, nil, false)
	wantCode(t, env, "AUTH_001")
	env, _ = do(t, app.ts, "POST", "/panel/menu-prefs/update", map[string]any{"hidden": []string{}}, nil, true)
	wantCode(t, env, "AUTH_001")

	// 默认：hidden=[]、explicit=false；响应仅 hidden/explicit 两键且 hidden 为数组。
	env, _ = do(t, app.ts, "GET", "/panel/menu-prefs/get", nil, &admin, false)
	wantCode(t, env, "0")
	got := decodeData[menuPrefsData](t, env.Data)
	if got.Explicit || len(got.Hidden) != 0 || got.Hidden == nil {
		t.Fatalf("default menu prefs = %+v (raw %s)", got, env.Data)
	}
	var rawMap map[string]json.RawMessage
	if err := json.Unmarshal(env.Data, &rawMap); err != nil || len(rawMap) != 2 {
		t.Fatalf("response keys = %s", env.Data)
	}
	if !strings.Contains(string(env.Data), `"hidden":[]`) {
		t.Fatalf("empty hidden must serialize as []: %s", env.Data)
	}

	// 缺 CSRF → AUTH_003。
	env, _ = do(t, app.ts, "POST", "/panel/menu-prefs/update", map[string]any{"hidden": []string{"panel-about"}}, &admin, false)
	wantCode(t, env, "AUTH_003")

	// /panel/menu/list 快照（保存偏好前后必须零变化）。
	menuBefore, _ := do(t, app.ts, "GET", "/panel/menu/list", nil, &admin, false)
	wantCode(t, menuBefore, "0")

	// 普通保存：隐藏 panel-about → 响应与 GET 同形，explicit=true。
	env, _ = do(t, app.ts, "POST", "/panel/menu-prefs/update", map[string]any{"hidden": []string{"panel-about"}}, &admin, true)
	wantCode(t, env, "0")
	got = decodeData[menuPrefsData](t, env.Data)
	if !got.Explicit || len(got.Hidden) != 1 || got.Hidden[0] != "panel-about" {
		t.Fatalf("update = %+v (raw %s)", got, env.Data)
	}
	env, _ = do(t, app.ts, "GET", "/panel/menu-prefs/get", nil, &admin, false)
	wantCode(t, env, "0")
	got = decodeData[menuPrefsData](t, env.Data)
	if !got.Explicit || len(got.Hidden) != 1 || got.Hidden[0] != "panel-about" {
		t.Fatalf("read back = %+v", got)
	}

	// /panel/menu/list 契约与响应结构零变化（隐藏偏好不参与服务端过滤）。
	menuAfter, _ := do(t, app.ts, "GET", "/panel/menu/list", nil, &admin, false)
	wantCode(t, menuAfter, "0")
	if string(menuBefore.Data) != string(menuAfter.Data) {
		t.Fatalf("menu/list changed after saving prefs:\nbefore=%s\nafter=%s", menuBefore.Data, menuAfter.Data)
	}
	if !strings.Contains(string(menuAfter.Data), `"key":"panel-about"`) {
		t.Fatalf("menu/list must still include hidden item: %s", menuAfter.Data)
	}

	// 重复 Key 去重接受。
	env, _ = do(t, app.ts, "POST", "/panel/menu-prefs/update",
		map[string]any{"hidden": []string{"panel-about", "panel-about"}}, &admin, true)
	wantCode(t, env, "0")
	got = decodeData[menuPrefsData](t, env.Data)
	if len(got.Hidden) != 1 || got.Hidden[0] != "panel-about" {
		t.Fatalf("duplicate dedup = %+v", got)
	}

	// 字段形态与校验（AUTH_012 逐字段）。
	shapeCases := []struct {
		name  string
		body  map[string]any
		field string
	}{
		{"missing hidden", map[string]any{}, "hidden"},
		{"hidden null", map[string]any{"hidden": nil}, "hidden"},
		{"hidden not array", map[string]any{"hidden": "panel-about"}, "hidden"},
		{"hidden element not string", map[string]any{"hidden": []any{1}}, "hidden"},
		{"hidden element null", map[string]any{"hidden": []any{nil}}, "hidden"},
		{"clearAll true with non-empty hidden", map[string]any{"hidden": []string{"panel-about"}, "clearAll": true}, "hidden"},
		{"clearAll not bool string", map[string]any{"hidden": []string{}, "clearAll": "yes"}, "clearAll"},
		{"clearAll null", map[string]any{"hidden": []string{}, "clearAll": nil}, "clearAll"},
		{"clearAll number", map[string]any{"hidden": []string{}, "clearAll": 1}, "clearAll"},
	}
	for _, tc := range shapeCases {
		t.Run(tc.name, func(t *testing.T) {
			env, _ := do(t, app.ts, "POST", "/panel/menu-prefs/update", tc.body, &admin, true)
			wantCode(t, env, "AUTH_012")
			wantField(t, env, tc.field)
		})
	}
	// 非法 JSON → field=body。
	env = doRawBody(t, app.ts, "POST", "/panel/menu-prefs/update", `{"hidden":`, &admin, true)
	wantCode(t, env, "AUTH_012")
	wantField(t, env, "body")

	// panel-settings 永不可隐藏；未知 Key 拒绝；原偏好保持不变。
	env, _ = do(t, app.ts, "POST", "/panel/menu-prefs/update",
		map[string]any{"hidden": []string{"panel-settings"}}, &admin, true)
	wantCode(t, env, "AUTH_012")
	wantField(t, env, "hidden")
	fd := decodeData[fieldData](t, env.Data)
	if fd.Fields[0].Message != "不能隐藏面板设置或无权访问的菜单项" {
		t.Fatalf("protected message = %q", fd.Fields[0].Message)
	}
	env, _ = do(t, app.ts, "POST", "/panel/menu-prefs/update",
		map[string]any{"hidden": []string{"ghost"}}, &admin, true)
	wantCode(t, env, "AUTH_012")
	wantField(t, env, "hidden")
	env, _ = do(t, app.ts, "GET", "/panel/menu-prefs/get", nil, &admin, false)
	wantCode(t, env, "0")
	got = decodeData[menuPrefsData](t, env.Data)
	if len(got.Hidden) != 1 || got.Hidden[0] != "panel-about" {
		t.Fatalf("prefs changed by rejected update: %+v", got)
	}

	// 显示全部：hidden=[] + clearAll=true（或 clearAll=true 且 hidden 缺省）。
	env, _ = do(t, app.ts, "POST", "/panel/menu-prefs/update",
		map[string]any{"hidden": []string{}, "clearAll": true}, &admin, true)
	wantCode(t, env, "0")
	got = decodeData[menuPrefsData](t, env.Data)
	if !got.Explicit || len(got.Hidden) != 0 || got.Hidden == nil {
		t.Fatalf("clearAll = %+v", got)
	}
	env, _ = do(t, app.ts, "GET", "/panel/menu-prefs/get", nil, &admin, false)
	wantCode(t, env, "0")
	got = decodeData[menuPrefsData](t, env.Data)
	if !got.Explicit || len(got.Hidden) != 0 {
		t.Fatalf("after clearAll read = %+v (raw %s)", got, env.Data)
	}
	// 再次隐藏后以缺省 hidden 的 clearAll 清空。
	env, _ = do(t, app.ts, "POST", "/panel/menu-prefs/update",
		map[string]any{"hidden": []string{"panel-about"}}, &admin, true)
	wantCode(t, env, "0")
	env, _ = do(t, app.ts, "POST", "/panel/menu-prefs/update",
		map[string]any{"clearAll": true}, &admin, true)
	wantCode(t, env, "0")
	got = decodeData[menuPrefsData](t, env.Data)
	if !got.Explicit || len(got.Hidden) != 0 {
		t.Fatalf("clearAll without hidden = %+v", got)
	}

	// 无审计副作用：保存 / 显示全部不新增审计日志。
	auditBefore, _ := do(t, app.ts, "GET", "/auth/audit-log/list", nil, &admin, false)
	wantCode(t, auditBefore, "0")
	var beforeCount struct {
		Total int64 `json:"total"`
	}
	if err := json.Unmarshal(auditBefore.Data, &beforeCount); err != nil {
		t.Fatalf("audit list decode: %v", err)
	}
	env, _ = do(t, app.ts, "POST", "/panel/menu-prefs/update",
		map[string]any{"hidden": []string{"panel-about"}}, &admin, true)
	wantCode(t, env, "0")
	env, _ = do(t, app.ts, "POST", "/panel/menu-prefs/update",
		map[string]any{"hidden": []string{}, "clearAll": true}, &admin, true)
	wantCode(t, env, "0")
	env, _ = do(t, app.ts, "POST", "/panel/menu-prefs/update",
		map[string]any{"hidden": []string{"panel-about"}}, &admin, true)
	wantCode(t, env, "0")
	auditAfter, _ := do(t, app.ts, "GET", "/auth/audit-log/list", nil, &admin, false)
	wantCode(t, auditAfter, "0")
	var afterCount struct {
		Total int64 `json:"total"`
	}
	if err := json.Unmarshal(auditAfter.Data, &afterCount); err != nil {
		t.Fatalf("audit list decode: %v", err)
	}
	if afterCount.Total != beforeCount.Total {
		t.Fatalf("audit total changed by menu-prefs: %d -> %d", beforeCount.Total, afterCount.Total)
	}
}

// TestMenuPrefsAccountIsolationAndRolesHTTP 覆盖账号隔离、只读 / 自定义角色
// 权限边界（仅能隐藏自己可见菜单；不挂 RequirePerm；panel-settings 不可隐藏）
// 与隐藏 ≠ 禁用的菜单树语义。
func TestMenuPrefsAccountIsolationAndRolesHTTP(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)

	// 追加角色测试用菜单：roles（仅 admin）/ monitoring（monitoring.view）。
	app.svc.Menus().Register(
		panelsvc.MenuItem{Key: "roles", Permission: authsvc.PermAccountRoleManage, Title: "角色管理", Path: "/roles",
			Icon: "key", Order: 300, Visibility: []string{storeauth.RoleAdmin}},
		panelsvc.MenuItem{Key: "monitoring", Permission: authsvc.PermMonitoringView, Title: "监控概览", Path: "/monitoring",
			Icon: "pulse", Order: 310, Visibility: []string{storeauth.RoleAdmin, storeauth.RoleReadonly}},
	)

	// 建 readonly 账号。
	env, _ := do(t, app.ts, "POST", "/auth/user/create", map[string]any{
		"username": "watcher", "password": testCred, "role": "readonly",
	}, &admin, true)
	wantCode(t, env, "0")
	ro := login(t, app, "watcher")

	// readonly 默认空；隐藏可见项成功；管理员偏好不受影响（账号隔离）。
	env, _ = do(t, app.ts, "GET", "/panel/menu-prefs/get", nil, &ro, false)
	wantCode(t, env, "0")
	if got := decodeData[menuPrefsData](t, env.Data); got.Explicit || len(got.Hidden) != 0 {
		t.Fatalf("readonly default = %+v", got)
	}
	env, _ = do(t, app.ts, "POST", "/panel/menu-prefs/update",
		map[string]any{"hidden": []string{"panel-about"}}, &ro, true)
	wantCode(t, env, "0")
	if got := decodeData[menuPrefsData](t, env.Data); len(got.Hidden) != 1 || got.Hidden[0] != "panel-about" {
		t.Fatalf("readonly update = %+v", got)
	}
	env, _ = do(t, app.ts, "GET", "/panel/menu-prefs/get", nil, &admin, false)
	wantCode(t, env, "0")
	if got := decodeData[menuPrefsData](t, env.Data); got.Explicit || len(got.Hidden) != 0 {
		t.Fatalf("admin prefs affected by readonly: %+v", got)
	}

	// readonly 不可隐藏 panel-settings 与无权菜单 roles。
	env, _ = do(t, app.ts, "POST", "/panel/menu-prefs/update",
		map[string]any{"hidden": []string{"panel-settings"}}, &ro, true)
	wantCode(t, env, "AUTH_012")
	wantField(t, env, "hidden")
	env, _ = do(t, app.ts, "POST", "/panel/menu-prefs/update",
		map[string]any{"hidden": []string{"roles"}}, &ro, true)
	wantCode(t, env, "AUTH_012")
	wantField(t, env, "hidden")

	// admin 可隐藏 roles；readonly 可隐藏 monitoring（monitoring.view 在其权限内）。
	env, _ = do(t, app.ts, "POST", "/panel/menu-prefs/update",
		map[string]any{"hidden": []string{"roles"}}, &admin, true)
	wantCode(t, env, "0")
	env, _ = do(t, app.ts, "POST", "/panel/menu-prefs/update",
		map[string]any{"hidden": []string{"monitoring"}}, &ro, true)
	wantCode(t, env, "0")

	// 各自读回互不影响。
	env, _ = do(t, app.ts, "GET", "/panel/menu-prefs/get", nil, &admin, false)
	wantCode(t, env, "0")
	if got := decodeData[menuPrefsData](t, env.Data); len(got.Hidden) != 1 || got.Hidden[0] != "roles" {
		t.Fatalf("admin prefs = %+v", got)
	}
	env, _ = do(t, app.ts, "GET", "/panel/menu-prefs/get", nil, &ro, false)
	wantCode(t, env, "0")
	if got := decodeData[menuPrefsData](t, env.Data); len(got.Hidden) != 1 || got.Hidden[0] != "monitoring" {
		t.Fatalf("readonly prefs = %+v", got)
	}

	// 隐藏 ≠ 禁用：/panel/menu/list 仍下发被隐藏项，响应与偏好无关。
	env, _ = do(t, app.ts, "GET", "/panel/menu/list", nil, &ro, false)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"key":"monitoring"`) {
		t.Fatalf("hidden item must remain in menu/list: %s", env.Data)
	}

	// 自定义角色（仅 monitoring.view）：两接口不挂 RequirePerm 可访问，
	// 可隐藏 monitoring，不可隐藏无权菜单 roles。
	env, _ = do(t, app.ts, "POST", "/auth/role/create", map[string]any{
		"name": "MonOps", "description": "监控运维", "permissions": []string{authsvc.PermMonitoringView},
	}, &admin, true)
	wantCode(t, env, "0")
	var roleResp struct {
		Role struct {
			Code string `json:"code"`
		} `json:"role"`
	}
	if err := json.Unmarshal(env.Data, &roleResp); err != nil || roleResp.Role.Code != "custom-1" {
		t.Fatalf("role create = %s", env.Data)
	}
	env, _ = do(t, app.ts, "POST", "/auth/user/create", map[string]any{
		"username": "monuser", "password": testCred, "role": "custom-1",
	}, &admin, true)
	wantCode(t, env, "0")
	cust := login(t, app, "monuser")

	env, _ = do(t, app.ts, "GET", "/panel/menu-prefs/get", nil, &cust, false)
	wantCode(t, env, "0")
	env, _ = do(t, app.ts, "POST", "/panel/menu-prefs/update",
		map[string]any{"hidden": []string{"monitoring"}}, &cust, true)
	wantCode(t, env, "0")
	if got := decodeData[menuPrefsData](t, env.Data); len(got.Hidden) != 1 || got.Hidden[0] != "monitoring" {
		t.Fatalf("custom role update = %+v", got)
	}
	env, _ = do(t, app.ts, "POST", "/panel/menu-prefs/update",
		map[string]any{"hidden": []string{"roles"}}, &cust, true)
	wantCode(t, env, "AUTH_012")
	wantField(t, env, "hidden")
	env, _ = do(t, app.ts, "POST", "/panel/menu-prefs/update",
		map[string]any{"hidden": []string{"panel-settings"}}, &cust, true)
	wantCode(t, env, "AUTH_012")
	wantField(t, env, "hidden")

	// 自定义角色清空自己的隐藏项，不影响其他账号。
	env, _ = do(t, app.ts, "POST", "/panel/menu-prefs/update",
		map[string]any{"hidden": []string{}, "clearAll": true}, &cust, true)
	wantCode(t, env, "0")
	env, _ = do(t, app.ts, "GET", "/panel/menu-prefs/get", nil, &ro, false)
	wantCode(t, env, "0")
	if got := decodeData[menuPrefsData](t, env.Data); len(got.Hidden) != 1 || got.Hidden[0] != "monitoring" {
		t.Fatalf("readonly prefs affected by custom clearAll: %+v", got)
	}
}
