/**
 * monitorStore —— PageSpec 第 1 节声明的跨页面共享状态：
 * latestSnapshot（概览页 + 后续 panel-core 仪表盘复用）/ trendData + trendParams（历史趋势页，
 * 离开后参数与数据保留）/ systemInfo / pollTimers（轮询生命周期集中管理）。
 *
 * 轮询纪律（api D-01 + PageSpec 第 2 节）：
 * - 快照 3s 固定间隔（=采样周期）；document.hidden 暂停、恢复可见立即拉取一次；
 * - 系统信息进入页面一次 + 60s 慢轮询（前端节流决策）；
 * - 趋势无自动轮询——仅进入页面/切参/刷新按钮触发（v1.5：+设备下拉、自定义范围〔未选全或非法不发请求〕；
 *   有请求进行中时再次切参只记一次补拉，过期响应按参数快照丢弃——快速连改控件不丢最后一次选择；
 *   进入 history 页另拉取一次 history/retention——保留天数与 devices 设备清单的取数时机，Gate 1 订正 I-02）；
 * - 页面 onUnmounted 调 stopRealtimePolling()：定时器与 visibilitychange 监听全部清理。
 * MON_004 空态「监控数据初始化中」轮询不停止；网络失败保留上次数据 + 连接中断角标。
 */
import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { ApiError } from '@/api/http'
import {
  historyRetention,
  metricsHistory,
  metricsSnapshot,
  systemInfo as fetchSystemInfo,
  getMonitorLayout,
  saveMonitorLayout,
} from '@/api/monitoring'
import { MON_ERROR_TEXT } from '@/types/monitoring'
import type {
  HistoryRetentionData,
  MetricsHistoryData,
  MetricsSnapshot,
  SystemInfoData,
  MonitorLayoutData
} from '@/types/monitoring'
import type { MetricDimension, MetricScope, MetricWindow } from '@/types/enums'

/** 轮询间隔常量集中管理（frontend-03 §5.1；快照 3s = 采样周期，D-01/⚠️A12） */
export const SNAPSHOT_POLL_INTERVAL = 3000
export const SYSTEM_INFO_POLL_INTERVAL = 60000
/** 快照滞后阈值 = 2×采样周期（PageSpec 6.1 页面级横幅） */
export const SNAPSHOT_STALE_MS = 6000

/** 趋势查询条件（非表单字段：无提交、无持久化，切换即查——PageSpec 第 5 节；v1.5 +device / from / to） */
export interface TrendParams {
  window: MetricWindow
  dimension: MetricDimension
  scope: MetricScope
  /** 设备名（磁盘 / 网卡）；null=合计口径；仅 dimension=disk / network 时发送（切换维度时重置） */
  device: string | null
  /** window=last_custom 的起止（ISO-8601）；非法范围不写入（页面预检拦截） */
  from?: string
  to?: string
}

