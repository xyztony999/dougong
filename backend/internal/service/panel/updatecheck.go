package panel

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/dougong/dougong/backend/internal/errcode"
)

// UpdateCheck POST /panel/system/update-check（admin）：双重门控单次外呼
// （I-P05：update_check=0 → PANEL_004；=1 且管理员手动触发或登录成功后自动
// 检查一次才产生一次外呼——v3.12 D-P38，仍无后台定时 / 周期检查）；
// 失败不自动重试（D-P09/R-09）；结果为过程数据不落库、触发不落审计
// （PRD FR-16 口径：仅开关变更记审计）。
func (s *Service) UpdateCheck(ctx context.Context) (*UpdateCheckResult, error) {
	cfg, err := s.st.Config().Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("panel: update check get config: %w", err)
	}
	if !cfg.UpdateCheck {
		return nil, errcode.ErrUpdateCheckDisabled // PANEL_004（I-P05）
	}
	if s.source == nil {
		// 版本源未装配（A-P8 裁定：触发即 PANEL_005，ACL 缝合到位，接入适配器
		// 零契约变更）。
		slog.InfoContext(ctx, "panel: update check triggered without version source")
		return nil, errcode.ErrUpdateCheckFailed
	}
	// 单次触发单次请求（无自动重试）；超时上限为编译期常量。
	fctx, cancel := context.WithTimeout(ctx, UpdateCheckTimeout)
	defer cancel()
	latest, body, htmlURL, err := s.fetchLatestReleaseInfo(fctx)
	if err != nil {
		slog.WarnContext(ctx, "panel: update check fetch", "err", err)
		return nil, errcode.ErrUpdateCheckFailed // PANEL_005
	}
	if strings.TrimSpace(latest) == "" {
		slog.WarnContext(ctx, "panel: update check empty latest version")
		return nil, errcode.ErrUpdateCheckFailed // 清单格式不符
	}
	current := GetVersionInfo().Version
	// 当前版本为开发构建（不可解析）时视作 0.0.0（恒提示有更新）；
	// latest 不可解析 → PANEL_005（清单格式不符）。
	if _, err := parseSemver(current); err != nil {
		current = "0.0.0"
	}
	cmp, err := CompareSemver(latest, current)
	if err != nil {
		slog.WarnContext(ctx, "panel: update check parse version", "latest", latest, "err", err)
		return nil, errcode.ErrUpdateCheckFailed
	}
	updateAvailable := cmp > 0
	res := &UpdateCheckResult{
		CurrentVersion:  GetVersionInfo().Version,
		LatestVersion:   &latest,
		UpdateAvailable: updateAvailable,
		CheckedAt:       s.now(),
		// v3.8（D-P29/D-P34）：canDownload = updateAvailable 且 online_update=1。
		CanDownload: updateAvailable && cfg.OnlineUpdate,
	}
	// v3.12 additive（D-P37）：无新版本时三字段恒为 null / false / null。
	if updateAvailable {
		res.ReleaseNotes, res.ReleaseNotesTruncated = normalizeReleaseNotes(body)
		res.ReleaseURL = normalizeReleaseURL(htmlURL)
	}
	return res, nil
}

// fetchLatestReleaseInfo 单次外呼读取最新版本号与发布信息（v3.12 D-P37）：
// 版本源同时实现 ReleaseSource 时经同一 latest 响应读取 tag_name / body /
// html_url（不新增外呼）；仅实现 VersionSource 的旧适配器回落 LatestVersion，
// 发布说明与发布链接为空（响应侧归一为 null）。
func (s *Service) fetchLatestReleaseInfo(ctx context.Context) (tag, body, htmlURL string, err error) {
	if rs, ok := s.source.(ReleaseSource); ok && rs != nil {
		rel, rerr := rs.LatestRelease(ctx)
		if rerr != nil {
			return "", "", "", fmt.Errorf("version source latest release: %w", rerr)
		}
		if rel == nil {
			return "", "", "", fmt.Errorf("version source latest release: nil release")
		}
		return rel.TagName, rel.Body, rel.HTMLURL, nil
	}
	tag, err = s.source.LatestVersion(ctx)
	if err != nil {
		return "", "", "", fmt.Errorf("version source latest version: %w", err)
	}
	return tag, "", "", nil
}

// normalizeReleaseNotes 清洗发布说明（v3.12 D-P37）：去首尾空白；空 / 仅空白 →
// (nil,false)；非空按 Unicode 码点截断至 UpdateCheckReleaseNotesMaxChars 字符
// （超出置 truncated=true，不追加省略号，截断提示由前端标注）。
func normalizeReleaseNotes(body string) (*string, bool) {
	notes := strings.TrimSpace(body)
	if notes == "" {
		return nil, false
	}
	runes := []rune(notes)
	if len(runes) > UpdateCheckReleaseNotesMaxChars {
		clipped := string(runes[:UpdateCheckReleaseNotesMaxChars])
		return &clipped, true
	}
	return &notes, false
}

