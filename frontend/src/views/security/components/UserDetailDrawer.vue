<script setup lang="ts">
/**
 * 用户详情 Drawer（PageSpec admin 4.4.2 / readonly 4.4，宽 640）：
 * 头部（用户名 + 类型/状态 Tag + 刷新）；基本信息 / 口令状态 / 所属用户组 / sudo 授权来源 /
 * SSH 公钥摘要（不显示公钥原文）/ 登录信息；底部按角色：admin 且 isRegular 渲染 锁定/解锁、重置密码、删除；
 * readonly 与受保护账号不渲染底部操作区（负空间）。SEC_023 → toast + 关闭 Drawer + 重拉列表。
 */
import { computed, watch } from 'vue'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { useSecurityStore } from '@/stores/security'
import { SSH_KEY_TYPE, dictItem } from '@/types/enums'
import type { SecurityUserDetail } from '@/types/security'
import { formatDateTime } from '@/utils/format'
import {
  boolStateText,
  textOrDash,
  userStatusTags,
  userTypeTag
} from '../securityMeta'
import { useSecurityAction } from '../useSecurityAction'

const props = defineProps<{
  username: string | null
}>()

const emit = defineEmits<{
  lock: [username: string]
  unlock: [username: string]
  resetPassword: [username: string]
  deleteUser: [user: SecurityUserDetail]
  refresh: []
}>()

const show = defineModel<boolean>('show', { default: false })

const store = useSecurityStore()
const authStore = useAuthStore()
const canManage = computed(() => authStore.can('security.manage'))
const action = useSecurityAction()

const detail = computed(() => store.userDetail)
const typeTag = computed(() => (detail.value !== null ? userTypeTag(detail.value) : null))
const statusTags = computed(() => (detail.value !== null ? userStatusTags(detail.value) : []))

async function load(): Promise<void> {
  const name = props.username
  if (name === null || name === '') return
  const view = await store.loadUserDetail(name)
  if (view !== null) {
    await action.handleError(view, {
      onError: (v) => {
        if (v.code === 'SEC_023') {
          action.message.error(v.message)
          show.value = false
          store.closeUserDetail()
          emit('refresh')
          return true
        }
        return false
      },
      refresh: () => emit('refresh')
    })
  }
}

watch(
  () => [show.value, props.username],
  ([visible]) => {
    if (visible === true) {
      void load()
    } else {
      store.closeUserDetail()
    }
  }
)

function onClose(): void {
  show.value = false
}

function lockedText(v: boolean | null): string {
  return boolStateText(v, t('已锁定'), t('未锁定'), t('未知（/etc/shadow 不可读）'))
}

function passwordSetText(v: boolean | null): string {
  return boolStateText(v, t('已设密码'), t('未设密码'), t('未知'))
}

function emptyPasswordText(v: boolean | null): string {
  return boolStateText(v, t('空口令'), t('不是'), t('未知'))
}

function yesNoText(v: boolean): string {
  return v ? t('是') : t('否')
}

function commandsText(source: { commandsAll: boolean; commands: string[] }): string {
  if (source.commandsAll) return 'ALL'
  if (source.commands.length === 0) return '—'
  return source.commands.join(', ')
}

function groupTagLabel(g: { name: string; gid: number; primary: boolean }): string {
  const base = t('{name}（GID {gid}）', { name: g.name, gid: g.gid })
  return g.primary ? `${base} · ${t('主组')}` : base
}

function lockButtonLabel(locked: boolean | null): string {
  return locked === true ? t('解锁') : t('锁定')
}

function onToggleLock(locked: boolean | null, username: string): void {
  if (locked === null) return
  if (locked) emit('unlock', username)
  else emit('lock', username)
}
</script>

