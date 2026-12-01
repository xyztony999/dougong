package appmgmt

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// ---- v0.7 传输层（日志路径订正 / C6 健康检查）----

// TestLogTailRouteV1_6（v1.6 M2 订正）：GET /app/log/tail 三段式可达（admin）；
// readonly 越界 AUTH_008（⚠️A8 不变）；旧两段式 GET /app/log 不再返回日志载荷
// （按未注册路由处理，旧路径不留）。
func TestLogTailRouteV1_6(t *testing.T) {
	app := newTestApp(t)
	admin := loginSession(t, app, "admin")
	readonly := createReadonly(t, app, admin)

	// 先登记一个应用（日志接口前置 APP_007）。
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.py"), []byte("pass"), 0o644); err != nil {
		t.Fatal(err)
	}
	createBody := `{"name":"log-app","dir":"` + filepath.ToSlash(dir) + `","entry":"app.py",
		"startMode":"preset_fastapi","startSpec":{"module":"app","app":"app"},"listenPort":` + strconv.Itoa(freeListenPort(t)) + `}`
	if out := post(t, app, admin, "/app/app/create", createBody); !strings.Contains(out, `"code":0`) {
		t.Fatalf("create: %s", out)
	}

	out := get(t, app, admin, "/app/log/tail?appId=1&lines=200")
	if !strings.Contains(out, `"code":0`) || !strings.Contains(out, `"content":"line1\nline2"`) {
		t.Fatalf("admin log/tail: %s", out)
	}
	if ro := get(t, app, readonly, "/app/log/tail?appId=1"); !strings.Contains(ro, "AUTH_008") {
		t.Fatalf("readonly log/tail want AUTH_008: %s", ro)
	}
	if old := get(t, app, admin, "/app/log?appId=1"); strings.Contains(old, `"content":`) {
		t.Fatalf("旧路径 /app/log 应不再可用（未注册路由），got: %.200s", old)
	}
}

// TestHealthSaveRoute（C6/D-19~D-21 传输层）：POST /app/app/health admin+CSRF；
// readonly 越界 AUTH_008；非法地址 APP_017 field=url；合法保存 code=0 且响应带
// health；app/list 条目带 health（未配置=unknown，两角色可见）。
func TestHealthSaveRoute(t *testing.T) {
	app := newTestApp(t)
	admin := loginSession(t, app, "admin")
	readonly := createReadonly(t, app, admin)

	// 创建一个应用（供健康配置挂靠）。
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.py"), []byte("pass"), 0o644); err != nil {
		t.Fatal(err)
	}
	createBody := `{"name":"hc-app","dir":"` + filepath.ToSlash(dir) + `","entry":"app.py",
		"startMode":"preset_fastapi","startSpec":{"module":"app","app":"app"},"listenPort":` + strconv.Itoa(freeListenPort(t)) + `}`
	out := post(t, app, admin, "/app/app/create", createBody)
	if !strings.Contains(out, `"code":0`) {
		t.Fatalf("create: %s", out)
	}

	// readonly 越界。
	if ro := post(t, app, readonly, "/app/app/health", `{"appId":1}`); !strings.Contains(ro, "AUTH_008") {
		t.Fatalf("readonly health want AUTH_008: %s", ro)
	}
	// 非法地址（非环回）：APP_017 field=url。
	if bad := post(t, app, admin, "/app/app/health",
		`{"appId":1,"url":"http://example.com/health"}`); !strings.Contains(bad, "APP_017") ||
		!strings.Contains(bad, `"field":"url"`) {
		t.Fatalf("非法地址 want APP_017 field=url: %s", bad)
	}
	// 合法保存（期望码不等于 stub 无探测通道下的默认探测——探测通道未装配时跳过探测）。
	ok := post(t, app, admin, "/app/app/health",
		`{"appId":1,"url":"http://127.0.0.1:8123/healthz","intervalSeconds":30,"expectedStatus":200}`)
	if !strings.Contains(ok, `"code":0`) || !strings.Contains(ok, `"health":`) {
		t.Fatalf("保存: %s", ok)
	}
	if !strings.Contains(ok, `"url":"http://127.0.0.1:8123/healthz"`) {
		t.Fatalf("响应应带配置地址: %s", ok)
	}
	// app/list 条目带 health（探测通道未装配 → status=unknown；enabled=true）。
	lo := get(t, app, admin, "/app/app/list")
	if !strings.Contains(lo, `"health":`) {
		t.Fatalf("list 应带 health 字段: %.400s", lo)
	}
	if !strings.Contains(lo, `"enabled":true`) {
		t.Fatalf("list health enabled 应为 true: %.400s", lo)
	}
	// 关闭。
	cl := post(t, app, admin, "/app/app/health", `{"appId":1}`)
	if !strings.Contains(cl, `"code":0`) || !strings.Contains(cl, `"enabled":false`) {
		t.Fatalf("关闭: %s", cl)
	}
	// 审计留痕（app_health_updated；detail 不含地址）由 service 同事务写入——
	// 经审计列表接口核对动作码存在。
	aud := get(t, app, admin, "/auth/audit-log/list?action=app_health_updated&page=1&pageSize=10")
	if !strings.Contains(aud, "app_health_updated") {
		t.Fatalf("审计列表应含 app_health_updated: %.400s", aud)
	}
	if strings.Contains(aud, "http://127.0.0.1:8123") {
		t.Fatal("审计 detail 不得含健康地址")
	}
}
