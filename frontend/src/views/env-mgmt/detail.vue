<script setup lang="ts">
/**
 * 环境设置页（PageSpec env-mgmt v1.7，路由 /env/:envType；admin+readonly 同路由
 * 按角色渲染子集——头部操作区/保存入口/升级与切换 admin 专属，ADR-018 负空间；
 * 「常用配置」输入框与开关对 readonly 一律 disabled）。
 * v0.7 用户裁决落实：①停止/重启/升级到最新/切换版本四类操作二次确认（触发按钮
 * 只开弹层，确认才发写请求）；②保存后的生效结果按 apply.outcome 分流（D-25）——
 * failed 不弹成功、页签顶部常驻警示条 +「重启服务」（二次确认）/「稍后处理」；
 * ③Docker daemon.json 保存前强确认（自动重启 Docker 会中断运行中容器，W-11）；
 * ④超过读取上限的文件不可查看/编辑/保存（D-26）；⑤「保存配置」只提交改动过的项。
 * v0.7.1（PageSpec v1.8 4.2.10）：第五页签「包与扩展」（仅 profile.packageSupported
 * 时渲染——Linux 上的 PHP-FPM / Python / Node）承载于 EnvPackagePane；任务 Drawer
 * 增「环境任务 / 包任务」类型切换，「已有任务进行中」按 ENV_003 的 taskScope 分流文案。
 * v1.9（PageSpec v1.9 4.2.11；api v1.11 D-33~D-36）：php_fpm 新增第六页签「PHP 版本」
 * （EnvPhpVersionsPane）；已装版本 ≥2 时「常用配置 / 配置文件 / 包与扩展」页签顶部与
 * 头部呈现版本切换器（phpVersion 寻址，「版本」「PHP 版本」两页签不受影响）。
 */
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useDialog, useMessage } from 'naive-ui'
import {
  envConfigFile,
  envInstall,
  envMajorUpgrade,
  envProfile,
  envSaveConfigFile,
  envSaveSettings,
  envServiceOp,
  envUninstall,
  envUninstallPurge,
  envVersions
} from '@/api/env'
import { ApiError } from '@/api/http'
import { useAuthStore } from '@/stores/auth'
import { useEnvStore } from '@/stores/env'
import { t } from '@/i18n'
import { ENV_TYPE } from '@/types/enums'
import type { EnvType } from '@/types/enums'
import type {
  EnvApplyResult,
  EnvItem,
  EnvProfileData,
  EnvServiceOp,
  EnvSettingView,
  EnvVersionItem,
  EnvVersionListData
} from '@/types/env'
import { ENV_CONFIG_FILE_MAX_BYTES, contentByteLength } from '@/types/env'
import {
  appliedToastText,
  applyFailedTitle,
  envSourceLabel,
  isRuntimeEnv,
  shortEnvVersion,
  skippedToastText,
  switchRelationNote
} from './envMeta'
import EnvLogo from './EnvLogo.vue'
import ConfigHistoryDrawer from './components/ConfigHistoryDrawer.vue'
import EnvPackagePane from './components/EnvPackagePane.vue'
import EnvPhpVersionsPane from './components/EnvPhpVersionsPane.vue'
import EnvTaskDrawer from './components/EnvTaskDrawer.vue'
import { envTaskColumns, envTypeOptions, statusOptions } from './taskColumns'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const dialog = useDialog()
const authStore = useAuthStore()
const store = useEnvStore()

const envType = computed<EnvType | null>(() => {
  const t = String(route.params.envType ?? '')
  return t in ENV_TYPE ? (t as EnvType) : null
})

const profile = ref<EnvProfileData | null>(null)
const loading = ref(false)
const loadError = ref(false)
const tab = ref<'service' | 'settings' | 'files' | 'versions' | 'packages' | 'php-versions'>('service')

const item = computed<EnvItem | null>(() => profile.value?.item ?? null)
const hasService = computed(() => profile.value?.hasService === true)

/** ---- v1.9 PHP 多版本切换器（php_fpm 且已装 ≥2 时渲染；缺省=默认版本） ---- */

const selectedPhpVersion = ref<string | null>(null)

/** 当前请求寻址的 phpVersion（仅 php_fpm 多版本〔已装 ≥2〕时显式传；缺省=服务端默认版本，单版本保持既有行为） */
function phpVersionParam(): string | undefined {
  if (envType.value !== 'php_fpm') return undefined
  if (installedPhpVersions.value.length < 2) return undefined
  return selectedPhpVersion.value !== null && selectedPhpVersion.value !== ''
    ? selectedPhpVersion.value
    : undefined
}

const installedPhpVersions = computed(() => {
  const list = (profile.value?.phpVersions ?? []).filter((v) => v.installed)
  return [...list].sort((a, b) => a.version.localeCompare(b.version, undefined, { numeric: true }))
})

const versionSwitcherVisible = computed(
  () => envType.value === 'php_fpm' && installedPhpVersions.value.length >= 2
)

const phpVersionOptions = computed(() =>
  installedPhpVersions.value.map((v) => ({
    label: v.default ? t('{version}（默认）', { version: v.version }) : v.version,
    value: v.version
  }))
)

async function onPhpVersionChange(value: string | null): Promise<void> {
  if (value === selectedPhpVersion.value) return
  selectedPhpVersion.value = value ?? null
  clearApplyAlert()
  await loadProfile()
  if (tab.value === 'files') await loadFile()
}

/** ---- 常用配置（行式表单；只提交改动过的项） ---- */

const settingsForm = ref<Record<string, string>>({})
/** 脏检查基线 = 进入页签时的服务端回读值（保存成功重拉后随之重置） */
const settingsBaseline = ref<Record<string, string>>({})
const savingSettings = ref(false)

/** 与基线逐项比较，只取改动过的项（v1.7：未改动的项不提交——未改动的空值或示例
 *  占位值不再阻断保存；无改动时不发请求） */
const settingsChanged = computed(() => {
  const changed: Array<[string, string]> = []
  for (const [k, v] of Object.entries(settingsForm.value)) {
    if (settingsBaseline.value[k] !== v) changed.push([k, v])
  }
  return changed
})

/** ---- 配置文件（全文编辑） ---- */

