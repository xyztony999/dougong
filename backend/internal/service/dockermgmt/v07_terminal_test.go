package dockermgmt

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/dockerx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
	"github.com/dougong/dougong/backend/internal/service/terminal"
)

// v07_terminal_test.go 是容器内终端（v1.3 C7）的服务层测试：ExecPty 适配语义
//（Kill 幂等 / Wait 语义表 / ExitStatus / ErrExitStatusUnavailable）、D-22
// 断开归因闭包、握手前校验链（DK_001→003→004→TERM_001→DK_033/034）与
// TerminalConnect 消费 TerminalSessionHost（合并计数 / 两段审计 / I-13 回收）。
// docker daemon 交互以 fake TerminalExecGateway 注入，不出本包单测边界。

// ---------- 替身 ----------

// fakeExec 实现 TerminalExecGateway（InspectContainer / ProbeShell /
// AttachShell 可编程）。
type fakeExec struct {
	mu        sync.Mutex
	detail    dockerx.ContainerDetail
	detailErr error
	shell     string
	shellErr  error
	handle    dockerx.ExecHandle
	attachErr error
	attachID  string
}

func (f *fakeExec) InspectContainer(context.Context, string) (dockerx.ContainerDetail, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.detail, f.detailErr
}

func (f *fakeExec) ProbeShell(context.Context, string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.shell, f.shellErr
}

func (f *fakeExec) AttachShell(context.Context, string, string) (dockerx.ExecHandle, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.attachErr != nil {
		return nil, f.attachErr
	}
	f.attachID = f.attachID + "+" // 记录通道建立次数
	return f.handle, nil
}

func (f *fakeExec) attachCalls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.attachID)
}

// fakeHandle 实现 dockerx.ExecHandle（可编程 Kill/Wait/Inspect 行为，承载
// ExecPty 语义表与归因测试）。
type fakeHandle struct {
	mu sync.Mutex
	// read 行为：readData 逐段返回后 readErr 终结；readGate 非空时 Read 阻塞
	//（容器暂停态——流不结束）直至其关闭。
	readData [][]byte
	readErr  error
	readGate chan struct{}
	// inspect 行为队列：每次弹出一项；耗尽后取 last。
	inspectSeq []inspectResult
	last       inspectResult
	// closeWaitKill：Close 后 unblock（Wait 排空立即结束——流已关）。
	closeErr   error
	closeCalls int
	closed     chan struct{}
}

type inspectResult struct {
	running bool
	code    int
	err     error
}

func (h *fakeHandle) Read(p []byte) (int, error) {
	h.mu.Lock()
	if len(h.readData) > 0 {
		data := h.readData[0]
		h.readData = h.readData[1:]
		h.mu.Unlock()
		n := copy(p, data)
		return n, nil
	}
	gate := h.readGate
	h.mu.Unlock()
	if gate != nil {
		<-gate // 容器暂停：流不结束，阻塞直至恢复/停止/Kill 关流
		h.mu.Lock()
		gate = nil
		h.mu.Unlock()
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	return 0, h.readErr
}

func (h *fakeHandle) Write([]byte) error { return nil }

func (h *fakeHandle) Resize(uint16, uint16) error { return nil }

func (h *fakeHandle) Inspect() (bool, int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.inspectSeq) > 0 {
		r := h.inspectSeq[0]
		h.inspectSeq = h.inspectSeq[1:]
		h.last = r
		return r.running, r.code, r.err
	}
	return h.last.running, h.last.code, h.last.err
}

func (h *fakeHandle) Close() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closeCalls++
	if h.closed != nil {
		select {
		case <-h.closed:
		default:
			close(h.closed)
		}
	}
	return h.closeErr
}

func (h *fakeHandle) closeCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.closeCalls
}

// newRunningHandle 流立即 EOF、exec 已结束（running=false，exit 0）。
func newRunningHandle() *fakeHandle {
	return &fakeHandle{readErr: io.EOF, last: inspectResult{running: false, code: 0}}
}

// recStub 是审计替身（记录动作码序列；failOpen 模拟建立审计写入失败）。
type recStub struct {
	mu      sync.Mutex
	entries []audit.Entry
	failN   int
}

