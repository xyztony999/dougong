<script setup lang="ts">
/**
 * 新建/编辑备份任务 Drawer（PageSpec 5.3 v1.1；admin 专属，readonly 无入口不渲染宿主）。
 * 宽 720px 右侧 Drawer：名称 / 备份源动态行组（站点目录 NSelect multiple + 数据库
 * 实例+库 NSelect，联动数据源=site-mgmt /sites/site/list 与 database-mgmt
 * /db/{instance,database}/list、/db/mdb/list 既有接口，api 1.2⑦）/ 目标类型 radio
 * 条件显隐字段组（local 绝对路径 / rsync host·user·port·path，MVP ssh 免密无凭据 D-06）/
 * 保留份数 1-100 / 调度表达式（复用 jobValidate 校验预览，D2 口径-2 双消费）。
 *
 * v0.7（api v2.0 D-15，编辑回填偏差已消除）：编辑态打开 → 抽屉表单 loading 并调用
 * backupJobDetail → 逐字段还原（name/retentionCount/scheduleCron 直填；sourceItems
 * 按 path 归并为站点多选一行、按 instanceId 归并为数据库行且 database 并入库多选——
 * 无 database 键=整实例库选择留空；targetConfig 按 targetType 还原，rsync port 服务端
 * 已把缺省归一 22）；联动清单拉取后「已不存在」的站点目录/实例值以灰色禁用项保留可见，
 * 保存前须由操作者移除或替换（服务端 CB_001 兜底）。原 v1.0「整体替换提示」NAlert 删除。
 * 启用状态编辑态只读展示（update 不含 enabled，D-16）——停用态说明文案引导回列表开关。
 *
 * 可备份引擎门槛（v0.7 D-18/I-12 前端镜像；v0.8.0 v2.3 +postgres）：实例下拉仅列
 * engine∈mysql/mariadb/mongodb/postgres（redis 不出现）；mongodb / postgres 且
 * connMode=socket 的实例选项禁用 + tooltip 提示改用 TCP；MongoDB 库清单走
 * /db/mdb/list（未选库=整实例单归档），MySQL 族与 PostgreSQL 走 /db/database/list
 * （未选库=整实例逐库备份）；服务端 CB_001 field=sourceItems 的 message 以
 * message.error 呈现服务端原文（如「Redis 实例不支持作为备份源」）。
 */
