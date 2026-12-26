/**
 * help 搜索与错误码筛选纯函数（api-help.md v1.0 §3.5 / help-frontend-contract.md v1.0 §3.5）。
 *
 * 三个契约纯函数（无 DOM / 无网络 / 无存储依赖；面板与官网共用同一算法与测试向量）：
 *   searchHelp(index, query)       → HelpSearchResult[]
 *   filterErrorCodes(catalog, f)   → HelpErrorCodeEntry[]
 *   groupErrorCodes(catalog)       → Array<{ family, modules: Array<{ module, entries }> }>
 * 另提供仅用于展示的纯文本转义 / 高亮助手 highlightPlainText（先 escape 再包 <mark>，
 * 不得对构建期 HTML 做替换高亮）。
 *
 * 分词与匹配边界（§3.5）：
 * - 归一化：trim → 压缩连续空白 → 截断 128；空查询返回 []；
 * - 按空白切词项，多词 AND（每个词项至少命中一个匹配项）；中文词项子串匹配，≥2 字整体未命中时
 *   切相邻二元组（去重，仅留含 CJK 的二元组）；英文 / 数字词项按词边界匹配（前后不得为 ASCII
 *   字母或数字，不做英文子串匹配）；错误码词项大写全等 1000 / 前缀 800；
 * - 同一记录取所有（词项 × 匹配项）最高分，不累加；
 * - 排序：分值降序 → error 先于 doc → title/code 字典序升序；上限 50。
 */
import type {
  HelpErrorCodeCatalog,
  HelpErrorCodeEntry,
  HelpSearchDocRecord,
  HelpSearchErrorRecord,
  HelpSearchIndex,
  HelpSearchResult
} from '@/types/help'
import {
  HELP_ERROR_FAMILY_ORDER,
  HELP_SEARCH_MAX_QUERY_LENGTH,
  HELP_SEARCH_RESULT_LIMIT
} from '@/types/help'

/** 搜索分值表（api-help §3.5 匹配与分值；仅在本文件使用，页面不重复实现、不改权重） */
export const HELP_SEARCH_SCORES = {
  errorExact: 1000,
  errorPrefix: 800,
  docTitleExact: 600,
  docTitleContains: 400,
  errorMessage: 200,
  docSummary: 150,
  docHeadings: 120,
  errorInterfaces: 100,
  errorMeaning: 80,
  errorTrigger: 60,
  errorSuggestion: 50,
  docText: 20
} as const

/** 摘要片段上下文半径（约 40 字纯文本） */
const EXCERPT_RADIUS = 20

const CJK_RE = /[\u3400-\u9fff]/
const ASCII_ALNUM_RE = /^[a-z0-9]$/

interface Span {
  index: number
  length: number
}

/** 归一化查询：trim → 压缩连续空白 → 截断 128 */
export function normalizeHelpQuery(raw: string): string {
  return raw.trim().replace(/\s+/g, ' ').slice(0, HELP_SEARCH_MAX_QUERY_LENGTH)
}

function splitTerms(normalizedLower: string): string[] {
  if (normalizedLower === '') return []
  return normalizedLower.split(' ').filter((term) => term !== '')
}

function isAsciiAlnum(ch: string): boolean {
  return ch !== '' && ASCII_ALNUM_RE.test(ch)
}

function cjkBigrams(term: string): string[] {
  const chars = Array.from(term)
  if (chars.length < 2) return []
  const out = new Set<string>()
  for (let i = 0; i < chars.length - 1; i++) {
    const gram = chars[i] + chars[i + 1]
    if (CJK_RE.test(gram)) out.add(gram)
  }
  return [...out]
}

function indexOfAll(haystack: string, needle: string): Span[] {
  const spans: Span[] = []
  if (needle === '') return spans
  let from = 0
  while (from <= haystack.length - needle.length) {
    const idx = haystack.indexOf(needle, from)
    if (idx < 0) break
    spans.push({ index: idx, length: needle.length })
    from = idx + needle.length
  }
  return spans
}

