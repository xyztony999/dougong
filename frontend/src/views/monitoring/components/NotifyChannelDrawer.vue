<script setup lang="ts">
/**
 * 通知渠道 Drawer（PageSpec admin monitoring v1.5 6.1.2；api-monitoring.md v1.5 §4.5 / D-15 / I-16~I-19）。
 * NDrawer 右侧 720px，入口=概览页头「通知渠道」。清单（notifyChannelList，≤10 条不分页）↔ 表单（新建 / 编辑）切换。
 * admin：新建 / 编辑 / 删除 / 启停 / 发送测试消息；readonly 只读视角——无「新建渠道」、状态仅 Tag、无操作列。
 * 机密只写不回显（I-19）：编辑态机密输入框占位「已设置，留空则不修改」；全部留空提交不带 secret（保持原密文）；
 * 填写任一机密须把该类型必填机密填全（服务端按类型整体替换机密对象——只填签名密钥会丢失原 Webhook 地址）。
 * 错误处置：MON_009 → warning + 回到清单 + 重拉；MON_010 → warning；MON_011 → 名称字段错误；
 * AUTH_012 → data.fields 逐字段呈现在对应 NFormItem 下（拦截器另有统一提示）；其余由拦截器处理。
 * 发送测试后 emit('tested')，由页面重拉发送记录（Drawer 打开时）。
 */
import { computed, h, reactive, ref, watch } from 'vue'
import { NButton, NPopconfirm, NSwitch, NTag, useMessage, type DataTableColumns } from 'naive-ui'
import type { SelectOption } from 'naive-ui'
import { ApiError } from '@/api/http'
import {
  listAlertRules,
  notifyChannelCreate,
  notifyChannelDelete,
  notifyChannelDetail,
  notifyChannelList,
  notifyChannelTest,
  notifyChannelUpdate
} from '@/api/monitoring'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { NOTIFY_CHANNEL_TYPE, type NotifyChannelType } from '@/types/enums'
import { isFieldErrorList } from '@/types/auth'
import type { AlertRule } from '@/types/monitoring'
import {
  NOTIFY_CHANNEL_MAX,
  NOTIFY_NAME_MAX,
  NOTIFY_RECIPIENTS_MAX,
  alertRuleLabel,
  isHttpsUrl,
  notifySecretAnyFilled,
  notifySecretHttpsProblem,
  notifySecretIncompleteProblem,
  notifySecretRequiredProblem,
  rowsToHeaders
} from '@/types/monitoring'
import type {
  HeaderRow,
  NotifyChannel,
  NotifyChannelConfig,
  NotifyChannelSecret,
  NotifySmtpEncryption
} from '@/types/monitoring'

const show = defineModel<boolean>('show', { default: false })
const emit = defineEmits<{
  /** 已向某渠道发送测试消息（无论成败均写一条发送记录——页面据此重拉发送记录） */
  (e: 'tested'): void
}>()

const authStore = useAuthStore()
const message = useMessage()

const SMTP_PORT_DEFAULT = 587
/** 各加密方式的常用端口（切换加密方式且端口仍是常用值时随之切换；用户改过端口则不动） */
const SMTP_PORTS: Readonly<Record<NotifySmtpEncryption, number>> = {
  starttls: 587,
  ssl: 465,
  none: 25,
  auto: 587
}
const WELL_KNOWN_SMTP_PORTS: ReadonlySet<number> = new Set([25, 465, 587])
const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

/** ---- 清单 ---- */
const mode = ref<'list' | 'form'>('list')
const items = ref<NotifyChannel[]>([])
const loading = ref(false)
const rules = ref<AlertRule[]>([])
/** 发送测试中的渠道（按钮 loading 最长约 10 秒） */
const testingId = ref<number | null>(null)
/** 启停提交中的渠道（同一时刻只允许一条） */
const pendingId = ref<number | null>(null)

