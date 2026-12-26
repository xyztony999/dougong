<script setup lang="ts">
/**
 * 开始迁移确认弹层（PageSpec migration 4.2.5，宽 600；admin 专属）：
 * 标题「开始迁移」+ 说明 NAlert info + 类别汇总（按 category 分组计数，只列有选中的类别）+
 * 选中项清单（滚动区最高 240px，每行 name + 类别 NTag + sourcePath；risk 非空时行下
 * 小字「风险：{risk}」NAlert warning 形态）+ 失败说明 NAlert warning + 保留快照选项
 * （仅 snapshots.pruneNeeded===true 时渲染 NCheckbox，默认不勾；不勾不传 pruneOldSnapshots）+
 * 取消 / 确认开始迁移（primary，loading 防重）。
 * 成功：关闭弹层、toast「迁移任务 #{taskId} 已创建」→ 父级清空勾选并切到任务台账打开新任务详情；
 * 失败分流：MIG_003（高亮不合规项并重拉预览）/ MIG_004（弹层内 NAlert warning + 查看任务 + 重拉
 * taskList）/ MIG_001（弹层内展示 message + data.reason）/ MIG_023·MIG_024（关闭弹层按页级呈现）。
 */
import { computed, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { migrationTaskApply } from '@/api/migration'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import type { MigrationInvalidItem, MigrationItem } from '@/types/migration'
import type { MigrationItemCategory } from '@/types/enums'
import { MIGRATION_ITEM_CATEGORY, dictItem } from '@/types/enums'
import { migErrorText, migItemsOf, migTaskIdOf } from '@/types/migration'
import { textOrDash } from '../migrationMeta'

const props = defineProps<{
  selectedItems: MigrationItem[]
  pruneNeeded: boolean
  keep: number
}>()

const emit = defineEmits<{
  created: [taskId: number]
  invalid: [items: MigrationInvalidItem[]]
  inFlight: []
  viewTask: [taskId: number]
  reload: []
}>()

const show = defineModel<boolean>('show', { default: false })

const message = useMessage()
const saving = ref(false)
const pruneOldSnapshots = ref(false)
const formError = ref<string | null>(null)
const inFlightTaskId = ref<number | null>(null)

const categorySummary = computed(() => {
  const counts = new Map<MigrationItemCategory, number>()
  for (const it of props.selectedItems) {
    counts.set(it.category, (counts.get(it.category) ?? 0) + 1)
  }
  const parts: string[] = []
  for (const key of Object.keys(MIGRATION_ITEM_CATEGORY) as MigrationItemCategory[]) {
    const n = counts.get(key) ?? 0
    if (n > 0) {
      parts.push(
        t('{category} {count} 项', {
          category: dictItem(MIGRATION_ITEM_CATEGORY, key).label,
          count: n
        })
      )
    }
  }
  return parts.join(' · ')
})

watch(show, (v) => {
  if (v) {
    pruneOldSnapshots.value = false
    formError.value = null
    inFlightTaskId.value = null
  }
})

async function onConfirm(): Promise<void> {
  if (saving.value) return
  saving.value = true
  formError.value = null
  inFlightTaskId.value = null
  try {
    const res = await migrationTaskApply({
      items: props.selectedItems.map((it) => it.itemId),
      ...(pruneOldSnapshots.value ? { pruneOldSnapshots: true } : {})
    })
    message.success(t('迁移任务 #{taskId} 已创建', { taskId: res.taskId }))
    show.value = false
    emit('created', res.taskId)
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('MIG_003')) {
        const items = migItemsOf(e.data)
        message.warning(t('有 {n} 项已不符合迁移条件，已刷新预览', { n: items.length }))
        show.value = false
        emit('invalid', items)
        return
      }
      if (e.is('MIG_004')) {
        inFlightTaskId.value = migTaskIdOf(e.data)
        emit('inFlight')
        return
      }
      if (e.is('MIG_001')) {
        formError.value = migErrorText(e.code, e.data) ?? e.message
        return
      }
      if (e.is('MIG_023') || e.is('MIG_024')) {
        show.value = false
        emit('reload')
        return
      }
      formError.value = e.message
      return
    }
    formError.value = t('操作没有完成，请检查网络后重试')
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
    :title="t('开始迁移')"
    style="width: 600px"
    :mask-closable="false"
  >
    <div class="mig-modal-body">
      <n-alert type="info">
        {{ t('将按依赖顺序把这 {n} 个对象接管到斗拱面板：先做迁移前备份，再逐个登记或导入。迁移不会卸载宝塔，也不会删除宝塔的文件和数据。', { n: selectedItems.length }) }}
      </n-alert>

      <div class="mig-section">
        <div class="mig-section-title">{{ t('类别汇总') }}</div>
        <div class="mig-category-summary">{{ categorySummary }}</div>
      </div>

      <div class="mig-section">
        <div class="mig-section-title">{{ t('选中的项目（{n}）', { n: selectedItems.length }) }}</div>
        <div class="mig-item-list">
          <div v-for="item in selectedItems" :key="item.itemId" class="mig-item-row">
            <div class="mig-item-line">
              <span class="mig-item-name">{{ item.name }}</span>
              <n-tag
                :type="dictItem(MIGRATION_ITEM_CATEGORY, item.category).tag"
                size="small"
                :bordered="false"
              >
                {{ dictItem(MIGRATION_ITEM_CATEGORY, item.category).label }}
              </n-tag>
              <span class="mig-item-path">{{ textOrDash(item.sourcePath) }}</span>
            </div>
            <n-alert v-if="item.risk !== null && item.risk !== ''" type="warning" :show-icon="false" class="mig-risk">
              {{ t('风险：{risk}', { risk: item.risk }) }}
            </n-alert>
          </div>
        </div>
      </div>

      <n-alert type="warning">
        {{ t('如果中途有项目失败，已经成功的项目不会自动撤销，任务会记为「部分成功」。可以在任务详情里逐项查看结果，再决定是否回滚。') }}
      </n-alert>

      <div v-if="pruneNeeded" class="mig-section">
        <n-checkbox v-model:checked="pruneOldSnapshots">
          {{ t('同时清理最旧的迁移前快照（只保留最近 {keep} 份）', { keep }) }}
        </n-checkbox>
        <div class="mig-hint">
          {{ t('不勾选不会删除任何快照。清理后，更早的任务在回滚时如果需要还原已缺失的文件会被拒绝。') }}
        </div>
      </div>

      <n-alert v-if="inFlightTaskId !== null" type="warning">
        {{ t('已有任务在进行中（任务 #{id}）', { id: inFlightTaskId }) }}
        <n-button text type="primary" size="small" style="margin-left: 8px" @click="viewInFlight">
          {{ t('查看任务') }}
        </n-button>
      </n-alert>

      <n-alert v-if="formError !== null" type="error">{{ formError }}</n-alert>
    </div>

    <template #footer>
      <div class="mig-modal-footer">
        <n-button :disabled="saving" @click="show = false">{{ t('取消') }}</n-button>
        <n-button type="primary" :loading="saving" @click="onConfirm">
          {{ t('确认开始迁移') }}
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
.mig-section-title {
  font-size: 13px;
  font-weight: 600;
  margin-bottom: 4px;
}
.mig-category-summary {
  font-size: 13px;
}
.mig-item-list {
  max-height: 240px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 8px;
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
.mig-risk {
  margin-top: 4px;
  padding: 4px 8px;
  font-size: 12px;
}
.mig-hint {
  font-size: 12px;
  opacity: 0.75;
  margin-top: 4px;
}
.mig-modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