function wordBoundarySpans(fieldLower: string, termLower: string): Span[] {
  const spans: Span[] = []
  if (termLower === '') return spans
  let from = 0
  while (from <= fieldLower.length - termLower.length) {
    const idx = fieldLower.indexOf(termLower, from)
    if (idx < 0) break
    const before = idx > 0 ? fieldLower[idx - 1] : ''
    const afterIdx = idx + termLower.length
    const after = afterIdx < fieldLower.length ? fieldLower[afterIdx] : ''
    if (!isAsciiAlnum(before) && !isAsciiAlnum(after)) {
      spans.push({ index: idx, length: termLower.length })
    }
    from = idx + 1
  }
  return spans
}

/** 单个词项（已小写）在字段（已小写）上的命中区间（按匹配规则） */
function findTermSpans(fieldLower: string, termLower: string): Span[] {
  if (termLower === '') return []
  if (CJK_RE.test(termLower)) {
    const whole = indexOfAll(fieldLower, termLower)
    if (whole.length > 0) return whole
    const spans: Span[] = []
    for (const gram of cjkBigrams(termLower)) spans.push(...indexOfAll(fieldLower, gram))
    return spans
  }
  return wordBoundarySpans(fieldLower, termLower)
}

/** 词项是否命中字段（字段已小写） */
export function termMatchesField(fieldLower: string, termLower: string): boolean {
  return findTermSpans(fieldLower, termLower).length > 0
}

function firstSpan(spans: Span[]): Span | null {
  let best: Span | null = null
  for (const span of spans) {
    if (best === null || span.index < best.index) best = span
  }
  return best
}

function excerptFromField(text: string, terms: string[]): string | null {
  const flat = text.replace(/\s+/g, ' ').trim()
  if (flat === '') return null
  const lower = flat.toLowerCase()
  const spans: Span[] = []
  for (const term of terms) spans.push(...findTermSpans(lower, term))
  const first = firstSpan(spans)
  if (first === null) return null
  const start = Math.max(0, first.index - EXCERPT_RADIUS)
  const end = Math.min(flat.length, first.index + first.length + EXCERPT_RADIUS)
  const prefix = start > 0 ? '…' : ''
  const suffix = end < flat.length ? '…' : ''
  return prefix + flat.slice(start, end) + suffix
}

function docExcerpt(record: HelpSearchDocRecord, terms: string[]): string {
  const candidates: string[] = [record.summary, ...record.headings, record.text, record.title]
  for (const field of candidates) {
    const snippet = excerptFromField(field, terms)
    if (snippet !== null) return snippet
  }
  return ''
}

/** 错误码摘要优先取命中的 meaning / trigger / message 片段（§3.5） */
function errorExcerpt(record: HelpSearchErrorRecord, terms: string[]): string {
  const candidates: string[] = [record.meaning, record.trigger, record.message, record.suggestion]
  for (const field of candidates) {
    const snippet = excerptFromField(field, terms)
    if (snippet !== null) return snippet
  }
  return record.message.slice(0, EXCERPT_RADIUS * 2)
}

function scoreError(record: HelpSearchErrorRecord, terms: string[]): number | null {
  const codeUpper = record.code.toUpperCase()
  const messageLower = record.message.toLowerCase()
  const meaningLower = record.meaning.toLowerCase()
  const triggerLower = record.trigger.toLowerCase()
  const suggestionLower = record.suggestion.toLowerCase()
  const interfaceLowers = record.interfaces.map((item) => item.toLowerCase())
  let best = 0
  for (const term of terms) {
    const upper = term.toUpperCase()
    let termBest = 0
    if (upper === codeUpper) termBest = HELP_SEARCH_SCORES.errorExact
    else if (upper !== '' && codeUpper.startsWith(upper)) termBest = HELP_SEARCH_SCORES.errorPrefix
    if (termMatchesField(messageLower, term)) {
      termBest = Math.max(termBest, HELP_SEARCH_SCORES.errorMessage)
    }
    if (interfaceLowers.some((item) => termMatchesField(item, term))) {
      termBest = Math.max(termBest, HELP_SEARCH_SCORES.errorInterfaces)
    }
    if (termMatchesField(meaningLower, term)) {
      termBest = Math.max(termBest, HELP_SEARCH_SCORES.errorMeaning)
    }
    if (termMatchesField(triggerLower, term)) {
      termBest = Math.max(termBest, HELP_SEARCH_SCORES.errorTrigger)
    }
    if (termMatchesField(suggestionLower, term)) {
      termBest = Math.max(termBest, HELP_SEARCH_SCORES.errorSuggestion)
    }
    if (termBest === 0) return null
    best = Math.max(best, termBest)
  }
  return best
}

