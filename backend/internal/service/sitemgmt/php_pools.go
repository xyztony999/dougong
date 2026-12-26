package sitemgmt

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/user"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/nginxx"
	"github.com/dougong/dougong/backend/internal/adapter/phpfpm"
	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// v3.5 PHP-FPM pool 管理（D-28）、站点 PHP 版本切换（D-29）与读时推导。
// 配置文件即事实源（零台账、零 DDL）；pool 写入经 poolPipeline（快照 → 原子写
// → php-fpm{X.Y} -t → 失败恢复 → RestartUnit）。

func systemUserExists(name string) bool {
	if name == "" {
		return false
	}
	_, err := user.Lookup(name)
	return err == nil
}

func systemGroupExists(name string) bool {
	if name == "" {
		return false
	}
	_, err := user.LookupGroup(name)
	return err == nil
}

func optArg(vals []string) string {
	if len(vals) == 0 {
		return ""
	}
	return strings.TrimSpace(vals[0])
}

func ptrStringOrNil(s string) *string {
	if s == "" {
		return nil
	}
	v := s
	return &v
}

func stringOrNilAny(p *string) any {
	if p == nil {
		return nil
	}
	return *p
}

// ---- 读时推导（D-29 ①）----

// phpBlockDerivation 是单个 server 块 fastcgi_pass 推导结论。
type phpBlockDerivation struct {
	HasPHP       bool
	Version      *string
	Pool         *string
	Custom       bool
	PoolMissing  bool
	Inconsistent bool
}

func normalizeSocket(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "unix:")
	return s
}

// deriveSingleFastCGI 单条 fastcgi_pass 推导：精确匹配 pool listen → 命中
// (phpVersion, pool)；否则按 FASTCGI_SOCKET_PATTERN 形态推导（poolMissing）；
// 否则自定义（版本/pool 为 null、Custom=true）。
func deriveSingleFastCGI(raw string, pools []phpfpm.PoolDetail) (version *string, pool *string, custom, poolMissing bool) {
	sock := normalizeSocket(raw)
	if sock == "" {
		return nil, nil, false, false
	}
	for i := range pools {
		if pools[i].Socket == "" {
			continue
		}
		if normalizeSocket(pools[i].Socket) == sock {
			return ptrStringOrNil(pools[i].PhpVersion), ptrStringOrNil(pools[i].Name), false, false
		}
	}
	if m := FastCGISocketPattern.FindStringSubmatch(sock); m != nil {
		ver := m[1]
		poolName := m[3]
		if poolName == "" {
			poolName = "www"
		}
		return &ver, &poolName, false, true
	}
	return nil, nil, true, false
}

// deriveBlockPHP 对 server 块内全部 PHP 处理 location 的 fastcgi_pass 推导：
// 全部一致 → 该结论；不一致 → Inconsistent=true（取首个 PHP 处理块的推导值）；
// 无 fastcgi_pass → HasPHP=false。
func deriveBlockPHP(block *nginxx.ServerBlock, pools []phpfpm.PoolDetail) phpBlockDerivation {
	out := phpBlockDerivation{}
	if block == nil {
		return out
	}
	type tuple struct {
		v, p     string
		custom   bool
		hasValue bool
	}
	var first *tuple
	distinct := map[string]bool{}
	anyCustom := false
	poolMissing := false
	for _, loc := range block.Locations {
		if loc.FastCGIPass == "" {
			continue
		}
		out.HasPHP = true
		v, p, custom, missing := deriveSingleFastCGI(loc.FastCGIPass, pools)
		if missing {
			poolMissing = true
		}
		if custom {
			anyCustom = true
		}
		t := tuple{custom: custom, hasValue: !custom}
		if v != nil {
			t.v = *v
		}
		if p != nil {
			t.p = *p
		}
		key := fmt.Sprintf("%s\x00%s\x00%v", t.v, t.p, t.custom)
		distinct[key] = true
		if first == nil {
			cp := t
			first = &cp
			out.Version, out.Pool = v, p
		}
	}
	if !out.HasPHP || first == nil {
		return out
	}
	out.Custom = anyCustom && len(distinct) == 1
	if anyCustom && len(distinct) > 1 {
		out.Custom = true
	}
	out.PoolMissing = poolMissing
	out.Inconsistent = len(distinct) > 1
	return out
}

// ---- 全量扫描（引用推导与 VersionInUse 共用）----

type poolScanBlock struct {
	SiteID      string
	ServerNames []string
	SourceFile  string
	NonSite     bool
	Sockets     []string // 规范化后的 fastcgi_pass 值（去 unix: 前缀）
	Block       *nginxx.ServerBlock
}

func isNonSiteFileName(name string) bool {
	for _, n := range NonSiteConfNames {
		if n == name {
			return true
		}
	}
	return false
}

// scanAllBlockSockets 全量扫描 nginx 配置（含已移出管理站点与面板自有配置块；
// 不经 managedView 过滤、不写库）。
func (s *Service) scanAllBlockSockets(ctx context.Context) ([]poolScanBlock, error) {
	files, err := s.gw.ScanConfDirs()
	if err != nil {
		return nil, fmt.Errorf("site-mgmt: scan conf dirs: %w", err)
	}
	var out []poolScanBlock
	for _, f := range files {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		tree := nginxx.Parse(f.Content)
		servers := nginxx.ExtractServers(tree)
		nonSite := isNonSiteFileName(f.Name)
		for _, blk := range servers {
			var sockets []string
			for _, loc := range blk.Locations {
				if loc.FastCGIPass == "" {
					continue
				}
				sock := normalizeSocket(loc.FastCGIPass)
				if sock == "" {
					continue
				}
				dup := false
				for _, x := range sockets {
					if x == sock {
						dup = true
						break
					}
				}
				if !dup {
					sockets = append(sockets, sock)
				}
			}
			out = append(out, poolScanBlock{
				SiteID: buildSiteID(f.Path, blk.Index), ServerNames: blk.ServerNames,
				SourceFile: f.Path, NonSite: nonSite, Sockets: sockets, Block: blk,
			})
		}
	}
	return out, nil
}

func poolRefKey(version, name string) string { return version + "\x00" + name }

// poolReferences 计算各 pool 被引用清单（key=version+"\x00"+name）。
func poolReferences(pools []phpfpm.PoolDetail, blocks []poolScanBlock) map[string][]PoolReference {
	type poolSock struct {
		key  string
		sock string
	}
	bySock := map[string][]poolSock{}
	for i := range pools {
		if pools[i].Socket == "" {
			continue
		}
		sock := normalizeSocket(pools[i].Socket)
		bySock[sock] = append(bySock[sock], poolSock{
			key: poolRefKey(pools[i].PhpVersion, pools[i].Name), sock: sock,
		})
	}
	refs := map[string][]PoolReference{}
	seen := map[string]map[string]bool{} // key → siteId 去重
	for _, blk := range blocks {
		for _, sock := range blk.Sockets {
			for _, ps := range bySock[sock] {
				if seen[ps.key] == nil {
					seen[ps.key] = map[string]bool{}
				}
				if seen[ps.key][blk.SiteID] {
					continue
				}
				seen[ps.key][blk.SiteID] = true
				names := blk.ServerNames
				if names == nil {
					names = []string{}
				}
				refs[ps.key] = append(refs[ps.key], PoolReference{
					SiteID: blk.SiteID, ServerNames: append([]string(nil), names...),
					SourceFile: blk.SourceFile, NonSite: blk.NonSite,
				})
			}
		}
	}
	return refs
}

