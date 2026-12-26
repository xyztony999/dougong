<script setup lang="ts">
/**
 * fail2ban 封禁列表与解封（PageSpec admin 4.3.4 / readonly 4.3；api §4.3 D-11）：
 * - installed=false → 未安装占位；installed && !running → 「fail2ban 服务未运行，暂无封禁数据。」；
 * - 运行中：sshd 封禁 IP 表（admin 可解封，两步强确认；readonly 不渲染操作列）+ 其他 jail 概览（只读）。
 * - 解封成功用 result.bannedIps 更新并重拉 banList / status；SEC_021 由统一错误入口 toast + 刷新。
 */
import { computed, h, onMounted } from 'vue'
import { NButton, NTag } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { securityBanUnban } from '@/api/security'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { useSecurityStore } from '@/stores/security'
import type { BanUnbanResult, Fail2banJailSummary } from '@/types/security'
import { formatDateTime } from '@/utils/format'
import { jailEnabledTag } from '../securityMeta'
import { useSecurityAction } from '../useSecurityAction'
import DangerConfirmModal from './DangerConfirmModal.vue'

interface BanRow {
  ip: string
}

const store = useSecurityStore()
const authStore = useAuthStore()
const canManage = computed(() => authStore.can('security.manage'))

const action = useSecurityAction()

const bans = computed(() => store.bans)
const bannedIps = computed<string[]>(() => store.bans?.sshd.bannedIps ?? [])
const banRows = computed<BanRow[]>(() => bannedIps.value.map((ip) => ({ ip })))
const otherJails = computed<Fail2banJailSummary[]>(() => store.bans?.jails ?? [])

function refresh(): void {
  void store.loadBans()
  void store.loadFail2banStatus()
}

function onUnban(ip: string): void {
  void action.runWrite<BanUnbanResult>({
    title: t('确认解封 {ip}', { ip }),
    submit: (confirmDanger) =>
      securityBanUnban({ ip, ...(confirmDanger ? { confirmDanger: true } : {}) }),
    onSuccess: async (res) => {
      action.message.success(t('已解封 {ip}', { ip: res.ip }))
      await store.loadBans()
      await store.loadFail2banStatus()
    },
    refresh: async () => {
      await store.loadBans()
      await store.loadFail2banStatus()
    }
  })
}

const banColumns = computed<DataTableColumns<BanRow>>(() => {
  const cols: DataTableColumns<BanRow> = [
    {
      title: t('封禁 IP'),
      key: 'ip',
      render: (row) => h('span', { class: 'sec-mono' }, row.ip)
    }
  ]
  if (canManage.value) {
    cols.push({
      title: t('操作'),
      key: 'actions',
      width: 100,
      fixed: 'right',
      render: (row) =>
        h(
          NButton,
          {
            size: 'small',
            disabled: action.submitting.value,
            onClick: () => onUnban(row.ip)
          },
          { default: () => t('解封') }
        )
    })
  }
  return cols
})

const jailColumns = computed<DataTableColumns<Fail2banJailSummary>>(() => [
  { title: t('jail 名称'), key: 'name', render: (row) => h('span', { class: 'sec-mono' }, row.name) },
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
    title: t('封禁数'),
    key: 'bannedCount',
    width: 100,
    render: (row) => (row.bannedCount === null ? '—' : String(row.bannedCount))
  }
])

onMounted(() => {
  if (store.bans === null && !store.bansLoading) void store.loadBans()
})
</script>

<template>
  <n-card :title="t('封禁列表')" size="small">
    <template #header-extra>
      <n-button size="small" :loading="store.bansLoading" @click="refresh">{{ t('刷新') }}</n-button>
    </template>

    <n-alert v-if="store.bansError !== null" type="error">
      {{ store.bansError.message }}
      <span class="sec-alert-action">
        <n-button size="small" @click="refresh">{{ t('重试') }}</n-button>
      </span>
    </n-alert>

    <n-spin v-else :show="store.bansLoading">
      <template v-if="bans !== null">
        <n-alert v-if="!bans.installed" type="info" :show-icon="true">
          {{ t('fail2ban 未安装，暂无封禁数据。') }}
        </n-alert>

        <n-alert v-else-if="!bans.running" type="info" :show-icon="true">
          {{ t('fail2ban 服务未运行，暂无封禁数据。') }}
        </n-alert>

        <template v-else>
          <div class="sec-section-title">
            {{ t('sshd 封禁列表（当前 {n} 个）', { n: bans.sshd.bannedCount }) }}
          </div>
          <n-data-table
            v-if="banRows.length > 0"
            size="small"
            :columns="banColumns"
            :data="banRows"
            :scroll-x="480"
          />
          <n-empty v-else size="small" :description="t('当前没有被封禁的 IP。')" />

          <div class="sec-section-title sec-block-top">{{ t('其他 jail 概览') }}</div>
          <n-data-table
            v-if="otherJails.length > 0"
            size="small"
            :columns="jailColumns"
            :data="otherJails"
            :bordered="false"
          />
          <n-empty v-else size="small" :description="t('暂无 fail2ban jail。')" />

          <div class="sec-muted sec-block-top">
            {{ t('生成时间：{time}', { time: formatDateTime(bans.generatedAt) }) }}
          </div>
        </template>
      </template>
    </n-spin>

    <DangerConfirmModal
      :state="action.confirmState"
      @confirm="action.confirmExecute"
      @cancel="action.cancelConfirm"
      @after-leave="action.resetConfirmState"
    />
  </n-card>
</template>

<style scoped>
.sec-section-title {
  font-size: 13px;
  font-weight: 500;
  margin-bottom: 8px;
}
.sec-block-top {
  margin-top: 14px;
}
.sec-muted {
  color: var(--dg-text-3);
  font-size: 12px;
}
.sec-mono {
  font-family: var(--dg-font-mono);
}
</style>
