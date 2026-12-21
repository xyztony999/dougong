<script setup lang="ts">
/**
 * 「PHP 版本」页签（PageSpec env-mgmt v1.9 4.2.11；仅 php_fpm；api v1.11 D-33~D-35）。
 * 版本清单（面板轨道 ∪ 发行版自带 ∪ 实况检出的轨道外版本）：
 *   版本（+ 非面板轨道 / 默认 Tag）/ 状态 / 服务 / 使用情况 / 操作。
 * 操作列（admin）：未装可安装 →「安装」（点击即发起，无确认弹层）；已装且 inTrack →「升级」；
 * 已装 →「卸载」强确认 NModal（ENV_015 三分支弹层内呈现、弹层不关闭不刷新）；
 * 行有在途任务 → 「查看任务」；全部版本共用 env_type 互斥，任一在途时其余操作禁用。
 * 只读角色：清单、服务态、在用标记、在途横幅与「查看任务」同等可见；安装 / 升级 / 卸载
 * 按钮与卸载确认弹层不渲染（负空间，ADR-018）。
 * 轮询：在途任务存在 → 5s 轮询 envPhpVersions 终态即停；终态 → 重拉 envPhpVersions +
 * emit changed 由父级重拉 envList。
 */
import { computed, h, onMounted, onUnmounted, ref } from 'vue'
import { NButton, NTag, useMessage } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { envPhpInstall, envPhpUninstall, envPhpVersions, envTaskDetail } from '@/api/env'
import { ApiError } from '@/api/http'
import { useAuthStore } from '@/stores/auth'
import { useEnvStore } from '@/stores/env'
import type { EnvPhpVersionItem, EnvPhpVersionsData, EnvTaskDetail } from '@/types/env'
import { ENV_TASK_ACTION, ENV_TASK_STATUS, dictItem } from '@/types/enums'
import { t } from '@/i18n'

const emit = defineEmits<{
  (e: 'view-task', taskId: number): void
  (e: 'changed'): void
}>()

const authStore = useAuthStore()
const store = useEnvStore()
const message = useMessage()

const data = ref<EnvPhpVersionsData | null>(null)
const loading = ref(false)
const loadError = ref(false)
const actingVersion = ref<string | null>(null)
const taskDetail = ref<EnvTaskDetail | null>(null)
let pollTimer: ReturnType<typeof setInterval> | null = null
let prevRunningId: number | null = null
let prevTargetVersion: string | null = null

const versions = computed(() => data.value?.versions ?? [])

/** 任意版本在途（或环境列表报告 php_fpm 有在途）→ 全部版本操作禁用（env_type 粒度互斥） */
const anyRunning = computed(
  () =>
    versions.value.some((v) => v.runningTaskId !== null) ||
    store.items.some((item) => item.envType === 'php_fpm' && item.runningTaskId !== null)
)

/** 在途任务归属行（有 targetVersion 时只匹配该版本；否则归到 runningTaskId 所在行） */
function isTargetRow(row: EnvPhpVersionItem): boolean {
  if (row.runningTaskId === null) return false
  const target = taskDetail.value?.targetVersion ?? prevTargetVersion
  if (target !== null && target !== '') return target === row.version
  return true
}

