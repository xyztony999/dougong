<script setup lang="ts">
/**
 * 「包与扩展」页签（PageSpec env-mgmt v1.8 4.2.10 + 用户裁决增补；api v1.9 D-27~D-32）：
 * php_fpm（系统包管理器）/ python（pip）/ node（npm·bun·pnpm）三类环境的包清单、
 * 安装（可指定版本；代装 bun/pnpm）、升级、卸载（单包气泡；命中面板依赖与批量走弹窗）。
 * 清单与任务观测两角色同等；写入口 admin 专属（readonly 负空间，ADR-018）。
 * 在途横幅与任务 Drawer「包任务」详情区共用 envStore 里同一份包任务详情与 5s 轮询；
 * 终态跃迁重拉本清单并出结果提示——不重拉环境全景（包任务不改变环境条目实况）。
 * 面板依赖警示文案、版本新旧关系一律取服务端下发，前端不复制清单、不自行比较版本号。
 */
import { computed, h, onMounted, onUnmounted, ref, watch } from 'vue'
import { NButton, NPopconfirm, NTag, NTree, NTooltip, useMessage } from 'naive-ui'
import type { DataTableColumns, TreeOption } from 'naive-ui'
import {
  envPackageBatchInstall,
  envPackageBatchUpgrade,
  envPackageExport,
  envPackageInstall,
  envPackageList,
  envPackageTaskList,
  envPackageTree,
  envPackageUninstall,
  envPackageUpgrade,
  envPackageUpgradeCheck,
  envPackageVersions
} from '@/api/env'
import { ApiError } from '@/api/http'
import { useAuthStore } from '@/stores/auth'
import { useEnvStore } from '@/stores/env'
import { isFieldErrorList } from '@/types/auth'
import type {
  EnvPackageEntry,
  EnvPackageListData,
  EnvPackageTaskDetail,
  EnvPackageTreeNode,
  EnvPackageTreeData,
  EnvPackageUpgradeCheckData,
  EnvPackageVersionItem,
  EnvPackageVersionsData
} from '@/types/env'
import { PACKAGE_BATCH_MAX } from '@/types/env'
import type { EnvType, PackageManager } from '@/types/enums'
import { formatTime } from '@/utils/format'
import { t } from '@/i18n'
import {
  PKG_BATCH_UNINSTALL_MAX,
  canProxyInstall,
  globalCommandDirOf,
  inFlightBannerText,
  installNoteText,
  invalidBatchPackages,
  isProxyInstallTask,
  managerLabel,
  matchPackageFilter,
  missingManagerNote,
  packageNamePlaceholder,
  packageNameRuleText,
  packageTaskDoneText,
  packageTaskFailedText,
  parseBatchPackageInput,
  peclUnavailableText,
  phpExtEffectText,
  proxyInstallDoneText,
  treeNodeLabel,
  upgradeAvailabilityLabel,
  upgradeCheckNoteText,
  validPackageName,
  versionRelationLabel
} from '../packageMeta'

const props = defineProps<{
  envType: EnvType
  installed: boolean | null
  serviceRunning: boolean | null
  /** 页面头部「重启」进行中（PHP 生效提示里的「重启服务」复用页面的服务操作） */
  restarting: boolean
  /** v1.11 多版本切换器所选 PHP 版本（仅 php_fpm；缺省=默认版本） */
  phpVersion?: string | null
}>()

/** v1.11 按版本寻址：php_fpm 通道传递当前所选版本，其余环境不传 */
const phpVersionParam = computed(() =>
  props.envType === 'php_fpm' && props.phpVersion != null && props.phpVersion !== ''
    ? props.phpVersion
    : undefined
)
/** 多版本 PHP 下 distro 包名须带同一版本段（php8.3-xxx） */
const distroVersionPrefix = computed(() =>
  props.envType === 'php_fpm' && phpVersionParam.value !== undefined
    ? `php${phpVersionParam.value}-`
    : ''
)
const distroPrefixRule = computed(() =>
  distroVersionPrefix.value !== ''
    ? t('（多版本下须以 {prefix} 开头）', { prefix: distroVersionPrefix.value })
    : ''
)
const namePlaceholder = computed(() =>
  formManager.value === 'distro' && distroVersionPrefix.value !== ''
    ? t('如 {prefix}xdebug', { prefix: distroVersionPrefix.value })
    : formManager.value !== null
      ? packageNamePlaceholder(formManager.value)
      : ''
)

const emit = defineEmits<{
  (e: 'view-task', taskId: number, kind: 'env' | 'package'): void
  (e: 'open-history'): void
  (e: 'restart-service'): void
}>()

const authStore = useAuthStore()
const store = useEnvStore()
const message = useMessage()

/** 单元格等宽字体（列渲染函数生成的节点不带本组件局部样式，走主题令牌内联） */
const MONO = { fontFamily: 'var(--dg-font-mono)' }
/** 操作列按钮组 */
const ROW_ACTIONS = { display: 'flex', flexWrap: 'wrap', gap: '8px', alignItems: 'center' } as const

function isTaskInFlight(status: string): boolean {
  return status === 'pending' || status === 'running'
}

function reasonOf(data: unknown, fallback: string | null): string {
  const r = (data as Record<string, unknown> | null)?.reason
  if (typeof r === 'string' && r !== '') return r
  return fallback ?? ''
}

function taskIdOf(data: unknown): number | null {
  const id = (data as Record<string, unknown> | null)?.taskId
  return typeof id === 'number' ? id : null
}

/** ---- 清单 ---- */

const listData = ref<EnvPackageListData | null>(null)
const listLoading = ref(false)
/** 清单加载失败原因（ENV_010 等）→ 页签内 NResult error + 重试 */
const listError = ref<string | null>(null)
/** 包管理器不可用原因（ENV_009；distro 通道 ENV_001）→ 页签内警示条，写入口禁用 */
const managerUnavailable = ref<string | null>(null)
/** 环境在操作中途被卸载（ENV_004）→ 回到「未安装」提示 */
const envGone = ref(false)
/** 解析后的管理器（清单成功返回后落定）；切换二级页签即改它并重拉 */
const currentManager = ref<PackageManager | null>(null)
const filterText = ref('')
const checkedNames = ref<Array<string | number>>([])

const showNotInstalled = computed(() => props.installed === false || envGone.value)
const packages = computed(() => listData.value?.packages ?? [])
const rows = computed(() => packages.value.filter((p) => matchPackageFilter(p.name, filterText.value)))
const byName = computed(() => new Map(packages.value.map((p) => [p.name, p])))
const selectedNames = computed(() => checkedNames.value.map(String))
/** 检出的管理器（node 二级页签只渲染检出项） */
const managerTabs = computed(() => (listData.value?.managers ?? []).filter((m) => m.available))
/** 未检出的管理器（灰字说明 + admin 专属「安装」——面板经 npm 代装） */
const missingManagers = computed(() => (listData.value?.managers ?? []).filter((m) => !m.available))
/** npm 自身是否检出：代装 bun/pnpm 要经 npm，npm 缺席时没有安装通道 */
const npmAvailable = computed(() =>
  (listData.value?.managers ?? []).some((m) => m.manager === 'npm' && m.available)
)
const overBatchMax = computed(() => selectedNames.value.length > PKG_BATCH_UNINSTALL_MAX)