import { computed, h, reactive, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import type { FormInst, FormRules, SelectOption } from 'naive-ui'
import type { VNode } from 'vue'
import { NTag, NTooltip } from 'naive-ui'
import { backupJobCreate, backupJobUpdate } from '@/api/cron'
import { databaseList, instanceList, mongoDatabaseList } from '@/api/database'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { siteList } from '@/api/site'
import { useCronStore } from '@/stores/cron'
import { isFieldErrorList } from '@/types/auth'
import type { DbInstanceItem } from '@/types/database'
import type { SiteListItem } from '@/types/site'
import { CB_ERROR_TEXT, cronValidateErrors } from '@/types/cron'
import type { BackupJobDetailData, BackupSourceItem, BackupTargetConfig } from '@/types/cron'
import { backupSocketUnsupported, backupableEngine, engineDisplayLabel } from '@/utils/cronback'
import ExprPreview from './ExprPreview.vue'
import { useExprValidate } from '../expr-validate'

/** 备份源动态行（表单视图模型；提交时映射为 BackupSourceItem[]） */
type SourceRow =
  | { kind: 'site_dir'; paths: string[] }
  | { kind: 'database'; instanceId: number | null; databases: string[] }

/** 保留份数 UI 初始值（服务端无默认值必填；水位语义 I-05） */
const RETENTION_DEFAULT = 7

/** socket 方式 MongoDB / PostgreSQL 选项禁用提示（PageSpec 5.3 原文；两引擎同口径 D-18） */
const socketBackupHint = computed(() =>
  t('该实例为本机套接字连接方式，暂不支持备份，请改用 TCP 连接方式的实例')
)

const show = defineModel<boolean>('show', { default: false })
const emit = defineEmits<{ changed: [] }>()

const store = useCronStore()
const message = useMessage()

const editing = computed(() => store.editingBackupJob)

const formRef = ref<FormInst | null>(null)
const submitting = ref(false)
const form = reactive({
  name: '',
  targetType: 'local' as 'local' | 'rsync' | 's3',
  localPath: '',
  rsyncHost: '',
  rsyncUser: '',
  rsyncPort: null as number | null,
  rsyncPath: '',
  s3Endpoint: '',
  s3Bucket: '',
  s3Region: '',
  s3AccessKey: '',
  s3Secret: '',
  s3SecretSet: false,
  retentionCount: RETENTION_DEFAULT,
  scheduleCron: ''
})
const sourceRows = ref<SourceRow[]>([{ kind: 'site_dir', paths: [] }])
/** 服务端字段级错误（CB_001/CB_002/CB_005 回填） */
const serverErrors = ref<{ name: string | null; scheduleCron: string | null }>({
  name: null,
  scheduleCron: null
})

const scheduleRef = computed(() => form.scheduleCron)
const preview = useExprValidate(scheduleRef)

/** ---- 联动数据源（开 Drawer 即拉取，不缓存——实况投影口径） ---- */
const siteOptionsBase = ref<SelectOption[]>([])
const instances = ref<DbInstanceItem[]>([])
/** 每实例库清单缓存（Drawer 会话内；实例选定后按引擎拉取，PageSpec 5.3） */
const dbOptionsByInstance = ref<Record<number, SelectOption[]>>({})
const dbLoadingByInstance = ref<Record<number, boolean>>({})
const linkageLoading = ref(false)

/** 编辑回填值不在现清单 → 「{原值}（已不存在）」灰色禁用项保留可见（PageSpec 5.3 回填规则） */
const missingSiteOptions = ref<SelectOption[]>([])
const missingInstanceOptions = ref<SelectOption[]>([])

const siteOptions = computed<SelectOption[]>(() => [...siteOptionsBase.value, ...missingSiteOptions.value])

/** 可备份引擎门槛（D-18 前端镜像）：仅列 mysql/mariadb/mongodb/postgres；mongodb/postgres socket 禁用+tooltip */
const instanceOptions = computed<SelectOption[]>(() => {
  const opts: SelectOption[] = instances.value
    .filter((it) => backupableEngine(it.engine))
    .map((it) => {
      const addr = it.connMode === 'tcp' ? `${it.host ?? ''}:${it.port ?? ''}` : (it.socketPath ?? '')
      const label = `${engineDisplayLabel(it.engine) ?? it.engine} ${addr}`
      if (!backupSocketUnsupported(it.engine, it.connMode)) {
        return { label, value: it.id }
      }
      return {
        label,
        value: it.id,
        disabled: true,
        render: (info: { node: VNode }) =>
          h(NTooltip, null, { trigger: () => info.node, default: () => socketBackupHint.value })
      }
    })
  return [...opts, ...missingInstanceOptions.value]
})

/** 回填值与现清单对账：缺失值补灰色禁用项（不虚构可选项，保存由操作者处置+服务端兜底） */
function mergeMissingOptions(): void {
  const siteValues = new Set(siteOptionsBase.value.map((o) => o.value))
  const missingSites: SelectOption[] = []
  const missingInstances: SelectOption[] = []
  const seenInstances = new Set<number>()
  for (const row of sourceRows.value) {
    if (row.kind === 'site_dir') {
      for (const p of row.paths) {
        if (!siteValues.has(p)) {
          missingSites.push({ label: t('{path}（已不存在）', { path: p }), value: p, disabled: true })
          siteValues.add(p) // 同一路径只补一项
        }
      }
      continue
    }
    if (row.instanceId !== null && !seenInstances.has(row.instanceId)) {
      seenInstances.add(row.instanceId)
      if (!instances.value.some((it) => it.id === row.instanceId)) {
        missingInstances.push({
          label: t('实例 #{id}（已不存在）', { id: row.instanceId }),
          value: row.instanceId,
          disabled: true
        })
      }
    }
  }
  missingSiteOptions.value = missingSites
  missingInstanceOptions.value = missingInstances
}

async function loadLinkage(): Promise<void> {
  linkageLoading.value = true
  try {
    const [sites, insts] = await Promise.all([siteList(), instanceList()])
    siteOptionsBase.value = sites.items.map((s: SiteListItem) => ({
      label: `${s.serverNames[0] ?? s.sourceFile}·${s.root}`,
      value: s.root
    }))
    instances.value = insts.items
    mergeMissingOptions()
  } catch {
    // 拦截器统一提示；下拉空选项自然引导刷新重开（回填值仍以禁用项可见）
  } finally {
    linkageLoading.value = false
  }
}

/** 实例选定后按引擎拉取库清单（api 1.2⑦：mysql 族与 postgres /db/database/list、mongodb /db/mdb/list；未选库=整实例） */
async function onInstanceChange(row: Extract<SourceRow, { kind: 'database' }>): Promise<void> {
  row.databases = []
  const id = row.instanceId
  if (id === null) return
  if (dbOptionsByInstance.value[id] !== undefined) return
  dbLoadingByInstance.value = { ...dbLoadingByInstance.value, [id]: true }
  try {
    const inst = instances.value.find((it) => it.id === id)
    const data =
      inst !== undefined && inst.engine === 'mongodb'
        ? await mongoDatabaseList(id)
        : await databaseList(id)
    dbOptionsByInstance.value = {
      ...dbOptionsByInstance.value,
      [id]: data.items.map((d) => ({ label: d.name, value: d.name }))
    }
  } catch {
    // 拦截器统一提示；可重选实例重试
  } finally {
    const next = { ...dbLoadingByInstance.value }
    delete next[id]
    dbLoadingByInstance.value = next
  }
}

/** ---- 行组操作（I-09：至少 1 行；两类行混合） ---- */
function addSiteRow(): void {
  sourceRows.value.push({ kind: 'site_dir', paths: [] })
}
function addDatabaseRow(): void {
  sourceRows.value.push({ kind: 'database', instanceId: null, databases: [] })
}
function removeRow(index: number): void {
  sourceRows.value.splice(index, 1)
}

/** 视图行 → 契约 sourceItems（site_dir 多选路径逐项展开；database 未选库=整实例） */
const mappedSourceItems = computed<BackupSourceItem[]>(() => {
  const items: BackupSourceItem[] = []
  for (const row of sourceRows.value) {
    if (row.kind === 'site_dir') {
      for (const p of row.paths) items.push({ type: 'site_dir', path: p })
    } else if (row.instanceId !== null) {
      if (row.databases.length === 0) items.push({ type: 'database', instanceId: row.instanceId })
      else
        for (const d of row.databases)
          items.push({ type: 'database', instanceId: row.instanceId, database: d })
    }
  }
  return items
})

function buildTargetConfig(): BackupTargetConfig | null {
  if (form.targetType === 'local') {
    return form.localPath.trim() !== '' ? { path: form.localPath.trim() } : null
  }
  if (form.targetType === 's3') {
    if (
      form.s3Endpoint.trim() === '' ||
      form.s3Bucket.trim() === '' ||
      form.s3Region.trim() === '' ||
      form.s3AccessKey.trim() === ''
    ) {
      return null
    }
    if (form.s3Secret.trim() === '' && !form.s3SecretSet) return null
    const secret = form.s3Secret.trim()
    return {
      endpoint: form.s3Endpoint.trim(),
      bucket: form.s3Bucket.trim(),
      region: form.s3Region.trim(),
      accessKey: form.s3AccessKey.trim(),
      ...(secret !== '' ? { secret } : {})
    }
  }
  if (form.rsyncHost.trim() === '' || form.rsyncUser.trim() === '' || form.rsyncPath.trim() === '') {
    return null
  }
  return form.rsyncPort === null
    ? { host: form.rsyncHost.trim(), user: form.rsyncUser.trim(), path: form.rsyncPath.trim() }
    : {
        host: form.rsyncHost.trim(),
        user: form.rsyncUser.trim(),
        port: form.rsyncPort,
        path: form.rsyncPath.trim()
      }
}

/** 目标字段组结构性预校验（服务端 CB_001 终审，R-14） */
const targetValid = computed(() => buildTargetConfig() !== null)

const rules = computed<FormRules>(() => ({
  name: [
    { required: true, message: t('请输入任务名称'), trigger: 'blur' },
    {
      validator: (_r: unknown, v: string) => v.trim().length <= 64,
      message: t('名称不超过 64 字符'),
      trigger: 'blur'
    }
  ],
  retentionCount: {
    required: true,
    type: 'number',
    message: t('保留份数 1-100'),
    trigger: 'blur'
  }
}))

/** 保存门控（预览为提交前置，PageSpec 5.3；源≥1 行 I-09；目标字段组齐备 I-10；
 * 编辑态 detail 未就绪前不可保存——防止以空表单覆盖原定义） */
const canSave = computed(
  () =>
    form.name.trim() !== '' &&
    form.name.trim().length <= 64 &&
    mappedSourceItems.value.length > 0 &&
    targetValid.value &&
    preview.state.value === 'valid' &&
    !submitting.value &&
    store.backupDetailLoading === false
)

/** 编辑态 detail 回填（D-15）：触发→抽屉 loading→backupJobDetail→逐字段还原→拉联动清单 */
async function fillFromDetail(jobId: number): Promise<void> {
  const ok = await store.loadBackupJobDetail(jobId)
  if (!ok || !show.value) return // CB_004 等：error 通道提示+关抽屉；其余拦截器提示
  const d = store.backupJobDetail
  if (d === null || d.id !== jobId || store.editingBackupJob?.id !== jobId) return // 迟到/已切换目标
  applyDetail(d)
  await loadLinkage()
}

/** 结构化定义还原（PageSpec 5.3 回填规则表） */
function applyDetail(d: BackupJobDetailData): void {
  form.name = d.name
  form.targetType = d.targetType
  form.retentionCount = d.retentionCount
  form.scheduleCron = d.scheduleCron
  // sourceItems 归并：site_dir 按 path 归并为多选一行；database 按 instanceId 归并为一行
  //（无 database 键=整实例，库选择留空——同一实例混合整实例与指定库项时整实例语义优先）
  const sitePaths: string[] = []
  const dbGroups = new Map<number, { whole: boolean; databases: string[] }>()
  for (const item of d.sourceItems) {
    if (item.type === 'site_dir') {
      sitePaths.push(item.path)
      continue
    }
    const g = dbGroups.get(item.instanceId) ?? { whole: false, databases: [] }
    if (item.database === undefined || item.database === '') g.whole = true
    else g.databases.push(item.database)
    dbGroups.set(item.instanceId, g)
  }
  const rows: SourceRow[] = []
  if (sitePaths.length > 0) rows.push({ kind: 'site_dir', paths: sitePaths })
  for (const [id, g] of dbGroups) {
    rows.push({ kind: 'database', instanceId: id, databases: g.whole ? [] : g.databases })
  }
  sourceRows.value = rows.length > 0 ? rows : [{ kind: 'site_dir', paths: [] }]
  // targetConfig 按 targetType 还原（rsync 形态恒含 port——服务端已把缺省归一 22，直填）
  const c = d.targetConfig
  form.s3Secret = ''
  form.s3SecretSet = false
  if (d.targetType === 'rsync' && 'host' in c) {
    form.rsyncHost = c.host
    form.rsyncUser = c.user
    form.rsyncPort = c.port ?? null
    form.rsyncPath = c.path
  } else if (d.targetType === 's3' && 'bucket' in c) {
    form.s3Endpoint = c.endpoint
    form.s3Bucket = c.bucket
    form.s3Region = c.region
    form.s3AccessKey = c.accessKey
    form.s3SecretSet = c.secretSet === true
  } else if ('path' in c) {
    form.localPath = c.path
  }
}

watch(show, (v) => {
  if (!v) return
  serverErrors.value = { name: null, scheduleCron: null }
  dbOptionsByInstance.value = {}
  missingSiteOptions.value = []
  missingInstanceOptions.value = []
  form.name = ''
  form.targetType = 'local'
  form.localPath = ''
  form.rsyncHost = ''
  form.rsyncUser = ''
  form.rsyncPort = null
  form.rsyncPath = ''
  form.s3Endpoint = ''
  form.s3Bucket = ''
  form.s3Region = ''
  form.s3AccessKey = ''
  form.s3Secret = ''
  form.s3SecretSet = false
  form.retentionCount = RETENTION_DEFAULT
  form.scheduleCron = ''
  sourceRows.value = [{ kind: 'site_dir', paths: [] }]
  preview.reset()
  formRef.value?.restoreValidation()
  const job = store.editingBackupJob
  if (job !== null) {
    void fillFromDetail(job.id) // 编辑态：先拉 detail（表单 loading），后拉联动清单
  } else {
    void loadLinkage() // 新建态不调用 backupJobDetail（PageSpec 4.2.1）
  }
})

/** CB_004 文案提示（store 已重拉清单；关闭抽屉由本组件承担——runDrawer 先例） */
watch(
  () => store.backupDetailError,
  (text) => {
    if (text !== null) {
      message.warning(text)
      store.clearBackupDetailError()
      show.value = false
    }
  }
)

/** 编辑态启用状态（detail 只读展示；抽屉内不可修改——update 不含 enabled，D-16） */
const editingEnabled = computed<boolean | null>(() => {
  if (editing.value === null || store.backupJobDetail === null) return null
  return store.backupJobDetail.enabled === true
})

async function onSave(): Promise<void> {
  if (!canSave.value) return
  try {
    await formRef.value?.validate()
  } catch {
    return
  }
  const targetConfig = buildTargetConfig()
  if (targetConfig === null) return
  const payload = {
    name: form.name.trim(),
    sourceItems: mappedSourceItems.value,
    targetType: form.targetType,
    targetConfig,
    retentionCount: form.retentionCount,
    scheduleCron: form.scheduleCron.trim()
  }
  submitting.value = true
  try {
    if (editing.value === null) {
      await backupJobCreate(payload)
      message.success(t('备份任务已创建'))
    } else {
      await backupJobUpdate({ jobId: editing.value.id, ...payload }) // 不含 enabled（D-16）
      message.success(t('备份任务已保存'))
    }
    show.value = false
    emit('changed') // 重拉 backupJobList（含 nextFireAt/lastRun 派生刷新，第 2 节纪律）
  } catch (e) {
    handleError(e)
  } finally {
    submitting.value = false
  }
}

/** CB_001（字段级）/CB_002（段位级）/CB_005（名称）/CB_004（实况已删）分流（PageSpec 第 1 节） */
function handleError(e: unknown): void {
  if (!(e instanceof ApiError)) return
  if (e.is('CB_005')) {
    serverErrors.value.name = CB_ERROR_TEXT['CB_005'] // I-06 名称字段错误（I-06/CB_005 → Drawer 任务名字段错误）
    return
  }
  if (e.is('CB_002')) {
    const errors = cronValidateErrors(e.data)
    serverErrors.value.scheduleCron =
      errors.length > 0 ? errors.join(t('；')) : CB_ERROR_TEXT['CB_002']
    return
  }
  if (e.is('CB_001')) {
    const fields = isFieldErrorList(e.data) ? e.data : []
    serverErrors.value = {
      name: fields.find((f) => f.field === 'name')?.message ?? null,
      scheduleCron: fields.find((f) => f.field === 'scheduleCron')?.message ?? null
    }
    // 其余字段（含 sourceItems——可备份引擎门槛 D-18）：服务端 message 为用户可读句，
    // 逐条原文呈现（如「Redis 实例不支持作为备份源」），不加字段名前缀（PageSpec v1.1）
    const rest = fields.filter((f) => f.field !== 'name' && f.field !== 'scheduleCron')
    if (rest.length > 0) {
      message.error(rest.map((f) => f.message).join(t('；')))
    } else if (fields.length === 0) {
      message.error(CB_ERROR_TEXT['CB_001'])
    }
    return
  }
  if (e.is('CB_004')) {
    message.warning(CB_ERROR_TEXT['CB_004'])
    show.value = false
    emit('changed') // 实况投影：可能已在面板外删除（api D-01 同判）
    return
  }
  const text = CB_ERROR_TEXT[e.code]
  if (text !== undefined) message.error(text)
}
</script>

<template>
  <n-drawer v-model:show="show" :width="720" placement="right">
    <n-drawer-content
      :title="editing === null ? t('新建备份任务') : t('编辑备份任务')"
      closable
    >
      <n-spin :show="store.backupDetailLoading">
        <n-form ref="formRef" :model="form" :rules="rules" label-placement="top">
          <n-form-item :label="t('名称')" path="name" :feedback="serverErrors.name ?? undefined">
            <n-input
              v-model:value="form.name"
              :placeholder="t('≤64 字符；唯一性由服务端校验（编辑态排除自身）')"
              clearable
            />
          </n-form-item>

          <!-- 编辑态启用状态只读展示（v1.1：抽屉内不可修改，update 不含 enabled D-16） -->
          <n-form-item v-if="editing !== null && editingEnabled !== null" :label="t('启用状态')">
            <div class="enabled-line">
              <n-tag :type="editingEnabled ? 'success' : 'default'" size="small" :bordered="false">
                {{ editingEnabled ? t('已启用') : t('已停用') }}
              </n-tag>
              <span v-if="!editingEnabled" class="hint">
                {{ t('该任务已停用，不会按时自动备份；保存不会改变启停状态。可在任务列表的状态开关重新启用。') }}
              </span>
            </div>
          </n-form-item>

          <!-- 备份源动态行组（I-09 至少 1 行；两类行混合） -->
          <n-form-item :label="t('备份源')" :show-feedback="false">
            <div class="source-block">
              <template v-for="(row, i) in sourceRows" :key="i">
                <div v-if="row.kind === 'site_dir'" class="source-row">
                  <n-select
                    v-model:value="row.paths"
                    multiple
                    clearable
                    filterable
                    :options="siteOptions"
                    :loading="linkageLoading"
                    :placeholder="t('站点目录（可多选，取站点根路径）')"
                    class="source-select"
                  />
                  <n-button size="small" quaternary type="error" @click="removeRow(i)">
                    {{ t('移除') }}
                  </n-button>
                </div>
                <div v-else class="source-row db-row">
                  <n-select
                    v-model:value="row.instanceId"
                    clearable
                    filterable
                    :options="instanceOptions"
                    :loading="linkageLoading"
                    :placeholder="t('数据库实例')"
                    class="source-select db-instance"
                    @update:value="() => { void onInstanceChange(row) }"
                  />
                  <n-select
                    v-model:value="row.databases"
                    multiple
                    clearable
                    filterable
                    :options="row.instanceId !== null ? (dbOptionsByInstance[row.instanceId] ?? []) : []"
                    :loading="row.instanceId !== null && dbLoadingByInstance[row.instanceId] === true"
                    :disabled="row.instanceId === null"
                    :placeholder="t('库（未选=整实例）')"
                    class="source-select"
                  />
                  <n-button size="small" quaternary type="error" @click="removeRow(i)">{{ t('移除') }}</n-button>
                </div>
              </template>
              <div class="source-add-row">
                <n-button size="small" dashed @click="addSiteRow()">{{ t('+ 站点目录') }}</n-button>
                <n-button size="small" dashed @click="addDatabaseRow()">{{ t('+ 数据库') }}</n-button>
              </div>
              <div class="hint">
                {{ t('站点目录保存后为路径快照，站点变更不自动跟随；数据库项引用实例（未选库=整实例：MySQL 族与 PostgreSQL 逐库备份，MongoDB 整实例单归档；socket 方式连接的 MongoDB 与 PostgreSQL 实例暂不支持备份）。') }}
              </div>
            </div>
          </n-form-item>

          <!-- 目标类型条件显隐字段组（I-10；rsync 无凭据字段 D-06） -->
          <n-form-item :label="t('目标类型')" path="targetType">
            <n-radio-group v-model:value="form.targetType">
              <n-radio value="local">{{ t('本地目录') }}</n-radio>
              <n-radio value="rsync">{{ t('rsync 远程') }}</n-radio>
              <n-radio value="s3">{{ t('对象存储') }}</n-radio>
            </n-radio-group>
          </n-form-item>
          <template v-if="form.targetType === 'local'">
            <n-form-item :label="t('本地目录（绝对路径）')" path="localPath">
              <n-input
                v-model:value="form.localPath"
                class="mono-input"
                :placeholder="t('如 /var/backups/dugong（须为面板数据目录之外的绝对路径）')"
                clearable
              />
            </n-form-item>
          </template>
          <template v-else-if="form.targetType === 's3'">
            <n-form-item :label="t('服务地址')">
              <n-input
                v-model:value="form.s3Endpoint"
                class="mono-input"
                placeholder="https://s3.oss-cn-hangzhou.aliyuncs.com"
                clearable
              />
            </n-form-item>
            <n-form-item :label="t('存储桶')">
              <n-input v-model:value="form.s3Bucket" :placeholder="t('例如 demo-bucket')" clearable />
            </n-form-item>
            <n-form-item :label="t('地域')">
              <n-input v-model:value="form.s3Region" :placeholder="t('例如 oss-cn-hangzhou')" clearable />
            </n-form-item>
            <n-form-item :label="t('访问密钥 ID')">
              <n-input v-model:value="form.s3AccessKey" class="mono-input" clearable />
            </n-form-item>
            <n-form-item :label="t('访问密钥 Secret')">
              <n-input
                v-model:value="form.s3Secret"
                type="password"
                show-password-on="click"
                :placeholder="form.s3SecretSet ? t('已保存，留空则不修改') : t('只在保存时提交，之后不再显示')"
              />
            </n-form-item>
            <div class="hint">
              {{ t('目录按路径、大小和修改时间增量上传到新的一代；数据库每次全量导出。密钥加密保存，不会回显。兼容阿里云 OSS 的 S3 接口。') }}
            </div>
          </template>
          <template v-else>
            <n-form-item :label="t('主机 host')" path="rsyncHost">
              <n-input v-model:value="form.rsyncHost" :placeholder="t('rsync 目标主机')" clearable />
            </n-form-item>
            <n-form-item :label="t('用户 user')" path="rsyncUser">
              <n-input v-model:value="form.rsyncUser" :placeholder="t('ssh 登录用户')" clearable />
            </n-form-item>
            <n-form-item :label="t('端口 port（可空默认 22）')" path="rsyncPort">
              <n-input-number
                v-model:value="form.rsyncPort"
                :min="1"
                :max="65535"
                placeholder="22"
                class="port-input"
                clearable
              />
            </n-form-item>
            <n-form-item :label="t('远程路径 path')" path="rsyncPath">
              <n-input v-model:value="form.rsyncPath" class="mono-input" :placeholder="t('如 /backups/dugong')" clearable />
            </n-form-item>
          </template>

          <n-form-item :label="t('保留份数（1-100）')" path="retentionCount">
            <n-input-number v-model:value="form.retentionCount" :min="1" :max="100" class="port-input" />
          </n-form-item>

          <n-form-item
            :label="t('调度表达式')"
            path="scheduleCron"
            :feedback="serverErrors.scheduleCron ?? undefined"
          >
            <n-input
              v-model:value="form.scheduleCron"
              class="mono-input"
              :placeholder="t('五段式（分 时 日 月 周）')"
              clearable
            />
          </n-form-item>
          <expr-preview
            :state="preview.state.value"
            :next-fires="preview.nextFires.value"
            :error-text="preview.errorText.value"
          />
        </n-form>
        <div v-if="form.targetType === 'rsync'" class="hint footer-hint">
          {{ t('远程目标经 ssh 免密连接，面板不保存任何账号密码。') }}
        </div>
      </n-spin>

      <template #footer>
        <div class="drawer-footer">
          <n-button :disabled="submitting" @click="show = false">{{ t('取消') }}</n-button>
          <n-button type="primary" :disabled="!canSave" :loading="submitting" @click="onSave()">
            {{ t('保存') }}
          </n-button>
        </div>
      </template>
    </n-drawer-content>
  </n-drawer>
</template>

<style scoped>
.enabled-line {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.source-block {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.source-row {
  display: flex;
  align-items: center;
  gap: 8px;
}
.source-select {
  flex: 1;
  min-width: 0;
}
.db-row .db-instance {
  flex: 0 0 40%;
}
.source-add-row {
  display: flex;
  gap: 8px;
}
.hint {
  font-size: 12px;
  opacity: 0.6;
}
.footer-hint {
  margin-top: 8px;
}
.port-input {
  width: 180px;
}
.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
.mono-input :deep(input) {
  font-family: var(--dg-font-mono);
}
</style>
