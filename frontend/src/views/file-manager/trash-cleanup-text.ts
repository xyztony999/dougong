/** 回收站自动清理文案（v0.8）。默认关，保留天数 1–90。 */
import { t } from '@/i18n'

export const TRASH_CLEANUP_MIN_DAYS = 1
export const TRASH_CLEANUP_MAX_DAYS = 90

export function trashCleanupSummary(enabled: boolean, retainDays: number): string {
  if (!enabled) {
    return t('自动清理已关闭。开启后，只删除回收站里超过保留天数的条目。')
  }
  return t('自动清理已开启，保留 {days} 天。超过 {days} 天的条目会被删除。', { days: retainDays })
}

/** 天数不合法时返回提示；合法返回 null。 */
export function trashCleanupDaysError(days: number | null): string | null {
  if (days === null || !Number.isInteger(days) || days < TRASH_CLEANUP_MIN_DAYS || days > TRASH_CLEANUP_MAX_DAYS) {
    return t('保留天数须在 1 到 90 之间')
  }
  return null
}
