<script setup lang="ts">
/**
 * 安全巡检项表格（PageSpec admin 4.6.2 / readonly 4.6；api §4.5）：
 * 列：选择（仅 admin 渲染；仅 fixable=true 行可勾选，其余禁用）/ 状态 Tag / 检查项 /
 * 证据（纯文本可换行）/ 建议 / 可修复 / 修复动作（本地常量映射）/ 原因。
 * readonly 不渲染选择列（负空间）。证据与建议一律文本插值渲染。
 */
import { computed, h } from 'vue'
import { NTag } from 'naive-ui'
import type { DataTableColumns, DataTableRowKey } from 'naive-ui'
import { t } from '@/i18n'
import { SECURITY_CHECK_STATUS, dictItem } from '@/types/enums'
import type { SecurityCheckId, SecurityCheckItem } from '@/types/security'
import { checkFixActionText } from '../securityMeta'

const props = defineProps<{
  items: SecurityCheckItem[]
  selected: SecurityCheckId[]
  canManage: boolean
  loading?: boolean
}>()

const emit = defineEmits<{
  'update:selected': [ids: SecurityCheckId[]]
}>()

function rowKey(row: SecurityCheckItem): string {
  return row.id
}

function statusCell(row: SecurityCheckItem): ReturnType<typeof h> {
  const item = dictItem(SECURITY_CHECK_STATUS, row.status)
  return h(NTag, { size: 'small', type: item.tag }, { default: () => item.label })
}

const columns = computed<DataTableColumns<SecurityCheckItem>>(() => {
  const cols: DataTableColumns<SecurityCheckItem> = []
  if (props.canManage) {
    cols.push({
      type: 'selection',
      width: 44,
      disabled: (row: SecurityCheckItem) => !row.fixable
    })
  }
  cols.push(
    {
      title: t('状态'),
      key: 'status',
      width: 100,
      render: (row) => statusCell(row)
    },
    {
      title: t('检查项'),
      key: 'name',
      width: 180,
      render: (row) => h('div', { class: 'sec-cell-wrap' }, row.name)
    },
    {
      title: t('证据'),
      key: 'evidence',
      width: 260,
      render: (row) => h('div', { class: 'sec-cell-wrap' }, row.evidence || '—')
    },
    {
      title: t('建议'),
      key: 'suggestion',
      width: 220,
      render: (row) => h('div', { class: 'sec-cell-wrap' }, row.suggestion || '—')
    },
    {
      title: t('可修复'),
      key: 'fixable',
      width: 90,
      render: (row) =>
        row.fixable
          ? h(NTag, { size: 'small', type: 'success' }, { default: () => t('可修复') })
          : '—'
    },
    {
      title: t('修复动作'),
      key: 'fixAction',
      width: 170,
      render: (row) => h('div', { class: 'sec-cell-wrap' }, checkFixActionText(row.fixAction))
    },
    {
      title: t('原因'),
      key: 'reason',
      width: 140,
      render: (row) => h('div', { class: 'sec-cell-wrap' }, row.reason ?? '—')
    }
  )
  return cols
})

/** 仅保留当前 fixable 项的勾选（不可修复项不可选；服务端 SEC_035 兜底） */
function onCheckedRowKeys(keys: DataTableRowKey[]): void {
  const fixable = new Set<string>(props.items.filter((it) => it.fixable).map((it) => it.id))
  const ids = keys
    .map((k) => String(k))
    .filter((id): id is SecurityCheckId => fixable.has(id))
  emit('update:selected', ids)
}
</script>

<template>
  <n-data-table
    size="small"
    :columns="columns"
    :data="items"
    :checked-row-keys="selected"
    :row-key="rowKey"
    :loading="loading ?? false"
    :scroll-x="1200"
    @update:checked-row-keys="onCheckedRowKeys"
  />
</template>

<style scoped>
.sec-cell-wrap {
  white-space: pre-wrap;
  word-break: break-word;
  line-height: 1.5;
}
</style>
