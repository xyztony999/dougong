<script setup lang="ts">
/**
 * 任务台账页签（PageSpec migration 4.3）：
 * 筛选（action / status，真实 query 参数；变化即重拉并回到第 1 页）+ 分页（page/pageSize，
 * 选项 10/20/50/100，默认 20）+ 工具栏（刷新、total 与 generatedAt、在途提示 inFlightTaskId）+
 * 任务表格（任务号 fixed left、操作列 fixed right：详情 / admin 且 rollbackable →「回滚…」按 action
 * 打开对应确认弹层 / 后续任务 link / followUpDone Tag）+ 空态（admin 带「去迁移预览」按钮；
 * readonly 文案只读化、无按钮）+ 加载失败 NResult+重试。
 * readonly 负空间：不渲染「回滚…」与三个确认弹层（TaskRollback / SwitchRollback / CleanupRestore）。
 */
import { computed, onMounted, ref } from 'vue'
import type { DataTableColumns } from 'naive-ui'
import { useAuthStore } from '@/stores/auth'
import { useMigrationStore } from '@/stores/migration'
import type { EnvType, MigrationTaskAction, MigrationTaskStatus } from '@/types/enums'
import { ENV_TYPE, dictItem } from '@/types/enums'
import type { MigrationTaskSummary } from '@/types/migration'
import { formatTime } from '@/utils/format'
import { t } from '@/i18n'
import { buildTaskColumns } from '../migrationColumns'
import { MIGRATION_TASK_PAGE_SIZE_DEFAULT, MIGRATION_TASK_PAGE_SIZES } from '@/types/migration'
import { taskActionOptions, taskStatusOptions } from '../migrationMeta'
import TaskRollbackModal from './TaskRollbackModal.vue'
import SwitchRollbackModal from './SwitchRollbackModal.vue'
import CleanupRestoreModal from './CleanupRestoreModal.vue'

const emit = defineEmits<{
  openTask: [taskId: number]
  gotoTab: [tab: 'preview']
}>()

const store = useMigrationStore()
const authStore = useAuthStore()
const canManage = computed(() => authStore.can('migration.manage'))

/* ---------------- 筛选与分页（页面局部状态；直接拼装真实 query 参数） ---------------- */

const action = ref('')
const status = ref('')
const page = ref(1)
const pageSize = ref(MIGRATION_TASK_PAGE_SIZE_DEFAULT)

function currentQuery() {
  return {
    action: action.value === '' ? undefined : (action.value as MigrationTaskAction),
    status: status.value === '' ? undefined : (status.value as MigrationTaskStatus),
    page: page.value,
    pageSize: pageSize.value
  }
}

function load(): Promise<void> {
  return store.loadTasks(currentQuery())
}

function onFilterChange(): void {
  page.value = 1
  void load()
}

function onRefresh(): void {
  void load()
}

function onPageChange(p: number): void {
  page.value = p
  void load()
}

function onPageSizeChange(size: number): void {
  pageSize.value = size
  page.value = 1
  void load()
}

const hasFilters = computed(() => action.value !== '' || status.value !== '')

/* ---------------- 行操作与确认弹层（admin only） ---------------- */

const taskRollbackShow = ref(false)
const rollbackTaskId = ref(0)

const switchRollbackShow = ref(false)
const switchRollbackService = ref<EnvType>('nginx')
const switchRollbackName = ref('')

const cleanupRestoreShow = ref(false)
const restoreTaskId = ref(0)

function onRollbackRow(row: MigrationTaskSummary): void {
  if (!canManage.value) return
  if (row.action === 'apply') {
    rollbackTaskId.value = row.id
    taskRollbackShow.value = true
    return
  }
  if (row.action === 'switch_standard') {
    const service = row.targetService
    if (service === null) return
    switchRollbackService.value = service
    switchRollbackName.value = dictItem(ENV_TYPE, service).label
    switchRollbackShow.value = true
    return
  }
  if (row.action === 'cleanup') {
    restoreTaskId.value = row.id
    cleanupRestoreShow.value = true
  }
}

function onFollowUpCreated(taskId: number): void {
  void store.refreshAfterWrite()
  emit('openTask', taskId)
}

function viewInFlightTask(): void {
  const id = store.inFlightTaskId
  if (id !== null) emit('openTask', id)
}

function onViewTask(taskId: number): void {
  emit('openTask', taskId)
}

const columns = computed<DataTableColumns<MigrationTaskSummary>>(() =>
  buildTaskColumns({
    canManage: canManage.value,
    onDetail: (id) => emit('openTask', id),
    onRelated: (id) => emit('openTask', id),
    onRollback: onRollbackRow
  })
)

const errorText = computed(() => {
  const err = store.tasksError
  if (err === null) return ''
  return err.reason !== null ? `${err.message}（${err.reason}）` : err.message
})
const errorCode = computed(() => store.tasksError?.code ?? '')