function stopPoll(): void {
  if (pollTimer !== null) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

function syncPoll(): void {
  const running = versions.value.find((v) => v.runningTaskId !== null) ?? null
  if (running === null) {
    stopPoll()
    return
  }
  if (pollTimer !== null) return
  pollTimer = setInterval(() => {
    void refreshTask(running.runningTaskId ?? 0)
    void loadVersions(true)
  }, 5000)
}

async function refreshTask(taskId: number | null): Promise<void> {
  if (taskId === null || taskId <= 0) return
  try {
    const detail = await envTaskDetail(taskId)
    taskDetail.value = detail
    if (detail.targetVersion !== null) prevTargetVersion = detail.targetVersion
  } catch {
    // 任务详情拿不到不阻断版本清单；横幅仍以 runningTaskId 呈现
  }
}

async function loadVersions(background = false): Promise<void> {
  if (!background) {
    loading.value = true
    loadError.value = false
  }
  try {
    const next = await envPhpVersions()
    data.value = next
    loadError.value = false
    const running = next.versions.find((v) => v.runningTaskId !== null) ?? null
    const runningId = running?.runningTaskId ?? null
    if (running !== null && runningId !== null) {
      if (runningId !== prevRunningId) {
        prevTargetVersion = null
        taskDetail.value = null
        void refreshTask(runningId)
      } else if (taskDetail.value !== null) {
        void refreshTask(runningId)
      }
      prevRunningId = runningId
    } else {
      const hadRunning = prevRunningId !== null
      prevRunningId = null
      if (hadRunning) {
        // 终态跃迁：重拉版本清单与 envList（默认版本 / 已装版本集合变化）
        emit('changed')
        taskDetail.value = null
        prevTargetVersion = null
      }
    }
  } catch {
    if (!background) {
      loadError.value = true
      data.value = null
    }
    stopPoll()
  } finally {
    if (!background) loading.value = false
    syncPoll()
  }
}

function blockReason(block: EnvPhpVersionItem['installBlock']): string {
  if (block === 'out_of_track') return t('非面板轨道，不支持安装')
  if (block === 'unsupported_distro') return t('该系统暂不支持多版本 PHP')
  if (block === 'unsupported_version') return t('该版本不在面板支持范围')
  return ''
}

function serviceText(row: EnvPhpVersionItem): string {
  if (row.installed !== true) return '—'
  if (row.serviceRunning === null) return t('未知')
  const run = row.serviceRunning ? t('运行中') : t('已停止')
  const en = row.serviceEnabled === true ? t('自启开') : row.serviceEnabled === false ? t('自公关') : t('未知')
  return `${run} · ${en}`
}

function handleActionError(e: unknown): void {
  if (!(e instanceof ApiError)) return
  if (e.is('ENV_003')) {
    message.error(t('该环境已有任务进行中'))
    const taskId = (e.data as Record<string, unknown> | null)?.taskId
    if (typeof taskId === 'number') emit('view-task', taskId)
    return
  }
  if (e.is('ENV_014')) {
    const reason = (e.data as Record<string, unknown> | null)?.reason
    if (reason === 'out_of_track') message.error(t('该版本非面板轨道，不支持安装或升级'))
    else if (reason === 'unsupported_distro') message.error(t('该系统暂不支持多版本 PHP'))
    else message.error(t('该版本不在面板支持范围'))
    return
  }
  if (e.is('ENV_001')) {
    message.error(t('包管理器不可用'))
    return
  }
  if (e.is('ENV_004')) {
    message.error(t('环境未安装'))
    void loadVersions()
    return
  }
  message.error(e.message)
}

async function onInstall(row: EnvPhpVersionItem): Promise<void> {
  if (!authStore.isAdmin || actingVersion.value !== null || anyRunning.value) return
  if (!row.installable && row.installed !== true) return
  actingVersion.value = row.version
  try {
    const res = await envPhpInstall(row.version)
    message.success(
      res.action === 'upgrade'
        ? t('已发起升级 PHP {version}', { version: row.version })
        : t('已发起安装 PHP {version}', { version: row.version })
    )
    await loadVersions()
    emit('changed')
  } catch (e) {
    handleActionError(e)
  } finally {
    actingVersion.value = null
  }
}

/** ---- 卸载强确认（NModal；ENV_015 守卫拒绝在弹层内呈现、不关闭不刷新） ---- */

const uninstallRow = ref<EnvPhpVersionItem | null>(null)
const uninstallShow = computed({
  get: () => uninstallRow.value !== null,
  set: (v: boolean) => {
    if (!v) uninstallRow.value = null
  }
})
const uninstalling = ref(false)
const guardReason = ref<'' | 'in_use' | 'usage_unknown' | 'last_installed' | 'other'>('')
const guardSites = ref<string[]>([])
const guardText = ref('')

function openUninstall(row: EnvPhpVersionItem): void {
  if (!authStore.isAdmin || anyRunning.value) return
  guardReason.value = ''
  guardSites.value = []
  guardText.value = ''
  uninstalling.value = false
  uninstallRow.value = row
}

async function confirmUninstall(): Promise<void> {
  const row = uninstallRow.value
  if (row === null || uninstalling.value) return
  uninstalling.value = true
  guardReason.value = ''
  guardSites.value = []
  guardText.value = ''
  try {
    await envPhpUninstall(row.version)
    message.success(t('已发起卸载 PHP {version}', { version: row.version }))
    uninstallRow.value = null
    await loadVersions()
    emit('changed')
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('ENV_015')) {
        const payload = (e.data as Record<string, unknown> | null) ?? {}
        const reason = payload.reason
        if (reason === 'in_use') {
          guardReason.value = 'in_use'
          const sites = payload.sites
          guardSites.value = Array.isArray(sites)
            ? sites.filter((s): s is string => typeof s === 'string')
            : []
        } else if (reason === 'usage_unknown') {
          guardReason.value = 'usage_unknown'
        } else if (reason === 'last_installed') {
          guardReason.value = 'last_installed'
        } else {
          guardReason.value = 'other'
          guardText.value = e.message
        }
        return
      }
      if (e.is('ENV_003')) {
        message.error(t('该环境已有任务进行中'))
        const taskId = (e.data as Record<string, unknown> | null)?.taskId
        uninstallRow.value = null
        if (typeof taskId === 'number') emit('view-task', taskId)
        return
      }
      if (e.is('ENV_004')) {
        message.error(t('环境未安装'))
        uninstallRow.value = null
        await loadVersions()
        return
      }
      if (e.is('ENV_001')) {
        message.error(t('包管理器不可用'))
        return
      }
      guardReason.value = 'other'
      guardText.value = e.message
      return
    }
    guardReason.value = 'other'
    guardText.value = t('操作失败')
  } finally {
    uninstalling.value = false
  }
}

