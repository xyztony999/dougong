package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
)

// EntryPathSource 是安全入口状态契约（EntryPathGuard 消费，
// panelsvc.Service 实现：每请求读取 panel_config 当前值——修改即时生效，
// 下一请求即用新值，D-P03）。
type EntryPathSource interface {
	EntryPathState(ctx context.Context) (enabled bool, entryPath string, err error)
}

// EntryPathHandler 是全局安全入口网关（panel-core D-P03，api §5.1 被依赖
// 契约）：net/http 包装器形态，包裹在整个 gin engine 之外——gin 的路由
// 解析先于其任何中间件执行，前缀改写必须发生在 gin 之前，故不能以 gin
// middleware 实现；语义上仍是「全局第一环」，位于 account-auth 中间件链
// （InitGuard 等）之前，作用于全部路由（含 /auth/* 与未认证访问）。
//
// 规则：开启后实际访问路径 = /{entryPath} + 接口路径——携带正确前缀的
// 请求剥前缀改写后交给 gin（下游按规范路径路由，接口文档一律省略前缀）；
// 未携带/错携带一律返回标准 404（无业务错误码包裹——不泄露「这是一个
// 面板」的存在性，防探测 PRD N2）；开关关闭直通；读态失败 fail-closed
// 标准 404（A-P7 裁定，细节进结构化日志）。
//
// v1.3（api-db-tools D-21）：内部端点不受入口路径限制——未携前缀但路径
// 直接命中豁免前缀（/dbtool/gate/、/dbtool/signon/）者前置直通（防御性
// 兜底：内部调用方 URL 含 entryPath 烘焙，入口路径变更窗口/烘焙时效内
// 回调仍可达）；携入口前缀者沿既有剥前缀语义放行；非内部路径未携/错携
// 前缀仍标准 404（防探测语义不变）。
//
// v2.5 收口（api-panel-core D-P22③，v0.6.11 安全修复）：入口关闭时，形如
// /{前导段}/dbtool/gate/…、/{前导段}/dbtool/signon/… 的嵌套路径一律标准
// 404，不得直通。此前开关关闭对一切路径直通且不改写，依赖方（nginx
// auth_request 子请求、PHP SignonScript 回调）烘焙的旧入口前缀随之落到
// NoRoute 的 SPA 兜底得到 200——nginx 视任何 2xx 为放行，工具对无面板
// 会话的访客敞开。收口后为 404（工具 500：拒绝而非放开）。豁免的是入口
// 路径校验而非鉴权，内部端点自身防护链不变。
func EntryPathHandler(src EntryPathSource, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isInternalExemptPath(r.URL.Path) {
			next.ServeHTTP(w, r) // 内部端点豁免（D-21：鉴权防护链不放宽）
			return
		}
		enabled, entryPath, err := src.EntryPathState(r.Context())
		if err != nil {
			slog.ErrorContext(r.Context(), "entry path guard: read state",
				"err", err, "path", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		if !enabled || entryPath == "" {
			if nestedInternalPath(r.URL.Path) {
				http.NotFound(w, r) // D-P22③：带旧入口前缀的内部端点不得落入 SPA 兜底
				return
			}
			next.ServeHTTP(w, r) // 开关关闭直通（R-10 可选开关）
			return
		}
		prefix := "/" + entryPath
		switch p := r.URL.Path; {
		case p == prefix:
			r.URL.Path = "/" // 入口根（SPA 挂载点）
		case strings.HasPrefix(p, prefix+"/"):
			r.URL.Path = p[len(prefix):] // 剥前缀改写，gin 按规范路径路由
		default:
			// 未携带/错携带 → 标准 404（D-P03：无业务码包裹）。
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// nestedInternalPath 报告路径是否为「内部端点嵌套在前导段之下」的形态
// （D-P22③ 收口判定）：去掉首字符后，任一豁免前缀出现在非起始位置——即
// /{段}/dbtool/gate/…，含多层前导段与 // 变体。豁免前缀自带前导斜杠，
// 故 /x/dbtool/gateX/、/adbtool/gate/ 这类非段边界形态不命中；入口关闭态
// 下命中的路径只可能是依赖方烘焙的旧入口前缀。
func nestedInternalPath(path string) bool {
	if len(path) < 2 || path[0] != '/' {
		return false
	}
	rest := path[1:]
	for _, p := range internalExemptPrefixes {
		if strings.Contains(rest, p) {
			return true
		}
	}
	return false
}
