/**
 * 控制室视觉轮（v0.7.1，2026-12-09）主题令牌测试——源码断言 + 模块导入，沿全仓先例不引 DOM 库。
 *
 * 守住三件事：
 *   ① theme.ts 是设计唯一事实源：DG_CSS_VARS 暗/亮两套键齐全、逐值等于规格令牌表
 *     （visual-theme-control-room-2026-12-09.md §2）；Naive themeOverrides 与令牌同源
 *     （primary=钢青族、success/warning/error=run/warn/stop、表面三阶、accent-nav 仅导航）。
 *   ② App.vue 按当前主题把 --dg-* 写到 documentElement，且 prefers-color-scheme 跟随
 *     机制不破坏（暗色一等公民，运行期系统切换即时生效）。
 *   ③ 视图层硬编码色清扫归零（规格 §6）：views/components/layouts 里
 *     grep `#[0-9a-fA-F]{6}|rgba?\(` 只允许 EnvLogo.vue 的厂商字形配色表命中。
 */
import { readdirSync, readFileSync, statSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'
import { DG_CSS_VARS, darkThemeOverrides, lightThemeOverrides } from '@/theme'
import appSource from '@/App.vue?raw'
import appearanceSource from '@/appearance.ts?raw'

const SRC = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

/* ---------------- ① 令牌表 ---------------- */

/** 规格 §2 令牌表逐值（暗=主设计） */
const SPEC_DARK: Record<string, string> = {
  '--dg-surface-0': '#14181D',
  '--dg-surface-1': '#1B2129',
  '--dg-surface-2': '#232B35',
  '--dg-surface-3': 'rgba(230,235,242,0.06)',
  '--dg-line': '#2A323D',
  '--dg-text-1': '#E6EBF2',
  '--dg-text-2': '#9AA7B4',
  '--dg-text-3': '#6B7885',
  '--dg-run': '#3FBF8F',
  '--dg-warn': '#E0A458',
  '--dg-stop': '#D96A5B',
  '--dg-idle': '#6B7885',
  '--dg-primary': '#86AECB',
  '--dg-primary-hover': '#9BBDD6',
  '--dg-primary-pressed': '#6F97B4',
  '--dg-accent-nav': '#C4553B'
}

/** 规格 §2 令牌表逐值（亮=镜像） */
const SPEC_LIGHT: Record<string, string> = {
  '--dg-surface-0': '#F2F4F6',
  '--dg-surface-1': '#FFFFFF',
  '--dg-surface-2': '#F7F9FB',
  '--dg-surface-3': 'rgba(23,34,46,0.05)',
  '--dg-line': '#DCE2E8',
  '--dg-text-1': '#17222E',
  '--dg-text-2': '#5A6875',
  '--dg-text-3': '#8A96A3',
  '--dg-run': '#1F8F63',
  '--dg-warn': '#B4762A',
  '--dg-stop': '#C04A3B',
  '--dg-idle': '#8A96A3',
  '--dg-primary': '#27455F',
  '--dg-primary-hover': '#33566F',
  '--dg-primary-pressed': '#1D3648',
  '--dg-accent-nav': '#C4553B'
}

const norm = (v: string): string => v.replace(/\s+/g, '').toLowerCase()

/** 相对亮度（0..1）：用于断言派生色没有饱和成白/黑 */
const lum = (hex: string): number => {
  const h = hex.replace('#', '')
  const [r, g, b] = [0, 2, 4].map((i) => parseInt(h.slice(i, i + 2), 16) / 255)
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

describe('① DG_CSS_VARS：暗/亮两套键齐全、逐值落实规格令牌表', () => {
  it('两套键集相同且等于规格 16 令牌', () => {
    const keys = Object.keys(SPEC_DARK).sort()
    expect(Object.keys(DG_CSS_VARS.dark).sort()).toEqual(keys)
    expect(Object.keys(DG_CSS_VARS.light).sort()).toEqual(keys)
    expect(keys).toHaveLength(16)
  })

  it('暗色（主设计）逐值等于规格', () => {
    for (const [k, v] of Object.entries(SPEC_DARK)) {
      expect(norm(DG_CSS_VARS.dark[k] ?? ''), k).toBe(norm(v))
    }
  })

  it('亮色（镜像）逐值等于规格；accent-nav 两套同值（唯一重彩不分明暗）', () => {
    for (const [k, v] of Object.entries(SPEC_LIGHT)) {
      expect(norm(DG_CSS_VARS.light[k] ?? ''), k).toBe(norm(v))
    }
    expect(DG_CSS_VARS.light['--dg-accent-nav']).toBe(DG_CSS_VARS.dark['--dg-accent-nav'])
  })
})

describe('① Naive themeOverrides 与令牌同源（规格 §2 映射）', () => {
  const dark = darkThemeOverrides.common!
  const light = lightThemeOverrides.common!

  it('primary=钢青族 / success=run / warning=warn / error=stop（两套）', () => {
    expect(dark.primaryColor).toBe(SPEC_DARK['--dg-primary'])
    expect(dark.primaryColorHover).toBe(SPEC_DARK['--dg-primary-hover'])
    expect(dark.primaryColorPressed).toBe(SPEC_DARK['--dg-primary-pressed'])
    expect(dark.successColor).toBe(SPEC_DARK['--dg-run'])
    expect(dark.warningColor).toBe(SPEC_DARK['--dg-warn'])
    expect(dark.errorColor).toBe(SPEC_DARK['--dg-stop'])
    expect(light.primaryColor).toBe(SPEC_LIGHT['--dg-primary'])
    expect(light.successColor).toBe(SPEC_LIGHT['--dg-run'])
    expect(light.warningColor).toBe(SPEC_LIGHT['--dg-warn'])
    expect(light.errorColor).toBe(SPEC_LIGHT['--dg-stop'])
  })

  it('表面三阶：body/card/popover/modal/table=surface-0/1/2/2/1；边线=line；文字三阶', () => {
    expect(dark.bodyColor).toBe(SPEC_DARK['--dg-surface-0'])
    expect(dark.cardColor).toBe(SPEC_DARK['--dg-surface-1'])
    expect(dark.popoverColor).toBe(SPEC_DARK['--dg-surface-2'])
    expect(dark.modalColor).toBe(SPEC_DARK['--dg-surface-2'])
    expect(dark.tableColor).toBe(SPEC_DARK['--dg-surface-1'])
    expect(dark.borderColor).toBe(SPEC_DARK['--dg-line'])
    expect(dark.textColor1).toBe(SPEC_DARK['--dg-text-1'])
    expect(dark.textColor2).toBe(SPEC_DARK['--dg-text-2'])
    expect(dark.textColor3).toBe(SPEC_DARK['--dg-text-3'])
    expect(light.bodyColor).toBe(SPEC_LIGHT['--dg-surface-0'])
    expect(light.cardColor).toBe(SPEC_LIGHT['--dg-surface-1'])
    expect(light.borderColor).toBe(SPEC_LIGHT['--dg-line'])
  })

  it('状态三族 hover/pressed=±8% 明度（hover 更亮、pressed 更暗）', () => {
    for (const c of [dark, light]) {
      for (const [base, hover, pressed] of [
        [c.successColor, c.successColorHover, c.successColorPressed],
        [c.warningColor, c.warningColorHover, c.warningColorPressed],
        [c.errorColor, c.errorColorHover, c.errorColorPressed]
      ] as string[][]) {
        expect(lum(hover!), `${hover} 应亮于 ${base}`).toBeGreaterThan(lum(base!))
        expect(lum(pressed!), `${pressed} 应暗于 ${base}`).toBeLessThan(lum(base!))
      }
    }
  })

  it('侧栏当前项胶囊=accent-nav 实底+白字白图标；卡片圆角 10px；表头 surface-2', () => {
    const menu = darkThemeOverrides.Menu!
    expect(menu.itemColorActive).toBe(SPEC_DARK['--dg-accent-nav'])
    expect(menu.itemTextColorActive).toBe('#FFFFFF')
    expect(menu.itemIconColorActive).toBe('#FFFFFF')
    expect(lightThemeOverrides.Menu!.itemColorActive).toBe(SPEC_LIGHT['--dg-accent-nav'])
    expect(darkThemeOverrides.Card!.borderRadius).toBe('10px')
    expect(lightThemeOverrides.Card!.borderRadius).toBe('10px')
    expect(darkThemeOverrides.DataTable!.thColor).toBe(SPEC_DARK['--dg-surface-2'])
  })

  it('主按钮：primary 实底，暗主题深色字（规格 §3）', () => {
    expect(darkThemeOverrides.Button!.colorPrimary).toBe(SPEC_DARK['--dg-primary'])
    expect(darkThemeOverrides.Button!.textColorPrimary).toBe('#10151A')
    expect(lightThemeOverrides.Button!.textColorPrimary).toBe('#FFFFFF')
  })

  it('mixHex 派生色回归：不得饱和成纯白（通道单位事故 2026-12-09）', () => {
    // 事故：rgbToHex 曾按 0..1 收通道，mixHex 传 0..255 被 clamp 成全 255——
    // Alert 语义底/分隔线等派生色在暗色下解析成 #FFFFFF（浅色实底复发）。
    for (const alert of [darkThemeOverrides.Alert!, lightThemeOverrides.Alert!]) {
      for (const v of [alert.colorInfo, alert.colorSuccess, alert.colorWarning, alert.colorError]) {
        expect(v).toMatch(/^#[0-9A-F]{6}$/)
      }
    }
    expect(lum(String(darkThemeOverrides.Alert!.colorInfo))).toBeLessThan(0.2)
    expect(lum(String(darkThemeOverrides.Alert!.colorWarning))).toBeLessThan(0.35)
    expect(lum(String(darkThemeOverrides.common!.dividerColor))).toBeLessThan(0.2)
    expect(lum(String(lightThemeOverrides.Alert!.colorInfo))).toBeGreaterThan(0.8)
  })
})

/* ---------------- ② App.vue 注入机制 ---------------- */

describe('② App.vue：按当前主题写 --dg-* 到 documentElement，跟随机制不破坏', () => {
  it('导入 DG_CSS_VARS 并在 prefersDark 变化时写 documentElement + colorScheme', () => {
    expect(appSource).toContain('DG_CSS_VARS')
    expect(appSource).toContain('document.documentElement.style.setProperty')
    expect(appSource).toContain('colorScheme')
  })

  it('prefers-color-scheme 跟随 + 可锁定浅色或深色 + naive darkTheme 覆盖层', () => {
    expect(appearanceSource).toContain("matchMedia('(prefers-color-scheme: dark)')")
    expect(appearanceSource).toContain('addEventListener')
    expect(appearanceSource).toContain("choice === 'light'")
    expect(appearanceSource).toContain("choice === 'dark'")
    expect(appSource).toContain('resolvedDark')
    expect(appSource).toContain('darkTheme')
    expect(appSource).toContain('darkThemeOverrides')
    expect(appSource).toContain('lightThemeOverrides')
  })
})

/* ---------------- ③ 视图层硬编码色清扫归零 ---------------- */

function sourceFiles(dir: string, out: string[] = []): string[] {
  for (const name of readdirSync(dir)) {
    if (name.startsWith('.')) continue
    const p = path.join(dir, name)
    if (statSync(p).isDirectory()) {
      if (name !== '__tests__') sourceFiles(p, out)
    } else if ((p.endsWith('.ts') || p.endsWith('.vue')) && !p.endsWith('.d.ts') && !p.endsWith('.test.ts')) {
      out.push(p)
    }
  }
  return out
}

/** 唯一豁免：EnvLogo 的厂商字形配色表（规格 §6——logo 保留品牌字色，集中一处并注释） */
const COLOR_ALLOWLIST = new Set([path.join('views', 'env-mgmt', 'EnvLogo.vue')])

const HARDCODED = /#[0-9a-fA-F]{6}|rgba?\(/

describe('③ 视图层清扫：grep #[0-9a-fA-F]{6}|rgba?( 归零（EnvLogo 厂商字形色表除外）', () => {
  const roots = ['views', 'components', 'layouts'].map((d) => path.join(SRC, d))
  const hits: string[] = []
  for (const root of roots) {
    for (const file of sourceFiles(root)) {
      const rel = path.relative(SRC, file)
      if (COLOR_ALLOWLIST.has(rel)) continue
      const src = readFileSync(file, 'utf-8')
      src.split('\n').forEach((line, i) => {
        if (HARDCODED.test(line)) hits.push(`${rel}:${i + 1}: ${line.trim().slice(0, 90)}`)
      })
    }
  }

  it('views/components/layouts 无写死 hex/rgba 语义色', () => {
    expect(hits).toEqual([])
  })

  it('EnvLogo 的厂商色表集中一处且有豁免注释（只作字形色，不铺底/描边）', () => {
    const logo = readFileSync(path.join(SRC, 'views', 'env-mgmt', 'EnvLogo.vue'), 'utf-8')
    expect(logo).toContain('VENDOR_INK')
    expect(logo).toContain('全前端唯一允许写死 hex 的地方')
    expect(logo).toContain('var(--dg-surface-2)')
    expect(logo).toContain('var(--dg-line)')
    expect(logo).toContain('opacity: 0.85')
    // 不再用厂商色铺底/描边
    expect(logo).not.toContain('color-mix')
    expect(logo).not.toContain('boxShadow')
  })

  it('envMeta.ts 不再持有厂商色表（ENV_ACCENT 已删）', () => {
    const meta = readFileSync(path.join(SRC, 'views', 'env-mgmt', 'envMeta.ts'), 'utf-8')
    expect(meta).not.toContain('ENV_ACCENT')
    expect(meta).not.toMatch(/#[0-9a-fA-F]{6}/)
  })
})