// refNames 引用站点名（主域名；非站点配置块记文件名），去重。
func refNames(refs []PoolReference) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, r := range refs {
		name := ""
		if r.NonSite {
			name = filepath.Base(r.SourceFile)
		} else if len(r.ServerNames) > 0 {
			name = r.ServerNames[0]
		} else {
			name = filepath.Base(r.SourceFile)
		}
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	return out
}

// VersionInUse PHP 版本在用判定（PhpVersionUsageGateway，env-mgmt 卸载守卫
// 消费）：全量扫描 nginx 配置（含已移出管理站点与面板自有配置块）fastcgi_pass
// 推导；inUse ⇔ 任一 server 块推导 phpVersion == 入参；sites=命中站点主域名
// （非站点配置块记其文件名）；扫描失败 → err。
func (s *Service) VersionInUse(ctx context.Context, phpVersion string) (bool, []string, error) {
	pools, err := s.phpfpm.ListPoolsByVersion(ctx)
	if err != nil {
		return false, nil, fmt.Errorf("site-mgmt: list php pools: %w", err)
	}
	blocks, err := s.scanAllBlockSockets(ctx)
	if err != nil {
		return false, nil, err
	}
	seen := map[string]bool{}
	var sites []string
	for _, blk := range blocks {
		// 保守判定：块内任一 fastcgi_pass 推导命中该版本即计入在用（含块内多
		// 版本不一致与 poolMissing 的约定形态）。
		hit := false
		if blk.Block != nil {
			for _, loc := range blk.Block.Locations {
				if loc.FastCGIPass == "" {
					continue
				}
				v, _, _, _ := deriveSingleFastCGI(loc.FastCGIPass, pools)
				if v != nil && *v == phpVersion {
					hit = true
					break
				}
			}
		}
		if !hit {
			continue
		}
		name := ""
		if blk.NonSite {
			name = filepath.Base(blk.SourceFile)
		} else if len(blk.ServerNames) > 0 {
			name = blk.ServerNames[0]
		} else {
			name = filepath.Base(blk.SourceFile)
		}
		if name != "" && !seen[name] {
			seen[name] = true
			sites = append(sites, name)
		}
	}
	if sites == nil {
		sites = []string{}
	}
	return len(sites) > 0, sites, nil
}

// ---- 版本清单读契约 ----

func (s *Service) phpVersionFacts(ctx context.Context) (facts PhpVersionFacts, available bool) {
	if s.phpVersionSrc == nil {
		return PhpVersionFacts{}, false
	}
	f, err := s.phpVersionSrc.InstalledPhpVersions(ctx)
	if err != nil {
		return PhpVersionFacts{}, false
	}
	return f, true
}

func (s *Service) requirePHPVersionInstalled(ctx context.Context, version string) *errcode.Error {
	hint := i18n.T(ctx, "请先到环境管理安装该版本", "Install this version in Environment Management first")
	if s.phpVersionSrc == nil {
		return errcode.ErrPhpVersionUnavailable.WithData(map[string]any{
			"phpVersion": version, "hint": hint, "reason": "version_source_unavailable"})
	}
	facts, err := s.phpVersionSrc.InstalledPhpVersions(ctx)
	if err != nil {
		return errcode.ErrPhpVersionUnavailable.WithData(map[string]any{
			"phpVersion": version, "hint": hint, "reason": "version_source_unavailable"})
	}
	for _, v := range facts.Versions {
		if v == version {
			return nil
		}
	}
	return errcode.ErrPhpVersionUnavailable.WithData(map[string]any{
		"phpVersion": version, "hint": hint})
}

func phpVersionFieldError(field, zh, en string) *errcode.Error {
	return errcode.ErrValidation.WithFields(errcode.Field(field, zh, en))
}

// ---- pool 列表 / 详情 ----

func intPtrFromMap(m map[string]string, key string) *int {
	v, ok := m[key]
	if !ok || strings.TrimSpace(v) == "" {
		return nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return nil
	}
	return &n
}

func poolLimitsOf(d phpfpm.PoolDetail) PoolLimitsDTO {
	lim := func(key string) string {
		if d.Limits == nil {
			return ""
		}
		return d.Limits[key]
	}
	return PoolLimitsDTO{
		UploadMaxFilesize: lim("upload_max_filesize"),
		PostMaxSize:       lim("post_max_size"),
		MemoryLimit:       lim("memory_limit"),
		MaxExecutionTime:  lim("max_execution_time"),
	}
}

func poolDTOOf(d phpfpm.PoolDetail, refs []PoolReference) PhpPoolDTO {
	var version *string
	if d.PhpVersion != "" {
		v := d.PhpVersion
		version = &v
	}
	var idle *string
	if d.PMValues != nil {
		if v, ok := d.PMValues["pm.process_idle_timeout"]; ok && v != "" {
			vv := v
			idle = &vv
		}
	}
	if refs == nil {
		refs = []PoolReference{}
	}
	return PhpPoolDTO{
		Name: d.Name, Socket: d.Socket, PHPVersion: version,
		Managed: d.Managed, File: d.File, User: d.User, Group: d.Group, PM: d.PM,
		PMMaxChildren:        intPtrFromMap(d.PMValues, "pm.max_children"),
		PMStartServers:       intPtrFromMap(d.PMValues, "pm.start_servers"),
		PMMinSpare:           intPtrFromMap(d.PMValues, "pm.min_spare_servers"),
		PMMaxSpare:           intPtrFromMap(d.PMValues, "pm.max_spare_servers"),
		PMMaxRequests:        intPtrFromMap(d.PMValues, "pm.max_requests"),
		PMProcessIdleTimeout: idle,
		Limits:               poolLimitsOf(d),
		Reserved:             d.Reserved,
		References:           refs,
		SiteCount:            len(refs),
	}
}

func sortPools(pools []phpfpm.PoolDetail) {
	sort.SliceStable(pools, func(i, j int) bool {
		a, b := pools[i], pools[j]
		av, bv := a.PhpVersion, b.PhpVersion
		if av != bv {
			if av == "" {
				return false
			}
			if bv == "" {
				return true
			}
			if c := comparePHPVersion(av, bv); c != 0 {
				return c < 0
			}
			return av < bv
		}
		if a.Reserved != b.Reserved {
			return a.Reserved // www 在前
		}
		return a.Name < b.Name
	})
}

func comparePHPVersion(a, b string) int {
	as := strings.Split(a, ".")
	bs := strings.Split(b, ".")
	for i := 0; i < len(as) || i < len(bs); i++ {
		av, bv := 0, 0
		if i < len(as) {
			av, _ = strconv.Atoi(as[i])
		}
		if i < len(bs) {
			bv, _ = strconv.Atoi(bs[i])
		}
		if av < bv {
			return -1
		}
		if av > bv {
			return 1
		}
	}
	return strings.Compare(a, b)
}

