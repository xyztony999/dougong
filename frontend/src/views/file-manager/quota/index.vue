<script setup lang="ts">
/**
 * 磁盘配额页（PageSpec 4.8，v1.4，路由 /files/quota，config 页）。
 * 面板级软配额：仅统计目录占用并在状态跃迁时记录告警，不阻断任何文件写入；无监控通知联动。
 * 两角色可看（说明条 / 总览条 / 刷新 / 占用速查 / 配额表 / 告警记录区）；
 * admin 专属：新建配额、配额表操作列（编辑 / 刷新统计 / 删除）。
 * 进入/刷新 → quotaList + quotaAlertList 并行重拉；写操作成功后重拉对应清单，不整页刷新。
 */
import { computed, h, onMounted, onUnmounted, ref } from 'vue'
import { useMessage } from 'naive-ui'
import {
  NButton,
  NIcon,
  NPopconfirm,
  NProgress,
  NTag,
  NTooltip
} from 'naive-ui'
import type { DataTableColumns, SelectOption } from 'naive-ui'
import type { VNode } from 'vue'
import { WarningOutline } from '@vicons/ionicons5'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { quotaDelete, quotaRefresh } from '@/api/file'
import { useAuthStore } from '@/stores/auth'
import { useQuotaStore } from '@/stores/quota'
import { QUOTA_ALERT_LEVEL, QUOTA_STATUS, dictItem } from '@/types/enums'
import type { QuotaAlertItem, QuotaItem } from '@/types/file'
import {
  firstFieldMessageOf,
  quotaEnabledText,
  quotaStatusText,
  quotaUnavailableReason,
  quotaUsageText,
  scopeReason
} from '@/types/file'
import { formatBytes, formatDateTime } from '@/utils/format'
import { fileActionError } from '../errors'
import QuotaFormModal from '../components/QuotaFormModal.vue'

const store = useQuotaStore()
const authStore = useAuthStore()
const message = useMessage()

/** ---- 顶部说明 + 总览条 ---- */

const totalsText = computed(() => {
  const x = store.totals
  return t(
    '共 {count} 个配额：正常 {ok} · 预警 {warning} · 超限 {exceeded} · 不可用 {unavailable} · 待统计 {pending}',
    {
      count: x.count,
      ok: x.okCount,
      warning: x.warningCount,
      exceeded: x.exceededCount,
      unavailable: x.unavailableCount,
      pending: x.pendingCount
    }
  )
})

async function reloadAll(): Promise<void> {
  await store.loadAll()
}

/** ---- 占用速查（quotaUsage 两角色可用；不落库不告警不记审计） ---- */

const usagePath = ref('')
const usageLoading = ref(false)
const usageError = ref('')

async function onQuickUsage(): Promise<void> {
  if (usageLoading.value) return
  usageError.value = ''
  store.clearUsagePreview()
  const p = usagePath.value.trim()
  if (p === '' || !p.startsWith('/')) {
    usageError.value = t('请输入绝对路径（如 /www/example.com）')
    return
  }
  usageLoading.value = true
  try {
    await store.previewUsage(p)
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('FILE_001')) {
        usageError.value = firstFieldMessageOf(e.data) ?? t('请输入绝对路径（如 /www/example.com）')
      } else if (e.is('FILE_002')) {
        const reason = scopeReason(e.data)
        usageError.value =
          reason !== null
            ? t('该路径不受管理（{reason}）', { reason })
            : t('该路径不受管理（越界或命中排除目录）')
      } else if (e.is('FILE_003')) {
        usageError.value = t('条目不存在（可能已被删除）')
      } else if (e.is('FILE_012')) {
        usageError.value = t('目标目录不存在')
      } else {
        const info = fileActionError(e)
        usageError.value = info !== null ? info.text : e.message
      }
    } else {
      usageError.value = t('统计失败')
    }
  } finally {
    usageLoading.value = false
  }
}

const usageResultText = computed(() =>
  store.usagePreview !== null ? quotaUsageText(store.usagePreview) : ''
)

/** ---- 新建 / 编辑配额 Dialog ---- */

const formShow = ref(false)
const formEditing = ref<QuotaItem | null>(null)

function openCreate(): void {
  formEditing.value = null
  formShow.value = true
}

function openEdit(row: QuotaItem): void {
  formEditing.value = row
  formShow.value = true
}

function onFormSaved(): void {
  void store.loadQuotas()
}

/** ---- 行操作（admin）：刷新统计 / 删除 ---- */

