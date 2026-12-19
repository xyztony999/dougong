<script setup lang="ts">
/**
 * 已移出的站点弹窗（PageSpec 4.1 v1.4；入口=状态区「已移出的站点 (N)」，两角色可进入）。
 * 数据源=sitesStore.unmanagedItems（随 site/list 返回，不额外发请求）；admin 行内
 * 「重新管理」NPopconfirm → siteManage（POST /sites/site/manage）→ toast + 刷新 siteList
 * （弹窗数据随 store 响应式更新）；readonly 无操作列（负空间）。
 */
import { computed, h, ref } from 'vue'
import { NButton, NPopconfirm, NTooltip, useMessage } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import type { VNode } from 'vue'
import { siteManage } from '@/api/site'
import { ApiError } from '@/api/http'
import { useAuthStore } from '@/stores/auth'
import { useSitesStore } from '@/stores/site'
import type { UnmanagedSiteItem } from '@/types/site'
import { formatDateTime } from '@/utils/format'
import { t } from '@/i18n'

const show = defineModel<boolean>('show', { default: false })

const emit = defineEmits<{
  /** 重新管理成功（站点清单已变化） */
  changed: []
}>()

const authStore = useAuthStore()
const store = useSitesStore()
const message = useMessage()

const managingId = ref<number | null>(null)

async function onManage(item: UnmanagedSiteItem): Promise<void> {
  managingId.value = item.id
  try {
    await siteManage(item.id)
    // 弹窗数据=store.unmanagedItems，重新拉取列表后该行随响应式更新消失
    await store.loadList()
    message.success(t('已重新加入管理'))
    emit('changed')
  } catch (e) {
    // siteManage 幂等（restored=false 亦为成功），失败如实呈现（拦截器只提示 AUTH 族）
    message.error(e instanceof ApiError ? e.message : t('操作失败，请重试'))
  } finally {
    managingId.value = null
  }
}

const columns = computed<DataTableColumns<UnmanagedSiteItem>>(() => {
  const base: DataTableColumns<UnmanagedSiteItem> = [
    {
      title: t('来源文件'),
      key: 'sourceFile',
      width: 260,
      ellipsis: { tooltip: true },
      render: (row) => row.sourceFile
    },
    {
      title: t('域名'),
      key: 'serverNames',
      width: 220,
      render: (row): VNode => {
        const text = row.serverNames.join(', ')
        if (row.serverNames.length <= 1) return h('span', null, text)
        return h(NTooltip, null, { trigger: () => h('span', null, text), default: () => text })
      }
    },
    {
      title: t('移出时间'),
      key: 'movedAt',
      width: 180,
      render: (row) => formatDateTime(row.movedAt)
    }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 120,
      render: (row) => {
        const btn = h(
          NButton,
          {
            size: 'small',
            type: 'primary',
            ghost: true,
            loading: managingId.value === row.id,
            disabled: managingId.value !== null && managingId.value !== row.id
          },
          { default: () => t('重新管理') }
        )
        return h(
          NPopconfirm,
          { onPositiveClick: () => void onManage(row) },
          {
            trigger: () => btn,
            default: () =>
              t('将 {site} 重新加入面板管理？', {
                site: row.serverNames.join(', ') || row.sourceFile
              })
          }
        )
      }
    })
  }
  return base
})

function rowKey(row: UnmanagedSiteItem): number {
  return row.id
}

/** 清单中的站点若已被改名或删除，重新管理后不会出现在站点列表中（登记按来源文件与域名定位，如实呈现） */
const tableData = computed(() => store.unmanagedItems)
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="t('已移出的站点')"
    style="width: 720px"
    :mask-closable="true"
  >
    <div class="hint">
      {{ t('这些站点仍按原配置运行，只是不再由面板展示与修改。可随时重新加入管理。') }}
    </div>
    <n-data-table
      :columns="columns"
      :data="tableData"
      size="small"
      :row-key="rowKey"
      :loading="store.listLoading"
    >
      <template #empty>
        <n-empty v-if="tableData.length === 0" :description="t('没有已移出的站点')" class="empty" />
      </template>
    </n-data-table>
  </n-modal>
</template>

<style scoped>
.hint {
  font-size: 12px;
  opacity: 0.65;
  margin-bottom: 10px;
  line-height: 1.7;
}
.empty {
  padding: 24px 0;
}
</style>
