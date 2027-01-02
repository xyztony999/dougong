<script setup lang="ts">
/**
 * Card 8 更新（PageSpec panel-core v1.14：由「更新检查」卡扩展为「更新」+ 在线更新区，ADR-037）。
 * 数据源：configDetail（updateCheck / onlineUpdate 两开关，相互独立——I-P05 / I-P11）、updateCheckRun 结果、
 * updateStatus（进入 Card 拉取；downloading / verifying / installing 期间每 2s 轮询，页面隐藏暂停、离开清理）。
 * 两角色可见；写按钮 admin 专属（readonly 渲染禁用开关、无检查 / 下载 / 安装 / 回退入口——负空间）。
 * 在线更新默认关闭、不做自动更新：下载 / 安装 / 回退均由管理员显式发起并强确认（输入目标版本号）。
 * v1.16：更新检查开关开启确认文案更新为如实描述（管理员登录后自动检查一次 + 手动检查共用同一
 * update-check 接口）；新版本提醒弹窗「开始更新」跳转后经 consumeUpdateAutoDownload 自动发起一次
 * 下载并校验（已有进行中任务 / 已就绪暂存版本 / 在线更新未开启时不重复发起）。
 */
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { ApiError } from '@/api/http'
import { configUpdate, updateCheckRun, updateDownload } from '@/api/panel'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { usePanelStore } from '@/stores/panel'
import { CONFIG_EFFECT_MODE, PANEL_UPDATE_STATE, dictItem } from '@/types/enums'
import {
  PANEL_UPDATE_ERROR_TEXT,
  updateAutoDownloadAllowed,
  updateCanDownload,
  updateCanRollback,
  updateCheckLabel,
  updateDownloadSourceText,
  updateEnvItemLabel,
  updateFailureText,
  updateInstallable,
  updateLastResultText,
  updatePreviousText,
  updateTaskActive,
  type PanelConfigDetail,
  type PanelUpdateStagedChecks,
  type UpdateCheckResultData
} from '@/types/panel'
import { copyText } from '@/utils/clipboard'
import { formatBytes, formatDateTime } from '@/utils/format'
import UpdateConfirmModal from './UpdateConfirmModal.vue'

const POLL_INTERVAL_MS = 2000
/** sha256 截断显示长度（完整值 tooltip + 复制） */
const SHA256_SHORT = 16

const props = defineProps<{ detail: PanelConfigDetail }>()
const message = useMessage()
const authStore = useAuthStore()
const panelStore = usePanelStore()

/** ---- 两个相互独立的开关（R-09：默认关；切换 NPopconfirm 确认；即时生效，审计 panel_config_changed） ---- */
const enabled = computed(() => props.detail.updateCheck.enabled)
const effectTag = computed(() => dictItem(CONFIG_EFFECT_MODE, props.detail.updateCheck.effectMode))
const switchTip = computed(() =>
  enabled.value ? t('关闭后完全禁止外呼') : t('开启后管理员登录时会自动检查一次，也可手动检查')
)

const onlineEnabled = computed(() => props.detail.onlineUpdate?.enabled === true)
const onlineEffectTag = computed(() =>
  props.detail.onlineUpdate === undefined ? null : dictItem(CONFIG_EFFECT_MODE, props.detail.onlineUpdate.effectMode)
)
const onlineSwitchTip = computed(() =>
  onlineEnabled.value
    ? t('关闭后不能在面板内下载、安装或回退更新')
    : t('开启后可在面板内下载并安装更新，每次更新都需你手动发起并确认')
)

/** 开关变更（admin + NPopconfirm 确认；readonly 渲染禁用开关，状态可见） */
async function onToggle(): Promise<void> {
  try {
    await configUpdate({ updateCheck: !enabled.value })
    message.success(t('开关已保存，变更已记入审计'))
    result.value = null
    await panelStore.loadConfig()
  } catch {
    // 拦截器已提示
  }
}

async function onToggleOnline(): Promise<void> {
  try {
    await configUpdate({ onlineUpdate: !onlineEnabled.value })
    message.success(t('开关已保存，变更已记入审计'))
    await panelStore.loadConfig()
    await panelStore.loadUpdateStatus()
  } catch {
    // 拦截器已提示
  }
}

/** ---- 检查更新（I-P05 双重门控：开关开启 + admin 显式点击；单次外呼，无自动重试 D-P09） ---- */
const checking = ref(false)
const result = ref<UpdateCheckResultData | null>(null)