func (r *recStub) Record(_ context.Context, e audit.Entry) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failN > 0 {
		r.failN--
		return errors.New("audit unavailable (stub)")
	}
	r.entries = append(r.entries, e)
	return nil
}

func (r *recStub) actions() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.entries))
	for _, e := range r.entries {
		out = append(out, e.Action)
	}
	return out
}

// newTerminalSvc 构造真实终端服务（pty/users 替身仅在主机终端路径使用；验证
// 契约放行——托管会话路径不触达）。
func newTerminalSvc(rec *recStub) *terminal.Service {
	return terminal.New(stubPtyGW{}, stubUserDir{}, rec, stubVerifier{}, nil, time.Now)
}

type stubPtyGW struct{}

func (stubPtyGW) Spawn(context.Context, terminal.RunIdentity) (terminal.PtyHandle, error) {
	return nil, errors.New("host pty not used in hosted tests")
}
func (stubPtyGW) CurrentUser(context.Context) (string, error) { return "dougong", nil }

type stubUserDir struct{}

func (stubUserDir) ListLoginShellUsers(context.Context) ([]terminal.SystemUser, error) {
	return nil, nil
}
func (stubUserDir) Get(context.Context, string) (terminal.SystemUser, bool) {
	return terminal.SystemUser{}, false
}

type stubVerifier struct{}

func (stubVerifier) VerifyWs(context.Context, string) (int64, string, error) {
	return 7, "admin", nil
}

// newTermService 组装被测 docker 服务（复用 service_test.go 的 fakeGateway，
// 仅 ProbeDaemon 放行；comp/rec 对终端路径无涉）。
func newTermService(exec *fakeExec, host *terminal.Service) *Service {
	return New(&fakeGateway{probe: availableInfo()}, nil, nil,
		WithTerminalExec(exec), WithTerminalHost(host))
}

// ---------- ExecPty 语义表（api-docker-mgmt.md §4.4.5） ----------

// TestExecPtyWaitNormalExit 命令行正常退出：流结束 → Inspect 取 Running=false
// 与 ExitCode → 关闭流 → 返回 nil；ExitStatus ok=true 如实（含非 0）。
func TestExecPtyWaitNormalExit(t *testing.T) {
	h := &fakeHandle{readErr: io.EOF, last: inspectResult{running: false, code: 0}}
	e := NewExecPty(h)
	if err := e.Wait(); err != nil {
		t.Fatalf("Wait = %v, want nil", err)
	}
	if code, ok := e.ExitStatus(); !ok || code != 0 {
		t.Fatalf("ExitStatus = (%d, %v), want (0, true)", code, ok)
	}
	if h.closeCount() == 0 {
		t.Fatal("Wait 应关闭流（Close 收尾）")
	}
}

// TestExecPtyWaitNonZeroExit 如实记录非 0 退出码。
func TestExecPtyWaitNonZeroExit(t *testing.T) {
	h := &fakeHandle{readErr: io.EOF, last: inspectResult{running: false, code: 137}}
	e := NewExecPty(h)
	if err := e.Wait(); err != nil {
		t.Fatalf("Wait = %v, want nil", err)
	}
	if code, ok := e.ExitStatus(); !ok || code != 137 {
		t.Fatalf("ExitStatus = (%d, %v), want (137, true)", code, ok)
	}
}

// TestExecPtyWaitContainerDeleted 容器被删除：exec 实例随容器消亡 →
// ErrExitStatusUnavailable(container_not_found)，不伪造退出状态 0。
func TestExecPtyWaitContainerDeleted(t *testing.T) {
	h := &fakeHandle{readErr: io.EOF,
		inspectSeq: []inspectResult{{running: false, code: 0,
			err: errors.New("Error response from daemon: No such container: c1")}}}
	e := NewExecPty(h)
	err := e.Wait()
	if !errors.Is(err, ErrExitStatusUnavailable) || !strings.Contains(err.Error(), CauseContainerNotFound) {
		t.Fatalf("Wait = %v, want ErrExitStatusUnavailable(container_not_found)", err)
	}
	if _, ok := e.ExitStatus(); ok {
		t.Fatal("容器被删除时不得伪造退出状态（ok 应为 false）")
	}
}

