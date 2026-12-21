/**
 * 配置历史回看纯函数（PageSpec env-mgmt v1.10 4.2.6a；api v1.12 D-40）：
 * 来源标签、行级对比（仅前端对比，不另调接口）、大小显示。
 */
import { t } from '@/i18n'
import type { EnvConfigHistoryItem } from '@/types/env'

/** 快照来源显示名：config_file=配置文件保存 / settings=常用设置保存 */
export function historySourceLabel(source: EnvConfigHistoryItem['source']): string {
  return source === 'settings' ? t('常用设置保存') : t('配置文件保存')
}

/** 行级差异条目：same=未变 / add=当前新增（历史中没有）/ del=历史版本独有（当前已删除） */
export interface DiffLine {
  kind: 'same' | 'add' | 'del'
  text: string
  oldNo: number | null
  newNo: number | null
}

function splitLines(text: string): string[] {
  if (text === '') return []
  const normalized = text.replace(/\r\n/g, '\n')
  const lines = normalized.split('\n')
  // 文件末尾的换行不单独成行（两侧同口径，避免误报差异）
  if (lines.length > 0 && lines[lines.length - 1] === '') lines.pop()
  return lines
}

/**
 * 行级对比：history=历史版本内容，current=当前文件内容。
 * 使用 LCS 求同序行；为防超大文件占内存，行数积超过上限时退化为「公共前缀/后缀 + 中间整段增删」。
 * 输出的 each line 带 kind（same/add/del）与两侧行号。
 */
export function diffLines(history: string, current: string): DiffLine[] {
  const a = splitLines(history)
  const b = splitLines(current)
  const maxCells = 4_000_000

  if (a.length * b.length > maxCells) {
    let prefix = 0
    while (prefix < a.length && prefix < b.length && a[prefix] === b[prefix]) prefix += 1
    let suffix = 0
    while (
      suffix < a.length - prefix &&
      suffix < b.length - prefix &&
      a[a.length - 1 - suffix] === b[b.length - 1 - suffix]
    ) {
      suffix += 1
    }
    const out: DiffLine[] = []
    for (let i = 0; i < prefix; i += 1) {
      out.push({ kind: 'same', text: a[i], oldNo: i + 1, newNo: i + 1 })
    }
    const aEnd = a.length - suffix
    const bEnd = b.length - suffix
    for (let i = prefix; i < aEnd; i += 1) {
      out.push({ kind: 'del', text: a[i], oldNo: i + 1, newNo: null })
    }
    for (let j = prefix; j < bEnd; j += 1) {
      out.push({ kind: 'add', text: b[j], oldNo: null, newNo: j + 1 })
    }
    for (let k = 0; k < suffix; k += 1) {
      const i = aEnd + k
      const j = bEnd + k
      out.push({ kind: 'same', text: a[i], oldNo: i + 1, newNo: j + 1 })
    }
    return out
  }

  const n = a.length
  const m = b.length
  const width = m + 1
  const dp = new Uint32Array((n + 1) * width)
  for (let i = n - 1; i >= 0; i -= 1) {
    for (let j = m - 1; j >= 0; j -= 1) {
      dp[i * width + j] =
        a[i] === b[j]
          ? dp[(i + 1) * width + (j + 1)] + 1
          : Math.max(dp[(i + 1) * width + j], dp[i * width + (j + 1)])
    }
  }
  const out: DiffLine[] = []
  let i = 0
  let j = 0
  while (i < n && j < m) {
    if (a[i] === b[j]) {
      out.push({ kind: 'same', text: a[i], oldNo: i + 1, newNo: j + 1 })
      i += 1
      j += 1
    } else if (dp[(i + 1) * width + j] >= dp[i * width + (j + 1)]) {
      out.push({ kind: 'del', text: a[i], oldNo: i + 1, newNo: null })
      i += 1
    } else {
      out.push({ kind: 'add', text: b[j], oldNo: null, newNo: j + 1 })
      j += 1
    }
  }
  while (i < n) {
    out.push({ kind: 'del', text: a[i], oldNo: i + 1, newNo: null })
    i += 1
  }
  while (j < m) {
    out.push({ kind: 'add', text: b[j], oldNo: null, newNo: j + 1 })
    j += 1
  }
  return out
}

/** 对比统计：新增行数 / 删除行数（用于图例或摘要，不虚构差异） */
export function diffSummary(lines: readonly DiffLine[]): { added: number; removed: number } {
  let added = 0
  let removed = 0
  for (const line of lines) {
    if (line.kind === 'add') added += 1
    else if (line.kind === 'del') removed += 1
  }
  return { added, removed }
}
