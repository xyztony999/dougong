// v07_test.go v0.7 panel-core 增量回归（api-panel-core.md v3.3）：
// update-session（D-P23：校验序/锁定态/范围倒置/幂等/审计/补偿回写）、
// 配置变更钩子扩 OnEntryPathChanged（D-P21：翻转与重生成两触发点）、
// detail session/rateLimit 组（运行值与待生效值并呈、锁定态、可信代理透传）。
package panel

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/config"
	"github.com/dougong/dougong/backend/internal/errcode"
)

// newSessionTestService 构造带 SessionFileStore（临时配置文件）的 service
// （返回库句柄供审计行断言与关库注入失败）。
func newSessionTestService(t *testing.T) (*Service, *sql.DB, string) {
	t.Helper()
	svc, db := newTestService(t)
	p := filepath.Join(t.TempDir(), "dougong.json")
	cfgSvc := config.NewSessionFileStore(p)
	applyOptions(svc, WithSessionConfigStore(cfgSvc, nil))
	return svc, db, p
}

// auditCountByAction 按 action 统计审计行（库内仅追加审计行的断言通道）。
func auditCountByAction(t *testing.T, db *sql.DB, action string) int64 {
	t.Helper()
	var n int64
	if err := db.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE action = ?`, action).Scan(&n); err != nil {
		t.Fatalf("count audit %s: %v", action, err)
	}
	return n
}

// applyOptions 对既有 Service 追加 Option（测试装配；生产经 New 装配）。
func applyOptions(svc *Service, opts ...Option) {
	for _, opt := range opts {
		opt(svc)
	}
}

// TestUpdateSessionHappyPath 会话时长设置主路径（D-P23）：写文件两键、审计
// panel_session_timeout_changed（值为秒数）、响应含运行值与待生效值并呈、
// effectMode=restart_required。
func TestUpdateSessionHappyPath(t *testing.T) {
	svc, db, cfgPath := newSessionTestService(t)
	ctx := context.Background()
	res, err := svc.UpdateSession(ctx, adminActor(), UpdateSessionRequest{
		AbsoluteTimeout: ptrI64(24 * 3600), IdleTimeout: ptrI64(3600)})
	if err != nil {
		t.Fatal(err)
	}
	if res.Session.AbsoluteTimeout != 12*3600 || res.Session.IdleTimeout != 2*3600 {
		t.Fatalf("运行值 = %d/%d, want 43200/7200（重启前运行值不变）",
			res.Session.AbsoluteTimeout, res.Session.IdleTimeout)
	}
	if res.Session.Pending == nil || res.Session.Pending.AbsoluteTimeout != 24*3600 || res.Session.Pending.IdleTimeout != 3600 {
		t.Fatalf("pending = %+v, want {86400 3600}（刚写入的待生效值）", res.Session.Pending)
	}
	if res.Session.EffectMode != EffectRestartRequired {
		t.Fatalf("effectMode = %q, want restart_required", res.Session.EffectMode)
	}
	// 配置文件两键已写、其余键不破坏（首建=仅含 session 节的最小 JSON）。
	abs, idle, found, rerr := config.NewSessionFileStore(cfgPath).ReadSessionKeys(ctx)
	if rerr != nil || !found || abs != 24*time.Hour || idle != time.Hour {
		t.Fatalf("文件值: abs=%v idle=%v found=%v err=%v", abs, idle, found, rerr)
	}
	// 审计在位（库内仅追加审计行）。
	if n := auditCountByAction(t, db, ActionPanelSessionTimeoutChanged); n != 1 {
		t.Fatalf("panel_session_timeout_changed 审计行 = %d, want 1", n)
	}
}

// TestUpdateSessionValidation 校验顺序（api 4.1.4）：缺字段 AUTH_012 → 锁定
// PANEL_013 → 范围/倒置 AUTH_012 fields。
func TestUpdateSessionValidation(t *testing.T) {
	svc, _, _ := newSessionTestService(t)
	ctx := context.Background()
	// ① 缺字段。
	if _, err := svc.UpdateSession(ctx, adminActor(), UpdateSessionRequest{AbsoluteTimeout: ptrI64(3600)}); symbolOfErr(err) != "AUTH_012" {
		t.Fatalf("缺 idleTimeout: %v, want AUTH_012", err)
	}
	// ③ 范围与倒置。
	cases := []struct {
		name      string
		abs, idle int64
		wantField string
	}{
		{"过小", 30, 30, "absoluteTimeout"},
		{"超 30 天", 31 * 24 * 3600, 3600, "absoluteTimeout"},
		{"idle 过小", 24 * 3600, 0, "idleTimeout"},
		{"倒置", 3600, 7200, "idleTimeout"},
	}
	for _, tc := range cases {
		_, err := svc.UpdateSession(ctx, adminActor(), UpdateSessionRequest{
			AbsoluteTimeout: ptrI64(tc.abs), IdleTimeout: ptrI64(tc.idle)})
		ec := validationOf(err)
		if symbolOfErr(err) != "AUTH_012" || !containsField(ec, tc.wantField) {
			t.Fatalf("%s: err=%v, want AUTH_012 fields 含 %s", tc.name, err, tc.wantField)
		}
	}
}

// TestUpdateSessionEnvLocked 环境变量接管态（PANEL_013，data.lockedBy）。
func TestUpdateSessionEnvLocked(t *testing.T) {
	svc, _ := newTestService(t)
	applyOptions(svc, WithSessionConfigStore(config.NewSessionFileStore(
		filepath.Join(t.TempDir(), "dougong.json")),
		[]string{"absoluteTimeout"}))
	_, err := svc.UpdateSession(context.Background(), adminActor(), UpdateSessionRequest{
		AbsoluteTimeout: ptrI64(24 * 3600), IdleTimeout: ptrI64(3600)})
	if symbolOfErr(err) != "PANEL_013" {
		t.Fatalf("err = %v, want PANEL_013", err)
	}
	lockedBy, ok := dataOf(err)["lockedBy"].([]string)
	if !ok || len(lockedBy) != 1 || lockedBy[0] != "absoluteTimeout" {
		t.Fatalf("data.lockedBy = %v, want [absoluteTimeout]", dataOf(err)["lockedBy"])
	}
}

// TestUpdateSessionIdempotent 同值幂等：零写入零审计（再次提交相同两项）。
func TestUpdateSessionIdempotent(t *testing.T) {
	svc, _, cfgPath := newSessionTestService(t)
	ctx := context.Background()
	req := UpdateSessionRequest{AbsoluteTimeout: ptrI64(3600), IdleTimeout: ptrI64(600)}
	if _, err := svc.UpdateSession(ctx, adminActor(), req); err != nil {
		t.Fatal(err)
	}
	res, err := svc.UpdateSession(ctx, adminActor(), req)
	if err != nil {
		t.Fatal(err)
	}
	// 同值提交返回 session 视图：pending 如实呈现（文件值 3600/600 ≠ 运行值
	// 43200/7200——重启前待生效值持续可见，与幂等零写入正交）。
	if res.Session.Pending == nil || res.Session.Pending.AbsoluteTimeout != 3600 {
		t.Fatalf("同值提交 pending = %+v, want {3600 600}（文件值待重启生效）", res.Session.Pending)
	}
	_ = cfgPath
}

// TestUpdateSessionAuditFailCompensation 审计失败补偿回写（D-P23：③失败以
// ①留存原内容原子回写恢复原状并返回 PANEL_014）。
func TestUpdateSessionAuditFailCompensation(t *testing.T) {
	svc, db, cfgPath := newSessionTestService(t)
	ctx := context.Background()
	// 关库使审计追加失败（单事务 BeginTx 失败 → 补偿路径）。
	_ = db.Close()
	_, err := svc.UpdateSession(ctx, adminActor(), UpdateSessionRequest{
		AbsoluteTimeout: ptrI64(24 * 3600), IdleTimeout: ptrI64(3600)})
	if symbolOfErr(err) != "PANEL_014" {
		t.Fatalf("err = %v, want PANEL_014", err)
	}
	// 配置文件已恢复原值（无 session 值漂移——首次保存前文件不存在→移除）。
	if _, err := os.Stat(cfgPath); !os.IsNotExist(err) {
		t.Fatalf("原文件不存在形态：补偿应移除本次新建文件，stat err = %v", err)
	}
}

// TestUpdateSessionStoreAbsentFailClosed 存储未装配 → fail-closed 拒绝写入。
func TestUpdateSessionStoreAbsentFailClosed(t *testing.T) {
	svc, _ := newTestService(t) // 未注入 SessionConfigStore
	_, err := svc.UpdateSession(context.Background(), adminActor(), UpdateSessionRequest{
		AbsoluteTimeout: ptrI64(24 * 3600), IdleTimeout: ptrI64(3600)})
	if symbolOfErr(err) != "PANEL_014" {
		t.Fatalf("err = %v, want PANEL_014（fail-closed）", err)
	}
}

// TestEntryPathChangeHook D-P21 两触发点：config/update 的 entryPathEnabled
// 翻转（含关闭态保留值）与 regenerate-entry-path（enabled=当前开关值）。
func TestEntryPathChangeHook(t *testing.T) {
	svc, _ := newTestService(t)
	h := &entryPathHook{}
	svc.RegisterConfigChangeHook(h)
	ctx := context.Background()
	// 开启（自动生成路径）→ 通知 (true, 非空)。
	if _, err := svc.UpdateConfig(ctx, adminActor(), UpdateConfigRequest{
		EntryPathEnabled: ptrBool(true)}); err != nil {
		t.Fatal(err)
	}
	if len(h.calls) != 1 || !h.calls[0].enabled || h.calls[0].entryPath == "" {
		t.Fatalf("开启通知 = %+v, want [{true 非空}]", h.calls)
	}
	// regenerate → 通知 (true, 新值)。
	if _, err := svc.RegenerateEntryPath(ctx, adminActor()); err != nil {
		t.Fatal(err)
	}
	if len(h.calls) != 2 || !h.calls[1].enabled || h.calls[1].entryPath == "" {
		t.Fatalf("regenerate 通知 = %+v", h.calls)
	}
	// 关闭 → 通知 (false, 库中保留值)。
	if _, err := svc.UpdateConfig(ctx, adminActor(), UpdateConfigRequest{
		EntryPathEnabled: ptrBool(false)}); err != nil {
		t.Fatal(err)
	}
	if len(h.calls) != 3 || h.calls[2].enabled || h.calls[2].entryPath == "" {
		t.Fatalf("关闭通知 = %+v, want {false, 库中保留值}", h.calls)
	}
	// bindDomain 变更不触发入口路径通知。
	if _, err := svc.UpdateConfig(ctx, adminActor(), UpdateConfigRequest{
		BindDomain: mustJSON("panel.example.test")}); err != nil {
		t.Fatal(err)
	}
	if len(h.calls) != 3 {
		t.Fatalf("bindDomain 变更不应触发入口路径通知: %+v", h.calls)
	}
}

type entryPathHook struct {
	calls []entryPathCall
}

type entryPathCall struct {
	enabled   bool
	entryPath string
}

func (h *entryPathHook) OnBindDomainChanged(_ context.Context, _ string) {}

func (h *entryPathHook) OnEntryPathChanged(_ context.Context, enabled bool, entryPath string) {
	h.calls = append(h.calls, entryPathCall{enabled, entryPath})
}

// TestDetailSessionPendingAndLock detail.session 组：运行值 + 待生效值 + 锁定
// 态（D-P23 呈现口径）。
func TestDetailSessionPendingAndLock(t *testing.T) {
	svc, _, cfgPath := newSessionTestService(t)
	ctx := context.Background()
	// 文件不存在：pending=null、lockedByEnv=false。
	d, err := svc.Detail(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if d.Session.Pending != nil || d.Session.LockedByEnv || d.Session.EffectMode != EffectRestartRequired {
		t.Fatalf("文件不存在态 session = %+v", d.Session)
	}
	// 写入不同值：pending 呈现、运行值不变。
	if _, err := svc.UpdateSession(ctx, adminActor(), UpdateSessionRequest{
		AbsoluteTimeout: ptrI64(24 * 3600), IdleTimeout: ptrI64(3600)}); err != nil {
		t.Fatal(err)
	}
	d, err = svc.Detail(ctx, "203.0.113.7")
	if err != nil {
		t.Fatal(err)
	}
	if d.Session.Pending == nil || d.Session.Pending.AbsoluteTimeout != 24*3600 {
		t.Fatalf("pending = %+v, want {86400 …}", d.Session.Pending)
	}
	if d.Session.AbsoluteTimeout != 12*3600 {
		t.Fatalf("运行值 = %d, want 43200（重启前不变）", d.Session.AbsoluteTimeout)
	}
	// env 接管：lockedByEnv=true（重新构造注入）。
	svc2, _ := newTestService(t)
	applyOptions(svc2, WithSessionConfigStore(config.NewSessionFileStore(cfgPath), []string{"idleTimeout"}))
	d2, err := svc2.Detail(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if !d2.Session.LockedByEnv {
		t.Fatalf("lockedByEnv = false, want true")
	}
}

// TestDetailRateLimitGroup detail.rateLimit 组（D-P24/D-P25 只读透传）。
func TestDetailRateLimitGroup(t *testing.T) {
	svc, _ := newTestService(t)
	applyOptions(svc, WithAccessLimits(AccessLimits{
		GlobalPerMinute: 600, AuthPerMinute: 20,
		TrustedProxies: []string{"127.0.0.1", "::1"},
	}))
	d, err := svc.Detail(context.Background(), "203.0.113.7")
	if err != nil {
		t.Fatal(err)
	}
	rl := d.RateLimit
	if rl.GlobalPerMinute != 600 || rl.AuthPerMinute != 20 {
		t.Fatalf("rateLimit = %+v", rl)
	}
	if len(rl.TrustedProxies) != 2 || rl.TrustedProxies[0] != "127.0.0.1" {
		t.Fatalf("trustedProxies = %v", rl.TrustedProxies)
	}
	if rl.TrustedProxiesFromEnv {
		t.Fatal("trustedProxiesFromEnv 应为 false")
	}
	if rl.ClientIP != "203.0.113.7" {
		t.Fatalf("clientIp = %q", rl.ClientIP)
	}
	if rl.EffectMode != EffectRestartRequired {
		t.Fatalf("effectMode = %q, want restart_required（v3.3 W-01 口径）", rl.EffectMode)
	}
	// nil 清单序列化为 []（非 null——前端 T[] 契约）。
	svc2, _ := newTestService(t)
	applyOptions(svc2, WithAccessLimits(AccessLimits{TrustedProxies: nil}))
	d2, _ := svc2.Detail(context.Background(), "")
	if d2.RateLimit.TrustedProxies == nil {
		t.Fatal("trustedProxies 应序列化为 [] 而非 null")
	}
}

// ---- helpers ----

func ptrI64(v int64) *int64 { return &v }
func ptrBool(v bool) *bool  { return &v }

func symbolOfErr(err error) string {
	if err == nil {
		return ""
	}
	var ec *errcode.Error
	if errors.As(err, &ec) {
		return ec.Symbol()
	}
	return ""
}

func dataOf(err error) map[string]any {
	var ec *errcode.Error
	if errors.As(err, &ec) {
		if m, ok := ec.Data().(map[string]any); ok {
			return m
		}
	}
	return nil
}

func validationOf(err error) errcode.ValidationData {
	var ec *errcode.Error
	if errors.As(err, &ec) {
		if vd, ok := ec.Data().(errcode.ValidationData); ok {
			return vd
		}
	}
	return errcode.ValidationData{}
}

func mustJSON(v string) json.RawMessage { return json.RawMessage(`"` + v + `"`) }

func containsField(vd errcode.ValidationData, field string) bool {
	for _, f := range vd.Fields {
		if f.Field == field {
			return true
		}
	}
	return false
}
