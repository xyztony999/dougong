/**
 * 三主题设计令牌（visual-theme-reskin-2026-12-19.md v2.3 §2–§5）——唯一事实源。
 * 三套配色主题（Palette）× 暗/亮两套模式 = 6 套 TokenSet，逐值取自规格 §3–§5：
 *   - wood   木构 · 暖调（暗 #161412 暖炭底 / 亮暖纸底）
 *   - indigo 靛蓝 · 冷调（预装默认；暗 #121318 冷炭底 / 亮冷白底）
 *   - bright 明亮 · 青绿（暗 #121514 青炭底 / 亮 #F5F6F8 底）
 * 同一份 TokenSet 驱动两个出口（程序化生成，永不漂移）：
 *   1. Naive UI themeOverrides（getThemeOverrides(palette, mode)）；
 *   2. DG_CSS_VARS[palette][mode]（同名 --dg-* CSS 变量表）——根组件按当前
 *      (palette, resolvedDark) 写到 documentElement，视图层一律 var(--dg-*)，禁止写死 hex/rgba 语义色。
 * 设计立场：状态优先（run/warn/stop 语义三族+idle）；单一重彩（亮色 accent-nav 是侧栏
 * 当前项实底胶囊+白字；暗色参考 Material 3/UI 暗色体系——近中性低彩度表面、柔化的浅色
 * 主色与语义色、深色 onPrimary，侧栏当前项用 accent-nav 20% 调的容器底 + 浅色字，
 * 不再用高饱和实底胶囊）；键盘焦点环用 accent-nav 实色；数字等宽；暗色一等公民、亮色为
 * 镜像；表面只允许表面令牌。
 * 形状阶梯/运动曲线沿用 Material 借鉴轮（6/8px 圆角、MD 曲线）；字体见下方 FONT_FAMILY；
 * 卡片圆角 10px。
 */
import type { GlobalThemeOverrides } from 'naive-ui'

/** 品牌原色（favicon.svg 取样源，勿随手改——改了要与 favicon.svg 同步；
 *  导航强调色 accent-nav 以三主题令牌表为准，与此取样源独立） */
export const BRAND_INK = '#2E3742'
export const BRAND_VERMILION = '#D9482B'

/**
 * 字体（字体轮 2026-12-09，规格 §2.1）：Material 的标准搭配 Roboto（拉丁）+ Noto Sans SC
 * （中文）。两套可变字体随面板自托管（src/assets/fonts，@font-face 见 fonts.css）：各平台
 * 观感一致，不依赖系统装了什么字体，也不连任何外部字体服务。
 *   Noto Sans SC UI     界面与后端提示文案用到的全部字，随 index.html 预加载
 *   Noto Sans SC Extra  常用汉字余量，页面出现这些字才加载（用户自己起的中文名等）
 * 两者之后的系统 CJK 栈是兜底：字体没加载到、或遇到两套子集都没有的字时逐字回退。
 */
const FONT_FAMILY =
  'Roboto, "Noto Sans SC UI", "Noto Sans SC Extra", "Helvetica Neue", "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", "Noto Sans CJK SC", sans-serif'
/**
 * 等宽（日志、终端、配置、代码）：拉丁走系统等宽字体，中文与界面同一款 Noto。排在最前的都是
 * 不带连字的等宽字体（Cascadia Mono / Menlo / Consolas）——配置和日志里的 `!=` `=>` 要按原样
 * 显示，不能被连字合成一个符号。导出给画布类场景直接取用（xterm 的画布不认 CSS 变量）。
 */
export const FONT_FAMILY_MONO =
  'ui-monospace, "SF Mono", "Cascadia Mono", Menlo, Consolas, "Liberation Mono", "DejaVu Sans Mono", "Courier New", "Noto Sans SC UI", "Noto Sans SC Extra", "Microsoft YaHei", monospace'

/** 字体令牌（CSS 变量形态，不分明暗）：视图层的等宽文字一律 var(--dg-font-mono)，不各写各的字体栈 */
export const DG_FONT_VARS: Record<string, string> = { '--dg-font-mono': FONT_FAMILY_MONO }

