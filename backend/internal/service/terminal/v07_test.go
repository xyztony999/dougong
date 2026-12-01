package terminal

// v0.7 增量测试（api-terminal.md v1.2 D-10/D-11 + v1.3~v1.5 D-12 托管会话）：
// idle_warning 帧、ready 帧 limits 新字段、container_exec 拒绝、
// TerminalSessionHost（AdmitExternal/CountByUser/Attach/Abort）、
// ClassifyEnd 归因框架与清理路径 Kill EOF 抑制（Gate 1 增补 R2）。

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"sync"
	"testing"
	"time"
)

// classifyRecorder 记录 ClassifyEnd 调用（归因只在通道自行结束时调用一次；
// 清理路径不得调用）。
type classifyRecorder struct {
	mu    sync.Mutex
	calls int
	first error
}

func (r *classifyRecorder) classify(readErr error) (string, string) {
	r.mu.Lock()
	r.calls++
	if r.first == nil {
		r.first = readErr
	}
	r.mu.Unlock()
	return ReasonTargetGone, "container_stopped"
}

func (r *classifyRecorder) snapshot() (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.calls, r.first
}

// hostedAuditProfile 是托管会话测试用审计档位（docker-mgmt 同款动作码）。
var hostedAuditProfile = AuditProfile{
	ActionOpened: "container_terminal_opened",
	ActionClosed: "container_terminal_closed",
	ObjectType:   "container",
}

// admitHosted 以标准 admin 操作者执行 AdmitExternal（句柄=fakePty）。
func admitHosted(t *testing.T, env *testEnv, meta HostedMeta) (*Session, *fakePty, error) {
	t.Helper()
	handle := newFakePty()
	sess, err := env.svc.AdmitExternal(context.Background(), WsActor{
		UserID: 1, Username: "admin", Role: "admin", RawToken: "tok-1",
	}, meta, handle)
	return sess, handle, err
}

// closedReason 取 closed 帧的 reason（无则空串）。
func closedReason(fs []frame) string {
	for _, f := range fs {
		if f.Type == FrameClosed {
			var cp ClosedPayload
			if json.Unmarshal(f.Data, &cp) == nil {
				return cp.Reason
			}
		}
	}
	return ""
}

// ---------- v1.2：idle_warning 帧（D-10/I-08） ----------

// 预告：剩余 ≤ 阈值发一帧；本空闲周期不重发；input 续期后再次临近重新预告；
// 预告不改变 I-03 判定（到期仍 idle_timeout 断开）。
func TestIdleWarningOncePerIdlePeriod(t *testing.T) {
	env := newTestEnv(t)
	env.svc.limits.IdleTimeout = 40 * time.Minute
	env.svc.limits.IdleWarnThreshold = 5 * time.Minute
	sess, err := env.admit(t, IdentitySourcePanel, "")
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	conn := newFakeConn()
	attach(t, env.svc, sess, conn)

	warningCount := func() int {
		n := 0
		for _, f := range parseFramesQuiet(conn.framesSnapshot()) {
			if f.Type == FrameIdleWarning {
				n++
			}
		}
		return n
	}
	activityAt := func() time.Time {
		s, _ := env.svc.registry.Get(sess.ID)
		return s.activityAt()
	}

	// 剩余 20min（> 阈值）：无预告。
	env.clock.Advance(20 * time.Minute)
	env.svc.scanOnce(context.Background())
	if warningCount() != 0 {
		t.Fatalf("剩余 20min 不应预告，实际 %d 帧", warningCount())
	}

	// 剩余 4min（≤ 阈值）：恰好一帧，载荷字段齐备。
	env.clock.Advance(16 * time.Minute)
	env.svc.scanOnce(context.Background())
	if warningCount() != 1 {
		t.Fatalf("剩余 4min 应恰好一帧预告，实际 %d 帧", warningCount())
	}
	var payload IdleWarningPayload
	for _, f := range parseFramesQuiet(conn.framesSnapshot()) {
		if f.Type == FrameIdleWarning {
			if err := json.Unmarshal(f.Data, &payload); err != nil {
				t.Fatalf("idle_warning decode: %v", err)
			}
		}
	}
	if payload.RemainingSeconds <= 0 || payload.RemainingSeconds > 300 {
		t.Fatalf("remainingSeconds = %d, want (0,300]", payload.RemainingSeconds)
	}
	if payload.ThresholdSeconds != 300 || payload.IdleTimeoutSeconds != 2400 {
		t.Fatalf("threshold/timeout = %d/%d, want 300/2400", payload.ThresholdSeconds, payload.IdleTimeoutSeconds)
	}

	// 同一空闲周期再扫描：不重发（idleWarned 标记）。
	env.clock.Advance(30 * time.Second)
	env.svc.scanOnce(context.Background())
	if warningCount() != 1 {
		t.Fatalf("同空闲周期不应重发，实际 %d 帧", warningCount())
	}

	// 任意 input 帧（TouchActivity）清零标记并续期；等处理落地再推进时钟。
	before := activityAt()
	conn.readCh <- []byte(`{"type":"input","data":"YQ=="}`) // 'a'
	waitFor(t, "input touch", func() bool { return activityAt().After(before) })
	env.clock.Advance(35*time.Minute + time.Second) // 剩余 ~5min 以下
	env.svc.scanOnce(context.Background())
	if warningCount() != 2 {
		t.Fatalf("续期后再次临近应重新预告，实际 %d 帧", warningCount())
	}

	// 预告不改变判定：到期仍 idle_timeout 断开（不因预告延长）。
	env.clock.Advance(41 * time.Minute)
	env.svc.scanOnce(context.Background())
	waitFor(t, "预告后到期仍断开", func() bool {
		return closedReason(parseFramesQuiet(conn.framesSnapshot())) == ReasonIdleTimeout
	})
	if env.svc.registry.Len() != 0 {
		t.Fatal("idle 断开后应注销")
	}
}

