<script setup lang="ts">
/**
 * 升级强确认弹窗（admin only；PageSpec app-mgmt v1.6 4.7 / api v1.8 D-26）。
 * 写明「将拉取 {templateImage} 并重建容器；数据与数据库不受影响；会有短暂中断；
 * 不会自动备份」；提供「先去备份」（打开备份弹窗，备份成功后可再回来升级）与
 * 「确认升级」（async 任务）。成功后 emit upgraded(taskId) 由父级打开任务记录抽屉定位。
 */
import { computed, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { deployAppUpgrade } from '@/api/deploy'
import { ApiError } from '@/api/http'
import type { DeployedAppItem } from '@/types/deploy'
import { t } from '@/i18n'
import { deployWriteError } from '../check'

const props = defineProps<{ app: DeployedAppItem | null }>()
const show = defineModel<boolean>('show', { default: false })
const emit = defineEmits<{
  upgraded: [taskId: number]
  backup: []
  'view-task': [taskId: number]
}>()
const message = useMessage()

const submitting = ref(false)
const errorText = ref('')

const imageLabel = computed(() => {
  const app = props.app
  if (app === null) return ''
  return app.templateImage !== '' ? app.templateImage : app.image !== '' ? app.image : t('模板镜像')
})

watch(show, (open) => {
  if (open) {
    submitting.value = false
    errorText.value = ''
  }
})

function cancel(): void {
  if (submitting.value) return
  show.value = false
}

function goBackup(): void {
  if (submitting.value) return
  show.value = false
  emit('backup')
}

async function confirmUpgrade(): Promise<void> {
  const target = props.app
  if (target === null || submitting.value) return
  submitting.value = true
  errorText.value = ''
  try {
    const data = await deployAppUpgrade(target.project)
    message.success(t('升级任务已创建'))
    show.value = false
    emit('upgraded', data.taskId)
  } catch (e) {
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
    :title="t('升级应用')"
    style="width: 560px"
    :mask-closable="false"
    :closable="!submitting"
    :close-on-esc="!submitting"
  >
    <div v-if="app" class="up-body">
      <n-alert type="warning" :bordered="false" :closable="false">
        {{ t('将拉取 {templateImage} 并重建容器；数据与数据库不受影响；会有短暂中断；不会自动备份。', { templateImage: imageLabel }) }}
      </n-alert>
      <div class="meta-row">
        <span class="meta-label">{{ t('项目') }}</span>
        <span class="mono">{{ app.project }}</span>
      </div>
      <div v-if="app.image !== ''" class="meta-row">
        <span class="meta-label">{{ t('当前镜像') }}</span>
        <span class="mono">{{ app.image }}</span>
      </div>
      <p class="hint">{{ t('建议先备份再升级；升级完成后会在任务记录中显示进度。') }}</p>
      <n-alert v-if="errorText !== ''" type="error" :bordered="false">
        {{ errorText }}
      </n-alert>
    </div>

    <template #footer>
      <div class="modal-footer">
        <n-button :disabled="submitting" @click="goBackup">{{ t('先去备份') }}</n-button>
        <div class="spacer"></div>
        <n-button :disabled="submitting" @click="cancel">{{ t('取消') }}</n-button>
        <n-button
          type="primary"
          :loading="submitting"
          :disabled="submitting || app === null"
          @click="confirmUpgrade"
        >
          {{ t('确认升级') }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.up-body {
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
.hint {
  margin: 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--dg-text-3);
}
.modal-footer {
  display: flex;
  align-items: center;
  gap: 12px;
}
.spacer {
  flex: 1;
}
</style>