/** 形状阶梯（沿用现行：按钮不做全圆；卡片 10px 见 Card.borderRadius；chip 全圆见 Tag） */
const SHAPE = {
  borderRadiusSmall: '6px',
  borderRadius: '8px'
} as const

/** MD 标准曲线（emphasized 收束版，沿用现行）：所有组件过渡共用 */
const MOTION = {
  cubicBezierEaseInOut: '0.2, 0, 0, 1',
  cubicBezierEaseOut: '0, 0, 0.2, 1',
  cubicBezierEaseIn: '0.4, 0, 1, 1'
} as const

/** 两套主题共用的控件度量（沿用现行） */
const METRICS = {
  heightMedium: '36px',
  lineHeight: '1.6'
} as const

/* ------------------------------------------------------------------ */
/* 令牌表（visual-theme-reskin-2026-12-19.md v2.3 §3–§5 逐值落实）        */
/* ------------------------------------------------------------------ */

/** 三套配色主题（按账号偏好存 user_pref panel.palette；无记录 = indigo 预装默认） */
export type Palette = 'wood' | 'indigo' | 'bright'
export type ThemeMode = 'dark' | 'light'

/** 预装默认配色主题（主题 B 靛蓝 · 冷调） */
export const DEFAULT_PALETTE: Palette = 'indigo'

/** 全部配色主题（顺序即选择器顺序：木构 / 靛蓝 / 明亮） */
export const PALETTE_VALUES: readonly Palette[] = ['wood', 'indigo', 'bright']

export function isPalette(value: unknown): value is Palette {
  return value === 'wood' || value === 'indigo' || value === 'bright'
}

export interface TokenSet {
  surface0: string
  surface1: string
  surface2: string
  surface3: string
  line: string
  text1: string
  text2: string
  text3: string
  run: string
  warn: string
  stop: string
  idle: string
  primary: string
  primaryHover: string
  primaryPressed: string
  accentNav: string
  /** 主按钮字色（规格 §6：暗主题取各主题色相的深色 onPrimary；亮主题白字） */
  onPrimary: string
  /** pressed 叠色（各主题 surface-3 同色相更高透明度：暗 0.12 / 亮 0.09） */
  pressed: string
  /** 阴影基色 rgb 三元组（boxShadow/滚动条透明度合成用；沿用现行） */
  shadowRgb: string
}

