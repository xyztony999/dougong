<script setup lang="ts">
/**
 * 容器管理页（PageSpec 第 4 节，路由 /docker；hybrid·五 Tab 布局）。
 * 结构：页头 daemon 接管状态 Card（4.0，恒为第一区块，含刷新）→ state=unavailable 整页
 * 引导态 NEmpty（不渲染五 Tab 与任何清单内容，不呈现空容器列表——未装≠无容器，I-01/FL S-45-02）
 * | 五 Tab（4.1 容器 / 4.3 Compose / 4.4 镜像 / 4.5 卷 / 4.6 网络，懒加载）+ 容器详情 Drawer
 * + Compose 日志 Drawer + 拉取镜像 Dialog + 容器终端窗口（5.9 v1.3，同页最多一个）。
 * readonly 子集（ADR-018 负空间 13 项）：容器/Compose/镜像/卷/网络操作列整列不渲染、
 * 无「拉取镜像」按钮；筛选/刷新/页头/引导态/观测 Drawer（stats+日志+WS 跟随）全保留（全可看）。
 * 刷新纪律（D-01 按需拉取）：status 先行 / Tab 懒加载 / 容器动作→重拉容器+compose 过期 /
 * 资源删除→重拉本清单+容器过期 / compose 动作→重拉 compose+容器 / 无轮询无定时器。
 * 操作列权威来源=服务端 supportedActions（4.2，前端不自行推断）；Compose locatable 驱动禁用（4.3）。
 */
