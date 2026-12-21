<script setup lang="ts">
import { computed, h, ref } from 'vue'
import { NButton, NPopconfirm, useMessage, type DataTableColumns } from 'naive-ui'
import { ApiError } from '@/api/http'
import { signalProcess } from '@/api/monitoring'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import {
  canAdjustPriority,
  canKillProcess,
  type ProcessItem,
  type ProcessSignalName
} from '@/types/monitoring'
import { formatBytes, formatPercent } from '@/utils/format'
import ProcessPriorityModal from './ProcessPriorityModal.vue'

/**
 * Card C TOP 进程：数据随快照同源同响应刷新（不同步二次请求）；
 * 无分页、无排序控件（服务端已排序）。
 * v1.3：条数选择 10/25/50，前端切片，不新增请求。
 * v0.8：管理员可结束或强制结束。只读账号不渲染操作列。
 * 确认框写明进程名和 PID。信号请求走 POST /monitoring/process/signal。
 * v0.8.1（PageSpec v1.5 Card C-1）：+「优先级」列（nice，null → —）；操作列前置「调整优先级」
 * （Modal 即确认）；三类操作分别受行级 canSetPriority / canKill 驱动——字段缺失按可操作（v1.5 前
 * 后端不下发，行为不变），显式 false 才隐藏对应按钮。
 */
const props = withDefaults(defineProps<{ processes: ProcessItem[] | null; limit?: number }>(), {
  limit: 10
})

const authStore = useAuthStore()
const message = useMessage()
const pendingPid = ref<number | null>(null)
/** 「调整优先级」目标行（Modal 的 pid / 名称 / 当前 nice 取数源） */
const priorityTarget = ref<ProcessItem | null>(null)
const priorityOpen = ref(false)

function openPriority(row: ProcessItem): void {
  priorityTarget.value = row
  priorityOpen.value = true
}

const ROW_OPTIONS = computed(() => [
  { label: t('10 行'), value: 10 },
  { label: t('25 行'), value: 25 },
  { label: t('50 行'), value: 50 }
])
const rowCount = ref(10)

const rows = computed<ProcessItem[]>(() => (props.processes ?? []).slice(0, rowCount.value))

function processLabel(row: ProcessItem): string {
  const name = row.name.trim()
  return name !== '' ? name : t('未命名')
}

function confirmText(row: ProcessItem, signal: ProcessSignalName): string {
  const label = t('{name}（PID {pid}）', { name: processLabel(row), pid: row.pid })
  if (signal === 'kill') {
    return t('强制结束进程 {label}？进程会立刻退出，未保存的数据会丢失。', { label })
  }
  return t('结束进程 {label}？进程会收到终止信号，可以自己收尾后退出。', { label })
}

async function onSignal(row: ProcessItem, signal: ProcessSignalName): Promise<void> {
  if (pendingPid.value !== null) return
  pendingPid.value = row.pid
  try {
    await signalProcess({ pid: row.pid, signal })
    message.success(signal === 'kill' ? t('已强制结束进程') : t('已发送结束信号'))
  } catch (err) {
    message.error(err instanceof ApiError ? err.message : t('结束进程失败'))
  } finally {
    pendingPid.value = null
  }
}

const columns = computed<DataTableColumns<ProcessItem>>(() => {
  const busy = pendingPid.value !== null
  const cols: DataTableColumns<ProcessItem> = [
    { title: 'PID', key: 'pid', width: 90 },
    { title: t('进程名'), key: 'name', ellipsis: { tooltip: true } },
    {
      title: 'CPU %',
      key: 'cpuPercent',
      width: 84,
      align: 'right',
      render: (row) => formatPercent(row.cpuPercent)
    },
    {
      title: t('内存'),
      key: 'memBytes',
      width: 96,
      align: 'right',
      render: (row) => formatBytes(row.memBytes)
    },
    {
      // v1.5：优先级列（nice 值；后端未下发或不可读 → —）
      title: t('优先级'),
      key: 'nice',
      width: 72,
      align: 'right',
      render: (row) => (row.nice === null || row.nice === undefined ? '—' : String(row.nice))
    }
  ]
  if (authStore.isAdmin) {
    cols.push({
      title: t('操作'),
      key: 'actions',
      width: 248,
      render: (row) =>
        h('div', { class: 'row-actions' }, [
          ...(canAdjustPriority(row)
            ? [
                h(
                  NButton,
                  { size: 'tiny', disabled: busy, onClick: () => openPriority(row) },
                  { default: () => t('调整优先级') }
                )
              ]
            : []),
          ...(canKillProcess(row)
            ? [
                h(
                  NPopconfirm,
                  { onPositiveClick: () => onSignal(row, 'term') },
                  {
                    trigger: () =>
                      h(
                        NButton,
                        { size: 'tiny', disabled: busy },
                        { default: () => t('结束') }
                      ),
                    default: () => confirmText(row, 'term')
                  }
                ),
                h(
                  NPopconfirm,
                  { onPositiveClick: () => onSignal(row, 'kill') },
                  {
                    trigger: () =>
                      h(
                        NButton,
                        { size: 'tiny', type: 'error', quaternary: true, disabled: busy },
                        { default: () => t('强制结束') }
                      ),
                    default: () => confirmText(row, 'kill')
                  }
                )
              ]
            : [])
        ])
    })
  }
  return cols
})
</script>

<template>
  <n-card size="small">
    <template #header>
      <div class="head">
        <span>{{ t('TOP 进程') }}</span>
        <n-select
          v-model:value="rowCount"
          class="rows-select"
          size="tiny"
          :options="ROW_OPTIONS"
          :show-arrow="true"
        />
      </div>
    </template>
    <n-data-table
      :columns="columns"
      :data="rows"
      :pagination="false"
      :bordered="false"
      size="small"
    />
    <process-priority-modal
      v-if="authStore.isAdmin"
      v-model:show="priorityOpen"
      :pid="priorityTarget?.pid ?? null"
      :name="priorityTarget ? processLabel(priorityTarget) : ''"
      :current-nice="priorityTarget?.nice ?? null"
    />
  </n-card>
</template>

<style scoped>
.head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.rows-select {
  width: 88px;
}
:deep(.row-actions) {
  display: flex;
  gap: 8px;
}
</style>