/** 3 主题 × 暗/亮 = 6 套令牌（规格 §3 / §4 / §5 逐值） */
export const TOKENS: Record<Palette, { dark: TokenSet; light: TokenSet }> = {
  // A 木构 · 暖调（暗：暖炭底 + 柔黄铜主色 + 陶土色导航容器；亮：暖纸底）
  wood: {
    dark: {
      surface0: '#161412',
      surface1: '#1E1B18',
      surface2: '#292521',
      surface3: 'rgba(233,228,219,0.08)',
      line: '#3A342E',
      text1: '#E9E4DB',
      text2: '#B5AEA2',
      text3: '#8A8378',
      run: '#8FC7A6',
      warn: '#D8B578',
      stop: '#DC958A',
      idle: '#8A8378',
      primary: '#D4B58A',
      primaryHover: '#E2C9A5',
      primaryPressed: '#C2A078',
      accentNav: '#C99173',
      onPrimary: '#2C2115',
      pressed: 'rgba(233,228,219,0.12)',
      shadowRgb: '0, 0, 0'
    },
    light: {
      surface0: '#F5F1E9',
      surface1: '#FFFFFF',
      surface2: '#FAF6EF',
      surface3: 'rgba(36,27,17,0.05)',
      line: '#E3D9C9',
      text1: '#241B11',
      text2: '#675A48',
      text3: '#938573',
      run: '#1E8A5E',
      warn: '#A96B22',
      stop: '#BE4636',
      idle: '#938573',
      primary: '#7A4F22',
      primaryHover: '#90602E',
      primaryPressed: '#623E19',
      accentNav: '#A94A36',
      onPrimary: '#FFFFFF',
      pressed: 'rgba(36,27,17,0.09)',
      shadowRgb: '18, 26, 34'
    }
  },
  // B 靛蓝 · 冷调（暗：冷炭底 + 柔长春花蓝主色 + 靛蓝导航容器；预装默认）
  indigo: {
    dark: {
      surface0: '#121318',
      surface1: '#1A1C22',
      surface2: '#24272F',
      surface3: 'rgba(228,231,239,0.08)',
      line: '#353A46',
      text1: '#E4E7EF',
      text2: '#A8AFBF',
      text3: '#7D8595',
      run: '#86C7AF',
      warn: '#D9B77A',
      stop: '#DE938D',
      idle: '#7D8595',
      primary: '#A9B8F3',
      primaryHover: '#BECBFA',
      primaryPressed: '#95A6E4',
      accentNav: '#9BA9EC',
      onPrimary: '#141C45',
      pressed: 'rgba(228,231,239,0.12)',
      shadowRgb: '0, 0, 0'
    },
    light: {
      surface0: '#EEF1FA',
      surface1: '#FFFFFF',
      surface2: '#F5F7FD',
      surface3: 'rgba(21,29,54,0.05)',
      line: '#D5DDF0',
      text1: '#151C33',
      text2: '#566286',
      text3: '#8390AE',
      run: '#1C8D62',
      warn: '#AD7226',
      stop: '#C2473A',
      idle: '#8390AE',
      primary: '#2F4396',
      primaryHover: '#3B52AE',
      primaryPressed: '#24347A',
      accentNav: '#4F5FD6',
      onPrimary: '#FFFFFF',
      pressed: 'rgba(21,29,54,0.09)',
      shadowRgb: '18, 26, 34'
    }
  },
  // C 明亮 · 青绿（暗：青炭底 + 柔青绿主色 + 珊瑚陶导航容器）
  bright: {
    dark: {
      surface0: '#121514',
      surface1: '#191D1C',
      surface2: '#222726',
      surface3: 'rgba(228,233,231,0.08)',
      line: '#303836',
      text1: '#E4E9E7',
      text2: '#A5AFAC',
      text3: '#7B8683',
      run: '#81C6AB',
      warn: '#D7B275',
      stop: '#DE9389',
      idle: '#7B8683',
      primary: '#9BC8B9',
      primaryHover: '#B0D6C8',
      primaryPressed: '#88B7A8',
      accentNav: '#D08D7B',
      onPrimary: '#0D2B25',
      pressed: 'rgba(228,233,231,0.12)',
      shadowRgb: '0, 0, 0'
    },
    light: {
      surface0: '#F5F6F8',
      surface1: '#FFFFFF',
      surface2: '#EEF1F5',
      surface3: 'rgba(16,22,29,0.05)',
      line: '#D6DCE4',
      text1: '#10161D',
      text2: '#4A5663',
      text3: '#7F8B99',
      run: '#0F875B',
      warn: '#A6691B',
      stop: '#BF3E32',
      idle: '#7F8B99',
      primary: '#1E4B43',
      primaryHover: '#296157',
      primaryPressed: '#163A34',
      accentNav: '#C4553B',
      onPrimary: '#FFFFFF',
      pressed: 'rgba(16,22,29,0.09)',
      shadowRgb: '18, 26, 34'
    }
  }
}

/**
 * 同名 CSS 变量表（规格 §2 实现形态）：根组件（App.vue）按当前 (palette, 明暗) 把整套写到
 * document.documentElement，视图层只准 var(--dg-*)。键集 = 令牌表 16 项，6 套同键。
 */
function toCssVars(t: TokenSet): Record<string, string> {
  return {
    '--dg-surface-0': t.surface0,
    '--dg-surface-1': t.surface1,
    '--dg-surface-2': t.surface2,
    '--dg-surface-3': t.surface3,
    '--dg-line': t.line,
    '--dg-text-1': t.text1,
    '--dg-text-2': t.text2,
    '--dg-text-3': t.text3,
    '--dg-run': t.run,
    '--dg-warn': t.warn,
    '--dg-stop': t.stop,
    '--dg-idle': t.idle,
    '--dg-primary': t.primary,
    '--dg-primary-hover': t.primaryHover,
    '--dg-primary-pressed': t.primaryPressed,
    '--dg-accent-nav': t.accentNav
  }
}

