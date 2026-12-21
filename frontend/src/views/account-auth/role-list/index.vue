<script setup lang="ts">
/**
 * 角色管理页（PageSpec account-auth v1.10 4.4 / 4.4a；路由 /roles；仅保留权限
 * account.role.manage——内置 admin 专属）。
 * 表格：角色名称（内置追加「内置」Tag）/ 角色标识（等宽）/ 说明 / 权限数（+ 权限名 Tooltip;
 * 内置 admin 显示「全部 N 项」）/ 使用人数 / 更新时间 / 操作（内置行无按钮；自定义行编辑、删除）。
 * 工具栏「新建角色」（自定义角色 ≥50 禁用并提示上限）。删除为 NPopconfirm；被使用中按钮禁用 +
 * Tooltip 人数，服务端 AUTH_021 兜底。
 * 角色新建/编辑弹窗（RoleFormModal）：权限目录按模块分组勾选、管理类自动包含查看、
 * 保留权限置灰、至少 1 项。错误 AUTH_019~023 / AUTH_012 字段级内联提示，弹窗保持打开。
 */
import { computed, h, onMounted, ref } from 'vue'
import { NButton, NPopconfirm, NTag, NTooltip, useMessage } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { permissionList, roleCreate, roleDelete, roleList, roleUpdate } from '@/api/auth'
import { ApiError } from '@/api/http'
import { useAuthStore } from '@/stores/auth'
import { isFieldErrorList } from '@/types/auth'
import {
  ROLE_ERROR_TEXT,
  ROLE_LIMIT,
  extractRoleUserCount,
  fieldErrorsToText,
  localizedText,
  permissionDisplayName,
  roleInUseText
} from '@/types/auth'
import type {
  PermissionGroup,
  PermissionItem,
  RoleItem
} from '@/types/auth'
import { formatDateTime } from '@/utils/format'
import { t } from '@/i18n'
import RoleFormModal from './components/RoleFormModal.vue'

const authStore = useAuthStore()
const message = useMessage()

const roles = ref<RoleItem[]>([])
const groups = ref<PermissionGroup[]>([])
const permItems = ref<PermissionItem[]>([])
const permTotal = ref(0)
const loading = ref(false)
const loadError = ref(false)

const modalShow = ref(false)
const modalMode = ref<'create' | 'edit'>('create')
const editingRole = ref<RoleItem | null>(null)
const submitting = ref(false)
const fieldErrors = ref<{ name: string | null; description: string | null; permissions: string | null }>({
  name: null,
  description: null,
  permissions: null
})
const bannerError = ref<string | null>(null)

const customCount = computed(() => roles.value.filter((r) => !r.builtin).length)
const limitReached = computed(() => customCount.value >= ROLE_LIMIT)

async function load(): Promise<void> {
  loading.value = true
  loadError.value = false
  try {
    const [r, p] = await Promise.all([roleList(), permissionList()])
    roles.value = r.items
    groups.value = p.groups
    permItems.value = p.items
    permTotal.value = p.total > 0 ? p.total : p.items.length
  } catch {
    loadError.value = true
  } finally {
    loading.value = false
  }
}

/** 权限码 → 显示名（优先服务端目录，缺省回退静态名称表） */
function permissionName(code: string): string {
  const item = permItems.value.find((it) => it.code === code)
  return item !== undefined ? localizedText(item.name) : permissionDisplayName(code)
}

/** 权限数文本：内置 admin 显示「全部 N 项」（N=目录总数），其余「{n} 项」 */
function permissionCountText(role: RoleItem): string {
  if (role.builtin && role.code === 'admin') {
    const total = permTotal.value > 0 ? permTotal.value : role.permissions.length
    return t('全部 {n} 项', { n: total })
  }
  return t('{n} 项', { n: role.permissions.length })
}

