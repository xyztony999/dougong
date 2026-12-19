<script setup lang="ts">
/**
 * 站点管理列表页（PageSpec 4.1，hybrid；路由 /sites；admin+readonly 同路由按角色渲染子集）。
 * - 空态（D-01/D-15）：nginxAvailable=false → 空态引导卡（SITE_012 语义），隐藏工具栏与筛选区；
 *   配置加载结论（coverage）与「已移出的站点」入口照常呈现（检测不依赖 nginx 二进制）；
 * - duplicates[] 非空 → NAlert warning（D-03 接管不破坏口径）；
 * - 配置加载目录提示（v1.4 D-22）：五态按优先级只渲染首条 + otherLoadedDirs info 可关闭；
 * - 工具栏 admin：新建站点（ok-无可写目录时禁用并说明）/ 重载 nginx（NPopconfirm；
 *   SITE_004 → output 弹窗）；readonly 无管理动作入口（负空间，ADR-018）；
 * - 状态区（两角色）：扫描于 HH:mm:ss + 检测状态 tag + 「已移出的站点 (N)」（N>0）；
 * - operList（admin）：启用/停用、源码编辑、日志 + 「更多 ▾」按来源折叠终点动作
 *   （panel→删除站点 / existing→移出管理；点击仅打开弹窗，不自带执行）；
 * - 列表为当次扫描投影（D-01 无缓存：刷新即重新 siteList）；写动作成功后重拉列表。
 */
import { computed, h, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useDialog, useMessage } from 'naive-ui'
import { NAlert, NButton, NDropdown, NEmpty, NPopconfirm, NTag, NTooltip } from 'naive-ui'
import type { DataTableColumns, SelectOption } from 'naive-ui'
import type { VNode } from 'vue'
import { nginxReload, siteDisable, siteEnable } from '@/api/site'
import { ApiError } from '@/api/http'
import { useAuthStore } from '@/stores/auth'
import { useSitesStore } from '@/stores/site'
import { CERT_STATUS, INCLUDE_COVERAGE_STATUS, SITE_ENABLED, SITE_ORIGIN, SITE_TYPE, dictItem } from '@/types/enums'
import type { SiteEnabled } from '@/types/enums'
import type { SiteListItem, SiteRollbackData } from '@/types/site'
import {
  coverageAlert as coverageAlertOf,
  coverageSummaryLines,
  fieldOfString,
  isSiteRollbackData,
  loadedTag,
  otherLoadedDirsNotice
} from '@/types/site'
import { t } from '@/i18n'
import { formatTime } from '@/utils/format'
import { siteActionError } from './errors'
import RollbackDiffModal from './components/RollbackDiffModal.vue'
import SiteCreateModal from './components/SiteCreateModal.vue'
import SiteDetailDrawer from './components/SiteDetailDrawer.vue'
import SiteRemoveModal from './components/SiteRemoveModal.vue'
import UnmanagedSitesModal from './components/UnmanagedSitesModal.vue'

const router = useRouter()
const authStore = useAuthStore()
const store = useSitesStore()
const message = useMessage()
const dialog = useDialog()

/** ---- 查询条件（api site/list 唯一真实参数 enabled——不虚构关键字搜索） ---- */

const enabledOptions = computed<SelectOption[]>(() =>
  (Object.keys(SITE_ENABLED) as SiteEnabled[]).map((v) => ({
    label: SITE_ENABLED[v].label,
    value: v
  }))
)

const enabledFilter = computed<SiteEnabled | null>({
  get: () => store.enabledFilter,
  set: (v) => store.setEnabledFilter(v)
})

/** ---- 详情 Drawer 态（页面宿主） ---- */

const drawerShow = ref(false)
const drawerSiteId = ref<string | null>(null)
const drawerInitialLog = ref(false)

function openDetail(row: SiteListItem, atLog = false): void {
  /** v1.2 聚合条目（D-17）：Drawer 定位组内首块（详情内可切换块） */
  drawerSiteId.value = row.blocks[0]?.siteId ?? null
  drawerInitialLog.value = atLog
  drawerShow.value = true
}

/** 按 siteId 打开详情抽屉并定位到该块（建站弹窗「查看站点」/ 展开块清单点击某块共用） */
function openDetailBySiteId(siteId: string): void {
  drawerSiteId.value = siteId
  drawerInitialLog.value = false
  drawerShow.value = true
}

