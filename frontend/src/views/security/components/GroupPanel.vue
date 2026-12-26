<script setup lang="ts">
/**
 * 用户组面板（PageSpec admin 4.5.1 / readonly 4.5；api §4.4 D-13）：
 * 关键词搜索（防抖 300ms）+ 用户组表（组名 / GID / 成员 / 类型 / 主组归属 / 操作）。
 * admin：新建用户组、添加成员、移除成员、删除（仅非系统组；系统组行不渲染写操作）；
 * 全部写动作两步强确认；删除按钮在组非空或仍为主组时禁用并附 tooltip（服务端 SEC_030 兜底）。
 * readonly 负空间：无新建按钮、操作列全部为「—」。
 */
import { computed, h, onMounted, onUnmounted, reactive, ref } from 'vue'
import { NButton, NTag, NTooltip } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import {
  securityGroupAddMember,
  securityGroupCreate,
  securityGroupDelete,
  securityGroupRemoveMember
} from '@/api/security'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { useSecurityStore } from '@/stores/security'
import type {
  GroupCreateResult,
  GroupDeleteResult,
  GroupMemberResult,
  SecurityGroupItem
} from '@/types/security'
import { formatDateTime } from '@/utils/format'
import { groupTypeTag, userOptionLabel } from '../securityMeta'
import { useSecurityAction } from '../useSecurityAction'
import DangerConfirmModal from './DangerConfirmModal.vue'

const store = useSecurityStore()
const authStore = useAuthStore()
const canManage = computed(() => authStore.can('security.manage'))
const action = useSecurityAction()

const keywordInput = ref('')
let debounceTimer: ReturnType<typeof setTimeout> | null = null

function clearDebounce(): void {
  if (debounceTimer !== null) {
    clearTimeout(debounceTimer)
    debounceTimer = null
  }
}

function load(keyword: string): void {
  void store.loadGroups(keyword === '' ? undefined : keyword)
}

function onKeywordInput(): void {
  clearDebounce()
  debounceTimer = setTimeout(() => {
    debounceTimer = null
    load(keywordInput.value.trim())
  }, 300)
}

function onSearchImmediate(): void {
  clearDebounce()
  load(keywordInput.value.trim())
}

function refresh(): void {
  clearDebounce()
  load(store.groupKeyword ?? '')
}

async function reloadAll(): Promise<void> {
  await store.refreshGroups()
  await store.loadGroupCandidates()
}

/* ---------------- 表格 ---------------- */

function tagList(values: string[]): ReturnType<typeof h> {
  if (values.length === 0) return h('span', {}, '—')
  return h(
    'div',
    { class: 'sec-tag-list' },
    values.map((v) => h(NTag, { size: 'small', type: 'default' }, { default: () => v }))
  )
}

const deleteDisabledReason = (row: SecurityGroupItem): string =>
  row.members.length > 0 || row.primaryOf.length > 0 ? t('组内还有成员，或仍是某个用户的主组，不能删除') : ''

function deleteDisabled(row: SecurityGroupItem): boolean {
  return row.members.length > 0 || row.primaryOf.length > 0
}

const columns = computed<DataTableColumns<SecurityGroupItem>>(() => {
  const cols: DataTableColumns<SecurityGroupItem> = [
    {
      title: t('组名'),
      key: 'name',
      width: 150,
      render: (row) => h('span', { class: 'sec-mono' }, row.name)
    },
    { title: 'GID', key: 'gid', width: 80 },
    { title: t('成员'), key: 'members', width: 220, render: (row) => tagList(row.members) },
    {
      title: t('类型'),
      key: 'isSystem',
      width: 100,
      render: (row) => {
        const view = groupTypeTag(row.isSystem)
        return h(NTag, { size: 'small', type: view.tag }, { default: () => view.label })
      }
    },
    {
      title: t('主组归属'),
      key: 'primaryOf',
      width: 180,
      render: (row) => tagList(row.primaryOf)
    },
    {
      title: t('操作'),
      key: 'actions',
      width: 240,
      fixed: 'right',
      render: (row) => {
        if (!canManage.value || row.isSystem) return h('span', {}, '—')
        return h('div', { class: 'sec-row-actions' }, [
          h(
            NButton,
            { size: 'small', onClick: () => openAdd(row) },
            { default: () => t('添加成员') }
          ),
          h(
            NButton,
            { size: 'small', onClick: () => openRemove(row) },
            { default: () => t('移除成员') }
          ),
          h(
            NTooltip,
            { trigger: 'hover', disabled: !deleteDisabled(row) },
            {
              trigger: () =>
                h(
                  NButton,
                  {
                    size: 'small',
                    type: 'error',
                    disabled: deleteDisabled(row) || action.submitting.value,
                    onClick: () => onDeleteGroup(row)
                  },
                  { default: () => t('删除') }
                ),
              default: () => deleteDisabledReason(row)
            }
          )
        ])
      }
    }
  ]
  return cols
})