// ready 帧 limits 增 idleWarnSeconds 与 pasteConfirm{maxLines, maxChars}
// （D-10/D-11，additive；WithPasteConfirm 注入的配置值为权威值）；主机终端
// ready 帧无 target。
func TestReadyFrameLimitsIdleWarnAndPasteConfirm(t *testing.T) {
	env := newTestEnv(t)
	env.svc.pasteMaxLines = 42
	env.svc.pasteMaxChars = 8192
	sess, err := env.admit(t, IdentitySourcePanel, "")
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	conn := newFakeConn()
	attach(t, env.svc, sess, conn)
	fs := parseFramesQuiet(conn.framesSnapshot())
	if len(fs) == 0 || fs[0].Type != FrameReady {
		t.Fatalf("首帧应为 ready: %+v", fs)
	}
	var rp ReadyPayload
	if err := json.Unmarshal(fs[0].Data, &rp); err != nil {
		t.Fatalf("ready decode: %v", err)
	}
	if rp.Limits.IdleWarnSeconds != int(IdleWarnThreshold/time.Second) {
		t.Fatalf("idleWarnSeconds = %d, want %d", rp.Limits.IdleWarnSeconds, int(IdleWarnThreshold/time.Second))
	}
	if rp.Limits.PasteConfirm.MaxLines != 42 || rp.Limits.PasteConfirm.MaxChars != 8192 {
		t.Fatalf("pasteConfirm = %+v, want {42 8192}", rp.Limits.PasteConfirm)
	}
	if rp.Target != nil {
		t.Fatalf("主机终端 ready 帧不应携带 target: %+v", rp.Target)
	}
}

// 默认注入：New 未传 WithPasteConfirm 时取默认档 30/4096（D-11 配置键缺省值）。
func TestPasteConfirmDefaults(t *testing.T) {
	env := newTestEnv(t)
	if env.svc.pasteMaxLines != PasteConfirmLinesDefault || env.svc.pasteMaxChars != PasteConfirmCharsDefault {
		t.Fatalf("defaults = %d/%d, want %d/%d",
			env.svc.pasteMaxLines, env.svc.pasteMaxChars, PasteConfirmLinesDefault, PasteConfirmCharsDefault)
	}
}

// ---------- v1.3：container_exec 与托管会话（D-12） ----------

// 本模块握手端点不接受 container_exec（TERM_005——该值仅由托管会话经
// HostedMeta 给定）。
func TestValidateConnectRejectsContainerExec(t *testing.T) {
	err := validateConnect(IdentitySourceContainerExec, "")
	wantSymbol(t, err, "TERM_005")
}

