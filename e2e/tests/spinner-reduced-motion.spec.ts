import { test, expect, type Page } from '@playwright/test'
import { login } from './helpers'

/**
 * 加载转圈回归（fix 轮 2026-12-10）：naive 默认加载图标是 SMIL「弧长伸缩」动画
 * （可见弧长 0→79% 循环），任意瞬间截图都是一段弧——用户两次反馈「只显示一半」。
 * App.vue 已在图标插入时摘除 SMIL 节点并按圆周重写为固定缺口（88% 环 + 12% 缺口），
 * 旋转交给容器。本规格在两种动效偏好下断言接管生效：SMIL 清零、缺口比例正确、
 * 确实在旋转，并留下静止截图供人工核对。
 */

const SPIN_SHOT = process.env.SPIN_SHOT_DIR ?? 'E:/Temp/dg-v071/rewrite'

interface Probe {
  smil: number
  ratio: number
  offset: number
  containerH: number
  dbg: string
  name: string
  dur: string
  iter: string
  rotating: boolean
}

async function probe (page: Page): Promise<Probe> {
  const svg = page.locator('.n-spin-container .n-base-loading svg').first()
  await expect(svg).toBeVisible()
  const circleRead = () => svg.evaluate((node) => {
    const circle = node.querySelector('circle')
    if (circle === null) return { smil: node.querySelectorAll('animate, animateTransform').length, ratio: -1, offset: -1, dbg: 'no circle' }
    const cs = getComputedStyle(circle)
    const r = Number(circle.getAttribute('r'))
    const parts = cs.strokeDasharray.split(/[\s,]+/).filter(Boolean).map((p) => Number(p.replace(/[^0-9.]/g, '')))
    const dash = parts[0] ?? 0
    const gap = parts[1] ?? 0
    return {
      smil: node.querySelectorAll('animate, animateTransform').length,
      ratio: dash + gap > 0 ? dash / (dash + gap) : -1,
      offset: Number(cs.strokeDashoffset.replace(/[^0-9.-]/g, '')) || 0,
      dbg: JSON.stringify({
        marker: (node as HTMLElement).dataset?.dgSpin ?? null,
        r: circle.getAttribute('r'),
        attrStyle: circle.getAttribute('style'),
        inline: (circle as SVGCircleElement).style.strokeDasharray,
        comp: cs.strokeDasharray,
        closestBase: (node.closest('.n-base-loading') !== null)
      })
    }
  })
  const container = page.locator('.n-spin-container .n-base-loading__container').first()
  const containerRead = () => container.evaluate((el) => {
    const cs = getComputedStyle(el)
    const wrap = el.closest('.n-spin-container')
    return { name: cs.animationName, dur: cs.animationDuration, iter: cs.animationIterationCount, t: cs.transform, h: wrap === null ? 0 : wrap.getBoundingClientRect().height }
  })
  const a = await circleRead()
  const ca = await containerRead()
  await page.waitForTimeout(200)
  const cb = await containerRead()
  return {
    smil: a.smil,
    ratio: a.ratio,
    offset: a.offset,
    containerH: ca.h,
    dbg: (a as { dbg?: string }).dbg ?? '',
    name: ca.name,
    dur: ca.dur,
    iter: ca.iter,
    rotating: ca.t !== cb.t
  }
}

for (const pref of ['reduce', 'no-preference'] as const) {
  test.describe(`加载转圈（reducedMotion: ${pref}）`, () => {
    test.use({ reducedMotion: pref })

    test('SMIL 接管生效：整环固定缺口且在旋转', async ({ page }) => {
      // 挂起 profile 请求，让页级 n-spin 常驻
      await page.route('**/env/env/profile*', async (route) => {
        await new Promise((r) => setTimeout(r, 9000))
        await route.continue()
      })
      await login(page)
      await page.goto('/env/python')
      const r = await probe(page)
      console.log(`[${pref}] smil=${r.smil} ratio=${r.ratio.toFixed(3)} offset=${r.offset} anim=${r.name} ${r.dur}/${r.iter} rotating=${r.rotating} containerH=${r.containerH.toFixed(0)} dbg=${r.dbg}`)
      expect(r.smil, 'SMIL 节点应已摘除').toBe(0)
      expect(r.ratio, '可见弧应约 88%（0.88±0.02）').toBeGreaterThan(0.86)
      expect(r.ratio).toBeLessThan(0.9)
      expect(r.offset, 'dashoffset 应归零').toBe(0)
      expect(r.name).toBe('rotator')
      expect(r.rotating, '容器应真的在旋转').toBe(true)
      // 塌缩修复：加载占位让容器高度 ≥ 140，转圈不再被滚动容器裁成半弧
      expect(r.containerH, '加载态容器应有最小高度（不塌缩）').toBeGreaterThanOrEqual(140)
      // 转圈永远在旋转：包围盒随旋转变化，按某一刻的盒子裁剪会把环裁掉一部分。
      // 以容器中心为基准取一个固定的大方框，整环任何旋转相位都在框内。
      const box = await page.locator('.n-spin-container .n-base-loading').first().boundingBox()
      if (box !== null) {
        const cx = box.x + box.width / 2
        const cy = box.y + box.height / 2
        const half = Math.max(box.width, box.height)
        await page.screenshot({
          path: `${SPIN_SHOT}/spinner-still-${pref}.png`,
          clip: { x: cx - half, y: cy - half, width: half * 2, height: half * 2 }
        })
      }
    })
  })
}
