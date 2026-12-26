/**
 * 站点通用纯函数：基础路径拼接、语言路由切换、查询参数解析、错误码引用跳转、剪贴板降级。
 */
import type { HelpErrorCodeCatalog, HelpLang } from '../types/help'
import { HELP_SEARCH_MAX_QUERY_LENGTH } from '../types/help'

/** 站内绝对路径补 base（SITE_BASE 子路径部署：资源与链接都位于 base 之下） */
export function withBase(path: string): string {
  const rawBase = import.meta.env.BASE_URL || '/'
  const base = rawBase.endsWith('/') ? rawBase : `${rawBase}/`
  if (path === '' || path === '/') return base
  return `${base.replace(/\/$/, '')}/${path.replace(/^\/+/, '')}`
}

/** 当前语言下的站内路径（不含 base） */
export function langPath(lang: HelpLang, path: string): string {
  const clean = path.startsWith('/') ? path : `/${path}`
  if (lang === 'zh-CN') return clean === '/' ? '/' : clean.replace(/^\/en(?=\/|$)/, '') || '/'
  if (clean === '/' || clean === '/en') return '/en'
  return clean.startsWith('/en/') ? clean : `/en${clean}`
}

/**
 * 语言切换等价路由（help-frontend-contract §4.5 / guest PageSpec 4.1.1）：
 * 首页 / 文档站 / 搜索 / 错误码大全 / 文档页 / 下载页保持等价位置；
 * 404 由调用方按目标语言首页处理。
 */
export function switchLanguagePath(currentPath: string, currentLang: HelpLang): string {
  const clean = currentPath === '' ? '/' : currentPath
  if (currentLang === 'zh-CN') {
    if (clean === '/') return '/en'
    if (clean.startsWith('/en')) return clean
    return `/en${clean}`
  }
  if (clean === '/' || clean === '/en' || clean === '/en/') return '/'
  if (clean.startsWith('/en/')) return clean.slice(3) || '/'
  return clean
}

export function queryString(value: unknown): string {
  if (typeof value === 'string') return value
  if (Array.isArray(value)) {
    for (const item of value) {
      if (typeof item === 'string') return item
    }
  }
  return ''
}

export function normalizeKeywordParam(value: unknown): string {
  return queryString(value).trim().slice(0, HELP_SEARCH_MAX_QUERY_LENGTH)
}

export function validFamily(value: unknown, families: readonly string[]): string | undefined {
  const raw = queryString(value).trim()
  if (raw === '') return undefined
  return families.includes(raw) ? raw : undefined
}

export function validModule(value: unknown, modules: readonly string[]): string | undefined {
  const raw = queryString(value).trim()
  if (raw === '') return undefined
  return modules.includes(raw) ? raw : undefined
}

export function moduleOptions(catalog: HelpErrorCodeCatalog): string[] {
  const out: string[] = []
  const seen = new Set<string>()
  for (const entry of catalog.entries) {
    if (!seen.has(entry.module)) {
      seen.add(entry.module)
      out.push(entry.module)
    }
  }
  return out
}

export interface RelatedErrorTarget {
  code?: string
  family?: string
  keyword?: string
}

/** 文档 relatedErrorCodes 元素映射（与面板 helpUtils.relatedErrorTarget 同口径） */
export function relatedErrorTarget(value: string, catalog: HelpErrorCodeCatalog): RelatedErrorTarget {
  const raw = value.trim()
  const upper = raw.toUpperCase()
  const exact = catalog.entries.find((entry) => entry.code.toUpperCase() === upper)
  if (exact !== undefined) return { code: exact.code }
  const probe = raw.endsWith('_') ? raw.slice(0, -1) : raw
  if (probe !== '' && catalog.families.includes(probe)) return { family: probe }
  return { keyword: raw }
}

export function prefersReducedMotion(): boolean {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') return false
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

export async function copyText(text: string): Promise<boolean> {
  try {
    if (typeof navigator === 'undefined' || navigator.clipboard === undefined) return false
    await navigator.clipboard.writeText(text)
    return true
  } catch {
    return false
  }
}

export function selectElementText(el: Element | null): void {
  if (el === null || typeof window === 'undefined' || typeof document === 'undefined') return
  const selection = window.getSelection()
  if (selection === null) return
  const range = document.createRange()
  range.selectNodeContents(el)
  selection.removeAllRanges()
  selection.addRange(range)
}

export function absoluteSiteUrl(path: string): string {
  if (typeof window === 'undefined') return path
  return `${window.location.origin}${withBase(path)}`
}