// ListPhpPools GET /sites/php-pools/list（v3.5：两角色可看；按版本分组完整投影）。
func (s *Service) ListPhpPools(ctx context.Context, phpVersion ...string) (*PhpPoolsData, error) {
	filter := optArg(phpVersion)
	if filter != "" && !phpVersionFmtPattern.MatchString(filter) {
		return nil, phpVersionFieldError("phpVersion", "phpVersion 格式不合法（形如 8.2）", "Invalid phpVersion format (for example 8.2)")
	}
	pools, err := s.phpfpm.ListPoolsByVersion(ctx)
	if err != nil {
		return nil, fmt.Errorf("site-mgmt: list php pools: %w", err)
	}
	blocks, err := s.scanAllBlockSockets(ctx)
	if err != nil {
		return nil, err
	}
	refs := poolReferences(pools, blocks)
	sortPools(pools)
	data := &PhpPoolsData{
		Pools: []PhpPoolDTO{}, PHPVersions: []PhpVersionBrief{},
		GeneratedAt: formatTS(s.clock()),
	}
	if facts, ok := s.phpVersionFacts(ctx); ok {
		data.VersionSourceAvailable = true
		data.MultiVersionSupported = facts.MultiVersionSupported
		for _, v := range facts.Versions {
			if filter != "" && v != filter {
				continue
			}
			data.PHPVersions = append(data.PHPVersions, PhpVersionBrief{
				Version: v, Default: v == facts.Default,
			})
		}
		if facts.Default != "" {
			d := facts.Default
			data.DefaultPHPVersion = &d
		}
	} else {
		data.VersionSourceAvailable = false
	}
	for _, p := range pools {
		if filter != "" && p.PhpVersion != filter {
			continue
		}
		data.Pools = append(data.Pools, poolDTOOf(p, refs[poolRefKey(p.PhpVersion, p.Name)]))
	}
	return data, nil
}

// findPoolByRef 按 (phpVersion?, pool) 寻址实况 pool；跨多版本同名且未指定
// phpVersion → AUTH_012 field=phpVersion；不存在 → SITE_009。
func (s *Service) findPoolByRef(ctx context.Context, phpVersion, poolName string) (phpfpm.PoolDetail, []phpfpm.PoolDetail, error) {
	poolName = strings.TrimSpace(poolName)
	phpVersion = strings.TrimSpace(phpVersion)
	if poolName == "" {
		return phpfpm.PoolDetail{}, nil, errcode.ErrValidation.WithFields(errcode.Field(
			"pool", "pool 必填", "pool is required"))
	}
	if phpVersion != "" && !phpVersionFmtPattern.MatchString(phpVersion) {
		return phpfpm.PoolDetail{}, nil, phpVersionFieldError("phpVersion",
			"phpVersion 格式不合法（形如 8.2）", "Invalid phpVersion format (for example 8.2)")
	}
	pools, err := s.phpfpm.ListPoolsByVersion(ctx)
	if err != nil {
		return phpfpm.PoolDetail{}, nil, fmt.Errorf("site-mgmt: list php pools: %w", err)
	}
	var matches []phpfpm.PoolDetail
	versions := map[string]bool{}
	for _, p := range pools {
		if p.Name != poolName {
			continue
		}
		if phpVersion != "" && p.PhpVersion != phpVersion {
			continue
		}
		matches = append(matches, p)
		versions[p.PhpVersion] = true
	}
	if len(matches) == 0 {
		return phpfpm.PoolDetail{}, pools, errcode.ErrPoolNotFound.WithData(map[string]any{
			"phpVersion": phpVersion, "pool": poolName})
	}
	if phpVersion == "" && len(versions) > 1 {
		return phpfpm.PoolDetail{}, pools, phpVersionFieldError("phpVersion",
			"pool 名在多个 PHP 版本中存在，请指定 phpVersion",
			"This pool name exists in multiple PHP versions; specify phpVersion")
	}
	return matches[0], pools, nil
}

// PoolDetail GET /sites/php-pools/detail（v3.5；两角色）。
func (s *Service) PoolDetail(ctx context.Context, phpVersion, poolName string) (*PhpPoolDetailData, error) {
	detail, pools, ec := s.findPoolByRef(ctx, phpVersion, poolName)
	if ec != nil {
		return nil, ec
	}
	content, size, rerr := s.phpfpm.ReadPoolFile(ctx, detail.File)
	if rerr != nil {
		return nil, errcode.ErrPoolNotFound.WithData(map[string]any{
			"phpVersion": detail.PhpVersion, "pool": detail.Name})
	}
	data := &PhpPoolDetailData{
		Pool: detail.Name, File: detail.File, Managed: detail.Managed,
		Reserved: detail.Reserved, GeneratedAt: formatTS(s.clock()),
		References: []PoolReference{},
	}
	if detail.PhpVersion != "" {
		v := detail.PhpVersion
		data.PHPVersion = &v
	}
	if size > PoolContentMaxBytes {
		data.TooLarge = true
	} else {
		c := content
		data.Content = &c
	}
	data.Settings = PoolSettingsDTO{
		User: detail.User, Group: detail.Group, PM: detail.PM,
		PMMaxChildren:        intPtrFromMap(detail.PMValues, "pm.max_children"),
		PMStartServers:       intPtrFromMap(detail.PMValues, "pm.start_servers"),
		PMMinSpare:           intPtrFromMap(detail.PMValues, "pm.min_spare_servers"),
		PMMaxSpare:           intPtrFromMap(detail.PMValues, "pm.max_spare_servers"),
		PMMaxRequests:        intPtrFromMap(detail.PMValues, "pm.max_requests"),
		PMProcessIdleTimeout: detail.PMValues["pm.process_idle_timeout"],
		UploadMaxFilesize:    detail.Limits["upload_max_filesize"],
		PostMaxSize:          detail.Limits["post_max_size"],
		MemoryLimit:          detail.Limits["memory_limit"],
		MaxExecutionTime:     detail.Limits["max_execution_time"],
	}
	blocks, berr := s.scanAllBlockSockets(ctx)
	if berr == nil {
		refs := poolReferences(pools, blocks)
		if r := refs[poolRefKey(detail.PhpVersion, detail.Name)]; r != nil {
			data.References = r
		}
	}
	return data, nil
}

// ---- pool 表单校验与内容生成 ----

type poolSettings struct {
	User              string
	Group             string
	PM                string
	PMMaxChildren     *int
	PMStartServers    *int
	PMMinSpare        *int
	PMMaxSpare        *int
	PMMaxRequests     *int
	PMIdleTimeout     string
	UploadMaxFilesize string
	PostMaxSize       string
	MemoryLimit       string
	MaxExecutionTime  string
}

func parseSizeBytes(v string) int64 {
	mult := int64(1)
	num := v
	if n := len(v); n > 0 {
		switch v[n-1] {
		case 'K':
			mult, num = 1<<10, v[:n-1]
		case 'M':
			mult, num = 1<<20, v[:n-1]
		case 'G':
			mult, num = 1<<30, v[:n-1]
		}
	}
	n, err := strconv.ParseInt(num, 10, 64)
	if err != nil {
		return 0
	}
	return n * mult
}

