/**
 * help 视图层纯函数助手（无组件依赖；单测直接覆盖）。
 * 规则来源：PageSpec admin/readonly help v1.0 4.2.2 / 4.3 / 4.4.1 / 4.4.2 与 api-help.md v1.0 §3.5。
 */
import type { HelpDoc, HelpErrorCodeCatalog, HelpNav } from '@/types/help'
import { HELP_SEARCH_MAX_QUERY_LENGTH } from '@/types/help'

/** 搜索 / 关键词输入防抖（PageSpec admin 第 3 节页面本地常量） */
export const HELP_INPUT_DEBOUNCE_MS = 200

/** 复制成功反馈时长（PageSpec admin 第 3 节页面本地常量） */
export const HELP_COPY_FEEDBACK_MS = 1500

/** 错误码详情 Drawer 宽度（宽 560px；窄屏 100%，PageSpec admin 4.4.2） */
export const HELP_DRAWER_WIDTH = 560
export const HELP_DRAWER_NARROW_BREAKPOINT = 640

/** 面板文档链接前缀（D4-2：构建 --target frontend 改写为 /help/docs/<slug>） */
export const HELP_DOCS_PATH_PREFIX = '/help/docs/'

/** 错误码查询 query 形状（code 驱动 Drawer；family / module / keyword 筛选） */
export interface HelpErrorCodesQuery {
  code?: string
  family?: string
  module?: string
  keyword?: string
}

/** 顶部操作条面包屑项（path 缺省 = 当前项纯文本，不可点） */
export interface HelpCrumb {
  label: string
  path?: string
}

/** 路由查询值 → 首个字符串（Vue Router query 可能为数组 / null / undefined） */
export function queryString(value: unknown): string {
  if (typeof value === 'string') return value
  if (Array.isArray(value)) {
    for (const item of value) {
      if (typeof item === 'string') return item
    }
  }
  return ''
}

/** 关键词 query 归一：trim + 截断 128（输入框回填原样，不改大小写） */
export function normalizeKeywordParam(value: unknown): string {
  return queryString(value).trim().slice(0, HELP_SEARCH_MAX_QUERY_LENGTH)
}

/** 码族筛选值校验：不在 errors.families 内 → undefined（非法值忽略、不生效） */
export function validFamily(value: unknown, families: readonly string[]): string | undefined {
  const raw = queryString(value).trim()
  if (raw === '') return undefined
  return families.includes(raw) ? raw : undefined
}

/** 模块筛选值校验：不存在于条目 module 集合 → undefined（非法值忽略、不生效） */
export function validModule(value: unknown, modules: readonly string[]): string | undefined {
  const raw = queryString(value).trim()
  if (raw === '') return undefined
  return modules.includes(raw) ? raw : undefined
}

/** 模块选项：errors.entries[].module 去重并按目录首次出现顺序（PageSpec admin 4.4.1） */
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

/** 组装错误码查询页 query（空值丢弃；保留传入的非空 code / family / module / keyword） */
export function errorCodesQuery(state: HelpErrorCodesQuery): Record<string, string> {
  const query: Record<string, string> = {}
  const code = (state.code ?? '').trim()
  const family = (state.family ?? '').trim()
  const module = (state.module ?? '').trim()
  const keyword = (state.keyword ?? '').trim().slice(0, HELP_SEARCH_MAX_QUERY_LENGTH)
  if (code !== '') query.code = code
  if (family !== '') query.family = family
  if (module !== '') query.module = module
  if (keyword !== '') query.keyword = keyword
  return query
}

/** nav 中全部文档 updated 的最大值（YYYY-MM-DD 原样；无文档返回 ''，页面兜底「—」） */
export function latestUpdated(nav: HelpNav): string {
  let latest = ''
  for (const category of nav.categories) {
    for (const doc of category.docs) {
      if (doc.updated > latest) latest = doc.updated
    }
  }
  return latest
}

export interface NavDocHit {
  category: string
  doc: HelpNav['categories'][number]['docs'][number]
}

/** 在 nav 中按 slug 回查分类与文档标题 */
export function findNavDoc(nav: HelpNav, slug: string): NavDocHit | null {
  for (const category of nav.categories) {
    for (const doc of category.docs) {
      if (doc.slug === slug) return { category: category.category, doc }
    }
  }
  return null
}

/** 分类标题：取 nav.categories[].title（构建期按语言生成；页面不硬编码分类标题）；取不到显示原值 */
export function categoryTitle(nav: HelpNav, category: string): string {
  const hit = nav.categories.find((item) => item.category === category)
  return hit !== undefined ? hit.title : category
}

/** 上下篇 / 侧栏标题回查：docs[slug].title → nav 标题 → slug 原值 */
export function docTitleForSlug(docs: Record<string, HelpDoc>, nav: HelpNav, slug: string): string {
  const doc = docs[slug]
  if (doc !== undefined) return doc.title
  const navDoc = findNavDoc(nav, slug)
  if (navDoc !== null) return navDoc.doc.title
  return slug
}

export interface RelatedErrorTarget {
  name: 'help-error-codes'
  query: HelpErrorCodesQuery
}

/**
 * 文档 relatedErrorCodes 元素映射（PageSpec admin 4.2.2 / D4-7）：
 * ① 精确码（大小写不敏感，在 errors.entries[].code 中存在）→ ?code=<规范 code>；
 * ② 去掉末尾 `_` 后若在 errors.families → ?family=<F>；
 * ③ 否则 → ?keyword=<原值>。
 */
export function relatedErrorTarget(value: string, catalog: HelpErrorCodeCatalog): RelatedErrorTarget {
  const raw = value.trim()
  const upper = raw.toUpperCase()
  const exact = catalog.entries.find((entry) => entry.code.toUpperCase() === upper)
  if (exact !== undefined) {
    return { name: 'help-error-codes', query: { code: exact.code } }
  }
  const familyProbe = raw.endsWith('_') ? raw.slice(0, -1) : raw
  if (familyProbe !== '' && catalog.families.includes(familyProbe)) {
    return { name: 'help-error-codes', query: { family: familyProbe } }
  }
  return { name: 'help-error-codes', query: { keyword: raw } }
}

/** 浏览器剪贴板写入（PageSpec D4-9：navigator.clipboard.writeText；不可用 / 失败返回 false） */
export async function writeHelpClipboard(text: string): Promise<boolean> {
  try {
    if (typeof navigator === 'undefined' || navigator.clipboard === undefined) return false
    await navigator.clipboard.writeText(text)
    return true
  } catch {
    return false
  }
}

/** 复制失败降级：选中指定元素文本（PageSpec D4-9「选中对应文本」） */
export function selectElementText(el: Element | null): void {
  if (el === null || typeof window === 'undefined' || typeof document === 'undefined') return
  const selection = window.getSelection()
  if (selection === null) return
  const range = document.createRange()
  range.selectNodeContents(el)
  selection.removeAllRanges()
  selection.addRange(range)
}

/** 是否处于减少动效偏好（目录 / 锚点滚动：即时跳转不做平滑滚动，PageSpec admin 4.2.1） */
export function prefersReducedMotion(): boolean {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') return false
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}
