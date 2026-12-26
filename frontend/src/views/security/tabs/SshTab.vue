<script setup lang="ts">
/**
 * SSH 防护页签（PageSpec admin 4.2 / readonly 4.2；api §4.2）：
 * 状态卡片 + Include 提示 + 12 项受管安全项表（两角色只读）+ admin 编辑表单（diff 提交、两步强确认）
 * + 配置原文查看器（SshConfigViewer）+ SSH 公钥面板（SshKeyPanel）。
 * 进入页签首屏调 securitySshStatus；配置原文与公钥区块由子组件各自懒加载；「刷新」重拉三者。
 * readonly 负空间：编辑表单与「保存修改」不渲染（canManage=false）。
 */
import { computed, h, onMounted, reactive, ref, watch } from 'vue'
import { NButton, NTag, NTooltip } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { securitySshUpdate } from '@/api/security'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { useSecurityStore } from '@/stores/security'
import { SSH_PERMIT_ROOT_LOGIN, dictItem } from '@/types/enums'
import type {
  SshManagedItem,
  SshManagedKey,
  SshUpdateChanges,
  SshUpdateResult
} from '@/types/security'
import { formatDateTime } from '@/utils/format'
import {
  SSH_MANAGED_KEY_LABEL,
  activeStateTag,
  diffSshChanges,
  enabledStateTag,
  isPermitRootLogin,
  normalizeSshManagedItems,
  parseSshForm,
  sshManagedItem,
  sshPortConflictText,
  textOrDash,
  validateSshForm
} from '../securityMeta'
import { useSecurityAction } from '../useSecurityAction'
import DangerConfirmModal from '../components/DangerConfirmModal.vue'
import SshConfigViewer from '../components/SshConfigViewer.vue'
import SshKeyPanel from '../components/SshKeyPanel.vue'

const store = useSecurityStore()
const authStore = useAuthStore()
const canManage = computed(() => authStore.can('security.manage'))

const action = useSecurityAction()

const unsupported = computed(
  () => store.platformUnsupported || store.sshStatusError?.code === 'SEC_002'
)

const sshd = computed(() => store.sshStatus?.sshd ?? null)
const include = computed(() => store.sshStatus?.include ?? null)
const rows = computed<SshManagedItem[]>(() =>
  store.sshStatus === null ? [] : normalizeSshManagedItems(store.sshStatus.managedItems)
)

/* ---------------- 状态卡片 ---------------- */

const serviceActive = computed(() => activeStateTag(sshd.value?.activeState ?? null))
const serviceEnabled = computed(() => enabledStateTag(sshd.value?.enabledState ?? null))

function refreshAll(): void {
  void store.loadSshStatus()
  void store.loadSshConfig()
  void store.refreshSshKeys()
}

/* ---------------- 12 项生效值表 ---------------- */

const LIST_KEYS: ReadonlySet<SshManagedKey> = new Set(['allowUsers', 'denyUsers'])
const BOOL_KEYS: ReadonlySet<SshManagedKey> = new Set([
  'passwordAuthentication',
  'pubkeyAuthentication',
  'permitEmptyPasswords'
])

function splitList(value: string): string[] {
  return value.trim() === '' ? [] : value.split(/\s+/).filter(Boolean)
}

function boolEffectiveText(value: string): string {
  if (value === 'yes') return t('允许')
  if (value === 'no') return t('不允许')
  return textOrDash(value)
}

