/**
 * v0.7 monitoring 网卡明细纯函数测试（api-monitoring.md v1.1 D-09 / PageSpec Card B-1）：
 * net.interfaces[] 三态语义分明——非空清单渲染明细表 / [] 只显示合计行 / null（或 net 组
 * 整体缺失）整轮采集失败合计与明细均「—」。判空写 x != null（后端 JSON null 非 undefined）。
 */
import { afterEach, describe, expect, it } from 'vitest'
import { resetLang, setLang } from '@/i18n'
import {
  ALERT_METRICS,
  MONITOR_CARDS,
  MONITOR_MODULES,
  MONITOR_SHORTCUTS,
  MON_ERROR_TEXT,
  alertMetricLabel,
  nicListView,
  shortcutLabel
} from '@/types/monitoring'
import type { MetricsSnapshot } from '@/types/monitoring'

afterEach(() => {
  resetLang()
})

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

describe('monitoring 导出文案 i18n（zh-CN 原样 / en-US 切语言）', () => {
  it('MON_ERROR_TEXT 为 translatedRecord：属性访问按当前语言取文案', () => {
    expect(MON_ERROR_TEXT['MON_006']).toBe('不能向这个进程发信号（PID 过小，或是面板自己）')
    setLang('en-US')
    expect(MON_ERROR_TEXT['MON_006']).toBe(
      'Cannot send a signal to this process (PID is too low or it is the panel itself)'
    )
    expect(MON_ERROR_TEXT['MON_008']).toBe('Alert rule limit reached (20 rules)')
  })

  it('shortcutLabel / alertMetricLabel 随语言切换，未知值原样返回', () => {
    expect(shortcutLabel('/monitoring/history')).toBe('历史趋势')
    expect(shortcutLabel(undefined)).toBe('快捷入口')
    expect(alertMetricLabel('cpu')).toBe('CPU 使用率')
    setLang('en-US')
    expect(shortcutLabel('/monitoring/history')).toBe('History')
    expect(shortcutLabel(undefined)).toBe('Shortcut')
    expect(shortcutLabel('/custom')).toBe('/custom')
    expect(alertMetricLabel('cpu')).toBe('CPU usage')
    expect(alertMetricLabel('unknown')).toBe('unknown')
  })

  it('注册表数组的 label / hint 为 getter，切语言后自动更新', () => {
    expect(MONITOR_CARDS.find((c) => c.id === 'compute')?.label).toBe('算力')
    expect(MONITOR_CARDS.find((c) => c.id === 'compute')?.hint).toBe('CPU、内存与负载')
    expect(MONITOR_MODULES.find((m) => m.id === 'envs')?.label).toBe('环境')
    expect(ALERT_METRICS.find((m) => m.value === 'load')?.label).toBe('1 分钟负载')
    expect(MONITOR_SHORTCUTS.find((s) => s.id === 'smonitoringhistory')?.label).toBe('历史趋势')
    setLang('en-US')
    expect(MONITOR_CARDS.find((c) => c.id === 'compute')?.label).toBe('Compute')
    expect(MONITOR_CARDS.find((c) => c.id === 'compute')?.hint).toBe('CPU, memory, and load')
    expect(MONITOR_MODULES.find((m) => m.id === 'envs')?.label).toBe('Environments')
    expect(ALERT_METRICS.find((m) => m.value === 'load')?.label).toBe('1-minute load')
    expect(MONITOR_SHORTCUTS.find((s) => s.id === 'smonitoringhistory')?.label).toBe('History')
  })
})