const emptyText = computed(() =>
  (store.groupKeyword ?? '') !== '' ? t('没有找到匹配的用户组。') : t('还没有用户组。')
)

function groupRowKey(row: SecurityGroupItem): string {
  return row.name
}

/* ---------------- 新建用户组 ---------------- */

const createShow = ref(false)
const createName = ref('')
const createErrors = reactive<Record<string, string>>({})

function openCreate(): void {
  createName.value = ''
  for (const k of Object.keys(createErrors)) delete createErrors[k]
  createShow.value = true
}

function onSubmitCreate(): void {
  for (const k of Object.keys(createErrors)) delete createErrors[k]
  const groupName = createName.value.trim()
  if (groupName === '') {
    createErrors.groupName = t('请输入用户组名称')
    return
  }
  void action.runWrite<GroupCreateResult>({
    title: t('确认新建用户组 {groupName}', { groupName }),
    submit: (confirmDanger) =>
      securityGroupCreate({
        groupName,
        ...(confirmDanger ? { confirmDanger: true } : {})
      }),
    formErrors: createErrors,
    onError: (view) => {
      if (view.code === 'SEC_029') {
        createErrors.groupName = t('该名称已被用户组或用户使用')
        return true
      }
      return false
    },
    onSuccess: async (res) => {
      createShow.value = false
      action.message.success(t('用户组 {groupName} 已创建', { groupName: res.group.name }))
      await reloadAll()
    },
    refresh: reloadAll
  })
}

/* ---------------- 删除用户组 ---------------- */

function onDeleteGroup(row: SecurityGroupItem): void {
  void action.runWrite<GroupDeleteResult>({
    title: t('确认删除用户组 {groupName}', { groupName: row.name }),
    submit: (confirmDanger) =>
      securityGroupDelete({
        groupName: row.name,
        ...(confirmDanger ? { confirmDanger: true } : {})
      }),
    onSuccess: async (res) => {
      action.message.success(t('用户组 {groupName} 已删除', { groupName: res.groupName }))
      await reloadAll()
    },
    refresh: reloadAll
  })
}

/* ---------------- 添加成员 ---------------- */

const addShow = ref(false)
const addGroupName = ref('')
const addUsername = ref('')
const addErrors = reactive<Record<string, string>>({})

const addUserOptions = computed(() =>
  store.userCandidates.filter((u) => u.isRegular).map((u) => ({ label: userOptionLabel(u), value: u.username }))
)

function openAdd(row: SecurityGroupItem): void {
  addGroupName.value = row.name
  addUsername.value = ''
  for (const k of Object.keys(addErrors)) delete addErrors[k]
  addShow.value = true
  void store.loadUserCandidates()
}