function effectiveValueCell(row: SshManagedItem): ReturnType<typeof h> {
  if (LIST_KEYS.has(row.key)) {
    const items = splitList(row.effectiveValue)
    if (items.length === 0) return h('span', { class: 'sec-muted' }, t('未设置'))
    return h(
      'div',
      { class: 'sec-tag-list' },
      items.map((item) => h(NTag, { size: 'small', type: 'default' }, { default: () => item }))
    )
  }
  if (row.key === 'permitRootLogin') {
    const label = isPermitRootLogin(row.effectiveValue)
      ? dictItem(SSH_PERMIT_ROOT_LOGIN, row.effectiveValue).label
      : row.effectiveValue
    return h('div', { class: 'sec-value-cell' }, [
      h('span', { class: 'sec-mono' }, textOrDash(row.effectiveValue)),
      h('span', { class: 'sec-muted' }, label)
    ])
  }
  if (BOOL_KEYS.has(row.key)) {
    return h('div', { class: 'sec-value-cell' }, [
      h('span', { class: 'sec-mono' }, textOrDash(row.effectiveValue)),
      h('span', { class: 'sec-muted' }, boolEffectiveText(row.effectiveValue))
    ])
  }
  return h('span', { class: 'sec-mono' }, textOrDash(row.effectiveValue))
}

const columns = computed<DataTableColumns<SshManagedItem>>(() => [
  {
    title: t('安全项'),
    key: 'key',
    width: 240,
    render: (row) =>
      h('div', { class: 'sec-value-cell' }, [
        h('span', {}, SSH_MANAGED_KEY_LABEL[row.key]),
        h('span', { class: 'sec-mono sec-muted' }, row.key)
      ])
  },
  {
    title: t('当前生效值'),
    key: 'effectiveValue',
    render: (row) => effectiveValueCell(row)
  },
  {
    title: t('来源'),
    key: 'source',
    width: 120,
    render: (row) => {
      const isFile = row.source === 'file'
      const tag = h(
        NTag,
        { size: 'small', type: isFile ? 'info' : 'default' },
        { default: () => (isFile ? t('配置文件') : t('默认值')) }
      )
      return h(
        NTooltip,
        { trigger: 'hover' },
        {
          trigger: () => tag,
          default: () => (isFile ? t('由 sshd 配置生效') : t('sshd 默认值（未显式配置）'))
        }
      )
    }
  }
])

/* ---------------- admin 编辑表单 ---------------- */

function cloneForm(f: Required<SshUpdateChanges>): Required<SshUpdateChanges> {
  return { ...f, allowUsers: [...f.allowUsers], denyUsers: [...f.denyUsers] }
}

const sshBase = ref<Required<SshUpdateChanges>>(parseSshForm([]))
const sshForm = reactive<Required<SshUpdateChanges>>(parseSshForm([]))
const sshErrors = reactive<Record<string, string>>({})

function clearErrors(): void {
  for (const key of Object.keys(sshErrors)) delete sshErrors[key]
}

function resetFromStatus(): void {
  const parsed = parseSshForm(store.sshStatus?.managedItems ?? [])
  sshBase.value = cloneForm(parsed)
  Object.assign(sshForm, cloneForm(parsed))
  clearErrors()
}

watch(
  () => store.sshStatus,
  (v) => {
    if (v !== null) resetFromStatus()
  },
  { immediate: true }
)

/** 当前生效值的展示释义（编辑表单提示用） */
const effectiveHints = computed(() => {
  const items = store.sshStatus?.managedItems ?? []
  return {
    port: sshManagedItem(items, 'port').effectiveValue,
    permitRootLogin: sshManagedItem(items, 'permitRootLogin').effectiveValue
  }
})

function onSubmit(): void {
  clearErrors()
  const localErrors = validateSshForm(sshForm)
  for (const [k, v] of Object.entries(localErrors)) sshErrors[k] = v
  if (Object.keys(localErrors).length > 0) return
  const changes = diffSshChanges(sshBase.value, sshForm)
  if (Object.keys(changes).length === 0) {
    action.message.info(t('未修改任何配置项'))
    return
  }
  void action.runWrite<SshUpdateResult>({
    title: t('确认保存 SSH 配置'),
    submit: (confirmDanger, flags) =>
      securitySshUpdate({
        changes,
        ...(confirmDanger ? { confirmDanger: true } : {}),
        ...(confirmDanger && flags.acknowledgeNoKeys === true ? { acknowledgeNoKeys: true } : {})
      }),
    formErrors: sshErrors,
    onError: (view) => {
      if (view.code === 'SEC_011') {
        const msg = t('不能同时关闭密码登录和公钥登录，否则将无法远程登录')
        sshErrors.passwordAuthentication = msg
        sshErrors.pubkeyAuthentication = msg
        return true
      }
      if (view.code === 'SEC_012') {
        sshErrors.port = sshPortConflictText(view.reason)
        return true
      }
      return false
    },
    onSuccess: async (res) => {
      if (!res.changed) {
        action.message.info(t('SSH 配置没有变化'))
      } else {
        action.message.success(t('SSH 配置已保存并生效'))
        if (res.backupFile !== null) {
          action.message.info(t('已备份到 {file}', { file: res.backupFile }))
        }
      }
      await store.loadSshStatus()
      await store.loadSshConfig()
    },
    refresh: async () => {
      await store.loadSshStatus()
      await store.loadSshConfig()
    }
  })
}

