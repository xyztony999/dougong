<script setup lang="ts">
/**
 * 新建站点弹窗（PageSpec 4.1 + v1.7 4.5.2；siteCreate / v3.5 D-29 ④）。
 * 字段按 type 条件显隐：static=根目录必填 / php_fpm=PHP 版本 + pool（按版本分组；
 * pool 选择器旁「新建 pool」内嵌表单——复用 phpPoolCreate 并携带当前 phpVersion，先建 pool
 * 再建站、建站不自动提交；pool 失败就地提示、建站表单保持打开且已填内容不丢；
 * 成功后自动选中新 pool；建站提交失败不回滚已建成 pool）/ reverse_proxy=上游 + 高级选项。
 * 已装版本为空时不渲染 PHP 版本与 Pool 行并提示「尚未安装 PHP，请先到环境管理安装」；
 * versionSourceAvailable=false 时版本选择禁用并提示「PHP 版本清单读取失败，请稍后刷新重试」。
 * SITE_005 unmanaged=true / SITE_020 / SITE_003 等沿用既有分流。
 */
import { computed, h, reactive, ref, watch } from 'vue'
import type { VNode } from 'vue'
import { NTooltip, useDialog, useMessage } from 'naive-ui'
import type { FormInst, FormRules, SelectOption } from 'naive-ui'
import { phpPoolCreate, phpPoolsList, siteCreate } from '@/api/site'
import { ApiError } from '@/api/http'
import { useAuthStore } from '@/stores/auth'
import { useSitesStore } from '@/stores/site'
import { SITE_TYPE, WEB_SERVER, dictItem } from '@/types/enums'
import type { SiteType, WebServer } from '@/types/enums'
import type {
  PhpPoolItem,
  PhpVersionOption,
  SiteRollbackData
} from '@/types/site'
import {
  hasCapability,
  isSiteRollbackData,
  normalizeSiteDuplicateData,
  normalizeWebServer,
  sortPhpVersions,
  webServerCapabilities,
  webServerReasonText,
  webServerStatusOf,
  webServersOrFallback
} from '@/types/site'
import { t } from '@/i18n'
import { siteActionError } from '../errors'
import {
  classifyPhpPoolError,
  emptyPhpPoolErrors,
  emptyPhpPoolForm,
  hasPhpPoolFormErrors,
  phpPoolFormChanged,
  phpPoolPayloadFromForm,
  poolServiceNotRunningText,
  sortPhpPools,
  validatePhpPoolForm,
  type PhpPoolFormErrors,
  type PhpPoolFormState
} from '../phpPoolMeta'
import PhpPoolFormFields from './PhpPoolFormFields.vue'
import RollbackDiffModal from './RollbackDiffModal.vue'

const show = defineModel<boolean>('show', { default: false })

const emit = defineEmits<{
  /** 创建成功（页面刷新列表） */
  created: []
  /** SITE_005 查看已有站点引导 */
  'view-site': [siteId: string]
  /** SITE_005 unmanaged=true：查看已移出的站点（不自动重新纳入） */
  'view-unmanaged': []
  /** SITE_020：关闭弹窗并刷新列表（更新加载提示条） */
  'refresh-list': []
}>()

const message = useMessage()
const dialog = useDialog()
const authStore = useAuthStore()
const sitesStore = useSitesStore()
const formRef = ref<FormInst | null>(null)
const saving = ref(false)
const rollback = ref<SiteRollbackData | null>(null)

interface CreateForm {
  webServer: WebServer
  type: SiteType
  serverNames: string[]
  listen: string
  root: string
  poolName: string | null
  phpVersion: string
  upstream: string
  hostHeader: string
  websocket: boolean
}

function emptyCreateForm(): CreateForm {
  return {
    webServer: 'nginx',
    type: 'static',
    serverNames: [],
    listen: '80',
    root: '',
    poolName: null,
    phpVersion: '',
    upstream: '',
    hostHeader: '',
    websocket: false
  }
}

const form = ref<CreateForm>(emptyCreateForm())

/** ---- v3.6 Web 服务器后端选择（默认 nginx；不可用禁用并 tooltip 原因；Apache/Caddy 仅静态/反代） ---- */

const backendList = computed(() =>
  webServersOrFallback(sitesStore.webServers, sitesStore.nginxAvailable)
)

