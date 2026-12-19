<script setup lang="ts">
/**
 * 运行时项目面板（PageSpec app-mgmt v1.4，ADR-033）：按 runtime 属性实例化——
 * 网站管理页的「Python 项目」「Node 项目」分栏各挂一份。就绪度状态条 + 项目表格
 * （含「健康」列——两角色可见，C6；操作列 admin only）+ 创建表单 + 删除强确认 +
 * 运维 Drawer（概要/参数/日志/健康检查——参数与日志与健康检查配置 admin 专属
 * ⚠️A8/C6）+ 任务 Drawer（running 5s 轮询终态即停，retry 按钮 retryable 态 D-13）；
 * readonly 3 读+14 负空间（ADR-018：健康结论随列表同等可见，配置页签不渲染）。
 *
 * Python 项目：venv + 系统服务（既有行为）。Node 项目：由 PM2 托管进程——状态、
 * 重启次数、内存来自 PM2；开机自启开关开启会同时启动应用、关闭会同时停止应用
 * （PM2 只能用「保存时的运行状态」表达这个设置，所以切换前二次确认）。
 * 健康检查只检查不处置（⚠️A14）：面板不会因健康结论做任何自动动作。
 * UI 文案人话化。
 */
import { computed, h, onMounted, onUnmounted, reactive, ref } from 'vue'
import { NAlert, NButton, NDataTable, NDrawer, NDrawerContent, NEmpty, NForm, NFormItem, NInput, NInputNumber, NModal, NPopconfirm, NSelect, NSwitch, NTabPane, NTabs, NTag, NTooltip, useMessage } from 'naive-ui'
import { storeToRefs } from 'pinia'
import { t } from '@/i18n'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { appCreate, appDelete, appDepsReinstall, appEnvGet, appHealthSave, appLogGet, appParamsSave, appServiceOp, appSiteLink, appTaskRetry } from '@/api/app'
import { ApiError } from '@/api/http'
import { APP_ERROR_TEXT } from '@/types/app'
import { APP_START_MODE, APP_RUNTIME, APP_TASK_ACTION, APP_TASK_STATUS, APP_HEALTH_STATUS } from '@/types/enums'
import { formatTime } from '@/utils/format'
import type { AppHealthView, AppItem, AppStartSpec, AppTaskDetailData } from '@/types/app'
import type { AppRuntime, AppStartMode } from '@/types/enums'
import {
  HEALTH_EXPECTED_STATUS_DEFAULT,
  HEALTH_INTERVAL_DEFAULT,
  healthFieldKey,
  healthTagType,
  healthTooltip,
  healthUnhealthyNote,
  validateHealthExpectedStatus,
  validateHealthInterval,
  validateHealthUrl
} from './healthMeta'

const props = defineProps<{ runtime: AppRuntime }>()

const appStore = useAppStore(props.runtime)
const auth = useAuthStore()
const message = useMessage()
const { items, ready, nodeReady, generatedAt, loading, loaded, loadError, tasks, currentTask } = storeToRefs(appStore)

const isNode = computed(() => props.runtime === 'node')
const isAdmin = computed(() => auth.isAdmin)
const createShow = ref(false)
const deleteShow = ref(false)
const deleteTarget = ref<AppItem | null>(null)
const purgeDir = ref(false)
const deleteConfirmInput = ref('')
const opsShow = ref(false)
const opsTab = ref<'summary' | 'params' | 'logs' | 'health'>('summary')
const opsApp = ref<AppItem | null>(null)
const opsAppId = ref(0)
const envLines = ref<string[]>([])
const envBase = ref<string | null>(null)
const logLines = ref(200)
const logLineOptions = computed(() => [200, 500, 1000].map((n) => ({ label: t('{n} 行', { n }), value: n })))
const logContent = ref('')
const tasksShow = ref(false)
const taskTab = ref<'history' | 'detail'>('history')
const siteDomain = ref('')

/** ---- 健康检查页签（C6；仅 admin 渲染；当前状态区 + 配置表单） ---- */

const healthView = ref<AppHealthView | null>(null)
const healthUrl = ref('')
const healthInterval = ref<number | null>(HEALTH_INTERVAL_DEFAULT)
const healthExpected = ref<number | null>(HEALTH_EXPECTED_STATUS_DEFAULT)
const healthSaving = ref(false)
const healthErrors = ref<{ url?: string; intervalSeconds?: string; expectedStatus?: string }>({})

const healthEnabled = computed(() => healthView.value?.enabled === true)
const healthStatusLabel = computed(() =>
  healthView.value === null ? '' : (APP_HEALTH_STATUS[healthView.value.status]?.label ?? healthView.value.status)
)

/** 打开页签时按应用当前健康配置预填（health 为空=后端未下发，按未配置呈现） */
function prefillHealth(hv: AppHealthView | null | undefined): void {
  healthView.value = hv ?? null
  healthUrl.value = hv?.enabled === true && hv.url != null ? hv.url : ''
  healthInterval.value = hv?.intervalSeconds ?? HEALTH_INTERVAL_DEFAULT
  healthExpected.value = hv?.expectedStatus ?? HEALTH_EXPECTED_STATUS_DEFAULT
  healthErrors.value = {}
}

/** 保存并检查：前端预校验（限本机地址等）→ appHealthSave（保存即同步探测一次）→
 *  状态区以响应直更 + 列表写后刷新一次（保证「健康」列与抽屉一致；仅此一次非轮询） */