function handleRowError(e: unknown): void {
  if (!(e instanceof ApiError)) return
  if (e.is('FILE_019')) {
    message.warning(t('配额不存在或已被删除'))
    void store.loadAll()
    return
  }
  const info = fileActionError(e)
  if (info === null) return
  if (info.level === 'warning') message.warning(info.text)
  else message.error(info.text)
  if (info.refreshAfter) void store.loadAll()
}

async function onRefreshRow(row: QuotaItem): Promise<void> {
  if (store.isInFlight(row.id)) return
  store.setInFlight(row.id)
  try {
    const data = await quotaRefresh(row.id)
    store.replaceQuota(data.item)
    message.success(t('统计已更新：{status}', { status: quotaStatusText(data.item.status) }))
    if (data.alertsAdded.length > 0) {
      message.info(t('新增 {n} 条告警记录', { n: data.alertsAdded.length }))
      await store.loadAlerts()
    }
  } catch (e) {
    handleRowError(e)
  } finally {
    store.releaseInFlight(row.id)
  }
}

async function onDeleteRow(row: QuotaItem): Promise<void> {
  if (store.isInFlight(row.id)) return
  store.setInFlight(row.id)
  try {
    const data = await quotaDelete(row.id)
    message.success(t('已删除配额及 {count} 条告警记录', { count: data.deletedAlerts }))
    await store.loadAll()
  } catch (e) {
    handleRowError(e)
  } finally {
    store.releaseInFlight(row.id)
  }
}

/** ---- 配额表格列（PageSpec 4.8.2） ---- */

function progressStatus(row: QuotaItem): 'default' | 'warning' | 'error' {
  if (row.status === 'exceeded') return 'error'
  if (row.status === 'warning') return 'warning'
  return 'default'
}

function statusCell(row: QuotaItem): VNode {
  if (row.status === null) {
    return h('span', { class: 'muted' }, t('待统计'))
  }
  const dict = dictItem(QUOTA_STATUS, row.status)
  const tag = h(
    NTag,
    { type: dict.tag, size: 'small', bordered: false },
    { default: () => dict.label }
  )
  if (row.status === 'unavailable' && row.lastError !== null && row.lastError !== '') {
    return h(NTooltip, null, {
      trigger: () => tag,
      default: () => quotaUnavailableReason(row.lastError)
    })
  }
  return tag
}

function usageCell(row: QuotaItem): VNode {
  const used = row.usedBytes === null ? '—' : formatBytes(row.usedBytes)
  const line = h(
    'div',
    { class: 'usage-text' },
    t('{used} / {limit}', { used, limit: formatBytes(row.limitBytes) })
  )
  if (row.usedPercent === null) return h('div', { class: 'usage-cell' }, [line])
  const pct = Math.min(100, Math.max(0, row.usedPercent))
  const progress = h(NProgress, {
    type: 'line',
    percentage: pct,
    status: progressStatus(row),
    height: 6,
    showIndicator: false
  })
  return h('div', { class: 'usage-cell' }, [line, progress])
}

function countsCell(row: QuotaItem): VNode {
  const base = h(
    'span',
    null,
    row.fileCount === null && row.dirCount === null
      ? '—'
      : t('{files} / {dirs}', { files: row.fileCount ?? '—', dirs: row.dirCount ?? '—' })
  )
  if (!row.partial) return base
  return h('span', { class: 'counts-partial' }, [
    base,
    h(
      NTooltip,
      null,
      {
        trigger: () =>
          h(NIcon, {
            component: WarningOutline,
            size: 14,
            color: 'var(--dg-warn)',
            class: 'partial-icon'
          }),
        default: () =>
          t('部分条目无法读取：{reason}', { reason: row.lastError ?? t('（无原因）') })
      }
    )
  ])
}

function evaluatedCell(row: QuotaItem): VNode {
  if (row.lastEvaluatedAt === null) {
    return h('span', { class: 'muted' }, t('未评估'))
  }
  const kids: VNode[] = [h('span', null, formatDateTime(row.lastEvaluatedAt))]
  if (row.status === 'unavailable' && row.lastError !== null && row.lastError !== '') {
    kids.push(h('div', { class: 'muted small' }, quotaUnavailableReason(row.lastError)))
  }
  return h('div', null, kids)
}

