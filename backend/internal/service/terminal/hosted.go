package terminal

import (
	"context"
	"log/slog"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
)

// 本文件承载托管会话（v1.3 D-12，api-terminal.md §4.1.4）：被依赖契约
// TerminalSessionHost（docker-mgmt 容器内终端消费——进程内单向依赖
// docker → terminal，本模块不感知容器语义）、HostedMeta 元数据与
// AdmitExternal 登记 / CountByUser 预检编排。契约签名与
// api-docker-mgmt.md §4.4.5 逐字一致（两边已相互登记）。

// AuditProfile 是会话开合审计的动作码与对象类型档位（缺省为本模块码
// terminal_session_opened / terminal_session_closed / terminal_session；
// 托管会话由消费方经 HostedMeta.AuditProfile 指定，如 docker-mgmt 的
// container_terminal_opened / container_terminal_closed）。
type AuditProfile struct {
	ActionOpened string
	ActionClosed string
	ObjectType   string
}

// DefaultAuditProfile 返回本模块缺省档位（§3.4 业务常量）。
func DefaultAuditProfile() AuditProfile {
	return AuditProfile{
		ActionOpened: ActionSessionOpened,
		ActionClosed: ActionSessionClosed,
		ObjectType:   ObjectTypeTerminalSession,
	}
}

// normalize 补齐未指定的档位字段（消费方可只给动作码、缺省对象类型）。
func (p AuditProfile) normalize() AuditProfile {
	def := DefaultAuditProfile()
	if p.ActionOpened == "" {
		p.ActionOpened = def.ActionOpened
	}
	if p.ActionClosed == "" {
		p.ActionClosed = def.ActionClosed
	}
	if p.ObjectType == "" {
		p.ObjectType = def.ObjectType
	}
	return p
}

// HostedMeta 是托管对象元数据（仅托管会话携带；运行时字段不持久化、不入
// 审计明文）：承载对象（Kind/TargetID/TargetName/Shell）、运行身份、审计
// 动作码档位与断开归因函数。v1.5 归因框架（本模块只定义框架、不复核承载
// 对象实况）：承载对象已不在运行 → target_gone；仍在运行时由承载方判定
// 会话期间是否被重启，是 → target_gone、否 → self_close；复核失败 →
// network_error。全部判定落在 ClassifyEnd 内，判定输入（如会话建立时间）
// 由承载方闭包自行持有，不新增字段。
type HostedMeta struct {
	Kind         string                                     // "container"
	TargetID     string                                     // containerId
	TargetName   string                                     // 容器名
	Shell        string                                     // bash | sh
	RunUser      string                                     // 容器默认用户
	AuditProfile                                            // {ActionOpened, ActionClosed, ObjectType}——本模块审计动作码与对象类型
	ClassifyEnd  func(readErr error) (reason, cause string) // 通道结束归因（D-22：target_gone / self_close / network_error）
}

// TerminalSessionHost 是被依赖契约：终端会话治理（本模块提供，docker-mgmt
// 容器内终端消费；由 Service 实现，main 装配期注入）。
type TerminalSessionHost interface {
	// CountByUser 并发预检（与主机终端合并计数）。
	CountByUser(ctx context.Context, userID int64) (current, limit int)
	// AdmitExternal 登记受治理会话：原子配额 CAS + 建立审计（meta.AuditProfile
	// 指定动作码）。
	AdmitExternal(ctx context.Context, actor WsActor, meta HostedMeta, handle PtyHandle) (*Session, error)
	// Attach ready 首帧（含 meta.Target）+ 帧泵 + 读循环。
	Attach(ctx context.Context, sess *Session, conn WSConn) error
	// Abort 升级失败路径的对称回收（幂等）。
	Abort(ctx context.Context, sess *Session, reason string)
}

// 编译期断言：Service 实现被依赖契约（main 装配期注入消费方）。
var _ TerminalSessionHost = (*Service)(nil)

// CountByUser 返回该 userId 当前存续会话数与上限（合并计数，I-05：主机
// 终端 + 托管会话合计；供消费方在握手前预检并以 TERM_001 呈现）。
func (s *Service) CountByUser(ctx context.Context, userID int64) (current, limit int) {
	return s.registry.CountByUser(userID), s.limits.MaxConcurrent
}

