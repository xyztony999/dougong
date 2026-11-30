/**
 * 品牌主题（Material 借鉴 × 斗拱品牌，2026-11-30 视觉轮）：
 * 不迁移框架，仅经 Naive UI themeOverrides 设计令牌移植 Material 的视觉语言——
 * 色调表面（tonal surface）、状态层（hover/pressed 透明叠色）、形状阶梯、
 * MD 标准运动曲线。品牌色取自 public/favicon.svg 既有两色：
 * 墨青 #2E3742（斗）→ 主色 slate 色调阶；朱红 #D9482B（拱）→ 侧栏导航
 * 当前项胶囊（MD3 navigation active indicator），是全界面唯一的重彩落点。
 * 暗色为一等公民：dark 覆盖层叠在 naive darkTheme 之上，保留首启修复轮的
 * placeholder/icon 对比度微调。
 */
import type { GlobalThemeOverrides } from 'naive-ui'

/** 品牌原色（logo 取样，勿随手改——改了要与 favicon.svg 同步） */
export const BRAND_INK = '#2E3742'
export const BRAND_VERMILION = '#D9482B'

/** 字体：Roboto 优先拉丁（Material 字面），CJK 落系统字体——面板离线可用，不引 webfont */
const FONT_FAMILY =
  'Roboto, "Helvetica Neue", "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", "Noto Sans CJK SC", sans-serif'
const FONT_FAMILY_MONO =
  '"JetBrains Mono", "Cascadia Code", Consolas, "Courier New", monospace'

/** 形状阶梯（MD3 shape scale 的工具化收束：按钮不做全圆，导航胶囊做全圆） */
const SHAPE = {
  borderRadiusSmall: '6px',
  borderRadius: '8px'
} as const

/** MD 标准曲线（emphasized 收束版）：所有组件过渡共用 */
const MOTION = {
  cubicBezierEaseInOut: '0.2, 0, 0, 1',
  cubicBezierEaseOut: '0, 0, 0.2, 1',
  cubicBezierEaseIn: '0.4, 0, 1, 1'
} as const

/** 两套主题共用的控件度量（MUI 默认行高：medium 36） */
const METRICS = {
  heightMedium: '36px',
  lineHeight: '1.6'
} as const