// TestExecPtyWaitExecGone 容器被重启：exec 实例已不可查询 →
// ErrExitStatusUnavailable(exec_gone)。
func TestExecPtyWaitExecGone(t *testing.T) {
	h := &fakeHandle{readErr: io.EOF,
		inspectSeq: []inspectResult{{running: false, code: 0,
			err: errors.New("Error response from daemon: No such exec: abc")}}}
	e := NewExecPty(h)
	err := e.Wait()
	if !errors.Is(err, ErrExitStatusUnavailable) || !strings.Contains(err.Error(), CauseExecGone) {
		t.Fatalf("Wait = %v, want ErrExitStatusUnavailable(exec_gone)", err)
	}
}

// TestExecPtyWaitDaemonUnavailable daemon 不可达（流已结束但 Inspect 失败）→
// ErrExitStatusUnavailable(daemon_unavailable)。
func TestExecPtyWaitDaemonUnavailable(t *testing.T) {
	h := &fakeHandle{readErr: io.EOF,
		inspectSeq: []inspectResult{{err: errors.New("connection reset")}}}
	e := NewExecPty(h)
	err := e.Wait()
	if !errors.Is(err, ErrExitStatusUnavailable) || !strings.Contains(err.Error(), CauseDaemonUnavailable) {
		t.Fatalf("Wait = %v, want ErrExitStatusUnavailable(daemon_unavailable)", err)
	}
}

// TestExecPtyWaitPausedBlocks 容器被暂停：进程冻结而未退出、流不结束——Wait
// 持续阻塞不返回不报错；Kill 关流后立即返回（清理路径先 Kill 后 Wait）。
func TestExecPtyWaitPausedBlocks(t *testing.T) {
	gate := make(chan struct{})
	h := &fakeHandle{readGate: gate, readErr: io.EOF, closed: gate,
		inspectSeq: []inspectResult{{running: false, code: 0}}}
	e := NewExecPty(h)
	done := make(chan error, 1)
	go func() { done <- e.Wait() }()
	select {
	case err := <-done:
		t.Fatalf("暂停态 Wait 不应立即返回（got %v）", err)
	case <-time.After(80 * time.Millisecond):
	}
	// Kill（关闭流）→ Wait 立即返回。
	if err := e.Kill(); err != nil {
		t.Fatalf("Kill = %v, want nil", err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Kill 后 Wait = %v, want nil（状态可取则记录）", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Kill 后 Wait 应立即返回")
	}
}

// TestExecPtyKillIdempotent 幂等：首次终止 + 关流；其后一律空操作返回 nil；
// exec 已结束视为已终止返回 nil。
func TestExecPtyKillIdempotent(t *testing.T) {
	h := newRunningHandle() // exec 已结束：Kill 空 nil
	e := NewExecPty(h)
	for i := 0; i < 3; i++ {
		if err := e.Kill(); err != nil {
			t.Fatalf("Kill #%d = %v, want nil（幂等）", i+1, err)
		}
	}
	if h.closeCount() != 1 {
		t.Fatalf("Close 调用 %d 次, want 1（首次终止后空操作）", h.closeCount())
	}
}

// TestExecPtyKillCannotConfirm 无法确认已终止（容器暂停态：关闭流后 Inspect
// 仍报运行中）→ 返回非 nil 如实记录，不虚构「已终止」。
func TestExecPtyKillCannotConfirm(t *testing.T) {
	h := &fakeHandle{readErr: io.EOF, last: inspectResult{running: true, code: 0}}
	e := NewExecPty(h)
	if err := e.Kill(); err == nil {
		t.Fatal("Kill 应返回非 nil（Inspect 仍报运行中——无法确认已终止）")
	}
}

