package auth

import "time"

// Identity 是一次已认证请求的身份快照（middleware 注入 gin context；
// handler/service 共用）。CsrfToken 与会话一一绑定（I-12），不得下发到
// 响应体以外的日志（敏感字段脱敏纪律）。
// v2.12：Role 为有效角色 code（admin / readonly / custom-<id>）；RoleName 为
// 展示名；Permissions 为逐请求解析的有效权限集（admin=38 键全集；readonly=
// 15 查看键；自定义角色=角色权限集合；角色缺失失败关闭为空集）。
type Identity struct {
	UserID        int64
	Username      string
	Role          string
	RoleName      string
	Permissions   []string
	TokenHash     string // 会话 token SHA-256（服务端持有，绝不下发）
	SessionDigest string // token_hash 前 8 位，对外会话标识
	CsrfToken     string
	ExpiresAt     time.Time
}

// Has 权限判定（D-18/D-19）：内置 admin 通配恒真；其余按有效权限集包含判定；
// 兼容直接构造的旧 Identity（Permissions 为 nil 时 readonly 回退内置 15 查看键）。
func (id *Identity) Has(perm string) bool {
	if id == nil {
		return false
	}
	if id.Role == RoleAdmin {
		return true
	}
	if perm == "" {
		return true
	}
	if id.Permissions == nil {
		if id.Role == RoleReadonly {
			for _, p := range ReadonlyPermissions() {
				if p == perm {
					return true
				}
			}
		}
		return false
	}
	for _, p := range id.Permissions {
		if p == perm {
			return true
		}
	}
	return false
}

// RequestMeta 是登录/会话签发时的请求元数据（会话清单展示用，D-12）。
// SourceIP 为 gin Context.ClientIP() 结果（compat 用）；Host/Origin 供
// WebAuthn RP 构造；DeviceCookie 供新设备识别。
type RequestMeta struct {
	SourceIP     string
	UserAgent    string
	Host         string
	Origin       string
	DeviceCookie string
}