/** ---- 表单 ---- */
const editingId = ref<number | null>(null)
/** 编辑对象的机密是否已设置（决定机密输入框占位文案） */
const secretSet = ref(false)
const detailLoading = ref(false)
const saving = ref(false)
const formError = ref<string | null>(null)
/** 服务端 AUTH_012 逐字段错误（field → message；如 config.url / ruleIds / name） */
const fieldErrors = ref<Record<string, string>>({})

const form = reactive({
  name: '',
  type: 'smtp' as NotifyChannelType,
  enabled: true,
  ruleIds: [] as number[],
  notifyRecover: true,
  // smtp（config）
  smtpHost: '',
  smtpPort: SMTP_PORT_DEFAULT as number | null,
  smtpEncryption: 'starttls' as NotifySmtpEncryption,
  smtpUsername: '',
  smtpFrom: '',
  recipients: [] as string[],
  // webhook（config）
  webhookUrl: '',
  webhookMethod: 'POST' as 'GET' | 'POST',
  headerRows: [] as HeaderRow[],
  // wecom / dingtalk / feishu（机密）
  botWebhookUrl: '',
  signSecret: '',
  // telegram（config）
  chatId: '',
  // 机密
  smtpPassword: '',
  botToken: ''
})

const isEditing = computed(() => editingId.value !== null)
const secretPlaceholder = computed(() =>
  isEditing.value && secretSet.value ? t('已设置，留空则不修改') : undefined
)

watch(show, (open) => {
  if (!open) return
  mode.value = 'list'
  void loadChannels()
  void loadRules()
})

async function loadChannels(): Promise<void> {
  loading.value = true
  try {
    const data = await notifyChannelList()
    items.value = data.items ?? []
  } catch {
    // 错误已由拦截器统一提示；保留上次清单
  } finally {
    loading.value = false
  }
}

/** 告警规则（「绑定规则」下拉与清单 Tag 的显示名映射；失败时按「#编号」降级显示） */
async function loadRules(): Promise<void> {
  try {
    const data = await listAlertRules()
    rules.value = data.rules ?? []
  } catch {
    rules.value = []
  }
}

function ruleLabel(id: number): string {
  const rule = rules.value.find((r) => r.id === id)
  return rule === undefined ? `#${id}` : alertRuleLabel(rule)
}

/** ---- 清单：启停 / 测试 / 删除 ---- */

async function setEnabled(row: NotifyChannel, enabled: boolean): Promise<void> {
  if (pendingId.value !== null) return
  pendingId.value = row.id
  try {
    // 以行内全字段提交、不带 secret（机密保持原密文）
    await notifyChannelUpdate({
      channelId: row.id,
      name: row.name,
      enabled,
      ruleIds: row.ruleIds ?? [],
      notifyRecover: row.notifyRecover,
      config: row.config
    })
    message.success(enabled ? t('通知渠道已启用') : t('通知渠道已停用'))
    await loadChannels()
  } catch (err) {
    if (err instanceof ApiError && err.is('MON_009')) {
      message.warning(t('通知渠道不存在'))
      await loadChannels()
    }
    // 其余（AUTH_012 / AUTH_008）由拦截器统一提示
  } finally {
    pendingId.value = null
  }
}

function renderSwitch(row: NotifyChannel) {
  const sw = h(NSwitch, {
    size: 'small',
    value: row.enabled,
    loading: pendingId.value === row.id,
    disabled: pendingId.value !== null,
    'onUpdate:value': (v: boolean) => {
      if (v) void setEnabled(row, true)
    }
  })
  if (!row.enabled) return sw
  // 开 → 关须确认；关 → 开直接提交
  return h(
    NPopconfirm,
    { onPositiveClick: () => setEnabled(row, false) },
    {
      trigger: () => sw,
      default: () => t('停用后该渠道不再接收告警通知。确认停用？')
    }
  )
}