// TestExecPtyWaitCaches 重复调用返回与首次一致的结果（结果缓存，不重复查询）；
// 并发调用串行化。
func TestExecPtyWaitCaches(t *testing.T) {
	h := &fakeHandle{readErr: io.EOF, last: inspectResult{running: false, code: 42}}
	e := NewExecPty(h)
	first := e.Wait()
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := e.Wait(); err != first {
				t.Errorf("并发 Wait 结果与首次不一致: %v vs %v", err, first)
			}
		}()
	}
	wg.Wait()
}

// ---------- D-22 断开归因（classifyContainerEnd） ----------

func runningDetail(state string, startedAt time.Time, ok bool) dockerx.ContainerDetail {
	return dockerx.ContainerDetail{ContainerID: "c1", Name: "alpha", State: state,
		RunUser: "root", StartedAt: startedAt, StartedAtOK: ok}
}

// TestClassifyEndTargetGoneOnStopped 已停止/重启中 → target_gone。
func TestClassifyEndTargetGoneOnStopped(t *testing.T) {
	svc := newTermService(&fakeExec{detail: runningDetail("stopped", time.Now(), true)}, nil)
	reason, cause := svc.classifyContainerEnd("c1", time.Now().Add(-time.Hour))(io.EOF)
	if reason != terminal.ReasonTargetGone || cause != CauseContainerNotRunning {
		t.Fatalf("= (%s, %s), want (target_gone, container_not_running)", reason, cause)
	}
}

// TestClassifyEndTargetGoneOnNotFound 容器不存在 → target_gone（不是
// network_error——归因 ① 与复核失败 ③ 分属两类）。
func TestClassifyEndTargetGoneOnNotFound(t *testing.T) {
	exec := &fakeExec{detailErr: errWrapNotFound()}
	svc := newTermService(exec, nil)
	reason, cause := svc.classifyContainerEnd("c1", time.Now())(io.EOF)
	if reason != terminal.ReasonTargetGone || cause != CauseContainerNotFound {
		t.Fatalf("= (%s, %s), want (target_gone, container_not_found)", reason, cause)
	}
}

// TestClassifyEndRestarted 会话期间被重启（StartedAt 晚于会话建立）→
// target_gone（container_restarted）——重启后容器已在运行，只看运行态会误归
// self_close，D-22 重启区分。
func TestClassifyEndRestarted(t *testing.T) {
	established := time.Now().Add(-time.Hour)
	exec := &fakeExec{detail: runningDetail("running", time.Now(), true)}
	svc := newTermService(exec, nil)
	reason, cause := svc.classifyContainerEnd("c1", established)(io.EOF)
	if reason != terminal.ReasonTargetGone || cause != CauseContainerRestarted {
		t.Fatalf("= (%s, %s), want (target_gone, container_restarted)", reason, cause)
	}
}

// TestClassifyEndStartedBeforeSelfClose 启动时间早于会话建立 → self_close
// （shell_exit——命令行退出）。
func TestClassifyEndStartedBeforeSelfClose(t *testing.T) {
	started := time.Now().Add(-2 * time.Hour)
	exec := &fakeExec{detail: runningDetail("running", started, true)}
	svc := newTermService(exec, nil)
	reason, cause := svc.classifyContainerEnd("c1", time.Now().Add(-time.Hour))(io.EOF)
	if reason != terminal.ReasonSelfClose || cause != CauseShellExit {
		t.Fatalf("= (%s, %s), want (self_close, shell_exit)", reason, cause)
	}
}

// TestClassifyEndStrictOnEqualOrUnavailable 相等或启动时间取不到（零值/无法
// 解析）→ 从严 target_gone。
func TestClassifyEndStrictOnEqualOrUnavailable(t *testing.T) {
	at := time.Now()
	cases := []struct {
		name   string
		detail dockerx.ContainerDetail
		est    time.Time
	}{
		{"equal", runningDetail("running", at, true), at},
		{"unparseable", runningDetail("running", time.Time{}, false), at.Add(-time.Minute)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			exec := &fakeExec{detail: tc.detail}
			svc := newTermService(exec, nil)
			reason, cause := svc.classifyContainerEnd("c1", tc.est)(io.EOF)
			if reason != terminal.ReasonTargetGone || cause != CauseStartedAtUnavailable {
				t.Fatalf("= (%s, %s), want (target_gone, started_at_unavailable)", reason, cause)
			}
		})
	}
}