function actionCell(row: QuotaItem): VNode {
  const busy = store.isInFlight(row.id)
  const editBtn = h(
    NButton,
    { size: 'small', secondary: true, disabled: busy, onClick: () => openEdit(row) },
    { default: () => t('编辑') }
  )
  const refreshBtn = h(
    NButton,
    { size: 'small', secondary: true, loading: busy, disabled: busy, onClick: () => void onRefreshRow(row) },
    { default: () => t('刷新统计') }
  )
  const deleteBtn = h(
    NButton,
    { size: 'small', type: 'error', ghost: true, disabled: busy },
    { default: () => t('删除') }
  )
  return h('div', { class: 'row-actions' }, [
    editBtn,
    refreshBtn,
    h(
      NPopconfirm,
      { onPositiveClick: () => void onDeleteRow(row) },
      {
        trigger: () => deleteBtn,
        default: () => t('确认删除该配额？其全部告警记录将一并删除。')
      }
    )
  ])
}

const quotaColumns = computed<DataTableColumns<QuotaItem>>(() => {
  const base: DataTableColumns<QuotaItem> = [
    {
      title: t('目录'),
      key: 'path',
      minWidth: 220,
      ellipsis: { tooltip: true },
      render: (row) => row.path
    },
    { title: t('状态'), key: 'status', width: 100, render: statusCell },
    { title: t('已用 / 上限'), key: 'usage', minWidth: 220, render: usageCell },
    {
      title: t('预警阈值'),
      key: 'warnPercent',
      width: 90,
      render: (row) => `${row.warnPercent}%`
    },
    {
      title: t('已用占比'),
      key: 'usedPercent',
      width: 100,
      align: 'right',
      render: (row) => (row.usedPercent === null ? '—' : `${row.usedPercent.toFixed(2)}%`)
    },
    {
      title: t('启用'),
      key: 'enabled',
      width: 80,
      render: (row) =>
        h(
          NTag,
          { size: 'small', bordered: false, type: row.enabled ? 'success' : 'default' },
          { default: () => quotaEnabledText(row.enabled) }
        )
    },
    {
      title: t('文件数 / 目录数'),
      key: 'counts',
      width: 140,
      render: countsCell
    },
    {
      title: t('最近评估'),
      key: 'lastEvaluatedAt',
      width: 180,
      render: evaluatedCell
    }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 230,
      fixed: 'right',
      render: actionCell
    })
  }
  return base
})

const quotaScrollX = computed(() => (authStore.isAdmin ? 1360 : 1130))

function quotaRowKey(row: QuotaItem): number {
  return row.id
}

/** ---- 告警记录区（quotaAlertList；50/100/200 条数选择，无操作列无分页） ---- */

const alertLimitOptions = computed<SelectOption[]>(() =>
  [50, 100, 200].map((n) => ({ label: `${n}`, value: n }))
)

const alertLimit = computed<number>({
  get: () => store.alertLimit,
  set: (v) => store.setAlertLimit(v)
})

const alertColumns = computed<DataTableColumns<QuotaAlertItem>>(() => [
  {
    title: t('时间'),
    key: 'createdAt',
    width: 180,
    render: (row) => formatDateTime(row.createdAt)
  },
  {
    title: t('目录'),
    key: 'path',
    minWidth: 220,
    ellipsis: { tooltip: true },
    render: (row) => row.path
  },
  {
    title: t('级别'),
    key: 'level',
    width: 100,
    render: (row) => {
      const dict = dictItem(QUOTA_ALERT_LEVEL, row.level)
      return h(
        NTag,
        { type: dict.tag, size: 'small', bordered: false },
        { default: () => dict.label }
      )
    }
  },
  {
    title: t('已用 / 上限'),
    key: 'usage',
    width: 220,
    render: (row) =>
      t('{used} / {limit}', {
        used: formatBytes(row.usedBytes),
        limit: formatBytes(row.limitBytes)
      })
  },
  {
    title: t('占比'),
    key: 'usedPercent',
    width: 100,
    align: 'right',
    render: (row) => `${row.usedPercent.toFixed(2)}%`
  }
])

function alertRowKey(row: QuotaAlertItem): number {
  return row.id
}

const alertEmptyText = computed(() =>
  t('暂无告警记录')
)

/** 进入页面并行拉取（配额清单 + 告警记录）；卸载清理在途/预览态 */
onMounted(() => {
  void store.loadAll()
})

onUnmounted(() => {
  store.resetView()
})
</script>

