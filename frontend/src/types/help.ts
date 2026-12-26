/**
 * help（帮助与文档）前端类型、常量与字段取值助手 —— 与 api-help.md v1.0 §3.5 /
 * help-frontend-contract.md v1.0 §5 逐字段对齐（面板内置帮助，纯本地静态数据，0 新增 HTTP 接口）。
 *
 * 约定：
 * - 生成 JSON 来自构建期 `scripts/help/cli.mjs build --target frontend`（`@/generated/help/*.json`），
 *   目录不入库；可空字段逐形状显式 `| null`（JSON null ≠ TS undefined）。
 * - 枚举取值（help_doc_category / help_doc_lang / help_site_theme）与 04-business-enum.md 定稿同值，
 *   字典在 types/enums.ts（S8 单一事实源）；本文件不内联重定义枚举。
 * - 本模块无 DTO 凭据 / 写字段；`source` / `order` / `schemaVersion` 为数据内部字段，不向用户展示。
 */
import type { HelpDocCategory, HelpLang, HelpSiteTheme } from './enums'

export type { HelpDocCategory, HelpLang, HelpSiteTheme }

/* ------------------------------------------------------------------ */
/* §3.5 共享生成数据类型（面板与官网同形；权威源 api-help.md §3.5）     */
/* ------------------------------------------------------------------ */

export interface HelpMeta {
  schemaVersion: 1
  languages: HelpLang[]
  docCount: number
  errorCount: number
  categories: { category: HelpDocCategory; order: number }[]
}

export interface HelpNavDoc {
  slug: string
  title: string
  summary: string
  order: number
  updated: string
}

export interface HelpNavCategory {
  category: HelpDocCategory
  title: string
  order: number
  docs: HelpNavDoc[]
}

export interface HelpNav {
  schemaVersion: 1
  lang: HelpLang
  categories: HelpNavCategory[]
}

export interface HelpDocHeading {
  id: string
  level: 2 | 3 | 4
  text: string
}

export interface HelpDoc {
  slug: string
  lang: HelpLang
  title: string
  summary: string
  category: HelpDocCategory
  order: number
  updated: string
  modules: string[]
  relatedErrorCodes: string[]
  source: string | null
  html: string
  headings: HelpDocHeading[]
  prev: string | null
  next: string | null
}

export interface HelpDocs {
  schemaVersion: 1
  lang: HelpLang
  docs: Record<string, HelpDoc>
}

export interface HelpErrorCodeEntry {
  code: string
  family: string
  module: string
  messageZh: string
  messageEn: string
  meaningZh: string
  meaningEn: string
  triggerZh: string
  triggerEn: string
  suggestionZh: string
  suggestionEn: string
  relatedInterfaces: string[]
  order: number
}

export interface HelpErrorCodeCatalog {
  schemaVersion: 1
  total: number
  families: string[]
  entries: HelpErrorCodeEntry[]
}

export interface HelpSearchDocRecord {
  slug: string
  title: string
  summary: string
  category: HelpDocCategory
  text: string
  headings: string[]
  relatedErrorCodes: string[]
}

export interface HelpSearchErrorRecord {
  code: string
  family: string
  module: string
  message: string
  meaning: string
  trigger: string
  suggestion: string
  interfaces: string[]
}

export interface HelpSearchIndex {
  schemaVersion: 1
  lang: HelpLang
  docs: HelpSearchDocRecord[]
  errors: HelpSearchErrorRecord[]
}

export type HelpSearchResult =
  | {
      type: 'error'
      score: number
      code: string
      family: string
      module: string
      title: string
      excerpt: string
    }
  | {
      type: 'doc'
      score: number
      slug: string
      title: string
      category: HelpDocCategory
      excerpt: string
    }

export interface HelpReleaseAsset {
  name: string
  url: string
}

export interface HelpReleaseEntry {
  tag: string
  version: string
  date: string
  notes: string
  notesEn: string
  summary: string
  summaryEn: string
  releaseUrl: string
  assets: HelpReleaseAsset[]
  latest: boolean
}

export interface HelpVersionManifest {
  schemaVersion: 1
  latest: string | null
  releases: HelpReleaseEntry[]
}

