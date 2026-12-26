<script setup lang="ts">
/**
 * 任务详情 Drawer（PageSpec admin 4.8.2 / readonly 4.8，宽 720；两角色同等可看）：
 * 头部（任务号 + 动作/状态 Tag + 刷新 + 在途 2s 轮询由 store 承载）；
 * 概要 / 失败原因（error 全文）/ 重启提示 / 包清单 / 逐包结果表 / 输出尾部（<pre> 纯文本渲染）；
 * status ∈ {pending, running} 时展示「任务已排队 / 每 2 秒刷新状态」；pollFailed → 点击重试；
 * SEC_042 由统一错误入口 toast + 关闭 Drawer + 重拉任务列表。
 */
import { computed, h, watch } from 'vue'
import { NTag } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { t } from '@/i18n'
import { useSecurityStore } from '@/stores/security'
import {
  SECURITY_TASK_ACTION,
  SECURITY_TASK_PACKAGE_RESULT,
  SECURITY_TASK_STATUS,
  dictItem
} from '@/types/enums'
import type { SecurityTaskPackageResult } from '@/types/security'
import { formatDateTime } from '@/utils/format'
import { textOrDash } from '../securityMeta'
import { useSecurityAction } from '../useSecurityAction'

const props = defineProps<{
  taskId: number | null
}>()

const show = defineModel<boolean>('show', { default: false })

const store = useSecurityStore()
const action = useSecurityAction()

const detail = computed(() => store.currentTask)
const inFlight = computed(
  () => detail.value !== null && (detail.value.status === 'pending' || detail.value.status === 'running')
)

async function open(): Promise<void> {
  const id = props.taskId
  if (id === null || id <= 0) return
  const view = await store.openTask(id)
  if (view !== null) {
    await action.handleError(view, {
      onTaskNotFound: () => {
        show.value = false
      },
      refresh: async () => {
        await store.loadTasks()
      }
    })
  }
}

async function refresh(): Promise<void> {
  const view = await store.refreshCurrentTask()
  if (view !== null) {
    await action.handleError(view, {
      onTaskNotFound: () => {
        show.value = false
      },
      refresh: async () => {
        await store.loadTasks()
      }
    })
  }
}

watch(
  () => [show.value, props.taskId],
  ([visible]) => {
    if (visible === true) void open()
    else store.closeTask()
  }
)

// 轮询期间任务被删除（SEC_042）：toast + 关闭 Drawer（列表已由 store 重拉）
watch(
  () => store.taskNotFound,
  (ev) => {
    if (ev === null || !show.value || ev.taskId !== props.taskId) return
    action.message.error(t('安全任务不存在'))
    show.value = false
  }
)

const actionView = computed(() => {
  const a = detail.value?.action
  if (a === undefined) return null
  const item = dictItem(SECURITY_TASK_ACTION, a)
  return { label: item.label, tag: item.tag }
})

const statusView = computed(() => {
  const s = detail.value?.status
  if (s === undefined) return null
  const item = dictItem(SECURITY_TASK_STATUS, s)
  return { label: item.label, tag: item.tag }
})

function rebootText(v: boolean | null): string {
  if (v === null) return '—'
  return v ? t('需要重启') : t('不需要')
}

const packageColumns = computed<DataTableColumns<SecurityTaskPackageResult>>(() => [
  {
    title: t('包名'),
    key: 'name',
    width: 170,
    render: (row) => h('span', { class: 'sec-mono' }, row.name)
  },
  {
    title: t('当前版本'),
    key: 'currentVersion',
    width: 130,
    render: (row) => h('span', { class: 'sec-mono' }, textOrDash(row.currentVersion))
  },
  {
    title: t('目标版本'),
    key: 'targetVersion',
    width: 130,
    render: (row) => h('span', { class: 'sec-mono' }, textOrDash(row.targetVersion))
  },
  {
    title: t('结果'),
    key: 'result',
    width: 90,
    render: (row) => {
      const item = dictItem(SECURITY_TASK_PACKAGE_RESULT, row.result)
      return h(NTag, { size: 'small', type: item.tag }, { default: () => item.label })
    }
  },
  {
    title: t('失败原因'),
    key: 'error',
    render: (row) => h('div', { class: 'sec-cell-wrap' }, row.error ?? '—')
  }
])
</script>

