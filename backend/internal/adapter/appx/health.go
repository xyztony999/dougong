package appx

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// 应用健康检查探测（api-app-mgmt.md v1.3，C6/D-20/D-21）：GET 已过 service 层
// D-21 校验的本机环回地址；独立 http.Client——无 CookieJar（不携带面板登录态）、
// 不跟随重定向（3xx 以状态码本身参与比较）、User-Agent 标识、响应体最多读
// HEALTH_BODY_READ_LIMIT 后丢弃并关闭。无副作用、不重试、不写任何状态；
// 状态码是否「符合期望」由消费方（service/appmgmt）判定——适配层不解释业务含义。

// 业务常量（api §3.4 v1.3）。
const (
	// HealthBodyReadLimit 探测响应体读取上限，读后丢弃（D-21）。
	HealthBodyReadLimit = 4096
	// HealthUserAgent 探测请求标识（D-21）。
	HealthUserAgent = "dougong-panel-health"
)

// HealthResult 是单次探测结果（Err≠nil = 请求失败：连接拒绝/超时/TLS）。
type HealthResult struct {
	StatusCode int
	LatencyMs  int64
	Err        error
}

// Probe 对 url 发一次 GET（D-21：url 仅接受环回主机——调用方 HealthConfigService
// 校验后才传入）。timeout 为单次探测超时（HEALTH_CHECK_TIMEOUT）。
func (g *Gateway) Probe(ctx context.Context, url string, expectedStatus int, timeout time.Duration) HealthResult {
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, url, nil)
	if err != nil {
		return HealthResult{Err: fmt.Errorf("appx: invalid probe url: %w", err)}
	}
	req.Header.Set("User-Agent", HealthUserAgent)
	client := &http.Client{
		// 不跟随重定向：3xx 响应原样返回，状态码本身参与期望值比较（D-21）。
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		// 无 CookieJar：探测不携带面板登录态（防线一，D-21）。
	}
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return HealthResult{Err: fmt.Errorf("appx: probe %s: %w", url, err)}
	}
	defer func() { _ = resp.Body.Close() }()
	latency := time.Since(start).Milliseconds()
	// 响应体最多读 4KiB 后丢弃——应用返回内容不进面板内存（D-21）。
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, HealthBodyReadLimit))
	return HealthResult{StatusCode: resp.StatusCode, LatencyMs: latency}
}