/** ---- 终点动作与已移出站点（v1.4 D-24~D-26：入口只打开弹窗，确认后才发写请求） ---- */

const removeShow = ref(false)
const removeTarget = ref<{ siteId: string; primaryDomain: string } | null>(null)
const unmanagedShow = ref(false)

/** operList「更多 ▾」与 Drawer 底部动作共用：target 取聚合组内首块 siteId（预检按同文件同域名全集聚合） */
function openRemove(row: SiteListItem): void {
  removeTarget.value = {
    siteId: row.blocks[0]?.siteId ?? '',
    primaryDomain: row.serverNames[0] ?? ''
  }
  removeShow.value = true
}

function openRemoveBySiteId(siteId: string, primaryDomain: string): void {
  removeTarget.value = { siteId, primaryDomain }
  removeShow.value = true
}

/** Drawer 底部终点动作：打开弹窗前先收起 Drawer（避免抽屉与弹窗叠置） */
function onDrawerRemove(p: { siteId: string; primaryDomain: string }): void {
  drawerShow.value = false
  openRemoveBySiteId(p.siteId, p.primaryDomain)
}

/** ---- 配置加载目录提示（v1.4 D-22：五态按优先级只渲染首条；fallback 并入末句） ---- */

const coverageAlertView = computed(() =>
  store.coverage === null ? null : coverageAlertOf(store.coverage, store.items)
)
const otherDirsView = computed(() =>
  otherLoadedDirsNotice(store.coverage?.otherLoadedDirs ?? [])
)
const coverageDict = computed(() =>
  store.coverage !== null ? dictItem(INCLUDE_COVERAGE_STATUS, store.coverage.status) : null
)
const coverageSummary = computed(() =>
  store.coverage !== null ? coverageSummaryLines(store.coverage) : []
)
/** ok-无可写目录 → 新建站点禁用（SITE_020 前置呈现） */
const createBlocked = computed(
  () => store.coverage !== null && store.coverage.status === 'ok' && store.coverage.writableDir === null
)

/** ---- SITE_003 / SITE_004 共用分流 ---- */

const rollback = ref<SiteRollbackData | null>(null)
const reloading = ref(false)

