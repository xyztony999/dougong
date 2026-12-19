<script setup lang="ts">
/**
 * key 浏览（PageSpec 6.2 Tab 3；admin 专属——readonly 页不渲染本组件，D0 口径 key 值属数据内容取出）。
 * 工具栏：pattern（默认 *，占位提示支持通配；DBM_017 形态错误内联）+ 查询（cursor="0" 起始）。
 * 游标分页（D-09）：非页码分页——上一页/下一页由 nextCursor 驱动，游标栈支持回退；
 * complete=true 禁用下一页并标注「已遍历完」；每页 COUNT=200 服务端常量，前端不传。
 * TTL 行内查询：-1 显示「永不过期」（Redis 语义如实透传）；DBM_015 提示 key 不存在。
 */
import { computed, h, ref } from 'vue'
import { useMessage } from 'naive-ui'
import { NButton, NPopconfirm, NTag } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { redisKeyAppend, redisKeyDelete, redisKeyExpire, redisKeyList, redisKeySet, redisKeyTtl } from '@/api/database'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import type { KeyListItem } from '@/types/database'
import { dbmErrorText } from '@/types/database'
import { formatDateTime } from '@/utils/format'

const props = defineProps<{
  instanceId: number
}>()

const message = useMessage()

/** ---- 查询条件（PageSpec 6.2：pattern 默认 *；DBM_017 内联） ---- */

const editKey = ref('')
const editValue = ref('')
const editField = ref('')
const editTtl = ref<number | null>(3600)
const editOp = ref<'string' | 'list' | 'set' | 'hash' | 'expire'>('string')
const editSaving = ref(false)
const pattern = ref('*')
const patternError = ref<string | null>(null)
const loading = ref(false)
const items = ref<KeyListItem[]>([])
const generatedAt = ref<string | null>(null)
const nextCursor = ref<string | null>(null)
const complete = ref(false)

/** 游标栈：pageCursors[i] = 第 i 页请求 cursor（栈式回退，D-09） */
const pageCursors = ref<string[]>(['0'])
const pageIdx = ref(0)

const canPrev = computed(() => pageIdx.value > 0 && !loading.value)
const canNext = computed(() => nextCursor.value !== null && !complete.value && !loading.value)

async function fetchPage(cursor: string): Promise<void> {
  loading.value = true
  try {
    const data = await redisKeyList({
      instanceId: props.instanceId,
      cursor,
      pattern: pattern.value === '' ? '*' : pattern.value
    })
    items.value = data.items
    nextCursor.value = data.nextCursor
    complete.value = data.complete
    generatedAt.value = data.generatedAt
    ttlMap.value = {}
  } catch (e) {
    if (e instanceof ApiError && e.is('DBM_017')) {
      patternError.value = dbmErrorText(e.code, e.data) ?? t('key 匹配模式非法')
      return
    }
    if (e instanceof ApiError) {
      const text = dbmErrorText(e.code, e.data)
      if (text !== null) message.error(text)
    }
  } finally {
    loading.value = false
  }
}

/** 查询（新起点：游标栈复位，cursor="0" 起始） */
function onQuery(): void {
  patternError.value = null
  if (pattern.value.trim() === '') pattern.value = '*'
  pageCursors.value = ['0']
  pageIdx.value = 0
  void fetchPage('0')
}

function onPrev(): void {
  if (!canPrev.value) return
  pageIdx.value -= 1
  void fetchPage(pageCursors.value[pageIdx.value] ?? '0')
}

function onNext(): void {
  if (!canNext.value || nextCursor.value === null) return
  pageIdx.value += 1
  if (pageCursors.value.length === pageIdx.value) {
    pageCursors.value.push(nextCursor.value)
  }
  void fetchPage(pageCursors.value[pageIdx.value] ?? '0')
}

/** ---- TTL 行内查询（-1=永不过期；DBM_015 提示） ---- */

const ttlMap = ref<Record<string, number>>({})
const ttlLoading = ref<Set<string>>(new Set())

async function onTtl(row: KeyListItem): Promise<void> {
  ttlLoading.value.add(row.key)
  try {
    const data = await redisKeyTtl(props.instanceId, row.key)
    ttlMap.value[row.key] = data.ttlSec
  } catch (e) {
    if (e instanceof ApiError && e.is('DBM_015')) {
      message.warning(t('key 不存在（可能已过期）'))
      delete ttlMap.value[row.key]
      return
    }
    if (e instanceof ApiError) {
      const text = dbmErrorText(e.code, e.data)
      if (text !== null) message.error(text)
    }
  } finally {
    ttlLoading.value.delete(row.key)
  }
}

const editOptions = computed(() => [
  { label: t('写入字符串'), value: 'string' },
  { label: t('追加到列表'), value: 'list' },
  { label: t('追加到集合'), value: 'set' },
  { label: t('写入哈希字段'), value: 'hash' },
  { label: t('设置过期'), value: 'expire' }
])

async function onEdit(): Promise<void> {
  const key = editKey.value.trim()
  if (key === '') {
    message.warning(t('请填写键'))
    return
  }
  editSaving.value = true
  try {
    if (editOp.value === 'string') {
      await redisKeySet({ instanceId: props.instanceId, key, value: editValue.value })
      message.success(t('已写入字符串'))
    } else if (editOp.value === 'expire') {
      await redisKeyExpire({
        instanceId: props.instanceId,
        key,
        ttlSec: editTtl.value ?? 0
      })
      message.success(t('已设置过期时间'))
    } else {
      await redisKeyAppend({
        instanceId: props.instanceId,
        key,
        type: editOp.value,
        value: editValue.value,
        field: editOp.value === 'hash' ? editField.value : undefined
      })
      message.success(t('已追加'))
    }
    if (items.value.length > 0) void fetchPage(pageCursors.value[pageIdx.value] ?? '0')
  } catch (e) {
    if (e instanceof ApiError) {
      const text = dbmErrorText(e.code, e.data)
      if (text !== null) message.error(text)
    }
  } finally {
    editSaving.value = false
  }
}

