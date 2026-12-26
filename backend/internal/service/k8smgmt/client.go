package k8smgmt

import (
	"bytes"
	"context"
	"crypto/tls"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dougong/dougong/backend/internal/i18n"
)

const maxAPIBody = 1 << 20

func (cfg resolvedConfig) httpClient() *http.Client {
	tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12}
	if pool := cfg.trustPool(); pool != nil {
		tlsCfg.RootCAs = pool
	}
	if cfg.hasClient {
		tlsCfg.Certificates = []tls.Certificate{cfg.clientCert}
	}
	return &http.Client{
		Timeout: 20 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: tlsCfg,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func (cfg resolvedConfig) call(ctx context.Context, method, pth, contentType string, body []byte) (int, []byte, error) {
	if !strings.HasPrefix(pth, "/") || strings.Contains(pth, "..") {
		return 0, nil, errK8sParam.WithData(map[string]any{"reason": i18n.B("请求路径不合法", "Invalid request path")})
	}
	base, err := url.Parse(cfg.server)
	if err != nil {
		return 0, nil, errK8sBad.WithData(map[string]any{"reason": i18n.B("集群地址无法解析", "Cannot parse cluster address")})
	}
	ref, err := url.Parse(pth)
	if err != nil {
		return 0, nil, errK8sParam.WithData(map[string]any{"reason": i18n.B("请求路径不合法", "Invalid request path")})
	}
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, base.ResolveReference(ref).String(), reader)
	if err != nil {
		return 0, nil, errK8sAPI.WithData(map[string]any{"reason": i18n.B("无法发起请求", "Cannot initiate request")})
	}
	if cfg.token != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.token)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("Accept", "application/json, */*")
	resp, err := cfg.httpClient().Do(req)
	if err != nil {
		return 0, nil, errK8sAPI.WithData(map[string]any{"reason": i18n.B("连不上集群", "Cannot connect to the cluster")})
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxAPIBody+1))
	if err != nil {
		return resp.StatusCode, nil, errK8sAPI.WithData(map[string]any{"reason": i18n.B("读取集群响应失败", "Failed to read cluster response")})
	}
	if len(raw) > maxAPIBody {
		raw = raw[:maxAPIBody]
	}
	return resp.StatusCode, raw, nil
}

func statusErr(code int, body []byte) error {
	reason := clipText(string(body), 240)
	if reason == "" {
		reason = http.StatusText(code)
	}
	if code == http.StatusNotFound {
		return errK8sMissing.WithData(map[string]any{"reason": reason})
	}
	return errK8sAPI.WithData(map[string]any{"status": code, "reason": reason})
}

func clipText(s string, max int) string {
	s = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(s, "\r", " "), "\n", " "))
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max]) + "…"
}