const backendOptions = computed<SelectOption[]>(() =>
  backendList.value.map((ws) => ({
    label: dictItem(WEB_SERVER, ws.type).label,
    value: ws.type,
    disabled: !ws.available
  }))
)

function renderBackendLabel(option: SelectOption): VNode {
  const ws = normalizeWebServer(option.value)
  const status = webServerStatusOf(backendList.value, ws)
  const text = dictItem(WEB_SERVER, ws).label
  if (status !== null && !status.available) {
    return h(NTooltip, null, {
      trigger: () =>
        h('span', { class: 'backend-unavailable' }, `${text}（${t('不可用')}）`),
      default: () => webServerReasonText(status.reason)
    })
  }
  return h('span', null, text)
}

const selectedCaps = computed(() =>
  webServerCapabilities(backendList.value, form.value.webServer)
)
const phpSupported = computed(() => hasCapability(selectedCaps.value, 'php_fpm'))

function renderTypeLabel(option: SelectOption): VNode {
  const value = option.value as SiteType
  const label = SITE_TYPE[value].label
  if (value === 'php_fpm' && !phpSupported.value) {
    return h(NTooltip, null, {
      trigger: () => h('span', { class: 'backend-unavailable' }, label),
      default: () => t('当前 Web 服务器不支持 PHP 站点')
    })
  }
  return h('span', null, label)
}

const typeOptions = computed<SelectOption[]>(() =>
  (Object.keys(SITE_TYPE) as SiteType[]).map((v) => ({
    label: SITE_TYPE[v].label,
    value: v,
    disabled: v === 'php_fpm' && !phpSupported.value
  }))
)

/** ---- php-fpm 版本与 pool 清单（v3.5 每次请求实时读取：切到 php_fpm 即重拉） ---- */
const pools = ref<PhpPoolItem[]>([])
const phpVersions = ref<PhpVersionOption[]>([])
const defaultPhpVersion = ref<string | null>(null)
const versionSourceAvailable = ref(true)
const poolsLoading = ref(false)

const installedVersions = computed(() => sortPhpVersions(phpVersions.value))
const versionOptions = computed<SelectOption[]>(() =>
  installedVersions.value.map((v) => ({
    label: v.default ? t('{version}（默认）', { version: v.version }) : v.version,
    value: v.version
  }))
)
/** 当前版本下的 pool 清单；版本清单读取失败时退回全部 pool（pool 清单照常返回） */
const selectablePools = computed(() =>
  versionSourceAvailable.value
    ? pools.value.filter((p) => p.phpVersion === form.value.phpVersion)
    : pools.value
)
const poolOptions = computed<SelectOption[]>(() =>
  selectablePools.value.map((p) => ({
    label: t('{name}（{socket}）', { name: p.name, socket: p.socket }),
    value: p.name
  }))
)

async function loadPools(): Promise<void> {
  poolsLoading.value = true
  try {
    const data = await phpPoolsList()
    pools.value = sortPhpPools(data.pools ?? [])
    phpVersions.value = sortPhpVersions(data.phpVersions ?? [])
    defaultPhpVersion.value = data.defaultPhpVersion ?? null
    versionSourceAvailable.value = data.versionSourceAvailable !== false
    if (versionSourceAvailable.value) {
      if (installedVersions.value.length === 0) {
        form.value.phpVersion = ''
        form.value.poolName = null
      } else if (!installedVersions.value.some((v) => v.version === form.value.phpVersion)) {
        form.value.phpVersion = defaultPhpVersion.value ?? installedVersions.value[0]?.version ?? ''
        form.value.poolName = null
      }
      if (
        form.value.poolName !== null &&
        !selectablePools.value.some((p) => p.name === form.value.poolName)
      ) {
        form.value.poolName = null
      }
    }
  } catch {
    // 网络等错误已由拦截器提示；版本清单读取失败按 versionSourceAvailable=false 如实呈现
    // （不虚构候选，不误报「尚未安装 PHP」；提交按钮禁用）
    pools.value = []
    phpVersions.value = []
    versionSourceAvailable.value = false
  } finally {
    poolsLoading.value = false
  }
}

/** ---- 校验（SITE_006/007/008 前端预校验） ---- */

