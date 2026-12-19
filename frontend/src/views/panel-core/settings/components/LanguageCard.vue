<script setup lang="ts">
/**
 * 「界面语言」偏好卡（唯一的语言设置；两角色可改自己的，不写审计）。
 * 数据源 languageGet（GET /panel/language/get）；切换即调 languageUpdate {lang}，
 * 成功后 setLang 立即切换全部界面文案并提示「已保存」；保存失败时提示并保持原界面语言。
 */
import { computed, onMounted, ref } from 'vue'
import { useMessage } from 'naive-ui'
import { languageGet, languageUpdate, type LanguageData } from '@/api/panel'
import { currentLang, isLang, setLang, t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'

const message = useMessage()
const authStore = useAuthStore()
const saving = ref(false)

const langOptions = computed(() => [
  { label: t('简体中文'), value: 'zh-CN' },
  { label: t('English'), value: 'en-US' }
])

function applyInfo(data: LanguageData): void {
  if (isLang(data.default)) authStore.setPanelDefaultLang(data.default)
  if (isLang(data.lang)) setLang(data.lang)
}

async function load(): Promise<void> {
  try {
    applyInfo(await languageGet())
  } catch {
    // 拦截器已提示；保留当前界面语言
  }
}

onMounted(() => {
  void load()
})

async function onPick(value: string): Promise<void> {
  if (!isLang(value) || value === currentLang.value) return
  saving.value = true
  try {
    const res = await languageUpdate(value)
    applyInfo(res)
    if (!isLang(res.lang)) setLang(value)
    message.success(t('已保存'))
  } catch {
    message.warning(t('界面语言没有保存到账号，界面仍保持原语言'))
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <n-card :title="t('界面语言')">
    <n-select
      :value="currentLang"
      :options="langOptions"
      :loading="saving"
      style="max-width: 240px"
      @update:value="onPick"
    />
  </n-card>
</template>
