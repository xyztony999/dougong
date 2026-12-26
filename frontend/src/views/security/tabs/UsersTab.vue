<script setup lang="ts">
/**
 * 系统用户页签（PageSpec admin 4.4 / readonly 4.4；api §4.4）：
 * 筛选栏（keyword 防抖 300ms / filter / 分页 10·20·50·100）+ 用户表格（8 列）+ 详情 Drawer +
 * admin：新建用户 / 删除（removeHome + confirmRemoveHome）/ 锁定解锁 / 重置密码。
 * readonly 负空间：无「新建用户」按钮、操作列仅「详情」、详情 Drawer 无底部操作区；
 * 筛选/分页/刷新/详情两角色同等可用。
 */
import { computed, h, onMounted, onUnmounted, ref } from 'vue'
import {
  NButton,
  NDropdown,
  NTag,
  NTooltip
} from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import {
  securityUserDelete,
  securityUserLock,
  securityUserUnlock
} from '@/api/security'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { useSecurityStore } from '@/stores/security'
import type { SecurityUserFilter, SecurityUserItem } from '@/types/security'
import { formatDateTime } from '@/utils/format'
import {
  userFilterOptions,
  userStatusTags,
  userTypeTag
} from '../securityMeta'
import { useSecurityAction } from '../useSecurityAction'
import DangerConfirmModal from '../components/DangerConfirmModal.vue'
import UserCreateModal from '../components/UserCreateModal.vue'
import UserDetailDrawer from '../components/UserDetailDrawer.vue'
import UserResetPasswordModal from '../components/UserResetPasswordModal.vue'

const store = useSecurityStore()
const authStore = useAuthStore()
const canManage = computed(() => authStore.can('security.manage'))
const action = useSecurityAction()

const unsupported = computed(
  () => store.platformUnsupported || store.userListError?.code === 'SEC_002'
)

/* ---------------- 查询条件 ---------------- */

const keywordInput = ref('')
const filter = ref<SecurityUserFilter>('all')
const page = ref(1)
const pageSize = ref(20)
let debounceTimer: ReturnType<typeof setTimeout> | null = null

function currentQuery(): void {
  void store.loadUsers({
    keyword: keywordInput.value.trim() === '' ? undefined : keywordInput.value.trim(),
    filter: filter.value === 'all' ? undefined : filter.value,
    page: page.value,
    pageSize: pageSize.value
  })
}

function clearDebounce(): void {
  if (debounceTimer !== null) {
    clearTimeout(debounceTimer)
    debounceTimer = null
  }
}

function onKeywordInput(): void {
  clearDebounce()
  debounceTimer = setTimeout(() => {
    debounceTimer = null
    page.value = 1
    currentQuery()
  }, 300)
}

function onSearchImmediate(): void {
  clearDebounce()
  page.value = 1
  currentQuery()
}

function onFilterChange(): void {
  clearDebounce()
  page.value = 1
  currentQuery()
}

function onPageChange(p: number): void {
  page.value = p
  currentQuery()
}

function onPageSizeChange(size: number): void {
  pageSize.value = size
  page.value = 1
  currentQuery()
}

function refresh(): void {
  clearDebounce()
  currentQuery()
}

/* ---------------- 表格 ---------------- */

function userStatusCell(row: SecurityUserItem): ReturnType<typeof h> {
  const tags = userStatusTags(row)
  if (tags.length === 0) return h('span', {}, '—')
  return h(
    'div',
    { class: 'sec-tag-list' },
    tags.map((tag) => h(NTag, { size: 'small', type: tag.tag }, { default: () => tag.label }))
  )
}

function typeCell(row: SecurityUserItem): ReturnType<typeof h> {
  const view = userTypeTag(row)
  return h(NTag, { size: 'small', type: view.tag }, { default: () => view.label })
}

function moreOptions(): { label: string; key: string }[] {
  return [
    { label: t('重置密码'), key: 'reset-password' },
    { label: t('删除'), key: 'delete' }
  ]
}

function onMoreSelect(key: string, row: SecurityUserItem): void {
  if (key === 'reset-password') openReset(row.username)
  if (key === 'delete') openDelete(row)
}

