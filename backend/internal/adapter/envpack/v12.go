package envpack

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/i18n"
)

// v1.12 包管理增强（api-env-mgmt.md v1.12 §C，D-37/D-39）：包更新检测（五通道、
// 只读本机索引或用户主动联网例外）、依赖树（深度/节点上限 + 如实降级）、
// 包清单导出行。

const pkgUpdateCheckTimeout = 30 * time.Second

// PkgUpdateItem 单包更新检测结论（upgradeAvailable true/false/null 三态）。
type PkgUpdateItem struct {
	PackageName      string
	Current          string
	Latest           *string
	UpgradeAvailable *bool
	Note             *string
}

// TreeNode 依赖树节点（Depth 根=0）。
type TreeNode struct {
	Name         string
	Version      string
	Depth        int
	Dependencies []TreeNode
}

// PkgRow 导出清单行。
type PkgRow struct {
	Name    string
	Version string
}

func boolPtr(b bool) *bool       { return &b }
func strPtrV12(s string) *string { return &s }

func updateItem(name, current string, latest string, available *bool, note *string) PkgUpdateItem {
	it := PkgUpdateItem{PackageName: name, Current: current, UpgradeAvailable: available, Note: note}
	if latest != "" {
		it.Latest = strPtrV12(latest)
	} else if available != nil && !*available && current != "" {
		it.Latest = strPtrV12(current)
	}
	return it
}

// PackageUpgradeCheck 五通道包更新检测编排（D-37）。
//   - distro：只读本机包索引（apt list --upgradable / dnf·yum check-update
//     --cacheonly），命令失败 → 对应项 null + note（不冒充已是最新）；
//   - pip：pip list --outdated --format=json（命令失败返回错误 → ENV_018）；
//   - npm / pnpm：outdated -g --json（退出码非 0 但 stdout 可解析时容忍）；
//   - bun：逐包经 NpmRegistryVersions 取 latest 比较（单包失败计入 note）；
//   - pecl：pecl list-upgrades（失败返回错误 → ENV_018）。
func (g *Gateway) PackageUpgradeCheck(ctx context.Context, envType, manager, phpVersion string) ([]PkgUpdateItem, error) {
	switch manager {
	case "distro":
		return g.upgradeCheckDistro(ctx)
	case "pip":
		return g.upgradeCheckPip(ctx)
	case "npm":
		return g.upgradeCheckNpmFamily(ctx, "npm")
	case "pnpm":
		return g.upgradeCheckNpmFamily(ctx, "pnpm")
	case "bun":
		return g.upgradeCheckBun(ctx)
	case "pecl":
		return g.upgradeCheckPecl(ctx, phpVersion)
	}
	return nil, fmt.Errorf("envpack: unsupported package manager %q", manager)
}

func (g *Gateway) installedEntriesFor(ctx context.Context, manager string) ([]PkgEntry, string, error) {
	switch manager {
	case "distro":
		ch := g.DetectChannel()
		if !ch.Available {
			return nil, "", errors.New("envpack: channel unavailable")
		}
		entries, err := g.ListInstalledPhpPackages(ctx, ch.Family)
		return entries, ch.Family, err
	case "pip":
		entries, err := g.PipList(ctx)
		return noteEntries(entries, err)
	case "npm":
		entries, err := g.NpmListGlobal(ctx)
		return noteEntries(entries, err)
	case "pnpm":
		entries, err := g.PnpmListGlobal(ctx)
		return noteEntries(entries, err)
	case "bun":
		entries, err := g.BunListGlobal(ctx)
		return noteEntries(entries, err)
	case "pecl":
		entries, err := g.ListPeclPackages(ctx, "")
		return entries, "", err
	}
	return nil, "", fmt.Errorf("envpack: unsupported package manager %q", manager)
}

