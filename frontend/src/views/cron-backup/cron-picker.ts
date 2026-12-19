/**
 * 计划任务「按时间选择」与五段 crontab 的互转。
 * 只覆盖每天 / 每小时 / 每周 / 每月 / 每隔 N 分钟这几种形状。
 * 生成表达式：pickerToExpr。从表达式还原选择器：exprToPicker，认不出返回 null。
 * 前端不翻译人话，人话只显示服务端 description。
 */

import { t } from '@/i18n'

export const EVERY_N_MINUTES = [1, 2, 3, 4, 5, 6, 10, 15, 20, 30] as const

export const WEEKDAY_OPTIONS: { label: string; value: number }[] = [
  {
    get label(): string {
      return t('周日')
    },
    value: 0
  },
  {
    get label(): string {
      return t('周一')
    },
    value: 1
  },
  {
    get label(): string {
      return t('周二')
    },
    value: 2
  },
  {
    get label(): string {
      return t('周三')
    },
    value: 3
  },
  {
    get label(): string {
      return t('周四')
    },
    value: 4
  },
  {
    get label(): string {
      return t('周五')
    },
    value: 5
  },
  {
    get label(): string {
      return t('周六')
    },
    value: 6
  }
]

export type CronPickMode = 'daily' | 'hourly' | 'weekly' | 'monthly' | 'everyN'

export interface CronPickerState {
  mode: CronPickMode
  /** 0-59；控件被清空时为 null */
  minute: number | null
  /** 0-23；控件被清空时为 null */
  hour: number | null
  /** 周日到周六，值 0-6 */
  weekdays: number[]
  /** 1-31；控件被清空时为 null */
  day: number | null
  /** 每隔 N 分钟，N 取 EVERY_N_MINUTES */
  everyN: number | null
}

/** 新建任务默认：每天 4 点 0 分 */
export function newJobPicker(): CronPickerState {
  return {
    mode: 'daily',
    minute: 0,
    hour: 4,
    weekdays: [],
    day: 1,
    everyN: 1
  }
}

/** 当前表达式还原不了时，控件先显示每天 0 点 0 分，且不回写 expr */
export function fallbackPicker(): CronPickerState {
  return {
    mode: 'daily',
    minute: 0,
    hour: 0,
    weekdays: [],
    day: 1,
    everyN: 1
  }
}

function inRange(n: number | null, min: number, max: number): n is number {
  return typeof n === 'number' && Number.isInteger(n) && n >= min && n <= max
}

function isEveryN(n: number | null): n is number {
  return typeof n === 'number' && (EVERY_N_MINUTES as readonly number[]).includes(n)
}

/** 纯整数词法：不要前导零，也不要步进、范围、列表 */
function plainInt(token: string, min: number, max: number): number | null {
  if (!/^(0|[1-9]\d*)$/.test(token)) return null
  const n = Number(token)
  if (!Number.isInteger(n) || n < min || n > max) return null
  return n
}

function normalizeWeekdays(days: readonly number[]): number[] | null {
  if (days.length === 0) return null
  const sorted = [...days].sort((a, b) => a - b)
  for (let i = 0; i < sorted.length; i += 1) {
    const day = sorted[i]
    if (day === undefined || !Number.isInteger(day) || day < 0 || day > 6) return null
    if (i > 0 && day === sorted[i - 1]) return null
  }
  return sorted
}

function parseWeekdays(token: string): number[] | null {
  if (token.includes('-') || token.includes('/') || token.includes('*')) return null
  const bits = token.split(',')
  const days: number[] = []
  for (const bit of bits) {
    const day = plainInt(bit, 0, 6)
    if (day === null) return null
    days.push(day)
  }
  return normalizeWeekdays(days)
}

function parseEveryN(token: string): number | null {
  const matched = /^\*\/(\d+)$/.exec(token)
  if (matched === null) return null
  const digits = matched[1]
  if (digits === undefined || !/^(0|[1-9]\d*)$/.test(digits)) return null
  const n = Number(digits)
  if (!isEveryN(n)) return null
  return n
}

/**
 * 生成表达式。
 * 每天 `分 时 * * *`，每小时 `分 * * * *`，每周 `分 时 * * 周`（星期升序逗号连接），
 * 每月 `分 时 日 * *`，每隔 1 分钟为全星号，其余间隔写成步进分钟。
 * 每周没选星期时返回 null，避免写出空的周段。
 */
export function pickerToExpr(state: CronPickerState): string | null {
  switch (state.mode) {
    case 'daily': {
      if (!inRange(state.minute, 0, 59) || !inRange(state.hour, 0, 23)) return null
      return `${state.minute} ${state.hour} * * *`
    }
    case 'hourly': {
      if (!inRange(state.minute, 0, 59)) return null
      return `${state.minute} * * * *`
    }
    case 'weekly': {
      if (!inRange(state.minute, 0, 59) || !inRange(state.hour, 0, 23)) return null
      const days = normalizeWeekdays(state.weekdays)
      if (days === null) return null
      return `${state.minute} ${state.hour} * * ${days.join(',')}`
    }
    case 'monthly': {
      if (!inRange(state.minute, 0, 59) || !inRange(state.hour, 0, 23)) return null
      if (!inRange(state.day, 1, 31)) return null
      return `${state.minute} ${state.hour} ${state.day} * *`
    }
    case 'everyN': {
      if (!isEveryN(state.everyN)) return null
      if (state.everyN === 1) return '* * * * *'
      return `*/${state.everyN} * * * *`
    }
    default:
      return null
  }
}

/**
 * 从表达式还原选择器。能认的形状：
 * `M H * * *`、`M * * * *`、`M H * * d,d`（含单个星期）、`M H D * *`、
 * 全星号，以及步进分钟（N 在允许列表里，含 1）。
 * 多个小时、步进小时、六段、宏，以及其余形状，返回 null。
 * 未用到的控件留在每天 0 点 0 分那组默认值上，方便接着改重复方式。
 */
export function exprToPicker(expr: string): CronPickerState | null {
  const parts = expr.trim().split(/\s+/)
  if (parts.length !== 5) return null
  const minute = parts[0]
  const hour = parts[1]
  const dom = parts[2]
  const month = parts[3]
  const dow = parts[4]
  if (
    minute === undefined ||
    hour === undefined ||
    dom === undefined ||
    month === undefined ||
    dow === undefined
  ) {
    return null
  }
  if (month !== '*') return null

  const base = fallbackPicker()
  if (minute === '*' && hour === '*' && dom === '*' && dow === '*') {
    return { ...base, mode: 'everyN', everyN: 1 }
  }

  const step = parseEveryN(minute)
  if (step !== null && hour === '*' && dom === '*' && dow === '*') {
    return { ...base, mode: 'everyN', everyN: step }
  }

  const m = plainInt(minute, 0, 59)
  const h = plainInt(hour, 0, 23)
  if (m !== null && hour === '*' && dom === '*' && dow === '*') {
    return { ...base, mode: 'hourly', minute: m }
  }
  if (m !== null && h !== null && dom === '*' && dow === '*') {
    return { ...base, mode: 'daily', minute: m, hour: h }
  }

  const day = plainInt(dom, 1, 31)
  if (m !== null && h !== null && day !== null && dow === '*') {
    return { ...base, mode: 'monthly', minute: m, hour: h, day }
  }
  if (m !== null && h !== null && dom === '*' && dow !== '*') {
    const weekdays = parseWeekdays(dow)
    if (weekdays === null) return null
    return { ...base, mode: 'weekly', minute: m, hour: h, weekdays }
  }
  return null
}
