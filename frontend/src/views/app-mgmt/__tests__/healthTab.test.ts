/**
 * v0.7 app-mgmt 健康检查入口可达性测试（源码断言 + 纯函数行为级）——
 * 逐环断言「触发 → 弹层 → Action → 端点」在代码里真实连通：
 *
 *   ① api 层：appHealthSave = POST /app/app/health；appLogGet 路径订正 /app/log/tail
 *     （v1.6 M2 三段式，旧路径 /app/log 不留）
 *   ② 列表「健康」列：位于「自启」列之后；dict colorTag + tooltip；两角色可见
 *     （readonly 同数据，tooltip 指路不同）
 *   ③ 运维抽屉「健康检查」页签：仅 admin 渲染；当前状态区 + 配置表单（预填）
 *   ④ 「保存并检查」：前端预校验不过不发请求；保存后响应 health 直更 + 列表刷新一次
 *   ⑤ 「关闭健康检查」：NPopconfirm 二次确认（触发按钮只开气泡）；确认后 url=null
 *   ⑥ 预校验纯函数行为级：本机地址白名单、间隔与状态码取值域
 *   ⑦ 文案卫生：无「探活」等内部术语、无感叹号、错误码不进用户面
 */
import { describe, expect, it } from 'vitest'
import paneSource from '../AppProjectsPane.vue?raw'
import metaSource from '../healthMeta.ts?raw'
import apiSource from '@/api/app.ts?raw'
import {
  HEALTH_EXPECTED_STATUS_DEFAULT,
  HEALTH_INTERVAL_DEFAULT,
  healthFieldKey,
  healthTooltip,
  validateHealthExpectedStatus,
  validateHealthInterval,
  validateHealthUrl
} from '../healthMeta'
import type { AppHealthView } from '@/types/app'

function templateOf(src: string): string {
  return src.slice(src.indexOf('<template>')).replace(/<!--[\s\S]*?-->/g, '')
}

const paneTemplate = templateOf(paneSource)

function healthOf(patch: Partial<AppHealthView>): AppHealthView {
  return {
    enabled: true,
    url: 'http://127.0.0.1:8000/health',
    intervalSeconds: 30,
    expectedStatus: 200,
    status: 'healthy',
    checkedAt: '2026-11-30T02:03:04Z',
    detail: null,
    latencyMs: 12,
    ...patch
  }
}

describe('① api 层（v1.6 路径订正 + health 端点）', () => {
  it('appLogGet = GET /app/log/tail；两段式旧路径 /app/log 不留（前后端同版本发布）', () => {
    expect(apiSource).toContain("'/app/log/tail'")
    expect(apiSource).not.toContain("'\/app\/log'")
    expect(apiSource).not.toContain('`/app/log?')
  })

  it('appHealthSave = POST /app/app/health（S7 头注释 17 Action）', () => {
    expect(apiSource).toContain("'/app/app/health'")
    const fn = apiSource.slice(apiSource.indexOf('export function appHealthSave'))
    expect(fn).toContain("method: 'POST'")
    expect(apiSource).toContain('17 Action')
  })
})

describe('② 列表「健康」列（C6：两角色可见，只读同数据）', () => {
  it('健康列位于「自启」列之后、「依赖」列之前（PageSpec 列序）', () => {
    const autoIdx = paneSource.indexOf("title: t('开机自启')")
    const healthIdx = paneSource.indexOf("title: t('健康')")
    const depsIdx = paneSource.indexOf("title: t('依赖')")
    expect(autoIdx).toBeGreaterThan(-1)
    expect(healthIdx).toBeGreaterThan(autoIdx)
    expect(healthIdx).toBeLessThan(depsIdx)
  })

  it('列渲染不按 isAdmin 守卫（readonly 同等可见）；配色与文案走 dict（不硬编码）', () => {
    const col = paneSource.slice(paneSource.indexOf("title: t('健康')"), paneSource.indexOf("title: t('依赖')"))
    expect(col).toContain('healthTagType(r.health.status)')
    expect(col).toContain('APP_HEALTH_STATUS')
    // isAdmin 只作为 tooltip 的角色参数出现（未配置时指路文案不同），不做渲染守卫
    expect(col).not.toContain('if (!isAdmin')
    expect(col).toContain('healthTooltip(r.health, isAdmin.value)')
  })

  it('tooltip 内容源 healthTooltip（最近检查/耗时/原因/间隔；未配置按角色指路）', () => {
    const col = paneSource.slice(paneSource.indexOf("title: t('健康')"), paneSource.indexOf("title: t('依赖')"))
    expect(col).toContain('healthTooltip(r.health, isAdmin.value)')
    expect(metaSource).toContain('未配置健康检查——到运维抽屉「健康检查」页签设置')
    expect(metaSource).toContain('未配置健康检查，如需配置请联系管理员')
  })
})

