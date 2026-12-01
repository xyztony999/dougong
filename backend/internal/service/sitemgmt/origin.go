package sitemgmt

import (
	"context"
	"path/filepath"
	"sort"
	"strings"
)

// 站点来源判定（v0.7 D-24，S-68 领域规则 ⚠️A22）与在管视图（v0.7 D-23/D-26，
// I-14/I-15）：读时推导零存储；非站点配置文件名单与移出管理登记在投影层过滤。

// siteOrigin 是来源判定结果（origin / legacy / siteType）。
type siteOrigin struct {
	Origin   string  // panel | existing（site_origin 枚举）
	Legacy   bool    // 面板创建但文件未带面板标记（旧版建站；仅 origin=panel 时可能为 true）
	SiteType *string // 面板标记内 type= 值（缺省/非法/非面板创建 → null）
}

// resolveOrigin 判定顺序（D-24）：①文件内存在面板标记行（去首尾空白后以
// `# dougong: site` 开头、其后为行尾或空格；整块被注释的停用态同样成立）
// → panel、type= 取标记内值；②否则文件名以 dougong- 开头且不在非站点名单
// → panel、legacy=true（旧版建站）；③否则 existing。任何接口不接受客户端
// 传入的来源（I-13）。
func resolveOrigin(e *SiteEntry) siteOrigin {
	if tl, ok := markerLineOf(e.Tree.Source); ok {
		return siteOrigin{Origin: SiteOriginPanel, SiteType: markerSiteType(tl)}
	}
	base := filepath.Base(e.File)
	if strings.HasPrefix(base, NewSiteFilePrefix) && !isNonSiteConf(e.File) {
		return siteOrigin{Origin: SiteOriginPanel, Legacy: true}
	}
	return siteOrigin{Origin: SiteOriginExisting}
}

// markerLineOf 在文件全文中找面板标记行（任意行；命中返回该行文本）。
func markerLineOf(content string) (string, bool) {
	for _, line := range strings.Split(content, "\n") {
		t := strings.TrimSpace(line)
		if !strings.HasPrefix(t, SiteMarkerPrefix) {
			continue
		}
		if len(t) == len(SiteMarkerPrefix) || t[len(SiteMarkerPrefix)] == ' ' {
			return t, true
		}
	}
	return "", false
}

// markerSiteType 从标记行解析 type= 值（site_type 取值域外 → null）。
func markerSiteType(markerLine string) *string {
	for _, tok := range strings.Fields(markerLine) {
		if !strings.HasPrefix(tok, "type=") {
			continue
		}
		v := strings.TrimPrefix(tok, "type=")
		switch v {
		case SiteTypeStatic, SiteTypePHPFPM, SiteTypeReverseProx:
			return &v
		}
		return nil
	}
	return nil
}

// isNonSiteConf 路径是否为面板自有配置文件（D-23 名单按文件基名匹配）。
func isNonSiteConf(path string) bool {
	base := filepath.Base(path)
	for _, n := range NonSiteConfNames {
		if base == n {
			return true
		}
	}
	return false
}

// serverNamesKey 归一化域名集合键（小写、排序、\x00 连接；与 D-17 列表聚合
// 键同构，D-26 登记表 server_names 列取此键——操作者改域名后视为新站点重新
// 出现）。
func serverNamesKey(names []string) string {
	out := make([]string, 0, len(names))
	for _, n := range names {
		out = append(out, strings.ToLower(n))
	}
	sort.Strings(out)
	return strings.Join(out, "\x00")
}

// ---- 在管视图（D-26 I-15 单一入口）----

// managedEntries 过滤视图：全量 Entries − 非站点配置文件（D-23）− 命中
// site_exclusion 的条目（D-26）。ListSites / SiteDetail / resolveSite /
// importExistingCerts / referencedSites 一律消费本视图；findDuplicateSite
// （D-15 建站防重）消费全量——移出不会使重复建站可行。登记表查询失败时
// 返回错误（视图不可得即如实失败，不静默全量放行）。
func (s *Service) managedEntries(ctx context.Context, scan *ScanResult) ([]SiteEntry, error) {
	rows, err := s.store.Exclusion().List(ctx)
	if err != nil {
		return nil, err
	}
	type key struct {
		file  string
		names string
	}
	excluded := make(map[key]bool, len(rows))
	for _, r := range rows {
		excluded[key{file: r.SourceFile, names: r.ServerNames}] = true
	}
	out := make([]SiteEntry, 0, len(scan.Entries))
	for i := range scan.Entries {
		e := &scan.Entries[i]
		if isNonSiteConf(e.File) {
			continue
		}
		if excluded[key{file: e.File, names: serverNamesKey(e.Block.ServerNames)}] {
			continue
		}
		out = append(out, *e)
	}
	return out, nil
}

// findInManaged 在在管视图内定位 siteId（I-15：命中的 siteId 视为不存在
// → SITE_002；非站点配置文件内的 siteId 同样视同不存在）。
func (s *Service) findInManaged(ctx context.Context, scan *ScanResult, siteID string) (*SiteEntry, error) {
	managed, err := s.managedEntries(ctx, scan)
	if err != nil {
		return nil, err
	}
	for i := range managed {
		if managed[i].SiteID == siteID {
			return &managed[i], nil
		}
	}
	return nil, nil
}

// findInFullView 在全量视图内定位 siteId（仅排除非站点配置文件；不移出管理
// 登记过滤）——unmanage 幂等重复提交专用：登记命中的站点已不在在管视图，
// 但重复移出须幂等成功、同一 exclusionId（api 幂等语义 / PRD FR-33），故其
// 寻址须越过在管过滤。列表/详情/删除/预检的寻址仍走 findInManaged（I-15：
// 被移出管理的站点视同不存在 → SITE_002）。
func (s *Service) findInFullView(scan *ScanResult, siteID string) *SiteEntry {
	e := scan.Find(siteID)
	if e == nil || isNonSiteConf(e.File) {
		return nil
	}
	return e
}