// AdmitExternal 托管会话登记（不 spawn、不做任何容器侧校验）：原子配额
// CAS（Registry.Create，I-05 权威判定；配额已满 TERM_001——句柄由调用方
// 回收）→ 以 meta 组装会话（identity.source=container_exec、runUser=
// meta.RunUser、hosted=meta、auditProfile=meta.AuditProfile）→ 建立审计
// （失败 → 注销 → 关闭句柄 → TERM_006，D-06）。返回未附着会话
// （Conn=nil，等待 Attach 升级后接入帧通道）。
func (s *Service) AdmitExternal(ctx context.Context, actor WsActor, meta HostedMeta, handle PtyHandle) (*Session, error) {
	if handle == nil { // 句柄不满足形态 → 拒绝登记（TERM_004 语义）
		return nil, errcode.ErrPtySpawnFailed
	}
	sessionID, err := newSessionID()
	if err != nil {
		return nil, err
	}
	actorName := s.resolveActorName(ctx, actor)
	now := s.clock()
	sessCtx, cancel := context.WithCancel(context.Background())
	profile := meta.AuditProfile.normalize()
	sess := &Session{
		ID:              sessionID,
		UserID:          actor.UserID,
		Username:        actorName,
		PanelSessionRef: actor.RawToken,
		Identity:        RunIdentity{Source: IdentitySourceContainerExec}, // 消费方经 HostedMeta 给定（D-12）
		RunUser:         meta.RunUser,
		CreatedAt:       now,
		LastActiveAt:    now,
		PTY:             handle, // 消费方注入的外部句柄（同一 PtyHandle 形态，本模块零感知来源）
		ring:            newOutputRing(OutputRingSize),
		svc:             s,
		sessCtx:         sessCtx,
		cancelCtx:       cancel,
		HardDeadlineAt:  hardDeadline(now, s.limits.HardLimit),
		Hosted:          &meta,
		auditProfile:    profile,
	}
	sess.initSchedule(now)
	// 原子配额 CAS（同注册表合并计数；登记后经 Attach 接入帧通道）。
	if !s.registry.Create(sess) {
		cancel()
		return nil, errcode.ErrConcurrentLimit.WithData(map[string]int{
			"limit": s.limits.MaxConcurrent, "current": s.registry.CountByUser(actor.UserID)})
	}
	// 建立审计（动作码与对象类型取 auditProfile；失败 → 注销 + 关闭句柄 →
	// TERM_006 从严拒建，D-06——root 等价通道不容无痕开）。
	if err := s.audit.Record(ctx, AuditEntry{
		ActorID:    &actor.UserID,
		ActorName:  actorName,
		Category:   CategorySecurity,
		Action:     profile.ActionOpened,
		ObjectType: profile.ObjectType,
		ObjectID:   sess.ID,
		Detail: map[string]any{
			"identitySource": IdentitySourceContainerExec,
			"runUser":        meta.RunUser,
			"target":         meta.TargetName,
		},
		Result: ResultSuccess,
		Source: SourceWeb,
	}); err != nil {
		slog.ErrorContext(ctx, "terminal admit external: open audit failed, rejecting (TERM_006)", "err", err)
		s.registry.Remove(sess.ID)
		s.closeHandle(sess.PTY)
		cancel()
		return nil, errcode.ErrAuditUnavailable
	}
	return sess, nil
}

// closeHandle 关闭外部句柄（统一清理与拒绝路径共用：先 Kill 后 Wait——
// v1.4 被调用方约定 4；Kill / Wait 返回非 nil 只记运行日志、不中断）。
func (s *Service) closeHandle(h PtyHandle) {
	if h == nil {
		return
	}
	if err := h.Kill(); err != nil {
		slog.Warn("terminal hosted handle kill", "err", err)
	}
	if err := h.Wait(); err != nil {
		slog.Debug("terminal hosted handle wait", "err", err) // ErrExitStatusUnavailable 等——不伪造退出状态，仅记日志
	}
}

// initSchedule 初始化心跳与面板会话复核调度（托管会话在 AdmitExternal 与
// Attach 之间已在注册表内——调度锚定建立时刻，防首轮扫描立即误判）。
func (s *Session) initSchedule(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextPingAt = now.Add(s.svc.limits.PingInterval)
	s.nextRecheckAt = now.Add(s.svc.limits.RecheckInterval)
}