const columns = computed<DataTableColumns<SecurityUserItem>>(() => {
  const cols: DataTableColumns<SecurityUserItem> = [
    {
      title: t('用户名'),
      key: 'username',
      width: 150,
      fixed: 'left',
      render: (row) =>
        h(
          NButton,
          {
            text: true,
            type: 'primary',
            onClick: () => openDetail(row.username)
          },
          { default: () => h('span', { class: 'sec-mono' }, row.username) }
        )
    },
    { title: 'UID', key: 'uid', width: 80 },
    { title: t('主组 GID'), key: 'gid', width: 90 },
    {
      title: t('家目录'),
      key: 'home',
      width: 180,
      ellipsis: { tooltip: true }
    },
    {
      title: t('登录 Shell'),
      key: 'shell',
      width: 150,
      ellipsis: { tooltip: true },
      render: (row) => h('span', { class: 'sec-mono' }, row.shell)
    },
    { title: t('类型'), key: 'type', width: 130, render: (row) => typeCell(row) },
    { title: t('状态'), key: 'status', width: 170, render: (row) => userStatusCell(row) }
  ]
  cols.push({
    title: t('操作'),
    key: 'actions',
    width: 220,
    fixed: 'right',
    render: (row) => {
      const nodes: ReturnType<typeof h>[] = [
        h(
          NButton,
          { size: 'small', onClick: () => openDetail(row.username) },
          { default: () => t('详情') }
        )
      ]
      if (canManage.value && row.isRegular) {
        const lockLabel = row.locked === true ? t('解锁') : t('锁定')
        nodes.push(
          h(
            NTooltip,
            { trigger: 'hover', disabled: row.locked !== null },
            {
              trigger: () =>
                h(
                  NButton,
                  {
                    size: 'small',
                    disabled: row.locked === null || action.submitting.value,
                    loading: action.submitting.value,
                    onClick: () => onToggleLock(row)
                  },
                  { default: () => lockLabel }
                ),
              default: () => t('无法读取口令状态')
            }
          )
        )
        nodes.push(
          h(
            NDropdown,
            {
              trigger: 'click',
              options: moreOptions(),
              onSelect: (key: string) => onMoreSelect(key, row)
            },
            { default: () => h(NButton, { size: 'small' }, { default: () => t('更多') }) }
          )
        )
      }
      return h('div', { class: 'sec-row-actions' }, nodes)
    }
  })
  return cols
})

const filtered = computed(() => keywordInput.value.trim() !== '' || filter.value !== 'all')

const emptyText = computed(() =>
  filtered.value ? t('没有找到符合条件的用户，换个关键词或筛选条件再试。') : t('还没有用户。')
)

const shellCandidates = computed<string[]>(() => {
  const set = new Set<string>()
  for (const u of store.userList?.items ?? []) {
    if (u.shell !== '') set.add(u.shell)
  }
  return [...set]
})

/* ---------------- 详情 Drawer ---------------- */

const detailShow = ref(false)
const detailUsername = ref<string | null>(null)

function openDetail(username: string): void {
  detailUsername.value = username
  detailShow.value = true
}

async function reloadDetailIfOpen(username: string): Promise<void> {
  if (detailShow.value && detailUsername.value === username) {
    await store.loadUserDetail(username)
  }
}

function onDrawerRefresh(): void {
  refresh()
}

function onDrawerLock(username: string): void {
  onToggleLock({ username, isRegular: true, locked: false })
}

function onDrawerUnlock(username: string): void {
  onToggleLock({ username, isRegular: true, locked: true })
}

function userRowKey(row: SecurityUserItem): string {
  return row.username
}

/* ---------------- 锁定 / 解锁（两步强确认） ---------------- */