/** php_fpm 双通道（v1.10）：系统包管理器（distro）与 PECL 扩展；非 Debian/Ubuntu 时 PECL 不可选 */
const peclManager = computed(
  () => (listData.value?.managers ?? []).find((m) => m.manager === 'pecl') ?? null
)
const peclSupported = computed(
  () => props.envType === 'php_fpm' && peclManager.value?.available === true
)
/** 未检出管理器清单（php_fpm 的 PECL 通道单独以「暂不支持」说明呈现，不混入整体未检出提示） */
const missingManagerItems = computed(() =>
  missingManagers.value.filter(
    (m) => !(props.envType === 'php_fpm' && m.manager === 'pecl')
  )
)
const phpChannelTab = computed({
  get: () => currentManager.value ?? 'distro',
  set: (m: string) => {
    void switchManager(m)
  }
})

/** ---- v1.10 包更新检测（仅用户主动点击「检查更新」时调用；不缓存、切换/刷新后清空） ---- */
const checkResult = ref<EnvPackageUpgradeCheckData | null>(null)
const checkError = ref<string | null>(null)
const checking = ref(false)
const checkByPackage = computed(
  () => new Map((checkResult.value?.items ?? []).map((it) => [it.packageName, it]))
)
const checkNoteText = computed(() =>
  checkResult.value === null
    ? ''
    : upgradeCheckNoteText(checkResult.value.indexBased, formatTime(checkResult.value.checkedAt))
)

function clearCheckResult(): void {
  checkResult.value = null
  checkError.value = null
}

/** 「检查更新」：用户主动触发一次（不随清单加载、不轮询）；ENV_018 就地提示 + 重试 */
async function runUpgradeCheck(): Promise<void> {
  const mgr = currentManager.value
  if (mgr === null || checking.value) return
  checking.value = true
  checkError.value = null
  try {
    checkResult.value = await envPackageUpgradeCheck(props.envType, mgr, phpVersionParam.value)
  } catch (e) {
    checkResult.value = null
    if (e instanceof ApiError) {
      if (e.is('ENV_018')) {
        checkError.value = reasonOf(e.data, t('请稍后重试'))
      } else if (e.is('ENV_016')) {
        message.error(peclUnavailableText(reasonOf(e.data, null)))
      } else if (e.is('ENV_004')) {
        envGone.value = true
      } else if (e.is('ENV_009') || e.is('ENV_001')) {
        managerUnavailable.value = reasonOf(e.data, t('包管理器不可用'))
      } else {
        message.error(e.message)
      }
    } else {
      checkError.value = t('请稍后重试')
    }
  } finally {
    checking.value = false
  }
}

/** ---- v1.10 导出清单（admin 专属，CSV 流下载；写审计） ---- */
const exporting = ref(false)

async function doExport(): Promise<void> {
  if (!authStore.isAdmin || exporting.value) return
  const mgr = currentManager.value
  if (mgr === null) return
  exporting.value = true
  try {
    await envPackageExport(props.envType, mgr, phpVersionParam.value)
    message.success(t('包清单已开始下载'))
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('ENV_004')) {
        envGone.value = true
        message.error(t('环境未安装'))
      } else if (e.is('ENV_009') || e.is('ENV_001')) {
        message.error(t('包管理器不可用：{reason}', { reason: reasonOf(e.data, t('未检出命令')) }))
        void loadList()
      } else if (e.is('ENV_010')) {
        message.error(reasonOf(e.data, t('包清单查询失败')))
      } else {
        message.error(e.message)
      }
    }
  } finally {
    exporting.value = false
  }
}

/** ---- v1.10 批量安装 / 升级所选（admin 专属；≤20，不指定版本） ---- */
const batchInstallShow = ref(false)
const batchInstallInput = ref('')
const batchInstallError = ref('')
const batchSubmitting = ref(false)
const batchInstallNames = computed(() => parseBatchPackageInput(batchInstallInput.value))
const batchInstallInvalid = computed(() =>
  currentManager.value === null
    ? []
    : invalidBatchPackages(currentManager.value, batchInstallNames.value)
)
const batchInstallTooMany = computed(() => batchInstallNames.value.length > PACKAGE_BATCH_MAX)
const canConfirmBatchInstall = computed(
  () =>
    !writing.value &&
    !batchSubmitting.value &&
    !writeLocked.value &&
    currentManager.value !== null &&
    batchInstallNames.value.length > 0 &&
    !batchInstallTooMany.value &&
    batchInstallInvalid.value.length === 0
)

function openBatchInstall(): void {
  if (!authStore.isAdmin) return
  batchInstallInput.value = ''
  batchInstallError.value = ''
  batchInstallShow.value = true
}

async function onConfirmBatchInstall(): Promise<void> {
  const mgr = currentManager.value
  if (mgr === null || !canConfirmBatchInstall.value) return
  batchSubmitting.value = true
  batchInstallError.value = ''
  try {
    const res = await envPackageBatchInstall(props.envType, batchInstallNames.value, {
      manager: mgr,
      phpVersion: phpVersionParam.value
    })
    message.success(t('安装任务已创建'))
    batchInstallShow.value = false
    settled.value = null
    void store.loadPackageTaskDetail(res.taskId)
  } catch (e) {
    handleWriteError(e)
  } finally {
    batchSubmitting.value = false
  }
}

/** 升级所选（admin）：多选后操作条打开弹窗列出所选包名，确认后才发起 */
const batchUpgradeTargets = ref<string[] | null>(null)
const batchUpgradeShow = computed({
  get: () => batchUpgradeTargets.value !== null,
  set: (v: boolean) => {
    if (!v) batchUpgradeTargets.value = null
  }
})
const batchUpgrading = ref(false)

function requestBatchUpgrade(): void {
  if (!authStore.isAdmin || overBatchMax.value || writeLocked.value) return
  if (selectedNames.value.length === 0) return
  batchUpgradeTargets.value = [...selectedNames.value]
}

async function doBatchUpgrade(): Promise<void> {
  const names = batchUpgradeTargets.value
  const mgr = currentManager.value
  if (names === null || names.length === 0 || mgr === null) return
  batchUpgrading.value = true
  try {
    const res = await envPackageBatchUpgrade(
      props.envType,
      names,
      mgr,
      phpVersionParam.value
    )
    message.success(t('升级任务已创建'))
    batchUpgradeTargets.value = null
    checkedNames.value = []
    settled.value = null
    void store.loadPackageTaskDetail(res.taskId)
  } catch (e) {
    handleWriteError(e)
  } finally {
    batchUpgrading.value = false
  }
}

/** ---- v1.10 依赖树（按需查询，每次打开重查，不缓存不轮询） ---- */
const treeShow = ref(false)
const treeTargetName = ref('')
const treeData = ref<EnvPackageTreeData | null>(null)
const treeLoading = ref(false)
const treeError = ref<string | null>(null)

