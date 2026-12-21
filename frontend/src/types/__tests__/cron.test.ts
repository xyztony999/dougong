/**
 * types/cron.ts 测试：CB_ERROR_TEXT 映射表按当前语言取值（zh-CN 逐字不变）；
 * v0.8.1 B1 备份还原（PageSpec admin v1.4 / api v2.4）：CB_010~015 六码入表、
 * 强确认匹配（confirmIdMatches）、源结果文案、预览源可选性、耗时人性化、快照状态文案。
 */
import { afterEach, describe, expect, it } from 'vitest'
import { resetLang, setLang } from '@/i18n'
import {
  CB_ERROR_TEXT,
  confirmIdMatches,
  formatSecondsHuman,
  restoreConfirmMismatchText,
  restoreSnapshotStateText,
  restoreSourceDisabledReason,
  restoreSourceSelectable,
  restoreSummaryHasFailure,
  restoreSummaryText
} from '@/types/cron'

afterEach(() => {
  resetLang()
})

describe('i18n：CB_ERROR_TEXT 映射表', () => {
  it('zh-CN 逐字返回原文（键集 CB_001~015，v1.4 +还原族六码）', () => {
    expect(Object.keys(CB_ERROR_TEXT)).toEqual([
      'CB_001',
      'CB_002',
      'CB_003',
      'CB_004',
      'CB_005',
      'CB_006',
      'CB_007',
      'CB_008',
      'CB_009',
      'CB_010',
      'CB_011',
      'CB_012',
      'CB_013',
      'CB_014',
      'CB_015'
    ])
    expect(CB_ERROR_TEXT['CB_002']).toBe('表达式解析失败')
    expect(CB_ERROR_TEXT['CB_003']).toBe('该任务已不存在（可能已在面板外修改）')
    expect(CB_ERROR_TEXT['CB_009']).toBe(
      '产物文件已缺失（可能在目标位置被删除），执行记录保留为历史事实'
    )
    // PageSpec 第 1 节 v1.4 还原族逐码文案
    expect(CB_ERROR_TEXT['CB_010']).toBe('还原记录不存在')
    expect(CB_ERROR_TEXT['CB_011']).toBe(
      '仅成功的执行记录可还原，且备份产物须在本机目录或对象存储（rsync 远程目标不回读）'
    )
    expect(CB_ERROR_TEXT['CB_012']).toBe('输入的编号与要还原的执行记录编号不一致')
    expect(CB_ERROR_TEXT['CB_013']).toBe('已有还原正在进行，请等待其结束后再试')
    expect(CB_ERROR_TEXT['CB_014']).toBe('恢复前快照已不可用，无法回退')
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
    expect(CB_ERROR_TEXT['CB_010']).toBe('Restore record does not exist')
    expect(CB_ERROR_TEXT['CB_013']).toBe('A restore is already running. Wait for it to finish and try again.')
    expect(CB_ERROR_TEXT['CB_014']).toBe('The pre-restore snapshot is no longer available, so rollback is not possible')
    resetLang()
    expect(CB_ERROR_TEXT['CB_002']).toBe('表达式解析失败')
  })
})

describe('还原强确认匹配（confirmIdMatches，PageSpec 5.4 / 第 6 节）', () => {
  it('去首尾空白、可带前导 #；数值相等才算匹配', () => {
    expect(confirmIdMatches('42', 42)).toBe(true)
    expect(confirmIdMatches('  42  ', 42)).toBe(true)
    expect(confirmIdMatches('#42', 42)).toBe(true)
    expect(confirmIdMatches(' #42 ', 42)).toBe(true)
    expect(confirmIdMatches('43', 42)).toBe(false)
    expect(confirmIdMatches('', 42)).toBe(false)
    expect(confirmIdMatches('4a', 42)).toBe(false)
    expect(confirmIdMatches('4.2', 42)).toBe(false)
    expect(confirmIdMatches('-42', 42)).toBe(false)
    expect(confirmIdMatches('042', 42)).toBe(true) // 数值相等
    expect(confirmIdMatches('#', 42)).toBe(false)
  })

  it('CB_012 两种场景文案：execute=执行记录编号 / rollback=还原记录编号', () => {
    expect(restoreConfirmMismatchText('execute')).toBe(CB_ERROR_TEXT['CB_012'])
    expect(restoreConfirmMismatchText('rollback')).toBe('输入的编号与要回退的还原记录编号不一致')
  })
})

describe('还原记录「源结果」列（PageSpec 4.2.5）', () => {
  it('全成功 →「{n} 个源全部成功」；否则「成功 · 失败 · 跳过」三数；失败数非零标红', () => {
    expect(restoreSummaryText({ success: 3, failure: 0, skipped: 0 })).toBe('3 个源全部成功')
    expect(restoreSummaryHasFailure({ success: 3, failure: 0, skipped: 0 })).toBe(false)
    expect(restoreSummaryText({ success: 2, failure: 1, skipped: 0 })).toBe('2 成功 · 1 失败 · 0 跳过')
    expect(restoreSummaryHasFailure({ success: 2, failure: 1, skipped: 0 })).toBe(true)
    expect(restoreSummaryText({ success: 1, failure: 0, skipped: 2 })).toBe('1 成功 · 0 失败 · 2 跳过')
    // 空汇总不误报「全部成功」
    expect(restoreSummaryText({ success: 0, failure: 0, skipped: 0 })).toBe('0 成功 · 0 失败 · 0 跳过')
  })
})

describe('预览源可选性（PageSpec 5.4 源清单）', () => {
  const base = {
    index: 1,
    type: 'site_dir' as const,
    ref: '/var/www/a',
    engine: null
  }

  it('产物与原位置均可用才可勾选；不可用时给出原因', () => {
    const ok = { ...base, artifactAvailable: true, targetAvailable: true }
    expect(restoreSourceSelectable(ok)).toBe(true)
    expect(restoreSourceDisabledReason(ok)).toBeNull()

    const noArtifact = { ...base, artifactAvailable: false, targetAvailable: true }
    expect(restoreSourceSelectable(noArtifact)).toBe(false)
    expect(restoreSourceDisabledReason(noArtifact)).toBe('备份产物缺失')

    const noTarget = { ...base, artifactAvailable: true, targetAvailable: false }
    expect(restoreSourceSelectable(noTarget)).toBe(false)
    expect(restoreSourceDisabledReason(noTarget)).toBe('原位置不可用')
  })
})

describe('耗时人性化与快照状态文案', () => {
  it('formatSecondsHuman：秒 / 分钟 / 小时 / 小时+分钟；null → —', () => {
    expect(formatSecondsHuman(45)).toBe('45 秒')
    expect(formatSecondsHuman(600)).toBe('10 分钟')
    expect(formatSecondsHuman(3600)).toBe('1 小时')
    expect(formatSecondsHuman(3720)).toBe('1 小时 2 分钟')
    expect(formatSecondsHuman(null)).toBe('—')
    expect(formatSecondsHuman(-1)).toBe('—')
  })

  it('restoreSnapshotStateText：可用 / 已删除 / 已过期；未知值原样呈现', () => {
    expect(restoreSnapshotStateText('available')).toBe('可用')
    expect(restoreSnapshotStateText('deleted')).toBe('已删除')
    expect(restoreSnapshotStateText('expired')).toBe('已过期')
    expect(restoreSnapshotStateText('weird')).toBe('weird')
  })
})
