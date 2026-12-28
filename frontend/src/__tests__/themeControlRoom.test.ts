/**
 * 六主题视觉规格守卫（visual-theme-reskin-2026-12-19.md v2.4；v2.3 起三主题改版，v2.4 六主题）。
 * 源码断言 + 模块导入，沿全仓先例不引 DOM 库。
 *
 * 守住四件事：
 *   ① theme.ts 是设计唯一事实源：6 主题（wood / indigo〔预装默认〕/ bright / forest / dusk / ink）
 *     × 暗/亮 = 12 套 DG_CSS_VARS 键齐全、逐值等于规格 §3–§5；Naive themeOverrides 与令牌同源
 *     （primary / 状态三族 / 表面四档 / accent-nav / 表格悬停不透明）；暗色走 Material 3
 *     体系——柔化主色/语义色、按主题取深色 onPrimary、侧栏当前项用 accent-nav 调的容器底 + 浅色字；
 *     木构/墨纸标题字体为系统衬线栈（DG_HEADING_FONTS）。
 *   ② App.vue 按当前 (palette, 明暗) 把 --dg-* 写到 documentElement，且 prefers-color-scheme
 *     跟随机制不破坏；Naive locale 随界面语言切换。
 *   ③ appearance.ts 同时管理明暗模式与配色主题（默认 indigo）。
 *   ④ 视图层硬编码色清扫归零：views/components/layouts 里 grep `#[0-9a-fA-F]{3}|#[0-9a-fA-F]{6}|rgba?\(`
 *     只允许 EnvLogo.vue 的厂商字形配色表命中；`var(--dg-*)` 引用必须全部是已定义令牌（含 --dg-font-heading）。
 */