<template>
  <n-drawer v-model:show="show" :width="640" placement="right">
    <n-drawer-content closable>
      <template #header>
        <div class="sec-drawer-header">
          <span class="sec-mono">{{ username ?? '—' }}</span>
          <n-tag v-if="typeTag !== null" size="small" :type="typeTag.tag">{{ typeTag.label }}</n-tag>
          <n-tag v-for="(tag, idx) in statusTags" :key="idx" size="small" :type="tag.tag">
            {{ tag.label }}
          </n-tag>
          <n-button size="small" :loading="store.userDetailLoading" @click="load">
            {{ t('刷新') }}
          </n-button>
        </div>
      </template>

      <n-alert v-if="store.userDetailError !== null" type="error" class="sec-block-gap">
        {{ store.userDetailError.message }}
        <span class="sec-alert-action">
          <n-button size="small" @click="load">{{ t('重试') }}</n-button>
        </span>
      </n-alert>

      <n-spin :show="store.userDetailLoading">
        <template v-if="detail !== null">
          <!-- 基本信息 -->
          <h4 class="sec-drawer-section">{{ t('基本信息') }}</h4>
          <n-descriptions :column="2" label-placement="left" size="small" bordered>
            <n-descriptions-item :label="t('用户名')">
              <span class="sec-mono">{{ detail.username }}</span>
            </n-descriptions-item>
            <n-descriptions-item :label="t('UID')">{{ detail.uid }}</n-descriptions-item>
            <n-descriptions-item :label="t('主组 GID')">{{ detail.gid }}</n-descriptions-item>
            <n-descriptions-item :label="t('注释')">{{ detail.comment || '—' }}</n-descriptions-item>
            <n-descriptions-item :label="t('家目录')" :span="2">
              <span class="sec-mono">{{ detail.home }}</span>
            </n-descriptions-item>
            <n-descriptions-item :label="t('登录 Shell')" :span="2">
              <span class="sec-mono">{{ detail.shell }}</span>
            </n-descriptions-item>
            <n-descriptions-item :label="t('普通登录用户')">
              {{ yesNoText(detail.isRegular) }}
            </n-descriptions-item>
            <n-descriptions-item :label="t('受保护账号')">
              {{ yesNoText(detail.isProtected) }}
            </n-descriptions-item>
          </n-descriptions>

          <!-- 口令状态 -->
          <h4 class="sec-drawer-section">{{ t('口令状态') }}</h4>
          <n-descriptions :column="2" label-placement="left" size="small" bordered>
            <n-descriptions-item :label="t('已锁定')">
              {{ lockedText(detail.locked) }}
            </n-descriptions-item>
            <n-descriptions-item :label="t('已设密码')">
              {{ passwordSetText(detail.passwordSet) }}
            </n-descriptions-item>
            <n-descriptions-item :label="t('空口令')">
              {{ emptyPasswordText(detail.emptyPassword) }}
            </n-descriptions-item>
          </n-descriptions>
          <div class="sec-muted sec-block-top">{{ t('面板不会显示口令哈希。') }}</div>

          <!-- 所属用户组 -->
          <h4 class="sec-drawer-section">{{ t('所属用户组') }}</h4>
          <div v-if="detail.groups.length > 0" class="sec-tag-list">
            <n-tag v-for="g in detail.groups" :key="g.name" size="small" :type="g.primary ? 'info' : 'default'">
              {{ groupTagLabel(g) }}
            </n-tag>
          </div>
          <div v-else class="sec-muted">{{ t('没有加入任何用户组。') }}</div>

          <!-- sudo 授权来源 -->
          <h4 class="sec-drawer-section">{{ t('sudo 授权来源') }}</h4>
          <div v-if="detail.sudoSources.length > 0" class="sec-list">
            <div v-for="s in detail.sudoSources" :key="s.fileName" class="sec-list-row">
              <span class="sec-mono">{{ s.fileName }}</span>
              <n-tag size="small" :type="s.managed ? 'info' : 'default'">
                {{ s.managed ? t('面板管理') : t('外部只读') }}
              </n-tag>
              <n-tag v-if="s.nopasswd" size="small" type="warning">NOPASSWD</n-tag>
              <span v-else class="sec-muted">{{ t('需密码') }}</span>
              <span class="sec-mono sec-commands">{{ commandsText(s) }}</span>
            </div>
          </div>
          <div v-else class="sec-muted">{{ t('该用户没有通过 sudoers 获得授权。') }}</div>

          <!-- SSH 公钥摘要 -->
          <h4 class="sec-drawer-section">{{ t('SSH 公钥摘要') }}</h4>
          <template v-if="detail.sshKeys === null">
            <div class="sec-muted">{{ t('公钥信息不可用。') }}</div>
          </template>
          <template v-else-if="detail.sshKeys.keys.length === 0">
            <div class="sec-muted">{{ t('该用户暂未配置公钥。') }}</div>
          </template>
          <template v-else>
            <div class="sec-muted sec-block-bottom">
              {{ t('共 {n} 把公钥（不显示公钥原文）', { n: detail.sshKeys.count }) }}
            </div>
            <div v-for="k in detail.sshKeys.keys" :key="`${k.fingerprint}-${k.line ?? 0}`" class="sec-list-row">
              <n-tag size="small" type="default">{{ dictItem(SSH_KEY_TYPE, k.type).label }}</n-tag>
              <span class="sec-mono">{{ k.fingerprint }}</span>
              <span>{{ k.comment || '—' }}</span>
            </div>
          </template>

          <!-- 登录信息 -->
          <h4 class="sec-drawer-section">{{ t('登录信息') }}</h4>
          <template v-if="detail.sessions === null">
            <div class="sec-muted">{{ t('会话信息不可用。') }}</div>
          </template>
          <template v-else-if="detail.sessions.length === 0">
            <div class="sec-muted">{{ t('当前没有活动会话。') }}</div>
          </template>
          <div v-else class="sec-list">
            <div v-for="(s, idx) in detail.sessions" :key="idx" class="sec-list-row">
              <span class="sec-mono">{{ textOrDash(s.tty) }}</span>
              <span class="sec-mono">{{ s.from }}</span>
              <span class="sec-muted">{{ s.loginAt !== null ? formatDateTime(s.loginAt) : '—' }}</span>
            </div>
          </div>
          <div class="sec-muted sec-block-top">
            {{ t('最近登录：{time}', { time: detail.lastLogin !== null ? formatDateTime(detail.lastLogin) : '—' }) }}
            · {{ t('生成时间：{time}', { time: formatDateTime(detail.generatedAt) }) }}
          </div>
        </template>
      </n-spin>

      <template #footer>
        <div class="sec-drawer-footer">
          <n-button @click="onClose">{{ t('关闭') }}</n-button>
          <template v-if="canManage && detail !== null && detail.isRegular">
            <n-tooltip :disabled="detail.locked !== null" trigger="hover">
              <template #trigger>
                <n-button
                  :disabled="detail.locked === null"
                  @click="onToggleLock(detail.locked, detail.username)"
                >
                  {{ lockButtonLabel(detail.locked) }}
                </n-button>
              </template>
              {{ t('无法读取口令状态') }}
            </n-tooltip>
            <n-button @click="emit('resetPassword', detail.username)">{{ t('重置密码') }}</n-button>
            <n-button type="error" @click="emit('deleteUser', detail)">{{ t('删除') }}</n-button>
          </template>
        </div>
      </template>
    </n-drawer-content>
  </n-drawer>
</template>

<style scoped>
.sec-drawer-header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.sec-drawer-section {
  margin: 16px 0 8px;
  font-size: 13px;
  font-weight: 600;
}
.sec-drawer-section:first-child {
  margin-top: 0;
}
.sec-drawer-footer {
  display: flex;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 10px;
}
.sec-tag-list {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.sec-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.sec-list-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  font-size: 13px;
}
.sec-commands {
  word-break: break-all;
}
.sec-block-gap {
  margin-bottom: 10px;
}
.sec-block-top {
  margin-top: 10px;
}
.sec-block-bottom {
  margin-bottom: 8px;
}
.sec-muted {
  color: var(--dg-text-3);
  font-size: 12px;
}
.sec-mono {
  font-family: var(--dg-font-mono);
}
</style>
