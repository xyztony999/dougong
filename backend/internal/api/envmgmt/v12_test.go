package envmgmt

// v1.12 包管理增强与配置历史 API 全栈测试：新 5 接口路由/权限边界、CSV 导出
// 流响应头、批量参数与服务端校验、配置历史保存→清单→内容闭环与 AUTH_008。

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/envpack"
	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	envsvc "github.com/dougong/dougong/backend/internal/service/envmgmt"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
)

func newV12TestApp(t *testing.T) *testApp {
	t.Helper()
	return newTestAppWith(t, func(db *sql.DB) *envsvc.Service {
		run := func(_ context.Context, _ map[string]string, name string, args []string) (string, error) {
			joined := name + " " + strings.Join(args, " ")
			switch {
			case name == "dpkg-query" && (args[len(args)-1] == "nodejs" || args[len(args)-1] == "nginx"):
				return "install ok installed 1.0\n", nil
			case name == "dpkg-query" && len(args) > 2 && strings.HasPrefix(args[len(args)-1], "php"):
				return "install ok installed 8.3.6\n", nil
			case name == "dpkg-query":
				return "dpkg-query: no packages found matching " + args[len(args)-1], errors.New("exit status 1")
			case name == "node":
				return "v22.1.0\n", nil
			case joined == "npm --version":
				return "11.4.2\n", nil
			case joined == "npm ls -g --depth=0 --json":
				return `{"dependencies":{"npm":{"version":"11.4.2"}}}`, nil
			case joined == "npm ls -g --all --json":
				return `{"dependencies":{"npm":{"version":"11.4.2","dependencies":{"dep-a":{"version":"1.0.0"}}}}}`, nil
			case joined == "npm outdated -g --json":
				return `{"npm":{"current":"11.4.2","latest":"11.5.0"}}`, errors.New("exit status 1")
			case strings.HasPrefix(joined, "npm install -g ") || strings.HasPrefix(joined, "npm uninstall -g "):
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
		files := map[string]string{
			"/etc/nginx/nginx.conf": "user www-data;\nworker_processes auto;\nevents {\n    worker_connections 768;\n}\nhttp {\n    gzip off;\n}\n",
		}
		cfs := &envsvc.ConfigFS{
			Exists: func(p string) bool { _, ok := files[p]; return ok },
			ReadFile: func(p string) ([]byte, error) {
				if c, ok := files[p]; ok {
					return []byte(c), nil
				}
				return nil, fs.ErrNotExist
			},
			WriteFile: func(p string, b []byte, _ fs.FileMode) error {
				files[p] = string(b)
				return nil
			},
			Glob:     func(string) ([]string, error) { return nil, nil },
			LookPath: func(n string) (string, error) { return "/usr/sbin/" + n, nil },
			Run:      func(context.Context, string, []string) (string, error) { return "ok", nil },
		}
		vio := &envpack.VendorIO{}
		return envsvc.New(envpack.NewGatewayWithVendorIO(probe, run, vio),
			sysd.NewGateway(0), storeenv.New(db), envsvc.Options{ConfigFS: cfs})
	})
}

func getRaw(t *testing.T, app *testApp, s session, path string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest("GET", app.ts.URL+path, nil)
	req.Header.Set("Cookie", "dg_session="+s.cookie)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp, string(raw)
}

func TestV12PackageEnhancementsAPI(t *testing.T) {
	app := newV12TestApp(t)
	admin := loginSession(t, app, "admin")
	ro := createReadonly(t, app, admin)

	// 更新检测两角色可看（npm outdated 退出码非 0 但 JSON 可解析容忍）。
	for _, s := range []session{admin, ro} {
		out := get(t, app, s, "/env/package/upgrade-check?envType=node&manager=npm")
		mustContain(t, out, `"code":0`, `"indexBased":false`, `"packageName":"npm"`,
			`"upgradeAvailable":true`, `"latest":"11.5.0"`, `"checkedAt":`)
	}
	// 依赖树两角色可看。
	for _, s := range []session{admin, ro} {
		out := get(t, app, s, "/env/package/tree?envType=node&manager=npm&packageName=npm")
		mustContain(t, out, `"code":0`, `"root":{"name":"npm"`, `"truncated":false`, `"dependencies":[`)
	}
	// 依赖树缺少/非法 packageName → AUTH_012 field=packageName。
	mustContain(t, get(t, app, admin, "/env/package/tree?envType=node&manager=npm&packageName=bad%20name"),
		`AUTH_012`, `"field":"packageName"`)
	// 导出：readonly 越界 AUTH_008；admin 返回 CSV 流（不套包络）+ 下载头。
	_, roOut := getRaw(t, app, ro, "/env/package/export?envType=node&manager=npm")
	mustContain(t, roOut, `AUTH_008`)
	resp, body := getRaw(t, app, admin, "/env/package/export?envType=node&manager=npm")
	if resp.StatusCode != 200 {
		t.Fatalf("export status = %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Fatalf("export content-type = %q", ct)
	}
	if cd := resp.Header.Get("Content-Disposition"); !strings.Contains(cd, "attachment; filename=\"dougong-packages-node-npm-") {
		t.Fatalf("export disposition = %q", cd)
	}
	if !strings.HasPrefix(body, "envType,manager,packageName,version\n") ||
		!strings.Contains(body, "node,npm,npm,11.4.2") {
		t.Fatalf("export body = %q", body)
	}

	// 批量安装请求形态（node+npm）：单任务数组；与 packageName 互斥；禁带 version。
	mustContain(t, post(t, app, admin, "/env/package/install",
		`{"envType":"node","manager":"npm","packageNames":["npm"]}`),
		`"code":0`, `"taskId":`, `"action":"install"`)
	mustContain(t, post(t, app, admin, "/env/package/install",
		`{"envType":"node","manager":"npm","packageName":"npm","packageNames":["npm"]}`),
		`AUTH_012`, `"field":"packageNames"`)
	mustContain(t, post(t, app, admin, "/env/package/install",
		`{"envType":"node","manager":"npm","packageNames":["npm"],"version":"11.4.2"}`),
		`AUTH_012`, `"field":"version"`)
	mustContain(t, post(t, app, admin, "/env/package/install",
		`{"envType":"node","manager":"npm","packageNames":[]}`),
		`AUTH_012`, `"field":"packageNames"`)
	mustContain(t, post(t, app, ro, "/env/package/install",
		`{"envType":"node","manager":"npm","packageNames":["npm"]}`), `AUTH_008`)
	mustContain(t, post(t, app, admin, "/env/package/upgrade",
		`{"envType":"node","manager":"npm","packageNames":["npm"],"version":"11.5.0"}`),
		`AUTH_012`, `"field":"version"`)
}

func TestV12ConfigHistoryAPI(t *testing.T) {
	app := newV12TestApp(t)
	admin := loginSession(t, app, "admin")
	ro := createReadonly(t, app, admin)

	saved := post(t, app, admin, "/env/env/save-config-file",
		`{"envType":"nginx","fileId":"main","content":"user www-data;\nworker_processes 3;\n"}`)
	mustContain(t, saved, `"code":0`, `"historyRecorded":true`)

	// 清单两角色可看（元数据，不含 content）。
	for _, s := range []session{admin, ro} {
		out := get(t, app, s, "/env/config-history/list?envType=nginx&fileId=main")
		mustContain(t, out, `"code":0`, `"total":1`, `"source":"config_file"`, `"savedBy":"admin"`, `"sha256":"`)
		if strings.Contains(out, `"content":`) {
			t.Fatalf("history list must not include content: %s", out)
		}
	}
	out := get(t, app, admin, "/env/config-history/list?envType=nginx&fileId=main")
	var env struct {
		Data struct {
			Items []struct {
				ID int64 `json:"id"`
			} `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil || len(env.Data.Items) != 1 {
		t.Fatalf("decode list: %v %s", err, out)
	}
	idStr := strings.TrimSpace(jsonNumber(env.Data.Items[0].ID))
	content := get(t, app, ro, "/env/config-history/content?envType=nginx&fileId=main&historyId="+idStr)
	mustContain(t, content, `"code":0`, `"historyId":`+idStr, `"content":"user www-data;\nworker_processes 3;\n"`)

	// 缺 historyId → AUTH_012；不存在 → ENV_019；未知 fileId → ENV_007。
	mustContain(t, get(t, app, admin, "/env/config-history/content?envType=nginx&fileId=main"),
		`AUTH_012`, `"field":"historyId"`)
	mustContain(t, get(t, app, admin, "/env/config-history/content?envType=nginx&fileId=main&historyId=9999"),
		`ENV_019`, `"historyId":9999`)
	mustContain(t, get(t, app, admin, "/env/config-history/list?envType=nginx&fileId=nope"), `ENV_007`)
	// 保存账号：readonly 越界 AUTH_008（权限键 env.manage）。
	mustContain(t, post(t, app, ro, "/env/env/save-config-file",
		`{"envType":"nginx","fileId":"main","content":"worker_processes 1;\n"}`), `AUTH_008`)
}

func jsonNumber(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
