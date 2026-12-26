package sitemgmt

import (
	"context"
	"errors"
	"sort"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/nginxx"
	"github.com/dougong/dougong/backend/internal/adapter/phpfpm"
	"github.com/dougong/dougong/backend/internal/errcode"
	storesitemgmt "github.com/dougong/dougong/backend/internal/store/sitemgmt"
)

// SiteProjector（§4.2.1）：扫描条目 → list/detail 投影 + certRef 匹配纳管证书
// （D-11 实时推导：ssl_cert 值 ↔ storage_path/origin_path）。

// certPathIndex 证书路径索引（path → 最优行：not_after 最新者，缺省 id 最大）。
type certPathIndex struct {
	byPath map[string]storesitemgmt.Certificate
}

// buildCertIndex 读全表构建路径索引（同路径多行取有效期最新——重复申请历史
// 的淘汰语义；imported origin_path 与 acme storage_path 同域并入）。
func (s *Service) buildCertIndex(ctx context.Context) *certPathIndex {
	idx := &certPathIndex{byPath: map[string]storesitemgmt.Certificate{}}
	rows, err := s.store.Cert().List(ctx)
	if err != nil {
		return idx // 索引失败 → 全部 certId null（如实降级，不阻断列表）
	}
	for _, r := range rows {
		var path string
		switch r.Source {
		case storesitemgmt.SourceAcme:
			if r.StoragePath == nil {
				continue
			}
			path = *r.StoragePath
		case storesitemgmt.SourceImported:
			if r.OriginPath == nil {
				continue
			}
			path = *r.OriginPath
		default:
			continue
		}
		cur, ok := idx.byPath[path]
		if !ok || betterCert(r, cur) {
			idx.byPath[path] = r
		}
	}
	return idx
}

// betterCert r 是否优于 cur（not_after 更晚者优先；空值次之；平局 id 大者）。
func betterCert(r, cur storesitemgmt.Certificate) bool {
	switch {
	case r.NotAfter == nil && cur.NotAfter != nil:
		return false
	case r.NotAfter != nil && cur.NotAfter == nil:
		return true
	case r.NotAfter != nil && cur.NotAfter != nil:
		if !r.NotAfter.Equal(*cur.NotAfter) {
			return r.NotAfter.After(*cur.NotAfter)
		}
	}
	return r.ID > cur.ID
}

// matchCert 站点 certRef 匹配纳管证书（未纳管引用返回零值 false）。
func (idx *certPathIndex) matchCert(certRef string) (storesitemgmt.Certificate, bool) {
	if certRef == "" {
		return storesitemgmt.Certificate{}, false
	}
	r, ok := idx.byPath[certRef]
	return r, ok
}

// webServerOf 站点后端（空值按 nginx 兼容既有测试构造）。
func webServerOf(e *SiteEntry) string {
	if e == nil || e.WebServer == "" {
		return WebServerNginx
	}
	return e.WebServer
}

// projectBlock 组装聚合条目的块级子项（v2.0 D-17：寻址键 siteId 保留在块级）。
// v3.5：块级 PHP 版本 / pool 读时推导（fastcgi_pass 实况）。
func (s *Service) projectBlock(e *SiteEntry, idx *certPathIndex, pools []phpfpm.PoolDetail) SiteBlock {
	b := SiteBlock{
		SiteID:    e.SiteID,
		Listen:    nonEmpty(e.Block.Listen),
		Enabled:   e.Enabled(),
		WebServer: webServerOf(e),
	}
	if e.Block.SSLCert != "" {
		ref := e.Block.SSLCert
		b.CertRef = &ref
	}
	if row, ok := idx.matchCert(e.Block.SSLCert); ok {
		id := row.ID
		status := s.computeStatus(row, s.clock())
		b.CertID = &id
		b.CertStatus = &status
	}
	if d := deriveBlockPHP(e.Block, pools); d.HasPHP {
		b.PHPVersion, b.PHPPool = d.Version, d.Pool
	}
	return b
}