// TestClassifyEndNetworkError 复核本身失败（daemon 不可达）→ network_error。
func TestClassifyEndNetworkError(t *testing.T) {
	exec := &fakeExec{detailErr: errors.New("daemon unreachable")}
	svc := newTermService(exec, nil)
	reason, cause := svc.classifyContainerEnd("c1", time.Now())(io.EOF)
	if reason != terminal.ReasonNetworkError || cause != CauseDaemonUnavailable {
		t.Fatalf("= (%s, %s), want (network_error, daemon_unavailable)", reason, cause)
	}
}

func errWrapNotFound() error {
	// 与 dockerx.sdkError 同构的 NotFound 包装（ErrNotFound 哨兵 + 原文）。
	return fmt.Errorf("%w: container inspect: Error response from daemon: No such container: c1",
		dockerx.ErrNotFound)
}

// ---------- 握手前校验链（TerminalCheck 与 TerminalConnect 共用） ----------

func okExec() *fakeExec {
	return &fakeExec{
		detail: runningDetail("running", time.Now(), true),
		shell:  "bash",
		handle: newRunningHandle(),
	}
}

// TestTerminalCheckValidationChain 校验链顺序：DK_001 → DK_003 → DK_004 →
// DK_033 → 成功载荷（shell/runUser/concurrent/generatedAt）。
func TestTerminalCheckValidationChain(t *testing.T) {
	exec := okExec()
	host := newTerminalSvc(&recStub{})
	svc := newTermService(exec, host)
	ctx := context.Background()

	if _, err := svc.TerminalCheck(ctx, 7, ""); !isDK(err, "DK_001") {
		t.Fatalf("空 containerId = %v, want DK_001", err)
	}
	exec.detailErr = errWrapNotFound()
	if _, err := svc.TerminalCheck(ctx, 7, "c1"); !isDK(err, "DK_003") {
		t.Fatalf("不存在 = %v, want DK_003", err)
	}
	exec.detailErr = nil
	exec.detail = runningDetail("stopped", time.Now(), true)
	_, err := svc.TerminalCheck(ctx, 7, "c1")
	if !isDK(err, "DK_004") {
		t.Fatalf("非运行态 = %v, want DK_004", err)
	}
	if ec := asErrCode(err); ec == nil || ec.Symbol() != "DK_004" {
		t.Fatalf("DK_004 应为 errcode 载体，got %v", err)
	} else if d, ok := ec.Data().(ActionStateData); !ok || d.Action != "terminal" || d.CurrentState != "stopped" {
		t.Fatalf("DK_004 data = %+v, want action=terminal currentState=stopped", ec.Data())
	}
	exec.detail = runningDetail("running", time.Now(), true)
	exec.shellErr = dockerx.ErrNoShell
	_, err = svc.TerminalCheck(ctx, 7, "c1")
	if !isDK(err, "DK_033") {
		t.Fatalf("无可用 shell = %v, want DK_033", err)
	}
	if ec := asErrCode(err); ec == nil {
		t.Fatal("DK_033 应携带 data")
	} else if d, ok := ec.Data().(map[string]any); !ok {
		t.Fatalf("DK_033 data 形态 = %T", ec.Data())
	} else {
		if d["containerId"] != "c1" {
			t.Fatalf("DK_033 data.containerId = %v", d["containerId"])
		}
		if cands, ok := d["candidates"].([]string); !ok || len(cands) != 2 || cands[0] != "bash" || cands[1] != "sh" {
			t.Fatalf("DK_033 data.candidates = %v, want [bash sh]", d["candidates"])
		}
	}
	exec.shellErr = &dockerx.ExecError{Verb: "probe shell", Reason: "daemon oops"}
	_, err = svc.TerminalCheck(ctx, 7, "c1")
	if !isDK(err, "DK_034") {
		t.Fatalf("通道失败 = %v, want DK_034", err)
	}
	exec.shellErr = nil
	data, err := svc.TerminalCheck(ctx, 7, "c1")
	if err != nil {
		t.Fatalf("成功路径 = %v", err)
	}
	if data.ContainerID != "c1" || data.Name != "alpha" || data.State != "running" ||
		data.Shell != "bash" || data.RunUser != "root" {
		t.Fatalf("载荷 = %+v", data)
	}
	if data.Concurrent.Limit != terminal.MaxConcurrentPerUser || data.Concurrent.Current != 0 {
		t.Fatalf("concurrent = %+v, want limit=5 current=0（合并计数预检）", data.Concurrent)
	}
	if _, perr := time.Parse(time.RFC3339, data.GeneratedAt); perr != nil {
		t.Fatalf("generatedAt = %v (%v)", data.GeneratedAt, perr)
	}
}

