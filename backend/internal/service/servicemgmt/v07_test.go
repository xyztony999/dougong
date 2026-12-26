// v07_test.go v0.7 service-mgmt 增量回归（api-service-mgmt.md v1.2）：C3 服务
// 日志（D-10/D-11 尾部读取 + 游标续读）、Q9/D-12 单元级日志可见守卫
// （readonly ∧ dougong-app-* → AUTH_008，先于存在性校验）、canViewLogs 权威
// 计算、APP_UNIT_PREFIX 与 app-mgmt UnitPrefix 同值锁定（D-12：本模块自持
// 常量、生产代码不 import app-mgmt——本文件为测试锁定，先例 dbtools v07_test）。
package servicemgmt

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/journalx"
	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	"github.com/dougong/dougong/backend/internal/errcode"
	appmgmt "github.com/dougong/dougong/backend/internal/service/appmgmt"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// ---- 日志网关替身 ----

// refusingJournal 非日志用例的缺省替身：被意外触达即失败（捕获越权调用）。
type refusingJournal struct{}

func (refusingJournal) Read(context.Context, string, string, int) ([]journalx.Entry, error) {
	return nil, errors.New("unexpected journal gateway call")
}

// fakeJournal 脚本化替身：按次序出队结果并记录调用参数（argv 形态断言不出
// 本层——journalx 适配层的命令形态由其包内测试锁定）。
type fakeJournal struct {
	calls   []journalCall
	results []journalResult
}

type journalCall struct {
	unit, afterCursor string
	limit             int
}

type journalResult struct {
	entries []journalx.Entry
	err     error
}

func (f *fakeJournal) Read(_ context.Context, unit, afterCursor string, limit int) ([]journalx.Entry, error) {
	f.calls = append(f.calls, journalCall{unit: unit, afterCursor: afterCursor, limit: limit})
	if len(f.results) > 0 {
		r := f.results[0]
		f.results = f.results[1:]
		return r.entries, r.err
	}
	return nil, nil
}

func (f *fakeJournal) called() []journalCall { return append([]journalCall(nil), f.calls...) }

func ent(ts, msg, cursor string) journalx.Entry {
	return journalx.Entry{TS: parseTestTime(ts), Message: msg, Cursor: cursor}
}

// parseTestTime 测试时间字面量（RFC3339）解析。
func parseTestTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

// ---- 常量与守卫 ----

// TestAppUnitPrefixMatchesAppMgmt 前缀同值跨包锁定（v1.2 D-12/APP_UNIT_PREFIX）：
// 本模块 AppUnitPrefix 与 app-mgmt UnitPrefix（单元命名 dougong-app-{name}，
// api-app-mgmt.md D-06）逐字节一致——两侧任一改名即红。
func TestAppUnitPrefixMatchesAppMgmt(t *testing.T) {
	if AppUnitPrefix != appmgmt.UnitPrefix {
		t.Fatalf("AppUnitPrefix = %q, want 与 appmgmt.UnitPrefix = %q 同值（D-12 跨包锁定）",
			AppUnitPrefix, appmgmt.UnitPrefix)
	}
	if AppUnitPrefix != "dougong-app-" {
		t.Fatalf("AppUnitPrefix = %q, want %q（api §3.4 常量逐字）", AppUnitPrefix, "dougong-app-")
	}
}

// TestGuardLogReadRoles 守卫真值表（D-12②）：readonly ∧ 前缀命中 → AUTH_008
// + data.reason=app_log_admin_only；admin 恒放行；readonly 未命中前缀放行；
// 前缀区分大小写。
func TestGuardLogReadRoles(t *testing.T) {
	if e := guardLogRead(RoleReadonly, "dougong-app-web.service"); e == nil || e.Symbol() != "AUTH_008" {
		t.Fatalf("readonly app unit: %v, want AUTH_008", e)
	}
	gd, ok := guardLogRead(RoleReadonly, "dougong-app-web.service").Data().(LogGuardData)
	if !ok || gd.Reason != ReasonAppLogAdminOnly {
		t.Fatalf("data.reason = %+v, want app_log_admin_only", guardLogRead(RoleReadonly, "dougong-app-web.service").Data())
	}
	for _, name := range []string{"nginx.service", "dougong-app.service", "DOUGONG-APP-web.service", "xdougong-app-a.service"} {
		if e := guardLogRead(RoleReadonly, name); e != nil {
			t.Fatalf("readonly %q 不应命中前缀: %v", name, e)
		}
	}
	for _, name := range []string{"dougong-app-web.service", "dougong-app-web.timer", "nginx.service"} {
		if e := guardLogRead(RoleAdmin, name); e != nil {
			t.Fatalf("admin %q 恒放行: %v", name, e)
		}
	}
}