func validatePoolSettings(ctx context.Context, s *Service, req PoolWriteRequest, forCreate bool) (*poolSettings, *errcode.Error) {
	var fields []errcode.FieldError
	userName := strings.TrimSpace(req.User)
	if userName == "" {
		userName = "www-data"
	}
	groupName := strings.TrimSpace(req.Group)
	if groupName == "" {
		groupName = "www-data"
	}
	if s.poolUserExists == nil || !s.poolUserExists(userName) {
		fields = append(fields, errcode.Field("user", "运行用户不存在："+userName,
			"Run user does not exist: "+userName))
	}
	if s.poolGroupExists == nil || !s.poolGroupExists(groupName) {
		fields = append(fields, errcode.Field("group", "运行组不存在："+groupName,
			"Run group does not exist: "+groupName))
	}
	pm := strings.TrimSpace(req.PM)
	if !PoolPMModes[pm] {
		fields = append(fields, errcode.Field("pm", "进程管理模式须为 static|dynamic|ondemand",
			"Process manager must be static|dynamic|ondemand"))
	}
	validateCount := func(field string, v *int) {
		if v == nil {
			return
		}
		if *v < poolPMCountMin || *v > poolPMCountMax {
			fields = append(fields, errcode.Field(field,
				fmt.Sprintf("%s 须为 %d~%d 的整数", field, poolPMCountMin, poolPMCountMax),
				fmt.Sprintf("%s must be an integer between %d and %d", field, poolPMCountMin, poolPMCountMax)))
		}
	}
	st := &poolSettings{User: userName, Group: groupName, PM: pm}
	switch pm {
	case "static":
		if req.PMMaxChildren == nil {
			fields = append(fields, errcode.Field("pm.max_children", "static 模式须提供 pmMaxChildren",
				"pmMaxChildren is required for static mode"))
		} else {
			validateCount("pm.max_children", req.PMMaxChildren)
			st.PMMaxChildren = req.PMMaxChildren
		}
	case "dynamic":
		if req.PMMaxChildren == nil {
			fields = append(fields, errcode.Field("pm.max_children", "dynamic 模式须提供 pmMaxChildren",
				"pmMaxChildren is required for dynamic mode"))
		}
		if req.PMStartServers == nil {
			fields = append(fields, errcode.Field("pm.start_servers", "dynamic 模式须提供 pmStartServers",
				"pmStartServers is required for dynamic mode"))
		}
		if req.PMMinSpare == nil {
			fields = append(fields, errcode.Field("pm.min_spare_servers", "dynamic 模式须提供 pmMinSpare",
				"pmMinSpare is required for dynamic mode"))
		}
		if req.PMMaxSpare == nil {
			fields = append(fields, errcode.Field("pm.max_spare_servers", "dynamic 模式须提供 pmMaxSpare",
				"pmMaxSpare is required for dynamic mode"))
		}
		validateCount("pm.max_children", req.PMMaxChildren)
		validateCount("pm.start_servers", req.PMStartServers)
		validateCount("pm.min_spare_servers", req.PMMinSpare)
		validateCount("pm.max_spare_servers", req.PMMaxSpare)
		if req.PMMaxChildren != nil && req.PMStartServers != nil && req.PMMinSpare != nil && req.PMMaxSpare != nil &&
			*req.PMMaxChildren >= poolPMCountMin && *req.PMMaxChildren <= poolPMCountMax &&
			*req.PMStartServers >= poolPMCountMin && *req.PMStartServers <= poolPMCountMax &&
			*req.PMMinSpare >= poolPMCountMin && *req.PMMinSpare <= poolPMCountMax &&
			*req.PMMaxSpare >= poolPMCountMin && *req.PMMaxSpare <= poolPMCountMax {
			msgZh := "须满足 min_spare_servers ≤ start_servers ≤ max_spare_servers ≤ max_children"
			msgEn := "Must satisfy min_spare_servers <= start_servers <= max_spare_servers <= max_children"
			switch {
			case *req.PMMinSpare > *req.PMStartServers:
				fields = append(fields, errcode.Field("pm.min_spare_servers", msgZh, msgEn))
			case *req.PMStartServers > *req.PMMaxSpare:
				fields = append(fields, errcode.Field("pm.start_servers", msgZh, msgEn))
			case *req.PMMaxSpare > *req.PMMaxChildren:
				fields = append(fields, errcode.Field("pm.max_spare_servers", msgZh, msgEn))
			}
		}
		st.PMMaxChildren, st.PMStartServers = req.PMMaxChildren, req.PMStartServers
		st.PMMinSpare, st.PMMaxSpare = req.PMMinSpare, req.PMMaxSpare
	case "ondemand":
		idle := strings.TrimSpace(string(req.PMProcessIdleTimeout))
		if idle == "" {
			fields = append(fields, errcode.Field("pm.process_idle_timeout",
				"ondemand 模式须提供 pmProcessIdleTimeout（≥1s）",
				"pmProcessIdleTimeout (>=1s) is required for ondemand mode"))
		} else if !validIdleTimeout(idle) {
			fields = append(fields, errcode.Field("pm.process_idle_timeout",
				"pmProcessIdleTimeout 须为 ≥1s 的时长（如 10s）",
				"pmProcessIdleTimeout must be a duration >= 1s (for example 10s)"))
		} else {
			st.PMIdleTimeout = idle
		}
	}
	if req.PMMaxRequests != nil {
		if *req.PMMaxRequests < 0 || *req.PMMaxRequests > poolMaxRequestsMax {
			fields = append(fields, errcode.Field("pm.max_requests",
				fmt.Sprintf("pm.max_requests 须为 0~%d 的整数", poolMaxRequestsMax),
				fmt.Sprintf("pm.max_requests must be an integer between 0 and %d", poolMaxRequestsMax)))
		} else {
			st.PMMaxRequests = req.PMMaxRequests
		}
	}
	// 限额（缺省 64M / 64M / 256M / 30）。
	upload := strings.TrimSpace(string(req.UploadMaxFilesize))
	if upload == "" {
		upload = "64M"
	}
	post := strings.TrimSpace(string(req.PostMaxSize))
	if post == "" {
		post = "64M"
	}
	memory := strings.TrimSpace(string(req.MemoryLimit))
	if memory == "" {
		memory = "256M"
	}
	maxExec := strings.TrimSpace(string(req.MaxExecutionTime))
	if maxExec == "" {
		maxExec = "30"
	}
	if !PoolSizeValuePattern.MatchString(upload) {
		fields = append(fields, errcode.Field("uploadMaxFilesize",
			"upload_max_filesize 须为 <整数>K|M|G", "upload_max_filesize must be <integer>K|M|G"))
	}
	if !PoolSizeValuePattern.MatchString(post) {
		fields = append(fields, errcode.Field("postMaxSize",
			"post_max_size 须为 <整数>K|M|G", "post_max_size must be <integer>K|M|G"))
	}
	if memory != "-1" && !PoolSizeValuePattern.MatchString(memory) {
		fields = append(fields, errcode.Field("memoryLimit",
			"memory_limit 须为 <整数>K|M|G 或 -1", "memory_limit must be <integer>K|M|G or -1"))
	}
	if n, err := strconv.Atoi(maxExec); err != nil || n < 0 || n > poolMaxExecutionTimeMax {
		fields = append(fields, errcode.Field("maxExecutionTime",
			fmt.Sprintf("max_execution_time 须为 0~%d 的整数", poolMaxExecutionTimeMax),
			fmt.Sprintf("max_execution_time must be an integer between 0 and %d", poolMaxExecutionTimeMax)))
	}
	if PoolSizeValuePattern.MatchString(upload) && PoolSizeValuePattern.MatchString(post) &&
		parseSizeBytes(post) < parseSizeBytes(upload) {
		fields = append(fields, errcode.Field("postMaxSize",
			"post_max_size 不能小于 upload_max_filesize",
			"post_max_size must not be smaller than upload_max_filesize"))
	}
	if len(fields) > 0 {
		return nil, errcode.ErrValidation.WithFields(fields...)
	}
	st.UploadMaxFilesize, st.PostMaxSize = upload, post
	st.MemoryLimit, st.MaxExecutionTime = memory, maxExec
	return st, nil
}

