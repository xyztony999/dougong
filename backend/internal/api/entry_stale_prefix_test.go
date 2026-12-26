// 安全回归（panel-core D-P22③，v0.6.11）：入口关闭后，带旧入口前缀的内部
// 端点不得落入页面兜底。
//
// 漏洞链路：工具装在安全入口开启时，nginx 的访问校验子请求（auth_request）
// 地址带入口前缀；之后入口被关闭（如 `dougong entrypath off`），网关对一切
// 路径直通且不改写，这条带旧前缀的路径落到 NoRoute 的页面兜底拿到 200 首页
// ——nginx 把任何 2xx 当作放行，工具（其 basic auth 由 nginx 在服务端注入）
// 即对无面板会话的访客敞开。
package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dougong/dougong/backend/internal/api/middleware"
)

func TestEntryDisabledStalePrefixInternalIs404(t *testing.T) {
	s := useSPAFixture(t)
	src := fakeEntrySource{enabled: false}
	s.SetEntryPathSource(src)
	gate := middleware.EntryPathHandler(src, s.engine)
	do := func(target string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		gate.ServeHTTP(w, httptest.NewRequest(http.MethodGet, target, nil))
		return w
	}

	// 带旧入口前缀（一层或多层前导段、双斜杠变体）的内部端点：标准 404，
	// 且正文不得是页面文档。
	stale := []string{
		"/old-entry/dbtool/gate/verify",
		"/old-entry/dbtool/signon/verify",
		"/old-entry/dbtool/gate/sub",
		"/a/b/dbtool/gate/verify",
		"//dbtool/gate/verify",
	}
	for _, target := range stale {
		w := do(target)
		if w.Code != http.StatusNotFound {
			t.Fatalf("GET %s: status = %d, want 404（带旧入口前缀的内部端点不得拿到 2xx）", target, w.Code)
		}
		if w.Body.String() != "404 page not found\n" {
			t.Fatalf("GET %s: body = %q, want 标准 net/http 404（无页面文档、无业务码包裹）", target, w.Body.String())
		}
	}

	// 入口关闭时合法访问不受影响：普通页面地址仍回首页文档。
	if w := do("/login"); w.Code != http.StatusOK || w.Body.String() == "" {
		t.Fatalf("GET /login: status = %d, want 200 首页文档", w.Code)
	}
}
