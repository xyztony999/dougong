/**
 * help 源文件加载与全部校验（api-help.md §3.6.2 / §3.6.3 / §4.1~§4.5）。
 * 任意校验失败都会汇总到 diagnostics；调用方在所有校验结束后统一决定退出码。
 */
import fs from 'node:fs'
import path from 'node:path'
import {
  HELP_SCHEMA_VERSION,
  HELP_DOC_CATEGORIES,
  HELP_CATEGORY_TITLES,
  HELP_PUBLISHED_MODULES,
  HELP_ERROR_FAMILY_ORDER,
  HELP_ERROR_COMMON_ORDER,
  HELP_FAMILY_MODULE,
  HELP_COMMON_MODULE,
  HELP_RELEASE_ASSETS,
  HELP_RELEASE_NOTES_MAX_SUMMARY,
  HELP_DOWNLOAD_GUIDE_MAX_MIRRORS,
  HELP_ALLOWED_EXAMPLE_DOMAIN,
  HELP_ALLOWED_EXAMPLE_IP,
  SIGSTORE_IDENTITY_PREFIX,
  SIGSTORE_ISSUER,
  SIGSTORE_SKIP_ENV,
  isAllowedExternalUrl,
  isAllowedHostForText
} from './constants.mjs'
import { parseFrontmatter, validateFrontmatter, isValidDate } from './frontmatter.mjs'
import { renderMarkdown, markdownToPlainText, truncateSummary } from './markdown.mjs'

function toRel(root, absPath) {
  return path.relative(root, absPath).split(path.sep).join('/')
}

function diag(file, line, rule, message) {
  return { file, line: line && line > 0 ? line : 1, rule, message }
}

function readTextIfExists(absPath) {
  try {
    return fs.readFileSync(absPath, 'utf8')
  } catch {
    return null
  }
}

function lineOfIndex(text, index) {
  if (index <= 0) return 1
  let line = 1
  for (let i = 0; i < index && i < text.length; i++) {
    if (text.charCodeAt(i) === 10) line++
  }
  return line
}

const IPV4_RE = /(?<![\d.])(?:\d{1,3}\.){3}\d{1,3}(?![\d.])/g
const DOMAIN_RE =
  /\b(?:[A-Za-z0-9](?:[A-Za-z0-9-]{0,61}[A-Za-z0-9])?\.)+(?:com|net|org|io|dev|app|cn|xyz|info|biz|co|me|tv|cloud|site|online|tech|local|internal|test|invalid|example)\b/g
