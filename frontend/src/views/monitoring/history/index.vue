<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import type { SelectOption } from 'naive-ui'
import { t } from '@/i18n'
import { useMonitorStore } from '@/stores/monitoring'
import TrendChart from '../components/TrendChart.vue'
import HistoryRetentionModal from '../components/HistoryRetentionModal.vue'
import type { MetricSeries } from '@/types/monitoring'
import { METRIC_DIMENSION, METRIC_SCOPE, METRIC_WINDOW } from '@/types/enums'
import type { MetricDimension, MetricScope, MetricWindow } from '@/types/enums'
import {
  HISTORY_RETENTION_DEFAULT,
  checkCustomRange,
  dataStartHintText,
  stepIntervalText,
  trendWindowStartMs
} from '@/types/monitoring'
import { formatDateTime } from '@/utils/format'

/**
 * 历史趋势（PageSpec 6.2，路由 /monitoring/history，admin+readonly 完全一致）：
 * 控件条为查询条件而非表单（无提交语义，切换即查）；趋势无自动轮询——
 * 仅进入页面/切参/「刷新」按钮触发（D-01）；刷新按钮 loading 防抖。
 * v0.8.1（v1.5 历史落库）：时间窗口 +近 7 天 / 近 30 天 / 自定义范围（须选全、from < to、跨度 ≤ min(保留天数, 365 天)，
 * 未选全或非法时不发请求并内联提示）；disk / network 维度 +「设备」下拉（选项=history/retention 响应 devices，
 * 进入页面拉取一次；清单为空禁用并提示「暂无可选设备」）；图下方补「每点间隔」与落库起点文案；
 * 控件条右侧「历史保留设置」打开 6.3 Modal（两角色可见，readonly 只读）。
 */
const store = useMonitorStore()
const message = useMessage()

/** 控件条选项（字典单一事实源 enums.ts，PageSpec 第 3 节；窗口五值含近 7 天 / 近 30 天 / 自定义） */
const windowOptions = computed<SelectOption[]>(() =>
  (Object.keys(METRIC_WINDOW) as MetricWindow[]).map((value) => ({
    label: METRIC_WINDOW[value].label,
    value
  }))
)
const dimensionOptions = computed<SelectOption[]>(() =>
  (Object.keys(METRIC_DIMENSION) as MetricDimension[]).map((value) => ({
    label: METRIC_DIMENSION[value].label,
    value
  }))
)
const scopeOptions = computed<SelectOption[]>(() =>
  (Object.keys(METRIC_SCOPE) as MetricScope[]).map((value) => ({
    label: METRIC_SCOPE[value].label,
    value
  }))
)

/** v-model 桥接 store 参数（切换即查；scope 离开 cpu 时由 store 重置为 total，D-04） */
const windowModel = computed<MetricWindow>({
  get: () => store.trendParams.window,
  set: (v) => store.setTrendWindow(v)
})
const dimensionModel = computed<MetricDimension>({
  get: () => store.trendParams.dimension,
  set: (v) => store.setTrendDimension(v)
})
const scopeModel = computed<MetricScope>({
  get: () => store.trendParams.scope,
  set: (v) => store.setTrendScope(v)
})

/** 统计口径仅 dimension=cpu 时渲染（D-04 条件显隐） */
const isCpu = computed(() => store.trendParams.dimension === 'cpu')
/** 自定义范围仅 window=last_custom 时渲染（PageSpec 6.2 显隐规则） */
const isCustom = computed(() => store.trendParams.window === 'last_custom')
/** 设备下拉仅 disk / network 维度渲染 */
const isDeviceDimension = computed(
  () => store.trendParams.dimension === 'disk' || store.trendParams.dimension === 'network'
)

/** ---- 自定义范围（本地时间戳对；提交前经 checkCustomRange 预检） ---- */
const customRange = ref<[number, number] | null>(initialRange())
const customProblem = ref<string | null>(null)

function initialRange(): [number, number] | null {
  const { from, to } = store.trendParams
  if (from === undefined || to === undefined) return null
  const a = Date.parse(from)
  const b = Date.parse(to)
  return Number.isNaN(a) || Number.isNaN(b) ? null : [a, b]
}

function onCustomRangeChange(v: [number, number] | null): void {
  customRange.value = v
  const check = checkCustomRange(v, store.retention?.retentionDays)
  if (!check.ok) {
    // 未选全 / 起止倒置 / 跨度超限：不发请求，内联提示
    customProblem.value = v === null ? null : check.problem
    return
  }
  customProblem.value = null
  store.setTrendRange(check.from, check.to)
}

/** ---- 设备下拉（选项=history/retention 响应 devices；未取到或清单为空时禁用） ---- */
const deviceList = computed<string[]>(() => {
  const devices = store.retention?.devices
  if (devices === undefined || devices === null) return []
  return store.trendParams.dimension === 'disk' ? devices.disk : devices.net
})
const deviceOptions = computed<SelectOption[]>(() =>
  deviceList.value.map((name) => ({ label: name, value: name }))
)
const deviceModel = computed<string | null>({
  get: () => store.trendParams.device,
  set: (v) => store.setTrendDevice(v ?? null)
})