onMounted(() => {
  if (store.sshStatus === null && !store.sshStatusLoading) void store.loadSshStatus()
})
</script>

<template>
  <div class="sec-tab-body">
    <!-- 平台不支持（SEC_002） -->
    <n-result
      v-if="unsupported"
      status="error"
      :title="t('当前环境不支持该功能')"
      :description="store.platformReason ?? t('仅支持 Linux + systemd 环境')"
    />

    <template v-else>
      <!-- 状态卡片 -->
      <n-card :title="t('SSH 服务')" size="small">
        <template #header-extra>
          <n-button size="small" :loading="store.sshStatusLoading" @click="refreshAll">
            {{ t('刷新') }}
          </n-button>
        </template>

        <n-alert v-if="store.sshStatusError !== null" type="error">
          {{ t('读取 SSH 生效配置失败：{message}', { message: store.sshStatusError.message }) }}
          <span class="sec-alert-action">
            <n-button size="small" @click="refreshAll">{{ t('重试') }}</n-button>
          </span>
        </n-alert>

        <n-spin v-else :show="store.sshStatusLoading">
          <template v-if="sshd !== null && store.sshStatus !== null">
            <n-alert v-if="!sshd.installed" type="info" :show-icon="true">
              {{ t('未检测到 sshd（SSH 服务），无法查看或修改 SSH 配置。请先在服务器上安装并启动 OpenSSH 服务端。') }}
            </n-alert>

            <template v-else>
              <n-descriptions :column="2" label-placement="left" size="small" bordered>
                <n-descriptions-item :label="t('版本')">
                  <span class="sec-mono">{{ textOrDash(sshd.version) }}</span>
                </n-descriptions-item>
                <n-descriptions-item :label="t('服务单元')">
                  <span class="sec-mono">{{ textOrDash(sshd.unitName) }}</span>
                </n-descriptions-item>
                <n-descriptions-item :label="t('运行状态')">
                  <n-tag size="small" :type="serviceActive.tag">{{ serviceActive.label }}</n-tag>
                  <span class="sec-muted sec-inline-gap">{{ textOrDash(sshd.subState) }}</span>
                </n-descriptions-item>
                <n-descriptions-item :label="t('开机自启')">
                  <n-tag size="small" :type="serviceEnabled.tag">{{ serviceEnabled.label }}</n-tag>
                </n-descriptions-item>
              </n-descriptions>

              <n-alert
                v-if="include !== null && !include.detected"
                type="warning"
                class="sec-block-top"
              >
                {{ t('主配置没有包含 sshd_config.d 目录，保存时会回退写入主配置的受管区块（# BEGIN dougong managed）。') }}
              </n-alert>
              <n-alert
                v-if="include !== null && !include.dropInDirWritable"
                type="warning"
                class="sec-block-top"
              >
                {{ t('sshd_config.d 目录不可写，保存时会回退写入主配置的受管区块。') }}
              </n-alert>

              <div v-if="include !== null" class="sec-include-info sec-block-top">
                <div>
                  <span class="sec-muted">{{ t('已包含的 drop-in 文件：') }}</span>
                  <template v-if="include.files.length > 0">
                    <n-tag v-for="f in include.files" :key="f" size="small" class="sec-inline-tag">
                      {{ f }}
                    </n-tag>
                  </template>
                  <span v-else class="sec-muted">{{ t('没有已包含的 drop-in 文件') }}</span>
                </div>
                <div class="sec-muted">
                  {{ t('当前受管 drop-in 文件：{file}', { file: store.sshStatus.dropInFile }) }}
                </div>
                <div class="sec-muted">
                  {{ t('投影时刻：{time}', { time: formatDateTime(store.sshStatus.generatedAt) }) }}
                </div>
              </div>
            </template>
          </template>
        </n-spin>
      </n-card>

      <!-- 12 项受管安全项表（两角色） -->
      <n-card :title="t('SSH 安全项（当前生效值）')" size="small">
        <n-data-table
          v-if="rows.length > 0"
          size="small"
          :columns="columns"
          :data="rows"
          :loading="store.sshStatusLoading"
          :scroll-x="760"
        />
        <n-empty
          v-else-if="!store.sshStatusLoading && store.sshStatusError === null"
          :description="t('没有读取到生效配置，请点「刷新」重试。')"
        />
      </n-card>

      <!-- admin 编辑表单：sshd 未安装或只读视角不渲染 -->
      <n-card
        v-if="canManage && sshd !== null && sshd.installed"
        :title="t('修改 SSH 安全项')"
        size="small"
      >
        <n-form label-placement="top" :show-feedback="true">
          <n-grid cols="1 s:2 m:3" :x-gap="16">
            <n-form-item-gi
              :label="t('SSH 端口')"
              path="port"
              :feedback="sshErrors.port ?? undefined"
              :validation-status="sshErrors.port ? 'error' : undefined"
            >
              <n-input-number v-model:value="sshForm.port" :min="1" :max="65535" :precision="0" />
              <div class="sec-hint">
                {{ t('修改端口前请确认防火墙已放行新端口，并保留一个已登录的 SSH 会话。当前生效值：{value}', { value: effectiveHints.port }) }}
              </div>
            </n-form-item-gi>

            <n-form-item-gi
              :label="t('root 登录策略')"
              path="permitRootLogin"
              :feedback="sshErrors.permitRootLogin ?? undefined"
              :validation-status="sshErrors.permitRootLogin ? 'error' : undefined"
            >
              <n-select
                v-model:value="sshForm.permitRootLogin"
                :options="Object.entries(SSH_PERMIT_ROOT_LOGIN).map(([value, item]) => ({ label: item.label, value }))"
              />
              <div class="sec-hint">
                {{ t('当前生效值：{value}', { value: effectiveHints.permitRootLogin }) }}
              </div>
            </n-form-item-gi>

            <n-form-item-gi
              :label="t('密码登录')"
              path="passwordAuthentication"
              :feedback="sshErrors.passwordAuthentication ?? undefined"
              :validation-status="sshErrors.passwordAuthentication ? 'error' : undefined"
            >
              <n-switch v-model:value="sshForm.passwordAuthentication" />
            </n-form-item-gi>

            <n-form-item-gi
              :label="t('公钥登录')"
              path="pubkeyAuthentication"
              :feedback="sshErrors.pubkeyAuthentication ?? undefined"
              :validation-status="sshErrors.pubkeyAuthentication ? 'error' : undefined"
            >
              <n-switch v-model:value="sshForm.pubkeyAuthentication" />
            </n-form-item-gi>

            <n-form-item-gi
              :label="t('允许空口令')"
              path="permitEmptyPasswords"
              :feedback="sshErrors.permitEmptyPasswords ?? undefined"
              :validation-status="sshErrors.permitEmptyPasswords ? 'error' : undefined"
            >
              <n-switch v-model:value="sshForm.permitEmptyPasswords" />
            </n-form-item-gi>

            <n-form-item-gi
              :label="t('最大认证尝试次数')"
              path="maxAuthTries"
              :feedback="sshErrors.maxAuthTries ?? undefined"
              :validation-status="sshErrors.maxAuthTries ? 'error' : undefined"
            >
              <n-input-number v-model:value="sshForm.maxAuthTries" :min="1" :max="10" :precision="0" />
            </n-form-item-gi>

            <n-form-item-gi
              :label="t('最大会话数')"
              path="maxSessions"
              :feedback="sshErrors.maxSessions ?? undefined"
              :validation-status="sshErrors.maxSessions ? 'error' : undefined"
            >
              <n-input-number v-model:value="sshForm.maxSessions" :min="1" :max="100" :precision="0" />
            </n-form-item-gi>

            <n-form-item-gi
              :label="t('登录宽限时间（秒）')"
              path="loginGraceTime"
              :feedback="sshErrors.loginGraceTime ?? undefined"
              :validation-status="sshErrors.loginGraceTime ? 'error' : undefined"
            >
              <n-input-number v-model:value="sshForm.loginGraceTime" :min="0" :max="600" :precision="0" />
            </n-form-item-gi>

            <n-form-item-gi
              :label="t('客户端心跳间隔（秒）')"
              path="clientAliveInterval"
              :feedback="sshErrors.clientAliveInterval ?? undefined"
              :validation-status="sshErrors.clientAliveInterval ? 'error' : undefined"
            >
              <n-input-number
                v-model:value="sshForm.clientAliveInterval"
                :min="0"
                :max="3600"
                :precision="0"
              />
            </n-form-item-gi>

            <n-form-item-gi
              :label="t('心跳最大次数')"
              path="clientAliveCountMax"
              :feedback="sshErrors.clientAliveCountMax ?? undefined"
              :validation-status="sshErrors.clientAliveCountMax ? 'error' : undefined"
            >
              <n-input-number
                v-model:value="sshForm.clientAliveCountMax"
                :min="0"
                :max="100"
                :precision="0"
              />
            </n-form-item-gi>

            <n-form-item-gi
              :label="t('允许用户白名单')"
              path="allowUsers"
              :feedback="sshErrors.allowUsers ?? undefined"
              :validation-status="sshErrors.allowUsers ? 'error' : undefined"
            >
              <n-dynamic-tags v-model:value="sshForm.allowUsers" />
              <div class="sec-hint">
                {{ t('每项最多 128 个字符，可写 user@host 模式；空表示清除受管值。') }}
              </div>
            </n-form-item-gi>

            <n-form-item-gi
              :label="t('拒绝用户名单')"
              path="denyUsers"
              :feedback="sshErrors.denyUsers ?? undefined"
              :validation-status="sshErrors.denyUsers ? 'error' : undefined"
            >
              <n-dynamic-tags v-model:value="sshForm.denyUsers" />
              <div class="sec-hint">
                {{ t('每项最多 128 个字符，可写 user@host 模式；空表示清除受管值。') }}
              </div>
            </n-form-item-gi>
          </n-grid>
        </n-form>

        <div class="sec-form-footer">
          <n-button type="primary" :loading="action.submitting.value" :disabled="action.submitting.value" @click="onSubmit">
            {{ t('保存修改') }}
          </n-button>
        </div>
      </n-card>

      <!-- 配置原文查看器（只读，两角色） -->
      <SshConfigViewer />

      <!-- SSH 公钥面板（admin 可增删/修正权限，readonly 只读） -->
      <SshKeyPanel />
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
.sec-inline-gap {
  margin-left: 8px;
}
.sec-block-top {
  margin-top: 12px;
}
.sec-include-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 12px;
}
.sec-inline-tag {
  margin-right: 6px;
}
.sec-hint {
  width: 100%;
  margin-top: 4px;
  color: var(--dg-text-3);
  font-size: 12px;
  line-height: 1.5;
}
.sec-muted {
  color: var(--dg-text-3);
  font-size: 12px;
}
.sec-mono {
  font-family: var(--dg-font-mono);
}
.sec-value-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.sec-tag-list {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}
.sec-form-footer {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
}
</style>
