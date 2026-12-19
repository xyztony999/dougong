/**
 * 控制室视觉轮（v0.7.1，2026-12-09）env-mgmt 重做测试——源码断言（沿 envV07.test.ts 先例）。
 *
 * 守住两处事故的修复与规格 4.1/4.2 的结构：
 *   ① 详情头（修过亮）：.hero 为 surface-1 实底 + 1px line + 10px 圆角，
 *     不含 color-mix 渐变填底、不依赖 Naive 组件底色变量（事故根因）；
 *     结构=logo48 / 名称 20px 650 / meta chips（版本等宽+状态点+自启）/ 右侧动作组；
 *     「版本」页签升级提示=warn 语义 chip + 一行说明。
 *   ② 清单卡（修重叠）：无 .rail 彩色边条；固定四行区且版本行独立于标题行
 *     （版本 chip 等宽 + 升级 warning chip 永不与标题同行）；网格 minmax(320px,1fr) gap16；
 *     卡片 hover 只提亮 border 不换底；状态点+文字成对、运行态 3px 环。
 */
import { describe, expect, it } from 'vitest'
import indexSource from '../index.vue?raw'
import detailSource from '../detail.vue?raw'

/** 取 <style> 里某选择器的规则块（selector { … \n}） */
function cssRule(src: string, selector: string): string {
  const start = src.indexOf(`${selector} {`)
  expect(start, `缺少 ${selector} 规则`).toBeGreaterThanOrEqual(0)
  const end = src.indexOf('\n}', start)
  expect(end, `${selector} 规则未闭合`).toBeGreaterThan(start)
  return src.slice(start, end + 2)
}

describe('① detail.vue 详情头（规格 4.2：修过亮）', () => {
  const hero = cssRule(detailSource, '.hero')

  it('.hero 不含 color-mix 渐变填底、不依赖组件底色变量（事故根因双禁）', () => {
    expect(hero).not.toContain('color-mix')
    expect(hero).not.toContain('--n-color')
    expect(hero).not.toContain('linear-gradient')
    expect(detailSource).not.toContain('--n-color')
  })

  it('.hero=surface-1 实底 + 1px line + 10px 圆角', () => {
    expect(hero).toContain('background: var(--dg-surface-1)')
    expect(hero).toContain('border: 1px solid var(--dg-line)')
    expect(hero).toContain('border-radius: 10px')
  })

  it('结构：logo 48 / 名称 20px 650 text-1 / meta=版本等宽 chip+状态点 chip+自启 chip / 右侧动作组', () => {
    expect(detailSource).toContain('<env-logo :env-type="envType" :size="48" />')
    const h1 = cssRule(detailSource, '.hero-text h1')
    expect(h1).toContain('font-size: 20px')
    expect(h1).toContain('font-weight: 650')
    expect(h1).toContain('color: var(--dg-text-1)')
    // meta 行三 chip：版本（等宽）+ 状态（点+文字成对）+ 自启
    expect(detailSource).toContain('<span class="chip mono" :title="item.version ?? \'\'">')
    const metaSeg = detailSource.slice(
      detailSource.indexOf('<div class="hero-meta">'),
      detailSource.indexOf('<div v-if="authStore.isAdmin" class="hero-actions">')
    )
    expect(metaSeg).toContain('<span class="dot" :class="item.serviceRunning ? \'on\' : \'off\'"></span>')
    expect(metaSeg).toContain("{{ item.serviceEnabled ? t('自启开') : t('自公关') }}")
    expect(detailSource).toContain('class="hero-actions"')
  })

  it('「版本」页签升级提示=warn 语义 chip（版本号等宽）+ 一行说明', () => {
    expect(detailSource).toContain('<span class="chip warn mono">')
    expect(detailSource).toContain("{{ versionsMeta.latest ? t('有新版本可升：{version}', { version: versionsMeta.latest }) : t('有新版本可升') }}")
    expect(detailSource).toContain('检测基于本机包索引，升级会先刷新索引')
    const warnChip = cssRule(detailSource, '.chip.warn')
    expect(warnChip).toContain('color-mix(in srgb, var(--dg-warn) 12%, transparent)')
    expect(warnChip).toContain('color: var(--dg-warn)')
  })

  it('状态点规则：7px 圆点，运行态外加 3px run 14% 环（规格 §3）', () => {
    const dot = cssRule(detailSource, '.dot')
    expect(dot).toContain('width: 7px')
    expect(dot).toContain('background: var(--dg-idle)')
    const dotOn = cssRule(detailSource, '.dot.on')
    expect(dotOn).toContain('background: var(--dg-run)')
    expect(dotOn).toContain('box-shadow: 0 0 0 3px color-mix(in srgb, var(--dg-run) 14%, transparent)')
  })
})

