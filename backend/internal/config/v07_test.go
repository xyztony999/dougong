// v07_test.go v0.7 配置增量回归（api-panel-core.md v3.0 §3.4 D-P24/D-P25/
// D-P23）：访问频次阈值键校验（非法启动失败）、trusted_proxies 顶层键与环境
// 变量覆盖标记、SessionFileStore 两键读写与原子形态（只改两键、其余键保留、
// 文件不存在创建最小 JSON、env 接管键判定）。
package config

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeTestConfig(t *testing.T, dir, content string) string {
	t.Helper()
	p := filepath.Join(dir, "dougong.json")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return p
}

// TestRateLimitKeysValidation ratelimit.* 取值范围 1..1,000,000，非法启动失败
// （D-P24⑧ fail-fast；阈值不允许为 0——不提供关闭）。
func TestRateLimitKeysValidation(t *testing.T) {
	base := `{"ratelimit":{"global_per_minute":600,"auth_per_minute":20}}`
	if _, err := Load(writeTestConfig(t, t.TempDir(), base)); err != nil {
		t.Fatalf("合法阈值不应失败: %v", err)
	}
	for name, body := range map[string]string{
		"global 为 0": `{"ratelimit":{"global_per_minute":0,"auth_per_minute":20}}`,
		"auth 为 0":   `{"ratelimit":{"global_per_minute":600,"auth_per_minute":0}}`,
		"global 超限":  `{"ratelimit":{"global_per_minute":1000001,"auth_per_minute":20}}`,
		"auth 负数":    `{"ratelimit":{"global_per_minute":600,"auth_per_minute":-5}}`,
	} {
		if _, err := Load(writeTestConfig(t, t.TempDir(), body)); err == nil {
			t.Fatalf("%s: 非法阈值应启动失败", name)
		}
	}
}

// TestTrustedProxiesDefaultsAndEnv trusted_proxies 默认信任本机回环地址
// （D-P25 用户裁决）；DOUGONG_TRUSTED_PROXIES 逗号分隔非空覆盖并置 FromEnv
// 标记（此时改配置文件不生效——detail.trustedProxiesFromEnv 依据）；非法项
// 启动失败；空列表=不信任任何转发头（合法取值）。
func TestTrustedProxiesDefaultsAndEnv(t *testing.T) {
	cfg, err := Load(writeTestConfig(t, t.TempDir(), `{}`))
	if err != nil {
		t.Fatalf("默认配置: %v", err)
	}
	if len(cfg.TrustedProxies) != 2 || cfg.TrustedProxies[0] != "127.0.0.1" || cfg.TrustedProxies[1] != "::1" {
		t.Fatalf("默认 trusted_proxies = %v, want [127.0.0.1 ::1]", cfg.TrustedProxies)
	}
	if cfg.TrustedProxiesFromEnv {
		t.Fatal("默认不应标记 FromEnv")
	}
	if _, err := Load(writeTestConfig(t, t.TempDir(), `{"trusted_proxies":["not-ip"]}`)); err == nil {
		t.Fatal("非法 CIDR/IP 应启动失败")
	}
	if _, err := Load(writeTestConfig(t, t.TempDir(), `{"trusted_proxies":[]}`)); err != nil {
		t.Fatalf("空列表（不信任任何转发头）应合法: %v", err)
	}
	if _, err := Load(writeTestConfig(t, t.TempDir(), `{"trusted_proxies":["10.0.0.0/8","192.168.1.2"]}`)); err != nil {
		t.Fatalf("CIDR 与 IP 混排应合法: %v", err)
	}
	t.Setenv("DOUGONG_TRUSTED_PROXIES", "198.51.100.0/24, 203.0.113.5")
	cfg, err = Load(writeTestConfig(t, t.TempDir(), `{"trusted_proxies":["127.0.0.1"]}`))
	if err != nil {
		t.Fatalf("env 覆盖加载: %v", err)
	}
	if !cfg.TrustedProxiesFromEnv {
		t.Fatal("env 覆盖应置 FromEnv=true")
	}
	if len(cfg.TrustedProxies) != 2 || cfg.TrustedProxies[0] != "198.51.100.0/24" || cfg.TrustedProxies[1] != "203.0.113.5" {
		t.Fatalf("env 覆盖列表 = %v", cfg.TrustedProxies)
	}
}

// TestSessionFileStoreRoundTrip SessionFileStore 两键读写（D-P23）：只改
// session 两键、其余键原样保留；time.Duration 字符串形态；读兼容整数秒。
func TestSessionFileStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	p := writeTestConfig(t, dir, `{
  "addr": "127.0.0.1:8687",
  "session": {"absolute_timeout": "12h0m0s", "idle_timeout": "2h0m0s"},
  "cookie_secure": true
}`)
	store := NewSessionFileStore(p)
	ctx := context.Background()
	abs, idle, found, err := store.ReadSessionKeys(ctx)
	if err != nil || !found || abs != 12*time.Hour || idle != 2*time.Hour {
		t.Fatalf("读取: abs=%v idle=%v found=%v err=%v", abs, idle, found, err)
	}
	if err := store.WriteSessionKeys(ctx, 24*time.Hour, 30*time.Minute); err != nil {
		t.Fatalf("写入: %v", err)
	}
	// 其余键原样保留、两键更新。
	raw, _ := os.ReadFile(p)
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("回读解析: %v", err)
	}
	if doc["cookie_secure"] != true || doc["addr"] != "127.0.0.1:8687" {
		t.Fatalf("其余键丢失: %v", doc)
	}
	abs, idle, found, err = store.ReadSessionKeys(ctx)
	if err != nil || !found || abs != 24*time.Hour || idle != 30*time.Minute {
		t.Fatalf("写后读取: abs=%v idle=%v found=%v err=%v", abs, idle, found, err)
	}
}

