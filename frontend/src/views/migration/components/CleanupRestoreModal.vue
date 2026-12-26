<script setup lang="ts">
/**
 * 恢复确认弹层（PageSpec migration 4.5.2，宽 620；admin 专属）：
 * 触发 = 任务详情（action==='cleanup' 且 rollbackable===true）「恢复宝塔残留…」或清理记录行
 * 「恢复宝塔残留…」。打开前调用 migrationTaskDetail(taskId) 读取 cleanupManifest
 * （若为 null 或加载失败 → 展示 MIG_020 处理与「刷新」）。
 * 内容：说明 NAlert info + 清单摘要（quarantineDir / cleanedAt / operator / 共 n 项）+
 * 待恢复条目表（带勾选，默认全选；至少保留 1 项才可提交）+ 冲突说明 NAlert warning +
 * 取消 / 确认恢复（primary，loading 防重）→ migrationCleanupRestore({taskId, itemIds?})
 * （全选时不传 itemIds（缺省=全部）；部分选择时传选中 itemId 数组）。
 * 成功：关闭、toast「恢复任务 #{taskId} 已创建」、打开新任务详情（响应 taskId）；重拉任务列表与当前页签数据。
 * 失败分流：MIG_020 / MIG_021（可附 data.itemId 高亮对应行）/ MIG_006 / MIG_004 / MIG_001 / MIG_023。
 */
import { computed, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { migrationCleanupRestore } from '@/api/migration'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { useMigrationStore } from '@/stores/migration'
import type { MigrationCleanupManifest, MigrationCleanupManifestEntry } from '@/types/migration'
import { migErrorText, migItemIdOf, migReasonOf, migTaskIdOf } from '@/types/migration'
import { formatDateTime } from '@/utils/format'
import { buildRestoreEntryColumns } from '../migrationColumns'

const props = defineProps<{ taskId: number }>()

const emit = defineEmits<{
  created: [taskId: number]
  viewTask: [taskId: number]
  refresh: []
  reload: []
}>()

const show = defineModel<boolean>('show', { default: false })

const store = useMigrationStore()
const message = useMessage()

const loading = ref(false)
const manifest = ref<MigrationCleanupManifest | null>(null)
const loadError = ref<string | null>(null)
const selectedIds = ref<string[]>([])
const saving = ref(false)
const submitError = ref<string | null>(null)
const conflictItemId = ref<string | null>(null)
const inFlightTaskId = ref<number | null>(null)

const canSubmit = computed(() => manifest.value !== null && selectedIds.value.length > 0)

function reset(): void {
  manifest.value = null
  loadError.value = null
  selectedIds.value = []
  submitError.value = null
  conflictItemId.value = null
  inFlightTaskId.value = null
}

async function loadManifest(): Promise<void> {
  loading.value = true
  loadError.value = null
  manifest.value = null
  try {
    const detail = await store.fetchTaskDetailOnce(props.taskId)
    if (detail.cleanupManifest === null) {
      loadError.value = t('隔离目录或清理清单不可用，无法恢复')
      return
    }
    manifest.value = detail.cleanupManifest
    selectedIds.value = detail.cleanupManifest.entries.map((en) => en.itemId)
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('MIG_023')) {
        store.noteError(e)
        show.value = false
        emit('reload')
        return
      }
      const reason = migReasonOf(e.data)
      loadError.value = reason !== null ? `${e.message}：${reason}` : e.message
    } else {
      loadError.value = t('隔离目录或清理清单不可用，无法恢复')
    }
  } finally {
    loading.value = false
  }
}

watch(show, (v) => {
  if (v) {
    reset()
    void loadManifest()
  }
})

function isSelected(itemId: string): boolean {
  return selectedIds.value.includes(itemId)
}

function toggle(itemId: string, checked: boolean): void {
  if (checked) {
    if (!selectedIds.value.includes(itemId)) selectedIds.value = [...selectedIds.value, itemId]
  } else {
    selectedIds.value = selectedIds.value.filter((id) => id !== itemId)
  }
}

function isConflict(itemId: string): boolean {
  return conflictItemId.value === itemId
}

const columns = computed<DataTableColumns<MigrationCleanupManifestEntry>>(() =>
  buildRestoreEntryColumns({ isSelected, toggle, conflict: isConflict })
)

