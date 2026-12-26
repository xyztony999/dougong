package auth

import (
	"encoding/json"
	"strings"
	"testing"

	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// role_test.go 是 v2.12 角色与权限管理五接口 HTTP 全栈测试：权限边界
// （account.role.manage 保留仅 admin）、CRUD、权限蕴含规范化、用户角色指派、
// 登录/会话响应 user +roleName +permissions 与权限即时生效。

func TestRoleEndpointsHTTP(t *testing.T) {
	ts := newTestServer(t)
	env, resp := do(t, ts, "POST", "/auth/init/wizard", loginBody("admin"), nil)
	wantCode(t, env, "0")
	var wiz struct {
		CsrfToken string `json:"csrfToken"`
		User      struct {
			Role        string   `json:"role"`
			RoleName    string   `json:"roleName"`
			Permissions []string `json:"permissions"`
		} `json:"user"`
	}
	if err := json.Unmarshal(env.Data, &wiz); err != nil || wiz.User.RoleName == "" || len(wiz.User.Permissions) != 42 {
		t.Fatalf("wizard user = %+v data=%s", wiz.User, env.Data)
	}
	adminCookie := extractCookie(t, resp, authsvc.SessionCookieName)
	adminH := sessionHeaders(ts, adminCookie, wiz.CsrfToken)

	// 初始化 readonly 用户并登录：角色管理 5 接口越界 AUTH_008。
	env, _ = do(t, ts, "POST", "/auth/user/create",
		map[string]string{"username": "viewer", "password": testCred, "role": "readonly"}, adminH)
	wantCode(t, env, "0")
	env, vresp := do(t, ts, "POST", "/auth/session/login", loginBody("viewer"), nil)
	wantCode(t, env, "0")
	var vlogin struct {
		CsrfToken string `json:"csrfToken"`
		User      struct {
			Role        string   `json:"role"`
			RoleName    string   `json:"roleName"`
			Permissions []string `json:"permissions"`
		} `json:"user"`
	}
	_ = json.Unmarshal(env.Data, &vlogin)
	if vlogin.User.Role != "readonly" || vlogin.User.RoleName == "" || len(vlogin.User.Permissions) != 17 {
		t.Fatalf("readonly login user = %+v", vlogin.User)
	}
	roCookie := extractCookie(t, vresp, authsvc.SessionCookieName)
	roH := sessionHeaders(ts, roCookie, vlogin.CsrfToken)
	for _, path := range []string{"/auth/role/list", "/auth/permission/list"} {
		env, _ = do(t, ts, "GET", path, nil, cookieOnly(roCookie))
		wantCode(t, env, "AUTH_008")
		if !strings.Contains(string(env.Data), `"missingPermission":"account.role.manage"`) {
			t.Fatalf("%s readonly data = %s", path, env.Data)
		}
	}
	for _, path := range []string{"/auth/role/create", "/auth/role/update", "/auth/role/delete"} {
		env, _ = do(t, ts, "POST", path, map[string]any{"name": "x", "permissions": []string{"env.view"}}, roH)
		wantCode(t, env, "AUTH_008")
	}
	// 未登录 → AUTH_001；admin 缺 CSRF → AUTH_003。
	env, _ = do(t, ts, "GET", "/auth/role/list", nil, nil)
	wantCode(t, env, "AUTH_001")
	env, _ = do(t, ts, "POST", "/auth/role/create",
		map[string]any{"name": "Ops", "permissions": []string{"env.view"}},
		map[string]string{"Cookie": authsvc.SessionCookieName + "=" + adminCookie, "Origin": ts.URL})
	wantCode(t, env, "AUTH_003")

	// admin：角色列表（内置 2 + 自定义 0）与权限目录（42 键；v2.14）。
	env, _ = do(t, ts, "GET", "/auth/role/list", nil, cookieOnly(adminCookie))
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"code":"admin"`) ||
		!strings.Contains(string(env.Data), `"code":"readonly"`) ||
		!strings.Contains(string(env.Data), `"builtin":true`) ||
		!strings.Contains(string(env.Data), `"total":2`) {
		t.Fatalf("role list = %s", env.Data)
	}
	env, _ = do(t, ts, "GET", "/auth/permission/list", nil, cookieOnly(adminCookie))
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"total":42`) ||
		!strings.Contains(string(env.Data), `"code":"site.cert_export"`) ||
		!strings.Contains(string(env.Data), `"reserved":true`) ||
		!strings.Contains(string(env.Data), `"name":{"zh":`) {
		t.Fatalf("permission list = %s", env.Data)
	}

	// 创建角色：env.manage 自动补齐 env.view；保留权限/未知权限 AUTH_012。
	env, _ = do(t, ts, "POST", "/auth/role/create",
		map[string]any{"name": "Ops", "description": "运维", "permissions": []string{"env.manage"}}, adminH)
	wantCode(t, env, "0")
	var roleResp struct {
		Role struct {
			ID          *int64   `json:"id"`
			Code        string   `json:"code"`
			Name        string   `json:"name"`
			Description string   `json:"description"`
			Builtin     bool     `json:"builtin"`
			Permissions []string `json:"permissions"`
			UserCount   int64    `json:"userCount"`
		} `json:"role"`
	}
	_ = json.Unmarshal(env.Data, &roleResp)
	if roleResp.Role.ID == nil || roleResp.Role.Code != "custom-1" || roleResp.Role.Name != "Ops" ||
		roleResp.Role.Builtin || roleResp.Role.UserCount != 0 ||
		strings.Join(roleResp.Role.Permissions, ",") != "env.view,env.manage" {
		t.Fatalf("role create = %+v", roleResp.Role)
	}
	env, _ = do(t, ts, "POST", "/auth/role/create",
		map[string]any{"name": "Bad", "permissions": []string{"site.cert_export"}}, adminH)
	wantCode(t, env, "AUTH_012")
	if !strings.Contains(string(env.Data), `"field":"permissions"`) {
		t.Fatalf("reserved data = %s", env.Data)
	}
	env, _ = do(t, ts, "POST", "/auth/role/create",
		map[string]any{"name": "ops", "permissions": []string{"env.view"}}, adminH)
	wantCode(t, env, "AUTH_022")
	if !strings.Contains(string(env.Data), `"name":"ops"`) {
		t.Fatalf("name taken data = %s", env.Data)
	}

	// 用户指派自定义角色 → 登录响应含 roleName/permissions → 会话受限。
	env, _ = do(t, ts, "POST", "/auth/user/create",
		map[string]string{"username": "envops", "password": testCred, "role": "custom-1"}, adminH)
	wantCode(t, env, "0")
	var created struct {
		Role     string `json:"role"`
		RoleName string `json:"roleName"`
	}
	_ = json.Unmarshal(env.Data, &created)
	if created.Role != "custom-1" || created.RoleName != "Ops" {
		t.Fatalf("created user = %+v", created)
	}
	env, uresp := do(t, ts, "POST", "/auth/session/login", loginBody("envops"), nil)
	wantCode(t, env, "0")
	var ulogin struct {
		CsrfToken string `json:"csrfToken"`
		User      struct {
			Role        string   `json:"role"`
			RoleName    string   `json:"roleName"`
			Permissions []string `json:"permissions"`
		} `json:"user"`
	}
	_ = json.Unmarshal(env.Data, &ulogin)
	if ulogin.User.Role != "custom-1" || ulogin.User.RoleName != "Ops" ||
		strings.Join(ulogin.User.Permissions, ",") != "env.view,env.manage" {
		t.Fatalf("custom login user = %+v", ulogin.User)
	}
	userCookie := extractCookie(t, uresp, authsvc.SessionCookieName)
	// 自定义角色可看 user/list（env 角色无 account.user.view？不允许）→ AUTH_008；
	// 会话自身 current 可看。
	env, _ = do(t, ts, "GET", "/auth/session/current", nil, cookieOnly(userCookie))
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"roleName":"Ops"`) ||
		!strings.Contains(string(env.Data), `"permissions":["env.view","env.manage"]`) {
		t.Fatalf("current = %s", env.Data)
	}
	env, _ = do(t, ts, "GET", "/auth/user/list", nil, cookieOnly(userCookie))
	wantCode(t, env, "AUTH_008")
	if !strings.Contains(string(env.Data), `"missingPermission":"account.user.view"`) {
		t.Fatalf("custom user/list data = %s", env.Data)
	}

	// 用户列表 +roleName/+roleId。
	env, _ = do(t, ts, "GET", "/auth/user/list", nil, cookieOnly(adminCookie))
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"roleName":"Ops"`) || !strings.Contains(string(env.Data), `"roleId":1`) ||
		!strings.Contains(string(env.Data), `"roleId":null`) {
		t.Fatalf("user list = %s", env.Data)
	}

	// 更新角色：改权限为 env.view → 在线用户下一次请求即时生效。
	one := []string{"env.view"}
	env, _ = do(t, ts, "POST", "/auth/role/update",
		map[string]any{"roleId": 1, "permissions": one}, adminH)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"permissions":["env.view"]`) {
		t.Fatalf("role update = %s", env.Data)
	}
	env, _ = do(t, ts, "GET", "/auth/session/current", nil, cookieOnly(userCookie))
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"permissions":["env.view"]`) ||
		strings.Contains(string(env.Data), `"env.manage"`) {
		t.Fatalf("permission change not immediate: %s", env.Data)
	}
	// 更新校验：缺 roleId → AUTH_012 field=roleId；不存在 → AUTH_019。
	env, _ = do(t, ts, "POST", "/auth/role/update", map[string]any{"name": "X"}, adminH)
	wantCode(t, env, "AUTH_012")
	if !strings.Contains(string(env.Data), `"field":"roleId"`) {
		t.Fatalf("missing roleId data = %s", env.Data)
	}
	env, _ = do(t, ts, "POST", "/auth/role/update", map[string]any{"roleId": 999, "name": "Xyz"}, adminH)
	wantCode(t, env, "AUTH_019")

	// 删除被引用角色 → AUTH_021 data userCount；删用户后可删。
	env, _ = do(t, ts, "POST", "/auth/role/delete", map[string]any{"roleId": 1}, adminH)
	wantCode(t, env, "AUTH_021")
	if !strings.Contains(string(env.Data), `"roleCode":"custom-1"`) || !strings.Contains(string(env.Data), `"userCount":1`) {
		t.Fatalf("AUTH_021 data = %s", env.Data)
	}
	var envopsID int64
	env, _ = do(t, ts, "GET", "/auth/user/list", nil, cookieOnly(adminCookie))
	var raw struct {
		Items []struct {
			ID       int64  `json:"id"`
			Username string `json:"username"`
		} `json:"items"`
	}
	_ = json.Unmarshal(env.Data, &raw)
	for _, it := range raw.Items {
		if it.Username == "envops" {
			envopsID = it.ID
		}
	}
	if envopsID == 0 {
		t.Fatalf("envops id not found: %s", env.Data)
	}
	env, _ = do(t, ts, "POST", "/auth/user/delete", map[string]any{"userId": envopsID}, adminH)
	wantCode(t, env, "0")
	env, _ = do(t, ts, "POST", "/auth/role/delete", map[string]any{"roleId": 1}, adminH)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"deleted":true`) || !strings.Contains(string(env.Data), `"roleCode":"custom-1"`) {
		t.Fatalf("role delete = %s", env.Data)
	}
	env, _ = do(t, ts, "POST", "/auth/role/delete", map[string]any{"roleId": 1}, adminH)
	wantCode(t, env, "AUTH_019")
}