function handleWriteError(e: unknown): void {
  if (!(e instanceof ApiError)) return
  if (e.is('SITE_002')) {
    message.error(t('站点不存在（可能已被面板外改动）'))
    void store.loadList()
    return
  }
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

async function onToggle(row: SiteListItem, target: boolean): Promise<void> {
  /** v1.2 组级启停（D-17）：对 blocks 顺序逐块调用（单块条目=原语义）；
   * 任一失败如实提示并停止后续（前端在途防重入，幂等语义由服务端保证）。 */
  try {
    for (const b of row.blocks) {
      if (b.enabled === (target ? 'enabled' : 'disabled')) continue // 已处目标态跳过
      if (target) await siteEnable(b.siteId)
      else await siteDisable(b.siteId)
    }
    message.success(
      target ? t('站点已启用并生效') : t('站点已停用（配置与证书引用已保留，停用≠删除）')
    )
    void store.loadList() // 投影实况对齐（D-01）
  } catch (e) {
    handleWriteError(e)
    void store.loadList() // 部分块已生效——如实刷新呈现
  }
}

/** 工具栏：重载 nginx（admin；SITE_004 → output 弹窗，配置已保留语义 D-05） */
async function onReloadNginx(): Promise<void> {
  reloading.value = true
  try {
    await nginxReload()
    message.success(t('nginx 已平滑重载'))
  } catch (e) {
    if (e instanceof ApiError && e.is('SITE_004')) {
      const output = fieldOfString(e.data, 'output') ?? t('（无输出）')
      dialog.error({
        title: t('重载失败：配置已保留'),
        content: t(
        '{output}\n（nginx -t 已通过，重载失败多为环境性原因，请检查环境后重试）',
        { output }
      )
      })
      return
    }
    handleWriteError(e)
  } finally {
    reloading.value = false
  }
}

/** ---- 表格列（4.1 列顺序；readonly 无操作列——operList 为空则不渲染 action 列） ---- */

function certCell(row: SiteListItem): VNode {
  // 证书列：null=「无引用」gray；有引用未纳管=「未纳管」orange（certId 缺失，D-11 推导）
  const certRef = row.certRef
  const certStatus = row.certStatus
  const inner: VNode =
    certRef === null
      ? h(NTag, { size: 'small', bordered: false }, { default: () => t('无引用') })
      : certStatus !== undefined && row.certId !== undefined
        ? h(
            NTag,
            { type: dictItem(CERT_STATUS, certStatus).tag, size: 'small', bordered: false },
            { default: () => dictItem(CERT_STATUS, certStatus).label }
          )
        : h(
            NTag,
            { type: 'warning', size: 'small', bordered: false },
            { default: () => t('未托管') }
          )
  if (certRef !== null) {
    return h(NTooltip, null, {
      trigger: () => inner,
      default: () => h('span', { class: 'cell-mono' }, certRef)
    })
  }
  return inner
}

/** 来源列单元格：origin tag + 旧版建站标注；tooltip 呈现站点类型（v1.4，D-24） */
function originCell(row: SiteListItem): VNode {
  const originDict = dictItem(SITE_ORIGIN, row.origin)
  const tags: VNode[] = [
    h(NTag, { type: originDict.tag, size: 'small', bordered: false }, { default: () => originDict.label })
  ]
  if (row.origin === 'panel' && row.legacy) {
    tags.push(
      h(NTag, { size: 'small', bordered: true }, { default: () => t('旧版建站') })
    )
  }
  const tips: string[] = []
  if (row.origin === 'panel' && row.legacy) {
    tips.push(t('该站点由早期版本的面板创建，配置文件中没有面板标记'))
  }
  if (row.siteType !== null)
    tips.push(t('站点类型：{type}', { type: dictItem(SITE_TYPE, row.siteType).label }))
  if (tips.length === 0) return h('span', { class: 'origin-tags' }, tags)
  return h(NTooltip, null, {
    trigger: () => h('span', { class: 'origin-tags' }, tags),
    default: () => h('span', { class: 'tip-lines' }, tips)
  })
}

const columns = computed<DataTableColumns<SiteListItem>>(() => {
  const base: DataTableColumns<SiteListItem> = [
    /** v1.2 聚合条目行展开（D-17）：多块条目展开呈现块级清单（siteId/listen/enabled/
     * 证书引用）；单块条目展开图标同样可用（结构统一）。
     * v0.7.0 块级切换（PageSpec 4.4 边界①后半句）：点击某块 → 打开详情抽屉并定位到该块。 */
    {
      type: 'expand',
      renderExpand: (row) =>
        h('div', { class: 'block-list' }, [
          h('div', { class: 'block-list-hint' }, t('点击某一块可在详情中查看并操作该块')),
          ...row.blocks.map((b) =>
            h(
              'div',
              {
                class: 'block-row block-row--clickable',
                role: 'button',
                title: t('查看这一块'),
                onClick: () => openDetailBySiteId(b.siteId)
              },
              [
                h('span', { class: 'block-mono' }, b.siteId),
                h('span', null, t('监听 {listen}', { listen: b.listen.join(' / ') })),
                h('span', null, b.enabled === 'enabled' ? t('启用') : t('停用')),
                h('span', null, b.certRef ?? t('无证书引用'))
              ]
            )
          )
        ])
    },
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    {
      title: t('主域名'),
      key: 'serverNames',
      width: 220,
      fixed: 'left',
      render: (row) => {
        const kids: VNode[] = [
          h(
            NButton,
            { text: true, type: 'primary', onClick: () => openDetail(row) },
            { default: () => row.serverNames[0] ?? row.sourceFile }
          )
        ]
        // v1.4 加载标记：loaded=false「未被 nginx 加载」/ null「无法确认是否加载」/ true 不渲染
        const tag = loadedTag(row.loaded)
        if (tag !== null) {
          kids.push(
            h(NTag, { size: 'small', type: tag.tag, bordered: false }, { default: () => tag.label })
          )
        }
        return h('span', { class: 'name-cell' }, kids)
      }
    },
    {
      title: t('全部域名'),
      key: 'allNames',
      width: 200,
      render: (row) => {
        const text = row.serverNames.join(', ')
        if (row.serverNames.length <= 1) return text
        return h(NTooltip, null, { trigger: () => h('span', null, text), default: () => text })
      }
    },
    {
      title: t('监听'),
      key: 'listen',
      width: 140,
      /** v1.2 聚合合并呈现（D-17：如「80 / 443 ssl」；块级明细经行展开） */
      render: (row) => row.listen.join(' / ')
    },
    {
      title: t('根目录'),
      key: 'root',
      width: 180,
      ellipsis: { tooltip: true },
      render: (row) => row.root
    },
    { title: t('证书'), key: 'cert', width: 120, render: (row) => certCell(row) },
    {
      title: t('反向代理上游'),
      key: 'upstream',
      width: 180,
      ellipsis: { tooltip: true },
      render: (row) => row.proxy?.upstream ?? '—'
    },
    {
      title: t('启停'),
      key: 'enabled',
      width: 90,
      render: (row) =>
        h(
          NTag,
          { type: dictItem(SITE_ENABLED, row.enabled).tag, size: 'small', bordered: false },
          { default: () => dictItem(SITE_ENABLED, row.enabled).label }
        )
    },
    {
      title: t('来源'),
      key: 'origin',
      width: 130,
      render: (row) => originCell(row)
    },
    {
      title: t('来源文件'),
      key: 'sourceFile',
      width: 200,
      ellipsis: { tooltip: true },
      render: (row) => row.sourceFile
    }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 260,
      fixed: 'right',
      render: (row) => {
        const buttons: VNode[] = []
        // 启用/停用按行当前 enabled 二选一渲染
        buttons.push(
          row.enabled === 'enabled'
            ? h(
                NPopconfirm,
                { onPositiveClick: () => void onToggle(row, false) },
                {
                  trigger: () =>
                    h(
                      NButton,
                      { size: 'small', type: 'warning', ghost: true },
                      { default: () => t('停用') }
                    ),
                  default: () => t('确认停用？保留配置与证书引用，停用≠删除。')
                }
              )
            : h(
                NPopconfirm,
                { onPositiveClick: () => void onToggle(row, true) },
                {
                  trigger: () =>
                    h(NButton, { size: 'small', type: 'primary', ghost: true }, { default: () => t('启用') }),
                  default: () => t('确认启用该站点？将还原 server 块并重载生效。')
                }
              )
        )
        buttons.push(
          h(
            NButton,
            {
              size: 'small',
              onClick: () => void router.push(`/sites/${encodeURIComponent(row.blocks[0]?.siteId ?? '')}/source`)
            },
            { default: () => t('源码编辑') }
          )
        )
        buttons.push(
          h(NButton, { size: 'small', onClick: () => openDetail(row, true) }, { default: () => t('日志') })
        )
        // v1.4 终点动作折叠进「更多 ▾」：按站点来源只渲染一项（panel→删除站点 /
        // existing→移出管理）；点击仅打开对应弹窗（入口不自带执行，D-25/D-26）
        const terminalOption =
          row.origin === 'panel'
            ? { key: 'delete', label: t('删除站点') }
            : { key: 'unmanage', label: t('移出管理') }
        buttons.push(
          h(
            NDropdown,
            {
              options: [terminalOption],
              trigger: 'click',
              onSelect: (key: string) => {
                if (key === 'delete' || key === 'unmanage') openRemove(row)
              }
            },
            {
              default: () =>
                h(NButton, { size: 'small' }, { default: () => t('更多') })
            }
          )
        )
        return buttons
      }
    })
  }
  return base
})

