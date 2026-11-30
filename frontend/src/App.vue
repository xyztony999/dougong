<script setup lang="ts">
import { computed, ref } from 'vue'
import { NGlobalStyle, darkTheme, dateZhCN, zhCN } from 'naive-ui'
import type { GlobalTheme } from 'naive-ui'
import AppNavFeedback from '@/components/AppNavFeedback.vue'
import { darkThemeOverrides, lightThemeOverrides } from '@/theme'

// 暗色为一等公民（frontend-03 §1）：跟随系统 prefers-color-scheme，运行期系统切换即时生效
// （首启 UI 缺陷修复轮：原一次性读取 .matches 不响应系统切换）
const darkQuery =
  typeof window !== 'undefined' && typeof window.matchMedia === 'function'
    ? window.matchMedia('(prefers-color-scheme: dark)')
    : null
const prefersDark = ref(darkQuery?.matches === true)
darkQuery?.addEventListener('change', (event) => {
  prefersDark.value = event.matches
})

const theme = computed<GlobalTheme | null>(() => (prefersDark.value ? darkTheme : null))

// 品牌主题（theme.ts）：Material 借鉴的色调/形状/状态层/运动令牌，亮暗各一套；
// 暗色对比度微调（placeholder/icon）已并入 darkThemeOverrides
const themeOverrides = computed(() => (prefersDark.value ? darkThemeOverrides : lightThemeOverrides))
</script>

<template>
  <n-config-provider
    :theme="theme"
    :theme-overrides="themeOverrides"
    :locale="zhCN"
    :date-locale="dateZhCN"
  >
    <!-- 全局样式同步：body 背景/文字色随主题（否则独立页 body 保持浏览器白色，出现深色卡片嵌白页） -->
    <NGlobalStyle />
    <n-message-provider>
      <n-dialog-provider>
        <!-- 页面切换失败的提示（消息条 / 提示框）：要能用到上面两个 provider，所以放在它们里面 -->
        <AppNavFeedback />
        <router-view />
      </n-dialog-provider>
    </n-message-provider>
  </n-config-provider>
</template>

<style>
/* 全局质量底线：尊重系统减弱动效偏好（MD 运动令牌只服务正常偏好） */
@media (prefers-reduced-motion: reduce) {
  *,
  *::before,
  *::after {
    animation-duration: 0.01ms !important;
    animation-iteration-count: 1 !important;
    transition-duration: 0.01ms !important;
  }
}

/* 滚动条美化（Material 式细圆拇指、无轨道无箭头）：统一覆盖视图内 16 处原生
   overflow 容器（监控核列表/日志/diff 等）与 xterm viewport；n-scrollbar 走
   theme.ts 的 scrollbar* 令牌，两边同规格。配色随系统明暗（应用主题即跟随系统）。
   Firefox 走 scrollbar-width/color，Chromium/Safari 走 ::-webkit-scrollbar。 */
* {
  scrollbar-width: thin;
  scrollbar-color: rgba(31, 38, 46, 0.22) transparent;
}
::-webkit-scrollbar {
  width: 6px;
  height: 6px;
}
::-webkit-scrollbar-track {
  background: transparent;
}
::-webkit-scrollbar-thumb {
  background: rgba(31, 38, 46, 0.22);
  border-radius: 3px;
}
::-webkit-scrollbar-thumb:hover {
  background: rgba(31, 38, 46, 0.35);
}
::-webkit-scrollbar-button {
  display: none;
  width: 0;
  height: 0;
}
::-webkit-scrollbar-corner {
  background: transparent;
}
@media (prefers-color-scheme: dark) {
  * {
    scrollbar-color: rgba(230, 234, 240, 0.22) transparent;
  }
  ::-webkit-scrollbar-thumb {
    background: rgba(230, 234, 240, 0.22);
  }
  ::-webkit-scrollbar-thumb:hover {
    background: rgba(230, 234, 240, 0.35);
  }
}
</style>