func noteEntries(entries []PkgEntry, err error) ([]PkgEntry, string, error) {
	var ln *ListNote
	if errors.As(err, &ln) {
		return ln.Entries, ln.Note, nil
	}
	if errors.Is(err, ErrListUnparsed) {
		return nil, "", nil
	}
	return entries, "", err
}

func (g *Gateway) checkCmd(ctx context.Context, env map[string]string, name string, args ...string) (string, error) {
	cctx, cancel := context.WithTimeout(ctx, pkgUpdateCheckTimeout)
	defer cancel()
	return g.runCmd(cctx, env, name, args)
}

func (g *Gateway) upgradeCheckDistro(ctx context.Context) ([]PkgUpdateItem, error) {
	entries, family, err := g.installedEntriesFor(ctx, "distro")
	if err != nil {
		return nil, err
	}
	env := map[string]string{"LC_ALL": "C"}
	out, cmdErr := g.checkCmd(ctx, env, "apt", "list", "--upgradable")
	if family == "dnf" || family == "yum" {
		out, cmdErr = g.checkCmd(ctx, env, family, "check-update", "--cacheonly", "-q")
		if cmdErr != nil {
			if code, ok := exitCodeOf(cmdErr); ok && code == 100 {
				cmdErr = nil // dnf/yum：100=有可用更新
			} else if code, ok := exitCodeOf(cmdErr); ok && code == 0 {
				cmdErr = nil
			}
		}
	}
	if cmdErr != nil {
		note := i18n.T(ctx,
			"基于本机包索引的检测不可用："+firstNonEmptyLine(out, cmdErr.Error()),
			"Local package index check is unavailable: "+firstNonEmptyLine(out, cmdErr.Error()))
		items := make([]PkgUpdateItem, 0, len(entries))
		for _, e := range entries {
			items = append(items, updateItem(e.Name, e.Version, "", nil, &note))
		}
		return items, nil
	}
	avail := map[string]string{}
	if family == "dnf" || family == "yum" {
		avail = parseDnfCheckUpdate(out)
	} else {
		avail = parseAptUpgradable(out)
	}
	items := make([]PkgUpdateItem, 0, len(entries))
	for _, e := range entries {
		if latest, ok := avail[e.Name]; ok && latest != "" {
			items = append(items, updateItem(e.Name, e.Version, latest, boolPtr(true), nil))
		} else {
			items = append(items, updateItem(e.Name, e.Version, e.Version, boolPtr(false), nil))
		}
	}
	return items, nil
}

// parseAptUpgradable 解析 `apt list --upgradable` 输出：
// `pkg/suite newver arch [upgradable from: oldver]`。
func parseAptUpgradable(out string) map[string]string {
	m := map[string]string{}
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "Listing") || strings.HasPrefix(line, "WARNING") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 || !strings.Contains(fields[0], "/") {
			continue
		}
		name := fields[0]
		if i := strings.IndexByte(name, '/'); i >= 0 {
			name = name[:i]
		}
		if i := strings.IndexByte(name, ':'); i >= 0 {
			name = name[:i]
		}
		m[name] = fields[1]
	}
	return m
}

// parseDnfCheckUpdate 解析 dnf/yum check-update 输出（name.arch version repo）。
func parseDnfCheckUpdate(out string) map[string]string {
	m := map[string]string{}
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
		m[name] = fields[1]
	}
	return m
}

func (g *Gateway) upgradeCheckPip(ctx context.Context) ([]PkgUpdateItem, error) {
	entries, _, err := g.installedEntriesFor(ctx, "pip")
	if err != nil {
		return nil, err
	}
	out, cmdErr := g.checkCmd(ctx, nil, "python3", "-m", "pip", "list", "--outdated",
		"--format=json", "--disable-pip-version-check")
	latest, perr := parsePipOutdated(out)
	if cmdErr != nil || perr != nil {
		if cmdErr == nil {
			cmdErr = perr
		}
		return nil, fmt.Errorf("envpack: pip outdated: %w", cmdErr)
	}
	items := make([]PkgUpdateItem, 0, len(entries))
	for _, e := range entries {
		key := canonicalPipName(e.Name)
		if lv, ok := latest[key]; ok && lv != "" {
			items = append(items, updateItem(e.Name, e.Version, lv, boolPtr(true), nil))
		} else {
			items = append(items, updateItem(e.Name, e.Version, e.Version, boolPtr(false), nil))
		}
	}
	return items, nil
}