import { computed, h, onMounted, onUnmounted, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { NButton, NPopconfirm, NTag, NTooltip } from 'naive-ui'
import type { DataTableColumns, SelectOption } from 'naive-ui'
import type { VNode } from 'vue'
import { ApiError } from '@/api/http'
import { composeCreate, composeDelete, containerCreate, imageBuild, networkCreate, volumeCreate } from '@/api/docker'
import {
  composeDown,
  composeRestart,
  composeUp,
  containerDelete,
  containerPause,
  containerRestart,
  containerStart,
  containerStop,
  containerUnpause,
  imageDelete,
  imagePull,
  networkDelete,
  volumeDelete
} from '@/api/docker'
import { useAuthStore } from '@/stores/auth'
import { useDockerStore } from '@/stores/docker'
import type { DockerTab } from '@/stores/docker'
import { CONTAINER_STATUS, DOCKER_DAEMON_STATE, dictItem } from '@/types/enums'
import type { ContainerAction, ContainerStatus, DictItem } from '@/types/enums'
import {
  COMPOSE_ACTION_TEXT,
  CONTAINER_ACTION_TEXT,
  DK_ERROR_TEXT,
  daemonDetailText,
  dockerErrorReason,
  isActionMismatchInfo,
  isComposeLocateFailedInfo
} from '@/types/docker'
import type {
  DockerComposeItem,
  DockerContainerItem,
  DockerImageItem,
  DockerNetworkItem,
  DockerVolumeItem
} from '@/types/docker'
import { formatBytes, formatDateTime } from '@/utils/format'
import { t } from '@/i18n'
import ComposeLogsDrawer from './components/ComposeLogsDrawer.vue'
import ContainerDetailDrawer from './components/ContainerDetailDrawer.vue'
import ContainerTerminalModal from './components/ContainerTerminalModal.vue'
import PullImageModal from './components/PullImageModal.vue'
import AppsTab from './components/AppsTab.vue'
import { useDockerAppsStore } from '@/stores/docker-apps'

const store = useDockerStore()
const appsStore = useDockerAppsStore()
const authStore = useAuthStore()
const message = useMessage()

/** ---- Tab 框架（懒加载：首次切 Tab 拉取对应清单，切回不重复拉取除非已标记过期） ---- */

/** 页面页签：dockerStore 的五个清单页签 + 「应用」（ADR-033；清单由 docker-apps 仓库承载） */
type ViewTab = DockerTab | 'apps'

const activeTab = ref<ViewTab>('containers')

watch(activeTab, (tab) => {
  // 「应用」页签的清单由 AppsTab 组件挂载时自行加载，不走 dockerStore 的清单惰性加载。
  if (tab !== 'apps') store.ensureTabLoaded(tab)
})

/** ---- 页头（4.0 daemon 接管状态 Card） ---- */

const daemonDict = computed<DictItem | null>(() =>
  store.daemon === null ? null : dictItem(DOCKER_DAEMON_STATE, store.daemon.state)
)
/** available 时「Docker {version}」；version=null →「—」不虚构 */
const versionText = computed(() => {
  const version = store.daemon?.version ?? null
  return version !== null ? `Docker ${version}` : '—'
})
const unavailableDetail = computed(() =>
  store.daemon?.state === 'unavailable' ? daemonDetailText(store.daemon.detail) : ''
)
const statusGeneratedAtText = computed(() => formatDateTime(store.daemon?.generatedAt ?? null))
/** 引导态文案（4.0：detail 区分未装/不可达；合成分辨时无 detail 走通用文案） */
const guideText = computed(() =>
  unavailableDetail.value !== ''
    ? t('未检测到可用的 Docker daemon（{detail}）。请安装 Docker 后刷新重试。', {
        detail: unavailableDetail.value
      })
    : t('未检测到可用的 Docker daemon。请安装 Docker 后刷新重试。')
)

/** 页头刷新：重拉 daemonStatus + 当前 Tab 清单（loading 防抖在 store；引导态保留刷新=安装后重试入口） */
async function refreshAll(): Promise<void> {
  await store.loadStatus()
  if (store.daemon === null || store.daemonUnavailable) return
  if (activeTab.value === 'apps') {
    void appsStore.load()
    return
  }
  store.reloadTab(activeTab.value)
}

/** ---- Tab 1 容器工具条（4.1 参数变更即触发 containerList） ---- */

const stateOptions = computed<SelectOption[]>(() =>
  (Object.keys(CONTAINER_STATUS) as ContainerStatus[]).map((v) => ({
    label: CONTAINER_STATUS[v].label,
    value: v
  }))
)

const stateFilter = ref<ContainerStatus[]>([...store.listParams.state])
const composeProjectFilter = ref(store.listParams.composeProject)

watch(stateFilter, (v) => store.setStateFilter(v))

/** 文本筛选 300ms 去抖（精确匹配逐键请求的窗口合并；定时器 onUnmounted 配对清理） */
let composeProjectTimer: ReturnType<typeof setTimeout> | null = null

watch(composeProjectFilter, (v) => {
  if (composeProjectTimer !== null) clearTimeout(composeProjectTimer)
  composeProjectTimer = setTimeout(() => {
    composeProjectTimer = null
    store.setComposeProjectFilter(v)
  }, 300)
})

const containerGeneratedAtText = computed(() => formatDateTime(store.containerGeneratedAt))
const composeGeneratedAtText = computed(() => formatDateTime(store.composeGeneratedAt))
const imageGeneratedAtText = computed(() => formatDateTime(store.imageGeneratedAt))
const volumeGeneratedAtText = computed(() => formatDateTime(store.volumeGeneratedAt))
const networkGeneratedAtText = computed(() => formatDateTime(store.networkGeneratedAt))

/** ---- 容器终端窗口（5.9，v1.3：同页最多一个——开新的即关闭旧的；页面卸载自动关闭） ---- */

/** 窗口目标（非空=窗口打开；换目标时组件内 watch(containerId) 关旧会话、重新预检+新会话） */
const terminalTarget = ref<{ containerId: string; name: string } | null>(null)

const terminalShow = computed({
  get: () => terminalTarget.value !== null,
  set: (v: boolean) => {
    if (!v) terminalTarget.value = null
  }
})

/** 「终端」按钮：只负责打开窗口，不绑定任何执行动作（非确认类；预检/连接在窗口内进行） */
function openContainerTerminal(row: DockerContainerItem): void {
  terminalTarget.value = { containerId: row.containerId, name: row.name }
}

/** ---- 容器六动作（4.2 supportedActions 权威渲染 + 在途互斥 + DK_003/004/017 分流） ---- */

const CONTAINER_ACTION_API: Readonly<
  Record<ContainerAction, (req: { containerId: string }) => Promise<unknown>>
> = {
  start: containerStart,
  stop: containerStop,
  restart: containerRestart,
  pause: containerPause,
  unpause: containerUnpause,
  delete: containerDelete
}

function containerActionLabel(action: string): string {
  const text = (CONTAINER_ACTION_TEXT as Readonly<Record<string, string>>)[action]
  return text ?? action
}

async function execContainerAction(row: DockerContainerItem, action: ContainerAction): Promise<void> {
  const key = `container:${row.containerId}`
  store.setInFlight(key) // 该行全部操作按钮 loading/禁用（防重复提交，PageSpec 4.2）
  try {
    await CONTAINER_ACTION_API[action]({ containerId: row.containerId })
    message.success(t('{action}指令已执行', { action: containerActionLabel(action) }))
    await store.loadContainers()
    store.markComposeStale() // compose 项目容器实况随容器操作变化（第 2 节纪律）
  } catch (e) {
    handleContainerActionError(e)
  } finally {
    store.releaseInFlight(key)
  }
}

function handleContainerActionError(e: unknown): void {
  if (!(e instanceof ApiError)) return
  if (e.is('DK_003')) {
    message.warning(DK_ERROR_TEXT['DK_003'])
    void store.loadContainers() // 实况与权威面同步（第 1 节）
    return
  }
  if (e.is('DK_004')) {
    // data={currentState, action, allowedActions}——服务端权威动作面（I-04/D-04）
    if (isActionMismatchInfo(e.data)) {
      const allowed = e.data.allowedActions.map(containerActionLabel).join(t('、'))
      message.warning(
        t('容器当前状态（{state}）不允许该操作，可用：{allowed}', {
          state: e.data.currentState,
          allowed
        })
      )
    } else {
      message.error(DK_ERROR_TEXT['DK_004'])
    }
    void store.loadContainers()
    return
  }
  handleCommonWriteError(e)
}

/** 写动作公共分流：DK_002 兜底引导态 / DK_017 error+reason / DK_001 参数兜底 / 其余码文案 */
function handleCommonWriteError(e: ApiError): void {
  if (e.is('DK_002')) {
    store.markDaemonUnavailable()
    return
  }
  if (e.is('DK_017')) {
    message.error(
      t('{message}：{reason}', {
        message: DK_ERROR_TEXT['DK_017'],
        reason: dockerErrorReason(e.data) ?? t('未知原因')
      })
    )
    return
  }
  const text = DK_ERROR_TEXT[e.code]
  if (text !== undefined) message.error(text) // DK_001 兜底（正常 UI 不可达，R-14）
}

/** ---- Compose 三动作（4.3 locatable 驱动 + 项目级在途互斥 + DK_014/015/016/018 分流） ---- */

type ComposeVerb = 'up' | 'down' | 'restart'

const COMPOSE_ACTION_API: Readonly<
  Record<ComposeVerb, (req: { project: string }) => Promise<unknown>>
> = {
  up: composeUp,
  down: composeDown,
  restart: composeRestart
}

async function execComposeAction(row: DockerComposeItem, verb: ComposeVerb): Promise<void> {
  const key = `compose:${row.project}`
  store.setInFlight(key) // 同项目按钮互斥禁用（DK_018 服务端兜底，前端同项目互斥）
  try {
    await COMPOSE_ACTION_API[verb]({ project: row.project })
    message.success(t('{action} 指令已执行', { action: COMPOSE_ACTION_TEXT[verb] }))
    await store.loadCompose()
    await store.loadContainers() // 项目容器集合与状态已变（第 2 节纪律）
  } catch (e) {
    handleComposeActionError(e)
  } finally {
    store.releaseInFlight(key)
  }
}

function handleComposeActionError(e: unknown): void {
  if (!(e instanceof ApiError)) return
  if (e.is('DK_014')) {
    message.warning(DK_ERROR_TEXT['DK_014'])
    void store.loadCompose()
    return
  }
  if (e.is('DK_015')) {
    // data={workingDir, configFile, missing}——呈现 label 记录路径 + 容器级兜底（第 1 节）
    if (isComposeLocateFailedInfo(e.data)) {
      message.warning(
        t('{message}（工作目录：{dir}，配置文件：{file}）——可在容器页逐个操作', {
          message: DK_ERROR_TEXT['DK_015'],
          dir: e.data.workingDir ?? t('未知'),
          file: e.data.configFile ?? t('未知')
        })
      )
    } else {
      message.warning(t('{message}——可在容器页逐个操作', { message: DK_ERROR_TEXT['DK_015'] }))
    }
    return
  }
  if (e.is('DK_016')) {
    message.error(
      t('{message}：{reason}', {
        message: DK_ERROR_TEXT['DK_016'],
        reason: dockerErrorReason(e.data) ?? t('未知原因')
      })
    )
    return
  }
  if (e.is('DK_018')) {
    message.warning(DK_ERROR_TEXT['DK_018'])
    return
  }
  handleCommonWriteError(e)
}

/** ---- Compose 项目删除（ADR-033 S-50-05：down + 删除面板落盘根下的目录） ---- */

async function execComposeDelete(row: DockerComposeItem): Promise<void> {
  const key = `compose:${row.project}`
  store.setInFlight(key)
  try {
    const out = await composeDelete(row.project)
    message.success(
      out.deletedDir
        ? t('项目 {project} 已删除（容器已移除，目录已删除）', { project: row.project })
        : t('项目 {project} 的容器已停止并移除；项目目录不在面板管理范围内，未删除', {
            project: row.project
          })
    )
    await store.loadCompose()
    await store.loadContainers() // 项目容器集合已变（第 2 节纪律）
  } catch (e) {
    handleComposeDeleteError(e)
  } finally {
    store.releaseInFlight(key)
  }
}

function handleComposeDeleteError(e: unknown): void {
  if (!(e instanceof ApiError)) return
  if (e.is('DK_014')) {
    message.warning(DK_ERROR_TEXT['DK_014'])
    void store.loadCompose()
    return
  }
  if (e.is('DK_015')) {
    message.warning(t('{message}——可在容器页逐个操作', { message: DK_ERROR_TEXT['DK_015'] }))
    return
  }
  if (e.is('DK_018')) {
    message.warning(DK_ERROR_TEXT['DK_018'])
    return
  }
  if (e.is('DK_032')) {
    message.error(
      t('{message}：{reason}', {
        message: DK_ERROR_TEXT['DK_032'],
        reason: dockerErrorReason(e.data) ?? t('未知原因')
      })
    )
    return
  }
  handleCommonWriteError(e)
}

/** ---- 镜像/卷/网络删除（4.4/4.5/4.6：daemon 拒绝为最终权威 DK_006/008/010/011，D-08/I-05） ---- */

async function execImageDelete(row: DockerImageItem): Promise<void> {
  const key = `image:${row.imageId}`
  store.setInFlight(key)
  try {
    await imageDelete({ imageId: row.imageId })
    message.success(t('镜像已删除'))
    await store.loadImages()
    store.markContainersStale()
  } catch (e) {
    handleResourceDeleteError(e, 'DK_005', 'DK_006', () => void store.loadImages())
  } finally {
    store.releaseInFlight(key)
  }
}

async function execVolumeDelete(row: DockerVolumeItem): Promise<void> {
  const key = `volume:${row.volumeName}`
  store.setInFlight(key)
  try {
    await volumeDelete({ volumeName: row.volumeName })
    message.success(t('卷已删除'))
    await store.loadVolumes()
    store.markContainersStale()
  } catch (e) {
    handleResourceDeleteError(e, 'DK_007', 'DK_008', () => void store.loadVolumes())
  } finally {
    store.releaseInFlight(key)
  }
}

async function execNetworkDelete(row: DockerNetworkItem): Promise<void> {
  const key = `network:${row.networkId}`
  store.setInFlight(key)
  try {
    await networkDelete({ networkId: row.networkId })
    message.success(t('网络已删除'))
    await store.loadNetworks()
    store.markContainersStale()
  } catch (e) {
    handleResourceDeleteError(e, 'DK_009', 'DK_010', () => void store.loadNetworks(), 'DK_011')
  } finally {
    store.releaseInFlight(key)
  }
}

/** 资源删除公共分流：notFound→warning+重拉清单；inUse→warning+data.reason；predefined（网络）→warning */
function handleResourceDeleteError(
  e: unknown,
  notFoundCode: string,
  inUseCode: string,
  reload: () => void,
  predefinedCode?: string
): void {
  if (!(e instanceof ApiError)) return
  if (e.is(notFoundCode)) {
    message.warning(DK_ERROR_TEXT[notFoundCode])
    reload()
    return
  }
  if (e.is(inUseCode)) {
    const reason = dockerErrorReason(e.data)
    message.warning(
      reason !== null
        ? t('{message}：{reason}', { message: DK_ERROR_TEXT[inUseCode], reason })
        : DK_ERROR_TEXT[inUseCode]
    )
    return
  }
  if (predefinedCode !== undefined && e.is(predefinedCode)) {
    message.warning(DK_ERROR_TEXT[predefinedCode])
    return
  }
  handleCommonWriteError(e)
}

/** ---- 拉取镜像 Dialog 编排（5.4：DK_012 字段错误 / DK_013 Dialog 保持打开） ---- */

const pullServerError = ref<string | null>(null)

const buildShow = ref(false)
const buildDir = ref('')
const buildTag = ref('')
const buildLog = ref('')
const buildError = ref('')
const buildRunning = ref(false)

function openBuild(): void {
  buildDir.value = ''
  buildTag.value = ''
  buildLog.value = ''
  buildError.value = ''
  buildShow.value = true
}

async function onBuild(): Promise<void> {
  buildError.value = ''
  buildLog.value = ''
  if (buildDir.value.trim() === '') {
    buildError.value = t('请填写含 Dockerfile 的目录')
    return
  }
  buildRunning.value = true
  try {
    const data = await imageBuild({ dir: buildDir.value.trim(), tag: buildTag.value.trim() || undefined })
    buildLog.value = data.log
    message.success(data.tag !== '' ? t('镜像已构建：{tag}', { tag: data.tag }) : t('镜像已构建'))
    await store.loadImages()
  } catch (e) {
    if (e instanceof ApiError) {
      const data = e.data as { reason?: string; log?: string } | null
      buildLog.value = typeof data?.log === 'string' ? data.log : ''
      buildError.value = typeof data?.reason === 'string' && data.reason !== '' ? data.reason : e.message
      return
    }
    buildError.value = t('构建失败')
  } finally {
    buildRunning.value = false
  }
}

async function onPullSubmit(ref: string): Promise<void> {
  pullServerError.value = null
  store.pullInFlight = true
  try {
    await imagePull({ ref })
    message.success(t('镜像已拉取：{ref}', { ref }))
    store.closePullDialog()
    await store.loadImages()
    store.markContainersStale()
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('DK_013')) {
        // 拉取失败：error + data.reason（Dialog 保持打开供修正重试，PageSpec 5.4）
        message.error(
          t('{message}：{reason}', {
            message: DK_ERROR_TEXT['DK_013'],
            reason: dockerErrorReason(e.data) ?? t('未知原因')
          })
        )
        return
      }
      if (e.is('DK_012')) {
        pullServerError.value = DK_ERROR_TEXT['DK_012']
        return
      }
      if (e.is('DK_002')) {
        store.markDaemonUnavailable()
        store.closePullDialog()
        return
      }
      handleCommonWriteError(e)
    }
  } finally {
    store.pullInFlight = false
  }
}

