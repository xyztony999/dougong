// ratelimit.go 是接口访问频次管控中间件（panel-core v0.7 D-P24，S-70；
// api-panel-core.md §3.1/§5.1）：net/http 包装器形态，与 Entry/Host 同层、
// 位于二者之后（EntryPathGuard → HostGuard → RateLimit → 引擎中间件链），
// 只看到已通过入口/域名校验的规范路径。
//
// 分桶（D-P24①）：global 桶=全部计入的请求；auth 桶=AUTH_RATE_LIMIT_PATHS
// 认证入口集合——访问认证入口同时消耗 global 与 auth 两桶，任一耗尽即拒绝。
// 算法（②）：按（桶, 来源地址）令牌桶，容量=每分钟阈值，匀速回填（阈值/60
// 每秒），首次访问桶满（容纳一次页面加载突发）；阈值不允许为 0（不提供关闭）。
// 不计入（③）：内部回环通道（INTERNAL_EXEMPT_PREFIXES，同 D-P22 豁免集合）；
// 页面与静态文件——/assets/ 哈希资源与非模块前缀 GET/HEAD 页面导航（SPA 入口
// 文档）；被入口/域名网关以 404 拒绝的请求（未到达本中间件，天然满足）。模块
// 前缀下的一切请求（含未命中路由的 404 包络）计入 global。WebSocket 仅握手
// HTTP 请求计一次（升级后的帧不经 HTTP 不计，④）。
//
// 超限响应（⑤）：HTTP 429 + Retry-After（向上取整 ≥1）+ 包络 RATE_LIMITED
// （跨模块公共错误码，data.retryAfterSeconds/scope）——429 为面板业务响应中
// 唯一的非 200 状态，状态码与 Retry-After 供 curl/网关等非前端客户端。
//
// 内存（⑥）：桶表项按（桶, 来源地址）存储，空闲 10 分钟回收，跟踪来源地址
// 上限 10000/桶（超限淘汰最久未活跃项），进程重启清零。留痕（⑦）：拒绝事件
// slog.Warn（来源地址、桶、路径前缀，不含请求体），不落 audit_log（沿 gating
// 拒绝口径，防写放大）；拒绝发生在登录业务之前，不计入登录锁定计数。
//
// 来源地址（D-P25）：与 gin Context.ClientIP() 同一算法同一输入（对端地址、
// X-Forwarded-For、可信代理列表均同源——gin 引擎侧由 main 以同一配置
// SetTrustedProxies + RemoteIPHeaders 仅留 XFF），保证限流分桶键与登录锁定、
// 审计来源等消费方取值一致。仅认 X-Forwarded-For（自右向左跳过仍属可信代理
// 的地址取首个非可信地址；全部可信取最左；任一项非法=整头无效退对端）；
// 对端不可信时不采信任何转发头。
package middleware

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
)

// AuthRateLimitPaths 认证入口集合（api-panel-core.md §3.4 常量
// AUTH_RATE_LIMIT_PATHS，D-P24；编译期常量，路径以 account-auth 文档为准，
// 其新增认证入口时须同步本清单）：均 POST，经限流更严的 auth 桶。
var AuthRateLimitPaths = []string{
	"/auth/session/login",
	"/auth/session/totp-verify",
	"/auth/session/passkey-verify",
	"/auth/webauthn/login-begin",
	"/auth/webauthn/login-finish",
	"/auth/session/recovery-login",
}

// RateLimit 阈值域与内存常量（api §3.4 常量表，D-P24⑥/⑧）。
const (
	// rateLimitIdleEviction 桶表项空闲回收时长（RATE_LIMIT_IDLE_EVICTION）。
	rateLimitIdleEviction = 10 * time.Minute
	// rateLimitTrackedMax 每桶跟踪来源地址上限（RATE_LIMIT_TRACKED_IPS_MAX；
	// 超限淘汰最久未活跃项）。
	rateLimitTrackedMax = 10000
	// ScopeGlobal / ScopeAuth RATE_LIMITED data.scope 取值。
	ScopeGlobal = "global"
	ScopeAuth   = "auth"
)

// RateLimitOptions 限流中间件装配参数（main 从 internal/config 加载后传入；
// 阈值与可信代理均为启动期读取一次、重启生效）。
type RateLimitOptions struct {
	// GlobalPerMinute 全局每来源地址每分钟上限（ratelimit.global_per_minute）。
	GlobalPerMinute int
	// AuthPerMinute 认证入口每来源地址每分钟上限（ratelimit.auth_per_minute）。
	AuthPerMinute int
	// TrustedProxies 可信代理列表（配置文件顶层 trusted_proxies，D-P25；
	// 限流分桶键与 gin ClientIP 同源取值）。
	TrustedProxies []string
	// ModulePrefixes 已注册业务模块路由前缀（main 装配自 api.Server 注册表）：
	// 模块前缀下的一切请求计入 global；非模块前缀 GET/HEAD 为 SPA 页面导航
	// （豁免）。
	ModulePrefixes []string
	// PanelLanguage 取面板全局默认界面语言（v0.8.0 错误消息语言：限流发生在
	// 身份识别之前/边缘，RATE_LIMITED 文案按面板默认语言输出；nil 回落 zh-CN）。
	PanelLanguage func(ctx context.Context) string
}

