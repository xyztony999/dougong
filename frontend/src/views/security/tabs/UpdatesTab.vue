<script setup lang="ts">
/**
 * 安全更新页签（PageSpec admin 4.7 / readonly 4.7；api §4.6）：
 * 进入页签调 securityUpdateList()（只读本机索引，不联网）；顶部信息（manager Tag / checkedAt / 统计 / 静态提示）；
 * 安全更新表格（admin 带选择列）；admin：「刷新软件源索引」（两步强确认，响应整体替换列表）+
 * 「安装所选（k）」/「安装全部安全更新」（两步强确认 → 创建异步任务 → 切到任务记录并打开该任务详情并轮询）。
 * readonly 负空间：无选择列、无刷新索引/安装按钮，只读列表与统计、静态提示。
 */
import { computed, h, onMounted, ref, watch } from 'vue'
import { NTag } from 'naive-ui'
import type { DataTableColumns, DataTableRowKey } from 'naive-ui'
import { securityUpdateInstall, securityUpdateRefresh } from '@/api/security'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { useSecurityStore } from '@/stores/security'
import type {
  SecurityUpdateListData,
  SecurityUpdatePackage,
  UpdateInstallRequest,
  UpdateInstallResult
} from '@/types/security'
import { SECURITY_PACKAGE_MANAGER_LABEL } from '@/types/security'
import { formatDateTime } from '@/utils/format'
import { textOrDash } from '../securityMeta'
import { useSecurityAction } from '../useSecurityAction'
import DangerConfirmModal from '../components/DangerConfirmModal.vue'

const emit = defineEmits<{
  gotoTask: [taskId: number | null]
}>()

const store = useSecurityStore()
const authStore = useAuthStore()
const canManage = computed(() => authStore.can('security.manage'))
const action = useSecurityAction()

const unsupported = computed(
  () => store.platformUnsupported || store.updateError?.code === 'SEC_002'
)
const channelUnavailable = computed(() => store.updateError?.code === 'SEC_036')
const queryFailed = computed(() => store.updateError?.code === 'SEC_037')

const list = computed(() => store.updateList)
const packages = computed<SecurityUpdatePackage[]>(() => store.updateList?.securityUpdates ?? [])
const inFlight = computed(() => store.inFlightTaskId !== null)
const busy = computed(() => action.submitting.value || store.updateLoading)

const selectedNames = ref<string[]>([])

const managerLabel = computed(() => {
  const m = list.value?.manager ?? null
  if (m === null) return '—'
  return SECURITY_PACKAGE_MANAGER_LABEL[m] ?? m
})

const statsText = computed(() => {
  if (list.value === null) return ''
  return t('待安装安全更新 {n} 个 · 其他可升级包 {m} 个（不在本次安装范围）', {
    n: list.value.securityUpdates.length,
    m: list.value.otherUpgradableCount
  })
})

function refresh(): void {
  void store.loadUpdates()
}

function onCheckedRowKeys(keys: DataTableRowKey[]): void {
  selectedNames.value = keys.map((k) => String(k))
}

const columns = computed<DataTableColumns<SecurityUpdatePackage>>(() => {
  const cols: DataTableColumns<SecurityUpdatePackage> = []
  if (canManage.value) {
    cols.push({ type: 'selection', width: 44 })
  }
  cols.push(
    {
      title: t('包名'),
      key: 'name',
      width: 180,
      render: (row) => h('span', { class: 'sec-mono' }, row.name)
    },
    {
      title: t('当前版本'),
      key: 'currentVersion',
      width: 180,
      ellipsis: { tooltip: true },
      render: (row) => h('span', { class: 'sec-mono' }, row.currentVersion)
    },
    {
      title: t('候选版本'),
      key: 'candidateVersion',
      width: 180,
      ellipsis: { tooltip: true },
      render: (row) => h('span', { class: 'sec-mono' }, row.candidateVersion)
    },
    {
      title: t('来源'),
      key: 'source',
      width: 170,
      ellipsis: { tooltip: true },
      render: (row) => h('span', { class: 'sec-mono' }, textOrDash(row.source))
    },
    {
      title: t('摘要'),
      key: 'summary',
      width: 260,
      ellipsis: { tooltip: true },
      render: (row) => row.summary ?? '—'
    }
  )
  return cols
})

function packageRowKey(row: SecurityUpdatePackage): string {
  return row.name
}

/* ---------------- 刷新软件源索引（admin，两步强确认） ---------------- */

function onRefreshIndex(): void {
  if (!canManage.value || channelUnavailable.value) return
  void action.runWrite<SecurityUpdateListData>({
    title: t('确认刷新软件源索引'),
    submit: (confirmDanger) =>
      securityUpdateRefresh(confirmDanger ? { confirmDanger: true } : {}),
    onSuccess: (res) => {
      store.applyUpdates(res)
      selectedNames.value = []
      action.message.success(t('软件源索引已刷新'))
    },
    onError: (view) => {
      if (view.code === 'SEC_038') {
        action.message.error(view.message)
        return true
      }
      return false
    },
    refresh: async () => {
      await store.loadUpdates()
    },
    onInFlightTask: (taskId) => emit('gotoTask', taskId)
  })
}

/* ---------------- 安装安全更新（admin，两步强确认） ---------------- */