// TestCanViewLogsSameSourceAsGuard canViewLogs 与守卫同一口径（D-12⑥）：
// admin 恒 true；readonly = 未命中前缀。
func TestCanViewLogsSameSourceAsGuard(t *testing.T) {
	for _, role := range []string{RoleAdmin, RoleReadonly, ""} {
		if !canViewLogs(role, "nginx.service") {
			t.Fatalf("canViewLogs(%q, nginx) = false, want true", role)
		}
	}
	if !canViewLogs(RoleAdmin, "dougong-app-web.service") {
		t.Fatal("canViewLogs(admin, app) = false, want true")
	}
	if canViewLogs(RoleReadonly, "dougong-app-web.service") {
		t.Fatal("canViewLogs(readonly, app) = true, want false")
	}
}

// ---- LogReader 校验链（D-12④ 顺序：形态 → 守卫 → 存在性 → lines/游标）----

// TestLogsGuardBeforeExistence 守卫先于存在性校验：readonly 请求不存在的
// dougong-app-* 单元得到同一 AUTH_008（不暴露单元是否存在），且网关与日志
// 通道均未被触达（I-09）。
func TestLogsGuardBeforeExistence(t *testing.T) {
	gw := &fakeGateway{getSeq: []getResult{{err: wrapSentinel(sysd.ErrUnitNotFound)}}}
	jg := &fakeJournal{}
	svc := newTestServiceJ(gw, jg, &fakeRecorder{})
	ro := &authsvc.Identity{UserID: 8, Username: "watcher", Role: RoleReadonly}
	_, err := svc.Logs(context.Background(), ro, "dougong-app-ghost.service", "200", "")
	wantSVC(t, err, "AUTH_008")
	if len(gw.getSeq) != 1 { // 脚本项仍未消费 = 存在性校验未触网关（守卫先行）
		t.Fatal("existence check ran before guard")
	}
	if len(jg.called()) != 0 {
		t.Fatal("journal gateway should not be reached")
	}
}

// TestLogsValidationChain 校验链顺序：形态 SVC_001 → 守卫 AUTH_008 → 存在性
// SVC_003 → lines/afterCursor AUTH_012（守卫命中时参数校验不先行）。
func TestLogsValidationChain(t *testing.T) {
	jg := &fakeJournal{}
	admin := testActor
	ro := &authsvc.Identity{UserID: 8, Username: "watcher", Role: RoleReadonly}

	// 形态最前（readonly 请求畸形 app 名 → SVC_001 而非 AUTH_008）。
	gw := &fakeGateway{}
	svc := newTestServiceJ(gw, jg, &fakeRecorder{})
	if _, err := svc.Logs(context.Background(), ro, "dougong-app-web", "200", ""); err == nil {
		t.Fatal("want error")
	} else {
		wantSVC(t, err, "SVC_001")
	}

	// 守卫先于存在性（readonly + app 名 + 非法 lines → AUTH_008）。
	gw2 := &fakeGateway{}
	svc2 := newTestServiceJ(gw2, jg, &fakeRecorder{})
	if _, err := svc2.Logs(context.Background(), ro, "dougong-app-web.service", "77", ""); err == nil {
		t.Fatal("want error")
	} else {
		wantSVC(t, err, "AUTH_008")
	}

	// 存在性先于参数校验（admin + 不存在单元 + 非法 lines → SVC_003）。
	gw3 := &fakeGateway{getSeq: []getResult{{err: wrapSentinel(sysd.ErrUnitNotFound)}}}
	svc3 := newTestServiceJ(gw3, jg, &fakeRecorder{})
	if _, err := svc3.Logs(context.Background(), admin, "ghost.service", "77", "bad cursor"); err == nil {
		t.Fatal("want error")
	} else {
		wantSVC(t, err, "SVC_003")
	}

	// lines 档位与 afterCursor 格式 → AUTH_012 fields 指明字段。
	gw4 := &fakeGateway{}
	svc4 := newTestServiceJ(gw4, jg, &fakeRecorder{})
	_, err := svc4.Logs(context.Background(), admin, "nginx.service", "77", "")
	wantSVC(t, err, "AUTH_012")
	if field := validationField(t, err); field != "lines" {
		t.Fatalf("lines 错误 field = %q, want lines", field)
	}
	_, err = svc4.Logs(context.Background(), admin, "nginx.service", "abc", "")
	wantSVC(t, err, "AUTH_012")
	_, err = svc4.Logs(context.Background(), admin, "nginx.service", "", "bad;cursor;with space")
	wantSVC(t, err, "AUTH_012")
	if field := validationField(t, err); field != "afterCursor" {
		t.Fatalf("afterCursor 错误 field = %q, want afterCursor", field)
	}
	if len(jg.called()) != 0 {
		t.Fatal("校验失败不得触日志通道")
	}
}

