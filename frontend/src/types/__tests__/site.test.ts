/**
 * site-mgmt v0.7 增量纯函数测试（api-site-mgmt.md v3.1 / PageSpec admin v1.5）：
 * - 配置加载目录提示五态优先级与 fallback 并句（D-22 / PageSpec 4.1）
 * - 行内加载标记、coverage 摘要与 otherLoadedDirs 提示
 * - 删除强确认解锁归一、根目录开关禁用原因兜底文案、warnings 常驻提示（D-25）
 * - SITE_005 data.unmanaged 收窄与归一（v3.1 W-06；后端并行期缺省 false）
 * - 安全响应头状态与结果文案（D-27）
 * - 新增错误码文案锚点（SITE_015~020）
 * v0.7.0 增量：详情抽屉「当前块」纯函数（D-17 块级切换——currentBlockOf / applyToggleResult）
 */
import { afterEach, describe, expect, it } from 'vitest'
import { resetLang, setLang } from '@/i18n'
import type { SiteEnabled } from '@/types/enums'
import type { SiteBlock, SiteCoverage, SiteDetail, SiteListItem, SiteToggleResult } from '@/types/site'
import {
  CERT_ERROR_TEXT,
  SITE_ERROR_TEXT,
  applyToggleResult,
  coverageAlert,
  coverageSummaryLines,
  currentBlockOf,
  isSiteDuplicateData,
  loadedTag,
  normalizeSiteDuplicateData,
  otherLoadedDirsNotice,
  removeUnlocked,
  rootTrashFallbackText,
  securityHeadersState,
  securityHeadersToast,
  siteDeleteWarningNotice
} from '@/types/site'

const coverage = (over: Partial<SiteCoverage>): SiteCoverage => ({
  status: 'ok',
  mainConf: '/etc/nginx/nginx.conf',
  reason: null,
  writableDir: '/etc/nginx/conf.d',
  fallback: false,
  dirs: [
    { dir: '/etc/nginx/sites-enabled', loaded: true, acceptsNew: true, exists: true, writable: true },
    { dir: '/etc/nginx/conf.d', loaded: true, acceptsNew: true, exists: true, writable: true }
  ],
  otherLoadedDirs: [],
  ...over
})

const item = (over: Partial<Pick<SiteListItem, 'loaded' | 'serverNames'>> = {}) => ({
  loaded: true as boolean | null,
  serverNames: ['a.example.com'],
  ...over
})

describe('配置加载目录提示（D-22 五态，按优先级只渲染首条）', () => {
  it('ok 且全部加载且可写 → 不渲染提示', () => {
    expect(coverageAlert(coverage({}), [item()])).toBeNull()
  })

  it('ok 且存在未加载站点 → warning 优先于无可写目录；文案含数量/前 3 个域名/处理方法', () => {
    const view = coverageAlert(
      coverage({ writableDir: null }),
      [item({ loaded: false, serverNames: ['a.com'] }), item({ loaded: false, serverNames: ['b.com'] })]
    )
    expect(view).not.toBeNull()
    expect(view?.level).toBe('warning')
    expect(view?.text).toContain('2 个站点')
    expect(view?.text).toContain('a.com')
    expect(view?.advice).toContain('/etc/nginx/nginx.conf')
  })

  it('ok 且无可写目录 → error；新建站点禁用前置语义', () => {
    const view = coverageAlert(coverage({ writableDir: null, dirs: [] }), [item()])
    expect(view?.level).toBe('error')
    expect(view?.text).toContain('没有加载任何可用于写入站点配置的目录')
    expect(view?.advice).toContain('include /etc/nginx/conf.d/*.conf;')
  })

  it('partial → warning 且原样呈现服务端 coverage.reason（W-05：自然语言直呈）', () => {
    const view = coverageAlert(
      coverage({ status: 'partial', reason: '两个 include 目标不可读', writableDir: '/etc/nginx/conf.d' }),
      [item()]
    )
    expect(view?.level).toBe('warning')
    expect(view?.text).toContain('两个 include 目标不可读')
    expect(view?.advice).toContain('/etc/nginx/conf.d')
  })

  it('unknown → warning（主配置不可读；不虚构加载情况）', () => {
    const view = coverageAlert(
      coverage({ status: 'unknown', writableDir: null, dirs: [] }),
      [item({ loaded: null })]
    )
    expect(view?.level).toBe('warning')
    expect(view?.text).toContain('无法读取 nginx 主配置（/etc/nginx/nginx.conf）')
  })

  it('fallback=true → 并入手头提示末句（不单独渲染）', () => {
    const view = coverageAlert(
      coverage({ status: 'partial', reason: null, fallback: true, writableDir: '/etc/nginx/vhost.d' }),
      [item()]
    )
    expect(view?.text).toContain('新建站点已按默认顺序选择了目录 /etc/nginx/vhost.d')
  })

  it('ok 优先级高于 unknown 分支里的未加载判断：unknown 时 loaded=null 不计入未加载', () => {
    const view = coverageAlert(coverage({ status: 'unknown', writableDir: null, dirs: [] }), [
      item({ loaded: null })
    ])
    expect(view?.text).not.toContain('个站点的配置文件')
  })
})

