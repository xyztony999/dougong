package firewall

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// v1.12 地区封禁数据源与缓存（api-firewall.md v1.2 D-26）：
// 国家 CIDR 列表按需 HTTPS 拉取（配置键 firewall.geoip_base_url，模板含 {cc}；
// 超时 20s / ≤2 MiB / ≤10 万条 / 行须合法 IPv4/IPv6 CIDR）→ 校验后缓存面板
// 数据目录 firewall-geo/{cc}.zone（临时文件 + rename 原子写，0600）。
// 联网属 R-09 用户主动例外（仅新增地区封禁时触发）。

const (
	// DefaultGeoIPBaseURL 默认公开 CIDR 列表基地址（模板含 {cc}；实现期联网核对）。
	DefaultGeoIPBaseURL = "https://www.ipdeny.com/ipblocks/data/aggregated/{cc}-aggregated.zone"
	// GeoFetchTimeout 单次拉取超时（D-26）。
	GeoFetchTimeout = 20 * time.Second
	// GeoMaxBytes 单次拉取大小上限 2 MiB。
	GeoMaxBytes = 2 << 20
	// GeoMaxEntries 单次拉取条目上限 10 万条。
	GeoMaxEntries = 100000
)

// GeoCidrSource 国家 CIDR 列表拉取契约（注入面）。
type GeoCidrSource interface {
	Fetch(ctx context.Context, countryCode string) ([]string, error)
}

// HTTPGeoCidrSource 生产实现（HTTPS + 20s 超时 + 大小/条数上限 + CIDR 校验）。
type HTTPGeoCidrSource struct {
	BaseURL string
	Client  *http.Client
}

// Fetch 拉取并校验指定国家的 CIDR 列表（FW_018 语义的校验失败均返回 error）。
func (s *HTTPGeoCidrSource) Fetch(ctx context.Context, countryCode string) ([]string, error) {
	base := s.BaseURL
	if base == "" {
		base = DefaultGeoIPBaseURL
	}
	cc := strings.ToLower(strings.TrimSpace(countryCode))
	u := strings.ReplaceAll(base, "{cc}", cc)
	u = strings.ReplaceAll(u, "{CC}", strings.ToUpper(cc))
	if !strings.HasPrefix(u, "https://") {
		return nil, fmt.Errorf("geoip source URL must use https")
	}
	cctx, cancel := context.WithTimeout(ctx, GeoFetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	client := s.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", u, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %s: HTTP %d", u, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, GeoMaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	if len(body) > GeoMaxBytes {
		return nil, fmt.Errorf("country address list exceeds 2 MiB limit")
	}
	return validateGeoCIDRs(string(body))
}

// validateGeoCIDRs 校验 CIDR 列表文本（逐行须合法 IPv4/IPv6 CIDR；≤10 万条；
// 至少一条有效；去重保序）。
func validateGeoCIDRs(text string) ([]string, error) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if len(lines) > GeoMaxEntries {
		return nil, fmt.Errorf("country address list exceeds %d entries", GeoMaxEntries)
	}
	seen := make(map[string]bool, len(lines))
	out := make([]string, 0, len(lines))
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if _, _, err := net.ParseCIDR(line); err != nil {
			return nil, fmt.Errorf("invalid CIDR line: %q", line)
		}
		if seen[line] {
			continue
		}
		seen[line] = true
		if len(out) >= GeoMaxEntries {
			return nil, fmt.Errorf("country address list exceeds %d entries", GeoMaxEntries)
		}
		out = append(out, line)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("country address list contains no valid CIDR entries")
	}
	return out, nil
}

// geoCachePath 缓存文件路径（面板数据目录 firewall-geo/{cc}.zone）。
func (s *Service) geoCachePath(cc string) string {
	dir := s.dataDir
	if dir == "" {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "firewall-geo", strings.ToLower(cc)+".zone")
}

// writeGeoCache 原子写缓存（临时文件 + rename，0600）。
func (s *Service) writeGeoCache(cc string, cidrs []string) error {
	path := s.geoCachePath(cc)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("mkdir geo cache: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".geo-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp cache file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod temp cache: %w", err)
	}
	if _, err := io.WriteString(tmp, strings.Join(cidrs, "\n")+"\n"); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp cache: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp cache: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("rename geo cache: %w", err)
	}
	cleanup = false
	return nil
}

// readGeoCache 读取缓存的 CIDR 列表（不存在/不可解析返回 ok=false）。
func (s *Service) readGeoCache(cc string) ([]string, bool) {
	b, err := os.ReadFile(s.geoCachePath(cc))
	if err != nil {
		return nil, false
	}
	cidrs, err := validateGeoCIDRs(string(b))
	if err != nil {
		return nil, false
	}
	return cidrs, true
}

// geoCidrsCoverIP 国家 CIDR 列表是否包含目标 IP。
func geoCidrsCoverIP(cidrs []string, ipText string) bool {
	ip := net.ParseIP(strings.TrimSpace(ipText))
	if ip == nil {
		return true // 不可解析→从严
	}
	for _, c := range cidrs {
		if _, ipnet, err := net.ParseCIDR(c); err == nil && ipnet.Contains(ip) {
			return true
		}
	}
	return false
}

// splitGeoFamilies 拆分 IPv4/IPv6 段（保持原顺序）。
func splitGeoFamilies(cidrs []string) (v4, v6 []string) {
	for _, c := range cidrs {
		ip, _, err := net.ParseCIDR(c)
		if err != nil {
			continue
		}
		if ip.To4() != nil {
			v4 = append(v4, c)
		} else {
			v6 = append(v6, c)
		}
	}
	return v4, v6
}

// fetchGeoCidrs 获取国家 CIDR（优先缓存用于只读校验；forceFetch=true 时重新
// 拉取并校验）。失败返回 error（调用方映射 FW_018）。
func (s *Service) fetchGeoCidrs(ctx context.Context, cc string, forceFetch bool) ([]string, error) {
	if !forceFetch {
		if cidrs, ok := s.readGeoCache(cc); ok {
			return cidrs, nil
		}
	}
	if s.geoSource == nil {
		return nil, errors.New("geo CIDR source not configured")
	}
	cidrs, err := s.geoSource.Fetch(ctx, cc)
	if err != nil {
		return nil, err
	}
	// 注入源可能未经 HTTP 校验：统一过一遍格式/条数上限。
	return validateGeoCIDRs(strings.Join(cidrs, "\n"))
}