async function submitHealth() {
  if (!opsApp.value) return
  const errs: typeof healthErrors.value = {}
  const urlErr = validateHealthUrl(healthUrl.value)
  if (urlErr !== null) errs.url = urlErr
  const intervalErr = validateHealthInterval(healthInterval.value)
  if (intervalErr !== null) errs.intervalSeconds = intervalErr
  const statusErr = validateHealthExpectedStatus(healthExpected.value)
  if (statusErr !== null) errs.expectedStatus = statusErr
  healthErrors.value = errs
  if (Object.keys(errs).length > 0) return // 预校验不过不发请求（越界/外部地址在本地拦截）
  healthSaving.value = true
  try {
    const out = await appHealthSave({
      appId: opsApp.value.id,
      url: healthUrl.value.trim(),
      intervalSeconds: healthInterval.value ?? undefined,
      expectedStatus: healthExpected.value ?? undefined
    })
    healthView.value = out.health
    message.success(t('已保存，当前状态：{status}', { status: APP_HEALTH_STATUS[out.health.status]?.label ?? out.health.status }))
    await refresh()
  } catch (e) {
    applyHealthError(e)
  } finally {
    healthSaving.value = false
  }
}

/** 关闭健康检查（url=null；触发按钮只开 NPopconfirm，确认才执行） */
async function disableHealth() {
  if (!opsApp.value) return
  try {
    const out = await appHealthSave({ appId: opsApp.value.id, url: null })
    healthView.value = out.health
    message.success(t('已关闭健康检查'))
    await refresh()
  } catch (e) {
    message.error(errText(e))
  }
}

/** APP_017 → 按 data.field 定位到对应字段下方显示 data.reason；其余走 errText 通道 */
function applyHealthError(e: unknown): void {
  if (e instanceof ApiError && e.is('APP_017')) {
    const data = e.data as Record<string, unknown> | null
    const key = healthFieldKey(data?.field)
    const reason = typeof data?.reason === 'string' && data.reason !== '' ? data.reason : e.message
    if (key !== null) {
      healthErrors.value = { [key]: reason }
      return
    }
    message.error(reason)
    return
  }
  message.error(errText(e))
}

/** 启动参数的输入值（创建表单与参数页签共用一套形状；参数页签打开时按应用实际保存的值预填） */
const specInput = reactive({ module: 'app', app: 'app', args: '', command: '', file: '', script: 'start' })

const createForm = reactive<{ name: string; dir: string; entry: string; startMode: AppStartMode; listenPort: number; startNow: boolean }>({
  name: '', dir: '', entry: isNode.value ? '' : 'app.py',
  startMode: isNode.value ? 'node_file' : 'preset_fastapi',
  listenPort: isNode.value ? 3000 : 8000, startNow: false
})

const startModeOptions = computed(() =>
  isNode.value
    ? [
        { label: t('启动文件（如 server.js）'), value: 'node_file' },
        { label: t('npm 脚本（npm run <脚本名>）'), value: 'npm_script' }
      ]
    : [
        { label: t('FastAPI 预设（uvicorn）'), value: 'preset_fastapi' },
        { label: t('自定义命令'), value: 'custom' }
      ]
)

/** buildStartSpec 按启动方式取对应字段（其余字段不下发）。必填项为空时返回
 *  undefined——参数页签只改变量时不拿空的启动参数去覆盖已保存的值。 */
function buildStartSpec(mode: AppStartMode, v: typeof specInput, entry: string): AppStartSpec | undefined {
  switch (mode) {
    case 'preset_fastapi':
      return v.module.trim() && v.app.trim() ? { module: v.module.trim(), app: v.app.trim(), args: v.args.trim() } : undefined
    case 'custom':
      return v.command.trim() ? { command: v.command.trim() } : undefined
    case 'node_file':
      return entry.trim() ? { file: entry.trim() } : undefined
    case 'npm_script':
      return v.script.trim() ? { script: v.script.trim() } : undefined
  }
}

/** PM2 状态呈现（原值透传；null=进程未注册） */
const PM2_STATUS_TEXT: Record<string, { text: string; type: 'success' | 'default' | 'error' | 'warning' }> = {
  online: { text: '运行中', type: 'success' },
  stopped: { text: '已停止', type: 'default' },
  errored: { text: '异常', type: 'error' },
  restarting: { text: '重启中', type: 'warning' }
}

/** PM2 状态文案（未注册=null；未知原值透传；调用期经 t 取当前语言） */
function pm2StatusText(status: string | null): string {
  if (status === null) return t('未注册')
  const st = PM2_STATUS_TEXT[status]
  return st === undefined ? status : t(st.text)
}

function formatBytes(n: number | null): string {
  if (n === null) return '—'
  if (n >= 1024 * 1024) return `${(n / 1024 / 1024).toFixed(1)} MB`
  return `${Math.max(1, Math.round(n / 1024))} KB`
}