// RateLimitHandler 构造限流中间件。阈值非法属装配编程错误：config.Load 已
// fail-fast（启动失败的正确关卡），此处仅作防御性钳制到 1（最严档，fail-closed
// ——不会因误装配而放开限流）。
func RateLimitHandler(opts RateLimitOptions, next http.Handler) http.Handler {
	global := opts.GlobalPerMinute
	if global < 1 {
		global = 1
	}
	auth := opts.AuthPerMinute
	if auth < 1 {
		auth = 1
	}
	rl := &rateLimiter{
		globalCap: float64(global),
		authCap:   float64(auth),
		global:    newBucketStore(global),
		auth:      newBucketStore(auth),
		resolver:  newClientIPResolver(opts.TrustedProxies),
		prefixes:  opts.ModulePrefixes,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if rl.exempt(path, r.Method) {
			next.ServeHTTP(w, r)
			return
		}
		ip := rl.resolver.ClientIP(r.RemoteAddr, r.Header.Get("X-Forwarded-For"))
		isAuth := isAuthRateLimitPath(path)
		ok, retryAfter, scope := rl.allow(ip, isAuth)
		if !ok {
			slog.WarnContext(r.Context(), "rate limit: request rejected",
				"ip", ip, "bucket", scope, "path", pathPrefixOf(path))
			lang := i18n.DefaultLang
			if opts.PanelLanguage != nil {
				lang = i18n.Normalize(opts.PanelLanguage(r.Context()))
			}
			writeRateLimited(w, lang, retryAfter, scope)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ---- 令牌桶 ----

// bucketState 单（桶, 来源地址）令牌桶：tokens 当前余量、last 最后活跃时刻
// （回收与最久未活跃淘汰依据）。
type bucketState struct {
	tokens float64
	last   time.Time
}

// bucketStore 单桶维度的来源地址→令牌桶表（互斥锁护并发；内存态重启清零）。
type bucketStore struct {
	mu      sync.Mutex
	entries map[string]*bucketState
	cap     float64
	now     func() time.Time
}

func newBucketStore(capacity int) *bucketStore {
	return &bucketStore{entries: map[string]*bucketState{}, cap: float64(capacity), now: time.Now}
}

// take 尝试取一个令牌；不足时返回需要等待的时长（向上取整由调用方落实为秒）。
func (b *bucketStore) take(key string) (ok bool, wait time.Duration) {
	now := b.now()
	b.mu.Lock()
	defer b.mu.Unlock()
	b.evictLocked(now)
	st, exists := b.entries[key]
	if !exists {
		// 首次访问桶满（D-P24②：容纳一次页面加载突发）——首请求同样消费。
		st = &bucketState{tokens: b.cap, last: now}
		b.entries[key] = st
	} else {
		st.tokens += now.Sub(st.last).Seconds() * (b.cap / 60.0) // 匀速回填（阈值/60 每秒）
		if st.tokens > b.cap {
			st.tokens = b.cap
		}
		st.last = now
	}
	if st.tokens >= 1 {
		st.tokens--
		return true, 0
	}
	// 余量不足：等待 (1-tokens)/rate 秒。
	wait = time.Duration((1 - st.tokens) / (b.cap / 60.0) * float64(time.Second))
	return false, wait
}

// evictLocked 空闲回收与容量淘汰（D-P24⑥）：先移除空闲超 10 分钟项；仍达
// 跟踪上限时淘汰最久未活跃项至上限内。
func (b *bucketStore) evictLocked(now time.Time) {
	if len(b.entries) < rateLimitTrackedMax {
		return
	}
	for k, st := range b.entries {
		if now.Sub(st.last) > rateLimitIdleEviction {
			delete(b.entries, k)
		}
	}
	if len(b.entries) < rateLimitTrackedMax {
		return
	}
	// 最久未活跃淘汰：单次选择式删除（上限 10000 触发频率低，O(n) 选择可接受）。
	for len(b.entries) >= rateLimitTrackedMax {
		var oldestKey string
		var oldest time.Time
		first := true
		for k, st := range b.entries {
			if first || st.last.Before(oldest) {
				oldestKey, oldest, first = k, st.last, false
			}
		}
		delete(b.entries, oldestKey)
	}
}

// rateLimiter 双桶 + 豁免判定的中间件状态。
type rateLimiter struct {
	globalCap float64
	authCap   float64
	global    *bucketStore
	auth      *bucketStore
	resolver  clientIPResolver
	prefixes  []string
}

// allow 双桶判定（D-P24①：访问认证入口同时消耗 global 与 auth 两桶，任一
// 耗尽即拒绝——先查后扣，auth 拒绝时不消耗 global 额度）。
func (rl *rateLimiter) allow(ip string, isAuth bool) (ok bool, retryAfter time.Duration, scope string) {
	if isAuth {
		if ok, wait := rl.auth.take(ip); !ok {
			return false, wait, ScopeAuth
		}
	}
	if ok, wait := rl.global.take(ip); !ok {
		return false, wait, ScopeGlobal
	}
	return true, 0, ""
}

// exempt 不计入判定（D-P24③）：内部回环通道一律豁免；/assets/ 哈希资源与
// 非模块前缀 GET/HEAD 页面导航（SPA 入口文档）豁免。
func (rl *rateLimiter) exempt(path, method string) bool {
	if isInternalExemptPath(path) {
		return true
	}
	if method != http.MethodGet && method != http.MethodHead {
		return false
	}
	if strings.HasPrefix(path, "/assets/") {
		return true
	}
	return !isModulePath(path, rl.prefixes)
}

// isModulePath 报告路径是否位于任一已注册模块前缀之下（/panel、/auth、
// /dbtool 等；前缀边界含完整段——"/dbtool" 不命中 "/dbtools"）。
func isModulePath(path string, prefixes []string) bool {
	for _, p := range prefixes {
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}

func isAuthRateLimitPath(path string) bool {
	for _, p := range AuthRateLimitPaths {
		if p == path {
			return true
		}
	}
	return false
}

// pathPrefixOf 日志用路径摘要（不含请求体；取前两段）。
func pathPrefixOf(path string) string {
	parts := strings.SplitN(strings.TrimPrefix(path, "/"), "/", 3)
	if len(parts) > 2 {
		return "/" + parts[0] + "/" + parts[1]
	}
	return path
}

// writeRateLimited 超限响应（D-P24⑤）：HTTP 429 + Retry-After + 包络
// RATE_LIMITED。retryAfter 向上取整且 ≥1 秒。
func writeRateLimited(w http.ResponseWriter, lang string, retryAfter time.Duration, scope string) {
	secs := int((retryAfter + time.Second - 1) / time.Second)
	if secs < 1 {
		secs = 1
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Retry-After", strconv.Itoa(secs))
	w.WriteHeader(http.StatusTooManyRequests)
	_ = json.NewEncoder(w).Encode(struct {
		Code    any                   `json:"code"`
		Message string                `json:"message"`
		Data    errcode.RateLimitData `json:"data"`
	}{
		Code:    errcode.ErrRateLimited.Symbol(),
		Message: errcode.ErrRateLimited.Localized(lang).Message(),
		Data:    errcode.RateLimitData{RetryAfterSeconds: secs, Scope: scope},
	})
}

// ---- 来源地址解析（D-P25，与 gin Context.ClientIP() 同算法同输入）----

// clientIPResolver 可信代理判定器（启动期由 trusted_proxies 列表构建一次）。
type clientIPResolver struct {
	trusted []*net.IPNet
}

func newClientIPResolver(trusted []string) clientIPResolver {
	r := clientIPResolver{}
	for _, item := range trusted {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if strings.Contains(item, "/") {
			if _, ipnet, err := net.ParseCIDR(item); err == nil {
				r.trusted = append(r.trusted, ipnet)
			}
			continue
		}
		if ip := net.ParseIP(item); ip != nil {
			if v4 := ip.To4(); v4 != nil {
				r.trusted = append(r.trusted, &net.IPNet{IP: v4, Mask: net.CIDRMask(32, 32)})
			} else {
				r.trusted = append(r.trusted, &net.IPNet{IP: ip, Mask: net.CIDRMask(128, 128)})
			}
		}
	}
	return r
}

// contains 报告地址是否属可信代理网段。
func (r clientIPResolver) contains(ip net.IP) bool {
	for _, n := range r.trusted {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// ClientIP 来源地址解析（gin Context.ClientIP 同语义）：
// ① 对端地址不可解析 → ""（与 gin 一致）；
// ② 对端不在可信代理列表 → 直接取对端地址（来访方自填的 X-Forwarded-For
//
//	无效，D-P25①）；
//
// ③ 对端可信 → 自右向左跳过仍属可信代理的地址取首个非可信地址；全部可信取
//
//	最左一项；任一项非法 = 整头无效 → 退对端地址（gin validateHeader 同判）。
func (r clientIPResolver) ClientIP(remoteAddr, xff string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	remote := net.ParseIP(host)
	if remote == nil {
		return ""
	}
	if !r.contains(remote) {
		return remote.String()
	}
	if xff != "" {
		items := strings.Split(xff, ",")
		for i := len(items) - 1; i >= 0; i-- {
			s := strings.TrimSpace(items[i])
			ip := net.ParseIP(s)
			if ip == nil {
				break // 链上任一项非法=整头无效，退对端（gin 同判）
			}
			if i == 0 || !r.contains(ip) {
				return s
			}
		}
	}
	return remote.String()
}
