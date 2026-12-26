package dockermgmt

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/dockerx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/terminal"
)

// terminal.go 承载容器内终端（v1.3 C7，api-docker-mgmt.md §4.4）：握手前校验
// 链（TerminalCheck 与 TerminalConnect 共用同一实现，D-20）、容器内交互通道
// 建立（dockerx AttachShell）、ExecPty 句柄适配（§4.4.5——以终端模块 PtyHandle
// 形态为准，主会话裁定）与 D-22 断开归因。会话治理本体（注册表 / 时限 / 帧泵 /
// 统一清理 / 两段审计）由 terminal 域 TerminalSessionHost 承载（D-18，本模块
// 不设第二套阈值或时限逻辑，I-12）。

// 托管会话审计档位（api §3.4 业务常量：category=security，
// object_type=container_terminal_session，object_id=sessionId；detail 不含
// 终端内输入输出）。
const (
	KindContainer = "container"
)

// TerminalCheckData GET /docker/container/terminal-check 响应（api §4.4.1
// 预检结论条目；读取即消亡的过程数据；state 恒 running——其他态在预检阶段被拒）。
type TerminalCheckData struct {
	ContainerID string             `json:"containerId"`
	Name        string             `json:"name"`
	State       string             `json:"state"`
	Shell       string             `json:"shell"`
	RunUser     string             `json:"runUser"`
	Concurrent  TerminalConcurrent `json:"concurrent"`
	GeneratedAt string             `json:"generatedAt"`
}

// TerminalConcurrent 该操作者存续终端数快照（主机终端 + 容器终端合并计数与上限，
// ADR-023）。
type TerminalConcurrent struct {
	Limit   int `json:"limit"`
	Current int `json:"current"`
}

// ExecPty 是 dockerx ExecHandle → 终端模块 PtyHandle 形态的服务层适配器
// （§4.4.5 主会话裁定）：Read / Write / Resize 直通；Kill 终止 exec 会话并
// 关闭流（幂等）；Wait 等待容器内进程退出、取得退出状态并关闭流（语义表见
// api-docker-mgmt.md §4.4.5）；ExitStatus 为适配器自有方法（非 PtyHandle
// 形态——终端模块不感知，被调用方约定 7）。
type ExecPty struct {
	h dockerx.ExecHandle

	killOnce sync.Once
	killErr  error

	waitMu   sync.Mutex // Wait 结果缓存与并发串行化（语义表「重复调用」行）
	waitDone bool
	waitErr  error
	exitCode int
	exitOK   bool
}

// ErrExitStatusUnavailable Wait 哨兵：退出状态无法取得（cause =
// container_not_found / exec_gone / daemon_unavailable；§4.4.5）。
var ErrExitStatusUnavailable = errors.New("dockermgmt: container exec exit status unavailable")

// ClassifyEnd cause 取值（D-22：运行日志与排障用；不入 closed 帧、不入审计）。
const (
	CauseContainerNotFound    = "container_not_found"    // → target_gone
	CauseContainerNotRunning  = "container_not_running"  // → target_gone
	CauseContainerRestarted   = "container_restarted"    // → target_gone
	CauseStartedAtUnavailable = "started_at_unavailable" // → target_gone（从严）
	CauseShellExit            = "shell_exit"             // → self_close
	CauseExecGone             = "exec_gone"              // Wait 哨兵 cause
	CauseDaemonUnavailable    = "daemon_unavailable"     // → network_error / Wait 哨兵 cause
)

// classifyVerifyTries / classifyVerifyGap Kill 后复核的有界重试（关闭劫持连接
// 后 daemon 收回 exec 会话允许短暂异步；超界仍未退出=无法确认已终止）。
const (
	execKillVerifyTries = 5
	execKillVerifyGap   = 100 * time.Millisecond
)

var _ terminal.PtyHandle = (*ExecPty)(nil)

