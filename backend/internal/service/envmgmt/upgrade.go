package envmgmt

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/envpack"
	"github.com/dougong/dougong/backend/internal/i18n"
)

// C5 环境新版本检测（api-env-mgmt.md v1.6/v1.8，D-24）：只读、依据本机包
// 索引——不刷新索引、不联网（rpm 系命令一律 --cacheonly，W-04/I-11）；结论
// 三态 upgradeAvailable ∈ {true, false, null}，null ≠ false；服务端缓存
// UPGRADE_CHECK_CACHE_TTL=600s，同键并发合并为一次命令执行；安装/升级/卸载/
// 切换任务进入终态时清除该 envType 的缓存；只提示不升级——不产生任务、不写审计。

// 业务常量（api §3.4 v1.6 C5）。
const (
	// UpgradeCheckCacheTTL 新版本检测结论服务端缓存时长（D-24）。
	UpgradeCheckCacheTTL = 600 * time.Second
	// UpgradeCheckTimeout 单条新版本检测命令超时（超时 → 结论 null）。
	UpgradeCheckTimeout = 30 * time.Second
)

// ---- DTO（api §4.1.4 v1.6/v1.8）----

// UpgradeCheckItem GET /env/env/upgrade-check 单环境结论。
type UpgradeCheckItem struct {
	EnvType          string  `json:"envType"`
	Installed        *bool   `json:"installed"`
	Current          *string `json:"current"`
	Latest           *string `json:"latest"`
	UpgradeAvailable *bool   `json:"upgradeAvailable"`
	Note             *string `json:"note"`
	CheckedAt        *string `json:"checkedAt"`
}

// UpgradeCheckData GET /env/env/upgrade-check 响应（items 覆盖九环境，与
// env/list 同序）。
type UpgradeCheckData struct {
	Items       []UpgradeCheckItem `json:"items"`
	GeneratedAt string             `json:"generatedAt"`
}

// upgradeCache 新版本检测结论进程内缓存（键=envType+"|"+family；面板重启
// 清空；任务终态失效 invalidate）。
type upgradeCache struct {
	mu       sync.Mutex
	entries  map[string]upgradeCacheEntry
	inflight map[string]*upgradeFlight
}

type upgradeCacheEntry struct {
	verdict   envpack.UpgradeVerdict
	checkedAt time.Time
	expiresAt time.Time
}

// upgradeFlight 同键并发合并：首个请求执行命令，其余等待共享同一结论/错误。
type upgradeFlight struct {
	done      chan struct{}
	verdict   envpack.UpgradeVerdict
	checkedAt time.Time
	err       error
}

func newUpgradeCache() *upgradeCache {
	return &upgradeCache{entries: map[string]upgradeCacheEntry{}, inflight: map[string]*upgradeFlight{}}
}

// get 取缓存结论；未命中（或已过期）时经 compute 执行并回填（单飞合并）。
// compute 失败不缓存（下次重试），等待方共享同一失败。
func (c *upgradeCache) get(key string, compute func() (envpack.UpgradeVerdict, error),
	now func() time.Time) (envpack.UpgradeVerdict, time.Time, error) {
	c.mu.Lock()
	if e, ok := c.entries[key]; ok && now().Before(e.expiresAt) {
		c.mu.Unlock()
		return e.verdict, e.checkedAt, nil
	}
	if f, ok := c.inflight[key]; ok {
		c.mu.Unlock()
		<-f.done
		return f.verdict, f.checkedAt, f.err
	}
	f := &upgradeFlight{done: make(chan struct{})}
	c.inflight[key] = f
	c.mu.Unlock()
	f.verdict, f.err = compute()
	f.checkedAt = now()
	c.mu.Lock()
	delete(c.inflight, key)
	if f.err == nil {
		c.entries[key] = upgradeCacheEntry{
			verdict: f.verdict, checkedAt: f.checkedAt,
			expiresAt: f.checkedAt.Add(UpgradeCheckCacheTTL),
		}
	}
	c.mu.Unlock()
	close(f.done)
	return f.verdict, f.checkedAt, f.err
}

// invalidate 清除某环境的检测缓存（任务终态钩子，I-11）。
func (c *upgradeCache) invalidate(envType string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	prefix := envType + "|"
	for k := range c.entries {
		if strings.HasPrefix(k, prefix) {
			delete(c.entries, k)
		}
	}
}