export interface HelpBilingualText {
  zh: string
  en: string
}

export interface HelpDownloadGuide {
  schemaVersion: 1
  installCommand: string
  upgradeCommand: string
  upgradeNote: HelpBilingualText
  mirrorExamples: { label: HelpBilingualText; command: string; note: HelpBilingualText | null }[]
  requirements: { zh: string[]; en: string[] }
  afterInstall: { zh: string[]; en: string[] }
  verification: {
    summary: HelpBilingualText
    identity: string
    issuer: string
    steps: { title: HelpBilingualText; detail: HelpBilingualText }[]
    skipEnv: string
    skipNote: HelpBilingualText
    manualCommands: { title: HelpBilingualText; command: string }[]
  }
}

/* ------------------------------------------------------------------ */
/* 契约常量（api-help.md §3.4 / §3.5；非字典取值集合，编译期常量）       */
/* ------------------------------------------------------------------ */

/** 搜索查询最大长度（超出截断，api-help §3.4） */
export const HELP_SEARCH_MAX_QUERY_LENGTH = 128

/** 本地搜索结果上限（api-help §3.4 / D-11） */
export const HELP_SEARCH_RESULT_LIMIT = 50

/** 错误码码族固定排序（api-help §3.4 HELP_ERROR_FAMILY_ORDER） */
export const HELP_ERROR_FAMILY_ORDER: readonly string[] = [
  'AUTH',
  'APP',
  'CB',
  'CERT',
  'DBM',
  'DBT',
  'DK',
  'ENV',
  'FILE',
  'FW',
  'K8S',
  'MON',
  'PANEL',
  'QD',
  'SITE',
  'SVC',
  'TERM',
  'MIG',
  'SEC',
  'COMMON'
]

/** 通用码在 COMMON 族内的固定顺序（api-help §3.4 HELP_ERROR_COMMON_ORDER） */
export const HELP_ERROR_COMMON_ORDER: readonly string[] = ['RATE_LIMITED', 'NOT_FOUND', 'INTERNAL']

/** 面板帮助 4 条路由名（PageSpec admin 第 7 节 / D4-1） */
export const HELP_ROUTE_NAME = {
  home: 'help',
  doc: 'help-doc',
  search: 'help-search',
  errorCodes: 'help-error-codes'
} as const

/** 面板帮助路由路径前缀（D4-1 / D4-2：文档内相对链接改写前缀 /help/docs/） */
export const HELP_PATH = {
  home: '/help',
  docs: '/help/docs',
  docsPrefix: '/help/docs/',
  search: '/help/search',
  errorCodes: '/help/error-codes'
} as const

/* ------------------------------------------------------------------ */
/* 字段取值助手（双语固定文案 / 释义按当前语言；HTTP 无关）               */
/* ------------------------------------------------------------------ */

/** 当前语言固定文案：zh-CN → messageZh；en-US → messageEn */
export function helpErrorMessage(entry: HelpErrorCodeEntry, lang: HelpLang): string {
  return lang === 'zh-CN' ? entry.messageZh : entry.messageEn
}

/** 当前语言释义「含义」 */
export function helpErrorMeaning(entry: HelpErrorCodeEntry, lang: HelpLang): string {
  return lang === 'zh-CN' ? entry.meaningZh : entry.meaningEn
}

/** 当前语言释义「触发原因」 */
export function helpErrorTrigger(entry: HelpErrorCodeEntry, lang: HelpLang): string {
  return lang === 'zh-CN' ? entry.triggerZh : entry.triggerEn
}

/** 当前语言释义「处理建议」 */
export function helpErrorSuggestion(entry: HelpErrorCodeEntry, lang: HelpLang): string {
  return lang === 'zh-CN' ? entry.suggestionZh : entry.suggestionEn
}

/** 直达 code 查找：大小写不敏感精确匹配；未命中返回 null（不抛异常，PageSpec admin 4.4.2） */
export function findHelpErrorCode(
  catalog: HelpErrorCodeCatalog,
  code: string
): HelpErrorCodeEntry | null {
  const target = code.trim().toUpperCase()
  if (target === '') return null
  return catalog.entries.find((entry) => entry.code.toUpperCase() === target) ?? null
}
