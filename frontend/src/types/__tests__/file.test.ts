/**
 * file-manager v1.2 增量纯函数测试：回收站「来源」列文案（D-19/PageSpec 4A.2）与
 * 递归 chmod 结果反馈（D-17 ⑤/PageSpec 4.4.4）。
 */
import { describe, expect, it } from 'vitest'
import type { ChmodFailureItem, EntryChmodData } from '@/types/file'
import {
  CHMOD_RECURSIVE_LIMIT_TEXT,
  chmodFailureLines,
  chmodResultSummary,
  normalizeChmodData,
  trashSourceText
} from '@/types/file'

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
    expect(CHMOD_RECURSIVE_LIMIT_TEXT).toBe(
      '目录内条目超过 50000 项，无法一次性应用，请分目录操作'
    )
  })
})