function onToggleLock(row: Pick<SecurityUserItem, 'username' | 'isRegular' | 'locked'>): void {
  if (!canManage.value || !row.isRegular || row.locked === null) return
  const locking = !row.locked
  const username = row.username
  void action.runWrite({
    title: locking
      ? t('确认锁定用户 {username}', { username })
      : t('确认解锁用户 {username}', { username }),
    submit: (confirmDanger) => {
      const body = { username, ...(confirmDanger ? { confirmDanger: true } : {}) }
      return locking ? securityUserLock(body) : securityUserUnlock(body)
    },
    onSuccess: async (res) => {
      if (!res.changed) {
        action.message.info(locking ? t('该用户已经是锁定状态') : t('该用户当前未锁定'))
      } else {
        action.message.success(
          locking
            ? t('已锁定用户 {username}', { username })
            : t('已解锁用户 {username}', { username })
        )
      }
      await store.refreshUsers()
      await reloadDetailIfOpen(username)
    },
    refresh: async () => {
      await store.refreshUsers()
      await reloadDetailIfOpen(username)
    }
  })
}

/* ---------------- 删除用户弹窗 ---------------- */

const deleteShow = ref(false)
const deleteTarget = ref<{ username: string; uid: number } | null>(null)
const removeHome = ref(false)

function openDelete(row: Pick<SecurityUserItem, 'username' | 'uid'>): void {
  deleteTarget.value = { username: row.username, uid: row.uid }
  removeHome.value = false
  deleteShow.value = true
}

function onSubmitDelete(): void {
  const target = deleteTarget.value
  if (target === null) return
  const username = target.username
  const remove = removeHome.value
  void action.runWrite({
    title: t('确认删除用户 {username}', { username }),
    submit: (confirmDanger) =>
      securityUserDelete({
        username,
        removeHome: remove,
        ...(confirmDanger ? { confirmDanger: true } : {}),
        ...(confirmDanger && remove ? { confirmRemoveHome: true } : {})
      }),
    onError: (view) => {
      if (view.code === 'SEC_023') {
        action.message.error(view.message)
        deleteShow.value = false
        if (detailUsername.value === username) detailShow.value = false
        void store.refreshUsers()
        return true
      }
      return false
    },
    onSuccess: async (res) => {
      action.message.success(t('用户 {username} 已删除', { username: res.username }))
      deleteShow.value = false
      if (detailUsername.value === res.username) detailShow.value = false
      await store.refreshUsers()
    },
    refresh: () => store.refreshUsers()
  })
}

/* ---------------- 新建用户弹窗 ---------------- */

const createShow = ref(false)

function onCreated(): void {
  page.value = 1
  refresh()
}

/* ---------------- 重置密码弹窗 ---------------- */

const resetShow = ref(false)
const resetUsername = ref('')

function openReset(username: string): void {
  resetUsername.value = username
  resetShow.value = true
}

function onPasswordReset(username: string): void {
  void store.refreshUsers()
  void reloadDetailIfOpen(username)
}

function onResetRefresh(): void {
  void store.refreshUsers()
}

/* ---------------- 生命周期 ---------------- */

onMounted(() => {
  currentQuery()
})

onUnmounted(() => {
  clearDebounce()
  store.closeUserDetail()
})
</script>

