<script setup lang="ts">
/**
 * 登录防护页签（PageSpec admin 4.3 / readonly 4.3；api §4.3）：
 * 进入页签依次调用 fail2ban/status、jail/get、ban/list、fail2ban/logs；
 * 未安装态 + 安装（异步任务 security_task）进度轮询；状态卡片 + 服务操作（admin，两步强确认）；
 * jail 概览 + sshd jail 参数表单（JailForm）+ 封禁列表（BanTable）+ 日志（Fail2banLogs）。
 * readonly 负空间：无「安装 fail2ban」按钮、无服务操作按钮、无安装进度区轮询；jail 参数只读展示。
 */
import { computed, h, onMounted, ref, watch } from 'vue'
import { NButton, NTag, NTooltip } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import {
  securityFail2banDisable,
  securityFail2banEnable,
  securityFail2banInstall,
  securityFail2banRestart,
  securityFail2banStart,
  securityFail2banStop
} from '@/api/security'
import { t, translatedRecord } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { useSecurityStore } from '@/stores/security'
import type {
  Fail2banInstallResult,
  Fail2banJailSummary,
  Fail2banServiceResult,
  SecurityConfirmFields
} from '@/types/security'
import { formatDateTime } from '@/utils/format'
import {
  activeStateTag,
  enabledStateTag,
  installedTag,
  jailEnabledTag,
  textOrDash
} from '../securityMeta'
import { useSecurityAction } from '../useSecurityAction'
import DangerConfirmModal from '../components/DangerConfirmModal.vue'
import Fail2banLogs from '../components/Fail2banLogs.vue'
import JailForm from '../components/JailForm.vue'
import BanTable from '../components/BanTable.vue'

const emit = defineEmits<{
  gotoTasks: [taskId: number | null]
}>()

const store = useSecurityStore()
const authStore = useAuthStore()
const canManage = computed(() => authStore.can('security.manage'))
const action = useSecurityAction()

const unsupported = computed(
  () => store.platformUnsupported || store.f2bStatusError?.code === 'SEC_002'
)

const status = computed(() => store.f2bStatus)
const installed = computed(() => store.f2bStatus?.installed === true)
const unit = computed(() => store.f2bStatus?.unit ?? null)
const jails = computed<Fail2banJailSummary[]>(() => store.f2bStatus?.jails ?? [])

const activeView = computed(() => activeStateTag(unit.value?.activeState ?? null))
const enabledView = computed(() => enabledStateTag(unit.value?.enabledState ?? null))
const installedView = computed(() => installedTag(installed.value))

/* ---------------- 加载 ---------------- */

function loadAll(): void {
  void store.loadFail2banStatus()
  void store.loadJail()
  void store.loadBans()
  void store.loadLogs(store.logLines)
}

onMounted(() => {
  loadAll()
})

/* ---------------- 安装 fail2ban（异步任务） ---------------- */

const installTaskId = ref<number | null>(null)
const installFailed = ref(false)
const installError = ref<string | null>(null)

const installProgressText = computed(() => {
  const id = installTaskId.value
  if (id === null) return ''
  const st = store.inFlightStatus
  if (st === 'pending') return t('安装任务已排队（任务 #{taskId}）', { taskId: id })
  return t('正在安装 fail2ban（任务 #{taskId}）…', { taskId: id })
})

function runInstall(): void {
  installFailed.value = false
  installError.value = null
  void action.runWrite<Fail2banInstallResult>({
    title: t('确认安装 fail2ban'),
    submit: (confirmDanger) => securityFail2banInstall(confirmDanger ? { confirmDanger: true } : {}),
    onSuccess: async (res) => {
      if (res.alreadyInstalled) {
        action.message.info(t('fail2ban 已安装'))
        await store.loadFail2banStatus()
        return
      }
      if (res.taskId !== null) {
        action.message.success(t('已创建安装任务 #{taskId}', { taskId: res.taskId }))
        installTaskId.value = res.taskId
        store.startPoll(res.taskId)
        await store.loadInFlight()
      }
    },
    refresh: async () => {
      await store.loadFail2banStatus()
    },
    onInFlightTask: (taskId) => {
      emit('gotoTasks', taskId)
    }
  })
}

watch(
  () => store.lastTerminal,
  (ev) => {
    if (ev === null || ev.action !== 'fail2ban_install') return
    if (installTaskId.value === ev.taskId) {
      if (ev.status === 'succeeded') {
        action.message.success(t('fail2ban 安装成功'))
        installFailed.value = false
        installError.value = null
      } else {
        installFailed.value = true
        installError.value = ev.error ?? t('fail2ban 安装失败')
      }
      installTaskId.value = null
    }
    // 终态后重拉本页签关联数据
    void store.loadFail2banStatus()
    void store.loadJail()
    void store.loadBans()
    void store.loadLogs(store.logLines)
  }
)

