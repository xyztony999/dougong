<script setup lang="ts">
import { computed, h, onMounted, ref } from 'vue'
import { useMessage } from 'naive-ui'
import { NButton, NPopconfirm, NTag, NTooltip } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { sessionList, sessionRevoke } from '@/api/auth'
import { useAuthStore } from '@/stores/auth'
import { t } from '@/i18n'
import type { SessionListItem } from '@/types/auth'
import { formatDateTime } from '@/utils/format'

const message = useMessage()
const authStore = useAuthStore()

const records = ref<SessionListItem[]>([])
const loading = ref(false)

/** 列定义：API 全量返回有效会话、按 lastActiveAt 倒序（无查询参数——诚实无查询区） */
const columns = computed<DataTableColumns<SessionListItem>>(() => {
  const base: DataTableColumns<SessionListItem> = [
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    { title: t('用户名'), key: 'username', width: 140 },
    { title: t('会话标识'), key: 'id', width: 140, render: (row) => row.id },
    { title: t('建立时间'), key: 'createdAt', width: 180, render: (row) => formatDateTime(row.createdAt) },
    { title: t('最后活跃'), key: 'lastActiveAt', width: 180, render: (row) => formatDateTime(row.lastActiveAt) },
    {
      title: t('来源'),
      key: 'sourceIp',
      width: 140,
      // v0.7 B5②：悬浮展示该会话的浏览器与设备信息（接口下发 userAgent 原文，api D-12）；
      // userAgent 为 null（早期登录未记录）时不渲染悬浮、仅显示地址
      render: (row) => {
        const ip = row.sourceIp ?? '—'
        if (row.userAgent === null || row.userAgent === '') return ip
        return h(
          NTooltip,
          null,
          {
            trigger: () => h('span', ip),
            default: () => row.userAgent
          }
        )
      }
    },
    {
      title: t('标记'),
      key: 'current',
      width: 100,
      render: (row) =>
        row.current
          ? h(NTag, { type: 'info', size: 'small', bordered: false }, { default: () => t('当前会话') })
          : null
    }
  ]
  if (authStore.isAdmin) {
    base.push({
      title: t('操作'),
      key: 'actions',
      width: 120,
      fixed: 'right',
      render: (row) =>
        h(
          NPopconfirm,
          {
            // 当前会话禁用强制下线（登出走框架登出，PageSpec 4.2）
            onPositiveClick: () => void onRevoke(row)
          },
          {
            trigger: () =>
              h(
                NButton,
                { size: 'small', type: 'error', ghost: true, disabled: row.current },
                { default: () => t('强制下线') }
              ),
            default: () => t('确认强制下线 {username}？该用户将立即被退出登录。', { username: row.username })
          }
        )
    })
  }
  return base
})

const loadError = ref(false)

async function load(): Promise<void> {
  loading.value = true
  loadError.value = false
  try {
    const data = await sessionList()
    records.value = data.items
  } catch {
    loadError.value = true // v1.3 加载失败态（NAlert+重试，不呈现裸空表格）
  } finally {
    loading.value = false
  }
}

async function onRevoke(row: SessionListItem): Promise<void> {
  try {
    await sessionRevoke({ sessionId: row.id })
    message.success(t('已强制下线 {username}', { username: row.username }))
  } catch {
    // 错误已由拦截器统一提示
  } finally {
    await load()
  }
}

onMounted(() => {
  void load()
})
</script>

<template>
  <div class="page">
    <n-card :title="t('在线会话')">
      <template #header-extra>
        <n-button size="small" @click="load">{{ t('刷新') }}</n-button>
      </template>
      <n-alert v-if="!loading && loadError" type="error" :title="t('会话列表加载失败')">
        {{ t('请求未成功，可重试。') }}
        <n-button size="small" @click="load">{{ t('重试') }}</n-button>
      </n-alert>
      <n-data-table
        v-else
        :columns="columns"
        :data="records"
        :loading="loading"
        :scroll-x="960"
        :row-key="(row: SessionListItem) => row.id"
      />
    </n-card>
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
</style>
