// sessionconfig.go 是会话时长设置（v0.7 B6/D-P23，api-panel-core.md §4.1.4
// POST /panel/config/update-session）：写配置文件 session.absolute_timeout /
// session.idle_timeout 两键（time.Duration 字符串形态）、重启生效；运行值与
// 待生效值并呈；环境变量接管态拒绝（PANEL_013）；原子写失败如实报错
// （PANEL_014，配置文件保持原值）；审计追加失败以留存原内容补偿回写
// （「改了必有记录」，库内仅追加审计行，不触碰 panel_config/panel_cert）。
//
// 对已签发会话的影响（api v3.3 D-P23；业务规则权威 api-account-auth.md v2.4
// I-11）：生效到期 = min(签发时算定的到期, 签发时间 + 当前配置时长)——调小
// 后重启即让超时会话失效、调大不延长；空闲时限每次请求按当前配置重算。校验
// 落点在 account-auth 会话服务（本轮最小改动并已在报告标明）。
package panel

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// sessionCompensator 原内容快照通道（补偿回写用；api §4.1.5 SessionConfigStore
// 契约只含两键读写，快照/还原为 internal/config.SessionFileStore 的可选扩展
// ——实现方提供即走字节级精确恢复，否则退化为值级回写）。
type sessionCompensator interface {
	// ReadRaw 原文件字节留存（existed=false=文件原本不存在）。
	ReadRaw(ctx context.Context) (content []byte, existed bool, err error)
	// WriteRaw 原子回写留存内容（existed=false 时移除本次新建的文件——恢复
	// 「不存在」原状）。
	WriteRaw(ctx context.Context, content []byte, existed bool) error
}

// UpdateSession POST /panel/config/update-session（admin+CSRF）：会话时长
// 设置。校验顺序（api 4.1.4）：①字段类型与存在性（缺失/非整数 → AUTH_012
// fields）→ ②锁定态（DOUGONG_SESSION_* 接管 → PANEL_013 data.lockedBy）→
// ③范围与倒置（60s ≤ idleTimeout ≤ absoluteTimeout ≤ 30d）。幂等：两项与
// 配置文件当前值相同 → 零写入零审计直接返回 session 视图。
func (s *Service) UpdateSession(ctx context.Context, actor *authsvc.Identity, req UpdateSessionRequest) (*UpdateSessionResult, error) {
	// ① 字段类型与存在性（两项必填、整体替换）。
	fields := []errcode.FieldError{}
	if req.AbsoluteTimeout == nil {
		fields = append(fields, errcode.Field("absoluteTimeout", "absoluteTimeout 必填（单位秒）", "absoluteTimeout is required (in seconds)"))
	}
	if req.IdleTimeout == nil {
		fields = append(fields, errcode.Field("idleTimeout", "idleTimeout 必填（单位秒）", "idleTimeout is required (in seconds)"))
	}
	if len(fields) > 0 {
		return nil, errcode.ErrValidation.WithFields(fields...)
	}
	abs, idle := *req.AbsoluteTimeout, *req.IdleTimeout

	// ② 锁定态：会话时长被服务启动环境变量接管 → PANEL_013（data.lockedBy）。
	if len(s.sessionEnv) > 0 {
		return nil, errcode.ErrSessionEnvLocked.WithData(map[string]any{"lockedBy": append([]string{}, s.sessionEnv...)})
	}
	// 未装配存储（测试缺省/装配遗漏）→ fail-closed 拒绝写入。
	if s.sessionStore == nil {
		return nil, errcode.ErrConfigFileWriteFailed.WithData(map[string]any{
			"reason": i18n.B("会话配置存储不可用，无法保存", "Session configuration storage is unavailable; cannot save")})
	}

	// ③ 范围与倒置（SESSION_TIMEOUT_MIN ≤ idle ≤ absolute ≤ SESSION_TIMEOUT_MAX）。
	fields = validateSessionTimeouts(abs, idle)
	if len(fields) > 0 {
		return nil, errcode.ErrValidation.WithFields(fields...)
	}
	absDur, idleDur := time.Duration(abs)*time.Second, time.Duration(idle)*time.Second

	// 原值读取（幂等判定 + 补偿基线 + 审计 before）。
	curAbs, curIdle, found, readErr := s.sessionStore.ReadSessionKeys(ctx)
	// 幂等：与配置文件当前值相同 → 零写入零审计。
	if readErr == nil && found && curAbs == absDur && curIdle == idleDur {
		return &UpdateSessionResult{Session: s.sessionView(ctx)}, nil
	}

	// ①读原文件内容留存 → ②原子写新内容 → ③追加审计；③失败以留存原内容
	// 原子回写（恢复原状）并返回 PANEL_014（文件与库无法同事务，以补偿代替
	// 回滚）；回写亦败时记错误日志并如实返回（D-P23）。
	snapshot, existed, snapErr := readSessionSnapshot(ctx, s.sessionStore)
	if snapErr != nil {
		return nil, errcode.ErrConfigFileWriteFailed.WithData(map[string]any{"reason": snapErr.Error()})
	}
	if err := s.sessionStore.WriteSessionKeys(ctx, absDur, idleDur); err != nil {
		return nil, errcode.ErrConfigFileWriteFailed.WithData(map[string]any{"reason": err.Error()})
	}
	beforeAbs, beforeIdle := s.sessionBeforeValues(curAbs, curIdle, found, readErr)
	deltas := sessionDeltas(beforeAbs, beforeIdle, abs, idle)
	if err := s.auditSessionChange(ctx, actor, deltas); err != nil {
		return nil, s.rollbackSessionFile(ctx, snapshot, existed, curAbs, curIdle, found, err)
	}
	return &UpdateSessionResult{Session: s.sessionView(ctx)}, nil
}

