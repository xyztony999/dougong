package envmgmt

// v1.9 包与扩展管理七个接口的全栈 httptest（api-env-mgmt.md §3.3 权限矩阵）：
// 查看类两角色可看（ADR-018 全可看）、变更 admin+CSRF、readonly 越界 AUTH_008、
// 参数校验 AUTH_012、未登录 AUTH_001；通道探测与命令执行全伪化。

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/envpack"
	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	envsvc "github.com/dougong/dougong/backend/internal/service/envmgmt"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
)

// newPackageTestApp apt 通道 + npm 可用的环境管理服务（node 环境已装）。
func newPackageTestApp(t *testing.T) *testApp {
	t.Helper()
	return newTestAppWith(t, func(db *sql.DB) *envsvc.Service {
		run := func(_ context.Context, _ map[string]string, name string, args []string) (string, error) {
			joined := name + " " + strings.Join(args, " ")
			switch {
			case name == "dpkg-query" && (args[len(args)-1] == "nodejs" || args[len(args)-1] == "php-fpm"):
				return "install ok installed 1.0\n", nil
			case name == "dpkg-query":
				return "dpkg-query: no packages found matching " + args[len(args)-1], errors.New("exit status 1")
			case name == "node":
				return "v22.1.0\n", nil
			case joined == "npm --version":
				return "11.4.2\n", nil
			case joined == "npm ls -g --depth=0 --json":
				return `{"dependencies":{"npm":{"version":"11.4.2"}}}`, nil
			case strings.HasPrefix(joined, "npm install -g "):
				return "", nil
			}
			return "", errors.New("unexpected call: " + joined)
		}
		probe := func(n string) (string, error) {
			switch n {
			case "apt", "dpkg", "npm":
				return "/usr/bin/" + n, nil
			}
			return "", errors.New("not found: " + n)
		}
		vio := &envpack.VendorIO{RegistryGet: func(_ context.Context, url string) ([]byte, error) {
			if strings.Contains(url, "no-such-pkg") {
				return nil, &envpack.HTTPStatusError{Code: 404}
			}
			return []byte(`{"dist-tags":{"latest":"5.7.0"},"versions":{"5.6.3":{},"5.7.0":{}}}`), nil
		}}
		return envsvc.New(envpack.NewGatewayWithVendorIO(probe, run, vio),
			sysd.NewGateway(0), storeenv.New(db), envsvc.Options{})
	})
}

func mustContain(t *testing.T, out string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(out, w) {
			t.Fatalf("响应缺 %q：%s", w, out)
		}
	}
}

// postNoCsrf 带登录态但不带 CSRF 头的写请求。
func postNoCsrf(t *testing.T, app *testApp, s session, path, body string) string {
	t.Helper()
	req, _ := http.NewRequest("POST", app.ts.URL+path, bytes.NewReader([]byte(body)))
	req.Header.Set("Cookie", authsvc.SessionCookieName+"="+s.cookie)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", app.ts.URL)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return string(raw)
}

func TestPackageEndpointsMatrix(t *testing.T) {
	app := newPackageTestApp(t)
	admin := loginSession(t, app, "admin")
	ro := createReadonly(t, app, admin)

	// 查看类两角色可看：清单、可用版本、包任务台账；profile 带 packageSupported。
	for _, s := range []session{admin, ro} {
		mustContain(t, get(t, app, s, "/env/package/list?envType=node"),
			`"code":0`, `"manager":"npm"`, `"managers":[`, `"packages":[`, `"externallyManaged":null`)
		mustContain(t, get(t, app, s, "/env/package/versions?envType=node&packageName=typescript"),
			`"code":0`, `"latest":"5.7.0"`, `"relation":null`)
		mustContain(t, get(t, app, s, "/env/package-task/list?page=1&pageSize=10"), `"code":0`, `"items":[]`)
		mustContain(t, get(t, app, s, "/env/env/profile?envType=node"), `"code":0`, `"packageSupported":`)
	}
	// 环境不支持包管理 → ENV_009；包任务不存在 → ENV_005（复用）；缺 taskId → AUTH_012；
	// npm 源里没有这个包 → ENV_013。
	mustContain(t, get(t, app, ro, "/env/package/list?envType=nginx"), `ENV_009`)
	mustContain(t, get(t, app, ro, "/env/package-task/detail?taskId=999"), `ENV_005`)
	mustContain(t, get(t, app, ro, "/env/package-task/detail"), `AUTH_012`, `"field":"taskId"`)
	mustContain(t, get(t, app, ro, "/env/package/versions?envType=node&packageName=no-such-pkg"),
		`ENV_013`, `"reason":`)

	// 变更类 admin 专属：readonly 越界 AUTH_008。
	for _, p := range []string{"install", "upgrade", "uninstall"} {
		body := `{"envType":"node","manager":"npm","packageName":"npm"}`
		if p == "uninstall" {
			body = `{"envType":"node","manager":"npm","packageNames":["npm"]}`
		}
		mustContain(t, post(t, app, ro, "/env/package/"+p, body), `AUTH_008`)
	}
	// 未登录 → AUTH_001；admin 缺 CSRF 头 → AUTH_003。
	resp, err := http.Get(app.ts.URL + "/env/package/list?envType=node")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	mustContain(t, string(raw), `AUTH_001`)
	mustContain(t, postNoCsrf(t, app, admin, "/env/package/install",
		`{"envType":"node","manager":"npm","packageName":"npm"}`), `AUTH_003`)

	// 参数校验：包名不合法 / 指定版本不合法 → AUTH_012（field 指明）。
	mustContain(t, post(t, app, admin, "/env/package/install",
		`{"envType":"node","manager":"npm","packageName":"--registry=evil.example"}`),
		`AUTH_012`, `"field":"packageName"`)
	mustContain(t, post(t, app, admin, "/env/package/install",
		`{"envType":"node","manager":"npm","packageName":"typescript","version":"-U"}`),
		`AUTH_012`, `"field":"version"`)
	mustContain(t, post(t, app, admin, "/env/package/install",
		`{"envType":"php_fpm","manager":"npm","packageName":"typescript"}`),
		`AUTH_012`, `"field":"manager"`)
	// 合法安装：code=0 + taskId + action（按实况判定 install）；升级未装包 → ENV_012。
	mustContain(t, post(t, app, admin, "/env/package/install",
		`{"envType":"node","manager":"npm","packageName":"npm"}`), `"code":0`, `"taskId":`, `"action":"install"`)
	mustContain(t, post(t, app, admin, "/env/package/upgrade",
		`{"envType":"node","manager":"npm","packageName":"typescript"}`), `ENV_012`, `"packageName":"typescript"`)
	// 请求体不是 JSON → AUTH_012。
	mustContain(t, post(t, app, admin, "/env/package/install", `not-json`), `AUTH_012`)
}
