<script setup lang="ts">
/**
 * 删除自定义模板强确认弹窗（admin only；PageSpec app-mgmt v1.6 4.6 / api v1.8 D-23 ⑤）。
 * 写明 slug / 名称；被已部署应用引用（QD_015）→ 弹窗内列出引用项目名
 * 「以下应用正在使用该模板，请先移除后再删除模板」，弹窗不关闭；成功 emit deleted。
 */
import { computed, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { deployTemplateDelete } from '@/api/deploy'
import { ApiError } from '@/api/http'
import type { DeployTemplateItem } from '@/types/deploy'
import { t } from '@/i18n'
import { deployErrorText, deployTemplateInUseApps } from '../check'

const props = defineProps<{ template: DeployTemplateItem | null }>()
const show = defineModel<boolean>('show', { default: false })
const emit = defineEmits<{ deleted: [slug: string] }>()
const message = useMessage()

const submitting = ref(false)
const inUseApps = ref<string[]>([])
const errorText = ref('')

const title = computed(() => t('删除自定义模板'))

watch(show, (open) => {
  if (open) {
    submitting.value = false
    inUseApps.value = []
    errorText.value = ''
  }
})

function cancel(): void {
  if (submitting.value) return
  show.value = false
}

async function confirmDelete(): Promise<void> {
  const tpl = props.template
  if (tpl === null || submitting.value) return
  submitting.value = true
  inUseApps.value = []
  errorText.value = ''
  try {
    await deployTemplateDelete(tpl.id)
    message.success(t('模板已删除'))
    show.value = false
    emit('deleted', tpl.id)
  } catch (e) {
    if (e instanceof ApiError && e.is('QD_015')) {
      inUseApps.value = deployTemplateInUseApps(e.data)
      return
    }
    if (e instanceof ApiError && e.is('QD_001')) {
      message.error(t('模板不存在，请刷新列表'))
      return
    }
    errorText.value = deployErrorText(e)
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="title"
    style="width: 520px"
    :mask-closable="false"
    :closable="!submitting"
    :close-on-esc="!submitting"
  >
    <div v-if="template" class="del-body">
      <n-alert type="warning" :bordered="false">
        {{ t('将删除自定义模板 {name}（标识 {slug}）；已部署的应用不受影响，但之后不能再用它部署新应用。', { name: template.name, slug: template.id }) }}
      </n-alert>
      <n-alert
        v-if="inUseApps.length > 0"
        type="error"
        :title="t('以下应用正在使用该模板，请先移除后再删除模板')"
        :bordered="false"
      >
        <div v-if="inUseApps.length > 0" class="apps">
          <n-tag v-for="app in inUseApps" :key="app" size="small" :bordered="false" class="mono">
            {{ app }}
          </n-tag>
        </div>
      </n-alert>
      <n-alert v-else-if="errorText !== ''" type="error" :bordered="false">
        {{ errorText }}
      </n-alert>
    </div>

    <template #footer>
      <div class="modal-footer">
        <n-button :disabled="submitting" @click="cancel">{{ t('取消') }}</n-button>
        <n-button
          type="error"
          :loading="submitting"
          :disabled="submitting || template === null"
          @click="confirmDelete"
        >
          {{ t('确认删除') }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.del-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.apps {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 6px;
}
.mono {
  font-family: var(--dg-font-mono);
}
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
