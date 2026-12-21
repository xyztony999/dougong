<script setup lang="ts">
/**
 * 备份页（PageSpec 4.2，路由 /cron/backup；hybrid·Tab：备份任务 / 备份历史 / 还原记录〔v1.4〕）。
 * Tab1：工具条（新建备份任务 admin / 刷新）+ 任务表（名称/状态列启停开关 admin·NTag readonly/
 * 备份源 Tag 组带引擎显示名/目标/保留份数/调度列停用态「已停用，不调度」/最近执行派生/操作列）。
 * Tab2：历史筛选（任务/状态/触发方式/时间范围 + 刷新，query 一一对应）+ remote 分页表格
 * （耗时与产物大小人性化、running loading 图标、任务已删灰字标——D-12 快照语义）。
 * Tab3（v1.4，PageSpec 4.2.5）：还原记录筛选（任务/状态/来源执行记录编号/仅看回退/时间范围 + 刷新）+
 * remote 分页表格（方式 Tag=手动还原 / 回退自 #{rollbackOf}、源结果文案、快照可用 Tag）；两角色可看；
 * 无自动轮询（进行中结论经还原详情 Drawer 轮询承载）。
 * v0.7（PageSpec v1.1，api v2.0）：状态列受控 NSwitch——开→直接 backupJobEnable、
 * 关→NPopconfirm 确认后才 backupJobDisable（D-16；请求期间开关 loading+行内其余按钮禁用，
 * 失败开关回原值）；停用任务 nextFireAt 恒 null → 调度列「已停用，不调度」（立即备份仍可用）；
 * 备份源 Tag 前置引擎显示名（engine null=实例已移除灰 Tag）；readonly 操作列仅「详情」
 * （只读抽屉，v1.1 起不再整列消失）。
 * v0.8.1（PageSpec v1.4，api v2.4）：执行详情 Drawer「还原此备份」→ 关闭执行详情、打开还原向导
 * （admin 专属宿主）；受理成功 → 切到「还原记录」Tab 重拉 + 新行浅蓝高亮 10s；「已还原 n 次 · 查看记录」
 * → 切 Tab 并以来源执行记录编号预填筛选；还原详情 Drawer 两角色可见（回退 / 删除快照入口 admin 专属）。
 * readonly 子集（ADR-018 负空间）：无新建按钮、无开关（仅 NTag）、无立即备份/编辑/删除；无「还原此备份」
 * 入口与还原向导；还原详情无回退 / 删除快照入口。
 * 刷新纪律：backupJobRun 成功 → message「已开始备份（#runId）」+ 切历史 Tab 重拉 +
 * 新记录行浅蓝高亮 10s；启停成功 → message + 重拉任务清单；历史列表不自动轮询。
 */
