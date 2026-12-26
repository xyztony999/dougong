<script setup lang="ts">
/**
 * 用户组与 sudo 页签（PageSpec admin 4.5 / readonly 4.5；api §4.4 D-13）：
 * 用户组面板（GroupPanel）+ sudo 授权面板（/etc/sudoers.d 文件清单与授权摘要）。
 * 进入页签调用 securityGroupList(groupKeyword) 与 securitySudoList()；候选用户/组在打开弹窗时加载。
 * sudo 面板：dirAvailable=false → 降级提示并隐藏表格与「新建授权」；外部维护文件仅只读展示；
 * admin 仅可编辑/删除 managed=true 的面板管理文件（两步强确认）；readonly 负空间：无新建/编辑/删除按钮，操作列为「—」。
 */
import { computed, h, onMounted, ref } from 'vue'
import { NButton, NTag, NTooltip } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { securitySudoDelete } from '@/api/security'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { useSecurityStore } from '@/stores/security'
import type { SudoDeleteResult, SudoFileItem, SudoGrant } from '@/types/security'
import { formatDateTime } from '@/utils/format'
import { textOrDash } from '../securityMeta'
import { useSecurityAction } from '../useSecurityAction'
import DangerConfirmModal from '../components/DangerConfirmModal.vue'
import GroupPanel from '../components/GroupPanel.vue'
import SudoGrantForm from '../components/SudoGrantForm.vue'

const store = useSecurityStore()
const authStore = useAuthStore()
const canManage = computed(() => authStore.can('security.manage'))
const action = useSecurityAction()

const unsupported = computed(
  () =>
    store.platformUnsupported ||
    store.sudoError?.code === 'SEC_002' ||
    store.groupsError?.code === 'SEC_002'
)

function refreshSudo(): void {
  void store.loadSudoList()
}

/* ---------------- 授权摘要渲染 ---------------- */

function grantLine(grant: SudoGrant): ReturnType<typeof h> {
  const principal = grant.principalType === 'group' ? `%${grant.principal}` : grant.principal
  const commandText = grant.commandsAll ? 'ALL' : grant.commands.join(', ')
  const nodes: ReturnType<typeof h>[] = [
    h('span', { class: 'sec-mono' }, principal),
    h('span', { class: 'sec-muted' }, ' → '),
    h('span', { class: 'sec-mono' }, commandText === '' ? '—' : commandText)
  ]
  if (grant.nopasswd) {
    nodes.splice(1, 0, h(NTag, { size: 'small', type: 'warning' }, { default: () => 'NOPASSWD' }))
  }
  return h('div', { class: 'sec-grant-line' }, nodes)
}

function grantsCell(row: SudoFileItem): ReturnType<typeof h> {
  if (row.grants === null) {
    const tag = h(
      NTag,
      { size: 'small', type: 'warning' },
      { default: () => t('无法解析') }
    )
    return h(
      NTooltip,
      { trigger: 'hover' },
      { trigger: () => tag, default: () => row.parseError ?? t('无法解析该文件') }
    )
  }
  if (row.grants.length === 0) {
    return h('div', { class: 'sec-grant-line' }, [
      h('span', { class: 'sec-muted' }, t('无授权行')),
      ...(row.parseError !== null
        ? [h('span', { class: 'sec-muted' }, `（${row.parseError}）`)]
        : [])
    ])
  }
  return h(
    'div',
    { class: 'sec-grant-list' },
    row.grants.map((g) => grantLine(g))
  )
}

/* ---------------- 表格 ---------------- */

const columns = computed<DataTableColumns<SudoFileItem>>(() => [
  {
    title: t('文件名'),
    key: 'fileName',
    width: 200,
    render: (row) => h('span', { class: 'sec-mono' }, row.fileName)
  },
  {
    title: t('来源'),
    key: 'managed',
    width: 120,
    render: (row) => {
      const tag = h(
        NTag,
        { size: 'small', type: row.managed ? 'info' : 'default' },
        { default: () => (row.managed ? t('面板管理') : t('外部（只读）')) }
      )
      if (row.managed) return tag
      return h(
        NTooltip,
        { trigger: 'hover' },
        {
          trigger: () => tag,
          default: () => t('外部维护的 sudoers 文件只能查看，面板不会修改。')
        }
      )
    }
  },
  {
    title: t('文件权限'),
    key: 'mode',
    width: 90,
    render: (row) => h('span', { class: 'sec-mono' }, textOrDash(row.mode))
  },
  {
    title: t('属主'),
    key: 'owner',
    width: 110,
    render: (row) => h('span', { class: 'sec-mono' }, textOrDash(row.owner))
  },
  {
    title: t('授权摘要'),
    key: 'grants',
    width: 340,
    render: (row) => grantsCell(row)
  },
  {
    title: t('操作'),
    key: 'actions',
    width: 140,
    fixed: 'right',
    render: (row) => {
      if (!canManage.value || !row.managed) return h('span', {}, '—')
      return h('div', { class: 'sec-row-actions' }, [
        h(
          NButton,
          { size: 'small', disabled: action.submitting.value, onClick: () => openEdit(row) },
          { default: () => t('编辑') }
        ),
        h(
          NButton,
          {
            size: 'small',
            type: 'error',
            disabled: action.submitting.value,
            onClick: () => onDelete(row)
          },
          { default: () => t('删除') }
        )
      ])
    }
  }
])

