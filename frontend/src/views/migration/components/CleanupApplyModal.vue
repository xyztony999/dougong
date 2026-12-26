<script setup lang="ts">
/**
 * 清理强确认弹层（PageSpec migration 4.5.1，宽 580；admin 专属）：
 * 警示 NAlert warning + 选中项清单（滚动区最高 220px：name + 类型 NTag + 路径或服务 + 大小）+
 * 强确认输入（提示行「请输入确认短语「{confirmPhrase}」以确认清理」；NInput 不预填、不自动填充；
 * 输入严格等于 confirmPhrase 前「确认清理」保持 disabled；服务端仍以 MIG_017 兜底校验）+
 * 取消 / 确认清理（error 色，loading 防重）→ migrationCleanupApply({itemIds, confirmText})。
 * confirmPhrase 来自 migrationCleanupPreview 响应（服务端权威下发，页面不硬编码）。
 * 成功：关闭、toast「清理任务 #{taskId} 已创建」→ 父级清空勾选并切到任务台账打开新任务详情；
 * 失败分流：MIG_016（关闭+重拉预览展示阻断 findings）/ MIG_017（弹层内提示+聚焦输入框，不暴露正确短语）/
 * MIG_018（关闭+重拉预览+标红失效项）/ MIG_025（关闭+重拉预览）/ MIG_004 / MIG_001 / MIG_023。
 */
import { computed, nextTick, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import type { InputInst } from 'naive-ui'
import { migrationCleanupApply } from '@/api/migration'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { useMigrationStore } from '@/stores/migration'
import { MIGRATION_CLEANUP_KIND, dictItem } from '@/types/enums'
import type { MigrationCleanupItem, MigrationInvalidItem } from '@/types/migration'
import { cleanupPathText, migErrorText, migItemsOf, migTaskIdOf } from '@/types/migration'
import { formatBytes } from '@/utils/format'

const props = defineProps<{
  selectedItems: MigrationCleanupItem[]
  confirmPhrase: string
}>()

const emit = defineEmits<{
  created: [taskId: number]
  invalid: [items: MigrationInvalidItem[]]
  blocked: []
  reload: []
  refresh: []
  viewTask: [taskId: number]
}>()

const show = defineModel<boolean>('show', { default: false })

const store = useMigrationStore()
const message = useMessage()

const saving = ref(false)
const confirmText = ref('')
const errorText = ref<string | null>(null)
const inFlightTaskId = ref<number | null>(null)
const inputRef = ref<InputInst | null>(null)

const canSubmit = computed(
  () =>
    !saving.value &&
    props.selectedItems.length > 0 &&
    confirmText.value === props.confirmPhrase
)

watch(show, (v) => {
  if (v) {
    confirmText.value = ''
    errorText.value = null
    inFlightTaskId.value = null
  }
})

function focusInput(): void {
  void nextTick(() => {
    inputRef.value?.focus()
  })
}

async function onConfirm(): Promise<void> {
  if (!canSubmit.value) return
  saving.value = true
  errorText.value = null
  inFlightTaskId.value = null
  try {
    const res = await migrationCleanupApply({
      itemIds: props.selectedItems.map((it) => it.itemId),
      confirmText: confirmText.value
    })
    message.success(t('清理任务 #{taskId} 已创建', { taskId: res.taskId }))
    show.value = false
    emit('created', res.taskId)
  } catch (e) {
    if (!(e instanceof ApiError)) {
      errorText.value = t('操作没有完成，请检查网络后重试')
      return
    }
    if (e.is('MIG_016')) {
      show.value = false
      emit('blocked')
      return
    }
    if (e.is('MIG_017')) {
      errorText.value = t('确认短语不一致，请重新输入')
      focusInput()
      return
    }
    if (e.is('MIG_018')) {
      const items = migItemsOf(e.data)
      message.warning(t('有 {k} 项已变化，已刷新预览', { k: items.length }))
      show.value = false
      emit('invalid', items)
      return
    }
    if (e.is('MIG_025')) {
      show.value = false
      emit('reload')
      return
    }
    if (e.is('MIG_004')) {
      inFlightTaskId.value = migTaskIdOf(e.data)
      emit('refresh')
      return
    }
    if (e.is('MIG_001')) {
      errorText.value = migErrorText(e.code, e.data) ?? e.message
      return
    }
    if (e.is('MIG_023')) {
      store.noteError(e)
      show.value = false
      emit('reload')
      return
    }
    errorText.value = e.message
  } finally {
    saving.value = false
  }
}

function viewInFlight(): void {
  const id = inFlightTaskId.value
  if (id === null) return
  show.value = false
  emit('viewTask', id)
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="t('清理宝塔残留')"
    style="width: 580px"
    :mask-closable="false"
  >
    <div class="mig-modal-body">
      <n-alert type="warning">
        {{ t('将停用宝塔面板服务并移除开机自启，然后把下面这些残留移动到隔离目录，不会删除。清理后可以在「清理记录」里恢复。') }}
      </n-alert>

      <div class="mig-item-list">
        <div v-for="item in selectedItems" :key="item.itemId" class="mig-item-row">
          <div class="mig-item-line">
            <span class="mig-item-name">{{ item.name }}</span>
            <n-tag
              :type="dictItem(MIGRATION_CLEANUP_KIND, item.kind).tag"
              size="small"
              :bordered="false"
            >
              {{ dictItem(MIGRATION_CLEANUP_KIND, item.kind).label }}
            </n-tag>
            <span class="mig-item-path">{{ cleanupPathText(item) }}</span>
            <span class="mig-item-size">{{ formatBytes(item.sizeBytes) }}</span>
          </div>
        </div>
      </div>

      <div class="mig-confirm">
        <div class="mig-confirm-hint">
          {{ t('请输入确认短语「{phrase}」以确认清理', { phrase: confirmPhrase }) }}
        </div>
        <n-input
          ref="inputRef"
          v-model:value="confirmText"
          :placeholder="t('在此输入确认短语')"
          :disabled="saving"
          @keyup.enter="onConfirm"
        />
      </div>

      <n-alert v-if="inFlightTaskId !== null" type="warning">
        {{ t('已有任务在进行中（任务 #{id}）', { id: inFlightTaskId }) }}
        <n-button text type="primary" size="small" style="margin-left: 8px" @click="viewInFlight">
          {{ t('查看任务') }}
        </n-button>
      </n-alert>

      <n-alert v-if="errorText !== null" type="error">{{ errorText }}</n-alert>
    </div>

    <template #footer>
      <div class="mig-modal-footer">
        <n-button :disabled="saving" @click="show = false">{{ t('取消') }}</n-button>
        <n-button type="error" :loading="saving" :disabled="!canSubmit" @click="onConfirm">
          {{ t('确认清理') }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.mig-modal-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.mig-item-list {
  max-height: 220px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.mig-item-row {
  padding: 6px 8px;
  border: 1px solid var(--dg-line);
  border-radius: 4px;
}
.mig-item-line {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  font-size: 13px;
}
.mig-item-name {
  font-weight: 600;
}
.mig-item-path {
  font-family: var(--dg-font-mono);
  font-size: 12px;
  opacity: 0.8;
  word-break: break-all;
}
.mig-item-size {
  font-size: 12px;
  opacity: 0.75;
}
.mig-confirm-hint {
  font-size: 13px;
  margin-bottom: 6px;
}
.mig-modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