/** ---- 表格列（4.1/4.3/4.4/4.5/4.6；readonly 操作列整列不渲染——负空间） ---- */

function dictTag(map: Readonly<Record<string, DictItem>>, value: string): VNode {
  const item = dictItem(map, value)
  return h(NTag, { type: item.tag, size: 'small', bordered: false }, { default: () => item.label })
}

function withTooltip(node: VNode, text: string): VNode {
  return h(NTooltip, null, { trigger: () => node, default: () => text })
}

/** 容器操作列：supportedActions 服务端权威面驱动（4.2——六按钮照此渲染，前端不自行推断）。
 *  v1.3：「终端」居首（仅 admin ∧ state==='running' 渲染——不依据 supportedActions，
 *  角色相关能力不入该字段，api D-21；paused/stopped/过渡态容器不渲染）。 */
function renderContainerActions(row: DockerContainerItem): VNode {
  const inFlight = store.isInFlight(`container:${row.containerId}`)
  const buttons: VNode[] = []
  // 终端入口（5.9）：查看/交互类入口，无二次确认；点击只打开终端窗口
  if (row.state === 'running') {
    buttons.push(
      h(
        NButton,
        { size: 'small', onClick: () => openContainerTerminal(row) },
        { default: () => t('终端') }
      )
    )
  }
  const actionDefs: ReadonlyArray<{ action: ContainerAction; confirm: string | null; danger?: boolean }> = [
    { action: 'start', confirm: null },
    { action: 'stop', confirm: t('确认停止容器 {name}？', { name: row.name }) },
    { action: 'restart', confirm: t('确认重启容器 {name}？', { name: row.name }) },
    {
      action: 'pause',
      confirm: t('确认暂停容器 {name}？暂停后进程冻结、资源保留。', { name: row.name })
    },
    { action: 'unpause', confirm: null },
    {
      action: 'delete',
      // 加强文案（含镜像信息；运行中按钮不渲染即不可达——先停止路径自然引导）
      confirm: t('确认删除容器 {name}（镜像 {image}）？该操作不可恢复。', {
        name: row.name,
        image: row.image
      }),
      danger: true
    }
  ]
  for (const def of actionDefs) {
    if (!row.supportedActions.includes(def.action)) continue
    const exec = () => {
      void execContainerAction(row, def.action)
    }
    const buttonProps = { size: 'small', type: def.danger === true ? 'error' : 'default', ghost: def.danger === true, loading: inFlight, disabled: inFlight } as const
    const label = { default: () => CONTAINER_ACTION_TEXT[def.action] }
    buttons.push(
      def.confirm === null
        ? h(NButton, { ...buttonProps, onClick: exec }, label)
        // 有确认文案的动作：按钮只负责弹出确认，执行放在 NPopconfirm 的 onPositiveClick——
        // 按钮上再绑 onClick 的话，点一下就直接执行了，确认形同虚设。
        : h(NPopconfirm, { onPositiveClick: exec }, { trigger: () => h(NButton, buttonProps, label), default: () => def.confirm })
    )
  }
  // 过渡态 supportedActions=[] → 仅灰字「执行中」（4.2）
  if (buttons.length === 0) return h('span', { class: 'muted' }, t('执行中'))
  return h('div', { class: 'row-actions' }, buttons)
}