function scoreDoc(record: HelpSearchDocRecord, terms: string[]): number | null {
  const titleLower = record.title.toLowerCase()
  const summaryLower = record.summary.toLowerCase()
  const textLower = record.text.toLowerCase()
  const headingLowers = record.headings.map((heading) => heading.toLowerCase())
  let best = 0
  for (const term of terms) {
    let termBest = 0
    if (titleLower === term) termBest = HELP_SEARCH_SCORES.docTitleExact
    if (termMatchesField(titleLower, term)) {
      termBest = Math.max(termBest, HELP_SEARCH_SCORES.docTitleContains)
    }
    if (termMatchesField(summaryLower, term)) {
      termBest = Math.max(termBest, HELP_SEARCH_SCORES.docSummary)
    }
    if (headingLowers.some((heading) => termMatchesField(heading, term))) {
      termBest = Math.max(termBest, HELP_SEARCH_SCORES.docHeadings)
    }
    if (termMatchesField(textLower, term)) {
      termBest = Math.max(termBest, HELP_SEARCH_SCORES.docText)
    }
    if (termBest === 0) return null
    best = Math.max(best, termBest)
  }
  return best
}

function compareResults(a: HelpSearchResult, b: HelpSearchResult): number {
  if (a.score !== b.score) return b.score - a.score
  if (a.type !== b.type) return a.type === 'error' ? -1 : 1
  if (a.title < b.title) return -1
  if (a.title > b.title) return 1
  return 0
}

/**
 * 帮助搜索（api-help §3.5）：索引为当前语言 `search.<lang>.json`。
 * 空查询返回 []；结果按分值降序 → error 先于 doc → title/code 字典序升序；截断 50。
 */
export function searchHelp(index: HelpSearchIndex, query: string): HelpSearchResult[] {
  const normalized = normalizeHelpQuery(query)
  if (normalized === '') return []
  const terms = splitTerms(normalized.toLowerCase())
  const results: HelpSearchResult[] = []
  for (const record of index.errors) {
    const score = scoreError(record, terms)
    if (score === null) continue
    results.push({
      type: 'error',
      score,
      code: record.code,
      family: record.family,
      module: record.module,
      title: `${record.code} ${record.message}`,
      excerpt: errorExcerpt(record, terms)
    })
  }
  for (const record of index.docs) {
    const score = scoreDoc(record, terms)
    if (score === null) continue
    results.push({
      type: 'doc',
      score,
      slug: record.slug,
      title: record.title,
      category: record.category,
      excerpt: docExcerpt(record, terms)
    })
  }
  results.sort(compareResults)
  return results.slice(0, HELP_SEARCH_RESULT_LIMIT)
}

function entryMatchesTerms(entry: HelpErrorCodeEntry, terms: string[]): boolean {
  const codeUpper = entry.code.toUpperCase()
  const fields = [
    entry.messageZh,
    entry.messageEn,
    entry.meaningZh,
    entry.meaningEn,
    entry.triggerZh,
    entry.triggerEn,
    entry.suggestionZh,
    entry.suggestionEn
  ].map((field) => field.toLowerCase())
  const interfaceLowers = entry.relatedInterfaces.map((item) => item.toLowerCase())
  for (const term of terms) {
    const upper = term.toUpperCase()
    let hit = upper !== '' && (upper === codeUpper || codeUpper.startsWith(upper))
    if (!hit) hit = fields.some((field) => termMatchesField(field, term))
    if (!hit) hit = interfaceLowers.some((item) => termMatchesField(item, term))
    if (!hit) return false
  }
  return true
}

/**
 * 错误码筛选（api-help §3.5）：family / module 精确匹配（空值忽略）；关键词按分词 / 匹配边界规则
 * 在 code（全等 / 前缀）/ 双语 message、meaning、trigger、suggestion / interfaces 上判定，多词 AND；
 * 结果按目录 order 升序；`filterErrorCodes(catalog, {})` 返回全部。
 */