import { computed, h, onMounted, onUnmounted, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { NButton, NPopconfirm, NSpin, NSwitch, NTag, NTooltip } from 'naive-ui'
import type { DataTableColumns, PaginationProps, SelectOption } from 'naive-ui'
import { backupJobDelete, backupJobDisable, backupJobEnable, backupJobRun } from '@/api/cron'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { useCronStore } from '@/stores/cron'
import {
  BACKUP_RUN_STATUS,
  BACKUP_SOURCE_TYPE,
  BACKUP_TARGET_TYPE,
  BACKUP_TRIGGER,
  RESTORE_RUN_STATUS,
  dictItem
} from '@/types/enums'
import type { BackupRunStatus, BackupTrigger, DictItem, RestoreRunStatus } from '@/types/enums'
import { CB_ERROR_TEXT, restoreSummaryHasFailure, restoreSummaryText } from '@/types/cron'
import type { BackupJobListItem, BackupRestoreListItem, BackupRunListItem } from '@/types/cron'
import { engineDisplayLabel, sourceRefText } from '@/utils/cronback'
import { formatBytes, formatDateTime, formatDurationMs, formatRelative, toIsoUtc } from '@/utils/format'
import BackupJobDrawer from '../components/BackupJobDrawer.vue'
import BackupJobDetailDrawer from '../components/BackupJobDetailDrawer.vue'
import RunDetailDrawer from '../components/RunDetailDrawer.vue'
import RestoreDetailDrawer from '../components/RestoreDetailDrawer.vue'
import RestoreWizard from '../components/RestoreWizard.vue'

const store = useCronStore()
const authStore = useAuthStore()
const message = useMessage()

/** ---- Tab 框架（懒加载：首次切历史 / 还原记录 Tab 拉取；任务 Tab 由进入页面先行拉取） ---- */
const activeTab = ref<'jobs' | 'runs' | 'restores'>('jobs')

watch(activeTab, (tab) => {
  if (tab === 'runs' && !store.runLoaded) void store.loadRuns()
  if (tab === 'restores' && !store.restoreLoaded) void store.loadRestores()
})

/** ---- Tab 1 表格列（4.2.2） ---- */

function statusTag(map: Readonly<Record<string, DictItem>>, value: string): ReturnType<typeof h> {
  const item = dictItem(map, value)
  return h(NTag, { type: item.tag, size: 'small', bordered: false }, { default: () => item.label })
}

/** 停用确认弹层目标（受控 NPopconfirm：点击开关关闭 → 记录行 id → 确认后才发请求） */
const disableTargetId = ref<number | null>(null)

/** 行级在途（run/delete/enable/disable 互斥——启停请求期间行内其余按钮禁用，4.2.2） */
function rowBusy(row: BackupJobListItem): boolean {
  return (
    store.isInFlight(`backup-run:${row.id}`) ||
    store.isInFlight(`backup-del:${row.id}`) ||
    store.isInFlight(`backup-enable:${row.id}`) ||
    store.isInFlight(`backup-disable:${row.id}`)
  )
}

/**
 * 备份源 Tag 组（sourceSummary 逐项：site_dir green / database blue→info；tooltip 全量 ref）。
 * Gate 2 E1 修复：s.ref 经 utils/cronback 归一恒为 string（后端未产出契约 ref——
 * path/instanceId·database 推导，无可推导 ''）；'' → 仅类型 Tag 不带引用文本；
 * type 未知值走 dictItem 兜底原值呈现（⚠️A14 口径，不崩）。
 * v0.7：database 项前置引擎显示名（engine 经 db_engine 字典映射）；engine=null（实例已移除）
 * → 灰 Tag「实例已移除」；MongoDB 整实例 ref「·*」→「·全部库」。
 */
function sourceCell(row: BackupJobListItem): ReturnType<typeof h> {
  return h(
    'div',
    { class: 'source-tags' },
    row.sourceSummary.map((s, i) => {
      const dict = dictItem(BACKUP_SOURCE_TYPE, s.type)
      if (s.type === 'database' && s.engine === null) {
        const tip = s.ref === '' ? t('实例已移除') : t('实例已移除（{ref}）', { ref: s.ref })
        return h(
          NTooltip,
          { key: i },
          {
            trigger: () =>
              h(NTag, { type: 'default', size: 'small', bordered: false }, { default: () => t('实例已移除') }),
            default: () => tip
          }
        )
      }
      const enginePrefix =
        s.type === 'database' ? (engineDisplayLabel(s.engine) ?? '') : ''
      const refText = sourceRefText(s.ref)
      const label =
        refText === ''
          ? `${enginePrefix}${dict.label}`.trim()
          : s.type === 'site_dir'
            ? t('目录 {path}', { path: refText.length > 18 ? `${refText.slice(0, 18)}…` : refText })
            : `${enginePrefix} ${refText}`.trim()
      return h(
        NTooltip,
        { key: i },
        {
          trigger: () =>
            h(
              NTag,
              { type: dict.tag, size: 'small', bordered: false },
              { default: () => label }
            ),
          default: () => (refText === '' ? dict.label : refText)
        }
      )
    })
  )
}

/**
 * 调度列：scheduleCron 等宽原值 + tooltip 下次执行（读时派生 D-11）；
 * 停用任务 nextFireAt 恒 null（D-16）→ 列内灰字「已停用，不调度」。
 */
function scheduleCell(row: BackupJobListItem): ReturnType<typeof h> {
  if (row.enabled === false) return h('span', { class: 'muted' }, t('已停用，不调度'))
  const inner = h('span', { class: 'mono' }, row.scheduleCron)
  if (row.nextFireAt === null) return inner
  return h(
    NTooltip,
    null,
    { trigger: () => inner, default: () => t('下次执行：{time}', { time: formatDateTime(row.nextFireAt) }) }
  )
}

/**
 * 状态列（v0.7 4.2.2）：admin=受控 NSwitch+文案 Tag——开→直接 backupJobEnable（1 写）、
 * 关→NPopconfirm 确认后才 backupJobDisable（确认框不自带执行，取消不发请求）；
 * 开关受控 `:value`（不 v-model 直改）：请求期间 loading、失败回原值（行内其余按钮同禁）。
 * readonly=NTag 只读（负空间：无开关无停用确认弹窗）。
 */
function enabledCell(row: BackupJobListItem): ReturnType<typeof h> {
  const enabled = row.enabled === true
  const tag = h(
    NTag,
    { type: enabled ? 'success' : 'default', size: 'small', bordered: false },
    { default: () => (enabled ? t('已启用') : t('已停用')) }
  )
  if (!authStore.isAdmin) return tag
  const busy = rowBusy(row)
  const toggleInFlight = store.isInFlight(`backup-enable:${row.id}`) || store.isInFlight(`backup-disable:${row.id}`)
  const sw = h(NSwitch, {
    value: enabled,
    size: 'small',
    loading: toggleInFlight,
    disabled: busy,
    'onUpdate:value': (v: boolean) => onToggleEnabled(row, v)
  })
  return h(
    NPopconfirm,
    {
      show: disableTargetId.value === row.id,
      'onUpdate:show': (v: boolean) => {
        if (!v) disableTargetId.value = null
      },
      onPositiveClick: () => void onDisable(row)
    },
    {
      trigger: () => sw,
      default: () =>
        t('停用后该任务不再按时自动备份（手动立即备份不受影响），直到重新启用。确认停用？')
    }
  )
}

/** 最近执行列：状态 colorTag + finishedAt 相对时间灰字；null=从未执行（D-11 派生） */
function lastRunCell(row: BackupJobListItem): ReturnType<typeof h> {
  if (row.lastRun === null) return h('span', { class: 'muted' }, t('从未执行'))
  return h('div', { class: 'last-run' }, [
    statusTag(BACKUP_RUN_STATUS, row.lastRun.status),
    h('span', { class: 'muted meta-inline' }, formatRelative(row.lastRun.finishedAt))
  ])
}

const jobColumns = computed<DataTableColumns<BackupJobListItem>>(() => {
  const base: DataTableColumns<BackupJobListItem> = [
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    { title: t('名称'), key: 'name', width: 160, ellipsis: { tooltip: true } },
    { title: t('状态'), key: 'enabled', width: 110, render: enabledCell },
    { title: t('备份源'), key: 'sourceSummary', width: 220, render: sourceCell },
    {
      title: t('目标'),
      key: 'target',
      width: 180,
      render: (row) =>
        h('div', { class: 'target-cell' }, [
          statusTag(BACKUP_TARGET_TYPE, row.targetType),
          h('span', { class: 'muted meta-inline mono' }, row.targetBrief)
        ])
    },
    {
      title: t('保留份数'),
      key: 'retentionCount',
      width: 90,
      render: (row) => t('{count} 份', { count: row.retentionCount })
    },
    { title: t('调度'), key: 'scheduleCron', width: 140, render: scheduleCell },
    { title: t('最近执行'), key: 'lastRun', width: 170, render: lastRunCell }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 220,
      fixed: 'right',
      render: (row) => {
        const runKey = `backup-run:${row.id}`
        const delKey = `backup-del:${row.id}`
        const runInFlight = store.isInFlight(runKey)
        const delInFlight = store.isInFlight(delKey)
        const busy = rowBusy(row)
        // 前端预警：lastRun=running 禁用（服务端 I-01/CB_006 权威兜底）；
        // 启用与停用任务均可用（v0.7 I-11——恒显）
        const running = row.lastRun?.status === 'running'
        const runBtn = running
          ? h(
              NTooltip,
              null,
              {
                trigger: () =>
                  h(
                    NButton,
                    { size: 'small', type: 'primary', ghost: true, disabled: true },
                    { default: () => t('立即备份') }
                  ),
                default: () => t('执行中')
              }
            )
          : h(
              NButton,
              {
                size: 'small',
                type: 'primary',
                ghost: true,
                loading: runInFlight,
                disabled: busy && !runInFlight,
                onClick: () => void onRunNow(row)
              },
              { default: () => t('立即备份') }
            )
        return h('div', { class: 'row-actions' }, [
          runBtn,
          h(
            NButton,
            {
              size: 'small',
              disabled: busy,
              onClick: () => store.openBackupForm(row)
            },
            { default: () => t('编辑') }
          ),
          h(
            NPopconfirm,
            { onPositiveClick: () => void onDelete(row) },
            {
              trigger: () =>
                h(
                  NButton,
                  { size: 'small', type: 'error', ghost: true, loading: delInFlight, disabled: busy && !delInFlight },
                  { default: () => t('删除') }
                ),
              // FR-09 不级联语义的用户可知会项（PageSpec 4.2.3 原文）
              default: () =>
                t('确认删除该备份任务？既有执行历史与产物将保留（按保留份数自然轮转）。')
            }
          )
        ])
      }
    })
  } else {
    // readonly（v1.1 负空间修订）：操作列仅「详情」（只读抽屉入口；立即备份/编辑/删除不渲染）
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 80,
      fixed: 'right',
      render: (row) =>
        h(
          NButton,
          { size: 'small', text: true, type: 'primary', onClick: () => openJobInfo(row) },
          { default: () => t('详情') }
        )
    })
  }
  return base
})