const containerColumns = computed<DataTableColumns<DockerContainerItem>>(() => {
  const base: DataTableColumns<DockerContainerItem> = [
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    {
      title: t('名称'),
      key: 'name',
      width: 200,
      render: (row) =>
        // 详情跳转经名称列 link（分册 3.1；观测 Drawer 按需拉取）
        h(
          NButton,
          { text: true, type: 'primary', onClick: () => store.openContainerDrawer(row) },
          { default: () => row.name }
        )
    },
    { title: t('镜像'), key: 'image', width: 220, render: (row) => h('span', { class: 'mono' }, row.image) },
    {
      title: t('状态'),
      key: 'state',
      width: 110,
      render: (row) => {
        if ((CONTAINER_STATUS as Readonly<Record<string, DictItem>>)[row.state] !== undefined) {
          return dictTag(CONTAINER_STATUS, row.state)
        }
        // 过渡态透传原值 Tag blue + Tooltip（4.1 颜色方案；操作入口由 supportedActions=[] 禁用）
        return withTooltip(
          h(NTag, { type: 'info', size: 'small', bordered: false }, { default: () => row.state }),
          t('操作进行中，完成后自动回落')
        )
      }
    },
    {
      title: t('Compose 项目'),
      key: 'composeProject',
      width: 160,
      render: (row) =>
        row.composeProject === null
          ? withTooltip(h('span', { class: 'muted' }, '—'), t('独立容器'))
          : h('span', null, row.composeProject)
    }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 340, // v1.3：300→340（运行中容器最多五按钮：终端/停止/重启/暂停/删除）
      fixed: 'right',
      render: renderContainerActions
    })
  }
  return base
})

/** readonly 视角无 fixed:right 操作列（负空间：fixed:right 列消失） */
const containerScrollX = computed(() => (authStore.isAdmin ? 1090 : 750))

/** Compose 操作列：locatable 驱动（false 全禁用 + Tooltip 兜底口径）+ 项目级在途互斥 */
function renderComposeActions(row: DockerComposeItem): VNode {
  const inFlight = store.isInFlight(`compose:${row.project}`)
  const locateTip = t('工作目录或配置文件缺失，无法执行项目级操作；可在容器页逐个操作')
  const verbDefs: ReadonlyArray<{ verb: ComposeVerb; confirm: string; danger?: boolean }> = [
    { verb: 'up', confirm: t('确认执行 up？将按配置文件创建/启动项目全部服务。') },
    {
      verb: 'restart',
      confirm: t('确认重启项目 {project} 全部服务？', { project: row.project })
    },
    {
      verb: 'down',
      // 加强文案：down 影响面=项目全容器（4.3）
      confirm: t('确认执行 down？将停止并移除项目 {project} 的全部容器。', {
        project: row.project
      }),
      danger: true
    }
  ]
  const nodes: VNode[] = []
  for (const def of verbDefs) {
    const disabled = !row.locatable || inFlight
    // 按钮只负责弹出确认，不绑 onClick：绑了的话点一下就直接执行，确认形同虚设
    const btn = h(
      NButton,
      {
        size: 'small',
        type: def.danger === true ? 'error' : 'default',
        ghost: def.danger === true,
        disabled
      },
      { default: () => COMPOSE_ACTION_TEXT[def.verb] }
    )
    // 三动词均为 Popconfirm 二次确认（4.3；down 加强文案）
    nodes.push(
      h(
        NPopconfirm,
        {
          onPositiveClick: () => {
            void execComposeAction(row, def.verb)
          }
        },
        { trigger: () => btn, default: () => def.confirm }
      )
    )
  }
  // 日志入口：locatable=false 同判禁用（logs/logs-follow 同经 CLI 定位，DK_015，PageSpec 4.3）
  const logsDisabled = !row.locatable
  const logsBtn = h(
    NButton,
    {
      size: 'small',
      disabled: logsDisabled,
      onClick: () => store.openComposeDrawer(row)
    },
    { default: () => COMPOSE_ACTION_TEXT['logs'] }
  )
  nodes.push(logsDisabled ? withTooltip(logsBtn, locateTip) : logsBtn)
  // 删除项目（ADR-033 S-50-05；admin 专属）：强确认，文案区分是否连带删除目录。
  // 按钮只负责弹出确认，不绑 onClick：删除不可恢复，绝不能点一下就执行。
  const deleteBtn = h(
    NButton,
    {
      size: 'small',
      type: 'error',
      ghost: true,
      disabled: inFlight
    },
    { default: () => t('删除项目') }
  )
  nodes.push(
    h(
      NPopconfirm,
      { onPositiveClick: () => void execComposeDelete(row) },
      {
        trigger: () => deleteBtn,
        default: () =>
          row.panelManaged
            ? t('确认删除项目 {project}？将停止并移除项目全部容器，并删除项目目录 {dir}，不可恢复。', {
                project: row.project,
                dir: row.workingDir ?? ''
              })
            : t('确认删除项目 {project}？将停止并移除项目全部容器。项目目录不在面板管理范围内，不会删除。', {
                project: row.project
              })
      }
    )
  )
  return h('div', { class: 'row-actions' }, nodes)
}

const composeColumns = computed<DataTableColumns<DockerComposeItem>>(() => {
  const base: DataTableColumns<DockerComposeItem> = [
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    {
      title: t('项目名'),
      key: 'project',
      width: 180,
      render: (row) =>
        // 项目名 link → Compose 日志 Drawer（查看类，两角色保留）
        h(
          NButton,
          { text: true, type: 'primary', onClick: () => store.openComposeDrawer(row) },
          { default: () => row.project }
        )
    },
    {
      title: t('工作目录'),
      key: 'workingDir',
      width: 260,
      render: (row) => h('span', { class: 'mono' }, row.workingDir ?? '—') // label 透传（R-13）
    },
    {
      title: t('配置文件'),
      key: 'configFile',
      width: 200,
      render: (row) => h('span', { class: 'mono' }, row.configFile ?? '—')
    },
    {
      title: t('容器'),
      key: 'containers',
      width: 200,
      render: (row) =>
        // 零容器=项目未运行（面板项目 down/stop 后仍可见，ADR-033）；不呈现「0 个容器」这种空计数
        row.containers.length === 0
          ? h(NTag, { type: 'default', size: 'small', bordered: false }, { default: () => t('未运行') })
          : withTooltip(
              h('span', null, t('{n} 个容器', { n: row.containers.length })),
              row.containers
                .map((c) => t('{name}（{state}）', { name: c.name, state: c.state }))
                .join('\n')
            )
    },
    {
      title: t('定位'),
      key: 'locatable',
      width: 110,
      render: (row) =>
        row.locatable
          ? h(NTag, { type: 'success', size: 'small', bordered: false }, { default: () => t('可操作') })
          : withTooltip(
              h(NTag, { type: 'error', size: 'small', bordered: false }, { default: () => t('定位失败') }),
              t('工作目录或配置文件缺失')
            )
    }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 360,
      fixed: 'right',
      render: renderComposeActions
    })
  }
  return base
})

const composeScrollX = computed(() => (authStore.isAdmin ? 1370 : 1010))

