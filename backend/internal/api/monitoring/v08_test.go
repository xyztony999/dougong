package monitoring

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	monsvc "github.com/dougong/dougong/backend/internal/service/monitoring"
)

// recordingSignal 假进程：测试只记录调用，不向操作系统发信号。
type recordingSignal struct {
	calls []string
}

func (r *recordingSignal) Signal(_ context.Context, _ int32, kind string) error {
	r.calls = append(r.calls, kind)
	return nil
}

func TestV08AlertsAndProcessSignal(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)
	createReadonly(t, app, admin)
	ro := login(t, app, "watcher")
	sig := &recordingSignal{}
	app.svc.SetProcessSignaler(sig)

	wantCode(t, get(t, app, "/monitoring/alert/rules", nil), "AUTH_001")
	wantCode(t, get(t, app, "/monitoring/alerts", nil), "AUTH_001")

	env := put(t, app, "/monitoring/alert/rule/create", admin,
		`{"metric":"cpu","threshold":90,"durationMinutes":1,"enabled":true}`)
	wantCode(t, env, "0")
	var created monsvc.AlertRuleData
	if err := json.Unmarshal(env.Data, &created); err != nil || created.ID == 0 || created.Metric != "cpu" || !created.Enabled {
		t.Fatalf("created = %+v err %v", created, err)
	}

	for _, sess := range []session{admin, ro} {
		env = get(t, app, "/monitoring/alert/rules", &sess)
		wantCode(t, env, "0")
		var list monsvc.AlertRuleList
		if err := json.Unmarshal(env.Data, &list); err != nil || len(list.Rules) != 1 {
			t.Fatalf("rules = %+v err %v", list, err)
		}
	}

	wantCode(t, put(t, app, "/monitoring/alert/rule/create", ro,
		`{"metric":"mem","threshold":80,"durationMinutes":1,"enabled":true}`), "AUTH_008")
	wantCode(t, postNoCSRF(t, app, "/monitoring/alert/rule/create", admin,
		`{"metric":"mem","threshold":80,"durationMinutes":1,"enabled":true}`), "AUTH_003")
	wantCode(t, put(t, app, "/monitoring/alert/rule/create", admin,
		`{"metric":"net","threshold":10,"durationMinutes":1,"enabled":true}`), "AUTH_012")

	base := time.Date(2026, 12, 16, 8, 0, 0, 0, time.UTC)
	high := 95.0
	app.svc.EvaluateAlerts(context.Background(), monsvc.Sample{TS: base, CPUTotal: &high})
	app.svc.EvaluateAlerts(context.Background(), monsvc.Sample{TS: base.Add(time.Minute), CPUTotal: &high})
	env = get(t, app, "/monitoring/alerts", &ro)
	wantCode(t, env, "0")
	var alerts monsvc.AlertsData
	if err := json.Unmarshal(env.Data, &alerts); err != nil || len(alerts.Active) != 1 {
		t.Fatalf("alerts = %+v err %v raw %s", alerts, err, env.Data)
	}
	if alerts.Active[0].Message == "" {
		t.Fatal("active alert missing message")
	}

	low := 1.0
	app.svc.EvaluateAlerts(context.Background(), monsvc.Sample{TS: base.Add(2 * time.Minute), CPUTotal: &low})
	env = get(t, app, "/monitoring/alerts", &admin)
	if err := json.Unmarshal(env.Data, &alerts); err != nil || len(alerts.Active) != 0 || len(alerts.Events) < 2 {
		t.Fatalf("resolved = %+v err %v", alerts, err)
	}

	wantCode(t, put(t, app, "/monitoring/alert/rule/update", admin,
		`{"id":`+itoa(created.ID)+`,"metric":"cpu","threshold":90,"durationMinutes":1,"enabled":false}`), "0")
	wantCode(t, put(t, app, "/monitoring/alert/rule/delete", admin, `{"id":99999}`), "MON_005")
	wantCode(t, put(t, app, "/monitoring/alert/rule/delete", admin, `{"id":`+itoa(created.ID)+`}`), "0")

	wantCode(t, put(t, app, "/monitoring/process/signal", ro, `{"pid":424242,"signal":"term"}`), "AUTH_008")
	wantCode(t, put(t, app, "/monitoring/process/signal", admin, `{"pid":1,"signal":"term"}`), "MON_006")
	self := os.Getpid()
	wantCode(t, put(t, app, "/monitoring/process/signal", admin, `{"pid":`+itoa(int64(self))+`,"signal":"kill"}`), "MON_006")
	if len(sig.calls) != 0 {
		t.Fatalf("protected pid must not signal, calls=%v", sig.calls)
	}
	env = put(t, app, "/monitoring/process/signal", admin, `{"pid":424242,"signal":"term"}`)
	wantCode(t, env, "0")
	var sigData monsvc.SignalData
	if err := json.Unmarshal(env.Data, &sigData); err != nil || sigData.PID != 424242 || sigData.Signal != "term" {
		t.Fatalf("signal data = %+v err %v", sigData, err)
	}
	env = put(t, app, "/monitoring/process/signal", admin, `{"pid":424242,"signal":"kill"}`)
	wantCode(t, env, "0")
	if len(sig.calls) != 2 || sig.calls[0] != "term" || sig.calls[1] != "kill" {
		t.Fatalf("calls = %v", sig.calls)
	}
	wantCode(t, put(t, app, "/monitoring/process/signal", admin, `{"pid":424242,"signal":"hup"}`), "AUTH_012")

	env = get(t, app, "/auth/audit-log/list?action=process_signal", &admin)
	wantCode(t, env, "0")
	var auditList struct {
		Items []struct {
			Action string `json:"action"`
			Result string `json:"result"`
		} `json:"items"`
		Total int64 `json:"total"`
	}
	if err := json.Unmarshal(env.Data, &auditList); err != nil {
		t.Fatalf("audit decode: %v", err)
	}
	if auditList.Total < 2 {
		t.Fatalf("process_signal audits = %d", auditList.Total)
	}
	success := 0
	for _, item := range auditList.Items {
		if item.Action == "process_signal" && item.Result == "success" {
			success++
		}
	}
	if success < 2 {
		t.Fatalf("success audits = %d items %+v", success, auditList.Items)
	}
}

func postNoCSRF(t *testing.T, app *testApp, path string, sess session, body string) envelope {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, app.ts.URL+path, bytes.NewReader([]byte(body)))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", authsvc.SessionCookieName+"="+sess.cookie)
	req.Header.Set("Origin", app.ts.URL)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("post %s: %v", path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("decode %s: %v (body=%s)", path, err, raw)
	}
	return env
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
