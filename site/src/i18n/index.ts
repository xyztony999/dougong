/**
 * 官网 UI 字典（扁平语义键；zh-CN.json / en-US.json 键集、占位符一致由 scripts/help/cli.mjs 校验）。
 * URL 前缀决定当前语言（/ 中文、/en/ 英文），由路由 meta.lang 与 setSiteLang 同步。
 */
import { ref } from 'vue'
import type { HelpLang } from '../types/help'
import zhCN from './zh-CN.json'
import enUS from './en-US.json'

export type SiteLang = HelpLang

export const dictionaries: Record<SiteLang, Record<string, string>> = {
  'zh-CN': zhCN as Record<string, string>,
  'en-US': enUS as Record<string, string>
}

export const siteLang = ref<SiteLang>('zh-CN')

export function setSiteLang(lang: SiteLang): void {
  siteLang.value = lang
}

export function isSiteLang(value: unknown): value is SiteLang {
  return value === 'zh-CN' || value === 'en-US'
}

export function translate(
  lang: SiteLang,
  key: string,
  params?: Record<string, string | number>
): string {
  const template = dictionaries[lang][key]
  if (template === undefined) return key
  if (params === undefined) return template
  return template.replace(/\{([A-Za-z0-9_]+)\}/g, (match, name: string) => {
    const value = params[name]
    return value === undefined ? match : String(value)
  })
}

/** 当前界面语言翻译（模板/计算属性中调用时读取 siteLang 保持响应式） */
export function t(key: string, params?: Record<string, string | number>): string {
  return translate(siteLang.value, key, params)
}
