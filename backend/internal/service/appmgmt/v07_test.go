package appmgmt

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/appx"
	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	"github.com/dougong/dougong/backend/internal/errcode"
	storeapp "github.com/dougong/dougong/backend/internal/store/appmgmt"
)

// writeFile 测试辅助（os.WriteFile 别名，语义化命名）。
func writeFile(path string, data []byte) error {
	return os.WriteFile(path, data, 0o644)
}

// ---- v0.7 增量（W-05 服务操作 JobResult 检查 / C6 健康检查）----

// seedApp 直接登记一条档案（绕过任务链——ServiceOp 前置只需档案存在）。
func seedApp(t *testing.T, st *storeapp.Store, name string) storeapp.App {
	t.Helper()
	id, err := st.App().Create(context.Background(), storeapp.App{
		Name: name, Dir: "/opt/" + name, Entry: "app.py",
		StartMode: "preset_fastapi", StartSpec: `{"module":"app","app":"app"}`,
		ListenPort: 8800 + len(name), UnitName: UnitPrefix + name + ".service",
		CreatedBy: "admin",
	})
	if err != nil {
		t.Fatalf("seed app: %v", err)
	}
	app, err := st.App().GetByID(context.Background(), id)
	if err != nil {
		t.Fatalf("get app: %v", err)
	}
	return app
}

// appErrOf 提取业务错误（errors.As 提取 *errcode.Error）。
func appErrOf(t *testing.T, err error) (*errcode.Error, map[string]any) {
	t.Helper()
	if err == nil {
		t.Fatal("期望错误，得到 nil")
	}
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatalf("非业务错误: %v", err)
	}
	data, _ := ec.Data().(map[string]any)
	return ec, data
}

// TestServiceOpJobFailureReturnsApp010（W-05 先红后绿）：systemd Job 非 done
// 终态时网关返回 Succeeded=false 且 err=nil——服务操作必须把它当失败
// （APP_010 data.reason 取 Reason），不得回 ok。
func TestServiceOpJobFailureReturnsApp010(t *testing.T) {
	svc, _, fsys, st := newTestService(t)
	app := seedApp(t, st, "jobfail")
	fsys.restartRes = sysd.JobResult{Succeeded: false, Reason: "exit-code"}
	_, err := svc.ServiceOp(context.Background(), actor(), app.ID, "restart")
	ec, data := appErrOf(t, err)
	if ec.Symbol() != "APP_010" {
		t.Fatalf("错误码 = %s, want APP_010", ec.Symbol())
	}
	if reason, _ := data["reason"].(string); reason != "exit-code" {
		t.Fatalf("data.reason = %q, want systemd 的 Reason=exit-code", reason)
	}
}

// TestServiceOpJobTimeoutReturnsApp010：等待 Job 终态超时（ErrJobTimeout）同码
// APP_010，reason 固定可读文案（D-10 v1.6）。
func TestServiceOpJobTimeoutReturnsApp010(t *testing.T) {
	svc, _, fsys, st := newTestService(t)
	app := seedApp(t, st, "jobto")
	fsys.restartErr = sysd.ErrJobTimeout
	_, err := svc.ServiceOp(context.Background(), actor(), app.ID, "restart")
	ec, data := appErrOf(t, err)
	if ec.Symbol() != "APP_010" {
		t.Fatalf("错误码 = %s, want APP_010", ec.Symbol())
	}
	if reason, _ := data["reason"].(string); !strings.Contains(reason, "超时") {
		t.Fatalf("data.reason = %q, want 提示超时", reason)
	}
}

// TestServiceOpStartStopJobFailure：start/stop 同样受 JobResult 检查覆盖。
func TestServiceOpStartStopJobFailure(t *testing.T) {
	svc, _, fsys, st := newTestService(t)
	app := seedApp(t, st, "ssfail")
	fsys.startRes = sysd.JobResult{Succeeded: false, Reason: "timeout"}
	fsys.stopRes = sysd.JobResult{Succeeded: false, Reason: "skipped"}
	for _, tc := range []struct{ op, reason string }{{"start", "timeout"}, {"stop", "skipped"}} {
		_, err := svc.ServiceOp(context.Background(), actor(), app.ID, tc.op)
		_, data := appErrOf(t, err)
		if reason, _ := data["reason"].(string); reason != tc.reason {
			t.Fatalf("%s：data.reason = %q, want %q", tc.op, reason, tc.reason)
		}
	}
}