async function onCheck(): Promise<void> {
  checking.value = true
  try {
    result.value = await updateCheckRun()
  } catch {
    // PANEL_004/005 已由拦截器统一提示；不自动重试
    result.value = null
  } finally {
    checking.value = false
  }
}

const checkedAtText = computed(() =>
  result.value === null ? '' : formatDateTime(result.value.checkedAt)
)

/** ---- 在线更新区（数据源 updateStatus；两角色可见，写按钮 admin 专属） ---- */
const status = computed(() => panelStore.updateStatus)

const stateDict = computed(() => (status.value === null ? null : dictItem(PANEL_UPDATE_STATE, status.value.state)))
const polling = computed(() => updateTaskActive(status.value?.state))
const canDownloadState = computed(() => updateCanDownload(status.value?.state))
const installable = computed(() => updateInstallable(status.value))
const canRollback = computed(() => updateCanRollback(status.value))

const envItems = computed(() => status.value?.envCheck?.items ?? [])
const envSupported = computed(() => status.value?.envCheck?.supported === true)
const previousText = computed(() => updatePreviousText(status.value?.previous))
const apiBaseUrl = computed(() => status.value?.source?.apiBaseUrl ?? '')
const downloadSourceText = computed(() => updateDownloadSourceText(status.value?.source?.downloadBaseUrl))
const staged = computed(() => status.value?.staged ?? null)
const stagedChecks = computed<Array<{ key: keyof PanelUpdateStagedChecks; label: string; ok: boolean }>>(() => {
  const checks = staged.value?.checks
  if (checks === undefined || checks === null) return []
  return (['sha256', 'sigstore', 'package', 'executable', 'rollbackSafe'] as const).map((key) => ({
    key,
    label: updateCheckLabel(key),
    ok: checks[key] === true
  }))
})
const shaShort = computed(() => {
  const s = staged.value?.sha256 ?? ''
  return s.length > SHA256_SHORT ? `${s.slice(0, SHA256_SHORT)}…` : s
})
const lastResult = computed(() => updateLastResultText(status.value?.lastResult, formatDateTime))
const failedText = computed(() => updateFailureText(status.value))

/** 任务状态说明行（idle 不显示） */
const stateLine = computed<string | null>(() => {
  const s = status.value
  if (s === null || s.state === 'idle') return null
  switch (s.state) {
    case 'verifying':
      return t('正在校验')
    case 'ready':
      return t('版本 {version} 已校验通过，可以安装', { version: s.staged?.version ?? '' })
    case 'installing':
      return t('正在安装并重启面板')
    case 'failed':
      return failedText.value
    default:
      return null
  }
})

/** 下载进度：totalBytes 未知时为不确定进度（percentage=null） */
const progress = computed(() => {
  const p = status.value?.progress
  if (status.value?.state !== 'downloading' || p === null || p === undefined) return null
  const percent =
    typeof p.totalBytes === 'number' && p.totalBytes > 0
      ? Math.min(100, Math.max(0, Math.round((p.receivedBytes / p.totalBytes) * 100)))
      : null
  return { percent, received: formatBytes(p.receivedBytes), total: p.totalBytes === null ? null : formatBytes(p.totalBytes) }
})

/** 环境不满足时安装 / 回退禁用的原因说明（PANEL_021 前端预判，服务端为权威） */
const envProblems = computed(() =>
  envItems.value
    .filter((item) => item.ok !== true)
    .map((item) => {
      const label = updateEnvItemLabel(item.key)
      return item.reason === null || item.reason === '' ? label : `${label}：${item.reason}`
    })
)

/** 检查结果旁的主按钮（canDownload=true 时出现） */
const showResultDownload = computed(
  () =>
    authStore.isAdmin &&
    onlineEnabled.value &&
    result.value !== null &&
    result.value.updateAvailable === true &&
    result.value.canDownload === true
)
const showDownloadHint = computed(
  () =>
    authStore.isAdmin &&
    result.value !== null &&
    result.value.updateAvailable === true &&
    result.value.canDownload !== true
)

const downloading = ref(false)

/** 下载并校验（无参数；受理即返回 downloading 态并开始轮询；失败态经 status.error 呈现，不弹窗、不自动重试） */
async function onDownload(): Promise<void> {
  if (downloading.value) return
  downloading.value = true
  try {
    panelStore.setUpdateStatus(await updateDownload())
  } catch (err) {
    if (!(err instanceof ApiError)) return
    if (err.is('PANEL_017')) {
      message.warning(PANEL_UPDATE_ERROR_TEXT.PANEL_017)
      void panelStore.loadUpdateStatus()
      return
    }
    if (err.is('PANEL_016')) {
      message.warning(PANEL_UPDATE_ERROR_TEXT.PANEL_016)
      await panelStore.loadConfig()
    }
    // 其余由拦截器统一提示
  } finally {
    downloading.value = false
  }
}