function toTreeOption(node: EnvPackageTreeNode, path: string): TreeOption {
  const kids = node.dependencies ?? []
  const opt: TreeOption = { key: path, label: treeNodeLabel(node) }
  if (kids.length > 0) {
    opt.children = kids.map((child, idx) => toTreeOption(child, `${path}-${idx}`))
  }
  return opt
}

const treeOptions = computed<TreeOption[]>(() =>
  treeData.value === null ? [] : [toTreeOption(treeData.value.root, '0')]
)

function openTree(row: EnvPackageEntry): void {
  treeTargetName.value = row.name
  treeShow.value = true
  void loadTree(row.name)
}

async function loadTree(name: string): Promise<void> {
  const mgr = currentManager.value
  if (mgr === null) return
  treeLoading.value = true
  treeError.value = null
  treeData.value = null
  try {
    treeData.value = await envPackageTree(props.envType, name, mgr, phpVersionParam.value)
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('ENV_017')) treeError.value = reasonOf(e.data, t('依赖树查询失败'))
      else if (e.is('ENV_012')) treeError.value = t('包未安装')
      else if (e.is('ENV_016')) treeError.value = peclUnavailableText(reasonOf(e.data, null))
      else treeError.value = reasonOf(e.data, e.message)
    } else {
      treeError.value = t('依赖树查询失败')
    }
  } finally {
    treeLoading.value = false
  }
}

async function loadList(): Promise<void> {
  listLoading.value = true
  listError.value = null
  managerUnavailable.value = null
  try {
    const data = await envPackageList(
      props.envType,
      currentManager.value ?? undefined,
      phpVersionParam.value
    )
    listData.value = data
    currentManager.value = data.manager
    // 勾选集只保留仍在清单里的包（刷新后已不在的包不参与批量卸载）
    const names = new Set(data.packages.map((p) => p.name))
    checkedNames.value = checkedNames.value.filter((n) => names.has(String(n)))
  } catch (e) {
    listData.value = null
    checkedNames.value = []
    if (e instanceof ApiError && e.is('ENV_016')) {
      managerUnavailable.value = peclUnavailableText(reasonOf(e.data, null))
    } else if (e instanceof ApiError && (e.is('ENV_009') || e.is('ENV_001'))) {
      managerUnavailable.value = reasonOf(e.data, t('包管理器不可用'))
    } else if (e instanceof ApiError && e.is('ENV_004')) {
      envGone.value = true
    } else {
      listError.value = e instanceof ApiError ? reasonOf(e.data, e.message) : t('包清单查询失败')
    }
  } finally {
    listLoading.value = false
  }
}

/** 该环境+当前管理器在途的包任务（页签内横幅接管其轮询与终态提示） */
async function resumeInFlight(): Promise<void> {
  const mgr = currentManager.value
  if (mgr === null) return
  try {
    const data = await envPackageTaskList({ envType: props.envType, manager: mgr, pageSize: 20 })
    const inflight = data.items.find((t) => isTaskInFlight(t.status))
    if (inflight !== undefined) await store.loadPackageTaskDetail(inflight.id)
  } catch {
    // 查不到在途任务不阻断清单：按无在途呈现（服务端 ENV_011 / ENV_003 兜底）
  }
}

/** 进入页签：拉清单 → 接管该环境+当前管理器的在途包任务 */
async function enter(): Promise<void> {
  clearCheckResult() // 刷新清单清空更新检测结果（需重新点击「检查更新」）
  await loadList()
  if (listData.value === null) return
  await resumeInFlight()
}

/** 切换管理器二级页签：重拉清单；勾选集与结果提示不跨管理器 */
async function switchManager(m: string): Promise<void> {
  const next = m as PackageManager
  if (next === currentManager.value) return
  if (next === 'pecl' && !peclSupported.value) return // 非 Debian/Ubuntu 不可选
  currentManager.value = next
  checkedNames.value = []
  settled.value = null
  clearCheckResult()
  await enter()
}

const managerTab = computed({
  get: () => currentManager.value ?? '',
  set: (m: string) => {
    void switchManager(m)
  }
})

// 环境装上/卸掉（页面重拉 profile 后 installed 变化）：清掉旧清单，装上即拉取
watch(
  () => props.installed,
  (now, old) => {
    if (now === old) return
    envGone.value = false
    listData.value = null
    checkedNames.value = []
    settled.value = null
    clearCheckResult()
    if (now !== false) void enter()
  }
)

// v1.11 多版本切换器切换版本：清掉旧清单与结果态，按新版本重拉
watch(
  () => props.phpVersion,
  (now, old) => {
    if (now === old) return
    listData.value = null
    checkedNames.value = []
    settled.value = null
    clearCheckResult()
    if (props.installed !== false) void enter()
  }
)

/** ---- 在途任务与终态结果 ---- */

const inFlightTask = computed<EnvPackageTaskDetail | null>(() => {
  const t = store.currentPackageTask
  if (t === null || t.envType !== props.envType || t.manager !== currentManager.value) return null
  return isTaskInFlight(t.status) ? t : null
})
/** 环境任务在途时包操作同样被服务端拒绝（ENV_003），前端一并禁用写入口 */
const envTaskInFlight = computed(() =>
  store.items.some((i) => i.envType === props.envType && i.runningTaskId !== null)
)
const writeLocked = computed(() => inFlightTask.value !== null || envTaskInFlight.value)
const showOutput = ref(false)
/** 最近一个到达终态的包任务（页签内结果态：PHP 生效提示 / 失败原因；新任务发起时清除） */
const settled = ref<EnvPackageTaskDetail | null>(null)

/** store 轮询到的终态跃迁回调（仅本环境+当前管理器的任务）：重拉清单 + 结果提示 */
function onTaskSettled(task: EnvPackageTaskDetail): void {
  if (task.envType !== props.envType || task.manager !== currentManager.value) return
  settled.value = task
  showOutput.value = false
  clearCheckResult() // 包任务终态后清空旧检查结果（需重新点击）
  void loadList()
  if (task.status !== 'succeeded') return
  if (isProxyInstallTask(task)) {
    // 代装完成：全局命令目录默认不在终端 PATH 上，如实告知（面板不改 shell 配置）
    const dir = globalCommandDirOf(task.outputTail)
    message.success(proxyInstallDoneText(task.packageNames[0] === 'bun' ? 'bun' : 'pnpm', dir), {
      duration: 10000
    })
    return
  }
  if (props.envType !== 'php_fpm') message.success(packageTaskDoneText(task))
}

onMounted(() => {
  store.packageTaskSettledHook = onTaskSettled
  if (props.installed !== false) void enter()
})

onUnmounted(() => {
  if (store.packageTaskSettledHook === onTaskSettled) store.packageTaskSettledHook = null
})

/** ---- 包清单表 ---- */