// certStatusRank 组内最优排序权重（valid > expiring_soon > renew_failed >
// expired > 无；D-17——风险态语义顺序，数值小者优先）。
func certStatusRank(status string, has bool) int {
	if !has {
		return 5
	}
	switch status {
	case storesitemgmt.StatusValid:
		return 0
	case storesitemgmt.StatusExpiringSoon:
		return 1
	case storesitemgmt.StatusRenewFailed:
		return 2
	case storesitemgmt.StatusExpired:
		return 3
	}
	return 4 // pending 等其余
}

// isSSLBlock 块是否携带 ssl 声明（443/ssl 块在证书列推导中优先，D-17）。
func isSSLBlock(e *SiteEntry) bool {
	for _, l := range e.Block.Listen {
		if strings.Contains(l, "ssl") {
			return true
		}
	}
	return false
}

// aggregateGroup v2.0 D-17 聚合投影：同 sourceFile 且 server_name 全集相同
// （排序比较）的块合并为一个 SiteItem（单块条目 blocks 为 1 元素数组）。
// v3.5：条目 phpVersion / phpPool 取组内首个 PHP 处理块的推导值。
func (s *Service) aggregateGroup(entries []*SiteEntry, idx *certPathIndex, pools []phpfpm.PoolDetail) SiteItem {
	item := SiteItem{
		ServerNames: nonEmpty(entries[0].Block.ServerNames),
		SourceFile:  entries[0].File,
		Blocks:      make([]SiteBlock, 0, len(entries)),
		Listen:      []string{},
		WebServer:   webServerOf(entries[0]),
	}
	seenListen := map[string]bool{}
	certRank := certStatusRank("", false)
	var certRef *string
	var certID *int64
	var certStatus *string
	var sslPreferred bool
	phpSet := false
	for _, e := range entries {
		b := s.projectBlock(e, idx, pools)
		if !phpSet {
			if d := deriveBlockPHP(e.Block, pools); d.HasPHP {
				item.PHPVersion, item.PHPPool = d.Version, d.Pool
				phpSet = true
			}
		}
		item.Blocks = append(item.Blocks, b)
		for _, l := range b.Listen {
			if !seenListen[l] {
				seenListen[l] = true
				item.Listen = append(item.Listen, l)
			}
		}
		if e.Enabled() == SiteEnabled {
			item.Enabled = SiteEnabled
		} else if item.Enabled == "" {
			item.Enabled = SiteDisabled
		}
		if item.Root == "" {
			item.Root = e.Block.Root
		}
		if item.Proxy == nil {
			if p := e.Block.Proxy(); p != nil {
				item.Proxy = &ProxyDTO{Upstream: p.Upstream, HostHeader: p.HostHeader, Websocket: p.Websocket}
			}
		}
		// 证书列=组内最优：同 rank 时 ssl 块优先。
		ssl := isSSLBlock(e)
		if b.CertStatus != nil {
			r := certStatusRank(*b.CertStatus, true)
			if r < certRank || (r == certRank && ssl && !sslPreferred) {
				certRank = r
				certRef, certID, certStatus = b.CertRef, b.CertID, b.CertStatus
				sslPreferred = ssl
			}
		} else if b.CertRef != nil && certRef == nil {
			certRef = b.CertRef // 未纳管引用兜底呈现（无状态）
		}
	}
	if item.Enabled == "" {
		item.Enabled = SiteDisabled
	}
	item.CertRef, item.CertID, item.CertStatus = certRef, certID, certStatus
	return item
}

// groupEntries 按聚合键分组（保持扫描顺序稳定：组间按首块出现序）。
func groupEntries(entries []SiteEntry) [][]*SiteEntry {
	type key struct {
		file  string
		names string
	}
	order := []key{}
	groups := map[key][]*SiteEntry{}
	for i := range entries {
		names := append([]string(nil), entries[i].Block.ServerNames...)
		sort.Strings(names)
		k := key{file: entries[i].File, names: strings.Join(names, "\x00")}
		if _, ok := groups[k]; !ok {
			order = append(order, k)
		}
		groups[k] = append(groups[k], &entries[i])
	}
	out := make([][]*SiteEntry, 0, len(order))
	for _, k := range order {
		out = append(out, groups[k])
	}
	return out
}