/** ---- 轮询：downloading / verifying / installing 期间每 2s；页面隐藏暂停；离开清理 ---- */
let pollTimer: number | undefined

function stopPolling(): void {
  if (pollTimer !== undefined) {
    window.clearInterval(pollTimer)
    pollTimer = undefined
  }
}

function startPolling(): void {
  stopPolling()
  pollTimer = window.setInterval(() => {
    if (!document.hidden) void panelStore.loadUpdateStatus(true)
  }, POLL_INTERVAL_MS)
}

function onVisibility(): void {
  if (!document.hidden && polling.value) void panelStore.loadUpdateStatus(true)
}

watch(polling, (on) => {
  if (on) startPolling()
  else stopPolling()
})

/**
 * v1.16 登录后新版本提醒跳转自动下载（PageSpec 5.1「登录后新版本提醒跳转自动下载」表；
 * 前端契约 v1.1 §11.8）：Card 挂载并取得 updateStatus 后消费一次 pendingUpdateAutoDownload 标记
 * （直接打开设置页时标记为 false，行为与既有完全一致）。判定顺序：
 * ① 在线更新未开启（status.onlineUpdate.enabled 或 configDetail.onlineUpdate 非 true）→ 不调用；
 * ② 已有进行中任务（downloading / verifying / installing）或已有就绪暂存版本（staged !== null）→ 不调用；
 * ③ 否则自动调用 updateDownload 一次（等同点击「下载并校验」，复用 2s 轮询与既有错误处理）。
 */
async function maybeAutoDownload(): Promise<void> {
  const auto = panelStore.consumeUpdateAutoDownload()
  if (!auto) return
  if (!updateAutoDownloadAllowed(panelStore.updateStatus, props.detail.onlineUpdate?.enabled)) return
  await onDownload()
}

let unmounted = false

async function initUpdateCard(): Promise<void> {
  await panelStore.loadUpdateStatus()
  if (unmounted) return
  await maybeAutoDownload()
}

onMounted(() => {
  document.addEventListener('visibilitychange', onVisibility)
  void initUpdateCard()
})

onUnmounted(() => {
  unmounted = true
  stopPolling()
  document.removeEventListener('visibilitychange', onVisibility)
})

/** ---- 安装 / 回退强确认框 ---- */
const confirmOpen = ref(false)
const confirmMode = ref<'install' | 'rollback'>('install')

function openConfirm(mode: 'install' | 'rollback'): void {
  confirmMode.value = mode
  confirmOpen.value = true
}

async function onCopySha(): Promise<void> {
  const sha = staged.value?.sha256 ?? ''
  if (sha === '') return
  message.success((await copyText(sha)) ? t('已复制') : t('复制失败，请手动选择文本'))
}

function onRefreshStatus(): void {
  void panelStore.loadUpdateStatus()
}
</script>