const fileId = ref('')
const fileContent = ref('')
const filePath = ref('')
const fileLoading = ref(false)
const savingFile = ref(false)

const selectedFile = computed(
  () => profile.value?.configFiles.find((f) => f.id === fileId.value) ?? null
)
/** 超过读取上限（1 MiB，D-26）：不请求内容，编辑与保存禁用 */
const fileTooLarge = computed(() => selectedFile.value?.tooLarge === true)

const dockerConfirmShow = ref(false)

/** ---- v1.10 配置历史回看（4.2.6a；两角色只读可用） ---- */
const historyShow = ref(false)
/** 保存成功后递增，抽屉打开时重拉清单 */
const historyReloadTick = ref(0)
/** 保存响应 historyRecorded=false 时的提示行（不影响已保存的配置；下次保存/切换环境重置） */
const historyNotice = ref(false)

/** ---- 版本 ---- */

const versions = ref<EnvVersionItem[]>([])
const versionsMeta = ref<EnvVersionListData | null>(null)
const versionsLoading = ref(false)
const installing = ref(false)

/** ---- 保存后的生效结果（apply.outcome，D-25） ---- */

/** 生效失败警示条（组件级状态：切页签不丢；稍后处理/下次保存成功/切换环境/离开页面清除） */
const applyAlert = ref<{ title: string; reason: string | null } | null>(null)
const applyRestarting = ref(false)

/** 保存成功（code=0）统一按 apply.outcome 分流：
 *  applied → 按 reload/restart 区分 toast；skipped → toast + 服务端原因（不因保存
 *  启动服务）；failed → 不弹任何成功提示，页签顶部常驻警示条（标题按 action 区分） */
function handleApplyResult(apply: EnvApplyResult): void {
  if (apply.outcome === 'applied') {
    applyAlert.value = null
    message.success(appliedToastText(apply.action))
    return
  }
  if (apply.outcome === 'skipped') {
    applyAlert.value = null
    message.info(skippedToastText(apply.reason))
    return
  }
  applyAlert.value = { title: applyFailedTitle(apply.action), reason: apply.reason }
}

function clearApplyAlert(): void {
  applyAlert.value = null
}

/** 警示条内「重启服务」（复用 POST /env/service/restart；触发按钮只开弹层） */
async function onApplyRestart(): Promise<void> {
  if (envType.value === null) return
  applyRestarting.value = true
  try {
    await envServiceOp('restart', envType.value, phpVersionParam())
    message.success(t('已执行'))
    applyAlert.value = null
    await loadProfile()
  } catch (e) {
    handleEnvError(e) // ENV_006 → dialog.error，警示条保留
  } finally {
    applyRestarting.value = false
  }
}

watch(
  () => profile.value?.settings,
  (list) => {
    const next: Record<string, string> = {}
    for (const s of list ?? []) next[s.key] = s.value
    settingsForm.value = next
    settingsBaseline.value = { ...next }
  }
)

watch(
  () => profile.value?.configFiles,
  (files) => {
    const list = files ?? []
    // 保存后重拉 profile 不重置用户已选中的文件（仅当未选中或选项已不在清单时取默认）
    if (fileId.value === '' || !list.some((f) => f.id === fileId.value)) {
      const first = list.find((f) => f.exists) ?? list[0]
      fileId.value = first?.id ?? ''
    }
  }
)

async function loadProfile(): Promise<void> {
  if (envType.value === null) return
  loading.value = true
  loadError.value = false
  try {
    const data = await envProfile(envType.value, phpVersionParam())
    profile.value = data
    // v1.11：php_fpm 落定当前查看的 PHP 版本（缺省/已卸载则回落解析到的版本或默认版本）
    if (envType.value === 'php_fpm') {
      const installed = data.phpVersions.filter((v) => v.installed).map((v) => v.version)
      if (
        selectedPhpVersion.value === null ||
        !installed.includes(selectedPhpVersion.value)
      ) {
        selectedPhpVersion.value =
          data.phpVersion ?? data.defaultPhpVersion ?? installed[0] ?? null
      }
    } else {
      selectedPhpVersion.value = null
    }
    if (isRuntimeEnv(envType.value) || !hasService.value) {
      if (tab.value === 'service') tab.value = (profile.value.settings.length > 0 ? 'settings' : 'versions')
    }
    // 停在「包与扩展」而该环境不再提供包管理（如换到非 Linux 构建）→ 回到「版本」，
    // 不让页签组停在一个已不存在的页签上
    if (tab.value === 'packages' && profile.value.packageSupported !== true) tab.value = 'versions'
    if (tab.value === 'php-versions' && envType.value !== 'php_fpm') tab.value = 'versions'
  } catch {
    loadError.value = true
  } finally {
    loading.value = false
  }
}

async function loadFile(): Promise<void> {
  if (envType.value === null || fileId.value === '') return
  const meta = profile.value?.configFiles.find((f) => f.id === fileId.value)
  if (meta === undefined || !meta.exists) {
    fileContent.value = ''
    filePath.value = meta?.path ?? ''
    return
  }
  if (meta.tooLarge === true) {
    // 超过读取上限（1 MiB）：不请求内容（D-26），编辑与保存禁用，页签内警示条说明
    fileContent.value = ''
    filePath.value = meta.path
    return
  }
  fileLoading.value = true
  try {
    const data = await envConfigFile(envType.value, fileId.value, phpVersionParam())
    fileContent.value = data.content
    filePath.value = data.path
  } catch {
    fileContent.value = ''
  } finally {
    fileLoading.value = false
  }
}

async function loadVersions(): Promise<void> {
  if (envType.value === null) return
  versionsLoading.value = true
  try {
    const data = await envVersions(envType.value)
    versions.value = data.versions
    versionsMeta.value = data
  } catch {
    versions.value = []
    versionsMeta.value = null
  } finally {
    versionsLoading.value = false
  }
}

watch(fileId, () => {
  void loadFile()
})

watch(tab, (t) => {
  if (t === 'versions') void loadVersions()
  if (t === 'files') void loadFile()
})

