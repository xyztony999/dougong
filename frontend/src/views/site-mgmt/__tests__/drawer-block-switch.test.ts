/**
 * v0.7.0 site-mgmt 详情抽屉「server 块级切换」测试（源码断言，remove-entry.test.ts 先例）——
 * PageSpec 4.4「v1.1 聚合条目」与「块级切换边界（2026-12-01 代码对齐补记）」五条边界逐条
 * 断言在代码里真实落地，缺任一环即失败：
 *
 *   ① 清单区仅在 blocks>1 渲染、单块条目不渲染；「当前块」初值=打开抽屉时传入的 siteId
 *      （列表行=组内首块；列表页展开块清单点击某块=该块）
 *   ② 切换块只重发 detail 与日志（GET 读操作，零写请求），且请求参数为所选块 siteId
 *   ③ 抽屉内全部按 siteId 寻址的操作（启停 / 基本信息编辑 / 反代更新 / 安全响应头开关 /
 *      源码编辑 / 终点动作 / 日志定位）均取所选块 siteId——不再写死 blocks[0]
 *   ④ 顶部启停开关呈现所选块的 enabled（取 blocks[] 对应项，非组级聚合值），成功后按
 *      响应 siteId 回写该块并通知宿主刷新列表
 *   ⑤ 写请求进行中禁用切换（writeBusy 汇总四个在途态）
 *   ⑥ 迟到响应按 siteId 比对丢弃（detail 与 logTail 双通道）
 *   ⑦ readonly：无开关（只读 tag 呈现所选块状态）；清单区两角色可见可切换
 *   ⑧ 列表页展开的块清单行可点击 → 打开抽屉并定位到该块
 *
 * 证书 Card 呈现所选块证书引用（块级状态），不再取组级「组内最优」聚合值。
 * 纯函数行为级测试（currentBlockOf / applyToggleResult）在 types/__tests__/site.test.ts。
 */
import { describe, expect, it } from 'vitest'
import drawerSource from '../components/SiteDetailDrawer.vue?raw'
import paneSource from '../index.vue?raw'
import typesSource from '@/types/site.ts?raw'

/** 取源码中某函数 / computed 体（从 function 定义或 const x = computed( 起，
 * 到下一个顶层 function / 结尾） */
