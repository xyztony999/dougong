<script setup lang="ts">
import { computed, ref } from 'vue'
import type { DataTableColumns } from 'naive-ui'
import type { ProcessItem } from '@/types/monitoring'
import { formatBytes, formatPercent } from '@/utils/format'

/**
 * Card C TOP 进程（PageSpec 6.1）：数据随快照同源同响应刷新（不同步二次请求）；
 * 无分页、无排序控件（服务端已排序 I-06）、无操作列（第 4 节负空间：kill/优先级等
 * 进程操作不在产品范围，仅观测无操作入口）。
 * v1.3：服务端候选上限 TopN 10→50，本卡加「条数选择」（10/25/50，默认 10），
 * 前端切片展示（不新增请求——快照同源已含 ≤50 行）。
 * cpuPercent/memBytes 可空（无基线/单进程读取失败，D-08）——null 经
 * formatPercent/formatBytes 显示 '—'，禁止无守卫 .toFixed（Gate 2 E1 崩溃路径）。
 */
const props = withDefaults(defineProps<{ processes: ProcessItem[] | null; limit?: number }>(), {
  limit: 10
})

/** 行数选择（本地展示口径；快照同源已含 ≤50 行候选，切片不新增请求） */
const ROW_OPTIONS = [
  { label: '10 行', value: 10 },
  { label: '25 行', value: 25 },
  { label: '50 行', value: 50 }
]
const rowCount = ref(10)

const rows = computed<ProcessItem[]>(() => (props.processes ?? []).slice(0, rowCount.value))

const columns: DataTableColumns<ProcessItem> = [
  { title: 'PID', key: 'pid', width: 90 },
  { title: '进程名', key: 'name', ellipsis: { tooltip: true } },
  {
    title: 'CPU %',
    key: 'cpuPercent',
    width: 84,
    align: 'right',
    render: (row) => formatPercent(row.cpuPercent)
  },
  {
    title: '内存',
    key: 'memBytes',
    width: 96,
    align: 'right',
    render: (row) => formatBytes(row.memBytes)
  }
]
</script>

<template>
  <n-card size="small">
    <template #header>
      <div class="head">
        <span>TOP 进程</span>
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
</style>
