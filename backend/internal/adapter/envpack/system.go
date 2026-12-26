package envpack

import (
	"context"
	"fmt"
	"strings"
)

// system.go 实现系统包通道只读查询能力（B.5：api-env-mgmt.md v1.15 §A /
// api-server-security.md §3.6 B.5）：只读本机软件源索引列出可升级包（不联网、
// 不刷新索引），供 env-mgmt SystemPackageGateway OHS 消费。

// UpgradablePackage 是可升级包条目（B.5：安全更新判定所需来源字段由通道返回）。
type UpgradablePackage struct {
	Name             string
	CurrentVersion   string
	CandidateVersion string
	Source           string
	Origin           string
	IsSecurity       bool
	Summary          string
}

// ListUpgradable 只读本机索引列出可升级包（apt：apt list --upgradable；
// dnf/yum：check-update --security --cacheonly -q）。参数数组 R-08、LC_ALL=C；
// 命令失败/输出不可解析返回错误（消费方映射 SEC_037）。
func (g *Gateway) ListUpgradable(ctx context.Context, family string) ([]UpgradablePackage, error) {
	switch family {
	case "apt":
		return g.listUpgradableApt(ctx)
	case "dnf", "yum":
		return g.listUpgradableDnf(ctx, family)
	}
	return nil, fmt.Errorf("envpack: unsupported channel family %q", family)
}

func (g *Gateway) listUpgradableApt(ctx context.Context) ([]UpgradablePackage, error) {
	env := map[string]string{"LC_ALL": "C"}
	out, err := g.checkCmd(ctx, env, "apt", "list", "--upgradable")
	if err != nil {
		return nil, fmt.Errorf("envpack: apt list --upgradable: %w", err)
	}
	return parseAptUpgradableDetailed(out), nil
}

// parseAptUpgradableDetailed 解析 `apt list --upgradable`：
// `pkg/suite candidate arch [upgradable from: current]`。
func parseAptUpgradableDetailed(out string) []UpgradablePackage {
	items := make([]UpgradablePackage, 0)
	seen := make(map[string]bool)
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "Listing") || strings.HasPrefix(line, "WARNING") ||
			strings.HasPrefix(line, "N:") || strings.HasPrefix(line, "E:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 || !strings.Contains(fields[0], "/") {
			continue
		}
		name, suite, _ := strings.Cut(fields[0], "/")
		if i := strings.IndexByte(name, ':'); i >= 0 {
			name = name[:i]
		}
		if name == "" || seen[name] {
			continue
		}
		item := UpgradablePackage{
			Name:             name,
			CandidateVersion: fields[1],
			Source:           suite,
			IsSecurity:       isAptSecuritySource(suite),
		}
		if idx := strings.Index(line, "[upgradable from:"); idx >= 0 {
			rest := line[idx+len("[upgradable from:"):]
			if end := strings.IndexByte(rest, ']'); end >= 0 {
				item.CurrentVersion = strings.TrimSpace(rest[:end])
			}
		}
		seen[name] = true
		items = append(items, item)
	}
	return items
}

// isAptSecuritySource 依据候选来源套件名判定安全源（-security 后缀）。
func isAptSecuritySource(suite string) bool {
	s := strings.ToLower(strings.TrimSpace(suite))
	return strings.HasSuffix(s, "-security") || s == "debian-security" || s == "security"
}

func (g *Gateway) listUpgradableDnf(ctx context.Context, family string) ([]UpgradablePackage, error) {
	env := map[string]string{"LC_ALL": "C"}
	out, err := g.checkCmd(ctx, env, family, "check-update", "--security", "-q", "--cacheonly")
	if err != nil {
		if code, ok := exitCodeOf(err); ok && code == 100 {
			err = nil // dnf/yum：100=有可用更新（数据字段约定）
		} else if code, ok := exitCodeOf(err); ok && code == 0 {
			err = nil
		}
	}
	if err != nil {
		return nil, fmt.Errorf("envpack: %s check-update --security: %w", family, err)
	}
	items := make([]UpgradablePackage, 0)
	seen := make(map[string]bool)
	ch := g.DetectChannel()
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		fields := strings.Fields(line)
		if len(fields) != 3 {
			continue
		}
		if strings.HasSuffix(fields[0], ":") || strings.EqualFold(fields[0], "Obsoleting") ||
			strings.EqualFold(fields[0], "Security:") || strings.HasPrefix(fields[0], "Last") {
			continue
		}
		name := fields[0]
		if i := strings.LastIndexByte(name, '.'); i > 0 {
			name = name[:i]
		}
		if name == "" || seen[name] {
			continue
		}
		item := UpgradablePackage{
			Name:             name,
			CandidateVersion: fields[1],
			Source:           fields[2],
			IsSecurity:       true, // check-update --security 仅返回安全更新
		}
		if ch.Family != "" {
			if v, inst, qerr := g.QueryInstalled(ctx, ch.Family, name); qerr == nil && inst {
				item.CurrentVersion = v
			}
		}
		seen[name] = true
		items = append(items, item)
	}
	return items, nil
}