/** ---- 亮色 ---- */
export const lightThemeOverrides: GlobalThemeOverrides = {
  common: {
    ...SHAPE,
    ...MOTION,
    ...METRICS,
    fontFamily: FONT_FAMILY,
    fontFamilyMono: FONT_FAMILY_MONO,
    // 主色=墨青色调阶（tone≈38/45/30）
    primaryColor: '#40596F',
    primaryColorHover: '#4B6A84',
    primaryColorPressed: '#35495C',
    primaryColorSuppl: '#40596F',
    infoColor: '#40596F',
    infoColorHover: '#4B6A84',
    infoColorPressed: '#35495C',
    infoColorSuppl: '#40596F',
    successColor: '#2F7D5B',
    successColorHover: '#3A8F6B',
    successColorPressed: '#266A4D',
    successColorSuppl: '#2F7D5B',
    warningColor: '#B7791F',
    warningColorHover: '#C98A2E',
    warningColorPressed: '#9C6617',
    warningColorSuppl: '#B7791F',
    errorColor: '#C62828',
    errorColorHover: '#D43A3A',
    errorColorPressed: '#A91F1F',
    errorColorSuppl: '#C62828',
    // 表面色调分层：body 冷灰纸面 → 卡片纯白（MD3 surface hierarchy）
    bodyColor: '#F4F6F8',
    cardColor: '#FFFFFF',
    modalColor: '#FFFFFF',
    popoverColor: '#FFFFFF',
    tableColor: '#FFFFFF',
    tableColorHover: 'rgba(64, 89, 111, 0.05)',
    actionColor: '#F4F6F8',
    inputColor: '#FFFFFF',
    tagColor: '#EEF2F5',
    hoverColor: 'rgba(64, 89, 111, 0.07)',
    pressedColor: 'rgba(64, 89, 111, 0.11)',
    borderColor: '#E1E6EB',
    dividerColor: '#EAEFF3',
    textColorBase: '#1F262E',
    textColor1: '#1F262E',
    textColor2: '#55616D',
    textColor3: '#8A95A1',
    placeholderColor: '#98A2AD',
    iconColor: '#7A8794',
    scrollbarColor: 'rgba(31, 38, 46, 0.22)',
    scrollbarColorHover: 'rgba(31, 38, 46, 0.35)',
    // 与 App.vue 全局原生滚动条样式同规格（6px 圆拇指）
    scrollbarWidth: '6px',
    scrollbarHeight: '6px',
    scrollbarBorderRadius: '3px',
    // MUI 式软环境影：两层浅影 + 发丝边框承担主要分层
    boxShadow1: '0 1px 2px rgba(18, 26, 34, 0.05), 0 1px 3px rgba(18, 26, 34, 0.07)',
    boxShadow2: '0 4px 14px rgba(18, 26, 34, 0.12)',
    boxShadow3: '0 12px 36px rgba(18, 26, 34, 0.18)'
  },
  Layout: {
    color: '#F4F6F8',
    siderColor: '#FFFFFF',
    headerColor: '#FFFFFF',
    siderBorderColor: '#E1E6EB',
    headerBorderColor: '#E1E6EB',
    siderToggleBarColor: '#C6CFD8',
    siderToggleBarColorHover: '#4B6A84'
  },
  Menu: {
    itemHeight: '40px',
    itemMargin: '4px 10px',
    itemBorderRadius: '20px',
    // 朱红胶囊（vermilion tone90 容器 + tone30 文字）：导航当前项=全界面唯一重彩
    itemColorActive: '#F7DFD5',
    itemColorActiveHover: '#F3D2C4',
    itemColorActiveCollapsed: '#F7DFD5',
    itemTextColorActive: '#8A2E14',
    itemTextColorActiveHover: '#8A2E14',
    itemIconColorActive: '#B3401F',
    itemIconColorActiveHover: '#B3401F',
    itemTextColorChildActive: '#40596F',
    itemTextColorChildActiveHover: '#40596F',
    itemIconColorChildActive: '#40596F',
    itemIconColorChildActiveHover: '#40596F',
    itemColorHover: 'rgba(64, 89, 111, 0.07)',
    itemTextColor: '#3D4854',
    itemTextColorHover: '#1F262E',
    itemIconColor: '#7A8794',
    itemIconColorHover: '#55616D',
    arrowColor: '#8A95A1',
    arrowColorHover: '#55616D',
    arrowColorActive: '#B3401F',
    arrowColorChildActive: '#40596F'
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
    colorPrimary: '#40596F',
    colorHoverPrimary: '#4B6A84',
    colorPressedPrimary: '#35495C',
    borderPrimary: '#40596F',
    borderHoverPrimary: '#4B6A84',
    borderPressedPrimary: '#35495C',
    textColorPrimary: '#FFFFFF',
    textColorHoverPrimary: '#FFFFFF',
    textColorPressedPrimary: '#FFFFFF'
  },
  Card: {
    borderRadius: '12px',
    borderColor: '#E1E6EB',
    boxShadow: '0 1px 2px rgba(18, 26, 34, 0.05), 0 1px 3px rgba(18, 26, 34, 0.07)',
    titleFontSizeMedium: '16px',
    titleFontWeight: '600',
    paddingMedium: '20px'
  },
  Input: {
    borderRadius: '8px',
    heightMedium: '36px',
    border: '1px solid #D6DDE4',
    borderHover: '1px solid #4B6A84',
    borderFocus: '1px solid #40596F',
    boxShadowFocus: '0 0 0 2px rgba(64, 89, 111, 0.18)',
    color: '#FFFFFF',
    colorFocus: '#FFFFFF',
    caretColor: '#40596F'
  },
  DataTable: {
    borderRadius: '12px',
    thColor: '#F4F6F8',
    borderColor: '#EAEFF3',
    tdColorHover: 'rgba(64, 89, 111, 0.05)',
    thFontWeight: '600',
    thTextColor: '#55616D',
    lineHeight: '1.5',
    thPaddingMedium: '10px 12px',
    tdPaddingMedium: '10px 12px'
  },
  Tag: {
    borderRadius: '6px'
  },
  Alert: {
    borderRadius: '10px',
    titleFontWeight: '600',
    colorInfo: '#EFF4F8',
    borderInfo: '1px solid #C9D6E2',
    colorSuccess: '#EDF5F0',
    borderSuccess: '1px solid #C8E0D2',
    colorWarning: '#FBF3E4',
    borderWarning: '1px solid #EAD9B8',
    colorError: '#FBEDEC',
    borderError: '1px solid #EFC9C6'
  },
  Tabs: {
    tabBorderRadius: '8px',
    tabColorSegment: '#EEF2F5',
    tabTextColorSegment: '#55616D',
    tabTextColorActiveSegment: '#1F262E'
  },
  Modal: {
    borderRadius: '16px',
    boxShadow: '0 12px 36px rgba(18, 26, 34, 0.18)'
  },
  Dropdown: {
    borderRadius: '10px',
    boxShadow: '0 4px 14px rgba(18, 26, 34, 0.12)',
    optionColorHover: 'rgba(64, 89, 111, 0.07)',
    optionColorActive: 'rgba(64, 89, 111, 0.11)',
    optionTextColorActive: '#1F262E'
  },
  Popover: {
    borderRadius: '10px',
    boxShadow: '0 4px 14px rgba(18, 26, 34, 0.12)'
  },
  Tooltip: {
    borderRadius: '8px'
  },
  Descriptions: {
    borderRadius: '10px',
    borderColor: '#E1E6EB',
    thColor: '#F4F6F8',
    thFontWeight: '600',
    thTextColor: '#55616D'
  },
  Switch: {
    railColorActive: '#40596F',
    boxShadowFocus: '0 0 0 2px rgba(64, 89, 111, 0.18)'
  },
  Form: {
    labelFontWeight: '500',
    labelTextColor: '#3D4854'
  }
}