// 切换到其他环境（同路由不同参数，组件复用）：生效警示条属上一环境的保存结果，清除；
// 页签回默认，由 loadProfile 按新环境重算
watch(envType, (t, old) => {
  if (t !== null && t !== old) {
    clearApplyAlert()
    historyNotice.value = false
    historyShow.value = false
    versions.value = []
    versionsMeta.value = null
    fileId.value = ''
    selectedPhpVersion.value = null
    tab.value = 'service'
    void loadProfile()
  }
})

function handleEnvError(e: unknown): void {
  if (!(e instanceof ApiError)) return
  if (e.is('ENV_001')) {
    message.error(t('包管理器不可用'))
    return
  }
  if (e.is('ENV_003')) {
    const data = e.data as Record<string, unknown> | null
    // taskScope 区分挡路的是环境任务还是包操作任务（文案与 Drawer 定位随之不同）
    const kind = data?.taskScope === 'package' ? 'package' : 'env'
    message.error(
      kind === 'package' ? t('该环境已有包操作任务进行中') : t('该环境已有环境任务进行中')
    )
    const taskId = data?.taskId
    if (typeof taskId === 'number') openTaskDrawer(kind, taskId)
    return
  }
  if (e.is('ENV_004')) {
    message.error(t('环境未安装'))
    void loadProfile()
    return
  }
  if (e.is('ENV_006')) {
    const reason = (e.data as Record<string, unknown> | null)?.reason
    dialog.error({
      title: t('服务操作失败'),
      content: typeof reason === 'string' ? reason : t('服务端未返回原因')
    })
    return
  }
  if (e.is('ENV_007') || e.is('ENV_008')) {
    const reason = (e.data as Record<string, unknown> | null)?.reason
    message.error(typeof reason === 'string' && reason !== '' ? reason : e.message)
    return
  }
  message.error(e.message)
}

const serviceBusy = ref<string | null>(null)

/** 服务启停/自启（停止与重启的二次确认在模板弹层；启动无破坏性不确认） */
async function onServiceOp(op: EnvServiceOp): Promise<void> {
  if (envType.value === null) return
  serviceBusy.value = op
  try {
    await envServiceOp(op, envType.value, phpVersionParam())
    message.success(t('已执行'))
    await loadProfile()
  } catch (e) {
    handleEnvError(e)
  } finally {
    serviceBusy.value = null
  }
}

/** 保存常用配置：只提交改动过的项；无改动不发请求 */
async function onSaveSettings(): Promise<void> {
  if (envType.value === null) return
  const values = Object.fromEntries(settingsChanged.value)
  if (Object.keys(values).length === 0) return
  savingSettings.value = true
  try {
    const res = await envSaveSettings(envType.value, values, phpVersionParam())
    handleApplyResult(res.apply)
    historyNotice.value = res.historyRecorded === false
    if (historyShow.value) historyReloadTick.value += 1
    await loadProfile() // 当前值以服务端回读为准，脏检查基线随之重置
  } catch (e) {
    handleEnvError(e)
  } finally {
    savingSettings.value = false
  }
}

/** 「保存文件」入口：上限预检（提交内容 >1 MiB 不发请求）+ Docker daemon.json 强确认
 *  （触发按钮只开弹层，确认弹层内的「确认保存」才执行） */
function requestSaveFile(): void {
  if (!authStore.isAdmin) return
  if (fileId.value === '' || selectedFile.value?.exists !== true || fileTooLarge.value) return
  if (contentByteLength(fileContent.value) > ENV_CONFIG_FILE_MAX_BYTES) {
    message.error(t('内容超过 1 MB 上限，无法保存'))
    return
  }
  if (envType.value === 'docker') {
    dockerConfirmShow.value = true
    return
  }
  void doSaveFile()
}

/** 执行保存（保存后不重拉文件内容——以用户刚保存的正文为准，避免覆盖继续编辑） */
async function doSaveFile(): Promise<void> {
  if (envType.value === null || fileId.value === '') return
  savingFile.value = true
  try {
    const res = await envSaveConfigFile(
      envType.value,
      fileId.value,
      fileContent.value,
      phpVersionParam()
    )
    handleApplyResult(res.apply)
    historyNotice.value = res.historyRecorded === false
    if (historyShow.value) historyReloadTick.value += 1
    await loadProfile()
  } catch (e) {
    handleEnvError(e)
  } finally {
    savingFile.value = false
  }
}

/** Docker 强确认弹层内的「确认保存」（唯一执行点） */
function onDockerConfirm(): void {
  dockerConfirmShow.value = false
  void doSaveFile()
}

const drawerShow = ref(false)
/** 任务 Drawer 的类型（环境任务 / 包任务）；打开前先定位再显示 */
const drawerKind = ref<'env' | 'package'>('env')
const taskColumns = computed(() => envTaskColumns((id) => void store.loadTaskDetail(id)))

/** 打开任务 Drawer：定位类型、拉取该类清单，带 taskId 时顺带定位到任务详情 */
function openTaskDrawer(kind: 'env' | 'package', taskId?: number): void {
  drawerKind.value = kind
  drawerShow.value = true
  const load = kind === 'package' ? store.loadPackageTasks(1) : store.loadTasks(1)
  if (taskId === undefined) return
  void load.then(() => {
    void (kind === 'package' ? store.loadPackageTaskDetail(taskId) : store.loadTaskDetail(taskId))
  })
}

/** 「包与扩展」页签的任务引导（ENV_011 → 包任务；ENV_003 按作用域） */
function onPackageViewTask(taskId: number, kind: 'env' | 'package'): void {
  openTaskDrawer(kind, taskId)
}

/** PHP 版本任务终态 / 发起后：重拉设置页 profile 与环境全景（默认版本与已装版本集合） */
function onPhpVersionsChanged(): void {
  void loadProfile()
  void store.loadList()
}

async function onInstall(version?: string): Promise<void> {
  if (envType.value === null) return
  installing.value = true
  try {
    const res = await envInstall(envType.value, version)
    message.success(version ? t('切换任务已创建') : t('任务已创建'))
    drawerKind.value = 'env'
    drawerShow.value = true
    await store.refreshAfterWrite()
    void store.loadTaskDetail(res.taskId)
    await loadProfile()
    await loadVersions()
  } catch (e) {
    handleEnvError(e)
  } finally {
    installing.value = false
  }
}