/** php_fpm 且 php -m 已加载扩展非空（空清单解释性空态的前置；PECL 通道不套用该空态） */
const phpLoadedHint = computed(() => {
  if (listData.value === null) return false
  return props.envType === 'php_fpm' && (listData.value.loadedExtensions?.length ?? 0) > 0
})

const emptyText = computed(() => {
  if (listData.value === null) return ''
  if (packages.value.length === 0) {
    // v1.10：PHP 的空清单专门解释——「已加载扩展」是 php -m 的内置组件（不能单独
    // 卸载），清单是可管理的扩展包，一台没装过扩展包的机器这里就是空的
    if (phpLoadedHint.value && currentManager.value !== 'pecl') {
      return t(
        '还没有安装任何 PHP 扩展包。上面的「已加载扩展」是 PHP 自带组件，不能单独卸载；要装新扩展点「安装包」，填 php-redis 这类扩展包名'
      )
    }
    return listData.value.note ?? t('没有已安装的包')
  }
  return t('没有匹配的包')
})

const columns = computed<DataTableColumns<EnvPackageEntry>>(() => {
  const cols: DataTableColumns<EnvPackageEntry> = [
    { title: t('包名'), key: 'name', render: (row) => h('span', { style: MONO }, row.name) },
    {
      title: t('版本'),
      key: 'version',
      render: (row) => h('span', { style: MONO }, row.version === '' ? '—' : row.version)
    }
  ]
  // v1.10：检查更新后紧接「版本」列显示逐包标注（可升级到 X / 无法判断 / 已是最新留空）
  if (checkResult.value !== null) {
    cols.push({
      title: t('最新版本 / 可升级'),
      key: 'upgradeCheck',
      width: 170,
      render: (row) => {
        const item = checkByPackage.value.get(row.name)
        const label = upgradeAvailabilityLabel(item)
        if (label === '') return null
        if (item?.upgradeAvailable === null) {
          const text = h('span', { class: 'muted' }, label)
          const note = item.note ?? ''
          return note === '' ? text : h(NTooltip, null, { trigger: () => text, default: () => note })
        }
        return h(
          NTag,
          { type: 'warning', size: 'small', bordered: false },
          { default: () => label }
        )
      }
    })
  }
  // v1.10：依赖树两角色可看（只读入口）——单独列，不占 admin 专属操作列
  cols.push({
    title: t('依赖树'),
    key: 'tree',
    width: 90,
    render: (row) =>
      h(
        NButton,
        { size: 'small', text: true, type: 'primary', onClick: () => openTree(row) },
        { default: () => t('依赖树') }
      )
  })
  // readonly 无操作列、无勾选列（ADR-018 负空间）
  if (authStore.isAdmin) {
    cols.unshift({ type: 'selection' })
    cols.push({
      title: t('操作'),
      key: 'actions',
      width: 230,
      render: (row) =>
        h('div', { style: ROW_ACTIONS }, [
          // 触发按钮只开气泡，确认才执行；在途期间写入口全部禁用（服务端兜底）
          h(
            NPopconfirm,
            { onPositiveClick: () => void doUpgrade(row) },
            {
              trigger: () =>
                h(NButton, { size: 'tiny', disabled: writeLocked.value }, { default: () => t('升级') }),
              default: () => t('将把 {name} 升级到最新版本。', { name: row.name })
            }
          ),
          h(
            NButton,
            { size: 'tiny', disabled: writeLocked.value, onClick: () => openInstall({ kind: 'switch', name: row.name }) },
            { default: () => t('其他版本') }
          ),
          // 命中面板依赖包（服务端下发 warning）→ 卸载改走弹窗加重警示
          row.warning !== null
            ? h(
                NButton,
                {
                  size: 'tiny',
                  type: 'error',
                  ghost: true,
                  disabled: writeLocked.value,
                  onClick: () => openUninstall([row.name])
                },
                { default: () => t('卸载') }
              )
            : h(
                NPopconfirm,
                { onPositiveClick: () => void doUninstall([row.name]) },
                {
                  trigger: () =>
                    h(
                      NButton,
                      { size: 'tiny', type: 'error', ghost: true, disabled: writeLocked.value },
                      { default: () => t('卸载') }
                    ),
                  default: () => t('将卸载 {name}。', { name: row.name })
                }
              )
        ])
    })
  }
  return cols
})

/** ---- 安装弹窗（安装包 / 切换版本 / 代装 bun·pnpm 三种入口共用） ---- */

type InstallMode =
  | { kind: 'install' }
  | { kind: 'proxy'; name: 'bun' | 'pnpm' }
  | { kind: 'switch'; name: string }

const installShow = ref(false)
const installMode = ref<InstallMode>({ kind: 'install' })
const installName = ref('')
const installVersion = ref<string | null>(null)
/** 点「查看可用版本」后才展开版本选择区（联网查询只在用户主动打开时发起） */
const versionsArea = ref(false)
const versionsData = ref<EnvPackageVersionsData | null>(null)
const versionsLoading = ref(false)
/** 可用版本查询失败原因（ENV_013）→ 弹窗内警示 + 重试 */
const versionsError = ref<string | null>(null)
/** 服务端 AUTH_012 的字段级提示（输入框 / 版本下拉下方） */
const nameFieldError = ref('')
const versionFieldError = ref('')
const writing = ref(false)

/** 表单校验与查询用的管理器：代装走 npm（管理器本体是 npm 全局包） */
const formManager = computed<PackageManager | null>(() =>
  installMode.value.kind === 'proxy' ? 'npm' : currentManager.value
)
const nameLocked = computed(() => installMode.value.kind !== 'install')
const nameValid = computed(() => {
  const base = formManager.value !== null && validPackageName(formManager.value, installName.value)
  if (!base) return false
  if (formManager.value === 'distro' && distroVersionPrefix.value !== '') {
    return installName.value.trim().startsWith(distroVersionPrefix.value)
  }
  return true
})
const currentVersion = computed(() => versionsData.value?.current ?? null)
const selectedVersion = computed(
  () => versionsData.value?.versions.find((v) => v.version === installVersion.value) ?? null
)
const canConfirm = computed(() => {
  if (writing.value || writeLocked.value || formManager.value === null) return false
  if (!nameLocked.value && !nameValid.value) return false
  // 切换版本：必须选一个非当前版本
  if (installMode.value.kind === 'switch' && (installVersion.value === null || installVersion.value === currentVersion.value)) {
    return false
  }
  return true
})
const installTitle = computed(() => {
  const mode = installMode.value
  if (mode.kind === 'proxy') return t('安装 {name}', { name: mode.name })
  if (mode.kind === 'switch') return t('切换版本')
  return t('安装包')
})
const confirmText = computed(() =>
  installVersion.value === null ? t('确认安装') : t('确认安装 {version}', { version: installVersion.value })
)
/** PEP 668 注记：仅 python 且清单响应 externallyManaged=true（如实呈现，null/false 不显示） */
const showPep668 = computed(
  () => formManager.value === 'pip' && listData.value?.externallyManaged === true
)
/** 版本下拉项（v1.10：稳定版在前、测试版在后，各成一组；组内新→旧；
 *  「最新/ newer」等标注用服务端 relation，relation=null 只显示版本号） */