// upgradeCheckFor 对单环境取检测结论（缓存命中直接返回；未装环境不执行检测
// 命令——返回未安装结论且不缓存，装态随时可能变化）。
func (s *Service) upgradeCheckFor(ctx context.Context, e *CatalogEntry, family string) UpgradeCheckItem {
	pkg := ""
	if len(e.PkgByFamily[family]) > 0 {
		pkg = e.PkgByFamily[family][0]
	}
	_, ver, found, probeOK := s.installedPkg(ctx, e, family)
	if !probeOK {
		note := i18n.T(ctx, "探测不可用", "Detection unavailable")
		return UpgradeCheckItem{EnvType: e.Type, Note: &note}
	}
	installed := found
	if !found {
		note := i18n.T(ctx, "未安装", "Not installed")
		return UpgradeCheckItem{EnvType: e.Type, Installed: &installed, Note: &note}
	}
	cur := ver
	key := e.Type + "|" + family
	verdict, checkedAt, err := s.upgCache.get(key, func() (envpack.UpgradeVerdict, error) {
		cctx, cancel := context.WithTimeout(ctx, UpgradeCheckTimeout)
		defer cancel()
		return s.pack.UpgradeCheck(cctx, family, pkg, cur)
	}, s.clock)
	if err != nil {
		note := i18n.T(ctx, "检测失败："+err.Error(), "Detection failed: "+err.Error())
		return UpgradeCheckItem{EnvType: e.Type, Installed: &installed, Current: &cur, Note: &note}
	}
	return upgradeItemOf(e.Type, &installed, &cur, verdict, checkedAt)
}

// upgradeItemOf 结论结构组装（null 字段如实区分「无法判断」与「已是最新」）。
func upgradeItemOf(envType string, installed *bool, current *string,
	verdict envpack.UpgradeVerdict, checkedAt time.Time) UpgradeCheckItem {
	var latest, note *string
	if verdict.Latest != "" {
		v := verdict.Latest
		latest = &v
	}
	if verdict.Note != "" {
		v := verdict.Note
		note = &v
	}
	ts := formatTS(checkedAt)
	return UpgradeCheckItem{
		EnvType: envType, Installed: installed, Current: current,
		Latest: latest, UpgradeAvailable: verdict.Available,
		Note: note, CheckedAt: &ts,
	}
}

// UpgradeCheck GET /env/env/upgrade-check（C5，D-24）：通道不可用 → 全部条目
// 结论 null（note=「包管理器通道不可用」，接口本身 code=0 不报错——查看类不让
// 列表报错）；逐已装环境取检测结论（未装不检测）。
func (s *Service) UpgradeCheck(ctx context.Context) (*UpgradeCheckData, error) {
	ch := s.pack.DetectChannel()
	items := make([]UpgradeCheckItem, 0, len(Catalog))
	for i := range Catalog {
		e := &Catalog[i]
		if !ch.Available {
			note := i18n.T(ctx, "包管理器通道不可用", "Package manager channel is unavailable")
			items = append(items, UpgradeCheckItem{EnvType: e.Type, Note: &note})
			continue
		}
		items = append(items, s.upgradeCheckFor(ctx, e, ch.Family))
	}
	return &UpgradeCheckData{Items: items, GeneratedAt: formatTS(s.clock())}, nil
}

// versionsVerdict 单环境检测结论（GET /env/env/versions 响应扩展，C5 同一检测
// 逻辑、同一缓存）；失败如实 null 结论（latest=nil、avail=nil、note=原因）。
func (s *Service) versionsVerdict(ctx context.Context, envType, family, pkg, current string) (latest *string, avail *bool, note *string) {
	key := envType + "|" + family
	verdict, _, err := s.upgCache.get(key, func() (envpack.UpgradeVerdict, error) {
		cctx, cancel := context.WithTimeout(ctx, UpgradeCheckTimeout)
		defer cancel()
		return s.pack.UpgradeCheck(cctx, family, pkg, current)
	}, s.clock)
	if err != nil {
		v := i18n.T(ctx, "检测失败："+err.Error(), "Detection failed: "+err.Error())
		return nil, nil, &v
	}
	if verdict.Latest != "" {
		v := verdict.Latest
		latest = &v
	}
	if verdict.Note != "" {
		v := verdict.Note
		note = &v
	}
	return latest, verdict.Available, note
}

// relationFor 计算 versions[] 单项相对当前版本的关系（v1.8 W-10）：完全相等
// 直接 same（省一次比较命令）；比较器不可用 → nil（relation=null 不虚构）；
// current 为空恒 nil。
func (s *Service) relationFor(ctx context.Context, family, current, v string) *string {
	if current == "" {
		return nil
	}
	if v == current {
		out := "same"
		return &out
	}
	cctx, cancel := context.WithTimeout(ctx, UpgradeCheckTimeout)
	defer cancel()
	cmp, err := s.pack.CompareVersions(cctx, family, v, current)
	if err != nil {
		return nil
	}
	out := "newer"
	if cmp < 0 {
		out = "older"
	} else if cmp == 0 {
		out = "same"
	}
	return &out
}

// invalidateUpgradeCache 任务终态钩子（worker finishTask 调用；I-11：结论缓存
// 随该环境任务终态失效）。
func (s *Service) invalidateUpgradeCache(envType string) {
	if s.upgCache != nil {
		s.upgCache.invalidate(envType)
	}
}
