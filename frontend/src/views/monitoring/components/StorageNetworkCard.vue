<script setup lang="ts">
import { computed, h } from 'vue'
import { useThemeVars } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { InformationCircleOutline } from '@vicons/ionicons5'
import { t } from '@/i18n'
import type { MetricsSnapshot, NetInterfaceItem } from '@/types/monitoring'
import { nicListView } from '@/types/monitoring'
import { formatBps, formatBytes, usagePercent } from '@/utils/format'

/**
 * Card 存储与网络（三栏拆卡 2026-12-10，原实时快照卡的磁盘容量/磁盘 IO/网络与
 * 网卡明细四节）：磁盘进度条 percentage = usagePercent(used/total×100)
 * （Gate 2 E2：禁直传字节数）。Card B-1 网卡明细（v1.1 C4）：合计之下紧凑表逐
 * 网卡展示收发速率，合计=各行有值项之和（I-09）；rowKey=name 原位刷新不跳行；
 * 无操作列/无排序/无分页（网卡管理不在产品范围，PRD OUT-9 负空间）。
 * D-08：失败字段 null → '—'（缺失项由页面级 degraded 横幅承担）。
 */
const props = defineProps<{ snapshot: MetricsSnapshot | null }>()

/** ↑/↓ 双色用主题变量（🟡 禁硬编码十六进制色） */
const themeVars = useThemeVars()

const PLACEHOLDER = '—'

/** 磁盘行视图模型（percent=null → 进度条不渲染，仅文本占位） */
interface DiskRowView {
  mount: string
  percent: number | null
  usageText: string
}

const diskRows = computed<DiskRowView[]>(() =>
  (props.snapshot?.disk?.capacity ?? []).map((row) => ({
    mount: row.mount,
    percent: usagePercent(row.usedBytes, row.totalBytes),
    usageText:
      row.usedBytes === null || row.totalBytes === null
        ? PLACEHOLDER
        : `${formatBytes(row.usedBytes)} / ${formatBytes(row.totalBytes)}`
  }))
)
const ioReadText = computed(() => formatBps(props.snapshot?.disk?.ioReadBps ?? null))
const ioWriteText = computed(() => formatBps(props.snapshot?.disk?.ioWriteBps ?? null))

const netUpText = computed(() => formatBps(props.snapshot?.net?.upBps ?? null))
const netDownText = computed(() => formatBps(props.snapshot?.net?.downBps ?? null))

/** ---- 网卡明细（v1.1 C4，随快照同一 metricsSnapshot 响应，不新增请求） ---- */

/** 所列网卡口径说明（api D-09；「默认」对应物理判定一块都没有时按名称规则列示的回退，Gate 1 I-06） */
const nicTooltip = computed(() => t('默认只列物理网卡；回环、容器与网桥等虚拟接口不计入'))

/** 三态判定（items 渲染明细表 / empty 只显示合计行 / failed 合计与明细均「—」） */
const nicList = computed(() => nicListView(props.snapshot?.net ?? null))
const nicRows = computed<NetInterfaceItem[]>(() =>
  nicList.value.kind === 'items' ? nicList.value.rows : []
)

/** rowKey=name：接口已按名称稳定排序（api D-09），3s 刷新按 key 原位更新不跳行 */
function nicRowKey(row: NetInterfaceItem): string {
  return row.name
}

/** 网卡名按系统名原样展示：等宽字体走主题令牌 --dg-font-mono（中文也是界面同款） */
const nicColumns = computed<DataTableColumns<NetInterfaceItem>>(() => [
  {
    title: t('网卡'),
    key: 'name',
    render: (row) =>
      h('span', { style: { fontFamily: 'var(--dg-font-mono)', fontSize: '12px' } }, row.name)
  },
  {
    title: t('上行'),
    key: 'upBps',
    align: 'right',
    render: (row) =>
      h(
        'span',
        { style: { color: themeVars.value.successColor, fontVariantNumeric: 'tabular-nums' } },
        `↑ ${formatBps(row.upBps)}`
      )
  },
  {
    title: t('下行'),
    key: 'downBps',
    align: 'right',
    render: (row) =>
      h(
        'span',
        { style: { color: themeVars.value.infoColor, fontVariantNumeric: 'tabular-nums' } },
        `↓ ${formatBps(row.downBps)}`
      )
  }
])
</script>

