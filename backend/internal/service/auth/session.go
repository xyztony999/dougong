package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
)

// VerifyToken 验证会话（AuthRequired 中间件消费）：
// I-11 计算态判定（revoked/expired）+ 滑动续期（Touch last_active_at/
// idle_expires_at，ADR-019）。无效→AUTH_001；过期→AUTH_002。
//
// v0.7（api-account-auth.md v2.4 I-11 / api-panel-core.md v3.3 D-P23，会话
// 时长上限规则）：生效到期 = min(签发时算定的到期, 签发时间 + 当前配置的
// 绝对时长)——调小时长并重启面板后，已超出新时长的会话即失效；调大不延长
// 已签发会话。空闲时限每次请求按当前配置重算（滑动语义不变）：空闲到期 =
// last_active_at + 当前配置空闲时限（配置随启动读入，存储的 idle_expires_at
// 为签发/上次续期时旧配置的算定值，只作下行兼容不再单独判过期）。
func (s *Service) sessionAlive(sess storeauth.Session, now time.Time) bool {
	if sess.RevokedAt != nil {
		return false
	}
	expiresAt := sess.ExpiresAt
	if capAt := sess.CreatedAt.Add(s.policy.AbsoluteTimeout); expiresAt.After(capAt) {
		expiresAt = capAt // 绝对时长按当前配置对已签发会话设上限（调大不延长）
	}
	idleCap := sess.LastActiveAt.Add(s.policy.IdleTimeout)
	return now.Before(expiresAt) && now.Before(idleCap)
}

func (s *Service) VerifyToken(ctx context.Context, rawToken string) (*Identity, error) {
	now := s.now()
	hash := sha256Hex(rawToken)
	sess, err := s.st.Sessions().GetByTokenHash(ctx, hash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errcode.ErrUnauthenticated
	}
	if err != nil {
		return nil, fmt.Errorf("auth: verify get session: %w", err)
	}
	if !s.sessionAlive(sess, now) {
		if sess.RevokedAt != nil {
			return nil, errcode.ErrUnauthenticated // I-13 吊销立即生效
		}
		return nil, errcode.ErrSessionExpired // D-03 计算态过期
	}
	u, err := s.st.Users().GetByID(ctx, sess.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errcode.ErrUnauthenticated
	}
	if err != nil {
		return nil, fmt.Errorf("auth: verify get user: %w", err)
	}
	pctx := i18n.WithLanguage(ctx, s.UserLanguage(ctx, u.ID))
	prof, err := s.resolveUserProfile(pctx, s.st.Roles(), u)
	if err != nil {
		return nil, err
	}
	// 滑动续期：写失败不影响本次认证（记日志），下次请求重试。
	idle := now.Add(s.policy.IdleTimeout)
	if err := s.st.Sessions().Touch(ctx, hash, now, idle); err != nil {
		slog.WarnContext(ctx, "auth: session touch failed", "digest", sess.Digest(), "err", err)
	}
	perms := prof.Permissions
	if perms == nil {
		perms = []string{}
	}
	return &Identity{
		UserID:        u.ID,
		Username:      u.Username,
		Role:          prof.RoleCode,
		RoleName:      prof.RoleName,
		Permissions:   perms,
		TokenHash:     hash,
		SessionDigest: sess.Digest(),
		CsrfToken:     sess.CsrfToken,
		ExpiresAt:     sess.ExpiresAt,
	}, nil
}

