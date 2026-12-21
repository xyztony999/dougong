<script setup lang="ts">
/**
 * PHP-FPM pool 管理抽屉（PageSpec site-mgmt v1.7 4.5.2；api v3.5 D-28；宽度 960）。
 * 入口：站点管理页工具栏「PHP-FPM pool」（两角色可见；admin 有写入口，readonly 只读）。
 * 顶部：新建 pool（admin only；versionSourceAvailable=false 或已装版本为空时禁用并提示）+
 * PHP 版本筛选 NSelect + 刷新；数据源 phpPoolsList（query phpVersion）。
 * 清单列：pool 名（www 追加「各版本默认」）/ PHP 版本 / 来源（面板创建 / 存量·只读）/
 * 进程管理 / 引用站点 / 操作（「查看配置」两角色；「编辑」「删除」仅 admin 且 managed=true）。
 * 查看配置：只读 NModal（content 等宽文本与解析值；tooLarge=true 提示超 64 KiB 不展示正文）。
 * 删除拒绝 SITE_022 → 弹层内列出引用站点 +「请先在站点详情切换 PHP 版本 / pool」不关闭；
 * SITE_024 → toast error + 常驻提示条 +「到环境管理重启 PHP-FPM」链接；配置保留。
 */
import { computed, h, ref, watch } from 'vue'
import { NButton, NTag, NTooltip, useMessage } from 'naive-ui'
import type { DataTableColumns, SelectOption } from 'naive-ui'
import { phpPoolDelete, phpPoolsDetail, phpPoolsList } from '@/api/site'
import { ApiError } from '@/api/http'
import { useAuthStore } from '@/stores/auth'
import type {
  PhpPoolDetailData,
  PhpPoolItem,
  PhpVersionOption
} from '@/types/site'
import {
  phpPoolPmSummary,
  phpPoolReferenceLabel,
  sortPhpVersions
} from '@/types/site'
import { t } from '@/i18n'
import { siteActionError } from '../errors'
import {
  classifyPhpPoolError,
  poolServiceNotRunningText,
  poolInUseRefs,
  sortPhpPools
} from '../phpPoolMeta'
import PhpPoolFormModal from './PhpPoolFormModal.vue'

const show = defineModel<boolean>('show', { default: false })

const auth = useAuthStore()
const message = useMessage()

const pools = ref<PhpPoolItem[]>([])
const phpVersions = ref<PhpVersionOption[]>([])
const defaultPhpVersion = ref<string | null>(null)
const versionSourceAvailable = ref(true)
const versionFilter = ref('')
const loading = ref(false)
const loadError = ref<string | null>(null)
/** SITE_024 常驻提示条（配置已保存但服务未能重启；配置保留） */
const restartNotice = ref<string | null>(null)

const versionOptions = computed<SelectOption[]>(() => [
  { label: t('全部版本'), value: '' },
  ...sortPhpVersions(phpVersions.value).map((v) => ({
    label: v.default ? t('{version}（默认）', { version: v.version }) : v.version,
    value: v.version
  }))
])

const canCreate = computed(
  () => versionSourceAvailable.value && phpVersions.value.length > 0
)

function errorTextOf(e: unknown): string {
  if (e instanceof ApiError) {
    const info = siteActionError(e)
    return info !== null ? info.text : e.message !== '' ? e.message : t('操作失败')
  }
  return t('操作失败')
}

async function loadPools(): Promise<void> {
  loading.value = true
  loadError.value = null
  try {
    const data = await phpPoolsList(versionFilter.value === '' ? undefined : versionFilter.value)
    pools.value = sortPhpPools(data.pools ?? [])
    phpVersions.value = data.phpVersions ?? []
    defaultPhpVersion.value = data.defaultPhpVersion ?? null
    versionSourceAvailable.value = data.versionSourceAvailable !== false
    if (!versionSourceAvailable.value) versionFilter.value = ''
    else if (
      versionFilter.value !== '' &&
      !phpVersions.value.some((v) => v.version === versionFilter.value)
    ) {
      versionFilter.value = ''
      const data2 = await phpPoolsList()
      pools.value = sortPhpPools(data2.pools ?? [])
    }
  } catch (e) {
    pools.value = []
    loadError.value = errorTextOf(e)
  } finally {
    loading.value = false
  }
}

function onVersionFilterChange(value: string | null): void {
  versionFilter.value = value ?? ''
  void loadPools()
}