describe('行内加载标记与 coverage 摘要', () => {
  it('loadedTag：false=未被 nginx 加载 / null=无法确认 / true=不渲染', () => {
    expect(loadedTag(false)).toEqual({ label: '未被 nginx 加载', tag: 'warning' })
    expect(loadedTag(null)).toEqual({ label: '无法确认是否加载', tag: 'default' })
    expect(loadedTag(true)).toBeNull()
  })

  it('coverageSummaryLines：主配置/各目录结论/新建落点', () => {
    const lines = coverageSummaryLines(
      coverage({
        reason: '一个 include 目标不可读',
        dirs: [
          { dir: '/etc/nginx/conf.d', loaded: false, acceptsNew: true, exists: true, writable: true }
        ]
      })
    )
    expect(lines[0]).toBe('主配置：/etc/nginx/nginx.conf')
    expect(lines).toContain('一个 include 目标不可读')
    expect(lines.some((l) => l.startsWith('/etc/nginx/conf.d（未被加载'))).toBe(true)
    expect(lines).toContain('新建站点将写入：/etc/nginx/conf.d')
  })

  it('otherLoadedDirsNotice：空清单不渲染；非空含目录与出路', () => {
    expect(otherLoadedDirsNotice([])).toBeNull()
    const view = otherLoadedDirsNotice(['/srv/app-conf'])
    expect(view?.text).toContain('/srv/app-conf')
    expect(view?.text).toContain('不会出现在面板里')
    expect(view?.advice).toContain('面板管理的目录')
  })
})

describe('删除强确认（D-25/PageSpec 4.1）', () => {
  it('解锁：去首尾空白、不区分大小写', () => {
    expect(removeUnlocked(' a.COM ', 'A.com')).toBe(true)
    expect(removeUnlocked('a.com ', 'a.com')).toBe(true)
    expect(removeUnlocked(' b.com', 'a.com')).toBe(false)
    expect(removeUnlocked('', 'a.com')).toBe(false)
  })

  it('根目录开关禁用原因兜底文案逐 reason 映射（message 缺失时）', () => {
    expect(rootTrashFallbackText('no_root')).toBe('该站点没有网站根目录')
    expect(rootTrashFallbackText('multiple_roots')).toBe('该站点的各配置块声明的根目录不一致')
    expect(rootTrashFallbackText('shared_root')).toContain('同时被其他站点使用')
    expect(rootTrashFallbackText('protected')).toContain('面板自身')
    expect(rootTrashFallbackText('symlink')).toContain('符号链接')
    expect(rootTrashFallbackText('mount_point')).toContain('挂载点')
    expect(rootTrashFallbackText('cross_device')).toContain('不在同一块磁盘')
    expect(rootTrashFallbackText('not_directory')).toContain('不是一个目录')
    expect(rootTrashFallbackText('invalid_path')).toContain('路径无效')
    expect(rootTrashFallbackText('not_exists')).toContain('已不存在')
    expect(rootTrashFallbackText(null)).toContain('暂时无法移入回收站')
  })

  it('warnings 常驻提示：四 kind 分支文案（不静默；root_trash_skipped 也有明确文案）', () => {
    expect(siteDeleteWarningNotice('root_trash_failed', '目录被占用')).toContain('目录被占用')
    expect(siteDeleteWarningNotice('root_trash_failed', '目录被占用')).toContain('仍在原位置')
    expect(siteDeleteWarningNotice('root_not_exists', null)).toBe('站点已删除；网站根目录已不存在，未做处理')
    expect(siteDeleteWarningNotice('root_trash_skipped', null)).toContain('因 nginx 重载失败')
    expect(siteDeleteWarningNotice('cert_ref_clear_failed', null)).toContain('证书部署关系记录清理未完成')
  })

  it('warnings 未知 kind 呈现服务端 message 原文；无可呈现内容返回 null', () => {
    expect(siteDeleteWarningNotice('future_kind', '服务端说明')).toBe('服务端说明')
    expect(siteDeleteWarningNotice('future_kind', null)).toBeNull()
  })

  it('文案承诺可还原口径，不出现永久销毁措辞（2026-11-30 用户裁决）', () => {
    expect(rootTrashFallbackText('cross_device')).not.toMatch(/不可恢复|永久/)
    expect(siteDeleteWarningNotice('root_trash_failed', 'x')).toContain('可到文件管理中手动处理')
  })
})