const uninstallConfirmName = ref('')
const uninstallShow = ref(false)
const uninstalling = ref(false)
const uninstallOk = computed(
  () => item.value !== null && uninstallConfirmName.value === item.value.displayName
)

async function onUninstall(): Promise<void> {
  if (envType.value === null) return
  uninstalling.value = true
  try {
    const res = await envUninstall(envType.value)
    message.success(t('卸载任务已创建'))
    uninstallShow.value = false
    drawerKind.value = 'env'
    drawerShow.value = true
    await store.refreshAfterWrite()
    void store.loadTaskDetail(res.taskId)
    await loadProfile()
  } catch (e) {
    handleEnvError(e)
  } finally {
    uninstalling.value = false
  }
}

const majorShow = ref(false)
const majorVersion = ref('')
const majoring = ref(false)

function openMajor(): void {
  majorVersion.value = ''
  majorShow.value = true
}

async function onMajorUpgrade(): Promise<void> {
  if (envType.value === null) return
  const version = majorVersion.value.trim()
  if (version === '') return
  majoring.value = true
  try {
    const res = await envMajorUpgrade(envType.value, version)
    message.success(t('跨大版本升级任务已创建'))
    majorShow.value = false
    drawerKind.value = 'env'
    drawerShow.value = true
    await store.refreshAfterWrite()
    void store.loadTaskDetail(res.taskId)
    await loadProfile()
    await loadVersions()
  } catch (e) {
    handleEnvError(e)
  } finally {
    majoring.value = false
  }
}

const purgeShow = ref(false)
const purgeConfirmName = ref('')
const purging = ref(false)
const purgeOk = computed(
  () => item.value !== null && purgeConfirmName.value === item.value.displayName
)

function openPurge(): void {
  purgeConfirmName.value = ''
  purgeShow.value = true
}

async function onPurge(): Promise<void> {
  if (envType.value === null || item.value === null) return
  purging.value = true
  try {
    const res = await envUninstallPurge(envType.value, purgeConfirmName.value)
    message.success(t('卸载并删除数据的任务已创建'))
    purgeShow.value = false
    drawerKind.value = 'env'
    drawerShow.value = true
    await store.refreshAfterWrite()
    void store.loadTaskDetail(res.taskId)
    await loadProfile()
  } catch (e) {
    handleEnvError(e)
  } finally {
    purging.value = false
  }
}

function settingControl(s: EnvSettingView): 'switch' | 'number' | 'text' {
  if (s.type === 'switch') return 'switch'
  // v1.10：带单位的大小字段按「数字输入 + 固定 MB 后缀」渲染；当前值不是
  // （负）整数（1G/512k/乱写）时回退文本框，原样编辑不丢数据
  if (s.unit && (s.value === '' || /^-?\d+$/.test(s.value))) return 'number'
  return 'text'
}

/** 数字控件的当前值：空串与非法数字形态显示为空 */
function numberValueOf(raw: string | undefined): number | null {
  if (raw === undefined || raw === '') return null
  const n = Number(raw)
  return Number.isFinite(n) ? n : null
}

/** 后缀展示：M/m/mb 三种存储形态在界面上统一为 MB */
function unitLabel(s: EnvSettingView): string {
  return s.unit === 'm' || s.unit === 'M' || s.unit === 'mb' ? 'MB' : (s.unit ?? '')
}

onMounted(() => {
  if (envType.value === null) {
    void router.replace('/env')
    return
  }
  void loadProfile()
  void store.loadList()
})

onUnmounted(() => {
  store.stopPoll()
  store.clearTaskDetail()
  store.stopPackagePoll()
  store.clearPackageTaskDetail()
})
</script>