/** ---- 查看配置（只读 NModal；两角色） ---- */

const detailShow = ref(false)
const detailLoading = ref(false)
const detailError = ref<string | null>(null)
const detailData = ref<PhpPoolDetailData | null>(null)
const detailPool = ref<PhpPoolItem | null>(null)

async function openDetail(row: PhpPoolItem): Promise<void> {
  detailPool.value = row
  detailData.value = null
  detailError.value = null
  detailShow.value = true
  detailLoading.value = true
  try {
    const data = await phpPoolsDetail(row.phpVersion ?? '', row.name)
    if (detailPool.value !== row) return
    detailData.value = data
  } catch (e) {
    if (detailPool.value !== row) return
    if (e instanceof ApiError && e.is('SITE_009')) {
      message.error(t('该 PHP 版本下没有这个 pool'))
      detailShow.value = false
      void loadPools()
      return
    }
    detailError.value = errorTextOf(e)
  } finally {
    if (detailPool.value === row) detailLoading.value = false
  }
}

const detailSettingsRows = computed(() => {
  const s = detailData.value?.settings
  if (s == null) return []
  const rows: Array<{ label: string; value: string }> = [
    { label: 'user', value: s.user },
    { label: 'group', value: s.group },
    { label: 'pm', value: s.pm }
  ]
  if (s.pmMaxChildren !== null && s.pmMaxChildren !== undefined) {
    rows.push({ label: 'pm.max_children', value: String(s.pmMaxChildren) })
  }
  if (s.pmStartServers !== null && s.pmStartServers !== undefined) {
    rows.push({ label: 'pm.start_servers', value: String(s.pmStartServers) })
  }
  if (s.pmMinSpare !== null && s.pmMinSpare !== undefined) {
    rows.push({ label: 'pm.min_spare_servers', value: String(s.pmMinSpare) })
  }
  if (s.pmMaxSpare !== null && s.pmMaxSpare !== undefined) {
    rows.push({ label: 'pm.max_spare_servers', value: String(s.pmMaxSpare) })
  }
  if (typeof s.pmProcessIdleTimeout === 'string' && s.pmProcessIdleTimeout !== '') {
    rows.push({ label: 'pm.process_idle_timeout', value: s.pmProcessIdleTimeout })
  }
  if (s.pmMaxRequests !== null && s.pmMaxRequests !== undefined) {
    rows.push({ label: 'pm.max_requests', value: String(s.pmMaxRequests) })
  }
  rows.push(
    { label: 'upload_max_filesize', value: s.uploadMaxFilesize },
    { label: 'post_max_size', value: s.postMaxSize },
    { label: 'memory_limit', value: s.memoryLimit },
    { label: 'max_execution_time', value: String(s.maxExecutionTime) }
  )
  return rows
})

/** ---- 新建 / 编辑（admin） ---- */

const formShow = ref(false)
const formTarget = ref<PhpPoolItem | null>(null)

function openCreate(): void {
  if (!auth.isAdmin || !canCreate.value) return
  formTarget.value = null
  formShow.value = true
}

function openEdit(row: PhpPoolItem): void {
  if (!auth.isAdmin || !row.managed) return
  formTarget.value = row
  formShow.value = true
}

function onPoolSaved(): void {
  formTarget.value = null
  void loadPools()
}

function onReloadFailed(msg: string): void {
  restartNotice.value = msg
  void loadPools()
}

/** ---- 删除强确认（admin；仅 managed；SITE_022 引用守卫） ---- */

const deleteTarget = ref<PhpPoolItem | null>(null)
const deleteShow = computed({
  get: () => deleteTarget.value !== null,
  set: (v: boolean) => {
    if (!v) deleteTarget.value = null
  }
})
const deleting = ref(false)
const deleteBlockedSites = ref<string[]>([])
const deleteBlockedRefs = ref<string[]>([])
const deleteError = ref('')
const deleteConfigErrors = ref<string[]>([])
const deleteConfigDiff = ref('')

function openDelete(row: PhpPoolItem): void {
  if (!auth.isAdmin || !row.managed) return
  deleteBlockedSites.value = []
  deleteBlockedRefs.value = []
  deleteError.value = ''
  deleteConfigErrors.value = []
  deleteConfigDiff.value = ''
  deleting.value = false
  deleteTarget.value = row
}