async function onDeleteKey(key: string): Promise<void> {
  try {
    const data = await redisKeyDelete({ instanceId: props.instanceId, key })
    message.success(data.affected > 0 ? t('已删除') : t('键不存在或已经删除'))
    void fetchPage(pageCursors.value[pageIdx.value] ?? '0')
  } catch (e) {
    if (e instanceof ApiError) {
      const text = dbmErrorText(e.code, e.data)
      if (text !== null) message.error(text)
    }
  }
}

function ttlText(key: string): string | null {
  const ttl = ttlMap.value[key]
  if (ttl === undefined) return null
  return ttl === -1 ? t('永不过期') : t('{ttl} 秒', { ttl })
}

const columns = computed<DataTableColumns<KeyListItem>>(() => [
  { title: 'key', key: 'key', width: 280, ellipsis: { tooltip: true } },
  {
    title: t('类型'),
    key: 'type',
    width: 120,
    render: (row) =>
      // Redis 原生类型透传（开放集合非池枚举，text tag 呈现）
      h(NTag, { size: 'small', bordered: false }, { default: () => row.type })
  },
  {
    title: 'TTL',
    key: 'ttl',
    width: 200,
    render: (row) => {
      const text = ttlText(row.key)
      if (text !== null) return h('span', { class: 'ttl-text' }, text)
      return h(
        NButton,
        {
          size: 'tiny',
          disabled: ttlLoading.value.has(row.key),
          loading: ttlLoading.value.has(row.key),
          onClick: () => void onTtl(row)
        },
        { default: () => t('查 TTL') }
      )
    }
  },
  {
    title: t('操作'),
    key: 'actions',
    width: 90,
    render: (row) =>
      h(
        NPopconfirm,
        { onPositiveClick: () => void onDeleteKey(row.key) },
        {
          trigger: () => h(NButton, { size: 'tiny', type: 'error' }, { default: () => t('删除') }),
          default: () => t('确认删除键 {key}？删除后无法恢复。', { key: row.key })
        }
      )
  }
])

function rowKey(row: KeyListItem): string {
  return row.key
}
</script>

<template>
  <div>
    <!-- 工具栏：pattern + 查询（PageSpec 6.2 Tab 3） -->
    <div class="toolbar">
      <n-input
        v-model:value="pattern"
        class="pattern-input"
        :status="patternError !== null ? 'error' : undefined"
        :placeholder="t('匹配模式（支持通配，默认 *）')"
        @keyup.enter="onQuery"
      />
      <n-button type="primary" size="small" :loading="loading" @click="onQuery">{{ t('查询') }}</n-button>
    </div>
    <div v-if="patternError !== null" class="pattern-error">{{ patternError }}</div>

    <div class="edit">
      <n-input v-model:value="editKey" :placeholder="t('键')" class="edit-key" />
      <n-select v-model:value="editOp" :options="editOptions" class="edit-op" />
      <n-input
        v-if="editOp !== 'expire'"
        v-model:value="editValue"
        :placeholder="t('值')"
        class="edit-value"
      />
      <n-input v-if="editOp === 'hash'" v-model:value="editField" :placeholder="t('字段')" class="edit-field" />
      <n-input-number v-if="editOp === 'expire'" v-model:value="editTtl" :min="0" :placeholder="t('秒')" />
      <n-button type="primary" size="small" :loading="editSaving" @click="onEdit">{{ t('保存') }}</n-button>
    </div>

    <n-data-table
      :columns="columns"
      :data="items"
      :loading="loading"
      :scroll-x="640"
      :row-key="rowKey"
    >
      <template #empty>
        <n-empty :description="t('当前游标页无匹配 key')" class="empty" />
      </template>
    </n-data-table>

    <!-- 游标分页（D-09：上一页/下一页，complete 标注已遍历完） -->
    <div class="pager">
      <span class="meta">
        {{ t('第 {page} 页', { page: pageIdx + 1 }) }}
        <template v-if="generatedAt !== null">{{ t('· 生成于 {time}', { time: formatDateTime(generatedAt) }) }}</template>
        <template v-if="complete">{{ t('· 已遍历完') }}</template>
      </span>
      <span class="spacer" />
      <n-button size="small" :disabled="!canPrev" @click="onPrev">{{ t('上一页') }}</n-button>
      <n-button size="small" :disabled="!canNext" @click="onNext">{{ t('下一页') }}</n-button>
    </div>
  </div>
</template>

<style scoped>
.toolbar,
.edit {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 12px;
}
.edit-key,
.edit-value {
  width: 220px;
}
.edit-op,
.edit-field {
  width: 140px;
}
.pattern-input {
  width: 320px;
}
.pattern-error {
  font-size: 12px;
  /* 停止/失败语义色走 --dg-stop 令牌（控制室规格 §2，原 rgba 写死已清扫） */
  color: var(--dg-stop);
  margin: -6px 0 8px;
}
.pager {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 12px;
}
.meta {
  font-size: 12px;
  opacity: 0.6;
}
.spacer {
  flex: 1;
}
.ttl-text {
  font-size: 13px;
}
.empty {
  padding: 24px 0;
}
</style>