// ---- 收尾（A-APP10 落实）：worker 链 systemd 调用点同口径检查 JobResult ----
// 背景：startNow 创建链的 StartUnit / 删除链的 StopUnit 此前只看 err——真实
// 网关对 Job 非 done 终态返回 Succeeded=false 且 err=nil，失败会被静默当成功
// （连警告注记都没有）。以下用例先红（输出环无失败注记），修复后绿。

// TestCreateStartNowJobFailureRecorded（A-APP10 先红后绿）：startNow 的
// StartUnit Job 非 done 终态必须记入输出环（含网关 Reason）；对外成功路径
// 不变——任务仍 succeeded、档案照常登记（N2-8 服务异常态如实呈现）。
func TestCreateStartNowJobFailureRecorded(t *testing.T) {
	svc, _, fsys, st := newTestService(t)
	ctx := context.Background()
	dir := t.TempDir()
	_ = writeFile(filepath.Join(dir, "app.py"), []byte("pass"))
	fsys.startRes = sysd.JobResult{Succeeded: false, Reason: "exit-code"}
	res, err := svc.Create(ctx, actor(), CreateRequest{Name: "jfail", Dir: dir, Entry: "app.py",
		StartMode: "preset_fastapi", StartSpec: StartSpec{Module: "app", App: "app"},
		ListenPort: freeListenPort(t), StartNow: true})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	task := waitSettled(t, st, res.TaskID)
	if task.Status != storeapp.TaskSucceeded {
		t.Fatalf("对外成功路径不变：want succeeded got %s (%v)", task.Status, deref(task.Error))
	}
	if _, err := st.App().GetByName(ctx, "jfail"); err != nil {
		t.Fatalf("档案照常登记: %v", err)
	}
	if !strings.Contains(task.OutputTail, "[warn] 服务启动失败") {
		t.Fatalf("输出环应记录启动失败注记，实际输出：\n%s", task.OutputTail)
	}
	if !strings.Contains(task.OutputTail, "exit-code") {
		t.Fatalf("输出环应带 systemd Reason=exit-code，实际输出：\n%s", task.OutputTail)
	}
}

// TestCreateStartNowJobTimeoutRecorded：等待 Job 终态超时（ErrJobTimeout）同
// ServiceOp 口径——输出环带可读超时文案，任务仍按 N2-8 succeeded。
func TestCreateStartNowJobTimeoutRecorded(t *testing.T) {
	svc, _, fsys, st := newTestService(t)
	ctx := context.Background()
	dir := t.TempDir()
	_ = writeFile(filepath.Join(dir, "app.py"), []byte("pass"))
	fsys.startErr = sysd.ErrJobTimeout
	res, err := svc.Create(ctx, actor(), CreateRequest{Name: "jto", Dir: dir, Entry: "app.py",
		StartMode: "preset_fastapi", StartSpec: StartSpec{Module: "app", App: "app"},
		ListenPort: freeListenPort(t), StartNow: true})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	task := waitSettled(t, st, res.TaskID)
	if task.Status != storeapp.TaskSucceeded {
		t.Fatalf("对外成功路径不变：want succeeded got %s (%v)", task.Status, deref(task.Error))
	}
	if !strings.Contains(task.OutputTail, "服务操作超时") {
		t.Fatalf("输出环应带可读超时文案，实际输出：\n%s", task.OutputTail)
	}
}