describe('SITE_005 data.unmanaged（v3.1 W-06）', () => {
  it('unmanaged=true 且 existingSiteId=null（命中已移出管理的站点）', () => {
    const d = normalizeSiteDuplicateData({ existingSiteId: null, unmanaged: true })
    expect(d.unmanaged).toBe(true)
    expect(d.existingSiteId).toBeNull()
  })

  it('unmanaged=false 维持既有「同域名+端口站点已存在」语义', () => {
    const d = normalizeSiteDuplicateData({ existingSiteId: '/etc/nginx/conf.d/a.conf#0', unmanaged: false })
    expect(d.unmanaged).toBe(false)
    expect(d.existingSiteId).toBe('/etc/nginx/conf.d/a.conf#0')
  })

  it('后端并行期 unmanaged 缺失归一为 false（沿 v0.6 行为，不虚构）', () => {
    expect(normalizeSiteDuplicateData({ existingSiteId: 'x#0' }).unmanaged).toBe(false)
    expect(normalizeSiteDuplicateData(undefined)).toEqual({ existingSiteId: null, unmanaged: false })
    expect(normalizeSiteDuplicateData('garbage')).toEqual({ existingSiteId: null, unmanaged: false })
  })

  it('收窄守卫：existingSiteId 仅接受 string|null|undefined', () => {
    expect(isSiteDuplicateData({ existingSiteId: null, unmanaged: true })).toBe(true)
    expect(isSiteDuplicateData({ existingSiteId: 3 })).toBe(false)
    expect(isSiteDuplicateData(null)).toBe(false)
  })
})

describe('安全响应头（D-27/PageSpec 4.4）', () => {
  it('状态：已开启+手工配置 / 已开启 / 未开启', () => {
    expect(securityHeadersState({ enabled: true, panelManaged: true })).toEqual({
      label: '已开启',
      manual: false
    })
    expect(securityHeadersState({ enabled: true, panelManaged: false })).toEqual({
      label: '已开启',
      manual: true
    })
    expect(securityHeadersState({ enabled: false, panelManaged: false })).toEqual({
      label: '未开启',
      manual: false
    })
  })

  it('结果 toast：关闭时 removed 空且 kept 非空=只有手工头被保留', () => {
    expect(securityHeadersToast(true, ['Strict-Transport-Security'], [], [])).toBe('已开启安全响应头并生效')
    expect(securityHeadersToast(false, [], ['Strict-Transport-Security'], [])).toBe('已关闭安全响应头并生效')
    expect(securityHeadersToast(false, [], [], ['Strict-Transport-Security'])).toBe(
      '未发现面板添加的响应头，手工编写的已保留'
    )
  })
})

describe('新增错误码文案锚点（SITE_015~020，PageSpec 第 1 节）', () => {
  it('六码文案落位且不携带内部术语/编号', () => {
    expect(SITE_ERROR_TEXT.SITE_015).toBe('该站点未启用 HTTPS，无法开启安全响应头')
    expect(SITE_ERROR_TEXT.SITE_016).toContain('面板创建的站点请使用删除')
    expect(SITE_ERROR_TEXT.SITE_017).toContain('还包含其他站点')
    expect(SITE_ERROR_TEXT.SITE_018).toContain('移入回收站')
    expect(SITE_ERROR_TEXT.SITE_019).toContain('先解除部署再移出管理')
    expect(SITE_ERROR_TEXT.SITE_020).toContain('没有加载任何可用于写入站点配置的目录')
    for (const code of ['SITE_015', 'SITE_016', 'SITE_017', 'SITE_018', 'SITE_019', 'SITE_020']) {
      expect(SITE_ERROR_TEXT[code]).not.toMatch(/纳管|凭据|落点|幂等|终态|透传|回收站入站/)
    }
  })
})

