package envpack

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/dougong/dougong/backend/internal/i18n"
)

// 包版本白名单（R-08：进入 argv 前收窄，防把用户输入拼进命令）。
var pkgVersionRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.+:~_-]{0,63}$`)

// ValidPkgVersion 报告版本字符串是否可安全作为包管理器版本参数。
func ValidPkgVersion(v string) bool {
	return pkgVersionRe.MatchString(v)
}

// ListVersions 列出仓库中该包的可安装版本（去重保序）。通道不可用如实错误。
// W-04：rpm 系只读命令一律带 --cacheonly（长格式，dnf/yum 通用）——只读本机
// 索引，绝不触发联网刷新元数据（apt-cache 天然只读本机缓存，不受影响）。
func (g *Gateway) ListVersions(ctx context.Context, family, pkgName string) ([]string, error) {
	if family == "" {
		return nil, errors.New("envpack: channel unavailable")
	}
	if pkgName == "" {
		return nil, errors.New("envpack: empty package name")
	}
	switch family {
	case "apt":
		out, err := g.run(ctx, "apt-cache", "madison", pkgName)
		if err != nil {
			return nil, err
		}
		return parseAptMadison(out), nil
	case "dnf", "yum":
		out, err := g.run(ctx, family, "list", "--showduplicates", pkgName, "--cacheonly")
		if err != nil {
			return nil, err
		}
		return parseRpmList(out, pkgName), nil
	}
	return nil, errors.New("envpack: channel unavailable")
}

// InstallAtVersion 安装指定版本（version 空则等同 Install 最新）。
// apt 用 pkg=ver 单参数；rpm 系用 pkg-ver。
func (g *Gateway) InstallAtVersion(ctx context.Context, family, pkgName, version string) (string, error) {
	if version == "" {
		return g.Install(ctx, family, pkgName)
	}
	if !ValidPkgVersion(version) {
		return "", fmt.Errorf("envpack: invalid version %q", version)
	}
	switch family {
	case "apt":
		return g.runEnv(ctx, map[string]string{"DEBIAN_FRONTEND": "noninteractive"},
			"apt-get", "-y",
			"-o", "Dpkg::Options::=--force-confdef",
			"-o", "Dpkg::Options::=--force-confold",
			"install", pkgName+"="+version)
	case "dnf":
		return g.run(ctx, "dnf", "install", "-y", pkgName+"-"+version)
	case "yum":
		return g.run(ctx, "yum", "install", "-y", pkgName+"-"+version)
	}
	return "", errors.New("envpack: channel unavailable")
}

// ---- C5 新版本检测（D-24：只读本机包索引、不刷新索引、不联网）----

// UpgradeVerdict 是单环境的新版本检测结论（D-24：Available=nil=无法判断，
// 不冒充「已是最新」）。
type UpgradeVerdict struct {
	// Latest 可升级到的版本（仅 Available=true 时非空；apt=Candidate，
	// rpm 系=check-update 输出中的可更新版本〔去 epoch〕）。
	Latest string
	// Available true=有新版本 / false=已是最新 / nil=无法判断（未安装、
	// 通道不可用、检测失败或超时）。
	Available *bool
	// Note 可读原因（仅 Available=nil 时非空）。
	Note string
	// CacheStale 元数据可能过期（rpm 系 --cacheonly 命中发现缓存过期提示时
	// 置位；结论仍为 nil，不自动刷新索引——W-04/I-11）。
	CacheStale bool
}

// UpgradeCheck 检测指定包是否有新版本（D-24）。installed 为当前已装版本
// （apt=dpkg 版本；rpm 系=版本-发行号，可含 epoch 前缀）；空=未装，防御性
// 返回「未安装」结论。超时由调用方 ctx 承载（UPGRADE_CHECK_TIMEOUT）。
func (g *Gateway) UpgradeCheck(ctx context.Context, family, pkgName, installed string) (UpgradeVerdict, error) {
	if family == "" {
		return UpgradeVerdict{}, errors.New("envpack: channel unavailable")
	}
	if pkgName == "" {
		return UpgradeVerdict{}, errors.New("envpack: empty package name")
	}
	if installed == "" {
		return UpgradeVerdict{Note: i18n.T(ctx, "未安装", "Not installed")}, nil
	}
	switch family {
	case "apt":
		return g.upgradeCheckApt(ctx, pkgName, installed)
	case "dnf", "yum":
		return g.upgradeCheckRpm(ctx, family, pkgName, installed)
	}
	return UpgradeVerdict{}, errors.New("envpack: channel unavailable")
}

// aptAvailable / false 的便捷构造。
func verdictLatest(latest string) UpgradeVerdict {
	yes := true
	return UpgradeVerdict{Latest: latest, Available: &yes}
}

func verdictUpToDate() UpgradeVerdict {
	no := false
	return UpgradeVerdict{Available: &no}
}

func verdictUnknown(note string) UpgradeVerdict {
	return UpgradeVerdict{Note: note}
}

// upgradeCheckApt apt 系检测：apt-cache policy 取 Installed / Candidate（只读
// 本机缓存，不联网）；candidate 与 installed 不同时经 dpkg 版本比较判先后
// （candidate 不比已装新=已是最新，如实 false）。
func (g *Gateway) upgradeCheckApt(ctx context.Context, pkgName, installed string) (UpgradeVerdict, error) {
	out, err := g.run(ctx, "apt-cache", "policy", pkgName)
	if err != nil {
		return UpgradeVerdict{}, fmt.Errorf("envpack: apt-cache policy: %w", err)
	}
	candidate := aptPolicyValue(out, "Candidate")
	if candidate == "" || candidate == "(none)" {
		return verdictUnknown(i18n.T(ctx,
			"仓库索引中未找到候选版本", "No candidate version found in the repository index")), nil
	}
	if candidate == installed {
		return verdictUpToDate(), nil
	}
	cmp, err := g.compareDeb(ctx, installed, candidate)
	if err != nil {
		return UpgradeVerdict{}, err
	}
	if cmp < 0 {
		return verdictLatest(candidate), nil
	}
	return verdictUpToDate(), nil
}

// aptPolicyValue 从 apt-cache policy 输出取字段值（Installed/Candidate 行）。
func aptPolicyValue(out, key string) string {
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, key+":") {
			return strings.TrimSpace(strings.TrimPrefix(line, key+":"))
		}
	}
	return ""
}

// upgradeCheckRpm rpm 系检测：`dnf|yum check-update <pkg> --cacheonly`（W-04：
// --cacheonly 确保不触发联网刷新元数据）。退出码 0=无更新、100=有更新、
// 其他=检测失败（输出含缓存过期提示时标记 CacheStale，不自动刷新——需 RHEL
// 实机验证）。
func (g *Gateway) upgradeCheckRpm(ctx context.Context, family, pkgName, installed string) (UpgradeVerdict, error) {
	out, err := g.run(ctx, family, "check-update", pkgName, "--cacheonly")
	if err == nil {
		return verdictUpToDate(), nil
	}
	if ee, ok := exitCodeOf(err); ok && ee == 100 {
		latest := parseRpmCheckUpdate(out, pkgName)
		if latest == "" {
			return verdictUnknown(i18n.T(ctx,
				"有更新输出但未能解析版本", "Update output was present but the version could not be parsed")), nil
		}
		return verdictLatest(latest), nil
	}
	if rpmCacheStaleHint(out) {
		v := verdictUnknown(i18n.T(ctx,
			"包索引缓存可能过期，无法判断是否新版本",
			"The package index cache may be stale; cannot determine whether a new version exists"))
		v.CacheStale = true
		return v, nil
	}
	msg := strings.TrimSpace(firstLine(out))
	if msg == "" {
		msg = err.Error()
	}
	return UpgradeVerdict{}, fmt.Errorf("envpack: %s check-update: %s", family, msg)
}

// rpmCacheStaleHint 判断 rpm 系输出是否为缓存过期类提示（--cacheonly 下元数据
// 过期的常见形态；启发式，RHEL 实机验证项）。
func rpmCacheStaleHint(out string) bool {
	low := strings.ToLower(out)
	for _, kw := range []string{"expired", "expire", "cache-only", "cache only", "no cache", "metadata"} {
		if strings.Contains(low, kw) {
			return true
		}
	}
	return false
}

// parseRpmCheckUpdate 解析 check-update 有更新输出（行形如
// `nginx.x86_64    1:1.24.0-1.el9    appstream`），返回去 epoch 的版本-发行号。
func parseRpmCheckUpdate(out, pkgName string) string {
	prefix := pkgName + "."
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		if !strings.HasPrefix(fields[0], prefix) && fields[0] != pkgName {
			continue
		}
		v := fields[1]
		if i := strings.IndexByte(v, ':'); i >= 0 && i+1 < len(v) {
			v = v[i+1:] // 去 epoch
		}
		if v != "" && ValidPkgVersion(v) {
			return v
		}
	}
	return ""
}

// ---- 版本比较（versions[] relation，v1.8 W-10）----

// CompareVersions 按发行版族比较两个版本串：-1（v1 较旧）/ 0（相同）/
// 1（v1 较新）。比较器不可用时如实错误（调用方 relation=null 不虚构）。
//
//   - apt 系：dpkg --compare-versions（Debian 版本比较权威工具；设计文档原写
//     apt-cache compare-versions，该子命令在 apt 3.x 不存在〔WSL Ubuntu apt
//     3.2.1 实测 E: Invalid operation〕——实现取同族 dpkg，见报告偏差登记）。
//   - rpm 系：优先 rpm 内建比较（Lua rpm.vercmp，与 rpm.labelCompare 同一底层
//     rpmvercmp 实现，rpm 4.16+ 可用）；rpmdev-vercmp（rpmdevtools）作回退。
func (g *Gateway) CompareVersions(ctx context.Context, family, v1, v2 string) (int, error) {
	if v1 == v2 {
		return 0, nil
	}
	if !ValidPkgVersion(v1) || !ValidPkgVersion(v2) {
		return 0, fmt.Errorf("envpack: invalid version operand %q %q", v1, v2)
	}
	switch family {
	case "apt":
		return g.compareDeb(ctx, v1, v2)
	case "dnf", "yum":
		return g.compareRpm(ctx, v1, v2)
	}
	return 0, errors.New("envpack: channel unavailable")
}

// compareDeb dpkg 三关系逐一判定（eq → lt → gt；rc 0=关系成立、1=不成立、
// 其余=命令失败如实报错）。
func (g *Gateway) compareDeb(ctx context.Context, v1, v2 string) (int, error) {
	for _, rel := range []struct {
		op  string
		res int
	}{{"eq", 0}, {"lt", -1}, {"gt", 1}} {
		_, err := g.run(ctx, "dpkg", "--compare-versions", v1, rel.op, v2)
		if err == nil {
			return rel.res, nil
		}
		if code, ok := exitCodeOf(err); ok && code == 1 {
			continue // 该关系不成立，试下一个
		}
		return 0, fmt.Errorf("envpack: dpkg --compare-versions: %w", err)
	}
	return 0, errors.New("envpack: version relation undetermined")
}

// compareRpm rpm 系比较：优先 rpm Lua rpm.vercmp（输出恰为 -1/0/1）；rpm 缺席
// 或调用失败时回退 rpmdev-vercmp（退出码 0=相同 / 11=前者新 / 12=前者旧）。
// 版本串已过 ValidPkgVersion 白名单（不含引号等元字符），Lua 表达式拼接安全。
func (g *Gateway) compareRpm(ctx context.Context, v1, v2 string) (int, error) {
	out, err := g.run(ctx, "rpm", "--eval",
		"%{lua:print(rpm.vercmp('"+v1+"','"+v2+"'))}")
	if err == nil {
		switch strings.TrimSpace(out) {
		case "-1":
			return -1, nil
		case "0":
			return 0, nil
		case "1":
			return 1, nil
		}
		return 0, fmt.Errorf("envpack: rpm vercmp unexpected output %q", out)
	}
	// rpmdev-vercmp 回退。
	if _, lpErr := g.lookPath("rpmdev-vercmp"); lpErr != nil {
		return 0, fmt.Errorf("envpack: rpm vercmp unavailable (%v; rpmdev-vercmp: %v)", err, lpErr)
	}
	_, verr := g.run(ctx, "rpmdev-vercmp", v1, v2)
	if verr == nil {
		return 0, nil
	}
	if code, ok := exitCodeOf(verr); ok {
		switch code {
		case 11:
			return 1, nil
		case 12:
			return -1, nil
		}
	}
	return 0, fmt.Errorf("envpack: rpmdev-vercmp: %w", verr)
}

func parseAptMadison(out string) []string {
	seen := map[string]struct{}{}
	var vers []string
	for _, line := range strings.Split(out, "\n") {
		parts := strings.Split(line, "|")
		if len(parts) < 2 {
			continue
		}
		v := strings.TrimSpace(parts[1])
		if v == "" || !ValidPkgVersion(v) {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		vers = append(vers, v)
	}
	return vers
}

func parseRpmList(out, pkgName string) []string {
	seen := map[string]struct{}{}
	var vers []string
	prefix := pkgName + "."
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		nameArch := fields[0]
		if !strings.HasPrefix(nameArch, prefix) && nameArch != pkgName {
			continue
		}
		v := fields[1]
		if i := strings.IndexByte(v, ':'); i >= 0 && i+1 < len(v) {
			v = v[i+1:] // 去掉 epoch
		}
		if v == "" || !ValidPkgVersion(v) {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		vers = append(vers, v)
	}
	return vers
}

// firstLine 取文本首行（截断到换行前；空文本返回空串）。
func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// exitCodeOf 提取命令退出码（*exec.ExitError 及其包装；测试替身错误实现
// ExitCode() int 同样识别）。非退出码错误 → ok=false。
func exitCodeOf(err error) (int, bool) {
	var coder interface{ ExitCode() int }
	if errors.As(err, &coder) {
		return coder.ExitCode(), true
	}
	return 0, false
}