<template>
  <div class="page">
    <n-card size="small">
      <n-alert type="info" :show-icon="true" :closable="false" class="top-alert">
        {{
          t(
            '面板级软配额：仅统计目录占用并在超过预警/上限时记录告警，不会阻止文件写入。后台每 5 分钟自动评估一次；新建或修改配额后请等待下一轮评估或手动刷新。'
          )
        }}
      </n-alert>
      <div class="toolbar">
        <div class="overview">{{ totalsText }}</div>
        <div class="spacer"></div>
        <n-button size="small" :loading="store.listLoading || store.alertsLoading" @click="reloadAll">
          {{ t('刷新') }}
        </n-button>
        <n-button v-if="authStore.isAdmin" size="small" type="primary" @click="openCreate">
          {{ t('新建配额') }}
        </n-button>
      </div>
      <div class="quick-usage">
        <n-input
          v-model:value="usagePath"
          size="small"
          class="usage-input"
          :placeholder="t('输入受管目录绝对路径即时统计占用')"
          @keyup.enter="onQuickUsage"
        />
        <n-button size="small" :loading="usageLoading" @click="onQuickUsage">
          {{ t('统计') }}
        </n-button>
        <span v-if="usageResultText !== ''" class="usage-result">{{ usageResultText }}</span>
      </div>
      <n-alert v-if="usageError !== ''" type="warning" :show-icon="true" :bordered="false" class="inline-alert">
        {{ usageError }}
      </n-alert>
    </n-card>

    <n-card size="small" :title="t('配额列表')">
      <n-alert v-if="store.listError !== null" type="error" :show-icon="true" class="inline-alert">
        {{ store.listError }}
        <n-button size="tiny" @click="store.loadQuotas()">{{ t('重试') }}</n-button>
      </n-alert>
      <n-data-table
        :columns="quotaColumns"
        :data="store.quotas"
        :loading="store.listLoading"
        :scroll-x="quotaScrollX"
        :row-key="quotaRowKey"
      >
        <template #empty>
          <n-empty :description="t('尚未配置磁盘配额')" class="empty">
            <template v-if="authStore.isAdmin" #extra>
              <n-button size="small" type="primary" @click="openCreate">{{ t('新建配额') }}</n-button>
            </template>
          </n-empty>
        </template>
      </n-data-table>
    </n-card>

    <n-card size="small" :title="t('告警记录')">
      <template #header-extra>
        <div class="alert-head">
          <span class="meta">{{ t('共 {total} 条', { total: store.alertsTotal }) }}</span>
          <span class="meta">{{ t('显示条数') }}</span>
          <n-select
            v-model:value="alertLimit"
            size="small"
            class="alert-limit"
            :options="alertLimitOptions"
            :disabled="store.alertsLoading"
          />
        </div>
      </template>
      <n-alert v-if="store.alertsError !== null" type="error" :show-icon="true" class="inline-alert">
        {{ store.alertsError }}
        <n-button size="tiny" @click="store.loadAlerts()">{{ t('重试') }}</n-button>
      </n-alert>
      <n-data-table
        :columns="alertColumns"
        :data="store.alerts"
        :loading="store.alertsLoading"
        :row-key="alertRowKey"
      >
        <template #empty>
          <n-empty :description="alertEmptyText" class="empty" />
        </template>
      </n-data-table>
      <div class="footnote">
        {{
          t(
            '仅在配额状态发生跃迁时追加记录（如正常→预警、预警→超限、超限→恢复正常，以及首次评估即超限/预警）；全局最多保留最近 200 条。手动刷新统计或后台评估产生跃迁时记录。'
          )
        }}
      </div>
    </n-card>

    <!-- 新建/编辑配额 Dialog（admin） -->
    <quota-form-modal
      v-if="authStore.isAdmin"
      v-model:show="formShow"
      :editing="formEditing"
      @saved="onFormSaved"
    />
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.top-alert {
  margin-bottom: 12px;
}
.toolbar {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.overview {
  font-size: 13px;
}
.spacer {
  flex: 1;
}
.quick-usage {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-top: 10px;
}
.usage-input {
  width: 340px;
  max-width: 100%;
}
.usage-result {
  font-size: 12px;
  opacity: 0.75;
  word-break: break-all;
}
.inline-alert {
  margin-top: 8px;
}
.alert-head {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}
.alert-limit {
  width: 84px;
}
.meta {
  font-size: 12px;
  opacity: 0.65;
}
.empty {
  padding: 28px 0;
}
.footnote {
  margin-top: 10px;
  font-size: 12px;
  line-height: 1.7;
  opacity: 0.6;
}
.usage-cell {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.usage-text {
  font-size: 12px;
}
.counts-partial {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.partial-icon {
  vertical-align: middle;
}
.row-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.muted {
  opacity: 0.55;
}
.small {
  font-size: 11px;
}
</style>