// normalizeReleaseURL 校验发布链接（v3.12 D-P37）：去首尾空白；仅接受 https://
// 绝对 URL（scheme=https 且 host 非空）且长度 ≤ UpdateCheckReleaseURLMaxLen 字符；
// 其余（http / javascript / data / 相对地址 / 超长 / 空）→ nil。
func normalizeReleaseURL(raw string) *string {
	link := strings.TrimSpace(raw)
	if link == "" || utf8.RuneCountInString(link) > UpdateCheckReleaseURLMaxLen {
		return nil
	}
	u, err := url.Parse(link)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.Host == "" {
		return nil
	}
	return &link
}

// readLimitedBody 读取响应体并限制长度（v3.12 UPDATE_CHECK_RESPONSE_MAX_BYTES：
// io.LimitReader 防超大响应占用内存；超限按版本源响应异常处理 → PANEL_005）。
func readLimitedBody(body io.Reader, maxBytes int64) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(body, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}
	if int64(len(raw)) > maxBytes {
		return nil, fmt.Errorf("response body exceeds %d bytes", maxBytes)
	}
	return raw, nil
}

// HTTPVersionSource 是经 HTTP 拉取版本清单的旧适配器（D-P09 ACL 隔离：
// 清单格式为适配器内部实现——{"latestVersion":"v1.2.3"}；源定稿后仅改
// 本适配器，接口契约不变。Endpoint 为空即未配置，调用返回错误→PANEL_005）。
// v3.12：该适配器不提供发布说明 / 发布链接，update-check 响应三者恒为
// null / false / null（D-P37）。
type HTTPVersionSource struct {
	Endpoint string
	Client   *http.Client
}

