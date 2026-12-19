/**
 * file-manager v1.2 增量纯函数测试：回收站「来源」列文案（D-19/PageSpec 4A.2）与
 * 递归 chmod 结果反馈（D-17 ⑤/PageSpec 4.4.4）。
 */
import { afterEach, describe, expect, it } from 'vitest'
import { resetLang, setLang } from '@/i18n'
import type { ChmodFailureItem, EntryChmodData } from '@/types/file'
import {
  CONFLICT_STRATEGY,
  ENTRY_SORT_FIELD,
  ENTRY_SORT_ORDER,
  FILE_ERROR_TEXT,
  TRASH_ENTRY_SOURCES,
  TRASH_ENTRY_TYPE,
  chmodRecursiveLimitText,
  chmodFailureLines,
  chmodResultSummary,
  conflictLabel,
  normalizeChmodData,
  trashSourceText
} from '@/types/file'

afterEach(() => {
  resetLang()
})

const chmodData = (over: Partial<EntryChmodData>): EntryChmodData => ({
  path: '/srv/data',
  mode: '0755',
  recursive: false,
  appliedCount: 1,
  skippedCount: 0,
  failedCount: 0,
  failures: [],
  ...over
})

describe('回收站「来源」列（v1.2 D-19：说人话，不显示英文原值）', () => {
  it('file_manager → 「文件管理」；无 sourceRef 不追加', () => {
    expect(trashSourceText('file_manager', null)).toBe('文件管理')
    expect(trashSourceText('file_manager', '')).toBe('文件管理')
  })

  it('site_mgmt → 「站点管理」；sourceRef 非空追加「 · {sourceRef}」', () => {
    expect(trashSourceText('site_mgmt', null)).toBe('站点管理')
    expect(trashSourceText('site_mgmt', 'example.com')).toBe('站点管理 · example.com')
  })

  it('未登记编码原样显示，不虚构名称（PageSpec 4A.2）', () => {
    expect(trashSourceText('future_module', null)).toBe('future_module')
  })

  it('并行期字段缺失（undefined）如实留空，不渲染 undefined', () => {
    expect(trashSourceText(undefined, undefined)).toBe('')
    expect(trashSourceText('site_mgmt', undefined)).toBe('站点管理')
  })
})

describe('递归 chmod 结果反馈（v1.1 D-17 ⑤）', () => {
  it('非递归成功 → 「权限已修改」', () => {
    expect(chmodResultSummary(chmodData({}))).toBe('权限已修改')
  })

  it('递归全成功 → 「已应用到目录内全部内容：N 项」', () => {
    expect(
      chmodResultSummary(chmodData({ recursive: true, appliedCount: 128 }))
    ).toBe('已应用到目录内全部内容：128 项')
  })

  it('部分失败 → 生效/跳过/失败计数汇总（failedCount>0 仍为成功响应）', () => {
    expect(
      chmodResultSummary(
        chmodData({ recursive: true, appliedCount: 10, skippedCount: 2, failedCount: 3 })
      )
    ).toBe('已生效 10 项，跳过 2 项（符号链接），失败 3 项')
  })

  it('并行期归一：additive 字段缺省按非递归成功形状补齐（不虚构计数）', () => {
    const legacy = normalizeChmodData({ path: '/a', mode: '0644' } as EntryChmodData)
    expect(legacy).toEqual({
      path: '/a',
      mode: '0644',
      recursive: false,
      appliedCount: 1,
      skippedCount: 0,
      failedCount: 0,
      failures: []
    })
  })

  it('失败明细行 = 路径 + 原因', () => {
    const failures: ChmodFailureItem[] = [
      { path: '/srv/data/logs', reason: 'Operation not permitted' },
      { path: '/srv/data/cache', reason: '无法读取目录内容' }
    ]
    expect(chmodFailureLines(failures)).toEqual([
      '/srv/data/logs：Operation not permitted',
      '/srv/data/cache：无法读取目录内容'
    ])
    expect(chmodFailureLines([])).toEqual([])
  })

  it('FILE_011 超限兜底文案（说人话、建议分目录操作）', () => {
    expect(chmodRecursiveLimitText()).toBe(
      '目录内条目超过 50000 项，无法一次性应用，请分目录操作'
    )
  })
})

describe('i18n：types/file.ts 共享文案随语言切换', () => {
  it('zh-CN 渲染与原文逐字一致', () => {
    expect(conflictLabel({})).toBe('未知条目')
    expect(CONFLICT_STRATEGY).toMatchObject({ ask: '逐项询问', skip: '跳过' })
    expect(TRASH_ENTRY_SOURCES.file_manager).toBe('文件管理')
    expect(TRASH_ENTRY_TYPE).toMatchObject({ file: '文件', directory: '目录' })
    expect(ENTRY_SORT_FIELD).toMatchObject({ name: '名称', size: '大小', mtime: '修改时间' })
    expect(ENTRY_SORT_ORDER).toMatchObject({ asc: '升序', desc: '降序' })
    expect(FILE_ERROR_TEXT['FILE_009']).toBe('压缩包包含越界条目（安全拦截），已整体取消解压')
  })

  it('en-US：映射表/函数调用期按当前语言取值', () => {
    setLang('en-US')
    expect(trashSourceText('file_manager', null)).toBe('Files')
    expect(trashSourceText('site_mgmt', 'example.com')).toBe('Sites · example.com')
    expect(trashSourceText('future_module', null)).toBe('future_module')
    expect(conflictLabel({})).toBe('Unknown item')
    expect(conflictLabel({ name: 'a.txt' })).toBe('a.txt')
    expect(chmodResultSummary(chmodData({}))).toBe('Permissions updated')
    expect(chmodResultSummary(chmodData({ recursive: true, appliedCount: 128 }))).toBe(
      'Applied to all contents of the directory: 128 items'
    )
    expect(
      chmodResultSummary(
        chmodData({ recursive: true, appliedCount: 10, skippedCount: 2, failedCount: 3 })
      )
    ).toBe('Applied to 10 items, skipped 2 (symlinks), failed 3')
    expect(chmodFailureLines([{ path: '/srv/data/logs', reason: 'denied' }])).toEqual([
      '/srv/data/logs: denied'
    ])
    expect(chmodRecursiveLimitText()).toBe(
      'The directory contains more than 50000 items and cannot be applied in one step. Apply it one directory at a time.'
    )
    expect(ENTRY_SORT_FIELD).toMatchObject({ name: 'Name', size: 'Size', mtime: 'Modified' })
    expect(ENTRY_SORT_ORDER).toMatchObject({ asc: 'Ascending', desc: 'Descending' })
    expect(CONFLICT_STRATEGY).toMatchObject({ ask: 'Ask for each item', overwrite: 'Overwrite' })
    expect(TRASH_ENTRY_TYPE).toMatchObject({ file: 'File', directory: 'Directory' })
    expect(FILE_ERROR_TEXT['FILE_001']).toBe('Invalid parameters')
    expect(FILE_ERROR_TEXT['FILE_004']).toBe('Target already exists')
    expect(FILE_ERROR_TEXT['FILE_009']).toBe(
      'The archive contains entries outside the allowed scope (blocked for safety). Extraction was cancelled.'
    )
    expect(FILE_ERROR_TEXT['FILE_014']).toBe('The trash item does not exist or has already been handled')
    resetLang()
    expect(conflictLabel({})).toBe('未知条目')
    expect(FILE_ERROR_TEXT['FILE_004']).toBe('目标已存在')
  })
})
