package appmgmt

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/appx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storeapp "github.com/dougong/dougong/backend/internal/store/appmgmt"
)

// C6 应用健康检查（api-app-mgmt.md v1.3，D-19~D-21）：
//   - 配置随档案持久化（app 三列，迁移 022；POST /app/app/health 保存/关闭，
//     与审计同事务，app_health_updated detail 不含地址）；
//   - 结论（healthy/unhealthy/unknown + 原因/时刻/耗时）为后台探测循环写入的
//     进程内数据，不落库（D-19：每 10~3600 秒一次的探测结果写库是无谓写放大；
//     面板重启后从「未知」重新开始）；
//   - 只检查不处置（I-12/D-20）：不自动重启、不告警、不做连续失败阈值；
//   - 列表不触发探测（list 只读内存结论——「不轮询」裁决，待对齐-9）。
type HealthProbe interface {
	Probe(ctx context.Context, url string, expectedStatus int, timeout time.Duration) appx.HealthResult
}

// HealthSaveRequest POST /app/app/health 请求体（url null/空串=关闭健康检查；
// intervalSeconds/expectedStatus 省略=沿用现值，首次配置取缺省 30/200）。
type HealthSaveRequest struct {
	AppID           int64   `json:"appId"`
	URL             *string `json:"url"`
	IntervalSeconds *int    `json:"intervalSeconds"`
	ExpectedStatus  *int    `json:"expectedStatus"`
}

// HealthSaveData POST /app/app/health 响应（保存成功即 code=0；探测结论如实
// 体现在 health.status——探测为「异常」不使保存失败）。
type HealthSaveData struct {
	AppID  int64      `json:"appId"`
	Health HealthView `json:"health"`
}

// HealthView 健康检查配置与最近结论（app/list 条目与 health 保存响应共用）。
type HealthView struct {
	Enabled         bool    `json:"enabled"`
	URL             *string `json:"url"`
	IntervalSeconds int     `json:"intervalSeconds"`
	ExpectedStatus  int     `json:"expectedStatus"`
	Status          string  `json:"status"` // healthy | unhealthy | unknown
	CheckedAt       *string `json:"checkedAt"`
	Detail          *string `json:"detail"`
	LatencyMs       *int64  `json:"latencyMs"`
}

// healthConclusion 内存态最近探测结论（I-12：仅存在于进程内存，重启清空）。
type healthConclusion struct {
	status    string
	checkedAt time.Time
	detail    *string
	latencyMs *int64
}

// errHealth APP_017 便捷构造（data.reason + data.field）。
func errHealth(field string, reason any) *errcode.Error {
	return errcode.ErrAppHealthConfigInvalid.WithData(map[string]any{"reason": reason, "field": field})
}