function onSubmitAdd(): void {
  for (const k of Object.keys(addErrors)) delete addErrors[k]
  if (addUsername.value === '') {
    addErrors.username = t('请选择要添加的用户')
    return
  }
  const groupName = addGroupName.value
  const username = addUsername.value
  void action.runWrite<GroupMemberResult>({
    title: t('确认添加成员'),
    submit: (confirmDanger) =>
      securityGroupAddMember({
        groupName,
        username,
        ...(confirmDanger ? { confirmDanger: true } : {})
      }),
    formErrors: addErrors,
    onError: (view) => {
      if (view.code === 'SEC_024') {
        addErrors.username = view.message
        return true
      }
      return false
    },
    onSuccess: async (res) => {
      addShow.value = false
      if (!res.changed) {
        action.message.info(t('该用户已在此用户组中'))
      } else {
        action.message.success(t('已将 {username} 加入 {groupName}', { username, groupName }))
      }
      await reloadAll()
    },
    refresh: reloadAll
  })
}

/* ---------------- 移除成员 ---------------- */

const removeShow = ref(false)
const removeGroup = ref<SecurityGroupItem | null>(null)
const removeUsername = ref('')
const removeErrors = reactive<Record<string, string>>({})

const removableMembers = computed<string[]>(() => {
  const g = removeGroup.value
  if (g === null) return []
  const primary = new Set(g.primaryOf)
  return g.members.filter((m) => !primary.has(m))
})

const removeOptions = computed(() =>
  removableMembers.value.map((m) => ({ label: m, value: m }))
)

function openRemove(row: SecurityGroupItem): void {
  removeGroup.value = row
  removeUsername.value = ''
  for (const k of Object.keys(removeErrors)) delete removeErrors[k]
  removeShow.value = true
}

function onSubmitRemove(): void {
  const g = removeGroup.value
  if (g === null) return
  for (const k of Object.keys(removeErrors)) delete removeErrors[k]
  if (removeUsername.value === '') {
    removeErrors.username = t('请选择要移除的成员')
    return
  }
  const groupName = g.name
  const username = removeUsername.value
  void action.runWrite<GroupMemberResult>({
    title: t('确认移除成员'),
    submit: (confirmDanger) =>
      securityGroupRemoveMember({
        groupName,
        username,
        ...(confirmDanger ? { confirmDanger: true } : {})
      }),
    formErrors: removeErrors,
    onSuccess: async (res) => {
      removeShow.value = false
      if (!res.changed) {
        action.message.info(t('该用户不在此用户组中'))
      } else {
        action.message.success(t('已将 {username} 从 {groupName} 移除', { username, groupName }))
      }
      await reloadAll()
    },
    refresh: reloadAll
  })
}

onMounted(() => {
  if (store.groups === null && !store.groupsLoading) load(store.groupKeyword ?? '')
})

onUnmounted(() => {
  clearDebounce()
})
</script>

