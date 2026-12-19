/**
 * types/cron.ts i18n 收口测试：CB_ERROR_TEXT 映射表按当前语言取值（zh-CN 逐字不变）。
 */
import { afterEach, describe, expect, it } from 'vitest'
import { resetLang, setLang } from '@/i18n'
import { CB_ERROR_TEXT } from '@/types/cron'

afterEach(() => {
  resetLang()
})

describe('i18n：CB_ERROR_TEXT 映射表', () => {
  it('zh-CN 逐字返回原文（键集不变）', () => {
    expect(Object.keys(CB_ERROR_TEXT)).toEqual([
      'CB_001',
      'CB_002',
      'CB_003',
      'CB_004',
      'CB_005',
      'CB_006',
      'CB_007',
      'CB_008',
      'CB_009'
    ])
    expect(CB_ERROR_TEXT['CB_002']).toBe('表达式解析失败')
    expect(CB_ERROR_TEXT['CB_003']).toBe('该任务已不存在（可能已在面板外修改）')
    expect(CB_ERROR_TEXT['CB_009']).toBe(
      '产物文件已缺失（可能在目标位置被删除），执行记录保留为历史事实'
    )
  })

  it('en-US 随当前语言切换取值', () => {
    setLang('en-US')
    expect(CB_ERROR_TEXT['CB_001']).toBe('Validation failed')
    expect(CB_ERROR_TEXT['CB_002']).toBe('Failed to parse expression')
    expect(CB_ERROR_TEXT['CB_003']).toBe(
      'This job no longer exists (it may have been changed outside the panel)'
    )
    expect(CB_ERROR_TEXT['CB_004']).toBe('Backup job does not exist')
    expect(CB_ERROR_TEXT['CB_005']).toBe('Name already exists')
    expect(CB_ERROR_TEXT['CB_006']).toBe('A backup is already running for this job. Try again later.')
    expect(CB_ERROR_TEXT['CB_007']).toBe('Run record does not exist')
    expect(CB_ERROR_TEXT['CB_008']).toBe('Only successful runs can download artifacts')
    expect(CB_ERROR_TEXT['CB_009']).toBe(
      'The artifact file is missing (it may have been deleted at the target). The run record is kept as history.'
    )
    resetLang()
    expect(CB_ERROR_TEXT['CB_002']).toBe('表达式解析失败')
  })
})
