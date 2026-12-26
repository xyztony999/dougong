package monitoring

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/notifyx"
	monsvc "github.com/dougong/dougong/backend/internal/service/monitoring"
)

// fakeNotifier 测试通知适配器（只记录调用，不出网）。
type fakeNotifier struct{ calls int }

func (f *fakeNotifier) Send(_ context.Context, _ notifyx.Channel, _ notifyx.Message) (int, error) {
	f.calls++
	return 200, nil
}

// fakePrioritySetter 测试优先级设置器（不真调 setpriority）。
type fakePrioritySetter struct{ calls int }

func (f *fakePrioritySetter) SetPriority(int32, int) error { f.calls++; return nil }

// TestV15RoutesRolesAndFlow 覆盖 v1.5 增量接口的权限矩阵（两角色 / admin+CSRF）与
// 主要业务流（保留设置、进程优先级、通知渠道 CRUD + 测试消息 + 发送记录）。
func TestV15RoutesRolesAndFlow(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)
	createReadonly(t, app, admin)
	ro := login(t, app, "watcher")
	notif := &fakeNotifier{}
	setter := &fakePrioritySetter{}
	app.svc.SetNotifier(notif)
	app.svc.SetPrioritySetter(setter)
	app.svc.SetDataDir(t.TempDir())

	// 未登录 → AUTH_001。
	for _, p := range []string{"/monitoring/history/retention", "/monitoring/notify-channel/list", "/monitoring/notify-log/list"} {
		wantCode(t, get(t, app, p, nil), "AUTH_001")
	}

	// readonly：查看类两角色可读；变更类 POST 越界 → AUTH_008。
	for _, tc := range []struct{ path, want string }{
		{"/monitoring/history/retention", "0"},
		{"/monitoring/notify-channel/list", "0"},
		{"/monitoring/notify-log/list", "0"},
		{"/monitoring/notify-channel/detail?channelId=999", "MON_009"},
		{"/monitoring/notify-channel/detail?channelId=abc", "AUTH_012"},
		{"/monitoring/metrics/history?window=last_7d&dimension=cpu&device=sda", "MON_003"},
		{"/monitoring/metrics/history?window=last_7d&dimension=disk&device=nope", "AUTH_012"},
		{"/monitoring/metrics/history?window=last_7d&dimension=cpu", "0"},
	} {
		wantCode(t, get(t, app, tc.path, &ro), tc.want)
	}
	for _, p := range []string{
		"/monitoring/history/retention-update", "/monitoring/process/priority",
		"/monitoring/notify-channel/create", "/monitoring/notify-channel/update",
		"/monitoring/notify-channel/delete", "/monitoring/notify-channel/test",
	} {
		wantCode(t, put(t, app, p, ro, `{}`), "AUTH_008")
	}

	// 写接口缺 CSRF → AUTH_003。
	wantCode(t, postNoCSRF(t, app, "/monitoring/history/retention-update", admin, `{"retentionDays":7}`), "AUTH_003")
	wantCode(t, postNoCSRF(t, app, "/monitoring/notify-channel/create", admin, `{}`), "AUTH_003")

	// 保留设置：默认 30 天 + devices:{disk,net}（W-01）；非法值 AUTH_012；修改成功并回显。
	env := get(t, app, "/monitoring/history/retention", &admin)
	wantCode(t, env, "0")
	var ret monsvc.RetentionData
	if err := json.Unmarshal(env.Data, &ret); err != nil || ret.RetentionDays != 30 || ret.Devices.Disk == nil || ret.Devices.Net == nil || ret.LastCleanupInfo != nil {
		t.Fatalf("retention = %+v err=%v raw=%s", ret, err, env.Data)
	}
	wantCode(t, put(t, app, "/monitoring/history/retention-update", admin, `{"retentionDays":6}`), "AUTH_012")
	wantCode(t, put(t, app, "/monitoring/history/retention-update", admin, `{"retentionDays":"7"}`), "AUTH_012")
	env = put(t, app, "/monitoring/history/retention-update", admin, `{"retentionDays":7}`)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"retentionDays":7`) {
		t.Fatalf("retention-update data = %s", env.Data)
	}

	// 进程优先级：pid ≤ 1 → MON_012；nice 越界 → AUTH_012；成功 → data {pid,nice,niceBefore}。
	env = put(t, app, "/monitoring/process/priority", admin, `{"pid":1,"nice":5}`)
	wantCode(t, env, "MON_012")
	wantCode(t, put(t, app, "/monitoring/process/priority", admin, `{"pid":4321,"nice":20}`), "AUTH_012")
	env = put(t, app, "/monitoring/process/priority", admin, `{"pid":4321,"nice":10}`)
	wantCode(t, env, "0")
	if setter.calls != 1 || !strings.Contains(string(env.Data), `"nice":10`) || !strings.Contains(string(env.Data), `"niceBefore":null`) {
		t.Fatalf("priority data = %s setter.calls=%d", env.Data, setter.calls)
	}

	// 通知渠道：非 https → AUTH_012；创建 → {id}；清单不回显机密；测试消息写记录。
	wantCode(t, put(t, app, "/monitoring/notify-channel/create", admin,
		`{"name":"bad","type":"webhook","config":{"url":"http://hook.example.com/x"}}`), "AUTH_012")
	env = put(t, app, "/monitoring/notify-channel/create", admin,
		`{"name":"ops-hook","type":"webhook","config":{"url":"https://hook.example.com/x"},"secret":{"headers":{"Authorization":"Bearer top-secret-token"}}}`)
	wantCode(t, env, "0")
	var created monsvc.NotifyChannelIDData
	if err := json.Unmarshal(env.Data, &created); err != nil || created.ID == 0 {
		t.Fatalf("create data = %s", env.Data)
	}
	env = get(t, app, "/monitoring/notify-channel/list", &ro)
	wantCode(t, env, "0")
	if strings.Contains(string(env.Data), "top-secret-token") || !strings.Contains(string(env.Data), `"secretSet":true`) {
		t.Fatalf("channel list leaked or missing secretSet: %s", env.Data)
	}
	env = put(t, app, "/monitoring/notify-channel/test", admin, `{"channelId":`+jsonInt(created.ID)+`}`)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"success":true`) || notif.calls != 1 {
		t.Fatalf("test data = %s calls=%d", env.Data, notif.calls)
	}
	env = put(t, app, "/monitoring/notify-channel/update", admin,
		`{"channelId":`+jsonInt(created.ID)+`,"name":"ops-hook-2","enabled":false,"config":{"url":"https://hook.example.com/x"}}`)
	wantCode(t, env, "0")
	env = get(t, app, "/monitoring/notify-log/list?kind=test&status=success", &ro)
	wantCode(t, env, "0")
	var logs monsvc.NotifyLogListData
	if err := json.Unmarshal(env.Data, &logs); err != nil || logs.Total != 1 || len(logs.Items) != 1 || logs.Items[0].Kind != "test" || logs.Items[0].ChannelDeleted {
		t.Fatalf("notify logs = %+v err=%v raw=%s", logs, err, env.Data)
	}
	wantCode(t, get(t, app, "/monitoring/notify-log/list?status=ok", &ro), "AUTH_012")
	env = put(t, app, "/monitoring/notify-channel/delete", admin, `{"channelId":`+jsonInt(created.ID)+`}`)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"channelId":`) {
		t.Fatalf("delete data = %s", env.Data)
	}
	env = get(t, app, "/monitoring/notify-log/list", &ro)
	if err := json.Unmarshal(env.Data, &logs); err != nil || logs.Total != 1 || !logs.Items[0].ChannelDeleted {
		t.Fatalf("notify logs after delete = %+v raw=%s", logs, env.Data)
	}
}

func jsonInt(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
