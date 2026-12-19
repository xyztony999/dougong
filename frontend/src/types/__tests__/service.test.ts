/**
 * v0.7 service-mgmt 服务日志纯函数测试（api-service-mgmt.md v1.2 4.1.4 实现约定 ③④⑤）：
 * - nextAfterCursor：nextCursor 为 null 时续取省略 afterCursor（退化为尾部读取重建基线）；
 * - appendLogRows：truncated 分隔行插入、档位上限从最旧端丢弃、空 cursor 兜底 key 不撞车；
 * - resetLogRows：尾部读取 / 重新加载行整体替换。
 * 日志行渲染 key 用 cursor（不用时间戳或数组下标——同一时间戳可有多条、续取追加后下标漂移）。
 */
import { afterEach, describe, expect, it } from 'vitest'
import { resetLang, setLang } from '@/i18n'
import {
  LOG_TAIL_OPTIONS,
  SVC_ERROR_TEXT,
  appendLogRows,
  nextAfterCursor,
  resetLogRows
} from '@/types/service'
import type { ServiceLogEntry } from '@/types/service'

afterEach(() => {
  resetLang()
})

function entry(cursor: string, ts = '2026-11-30T00:00:00Z', message = 'line'): ServiceLogEntry {
  return { ts, message, cursor }
}

describe('nextAfterCursor（实现约定 ③：nextCursor=null 续取省略 afterCursor）', () => {
  it('null/undefined/空串 → undefined（省略 afterCursor，退化为尾部读取）', () => {
    expect(nextAfterCursor(null)).toBeUndefined()
    expect(nextAfterCursor(undefined)).toBeUndefined()
    expect(nextAfterCursor('')).toBeUndefined()
  })

  it('非空 → 原样携带（游标由服务端定义，前端只透传不解析）', () => {
    const cursor = 's=abc;i=1;m=2;t=3;e=4'
    expect(nextAfterCursor(cursor)).toBe(cursor)
  })
})

describe('LOG_TAIL_OPTIONS（api 常量：200/500/1000，默认 200）', () => {
  it('档位集合与顺序固定', () => {
    expect([...LOG_TAIL_OPTIONS]).toEqual([200, 500, 1000])
  })
})

describe('SVC_ERROR_TEXT（translatedRecord：按当前语言取值）', () => {
  it('zh-CN 原样；en-US 取英文字典', () => {
    expect(SVC_ERROR_TEXT['SVC_001']).toBe('参数非法')
    expect(SVC_ERROR_TEXT['SVC_006']).toBe('操作仍在执行，请稍后刷新列表确认结果')
    expect(SVC_ERROR_TEXT['SVC_008']).toBe('systemd 不可用，无法获取服务列表')
    setLang('en-US')
    expect(SVC_ERROR_TEXT['SVC_001']).toBe('Invalid parameters')
    expect(SVC_ERROR_TEXT['SVC_003']).toBe(
      'This service no longer exists (it may have been uninstalled)'
    )
    expect(SVC_ERROR_TEXT['SVC_006']).toBe(
      'The operation is still running. Refresh the list later to check the result'
    )
    expect(SVC_ERROR_TEXT['SVC_008']).toBe(
      'systemd is unavailable; the service list cannot be loaded'
    )
  })
})

describe('resetLogRows（尾部读取 / 重新加载：行整体替换）', () => {
  it('entries → log 行，key=cursor、时间与正文透传', () => {
    const r = resetLogRows([entry('c1', '2026-11-30T01:02:03Z', 'hello')])
    expect(r.rows).toEqual([
      { kind: 'log', key: 'c1', ts: '2026-11-30T01:02:03Z', message: 'hello' }
    ])
    expect(r.seq).toBe(0)
  })

  it('空清单 → 空行数组（空态「该服务暂无日志」由组件呈现）', () => {
    expect(resetLogRows([]).rows).toEqual([])
  })

  it('空 cursor 条目 → 兜底序号 key，序号跨调用连续', () => {
    const first = resetLogRows([entry('')])
    expect(first.rows[0]?.key).toBe('nocursor-1')
    const second = resetLogRows([entry(''), entry('')], first.seq)
    expect(second.rows.map((row) => row.key)).toEqual(['nocursor-2', 'nocursor-3'])
  })
})

describe('appendLogRows（跟随续取追加：分隔行 + 档位裁剪，PageSpec 6.1 日志区）', () => {
  it('truncated=false：仅追加，不插分隔行', () => {
    const prev = resetLogRows([entry('c1')]).rows
    const r = appendLogRows(prev, [entry('c2')], {
      truncated: false,
      gapKey: 'gap-1',
      cap: 500,
      seqStart: 0
    })
    expect(r.rows.map((row) => row.key)).toEqual(['c1', 'c2'])
    expect(r.rows.every((row) => row.kind === 'log')).toBe(true)
  })

  it('truncated=true：在追加位置插入「中间部分日志未显示」分隔行', () => {
    const prev = resetLogRows([entry('c1')]).rows
    const r = appendLogRows(prev, [entry('c4')], {
      truncated: true,
      gapKey: 'gap-9',
      cap: 500,
      seqStart: 0
    })
    expect(r.rows.map((row) => row.kind)).toEqual(['log', 'gap', 'log'])
    expect(r.rows[1]?.key).toBe('gap-9')
  })

  it('档位上限：超出 cap 从最旧端丢弃（tail -n 语义），分隔行一并计入裁剪', () => {
    const prev = resetLogRows([entry('c1'), entry('c2'), entry('c3')]).rows
    const r = appendLogRows(prev, [entry('c4')], {
      truncated: false,
      gapKey: 'gap-1',
      cap: 3,
      seqStart: 0
    })
    expect(r.rows.map((row) => row.key)).toEqual(['c2', 'c3', 'c4'])
  })

  it('续取 entries 为空（无新日志）：不追加不裁剪，行保持', () => {
    const prev = resetLogRows([entry('c1')]).rows
    const r = appendLogRows(prev, [], {
      truncated: false,
      gapKey: 'gap-1',
      cap: 200,
      seqStart: 0
    })
    expect(r.rows).toEqual(prev)
  })

  it('空 cursor 条目混入：key 不与正常 cursor 行撞车（序号接续）', () => {
    const r = appendLogRows([], [entry('c1'), entry('')], {
      truncated: false,
      gapKey: 'gap-1',
      cap: 200,
      seqStart: 0
    })
    expect(r.rows.map((row) => row.key)).toEqual(['c1', 'nocursor-1'])
    const r2 = appendLogRows(r.rows, [entry('')], {
      truncated: false,
      gapKey: 'gap-2',
      cap: 200,
      seqStart: r.seq
    })
    expect(r2.rows.at(-1)?.key).toBe('nocursor-2')
  })
})
