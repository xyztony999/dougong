/**
 * 受控 Markdown → 安全 HTML 转换（api-help.md §3.4 / §3.6.2 / §4.1）。
 *
 * 仅支持受控子集：ATX 标题 h2~h4（id="h-<n>" + headings[]）、段落、无序/有序列表、
 * 围栏代码块（```lang）、行内代码、加粗/斜体、链接、表格、引用块、分隔线。
 * 原始 HTML、图片语法、HTML 实体注入、危险协议、非法标题级别、未闭合代码块
 * 一律转义显示并记录合规失败；代码 / 行内文本一律 HTML 转义。
 * 链接：相对链接按当前 slug 解析为目标 slug 并校验存在 + 改写为当前 target/语言路由；
 * 外链仅白名单并输出 target="_blank" rel="noopener noreferrer"。
 */
import { isAllowedExternalUrl } from './constants.mjs'

const CJK_RE = /[\u3400-\u9fff]/

export function escapeHtml(text) {
  return String(text)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

function escapeAttr(text) {
  return escapeHtml(text)
}

function stripInlineMarkdown(text) {
  let out = String(text)
  out = out.replace(/!\[([^\]]*)\]\([^)]*\)/g, '$1')
  out = out.replace(/\[([^\]]*)\]\([^)]*\)/g, '$1')
  out = out.replace(/`+([^`]*)`+/g, '$1')
  out = out.replace(/\*\*([^*]+)\*\*/g, '$1')
  out = out.replace(/\*([^*]+)\*/g, '$1')
  out = out.replace(/<\/?[A-Za-z][^>]*>/g, '')
  return out.trim()
}

function normalizeSlugPath(rawPath) {
  const parts = []
  for (const seg of rawPath.replace(/\\/g, '/').split('/')) {
    if (seg === '' || seg === '.') continue
    if (seg === '..') {
      if (parts.length > 0) parts.pop()
      else return null
    } else {
      parts.push(seg)
    }
  }
  return parts.join('/')
}

function resolveRelativeSlug(currentSlug, rawPath) {
  const stripped = rawPath.replace(/\.md$/i, '')
  if (stripped.startsWith('/')) return normalizeSlugPath(stripped.slice(1))
  const currentDir = currentSlug.includes('/') ? currentSlug.slice(0, currentSlug.lastIndexOf('/')) : ''
  const joined = currentDir === '' ? stripped : `${currentDir}/${stripped}`
  return normalizeSlugPath(joined)
}

function routeForSlug(slug, lang, target) {
  if (target === 'frontend') return `/help/docs/${slug}`
  return lang === 'en-US' ? `/en/docs/${slug}` : `/docs/${slug}`
}

function handleLink(text, rawTarget, ctx, depth) {
  const target = rawTarget.trim()
  if (target === '') {
    ctx.diagnostics.push({
      file: ctx.file,
      line: 1,
      rule: 'markdown-link-empty',
      message: '链接目标为空'
    })
    return escapeHtml(text)
  }
  const renderedText = renderInline(text, ctx, depth + 1)
  if (/^(?:javascript|data|vbscript|file|blob):/i.test(target)) {
    ctx.diagnostics.push({
      file: ctx.file,
      line: 1,
      rule: 'markdown-link-protocol',
      message: `链接使用了危险协议：${target}`
    })
    return escapeHtml(text)
  }
  if (target.startsWith('#')) {
    return `<a href="${escapeAttr(target)}">${renderedText}</a>`
  }
  if (target.startsWith('//')) {
    if (ctx.linkMode === 'release') return escapeHtml(text)
    ctx.diagnostics.push({
      file: ctx.file,
      line: 1,
      rule: 'external-link',
      message: `外部链接不在白名单（仅允许 https 白名单主机）：${target}`
    })
    return escapeHtml(text)
  }
  if (/^[A-Za-z][A-Za-z0-9+.-]*:/.test(target)) {
    const isHttps = /^https:\/\//i.test(target)
    if (!isHttps) {
      if (ctx.linkMode === 'release') return escapeHtml(text)
      ctx.diagnostics.push({
        file: ctx.file,
        line: 1,
        rule: 'external-link',
        message: `外部链接仅允许 https 白名单：${target}`
      })
      return escapeHtml(text)
    }
    if (!isAllowedExternalUrl(target)) {
      if (ctx.linkMode === 'release') return escapeHtml(text)
      ctx.diagnostics.push({
        file: ctx.file,
        line: 1,
        rule: 'external-link',
        message: `外部链接不在白名单：${target}`
      })
      return escapeHtml(text)
    }
    return `<a href="${escapeAttr(target)}" target="_blank" rel="noopener noreferrer">${renderedText}</a>`
  }
  const hashIdx = target.indexOf('#')
  const rawPath = hashIdx >= 0 ? target.slice(0, hashIdx) : target
  const frag = hashIdx >= 0 ? target.slice(hashIdx + 1) : ''
  if (rawPath === '') {
    return `<a href="${escapeAttr(target)}">${renderedText}</a>`
  }
  const resolved = resolveRelativeSlug(ctx.slug, rawPath)
  if (resolved === null || resolved === '' || !ctx.docsSet.has(resolved)) {
    if (ctx.linkMode !== 'release') {
      ctx.diagnostics.push({
        file: ctx.file,
        line: 1,
        rule: 'link-missing',
        message: `相对链接目标文档不存在：${target}`
      })
    }
    return escapeHtml(text)
  }
  const route = routeForSlug(resolved, ctx.lang, ctx.target)
  const href = frag === '' ? route : `${route}#${frag}`
  return `<a href="${escapeAttr(href)}">${renderedText}</a>`
}