<template>
  <n-card :title="t('更新与升级')" data-testid="update-check-card">
    <template #header-extra>
      <n-tag v-if="effectTag !== null" :type="effectTag.tag" size="small" :bordered="false">{{ effectTag.label }}</n-tag>
    </template>

    <div class="switch-row">
      <span>{{ t('启用更新检查') }}</span>
      <n-popconfirm v-if="authStore.isAdmin" @positive-click="onToggle">
        {{ switchTip }}
        <template #trigger>
          <n-switch :value="enabled" />
        </template>
      </n-popconfirm>
      <n-switch v-else :value="enabled" disabled />
    </div>

    <!-- 在线更新开关（v1.14：默认关；与更新检查开关相互独立） -->
    <div class="switch-row">
      <span>{{ t('允许面板内在线更新') }}</span>
      <n-tag v-if="onlineEffectTag !== null" :type="onlineEffectTag.tag" size="small" :bordered="false" class="effect">
        {{ onlineEffectTag.label }}
      </n-tag>
      <n-popconfirm v-if="authStore.isAdmin" @positive-click="onToggleOnline">
        {{ onlineSwitchTip }}
        <template #trigger>
          <n-switch :value="onlineEnabled" />
        </template>
      </n-popconfirm>
      <n-switch v-else :value="onlineEnabled" disabled />
    </div>

    <!-- 仅 admin 且开关开启时可用（api 权限矩阵 + I-P05 双重门控）；readonly 无此按钮（负空间） -->
    <div v-if="authStore.isAdmin" class="actions">
      <n-button :disabled="!enabled" :loading="checking" @click="onCheck">{{ t('检查更新') }}</n-button>
    </div>

    <!-- 内联结果区（过程数据不落库/不落本地存储，PageSpec 第 8 节 #4） -->
    <div v-if="result !== null" class="result">
      <n-tag v-if="result.updateAvailable" type="info" :bordered="false">
        {{ t('有新版本：{version}', { version: result.latestVersion ?? '' }) }}
      </n-tag>
      <n-tag v-else type="success" :bordered="false">{{ t('已是最新') }}</n-tag>
      <span class="checked-at">{{ t('检查于 {time}', { time: checkedAtText }) }}</span>
      <n-button
        v-if="showResultDownload"
        type="primary"
        size="small"
        :loading="downloading"
        :disabled="!canDownloadState"
        @click="onDownload"
      >
        {{ t('下载并校验') }}
      </n-button>
      <span v-else-if="showDownloadHint" class="note">{{ t('开启「允许面板内在线更新」后可在此下载并安装') }}</span>
    </div>

    <!-- 自动回退也未成功（重启等待遮罩探测结论；页面级 NAlert） -->
    <n-alert
      v-if="panelStore.updateRestartFailure !== null"
      type="error"
      class="page-alert"
      closable
      @close="panelStore.setUpdateRestartFailure(null)"
    >
      {{ panelStore.updateRestartFailure }}
    </n-alert>

    <!-- 在线更新区（两角色可见；写按钮 admin 专属） -->
    <div class="section">
      <div class="section-head">
        <span class="section-title">{{ t('在线更新') }}</span>
        <n-button quaternary size="tiny" :loading="panelStore.updateStatusLoading" @click="onRefreshStatus">
          {{ t('刷新状态') }}
        </n-button>
      </div>

      <div v-if="panelStore.updateStatusError && status === null" class="note">
        {{ t('更新状态加载失败，可点击「刷新状态」重试。') }}
      </div>

      <template v-if="status !== null">
        <!-- 环境检查：四项状态行（下载不要求通过；安装 / 回退要求全部满足） -->
        <div class="block">
          <div class="block-title">{{ t('环境检查') }}</div>
          <ul class="env-list">
            <li v-for="item in envItems" :key="item.key" class="env-row">
              <n-tag :type="item.ok ? 'success' : 'error'" size="small" :bordered="false">
                {{ item.ok ? t('通过') : t('不满足') }}
              </n-tag>
              <span class="env-label">{{ updateEnvItemLabel(item.key) }}</span>
              <span v-if="!item.ok && item.reason" class="note">{{ item.reason }}</span>
            </li>
          </ul>
          <p v-if="!envSupported" class="note">
            {{ t('当前环境不支持在面板内安装：可以下载并查看校验结论，安装与回退请在服务器终端完成。') }}
          </p>
        </div>

        <n-descriptions label-placement="left" :column="1" bordered size="small" class="block">
          <n-descriptions-item :label="t('当前版本')">
            <span class="mono">{{ status.currentVersion }}</span>
          </n-descriptions-item>
          <n-descriptions-item :label="t('上一版')">{{ previousText }}</n-descriptions-item>
          <n-descriptions-item :label="t('更新来源')">
            <div class="source">
              <span class="mono">{{ apiBaseUrl }}</span>
              <span class="note">{{ t('下载地址：{url}', { url: downloadSourceText }) }}</span>
            </div>
          </n-descriptions-item>
        </n-descriptions>

        <!-- 任务状态：idle 不显示 -->
        <div v-if="stateDict !== null && status.state !== 'idle'" class="block task">
          <div class="task-head">
            <n-tag :type="stateDict.tag" size="small" :bordered="false">{{ stateDict.label }}</n-tag>
            <span v-if="stateLine !== null" class="task-line" :class="{ failed: status.state === 'failed' }">
              {{ stateLine }}
            </span>
          </div>
          <n-progress
            v-if="progress !== null"
            class="progress"
            type="line"
            :percentage="progress.percent ?? undefined"
            :indeterminate="progress.percent === null"
            :show-indicator="progress.percent !== null"
          />
          <span v-if="progress !== null" class="note">
            {{ progress.total === null ? progress.received : `${progress.received} / ${progress.total}` }}
          </span>
          <!-- 不可回退的数据库变更（PANEL_025 失败态并列出；暂存版本保留供查看） -->
          <ul v-if="status.state === 'failed' && status.migrations !== null && status.migrations.length > 0" class="lines">
            <li v-for="m in status.migrations" :key="m.id">{{ m.id }}（{{ m.kind }}）</li>
          </ul>
        </div>

        <!-- 已下载的版本（无已下载版本时整块不显示） -->
        <div v-if="staged !== null" class="block">
          <div class="block-title">{{ t('已下载的版本') }}</div>
          <n-descriptions label-placement="left" :column="1" bordered size="small">
            <n-descriptions-item :label="t('版本')">
              <span class="mono">{{ staged.version }}</span>
            </n-descriptions-item>
            <n-descriptions-item :label="t('大小')">{{ formatBytes(staged.sizeBytes) }}</n-descriptions-item>
            <n-descriptions-item label="SHA-256">
              <n-tooltip trigger="hover">
                <template #trigger>
                  <span class="mono">{{ shaShort }}</span>
                </template>
                <span class="mono">{{ staged.sha256 }}</span>
              </n-tooltip>
              <n-button quaternary size="tiny" class="copy" @click="onCopySha">{{ t('复制') }}</n-button>
            </n-descriptions-item>
            <n-descriptions-item :label="t('校验时间')">{{ formatDateTime(staged.verifiedAt) }}</n-descriptions-item>
            <n-descriptions-item :label="t('校验结论')">
              <div class="checks">
                <n-tag v-for="c in stagedChecks" :key="c.key" :type="c.ok ? 'success' : 'error'" size="small" :bordered="false">
                  {{ c.label }}
                </n-tag>
              </div>
            </n-descriptions-item>
          </n-descriptions>
        </div>

        <!-- 最近一次结果 -->
        <div class="block">
          <div class="block-title">{{ t('最近一次结果') }}</div>
          <span class="result-line" :class="`tone-${lastResult.tone}`">{{ lastResult.text }}</span>
        </div>

        <!-- 按钮（admin；开关开启时）：下载并校验 / 安装并重启 / 回退到上一版 -->
        <template v-if="authStore.isAdmin">
          <div v-if="onlineEnabled" class="actions">
            <n-button
              v-if="canDownloadState && !showResultDownload"
              :loading="downloading"
              @click="onDownload"
            >
              {{ t('下载并校验') }}
            </n-button>
            <n-button type="primary" :disabled="!installable" @click="openConfirm('install')">
              {{ t('安装并重启') }}
            </n-button>
            <n-button :disabled="!canRollback" @click="openConfirm('rollback')">
              {{ t('回退到上一版') }}
            </n-button>
          </div>
          <ul v-if="envProblems.length > 0 && (canDownloadState || staged !== null)" class="lines note">
            <li v-for="(line, i) in envProblems" :key="i">{{ line }}</li>
          </ul>
          <p v-if="!onlineEnabled" class="note">{{ t('开启「允许面板内在线更新」后可在此下载、安装或回退更新。') }}</p>
        </template>
      </template>
    </div>

    <UpdateConfirmModal v-model:show="confirmOpen" :mode="confirmMode" :status="status" @refresh="onRefreshStatus" />
  </n-card>