const columns = computed(() => [
  { title: '#', key: 'idx', width: 56, render: (_r: unknown, i: number) => `${i + 1}` },
    {
      title: t('应用名'), key: 'name', width: 160,
      render: (row: AppItem) =>
        isAdmin.value
          ? h('a', { class: 'app-link', onClick: () => openOps(row) }, row.name)
          : row.name
    },
    { title: t('启动方式'), key: 'startMode', width: 130, render: (r: AppItem) => APP_START_MODE[r.startMode]?.label ?? r.startMode },
    { title: t('端口'), key: 'listenPort', width: 80 },
    {
      title: t('服务状态'), key: 'svc', width: 110,
      render: (r: AppItem) => {
        if (isNode.value) {
          if (r.pm2Status === null) return h(NTag, { type: 'default' }, { default: () => t('未注册') })
          const st = PM2_STATUS_TEXT[r.pm2Status]
          return h(NTag, { type: st?.type ?? 'default' }, { default: () => (st ? t(st.text) : r.pm2Status) })
        }
        if (r.unitFailed) return h(NTag, { type: 'warning' }, { default: () => t('服务异常') })
        if (r.serviceRunning === null) return h(NTag, { type: 'default' }, { default: () => t('未探测') })
        return h(NTag, { type: r.serviceRunning ? 'success' : 'default' }, { default: () => (r.serviceRunning ? t('运行中') : t('已停止')) })
      }
    },
    ...(isNode.value
      ? [{
          title: 'PM2', key: 'pm2', width: 150,
          render: (r: AppItem) => (r.pm2Status === null ? '—' : t('重启 {n} 次 · {memory}', { n: r.restarts ?? 0, memory: formatBytes(r.memoryBytes) }))
        }]
      : []),
    {
      title: t('开机自启'), key: 'auto', width: 90,
      render: (r: AppItem) => {
        if (!isAdmin.value) {
          return h(NTag, { type: r.serviceEnabled ? 'success' : 'default' }, { default: () => (r.serviceEnabled ? t('已自启') : t('未自启')) })
        }
        const sw = () => h(NSwitch, { value: r.serviceEnabled === true, disabled: r.runningTaskId !== null })
        if (isNode.value) {
          // Node 项目：开关会同时启动/停止应用——切换前二次确认。
          const on = r.serviceEnabled === true
          return h(NPopconfirm, { onPositiveClick: () => toggleAuto(r, !on) }, {
            trigger: sw,
            default: () => (on ? t('关闭开机自启会同时停止应用。确定关闭？') : t('开启开机自启会同时启动应用。确定开启？'))
          })
        }
        return h(NSwitch, {
          value: r.serviceEnabled === true,
          onUpdateValue: (v: boolean) => toggleAuto(r, v),
          disabled: r.runningTaskId !== null
        })
      }
    },
    {
      // 健康（C6）：两角色可见（readonly 同数据同配色，tooltip 指路不同）；结论为
      // 打开/刷新列表时刻的快照，无自动轮询（N1-4，手动刷新更新）
      title: t('健康'), key: 'health', width: 90,
      render: (r: AppItem) => {
        if (r.health == null) return '—'
        const d = APP_HEALTH_STATUS[r.health.status]
        const tag = h(NTag, { type: healthTagType(r.health.status) }, { default: () => d?.label ?? r.health.status })
        return h(NTooltip, { trigger: 'hover' }, {
          trigger: () => tag,
          default: () => h('div', { style: 'white-space: pre-line; max-width: 260px' }, healthTooltip(r.health, isAdmin.value))
        })
      }
    },
    {
      title: t('依赖'), key: 'deps', width: 90,
      render: (r: AppItem) => {
        if (isNode.value) {
          if (r.depsInstalled === null) return '—' // 项目里没有 package.json
          return h(NTag, { type: r.depsInstalled ? 'success' : 'default' }, { default: () => (r.depsInstalled ? t('已安装') : t('未安装')) })
        }
        if (!r.venvExists) return h(NTag, { type: 'warning' }, { default: () => t('环境缺失') })
        if (r.depsInstalled === null) return '—'
        return h(NTag, { type: r.depsInstalled ? 'success' : 'default' }, { default: () => (r.depsInstalled ? t('已安装') : t('未安装')) })
      }
    },
    {
      title: t('任务'), key: 'task', width: 100,
      render: (r: AppItem) =>
        r.runningTaskId !== null
          ? h('a', { class: 'app-link', onClick: () => openTask(r.runningTaskId as number) }, t('任务进行中'))
          : '—'
    },
    {
      title: t('站点'), key: 'site', width: 130,
      render: (r: AppItem) => {
        if (r.hasSite === true) return h('a', { class: 'app-link', href: '/sites?tab=site', target: '_blank' }, t('已建站'))
        if (r.hasSite === false) return h(NTooltip, null, { trigger: () => t('仅本机可访问'), default: () => t('可经「建站」反向代理对外暴露') })
        return '—'
      }
    },
    {
      title: t('操作'), key: 'ops', width: 300, fixed: 'right' as const,
      render: (r: AppItem) => {
        if (!isAdmin.value) return null
        const btns: ReturnType<typeof h>[] = []
        if (r.serviceRunning !== false && r.serviceRunning !== null) {
          btns.push(h(NPopconfirm, { onPositiveClick: () => doService(r, 'stop') }, { trigger: () => h(NButton, { size: 'small' }, { default: () => t('停止') }), default: () => t('停止该应用？') }))
          btns.push(h(NPopconfirm, { onPositiveClick: () => doService(r, 'restart') }, { trigger: () => h(NButton, { size: 'small' }, { default: () => t('重启') }), default: () => t('重启该应用？') }))
        } else {
          btns.push(h(NButton, { size: 'small', onClick: () => doService(r, 'start') }, { default: () => t('启动') }))
        }
        const depsDisabled = isNode.value ? r.depsInstalled === null || r.runningTaskId !== null : !r.venvExists || r.runningTaskId !== null
        btns.push(h(NPopconfirm, { onPositiveClick: () => doDeps(r) }, {
          trigger: () => h(NButton, { size: 'small', disabled: depsDisabled }, { default: () => t('重装依赖') }),
          default: () => (isNode.value ? t('按 package.json 重新安装依赖（npm install）？完成后需重启应用生效。') : t('按 requirements.txt 重新安装依赖？完成后需重启应用生效。'))
        }))
        btns.push(h(NButton, { size: 'small', onClick: () => openOps(r, 'params') }, { default: () => t('参数') }))
        btns.push(h(NButton, { size: 'small', onClick: () => openOps(r, 'logs') }, { default: () => t('日志') }))
        if (r.hasSite !== true) {
          btns.push(h(NButton, { size: 'small', onClick: () => openSite(r) }, { default: () => t('建站') }))
        }
        btns.push(h(NButton, { size: 'small', type: 'error', disabled: r.runningTaskId !== null, onClick: () => openDelete(r) }, { default: () => t('删除') }))
        return h('div', { class: 'ops' }, btns)
      }
    }
  ])