const versionOptions = computed(() => {
  const vs = versionsData.value?.versions ?? []
  const mk = (v: EnvPackageVersionItem) => ({ value: v.version, label: versionOptionLabel(v) })
  const stable = vs.filter((v) => !v.prerelease).map(mk)
  const pre = vs.filter((v) => v.prerelease).map(mk)
  const opts: Array<Record<string, unknown>> = []
  if (stable.length > 0) opts.push({ type: 'group', label: t('稳定版'), key: 'stable', children: stable })
  if (pre.length > 0) opts.push({ type: 'group', label: t('测试版（预发布）'), key: 'prerelease', children: pre })
  return opts
})

function versionOptionLabel(v: EnvPackageVersionItem): string {
  const tag = versionRelationLabel(v.relation)
  return tag === '' ? v.version : t('{version}（{tag}）', { version: v.version, tag })
}

function resetVersionState(): void {
  installVersion.value = null
  versionsData.value = null
  versionsError.value = null
  versionsArea.value = false
}

/** 打开安装弹窗。切换版本入口打开即查可用版本——这个入口的意图就是选版本 */
function openInstall(mode: InstallMode): void {
  if (!authStore.isAdmin) return
  installMode.value = mode
  installName.value = mode.kind === 'install' ? '' : mode.name
  resetVersionState()
  nameFieldError.value = ''
  versionFieldError.value = ''
  installShow.value = true
  if (mode.kind === 'switch') void loadVersions()
}

// 改包名后此前的版本查询结果作废（重新点「查看可用版本」再查，不预取）
watch(installName, () => {
  if (nameLocked.value) return
  resetVersionState()
  nameFieldError.value = ''
})

async function loadVersions(): Promise<void> {
  const mgr = formManager.value
  if (mgr === null || !nameValid.value) return
  versionsArea.value = true
  versionsLoading.value = true
  versionsError.value = null
  versionFieldError.value = ''
  try {
    const data = await envPackageVersions(
      props.envType,
      installName.value.trim(),
      mgr,
      phpVersionParam.value
    )
    versionsData.value = data
    if (installVersion.value !== null && !data.versions.some((v) => v.version === installVersion.value)) {
      installVersion.value = null
    }
  } catch (e) {
    versionsData.value = null
    installVersion.value = null
    versionsError.value = e instanceof ApiError ? reasonOf(e.data, t('请稍后重试')) : t('请稍后重试')
  } finally {
    versionsLoading.value = false
  }
}

async function onConfirmInstall(): Promise<void> {
  const mgr = formManager.value
  if (mgr === null || !canConfirm.value) return
  writing.value = true
  nameFieldError.value = ''
  versionFieldError.value = ''
  try {
    const res = await envPackageInstall(props.envType, installName.value.trim(), {
      manager: mgr,
      version: installVersion.value ?? undefined,
      phpVersion: phpVersionParam.value
    })
    message.success(res.action === 'upgrade' ? t('切换版本任务已创建') : t('安装任务已创建'))
    installShow.value = false
    settled.value = null
    void store.loadPackageTaskDetail(res.taskId)
  } catch (e) {
    handleWriteError(e)
  } finally {
    writing.value = false
  }
}

/** ---- 升级 / 卸载 ---- */

async function doUpgrade(row: EnvPackageEntry): Promise<void> {
  const mgr = currentManager.value
  if (mgr === null || writeLocked.value) return
  try {
    const res = await envPackageUpgrade(props.envType, row.name, mgr, phpVersionParam.value)
    message.success(t('升级任务已创建'))
    settled.value = null
    void store.loadPackageTaskDetail(res.taskId)
  } catch (e) {
    handleWriteError(e)
  }
}

/** 卸载确认弹窗的目标包（非 null = 弹窗打开）：命中面板依赖的单包与批量卸载都走弹窗 */
const uninstallTargets = ref<string[] | null>(null)
const uninstallShow = computed({
  get: () => uninstallTargets.value !== null,
  set: (v: boolean) => {
    if (!v) uninstallTargets.value = null
  }
})
/** 命中面板依赖包的加重警示（文案取清单响应 packages[].warning，逐包列出） */
const uninstallWarnings = computed(() =>
  (uninstallTargets.value ?? [])
    .map((n) => ({ name: n, warning: byName.value.get(n)?.warning ?? null }))
    .filter((w) => w.warning !== null)
)

function openUninstall(names: string[]): void {
  if (!authStore.isAdmin || names.length === 0) return
  uninstallTargets.value = names
}

/** 「卸载所选」触发按钮只开弹窗；超过单次上限时入口禁用 */
function requestBatchUninstall(): void {
  if (overBatchMax.value || writeLocked.value) return
  openUninstall(selectedNames.value)
}

async function doUninstall(names: string[]): Promise<void> {
  const mgr = currentManager.value
  if (mgr === null || names.length === 0) return
  writing.value = true
  try {
    const res = await envPackageUninstall(props.envType, names, mgr, phpVersionParam.value)
    message.success(t('卸载任务已创建'))
    uninstallTargets.value = null
    checkedNames.value = []
    settled.value = null
    void store.loadPackageTaskDetail(res.taskId)
  } catch (e) {
    handleWriteError(e)
  } finally {
    writing.value = false
  }
}

/** ---- 错误分流（ENV_003 taskScope / ENV_004 / ENV_009 / ENV_011 / ENV_012 / AUTH_012） ---- */

function handleWriteError(e: unknown): void {
  if (!(e instanceof ApiError)) return
  if (e.is('ENV_011')) {
    message.error(t('该包管理器已有任务进行中'))
    const taskId = taskIdOf(e.data)
    if (taskId !== null) emit('view-task', taskId, 'package')
    return
  }
  if (e.is('ENV_003')) {
    const scope = (e.data as Record<string, unknown> | null)?.taskScope
    const kind = scope === 'package' ? 'package' : 'env'
    message.error(
      kind === 'package' ? t('该环境已有包操作任务进行中') : t('该环境已有环境任务进行中')
    )
    const taskId = taskIdOf(e.data)
    if (taskId !== null) emit('view-task', taskId, kind)
    return
  }
  if (e.is('ENV_009') || e.is('ENV_001')) {
    message.error(t('包管理器不可用：{reason}', { reason: reasonOf(e.data, t('未检出命令')) }))
    void loadList()
    return
  }
  if (e.is('ENV_004')) {
    message.error(t('环境未安装'))
    envGone.value = true
    return
  }
  if (e.is('ENV_012')) {
    const name = (e.data as Record<string, unknown> | null)?.packageName
    message.error(typeof name === 'string' ? t('包未安装：{name}', { name }) : t('包未安装'))
    void loadList()
    return
  }
  if (e.is('ENV_016')) {
    message.error(peclUnavailableText(reasonOf(e.data, null)))
    return
  }
  if (e.is('AUTH_012')) {
    // 字段级提示落在弹窗对应控件下方（拦截器已统一提示过，不再重复弹）
    if (isFieldErrorList(e.data)) {
      for (const f of e.data) {
        if (f.field === 'packageName') nameFieldError.value = f.message
        if (f.field === 'version') versionFieldError.value = f.message
        if (f.field === 'packageNames') batchInstallError.value = f.message
        if (f.field === 'manager') managerUnavailable.value = f.message
      }
    }
    return
  }
  message.error(e.message)
}
</script>

