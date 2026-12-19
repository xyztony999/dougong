<script setup lang="ts">
import { computed } from 'vue'
import type { AuditLogItem } from '@/types/auth'
import { AUDIT_ACTION_TEXT, AUDIT_CATEGORY, AUDIT_RESULT, AUDIT_SOURCE, dictItem } from '@/types/enums'
import { t } from '@/i18n'
import { formatDateTime } from '@/utils/format'

const props = defineProps<{
  item: AuditLogItem | null
}>()

const emit = defineEmits<{
  close: []
}>()

function onUpdateShow(v: boolean): void {
  if (!v) emit('close')
}

/** detail 为 JSON 字符串（api 4.3.1 值对象）；解析失败原文展示 */
const detailText = computed<string>(() => {
  if (props.item === null || props.item.detail === null) return ''
  try {
    const parsed: unknown = JSON.parse(props.item.detail)
    return JSON.stringify(parsed, null, 2)
  } catch {
    return props.item.detail
  }
})

const categoryLabel = computed(() =>
  props.item === null ? '' : dictItem(AUDIT_CATEGORY, props.item.category).label
)
const resultLabel = computed(() =>
  props.item === null ? '' : dictItem(AUDIT_RESULT, props.item.result).label
)
const sourceLabel = computed(() =>
  props.item === null ? '' : dictItem(AUDIT_SOURCE, props.item.source).label
)
/** 动作展示：字典内码=「释义（码）」；表外码原样显示动作码、不虚构释义（PageSpec 4.3） */
const actionText = computed(() => {
  if (props.item === null) return ''
  const label = AUDIT_ACTION_TEXT[props.item.action]
  return label === undefined ? props.item.action : t('{label}（{action}）', { label, action: props.item.action })
})
</script>

<template>
  <n-modal
    :show="item !== null"
    preset="card"
    :title="t('审计详情')"
    style="width: 640px"
    @update:show="onUpdateShow"
  >
    <n-descriptions v-if="item !== null" :column="2" bordered size="small">
      <n-descriptions-item :label="t('时间')">{{ formatDateTime(item.createdAt) }}</n-descriptions-item>
      <n-descriptions-item :label="t('操作者')">{{ item.actorName }}</n-descriptions-item>
      <n-descriptions-item :label="t('类别')">{{ categoryLabel }}</n-descriptions-item>
      <n-descriptions-item :label="t('动作')">{{ actionText }}</n-descriptions-item>
      <n-descriptions-item :label="t('对象')">
        {{ item.objectId !== null ? `${item.objectType}:${item.objectId}` : item.objectType }}
      </n-descriptions-item>
      <n-descriptions-item :label="t('结果')">{{ resultLabel }}</n-descriptions-item>
      <n-descriptions-item :label="t('来源')">{{ sourceLabel }}</n-descriptions-item>
      <n-descriptions-item :label="t('记录 ID')">{{ item.id }}</n-descriptions-item>
    </n-descriptions>
    <div v-if="detailText !== ''" class="detail">
      <n-code :code="detailText" language="json" word-wrap />
    </div>
    <template #footer>
      <div class="footer">
        <n-button @click="onUpdateShow(false)">{{ t('关闭') }}</n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.detail {
  margin-top: 12px;
  max-height: 320px;
  overflow: auto;
}
.footer {
  display: flex;
  justify-content: flex-end;
}
</style>