describe('② index.vue 清单卡（规格 4.1：修重叠）', () => {
  it('无 .rail 彩色边条、无厂商色铺底（ENV_ACCENT 不再进列表页）', () => {
    expect(indexSource).not.toContain('rail')
    expect(indexSource).not.toContain('ENV_ACCENT')
    expect(indexSource).not.toContain('--env-accent')
    const tile = cssRule(indexSource, '.env-tile')
    expect(tile).toContain('background: var(--dg-surface-1)')
    expect(tile).toContain('border: 1px solid var(--dg-line)')
    expect(tile).toContain('border-radius: 10px')
  })

  it('网格 repeat(auto-fill, minmax(320px, 1fr))、gap 16', () => {
    const grid = cssRule(indexSource, '.grid')
    expect(grid).toContain('repeat(auto-fill, minmax(320px, 1fr))')
    expect(grid).toContain('gap: 16px')
  })

  it('hover 只提亮 border，不整卡换底（规格 §3）', () => {
    const hover = cssRule(indexSource, '.env-tile.clickable:hover')
    expect(hover).toContain('border-color: color-mix(in srgb, var(--dg-primary) 35%, var(--dg-line))')
    expect(hover).not.toContain('background')
  })

  it('固定四行区且顺序正确：标题行 → 描述 → 版本行 → 动作行', () => {
    const iHead = indexSource.indexOf('<div class="tile-head">')
    const iDesc = indexSource.indexOf('<div class="env-desc">')
    const iVer = indexSource.indexOf('<div class="tile-ver">')
    const iFoot = indexSource.indexOf('<div class="tile-foot"')
    expect(iHead).toBeGreaterThan(-1)
    expect(iHead).toBeLessThan(iDesc)
    expect(iDesc).toBeLessThan(iVer)
    expect(iVer).toBeLessThan(iFoot)
  })

  it('版本 chip 与升级 chip 只在版本行，永不在标题行（重叠修复的结构保证）', () => {
    const headSeg = indexSource.slice(
      indexSource.indexOf('<div class="tile-head">'),
      indexSource.indexOf('<div class="env-desc">')
    )
    expect(headSeg).not.toContain('installedText')
    expect(headSeg).not.toContain('有新版本可升')
    const verSeg = indexSource.slice(
      indexSource.indexOf('<div class="tile-ver">'),
      indexSource.indexOf('<div class="tile-foot"')
    )
    expect(verSeg).toContain('installedText(item).text')
    expect(verSeg).toContain('有新版本可升')
    expect(verSeg).toContain(':title="upgradeMark(item)?.title"')
    // 版本类 chip 文字等宽（等宽字体走主题令牌 --dg-font-mono）
    expect(indexSource).toContain("if (t === 'success') return 'run mono'")
    const mono = cssRule(indexSource, '.chip.mono')
    expect(mono).toContain('var(--dg-font-mono)')
  })

  it('标题行=logo+名称单行 ellipsis+右侧状态点组（flex 不压缩、点+文字成对）', () => {
    expect(indexSource).toContain('<env-logo :env-type="item.envType" :size="40" />')
    const name = cssRule(indexSource, '.env-name')
    expect(name).toContain('text-overflow: ellipsis')
    expect(name).toContain('white-space: nowrap')
    expect(name).toContain('min-width: 0')
    const status = cssRule(indexSource, '.tile-status')
    expect(status).toContain('flex: none')
    expect(indexSource).toContain('<span class="dot" :class="dotClass(item)"></span>')
    expect(indexSource).toContain("{{ item.serviceRunning ? t('运行中') : t('已停止') }}")
    // 描述 2 行截断
    const desc = cssRule(indexSource, '.env-desc')
    expect(desc).toContain('-webkit-line-clamp: 2')
    expect(desc).toContain('color: var(--dg-text-2)')
  })

  it('任务进行中：状态点换 warn + 「任务进行中」chip（规格 4.1）', () => {
    expect(indexSource).toContain("if (item.runningTaskId !== null) return 'task'")
    expect(indexSource).toContain("<span v-if=\"item.runningTaskId !== null\" class=\"chip warn\">{{ t('任务进行中') }}</span>")
    expect(cssRule(indexSource, '.dot.task')).toContain('background: var(--dg-warn)')
  })
})