// projectDetail 组装 detail 项（单块寻址：块级字段直装 + locations/rawBlocks；
// v2.0 SiteItem 聚合语义下 detail 保持单块粒度——组级上下文由 list 呈现）。
// v3.5：+phpVersion / phpPool / phpCustom / phpInconsistent（读时推导）。
func (s *Service) projectDetail(e *SiteEntry, idx *certPathIndex, pools []phpfpm.PoolDetail) SiteDetailData {
	b := s.projectBlock(e, idx, pools)
	php := deriveBlockPHP(e.Block, pools)
	d := SiteDetailData{SiteItem: SiteItem{
		ServerNames: nonEmpty(e.Block.ServerNames),
		Listen:      nonEmpty(e.Block.Listen),
		Root:        e.Block.Root,
		Enabled:     e.Enabled(),
		CertRef:     b.CertRef, CertID: b.CertID, CertStatus: b.CertStatus,
		SourceFile: e.File,
		Blocks:     []SiteBlock{b},
		PHPVersion: php.Version, PHPPool: php.Pool,
		WebServer: webServerOf(e),
	}, PHPCustom: php.Custom, PHPInconsistent: php.Inconsistent}
	if p := e.Block.Proxy(); p != nil {
		d.Proxy = &ProxyDTO{Upstream: p.Upstream, HostHeader: p.HostHeader, Websocket: p.Websocket}
	}
	for _, loc := range e.Block.Locations {
		d.Locations = append(d.Locations, LocationDTO{
			Path: loc.Path, ProxyPass: loc.ProxyPass, FastCGIPass: loc.FastCGIPass,
		})
	}
	for _, rb := range e.Block.RawBlocks {
		d.RawBlocks = append(d.RawBlocks, RawBlockDTO{Line: rb.Line, Text: rb.Text})
	}
	if d.Locations == nil {
		d.Locations = []LocationDTO{}
	}
	if d.RawBlocks == nil {
		d.RawBlocks = []RawBlockDTO{}
	}
	return d
}

// nonEmpty 空集转空切片（JSON 呈现为 [] 而非 null）。
func nonEmpty(ss []string) []string {
	if len(ss) == 0 {
		return []string{}
	}
	return ss
}

// ListSites GET /sites/site/list（§4.2.4）：即时扫描 → 在管视图（D-26 I-15）
// → 消重（D-03）→ enabled 筛选 → certRef 匹配。nginx 缺席：空列表 +
// nginxAvailable:false（I-06 空态非错误）；coverage 与 unmanagedItems 照常
// 返回（v0.7 D-22/D-26：恒为对象/空数组）。
func (s *Service) ListSites(ctx context.Context, enabledFilter string) (*SiteListData, error) {
	if enabledFilter != "" && enabledFilter != SiteEnabled && enabledFilter != SiteDisabled {
		return nil, bindFieldError("enabled", "enabled 筛选值非法（enabled|disabled）",
			"Invalid enabled filter (enabled|disabled)")
	}
	data := &SiteListData{
		NginxAvailable: s.gw.Available() == nil,
		Items:          []SiteItem{},
		Duplicates:     []Duplicate{},
		UnmanagedItems: []UnmanagedItem{},
		WebServers:     s.webServers.probeAll(ctx),
		GeneratedAt:    "",
	}
	// v0.7 D-22：检测结论不依赖 nginx 二进制（nginxAvailable=false 亦计算）。
	report := s.includeReport()
	cov, err := s.coverageData(ctx, report)
	if err != nil {
		return nil, err
	}
	data.Coverage = *cov
	// 已移出清单随列表返回（D-26；两角色可看）。
	if data.UnmanagedItems, err = s.unmanagedItems(ctx); err != nil {
		return nil, err
	}
	scan, err := s.scanSites(ctx)
	if err != nil {
		return nil, err
	}
	managed, err := s.managedView(ctx, scan)
	if err != nil {
		return nil, err
	}
	if !data.NginxAvailable {
		// v3.6：nginx 不可用时 nginx 条目不投影，Apache/Caddy 可用后端照常列出。
		filtered := make([]SiteEntry, 0, len(managed))
		for i := range managed {
			if webServerOf(&managed[i]) != WebServerNginx {
				filtered = append(filtered, managed[i])
			}
		}
		managed = filtered
	}
	kept, dups := s.dedupe(managed)
	idx := s.buildCertIndex(ctx)
	pools, _ := s.phpfpm.ListPoolsByVersion(ctx)
	for _, grp := range groupEntries(kept) {
		item := s.aggregateGroup(grp, idx, pools)
		s.attachOrigin(&item, grp, report)
		if enabledFilter != "" && item.Enabled != enabledFilter {
			continue
		}
		data.Items = append(data.Items, item)
	}
	data.Duplicates = dups
	if data.Duplicates == nil {
		data.Duplicates = []Duplicate{}
	}
	data.GeneratedAt = formatTS(scan.GeneratedAt)
	return data, nil
}

