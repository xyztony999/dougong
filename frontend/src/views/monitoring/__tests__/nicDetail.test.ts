/**
 * v0.7 monitoring 网卡明细入口测试（源码断言 + 类型层行为见 types/__tests__/monitoring.test.ts）——
 * Card B-1（PageSpec admin/readonly Card B-1，readonly 视角与 admin 完全一致）：
 * 明细表 rowKey=name 原位刷新、空值「—」、空清单只显示合计行、整轮失败合计与明细均「—」、
 * 口径 tooltip（Gate 1 I-06 文案）、无操作列/无排序/无分页、限高滚动；
 * 数据随 Card B 同一 metricsSnapshot 响应（不新增请求、零新 Action）。
 */
import { describe, expect, it } from 'vitest'
import cardSource from '../components/StorageNetworkCard.vue?raw'
import typesSource from '@/types/monitoring.ts?raw'
import apiSource from '@/api/monitoring.ts?raw'

describe('Card B-1 网卡明细（v1.1 C4）', () => {
  it('口径 tooltip：「默认只列物理网卡；回环、容器与网桥等虚拟接口不计入」（Gate 1 订正文案）', () => {
    expect(cardSource).toContain('默认只列物理网卡；回环、容器与网桥等虚拟接口不计入')
  })

  it('rowKey=name：3s 刷新按 key 原位更新不跳行（接口已按名称稳定排序）', () => {
    expect(cardSource).toContain(':row-key="nicRowKey"')
    expect(cardSource).toMatch(/function nicRowKey\(row: NetInterfaceItem\): string \{[\s\S]{0,40}return row\.name/)
  })

  it('三态降级：items 渲染明细表 / failed 显示「—」/ 空清单不渲染（nicListView 判定源）', () => {
    expect(cardSource).toContain("v-if=\"nicList.kind === 'items'\"")
    expect(cardSource).toContain("v-else-if=\"nicList.kind === 'failed'\"")
    expect(typesSource).toContain('export function nicListView')
    expect(typesSource).toContain("if (net == null) return { kind: 'failed' }")
    expect(typesSource).toContain("if (net.interfaces == null) return { kind: 'failed' }")
  })

  it('紧凑表：size=small、无分页、无排序控件、超 8 行限高滚动', () => {
    const tbl = cardSource.slice(cardSource.indexOf('<n-data-table'), cardSource.indexOf('</template>') > 0 ? cardSource.indexOf('v-else-if="nicList.kind') : undefined)
    expect(cardSource).toMatch(/size="small"/)
    expect(cardSource).toContain(':pagination="false"')
    expect(cardSource).toContain(':max-height="264"')
    expect(cardSource).not.toContain(":sort-order") // 无排序控件
    expect(tbl).not.toContain('NButton') // 无操作列
  })

  it('明细列只有「网卡 / 上行 / 下行」三列（列名即语义，无操作列）', () => {
    const cols = cardSource.slice(cardSource.indexOf('const nicColumns'), cardSource.indexOf('const loadTexts'))
    expect(cols).toContain("title: t('网卡')")
    expect(cols).toContain("title: t('上行')")
    expect(cols).toContain("title: t('下行')")
    expect(cols.match(/title: t\('/g)?.length).toBe(3)
  })

  it('空值「—」：upBps/downBps null 经 formatBps 呈现（D-08 不虚构 0）', () => {
    expect(cardSource).toContain('formatBps(row.upBps)')
    expect(cardSource).toContain('formatBps(row.downBps)')
  })

  it('数据随 Card B 同一响应：不新增请求、api 层导出函数与 v1.5 接口数一致（S7 22/22；v0.8.1 B1 4→22）', () => {
    expect(apiSource.match(/export function \w+/g)?.length).toBe(22)
    expect(apiSource).not.toContain('interfaces') // 明细随既有 snapshot 响应下发，无独立接口
  })

  it('速率双色沿用主题变量（不硬编码色值）', () => {
    const cols = cardSource.slice(cardSource.indexOf('const nicColumns'), cardSource.indexOf('const loadTexts'))
    expect(cols).toContain('themeVars.value.successColor')
    expect(cols).toContain('themeVars.value.infoColor')
  })
})