function renderInline(input, ctx, depth) {
  if (depth > 4) return escapeHtml(input)
  const segments = []
  let textBuf = ''
  const flushText = () => {
    if (textBuf !== '') {
      segments.push({ type: 'text', value: textBuf })
      textBuf = ''
    }
  }
  const pushToken = (html) => {
    flushText()
    segments.push({ type: 'token', html })
  }

  let i = 0
  while (i < input.length) {
    const ch = input[i]
    if (ch === '`') {
      let run = 0
      while (input[i + run] === '`') run++
      const runStr = '`'.repeat(run)
      const close = input.indexOf(runStr, i + run)
      if (close >= 0) {
        const code = input.slice(i + run, close)
        pushToken(`<code>${escapeHtml(code)}</code>`)
        i = close + run
        continue
      }
    }
    if (ch === '!' && input[i + 1] === '[') {
      const img = input.slice(i).match(/^!\[([^\]]*)\]\(([^)]*)\)/)
      if (img) {
        ctx.diagnostics.push({
          file: ctx.file,
          line: 1,
          rule: 'markdown-image',
          message: `文档不支持图片语法：${img[0].slice(0, 60)}`
        })
        pushToken(escapeHtml(img[0]))
        i += img[0].length
        continue
      }
    }
    if (ch === '[') {
      const link = input.slice(i).match(/^\[([^\]]*)\]\(([^)]*)\)/)
      if (link) {
        pushToken(handleLink(link[1], link[2], ctx, depth))
        i += link[0].length
        continue
      }
    }
    if (ch === '<') {
      const rest = input.slice(i)
      const html = rest.match(/^(?:<!--[\s\S]*?-->|<\/?[A-Za-z][^>]*>|<![A-Za-z][^>]*>|<\?[\s\S]*?\?>)/)
      if (html) {
        ctx.diagnostics.push({
          file: ctx.file,
          line: 1,
          rule: 'raw-html',
          message: `文档含原始 HTML：${html[0].slice(0, 60)}`
        })
        pushToken(escapeHtml(html[0]))
        i += html[0].length
        continue
      }
    }
    textBuf += ch
    i++
  }
  flushText()

  const entityRe = /&(?:#[0-9]+|#x[0-9a-fA-F]+|[A-Za-z][A-Za-z0-9]+);/
  let out = ''
  for (const seg of segments) {
    if (seg.type === 'token') {
      out += seg.html
      continue
    }
    const raw = seg.value
    if (entityRe.test(raw)) {
      ctx.diagnostics.push({
        file: ctx.file,
        line: 1,
        rule: 'html-entity',
        message: `文档含 HTML 实体注入写法：${raw.match(entityRe)[0]}`
      })
    }
    let escaped = escapeHtml(raw)
    escaped = escaped.replace(/\*\*([^*\n]+)\*\*/g, '<strong>$1</strong>')
    escaped = escaped.replace(/\*([^*\n]+)\*/g, '<em>$1</em>')
    out += escaped
  }
  return out
}

function isTableSeparator(line) {
  const trimmed = line.trim()
  if (!trimmed.includes('-')) return false
  if (!trimmed.includes('|')) return false
  let inner = trimmed
  if (inner.startsWith('|')) inner = inner.slice(1)
  if (inner.endsWith('|')) inner = inner.slice(0, -1)
  const cells = inner.split('|')
  if (cells.length === 0) return false
  return cells.every((cell) => /^\s*:?-{3,}:?\s*$/.test(cell))
}

function splitTableRow(line) {
  let trimmed = line.trim()
  if (trimmed.startsWith('|')) trimmed = trimmed.slice(1)
  if (trimmed.endsWith('|')) trimmed = trimmed.slice(0, -1)
  return trimmed.split('|').map((cell) => cell.trim())
}