func validIdleTimeout(v string) bool {
	m := poolIdleTimeoutPattern.FindStringSubmatch(v)
	if m == nil {
		return false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil || n <= 0 {
		return false
	}
	switch m[2] {
	case "m", "h":
		return true
	default:
		return n >= 1
	}
}

func poolListenPath(phpVersion, name string) string {
	return fmt.Sprintf("/run/php/php%s-fpm-%s.sock", phpVersion, name)
}

func poolManagedValues(phpVersion, name string, st *poolSettings) map[string]string {
	listen := poolListenPath(phpVersion, name)
	m := map[string]string{
		"user":                                 st.User,
		"group":                                st.Group,
		"pm":                                   st.PM,
		"listen":                               listen,
		"listen.owner":                         st.User,
		"listen.group":                         st.Group,
		"listen.mode":                          PoolListenMode,
		"php_admin_value[upload_max_filesize]": st.UploadMaxFilesize,
		"php_admin_value[post_max_size]":       st.PostMaxSize,
		"php_admin_value[memory_limit]":        st.MemoryLimit,
		"php_admin_value[max_execution_time]":  st.MaxExecutionTime,
	}
	switch st.PM {
	case "static":
		if st.PMMaxChildren != nil {
			m["pm.max_children"] = strconv.Itoa(*st.PMMaxChildren)
		}
	case "dynamic":
		if st.PMMaxChildren != nil {
			m["pm.max_children"] = strconv.Itoa(*st.PMMaxChildren)
		}
		if st.PMStartServers != nil {
			m["pm.start_servers"] = strconv.Itoa(*st.PMStartServers)
		}
		if st.PMMinSpare != nil {
			m["pm.min_spare_servers"] = strconv.Itoa(*st.PMMinSpare)
		}
		if st.PMMaxSpare != nil {
			m["pm.max_spare_servers"] = strconv.Itoa(*st.PMMaxSpare)
		}
	case "ondemand":
		if st.PMIdleTimeout != "" {
			m["pm.process_idle_timeout"] = st.PMIdleTimeout
		}
	}
	if st.PMMaxRequests != nil {
		m["pm.max_requests"] = strconv.Itoa(*st.PMMaxRequests)
	}
	return m
}

// renderPoolFile 按固定键序生成面板 pool 文件（D-28 ③⑤）。
func renderPoolFile(phpVersion, name string, st *poolSettings) string {
	vals := poolManagedValues(phpVersion, name, st)
	var b strings.Builder
	fmt.Fprintf(&b, "%s%s\n", PoolMarkerPrefix, phpVersion)
	fmt.Fprintf(&b, "[%s]\n", name)
	for _, key := range poolTemplateKeyOrder {
		if v, ok := vals[key]; ok {
			fmt.Fprintf(&b, "%s = %s\n", key, v)
		}
	}
	return b.String()
}

// parseManagedValuesInSection 读取目标 [name] 段内管理键当前值（编辑差异判定）。
func parseManagedValuesInSection(content, name string) map[string]string {
	out := map[string]string{}
	inSection := false
	for _, raw := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(raw)
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			inSection = strings.TrimSpace(trimmed[1:len(trimmed)-1]) == name
			continue
		}
		if !inSection || trimmed == "" || strings.HasPrefix(trimmed, ";") || strings.HasPrefix(trimmed, "#") {
			continue
		}
		key, val, ok := strings.Cut(trimmed, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if isManagedPoolKey(key) {
			out[key] = strings.TrimSpace(val)
		}
	}
	return out
}

func isManagedPoolKey(key string) bool {
	for _, k := range PoolManagedKeys {
		if k == key {
			return true
		}
	}
	return false
}

// rewritePoolFile 仅替换目标 [name] 段内表单管理的键（已有键原位改值、缺键按
// 模板键序补入、不再适用的管理键移除；其余行原样保留）。返回新内容、变化键
// 列表与是否找到目标段。
func rewritePoolFile(orig, phpVersion, name string, st *poolSettings) (string, []string, bool) {
	desired := poolManagedValues(phpVersion, name, st)
	old := parseManagedValuesInSection(orig, name)
	var changed []string
	for _, key := range PoolManagedKeys {
		nv, hasNew := desired[key]
		ov, hasOld := old[key]
		if hasNew != hasOld || (hasNew && nv != ov) {
			changed = append(changed, key)
		}
	}
	if changed == nil {
		changed = []string{}
	}
	eol := "\n"
	if strings.Contains(orig, "\r\n") {
		eol = "\r\n"
	}
	lines := strings.SplitAfter(orig, "\n")
	// 定位目标段。
	start := -1
	end := len(lines)
	for i, raw := range lines {
		trimmed := strings.TrimSpace(strings.TrimRight(raw, "\r\n"))
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			sec := strings.TrimSpace(trimmed[1 : len(trimmed)-1])
			if start >= 0 {
				end = i
				break
			}
			if sec == name {
				start = i
			}
		}
	}
	if start < 0 {
		return orig, changed, false
	}
	written := map[string]bool{}
	out := make([]string, 0, len(lines)+len(desired)+2)
	insertMissing := func() {
		var missing []string
		for _, key := range poolTemplateKeyOrder {
			if nv, ok := desired[key]; ok && !written[key] {
				written[key] = true
				missing = append(missing, key+" = "+nv)
			}
		}
		if len(missing) == 0 {
			return
		}
		if len(out) > 0 && !strings.HasSuffix(out[len(out)-1], "\n") {
			out[len(out)-1] += eol
		}
		for _, m := range missing {
			out = append(out, m+eol)
		}
	}
	inserted := false
	for i, raw := range lines {
		if i == end && !inserted {
			insertMissing()
			inserted = true
		}
		if i <= start || i >= end {
			out = append(out, raw)
			continue
		}
		line := strings.TrimRight(raw, "\r\n")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, ";") || strings.HasPrefix(trimmed, "#") {
			out = append(out, raw)
			continue
		}
		key, _, ok := strings.Cut(trimmed, "=")
		key = strings.TrimSpace(key)
		if ok && isManagedPoolKey(key) {
			if nv, keep := desired[key]; keep {
				if !written[key] {
					written[key] = true
					indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
					out = append(out, indent+key+" = "+nv+eol)
				}
				continue // 重复同名键移除
			}
			continue // 不再适用的管理键移除
		}
		out = append(out, raw)
	}
	if !inserted {
		insertMissing()
	}
	return strings.Join(out, ""), changed, true
}

// ---- poolPipeline：写前快照 → 原子写 → php-fpm{X.Y} -t → 失败恢复 → RestartUnit ----

type poolPipelineResult struct {
	ServiceRestarted bool
	Warnings         []WarningItem
}