// NewExecPty 适配 dockerx 原生句柄。
func NewExecPty(h dockerx.ExecHandle) *ExecPty { return &ExecPty{h: h} }

// Read 直通 ExecHandle.Read（容器内 TTY 原始输出；通道结束 io.EOF）。
func (e *ExecPty) Read(p []byte) (int, error) { return e.h.Read(p) }

// Write 直通 ExecHandle.Write（键入字节；空闲续期由终端模块在帧层完成）。
func (e *ExecPty) Write(p []byte) error { return e.h.Write(p) }

// Resize 直通 ExecHandle.Resize（exec 已结束时 daemon 拒绝，错误由终端模块忽略）。
func (e *ExecPty) Resize(cols, rows uint16) error { return e.h.Resize(cols, rows) }

// Kill 终止该 exec 会话并关闭流（ExecHandle.Close 并入收尾）；幂等（§4.4.5
// Kill 语义：首次执行「终止 + 关闭流」，其后一律空操作返回 nil；exec 已结束
// 视为已终止返回 nil；无法确认已终止——如容器处于暂停态——返回非 nil 如实
// 记录，不虚构「已终止」）。返回值只供调用方记运行日志，不中断清理。
func (e *ExecPty) Kill() error {
	first := false
	e.killOnce.Do(func() {
		first = true
		e.killErr = e.kill()
	})
	if first {
		return e.killErr
	}
	return nil // 幂等：后续调用空操作
}

// kill 终止手段：关闭劫持连接（daemon 随之收回该 exec 的终端会话，容器内
// shell 及其子进程随之退出）→ 经 Inspect 复核已不在运行。
func (e *ExecPty) kill() error {
	if running, _, err := e.h.Inspect(); err == nil && !running {
		_ = e.h.Close() // exec 已结束：无可终止对象，仅收尾
		return nil
	}
	if err := e.h.Close(); err != nil {
		slog.Warn("dockermgmt exec pty: close hijacked conn", "err", err)
	}
	for i := 0; i < execKillVerifyTries; i++ { // 有界复核（daemon 异步收回）
		running, _, err := e.h.Inspect()
		if err != nil {
			return nil // exec 实例已不可查询（随容器停止/重启/删除消亡）——视为已终止
		}
		if !running {
			return nil
		}
		time.Sleep(execKillVerifyGap)
	}
	if running, _, err := e.h.Inspect(); err == nil && running {
		// 无法确认已终止（容器暂停态：进程被冻结、挂断信号要到恢复后才生效——
		// 流已关闭但 Inspect 仍报运行中）。
		return fmt.Errorf("dockermgmt: exec still running after close (container may be paused)")
	}
	return nil
}

// Wait 等待容器内进程退出、取得退出状态并关闭流（ExecHandle.Close 并入收尾）。
// 语义表（§4.4.5）：命令行正常退出 → nil（ExitStatus ok=true 如实含非 0）；
// 容器被停止/重启 → nil 或 ErrExitStatusUnavailable(exec_gone)；容器被删除 →
// ErrExitStatusUnavailable(container_not_found)，不伪造退出状态 0；容器被暂停
// → 持续阻塞（流不结束）直至恢复/停止/删除/Kill；daemon 不可达 →
// ErrExitStatusUnavailable(daemon_unavailable)；Kill 后调用 → 立即返回；
// 重复调用 → 首次结果缓存。返回值不参与断开归因、不写入审计（仅记运行日志）。
func (e *ExecPty) Wait() error {
	e.waitMu.Lock()
	defer e.waitMu.Unlock()
	if e.waitDone {
		return e.waitErr
	}
	e.waitDone = true
	// 1) 排空流至结束（容器暂停期间流不结束——持续阻塞不返回不报错；Kill 已
	//    关流时立即结束）。
	buf := make([]byte, 4096)
	for {
		if _, err := e.h.Read(buf); err != nil {
			break
		}
	}
	// 2) 取退出状态（Inspect 归类）。
	running, code, err := e.h.Inspect()
	switch {
	case err == nil && !running:
		e.exitCode, e.exitOK = code, true
		_ = e.h.Close()
		e.waitErr = nil
	case err == nil:
		// 进程未退出即流已结束（仅 Kill 后暂停态可达）：状态不可取。
		_ = e.h.Close()
		e.waitErr = e.unavailable(CauseExecGone)
	default:
		_ = e.h.Close()
		e.waitErr = e.unavailable(inspectUnavailableCause(err))
	}
	return e.waitErr
}