<template>
  <div class="sec-tab-body">
    <n-result
      v-if="unsupported"
      status="error"
      :title="t('当前环境不支持该功能')"
      :description="store.platformReason ?? t('仅支持 Linux + systemd 环境')"
    />

    <template v-else>
      <!-- 查询区 -->
      <n-card size="small">
        <div class="sec-toolbar">
          <n-input
            v-model:value="keywordInput"
            clearable
            style="width: 240px"
            :maxlength="64"
            :placeholder="t('按用户名、UID 或注释搜索')"
            @update:value="onKeywordInput"
            @keyup.enter="onSearchImmediate"
          />
          <n-select
            v-model:value="filter"
            style="width: 170px"
            :options="userFilterOptions"
            @update:value="onFilterChange"
          />
          <n-button size="small" :loading="store.userListLoading" @click="refresh">
            {{ t('刷新') }}
          </n-button>
          <div class="sec-toolbar-spacer" />
          <span v-if="store.userList !== null" class="sec-muted">
            {{ t('共 {n} 个用户 · 生成时间：{time}', { n: store.userList.total, time: formatDateTime(store.userList.generatedAt) }) }}
          </span>
          <n-button v-if="canManage" type="primary" size="small" @click="createShow = true">
            {{ t('新建用户') }}
          </n-button>
        </div>
      </n-card>

      <n-card :title="t('系统用户')" size="small">
        <n-alert
          v-if="store.userList !== null && !store.userList.shadowAvailable"
          type="warning"
          class="sec-block-gap"
        >
          {{ t('无法读取 /etc/shadow，口令状态（是否锁定、是否设密码）暂不可用。') }}
        </n-alert>

        <n-result
          v-if="store.userListError !== null"
          status="error"
          :title="t('用户列表加载失败')"
          :description="store.userListError.message"
        >
          <template #footer>
            <n-button @click="refresh">{{ t('重试') }}</n-button>
          </template>
        </n-result>

        <n-spin v-else :show="store.userListLoading">
          <n-data-table
            v-if="store.userList !== null && store.userList.items.length > 0"
            size="small"
            :columns="columns"
            :data="store.userList.items"
            :scroll-x="1180"
            :row-key="userRowKey"
          />
          <n-empty v-else-if="store.userList !== null" :description="emptyText" />
        </n-spin>

        <div v-if="store.userList !== null && store.userList.total > 0" class="sec-pager">
          <n-pagination
            :page="page"
            :page-size="pageSize"
            :item-count="store.userList.total"
            :page-sizes="[10, 20, 50, 100]"
            show-size-picker
            @update:page="onPageChange"
            @update:page-size="onPageSizeChange"
          />
        </div>
      </n-card>

      <!-- 删除用户弹窗（admin） -->
      <n-modal v-model:show="deleteShow" preset="card" :title="t('删除用户 {username}', { username: deleteTarget?.username ?? '' })" style="width: 520px" :mask-closable="false">
        <template v-if="deleteTarget !== null">
          <n-alert type="warning" :show-icon="true" class="sec-block-gap">
            {{ t('将删除系统用户 {username}（UID {uid}）。删除后该用户不能再登录；用户名和 UID 可能被后续新建的用户复用。', { username: deleteTarget.username, uid: deleteTarget.uid }) }}
          </n-alert>
          <n-checkbox v-model:checked="removeHome">
            {{ t('同时删除家目录（removeHome）') }}
          </n-checkbox>
          <div v-if="removeHome" class="sec-muted sec-block-top">
            {{ t('勾选后该用户的家目录和里面的文件将无法恢复。') }}
          </div>
          <div v-else class="sec-muted sec-block-top">{{ t('不勾选只删除账号，家目录会保留。') }}</div>
        </template>
        <template #footer>
          <div class="sec-modal-footer">
            <n-button :disabled="action.submitting.value" @click="deleteShow = false">{{ t('取消') }}</n-button>
            <n-button type="error" :loading="action.submitting.value" @click="onSubmitDelete">
              {{ t('确认删除') }}
            </n-button>
          </div>
        </template>
      </n-modal>

      <!-- 新建用户 / 重置密码 / 详情 Drawer -->
      <UserCreateModal v-model:show="createShow" :shell-candidates="shellCandidates" @created="onCreated" />
      <UserResetPasswordModal
        v-model:show="resetShow"
        :username="resetUsername"
        @reset="onPasswordReset"
        @refresh="onResetRefresh"
      />
      <UserDetailDrawer
        v-model:show="detailShow"
        :username="detailUsername"
        @lock="onDrawerLock"
        @unlock="onDrawerUnlock"
        @reset-password="openReset"
        @delete-user="openDelete"
        @refresh="onDrawerRefresh"
      />

      <DangerConfirmModal
        :state="action.confirmState"
        @confirm="action.confirmExecute"
        @cancel="action.cancelConfirm"
        @after-leave="action.resetConfirmState"
      />
    </template>
  </div>
</template>

<style scoped>
.sec-tab-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.sec-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}
.sec-toolbar-spacer {
  flex: 1;
}
.sec-muted {
  color: var(--dg-text-3);
  font-size: 12px;
}
.sec-mono {
  font-family: var(--dg-font-mono);
}
.sec-tag-list {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}
.sec-row-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}
.sec-block-gap {
  margin-bottom: 10px;
}
.sec-block-top {
  margin-top: 8px;
}
.sec-pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
}
.sec-modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