<template>
  <n-drawer v-model:show="show" :width="720" placement="right">
    <n-drawer-content closable>
      <template #header>
        <div class="sec-drawer-header">
          <span>{{ t('任务 #{id}', { id: taskId ?? '' }) }}</span>
          <n-tag v-if="actionView !== null" size="small" :type="actionView.tag">
            {{ actionView.label }}
          </n-tag>
          <n-tag v-if="statusView !== null" size="small" :type="statusView.tag">
            {{ statusView.label }}
          </n-tag>
          <n-button size="small" :loading="store.currentTaskLoading" @click="refresh">
            {{ t('刷新') }}
          </n-button>
        </div>
      </template>

      <n-alert v-if="store.currentTaskError !== null" type="error" class="sec-block-gap">
        {{ store.currentTaskError.message }}
        <span class="sec-alert-action">
          <n-button size="small" @click="refresh">{{ t('重试') }}</n-button>
        </span>
      </n-alert>

      <n-alert v-if="inFlight" type="info" :show-icon="true" class="sec-block-gap">
        <n-spin size="small" class="sec-inline-spin" />
        {{ detail?.status === 'pending' ? t('任务已排队，等待开始。') : t('任务执行中，页面每 2 秒刷新状态。') }}
      </n-alert>

      <n-alert v-if="store.pollFailed" type="warning" class="sec-block-gap">
        {{ t('任务状态刷新失败') }}
        <span class="sec-alert-action">
          <n-button size="small" @click="store.retryPoll()">{{ t('点击重试') }}</n-button>
        </span>
      </n-alert>

      <n-spin :show="store.currentTaskLoading">
        <template v-if="detail !== null">
          <n-descriptions :column="2" label-placement="left" size="small" bordered>
            <n-descriptions-item :label="t('任务号')">#{{ detail.id }}</n-descriptions-item>
            <n-descriptions-item :label="t('动作')">{{ actionView?.label ?? detail.action }}</n-descriptions-item>
            <n-descriptions-item :label="t('状态')">{{ statusView?.label ?? detail.status }}</n-descriptions-item>
            <n-descriptions-item :label="t('发起者')">{{ detail.requestedBy }}</n-descriptions-item>
            <n-descriptions-item :label="t('包数量')">{{ detail.packageCount }}</n-descriptions-item>
            <n-descriptions-item :label="t('需重启')">{{ rebootText(detail.rebootRequired) }}</n-descriptions-item>
            <n-descriptions-item :label="t('成功')">{{ detail.succeededCount }}</n-descriptions-item>
            <n-descriptions-item :label="t('失败')">{{ detail.failedCount }}</n-descriptions-item>
            <n-descriptions-item :label="t('创建时间')">{{ formatDateTime(detail.createdAt) }}</n-descriptions-item>
            <n-descriptions-item :label="t('开始时间')">{{ formatDateTime(detail.startedAt) }}</n-descriptions-item>
            <n-descriptions-item :label="t('结束时间')">{{ formatDateTime(detail.finishedAt) }}</n-descriptions-item>
          </n-descriptions>

          <n-alert v-if="detail.error !== null" type="error" :title="t('任务失败')" class="sec-block-top">
            {{ detail.error }}
          </n-alert>

          <n-alert v-if="detail.rebootRequired === true" type="warning" class="sec-block-top">
            {{ t('系统提示需要重启才能完成更新（面板不会自动重启系统或服务）。') }}
          </n-alert>

          <h4 class="sec-drawer-section">{{ t('包清单') }}</h4>
          <div v-if="detail.packageNames.length > 0" class="sec-tag-list">
            <n-tag v-for="name in detail.packageNames" :key="name" size="small" type="default">
              {{ name }}
            </n-tag>
          </div>
          <div v-else class="sec-muted">—</div>
          <div class="sec-muted sec-block-top">{{ t('任务目标包清单') }}</div>

          <h4 class="sec-drawer-section">{{ t('逐包结果') }}</h4>
          <n-data-table
            v-if="detail.packageResults.length > 0"
            size="small"
            :columns="packageColumns"
            :data="detail.packageResults"
            :scroll-x="660"
          />
          <div v-else class="sec-muted">
            {{ t('尚未产生逐包结果（任务开始后会显示每个包的处理结果）。') }}
          </div>

          <h4 class="sec-drawer-section">{{ t('输出') }}</h4>
          <pre v-if="detail.outputTail !== ''" class="sec-pre">{{ detail.outputTail }}</pre>
          <div v-else class="sec-muted">{{ t('暂无输出。') }}</div>
          <div class="sec-muted sec-block-top">{{ t('最多显示最后 200 行，已脱敏。') }}</div>
        </template>
      </n-spin>
    </n-drawer-content>
  </n-drawer>
</template>

<style scoped>
.sec-drawer-header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.sec-drawer-section {
  margin: 16px 0 8px;
  font-size: 13px;
  font-weight: 600;
}
.sec-tag-list {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.sec-block-gap {
  margin-bottom: 10px;
}
.sec-block-top {
  margin-top: 10px;
}
.sec-inline-spin {
  margin-right: 8px;
}
.sec-muted {
  color: var(--dg-text-3);
  font-size: 12px;
}
.sec-mono {
  font-family: var(--dg-font-mono);
}
.sec-cell-wrap {
  white-space: pre-wrap;
  word-break: break-word;
  line-height: 1.5;
}
.sec-pre {
  margin: 0;
  padding: 12px;
  max-height: 320px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-word;
  font-family: var(--dg-font-mono);
  font-size: 12px;
  line-height: 1.6;
  background: var(--dg-surface-1);
  border: 1px solid var(--dg-line);
  border-radius: 6px;
}
</style>