/** 权限中文名清单（按目录序） */
function permissionNameList(role: RoleItem): string[] {
  if (role.builtin && role.code === 'admin' && permItems.value.length > 0) {
    return permItems.value.map((it) => localizedText(it.name))
  }
  const order = new Map(permItems.value.map((it, idx) => [it.code, idx]))
  const sorted = [...role.permissions].sort(
    (a, b) => (order.get(a) ?? Number.MAX_SAFE_INTEGER) - (order.get(b) ?? Number.MAX_SAFE_INTEGER)
  )
  return sorted.map((code) => permissionName(code))
}

function openCreate(): void {
  modalMode.value = 'create'
  editingRole.value = null
  fieldErrors.value = { name: null, description: null, permissions: null }
  bannerError.value = null
  modalShow.value = true
}

function openEdit(role: RoleItem): void {
  if (role.builtin || role.id === null) return
  modalMode.value = 'edit'
  editingRole.value = role
  fieldErrors.value = { name: null, description: null, permissions: null }
  bannerError.value = null
  modalShow.value = true
}

async function onSubmit(values: {
  name: string
  description: string
  permissions: string[]
}): Promise<void> {
  submitting.value = true
  fieldErrors.value = { name: null, description: null, permissions: null }
  bannerError.value = null
  try {
    if (modalMode.value === 'create') {
      await roleCreate({
        name: values.name,
        description: values.description === '' ? undefined : values.description,
        permissions: values.permissions
      })
      message.success(t('角色已创建'))
    } else if (editingRole.value !== null && editingRole.value.id !== null) {
      await roleUpdate({
        roleId: editingRole.value.id,
        name: values.name,
        description: values.description,
        permissions: values.permissions
      })
      message.success(t('角色已保存'))
    }
    modalShow.value = false
    await load()
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('AUTH_022')) {
        fieldErrors.value = { ...fieldErrors.value, name: t('角色名称已被使用') }
      } else if (e.is('AUTH_012')) {
        if (isFieldErrorList(e.data)) {
          for (const f of e.data) {
            if (f.field === 'name') fieldErrors.value = { ...fieldErrors.value, name: f.message }
            else if (f.field === 'description') {
              fieldErrors.value = { ...fieldErrors.value, description: f.message }
            } else if (f.field === 'permissions') {
              fieldErrors.value = { ...fieldErrors.value, permissions: f.message }
            } else {
              bannerError.value = f.message
            }
          }
        } else {
          bannerError.value = fieldErrorsToText(e.data) ?? t('参数校验失败')
        }
      } else if (e.is('AUTH_023')) {
        bannerError.value = t('自定义角色已达上限（50）')
      } else if (e.is('AUTH_020')) {
        bannerError.value = ROLE_ERROR_TEXT['AUTH_020']
      } else if (e.is('AUTH_019')) {
        message.error(ROLE_ERROR_TEXT['AUTH_019'])
        modalShow.value = false
        await load()
      } else {
        message.error(e.message)
      }
    }
  } finally {
    submitting.value = false
  }
}

async function onDelete(role: RoleItem): Promise<void> {
  if (role.builtin || role.id === null) return
  try {
    await roleDelete({ roleId: role.id })
    message.success(t('角色已删除'))
    await load()
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('AUTH_021')) {
        const count = extractRoleUserCount(e.data) ?? role.userCount
        message.warning(roleInUseText(count))
        await load()
      } else if (e.is('AUTH_020')) {
        message.error(ROLE_ERROR_TEXT['AUTH_020'])
      } else if (e.is('AUTH_019')) {
        message.error(ROLE_ERROR_TEXT['AUTH_019'])
        await load()
      } else {
        message.error(e.message)
      }
    }
  }
}