// VerifyWs 是 SessionAuthService.VerifyWs OHS（R-18，terminal WS 握手与
// db-tools gating 复用）：与 VerifyToken 同一 I-11 判定（含 v0.7 会话时长
// 上限规则——绝对时长按当前配置对已签发会话设上限、空闲按当前配置重算），
// 只读不续期。
func (s *Service) VerifyWs(ctx context.Context, rawToken string) (userID int64, role string, err error) {
	now := s.now()
	sess, err := s.st.Sessions().GetByTokenHash(ctx, sha256Hex(rawToken))
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", errcode.ErrUnauthenticated
	}
	if err != nil {
		return 0, "", fmt.Errorf("auth: verify ws get session: %w", err)
	}
	if !s.sessionAlive(sess, now) {
		if sess.RevokedAt != nil {
			return 0, "", errcode.ErrUnauthenticated
		}
		return 0, "", errcode.ErrSessionExpired
	}
	u, err := s.st.Users().GetByID(ctx, sess.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", errcode.ErrUnauthenticated
	}
	if err != nil {
		return 0, "", fmt.Errorf("auth: verify ws get user: %w", err)
	}
	pctx := i18n.WithLanguage(ctx, s.UserLanguage(ctx, u.ID))
	prof, err := s.resolveUserProfile(pctx, s.st.Roles(), u)
	if err != nil {
		return 0, "", err
	}
	return u.ID, prof.RoleCode, nil
}

// Logout POST /auth/session/logout：吊销当前会话（self_logout）+ 审计 logout。
func (s *Service) Logout(ctx context.Context, id *Identity, rawToken string) error {
	now := s.now()
	return s.withTx(ctx, func(tx *storeauth.TxStore) error {
		if err := tx.Sessions().Revoke(ctx, sha256Hex(rawToken), now, storeauth.EndReasonSelfLogout); err != nil {
			return fmt.Errorf("logout revoke: %w", err)
		}
		entry := actorEntry(id, audit.CategorySecurity, audit.ActionLogout, audit.ObjectTypeSession, id.SessionDigest)
		return tx.Audit().Append(ctx, entry, now)
	})
}

// ListSessions GET /auth/session/list：有效会话清单（I-11），lastActiveAt 倒序，
// current 标记当前会话；脱敏不下发 token 哈希与 csrf_token。
// UserAgent 为登录时记录的请求头原值（v0.7 B5②/D-12 下发；旧会话无值为 null）。
func (s *Service) ListSessions(ctx context.Context, id *Identity) ([]SessionItem, error) {
	now := s.now()
	sessions, err := s.st.Sessions().ListActive(ctx, now)
	if err != nil {
		return nil, fmt.Errorf("auth: list sessions: %w", err)
	}
	items := make([]SessionItem, 0, len(sessions))
	for _, sess := range sessions {
		ip := ""
		if sess.SourceIP != nil {
			ip = *sess.SourceIP
		}
		items = append(items, SessionItem{
			ID:           sess.Digest(),
			Username:     sess.Username,
			CreatedAt:    sess.CreatedAt,
			LastActiveAt: sess.LastActiveAt,
			SourceIP:     ip,
			UserAgent:    sess.UserAgent,
			Current:      sess.Digest() == id.SessionDigest,
		})
	}
	return items, nil
}

// RevokeSession POST /auth/session/revoke（admin）：强制下线目标有效会话
// （end_reason=forced_logout）+ 审计 force_logout；不得吊销当前会话自身
// （登出走 logout，设计文档 §4.2.4）。
func (s *Service) RevokeSession(ctx context.Context, actor *Identity, sessionID string) error {
	now := s.now()
	target, err := s.st.Sessions().FindActiveByDigest(ctx, sessionID, now)
	if errors.Is(err, sql.ErrNoRows) {
		return invalid(errcode.Field("sessionId", "会话不存在或已失效", "Session does not exist or has expired"))
	}
	if err != nil {
		return fmt.Errorf("auth: revoke find session: %w", err)
	}
	if target.Digest() == actor.SessionDigest {
		return invalid(errcode.Field("sessionId", "不能吊销当前会话，请使用登出", "Cannot revoke the current session; use logout instead"))
	}
	return s.withTx(ctx, func(tx *storeauth.TxStore) error {
		if err := tx.Sessions().Revoke(ctx, target.TokenHash, now, storeauth.EndReasonForcedLogout); err != nil {
			return fmt.Errorf("revoke session: %w", err)
		}
		entry := actorEntry(actor, audit.CategoryChange, audit.ActionForceLogout, audit.ObjectTypeSession, target.Digest())
		entry.Detail = map[string]any{"username": target.Username, "sourceIp": deref(target.SourceIP)}
		return tx.Audit().Append(ctx, entry, now)
	})
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