<template>
  <div class="pkg">
    <!-- 未安装：页签保留，内容区提示先安装（入口不渲染，同「服务」页签口径） -->
    <n-alert v-if="showNotInstalled" type="info" :closable="false">
      {{ t('安装后可在这里管理包与扩展。') }}
    </n-alert>

    <!-- 包管理器不可用：页签内警示条 + 原因；写入口禁用 -->
    <n-alert v-else-if="managerUnavailable !== null" type="warning" class="pkg-alert" :title="t('包管理器不可用')">
      {{ managerUnavailable }}
      <div class="alert-actions">
        <n-button size="small" :loading="listLoading" @click="enter">{{ t('重试') }}</n-button>
      </div>
    </n-alert>

    <!-- 清单加载失败 -->
    <n-result v-else-if="listError !== null" status="error" :title="t('包清单加载失败')" :description="listError">
      <template #footer>
        <n-button type="primary" :loading="listLoading" @click="enter">{{ t('重试') }}</n-button>
      </template>
    </n-result>

    <n-spin v-else-if="listData === null" size="small" class="pkg-loading" />

    <template v-else>
      <!-- 管理器：php_fpm 为双通道页签（系统包管理器 / PECL 扩展，v1.10）；node 检出 ≥2 个时为
           二级页签（分段型——应用内页内二级切换的既有形态，深色主题下选中项为实底、不会看反）；
           其余为静态标签（无选择器） -->
      <template v-if="envType === 'php_fpm'">
        <n-tabs v-model:value="phpChannelTab" type="segment" size="small" class="mgr-tabs">
          <n-tab name="distro">{{ managerLabel('distro', store.channel.family) }}</n-tab>
          <n-tab name="pecl" :disabled="!peclSupported">{{ t('PECL 扩展') }}</n-tab>
        </n-tabs>
        <div v-if="!peclSupported" class="hint">{{ t('该系统暂不支持 PECL 扩展通道（二期）') }}</div>
      </template>
      <n-tabs v-else-if="managerTabs.length >= 2" v-model:value="managerTab" type="segment" size="small" class="mgr-tabs">
        <n-tab v-for="m in managerTabs" :key="m.manager" :name="m.manager">{{ m.manager }}</n-tab>
      </n-tabs>
      <div v-else-if="currentManager !== null" class="mgr-static">
        {{ managerLabel(currentManager, store.channel.family) }}
      </div>

      <!-- 未检出的管理器：灰字说明 + admin 专属「安装」（面板经 npm 代装；npm 自身缺席时
           没有安装通道，只留说明——canProxyInstall） -->
      <div v-if="missingManagerItems.length > 0" class="mgr-missing">
        <span v-for="m in missingManagerItems" :key="m.manager" class="mgr-missing-item">
          <span>{{ missingManagerNote(m.manager, npmAvailable) }}</span>
          <n-button
            v-if="authStore.isAdmin && canProxyInstall(m.manager, npmAvailable)"
            size="tiny"
            :disabled="writeLocked"
            @click="openInstall({ kind: 'proxy', name: m.manager === 'pnpm' ? 'pnpm' : 'bun' })"
          >
            {{ t('安装') }}
          </n-button>
        </span>
      </div>

      <!-- 工具栏 -->
      <div class="toolbar">
        <n-button
          v-if="authStore.isAdmin"
          type="primary"
          size="small"
          :disabled="writeLocked"
          @click="openInstall({ kind: 'install' })"
        >
          {{ t('安装包') }}
        </n-button>
        <n-button
          v-if="authStore.isAdmin"
          size="small"
          :disabled="writeLocked"
          @click="openBatchInstall"
        >
          {{ t('批量安装') }}
        </n-button>
        <n-button size="small" :loading="checking" @click="runUpgradeCheck">
          {{ t('检查更新') }}
        </n-button>
        <n-button
          v-if="authStore.isAdmin"
          size="small"
          :loading="exporting"
          @click="doExport"
        >
          {{ t('导出清单') }}
        </n-button>
        <!-- 刷新=清单+接管在途任务（轮询因请求失败自停后，手动刷新兜底恢复） -->
        <n-button size="small" :loading="listLoading" @click="enter">{{ t('刷新') }}</n-button>
        <n-input v-model:value="filterText" size="small" clearable :placeholder="t('筛选包名')" class="filter" />
        <span v-if="listData !== null" class="queried">{{ t('查询于 {time}', { time: formatTime(listData.generatedAt) }) }}</span>
        <n-button text type="primary" size="small" @click="emit('open-history')">{{ t('包任务历史') }}</n-button>
      </div>

      <!-- 检查更新结果说明（仅用户主动点击后呈现；不缓存，切换/刷新后清空） -->
      <div v-if="checkResult !== null" class="hint check-note">{{ checkNoteText }}</div>
      <div v-if="checkResult !== null && checkResult.note !== null" class="hint">{{ checkResult.note }}</div>
      <n-alert v-if="checkError !== null" type="warning" :closable="false" :title="t('检查更新失败')" class="pkg-alert">
        <div class="alert-line">
          <span>{{ checkError }}</span>
          <n-button text type="primary" size="small" @click="runUpgradeCheck">{{ t('重试') }}</n-button>
        </div>
      </n-alert>

      <!-- 在途任务横幅：接管轮询，终态即转结果提示 -->
      <n-alert v-if="inFlightTask !== null" type="info" :closable="false" class="pkg-alert">
        <div class="alert-line">
          <span>{{ inFlightBannerText(inFlightTask.action, inFlightTask.packageNames, inFlightTask.version) }}</span>
          <n-button text type="primary" size="small" @click="showOutput = !showOutput">
            {{ showOutput ? t('收起输出') : t('查看输出') }}
          </n-button>
        </div>
        <pre v-if="showOutput" class="output">{{ inFlightTask.outputTail || t('（暂无输出）') }}</pre>
      </n-alert>

      <!-- 结果态：失败原因 / PHP 扩展生效提示（不自动重启）常驻；其余成功只弹提示条 -->
      <n-alert
        v-if="settled !== null && (settled.status !== 'succeeded' || envType === 'php_fpm')"
        :type="settled.status === 'succeeded' ? 'success' : 'error'"
        class="pkg-alert"
        closable
        @close="settled = null"
      >
        <template #header>
          <span class="alert-title">
            {{ settled.status === 'succeeded' ? packageTaskDoneText(settled) : packageTaskFailedText(settled) }}
          </span>
        </template>
        <div v-if="settled.status !== 'succeeded'" class="alert-reason">{{ settled.error || t('服务端未返回原因') }}</div>
        <template v-else-if="envType === 'php_fpm'">
          <div>{{ phpExtEffectText(serviceRunning) }}</div>
          <div v-if="serviceRunning === true && authStore.isAdmin" class="alert-actions">
            <n-popconfirm @positive-click="emit('restart-service')">
              <template #trigger>
                <n-button size="small" type="primary" :loading="restarting">{{ t('重启服务') }}</n-button>
              </template>
              {{ t('确认重启 PHP-FPM？服务将短暂中断。') }}
            </n-popconfirm>
          </div>
        </template>
      </n-alert>

      <!-- php -m 参考区（仅 php_fpm；php CLI 缺席时 null 不渲染、不报错） -->
      <n-collapse v-if="envType === 'php_fpm' && listData?.loadedExtensions != null" class="ext-ref">
        <n-collapse-item :title="t('已加载扩展（php -m）')" name="ext">
          <div class="ext-chips">
            <span v-for="x in listData.loadedExtensions ?? []" :key="x" class="chip mono">{{ x }}</span>
          </div>
          <div class="hint">{{ t('已加载扩展含内置组件，内置扩展不能单独卸载；安装扩展请填扩展包名（如 php-redis）') }}</div>
        </n-collapse-item>
      </n-collapse>

      <div v-if="listData !== null && packages.length > 0 && listData.note !== null" class="hint pkg-note">
        {{ listData.note }}
      </div>

      <!-- 包清单：接口原序；筛选为前端本地过滤 -->
      <n-data-table
        v-model:checked-row-keys="checkedNames"
        :columns="columns"
        :data="rows"
        :loading="listLoading"
        :row-key="(r: EnvPackageEntry) => r.name"
        size="small"
      >
        <template #empty>
          <n-empty :description="emptyText" size="small" />
        </template>
      </n-data-table>

      <!-- 批量操作条（admin，勾选 ≥1 时浮现） -->
      <div v-if="authStore.isAdmin && selectedNames.length > 0" class="batch">
        <n-button
          size="small"
          type="primary"
          :disabled="overBatchMax || writeLocked"
          @click="requestBatchUpgrade"
        >
          {{ t('升级所选（{n}）', { n: selectedNames.length }) }}
        </n-button>
        <n-button
          size="small"
          type="error"
          ghost
          :disabled="overBatchMax || writeLocked"
          @click="requestBatchUninstall"
        >
          {{ t('卸载所选（{n}）', { n: selectedNames.length }) }}
        </n-button>
        <span v-if="overBatchMax" class="hint">{{ t('一次最多卸载 {max} 个包，请减少勾选', { max: PKG_BATCH_UNINSTALL_MAX }) }}</span>
      </div>
    </template>

    <!-- 安装弹窗：安装包 / 切换版本 / 安装 bun·pnpm -->
    <n-modal
      v-model:show="installShow"
      preset="card"
      :title="installTitle"
      style="width: 520px"
      :mask-closable="false"
    >
      <div class="form-note">{{ formManager !== null ? installNoteText(formManager) : '' }}</div>
      <n-alert v-if="showPep668" type="info" :closable="false" class="form-note">
        {{ t('该系统的 Python 受发行版保护，面板将以系统级方式安装（--break-system-packages）') }}
      </n-alert>
      <div class="field">
        <div class="field-label">{{ t('包名') }}</div>
        <n-input
          v-model:value="installName"
          :disabled="nameLocked"
          :placeholder="namePlaceholder"
          :status="nameFieldError !== '' || (installName.trim() !== '' && !nameValid) ? 'error' : undefined"
        />
        <div v-if="nameFieldError !== ''" class="field-error">{{ nameFieldError }}</div>
        <div v-else-if="!nameLocked && installName.trim() !== '' && !nameValid && formManager !== null" class="field-error">
          {{ packageNameRuleText(formManager) }}{{ distroPrefixRule }}
        </div>
      </div>
      <div class="field">
        <div class="field-label">{{ t('版本') }}<span v-if="installMode.kind !== 'switch'" class="field-optional">{{ t('（可选）') }}</span></div>
        <template v-if="!versionsArea">
          <n-button size="small" :disabled="!nameLocked && !nameValid" @click="loadVersions">{{ t('查看可用版本') }}</n-button>
          <div class="hint">{{ installMode.kind === 'switch' ? '' : t('不选则安装最新版') }}</div>
        </template>
        <n-spin v-else-if="versionsLoading" size="small" class="form-spin" />
        <n-alert v-else-if="versionsError !== null" type="warning" :closable="false" :title="t('查不到可用版本')">
          <div class="alert-line">
            <span>{{ versionsError }}</span>
            <n-button text type="primary" size="small" @click="loadVersions">{{ t('重试') }}</n-button>
          </div>
        </n-alert>
        <template v-else-if="versionsData !== null">
          <n-select
            v-model:value="installVersion"
            :options="versionOptions"
            :placeholder="t('选择版本')"
            :status="versionFieldError !== '' ? 'error' : undefined"
          />
          <div v-if="versionsData.note !== null" class="hint">{{ versionsData.note }}</div>
          <div v-if="selectedVersion?.relation === 'older'" class="field-warn">{{ t('注意：这一版比当前版本旧') }}</div>
          <n-button text size="tiny" class="requeried" @click="loadVersions">{{ t('重新查询') }}</n-button>
        </template>
        <div v-if="versionFieldError !== ''" class="field-error">{{ versionFieldError }}</div>
      </div>
      <template #footer>
        <n-space justify="end">
          <n-button @click="installShow = false">{{ t('取消') }}</n-button>
          <n-button type="primary" :loading="writing" :disabled="!canConfirm" @click="onConfirmInstall">
            {{ confirmText }}
          </n-button>
        </n-space>
      </template>
    </n-modal>

    <!-- 卸载确认（命中面板依赖的单包 / 批量）：加重警示不硬阻断 -->
    <n-modal
      v-model:show="uninstallShow"
      preset="card"
      :title="t('卸载包')"
      style="width: 520px"
      :mask-closable="false"
    >
      <div class="uninstall-names">
        <n-tag v-for="n in uninstallTargets ?? []" :key="n" size="small" :bordered="false" class="mono">
          {{ n }}
        </n-tag>
      </div>
      <n-alert
        v-for="w in uninstallWarnings"
        :key="w.name"
        type="warning"
        :closable="false"
        class="uninstall-warn"
      >
        <div class="uninstall-warn-name">{{ w.name }}</div>
        <div>{{ w.warning }}</div>
      </n-alert>
      <div v-if="(uninstallTargets ?? []).length > 1" class="hint">
        {{ t('逐个卸载；中途失败会停下，已卸载的包不会恢复。') }}
      </div>
      <template #footer>
        <n-space justify="end">
          <n-button @click="uninstallShow = false">{{ t('取消') }}</n-button>
          <n-button
            type="error"
            :loading="writing"
            @click="uninstallTargets !== null && doUninstall(uninstallTargets)"
          >
            {{ (uninstallTargets ?? []).length > 1 ? t('确认卸载（{n}）', { n: (uninstallTargets ?? []).length }) : t('确认卸载') }}
          </n-button>
        </n-space>
      </template>
    </n-modal>

    <!-- 批量安装弹窗（v1.10；≤20，不指定版本；前端即时白名单校验） -->
    <n-modal
      v-model:show="batchInstallShow"
      preset="card"
      :title="t('批量安装')"
      style="width: 520px"
      :mask-closable="false"
    >
      <div class="form-note">{{ t('每行一个包名，也可用逗号分隔，最多 {max} 个；不指定版本，按顺序逐个安装。', { max: PACKAGE_BATCH_MAX }) }}</div>
      <n-input
        v-model:value="batchInstallInput"
        type="textarea"
        :rows="5"
        :placeholder="t('例如：requests、flask')"
      />
      <div v-if="batchInstallNames.length > 0" class="hint batch-count">{{ t('已填写 {n} 个包', { n: batchInstallNames.length }) }}</div>
      <div v-if="batchInstallTooMany" class="field-error">{{ t('一次最多安装 {max} 个包', { max: PACKAGE_BATCH_MAX }) }}</div>
      <div v-else-if="batchInstallInvalid.length > 0" class="field-error">
        {{ t('包名不合法：{names}', { names: batchInstallInvalid.join(t('、')) }) }}
      </div>
      <div v-if="batchInstallError !== ''" class="field-error">{{ batchInstallError }}</div>
      <n-alert type="info" :closable="false" class="batch-tip">
        {{ t('将按顺序逐个安装，任一失败时其余已成功的不会撤销。') }}
      </n-alert>
      <template #footer>
        <n-space justify="end">
          <n-button @click="batchInstallShow = false">{{ t('取消') }}</n-button>
          <n-button
            type="primary"
            :loading="batchSubmitting"
            :disabled="!canConfirmBatchInstall"
            @click="onConfirmBatchInstall"
          >
            {{ t('确认安装') }}
          </n-button>
        </n-space>
      </template>
    </n-modal>

    <!-- 升级所选弹窗（v1.10；列出所选包名，确认后按顺序逐个升级） -->
    <n-modal
      v-model:show="batchUpgradeShow"
      preset="card"
      :title="t('升级所选')"
      style="width: 520px"
      :mask-closable="false"
    >
      <div class="uninstall-names">
        <n-tag v-for="n in batchUpgradeTargets ?? []" :key="n" size="small" :bordered="false" class="mono">
          {{ n }}
        </n-tag>
      </div>
      <n-alert type="info" :closable="false">
        {{ t('将按顺序逐个升级所选包到最新版本，任一失败时其余已成功的不会撤销。') }}
      </n-alert>
      <template #footer>
        <n-space justify="end">
          <n-button @click="batchUpgradeShow = false">{{ t('取消') }}</n-button>
          <n-button type="primary" :loading="batchUpgrading" @click="doBatchUpgrade">
            {{ t('确认升级（{n}）', { n: (batchUpgradeTargets ?? []).length }) }}
          </n-button>
        </n-space>
      </template>
    </n-modal>

    <!-- 依赖树弹窗（v1.10；只读，两角色可用；truncated/note 如实降级；ENV_017 重试） -->
    <n-modal
      v-model:show="treeShow"
      preset="card"
      :title="t('依赖树 · {name}', { name: treeTargetName })"
      style="width: 560px"
      :mask-closable="false"
    >
      <n-spin :show="treeLoading" size="small">
        <n-alert v-if="treeError !== null" type="error" :title="t('依赖树查询失败')">
          <div class="alert-line">
            <span>{{ treeError }}</span>
            <n-button text type="primary" size="small" @click="loadTree(treeTargetName)">{{ t('重试') }}</n-button>
          </div>
        </n-alert>
        <template v-else-if="treeData !== null">
          <n-alert v-if="treeData.truncated" type="info" :closable="false" class="batch-tip">
            {{ t('依赖树较大，已截断显示') }}
          </n-alert>
          <div v-if="treeData.note !== null" class="hint tree-note">{{ treeData.note }}</div>
          <NTree :data="treeOptions" default-expand-all block-line class="tree" />
        </template>
        <div v-else class="tree-placeholder" aria-hidden="true"></div>
      </n-spin>
      <template #footer>
        <n-space justify="end">
          <n-button @click="treeShow = false">{{ t('关闭') }}</n-button>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>

