/**
 * 文档正文 DOM 后处理（PageSpec admin 4.2.2 / D4-6 / D4-14）：渲染完成后对 `.help-doc-body`
 * 注入代码块工具栏（language-xxx 语言标签 + 复制按钮）、表格横向滚动容器，并对站内文档链接
 * 补应用基址 / 委托 SPA 路由；**不改写 doc.html 字符串**。卸载时 dispose 移除监听与定时器。
 */
import { appBasePath, withBase } from '@/utils/base'
import { HELP_DOCS_PATH_PREFIX } from './helpUtils'

export interface ParsedDocHref {
  /** 是否为面板站内文档链接（/help/docs/...） */
  internal: boolean
  /** 站内路由路径（剥离应用基址；如 /help/docs/modules/account-auth） */
  path: string
  /** hash 段（含 #；无则空串） */
  hash: string
}

/**
 * 解析文档正文链接：站内文档链接以 `/help/docs/` 开头（构建期 `--target frontend` 改写前缀，
 * D4-2；可带应用基址前缀）。`#` 开头 / 非 `/` 开头 / 外链均非站内。
 */
export function parseDocHref(href: string, base: string = appBasePath()): ParsedDocHref {
  if (href === '' || href.startsWith('#')) return { internal: false, path: href, hash: '' }
  const hashIdx = href.indexOf('#')
  const rawPath = hashIdx >= 0 ? href.slice(0, hashIdx) : href
  const hash = hashIdx >= 0 ? href.slice(hashIdx) : ''
  if (!rawPath.startsWith('/')) {
    return { internal: false, path: href, hash: '' }
  }
  let path = rawPath
  if (base !== '/' && base !== '' && path.startsWith(base)) {
    path = '/' + path.slice(base.length)
  }
  if (path.startsWith(HELP_DOCS_PATH_PREFIX)) return { internal: true, path, hash }
  return { internal: false, path: href, hash: '' }
}

export interface DocEnhanceOptions {
  /** 站内文档链接左键点击：path=/help/docs/<slug>，hash=#h-n（可能为空） */
  onInternalLink: (path: string, hash: string) => void
  /** 剪贴板写入（返回是否成功） */
  copy: (text: string) => Promise<boolean>
  /** 以下文案回调在点击时取当前语言 */
  copyLabel: () => string
  copiedLabel: () => string
  copyFailedLabel: () => string
  /** 复制失败时选中元素文本 */
  selectText: (el: Element) => void
  /** 复制成功回显时长（ms） */
  feedbackMs?: number
  /** 站内链接 href 补应用基址（原生打开 / 新标签）；缺省 withBase */
  linkBase?: (path: string) => string
}

const DEFAULT_FEEDBACK_MS = 1500

/**
 * 增强文档正文容器；返回 dispose（清定时器 + 移除事件监听）。
 * 幂等：已包裹的代码块 / 表格不重复包裹；每次调用返回独立 dispose。
 */
