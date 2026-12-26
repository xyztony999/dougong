// v07_test.go v0.7 service-mgmt HTTP 层增量回归（api-service-mgmt.md v1.2）：
// GET /services/unit/logs 全链路——单元级守卫（readonly ∧ dougong-app-* →
// AUTH_008 + data.reason，先于存在性）、校验链、尾部读取/游标续读、SVC_009
// 五类文案映射、canViewLogs 随会话角色下发、查看类不落审计（I-08）。
package servicemgmt

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/journalx"
	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	svcsvc "github.com/dougong/dougong/backend/internal/service/servicemgmt"
)

// fakeJournalGateway 是 JournalGateway 契约的进程内替身（脚本化按次序出队；
// 真实 journalctl 命令形态与解析由 adapter/journalx 包内测试锁定）。
type fakeJournalGateway struct {
	calls   []string // "unit|afterCursor|limit" 调用记录
	results []journalResult
}

type journalResult struct {
	entries []journalx.Entry
	err     error
}

func (f *fakeJournalGateway) Read(_ context.Context, unit, afterCursor string, limit int) ([]journalx.Entry, error) {
	f.calls = append(f.calls, fmt.Sprintf("%s|%s|%d", unit, afterCursor, limit))
	if len(f.results) > 0 {
		r := f.results[0]
		f.results = f.results[1:]
		return r.entries, r.err
	}
	return nil, nil
}

func (f *fakeJournalGateway) called() []string { return append([]string(nil), f.calls...) }

func jEnt(ts, msg, cursor string) journalx.Entry {
	parsed, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		panic(err)
	}
	return journalx.Entry{TS: parsed, Message: msg, Cursor: cursor}
}

// jRes 便捷构造脚本项。
func jRes(entries []journalx.Entry, err error) journalResult {
	return journalResult{entries: entries, err: err}
}

// TestUnitLogsGuardOverHTTP 单元级守卫（v1.2 D-12，HTTP 全栈）：readonly 请求
// dougong-app-* 单元 → AUTH_008、message=「权限不足」、data.reason=
// app_log_admin_only；单元不存在时同一响应（守卫先于存在性——getSeq 未消费）；
// admin 同名单元正常读取。
func TestUnitLogsGuardOverHTTP(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)
	ro := loginAndCreateReadonly(t, app, admin)

	// readonly：不存在的 app 单元同样 AUTH_008（不暴露存在性）。
	app.gw.mu.Lock()
	app.gw.getSeq = []getResult{{err: errors.New("gateway should not be reached")}}
	app.gw.mu.Unlock()
	env := get(t, app, "/services/unit/logs?name=dougong-app-ghost.service", &ro)
	wantCode(t, env, "AUTH_008")
	if env.Message != "权限不足" {
		t.Fatalf("guard message = %q, want 权限不足", env.Message)
	}
	var gd struct {
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal(env.Data, &gd); err != nil || gd.Reason != "app_log_admin_only" {
		t.Fatalf("guard data = %s (%v), want reason=app_log_admin_only", env.Data, err)
	}
	app.gw.mu.Lock()
	notReached := len(app.gw.getSeq) == 1 // 存在性校验未消费脚本项
	app.gw.mu.Unlock()
	if !notReached {
		t.Fatal("existence check ran before guard")
	}
	if len(app.jg.called()) != 0 {
		t.Fatal("journal gateway reached before guard")
	}

	// admin：同名单元正常（app.gw 默认 GetUnit 成功路径）。
	app.gw.mu.Lock()
	app.gw.getSeq = nil
	app.gw.mu.Unlock()
	app.jg.results = []journalResult{jRes([]journalx.Entry{jEnt("2026-11-30T10:00:00Z", "boot", "s=1;i=1")}, nil)}
	env = get(t, app, "/services/unit/logs?name=dougong-app-web.service&lines=200", &admin)
	wantCode(t, env, "0")
}

