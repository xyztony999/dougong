<script setup lang="ts">
/** 建表。只提供七种列类型，不做外键和索引。 */
import { ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { tableCreate } from '@/api/database'
import { ApiError } from '@/api/http'
import { dbmErrorText } from '@/types/database'
import {
  COLUMN_TYPE_OPTIONS,
  createTableError,
  emptyColumn,
  type ColumnDraft
} from '../../sql-workbench'

const show = defineModel<boolean>('show', { default: false })
const props = defineProps<{ instanceId: number; database: string }>()
const emit = defineEmits<{ created: [] }>()

const message = useMessage()
const tableName = ref('')
const columns = ref<ColumnDraft[]>([emptyColumn()])
const saving = ref(false)
const inlineError = ref<string | null>(null)

watch(show, (open) => {
  if (!open) return
  tableName.value = ''
  columns.value = [emptyColumn()]
  inlineError.value = null
})

function addColumn(): void {
  columns.value.push(emptyColumn())
}

function removeColumn(index: number): void {
  columns.value.splice(index, 1)
}

async function onSubmit(): Promise<void> {
  const err = createTableError(tableName.value.trim(), columns.value)
  inlineError.value = err
  if (err !== null) return
  saving.value = true
  try {
    await tableCreate({
      instanceId: props.instanceId,
      database: props.database,
      table: tableName.value.trim(),
      columns: columns.value.map((col) => ({
        name: col.name.trim(),
        type: col.type,
        length: col.type === 'varchar' ? col.length : undefined,
        precision: col.type === 'decimal' ? col.precision : undefined,
        scale: col.type === 'decimal' ? col.scale : undefined,
        nullable: col.primaryKey ? false : col.nullable,
        primaryKey: col.primaryKey
      }))
    })
    message.success(`表 ${tableName.value.trim()} 已创建`)
    show.value = false
    emit('created')
  } catch (e) {
    if (e instanceof ApiError) {
      inlineError.value = dbmErrorText(e.code, e.data)
    }
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <n-modal v-model:show="show" preset="card" title="新建表" style="width: 760px">
    <n-form label-placement="left" label-width="72">
      <n-form-item label="表名" :feedback="inlineError ?? undefined" :validation-status="inlineError ? 'error' : undefined">
        <n-input v-model:value="tableName" placeholder="字母或下划线开头" />
      </n-form-item>
    </n-form>
    <div v-for="(col, index) in columns" :key="index" class="col-row">
      <n-input v-model:value="col.name" placeholder="列名" />
      <n-select v-model:value="col.type" :options="COLUMN_TYPE_OPTIONS" />
      <n-input-number v-if="col.type === 'varchar'" v-model:value="col.length" :min="1" :max="16383" placeholder="长度" />
      <template v-else-if="col.type === 'decimal'">
        <n-input-number v-model:value="col.precision" :min="1" :max="65" placeholder="精度" />
        <n-input-number v-model:value="col.scale" :min="0" :max="30" placeholder="小数位" />
      </template>
      <n-checkbox v-model:checked="col.nullable" :disabled="col.primaryKey">可空</n-checkbox>
      <n-checkbox
        v-model:checked="col.primaryKey"
        @update:checked="(v: boolean) => { if (v) col.nullable = false }"
      >主键</n-checkbox>
      <n-button text type="error" :disabled="columns.length === 1" @click="removeColumn(index)">移除</n-button>
    </div>
    <n-button size="small" @click="addColumn">添加列</n-button>
    <template #footer>
      <n-space justify="end">
        <n-button @click="show = false">取消</n-button>
        <n-button type="primary" :loading="saving" @click="onSubmit">创建</n-button>
      </n-space>
    </template>
  </n-modal>
</template>

<style scoped>
.col-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  margin-bottom: 8px;
}
.col-row > :first-child {
  width: 140px;
}
</style>