const imageColumns = computed<DataTableColumns<DockerImageItem>>(() => {
  const base: DataTableColumns<DockerImageItem> = [
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    { title: t('镜像'), key: 'ref', width: 300, render: (row) => h('span', { class: 'mono' }, row.ref) },
    {
      title: t('大小'),
      key: 'sizeBytes',
      width: 120,
      align: 'right',
      render: (row) => formatBytes(row.sizeBytes)
    }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 100,
      fixed: 'right',
      render: (row) => {
        const inFlight = store.isInFlight(`image:${row.imageId}`)
        return h(
          NPopconfirm,
          { onPositiveClick: () => void execImageDelete(row) },
          {
            trigger: () =>
              h(
                NButton,
                {
                  size: 'small',
                  type: 'error',
                  ghost: true,
                  loading: inFlight,
                  disabled: inFlight
                },
                { default: () => t('删除') }
              ),
            default: () => t('确认删除镜像 {ref}？被容器引用时将被拒绝。', { ref: row.ref })
          }
        )
      }
    })
  }
  return base
})

const imageScrollX = computed(() => (authStore.isAdmin ? 580 : 480))

const volumeColumns = computed<DataTableColumns<DockerVolumeItem>>(() => {
  const base: DataTableColumns<DockerVolumeItem> = [
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    {
      title: t('卷名'),
      key: 'volumeName',
      width: 260,
      render: (row) => h('span', { class: 'mono' }, row.volumeName)
    },
    { title: t('挂载点'), key: 'mountpoint', width: 300, render: (row) => row.mountpoint },
    {
      title: t('大小'),
      key: 'sizeBytes',
      width: 120,
      align: 'right',
      render: (row) => formatBytes(row.sizeBytes)
    }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 100,
      fixed: 'right',
      render: (row) => {
        const inFlight = store.isInFlight(`volume:${row.volumeName}`)
        return h(
          NPopconfirm,
          { onPositiveClick: () => void execVolumeDelete(row) },
          {
            trigger: () =>
              h(
                NButton,
                {
                  size: 'small',
                  type: 'error',
                  ghost: true,
                  loading: inFlight,
                  disabled: inFlight
                },
                { default: () => t('删除') }
              ),
            // 加强文案：数据销毁不可恢复（PRD FR-13）
            default: () =>
              t('确认删除卷 {name}？卷内数据将随删除永久销毁、不可恢复。', {
                name: row.volumeName
              })
          }
        )
      }
    })
  }
  return base
})

const volumeScrollX = computed(() => (authStore.isAdmin ? 840 : 740))

const networkColumns = computed<DataTableColumns<DockerNetworkItem>>(() => {
  const base: DataTableColumns<DockerNetworkItem> = [
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    { title: t('名称'), key: 'name', width: 220, render: (row) => row.name },
    { title: t('驱动'), key: 'driver', width: 140, render: (row) => row.driver }, // 开放集合原值透传
    {
      title: t('子网'),
      key: 'subnet',
      width: 200,
      render: (row) => (!row.subnet ? h('span', { class: 'muted' }, '—') : row.subnet)
    }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 100,
      fixed: 'right',
      render: (row) => {
        const inFlight = store.isInFlight(`network:${row.networkId}`)
        return h(
          NPopconfirm,
          { onPositiveClick: () => void execNetworkDelete(row) },
          {
            trigger: () =>
              h(
                NButton,
                {
                  size: 'small',
                  type: 'error',
                  ghost: true,
                  loading: inFlight,
                  disabled: inFlight
                },
                { default: () => t('删除') }
              ),
            default: () => t('确认删除网络 {name}？', { name: row.name })
          }
        )
      }
    })
  }
  return base
})

const networkScrollX = computed(() => (authStore.isAdmin ? 720 : 620))

function containerRowKey(row: DockerContainerItem): string {
  return row.containerId
}
function composeRowKey(row: DockerComposeItem): string {
  return row.project
}
function imageRowKey(row: DockerImageItem): string {
  return row.imageId
}
function volumeRowKey(row: DockerVolumeItem): string {
  return row.volumeName
}
function networkRowKey(row: DockerNetworkItem): string {
  return row.networkId
}

/** ---- 生命周期（进入页面 status 先行；卸载清理 Dialog/inFlight/过期标记/全部 WS 订阅） ---- */

onMounted(() => {
  void store.loadStatus().then(() => {
    if (store.daemon !== null && !store.daemonUnavailable) store.ensureTabLoaded('containers')
  })
})

onUnmounted(() => {
  if (composeProjectTimer !== null) {
    clearTimeout(composeProjectTimer)
    composeProjectTimer = null
  }
  // 容器终端窗口随页面离开自动关闭（WS 清理在组件 onUnmounted 配对收口）
  terminalTarget.value = null
  store.resetView()
  appsStore.resetView()
})

// ---- v1.1 创建类 Modal（api-docker-mgmt.md v1.1 FR-19~22；表单字段集=D0 拍板 2026-11-21 基础全集）----
const showContainerCreate = ref(false)
const showVolumeCreate = ref(false)
const showNetworkCreate = ref(false)
const showComposeCreate = ref(false)

/** 端口/环境变量/挂载为多行动态增删（拍板「多组」；空行提交前过滤） */
const ccForm = reactive({
  name: '',
  image: '',
  ports: [{ hostPort: '', containerPort: '' }],
  envs: [{ key: '', value: '' }],
  mounts: [{ source: '', target: '' }],
  restartPolicy: 'unless-stopped',
  network: null as string | null
})
const vcForm = reactive({ name: '', driver: 'local' })
const ncForm = reactive({ name: '', driver: 'bridge', subnet: '', gateway: '' })
const pjForm = reactive({ projectName: '', composeYaml: '', autoUp: true })

const ccInFlight = ref(false)
const vcInFlight = ref(false)
const ncInFlight = ref(false)
const pjInFlight = ref(false)
/** 弹窗内服务端错误（字段格式错误与执行失败保留弹窗供修正重试，沿 5.4 拉取 Dialog 口径） */
const ccServerError = ref<string | null>(null)
const vcServerError = ref<string | null>(null)
const ncServerError = ref<string | null>(null)
const pjServerError = ref<string | null>(null)

const restartPolicyOptions = computed<SelectOption[]>(() => [
  { label: t('除非手动停止'), value: 'unless-stopped' },
  { label: t('总是重启'), value: 'always' },
  { label: t('失败时重启'), value: 'on-failure' },
  { label: t('不重启'), value: 'no' }
])
/** 容器创建弹窗网络下拉（清单取自网络 Tab 同源投影；留空=默认 bridge） */
const networkOptions = computed<SelectOption[]>(() =>
  store.networkItems.map((n) => ({ label: n.name, value: n.name }))
)

function createErrorText(e: ApiError): string {
  const text = DK_ERROR_TEXT[e.code] ?? e.code
  const reason = dockerErrorReason(e.data)
  return reason !== null ? t('{message}：{reason}', { message: text, reason }) : text
}

function openContainerCreate(): void {
  ccServerError.value = null
  if (store.networkItems.length === 0) void store.loadNetworks()
  showContainerCreate.value = true
}
function openVolumeCreate(): void {
  vcServerError.value = null
  showVolumeCreate.value = true
}
function openNetworkCreate(): void {
  ncServerError.value = null
  showNetworkCreate.value = true
}
function openComposeCreate(): void {
  pjServerError.value = null
  showComposeCreate.value = true
}

function resetCcForm(): void {
  ccForm.name = ''
  ccForm.image = ''
  ccForm.ports = [{ hostPort: '', containerPort: '' }]
  ccForm.envs = [{ key: '', value: '' }]
  ccForm.mounts = [{ source: '', target: '' }]
  ccForm.restartPolicy = 'unless-stopped'
  ccForm.network = null
}

