package errcode

// account-auth 模块错误码（api-account-auth.md §3.4，AUTH_001~AUTH_014）。
// symbol 即契约 code 列原值，直接经响应包络 code 字段上线（数值码不使用）。
var (
	// ErrUnauthenticated AUTH_001 未登录（无/无效会话）。
	ErrUnauthenticated = New("AUTH_001", "未登录或会话无效", "Not logged in or session invalid")
	// ErrSessionExpired AUTH_002 会话过期（绝对或空闲到期，前端转登录）。
	ErrSessionExpired = New("AUTH_002", "会话已过期，请重新登录", "Session expired, please log in again")
	// ErrCSRF AUTH_003 CSRF 校验失败（token 缺失/不匹配或非同源）。
	ErrCSRF = New("AUTH_003", "请求被拒绝：CSRF 校验失败", "Request rejected: CSRF validation failed")
	// ErrAccountLocked AUTH_004 登录锁定中；data.remainingSeconds。
	ErrAccountLocked = New("AUTH_004", "账户已锁定，请稍后重试", "Account is locked, please try again later")
	// ErrBadCredentials AUTH_005 用户名或密码错误（不区分提示，防枚举）。
	ErrBadCredentials = New("AUTH_005", "用户名或密码错误", "Invalid username or password")
	// ErrTotpInvalid AUTH_006 动态码错误（计一次失败）。
	ErrTotpInvalid = New("AUTH_006", "动态码错误", "Invalid verification code")
	// ErrTotpRequired AUTH_007 需要二次验证；data.loginTicket。
	ErrTotpRequired = New("AUTH_007", "需要二次验证", "Two-factor authentication required")
	// ErrForbidden AUTH_008 权限不足（readonly 越界/非 admin）。
	ErrForbidden = New("AUTH_008", "权限不足", "Insufficient permissions")
	// ErrAlreadyInitialized AUTH_009 重复初始化/初始化前拦截（I-01/I-02）。
	ErrAlreadyInitialized = New("AUTH_009", "初始化状态不允许该操作", "Operation not allowed in the current initialization state")
	// ErrLastAdmin AUTH_010 唯一管理员保护（I-03）。
	ErrLastAdmin = New("AUTH_010", "不能删除最后一个管理员", "Cannot delete the last administrator")
	// ErrUsernameTaken AUTH_011 用户名已存在（I-06）。
	ErrUsernameTaken = New("AUTH_011", "用户名已存在", "Username already exists")
	// ErrValidation AUTH_012 参数校验失败；data.fields[]。
	ErrValidation = New("AUTH_012", "参数错误", "Invalid parameters")
	// ErrTicketInvalid AUTH_013 login_ticket 无效/过期/已使用。
	ErrTicketInvalid = New("AUTH_013", "二次验证凭证无效或已过期", "Two-factor authentication ticket is invalid or expired")
	// ErrSelfDelete AUTH_014 不能删除当前登录账户（D-09）。
	ErrSelfDelete = New("AUTH_014", "不能删除当前登录账户", "Cannot delete the currently logged-in account")
	// ErrWebAuthnInvalid AUTH_015 passkey 校验失败（注册/断言）。
	ErrWebAuthnInvalid = New("AUTH_015", "passkey 校验失败，请重试", "Passkey verification failed, please try again")
	// ErrRecoveryInvalid AUTH_016 恢复码无效或已使用（计一次失败）。
	ErrRecoveryInvalid = New("AUTH_016", "恢复码无效或已使用", "Recovery code is invalid or already used")
	// ErrCredentialNotFound AUTH_017 passkey 凭据不存在。
	ErrCredentialNotFound = New("AUTH_017", "passkey 不存在", "Passkey not found")
	// ErrWebAuthnUnavailable AUTH_018 当前访问地址不支持 passkey（需 HTTPS/有效域名）。
	ErrWebAuthnUnavailable = New("AUTH_018", "当前访问地址不支持 passkey，请改用 HTTPS 域名访问", "The current address does not support passkeys; please use an HTTPS domain")
	// ErrRoleNotFound AUTH_019 角色不存在（v2.12，D-17）；data.roleId / roleCode。
	ErrRoleNotFound = New("AUTH_019", "角色不存在", "Role does not exist")
	// ErrRoleBuiltinImmutable AUTH_020 内置角色不可修改或删除（v2.12，D-15）；data.roleCode。
	ErrRoleBuiltinImmutable = New("AUTH_020", "内置角色不可修改或删除", "Built-in roles cannot be modified or deleted")
	// ErrRoleInUse AUTH_021 角色仍被用户使用（v2.12，D-17）；data={roleCode, userCount}。
	ErrRoleInUse = New("AUTH_021", "该角色仍被用户使用，请先删除或调整这些用户", "This role is still in use by users; delete or reassign those users first")
	// ErrRoleNameTaken AUTH_022 角色名称已存在（v2.12，I-17）；data.name。
	ErrRoleNameTaken = New("AUTH_022", "角色名称已存在", "Role name already exists")
	// ErrRoleLimitReached AUTH_023 自定义角色数量已达上限 50（v2.12，D-15/I-19）。
	ErrRoleLimitReached = New("AUTH_023", "自定义角色数量已达上限 50", "Custom role limit of 50 has been reached")
)

// 跨模块公共错误标识（前端 http.ts 对 NOT_FOUND 有既有处理分支）。
var (
	// ErrNotFound 通用资源不存在（NoRoute）。
	ErrNotFound = New("NOT_FOUND", "资源或接口不存在", "Resource or endpoint not found")
	// ErrInternal 未分类错误的对外脱敏表达（细节只进日志）。
	ErrInternal = New("INTERNAL", "内部错误", "Internal error")
	// ErrRateLimited 访问频次超限（v0.7 D-P24，api-panel-core.md §3.4 公共块：
	// 由全局限流中间件直接输出 HTTP 429 + Retry-After 头——面板业务响应中
	// 唯一的非 200 状态；data={retryAfterSeconds, scope}；前端统一拦截器按
	// code 全局提示，各模块不单独定义限流码）。
	ErrRateLimited = New("RATE_LIMITED", "请求过于频繁，请稍后再试", "Too many requests, please try again later")
)

// RateLimitData RATE_LIMITED 的 data 载荷（D-P24：retryAfterSeconds 向上取整
// 且 ≥1；scope="global"|"auth"）。
type RateLimitData struct {
	RetryAfterSeconds int    `json:"retryAfterSeconds"`
	Scope             string `json:"scope"`
}