func canonicalPipName(name string) string {
	return strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(name, "_", "-"), ".", "-"))
}

func parsePipOutdated(out string) (map[string]string, error) {
	i := strings.IndexByte(out, '[')
	if i < 0 {
		return nil, fmt.Errorf("%w: pip outdated", ErrListUnparsed)
	}
	var rows []struct {
		Name          string `json:"name"`
		Version       string `json:"version"`
		LatestVersion string `json:"latest_version"`
	}
	if err := json.NewDecoder(strings.NewReader(out[i:])).Decode(&rows); err != nil {
		return nil, fmt.Errorf("%w: pip outdated: %v", ErrListUnparsed, err)
	}
	m := map[string]string{}
	for _, r := range rows {
		if r.Name == "" {
			continue
		}
		lv := r.LatestVersion
		if lv == "" {
			lv = r.Version
		}
		m[canonicalPipName(r.Name)] = lv
	}
	return m, nil
}

type outdatedEntry struct {
	Current string `json:"current"`
	Latest  string `json:"latest"`
	Wanted  string `json:"wanted"`
	Name    string `json:"name"`
}

func (g *Gateway) upgradeCheckNpmFamily(ctx context.Context, manager string) ([]PkgUpdateItem, error) {
	entries, _, err := g.installedEntriesFor(ctx, manager)
	if err != nil {
		return nil, err
	}
	env := map[string]string(nil)
	if manager == "pnpm" {
		env, err = g.pnpmEnv()
		if err != nil {
			return nil, err
		}
	}
	out, cmdErr := g.checkCmd(ctx, env, manager, "outdated", "-g", "--json")
	updates, perr := parseOutdatedJSON(out)
	if perr != nil {
		if cmdErr != nil {
			return nil, fmt.Errorf("envpack: %s outdated: %w", manager, cmdErr)
		}
		return nil, fmt.Errorf("envpack: %s outdated: %w", manager, perr)
	}
	// 退出码非 0 但 stdout 可解析：容忍（npm/pnpm outdated 有更新时退出码 1）。
	items := make([]PkgUpdateItem, 0, len(entries))
	for _, e := range entries {
		if u, ok := updates[e.Name]; ok {
			lv := u.Latest
			if lv == "" {
				lv = u.Wanted
			}
			if lv != "" && lv != e.Version {
				items = append(items, updateItem(e.Name, e.Version, lv, boolPtr(true), nil))
			} else {
				items = append(items, updateItem(e.Name, e.Version, e.Version, boolPtr(false), nil))
			}
		} else {
			items = append(items, updateItem(e.Name, e.Version, e.Version, boolPtr(false), nil))
		}
	}
	return items, nil
}

func parseOutdatedJSON(out string) (map[string]outdatedEntry, error) {
	if i := strings.IndexByte(out, '{'); i >= 0 {
		var m map[string]outdatedEntry
		if err := json.NewDecoder(strings.NewReader(out[i:])).Decode(&m); err == nil {
			return m, nil
		}
	}
	if i := strings.IndexByte(out, '['); i >= 0 {
		var arr []outdatedEntry
		if err := json.NewDecoder(strings.NewReader(out[i:])).Decode(&arr); err == nil {
			m := map[string]outdatedEntry{}
			for _, e := range arr {
				if e.Name != "" {
					m[e.Name] = e
				}
			}
			return m, nil
		}
	}
	return nil, fmt.Errorf("%w: outdated json", ErrListUnparsed)
}

