import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'
import { setSiteLang, translate } from '@/i18n'
import type { SiteLang } from '@/i18n'
import HomeView from '@/views/HomeView.vue'
import DocsHomeView from '@/views/DocsHomeView.vue'
import DocView from '@/views/DocView.vue'
import ErrorCodesView from '@/views/ErrorCodesView.vue'
import DownloadView from '@/views/DownloadView.vue'
import NotFoundView from '@/views/NotFoundView.vue'

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    name: 'home',
    component: HomeView,
    meta: { lang: 'zh-CN', titleKey: 'page.home.title' }
  },
  {
    path: '/docs',
    name: 'docs',
    component: DocsHomeView,
    meta: { lang: 'zh-CN', titleKey: 'page.docs.title' }
  },
  {
    path: '/docs/error-codes',
    name: 'error-codes',
    component: ErrorCodesView,
    meta: { lang: 'zh-CN', titleKey: 'page.errorCodes.title' }
  },
  {
    path: '/docs/:slug(.*)',
    name: 'doc',
    component: DocView,
    meta: { lang: 'zh-CN', titleKey: 'page.doc.title' }
  },
  {
    path: '/download',
    name: 'download',
    component: DownloadView,
    meta: { lang: 'zh-CN', titleKey: 'page.download.title' }
  },
  {
    path: '/en',
    name: 'home-en',
    component: HomeView,
    meta: { lang: 'en-US', titleKey: 'page.home.title' }
  },
  {
    path: '/en/docs',
    name: 'docs-en',
    component: DocsHomeView,
    meta: { lang: 'en-US', titleKey: 'page.docs.title' }
  },
  {
    path: '/en/docs/error-codes',
    name: 'error-codes-en',
    component: ErrorCodesView,
    meta: { lang: 'en-US', titleKey: 'page.errorCodes.title' }
  },
  {
    path: '/en/docs/:slug(.*)',
    name: 'doc-en',
    component: DocView,
    meta: { lang: 'en-US', titleKey: 'page.doc.title' }
  },
  {
    path: '/en/download',
    name: 'download-en',
    component: DownloadView,
    meta: { lang: 'en-US', titleKey: 'page.download.title' }
  },
  {
    path: '/en/:pathMatch(.*)*',
    name: 'not-found-en',
    component: NotFoundView,
    meta: { lang: 'en-US', titleKey: 'page.notFound.title' }
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'not-found',
    component: NotFoundView,
    meta: { lang: 'zh-CN', titleKey: 'page.notFound.title' }
  }
]

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
  scrollBehavior(to, from, savedPosition) {
    if (savedPosition) return savedPosition
    const isErrorCodes = to.name === 'error-codes' || to.name === 'error-codes-en'
    if (isErrorCodes) {
      // 错误码页的 hash 由视图在数据定位后自行滚动；同页筛选变化不改变滚动位置
      if (to.path !== from.path) return { top: 0 }
      return false
    }
    if (to.hash) {
      if (to.path !== from.path && to.hash === '#versions') {
        return { el: to.hash, top: 88 }
      }
      return { el: to.hash, top: 88 }
    }
    if (to.path !== from.path) return { top: 0 }
    return false
  }
})

router.afterEach((to) => {
  const lang: SiteLang = to.meta.lang === 'en-US' ? 'en-US' : 'zh-CN'
  setSiteLang(lang)
  if (typeof document !== 'undefined') {
    document.documentElement.lang = lang === 'en-US' ? 'en' : 'zh-CN'
    const brand = translate(lang, 'brand.title')
    const key = typeof to.meta.titleKey === 'string' ? to.meta.titleKey : ''
    const pageTitle = key === '' ? brand : translate(lang, key)
    document.title = pageTitle === brand ? brand : `${pageTitle} · ${brand}`
  }
})

export default router