export const useMonitorStore = defineStore('monitor', () => {
  /** ---- 实时快照（3s 轮询） ---- */
  const latestSnapshot = ref<MetricsSnapshot | null>(null)
  /** MON_004：启动后尚无成功采样（空态「监控数据初始化中」，轮询不停止） */
  const initializing = ref(false)
  /** 网络失败角标（保留上次数据，恢复后自动消失） */
  const connectionLost = ref(false)
  /** ts 滞后 > 6s 角标（每次刷新后计算） */
  const stale = ref(false)

  /** ---- 系统信息（进入一次 + 60s 慢轮询） ---- */
  const systemInfoData = ref<SystemInfoData | null>(null)

  /** ---- 历史趋势（按需拉取，无自动轮询） ---- */
  const trendParams = ref<TrendParams>({
    window: 'last_1h',
    dimension: 'cpu',
    scope: 'total',
    device: null
  })
  const trendData = ref<MetricsHistoryData | null>(null)
  const trendLoading = ref(false)
  /** MON_001~003 兜底文案（正常 UI 由选择器约束不可达；history 页 watch 后提示） */
  const trendError = ref<string | null>(null)

  /**
   * 历史保留设置（v1.5，api D-13）：进入 history 页拉取一次——取 retentionDays 供自定义范围上限
   * （跨度 ≤ min(保留天数, 365 天)）与 dataStart「保留 {retentionDays} 天」文案使用；响应同时下发
   * devices:{disk,net} 设备清单（历史页「设备」下拉数据源，Gate 1 订正 W-01 / I-02）。
   */
  const retention = ref<HistoryRetentionData | null>(null)
  const retentionLoading = ref(false)

  /** ---- 轮询生命周期（store 内单点持有，页面挂载/卸载配对起停） ---- */
  let snapshotTimer: ReturnType<typeof setInterval> | null = null
  let systemTimer: ReturnType<typeof setInterval> | null = null
  let visibilityBound = false
  let snapshotInFlight = false

  async function fetchSnapshot(): Promise<void> {
    if (snapshotInFlight) return // 慢响应不叠加（3s 节拍防重入）
    snapshotInFlight = true
    try {
      const data = await metricsSnapshot()
      latestSnapshot.value = data
      initializing.value = false
      connectionLost.value = false
      // 滞后判定：ts 为 ISO-8601 UTC，解析失败按未滞后处理（不虚构中断）
      const tsMs = Date.parse(data.ts)
      stale.value = Number.isNaN(tsMs) ? false : Date.now() - tsMs > SNAPSHOT_STALE_MS
    } catch (e) {
      if (e instanceof ApiError && e.is('MON_004')) {
        // 启动后首轮采样未完成：空态语义，轮询不停止（PageSpec 第 1 节）
        initializing.value = true
        latestSnapshot.value = null
        connectionLost.value = false
        stale.value = false
      } else {
        // 网络失败/服务错误：保留上次数据 + 连接中断角标（恢复后自动消失）
        connectionLost.value = true
      }
    } finally {
      snapshotInFlight = false
    }
  }

  async function loadSystemInfo(): Promise<void> {
    try {
      systemInfoData.value = await fetchSystemInfo()
    } catch {
      // 错误已由拦截器统一提示；准静态信息保留上次数据（I-07 无缓存语义，下轮覆盖）
    }
  }

  /** document.hidden 暂停 / 恢复可见立即拉取一次（D-01；配对移除见 unbindVisibility） */
  function handleVisibility(): void {
    if (document.hidden) {
      clearTimers()
    } else {
      void fetchSnapshot()
      startTimers()
    }
  }

  function startTimers(): void {
    if (snapshotTimer === null) {
      snapshotTimer = setInterval(() => {
        void fetchSnapshot()
      }, SNAPSHOT_POLL_INTERVAL)
    }
    if (systemTimer === null) {
      systemTimer = setInterval(() => {
        void loadSystemInfo()
      }, SYSTEM_INFO_POLL_INTERVAL)
    }
  }

  function clearTimers(): void {
    if (snapshotTimer !== null) {
      clearInterval(snapshotTimer)
      snapshotTimer = null
    }
    if (systemTimer !== null) {
      clearInterval(systemTimer)
      systemTimer = null
    }
  }

  /** 概览页 onMounted：进入即拉取 + 起轮询（含 visibilitychange 监听） */
  function startRealtimePolling(): void {
    void fetchSnapshot()
    void loadSystemInfo()
    startTimers()
    if (!visibilityBound) {
      document.addEventListener('visibilitychange', handleVisibility)
      visibilityBound = true
    }
  }

  /** 概览页 onUnmounted：定时器与监听全部清理（frontend-rules 🔴 配对清理） */
  function stopRealtimePolling(): void {
    clearTimers()
    if (visibilityBound) {
      document.removeEventListener('visibilitychange', handleVisibility)
      visibilityBound = false
    }
  }

  /** ---- 趋势（history 页；参数变更即拉取） ---- */

  /** 参数快照键（请求发出时记录；响应到达时参数已变则丢弃过期响应） */
  function trendKey(): string {
    return JSON.stringify(trendParams.value)
  }

  let trendQueued = false

  /**
   * 参数变更触发（v1.5）：有请求进行中时只记一次补拉——当前请求结束后以最新参数再拉一次，
   * 快速连改控件（如切到 disk 维度后立刻选设备）不会丢掉最后一次选择；「刷新」按钮仍走 loadTrend 的 loading 防抖。
   */
  function requestTrend(): void {
    if (trendLoading.value) {
      trendQueued = true
      return
    }
    void loadTrend()
  }

  async function loadTrend(): Promise<void> {
    if (trendLoading.value) return // 刷新按钮 loading 防抖（PageSpec 6.2）
    trendLoading.value = true
    trendError.value = null
    const key = trendKey()
    try {
      const p = trendParams.value
      const data = await metricsHistory({
        window: p.window,
        dimension: p.dimension,
        scope: p.scope,
        // device 仅 disk / network 维度携带；from / to 仅 last_custom 携带（api 层同样裁剪，双保险）
        device: (p.dimension === 'disk' || p.dimension === 'network') && p.device !== null ? p.device : undefined,
        from: p.window === 'last_custom' ? p.from : undefined,
        to: p.window === 'last_custom' ? p.to : undefined
      })
      if (key !== trendKey()) return // 参数已变：过期响应丢弃（补拉已排队）
      trendData.value = data
    } catch (e) {
      if (e instanceof ApiError && MON_ERROR_TEXT[e.code] !== undefined) {
        trendError.value = MON_ERROR_TEXT[e.code]
      }
      // 网络错误已由拦截器提示；保留上次数据（MON_004 语义同空态，series=[] 表达）
    } finally {
      trendLoading.value = false
      if (trendQueued) {
        trendQueued = false
        void loadTrend()
      }
    }
  }

  function setTrendWindow(w: MetricWindow): void {
    trendParams.value.window = w
    // 切到自定义但尚未选全范围：不发请求（PageSpec 6.2——未选全或非法时不发请求）
    if (w === 'last_custom' && (trendParams.value.from === undefined || trendParams.value.to === undefined)) return
    requestTrend()
  }

  function setTrendDimension(d: MetricDimension): void {
    trendParams.value.dimension = d
    if (d !== 'cpu') trendParams.value.scope = 'total' // 离开 cpu 重置口径（PageSpec 6.2 显隐规则）
    trendParams.value.device = null // 切换维度时设备重置为空（合计口径）
    requestTrend()
  }

  function setTrendScope(s: MetricScope): void {
    trendParams.value.scope = s
    requestTrend()
  }

  /** 设备下拉（v1.5）：仅 disk / network 维度；清空=合计口径 */
  function setTrendDevice(device: string | null): void {
    trendParams.value.device = device
    requestTrend()
  }

  /**
   * 自定义范围（v1.5，window=last_custom）：页面预检通过后写入并拉取；
   * 非法范围（未选全 / from ≥ to / 跨度超限）不写入、不发请求，返回 false 由页面内联提示。
   */
  function setTrendRange(from: string | undefined, to: string | undefined): boolean {
    if (from === undefined || to === undefined || from === '' || to === '' || Date.parse(from) >= Date.parse(to)) {
      return false
    }
    trendParams.value.from = from
    trendParams.value.to = to
    requestTrend()
    return true
  }

  /** 历史保留设置（进入 history 页拉取一次；保留天数修改成功后重拉） */
  async function loadRetention(): Promise<void> {
    if (retentionLoading.value) return
    retentionLoading.value = true
    try {
      retention.value = await historyRetention()
    } catch {
      // 错误已由拦截器统一提示；保留上次值（自定义范围上限回退默认 30 天）
    } finally {
      retentionLoading.value = false
    }
  }

  /** 趋势空态：series=[] 或 startTime=null（重启后暂无历史数据，PageSpec 6.2） */
  const trendEmpty = computed(
    () => trendData.value === null || trendData.value.series.length === 0 || trendData.value.startTime === null
  )

  /** ---- 概览布局偏好（api v1.3，按用户；进入页面加载一次，变更防抖 500ms 保存） ---- */
  const layout = ref<MonitorLayoutData | null>(null)
  /** 布局保存失败标记（本地已即时生效；再次编辑会重试保存） */
  const layoutSaveError = ref(false)
  let layoutSaveTimer: number | undefined

  async function loadLayout(): Promise<void> {
    try {
      layout.value = await getMonitorLayout()
    } catch {
      layout.value = null // 加载失败用默认布局（全显默认序），不阻塞页面
    }
  }

  /** 应用一份布局（自定义弹层编辑即时生效），防抖 500ms 后保存 */
  function applyLayout(next: MonitorLayoutData): void {
    layout.value = next
    if (layoutSaveTimer !== undefined) window.clearTimeout(layoutSaveTimer)
    layoutSaveTimer = window.setTimeout(() => {
      void saveMonitorLayout(next)
        .then((saved) => {
          layout.value = saved
          layoutSaveError.value = false
        })
        .catch(() => {
          layoutSaveError.value = true
        })
    }, 500)
  }
  return {
    latestSnapshot,
    initializing,
    connectionLost,
    stale,
    systemInfoData,
    trendParams,
    trendData,
    trendLoading,
    trendError,
    trendEmpty,
    startRealtimePolling,
    stopRealtimePolling,
    /** 单次快照拉取（进程操作被拒后重拉——PageSpec Card C-1 MON_012 处置） */
    refreshSnapshot: fetchSnapshot,
    layout,
    layoutSaveError,
    loadLayout,
    applyLayout,
    loadTrend,
    setTrendWindow,
    setTrendDimension,
    setTrendScope,
    setTrendDevice,
    setTrendRange,
    retention,
    retentionLoading,
    loadRetention
  }
})