<template>
  <n-card :title="t('存储与网络')" size="small">
    <div class="block-stack">
      <!-- 磁盘容量：每挂载点一行 -->
      <section class="block">
        <h4 class="block-title">{{ t('磁盘容量') }}</h4>
        <div v-if="diskRows.length > 0" class="disk-rows">
          <div v-for="row in diskRows" :key="row.mount" class="disk-row">
            <span class="disk-mount" :title="row.mount">{{ row.mount }}</span>
            <n-progress
              v-if="row.percent !== null"
              type="line"
              :percentage="row.percent ?? 0"
              :height="8"
              :border-radius="4"
              :show-indicator="false"
            />
            <span class="disk-usage">{{ row.usageText }}</span>
          </div>
        </div>
        <div v-else class="muted">{{ PLACEHOLDER }}</div>
      </section>

      <!-- 磁盘 IO：读/写速率（↑read ↓write 双色） -->
      <section class="block">
        <h4 class="block-title">{{ t('磁盘 IO') }}</h4>
        <div class="rate-row">
          <span class="rate up" :style="{ color: themeVars.successColor }">{{ t('↑ 读 {value}', { value: ioReadText }) }}</span>
          <span class="rate down" :style="{ color: themeVars.infoColor }">{{ t('↓ 写 {value}', { value: ioWriteText }) }}</span>
        </div>
      </section>

      <!-- 网络：上行/下行速率 + 网卡明细（同一响应不新增请求） -->
      <section class="block">
        <h4 class="block-title">{{ t('网络') }}</h4>
        <div class="rate-row">
          <span class="rate up" :style="{ color: themeVars.successColor }">{{ t('↑ 上行 {value}', { value: netUpText }) }}</span>
          <span class="rate down" :style="{ color: themeVars.infoColor }">{{ t('↓ 下行 {value}', { value: netDownText }) }}</span>
        </div>

        <!-- 网卡明细（合计 = 各行有值项之和，api I-09 界面上可直接核对）：
             空清单（interfaces=[]）只显示合计行不渲染明细表；
             整轮失败（interfaces=null）合计与明细均「—」（降级横幅由页面级 degraded 承担）；
             行数以实际网卡数为准，超过 8 行限高滚动不把概览页撑高；
             无操作列/无排序控件/无分页（网卡管理不在产品范围，PRD OUT-9） -->
        <template v-if="nicList.kind === 'items'">
          <div class="nic-head">
            <span class="nic-title">{{ t('网卡明细') }}</span>
            <n-tooltip trigger="hover" :show-arrow="true">
              <template #trigger>
                <n-icon size="14" class="nic-info"><InformationCircleOutline /></n-icon>
              </template>
              {{ nicTooltip }}
            </n-tooltip>
          </div>
          <n-data-table
            :columns="nicColumns"
            :data="nicRows"
            :row-key="nicRowKey"
            :pagination="false"
            :bordered="false"
            size="small"
            :max-height="264"
            class="nic-table"
          />
        </template>
        <div v-else-if="nicList.kind === 'failed'" class="muted">{{ PLACEHOLDER }}</div>
      </section>
    </div>
  </n-card>
</template>

<style scoped>
.block-stack {
  display: flex;
  flex-direction: column;
  gap: 18px;
}
.block-title {
  margin: 0 0 10px;
  font-size: 13px;
  font-weight: 500;
  opacity: 0.75;
}
.muted {
  opacity: 0.5;
}
.disk-rows {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.disk-row {
  display: grid;
  grid-template-columns: minmax(72px, 150px) 1fr 110px;
  align-items: center;
  gap: 8px;
}
.disk-mount {
  font-size: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  opacity: 0.8;
}
.disk-usage {
  font-size: 12px;
  text-align: right;
  font-variant-numeric: tabular-nums;
  opacity: 0.8;
}
.rate-row {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.rate {
  font-size: 16px;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
}
.nic-head {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-top: 12px;
}
.nic-title {
  font-size: 12px;
  opacity: 0.7;
}
.nic-info {
  opacity: 0.55;
  cursor: help;
}
.nic-table {
  margin-top: 4px;
}
</style>
