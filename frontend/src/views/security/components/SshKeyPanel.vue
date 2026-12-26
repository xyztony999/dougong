<script setup lang="ts">
/**
 * SSH 公钥面板（PageSpec admin 4.2.5 / readonly 4.2；api §4.2）：
 * - 筛选用户（全部可管理用户 + users[]）与刷新两角色可用；只返回类型 / SHA256 指纹 / 注释 / 行号，
 *   不显示公钥原文；用户卡片展示 permission 权限状态条与 error；
 * - admin（security.manage）：添加公钥弹窗、按指纹删除、修正当前用户权限、修正全部权限问题；
 *   全部写动作走两步强确认（首次不带 confirmDanger → SEC_004 → DangerConfirmModal → 重试）。
 * - readonly 负空间：不渲染添加/删除/修正按钮与操作列。
 */
import { computed, h, onMounted, reactive, ref, watch } from 'vue'
import { NButton, NTag } from 'naive-ui'
import type { DataTableColumns, SelectOption } from 'naive-ui'
import {
  securitySshKeyAdd,
  securitySshKeyDelete,
  securitySshKeyFixPermissions
} from '@/api/security'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { useSecurityStore } from '@/stores/security'
import { SSH_KEY_TYPE, dictItem } from '@/types/enums'
import type {
  SshAuthorizedKey,
  SshKeyAddResult,
  SshKeyDeleteResult,
  SshKeyFixResult,
  SshKeyUser
} from '@/types/security'
import { userOptionLabel, validatePublicKeyInput, sshKeyInvalidReasonText, sudoFixSkippedReasonText } from '../securityMeta'
import { useSecurityAction } from '../useSecurityAction'
import DangerConfirmModal from './DangerConfirmModal.vue'

const store = useSecurityStore()
const authStore = useAuthStore()
const canManage = computed(() => authStore.can('security.manage'))

const action = useSecurityAction()
const addAction = useSecurityAction()

const users = computed<SshKeyUser[]>(() => store.sshKeys?.users ?? [])

const filterValue = ref<string>(store.sshKeyUser ?? '')

const filterOptions = computed<SelectOption[]>(() => {
  const opts: SelectOption[] = [{ label: t('全部可管理用户'), value: '' }]
  for (const u of users.value) {
    opts.push({ label: userOptionLabel({ username: u.user, uid: u.uid }), value: u.user })
  }
  return opts
})

function onFilterChange(value: string): void {
  void store.loadSshKeys(value === '' ? undefined : value)
}

function refresh(): void {
  void store.refreshSshKeys()
}

watch(
  () => store.sshKeyUser,
  (v) => {
    filterValue.value = v ?? ''
  }
)

/* ---------------- 权限状态展示 ---------------- */

function sshDirText(u: SshKeyUser): string {
  if (!u.permission.sshDirExists) return t('不存在')
  return u.permission.sshDirMode ?? '—'
}

function keysFileText(u: SshKeyUser): string {
  if (!u.permission.authorizedKeysExists) return t('不存在')
  return u.permission.authorizedKeysMode ?? '—'
}

function ownerText(u: SshKeyUser): string {
  return u.permission.ownerOk ? t('属主正确') : t('属主不符')
}

/* ---------------- 公钥表格 ---------------- */

function keyColumns(u: SshKeyUser): DataTableColumns<SshAuthorizedKey> {
  const cols: DataTableColumns<SshAuthorizedKey> = [
    {
      title: t('类型'),
      key: 'type',
      width: 220,
      render: (row) =>
        h(
          NTag,
          { size: 'small', type: dictItem(SSH_KEY_TYPE, row.type).tag },
          { default: () => dictItem(SSH_KEY_TYPE, row.type).label }
        )
    },
    {
      title: t('指纹'),
      key: 'fingerprint',
      render: (row) => h('span', { class: 'sec-mono' }, row.fingerprint)
    },
    {
      title: t('注释'),
      key: 'comment',
      width: 180,
      ellipsis: { tooltip: true },
      render: (row) => (row.comment !== '' ? row.comment : '—')
    },
    { title: t('行号'), key: 'line', width: 70 }
  ]
  if (canManage.value && !u.permission.symlinkBlocked) {
    cols.push({
      title: t('操作'),
      key: 'actions',
      width: 90,
      fixed: 'right',
      render: (row) =>
        h(
          NButton,
          {
            size: 'small',
            type: 'error',
            disabled: action.submitting.value,
            onClick: () => onDeleteKey(u, row)
          },
          { default: () => t('删除') }
        )
    })
  }
  return cols
}

/* ---------------- 删除公钥（两步强确认） ---------------- */

function onDeleteKey(u: SshKeyUser, key: SshAuthorizedKey): void {
  void action.runWrite<SshKeyDeleteResult>({
    title: t('确认删除公钥'),
    submit: (confirmDanger) =>
      securitySshKeyDelete({
        user: u.user,
        fingerprint: key.fingerprint,
        ...(confirmDanger ? { confirmDanger: true } : {})
      }),
    onSuccess: async (res) => {
      action.message.success(t('公钥已删除，剩余 {n} 把', { n: res.remainingCount }))
      await store.refreshSshKeys()
    },
    refresh: () => store.refreshSshKeys()
  })
}

