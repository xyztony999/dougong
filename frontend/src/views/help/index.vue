<script setup lang="ts">
/**
 * 帮助模块路由入口（PageSpec help admin/readonly v1.0 第 7 节 / D4-1）：
 * 4 条路由（/help、/help/docs/:slug(.*)、/help/search、/help/error-codes）共用本懒加载组件，
 * 按 route.name 渲染 4 个子视图。数据来自构建期生成 JSON（./data.ts，8 个文件；随本异步块
 * 加载，不进入首屏主包）；加载异常 → 页面级 NResult error「帮助内容加载失败」+「重试」
 * （重新加载帮助异步资源）。帮助页纯只读：无写操作、无表单、无审计、无权限键；
 * admin / readonly / 自定义角色登录用户同一界面同一数据（无负空间）。
 */
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import { t } from '@/i18n'
import type { HelpData } from './data'
import { loadHelpData } from './data'
import HelpHome from './components/HelpHome.vue'
import HelpDocView from './components/HelpDocView.vue'
import HelpSearchView from './components/HelpSearchView.vue'
import HelpErrorCodesView from './components/HelpErrorCodesView.vue'

const route = useRoute()

let initialData: HelpData | null = null
let initialFailed = false
try {
  initialData = loadHelpData()
} catch {
  initialFailed = true
}

const helpData = ref<HelpData | null>(initialData)
const dataError = ref(initialFailed)

const routeName = computed(() => (typeof route.name === 'string' ? route.name : ''))

const docSlug = computed<string>(() => {
  const raw = route.params.slug
  if (typeof raw === 'string') return raw
  if (Array.isArray(raw)) return raw.join('/')
  return ''
})

/** 数据异常重试：重新加载帮助异步资源（生成数据随路由异步块加载） */
function retryLoad(): void {
  if (typeof window !== 'undefined') window.location.reload()
}
</script>

<template>
  <div class="help-page">
    <n-result
      v-if="dataError || helpData === null"
      status="error"
      :title="t('帮助内容加载失败')"
      :description="t('请重试；如果仍然失败，可能是帮助数据没有完整加载。')"
    >
      <template #footer>
        <n-button type="primary" @click="retryLoad">{{ t('重试') }}</n-button>
      </template>
    </n-result>
    <template v-else>
      <help-home v-if="routeName === 'help'" :data="helpData" />
      <help-doc-view v-else-if="routeName === 'help-doc'" :data="helpData" :slug="docSlug" />
      <help-search-view v-else-if="routeName === 'help-search'" :data="helpData" />
      <help-error-codes-view v-else-if="routeName === 'help-error-codes'" :data="helpData" />
      <help-home v-else :data="helpData" />
    </template>
  </div>
</template>

<style scoped>
.help-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
</style>
