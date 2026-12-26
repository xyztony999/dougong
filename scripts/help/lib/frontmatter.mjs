/**
 * frontmatter 简单 YAML 子集解析与校验（api-help.md §3.6.2 / §3.6.3）。
 * 支持：`---` 起止、`key: value`、字符串/整数、内联数组 `[a, b]`、块列表 `- item`。
 * 不支持：嵌套、锚点、多行标量；未知字段 / 类型错误 / 非法日期一律报诊断。
 */
import { HELP_DOC_CATEGORIES, HELP_PUBLISHED_MODULES } from './constants.mjs'

export const REQUIRED_FRONTMATTER_FIELDS = [
  'slug',
  'title',
  'summary',
  'category',
  'order',
  'updated'
]

export const OPTIONAL_FRONTMATTER_FIELDS = ['modules', 'relatedErrorCodes', 'source']

export const ALLOWED_FRONTMATTER_FIELDS = new Set([
  ...REQUIRED_FRONTMATTER_FIELDS,
  ...OPTIONAL_FRONTMATTER_FIELDS
])

function isQuotedString(raw) {
  if (raw.length < 2) return false
  const first = raw[0]
  const last = raw[raw.length - 1]
  return (first === '"' && last === '"') || (first === "'" && last === "'")
}

function stripQuotes(raw) {
  if (!isQuotedString(raw)) return raw
  const inner = raw.slice(1, -1)
  if (raw[0] === '"') {
    return inner.replace(/\\n/g, '\n').replace(/\\"/g, '"').replace(/\\\\/g, '\\')
  }
  return inner.replace(/''/g, "'")
}

function parseInlineArray(raw) {
  const inner = raw.slice(1, -1).trim()
  if (inner === '') return { items: [] }
  const items = inner.split(',').map((item) => item.trim())
  const out = []
  for (const item of items) {
    if (item === '') {
      return { error: '内联数组含空元素' }
    }
    if (item.startsWith('[') || item.endsWith(']') || item.startsWith('{') || item.endsWith('}')) {
      return { error: '内联数组不支持嵌套' }
    }
    out.push(stripQuotes(item))
  }
  return { items: out }
}

/**
 * 解析 frontmatter 文本。返回 { fields: Map<key,{value,type,line}>, body, diagnostics }。
 * 语法/结构错误写入 diagnostics；类型/字段语义由 validateFrontmatter 负责。
 */
export function parseFrontmatter(text, file = '<input>') {
  const diagnostics = []
  const normalized = String(text).replace(/^\uFEFF/, '').replace(/\r\n?/g, '\n')
  const lines = normalized.split('\n')
  if (lines.length === 0 || lines[0].trim() !== '---') {
    diagnostics.push({ file, line: 1, rule: 'frontmatter-start', message: '文件必须以 --- 开头' })
    return { fields: new Map(), body: normalized, diagnostics, hasFrontmatter: false }
  }
  let end = -1
  for (let i = 1; i < lines.length; i++) {
    if (lines[i].trim() === '---') {
      end = i
      break
    }
  }
  if (end < 0) {
    diagnostics.push({ file, line: 1, rule: 'frontmatter-end', message: 'frontmatter 缺少结束的 ---' })
    return { fields: new Map(), body: normalized, diagnostics, hasFrontmatter: false }
  }
  const fields = new Map()
  let currentListKey = null
  for (let i = 1; i < end; i++) {
    const rawLine = lines[i]
    const lineNo = i + 1
    if (rawLine.trim() === '') continue
    const isIndented = /^\s/.test(rawLine)
    const listMatch = rawLine.match(/^\s*-\s+(.*)$/)
    if (listMatch) {
      if (currentListKey === null) {
        diagnostics.push({
          file,
          line: lineNo,
          rule: 'frontmatter-nested',
          message: '列表项前缺少数组字段名'
        })
        continue
      }
      const entry = fields.get(currentListKey)
      const item = stripQuotes(listMatch[1].trim())
      if (item === '') {
        diagnostics.push({ file, line: lineNo, rule: 'frontmatter-type', message: `字段 ${currentListKey} 的列表项为空` })
        continue
      }
      entry.value.push(item)
      continue
    }
    if (isIndented) {
      diagnostics.push({
        file,
        line: lineNo,
        rule: 'frontmatter-nested',
        message: '不支持缩进嵌套（仅支持简单标量、内联数组与块列表）'
      })
      currentListKey = null
      continue
    }
    const kv = rawLine.match(/^([A-Za-z][A-Za-z0-9_]*):(?:\s*(.*))?$/)
    if (!kv) {
      diagnostics.push({ file, line: lineNo, rule: 'frontmatter-key', message: `无法解析 frontmatter 行：${rawLine}` })
      currentListKey = null
      continue
    }
    const key = kv[1]
    const rawValue = (kv[2] ?? '').trim()
    if (fields.has(key)) {
      diagnostics.push({ file, line: lineNo, rule: 'frontmatter-duplicate', message: `字段 ${key} 重复定义` })
    }
    if (rawValue === '') {
      // 块列表开头
      fields.set(key, { value: [], type: 'array', line: lineNo, blockList: true })
      currentListKey = key
      continue
    }
    if (rawValue === '|' || rawValue === '>' || rawValue === '|-' || rawValue === '>-') {
      diagnostics.push({
        file,
        line: lineNo,
        rule: 'frontmatter-nested',
        message: `字段 ${key} 不支持多行标量`
      })
      currentListKey = null
      continue
    }
    if (rawValue.startsWith('{')) {
      diagnostics.push({
        file,
        line: lineNo,
        rule: 'frontmatter-nested',
        message: `字段 ${key} 不支持嵌套对象`
      })
      currentListKey = null
      continue
    }
    if (rawValue.startsWith('[')) {
      if (!rawValue.endsWith(']')) {
        diagnostics.push({ file, line: lineNo, rule: 'frontmatter-type', message: `字段 ${key} 的内联数组缺少 ]` })
        currentListKey = null
        continue
      }
      const parsed = parseInlineArray(rawValue)
      if (parsed.error) {
        diagnostics.push({ file, line: lineNo, rule: 'frontmatter-type', message: `字段 ${key}：${parsed.error}` })
        currentListKey = null
        continue
      }
      fields.set(key, { value: parsed.items, type: 'array', line: lineNo })
      currentListKey = null
      continue
    }
    // 未加引号的值里出现 "key: value" 样式视为嵌套
    if (!isQuotedString(rawValue) && /:\s/.test(rawValue)) {
      diagnostics.push({
        file,
        line: lineNo,
        rule: 'frontmatter-nested',
        message: `字段 ${key} 的值疑似嵌套（不支持嵌套对象）`
      })
      currentListKey = null
      continue
    }
    if (/^-?\d+$/.test(rawValue)) {
      fields.set(key, { value: Number.parseInt(rawValue, 10), type: 'integer', line: lineNo })
    } else {
      fields.set(key, { value: stripQuotes(rawValue), type: 'string', line: lineNo })
    }
    currentListKey = null
  }
  const body = lines.slice(end + 1).join('\n')
  return { fields, body, diagnostics, hasFrontmatter: true }
}

export function isValidDate(value) {
  if (typeof value !== 'string' || !/^\d{4}-\d{2}-\d{2}$/.test(value)) return false
  const [y, m, d] = value.split('-').map((part) => Number.parseInt(part, 10))
  if (m < 1 || m > 12 || d < 1 || d > 31) return false
  const date = new Date(Date.UTC(y, m - 1, d))
  return date.getUTCFullYear() === y && date.getUTCMonth() === m - 1 && date.getUTCDate() === d
}

function typeName(type) {
  return type === 'integer' ? '整数' : type === 'array' ? '字符串数组' : '字符串'
}

/**
 * 校验 frontmatter 字段（必填/类型/枚举/日期/摘要长度/模块白名单/数组去重）。
 * 返回 { data, diagnostics }；data 仅在无字段诊断时保证可用。
 */
export function validateFrontmatter(fields, file = '<input>', opts = {}) {
  const diagnostics = []
  const data = {}
  const push = (field, rule, message) => {
    const line = fields.get(field)?.line ?? 1
    diagnostics.push({ file, line, rule, message })
  }

  for (const key of fields.keys()) {
    if (!ALLOWED_FRONTMATTER_FIELDS.has(key)) {
      push(key, 'frontmatter-unknown', `未知 frontmatter 字段 ${key}`)
    }
  }
  for (const key of REQUIRED_FRONTMATTER_FIELDS) {
    if (!fields.has(key)) {
      diagnostics.push({ file, line: 1, rule: 'frontmatter-required', message: `缺少必填字段 ${key}` })
    }
  }

  const getString = (key, { allowEmpty = false, trim = true } = {}) => {
    const entry = fields.get(key)
    if (!entry) return null
    if (entry.type !== 'string') {
      push(key, 'frontmatter-type', `字段 ${key} 应为字符串，实际为${typeName(entry.type)}`)
      return null
    }
    const value = trim ? entry.value.trim() : entry.value
    if (!allowEmpty && value === '') {
      push(key, 'frontmatter-value', `字段 ${key} 不能为空`)
      return null
    }
    return value
  }

  const getArray = (key, { required = false } = {}) => {
    const entry = fields.get(key)
    if (!entry) {
      if (required) push(key, 'frontmatter-required', `缺少必填字段 ${key}`)
      return null
    }
    if (entry.type !== 'array') {
      push(key, 'frontmatter-type', `字段 ${key} 应为数组，实际为${typeName(entry.type)}`)
      return null
    }
    const values = entry.value.map((item) => String(item).trim())
    if (values.some((item) => item === '')) {
      push(key, 'frontmatter-value', `字段 ${key} 的数组元素不能为空`)
      return null
    }
    return values
  }

  const slug = getString('slug')
  if (slug !== null) {
    if (/\s/.test(slug) || slug.startsWith('/') || slug.endsWith('/')) {
      push('slug', 'frontmatter-value', `字段 slug 格式不合法：${slug}`)
    } else {
      data.slug = slug
    }
  }
  const title = getString('title')
  if (title !== null) data.title = title
  const summary = getString('summary')
  if (summary !== null) {
    if (Array.from(summary).length > 120) {
      push('summary', 'frontmatter-summary', '字段 summary 超过 120 字')
    }
    data.summary = summary
  }
  const category = getString('category')
  if (category !== null) {
    if (!HELP_DOC_CATEGORIES.includes(category)) {
      push('category', 'frontmatter-enum', `字段 category 取值非法：${category}`)
    } else {
      data.category = category
    }
  }
  const orderEntry = fields.get('order')
  if (orderEntry) {
    if (orderEntry.type !== 'integer') {
      push('order', 'frontmatter-type', `字段 order 应为整数，实际为${typeName(orderEntry.type)}`)
    } else if (orderEntry.value < 0) {
      push('order', 'frontmatter-range', '字段 order 必须大于等于 0')
    } else {
      data.order = orderEntry.value
    }
  }
  const updated = getString('updated')
  if (updated !== null) {
    if (!isValidDate(updated)) {
      push('updated', 'frontmatter-date', `字段 updated 不是合法日期（YYYY-MM-DD）：${updated}`)
    } else {
      data.updated = updated
    }
  }

  if (fields.has('modules')) {
    const modules = getArray('modules')
    if (modules !== null) {
      const seen = new Set()
      for (const mod of modules) {
        if (!HELP_PUBLISHED_MODULES.includes(mod)) {
          push('modules', 'frontmatter-module', `字段 modules 含未发布模块 ${mod}`)
        }
        if (seen.has(mod)) {
          push('modules', 'frontmatter-array', `字段 modules 含重复项 ${mod}`)
        }
        seen.add(mod)
      }
      data.modules = [...seen]
    }
  } else {
    data.modules = []
  }

  if (fields.has('relatedErrorCodes')) {
    const related = getArray('relatedErrorCodes')
    if (related !== null) {
      const seen = new Set()
      for (const code of related) {
        if (seen.has(code)) {
          push('relatedErrorCodes', 'frontmatter-array', `字段 relatedErrorCodes 含重复项 ${code}`)
        }
        seen.add(code)
      }
      data.relatedErrorCodes = [...seen]
    }
  } else {
    data.relatedErrorCodes = []
  }

  if (fields.has('source')) {
    const source = getString('source', { allowEmpty: true })
    if (source !== null) {
      data.source = source === '' ? null : source
    } else {
      data.source = null
    }
  } else {
    data.source = null
  }

  if (opts.expectedSlug !== undefined && data.slug !== undefined && data.slug !== opts.expectedSlug) {
    push('slug', 'frontmatter-slug', `字段 slug（${data.slug}）与文件相对路径（${opts.expectedSlug}）不一致`)
  }

  return { data, diagnostics }
}
