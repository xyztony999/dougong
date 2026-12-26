<script setup lang="ts">
/**
 * 迁移回滚确认弹层（PageSpec migration 4.3.3，宽 560；admin 专属）：
 * 触发 = 任务详情「回滚到迁移前…」或任务表操作列「回滚…」（action==='apply' 且 rollbackable===true）。
 * 说明（将被撤销/还原的内容，宝塔原文件与数据不删）+ 不可逆项说明 + 快照缺失说明 +
 * 取消 / 确认回滚（warning，loading 防重）→ migrationTaskRollback({taskId})。
 * 成功：关闭、toast「回滚任务 #{taskId} 已创建」、打开新任务详情（响应 taskId）；
 * 失败分流：MIG_004 / MIG_005 / MIG_006（可含 rollbackTaskId）/ MIG_026（missingFiles）/ MIG_001 / MIG_023。
 */
import { ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { migrationTaskRollback } from '@/api/migration'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { useMigrationStore } from '@/stores/migration'
import {
  migErrorText,
  migMissingFilesOf,
  migReasonOf,
  migRollbackTaskIdOf,
  migTaskIdOf
} from '@/types/migration'

const props = defineProps<{ taskId: number }>()

const emit = defineEmits<{
  created: [taskId: number]
  viewTask: [taskId: number]
  /** MIG_004/MIG_005/MIG_006 后刷新任务列表/当前任务详情 */
  refresh: []
  /** MIG_023 页级呈现（store 已记录） */
  reload: []
}>()

const show = defineModel<boolean>('show', { default: false })

const store = useMigrationStore()
const message = useMessage()

const saving = ref(false)
const errorText = ref<string | null>(null)
const inFlightTaskId = ref<number | null>(null)
const rollbackTaskId = ref<number | null>(null)
const missingFiles = ref<string[]>([])

watch(show, (v) => {
  if (v) {
    errorText.value = null
    inFlightTaskId.value = null
    rollbackTaskId.value = null
    missingFiles.value = []
  }
})

async function onConfirm(): Promise<void> {
  if (saving.value) return
  saving.value = true
  errorText.value = null
  inFlightTaskId.value = null
  rollbackTaskId.value = null
  missingFiles.value = []
  try {
    const res = await migrationTaskRollback(props.taskId)
    message.success(t('回滚任务 #{taskId} 已创建', { taskId: res.taskId }))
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
    if (e.is('MIG_005')) {
      message.error(t('任务不存在'))
      show.value = false
      emit('refresh')
      return
    }
    if (e.is('MIG_006')) {
      const reason = migReasonOf(e.data)
      errorText.value = reason !== null ? `${e.message}：${reason}` : e.message
      rollbackTaskId.value = migRollbackTaskIdOf(e.data)
      emit('refresh')
      return
    }
    if (e.is('MIG_026')) {
      const reason = migReasonOf(e.data)
      errorText.value = reason !== null ? `${e.message}：${reason}` : e.message
      missingFiles.value = migMissingFilesOf(e.data)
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

function viewRollbackTask(): void {
  const id = rollbackTaskId.value
  if (id === null) return
  show.value = false
  emit('viewTask', id)
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="t('回滚到迁移前')"
    style="width: 560px"
    :mask-closable="false"
  >
    <div class="mig-modal-body">
      <n-alert type="warning">
        {{ t('将撤销这次迁移在斗拱面板里的登记和导入（例如网站接管的 nginx 来源、外部环境登记、实例登记与凭据、导入的计划任务与防火墙规则、Node 项目接管等），并把被改写的宝塔配置文件还原到迁移前备份。宝塔原来的文件和数据不会被删除。') }}
      </n-alert>
      <n-alert type="info">
        {{ t('不能自动撤销的项目（例如已经产生外部影响或已不可逆）会被标为需人工并给出说明，不会强行撤销。回滚结果会逐项显示在新任务里。') }}
      </n-alert>
      <div class="mig-hint">{{ t('如果迁移前快照的文件缺失，回滚会被拒绝，不会虚构还原。') }}</div>

      <n-alert v-if="inFlightTaskId !== null" type="warning">
        {{ t('已有任务在进行中（任务 #{id}）', { id: inFlightTaskId }) }}
        <n-button text type="primary" size="small" style="margin-left: 8px" @click="viewInFlight">
          {{ t('查看任务') }}
        </n-button>
      </n-alert>

      <n-alert v-if="errorText !== null" type="error">
        <div>{{ errorText }}</div>
        <ul v-if="missingFiles.length > 0" class="mig-file-list">
          <li v-for="file in missingFiles" :key="file" class="mig-mono">{{ file }}</li>
        </ul>
        <n-button
          v-if="rollbackTaskId !== null"
          text
          type="primary"
          size="small"
          style="margin-top: 4px"
          @click="viewRollbackTask"
        >
          {{ t('查看已成功的回滚任务 #{id}', { id: rollbackTaskId }) }}
        </n-button>
      </n-alert>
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
.mig-hint {
  font-size: 12px;
  opacity: 0.75;
}
.mig-file-list {
  margin: 6px 0 0;
  padding-left: 18px;
  font-size: 12px;
  word-break: break-all;
}
.mig-mono {
  font-family: var(--dg-font-mono);
}
.mig-modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