/** ---- v0.7.0：详情抽屉「server 块级切换」纯函数（D-17 代码对齐补记） ---- */

const mkBlock = (siteId: string, enabled: SiteEnabled, certRef: string | null = null): SiteBlock => ({
  siteId,
  listen: ['80'],
  enabled,
  certRef,
  webServer: 'nginx',
  phpVersion: null,
  phpPool: null
})

const mkDetail = (over: Partial<SiteDetail> = {}): SiteDetail => ({
  serverNames: ['a.example.com'],
  listen: ['80', '443 ssl'],
  root: '/var/www/a',
  enabled: 'enabled',
  certRef: null,
  proxy: null,
  sourceFile: '/etc/nginx/conf.d/a.conf',
  origin: 'panel',
  legacy: false,
  siteType: null,
  loaded: true,
  webServer: 'nginx',
  phpVersion: null,
  phpPool: null,
  blocks: [
    mkBlock('/etc/nginx/conf.d/a.conf#0', 'enabled'),
    mkBlock('/etc/nginx/conf.d/a.conf#1', 'disabled', 'a.example.com.eu.org')
  ],
  locations: [],
  rawBlocks: [],
  securityHeaders: { enabled: false, panelManaged: false, items: [] },
  tls: null,
  phpCustom: false,
  phpInconsistent: false,
  ...over
})

describe('详情抽屉当前块解析 currentBlockOf（v0.7.0 D-17）', () => {
  it('按 siteId 取 blocks[] 对应块（块级字段，非组级聚合值）', () => {
    const d = mkDetail()
    const b = currentBlockOf(d, '/etc/nginx/conf.d/a.conf#1')
    expect(b).not.toBeNull()
    expect(b?.siteId).toBe('/etc/nginx/conf.d/a.conf#1')
    expect(b?.enabled).toBe('disabled') // 组级 enabled='enabled'（任一块生效），块级如实
    expect(b?.certRef).toBe('a.example.com.eu.org')
  })

  it('detail 未载入（null）或 blocks 无该 siteId（切换装载瞬间）返回 null', () => {
    expect(currentBlockOf(null, '/etc/nginx/conf.d/a.conf#0')).toBeNull()
    expect(currentBlockOf(mkDetail(), '/etc/nginx/conf.d/other.conf#0')).toBeNull()
  })
})

describe('启停写响应按块回写 applyToggleResult（v0.7.0 边界②）', () => {
  it('回写落到响应 siteId 所指块，并重算组级 enabled（任一块生效）', () => {
    const d = mkDetail()
    const r: SiteToggleResult = { siteId: '/etc/nginx/conf.d/a.conf#1', enabled: 'enabled' }
    const next = applyToggleResult(d, r)
    expect(next.blocks[1].enabled).toBe('enabled')
    expect(next.blocks[0].enabled).toBe('enabled')
    expect(next.enabled).toBe('enabled')
  })

  it('组内最后一块停用后组级 enabled 翻为 disabled；其余块不受影响', () => {
    const d = mkDetail({ blocks: [mkBlock('x#0', 'disabled'), mkBlock('x#1', 'enabled')] })
    const next = applyToggleResult(d, { siteId: 'x#1', enabled: 'disabled' })
    expect(next.blocks[0].enabled).toBe('disabled')
    expect(next.blocks[1].enabled).toBe('disabled')
    expect(next.enabled).toBe('disabled')
  })

  it('响应 siteId 不在 blocks[]（抽屉已切换/换站点）原样返回，不虚构写入', () => {
    const d = mkDetail()
    expect(applyToggleResult(d, { siteId: '/other.conf#9', enabled: 'disabled' })).toBe(d)
  })

  it('不改入参（返回新对象），抽屉旧引用不受回写影响', () => {
    const d = mkDetail()
    applyToggleResult(d, { siteId: '/etc/nginx/conf.d/a.conf#0', enabled: 'disabled' })
    expect(d.blocks[0].enabled).toBe('enabled')
    expect(d.enabled).toBe('enabled')
  })
})