func splitTestErrors(output string) []string {
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		l = strings.TrimSpace(l)
		if l != "" {
			out = append(out, l)
		}
	}
	if len(out) > 50 {
		out = out[len(out)-50:]
	}
	if out == nil {
		out = []string{}
	}
	return out
}

// poolPipeline 执行 pool 文件写入/删除的安全管线（D-28 ⑧）。
// newContent=nil 表示删除。
func (s *Service) poolPipeline(ctx context.Context, phpVersion, name, file string,
	fileExists bool, orig string, newContent *string) (poolPipelineResult, error) {
	// ① 写前快照（存在则完整快照到 pool.backup/{phpVersion}/{pool}.{unixnano}.conf）。
	if fileExists {
		backupDir := filepath.Join(s.poolBackupRoot, phpVersion)
		if err := os.MkdirAll(backupDir, 0o700); err != nil {
			return poolPipelineResult{}, errcode.ErrPhpPoolConfigInvalid.WithData(map[string]any{
				"reason": "backup_failed"})
		}
		backupFile := filepath.Join(backupDir,
			fmt.Sprintf("%s.%d.conf", name, s.clock().UnixNano()))
		if err := os.WriteFile(backupFile, []byte(orig), 0o600); err != nil {
			return poolPipelineResult{}, errcode.ErrPhpPoolConfigInvalid.WithData(map[string]any{
				"reason": "backup_failed"})
		}
		s.prunePoolBackups(backupDir, name)
	}
	// ② 写入 / 删除。
	var werr error
	if newContent == nil {
		werr = s.phpfpm.RemovePoolFile(ctx, file)
	} else {
		werr = s.phpfpm.WritePoolFile(ctx, file, *newContent)
	}
	if werr != nil {
		return poolPipelineResult{}, errcode.ErrPhpPoolConfigInvalid.WithData(map[string]any{
			"reason": "write_failed: " + werr.Error()})
	}
	restore := func() {
		var rerr error
		if newContent == nil || fileExists {
			rerr = s.phpfpm.WritePoolFile(ctx, file, orig)
		} else {
			rerr = s.phpfpm.RemovePoolFile(ctx, file)
		}
		if rerr != nil {
			slog.ErrorContext(ctx, "site-mgmt: pool rollback failed", "file", file, "err", rerr)
		}
	}
	// ③ 检测 php-fpm{X.Y} -t。
	ok, output, terr := s.phpfpm.TestPoolConfig(ctx, phpVersion)
	if terr != nil {
		restore()
		if errors.Is(terr, phpfpm.ErrTestBinaryMissing) {
			return poolPipelineResult{}, errcode.ErrPhpPoolConfigInvalid.WithData(map[string]any{
				"reason": "test_binary_missing"})
		}
		return poolPipelineResult{}, errcode.ErrPhpPoolConfigInvalid.WithData(map[string]any{
			"reason": "test_failed", "errors": splitTestErrors(output + "\n" + terr.Error())})
	}
	if !ok {
		restore()
		newStr := ""
		if newContent != nil {
			newStr = *newContent
		}
		return poolPipelineResult{}, errcode.ErrPhpPoolConfigInvalid.WithData(map[string]any{
			"errors": splitTestErrors(output), "diff": unifiedDiff(orig, newStr)})
	}
	// ④ 重启该版本服务（服务未运行不启动）。
	if res, rerr := s.restartPHPFPMIfRunning(ctx, phpVersion); rerr != nil {
		return poolPipelineResult{}, rerr
	} else {
		return res, nil
	}
}

// restartPHPFPMIfRunning 服务运行中 → RestartUnit；未运行不启动（warnings
// service_not_running）；重启失败 → SITE_024（配置保留）。
func (s *Service) restartPHPFPMIfRunning(ctx context.Context, phpVersion string) (poolPipelineResult, error) {
	unit := "php" + phpVersion + "-fpm.service"
	res := poolPipelineResult{Warnings: []WarningItem{}}
	running := false
	if s.sysd != nil {
		if d, err := s.sysd.GetUnit(ctx, unit); err == nil {
			running = d.LoadState != "not-found" && d.LoadState != "" && d.ActiveState == "active"
		}
	}
	if !running {
		res.Warnings = append(res.Warnings, WarningItem{
			Kind: WarnServiceNotRunning,
			Message: i18n.T(ctx,
				"PHP-FPM 服务当前未运行，配置将在下次启动时生效",
				"The PHP-FPM service is not running; the configuration will take effect on next start"),
		})
		return res, nil
	}
	if s.sysd == nil {
		res.Warnings = append(res.Warnings, WarningItem{
			Kind: WarnServiceNotRunning,
			Message: i18n.T(ctx,
				"PHP-FPM 服务状态不可知，未尝试重启",
				"PHP-FPM service state is unknown; restart was not attempted"),
		})
		return res, nil
	}
	jr, jerr := s.sysd.RestartUnit(ctx, unit)
	if jerr != nil || !jr.Succeeded {
		reason := ""
		if jerr != nil {
			if errors.Is(jerr, sysd.ErrJobTimeout) {
				reason = i18n.T(ctx, "服务重启超时（90 秒内未完成）",
					"Service restart timed out (not completed within 90 seconds)")
			} else {
				reason = jerr.Error()
			}
		} else if jr.Reason != "" {
			reason = jr.Reason
		} else {
			reason = i18n.T(ctx, "systemd 任务未成功完成", "systemd job did not complete successfully")
		}
		return poolPipelineResult{}, errcode.ErrPhpPoolReloadFailed.WithData(map[string]any{
			"unit": unit, "reason": reason})
	}
	res.ServiceRestarted = true
	return res, nil
}

func (s *Service) prunePoolBackups(dir, poolName string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	prefix := poolName + "."
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		n := e.Name()
		if strings.HasPrefix(n, prefix) && strings.HasSuffix(n, ".conf") {
			names = append(names, n)
		}
	}
	if len(names) <= PoolBackupKeep {
		return
	}
	sort.Strings(names)
	for _, n := range names[:len(names)-PoolBackupKeep] {
		if rerr := os.Remove(filepath.Join(dir, n)); rerr != nil {
			slog.WarnContext(context.Background(), "site-mgmt: prune pool backup failed",
				"file", n, "err", rerr)
		}
	}
}

// ---- POST /sites/php-pools/create ----