function runInstall(req: UpdateInstallRequest): void {
  if (!canManage.value) return
  void action.runWrite<UpdateInstallResult>({
    title: t('确认安装安全更新'),
    submit: (confirmDanger) =>
      securityUpdateInstall({ ...req, ...(confirmDanger ? { confirmDanger: true } : {}) }),
    onSuccess: async (res) => {
      action.message.success(t('已创建安全更新任务 #{taskId}', { taskId: res.taskId }))
      selectedNames.value = []
      store.startPoll(res.taskId)
      await store.loadInFlight()
      emit('gotoTask', res.taskId)
    },
    refresh: async () => {
      selectedNames.value = []
      await store.loadUpdates()
    },
    onInFlightTask: (taskId) => emit('gotoTask', taskId)
  })
}

function onInstallSelected(): void {
  if (selectedNames.value.length === 0) return
  runInstall({ packageNames: [...selectedNames.value] })
}

function onInstallAll(): void {
  if (packages.value.length === 0) return
  runInstall({ all: true })
}

watch(
  () => store.lastTerminal,
  (ev) => {
    if (ev === null || ev.action !== 'security_update_install') return
    if (store.updateLoaded) void store.loadUpdates()
  }
)

onMounted(() => {
  void store.loadUpdates()
})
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
      <!-- 不可用 / 查询失败 -->
      <n-alert v-if="channelUnavailable" type="warning" :title="t('系统包通道不可用')">
        {{ store.updateError?.message ?? '' }}
        <span class="sec-alert-action">
          <n-button size="small" :loading="store.updateLoading" @click="refresh">{{ t('重试') }}</n-button>
        </span>
      </n-alert>

      <n-result
        v-else-if="queryFailed"
        status="error"
        :title="t('查询安全更新失败')"
        :description="store.updateError?.message ?? ''"
      >
        <template #footer>
          <n-button @click="refresh">{{ t('重试') }}</n-button>
        </template>
      </n-result>

      <n-alert v-else-if="store.updateError !== null" type="error">
        {{ store.updateError.message }}
        <span class="sec-alert-action">
          <n-button size="small" @click="refresh">{{ t('重试') }}</n-button>
        </span>
      </n-alert>

      <template v-if="!channelUnavailable">
        <n-card :title="t('安全更新')" size="small">
          <template #header-extra>
            <n-space align="center" :wrap="true">
              <n-button size="small" :loading="store.updateLoading" @click="refresh">
                {{ t('刷新') }}
              </n-button>
              <n-tooltip v-if="canManage" :disabled="!inFlight" trigger="hover">
                <template #trigger>
                  <n-button
                    size="small"
                    :loading="action.submitting.value"
                    :disabled="busy || inFlight"
                    @click="onRefreshIndex"
                  >
                    {{ t('刷新软件源索引') }}
                  </n-button>
                </template>
                {{ t('有安全任务正在执行，请等待结束后再试') }}
              </n-tooltip>
              <n-tooltip v-if="canManage" :disabled="!inFlight" trigger="hover">
                <template #trigger>
                  <n-button
                    type="primary"
                    size="small"
                    :loading="action.submitting.value"
                    :disabled="busy || inFlight || selectedNames.length === 0"
                    @click="onInstallSelected"
                  >
                    {{ t('安装所选（{k}）', { k: selectedNames.length }) }}
                  </n-button>
                </template>
                {{ t('有安全任务正在执行，请等待结束后再试') }}
              </n-tooltip>
              <n-tooltip v-if="canManage" :disabled="!inFlight" trigger="hover">
                <template #trigger>
                  <n-button
                    type="primary"
                    size="small"
                    :loading="action.submitting.value"
                    :disabled="busy || inFlight || packages.length === 0"
                    @click="onInstallAll"
                  >
                    {{ t('安装全部安全更新') }}
                  </n-button>
                </template>
                {{ t('有安全任务正在执行，请等待结束后再试') }}
              </n-tooltip>
            </n-space>
          </template>

          <n-spin :show="store.updateLoading">
            <template v-if="list !== null">
              <div class="sec-update-meta">
                <n-tag size="small" type="default">{{ managerLabel }}</n-tag>
                <span class="sec-muted">
                  {{ t('检查时间：{time}', { time: formatDateTime(list.checkedAt) }) }}
                </span>
                <span>{{ statsText }}</span>
              </div>
              <div class="sec-muted sec-block-bottom">
                {{ t('检查只读取本机软件源索引，不会自动联网。安装完成后不会自动重启系统或服务。') }}
              </div>

              <n-data-table
                v-if="packages.length > 0"
                size="small"
                :columns="columns"
                :data="packages"
                :checked-row-keys="selectedNames"
                :row-key="packageRowKey"
                :scroll-x="1040"
                @update:checked-row-keys="onCheckedRowKeys"
              />
              <template v-else>
                <n-empty :description="t('当前没有待安装的安全更新。')" />
                <div v-if="canManage" class="sec-muted sec-empty-hint">
                  {{ t('可以点「刷新软件源索引」获取最新软件源信息（需要联网）。') }}
                </div>
              </template>
            </template>
            <n-empty v-else :description="t('正在读取本机软件源索引…')" />
          </n-spin>
        </n-card>
      </template>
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
.sec-update-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin-bottom: 8px;
}
.sec-block-bottom {
  margin-bottom: 10px;
}
.sec-empty-hint {
  text-align: center;
  margin-top: 6px;
}
.sec-muted {
  color: var(--dg-text-3);
  font-size: 12px;
}
.sec-mono {
  font-family: var(--dg-font-mono);
}
</style>
