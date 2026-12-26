<script setup lang="ts">
/**
 * 任务记录页签（PageSpec admin 4.8 / readonly 4.8；api §4.1）：
 * 筛选（action / status / page / pageSize 10·20·50·100 默认 20）+ 刷新；任务表 13 列；
 * 在途提示（inFlightTaskId !== null → 「任务 #id 正在执行」+ 查看任务）；
 * 任务详情 Drawer 由页面容器统一持有（index.vue），本页签通过 openTask 事件请求打开。
 * 两角色同等可看（无写控件）；终态跃迁（store.terminalEpoch）后重拉当前筛选/分页。
 */
import { computed, h, onMounted, reactive, watch } from 'vue'
import { NButton, NSpin, NTag } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { useSecurityStore } from '@/stores/security'
import {
  SECURITY_TASK_ACTION,
  SECURITY_TASK_STATUS,
  dictItem
} from '@/types/enums'
import type { SecurityTaskSummary } from '@/types/security'
import { formatDateTime } from '@/utils/format'
import {
  taskActionOptions,
  taskActionQuery,
  taskStatusOptions,
  taskStatusQuery
} from '../securityMeta'

const emit = defineEmits<{
  openTask: [taskId: number]
}>()

const store = useSecurityStore()
const authStore = useAuthStore()
const canManage = computed(() => authStore.can('security.manage'))

const query = reactive({
  action: '',
  status: '',
  page: 1,
  pageSize: 20
})

function currentQuery(): void {
  void store.loadTasks({
    action: taskActionQuery(query.action),
    status: taskStatusQuery(query.status),
    page: query.page,
    pageSize: query.pageSize
  })
}

function onFilterChange(): void {
  query.page = 1
  currentQuery()
}

function onPageChange(p: number): void {
  query.page = p
  currentQuery()
}

function onPageSizeChange(size: number): void {
  query.pageSize = size
  query.page = 1
  currentQuery()
}

function refresh(): void {
  currentQuery()
}

function hasFilter(): boolean {
  return query.action !== '' || query.status !== ''
}

const emptyText = computed(() => {
  if (hasFilter()) return t('当前筛选条件下没有任务。')
  return canManage.value
    ? t('还没有安全任务。安装 fail2ban 或安装安全更新后，任务会显示在这里。')
    : t('还没有安全任务。管理员安装 fail2ban 或安装安全更新后，任务会显示在这里。')
})

/* ---------------- 表格 ---------------- */

function statusCell(row: SecurityTaskSummary): ReturnType<typeof h> {
  const item = dictItem(SECURITY_TASK_STATUS, row.status)
  const tag = h(NTag, { size: 'small', type: item.tag }, { default: () => item.label })
  if (row.status !== 'running') return tag
  return h('div', { class: 'sec-row-actions' }, [tag, h(NSpin, { size: 'small' })])
}

function rebootCell(row: SecurityTaskSummary): ReturnType<typeof h> | string {
  if (row.rebootRequired === null) return '—'
  return row.rebootRequired
    ? h(NTag, { size: 'small', type: 'warning' }, { default: () => t('需要重启') })
    : h(NTag, { size: 'small', type: 'default' }, { default: () => t('不需要') })
}

function idLink(row: SecurityTaskSummary): ReturnType<typeof h> {
  return h(
    NButton,
    {
      text: true,
      type: 'primary',
      title: t('查看任务详情'),
      onClick: () => emit('openTask', row.id)
    },
    { default: () => `#${row.id}` }
  )
}

