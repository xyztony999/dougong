<script setup lang="ts">
/** PostgreSQL 管理区块，挂在实例清单里，不新开页面。 */
import { computed, h, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { NButton, NPopconfirm } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import {
  databaseCreate,
  databaseDelete,
  databaseList,
  rowList,
  tableList,
  tableStructure
} from '@/api/database'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import type { DataTableItem, DbInstanceItem, TableStructureData } from '@/types/database'
import { dbmErrorText } from '@/types/database'
import SqlWorkbench from './SqlWorkbench.vue'

const props = defineProps<{
  instance: DbInstanceItem
  isAdmin: boolean
}>()

const message = useMessage()
const databases = ref<string[]>([])
const database = ref<string | null>(null)
const tables = ref<DataTableItem[]>([])
const table = ref<string | null>(null)
const structure = ref<TableStructureData | null>(null)
const rows = ref<Record<string, unknown>[]>([])
const rowColumns = ref<string[]>([])
const newName = ref('')
const loading = ref(false)

const governable = computed(
  () => props.instance.connState === 'reachable' && props.instance.credentialsSet
)

function toast(e: unknown): void {
  if (e instanceof ApiError) {
    const text = dbmErrorText(e.code, e.data)
    if (text !== null) message.error(text)
  }
}

async function loadDatabases(): Promise<void> {
  if (!governable.value) return
  loading.value = true
  try {
    const data = await databaseList(props.instance.id)
    databases.value = data.items.map((item) => item.name)
    if (database.value !== null && !databases.value.includes(database.value)) {
      database.value = null
      tables.value = []
    }
  } catch (e) {
    toast(e)
  } finally {
    loading.value = false
  }
}

async function loadTables(): Promise<void> {
  if (!governable.value || database.value === null) return
  try {
    const data = await tableList(props.instance.id, database.value)
    tables.value = data.items
  } catch (e) {
    toast(e)
  }
}

async function openTable(name: string): Promise<void> {
  if (database.value === null) return
  table.value = name
  try {
    structure.value = await tableStructure(props.instance.id, database.value, name)
    if (!props.isAdmin) {
      rows.value = []
      return
    }
    const data = await rowList({
      instanceId: props.instance.id,
      database: database.value,
      table: name,
      page: 1,
      pageSize: 20
    })
    rowColumns.value = data.columns
    rows.value = data.rows
  } catch (e) {
    toast(e)
  }
}

async function onCreate(): Promise<void> {
  const name = newName.value.trim()
  if (name === '') return
  try {
    await databaseCreate({ instanceId: props.instance.id, name, charset: 'UTF8' })
    message.success(t('数据库 {name} 已创建', { name }))
    newName.value = ''
    await loadDatabases()
  } catch (e) {
    toast(e)
  }
}

async function onDrop(name: string): Promise<void> {
  try {
    await databaseDelete(props.instance.id, name)
    message.success(t('数据库 {name} 已删除', { name }))
    if (database.value === name) {
      database.value = null
      tables.value = []
    }
    await loadDatabases()
  } catch (e) {
    toast(e)
  }
}

const dbColumns = computed<DataTableColumns<{ name: string }>>(() => {
  const cols: DataTableColumns<{ name: string }> = [
    { title: t('数据库'), key: 'name' },
    {
      title: '',
      key: 'open',
      width: 100,
      render: (row) =>
        h(NButton, { size: 'small', onClick: () => { database.value = row.name; void loadTables() } }, { default: () => t('查看表') })
    }
  ]
  if (props.isAdmin) {
    cols.push({
      title: '',
      key: 'drop',
      width: 90,
      render: (row) =>
        h(NPopconfirm, { onPositiveClick: () => void onDrop(row.name) }, {
          trigger: () => h(NButton, { size: 'small', type: 'error' }, { default: () => t('删除') }),
          default: () => t('确认删除数据库 {name}？里面的数据会一起删除，且无法恢复。', { name: row.name })
        })
    })
  }
  return cols
})

const tableColumns = computed<DataTableColumns<DataTableItem>>(() => [
  { title: t('表'), key: 'name' },
  {
    title: '',
    key: 'open',
    width: 100,
    render: (row) => h(NButton, { size: 'small', onClick: () => void openTable(row.name) }, { default: () => t('打开') })
  }
])

const structureColumns = computed<DataTableColumns<TableStructureData['columns'][number]>>(() => [
  { title: t('列名'), key: 'column' },
  { title: t('类型'), key: 'type' },
  {
    title: t('可空'),
    key: 'nullable',
    render: (row) => (row.nullable ? t('是') : t('否'))
  }
])

const dataColumns = computed<DataTableColumns<Record<string, unknown>>>(() =>
  rowColumns.value.map((name) => ({
    title: name,
    key: name,
    ellipsis: { tooltip: true },
    render: (row) => (row[name] === null || row[name] === undefined ? t('空') : String(row[name]))
  }))
)

watch(() => props.instance.id, () => {
  database.value = null
  tables.value = []
  table.value = null
  structure.value = null
  rows.value = []
  void loadDatabases()
}, { immediate: true })
</script>

<template>
  <n-card size="small" :title="t('PostgreSQL · {host}', { host: instance.host ?? t('本机') })">
    <n-alert v-if="!governable" type="warning" :title="t('这个实例还不能管理')">
      {{ instance.connState !== 'reachable' ? t('连接不可达。请先到服务管理里启动它。') : t('还没有配置账号密码。请先在上面的清单里配置。') }}
    </n-alert>
    <template v-else>
      <div v-if="isAdmin" class="bar">
        <n-input v-model:value="newName" :placeholder="t('新数据库名称')" class="name" @keyup.enter="onCreate" />
        <n-button type="primary" @click="onCreate">{{ t('新建数据库') }}</n-button>
        <n-button :loading="loading" @click="loadDatabases">{{ t('刷新') }}</n-button>
      </div>
      <n-data-table :columns="dbColumns" :data="databases.map((name) => ({ name }))" size="small" />
      <template v-if="database">
        <h3 class="title">{{ t('{database} 里的表', { database }) }}</h3>
        <n-data-table :columns="tableColumns" :data="tables" size="small" />
      </template>
      <template v-if="table && structure">
        <h3 class="title">{{ t('{table} 的列', { table }) }}</h3>
        <n-data-table size="small" :columns="structureColumns" :data="structure.columns" />
        <template v-if="isAdmin">
          <h3 class="title">{{ t('前 20 行') }}</h3>
          <n-data-table :columns="dataColumns" :data="rows" size="small" />
        </template>
        <n-empty v-else :description="t('数据内容只有管理员可以看')" />
      </template>
      <div v-if="isAdmin" class="workbench">
        <sql-workbench :instance-id="instance.id" :databases="databases" />
      </div>
    </template>
  </n-card>
</template>

<style scoped>
.bar {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
}
.name {
  width: 220px;
}
.title {
  margin: 16px 0 8px;
  font-size: 14px;
}
.workbench {
  margin-top: 16px;
}
</style>