func (g *Gateway) upgradeCheckBun(ctx context.Context) ([]PkgUpdateItem, error) {
	entries, note, err := g.installedEntriesFor(ctx, "bun")
	if err != nil {
		return nil, err
	}
	items := make([]PkgUpdateItem, 0, len(entries))
	for _, e := range entries {
		cctx, cancel := context.WithTimeout(ctx, pkgUpdateCheckTimeout)
		reg, rerr := g.NpmRegistryVersions(cctx, e.Name)
		cancel()
		if rerr != nil {
			msg := i18n.T(ctx, "查询 npm 源失败："+firstNonEmptyLine("", rerr.Error()),
				"Failed to query npm registry: "+firstNonEmptyLine("", rerr.Error()))
			items = append(items, updateItem(e.Name, e.Version, "", nil, &msg))
			continue
		}
		latest := reg.Latest
		if latest == "" && len(reg.Versions) > 0 {
			latest = reg.Versions[len(reg.Versions)-1]
		}
		if latest == "" {
			msg := i18n.T(ctx, "npm 源未提供最新版本", "The npm registry did not provide a latest version")
			items = append(items, updateItem(e.Name, e.Version, "", nil, &msg))
			continue
		}
		if latest == e.Version {
			items = append(items, updateItem(e.Name, e.Version, e.Version, boolPtr(false), nil))
			continue
		}
		if cmp, ok := CompareSemver(latest, e.Version); ok {
			if cmp > 0 {
				items = append(items, updateItem(e.Name, e.Version, latest, boolPtr(true), nil))
			} else {
				items = append(items, updateItem(e.Name, e.Version, e.Version, boolPtr(false), nil))
			}
			continue
		}
		// 非 semver 形态：无法可靠比较 → null + note。
		msg := i18n.T(ctx, "版本号无法比较（非 semver）", "Version cannot be compared (not semver)")
		items = append(items, updateItem(e.Name, e.Version, latest, nil, &msg))
	}
	_ = note
	return items, nil
}

func (g *Gateway) upgradeCheckPecl(ctx context.Context, phpVersion string) ([]PkgUpdateItem, error) {
	entries, err := g.ListPeclPackages(ctx, phpVersion)
	if err != nil {
		return nil, err
	}
	out, cmdErr := g.checkCmd(ctx, nil, "pecl", "list-upgrades")
	if cmdErr != nil {
		return nil, fmt.Errorf("envpack: pecl list-upgrades: %w", cmdErr)
	}
	up := parsePeclUpgrades(out)
	items := make([]PkgUpdateItem, 0, len(entries))
	for _, e := range entries {
		if u, ok := up[e.Name]; ok && u.Remote != "" {
			items = append(items, updateItem(e.Name, u.LocalOr(e.Version), u.Remote, boolPtr(true), nil))
		} else {
			items = append(items, updateItem(e.Name, e.Version, e.Version, boolPtr(false), nil))
		}
	}
	return items, nil
}

type peclUpgrade struct {
	Local  string
	Remote string
}

func (u peclUpgrade) LocalOr(fallback string) string {
	if u.Local != "" {
		return u.Local
	}
	return fallback
}

func parsePeclUpgrades(out string) map[string]peclUpgrade {
	m := map[string]peclUpgrade{}
	for _, raw := range strings.Split(out, "\n") {
		fields := strings.Fields(strings.TrimSpace(raw))
		if len(fields) < 3 {
			continue
		}
		if strings.EqualFold(fields[0], "Package") || strings.HasPrefix(fields[0], "=") {
			continue
		}
		m[fields[0]] = peclUpgrade{Local: fields[1], Remote: fields[2]}
	}
	return m
}

// ---- 依赖树（D-39）----

type npmDepNode struct {
	Version      string                `json:"version"`
	Dependencies map[string]npmDepNode `json:"dependencies"`
}