const columns = computed<DataTableColumns<SecurityTaskSummary>>(() => [
  {
    title: t('序号'),
    key: 'index',
    width: 60,
    render: (_row, index) => index + 1
  },
  {
    title: t('任务号'),
    key: 'id',
    width: 90,
    fixed: 'left',
    render: (row) => idLink(row)
  },
  {
    title: t('动作'),
    key: 'action',
    width: 150,
    render: (row) => {
      const item = dictItem(SECURITY_TASK_ACTION, row.action)
      return h(NTag, { size: 'small', type: item.tag }, { default: () => item.label })
    }
  },
  { title: t('状态'), key: 'status', width: 120, render: (row) => statusCell(row) },
  { title: t('发起者'), key: 'requestedBy', width: 100 },
  { title: t('包数量'), key: 'packageCount', width: 80 },
  {
    title: t('逐包结果'),
    key: 'counts',
    width: 160,
    render: (row) => t('成功 {succeeded} · 失败 {failed}', { succeeded: row.succeededCount, failed: row.failedCount })
  },
  { title: t('需重启'), key: 'rebootRequired', width: 100, render: (row) => rebootCell(row) },
  {
    title: t('创建时间'),
    key: 'createdAt',
    width: 170,
    render: (row) => formatDateTime(row.createdAt)
  },
  {
    title: t('开始时间'),
    key: 'startedAt',
    width: 170,
    render: (row) => formatDateTime(row.startedAt)
  },
  {
    title: t('结束时间'),
    key: 'finishedAt',
    width: 170,
    render: (row) => formatDateTime(row.finishedAt)
  },
  {
    title: t('失败原因'),
    key: 'error',
    width: 220,
    ellipsis: { tooltip: true },
    render: (row) => row.error ?? '—'
  },
  {
    title: t('操作'),
    key: 'actions',
    width: 80,
    fixed: 'right',
    render: (row) =>
      h(
        NButton,
        { size: 'small', onClick: () => emit('openTask', row.id) },
        { default: () => t('详情') }
      )
  }
])

function taskRowKey(row: SecurityTaskSummary): number {
  return row.id
}

onMounted(() => {
  currentQuery()
})

watch(
  () => store.terminalEpoch,
  () => {
    currentQuery()
  }
)
</script>

<template>
  <div class="sec-tab-body">
    <!-- 查询区 -->
    <n-card size="small">
      <div class="sec-toolbar">
        <n-select
          v-model:value="query.action"
          style="width: 190px"
          :options="taskActionOptions"
          @update:value="onFilterChange"
        />
        <n-select
          v-model:value="query.status"
          style="width: 170px"
          :options="taskStatusOptions"
          @update:value="onFilterChange"
        />
        <n-button size="small" :loading="store.taskListLoading" @click="refresh">
          {{ t('刷新') }}
        </n-button>
        <div class="sec-toolbar-spacer" />
        <span v-if="store.taskList !== null" class="sec-muted">
          {{ t('共 {n} 条 · 生成时间：{time}', { n: store.taskList.total, time: formatDateTime(store.taskList.generatedAt) }) }}
        </span>
      </div>
    </n-card>

    <n-card :title="t('任务记录')" size="small">
      <n-alert v-if="store.inFlightTaskId !== null" type="info" class="sec-block-gap">
        {{ t('任务 #{id} 正在执行', { id: store.inFlightTaskId }) }}
        <span class="sec-alert-action">
          <n-button
            text
            type="primary"
            size="small"
            @click="emit('openTask', store.inFlightTaskId)"
          >
            {{ t('查看任务') }}
          </n-button>
        </span>
      </n-alert>

      <n-result
        v-if="store.taskListError !== null"
        status="error"
        :title="t('任务列表加载失败')"
        :description="store.taskListError.message"
      >
        <template #footer>
          <n-button @click="refresh">{{ t('重试') }}</n-button>
        </template>
      </n-result>

      <n-spin v-else :show="store.taskListLoading">
        <template v-if="store.taskList !== null">
          <n-data-table
            v-if="store.taskList.items.length > 0"
            size="small"
            :columns="columns"
            :data="store.taskList.items"
            :scroll-x="1860"
            :row-key="taskRowKey"
          />
          <n-empty v-else :description="emptyText" />
        </template>
      </n-spin>

      <div v-if="store.taskList !== null && store.taskList.total > 0" class="sec-pager">
        <n-pagination
          :page="query.page"
          :page-size="query.pageSize"
          :item-count="store.taskList.total"
          :page-sizes="[10, 20, 50, 100]"
          show-size-picker
          @update:page="onPageChange"
          @update:page-size="onPageSizeChange"
        />
      </div>
    </n-card>
  </div>
</template>

<style scoped>
.sec-tab-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.sec-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}
.sec-toolbar-spacer {
  flex: 1;
}
.sec-block-gap {
  margin-bottom: 10px;
}
.sec-pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
}
.sec-muted {
  color: var(--dg-text-3);
  font-size: 12px;
}
.sec-row-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}
</style>