// attachOrigin 组装条目来源维度（v0.7 D-22/D-24 读时推导：origin/legacy/
// siteType + loaded——文件 ∈ include 链，unknown 结论时 null 不虚构；v3.6
// 非 nginx 后端片段恒 loaded=true）。
func (s *Service) attachOrigin(item *SiteItem, grp []*SiteEntry, report *nginxx.IncludeReport) {
	o := resolveOrigin(grp[0])
	item.Origin = o.Origin
	item.Legacy = o.Legacy
	item.SiteType = o.SiteType
	if webServerOf(grp[0]) != WebServerNginx {
		v := true
		item.Loaded = &v
		return
	}
	item.Loaded = loadedPtr(report, grp[0].File)
}

// coverageData 组装 list 顶层检测结论（D-22；writableDir=新建站点将写入的
// 目录〔无则 null〕，fallback=true 表示未能按加载结论择定）。
func (s *Service) coverageData(ctx context.Context, report *nginxx.IncludeReport) (*CoverageData, error) {
	cov := &CoverageData{
		Status:          report.Status,
		MainConf:        report.MainConf,
		Reason:          coverageReason(ctx, report),
		Dirs:            []CoverageDir{},
		OtherLoadedDirs: nginxx.OtherLoadedDirs(report, s.gw.PriorityDirs()),
	}
	if cov.OtherLoadedDirs == nil {
		cov.OtherLoadedDirs = []string{}
	}
	for _, d := range s.coverageDirs(report) {
		cov.Dirs = append(cov.Dirs, CoverageDir{
			Dir: d.Dir, Loaded: d.Loaded, AcceptsNew: d.AcceptsNew,
			Exists: d.Exists, Writable: d.Writable,
		})
	}
	dir, fallback, err := s.ManagedWriteDir(context.Background())
	switch {
	case err == nil:
		v := dir
		cov.WritableDir = &v
		cov.Fallback = fallback
	case isNoWritableLoadedDir(err):
		// SITE_020 语义：结论 ok 且无候选——writableDir=null 由界面提示，
		// list 本身不失败。
	default:
		// 回退探测亦无可用目录（nginx 未装 / 惯例目录整体不可写）：只读列表
		// 如实降级——writableDir=null 交由界面提示，list 不因环境缺项失败
		//（api-site-mgmt.md §4.2.4：nginx 不可用/无可写目录/主配置不可读时
		// list 正常返回；ManagedWriteDir 的错误语义保留给建站等写操作）。
	}
	return cov, nil
}

// isNoWritableLoadedDir 报告错误是否为 SITE_020（结论 ok 且无可写已加载目录）。
func isNoWritableLoadedDir(err error) bool {
	var ec *errcode.Error
	return errors.As(err, &ec) && ec.Symbol() == "SITE_020"
}