func (s *Service) PoolCreate(ctx context.Context, actor *authsvc.Identity, req PoolWriteRequest) (*PhpPoolCreatedData, error) {
	phpVersion := strings.TrimSpace(req.PHPVersion)
	if !phpVersionFmtPattern.MatchString(phpVersion) {
		return nil, phpVersionFieldError("phpVersion", "phpVersion 格式不合法（形如 8.2）", "Invalid phpVersion format (for example 8.2)")
	}
	if ec := s.requirePHPVersionInstalled(ctx, phpVersion); ec != nil {
		return nil, ec
	}
	dir, exists := s.phpfpm.PoolDir(phpVersion)
	if !exists {
		return nil, errcode.ErrPhpPoolConfigInvalid.WithData(map[string]any{"reason": "pool_dir_missing"})
	}
	name := strings.TrimSpace(req.Name)
	if !PoolNamePattern.MatchString(name) {
		return nil, errcode.ErrValidation.WithFields(errcode.Field("name",
			"pool 名须为小写字母、数字、下划线和连字符，首字符为字母或数字，长度 1~32",
			"Pool name must use lowercase letters, digits, underscores, and hyphens, start with a letter or digit, and be 1-32 characters long"))
	}
	if PoolReservedNames[name] {
		return nil, errcode.ErrValidation.WithFields(errcode.Field("name",
			"www 是保留名（各版本自带默认 pool）", "www is a reserved name (the default pool shipped with each version)"))
	}
	file := filepath.Join(dir, name+".conf")
	if s.gw.Exists(file) {
		return nil, errcode.ErrValidation.WithFields(errcode.Field("name",
			"同名 pool 文件已存在", "A pool file with the same name already exists"))
	}
	st, ec := validatePoolSettings(ctx, s, req, true)
	if ec != nil {
		return nil, ec
	}
	if err := s.requireNginx(); err != nil {
		return nil, err
	}
	content := renderPoolFile(phpVersion, name, st)
	res, perr := s.poolPipeline(ctx, phpVersion, name, file, false, "", &content)
	if perr != nil {
		return nil, perr
	}
	s.auditAction(ctx, actor, AuditActionPHPPoolCreated, ObjectTypePHPPool,
		phpVersion+":"+name, map[string]any{"phpVersion": phpVersion, "pool": name, "pm": st.PM}, true)
	warnings := res.Warnings
	if warnings == nil {
		warnings = []WarningItem{}
	}
	return &PhpPoolCreatedData{
		PHPVersion: phpVersion, Pool: name, File: file,
		ServiceRestarted: res.ServiceRestarted, Warnings: warnings,
	}, nil
}

// ---- POST /sites/php-pools/update ----

func (s *Service) PoolUpdate(ctx context.Context, actor *authsvc.Identity, req PoolWriteRequest) (*PhpPoolUpdatedData, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = strings.TrimSpace(req.Pool)
	}
	detail, _, ec := s.findPoolByRef(ctx, req.PHPVersion, name)
	if ec != nil {
		return nil, ec
	}
	_ = detail
	phpVersion := detail.PhpVersion
	if !detail.Managed {
		return nil, errcode.ErrPhpPoolNotManaged.WithData(map[string]any{
			"phpVersion": phpVersion, "pool": detail.Name})
	}
	st, vec := validatePoolSettings(ctx, s, req, false)
	if vec != nil {
		return nil, vec
	}
	orig, _, rerr := s.phpfpm.ReadPoolFile(ctx, detail.File)
	if rerr != nil {
		return nil, errcode.ErrPoolNotFound.WithData(map[string]any{
			"phpVersion": phpVersion, "pool": detail.Name})
	}
	newContent, changed, found := rewritePoolFile(orig, phpVersion, detail.Name, st)
	if !found {
		return nil, errcode.ErrPhpPoolConfigInvalid.WithData(map[string]any{
			"reason": "pool_section_missing"})
	}
	if len(changed) == 0 {
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"values", "至少有一项配置发生变化", "At least one setting must change"))
	}
	if err := s.requireNginx(); err != nil {
		return nil, err
	}
	res, perr := s.poolPipeline(ctx, phpVersion, detail.Name, detail.File, true, orig, &newContent)
	if perr != nil {
		return nil, perr
	}
	s.auditAction(ctx, actor, AuditActionPHPPoolUpdated, ObjectTypePHPPool,
		phpVersion+":"+detail.Name,
		map[string]any{"phpVersion": phpVersion, "pool": detail.Name, "changed": changed}, true)
	warnings := res.Warnings
	if warnings == nil {
		warnings = []WarningItem{}
	}
	return &PhpPoolUpdatedData{
		PHPVersion: phpVersion, Pool: detail.Name, File: detail.File,
		Changed: changed, ServiceRestarted: res.ServiceRestarted, Warnings: warnings,
	}, nil
}

// ---- POST /sites/php-pools/delete ----

func (s *Service) PoolDelete(ctx context.Context, actor *authsvc.Identity, phpVersion, poolName string) (*PhpPoolDeletedData, error) {
	detail, pools, ec := s.findPoolByRef(ctx, phpVersion, poolName)
	if ec != nil {
		return nil, ec
	}
	ver := detail.PhpVersion
	if !detail.Managed {
		return nil, errcode.ErrPhpPoolNotManaged.WithData(map[string]any{
			"phpVersion": ver, "pool": detail.Name})
	}
	blocks, berr := s.scanAllBlockSockets(ctx)
	if berr != nil {
		return nil, berr
	}
	refs := poolReferences(pools, blocks)[poolRefKey(ver, detail.Name)]
	if len(refs) > 0 {
		if refs == nil {
			refs = []PoolReference{}
		}
		return nil, errcode.ErrPhpPoolInUse.WithData(map[string]any{
			"sites": refNames(refs), "references": refs})
	}
	if err := s.requireNginx(); err != nil {
		return nil, err
	}
	orig, _, rerr := s.phpfpm.ReadPoolFile(ctx, detail.File)
	if rerr != nil {
		return nil, errcode.ErrPoolNotFound.WithData(map[string]any{
			"phpVersion": ver, "pool": detail.Name})
	}
	res, perr := s.poolPipeline(ctx, ver, detail.Name, detail.File, true, orig, nil)
	if perr != nil {
		return nil, perr
	}
	s.auditAction(ctx, actor, AuditActionPHPPoolDeleted, ObjectTypePHPPool,
		ver+":"+detail.Name, map[string]any{"phpVersion": ver, "pool": detail.Name}, true)
	warnings := res.Warnings
	if warnings == nil {
		warnings = []WarningItem{}
	}
	return &PhpPoolDeletedData{
		PHPVersion: ver, Pool: detail.Name,
		ServiceRestarted: res.ServiceRestarted, Warnings: warnings,
	}, nil
}

// ---- POST /sites/site/php-switch ----

