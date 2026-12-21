/**
 * 三主题视觉规格守卫（visual-theme-reskin-2026-12-19.md v2.0；取代控制室 v1.2 单主题令牌表）。
 * 源码断言 + 模块导入，沿全仓先例不引 DOM 库。
 *
 * 守住四件事：
 *   ① theme.ts 是设计唯一事实源：3 主题（wood / indigo〔预装默认〕/ bright）× 暗/亮 = 6 套
 *     DG_CSS_VARS 键齐全、逐值等于规格 §3–§5；Naive themeOverrides 与令牌同源
 *     （primary / 状态三族 / 表面四档 / accent-nav / 表格悬停不透明）。
 *   ② App.vue 按当前 (palette, 明暗) 把 --dg-* 写到 documentElement，且 prefers-color-scheme
 *     跟随机制不破坏；Naive locale 随界面语言切换。
 *   ③ appearance.ts 同时管理明暗模式与配色主题（默认 indigo）。
 *   ④ 视图层硬编码色清扫归零：views/components/layouts 里 grep `#[0-9a-fA-F]{3}|#[0-9a-fA-F]{6}|rgba?\(`
 *     只允许 EnvLogo.vue 的厂商字形配色表命中；`var(--dg-*)` 引用必须全部是已定义令牌。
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
  PALETTE_VALUES,
  darkThemeOverrides,
  getThemeOverrides,
  isPalette,
  lightThemeOverrides,
  type Palette
} from '@/theme'
import appSource from '@/App.vue?raw'
import appearanceSource from '@/appearance.ts?raw'

const SRC = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

/* ---------------- ① 令牌表 ---------------- */