// AdmitExternal 登记：同一注册表合并计数、identity.source=container_exec、
// runUser=meta.RunUser、建立审计取 meta.AuditProfile 动作码、CountByUser
// 合并计数（I-05）。
func TestAdmitExternalRegistersHostedSession(t *testing.T) {
	env := newTestEnv(t)
	meta := HostedMeta{
		Kind: "container", TargetID: "abc123", TargetName: "web-app", Shell: "sh", RunUser: "root",
		AuditProfile: hostedAuditProfile,
	}
	sess, _, err := admitHosted(t, env, meta)
	if err != nil {
		t.Fatalf("admit external: %v", err)
	}
	if sess.Identity.Source != IdentitySourceContainerExec || sess.RunUser != "root" {
		t.Fatalf("identity = %+v runUser = %q", sess.Identity, sess.RunUser)
	}
	if sess.Hosted == nil || sess.Hosted.TargetName != "web-app" {
		t.Fatalf("hosted meta 未随会话保存: %+v", sess.Hosted)
	}
	if env.svc.registry.Len() != 1 || env.svc.registry.CountByUser(1) != 1 {
		t.Fatalf("托管会话应登记于同一注册表（合并计数）")
	}
	opened := env.audit.byAction("container_terminal_opened")
	if len(opened) != 1 || opened[0].ObjectType != "container" {
		t.Fatalf("建立审计应取 AuditProfile 动作码: %+v", opened)
	}
	current, limit := env.svc.CountByUser(context.Background(), 1)
	if current != 1 || limit != 2 {
		t.Fatalf("CountByUser = %d/%d, want 1/2", current, limit)
	}
}

// 配额已满 → TERM_001（句柄由调用方回收——服务侧不得关闭）。
func TestAdmitExternalQuotaExhausted(t *testing.T) {
	env := newTestEnv(t)
	meta := HostedMeta{RunUser: "root"}
	for i := 0; i < 2; i++ { // 占满配额（MaxConcurrent=2）
		if _, _, err := admitHosted(t, env, meta); err != nil {
			t.Fatalf("admit #%d: %v", i+1, err)
		}
	}
	handle := newFakePty()
	_, err := env.svc.AdmitExternal(context.Background(), WsActor{UserID: 1, Role: "admin"},
		meta, handle)
	wantSymbol(t, err, "TERM_001")
	if killed, _, _, _ := handle.snapshot(); killed {
		t.Fatal("配额拒绝时句柄应由调用方回收（服务侧不 Kill）")
	}
}

// 建立审计失败 → 从严拒建（TERM_006）：注销 + 关闭句柄（先 Kill 后 Wait）。
func TestAdmitExternalAuditFailRejects(t *testing.T) {
	env := newTestEnv(t)
	env.audit.fail = true
	handle := newFakePty()
	_, err := env.svc.AdmitExternal(context.Background(), WsActor{UserID: 1, Role: "admin"},
		HostedMeta{RunUser: "root"}, handle)
	wantSymbol(t, err, "TERM_006")
	killed, waited, _, _ := handle.snapshot()
	if !killed || !waited {
		t.Fatalf("审计失败应回收句柄（Kill 后 Wait）: killed=%v waited=%v", killed, waited)
	}
	if env.svc.registry.Len() != 0 {
		t.Fatal("拒建后应注销（释放配额）")
	}
}

// nil 句柄 → TERM_004 语义拒绝（句柄不满足形态）。
func TestAdmitExternalNilHandleRejected(t *testing.T) {
	env := newTestEnv(t)
	_, err := env.svc.AdmitExternal(context.Background(), WsActor{UserID: 1, Role: "admin"},
		HostedMeta{RunUser: "root"}, nil)
	wantSymbol(t, err, "TERM_004")
}

