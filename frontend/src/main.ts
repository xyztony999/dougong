import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import { router, assetFailureHandlers } from './router'
import { installPreloadErrorGuard, installUnhandledRejectionGuard } from './router/navFailure'
import { registerAuthFailureHandler, registerCsrfProvider } from './api/http'
import { useAuthStore } from './stores/auth'
// 界面字体（Roboto + Noto Sans SC，自托管）：注册 @font-face，字体栈见 theme.ts
import './assets/fonts/fonts.css'

const app = createApp(App)
const pinia = createPinia()
app.use(pinia)

// http 拦截器依赖注入（避免 http ↔ store/router 循环引用）：
// - POST 统一携带 X-CSRF-Token（R-02）
// - AUTH_001/002 全局失效：清 authStore + 跳 /login
const authStore = useAuthStore(pinia)
registerCsrfProvider(() => authStore.csrfToken)
registerAuthFailureHandler(() => {
  authStore.reset()
  void router.replace({ path: '/login' })
})

// 页面内的按需模块（如在线编辑器）没加载下来时也要有提示和出路：
// 与路由跳转引起的失败共用同一套处理（PageSpec panel-core 第 7 节 v1.3）
installPreloadErrorGuard(window, assetFailureHandlers)
// 这类失败抛出的 Promise 拒绝已经有提示，不再在控制台报成未捕获错误
installUnhandledRejectionGuard(window)

// 等界面字体到位再挂载：两套字体随 index.html 预加载，通常这时已经在本地，首屏直接按最终
// 字形排版。实测模拟弱网（下行 1.6 Mbps、往返 150ms）下脚本执行完时思源子集还在下载——
// 所以最多等 FONT_READY_WAIT_MS 再挂载：多空这一会儿，好过先按系统字体显示、字体到了再整页跳变。
// 超时或字体加载失败都照常挂载，字体到了浏览器自动换上。
const FONT_READY_WAIT_MS = 1500

async function waitUiFonts(): Promise<void> {
  if (typeof document === 'undefined' || typeof document.fonts?.load !== 'function') return
  const timeout = new Promise<void>((resolve) => setTimeout(resolve, FONT_READY_WAIT_MS))
  await Promise.race([
    Promise.all([
      document.fonts.load('400 14px Roboto'),
      document.fonts.load('400 14px "Noto Sans SC UI"')
    ]).catch(() => undefined),
    timeout
  ])
}

void waitUiFonts().then(() => {
  app.use(router)
  app.mount('#app')
})