function errText(e: unknown): string {
  const raw = e instanceof Error ? e.message : String(e)
  for (const k of Object.keys(APP_ERROR_TEXT)) {
    if (raw.includes(k)) return APP_ERROR_TEXT[k] + (raw.split(k)[1] ?? '')
  }
  return raw
}

async function refresh() {
  await appStore.loadList()
}

async function doService(r: AppItem, op: 'start' | 'stop' | 'restart' | 'enable' | 'disable') {
  try {
    await appServiceOp(r.id, op)
    message.success(op === 'enable' || op === 'disable' ? t('自启设置已更新') : t('操作完成'))
    await refresh()
  } catch (e) {
    message.error(errText(e))
  }
}

async function toggleAuto(r: AppItem, on: boolean) {
  try {
    await appServiceOp(r.id, on ? 'enable' : 'disable')
    message.success(on ? t('已开启开机自启') : t('已关闭开机自启'))
    await refresh()
  } catch (e) {
    message.error(errText(e))
  }
}

async function doDeps(r: AppItem) {
  try {
    await appDepsReinstall(r.id)
    message.success(t('依赖安装任务已发起，完成后需重启应用生效'))
    tasksShow.value = true
    await appStore.loadTasks()
    await refresh()
  } catch (e) {
    message.error(errText(e))
  }
}

/** 启动参数必填项缺失时的提示（创建表单前端预检；后端仍按白名单权威校验） */
function specMissingHint(mode: AppStartMode): string {
  switch (mode) {
    case 'preset_fastapi':
      return t('请填写模块与实例名（如 app:app）')
    case 'custom':
      return t('请填写启动命令')
    case 'node_file':
      return t('请填写启动文件（项目内的相对路径，如 server.js）')
    case 'npm_script':
      return t('请填写 npm 脚本名（如 start）')
  }
}

async function submitCreate() {
  const npmScriptMode = createForm.startMode === 'npm_script'
  const spec = buildStartSpec(createForm.startMode, specInput, createForm.entry)
  if (!spec) {
    message.warning(specMissingHint(createForm.startMode))
    return
  }
  try {
    await appCreate({
      name: createForm.name,
      dir: createForm.dir,
      // npm 脚本方式不需要入口文件（启动目标是 package.json 里的脚本）
      entry: npmScriptMode ? '' : createForm.entry,
      runtime: props.runtime,
      startMode: createForm.startMode,
      startSpec: spec,
      listenPort: createForm.listenPort,
      startNow: createForm.startNow
    })
    message.success(t('创建任务已发起'))
    createShow.value = false
    tasksShow.value = true
    await appStore.loadTasks()
    await refresh()
  } catch (e) {
    message.error(errText(e))
  }
}

function openDelete(r: AppItem) {
  deleteTarget.value = r
  purgeDir.value = false
  deleteConfirmInput.value = ''
  deleteShow.value = true
}

async function submitDelete() {
  if (!deleteTarget.value) return
  try {
    await appDelete({ appId: deleteTarget.value.id, purgeDir: purgeDir.value })
    message.success(t('删除任务已发起'))
    deleteShow.value = false
    tasksShow.value = true
    await appStore.loadTasks()
    await refresh()
  } catch (e) {
    message.error(errText(e))
  }
}

function openOps(r: AppItem, tab: 'summary' | 'params' | 'logs' | 'health' = 'summary') {
  opsApp.value = r
  opsAppId.value = r.id
  opsTab.value = tab
  opsShow.value = true
  if (tab === 'params') {
    // 启动参数按应用实际保存的值预填（清单随带 startSpec）——不拿表单里上次
    // 输入的内容顶替，否则保存参数会悄悄改掉应用真正的启动参数。
    const sp = r.startSpec
    specInput.module = sp?.module ?? ''
    specInput.app = sp?.app ?? ''
    specInput.args = sp?.args ?? ''
    specInput.command = sp?.command ?? ''
    specInput.file = sp?.file ?? ''
    specInput.script = sp?.script ?? 'start'
    loadEnv()
  }
  if (tab === 'logs') loadLog()
  if (tab === 'health') prefillHealth(r.health)
}

async function loadEnv() {
  try {
    const data = await appEnvGet(opsAppId.value)
    envLines.value = data.lines
    envBase.value = data.updatedAt
  } catch (e) {
    message.error(errText(e))
  }
}