// ExitStatus 返回 Wait 取得的退出状态（适配器自有方法，非 PtyHandle 形态——
// 供本模块归因说明与运行日志读取；终端模块不调用）。
func (e *ExecPty) ExitStatus() (int, bool) {
	e.waitMu.Lock()
	defer e.waitMu.Unlock()
	return e.exitCode, e.exitOK
}

// unavailable 组装退出状态不可得哨兵（不伪造退出状态 0）。
func (e *ExecPty) unavailable(cause string) error {
	return fmt.Errorf("%w (%s)", ErrExitStatusUnavailable, cause)
}

// inspectUnavailableCause Inspect 失败归因（container_not_found / exec_gone /
// daemon_unavailable，§4.4.5）。
func inspectUnavailableCause(err error) string {
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "no such exec"):
		return CauseExecGone
	case errors.Is(err, dockerx.ErrNotFound) || strings.Contains(msg, "no such container"):
		return CauseContainerNotFound
	default:
		return CauseDaemonUnavailable
	}
}

// ---------- 握手前校验链（D-20：预检与握手共用同一实现，顺序与错误码固定） ----------

// containerTerminalTarget 校验链结论（存在性/运行态/默认用户/探测 shell/并发快照）。
type containerTerminalTarget struct {
	containerID string
	name        string
	runUser     string
	shell       string
	limit       int
	current     int
}

// TerminalCheck GET /docker/container/terminal-check 预检（admin）：containerId
// 非空（DK_001）→ daemon 可用（DK_002）→ 存在性（DK_003）→ 运行态（DK_004，
// data.action=terminal）→ 并发预检（TERM_001，主机+容器合并计数）→ shell 探测
// （DK_033/DK_034）。不建立会话（探测在容器内执行一次固定短命令，不改变容器内
// 内容；审计：无）。
func (s *Service) TerminalCheck(ctx context.Context, userID int64, containerID string) (*TerminalCheckData, error) {
	t, err := s.terminalValidate(ctx, userID, containerID)
	if err != nil {
		return nil, err
	}
	return &TerminalCheckData{
		ContainerID: t.containerID,
		Name:        t.name,
		State:       dockerx.StatusRunning,
		Shell:       t.shell,
		RunUser:     t.runUser,
		Concurrent: TerminalConcurrent{
			Limit:   t.limit,
			Current: t.current,
		},
		GeneratedAt: s.now(),
	}, nil
}