async function confirmDelete(): Promise<void> {
  const target = deleteTarget.value
  if (target === null || deleting.value) return
  deleting.value = true
  deleteBlockedSites.value = []
  deleteBlockedRefs.value = []
  deleteError.value = ''
  deleteConfigErrors.value = []
  deleteConfigDiff.value = ''
  try {
    const result = await phpPoolDelete(target.phpVersion ?? '', target.name)
    message.success(t('pool 已删除'))
    if (result.serviceRestarted === false) message.warning(poolServiceNotRunningText())
    deleteTarget.value = null
    await loadPools()
  } catch (e) {
    if (e instanceof ApiError && e.is('SITE_022')) {
      const refs = poolInUseRefs(e.data)
      deleteBlockedSites.value = refs.sites
      deleteBlockedRefs.value = refs.references
      return
    }
    const info = classifyPhpPoolError(e)
    if (info.kind === 'config_invalid') {
      deleteError.value = info.message
      deleteConfigErrors.value = info.configError?.errors ?? []
      deleteConfigDiff.value = info.configError?.diff ?? ''
      if (info.configError?.reasonText) {
        deleteError.value = `${info.message}：${info.configError.reasonText}`
      }
      void loadPools()
      return
    }
    if (info.kind === 'reload_failed') {
      message.error(info.message)
      deleteTarget.value = null
      restartNotice.value = info.message
      void loadPools()
      return
    }
    if (info.kind === 'not_managed') {
      message.error(info.message)
      deleteTarget.value = null
      void loadPools()
      return
    }
    deleteError.value = info.message
  } finally {
    deleting.value = false
  }
}

watch(show, (open) => {
  if (open) {
    versionFilter.value = ''
    restartNotice.value = null
    formShow.value = false
    formTarget.value = null
    deleteTarget.value = null
    detailShow.value = false
    detailPool.value = null
    detailData.value = null
    void loadPools()
  } else {
    restartNotice.value = null
    detailShow.value = false
    formShow.value = false
    deleteTarget.value = null
  }
})

const MONO = { fontFamily: 'var(--dg-font-mono)' }
const ROW_ACTIONS = { display: 'flex', flexWrap: 'wrap', gap: '8px', alignItems: 'center' } as const

function refsTooltip(row: PhpPoolItem): string {
  return (row.references ?? []).map((r) => phpPoolReferenceLabel(r)).join('\n')
}

const columns = computed<DataTableColumns<PhpPoolItem>>(() => {
  const cols: DataTableColumns<PhpPoolItem> = [
    {
      title: t('pool 名'),
      key: 'name',
      minWidth: 160,
      render: (row) => {
        const kids = [h('span', { style: MONO }, row.name)]
        if (row.reserved) {
          kids.push(h(NTag, { size: 'small', bordered: false }, { default: () => t('各版本默认') }))
        }
        return h('span', { class: 'pool-name-cell' }, kids)
      }
    },
    {
      title: t('PHP 版本'),
      key: 'phpVersion',
      width: 100,
      render: (row) => h('span', { style: MONO }, row.phpVersion ?? '—')
    },
    {
      title: t('来源'),
      key: 'managed',
      width: 110,
      render: (row) =>
        row.managed
          ? h(NTag, { type: 'info', size: 'small', bordered: false }, { default: () => t('面板创建') })
          : h(NTag, { size: 'small', bordered: false }, { default: () => t('存量·只读') })
    },
    {
      title: t('进程管理'),
      key: 'pm',
      minWidth: 200,
      render: (row) => h('span', { style: MONO }, phpPoolPmSummary(row))
    },
    {
      title: t('引用站点'),
      key: 'references',
      width: 130,
      render: (row) => {
        const refs = row.references ?? []
        if (refs.length === 0) return '—'
        const label =
          row.siteCount > 0
            ? t('{n} 个站点', { n: row.siteCount })
            : t('{n} 个配置块', { n: refs.length })
        return h(
          NTooltip,
          { trigger: 'hover' },
          {
            trigger: () => h('span', null, label),
            default: () => h('span', { style: { whiteSpace: 'pre-wrap' } }, refsTooltip(row))
          }
        )
      }
    },
    {
      title: t('操作'),
      key: 'actions',
      width: 220,
      fixed: 'right',
      render: (row) => {
        const buttons = [
          h(
            NButton,
            { size: 'small', onClick: () => void openDetail(row) },
            { default: () => t('查看配置') }
          )
        ]
        if (auth.isAdmin && row.managed) {
          buttons.push(
            h(
              NButton,
              { size: 'small', onClick: () => openEdit(row) },
              { default: () => t('编辑') }
            ),
            h(
              NButton,
              { size: 'small', type: 'error', ghost: true, onClick: () => openDelete(row) },
              { default: () => t('删除') }
            )
          )
        }
        return h('div', { style: ROW_ACTIONS }, buttons)
      }
    }
  ]
  return cols
})
</script>

