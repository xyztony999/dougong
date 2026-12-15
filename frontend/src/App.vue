<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { NGlobalStyle, darkTheme, dateZhCN, zhCN } from 'naive-ui'
import type { GlobalTheme } from 'naive-ui'
import AppNavFeedback from '@/components/AppNavFeedback.vue'
import { DG_CSS_VARS, DG_FONT_VARS, darkThemeOverrides, lightThemeOverrides } from '@/theme'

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

// 控制室主题（theme.ts，v0.7.1 视觉轮）：令牌唯一事实源的两个出口——
// Naive themeOverrides（下方 computed）+ --dg-* CSS 变量（写到 documentElement，
// 视图层一律 var(--dg-*)）。同一跟随机制：prefers-color-scheme 变化即时整套换。
const themeOverrides = computed(() => (prefersDark.value ? darkThemeOverrides : lightThemeOverrides))

watch(
  prefersDark,
  (dark) => {
    if (typeof document === 'undefined') return
    // 颜色令牌按明暗二选一；字体令牌不分明暗，一并写到根元素
    const vars = dark ? DG_CSS_VARS.dark : DG_CSS_VARS.light
    for (const [name, value] of Object.entries({ ...vars, ...DG_FONT_VARS })) {
      document.documentElement.style.setProperty(name, value)
    }
    // 原生控件（滚动条/表单）随主题明暗
    document.documentElement.style.colorScheme = dark ? 'dark' : 'light'
  },
  { immediate: true }
)

/**
 * 加载图标的形状接管（fix 轮 2026-12-10）：naive 的默认加载图标用 SVG SMIL 画
 * 「弧长伸缩」的材料式动画（stroke-dashoffset 567→142→567 循环，可见弧长在
 * 0→79% 之间变化）——任意瞬间的截图都是一段弧（用户两次反馈「只显示一半」）。
 * SMIL 不受 CSS 影响（prefers-reduced-motion、v0.7.2 的 CSS 豁免都修不到它），
 * 所以在图标插入 DOM 时摘除其 SMIL 节点、按实际圆周重写为固定缺口（约 320° 环
 * + 40° 缺口）；旋转交给容器（正常偏好=naive 自带 rotator，减少动效偏好=下方豁免）。
 * 页签初次加载会马上再渲染，Vue 会把已摘掉的 animate 按虚拟节点补回去——
 * 补回来的动画节点也要摘掉，否则弧长动画重新跑，看起来仍是半弧。
 */
function takeOverLoadingIcon(svg: Element): void {
  if (!(svg instanceof SVGSVGElement) || svg.closest('.n-base-loading') === null) return
  svg.querySelectorAll('animate, animateTransform').forEach((el) => el.remove())
  const circle = svg.querySelector('circle')
  if (circle === null) return
  const r = Number(circle.getAttribute('r'))
  if (!Number.isFinite(r) || r <= 0) return
  const c = 2 * Math.PI * r
  const gap = (0.12 * c).toFixed(2)
  const arc = (0.88 * c).toFixed(2)
  // 属性用 SVG 用户单位（无单位）。Vue 再次渲染会把属性写回半弧初值，
  // 样式留下作为覆盖；CSS 的 stroke-dasharray 不接受无单位数字，必须带 px。
  circle.setAttribute('stroke-dasharray', `${arc} ${gap}`)
  circle.setAttribute('stroke-dashoffset', '0')
  circle.style.strokeDasharray = `${arc}px ${gap}px`
  circle.style.strokeDashoffset = '0px'
}

/**
 * 消化新插入的加载图标。包与扩展这类页签在初次加载时会马上再渲染，
 * Vue 按虚拟节点把已摘掉的 animate 补回去，只盯 svg 根节点就漏掉，
 * 弧长动画重新跑起来，静止看起来仍是半弧。
 */
function absorbLoadingNode(node: Node): void {
  if (!(node instanceof Element)) return
  if (node instanceof SVGElement && (node.localName === 'animate' || node.localName === 'animatetransform')) {
    const svg = node.ownerSVGElement
    node.remove()
    if (svg !== null) takeOverLoadingIcon(svg)
    return
  }
  if (node instanceof SVGSVGElement) takeOverLoadingIcon(node)
  for (const svg of node.querySelectorAll('.n-base-loading svg')) takeOverLoadingIcon(svg)
}

let loadingIconObserver: MutationObserver | undefined

onMounted(() => {
  absorbLoadingNode(document.body)
  loadingIconObserver = new MutationObserver((muts) => {
    for (const m of muts) for (const n of m.addedNodes) absorbLoadingNode(n)
  })
  loadingIconObserver.observe(document.body, { childList: true, subtree: true })
})

onUnmounted(() => {
  loadingIconObserver?.disconnect()
})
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
/* 键盘焦点环（控制室规格 §3）：2px accent-nav + offset 2px——朱红全界面只出现在
   侧栏当前项胶囊（theme.ts Menu 令牌）与这里。仅 :focus-visible（键盘）触发，
   鼠标点击不描环。 */
:focus-visible {
  outline: 2px solid var(--dg-accent-nav);
  outline-offset: 2px;
}

/* 全局质量底线：尊重系统减弱动效偏好（MD 运动令牌只服务正常偏好） */
@media (prefers-reduced-motion: reduce) {
  *,
  *::before,
  *::after {
    animation-duration: 0.01ms !important;
    animation-iteration-count: 1 !important;
    transition-duration: 0.01ms !important;
  }

  /* 加载指示的旋转（形状已由上方的 SMIL 接管改为整环固定缺口）：旋转是「正在
     工作」的必要反馈，冻结反而像坏掉——减少动效偏好下仍保留容器旋转；其余动效
     照旧尊重系统设置。 */
  .n-base-loading__container {
    animation: rotator 3s linear infinite both !important;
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
