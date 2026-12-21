/**
 * v0.8.1 B3 site-mgmt 前端（PageSpec site-mgmt v1.8；api-site-mgmt.md v3.6）：
 * ① api 层：siteSecurityHeaders items 模式 / siteTls / siteMigrateConfig / certExport（blob）
 * ② 类型与纯函数：多 Web 服务器探测与能力矩阵、SITE_027~032 / CERT_011 错误映射
 * ③ 安全响应头逐项自定义：四项白名单校验 / 手工配置保留 / items 载荷 / 结果 toast / 字段级错误
 * ④ TLS 与 OCSP：表单初始化 / 套件预设与 custom 校验 / 提交载荷 / OCSP 前置原因映射
 * ⑤ 配置迁移：SITE_031 八 reason / SITE_032 / warnings；证书导出 CERT_011 三 reason
 * ⑥ 列表页：Web 服务器列 / 后端摘要 / 空态三态 / 能力矩阵 / 迁移入口
 * ⑦ 新建弹窗：Web 服务器选择 / 类型过滤 / 提交与错误
 * ⑧ 详情 Drawer：9 Card / 安全头逐项 / TLS 与 OCSP / Apache·Caddy 灰态 / readonly 负空间
 * ⑨ 证书页与部署解除弹窗：导出证书 / 引用站点后端标注
 * ⑩ 文案 i18n 与源码卫生
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import apiSource from '@/api/site.ts?raw'
import typesSource from '@/types/site.ts?raw'
import indexSource from '../index.vue?raw'
import drawerSource from '../components/SiteDetailDrawer.vue?raw'
import createSource from '../components/SiteCreateModal.vue?raw'
import migrateSource from '../components/SiteMigrateModal.vue?raw'
import certPageSource from '../certificates/index.vue?raw'
import deployModalSource from '../certificates/components/CertDeployModal.vue?raw'
import undeployModalSource from '../certificates/components/CertUndeployModal.vue?raw'
import metaSource from '../webServerMeta.ts?raw'
import { EN_US_DICT } from '@/i18n/locales/en-US'
import { ApiError } from '@/api/http'
import { siteActionError } from '../errors'
import {
  buildTlsRequest,
  certExportErrorText,
  cipherPresetText,
  emptyTlsFormErrors,
  hasTlsFormErrors,
  migrationFailedView,
  migrationRejectText,
  migrationWarningText,
  ocspPrereqText,
  orderedTlsProtocols,
  protocolsSourceText,
  securityHeaderFieldErrors,
  securityHeaderFormFromDetail,
  securityHeaderItemsOf,
  securityHeaderPayload,
  securityHeadersSaveToast,
  tlsFieldErrors,
  tlsFormFromState,
  validateSecurityHeaderRows,
  validateTlsForm
} from '../webServerMeta'
import {
  allBackendsUnavailable,
  defaultCapabilities,
  hasCapability,
  nginxUnavailableOthersAvailable,
  normalizeWebServer,
  siteWebServerOf,
  webServerCapabilities,
  webServerReasonText,
  webServerStatusTooltip,
  webServersOrFallback
} from '@/types/site'
import type { SiteSecurityHeaders, TlsState, WebServerStatus } from '@/types/site'
import { siteMigrateConfig, siteSecurityHeaders, siteTls } from '@/api/site'

function templateOf(src: string): string {
  return src.slice(src.indexOf('<template>')).replace(/<!--[\s\S]*?-->/g, '')
}

const indexTemplate = templateOf(indexSource)
const drawerTemplate = templateOf(drawerSource)
const createTemplate = templateOf(createSource)
const migrateTemplate = templateOf(migrateSource)

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

function wsStatus(over: Partial<WebServerStatus> & { type: WebServerStatus['type'] }): WebServerStatus {
  return {
    available: true,
    reason: null,
    version: '1.0',
    configRoot: '/etc',
    capabilities: defaultCapabilities(over.type),
    ...over
  }
}

describe('① api 层（v3.6）', () => {
  it('siteSecurityHeaders 走 items 模式；siteTls / siteMigrateConfig POST；certExport 走 GET blob', () => {
    expect(apiSource).toContain("'/sites/site/security-headers'")
    expect(apiSource).toContain('body: { siteId, items }')
    expect(apiSource).toContain("'/sites/site/tls'")
    expect(apiSource).toContain("'/sites/site/migrate-config'")
    expect(apiSource).toContain("'/sites/cert/export'")
    expect(apiSource).toContain("downloadFile('/sites/cert/export', { certId })")
    expect(apiSource).toContain("`${primaryDomain}-cert-bundle.zip`")
  })

  it('运行时：items 请求体 / siteTls 载荷 / migrate-config 载荷', async () => {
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
    const items = [
      { name: 'Strict-Transport-Security', value: 'max-age=31536000', enabled: true },
      { name: 'X-Content-Type-Options', value: 'nosniff', enabled: false }
    ]
    await siteSecurityHeaders('a.conf#0', items)
    await siteTls({
      siteId: 'a.conf#0',
      protocols: ['tls12', 'tls13'],
      cipherPreset: 'custom',
      cipherString: 'ECDHE-ECDSA-AES128-GCM-SHA256',
      ocspStapling: true
    })
    await siteMigrateConfig('a.conf#0')
    expect(calls.map((c) => c.url)).toEqual([
      '/sites/site/security-headers',
      '/sites/site/tls',
      '/sites/site/migrate-config'
    ])
    expect(calls.map((c) => c.method)).toEqual(['POST', 'POST', 'POST'])
    expect(calls[0].body).toEqual({ siteId: 'a.conf#0', items })
    expect(calls[1].body).toEqual({
      siteId: 'a.conf#0',
      protocols: ['tls12', 'tls13'],
      cipherPreset: 'custom',
      cipherString: 'ECDHE-ECDSA-AES128-GCM-SHA256',
      ocspStapling: true
    })
    expect(calls[2].body).toEqual({ siteId: 'a.conf#0' })
  })
})

describe('② 多 Web 服务器类型 / 探测与能力矩阵', () => {
  it('normalizeWebServer / siteWebServerOf 缺省按 nginx；webServersOrFallback 三项固定序', () => {
    expect(normalizeWebServer('apache')).toBe('apache')
    expect(normalizeWebServer('caddy')).toBe('caddy')
    expect(normalizeWebServer('bogus')).toBe('nginx')
    expect(siteWebServerOf({ webServer: 'caddy' })).toBe('caddy')
    expect(siteWebServerOf({})).toBe('nginx')
    const fallback = webServersOrFallback(undefined, true)
    expect(fallback.map((w) => w.type)).toEqual(['nginx', 'apache', 'caddy'])
    expect(fallback[0].available).toBe(true)
    expect(fallback[1].available).toBe(false)
    expect(fallback[1].reason).toBe('binary_missing')
  })

  it('defaultCapabilities / webServerCapabilities / hasCapability（nginx 全能力；Apache·Caddy 仅片段能力）', () => {
    expect(defaultCapabilities('nginx').migrate).toBe(true)
    expect(defaultCapabilities('nginx').source_edit).toBe(true)
    const apache = defaultCapabilities('apache')
    expect(apache.static).toBe(true)
    expect(apache.proxy_update).toBe(true)
    expect(apache.cert_deploy).toBe(true)
    expect(apache.delete).toBe(true)
    expect(apache.php_fpm).toBe(false)
    expect(apache.source_edit).toBe(false)
    expect(apache.security_headers).toBe(false)
    expect(apache.tls).toBe(false)
    expect(apache.log_tail).toBe(false)
    expect(apache.migrate).toBe(false)
    const list = [wsStatus({ type: 'apache', capabilities: { static: true, source_edit: true } })]
    const caps = webServerCapabilities(list, 'apache')
    expect(hasCapability(caps, 'static')).toBe(true)
    expect(hasCapability(caps, 'source_edit')).toBe(true)
    expect(hasCapability(caps, 'tls')).toBe(false)
    // list 未含该后端 → 回退默认矩阵
    expect(webServerCapabilities(list, 'nginx').migrate).toBe(true)
  })

  it('空态三态判定 / 不可用原因映射 / 摘要 tooltip', () => {
    expect(allBackendsUnavailable([], false)).toBe(true)
    expect(allBackendsUnavailable([], true)).toBe(false)
    expect(
      allBackendsUnavailable(
        [
          wsStatus({ type: 'nginx', available: false, reason: 'binary_missing' }),
          wsStatus({ type: 'apache', available: false, reason: 'config_root_missing' }),
          wsStatus({ type: 'caddy', available: false, reason: 'binary_missing' })
        ],
        false
      )
    ).toBe(true)
    expect(
      nginxUnavailableOthersAvailable(
        [
          wsStatus({ type: 'nginx', available: false }),
          wsStatus({ type: 'apache', available: true })
        ],
        false
      )
    ).toBe(true)
    expect(nginxUnavailableOthersAvailable([], true)).toBe(false)
    expect(webServerReasonText('binary_missing')).toBe('未找到可执行文件')
    expect(webServerReasonText('config_root_missing')).toBe('配置目录不存在')
    expect(webServerReasonText('fragment_dir_not_included')).toBe('主配置未包含面板片段目录')
    expect(webServerReasonText('weird')).toBe('weird')
    const ok = webServerStatusTooltip(wsStatus({ type: 'nginx', version: '1.26.0', configRoot: '/etc/nginx' }))
    expect(ok).toContain('1.26.0')
    expect(ok).toContain('/etc/nginx')
    const bad = webServerStatusTooltip(wsStatus({ type: 'apache', available: false, reason: 'fragment_dir_not_included' }))
    expect(bad).toContain('主配置未包含面板片段目录')
    expect(bad).toContain('sites.apache_bin')
  })
})

describe('③ 安全响应头逐项自定义（纯函数）', () => {
  const sh = (items?: SiteSecurityHeaders['items']): SiteSecurityHeaders => ({
    enabled: false,
    panelManaged: false,
    items
  })

  it('securityHeaderItemsOf：四项固定顺序；缺 items 时按 HSTS 状态兜底不虚构其余项', () => {
    const items = securityHeaderItemsOf(sh())
    expect(items.map((i) => i.name)).toEqual([
      'Strict-Transport-Security',
      'X-Content-Type-Options',
      'X-Frame-Options',
      'Referrer-Policy'
    ])
    expect(items.every((i) => !i.enabled && i.value === null)).toBe(true)
    const legacy = securityHeaderItemsOf({ enabled: true, panelManaged: true })
    expect(legacy[0].enabled).toBe(true)
    expect(legacy[0].value).toBe('max-age=31536000')
  })

  it('表单行：value=null 取默认值展示；手工配置行（managed=false 且有值）锁定', () => {
    const rows = securityHeaderFormFromDetail(
      sh([
        { name: 'Strict-Transport-Security', value: 'max-age=63072000', enabled: true, managed: true },
        { name: 'X-Content-Type-Options', value: 'nosniff', enabled: true, managed: false },
        { name: 'X-Frame-Options', value: null, enabled: false, managed: false },
        { name: 'Referrer-Policy', value: null, enabled: false, managed: false }
      ])
    )
    expect(rows[0]).toMatchObject({ enabled: true, value: 'max-age=63072000', manual: false })
    expect(rows[1]).toMatchObject({ enabled: true, value: 'nosniff', manual: true })
    expect(rows[2].value).toBe('SAMEORIGIN')
    expect(rows[2].manual).toBe(false)
    expect(rows[3].value).toBe('strict-origin-when-cross-origin')
  })

  it('校验：HSTS 正则 / 白名单 / 非空 / 长度 / 控制字符；手工行跳过', () => {
    const rows = securityHeaderFormFromDetail(sh())
    expect(validateSecurityHeaderRows(rows).rows).toEqual({})
    rows[0].value = 'max-age='
    expect(validateSecurityHeaderRows(rows).rows['Strict-Transport-Security']).toBeDefined()
    rows[0].value = 'max-age=31536000; includeSubDomains; preload'
    expect(validateSecurityHeaderRows(rows).rows['Strict-Transport-Security']).toBeUndefined()
    rows[1].value = 'nosniff-x'
    expect(validateSecurityHeaderRows(rows).rows['X-Content-Type-Options']).toBeDefined()
    rows[1].value = 'nosniff'
    rows[2].value = 'ALLOW'
    expect(validateSecurityHeaderRows(rows).rows['X-Frame-Options']).toBeDefined()
    rows[2].value = 'DENY'
    rows[3].value = 'bad-policy'
    expect(validateSecurityHeaderRows(rows).rows['Referrer-Policy']).toBeDefined()
    rows[3].value = 'no-referrer'
    expect(validateSecurityHeaderRows(rows).rows).toEqual({})
    rows[3].value = 'x'.repeat(257)
    expect(validateSecurityHeaderRows(rows).rows['Referrer-Policy']).toContain('256')
    rows[3].value = 'a\nb'
    expect(validateSecurityHeaderRows(rows).rows['Referrer-Policy']).toContain('控制字符')
    rows[3].value = ''
    expect(validateSecurityHeaderRows(rows).rows['Referrer-Policy']).toContain('不能为空')
    const manual = securityHeaderFormFromDetail(
      sh([
        { name: 'Strict-Transport-Security', value: 'custom-hsts', enabled: true, managed: false },
        { name: 'X-Content-Type-Options', value: null, enabled: false, managed: false },
        { name: 'X-Frame-Options', value: null, enabled: false, managed: false },
        { name: 'Referrer-Policy', value: null, enabled: false, managed: false }
      ])
    )
    expect(validateSecurityHeaderRows(manual).rows).toEqual({})
  })

  it('提交载荷：手工行原样回传；禁用行仍带合法默认值；toast 汇总；字段定位', () => {
    const rows = securityHeaderFormFromDetail(
      sh([
        { name: 'Strict-Transport-Security', value: 'custom', enabled: true, managed: false },
        { name: 'X-Content-Type-Options', value: 'nosniff', enabled: true, managed: true },
        { name: 'X-Frame-Options', value: null, enabled: false, managed: false },
        { name: 'Referrer-Policy', value: null, enabled: false, managed: false }
      ])
    )
    const payload = securityHeaderPayload(rows)
    expect(payload[0]).toEqual({ name: 'Strict-Transport-Security', value: 'custom', enabled: true })
    expect(payload[1]).toEqual({ name: 'X-Content-Type-Options', value: 'nosniff', enabled: true })
    expect(payload[2]).toEqual({ name: 'X-Frame-Options', value: 'SAMEORIGIN', enabled: false })
    expect(payload[3].value).toBe('strict-origin-when-cross-origin')

    expect(
      securityHeadersSaveToast({
        siteId: 'a#0',
        enabled: false,
        applied: [],
        removed: [],
        kept: []
      })
    ).toBe('未检测到变化')
    const toast = securityHeadersSaveToast({
      siteId: 'a#0',
      enabled: true,
      applied: ['Strict-Transport-Security'],
      updated: ['X-Frame-Options'],
      removed: ['Referrer-Policy'],
      kept: ['X-Content-Type-Options']
    })
    expect(toast).toContain('安全响应头已保存')
    expect(toast).toContain('新增 1 项')
    expect(toast).toContain('更新 1 项')
    expect(toast).toContain('移除 1 项')
    expect(toast).toContain('手工编写的 X-Content-Type-Options 已保留')
    expect(
      securityHeadersSaveToast({ siteId: 'a', enabled: false, applied: [], removed: [], kept: ['X'] })
    ).toContain('手工编写的 X 已保留')

    const fe = securityHeaderFieldErrors(
      { fields: [{ field: 'items[0].value', message: 'bad value' }] },
      rows
    )
    expect(fe.rows['Strict-Transport-Security']).toBe('bad value')
    const gen = securityHeaderFieldErrors({ fields: [{ field: 'items', message: 'other' }] }, rows)
    expect(gen.general).toBe('other')
  })
})

describe('④ TLS 与 OCSP（纯函数）', () => {
  const tls: TlsState = {
    supported: true,
    https: true,
    protocols: ['tls13', 'tls12'],
    protocolsSource: 'panel',
    cipherPreset: 'modern',
    cipherString: 'ECDHE',
    ocspStapling: {
      enabled: true,
      verify: true,
      trustedCertificate: '/etc/ssl/a.pem',
      resolverConfigured: false
    }
  }

  it('表单初始化与协议固定序；config 套件预设沿用', () => {
    const form = tlsFormFromState(tls)
    expect(form.protocols).toEqual(['tls12', 'tls13'])
    expect(form.cipherPreset).toBe('modern')
    expect(form.ocspStapling).toBe(true)
    expect(orderedTlsProtocols(['tls13', 'tls12'])).toEqual(['tls12', 'tls13'])
    const config = tlsFormFromState({ ...tls, cipherPreset: 'config', cipherString: 'CUSTOM' })
    expect(config.cipherPreset).toBe('config')
    expect(cipherPresetText('config')).toBe('沿用配置文件（未改动）')
    expect(protocolsSourceText('panel')).toBe('由面板设置')
    expect(protocolsSourceText('config')).toBe('配置文件中手工设置')
    expect(protocolsSourceText('default')).toBe('未显式配置（nginx 默认）')
  })

  it('校验：协议至少一项；custom 非空且符合字符集（≤512）', () => {
    expect(hasTlsFormErrors(validateTlsForm(tlsFormFromState(tls)))).toBe(false)
    expect(validateTlsForm({ ...tlsFormFromState(tls), protocols: [] }).protocols).toBe(
      '至少保留一个 TLS 版本'
    )
    expect(validateTlsForm({ ...tlsFormFromState(tls), cipherPreset: 'custom', cipherString: '  ' }).cipherString).toContain('不能为空')
    expect(validateTlsForm({ ...tlsFormFromState(tls), cipherPreset: 'custom', cipherString: 'A;B' }).cipherString).toBeDefined()
    expect(validateTlsForm({ ...tlsFormFromState(tls), cipherPreset: 'custom', cipherString: 'x'.repeat(513) }).cipherString).toBeDefined()
    expect(
      validateTlsForm({
        ...tlsFormFromState(tls),
        cipherPreset: 'custom',
        cipherString: 'ECDHE-ECDSA-AES128-GCM-SHA256:!aNULL'
      }).cipherString
    ).toBeNull()
  })

  it('提交载荷：protocols 恒提交（tls12 在前）；config 省略 cipherPreset；custom 带 cipherString；ocspStapling 恒提交', () => {
    const base = buildTlsRequest('a#0', tlsFormFromState(tls))
    expect(base).toEqual({
      siteId: 'a#0',
      protocols: ['tls12', 'tls13'],
      cipherPreset: 'modern',
      ocspStapling: true
    })
    const config = buildTlsRequest('a#0', {
      ...tlsFormFromState(tls),
      cipherPreset: 'config',
      ocspStapling: false
    })
    expect(config.cipherPreset).toBeUndefined()
    expect(config.cipherString).toBeUndefined()
    expect(config.ocspStapling).toBe(false)
    const custom = buildTlsRequest('a#0', {
      ...tlsFormFromState(tls),
      cipherPreset: 'custom',
      cipherString: ' ECDHE-AES ',
      protocols: ['tls13']
    })
    expect(custom.cipherPreset).toBe('custom')
    expect(custom.cipherString).toBe('ECDHE-AES')
    expect(custom.protocols).toEqual(['tls13'])
    expect(emptyTlsFormErrors()).toEqual({ protocols: null, cipherPreset: null, cipherString: null })
    expect(tlsFieldErrors({ fields: [{ field: 'cipherString', message: 'bad' }] }).cipherString).toBe('bad')
  })

  it('OCSP 前置原因映射（data.hint 优先）', () => {
    expect(ocspPrereqText({ reason: 'no_certificate' })).toBe('该站点未配置证书')
    expect(ocspPrereqText({ reason: 'cert_unreadable' })).toBe('证书文件不可读或无法解析')
    expect(ocspPrereqText({ reason: 'chain_incomplete' })).toContain('完整证书链')
    expect(ocspPrereqText({ reason: 'no_resolver' })).toBe('未找到可用的 DNS 服务器，无法开启 OCSP 装订')
    expect(ocspPrereqText({ reason: 'no_certificate', hint: '服务端提示' })).toBe('服务端提示')
    expect(ocspPrereqText({})).toBe('开启 OCSP 装订的前置条件不满足')
  })
})

describe('⑤ 错误映射与配置迁移 / 证书导出（纯函数）', () => {
  it('siteActionError 覆盖 SITE_027~032 / CERT_011（自然语言映射）', () => {
    expect(siteActionError(new ApiError('SITE_027', 'x', { reason: 'no_https' }))?.text).toBe(
      '该站点未启用 HTTPS，无法配置 TLS 或开启 OCSP 装订'
    )
    expect(siteActionError(new ApiError('SITE_028', 'x', { reason: 'no_resolver' }))?.text).toContain('DNS')
    expect(
      siteActionError(new ApiError('SITE_029', 'x', { backend: 'apache', capability: 'security_headers' }))?.text
    ).toBe('当前 Web 服务器（Apache）不支持该功能')
    expect(siteActionError(new ApiError('SITE_030', 'x', { reason: 'binary_missing' }))?.text).toContain(
      '未找到可执行文件'
    )
    expect(
      siteActionError(new ApiError('SITE_031', 'x', { reason: 'already_loaded' }))?.text
    ).toContain('已被 nginx 加载')
    expect(
      siteActionError(new ApiError('SITE_032', 'x', { reason: 'move_failed' }))?.text
    ).toContain('原配置仍在原位置')
    expect(
      siteActionError(new ApiError('CERT_011', 'x', { reason: 'imported_key_missing' }))?.text
    ).toContain('私钥文件')
  })

  it('SITE_031 八 reason 映射；SITE_032 失败视图；warnings；CERT_011 三 reason', () => {
    expect(migrationRejectText({ reason: 'unsupported_backend' })).toContain('不支持迁移')
    expect(migrationRejectText({ reason: 'coverage_not_ok' })).toContain('加载提示')
    expect(migrationRejectText({ reason: 'already_loaded' })).toContain('无需迁移')
    expect(migrationRejectText({ reason: 'panel_owned' })).toContain('面板自有')
    expect(
      migrationRejectText({
        reason: 'file_shared',
        otherSites: [{ siteId: 'a#1', serverNames: ['b.example.com'] }]
      })
    ).toContain('b.example.com')
    expect(
      migrationRejectText({ reason: 'no_writable_dir', mainConf: '/etc/nginx/nginx.conf' })
    ).toContain('/etc/nginx/nginx.conf')
    expect(migrationRejectText({ reason: 'same_dir' })).toContain('无需迁移')
    expect(migrationRejectText({ reason: 'target_exists', toFile: '/etc/nginx/conf.d/a.conf' })).toContain(
      '/etc/nginx/conf.d/a.conf'
    )
    expect(migrationRejectText({ reason: 'unknown' })).toContain('未做任何修改')
    expect(migrationFailedView({ reason: 'move_failed' })).toEqual({
      text: '配置文件移动失败，原配置仍在原位置',
      rollbackFailed: false
    })
    const rb = migrationFailedView({
      reason: 'rollback_failed',
      fromFile: '/a.conf',
      toFile: '/b.conf'
    })
    expect(rb.rollbackFailed).toBe(true)
    expect(rb.text).toContain('/a.conf')
    expect(rb.text).toContain('/b.conf')
    expect(migrationFailedView({ reason: 'backup_failed' }).text).toContain('写前快照失败')
    expect(migrationWarningText('cert_ref_remap_failed', 'x')).toContain('证书部署关系记录同步未完成')
    expect(migrationWarningText('other', 'server message')).toBe('server message')
    expect(migrationWarningText('other', '')).toBeNull()
    expect(certExportErrorText({ reason: 'acme_material_missing' })).toBe('找不到证书或私钥文件，无法导出')
    expect(certExportErrorText({ reason: 'imported_key_missing' })).toContain('私钥文件')
    expect(certExportErrorText({ reason: 'read_failed' })).toContain('1MiB')
    expect(certExportErrorText({})).toBe('证书或私钥文件不可用，无法导出')
  })
})

describe('⑥ 列表页：Web 服务器列 / 后端摘要 / 空态三态 / 能力矩阵 / 迁移入口', () => {
  it('Web 服务器列 + 后端探测摘要 tag（固定序 nginx / Apache / Caddy）', () => {
    expect(indexSource).toContain("title: t('Web 服务器')")
    expect(indexSource).toContain('siteWebServerOf(row)')
    expect(indexSource).toContain('webServersOrFallback(store.webServers, store.nginxAvailable)')
    expect(indexTemplate).toContain('v-for="ws in backendList"')
    expect(indexTemplate).toContain('webServerStatusTooltip(ws)')
    expect(indexSource).toContain('webServerStatusTooltip')
  })

  it('空态三态：全不可用空态 / nginx 不可用但 Apache·Caddy 可用提示条 / 正常', () => {
    expect(indexTemplate).toContain('v-if="store.loaded && allDown"')
    expect(indexTemplate).toContain("t('未检出可用的 Web 服务器（nginx / Apache / Caddy），无可接管站点')")
    expect(indexTemplate).toContain('backendReasonsText')
    expect(indexTemplate).toContain('v-if="store.loaded && nginxDownOthersUp"')
    expect(indexTemplate).toContain("t('未检出 nginx：nginx 站点暂不可查看与管理，nginx 专属功能不可用；Apache/Caddy 站点可正常管理')")
    expect(indexTemplate).toContain('<template v-if="!allDown">')
    expect(indexSource).toContain('allBackendsUnavailable(store.webServers, store.nginxAvailable)')
    expect(indexSource).toContain('nginxUnavailableOthersAvailable(store.webServers, store.nginxAvailable)')
    expect(indexSource).toContain('nginxAvailableNow')
  })

  it('能力矩阵约束入口；nginx 且 loaded=false 行出现「迁移到已加载目录」', () => {
    expect(indexSource).toContain("hasCapability(rowCaps, 'source_edit')")
    expect(indexSource).toContain("hasCapability(rowCaps, 'log_tail')")
    expect(indexSource).toContain("siteWebServerOf(row) === 'nginx' && row.loaded === false")
    expect(indexSource).toContain("{ key: 'migrate', label: t('迁移到已加载目录') }")
    expect(indexSource).toContain("if (key === 'migrate') openMigrate(row)")
    expect(indexTemplate).toContain('<site-migrate-modal')
    expect(indexTemplate).toContain('@fatal-error="onMigrateFatal"')
    expect(indexTemplate).toContain('migrateFatal')
    expect(indexSource).toContain("t('迁移到已加载目录')")
  })

  it('加载提示补迁移入口说明（types 层 coverageAlert advice）', () => {
    expect(typesSource).toContain('单站点独占一个配置文件时，也可在行操作「更多 ▼ › 迁移到已加载目录」一键迁移')
  })
})

describe('⑦ 新建站点弹窗：Web 服务器选择与类型过滤', () => {
  it('Web 服务器字段（默认 nginx；不可用禁用 + 原因 tooltip；建站后不可更换）', () => {
    expect(createTemplate).toContain("t('Web 服务器')")
    expect(createTemplate).toContain("t('建站后不能更换 Web 服务器')")
    expect(createSource).toContain("webServer: 'nginx'")
    expect(createSource).toContain('backendOptions')
    expect(createSource).toContain('disabled: !ws.available')
    expect(createSource).toContain('renderBackendLabel')
    expect(createSource).toContain('webServerReasonText(status.reason)')
  })

  it('Apache/Caddy 仅 static / reverse_proxy；切换后端自动改回 static 并提示', () => {
    expect(createSource).toContain("disabled: v === 'php_fpm' && !phpSupported.value")
    expect(createSource).toContain("t('当前 Web 服务器不支持 PHP 站点')")
    expect(createSource).toContain('() => form.value.webServer')
    expect(createSource).toContain("form.value.type = 'static'")
    expect(createSource).toContain("t('当前 Web 服务器不支持 PHP 站点，站点类型已切换为静态站点')")
  })

  it('提交带 webServer；成功 toast 追加写入目录；SITE_005 后端标注；SITE_030 刷新列表', () => {
    expect(createSource).toContain('webServer: f.webServer')
    expect(createSource).toContain("t('，已写入 {dir}'")
    expect(createSource).toContain("t('（该站点由 {backend} 提供）'")
    expect(createSource).toContain("e.is('SITE_030')")
    expect(createSource).toContain("emit('refresh-list')")
    expect(createSource).toContain('normalizeSiteDuplicateData(')
  })
})

describe('⑧ 详情 Drawer：9 Card / 安全头逐项 / TLS 与 OCSP / 能力矩阵', () => {
  it('Drawer 标题 Web 服务器 tag；基本信息只读 Web 服务器 + 仅 nginx 可编辑；反代按能力编辑', () => {
    expect(drawerTemplate).toContain('dictItem(WEB_SERVER, webServer).tag')
    expect(drawerTemplate).toContain("t('Web 服务器')")
    expect(drawerTemplate).toContain("t('建站后不可修改')")
    expect(drawerTemplate).toContain('v-if="canBasicEdit && !editingInfo"')
    expect(drawerSource).toContain("hasCapability(caps.value, 'basic_edit')")
    expect(drawerTemplate).toContain('v-if="canProxyEdit && !editingProxy"')
    expect(drawerSource).toContain("hasCapability(caps.value, 'proxy_update')")
  })

  it('安全响应头 Card：四项逐项（开关 + 取值控件）、手工配置保留禁用、HSTS 需 HTTPS、保存走 items', () => {
    expect(drawerTemplate).toContain(":title=\"t('安全响应头')\"")
    expect(drawerTemplate).toContain('v-for="row in shRows"')
    expect(drawerTemplate).toContain('securityHeaderLabel(row.name)')
    expect(drawerTemplate).toContain("t('手工配置（保留）')")
    expect(drawerTemplate).toContain("t('检测到手工编写的同名响应头，面板不会修改或移除它')")
    expect(drawerTemplate).toContain('securityHeaderControl(row.name)')
    expect(drawerTemplate).toContain('shSelectOptions(row.name)')
    expect(drawerTemplate).toContain("t('该站点未启用 HTTPS，无法开启 HSTS')")
    expect(drawerTemplate).toContain("t('保存安全响应头')")
    expect(drawerSource).toContain('validateSecurityHeaderRows(shRows.value)')
    expect(drawerSource).toContain('siteSecurityHeaders(siteId, securityHeaderPayload(shRows.value))')
    expect(drawerSource).toContain('securityHeadersSaveToast(data)')
    expect(drawerSource).toContain('securityHeaderFieldErrors(e.data, shRows.value)')
    expect(drawerTemplate).toContain("t('当前 Web 服务器不支持安全响应头设置')")
  })

  it('TLS 与 OCSP Card：仅 nginx 且已启用 HTTPS；协议/套件/OCSP 控件与只读呈现；SITE_027/028', () => {
    expect(drawerTemplate).toContain(":title=\"t('TLS 与 OCSP')\"")
    expect(drawerTemplate).toContain("t('当前 Web 服务器不支持 TLS 与 OCSP 设置')")
    expect(drawerTemplate).toContain('该站点未启用 HTTPS，无法配置 TLS 或开启 OCSP 装订；请先在证书页部署证书并启用 443 ssl 监听')
    expect(drawerSource).toContain('tlsRaw')
    expect(drawerTemplate).toContain('v-for="p in TLS_PROTOCOL_ORDER"')
    expect(drawerTemplate).toContain('onProtocolToggle(p, v)')
    expect(drawerTemplate).toContain('onCipherPresetChange(v)')
    expect(drawerTemplate).toContain('tlsCipherOptions')
    expect(drawerTemplate).toContain('onOcspToggle(v)')
    expect(drawerTemplate).toContain('ocspSummaryText')
    expect(drawerTemplate).toContain("t('保存 TLS 与 OCSP 设置')")
    expect(drawerSource).toContain('siteTls(buildTlsRequest(siteId, tlsForm.value))')
    expect(drawerSource).toContain("t('TLS 与 OCSP 设置已保存并生效')")
    expect(drawerSource).toContain("e.is('SITE_027')")
    expect(drawerSource).toContain("e.is('SITE_028')")
    expect(drawerSource).toContain('ocspPrereqText(e.data)')
    expect(drawerSource).toContain('tlsFieldErrors(e.data)')
    expect(drawerTemplate).toContain('readonlyTlsProtocolsText')
    expect(drawerTemplate).toContain('readonlyCipherText')
    expect(drawerTemplate).toContain('tlsProtocolsSourceHint(tlsRaw.protocolsSource)')
    expect(drawerSource).toContain("t('至少保留一个 TLS 版本')")
  })

  it('readonly 负空间与 Apache/Caddy 灰态/不渲染；PHP/location/Raw/日志按能力隐藏或灰态', () => {
    expect(drawerSource).toContain('v-else class="sh-rows"')
    expect(drawerSource).toContain('v-else-if="tlsRaw === null"')
    expect(drawerTemplate).toContain('v-if="!isNginx"')
    expect(drawerTemplate).toContain("t('当前 Web 服务器不支持查看日志')")
    expect(drawerTemplate).toContain('v-if="phpCardVisible"')
    expect(drawerSource).toContain('if (d === null || !isNginx.value) return false')
    expect(drawerTemplate).toContain('<n-card v-if="isNginx" size="small" :title="t(\'location 清单\')">')
    expect(drawerTemplate).toContain('<n-card v-if="isNginx" size="small" :title="t(\'Raw 未识别指令块\')">')
    expect(drawerSource).toContain('writeBusy')
    expect(drawerSource).toContain('tlsSaving.value')
  })
})

describe('⑨ 配置迁移弹窗 / 证书导出', () => {
  it('迁移弹窗：说明文案 + 确认迁移 → siteMigrateConfig；SITE_031 / 032 / 003 / 004 分流', () => {
    expect(migrateTemplate).toContain("t('迁移配置到已加载目录 · {domain}', { domain: primaryDomain })")
    expect(migrateSource).toContain('该站点的配置文件当前所在目录没有被 nginx 加载，修改后不会生效')
    expect(migrateSource).toContain('仅支持独占一个配置文件的站点')
    expect(migrateTemplate).toContain("t('确认迁移')")
    expect(migrateSource).toContain('siteMigrateConfig(siteId)')
    expect(migrateSource).toContain("t('已迁移到 {dir}，配置已生效', { dir: data.targetDir })")
    expect(migrateSource).toContain("t('站点标识已更新，列表将按新标识管理')")
    expect(migrateSource).toContain('migrationWarningText(w.kind, w.message)')
    expect(migrateSource).toContain("e.is('SITE_031')")
    expect(migrateSource).toContain('migrationRejectText(e.data)')
    expect(migrateSource).toContain("e.is('SITE_032')")
    expect(migrateSource).toContain('migrationFailedView(e.data)')
    expect(migrateSource).toContain("emit('fatal-error', view.text)")
    expect(migrateSource).toContain("e.is('SITE_003')")
    expect(migrateSource).toContain("e.is('SITE_004')")
    expect(migrateSource).toContain("t('配置文件已迁移到新位置，但 nginx 重载失败')")
    expect(migrateSource).toContain('await nginxReload()')
    expect(migrateTemplate).toContain(':title="t(\'迁移未完成，配置已恢复原位\')"')
    expect(migrateSource).toContain('sitesStore.setMigratingSiteId(siteId)')
    expect(migrateSource).toContain("e.is('SITE_013')")
    expect(migrateSource).toContain("e.is('SITE_002')")
  })

  it('证书导出（仅非 pending、admin）：私钥提醒确认框、blob 下载、CERT_011/001 分流、只读无入口', () => {
    expect(certPageSource).toContain("row.status !== 'pending'")
    expect(certPageSource).toContain("t('导出证书')")
    expect(certPageSource).toContain('导出包包含证书与私钥（fullchain.pem / privkey.pem / meta.json），请妥善保管，不要通过不安全的渠道传输。')
    expect(certPageSource).toContain('onExportCert(row)')
    expect(certPageSource).toContain('certExport(row.id, row.primaryDomain)')
    expect(certPageSource).toContain("t('已导出证书包（含私钥，请妥善保管）')")
    expect(certPageSource).toContain("e.is('CERT_011')")
    expect(certPageSource).toContain('certExportErrorText(e.data)')
    expect(certPageSource).toContain("e.is('CERT_001')")
    expect(certPageSource).toContain("t('证书不存在，请刷新后重试')")
    expect(certPageSource).toContain('certsStore.setExportingId(row.id)')
    // 导出按钮位于 admin 操作列内（readonly 不渲染）
    const adminIdx = certPageSource.indexOf('if (authStore.isAdmin)')
    expect(certPageSource.lastIndexOf('导出证书')).toBeGreaterThan(adminIdx)
  })

  it('引用站点 tooltip 与部署/解除弹窗选项附 Web 服务器标注', () => {
    expect(certPageSource).toContain("t('{sites}（{siteId} · {backend}）'")
    expect(certPageSource).toContain('dictItem(WEB_SERVER, normalizeWebServer(s.webServer)).label')
    expect(undeployModalSource).toContain("t('{sites}（{siteId} · {backend}）'")
    expect(deployModalSource).toContain('siteWebServerOf(s)')
    expect(deployModalSource).toContain("t('已部署并生效')")
  })
})

describe('⑩ 文案 i18n 与源码卫生', () => {
  it('新增/修改源所有 t() 字面量键都在 EN_US_DICT 且英文不含中文', () => {
    const sources = [
      apiSource,
      typesSource,
      indexSource,
      drawerSource,
      createSource,
      migrateSource,
      certPageSource,
      deployModalSource,
      undeployModalSource,
      metaSource
    ]
    const keys = new Set<string>()
    for (const src of sources) {
      for (const m of src.matchAll(/\bt\(\s*'([^']*)'/g)) {
        keys.add(m[1].split('\\n').join('\n').split('\\t').join('\t'))
      }
    }
    expect(keys.size).toBeGreaterThan(200)
    for (const key of keys) {
      expect(EN_US_DICT[key], `缺少英文词条：${key}`).toBeDefined()
      expect(EN_US_DICT[key]).not.toMatch(/[\u4e00-\u9fff]/)
    }
  })

  it('新增/修改视图无 fetch / storage / 裸 any；样式块无写死色值', () => {
    const views = [indexSource, drawerSource, createSource, migrateSource, certPageSource, deployModalSource, undeployModalSource]
    for (const src of views) {
      expect(src).not.toMatch(/\bfetch\s*\(/)
      expect(src).not.toMatch(/localStorage|sessionStorage/)
      expect(src).not.toMatch(/(?::\s*any\b|as\s+any\b|<any>)/)
    }
    for (const src of [drawerSource, migrateSource, certPageSource, deployModalSource, undeployModalSource]) {
      const styleIdx = src.indexOf('<style scoped>')
      if (styleIdx < 0) continue
      const style = src.slice(styleIdx)
      expect(style).not.toMatch(/#[0-9a-fA-F]{3,8}\b/)
      expect(style).not.toMatch(/rgba?\(/)
    }
  })
})
