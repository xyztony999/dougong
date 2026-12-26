<script setup lang="ts">
/**
 * 迁移预览页签（PageSpec migration 4.2）：
 * 来源状态条（sourceState 三态分流 + panelRunning chip + metadataNote）+ 概览统计与快照统计 +
 * 在途提示（runningTaskId）+ 筛选（category/feasibility/processed，变化即重拉并清勾选）+
 * 工具栏（重新扫描两角色 / 开始迁移… admin 专属）+ 迁移项表格（按 suggestedOrder 升序稳定排序；
 * admin 勾选列自定义 NCheckbox+NTooltip 禁用原因；MIG_003 不合规项高亮）+ 项详情 Drawer +
 * 开始迁移确认弹层（只打开弹层，按钮本身不发起请求）。
 * 空态三分流 / 加载中 NSpin（不显示过期数据）/ 加载失败 NResult+重试；MIG_023 页级由外层承载，
 * MIG_024 本页 NAlert+重试。readonly：无勾选列、无「已选」计数、无「开始迁移…」按钮（负空间）。
 */
import { computed, onMounted, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { useAuthStore } from '@/stores/auth'
import { useMigrationStore } from '@/stores/migration'
import type { MigrationInvalidItem, MigrationItem } from '@/types/migration'
import {
  runningStateTag,
  sortBySuggestedOrder,
  sourceStateAlertType
} from '@/types/migration'
import { formatTime } from '@/utils/format'
import { t } from '@/i18n'
import { buildPreviewColumns } from '../migrationColumns'
import { categoryOptions, feasibilityOptions, processedFromFilter, processedOptions } from '../migrationMeta'
import ItemDetailDrawer from './ItemDetailDrawer.vue'
import StartApplyModal from './StartApplyModal.vue'

const emit = defineEmits<{
  /** 打开任务详情 Drawer（页头在途横幅 / 在途提示「查看任务」/ 开始迁移成功后） */
  openTask: [taskId: number]
  /** 开始迁移成功：切到「任务台账」并打开新任务详情 */
  gotoTasks: [taskId: number]
}>()

const store = useMigrationStore()
const authStore = useAuthStore()
const message = useMessage()

/** 写权限与角色（admin 具备 migration.manage；readonly 无写入口） */
const canManage = computed(() => authStore.can('migration.manage'))

/* ---------------- 筛选（页面局部状态；变化即重拉并清勾选） ---------------- */

const category = ref('')
const feasibility = ref('')
const processed = ref('')

function currentQuery() {
  return {
    category: category.value === '' ? undefined : (category.value as MigrationItem['category']),
    feasibility: feasibility.value === '' ? undefined : (feasibility.value as MigrationItem['feasibility']),
    processed: processedFromFilter(processed.value)
  }
}

function load(): Promise<void> {
  return store.loadPreview(currentQuery())
}

function onFilterChange(): void {
  selectedIds.value = []
  invalidItems.value = []
  void load()
}

function onRescan(): void {
  selectedIds.value = []
  invalidItems.value = []
  void load()
}

/* ---------------- 勾选集（仅 admin 使用；itemId 集合） ---------------- */

const selectedIds = ref<string[]>([])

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

function selectDisabledReason(row: MigrationItem): string | null {
  if (row.feasibility === 'manual') return t('需人工处理，不能自动迁移')
  if (row.feasibility === 'unmigratable') return t('不可迁移')
  if (row.processed) return t('已处理：面板里已有对应登记，不会重复迁移')
  return null
}

/* ---------------- MIG_003 不合规项高亮 ---------------- */

const invalidItems = ref<MigrationInvalidItem[]>([])
const invalidMap = computed(() => {
  const map = new Map<string, MigrationInvalidItem>()
  for (const it of invalidItems.value) map.set(it.itemId, it)
  return map
})

function highlightedOf(itemId: string): MigrationInvalidItem | null {
  return invalidMap.value.get(itemId) ?? null
}

/* ---------------- 数据派生 ---------------- */

const data = computed(() => store.previewData)
const sortedItems = computed(() => (data.value === null ? [] : sortBySuggestedOrder(data.value.items)))
const hasFilters = computed(
  () => category.value !== '' || feasibility.value !== '' || processed.value !== ''
)
const runningTaskId = computed(() => data.value?.runningTaskId ?? null)
/** 写入口禁用：在途任务（页头 inFlightTaskId 或预览 runningTaskId）/ 平台不支持 / 加载中 */
const writeBlocked = computed(
  () =>
    store.inFlightTaskId !== null ||
    runningTaskId.value !== null ||
    store.platformUnsupported ||
    store.previewLoading
)

const sourceType = computed(() =>
  data.value === null ? 'default' : sourceStateAlertType(data.value.sourceState)
)

const selectedItems = computed(() => sortedItems.value.filter((it) => selectedIds.value.includes(it.itemId)))

/* ---------------- 项详情 Drawer ---------------- */

const itemDrawerShow = ref(false)
const itemDrawerItemId = ref('')

function openDetail(itemId: string): void {
  itemDrawerItemId.value = itemId
  itemDrawerShow.value = true
}

/* ---------------- 开始迁移确认弹层（按钮只打开弹层，不发起请求） ---------------- */

const startModalShow = ref(false)

function onStartClick(): void {
  // 打开时过滤已不在当前 items 的 itemId（PageSpec 4.2.5）
  const valid = sortedItems.value.filter((it) => selectedIds.value.includes(it.itemId))
  if (valid.length !== selectedIds.value.length) {
    selectedIds.value = valid.map((it) => it.itemId)
    message.warning(t('已选项有变化，请重新勾选'))
  }
  if (valid.length === 0) return
  startModalShow.value = true
}

function onStartCreated(taskId: number): void {
  selectedIds.value = []
  emit('gotoTasks', taskId)
}

function onStartInvalid(items: MigrationInvalidItem[]): void {
  invalidItems.value = items
  selectedIds.value = []
  void load()
}

function onStartInFlight(): void {
  void store.loadInFlight()
}

function onStartReload(): void {
  void load()
}

function onStartViewTask(id: number): void {
  emit('openTask', id)
}

function viewRunningTask(): void {
  const id = runningTaskId.value
  if (id !== null) emit('openTask', id)
}

/* ---------------- 表格列（列定义见 migrationColumns） ---------------- */

const columns = computed<DataTableColumns<MigrationItem>>(() =>
  buildPreviewColumns({
    canManage: canManage.value,
    isSelected,
    toggleSelected,
    selectDisabledReason,
    highlighted: highlightedOf,
    onDetail: openDetail
  })
)

function rowProps(row: MigrationItem): Record<string, string> {
  return invalidMap.value.has(row.itemId) ? { class: 'mig-invalid-row' } : {}
}

/* ---------------- 生命周期：进入页签拉一次；终态/写后按 refreshEpoch 重拉 ---------------- */

onMounted(() => {
  void load()
})

watch(
  () => store.refreshEpoch,
  () => {
    selectedIds.value = []
    void load()
  }
)

const previewErrorCode = computed(() => store.previewError?.code ?? '')
const previewErrorMessage = computed(() => {
  const err = store.previewError
  if (err === null) return ''
  return err.reason !== null ? `${err.message}（${err.reason}）` : err.message
})
</script>

<template>
  <div class="mig-pane">
    <!-- 页签加载错误：MIG_023 由外层页级 NResult 承载；MIG_024 本页 NAlert+重试；其余 NResult+重试 -->
    <template v-if="previewErrorCode !== '' && previewErrorCode !== 'MIG_023'">
      <n-alert
        v-if="previewErrorCode === 'MIG_024'"
        type="error"
        :title="t('扫描失败')"
        class="mig-alert"
      >
        <div>{{ previewErrorMessage }}</div>
        <n-button size="small" style="margin-top: 8px" @click="onRescan">{{ t('重试') }}</n-button>
      </n-alert>
      <n-result
        v-else
        status="error"
        :title="t('迁移预览加载失败')"
        :description="previewErrorMessage"
      >
        <template #footer>
          <n-button @click="onRescan">{{ t('重试') }}</n-button>
        </template>
      </n-result>
    </template>

    <n-spin v-else-if="store.previewLoading" size="medium" class="mig-spin" />

    <template v-else-if="data !== null">
      <!-- 来源状态条（sourceState 三态分流，PageSpec 4.2.1） -->
      <n-alert :type="sourceType" class="mig-alert">
        <template v-if="data.sourceState === 'present'">
          <span>
            {{ t('检测到宝塔面板（版本 {version}，目录 {path}）', {
              version: data.source.panelVersion ?? '—',
              path: data.source.panelPath
            }) }}
          </span>
          <n-tag
            :type="runningStateTag(data.source.panelRunning).tag"
            size="small"
            :bordered="false"
            style="margin-left: 8px"
          >
            {{ t('面板服务：{state}', { state: runningStateTag(data.source.panelRunning).label }) }}
          </n-tag>
        </template>
        <template v-else-if="data.sourceState === 'uninstalled'">
          {{ t('宝塔面板主程序不在了（{path} 不存在）。下面按磁盘上还在的服务、站点和数据列出可接管的项目；接管完成后可以在「宝塔残留清理」里清理面板残留。', { path: data.source.panelPath }) }}
        </template>
        <template v-else>
          {{ t('没有发现宝塔面板的残留。') }}
          <span class="mig-dim">
            {{ t('面板目录：{path} · 扫描于 {time}', { path: data.source.panelPath, time: formatTime(data.scannedAt) }) }}
          </span>
        </template>
      </n-alert>

      <!-- 元数据提示（metadataRead=false 且 metadataNote 非空才呈现） -->
      <n-alert
        v-if="!data.source.metadataRead && data.source.metadataNote !== null && data.source.metadataNote !== ''"
        type="warning"
        :show-icon="false"
        class="mig-alert mig-small"
      >
        {{ data.source.metadataNote }}
      </n-alert>

      <!-- 概览统计与快照统计 -->
      <n-card size="small" class="mig-card">
        <div class="mig-summary">
          <span class="mig-summary-main">
            {{ t('共 {total} 项：可迁移 {migratable} · 需人工 {manual} · 不可迁移 {unmigratable} · 已处理 {processed}', {
              total: data.summary.total,
              migratable: data.summary.migratable,
              manual: data.summary.manual,
              unmigratable: data.summary.unmigratable,
              processed: data.summary.processed
            }) }}
          </span>
          <span class="mig-summary-sub">
            {{ t('迁移前快照 {count} 份（保留最近 {keep} 份）', {
              count: data.snapshots.count,
              keep: data.snapshots.keep
            }) }}
          </span>
          <template v-if="data.snapshots.pruneNeeded">
            <n-tooltip trigger="hover">
              <template #trigger>
                <n-tag type="warning" size="small" :bordered="false">{{ t('已达保留上限') }}</n-tag>
              </template>
              {{ t('下一次迁移时可在确认框里勾选清理最旧的快照；不勾选不会删除任何快照') }}
            </n-tooltip>
          </template>
          <span class="mig-summary-time">{{ t('扫描于 {time}', { time: formatTime(data.scannedAt) }) }}</span>
        </div>
      </n-card>

      <!-- 在途提示（runningTaskId） -->
      <n-alert v-if="runningTaskId !== null" type="info" class="mig-alert">
        {{ t('已有迁移任务 #{id} 在执行，期间不能开始新的迁移。', { id: runningTaskId }) }}
        <n-button text type="primary" size="small" style="margin-left: 8px" @click="viewRunningTask">
          {{ t('查看任务') }}
        </n-button>
      </n-alert>

      <!-- 筛选与工具栏 -->
      <n-card size="small" class="mig-card">
        <div class="mig-toolbar">
          <div class="mig-filters">
            <n-select
              v-model:value="category"
              :options="categoryOptions"
              :placeholder="t('全部类别')"
              class="mig-filter"
              size="small"
              @update:value="onFilterChange"
            />
            <n-select
              v-model:value="feasibility"
              :options="feasibilityOptions"
              :placeholder="t('全部判定')"
              class="mig-filter"
              size="small"
              @update:value="onFilterChange"
            />
            <n-select
              v-model:value="processed"
              :options="processedOptions"
              :placeholder="t('全部')"
              class="mig-filter"
              size="small"
              @update:value="onFilterChange"
            />
          </div>
          <div class="mig-actions">
            <n-button size="small" :loading="store.previewLoading" @click="onRescan">
              {{ t('重新扫描') }}
            </n-button>
            <template v-if="canManage">
              <span class="mig-selected-count">{{ t('已选 {n} 项', { n: selectedIds.length }) }}</span>
              <n-button
                size="small"
                type="primary"
                :disabled="selectedIds.length === 0 || writeBlocked"
                @click="onStartClick"
              >
                {{ t('开始迁移…') }}
              </n-button>
            </template>
          </div>
        </div>
      </n-card>

      <!-- MIG_003 不合规项高亮提示 -->
      <n-alert v-if="invalidItems.length > 0" type="warning" class="mig-alert">
        {{ t('有 {k} 项已不符合迁移条件，已刷新预览', { k: invalidItems.length }) }}
      </n-alert>

      <!-- 迁移项表格 -->
      <n-card size="small" class="mig-card">
        <n-data-table
          :columns="columns"
          :data="sortedItems"
          :row-key="(row: MigrationItem) => row.itemId"
          :row-props="rowProps"
          :bordered="false"
          size="small"
          :scroll-x="1434"
        >
          <template #empty>
            <n-empty
              v-if="hasFilters"
              :description="t('当前筛选条件下没有迁移项。清空筛选再看一次。')"
            />
            <n-empty
              v-else-if="data.sourceState === 'absent'"
              :description="t('这台机器上没有发现宝塔面板的残留。可以点「重新扫描」再看一次。')"
            />
            <n-empty v-else :description="t('没有扫描到可接管的项目。')" />
          </template>
        </n-data-table>
      </n-card>
    </template>

    <!-- 项详情 Drawer（宽 640） -->
    <ItemDetailDrawer
      v-model:show="itemDrawerShow"
      :item-id="itemDrawerItemId"
      @reload-preview="onRescan"
    />

    <!-- 开始迁移确认弹层（admin only；宽 600） -->
    <StartApplyModal
      v-if="canManage && data !== null"
      v-model:show="startModalShow"
      :selected-items="selectedItems"
      :prune-needed="data.snapshots.pruneNeeded"
      :keep="data.snapshots.keep"
      @created="onStartCreated"
      @invalid="onStartInvalid"
      @in-flight="onStartInFlight"
      @view-task="onStartViewTask"
      @reload="onStartReload"
    />
  </div>
</template>

<style scoped>
.mig-pane {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 16px;
}
.mig-alert {
  margin: 0;
}
.mig-small {
  font-size: 12px;
}
.mig-card {
  margin: 0;
}
.mig-summary {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  font-size: 13px;
}
.mig-summary-main {
  font-weight: 600;
}
.mig-summary-sub,
.mig-summary-time {
  color: var(--dg-text-3);
  font-size: 12px;
}
.mig-toolbar {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
}
.mig-filters {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.mig-filter {
  width: 170px;
}
.mig-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.mig-selected-count {
  font-size: 12px;
  color: var(--dg-text-3);
}
.mig-dim {
  margin-left: 8px;
  font-size: 12px;
  opacity: 0.75;
}
.mig-spin {
  padding: 48px 0;
}
:deep(.mig-invalid-row td) {
  background-color: var(--dg-surface-2);
  box-shadow: inset 3px 0 0 var(--dg-warn);
}
:deep(.mig-actions) {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
</style>
