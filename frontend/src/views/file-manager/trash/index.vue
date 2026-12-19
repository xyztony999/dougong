<script setup lang="ts">
/**
 * 回收站列表页（PageSpec 第 4A 节，路由 /files/trash）。
 * admin 全功能（还原/清空强警告）；readonly 子集——仅浏览（无清空按钮、无操作列，负空间）。
 * 无排序（deleted_at 倒序服务端固定 D-03）、无分页（全量）、无选择列（还原逐行/清空全站）；
 * trash/list 无 generatedAt——不渲染投影时刻（api 4.1.4，不虚构字段）；
 * v1.2「来源」列（api v1.2 +source/+sourceRef，PageSpec 4A.2）：两角色可见，还原前辨认条目来自
 * 文件管理还是站点管理（站点域名随列呈现）；来源条目还原/清空与其他条目同流程、不按来源筛选；
 * 还原 FILE_005 → 冲突决策（无「跳过全部」，api D-07）；purge=NModal 强警告终局销毁（R-17 两级确认口径）。
 */
import { computed, h, onMounted, onUnmounted, ref } from 'vue'
import { useMessage } from 'naive-ui'
import { NButton, NIcon } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { trashCleanupGet, trashCleanupUpdate, trashPurge, trashRestore } from '@/api/file'
import { useAuthStore } from '@/stores/auth'
import { useTrashStore } from '@/stores/trash'
import { isConflictList, trashSourceText } from '@/types/file'
import type { TrashEntryType, TrashItem } from '@/types/file'
import { formatBytes, formatDateTime } from '@/utils/format'
import { fileActionError } from '../errors'
import { trashCleanupDaysError, trashCleanupSummary } from '../trash-cleanup-text'
import { entryIcon } from '../icons'
import type { ConflictPayload } from '../components/ConflictModal.vue'
import ConflictModal from '../components/ConflictModal.vue'

const store = useTrashStore()
const authStore = useAuthStore()
const message = useMessage()

/** ---- 还原（4A.3：在站条目恒可还原；冲突走 4.4.8 决策非轻确认） ---- */

const pendingConflict = ref<ConflictPayload | null>(null)

async function runRestore(item: TrashItem, onConflict: 'ask' | 'overwrite'): Promise<void> {
  store.setInFlight(item.id)
  try {
    const data = await trashRestore(item.id, onConflict)
    message.success(t('已还原至 {path}', { path: data.originalPath }))
    await store.loadList()
  } catch (e) {
    if (e instanceof ApiError && e.is('FILE_005') && isConflictList(e.data)) {
      // 还原场景：覆盖全部/取消——无「跳过全部」（api D-07）
      pendingConflict.value = {
        conflicts: e.data,
        allowSkip: false,
        // 还原决策通道仅 overwrite（D-07）；「取消」=不重发即放弃
        retry: async (_strategy) => {
          await runRestore(item, 'overwrite')
        }
      }
      return
    }
    if (e instanceof ApiError) {
      const info = fileActionError(e)
      if (info !== null) {
        if (info.level === 'warning') message.warning(info.text)
        else message.error(info.text)
        if (info.refreshAfter) await store.loadList()
      }
    }
  } finally {
    store.releaseInFlight(item.id)
  }
}

function onRestore(item: TrashItem): void {
  void runRestore(item, 'ask')
}

async function onConflictDecide(): Promise<void> {
  const payload = pendingConflict.value
  pendingConflict.value = null
  if (payload === null) return
  try {
    await payload.retry('overwrite')
  } catch {
    // runRestore 内部已分流提示
  }
}

/** ---- 清空（4A.1：NModal 强警告——终局销毁不可还原；空站禁用避免无意义请求） ---- */

const purgeConfirmShow = ref(false)
const purging = ref(false)

const purgeDisabled = computed(() => store.total === 0)

async function onPurge(): Promise<void> {
  purging.value = true
  try {
    const data = await trashPurge()
    message.success(t('已清空 {count} 条', { count: data.purgedCount }))
    purgeConfirmShow.value = false
    await store.loadList()
  } catch (e) {
    if (e instanceof ApiError) {
      const info = fileActionError(e)
      if (info !== null) {
        if (info.level === 'warning') message.warning(info.text)
        else message.error(info.text)
      }
    }
  } finally {
    purging.value = false
  }
}