// TestUnitLogsValidationAndErrorsOverHTTP 校验链与错误码（HTTP）：
// SVC_001/SVC_003/AUTH_012(lines|afterCursor)/SVC_009(data.reason 固定文案)/
// AUTH_001；查看类不落审计（I-08）。
func TestUnitLogsValidationAndErrorsOverHTTP(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)

	if env := get(t, app, "/services/unit/logs?name=nginx", &admin); codeStr(env) != "SVC_001" {
		t.Fatalf("bad name code = %s, want SVC_001", codeStr(env))
	}
	app.gw.mu.Lock()
	app.gw.getSeq = []getResult{{err: errors.Join(sysd.ErrUnitNotFound)}}
	app.gw.mu.Unlock()
	if env := get(t, app, "/services/unit/logs?name=ghost.service", &admin); codeStr(env) != "SVC_003" {
		t.Fatalf("ghost code = %s, want SVC_003", codeStr(env))
	}

	// lines 非档位 / afterCursor 非法 → AUTH_012 且 field 指明字段。
	app.gw.mu.Lock()
	app.gw.getSeq = nil
	app.gw.mu.Unlock()
	for _, tc := range []struct{ query, field string }{
		{"/services/unit/logs?name=nginx.service&lines=77", "lines"},
		{"/services/unit/logs?name=nginx.service&lines=abc", "lines"},
		{"/services/unit/logs?name=nginx.service&afterCursor=bad%3Bcursor%3Bx%20y", "afterCursor"},
	} {
		env := get(t, app, tc.query, &admin)
		if codeStr(env) != "AUTH_012" {
			t.Fatalf("%s code = %s, want AUTH_012", tc.query, codeStr(env))
		}
		var vd struct {
			Fields []struct {
				Field string `json:"field"`
			} `json:"fields"`
		}
		if err := json.Unmarshal(env.Data, &vd); err != nil || len(vd.Fields) == 0 || vd.Fields[0].Field != tc.field {
			t.Fatalf("%s fields = %+v (%v), want [%s]", tc.query, env.Data, err, tc.field)
		}
	}

	// SVC_009：无权限 → data.reason 固定文案（4.1.4 实现约定①）。
	app.jg.results = []journalResult{jRes(nil, fmt.Errorf("%w: denied", journalx.ErrDenied))}
	env := get(t, app, "/services/unit/logs?name=nginx.service", &admin)
	if codeStr(env) != "SVC_009" {
		t.Fatalf("denied code = %s, want SVC_009", codeStr(env))
	}
	var ld struct {
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal(env.Data, &ld); err != nil || ld.Reason != svcsvc.LogReasonDenied {
		t.Fatalf("SVC_009 data = %s (%v), want reason=%q", env.Data, err, svcsvc.LogReasonDenied)
	}

	// 未认证 → AUTH_001。
	if env := get(t, app, "/services/unit/logs?name=nginx.service", nil); codeStr(env) != "AUTH_001" {
		t.Fatalf("unauth code = %s, want AUTH_001", codeStr(env))
	}

	// 查看类（含守卫拒绝与读取失败）不落审计（I-08；守卫拒绝与全局越界同口径）。
	if entries := app.rec.snapshot(); len(entries) != 0 {
		t.Fatalf("logs 不落审计，实得 %+v", entries)
	}
}

// TestUnitLogsTailContinuationOverHTTP 尾部读取与游标续读（HTTP，D-11）：
// entries 升序、nextCursor=末条游标、续读超 lines 置 truncated、无新增回传
// 入参游标、无条目无游标 nextCursor=null。
func TestUnitLogsTailContinuationOverHTTP(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)

	// 尾部读取（lines 省略 = 200）。
	app.jg.results = []journalResult{jRes([]journalx.Entry{
		jEnt("2026-11-30T10:00:01Z", "first line", "s=a;i=1"),
		jEnt("2026-11-30T10:00:02Z", "second line", "s=a;i=2"),
	}, nil)}
	env := get(t, app, "/services/unit/logs?name=nginx.service", &admin)
	wantCode(t, env, "0")
	var data logsDataShape
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode: %v (data=%s)", err, env.Data)
	}
	if data.Name != "nginx.service" || data.Lines != 200 || len(data.Entries) != 2 ||
		data.Entries[0].Message != "first line" || data.Entries[1].Cursor != "s=a;i=2" ||
		data.NextCursor == nil || *data.NextCursor != "s=a;i=2" || data.Truncated {
		t.Fatalf("tail 形态错位: %+v", data)
	}
	if _, err := time.Parse(time.RFC3339, data.GeneratedAt); err != nil {
		t.Fatalf("generatedAt 非 RFC3339: %q", data.GeneratedAt)
	}
	if _, err := time.Parse(time.RFC3339, data.Entries[0].TS); err != nil {
		t.Fatalf("entry ts 非 RFC3339: %q", data.Entries[0].TS)
	}
	calls := app.jg.called()
	if len(calls) != 1 || calls[0] != "nginx.service||200" {
		t.Fatalf("tail 调用记录错位: %v", calls)
	}

	// 续读新增超 lines → truncated + 只留最新（journalx 以 limit+1 采样：
	// lines=200 时替身回 201 条，service 只留最新 200）。
	overflow := make([]journalx.Entry, 0, 201)
	for i := 3; i <= 203; i++ {
		overflow = append(overflow, jEnt("2026-11-30T10:00:03Z", "m", fmt.Sprintf("s=a;i=%d", i)))
	}
	app.jg.results = []journalResult{jRes(overflow, nil)}
	env = get(t, app, "/services/unit/logs?name=nginx.service&lines=200&afterCursor=s%3Da%3Bi%3D2", &admin)
	wantCode(t, env, "0")
	data = logsDataShape{}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode continuation: %v", err)
	}
	if data.Lines != 200 || len(data.Entries) != 200 || data.Entries[0].Cursor != "s=a;i=4" ||
		data.Entries[199].Cursor != "s=a;i=203" || !data.Truncated ||
		data.NextCursor == nil || *data.NextCursor != "s=a;i=203" {
		t.Fatalf("续读 truncated 形态错位: first=%s last=%s truncated=%v next=%v",
			data.Entries[0].Cursor, data.Entries[len(data.Entries)-1].Cursor, data.Truncated, data.NextCursor)
	}

	// 无新增 → nextCursor 原样回传入参游标。
	app.jg.results = []journalResult{jRes(nil, nil)}
	env = get(t, app, "/services/unit/logs?name=nginx.service&afterCursor=s%3Da%3Bi%3D5", &admin)
	wantCode(t, env, "0")
	data = logsDataShape{}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode empty continuation: %v", err)
	}
	if data.Truncated || data.NextCursor == nil || *data.NextCursor != "s=a;i=5" {
		t.Fatalf("无新增续读形态错位: %+v", data)
	}

	// 尾部读取无条目 → nextCursor=null（实现约定③）。
	app.jg.results = []journalResult{jRes(nil, nil)}
	env = get(t, app, "/services/unit/logs?name=nginx.service", &admin)
	wantCode(t, env, "0")
	var nullCur struct {
		NextCursor *string `json:"nextCursor"`
		Entries    []any   `json:"entries"`
	}
	if err := json.Unmarshal(env.Data, &nullCur); err != nil || nullCur.NextCursor != nil ||
		nullCur.Entries == nil || len(nullCur.Entries) != 0 {
		t.Fatalf("无条目尾部读取形态错位: data=%s (%v)", env.Data, err)
	}
}