// TestLogsTailAndContinuation 尾部读取与游标续读（D-11）：缺省 200 行传参；
// nextCursor=最后一条游标；续读新增超 lines → 只留最新并置 truncated；无新增
// 原样回传入参游标；无游标且无条目 → nextCursor=null（实现约定③）。
func TestLogsTailAndContinuation(t *testing.T) {
	admin := testActor

	// 尾部读取：lines 省略 → limit=200；条目升序透传；nextCursor=末条游标。
	jg := &fakeJournal{results: []journalResult{{entries: []journalx.Entry{
		ent("2026-11-30T10:00:01Z", "started", "s=1;i=1"),
		ent("2026-11-30T10:00:02Z", "ready", "s=1;i=2"),
	}}}}
	gw := &fakeGateway{}
	svc := newTestServiceJ(gw, jg, &fakeRecorder{})
	data, err := svc.Logs(context.Background(), admin, "nginx.service", "", "")
	if err != nil {
		t.Fatalf("tail logs: %v", err)
	}
	calls := jg.called()
	if len(calls) != 1 || calls[0].unit != "nginx.service" || calls[0].afterCursor != "" || calls[0].limit != LogTailDefault {
		t.Fatalf("tail 调用参数错位: %+v", calls)
	}
	if data.Lines != LogTailDefault || len(data.Entries) != 2 || data.Entries[0].Cursor != "s=1;i=1" ||
		data.Entries[1].Message != "ready" || data.NextCursor == nil || *data.NextCursor != "s=1;i=2" || data.Truncated {
		t.Fatalf("tail data 错位: %+v", data)
	}

	// 续读：新增 201 条 > lines=200 → 适配器以 limit+1 采样（201），service 只
	// 留最新 200 条并置 truncated=true（D-11）。
	overflow := make([]journalx.Entry, 0, 201)
	for i := 3; i <= 203; i++ {
		overflow = append(overflow, ent("2026-11-30T10:00:03Z", "m", fmt.Sprintf("s=1;i=%d", i)))
	}
	jg2 := &fakeJournal{results: []journalResult{{entries: overflow}}}
	gw2 := &fakeGateway{}
	svc2 := newTestServiceJ(gw2, jg2, &fakeRecorder{})
	data, err = svc2.Logs(context.Background(), admin, "nginx.service", "200", "s=1;i=2")
	if err != nil {
		t.Fatalf("continuation: %v", err)
	}
	calls = jg2.called()
	if len(calls) != 1 || calls[0].afterCursor != "s=1;i=2" || calls[0].limit != 200 {
		t.Fatalf("续读调用参数错位: %+v", calls)
	}
	if data.Lines != 200 || len(data.Entries) != 200 || data.Entries[0].Cursor != "s=1;i=4" ||
		data.Entries[199].Cursor != "s=1;i=203" || !data.Truncated ||
		data.NextCursor == nil || *data.NextCursor != "s=1;i=203" {
		t.Fatalf("续读 truncated 形态错位: first=%s last=%s truncated=%v next=%v",
			data.Entries[0].Cursor, data.Entries[len(data.Entries)-1].Cursor, data.Truncated, data.NextCursor)
	}

	// 续读无新增 → nextCursor 原样回传入参游标、truncated=false。
	jg3 := &fakeJournal{results: []journalResult{{entries: nil}}}
	gw3 := &fakeGateway{}
	svc3 := newTestServiceJ(gw3, jg3, &fakeRecorder{})
	data, err = svc3.Logs(context.Background(), admin, "nginx.service", "200", "s=1;i=5")
	if err != nil {
		t.Fatalf("empty continuation: %v", err)
	}
	if data.Truncated || data.NextCursor == nil || *data.NextCursor != "s=1;i=5" || len(data.Entries) != 0 {
		t.Fatalf("无新增续读形态错位: %+v", data)
	}

	// 尾部读取无条目 → nextCursor=null（实现约定③：续取省略 afterCursor）。
	jg4 := &fakeJournal{results: []journalResult{{entries: nil}}}
	gw4 := &fakeGateway{}
	svc4 := newTestServiceJ(gw4, jg4, &fakeRecorder{})
	data, err = svc4.Logs(context.Background(), admin, "nginx.service", "", "")
	if err != nil {
		t.Fatalf("empty tail: %v", err)
	}
	if data.NextCursor != nil {
		t.Fatalf("无游标无条目 nextCursor 必须 null: %+v", data.NextCursor)
	}

	// 末条游标异常（空串）→ 取此前最后一条非空游标；全部为空 → 回退入参/null。
	jg5 := &fakeJournal{results: []journalResult{{entries: []journalx.Entry{
		ent("2026-11-30T10:00:01Z", "a", "s=1;i=1"),
		ent("2026-11-30T10:00:02Z", "b", ""), // 游标异常：不作 nextCursor 来源
	}}}}
	gw5 := &fakeGateway{}
	svc5 := newTestServiceJ(gw5, jg5, &fakeRecorder{})
	data, err = svc5.Logs(context.Background(), admin, "nginx.service", "", "")
	if err != nil {
		t.Fatalf("bad cursor entry: %v", err)
	}
	if data.NextCursor == nil || *data.NextCursor != "s=1;i=1" {
		t.Fatalf("异常游标条目不作 nextCursor 来源: %+v", data.NextCursor)
	}
}