const MONO = { fontFamily: 'var(--dg-font-mono)' }
const ROW_ACTIONS = { display: 'flex', flexWrap: 'wrap', gap: '8px', alignItems: 'center' } as const

function tagOf(type: 'default' | 'success' | 'warning' | 'info' | 'error', label: string) {
  return h(NTag, { type, size: 'small', bordered: false }, { default: () => label })
}

const columns = computed<DataTableColumns<EnvPhpVersionItem>>(() => {
  const cols: DataTableColumns<EnvPhpVersionItem> = [
    {
      title: t('版本'),
      key: 'version',
      width: 190,
      render: (row) => {
        const kids = [h('span', { style: MONO }, row.version)]
        if (!row.inTrack) kids.push(tagOf('default', t('非面板轨道')))
        if (row.isDefault) kids.push(tagOf('info', t('默认')))
        return h('span', { class: 'ver-cell' }, kids)
      }
    },
    {
      title: t('状态'),
      key: 'installed',
      width: 110,
      render: (row) => {
        if (row.installed === true) return tagOf('success', t('已安装'))
        if (row.installed === false) return tagOf('default', t('未安装'))
        return tagOf('warning', t('探测不可用'))
      }
    },
    {
      title: t('服务'),
      key: 'service',
      width: 160,
      render: (row) => serviceText(row)
    },
    {
      title: t('使用情况'),
      key: 'inUse',
      width: 130,
      render: (row) => {
        if (row.inUseBySites === true) return tagOf('warning', t('有站点在用'))
        if (row.inUseBySites === false) return t('未被站点使用')
        return tagOf('default', t('使用情况未知'))
      }
    },
    {
      title: t('操作'),
      key: 'actions',
      width: 200,
      render: (row) => {
        if (row.runningTaskId !== null && isTargetRow(row)) {
          return h(
            NButton,
            {
              size: 'small',
              text: true,
              type: 'primary',
              onClick: () => emit('view-task', row.runningTaskId as number)
            },
            { default: () => t('查看任务') }
          )
        }
        if (!authStore.isAdmin) return '—'
        const locked = anyRunning.value || actingVersion.value !== null || uninstalling.value
        const buttons = []
        if (row.installed === false) {
          if (row.installable) {
            buttons.push(
              h(
                NButton,
                {
                  size: 'small',
                  type: 'primary',
                  disabled: locked,
                  title: locked ? t('该环境已有任务进行中') : undefined,
                  loading: actingVersion.value === row.version,
                  onClick: () => void onInstall(row)
                },
                { default: () => t('安装') }
              )
            )
          } else {
            buttons.push(
              h(
                NButton,
                {
                  size: 'small',
                  disabled: true,
                  title: blockReason(row.installBlock)
                },
                { default: () => t('安装') }
              )
            )
          }
        } else if (row.installed === true) {
          if (row.inTrack) {
            buttons.push(
              h(
                NButton,
                {
                  size: 'small',
                  disabled: locked,
                  title: locked ? t('该环境已有任务进行中') : undefined,
                  loading: actingVersion.value === row.version,
                  onClick: () => void onInstall(row)
                },
                { default: () => t('升级') }
              )
            )
          }
          buttons.push(
            h(
              NButton,
              {
                size: 'small',
                type: 'error',
                ghost: true,
                disabled: locked,
                title: locked ? t('该环境已有任务进行中') : undefined,
                onClick: () => openUninstall(row)
              },
              { default: () => t('卸载') }
            )
          )
        }
        if (buttons.length === 0) return '—'
        return h('div', { style: ROW_ACTIONS }, buttons)
      }
    }
  ]
  return cols
})

const runningBanner = computed(() => {
  const running = versions.value.find((v) => v.runningTaskId !== null)
  if (running === undefined) return null
  const detail = taskDetail.value
  const action = detail !== null ? dictItem(ENV_TASK_ACTION, detail.action).label : ''
  const status = detail !== null ? dictItem(ENV_TASK_STATUS, detail.status).label : ''
  return {
    taskId: running.runningTaskId as number,
    version: detail?.targetVersion ?? running.version,
    action,
    status
  }
})

const guardSitesText = computed(() => guardSites.value.join(t('、')))

onMounted(() => {
  void loadVersions()
})

