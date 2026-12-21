/**
 * quotaStore —— PageSpec 第 1 节声明（v1.4 file-manager 磁盘配额）：
 * quotas/totals/alerts/alertsTotal/inFlightSet/usagePreview。
 * 刷新纪律：进入页面 / 刷新 → quotaList + quotaAlertList 并行重拉；写操作成功 → 重拉对应清单；
 * 无自动轮询（D-03 按需拉取；后台评估由服务端每 5 分钟执行）。
 */
import { ref } from 'vue'
import { defineStore } from 'pinia'
import { ApiError } from '@/api/http'
import { quotaAlertList, quotaList, quotaUsage } from '@/api/file'
import type {
  QuotaAlertItem,
  QuotaItem,
  QuotaListData,
  QuotaTotals,
  QuotaUsageData
} from '@/types/file'
import { FILE_ERROR_TEXT, QUOTA_ALERT_LIST_DEFAULT } from '@/types/file'

export const useQuotaStore = defineStore('quota', () => {
  const quotas = ref<QuotaItem[]>([])
  const totals = ref<QuotaTotals>({
    count: 0,
    exceededCount: 0,
    warningCount: 0,
    unavailableCount: 0,
    okCount: 0,
    pendingCount: 0
  })
  const generatedAt = ref<string | null>(null)
  const alerts = ref<QuotaAlertItem[]>([])
  const alertsTotal = ref(0)
  const alertsGeneratedAt = ref<string | null>(null)
  const alertLimit = ref<number>(QUOTA_ALERT_LIST_DEFAULT)
  const listLoading = ref(false)
  const alertsLoading = ref(false)
  /** 初始加载完成标志（区分「加载中」与空态 NEmpty） */
  const loaded = ref(false)
  const alertsLoaded = ref(false)
  /** 列表/告警区加载失败提示（区域级重试按钮依据；其他鉴权码由拦截器统一提示） */
  const listError = ref<string | null>(null)
  const alertsError = ref<string | null>(null)
  /** 行级在途互斥（刷新统计/删除等） */
  const inFlightSet = ref<ReadonlySet<number>>(new Set<number>())
  /** 占用速查/新建编辑预览结果（不落库不告警） */
  const usagePreview = ref<QuotaUsageData | null>(null)

  function errorText(e: unknown): string {
    if (e instanceof ApiError) return FILE_ERROR_TEXT[e.code] ?? e.message
    return ''
  }

  async function loadQuotas(): Promise<void> {
    if (listLoading.value) return
    listLoading.value = true
    listError.value = null
    try {
      const data: QuotaListData = await quotaList()
      quotas.value = data.items
      totals.value = data.totals
      generatedAt.value = data.generatedAt
      loaded.value = true
    } catch (e) {
      listError.value = errorText(e)
    } finally {
      listLoading.value = false
    }
  }

  async function loadAlerts(): Promise<void> {
    if (alertsLoading.value) return
    alertsLoading.value = true
    alertsError.value = null
    try {
      const data = await quotaAlertList(alertLimit.value)
      alerts.value = data.items
      alertsTotal.value = data.total
      alertsGeneratedAt.value = data.generatedAt
      alertsLoaded.value = true
    } catch (e) {
      alertsError.value = errorText(e)
    } finally {
      alertsLoading.value = false
    }
  }

  /** 并行重拉配额清单 + 告警记录（PageSpec 4.8.1 刷新） */
  async function loadAll(): Promise<void> {
    await Promise.all([loadQuotas(), loadAlerts()])
  }

  function setAlertLimit(limit: number): void {
    alertLimit.value = limit
    void loadAlerts()
  }

  /** 行直更（quotaRefresh 返回最新 item） */
  function replaceQuota(item: QuotaItem): void {
    const idx = quotas.value.findIndex((q) => q.id === item.id)
    if (idx >= 0) quotas.value.splice(idx, 1, item)
  }

  function setInFlight(id: number): void {
    const next = new Set(inFlightSet.value)
    next.add(id)
    inFlightSet.value = next
  }

  function releaseInFlight(id: number): void {
    const next = new Set(inFlightSet.value)
    next.delete(id)
    inFlightSet.value = next
  }

  function isInFlight(id: number): boolean {
    return inFlightSet.value.has(id)
  }

  /** 占用速查（quotaUsage；不落库不告警不记审计） */
  async function previewUsage(path: string): Promise<QuotaUsageData> {
    const data = await quotaUsage(path)
    usagePreview.value = data
    return data
  }

  function clearUsagePreview(): void {
    usagePreview.value = null
  }

  /** 页面卸载清理在途/预览态（列表数据保留供再进入快速呈现，下次进入重拉） */
  function resetView(): void {
    inFlightSet.value = new Set<number>()
    usagePreview.value = null
  }

  return {
    quotas,
    totals,
    generatedAt,
    alerts,
    alertsTotal,
    alertsGeneratedAt,
    alertLimit,
    listLoading,
    alertsLoading,
    loaded,
    alertsLoaded,
    listError,
    alertsError,
    inFlightSet,
    usagePreview,
    loadQuotas,
    loadAlerts,
    loadAll,
    setAlertLimit,
    replaceQuota,
    setInFlight,
    releaseInFlight,
    isInFlight,
    previewUsage,
    clearUsagePreview,
    resetView
  }
})
