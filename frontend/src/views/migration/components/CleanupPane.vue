<script setup lang="ts">
/**
 * 宝塔残留清理页签（PageSpec migration 4.5）：
 * 说明条 + 刷新（重拉 migrationCleanupPreview + migrationTaskList(action='cleanup')）+
 * 状态横幅（dependencyCheck.blocked → NAlert error + findings + 去迁移预览；
 * quarantineAvailable=false → NAlert error + quarantineReason；defaultKeep → NAlert info；
 * scannedAt；MIG_024/MIG_025 分别按扫描失败/隔离目录不可用呈现）+ 可清理清单表（admin 勾选列
 * 自定义 NCheckbox+NTooltip blockReason，仅 cleanable=true 可选；操作区 admin only「清理所选…」
 * disabled 条件 + 已选 n 项）+ 受保护对象折叠区 + 清理记录区块（admin：查看 / rollbackable →
 * 恢复宝塔残留…；readonly 仅查看）+ 清理强确认弹层 + 恢复确认弹层。
 * readonly 负空间：无勾选列、无「清理所选…」按钮与确认短语输入、无「恢复宝塔残留…」与恢复弹层。
 */
import { computed, onMounted, ref, watch } from 'vue'
import type { DataTableColumns } from 'naive-ui'
import { useAuthStore } from '@/stores/auth'
import { useMigrationStore } from '@/stores/migration'
import type { MigrationCleanupItem, MigrationInvalidItem, MigrationProtectedItem, MigrationTaskSummary } from '@/types/migration'
import { formatTime } from '@/utils/format'
import { t } from '@/i18n'
import {
  buildCleanupItemColumns,
  buildCleanupRecordColumns,
  findingLine,
  protectedItemColumns
} from '../migrationColumns'
import CleanupApplyModal from './CleanupApplyModal.vue'
import CleanupRestoreModal from './CleanupRestoreModal.vue'

const emit = defineEmits<{
  openTask: [taskId: number]
  gotoTasks: [taskId: number]
  gotoTab: [tab: 'preview']
}>()

const store = useMigrationStore()
const authStore = useAuthStore()
const canManage = computed(() => authStore.can('migration.manage'))

/* ---------------- 加载与刷新 ---------------- */

function load(): void {
  void store.loadCleanupPreview()
  void store.loadCleanupTasks()
}

function refreshAll(): void {
  selectedIds.value = []
  invalidItems.value = []
  load()
}

onMounted(() => {
  load()
})

watch(
  () => store.refreshEpoch,
  () => {
    selectedIds.value = []
    load()
  }
)

const data = computed(() => store.cleanupData)

const errorCode = computed(() => store.cleanupError?.code ?? '')
const errorText = computed(() => {
  const err = store.cleanupError
  if (err === null) return ''
  return err.reason !== null ? `${err.message}：${err.reason}` : err.message
})

/* ---------------- 勾选集（仅 admin；itemId 集合） ---------------- */

const selectedIds = ref<string[]>([])
const invalidItems = ref<MigrationInvalidItem[]>([])
const invalidIds = computed(() => new Set(invalidItems.value.map((it) => it.itemId)))

function isSelected(itemId: string): boolean {
  return selectedIds.value.includes(itemId)
}

function toggleSelected(itemId: string, checked: boolean): void {
  if (checked) {
    if (!selectedIds.value.includes(itemId)) selectedIds.value = [...selectedIds.value, itemId]
  } else {
    selectedIds.value = selectedIds.value.filter((id) => id !== itemId)
  }
}

function isInvalid(itemId: string): boolean {
  return invalidIds.value.has(itemId)
}

const selectedItems = computed<MigrationCleanupItem[]>(() => {
  if (data.value === null) return []
  return data.value.items.filter((it) => selectedIds.value.includes(it.itemId))
})

const blocked = computed(() => data.value?.dependencyCheck.blocked === true)
const quarantineUnavailable = computed(() => data.value?.quarantineAvailable === false)

const cleanDisabled = computed(
  () =>
    selectedIds.value.length === 0 ||
    blocked.value ||
    quarantineUnavailable.value ||
    store.inFlightTaskId !== null ||
    store.runningTaskId !== null ||
    store.platformUnsupported ||
    store.cleanupLoading
)

const columns = computed<DataTableColumns<MigrationCleanupItem>>(() =>
  buildCleanupItemColumns({
    canManage: canManage.value,
    isSelected,
    toggleSelected,
    invalid: isInvalid
  })
)

function rowProps(row: MigrationCleanupItem): Record<string, string> {
  return isInvalid(row.itemId) ? { class: 'mig-invalid-row' } : {}
}

const protectedCols = protectedItemColumns()

/* ---------------- 清理强确认弹层（admin only） ---------------- */

const applyModalShow = ref(false)