/** ---- i18n：types/site.ts 文案随当前语言切换（zh-CN 原样 / en-US 取字典，占位符插值） ---- */

describe('site-mgmt 文案 i18n（translatedRecord / t 运行时取值）', () => {
  afterEach(() => {
    resetLang()
  })

  it('错误文案表经 translatedRecord 取值：zh-CN 原文，en-US 英文', () => {
    expect(SITE_ERROR_TEXT.SITE_015).toBe('该站点未启用 HTTPS，无法开启安全响应头')
    expect(CERT_ERROR_TEXT.CERT_001).toBe('证书不存在')
    setLang('en-US')
    expect(SITE_ERROR_TEXT.SITE_015).toBe(
      'This site does not use HTTPS, so security headers cannot be enabled'
    )
    expect(SITE_ERROR_TEXT.SITE_020).toBe(
      'nginx has not loaded any directory that can be used for site configuration'
    )
    expect(CERT_ERROR_TEXT.CERT_001).toBe('Certificate not found')
    expect(CERT_ERROR_TEXT.CERT_010).toBe(
      'Invalid domain input (provide either siteId or domains; wildcards must be in the form *.domain)'
    )
  })

  it('纯函数：英文下标签与 toast 切换', () => {
    setLang('en-US')
    expect(loadedTag(false)).toEqual({ label: 'Not loaded by nginx', tag: 'warning' })
    expect(loadedTag(null)).toEqual({ label: 'Loading status unknown', tag: 'default' })
    expect(securityHeadersState({ enabled: true, panelManaged: true }).label).toBe('Enabled')
    expect(securityHeadersState({ enabled: false, panelManaged: false }).label).toBe('Not enabled')
    expect(securityHeadersToast(true, [], [], [])).toBe('Security headers enabled and active')
    expect(securityHeadersToast(false, [], [], ['Strict-Transport-Security'])).toBe(
      'No headers added by the panel were found; manually written headers were kept'
    )
  })

  it('纯函数：英文下占位符插值（目录列表/原因/fallback 并句）', () => {
    setLang('en-US')
    const view = coverageAlert(
      coverage({
        status: 'partial',
        reason: 'two include targets unreadable',
        fallback: true,
        writableDir: '/etc/nginx/vhost.d'
      }),
      [item()]
    )
    expect(view?.title).toBe('Incomplete nginx configuration read')
    expect(view?.text).toBe(
      'Could not fully read nginx include references; loading status may be inaccurate: two include targets unreadable; the new site used directory /etc/nginx/vhost.d in the default order; check whether nginx loads that directory'
    )
    expect(view?.advice).toBe(
      'Check that the files referenced by include in /etc/nginx/nginx.conf are readable; new sites will be written to: /etc/nginx/vhost.d'
    )
    const lines = coverageSummaryLines(
      coverage({
        dirs: [{ dir: '/etc/nginx/conf.d', loaded: false, acceptsNew: true, exists: true, writable: true }]
      })
    )
    expect(lines).toContain('Main config: /etc/nginx/nginx.conf')
    expect(lines).toContain('/etc/nginx/conf.d (not loaded, accepts new site configuration)')
    expect(lines).toContain('New sites will be written to: /etc/nginx/conf.d')
    expect(otherLoadedDirsNotice(['/srv/app-conf'])?.text).toBe(
      'nginx also loads site configuration directories outside the panel-managed scope: /srv/app-conf. Sites in these directories do not appear in the panel'
    )
  })

  it('纯函数：英文下删除提示与根目录原因（内嵌原因缺失回落）', () => {
    setLang('en-US')
    expect(rootTrashFallbackText('cross_device')).toBe(
      'The site directory and Trash are on different disks, so the directory cannot be moved to Trash'
    )
    expect(siteDeleteWarningNotice('root_trash_failed', null)).toBe(
      'The site was deleted, but the site root directory could not be moved to Trash and remains in place. Reason: (no reason returned by the server). You can handle it manually under Files'
    )
    expect(siteDeleteWarningNotice('root_not_exists', null)).toBe(
      'The site was deleted; the site root directory no longer exists and was not touched'
    )
  })
})