const DOMAIN_RE = /^[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$/
const UPSTREAM_RE = /^https?:\/\/[^\s/]+(?::\d{1,5})?(?:[/?#]\S*)?$/

function listenError(value: string): string | null {
  const parts = value.split(',').map((s) => s.trim()).filter((s) => s !== '')
  if (parts.length === 0) return t('请输入监听端口')
  for (const p of parts) {
    if (!/^\d+$/.test(p)) return t('端口须为数字（多值用逗号分隔）')
    const n = Number(p)
    if (n < 1 || n > 65535) return t('端口范围 1~65535（SITE_006）')
  }
  return null
}

const rules = computed<FormRules>(() => ({
  serverNames: [
    {
      validator: (_rule, value: string[]) =>
        value.length > 0 && value.every((d) => DOMAIN_RE.test(d)),
      message: t('至少 1 个合法域名（不允许空值、空格或通配符，SITE_007）'),
      trigger: ['blur', 'change']
    }
  ],
  listen: [
    {
      validator: (_rule, value: string) => listenError(value) === null,
      message: t('监听端口非法：逗号分隔，每项 1~65535（SITE_006）'),
      trigger: ['blur', 'input']
    }
  ],
  root:
    form.value.type === 'static'
      ? [{ required: true, message: t('静态站点须填写根目录'), trigger: ['blur', 'input'] }]
      : [],
  phpVersion:
    form.value.type === 'php_fpm' && versionSourceAvailable.value && installedVersions.value.length > 0
      ? [{ required: true, message: t('PHP 站点须选择 PHP 版本'), trigger: ['blur', 'change'] }]
      : [],
  poolName:
    form.value.type === 'php_fpm'
      ? [{ required: true, message: t('PHP 站点须选择 php-fpm pool'), trigger: ['blur', 'change'] }]
      : [],
  upstream:
    form.value.type === 'reverse_proxy'
      ? [
          {
            validator: (_rule, value: string) => UPSTREAM_RE.test(value),
            message: t('上游地址须为 http(s)://host[:port] 形态（SITE_008）'),
            trigger: ['blur', 'input']
          }
        ]
      : []
}))

/** 已装版本为空 / pool 清单为空 / 版本清单读取失败且无 pool → 禁用提交（如实提示） */
const poolsBlocked = computed(() => {
  if (form.value.type !== 'php_fpm') return false
  if (!versionSourceAvailable.value) return pools.value.length === 0
  if (installedVersions.value.length === 0) return true
  return selectablePools.value.length === 0
})
const submitDisabled = computed(() => poolsBlocked.value || saving.value)
/** PHP 版本与 pool 行：已装版本为空时不渲染；versionSourceAvailable=false 时保留禁用态版本选择 */
const showPhpFields = computed(
  () =>
    form.value.type === 'php_fpm' &&
    (installedVersions.value.length > 0 || !versionSourceAvailable.value)
)
const showNoPhpAlert = computed(
  () => form.value.type === 'php_fpm' && versionSourceAvailable.value && installedVersions.value.length === 0
)

function onPhpVersionChange(value: string | null): void {
  const next = value ?? ''
  if (next === form.value.phpVersion) return
  form.value.phpVersion = next
  form.value.poolName = null
  if (inlinePoolOpen.value) {
    Object.assign(inlinePoolForm, emptyPhpPoolForm(next))
    inlinePoolErrors.value = emptyPhpPoolErrors()
    clearInlineAlerts()
  }
}

/** ---- 就地新建 pool（建站弹窗内嵌；先建 pool 再建站，建站不自动提交） ---- */

const inlinePoolOpen = ref(false)
const inlinePoolForm = reactive<PhpPoolFormState>(emptyPhpPoolForm())
const inlinePoolErrors = ref<PhpPoolFormErrors>(emptyPhpPoolErrors())
const inlinePoolSubmitting = ref(false)
const inlinePoolAlert = ref('')
const inlinePoolConfigErrors = ref<string[]>([])
const inlinePoolConfigDiff = ref('')
/** SITE_024（配置已保存但服务未能重启）提示条 */
const inlinePoolNotice = ref('')

const canCreateInlinePool = computed(
  () =>
    authStore.isAdmin &&
    form.value.type === 'php_fpm' &&
    versionSourceAvailable.value &&
    installedVersions.value.length > 0 &&
    form.value.phpVersion !== ''
)

function clearInlineAlerts(): void {
  inlinePoolAlert.value = ''
  inlinePoolConfigErrors.value = []
  inlinePoolConfigDiff.value = ''
}

function toggleInlinePool(): void {
  if (inlinePoolOpen.value) {
    if (inlinePoolSubmitting.value) return
    inlinePoolOpen.value = false
    clearInlineAlerts()
    return
  }
  if (!canCreateInlinePool.value) return
  Object.assign(inlinePoolForm, emptyPhpPoolForm(form.value.phpVersion))
  inlinePoolErrors.value = emptyPhpPoolErrors()
  clearInlineAlerts()
  inlinePoolOpen.value = true
}

function applyInlineFieldErrors(fieldErrors: Record<string, string>): void {
  const next = emptyPhpPoolErrors()
  const keys = Object.keys(next) as Array<keyof PhpPoolFormErrors>
  for (const [field, msg] of Object.entries(fieldErrors)) {
    if ((keys as string[]).includes(field)) {
      next[field as keyof PhpPoolFormErrors] = msg
    } else {
      inlinePoolAlert.value = inlinePoolAlert.value === '' ? msg : `${inlinePoolAlert.value}；${msg}`
    }
  }
  inlinePoolErrors.value = next
}

async function submitInlinePool(): Promise<void> {
  if (!canCreateInlinePool.value || inlinePoolSubmitting.value) return
  const checked = validatePhpPoolForm(inlinePoolForm, { isCreate: true })
  if (!phpPoolFormChanged(emptyPhpPoolForm(inlinePoolForm.phpVersion), inlinePoolForm)) {
    checked.values = t('请至少修改一项')
  }
  inlinePoolErrors.value = checked
  if (hasPhpPoolFormErrors(checked)) return
  inlinePoolSubmitting.value = true
  clearInlineAlerts()
  const payload = phpPoolPayloadFromForm(inlinePoolForm)
  try {
    const result = await phpPoolCreate(payload)
    message.success(t('pool 已保存'))
    if (result.serviceRestarted === false) message.warning(poolServiceNotRunningText())
    await loadPools()
    form.value.phpVersion = payload.phpVersion
    form.value.poolName = payload.name
    inlinePoolOpen.value = false
  } catch (e) {
    const info = classifyPhpPoolError(e)
    if (info.kind === 'field') {
      applyInlineFieldErrors(info.fieldErrors)
      return
    }
    if (info.kind === 'config_invalid') {
      inlinePoolAlert.value = info.message
      inlinePoolConfigErrors.value = info.configError?.errors ?? []
      inlinePoolConfigDiff.value = info.configError?.diff ?? ''
      if (info.configError?.reasonText) {
        inlinePoolAlert.value = `${info.message}：${info.configError.reasonText}`
      }
      return
    }
    if (info.kind === 'reload_failed') {
      // SITE_024：配置已保存、服务未能重启——pool 已落盘，刷新清单并自动选中
      message.error(info.message)
      inlinePoolNotice.value = info.message
      await loadPools()
      form.value.phpVersion = payload.phpVersion
      form.value.poolName = payload.name
      inlinePoolOpen.value = false
      return
    }
    inlinePoolAlert.value = info.message
  } finally {
    inlinePoolSubmitting.value = false
  }
}

watch(
  () => form.value.type,
  (t) => {
    if (t === 'php_fpm') void loadPools()
    else {
      inlinePoolOpen.value = false
      clearInlineAlerts()
    }
  }
)

// v3.6：切换后端时若当前类型不被支持 → 自动改回 static 并提示
watch(
  () => form.value.webServer,
  () => {
    if (form.value.type === 'php_fpm' && !phpSupported.value) {
      form.value.type = 'static'
      message.warning(t('当前 Web 服务器不支持 PHP 站点，站点类型已切换为静态站点'))
    }
    if (!phpSupported.value) {
      inlinePoolOpen.value = false
      clearInlineAlerts()
    }
  }
)

watch(show, (open) => {
  // 右上角关闭与「取消」都把 show 置 false；在这里清表单，两条路径一致。
  if (!open) {
    resetForm()
    return
  }
  if (form.value.type === 'php_fpm') void loadPools()
})

function resetForm(): void {
  form.value = emptyCreateForm()
  pools.value = []
  phpVersions.value = []
  defaultPhpVersion.value = null
  versionSourceAvailable.value = true
  poolsLoading.value = false
  inlinePoolOpen.value = false
  Object.assign(inlinePoolForm, emptyPhpPoolForm())
  inlinePoolErrors.value = emptyPhpPoolErrors()
  inlinePoolSubmitting.value = false
  clearInlineAlerts()
  inlinePoolNotice.value = ''
  formRef.value?.restoreValidation()
}

function onClose(v: boolean): void {
  // n-modal 受控：右上角关闭只发 update:show，不写 show 则弹窗保持打开。
  show.value = v
}

async function onSubmit(): Promise<void> {
  await formRef.value?.validate()
  saving.value = true
  try {
    const f = form.value
    const data = await siteCreate({
      type: f.type,
      serverNames: f.serverNames,
      listen: f.listen,
      root: f.type === 'static' ? f.root : undefined,
      poolName: f.type === 'php_fpm' ? (f.poolName ?? undefined) : undefined,
      phpVersion:
        f.type === 'php_fpm' && f.phpVersion !== '' ? f.phpVersion : undefined,
      upstream: f.type === 'reverse_proxy' ? f.upstream : undefined,
      hostHeader: f.type === 'reverse_proxy' && f.hostHeader !== '' ? f.hostHeader : undefined,
      websocket: f.type === 'reverse_proxy' ? f.websocket : undefined,
      webServer: f.webServer
    })
    let toast = t('站点已创建并生效')
    if (f.webServer !== 'nginx') {
      // v3.6：Apache/Caddy 面板片段建站追加写入目录
      if (data.sourceDir !== undefined) {
        toast += t('，已写入 {dir}', { dir: data.sourceDir })
      }
    } else if (sitesStore.coverage?.fallback === true && data.sourceDir !== undefined) {
      // v1.4：未能按加载结论择定目录（coverage.fallback=true）时追加落点核对提示
      toast += t('；配置已写入 {dir}（未能确认该目录是否被 nginx 加载，请核对页面提示）', {
        dir: data.sourceDir
      })
    }
    message.success(toast, { duration: 8000, closable: true })
    show.value = false
    resetForm()
    emit('created')
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('SITE_005')) {
        const dup = normalizeSiteDuplicateData(e.data)
        const existingWsRaw = (e.data as { webServer?: unknown } | null)?.webServer
        const existingWs =
          typeof existingWsRaw === 'string' && existingWsRaw !== '' && existingWsRaw !== 'nginx'
            ? dictItem(WEB_SERVER, normalizeWebServer(existingWsRaw)).label
            : ''
        const wsNote =
          existingWs !== '' ? t('（该站点由 {backend} 提供）', { backend: existingWs }) : ''
        if (dup.unmanaged) {
          // v1.5 W-06：命中「已移出管理」的站点——提示并提供入口，不自动重新纳入；
          // 建站弹窗保持打开供修改域名或取消
          dialog.warning({
            title: t('站点已存在'),
            content: t(
              '这个站点之前被移出管理，同域名+监听端口已被它占用。可在「已移出的站点」中查看；是否重新加入管理由你在那里确认。{note}',
              { note: wsNote }
            ),
            positiveText: t('查看已移出的站点'),
            negativeText: t('留在本页修改'),
            onPositiveClick: () => {
              emit('view-unmanaged')
            }
          })
          return
        }
        dialog.error({
          title: t('站点已存在'),
          content: t('同域名+监听端口的站点已存在{note}，可直接查看已有站点。', { note: wsNote }),
          positiveText: dup.existingSiteId !== null ? t('查看已有站点') : t('关闭'),
          negativeText: t('关闭'),
          onPositiveClick: () => {
            if (dup.existingSiteId !== null) {
              show.value = false
              emit('view-site', dup.existingSiteId)
            }
          }
        })
        return
      }
      if (e.is('SITE_020')) {
        // nginx 没有已加载且可写的站点目录：关闭弹窗、刷新列表以更新加载提示条
        message.error(t('nginx 没有加载任何可用于写入站点配置的目录，暂时无法新建站点'))
        show.value = false
        resetForm()
        emit('refresh-list')
        return
      }
      if (e.is('SITE_030')) {
        // v3.6：所选 Web 服务器不可用（正常 UI 已禁用不可用选项；兜底提示并刷新列表重算后端状态）
        const info = siteActionError(e)
        message.error(info !== null ? info.text : t('所选 Web 服务器不可用'))
        emit('refresh-list')
        return
      }
      if (e.is('SITE_003')) {
        if (isSiteRollbackData(e.data)) {
          rollback.value = e.data
          return
        }
      }
      const info = siteActionError(e)
      if (info !== null) {
        if (info.output !== undefined) {
          dialog.error({ title: info.text, content: info.output })
        } else message.error(info.text)
      }
    }
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <n-modal
    :show="show"
    preset="card"
    :title="t('新建站点')"
    style="width: 560px"
    :mask-closable="false"
    @update:show="onClose"
  >
    <n-form ref="formRef" :model="form" :rules="rules" label-placement="top">
      <!-- v3.6 Web 服务器选择（默认 nginx；不可用后端禁用并 tooltip 原因；建站后不可更换） -->
      <n-form-item :label="t('Web 服务器')" path="webServer">
        <n-select
          v-model:value="form.webServer"
          :options="backendOptions"
          :render-label="renderBackendLabel"
        />
        <div class="field-hint">{{ t('建站后不能更换 Web 服务器') }}</div>
      </n-form-item>
      <n-form-item :label="t('站点类型')" path="type">
        <n-select v-model:value="form.type" :options="typeOptions" :render-label="renderTypeLabel" />
      </n-form-item>
      <n-form-item :label="t('域名（首个为主域名）')" path="serverNames">
        <n-dynamic-tags v-model:value="form.serverNames" />
      </n-form-item>
      <n-form-item :label="t('监听端口（多值逗号分隔）')" path="listen">
        <n-input v-model:value="form.listen" :placeholder="t('如 80 或 80,443 ssl')" @keydown.enter.prevent />
      </n-form-item>
      <n-form-item v-if="form.type === 'static'" :label="t('根目录')" path="root">
        <n-input v-model:value="form.root" placeholder="/var/www/example" @keydown.enter.prevent />
      </n-form-item>

      <!-- PHP 版本（v3.5：仅已装版本非空时渲染；versionSourceAvailable=false 时禁用并提示） -->
      <n-form-item
        v-if="showPhpFields"
        :label="t('PHP 版本')"
        path="phpVersion"
      >
        <n-select
          :value="form.phpVersion"
          :options="versionOptions"
          :loading="poolsLoading"
          :disabled="!versionSourceAvailable || poolsLoading"
          :placeholder="
            versionSourceAvailable
              ? t('选择已安装的 PHP 版本')
              : t('PHP 版本清单读取失败，请稍后刷新重试')
          "
          @update:value="onPhpVersionChange"
        />
      </n-form-item>
      <n-form-item v-if="showPhpFields" label="PHP-FPM Pool" path="poolName">
        <div class="pool-row">
          <n-select
            v-model:value="form.poolName"
            class="pool-select"
            :options="poolOptions"
            :loading="poolsLoading"
            :disabled="poolsLoading || poolsBlocked"
            :placeholder="t('选择本机 pool（实时读取）')"
          />
          <n-button
            v-if="canCreateInlinePool"
            size="small"
            :disabled="inlinePoolSubmitting"
            @click="toggleInlinePool"
          >
            {{ inlinePoolOpen ? t('收起新建 pool') : t('新建 pool') }}
          </n-button>
        </div>
      </n-form-item>

      <n-alert
        v-if="showPhpFields && !versionSourceAvailable"
        type="warning"
        :show-icon="true"
        class="pool-empty"
      >
        {{ t('PHP 版本清单读取失败，请稍后刷新重试') }}
      </n-alert>
      <n-alert
        v-if="showNoPhpAlert"
        type="warning"
        :show-icon="true"
        class="pool-empty"
      >
        {{ t('尚未安装 PHP，请先到环境管理安装') }}
        <router-link to="/env">{{ t('去环境管理安装') }}</router-link>
      </n-alert>
      <n-alert
        v-else-if="form.type === 'php_fpm' && poolsBlocked"
        type="warning"
        :show-icon="true"
        class="pool-empty"
      >
        {{ t('未检出 php-fpm pool。可以先在下方「新建 pool」，或到服务器上配置 pool 后重试。') }}
      </n-alert>

      <n-alert
        v-if="inlinePoolNotice !== ''"
        type="warning"
        closable
        class="pool-empty"
        @close="inlinePoolNotice = ''"
      >
        {{ inlinePoolNotice }}
        <router-link to="/env/php_fpm" class="inline-link">{{ t('到环境管理重启 PHP-FPM') }}</router-link>
      </n-alert>

      <!-- 就地新建 pool（v1.7 W-03：内嵌表单，phpVersion 锁定为当前所选版本；先建 pool 再建站） -->
      <div v-if="inlinePoolOpen" class="inline-pool">
        <div class="inline-title">{{ t('就地新建 pool') }}</div>
        <php-pool-form-fields
          :form="inlinePoolForm"
          :errors="inlinePoolErrors"
          :is-create="true"
          :version-options="versionOptions"
          :version-locked="true"
          :disabled="inlinePoolSubmitting"
        />
        <n-alert
          v-if="inlinePoolAlert !== ''"
          type="error"
          :title="inlinePoolAlert"
          class="inline-notice"
        >
          <n-collapse v-if="inlinePoolConfigErrors.length > 0 || inlinePoolConfigDiff !== ''">
            <n-collapse-item :title="t('检测输出')" name="detail">
              <pre v-if="inlinePoolConfigErrors.length > 0" class="detect-out">{{ inlinePoolConfigErrors.join('\n') }}</pre>
              <pre v-if="inlinePoolConfigDiff !== ''" class="detect-out">{{ inlinePoolConfigDiff }}</pre>
            </n-collapse-item>
          </n-collapse>
        </n-alert>
        <div class="inline-actions">
          <n-button size="small" :disabled="inlinePoolSubmitting" @click="toggleInlinePool">
            {{ t('取消') }}
          </n-button>
          <n-button
            size="small"
            type="primary"
            :loading="inlinePoolSubmitting"
            :disabled="inlinePoolSubmitting"
            @click="submitInlinePool"
          >
            {{ t('保存并重启服务') }}
          </n-button>
        </div>
      </div>

      <template v-if="form.type === 'reverse_proxy'">
        <n-form-item :label="t('上游地址')" path="upstream">
          <n-input v-model:value="form.upstream" placeholder="http://127.0.0.1:8080" @keydown.enter.prevent />
        </n-form-item>
        <n-collapse class="advanced">
          <n-collapse-item :title="t('高级选项')" name="advanced">
            <n-form-item :label="t('Host 头（可空）')" path="hostHeader">
              <n-input v-model:value="form.hostHeader" :placeholder="t('默认沿用原 Host')" @keydown.enter.prevent />
            </n-form-item>
            <n-form-item :label="t('WebSocket 转发')" path="websocket">
              <n-switch v-model:value="form.websocket" />
            </n-form-item>
          </n-collapse-item>
        </n-collapse>
      </template>
    </n-form>
    <template #footer>
      <div class="footer">
        <n-button @click="show = false">{{ t('取消') }}</n-button>
        <n-button type="primary" :loading="saving" :disabled="submitDisabled" @click="onSubmit">
          {{ t('创建并生效') }}
        </n-button>
      </div>
    </template>
    <rollback-diff-modal :data="rollback" @close="rollback = null" />
  </n-modal>
</template>

<style scoped>
.footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
.pool-row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
}
.pool-select {
  flex: 1;
  min-width: 0;
}
.pool-empty {
  margin-bottom: 12px;
}
.field-hint {
  margin-top: 4px;
  font-size: 12px;
  opacity: 0.65;
}
.backend-unavailable {
  opacity: 0.55;
}
.advanced {
  margin-bottom: 4px;
}
.inline-pool {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-bottom: 12px;
  padding: 12px;
  border: 1px dashed var(--dg-line);
  border-radius: 8px;
}
.inline-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--dg-text-1);
}
.inline-notice {
  margin: 0;
}
.inline-link {
  margin-left: 8px;
}
.inline-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
.detect-out {
  margin: 0;
  padding: 8px 10px;
  border-radius: 6px;
  background: var(--dg-surface-2);
  font-family: var(--dg-font-mono);
  font-size: 12px;
  line-height: 1.5;
  max-height: 220px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
