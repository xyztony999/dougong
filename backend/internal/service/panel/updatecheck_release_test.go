package panel

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"unicode/utf8"
)

// releaseJSONServer 返回 GitHub Releases latest 替身（固定 JSON 体 + 请求计数）。
func releaseJSONServer(t *testing.T, body func() string) (*httptest.Server, *int32) {
	t.Helper()
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body()))
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

// releaseJSON 构造 GitHub latest 响应 JSON（tag_name / body / html_url）。
func releaseJSON(tag, body, htmlURL string) string {
	return fmt.Sprintf(`{"tag_name":%q,"body":%q,"html_url":%q}`, tag, body, htmlURL)
}

// newUpdateCheckService 构造开启 update_check 的服务并注入版本源。
func newUpdateCheckService(t *testing.T, src VersionSource) *Service {
	t.Helper()
	svc, _ := newTestService(t)
	svc.source = src
	if _, err := svc.UpdateConfig(context.Background(), adminActor(), UpdateConfigRequest{UpdateCheck: ptr(true)}); err != nil {
		t.Fatalf("enable update check: %v", err)
	}
	return svc
}

// TestUpdateCheckReleaseSameResponse 断言 v3.12（D-P37）：update-check 经
// GitHubReleaseSource 的同一 latest 响应同时解析 tag_name / body / html_url，
// 版本源仅收到 1 次请求；旧 5 字段类型与语义不变。
func TestUpdateCheckReleaseSameResponse(t *testing.T) {
	srv, hits := releaseJSONServer(t, func() string {
		return releaseJSON("v9.9.9", "  ## 更新内容\n- 登录后弹窗提醒  ",
			"https://github.com/xyztony999/dougong/releases/tag/v9.9.9")
	})
	svc := newUpdateCheckService(t, &GitHubReleaseSource{BaseURL: srv.URL})
	res, err := svc.UpdateCheck(context.Background())
	if err != nil {
		t.Fatalf("update check: %v", err)
	}
	if got := atomic.LoadInt32(hits); got != 1 {
		t.Fatalf("version source requests = %d, want 1 (same response, no extra call)", got)
	}
	if res.LatestVersion == nil || *res.LatestVersion != "v9.9.9" || !res.UpdateAvailable {
		t.Fatalf("legacy fields changed: %+v", res)
	}
	if res.CurrentVersion == "" || res.CheckedAt.IsZero() {
		t.Fatalf("currentVersion/checkedAt missing: %+v", res)
	}
	if res.ReleaseNotes == nil || *res.ReleaseNotes != "## 更新内容\n- 登录后弹窗提醒" {
		t.Fatalf("releaseNotes = %v", res.ReleaseNotes)
	}
	if res.ReleaseNotesTruncated {
		t.Fatal("releaseNotesTruncated = true, want false")
	}
	if res.ReleaseURL == nil || *res.ReleaseURL != "https://github.com/xyztony999/dougong/releases/tag/v9.9.9" {
		t.Fatalf("releaseUrl = %v", res.ReleaseURL)
	}
}