// TestSessionFileStoreIntegerSeconds 读兼容整数秒书写（parseDuration 既有口径）。
func TestSessionFileStoreIntegerSeconds(t *testing.T) {
	p := writeTestConfig(t, t.TempDir(), `{"session":{"absolute_timeout":43200,"idle_timeout":7200}}`)
	abs, idle, found, err := NewSessionFileStore(p).ReadSessionKeys(context.Background())
	if err != nil || !found || abs != 12*time.Hour || idle != 2*time.Hour {
		t.Fatalf("整数秒读取: abs=%v idle=%v found=%v err=%v", abs, idle, found, err)
	}
}

// TestSessionFileStoreAbsent file 不存在 → found=false 零值 nil err
// （detail.pending 的 null 语义）；不存在时写入创建仅含 session 节的最小 JSON。
func TestSessionFileStoreAbsent(t *testing.T) {
	p := filepath.Join(t.TempDir(), "dougong.json")
	store := NewSessionFileStore(p)
	ctx := context.Background()
	_, _, found, err := store.ReadSessionKeys(ctx)
	if err != nil || found {
		t.Fatalf("文件不存在: found=%v err=%v, want false/nil", found, err)
	}
	if err := store.WriteSessionKeys(ctx, time.Hour, 20*time.Minute); err != nil {
		t.Fatalf("首建写入: %v", err)
	}
	raw, _ := os.ReadFile(p)
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("最小 JSON 解析: %v", err)
	}
	if _, ok := doc["session"]; !ok {
		t.Fatalf("首建文件缺 session 节: %s", raw)
	}
	if abs, idle, found, _ := store.ReadSessionKeys(ctx); !found || abs != time.Hour || idle != 20*time.Minute {
		t.Fatalf("首建回读: %v %v %v", abs, idle, found)
	}
}

// TestSessionFileStoreMissingKeys 文件存在但缺键 → found=false（不虚构默认值）。
func TestSessionFileStoreMissingKeys(t *testing.T) {
	p := writeTestConfig(t, t.TempDir(), `{"addr":"x"}`)
	_, _, found, err := NewSessionFileStore(p).ReadSessionKeys(context.Background())
	if err != nil || found {
		t.Fatalf("缺键: found=%v err=%v, want false/nil", found, err)
	}
}

// TestSessionFileStoreRawSnapshot 快照/还原通道（update-session 补偿回写
// D-P23①③：审计失败以留存原内容原子回写；文件原不存在→移除恢复原状）。
func TestSessionFileStoreRawSnapshot(t *testing.T) {
	dir := t.TempDir()
	p := writeTestConfig(t, dir, `{"cookie_secure":true,"session":{"absolute_timeout":"1h","idle_timeout":"30m"}}`)
	store := NewSessionFileStore(p)
	ctx := context.Background()
	content, existed, err := store.ReadRaw(ctx)
	if err != nil || !existed || len(content) == 0 {
		t.Fatalf("快照: existed=%v err=%v", existed, err)
	}
	if err := store.WriteSessionKeys(ctx, 2*time.Hour, time.Hour); err != nil {
		t.Fatalf("写入: %v", err)
	}
	if err := store.WriteRaw(ctx, content, existed); err != nil {
		t.Fatalf("还原: %v", err)
	}
	if abs, idle, found, _ := store.ReadSessionKeys(ctx); !found || abs != time.Hour || idle != 30*time.Minute {
		t.Fatalf("还原后应回到原值: %v %v %v", abs, idle, found)
	}
	// 文件原不存在形态：还原=移除本次新建文件。
	p2 := filepath.Join(dir, "absent.json")
	s2 := NewSessionFileStore(p2)
	if _, existed, err := s2.ReadRaw(ctx); err != nil || existed {
		t.Fatalf("不存在快照: existed=%v err=%v", existed, err)
	}
	_ = s2.WriteSessionKeys(ctx, time.Hour, time.Minute)
	if err := s2.WriteRaw(ctx, nil, false); err != nil {
		t.Fatalf("移除还原: %v", err)
	}
	if _, err := os.Stat(p2); !os.IsNotExist(err) {
		t.Fatalf("文件应被移除恢复「不存在」原状: %v", err)
	}
}

// TestSessionEnvLockedKeys env 接管键判定（PANEL_013 锁定态判据）。
func TestSessionEnvLockedKeys(t *testing.T) {
	t.Setenv("DOUGONG_SESSION_ABSOLUTE_TIMEOUT", "8h")
	locked := SessionEnvLockedKeys()
	if len(locked) != 1 || locked[0] != "absoluteTimeout" {
		t.Fatalf("locked = %v, want [absoluteTimeout]", locked)
	}
	t.Setenv("DOUGONG_SESSION_IDLE_TIMEOUT", "1h")
	locked = SessionEnvLockedKeys()
	if len(locked) != 2 {
		t.Fatalf("locked = %v, want 两键均接管", locked)
	}
}