/** readonly 视角无 fixed:right 操作列（负空间） */
const scrollX = computed(() => (authStore.isAdmin ? 1710 : 1470))

function rowKey(row: SiteListItem): string {
  /** v1.2 聚合键（D-17）：sourceFile+serverNames 全集稳定 */
  return `${row.sourceFile}#${row.serverNames.join(',')}`
}

const createShow = ref(false)

/** nginx 可用性空态文案：SITE_012 data.reason 如实呈现（不虚构列表） */
const nginxUnavailableReason = computed(() =>
  !store.nginxAvailable ? t('nginx 未检出或无法执行 nginx -t。') : ''
)

onMounted(() => {
  void store.loadList()
})
</script>

<template>
  <div class="page">
    <!-- 空态引导卡（SITE_012 语义；隐藏工具栏与筛选区，R-15 发现哲学） -->
    <n-card v-if="store.loaded && !store.nginxAvailable" size="small">
      <n-empty :description="t('未检出 nginx，无可接管站点')" class="empty">
        <template #extra>
          <div class="empty-hint">
            {{ nginxUnavailableReason }}
            {{ t('在本机安装并启动 nginx 后，重新进入本页会自动识别已有站点。') }}
          </div>
          <!-- v1.4：已移出的站点入口照常可见（清单属查看类，检测/登记不依赖 nginx 二进制） -->
          <n-button
            v-if="store.unmanagedItems.length > 0"
            text
            type="primary"
            class="empty-unmanaged"
            @click="unmanagedShow = true"
          >
            {{ t('已移出的站点 ({n})', { n: store.unmanagedItems.length }) }}
          </n-button>
        </template>
      </n-empty>
    </n-card>

    <!-- 配置加载目录提示（v1.4 D-22：五态按优先级只渲染首条；nginx 不可用时照常显示） -->
    <n-card v-if="coverageAlertView !== null" size="small">
      <n-alert
        :type="coverageAlertView.level"
        :title="coverageAlertView.title"
        :show-icon="true"
      >
        <div class="dup-row">{{ coverageAlertView.text }}</div>
        <div class="dup-row advice">{{ coverageAlertView.advice }}</div>
      </n-alert>
    </n-card>

    <!-- otherLoadedDirs：面板管理范围之外的已加载目录（info 可关闭） -->
    <n-card v-if="otherDirsView !== null" size="small">
      <n-alert type="info" :show-icon="true" closable>
        <div class="dup-row">{{ otherDirsView.text }}</div>
        <div class="dup-row advice">{{ otherDirsView.advice }}</div>
      </n-alert>
    </n-card>

    <template v-else>
      <!-- 查询区 + 管理工具栏（readonly 无管理动作入口；刷新与扫描时刻两角色可见） -->
      <n-card size="small">
        <div class="controls-row">
          <n-select
            v-model:value="enabledFilter"
            clearable
            :options="enabledOptions"
            class="ctrl-enabled"
            :placeholder="t('启停状态（空=全部）')"
          />
          <n-button type="primary" :loading="store.listLoading" @click="store.loadList()">{{ t('刷新') }}</n-button>
          <div class="spacer"></div>
          <n-tooltip v-if="authStore.isAdmin && createBlocked" placement="bottom">
            <template #trigger>
              <!-- disabled 按钮不冒发鼠标事件，tooltip 触发器外包一层 span -->
              <span class="blocked-wrap">
                <n-button type="primary" :disabled="createBlocked">{{ t('新建站点') }}</n-button>
              </span>
            </template>
            {{ t('nginx 没有加载任何可用于写入站点配置的目录，暂时无法新建站点') }}
          </n-tooltip>
          <n-button v-else-if="authStore.isAdmin" type="primary" @click="createShow = true">
            {{ t('新建站点') }}
          </n-button>
          <n-popconfirm v-if="authStore.isAdmin" @positive-click="onReloadNginx">
            <template #trigger>
              <n-button :loading="reloading">{{ t('重载 nginx') }}</n-button>
            </template>
            {{ t('将平滑重载 nginx 使配置生效。') }}
          </n-popconfirm>
        </div>
      </n-card>

      <!-- duplicates[]：同域名多文件重复定义提醒（D-03，接管不破坏） -->
      <n-card v-if="store.duplicates.length > 0" size="small">
        <n-alert type="warning" :title="t('检测到同域名多文件重复定义')" :show-icon="true">
          <div v-for="(dup, i) in store.duplicates" :key="i" class="dup-row">
            {{ t('{domains}（{listen}）：', { domains: dup.serverNames.join(', '), listen: dup.listen.join(', ') }) }}
            <span class="cell-mono">{{ dup.files.join(t('、')) }}</span>
            {{ t('—— 面板修改时只写入优先级最高的文件（sites-enabled > conf.d > vhost.d），重复定义未被修改。') }}
          </div>
        </n-alert>
      </n-card>

      <n-card size="small" :title="t('站点列表')">
        <template #header-extra>
          <div class="status-area">
            <span class="meta">
              {{ t('共 {n} 个站点 · 扫描于 {time}', { n: store.items.length, time: formatTime(store.generatedAt) }) }}
            </span>
            <!-- 检测状态 tag（两角色；tooltip 呈现 coverage 摘要） -->
            <n-tooltip v-if="coverageDict !== null" placement="bottom-end">
              <template #trigger>
                <n-tag :type="coverageDict.tag" size="small" bordered>
                  {{ coverageDict.label }}
                </n-tag>
              </template>
              <span class="tip-lines">
                <span v-for="(line, i) in coverageSummary" :key="i" class="tip-line">{{ line }}</span>
              </span>
            </n-tooltip>
            <!-- v1.4 D-26：N=0 时不渲染 -->
            <n-button
              v-if="store.unmanagedItems.length > 0"
              text
              type="primary"
              @click="unmanagedShow = true"
            >
              {{ t('已移出的站点 ({n})', { n: store.unmanagedItems.length }) }}
            </n-button>
          </div>
        </template>
        <n-data-table
          :columns="columns"
          :data="store.items"
          :loading="store.listLoading"
          :scroll-x="scrollX"
          :row-key="rowKey"
        >
          <template #empty>
            <n-empty v-if="store.loaded && store.items.length === 0" :description="t('未匹配到站点')" class="empty" />
          </template>
        </n-data-table>
      </n-card>
    </template>

    <!-- 详情 Drawer（7 Card；admin 编辑态 / readonly 全只读 + 日志 Tab；底部终点动作区） -->
    <site-detail-drawer
      v-model:show="drawerShow"
      :site-id="drawerSiteId"
      :initial-log="drawerInitialLog"
      @list-changed="store.loadList()"
      @remove="onDrawerRemove"
    />

    <!-- 新建站点弹窗（admin） -->
    <site-create-modal
      v-model:show="createShow"
      @created="store.loadList()"
      @view-site="openDetailBySiteId"
      @view-unmanaged="unmanagedShow = true"
      @refresh-list="store.loadList()"
    />

    <!-- 终点动作弹窗（删除强确认 / 移出管理双形态；operList「更多 ▾」与 Drawer 底部共用） -->
    <site-remove-modal
      v-model:show="removeShow"
      :target="removeTarget"
      @done="store.loadList()"
      @go-source="(id: string) => router.push(`/sites/${encodeURIComponent(id)}/source`)"
      @go-certificates="router.push('/certificates')"
    />

    <!-- 已移出的站点弹窗（两角色；admin 可重新管理） -->
    <unmanaged-sites-modal v-model:show="unmanagedShow" @changed="store.loadList()" />

    <!-- SITE_003 回滚 diff 弹窗（列表写动作共用） -->
    <rollback-diff-modal :data="rollback" @close="rollback = null" />
  </div>