// Attach（托管会话）：ready 首帧含 target{kind,id,name,shell} 且
// identity.source=container_exec；limits 携带同一组粘贴阈值（I-09）；不再走
// 配额 CAS（登记在 AdmitExternal）。
func TestAttachHostedReadyFrameTarget(t *testing.T) {
	env := newTestEnv(t)
	meta := HostedMeta{
		Kind: "container", TargetID: "abc123", TargetName: "web-app", Shell: "sh", RunUser: "root",
		AuditProfile: hostedAuditProfile,
	}
	sess, _, err := admitHosted(t, env, meta)
	if err != nil {
		t.Fatalf("admit external: %v", err)
	}
	conn := newFakeConn()
	attach(t, env.svc, sess, conn)
	fs := parseFramesQuiet(conn.framesSnapshot())
	if len(fs) == 0 || fs[0].Type != FrameReady {
		t.Fatalf("首帧应为 ready: %+v", fs)
	}
	var rp ReadyPayload
	if err := json.Unmarshal(fs[0].Data, &rp); err != nil {
		t.Fatalf("ready decode: %v", err)
	}
	if rp.Target == nil || rp.Target.Kind != "container" ||
		rp.Target.ID != "abc123" || rp.Target.Name != "web-app" || rp.Target.Shell != "sh" {
		t.Fatalf("target = %+v, want container/abc123/web-app/sh", rp.Target)
	}
	if rp.Identity.Source != IdentitySourceContainerExec {
		t.Fatalf("identity.source = %q, want container_exec", rp.Identity.Source)
	}
	if rp.Limits.PasteConfirm.MaxLines != PasteConfirmLinesDefault {
		t.Fatalf("托管会话 ready 帧应携带同一组粘贴阈值（I-09）: %+v", rp.Limits.PasteConfirm)
	}
}

// 通道自行结束（Read 得 EOF）→ 经 ClassifyEnd 归因 target_gone；closed 审计
// 取 AuditProfile 动作码、reason=target_gone 映射 source=system（I-07）。
func TestHostedChannelEndClassifiedTargetGone(t *testing.T) {
	env := newTestEnv(t)
	rec := &classifyRecorder{}
	meta := HostedMeta{
		Kind: "container", TargetID: "abc123", TargetName: "web-app", Shell: "sh", RunUser: "root",
		AuditProfile: hostedAuditProfile,
		ClassifyEnd:  rec.classify,
	}
	sess, handle, err := admitHosted(t, env, meta)
	if err != nil {
		t.Fatalf("admit external: %v", err)
	}
	conn := newFakeConn()
	attach(t, env.svc, sess, conn)
	handle.Kill() // 通道自行结束：Read 返回 EOF（容器被停止场景）
	waitFor(t, "target_gone 断开", func() bool {
		return closedReason(parseFramesQuiet(conn.framesSnapshot())) == ReasonTargetGone
	})
	calls, first := rec.snapshot()
	if calls != 1 {
		t.Fatalf("ClassifyEnd 应恰好调用一次，实际 %d 次", calls)
	}
	if !errors.Is(first, io.EOF) {
		t.Fatalf("归因入参应为通道读错误 EOF: %v", first)
	}
	closed := env.audit.byAction("container_terminal_closed")
	if len(closed) != 1 {
		t.Fatalf("closed 审计应取 AuditProfile 码: %+v", env.audit.snapshot())
	}
	if closed[0].Source != SourceSystem {
		t.Fatalf("target_gone 审计 source = %v, want system", closed[0].Source)
	}
	if env.svc.registry.Len() != 0 {
		t.Fatal("断开后应注销（释放配额）")
	}
}

// ClassifyEnd 返回值域外 → 按 network_error 兜底（v1.5 归因框架 3）。
func TestHostedClassifyEndOutOfDomainFallback(t *testing.T) {
	env := newTestEnv(t)
	meta := HostedMeta{
		Kind: "container", TargetID: "abc123", TargetName: "web-app", Shell: "sh", RunUser: "root",
		ClassifyEnd: func(readErr error) (string, string) {
			return ReasonIdleTimeout, "bogus" // 域外（不得返回本模块给定的原因）
		},
	}
	sess, handle, err := admitHosted(t, env, meta)
	if err != nil {
		t.Fatalf("admit external: %v", err)
	}
	conn := newFakeConn()
	attach(t, env.svc, sess, conn)
	handle.Kill()
	waitFor(t, "域外归因兜底 network_error", func() bool {
		return closedReason(parseFramesQuiet(conn.framesSnapshot())) == ReasonNetworkError
	})
}