// PackageDependencyTree 依赖树构建（D-39；深度 PKG_TREE_MAX_DEPTH / 节点
// PKG_TREE_MAX_NODES，超出置 truncated；不可得渠道返回根节点 + note 降级）。
func (g *Gateway) PackageDependencyTree(ctx context.Context, envType, manager, phpVersion, pkgName string, maxDepth, maxNodes int) (TreeNode, bool, string, error) {
	if maxDepth <= 0 {
		maxDepth = 10
	}
	if maxNodes <= 0 {
		maxNodes = 500
	}
	switch manager {
	case "npm":
		out, err := g.runPkgList(ctx, "npm", "ls", "-g", "--all", "--json")
		if err != nil && !strings.Contains(out, "{") {
			return TreeNode{}, false, "", fmt.Errorf("envpack: npm ls -g --all: %w", err)
		}
		var doc struct {
			Dependencies map[string]npmDepNode `json:"dependencies"`
		}
		if jerr := decodeFirstJSON(out, &doc); jerr != nil {
			return TreeNode{}, false, "", fmt.Errorf("envpack: parse npm ls --all: %w", jerr)
		}
		root, ok := doc.Dependencies[pkgName]
		if !ok {
			return TreeNode{}, false, "", fmt.Errorf("envpack: package %s not found in npm ls output", pkgName)
		}
		count := 1
		truncated := false
		tree := buildNpmTree(pkgName, root, 0, maxDepth, maxNodes, &count, &truncated)
		return tree, truncated, "", nil
	case "pnpm":
		env, err := g.pnpmEnv()
		if err != nil {
			return TreeNode{}, false, "", err
		}
		out, rerr := g.runPkgListEnv(ctx, env, "pnpm", "list", "-g", "--json", "--depth", "Infinity")
		if rerr != nil && !strings.Contains(out, "[") && !strings.Contains(out, "{") {
			return TreeNode{}, false, "", fmt.Errorf("envpack: pnpm list -g: %w", rerr)
		}
		var doc []struct {
			Dependencies map[string]npmDepNode `json:"dependencies"`
		}
		if jerr := decodeFirstJSON(out, &doc); jerr != nil || len(doc) == 0 {
			if jerr == nil {
				jerr = fmt.Errorf("empty pnpm list output")
			}
			return TreeNode{}, false, "", fmt.Errorf("envpack: parse pnpm list: %w", jerr)
		}
		root, ok := doc[0].Dependencies[pkgName]
		if !ok {
			return TreeNode{}, false, "", fmt.Errorf("envpack: package %s not found in pnpm list output", pkgName)
		}
		count := 1
		truncated := false
		tree := buildNpmTree(pkgName, root, 0, maxDepth, maxNodes, &count, &truncated)
		return tree, truncated, "", nil
	case "bun":
		entries, err := g.BunListGlobal(ctx)
		if err != nil {
			if errors.Is(err, ErrListUnparsed) {
				entries = nil
			} else {
				return TreeNode{}, false, "", err
			}
		}
		root := TreeNode{Name: pkgName, Version: findEntryVersion(entries, pkgName), Dependencies: []TreeNode{}}
		return root, false, i18n.T(ctx, "bun 不提供完整依赖树，仅显示直接安装的包",
			"bun does not provide a full dependency tree; only directly installed packages are shown"), nil
	case "pip":
		return g.pipDependencyTree(ctx, pkgName, maxDepth, maxNodes)
	case "distro":
		return g.distroDependencyTree(ctx, pkgName, maxDepth, maxNodes)
	case "pecl":
		entries, err := g.ListPeclPackages(ctx, phpVersion)
		if err != nil {
			return TreeNode{}, false, "", err
		}
		root := TreeNode{Name: pkgName, Version: findEntryVersion(entries, pkgName), Dependencies: []TreeNode{}}
		return root, false, i18n.T(ctx, "PECL 扩展不提供依赖树", "PECL extensions do not provide a dependency tree"), nil
	}
	return TreeNode{}, false, "", fmt.Errorf("envpack: unsupported package manager %q", manager)
}

