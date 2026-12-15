import { describe, expect, it } from 'vitest'
import {
  EVERY_N_MINUTES,
  exprToPicker,
  fallbackPicker,
  newJobPicker,
  pickerToExpr
} from '../cron-picker'
import type { CronPickerState } from '../cron-picker'

function state(partial: Partial<CronPickerState>): CronPickerState {
  return { ...fallbackPicker(), ...partial }
}

describe('pickerToExpr（生成表达式）', () => {
  it('新建默认每天 4 点 0 分，还原失败时控件默认每天 0 点 0 分', () => {
    expect(newJobPicker()).toEqual({
      mode: 'daily',
      minute: 0,
      hour: 4,
      weekdays: [],
      day: 1,
      everyN: 1
    })
    expect(pickerToExpr(newJobPicker())).toBe('0 4 * * *')
    expect(fallbackPicker()).toEqual({
      mode: 'daily',
      minute: 0,
      hour: 0,
      weekdays: [],
      day: 1,
      everyN: 1
    })
    expect(pickerToExpr(fallbackPicker())).toBe('0 0 * * *')
  })

  it('每天、每小时、每月', () => {
    expect(pickerToExpr(state({ mode: 'daily', minute: 30, hour: 8 }))).toBe('30 8 * * *')
    expect(pickerToExpr(state({ mode: 'hourly', minute: 15 }))).toBe('15 * * * *')
    expect(pickerToExpr(state({ mode: 'hourly', minute: 0 }))).toBe('0 * * * *')
    expect(pickerToExpr(state({ mode: 'monthly', minute: 0, hour: 4, day: 15 }))).toBe('0 4 15 * *')
    expect(pickerToExpr(state({ mode: 'monthly', minute: 59, hour: 23, day: 1 }))).toBe('59 23 1 * *')
    expect(pickerToExpr(state({ mode: 'monthly', minute: 0, hour: 0, day: 31 }))).toBe('0 0 31 * *')
  })

  it('每周按数字升序用逗号连接，没选星期不写空周段', () => {
    const days = [3, 1]
    expect(pickerToExpr(state({ mode: 'weekly', minute: 0, hour: 4, weekdays: days }))).toBe(
      '0 4 * * 1,3'
    )
    expect(days).toEqual([3, 1])
    expect(pickerToExpr(state({ mode: 'weekly', minute: 5, hour: 6, weekdays: [0] }))).toBe(
      '5 6 * * 0'
    )
    expect(pickerToExpr(state({ mode: 'weekly', minute: 0, hour: 4, weekdays: [] }))).toBeNull()
    expect(pickerToExpr(state({ mode: 'weekly', minute: 0, hour: 4, weekdays: [1, 1] }))).toBeNull()
    expect(pickerToExpr(state({ mode: 'weekly', minute: 0, hour: 4, weekdays: [7] }))).toBeNull()
  })

  it('每隔 N 分钟：1 写成全星号，其余写成步进', () => {
    expect(EVERY_N_MINUTES).toEqual([1, 2, 3, 4, 5, 6, 10, 15, 20, 30])
    expect(pickerToExpr(state({ mode: 'everyN', everyN: 1 }))).toBe('* * * * *')
    expect(pickerToExpr(state({ mode: 'everyN', everyN: 5 }))).toBe('*/5 * * * *')
    expect(pickerToExpr(state({ mode: 'everyN', everyN: 30 }))).toBe('*/30 * * * *')
    expect(pickerToExpr(state({ mode: 'everyN', everyN: 7 }))).toBeNull()
    expect(pickerToExpr(state({ mode: 'everyN', everyN: null }))).toBeNull()
  })

  it('时分日超出范围不生成', () => {
    expect(pickerToExpr(state({ mode: 'daily', minute: 60, hour: 0 }))).toBeNull()
    expect(pickerToExpr(state({ mode: 'daily', minute: 0, hour: 24 }))).toBeNull()
    expect(pickerToExpr(state({ mode: 'daily', minute: null, hour: 0 }))).toBeNull()
    expect(pickerToExpr(state({ mode: 'monthly', minute: 0, hour: 0, day: 0 }))).toBeNull()
    expect(pickerToExpr(state({ mode: 'monthly', minute: 0, hour: 0, day: 32 }))).toBeNull()
  })
})

describe('exprToPicker（从表达式还原选择器）', () => {
  it('五种形状可以还原，并原样生成回去', () => {
    const samples = [
      '0 4 * * *',
      '30 8 * * *',
      '15 * * * *',
      '0 * * * *',
      '0 4 * * 1,3',
      '0 4 * * 0',
      '5 6 * * 1,3,5',
      '0 4 15 * *',
      '59 23 31 * *',
      '* * * * *',
      '*/2 * * * *',
      '*/6 * * * *',
      '*/10 * * * *',
      '*/15 * * * *',
      '*/20 * * * *',
      '*/30 * * * *'
    ]
    for (const expr of samples) {
      const parsed = exprToPicker(expr)
      expect(parsed, expr).not.toBeNull()
      expect(pickerToExpr(parsed!), expr).toBe(expr)
    }
  })

  it('多空格和制表符仍按五段还原', () => {
    expect(exprToPicker('  30   8 * * *  ')).toEqual(
      state({ mode: 'daily', minute: 30, hour: 8 })
    )
    expect(exprToPicker('0\t4\t*\t*\t*')).toEqual(state({ mode: 'daily', minute: 0, hour: 4 }))
  })

  it('星期顺序不同也还原成升序', () => {
    expect(exprToPicker('0 9 * * 3,1')).toEqual(
      state({ mode: 'weekly', minute: 0, hour: 9, weekdays: [1, 3] })
    )
    expect(pickerToExpr(exprToPicker('0 9 * * 3,1')!)).toBe('0 9 * * 1,3')
  })

  it('*/1 还原成每隔 1 分钟，再生成时写成全星号', () => {
    const parsed = exprToPicker('*/1 * * * *')
    expect(parsed).toEqual(state({ mode: 'everyN', everyN: 1 }))
    expect(pickerToExpr(parsed!)).toBe('* * * * *')
  })

  it.each([
    '0 1,2 * * *',
    '0 */2 * * *',
    '0 4 * * * *',
    '@daily',
    '@hourly',
    '@weekly',
    '@reboot',
    '*/7 * * * *',
    '*/60 * * * *',
    '*/0 * * * *',
    '*/01 * * * *',
    '00 4 * * *',
    '0 04 * * *',
    '0 4 * * 7',
    '0 4 * * 1-5',
    '0 4 * * 1,1',
    '0 4 * * MON',
    '0 4 1,15 * *',
    '0 4 * 1 *',
    '0 4 1 * 1',
    '*/5 1 * * *',
    '1-5 * * * *',
    '* 4 * * *',
    '1,2 * * * *',
    '',
    '   ',
    '0 4 * *'
  ])('认不出 %j', (expr) => {
    expect(exprToPicker(expr)).toBeNull()
  })
})