async function onConfirm(): Promise<void> {
  if (saving.value || manifest.value === null || selectedIds.value.length === 0) return
  saving.value = true
  submitError.value = null
  conflictItemId.value = null
  inFlightTaskId.value = null
  try {
    const allSelected = selectedIds.value.length === manifest.value.entries.length
    const res = await migrationCleanupRestore({
      taskId: props.taskId,
      ...(allSelected ? {} : { itemIds: [...selectedIds.value] })
    })
    message.success(t('恢复任务 #{taskId} 已创建', { taskId: res.taskId }))
    show.value = false
    emit('created', res.taskId)
  } catch (e) {
    if (!(e instanceof ApiError)) {
      submitError.value = t('操作没有完成，请检查网络后重试')
      return
    }
    if (e.is('MIG_020')) {
      const reason = migReasonOf(e.data)
      submitError.value = reason !== null ? `${e.message}：${reason}` : e.message
      return
    }
    if (e.is('MIG_021')) {
      const reason = migReasonOf(e.data)
      submitError.value = reason !== null ? `${e.message}：${reason}` : e.message
      conflictItemId.value = migItemIdOf(e.data)
      return
    }
    if (e.is('MIG_006')) {
      const reason = migReasonOf(e.data)
      submitError.value = reason !== null ? `${e.message}：${reason}` : e.message
      emit('refresh')
      return
    }
    if (e.is('MIG_004')) {
      inFlightTaskId.value = migTaskIdOf(e.data)
      emit('refresh')
      return
    }
    if (e.is('MIG_001')) {
      submitError.value = migErrorText(e.code, e.data) ?? e.message
      return
    }
    if (e.is('MIG_023')) {
      store.noteError(e)
      show.value = false
      emit('reload')
      return
    }
    submitError.value = e.message
  } finally {
    saving.value = false
  }
}

function viewInFlight(): void {
  const id = inFlightTaskId.value
  if (id === null) return
  show.value = false
  emit('viewTask', id)
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="t('恢复宝塔残留')"
    style="width: 620px"
    :mask-closable="false"
  >
    <div class="mig-modal-body">
      <n-alert type="info">
        {{ t('将把这次清理移走的对象从隔离目录放回原位置，并按清理前的状态恢复面板服务的开机自启。清理前服务在运行的话，是否立即启动会如实说明，不会擅自改变运行状态。') }}
      </n-alert>

      <n-spin v-if="loading" size="medium" class="mig-spin" />

      <n-alert v-else-if="loadError !== null" type="error" :title="t('隔离目录或清理清单不可用，无法恢复')">
        <div>{{ loadError }}</div>
        <n-button size="small" style="margin-top: 8px" @click="loadManifest">{{ t('刷新') }}</n-button>
      </n-alert>

      <template v-else-if="manifest !== null">
        <div class="mig-manifest-summary">
          <div><span class="mig-lbl">{{ t('隔离目录') }}：</span><span class="mig-mono">{{ manifest.quarantineDir }}</span></div>
          <div><span class="mig-lbl">{{ t('清理时间') }}：</span>{{ formatDateTime(manifest.cleanedAt) }}</div>
          <div><span class="mig-lbl">{{ t('操作者') }}：</span>{{ manifest.operator }}</div>
          <div><span class="mig-lbl">{{ t('条目数') }}：</span>{{ t('共 {n} 项', { n: manifest.entries.length }) }}</div>
        </div>

        <div class="mig-table-wrap">
          <n-data-table
            :columns="columns"
            :data="manifest.entries"
            :row-key="(row: MigrationCleanupManifestEntry) => row.itemId"
            :row-props="(row: MigrationCleanupManifestEntry) => (isConflict(row.itemId) ? { class: 'mig-conflict-row' } : {})"
            :bordered="false"
            size="small"
            :max-height="240"
            :scroll-x="720"
          />
        </div>

        <n-alert type="warning">
          {{ t('如果原路径已经被占用或空间不足，恢复会被拒绝并说明，不会覆盖原有文件。') }}
        </n-alert>
      </template>

      <n-alert v-if="inFlightTaskId !== null" type="warning">
        {{ t('已有任务在进行中（任务 #{id}）', { id: inFlightTaskId }) }}
        <n-button text type="primary" size="small" style="margin-left: 8px" @click="viewInFlight">
          {{ t('查看任务') }}
        </n-button>
      </n-alert>

      <n-alert v-if="submitError !== null" type="error">{{ submitError }}</n-alert>
    </div>

    <template #footer>
      <div class="mig-modal-footer">
        <n-button :disabled="saving" @click="show = false">{{ t('取消') }}</n-button>
        <n-button type="primary" :loading="saving" :disabled="!canSubmit" @click="onConfirm">
          {{ t('确认恢复') }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.mig-modal-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.mig-spin {
  padding: 24px 0;
}
.mig-manifest-summary {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 13px;
}
.mig-lbl {
  opacity: 0.75;
}
.mig-mono {
  font-family: var(--dg-font-mono);
  word-break: break-all;
}
.mig-table-wrap {
  max-height: 240px;
  overflow: auto;
}
:deep(.mig-conflict-row td) {
  background-color: var(--dg-surface-2);
  box-shadow: inset 3px 0 0 var(--dg-stop);
}
.mig-modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
