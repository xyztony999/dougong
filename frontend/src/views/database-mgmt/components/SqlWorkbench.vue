<script setup lang="ts">
/** SQL 工作台。一次一条语句。写入会先确认。只读账号不渲染本组件。 */
import { computed, ref } from 'vue'
import { useDialog, useMessage } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { t } from '@/i18n'
import { sqlExec } from '@/api/database'
import { ApiError } from '@/api/http'
import type { SqlExecResult } from '@/types/database'
import { dbmErrorText } from '@/types/database'
import { sqlNeedsConfirm, sqlRejectReason } from '../sql-workbench'

const props = defineProps<{
  instanceId: number
  databases: string[]
}>()

const dialog = useDialog()
const message = useMessage()
const database = ref<string | null>(null)
const sql = ref('')
const running = ref(false)
const errorText = ref<string | null>(null)
const result = ref<SqlExecResult | null>(null)

const dbOptions = computed(() => props.databases.map((name) => ({ label: name, value: name })))

const resultColumns = computed<DataTableColumns<Record<string, unknown>>>(() =>
  (result.value?.columns ?? []).map((name) => ({
    title: name,
    key: name,
    ellipsis: { tooltip: true },
    render: (row) => (row[name] === null || row[name] === undefined ? t('空') : String(row[name]))
  }))
)

const resultRows = computed(() =>
  (result.value?.rows ?? []).map((row, index) => {
    const item: Record<string, unknown> = { __i: index }
    result.value?.columns.forEach((name, i) => {
      item[name] = row[i] ?? null
    })
    return item
  })
)

async function run(): Promise<void> {
  const reason = sqlRejectReason(sql.value)
  errorText.value = reason
  if (reason !== null || database.value === null) {
    if (database.value === null) errorText.value = t('请先选择数据库')
    return
  }
  running.value = true
  try {
    result.value = await sqlExec({
      instanceId: props.instanceId,
      database: database.value,
      sql: sql.value
    })
    errorText.value = null
    if (result.value.kind === 'exec') {
      message.success(t('已执行，影响 {n} 行', { n: result.value.affected }))
    }
  } catch (e) {
    if (e instanceof ApiError) errorText.value = dbmErrorText(e.code, e.data)
  } finally {
    running.value = false
  }
}

function onExecute(): void {
  if (database.value === null) {
    errorText.value = t('请先选择数据库')
    return
  }
  const reason = sqlRejectReason(sql.value)
  if (reason !== null) {
    errorText.value = reason
    return
  }
  if (!sqlNeedsConfirm(sql.value)) {
    void run()
    return
  }
  dialog.warning({
    title: t('确认执行'),
    content: t('这条语句会修改数据，执行后不能自动撤销。'),
    positiveText: t('执行'),
    negativeText: t('取消'),
    onPositiveClick: () => {
      void run()
    }
  })
}
</script>

<template>
  <n-card size="small" :title="t('SQL 工作台')">
    <div class="bar">
      <n-select
        v-model:value="database"
        :options="dbOptions"
        :placeholder="t('选择数据库')"
        class="db"
      />
      <n-button type="primary" :loading="running" @click="onExecute">{{ t('执行') }}</n-button>
    </div>
    <n-input
      v-model:value="sql"
      type="textarea"
      :placeholder="t('一次只能执行一条语句')"
      :autosize="{ minRows: 4, maxRows: 10 }"
    />
    <n-alert v-if="errorText" type="error" :show-icon="false" class="gap">{{ errorText }}</n-alert>
    <template v-if="result?.kind === 'query'">
      <p class="meta">
        {{ t('返回 {n} 行', { n: result.rows.length }) }}
        <template v-if="result.truncated">{{ t('，只显示前 1000 行') }}</template>
      </p>
      <n-data-table :columns="resultColumns" :data="resultRows" :scroll-x="640" size="small" />
    </template>
  </n-card>
</template>

<style scoped>
.bar {
  display: flex;
  gap: 8px;
  margin-bottom: 8px;
}
.db {
  width: 220px;
}
.gap {
  margin-top: 8px;
}
.meta {
  margin: 8px 0;
}
</style>