const jobScrollX = computed(() => (authStore.isAdmin ? 1350 : 1210))

function jobRowKey(row: BackupJobListItem): number {
  return row.id
}

/** ---- Tab 1 写动作（4.2.3 在途互斥；CB_006 执行互斥/CB_004 实况已删） ---- */

async function onRunNow(row: BackupJobListItem): Promise<void> {
  const key = `backup-run:${row.id}`
  store.setInFlight(key)
  try {
    const { runId } = await backupJobRun({ jobId: row.id })
    message.success(t('已开始备份（执行记录 #{id}）', { id: runId }))
    activeTab.value = 'runs' // 自动切换到备份历史 Tab（第 2 节纪律表）
    await store.loadRuns()
    store.markHighlight(runId) // 新记录行浅蓝高亮 10s
  } catch (e) {
    if (e instanceof ApiError && e.is('CB_006')) {
      message.warning(CB_ERROR_TEXT['CB_006']) // 执行互斥（I-01 手动侧）
      return
    }
    if (e instanceof ApiError && e.is('CB_004')) {
      message.warning(CB_ERROR_TEXT['CB_004'])
      void store.loadBackupJobs()
    }
  } finally {
    store.releaseInFlight(key)
  }
}

async function onDelete(row: BackupJobListItem): Promise<void> {
  const key = `backup-del:${row.id}`
  store.setInFlight(key)
  try {
    await backupJobDelete({ jobId: row.id })
    message.success(t('备份任务已删除（执行历史与产物保留至自身轮转）'))
    await store.loadBackupJobs()
  } catch (e) {
    if (e instanceof ApiError && e.is('CB_004')) {
      message.warning(CB_ERROR_TEXT['CB_004'])
      void store.loadBackupJobs()
    }
  } finally {
    store.releaseInFlight(key)
  }
}