// TestUpdateCheckReleaseFieldsTable 端到端表驱动：发布说明 / 发布链接 / 截断 /
// 无新版本三字段恒 null-false-null（D-P37）。
func TestUpdateCheckReleaseFieldsTable(t *testing.T) {
	longNotes := strings.Repeat("更", UpdateCheckReleaseNotesMaxChars+3)
	tests := []struct {
		name          string
		tag           string
		body          string
		htmlURL       string
		wantAvailable bool
		wantNotes     *string
		wantTruncated bool
		wantURL       *string
	}{
		{
			name: "notes and https link", tag: "v9.9.9", body: "  本次更新\n- 条目  ",
			htmlURL: "https://example.com/releases/v9.9.9", wantAvailable: true,
			wantNotes: ptr("本次更新\n- 条目"), wantTruncated: false, wantURL: ptr("https://example.com/releases/v9.9.9"),
		},
		{
			name: "empty body null notes", tag: "v9.9.9", body: "",
			htmlURL: "https://example.com/releases/v9.9.9", wantAvailable: true,
			wantNotes: nil, wantTruncated: false, wantURL: ptr("https://example.com/releases/v9.9.9"),
		},
		{
			name: "whitespace body null notes", tag: "v9.9.9", body: " \n\t ", htmlURL: "",
			wantAvailable: true, wantNotes: nil, wantTruncated: false, wantURL: nil,
		},
		{
			name: "non https link null", tag: "v9.9.9", body: "说明",
			htmlURL: "http://example.com/releases/v9.9.9", wantAvailable: true,
			wantNotes: ptr("说明"), wantTruncated: false, wantURL: nil,
		},
		{
			name: "over long notes truncated", tag: "v9.9.9", body: longNotes,
			htmlURL: "https://example.com/releases/v9.9.9", wantAvailable: true,
			wantNotes: ptr(strings.Repeat("更", UpdateCheckReleaseNotesMaxChars)), wantTruncated: true,
			wantURL: ptr("https://example.com/releases/v9.9.9"),
		},
		{
			name: "no new version suppresses fields", tag: "v0.0.0", body: "说明",
			htmlURL: "https://example.com/releases/v0.0.0", wantAvailable: false,
			wantNotes: nil, wantTruncated: false, wantURL: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, _ := releaseJSONServer(t, func() string { return releaseJSON(tt.tag, tt.body, tt.htmlURL) })
			svc := newUpdateCheckService(t, &GitHubReleaseSource{BaseURL: srv.URL})
			res, err := svc.UpdateCheck(context.Background())
			if err != nil {
				t.Fatalf("update check: %v", err)
			}
			if res.UpdateAvailable != tt.wantAvailable {
				t.Fatalf("updateAvailable = %v, want %v", res.UpdateAvailable, tt.wantAvailable)
			}
			if (res.ReleaseNotes == nil) != (tt.wantNotes == nil) || (res.ReleaseNotes != nil && *res.ReleaseNotes != *tt.wantNotes) {
				t.Fatalf("releaseNotes = %v, want %v", res.ReleaseNotes, tt.wantNotes)
			}
			if res.ReleaseNotesTruncated != tt.wantTruncated {
				t.Fatalf("releaseNotesTruncated = %v, want %v", res.ReleaseNotesTruncated, tt.wantTruncated)
			}
			if (res.ReleaseURL == nil) != (tt.wantURL == nil) || (res.ReleaseURL != nil && *res.ReleaseURL != *tt.wantURL) {
				t.Fatalf("releaseUrl = %v, want %v", res.ReleaseURL, tt.wantURL)
			}
		})
	}
}

// TestNormalizeReleaseNotes 发布说明清洗与 Unicode 码点截断表驱动（D-P37）。
func TestNormalizeReleaseNotes(t *testing.T) {
	maxNotes := strings.Repeat("中", UpdateCheckReleaseNotesMaxChars)
	tests := []struct {
		name          string
		body          string
		wantNil       bool
		want          string
		wantTruncated bool
	}{
		{"plain", "本次更新\n- 条目", false, "本次更新\n- 条目", false},
		{"trimmed", "  \n 内容 \t ", false, "内容", false},
		{"empty", "", true, "", false},
		{"whitespace only", " \n\t ", true, "", false},
		{"exact max runes", maxNotes, false, maxNotes, false},
		{"over max runes truncated", maxNotes + "中", false, maxNotes, true},
		{"mixed ascii multibyte code points", strings.Repeat("a", UpdateCheckReleaseNotesMaxChars) + "中", false, strings.Repeat("a", UpdateCheckReleaseNotesMaxChars), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, truncated := normalizeReleaseNotes(tt.body)
			if tt.wantNil {
				if got != nil || truncated {
					t.Fatalf("normalizeReleaseNotes = (%v, %v), want (nil, false)", got, truncated)
				}
				return
			}
			if got == nil || *got != tt.want || truncated != tt.wantTruncated {
				t.Fatalf("normalizeReleaseNotes = (%v, %v), want (%q, %v)", got, truncated, tt.want, tt.wantTruncated)
			}
			if n := utf8.RuneCountInString(*got); n > UpdateCheckReleaseNotesMaxChars {
				t.Fatalf("notes rune count = %d > %d", n, UpdateCheckReleaseNotesMaxChars)
			}
		})
	}
}

