<script setup lang="ts">
/**
 * 切换回滚确认弹层（PageSpec migration 4.4.2，宽 580；admin 专属）：
 * 触发 = 标准版切换页签「回滚到宝塔版…」或任务详情（action==='switch_standard' 且
 * rollbackable===true）「回滚到宝塔版…」；请求参数 service 取候选行 service 或任务 targetService。
 * 请求体 {service: EnvType, uninstallStandardPackage?: boolean}（缺省 false，与 api §3.5 / §4.3.4 一致）：
 * NCheckbox「同时卸载标准版软件包」默认不勾 → 不传字段（false）。
 * 成功：关闭、toast「切换回滚任务 #{taskId} 已创建」、打开新任务详情；重拉任务列表与标准版切换数据。
 * 失败分流：MIG_013（关闭并重拉候选与任务）/ MIG_014（弹层内展示，不创建任务）/ MIG_006 / MIG_004 / MIG_001 / MIG_023。
 */
import { ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { migrationSwitchRollback } from '@/api/migration'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { useMigrationStore } from '@/stores/migration'
import type { EnvType } from '@/types/enums'
import { migErrorText, migReasonOf, migTaskIdOf } from '@/types/migration'

const props = defineProps<{
  service: EnvType
  displayName: string
}>()

const emit = defineEmits<{
  created: [taskId: number]
  viewTask: [taskId: number]
  /** MIG_006/MIG_013/MIG_014 后重拉候选与任务列表 / 刷新当前任务详情 */
  refresh: []
  /** MIG_023 页级呈现（store 已记录） */
  reload: []
}>()

const show = defineModel<boolean>('show', { default: false })

const store = useMigrationStore()
const message = useMessage()

const saving = ref(false)
const uninstallStandardPackage = ref(false)
const errorText = ref<string | null>(null)
const inFlightTaskId = ref<number | null>(null)

watch(show, (v) => {
  if (v) {
    uninstallStandardPackage.value = false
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
    const res = await migrationSwitchRollback({
      service: props.service,
      ...(uninstallStandardPackage.value ? { uninstallStandardPackage: true } : {})
    })
    message.success(t('切换回滚任务 #{taskId} 已创建', { taskId: res.taskId }))
    show.value = false
    emit('created', res.taskId)
  } catch (e) {
    if (!(e instanceof ApiError)) {
      errorText.value = t('操作没有完成，请检查网络后重试')
      return
    }
    if (e.is('MIG_013')) {
      message.error(t('该服务当前不是标准版登记状态，可能已经回滚过'))
      show.value = false
      emit('refresh')
      return
    }
    if (e.is('MIG_014') || e.is('MIG_006')) {
      const reason = migReasonOf(e.data)
      errorText.value = reason !== null ? `${e.message}：${reason}` : e.message
      emit('refresh')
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
    :title="t('回滚到宝塔版：{name}', { name: displayName })"
    style="width: 580px"
    :mask-closable="false"
  >
    <div class="mig-modal-body">
      <n-alert type="warning">
        {{ t('将停止标准版服务，恢复宝塔版服务与登记（原来的程序、配置根、启动方式和开机自启），再校验已纳管的站点、数据库实例、Node 项目和计划任务是否可用。若数据格式或目录已经回不去，会拒绝自动回滚并给出人工指引。') }}
      </n-alert>

      <div class="mig-section">
        <n-checkbox v-model:checked="uninstallStandardPackage">
          {{ t('同时卸载标准版软件包') }}
        </n-checkbox>
        <div class="mig-hint">
          {{ t('不勾选时只停用并解除标准版登记，保留软件包和配置；业务数据不会删除。') }}
        </div>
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
        <n-button type="warning" :loading="saving" @click="onConfirm">{{ t('确认回滚') }}</n-button>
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
.mig-section {
  font-size: 13px;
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