export function filterErrorCodes(
  catalog: HelpErrorCodeCatalog,
  filter: { family?: string; module?: string; keyword?: string }
): HelpErrorCodeEntry[] {
  const family = (filter.family ?? '').trim()
  const module = (filter.module ?? '').trim()
  const keyword = normalizeHelpQuery(filter.keyword ?? '')
  const terms = keyword === '' ? [] : splitTerms(keyword.toLowerCase())
  const matched = catalog.entries.filter((entry) => {
    if (family !== '' && entry.family !== family) return false
    if (module !== '' && entry.module !== module) return false
    if (terms.length === 0) return true
    return entryMatchesTerms(entry, terms)
  })
  return matched.sort((a, b) => a.order - b.order)
}

export interface HelpErrorGroup {
  family: string
  modules: Array<{ module: string; entries: HelpErrorCodeEntry[] }>
}

/**
 * 错误码分组（api-help §3.5）：码族顺序 = HELP_ERROR_FAMILY_ORDER（未知码族排在其后按字典序），
 * 组内 module 字典序，条目 order 升序。
 */
export function groupErrorCodes(catalog: HelpErrorCodeCatalog): HelpErrorGroup[] {
  const byFamily = new Map<string, Map<string, HelpErrorCodeEntry[]>>()
  for (const entry of catalog.entries) {
    let modules = byFamily.get(entry.family)
    if (modules === undefined) {
      modules = new Map<string, HelpErrorCodeEntry[]>()
      byFamily.set(entry.family, modules)
    }
    let entries = modules.get(entry.module)
    if (entries === undefined) {
      entries = []
      modules.set(entry.module, entries)
    }
    entries.push(entry)
  }
  const orderIndex = new Map<string, number>()
  HELP_ERROR_FAMILY_ORDER.forEach((family, index) => orderIndex.set(family, index))
  const families = [...byFamily.keys()].sort((a, b) => {
    const ia = orderIndex.get(a) ?? Number.MAX_SAFE_INTEGER
    const ib = orderIndex.get(b) ?? Number.MAX_SAFE_INTEGER
    if (ia !== ib) return ia - ib
    if (a < b) return -1
    if (a > b) return 1
    return 0
  })
  return families.map((family) => {
    const modules = [...(byFamily.get(family) ?? new Map<string, HelpErrorCodeEntry[]>()).entries()]
    modules.sort((a, b) => {
      if (a[0] < b[0]) return -1
      if (a[0] > b[0]) return 1
      return 0
    })
    return {
      family,
      modules: modules.map(([module, entries]) => ({
        module,
        entries: [...entries].sort((a, b) => a.order - b.order)
      }))
    }
  })
}

/** HTML 转义（高亮前必须先转义纯文本，api-help §3.5 / help-frontend-contract §1 安全纪律） */
export function escapeHtml(text: string): string {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

/**
 * 纯文本高亮（PageSpec admin 4.3.1 / D4-11）：先 escapeHtml，再对匹配片段（不区分大小写，
 * 规则同搜索：中文子串 / 二元组、英文词边界）包裹 `<mark>`。不得对 doc.html 的任何 HTML
 * 字符串做替换高亮。
 */
export function highlightPlainText(text: string, query: string): string {
  const normalized = normalizeHelpQuery(query)
  if (normalized === '' || text === '') return escapeHtml(text)
  const lower = text.toLowerCase()
  if (lower.length !== text.length) return escapeHtml(text)
  const terms = splitTerms(normalized.toLowerCase())
  const ranges: Span[] = []
  for (const term of terms) ranges.push(...findTermSpans(lower, term))
  if (ranges.length === 0) return escapeHtml(text)
  ranges.sort((a, b) => a.index - b.index || a.length - b.length)
  const merged: Span[] = []
  for (const range of ranges) {
    const last = merged[merged.length - 1]
    if (last !== undefined && range.index <= last.index + last.length) {
      last.length = Math.max(last.length, range.index + range.length - last.index)
    } else {
      merged.push({ index: range.index, length: range.length })
    }
  }
  let out = ''
  let pos = 0
  for (const range of merged) {
    if (range.index > pos) out += escapeHtml(text.slice(pos, range.index))
    out += `<mark>${escapeHtml(text.slice(range.index, range.index + range.length))}</mark>`
    pos = range.index + range.length
  }
  if (pos < text.length) out += escapeHtml(text.slice(pos))
  return out
}