// ---- SVC_009 映射（4.1.4 实现约定①：五类固定文案）----

// TestLogsJournalErrorFiveReasons 哨兵 → SVC_009 + data.reason 固定文案一一
// 对应；非哨兵（含请求侧取消）归「意外错误」。
func TestLogsJournalErrorFiveReasons(t *testing.T) {
	admin := testActor
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"bin missing", wrapSentinel(journalx.ErrBinNotFound), LogReasonBinMissing},
		{"denied", wrapSentinel(journalx.ErrDenied), LogReasonDenied},
		{"timeout", wrapSentinel(journalx.ErrTimeout), LogReasonTimeout},
		{"cursor invalid", wrapSentinel(journalx.ErrCursorInvalid), LogReasonCursorInvalid},
		{"unexpected exit", errors.New("journalx: journalctl exited abnormally: boom"), LogReasonUnexpectedFail},
		{"ctx canceled", context.Canceled, LogReasonUnexpectedFail},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			jg := &fakeJournal{results: []journalResult{{err: tc.err}}}
			gw := &fakeGateway{}
			svc := newTestServiceJ(gw, jg, &fakeRecorder{})
			_, err := svc.Logs(context.Background(), admin, "nginx.service", "", "")
			wantSVC(t, err, "SVC_009")
			var ec *errcode.Error
			if !errors.As(err, &ec) || ec.Message() != "服务日志读取失败" {
				t.Fatalf("SVC_009 message = %v", err)
			}
			d, ok := ec.Data().(LogUnavailableData)
			if !ok || d.Reason != tc.want {
				t.Fatalf("data.reason = %+v, want %q", ec.Data(), tc.want)
			}
		})
	}
}

// ---- canViewLogs 投影（list/detail 按会话角色）----