// validateHealthURL 健康地址安全约束（D-21，防线一/R-09 零外呼）：
// ①绝对地址，scheme ∈ {http, https}；②主机 ∈ {127.0.0.1, localhost, ::1}
// （仅本机环回）；③端口可省略，给出时 1~65535；④路径与查询串为 ASCII 可见
// 字符，不含空白、#、反引号、引号、尖括号、反斜杠；⑤不允许 userinfo；
// ⑥长度 ≤ HealthURLMaxLen。返回 APP_017（field=url）。
func validateHealthURL(raw string) error {
	if raw == "" {
		return nil
	}
	if len(raw) > HealthURLMaxLen {
		return errHealth("url", i18n.B(
			fmt.Sprintf("地址过长（上限 %d 字符）", HealthURLMaxLen),
			fmt.Sprintf("Address is too long (limit %d characters)", HealthURLMaxLen)))
	}
	u, err := url.Parse(raw)
	if err != nil {
		return errHealth("url", i18n.B("地址无法解析（应为 http 或 https 开头的完整地址）",
			"Address cannot be parsed (must be a full http or https URL)"))
	}
	if !u.IsAbs() || (u.Scheme != "http" && u.Scheme != "https") {
		return errHealth("url", i18n.B("地址须为 http 或 https 开头的完整地址",
			"Address must be a full URL starting with http or https"))
	}
	host := u.Hostname() // IPv6 环回 [::1] 经 url 解析为 ::1
	if host != "127.0.0.1" && host != "localhost" && host != "::1" {
		return errHealth("url", i18n.B("健康地址的主机只能是本机（127.0.0.1 / localhost / [::1]）",
			"Health check address host must be loopback (127.0.0.1 / localhost / [::1])"))
	}
	if p := u.Port(); p != "" {
		port := 0
		for _, r := range p {
			if r < '0' || r > '9' {
				return errHealth("url", i18n.B("端口不是数字", "Port is not a number"))
			}
			port = port*10 + int(r-'0')
		}
		if port < 1 || port > 65535 {
			return errHealth("url", i18n.B("端口须在 1~65535 之间", "Port must be between 1 and 65535"))
		}
	}
	if u.User != nil {
		return errHealth("url", i18n.B("地址不能包含用户名密码（user@host 形态）",
			"Address must not contain credentials (user@host form)"))
	}
	// 路径与查询串为 ASCII 可见字符，禁空白/#/反引号/引号/尖括号/反斜杠（D-21 ④）。
	pathAndQuery := raw[strings.Index(raw, u.Host)+len(u.Host):]
	for _, r := range pathAndQuery {
		if r <= 0x20 || r >= 0x7F {
			return errHealth("url", i18n.B("地址含空白或非 ASCII 字符",
				"Address contains whitespace or non-ASCII characters"))
		}
	}
	if strings.ContainsAny(pathAndQuery, "#`\"'<>\\") {
		return errHealth("url", i18n.B("地址含不允许的字符（# ` 引号 尖括号 反斜杠）",
			"Address contains disallowed characters (# ` quotes angle brackets backslash)"))
	}
	return nil
}