func (g *Gateway) runPkgListEnv(ctx context.Context, env map[string]string, name string, args ...string) (string, error) {
	cctx, cancel := context.WithTimeout(ctx, pkgListTimeout)
	defer cancel()
	return g.runCmd(cctx, env, name, args)
}

func decodeFirstJSON(out string, v any) error {
	i := strings.IndexAny(out, "[{")
	if i < 0 {
		return fmt.Errorf("no JSON found")
	}
	return json.NewDecoder(strings.NewReader(out[i:])).Decode(v)
}

func buildNpmTree(name string, dep npmDepNode, depth, maxDepth, maxNodes int, count *int, truncated *bool) TreeNode {
	node := TreeNode{Name: name, Version: dep.Version, Depth: depth, Dependencies: []TreeNode{}}
	if depth >= maxDepth {
		if len(dep.Dependencies) > 0 {
			*truncated = true
		}
		return node
	}
	names := make([]string, 0, len(dep.Dependencies))
	for n := range dep.Dependencies {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if *count >= maxNodes {
			*truncated = true
			break
		}
		*count++
		node.Dependencies = append(node.Dependencies, buildNpmTree(n, dep.Dependencies[n], depth+1, maxDepth, maxNodes, count, truncated))
	}
	return node
}

func findEntryVersion(entries []PkgEntry, name string) string {
	for _, e := range entries {
		if e.Name == name {
			return e.Version
		}
	}
	return ""
}

func (g *Gateway) pipDependencyTree(ctx context.Context, pkgName string, maxDepth, maxNodes int) (TreeNode, bool, string, error) {
	installed, err := g.PipList(ctx)
	if err != nil {
		return TreeNode{}, false, "", err
	}
	byCanon := map[string]PkgEntry{}
	for _, e := range installed {
		byCanon[canonicalPipName(e.Name)] = e
	}
	requires := func(name string) ([]string, error) {
		out, err := g.runPkgList(ctx, "python3", "-m", "pip", "show", name)
		if err != nil {
			return nil, fmt.Errorf("envpack: pip show %s: %w", name, err)
		}
		return parsePipRequires(out), nil
	}
	rootReq, err := requires(pkgName)
	if err != nil {
		return TreeNode{}, false, "", err
	}
	count := 1
	truncated := false
	var build func(name, version string, depth int, reqs []string) TreeNode
	build = func(name, version string, depth int, reqs []string) TreeNode {
		node := TreeNode{Name: name, Version: version, Depth: depth, Dependencies: []TreeNode{}}
		if depth >= maxDepth {
			if len(reqs) > 0 {
				truncated = true
			}
			return node
		}
		for _, req := range reqs {
			e, ok := byCanon[canonicalPipName(req)]
			if !ok {
				continue // 以已装清单为界（D-39）
			}
			if count >= maxNodes {
				truncated = true
				break
			}
			count++
			childReqs, rerr := requires(e.Name)
			if rerr != nil {
				continue
			}
			node.Dependencies = append(node.Dependencies, build(e.Name, e.Version, depth+1, childReqs))
		}
		return node
	}
	rootVer := ""
	if e, ok := byCanon[canonicalPipName(pkgName)]; ok {
		rootVer = e.Version
	}
	root := build(pkgName, rootVer, 0, rootReq)
	return root, truncated, "", nil
}

func parsePipRequires(out string) []string {
	for _, line := range strings.Split(out, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "Requires:") {
			continue
		}
		val := strings.TrimSpace(strings.TrimPrefix(trimmed, "Requires:"))
		if val == "" {
			return nil
		}
		var reqs []string
		for _, part := range strings.Split(val, ",") {
			if p := strings.TrimSpace(part); p != "" {
				reqs = append(reqs, p)
			}
		}
		return reqs
	}
	return nil
}

