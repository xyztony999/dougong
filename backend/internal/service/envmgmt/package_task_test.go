package envmgmt

// v1.9 包与扩展管理服务层测试·任务与版本：安装校验与 action 判定、worker 命令
// 形态（各通道安装/升级/指定版本/卸载/代装）、批量卸载语义、双层互斥、重启
// 恢复、可用版本列表与新旧关系、profile.packageSupported。worker 为异步
// goroutine：调用前记下命令游标，轮询终态后只断言 worker 发起的命令。

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/envpack"
	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
)

var pkgAdmin = &authsvc.Identity{Username: "admin"}

func waitPackageTask(t *testing.T, s *Service, id int64) storeenv.PackageTask {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		task, err := s.store.PackageTask().GetByID(context.Background(), id)
		if err == nil && task.Status != storeenv.TaskPending && task.Status != storeenv.TaskRunning {
			return task
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("包任务 %d 未在限时内进入终态", id)
	return storeenv.PackageTask{}
}

// isProbeCmd 请求侧的探测/已装判定命令（不计入 worker 命令序列）。
func isProbeCmd(c string) bool {
	if strings.HasPrefix(c, dpkgInstalledCmd) {
		return true
	}
	switch c {
	case "node --version", "npm --version", "bun --version", "pnpm --version", pipVersionProbe,
		npmListCmd, pipListCmd, bunListCmd, pnpmListCmd:
		return true
	}
	return false
}

// workerCalls 自 mark 起由 worker 发起的命令序列。
func workerCalls(r *recRun, mark int) []string {
	calls, _ := r.snapshot()
	var out []string
	for _, c := range calls[mark:] {
		if !isProbeCmd(c) {
			out = append(out, c)
		}
	}
	return out
}

type auditRow struct {
	action, objectType, objectID, detail string
}

// errText 解引用任务失败原因（断言信息用）。
func errText(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

func auditRows(t *testing.T, db *sql.DB) []auditRow {
	t.Helper()
	rows, err := db.Query(`SELECT action, object_type, object_id, COALESCE(detail, '') FROM audit_log ORDER BY id`)
	if err != nil {
		t.Fatalf("query audit: %v", err)
	}
	defer rows.Close()
	var out []auditRow
	for rows.Next() {
		var r auditRow
		if err := rows.Scan(&r.action, &r.objectType, &r.objectID, &r.detail); err != nil {
			t.Fatalf("scan audit: %v", err)
		}
		out = append(out, r)
	}
	return out
}

func detailOf(t *testing.T, raw string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatalf("audit detail %q: %v", raw, err)
	}
	return m
}

// ---- 安装：校验、action 判定、台账与审计 ----

func TestPackageInstallValidationAndTaskRow(t *testing.T) {
	ctx := context.Background()
	r := &recRun{resp: baseResp()}
	s, db := newPkgService(t, r, []string{"npm"}, nil)

	// 包名不合法（argv 选项注入形态）→ AUTH_012 field=packageName，不建任务。
	_, err := s.PackageInstall(ctx, pkgAdmin, storeenv.EnvNode, "npm", "--registry=evil.example", "")
	if f := fieldOf(wantCode(t, err, "AUTH_012")); f != "packageName" {
		t.Fatalf("field = %q", f)
	}
	// 版本串不合法 → AUTH_012 field=version。
	_, err = s.PackageInstall(ctx, pkgAdmin, storeenv.EnvNode, "npm", "typescript", "-U")
	if f := fieldOf(wantCode(t, err, "AUTH_012")); f != "version" {
		t.Fatalf("field = %q", f)
	}
	if n, _, _ := s.store.PackageTask().List(ctx, "", "", "", 10, 0); len(n) != 0 {
		t.Fatalf("校验失败不应建任务，实际 %d 条", len(n))
	}

	// 未装 + 指定版本：action=install；目标版本落台账；发起审计 detail 含 version。
	r.set(npmListCmd, recResp{out: `{"dependencies":{"npm":{"version":"11.4.2"}}}`})
	r.set("npm install -g typescript@5.6.3 --no-audit --no-fund", recResp{})
	out, err := s.PackageInstall(ctx, pkgAdmin, storeenv.EnvNode, "npm", "typescript", "5.6.3")
	if err != nil {
		t.Fatalf("install: %v", err)
	}
	if out.Action != storeenv.ActionInstall {
		t.Fatalf("action = %s, want install", out.Action)
	}
	task := waitPackageTask(t, s, out.TaskID)
	if task.Status != storeenv.TaskSucceeded || task.Version != "5.6.3" ||
		strings.Join(task.PackageNames, ",") != "typescript" || task.Manager != "npm" ||
		task.RequestedBy != "admin" || task.StartedAt == nil || task.FinishedAt == nil {
		t.Fatalf("task = %+v", task)
	}
	if !strings.Contains(task.OutputTail, "[version] 5.6.3") {
		t.Fatalf("输出环应含 [version] 注记：%q", task.OutputTail)
	}
	// 详情读回：version、输出尾部；清单项形状同。
	d, err := s.PackageTaskDetail(ctx, out.TaskID)
	if err != nil || d.Version == nil || *d.Version != "5.6.3" || d.OutputTail == "" ||
		strings.Join(d.PackageNames, ",") != "typescript" || d.Manager != "npm" {
		t.Fatalf("detail = %+v err=%v", d, err)
	}
	if l, err := s.PackageTaskList(ctx, storeenv.EnvNode, "npm", storeenv.TaskSucceeded, 1, 10); err != nil ||
		l.Total != 1 || len(l.Items) != 1 || l.Items[0].ID != out.TaskID {
		t.Fatalf("list = %+v total=%v err=%v", l, l.Total, err)
	}
	rows := auditRows(t, db)
	if len(rows) != 2 || rows[0].action != AuditActionEnvPackageInstallStarted ||
		rows[1].action != AuditActionEnvPackageTaskFinished || rows[0].objectType != ObjectTypeEnvPackageTask ||
		rows[0].objectID != fmt.Sprintf("%d", out.TaskID) || rows[1].objectID != rows[0].objectID {
		t.Fatalf("audit = %+v", rows)
	}
	detail := detailOf(t, rows[0].detail)
	if detail["version"] != "5.6.3" || detail["manager"] != "npm" || detail["envType"] != "node" {
		t.Fatalf("发起审计 detail = %v", detail)
	}
	if names, _ := detail["packageNames"].([]any); len(names) != 1 || names[0] != "typescript" {
		t.Fatalf("packageNames = %v", detail["packageNames"])
	}
	if fd := detailOf(t, rows[1].detail); fd["action"] != "install" || fd["status"] != "succeeded" {
		t.Fatalf("终态审计 detail = %v", fd)
	}

	// 已装 + 指定版本 = 切换：action=upgrade、审计码 env_package_upgrade_started
	//（切到更旧版本同样记 upgrade，不扩枚举）。
	r.set(npmListCmd, recResp{out: `{"dependencies":{"pm2":{"version":"5.4.2"}}}`})
	r.set("npm install -g pm2@5.4.0 --no-audit --no-fund", recResp{})
	out, err = s.PackageInstall(ctx, pkgAdmin, storeenv.EnvNode, "npm", "pm2", "5.4.0")
	if err != nil {
		t.Fatalf("switch: %v", err)
	}
	if out.Action != storeenv.ActionUpgrade {
		t.Fatalf("action = %s, want upgrade（已装切换）", out.Action)
	}
	waitPackageTask(t, s, out.TaskID)
	rows = auditRows(t, db)
	if rows[len(rows)-2].action != AuditActionEnvPackageUpgradeStarted {
		t.Fatalf("切换版本的发起审计 = %s", rows[len(rows)-2].action)
	}
	// 已装不带版本：重装语义，action 仍为 install，台账 version 为空（响应 null）。
	r.set("npm install -g pm2 --no-audit --no-fund", recResp{})
	out, err = s.PackageInstall(ctx, pkgAdmin, storeenv.EnvNode, "npm", "pm2", "")
	if err != nil || out.Action != storeenv.ActionInstall {
		t.Fatalf("重装 action = %s err=%v", out.Action, err)
	}
	if d, _ := s.PackageTaskDetail(ctx, waitPackageTask(t, s, out.TaskID).ID); d.Version != nil {
		t.Fatalf("未指定版本应为 null，实际 %q", *d.Version)
	}
	// 任务筛选值非法 → AUTH_012。
	_, err = s.PackageTaskList(ctx, storeenv.EnvNode, "yarn", "", 1, 10)
	if f := fieldOf(wantCode(t, err, "AUTH_012")); f != "manager" {
		t.Fatalf("field = %q", f)
	}
	_, err = s.PackageTaskList(ctx, storeenv.EnvNode, "", "paused", 1, 10)
	if f := fieldOf(wantCode(t, err, "AUTH_012")); f != "status" {
		t.Fatalf("field = %q", f)
	}
	_, err = s.PackageTaskList(ctx, "nope", "", "", 1, 10)
	wantCode(t, err, "ENV_002")
	_, err = s.PackageTaskDetail(ctx, 999999)
	wantCode(t, err, "ENV_005")
}

// ---- worker 命令形态（各通道安装/升级/指定版本/卸载/代装）----

func TestPackageWorkerCommands(t *testing.T) {
	ctx := context.Background()
	installed := func(v string) recResp { return recResp{out: "install ok installed " + v + "\n"} }
	for _, tc := range []struct {
		name      string
		bins      []string
		resp      map[string]recResp
		protected bool // PEP 668 标记存在
		call      func(s *Service) (*TaskCreatedData, error)
		wantCmds  []string
		wantTail  []string // 输出环应含的注记
	}{
		{
			name: "distro 安装先刷新索引",
			resp: map[string]recResp{
				"apt-get update": {}, aptInstallPrefix + " php-redis": {out: "ok installed"},
			},
			call: func(s *Service) (*TaskCreatedData, error) {
				return s.PackageInstall(ctx, pkgAdmin, storeenv.EnvPHPFPM, "", "php-redis", "")
			},
			wantCmds: []string{"apt-get update", aptInstallPrefix + " php-redis"},
		},
		{
			name: "distro 指定版本（pkg=ver）",
			resp: map[string]recResp{
				"apt-get update": {}, aptInstallPrefix + " php8.3-redis=6.1.0": {},
			},
			call: func(s *Service) (*TaskCreatedData, error) {
				return s.PackageInstall(ctx, pkgAdmin, storeenv.EnvPHPFPM, "", "php8.3-redis", "6.1.0")
			},
			wantCmds: []string{"apt-get update", aptInstallPrefix + " php8.3-redis=6.1.0"},
			wantTail: []string{"[version] 6.1.0"},
		},
		{
			name: "distro 升级=仅升级已装包",
			resp: map[string]recResp{
				"apt-get update":                  {},
				aptOnlyUpgradeCmd + "php8.3-curl": {},
				dpkgInstalledCmd + "php8.3-curl":  installed("8.3.6-1"),
			},
			call: func(s *Service) (*TaskCreatedData, error) {
				return s.PackageUpgrade(ctx, pkgAdmin, storeenv.EnvPHPFPM, "", "php8.3-curl")
			},
			wantCmds: []string{"apt-get update", aptOnlyUpgradeCmd + "php8.3-curl"},
		},
		{
			name: "distro 卸载不刷新索引",
			resp: map[string]recResp{
				dpkgInstalledCmd + "php8.3-curl": installed("8.3.6-1"),
				"apt-get remove -y php8.3-curl":  {},
			},
			call: func(s *Service) (*TaskCreatedData, error) {
				return s.PackageUninstall(ctx, pkgAdmin, storeenv.EnvPHPFPM, "", []string{"php8.3-curl"})
			},
			wantCmds: []string{"apt-get remove -y php8.3-curl"},
			wantTail: []string{"[pkg php8.3-curl]"},
		},
		{
			name: "pip 受保护系统自动附加 --break-system-packages 并注记", bins: []string{"python3"}, protected: true,
			resp: map[string]recResp{
				"python3 -m pip install flask==2.3.0 --break-system-packages": {},
			},
			call: func(s *Service) (*TaskCreatedData, error) {
				return s.PackageInstall(ctx, pkgAdmin, storeenv.EnvPython, "", "flask", "2.3.0")
			},
			wantCmds: []string{pipStdlibCmd, "python3 -m pip install flask==2.3.0 --break-system-packages"},
			wantTail: []string{"[note] 该系统的 Python 受发行版保护，面板以系统级方式安装", "[version] 2.3.0"},
		},
		{
			name: "pip 升级 -U（未受保护不附加）", bins: []string{"python3"},
			resp: map[string]recResp{
				pipListCmd:                        {out: `[{"name":"Flask","version":"2.3.0"}]`},
				"python3 -m pip install -U Flask": {},
			},
			call: func(s *Service) (*TaskCreatedData, error) {
				return s.PackageUpgrade(ctx, pkgAdmin, storeenv.EnvPython, "", "Flask")
			},
			wantCmds: []string{pipStdlibCmd, "python3 -m pip install -U Flask"},
			wantTail: []string{"[upgrade]"},
		},
		{
			name: "npm 安装", bins: []string{"npm"},
			resp: map[string]recResp{
				"npm install -g typescript --no-audit --no-fund": {},
			},
			call: func(s *Service) (*TaskCreatedData, error) {
				return s.PackageInstall(ctx, pkgAdmin, storeenv.EnvNode, "npm", "typescript", "")
			},
			wantCmds: []string{"npm install -g typescript --no-audit --no-fund"},
		},
		{
			name: "bun 代装后告知全局命令目录（不改 shell 配置、不执行 pnpm setup）", bins: []string{"npm"},
			resp: map[string]recResp{
				"npm install -g bun --no-audit --no-fund": {out: "added 1 package"},
			},
			call: func(s *Service) (*TaskCreatedData, error) {
				return s.PackageInstall(ctx, pkgAdmin, storeenv.EnvNode, "npm", "bun", "")
			},
			wantCmds: []string{"npm install -g bun --no-audit --no-fund"},
			wantTail: []string{"[note] 全局命令目录：/root/.bun/bin"},
		},
		{
			name: "pnpm 安装注入 PNPM_HOME 与 PATH", bins: []string{"pnpm"},
			resp: map[string]recResp{
				"pnpm add -g is-odd@3.0.1": {},
			},
			call: func(s *Service) (*TaskCreatedData, error) {
				return s.PackageInstall(ctx, pkgAdmin, storeenv.EnvNode, "pnpm", "is-odd", "3.0.1")
			},
			wantCmds: []string{"pnpm add -g is-odd@3.0.1"},
			wantTail: []string{"[version] 3.0.1"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &recRun{resp: baseResp()}
			for k, v := range tc.resp {
				r.set(k, v)
			}
			if tc.protected {
				r.set(pipStdlibCmd, recResp{out: "/usr/lib/python3.12\n"})
			}
			// HOME=/root、无 PNPM_HOME：pnpm 默认目录 = /root/.local/share/pnpm。
			vio := &envpack.VendorIO{
				ReadFile: func(p string) ([]byte, error) {
					if tc.protected && strings.HasSuffix(p, "/EXTERNALLY-MANAGED") {
						return []byte("[externally-managed]"), nil
					}
					return nil, errors.New("no marker")
				},
				Getenv: func(k string) string {
					switch k {
					case "HOME":
						return "/root"
					case "PATH":
						return "/usr/bin:/bin"
					}
					return ""
				},
			}
			s, _ := newPkgService(t, r, tc.bins, vio)
			calls, _ := r.snapshot()
			mark := len(calls)
			out, err := tc.call(s)
			if err != nil {
				t.Fatalf("call: %v", err)
			}
			task := waitPackageTask(t, s, out.TaskID)
			if task.Status != storeenv.TaskSucceeded {
				t.Fatalf("status=%s err=%s tail=%s", task.Status, errText(task.Error), task.OutputTail)
			}
			got := workerCalls(r, mark)
			if strings.Join(got, "\n") != strings.Join(tc.wantCmds, "\n") {
				t.Fatalf("worker 命令序列 =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tc.wantCmds, "\n"))
			}
			for _, c := range got {
				if c == "pnpm setup" || strings.HasPrefix(c, "pnpm setup ") {
					t.Fatal("不应执行 pnpm setup（联网下载独立可执行包并改写 shell 配置）")
				}
			}
			for _, w := range tc.wantTail {
				if !strings.Contains(task.OutputTail, w) {
					t.Fatalf("输出环缺注记 %q：%s", w, task.OutputTail)
				}
			}
			if strings.HasPrefix(tc.wantCmds[len(tc.wantCmds)-1], "pnpm ") {
				_, envs := r.snapshot()
				if e := envs[len(envs)-1]; e["PNPM_HOME"] != "/root/.local/share/pnpm" ||
					!strings.HasPrefix(e["PATH"], "/root/.local/share/pnpm/bin:") {
					t.Fatalf("pnpm 环境注入 = %v", e)
				}
			}
		})
	}
}

// ---- 升级/卸载：已装前置、基础包拒绝、批量上限 ----

func TestPackageUpgradeUninstallRules(t *testing.T) {
	ctx := context.Background()
	r := &recRun{resp: baseResp()}
	r.set(npmListCmd, recResp{out: `{"dependencies":{"npm":{"version":"11.4.2"},"pm2":{"version":"5.4.2"}}}`})
	s, _ := newPkgService(t, r, []string{"npm"}, nil)

	// 升级/卸载未装包 → ENV_012 data.packageName。
	_, err := s.PackageUpgrade(ctx, pkgAdmin, storeenv.EnvNode, "npm", "typescript")
	if d := dataOf(wantCode(t, err, "ENV_012")); d["packageName"] != "typescript" {
		t.Fatalf("data = %v", d)
	}
	_, err = s.PackageUninstall(ctx, pkgAdmin, storeenv.EnvNode, "npm", []string{"typescript"})
	if d := dataOf(wantCode(t, err, "ENV_012")); d["packageName"] != "typescript" {
		t.Fatalf("data = %v", d)
	}
	// 批量卸载任一未装 → 整体拒绝，指明首个未装包。
	_, err = s.PackageUninstall(ctx, pkgAdmin, storeenv.EnvNode, "npm", []string{"pm2", "typescript"})
	if d := dataOf(wantCode(t, err, "ENV_012")); d["packageName"] != "typescript" {
		t.Fatalf("data = %v", d)
	}
	// 数量超限 / 为空 → AUTH_012 field=packageNames。
	many := make([]string, PkgBatchUninstallMax+1)
	for i := range many {
		many[i] = "npm"
	}
	for _, names := range [][]string{nil, many} {
		_, err = s.PackageUninstall(ctx, pkgAdmin, storeenv.EnvNode, "npm", names)
		if f := fieldOf(wantCode(t, err, "AUTH_012")); f != "packageNames" {
			t.Fatalf("field = %q", f)
		}
	}
	// 包名不合法：AUTH_012 field=packageName，message 指明不合法项。
	_, err = s.PackageUninstall(ctx, pkgAdmin, storeenv.EnvNode, "npm", []string{"npm", "-U"})
	vd, _ := wantCode(t, err, "AUTH_012").Data().(errcode.ValidationData)
	if len(vd.Fields) != 1 || vd.Fields[0].Field != "packageName" ||
		!strings.Contains(vd.Fields[0].Message, "-U") {
		t.Fatalf("fields = %+v", vd.Fields)
	}
	_, err = s.PackageUpgrade(ctx, pkgAdmin, storeenv.EnvNode, "npm", "TypeScript")
	if f := fieldOf(wantCode(t, err, "AUTH_012")); f != "packageName" {
		t.Fatalf("field = %q", f)
	}
	// distro 通道基础包卸载 → 服务端拒绝（基础包不在清单里，移除 PHP 运行时走环境卸载）。
	for _, base := range []string{"php8.3-common", "php-fpm", "php8.3-fpm"} {
		r.set(dpkgInstalledCmd+base, recResp{out: "install ok installed 8.3.6\n"})
		_, err = s.PackageUninstall(ctx, pkgAdmin, storeenv.EnvPHPFPM, "", []string{base})
		vd, _ = wantCode(t, err, "AUTH_012").Data().(errcode.ValidationData)
		if len(vd.Fields) != 1 || vd.Fields[0].Field != "packageName" ||
			!strings.Contains(vd.Fields[0].Message, "PHP 运行时基础包") {
			t.Fatalf("%s 拒绝 fields = %+v", base, vd.Fields)
		}
	}
	if n, _, _ := s.store.PackageTask().List(ctx, "", "", "", 10, 0); len(n) != 0 {
		t.Fatalf("校验失败不应建任务，实际 %d 条", len(n))
	}
}

// ---- 批量卸载：逐包串行、[pkg] 注记、任一失败任务 failed 不回滚 ----

func TestPackageUninstallBatchSemantics(t *testing.T) {
	ctx := context.Background()
	r := &recRun{resp: baseResp()}
	r.set(pipListCmd, recResp{out: `[{"name":"Flask","version":"3.0.0"},{"name":"requests","version":"2.32.0"}]`})
	r.set("python3 -m pip uninstall -y flask", recResp{out: "Successfully uninstalled Flask-3.0.0"})
	r.set("python3 -m pip uninstall -y requests", recResp{out: "ERROR: boom", err: &svcExit{1}})
	s, db := newPkgService(t, r, []string{"python3"}, nil)

	out, err := s.PackageUninstall(ctx, pkgAdmin, storeenv.EnvPython, "", []string{"flask", "requests"})
	if err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	task := waitPackageTask(t, s, out.TaskID)
	// 任一包失败 → 任务 failed（error 写明失败包名），已成功卸载不回滚如实呈现。
	if task.Status != storeenv.TaskFailed || task.Error == nil ||
		!strings.Contains(*task.Error, "卸载 requests 失败") {
		t.Fatalf("task = %s err=%v", task.Status, task.Error)
	}
	if !strings.Contains(task.OutputTail, "[pkg flask]") || !strings.Contains(task.OutputTail, "[pkg requests]") ||
		!strings.Contains(task.OutputTail, "Successfully uninstalled Flask-3.0.0") {
		t.Fatalf("输出环应逐包 [pkg] 注记并保留已成功包的输出：%s", task.OutputTail)
	}
	// 审计：一次发起 + 一次终态（不逐包记）；发起 detail 含包名数组、不含 version。
	rows := auditRows(t, db)
	if len(rows) != 2 || rows[0].action != AuditActionEnvPackageUninstallStarted ||
		rows[1].action != AuditActionEnvPackageTaskFinished {
		t.Fatalf("audit = %+v", rows)
	}
	detail := detailOf(t, rows[0].detail)
	if names, _ := detail["packageNames"].([]any); len(names) != 2 || names[0] != "flask" {
		t.Fatalf("批量卸载审计应含包名数组：%v", detail["packageNames"])
	}
	if _, has := detail["version"]; has {
		t.Fatalf("未指定版本时发起审计不应含 version：%v", detail)
	}
	if fd := detailOf(t, rows[1].detail); fd["status"] != "failed" || fd["error"] == nil {
		t.Fatalf("失败终态审计应含 status/error：%v", fd)
	}
}

// 第二个包失败时后续包不再处理，并在 error 中如实说明。

func TestPackageUninstallStopsAtFirstFailure(t *testing.T) {
	ctx := context.Background()
	r := &recRun{resp: baseResp()}
	r.set(pipListCmd, recResp{out: `[{"name":"a","version":"1"},{"name":"b","version":"1"},{"name":"c","version":"1"}]`})
	r.set("python3 -m pip uninstall -y a", recResp{})
	r.set("python3 -m pip uninstall -y b", recResp{err: &svcExit{1}})
	s, _ := newPkgService(t, r, []string{"python3"}, nil)
	out, err := s.PackageUninstall(ctx, pkgAdmin, storeenv.EnvPython, "", []string{"a", "b", "c"})
	if err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	task := waitPackageTask(t, s, out.TaskID)
	if task.Status != storeenv.TaskFailed || task.Error == nil || !strings.Contains(*task.Error, "其余 1 个包未处理") {
		t.Fatalf("task = %s err=%v", task.Status, task.Error)
	}
	calls, _ := r.snapshot()
	for _, c := range calls {
		if c == "python3 -m pip uninstall -y c" {
			t.Fatal("首个失败包之后的包不应继续卸载")
		}
	}
}

// ---- 双层互斥（I-13 包级 / I-14 与环境级双向）----

func TestPackageTaskMutex(t *testing.T) {
	ctx := context.Background()
	r := &recRun{resp: baseResp()}
	r.set(npmListCmd, recResp{out: `{"dependencies":{"npm":{"version":"11.4.2"}}}`})
	s, _ := newPkgService(t, r, []string{"npm", "bun", "python3"}, nil)

	pending, err := s.store.PackageTask().Create(ctx, storeenv.PackageTask{
		EnvType: storeenv.EnvNode, Manager: storeenv.ManagerNpm, Action: storeenv.ActionInstall,
		PackageNames: []string{"typescript"}, RequestedBy: "admin"})
	if err != nil {
		t.Fatalf("create pending: %v", err)
	}
	// 同环境同管理器在途 → ENV_011 data.taskId。
	_, err = s.PackageUpgrade(ctx, pkgAdmin, storeenv.EnvNode, "npm", "npm")
	if d := dataOf(wantCode(t, err, "ENV_011")); d["taskId"] != pending {
		t.Fatalf("data = %v", d)
	}
	// 包任务在途 → 创建环境任务被拒 ENV_003 taskScope=package。
	_, err = s.Install(ctx, pkgAdmin, storeenv.EnvNode, "")
	if d := dataOf(wantCode(t, err, "ENV_003")); d["taskId"] != pending || d["taskScope"] != "package" {
		t.Fatalf("data = %v", d)
	}
	// 环境级任务在途 → 创建包任务被拒 ENV_003 taskScope=env。
	envTask, _ := s.store.Task().Create(ctx, storeenv.Task{
		EnvType: storeenv.EnvNode, Action: storeenv.ActionInstall, RequestedBy: "admin"})
	_, err = s.PackageInstall(ctx, pkgAdmin, storeenv.EnvNode, "bun", "is-odd", "")
	if d := dataOf(wantCode(t, err, "ENV_003")); d["taskId"] != envTask || d["taskScope"] != "env" {
		t.Fatalf("data = %v", d)
	}
	// 他环境不受影响。
	r.set(pipListCmd, recResp{out: `[{"name":"flask","version":"3.0.0"}]`})
	if _, err := s.PackageUpgrade(ctx, pkgAdmin, storeenv.EnvPython, "", "flask"); err != nil {
		t.Fatalf("他环境不应受互斥影响：%v", err)
	}
	// 两表任务终态后互斥释放：环境任务可创建。
	if err := s.store.PackageTask().Finish(ctx, pending, storeenv.TaskFailed, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.store.Task().Finish(ctx, envTask, storeenv.TaskFailed, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if out, err := s.Install(ctx, pkgAdmin, storeenv.EnvNode, ""); err != nil || out.TaskID == 0 {
		t.Fatalf("互斥释放后应可创建环境任务：out=%+v err=%v", out, err)
	}
}

// 不同管理器可并行（npm 与 bun 全局目录不同）：同环境另一管理器的包任务不被 ENV_011 拒绝。

func TestPackageTaskMutexPerManager(t *testing.T) {
	ctx := context.Background()
	r := &recRun{resp: baseResp()}
	r.set(bunListCmd, recResp{out: "/root/.bun/install/global node_modules (1 installed)\n is-odd@3.0.1\n"})
	r.set("bun add -g is-odd@3.0.0", recResp{})
	s, _ := newPkgService(t, r, []string{"npm", "bun"}, nil)
	if _, err := s.store.PackageTask().Create(ctx, storeenv.PackageTask{
		EnvType: storeenv.EnvNode, Manager: storeenv.ManagerNpm, Action: storeenv.ActionInstall,
		PackageNames: []string{"typescript"}, RequestedBy: "admin"}); err != nil {
		t.Fatal(err)
	}
	// 已装 3.0.1 + 指定 3.0.0 = 切换到更旧版本（action=upgrade）。
	out, err := s.PackageInstall(ctx, pkgAdmin, storeenv.EnvNode, "bun", "is-odd", "3.0.0")
	if err != nil {
		t.Fatalf("不同管理器应可并行：%v", err)
	}
	task := waitPackageTask(t, s, out.TaskID)
	if task.Status != storeenv.TaskSucceeded || task.Action != storeenv.ActionUpgrade {
		t.Fatalf("task = %s/%s err=%v", task.Action, task.Status, task.Error)
	}
}

// ---- 重启恢复：两表的 running 与遗留 pending 一并终态化 ----

func TestRecoverInFlightCoversPackageTasks(t *testing.T) {
	ctx := context.Background()
	r := &recRun{resp: baseResp()}
	s, _ := newPkgService(t, r, []string{"npm"}, nil)
	e1, _ := s.store.Task().Create(ctx, storeenv.Task{EnvType: storeenv.EnvNginx, Action: storeenv.ActionInstall, RequestedBy: "admin"})
	p1, _ := s.store.PackageTask().Create(ctx, storeenv.PackageTask{
		EnvType: storeenv.EnvNode, Manager: storeenv.ManagerNpm, Action: storeenv.ActionInstall,
		PackageNames: []string{"typescript"}, RequestedBy: "admin"})
	p2, _ := s.store.PackageTask().Create(ctx, storeenv.PackageTask{
		EnvType: storeenv.EnvPHPFPM, Manager: storeenv.ManagerDistro, Action: storeenv.ActionUninstall,
		PackageNames: []string{"php8.3-curl"}, RequestedBy: "admin"})
	_ = s.store.PackageTask().MarkRunning(ctx, p1)

	s.RecoverInFlight(ctx)
	g, _ := s.store.Task().GetByID(ctx, e1)
	if g.Status != storeenv.TaskFailed || g.Error == nil || *g.Error != "面板重启中断" {
		t.Fatalf("遗留 pending 环境任务 = %+v, want failed", g)
	}
	for _, id := range []int64{p1, p2} {
		p, _ := s.store.PackageTask().GetByID(ctx, id)
		if p.Status != storeenv.TaskFailed || p.Error == nil || *p.Error != "面板重启中断" || p.FinishedAt == nil {
			t.Fatalf("包任务 %d = %+v, want failed「面板重启中断」", id, p)
		}
	}
	// 恢复后互斥释放（遗留 pending 不再永久占住）。
	if inflight, _ := s.store.PackageTask().InFlight(ctx, storeenv.EnvPHPFPM, storeenv.ManagerDistro); inflight != nil {
		t.Fatalf("恢复后仍有在途包任务：%+v", inflight)
	}
	// 已终态的包任务派发后不执行命令（worker 不续跑恢复后的任务）。
	calls, _ := r.snapshot()
	s.dispatchPackageWorker(p2)
	time.Sleep(50 * time.Millisecond)
	calls, _ = r.snapshot()
	for _, c := range calls {
		if strings.HasPrefix(c, "apt-get remove") {
			t.Fatal("已终态的包任务不应被执行")
		}
	}
}

// ---- 可用版本列表与新旧关系（D-31）----

const registryDocTS = `{"dist-tags":{"latest":"5.7.0","next":"6.0.0-beta.1"},"versions":{
 "1.0.0":{},"5.6.2":{},"5.6.3":{},"5.7.0":{},"6.0.0-beta.1":{}}}`

func TestPackageVersionsNpm(t *testing.T) {
	ctx := context.Background()
	r := &recRun{resp: baseResp()}
	r.set(npmListCmd, recResp{out: `{"dependencies":{"npm":{"version":"11.4.2"},"typescript":{"version":"5.6.3"}}}`})
	var gotURL []string
	vio := &envpack.VendorIO{RegistryGet: func(_ context.Context, url string) ([]byte, error) {
		gotURL = append(gotURL, url)
		return []byte(registryDocTS), nil
	}}
	s, _ := newPkgService(t, r, []string{"npm"}, vio)

	data, err := s.PackageVersions(ctx, storeenv.EnvNode, "npm", "typescript")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	// npm/bun/pnpm 三通道共用 npm 源包元数据（源未配置=官方源）。
	if len(gotURL) != 1 || gotURL[0] != "https://registry.npmjs.org/typescript" {
		t.Fatalf("url = %v", gotURL)
	}
	if data.Current == nil || *data.Current != "5.6.3" || data.Latest == nil || *data.Latest != "5.7.0" {
		t.Fatalf("current=%v latest=%v", data.Current, data.Latest)
	}
	// 稳定版在前、测试版在后（各段内新→旧）；semver 比较（预发布参与）；未装/比较不了为 null。
	if want := "5.7.0:newer, 5.6.3:same, 5.6.2:older, 1.0.0:older, 6.0.0-beta.1:newer"; relationList(data) != want {
		t.Fatalf("versions = %s\nwant        %s", relationList(data), want)
	}
	// prerelease 标记：带预发布段的算测试版（v1.10）。
	for _, v := range data.Versions {
		if want := isNpmPrerelease(v.Version); v.Prerelease != want {
			t.Fatalf("prerelease(%s) = %v, want %v", v.Version, v.Prerelease, want)
		}
	}
	if data.Note != nil {
		t.Fatalf("note = %v, want nil", *data.Note)
	}
	// 未装包：current 与全部 relation 为 null；scoped 包名的 / 转 %2f。
	gotURL = nil
	data, err = s.PackageVersions(ctx, storeenv.EnvNode, "npm", "@scope/pkg")
	if err != nil || data.Manager != "npm" || data.Current != nil || data.Note != nil {
		t.Fatalf("未装包：data=%+v err=%v", data, err)
	}
	if len(gotURL) != 1 || gotURL[0] != "https://registry.npmjs.org/@scope%2fpkg" {
		t.Fatalf("scoped url = %v", gotURL)
	}
	for _, v := range data.Versions {
		if v.Relation != nil {
			t.Fatalf("未装包 relation 应为 null：%+v", v)
		}
	}
	// 源里没有这个包（404）→ ENV_013；其它查询失败 → ENV_013（原因如实区分）。
	notFound := &envpack.VendorIO{RegistryGet: func(context.Context, string) ([]byte, error) {
		return nil, &envpack.HTTPStatusError{Code: 404}
	}}
	s404, _ := newPkgService(t, r, []string{"npm"}, notFound)
	_, err = s404.PackageVersions(ctx, storeenv.EnvNode, "npm", "no-such-package")
	if d := dataOf(wantCode(t, err, "ENV_013")); d["packageName"] != "no-such-package" || d["manager"] != "npm" ||
		!strings.Contains(d["reason"].(string), "npm 源里没有这个包") {
		t.Fatalf("data = %v", d)
	}
	broken := &envpack.VendorIO{RegistryGet: func(context.Context, string) ([]byte, error) {
		return nil, errors.New("connection refused")
	}}
	sBroken, _ := newPkgService(t, r, []string{"npm"}, broken)
	_, err = sBroken.PackageVersions(ctx, storeenv.EnvNode, "npm", "typescript")
	if d := dataOf(wantCode(t, err, "ENV_013")); !strings.Contains(d["reason"].(string), "查询 npm 源失败") {
		t.Fatalf("data = %v", d)
	}
	// 包名不合法 → AUTH_012 field=packageName。
	_, err = s.PackageVersions(ctx, storeenv.EnvNode, "npm", "-x")
	if f := fieldOf(wantCode(t, err, "AUTH_012")); f != "packageName" {
		t.Fatalf("field = %q", f)
	}
}

// 超过 PKG_VERSIONS_MAX 的版本列表：新→旧截取到 100 个并在 note 说明。

func TestPackageVersionsTruncation(t *testing.T) {
	ctx := context.Background()
	r := &recRun{resp: baseResp()}
	var b strings.Builder
	b.WriteString(`{"dist-tags":{"latest":"130.0.0"},"versions":{`)
	for i := 1; i <= 130; i++ {
		if i > 1 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `"%d.0.0":{}`, i)
	}
	b.WriteString(`}}`)
	vio := &envpack.VendorIO{RegistryGet: func(context.Context, string) ([]byte, error) { return []byte(b.String()), nil }}
	s, _ := newPkgService(t, r, []string{"npm"}, vio)
	data, err := s.PackageVersions(ctx, storeenv.EnvNode, "npm", "typescript")
	if err != nil || len(data.Versions) != PkgVersionsMax || data.Versions[0].Version != "130.0.0" ||
		data.Versions[PkgVersionsMax-1].Version != "31.0.0" || data.Note == nil {
		t.Fatalf("len=%d first=%+v last=%+v note=%v err=%v", len(data.Versions), data.Versions[0],
			data.Versions[len(data.Versions)-1], data.Note, err)
	}
}

func TestPackageVersionsPip(t *testing.T) {
	ctx := context.Background()
	r := &recRun{resp: baseResp()}
	r.set(pipListCmd, recResp{out: `[{"name":"Flask","version":"3.0.2"}]`})
	indexCmd := "python3 -m pip index versions Flask --disable-pip-version-check"
	r.set(indexCmd, recResp{out: "flask (3.0.3)\nAvailable versions: 3.0.2, 3.0.0rc1, 2.3.3\n"})
	s, _ := newPkgService(t, r, []string{"python3"}, nil)
	data, err := s.PackageVersions(ctx, storeenv.EnvPython, "", "Flask")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if data.Manager != "pip" || *data.Current != "3.0.2" || *data.Latest != "3.0.3" {
		t.Fatalf("manager=%s current=%v latest=%v", data.Manager, data.Current, data.Latest)
	}
	// pip 按点分数字段简化比较；rc 等后缀比较不了 → null。
	if want := "3.0.3:newer, 3.0.2:same, 3.0.0rc1:null, 2.3.3:older"; relationList(data) != want {
		t.Fatalf("versions = %s\nwant        %s", relationList(data), want)
	}
	// 包在源里不存在与源不可达同一句报错——失败原因如实合写。
	r.set(indexCmd, recResp{out: "ERROR: No matching distribution found for flask", err: &svcExit{1}})
	_, err = s.PackageVersions(ctx, storeenv.EnvPython, "", "Flask")
	if d := dataOf(wantCode(t, err, "ENV_013")); !strings.Contains(d["reason"].(string), "No matching distribution found") ||
		!strings.Contains(d["reason"].(string), "源不可达") {
		t.Fatalf("data = %v", d)
	}
}

// fakeVersionCompare dpkg --compare-versions / rpm --eval vercmp 的简化比较替身
// （去掉 -发行号 后缀后按点分数字段比较）。
func fakeVersionCompare(_ map[string]string, name string, args []string) (string, error, bool) {
	core := func(v string) string { return strings.SplitN(v, "-", 2)[0] }
	if name == "dpkg" && len(args) == 4 && args[0] == "--compare-versions" {
		cmp, _ := comparePipSimple(core(args[1]), core(args[3]))
		holds := map[string]bool{"eq": cmp == 0, "lt": cmp < 0, "gt": cmp > 0}[args[2]]
		if holds {
			return "", nil, true
		}
		return "", &svcExit{1}, true
	}
	if name == "rpm" && len(args) == 2 && args[0] == "--eval" {
		m := regexp.MustCompile(`rpm\.vercmp\('([^']+)','([^']+)'\)`).FindStringSubmatch(args[1])
		if m == nil {
			return "", errors.New("unexpected lua expr: " + args[1]), true
		}
		cmp, _ := comparePipSimple(core(m[1]), core(m[2]))
		return strconv.Itoa(cmp) + "\n", nil, true
	}
	return "", nil, false
}

func relationList(data *PackageVersionsData) string {
	var got []string
	for _, v := range data.Versions {
		rel := "null"
		if v.Relation != nil {
			rel = *v.Relation
		}
		got = append(got, v.Version+":"+rel)
	}
	return strings.Join(got, ", ")
}

func TestPackageVersionsDistro(t *testing.T) {
	ctx := context.Background()
	r := &recRun{resp: baseResp(), extra: fakeVersionCompare}
	r.set("apt-cache madison php-redis", recResp{out: "php-redis | 2.0.0-1 | http://x sury all\nphp-redis | 1.5.0-1 | http://x sury all\nphp-redis | 1.0.0-1 | http://x sury all\n"})
	r.set(dpkgInstalledCmd+"php-redis", recResp{out: "install ok installed 1.0.0-1\n"})
	s, _ := newPkgService(t, r, nil, nil)
	data, err := s.PackageVersions(ctx, storeenv.EnvPHPFPM, "", "php-redis")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	// apt-cache madison 本身新→旧；relation 经 dpkg 版本比较。
	if want := "2.0.0-1:newer, 1.5.0-1:newer, 1.0.0-1:same"; relationList(data) != want {
		t.Fatalf("versions = %s\nwant        %s", relationList(data), want)
	}
	if data.Manager != "distro" || *data.Latest != "2.0.0-1" || *data.Current != "1.0.0-1" {
		t.Fatalf("manager=%s latest=%v current=%v", data.Manager, data.Latest, data.Current)
	}
	// 仓库里没有这个包 → ENV_013。
	r.set("apt-cache madison php-redis", recResp{out: ""})
	_, err = s.PackageVersions(ctx, storeenv.EnvPHPFPM, "", "php-redis")
	if d := dataOf(wantCode(t, err, "ENV_013")); !strings.Contains(d["reason"].(string), "仓库里没有这个包") {
		t.Fatalf("data = %v", d)
	}
}

// rpm 系：dnf list --showduplicates 输出旧→新，规整为新→旧；末尾一次比较自检
// 保证顺序假设不成立时也不致倒置。

func TestPackageVersionsDistroRpmOrder(t *testing.T) {
	ctx := context.Background()
	r := &recRun{resp: baseResp(), extra: fakeVersionCompare}
	r.set("rpm -q --qf %{VERSION}-%{RELEASE} php-fpm", recResp{out: "8.3.6-1.el9\n"})
	s, _ := newPkgServiceFam(t, r, []string{"dnf"}, nil, nil)
	listCmd := "dnf list --showduplicates php-redis --cacheonly"
	r.set(listCmd, recResp{out: "php-redis.x86_64  1.0.0-1  appstream\nphp-redis.x86_64  1.5.0-1  appstream\nphp-redis.x86_64  2.0.0-1  appstream\n"})
	data, err := s.PackageVersions(ctx, storeenv.EnvPHPFPM, "", "php-redis")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	// 未装包：relation 全部 null，但仍须新→旧。
	if want := "2.0.0-1:null, 1.5.0-1:null, 1.0.0-1:null"; relationList(data) != want || *data.Latest != "2.0.0-1" {
		t.Fatalf("versions = %s latest=%v\nwant        %s", relationList(data), data.Latest, want)
	}
	// 自检：若上游输出已是新→旧（顺序假设不成立），反转后首项反而更旧 → 再翻回来。
	r.set(listCmd, recResp{out: "php-redis.x86_64  2.0.0-1  appstream\nphp-redis.x86_64  1.5.0-1  appstream\nphp-redis.x86_64  1.0.0-1  appstream\n"})
	data, err = s.PackageVersions(ctx, storeenv.EnvPHPFPM, "", "php-redis")
	if err != nil || relationList(data) != "2.0.0-1:null, 1.5.0-1:null, 1.0.0-1:null" || *data.Latest != "2.0.0-1" {
		t.Fatalf("自检后 versions = %s latest=%v err=%v", relationList(data), data.Latest, err)
	}
}

// ---- profile.packageSupported（非 Linux 隐藏页签，D-32）----

func TestEnvProfilePackageSupported(t *testing.T) {
	ctx := context.Background()
	r := &recRun{resp: baseResp()}
	s, _ := newPkgService(t, r, nil, nil)
	for _, tc := range []struct{ goos, env string }{
		{"linux", storeenv.EnvPHPFPM}, {"linux", storeenv.EnvPython}, {"linux", storeenv.EnvNode},
		{"linux", storeenv.EnvNginx}, {"windows", storeenv.EnvPHPFPM}, {"darwin", storeenv.EnvNode},
	} {
		s.goos = tc.goos
		data, err := s.EnvProfile(ctx, tc.env)
		if err != nil {
			t.Fatalf("%s/%s: %v", tc.goos, tc.env, err)
		}
		want := tc.goos == "linux" && packageManagersByEnv[tc.env] != nil
		if data.PackageSupported != want {
			t.Fatalf("%s/%s packageSupported = %v, want %v", tc.goos, tc.env, data.PackageSupported, want)
		}
	}
}

// 既有缺陷订正：apt 系随装清单的 mysqli 元包是 php-mysql（php-mysqli 在官方源不存在）。

func TestExtraPkgsAptUsesPhpMysql(t *testing.T) {
	got := CatalogByType(storeenv.EnvPHPFPM).ExtraPkgsByFamily["apt"]
	if len(got) == 0 || got[0] != "php-mysql" {
		t.Fatalf("apt 随装清单首项 = %v, want php-mysql", got)
	}
	for _, p := range got {
		if p == "php-mysqli" {
			t.Fatalf("apt 随装清单不应再有 php-mysqli：%v", got)
		}
	}
}