async function saveParams() {
  if (!opsApp.value) return
  try {
    const spec = buildStartSpec(opsApp.value.startMode, specInput, specInput.file)
    const out = await appParamsSave({
      appId: opsAppId.value,
      envLines: envLines.value,
      startSpec: spec,
      baseMtime: envBase.value ?? undefined
    })
    if (out.needRestart) message.success(t('已保存，需重启应用生效'))
    else message.success(t('已保存，进程已按新的启动参数重新注册'))
    await refresh()
  } catch (e) {
    message.error(errText(e))
  }
}

async function loadLog() {
  try {
    const data = await appLogGet(opsAppId.value, logLines.value)
    logContent.value = data.content
  } catch (e) {
    message.error(errText(e))
  }
}

function openSite(r: AppItem) {
  opsApp.value = r
  opsAppId.value = r.id
  siteDomain.value = ''
  opsShow.value = true
  opsTab.value = 'summary'
  message.info(t('填写域名后点「建站暴露」完成反向代理；域名与 HTTPS 可到站点管理配置'))
}

async function submitSite() {
  try {
    const out = await appSiteLink(opsAppId.value, siteDomain.value || undefined)
    message.success(out.note)
    opsShow.value = false
    await refresh()
  } catch (e) {
    message.error(errText(e))
  }
}

function openTask(taskId: number) {
  tasksShow.value = true
  taskTab.value = 'detail'
  void appStore.loadTaskDetail(taskId)
}

/** retryCurrent 重试当前查看的失败任务（失败原因如实提示，不静默） */
async function retryCurrent() {
  const task = currentTask.value
  if (!task) return
  try {
    await appTaskRetry(task.id)
    message.success(t('已重新发起任务'))
    await appStore.loadTaskDetail(task.id)
  } catch (e) {
    message.error(errText(e))
  }
}

/** Node 环境缺失项（逐项列出，引导环境管理） */
const nodeMissing = computed(() => {
  const m: string[] = []
  if (!nodeReady.value.nodeAvailable) m.push('node')
  if (!nodeReady.value.npmAvailable) m.push('npm')
  if (!nodeReady.value.pm2Available) m.push('PM2')
  return m
})

const readyTag = computed(() => {
  // 首次加载完成前就绪度只是初始值——显示「检测中」，不说环境缺失。
  if (!loaded.value) return { type: 'default' as const, text: t('检测中') }
  if (isNode.value) {
    if (nodeMissing.value.length > 0) {
      return {
        type: 'warning' as const,
        text: t('Node 环境不完整：缺 {items}', { items: nodeMissing.value.join(t('、')) })
      }
    }
    const version = nodeReady.value.nodeVersion
    return {
      type: 'success' as const,
      text: version ? t('Node 环境就绪（{version}）', { version }) : t('Node 环境就绪')
    }
  }
  if (!ready.value.installed) return { type: 'warning' as const, text: t('Python 未安装（到环境管理安装）') }
  if (ready.value.venvSupport === false || ready.value.pipAvailable === false) {
    const missing =
      (ready.value.venvSupport === false ? 'venv' : '') +
      (ready.value.pipAvailable === false ? ' pip' : '')
    return { type: 'warning' as const, text: t('Python 环境不完整：缺 {items}', { items: missing }) }
  }
  const version = ready.value.version
  return {
    type: 'success' as const,
    text: version ? t('Python 环境就绪（{version}）', { version }) : t('Python 环境就绪')
  }
})

const needEnvGuide = computed(() =>
  loaded.value &&
  (isNode.value
    ? nodeMissing.value.length > 0
    : !ready.value.installed || ready.value.venvSupport === false || ready.value.pipAvailable === false)
)

const runtimeLabel = computed(() => APP_RUNTIME[props.runtime].label)

onMounted(() => {
  void refresh()
})
onUnmounted(() => {
  appStore.stopPolling()
})
</script>