<style scoped>
.pkg {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.pkg-alert {
  border-radius: 10px;
}
.pkg-loading {
  display: block;
  padding: 24px 0;
}
.alert-line {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.alert-title {
  font-weight: 600;
}
.alert-reason {
  font-size: 12.5px;
  line-height: 1.5;
  white-space: pre-wrap;
  word-break: break-all;
}
.alert-actions {
  margin-top: 8px;
}
.output {
  margin: 8px 0 0;
  padding: 10px;
  border-radius: 6px;
  background: var(--dg-surface-2);
  font-family: var(--dg-font-mono);
  font-size: 12px;
  line-height: 1.55;
  max-height: 260px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-all;
}
.mgr-tabs {
  margin-bottom: -2px;
}
.mgr-static {
  font-size: 13px;
  font-weight: 600;
  color: var(--dg-text-1);
}
.mgr-missing {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
}
.mgr-missing-item {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 12.5px;
  color: var(--dg-text-3);
}
.toolbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}
.filter {
  width: 180px;
}
.queried {
  font-size: 12px;
  color: var(--dg-text-3);
  margin-left: auto;
}
.hint {
  font-size: 12px;
  line-height: 1.5;
  color: var(--dg-text-3);
}
.pkg-note {
  margin-top: -4px;
}
/* chip（控制室规格 §3）：中性=surface-2 底 + text-2 字，全圆 */
.chip {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 12px;
  background: var(--dg-surface-2);
  color: var(--dg-text-2);
}
.mono {
  font-family: var(--dg-font-mono);
}
.ext-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-bottom: 8px;
}
.batch {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}
.form-note {
  font-size: 12.5px;
  line-height: 1.55;
  margin-bottom: 12px;
}
.field {
  margin-top: 4px;
}
.field + .field {
  margin-top: 16px;
}
.field-label {
  font-size: 12.5px;
  margin-bottom: 6px;
  color: var(--dg-text-2);
}
.field-optional {
  color: var(--dg-text-3);
}
.field-error {
  margin-top: 6px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--dg-stop);
}
.field-warn {
  margin-top: 6px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--dg-warn);
}
.field .hint {
  margin-top: 6px;
}
.form-spin {
  display: block;
  padding: 6px 0;
}
.requeried {
  margin-top: 4px;
}
.uninstall-names {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-bottom: 12px;
}
.uninstall-warn {
  margin-bottom: 8px;
}
.uninstall-warn-name {
  font-weight: 600;
  margin-bottom: 2px;
}
.check-note {
  margin-top: -4px;
}
.batch-count {
  margin-top: 6px;
}
.batch-tip {
  margin-top: 10px;
}
.tree-note {
  margin-bottom: 8px;
}
.tree-placeholder {
  min-height: 120px;
}
</style>