/** ---- 暗色（叠在 naive darkTheme 之上） ---- */
export const darkThemeOverrides: GlobalThemeOverrides = {
  common: {
    ...SHAPE,
    ...MOTION,
    ...METRICS,
    fontFamily: FONT_FAMILY,
    fontFamilyMono: FONT_FAMILY_MONO,
    // 主色=墨青 tone≈78（暗底浅主色，MD3 dark primary）
    primaryColor: '#A9C0D6',
    primaryColorHover: '#B9CEE0',
    primaryColorPressed: '#93ADC6',
    primaryColorSuppl: '#A9C0D6',
    infoColor: '#A9C0D6',
    infoColorHover: '#B9CEE0',
    infoColorPressed: '#93ADC6',
    infoColorSuppl: '#A9C0D6',
    successColor: '#7CC9A5',
    successColorHover: '#8FD6B5',
    successColorPressed: '#69B892',
    successColorSuppl: '#7CC9A5',
    warningColor: '#E2B96B',
    warningColorHover: '#ECC784',
    warningColorPressed: '#D3A754',
    warningColorSuppl: '#E2B96B',
    errorColor: '#EF8A80',
    errorColorHover: '#F5A098',
    errorColorPressed: '#E07268',
    errorColorSuppl: '#EF8A80',
    // 蓝黑表面分层（取 logo 墨青的深色调，非纯黑）：body → 卡片 → 浮层
    bodyColor: '#12161B',
    cardColor: '#1A2027',
    modalColor: '#1E252D',
    popoverColor: '#232B34',
    tableColor: '#1A2027',
    tableColorHover: 'rgba(169, 192, 214, 0.07)',
    actionColor: '#232B34',
    inputColor: '#161B21',
    tagColor: '#232B34',
    hoverColor: 'rgba(255, 255, 255, 0.07)',
    pressedColor: 'rgba(255, 255, 255, 0.11)',
    borderColor: '#2C353F',
    dividerColor: '#262E37',
    textColorBase: '#E6EAF0',
    textColor1: '#E6EAF0',
    textColor2: '#9AA7B4',
    textColor3: '#6E7B88',
    // 首启 UI 缺陷修复轮保留：placeholder/icon 对比度微调
    placeholderColor: 'rgba(255, 255, 255, 0.55)',
    iconColor: 'rgba(255, 255, 255, 0.6)',
    scrollbarColor: 'rgba(230, 234, 240, 0.22)',
    scrollbarColorHover: 'rgba(230, 234, 240, 0.35)',
    scrollbarWidth: '6px',
    scrollbarHeight: '6px',
    scrollbarBorderRadius: '3px',
    boxShadow1: '0 1px 2px rgba(0, 0, 0, 0.35), 0 1px 3px rgba(0, 0, 0, 0.3)',
    boxShadow2: '0 4px 14px rgba(0, 0, 0, 0.45)',
    boxShadow3: '0 12px 36px rgba(0, 0, 0, 0.55)'
  },
  Layout: {
    color: '#12161B',
    siderColor: '#161B21',
    headerColor: '#161B21',
    siderBorderColor: '#262E37',
    headerBorderColor: '#262E37',
    siderToggleBarColor: '#3A444F',
    siderToggleBarColorHover: '#A9C0D6'
  },
  Menu: {
    itemHeight: '40px',
    itemMargin: '4px 10px',
    itemBorderRadius: '20px',
    // 朱红胶囊暗色形态（tone30 容器 + tone90 文字）
    itemColorActive: '#5C2413',
    itemColorActiveHover: '#6B2E1B',
    itemColorActiveCollapsed: '#5C2413',
    itemTextColorActive: '#F5C9B8',
    itemTextColorActiveHover: '#F5C9B8',
    itemIconColorActive: '#EE9C80',
    itemIconColorActiveHover: '#EE9C80',
    itemTextColorChildActive: '#A9C0D6',
    itemTextColorChildActiveHover: '#A9C0D6',
    itemIconColorChildActive: '#A9C0D6',
    itemIconColorChildActiveHover: '#A9C0D6',
    itemColorHover: 'rgba(255, 255, 255, 0.07)',
    itemTextColor: '#C3CDD7',
    itemTextColorHover: '#E6EAF0',
    itemIconColor: 'rgba(255, 255, 255, 0.6)',
    itemIconColorHover: 'rgba(255, 255, 255, 0.78)',
    arrowColor: '#6E7B88',
    arrowColorHover: '#9AA7B4',
    arrowColorActive: '#EE9C80',
    arrowColorChildActive: '#A9C0D6'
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
    // MD3 dark filled button：浅主色底 + 深墨字
    colorPrimary: '#A9C0D6',
    colorHoverPrimary: '#B9CEE0',
    colorPressedPrimary: '#93ADC6',
    borderPrimary: '#A9C0D6',
    borderHoverPrimary: '#B9CEE0',
    borderPressedPrimary: '#93ADC6',
    textColorPrimary: '#16222C',
    textColorHoverPrimary: '#16222C',
    textColorPressedPrimary: '#16222C'
  },
  Card: {
    borderRadius: '12px',
    borderColor: '#2C353F',
    boxShadow: '0 1px 2px rgba(0, 0, 0, 0.35), 0 1px 3px rgba(0, 0, 0, 0.3)',
    titleFontSizeMedium: '16px',
    titleFontWeight: '600',
    paddingMedium: '20px'
  },
  Input: {
    borderRadius: '8px',
    heightMedium: '36px',
    border: '1px solid #333D48',
    borderHover: '1px solid #A9C0D6',
    borderFocus: '1px solid #A9C0D6',
    boxShadowFocus: '0 0 0 2px rgba(169, 192, 214, 0.22)',
    color: '#161B21',
    colorFocus: '#161B21',
    caretColor: '#A9C0D6'
  },
  DataTable: {
    borderRadius: '12px',
    thColor: '#161B21',
    borderColor: '#262E37',
    tdColorHover: 'rgba(169, 192, 214, 0.07)',
    thFontWeight: '600',
    thTextColor: '#9AA7B4',
    lineHeight: '1.5',
    thPaddingMedium: '10px 12px',
    tdPaddingMedium: '10px 12px'
  },
  Tag: {
    borderRadius: '6px'
  },
  Alert: {
    borderRadius: '10px',
    titleFontWeight: '600',
    colorInfo: '#1C2733',
    borderInfo: '1px solid #31465A',
    colorSuccess: '#1B2A23',
    borderSuccess: '1px solid #2F4A3C',
    colorWarning: '#2E2617',
    borderWarning: '1px solid #57472A',
    colorError: '#33201E',
    borderError: '1px solid #5C332E'
  },
  Tabs: {
    tabBorderRadius: '8px',
    tabColorSegment: '#232B34',
    tabTextColorSegment: '#9AA7B4',
    tabTextColorActiveSegment: '#E6EAF0'
  },
  Modal: {
    borderRadius: '16px',
    boxShadow: '0 12px 36px rgba(0, 0, 0, 0.55)'
  },
  Dropdown: {
    borderRadius: '10px',
    boxShadow: '0 4px 14px rgba(0, 0, 0, 0.45)',
    optionColorHover: 'rgba(255, 255, 255, 0.07)',
    optionColorActive: 'rgba(255, 255, 255, 0.11)',
    optionTextColorActive: '#E6EAF0'
  },
  Popover: {
    borderRadius: '10px',
    boxShadow: '0 4px 14px rgba(0, 0, 0, 0.45)'
  },
  Tooltip: {
    borderRadius: '8px'
  },
  Descriptions: {
    borderRadius: '10px',
    borderColor: '#2C353F',
    thColor: '#161B21',
    thFontWeight: '600',
    thTextColor: '#9AA7B4'
  },
  Switch: {
    railColorActive: '#A9C0D6',
    boxShadowFocus: '0 0 0 2px rgba(169, 192, 214, 0.22)'
  },
  Form: {
    labelFontWeight: '500',
    labelTextColor: '#C3CDD7'
  }
}