function isBlockStart(line) {
  if (/^\s*$/.test(line)) return true
  if (/^```/.test(line)) return true
  if (/^#{1,6}\s/.test(line)) return true
  if (/^\s{0,3}>\s?/.test(line)) return true
  if (/^\s{0,3}(?:-{3,}|\*{3,}|_{3,})\s*$/.test(line)) return true
  if (/^\s*(?:[-*+]|\d+\.)\s+/.test(line)) return true
  return false
}

function parseList(lines, start, ctx) {
  const first = lines[start].match(/^(\s*)([-*+]|\d+\.)\s+(.*)$/)
  const baseIndent = first[1].length
  const ordered = /\d+\./.test(first[2])
  const items = []
  let i = start
  while (i < lines.length) {
    const line = lines[i]
    const m = line.match(/^(\s*)([-*+]|\d+\.)\s+(.*)$/)
    if (!m) break
    const indent = m[1].length
    const isOrdered = /\d+\./.test(m[2])
    if (indent < baseIndent) break
    if (indent === baseIndent && isOrdered !== ordered) break
    if (indent === baseIndent) {
      items.push({ text: m[3], nestedLines: [] })
      i++
      while (i < lines.length) {
        const sub = lines[i]
        if (sub.trim() === '') break
        const subList = sub.match(/^(\s*)([-*+]|\d+\.)\s+(.*)$/)
        if (subList) {
          if (subList[1].length > baseIndent) {
            items[items.length - 1].nestedLines.push(sub)
            i++
            continue
          }
          break
        }
        if (/^\s+/.test(sub)) {
          items[items.length - 1].text += ' ' + sub.trim()
          i++
          continue
        }
        break
      }
      continue
    }
    if (items.length > 0) {
      items[items.length - 1].text += ' ' + m[3]
      i++
      continue
    }
    break
  }
  let html = ordered ? '<ol>' : '<ul>'
  for (const item of items) {
    let inner = renderInline(item.text, ctx, 0)
    if (item.nestedLines.length > 0) {
      inner += renderBlocks(item.nestedLines, ctx, false)
    }
    html += `<li>${inner}</li>`
  }
  html += ordered ? '</ol>' : '</ul>'
  return { html, next: i }
}

function renderBlocks(lines, ctx, inQuote) {
  let html = ''
  let i = 0
  while (i < lines.length) {
    const line = lines[i]
    if (/^\s*$/.test(line)) {
      i++
      continue
    }
    const fence = line.match(/^```([^\s`]*)\s*$/)
    if (fence) {
      const lang = fence[1].trim()
      const body = []
      let closed = false
      let j = i + 1
      for (; j < lines.length; j++) {
        if (/^```\s*$/.test(lines[j])) {
          closed = true
          break
        }
        body.push(lines[j])
      }
      if (!closed) {
        ctx.diagnostics.push({ file: ctx.file, line: 1, rule: 'code-fence-unclosed', message: '围栏代码块未闭合' })
      }
      const safeLang = /^[A-Za-z0-9_+-]{1,24}$/.test(lang) ? ` class="language-${escapeAttr(lang)}"` : ''
      html += `<pre><code${safeLang}>${escapeHtml(body.join('\n'))}</code></pre>`
      i = closed ? j + 1 : j
      continue
    }
    const heading = line.match(/^(#{1,6})\s+(.+?)\s*#*\s*$/)
    if (heading) {
      const level = heading[1].length
      const rawText = heading[2].trim()
      if (level < 2 || level > 4) {
        if (inQuote) {
          html += `<p>${renderInline(rawText, ctx, 0)}</p>`
        } else if (ctx.linkMode === 'release' && level === 1) {
          html += `<p>${renderInline(rawText, ctx, 0)}</p>`
        } else {
          ctx.diagnostics.push({
            file: ctx.file,
            line: 1,
            rule: 'markdown-heading-level',
            message: `标题级别 h${level} 不在允许范围 h2~h4`
          })
          html += `<p>${renderInline(rawText, ctx, 0)}</p>`
        }
      } else if (inQuote) {
        html += `<p>${renderInline(rawText, ctx, 0)}</p>`
      } else {
        ctx.headingCount += 1
        const id = `h-${ctx.headingCount}`
        const text = stripInlineMarkdown(rawText)
        ctx.headings.push({ id, level, text })
        html += `<h${level} id="${id}">${renderInline(rawText, ctx, 0)}</h${level}>`
      }
      i++
      continue
    }
    if (/^\s{0,3}(?:-{3,}|\*{3,}|_{3,})\s*$/.test(line)) {
      html += '<hr>'
      i++
      continue
    }
    if (/^\s{0,3}>\s?/.test(line)) {
      const quoteLines = []
      let j = i
      while (j < lines.length && /^\s{0,3}>\s?/.test(lines[j])) {
        quoteLines.push(lines[j].replace(/^\s{0,3}>\s?/, ''))
        j++
      }
      html += `<blockquote>${renderBlocks(quoteLines, ctx, true)}</blockquote>`
      i = j
      continue
    }
    if (line.includes('|') && i + 1 < lines.length && isTableSeparator(lines[i + 1])) {
      const headerCells = splitTableRow(line)
      const rows = []
      let j = i + 2
      while (j < lines.length && lines[j].trim() !== '' && lines[j].includes('|')) {
        if (isTableSeparator(lines[j])) {
          j++
          continue
        }
        rows.push(splitTableRow(lines[j]))
        j++
      }
      const cols = headerCells.length
      let table = '<table><thead><tr>'
      for (let c = 0; c < cols; c++) {
        table += `<th>${renderInline(headerCells[c] ?? '', ctx, 0)}</th>`
      }
      table += '</tr></thead><tbody>'
      for (const row of rows) {
        table += '<tr>'
        for (let c = 0; c < cols; c++) {
          table += `<td>${renderInline(row[c] ?? '', ctx, 0)}</td>`
        }
        table += '</tr>'
      }
      table += '</tbody></table>'
      html += table
      i = j
      continue
    }
    const listStart = line.match(/^(\s*)([-*+]|\d+\.)\s+(.*)$/)
    if (listStart) {
      const parsed = parseList(lines, i, ctx)
      html += parsed.html
      i = parsed.next
      continue
    }
    const paraLines = []
    let j = i
    while (j < lines.length && lines[j].trim() !== '' && !isBlockStart(lines[j])) {
      if (lines[j].includes('|') && j + 1 < lines.length && isTableSeparator(lines[j + 1])) break
      paraLines.push(lines[j].trim())
      j++
    }
    if (paraLines.length === 0) {
      paraLines.push(lines[j].trim())
      j++
    }
    html += `<p>${renderInline(paraLines.join(' '), ctx, 0)}</p>`
    i = j
  }
  return html
}

/**
 * 渲染受控 Markdown。
 * @param {string} source Markdown 正文（不含 frontmatter）
 * @param {{file?:string, slug?:string, lang?:string, target?:'frontend'|'site', docsSet?:Set<string>, linkMode?:'doc'|'release'}} opts
 */
export function renderMarkdown(source, opts = {}) {
  const ctx = {
    file: opts.file ?? '<input>',
    slug: opts.slug ?? '',
    lang: opts.lang ?? 'zh-CN',
    target: opts.target ?? 'site',
    docsSet: opts.docsSet ?? new Set(),
    linkMode: opts.linkMode ?? 'doc',
    headings: [],
    headingCount: 0,
    diagnostics: []
  }
  const normalized = String(source).replace(/\r\n?/g, '\n')
  const html = renderBlocks(normalized.split('\n'), ctx, false)
  return { html, headings: ctx.headings, diagnostics: ctx.diagnostics }
}

/** 去掉 Markdown 标记的纯文本（搜索索引 text / 摘要用；含标题文本） */
export function markdownToPlainText(source) {
  const normalized = String(source).replace(/\r\n?/g, '\n')
  const lines = normalized.split('\n')
  const out = []
  let inFence = false
  for (const raw of lines) {
    if (/^```/.test(raw)) {
      inFence = !inFence
      continue
    }
    if (inFence) {
      out.push(raw.trim())
      continue
    }
    if (/^\s{0,3}(?:-{3,}|\*{3,}|_{3,})\s*$/.test(raw)) continue
    if (isTableSeparator(raw)) continue
    let line = raw
    line = line.replace(/^\s{0,3}>\s?/, '')
    line = line.replace(/^\s*#{1,6}\s+/, '')
    line = line.replace(/^\s*(?:[-*+]|\d+\.)\s+/, '')
    if (line.includes('|')) {
      line = line.replace(/^\s*\|/, '').replace(/\|\s*$/, '').split('|').join(' ')
    }
    line = stripInlineMarkdown(line)
    line = line.replace(/\s+/g, ' ').trim()
    if (line !== '') out.push(line)
  }
  return out.join(' ').replace(/\s+/g, ' ').trim()
}

/** 截断纯文本摘要（≤ max 字符；超出时保留 max-1 字符加省略号） */
export function truncateSummary(text, max = 200) {
  const chars = Array.from(text)
  if (chars.length <= max) return text
  if (max <= 0) return ''
  return chars.slice(0, max - 1).join('') + '…'
}

export function hasCjk(text) {
  return CJK_RE.test(text)
}