describe('③ 运维抽屉「健康检查」页签（admin 专属；readonly 负空间）', () => {
  it('页签仅 isAdmin 渲染（v-if="isAdmin"）；配置/关闭为变更类，readonly 不渲染', () => {
    const idx = paneTemplate.indexOf('name="health"')
    expect(idx).toBeGreaterThan(-1)
    const seg = paneTemplate.slice(Math.max(0, idx - 200), idx)
    expect(seg).toContain('v-if="isAdmin"')
  })

  it('页签含当前状态区与配置表单三字段（健康地址/检查间隔/期望状态码）', () => {
    expect(paneTemplate).toContain('尚未配置健康检查。填写下方表单后点「保存并检查」。')
    expect(paneTemplate).toContain('http://127.0.0.1:8000/health')
    expect(paneTemplate).toContain(":label=\"t('检查间隔（秒）')\"")
    expect(paneTemplate).toContain(":label=\"t('期望状态码')\"")
    expect(paneTemplate).toContain('应用自己提供的健康检查地址，只能填本机地址（端口不限）')
  })

  it('异常时状态区说明「面板只做检查，不会自动重启应用」（⚠️A14 只检查不处置）', () => {
    expect(paneTemplate).toContain('healthUnhealthyNote()')
    expect(metaSource).toContain('面板只做检查，不会自动重启应用')
  })
})

describe('④ 「保存并检查」（预校验→保存→响应直更→列表刷新一次）', () => {
  it('前端预校验不过不发请求；错误落在对应字段下方', () => {
    const fn = paneSource.slice(paneSource.indexOf('async function submitHealth'))
    expect(fn.indexOf('if (Object.keys(errs).length > 0) return')).toBeGreaterThan(-1)
    expect(fn.indexOf('if (Object.keys(errs).length > 0) return')).toBeLessThan(fn.indexOf('appHealthSave('))
    expect(fn).toContain('validateHealthUrl')
    expect(fn).toContain('validateHealthInterval')
    expect(fn).toContain('validateHealthExpectedStatus')
  })

  it('保存成功后状态区以响应 health 直更 + 列表写后刷新一次（仅此一次非轮询）', () => {
    const fn = paneSource.slice(paneSource.indexOf('async function submitHealth'))
    expect(fn).toContain('healthView.value = out.health')
    expect(fn).toContain('await refresh()')
    expect(fn).toContain('已保存，当前状态：{status}')
  })

  it('APP_017 按 data.field 定位内联显示 data.reason（其余走 errText 通道）', () => {
    const fn = paneSource.slice(paneSource.indexOf('function applyHealthError'))
    expect(fn).toContain("e.is('APP_017')")
    expect(fn).toContain('healthFieldKey(data?.field)')
    expect(fn).toContain('data?.reason')
  })

  it('打开页签按应用当前健康配置预填（间隔/状态码缺省 30/200）', () => {
    const fn = paneSource.slice(paneSource.indexOf('function prefillHealth'))
    expect(fn).toContain('hv?.intervalSeconds ?? HEALTH_INTERVAL_DEFAULT')
    expect(fn).toContain('hv?.expectedStatus ?? HEALTH_EXPECTED_STATUS_DEFAULT')
    expect(HEALTH_INTERVAL_DEFAULT).toBe(30)
    expect(HEALTH_EXPECTED_STATUS_DEFAULT).toBe(200)
  })
})

describe('⑤ 「关闭健康检查」（二次确认，确认类按钮不自带执行）', () => {
  it('NPopconfirm 包裹触发按钮，确认（positive-click）才执行 disableHealth', () => {
    const idx = paneTemplate.indexOf("t('关闭健康检查')")
    expect(idx).toBeGreaterThan(-1)
    const seg = paneTemplate.slice(Math.max(0, idx - 700), idx + 300)
    expect(seg).toContain('<NPopconfirm')
    expect(seg).toContain('@positive-click="disableHealth"')
    expect(paneTemplate).toContain('关闭后将不再检查这个应用的健康状态，列表中显示「未知」。')
  })

  it('disableHealth 提交 url=null（关闭健康检查）；成功后列表刷新', () => {
    const fn = paneSource.slice(paneSource.indexOf('async function disableHealth'))
    expect(fn).toContain('url: null')
    expect(fn).toContain('已关闭健康检查')
    expect(fn).toContain('await refresh()')
  })

  it('「关闭健康检查」仅已配置（healthEnabled）时渲染', () => {
    const idx = paneTemplate.indexOf("t('关闭健康检查')")
    const seg = paneTemplate.slice(Math.max(0, idx - 700), idx)
    expect(seg).toContain('v-if="healthEnabled"')
  })
})