/** 规格 §3–§5 令牌表逐值（数据从规格抄入；norm 去空格小写比较） */
const SPEC: Record<Palette, { dark: Record<string, string>; light: Record<string, string> }> = {
  // A 木构 · 暖调
  wood: {
    dark: {
      '--dg-surface-0': '#151413',
      '--dg-surface-1': '#1E1C19',
      '--dg-surface-2': '#292622',
      '--dg-surface-3': 'rgba(240,234,223,0.07)',
      '--dg-line': '#3A352E',
      '--dg-text-1': '#F1EDE5',
      '--dg-text-2': '#B8B1A4',
      '--dg-text-3': '#888175',
      '--dg-run': '#5DC192',
      '--dg-warn': '#E3AE5F',
      '--dg-stop': '#DB6E5A',
      '--dg-idle': '#888175',
      '--dg-primary': '#C18D57',
      '--dg-primary-hover': '#D19E68',
      '--dg-primary-pressed': '#AB7A47',
      '--dg-accent-nav': '#A94A36'
    },
    light: {
      '--dg-surface-0': '#F5F1E9',
      '--dg-surface-1': '#FFFFFF',
      '--dg-surface-2': '#FAF6EF',
      '--dg-surface-3': 'rgba(36,27,17,0.05)',
      '--dg-line': '#E3D9C9',
      '--dg-text-1': '#241B11',
      '--dg-text-2': '#675A48',
      '--dg-text-3': '#938573',
      '--dg-run': '#1E8A5E',
      '--dg-warn': '#A96B22',
      '--dg-stop': '#BE4636',
      '--dg-idle': '#938573',
      '--dg-primary': '#7A4F22',
      '--dg-primary-hover': '#90602E',
      '--dg-primary-pressed': '#623E19',
      '--dg-accent-nav': '#A94A36'
    }
  },
  // B 靛蓝 · 冷调（预装默认）
  indigo: {
    dark: {
      '--dg-surface-0': '#12141A',
      '--dg-surface-1': '#1A1D25',
      '--dg-surface-2': '#242832',
      '--dg-surface-3': 'rgba(226,232,245,0.07)',
      '--dg-line': '#343A48',
      '--dg-text-1': '#ECF0F7',
      '--dg-text-2': '#A7B0C1',
      '--dg-text-3': '#777F90',
      '--dg-run': '#4EC79A',
      '--dg-warn': '#E2AC62',
      '--dg-stop': '#E27468',
      '--dg-idle': '#777F90',
      '--dg-primary': '#7A8FE8',
      '--dg-primary-hover': '#92A5F2',
      '--dg-primary-pressed': '#667BDB',
      '--dg-accent-nav': '#4F5FD6'
    },
    light: {
      '--dg-surface-0': '#EEF1FA',
      '--dg-surface-1': '#FFFFFF',
      '--dg-surface-2': '#F5F7FD',
      '--dg-surface-3': 'rgba(21,29,54,0.05)',
      '--dg-line': '#D5DDF0',
      '--dg-text-1': '#151C33',
      '--dg-text-2': '#566286',
      '--dg-text-3': '#8390AE',
      '--dg-run': '#1C8D62',
      '--dg-warn': '#AD7226',
      '--dg-stop': '#C2473A',
      '--dg-idle': '#8390AE',
      '--dg-primary': '#2F4396',
      '--dg-primary-hover': '#3B52AE',
      '--dg-primary-pressed': '#24347A',
      '--dg-accent-nav': '#4F5FD6'
    }
  },
  // C 明亮 · 青绿
  bright: {
    dark: {
      '--dg-surface-0': '#12161B',
      '--dg-surface-1': '#1A1F26',
      '--dg-surface-2': '#232932',
      '--dg-surface-3': 'rgba(230,235,241,0.06)',
      '--dg-line': '#303823',
      '--dg-text-1': '#E6EBF1',
      '--dg-text-2': '#9BA7B4',
      '--dg-text-3': '#6E7A87',
      '--dg-run': '#42BE90',
      '--dg-warn': '#DEA45A',
      '--dg-stop': '#DA6A5C',
      '--dg-idle': '#6E7A87',
      '--dg-primary': '#7FB5A6',
      '--dg-primary-hover': '#98C6B9',
      '--dg-primary-pressed': '#689D8F',
      '--dg-accent-nav': '#C4553B'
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
  }
}

const PALETTES: Palette[] = ['wood', 'indigo', 'bright']
const MODES: Array<'dark' | 'light'> = ['dark', 'light']

const norm = (v: string): string => v.replace(/\s+/g, '').toLowerCase()

/** 相对亮度（0..1）：用于断言派生色没有饱和成白/黑 */
const lum = (hex: string): number => {
  const h = hex.replace('#', '')
  const [r, g, b] = [0, 2, 4].map((i) => parseInt(h.slice(i, i + 2), 16) / 255)
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

describe('① DG_CSS_VARS：3 主题 × 暗/亮 共 6 套键齐全、逐值落实规格令牌表', () => {
  it('三套主题均导出、预装默认 indigo、isPalette 校验', () => {
    expect(PALETTES).toEqual(['wood', 'indigo', 'bright'])
    expect(PALETTE_VALUES).toEqual(PALETTES)
    expect(DEFAULT_PALETTE).toBe('indigo')
    expect(isPalette('wood')).toBe(true)
    expect(isPalette('indigo')).toBe(true)
    expect(isPalette('bright')).toBe(true)
    expect(isPalette('dark')).toBe(false)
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

  it('6 套令牌逐值等于规格 §3–§5', () => {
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

  it('accent-nav 每套主题暗/亮同值（木构 #A94A36，靛蓝 #4F5FD6，明亮 #C4553B）', () => {
    for (const palette of PALETTES) {
      expect(
        DG_CSS_VARS[palette].light['--dg-accent-nav'],
        palette
      ).toBe(DG_CSS_VARS[palette].dark['--dg-accent-nav'])
    }
    expect(DG_CSS_VARS.wood.dark['--dg-accent-nav']).toBe('#A94A36')
    expect(DG_CSS_VARS.indigo.dark['--dg-accent-nav']).toBe('#4F5FD6')
    expect(DG_CSS_VARS.bright.dark['--dg-accent-nav']).toBe('#C4553B')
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
        expect(overrides.Menu!.itemColorActive).toBe(spec['--dg-accent-nav'])
      }
    }
  })

  it('状态三族 hover/pressed=±8% 明度（hover 更亮、pressed 更暗；6 套）', () => {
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

  it('侧栏当前项胶囊=accent-nav 实底+白字白图标；卡片圆角 10px；6 套一致', () => {
    for (const palette of PALETTES) {
      for (const mode of MODES) {
        const overrides = getThemeOverrides(palette, mode)
        expect(overrides.Menu!.itemColorActive).toBe(SPEC[palette][mode]['--dg-accent-nav'])
        expect(overrides.Menu!.itemTextColorActive).toBe('#FFFFFF')
        expect(overrides.Menu!.itemIconColorActive).toBe('#FFFFFF')
        expect(overrides.Card!.borderRadius).toBe('10px')
        expect(overrides.Card!.borderColor).toBe(SPEC[palette][mode]['--dg-line'])
      }
    }
  })

  it('主按钮：primary 实底，暗主题深色字 #10151A / 亮主题白字（规格 §6）', () => {
    for (const palette of PALETTES) {
      for (const mode of MODES) {
        const overrides = getThemeOverrides(palette, mode)
        expect(overrides.Button!.colorPrimary).toBe(SPEC[palette][mode]['--dg-primary'])
        expect(overrides.Button!.textColorPrimary).toBe(mode === 'dark' ? '#10151A' : '#FFFFFF')
      }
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
    const defined = new Set<string>(Object.keys(DG_FONT_VARS))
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