export function enhanceDocBody(container: HTMLElement, options: DocEnhanceOptions): () => void {
  if (typeof document === 'undefined' || typeof window === 'undefined') return () => undefined
  const timers = new Set<number>()
  const cleanups: Array<() => void> = []
  const feedbackMs = options.feedbackMs ?? DEFAULT_FEEDBACK_MS
  const linkBase = options.linkBase ?? ((path: string) => withBase(path))

  // 0) 先还原上一次增强（语言切换 / 同 html 重渲染时重建工具栏标签与监听，复制按钮文案跟随当前语言）
  for (const wrap of Array.from(container.querySelectorAll('.help-code-block'))) {
    const pre = wrap.querySelector('pre')
    if (pre !== null) wrap.parentNode?.insertBefore(pre, wrap)
    wrap.remove()
  }
  for (const wrap of Array.from(container.querySelectorAll('.help-table-scroll'))) {
    const table = wrap.querySelector('table')
    if (table !== null) wrap.parentNode?.insertBefore(table, wrap)
    wrap.remove()
  }

  // 1) 代码块工具栏：语言标签（code 的 language-xxx 类）+ 复制按钮（不改写 pre.textContent）
  const pres = Array.from(container.querySelectorAll('pre'))
  for (const pre of pres) {
    if (pre.parentElement?.classList.contains('help-code-block') === true) continue
    const parent = pre.parentNode
    if (parent === null) continue
    const wrap = document.createElement('div')
    wrap.className = 'help-code-block'
    const toolbar = document.createElement('div')
    toolbar.className = 'help-code-toolbar'
    const code = pre.querySelector('code')
    const langMatch = /(?:^|\s)language-([A-Za-z0-9_+-]+)/.exec(code?.className ?? '')
    if (langMatch !== null) {
      const lang = document.createElement('span')
      lang.className = 'help-code-lang'
      lang.textContent = langMatch[1]
      toolbar.appendChild(lang)
    }
    const status = document.createElement('span')
    status.className = 'help-code-status'
    status.setAttribute('role', 'status')
    status.setAttribute('aria-live', 'polite')
    const button = document.createElement('button')
    button.type = 'button'
    button.className = 'help-copy-btn'
    button.textContent = options.copyLabel()
    button.setAttribute('aria-label', options.copyLabel())
    const onClick = (): void => {
      void (async () => {
        const ok = await options.copy(pre.textContent ?? '')
        if (ok) {
          button.textContent = options.copiedLabel()
          status.textContent = ''
          const timer = window.setTimeout(() => {
            timers.delete(timer)
            button.textContent = options.copyLabel()
          }, feedbackMs)
          timers.add(timer)
        } else {
          options.selectText(pre)
          status.textContent = options.copyFailedLabel()
        }
      })()
    }
    button.addEventListener('click', onClick)
    cleanups.push(() => button.removeEventListener('click', onClick))
    toolbar.appendChild(status)
    toolbar.appendChild(button)
    parent.insertBefore(wrap, pre)
    wrap.appendChild(toolbar)
    wrap.appendChild(pre)
  }

  // 2) 表格外包横向滚动容器
  const tables = Array.from(container.querySelectorAll('table'))
  for (const table of tables) {
    if (table.parentElement?.classList.contains('help-table-scroll') === true) continue
    const parent = table.parentNode
    if (parent === null) continue
    const wrap = document.createElement('div')
    wrap.className = 'help-table-scroll'
    parent.insertBefore(wrap, table)
    wrap.appendChild(table)
  }

  // 3) 站内文档链接：href 补应用基址（原生新标签可用）+ 容器委托拦截走 SPA 路由
  const anchors = Array.from(container.querySelectorAll('a'))
  for (const anchor of anchors) {
    const href = anchor.getAttribute('href')
    if (href === null) continue
    const parsed = parseDocHref(href)
    if (parsed.internal) anchor.setAttribute('href', linkBase(parsed.path) + parsed.hash)
  }
  const onContainerClick = (event: MouseEvent): void => {
    const target = event.target
    if (!(target instanceof Element)) return
    const anchor = target.closest('a')
    if (anchor === null || !container.contains(anchor)) return
    const href = anchor.getAttribute('href')
    if (href === null) return
    const parsed = parseDocHref(href)
    if (!parsed.internal) return
    const plainClick =
      event.button === 0 && !event.ctrlKey && !event.metaKey && !event.shiftKey && !event.altKey
    if (!plainClick) return
    event.preventDefault()
    options.onInternalLink(parsed.path, parsed.hash)
  }
  container.addEventListener('click', onContainerClick)
  cleanups.push(() => container.removeEventListener('click', onContainerClick))

  return () => {
    for (const timer of timers) window.clearTimeout(timer)
    timers.clear()
    for (const cleanup of cleanups) cleanup()
  }
}
