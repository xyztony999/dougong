package dockermgmt

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/dockerx"
	auditsvc "github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	dockersvc "github.com/dougong/dougong/backend/internal/service/dockermgmt"
	"github.com/dougong/dougong/backend/internal/service/terminal"
	"github.com/gorilla/websocket"
)

// v07_terminal_test.go 是容器内终端两端点（v1.3 C7）的 HTTP/WS 全栈测试：
// 预检走 HTTP 包络（校验链错误码对用户可见）、通道走 TerminalHandshakeGuard
// 复用（Origin → Cookie → admin）与 ready 帧契约（identity.source=
// container_exec、limits 五字段全量、target 承载对象）。

// fakeTermExec 是 dockersvc.TerminalExecGateway 替身（与 service 层 fakeExec
// 同形，命名区分于本包既有替身）。
type fakeTermExec struct {
	mu        sync.Mutex
	detail    dockerx.ContainerDetail
	detailErr error
	shell     string
	shellErr  error
	handle    dockerx.ExecHandle
	attachErr error
}

func (f *fakeTermExec) InspectContainer(context.Context, string) (dockerx.ContainerDetail, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.detail, f.detailErr
}

func (f *fakeTermExec) ProbeShell(context.Context, string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.shell, f.shellErr
}

func (f *fakeTermExec) AttachShell(context.Context, string, string) (dockerx.ExecHandle, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.attachErr != nil {
		return nil, f.attachErr
	}
	return f.handle, nil
}

// liveHandle 是「运行中」交互通道替身：Read 阻塞至 Close（流随 Kill 关闭）；
// Inspect 以关闭状态派生 running。
type liveHandle struct {
	closed chan struct{}
	once   sync.Once
}

func newLiveHandle() *liveHandle { return &liveHandle{closed: make(chan struct{})} }

func (h *liveHandle) Read(p []byte) (int, error) {
	<-h.closed
	return 0, io.EOF
}

func (h *liveHandle) Write(p []byte) error        { return nil }
func (h *liveHandle) Resize(uint16, uint16) error { return nil }

func (h *liveHandle) Inspect() (bool, int, error) {
	select {
	case <-h.closed:
		return false, 0, nil
	default:
		return true, 0, nil
	}
}

func (h *liveHandle) Close() error {
	h.once.Do(func() { close(h.closed) })
	return nil
}

// newTerminalTestApp 构造带容器内终端的测试应用（真实 terminal.Service——
// 托管会话治理与合并计数走真链路；返回 termRec 供开合审计断言）。
func newTerminalTestApp(t *testing.T, exec *fakeTermExec) (*testApp, *terminal.Service, *termRec) {
	t.Helper()
	rec := &termRec{}
	termSvc := terminal.New(stubHostPty{}, stubHostUsers{}, rec, stubHostVerifier{}, nil, time.Now)
	app := newTestApp(t,
		dockersvc.WithTerminalExec(exec),
		dockersvc.WithTerminalHost(termSvc))
	return app, termSvc, rec
}

// termRec 是终端两段审计的记录替身（独立于本包 countingRecorder——后者绑定
// 真库审计服务，终端路径需要零依赖记录）。
type termRec struct {
	mu      sync.Mutex
	entries []auditsvc.Entry
}

func (r *termRec) Record(_ context.Context, e auditsvc.Entry) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.entries = append(r.entries, e)
	return nil
}

func (r *termRec) actions() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.entries))
	for _, e := range r.entries {
		out = append(out, e.Action)
	}
	return out
}

type stubHostPty struct{}

func (stubHostPty) Spawn(context.Context, terminal.RunIdentity) (terminal.PtyHandle, error) {
	return nil, fmt.Errorf("host pty not used")
}
func (stubHostPty) CurrentUser(context.Context) (string, error) { return "dougong", nil }

type stubHostUsers struct{}

func (stubHostUsers) ListLoginShellUsers(context.Context) ([]terminal.SystemUser, error) {
	return nil, nil
}
func (stubHostUsers) Get(context.Context, string) (terminal.SystemUser, bool) {
	return terminal.SystemUser{}, false
}

type stubHostVerifier struct{}

func (stubHostVerifier) VerifyWs(context.Context, string) (int64, string, error) {
	return 1, "admin", nil
}

func runningExecDetail(id string) dockerx.ContainerDetail {
	return dockerx.ContainerDetail{ContainerID: id, Name: "alpha", State: "running",
		RunUser: "root", StartedAt: time.Now(), StartedAtOK: true}
}

// dialTerminal 以会话 Cookie + 同源 Origin 拨号容器内终端通道。
func dialTerminal(t *testing.T, app *testApp, sess *session, query string) (*websocket.Conn, *http.Response, error) {
	t.Helper()
	header := http.Header{}
	if sess != nil {
		header.Set("Cookie", authsvc.SessionCookieName+"="+sess.cookie)
	}
	header.Set("Origin", app.ts.URL)
	u := "ws" + strings.TrimPrefix(app.ts.URL, "http") + "/docker/container/terminal-connect" + query
	return websocket.DefaultDialer.Dial(u, header)
}