/** DG_CSS_VARS[palette][mode]：3 主题 × 暗/亮 6 套 CSS 变量表 */
export const DG_CSS_VARS: Record<Palette, { light: Record<string, string>; dark: Record<string, string> }> = {
  wood: { light: toCssVars(TOKENS.wood.light), dark: toCssVars(TOKENS.wood.dark) },
  indigo: { light: toCssVars(TOKENS.indigo.light), dark: toCssVars(TOKENS.indigo.dark) },
  bright: { light: toCssVars(TOKENS.bright.light), dark: toCssVars(TOKENS.bright.dark) }
}

/* ------------------------------------------------------------------ */
/* 派生色助手（Naive 内部会对部分色值做解析/合成，统一产出静态 hex/rgba）  */
/* ------------------------------------------------------------------ */

function clamp01(v: number): number {
  return Math.min(1, Math.max(0, v))
}

function hexToRgb(hex: string): [number, number, number] {
  const h = hex.replace('#', '')
  return [
    parseInt(h.slice(0, 2), 16),
    parseInt(h.slice(2, 4), 16),
    parseInt(h.slice(4, 6), 16)
  ]
}

/** 0..255 通道 → hex（单位约定：本文件所有 rgb 通道一律 0..255） */
function rgbToHex(r: number, g: number, b: number): string {
  const to = (v: number): string =>
    Math.round(Math.min(255, Math.max(0, v))).toString(16).padStart(2, '0')
  return `#${to(r)}${to(g)}${to(b)}`.toUpperCase()
}

/** 把 top 色按 alpha 合成到 bottom 实底上（语义色 12%/10% 底、Alert 底等） */
function mixHex(top: string, bottom: string, alpha: number): string {
  const [tr, tg, tb] = hexToRgb(top)
  const [br, bg, bb] = hexToRgb(bottom)
  return rgbToHex(tr * alpha + br * (1 - alpha), tg * alpha + bg * (1 - alpha), tb * alpha + bb * (1 - alpha))
}

/** hex → rgba(r,g,b,a) 字符串（滚动条、焦点环等透明叠色） */
function rgbaOf(hex: string, alpha: number): string {
  const [r, g, b] = hexToRgb(hex)
  return `rgba(${r}, ${g}, ${b}, ${alpha})`
}

/** HSL 明度 ±delta（0..1）：状态三族 hover/pressed 派生（规格 §2：各 ±8% 明度） */
function shiftLightness(hex: string, delta: number): string {
  const [r, g, b] = hexToRgb(hex).map((v) => v / 255) as [number, number, number]
  const max = Math.max(r, g, b)
  const min = Math.min(r, g, b)
  const l = (max + min) / 2
  let h = 0
  let s = 0
  if (max !== min) {
    const d = max - min
    s = l > 0.5 ? d / (2 - max - min) : d / (max + min)
    if (max === r) h = ((g - b) / d + (g < b ? 6 : 0)) / 6
    else if (max === g) h = ((b - r) / d + 2) / 6
    else h = ((r - g) / d + 4) / 6
  }
  const l2 = clamp01(l + delta)
  // HSL → RGB（hue() 返回 0..1，出口乘 255 对齐通道单位约定）
  if (s === 0) {
    const v = l2 * 255
    return rgbToHex(v, v, v)
  }
  const q = l2 < 0.5 ? l2 * (1 + s) : l2 + s - l2 * s
  const p = 2 * l2 - q
  const hue = (tIn: number): number => {
    let t = tIn
    if (t < 0) t += 1
    if (t > 1) t -= 1
    if (t < 1 / 6) return p + (q - p) * 6 * t
    if (t < 1 / 2) return q
    if (t < 2 / 3) return p + (q - p) * (2 / 3 - t) * 6
    return p
  }
  return rgbToHex(hue(h + 1 / 3) * 255, hue(h) * 255, hue(h - 1 / 3) * 255)
}

/** 状态族三件套（base / hover=+8% 明度 / pressed=-8% 明度），Suppl=base */
function stateFamily(base: string): { color: string; hover: string; pressed: string } {
  return { color: base, hover: shiftLightness(base, 0.08), pressed: shiftLightness(base, -0.08) }
}

