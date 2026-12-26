/**
 * 官网生成数据类型（与 api-help.md §3.5 / help-frontend-contract.md §5 逐字段对齐）。
 * 生成数据来自 `site/src/generated/help/*.json`（构建期由 scripts/help/cli.mjs --target site 产出，不入库）。
 */
export type HelpLang = 'zh-CN' | 'en-US'
export type HelpDocCategory =
  | 'quick_start'
  | 'module_manual'
  | 'reference'
  | 'error_codes'
  | 'faq'
  | 'troubleshooting'
  | 'security'
  | 'changelog'
  | 'migration'
export type HelpSiteTheme = 'system' | 'light' | 'dark'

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

/* 契约常量（与 api-help.md §3.4 / 面板类型一致） */
export const HELP_SEARCH_MAX_QUERY_LENGTH = 128
export const HELP_SEARCH_RESULT_LIMIT = 50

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

export const HELP_ERROR_COMMON_ORDER: readonly string[] = ['RATE_LIMITED', 'NOT_FOUND', 'INTERNAL']

export function helpErrorMessage(entry: HelpErrorCodeEntry, lang: HelpLang): string {
  return lang === 'zh-CN' ? entry.messageZh : entry.messageEn
}

export function helpErrorMeaning(entry: HelpErrorCodeEntry, lang: HelpLang): string {
  return lang === 'zh-CN' ? entry.meaningZh : entry.meaningEn
}

export function helpErrorTrigger(entry: HelpErrorCodeEntry, lang: HelpLang): string {
  return lang === 'zh-CN' ? entry.triggerZh : entry.triggerEn
}

export function helpErrorSuggestion(entry: HelpErrorCodeEntry, lang: HelpLang): string {
  return lang === 'zh-CN' ? entry.suggestionZh : entry.suggestionEn
}
