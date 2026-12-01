// sessionfile.go 是会话时长两键的配置文件存储（v0.7 D-P23，api-panel-core.md
// §4.1.5 SessionConfigStore 仓储契约的 internal/config 适配器实现）：只改写
// session.absolute_timeout / session.idle_timeout 两键、其余键原样保留、原子
// 写（同目录临时文件 → rename）。main 装配注入 panel-core Service；测试注入
// 替身（D-P23 装配条款）。值形态为 time.Duration 字符串（读兼容整数秒，
// parseDuration 既有口径）。
package config

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

// SessionFileStore 会话两键的配置文件读写（路径=面板配置文件 dougong.json）。
type SessionFileStore struct {
	path string
}

// sessionKeyView 会话两键的宽松读取视图（写值形态为 time.Duration 字符串，
// 读兼容整数秒书写——json number 亦可；与 parseDuration 既有口径一致）。
type sessionKeyView struct {
	AbsoluteTimeout sessionKV `json:"absolute_timeout"`
	IdleTimeout     sessionKV `json:"idle_timeout"`
}

// sessionKV 兼容字符串与数字两种 JSON 形态的键值。
type sessionKV string

func (v *sessionKV) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if len(s) >= 2 && s[0] == '"' {
		var str string
		if err := json.Unmarshal(b, &str); err != nil {
			return err
		}
		*v = sessionKV(str)
		return nil
	}
	// 数字（整数秒）/字面量原样保留，交由 parseDuration 判定。
	*v = sessionKV(s)
	return nil
}

func (v sessionKV) String() string { return string(v) }

// NewSessionFileStore 构造（path 非空；main 以 -config 解析后的路径注入）。
func NewSessionFileStore(path string) *SessionFileStore {
	return &SessionFileStore{path: path}
}

// Path 配置文件路径（测试断言用）。
func (s *SessionFileStore) Path() string { return s.path }

// ReadSessionKeys 读取会话两键（文件不存在 → found=false 零值 nil err——
// detail.pending 的 null 语义；文件存在但缺键/键非法 → found=false 如实，
// 不虚构默认值）。
func (s *SessionFileStore) ReadSessionKeys(_ context.Context) (absolute, idle time.Duration, found bool, err error) {
	raw, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, 0, false, nil
		}
		return 0, 0, false, fmt.Errorf("config: read %s: %w", s.path, err)
	}
	var doc struct {
		Session sessionKeyView `json:"session"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return 0, 0, false, fmt.Errorf("config: parse %s: %w", s.path, err)
	}
	if doc.Session.AbsoluteTimeout == "" || doc.Session.IdleTimeout == "" {
		return 0, 0, false, nil
	}
	absolute, err = parseDuration(doc.Session.AbsoluteTimeout.String())
	if err != nil {
		return 0, 0, false, fmt.Errorf("config: session.absolute_timeout %q invalid: %w", doc.Session.AbsoluteTimeout, err)
	}
	idle, err = parseDuration(doc.Session.IdleTimeout.String())
	if err != nil {
		return 0, 0, false, fmt.Errorf("config: session.idle_timeout %q invalid: %w", doc.Session.IdleTimeout, err)
	}
	return absolute, idle, true, nil
}

// WriteSessionKeys 只改写会话两键（其余键原样保留；文件不存在则创建仅含
// session 节的最小 JSON）。写盘走「读原内容 → 临时文件 → rename」原子替换，
// 任一步失败整体失败且原文件保持原值（不留半写，D-P23）。
func (s *SessionFileStore) WriteSessionKeys(_ context.Context, absolute, idle time.Duration) error {
	root := map[string]json.RawMessage{}
	if raw, err := os.ReadFile(s.path); err == nil {
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &root); err != nil {
				return fmt.Errorf("config: parse %s: %w", s.path, err)
			}
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("config: read %s: %w", s.path, err)
	}
	var node map[string]json.RawMessage
	if raw, ok := root["session"]; ok {
		if err := json.Unmarshal(raw, &node); err != nil {
			return fmt.Errorf("config: parse session node: %w", err)
		}
	}
	if node == nil {
		node = map[string]json.RawMessage{}
	}
	node["absolute_timeout"] = rawJSON(absolute.String())
	node["idle_timeout"] = rawJSON(idle.String())
	sessionRaw, err := json.Marshal(node)
	if err != nil {
		return fmt.Errorf("config: encode session node: %w", err)
	}
	root["session"] = sessionRaw
	content, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return fmt.Errorf("config: encode %s: %w", s.path, err)
	}
	content = append(content, '\n')
	// 原子写：同目录临时文件 + rename（同文件系统原子替换；D-P23 任一步失败
	// 整体失败，配置文件保持原值）。
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, content, 0o600); err != nil {
		return fmt.Errorf("config: write %s: %w", tmp, err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("config: replace %s: %w", s.path, err)
	}
	return nil
}

// rawJSON 字符串 → JSON 字符串字面量（字符串 marshal 恒成功，错误分支不可达）。
func rawJSON(v string) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

// ReadRaw 原文件字节留存（panel-core update-session 补偿回写基线，D-P23①；
// existed=false=文件原本不存在）。
func (s *SessionFileStore) ReadRaw(_ context.Context) (content []byte, existed bool, err error) {
	raw, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("config: read %s: %w", s.path, err)
	}
	return raw, true, nil
}

// WriteRaw 原子回写留存内容（panel-core 补偿：existed=false 时移除本次新建的
// 文件——恢复「不存在」原状；写入与既有 WriteSessionKeys 同原子形态）。
func (s *SessionFileStore) WriteRaw(_ context.Context, content []byte, existed bool) error {
	if !existed {
		if err := os.Remove(s.path); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("config: remove %s: %w", s.path, err)
		}
		return nil
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, content, 0o600); err != nil {
		return fmt.Errorf("config: write %s: %w", tmp, err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("config: replace %s: %w", s.path, err)
	}
	return nil
}

// SessionEnvLockedKeys 服务启动环境变量是否接管会话两键（D-P23 锁定态判据：
// DOUGONG_SESSION_ABSOLUTE_TIMEOUT / DOUGONG_SESSION_IDLE_TIMEOUT 任一被设置
// ——env 覆盖配置文件，写入口拒绝、detail 下发 lockedByEnv=true）。返回被
// 接管的键名列表（update-session PANEL_013 data.lockedBy；空=未接管）。
func SessionEnvLockedKeys() []string {
	var locked []string
	if os.Getenv("DOUGONG_SESSION_ABSOLUTE_TIMEOUT") != "" {
		locked = append(locked, "absoluteTimeout")
	}
	if os.Getenv("DOUGONG_SESSION_IDLE_TIMEOUT") != "" {
		locked = append(locked, "idleTimeout")
	}
	return locked
}