function sudoRowKey(row: SudoFileItem): string {
  return row.fileName
}

/* ---------------- 新建 / 编辑授权 ---------------- */

const formShow = ref(false)
const editingFile = ref<SudoFileItem | null>(null)

function openCreate(): void {
  editingFile.value = null
  formShow.value = true
}

function openEdit(row: SudoFileItem): void {
  editingFile.value = row
  formShow.value = true
}

/* ---------------- 删除授权 ---------------- */

function onDelete(row: SudoFileItem): void {
  void action.runWrite<SudoDeleteResult>({
    title: t('确认删除 sudo 授权'),
    submit: (confirmDanger) =>
      securitySudoDelete({
        fileName: row.fileName,
        ...(confirmDanger ? { confirmDanger: true } : {})
      }),
    onSuccess: async () => {
      action.message.success(t('sudo 授权已删除'))
      await store.loadSudoList()
    },
    refresh: () => store.loadSudoList()
  })
}

onMounted(() => {
  if (store.groups === null && !store.groupsLoading) void store.loadGroups(store.groupKeyword)
  if (store.sudoList === null && !store.sudoLoading) void store.loadSudoList()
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
      <!-- 用户组面板 -->
      <GroupPanel />

      <!-- sudo 授权面板 -->
      <n-card :title="t('sudo 授权')" size="small">
        <template #header-extra>
          <n-space align="center" :wrap="true">
            <n-button size="small" :loading="store.sudoLoading" @click="refreshSudo">
              {{ t('刷新') }}
            </n-button>
            <n-button
              v-if="canManage && store.sudoList !== null && store.sudoList.dirAvailable"
              type="primary"
              size="small"
              @click="openCreate"
            >
              {{ t('新建授权') }}
            </n-button>
          </n-space>
        </template>

        <n-result
          v-if="store.sudoError !== null"
          status="error"
          :title="t('sudo 授权列表加载失败')"
          :description="store.sudoError.message"
        >
          <template #footer>
            <n-button @click="refreshSudo">{{ t('重试') }}</n-button>
          </template>
        </n-result>

        <n-spin v-else :show="store.sudoLoading">
          <template v-if="store.sudoList !== null">
            <n-alert v-if="!store.sudoList.dirAvailable" type="warning" :show-icon="true">
              {{ t('系统没有 /etc/sudoers.d 目录，暂时不能管理 sudo 授权。') }}
            </n-alert>
            <template v-else>
              <n-data-table
                v-if="store.sudoList.items.length > 0"
                size="small"
                :columns="columns"
                :data="store.sudoList.items"
                :scroll-x="1040"
                :row-key="sudoRowKey"
              />
              <n-empty v-else :description="t('/etc/sudoers.d 下还没有文件。')" />
              <div class="sec-muted sec-block-top">
                {{ t('生成时间：{time}', { time: formatDateTime(store.sudoList.generatedAt) }) }}
              </div>
            </template>
          </template>
        </n-spin>
      </n-card>
    </template>

    <!-- 新建 / 编辑 sudo 授权弹窗 -->
    <SudoGrantForm v-model:show="formShow" :editing="editingFile" />

    <DangerConfirmModal
      :state="action.confirmState"
      @confirm="action.confirmExecute"
      @cancel="action.cancelConfirm"
      @after-leave="action.resetConfirmState"
    />
  </div>
</template>

<style scoped>
.sec-tab-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.sec-muted {
  color: var(--dg-text-3);
  font-size: 12px;
}
.sec-mono {
  font-family: var(--dg-font-mono);
}
.sec-row-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}
.sec-grant-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.sec-grant-line {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  font-size: 13px;
}
.sec-block-top {
  margin-top: 10px;
}
</style>