// TestNormalizeReleaseURL 发布链接校验表驱动（D-P37：仅 https 绝对 URL、host 非空、
// ≤ 2048 字符；http / javascript / data / 相对 / 超长 / 空 → null）。
func TestNormalizeReleaseURL(t *testing.T) {
	base := "https://example.com/releases/tag/"
	exact := base + strings.Repeat("a", UpdateCheckReleaseURLMaxLen-len(base))
	if len(exact) != UpdateCheckReleaseURLMaxLen {
		t.Fatalf("fixture length = %d, want %d", len(exact), UpdateCheckReleaseURLMaxLen)
	}
	tests := []struct {
		name string
		raw  string
		want *string
	}{
		{"valid https", "https://github.com/xyztony999/dougong/releases/tag/v0.8.4", ptr("https://github.com/xyztony999/dougong/releases/tag/v0.8.4")},
		{"trimmed", "  https://example.com/release  ", ptr("https://example.com/release")},
		{"exact max length", exact, ptr(exact)},
		{"over max length", exact + "a", nil},
		{"http rejected", "http://example.com/release", nil},
		{"javascript rejected", "javascript:alert(1)", nil},
		{"data rejected", "data:text/html,<script>alert(1)</script>", nil},
		{"relative rejected", "/releases/tag/v1", nil},
		{"protocol relative rejected", "//example.com/release", nil},
		{"empty", "", nil},
		{"whitespace only", "   ", nil},
		{"https without host", "https://", nil},
		{"https empty host path", "https:///path", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeReleaseURL(tt.raw)
			if tt.want == nil {
				if got != nil {
					t.Fatalf("normalizeReleaseURL(%q) = %q, want nil", tt.raw, *got)
				}
				return
			}
			if got == nil || *got != *tt.want {
				t.Fatalf("normalizeReleaseURL(%q) = %v, want %q", tt.raw, got, *tt.want)
			}
		})
	}
}