/* ------------------------------------------------------------------ */
/* Naive themeOverrides（由令牌程序化生成——两个出口永不漂移）             */
/* ------------------------------------------------------------------ */

function buildOverrides(t: TokenSet, mode: 'dark' | 'light'): GlobalThemeOverrides {
  const success = stateFamily(t.run)
  const warning = stateFamily(t.warn)
  const error = stateFamily(t.stop)
  // 语义底：暗 12% / 亮 10%（规格 §3 chip 口径，Alert 同底）；边框 32%
  const tintAlpha = mode === 'dark' ? 0.12 : 0.1
  const borderAlpha = 0.32
  const shadow1 = `0 1px 2px rgba(${t.shadowRgb}, ${mode === 'dark' ? '0.35' : '0.05'}), 0 1px 3px rgba(${t.shadowRgb}, ${mode === 'dark' ? '0.3' : '0.07'})`
  const shadow2 = `0 4px 14px rgba(${t.shadowRgb}, ${mode === 'dark' ? '0.45' : '0.12'})`
  const shadow3 = `0 12px 36px rgba(${t.shadowRgb}, ${mode === 'dark' ? '0.55' : '0.18'})`
  // 焦点环：2px accent-nav（规格 §3；输入类控件用透明环避免过抢，暗色 45% / 亮色 35%）
  const focusRing = `0 0 0 2px ${rgbaOf(t.accentNav, mode === 'dark' ? 0.45 : 0.35)}`
  // 侧栏当前项（规格 §3 / v2.3）：
  //   亮色 = accent-nav 实底胶囊 + 白字白图标；
  //   暗色 = Material 3 导航指示器思路——accent-nav 20% 混入侧栏底（surface-0）的低彩度
  //   容器底 + 浅色 on-container 文字/图标，悬停提到 28%（不再用高饱和实底胶囊）。
  const navActiveBg = mode === 'dark' ? mixHex(t.accentNav, t.surface0, 0.2) : t.accentNav
  const navActiveBgHover =
    mode === 'dark' ? mixHex(t.accentNav, t.surface0, 0.28) : mixHex('#FFFFFF', t.accentNav, 0.12)
  const navActiveText = mode === 'dark' ? mixHex('#FFFFFF', t.accentNav, 0.82) : '#FFFFFF'

  return {
    common: {
      ...SHAPE,
      ...MOTION,
      ...METRICS,
      fontFamily: FONT_FAMILY,
      fontFamilyMono: FONT_FAMILY_MONO,
      // 主色=钢青族（低饱和；规格 §2 primary 三态直接取令牌）
      primaryColor: t.primary,
      primaryColorHover: t.primaryHover,
      primaryColorPressed: t.primaryPressed,
      primaryColorSuppl: t.primary,
      infoColor: t.primary,
      infoColorHover: t.primaryHover,
      infoColorPressed: t.primaryPressed,
      infoColorSuppl: t.primary,
      // 状态三族：success/warning/error = run/warn/stop（hover/pressed ±8% 明度）
      successColor: success.color,
      successColorHover: success.hover,
      successColorPressed: success.pressed,
      successColorSuppl: success.color,
      warningColor: warning.color,
      warningColorHover: warning.hover,
      warningColorPressed: warning.pressed,
      warningColorSuppl: warning.color,
      errorColor: error.color,
      errorColorHover: error.hover,
      errorColorPressed: error.pressed,
      errorColorSuppl: error.color,
      // 表面三阶 + 浮层：body=surface-0、卡片=surface-1、浮层/chip底/输入底=surface-2
      bodyColor: t.surface0,
      cardColor: t.surface1,
      modalColor: t.surface2,
      popoverColor: t.surface2,
      tableColor: t.surface1,
      tableColorHover: t.surface3,
      actionColor: t.surface2,
      inputColor: t.surface2,
      tagColor: t.surface2,
      hoverColor: t.surface3,
      pressedColor: t.pressed,
      borderColor: t.line,
      dividerColor: mixHex(t.line, t.surface0, 0.55),
      textColorBase: t.text1,
      textColor1: t.text1,
      textColor2: t.text2,
      textColor3: t.text3,
      placeholderColor: t.text3,
      iconColor: t.text2,
      scrollbarColor: rgbaOf(t.text1, 0.22),
      scrollbarColorHover: rgbaOf(t.text1, 0.35),
      // 与 App.vue 全局原生滚动条样式同规格（6px 圆拇指）
      scrollbarWidth: '6px',
      scrollbarHeight: '6px',
      scrollbarBorderRadius: '3px',
      boxShadow1: shadow1,
      boxShadow2: shadow2,
      boxShadow3: shadow3
    },
    Layout: {
      // 侧栏 surface-0 底、顶栏 surface-1 底 + 1px line 边（规格 §3）
      color: t.surface0,
      siderColor: t.surface0,
      headerColor: t.surface1,
      siderBorderColor: t.line,
      headerBorderColor: t.line,
      siderToggleBarColor: t.text3,
      siderToggleBarColorHover: t.primary
    },
    Menu: {
      itemHeight: '40px',
      itemMargin: '4px 10px',
      itemBorderRadius: '20px',
      // 当前项：亮色=accent-nav 实底胶囊+白字；暗色=accent-nav 调的容器底+浅色字
      // （规格 §3 / v2.3；全界面唯一重彩落点）
      itemColorActive: navActiveBg,
      itemColorActiveHover: navActiveBgHover,
      itemColorActiveCollapsed: navActiveBg,
      itemTextColorActive: navActiveText,
      itemTextColorActiveHover: navActiveText,
      itemIconColorActive: navActiveText,
      itemIconColorActiveHover: navActiveText,
      itemTextColorChildActive: t.primary,
      itemTextColorChildActiveHover: t.primary,
      itemIconColorChildActive: t.primary,
      itemIconColorChildActiveHover: t.primary,
      itemColorHover: t.surface3,
      itemTextColor: t.text2,
      itemTextColorHover: t.text1,
      itemIconColor: t.text3,
      itemIconColorHover: t.text2,
      arrowColor: t.text3,
      arrowColorHover: t.text2,
      arrowColorActive: navActiveText,
      arrowColorChildActive: t.primary,
      // 分组标题 text-3（规格 §3；12px 为 Naive 默认，不加字距装饰）
      groupTextColor: t.text3
    },
    Button: {
      heightTiny: '24px',
      heightSmall: '30px',
      heightMedium: '36px',
      heightLarge: '42px',
      borderRadiusTiny: '6px',
      borderRadiusSmall: '8px',
      borderRadiusMedium: '8px',
      borderRadiusLarge: '10px',
      paddingMedium: '0 16px',
      fontWeight: '500',
      // 主按钮=primary 实底 + 深色字（暗取各主题 onPrimary / 亮白字，规格 §3/§6）
      colorPrimary: t.primary,
      colorHoverPrimary: t.primaryHover,
      colorPressedPrimary: t.primaryPressed,
      borderPrimary: t.primary,
      borderHoverPrimary: t.primaryHover,
      borderPressedPrimary: t.primaryPressed,
      textColorPrimary: t.onPrimary,
      textColorHoverPrimary: t.onPrimary,
      textColorPressedPrimary: t.onPrimary
    },
    Card: {
      // 卡片圆角 10px + 1px line（规格 §2/§3；无彩条，hover 只提亮 border 由视图层落实）
      borderRadius: '10px',
      borderColor: t.line,
      boxShadow: shadow1,
      titleFontSizeMedium: '16px',
      titleFontWeight: '600',
      paddingMedium: '20px'
    },
    Input: {
      borderRadius: '8px',
      heightMedium: '36px',
      border: `1px solid ${t.line}`,
      borderHover: `1px solid ${t.primaryHover}`,
      borderFocus: `1px solid ${t.primary}`,
      // 焦点环=accent-nav（规格 §3：accent-nav 只出现在导航当前项与焦点环）
      boxShadowFocus: focusRing,
      color: t.surface2,
      colorFocus: t.surface2,
      caretColor: t.primary
    },
    DataTable: {
      borderRadius: '10px',
      // 表头 surface-2、表体 surface-1（规格 §2 Naive 映射）。
      // 悬停色不在这里写：固定列（fixed）贴在别的列上面，单元格背景必须完全不透明，
      // 否则悬停时被盖住的文字会透出来、和按钮叠在一起。交给 naive-ui 把
      // common.tableColorHover（surface-3 叠色）和底色合成，得到不透明的悬停色。
      thColor: t.surface2,
      borderColor: mixHex(t.line, t.surface0, 0.55),
      thFontWeight: '600',
      thTextColor: t.text2,
      lineHeight: '1.5',
      thPaddingMedium: '10px 12px',
      tdPaddingMedium: '10px 12px'
    },
    Tag: {
      // chip/tag 圆角全圆（规格 §3）
      borderRadius: '999px'
    },
    Alert: {
      borderRadius: '10px',
      titleFontWeight: '600',
      // 语义 12%（亮 10%）底 + 32% 边——与 chip 同口径
      colorInfo: mixHex(t.primary, t.surface1, tintAlpha),
      borderInfo: `1px solid ${mixHex(t.primary, t.surface1, borderAlpha)}`,
      colorSuccess: mixHex(t.run, t.surface1, tintAlpha),
      borderSuccess: `1px solid ${mixHex(t.run, t.surface1, borderAlpha)}`,
      colorWarning: mixHex(t.warn, t.surface1, tintAlpha),
      borderWarning: `1px solid ${mixHex(t.warn, t.surface1, borderAlpha)}`,
      colorError: mixHex(t.stop, t.surface1, tintAlpha),
      borderError: `1px solid ${mixHex(t.stop, t.surface1, borderAlpha)}`
    },
    Tabs: {
      tabBorderRadius: '8px',
      tabColorSegment: t.surface2,
      tabTextColorSegment: t.text2,
      tabTextColorActiveSegment: t.text1
    },
    Modal: {
      borderRadius: '16px',
      boxShadow: shadow3
    },
    Dropdown: {
      borderRadius: '10px',
      boxShadow: shadow2,
      optionColorHover: t.surface3,
      optionColorActive: t.pressed,
      optionTextColorActive: t.text1
    },
    Popover: {
      borderRadius: '10px',
      boxShadow: shadow2
    },
    Tooltip: {
      borderRadius: '8px'
    },
    Descriptions: {
      borderRadius: '10px',
      borderColor: t.line,
      thColor: t.surface2,
      thFontWeight: '600',
      thTextColor: t.text2
    },
    Switch: {
      railColorActive: t.primary,
      boxShadowFocus: focusRing
    },
    Form: {
      labelFontWeight: '500',
      labelTextColor: t.text2
    }
  }
}