<template>
  <div v-if="envType !== null" class="page">
    <div class="crumb">
      <n-button text @click="router.push('/env')">{{ t('环境管理') }}</n-button>
      <span class="crumb-sep">/</span>
      <span>{{ item?.displayName || ENV_TYPE[envType].label }}</span>
    </div>

    <n-spin :show="loading && profile === null">
      <!-- 加载占位（fix 轮 2026-12-10）：profile 到手前被包裹内容是空的，容器塌成
           ~41px，绝对定位的转圈下半被滚动容器裁成半弧（用户实测「等待圈只有一半」）；
           给加载态一个最小高度让转圈完整可见，加载完成即移除 -->
      <div v-if="loading && profile === null" class="spin-spacer" aria-hidden="true"></div>
      <n-result v-if="loadError && profile === null" status="error" :title="t('加载失败')">
        <template #footer>
          <n-button type="primary" @click="loadProfile">{{ t('重试') }}</n-button>
        </template>
      </n-result>

      <template v-else-if="item !== null">
        <!-- 详情头（控制室规格 4.2，v0.7.1 修过亮）：surface-1 + 1px line + 10px 圆角；
             无任何渐变/浅色实底填色（过亮事故根因=渐变填底叠 Naive 组件底色变量，
             暗色下解析出浅色） -->
        <header class="hero">
          <env-logo :env-type="envType" :size="48" />
          <div class="hero-text">
            <h1>{{ item.displayName }}</h1>
            <div class="hero-meta">
              <template v-if="item.installed === true">
                <span class="chip mono" :title="item.version ?? ''">
                  {{ shortEnvVersion(item.version) || t('已安装') }}
                </span>
                <span v-if="item.unitName !== ''" class="chip">
                  <span class="dot" :class="item.serviceRunning ? 'on' : 'off'"></span>
                  {{ item.serviceRunning ? t('运行中') : t('已停止') }}
                </span>
                <span v-if="item.unitName !== ''" class="chip">
                  {{ item.serviceEnabled ? t('自启开') : t('自公关') }}
                </span>
              </template>
              <span v-else-if="item.installed === false" class="chip">{{ t('未安装') }}</span>
              <span v-else class="chip">{{ t('状态未知') }}</span>
              <span v-if="item.source" class="chip" :title="t('环境来源')">
                {{ envSourceLabel(item.source) }}
              </span>
            </div>
          </div>
          <div v-if="versionSwitcherVisible" class="ver-switch ver-switch--head">
            <n-select
              size="small"
              :value="selectedPhpVersion"
              :options="phpVersionOptions"
              style="width: 140px"
              @update:value="onPhpVersionChange"
            />
          </div>
          <div v-if="authStore.isAdmin" class="hero-actions">
            <template v-if="hasService && item.installed === true">
              <n-button-group size="small">
                <n-button :loading="serviceBusy === 'start'" @click="onServiceOp('start')">{{ t('启动') }}</n-button>
                <n-popconfirm @positive-click="onServiceOp('stop')">
                  <template #trigger>
                    <n-button :loading="serviceBusy === 'stop'">{{ t('停止') }}</n-button>
                  </template>
                  {{ t('确认停止该服务？运行中的服务将被中断。') }}
                </n-popconfirm>
                <n-popconfirm @positive-click="onServiceOp('restart')">
                  <template #trigger>
                    <n-button :loading="serviceBusy === 'restart'">{{ t('重启') }}</n-button>
                  </template>
                  {{ t('确认重启该服务？服务将短暂中断。') }}
                </n-popconfirm>
              </n-button-group>
              <label class="autostart">
                <span>{{ t('自启') }}</span>
                <n-switch
                  :value="item.serviceEnabled === true"
                  :loading="serviceBusy === 'enable' || serviceBusy === 'disable'"
                  @update:value="(v: boolean) => onServiceOp(v ? 'enable' : 'disable')"
                />
              </label>
            </template>
            <n-button v-if="item.installed === true" size="small" type="error" ghost @click="uninstallShow = true">
              {{ t('卸载') }}
            </n-button>
            <n-button
              v-if="item.installed === true && envType === 'mysql'"
              size="small"
              type="error"
              ghost
              @click="openPurge"
            >
              {{ t('卸载并删除数据') }}
            </n-button>
            <n-popconfirm v-else-if="item.installed === false" @positive-click="onInstall()">
              <template #trigger>
                <n-button size="small" type="primary" :loading="installing">{{ t('安装') }}</n-button>
              </template>
              {{ t('将安装 {name}，大约几分钟。', { name: item.displayName }) }}
            </n-popconfirm>
          </div>
        </header>

        <n-tabs v-model:value="tab" type="line" animated class="tabs">
          <n-tab-pane v-if="hasService" name="service" :tab="t('服务')">
            <n-alert v-if="item.installed !== true" type="info" :closable="false">
              {{ t('安装后可在这里启停服务。') }}
            </n-alert>
            <div v-else class="stat-grid">
              <div class="stat">
                <div class="stat-k">{{ t('单元') }}</div>
                <div class="stat-v mono">{{ item.unitName || '—' }}</div>
              </div>
              <div class="stat">
                <div class="stat-k">{{ t('运行') }}</div>
                <div class="stat-v" :class="{ live: item.serviceRunning }">
                  <span class="dot" :class="item.serviceRunning ? 'on' : 'off'"></span>
                  {{ item.serviceRunning ? t('运行中') : t('已停止') }}
                </div>
              </div>
              <div class="stat">
                <div class="stat-k">{{ t('开机自启') }}</div>
                <div class="stat-v">{{ item.serviceEnabled ? t('开') : t('关') }}</div>
              </div>
            </div>
          </n-tab-pane>

          <n-tab-pane v-if="(profile?.settings.length ?? 0) > 0" name="settings" :tab="t('常用配置')">
            <div v-if="versionSwitcherVisible" class="ver-switch-bar">
              <span class="ver-switch-label">{{ t('当前查看的 PHP 版本') }}</span>
              <n-select
                size="small"
                :value="selectedPhpVersion"
                :options="phpVersionOptions"
                style="width: 140px"
                @update:value="onPhpVersionChange"
              />
            </div>
            <!-- 保存生效失败警示条（与「配置文件」页签共用同一状态；只读无保存入口不可达） -->
            <n-alert v-if="applyAlert !== null" type="error" class="apply-alert" :title="applyAlert.title">
              <div v-if="applyAlert.reason" class="apply-reason">{{ applyAlert.reason }}</div>
              <div class="apply-actions">
                <n-popconfirm v-if="authStore.isAdmin" @positive-click="onApplyRestart">
                  <template #trigger>
                    <n-button size="small" type="primary" :loading="applyRestarting">{{ t('重启服务') }}</n-button>
                  </template>
                  {{ t('确认重启 {name}？服务将短暂中断。', { name: item.displayName }) }}
                </n-popconfirm>
                <n-button size="small" @click="clearApplyAlert">{{ t('稍后处理') }}</n-button>
              </div>
            </n-alert>
            <div v-if="historyNotice" class="history-notice">
              {{ t('本次保存的历史快照未留存（不影响已保存的配置）') }}
            </div>
            <n-alert v-if="item.installed !== true" type="info" :closable="false">
              {{ t('安装后可改这些常用项。') }}
            </n-alert>
            <div v-else class="sheet">
              <div v-for="s in profile?.settings ?? []" :key="s.key" class="sheet-row">
                <div class="sheet-copy">
                  <div class="sheet-name">{{ s.label }}</div>
                  <div v-if="s.hint" class="sheet-hint">{{ s.hint }}</div>
                </div>
                <div class="sheet-control">
                  <n-switch
                    v-if="settingControl(s) === 'switch'"
                    :value="settingsForm[s.key] === (s.options?.[0] ?? 'on')"
                    :disabled="!authStore.isAdmin"
                    @update:value="(v: boolean) => (settingsForm[s.key] = v ? (s.options?.[0] ?? 'on') : (s.options?.[1] ?? 'off'))"
                  />
                  <!-- v1.10：带单位的大小字段=数字输入 + 固定 MB 后缀，单位不进输入框 -->
                  <div v-else-if="settingControl(s) === 'number'" class="num-field">
                    <n-input-number
                      class="num-input"
                      :value="numberValueOf(settingsForm[s.key])"
                      size="small"
                      :show-button="false"
                      :disabled="!authStore.isAdmin"
                      :placeholder="t('只填数字')"
                      @update:value="(v: number | null) => (settingsForm[s.key] = v === null ? '' : String(v))"
                    />
                    <span class="num-unit" aria-hidden="true">{{ unitLabel(s) }}</span>
                  </div>
                  <n-input
                    v-else
                    v-model:value="settingsForm[s.key]"
                    size="small"
                    :disabled="!authStore.isAdmin"
                    :placeholder="s.hint || s.key"
                  />
                </div>
              </div>
              <div v-if="authStore.isAdmin" class="sheet-foot">
                <!-- 只提交改动过的项：无改动时禁用（不发请求） -->
                <n-button
                  type="primary"
                  :loading="savingSettings"
                  :disabled="settingsChanged.length === 0"
                  @click="onSaveSettings"
                >
                  {{ t('保存配置') }}
                </n-button>
              </div>
            </div>
          </n-tab-pane>

          <n-tab-pane v-if="(profile?.configFiles.length ?? 0) > 0" name="files" :tab="t('配置文件')">
            <div v-if="versionSwitcherVisible" class="ver-switch-bar">
              <span class="ver-switch-label">{{ t('当前查看的 PHP 版本') }}</span>
              <n-select
                size="small"
                :value="selectedPhpVersion"
                :options="phpVersionOptions"
                style="width: 140px"
                @update:value="onPhpVersionChange"
              />
            </div>
            <n-alert v-if="applyAlert !== null" type="error" class="apply-alert" :title="applyAlert.title">
              <div v-if="applyAlert.reason" class="apply-reason">{{ applyAlert.reason }}</div>
              <div class="apply-actions">
                <n-popconfirm v-if="authStore.isAdmin" @positive-click="onApplyRestart">
                  <template #trigger>
                    <n-button size="small" type="primary" :loading="applyRestarting">{{ t('重启服务') }}</n-button>
                  </template>
                  {{ t('确认重启 {name}？服务将短暂中断。', { name: item.displayName }) }}
                </n-popconfirm>
                <n-button size="small" @click="clearApplyAlert">{{ t('稍后处理') }}</n-button>
              </div>
            </n-alert>
            <div v-if="historyNotice" class="history-notice">
              {{ t('本次保存的历史快照未留存（不影响已保存的配置）') }}
            </div>
            <n-alert
              v-if="fileTooLarge"
              type="warning"
              class="file-too-large"
              :title="t('文件大小超过读取上限 1 MB，无法在面板中打开')"
            >
              {{ t('请在服务器上直接查看和修改。') }}
            </n-alert>
            <div class="editor">
              <div class="editor-bar">
                <n-select
                  v-model:value="fileId"
                  size="small"
                  :options="(profile?.configFiles ?? []).map((f) => ({ label: f.label, value: f.id }))"
                  style="width: 180px"
                />
                <span class="editor-path">{{ filePath || '—' }}</span>
                <n-button
                  v-if="authStore.isAdmin"
                  size="small"
                  type="primary"
                  :disabled="fileId === '' || selectedFile?.exists !== true || fileTooLarge"
                  :loading="savingFile"
                  @click="requestSaveFile"
                >
                  {{ t('保存文件') }}
                </n-button>
                <!-- v1.10：历史版本（两角色只读可用；文件不存在时禁用） -->
                <n-button
                  size="small"
                  :disabled="fileId === '' || selectedFile?.exists !== true"
                  @click="historyShow = true"
                >
                  {{ t('历史版本') }}
                </n-button>
              </div>
              <n-spin :show="fileLoading">
                <n-input
                  v-model:value="fileContent"
                  type="textarea"
                  :rows="22"
                  class="mono editor-body"
                  :disabled="!authStore.isAdmin || selectedFile?.exists !== true || fileTooLarge"
                  :placeholder="t('文件不存在或尚未安装')"
                />
              </n-spin>
            </div>
          </n-tab-pane>

          <n-tab-pane name="versions" :tab="t('版本')">
            <div class="ver-banner">
              <div>
                <div class="stat-k">{{ t('当前版本') }}</div>
                <div class="stat-v mono" :title="item.version ?? ''">
                  {{ shortEnvVersion(item.version) || item.version || '—' }}
                </div>
                <div v-if="versionsMeta?.upgradeAvailable === true" class="upgrade-hint">
                  <!-- 升级提示（规格 4.2）：--dg-warn 语义 chip（版本号等宽）+ 一行说明 -->
                  <span class="chip warn mono">
                    {{ versionsMeta.latest ? t('有新版本可升：{version}', { version: versionsMeta.latest }) : t('有新版本可升') }}
                  </span>
                  <span class="upgrade-note">{{ t('检测基于本机包索引，升级会先刷新索引') }}</span>
                </div>
              </div>
              <n-popconfirm
                v-if="authStore.isAdmin && item.installed === true"
                @positive-click="onInstall()"
              >
                <template #trigger>
                  <n-button size="small" :loading="installing">{{ t('升级到最新') }}</n-button>
                </template>
                {{ t('将把 {name} 升级到仓库最新版，大约几分钟。', { name: item.displayName }) }}
              </n-popconfirm>
            </div>
            <n-spin :show="versionsLoading">
              <n-empty v-if="versions.length === 0" :description="t('仓库里没有读到版本，可以直接升级到最新。')" />
              <ul v-else class="ver-list">
                <li v-for="row in versions" :key="row.version" class="ver-row" :class="{ current: row.current }">
                  <span class="ver-id">{{ row.version }}</span>
                  <n-tag v-if="row.current" type="success" size="small" :bordered="false">{{ t('当前') }}</n-tag>
                  <!-- 切换确认：据服务端 relation 写明新旧关系（null 不虚构）；older 对
                       数据库类环境额外提示数据格式风险 -->
                  <n-popconfirm
                    v-else-if="authStore.isAdmin"
                    @positive-click="onInstall(row.version)"
                  >
                    <template #trigger>
                      <n-button size="tiny" :disabled="installing">{{ t('切换') }}</n-button>
                    </template>
                    <div>{{ t('将切换到 {version}，大约几分钟。', { version: row.version }) }}</div>
                    <div v-if="switchRelationNote(row.relation, envType) !== ''" class="switch-note">
                      {{ switchRelationNote(row.relation, envType) }}
                    </div>
                  </n-popconfirm>
                </li>
              </ul>
            </n-spin>
            <div v-if="authStore.isAdmin && envType === 'mysql' && item.installed === true" class="major-box">
              <div class="stat-k">{{ t('跨大版本升级') }}</div>
              <p class="sheet-hint">{{ t('同大版本请用上面的「切换」。跨到另一个大版本用这个动作。') }}</p>
              <n-button size="small" @click="openMajor">{{ t('跨大版本升级') }}</n-button>
            </div>
          </n-tab-pane>

          <!-- 包与扩展（v1.8 4.2.10）：仅 profile.packageSupported 渲染；首次进入才挂载，
               切走后保留（在途任务的终态提示与勾选不丢）。组件自带清单加载与轮询 -->
          <n-tab-pane
            v-if="profile?.packageSupported === true"
            name="packages"
            :tab="t('包与扩展')"
            display-directive="show:lazy"
          >
            <div v-if="versionSwitcherVisible" class="ver-switch-bar">
              <span class="ver-switch-label">{{ t('当前查看的 PHP 版本') }}</span>
              <n-select
                size="small"
                :value="selectedPhpVersion"
                :options="phpVersionOptions"
                style="width: 140px"
                @update:value="onPhpVersionChange"
              />
            </div>
            <env-package-pane
              :key="envType"
              :env-type="envType"
              :installed="item.installed"
              :service-running="item.serviceRunning"
              :restarting="serviceBusy === 'restart'"
              :php-version="envType === 'php_fpm' ? selectedPhpVersion : null"
              @view-task="onPackageViewTask"
              @open-history="openTaskDrawer('package')"
              @restart-service="onServiceOp('restart')"
            />
          </n-tab-pane>

          <!-- PHP 版本（v1.9 4.2.11）：仅 php_fpm 渲染；不抢默认、不参与多版本切换器 -->
          <n-tab-pane
            v-if="envType === 'php_fpm'"
            name="php-versions"
            :tab="t('PHP 版本')"
            display-directive="show:lazy"
          >
            <env-php-versions-pane
              :key="envType"
              @view-task="(id: number) => openTaskDrawer('env', id)"
              @changed="onPhpVersionsChanged"
            />
          </n-tab-pane>
        </n-tabs>
      </template>
    </n-spin>

    <!-- 配置历史版本抽屉（v1.10 4.2.6a；两角色只读可用；无恢复/导出/下载按钮） -->
    <config-history-drawer
      v-if="envType !== null"
      v-model:show="historyShow"
      :env-type="envType"
      :file-id="fileId"
      :file-label="selectedFile?.label ?? fileId"
      :php-version="phpVersionParam() ?? null"
      :current-content="fileContent"
      :reload-tick="historyReloadTick"
    />

    <env-task-drawer
      v-model:show="drawerShow"
      v-model:kind="drawerKind"
      :columns="taskColumns"
      :env-type-options="envTypeOptions"
      :status-options="statusOptions"
    />

    <n-modal
      v-model:show="majorShow"
      preset="card"
      :title="t('跨大版本升级')"
      style="width: 480px"
      :mask-closable="false"
    >
      <n-alert type="warning" style="margin-bottom: 12px">
        <div>{{ t('升级过程中数据库会重启，正在使用的连接会断开。') }}</div>
        <div>{{ t('不能降级。升上去之后，面板不能把它降回现在的大版本。') }}</div>
        <div>{{ t('面板不会自动备份。请先自行备份数据。') }}</div>
      </n-alert>
      <n-input v-model:value="majorVersion" :placeholder="t('目标版本，例如 8.4.3')" />
      <template #footer>
        <n-space justify="end">
          <n-button @click="majorShow = false">{{ t('取消') }}</n-button>
          <n-button
            type="primary"
            :disabled="majorVersion.trim() === ''"
            :loading="majoring"
            @click="onMajorUpgrade"
          >
            {{ t('确认升级') }}
          </n-button>
        </n-space>
      </template>
    </n-modal>

    <n-modal
      v-model:show="purgeShow"
      preset="card"
      :title="t('卸载并删除数据')"
      style="width: 480px"
      :mask-closable="false"
    >
      <n-alert type="warning" style="margin-bottom: 12px">
        {{ t('这不是普通卸载。普通卸载会留下数据和配置。这里会卸掉包装，并删除这个实例的数据目录和配置文件。删除后数据找不回来。') }}
      </n-alert>
      <n-input v-model:value="purgeConfirmName" :placeholder="t('输入 {name} 确认', { name: item?.displayName ?? '' })" />
      <template #footer>
        <n-space justify="end">
          <n-button @click="purgeShow = false">{{ t('取消') }}</n-button>
          <n-button type="error" :disabled="!purgeOk" :loading="purging" @click="onPurge">
            {{ t('确认删除') }}
          </n-button>
        </n-space>
      </template>
    </n-modal>

    <n-modal
      v-model:show="uninstallShow"
      preset="card"
      :title="t('卸载环境')"
      style="width: 480px"
      :mask-closable="false"
    >
      <n-alert type="warning" style="margin-bottom: 12px">
        {{ t('卸载 {name} 会立即停用对应功能，配置和数据目录会保留。', { name: item?.displayName ?? '' }) }}
      </n-alert>
      <n-input v-model:value="uninstallConfirmName" :placeholder="t('输入 {name} 确认', { name: item?.displayName ?? '' })" />
      <template #footer>
        <n-space justify="end">
          <n-button @click="uninstallShow = false">{{ t('取消') }}</n-button>
          <n-button type="error" :disabled="!uninstallOk" :loading="uninstalling" @click="onUninstall">
            {{ t('确认卸载') }}
          </n-button>
        </n-space>
      </template>
    </n-modal>

    <!-- Docker daemon.json 保存前强确认（自动重启 Docker 会中断运行中的容器，除非已启用
         live-restore；「保存文件」只打开本弹层，确认后才执行保存） -->
    <n-modal
      v-model:show="dockerConfirmShow"
      preset="card"
      :title="t('保存 Docker 配置')"
      style="width: 460px"
      :mask-closable="false"
    >
      <n-alert type="warning">
        {{ t('保存后会自动重启 Docker，正在运行的容器会中断（除非已启用 live-restore）。') }}
      </n-alert>
      <template #footer>
        <n-space justify="end">
          <n-button @click="dockerConfirmShow = false">{{ t('取消') }}</n-button>
          <n-button type="primary" :loading="savingFile" @click="onDockerConfirm">{{ t('确认保存') }}</n-button>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 20px;
  max-width: 880px;
}
.crumb {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  opacity: 0.7;
}
.crumb-sep {
  opacity: 0.35;
}
/* 详情头（规格 4.2）：surface-1 实底 + 1px line + 10px 圆角。
   禁止任何渐变/浅色实底填色——不再叠 Naive 组件底色变量（过亮事故根因：
   渐变填底叠组件底色，暗色下解析出浅色）。 */