// TestUpdateCheckLegacyVersionSourceNullReleaseFields 旧适配器仅实现
// VersionSource（无 body / html_url）时发布信息恒为 null / false / null。
func TestUpdateCheckLegacyVersionSourceNullReleaseFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"latestVersion":"2.0.0"}`))
	}))
	defer srv.Close()
	for _, tt := range []struct {
		name string
		src  VersionSource
	}{
		{"http version source", &HTTPVersionSource{Endpoint: srv.URL}},
		{"stub version source", stubVersionSource{version: "v1.2.3"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			svc := newUpdateCheckService(t, tt.src)
			res, err := svc.UpdateCheck(context.Background())
			if err != nil {
				t.Fatalf("update check: %v", err)
			}
			if !res.UpdateAvailable {
				t.Fatalf("updateAvailable = false: %+v", res)
			}
			if res.ReleaseNotes != nil || res.ReleaseNotesTruncated || res.ReleaseURL != nil {
				t.Fatalf("legacy source release fields = %+v, want null/false/null", res)
			}
		})
	}
}

// TestUpdateCheckResponseLimitAndErrors 响应体 1 MiB 上限与失败路径（均 PANEL_005、
// 仅 1 次外呼不重试；旧 HTTPVersionSource 与 LatestRelease 同限）。
func TestUpdateCheckResponseLimitAndErrors(t *testing.T) {
	ctx := context.Background()

	// 1) 响应体超 1 MiB → PANEL_005（仅 1 次外呼，不重试）。
	huge := `{"tag_name":"v9.9.9","body":"` + strings.Repeat("a", UpdateCheckResponseMaxBytes) + `"}`
	srvHuge, hitsHuge := releaseJSONServer(t, func() string { return huge })
	svc := newUpdateCheckService(t, &GitHubReleaseSource{BaseURL: srvHuge.URL})
	_, err := svc.UpdateCheck(ctx)
	wantSymbol(t, err, "PANEL_005")
	if got := atomic.LoadInt32(hitsHuge); got != 1 {
		t.Fatalf("oversized response requests = %d, want 1 (no retry)", got)
	}

	// 2) 解码失败 → PANEL_005。
	srvBad, _ := releaseJSONServer(t, func() string { return `{"tag_name":` })
	svc = newUpdateCheckService(t, &GitHubReleaseSource{BaseURL: srvBad.URL})
	_, err = svc.UpdateCheck(ctx)
	wantSymbol(t, err, "PANEL_005")

	// 3) 版本源非 200 → PANEL_005。
	srvFail := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srvFail.Close()
	svc = newUpdateCheckService(t, &GitHubReleaseSource{BaseURL: srvFail.URL})
	_, err = svc.UpdateCheck(ctx)
	wantSymbol(t, err, "PANEL_005")

	// 4) 旧 HTTPVersionSource 同样受限 1 MiB。
	httpSrc := &HTTPVersionSource{Endpoint: srvHuge.URL}
	if _, err := httpSrc.LatestVersion(ctx); err == nil {
		t.Fatal("HTTPVersionSource oversized response must error")
	}

	// 5) LatestRelease（在线更新下载共用）同样受限 1 MiB。
	if _, err := (&GitHubReleaseSource{BaseURL: srvHuge.URL}).LatestRelease(ctx); err == nil {
		t.Fatal("LatestRelease oversized response must error")
	}
}

// TestUpdateCheckDisabledNoOutbound update_check=0（默认）→ PANEL_004，且零外呼。
func TestUpdateCheckDisabledNoOutbound(t *testing.T) {
	srv, hits := releaseJSONServer(t, func() string {
		return releaseJSON("v9.9.9", "notes", "https://example.com/releases/v9.9.9")
	})
	svc, _ := newTestService(t)
	svc.source = &GitHubReleaseSource{BaseURL: srv.URL}
	_, err := svc.UpdateCheck(context.Background())
	wantSymbol(t, err, "PANEL_004")
	if got := atomic.LoadInt32(hits); got != 0 {
		t.Fatalf("update_check=0 outbound requests = %d, want 0", got)
	}
}

// TestGitHubReleaseSourceLatestReleaseMetadata LatestRelease 同一响应解析
// tag_name / body / html_url / assets（在线更新下载与检查共用，D-P30/D-P37）。
func TestGitHubReleaseSourceLatestReleaseMetadata(t *testing.T) {
	srv, hits := releaseJSONServer(t, func() string {
		return `{"tag_name":"v9.9.9","body":"发布说明","html_url":"https://github.com/xyztony999/dougong/releases/tag/v9.9.9",` +
			`"assets":[{"name":"dougong-linux-amd64.tar.gz","browser_download_url":"https://example.com/dougong-linux-amd64.tar.gz"}]}`
	})
	rel, err := (&GitHubReleaseSource{BaseURL: srv.URL}).LatestRelease(context.Background())
	if err != nil {
		t.Fatalf("LatestRelease: %v", err)
	}
	if got := atomic.LoadInt32(hits); got != 1 {
		t.Fatalf("requests = %d, want 1", got)
	}
	if rel.TagName != "v9.9.9" || rel.Body != "发布说明" || rel.HTMLURL != "https://github.com/xyztony999/dougong/releases/tag/v9.9.9" {
		t.Fatalf("release = %+v", rel)
	}
	if len(rel.Assets) != 1 || rel.Assets[0].Name != "dougong-linux-amd64.tar.gz" || rel.Assets[0].URL != "https://example.com/dougong-linux-amd64.tar.gz" {
		t.Fatalf("assets = %+v", rel.Assets)
	}
}
