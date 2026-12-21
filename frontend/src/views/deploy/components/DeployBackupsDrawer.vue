<script setup lang="ts">
/**
 * 备份记录抽屉（两角色可见；PageSpec app-mgmt v1.6 4.8 / api v1.8 D-27）。
 * 按应用筛选（行入口 project 非空）或全部（页头入口 project 为空）；数据源 deployAppBackups；
 * 列：文件名 / 大小 / 含数据 / 含数据库 / 状态（running blue / succeeded green / failed red）/
 * 创建时间 / 创建人 / 操作（「下载」「删除」仅 admin 渲染——readonly 负空间）。
 * running 5s 轮询终态即停（关闭/卸载清理）；空态「还没有备份」；失败 NAlert + 重试；
 * 下载遇 QD_017 → toast「备份文件已不存在，请刷新列表」；**无还原按钮**（面板内还原不做）。
 */
import { computed, h, onUnmounted, ref, watch } from 'vue'
import { NButton, NPopconfirm, NTag, useMessage } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import {
  deployAppBackupDelete,
  deployAppBackupDownload,
  deployAppBackups
} from '@/api/deploy'
import { ApiError } from '@/api/http'
import { useAuthStore } from '@/stores/auth'
import type { DeployBackupItem } from '@/types/deploy'
import { t } from '@/i18n'
import { formatDateTime } from '@/utils/format'
import {
  deployBackupSizeText,
  deployErrorText,
  deployTaskStatusItem
} from '../check'

const props = defineProps<{
  /** 空串=全部应用；非空=按该应用筛选 */
  project: string
  /** 写后定位的新记录高亮（可空） */
  focusBackupId?: number | null
}>()
const show = defineModel<boolean>('show', { default: false })

const auth = useAuthStore()
const message = useMessage()

const items = ref<DeployBackupItem[]>([])
const loading = ref(false)
const loadError = ref<string | null>(null)
const downloadingId = ref<number | null>(null)
const deletingId = ref<number | null>(null)
let requestSeq = 0
let pollTimer: ReturnType<typeof setInterval> | null = null

const title = computed(() =>
  props.project === ''
    ? t('备份记录')
    : t('备份记录 · {project}', { project: props.project })
)