<template>
  <div class="pane">
    <div class="head">
      <NTag :type="readyTag.type">{{ readyTag.text }}</NTag>
      <NTag v-if="needEnvGuide" type="warning" :bordered="false">
        <router-link to="/env">{{ isNode ? t('到环境管理安装或升级') : t('到环境管理安装') }}</router-link>
      </NTag>
      <span v-if="generatedAt" class="gen">{{ t('探测于 {time}', { time: generatedAt }) }}</span>
      <NButton size="small" :loading="loading" @click="refresh">{{ t('刷新') }}</NButton>
      <NButton v-if="isAdmin" size="small" type="primary" @click="createShow = true">{{ t('创建{runtime}项目', { runtime: runtimeLabel }) }}</NButton>
    </div>

    <NAlert v-if="isNode" type="info" :bordered="false" class="pm2-hint">
      {{ t('Node 项目由 PM2 托管进程，可在服务器上用 pm2 list 查看。手动启停不影响开机自启设置。') }}
    </NAlert>

    <NAlert v-if="loadError" type="error" class="load-err">{{ loadError }} <NButton size="tiny" @click="refresh">{{ t('重试') }}</NButton></NAlert>

    <NDataTable :columns="columns" :data="items" :loading="loading" :row-key="(r: AppItem) => r.id">
      <template #empty>
        <div class="tbl-empty">
          <NEmpty :description="loaded ? t('还没有{runtime}项目', { runtime: runtimeLabel }) : t('未能读取项目列表')" />
          <NButton v-if="isAdmin && !loadError" size="small" type="primary" @click="createShow = true">{{ t('创建{runtime}项目', { runtime: runtimeLabel }) }}</NButton>
        </div>
      </template>
    </NDataTable>

    <!-- 创建表单（两分组：基本信息/启动配置；启动方式随运行时） -->
    <NModal v-model:show="createShow" preset="card" :title="t('创建{runtime}项目', { runtime: runtimeLabel })" style="width: 560px">
      <NForm label-placement="left" label-width="110">
        <div class="group-title">{{ t('基本信息') }}</div>
        <NFormItem :label="t('应用名')"><NInput v-model:value="createForm.name" :placeholder="t('小写字母、数字、连字符（不超过 32 个字符）')" /></NFormItem>
        <NFormItem :label="t('代码目录')"><NInput v-model:value="createForm.dir" :placeholder="t('/opt/myapp（目录须已存在）')" /></NFormItem>
        <NFormItem v-if="!(isNode && createForm.startMode === 'npm_script')" :label="isNode ? t('启动文件') : t('入口文件')">
          <NInput v-model:value="createForm.entry" :placeholder="isNode ? t('server.js（相对代码目录，可含子目录如 bin/www）') : t('app.py（相对代码目录）')" />
        </NFormItem>
        <NFormItem :label="t('监听端口')"><NInputNumber v-model:value="createForm.listenPort" :min="1024" :max="65535" /><span class="hint">{{ t('默认仅本机可访问') }}</span></NFormItem>
        <div class="group-title">{{ t('启动配置') }}</div>
        <NFormItem :label="t('启动方式')">
          <NSelect v-model:value="createForm.startMode" :options="startModeOptions" />
        </NFormItem>
        <NFormItem v-if="createForm.startMode === 'preset_fastapi'" :label="t('模块:实例')"><NInput v-model:value="specInput.module" placeholder="app" /><NInput v-model:value="specInput.app" placeholder="app" /></NFormItem>
        <NFormItem v-if="createForm.startMode === 'custom'" :label="t('启动命令')"><NInput v-model:value="specInput.command" :placeholder="t('.venv/bin/你的启动命令（须以 .venv/bin/ 开头）')" /></NFormItem>
        <NFormItem v-if="createForm.startMode === 'npm_script'" :label="t('脚本名')"><NInput v-model:value="specInput.script" placeholder="start" /></NFormItem>
        <NAlert v-if="isNode" type="info" :bordered="false">{{ t('项目里有 package.json 时会自动安装依赖。') }}</NAlert>
        <NFormItem :label="t('立即启动')"><NSwitch v-model:value="createForm.startNow" /></NFormItem>
      </NForm>
      <template #footer>
        <NButton @click="createShow = false">{{ t('取消') }}</NButton>
        <NButton type="primary" @click="submitCreate">{{ t('发起创建') }}</NButton>
      </template>
    </NModal>

    <!-- 删除强确认（两段警示 + purgeDir 默认关 + 输入锁定 ⚠️A5） -->
    <NModal v-model:show="deleteShow" preset="card" :title="t('删除应用')" style="width: 520px">
      <NAlert type="warning">{{ isNode ? t('将从 PM2 注销进程并移除应用条目；代码目录默认保留。') : t('将停止服务并移除系统服务条目；代码目录默认保留。') }}</NAlert>
      <div class="purge"><NSwitch v-model:value="purgeDir" /> {{ t('同时删除代码目录（含运行环境，不可恢复）') }}</div>
      <NAlert type="info">{{ t('已关联的站点不会自动删除，请到站点管理自行处置。') }}</NAlert>
      <NFormItem :label="t('输入应用名确认')"><NInput v-model:value="deleteConfirmInput" :placeholder="deleteTarget?.name" /></NFormItem>
      <template #footer>
        <NButton @click="deleteShow = false">{{ t('取消') }}</NButton>
        <NButton type="error" :disabled="deleteConfirmInput !== deleteTarget?.name" @click="submitDelete">{{ t('确认删除') }}</NButton>
      </template>
    </NModal>

    <!-- 运维 Drawer（概要/参数/日志——参数与日志 admin 专属 ⚠️A8） -->
    <NDrawer v-model:show="opsShow" :width="560">
      <NDrawerContent :title="t('应用：{name}', { name: opsApp?.name ?? '' })">
        <NTabs v-model:value="opsTab">
          <NTabPane name="summary" :tab="t('概要')">
            <div v-if="opsApp" class="summary">
              <div>{{ t('代码目录：{dir}', { dir: opsApp.dir }) }}</div>
              <div>{{ t('启动方式：{mode}', { mode: APP_START_MODE[opsApp.startMode]?.label ?? opsApp.startMode }) }}<template v-if="opsApp.startMode === 'npm_script'">{{ t('（npm run {script}）', { script: opsApp.startSpec?.script ?? 'start' }) }}</template><template v-else>{{ t('（{entry}）', { entry: opsApp.entry || opsApp.startSpec?.file || '—' }) }}</template></div>
              <div>{{ t('监听端口：{port}（127.0.0.1）', { port: opsApp.listenPort }) }}</div>
              <template v-if="isNode">
                <div>{{ t('进程状态：{status}', { status: pm2StatusText(opsApp.pm2Status) }) }}</div>
                <div>{{ t('重启次数：{restarts} · 内存占用：{memory}', { restarts: opsApp.restarts ?? '—', memory: formatBytes(opsApp.memoryBytes) }) }}</div>
                <div>{{ t('依赖：{state}', { state: opsApp.depsInstalled === null ? t('无 package.json') : opsApp.depsInstalled ? t('已安装') : t('未安装') }) }}</div>
              </template>
              <template v-else>
                <div>{{ t('依赖就绪：{venv} / {deps}', { venv: opsApp.venvExists ? t('venv ✓') : t('venv 缺失'), deps: opsApp.depsInstalled ? t('依赖 ✓') : t('依赖未装') }) }}</div>
              </template>
              <div>{{ t('端口监听：{state}', { state: opsApp.portListening === null ? t('未探测') : opsApp.portListening ? t('是') : t('否') }) }}</div>
              <div v-if="isAdmin" class="site-row">
                <NInput v-model:value="siteDomain" :placeholder="t('域名（可选，如 app.example.com）')" />
                <NButton size="small" type="primary" @click="submitSite">{{ t('建站暴露') }}</NButton>
              </div>
              <div v-else class="hint">{{ t('仅本机可访问；如需对外暴露请联系管理员') }}</div>
            </div>
          </NTabPane>
          <NTabPane v-if="isAdmin" name="params" :tab="t('参数')">
            <NAlert type="info" :bordered="false">{{ isNode ? t('环境变量保存后需重启应用生效；修改启动方式会立即重新注册进程（运行中的应用会重启）。') : t('环境变量与应用参数保存后需重启应用生效。') }}</NAlert>
            <div class="group-title">{{ t('启动参数') }}</div>
            <NFormItem v-if="opsApp?.startMode === 'preset_fastapi'" :label="t('模块:实例')"><NInput v-model:value="specInput.module" placeholder="app" /><NInput v-model:value="specInput.app" placeholder="app" /></NFormItem>
            <NFormItem v-else-if="opsApp?.startMode === 'custom'" :label="t('启动命令')"><NInput v-model:value="specInput.command" :placeholder="t('.venv/bin/你的启动命令（须以 .venv/bin/ 开头）')" /></NFormItem>
            <NFormItem v-else-if="opsApp?.startMode === 'node_file'" :label="t('启动文件')"><NInput v-model:value="specInput.file" placeholder="server.js" /></NFormItem>
            <NFormItem v-else-if="opsApp?.startMode === 'npm_script'" :label="t('脚本名')"><NInput v-model:value="specInput.script" placeholder="start" /></NFormItem>
            <div class="group-title">{{ t('环境变量（.env，每行一个 KEY=VALUE）') }}</div>
            <div class="env-editor">
              <div v-for="(_line, i) in envLines" :key="i" class="env-line"><NInput v-model:value="envLines[i]" size="small" /></div>
              <NButton size="small" dashed @click="envLines.push('')">{{ t('+ 变量') }}</NButton>
            </div>
            <NButton type="primary" @click="saveParams">{{ t('保存参数') }}</NButton>
          </NTabPane>
          <NTabPane v-if="isAdmin" name="logs" :tab="t('日志')">
            <NAlert v-if="isNode" type="info" :bordered="false">{{ t('日志由 PM2 落盘，随运行持续增长，面板不做自动清理。') }}</NAlert>
            <div class="log-head">
              <NSelect v-model:value="logLines" size="small" style="width: 120px" :options="logLineOptions" @update:value="loadLog" />
              <NButton size="small" @click="loadLog">{{ t('刷新') }}</NButton>
            </div>
            <pre class="log">{{ logContent }}</pre>
          </NTabPane>
          <!-- 健康检查（C6，admin 专属；readonly 负空间——配置/关闭为变更类，健康结论随列表可见） -->
          <NTabPane v-if="isAdmin" name="health" :tab="t('健康检查')">
            <div v-if="healthView !== null" class="summary health-status">
              <div>{{ t('状态：') }}<NTag :type="healthTagType(healthView.status)">{{ healthStatusLabel }}</NTag></div>
              <template v-if="healthEnabled">
                <div v-if="healthView.checkedAt != null && healthView.checkedAt !== ''">
                  {{ t('最近检查：{time}', { time: formatTime(healthView.checkedAt) }) }}<template v-if="healthView.latencyMs != null">{{ t('（耗时 {ms} ms）', { ms: healthView.latencyMs }) }}</template>
                </div>
                <div v-else>{{ t('已配置，等待第一次检查。') }}</div>
                <div>{{ t('每 {seconds} 秒检查一次 · 期望状态码 {status}', { seconds: healthView.intervalSeconds, status: healthView.expectedStatus }) }}</div>
              </template>
            </div>
            <NAlert v-if="healthEnabled && healthView !== null && healthView.status === 'unhealthy'" type="warning" class="health-note">
              <div v-if="healthView.detail != null && healthView.detail !== ''">{{ healthView.detail }}</div>
              <div>{{ healthUnhealthyNote() }}</div>
            </NAlert>
            <NAlert v-if="!healthEnabled" type="info" :bordered="false">
              {{ t('尚未配置健康检查。填写下方表单后点「保存并检查」。') }}
            </NAlert>
            <NForm label-placement="top" class="health-form">
              <NFormItem :label="t('健康地址')">
                <NInput v-model:value="healthUrl" placeholder="http://127.0.0.1:8000/health" />
              </NFormItem>
              <div v-if="healthErrors.url" class="field-err">{{ healthErrors.url }}</div>
              <div class="hint health-hint">{{ t('应用自己提供的健康检查地址，只能填本机地址（端口不限）；面板会按下面的间隔访问它，返回的状态码等于期望值即为健康。') }}</div>
              <NFormItem :label="t('检查间隔（秒）')">
                <NInputNumber v-model:value="healthInterval" :min="10" :max="3600" :step="10" style="width: 160px" />
              </NFormItem>
              <div v-if="healthErrors.intervalSeconds" class="field-err">{{ healthErrors.intervalSeconds }}</div>
              <NFormItem :label="t('期望状态码')">
                <NInputNumber v-model:value="healthExpected" :min="100" :max="599" style="width: 160px" />
              </NFormItem>
              <div v-if="healthErrors.expectedStatus" class="field-err">{{ healthErrors.expectedStatus }}</div>
            </NForm>
            <div class="health-actions">
              <NButton type="primary" :loading="healthSaving" @click="submitHealth">{{ t('保存并检查') }}</NButton>
              <!-- 关闭是变更类操作：二次确认（触发按钮只开气泡，确认才执行） -->
              <NPopconfirm v-if="healthEnabled" @positive-click="disableHealth">
                <template #trigger>
                  <NButton type="error" ghost>{{ t('关闭健康检查') }}</NButton>
                </template>
                {{ t('关闭后将不再检查这个应用的健康状态，列表中显示「未知」。') }}
              </NPopconfirm>
            </div>
          </NTabPane>
        </NTabs>
      </NDrawerContent>
    </NDrawer>

    <!-- 任务 Drawer（历史/详情双区；running 5s 轮询终态即停） -->
    <NDrawer v-model:show="tasksShow" :width="620">
      <NDrawerContent :title="t('应用任务')">
        <NTabs v-model:value="taskTab">
          <NTabPane name="history" :tab="t('任务')">
            <NDataTable
              :columns="[
                { title: 'ID', key: 'id', width: 64 },
                { title: t('应用'), key: 'appName', width: 120 },
                { title: t('动作'), key: 'action', width: 100, render: (r: AppTaskDetailData) => APP_TASK_ACTION[r.action]?.label ?? r.action },
                { title: t('状态'), key: 'status', width: 90, render: (r: AppTaskDetailData) => h(NTag, { type: APP_TASK_STATUS[r.status]?.tag as never }, { default: () => APP_TASK_STATUS[r.status]?.label ?? r.status }) },
                { title: t('发起时间'), key: 'createdAt', width: 170 }
              ]"
              :data="tasks"
              :row-key="(r: AppTaskDetailData) => r.id"
              @update:current-row="(r: AppTaskDetailData) => appStore.loadTaskDetail(r.id)"
            />
            <NButton size="small" @click="appStore.loadTasks()">{{ t('刷新') }}</NButton>
          </NTabPane>
          <NTabPane name="detail" :tab="t('详情')">
            <div v-if="currentTask">
              <div class="summary">
                <div>{{ t('动作：{action}', { action: APP_TASK_ACTION[currentTask.action]?.label ?? currentTask.action }) }}</div>
                <div>{{ t('状态：') }}<NTag :type="APP_TASK_STATUS[currentTask.status]?.tag as never">{{ APP_TASK_STATUS[currentTask.status]?.label ?? currentTask.status }}</NTag></div>
                <div v-if="currentTask.error">{{ t('失败原因：') }}<NAlert type="error">{{ currentTask.error }}</NAlert></div>
              </div>
              <NButton v-if="isAdmin && currentTask.retryable" size="small" type="warning" @click="retryCurrent">{{ t('重试') }}</NButton>
              <pre class="log">{{ currentTask.outputTail }}</pre>
            </div>
            <NEmpty v-else :description="t('从任务列表选择一条任务')" />
          </NTabPane>
        </NTabs>
      </NDrawerContent>
    </NDrawer>
  </div>
