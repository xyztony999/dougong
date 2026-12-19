<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import type { SelectOption } from 'naive-ui'
import { configUpdate, languageGet } from '@/api/panel'
import { useAuthStore } from '@/stores/auth'
import { usePanelStore } from '@/stores/panel'
import { isLang, setLang, t } from '@/i18n'
import { CONFIG_EFFECT_MODE, dictItem } from '@/types/enums'
import type { PanelConfigDetail } from '@/types/panel'

const props = defineProps<{ detail: PanelConfigDetail }>()
const message = useMessage()
const authStore = useAuthStore()
const panelStore = usePanelStore()

/** 语言展示名（api I-P08；v3.7 起取值域 zh-CN / en-US，PANEL_006 为后端兜底） */
function langLabel(value: string): string {
  if (value === 'zh-CN') return t('简体中文')
  if (value === 'en-US') return t('English')
  return value
}

interface LangFormData {
  lang: string | null
}

const langForm = ref<LangFormData>({ lang: null })

watch(
  () => props.detail,
  (d) => {
    langForm.value = { lang: d.lang.value }
  },
  { immediate: true }
)

const langOptions = computed<SelectOption[]>(() =>
  props.detail.lang.supported.map((value) => ({ label: langLabel(value), value }))
)

const effectTag = computed(() => dictItem(CONFIG_EFFECT_MODE, props.detail.lang.effectMode))

const saving = ref(false)

async function onSave(): Promise<void> {
  saving.value = true
  try {
    await configUpdate({ lang: langForm.value.lang ?? props.detail.lang.value })
    message.success(t('已保存'))
    await panelStore.loadConfig()
    // 面板级默认语言改变了：没有账号偏好的账号按新默认生效，这里同步一次当前有效语言
    try {
      const cur = await languageGet()
      if (isLang(cur.default)) authStore.setPanelDefaultLang(cur.default)
      if (isLang(cur.lang)) setLang(cur.lang)
    } catch {
      // 读取失败不影响已保存的配置
    }
  } catch {
    // PANEL_006 已由拦截器统一提示
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <n-card :title="t('面板参数')">
    <template #header-extra>
      <n-tag :type="effectTag.tag" size="small" :bordered="false">{{ effectTag.label }}</n-tag>
    </template>
    <n-form
      :model="langForm"
      label-placement="top"
      :disabled="!authStore.isAdmin"
      style="max-width: 420px"
    >
      <n-form-item :label="t('界面语言')" path="lang">
        <n-select v-model:value="langForm.lang" :options="langOptions" />
      </n-form-item>
    </n-form>
    <div v-if="authStore.isAdmin" class="actions">
      <n-button type="primary" :loading="saving" @click="onSave">{{ t('保存') }}</n-button>
    </div>
  </n-card>
</template>

<style scoped>
.actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