async function onTest(row: NotifyChannel): Promise<void> {
  if (testingId.value !== null) return
  testingId.value = row.id
  try {
    const res = await notifyChannelTest(row.id)
    if (res.success) {
      message.success(t('测试消息已发送（{durationMs} ms）', { durationMs: res.durationMs }))
    } else {
      message.warning(t('测试消息发送失败：{error}', { error: res.error ?? t('未知原因') }))
    }
    emit('tested')
  } catch (err) {
    if (err instanceof ApiError && err.is('MON_009')) {
      message.warning(t('通知渠道不存在'))
      await loadChannels()
    }
  } finally {
    testingId.value = null
  }
}

async function onRemove(row: NotifyChannel): Promise<void> {
  try {
    await notifyChannelDelete(row.id)
    message.success(t('已删除通知渠道'))
    await loadChannels()
  } catch (err) {
    if (err instanceof ApiError && err.is('MON_009')) {
      message.warning(t('通知渠道不存在'))
      await loadChannels()
    }
  }
}

const columns = computed<DataTableColumns<NotifyChannel>>(() => {
  const cols: DataTableColumns<NotifyChannel> = [
    { title: t('名称'), key: 'name', ellipsis: { tooltip: true } },
    {
      title: t('类型'),
      key: 'type',
      width: 104,
      render: (row) =>
        h(
          NTag,
          { size: 'small', bordered: false, type: NOTIFY_CHANNEL_TYPE[row.type]?.tag ?? 'default' },
          { default: () => NOTIFY_CHANNEL_TYPE[row.type]?.label ?? row.type }
        )
    }
  ]
  if (authStore.isAdmin) {
    cols.push({
      title: t('状态'),
      key: 'enabled',
      width: 132,
      render: (row) =>
        h('div', { class: 'status-cell' }, [
          renderSwitch(row),
          h(
            NTag,
            { size: 'small', bordered: false, type: row.enabled ? 'success' : 'default' },
            { default: () => (row.enabled ? t('启用') : t('停用')) }
          )
        ])
    })
  } else {
    cols.push({
      title: t('状态'),
      key: 'enabled',
      width: 88,
      render: (row) =>
        h(
          NTag,
          { size: 'small', bordered: false, type: row.enabled ? 'success' : 'default' },
          { default: () => (row.enabled ? t('启用') : t('停用')) }
        )
    })
  }
  cols.push(
    {
      title: t('绑定规则'),
      key: 'ruleIds',
      render: (row) => {
        const ids = row.ruleIds ?? []
        if (ids.length === 0) return h('span', { class: 'muted' }, t('全部规则'))
        return h(
          'div',
          { class: 'tag-group' },
          ids.map((id) =>
            h(NTag, { key: id, size: 'small', bordered: false }, { default: () => ruleLabel(id) })
          )
        )
      }
    },
    {
      title: t('恢复通知'),
      key: 'notifyRecover',
      width: 92,
      render: (row) => (row.notifyRecover ? t('是') : t('否'))
    },
    {
      title: t('密钥'),
      key: 'secretSet',
      width: 88,
      render: (row) =>
        h(
          NTag,
          { size: 'small', bordered: false, type: row.secretSet ? 'success' : 'default' },
          { default: () => (row.secretSet ? t('已设置') : t('未设置')) }
        )
    }
  )
  if (authStore.isAdmin) {
    cols.push({
      title: t('操作'),
      key: 'actions',
      width: 232,
      render: (row) =>
        h('div', { class: 'row-actions' }, [
          h(
            NPopconfirm,
            { onPositiveClick: () => onTest(row) },
            {
              trigger: () =>
                h(
                  NButton,
                  { size: 'tiny', loading: testingId.value === row.id, disabled: testingId.value !== null },
                  { default: () => t('发送测试消息') }
                ),
              default: () => t('向该渠道发送一条测试消息？')
            }
          ),
          h(NButton, { size: 'tiny', quaternary: true, onClick: () => onEdit(row) }, { default: () => t('编辑') }),
          h(
            NPopconfirm,
            { onPositiveClick: () => onRemove(row) },
            {
              trigger: () =>
                h(
                  NButton,
                  { size: 'tiny', type: 'error', quaternary: true },
                  { default: () => t('删除') }
                ),
              default: () => t('删除后该渠道不再接收通知，已有发送记录保留。确认删除？')
            }
          )
        ])
    })
  }
  return cols
})