onUnmounted(() => {
  stopPoll()
})
</script>

<template>
  <div class="php-versions">
    <!-- supported=false（unsupported_distro）如实标注 -->
    <n-alert
      v-if="data !== null && data.supported === false && data.supportedReason !== 'channel_unavailable'"
      type="info"
      :closable="false"
    >
      {{ t('该系统暂不支持多版本 PHP，面板将使用发行版自带 PHP-FPM') }}
    </n-alert>
    <!-- 通道不可用（ENV_001 同文案） -->
    <n-alert
      v-if="data !== null && data.channel.available === false"
      type="warning"
      :closable="false"
    >
      {{ t('包管理器不可用（未检出 apt/dnf/yum）——无法安装/卸载') }}
    </n-alert>

    <!-- 在途任务横幅（版本 + 动作 + 状态 + 查看任务；5s 轮询终态即停） -->
    <n-alert v-if="runningBanner !== null" type="info" :closable="false" class="banner">
      <div class="banner-line">
        <span>
          {{
            t('PHP {version}：{action} {status}', {
              version: runningBanner.version,
              action: runningBanner.action,
              status: runningBanner.status
            })
          }}
        </span>
        <n-button
          size="tiny"
          type="primary"
          @click="emit('view-task', runningBanner.taskId)"
        >
          {{ t('查看任务') }}
        </n-button>
      </div>
    </n-alert>

    <n-alert v-if="loadError" type="error" :title="t('PHP 版本清单加载失败')">
      <n-button size="tiny" :loading="loading" @click="loadVersions()">{{ t('重试') }}</n-button>
    </n-alert>

    <n-spin v-else :show="loading && data === null">
      <n-data-table
        :columns="columns"
        :data="versions"
        :loading="loading"
        :row-key="(row: EnvPhpVersionItem) => row.version"
        :bordered="false"
        size="small"
      >
        <template #empty>
          <n-empty v-if="!loading" :description="t('没有可显示的 PHP 版本')" size="small" />
        </template>
      </n-data-table>
    </n-spin>

    <!-- 卸载强确认弹窗（admin） -->
    <n-modal
      v-model:show="uninstallShow"
      preset="card"
      :title="t('卸载 PHP {version}', { version: uninstallRow?.version ?? '' })"
      style="width: 520px"
      :mask-closable="false"
      :closable="!uninstalling"
      :close-on-esc="!uninstalling"
    >
      <div v-if="uninstallRow !== null" class="uninstall-body">
        <n-alert type="warning" :bordered="false" :closable="false">
          {{
            t('将卸载 PHP {version} 及其已安装的扩展包，卸载后不可恢复；该版本的配置文件（pool.d）保留在服务器上', {
              version: uninstallRow.version
            })
          }}
        </n-alert>
        <n-alert
          v-if="uninstallRow.serviceRunning === true"
          type="warning"
          :bordered="false"
          :closable="false"
        >
          {{ t('该版本上的站点服务将立即中断') }}
        </n-alert>

        <n-alert v-if="guardReason === 'in_use'" type="error" :bordered="false">
          <div>
            {{
              t('以下站点仍在使用 PHP {version}，请先切换这些站点的 PHP 版本：{sites}', {
                version: uninstallRow.version,
                sites: guardSitesText
              })
            }}
          </div>
          <div class="guard-link">
            <router-link to="/sites">{{ t('到网站管理切换这些站点的 PHP 版本') }}</router-link>
          </div>
        </n-alert>
        <n-alert v-else-if="guardReason === 'usage_unknown'" type="error" :bordered="false">
          {{ t('暂时无法确认该版本是否仍被站点使用，请稍后重试或到网站管理确认') }}
        </n-alert>
        <n-alert v-else-if="guardReason === 'last_installed'" type="error" :bordered="false">
          {{ t('至少保留一个 PHP 版本；如需移除 PHP-FPM 请使用环境卸载') }}
        </n-alert>
        <n-alert v-else-if="guardReason === 'other'" type="error" :bordered="false">
          {{ guardText || t('卸载 PHP 版本失败') }}
        </n-alert>
      </div>
      <template #footer>
        <n-space justify="end">
          <n-button :disabled="uninstalling" @click="uninstallRow = null">{{ t('取消') }}</n-button>
          <n-button
            type="error"
            :loading="uninstalling"
            :disabled="uninstalling || uninstallRow === null"
            @click="confirmUninstall"
          >
            {{ t('卸载 PHP {version}', { version: uninstallRow?.version ?? '' }) }}
          </n-button>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>

<style scoped>
.php-versions {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.banner {
  border-radius: 8px;
}
.banner-line {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.ver-cell {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}
.uninstall-body {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.guard-link {
  margin-top: 6px;
}
</style>