// TerminalConnect WS /docker/container/terminal-connect 握手准入（升级前执行，
// 校验链同预检）：校验链 → 建立容器内交互通道（exec，TTY；失败 DK_034 reason
// 透传）→ ExecPty 适配 → 登记受治理会话（TerminalSessionHost.AdmitExternal：
// 原子配额 CAS + 建立审计；任一失败 → 回收通道〔Kill，幂等〕→ TERM_001 /
// TERM_006，I-13 对称回收）。
func (s *Service) TerminalConnect(ctx context.Context, actor terminal.WsActor, containerID string) (*terminal.Session, error) {
	if s.termHost == nil {
		return nil, errcode.ErrDkContainerExecFailed.WithData(
			map[string]any{"reason": "terminal channel not wired"})
	}
	t, err := s.terminalValidate(ctx, actor.UserID, containerID)
	if err != nil {
		return nil, err
	}
	// 建立容器内交互通道（exec + TTY；命令为编译期字面量，仅候选 shell——I-11）。
	handle, err := s.exec.AttachShell(ctx, t.containerID, t.shell)
	if err != nil {
		var execErr *dockerx.ExecError
		if errors.As(err, &execErr) {
			return nil, errcode.ErrDkContainerExecFailed.WithData(
				map[string]any{"reason": execErr.Reason})
		}
		return nil, mapReadError(err) // ErrNotFound → DK_003（竞态窗口）
	}
	pty := NewExecPty(handle)
	// 会话建立时间=AttachShell 成功返回时刻（与 daemon 同主机时钟；D-22 由
	// ClassifyEnd 闭包自持，不新增 HostedMeta 字段）。
	establishedAt := s.clock()
	meta := terminal.HostedMeta{
		Kind: KindContainer, TargetID: t.containerID, TargetName: t.name,
		Shell: t.shell, RunUser: t.runUser,
		AuditProfile: terminal.AuditProfile{
			ActionOpened: AuditContainerTerminalOpened,
			ActionClosed: AuditContainerTerminalClosed,
			ObjectType:   ObjectTypeContainerTerminalSession,
		},
		ClassifyEnd: s.classifyContainerEnd(t.containerID, establishedAt),
	}
	sess, err := s.termHost.AdmitExternal(ctx, actor, meta, pty)
	if err != nil {
		// I-13 对称回收：登记失败回收容器内交互通道（Kill 幂等——TERM_006 时
		// AdmitExternal 已关句柄，此处幂等收尾；TERM_001 句柄由调用方回收）。
		if kerr := pty.Kill(); kerr != nil {
			slog.WarnContext(ctx, "docker terminal: reclaim exec channel after admit failure", "err", kerr)
		}
		return nil, err
	}
	return sess, nil
}

// TerminalAttach 升级后接入（ready 首帧 + 帧泵 + 读循环，阻塞至会话终结）。
func (s *Service) TerminalAttach(ctx context.Context, sess *terminal.Session, conn terminal.WSConn) error {
	return s.termHost.Attach(ctx, sess, conn)
}

// TerminalAbort 升级失败路径的对称回收（I-13；幂等）。
func (s *Service) TerminalAbort(ctx context.Context, sess *terminal.Session) {
	s.termHost.Abort(ctx, sess, terminal.ReasonNetworkError)
}