// TestDeleteStopJobFailureRecorded（A-APP10 先红后绿）：删除链 StopUnit Job
// 非 done 终态必须记入输出环（含网关 Reason）；保守继续语义不变——单元撤除
// 不依赖运行态，任务仍 succeeded、档案照常撤除。
func TestDeleteStopJobFailureRecorded(t *testing.T) {
	svc, _, fsys, st := newTestService(t)
	ctx := context.Background()
	dir := t.TempDir()
	_ = writeFile(filepath.Join(dir, "app.py"), []byte("pass"))
	res, err := svc.Create(ctx, actor(), CreateRequest{Name: "jdel", Dir: dir, Entry: "app.py",
		StartMode: "preset_fastapi", StartSpec: StartSpec{Module: "app", App: "app"},
		ListenPort: freeListenPort(t)})
	if err != nil {
		t.Fatalf("seed create: %v", err)
	}
	waitSettled(t, st, res.TaskID)
	app, err := st.App().GetByName(ctx, "jdel")
	if err != nil {
		t.Fatalf("seed archive: %v", err)
	}
	fsys.stopRes = sysd.JobResult{Succeeded: false, Reason: "skipped"}
	dres, err := svc.Delete(ctx, actor(), DeleteRequest{AppID: app.ID})
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	task := waitSettled(t, st, dres.TaskID)
	if task.Status != storeapp.TaskSucceeded {
		t.Fatalf("保守继续语义不变：want succeeded got %s (%v)", task.Status, deref(task.Error))
	}
	if _, err := st.App().GetByID(ctx, app.ID); err == nil {
		t.Fatal("档案应照常撤除")
	}
	if !strings.Contains(task.OutputTail, "[warn] 停止服务失败") {
		t.Fatalf("输出环应记录停止失败注记，实际输出：\n%s", task.OutputTail)
	}
	if !strings.Contains(task.OutputTail, "skipped") {
		t.Fatalf("输出环应带 systemd Reason=skipped，实际输出：\n%s", task.OutputTail)
	}
}

// TestServiceOpSuccessStillOk：Job 正常 done 时操作成功语义不变（防修过头）。
func TestServiceOpSuccessStillOk(t *testing.T) {
	svc, _, _, st := newTestService(t)
	app := seedApp(t, st, "ssok")
	data, err := svc.ServiceOp(context.Background(), actor(), app.ID, "restart")
	if err != nil {
		t.Fatalf("正常 Job 不应报错: %v", err)
	}
	if data.Unit != app.UnitName {
		t.Fatalf("unit = %q, want %q", data.Unit, app.UnitName)
	}
}

// ---- C6 健康检查 ----

// fakeProbe 探测替身（HealthProbe 契约；按调用次序回放结果）。
type fakeProbe struct {
	results []appx.HealthResult
	calls   int
	urls    []string
}

func (f *fakeProbe) Probe(_ context.Context, url string, _ int, _ time.Duration) appx.HealthResult {
	i := f.calls
	if i >= len(f.results) {
		i = len(f.results) - 1
	}
	f.calls++
	f.urls = append(f.urls, url)
	return f.results[i]
}

func healthTestService(t *testing.T, probe *fakeProbe) (*Service, *storeapp.Store, storeapp.App) {
	t.Helper()
	svc, _, _, st := newTestService(t)
	svc.healthProbe = probe
	app := seedApp(t, st, "web")
	return svc, st, app
}

// TestValidateHealthURL（D-21）：仅本机环回 http/https；非环回、非 http(s)、
// userinfo、非法字符、超长一律 APP_017 field=url。
func TestValidateHealthURL(t *testing.T) {
	ok := []string{
		"http://127.0.0.1:8000/health",
		"https://127.0.0.1/health?probe=1",
		"http://localhost:9000",
		"http://[::1]:8080/status",
		"http://127.0.0.1", // 端口可省略
	}
	for _, u := range ok {
		if err := validateHealthURL(u); err != nil {
			t.Errorf("%q 应通过校验: %v", u, err)
		}
	}
	bad := []string{
		"ftp://127.0.0.1/x",                            // scheme
		"http://169.254.169.254/latest/meta-data",      // 非环回（云元数据）
		"http://example.com/health",                    // 外部主机
		"http://user@127.0.0.1/",                       // userinfo
		"http://127.0.0.1/a b",                         // 空白
		"http://127.0.0.1/a#frag",                      // #
		"http://127.0.0.1/a`b",                         // 反引号
		`http://127.0.0.1/\<x\>`,                       // 尖括号
		"http://127.0.0.1/a\\b",                        // 反斜杠
		"http://127.0.0.1:" + strings.Repeat("a", 600), // 超长
		"127.0.0.1:8000/health",                        // 非绝对地址
	}
	for _, u := range bad {
		err := validateHealthURL(u)
		if err == nil {
			t.Errorf("%q 应被拒绝", u)
			continue
		}
		ec, data := appErrOf(t, err)
		if ec.Symbol() != "APP_017" {
			t.Errorf("%q 错误码 = %s, want APP_017", u, ec.Symbol())
		}
		if field, _ := data["field"].(string); field != "url" {
			t.Errorf("%q field = %q, want url", u, field)
		}
	}
}