/** 全部 3 主题 × 暗/亮 Naive themeOverrides（与 DG_CSS_VARS 同源程序化生成） */
export const THEME_OVERRIDES: Record<Palette, { light: GlobalThemeOverrides; dark: GlobalThemeOverrides }> = {
  wood: {
    light: buildOverrides(TOKENS.wood.light, 'light'),
    dark: buildOverrides(TOKENS.wood.dark, 'dark')
  },
  indigo: {
    light: buildOverrides(TOKENS.indigo.light, 'light'),
    dark: buildOverrides(TOKENS.indigo.dark, 'dark')
  },
  bright: {
    light: buildOverrides(TOKENS.bright.light, 'light'),
    dark: buildOverrides(TOKENS.bright.dark, 'dark')
  }
}

/** 按 (palette, mode) 取 Naive themeOverrides */
export function getThemeOverrides(palette: Palette, mode: ThemeMode): GlobalThemeOverrides {
  return THEME_OVERRIDES[palette][mode]
}

/** 按 (palette, mode) 取 --dg-* CSS 变量表 */
export function getCssVars(palette: Palette, mode: ThemeMode): Record<string, string> {
  return DG_CSS_VARS[palette][mode]
}

/** 兼容既有导出：预装默认主题 indigo 的亮/暗 themeOverrides（fonts.test 等既有消费方） */
export const lightThemeOverrides: GlobalThemeOverrides = THEME_OVERRIDES.indigo.light

export const darkThemeOverrides: GlobalThemeOverrides = THEME_OVERRIDES.indigo.dark