// TestCanViewLogsOverHTTP list/detail 的 canViewLogs 随会话角色下发（v1.2）：
// admin 恒 true；readonly 对 dougong-app-* false、其余 true。
func TestCanViewLogsOverHTTP(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)
	ro := loginAndCreateReadonly(t, app, admin)

	app.gw.mu.Lock()
	app.gw.list = []sysd.UnitSnapshot{
		{Name: "dougong-app-web.service", UnitType: "service", ActiveState: "active", SubState: "running", EnabledState: "enabled"},
		{Name: "nginx.service", UnitType: "service", ActiveState: "active", SubState: "running", EnabledState: "enabled"},
		{Name: "backup.timer", UnitType: "timer", ActiveState: "inactive", SubState: "waiting", EnabledState: "enabled"},
	}
	app.gw.mu.Unlock()

	type item struct {
		Name        string `json:"name"`
		CanViewLogs bool   `json:"canViewLogs"`
	}
	want := func(t *testing.T, sess session, role, name string, expect bool) {
		t.Helper()
		env := get(t, app, "/services/unit/list", &sess)
		wantCode(t, env, "0")
		var data struct {
			Items []item `json:"items"`
		}
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode list: %v", err)
		}
		for _, it := range data.Items {
			if it.Name == name && it.CanViewLogs != expect {
				t.Fatalf("canViewLogs(%s, role=%s) = %v, want %v", name, role, it.CanViewLogs, expect)
			}
		}
	}
	want(t, admin, "admin", "dougong-app-web.service", true)
	want(t, admin, "admin", "nginx.service", true)
	want(t, ro, "readonly", "nginx.service", true)
	want(t, ro, "readonly", "dougong-app-web.service", false)

	// detail 同口径。
	denv := get(t, app, "/services/unit/detail?name=dougong-app-web.service", &ro)
	wantCode(t, denv, "0")
	var d struct {
		CanViewLogs bool `json:"canViewLogs"`
	}
	if err := json.Unmarshal(denv.Data, &d); err != nil || d.CanViewLogs {
		t.Fatalf("readonly detail canViewLogs = %+v (%v), want false", denv.Data, err)
	}
	denv = get(t, app, "/services/unit/detail?name=dougong-app-web.service", &admin)
	wantCode(t, denv, "0")
	if err := json.Unmarshal(denv.Data, &d); err != nil || !d.CanViewLogs {
		t.Fatalf("admin detail canViewLogs = %+v (%v), want true", denv.Data, err)
	}
}

// logsDataShape 是 logs 响应的解码形态（三次用例共用）。
type logsDataShape struct {
	Name    string `json:"name"`
	Lines   int    `json:"lines"`
	Entries []struct {
		TS      string `json:"ts"`
		Message string `json:"message"`
		Cursor  string `json:"cursor"`
	} `json:"entries"`
	NextCursor  *string `json:"nextCursor"`
	Truncated   bool    `json:"truncated"`
	GeneratedAt string  `json:"generatedAt"`
}