// 托管会话 Write 报错（Read 尚未 EOF）也必须改经 ClassifyEnd 归因——不得
// 沿用主机终端的 self_close 短路（v1.4 被调用方约定 6 落码注意）。
func TestHostedWriteErrorClassified(t *testing.T) {
	env := newTestEnv(t)
	rec := &classifyRecorder{}
	meta := HostedMeta{
		Kind: "container", TargetID: "abc123", TargetName: "web-app", Shell: "sh", RunUser: "root",
		ClassifyEnd: rec.classify,
	}
	sess, handle, err := admitHosted(t, env, meta)
	if err != nil {
		t.Fatalf("admit external: %v", err)
	}
	conn := newFakeConn()
	attach(t, env.svc, sess, conn)
	handle.setFailWrites(true)
	conn.readCh <- []byte(`{"type":"input","data":"YQ=="}`)
	waitFor(t, "write 错误经归因断开", func() bool {
		return closedReason(parseFramesQuiet(conn.framesSnapshot())) == ReasonTargetGone
	})
	if calls, _ := rec.snapshot(); calls != 1 {
		t.Fatalf("ClassifyEnd 应恰好调用一次，实际 %d 次", calls)
	}
}

// 清理路径（idle_timeout）Kill 造成的 EOF 必须被会话关闭标记抑制：真实原因
// 不被覆盖、ClassifyEnd 不被调用（只在通道自行结束时调用一次——Gate 1 增补
// R2 / v1.5 归因框架 2）。
func TestLifecycleKillEofSuppressed(t *testing.T) {
	env := newTestEnv(t)
	rec := &classifyRecorder{}
	meta := HostedMeta{
		Kind: "container", TargetID: "abc123", TargetName: "web-app", Shell: "sh", RunUser: "root",
		AuditProfile: hostedAuditProfile,
		ClassifyEnd:  rec.classify,
	}
	sess, _, err := admitHosted(t, env, meta)
	if err != nil {
		t.Fatalf("admit external: %v", err)
	}
	conn := newFakeConn()
	attach(t, env.svc, sess, conn)
	// 空闲到期：清理路径 Kill 关闭句柄流 → ptyPump Read 得 EOF（抑制）。
	env.svc.limits.IdleTimeout = 50 * time.Millisecond
	env.clock.Advance(60 * time.Millisecond)
	env.svc.scanOnce(context.Background())
	waitFor(t, "idle_timeout 断开", func() bool {
		return closedReason(parseFramesQuiet(conn.framesSnapshot())) == ReasonIdleTimeout
	})
	if calls, _ := rec.snapshot(); calls != 0 {
		t.Fatalf("清理路径不得调用 ClassifyEnd，实际 %d 次", calls)
	}
	closed := env.audit.byAction("container_terminal_closed")
	if len(closed) != 1 || closedDetailReason(closed[0].Detail) != ReasonIdleTimeout {
		t.Fatalf("closed 审计 reason 应为 idle_timeout: %+v", closed)
	}
}

// 主机终端同机制回归：lifecycle 清理的 Kill EOF 不覆盖 idle_timeout。
func TestHostTerminalIdleReasonStands(t *testing.T) {
	env := newTestEnv(t)
	env.svc.limits.IdleTimeout = 50 * time.Millisecond
	sess, err := env.admit(t, IdentitySourcePanel, "")
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	conn := newFakeConn()
	attach(t, env.svc, sess, conn)
	env.clock.Advance(60 * time.Millisecond)
	env.svc.scanOnce(context.Background())
	waitFor(t, "主机终端 idle_timeout", func() bool {
		return closedReason(parseFramesQuiet(conn.framesSnapshot())) == ReasonIdleTimeout
	})
	closed := env.audit.byAction(ActionSessionClosed)
	if len(closed) != 1 || closedDetailReason(closed[0].Detail) != ReasonIdleTimeout {
		t.Fatalf("closed 审计 reason 应为 idle_timeout: %+v", closed)
	}
}

// closedDetailReason 从审计 detail 提取 reason（Detail 为 any 载荷）。
func closedDetailReason(detail any) string {
	if m, ok := detail.(map[string]any); ok {
		if r, ok := m["reason"].(string); ok {
			return r
		}
	}
	return ""
}