// terminalValidate 握手前校验链（DK_001 → DK_002 → DK_003 → DK_004 →
// TERM_001 → DK_033/DK_034；预检与握手共用，顺序与错误码映射固定，§4.4.4）。
func (s *Service) terminalValidate(ctx context.Context, userID int64, containerID string) (containerTerminalTarget, error) {
	// ① containerId 非空（DK_001）。
	if err := requireRef("containerId", containerID); err != nil {
		return containerTerminalTarget{}, err
	}
	// ② daemon 可用（DK_002；WS 路径无 DaemonGuard 中间件，链内复核同口径）。
	if s.gw.ProbeDaemon(ctx).State != dockerx.StateAvailable {
		return containerTerminalTarget{}, errcode.ErrDkDaemonUnavailable
	}
	// ③ 存在性（DK_003，实况复核——InspectContainer 单次读取同时取名称 /
	//    运行态 / 默认用户）。
	detail, err := s.exec.InspectContainer(ctx, containerID)
	if err != nil {
		if errors.Is(err, dockerx.ErrNotFound) {
			return containerTerminalTarget{}, errcode.ErrDkContainerNotFound
		}
		return containerTerminalTarget{}, mapReadError(err)
	}
	// ④ 运行态（state=running，否则 DK_004 data.action=terminal——D-21 同一
	//    矩阵守卫口径；不匹配时不向容器内下发任何执行，I-10）。
	if detail.State != dockerx.StatusRunning {
		return containerTerminalTarget{}, errcode.ErrDkActionStateMismatch.WithData(ActionStateData{
			CurrentState:   detail.State,
			Action:         "terminal",
			AllowedActions: SupportedActions(detail.State),
		})
	}
	// ⑤ 并发预检（该操作者存续终端数〔主机 + 容器〕——合并计数 TERM_001；
	//    权威判定在 AdmitExternal 原子 CAS，I-12）。
	if s.termHost == nil {
		return containerTerminalTarget{}, errcode.ErrDkContainerExecFailed.WithData(
			map[string]any{"reason": "terminal channel not wired"})
	}
	current, limit := s.termHost.CountByUser(ctx, userID)
	if current >= limit {
		return containerTerminalTarget{}, errcode.ErrConcurrentLimit.WithData(
			map[string]int{"limit": limit, "current": current})
	}
	// ⑥ shell 探测（bash → sh；均不可用 DK_033，通道失败 DK_034 reason 透传）。
	shell, err := s.exec.ProbeShell(ctx, containerID)
	if err != nil {
		if errors.Is(err, dockerx.ErrNoShell) {
			return containerTerminalTarget{}, errcode.ErrDkContainerNoShell.WithData(map[string]any{
				"containerId": containerID,
				"candidates":  dockerx.ShellCandidates,
			})
		}
		var execErr *dockerx.ExecError
		if errors.As(err, &execErr) {
			return containerTerminalTarget{}, errcode.ErrDkContainerExecFailed.WithData(
				map[string]any{"reason": execErr.Reason})
		}
		return containerTerminalTarget{}, mapReadError(err)
	}
	return containerTerminalTarget{
		containerID: detail.ContainerID,
		name:        detail.Name,
		runUser:     detail.RunUser,
		shell:       shell,
		limit:       limit,
		current:     current,
	}, nil
}

// classifyContainerEnd D-22 断开归因闭包（通道自行结束时由终端模块调用一次；
// 清理路径不调用）。按序判定：① 容器不存在 / 未运行（已停止、重启中）→
// target_gone；② 仍在运行：比对容器启动时间（StartedAt）与会话建立时间——
// 晚于=会话期间被重启 → target_gone；早于 → self_close；**相等或启动时间取
// 不到（空值/零值/无法解析）→ 从严 target_gone**；③ 复核本身失败（daemon
// 不可达）→ network_error。容器被暂停不是断开情形——通道不结束、不触发归因。
func (s *Service) classifyContainerEnd(containerID string, establishedAt time.Time) func(error) (string, string) {
	return func(_ error) (string, string) {
		// 归因在会话终结路径执行：请求 ctx 取消时机不定，锚定独立超时。
		ctx, cancel := context.WithTimeout(context.Background(), classifyTimeout)
		defer cancel()
		detail, err := s.exec.InspectContainer(ctx, containerID)
		if err != nil {
			if errors.Is(err, dockerx.ErrNotFound) {
				return terminal.ReasonTargetGone, CauseContainerNotFound // ① 容器不存在
			}
			return terminal.ReasonNetworkError, CauseDaemonUnavailable // ③ 复核失败
		}
		if detail.State != dockerx.StatusRunning {
			return terminal.ReasonTargetGone, CauseContainerNotRunning // ① 已停止/重启中
		}
		// ② 仍在运行：比对启动时间与会话建立时间（同主机时钟，无跨机偏差）。
		if !detail.StartedAtOK {
			return terminal.ReasonTargetGone, CauseStartedAtUnavailable // 取不到：从严
		}
		switch {
		case detail.StartedAt.After(establishedAt):
			return terminal.ReasonTargetGone, CauseContainerRestarted // 会话期间被重启
		case detail.StartedAt.Equal(establishedAt):
			return terminal.ReasonTargetGone, CauseStartedAtUnavailable // 相等：从严
		default:
			return terminal.ReasonSelfClose, CauseShellExit // 命令行退出
		}
	}
}

// classifyTimeout 归因复核超时（SDK 通道 60s 同档）。
const classifyTimeout = dockerx.SDKTimeout