/** ---- 表单 ---- */

function resetForm(): void {
  editingId.value = null
  secretSet.value = false
  formError.value = null
  fieldErrors.value = {}
  form.name = ''
  form.type = 'smtp'
  form.enabled = true
  form.ruleIds = []
  form.notifyRecover = true
  form.smtpHost = ''
  form.smtpPort = SMTP_PORT_DEFAULT
  form.smtpEncryption = 'starttls'
  form.smtpUsername = ''
  form.smtpFrom = ''
  form.recipients = []
  form.webhookUrl = ''
  form.webhookMethod = 'POST'
  form.headerRows = []
  form.botWebhookUrl = ''
  form.signSecret = ''
  form.chatId = ''
  form.smtpPassword = ''
  form.botToken = ''
}

function onCreate(): void {
  if (!authStore.isAdmin) return
  resetForm()
  mode.value = 'form'
}

function onEdit(row: NotifyChannel): void {
  if (!authStore.isAdmin || detailLoading.value) return
  void openEdit(row)
}

/** 编辑态打开先 notifyChannelDetail 回填（机密不回填——仅据 secretSet 决定占位文案） */
async function openEdit(row: NotifyChannel): Promise<void> {
  detailLoading.value = true
  try {
    const d = await notifyChannelDetail(row.id)
    resetForm()
    editingId.value = d.id
    secretSet.value = d.secretSet
    form.name = d.name
    form.type = d.type
    form.enabled = d.enabled
    form.ruleIds = [...(d.ruleIds ?? [])]
    form.notifyRecover = d.notifyRecover
    const cfg = (d.config ?? {}) as Record<string, unknown>
    if (d.type === 'smtp') {
      form.smtpHost = typeof cfg.host === 'string' ? cfg.host : ''
      form.smtpPort = typeof cfg.port === 'number' ? cfg.port : SMTP_PORT_DEFAULT
      form.smtpEncryption = isSmtpEncryption(cfg.encryption) ? cfg.encryption : 'starttls'
      form.smtpUsername = typeof cfg.username === 'string' ? cfg.username : ''
      form.smtpFrom = typeof cfg.from === 'string' ? cfg.from : ''
      form.recipients = Array.isArray(cfg.recipients) ? cfg.recipients.filter((x): x is string => typeof x === 'string') : []
    } else if (d.type === 'webhook') {
      form.webhookUrl = typeof cfg.url === 'string' ? cfg.url : ''
      form.webhookMethod = cfg.method === 'GET' ? 'GET' : 'POST'
    } else if (d.type === 'telegram') {
      form.chatId = typeof cfg.chatId === 'string' ? cfg.chatId : ''
    }
    mode.value = 'form'
  } catch (err) {
    if (err instanceof ApiError && err.is('MON_009')) {
      message.warning(t('通知渠道不存在'))
      await loadChannels()
    }
  } finally {
    detailLoading.value = false
  }
}

function isSmtpEncryption(v: unknown): v is NotifySmtpEncryption {
  return v === 'none' || v === 'starttls' || v === 'ssl' || v === 'auto'
}

const typeOptions = computed<SelectOption[]>(() =>
  (Object.keys(NOTIFY_CHANNEL_TYPE) as NotifyChannelType[]).map((value) => ({
    label: NOTIFY_CHANNEL_TYPE[value].label,
    value
  }))
)
const ruleOptions = computed<SelectOption[]>(() =>
  rules.value.map((rule) => ({ label: alertRuleLabel(rule), value: rule.id }))
)
const encryptionOptions = computed<SelectOption[]>(() => [
  { label: 'STARTTLS', value: 'starttls' },
  { label: 'SSL/TLS', value: 'ssl' },
  { label: t('不加密'), value: 'none' },
  { label: t('自动'), value: 'auto' }
])