</template>

<style scoped>
.switch-row {
  display: flex;
  align-items: center;
  gap: 16px;
}
.switch-row + .switch-row {
  margin-top: 10px;
}
.effect {
  margin-right: -4px;
}
.actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  margin-top: 12px;
}
.result {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 12px;
}
.checked-at {
  font-size: 12px;
  opacity: 0.65;
}
.page-alert {
  margin-top: 12px;
}
.section {
  margin-top: 16px;
  padding-top: 14px;
  border-top: 1px solid var(--dg-line);
}
.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}
.section-title {
  font-weight: 600;
}
.block {
  margin-bottom: 12px;
}
.block-title {
  margin-bottom: 6px;
  font-size: 13px;
  opacity: 0.75;
}
.env-list,
.lines {
  margin: 0;
  padding: 0;
  list-style: none;
}
.env-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  line-height: 1.9;
}
.lines {
  margin-top: 6px;
  padding-left: 18px;
  list-style: disc;
}
.task-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}
.task-line.failed {
  color: var(--dg-stop);
}
.progress {
  max-width: 420px;
  margin-top: 8px;
}
.checks {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.copy {
  margin-left: 8px;
}
.source {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.result-line.tone-success {
  color: var(--dg-run);
}
.result-line.tone-warning {
  color: var(--dg-warn);
}
.result-line.tone-error {
  color: var(--dg-stop);
}
.note {
  font-size: 12px;
  opacity: 0.65;
}
.mono {
  font-family: var(--dg-font-mono);
}
</style>