onMounted(() => {
  void load()
})
// 任务列表在终态跃迁 / 写后由 store.loadTasks(lastTaskQuery) 自动重拉（沿用本页签上次筛选与分页）
</script>

<template>
  <div class="mig-pane">
    <!-- 工具栏 -->
    <n-card size="small" class="mig-card">
      <div class="mig-toolbar">
        <div class="mig-filters">
          <n-select
            v-model:value="action"
            :options="taskActionOptions"
            :placeholder="t('全部动作')"
            class="mig-filter"
            size="small"
            @update:value="onFilterChange"
          />
          <n-select
            v-model:value="status"
            :options="taskStatusOptions"
            :placeholder="t('全部状态')"
            class="mig-filter"
            size="small"
            @update:value="onFilterChange"
          />
          <n-button size="small" :loading="store.tasksLoading" @click="onRefresh">
            {{ t('刷新') }}
          </n-button>
        </div>
        <div class="mig-meta">
          <span>{{ t('共 {total} 条', { total: store.tasksTotal }) }}</span>
          <span v-if="store.tasksGeneratedAt !== ''" class="mig-dim">
            {{ t('更新于 {time}', { time: formatTime(store.tasksGeneratedAt) }) }}
          </span>
        </div>
      </div>
    </n-card>

    <!-- 在途提示 -->
    <n-alert v-if="store.inFlightTaskId !== null" type="info">
      {{ t('任务 #{id} 正在进行', { id: store.inFlightTaskId }) }}
      <n-button text type="primary" size="small" style="margin-left: 8px" @click="viewInFlightTask">
        {{ t('查看任务') }}
      </n-button>
    </n-alert>

    <!-- 加载失败 -->
    <n-result
      v-if="errorCode !== '' && store.tasks.length === 0"
      status="error"
      :title="t('任务列表加载失败')"
      :description="errorText"
    >
      <template #footer>
        <n-button @click="onRefresh">{{ t('重试') }}</n-button>
      </template>
    </n-result>

    <!-- 任务表 + 分页 -->
    <n-card v-else size="small" class="mig-card">
      <n-alert v-if="errorCode !== ''" type="error" :title="t('任务列表刷新失败')" class="mig-in-card">
        <div>{{ errorText }}</div>
        <n-button size="small" style="margin-top: 8px" @click="onRefresh">{{ t('重试') }}</n-button>
      </n-alert>
      <n-data-table
        :columns="columns"
        :data="store.tasks"
        :loading="store.tasksLoading"
        :row-key="(row: MigrationTaskSummary) => row.id"
        :bordered="false"
        size="small"
        :scroll-x="1620"
      >
        <template #empty>
          <n-empty v-if="hasFilters" :description="t('当前筛选条件下没有任务。')" />
          <template v-else-if="canManage">
            <n-empty :description="t('还没有迁移任务。到「迁移预览」勾选可迁移的项目后开始迁移。')">
              <template #extra>
                <n-button size="small" type="primary" @click="emit('gotoTab', 'preview')">
                  {{ t('去迁移预览') }}
                </n-button>
              </template>
            </n-empty>
          </template>
          <n-empty
            v-else
            :description="t('还没有迁移任务。')"
          >
            <template #extra>
              <span class="mig-dim">{{ t('管理员在「迁移预览」勾选可迁移的项目并开始迁移后，任务会显示在这里。') }}</span>
            </template>
          </n-empty>
        </template>
      </n-data-table>

      <div class="mig-pagination">
        <n-pagination
          :page="page"
          :page-size="pageSize"
          :item-count="store.tasksTotal"
          :page-sizes="[...MIGRATION_TASK_PAGE_SIZES]"
          show-size-picker
          size="small"
          @update:page="onPageChange"
          @update:page-size="onPageSizeChange"
        />
      </div>
    </n-card>

    <!-- 确认弹层（admin only；readonly 不渲染） -->
    <template v-if="canManage">
      <TaskRollbackModal
        v-model:show="taskRollbackShow"
        :task-id="rollbackTaskId"
        @created="onFollowUpCreated"
        @view-task="onViewTask"
      />
      <SwitchRollbackModal
        v-model:show="switchRollbackShow"
        :service="switchRollbackService"
        :display-name="switchRollbackName"
        @created="onFollowUpCreated"
        @view-task="onViewTask"
        @refresh="load"
      />
      <CleanupRestoreModal
        v-model:show="cleanupRestoreShow"
        :task-id="restoreTaskId"
        @created="onFollowUpCreated"
        @view-task="onViewTask"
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
  align-items: center;
  gap: 8px;
}
.mig-filter {
  width: 160px;
}
.mig-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
}
.mig-dim {
  opacity: 0.75;
}
.mig-in-card {
  margin-bottom: 8px;
}
.mig-pagination {
  display: flex;
  justify-content: flex-end;
  margin-top: 10px;
}
</style>