function gotoPreview(): void {
  emit('gotoTab', 'preview')
}

function onCleanClick(): void {
  if (!canManage.value || cleanDisabled.value) return
  // 只取当前仍存在且 cleanable 的已选（MIG_018 兜底由服务端）
  const valid = (data.value?.items ?? []).filter(
    (it) => selectedIds.value.includes(it.itemId) && it.cleanable
  )
  if (valid.length === 0) return
  selectedIds.value = valid.map((it) => it.itemId)
  applyModalShow.value = true
}

function onApplyCreated(taskId: number): void {
  selectedIds.value = []
  invalidItems.value = []
  void store.refreshAfterWrite()
  emit('gotoTasks', taskId)
}

function onApplyInvalid(items: MigrationInvalidItem[]): void {
  invalidItems.value = items
  selectedIds.value = []
  void store.loadCleanupPreview()
}

function onApplyBlocked(): void {
  void store.loadCleanupPreview()
}

function onApplyReload(): void {
  void store.loadCleanupPreview()
  void store.loadInFlight()
}

function onApplyRefresh(): void {
  void store.loadInFlight()
  void store.loadCleanupTasks()
}

function onViewTask(taskId: number): void {
  emit('openTask', taskId)
}

/* ---------------- 恢复确认弹层（admin only） ---------------- */

const restoreShow = ref(false)
const restoreTaskId = ref(0)

function onRestoreRow(row: MigrationTaskSummary): void {
  if (!canManage.value) return
  restoreTaskId.value = row.id
  restoreShow.value = true
}

function onRestoreCreated(taskId: number): void {
  void store.refreshAfterWrite()
  emit('openTask', taskId)
}

function onRestoreRefresh(): void {
  void store.loadCleanupTasks()
  void store.loadInFlight()
}

function onRestoreReload(): void {
  void store.loadCleanupPreview()
  void store.loadInFlight()
}

const recordColumns = computed<DataTableColumns<MigrationTaskSummary>>(() =>
  buildCleanupRecordColumns({
    canManage: canManage.value,
    onView: (id) => emit('openTask', id),
    onRestore: onRestoreRow
  })
)

// 受保护对象区块空数组不渲染（PageSpec 4.5）
const protectedItems = computed(() => data.value?.protectedItems ?? [])
const findings = computed(() => data.value?.dependencyCheck.findings ?? [])
</script>