// validateSessionTimeouts 范围与倒置校验（AUTH_012 fields 逐项）。
func validateSessionTimeouts(abs, idle int64) []errcode.FieldError {
	fields := []errcode.FieldError{}
	if abs < int64(SessionTimeoutMin/time.Second) {
		fields = append(fields, errcode.Field("absoluteTimeout",
			"会话时长不能小于 1 分钟", "Session timeout cannot be less than 1 minute"))
	}
	if abs > int64(SessionTimeoutMax/time.Second) {
		fields = append(fields, errcode.Field("absoluteTimeout",
			"会话时长不能超过 30 天", "Session timeout cannot exceed 30 days"))
	}
	if idle < int64(SessionTimeoutMin/time.Second) {
		fields = append(fields, errcode.Field("idleTimeout",
			"空闲时限不能小于 1 分钟", "Idle timeout cannot be less than 1 minute"))
	}
	if idle > abs {
		fields = append(fields, errcode.Field("idleTimeout",
			"空闲时限不能大于会话时长", "Idle timeout cannot exceed session timeout"))
	}
	return fields
}

// readSessionSnapshot 原文件字节留存（compensator 可用时；否则 nil 跳过——
// 退化为值级回写）。
func readSessionSnapshot(ctx context.Context, st SessionConfigStore) (content []byte, existed bool, err error) {
	comp, ok := st.(sessionCompensator)
	if !ok {
		return nil, false, nil
	}
	content, existed, err = comp.ReadRaw(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("panel: session file snapshot: %w", err)
	}
	return content, existed, nil
}

// sessionBeforeValues 审计 before 值（秒）：文件原值优先；文件不存在/不可读
// 时以运行值记录（如实——本次保存即首个文件值或读态不可确认）。
func (s *Service) sessionBeforeValues(curAbs, curIdle time.Duration, found bool, readErr error) (int64, int64) {
	if readErr == nil && found {
		return int64(curAbs / time.Second), int64(curIdle / time.Second)
	}
	return int64(s.sessions.AbsoluteTimeout / time.Second), int64(s.sessions.IdleTimeout / time.Second)
}

// sessionDeltas 审计 detail={field,before,after}[]（值恒两项——整体替换语义）。
func sessionDeltas(beforeAbs, beforeIdle, abs, idle int64) []fieldDelta {
	return []fieldDelta{
		{Field: "absoluteTimeout", Before: beforeAbs, After: abs},
		{Field: "idleTimeout", Before: beforeIdle, After: idle},
	}
}

// rollbackSessionFile 审计失败后的补偿回写：字节级快照优先（existed=false 时
// 移除本次新建文件，恢复「不存在」原状）；compensator 不可用时退化为值级
// 回写（文件原不存在则无从回写，保留新文件并记错误日志——运行值仍是权威，
// 重启后生效值=文件值，此降级路径如实暴露）。
func (s *Service) rollbackSessionFile(ctx context.Context, snapshot []byte, existed bool,
	curAbs, curIdle time.Duration, found bool, cause error) error {
	if comp, ok := s.sessionStore.(sessionCompensator); ok {
		// 文件原不存在 → 移除本次新建文件恢复「不存在」原状；原存在 → 字节级
		// 精确回写留存内容。
		if rerr := comp.WriteRaw(ctx, snapshot, existed); rerr != nil {
			cause = fmt.Errorf(i18n.T(ctx, "%v（回写原值亦失败: %v）", "%v (rollback write also failed: %v)"), cause, rerr)
			slog.ErrorContext(ctx, "panel: update-session rollback failed", "err", rerr)
		}
		return errcode.ErrConfigFileWriteFailed.WithData(map[string]any{"reason": cause.Error()})
	}
	if found {
		if rerr := s.sessionStore.WriteSessionKeys(ctx, curAbs, curIdle); rerr != nil {
			cause = fmt.Errorf(i18n.T(ctx, "%v（回写原值亦失败: %v）", "%v (rollback write also failed: %v)"), cause, rerr)
			slog.ErrorContext(ctx, "panel: update-session rollback failed", "err", rerr)
		}
		return errcode.ErrConfigFileWriteFailed.WithData(map[string]any{"reason": cause.Error()})
	}
	slog.ErrorContext(ctx, "panel: update-session audit failed without restorable snapshot", "err", cause)
	return errcode.ErrConfigFileWriteFailed.WithData(map[string]any{"reason": cause.Error()})
}

// auditSessionChange 追加会话时长变更审计（R-03；库内仅追加审计行——I-05 精神）。
func (s *Service) auditSessionChange(ctx context.Context, actor *authsvc.Identity, deltas []fieldDelta) error {
	tx, err := s.st.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("panel: session audit tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := tx.Audit().Append(ctx, auditEntry(actor, ActionPanelSessionTimeoutChanged, ObjectTypePanelConfig, deltas), s.now()); err != nil {
		return fmt.Errorf("panel: session audit append: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("panel: session audit commit: %w", err)
	}
	return nil
}
