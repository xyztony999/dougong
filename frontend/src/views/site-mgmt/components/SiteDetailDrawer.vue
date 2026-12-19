<script setup lang="ts">
/**
 * 站点详情 Drawer（PageSpec 4.4，hybrid 宿主 site-list；width 640）。
 * 顶部：serverNames 标题 + 来源 tag（v1.4，面板创建/存量导入+旧版建站标注）+ enabled
 * 开关（admin：NSwitch+NPopconfirm；readonly 只读 tag）。
 * server 块级切换（v0.7.0，D-17 代码对齐补记五条边界）：多块聚合条目（blocks>1）在
 * 标题/开关之下、Card 之上渲染「server 块清单」区（只读行：siteId/监听/启停/证书引用，
 * 当前块高亮；两角色可见可切换）——点击某块只重发 detail 与日志（GET 读操作，不写任何
 * 配置）；「当前块」初值=打开抽屉时传入的 siteId（列表行=组内首块，展开块清单点击=该块）；
 * 顶部启停开关呈现所选块的 enabled（取 blocks[] 对应项，非组级聚合值），启停写操作作用
 * 于所选块 siteId，成功后按响应 siteId 回写该块并刷新列表；抽屉内全部按 siteId 寻址的
 * 操作（基本信息编辑、反代更新、安全响应头开关、查看配置源文件、终点动作、日志定位）
 * 一律作用于所选块；写请求进行中禁用切换；迟到响应按 siteId 比对丢弃。
 * Card：基本信息（admin 编辑态 siteUpdate）/ 反向代理（admin 反代站点编辑 proxyUpdate——
 * M3 验收主场景，成功反馈含「其余站点无变化」R-16 语义）/ 证书（呈现所选块证书引用，
 * 未托管 orange 提示 + 去证书页路由链接）/ 安全响应头（v1.4 D-27：状态 tag + admin
 * NSwitch+NPopconfirm 开关，SITE_015 内联提示并回弹）/ location 只读清单 / Raw 块只读
 * （R-07 原样保留提示 + admin 源码编辑链接）/ 日志（NTabs access/error + 行数
 * 100/500/1000 + 刷新；两角色可看）。
 * 底部终点动作区（v1.4，admin only）：按来源一项（panel→删除站点 / existing→移出管理），
 * 点击仅 emit('remove') 由宿主打开弹窗（不自带执行）。
 * SITE_003 → 共用回滚 diff 弹窗；SITE_004 → output 弹窗；SITE_011 → 日志空态如实呈现。
 */
import { computed, nextTick, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useDialog, useMessage } from 'naive-ui'
import type { DataTableColumns, FormInst, FormRules } from 'naive-ui'
import {
  logTail,
  proxyUpdate,
  siteDetail as fetchSiteDetail,
  siteDisable,
  siteEnable,
  siteSecurityHeaders,
  siteUpdate
} from '@/api/site'
import { ApiError } from '@/api/http'
import { useAuthStore } from '@/stores/auth'
import { CERT_STATUS, SITE_ENABLED, SITE_ORIGIN, dictItem } from '@/types/enums'
import type { SiteLogType } from '@/types/enums'
import type { LogTailData, SiteBlock, SiteDetail, SiteRollbackData } from '@/types/site'
import {
  applyToggleResult,
  currentBlockOf,
  isSiteRollbackData,
  securityHeadersState,
  securityHeadersToast
} from '@/types/site'
import { t } from '@/i18n'
import { siteActionError } from '../errors'
import RollbackDiffModal from './RollbackDiffModal.vue'

const props = defineProps<{
  /** 目标站点块（null=关闭态；即「当前块」初值——列表行=组内首块，展开块清单点击=该块） */
  siteId: string | null
  /** 打开即定位日志 Card（operList「日志」便捷入口） */
  initialLog: boolean
}>()

const emit = defineEmits<{
  /** 任一写动作成功（页面重拉列表投影，D-01 实况） */
  'list-changed': []
  /** 底部终点动作（v1.4）：宿主打开删除/移出管理弹窗（本组件不自带执行） */
  remove: [payload: { siteId: string; primaryDomain: string }]
}>()

const show = defineModel<boolean>('show', { default: false })

const router = useRouter()
const authStore = useAuthStore()
const message = useMessage()
const dialog = useDialog()

const detail = ref<SiteDetail | null>(null)
const detailLoading = ref(false)
/** SITE_002 站点不存在（面板外改动） */
const detailNotFound = ref(false)
/**
 * 当前块 siteId（v0.7.0 D-17 块级切换）：初值=打开抽屉时传入的 siteId（边界①）；全部
 * 按 siteId 寻址的读/写操作与块级呈现均取此值。切换块只改它并重发 detail（GET 读操作）。
 */