const RAW_URL_RE = /\bhttps?:\/\/[^\s<>"'`)\]]+/g

const FORBIDDEN_EN_TERMS = [
  'TODO',
  'TBD',
  'FIXME',
  'WIP',
  'Lorem ipsum',
  'CONFIDENTIAL',
  'INTERNAL ONLY',
  'do not distribute',
  'coming soon'
]
const FORBIDDEN_ZH_TERMS = [
  '待定',
  '待补充',
  '占位',
  '草稿',
  '未发布',
  '内测',
  '封测',
  '灰度',
  '实验性',
  '仅供内部',
  '内部使用'
]

/**
 * 合规扫描（FR-07 / api-help §3.6.2）：示例域名/IP 白名单、凭据/私钥、真实路径模式、
 * 外部资源引用、危险 HTML/协议、未发布功能与内部术语词表、外链白名单。
 */
export function scanCompliance(text, file, opts = {}) {
  const diagnostics = []
  const source = String(text)
  const push = (rule, message, index = 0) => {
    diagnostics.push(diag(file, lineOfIndex(source, index), rule, message))
  }

  let m
  IPV4_RE.lastIndex = 0
  while ((m = IPV4_RE.exec(source)) !== null) {
    if (m[0] !== HELP_ALLOWED_EXAMPLE_IP) {
      push('compliance-example-ip', `示例 IP 仅允许 ${HELP_ALLOWED_EXAMPLE_IP}，发现 ${m[0]}`, m.index)
    }
  }

  DOMAIN_RE.lastIndex = 0
  while ((m = DOMAIN_RE.exec(source)) !== null) {
    if (!isAllowedHostForText(m[0])) {
      push(
        'compliance-example-domain',
        `示例域名仅允许 ${HELP_ALLOWED_EXAMPLE_DOMAIN}（及白名单外链主机），发现 ${m[0]}`,
        m.index
      )
    }
  }

  if (/-----BEGIN [A-Z ]*PRIVATE KEY-----/.test(source)) {
    push('compliance-credential', '文档不得包含私钥内容')
  }
  const credentialRe =
    /\b(?:password|passwd|secret|api[_-]?key|access[_-]?token|auth[_-]?token)\s*[:=]\s*["']?[A-Za-z0-9_./+@-]{4,}/i
  const cred = source.match(credentialRe)
  if (cred) {
    push('compliance-credential', `文档疑似包含凭据字面量：${cred[0].slice(0, 40)}`, cred.index ?? 0)
  }
  if (/\bAuthorization\s*:\s*\S+/i.test(source)) {
    push('compliance-credential', '文档不得包含 Authorization 头字面量')
  }

  const pathPatterns = [
    { re: /[A-Za-z]:\\/, label: 'Windows 绝对路径' },
    { re: /\/home\/[A-Za-z0-9._-]+/, label: '/home 下的真实路径' },
    { re: /\/root\//, label: '/root 下的真实路径' },
    { re: /\/Users\/[A-Za-z0-9._-]+/, label: '/Users 下的真实路径' },
    { re: /(?:^|\s)~\/\S/, label: '家目录相对路径' },
    { re: /\/etc\/shadow\b/, label: '敏感系统路径' },
    { re: /\.ssh\b/, label: 'SSH 目录' },
    { re: /\bid_rsa\b/, label: '私钥文件名' }
  ]
  for (const { re, label } of pathPatterns) {
    const hit = source.match(re)
    if (hit) push('compliance-path', `文档不得包含${label}：${hit[0].trim()}`, hit.index ?? 0)
  }

  const resourceRe = /<(?:script|link|img|iframe|object|style)\b|@import\b|\burl\s*\(/i
  const resHit = source.match(resourceRe)
  if (resHit) {
    push('compliance-external-resource', `文档不得引用外部资源：${resHit[0].slice(0, 40)}`, resHit.index ?? 0)
  }

  const dangerPatterns = [
    { re: /javascript:/i, label: 'javascript: 协议' },
    { re: /\bdata:(?:text|application|image)\//i, label: 'data: 协议' },
    { re: /\bvbscript:/i, label: 'vbscript: 协议' },
    { re: /\son[a-z]+\s*=/i, label: '事件属性' },
    { re: /\bstyle\s*=/i, label: '内联 style 属性' }
  ]
  for (const { re, label } of dangerPatterns) {
    const hit = source.match(re)
    if (hit) push('compliance-dangerous-html', `文档含危险 HTML/协议（${label}）：${hit[0]}`, hit.index ?? 0)
  }

  for (const term of FORBIDDEN_EN_TERMS) {
    const escaped = term.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
    const re = new RegExp(`\\b${escaped}\\b`, 'i')
    const hit = source.match(re)
    if (hit) {
      push('compliance-forbidden-term', `文档含未发布功能/内部术语词：${term}`, hit.index ?? 0)
    }
  }
  for (const term of FORBIDDEN_ZH_TERMS) {
    const idx = source.indexOf(term)
    if (idx >= 0) {
      push('compliance-forbidden-term', `文档含未发布功能/内部术语词：${term}`, idx)
    }
  }

  if (opts.checkUrls !== false) {
    RAW_URL_RE.lastIndex = 0
    const seen = new Set()
    while ((m = RAW_URL_RE.exec(source)) !== null) {
      let url = m[0].replace(/[.,;:!?，。；：！？]+$/u, '')
      if (url.endsWith(')')) url = url.slice(0, -1)
      if (!url.startsWith('https://') || !isAllowedExternalUrl(url)) {
        if (!seen.has(url)) {
          seen.add(url)
          push('compliance-external-link', `外部链接不在白名单：${url}`, m.index)
        }
      }
    }
  }

  return diagnostics
}

function walkMarkdownFiles(dirAbs) {
  const out = []
  if (!fs.existsSync(dirAbs)) return out
  const stack = [dirAbs]
  while (stack.length > 0) {
    const current = stack.pop()
    let entries
    try {
      entries = fs.readdirSync(current, { withFileTypes: true })
    } catch {
      continue
    }
    entries.sort((a, b) => (a.name < b.name ? -1 : a.name > b.name ? 1 : 0))
    for (const entry of entries) {
      const abs = path.join(current, entry.name)
      if (entry.isDirectory()) stack.push(abs)
      else if (entry.isFile() && entry.name.endsWith('.md')) out.push(abs)
    }
  }
  out.sort()
  return out
}

function checkBilingualObject(value, label, file, diagnostics) {
  if (typeof value !== 'object' || value === null || Array.isArray(value)) {
    diagnostics.push(diag(file, 1, 'schema-type', `${label} 须为 {zh, en} 对象`))
    return false
  }
  let ok = true
  for (const key of Object.keys(value)) {
    if (key !== 'zh' && key !== 'en') {
      diagnostics.push(diag(file, 1, 'schema-extra-field', `${label} 含不允许的字段 ${key}`))
      ok = false
    }
  }
  for (const lang of ['zh', 'en']) {
    if (typeof value[lang] !== 'string' || value[lang].trim() === '') {
      diagnostics.push(diag(file, 1, 'schema-value', `${label}.${lang} 缺失或为空`))
      ok = false
    }
  }
  return ok
}

function checkStringArray(value, label, file, diagnostics, { nonEmpty = false } = {}) {
  if (!Array.isArray(value)) {
    diagnostics.push(diag(file, 1, 'schema-type', `${label} 须为字符串数组`))
    return false
  }
  if (nonEmpty && value.length === 0) {
    diagnostics.push(diag(file, 1, 'schema-value', `${label} 不能为空数组`))
    return false
  }
  let ok = true
  for (let i = 0; i < value.length; i++) {
    if (typeof value[i] !== 'string' || value[i].trim() === '') {
      diagnostics.push(diag(file, 1, 'schema-value', `${label}[${i}] 须为非空字符串`))
      ok = false
    }
  }
  return ok
}

/* ------------------------------------------------------------------ */
/* 错误码目录 / meta / exemptions（Node 层结构与排序校验）               */
/* ------------------------------------------------------------------ */

function familyRank(family) {
  return HELP_ERROR_FAMILY_ORDER.indexOf(family)
}

function codeSortKey(entry) {
  const familyRankValue = familyRank(entry.family)
  if (entry.family === 'COMMON') {
    const idx = HELP_ERROR_COMMON_ORDER.indexOf(entry.code)
    return [familyRankValue, idx >= 0 ? idx : 999, entry.code]
  }
  const m = entry.code.match(/_(\d{3})$/)
  return [familyRankValue, m ? Number.parseInt(m[1], 10) : 9999, entry.code]
}

function compareCatalogOrder(a, b) {
  const ka = codeSortKey(a)
  const kb = codeSortKey(b)
  if (ka[0] !== kb[0]) return ka[0] - kb[0]
  if (ka[1] !== kb[1]) return ka[1] - kb[1]
  return ka[2] < kb[2] ? -1 : ka[2] > kb[2] ? 1 : 0
}

function loadCatalog(root, diagnostics) {
  const abs = path.join(root, 'docs/help/generated/error-codes.json')
  const file = 'docs/help/generated/error-codes.json'
  const text = readTextIfExists(abs)
  if (text === null) {
    diagnostics.push(diag(file, 1, 'catalog-missing', '缺少已提交的错误码目录（先运行 go run ./backend/cmd/helpgen export）'))
    return null
  }
  let raw
  try {
    raw = JSON.parse(text)
  } catch (err) {
    diagnostics.push(diag(file, 1, 'catalog-parse', `JSON 解析失败：${err.message}`))
    return null
  }
  if (typeof raw !== 'object' || raw === null || Array.isArray(raw)) {
    diagnostics.push(diag(file, 1, 'catalog-parse', '错误码目录顶层须为对象'))
    return null
  }
  const allowedTop = new Set(['schemaVersion', 'total', 'families', 'entries'])
  for (const key of Object.keys(raw)) {
    if (!allowedTop.has(key)) diagnostics.push(diag(file, 1, 'catalog-field', `含未知顶层字段 ${key}`))
  }
  if (raw.schemaVersion !== HELP_SCHEMA_VERSION) {
    diagnostics.push(diag(file, 1, 'catalog-field', `schemaVersion 须为 ${HELP_SCHEMA_VERSION}`))
  }
  if (!Array.isArray(raw.entries)) {
    diagnostics.push(diag(file, 1, 'catalog-field', 'entries 须为数组'))
    return null
  }
  const entryFields = [
    'code',
    'family',
    'module',
    'messageZh',
    'messageEn',
    'meaningZh',
    'meaningEn',
    'triggerZh',
    'triggerEn',
    'suggestionZh',
    'suggestionEn',
    'relatedInterfaces',
    'order'
  ]
  const seen = new Set()
  const entries = []
  for (let i = 0; i < raw.entries.length; i++) {
    const entry = raw.entries[i]
    const label = `entries[${i}]`
    if (typeof entry !== 'object' || entry === null || Array.isArray(entry)) {
      diagnostics.push(diag(file, 1, 'catalog-entry', `${label} 须为对象`))
      continue
    }
    for (const key of Object.keys(entry)) {
      if (!entryFields.includes(key)) diagnostics.push(diag(file, 1, 'catalog-entry', `${label} 含未知字段 ${key}`))
    }
    for (const key of entryFields) {
      if (!(key in entry)) diagnostics.push(diag(file, 1, 'catalog-entry', `${label} 缺少字段 ${key}`))
    }
    if (typeof entry.code !== 'string' || entry.code.trim() === '') {
      diagnostics.push(diag(file, 1, 'catalog-entry', `${label}.code 须为非空字符串`))
      continue
    }
    if (seen.has(entry.code)) {
      diagnostics.push(diag(file, 1, 'catalog-entry', `错误码重复：${entry.code}`))
    }
    seen.add(entry.code)
    const stringFields = [
      'family',
      'module',
      'messageZh',
      'messageEn',
      'meaningZh',
      'meaningEn',
      'triggerZh',
      'triggerEn',
      'suggestionZh',
      'suggestionEn'
    ]
    for (const key of stringFields) {
      if (typeof entry[key] !== 'string' || entry[key].trim() === '') {
        diagnostics.push(diag(file, 1, 'catalog-entry', `${entry.code}.${key} 须为非空字符串`))
      }
    }
    if (typeof entry.messageEn === 'string' && /[\u3400-\u9fff]/.test(entry.messageEn)) {
      diagnostics.push(diag(file, 1, 'catalog-entry', `${entry.code}.messageEn 不得包含汉字`))
    }
    checkStringArray(entry.relatedInterfaces, `${entry.code}.relatedInterfaces`, file, diagnostics)
    if (!Number.isInteger(entry.order) || entry.order !== i + 1) {
      diagnostics.push(diag(file, 1, 'catalog-order', `${entry.code}.order 须为连续整数 ${i + 1}`))
    }
    // family / module 映射
    let expectedFamily
    let expectedModule
    const numbered = entry.code.match(/^([A-Z][A-Z0-9]*)_\d{3}$/)
    if (numbered) {
      expectedFamily = numbered[1]
      expectedModule = HELP_FAMILY_MODULE[expectedFamily]
    } else if (HELP_ERROR_COMMON_ORDER.includes(entry.code)) {
      expectedFamily = 'COMMON'
      expectedModule = HELP_COMMON_MODULE[entry.code]
    }
    if (expectedFamily === undefined) {
      diagnostics.push(diag(file, 1, 'catalog-entry', `${entry.code} 不是合法业务错误码`))
    } else {
      if (!HELP_ERROR_FAMILY_ORDER.includes(expectedFamily)) {
        diagnostics.push(diag(file, 1, 'catalog-entry', `${entry.code} 使用未知码族 ${expectedFamily}`))
      }
      if (entry.family !== expectedFamily) {
        diagnostics.push(diag(file, 1, 'catalog-entry', `${entry.code}.family 应为 ${expectedFamily}，实际 ${entry.family}`))
      }
      if (expectedModule !== undefined && entry.module !== expectedModule) {
        diagnostics.push(diag(file, 1, 'catalog-entry', `${entry.code}.module 应为 ${expectedModule}，实际 ${entry.module}`))
      }
    }
    entries.push(entry)
  }
  if (raw.total !== entries.length || raw.total !== raw.entries.length) {
    diagnostics.push(diag(file, 1, 'catalog-total', `total=${raw.total} 与 entries 条数 ${raw.entries.length} 不一致`))
  }
  // 排序校验：同一码族递增、同族数字后缀/inline 顺序升序
  for (let i = 1; i < entries.length; i++) {
    if (compareCatalogOrder(entries[i - 1], entries[i]) > 0) {
      diagnostics.push(
        diag(file, 1, 'catalog-order', `条目顺序不符合固定排序：${entries[i - 1].code} 在 ${entries[i].code} 之前`)
      )
    }
  }
  const expectedFamilies = []
  for (const entry of entries) {
    if (!expectedFamilies.includes(entry.family)) expectedFamilies.push(entry.family)
  }
  expectedFamilies.sort((a, b) => familyRank(a) - familyRank(b))
  if (!Array.isArray(raw.families) || raw.families.length !== expectedFamilies.length ||
      raw.families.some((f, i) => f !== expectedFamilies[i])) {
    diagnostics.push(diag(file, 1, 'catalog-families', `families 须为按固定顺序去重的 [${expectedFamilies.join(', ')}]`))
  }
  return {
    schemaVersion: HELP_SCHEMA_VERSION,
    total: entries.length,
    families: expectedFamilies,
    entries
  }
}

function loadMeta(root, catalog, diagnostics) {
  const file = 'docs/help/error-codes/meta.json'
  const abs = path.join(root, file)
  const text = readTextIfExists(abs)
  if (text === null) {
    diagnostics.push(diag(file, 1, 'meta-missing', '缺少错误码释义元数据文件 meta.json'))
    return null
  }
  let raw
  try {
    raw = JSON.parse(text)
  } catch (err) {
    diagnostics.push(diag(file, 1, 'meta-parse', `JSON 解析失败：${err.message}`))
    return null
  }
  if (typeof raw !== 'object' || raw === null || Array.isArray(raw)) {
    diagnostics.push(diag(file, 1, 'meta-parse', 'meta.json 顶层须为对象'))
    return null
  }
  const rawKeys = Object.keys(raw).sort()
  if (catalog !== null) {
    const codes = catalog.entries.map((entry) => entry.code)
    const codeSet = new Set(codes)
    for (const code of codes) {
      if (!(code in raw)) diagnostics.push(diag(file, 1, 'meta-missing', `缺少错误码 ${code} 的释义条目`))
    }
    for (const key of rawKeys) {
      if (!codeSet.has(key)) diagnostics.push(diag(file, 1, 'meta-extra', `多余或旧名错误码 ${key} 不在目录中`))
    }
  }
  const allowedFields = ['meaning', 'trigger', 'suggestion', 'relatedInterfaces']
  const out = {}
  for (const code of rawKeys) {
    const entry = raw[code]
    if (typeof entry !== 'object' || entry === null || Array.isArray(entry)) {
      diagnostics.push(diag(file, 1, 'meta-field', `错误码 ${code} 的释义须为对象`))
      continue
    }
    for (const key of Object.keys(entry)) {
      if (!allowedFields.includes(key)) {
        diagnostics.push(
          diag(file, 1, 'meta-extra-field', `错误码 ${code} 的释义含不允许的字段 ${key}（仅允许 meaning/trigger/suggestion/relatedInterfaces）`)
        )
      }
    }
    for (const field of ['meaning', 'trigger', 'suggestion']) {
      if (!(field in entry)) {
        diagnostics.push(diag(file, 1, 'meta-field', `错误码 ${code} 缺少字段 ${field}`))
        continue
      }
      checkBilingualObject(entry[field], `错误码 ${code} 的 ${field}`, file, diagnostics)
    }
    if ('relatedInterfaces' in entry) {
      if (entry.relatedInterfaces !== null) {
        checkStringArray(entry.relatedInterfaces, `错误码 ${code} 的 relatedInterfaces`, file, diagnostics)
      }
    }
    out[code] = entry
  }
  return out
}

function loadExemptions(root, catalog, diagnostics) {
  const file = 'docs/help/error-codes/exemptions.json'
  const abs = path.join(root, file)
  const text = readTextIfExists(abs)
  if (text === null) return { codes: [] }
  let raw
  try {
    raw = JSON.parse(text)
  } catch (err) {
    diagnostics.push(diag(file, 1, 'exemptions-parse', `JSON 解析失败：${err.message}`))
    return { codes: [] }
  }
  if (typeof raw !== 'object' || raw === null || Array.isArray(raw)) {
    diagnostics.push(diag(file, 1, 'exemptions-parse', 'exemptions.json 顶层须为对象'))
    return { codes: [] }
  }
  for (const key of Object.keys(raw)) {
    if (key !== 'codes') diagnostics.push(diag(file, 1, 'exemptions-field', `豁免清单含不允许的字段 ${key}`))
  }
  if (!('codes' in raw)) return { codes: [] }
  if (!Array.isArray(raw.codes)) {
    diagnostics.push(diag(file, 1, 'exemptions-field', 'codes 须为数组'))
    return { codes: [] }
  }
  const codeSet = catalog === null ? null : new Set(catalog.entries.map((entry) => entry.code))
  const seen = new Set()
  const codes = []
  for (let i = 0; i < raw.codes.length; i++) {
    const item = raw.codes[i]
    const label = `codes[${i}]`
    if (typeof item !== 'object' || item === null || Array.isArray(item)) {
      diagnostics.push(diag(file, 1, 'exemptions-field', `${label} 须为对象`))
      continue
    }
    for (const key of Object.keys(item)) {
      if (key !== 'code' && key !== 'reason') {
        diagnostics.push(diag(file, 1, 'exemptions-field', `${label} 含不允许的字段 ${key}（仅允许 code/reason）`))
      }
    }
    if (typeof item.code !== 'string' || item.code.trim() === '') {
      diagnostics.push(diag(file, 1, 'exemptions-unknown', `${label} 缺少 code`))
      continue
    }
    if (typeof item.reason !== 'string' || item.reason.trim() === '') {
      diagnostics.push(diag(file, 1, 'exemptions-empty-reason', `豁免项 ${item.code} 缺少非空 reason`))
    }
    if (seen.has(item.code)) {
      diagnostics.push(diag(file, 1, 'exemptions-dup', `豁免清单重复登记错误码 ${item.code}`))
      continue
    }
    seen.add(item.code)
    if (codeSet !== null && !codeSet.has(item.code)) {
      diagnostics.push(diag(file, 1, 'exemptions-unknown', `豁免项引用未知错误码 ${item.code}`))
    }
    codes.push({ code: item.code, reason: typeof item.reason === 'string' ? item.reason : '' })
  }
  return { codes }
}

/* ------------------------------------------------------------------ */
/* 文档 / coverage / 双语配对 / 关联引用 / 合规                       */
/* ------------------------------------------------------------------ */

function loadDocs(root, target, diagnostics, catalog) {
  const byLang = { 'zh-CN': new Map(), 'en-US': new Map() }
  const files = []
  for (const [dirName, lang] of [
    ['zh', 'zh-CN'],
    ['en', 'en-US']
  ]) {
    const dirAbs = path.join(root, 'docs/help', dirName)
    if (!fs.existsSync(dirAbs)) {
      diagnostics.push(diag(`docs/help/${dirName}`, 1, 'docs-missing', `缺少帮助文档目录 docs/help/${dirName}`))
      continue
    }
    for (const abs of walkMarkdownFiles(dirAbs)) {
      const rel = toRel(root, abs)
      const relWithin = rel.slice(`docs/help/${dirName}/`.length)
      // 排除英文发布摘要 docs/help/en/changelog/<tag>.md（由版本清单校验处理）
      if (lang === 'en-US' && /^changelog\/v\d+\.\d+\.\d+\.md$/.test(relWithin)) continue
      files.push({ abs, rel, lang, dirName, relWithin })
    }
  }

  for (const item of files) {
    const text = readTextIfExists(item.abs)
    if (text === null) continue
    const expectedSlug = item.relWithin.replace(/\.md$/i, '')
    const parsed = parseFrontmatter(text, item.rel)
    diagnostics.push(...parsed.diagnostics)
    const validated = validateFrontmatter(parsed.fields, item.rel, { expectedSlug })
    diagnostics.push(...validated.diagnostics)
    if (validated.data.slug === undefined || validated.data.category === undefined) continue
    const record = {
      lang: item.lang,
      slug: validated.data.slug,
      file: item.rel,
      data: validated.data,
      body: parsed.body
    }
    if (byLang[item.lang].has(record.slug)) {
      diagnostics.push(diag(item.rel, 1, 'bilingual-duplicate', `同一语言内 slug 重复：${record.slug}`))
      continue
    }
    byLang[item.lang].set(record.slug, record)
  }

  // zh/en 成对与字段一致
  const allSlugs = new Set([...byLang['zh-CN'].keys(), ...byLang['en-US'].keys()])
  const sortedSlugs = [...allSlugs].sort()
  for (const slug of sortedSlugs) {
    const zh = byLang['zh-CN'].get(slug)
    const en = byLang['en-US'].get(slug)
    if (!zh) {
      diagnostics.push(diag(en.file, 1, 'bilingual-missing', `英文文档 ${slug} 缺少中文配对文件`))
    }
    if (!en) {
      diagnostics.push(diag(zh.file, 1, 'bilingual-missing', `中文文档 ${slug} 缺少英文配对文件`))
    }
    if (zh && en) {
      for (const field of ['category', 'order', 'slug']) {
        if (zh.data[field] !== en.data[field]) {
          diagnostics.push(
            diag(en.file, 1, 'bilingual-mismatch', `zh/en 的 ${field} 不一致：zh=${zh.data[field]}，en=${en.data[field]}（${slug}）`)
          )
        }
      }
      for (const lang of ['zh-CN', 'en-US']) {
        const rec = byLang[lang].get(slug)
        const file = rec.file
        if (rec.data.relatedErrorCodes && rec.data.relatedErrorCodes.length > 0) {
          if (catalog === null) {
            diagnostics.push(diag(file, 1, 'related-error-unknown', '无法校验 relatedErrorCodes：错误码目录缺失'))
          } else {
            const codeSet = new Set(catalog.entries.map((entry) => entry.code))
            const familySet = new Set(catalog.families)
            for (const ref of rec.data.relatedErrorCodes) {
              if (ref.endsWith('_')) {
                const family = ref.slice(0, -1)
                if (!familySet.has(family)) {
                  diagnostics.push(diag(file, 1, 'related-error-unknown', `relatedErrorCodes 引用未知码族：${ref}`))
                }
              } else if (!codeSet.has(ref)) {
                diagnostics.push(diag(file, 1, 'related-error-unknown', `relatedErrorCodes 引用不存在的错误码：${ref}`))
              }
            }
          }
        }
      }
    }
  }

  // 同分类内 order 唯一
  for (const lang of ['zh-CN', 'en-US']) {
    const byCategory = new Map()
    for (const rec of byLang[lang].values()) {
      if (!byCategory.has(rec.data.category)) byCategory.set(rec.data.category, new Map())
      const orders = byCategory.get(rec.data.category)
      if (orders.has(rec.data.order)) {
        diagnostics.push(
          diag(rec.file, 1, 'order-duplicate', `分类 ${rec.data.category} 内 order=${rec.data.order} 重复（另见 ${orders.get(rec.data.order)}）`)
        )
      } else {
        orders.set(rec.data.order, rec.file)
      }
    }
  }

  // 9 类分类均有内容
  for (const category of HELP_DOC_CATEGORIES) {
    for (const lang of ['zh-CN', 'en-US']) {
      const has = [...byLang[lang].values()].some((rec) => rec.data.category === category)
      if (!has) {
        diagnostics.push(diag(`docs/help/${lang === 'zh-CN' ? 'zh' : 'en'}`, 1, 'category-missing', `分类 ${category} 缺少文档内容`))
      }
    }
  }

  // 排序：分类顺序 + order 升序
  const ordered = {}
  for (const lang of ['zh-CN', 'en-US']) {
    const list = [...byLang[lang].values()]
    list.sort((a, b) => {
      const ca = HELP_DOC_CATEGORIES.indexOf(a.data.category)
      const cb = HELP_DOC_CATEGORIES.indexOf(b.data.category)
      if (ca !== cb) return ca - cb
      if (a.data.order !== b.data.order) return a.data.order - b.data.order
      return a.slug < b.slug ? -1 : a.slug > b.slug ? 1 : 0
    })
    ordered[lang] = list
  }

  // 渲染 Markdown + 相关链接 + 合规扫描
  for (const lang of ['zh-CN', 'en-US']) {
    const docsSet = new Set(byLang[lang].keys())
    for (const rec of ordered[lang]) {
      const rendered = renderMarkdown(rec.body, {
        file: rec.file,
        slug: rec.slug,
        lang,
        target,
        docsSet,
        linkMode: 'doc'
      })
      diagnostics.push(...rendered.diagnostics)
      rec.rendered = rendered
      rec.plainText = markdownToPlainText(rec.body)
      diagnostics.push(...scanCompliance(rec.data.title, rec.file))
      diagnostics.push(...scanCompliance(rec.data.summary, rec.file))
      diagnostics.push(...scanCompliance(rec.body, rec.file))
    }
  }

  return { byLang, ordered }
}

function loadCoverage(root, docsByLang, diagnostics) {
  const file = 'docs/help/coverage.json'
  const abs = path.join(root, file)
  const text = readTextIfExists(abs)
  if (text === null) {
    diagnostics.push(diag(file, 1, 'coverage-missing', '缺少覆盖清单 coverage.json'))
    return null
  }
  let raw
  try {
    raw = JSON.parse(text)
  } catch (err) {
    diagnostics.push(diag(file, 1, 'coverage-parse', `JSON 解析失败：${err.message}`))
    return null
  }
  if (typeof raw !== 'object' || raw === null || Array.isArray(raw)) {
    diagnostics.push(diag(file, 1, 'coverage-parse', 'coverage.json 顶层须为对象'))
    return null
  }
  if (raw.schemaVersion !== HELP_SCHEMA_VERSION) {
    diagnostics.push(diag(file, 1, 'coverage-field', `schemaVersion 须为 ${HELP_SCHEMA_VERSION}`))
  }
  for (const key of Object.keys(raw)) {
    if (key !== 'schemaVersion' && key !== 'modules') {
      diagnostics.push(diag(file, 1, 'coverage-field', `含未知顶层字段 ${key}`))
    }
  }
  if (!Array.isArray(raw.modules)) {
    diagnostics.push(diag(file, 1, 'coverage-field', 'modules 须为数组'))
    return null
  }
  const seenKeys = new Set()
  const docsZh = docsByLang['zh-CN']
  const docsEn = docsByLang['en-US']
  for (let i = 0; i < raw.modules.length; i++) {
    const mod = raw.modules[i]
    const label = `modules[${i}]`
    if (typeof mod !== 'object' || mod === null || Array.isArray(mod)) {
      diagnostics.push(diag(file, 1, 'coverage-field', `${label} 须为对象`))
      continue
    }
    for (const key of Object.keys(mod)) {
      if (key !== 'key' && key !== 'pages' && key !== 'docs') {
        diagnostics.push(diag(file, 1, 'coverage-field', `${label} 含未知字段 ${key}`))
      }
    }
    if (typeof mod.key !== 'string' || mod.key.trim() === '') {
      diagnostics.push(diag(file, 1, 'coverage-field', `${label}.key 须为非空字符串`))
      continue
    }
    if (!HELP_PUBLISHED_MODULES.includes(mod.key)) {
      diagnostics.push(diag(file, 1, 'coverage-module', `${label}.key 不是已发布模块：${mod.key}`))
    }
    if (seenKeys.has(mod.key)) {
      diagnostics.push(diag(file, 1, 'coverage-module', `模块重复：${mod.key}`))
    }
    seenKeys.add(mod.key)
    if (!Array.isArray(mod.pages) || mod.pages.length === 0) {
      diagnostics.push(diag(file, 1, 'coverage-pages', `模块 ${mod.key} 的 pages 须为非空数组`))
    } else {
      const pageSet = new Set()
      for (let p = 0; p < mod.pages.length; p++) {
        const page = mod.pages[p]
        if (typeof page !== 'string' || page.trim() === '') {
          diagnostics.push(diag(file, 1, 'coverage-pages', `模块 ${mod.key} 的 pages[${p}] 须为非空字符串`))
          continue
        }
        if (pageSet.has(page)) {
          diagnostics.push(diag(file, 1, 'coverage-pages', `模块 ${mod.key} 的页面/页签 key 重复：${page}`))
        }
        pageSet.add(page)
      }
    }
    if (!Array.isArray(mod.docs) || mod.docs.length === 0) {
      diagnostics.push(diag(file, 1, 'coverage-docs', `模块 ${mod.key} 的 docs 须为非空数组`))
    } else {
      const docSet = new Set()
      for (let d = 0; d < mod.docs.length; d++) {
        const slug = mod.docs[d]
        if (typeof slug !== 'string' || slug.trim() === '') {
          diagnostics.push(diag(file, 1, 'coverage-docs', `模块 ${mod.key} 的 docs[${d}] 须为非空字符串`))
          continue
        }
        if (docSet.has(slug)) {
          diagnostics.push(diag(file, 1, 'coverage-docs', `模块 ${mod.key} 的 docs 重复引用：${slug}`))
        }
        docSet.add(slug)
        for (const [lang, docsMap] of [
          ['zh-CN', docsZh],
          ['en-US', docsEn]
        ]) {
          const rec = docsMap.get(slug)
          if (!rec) {
            diagnostics.push(diag(file, 1, 'coverage-docs', `模块 ${mod.key} 引用的文档不存在（${lang}）：${slug}`))
          } else if (rec.data.category !== 'module_manual') {
            diagnostics.push(
              diag(file, 1, 'coverage-docs', `模块 ${mod.key} 引用的文档 ${slug} 分类须为 module_manual，实际 ${rec.data.category}`)
            )
          }
        }
      }
    }
  }
  for (const mod of HELP_PUBLISHED_MODULES) {
    if (!seenKeys.has(mod)) {
      diagnostics.push(diag(file, 1, 'coverage-module', `覆盖清单缺少已发布模块：${mod}`))
    }
  }
  return raw
}

/* ------------------------------------------------------------------ */
/* 版本清单（CHANGELOG + en/changelog/<tag>.md）                         */
/* ------------------------------------------------------------------ */

function compareSemverDesc(a, b) {
  const pa = a.version.split('.').map((n) => Number.parseInt(n, 10))
  const pb = b.version.split('.').map((n) => Number.parseInt(n, 10))
  for (let i = 0; i < 3; i++) {
    if (pa[i] !== pb[i]) return pb[i] - pa[i]
  }
  return 0
}

export function loadVersions(root, diagnostics) {
  const changelogRel = 'CHANGELOG.md'
  const changelogAbs = path.join(root, changelogRel)
  const text = readTextIfExists(changelogAbs)
  if (text === null) {
    diagnostics.push(diag(changelogRel, 1, 'changelog-missing', '缺少 CHANGELOG.md'))
    return null
  }
  const lines = text.replace(/\r\n?/g, '\n').split('\n')
  const sections = []
  let current = null
  const formalRe = /^## (v\d+\.\d+\.\d+) - (\d{4}-\d{2}-\d{2})\s*$/
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]
    if (/^## /.test(line)) {
      if (current !== null) {
        current.body = current.bodyLines.join('\n').trim()
        sections.push(current)
        current = null
      }
      const m = line.match(formalRe)
      if (m) {
        current = { tag: m[1], version: m[1].slice(1), date: m[2], line: i + 1, bodyLines: [] }
      }
      continue
    }
    if (current !== null) current.bodyLines.push(line)
  }
  if (current !== null) {
    current.body = current.bodyLines.join('\n').trim()
    sections.push(current)
  }
  if (sections.length === 0) {
    diagnostics.push(diag(changelogRel, 1, 'versions-empty', 'CHANGELOG.md 未找到任何正式版本小节（^## vX.Y.Z - YYYY-MM-DD$）'))
    return null
  }
  const seenTags = new Set()
  for (const section of sections) {
    if (seenTags.has(section.tag)) diagnostics.push(diag(changelogRel, section.line, 'versions-duplicate', `版本 tag 重复：${section.tag}`))
    seenTags.add(section.tag)
    if (!isValidDate(section.date)) diagnostics.push(diag(changelogRel, section.line, 'versions-date', `版本日期非法：${section.date}`))
  }

  // 与 release.yml 产物命名一致
  const releaseRel = '.github/workflows/release.yml'
  const releaseText = readTextIfExists(path.join(root, releaseRel))
  if (releaseText === null) {
    diagnostics.push(diag(releaseRel, 1, 'release-assets-mismatch', '缺少发布工作流文件，无法核对发布产物清单'))
  } else {
    for (const asset of HELP_RELEASE_ASSETS) {
      if (!releaseText.includes(asset)) {
        diagnostics.push(diag(releaseRel, 1, 'release-assets-mismatch', `release.yml 未声明产物 ${asset}`))
      }
    }
  }

  const enDirRel = 'docs/help/en/changelog'
  const enDirAbs = path.join(root, enDirRel)
  if (!fs.existsSync(enDirAbs)) {
    diagnostics.push(diag(enDirRel, 1, 'changelog-en-dir-missing', '缺少英文发布摘要目录 docs/help/en/changelog'))
  } else {
    for (const name of fs.readdirSync(enDirAbs)) {
      if (/^v\d+\.\d+\.\d+\.md$/.test(name) && !seenTags.has(name.slice(0, -3))) {
        diagnostics.push(diag(`${enDirRel}/${name}`, 1, 'changelog-en-extra', `英文发布摘要 ${name} 无对应 CHANGELOG 正式版本`))
      }
    }
  }

  const releases = []
  for (const section of sections) {
    const enRel = `${enDirRel}/${section.tag}.md`
    const enText = readTextIfExists(path.join(root, enRel))
    if (enText === null || enText.trim() === '') {
      diagnostics.push(diag(enRel, 1, 'changelog-en-missing', `版本 ${section.tag} 缺少非空英文发布摘要 ${enRel}`))
    }
    const zhRendered = renderMarkdown(section.body, {
      file: changelogRel,
      slug: `changelog/${section.tag}`,
      lang: 'zh-CN',
      target: 'site',
      docsSet: new Set(),
      linkMode: 'release'
    })
    for (const d of zhRendered.diagnostics) diagnostics.push({ ...d, file: changelogRel })
    const zhPlain = markdownToPlainText(section.body)
    if (zhPlain === '') diagnostics.push(diag(changelogRel, section.line, 'versions-notes-empty', `版本 ${section.tag} 中文说明为空`))
    let enRendered = { html: '', headings: [], diagnostics: [] }
    let enPlain = ''
    if (enText !== null && enText.trim() !== '') {
      enRendered = renderMarkdown(enText, {
        file: enRel,
        slug: `changelog/${section.tag}`,
        lang: 'en-US',
        target: 'site',
        docsSet: new Set(),
        linkMode: 'release'
      })
      diagnostics.push(...enRendered.diagnostics)
      diagnostics.push(...scanCompliance(enText, enRel))
      enPlain = markdownToPlainText(enText)
      if (enPlain === '') diagnostics.push(diag(enRel, 1, 'changelog-en-empty', `版本 ${section.tag} 英文摘要为空`))
    }
    const releaseUrl = `https://github.com/xyztony999/dougong/releases/tag/${section.tag}`
    const assets = HELP_RELEASE_ASSETS.map((name) => ({
      name,
      url: `https://github.com/xyztony999/dougong/releases/download/${section.tag}/${name}`
    }))
    releases.push({
      tag: section.tag,
      version: section.version,
      date: section.date,
      notes: zhRendered.html,
      notesEn: enRendered.html,
      summary: truncateSummary(zhPlain, HELP_RELEASE_NOTES_MAX_SUMMARY),
      summaryEn: truncateSummary(enPlain, HELP_RELEASE_NOTES_MAX_SUMMARY),
      releaseUrl,
      assets,
      latest: false,
      _semverSource: section.tag
    })
    void releaseUrl
    void assets
    // 素材中若有显式伪哈希/危险链接已在 renderMarkdown 中拦截
  }
  releases.sort(compareSemverDesc)
  releases.forEach((entry, index) => {
    entry.latest = index === 0
  })
  for (const entry of releases) delete entry._semverSource
  return {
    schemaVersion: HELP_SCHEMA_VERSION,
    latest: releases.length > 0 ? releases[0].tag : null,
    releases
  }
}

/* ------------------------------------------------------------------ */
/* 下载与校验说明                                                       */
/* ------------------------------------------------------------------ */

function collectStrings(value, out = []) {
  if (typeof value === 'string') out.push(value)
  else if (Array.isArray(value)) for (const item of value) collectStrings(item, out)
  else if (typeof value === 'object' && value !== null) {
    for (const key of Object.keys(value)) collectStrings(value[key], out)
  }
  return out
}

export function loadDownloadGuide(root, diagnostics) {
  const fileRel = 'docs/help/releases/download-guide.json'
  const abs = path.join(root, fileRel)
  const text = readTextIfExists(abs)
  if (text === null) {
    diagnostics.push(diag(fileRel, 1, 'download-guide-missing', '缺少下载与校验说明源文件'))
    return null
  }
  let raw
  try {
    raw = JSON.parse(text)
  } catch (err) {
    diagnostics.push(diag(fileRel, 1, 'download-guide-parse', `JSON 解析失败：${err.message}`))
    return null
  }
  if (typeof raw !== 'object' || raw === null || Array.isArray(raw)) {
    diagnostics.push(diag(fileRel, 1, 'download-guide-parse', 'download-guide.json 顶层须为对象'))
    return null
  }
  const allowedTop = [
    'schemaVersion',
    'installCommand',
    'upgradeCommand',
    'upgradeNote',
    'mirrorExamples',
    'requirements',
    'afterInstall',
    'verification'
  ]
  for (const key of Object.keys(raw)) {
    if (!allowedTop.includes(key)) diagnostics.push(diag(fileRel, 1, 'download-guide-field', `含未知顶层字段 ${key}`))
  }
  if (raw.schemaVersion !== HELP_SCHEMA_VERSION) {
    diagnostics.push(diag(fileRel, 1, 'download-guide-field', `schemaVersion 须为 ${HELP_SCHEMA_VERSION}`))
  }
  const readme = readTextIfExists(path.join(root, 'README.md'))
  const security = readTextIfExists(path.join(root, 'SECURITY.md'))
  const installSh = readTextIfExists(path.join(root, 'install.sh'))

  const installCommand = typeof raw.installCommand === 'string' ? raw.installCommand.trim() : ''
  if (installCommand === '') {
    diagnostics.push(diag(fileRel, 1, 'download-guide-field', 'installCommand 不能为空'))
  } else if (readme === null || !readme.includes(installCommand)) {
    diagnostics.push(diag(fileRel, 1, 'download-guide-install-command', 'installCommand 未逐字出现在 README.md'))
  }
  const upgradeCommand = typeof raw.upgradeCommand === 'string' ? raw.upgradeCommand.trim() : ''
  if (upgradeCommand === '') {
    diagnostics.push(diag(fileRel, 1, 'download-guide-field', 'upgradeCommand 不能为空'))
  } else if (upgradeCommand !== installCommand) {
    diagnostics.push(diag(fileRel, 1, 'download-guide-upgrade-command', 'upgradeCommand 必须与 installCommand 严格相等'))
  }
  checkBilingualObject(raw.upgradeNote, 'upgradeNote', fileRel, diagnostics)

  if (!Array.isArray(raw.mirrorExamples)) {
    diagnostics.push(diag(fileRel, 1, 'download-guide-field', 'mirrorExamples 须为数组'))
  } else {
    if (raw.mirrorExamples.length > HELP_DOWNLOAD_GUIDE_MAX_MIRRORS) {
      diagnostics.push(diag(fileRel, 1, 'download-guide-mirrors', `mirrorExamples 不得超过 ${HELP_DOWNLOAD_GUIDE_MAX_MIRRORS} 项`))
    }
    raw.mirrorExamples.forEach((item, i) => {
      const label = `mirrorExamples[${i}]`
      if (typeof item !== 'object' || item === null || Array.isArray(item)) {
        diagnostics.push(diag(fileRel, 1, 'download-guide-field', `${label} 须为对象`))
        return
      }
      checkBilingualObject(item.label, `${label}.label`, fileRel, diagnostics)
      if (typeof item.command !== 'string' || item.command.trim() === '') {
        diagnostics.push(diag(fileRel, 1, 'download-guide-field', `${label}.command 不能为空`))
      }
      if (item.note !== null && item.note !== undefined) {
        checkBilingualObject(item.note, `${label}.note`, fileRel, diagnostics)
      }
    })
  }
  for (const field of ['requirements', 'afterInstall']) {
    const value = raw[field]
    if (typeof value !== 'object' || value === null || Array.isArray(value)) {
      diagnostics.push(diag(fileRel, 1, 'download-guide-field', `${field} 须为 {zh, en} 对象`))
      continue
    }
    for (const lang of ['zh', 'en']) {
      checkStringArray(value[lang], `${field}.${lang}`, fileRel, diagnostics, { nonEmpty: true })
    }
  }
  const v = raw.verification
  if (typeof v !== 'object' || v === null || Array.isArray(v)) {
    diagnostics.push(diag(fileRel, 1, 'download-guide-field', 'verification 须为对象'))
  } else {
    checkBilingualObject(v.summary, 'verification.summary', fileRel, diagnostics)
    if (typeof v.steps !== 'undefined') {
      if (!Array.isArray(v.steps) || v.steps.length === 0) {
        diagnostics.push(diag(fileRel, 1, 'download-guide-field', 'verification.steps 须为非空数组'))
      } else {
        v.steps.forEach((step, i) => {
          const label = `verification.steps[${i}]`
          if (typeof step !== 'object' || step === null) {
            diagnostics.push(diag(fileRel, 1, 'download-guide-field', `${label} 须为对象`))
            return
          }
          checkBilingualObject(step.title, `${label}.title`, fileRel, diagnostics)
          checkBilingualObject(step.detail, `${label}.detail`, fileRel, diagnostics)
        })
      }
    } else {
      diagnostics.push(diag(fileRel, 1, 'download-guide-field', '缺少 verification.steps'))
    }
    const identity = typeof v.identity === 'string' ? v.identity.trim() : ''
    if (identity === '') {
      diagnostics.push(diag(fileRel, 1, 'download-guide-field', 'verification.identity 不能为空'))
    } else {
      if (!identity.startsWith(SIGSTORE_IDENTITY_PREFIX)) {
        diagnostics.push(diag(fileRel, 1, 'download-guide-identity', `verification.identity 须以 ${SIGSTORE_IDENTITY_PREFIX} 开头`))
      }
      if (security === null || !security.includes(identity)) {
        diagnostics.push(diag(fileRel, 1, 'download-guide-identity', 'verification.identity 未出现在 SECURITY.md'))
      }
    }
    const issuer = typeof v.issuer === 'string' ? v.issuer.trim() : ''
    if (issuer !== SIGSTORE_ISSUER) {
      diagnostics.push(diag(fileRel, 1, 'download-guide-issuer', `verification.issuer 必须等于 ${SIGSTORE_ISSUER}`))
    }
    if (security === null || !security.includes(SIGSTORE_ISSUER)) {
      diagnostics.push(diag(fileRel, 1, 'download-guide-issuer', 'verification.issuer 未出现在 SECURITY.md'))
    }
    const skipEnv = typeof v.skipEnv === 'string' ? v.skipEnv.trim() : ''
    if (skipEnv !== SIGSTORE_SKIP_ENV) {
      diagnostics.push(diag(fileRel, 1, 'download-guide-skip-env', `verification.skipEnv 必须等于 ${SIGSTORE_SKIP_ENV}`))
    }
    if ((security === null || !security.includes(SIGSTORE_SKIP_ENV)) && (installSh === null || !installSh.includes(SIGSTORE_SKIP_ENV))) {
      diagnostics.push(diag(fileRel, 1, 'download-guide-skip-env', 'verification.skipEnv 未出现在 SECURITY.md 或 install.sh'))
    }
    checkBilingualObject(v.skipNote, 'verification.skipNote', fileRel, diagnostics)
    if (!Array.isArray(v.manualCommands) || v.manualCommands.length === 0) {
      diagnostics.push(diag(fileRel, 1, 'download-guide-field', 'verification.manualCommands 须为非空数组'))
    } else {
      v.manualCommands.forEach((cmd, i) => {
        const label = `verification.manualCommands[${i}]`
        if (typeof cmd !== 'object' || cmd === null) {
          diagnostics.push(diag(fileRel, 1, 'download-guide-field', `${label} 须为对象`))
          return
        }
        checkBilingualObject(cmd.title, `${label}.title`, fileRel, diagnostics)
        if (typeof cmd.command !== 'string' || cmd.command.trim() === '') {
          diagnostics.push(diag(fileRel, 1, 'download-guide-field', `${label}.command 不能为空`))
        }
      })
    }
  }

  // 外链白名单 + 示例规范 + 内嵌 64 位 hex 禁止
  const strings = collectStrings(raw)
  for (const s of strings) {
    let m
    RAW_URL_RE.lastIndex = 0
    while ((m = RAW_URL_RE.exec(s)) !== null) {
      let url = m[0].replace(/[.,;:!?，。；：！？]+$/u, '')
      if (url.endsWith(')')) url = url.slice(0, -1)
      if (!url.startsWith('https://') || !isAllowedExternalUrl(url)) {
        diagnostics.push(diag(fileRel, 1, 'download-guide-external-link', `外链不在白名单：${url}`))
      }
    }
  }
  const allGuideText = strings.join('\n')
  for (const d of scanCompliance(allGuideText, fileRel, { checkUrls: false })) diagnostics.push(d)
  const hexRe = /\b[0-9a-fA-F]{64}\b/
  const scanHexSources = [
    ['download-guide.json 字段', allGuideText],
    ['README.md', readme ?? ''],
    ['SECURITY.md', security ?? ''],
    ['install.sh', installSh ?? '']
  ]
  for (const [label, content] of scanHexSources) {
    const hit = content.match(hexRe)
    if (hit) {
      diagnostics.push(diag(fileRel, 1, 'download-guide-hex-literal', `${label} 含 64 位 hex 字面量（禁止内嵌具体哈希）：${hit[0]}`))
    }
  }

  // 归一化输出（只保留契约字段，保持固定顺序）
  const normalized = {
    schemaVersion: HELP_SCHEMA_VERSION,
    installCommand,
    upgradeCommand,
    upgradeNote: { zh: raw.upgradeNote?.zh ?? '', en: raw.upgradeNote?.en ?? '' },
    mirrorExamples: Array.isArray(raw.mirrorExamples)
      ? raw.mirrorExamples.map((item) => ({
          label: { zh: item.label?.zh ?? '', en: item.label?.en ?? '' },
          command: item.command ?? '',
          note: item.note === null || item.note === undefined ? null : { zh: item.note.zh ?? '', en: item.note.en ?? '' }
        }))
      : [],
    requirements: {
      zh: Array.isArray(raw.requirements?.zh) ? [...raw.requirements.zh] : [],
      en: Array.isArray(raw.requirements?.en) ? [...raw.requirements.en] : []
    },
    afterInstall: {
      zh: Array.isArray(raw.afterInstall?.zh) ? [...raw.afterInstall.zh] : [],
      en: Array.isArray(raw.afterInstall?.en) ? [...raw.afterInstall.en] : []
    },
    verification: {
      summary: { zh: v?.summary?.zh ?? '', en: v?.summary?.en ?? '' },
      identity: v?.identity ?? '',
      issuer: v?.issuer ?? '',
      steps: Array.isArray(v?.steps)
        ? v.steps.map((step) => ({
            title: { zh: step.title?.zh ?? '', en: step.title?.en ?? '' },
            detail: { zh: step.detail?.zh ?? '', en: step.detail?.en ?? '' }
          }))
        : [],
      skipEnv: v?.skipEnv ?? '',
      skipNote: { zh: v?.skipNote?.zh ?? '', en: v?.skipNote?.en ?? '' },
      manualCommands: Array.isArray(v?.manualCommands)
        ? v.manualCommands.map((cmd) => ({
            title: { zh: cmd.title?.zh ?? '', en: cmd.title?.en ?? '' },
            command: cmd.command ?? ''
          }))
        : []
    }
  }
  return normalized
}

/* ------------------------------------------------------------------ */
/* 官网 UI 字典校验（键集 / 占位符一致、值非空）                         */
/* ------------------------------------------------------------------ */

export function validateI18n(root, diagnostics) {
  const files = {
    zh: 'site/src/i18n/zh-CN.json',
    en: 'site/src/i18n/en-US.json'
  }
  const parsed = {}
  for (const [lang, rel] of Object.entries(files)) {
    const text = readTextIfExists(path.join(root, rel))
    if (text === null) {
      diagnostics.push(diag(rel, 1, 'i18n-missing', `缺少官网 UI 字典 ${rel}`))
      continue
    }
    let raw
    try {
      raw = JSON.parse(text)
    } catch (err) {
      diagnostics.push(diag(rel, 1, 'i18n-parse', `JSON 解析失败：${err.message}`))
      continue
    }
    if (typeof raw !== 'object' || raw === null || Array.isArray(raw)) {
      diagnostics.push(diag(rel, 1, 'i18n-parse', '字典顶层须为对象'))
      continue
    }
    parsed[lang] = raw
    for (const [key, value] of Object.entries(raw)) {
      if (typeof value !== 'string') {
        diagnostics.push(diag(rel, 1, 'i18n-type', `键 ${key} 的值须为字符串`))
      } else if (value.trim() === '') {
        diagnostics.push(diag(rel, 1, 'i18n-empty', `键 ${key} 的值不能为空`))
      } else if (/\{\{|\}\}/.test(value)) {
        diagnostics.push(diag(rel, 1, 'i18n-placeholder', `键 ${key} 含非法双花括号占位`))
      }
    }
  }
  if (parsed.zh && parsed.en) {
    const zhKeys = new Set(Object.keys(parsed.zh))
    const enKeys = new Set(Object.keys(parsed.en))
    for (const key of zhKeys) {
      if (!enKeys.has(key)) diagnostics.push(diag(files.en, 1, 'i18n-key', `英文词典缺少键 ${key}`))
    }
    for (const key of enKeys) {
      if (!zhKeys.has(key)) diagnostics.push(diag(files.zh, 1, 'i18n-key', `中文词典缺少键 ${key}`))
    }
    const placeholderRe = /\{([A-Za-z0-9_]+)\}/g
    for (const key of zhKeys) {
      if (!enKeys.has(key)) continue
      const zhVal = String(parsed.zh[key])
      const enVal = String(parsed.en[key])
      const ph = (s) => {
        const set = new Set()
        let m
        placeholderRe.lastIndex = 0
        while ((m = placeholderRe.exec(s)) !== null) set.add(m[1])
        return [...set].sort().join(',')
      }
      if (ph(zhVal) !== ph(enVal)) {
        diagnostics.push(diag(files.en, 1, 'i18n-placeholder', `键 ${key} 的中英占位符集合不一致`))
      }
    }
  }
}

/* ------------------------------------------------------------------ */
/* 入口                                                                  */
/* ------------------------------------------------------------------ */

export function validateRepository(root, opts = {}) {
  const target = opts.target === 'frontend' ? 'frontend' : 'site'
  const needVersions = opts.needVersions ?? true
  const needDownloadGuide = opts.needDownloadGuide ?? true
  const needI18n = opts.needI18n ?? true
  const diagnostics = []

  const catalog = loadCatalog(root, diagnostics)
  const meta = loadMeta(root, catalog, diagnostics)
  const exemptions = loadExemptions(root, catalog, diagnostics)
  const { byLang, ordered } = loadDocs(root, target, diagnostics, catalog)
  const coverage = loadCoverage(root, byLang, diagnostics)
  let versions = null
  let downloadGuide = null
  if (needVersions) versions = loadVersions(root, diagnostics)
  if (needDownloadGuide) downloadGuide = loadDownloadGuide(root, diagnostics)
  if (needI18n) validateI18n(root, diagnostics)

  // 去重诊断（保留出现顺序）
  const seen = new Set()
  const deduped = []
  for (const d of diagnostics) {
    const key = `${d.file}\u0000${d.line}\u0000${d.rule}\u0000${d.message}`
    if (seen.has(key)) continue
    seen.add(key)
    deduped.push(d)
  }

  return {
    diagnostics: deduped,
    catalog,
    meta,
    exemptions,
    coverage,
    docsByLang: byLang,
    orderedDocs: ordered,
    versions,
    downloadGuide
  }
}

export function categoryTitle(category, lang) {
  return HELP_CATEGORY_TITLES[lang][category]
}