func newTermExec() *fakeTermExec {
	return &fakeTermExec{detail: runningExecDetail("c1"), shell: "bash", handle: newLiveHandle()}
}

// TestTerminalCheckRoute 预检路由（admin 专属；校验链错误码走 HTTP 包络）。
func TestTerminalCheckRoute(t *testing.T) {
	exec := newTermExec()
	app, _, _ := newTerminalTestApp(t, exec)
	admin := initWizardAndLogin(t, app)

	// 缺 containerId → DK_001。
	env := doGet(t, app, "/docker/container/terminal-check", &admin)
	wantCode(t, env, "DK_001")
	// 不存在 → DK_003（fake 按 ErrNotFound 包装——与 dockerx.sdkError 同构）。
	exec.mu.Lock()
	exec.detailErr = fmt.Errorf("%w: container inspect: No such container: nope", dockerx.ErrNotFound)
	exec.mu.Unlock()
	env = doGet(t, app, "/docker/container/terminal-check?containerId=nope", &admin)
	wantCode(t, env, "DK_003")
	exec.mu.Lock()
	exec.detailErr = nil
	exec.mu.Unlock()
	// 非 running → DK_004（data.action=terminal）。
	exec.mu.Lock()
	exec.detail = dockerx.ContainerDetail{ContainerID: "c1", Name: "alpha", State: "paused", RunUser: "root"}
	exec.mu.Unlock()
	env = doGet(t, app, "/docker/container/terminal-check?containerId=c1", &admin)
	wantCode(t, env, "DK_004")
	if !strings.Contains(string(env.Data), `"action":"terminal"`) {
		t.Fatalf("DK_004 data 应含 action=terminal: %s", env.Data)
	}
	// 无可用 shell → DK_033（data.candidates=[bash sh]）。
	exec.mu.Lock()
	exec.detail = runningExecDetail("c1")
	exec.shellErr = dockerx.ErrNoShell
	exec.mu.Unlock()
	env = doGet(t, app, "/docker/container/terminal-check?containerId=c1", &admin)
	wantCode(t, env, "DK_033")
	if !strings.Contains(string(env.Data), `"candidates":["bash","sh"]`) {
		t.Fatalf("DK_033 data 应含候选顺序: %s", env.Data)
	}
	// 成功：载荷形状（containerId/name/state/shell/runUser/concurrent/generatedAt）。
	exec.mu.Lock()
	exec.shellErr = nil
	exec.mu.Unlock()
	env = doGet(t, app, "/docker/container/terminal-check?containerId=c1", &admin)
	wantCode(t, env, "0")
	var data struct {
		ContainerID string `json:"containerId"`
		Name        string `json:"name"`
		State       string `json:"state"`
		Shell       string `json:"shell"`
		RunUser     string `json:"runUser"`
		Concurrent  struct {
			Limit   int `json:"limit"`
			Current int `json:"current"`
		} `json:"concurrent"`
		GeneratedAt string `json:"generatedAt"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode: %v (%s)", err, env.Data)
	}
	if data.ContainerID != "c1" || data.Name != "alpha" || data.State != "running" ||
		data.Shell != "bash" || data.RunUser != "root" ||
		data.Concurrent.Limit != 5 || data.Concurrent.Current != 0 || data.GeneratedAt == "" {
		t.Fatalf("预检载荷 = %+v", data)
	}
}

// TestTerminalCheckReadonlyBoundary readonly 越界预检 → AUTH_008（ADR-018
// 禁 Web 终端容器侧同判；无界面入口 + 边界拒绝）。
func TestTerminalCheckReadonlyBoundary(t *testing.T) {
	app, _, _ := newTerminalTestApp(t, newTermExec())
	admin := initWizardAndLogin(t, app)
	readonly := loginReadonly(t, app, admin)
	env := doGet(t, app, "/docker/container/terminal-check?containerId=c1", &readonly)
	wantCode(t, env, "AUTH_008")
}

// TestTerminalConnectHandshake 通道握手：readonly 拒（403 AUTH_008）→ 缺
// Origin 拒（403 AUTH_003）→ 非 running 拒（400 DK_004）→ admin 成功（ready
// 帧：identity.source=container_exec / limits 五字段 / target）。
func TestTerminalConnectHandshake(t *testing.T) {
	exec := newTermExec()
	app, _, rec := newTerminalTestApp(t, exec)
	admin := initWizardAndLogin(t, app)
	readonly := loginReadonly(t, app, admin)

	// readonly：角色判定拒绝（升级前 HTTP 语义）。
	if _, resp, err := dialTerminal(t, app, &readonly, "?containerId=c1"); err == nil {
		t.Fatal("readonly 握手应被拒绝")
	} else if resp == nil || resp.StatusCode != 403 {
		t.Fatalf("readonly status = %v, want 403", resp)
	} else {
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if !strings.Contains(string(raw), "AUTH_008") {
			t.Fatalf("readonly 拒绝包络 = %s, want AUTH_008", raw)
		}
	}
	// 缺 Origin：AUTH_003。
	header := http.Header{}
	header.Set("Cookie", authsvc.SessionCookieName+"="+admin.cookie)
	u := "ws" + strings.TrimPrefix(app.ts.URL, "http") + "/docker/container/terminal-connect?containerId=c1"
	if _, resp, err := websocket.DefaultDialer.Dial(u, header); err == nil {
		t.Fatal("缺 Origin 握手应被拒绝")
	} else if resp == nil || resp.StatusCode != 403 {
		t.Fatalf("缺 Origin status = %v, want 403", resp)
	} else {
		resp.Body.Close()
	}
	// 非 running：DK_004（校验链升级前拒绝）。
	exec.mu.Lock()
	exec.detail = dockerx.ContainerDetail{ContainerID: "c1", Name: "alpha", State: "stopped", RunUser: "root"}
	exec.mu.Unlock()
	if _, resp, err := dialTerminal(t, app, &admin, "?containerId=c1"); err == nil {
		t.Fatal("非 running 握手应被拒绝")
	} else if resp.StatusCode != 400 {
		t.Fatalf("非 running status = %d, want 400", resp.StatusCode)
	} else {
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if !strings.Contains(string(raw), "DK_004") {
			t.Fatalf("拒绝包络 = %s, want DK_004", raw)
		}
	}
	exec.mu.Lock()
	exec.detail = runningExecDetail("c1")
	exec.mu.Unlock()

	// 成功：ready 帧契约。
	conn, resp, err := dialTerminal(t, app, &admin, "?containerId=c1")
	if err != nil {
		t.Fatalf("dial: %v (resp=%v)", err, resp)
	}
	defer conn.Close()
	_, raw, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("ready frame: %v", err)
	}
	var frame struct {
		Type string `json:"type"`
		Data struct {
			SessionID string `json:"sessionId"`
			Identity  struct {
				Source  string `json:"source"`
				RunUser string `json:"runUser"`
			} `json:"identity"`
			Limits struct {
				MaxConcurrent      int `json:"maxConcurrent"`
				IdleTimeoutSeconds int `json:"idleTimeoutSeconds"`
				HardLimitSeconds   int `json:"hardLimitSeconds"`
				IdleWarnSeconds    int `json:"idleWarnSeconds"`
				PasteConfirm       struct {
					MaxLines int `json:"maxLines"`
					MaxChars int `json:"maxChars"`
				} `json:"pasteConfirm"`
			} `json:"limits"`
			Target struct {
				Kind  string `json:"kind"`
				ID    string `json:"id"`
				Name  string `json:"name"`
				Shell string `json:"shell"`
			} `json:"target"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &frame); err != nil {
		t.Fatalf("ready decode: %v (%s)", err, raw)
	}
	if frame.Type != "ready" {
		t.Fatalf("首帧类型 = %s, want ready", frame.Type)
	}
	if frame.Data.Identity.Source != "container_exec" || frame.Data.Identity.RunUser != "root" {
		t.Fatalf("identity = %+v", frame.Data.Identity)
	}
	lim := frame.Data.Limits
	if lim.MaxConcurrent != 5 || lim.IdleTimeoutSeconds != 1800 || lim.HardLimitSeconds != 28800 ||
		lim.IdleWarnSeconds != 300 || lim.PasteConfirm.MaxLines != 30 || lim.PasteConfirm.MaxChars != 4096 {
		t.Fatalf("limits = %+v（五字段全量下发——I-09 不因托管而裁剪）", lim)
	}
	if frame.Data.Target.Kind != "container" || frame.Data.Target.ID != "c1" ||
		frame.Data.Target.Name != "alpha" || frame.Data.Target.Shell != "bash" {
		t.Fatalf("target = %+v", frame.Data.Target)
	}
	// 建立审计已落（terminal_terminal_opened 码位由消费方 AuditProfile 指定）。
	if acts := rec.actions(); len(acts) != 1 || acts[0] != "container_terminal_opened" {
		t.Fatalf("开仓审计 = %v, want [container_terminal_opened]", acts)
	}
	// input 帧 → 容器内通道；关闭客户端 → 会话 self_close 收敛（真链路清理）。
	if err := conn.WriteMessage(websocket.TextMessage,
		[]byte(`{"type":"input","data":"aGVsbG8="}`)); err != nil {
		t.Fatalf("input: %v", err)
	}
	if err := conn.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
}

// TestTerminalConnectNoShell 握手校验链 DK_033：不升级、以 400 包络拒绝。
func TestTerminalConnectNoShell(t *testing.T) {
	exec := newTermExec()
	exec.shellErr = dockerx.ErrNoShell
	app, _, _ := newTerminalTestApp(t, exec)
	admin := initWizardAndLogin(t, app)
	if _, resp, err := dialTerminal(t, app, &admin, "?containerId=c1"); err == nil {
		t.Fatal("无 shell 握手应被拒绝")
	} else if resp.StatusCode != 400 {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	} else {
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if !strings.Contains(string(raw), "DK_033") {
			t.Fatalf("拒绝包络 = %s, want DK_033", raw)
		}
	}
}