/* ---------------- 服务操作（admin，两步强确认） ---------------- */

type ServiceOp = 'start' | 'stop' | 'restart' | 'enable' | 'disable'

const SERVICE_FN: Record<
  ServiceOp,
  (body: SecurityConfirmFields) => Promise<Fail2banServiceResult>
> = {
  start: securityFail2banStart,
  stop: securityFail2banStop,
  restart: securityFail2banRestart,
  enable: securityFail2banEnable,
  disable: securityFail2banDisable
}

const SERVICE_TITLE = translatedRecord<Record<ServiceOp, string>>({
  start: '确认启动',
  stop: '确认停止',
  restart: '确认重启',
  enable: '确认开启开机自启',
  disable: '确认关闭开机自启'
})

const SERVICE_DONE = translatedRecord<Record<ServiceOp, string>>({
  start: 'fail2ban 已启动',
  stop: 'fail2ban 已停止',
  restart: 'fail2ban 已重启',
  enable: '已开启开机自启',
  disable: '已关闭开机自启'
})

const SERVICE_DISABLED_HINT = translatedRecord<Record<ServiceOp, string>>({
  start: '服务已在运行',
  stop: '服务已停止',
  restart: '服务未在运行',
  enable: '已开启开机自启',
  disable: '未开启开机自启'
})

function canOperate(op: ServiceOp): boolean {
  if (!installed.value) return false
  const a = unit.value?.activeState ?? null
  const e = unit.value?.enabledState ?? null
  switch (op) {
    case 'start':
      return a !== 'active'
    case 'stop':
      return a === 'active'
    case 'restart':
      return a === 'active' || a === 'failed'
    case 'enable':
      return e !== 'enabled'
    case 'disable':
      return e === 'enabled'
  }
}

const SERVICE_OPS: readonly ServiceOp[] = ['start', 'stop', 'restart', 'enable', 'disable']

const SERVICE_BUTTON_LABEL = translatedRecord<Record<ServiceOp, string>>({
  start: '启动',
  stop: '停止',
  restart: '重启',
  enable: '开启开机自启',
  disable: '关闭开机自启'
})

function serviceOpLabel(op: ServiceOp): string {
  return SERVICE_BUTTON_LABEL[op]
}

function onServiceOp(op: ServiceOp): void {
  if (!canOperate(op)) return
  const fn = SERVICE_FN[op]
  void action.runWrite<Fail2banServiceResult>({
    title: SERVICE_TITLE[op],
    submit: (confirmDanger) => fn(confirmDanger ? { confirmDanger: true } : {}),
    onSuccess: async (res) => {
      action.message.success(SERVICE_DONE[op])
      void res
      await store.loadFail2banStatus()
      await store.loadBans()
    },
    refresh: async () => {
      await store.loadFail2banStatus()
      await store.loadBans()
    }
  })
}

/* ---------------- jail 概览表 ---------------- */

const jailColumns = computed<DataTableColumns<Fail2banJailSummary>>(() => [
  { title: t('名称'), key: 'name', render: (row) => h('span', { class: 'sec-mono' }, row.name) },
  {
    title: t('已启用'),
    key: 'enabled',
    width: 120,
    render: (row) => {
      const view = jailEnabledTag(row.enabled)
      if (view === null) return '—'
      return h(NTag, { size: 'small', type: view.tag }, { default: () => view.label })
    }
  },
  {
    title: t('当前封禁数'),
    key: 'bannedCount',
    width: 120,
    render: (row) => (row.bannedCount === null ? '—' : String(row.bannedCount))
  }
])
</script>

