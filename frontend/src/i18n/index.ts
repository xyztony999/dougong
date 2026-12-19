/**
 * 界面文案 i18n 核心（v0.8.0 双语文案基建，零第三方依赖）。
 *
 * 约定（详见 ./README.md）：
 * - 源语言是简体中文：代码里直接写中文原文，经 t('中文原文') 取出当前语言的文案；
 * - zh-CN 原样返回（只做 {name} 占位符插值），en-US 查英文字典，查不到回落中文；
 * - 字典键 = 中文原文（含占位符原样），值 = 英文；
 * - currentLang 是响应式 ref：模板/computed 里调用 t() 会自动随语言切换刷新；
 *   模块顶层常量的求值不要直接调 t()（用 translatedRecord 或在使用时再调 t）。
 */
import { ref } from 'vue'
import { EN_US_DICT } from './locales/en-US'

export type Lang = 'zh-CN' | 'en-US'

/** 支持的语言（顺序即选择器顺序） */
export const SUPPORTED_LANGS: readonly Lang[] = ['zh-CN', 'en-US']

/** 源语言 / 回落语言 */
export const DEFAULT_LANG: Lang = 'zh-CN'

export function isLang(value: unknown): value is Lang {
  return value === 'zh-CN' || value === 'en-US'
}

/** 当前界面语言（响应式；默认 zh-CN） */
export const currentLang = ref<Lang>(DEFAULT_LANG)

/** 切换当前界面语言（非法值忽略） */
export function setLang(lang: Lang): void {
  if (isLang(lang)) currentLang.value = lang
}

/** 回到默认语言（测试复位用；业务切换走 setLang） */
export function resetLang(): void {
  currentLang.value = DEFAULT_LANG
}

/** 占位符：`{name}`，name 为字母/数字/下划线 */
const PLACEHOLDER = /\{([A-Za-z0-9_]+)\}/g

/**
 * `{name}` 插值：只替换 params 里确实存在的键；params 没有的占位符原样保留
 * （避免把代码片段或 JSON 里的花括号误当占位符）。
 */
export function interpolate(
  template: string,
  params?: Record<string, string | number>
): string {
  if (params === undefined) return template
  return template.replace(PLACEHOLDER, (whole, name: string) =>
    Object.prototype.hasOwnProperty.call(params, name) ? String(params[name]) : whole
  )
}

/** 开发期缺失词条警告（同一词条只提醒一次，避免刷屏） */
const warnedMissing = new Set<string>()

function isDev(): boolean {
  try {
    return import.meta.env?.DEV === true
  } catch {
    return false
  }
}

function warnMissing(key: string): void {
  if (!isDev() || warnedMissing.has(key)) return
  warnedMissing.add(key)
  console.warn(`[i18n] en-US 缺少词条，已回落中文：${key}`)
}

/**
 * 取当前语言的文案并做 `{name}` 插值。
 * - zh-CN：返回中文原文（仅插值，忽略 ctx）；
 * - en-US：查英文字典（键=中文原文），命中返回英文（插值），未命中回落中文并在开发期警告；
 *   传了 ctx（语境）时优先查 `中文原文 [ctx]` 语境词条，缺省回落到基础词条。
 *
 * 语境用于同一中文原文在不同语境需要不同英文的情形（例如「关闭」按钮=Close、
 * 开关状态=Off）：调用 `t('关闭', undefined, 'state')`，字典里写 `'关闭 [state]': 'Off'`。
 *
 * 注意：t 依赖响应式的 currentLang，必须在模板 / computed / 函数等求值期调用，
 * 不要在模块顶层的常量表里直接固化结果。
 */
export function t(
  msg: string,
  params?: Record<string, string | number>,
  ctx?: string
): string {
  if (currentLang.value === 'zh-CN') return interpolate(msg, params)
  const scoped = ctx !== undefined && ctx !== '' ? EN_US_DICT[`${msg} [${ctx}]`] : undefined
  const en = scoped !== undefined ? scoped : EN_US_DICT[msg]
  if (en === undefined) {
    warnMissing(msg)
    return interpolate(msg, params)
  }
  return interpolate(en, params)
}

/**
 * 把「中文原文表」转成按当前语言取值、且响应式的只读记录：
 * 每个键仍是普通属性访问（`MAP[key]` 返回 string），内部是 getter 调 t(中文原文)。
 * 用于模块顶层不可变的文案映射（错误文案表、NAV_TEXT、审计动作释义表等）——
 * 它们不能在模块加载时固化 t() 的结果，否则切语言不会跟着变。
 */
export function translatedRecord<T extends Record<string, string>>(raw: T): T {
  const out: Record<string, string> = {}
  for (const key of Object.keys(raw)) {
    const source = raw[key]
    Object.defineProperty(out, key, {
      enumerable: true,
      configurable: false,
      get(): string {
        return t(source)
      }
    })
  }
  return out as T
}