/* ---------------- 修正权限（两步强确认） ---------------- */

function onFix(user: string | undefined): void {
  void action.runWrite<SshKeyFixResult>({
    title: t('确认修正公钥权限'),
    submit: (confirmDanger) =>
      securitySshKeyFixPermissions({
        ...(user !== undefined ? { user } : {}),
        ...(confirmDanger ? { confirmDanger: true } : {})
      }),
    onSuccess: async (res) => {
      if (!res.changed) {
        action.message.info(t('权限都已合规，无需修改'))
      } else {
        const lines: string[] = []
        for (const f of res.fixed) lines.push(`${f.user}：${f.changes.join('；')}`)
        for (const s of res.skipped) lines.push(`${s.user}：${sudoFixSkippedReasonText(s.reason)}`)
        action.dialog.success({
          title: t('公钥权限已修正'),
          content: lines.join('\n'),
          positiveText: t('知道了')
        })
      }
      await store.refreshSshKeys()
    },
    refresh: () => store.refreshSshKeys()
  })
}

/* ---------------- 添加公钥弹窗 ---------------- */

const addShow = ref(false)
const addUser = ref('')
const publicKey = ref('')
const addErrors = reactive<Record<string, string>>({})

function openAdd(u?: SshKeyUser): void {
  addErrors.user = ''
  addErrors.publicKey = ''
  publicKey.value = ''
  addUser.value = u !== undefined ? u.user : (users.value[0]?.user ?? '')
  addShow.value = true
}

watch([addUser, publicKey], () => {
  addErrors.user = ''
  addErrors.publicKey = ''
})

function onSubmitAdd(): void {
  addErrors.user = ''
  addErrors.publicKey = ''
  if (addUser.value === '') {
    addErrors.user = t('请选择用户')
    return
  }
  const localErr = validatePublicKeyInput(publicKey.value)
  if (localErr !== null) {
    addErrors.publicKey = localErr
    return
  }
  void addAction.runWrite<SshKeyAddResult>({
    title: t('确认添加公钥'),
    submit: (confirmDanger) =>
      securitySshKeyAdd({
        user: addUser.value,
        publicKey: publicKey.value,
        ...(confirmDanger ? { confirmDanger: true } : {})
      }),
    formErrors: addErrors,
    onError: (view) => {
      if (view.code === 'SEC_014') {
        addErrors.publicKey = sshKeyInvalidReasonText(view.reason)
        return true
      }
      if (view.code === 'SEC_015') {
        addErrors.publicKey =
          view.fingerprint !== null
            ? t('该公钥已存在（指纹 {fingerprint}）', { fingerprint: view.fingerprint })
            : t('该公钥已存在')
        return true
      }
      return false
    },
    onSuccess: async (res) => {
      addShow.value = false
      publicKey.value = ''
      addAction.message.success(t('公钥已添加（指纹 {fingerprint}）', { fingerprint: res.key.fingerprint }))
      await store.refreshSshKeys()
    },
    refresh: () => store.refreshSshKeys()
  })
}

function onAddModalAfterLeave(): void {
  publicKey.value = ''
  addErrors.user = ''
  addErrors.publicKey = ''
}

onMounted(() => {
  if (store.sshKeys === null && !store.sshKeysLoading) void store.loadSshKeys(store.sshKeyUser)
})
</script>

