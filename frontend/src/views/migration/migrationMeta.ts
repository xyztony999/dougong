/**
 * migration 视图辅助（PageSpec migration 第 4 节）：下拉选项（含「全部…」）与空值呈现。
 * 选项 label 以 getter 延迟取字典 label（响应语言切换）；「全部」值为空串（拼 query 时省略）。
 */
import type { SelectOption } from 'naive-ui'
import { t } from '@/i18n'
import {
  MIGRATION_ITEM_CATEGORY,
  MIGRATION_ITEM_FEASIBILITY,
  MIGRATION_TASK_ACTION,
  MIGRATION_TASK_STATUS
} from '@/types/enums'

/** 字典 → SelectOption（可选「全部…」空值项；label 经 getter 随语言切换） */
function dictOptions<K extends string>(
  map: Record<K, { label: string }>,
  allLabel?: string
): SelectOption[] {
  const options: SelectOption[] = []
  if (allLabel !== undefined) {
    options.push({
      get label() {
        return t(allLabel)
      },
      value: ''
    })
  }
  for (const key of Object.keys(map) as K[]) {
    options.push({
      get label() {
        return map[key].label
      },
      value: key
    })
  }
  return options
}

/** 迁移预览筛选：类别（含「全部类别」） */
export const categoryOptions: SelectOption[] = dictOptions(MIGRATION_ITEM_CATEGORY, '全部类别')

/** 迁移预览筛选：判定（含「全部判定」） */
export const feasibilityOptions: SelectOption[] = dictOptions(MIGRATION_ITEM_FEASIBILITY, '全部判定')

/** 迁移预览筛选：处理状态（全部 / 未处理=false / 已处理=true） */
export const processedOptions: SelectOption[] = [
  {
    get label() {
      return t('全部')
    },
    value: ''
  },
  {
    get label() {
      return t('未处理')
    },
    value: 'false'
  },
  {
    get label() {
      return t('已处理')
    },
    value: 'true'
  }
]

/** 任务台账筛选：动作（含「全部动作」） */
export const taskActionOptions: SelectOption[] = dictOptions(MIGRATION_TASK_ACTION, '全部动作')

/** 任务台账筛选：状态（含「全部状态」） */
export const taskStatusOptions: SelectOption[] = dictOptions(MIGRATION_TASK_STATUS, '全部状态')

/** processed 下拉值 → query 布尔（'' = 全部 → undefined，不拼 query） */
export function processedFromFilter(value: string): boolean | undefined {
  if (value === 'true') return true
  if (value === 'false') return false
  return undefined
}

/** 空串/null 统一呈现「—」（PageSpec 第 3 节度量与格式化） */
export function textOrDash(value: string | null | undefined): string {
  if (value === null || value === undefined || value === '') return '—'
  return value
}