/** ---- 状态列启停（v0.7 D-16：开→直接 enable；关→NPopconfirm 确认后才 disable） ---- */

/** 开关点击统一入口：开=直接启用（无破坏性）；关=只弹出停用确认层（不自带执行） */
function onToggleEnabled(row: BackupJobListItem, target: boolean): void {
  if (target) {
    void onEnable(row)
    return
  }
  disableTargetId.value = row.id
}

/** 开关受控（:value=row.enabled）：请求期间 loading、失败回原值（不本地乐观翻转） */
async function onEnable(row: BackupJobListItem): Promise<void> {
  const key = `backup-enable:${row.id}`
  store.setInFlight(key)
  try {
    await backupJobEnable({ jobId: row.id })
    message.success(t('已启用'))
    await store.loadBackupJobs() // 启用状态列/下次执行随之刷新（第 2 节纪律表）
  } catch (e) {
    if (e instanceof ApiError && e.is('CB_004')) {
      message.warning(CB_ERROR_TEXT['CB_004'])
      void store.loadBackupJobs()
    }
    // 其余错误拦截器统一提示；开关受控自动回原值
  } finally {
    store.releaseInFlight(key)
  }
}

async function onDisable(row: BackupJobListItem): Promise<void> {
  disableTargetId.value = null // 确认框关闭后再发请求（确认按钮只触发这一个写请求）
  const key = `backup-disable:${row.id}`
  store.setInFlight(key)
  try {
    await backupJobDisable({ jobId: row.id })
    message.success(t('已停用'))
    await store.loadBackupJobs()
  } catch (e) {
    if (e instanceof ApiError && e.is('CB_004')) {
      message.warning(CB_ERROR_TEXT['CB_004'])
      void store.loadBackupJobs()
    }
  } finally {
    store.releaseInFlight(key)
  }
}

/** ---- readonly 备份任务详情只读抽屉（v1.1：触发→抽屉→backupJobDetail→只读呈现） ---- */
const jobInfoVisible = ref(false)
const jobInfoId = ref<number | null>(null)

function openJobInfo(row: BackupJobListItem): void {
  jobInfoId.value = row.id
  jobInfoVisible.value = true
}

/** ---- Tab 2 备份历史（4.2.4：筛选 query 一一对应 + remote 分页） ---- */

const jobIdFilter = ref<number | null>(store.listParams.jobId)
const statusFilter = ref<BackupRunStatus | null>(store.listParams.status)
const triggerFilter = ref<BackupTrigger | null>(store.listParams.trigger)
const range = ref<[number, number] | null>(null)

const statusOptions = computed<SelectOption[]>(() =>
  (Object.keys(BACKUP_RUN_STATUS) as BackupRunStatus[]).map((v) => ({
    label: BACKUP_RUN_STATUS[v].label,
    value: v
  }))
)
const triggerOptions = computed<SelectOption[]>(() =>
  (Object.keys(BACKUP_TRIGGER) as BackupTrigger[]).map((v) => ({
    label: BACKUP_TRIGGER[v].label,
    value: v
  }))
)