const currentSiteId = ref('')

const rollback = ref<SiteRollbackData | null>(null)
const toggling = ref(false)

async function loadDetail(): Promise<void> {
  const siteId = currentSiteId.value
  if (siteId === '') return
  detailLoading.value = true
  detailNotFound.value = false
  try {
    const data = await fetchSiteDetail(siteId)
    // 迟到响应按 siteId 比对丢弃（不写入已切换/关闭的 Drawer）
    if (!show.value || currentSiteId.value !== siteId) return
    detail.value = data
    // operList「日志」便捷入口：定位日志 Card（PageSpec 4.1）——一次性滚动锚点
    if (scrollLogOnce) {
      scrollLogOnce = false
      void nextTick(() => logAnchorRef.value?.scrollIntoView({ behavior: 'smooth', block: 'start' }))
    }
  } catch (e) {
    if (e instanceof ApiError && e.is('SITE_002')) detailNotFound.value = true
    // 其余（网络等）已由拦截器提示
  } finally {
    detailLoading.value = false
  }
}

/** ---- 顶部启停开关（admin；readonly 只读 tag）----
 *  呈现与作用对象均为「当前所选块」（边界②）：开关取 blocks[] 对应项的 enabled
 *  （非组级「任一块生效」），写请求带所选块 siteId，成功后按响应 siteId 回写该块。 */

const currentEnabledDict = computed(() =>
  currentBlock.value !== null ? dictItem(SITE_ENABLED, currentBlock.value.enabled) : null
)

async function onToggle(target: boolean): Promise<void> {
  const siteId = currentSiteId.value
  if (detail.value === null || siteId === '') return
  toggling.value = true
  try {
    const data = target ? await siteEnable(siteId) : await siteDisable(siteId)
    if (detail.value !== null) detail.value = applyToggleResult(detail.value, data)
    const multi = isMultiBlock.value
    message.success(
      data.enabled === 'enabled'
        ? multi
          ? t('已启用所选 server 块并生效')
          : t('站点已启用并生效')
        : multi
          ? t('已停用所选 server 块（配置与证书引用已保留，停用≠删除）')
          : t('站点已停用（配置与证书引用已保留，停用≠删除）')
    )
    emit('list-changed')
  } catch (e) {
    handleWriteError(e)
  } finally {
    toggling.value = false
  }
}

/** ---- 写动作错误共用分流（SITE_003/SITE_004/SITE_002 专项） ---- */

function handleWriteError(e: unknown): void {
  if (!(e instanceof ApiError)) return
  if (e.is('SITE_003')) {
    if (isSiteRollbackData(e.data)) {
      rollback.value = e.data
      return
    }
  }
  const info = siteActionError(e)
  if (info === null) return
  if (info.output !== undefined) {
    dialog.error({
      title: info.text,
      content: t('{output}\n（配置已保留，请检查环境后重试）', { output: info.output })
    })
  } else {
    message.error(info.text)
  }
}

/** ---- 基本信息 Card（serverNames/listen/root；admin 编辑态 siteUpdate） ---- */

const editingInfo = ref(false)
const infoFormRef = ref<FormInst | null>(null)
const infoSaving = ref(false)
const infoForm = ref<{ serverNames: string[]; listen: string; root: string }>({
  serverNames: [],
  listen: '',
  root: ''
})

const DOMAIN_RE = /^[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$/

const infoRules = computed<FormRules>(() => ({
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
      validator: (_rule, value: string) =>
        value
          .split(',')
          .map((s) => s.trim())
          .filter((s) => s !== '')
          .every((p) => /^\d+$/.test(p) && Number(p) >= 1 && Number(p) <= 65535),
      message: t('监听端口非法：逗号分隔，每项 1~65535（SITE_006）'),
      trigger: ['blur', 'input']
    }
  ],
  root: [{ required: true, message: t('根目录必填'), trigger: ['blur', 'input'] }]
}))

function startEditInfo(): void {
  if (detail.value === null) return
  infoForm.value = {
    serverNames: [...detail.value.serverNames],
    listen: detail.value.listen.join(','),
    root: detail.value.root
  }
  editingInfo.value = true
}

async function submitInfoEdit(): Promise<void> {
  if (detail.value === null) return
  await infoFormRef.value?.validate()
  infoSaving.value = true
  const f = infoForm.value
  try {
    await siteUpdate({
      siteId: currentSiteId.value, // 作用于当前所选块（边界③）
      serverNames: f.serverNames,
      listen: f.listen.split(',').map((s) => s.trim()).filter((s) => s !== ''),
      root: f.root
    })
    message.success(t('站点信息已保存并生效'))
    editingInfo.value = false
    emit('list-changed')
    await loadDetail()
  } catch (e) {
    handleWriteError(e)
  } finally {
    infoSaving.value = false
  }
}

