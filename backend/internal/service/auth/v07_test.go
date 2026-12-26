// v07_test.go 会话时长上限规则回归（v0.7，api-account-auth.md v2.4 I-11 /
// api-panel-core.md v3.3 D-P23，Gate 1 W-08）：
// 生效到期 = min(签发时算定的到期, 签发时间 + 当前配置的绝对时长)——调小并
// 重启后超时会话即失效、调大不延长；空闲时限每次请求按当前配置重算（滑动
// 语义不变）。校验落点在 VerifyToken/VerifyWs 共用的 sessionAlive。
package auth

import (
	"testing"
	"time"

	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
)

// TestSessionAliveAbsoluteCap 当前配置绝对时长对已签发会话设上限：
//   - 旧配置（2h）签发的会话 ExpiresAt=签发+2h；新配置 30min → 31 分钟后判
//     过期（min 规则生效——调小重启即让超时会话失效）；
//   - 旧配置 30min 签发、新配置 2h → 31 分钟时仍有效（调大不延长，但旧到期
//     之前不受影响）。
func TestSessionAliveAbsoluteCap(t *testing.T) {
	created := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name      string
		configAbs time.Duration // 当前配置绝对时长
		expiresAt time.Time     // 签发时算定的到期（库中值）
		now       time.Time     // 校验时刻
		wantAlive bool
	}{
		{"新配置更短：超出新时长的会话失效", 30 * time.Minute,
			created.Add(2 * time.Hour), created.Add(31 * time.Minute), false},
		{"新配置更短：新时长内仍有效", 30 * time.Minute,
			created.Add(2 * time.Hour), created.Add(20 * time.Minute), true},
		{"新配置更长：不延长已签发会话（新上限未触及）", 2 * time.Hour,
			created.Add(30 * time.Minute), created.Add(20 * time.Minute), true},
		{"新配置更长：库中到期仍生效（min 取签发算定值）", 2 * time.Hour,
			created.Add(30 * time.Minute), created.Add(31 * time.Minute), false},
		{"空闲按当前配置重算：超当前空闲即失效", 2 * time.Hour,
			created.Add(2 * time.Hour), created.Add(90 * time.Minute), false},
	}
	for _, tc := range cases {
		sess := storeauth.Session{
			TokenHash: "h", UserID: 1, CreatedAt: created, LastActiveAt: created,
			ExpiresAt: tc.expiresAt, IdleExpiresAt: created.Add(999 * time.Hour), // 库中空闲远期——不参与判定
		}
		s := &Service{policy: SessionPolicy{AbsoluteTimeout: tc.configAbs, IdleTimeout: 60 * time.Minute}}
		if got := s.sessionAlive(sess, tc.now); got != tc.wantAlive {
			t.Fatalf("%s: sessionAlive = %v, want %v", tc.name, got, tc.wantAlive)
		}
	}
}

// TestSessionAliveRevoked 吊销立即生效（I-13 语义在 sessionAlive 保持）。
func TestSessionAliveRevoked(t *testing.T) {
	created := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	revoked := created.Add(time.Minute)
	sess := storeauth.Session{
		CreatedAt: created, LastActiveAt: created,
		ExpiresAt: created.Add(2 * time.Hour), IdleExpiresAt: created.Add(time.Hour),
		RevokedAt: &revoked,
	}
	s := &Service{policy: SessionPolicy{AbsoluteTimeout: time.Hour, IdleTimeout: time.Hour}}
	if s.sessionAlive(sess, created.Add(2*time.Minute)) {
		t.Fatal("已吊销会话应判不存活")
	}
}