async function doContainerCreate(): Promise<void> {
  if (ccInFlight.value) return
  ccServerError.value = null
  ccInFlight.value = true
  try {
    const data = await containerCreate({
      name: ccForm.name,
      image: ccForm.image,
      ports: ccForm.ports.filter((p) => p.hostPort !== '' || p.containerPort !== ''),
      env: ccForm.envs.filter((v) => v.key !== ''),
      mounts: ccForm.mounts.filter((m) => m.source !== '' || m.target !== ''),
      restartPolicy: ccForm.restartPolicy,
      network: ccForm.network || undefined
    })
    message.success(t('容器已创建并启动：{name}', { name: data.name }))
    showContainerCreate.value = false
    resetCcForm()
    await refreshAll()
  } catch (e) {
    if (!(e instanceof ApiError)) return
    if (e.is('DK_002')) {
      store.markDaemonUnavailable()
      return
    }
    // 字段格式（019~022）/创建与拉取失败（023/013）/参数兜底（001）：弹窗保持打开
    if (['DK_001', 'DK_013', 'DK_019', 'DK_020', 'DK_021', 'DK_022', 'DK_023'].includes(e.code)) {
      ccServerError.value = createErrorText(e)
      return
    }
    handleCommonWriteError(e)
  } finally {
    ccInFlight.value = false
  }
}

async function doVolumeCreate(): Promise<void> {
  if (vcInFlight.value) return
  vcServerError.value = null
  vcInFlight.value = true
  try {
    const data = await volumeCreate(vcForm.name, vcForm.driver || undefined)
    message.success(t('卷已创建：{name}', { name: data.name }))
    showVolumeCreate.value = false
    vcForm.name = ''
    await refreshAll()
  } catch (e) {
    if (!(e instanceof ApiError)) return
    if (e.is('DK_002')) {
      store.markDaemonUnavailable()
      return
    }
    if (e.is('DK_001') || e.is('DK_024')) {
      vcServerError.value = createErrorText(e)
      return
    }
    handleCommonWriteError(e)
  } finally {
    vcInFlight.value = false
  }
}

async function doNetworkCreate(): Promise<void> {
  if (ncInFlight.value) return
  ncServerError.value = null
  ncInFlight.value = true
  try {
    const data = await networkCreate(ncForm.name, ncForm.driver || undefined, ncForm.subnet || undefined, ncForm.gateway || undefined)
    message.success(t('网络已创建：{name}', { name: data.name }))
    showNetworkCreate.value = false
    ncForm.name = ''
    ncForm.subnet = ''
    ncForm.gateway = ''
    await refreshAll()
  } catch (e) {
    if (!(e instanceof ApiError)) return
    if (e.is('DK_002')) {
      store.markDaemonUnavailable()
      return
    }
    if (e.is('DK_001') || e.is('DK_025')) {
      ncServerError.value = createErrorText(e)
      return
    }
    handleCommonWriteError(e)
  } finally {
    ncInFlight.value = false
  }
}

async function doComposeCreate(): Promise<void> {
  if (pjInFlight.value) return
  pjServerError.value = null
  pjInFlight.value = true
  try {
    const data = await composeCreate(pjForm.projectName, pjForm.composeYaml, pjForm.autoUp)
    message.success(
      data.started
        ? t('Compose 项目已创建并启动：{project}', { project: data.projectName })
        : t('Compose 项目已创建：{project}（未启动，可在列表中启动）', { project: data.projectName })
    )
    showComposeCreate.value = false
    pjForm.projectName = ''
    pjForm.composeYaml = ''
    pjForm.autoUp = true
    await refreshAll()
  } catch (e) {
    if (!(e instanceof ApiError)) return
    if (e.is('DK_002')) {
      store.markDaemonUnavailable()
      return
    }
    // YAML 校验（026，reason 带行号）/项目名占用（027）/执行失败与互斥（016/018）：保留弹窗修正
    if (['DK_001', 'DK_016', 'DK_018', 'DK_026', 'DK_027'].includes(e.code)) {
      pjServerError.value = createErrorText(e)
      return
    }
    handleCommonWriteError(e)
  } finally {
    pjInFlight.value = false
  }
}
</script>