// TestListAndDetailCanViewLogsProjection list/detail 的 canViewLogs 随会话角色
// 而异（v1.2 D-12⑥：同一单元两角色取值可不同；服务端权威计算）。
func TestListAndDetailCanViewLogsProjection(t *testing.T) {
	gw := &fakeGateway{list: []sysd.UnitSnapshot{
		{Name: "dougong-app-web.service", UnitType: "service", ActiveState: "active", SubState: "running", EnabledState: "enabled"},
		{Name: "nginx.service", UnitType: "service", ActiveState: "active", SubState: "running", EnabledState: "enabled"},
	}}
	svc := newTestServiceJ(gw, refusingJournal{}, &fakeRecorder{})
	admin := testActor
	ro := &authsvc.Identity{UserID: 8, Username: "watcher", Role: RoleReadonly}

	adminList, err := svc.List(context.Background(), admin, "", "")
	if err != nil {
		t.Fatalf("admin list: %v", err)
	}
	roList, err := svc.List(context.Background(), ro, "", "")
	if err != nil {
		t.Fatalf("readonly list: %v", err)
	}
	for name, want := range map[string]bool{"nginx.service": true, "dougong-app-web.service": true} {
		if it := findItem(adminList.Items, name); it == nil || it.CanViewLogs != want {
			t.Fatalf("admin canViewLogs(%s) 错位: %+v", name, it)
		}
	}
	if it := findItem(roList.Items, "nginx.service"); it == nil || !it.CanViewLogs {
		t.Fatalf("readonly canViewLogs(nginx) = false, want true: %+v", it)
	}
	if it := findItem(roList.Items, "dougong-app-web.service"); it == nil || it.CanViewLogs {
		t.Fatalf("readonly canViewLogs(app) = true, want false: %+v", it)
	}

	d, err := svc.Detail(context.Background(), ro, "dougong-app-web.service")
	if err != nil {
		t.Fatalf("readonly detail: %v", err)
	}
	if d.CanViewLogs {
		t.Fatalf("readonly detail canViewLogs = true, want false: %+v", d)
	}
	d, err = svc.Detail(context.Background(), admin, "dougong-app-web.service")
	if err != nil || !d.CanViewLogs {
		t.Fatalf("admin detail canViewLogs: %+v (%v)", d, err)
	}
}

// findItem 按名称取 list 条目。
func findItem(items []UnitListItem, name string) *UnitListItem {
	for i := range items {
		if items[i].Name == name {
			return &items[i]
		}
	}
	return nil
}

// validationField 提取 AUTH_012 错误的 data.fields[0].field（R-14 字段级提示）。
func validationField(t *testing.T, err error) string {
	t.Helper()
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatalf("err = %v, want errcode", err)
	}
	vd, ok := ec.Data().(errcode.ValidationData)
	if !ok || len(vd.Fields) == 0 {
		t.Fatalf("AUTH_012 data 无 fields: %+v", ec.Data())
	}
	return vd.Fields[0].Field
}

// TestLogCursorPatternChars 游标正则（api §3.4 LOG_CURSOR_PATTERN 逐字口径）：
// 真实形态 s=…;i=…;m=…;t=…;e=… 放行；空白/控制字符/超长拒绝；上限 512。
func TestLogCursorPatternChars(t *testing.T) {
	okCursor := "s=06d5b1e2cf2d4b8a9f0e1d2c3b4a5f6e;i=12ab;m=ab;i=cd;t=5f;e=0"
	if e := guardLogCursor(okCursor); e != nil {
		t.Fatalf("合法游标被拒: %v", e)
	}
	for _, bad := range []string{"", "s=1 i=2", "s=1;i=2\n", "s=1;i=2;ｍ=3", strings.Repeat("a", 513)} {
		if e := guardLogCursor(bad); e == nil {
			t.Fatalf("非法游标 %q 未被拒", bad)
		} else {
			wantSVC(t, e, "AUTH_012")
		}
	}
	// 恰好 512 字符放行（上限含）。
	if e := guardLogCursor(strings.Repeat("a", 512)); e != nil {
		t.Fatalf("512 字符游标应放行: %v", e)
	}
}

// TestLogTailOptions 档位常量（api §3.4 LOG_TAIL_OPTIONS = 200,500,1000，
// 缺省 200）。
func TestLogTailOptions(t *testing.T) {
	if LogTailDefault != 200 {
		t.Fatalf("LogTailDefault = %d, want 200", LogTailDefault)
	}
	if len(LogTailOptions) != 3 || LogTailOptions[0] != 200 || LogTailOptions[1] != 500 || LogTailOptions[2] != 1000 {
		t.Fatalf("LogTailOptions = %v, want [200 500 1000]", LogTailOptions)
	}
	for _, v := range LogTailOptions {
		if e := guardLogLines(v); e != nil {
			t.Fatalf("档位 %d 被拒: %v", v, e)
		}
	}
	for _, v := range []int{0, 1, 100, 201, 999, 1001, -200} {
		if e := guardLogLines(v); e == nil {
			t.Fatalf("非档位 %d 未被拒", v)
		} else {
			wantSVC(t, e, "AUTH_012")
		}
	}
}