/**
 * 任务下拉：options=backupJobList 动态装配；已删任务不可得——当前筛选值不在清单时
 * 以「#{id}」灰字 label 呈现（api D-12 弱引用如实）。
 */
const jobFilterOptions = computed<SelectOption[]>(() => {
  const options: SelectOption[] = store.backupJobItems.map((j) => ({
    label: j.name,
    value: j.id
  }))
  const current = jobIdFilter.value
  if (current !== null && !store.backupJobItems.some((j) => j.id === current)) {
    options.unshift({ label: t('#{id}（任务已删）', { id: current }), value: current, disabled: false })
  }
  return options
})

watch(jobIdFilter, (v) => store.setRunFilter({ jobId: v }))
watch(statusFilter, (v) => store.setRunFilter({ status: v }))
watch(triggerFilter, (v) => store.setRunFilter({ trigger: v }))
watch(range, (v) =>
  store.setRunFilter({
    from: v === null ? undefined : toIsoUtc(v[0]),
    to: v === null ? undefined : toIsoUtc(v[1], true)
  })
)

/** 任务列：jobName 快照 + 已删灰字小标（jobId 不在当前任务清单 → 任务已删，D-12） */
function jobDeleted(jobId: number): boolean {
  return store.backupJobItems.some((j) => j.id === jobId) === false
}