<template>
  <n-drawer v-model:show="show" :width="960" placement="right">
    <n-drawer-content :title="t('PHP-FPM pool')" closable>
      <div class="toolbar">
        <n-tooltip v-if="auth.isAdmin && !canCreate" trigger="hover">
          <template #trigger>
            <span class="disabled-wrap">
              <n-button size="small" type="primary" disabled>{{ t('新建 pool') }}</n-button>
            </span>
          </template>
          {{
            versionSourceAvailable
              ? t('尚未安装 PHP 版本，请先到环境管理安装')
              : t('PHP 版本清单读取失败，请稍后刷新重试')
          }}
        </n-tooltip>
        <n-button
          v-else-if="auth.isAdmin"
          size="small"
          type="primary"
          @click="openCreate"
        >
          {{ t('新建 pool') }}
        </n-button>
        <n-select
          size="small"
          class="version-filter"
          :value="versionFilter"
          :options="versionOptions"
          :disabled="!versionSourceAvailable"
          :placeholder="versionSourceAvailable ? t('筛选 PHP 版本') : t('PHP 版本清单读取失败，请稍后刷新重试')"
          @update:value="onVersionFilterChange"
        />
        <n-button size="small" :loading="loading" @click="loadPools">{{ t('刷新') }}</n-button>
        <span class="hint">{{ t('pool 配置文件即事实源；存量 pool 只读呈现。') }}</span>
      </div>

      <n-alert
        v-if="!versionSourceAvailable"
        type="warning"
        :closable="false"
        class="notice"
      >
        {{ t('PHP 版本清单读取失败，请稍后刷新重试') }}
      </n-alert>

      <n-alert
        v-if="restartNotice !== null"
        type="error"
        closable
        class="notice"
        @close="restartNotice = null"
      >
        {{ restartNotice }}
        <router-link to="/env/php_fpm" class="env-link">
          {{ t('到环境管理重启 PHP-FPM') }}
        </router-link>
      </n-alert>

      <n-alert v-if="loadError !== null" type="error">
        {{ loadError }}
        <n-button size="tiny" @click="loadPools">{{ t('重试') }}</n-button>
      </n-alert>

      <n-data-table
        v-else
        :columns="columns"
        :data="pools"
        :loading="loading"
        :row-key="(row: PhpPoolItem) => `${row.phpVersion ?? ''}:${row.name}`"
        :scroll-x="1080"
        :bordered="false"
        size="small"
      >
        <template #empty>
          <n-empty v-if="!loading" :description="t('还没有 pool')" size="small" />
        </template>
      </n-data-table>

      <!-- 查看配置（只读；两角色） -->
      <n-modal
        v-model:show="detailShow"
        preset="card"
        :title="t('pool 配置 · {pool}', { pool: detailPool?.name ?? '' })"
        style="width: 760px"
      >
        <n-spin :show="detailLoading">
          <n-alert v-if="detailError !== null" type="error">{{ detailError }}</n-alert>
          <div v-else-if="detailData !== null" class="detail-body">
            <div class="detail-meta">
              <span class="mono">{{ detailData.file }}</span>
              <n-tag size="small" :type="detailData.managed ? 'info' : 'default'" :bordered="false">
                {{ detailData.managed ? t('面板创建') : t('存量·只读') }}
              </n-tag>
            </div>
            <n-descriptions :column="2" label-placement="left" size="small" bordered>
              <n-descriptions-item
                v-for="row in detailSettingsRows"
                :key="row.label"
                :label="row.label"
              >
                <span class="mono">{{ row.value }}</span>
              </n-descriptions-item>
            </n-descriptions>
            <div v-if="(detailData.references ?? []).length > 0" class="refs">
              <div class="refs-title">{{ t('引用站点') }}</div>
              <n-tag
                v-for="(r, i) in detailData.references"
                :key="i"
                size="small"
                :bordered="false"
              >
                {{ phpPoolReferenceLabel(r) }}
              </n-tag>
            </div>
            <n-alert v-if="detailData.tooLarge" type="warning" :closable="false">
              {{ t('配置文件超过 64 KiB，不在面板中展示正文') }}
            </n-alert>
            <pre v-else-if="detailData.content !== null" class="content">{{ detailData.content }}</pre>
          </div>
        </n-spin>
      </n-modal>

      <!-- 新建 / 编辑（admin） -->
      <php-pool-form-modal
        v-if="auth.isAdmin"
        v-model:show="formShow"
        :pool="formTarget"
        :php-versions="phpVersions"
        :default-php-version="defaultPhpVersion"
        @saved="onPoolSaved"
        @reload-failed="onReloadFailed"
        @refresh="loadPools"
      />

      <!-- 删除强确认（admin；仅 managed） -->
      <n-modal
        v-model:show="deleteShow"
        preset="card"
        :title="t('删除 pool')"
        style="width: 520px"
        :mask-closable="false"
        :closable="!deleting"
        :close-on-esc="!deleting"
      >
        <div v-if="deleteTarget !== null" class="del-body">
          <n-alert type="warning" :bordered="false" :closable="false">
            {{
              t('将删除 pool {pool}（PHP {phpVersion}）的配置文件并重启 PHP-FPM 服务', {
                pool: deleteTarget.name,
                phpVersion: deleteTarget.phpVersion ?? ''
              })
            }}
          </n-alert>
          <n-alert
            v-if="deleteBlockedSites.length > 0 || deleteBlockedRefs.length > 0"
            type="error"
            :title="t('该 pool 仍被站点使用，不能删除')"
            :bordered="false"
          >
            <div class="blocked-list">
              <n-tag
                v-for="s in deleteBlockedSites"
                :key="`s-${s}`"
                size="small"
                :bordered="false"
              >
                {{ s }}
              </n-tag>
              <n-tag
                v-for="r in deleteBlockedRefs"
                :key="`r-${r}`"
                size="small"
                :bordered="false"
              >
                {{ r }}
              </n-tag>
            </div>
            <div class="guard-hint">{{ t('请先在站点详情切换 PHP 版本 / pool') }}</div>
          </n-alert>
          <n-alert v-else-if="deleteError !== ''" type="error" :title="deleteError" :bordered="false">
            <n-collapse v-if="deleteConfigErrors.length > 0 || deleteConfigDiff !== ''">
              <n-collapse-item :title="t('检测输出')" name="detail">
                <pre v-if="deleteConfigErrors.length > 0" class="detect-out">{{ deleteConfigErrors.join('\n') }}</pre>
                <pre v-if="deleteConfigDiff !== ''" class="detect-out">{{ deleteConfigDiff }}</pre>
              </n-collapse-item>
            </n-collapse>
          </n-alert>
        </div>
        <template #footer>
          <n-space justify="end">
            <n-button :disabled="deleting" @click="deleteTarget = null">{{ t('取消') }}</n-button>
            <n-button
              type="error"
              :loading="deleting"
              :disabled="deleting || deleteTarget === null"
              @click="confirmDelete"
            >
              {{ t('确认删除') }}
            </n-button>
          </n-space>
        </template>
      </n-modal>
    </n-drawer-content>
  </n-drawer>
</template>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 12px;
}
.version-filter {
  width: 170px;
}
.hint {
  font-size: 12px;
  color: var(--dg-text-3);
}
.disabled-wrap {
  display: inline-flex;
}
.notice {
  margin-bottom: 12px;
}
.env-link {
  margin-left: 8px;
  font-weight: 500;
}
:deep(.pool-name-cell) {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.detail-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.detail-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}
.mono {
  font-family: var(--dg-font-mono);
  font-size: 12px;
  word-break: break-all;
}
.refs {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}
.refs-title {
  font-size: 12px;
  color: var(--dg-text-3);
}
.content {
  margin: 0;
  padding: 10px 12px;
  border: 1px solid var(--dg-line);
  border-radius: 8px;
  background: var(--dg-surface-2);
  font-family: var(--dg-font-mono);
  font-size: 12px;
  line-height: 1.55;
  max-height: 340px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-all;
}
.del-body {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.blocked-list {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 4px;
}
.guard-hint {
  margin-top: 8px;
  font-size: 12.5px;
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