func (g *Gateway) distroDependencyTree(ctx context.Context, pkgName string, maxDepth, maxNodes int) (TreeNode, bool, string, error) {
	ch := g.DetectChannel()
	if !ch.Available {
		return TreeNode{}, false, "", errors.New("envpack: channel unavailable")
	}
	ver, inst, err := g.QueryInstalled(ctx, ch.Family, pkgName)
	if err != nil {
		return TreeNode{}, false, "", err
	}
	if !inst {
		ver = ""
	}
	note := i18n.T(ctx, "仅显示直接依赖一层", "Only direct dependencies (one level) are shown")
	var deps []string
	if ch.Family == "apt" {
		out, rerr := g.runPkgList(ctx, "apt-cache", "depends", pkgName)
		if rerr != nil {
			return TreeNode{}, false, "", fmt.Errorf("envpack: apt-cache depends: %w", rerr)
		}
		deps = parseAptDepends(out)
	} else {
		out, rerr := g.runPkgList(ctx, "rpm", "-qR", pkgName)
		if rerr != nil {
			return TreeNode{}, false, "", fmt.Errorf("envpack: rpm -qR: %w", rerr)
		}
		deps = parseRpmRequires(out)
	}
	root := TreeNode{Name: pkgName, Version: ver, Depth: 0, Dependencies: []TreeNode{}}
	truncated := false
	for _, d := range deps {
		if maxNodes <= 1 {
			truncated = true
			break
		}
		if maxDepth < 1 {
			truncated = true
			break
		}
		if len(root.Dependencies) >= maxNodes-1 {
			truncated = true
			break
		}
		root.Dependencies = append(root.Dependencies, TreeNode{Name: d, Version: "", Depth: 1, Dependencies: []TreeNode{}})
	}
	return root, truncated, note, nil
}

func parseAptDepends(out string) []string {
	seen := map[string]bool{}
	var deps []string
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "|") {
			continue // 备选依赖续行
		}
		var rest string
		for _, prefix := range []string{"Depends:", "PreDepends:"} {
			if strings.HasPrefix(line, prefix) {
				rest = strings.TrimSpace(strings.TrimPrefix(line, prefix))
				break
			}
		}
		if rest == "" || strings.HasPrefix(rest, "<") {
			continue // 虚拟包
		}
		name := strings.Fields(rest)[0]
		if i := strings.IndexByte(name, ':'); i >= 0 {
			name = name[:i]
		}
		if !seen[name] {
			seen[name] = true
			deps = append(deps, name)
		}
	}
	sort.Strings(deps)
	return deps
}

func parseRpmRequires(out string) []string {
	seen := map[string]bool{}
	var deps []string
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "rpmlib(") || strings.HasPrefix(line, "/") {
			continue
		}
		name := strings.Fields(line)[0]
		if i := strings.IndexByte(name, '('); i >= 0 {
			name = name[:i]
		}
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		deps = append(deps, name)
	}
	sort.Strings(deps)
	return deps
}

func firstNonEmptyLine(out, errText string) string {
	for _, src := range []string{errText, out} {
		for _, line := range strings.Split(src, "\n") {
			if l := strings.TrimSpace(line); l != "" {
				return l
			}
		}
	}
	return ""
}

// ExportPackageRows 包清单导出行（D-39；复用清单查询事实源，按包名升序）。
func (g *Gateway) ExportPackageRows(ctx context.Context, envType, manager, phpVersion string) ([]PkgRow, error) {
	entries, _, err := g.installedEntriesFor(ctx, manager)
	if err != nil {
		return nil, err
	}
	_ = envType
	_ = phpVersion
	rows := make([]PkgRow, 0, len(entries))
	for _, e := range entries {
		rows = append(rows, PkgRow{Name: e.Name, Version: e.Version})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
	return rows, nil
}