<template>
  <div class="sec-tab-body">
    <n-result
      v-if="unsupported"
      status="error"
      :title="t('当前环境不支持该功能')"
      :description="store.platformReason ?? t('仅支持 Linux + systemd 环境')"
    />

    <template v-else>
      <!-- 状态卡片 -->
      <n-card :title="t('fail2ban 服务')" size="small">
        <template #header-extra>
          <n-button size="small" :loading="store.f2bStatusLoading" @click="loadAll">
            {{ t('刷新') }}
          </n-button>
        </template>

        <n-alert v-if="store.f2bStatusError !== null" type="error">
          {{ store.f2bStatusError.message }}
          <span class="sec-alert-action">
            <n-button size="small" @click="loadAll">{{ t('重试') }}</n-button>
          </span>
        </n-alert>

        <n-spin v-else :show="store.f2bStatusLoading">
          <template v-if="status !== null">
            <!-- 未安装态 -->
            <template v-if="!status.installed">
              <n-alert type="info" :show-icon="true">
                {{ t('fail2ban 还没有安装。安装后可以自动封禁反复尝试 SSH 登录的 IP。') }}
              </n-alert>
              <div v-if="canManage" class="sec-install-bar">
                <n-button
                  type="primary"
                  :loading="action.submitting.value"
                  :disabled="action.submitting.value"
                  @click="runInstall"
                >
                  {{ t('安装 fail2ban') }}
                </n-button>
              </div>

              <!-- 安装进度区（admin） -->
              <template v-if="canManage && installTaskId !== null">
                <n-alert type="info" :show-icon="true" class="sec-block-top">
                  <n-spin size="small" class="sec-inline-spin" />
                  {{ installProgressText }}
                  <span v-if="store.pollFailed" class="sec-alert-action">
                    <n-button size="small" @click="store.retryPoll()">{{ t('任务状态刷新失败，点击重试') }}</n-button>
                  </span>
                </n-alert>
              </template>
              <template v-if="canManage && installFailed">
                <n-alert type="error" :title="t('fail2ban 安装失败')" class="sec-block-top">
                  {{ installError }}
                  <span class="sec-alert-action">
                    <n-button size="small" :loading="action.submitting.value" @click="runInstall">
                      {{ t('重新安装') }}
                    </n-button>
                  </span>
                </n-alert>
              </template>
            </template>

            <!-- 已安装：服务信息 -->
            <template v-else>
              <n-descriptions :column="2" label-placement="left" size="small" bordered>
                <n-descriptions-item :label="t('安装状态')">
                  <n-tag size="small" :type="installedView.tag">{{ installedView.label }}</n-tag>
                </n-descriptions-item>
                <n-descriptions-item :label="t('版本')">
                  <span class="sec-mono">{{ textOrDash(status.version) }}</span>
                </n-descriptions-item>
                <n-descriptions-item :label="t('服务单元')">
                  <span class="sec-mono">{{ textOrDash(unit?.unitName ?? null) }}</span>
                </n-descriptions-item>
                <n-descriptions-item :label="t('运行状态')">
                  <n-tag size="small" :type="activeView.tag">{{ activeView.label }}</n-tag>
                  <span class="sec-muted sec-inline-gap">{{ textOrDash(unit?.subState ?? null) }}</span>
                </n-descriptions-item>
                <n-descriptions-item :label="t('开机自启')">
                  <n-tag size="small" :type="enabledView.tag">{{ enabledView.label }}</n-tag>
                </n-descriptions-item>
                <n-descriptions-item :label="t('投影时刻')">
                  {{ formatDateTime(status.generatedAt) }}
                </n-descriptions-item>
              </n-descriptions>

              <!-- 服务操作按钮（admin） -->
              <n-space v-if="canManage" class="sec-block-top" :wrap="true">
                <n-tooltip
                  v-for="op in SERVICE_OPS"
                  :key="op"
                  :disabled="canOperate(op)"
                  trigger="hover"
                >
                  <template #trigger>
                    <n-button
                      size="small"
                      :disabled="!canOperate(op) || action.submitting.value"
                      :loading="action.submitting.value"
                      @click="onServiceOp(op)"
                    >
                      {{ serviceOpLabel(op) }}
                    </n-button>
                  </template>
                  {{ SERVICE_DISABLED_HINT[op] }}
                </n-tooltip>
              </n-space>
            </template>
          </template>
        </n-spin>
      </n-card>

      <!-- jail 概览 -->
      <n-card :title="t('jail 概览')" size="small">
        <n-alert v-if="status !== null && !status.jailsAvailable" type="warning" :show-icon="true">
          {{ status.jailsReason ?? t('暂时无法读取 jail 列表') }}
        </n-alert>
        <template v-else-if="status !== null">
          <n-data-table
            v-if="jails.length > 0"
            size="small"
            :columns="jailColumns"
            :data="jails"
            :loading="store.f2bStatusLoading"
            :bordered="false"
          />
          <n-empty v-else size="small" :description="t('暂无 fail2ban jail。')" />
        </template>
      </n-card>

      <!-- sshd jail 参数（admin 表单 / readonly 只读展示） -->
      <JailForm />

      <!-- 封禁列表与解封 -->
      <BanTable />

      <!-- 运行日志 -->
      <Fail2banLogs />
    </template>

    <DangerConfirmModal
      :state="action.confirmState"
      @confirm="action.confirmExecute"
      @cancel="action.cancelConfirm"
      @after-leave="action.resetConfirmState"
    />
  </div>
</template>

<style scoped>
.sec-tab-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.sec-block-top {
  margin-top: 12px;
}
.sec-install-bar {
  margin-top: 12px;
}
.sec-inline-spin {
  margin-right: 8px;
}
.sec-inline-gap {
  margin-left: 8px;
}
.sec-muted {
  color: var(--dg-text-3);
  font-size: 12px;
}
.sec-mono {
  font-family: var(--dg-font-mono);
}
</style>
