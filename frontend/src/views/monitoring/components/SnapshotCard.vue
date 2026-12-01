<script setup lang="ts">
import { computed, h } from 'vue'
import { useThemeVars } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { InformationCircleOutline } from '@vicons/ionicons5'
import type { MetricsSnapshot, NetInterfaceItem } from '@/types/monitoring'
import { nicListView } from '@/types/monitoring'
import { formatBps, formatBytes, formatLoad, formatPercent, usagePercent } from '@/utils/format'

/**
 * Card B 实时快照（PageSpec 6.1，3s 轮询同源刷新）：每次刷新整卡替换数据，
 * 无增量动画（数字直更即为实时感；echarts 不用于快照区避免重绘开销）。
 * D-08：失败字段 null → '—'（缺失项暂不显示，横幅由页面级 degraded 提示承担）。
 * 磁盘进度条 percentage = usagePercent(used/total×100)（Gate 2 E2：禁直传字节数）。
 * Card B-1 网卡明细（v1.1 C4）：合计之下紧凑表逐网卡展示收发速率，合计=各行有值项之和
 * （I-09，界面上可直接核对）；rowKey=name 原位刷新不跳行；无操作列/无排序/无分页
 * （网卡启停与地址配置不在产品范围，PRD OUT-9 负空间）；readonly 视角与此完全一致。
 */
const props = defineProps<{ snapshot: MetricsSnapshot | null }>()

/** ↑/↓ 双色用主题变量（🟡 禁硬编码十六进制色） */
const themeVars = useThemeVars()

const PLACEHOLDER = '—'

const cpuTotalText = computed(() =>
  formatPercent(props.snapshot?.cpu?.totalPercent ?? null)
)
/** 分核使用率（null 组 → 空数组不渲染迷你条组） */
const perCore = computed<number[]>(() => props.snapshot?.cpu?.perCore ?? [])

const memPercent = computed<number | null>(() => props.snapshot?.memory?.usedPercent ?? null)
const memUsedText = computed(() => formatBytes(props.snapshot?.memory?.usedBytes ?? null))
const memTotalText = computed(() => formatBytes(props.snapshot?.memory?.totalBytes ?? null))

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

/** ---- Card B-1 网卡明细（v1.1 C4，随 Card B 同一 metricsSnapshot 响应，不新增请求） ---- */

/** 所列网卡口径说明（api D-09；「默认」对应物理判定一块都没有时按名称规则列示的回退，Gate 1 I-06） */
const NIC_TOOLTIP = '默认只列物理网卡；回环、容器与网桥等虚拟接口不计入'

/** 三态判定（items 渲染明细表 / empty 只显示合计行 / failed 合计与明细均「—」） */
const nicList = computed(() => nicListView(props.snapshot?.net ?? null))
const nicRows = computed<NetInterfaceItem[]>(() =>
  nicList.value.kind === 'items' ? nicList.value.rows : []
)

/** rowKey=name：接口已按名称稳定排序（api D-09），3s 刷新按 key 原位更新不跳行 */
function nicRowKey(row: NetInterfaceItem): string {
  return row.name
}

/** 等宽字体（接口名按系统名原样展示；禁硬编码色，速率双色沿用主题变量） */
const MONO_FONT = 'ui-monospace, SFMono-Regular, Menlo, Consolas, monospace'

const nicColumns: DataTableColumns<NetInterfaceItem> = [
  {
    title: '网卡',
    key: 'name',
    render: (row) => h('span', { style: { fontFamily: MONO_FONT, fontSize: '12px' } }, row.name)
  },
  {
    title: '上行',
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
    title: '下行',
    key: 'downBps',
    align: 'right',
    render: (row) =>
      h(
        'span',
        { style: { color: themeVars.value.infoColor, fontVariantNumeric: 'tabular-nums' } },
        `↓ ${formatBps(row.downBps)}`
      )
  }
]

const loadTexts = computed(() => ({
  l1: formatLoad(props.snapshot?.load?.l1 ?? null),
  l5: formatLoad(props.snapshot?.load?.l5 ?? null),
  l15: formatLoad(props.snapshot?.load?.l15 ?? null)
}))
</script>