import { readdirSync, readFileSync, statSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'
import { darkTheme, lightTheme, type GlobalTheme, type GlobalThemeOverrides } from 'naive-ui'
import {
  DEFAULT_PALETTE,
  DG_CSS_VARS,
  DG_FONT_VARS,
  DG_HEADING_FONTS,
  PALETTE_LABELS,
  PALETTE_PREVIEW,
  PALETTE_VALUES,
  darkThemeOverrides,
  getThemeOverrides,
  isPalette,
  lightThemeOverrides,
  TOKENS,
  type Palette
} from '@/theme'
import appSource from '@/App.vue?raw'
import appearanceSource from '@/appearance.ts?raw'

const SRC = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

/* ---------------- ① 令牌表 ---------------- */

/** 规格 v2.4 令牌表逐值（数据从规格抄入；norm 去空格小写比较） */
const SPEC: Record<Palette, { dark: Record<string, string>; light: Record<string, string> }> = {
  // A 木构 · 暖调（Kindle 纸感/砖红）
  wood: {
    dark: {
      '--dg-surface-0': '#1C1915',
      '--dg-surface-1': '#2A261F',
      '--dg-surface-2': '#353029',
      '--dg-surface-3': 'rgba(243,239,231,0.08)',
      '--dg-line': '#443C32',
      '--dg-text-1': '#F3EFE7',
      '--dg-text-2': '#C8BFB2',
      '--dg-text-3': '#9A9186',
      '--dg-run': '#8FC79E',
      '--dg-warn': '#DDB36A',
      '--dg-stop': '#E5716B',
      '--dg-idle': '#9A9186',
      '--dg-primary': '#E29982',
      '--dg-primary-hover': '#EDB19C',
      '--dg-primary-pressed': '#CC816A',
      '--dg-accent-nav': '#D98E75'
    },
    light: {
      '--dg-surface-0': '#F3EFE7',
      '--dg-surface-1': '#FFFDF9',
      '--dg-surface-2': '#F8F3EB',
      '--dg-surface-3': 'rgba(26,24,20,0.05)',
      '--dg-line': '#DDD6CB',
      '--dg-text-1': '#1A1814',
      '--dg-text-2': '#5E584F',
      '--dg-text-3': '#8A8378',
      '--dg-run': '#2E7D54',
      '--dg-warn': '#9A6614',
      '--dg-stop': '#B33A2B',
      '--dg-idle': '#8A8378',
      '--dg-primary': '#8C3B2A',
      '--dg-primary-hover': '#A04A36',
      '--dg-primary-pressed': '#74301F',
      '--dg-accent-nav': '#8C3B2A'
    }
  },
  // B 靛蓝 · 冷调（DebateTimer 深海军蓝/电光蓝，预装默认）
  indigo: {
    dark: {
      '--dg-surface-0': '#0B1017',
      '--dg-surface-1': '#141D29',
      '--dg-surface-2': '#182234',
      '--dg-surface-3': 'rgba(232,238,246,0.08)',
      '--dg-line': '#293A50',
      '--dg-text-1': '#E8EEF6',
      '--dg-text-2': '#93A3B8',
      '--dg-text-3': '#7C8EA6',
      '--dg-run': '#81C784',
      '--dg-warn': '#E0B05A',
      '--dg-stop': '#F07570',
      '--dg-idle': '#7C8EA6',
      '--dg-primary': '#7DBBF5',
      '--dg-primary-hover': '#9BCDFA',
      '--dg-primary-pressed': '#64A6E6',
      '--dg-accent-nav': '#6DB3F2'
    },
    light: {
      '--dg-surface-0': '#EEF3FA',
      '--dg-surface-1': '#FFFFFF',
      '--dg-surface-2': '#F4F8FE',
      '--dg-surface-3': 'rgba(16,32,58,0.05)',
      '--dg-line': '#D3DEEE',
      '--dg-text-1': '#10203A',
      '--dg-text-2': '#4C6280',
      '--dg-text-3': '#7C8EA8',
      '--dg-run': '#1C8D62',
      '--dg-warn': '#9A5F14',
      '--dg-stop': '#C2453A',
      '--dg-idle': '#7C8EA8',
      '--dg-primary': '#1F5FBF',
      '--dg-primary-hover': '#2A70D6',
      '--dg-primary-pressed': '#174A99',
      '--dg-accent-nav': '#1F5FBF'
    }
  },
  // C 明亮 · 青绿
  bright: {
    dark: {
      '--dg-surface-0': '#121514',
      '--dg-surface-1': '#191D1C',
      '--dg-surface-2': '#222726',
      '--dg-surface-3': 'rgba(228,233,231,0.08)',
      '--dg-line': '#303836',
      '--dg-text-1': '#E4E9E7',
      '--dg-text-2': '#A5AFAC',
      '--dg-text-3': '#7B8683',
      '--dg-run': '#81C6AB',
      '--dg-warn': '#D7B275',
      '--dg-stop': '#DE9389',
      '--dg-idle': '#7B8683',
      '--dg-primary': '#9BC8B9',
      '--dg-primary-hover': '#B0D6C8',
      '--dg-primary-pressed': '#88B7A8',
      '--dg-accent-nav': '#D08D7B'
    },
    light: {
      '--dg-surface-0': '#F5F6F8',
      '--dg-surface-1': '#FFFFFF',
      '--dg-surface-2': '#EEF1F5',
      '--dg-surface-3': 'rgba(16,22,29,0.05)',
      '--dg-line': '#D6DCE4',
      '--dg-text-1': '#10161D',
      '--dg-text-2': '#4A5663',
      '--dg-text-3': '#7F8B99',
      '--dg-run': '#0F875B',
      '--dg-warn': '#A6691B',
      '--dg-stop': '#BF3E32',
      '--dg-idle': '#7F8B99',
      '--dg-primary': '#1E4B43',
      '--dg-primary-hover': '#296157',
      '--dg-primary-pressed': '#163A34',
      '--dg-accent-nav': '#C4553B'
    }
  },
  // D 松林 · 苔绿
  forest: {
    dark: {
      '--dg-surface-0': '#101611',
      '--dg-surface-1': '#17201A',
      '--dg-surface-2': '#202B23',
      '--dg-surface-3': 'rgba(227,234,226,0.08)',
      '--dg-line': '#354438',
      '--dg-text-1': '#E3EAE2',
      '--dg-text-2': '#B2C0B5',
      '--dg-text-3': '#93A596',
      '--dg-run': '#84C69E',
      '--dg-warn': '#D9B77A',
      '--dg-stop': '#E08F85',
      '--dg-idle': '#93A596',
      '--dg-primary': '#8FBF9F',
      '--dg-primary-hover': '#A5D0B3',
      '--dg-primary-pressed': '#7AAD8B',
      '--dg-accent-nav': '#7FB894'
    },
    light: {
      '--dg-surface-0': '#F2F1EA',
      '--dg-surface-1': '#FCFBF7',
      '--dg-surface-2': '#F6F4EE',
      '--dg-surface-3': 'rgba(28,36,30,0.05)',
      '--dg-line': '#D9DDD2',
      '--dg-text-1': '#1C241E',
      '--dg-text-2': '#4F5E53',
      '--dg-text-3': '#7E8C80',
      '--dg-run': '#1F7F55',
      '--dg-warn': '#9A6A1E',
      '--dg-stop': '#B5453A',
      '--dg-idle': '#7E8C80',
      '--dg-primary': '#2F6247',
      '--dg-primary-hover': '#3B7658',
      '--dg-primary-pressed': '#264F39',
      '--dg-accent-nav': '#2F6247'
    }
  },
  // E 暮色 · 梅紫
  dusk: {
    dark: {
      '--dg-surface-0': '#161216',
      '--dg-surface-1': '#1E181E',
      '--dg-surface-2': '#2A2029',
      '--dg-surface-3': 'rgba(239,229,235,0.08)',
      '--dg-line': '#433542',
      '--dg-text-1': '#EFE5EB',
      '--dg-text-2': '#C4B3BF',
      '--dg-text-3': '#9E8B99',
      '--dg-run': '#86C7AF',
      '--dg-warn': '#D9A76C',
      '--dg-stop': '#E08F99',
      '--dg-idle': '#9E8B99',
      '--dg-primary': '#D9A0B7',
      '--dg-primary-hover': '#E8B8CB',
      '--dg-primary-pressed': '#C68BA4',
      '--dg-accent-nav': '#C0819A'
    },
    light: {
      '--dg-surface-0': '#F6F0F1',
      '--dg-surface-1': '#FFFCFC',
      '--dg-surface-2': '#FBF6F7',
      '--dg-surface-3': 'rgba(42,28,36,0.05)',
      '--dg-line': '#E4D6DA',
      '--dg-text-1': '#2A1C24',
      '--dg-text-2': '#6A4F5D',
      '--dg-text-3': '#937B88',
      '--dg-run': '#2E7D5E',
      '--dg-warn': '#A5662A',
      '--dg-stop': '#C1475B',
      '--dg-idle': '#937B88',
      '--dg-primary': '#8E3D5E',
      '--dg-primary-hover': '#A24B6E',
      '--dg-primary-pressed': '#78324E',
      '--dg-accent-nav': '#8E3D5E'
    }
  },
  // F 墨纸 · 朱砂
  ink: {
    dark: {
      '--dg-surface-0': '#141312',
      '--dg-surface-1': '#1C1B19',
      '--dg-surface-2': '#282623',
      '--dg-surface-3': 'rgba(234,230,223,0.08)',
      '--dg-line': '#3B3733',
      '--dg-text-1': '#EAE6DF',
      '--dg-text-2': '#BDB7AD',
      '--dg-text-3': '#908A80',
      '--dg-run': '#8FC7A6',
      '--dg-warn': '#D8B578',
      '--dg-stop': '#E08A7A',
      '--dg-idle': '#908A80',
      '--dg-primary': '#E7E1D5',
      '--dg-primary-hover': '#F5F0E6',
      '--dg-primary-pressed': '#D4CDC0',
      '--dg-accent-nav': '#C46850'
    },
    light: {
      '--dg-surface-0': '#F4F1EA',
      '--dg-surface-1': '#FFFDF8',
      '--dg-surface-2': '#FAF7F1',
      '--dg-surface-3': 'rgba(20,20,20,0.05)',
      '--dg-line': '#DDD5C8',
      '--dg-text-1': '#141414',
      '--dg-text-2': '#57514A',
      '--dg-text-3': '#8A8277',
      '--dg-run': '#2E7D54',
      '--dg-warn': '#9A6614',
      '--dg-stop': '#B3402C',
      '--dg-idle': '#8A8277',
      '--dg-primary': '#1A1A1A',
      '--dg-primary-hover': '#333333',
      '--dg-primary-pressed': '#000000',
      '--dg-accent-nav': '#B3402C'
    }
  }
}
const PALETTES: Palette[] = ['wood', 'indigo', 'bright', 'forest', 'dusk', 'ink']
const MODES: Array<'dark' | 'light'> = ['dark', 'light']

const norm = (v: string): string => v.replace(/\s+/g, '').toLowerCase()

/** 相对亮度（0..1）：用于断言派生色没有饱和成白/黑 */
const lum = (hex: string): number => {
  const h = hex.replace('#', '')
  const [r, g, b] = [0, 2, 4].map((i) => parseInt(h.slice(i, i + 2), 16) / 255)
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

/** 与 theme.ts 同式的实底叠色（测试侧独立实现，守住派生色的具体取值） */
const mixHex = (top: string, bottom: string, alpha: number): string => {
  const rgb = (hex: string): number[] => [0, 2, 4].map((i) => parseInt(hex.replace('#', '').slice(i, i + 2), 16))
  const t = rgb(top)
  const b = rgb(bottom)
  return (
    '#' +
    t
      .map((v, i) => Math.round(v * alpha + b[i] * (1 - alpha)).toString(16).padStart(2, '0'))
      .join('')
      .toUpperCase()
  )
}

/** WCAG 2.1 对比度（规格 §6 门槛核对） */
const contrast = (a: string, b: string): number => {
  const rel = (hex: string): number => {
    const h = hex.replace('#', '')
    const [r, g, b] = [0, 2, 4].map((i) => {
      const c = parseInt(h.slice(i, i + 2), 16) / 255
      return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4
    })
    return 0.2126 * r + 0.7152 * g + 0.0722 * b
  }
  const la = rel(a)
  const lb = rel(b)
  return (Math.max(la, lb) + 0.05) / (Math.min(la, lb) + 0.05)
}

/** 主按钮字色（规格 §3/§6）：暗色按主题取主色色相的深色 onPrimary，亮色白字 */
const ON_PRIMARY: Record<Palette, { dark: string; light: string }> = {
  wood: { dark: '#2B1410', light: '#FFFFFF' },
  indigo: { dark: '#081726', light: '#FFFFFF' },
  bright: { dark: '#0D2B25', light: '#FFFFFF' },
  forest: { dark: '#0D2518', light: '#FFFFFF' },
  dusk: { dark: '#2E1420', light: '#FFFFFF' },
  ink: { dark: '#171614', light: '#FFFFFF' }
}

describe('① DG_CSS_VARS：6 主题 × 暗/亮 共 12 套键齐全、逐值落实规格令牌表', () => {
  it('六套主题均导出、预装默认 indigo、isPalette 校验', () => {
    expect(PALETTES).toEqual(['wood', 'indigo', 'bright', 'forest', 'dusk', 'ink'])
    expect(PALETTE_VALUES).toEqual(PALETTES)
    expect(DEFAULT_PALETTE).toBe('indigo')
    expect(isPalette('wood')).toBe(true)
    expect(isPalette('indigo')).toBe(true)
    expect(isPalette('bright')).toBe(true)
    expect(isPalette('forest')).toBe(true)
    expect(isPalette('dusk')).toBe(true)
    expect(isPalette('ink')).toBe(true)
    expect(isPalette('dark')).toBe(false)
    expect(isPalette('neon')).toBe(false)
    expect(PALETTE_LABELS.indigo).toBe('靛蓝 · 冷调')
    expect(PALETTE_LABELS.ink).toBe('墨纸 · 朱砂')
    expect(PALETTE_PREVIEW.ink).toHaveLength(4)
    expect(DG_HEADING_FONTS.wood).toContain('Palatino')
    expect(DG_HEADING_FONTS.ink).toContain('Songti')
    expect(DG_HEADING_FONTS.indigo).not.toContain('Palatino')
    expect(Object.keys(DG_CSS_VARS).sort()).toEqual([...PALETTES].sort())
  })

  it('每套主题暗/亮键集相同且等于规格 16 令牌', () => {
    const keys = Object.keys(SPEC.indigo.dark).sort()
    expect(keys).toHaveLength(16)
    for (const palette of PALETTES) {
      for (const mode of MODES) {
        expect(Object.keys(DG_CSS_VARS[palette][mode]).sort(), `${palette}/${mode}`).toEqual(keys)
      }
    }
  })

  it('12 套令牌逐值等于规格 v2.4 §3–§5', () => {
    for (const palette of PALETTES) {
      for (const mode of MODES) {
        for (const [k, v] of Object.entries(SPEC[palette][mode])) {
          expect(
            norm(DG_CSS_VARS[palette][mode][k] ?? ''),
            `${palette}/${mode} ${k}`
          ).toBe(norm(v))
        }
      }
    }
  })

  it('accent-nav：六套主题亮/暗各自取值（亮=强调色，暗=柔化容器取色，暗/亮不同值）', () => {
    const light: Record<Palette, string> = {
      wood: '#8C3B2A', indigo: '#1F5FBF', bright: '#C4553B', forest: '#2F6247', dusk: '#8E3D5E', ink: '#B3402C'
    }
    const dark: Record<Palette, string> = {
      wood: '#D98E75', indigo: '#6DB3F2', bright: '#D08D7B', forest: '#7FB894', dusk: '#C0819A', ink: '#C46850'
    }
    for (const palette of PALETTES) {
      expect(DG_CSS_VARS[palette].light['--dg-accent-nav'], palette).toBe(light[palette])
      expect(DG_CSS_VARS[palette].dark['--dg-accent-nav'], palette).toBe(dark[palette])
      expect(DG_CSS_VARS[palette].dark['--dg-accent-nav'], palette).not.toBe(light[palette])
    }
  })

  it('兼容导出 darkThemeOverrides / lightThemeOverrides 等于默认主题 indigo', () => {
    expect(lightThemeOverrides).toEqual(getThemeOverrides('indigo', 'light'))
    expect(darkThemeOverrides).toEqual(getThemeOverrides('indigo', 'dark'))
  })
})

describe('① Naive themeOverrides 与令牌同源（3 主题 × 暗/亮，规格 §2 映射）', () => {
  it('primary / 状态三族 / 表面四档 / 文字三阶逐主题逐模式等于令牌', () => {
    for (const palette of PALETTES) {
      for (const mode of MODES) {
        const spec = SPEC[palette][mode]
        const overrides = getThemeOverrides(palette, mode)
        const common = overrides.common!
        expect(common.primaryColor, `${palette}/${mode}`).toBe(spec['--dg-primary'])
        expect(common.primaryColorHover).toBe(spec['--dg-primary-hover'])
        expect(common.primaryColorPressed).toBe(spec['--dg-primary-pressed'])
        expect(common.successColor).toBe(spec['--dg-run'])
        expect(common.warningColor).toBe(spec['--dg-warn'])
        expect(common.errorColor).toBe(spec['--dg-stop'])
        expect(common.bodyColor).toBe(spec['--dg-surface-0'])
        expect(common.cardColor).toBe(spec['--dg-surface-1'])
        expect(common.popoverColor).toBe(spec['--dg-surface-2'])
        expect(common.modalColor).toBe(spec['--dg-surface-2'])
        expect(common.tableColor).toBe(spec['--dg-surface-1'])
        expect(common.borderColor).toBe(spec['--dg-line'])
        expect(common.textColor1).toBe(spec['--dg-text-1'])
        expect(common.textColor2).toBe(spec['--dg-text-2'])
        expect(common.textColor3).toBe(spec['--dg-text-3'])
        expect(overrides.DataTable!.thColor).toBe(spec['--dg-surface-2'])
        // 亮色当前项=accent-nav 实底；暗色=accent-nav 混入侧栏底（surface-0）的容器底
        const accent = spec['--dg-accent-nav']
        expect(overrides.Menu!.itemColorActive, `${palette}/${mode}`).toBe(
          mode === 'dark' ? mixHex(accent, spec['--dg-surface-0'], 0.2) : accent
        )
      }
    }
  })

  it('状态三族 hover/pressed=±8% 明度（hover 更亮、pressed 更暗；12 套）', () => {
    for (const palette of PALETTES) {
      for (const mode of MODES) {
        const c = getThemeOverrides(palette, mode).common!
        for (const [base, hover, pressed] of [
          [c.successColor, c.successColorHover, c.successColorPressed],
          [c.warningColor, c.warningColorHover, c.warningColorPressed],
          [c.errorColor, c.errorColorHover, c.errorColorPressed]
        ] as string[][]) {
          expect(lum(hover!), `${palette}/${mode} ${hover} 应亮于 ${base}`).toBeGreaterThan(lum(base!))
          expect(lum(pressed!), `${palette}/${mode} ${pressed} 应暗于 ${base}`).toBeLessThan(lum(base!))
        }
      }
    }
  })

  it('侧栏当前项：亮色=accent-nav 实底+白字白图标；暗色=accent-nav 容器底+浅色字；卡片圆角 10px（12 套）', () => {
    for (const palette of PALETTES) {
      for (const mode of MODES) {
        const overrides = getThemeOverrides(palette, mode)
        const spec = SPEC[palette][mode]
        const accent = spec['--dg-accent-nav']
        if (mode === 'light') {
          expect(overrides.Menu!.itemColorActive, palette).toBe(accent)
          expect(overrides.Menu!.itemColorActiveHover, palette).toBe(mixHex('#FFFFFF', accent, 0.12))
          expect(overrides.Menu!.itemColorActiveCollapsed, palette).toBe(accent)
          expect(overrides.Menu!.itemTextColorActive, palette).toBe('#FFFFFF')
          expect(overrides.Menu!.itemTextColorActiveHover, palette).toBe('#FFFFFF')
          expect(overrides.Menu!.itemIconColorActive, palette).toBe('#FFFFFF')
          expect(overrides.Menu!.itemIconColorActiveHover, palette).toBe('#FFFFFF')
          expect(overrides.Menu!.arrowColorActive, palette).toBe('#FFFFFF')
        } else {
          const bg = mixHex(accent, spec['--dg-surface-0'], 0.2)
          const bgHover = mixHex(accent, spec['--dg-surface-0'], 0.28)
          const text = mixHex('#FFFFFF', accent, 0.82)
          expect(overrides.Menu!.itemColorActive, palette).toBe(bg)
          expect(overrides.Menu!.itemColorActive, palette).not.toBe(accent)
          expect(overrides.Menu!.itemColorActiveHover, palette).toBe(bgHover)
          expect(overrides.Menu!.itemColorActiveCollapsed, palette).toBe(bg)
          expect(overrides.Menu!.itemTextColorActive, palette).toBe(text)
          expect(overrides.Menu!.itemTextColorActiveHover, palette).toBe(text)
          expect(overrides.Menu!.itemIconColorActive, palette).toBe(text)
          expect(overrides.Menu!.itemIconColorActiveHover, palette).toBe(text)
          expect(overrides.Menu!.arrowColorActive, palette).toBe(text)
          // 暗色当前项不再刺眼：容器底与侧栏底接近（低彩度、不抢眼），字对比度 ≥ 7
          expect(contrast(spec['--dg-surface-0'], bg), `${palette} nav bg 应低彩度`).toBeLessThan(1.8)
          expect(contrast(text, bg), `${palette} nav text`).toBeGreaterThanOrEqual(7)
          expect(contrast(text, bgHover), `${palette} nav text hover`).toBeGreaterThanOrEqual(7)
        }
        expect(overrides.Card!.borderRadius).toBe('10px')
        expect(overrides.Card!.borderColor).toBe(spec['--dg-line'])
      }
    }
  })

  it('主按钮：primary 实底，暗主题按主题取深色 onPrimary / 亮主题白字（规格 §6）', () => {
    for (const palette of PALETTES) {
      for (const mode of MODES) {
        const overrides = getThemeOverrides(palette, mode)
        const button = overrides.Button!
        const expectedText = ON_PRIMARY[palette][mode]
        expect(TOKENS[palette][mode].onPrimary, `${palette}/${mode}`).toBe(expectedText)
        expect(button.colorPrimary).toBe(SPEC[palette][mode]['--dg-primary'])
        expect(button.textColorPrimary).toBe(expectedText)
        expect(button.textColorHoverPrimary).toBe(expectedText)
        expect(button.textColorPressedPrimary).toBe(expectedText)
        for (const bg of [button.colorPrimary, button.colorHoverPrimary, button.colorPressedPrimary]) {
          expect(contrast(expectedText, String(bg)), `${palette}/${mode} 主按钮文字`).toBeGreaterThanOrEqual(4.5)
        }
      }
    }
  })

  it('暗色可读性门槛（WCAG 2.1，规格 §6）：文字/语义/主色/导航字对比度达标', () => {
    for (const palette of PALETTES) {
      const vars = DG_CSS_VARS[palette].dark
      const color = (key: string): string => vars[key]
      expect(contrast(color('--dg-text-1'), color('--dg-surface-1')), `${palette} text1`).toBeGreaterThanOrEqual(12)
      expect(contrast(color('--dg-text-2'), color('--dg-surface-1')), `${palette} text2`).toBeGreaterThanOrEqual(6)
      expect(contrast(color('--dg-text-3'), color('--dg-surface-1')), `${palette} text3`).toBeGreaterThanOrEqual(4.5)
      for (const key of ['--dg-run', '--dg-warn', '--dg-stop']) {
        expect(contrast(color(key), color('--dg-surface-1')), `${palette} ${key}`).toBeGreaterThanOrEqual(4.5)
      }
      expect(contrast(color('--dg-primary'), color('--dg-surface-0')), `${palette} primary`).toBeGreaterThanOrEqual(4.5)
      const menu = getThemeOverrides(palette, 'dark').Menu!
      expect(contrast(String(menu.itemTextColorActive), String(menu.itemColorActive)), `${palette} nav`).toBeGreaterThanOrEqual(7)
    }
  })

  it('mixHex 派生色回归：不得饱和成纯白（通道单位事故 2026-12-09）', () => {
    // 事故：rgbToHex 曾按 0..1 收通道，mixHex 传 0..255 被 clamp 成全 255——
    // Alert 语义底/分隔线等派生色在暗色下解析成 #FFFFFF（浅色实底复发）。
    for (const palette of PALETTES) {
      for (const mode of MODES) {
        const overrides = getThemeOverrides(palette, mode)
        for (const v of [
          overrides.Alert!.colorInfo,
          overrides.Alert!.colorSuccess,
          overrides.Alert!.colorWarning,
          overrides.Alert!.colorError
        ]) {
          expect(String(v), `${palette}/${mode}`).toMatch(/^#[0-9A-F]{6}$/)
        }
        if (mode === 'dark') {
          expect(lum(String(overrides.Alert!.colorInfo))).toBeLessThan(0.25)
          expect(lum(String(overrides.Alert!.colorWarning))).toBeLessThan(0.4)
          expect(lum(String(overrides.common!.dividerColor))).toBeLessThan(0.25)
        } else {
          expect(lum(String(overrides.Alert!.colorInfo))).toBeGreaterThan(0.8)
        }
      }
    }
  })

  it('表格单元格的底色和悬停色必须不透明（3 主题 × 暗/亮逐一验证）', () => {
    // 2026-12-19 站点列表：悬停时固定在右侧的操作列透出被盖住的「来源文件」文字，和按钮叠在一起。
    // 根因是这里曾把 tdColorHover 直接覆盖成 surface-3——它是半透明的 hover 叠色，不能当单元格背景。
    const alphaOf = (color: string): number => {
      const c = norm(color)
      if (/^#[0-9a-f]{6}$/.test(c)) return 1
      if (/^#[0-9a-f]{8}$/.test(c)) return parseInt(c.slice(7), 16) / 255
      const m = /^rgba?\(([^)]+)\)$/.exec(c)
      if (m) {
        const parts = m[1].split(',').map((s) => parseFloat(s))
        return parts.length === 4 ? parts[3] : 1
      }
      throw new Error(`认不出的颜色写法：${color}`)
    }
    /** naive-ui 实际用到的表格主题变量：先按合并后的 common 算库的默认值，再叠上项目覆盖 */
    const effective = (
      theme: GlobalTheme,
      overrides: GlobalThemeOverrides
    ): Record<string, unknown> => {
      const common = { ...theme.common, ...overrides.common }
      const self = theme.DataTable!.self as unknown as (vars: object) => Record<string, unknown>
      return { ...self(common), ...overrides.DataTable }
    }
    for (const palette of PALETTES) {
      for (const mode of MODES) {
        const overrides = getThemeOverrides(palette, mode)
        const theme = mode === 'dark' ? darkTheme : lightTheme
        const surface3 = SPEC[palette][mode]['--dg-surface-3']
        // 叠色令牌本身是半透明的，所以悬停色不能等于它
        expect(alphaOf(surface3), `${palette}/${mode}`).toBeLessThan(1)
        const vars = effective(theme, overrides)
        for (const key of [
          'tdColor',
          'tdColorHover',
          'tdColorHoverModal',
          'tdColorHoverPopover',
          'thColor'
        ]) {
          expect(alphaOf(String(vars[key])), `${palette}/${mode} ${key}`).toBe(1)
        }
        // 项目覆盖里凡是颜色也必须不透明，防止再把 surface-3 直接写回来
        for (const [key, value] of Object.entries(overrides.DataTable ?? {})) {
          if (typeof value === 'string' && /^(#|rgba?\()/.test(norm(value))) {
            expect(alphaOf(value), `${palette}/${mode} ${key}`).toBe(1)
          }
        }
      }
    }
  })
})

/* ---------------- ② App.vue 注入机制 ---------------- */

describe('② App.vue：按 (palette, 明暗) 写 --dg-* 到 documentElement，跟随机制不破坏', () => {
  it('导入 DG_CSS_VARS / getThemeOverrides / paletteChoice，并在 watch 里写 documentElement + colorScheme', () => {
    expect(appSource).toContain('DG_CSS_VARS')
    expect(appSource).toContain('DG_HEADING_FONTS')
    expect(appSource).toContain('--dg-font-heading')
    expect(appSource).toContain('paletteChoice')
    expect(appSource).toContain('getThemeOverrides')
    expect(appSource).toContain('document.documentElement.style.setProperty')
    expect(appSource).toContain('colorScheme')
    expect(appSource).toContain('DG_CSS_VARS[palette]')
    expect(appSource).toContain("effectiveDark.value ? 'dark' : 'light'")
  })

  it('未登录页面（guestOnly 路由）固定用预装 indigo + 跟随系统，不沿用本机上次登录的外观选择', () => {
    expect(appSource).toContain('route.meta.guestOnly')
    expect(appSource).toContain('DEFAULT_PALETTE')
    expect(appSource).toContain("resolveDark('system', systemDark.value)")
    expect(appSource).toContain('effectivePalette')
    expect(appSource).toContain('effectiveDark')
  })

  it('prefers-color-scheme 跟随 + 可锁定浅色或深色 + naive darkTheme 覆盖层', () => {
    expect(appearanceSource).toContain("matchMedia('(prefers-color-scheme: dark)')")
    expect(appearanceSource).toContain('addEventListener')
    expect(appearanceSource).toContain("choice === 'light'")
    expect(appearanceSource).toContain("choice === 'dark'")
    expect(appearanceSource).toContain('paletteChoice')
    expect(appearanceSource).toContain('setPaletteChoice')
    expect(appearanceSource).toContain('DEFAULT_PALETTE')
    expect(appSource).toContain('resolvedDark')
    expect(appSource).toContain('darkTheme')
  })

  it('Naive UI 内置文案随界面语言切换（zhCN / enUS + dateZhCN / dateEnUS）', () => {
    expect(appSource).toContain('enUS')
    expect(appSource).toContain('dateEnUS')
    expect(appSource).toContain('zhCN')
    expect(appSource).toContain('dateZhCN')
    expect(appSource).toContain('currentLang')
    expect(appSource).toContain(':locale="locale"')
    expect(appSource).toContain(':date-locale="dateLocale"')
  })

  it('document.title 随路由标题与界面语言同步', () => {
    expect(appSource).toContain('document.title')
    expect(appSource).toContain('route.meta.title')
    expect(appSource).toContain("t('斗拱面板')")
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

const HARDCODED = /#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})\b|rgba?\(/

describe('③ 视图层清扫：grep #[0-9a-fA-F]{3}|#[0-9a-fA-F]{6}|rgba?( 归零（EnvLogo 厂商字形色表除外）', () => {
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

  it('var(--dg-*) 引用必须全部是已定义令牌', () => {
    const defined = new Set<string>([...Object.keys(DG_FONT_VARS), '--dg-font-heading'])
    for (const palette of PALETTE_VALUES) {
      for (const mode of ['light', 'dark'] as const) {
        for (const key of Object.keys(DG_CSS_VARS[palette][mode])) defined.add(key)
      }
    }
    const unknown: string[] = []
    for (const root of roots) {
      for (const file of sourceFiles(root)) {
        const rel = path.relative(SRC, file)
        const src = readFileSync(file, 'utf-8')
        src.split('\n').forEach((line, i) => {
          for (const m of line.matchAll(/var\((--dg-[a-z0-9-]+)/g)) {
            if (!defined.has(m[1])) unknown.push(`${rel}:${i + 1}: ${m[1]}`)
          }
        })
      }
    }
    expect(unknown).toEqual([])
  })
})