<template>
  <div class="page">
    <!-- 4.0 页头：daemon 接管状态 Card（恒为第一区块；引导态下保留刷新=安装后重试入口） -->
    <n-card size="small" :title="t('Docker 接管状态')">
      <template #header-extra>
        <n-button size="small" :loading="store.statusLoading" @click="refreshAll()">{{ t('刷新') }}</n-button>
      </template>
      <n-spin v-if="store.statusLoading && store.daemon === null" size="small" class="header-state" />
      <n-alert v-else-if="store.statusFailed" type="error" :title="t('接管状态获取失败')">
        <n-button size="small" @click="refreshAll()">{{ t('重试') }}</n-button>
      </n-alert>
      <template v-else-if="store.daemon !== null && daemonDict !== null">
        <div class="status-row">
          <span class="status-label">{{ t('接管状态') }}</span>
          <n-tag :type="daemonDict.tag" size="small" :bordered="false">{{ daemonDict.label }}</n-tag>
          <span class="status-label">{{ t('版本') }}</span>
          <span class="meta-inline">{{ versionText }}</span>
          <template v-if="unavailableDetail !== ''">
            <span class="status-label">{{ t('不可用原因') }}</span>
            <span class="meta-inline">{{ unavailableDetail }}</span>
          </template>
        </div>
        <div class="meta">{{ t('数据生成于 {time}', { time: statusGeneratedAtText }) }}</div>
      </template>
    </n-card>

    <!-- 引导态（state=unavailable）：整页降级 NEmpty，不渲染五 Tab 与任何清单内容（FL S-45-02） -->
    <n-card v-if="store.daemonUnavailable" size="small">
      <n-empty :description="guideText" class="empty" />
    </n-card>

    <!-- 六 Tab：容器 / 应用 / Compose / 镜像 / 卷 / 网络（懒加载） -->
    <n-card v-else-if="store.daemon !== null" size="small">
      <n-tabs v-model:value="activeTab" type="line">
        <!-- Tab 1 容器（4.1 工具条 + 表单；v1.1 起含「创建容器」入口） -->
        <n-tab-pane name="containers" :tab="t('容器')">
          <div class="controls-row">
            <n-select
              v-model:value="stateFilter"
              multiple
              clearable
              :options="stateOptions"
              class="ctrl-filter"
              :placeholder="t('状态（空=全部）')"
            />
            <n-input
              v-model:value="composeProjectFilter"
              clearable
              class="ctrl-input"
              :placeholder="t('Compose 项目（精确匹配）')"
            />
            <n-button v-if="authStore.isAdmin" type="primary" @click="openContainerCreate()">{{ t('创建容器') }}</n-button>
            <n-button :loading="store.containerLoading" @click="store.loadContainers()">{{ t('刷新') }}</n-button>
          </div>
          <div class="meta">
            {{ t('数据生成于 {time} · 共 {n} 个容器', { time: containerGeneratedAtText, n: store.containerTotal }) }}
          </div>
          <n-data-table
            :columns="containerColumns"
            :data="store.containerItems"
            :loading="store.containerLoading"
            :scroll-x="containerScrollX"
            :row-key="containerRowKey"
          >
            <template #empty>
              <n-empty :description="t('当前无容器')" class="empty" />
            </template>
          </n-data-table>
        </n-tab-pane>

        <!-- Tab 2 应用（v1.2 ADR-033 S-62：面板生成的容器化应用；清单两角色可看，
             创建/启停/建站/删除 admin 专属——组件内按角色渲染负空间） -->
        <n-tab-pane name="apps" :tab="t('应用')">
          <AppsTab />
        </n-tab-pane>

        <!-- Tab 3 Compose（4.3：无筛选参数全量视图；locatable 预警 + 定位失败兜底口径；
             v1.2 起零容器项目呈现「未运行」且可再次启动、可删除） -->
        <n-tab-pane name="compose" tab="Compose">
          <div class="controls-row">
            <n-button v-if="authStore.isAdmin" type="primary" @click="openComposeCreate()">{{ t('新建项目') }}</n-button>
            <n-button :loading="store.composeLoading" @click="store.loadCompose()">{{ t('刷新') }}</n-button>
          </div>
          <div class="meta">
            {{ t('数据生成于 {time} · 共 {n} 个项目', { time: composeGeneratedAtText, n: store.composeTotal }) }}
          </div>
          <!-- readonly 处置线索（无写入口，不虚构操作路径） -->
          <div v-if="!authStore.isAdmin" class="meta">
            {{ t('如需处置，请联系管理员或经服务器本地操作') }}
          </div>
          <n-data-table
            :columns="composeColumns"
            :data="store.composeItems"
            :loading="store.composeLoading"
            :scroll-x="composeScrollX"
            :row-key="composeRowKey"
          >
            <template #empty>
              <n-empty :description="t('当前无项目')" class="empty" />
            </template>
          </n-data-table>
        </n-tab-pane>

        <!-- Tab 3 镜像（4.4：拉取按钮 admin 专属——readonly 不渲染非禁用，负空间） -->
        <n-tab-pane name="images" :tab="t('镜像')">
          <div class="controls-row">
            <n-button
              v-if="authStore.isAdmin"
              type="primary"
              :disabled="store.pullInFlight"
              @click="store.openPullDialog()"
            >
              {{ t('拉取镜像') }}
            </n-button>
            <n-button v-if="authStore.isAdmin" :disabled="buildRunning" @click="openBuild()">
              {{ t('构建镜像') }}
            </n-button>
            <n-button :loading="store.imageLoading" @click="store.loadImages()">{{ t('刷新') }}</n-button>
          </div>
          <div class="meta">
            {{ t('数据生成于 {time} · 共 {n} 个镜像', { time: imageGeneratedAtText, n: store.imageTotal }) }}
          </div>
          <n-data-table
            :columns="imageColumns"
            :data="store.imageItems"
            :loading="store.imageLoading"
            :scroll-x="imageScrollX"
            :row-key="imageRowKey"
          >
            <template #empty>
              <n-empty :description="t('当前无镜像')" class="empty" />
            </template>
          </n-data-table>
        </n-tab-pane>

        <!-- Tab 4 卷（4.5：数据销毁确认随操作列，readonly 整列不渲染） -->
        <n-tab-pane name="volumes" :tab="t('卷')">
          <div class="controls-row">
            <n-button v-if="authStore.isAdmin" type="primary" @click="openVolumeCreate()">{{ t('创建卷') }}</n-button>
            <n-button :loading="store.volumeLoading" @click="store.loadVolumes()">{{ t('刷新') }}</n-button>
          </div>
          <div class="meta">
            {{ t('数据生成于 {time} · 共 {n} 个卷', { time: volumeGeneratedAtText, n: store.volumeTotal }) }}
          </div>
          <n-data-table
            :columns="volumeColumns"
            :data="store.volumeItems"
            :loading="store.volumeLoading"
            :scroll-x="volumeScrollX"
            :row-key="volumeRowKey"
          >
            <template #empty>
              <n-empty :description="t('当前无卷')" class="empty" />
            </template>
          </n-data-table>
        </n-tab-pane>

        <!-- Tab 5 网络（4.6：预定义网络如实呈现，删除以服务端权威拒绝为准） -->
        <n-tab-pane name="networks" :tab="t('网络')">
          <div class="controls-row">
            <n-button v-if="authStore.isAdmin" type="primary" @click="openNetworkCreate()">{{ t('创建网络') }}</n-button>
            <n-button :loading="store.networkLoading" @click="store.loadNetworks()">{{ t('刷新') }}</n-button>
          </div>
          <div class="meta">
            {{ t('数据生成于 {time} · 共 {n} 个网络', { time: networkGeneratedAtText, n: store.networkTotal }) }}
          </div>
          <n-data-table
            :columns="networkColumns"
            :data="store.networkItems"
            :loading="store.networkLoading"
            :scroll-x="networkScrollX"
            :row-key="networkRowKey"
          >
            <template #empty>
              <n-empty :description="t('当前无网络')" class="empty" />
            </template>
          </n-data-table>
        </n-tab-pane>
      </n-tabs>
    </n-card>

    <!-- 容器详情 Drawer（5.1：stats 快照 + 日志双 Card；关闭即断 WS） -->
    <container-detail-drawer />
    <!-- Compose 日志 Drawer（5.2：单日志 Card + label 透传 + locatable 降级） -->
    <compose-logs-drawer />
    <!-- 拉取镜像 Dialog（5.4，admin 专属；readonly 不渲染整组件——无入口即无表单形态） -->
    <n-modal v-if="authStore.isAdmin" v-model:show="buildShow" preset="card" :title="t('构建镜像')" style="width: 640px">
      <p class="meta">{{ t('选择含 Dockerfile 的目录。可选标签。只在本机构建，不推送到仓库。') }}</p>
      <n-alert v-if="buildError !== ''" type="error" :bordered="false" class="create-error">{{ buildError }}</n-alert>
      <n-form label-placement="left" label-width="72">
        <n-form-item :label="t('目录')"><n-input v-model:value="buildDir" :placeholder="t('绝对路径，目录里要有 Dockerfile')" /></n-form-item>
        <n-form-item :label="t('标签')"><n-input v-model:value="buildTag" :placeholder="t('可选，例如 app:1.0')" /></n-form-item>
      </n-form>
      <pre v-if="buildLog !== ''" class="build-log">{{ buildLog }}</pre>
      <template #footer>
        <n-button :disabled="buildRunning" @click="buildShow = false">{{ t('关闭') }}</n-button>
        <n-button type="primary" :loading="buildRunning" @click="onBuild()">{{ t('开始构建') }}</n-button>
      </template>
    </n-modal>
    <pull-image-modal
      v-if="authStore.isAdmin"
      v-model:show="store.pullDialogVisible"
      :submitting="store.pullInFlight"
      :server-error="pullServerError"
      @submit="onPullSubmit"
    />

    <!-- 容器终端窗口（5.9，v1.3；同页最多一个，开新的即关闭旧的；readonly 无「终端」按钮即无窗口） -->
    <container-terminal-modal
      v-if="authStore.isAdmin"
      v-model:show="terminalShow"
      :container-id="terminalTarget?.containerId ?? ''"
      :name="terminalTarget?.name ?? ''"
    />

    <!-- v1.1 创建类 Dialog ×4（admin 专属，readonly 不渲染沿 ADR-018 负空间；字段错误/执行失败保留弹窗修正重试） -->
    <n-modal v-if="authStore.isAdmin" v-model:show="showContainerCreate" preset="card" :title="t('创建容器')" style="width: 640px">
      <n-alert v-if="ccServerError !== null" type="error" :title="t('创建失败')" :bordered="false" class="create-error">{{ ccServerError }}</n-alert>
      <n-form label-placement="left" label-width="90">
        <n-form-item :label="t('容器名')"><n-input v-model:value="ccForm.name" :placeholder="t('字母或数字开头，可含 . _ -，如 my-app')" /></n-form-item>
        <n-form-item :label="t('镜像')"><n-input v-model:value="ccForm.image" :placeholder="t('nginx:latest（本地不存在会自动拉取）')" /></n-form-item>
        <n-form-item :label="t('端口映射')">
          <div class="row-list">
            <div v-for="(p, i) in ccForm.ports" :key="i" class="kv-row">
              <n-input v-model:value="p.hostPort" :placeholder="t('主机端口')" />
              <span class="kv-sep">:</span>
              <n-input v-model:value="p.containerPort" :placeholder="t('容器端口')" />
              <n-button size="small" quaternary :disabled="ccForm.ports.length === 1" @click="ccForm.ports.splice(i, 1)">{{ t('删除') }}</n-button>
            </div>
            <n-button size="small" dashed class="row-add" @click="ccForm.ports.push({ hostPort: '', containerPort: '' })">{{ t('添加端口映射') }}</n-button>
          </div>
        </n-form-item>
        <n-form-item :label="t('环境变量')">
          <div class="row-list">
            <div v-for="(v, i) in ccForm.envs" :key="i" class="kv-row">
              <n-input v-model:value="v.key" placeholder="KEY" />
              <span class="kv-sep">=</span>
              <n-input v-model:value="v.value" placeholder="value" />
              <n-button size="small" quaternary :disabled="ccForm.envs.length === 1" @click="ccForm.envs.splice(i, 1)">{{ t('删除') }}</n-button>
            </div>
            <n-button size="small" dashed class="row-add" @click="ccForm.envs.push({ key: '', value: '' })">{{ t('添加环境变量') }}</n-button>
          </div>
        </n-form-item>
        <n-form-item :label="t('挂载')">
          <div class="row-list">
            <div v-for="(m, i) in ccForm.mounts" :key="i" class="kv-row">
              <n-input v-model:value="m.source" :placeholder="t('宿主机路径或卷名')" />
              <span class="kv-sep">:</span>
              <n-input v-model:value="m.target" :placeholder="t('容器内路径')" />
              <n-button size="small" quaternary :disabled="ccForm.mounts.length === 1" @click="ccForm.mounts.splice(i, 1)">{{ t('删除') }}</n-button>
            </div>
            <n-button size="small" dashed class="row-add" @click="ccForm.mounts.push({ source: '', target: '' })">{{ t('添加挂载') }}</n-button>
          </div>
        </n-form-item>
        <n-form-item :label="t('重启策略')"><n-select v-model:value="ccForm.restartPolicy" :options="restartPolicyOptions" /></n-form-item>
        <n-form-item :label="t('网络')"><n-select v-model:value="ccForm.network" :options="networkOptions" clearable :placeholder="t('留空使用默认 bridge')" /></n-form-item>
      </n-form>
      <template #footer>
        <n-button type="primary" :loading="ccInFlight" @click="doContainerCreate()">{{ t('创建并启动') }}</n-button>
      </template>
    </n-modal>

    <n-modal v-if="authStore.isAdmin" v-model:show="showVolumeCreate" preset="card" :title="t('创建卷')" style="width: 420px">
      <n-alert v-if="vcServerError !== null" type="error" :title="t('创建失败')" :bordered="false" class="create-error">{{ vcServerError }}</n-alert>
      <n-form label-placement="left" label-width="70">
        <n-form-item :label="t('卷名')"><n-input v-model:value="vcForm.name" :placeholder="t('如 site-data')" /></n-form-item>
        <n-form-item :label="t('驱动')"><n-input v-model:value="vcForm.driver" placeholder="local" /></n-form-item>
      </n-form>
      <template #footer>
        <n-button type="primary" :loading="vcInFlight" @click="doVolumeCreate()">{{ t('创建') }}</n-button>
      </template>
    </n-modal>

    <n-modal v-if="authStore.isAdmin" v-model:show="showNetworkCreate" preset="card" :title="t('创建网络')" style="width: 460px">
      <n-alert v-if="ncServerError !== null" type="error" :title="t('创建失败')" :bordered="false" class="create-error">{{ ncServerError }}</n-alert>
      <n-form label-placement="left" label-width="70">
        <n-form-item :label="t('网络名')"><n-input v-model:value="ncForm.name" :placeholder="t('如 app-net')" /></n-form-item>
        <n-form-item :label="t('驱动')"><n-input v-model:value="ncForm.driver" placeholder="bridge" /></n-form-item>
        <n-form-item :label="t('子网')"><n-input v-model:value="ncForm.subnet" :placeholder="t('172.18.0.0/16（可选）')" /></n-form-item>
        <n-form-item :label="t('网关')"><n-input v-model:value="ncForm.gateway" :placeholder="t('172.18.0.1（可选）')" /></n-form-item>
      </n-form>
      <template #footer>
        <n-button type="primary" :loading="ncInFlight" @click="doNetworkCreate()">{{ t('创建') }}</n-button>
      </template>
    </n-modal>

    <n-modal v-if="authStore.isAdmin" v-model:show="showComposeCreate" preset="card" :title="t('新建 Compose 项目')" style="width: 640px">
      <n-alert v-if="pjServerError !== null" type="error" :title="t('创建失败')" :bordered="false" class="create-error">{{ pjServerError }}</n-alert>
      <n-form label-placement="left" label-width="90">
        <n-form-item :label="t('项目名')"><n-input v-model:value="pjForm.projectName" :placeholder="t('小写字母/数字/连字符')" /></n-form-item>
        <n-form-item label="compose.yml"><n-input v-model:value="pjForm.composeYaml" type="textarea" :rows="14" :placeholder="t('粘贴 compose.yml 内容（服务端校验，报错带行号）')" /></n-form-item>
        <n-form-item :label="t('启动')">
          <n-switch v-model:value="pjForm.autoUp" />
          <span class="switch-label">{{ t('创建后自动启动') }}</span>
        </n-form-item>
      </n-form>
      <template #footer>
        <n-button type="primary" :loading="pjInFlight" @click="doComposeCreate()">{{ pjForm.autoUp ? t('创建并启动') : t('创建') }}</n-button>
      </template>
    </n-modal>
  </div>