// unmanagedItems 已移出清单（D-26；created_at 倒序；server_names 键拆回
// 域名数组呈现）。
func (s *Service) unmanagedItems(ctx context.Context) ([]UnmanagedItem, error) {
	rows, err := s.store.Exclusion().List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]UnmanagedItem, 0, len(rows))
	for _, r := range rows {
		names := []string{}
		if r.ServerNames != "" {
			names = nonEmpty(strings.Split(r.ServerNames, "\x00"))
		}
		out = append(out, UnmanagedItem{
			ID:          r.ID,
			SourceFile:  r.SourceFile,
			ServerNames: names,
			MovedAt:     formatTS(r.CreatedAt),
		})
	}
	return out, nil
}

// SiteDetail GET /sites/site/detail（§4.2.4）：寻址前置链 I-08
// （SITE_001 形态 → SITE_002 实况存在；v0.7 I-14/I-15：非站点配置文件内的
// siteId 与被移出管理的站点视同不存在）。
func (s *Service) SiteDetail(ctx context.Context, siteID string) (*SiteDetailData, error) {
	e, err := s.resolveSite(ctx, siteID)
	if err != nil {
		return nil, err
	}
	idx := s.buildCertIndex(ctx)
	pools, _ := s.phpfpm.ListPoolsByVersion(ctx)
	d := s.projectDetail(e, idx, pools)
	s.attachOrigin(&d.SiteItem, []*SiteEntry{e}, s.includeReport())
	if webServerOf(e) == WebServerNginx {
		d.SecurityHeaders = readSecurityHeadersState(e.Block.Node)
		if blockHasHTTPS(e.Block.Node) {
			d.Tls = readTlsState(e.Block.Node)
		}
	} else {
		// v3.6：非 nginx 站点安全头空态占位、tls 恒 null、phpVersion/phpPool 恒 null。
		d.SecurityHeaders = SecurityHeadersState{Enabled: false, PanelManaged: false, Items: []SecurityHeaderItem{}}
		d.Tls = nil
		d.PHPVersion, d.PHPPool = nil, nil
		d.PHPCustom, d.PHPInconsistent = false, false
	}
	return &d, nil
}

// resolveSite 寻址前置链（I-08）：SITE_001 → 扫描实况 → SITE_002。v0.7：
// 定位限在管视图（D-26 I-15——命中的 siteId 视为不存在）。
func (s *Service) resolveSite(ctx context.Context, siteID string) (*SiteEntry, error) {
	file, index, err := parseSiteID(siteID)
	if err != nil {
		return nil, err
	}
	scan, err := s.scanSites(ctx)
	if err != nil {
		return nil, err
	}
	e, err := s.findInManaged(ctx, scan, buildSiteID(file, index))
	if err != nil {
		return nil, err
	}
	if e == nil {
		return nil, errcode.ErrSiteNotFound
	}
	return e, nil
}

// groupOf 取 siteId 所属聚合组（D-17 同口径：同文件且 serverNames 全集相同
// 的全部块，含停用块；D-25/D-26 删除与移出编排共用）。siteId 不在全量扫描
// 内返回 SITE_002。
func groupOf(scan *ScanResult, siteID string) ([]*SiteEntry, error) {
	target := scan.Find(siteID)
	if target == nil {
		return nil, errcode.ErrSiteNotFound
	}
	key := aggregationKeyOf(target)
	var grp []*SiteEntry
	for i := range scan.Entries {
		if aggregationKeyOf(&scan.Entries[i]) == key {
			grp = append(grp, &scan.Entries[i])
		}
	}
	return grp, nil
}

// aggregationKeyOf 聚合键（file + serverNames 全集；groupEntries 同构）。
func aggregationKeyOf(e *SiteEntry) string {
	names := append([]string(nil), e.Block.ServerNames...)
	sort.Strings(names)
	return e.File + "\x00" + strings.Join(names, "\x00")
}

// sortCertItems 清单排序（not_after 升序临期在前，NULL 排尾；cert/list 用）。
func sortCertItems(items []CertItem) {
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i].NotAfter, items[j].NotAfter
		switch {
		case a == nil && b == nil:
			return items[i].ID < items[j].ID
		case a == nil:
			return false
		case b == nil:
			return true
		}
		return *a < *b
	})
}