/** ---- 表格列（4A.2：原路径只读无动作；id 不渲染；类型两值内联域） ---- */

function trashTypeLabel(entryType: TrashEntryType): string {
  return entryType === 'file' ? t('文件') : t('目录')
}

const columns = computed<DataTableColumns<TrashItem>>(() => {
  const base: DataTableColumns<TrashItem> = [
    {
      title: t('原路径'),
      key: 'originalPath',
      width: 360,
      fixed: 'left',
      // 只读展示、点击无动作——原路径当前存在与否未知，不做导航跳转（4A.2）
      render: (row) => {
        const icon = entryIcon('', row.entryType)
        return h(
          'span',
          { style: { display: 'inline-flex', alignItems: 'center', gap: '6px', minWidth: 0 } },
          [
            h(NIcon, { component: icon.icon, color: icon.color, size: 16 }),
            h('span', { style: { overflow: 'hidden', textOverflow: 'ellipsis' } }, row.originalPath)
          ]
        )
      }
    },
    {
      title: t('类型'),
      key: 'entryType',
      width: 100,
      render: (row) => trashTypeLabel(row.entryType)
    },
    {
      title: t('大小'),
      key: 'size',
      width: 120,
      align: 'right',
      render: (row) => formatBytes(row.size) // 删除入站时快照（目录为累计值，api 4.1.1）
    },
    { title: t('删除人'), key: 'operatorName', width: 140 },
    {
      // 来源列（v1.2 D-19/PageSpec 4A.2：两角色可见——还原前辨认「这是删站点时留下的目录」；
      // file_manager 灰字「文件管理」、site_mgmt「站点管理 · {sourceRef}」、未登记编码原样显示）
      title: t('来源'),
      key: 'source',
      width: 170,
      render: (row) =>
        row.source === 'file_manager'
          ? h('span', { style: { opacity: '0.6' } }, trashSourceText(row.source, row.sourceRef))
          : trashSourceText(row.source, row.sourceRef)
    },
    { title: t('删除时间'), key: 'deletedAt', width: 180, render: (row) => formatDateTime(row.deletedAt) }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 120,
      fixed: 'right',
      render: (row) =>
        h(
          NButton,
          {
            size: 'small',
            secondary: true,
            disabled: store.isInFlight(row.id),
            onClick: () => onRestore(row)
          },
          { default: () => t('还原') }
        )
    })
  }
  return base
})

/** readonly 无 fixed:right 操作列（负空间；原路径列仍 fixed:left） */
const scrollX = computed(() => (authStore.isAdmin ? 1190 : 1070))

function rowKey(row: TrashItem): number {
  return row.id
}

const totalText = computed(() => t('共 {total} 条', { total: store.total }))

const purgeAlertText = computed(
  () =>
    t('清空回收站为终局销毁：全部 {total} 条条目将被永久删除，不可还原、不可恢复。确认清空？', {
      total: store.total
    })
)

/** ---- 自动清理（默认关；两角色可看，仅管理员可改） ---- */

const cleanupEnabled = ref(false)
const cleanupDays = ref<number | null>(7)
const cleanupSaving = ref(false)
const cleanupLoaded = ref(false)

const cleanupSummary = computed(() =>
  trashCleanupSummary(cleanupEnabled.value, cleanupDays.value ?? 0)
)

async function loadCleanup(): Promise<void> {
  try {
    const data = await trashCleanupGet()
    cleanupEnabled.value = data.enabled
    cleanupDays.value = data.retainDays
    cleanupLoaded.value = true
  } catch (e) {
    if (e instanceof ApiError) {
      const info = fileActionError(e)
      if (info !== null) message.error(info.text)
    }
  }
}

