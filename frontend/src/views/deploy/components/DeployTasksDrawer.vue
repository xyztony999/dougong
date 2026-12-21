<script setup lang="ts">
/**
 * 任务记录抽屉（两角色可见；PageSpec app-mgmt v1.6 4.9 / api v1.8 D-28）。
 * 数据源 deployAppTaskList（project / action / status 筛选，分页）；列：应用 / 动作
 * （升级 / 备份）/ 状态 / 发起人 / 发起时间 / 耗时；点「详情」→ 详情区
 * （deployAppTaskDetail：概要 + 输出尾部只读等宽块 + 失败原因分类文案 + 备份任务关联备份）。
 * 轮询：列表或详情存在 running/pending → 5s 轮询终态即停（关闭/卸载清理）；
 * 终态跃迁 emit app-changed 由父级重拉 deployAppList 与列表。
 * 空态「暂无任务」；**无「取消」按钮**（任务取消不做）。
 */
import { computed, h, onUnmounted, ref, watch } from 'vue'
import { NButton, NTag, useMessage } from 'naive-ui'
import type { DataTableColumns, SelectOption } from 'naive-ui'
import { deployAppTaskDetail, deployAppTaskList } from '@/api/deploy'
import type {
  DeployAppTaskDetail,
  DeployAppTaskItem
} from '@/types/deploy'
import { t } from '@/i18n'
import { formatDateTime, formatDurationMs } from '@/utils/format'
import {
  deployErrorText,
  deployTaskActionItem,
  deployTaskReasonText,
  deployTaskStatusItem
} from '../check'

const props = defineProps<{
  /** 初始按应用筛选（空串=全部） */
  project?: string
  /** 打开后定位的任务（升级发起成功后传入） */
  focusTaskId?: number | null
}>()
const show = defineModel<boolean>('show', { default: false })
const emit = defineEmits<{
  'app-changed': []
  'open-backups': [payload: { project: string; backupId: number }]
}>()

const message = useMessage()

const PAGE_SIZE = 20

const filterProject = ref('')
const filterAction = ref<string | null>(null)
const filterStatus = ref<string | null>(null)
const page = ref(1)
const tasks = ref<DeployAppTaskItem[]>([])
const total = ref(0)
const loading = ref(false)
const loadError = ref<string | null>(null)
const detail = ref<DeployAppTaskDetail | null>(null)
const detailLoading = ref(false)
const showOutput = ref(false)
let detailSeq = 0
let listSeq = 0
let pollTimer: ReturnType<typeof setInterval> | null = null
/** 上一轮列表里处于在途的任务 id（用于检测终态跃迁） */
let prevInFlight = new Set<number>()
/** 当前详情上一轮是否在途 */
let prevDetailInFlight = false

const actionOptions = computed<SelectOption[]>(() => [
  { label: t('全部'), value: '' },
  { label: t('升级'), value: 'upgrade' },
  { label: t('备份'), value: 'backup' }
])
const statusOptions = computed<SelectOption[]>(() => [
  { label: t('全部'), value: '' },
  { label: t('等待中'), value: 'pending' },
  { label: t('执行中'), value: 'running' },
  { label: t('成功'), value: 'succeeded' },
  { label: t('失败'), value: 'failed' }
])

function isInFlight(status: string): boolean {
  return status === 'pending' || status === 'running'
}

