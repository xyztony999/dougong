<script setup lang="ts">
/**
 * 发送记录 Drawer（PageSpec admin monitoring v1.5 6.1.3；api-monitoring.md v1.5 §4.6）。
 * NDrawer 右侧 800px，入口=概览页头「发送记录」；两角色可见的只读台账（无操作列）。
 * 筛选（与 list query 一一对应）：渠道 NSelect（options=notifyChannelList，已删渠道不在选项）/ 状态 / 事件 /
 * 时间范围 / 刷新；公共分页（默认 20）。每次打开 Drawer 以当前参数重拉（发送测试后由页面调 reload）。
 */
import { computed, h, ref, watch } from 'vue'
import { NTag, type DataTableColumns, type PaginationProps } from 'naive-ui'
import type { SelectOption } from 'naive-ui'
import { notifyChannelList, notifyLogList } from '@/api/monitoring'
import { t } from '@/i18n'
import {
  NOTIFY_CHANNEL_TYPE,
  NOTIFY_EVENT_KIND,
  NOTIFY_SEND_STATUS,
  type DictItem,
  type NotifyEventKind,
  type NotifySendStatus
} from '@/types/enums'
import type { NotifyChannel, NotifyLogItem } from '@/types/monitoring'
import { formatDateTime, formatDurationMs, toIsoUtc } from '@/utils/format'

const show = defineModel<boolean>('show', { default: false })

const PAGE_SIZES = [20, 50, 100] as const
const DEFAULT_PAGE_SIZE = 20

const items = ref<NotifyLogItem[]>([])
const total = ref(0)
const loading = ref(false)
const page = ref(1)
const pageSize = ref<number>(DEFAULT_PAGE_SIZE)
const channelId = ref<number | null>(null)
const status = ref<NotifySendStatus | null>(null)
const kind = ref<NotifyEventKind | null>(null)
const range = ref<[number, number] | null>(null)
const channels = ref<NotifyChannel[]>([])

watch(show, (open) => {
  if (open) {
    void loadChannels()
    void load()
  }
})

async function loadChannels(): Promise<void> {
  try {
    const data = await notifyChannelList()
    channels.value = data.items ?? []
  } catch {
    channels.value = []
  }
}

/** 以当前筛选重拉（页面在发送测试后调用；Drawer 未打开时不发请求） */
async function load(): Promise<void> {
  if (!show.value || loading.value) return
  loading.value = true
  try {
    const data = await notifyLogList({
      channelId: channelId.value ?? undefined,
      status: status.value ?? undefined,
      kind: kind.value ?? undefined,
      from: range.value === null ? undefined : toIsoUtc(range.value[0]),
      to: range.value === null ? undefined : toIsoUtc(range.value[1]),
      page: page.value,
      pageSize: pageSize.value
    })
    items.value = data.items ?? []
    total.value = data.total ?? 0
  } catch {
    // 错误已由拦截器统一提示；保留上次记录
  } finally {
    loading.value = false
  }
}

defineExpose({ reload: load })

/** 任一筛选变更：回到第 1 页重拉 */
function resetPage(): void {
  page.value = 1
  void load()
}

function onPageChange(p: number): void {
  page.value = p
  void load()
}

function onPageSizeChange(size: number): void {
  pageSize.value = size
  resetPage()
}

const pagination = computed<PaginationProps>(() => ({
  page: page.value,
  pageSize: pageSize.value,
  itemCount: total.value,
  showSizePicker: true,
  pageSizes: [...PAGE_SIZES],
  prefix: (info) => t('共 {n} 条', { n: info.itemCount ?? 0 }),
  onChange: onPageChange,
  onUpdatePageSize: onPageSizeChange
}))

const channelOptions = computed<SelectOption[]>(() =>
  channels.value.map((c) => ({ label: c.name, value: c.id }))
)
const statusOptions = computed<SelectOption[]>(() =>
  (Object.keys(NOTIFY_SEND_STATUS) as NotifySendStatus[]).map((value) => ({
    label: NOTIFY_SEND_STATUS[value].label,
    value
  }))
)
const kindOptions = computed<SelectOption[]>(() =>
  (Object.keys(NOTIFY_EVENT_KIND) as NotifyEventKind[]).map((value) => ({
    label: NOTIFY_EVENT_KIND[value].label,
    value
  }))
)