async function onSaveCleanup(): Promise<void> {
  const daysError = trashCleanupDaysError(cleanupDays.value)
  if (daysError !== null) {
    message.warning(daysError)
    return
  }
  cleanupSaving.value = true
  try {
    const data = await trashCleanupUpdate(cleanupEnabled.value, cleanupDays.value ?? 0)
    cleanupEnabled.value = data.enabled
    cleanupDays.value = data.retainDays
    message.success(t('已保存自动清理设置'))
  } catch (e) {
    if (e instanceof ApiError) {
      const info = fileActionError(e)
      if (info !== null) {
        if (info.level === 'warning') message.warning(info.text)
        else message.error(info.text)
      }
    }
  } finally {
    cleanupSaving.value = false
  }
}

/** 进入页面拉取（trash 页同构刷新纪律）；离开清理在途态 */
onMounted(() => {
  void store.loadList()
  void loadCleanup()
})

onUnmounted(() => {
  store.resetView()
})
</script>

<template>
  <div class="page">
    <n-card size="small" :title="t('回收站')">
      <template #header-extra>
        <span class="meta">{{ totalText }}</span>
      </template>
      <div v-if="cleanupLoaded" class="cleanup">
        <span class="cleanup-text">{{ cleanupSummary }}</span>
        <template v-if="authStore.isAdmin">
          <span class="cleanup-label">{{ t('开启自动清理') }}</span>
          <n-switch v-model:value="cleanupEnabled" size="small" />
          <span class="cleanup-label">{{ t('保留天数') }}</span>
          <n-input-number
            v-model:value="cleanupDays"
            :min="1"
            :max="90"
            :precision="0"
            size="small"
            class="days"
          />
          <n-button size="small" :loading="cleanupSaving" @click="onSaveCleanup">{{ t('保存') }}</n-button>
        </template>
      </div>
      <div class="toolbar">
        <n-button size="small" :loading="store.listLoading" @click="store.loadList()">{{ t('刷新') }}</n-button>
        <n-button
          v-if="authStore.isAdmin"
          size="small"
          type="error"
          ghost
          :disabled="purgeDisabled"
          @click="purgeConfirmShow = true"
        >
          {{ t('清空') }}
        </n-button>
      </div>
      <!-- 孤儿对账剔除事实（data.warning，A-F11/PRD N2——服务端完整文案直接呈现，W1 修复） -->
      <n-alert v-if="store.listWarning !== null" type="warning" :bordered="false" class="warning">
        {{ store.listWarning }}
      </n-alert>
      <n-data-table
        class="table"
        :columns="columns"
        :data="store.items"
        :loading="store.listLoading"
        :scroll-x="scrollX"
        :row-key="rowKey"
      >
        <template #empty>
          <n-empty :description="t('回收站为空')" class="empty" />
        </template>
      </n-data-table>
    </n-card>

    <!-- 清空强警告（4A.1：终局销毁——红字「不可还原」+ 条数明示；取消不请求） -->
    <n-modal
      v-model:show="purgeConfirmShow"
      preset="dialog"
      type="error"
      :title="t('清空回收站')"
      :positive-text="t('确认清空')"
      :negative-text="t('取消')"
      :loading="purging"
      @positive-click="onPurge"
    >
      <div class="purge-body">{{ purgeAlertText }}</div>
      <div class="purge-strong">{{ t('此操作不可还原、不可恢复。') }}</div>
    </n-modal>

    <!-- FILE_005 冲突决策（还原：覆盖全部/取消——无跳过，api D-07） -->
    <conflict-modal :payload="pendingConflict" @decide="onConflictDecide" @cancel="pendingConflict = null" />
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.cleanup {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 12px;
}
.cleanup-text {
  font-size: 13px;
  line-height: 1.6;
}
.cleanup-label {
  font-size: 13px;
}
.days {
  width: 120px;
}
.toolbar {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 12px;
}
.warning {
  margin-bottom: 12px;
}
.meta {
  font-size: 12px;
  opacity: 0.6;
}
.table {
  flex: 1;
}
.empty {
  padding: 32px 0;
}
.purge-body {
  font-size: 13px;
}
.purge-strong {
  margin-top: 8px;
  font-size: 13px;
  font-weight: 600;
  color: crimson;
}
</style>