</template>

<style scoped>
.build-log {
  max-height: 280px;
  overflow: auto;
  margin: 0;
  padding: 10px 12px;
  border-radius: 8px;
  background: var(--dg-surface-2);
  white-space: pre-wrap;
  font-size: 12px;
}
.page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.status-row {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.status-label {
  font-size: 12px;
  opacity: 0.6;
}
.meta-inline {
  font-size: 13px;
}
.header-state {
  display: inline-flex;
}
.controls-row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 8px;
}
.ctrl-filter {
  width: 220px;
}
.ctrl-input {
  width: 240px;
}
.meta {
  font-size: 12px;
  opacity: 0.6;
  margin-bottom: 8px;
}
.muted {
  opacity: 0.55;
}
.mono {
  font-family: var(--dg-font-mono);
  font-size: 12px;
  word-break: break-all;
}
.empty {
  padding: 24px 0;
}
.row-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.create-error {
  margin-bottom: 12px;
}
.row-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
  width: 100%;
}
.kv-row {
  display: flex;
  align-items: center;
  gap: 6px;
}
.kv-row > .n-input {
  flex: 1;
}
.kv-sep {
  flex: none;
  opacity: 0.6;
}
.row-add {
  align-self: flex-start;
}
.switch-label {
  margin-left: 8px;
}
</style>