// SaveHealthConfig 保存/关闭健康检查配置（POST /app/app/health，D-19）：
// APP_007 → D-21 地址约束（APP_017 field=url）→ 间隔 10~3600 → 状态码 100~599
// → UPDATE 三列（与审计同事务；app_health_updated detail={enabled,
// intervalSeconds, expectedStatus}，不含地址）→ url 非空时**同步探测一次**
// （≤5s）并把结论写入内存 map；url 置空时结论置 unknown 且后台循环不再探测。
// 幂等：覆盖式保存，重复提交同一配置结果一致。
func (s *Service) SaveHealthConfig(ctx context.Context, actr *authsvc.Identity, req HealthSaveRequest) (*HealthSaveData, error) {
	app, err := s.store.App().GetByID(ctx, req.AppID)
	if err != nil {
		return nil, errcode.ErrAppNotFound
	}
	enabled := false
	if req.URL != nil && strings.TrimSpace(*req.URL) != "" {
		enabled = true
		if err := validateHealthURL(strings.TrimSpace(*req.URL)); err != nil {
			return nil, err
		}
	}
	// 间隔与期望状态码：省略=沿用现值（首次配置取缺省）。
	interval := app.HealthIntervalSeconds
	if interval < HealthIntervalMin || interval > HealthIntervalMax {
		interval = HealthIntervalDefault
	}
	if req.IntervalSeconds != nil {
		interval = *req.IntervalSeconds
		if interval < HealthIntervalMin || interval > HealthIntervalMax {
			return nil, errHealth("intervalSeconds", i18n.T(ctx,
				fmt.Sprintf("检查间隔须在 %d~%d 秒之间", HealthIntervalMin, HealthIntervalMax),
				fmt.Sprintf("Check interval must be between %d and %d seconds", HealthIntervalMin, HealthIntervalMax)))
		}
	}
	expected := app.HealthExpectedStatus
	if expected < HealthStatusMin || expected > HealthStatusMax {
		expected = HealthExpectedStatusDefault
	}
	if req.ExpectedStatus != nil {
		expected = *req.ExpectedStatus
		if expected < HealthStatusMin || expected > HealthStatusMax {
			return nil, errHealth("expectedStatus", i18n.T(ctx,
				fmt.Sprintf("期望状态码须在 %d~%d 之间", HealthStatusMin, HealthStatusMax),
				fmt.Sprintf("Expected status code must be between %d and %d", HealthStatusMin, HealthStatusMax)))
		}
	}
	// UPDATE 三列（与审计同事务）；关闭时 health_url 写 NULL。
	var urlVal *string
	if enabled {
		v := strings.TrimSpace(*req.URL)
		urlVal = &v
	}
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("appmgmt: health tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := tx.App().UpdateHealthConfig(ctx, app.ID, urlVal, interval, expected); err != nil {
		return nil, fmt.Errorf("appmgmt: health update: %w", err)
	}
	detail := map[string]any{"enabled": enabled, "intervalSeconds": interval, "expectedStatus": expected}
	if err := tx.Audit().Append(ctx, auditEntry(actr, AuditActionHealthUpdated, ObjTypeApp,
		fmtID(app.ID), detail), s.clock()); err != nil {
		return nil, fmt.Errorf("appmgmt: health audit: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("appmgmt: health commit: %w", err)
	}
	// 同步首探测（保存 ≤5s 内即见结论，D-19 ⑥）；关闭即清除结论（置 unknown）。
	var concl *healthConclusion
	if enabled && s.healthProbe != nil {
		concl = s.probeOnce(ctx, *urlVal, expected)
	}
	s.setHealthConclusion(app.ID, concl)
	view := HealthView{
		Enabled:         enabled,
		URL:             urlVal,
		IntervalSeconds: interval,
		ExpectedStatus:  expected,
		Status:          HealthStatusUnknown,
	}
	if concl != nil {
		fillHealthView(&view, concl)
	}
	return &HealthSaveData{AppID: app.ID, Health: view}, nil
}

// probeOnce 单次探测并归一结论（detail 可读原因：返回 503 / 连接被拒绝 /
// 连接超时 / 连接失败——FR-13 ②；I-12 无写路径）。
func (s *Service) probeOnce(ctx context.Context, rawURL string, expected int) *healthConclusion {
	res := s.healthProbe.Probe(ctx, rawURL, expected, HealthCheckTimeout)
	c := &healthConclusion{checkedAt: s.clock(), status: HealthStatusUnhealthy}
	if res.Err != nil {
		detail := i18n.T(ctx, "连接失败", "Connection failed")
		msg := res.Err.Error()
		switch {
		case errors.Is(res.Err, context.DeadlineExceeded) || strings.Contains(msg, "timeout") ||
			strings.Contains(msg, "Timeout"):
			detail = i18n.T(ctx, "连接超时", "Connection timed out")
		case strings.Contains(msg, "refused"):
			detail = i18n.T(ctx, "连接被拒绝", "Connection refused")
		}
		c.detail = &detail
		return c
	}
	if res.StatusCode == expected {
		c.status = HealthStatusHealthy
		lat := res.LatencyMs
		c.latencyMs = &lat
		return c
	}
	detail := i18n.T(ctx,
		fmt.Sprintf("返回 %d", res.StatusCode),
		fmt.Sprintf("Returned %d", res.StatusCode))
	c.detail = &detail
	return c
}

// setHealthConclusion 写内存结论（nil=清除，置 unknown；状态变化记一条 Info
// 日志，不逐次刷日志——D-20）。
func (s *Service) setHealthConclusion(appID int64, concl *healthConclusion) {
	s.healthMu.Lock()
	defer s.healthMu.Unlock()
	if concl == nil {
		delete(s.healthState, appID)
		return
	}
	old, had := s.healthState[appID]
	s.healthState[appID] = concl
	if !had || old.status != concl.status {
		slog.InfoContext(context.Background(), "app health status changed",
			"appId", appID, "status", concl.status)
	}
}

// clearHealthState 应用删除时清除其内存结论（配置随档案行删除；增量 v1.3 A 表）。
func (s *Service) clearHealthState(appID int64) {
	s.healthMu.Lock()
	defer s.healthMu.Unlock()
	delete(s.healthState, appID)
	delete(s.healthLastCheck, appID)
}

// healthViewOf app/list 条目的健康视图（读配置 + 内存结论；不触发探测——
// list 请求不等待 HTTP 探测，D-19）。
func (s *Service) healthViewOf(a storeapp.App) HealthView {
	view := HealthView{
		Enabled:         a.HealthURL != nil,
		URL:             a.HealthURL,
		IntervalSeconds: a.HealthIntervalSeconds,
		ExpectedStatus:  a.HealthExpectedStatus,
		Status:          HealthStatusUnknown,
	}
	if view.IntervalSeconds < HealthIntervalMin || view.IntervalSeconds > HealthIntervalMax {
		view.IntervalSeconds = HealthIntervalDefault
	}
	if view.ExpectedStatus < HealthStatusMin || view.ExpectedStatus > HealthStatusMax {
		view.ExpectedStatus = HealthExpectedStatusDefault
	}
	s.healthMu.Lock()
	concl := s.healthState[a.ID]
	s.healthMu.Unlock()
	if concl != nil {
		fillHealthView(&view, concl)
	}
	return view
}

// fillHealthView 用内存结论填充视图（unknown 兜底）。
func fillHealthView(view *HealthView, c *healthConclusion) {
	if c == nil {
		return
	}
	ts := formatTS(c.checkedAt)
	view.Status = c.status
	view.CheckedAt = &ts
	view.Detail = c.detail
	view.LatencyMs = c.latencyMs
}

// RunHealthChecker 后台探测循环（D-20；main 统一编排——wg + ctx 取消退出，
// G-06，与 monitoring Collector 同构）：基础节拍 10s；每拍读取已配置健康检查
// 的应用清单，对「距上次检查 ≥ 该应用间隔」的应用发起探测；并发上限 8；
// **不自动重启、不告警、不改动应用**（I-12 只检查不处置）。
func (s *Service) RunHealthChecker(ctx context.Context) error {
	ticker := time.NewTicker(HealthCheckTick)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			s.healthTick(ctx)
		}
	}
}