<template>
  <n-card :title="t('用户组')" size="small">
    <template #header-extra>
      <n-space align="center" :wrap="true">
        <n-button size="small" :loading="store.groupsLoading" @click="refresh">
          {{ t('刷新') }}
        </n-button>
        <n-button v-if="canManage" type="primary" size="small" @click="openCreate">
          {{ t('新建用户组') }}
        </n-button>
      </n-space>
    </template>

    <div class="sec-toolbar sec-block-gap">
      <n-input
        v-model:value="keywordInput"
        clearable
        style="width: 240px"
        :maxlength="64"
        :placeholder="t('按组名或成员名搜索')"
        @update:value="onKeywordInput"
        @keyup.enter="onSearchImmediate"
      />
      <span v-if="store.groups !== null" class="sec-muted">
        {{ t('共 {n} 个用户组 · 生成时间：{time}', { n: store.groups.total, time: formatDateTime(store.groups.generatedAt) }) }}
      </span>
    </div>

    <n-result
      v-if="store.groupsError !== null"
      status="error"
      :title="t('用户组加载失败')"
      :description="store.groupsError.message"
    >
      <template #footer>
        <n-button @click="refresh">{{ t('重试') }}</n-button>
      </template>
    </n-result>

    <n-spin v-else :show="store.groupsLoading">
      <template v-if="store.groups !== null">
        <n-data-table
          v-if="store.groups.items.length > 0"
          size="small"
          :columns="columns"
          :data="store.groups.items"
          :scroll-x="1020"
          :row-key="groupRowKey"
        />
        <n-empty v-else :description="emptyText" />
      </template>
    </n-spin>

    <!-- 新建用户组弹窗 -->
    <n-modal v-model:show="createShow" preset="card" :title="t('新建用户组')" style="width: 480px" :mask-closable="false">
      <n-form label-placement="top" :show-feedback="true">
        <n-form-item
          :label="t('用户组名称')"
          path="groupName"
          :feedback="createErrors.groupName ?? undefined"
          :validation-status="createErrors.groupName ? 'error' : undefined"
        >
          <n-input v-model:value="createName" :placeholder="t('例如 devops')" />
          <div class="sec-hint">
            {{ t('小写字母或下划线开头，可含数字、下划线和短横线，最长 32 位。') }}
          </div>
        </n-form-item>
      </n-form>
      <template #footer>
        <div class="sec-modal-footer">
          <n-button :disabled="action.submitting.value" @click="createShow = false">{{ t('取消') }}</n-button>
          <n-button type="primary" :loading="action.submitting.value" @click="onSubmitCreate">
            {{ t('确认创建') }}
          </n-button>
        </div>
      </template>
    </n-modal>

    <!-- 添加成员弹窗 -->
    <n-modal v-model:show="addShow" preset="card" :title="t('向 {groupName} 添加成员', { groupName: addGroupName })" style="width: 480px" :mask-closable="false">
      <n-form label-placement="top" :show-feedback="true">
        <n-form-item
          :label="t('用户', undefined, 'field')"
          path="username"
          :feedback="addErrors.username ?? undefined"
          :validation-status="addErrors.username ? 'error' : undefined"
        >
          <n-select
            v-model:value="addUsername"
            filterable
            :options="addUserOptions"
            :placeholder="t('选择普通登录用户')"
          />
        </n-form-item>
      </n-form>
      <template #footer>
        <div class="sec-modal-footer">
          <n-button :disabled="action.submitting.value" @click="addShow = false">{{ t('取消') }}</n-button>
          <n-button type="primary" :loading="action.submitting.value" @click="onSubmitAdd">
            {{ t('确认添加') }}
          </n-button>
        </div>
      </template>
    </n-modal>

    <!-- 移除成员弹窗 -->
    <n-modal v-model:show="removeShow" preset="card" :title="t('从 {groupName} 移除成员', { groupName: removeGroup?.name ?? '' })" style="width: 480px" :mask-closable="false">
      <n-empty v-if="removeGroup !== null && removableMembers.length === 0" :description="t('该组没有可移除的成员。')" />
      <template v-else>
        <n-alert type="info" :show-icon="true" class="sec-block-gap">
          {{ t('以该组为主组的用户不能在这里移除。') }}
        </n-alert>
        <n-form label-placement="top" :show-feedback="true">
          <n-form-item
            :label="t('成员')"
            path="username"
            :feedback="removeErrors.username ?? undefined"
            :validation-status="removeErrors.username ? 'error' : undefined"
          >
            <n-select
              v-model:value="removeUsername"
              filterable
              :options="removeOptions"
              :placeholder="t('选择要移除的成员')"
            />
          </n-form-item>
        </n-form>
      </template>
      <template #footer>
        <div class="sec-modal-footer">
          <n-button :disabled="action.submitting.value" @click="removeShow = false">{{ t('取消') }}</n-button>
          <n-button
            type="primary"
            :loading="action.submitting.value"
            :disabled="removableMembers.length === 0"
            @click="onSubmitRemove"
          >
            {{ t('确认移除') }}
          </n-button>
        </div>
      </template>
    </n-modal>

    <DangerConfirmModal
      :state="action.confirmState"
      @confirm="action.confirmExecute"
      @cancel="action.cancelConfirm"
      @after-leave="action.resetConfirmState"
    />
  </n-card>
</template>

<style scoped>
.sec-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}
.sec-block-gap {
  margin-bottom: 10px;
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
.sec-hint {
  width: 100%;
  margin-top: 4px;
  color: var(--dg-text-3);
  font-size: 12px;
  line-height: 1.5;
}
.sec-modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
