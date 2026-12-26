package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	"github.com/gin-gonic/gin"
)

// perm_test.go 覆盖 v2.12 RequirePerm 权限键守卫（D-19）：admin 通配、readonly
// 15 查看键、自定义角色集合、失败关闭与 AUTH_008 data.missingPermission。

func runPerm(id *authsvc.Identity, perm string) (*httptest.ResponseRecorder, string) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/probe", func(c *gin.Context) {
		if id != nil {
			SetIdentity(c, id)
		}
		c.Next()
	}, RequirePerm(perm), func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/probe", nil)
	r.ServeHTTP(w, req)
	return w, w.Body.String()
}

func TestRequirePerm(t *testing.T) {
	// 未认证 → AUTH_001。
	if _, body := runPerm(nil, "env.view"); !strings.Contains(body, "AUTH_001") {
		t.Fatalf("unauthenticated body = %s", body)
	}
	// 内置 admin 通配（含保留权限）。
	admin := &authsvc.Identity{UserID: 1, Role: "admin"}
	for _, perm := range []string{"env.view", "env.manage", "terminal.use", "site.cert_export"} {
		w, body := runPerm(admin, perm)
		if w.Code != 200 || body != "ok" {
			t.Fatalf("admin %s = %d %s", perm, w.Code, body)
		}
	}
	// 内置 readonly：15 查看键可，管理/保留键拒（Permissions nil 回退兼容）。
	ro := &authsvc.Identity{UserID: 2, Role: "readonly"}
	if w, body := runPerm(ro, "firewall.view"); w.Code != 200 || body != "ok" {
		t.Fatalf("readonly view = %d %s", w.Code, body)
	}
	w, body := runPerm(ro, "firewall.manage")
	if w.Code != 200 || !strings.Contains(body, "AUTH_008") || !strings.Contains(body, `"missingPermission":"firewall.manage"`) {
		t.Fatalf("readonly manage = %d %s", w.Code, body)
	}
	var env struct {
		Code string `json:"code"`
		Data struct {
			Missing string `json:"missingPermission"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &env); err != nil || env.Code != "AUTH_008" || env.Data.Missing != "firewall.manage" {
		t.Fatalf("AUTH_008 envelope = %s err=%v", body, err)
	}
	// 自定义角色权限集合。
	custom := &authsvc.Identity{UserID: 3, Role: "custom-1", Permissions: []string{"firewall.view", "backup.restore"}}
	if w, body := runPerm(custom, "backup.restore"); w.Code != 200 || body != "ok" {
		t.Fatalf("custom backup.restore = %d %s", w.Code, body)
	}
	if _, body := runPerm(custom, "firewall.manage"); !strings.Contains(body, "AUTH_008") {
		t.Fatalf("custom manage = %s", body)
	}
	// 失败关闭：空权限集一律拒绝。
	closed := &authsvc.Identity{UserID: 4, Role: "custom-99", Permissions: []string{}}
	if _, body := runPerm(closed, "panel.view"); !strings.Contains(body, "AUTH_008") {
		t.Fatalf("fail-closed = %s", body)
	}
}