const isSmtp = computed(() => form.type === 'smtp')
const isWebhook = computed(() => form.type === 'webhook')
/** wecom / dingtalk / feishu：只有机密字段（机器人 Webhook 地址） */
const isBot = computed(() => form.type === 'wecom' || form.type === 'dingtalk' || form.type === 'feishu')
const isTelegram = computed(() => form.type === 'telegram')

/** 切换加密方式：端口仍为常用值时跟随切换（用户已改为其他端口则保持） */
function onEncryptionChange(v: NotifySmtpEncryption): void {
  form.smtpEncryption = v
  const next = SMTP_PORTS[v]
  if (form.smtpPort === null || WELL_KNOWN_SMTP_PORTS.has(form.smtpPort)) form.smtpPort = next
}

function addHeaderRow(): void {
  form.headerRows.push({ key: '', value: '' })
}

function buildConfig(): NotifyChannelConfig {
  switch (form.type) {
    case 'smtp':
      return {
        host: form.smtpHost.trim(),
        port: form.smtpPort ?? 0,
        encryption: form.smtpEncryption,
        username: form.smtpUsername.trim(),
        from: form.smtpFrom.trim(),
        recipients: form.recipients.map((s) => s.trim()).filter((s) => s !== '')
      }
    case 'webhook':
      return { url: form.webhookUrl.trim(), method: form.webhookMethod }
    case 'telegram':
      return { chatId: form.chatId.trim() }
    default:
      return {}
  }
}

function buildSecret(): NotifyChannelSecret {
  switch (form.type) {
    case 'smtp':
      return { password: form.smtpPassword }
    case 'webhook':
      return { headers: rowsToHeaders(form.headerRows) }
    case 'wecom':
      return { webhookUrl: form.botWebhookUrl.trim() }
    case 'dingtalk':
    case 'feishu': {
      const sign = form.signSecret.trim()
      return sign === '' ? { webhookUrl: form.botWebhookUrl.trim() } : { webhookUrl: form.botWebhookUrl.trim(), signSecret: sign }
    }
    case 'telegram':
      return { botToken: form.botToken }
  }
}

/** 前端预检（服务端 AUTH_012 为最终判定）；返回首个不通过项文案，通过 → null */
function validate(): string | null {
  const name = form.name.trim()
  if (name === '') return t('请填写名称')
  if (name.length > NOTIFY_NAME_MAX) return t('名称不能超过 {max} 个字符', { max: NOTIFY_NAME_MAX })
  if (form.type === 'smtp') {
    if (form.smtpHost.trim() === '') return t('请填写服务器')
    if (form.smtpPort === null || !Number.isInteger(form.smtpPort) || form.smtpPort < 1 || form.smtpPort > 65535) {
      return t('端口须为 1 到 65535 的整数')
    }
    if (form.smtpUsername.trim() === '') return t('请填写账号')
    if (form.smtpFrom.trim() === '') return t('请填写发件人')
    if (form.recipients.length === 0) return t('请填写至少一个收件人')
    if (form.recipients.some((r) => !EMAIL_RE.test(r))) return t('收件人须为邮箱地址')
  }
  if (form.type === 'webhook' && !isHttpsUrl(form.webhookUrl)) return t('地址必须以 https 开头')
  if (form.type === 'telegram' && form.chatId.trim() === '') return t('请填写聊天 ID')
  const secret = buildSecret()
  const filled = notifySecretAnyFilled(secret, form.type)
  if (!isEditing.value) {
    const required = notifySecretRequiredProblem(secret, form.type)
    if (required !== null) return required
  } else if (filled) {
    const incomplete = notifySecretIncompleteProblem(secret, form.type)
    if (incomplete !== null) return incomplete
  }
  // 地址类机密须 https（仅在会提交机密时校验——留空=保持原密文）
  if (filled && notifySecretHttpsProblem(secret, form.type) !== null) return t('地址必须以 https 开头')
  return null
}

function fe(field: string): string | undefined {
  return fieldErrors.value[field]
}

