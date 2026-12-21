/**
 * file-manager Action 错误分流（PageSpec 第 1 节错误处理，逐条对应 api 3.4 FILE_001~020）。
 * FILE_005 不在本表——冲突决策 Modal（4.4.8）专属，调用方以 isConflictList 收窄后走重发流；
 * AUTH_001/002/003/008 已由 http 拦截器全局分流（返回 null 不重复提示）。
 * v1.4：FILE_018（历史版本不存在/已清理）与 FILE_019（配额不存在）warning 级，重拉由调用方
 * 按上下文执行（版本列表 / 配额列表）；FILE_020（该目录已存在配额）warning 级，路径字段内联。
 */
import type { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { FILE_ERROR_TEXT, firstFieldMessageOf, fsReason, scopeReason } from '@/types/file'

export interface FileActionErrorInfo {
  level: 'warning' | 'error'
  text: string
  /** true = 随后重拉当前列表（FILE_003 实况同步 / FILE_012 目标消失） */
  refreshAfter: boolean
}

/** FILE_* Action 错误 → 提示级别/文案/刷新语义；null = 非本模块码（拦截器已处理或调用方专有分支） */
export function fileActionError(e: ApiError): FileActionErrorInfo | null {
  if (e.code === 'FILE_005') return null // 冲突决策流（4.4.8）
  if (e.code === 'FILE_002') {
    const reason = scopeReason(e.data)
    return {
      level: 'error',
      text: reason !== null ? t('该路径不受管理（{reason}）', { reason }) : FILE_ERROR_TEXT['FILE_002'],
      refreshAfter: false
    }
  }
  if (e.code === 'FILE_013') {
    const reason = fsReason(e.data)
    return {
      level: 'error',
      text: reason !== null ? t('文件系统错误：{reason}', { reason }) : FILE_ERROR_TEXT['FILE_013'],
      refreshAfter: false
    }
  }
  if (e.code === 'FILE_017') {
    const reason = fsReason(e.data)
    return {
      level: 'warning',
      text: reason !== null && reason !== '' ? reason : FILE_ERROR_TEXT['FILE_017'],
      refreshAfter: false
    }
  }
  const warningCodes: ReadonlySet<string> = new Set([
    'FILE_003',
    'FILE_004',
    'FILE_006',
    'FILE_011',
    'FILE_012',
    'FILE_014',
    'FILE_018',
    'FILE_019',
    'FILE_020'
  ])
  const refreshCodes: ReadonlySet<string> = new Set(['FILE_003', 'FILE_012', 'FILE_014'])
  const text = FILE_ERROR_TEXT[e.code]
  if (text === undefined) return null
  const fieldText = e.code === 'FILE_001' ? firstFieldMessageOf(e.data) : null
  return {
    level: warningCodes.has(e.code) ? 'warning' : 'error',
    text: fieldText ?? text,
    refreshAfter: refreshCodes.has(e.code)
  }
}