.hero {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 18px;
  border: 1px solid var(--dg-line);
  border-radius: 10px;
  background: var(--dg-surface-1);
  overflow: hidden;
}
.hero-text {
  flex: 1;
  min-width: 0;
}
.hero-text h1 {
  margin: 0;
  font-size: 20px;
  font-weight: 650;
  letter-spacing: -0.02em;
  color: var(--dg-text-1);
}
.hero-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 8px;
}
/* chip（规格 §3）：中性=surface-2 底+text-2 字；语义=语义色 12% 底+语义色字；全圆 */
.chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  max-width: 100%;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 12px;
  background: var(--dg-surface-2);
  color: var(--dg-text-2);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.chip.warn {
  background: color-mix(in srgb, var(--dg-warn) 12%, transparent);
  color: var(--dg-warn);
}
/* 状态点（规格 §3）：7px 圆点 + 文字成对；运行态外加 3px run 14% 环 */
.dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex: none;
  background: var(--dg-idle);
}
.dot.on {
  background: var(--dg-run);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--dg-run) 14%, transparent);
}
.dot.off {
  background: var(--dg-stop);
}
.chip.mono,
.mono,
.stat-v.mono,
.ver-id,
.editor-path {
  font-family: var(--dg-font-mono);
}
.hero-actions {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
  align-items: center;
}
.ver-switch--head {
  flex: none;
}
.ver-switch-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 12px;
}
.ver-switch-label {
  font-size: 12px;
  color: var(--dg-text-3);
}
.autostart {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  opacity: 0.8;
}
.tabs {
  margin-top: 4px;
}
.apply-alert {
  margin-bottom: 12px;
}
.apply-reason {
  font-size: 12.5px;
  line-height: 1.5;
  white-space: pre-wrap;
  word-break: break-all;
}
.apply-actions {
  display: flex;
  gap: 8px;
  margin-top: 8px;
}
.file-too-large {
  margin-bottom: 12px;
}
.stat-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 10px;
}
.stat {
  padding: 14px 16px;
  border-radius: 10px;
  border: 1px solid var(--dg-line);
  background: var(--dg-surface-1);
}
.stat-k {
  font-size: 12px;
  color: var(--dg-text-3);
  margin-bottom: 6px;
}
.stat-v {
  display: flex;
  align-items: center;
  gap: 7px;
  font-size: 15px;
  font-weight: 600;
  word-break: break-all;
  color: var(--dg-text-1);
}
.stat-v.live {
  color: var(--dg-run);
}
.sheet {
  border: 1px solid var(--dg-line);
  border-radius: 10px;
  overflow: hidden;
}
.sheet-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(140px, 220px);
  gap: 16px;
  align-items: center;
  padding: 14px 16px;
  border-bottom: 1px solid var(--dg-line);
}
.sheet-row:has(+ .sheet-foot) {
  border-bottom: 0;
}
.sheet-name {
  font-size: 14px;
  font-weight: 560;
}
.sheet-hint {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.45;
  opacity: 0.58;
}
.spin-spacer {
  min-height: 160px;
}
.sheet-control {
  justify-self: end;
  width: 100%;
  display: flex;
  justify-content: flex-end;
}
.sheet-control :deep(.n-input) {
  width: 100%;
}
.num-field {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
}
.num-input {
  flex: 1;
  min-width: 0;
}
.num-unit {
  flex: none;
  font-size: 12px;
  color: var(--dg-text-3);
  user-select: none;
}
.sheet-foot {
  display: flex;
  justify-content: flex-end;
  padding: 12px 16px;
  border-top: 1px solid var(--dg-line);
  background: var(--dg-surface-2);
}
.editor {
  border: 1px solid var(--dg-line);
  border-radius: 10px;
  overflow: hidden;
}
.editor-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 12px;
  background: var(--dg-surface-2);
  border-bottom: 1px solid var(--dg-line);
}
.editor-path {
  flex: 1;
  min-width: 0;
  font-size: 12px;
  opacity: 0.62;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.editor-body :deep(textarea) {
  font-family: var(--dg-font-mono);
  font-size: 12.5px;
  line-height: 1.55;
  border-radius: 0;
}
.mono :deep(textarea) {
  font-family: var(--dg-font-mono);
  font-size: 12.5px;
}
.major-box {
  margin-top: 16px;
  padding-top: 12px;
  border-top: 1px solid var(--dg-line);
}
.ver-banner {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  padding: 14px 16px;
  margin-bottom: 12px;
  border: 1px solid var(--dg-line);
  border-radius: 10px;
  background: var(--dg-surface-1);
}
.upgrade-hint {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 8px;
}
.upgrade-note {
  font-size: 12px;
  opacity: 0.58;
}
.ver-list {
  list-style: none;
  margin: 0;
  padding: 0;
  border: 1px solid var(--dg-line);
  border-radius: 10px;
  overflow: hidden;
}
.ver-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 11px 16px;
  border-bottom: 1px solid var(--dg-line);
}
.ver-row:last-child {
  border-bottom: 0;
}
/* 当前版本行：run 语义淡底（12% chip 同口径），不是装饰性填色——承载「哪个在用」状态 */
.ver-row.current {
  background: color-mix(in srgb, var(--dg-run) 10%, transparent);
}
.ver-id {
  flex: 1;
  min-width: 0;
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.switch-note {
  margin-top: 4px;
  font-size: 12.5px;
  opacity: 0.85;
}
@media (max-width: 640px) {
  .hero {
    flex-wrap: wrap;
  }
  .sheet-row {
    grid-template-columns: 1fr;
  }
  .sheet-control {
    justify-content: flex-start;
  }
}
.history-notice {
  font-size: 12.5px;
  line-height: 1.5;
  color: var(--dg-text-3);
  margin-bottom: 8px;
}
</style>
