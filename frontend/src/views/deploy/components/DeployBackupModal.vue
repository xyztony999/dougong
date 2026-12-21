<script setup lang="ts">
/**
 * 备份已部署应用弹窗（admin only；PageSpec app-mgmt v1.6 4.7 / api v1.8 D-27）。
 * 唯一选项「包含数据目录」NCheckbox（默认不勾；hint「不勾选只备份编排文件与数据库转储（如有）」）；
 * 确认「开始备份」→ 异步任务；成功 emit backed(taskId, backupId) 由父级打开备份记录抽屉定位；
 * QD_020 data.reason=backup_root_unwritable → 弹窗内提示备份目录不可写。
 */
import { computed, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { deployAppBackup } from '@/api/deploy'
import { ApiError } from '@/api/http'
import type { DeployedAppItem } from '@/types/deploy'
import { t } from '@/i18n'
import { deployWriteError } from '../check'

const props = defineProps<{ app: DeployedAppItem | null }>()
const show = defineModel<boolean>('show', { default: false })
const emit = defineEmits<{
  backed: [payload: { taskId: number; backupId: number }]
  'view-task': [taskId: number]
}>()
const message = useMessage()

const includeData = ref(false)
const submitting = ref(false)
const errorText = ref('')

const hasDatabase = computed(() => props.app !== null && props.app.dbName !== '')

watch(show, (open) => {
  if (open) {
    includeData.value = false
    submitting.value = false
    errorText.value = ''
  }
})

function cancel(): void {
  if (submitting.value) return
  show.value = false
}

async function submit(): Promise<void> {
  const target = props.app
  if (target === null || submitting.value) return
  submitting.value = true
  errorText.value = ''
  try {
    const data = await deployAppBackup(target.project, includeData.value)
    message.success(t('备份任务已创建'))
    show.value = false
    emit('backed', { taskId: data.taskId, backupId: data.backupId })
  } catch (e) {
    if (e instanceof ApiError && e.is('QD_020')) {
      const reason = (e.data as Record<string, unknown> | null)?.reason
      errorText.value =
        reason === 'backup_root_unwritable'
          ? t('备份目录不可写，请检查面板数据目录权限后重试')
          : t('备份任务创建失败')
      return
    }
    if (e instanceof ApiError && e.is('QD_007')) {
      message.error(t('应用不存在，请刷新列表'))
      show.value = false
      return
    }
    const info = deployWriteError(e)
    if (info.taskId !== null) {
      message.error(info.text)
      show.value = false
      emit('view-task', info.taskId)
      return
    }
    errorText.value = info.text
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="t('备份应用')"
    style="width: 520px"
    :mask-closable="false"
    :closable="!submitting"
    :close-on-esc="!submitting"
  >
    <div v-if="app" class="bk-body">
      <div class="meta-row">
        <span class="meta-label">{{ t('项目') }}</span>
        <span class="mono">{{ app.project }}</span>
      </div>
      <div class="check-row">
        <n-checkbox v-model:checked="includeData" :disabled="submitting">
          {{ t('包含数据目录') }}
        </n-checkbox>
        <p class="hint">{{ t('不勾选只备份编排文件与数据库转储（如有）') }}</p>
      </div>
      <p v-if="hasDatabase" class="hint">
        {{ t('该应用有应用数据库，备份会一并导出数据库转储。') }}
      </p>
      <n-alert v-if="errorText !== ''" type="error" :bordered="false">
        {{ errorText }}
      </n-alert>
    </div>

    <template #footer>
      <div class="modal-footer">
        <n-button :disabled="submitting" @click="cancel">{{ t('取消') }}</n-button>
        <n-button
          type="primary"
          :loading="submitting"
          :disabled="submitting || app === null"
          @click="submit"
        >
          {{ t('开始备份') }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.bk-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.meta-row {
  display: flex;
  align-items: baseline;
  gap: 10px;
}
.meta-label {
  flex: 0 0 72px;
  font-size: 12px;
  color: var(--dg-text-3);
}
.mono {
  flex: 1;
  min-width: 0;
  font-family: var(--dg-font-mono);
  font-size: 12px;
  color: var(--dg-text-1);
  word-break: break-all;
}
.check-row {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.hint {
  margin: 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--dg-text-3);
}
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
