/**
 * v0.7 monitoring 网卡明细纯函数测试（api-monitoring.md v1.1 D-09 / PageSpec Card B-1）：
 * net.interfaces[] 三态语义分明——非空清单渲染明细表 / [] 只显示合计行 / null（或 net 组
 * 整体缺失）整轮采集失败合计与明细均「—」。判空写 x != null（后端 JSON null 非 undefined）。
 */
import { describe, expect, it } from 'vitest'
import { nicListView } from '@/types/monitoring'
import type { MetricsSnapshot } from '@/types/monitoring'

function net(
  interfaces: NonNullable<MetricsSnapshot['net']>['interfaces']
): MetricsSnapshot['net'] {
  return { upBps: 1024, downBps: 2048, interfaces }
}

describe('nicListView（Card B-1 降级三态判定源）', () => {
  it('非空清单 → items（行数据原样，rowKey=name 由组件使用）', () => {
    const rows = [
      { name: 'eth0', upBps: 1024, downBps: 2048 },
      { name: 'eth1', upBps: null, downBps: null }
    ]
    const view = nicListView(net(rows))
    expect(view).toEqual({ kind: 'items', rows })
  })

  it('空清单 [] → empty（没有可列示的网卡：只显示合计行，不渲染明细表）', () => {
    expect(nicListView(net([]))).toEqual({ kind: 'empty' })
  })

  it('interfaces=null → failed（整轮网络采集失败：合计与明细均「—」）', () => {
    expect(nicListView(net(null))).toEqual({ kind: 'failed' })
  })

  it('net 组整体 null → failed（合计 upBps/downBps 亦「—」）', () => {
    expect(nicListView(null)).toEqual({ kind: 'failed' })
  })

  it('字段缺省（并行期后端未就绪的旧形态）→ failed 防御收窄，不抛错', () => {
    const legacy = { upBps: 1, downBps: 2 } as MetricsSnapshot['net']
    expect(nicListView(legacy)).toEqual({ kind: 'failed' })
    expect(nicListView(undefined)).toEqual({ kind: 'failed' })
  })
})
