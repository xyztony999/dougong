<script setup lang="ts">
/**
 * 「界面语言」个人偏好卡（v0.8.0 v1.11，D-P27；两角色可改自己的，不写审计）。
 * 数据源 languageGet（GET /panel/language/get → {lang, explicit, default}）；
 * 切换即调 languageUpdate {lang}，成功后 setLang 立即切换全部界面文案并提示「已保存」；
 * 保存失败时提示并保持原界面语言。未选择（explicit=false）时跟随面板默认语言。
 */
import { computed, onMounted, ref } from 'vue'
import { useMessage } from 'naive-ui'
import { languageGet, languageUpdate, type LanguageData } from '@/api/panel'
import { currentLang, isLang, setLang, t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'

const message = useMessage()
const authStore = useAuthStore()
const saving = ref(false)
const info = ref<LanguageData | null>(null)

const langOptions = computed(() => [
  { label: t('简体中文'), value: 'zh-CN' },
  { label: t('English'), value: 'en-US' }
])

const explicit = computed(() => info.value?.explicit !== false)

const langName = (lang: string): string =>
  lang === 'en-US' ? t('English') : t('简体中文')

const hint = computed(() =>
  t('选择会记在你的账号上；未选择时跟随面板默认语言（{default}）。', {
    default: langName(info.value?.default ?? 'zh-CN')
  })
)

const followNote = computed(() =>
  explicit.value ? '' : t('当前跟随面板默认语言（{default}）。', { default: langName(info.value?.default ?? 'zh-CN') })
)

function applyInfo(data: LanguageData): void {
  info.value = data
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
    // 保存失败：保持原界面语言（不调用 setLang），给出一句明确提示
    message.warning(t('界面语言没有保存到账号，界面仍保持原语言'))
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <n-card :title="t('界面语言')">
    <p class="hint">
      {{ hint }}
      <template v-if="followNote !== ''">{{ followNote }}</template>
    </p>
    <n-select
      :value="currentLang"
      :options="langOptions"
      :loading="saving"
      style="max-width: 240px"
      @update:value="onPick"
    />
  </n-card>
</template>

<style scoped>
.hint {
  margin: 0 0 12px;
  font-size: 13px;
  opacity: 0.75;
}
</style>