function bodyOf(src: string, name: string): string {
  const start = src.search(new RegExp(`(?:async )?function ${name}\\(|const ${name} = computed\\(`))
  expect(start, `缺少函数或计算属性 ${name}`).toBeGreaterThanOrEqual(0)
  const rest = src.slice(start + 1)
  const next = rest.search(/\n(?:export )?(?:async )?function \w+\(/)
  return next === -1 ? src.slice(start) : src.slice(start, start + 1 + next)
}

/** 全部按 siteId 寻址的写接口（切换块等读操作路径不得触达其中任何一个） */
const WRITE_API_RE =
  /siteEnable\(|siteDisable\(|siteUpdate\(|proxyUpdate\(|siteSecurityHeaders\(|siteDelete\(|siteUnmanage\(|siteManage\(/

describe('① 清单区渲染边界与「当前块」初值', () => {
  it('清单区仅在 blocks>1 渲染（单块条目不渲染）', () => {
    expect(drawerSource).toContain('<div v-if="detail.blocks.length > 1" class="block-picker">')
  })

  it('当前块初值=打开抽屉时传入的 siteId；打开是全新装载（清上一份 detail）', () => {
    const watch = drawerSource.slice(drawerSource.indexOf('watch([show, () => props.siteId]'))
    expect(watch).toContain('currentSiteId.value = props.siteId')
    expect(watch).toContain('detail.value = null')
  })

  it('列表行打开定位组内首块（openDetail 的 blocks[0] 属列表语义，非抽屉写死）', () => {
    const open = bodyOf(paneSource, 'openDetail')
    expect(open).toContain('row.blocks[0]?.siteId ?? null')
  })
})

describe('② 切换块=纯读操作', () => {
  it('选中态先行，随后重发 detail 与日志；函数体内零写请求', () => {
    const sel = bodyOf(drawerSource, 'selectBlock')
    expect(sel).toContain('currentSiteId.value = siteId')
    expect(sel).toContain('void loadDetail()')
    expect(sel).toContain('void loadLog()')
    expect(sel).not.toMatch(WRITE_API_RE)
  })

  it('detail 请求参数为所选块 siteId（currentSiteId）', () => {
    const load = bodyOf(drawerSource, 'loadDetail')
    expect(load).toContain('const siteId = currentSiteId.value')
    expect(load).toContain('fetchSiteDetail(siteId)')
  })
})

describe('③ 全部写操作作用于所选块 siteId', () => {
  it.each([
    ['启停', 'onToggle'],
    ['基本信息编辑', 'submitInfoEdit'],
    ['反代更新', 'submitProxyEdit'],
    ['安全响应头开关', 'onSecurityHeaders'],
    ['源码编辑跳转', 'goSource'],
    ['终点动作（删除/移出管理）', 'emitRemove'],
    ['日志定位', 'loadLog']
  ])('%s（%s）取 currentSiteId', (_name, fn) => {
    expect(bodyOf(drawerSource, fn)).toContain('currentSiteId.value')
  })

  it('抽屉内不再出现 blocks[0]（写死聚合组首块的旧寻址已全部移除）', () => {
    expect(drawerSource).not.toContain('blocks[0]')
  })

  it('证书 Card 呈现所选块证书引用（块级状态），不再取组级聚合值', () => {
    const certCard = drawerSource.slice(
      drawerSource.indexOf(":title=\"t('证书')\""),
      drawerSource.indexOf(":title=\"t('安全响应头')\"")
    )
    expect(certCard).toContain('currentBlock.certRef')
    expect(certCard).toContain('currentBlock.certId')
    expect(certCard).not.toMatch(/detail\.certRef|detail\.certId|detail\.certStatus/)
  })
})

describe('④ 开关呈现所选块 enabled，成功按响应 siteId 回写', () => {
  it('开关值与确认动作均取 currentBlock（blocks[] 对应项），不再读组级 detail.enabled', () => {
    expect(drawerSource).toContain("@positive-click=\"onToggle(currentBlock.enabled !== 'enabled')\"")
    expect(drawerSource).toMatch(/:value="currentBlock\.enabled === 'enabled'"/)
    expect(drawerSource).not.toMatch(/detail\.enabled !== 'enabled'|:value="detail\.enabled/)
    // readonly 只读 tag 同口径（呈现所选块状态）
    expect(bodyOf(drawerSource, 'currentEnabledDict')).toContain('currentBlock.value.enabled')
  })

  it('启停写请求带所选块 siteId；成功后 applyToggleResult 按响应 siteId 回写并刷新列表', () => {
    const fn = bodyOf(drawerSource, 'onToggle')
    expect(fn).toContain('const siteId = currentSiteId.value')
    expect(fn).toMatch(/await siteEnable\(siteId\)|await siteDisable\(siteId\)/)
    expect(fn).toContain('applyToggleResult(detail.value, data)')
    expect(fn).toContain("emit('list-changed')")
    // 回写按块寻址的纯函数在 types 层（行为级测试见 types/__tests__/site.test.ts）
    expect(typesSource).toContain('export function applyToggleResult')
  })
})

describe('⑤⑥ 写请求进行中禁用切换 / 迟到响应丢弃', () => {
  it('writeBusy 汇总四个在途写态；清单行切换在其间禁用', () => {
    expect(bodyOf(drawerSource, 'writeBusy')).toContain(
      'toggling.value || infoSaving.value || proxySaving.value || shToggling.value'
    )
    const sel = bodyOf(drawerSource, 'selectBlock')
    expect(sel).toContain('if (writeBusy.value) return')
    expect(drawerSource).toContain("'block-picker__row--busy': writeBusy")
  })

  it('detail 与 logTail 迟到响应均按 siteId 比对丢弃', () => {
    expect(bodyOf(drawerSource, 'loadDetail')).toContain('currentSiteId.value !== siteId')
    expect(bodyOf(drawerSource, 'loadLog')).toContain('currentSiteId.value !== siteId')
  })
})

describe('⑦ readonly 视角', () => {
  it('启停开关仅 admin 渲染；readonly 呈现所选块状态的只读 tag', () => {
    expect(drawerSource).toMatch(
      /<n-popconfirm\s+v-if="authStore\.isAdmin && currentBlock !== null"/
    )
    expect(drawerSource).toMatch(/v-else-if="currentEnabledDict !== null"/)
  })

  it('清单区不在角色门控内（两角色可见可切换，查看类）', () => {
    const picker = drawerSource.slice(
      drawerSource.indexOf('class="block-picker"'),
      drawerSource.indexOf('<!-- Card 1')
    )
    expect(picker).not.toContain('authStore.isAdmin')
    expect(picker).toContain('@click="selectBlock(b.siteId)"')
  })
})

describe('⑧ 列表页展开块清单：点击某块打开抽屉并定位到该块', () => {
  it('块行可点击 → openDetailBySiteId(b.siteId)', () => {
    expect(paneSource).toMatch(/class: 'block-row block-row--clickable'/)
    expect(paneSource).toMatch(/onClick: \(\) => openDetailBySiteId\(b\.siteId\)/)
  })

  it('openDetailBySiteId 置抽屉 siteId 并打开（watch 将其落为当前块初值）', () => {
    const fn = bodyOf(paneSource, 'openDetailBySiteId')
    expect(fn).toContain('drawerSiteId.value = siteId')
    expect(fn).toContain('drawerShow.value = true')
  })
})