<template>
  <n-card title="实时快照" size="small">
    <div class="snapshot-grid">
      <!-- CPU：大数字 + 分核迷你条组 -->
      <section class="block">
        <h4 class="block-title">CPU</h4>
        <div class="cpu-main">
          <span class="big">{{ cpuTotalText }}</span>
        </div>
        <div v-if="perCore.length > 0" class="cores">
          <div v-for="(p, i) in perCore" :key="i" class="core-row">
            <span class="core-label">核 {{ i }}</span>
            <n-progress
              type="line"
              :percentage="p"
              :height="8"
              :border-radius="4"
              :show-indicator="false"
            />
            <span class="core-value">{{ formatPercent(p) }}</span>
          </div>
        </div>
        <div v-else-if="snapshot?.cpu?.perCore === null" class="muted">{{ PLACEHOLDER }}</div>
      </section>

      <!-- 内存：环形进度 + 已用/总量 -->
      <section class="block">
        <h4 class="block-title">内存</h4>
        <div class="mem">
          <n-progress
            v-if="memPercent !== null"
            type="circle"
            :percentage="memPercent"
            :offset-degree="0"
          >
            <span class="mem-num">{{ formatPercent(memPercent) }}</span>
          </n-progress>
          <span v-else class="big">{{ PLACEHOLDER }}</span>
          <div class="mem-text">
            <div>已用 {{ memUsedText }}</div>
            <div>总量 {{ memTotalText }}</div>
          </div>
        </div>
      </section>

      <!-- 磁盘容量：每挂载点一行 -->
      <section class="block">
        <h4 class="block-title">磁盘容量</h4>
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
        <h4 class="block-title">磁盘 IO</h4>
        <div class="rate-row">
          <span class="rate up" :style="{ color: themeVars.successColor }">↑ 读 {{ ioReadText }}</span>
          <span class="rate down" :style="{ color: themeVars.infoColor }">↓ 写 {{ ioWriteText }}</span>
        </div>
      </section>

      <!-- 网络：上行/下行速率（↑up ↓down 双色）+ Card B-1 网卡明细（v1.1，同一响应不新增请求） -->
      <section class="block">
        <h4 class="block-title">网络</h4>
        <div class="rate-row">
          <span class="rate up" :style="{ color: themeVars.successColor }">↑ 上行 {{ netUpText }}</span>
          <span class="rate down" :style="{ color: themeVars.infoColor }">↓ 下行 {{ netDownText }}</span>
        </div>

        <!-- 网卡明细（合计 = 各行有值项之和，api I-09 界面上可直接核对）：
             空清单（interfaces=[]）只显示合计行不渲染明细表；
             整轮失败（interfaces=null）合计与明细均「—」（降级横幅由页面级 degraded 承担）；
             行数以实际网卡数为准，超过 8 行限高滚动不把概览页撑高；
             无操作列/无排序控件/无分页（网卡管理不在产品范围，PRD OUT-9） -->
        <template v-if="nicList.kind === 'items'">
          <div class="nic-head">
            <span class="nic-title">网卡明细</span>
            <n-tooltip trigger="hover" :show-arrow="true">
              <template #trigger>
                <n-icon size="14" class="nic-info"><InformationCircleOutline /></n-icon>
              </template>
              {{ NIC_TOOLTIP }}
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

      <!-- 负载：1m/5m/15m 三数字 -->
      <section class="block">
        <h4 class="block-title">负载</h4>
        <div class="load-row">
          <div class="load-item">
            <span class="load-value">{{ loadTexts.l1 }}</span>
            <span class="load-label">1m</span>
          </div>
          <div class="load-item">
            <span class="load-value">{{ loadTexts.l5 }}</span>
            <span class="load-label">5m</span>
          </div>
          <div class="load-item">
            <span class="load-value">{{ loadTexts.l15 }}</span>
            <span class="load-label">15m</span>
          </div>
        </div>
      </section>
    </div>
  </n-card>
</template>

<style scoped>
.snapshot-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 16px 28px;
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
.cpu-main {
  margin-bottom: 10px;
}
.big {
  font-size: 30px;
  font-weight: 600;
  line-height: 1.2;
}
.cores {
  display: flex;
  flex-direction: column;
  gap: 4px;
  max-height: 168px;
  overflow-y: auto;
}
.core-row {
  display: grid;
  grid-template-columns: 42px 1fr 52px;
  align-items: center;
  gap: 8px;
}
.core-label,
.core-value {
  font-size: 12px;
  opacity: 0.7;
}
.core-value {
  text-align: right;
  font-variant-numeric: tabular-nums;
}
.mem {
  display: flex;
  align-items: center;
  gap: 20px;
}
.mem-num {
  font-size: 16px;
  font-weight: 600;
}
.mem-text {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 13px;
  opacity: 0.8;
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
.load-row {
  display: flex;
  gap: 28px;
}
.load-item {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.load-value {
  font-size: 20px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.load-label {
  font-size: 12px;
  opacity: 0.6;
}
</style>