<template>
  <n-card :title="t('SSH 公钥')" size="small">
    <template #header-extra>
      <n-space align="center" :wrap="true">
        <n-button v-if="canManage" size="small" :loading="action.submitting.value" @click="onFix(undefined)">
          {{ t('修正全部权限问题') }}
        </n-button>
        <n-button size="small" :loading="store.sshKeysLoading" @click="refresh">
          {{ t('刷新') }}
        </n-button>
      </n-space>
    </template>

    <div class="sec-toolbar sec-block-gap">
      <span class="sec-label">{{ t('筛选用户') }}</span>
      <n-select
        v-model:value="filterValue"
        size="small"
        style="min-width: 220px; max-width: 320px"
        :options="filterOptions"
        @update:value="onFilterChange"
      />
    </div>

    <n-alert v-if="store.sshKeysError !== null" type="error" class="sec-block-gap">
      {{ t('公钥列表加载失败：{message}', { message: store.sshKeysError.message }) }}
      <span class="sec-alert-action">
        <n-button size="small" @click="refresh">{{ t('重试') }}</n-button>
      </span>
    </n-alert>

    <n-spin :show="store.sshKeysLoading">
      <template v-if="store.sshKeys !== null">
        <n-empty v-if="users.length === 0" :description="t('没有可管理公钥的用户。')" />
        <div v-else class="sec-card-list">
          <n-card v-for="u in users" :key="u.user" size="small" :bordered="true">
            <template #header>
              <span class="sec-mono">{{ u.user }}（UID {{ u.uid }}）</span>
              <span class="sec-muted sec-header-home"> · {{ u.home }}</span>
            </template>
            <template #header-extra>
              <n-space v-if="canManage" align="center" :wrap="true">
                <n-tooltip :disabled="!u.permission.symlinkBlocked" trigger="hover">
                  <template #trigger>
                    <n-button
                      size="small"
                      type="primary"
                      :disabled="u.permission.symlinkBlocked || addAction.submitting.value"
                      @click="openAdd(u)"
                    >
                      {{ t('添加公钥') }}
                    </n-button>
                  </template>
                  {{ t('路径为符号链接，无法管理') }}
                </n-tooltip>
                <n-button size="small" :loading="action.submitting.value" @click="onFix(u.user)">
                  {{ t('修正权限') }}
                </n-button>
              </n-space>
            </template>

            <div class="sec-perm-bar">
              <n-tag size="small" :type="u.permission.compliant ? 'success' : 'warning'">
                {{ u.permission.compliant ? t('权限合规') : t('权限不合规') }}
              </n-tag>
              <n-tag v-if="u.permission.symlinkBlocked" size="small" type="error">
                {{ t('符号链接路径已阻止') }}
              </n-tag>
              <span class="sec-muted">{{ t('.ssh 目录：{mode}', { mode: sshDirText(u) }) }}</span>
              <span class="sec-muted">{{ t('authorized_keys：{mode}', { mode: keysFileText(u) }) }}</span>
              <span class="sec-muted">{{ ownerText(u) }}</span>
            </div>

            <n-alert v-if="u.error !== null" type="error" class="sec-block-gap">
              {{ u.error }}
            </n-alert>

            <n-data-table
              v-if="u.keys.length > 0"
              size="small"
              :columns="keyColumns(u)"
              :data="u.keys"
              :bordered="false"
              :scroll-x="760"
            />
            <n-empty v-else size="small" :description="t('该用户还没有配置公钥。')" />
            <div class="sec-muted sec-block-top">
              {{ t('只显示类型、SHA256 指纹与注释，不显示公钥原文。') }}
            </div>
          </n-card>
        </div>
      </template>
    </n-spin>

    <!-- 添加公钥弹窗（admin） -->
    <n-modal
      v-model:show="addShow"
      preset="card"
      :title="t('添加公钥')"
      style="width: 560px"
      :mask-closable="false"
      @after-leave="onAddModalAfterLeave"
    >
      <n-form label-placement="top" :show-feedback="false">
        <n-form-item :label="t('用户', undefined, 'field')">
          <n-select
            v-model:value="addUser"
            :options="users.map((u) => ({ label: userOptionLabel({ username: u.user, uid: u.uid }), value: u.user }))"
            :placeholder="t('请选择用户')"
          />
          <div v-if="addErrors.user" class="sec-field-error">{{ addErrors.user }}</div>
        </n-form-item>
        <n-form-item :label="t('公钥')">
          <n-input
            v-model:value="publicKey"
            type="textarea"
            :rows="3"
            class="sec-mono-input"
            :placeholder="t('粘贴单行公钥，例如 ssh-ed25519 AAAA… user@example.com')"
          />
          <div v-if="addErrors.publicKey" class="sec-field-error">{{ addErrors.publicKey }}</div>
        </n-form-item>
      </n-form>
      <n-alert type="info" :show-icon="true" class="sec-block-top">
        {{ t('只支持单行纯公钥，不支持 options 和证书；私钥请勿粘贴，面板不会读取或保存私钥。') }}
      </n-alert>
      <template #footer>
        <div class="sec-modal-footer">
          <n-button :disabled="addAction.submitting.value" @click="addShow = false">{{ t('取消') }}</n-button>
          <n-button type="primary" :loading="addAction.submitting.value" @click="onSubmitAdd">
            {{ t('确认添加') }}
          </n-button>
        </div>
      </template>
    </n-modal>

    <DangerConfirmModal
      :state="action.confirmState"
      @confirm="action.confirmExecute"
      @cancel="action.cancelConfirm"
      @after-leave="action.resetConfirmState"
    />
    <DangerConfirmModal
      :state="addAction.confirmState"
      @confirm="addAction.confirmExecute"
      @cancel="addAction.cancelConfirm"
      @after-leave="addAction.resetConfirmState"
    />
  </n-card>
</template>

<style scoped>
.sec-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}
.sec-label {
  font-size: 13px;
}
.sec-muted {
  color: var(--dg-text-3);
  font-size: 12px;
}
.sec-mono {
  font-family: var(--dg-font-mono);
}
.sec-mono-input :deep(textarea) {
  font-family: var(--dg-font-mono);
}
.sec-header-home {
  font-weight: 400;
}
.sec-card-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.sec-perm-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin-bottom: 10px;
}
.sec-block-gap {
  margin-bottom: 10px;
}
.sec-block-top {
  margin-top: 10px;
}
.sec-modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
.sec-field-error {
  width: 100%;
  margin-top: 4px;
  color: var(--dg-stop);
  font-size: 12px;
}
</style>