const columns = computed<DataTableColumns<RoleItem>>(() => [
  { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
  {
    title: t('角色名称'),
    key: 'name',
    width: 180,
    render: (row) =>
      h('span', { class: 'role-name' }, [
        row.name,
        row.builtin
          ? h(NTag, { type: 'info', size: 'small', bordered: false, class: 'builtin-tag' }, {
              default: () => t('内置')
            })
          : null
      ])
  },
  {
    title: t('角色标识'),
    key: 'code',
    width: 140,
    render: (row) => h('span', { class: 'mono' }, row.code)
  },
  {
    title: t('说明'),
    key: 'description',
    width: 200,
    ellipsis: { tooltip: true },
    render: (row) =>
      row.description === ''
        ? h('span', { class: 'muted' }, '—')
        : row.description
  },
  {
    title: t('权限数'),
    key: 'permissions',
    width: 90,
    render: (row) => {
      const text = permissionCountText(row)
      const names = permissionNameList(row)
      if (names.length === 0) return text
      return h(NTooltip, { trigger: 'hover' }, {
        trigger: () => h('span', null, text),
        default: () => names.join(t('、'))
      })
    }
  },
  { title: t('使用人数'), key: 'userCount', width: 90 },
  {
    title: t('更新时间'),
    key: 'updatedAt',
    width: 170,
    render: (row) => formatDateTime(row.updatedAt)
  },
  {
    title: t('操作'),
    key: 'actions',
    width: 130,
    fixed: 'right',
    render: (row) => {
      // 内置角色行不渲染任何按钮（服务端 AUTH_020 兜底）
      if (row.builtin) return h('span', { class: 'muted' }, '—')
      const editBtn = h(
        NButton,
        { size: 'small', onClick: () => openEdit(row) },
        { default: () => t('编辑') }
      )
      const deleteInner =
        row.userCount > 0
          ? h(
              NTooltip,
              { trigger: 'hover' },
              {
                trigger: () =>
                  h(NButton, { size: 'small', type: 'error', ghost: true, disabled: true }, {
                    default: () => t('删除')
                  }),
                default: () =>
                  t('仍被 {n} 个用户使用，请先处理这些用户', { n: row.userCount })
              }
            )
          : h(
              NPopconfirm,
              { onPositiveClick: () => void onDelete(row) },
              {
                trigger: () =>
                  h(
                    NButton,
                    { size: 'small', type: 'error', ghost: true },
                    { default: () => t('删除') }
                  ),
                default: () =>
                  t('确认删除角色「{name}」？删除后不可恢复。', { name: row.name })
              }
            )
      return [editBtn, deleteInner]
    }
  }
])

onMounted(() => {
  void load()
})
</script>

<template>
  <div class="page">
    <n-card :title="t('角色管理')">
      <template #header-extra>
        <n-tooltip v-if="authStore.can('account.role.manage')" :disabled="!limitReached">
          <template #trigger>
            <n-button type="primary" :disabled="limitReached" @click="openCreate">
              {{ t('新建角色') }}
            </n-button>
          </template>
          {{ t('自定义角色已达上限（50）') }}
        </n-tooltip>
      </template>
      <n-alert v-if="!loading && loadError" type="error" :title="t('角色列表加载失败')">
        {{ t('请求未成功，可重试。') }}
        <n-button size="small" @click="load">{{ t('重试') }}</n-button>
      </n-alert>
      <template v-else>
        <n-data-table
          :columns="columns"
          :data="roles"
          :loading="loading"
          :scroll-x="1150"
          :row-key="(row: RoleItem) => row.code"
        />
        <n-empty
          v-if="!loading && loadError === false && roles.length === 0"
          :description="t('暂无角色')"
          class="empty"
        />
      </template>
    </n-card>

    <role-form-modal
      v-model:show="modalShow"
      :mode="modalMode"
      :role="editingRole"
      :groups="groups"
      :items="permItems"
      :submitting="submitting"
      :field-errors="fieldErrors"
      :banner-error="bannerError"
      @submit="onSubmit"
    />
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.empty {
  padding: 24px 0;
}
.role-name {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.builtin-tag {
  flex-shrink: 0;
}
.mono {
  font-family: var(--dg-font-mono);
  font-size: 12px;
}
.muted {
  opacity: 0.55;
}
</style>