// TestSaveHealthConfigEnablesAndProbesOnce（D-19 ⑥）：保存即同步探测一次并随
// 响应返回结论；结论写内存（AppList 可见）；重复保存覆盖。
func TestSaveHealthConfigEnablesAndProbesOnce(t *testing.T) {
	probe := &fakeProbe{results: []appx.HealthResult{
		{StatusCode: 200, LatencyMs: 12},
		{StatusCode: 503},
	}}
	svc, st, app := healthTestService(t, probe)
	url := "http://127.0.0.1:8000/health"
	out, err := svc.SaveHealthConfig(context.Background(), actor(), HealthSaveRequest{
		AppID: app.ID, URL: &url})
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if !out.Health.Enabled || out.Health.Status != HealthStatusHealthy {
		t.Fatalf("health = %+v, want enabled/healthy", out.Health)
	}
	if out.Health.LatencyMs == nil || *out.Health.LatencyMs != 12 {
		t.Fatalf("latencyMs = %v, want 12", out.Health.LatencyMs)
	}
	if probe.calls != 1 {
		t.Fatalf("保存应同步探测一次, got %d", probe.calls)
	}
	// 再次保存（不同期望码）→ 结论异常如实，不使保存失败（code=0）。
	exp := 599
	out2, err := svc.SaveHealthConfig(context.Background(), actor(), HealthSaveRequest{
		AppID: app.ID, URL: &url, ExpectedStatus: &exp})
	if err != nil {
		t.Fatalf("save2: %v", err)
	}
	if out2.Health.Status != HealthStatusUnhealthy || out2.Health.Detail == nil ||
		*out2.Health.Detail != "返回 503" {
		t.Fatalf("health2 = %+v, want unhealthy/返回 503", out2.Health)
	}
	if out2.Health.LatencyMs != nil {
		t.Fatal("请求失败时 latencyMs 应为 null")
	}
	// 配置已持久化（间隔缺省 30、期望码 599）。
	row, err := st.App().GetByID(context.Background(), app.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if row.HealthURL == nil || *row.HealthURL != url || row.HealthExpectedStatus != 599 ||
		row.HealthIntervalSeconds != HealthIntervalDefault {
		t.Fatalf("持久化配置不符: %+v", row)
	}
	// AppList 带结论（两角色同源——list 只读内存）。
	list, err := svc.AppList(context.Background(), "")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if list.Items[0].Health.Status != HealthStatusUnhealthy {
		t.Fatalf("list health = %+v", list.Items[0].Health)
	}
}

// TestSaveHealthConfigDisableAndDefaults：url 置空=关闭（结论置 unknown、
// 探测停止）；interval/expected 省略时沿用现值；首次非法间隔/状态码拒绝。
func TestSaveHealthConfigDisableAndDefaults(t *testing.T) {
	probe := &fakeProbe{results: []appx.HealthResult{{StatusCode: 200}}}
	svc, st, app := healthTestService(t, probe)
	url := "http://localhost:9000/h"
	interval := 60
	if _, err := svc.SaveHealthConfig(context.Background(), actor(), HealthSaveRequest{
		AppID: app.ID, URL: &url, IntervalSeconds: &interval}); err != nil {
		t.Fatalf("enable: %v", err)
	}
	// 关闭（url=null）。
	out, err := svc.SaveHealthConfig(context.Background(), actor(), HealthSaveRequest{AppID: app.ID})
	if err != nil {
		t.Fatalf("disable: %v", err)
	}
	if out.Health.Enabled || out.Health.Status != HealthStatusUnknown || out.Health.URL != nil {
		t.Fatalf("关闭后 health = %+v, want enabled=false/unknown/url=null", out.Health)
	}
	// 关闭后存储值保留供预填（间隔 60、期望 200）。
	row, _ := st.App().GetByID(context.Background(), app.ID)
	if row.HealthURL != nil || row.HealthIntervalSeconds != 60 || row.HealthExpectedStatus != 200 {
		t.Fatalf("关闭后存储值 = %+v", row)
	}
	if probe.calls != 1 {
		t.Fatalf("关闭不得触发探测, probe calls = %d", probe.calls)
	}
	// 非法间隔/状态码：APP_017 field 各就各位。
	badInterval := 5
	_, err = svc.SaveHealthConfig(context.Background(), actor(), HealthSaveRequest{
		AppID: app.ID, URL: &url, IntervalSeconds: &badInterval})
	ec, data := appErrOf(t, err)
	if ec.Symbol() != "APP_017" {
		t.Fatalf("错误码 = %s, want APP_017", ec.Symbol())
	}
	if field, _ := data["field"].(string); field != "intervalSeconds" {
		t.Fatalf("field = %q, want intervalSeconds", field)
	}
	badStatus := 600
	_, err = svc.SaveHealthConfig(context.Background(), actor(), HealthSaveRequest{
		AppID: app.ID, URL: &url, ExpectedStatus: &badStatus})
	ec, data = appErrOf(t, err)
	if ec.Symbol() != "APP_017" {
		t.Fatalf("错误码 = %s, want APP_017", ec.Symbol())
	}
	if field, _ := data["field"].(string); field != "expectedStatus" {
		t.Fatalf("field = %q, want expectedStatus", field)
	}
	// 不存在的应用：APP_007。
	_, err = svc.SaveHealthConfig(context.Background(), actor(), HealthSaveRequest{AppID: 9999})
	if ec, _ := appErrOf(t, err); ec.Symbol() != "APP_007" {
		t.Fatalf("错误码 = %s, want APP_007", ec.Symbol())
	}
}

// TestHealthCheckerDueAndNoOverdue（D-20）：到期探测；未到间隔下一拍跳过；
// 结论只写内存（不产生任何服务操作——I-12 只检查不处置）。
func TestHealthCheckerDueAndNoOverdue(t *testing.T) {
	probe := &fakeProbe{results: []appx.HealthResult{{StatusCode: 200}, {StatusCode: 200}}}
	svc, st, app := healthTestService(t, probe)
	url := "http://127.0.0.1:8000/h"
	interval := 3600 // 长间隔：首拍探测后不再到期
	if _, err := svc.SaveHealthConfig(context.Background(), actor(), HealthSaveRequest{
		AppID: app.ID, URL: &url, IntervalSeconds: &interval}); err != nil {
		t.Fatalf("enable: %v", err)
	}
	callsAfterSave := probe.calls
	svc.healthTick(context.Background()) // 立即到期 → 探测
	if probe.calls != callsAfterSave+1 {
		t.Fatalf("到期拍应探测一次, %d → %d", callsAfterSave, probe.calls)
	}
	svc.healthTick(context.Background()) // 未到 3600s 间隔 → 跳过
	if probe.calls != callsAfterSave+1 {
		t.Fatalf("未到期拍不得探测, calls = %d", probe.calls)
	}
	if apps, lerr := st.App().List(context.Background()); lerr != nil || len(apps) != 1 {
		t.Fatalf("探测不得改动档案（apps=%d err=%v）", len(apps), lerr)
	}
}

// TestHealthConclusionClearedOnDelete：删除应用后内存结论清除（list 不再带结论）。
func TestHealthConclusionClearedOnDelete(t *testing.T) {
	dir := t.TempDir()
	_ = writeFile(filepath.Join(dir, "app.py"), []byte("pass\n"))
	svc, _, _, st := newTestService(t)
	probe := &fakeProbe{results: []appx.HealthResult{{StatusCode: 200}}}
	svc.healthProbe = probe
	ctx := context.Background()
	res, err := svc.Create(ctx, actor(), CreateRequest{Name: "hcdel", Dir: dir, Entry: "app.py",
		StartMode: "preset_fastapi",
		StartSpec: StartSpec{Module: "app", App: "app"}, ListenPort: 8811})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	waitSettled(t, st, res.TaskID)
	app, _ := st.App().GetByName(ctx, "hcdel")
	url := "http://127.0.0.1:8811/h"
	if _, err := svc.SaveHealthConfig(ctx, actor(), HealthSaveRequest{AppID: app.ID, URL: &url}); err != nil {
		t.Fatalf("enable: %v", err)
	}
	// 删除应用。
	res, err = svc.Delete(ctx, actor(), DeleteRequest{AppID: app.ID})
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	waitSettled(t, st, res.TaskID)
	svc.healthMu.Lock()
	_, hasState := svc.healthState[app.ID]
	svc.healthMu.Unlock()
	if hasState {
		t.Fatal("删除应用后健康结论应清除")
	}
}
