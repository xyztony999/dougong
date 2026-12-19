<script setup lang="ts">
/**
 * 移除确认弹窗（admin only）：展示 project / directory / dbName / domain；
 * 「同时删除数据」默认不勾，勾选时显示破坏性说明（递归删除安装目录、
 * 删除应用创建的数据库与用户、删除自动创建的站点，不可恢复）。
 * 确认按钮 error 类型，提交中 loading 防重复；成功后 message.success 并
 * emit removed 由父级重拉列表；失败 message.error（ApiError message + data.reason）。
 */
import { ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { deployAppRemove } from '@/api/deploy'
import { t } from '@/i18n'
import type { DeployedAppItem } from '@/types/deploy'
import { deployErrorText } from '../check'

const props = defineProps<{ app: DeployedAppItem | null }>()
const show = defineModel<boolean>('show', { default: false })
const emit = defineEmits<{ removed: [] }>()
const message = useMessage()

const deleteData = ref(false)
const submitting = ref(false)

watch(show, (open) => {
  if (open) {
    deleteData.value = false
    submitting.value = false
  }
})

async function confirmRemove(): Promise<void> {
  const target = props.app
  if (target === null || submitting.value) return
  submitting.value = true
  try {
    await deployAppRemove({ project: target.project, deleteData: deleteData.value })
    message.success(t('已移除'))
    show.value = false
    emit('removed')
  } catch (e) {
    message.error(deployErrorText(e))
  } finally {
    submitting.value = false
  }
}

function cancel(): void {
  if (submitting.value) return
  show.value = false
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="t('移除应用')"
    style="width: 540px"
    :mask-closable="false"
    :closable="!submitting"
    :close-on-esc="!submitting"
  >
    <div v-if="app" class="remove-body">
      <div class="info-row">
        <span class="info-label">{{ t('项目') }}</span>
        <span class="mono">{{ app.project }}</span>
      </div>
      <div class="info-row">
        <span class="info-label">{{ t('安装目录') }}</span>
        <span class="mono">{{ app.directory }}</span>
      </div>
      <div v-if="app.dbName !== ''" class="info-row">
        <span class="info-label">{{ t('库名') }}</span>
        <span class="mono">{{ app.dbName }}</span>
      </div>
      <div v-if="app.domain !== ''" class="info-row">
        <span class="info-label">{{ t('域名') }}</span>
        <span class="mono">{{ app.domain }}</span>
      </div>

      <p class="hint">
        {{ t('移除会停止并删除容器，并清理自动创建的站点；默认保留安装目录与数据库。') }}
      </p>

      <div class="delete-data">
        <n-checkbox v-model:checked="deleteData" :disabled="submitting">
          {{ t('同时删除数据') }}
        </n-checkbox>
      </div>

      <n-alert v-if="deleteData" type="error" :bordered="false">
        {{ t('将递归删除安装目录、删除应用创建的数据库与用户，并删除自动创建的站点，不可恢复。') }}
      </n-alert>
    </div>

    <template #footer>
      <div class="modal-footer">
        <n-button :disabled="submitting" @click="cancel">{{ t('取消') }}</n-button>
        <n-button
          type="error"
          :loading="submitting"
          :disabled="submitting || app === null"
          @click="confirmRemove"
        >
          {{ t('确认移除') }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.remove-body {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.info-row {
  display: flex;
  align-items: baseline;
  gap: 10px;
}
.info-label {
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
  margin: 2px 0 0;
  font-size: 12px;
  line-height: 1.55;
  color: var(--dg-text-3);
}
.delete-data {
  display: flex;
  align-items: center;
}
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