/** AUTH_012 data.fields[] → 逐字段内联（config.* / secret.* / name / ruleIds） */
function applyFieldErrors(data: unknown): void {
  if (typeof data !== 'object' || data === null) return
  const fields = (data as { fields?: unknown }).fields
  if (!isFieldErrorList(fields)) return
  const map: Record<string, string> = {}
  for (const f of fields) map[f.field] = f.message
  fieldErrors.value = map
}

async function onSave(): Promise<void> {
  if (!authStore.isAdmin || saving.value) return
  const problem = validate()
  formError.value = problem
  if (problem !== null) return
  fieldErrors.value = {}
  saving.value = true
  const base = {
    name: form.name.trim(),
    enabled: form.enabled,
    ruleIds: form.ruleIds,
    notifyRecover: form.notifyRecover,
    config: buildConfig()
  }
  try {
    const secret = buildSecret()
    if (editingId.value === null) {
      await notifyChannelCreate({ ...base, type: form.type, secret })
      message.success(t('通知渠道已创建'))
    } else {
      // 机密全部留空 → 不带 secret（保持原密文）；填写任一 → 整体替换
      await notifyChannelUpdate({
        ...base,
        channelId: editingId.value,
        ...(notifySecretAnyFilled(secret, form.type) ? { secret } : {})
      })
      message.success(t('通知渠道已保存'))
    }
    mode.value = 'list'
    await loadChannels()
  } catch (err) {
    if (!(err instanceof ApiError)) return
    if (err.is('MON_009')) {
      message.warning(t('通知渠道不存在'))
      mode.value = 'list'
      void loadChannels()
      return
    }
    if (err.is('MON_010')) {
      message.warning(t('通知渠道最多 10 条'))
      return
    }
    if (err.is('MON_011')) {
      fieldErrors.value = { ...fieldErrors.value, name: t('名称已存在') }
      return
    }
    if (err.is('AUTH_012')) applyFieldErrors(err.data)
    // 其余错误由拦截器统一提示
  } finally {
    saving.value = false
  }
}

function onCancel(): void {
  if (saving.value) return
  mode.value = 'list'
}
</script>

