<script setup lang="ts">
/**
 * 部署结果弹窗（admin only）：访问入口 + warnings（https_no_certificate /
 * https_attach_failed 中文提示，未知 kind 显示 message 原文）+ 一次性凭证
 * （数据库地址/端口/库名/用户名/密码，Nextcloud 管理员账号/密码）。
 * 凭证只在创建响应里返回一次：不落库、不写入浏览器本地存储、
 * 列表不回显；每个值可复制（navigator.clipboard，失败忽略）。关闭（仅「完成」）
 * 后由父级清空并刷新列表。
 */
import { computed } from 'vue'
import { useMessage } from 'naive-ui'
import { t } from '@/i18n'
import type { DeployAppCreateData } from '@/types/deploy'
import { deployAccessIsLink, deployAccessUrl, deployWarningText } from '../check'

const props = defineProps<{ result: DeployAppCreateData | null }>()
const show = defineModel<boolean>('show', { default: false })
const emit = defineEmits<{ done: [] }>()
const message = useMessage()

const hostname = typeof window !== 'undefined' ? window.location.hostname : ''

const entryUrl = computed(() => (props.result === null ? '' : deployAccessUrl(props.result.app, hostname)))
const entryIsLink = computed(() => props.result !== null && deployAccessIsLink(props.result.app))
const credentials = computed(() => props.result?.credentials ?? null)
const hasCredentials = computed(
  () => credentials.value?.database !== undefined || credentials.value?.admin !== undefined
)
const warnings = computed(() => props.result?.warnings ?? [])

interface CredentialRow {
  key: string
  label: string
  value: string
}

const databaseRows = computed<CredentialRow[]>(() => {
  const db = credentials.value?.database
  if (db === undefined) return []
  return [
    { key: 'host', label: t('地址'), value: db.host },
    { key: 'port', label: t('端口'), value: String(db.port) },
    { key: 'name', label: t('库名'), value: db.name },
    { key: 'user', label: t('用户名'), value: db.user },
    { key: 'password', label: t('密码'), value: db.password }
  ]
})

const adminRows = computed<CredentialRow[]>(() => {
  const admin = credentials.value?.admin
  if (admin === undefined) return []
  return [
    { key: 'username', label: t('用户名'), value: admin.username },
    { key: 'password', label: t('密码'), value: admin.password }
  ]
})

const databaseHint = computed(() => {
  const db = credentials.value?.database
  return db === undefined ? '' : t('容器内连接地址为 {host}:{port}', { host: db.host, port: db.port })
})

async function copyValue(value: string): Promise<void> {
  try {
    await navigator.clipboard.writeText(value)
    message.success(t('已复制'))
  } catch {
    // 复制失败忽略（不引入额外依赖；用户可手动选中文本）
  }
}

function finish(): void {
  show.value = false
  emit('done')
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="t('部署结果')"
    style="width: 600px"
    :mask-closable="false"
    :closable="false"
    :close-on-esc="false"
  >
    <div v-if="result" class="result-body">
      <div class="result-row">
        <span class="result-label">{{ t('访问入口') }}</span>
        <a
          v-if="entryIsLink"
          class="entry-link"
          :href="entryUrl"
          target="_blank"
          rel="noopener noreferrer"
        >{{ entryUrl }}</a>
        <span v-else class="mono">{{ entryUrl }}</span>
      </div>

      <n-alert
        v-for="(warning, index) in warnings"
        :key="`${warning.kind}-${index}`"
        type="warning"
        class="result-alert"
      >
        {{ deployWarningText(warning) }}
      </n-alert>

      <template v-if="hasCredentials">
        <n-alert type="warning" class="result-alert">
          {{ t('密码只显示这一次，请立即保存') }}
        </n-alert>

        <section v-if="databaseRows.length > 0" class="cred-block">
          <h4 class="cred-title">{{ t('数据库连接信息') }}</h4>
          <p class="hint">{{ databaseHint }}</p>
          <div v-for="row in databaseRows" :key="row.key" class="cred-row">
            <span class="cred-label">{{ row.label }}</span>
            <code class="cred-value">{{ row.value }}</code>
            <n-button size="tiny" @click="copyValue(row.value)">{{ t('复制') }}</n-button>
          </div>
        </section>

        <section v-if="adminRows.length > 0" class="cred-block">
          <h4 class="cred-title">{{ t('管理员账号') }}</h4>
          <div v-for="row in adminRows" :key="row.key" class="cred-row">
            <span class="cred-label">{{ row.label }}</span>
            <code class="cred-value">{{ row.value }}</code>
            <n-button size="tiny" @click="copyValue(row.value)">{{ t('复制') }}</n-button>
          </div>
        </section>
      </template>
    </div>

    <template #footer>
      <div class="modal-footer">
        <n-button type="primary" @click="finish">{{ t('完成') }}</n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.result-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
  max-height: 60vh;
  overflow-y: auto;
}
.result-row {
  display: flex;
  align-items: baseline;
  gap: 12px;
  flex-wrap: wrap;
}
.result-label {
  font-size: 13px;
  font-weight: 500;
  color: var(--dg-text-1);
}
.entry-link {
  color: var(--dg-primary);
  text-decoration: none;
  word-break: break-all;
}
.entry-link:hover {
  text-decoration: underline;
}
.mono {
  font-family: var(--dg-font-mono);
  font-size: 13px;
  color: var(--dg-text-2);
  word-break: break-all;
}
.result-alert {
  margin: 0;
}
.cred-block {
  padding: 10px 12px;
  border: 1px solid var(--dg-line);
  border-radius: 8px;
  background: var(--dg-surface-2);
}
.cred-title {
  margin: 0 0 4px;
  font-size: 13px;
  font-weight: 600;
  color: var(--dg-text-1);
}
.hint {
  margin: 0 0 8px;
  font-size: 12px;
  color: var(--dg-text-3);
}
.cred-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 0;
}
.cred-label {
  flex: 0 0 64px;
  font-size: 12px;
  color: var(--dg-text-3);
}
.cred-value {
  flex: 1;
  min-width: 0;
  font-family: var(--dg-font-mono);
  font-size: 12px;
  color: var(--dg-text-1);
  word-break: break-all;
}
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