/** ---- 历史保留设置 Modal ---- */
const retentionOpen = ref(false)

const chartSeries = computed<MetricSeries[]>(() => store.trendData?.series ?? [])
const startTimeText = computed(() =>
  store.trendData !== null && store.trendData.startTime !== null
    ? formatDateTime(store.trendData.startTime)
    : null
)
const startHintText = computed(() =>
  startTimeText.value === null ? null : t('数据自 {time} 起', { time: startTimeText.value })
)
/** 落库起点：窗口起点早于落库最早可回看时间时明示「更早的历史没有记录」（D-12 边界明示） */
const dataStartText = computed(() =>
  dataStartHintText(
    store.trendData?.dataStart,
    trendWindowStartMs(store.trendParams.window, store.trendData?.from ?? store.trendParams.from),
    store.retention?.retentionDays ?? HISTORY_RETENTION_DEFAULT,
    formatDateTime
  )
)
/** 长窗口降采样步长（图下方灰字；无 step 不呈现） */
const stepText = computed(() => stepIntervalText(store.trendData?.step))

/** MON_001~003 兜底提示（正常 UI 由选择器约束不可达，R-14 服务端兜底；store 无 Message 上下文） */
watch(
  () => store.trendError,
  (msg) => {
    if (msg !== null) message.error(t(msg))
  }
)

/** 进入页面拉取一次趋势（D-01：趋势按需拉取，无自动轮询）与一次 history/retention（设备清单与保留天数） */
onMounted(() => {
  void store.loadTrend()
  void store.loadRetention()
})
</script>

<template>
  <div class="page">
    <!-- 控件条（查询条件：参数变更即触发 metricsHistory 拉取） -->
    <n-card size="small">
      <div class="controls-row">
        <span class="ctrl-label">{{ t('时间窗口') }}</span>
        <n-select v-model:value="windowModel" :options="windowOptions" class="ctrl" />
        <template v-if="isCustom">
          <span class="ctrl-label">{{ t('自定义范围') }}</span>
          <n-date-picker
            :value="customRange"
            type="datetimerange"
            clearable
            class="ctrl-range"
            :placeholder="t('请选择起止时间')"
            @update:value="onCustomRangeChange"
          />
          <span v-if="customProblem !== null" class="inline-problem">{{ customProblem }}</span>
        </template>
        <template v-if="isDeviceDimension">
          <span class="ctrl-label">{{ t('设备') }}</span>
          <n-select
            v-model:value="deviceModel"
            class="ctrl"
            clearable
            :options="deviceOptions"
            :disabled="deviceList.length === 0"
            :placeholder="deviceList.length === 0 ? t('暂无可选设备') : t('全部设备')"
          />
        </template>
        <span class="ctrl-label">{{ t('指标维度') }}</span>
        <n-select v-model:value="dimensionModel" :options="dimensionOptions" class="ctrl" />
        <template v-if="isCpu">
          <span class="ctrl-label">{{ t('统计方式') }}</span>
          <n-select v-model:value="scopeModel" :options="scopeOptions" class="ctrl ctrl-scope" />
        </template>
        <n-button type="primary" :loading="store.trendLoading" @click="store.loadTrend()">
          {{ t('刷新') }}
        </n-button>
        <span class="spacer" />
        <n-button quaternary size="small" @click="retentionOpen = true">{{ t('历史保留设置') }}</n-button>
      </div>
    </n-card>

    <!-- 趋势图：断线=数据缺失（connectNulls=false）；partial/startTime/partial 边界呈现 -->
    <n-card :title="t('历史趋势')" size="small" :loading="store.trendLoading && store.trendData === null">
      <template #header-extra>
        <n-tag v-if="store.trendData?.partial === true" type="warning" size="small" :bordered="false">
          {{ t('窗口内存在缺失时段') }}
        </n-tag>
      </template>
      <div class="chart-wrap">
        <TrendChart :series="chartSeries" />
        <!-- 空态：series=[] 或 startTime=null（所选范围内确无数据或早于记录起点） -->
        <div v-if="store.trendEmpty" class="empty-overlay">
          <n-empty :description="t('所选时间范围内没有监控数据')" />
        </div>
      </div>
      <div v-if="startHintText !== null" class="start-hint">{{ startHintText }}</div>
      <div v-if="dataStartText !== null" class="start-hint">{{ dataStartText }}</div>
      <div v-if="stepText !== null" class="start-hint">{{ stepText }}</div>
    </n-card>

    <HistoryRetentionModal v-model:show="retentionOpen" @saved="store.loadTrend()" />
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.controls-row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}
.ctrl-label {
  font-size: 13px;
  opacity: 0.75;
}
.ctrl {
  width: 150px;
}
.ctrl-scope {
  width: 120px;
}
.ctrl-range {
  width: 340px;
}
.spacer {
  flex: 1;
}
.inline-problem {
  font-size: 12px;
  color: var(--dg-stop);
}
.chart-wrap {
  position: relative;
}
.empty-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
}
.start-hint {
  margin-top: 8px;
  font-size: 12px;
  opacity: 0.6;
}
</style>