describe('⑥ 预校验纯函数行为级（api D-21 前端同源收窄）', () => {
  it('健康地址：必填、http/https 开头、主机限本机环回（端口不限）', () => {
    expect(validateHealthUrl('')).toBe('请填写健康地址')
    expect(validateHealthUrl('   ')).toBe('请填写健康地址')
    expect(validateHealthUrl('ftp://127.0.0.1/x')).toContain('http:// 或 https://')
    expect(validateHealthUrl('127.0.0.1:8000/health')).toContain('http:// 或 https://')
    expect(validateHealthUrl('http://169.254.169.254/latest/meta-data')).toContain('只能填本机地址')
    expect(validateHealthUrl('http://example.com/health')).toContain('只能填本机地址')
    expect(validateHealthUrl('http://10.0.0.5:9000/health')).toContain('只能填本机地址')
    expect(validateHealthUrl('http://127.0.0.1:8000/health')).toBeNull()
    expect(validateHealthUrl('https://localhost/api/health?x=1')).toBeNull()
    expect(validateHealthUrl('http://[::1]:9000/healthz')).toBeNull()
  })

  it('检查间隔：10~3600 秒越界拦截', () => {
    expect(validateHealthInterval(null)).toContain('请填写检查间隔')
    expect(validateHealthInterval(9)).toContain('须在 10~3600 秒之间')
    expect(validateHealthInterval(3601)).toContain('须在 10~3600 秒之间')
    expect(validateHealthInterval(10)).toBeNull()
    expect(validateHealthInterval(3600)).toBeNull()
  })

  it('期望状态码：100~599 越界拦截', () => {
    expect(validateHealthExpectedStatus(null)).toContain('请填写期望状态码')
    expect(validateHealthExpectedStatus(99)).toContain('须在 100~599 之间')
    expect(validateHealthExpectedStatus(600)).toContain('须在 100~599 之间')
    expect(validateHealthExpectedStatus(100)).toBeNull()
    expect(validateHealthExpectedStatus(599)).toBeNull()
  })

  it('healthFieldKey 只认三个契约字段；tooltip 按状态/配置分情形', () => {
    expect(healthFieldKey('url')).toBe('url')
    expect(healthFieldKey('intervalSeconds')).toBe('intervalSeconds')
    expect(healthFieldKey('expectedStatus')).toBe('expectedStatus')
    expect(healthFieldKey('other')).toBeNull()

    // 未配置：admin 指路运维抽屉、readonly 指路联系管理员
    expect(healthTooltip(healthOf({ enabled: false }), true)).toContain('健康检查」页签设置')
    expect(healthTooltip(healthOf({ enabled: false }), false)).toContain('请联系管理员')
    // 已配置但尚无结论：等待第一次检查
    expect(healthTooltip(healthOf({ checkedAt: null }), true)).toBe('已配置，等待第一次检查')
    // 已配置有结论：最近检查 + 耗时 + 间隔；异常时附原因
    const healthy = healthTooltip(healthOf({}), true)
    expect(healthy).toContain('最近检查')
    expect(healthy).toContain('耗时 12 ms')
    expect(healthy).toContain('每 30 秒检查一次')
    const unhealthy = healthTooltip(healthOf({ status: 'unhealthy', detail: '返回 503' }), true)
    expect(unhealthy).toContain('原因：返回 503')
    expect(healthTooltip(null, true)).toBe('健康状态未能读取')
  })
})

describe('⑦ 文案卫生（ER-04）', () => {
  it('健康相关用户可见文案无「探活」等内部术语、无感叹号、无错误码字样', () => {
    const healthSeg = paneTemplate.slice(paneTemplate.indexOf('name="health"'))
    expect(healthSeg).not.toContain('探活')
    expect(healthSeg).not.toContain('SSRF')
    expect(healthSeg).not.toContain('APP_017')
    expect(paneTemplate.includes('！')).toBe(false)
    expect(metaSource.includes('！')).toBe(false)
  })
})