// LatestVersion 实现 VersionSource。
func (h *HTTPVersionSource) LatestVersion(ctx context.Context) (string, error) {
	if strings.TrimSpace(h.Endpoint) == "" {
		return "", fmt.Errorf("version source endpoint not configured")
	}
	client := h.Client
	if client == nil {
		client = &http.Client{Timeout: UpdateCheckTimeout}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, h.Endpoint, nil)
	if err != nil {
		return "", fmt.Errorf("new request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetch manifest: %w", err)
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			slog.WarnContext(ctx, "panel: update check close body", "err", cerr)
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("manifest status %d", resp.StatusCode)
	}
	raw, err := readLimitedBody(resp.Body, UpdateCheckResponseMaxBytes)
	if err != nil {
		return "", fmt.Errorf("read manifest: %w", err)
	}
	var manifest struct {
		LatestVersion string `json:"latestVersion"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return "", fmt.Errorf("decode manifest: %w", err)
	}
	return manifest.LatestVersion, nil
}

// DefaultUpdateRepo 是默认版本源仓库（斗拱开源发布仓；D-P09 源定稿落地）。
const DefaultUpdateRepo = "xyztony999/dougong"

// GitHubReleaseSource 经 GitHub Releases API 取最新 release 的元数据（D-P09；
// v3.12 D-P37：同一 response 同时读取 tag_name / body / html_url）。BaseURL /
// Repo / Client 可注入（测试用 httptest）；缺省指向 api.github.com 的
// DefaultUpdateRepo。GitHub API 要求 User-Agent，匿名限流 60 次/时对单次检查足够。
type GitHubReleaseSource struct {
	BaseURL string // 缺省 https://api.github.com
	Repo    string // 缺省 DefaultUpdateRepo（owner/name）
	Client  *http.Client
}

// releasePayload 是 GitHub Releases latest 响应的解析视图（同一响应取 tag_name /
// body / html_url，在线更新另取 assets；v3.12 D-P37）。
type releasePayload struct {
	TagName string `json:"tag_name"`
	Body    string `json:"body"`
	HTMLURL string `json:"html_url"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

// fetchLatest 单次 GET /repos/{repo}/releases/latest 并解析全部字段（v3.12 D-P37：
// 响应体读取上限 UPDATE_CHECK_RESPONSE_MAX_BYTES，超限 / 解码失败均返回错误）。
func (g *GitHubReleaseSource) fetchLatest(ctx context.Context, userAgent string) (*releasePayload, error) {
	base := strings.TrimRight(g.BaseURL, "/")
	if base == "" {
		base = "https://api.github.com"
	}
	repo := g.Repo
	if repo == "" {
		repo = DefaultUpdateRepo
	}
	client := g.Client
	if client == nil {
		client = &http.Client{Timeout: UpdateCheckTimeout}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/repos/"+repo+"/releases/latest", nil)
	if err != nil {
		return nil, fmt.Errorf("new request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch latest release: %w", err)
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			slog.WarnContext(ctx, "panel: update check close body", "err", cerr)
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("latest release status %d", resp.StatusCode)
	}
	raw, err := readLimitedBody(resp.Body, UpdateCheckResponseMaxBytes)
	if err != nil {
		return nil, fmt.Errorf("read latest release: %w", err)
	}
	var rel releasePayload
	if err := json.Unmarshal(raw, &rel); err != nil {
		return nil, fmt.Errorf("decode release: %w", err)
	}
	return &rel, nil
}

// LatestVersion 实现 VersionSource：GET /repos/{repo}/releases/latest → tag_name。
func (g *GitHubReleaseSource) LatestVersion(ctx context.Context) (string, error) {
	rel, err := g.fetchLatest(ctx, "dougong-panel-update-check")
	if err != nil {
		return "", fmt.Errorf("fetch latest version: %w", err)
	}
	return rel.TagName, nil
}

// LatestRelease 实现 ReleaseSource：GET /repos/{repo}/releases/latest → tag_name、
// 发布说明 body、发布链接 html_url 与资产清单（v3.12 同一响应，供 update-check
// 内嵌发布信息与在线更新下载三件共用；D-P30/D-P37）。
func (g *GitHubReleaseSource) LatestRelease(ctx context.Context) (*ReleaseInfo, error) {
	rel, err := g.fetchLatest(ctx, "dougong-panel-update")
	if err != nil {
		return nil, fmt.Errorf("fetch latest release: %w", err)
	}
	info := &ReleaseInfo{
		TagName: rel.TagName,
		Body:    rel.Body,
		HTMLURL: rel.HTMLURL,
		Assets:  make([]ReleaseAsset, 0, len(rel.Assets)),
	}
	for _, a := range rel.Assets {
		info.Assets = append(info.Assets, ReleaseAsset{Name: a.Name, URL: a.BrowserDownloadURL})
	}
	return info, nil
}

// 编译期：GitHubReleaseSource 实现带资产清单的版本源（检查与下载共用）。
var _ ReleaseSource = (*GitHubReleaseSource)(nil)

// ---- 语义化版本比较（semver 2.0.0 核心规则：MAJOR.MINOR.PATCH，可选先行版；
// build metadata 忽略；无先行版 > 有先行版；数字标识 < 字母数字标识）----

type semver struct {
	major, minor, patch uint64
	pre                 []string
}

// CompareSemver 比较语义化版本 a 与 b：a>b → 1、a<b → -1、相等 → 0。
// 前缀 v 可选；缺省 minor/patch 补 0；解析失败返回错误。
func CompareSemver(a, b string) (int, error) {
	pa, err := parseSemver(a)
	if err != nil {
		return 0, err
	}
	pb, err := parseSemver(b)
	if err != nil {
		return 0, err
	}
	if c := cmpUint(pa.major, pb.major); c != 0 {
		return c, nil
	}
	if c := cmpUint(pa.minor, pb.minor); c != 0 {
		return c, nil
	}
	if c := cmpUint(pa.patch, pb.patch); c != 0 {
		return c, nil
	}
	if len(pa.pre) == 0 && len(pb.pre) == 0 {
		return 0, nil
	}
	if len(pa.pre) == 0 {
		return 1, nil // 1.0.0 > 1.0.0-rc.1
	}
	if len(pb.pre) == 0 {
		return -1, nil
	}
	for i := 0; i < len(pa.pre) && i < len(pb.pre); i++ {
		x, y := pa.pre[i], pb.pre[i]
		xNum, yNum := allDigits(x), allDigits(y)
		switch {
		case xNum && yNum:
			xi, _ := strconv.ParseUint(x, 10, 64)
			yi, _ := strconv.ParseUint(y, 10, 64)
			if c := cmpUint(xi, yi); c != 0 {
				return c, nil
			}
		case xNum:
			return -1, nil // 数字标识排序低于字母数字标识
		case yNum:
			return 1, nil
		default:
			if c := strings.Compare(x, y); c != 0 {
				return c, nil
			}
		}
	}
	return cmpUint(uint64(len(pa.pre)), uint64(len(pb.pre))), nil
}

func parseSemver(v string) (semver, error) {
	s := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(v), "v"))
	if s == "" {
		return semver{}, fmt.Errorf("semver: empty version %q", v)
	}
	if i := strings.IndexByte(s, '+'); i >= 0 { // build metadata 忽略
		s = s[:i]
	}
	var pre string
	if i := strings.IndexByte(s, '-'); i >= 0 {
		pre = s[i+1:]
		s = s[:i]
	}
	parts := strings.Split(s, ".")
	if len(parts) == 0 || len(parts) > 3 {
		return semver{}, fmt.Errorf("semver: %q", v)
	}
	var nums [3]uint64
	for i, p := range parts {
		if !allDigits(p) {
			return semver{}, fmt.Errorf("semver: %q", v)
		}
		n, err := strconv.ParseUint(p, 10, 64)
		if err != nil {
			return semver{}, fmt.Errorf("semver %q: %w", v, err)
		}
		nums[i] = n
	}
	sv := semver{major: nums[0], minor: nums[1], patch: nums[2]}
	if pre != "" {
		sv.pre = strings.Split(pre, ".")
		for _, id := range sv.pre {
			if id == "" {
				return semver{}, fmt.Errorf("semver: %q", v)
			}
		}
	}
	return sv, nil
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return true
}

func cmpUint(a, b uint64) int {
	switch {
	case a > b:
		return 1
	case a < b:
		return -1
	default:
		return 0
	}
}