func (s *Service) SitePHPSwitch(ctx context.Context, actor *authsvc.Identity, req PoolRefRequest) (*PHPSwitchData, error) {
	// 校验顺序：I-08 寻址（SITE_001/002）→ nginx 可用（SITE_012）→ 块内存在
	// PHP 处理 location（SITE_026）→ 目标 pool（SITE_009）→ 目标版本已装（SITE_025）。
	first, err := s.resolveSite(ctx, req.SiteID)
	if err != nil {
		return nil, err
	}
	if webServerOf(first) != WebServerNginx {
		return nil, s.capabilityUnsupported(webServerOf(first), "php_fpm")
	}
	if err := s.requireNginx(); err != nil {
		return nil, err
	}
	tgt, entry, err := s.openEdit(ctx, req.SiteID)
	if err != nil {
		return nil, err
	}
	// 收集 server 块内全部 fastcgi_pass（按 location 计数）。
	locations := fastcgiLocations(tgt.block)
	if len(locations) == 0 {
		return nil, errcode.ErrSiteNotPHP.WithData(map[string]any{"siteId": req.SiteID})
	}
	poolName := strings.TrimSpace(req.Pool)
	if poolName == "" {
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"pool", "目标 pool 必填", "Target pool is required"))
	}
	reqVersion := strings.TrimSpace(req.PHPVersion)
	if reqVersion != "" && !phpVersionFmtPattern.MatchString(reqVersion) {
		return nil, phpVersionFieldError("phpVersion", "phpVersion 格式不合法（形如 8.2）", "Invalid phpVersion format (for example 8.2)")
	}
	pools, perr := s.phpfpm.ListPoolsByVersion(ctx)
	if perr != nil {
		return nil, fmt.Errorf("site-mgmt: list php pools: %w", perr)
	}
	// 目标 pool 寻址。
	var matches []phpfpm.PoolDetail
	versions := map[string]bool{}
	for _, p := range pools {
		if p.Name != poolName {
			continue
		}
		if reqVersion != "" && p.PhpVersion != reqVersion {
			continue
		}
		matches = append(matches, p)
		versions[p.PhpVersion] = true
	}
	if len(matches) == 0 {
		return nil, errcode.ErrPoolNotFound.WithData(map[string]any{
			"phpVersion": reqVersion, "pool": poolName})
	}
	if reqVersion == "" && len(versions) > 1 {
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"phpVersion", "pool 名在多个 PHP 版本中存在，请指定 phpVersion",
			"This pool name exists in multiple PHP versions; specify phpVersion"))
	}
	targetPool := matches[0]
	targetVersion := targetPool.PhpVersion
	if targetVersion == "" {
		// 存量布局 pool 无版本段：单版本系统按唯一已装版本归属。
		if s.phpVersionSrc == nil {
			return nil, errcode.ErrPhpVersionUnavailable.WithData(map[string]any{
				"phpVersion": reqVersion, "reason": "version_source_unavailable",
				"hint": i18n.T(ctx, "请先到环境管理安装该版本", "Install this version in Environment Management first")})
		}
		facts, ferr := s.phpVersionSrc.InstalledPhpVersions(ctx)
		if ferr != nil {
			return nil, errcode.ErrPhpVersionUnavailable.WithData(map[string]any{
				"phpVersion": reqVersion, "reason": "version_source_unavailable",
				"hint": i18n.T(ctx, "请先到环境管理安装该版本", "Install this version in Environment Management first")})
		}
		if len(facts.Versions) == 1 {
			targetVersion = facts.Versions[0]
		} else if reqVersion != "" {
			targetVersion = reqVersion
		} else {
			return nil, errcode.ErrPhpVersionUnavailable.WithData(map[string]any{
				"phpVersion": "",
				"hint":       i18n.T(ctx, "请先到环境管理安装该版本", "Install this version in Environment Management first")})
		}
	}
	if ec := s.requirePHPVersionInstalled(ctx, targetVersion); ec != nil {
		return nil, ec
	}
	// 改写该 server 块内全部 fastcgi_pass（保留原 unix: 前缀写法）。
	targetListen := normalizeSocket(targetPool.Socket)
	changedLocations := 0
	firstWritten := ""
	hasWritten := false
	for _, loc := range locations {
		locChanged := false
		for _, node := range fastcgiDirectivesInLocation(loc) {
			origArg := ""
			if len(node.Args) > 0 {
				origArg = node.Args[0]
			}
			newVal := targetListen
			if strings.HasPrefix(origArg, "unix:") {
				newVal = "unix:" + targetListen
			}
			if !hasWritten {
				firstWritten = newVal
				hasWritten = true
			}
			if newVal == origArg {
				continue
			}
			repl := renderDirective("fastcgi_pass", quoteIfNeeded(newVal))
			if aerr := tgt.tree.Apply(node.Start, node.End, repl); aerr != nil {
				return nil, fmt.Errorf("site-mgmt: rewrite fastcgi_pass: %w", aerr)
			}
			locChanged = true
		}
		if locChanged {
			changedLocations++
		}
	}
	// 目标版本服务运行态（未运行带 warning 放行，不自动启动）。
	serviceRunning := s.phpFPMServiceRunning(ctx, targetVersion)
	warnings := []WarningItem{}
	if serviceRunning != nil && !*serviceRunning {
		warnings = append(warnings, WarningItem{
			Kind: WarnServiceNotRunning,
			Message: i18n.T(ctx,
				"目标版本 PHP-FPM 服务当前未运行，切换已保存但站点暂不可用；请到环境管理启动该版本服务",
				"The target PHP-FPM service is not running; the switch was saved but the site is unavailable until you start it in Environment Management"),
		})
	}
	if changedLocations == 0 {
		return &PHPSwitchData{
			SiteID: req.SiteID, PHPVersion: targetVersion, Pool: targetPool.Name,
			FastCGIPass: firstWritten, ChangedLocations: 0,
			ServiceRunning: serviceRunning, Warnings: warnings,
		}, nil
	}
	from := deriveBlockPHP(entry.entry.Block, pools)
	fromMap := map[string]any{"phpVersion": stringOrNilAny(from.Version), "pool": stringOrNilAny(from.Pool)}
	toMap := map[string]any{"phpVersion": targetVersion, "pool": targetPool.Name}
	detail := map[string]any{"siteId": req.SiteID, "from": fromMap, "to": toMap}
	cr, cerr := s.commitEdit(ctx, actor, AuditActionSitePHPSwitched, req.SiteID, tgt, detail)
	if cerr != nil {
		return nil, cerr
	}
	data := &PHPSwitchData{
		SiteID: req.SiteID, PHPVersion: targetVersion, Pool: targetPool.Name,
		FastCGIPass: firstWritten, ChangedLocations: changedLocations,
		ServiceRunning: serviceRunning, Warnings: warnings,
	}
	return data, cr.err()
}

// phpFPMServiceRunning 查询版本服务运行态（GetUnit 失败 → nil 不虚构）。
func (s *Service) phpFPMServiceRunning(ctx context.Context, phpVersion string) *bool {
	if s.sysd == nil {
		return nil
	}
	d, err := s.sysd.GetUnit(ctx, "php"+phpVersion+"-fpm.service")
	if err != nil {
		return nil
	}
	if d.LoadState == "not-found" || d.LoadState == "" {
		r := false
		return &r
	}
	r := d.ActiveState == "active"
	return &r
}

// fastcgiLocations 收集 server 块内全部含 fastcgi_pass 的 location（含嵌套）。
func fastcgiLocations(block *nginxx.Node) []*nginxx.Node {
	var out []*nginxx.Node
	var walk func(n *nginxx.Node)
	walk = func(n *nginxx.Node) {
		for _, ch := range n.Children {
			if ch.Kind != nginxx.KindBlock || !strings.EqualFold(ch.Name, "location") {
				continue
			}
			if len(fastcgiDirectivesInLocation(ch)) > 0 {
				out = append(out, ch)
			}
			walk(ch)
		}
	}
	walk(block)
	return out
}

// fastcgiDirectivesInLocation 取 location 块内全部 fastcgi_pass 指令节点（递归含嵌套）。
func fastcgiDirectivesInLocation(loc *nginxx.Node) []*nginxx.Node {
	var out []*nginxx.Node
	var walk func(n *nginxx.Node)
	walk = func(n *nginxx.Node) {
		for _, ch := range n.Children {
			switch ch.Kind {
			case nginxx.KindDirective:
				if strings.EqualFold(ch.Name, "fastcgi_pass") {
					out = append(out, ch)
				}
			case nginxx.KindBlock:
				walk(ch)
			}
		}
	}
	walk(loc)
	return out
}