// healthTick 单轮到期判定与受限并发探测。
func (s *Service) healthTick(ctx context.Context) {
	if s.healthProbe == nil {
		return
	}
	cfgs, err := s.store.App().ListHealthConfigs(ctx)
	if err != nil {
		slog.WarnContext(ctx, "appmgmt: list health configs", "err", err)
		return
	}
	now := s.clock()
	sem := make(chan struct{}, HealthProbeConcurrency)
	var wg sync.WaitGroup
	for _, c := range cfgs {
		if !s.healthDue(c.AppID, now, time.Duration(c.Interval)*time.Second) {
			continue
		}
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			wg.Wait()
			return
		}
		wg.Add(1)
		go func(c storeapp.HealthConfig) {
			defer wg.Done()
			defer func() { <-sem }()
			if r := recover(); r != nil { // 单探测 panic 隔离（backend-03 §5）
				slog.Error("appmgmt: health probe panic", "appId", c.AppID, "panic", r)
				return
			}
			pctx, cancel := context.WithTimeout(ctx, HealthCheckTimeout)
			defer cancel()
			concl := s.probeOnce(pctx, c.URL, c.Expected)
			s.setHealthConclusion(c.AppID, concl)
		}(c)
	}
	wg.Wait()
}

// healthDue 到期判定（距上次检查 ≥ 该应用间隔；首次配置即到期）。此刻即登记
// 本拍（并发探测在途时下一拍不重复发起）。
func (s *Service) healthDue(appID int64, now time.Time, interval time.Duration) bool {
	s.healthMu.Lock()
	defer s.healthMu.Unlock()
	last, ok := s.healthLastCheck[appID]
	if ok && now.Sub(last) < interval {
		return false
	}
	s.healthLastCheck[appID] = now
	return true
}