// TestTerminalCheckConcurrentLimit 并发预检：主机终端 + 容器终端合并计数 ≥5
// → TERM_001（data={limit, current}）。
func TestTerminalCheckConcurrentLimit(t *testing.T) {
	exec := okExec()
	rec := &recStub{}
	host := newTerminalSvc(rec)
	// 占满配额：直接 AdmitExternal 5 条托管会话（fake 句柄——exec 已结束形态）。
	for i := 0; i < terminal.MaxConcurrentPerUser; i++ {
		if _, err := host.AdmitExternal(context.Background(),
			terminal.WsActor{UserID: 7, Username: "admin"},
			terminal.HostedMeta{Kind: "container", TargetID: "x", RunUser: "root"},
			NewExecPty(newRunningHandle())); err != nil {
			t.Fatalf("admit #%d: %v", i+1, err)
		}
	}
	svc := newTermService(exec, host)
	_, err := svc.TerminalCheck(context.Background(), 7, "c1")
	if !isTERM(err, "TERM_001") {
		t.Fatalf("= %v, want TERM_001", err)
	}
	if ec := asErrCode(err); ec != nil {
		if d, ok := ec.Data().(map[string]int); !ok || d["limit"] != 5 || d["current"] != 5 {
			t.Fatalf("TERM_001 data = %+v, want {limit:5, current:5}", ec.Data())
		}
	}
	// 其他用户不受影响。
	if _, err := svc.TerminalCheck(context.Background(), 8, "c1"); err != nil {
		t.Fatalf("user 8 = %v, want nil", err)
	}
}

// TestTerminalConnectSuccess 成功路径：建立交互通道 → ExecPty 适配 → 登记受
// 治理会话（identity.source=container_exec）→ 建立审计动作码
// container_terminal_opened（security / object_type=container_terminal_session）。
func TestTerminalConnectSuccess(t *testing.T) {
	exec := okExec()
	rec := &recStub{}
	host := newTerminalSvc(rec)
	svc := newTermService(exec, host)
	sess, err := svc.TerminalConnect(context.Background(),
		terminal.WsActor{UserID: 7, Username: "admin", Role: "admin"}, "c1")
	if err != nil {
		t.Fatalf("connect = %v", err)
	}
	if sess.Identity.Source != terminal.IdentitySourceContainerExec {
		t.Fatalf("identity.source = %s, want container_exec", sess.Identity.Source)
	}
	if sess.Hosted == nil || sess.Hosted.TargetName != "alpha" || sess.Hosted.Shell != "bash" ||
		sess.Hosted.Kind != "container" {
		t.Fatalf("hosted = %+v", sess.Hosted)
	}
	if sess.Hosted.ClassifyEnd == nil {
		t.Fatal("ClassifyEnd 闭包必须随 HostedMeta 提供（D-22 归由承载方）")
	}
	// 建立审计：动作码 / 对象类型 / object_id=sessionId。
	acts := rec.actions()
	if len(acts) != 1 || acts[0] != AuditContainerTerminalOpened {
		t.Fatalf("审计动作 = %v, want [container_terminal_opened]", acts)
	}
	if e := rec.entries[0]; e.ObjectType != ObjectTypeContainerTerminalSession ||
		e.ObjectID != sess.ID || e.Category != audit.CategorySecurity {
		t.Fatalf("审计条目 = %+v", e)
	}
	// 合并计数生效。
	if cur, limit := host.CountByUser(context.Background(), 7); cur != 1 || limit != 5 {
		t.Fatalf("CountByUser = (%d, %d), want (1, 5)", cur, limit)
	}
	svc.TerminalAbort(context.Background(), sess) // Abort 回收（幂等；测试收尾）
}

