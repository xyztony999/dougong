package auth

import (
	"encoding/json"
	"time"
)

// DTO（camelCase JSON；时间 RFC3339 UTC 由 time.Time 默认编码满足）。

// UserBrief 登录成功/初始化响应中的用户摘要。
// v2.12 additive：Role 为有效角色 code（admin/readonly/custom-<id>）；RoleName
// 为展示名；Permissions 为规范化后的有效权限键数组。
type UserBrief struct {
	ID          int64    `json:"id"`
	Username    string   `json:"username"`
	Role        string   `json:"role"`
	RoleName    string   `json:"roleName"`
	Permissions []string `json:"permissions"`
}

// SessionIssued 签发会话结果：RawToken 仅用于写 Cookie（D-01），不进响应体。
type SessionIssued struct {
	RawToken  string    `json:"-"`
	CsrfToken string    `json:"csrfToken"`
	MaxAgeSec int       `json:"-"`
	ExpiresAt time.Time `json:"-"`
	User      UserBrief `json:"user"`
	NewDevice bool      `json:"newDevice"`
}

// LoginRequest POST /auth/session/login 入参（code 字段已废弃，D-02 两步式）。
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// TOTPVerifyRequest POST /auth/session/totp-verify 入参。
type TOTPVerifyRequest struct {
	LoginTicket string `json:"loginTicket" binding:"required"`
	Code        string `json:"code" binding:"required"`
}

// LoginOutcome 登录结果：RequiresTOTP=true 时前端凭 LoginTicket 走 TOTP 二阶段；
// RequiresPasskey=true 时凭 LoginTicket 走 passkey 二阶段（无 TOTP 但有 passkey）。
type LoginOutcome struct {
	RequiresTOTP    bool
	RequiresPasskey bool
	LoginTicket     string
	Session         *SessionIssued
}

// SessionItem 会话清单行（脱敏：不含 token 哈希与 csrf_token）。
// UserAgent 为登录签发时记录的请求头原值（D-12，v0.7 下发；旧会话无值为 null）。
type SessionItem struct {
	ID           string    `json:"id"` // token_hash 前 8 位摘要
	Username     string    `json:"username"`
	CreatedAt    time.Time `json:"createdAt"`
	LastActiveAt time.Time `json:"lastActiveAt"`
	SourceIP     string    `json:"sourceIp"`
	UserAgent    *string   `json:"userAgent"`
	Current      bool      `json:"current"`
}

// UserInfo 用户清单行（脱敏：不含 password_hash/TOTP secret）。
// TotpConfirmedAt 为首次动态码验证通过时间（D-12，v0.7 下发；未启用或无行为 null）。
type UserInfo struct {
	ID              int64      `json:"id"`
	Username        string     `json:"username"`
	Role            string     `json:"role"`
	RoleName        string     `json:"roleName"`
	RoleID          *int64     `json:"roleId"`
	Status          string     `json:"status"`
	TotpEnabled     bool       `json:"totpEnabled"`
	TotpConfirmedAt *time.Time `json:"totpConfirmedAt"`
	LockedUntil     *time.Time `json:"lockedUntil"`
	CreatedAt       time.Time  `json:"createdAt"`
}

// UsernameCheckRequest GET /auth/user/check 入参（query，D-11）。
type UsernameCheckRequest struct {
	Username string `json:"username"`
}

// UsernameCheckResponse GET /auth/user/check 响应：格式合法时的可用性结论
// （只读探测，不落审计；提交时 create 的唯一性校验仍为权威）。
type UsernameCheckResponse struct {
	Available bool `json:"available"`
}

// CreateUserRequest POST /auth/user/create 入参。
type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Role     string `json:"role" binding:"required"`
}

// CreatedUser 创建用户响应（v2.12 +roleName）。
type CreatedUser struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Role      string    `json:"role"`
	RoleName  string    `json:"roleName"`
	CreatedAt time.Time `json:"createdAt"`
}

// InitWizardRequest POST /auth/init/wizard 入参（TOTP 可选一步完成）。
type InitWizardRequest struct {
	Username   string `json:"username" binding:"required"`
	Password   string `json:"password" binding:"required"`
	TotpSecret string `json:"totpSecret"`
	TotpCode   string `json:"totpCode"`
}

// InitStatus GET /auth/init/check 响应。v2.7（additive）：Lang=面板全局默认
// 界面语言 panel_config.lang（未登录页面渲染用；未设置/非法回落 zh-CN）。
type InitStatus struct {
	Initialized bool   `json:"initialized"`
	AllowWizard bool   `json:"allowWizard"`
	Lang        string `json:"lang"`
}

