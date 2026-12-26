<script setup lang="ts">
/**
 * 切换确认弹层（PageSpec migration 4.4.1，宽 620；admin 专属）：
 * 标题「切换为标准版：{displayName}」+ 警示（服务中断 + downtimeHint）+ 计划摘要
 * （plan.steps 顺序：步骤中文名 + title + impact 小字；rollbackPlan 全文；backupRequired 提示）+
 * 不做的事 + 失败自动回滚说明 + 取消 / 确认切换（primary，loading 防重）→ migrationSwitchApply({service})。
 * 成功：关闭、toast「切换任务 #{taskId} 已创建」→ 父级切到任务台账并打开新任务详情；
 * 失败分流：MIG_004 / MIG_010·MIG_011（关闭 → 重拉预检并展示 reasons 与 data.reason）/ MIG_001 / MIG_023。
 */
import { computed, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { migrationSwitchApply } from '@/api/migration'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { useMigrationStore } from '@/stores/migration'
import type { EnvType } from '@/types/enums'
import type { MigrationSwitchPreviewData } from '@/types/migration'
import { migErrorText, migTaskIdOf, switchStepLabel } from '@/types/migration'

const props = defineProps<{
  service: EnvType
  displayName: string
  preview: MigrationSwitchPreviewData
}>()

const emit = defineEmits<{
  created: [taskId: number]
  viewTask: [taskId: number]
  /** MIG_010/MIG_011：关闭弹层后重拉预检并在预检区展示 */
  previewChanged: []
  refresh: []
  reload: []
}>()

const show = defineModel<boolean>('show', { default: false })

const store = useMigrationStore()
const message = useMessage()

const saving = ref(false)
const errorText = ref<string | null>(null)
const inFlightTaskId = ref<number | null>(null)

const plan = computed(() => props.preview.plan)

watch(show, (v) => {
  if (v) {
    errorText.value = null
    inFlightTaskId.value = null
  }
})

async function onConfirm(): Promise<void> {
  if (saving.value) return
  saving.value = true
  errorText.value = null
  inFlightTaskId.value = null
  try {
    const res = await migrationSwitchApply({ service: props.service })
    message.success(t('切换任务 #{taskId} 已创建', { taskId: res.taskId }))
    show.value = false
    emit('created', res.taskId)
  } catch (e) {
    if (!(e instanceof ApiError)) {
      errorText.value = t('操作没有完成，请检查网络后重试')
      return
    }
    if (e.is('MIG_004')) {
      inFlightTaskId.value = migTaskIdOf(e.data)
      emit('refresh')
      return
    }
    if (e.is('MIG_010') || e.is('MIG_011')) {
      show.value = false
      emit('previewChanged')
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
    :title="t('切换为标准版：{name}', { name: displayName })"
    style="width: 620px"
    :mask-closable="false"
  >
    <div class="mig-modal-body">
      <n-alert type="warning">
        {{ t('将把 {name} 从宝塔版切换到系统标准版 {target}。切换期间服务会中断（{hint}）。', {
          name: displayName,
          target: preview.targetVersion ?? '—',
          hint: plan?.downtimeHint ?? '以实际安装耗时为定'
        }) }}
      </n-alert>

      <div v-if="plan !== null" class="mig-section">
        <div class="mig-section-title">{{ t('切换计划') }}</div>
        <div v-for="(step, index) in plan.steps" :key="step.step" class="mig-step-row">
          <div class="mig-step-line">
            <span class="mig-step-index">{{ index + 1 }}.</span>
            <span class="mig-step-title">{{ switchStepLabel(step.step) }} · {{ step.title }}</span>
          </div>
          <div v-if="step.impact !== ''" class="mig-hint">{{ t('影响：{impact}', { impact: step.impact }) }}</div>
        </div>
        <div class="mig-rollback-plan">{{ plan.rollbackPlan }}</div>
        <div v-if="plan.backupRequired" class="mig-hint">
          {{ t('执行前会先备份配置与数据（备份失败会中止，不做任何改动）。') }}
        </div>
      </div>

      <n-alert type="info">
        {{ t('不会卸载宝塔，不删除业务数据，不触发环境管理里的「安装后配置就绪」引导，也不批量切换其他服务。') }}
      </n-alert>
      <n-alert type="info">
        {{ t('任一步失败会自动回滚到宝塔版；如果自动回滚也失败，任务会标出失败阶段并提示人工介入。') }}
      </n-alert>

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
        <n-button type="primary" :loading="saving" @click="onConfirm">{{ t('确认切换') }}</n-button>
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
.mig-step-row {
  font-size: 13px;
  padding: 3px 0;
}
.mig-step-index {
  opacity: 0.7;
  margin-right: 4px;
}
.mig-step-title {
  font-weight: 500;
}
.mig-rollback-plan {
  margin-top: 6px;
  font-size: 12px;
  opacity: 0.85;
}
.mig-hint {
  font-size: 12px;
  opacity: 0.75;
}
.mig-modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