// TestTerminalConnectReclaimOnQuotaFull TERM_001 路径的 I-13 对称回收：登记
// 被拒后已建立的容器内交互通道被回收（Kill），不占并发名额、不遗留通道。
func TestTerminalConnectReclaimOnQuotaFull(t *testing.T) {
	exec := okExec()
	rec := &recStub{}
	host := newTerminalSvc(rec)
	for i := 0; i < terminal.MaxConcurrentPerUser; i++ {
		if _, err := host.AdmitExternal(context.Background(),
			terminal.WsActor{UserID: 7, Username: "admin"},
			terminal.HostedMeta{Kind: "container", TargetID: "x", RunUser: "root"},
			NewExecPty(newRunningHandle())); err != nil {
			t.Fatalf("admit #%d: %v", i+1, err)
		}
	}
	svc := newTermService(exec, host)
	_, err := svc.TerminalConnect(context.Background(),
		terminal.WsActor{UserID: 7, Username: "admin"}, "c1")
	if !isTERM(err, "TERM_001") {
		t.Fatalf("= %v, want TERM_001", err)
	}
	// 校验链的并发预检先于交互通道建立（I-10：不匹配时不向容器内下发任何
	// 执行）——无通道建立、无容器内进程遗留；CAS 竞态窗口的回收由
	// TERM_006 路径 + ExecPty.Kill 幂等覆盖。
	if exec.attachCalls() != 0 {
		t.Fatalf("配额已满仍建立了交互通道 %d 次（应为 0）", exec.attachCalls())
	}
	if cur, _ := host.CountByUser(context.Background(), 7); cur != terminal.MaxConcurrentPerUser {
		t.Fatalf("配额被多占: %d", cur)
	}
}

// TestTerminalConnectAuditFailRejects TERM_006：建立审计写入失败 → 从严拒绝
// 建立（AdmitExternal 已回收句柄；返回 TERM_006）。
func TestTerminalConnectAuditFailRejects(t *testing.T) {
	exec := okExec()
	rec := &recStub{failN: 1}
	host := newTerminalSvc(rec)
	handle := newRunningHandle()
	exec.handle = handle
	svc := newTermService(exec, host)
	_, err := svc.TerminalConnect(context.Background(),
		terminal.WsActor{UserID: 7, Username: "admin"}, "c1")
	if !isTERM(err, "TERM_006") {
		t.Fatalf("= %v, want TERM_006", err)
	}
	if handle.closeCount() == 0 {
		t.Fatal("审计失败路径必须回收句柄（TERM_006 / D-06）")
	}
	if cur, _ := host.CountByUser(context.Background(), 7); cur != 0 {
		t.Fatalf("会话未被注销: %d", cur)
	}
}

// TestTerminalConnectAttachChannelFailure 交互通道建立失败 → DK_034（reason
// 透传）。
func TestTerminalConnectAttachChannelFailure(t *testing.T) {
	exec := okExec()
	exec.attachErr = &dockerx.ExecError{Verb: "container exec create", Reason: "daemon refused"}
	host := newTerminalSvc(&recStub{})
	svc := newTermService(exec, host)
	_, err := svc.TerminalConnect(context.Background(),
		terminal.WsActor{UserID: 7, Username: "admin"}, "c1")
	if !isDK(err, "DK_034") {
		t.Fatalf("= %v, want DK_034", err)
	}
}

// ---------- 断言工具 ----------

func asErrCode(err error) *errcode.Error {
	var ec *errcode.Error
	if errors.As(err, &ec) {
		return ec
	}
	return nil
}

func isDK(err error, code string) bool {
	ec := asErrCode(err)
	return ec != nil && ec.Symbol() == code
}

func isTERM(err error, code string) bool {
	ec := asErrCode(err)
	return ec != nil && ec.Symbol() == code
}