const runColumns = computed<DataTableColumns<BackupRunListItem>>(() => [
  { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
  {
    title: t('任务'),
    key: 'jobName',
    width: 150,
    render: (row) =>
      h('div', { class: 'job-cell' }, [
        h('span', null, row.jobName),
        jobDeleted(row.jobId)
          ? h('span', { class: 'muted meta-inline' }, t('任务已删'))
          : null
      ])
  },
  {
    title: t('触发方式'),
    key: 'trigger',
    width: 100,
    render: (row) => statusTag(BACKUP_TRIGGER, row.trigger)
  },
  {
    title: t('状态'),
    key: 'status',
    width: 110,
    render: (row) =>
      h('div', { class: 'status-cell' }, [
        statusTag(BACKUP_RUN_STATUS, row.status),
        row.status === 'running' ? h(NSpin, { size: 12 }) : null // running 行附 loading 图标
      ])
  },
  { title: t('开始时间'), key: 'startedAt', width: 170, render: (row) => formatDateTime(row.startedAt) },
  {
    title: t('耗时'),
    key: 'durationMs',
    width: 100,
    render: (row) =>
      row.status === 'running' ? h('span', { class: 'muted' }, '—') : formatDurationMs(row.durationMs)
  },
  {
    title: t('产物大小'),
    key: 'artifactSize',
    width: 110,
    align: 'right',
    render: (row) => formatBytes(row.artifactSize)
  },
  {
    title: t('操作'),
    key: 'actions',
    width: 100,
    fixed: 'right',
    render: (row) =>
      h(
        NButton,
        {
          size: 'small',
          text: true,
          type: 'primary',
          onClick: () => store.openRunDetail(row.id)
        },
        { default: () => t('详情') }
      )
  }
])
const runScrollX = 1000

function runRowKey(row: BackupRunListItem): number {
  return row.id
}

/** 立即备份新记录行浅蓝高亮（10s，PageSpec 第 2 节纪律表；rgba 随主题叠加） */
function runRowClass(row: BackupRunListItem): string {
  return store.highlightRunId === row.id ? 'fresh-row' : ''
}

const pagination = computed<PaginationProps>(() => ({
  page: store.listParams.page,
  pageSize: store.listParams.pageSize,
  itemCount: store.runTotal,
  showSizePicker: true,
  pageSizes: [20, 50, 100],
  onChange: (page: number) => store.setRunPage(page),
  onUpdatePageSize: (pageSize: number) => store.setRunPageSize(pageSize)
}))

/** ---- Tab 3 还原记录（v1.4，PageSpec 4.2.5：筛选 query 一一对应 + remote 分页；无自动轮询） ---- */

const restoreJobIdFilter = ref<number | null>(store.restoreListParams.jobId)
const restoreStatusFilter = ref<RestoreRunStatus | null>(store.restoreListParams.status)
const restoreRunIdFilter = ref<number | null>(store.restoreListParams.runId)
const restoreRollbackOnly = ref<boolean>(store.restoreListParams.rollbackOnly)
const restoreRange = ref<[number, number] | null>(null)

const restoreStatusOptions = computed<SelectOption[]>(() =>
  (Object.keys(RESTORE_RUN_STATUS) as RestoreRunStatus[]).map((v) => ({
    label: RESTORE_RUN_STATUS[v].label,
    value: v
  }))
)

/** 任务下拉：同 4.2.4（backupJobList 动态装配；已删任务「#{id}」如实） */
const restoreJobFilterOptions = computed<SelectOption[]>(() => {
  const options: SelectOption[] = store.backupJobItems.map((j) => ({
    label: j.name,
    value: j.id
  }))
  const current = restoreJobIdFilter.value
  if (current !== null && !store.backupJobItems.some((j) => j.id === current)) {
    options.unshift({ label: t('#{id}（任务已删）', { id: current }), value: current, disabled: false })
  }
  return options
})

/**
 * 筛选控件 → store（带守卫：store 值已一致时不重拉——「查看记录」链接经 store 改筛选后再同步本地控件，
 * 避免同一次变更触发两次请求）。
 */
watch(restoreJobIdFilter, (v) => {
  if (store.restoreListParams.jobId !== v) store.setRestoreFilter({ jobId: v })
})
watch(restoreStatusFilter, (v) => {
  if (store.restoreListParams.status !== v) store.setRestoreFilter({ status: v })
})
watch(restoreRunIdFilter, (v) => {
  if (store.restoreListParams.runId !== (v ?? null)) store.setRestoreFilter({ runId: v ?? null })
})
watch(restoreRollbackOnly, (v) => {
  if (store.restoreListParams.rollbackOnly !== v) store.setRestoreFilter({ rollbackOnly: v })
})
watch(restoreRange, (v) =>
  store.setRestoreFilter({
    from: v === null ? undefined : toIsoUtc(v[0]),
    to: v === null ? undefined : toIsoUtc(v[1], true)
  })
)

/** store 筛选被页面外（「查看记录」链接）改写时同步本地控件 */
watch(
  () => store.restoreListParams.runId,
  (v) => {
    restoreRunIdFilter.value = v
  }
)
watch(
  () => store.restoreListParams.jobId,
  (v) => {
    restoreJobIdFilter.value = v
  }
)

const restoreColumns = computed<DataTableColumns<BackupRestoreListItem>>(() => [
  { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
  {
    title: t('编号'),
    key: 'id',
    width: 90,
    render: (row) => h('span', { class: 'mono' }, String(row.id))
  },
  {
    title: t('任务'),
    key: 'jobName',
    width: 150,
    render: (row) =>
      h('div', { class: 'job-cell' }, [
        h('span', null, row.jobName),
        jobDeleted(row.jobId) ? h('span', { class: 'muted meta-inline' }, t('任务已删')) : null
      ])
  },
  {
    title: t('来源执行'),
    key: 'runId',
    width: 110,
    render: (row) => h('span', { class: 'mono' }, `#${row.runId}`)
  },
  {
    // 方式（局部常量）：rollbackOf=null → 手动还原 gray；非空 → 回退自 #{rollbackOf} blue
    title: t('方式'),
    key: 'rollbackOf',
    width: 130,
    render: (row) =>
      h(
        NTag,
        { type: row.rollbackOf === null ? 'default' : 'info', size: 'small', bordered: false },
        {
          default: () =>
            row.rollbackOf === null
              ? t('手动还原')
              : t('回退自 #{id}', { id: row.rollbackOf })
        }
      )
  },
  { title: t('发起人'), key: 'requestedBy', width: 100, ellipsis: { tooltip: true } },
  {
    title: t('状态'),
    key: 'status',
    width: 110,
    render: (row) =>
      h('div', { class: 'status-cell' }, [
        statusTag(RESTORE_RUN_STATUS, row.status),
        row.status === 'running' ? h(NSpin, { size: 12 }) : null // running 行附 loading 图标
      ])
  },
  { title: t('开始时间'), key: 'startedAt', width: 170, render: (row) => formatDateTime(row.startedAt) },
  {
    title: t('耗时'),
    key: 'durationMs',
    width: 100,
    render: (row) =>
      row.status === 'running' ? h('span', { class: 'muted' }, '—') : formatDurationMs(row.durationMs)
  },
  {
    // 源结果：全成功「{n} 个源全部成功」；否则「{s} 成功 · {f} 失败 · {k} 跳过」（失败数非零时红色）
    title: t('源结果'),
    key: 'summary',
    width: 170,
    render: (row) =>
      h(
        'span',
        { class: restoreSummaryHasFailure(row.summary) ? 'failed-mark' : '' },
        restoreSummaryText(row.summary)
      )
  },
  {
    title: t('快照'),
    key: 'snapshotAvailable',
    width: 90,
    render: (row) =>
      row.snapshotAvailable
        ? h(NTag, { type: 'success', size: 'small', bordered: false }, { default: () => t('可用') })
        : h(NTag, { size: 'small', bordered: false }, { default: () => t('无') })
  },
  {
    title: t('操作'),
    key: 'actions',
    width: 100,
    fixed: 'right',
    // 回退 / 删除快照入口在还原详情 Drawer 内（须读 canRollback），不进列表
    render: (row) =>
      h(
        NButton,
        {
          size: 'small',
          text: true,
          type: 'primary',
          onClick: () => store.openRestoreDetail(row.id)
        },
        { default: () => t('详情') }
      )
  }
])
const restoreScrollX = 1340

function restoreRowKey(row: BackupRestoreListItem): number {
  return row.id
}

/** 发起还原 / 回退后新记录行浅蓝高亮（10s，第 2 节纪律表） */
function restoreRowClass(row: BackupRestoreListItem): string {
  return store.highlightRestoreId === row.id ? 'fresh-row' : ''
}

const restorePagination = computed<PaginationProps>(() => ({
  page: store.restoreListParams.page,
  pageSize: store.restoreListParams.pageSize,
  itemCount: store.restoreTotal,
  showSizePicker: true,
  pageSizes: [20, 50, 100],
  onChange: (page: number) => store.setRestorePage(page),
  onUpdatePageSize: (pageSize: number) => store.setRestorePageSize(pageSize)
}))

/** 执行详情 Drawer「还原此备份」：关闭执行详情、打开还原向导（PageSpec 5.4 入口；admin 专属宿主） */
function onStartRestore(payload: { runId: number; jobName: string; startedAt: string | null }): void {
  store.closeRunDrawer()
  store.openRestoreWizard(payload.runId, payload.jobName, payload.startedAt)
}

/** 还原受理成功：切到「还原记录」Tab 重拉 + 新行浅蓝高亮 10s（第 2 节纪律表） */
function onRestoreStarted(restoreRunId: number): void {
  activeTab.value = 'restores'
  void store.loadRestores()
  store.markRestoreHighlight(restoreRunId)
}

/** 执行详情「已还原 n 次 · 查看记录」：切 Tab 并以来源执行记录编号预填筛选 */
function onViewRestores(runId: number): void {
  activeTab.value = 'restores'
  store.setRestoreFilter({ runId })
}

/** ---- 生命周期（进入页面 backupJobList——历史筛选/已删判定亦依赖；卸载清 Drawer/表单/inFlight/高亮） ---- */

onMounted(() => {
  void store.loadBackupJobs()
})

onUnmounted(() => {
  disableTargetId.value = null
  jobInfoVisible.value = false
  jobInfoId.value = null
  store.resetBackupView()
})
</script>

<template>
  <div class="page">
    <n-card size="small">
      <n-tabs v-model:value="activeTab" type="line">
        <!-- Tab 1 备份任务（4.2.1 工具条 + 4.2.2 表格） -->
        <n-tab-pane name="jobs" :tab="t('备份任务')">
          <div class="controls-row">
            <!-- 新建入口 admin 专属（readonly 负空间：按钮不渲染） -->
            <n-button
              v-if="authStore.isAdmin"
              type="primary"
              :disabled="store.hasInFlight"
              @click="store.openBackupForm(null)"
            >
              {{ t('新建备份任务') }}
            </n-button>
            <n-button :loading="store.backupJobLoading" @click="store.loadBackupJobs()">{{ t('刷新') }}</n-button>
          </div>
          <n-data-table
            :columns="jobColumns"
            :data="store.backupJobItems"
            :loading="store.backupJobLoading"
            :scroll-x="jobScrollX"
            :row-key="jobRowKey"
          >
            <template #empty>
              <n-empty :description="t('暂无备份任务')" class="empty" />
            </template>
          </n-data-table>
        </n-tab-pane>

        <!-- Tab 2 备份历史（4.2.4：筛选 + remote 分页；无自动轮询） -->
        <n-tab-pane name="runs" :tab="t('备份历史')">
          <div class="controls-row">
            <n-select
              v-model:value="jobIdFilter"
              clearable
              filterable
              :options="jobFilterOptions"
              class="ctrl-filter"
              :placeholder="t('任务（空=全部）')"
            />
            <n-select
              v-model:value="statusFilter"
              clearable
              :options="statusOptions"
              class="ctrl-filter"
              :placeholder="t('状态（空=全部）')"
            />
            <n-select
              v-model:value="triggerFilter"
              clearable
              :options="triggerOptions"
              class="ctrl-filter"
              :placeholder="t('触发方式（空=全部）')"
            />
            <n-date-picker
              v-model:value="range"
              type="datetimerange"
              clearable
              class="ctrl-range"
            />
            <n-button :loading="store.runLoading" @click="store.loadRuns()">{{ t('刷新') }}</n-button>
          </div>
          <n-data-table
            remote
            :columns="runColumns"
            :data="store.runItems"
            :loading="store.runLoading"
            :scroll-x="runScrollX"
            :row-key="runRowKey"
            :row-class-name="runRowClass"
            :pagination="pagination"
          >
            <template #empty>
              <n-empty :description="t('暂无备份执行记录')" class="empty" />
            </template>
          </n-data-table>
        </n-tab-pane>

        <!-- Tab 3 还原记录（v1.4，PageSpec 4.2.5：筛选 + remote 分页；两角色可看；无自动轮询） -->
        <n-tab-pane name="restores" :tab="t('还原记录')">
          <div class="controls-row">
            <n-select
              v-model:value="restoreJobIdFilter"
              clearable
              filterable
              :options="restoreJobFilterOptions"
              class="ctrl-filter"
              :placeholder="t('任务（空=全部）')"
            />
            <n-select
              v-model:value="restoreStatusFilter"
              clearable
              :options="restoreStatusOptions"
              class="ctrl-filter"
              :placeholder="t('状态（空=全部）')"
            />
            <n-input-number
              v-model:value="restoreRunIdFilter"
              clearable
              :min="1"
              :precision="0"
              class="ctrl-number"
              :placeholder="t('来源执行记录编号')"
            />
            <n-checkbox v-model:checked="restoreRollbackOnly">{{ t('仅看回退') }}</n-checkbox>
            <n-date-picker
              v-model:value="restoreRange"
              type="datetimerange"
              clearable
              class="ctrl-range"
            />
            <n-button :loading="store.restoreLoading" @click="store.loadRestores()">{{ t('刷新') }}</n-button>
          </div>
          <n-data-table
            remote
            :columns="restoreColumns"
            :data="store.restoreItems"
            :loading="store.restoreLoading"
            :scroll-x="restoreScrollX"
            :row-key="restoreRowKey"
            :row-class-name="restoreRowClass"
            :pagination="restorePagination"
          >
            <template #empty>
              <n-empty :description="t('暂无还原记录')" class="empty" />
            </template>
          </n-data-table>
        </n-tab-pane>
      </n-tabs>
    </n-card>

    <!-- 新建/编辑备份任务 Drawer（admin 专属；readonly 不渲染宿主——负空间第 2 节） -->
    <backup-job-drawer
      v-if="authStore.isAdmin"
      v-model:show="store.backupFormVisible"
      @changed="store.loadBackupJobs()"
    />

    <!-- 备份任务详情只读抽屉（readonly 专属，v1.1：操作列「详情」→ backupJobDetail 只读呈现） -->
    <backup-job-detail-drawer
      v-if="!authStore.isAdmin"
      v-model:show="jobInfoVisible"
      :job-id="jobInfoId"
    />

    <!-- 执行详情 Drawer（两角色可见；readonly 产物清单可见、下载按钮与「还原此备份」不渲染——负空间） -->
    <run-detail-drawer
      v-model:show="store.runDrawerVisible"
      @restore="onStartRestore"
      @view-restores="onViewRestores"
    />

    <!-- 还原向导（v1.4，admin 专属——readonly 不渲染宿主；入口=执行详情「还原此备份」） -->
    <restore-wizard v-if="authStore.isAdmin" @started="onRestoreStarted" />

    <!-- 还原详情 Drawer（v1.4，两角色可见；回退 / 删除快照入口 admin 专属——readonly 负空间） -->
    <restore-detail-drawer v-model:show="store.restoreDrawerVisible" />
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.controls-row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 8px;
}
.ctrl-filter {
  width: 180px;
}
.ctrl-range {
  width: 340px;
}
.ctrl-number {
  width: 170px;
}
.muted {
  opacity: 0.55;
}
/* 源结果失败数非零时红色标注（PageSpec 4.2.5） */
:deep(.failed-mark) {
  color: var(--dg-stop);
}
.mono {
  font-family: var(--dg-font-mono);
  font-size: 12px;
}
.meta-inline {
  font-size: 12px;
  margin-left: 6px;
}
.source-tags {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-wrap: wrap;
}
.target-cell,
.last-run,
.status-cell,
.job-cell {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-wrap: wrap;
}
.row-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}
.empty {
  padding: 24px 0;
}
/* 立即备份新记录行高亮（PageSpec 第 2 节；primary 12% 语义淡底，随明暗主题走 --dg-* 令牌） */
:deep(.fresh-row td) {
  background: color-mix(in srgb, var(--dg-primary) 12%, transparent);
}
</style>