// TotpSetupResponse totp-setup 响应（secret 仅此一次下发，I-09）。
type TotpSetupResponse struct {
	OtpauthURI string `json:"otpauthUri"`
	Secret     string `json:"secret"`
}

// ---- 登录安全增量（passkey/恢复码，v0.7.0）----

// WebAuthnBeginResponse register-begin/login-begin 响应：options 为协议 JSON
// （publicKey），token 为一次性会话凭证（finish 携带）。
type WebAuthnBeginResponse struct {
	Options json.RawMessage `json:"options"`
	Token   string          `json:"token"`
}

// WebAuthnRegisterFinishRequest register-finish 入参。
type WebAuthnRegisterFinishRequest struct {
	Token      string          `json:"token" binding:"required"`
	Credential json.RawMessage `json:"credential" binding:"required"`
	Name       string          `json:"name"`
}

// WebAuthnLoginBeginRequest login-begin 入参（用户名定位凭据）。
type WebAuthnLoginBeginRequest struct {
	Username string `json:"username" binding:"required"`
}

// WebAuthnLoginFinishRequest login-finish / passkey-verify 入参。
// 无密码流用 Username+Token；二因素流用 LoginTicket+Token。
type WebAuthnLoginFinishRequest struct {
	Username    string          `json:"username"`
	Token       string          `json:"token"`
	LoginTicket string          `json:"loginTicket"`
	Credential  json.RawMessage `json:"credential" binding:"required"`
}

// WebAuthnCredentialItem 凭据清单行（脱敏：不含公钥）。
type WebAuthnCredentialItem struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt"`
}

// WebAuthnDeleteRequest delete 入参。
type WebAuthnDeleteRequest struct {
	ID int64 `json:"id" binding:"required"`
}

// RecoveryCodesResponse generate 响应（明文仅此一次下发）。
type RecoveryCodesResponse struct {
	Codes []string `json:"codes"`
}

// RecoveryCountResponse 剩余未用码数。
type RecoveryCountResponse struct {
	Remaining int `json:"remaining"`
}

// RecoveryLoginRequest recovery-login 入参。
type RecoveryLoginRequest struct {
	Username string `json:"username" binding:"required"`
	Code     string `json:"code" binding:"required"`
}

// ---- v2.12 角色与权限管理 DTO ----

// LocalizedText 双语文本对象（权限目录 name/description 双语）。
type LocalizedText struct {
	Zh string `json:"zh"`
	En string `json:"en"`
}

// RoleItem 角色列表/角色响应项（内置角色 id/createdAt/updatedAt 为 null）。
type RoleItem struct {
	ID          *int64   `json:"id"`
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Builtin     bool     `json:"builtin"`
	Permissions []string `json:"permissions"`
	UserCount   int64    `json:"userCount"`
	CreatedAt   *string  `json:"createdAt"`
	UpdatedAt   *string  `json:"updatedAt"`
}

// RoleListData GET /auth/role/list 响应。
type RoleListData struct {
	Items       []RoleItem `json:"items"`
	Total       int        `json:"total"`
	GeneratedAt string     `json:"generatedAt"`
}

// PermissionGroupItem 权限分组项。
type PermissionGroupItem struct {
	Key  string        `json:"key"`
	Name LocalizedText `json:"name"`
}

// PermissionListItem 权限目录项。
type PermissionListItem struct {
	Code        string        `json:"code"`
	Group       string        `json:"group"`
	Name        LocalizedText `json:"name"`
	Description LocalizedText `json:"description"`
	Category    string        `json:"category"`
	Reserved    bool          `json:"reserved"`
	Implies     []string      `json:"implies"`
}

// PermissionListData GET /auth/permission/list 响应（42 键；v2.14）。
type PermissionListData struct {
	Groups      []PermissionGroupItem `json:"groups"`
	Items       []PermissionListItem  `json:"items"`
	Total       int                   `json:"total"`
	GeneratedAt string                `json:"generatedAt"`
}

// RoleCreateRequest POST /auth/role/create 入参。
type RoleCreateRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

// RoleUpdateRequest POST /auth/role/update 入参（至少一项可选字段）。
type RoleUpdateRequest struct {
	RoleID      int64     `json:"roleId"`
	Name        *string   `json:"name"`
	Description *string   `json:"description"`
	Permissions *[]string `json:"permissions"`
}

// RoleResponseData POST /auth/role/create·update 响应。
type RoleResponseData struct {
	Role RoleItem `json:"role"`
}

// RoleDeleteData POST /auth/role/delete 响应。
type RoleDeleteData struct {
	Deleted  bool   `json:"deleted"`
	RoleCode string `json:"roleCode"`
}
