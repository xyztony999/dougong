/**
 * 面板内置帮助数据入口（api-help.md v1.0 §3.5 / §3.6.3；help-frontend-contract.md v1.0 §2）。
 * 数据来自构建期 `scripts/help/cli.mjs build --target frontend` 产出的
 * `frontend/src/generated/help/*.json`（8 个文件，不入库）；随 `/help` 路由懒加载编入同一
 * 异步块，不进入首屏主包。零网络请求——数据缺失 / 结构异常时抛 HelpDataLoadError，
 * 由页面级错误态「帮助内容加载失败」+ 重试承接（不白屏、不虚构内容）。
 */
import type {
  HelpDocs,
  HelpErrorCodeCatalog,
  HelpLang,
  HelpMeta,
  HelpNav,
  HelpSearchIndex
} from '@/types/help'

/** 面板帮助 8 个生成文件（contract §2；meta + nav/docs/search 双语 + errors） */
export const HELP_GENERATED_FILES = [
  'meta.json',
  'nav.zh-CN.json',
  'nav.en-US.json',
  'docs.zh-CN.json',
  'docs.en-US.json',
  'errors.json',
  'search.zh-CN.json',
  'search.en-US.json'
] as const

export interface HelpData {
  meta: HelpMeta
  nav: Record<HelpLang, HelpNav>
  docs: Record<HelpLang, HelpDocs>
  errors: HelpErrorCodeCatalog
  search: Record<HelpLang, HelpSearchIndex>
}

/** 帮助数据加载异常（生成文件缺失或结构不符；页面级错误态 + 重试） */
export class HelpDataLoadError extends Error {
  constructor(message: string) {
    super(message)
    this.name = 'HelpDataLoadError'
  }
}

// eager 静态导入：构建期生成的 JSON 全部进入 /help 路由异步块；生成文件尚不存在时
// glob 结果为空对象，由 buildHelpData 抛出可读的 HelpDataLoadError，不阻塞 typecheck / 构建。
const generatedModules: Record<string, unknown> = import.meta.glob('../../generated/help/*.json', {
  eager: true,
  import: 'default'
})

function fileBasename(key: string): string {
  const normalized = key.split('\\').join('/')
  const idx = normalized.lastIndexOf('/')
  return idx >= 0 ? normalized.slice(idx + 1) : normalized
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function isHelpMeta(value: unknown): value is HelpMeta {
  return (
    isRecord(value) &&
    value.schemaVersion === 1 &&
    Array.isArray(value.languages) &&
    typeof value.docCount === 'number' &&
    typeof value.errorCount === 'number' &&
    Array.isArray(value.categories)
  )
}

function isHelpNav(value: unknown): value is HelpNav {
  return (
    isRecord(value) &&
    value.schemaVersion === 1 &&
    typeof value.lang === 'string' &&
    Array.isArray(value.categories)
  )
}

function isHelpDocs(value: unknown): value is HelpDocs {
  return (
    isRecord(value) &&
    value.schemaVersion === 1 &&
    typeof value.lang === 'string' &&
    isRecord(value.docs)
  )
}

function isHelpErrorCodeCatalog(value: unknown): value is HelpErrorCodeCatalog {
  return (
    isRecord(value) &&
    value.schemaVersion === 1 &&
    typeof value.total === 'number' &&
    Array.isArray(value.families) &&
    Array.isArray(value.entries)
  )
}

function isHelpSearchIndex(value: unknown): value is HelpSearchIndex {
  return (
    isRecord(value) &&
    value.schemaVersion === 1 &&
    typeof value.lang === 'string' &&
    Array.isArray(value.docs) &&
    Array.isArray(value.errors)
  )
}

/** 把文件模块映射（键可为路径）归一为 8 文件 HelpData；缺文件 / 结构不符抛 HelpDataLoadError */
export function buildHelpData(modules: Record<string, unknown>): HelpData {
  const byName = new Map<string, unknown>()
  for (const [key, value] of Object.entries(modules)) {
    byName.set(fileBasename(key), value)
  }
  const missing = HELP_GENERATED_FILES.filter((file) => byName.get(file) === undefined)
  if (missing.length > 0) {
    throw new HelpDataLoadError(`missing generated help files: ${missing.join(', ')}`)
  }
  const meta = byName.get('meta.json')
  if (!isHelpMeta(meta)) throw new HelpDataLoadError('invalid generated help file: meta.json')
  const navZh = byName.get('nav.zh-CN.json')
  const navEn = byName.get('nav.en-US.json')
  if (!isHelpNav(navZh)) throw new HelpDataLoadError('invalid generated help file: nav.zh-CN.json')
  if (!isHelpNav(navEn)) throw new HelpDataLoadError('invalid generated help file: nav.en-US.json')
  const docsZh = byName.get('docs.zh-CN.json')
  const docsEn = byName.get('docs.en-US.json')
  if (!isHelpDocs(docsZh)) {
    throw new HelpDataLoadError('invalid generated help file: docs.zh-CN.json')
  }
  if (!isHelpDocs(docsEn)) {
    throw new HelpDataLoadError('invalid generated help file: docs.en-US.json')
  }
  const errors = byName.get('errors.json')
  if (!isHelpErrorCodeCatalog(errors)) {
    throw new HelpDataLoadError('invalid generated help file: errors.json')
  }
  const searchZh = byName.get('search.zh-CN.json')
  const searchEn = byName.get('search.en-US.json')
  if (!isHelpSearchIndex(searchZh)) {
    throw new HelpDataLoadError('invalid generated help file: search.zh-CN.json')
  }
  if (!isHelpSearchIndex(searchEn)) {
    throw new HelpDataLoadError('invalid generated help file: search.en-US.json')
  }
  return {
    meta,
    nav: { 'zh-CN': navZh, 'en-US': navEn },
    docs: { 'zh-CN': docsZh, 'en-US': docsEn },
    errors,
    search: { 'zh-CN': searchZh, 'en-US': searchEn }
  }
}

/** 加载生成的帮助数据（缺失 / 异常抛 HelpDataLoadError） */
export function loadHelpData(): HelpData {
  return buildHelpData(generatedModules)
}