<template>
  <div class="mig-pane">
    <!-- 说明条 + 刷新 -->
    <n-card size="small" class="mig-card">
      <div class="mig-toolbar">
        <n-alert type="info" class="mig-intro">
          {{ t('这里只清理宝塔面板自己的程序目录、服务、开机自启项和面板级计划任务。清理是把它们移动到面板数据目录下的隔离目录（不是删除），之后可以恢复；在用的服务、业务数据和站点根目录永远不清理。') }}
        </n-alert>
        <n-button size="small" :loading="store.cleanupLoading" @click="refreshAll">
          {{ t('刷新') }}
        </n-button>
      </div>
    </n-card>

    <!-- 预览加载错误：MIG_025 / MIG_024 分别呈现；MIG_023 页级；其余 NResult+重试 -->
    <template v-if="errorCode !== '' && errorCode !== 'MIG_023'">
      <n-alert
        v-if="errorCode === 'MIG_025'"
        type="error"
        :title="t('隔离目录不可用，不能清理')"
        class="mig-alert"
      >
        <div>{{ errorText }}</div>
        <n-button size="small" style="margin-top: 8px" @click="refreshAll">{{ t('刷新') }}</n-button>
      </n-alert>
      <n-alert
        v-else-if="errorCode === 'MIG_024'"
        type="error"
        :title="t('扫描失败')"
        class="mig-alert"
      >
        <div>{{ errorText }}</div>
        <n-button size="small" style="margin-top: 8px" @click="refreshAll">{{ t('重试') }}</n-button>
      </n-alert>
      <n-result
        v-else
        status="error"
        :title="t('残留清理预览加载失败')"
        :description="errorText"
      >
        <template #footer>
          <n-button @click="refreshAll">{{ t('重试') }}</n-button>
        </template>
      </n-result>
    </template>

    <template v-else-if="data !== null">
      <!-- 状态横幅（自上而下按条件渲染） -->
      <n-alert
        v-if="blocked"
        type="error"
        :title="t('有未迁移的依赖还在引用宝塔，暂时不能清理')"
        class="mig-alert"
      >
        <ul v-if="findings.length > 0" class="mig-findings">
          <li v-for="(finding, index) in findings" :key="index">{{ findingLine(finding) }}</li>
        </ul>
        <div class="mig-hint">{{ t('处理完这些依赖后回到本页点「刷新」。') }}</div>
        <n-button text type="primary" size="small" @click="gotoPreview">
          {{ t('去迁移预览') }}
        </n-button>
      </n-alert>

      <n-alert
        v-if="quarantineUnavailable"
        type="error"
        :title="t('隔离目录不可用，不能清理')"
        class="mig-alert"
      >
        {{ data.quarantineReason ?? t('隔离目录不可写或空间不足。') }}
      </n-alert>

      <n-alert v-if="data.defaultKeep" type="info" class="mig-alert">
        {{ t('默认保留宝塔残留：只有勾选项目并输入确认短语后才会执行清理。') }}
      </n-alert>

      <div class="mig-scan-line">{{ t('扫描于 {time}', { time: formatTime(data.scannedAt) }) }}</div>

      <!-- 可清理清单表 + 操作区 -->
      <n-card size="small" class="mig-card">
        <n-spin :show="store.cleanupLoading">
          <n-data-table
            :columns="columns"
            :data="data.items"
            :row-key="(row: MigrationCleanupItem) => row.itemId"
            :row-props="rowProps"
            :bordered="false"
            size="small"
            :scroll-x="1134"
          >
            <template #empty>
              <n-empty :description="t('没有可清理的宝塔残留。')" />
            </template>
          </n-data-table>
        </n-spin>
        <!-- 操作区（admin only；readonly 整区不渲染——负空间） -->
        <template v-if="canManage">
          <div class="mig-op-area">
            <span class="mig-selected-count">{{ t('已选 {n} 项', { n: selectedIds.length }) }}</span>
            <n-button
              type="error"
              size="small"
              :disabled="cleanDisabled"
              @click="onCleanClick"
            >
              {{ t('清理所选…') }}
            </n-button>
          </div>
        </template>
      </n-card>

      <!-- 受保护对象区块（protectedItems=[] 不渲染） -->
      <n-collapse v-if="protectedItems.length > 0" class="mig-block">
        <n-collapse-item :title="t('不会被清理的对象（{n}）', { n: protectedItems.length })" name="protected">
          <n-data-table
            :columns="protectedCols"
            :data="protectedItems"
            :row-key="(row: MigrationProtectedItem) => `${row.kind}:${row.path}`"
            :bordered="false"
            size="small"
          />
          <div class="mig-hint">
            {{ t('这些目录可能还被已接管的环境、站点或业务数据使用，清理不会触碰。') }}
          </div>
        </n-collapse-item>
      </n-collapse>

      <!-- 清理记录区块 -->
      <n-card size="small" :title="t('清理记录')" class="mig-card">
        <n-data-table
          :columns="recordColumns"
          :data="store.cleanupTasks"
          :loading="store.cleanupTasksLoading"
          :row-key="(row: MigrationTaskSummary) => row.id"
          :bordered="false"
          size="small"
          :scroll-x="940"
        >
          <template #empty>
            <n-empty :description="t('还没有清理任务。')" />
          </template>
        </n-data-table>
        <div class="mig-hint">
          {{ t('清理任务成功或部分成功后，只要隔离目录和清理清单还在，就可以在这里发起恢复。') }}
        </div>
      </n-card>
    </template>

    <!-- 清理强确认弹层 + 恢复确认弹层（admin only） -->
    <template v-if="canManage && data !== null">
      <CleanupApplyModal
        v-model:show="applyModalShow"
        :selected-items="selectedItems"
        :confirm-phrase="data.confirmPhrase"
        @created="onApplyCreated"
        @invalid="onApplyInvalid"
        @blocked="onApplyBlocked"
        @reload="onApplyReload"
        @refresh="onApplyRefresh"
        @view-task="onViewTask"
      />
      <CleanupRestoreModal
        v-model:show="restoreShow"
        :task-id="restoreTaskId"
        @created="onRestoreCreated"
        @view-task="onViewTask"
        @refresh="onRestoreRefresh"
        @reload="onRestoreReload"
      />
    </template>
  </div>
</template>

<style scoped>
.mig-pane {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 16px;
}
.mig-card {
  margin: 0;
}
.mig-alert {
  margin: 0;
}
.mig-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 12px;
}
.mig-intro {
  flex: 1;
}
.mig-hint {
  font-size: 12px;
  opacity: 0.75;
  margin-top: 4px;
}
.mig-scan-line {
  font-size: 12px;
  opacity: 0.75;
}
.mig-findings {
  margin: 4px 0;
  padding-left: 18px;
  font-size: 13px;
}
.mig-op-area {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  gap: 10px;
  margin-top: 10px;
}
.mig-selected-count {
  font-size: 12px;
  opacity: 0.75;
}
.mig-block {
  margin: 0;
}
:deep(.mig-invalid-row td) {
  background-color: var(--dg-surface-2);
  box-shadow: inset 3px 0 0 var(--dg-stop);
}
:deep(.mig-actions) {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
</style>