function stopPoll(): void {
  if (pollTimer !== null) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

function syncPoll(): void {
  const listRunning = tasks.value.some((task) => isInFlight(task.status))
  const detailRunning = detail.value !== null && isInFlight(detail.value.status)
  if (!show.value || (!listRunning && !detailRunning)) {
    stopPoll()
    return
  }
  if (pollTimer !== null) return
  pollTimer = setInterval(() => {
    if (!show.value) {
      stopPoll()
      return
    }
    if (detail.value !== null && isInFlight(detail.value.status)) {
      void loadDetail(detail.value.id, true)
    }
    if (tasks.value.some((task) => isInFlight(task.status))) {
      void loadTasks(page.value, true)
    }
  }, 5000)
}

async function loadTasks(targetPage = 1, background = false): Promise<void> {
  const seq = ++listSeq
  page.value = targetPage
  if (!background) {
    loading.value = true
    loadError.value = null
  }
  try {
    const data = await deployAppTaskList({
      project: filterProject.value.trim() === '' ? undefined : filterProject.value.trim(),
      action: filterAction.value ?? undefined,
      status: filterStatus.value ?? undefined,
      page: targetPage,
      pageSize: PAGE_SIZE
    })
    if (seq !== listSeq) return
    tasks.value = data.items ?? []
    total.value = data.total ?? 0
    const nextInFlight = new Set(
      tasks.value.filter((task) => isInFlight(task.status)).map((task) => task.id)
    )
    const settled = [...prevInFlight].some((id) => !nextInFlight.has(id))
    prevInFlight = nextInFlight
    if (settled) emit('app-changed')
  } catch (e) {
    if (seq !== listSeq) return
    if (!background) {
      tasks.value = []
      total.value = 0
      loadError.value = deployErrorText(e)
    }
    stopPoll()
  } finally {
    if (!background && seq === listSeq) loading.value = false
    syncPoll()
  }
}

async function loadDetail(taskId: number, background = false): Promise<void> {
  const seq = ++detailSeq
  if (!background) detailLoading.value = true
  try {
    const data = await deployAppTaskDetail(taskId)
    if (seq !== detailSeq) return
    const wasInFlight = prevDetailInFlight
    const nowInFlight = isInFlight(data.status)
    detail.value = data
    prevDetailInFlight = nowInFlight
    if (wasInFlight && !nowInFlight) {
      emit('app-changed')
      void loadTasks(page.value, true)
    }
  } catch (e) {
    if (seq !== detailSeq) return
    if (!background) {
      message.error(deployErrorText(e))
      detail.value = null
    }
  } finally {
    if (!background && seq === detailSeq) detailLoading.value = false
    syncPoll()
  }
}

function openDetail(task: DeployAppTaskItem): void {
  showOutput.value = false
  prevDetailInFlight = false
  void loadDetail(task.id)
}

function resetState(): void {
  listSeq += 1
  detailSeq += 1
  stopPoll()
  tasks.value = []
  total.value = 0
  loading.value = false
  loadError.value = null
  detail.value = null
  detailLoading.value = false
  showOutput.value = false
  page.value = 1
  prevInFlight = new Set<number>()
  prevDetailInFlight = false
}

watch(
  () => show.value,
  (open) => {
    if (!open) {
      resetState()
      return
    }
    resetState()
    filterProject.value = props.project ?? ''
    filterAction.value = null
    filterStatus.value = null
    void loadTasks(1).then(() => {
      const focus = props.focusTaskId
      if (focus != null) void loadDetail(focus)
    })
  }
)

watch([filterProject, filterAction, filterStatus], () => {
  if (!show.value) return
  detail.value = null
  prevDetailInFlight = false
  void loadTasks(1)
})

function onPageChange(next: number): void {
  void loadTasks(next)
}

onUnmounted(() => {
  stopPoll()
})

const MONO = { fontFamily: 'var(--dg-font-mono)' }

const columns = computed<DataTableColumns<DeployAppTaskItem>>(() => [
  { title: t('应用'), key: 'project', minWidth: 150, render: (row) => h('span', { style: MONO }, row.project) },
  {
    title: t('动作'),
    key: 'action',
    width: 90,
    render: (row) => deployTaskActionItem(row.action).label
  },
  {
    title: t('状态'),
    key: 'status',
    width: 100,
    render: (row) => {
      const item = deployTaskStatusItem(row.status)
      return h(NTag, { type: item.tag, size: 'small', bordered: false }, { default: () => item.label })
    }
  },
  { title: t('发起人'), key: 'requestedBy', width: 100 },
  {
    title: t('发起时间'),
    key: 'createdAt',
    width: 170,
    render: (row) => formatDateTime(row.createdAt)
  },
  {
    title: t('耗时'),
    key: 'durationMs',
    width: 90,
    render: (row) => formatDurationMs(row.durationMs)
  },
  {
    title: t('操作'),
    key: 'actions',
    width: 80,
    render: (row) =>
      h(
        NButton,
        { size: 'small', text: true, type: 'primary', onClick: () => openDetail(row) },
        { default: () => t('详情') }
      )
  }
])

const detailReason = computed(() =>
  detail.value === null ? '' : deployTaskReasonText(detail.value)
)
</script>

<template>
  <n-drawer v-model:show="show" :width="880" placement="right">
    <n-drawer-content :title="t('任务记录')" closable>
      <div class="filters">
        <n-input
          v-model:value="filterProject"
          size="small"
          clearable
          class="filter-project"
          :placeholder="t('应用（空=全部）')"
        />
        <n-select
          v-model:value="filterAction"
          size="small"
          class="filter"
          :options="actionOptions"
          :placeholder="t('动作')"
        />
        <n-select
          v-model:value="filterStatus"
          size="small"
          class="filter"
          :options="statusOptions"
          :placeholder="t('状态')"
        />
        <n-button size="small" :loading="loading" @click="loadTasks(page)">{{ t('刷新') }}</n-button>
      </div>

      <n-alert v-if="loadError !== null" type="error">
        {{ loadError }}
        <n-button size="tiny" @click="loadTasks(page)">{{ t('重试') }}</n-button>
      </n-alert>
      <template v-else>
        <n-data-table
          :columns="columns"
          :data="tasks"
          :loading="loading"
          :row-key="(row: DeployAppTaskItem) => row.id"
          size="small"
          :bordered="false"
          :max-height="260"
        >
          <template #empty>
            <n-empty v-if="!loading" :description="t('暂无任务')" />
          </template>
        </n-data-table>
        <div v-if="total > PAGE_SIZE" class="pager">
          <n-pagination
            :page="page"
            :page-size="PAGE_SIZE"
            :item-count="total"
            @update:page="onPageChange"
          />
        </div>
      </template>

      <n-divider>{{ t('任务详情') }}</n-divider>
      <n-spin :show="detailLoading && detail === null">
        <template v-if="detail !== null">
          <n-descriptions :column="2" label-placement="left" size="small" bordered>
            <n-descriptions-item :label="t('应用')">
              <span class="mono">{{ detail.project }}</span>
            </n-descriptions-item>
            <n-descriptions-item :label="t('动作')">
              {{ deployTaskActionItem(detail.action).label }}
            </n-descriptions-item>
            <n-descriptions-item :label="t('状态')">
              <n-tag
                :type="deployTaskStatusItem(detail.status).tag"
                size="small"
                :bordered="false"
              >
                {{ deployTaskStatusItem(detail.status).label }}
              </n-tag>
            </n-descriptions-item>
            <n-descriptions-item label="ID">#{{ detail.id }}</n-descriptions-item>
            <n-descriptions-item :label="t('发起人')">{{ detail.requestedBy }}</n-descriptions-item>
            <n-descriptions-item :label="t('耗时')">
              {{ formatDurationMs(detail.durationMs) }}
            </n-descriptions-item>
            <n-descriptions-item :label="t('发起时间')">
              {{ formatDateTime(detail.createdAt) }}
            </n-descriptions-item>
            <n-descriptions-item :label="t('结束时间')">
              {{ formatDateTime(detail.finishedAt) }}
            </n-descriptions-item>
          </n-descriptions>

          <n-alert
            v-if="detail.status === 'failed' || detailReason !== ''"
            type="error"
            :title="t('失败原因')"
            class="detail-alert"
          >
            {{ detailReason || t('服务端未返回原因') }}
          </n-alert>

          <div v-if="detail.backup !== undefined" class="backup-box">
            <div class="backup-head">{{ t('关联备份') }}</div>
            <div class="backup-row">
              <span class="mono">{{ detail.backup.fileName }}</span>
              <span class="hint">{{ detail.backup.sizeBytes }} B</span>
              <n-button
                size="tiny"
                @click="emit('open-backups', { project: detail.project, backupId: detail.backup.backupId })"
              >
                {{ t('查看备份记录') }}
              </n-button>
            </div>
          </div>

          <div class="tail-head">
            <span>{{ t('输出尾部') }}</span>
            <n-button text size="tiny" @click="showOutput = !showOutput">
              {{ showOutput ? t('收起输出') : t('查看输出') }}
            </n-button>
          </div>
          <pre v-if="showOutput" class="tail">{{ detail.outputTail || t('（暂无输出）') }}</pre>
          <div class="detail-actions">
            <n-button size="small" :loading="detailLoading" @click="loadDetail(detail.id)">
              {{ t('刷新详情') }}
            </n-button>
          </div>
        </template>
        <n-empty v-else :description="t('点击列表行「详情」查看任务')" size="small" />
      </n-spin>
    </n-drawer-content>
  </n-drawer>
</template>

<style scoped>
.filters {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 12px;
}
.filter-project {
  width: 180px;
}
.filter {
  width: 120px;
}
.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 10px;
}
.detail-alert {
  margin-top: 12px;
}
.backup-box {
  margin-top: 12px;
  padding: 10px 12px;
  border: 1px solid var(--dg-line);
  border-radius: 8px;
  background: var(--dg-surface-2);
}
.backup-head {
  font-size: 12px;
  color: var(--dg-text-3);
  margin-bottom: 6px;
}
.backup-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}
.tail-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 12px 0 6px;
  font-size: 12px;
  color: var(--dg-text-3);
}
.tail {
  margin: 0;
  padding: 10px 12px;
  border-radius: 8px;
  border: 1px solid var(--dg-line);
  background: var(--dg-surface-2);
  font-family: var(--dg-font-mono);
  font-size: 12px;
  line-height: 1.55;
  max-height: 260px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-all;
}
.detail-actions {
  margin-top: 8px;
}
.mono {
  font-family: var(--dg-font-mono);
  font-size: 12px;
}
.hint {
  font-size: 12px;
  color: var(--dg-text-3);
}
</style>
