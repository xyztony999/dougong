<script setup lang="ts">
/** 按列插入一行。留空的列不提交，由数据库使用默认值。勾选「空」会写入空值。 */
import { ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { rowInsert } from '@/api/database'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import type { TableStructureData } from '@/types/database'
import { dbmErrorText } from '@/types/database'

const show = defineModel<boolean>('show', { default: false })
const props = defineProps<{
  instanceId: number
  database: string
  table: string
  structure: TableStructureData | null
}>()
const emit = defineEmits<{ inserted: [] }>()

const message = useMessage()
const texts = ref<Record<string, string>>({})
const nulls = ref<Record<string, boolean>>({})
const saving = ref(false)
const inlineError = ref<string | null>(null)

watch(show, (open) => {
  if (!open) return
  texts.value = {}
  nulls.value = {}
  inlineError.value = null
})

async function onSubmit(): Promise<void> {
  const values: Record<string, string | null> = {}
  for (const col of props.structure?.columns ?? []) {
    if (nulls.value[col.column]) {
      values[col.column] = null
      continue
    }
    const text = texts.value[col.column]
    if (text !== undefined && text !== '') values[col.column] = text
  }
  if (Object.keys(values).length === 0) {
    inlineError.value = t('请至少填写一列')
    return
  }
  inlineError.value = null
  saving.value = true
  try {
    await rowInsert({
      instanceId: props.instanceId,
      database: props.database,
      table: props.table,
      values
    })
    message.success(t('已插入一行'))
    show.value = false
    emit('inserted')
  } catch (e) {
    if (e instanceof ApiError) inlineError.value = dbmErrorText(e.code, e.data)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <n-modal v-model:show="show" preset="card" :title="t('插入一行')" style="width: 560px">
    <p class="hint">{{ t('留空的列不写入。勾选「空」会把这一列写成空值。') }}</p>
    <div v-for="col in structure?.columns ?? []" :key="col.column" class="row">
      <span class="name">{{ col.column }}</span>
      <n-input v-model:value="texts[col.column]" :disabled="nulls[col.column] === true" />
      <n-checkbox v-model:checked="nulls[col.column]">{{ t('空') }}</n-checkbox>
    </div>
    <n-alert v-if="inlineError" type="error" :show-icon="false">{{ inlineError }}</n-alert>
    <template #footer>
      <n-space justify="end">
        <n-button @click="show = false">{{ t('取消') }}</n-button>
        <n-button type="primary" :loading="saving" @click="onSubmit">{{ t('插入') }}</n-button>
      </n-space>
    </template>
  </n-modal>
</template>

<style scoped>
.hint {
  margin: 0 0 12px;
  color: var(--dg-text-secondary, #666);
}
.row {
  display: flex;
  gap: 8px;
  align-items: center;
  margin-bottom: 8px;
}
.name {
  width: 120px;
  flex: none;
}
</style>
