import 'vue-router'

declare module 'vue-router' {
  interface RouteMeta {
    lang?: 'zh-CN' | 'en-US'
    titleKey?: string
  }
}