function stopPoll(): void {
  if (pollTimer !== null) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

function hasRunning(): boolean {
  return items.value.some((it) => it.status === 'running')
}

function syncPoll(): void {
  if (!show.value || !hasRunning()) {
    stopPoll()
    return
  }
  if (pollTimer !== null) return
  pollTimer = setInterval(() => {
    if (!show.value) {
      stopPoll()
      return
    }
    void loadBackups(true)
  }, 5000)
}

async function loadBackups(background = false): Promise<void> {
  const seq = ++requestSeq
  if (!background) {
    loading.value = true
    loadError.value = null
  }
  try {
    const data = await deployAppBackups(props.project !== '' ? props.project : undefined)
    if (seq !== requestSeq) return
    items.value = data.items ?? []
    loadError.value = null
  } catch (e) {
    if (seq !== requestSeq) return
    if (!background) {
      items.value = []
      loadError.value = deployErrorText(e)
    }
    stopPoll()
  } finally {
    if (!background && seq === requestSeq) loading.value = false
    syncPoll()
  }
}

function resetState(): void {
  requestSeq += 1
  stopPoll()
  loading.value = false
  loadError.value = null
  items.value = []
  downloadingId.value = null
  deletingId.value = null
}

watch(
  () => [show.value, props.project] as const,
  ([open]) => {
    if (open) {
      resetState()
      void loadBackups()
    } else {
      resetState()
    }
  },
  { immediate: true }
)

onUnmounted(() => {
  stopPoll()
})

function fileNameOf(row: DeployBackupItem): string {
  return row.fileName !== '' ? row.fileName : t('（未知文件名）')
}

function saveBlob(blob: Blob, filename: string): void {
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.click()
  URL.revokeObjectURL(url)
}

async function download(row: DeployBackupItem): Promise<void> {
  if (!auth.isAdmin || downloadingId.value !== null) return
  downloadingId.value = row.id
  try {
    const { blob, filename } = await deployAppBackupDownload(row.id)
    saveBlob(blob, filename ?? fileNameOf(row))
  } catch (e) {
    if (e instanceof ApiError && e.is('QD_017')) {
      message.error(t('备份文件已不存在，请刷新列表'))
      void loadBackups()
    } else {
      message.error(deployErrorText(e))
    }
  } finally {
    downloadingId.value = null
  }
}

async function deleteBackup(row: DeployBackupItem): Promise<void> {
  if (!auth.isAdmin || deletingId.value !== null) return
  deletingId.value = row.id
  try {
    await deployAppBackupDelete(row.id)
    message.success(t('备份已删除'))
    await loadBackups()
  } catch (e) {
    if (e instanceof ApiError && e.is('QD_017')) {
      message.error(t('备份文件已不存在，请刷新列表'))
    } else {
      message.error(deployErrorText(e))
    }
    await loadBackups()
  } finally {
    deletingId.value = null
  }
}

const MONO = { fontFamily: 'var(--dg-font-mono)' }
const ROW_ACTIONS = { display: 'flex', alignItems: 'center', gap: '8px' } as const

const columns = computed<DataTableColumns<DeployBackupItem>>(() => {
  const cols: DataTableColumns<DeployBackupItem> = [
    {
      title: t('文件名'),
      key: 'fileName',
      minWidth: 220,
      ellipsis: { tooltip: true },
      render: (row) => h('span', { style: MONO }, fileNameOf(row))
    },
    {
      title: t('大小'),
      key: 'sizeBytes',
      width: 100,
      render: (row) => deployBackupSizeText(row.sizeBytes)
    },
    {
      title: t('含数据'),
      key: 'hasData',
      width: 80,
      render: (row) => (row.hasData ? t('是') : t('否'))
    },
    {
      title: t('含数据库'),
      key: 'hasDatabase',
      width: 90,
      render: (row) => (row.hasDatabase ? t('是') : t('否'))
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
    {
      title: t('创建时间'),
      key: 'createdAt',
      width: 170,
      render: (row) => formatDateTime(row.createdAt)
    },
    {
      title: t('创建人'),
      key: 'createdBy',
      width: 100
    }
  ]
  if (auth.isAdmin) {
    cols.push({
      title: t('操作'),
      key: 'actions',
      width: 150,
      fixed: 'right',
      render: (row) =>
        h('div', { style: ROW_ACTIONS }, [
          h(
            NButton,
            {
              size: 'small',
              loading: downloadingId.value === row.id,
              disabled: downloadingId.value !== null || deletingId.value !== null,
              onClick: () => void download(row)
            },
            { default: () => t('下载') }
          ),
          h(
            NPopconfirm,
            { onPositiveClick: () => void deleteBackup(row) },
            {
              trigger: () =>
                h(
                  NButton,
                  {
                    size: 'small',
                    type: 'error',
                    ghost: true,
                    loading: deletingId.value === row.id,
                    disabled: downloadingId.value !== null || deletingId.value !== null
                  },
                  { default: () => t('删除') }
                ),
              default: () => t('删除后归档文件不可恢复。确认删除这个备份？')
            }
          )
        ])
    })
  }
  return cols
})

function rowClassName(row: DeployBackupItem): string {
  return props.focusBackupId != null && row.id === props.focusBackupId ? 'backup-row-focus' : ''
}
</script>

<template>
  <n-drawer v-model:show="show" :width="880" placement="right">
    <n-drawer-content :title="title" closable>
      <div class="toolbar">
        <n-button size="small" :loading="loading" @click="loadBackups()">{{ t('刷新') }}</n-button>
        <span class="hint">{{ t('每个应用保留最近 5 份成功备份。') }}</span>
      </div>

      <n-alert v-if="loadError !== null" type="error">
        {{ loadError }}
        <n-button size="tiny" @click="loadBackups()">{{ t('重试') }}</n-button>
      </n-alert>
      <n-data-table
        v-else
        :columns="columns"
        :data="items"
        :loading="loading"
        :row-key="(row: DeployBackupItem) => row.id"
        :row-class-name="rowClassName"
        :bordered="false"
      >
        <template #empty>
          <n-empty v-if="!loading" :description="t('还没有备份')" />
        </template>
      </n-data-table>
      <p class="hint foot-hint">{{ t('备份文件不含任何密码。') }}</p>
    </n-drawer-content>
  </n-drawer>
</template>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}
.hint {
  font-size: 12px;
  color: var(--dg-text-3);
}
.foot-hint {
  margin-top: 12px;
}
:deep(.backup-row-focus) td {
  background-color: color-mix(in srgb, var(--dg-primary) 10%, transparent);
}
</style>