</template>

<style scoped>
.block-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 4px 12px;
  font-size: 12px;
}
.block-list-hint {
  font-size: 12px;
  opacity: 0.55;
}
.block-row {
  display: flex;
  gap: 16px;
  align-items: baseline;
}
.block-row--clickable {
  cursor: pointer;
  border-radius: 4px;
  padding: 2px 6px;
}
.block-row--clickable:hover {
  background-color: var(--dg-surface-3);
}
.block-mono {
  font-family: var(--dg-font-mono);
  opacity: 0.75;
}
.page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.controls-row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}
.ctrl-enabled {
  width: 200px;
}
.spacer {
  flex: 1;
}
.meta {
  font-size: 12px;
  opacity: 0.6;
}
.dup-row {
  line-height: 1.8;
  word-break: break-all;
}
.dup-row.advice {
  margin-top: 4px;
  opacity: 0.75;
}
.name-cell {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.origin-tags {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.status-area {
  display: inline-flex;
  align-items: center;
  gap: 12px;
}
.tip-lines {
  display: flex;
  flex-direction: column;
  gap: 2px;
  max-width: 420px;
}
.tip-line {
  word-break: break-all;
}
.cell-mono {
  font-family: var(--dg-font-mono);
  font-size: 12px;
}
.empty {
  padding: 32px 0;
}
.empty-hint {
  font-size: 12px;
  opacity: 0.65;
  max-width: 480px;
  line-height: 1.8;
}
.blocked-wrap {
  display: inline-flex;
}
.empty-unmanaged {
  margin-top: 8px;
}
</style>
