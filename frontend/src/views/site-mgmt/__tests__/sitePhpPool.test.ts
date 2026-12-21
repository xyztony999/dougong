/**
 * v0.8.1 B2 site-mgmt PHP-FPM pool 管理与站点 PHP 版本切换（PageSpec site-mgmt v1.7 4.5；api v3.5）：
 *   ① api 层：phpPoolsList（phpVersion 筛选）/ phpPoolsDetail / phpPoolCreate·Update·Delete /
 *      sitePhpSwitch；siteCreate 可带 phpVersion
 *   ② 类型层：site/list·detail phpVersion/phpPool/phpCustom/phpInconsistent；pool 三组 DTO；SITE_021~026
 *   ③ 纯函数：sitePhpText / siteListPhpCell / phpPoolPmSummary / sortPhpVersions / phpPoolMeta
 *      （名称、进程数组合、限额、载荷、详情回填、错误收窄、引用守卫、排序）
 *   ④ 列表页：PHP 列 + 工具栏「PHP-FPM pool」（两角色）+ pool 管理抽屉挂载
 *   ⑤ 详情 Drawer「PHP 版本」Card：只读呈现 / 自定义与不一致标记 / 切换 NSelect+NPopconfirm →
 *      sitePhpSwitch / versionSourceAvailable=false 禁用态 / readonly 负空间
 *   ⑥ pool 管理 Drawer：宽 960、版本筛选、存量只读、查看配置只读、新建/编辑/删除 admin 专属、
 *      删除 SITE_022 引用守卫、SITE_024 常驻提示 + 环境管理链接、versionSourceAvailable=false 提示
 *   ⑦ pool 表单：字段分组 / pm 条件显隐 / 重启提示 / 保存并重启服务 / SITE_023 弹层内恢复提示
 *   ⑧ 新建站点弹窗：PHP 版本与分组 pool 选择 / 已装版本为空提示 / versionSourceAvailable 禁用 /
 *      就地新建 pool 入口与失败分支 / 先建 pool 再建站且不自动提交 / 建站失败不回滚
 *   ⑨ 文案 / 样式卫生
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import apiSource from '@/api/site.ts?raw'
import typesSource from '@/types/site.ts?raw'
import indexSource from '../index.vue?raw'
import drawerSource from '../components/SiteDetailDrawer.vue?raw'
import poolDrawerSource from '../components/PhpPoolDrawer.vue?raw'
import poolFormSource from '../components/PhpPoolFormModal.vue?raw'
import poolFieldsSource from '../components/PhpPoolFormFields.vue?raw'
import createModalSource from '../components/SiteCreateModal.vue?raw'
import metaSource from '../phpPoolMeta.ts?raw'
import { ApiError } from '@/api/http'
import { EN_US_DICT } from '@/i18n/locales/en-US'
import { siteActionError } from '../errors'
import {
  classifyPhpPoolError,
  emptyPhpPoolForm,
  fieldErrorsOf,
  parsePhpSize,
  phpPoolFormChanged,
  phpPoolFormFromDetail,
  phpPoolFormFromPool,
  phpPoolPayloadFromForm,
  poolConfigErrorView,
  poolInUseRefs,
  poolServiceNotRunningText,
  sortPhpPools,
  validatePhpPoolForm,
  validatePhpPoolName
} from '../phpPoolMeta'
import {
  phpPoolPmSummary,
  phpPoolReferenceLabel,
  siteListPhpCell,
  sitePhpText,
  sortPhpVersions
} from '@/types/site'
import {
  phpPoolCreate,
  phpPoolDelete,
  phpPoolUpdate,
  phpPoolsDetail,
  phpPoolsList,
  sitePhpSwitch
} from '@/api/site'
import type { PhpPoolDetailData, PhpPoolItem, PhpPoolSettings } from '@/types/site'

function templateOf(src: string): string {
  return src.slice(src.indexOf('<template>')).replace(/<!--[\s\S]*?-->/g, '')
}

function fnBody(src: string, marker: string): string {
  const start = src.indexOf(marker)
  expect(start, `缺少 ${marker}`).toBeGreaterThan(-1)
  const rest = src.slice(start + marker.length)
  const next = rest.search(/\n(?:export\s+)?(?:async\s+)?function\s|\n<\/script>/)
  return next === -1 ? src.slice(start) : rest.slice(0, next)
}

const indexTemplate = templateOf(indexSource)
const drawerTemplate = templateOf(drawerSource)
const poolDrawerTemplate = templateOf(poolDrawerSource)
const poolFormTemplate = templateOf(poolFormSource)
const createTemplate = templateOf(createModalSource)

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

function poolOf(over: Partial<PhpPoolItem> = {}): PhpPoolItem {
  return {
    name: 'my-pool',
    socket: '/run/php/php8.3-fpm-my-pool.sock',
    phpVersion: '8.3',
    managed: true,
    file: '/etc/php/8.3/fpm/pool.d/my-pool.conf',
    user: 'www-data',
    group: 'www-data',
    pm: 'dynamic',
    pmMaxChildren: 10,
    pmStartServers: 2,
    pmMinSpare: 1,
    pmMaxSpare: 3,
    pmMaxRequests: null,
    pmProcessIdleTimeout: '10s',
    limits: { uploadMaxFilesize: '64M', postMaxSize: '64M', memoryLimit: '256M', maxExecutionTime: '30' },
    reserved: false,
    references: [],
    siteCount: 0,
    ...over
  }
}

function detailOf(over: Partial<PhpPoolDetailData> = {}): PhpPoolDetailData {
  return {
    phpVersion: '8.3',
    pool: 'my-pool',
    file: '/etc/php/8.3/fpm/pool.d/my-pool.conf',
    managed: true,
    reserved: false,
    content: '[my-pool]\npm = dynamic\n',
    tooLarge: false,
    settings: {
      user: 'www-data',
      group: 'www-data',
      pm: 'dynamic',
      pmMaxChildren: 10,
      pmStartServers: 2,
      pmMinSpare: 1,
      pmMaxSpare: 3,
      pmMaxRequests: null,
      pmProcessIdleTimeout: '10s',
      uploadMaxFilesize: '64M',
      postMaxSize: '64M',
      memoryLimit: '256M',
      maxExecutionTime: '30'
    } as PhpPoolSettings,
    references: [],
    generatedAt: '2026-12-21T00:00:00Z',
    ...over
  }
}

describe('① api 层（v3.5 新增 5 接口 + phpPoolsList 升级）', () => {
  it('phpPoolsList / phpPoolsDetail / phpPoolCreate·Update·Delete / sitePhpSwitch 路径与方法', () => {
    const list = fnBody(apiSource, 'export function phpPoolsList')
    expect(list).toContain("'/sites/php-pools/list'")
    expect(list).toContain('query: { phpVersion }')
    expect(list).not.toContain("method: 'POST'")
    const detail = fnBody(apiSource, 'export function phpPoolsDetail')
    expect(detail).toContain("'/sites/php-pools/detail'")
    expect(detail).toContain('query: { phpVersion, pool }')
    for (const [fn, path] of [
      ['phpPoolCreate', '/sites/php-pools/create'],
      ['phpPoolUpdate', '/sites/php-pools/update'],
      ['phpPoolDelete', '/sites/php-pools/delete'],
      ['sitePhpSwitch', '/sites/site/php-switch']
    ] as const) {
      const body = fnBody(apiSource, `export function ${fn}`)
      expect(body, fn).toContain(`'${path}'`)
      expect(body, fn).toContain("method: 'POST'")
    }
    expect(fnBody(apiSource, 'export function phpPoolDelete')).toContain('body: { phpVersion, pool }')
    expect(apiSource).toContain('/sites/php-pools/detail')
  })

  it('运行时：list 版本筛选、detail、create、update、delete、php-switch', async () => {
    const calls: Array<{ url: string; method: string; body: unknown }> = []
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init?: RequestInit) => {
        calls.push({
          url: String(url),
          method: init?.method ?? 'GET',
          body: init?.body === undefined ? undefined : JSON.parse(String(init.body))
        })
        return new Response(JSON.stringify({ code: 0, message: '', data: {} }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' }
        })
      })
    )
    await phpPoolsList('8.3')
    await phpPoolsDetail('8.3', 'my-pool')
    await phpPoolCreate({ phpVersion: '8.3', name: 'my-pool', pm: 'dynamic' })
    await phpPoolUpdate({ phpVersion: '8.3', name: 'my-pool', pm: 'static' })
    await phpPoolDelete('8.3', 'my-pool')
    await sitePhpSwitch({ siteId: 'a.conf#0', phpVersion: '8.3', pool: 'my-pool' })
    expect(calls.map((c) => c.url)).toEqual([
      '/sites/php-pools/list?phpVersion=8.3',
      '/sites/php-pools/detail?phpVersion=8.3&pool=my-pool',
      '/sites/php-pools/create',
      '/sites/php-pools/update',
      '/sites/php-pools/delete',
      '/sites/site/php-switch'
    ])
    expect(calls.map((c) => c.method)).toEqual(['GET', 'GET', 'POST', 'POST', 'POST', 'POST'])
    expect(calls[4].body).toEqual({ phpVersion: '8.3', pool: 'my-pool' })
    expect(calls[5].body).toEqual({ siteId: 'a.conf#0', phpVersion: '8.3', pool: 'my-pool' })
  })
})

describe('② 类型层 / 错误码（v3.5）', () => {
  it('site 投影 + pool DTO 字段齐备；siteCreate 可带 phpVersion', () => {
    for (const field of [
      'phpVersion: string | null',
      'phpPool: string | null',
      'phpCustom: boolean',
      'phpInconsistent: boolean',
      'phpVersion?: string'
    ]) {
      expect(typesSource, field).toContain(field)
    }
    for (const field of [
      'export interface PhpPoolItem',
      'export interface PhpPoolReference',
      'export interface PhpPoolLimits',
      'export interface PhpPoolSettings',
      'export interface PhpPoolsData',
      'versionSourceAvailable: boolean',
      'export interface PhpPoolDetailData',
      'tooLarge: boolean',
      'export interface PhpPoolWriteRequest',
      'export interface PhpPoolWriteResult',
      'export interface SitePhpSwitchRequest',
      'export interface SitePhpSwitchResult',
      'warnings: PhpPoolWarning[]'
    ]) {
      expect(typesSource, field).toContain(field)
    }
  })

  it('SITE_021~026 文案在册；siteActionError 逐码给文案；SITE_022/023/024 data 语义', () => {
    for (const code of ['SITE_021', 'SITE_022', 'SITE_023', 'SITE_024', 'SITE_025', 'SITE_026']) {
      expect(siteActionError(new ApiError(code, 'x', null))?.text, code).toBeTruthy()
    }
    expect(siteActionError(new ApiError('SITE_022', 'x', { sites: ['a.com'] }))?.text).toContain('仍被站点使用')
    expect(siteActionError(new ApiError('SITE_023', 'x', { reason: 'pool_dir_missing' }))?.text).toContain('pool_dir_missing')
    expect(poolConfigErrorView({ reason: 'pool_dir_missing' }).reasonText).toContain('pool 目录不存在')
    expect(siteActionError(new ApiError('SITE_024', 'x', { reason: 'unit failed' }))?.text).toContain('unit failed')
    expect(siteActionError(new ApiError('SITE_025', 'x', { phpVersion: '8.1' }))?.text).toContain('未安装')
    expect(siteActionError(new ApiError('SITE_026', 'x', null))?.text).toContain('没有使用 PHP-FPM')
  })
})

describe('③ 纯函数（types/site + phpPoolMeta）', () => {
  it('站点 PHP 摘要与列表 PHP 列：PHP {v} · pool {p} / 自定义 / —', () => {
    expect(sitePhpText('8.3', 'www')).toBe('PHP 8.3 · pool www')
    expect(sitePhpText(null, null)).toBe('')
    expect(siteListPhpCell({ phpVersion: '8.3', phpPool: 'www', siteType: 'php_fpm' })).toEqual({
      label: 'PHP 8.3 · pool www',
      custom: false
    })
    expect(siteListPhpCell({ phpVersion: null, phpPool: null, siteType: 'php_fpm' })).toEqual({
      label: '自定义',
      custom: true
    })
    expect(siteListPhpCell({ phpVersion: null, phpPool: null, siteType: 'static' })).toEqual({
      label: '—',
      custom: false
    })
  })

  it('pool 摘要 / 引用文案 / 版本排序（默认版本置顶）', () => {
    expect(phpPoolPmSummary(poolOf())).toBe('dynamic · max_children 10 · start 2 · min_spare 1 · max_spare 3')
    expect(phpPoolPmSummary(poolOf({ pm: 'static' }))).toBe('static · max_children 10')
    expect(phpPoolPmSummary(poolOf({ pm: 'ondemand', pmMaxChildren: null, pmProcessIdleTimeout: '7s' }))).toBe(
      'ondemand · idle_timeout 7s'
    )
    expect(phpPoolReferenceLabel({ siteId: 'a#0', serverNames: ['a.com'], sourceFile: '/f', nonSite: false })).toBe('a.com')
    expect(phpPoolReferenceLabel({ siteId: 'b', serverNames: [], sourceFile: '/f', nonSite: true })).toBe('面板自有配置块')
    expect(
      sortPhpVersions([
        { version: '8.4', default: false },
        { version: '8.1', default: false },
        { version: '8.3', default: true }
      ]).map((v) => v.version)
    ).toEqual(['8.3', '8.1', '8.4'])
    expect(sortPhpPools([poolOf({ name: 'b', reserved: false }), poolOf({ name: 'www', reserved: true }), poolOf({ name: 'a', reserved: false })]).map((p) => p.name)).toEqual(['www', 'a', 'b'])
  })

  it('池名校验 / 表单默认值 / 进程数组合 / 限额格式与 post_max_size ≥ upload_max_filesize', () => {
    expect(validatePhpPoolName('my-pool_1')).toBeNull()
    expect(validatePhpPoolName('')).not.toBeNull()
    expect(validatePhpPoolName('www')).not.toBeNull()
    expect(validatePhpPoolName('Bad')).not.toBeNull()
    expect(parsePhpSize('64M')).toBe(64 * 1024 * 1024)
    expect(parsePhpSize('1G')).toBe(1024 ** 3)
    expect(parsePhpSize('-1')).toBeNull()
    const base = emptyPhpPoolForm('8.3')
    expect(base.user).toBe('www-data')
    expect(base.uploadMaxFilesize).toBe('64M')
    expect(validatePhpPoolForm({ ...base, name: 'ok' }, { isCreate: true })).toMatchObject({ name: null })
    const dynamicBad = validatePhpPoolForm(
      { ...base, name: 'ok', pm: 'dynamic', pmMaxChildren: 5, pmStartServers: 4, pmMinSpare: 3, pmMaxSpare: 6 },
      { isCreate: true }
    )
    expect(dynamicBad.pmMinSpare).toContain('min_spare')
    expect(validatePhpPoolForm({ ...base, name: 'ok', pm: 'static', pmMaxChildren: 0 }, { isCreate: true }).pmMaxChildren).not.toBeNull()
    expect(validatePhpPoolForm({ ...base, name: 'ok', pm: 'ondemand', pmProcessIdleTimeout: '' }, { isCreate: true }).pmProcessIdleTimeout).not.toBeNull()
    expect(validatePhpPoolForm({ ...base, name: 'ok', pm: 'ondemand', pmProcessIdleTimeout: 'abc' }, { isCreate: true }).pmProcessIdleTimeout).not.toBeNull()
    expect(validatePhpPoolForm({ ...base, name: 'ok', pm: 'ondemand', pmProcessIdleTimeout: '0s' }, { isCreate: true }).pmProcessIdleTimeout).not.toBeNull()
    expect(validatePhpPoolForm({ ...base, name: 'ok', pm: 'ondemand', pmProcessIdleTimeout: '10s' }, { isCreate: true }).pmProcessIdleTimeout).toBeNull()
    const limitBad = validatePhpPoolForm(
      { ...base, name: 'ok', uploadMaxFilesize: '128M', postMaxSize: '64M' },
      { isCreate: true }
    )
    expect(limitBad.postMaxSize).toContain('post_max_size')
    expect(validatePhpPoolForm({ ...base, name: 'ok', memoryLimit: 'abc' }, { isCreate: true }).memoryLimit).not.toBeNull()
    expect(validatePhpPoolForm({ ...base, name: 'ok', memoryLimit: '-1' }, { isCreate: true }).memoryLimit).toBeNull()
    expect(validatePhpPoolForm({ ...base, name: 'ok', maxExecutionTime: 90000 }, { isCreate: true }).maxExecutionTime).not.toBeNull()
  })

  it('详情/清单行回填、改动判断、提交载荷按 pm 裁剪', () => {
    const fromDetail = phpPoolFormFromDetail(detailOf())
    expect(fromDetail.name).toBe('my-pool')
    expect(fromDetail.pmMaxChildren).toBe(10)
    const fromPool = phpPoolFormFromPool(poolOf())
    expect(fromPool.phpVersion).toBe('8.3')
    expect(fromPool.uploadMaxFilesize).toBe('64M')
    expect(phpPoolFormChanged(fromPool, fromPool)).toBe(false)
    expect(phpPoolFormChanged(fromPool, { ...fromPool, pmMaxChildren: 12 })).toBe(true)
    const payload = phpPoolPayloadFromForm({ ...fromPool, pm: 'static', pmMaxChildren: 5 })
    expect(payload.pm).toBe('static')
    expect(payload.pmMaxChildren).toBe(5)
    expect(payload.pmStartServers).toBeUndefined()
    expect(payload.phpVersion).toBe('8.3')
  })

  it('错误收窄：AUTH_012 字段级 / SITE_021 / SITE_022 引用 / SITE_023 检测输出 / SITE_024 重启失败', () => {
    expect(fieldErrorsOf([{ field: 'name', message: 'bad name' }])).toEqual({ name: 'bad name' })
    // 点号进程键归一为表单键（服务端 AUTH_012 field=pm.max_children 等）
    expect(
      fieldErrorsOf([
        { field: 'pm.max_children', message: 'bad' },
        { field: 'pm.process_idle_timeout', message: 'bad2' }
      ])
    ).toEqual({ pmMaxChildren: 'bad', pmProcessIdleTimeout: 'bad2' })
    const auth = classifyPhpPoolError(
      new ApiError('AUTH_012', 'bad', [{ field: 'postMaxSize', message: 'too small' }])
    )
    expect(auth.kind).toBe('field')
    expect(auth.fieldErrors.postMaxSize).toBe('too small')
    expect(classifyPhpPoolError(new ApiError('SITE_021', 'x', null)).kind).toBe('not_managed')
    const inUse = classifyPhpPoolError(
      new ApiError('SITE_022', 'x', {
        sites: ['a.com'],
        references: [{ siteId: 'b', serverNames: ['b.com'], sourceFile: '/f', nonSite: false }]
      })
    )
    expect(inUse.kind).toBe('in_use')
    expect(inUse.inUse?.sites).toEqual(['a.com'])
    expect(inUse.inUse?.references).toEqual(['b.com'])
    expect(poolInUseRefs({ sites: 'bad' })).toEqual({ sites: [], references: [] })
    const cfg = classifyPhpPoolError(new ApiError('SITE_023', 'x', { errors: ['bad line'], diff: '-a\n+b', reason: 'test_binary_missing' }))
    expect(cfg.kind).toBe('config_invalid')
    expect(cfg.configError?.errors).toEqual(['bad line'])
    expect(cfg.configError?.reasonText).toContain('PHP-FPM 检测程序')
    expect(poolConfigErrorView({ reason: 'pool_dir_missing' }).reasonText).toContain('pool 目录不存在')
    expect(poolConfigErrorView({ reason: 'backup_failed' }).reasonText).toContain('写前快照')
    const reload = classifyPhpPoolError(new ApiError('SITE_024', 'x', { reason: 'unit dead' }))
    expect(reload.kind).toBe('reload_failed')
    expect(reload.message).toContain('unit dead')
    expect(poolServiceNotRunningText()).toContain('PHP-FPM 服务当前未运行')
  })
})

describe('④ 列表页：PHP 列 + PHP-FPM pool 入口（两角色）', () => {
  it('列表新增 PHP 列（siteListPhpCell）；工具栏「PHP-FPM pool」按钮对两角色可见', () => {
    expect(indexSource).toContain("title: t('PHP')")
    expect(indexSource).toContain('siteListPhpCell(row)')
    expect(indexTemplate).toContain("{{ t('PHP-FPM pool') }}")
    expect(indexTemplate).toContain('@click="poolDrawerShow = true"')
    expect(indexTemplate).toContain('<php-pool-drawer v-model:show="poolDrawerShow" />')
    // 入口按钮不在 admin 门控内（两角色可见）
    const btnIdx = indexTemplate.indexOf("t('PHP-FPM pool')")
    const seg = indexTemplate.slice(btnIdx - 120, btnIdx)
    expect(seg).not.toContain('isAdmin')
  })
})

describe('⑤ 详情 Drawer「PHP 版本」Card', () => {
  it('非 PHP 站点不渲染；只读呈现推导值 + custom / inconsistent 标记与提示', () => {
    expect(drawerSource).toContain('const phpCardVisible = computed')
    expect(drawerTemplate).toContain('<n-card v-if="phpCardVisible" size="small" :title="t(\'PHP 版本\')">')
    expect(drawerSource).toContain('sitePhpText(detail.value.phpVersion, detail.value.phpPool)')
    expect(drawerTemplate).toContain('{{ phpCurrentText }}')
    expect(drawerTemplate).toContain("t('由站点的 fastcgi_pass 推导')")
    expect(drawerTemplate).toContain('detail.phpInconsistent')
    expect(drawerTemplate).toContain("t('多处指向不一致')")
    expect(drawerTemplate).toContain("t('请到源码编辑统一，或直接选择目标版本重新切换')")
    expect(drawerTemplate).toContain('detail.phpCustom')
    expect(drawerTemplate).toContain("t('当前 fastcgi_pass 不是面板约定的形态，不提供一键切换')")
  })

  it('切换入口：NSelect（默认版本置顶、只列已装版本分组）+ NPopconfirm → sitePhpSwitch；warnings 提示不自动启动', () => {
    expect(drawerSource).toContain('phpPoolsList()')
    expect(drawerSource).toContain('sortPhpVersions(poolVersions.value)')
    expect(drawerSource).toContain("t('{version} · {pool}（{socket}）'")
    expect(drawerTemplate).toContain('v-model:value="selectedTargetKey"')
    expect(drawerTemplate).toContain("t('目标 PHP 版本 · pool')")
    expect(drawerTemplate).toContain('@positive-click="onPhpSwitch"')
    expect(drawerTemplate).toContain("t('切换 PHP 版本')")
    expect(drawerSource).toContain('sitePhpSwitch({')
    expect(drawerSource).toContain("pool: target.pool.name")
    expect(drawerSource).toContain("data.warnings ?? []).some((w) => w.kind === 'service_not_running')")
    expect(drawerSource).toContain("t('目标版本 PHP-FPM 服务当前未运行，切换已保存但站点暂不可用；请到环境管理启动该版本服务')")
    expect(drawerSource).toContain("emit('list-changed')")
    expect(drawerSource).toContain('await loadDetail()')
    expect(drawerSource).toContain("e.is('SITE_009') || e.is('SITE_025')")
    expect(drawerSource).toContain('void loadPoolOptions()')
    expect(drawerSource).toContain("e.is('SITE_026')")
  })

  it('versionSourceAvailable=false 禁用并提示；phpCustom 不提供一键切换；readonly 无切换入口', () => {
    expect(drawerTemplate).toContain(':disabled="phpSwitching || !poolVersionSourceAvailable"')
    expect(drawerTemplate).toContain("t('PHP 版本清单读取失败，请稍后刷新重试')")
    expect(drawerSource).toContain("detail.value.phpCustom !== true")
    expect(drawerSource).toContain('phpSwitchAvailable')
    expect(drawerTemplate).toContain('v-if="phpSwitchAvailable"')
    expect(drawerTemplate).toContain(':disabled="selectedTargetKey === null || phpSwitching || !poolVersionSourceAvailable"')
  })
})

describe('⑥ pool 管理 Drawer', () => {
  it('宽 960；phpPoolsList 版本筛选；存量只读（编辑/删除仅 admin 且 managed）；查看配置两角色', () => {
    expect(poolDrawerTemplate).toContain(':width="960"')
    expect(poolDrawerSource).toContain('phpPoolsList(versionFilter.value === \'\' ? undefined : versionFilter.value)')
    expect(poolDrawerSource).toContain('phpPoolsDetail(row.phpVersion ?? \'\', row.name)')
    expect(poolDrawerSource).toContain('if (auth.isAdmin && row.managed)')
    expect(poolDrawerSource).toContain("t('查看配置')")
    expect(poolDrawerSource).toContain("t('存量·只读')")
    expect(poolDrawerSource).toContain("t('各版本默认')")
    expect(poolDrawerSource).toContain("t('面板创建')")
    expect(poolDrawerSource).toContain('row.siteCount')
    expect(poolDrawerSource).toContain('phpPoolReferenceLabel')
  })

  it('versionSourceAvailable=false：版本筛选禁用 + 提示 + 新建 pool 禁用；已装为空同样禁用', () => {
    expect(poolDrawerSource).toContain('versionSourceAvailable.value = data.versionSourceAvailable !== false')
    expect(poolDrawerTemplate).toContain(':disabled="!versionSourceAvailable"')
    expect(poolDrawerTemplate).toContain("t('PHP 版本清单读取失败，请稍后刷新重试')")
    expect(poolDrawerSource).toContain('versionSourceAvailable.value && phpVersions.value.length > 0')
    expect(poolDrawerTemplate).toContain('v-if="auth.isAdmin && !canCreate"')
    expect(poolDrawerTemplate).toContain("t('尚未安装 PHP 版本，请先到环境管理安装')")
  })

  it('查看配置只读 Modal：content 等宽文本 + 解析值；tooLarge 提示不展示正文', () => {
    expect(poolDrawerTemplate).toContain("t('pool 配置 · {pool}', { pool: detailPool?.name ?? '' })")
    expect(poolDrawerTemplate).toContain("t('配置文件超过 64 KiB，不在面板中展示正文')")
    expect(poolDrawerTemplate).toContain('detailData.content')
    expect(poolDrawerTemplate).toContain('detailSettingsRows')
    expect(poolDrawerSource).toContain('tooLarge')
  })

  it('删除强确认：SITE_022 弹层内列出引用站点 + 引导不关闭；SITE_024 常驻提示 + 环境管理链接；无回滚入口', () => {
    expect(poolDrawerTemplate).toContain('将删除 pool {pool}（PHP {phpVersion}）的配置文件并重启 PHP-FPM 服务')
    expect(poolDrawerSource).toContain("e.is('SITE_022')")
    expect(poolDrawerSource).toContain('deleteBlockedSites.value = refs.sites')
    expect(poolDrawerTemplate).toContain("t('请先在站点详情切换 PHP 版本 / pool')")
    expect(poolDrawerTemplate).toContain("t('该 pool 仍被站点使用，不能删除')")
    // SITE_022 分支 return：不关闭弹窗
    const del = poolDrawerSource.slice(poolDrawerSource.indexOf('async function confirmDelete'))
    const blockedSeg = del.slice(del.indexOf("e.is('SITE_022')"), del.indexOf('const info = classifyPhpPoolError'))
    expect(blockedSeg).toContain('return')
    expect(blockedSeg).not.toContain('deleteTarget.value = null')
    expect(poolDrawerSource).toContain('phpPoolDelete(target.phpVersion ?? \'\', target.name)')
    expect(poolDrawerSource).toContain('restartNotice.value = info.message')
    expect(poolDrawerTemplate).toContain('<router-link to="/env/php_fpm"')
    expect(poolDrawerTemplate).toContain("t('到环境管理重启 PHP-FPM')")
    expect(poolDrawerTemplate).toContain('v-if="auth.isAdmin"')
    expect(poolDrawerSource).not.toContain('回滚')
  })
})

describe('⑦ pool 表单（PhpPoolFormFields / PhpPoolFormModal）', () => {
  it('四组字段齐全；pm 条件显隐；固定重启提示；确认按钮「保存并重启服务」', () => {
    const fields = templateOf(poolFieldsSource)
    for (const title of ['归属', '运行身份', '进程管理', '限额']) {
      expect(fields).toContain(`{{ t('${title}') }}`)
    }
    expect(fields).toContain("t('保存后将重启 PHP {version}-FPM 服务，该版本上正在处理的请求会中断'")
    expect(fields).toContain("form.pm === 'static' || form.pm === 'dynamic'")
    expect(fields).toContain("form.pm === 'dynamic'")
    expect(fields).toContain("form.pm === 'ondemand'")
    expect(fields).toContain("pmMaxChildren")
    expect(fields).toContain("pmStartServers")
    expect(fields).toContain("pmMinSpare")
    expect(fields).toContain("pmMaxSpare")
    expect(fields).toContain("pmProcessIdleTimeout")
    expect(fields).toContain("uploadMaxFilesize")
    expect(fields).toContain("postMaxSize")
    expect(fields).toContain("memoryLimit")
    expect(fields).toContain("maxExecutionTime")
    expect(fields).toContain(':disabled="disabled || versionLocked || !isCreate"')
    expect(poolFormTemplate).toContain("t('保存并重启服务')")
    expect(poolFormTemplate).toContain(':mask-closable="false"')
  })

  it('新建 / 编辑共用：phpPoolCreate / phpPoolUpdate；编辑需至少改一项；SITE_023 弹层内提示；SITE_024 emit reload-failed', () => {
    expect(poolFormSource).toContain('phpPoolCreate(payload)')
    expect(poolFormSource).toContain('phpPoolUpdate(payload)')
    expect(poolFormSource).toContain('phpPoolFormChanged(initialSnapshot, form)')
    expect(poolFormSource).toContain("info.kind === 'config_invalid'")
    expect(poolFormSource).toContain("emit('refresh')")
    expect(poolFormSource).toContain("emit('reload-failed', info.message)")
    expect(poolFormSource).toContain('classifyPhpPoolError(e)')
    expect(poolFormSource).toContain('applyFieldErrors(info.fieldErrors)')
    expect(poolFormSource).toContain('poolServiceNotRunningText()')
    expect(poolFormTemplate).toContain("t('检测输出')")
  })
})

describe('⑧ 新建站点弹窗（SiteCreateModal）PHP 版本与就地新建 pool', () => {
  it('PHP 版本 + 分组 pool 选择；已装版本为空不渲染并提示；versionSourceAvailable=false 禁用并提示', () => {
    expect(createTemplate).toContain('path="phpVersion"')
    expect(createTemplate).toContain('path="poolName"')
    expect(createModalSource).toContain("t('PHP 站点须选择 PHP 版本')")
    expect(createModalSource).toContain("t('PHP 站点须选择 php-fpm pool')")
    expect(createTemplate).toContain("t('尚未安装 PHP，请先到环境管理安装')")
    expect(createTemplate).toContain("t('PHP 版本清单读取失败，请稍后刷新重试')")
    expect(createTemplate).toContain(':disabled="!versionSourceAvailable || poolsLoading"')
    expect(createTemplate).toContain("t('未检出 php-fpm pool。可以先在下方「新建 pool」，或到服务器上配置 pool 后重试。')")
    expect(createModalSource).toContain('const poolsBlocked = computed')
    expect(createModalSource).toContain('data.versionSourceAvailable !== false')
    expect(createModalSource).toContain('selectablePools.value.some((p) => p.name === form.value.poolName)')
    expect(createModalSource).toContain('phpVersion:')
    expect(createModalSource).toContain("f.type === 'php_fpm' && f.phpVersion !== '' ? f.phpVersion : undefined")
  })

  it('就地新建 pool 入口按条件渲染（已装版本非空）；内嵌表单复用 phpPoolCreate 且不自动提交建站', () => {
    expect(createTemplate).toContain('v-if="canCreateInlinePool"')
    expect(createModalSource).toContain('installedVersions.value.length > 0')
    expect(createModalSource).toContain("form.value.phpVersion !== ''")
    expect(createModalSource).toContain('phpPoolCreate(payload)')
    const inline = fnBody(createModalSource, 'async function submitInlinePool')
    expect(inline).toContain('phpPoolCreate(')
    expect(inline).not.toContain('siteCreate(')
    expect(inline).not.toContain('onSubmit')
    expect(inline).toContain('form.value.poolName = payload.name')
    expect(inline).toContain('form.value.phpVersion = payload.phpVersion')
    expect(inline).toContain('const result = await phpPoolCreate(payload)')
    expect(inline).toContain('poolServiceNotRunningText()')
    expect(inline).toContain('inlinePoolNotice.value = info.message')
    expect(inline).toContain('classifyPhpPoolError(e)')
    expect(createTemplate).toContain('<php-pool-form-fields')
    expect(createTemplate).toContain(':version-locked="true"')
    expect(createTemplate).toContain("t('就地新建 pool')")
    expect(createTemplate).toContain("t('收起新建 pool')")
  })

  it('建站成功/失败既有分流保留；建站失败不回滚已建 pool（无回滚调用）', () => {
    expect(createModalSource).toContain('normalizeSiteDuplicateData(')
    expect(createModalSource).toContain("emit('view-unmanaged')")
    expect(createModalSource).toContain("e.is('SITE_020')")
    expect(createModalSource).not.toContain('phpPoolDelete')
    const submit = createModalSource.slice(createModalSource.indexOf('async function onSubmit'))
    expect(submit.indexOf('siteCreate(')).toBeGreaterThan(-1)
    expect(submit).not.toContain('phpPoolDelete')
  })
})

describe('⑨ 文案 / 样式 / 卫生', () => {
  it('新增源所有 t() 字面量键都在 EN_US_DICT 且英文不含中文', () => {
    const sources = [
      apiSource,
      typesSource,
      indexSource,
      drawerSource,
      poolDrawerSource,
      poolFormSource,
      poolFieldsSource,
      createModalSource,
      metaSource
    ]
    const keys = new Set<string>()
    for (const src of sources) {
      for (const m of src.matchAll(/\bt\(\s*'([^']*)'/g)) {
        keys.add(m[1].split('\\n').join('\n').split('\\t').join('\t'))
      }
    }
    expect(keys.size).toBeGreaterThan(100)
    for (const key of keys) {
      expect(EN_US_DICT[key], `缺少英文词条：${key}`).toBeDefined()
      expect(EN_US_DICT[key]).not.toMatch(/[\u4e00-\u9fff]/)
    }
  })

  it('新增视图无 fetch / storage / 裸 any；样式块仅使用主题变量', () => {
    for (const src of [drawerSource, poolDrawerSource, poolFormSource, poolFieldsSource, createModalSource]) {
      expect(src).not.toMatch(/\bfetch\s*\(/)
      expect(src).not.toMatch(/localStorage|sessionStorage/)
      expect(src).not.toMatch(/(?::\s*any\b|as\s+any\b|<any>)/)
      const style = src.slice(src.indexOf('<style scoped>'))
      expect(style).not.toMatch(/#[0-9a-fA-F]{3,8}\b/)
      expect(style).not.toMatch(/rgba?\(/)
    }
  })
})