</template>

<style scoped>
.head { display: flex; align-items: center; gap: 12px; margin-bottom: 12px; }
.gen { color: var(--dg-text-3); font-size: 12px; }
.pane { padding: 4px 0; }
.pm2-hint { margin-bottom: 12px; }
.load-err { margin-bottom: 12px; }
.ops { display: flex; gap: 4px; flex-wrap: wrap; }
.app-link { color: var(--dg-primary); cursor: pointer; }
.group-title { font-weight: 600; margin: 8px 0; }
.hint { color: var(--dg-text-3); font-size: 12px; margin-left: 8px; }
.purge { margin: 8px 0; display: flex; align-items: center; gap: 8px; }
.summary { display: flex; flex-direction: column; gap: 6px; }
.env-editor { display: flex; flex-direction: column; gap: 4px; margin: 8px 0; }
.env-line { display: flex; }
.log-head { display: flex; gap: 8px; margin-bottom: 8px; }
.log { background: var(--dg-surface-2); padding: 8px; max-height: 360px; overflow: auto; font-size: 12px; white-space: pre-wrap; }
.site-row { display: flex; gap: 8px; align-items: center; }
.health-status { margin-bottom: 10px; }
.health-note { margin-bottom: 10px; }
.health-form { margin-top: 4px; }
.health-hint { margin: -6px 0 10px; }
.field-err { color: var(--dg-stop); font-size: 12px; margin: -8px 0 10px; }
.health-actions { display: flex; gap: 10px; margin-top: 6px; }
.tbl-empty { padding: 36px 0; display: flex; flex-direction: column; align-items: center; gap: 12px; }
</style>