<template>
  <n-drawer v-model:show="show" :width="720" placement="right">
    <n-drawer-content :title="t('通知渠道')" closable>
      <!-- 清单 -->
      <template v-if="mode === 'list'">
        <div class="list-head">
          <p class="note">
            {{ t('告警触发与解除时向这些渠道发送通知。密钥内容加密保存，保存后不再显示。最多 10 条。') }}
          </p>
          <n-button
            v-if="authStore.isAdmin"
            type="primary"
            size="small"
            :disabled="items.length >= NOTIFY_CHANNEL_MAX"
            @click="onCreate"
          >
            {{ t('新建渠道') }}
          </n-button>
        </div>
        <n-spin :show="loading">
          <n-empty v-if="items.length === 0" class="empty" :description="t('暂无通知渠道')" />
          <n-data-table
            v-else
            :columns="columns"
            :data="items"
            :row-key="(row: NotifyChannel) => row.id"
            :pagination="false"
            :bordered="false"
            size="small"
          />
        </n-spin>
        <p v-if="!authStore.isAdmin" class="note readonly-note">
          {{ t('当前是只读账号，可以查看通知渠道，不能修改。') }}
        </p>
      </template>

      <!-- 表单（admin 专属：新建 / 编辑） -->
      <n-form v-else label-placement="top" class="form" @submit.prevent>
        <n-form-item
          :label="t('名称')"
          :validation-status="fe('name') ? 'error' : undefined"
          :feedback="fe('name')"
        >
          <n-input
            v-model:value="form.name"
            :maxlength="NOTIFY_NAME_MAX"
            show-count
            :placeholder="t('例如：运维邮箱')"
            :disabled="saving"
          />
        </n-form-item>
        <n-form-item :label="t('类型')">
          <n-select v-model:value="form.type" :options="typeOptions" :disabled="isEditing || saving" />
          <span v-if="isEditing" class="field-note">{{ t('类型创建后不可修改，如需更换请删除后新建。') }}</span>
        </n-form-item>
        <n-form-item :label="t('启用')">
          <n-switch v-model:value="form.enabled" :disabled="saving" />
        </n-form-item>
        <n-form-item :label="t('绑定规则')">
          <n-select
            v-model:value="form.ruleIds"
            multiple
            clearable
            :options="ruleOptions"
            :placeholder="t('全部规则')"
            :disabled="saving"
          />
          <span class="field-note">{{ t('不选表示全部规则。') }}</span>
        </n-form-item>
        <n-form-item :label="t('告警解除时发送恢复通知')">
          <n-switch v-model:value="form.notifyRecover" :disabled="saving" />
        </n-form-item>

        <template v-if="isSmtp">
          <n-form-item
            :label="t('服务器')"
            :validation-status="fe('config.host') ? 'error' : undefined"
            :feedback="fe('config.host')"
          >
            <n-input v-model:value="form.smtpHost" :placeholder="t('例如：smtp.example.com')" :disabled="saving" />
          </n-form-item>
          <div class="two-col">
            <n-form-item
              :label="t('端口')"
              :validation-status="fe('config.port') ? 'error' : undefined"
              :feedback="fe('config.port')"
            >
              <n-input-number
                v-model:value="form.smtpPort"
                class="full"
                :min="1"
                :max="65535"
                :precision="0"
                :step="1"
                :disabled="saving"
              />
            </n-form-item>
            <n-form-item :label="t('加密方式')">
              <n-select
                :value="form.smtpEncryption"
                class="full"
                :options="encryptionOptions"
                :disabled="saving"
                @update:value="onEncryptionChange"
              />
            </n-form-item>
          </div>
          <n-form-item
            :label="t('账号')"
            :validation-status="fe('config.username') ? 'error' : undefined"
            :feedback="fe('config.username')"
          >
            <n-input v-model:value="form.smtpUsername" :disabled="saving" />
          </n-form-item>
          <n-form-item
            :label="t('发件人')"
            :validation-status="fe('config.from') ? 'error' : undefined"
            :feedback="fe('config.from')"
          >
            <n-input v-model:value="form.smtpFrom" :placeholder="t('例如：panel@example.com')" :disabled="saving" />
          </n-form-item>
          <n-form-item
            :label="t('收件人')"
            :validation-status="fe('config.recipients') ? 'error' : undefined"
            :feedback="fe('config.recipients')"
          >
            <n-dynamic-tags v-model:value="form.recipients" :max="NOTIFY_RECIPIENTS_MAX" :disabled="saving" />
            <span class="field-note">{{ t('每个标签一个邮箱，最多 {max} 个。', { max: NOTIFY_RECIPIENTS_MAX }) }}</span>
          </n-form-item>
          <n-form-item
            :label="t('密码')"
            :validation-status="fe('secret.password') ? 'error' : undefined"
            :feedback="fe('secret.password')"
          >
            <n-input
              v-model:value="form.smtpPassword"
              type="password"
              show-password-on="click"
              :placeholder="secretPlaceholder"
              :disabled="saving"
            />
          </n-form-item>
        </template>

        <template v-else-if="isWebhook">
          <n-form-item
            :label="t('Webhook 地址')"
            :validation-status="fe('config.url') ? 'error' : undefined"
            :feedback="fe('config.url')"
          >
            <n-input v-model:value="form.webhookUrl" :placeholder="t('例如：https://example.com/hook')" :disabled="saving" />
          </n-form-item>
          <n-form-item :label="t('请求方法')">
            <n-radio-group v-model:value="form.webhookMethod" :disabled="saving">
              <n-radio value="POST">POST</n-radio>
              <n-radio value="GET">GET</n-radio>
            </n-radio-group>
          </n-form-item>
          <n-form-item :label="t('自定义请求头')" :validation-status="fe('secret.headers') ? 'error' : undefined" :feedback="fe('secret.headers')">
            <div class="header-rows">
              <div v-for="(row, i) in form.headerRows" :key="i" class="header-row">
                <n-input v-model:value="row.key" :placeholder="secretPlaceholder ?? t('名称')" :disabled="saving" />
                <n-input
                  v-model:value="row.value"
                  type="password"
                  show-password-on="click"
                  :placeholder="secretPlaceholder ?? t('值')"
                  :disabled="saving"
                />
                <n-button quaternary size="small" :disabled="saving" @click="form.headerRows.splice(i, 1)">
                  {{ t('移除') }}
                </n-button>
              </div>
              <n-button size="small" dashed :disabled="saving" @click="addHeaderRow">{{ t('添加请求头') }}</n-button>
            </div>
          </n-form-item>
        </template>

        <template v-else-if="isBot">
          <n-form-item
            :label="t('机器人 Webhook 地址')"
            :validation-status="fe('secret.webhookUrl') ? 'error' : undefined"
            :feedback="fe('secret.webhookUrl')"
          >
            <n-input
              v-model:value="form.botWebhookUrl"
              type="password"
              show-password-on="click"
              :placeholder="secretPlaceholder ?? t('须以 https 开头')"
              :disabled="saving"
            />
            <span class="field-note">{{ t('地址里带着机器人的密钥，加密保存后不再显示。') }}</span>
          </n-form-item>
          <n-form-item
            v-if="form.type !== 'wecom'"
            :label="t('签名密钥')"
            :validation-status="fe('secret.signSecret') ? 'error' : undefined"
            :feedback="fe('secret.signSecret')"
          >
            <n-input
              v-model:value="form.signSecret"
              type="password"
              show-password-on="click"
              :placeholder="secretPlaceholder ?? t('可选')"
              :disabled="saving"
            />
          </n-form-item>
        </template>

        <template v-else-if="isTelegram">
          <n-form-item
            :label="t('聊天 ID')"
            :validation-status="fe('config.chatId') ? 'error' : undefined"
            :feedback="fe('config.chatId')"
          >
            <n-input v-model:value="form.chatId" :disabled="saving" />
          </n-form-item>
          <n-form-item
            :label="t('机器人令牌')"
            :validation-status="fe('secret.botToken') ? 'error' : undefined"
            :feedback="fe('secret.botToken')"
          >
            <n-input
              v-model:value="form.botToken"
              type="password"
              show-password-on="click"
              :placeholder="secretPlaceholder"
              :disabled="saving"
            />
          </n-form-item>
        </template>

        <n-alert v-if="formError !== null" type="error" class="form-error">{{ formError }}</n-alert>
      </n-form>

      <template #footer>
        <div v-if="mode === 'form'" class="footer">
          <n-button :disabled="saving" @click="onCancel">{{ t('取消') }}</n-button>
          <n-button type="primary" :loading="saving" @click="onSave">{{ t('保存') }}</n-button>
        </div>
      </template>
    </n-drawer-content>
  </n-drawer>
</template>

<style scoped>
.list-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}
.note {
  margin: 0;
  font-size: 13px;
  line-height: 1.6;
  opacity: 0.75;
}
.readonly-note {
  margin-top: 12px;
}
.empty {
  margin: 32px 0;
}
.form {
  display: flex;
  flex-direction: column;
}
.two-col {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}
.full {
  width: 100%;
}
.field-note {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.5;
  opacity: 0.65;
}
.header-rows {
  display: flex;
  flex-direction: column;
  gap: 8px;
  width: 100%;
}
.header-row {
  display: grid;
  grid-template-columns: 1fr 1fr auto;
  gap: 8px;
  align-items: center;
}
.form-error {
  margin-top: 8px;
}
.footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
:deep(.status-cell) {
  display: flex;
  align-items: center;
  gap: 8px;
}
:deep(.tag-group) {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}
:deep(.row-actions) {
  display: flex;
  gap: 8px;
}
:deep(.muted) {
  color: var(--dg-text-3);
  font-size: 13px;
}
</style>