/** 字典 Tag（未知取值降级为原值文本） */
function dictTag(dict: Readonly<Record<string, DictItem>>, key: string, fallback: string) {
  const item = dict[key]
  if (item === undefined) return fallback
  return h(NTag, { size: 'small', bordered: false, type: item.tag }, { default: () => item.label })
}

const columns = computed<DataTableColumns<NotifyLogItem>>(() => [
  {
    title: t('时间'),
    key: 'createdAt',
    width: 168,
    render: (row) => formatDateTime(row.createdAt)
  },
  {
    title: t('事件'),
    key: 'kind',
    width: 84,
    render: (row) => dictTag(NOTIFY_EVENT_KIND, row.kind, row.kind)
  },
  {
    title: t('渠道'),
    key: 'channelName',
    render: (row) =>
      h('div', { class: 'channel-cell' }, [
        h('span', { class: 'channel-name' }, row.channelName),
        dictTag(NOTIFY_CHANNEL_TYPE, row.channelType, String(row.channelType)),
        row.channelDeleted ? h('span', { class: 'deleted-mark' }, t('渠道已删')) : null
      ])
  },
  {
    title: t('规则', undefined, 'column'),
    key: 'ruleLabel',
    ellipsis: { tooltip: true },
    render: (row) => (row.kind === 'test' ? '—' : (row.ruleLabel ?? '—'))
  },
  {
    title: t('状态'),
    key: 'status',
    width: 84,
    render: (row) => dictTag(NOTIFY_SEND_STATUS, row.status, String(row.status))
  },
  { title: t('尝试'), key: 'attempts', width: 64, align: 'right' },
  {
    title: t('HTTP 状态'),
    key: 'httpStatus',
    width: 96,
    align: 'right',
    render: (row) => (row.httpStatus === null ? '—' : String(row.httpStatus))
  },
  {
    title: t('原因'),
    key: 'errorSummary',
    ellipsis: { tooltip: true },
    render: (row) => row.errorSummary ?? '—'
  },
  {
    title: t('耗时'),
    key: 'durationMs',
    width: 96,
    align: 'right',
    render: (row) => formatDurationMs(row.durationMs)
  }
])
</script>

<template>
  <n-drawer v-model:show="show" :width="800" placement="right">
    <n-drawer-content :title="t('发送记录')" closable>
      <div class="filters">
        <n-select
          v-model:value="channelId"
          class="ctrl"
          clearable
          :options="channelOptions"
          :placeholder="t('渠道')"
          @update:value="resetPage"
        />
        <n-select
          v-model:value="status"
          class="ctrl ctrl-sm"
          clearable
          :options="statusOptions"
          :placeholder="t('状态')"
          @update:value="resetPage"
        />
        <n-select
          v-model:value="kind"
          class="ctrl ctrl-sm"
          clearable
          :options="kindOptions"
          :placeholder="t('事件')"
          @update:value="resetPage"
        />
        <n-date-picker
          v-model:value="range"
          class="ctrl-range"
          type="datetimerange"
          clearable
          @update:value="resetPage"
        />
        <n-button :loading="loading" @click="load">{{ t('刷新') }}</n-button>
      </div>

      <n-data-table
        class="log-table"
        remote
        :columns="columns"
        :data="items"
        :loading="loading"
        :pagination="pagination"
        :row-key="(row: NotifyLogItem) => row.id"
        :bordered="false"
        size="small"
        :scroll-x="860"
      >
        <template #empty>
          <n-empty :description="t('暂无发送记录')" />
        </template>
      </n-data-table>

      <p class="foot-note">{{ t('记录保留 30 天，到期自动清理') }}</p>
    </n-drawer-content>
  </n-drawer>
</template>

<style scoped>
.filters {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
}
.ctrl {
  width: 180px;
}
.ctrl-sm {
  width: 120px;
}
.ctrl-range {
  width: 360px;
}
.log-table {
  margin-bottom: 8px;
}
.foot-note {
  margin: 0;
  font-size: 12px;
  opacity: 0.6;
}
:deep(.channel-cell) {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}
:deep(.deleted-mark) {
  font-size: 12px;
  color: var(--dg-text-3);
}
</style>