/** ---- 反向代理 Card（proxyUpdate——M3 验收主场景） ---- */

const editingProxy = ref(false)
const proxyFormRef = ref<FormInst | null>(null)
const proxySaving = ref(false)
const proxyForm = ref<{ upstream: string; hostHeader: string; websocket: boolean }>({
  upstream: '',
  hostHeader: '',
  websocket: false
})

const UPSTREAM_RE = /^https?:\/\/[^\s/]+(?::\d{1,5})?(?:[/?#]\S*)?$/

const proxyRules = computed<FormRules>(() => ({
  upstream: [
    {
      validator: (_rule, value: string) => UPSTREAM_RE.test(value),
      message: t('上游地址须为 http(s)://host[:port] 形态（SITE_008）'),
      trigger: ['blur', 'input']
    }
  ]
}))

function startEditProxy(): void {
  if (detail.value?.proxy == null) return
  proxyForm.value = {
    upstream: detail.value.proxy.upstream,
    hostHeader: detail.value.proxy.hostHeader, // string，""=无覆写（W-1 对齐）
    websocket: detail.value.proxy.websocket
  }
  editingProxy.value = true
}

async function submitProxyEdit(): Promise<void> {
  if (detail.value === null) return
  await proxyFormRef.value?.validate()
  proxySaving.value = true
  const f = proxyForm.value
  try {
    await proxyUpdate({
      siteId: currentSiteId.value, // 作用于当前所选块（边界③）
      upstream: f.upstream,
      hostHeader: f.hostHeader !== '' ? f.hostHeader : undefined,
      websocket: f.websocket
    })
    // M3 验收主场景反馈（PageSpec 第 8 节 #11：目标站点已生效、其余站点无变化 R-16）
    message.success(t('反向代理配置已保存：目标站点已生效，其他站点不受影响'))
    editingProxy.value = false
    emit('list-changed')
    await loadDetail()
  } catch (e) {
    handleWriteError(e)
  } finally {
    proxySaving.value = false
  }
}

function goCertificates(): void {
  void router.push('/certificates')
}

function goSource(): void {
  if (currentSiteId.value === '') return
  void router.push(`/sites/${encodeURIComponent(currentSiteId.value)}/source`)
}

/** ---- 安全响应头 Card（v1.4 D-27；作用于当前所选 server 块） ---- */

const shToggling = ref(false)
/** SITE_015：站点未启用 HTTPS（内联提示；开关受控于 detail 未变更=自动回弹） */
const shNotHttps = ref(false)

const shState = computed(() =>
  detail.value !== null ? securityHeadersState(detail.value.securityHeaders) : null
)

async function onSecurityHeaders(target: boolean): Promise<void> {
  if (detail.value === null) return
  const siteId = currentSiteId.value // 作用于当前所选块（边界③：securityHeaders 本就是块级状态）
  shToggling.value = true
  shNotHttps.value = false
  try {
    const data = await siteSecurityHeaders(siteId, target)
    message.success(securityHeadersToast(data.enabled, data.applied, data.removed, data.kept))
    emit('list-changed')
    await loadDetail() // 状态读时推导（D-27）——以重读详情为准
  } catch (e) {
    if (e instanceof ApiError && e.is('SITE_015')) {
      shNotHttps.value = true
      return
    }
    handleWriteError(e)
  } finally {
    shToggling.value = false
  }
}

/** ---- 底部终点动作区（v1.4；按来源一项，仅通知宿主打开弹窗）---- */
/**  传所选块 siteId（边界③）——服务端按同文件同域名全集聚合预检（api remove-preview 口径） */

function emitRemove(): void {
  if (detail.value === null || currentSiteId.value === '') return
  emit('remove', {
    siteId: currentSiteId.value,
    primaryDomain: detail.value.serverNames[0] ?? ''
  })
}

/** ---- location 清单（只读；结构化单 location 编辑不做——全量经源码编辑） ---- */

const locationColumns: DataTableColumns<{ path: string; proxyPass?: string; fastcgiPass?: string }> = [
  { title: 'path', key: 'path', width: 150 },
  { title: 'proxy_pass', key: 'proxyPass' },
  { title: 'fastcgi_pass', key: 'fastcgiPass' }
]

/** ---- 日志 Card（两角色可看；readonly Drawer 唯一可操作区=刷新，D0 口径） ---- */

const LOG_LINES_OPTIONS = [100, 500, 1000]
const logLineOptions = computed(() =>
  LOG_LINES_OPTIONS.map((n) => ({ label: t('{n} 行', { n }), value: n }))
)
const logType = ref<SiteLogType>('access')
const logLinesCount = ref(100)
const logData = ref<LogTailData | null>(null)
const logLoading = ref(false)
/** SITE_011：日志文件不存在或不可读（⚠️A15 回退链穷尽，如实呈现） */
const logMissing = ref(false)

async function loadLog(): Promise<void> {
  const siteId = currentSiteId.value // 日志路径按块解析（⚠️A15 链自所选块的 server 块指令起）
  if (siteId === '') return
  logLoading.value = true
  logMissing.value = false
  try {
    const data = await logTail(siteId, logType.value, logLinesCount.value)
    if (currentSiteId.value !== siteId) return // 迟到响应按 siteId 比对丢弃
    logData.value = data
  } catch (e) {
    if (e instanceof ApiError && e.is('SITE_011') && currentSiteId.value === siteId) {
      logMissing.value = true
      logData.value = null
    }
    // 其余（网络等）已由拦截器提示
  } finally {
    logLoading.value = false
  }
}

function onLogTypeChange(): void {
  void loadLog()
}

function onLogLinesChange(): void {
  void loadLog()
}

/** ---- server 块清单与块级切换（v0.7.0 D-17；PageSpec 4.4 代码对齐补记五条边界） ---- */

/** 当前块（边界②：开关与证书 Card 取块级字段，非组级聚合值） */
const currentBlock = computed<SiteBlock | null>(() => currentBlockOf(detail.value, currentSiteId.value))
/** 当前块序号（1 起；清单区头部的「当前显示：第 N 块」） */
const currentBlockIndex = computed(() => {
  if (detail.value === null) return 0
  return detail.value.blocks.findIndex((b) => b.siteId === currentSiteId.value) + 1
})
/** 多块聚合条目（边界④：清单区仅 blocks>1 渲染，单块条目不渲染） */
const isMultiBlock = computed(() => (detail.value?.blocks.length ?? 0) > 1)
/** 任一写请求进行中（边界⑤：清单区切换禁用；只读的 detail 重载不禁用——迟到响应按 siteId 丢弃） */
const writeBusy = computed(
  () => toggling.value || infoSaving.value || proxySaving.value || shToggling.value
)

/** 顶部启停确认文案：单块条目沿用「该站点」口径；多块条目明示只作用于当前选中的块 */
const toggleConfirmText = computed(() => {
  const on = currentBlock.value?.enabled === 'enabled'
  if (!isMultiBlock.value) {
    return on
      ? t('确认停用该站点？将整体注释 server 块并重载 nginx；保留配置与证书引用，停用≠删除。')
      : t('确认启用该站点？将还原 server 块并重载 nginx。')
  }
  return on
    ? t('确认停用当前选中的 server 块？将注释该块并重载 nginx；保留配置与证书引用，停用≠删除。')
    : t('确认启用当前选中的 server 块？将还原该块并重载 nginx。')
})

/** 点击清单行切换当前块：只重发 detail 与日志（GET 读操作，不写任何配置——边界①） */
function selectBlock(siteId: string): void {
  if (writeBusy.value) return // 写请求进行中禁用切换（边界⑤）
  if (siteId === currentSiteId.value || detail.value === null) return
  currentSiteId.value = siteId
  // 切换不留跨块残态：编辑态直接收起（未保存的修改随切块丢弃，避免把上一块的表单
  // 内容写到新块）、SITE_015 内联提示与上一块日志清空；块级 Card 随新 detail 自然重载
  editingInfo.value = false
  editingProxy.value = false
  shNotHttps.value = false
  logData.value = null
  void loadDetail()
  void loadLog()
}

/** ---- 打开/切换装载 ---- */

/** 日志 Card 滚动锚点（operList「日志」打开即定位，一次性消费） */
const logAnchorRef = ref<HTMLElement | null>(null)
let scrollLogOnce = false

watch([show, () => props.siteId], ([open]) => {
  if (open && props.siteId !== null) {
    // 边界①：当前块初值=打开抽屉时传入的 siteId（列表行=组内首块；展开块清单点击=该块）
    currentSiteId.value = props.siteId
    // 打开/换行是全新装载：清上一份 detail（切换块则保留旧内容待新响应替换）
    detail.value = null
    detailNotFound.value = false
    shNotHttps.value = false
    editingInfo.value = false
    editingProxy.value = false
    logData.value = null
    scrollLogOnce = props.initialLog
    void loadDetail()
    if (props.initialLog) logType.value = 'access'
    void loadLog()
  }
})
</script>

<template>
  <n-drawer v-model:show="show" :width="640" placement="right">
    <n-drawer-content closable>
      <template #header>
        <div class="drawer-header">
          <span class="drawer-header__title" :title="currentSiteId">
            {{ detail?.serverNames.join(', ') ?? t('站点详情') }}
          </span>
          <!-- v1.4 来源 tag（两角色；旧版建站并列标注） -->
          <template v-if="detail !== null">
            <n-tag :type="dictItem(SITE_ORIGIN, detail.origin).tag" size="small" :bordered="false">
              {{ dictItem(SITE_ORIGIN, detail.origin).label }}
            </n-tag>
            <n-tag v-if="detail.origin === 'panel' && detail.legacy" size="small" :bordered="true">
              {{ t('旧版建站') }}
            </n-tag>
          </template>
          <!-- admin：开关呈现「当前所选块」的启停（确认弹层 + 响应值回写该块）；readonly 只读 tag -->
          <n-popconfirm
            v-if="authStore.isAdmin && currentBlock !== null"
            @positive-click="onToggle(currentBlock.enabled !== 'enabled')"
          >
            <template #trigger>
              <n-switch
                size="small"
                :value="currentBlock.enabled === 'enabled'"
                :loading="toggling"
                :disabled="toggling"
              />
            </template>
            {{ toggleConfirmText }}
          </n-popconfirm>
          <n-tag
            v-else-if="currentEnabledDict !== null"
            :type="currentEnabledDict.tag"
            size="small"
            :bordered="false"
          >
            {{ currentEnabledDict.label }}
          </n-tag>
        </div>
      </template>

      <div class="cards">
        <!-- 站点不存在（SITE_002：面板外改动实况） -->
        <n-empty
          v-if="detailNotFound"
          :description="t('站点不存在（可能已被面板外改动），请刷新列表')"
          class="state-block"
        />
        <n-spin v-else-if="detailLoading && detail === null" class="state-block" />
        <template v-else-if="detail !== null">
          <!-- server 块清单区（v0.7.0 D-17；边界④：仅多块条目渲染，两角色可见可切换——查看类；
               行呈现 blocks[] 的 siteId/监听/启停/证书引用，当前块高亮；点击切换=重发 detail 读操作） -->
          <div v-if="detail.blocks.length > 1" class="block-picker">
            <div class="block-picker__head">
              {{
                t('共 {total} 个 server 块，当前显示：第 {index} 块（点击行可切换）', {
                  total: detail.blocks.length,
                  index: currentBlockIndex
                })
              }}
            </div>
            <div
              v-for="(b, i) in detail.blocks"
              :key="b.siteId"
              class="block-picker__row"
              :class="{
                'block-picker__row--current': b.siteId === currentSiteId,
                'block-picker__row--busy': writeBusy
              }"
              role="button"
              :aria-disabled="writeBusy"
              :title="writeBusy ? t('操作进行中，稍后再切换') : t('点击查看这一块')"
              @click="selectBlock(b.siteId)"
            >
              <span class="block-picker__index">{{ t('第 {n} 块', { n: i + 1 }) }}</span>
              <span class="mono">{{ b.siteId }}</span>
              <span class="block-picker__listen">{{ t('监听 {listen}', { listen: b.listen.join(' / ') }) }}</span>
              <n-tag
                :type="dictItem(SITE_ENABLED, b.enabled).tag"
                size="tiny"
                :bordered="false"
              >
                {{ dictItem(SITE_ENABLED, b.enabled).label }}
              </n-tag>
              <span class="block-picker__cert">{{ b.certRef ?? t('无证书引用') }}</span>
              <n-tag v-if="b.siteId === currentSiteId" type="primary" size="tiny" :bordered="false">
                {{ t('当前') }}
              </n-tag>
            </div>
          </div>

          <!-- Card 1：基本信息 -->
          <n-card size="small" :title="t('基本信息')">
            <template #header-extra>
              <n-button
                v-if="authStore.isAdmin && !editingInfo"
                size="tiny"
                @click="startEditInfo"
              >
                {{ t('编辑') }}
              </n-button>
            </template>
            <n-descriptions v-if="!editingInfo" :column="1" label-placement="left" bordered size="small">
              <n-descriptions-item :label="t('域名')">
                {{ detail.serverNames.join(', ') }}
              </n-descriptions-item>
              <n-descriptions-item :label="t('监听')">
                {{ detail.listen.join(', ') }}
              </n-descriptions-item>
              <n-descriptions-item :label="t('根目录')">{{ detail.root }}</n-descriptions-item>
              <n-descriptions-item :label="t('来源文件')">
                <span class="mono">{{ detail.sourceFile }}</span>
              </n-descriptions-item>
            </n-descriptions>
            <n-form
              v-else
              ref="infoFormRef"
              :model="infoForm"
              :rules="infoRules"
              label-placement="top"
              size="small"
            >
              <n-form-item :label="t('域名（首个为主域名）')" path="serverNames">
                <n-dynamic-tags v-model:value="infoForm.serverNames" />
              </n-form-item>
              <n-form-item :label="t('监听（多值逗号分隔）')" path="listen">
                <n-input v-model:value="infoForm.listen" :placeholder="t('如 80,443 ssl')" />
              </n-form-item>
              <n-form-item :label="t('根目录')" path="root">
                <n-input v-model:value="infoForm.root" />
              </n-form-item>
              <div class="form-actions">
                <n-button size="small" @click="editingInfo = false">{{ t('取消') }}</n-button>
                <n-button size="small" type="primary" :loading="infoSaving" @click="submitInfoEdit">
                  {{ t('保存并生效') }}
                </n-button>
              </div>
            </n-form>
          </n-card>

          <!-- Card 2：反向代理（非反代站点整 Card「—」） -->
          <n-card size="small" :title="t('反向代理')">
            <template #header-extra>
              <n-button
                v-if="authStore.isAdmin && detail.proxy !== null && !editingProxy"
                size="tiny"
                @click="startEditProxy"
              >
                {{ t('编辑') }}
              </n-button>
            </template>
            <span v-if="detail.proxy === null" class="muted">{{ t('—（该站点非反向代理类型）') }}</span>
            <n-descriptions
              v-else-if="!editingProxy"
              :column="1"
              label-placement="left"
              bordered
              size="small"
            >
              <n-descriptions-item :label="t('上游地址')">
                <span class="mono">{{ detail.proxy.upstream }}</span>
              </n-descriptions-item>
              <n-descriptions-item :label="t('Host 头')">
                {{ detail.proxy.hostHeader !== '' ? detail.proxy.hostHeader : t('—（沿用原 Host）') }}
              </n-descriptions-item>
              <n-descriptions-item :label="t('WebSocket 转发')">
                {{ detail.proxy.websocket ? t('开启', undefined, 'state') : t('关闭', undefined, 'state') }}
              </n-descriptions-item>
            </n-descriptions>
            <n-form
              v-else
              ref="proxyFormRef"
              :model="proxyForm"
              :rules="proxyRules"
              label-placement="top"
              size="small"
            >
              <n-form-item :label="t('上游地址')" path="upstream">
                <n-input v-model:value="proxyForm.upstream" placeholder="http://127.0.0.1:8080" />
              </n-form-item>
              <n-form-item :label="t('Host 头（可空）')" path="hostHeader">
                <n-input v-model:value="proxyForm.hostHeader" :placeholder="t('默认沿用原 Host')" />
              </n-form-item>
              <n-form-item :label="t('WebSocket 转发')" path="websocket">
                <n-switch v-model:value="proxyForm.websocket" size="small" />
              </n-form-item>
              <div class="form-actions">
                <n-button size="small" @click="editingProxy = false">{{ t('取消') }}</n-button>
                <n-button size="small" type="primary" :loading="proxySaving" @click="submitProxyEdit">
                  {{ t('保存并生效') }}
                </n-button>
              </div>
            </n-form>
          </n-card>

          <!-- Card 3：证书（呈现当前所选块的证书引用——块级状态，非组内最优聚合值） -->
          <n-card size="small" :title="t('证书')">
            <template #header-extra>
              <n-button size="tiny" @click="goCertificates"> {{ t('去证书页部署/管理') }} </n-button>
            </template>
            <n-descriptions :column="1" label-placement="left" bordered size="small">
              <n-descriptions-item :label="t('证书引用')">
                <span
                  v-if="currentBlock !== null && currentBlock.certRef !== null"
                  class="mono"
                >
                  {{ currentBlock.certRef }}
                </span>
                <span v-else class="muted">{{ t('无引用') }}</span>
              </n-descriptions-item>
              <n-descriptions-item :label="t('托管证书')">
                <template
                  v-if="
                    currentBlock !== null &&
                    currentBlock.certId !== undefined &&
                    currentBlock.certStatus !== undefined
                  "
                >
                  #{{ currentBlock.certId }} ·
                  <n-tag
                    :type="dictItem(CERT_STATUS, currentBlock.certStatus).tag"
                    size="small"
                    :bordered="false"
                  >
                    {{ dictItem(CERT_STATUS, currentBlock.certStatus).label }}
                  </n-tag>
                </template>
                <span
                  v-else-if="currentBlock !== null && currentBlock.certRef !== null"
                  class="muted"
                >
                  {{ t('未托管') }}
                </span>
                <span v-else class="muted">—</span>
              </n-descriptions-item>
            </n-descriptions>
            <n-alert
              v-if="currentBlock !== null && currentBlock.certRef !== null && currentBlock.certId === undefined"
              type="warning"
              :show-icon="true"
              class="card-alert"
            >
              {{ t('该引用未纳入面板管理，可在证书页识别后部署。') }}
            </n-alert>
          </n-card>

          <!-- Card 4：安全响应头（v1.4 D-27；admin 开关，readonly 只读 tag） -->
          <n-card size="small" :title="t('安全响应头')">
            <div class="sh-row">
              <n-tooltip v-if="shState !== null && shState.manual" placement="top">
                <template #trigger>
                  <n-tag type="success" size="small" :bordered="false">{{ t('已开启（手工配置）') }}</n-tag>
                </template>
                {{ t('已存在手工编写的 HSTS 响应头，面板未改动它。') }}
              </n-tooltip>
              <n-tag
                v-else-if="shState !== null"
                :type="detail.securityHeaders.enabled ? 'success' : 'default'"
                size="small"
                :bordered="false"
              >
                {{ shState.label }}
              </n-tag>
              <template v-if="authStore.isAdmin && detail !== null">
                <n-popconfirm @positive-click="onSecurityHeaders(!detail.securityHeaders.enabled)">
                  <template #trigger>
                    <n-switch
                      size="small"
                      :value="detail.securityHeaders.enabled"
                      :loading="shToggling"
                      :disabled="shToggling"
                    />
                  </template>
                  {{
                    detail.securityHeaders.enabled
                      ? t('将移除面板添加的安全响应头并重载 nginx；手工编写的同名响应头会保留。')
                      : t('将向该站点添加安全响应头并重载 nginx。')
                  }}
                </n-popconfirm>
              </template>
            </div>
            <div class="sh-hint">
              {{
                t('开启后将为该站点添加 4 项安全响应头（强制 HTTPS 访问 / 禁止类型嗅探 / 防嵌入页面 / 来源策略）。若某路径规则（location）内自行声明了 add_header，该路径的响应不继承站点级响应头。')
              }}
            </div>
            <n-alert v-if="shNotHttps" type="warning" :show-icon="true" class="card-alert">
              {{ t('该站点未启用 HTTPS，无法开启安全响应头。') }}
            </n-alert>
          </n-card>

          <!-- Card 5：location 清单（只读） -->
          <n-card size="small" :title="t('location 清单')">
            <n-data-table
              v-if="detail.locations.length > 0"
              :columns="locationColumns"
              :data="detail.locations"
              size="small"
              :bordered="false"
            />
            <span v-else class="muted">{{ t('—（无 location 块）') }}</span>
          </n-card>

          <!-- Card 6：Raw 块（只读原文；R-07 写回原样保留） -->
          <n-card size="small" :title="t('Raw 未识别指令块')">
            <template #header-extra>
              <n-button v-if="authStore.isAdmin" size="tiny" @click="goSource">{{ t('源码编辑') }}</n-button>
            </template>
            <template v-if="detail.rawBlocks.length > 0">
              <div class="raw-hint">{{ t('以下指令块在保存时按原文本原样保留。') }}</div>
              <div v-for="block in detail.rawBlocks" :key="block.line" class="raw-block">
                <span class="raw-line-no">L{{ block.line }}</span>
                <pre class="raw-text">{{ block.text }}</pre>
              </div>
            </template>
            <span v-else class="muted">{{ t('—（无未识别指令块）') }}</span>
          </n-card>

          <!-- Card 7：日志（两角色可看；行数选择 + 刷新） -->
          <n-card size="small" :title="t('日志')">
            <!-- 滚动定位锚点（operList「日志」便捷入口；零高度不影响布局） -->
            <span ref="logAnchorRef" class="log-anchor"></span>
            <div class="log-controls">
              <n-tabs v-model:value="logType" type="segment" size="small" @update:value="onLogTypeChange">
                <n-tab name="access">{{ t('访问日志') }}</n-tab>
                <n-tab name="error">{{ t('错误日志') }}</n-tab>
              </n-tabs>
              <div class="log-actions">
                <n-select
                  v-model:value="logLinesCount"
                  size="small"
                  class="log-lines"
                  :options="logLineOptions"
                  @update:value="onLogLinesChange"
                />
                <n-button size="small" :loading="logLoading" @click="loadLog()">{{ t('刷新') }}</n-button>
              </div>
            </div>
            <n-alert v-if="logData !== null && logData.truncated" type="info" :show-icon="true" class="card-alert">
              {{ t('日志较长，仅展示最近 {n} 行。', { n: logLinesCount }) }}
            </n-alert>
            <n-empty
              v-if="logMissing"
              :description="t('日志文件不存在或不可读（该站点未配置日志路径，且 nginx 默认路径不可用）')"
              class="state-block small"
            />
            <n-spin v-else-if="logLoading && logData === null" class="state-block small" />
            <div v-else-if="logData !== null" class="log-list">
              <div v-for="(line, i) in logData.lines" :key="i" class="log-line">
                <span v-if="line.ts !== undefined" class="log-ts">{{ line.ts }}</span>
                <span class="log-text">{{ line.text }}</span>
              </div>
              <div v-if="logData.lines.length === 0" class="muted log-empty">{{ t('（空日志）') }}</div>
            </div>
            <div v-if="logData !== null && logData.logPath !== ''" class="log-path mono">
              {{ t('路径：{path}', { path: logData.logPath }) }}
            </div>
          </n-card>
        </template>
      </div>

      <rollback-diff-modal :data="rollback" @close="rollback = null" />
      <!-- 底部终点动作区（v1.4；admin only、按来源一项；仅打开宿主弹窗，不自带执行） -->
      <template #footer>
        <div v-if="authStore.isAdmin && detail !== null" class="drawer-footer">
          <n-button v-if="detail.origin === 'panel'" type="error" ghost size="small" @click="emitRemove">
            {{ t('删除站点') }}
          </n-button>
          <n-button v-else size="small" @click="emitRemove">{{ t('移出管理') }}</n-button>
        </div>
      </template>
    </n-drawer-content>
  </n-drawer>
</template>

<style scoped>
.drawer-header {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  min-width: 0;
}
.drawer-header__title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.cards {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.block-picker {
  border: 1px solid var(--dg-line);
  border-radius: 4px;
  padding: 8px 10px;
}
.block-picker__head {
  font-size: 12px;
  opacity: 0.6;
  margin-bottom: 6px;
}
.block-picker__row {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  padding: 6px 8px;
  border-radius: 4px;
  cursor: pointer;
}
.block-picker__row:hover {
  background-color: var(--dg-surface-3);
}
.block-picker__row--current {
  background-color: color-mix(in srgb, var(--dg-primary) 12%, transparent);
}
.block-picker__row--busy {
  cursor: not-allowed;
  opacity: 0.6;
}
.block-picker__index {
  min-width: 44px;
  opacity: 0.75;
}
.block-picker__listen {
  opacity: 0.85;
}
.block-picker__cert {
  font-size: 12px;
  opacity: 0.7;
  word-break: break-all;
}
.muted {
  opacity: 0.55;
}
.mono {
  font-family: var(--dg-font-mono);
  font-size: 12px;
  word-break: break-all;
}
.card-alert {
  margin-top: 10px;
}
.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
.raw-hint {
  font-size: 12px;
  opacity: 0.6;
  margin-bottom: 8px;
}
.raw-block {
  display: flex;
  gap: 8px;
  padding: 6px 8px;
  border-radius: 4px;
  background-color: var(--dg-surface-2);
  margin-bottom: 6px;
}
.raw-line-no {
  font-size: 11px;
  opacity: 0.5;
  min-width: 36px;
  text-align: right;
}
.raw-text {
  margin: 0;
  font-family: var(--dg-font-mono);
  font-size: 12px;
  white-space: pre-wrap;
  word-break: break-all;
}
.log-controls {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 10px;
}
.log-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}
.log-lines {
  width: 100px;
}
.log-list {
  max-height: 320px;
  overflow: auto;
  border-radius: 4px;
  background-color: var(--dg-surface-2);
  padding: 8px 10px;
}
.log-line {
  font-family: var(--dg-font-mono);
  font-size: 12px;
  line-height: 1.7;
  word-break: break-all;
}
.log-ts {
  opacity: 0.55;
  margin-right: 8px;
}
.log-empty {
  padding: 8px 0;
}
.log-path {
  font-size: 11px;
  opacity: 0.55;
  margin-top: 8px;
}
.state-block {
  padding: 48px 0;
}
.log-anchor {
  display: block;
  height: 0;
}
.state-block.small {
  padding: 24px 0;
}
.sh-row {
  display: flex;
  align-items: center;
  gap: 12px;
}
.sh-hint {
  margin-top: 8px;
  font-size: 12px;
  line-height: 1.7;
  opacity: 0.6;
}
.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
