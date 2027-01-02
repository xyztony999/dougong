/**
 * authStore —— 跨页面共享的认证态（PageSpec 第 1 节：Pinia authStore(currentUser/csrfToken)）。
 * R-02 纪律：csrfToken/loginTicket 只存内存（Pinia state），不落 localStorage。
 * 服务端数据不进 Pinia（列表数据跟随请求生命周期，留在页面内）。
 */
import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { initCheck, sessionCurrent } from '@/api/auth'
import { ApiError } from '@/api/http'
import { isLang, setLang, type Lang } from '@/i18n'
import { usePanelStore } from '@/stores/panel'
import type { LoginResultData, SessionUser } from '@/types/auth'

/** sessionCurrent 探测结果：ok=已登录；unauthenticated=AUTH_001；expired=AUTH_002；error=其他失败 */
export type ProbeResult = 'ok' | 'unauthenticated' | 'expired' | 'error'

export const useAuthStore = defineStore('auth', () => {
  /** 当前登录用户（null=未登录/未探测） */
  const currentUser = ref<SessionUser | null>(null)
  /** 会话绑定 CSRF token（内存态；POST 经 http.ts 注入 X-CSRF-Token） */
  const csrfToken = ref<string | null>(null)
  /** 初始化状态缓存（null=未探测；守卫首跳 initCheck 后缓存，PageSpec 第 7 节） */
  const initialized = ref<boolean | null>(null)
  /** 面板级默认语言（/auth/init/check 的 lang；未登录页与无账号偏好时使用；D-P27） */
  const panelDefaultLang = ref<Lang>('zh-CN')

  const isAdmin = computed(() => currentUser.value?.role === 'admin')

  /**
   * 权限判定（api-account-auth.md v2.14 D-19）：内置 admin 恒全权（通配）；
   * 其余按服务端下发的有效权限键集合判定（内置 readonly = 17 个查看键，与既有行为一致）。
   */
  function can(permission: string): boolean {
    const user = currentUser.value
    if (user === null) return false
    if (user.role === 'admin') return true
    const perms = Array.isArray(user.permissions) ? user.permissions : []
    return perms.includes('*') || perms.includes(permission)
  }

  /**
   * login / totpVerify / passkey / 恢复码 / initWizard 成功后写入登录态；
   * v3.12（v1.16）：同时置一次性内存标记，供 MainLayout 登录后自动检查一次新版本
   * （probeCurrent 刷新探测不调用本函数 → 刷新不重复触发，前端契约 v1.1 §11.5 / §11.6）。
   */
  function applySession(data: LoginResultData): void {
    currentUser.value = data.user
    csrfToken.value = data.csrfToken
    usePanelStore().markLoginUpdatePending()
  }

  /** 登出/会话失效：仅清内存态（Cookie 由服务端过期），语言回到面板默认（D-P27）；
   *  同时清空面板菜单显示偏好（v3.11：退出登录 / 切换账号不串用上一账号的隐藏菜单）
   *  与登录后新版本提醒瞬态状态（v3.12：不串用上一账号的弹窗 / 自动下载标记） */
  function reset(): void {
    currentUser.value = null
    csrfToken.value = null
    setLang(panelDefaultLang.value)
    usePanelStore().resetMenuPrefs()
    usePanelStore().resetLoginUpdatePrompt()
  }

  /** 路由守卫首跳：initCheck（api I-01/InitGuard），结果缓存；未登录页按 data.lang 渲染 */
  async function refreshInitState(): Promise<boolean> {
    const data = await initCheck()
    initialized.value = data.initialized
    if (isLang(data.lang)) panelDefaultLang.value = data.lang
    if (currentUser.value === null) setLang(panelDefaultLang.value)
    return data.initialized
  }

  /** 面板级默认语言更新（languageGet 的 default / 管理员保存 Card 6 后同步；登出回落用） */
  function setPanelDefaultLang(lang: Lang): void {
    if (isLang(lang)) panelDefaultLang.value = lang
  }

  /** sessionCurrent 探测（api 4.2.4；AUTH_001 非错误流） */
  async function probeCurrent(): Promise<ProbeResult> {
    try {
      const data = await sessionCurrent()
      currentUser.value = data.user
      csrfToken.value = data.csrfToken
      return 'ok'
    } catch (e) {
      if (e instanceof ApiError) {
        if (e.code === 'AUTH_001') {
          setLang(panelDefaultLang.value)
          return 'unauthenticated'
        }
        if (e.code === 'AUTH_002') {
          setLang(panelDefaultLang.value)
          return 'expired'
        }
      }
      return 'error'
    }
  }

  return {
    currentUser,
    csrfToken,
    initialized,
    panelDefaultLang,
    isAdmin,
    can,
    applySession,
    reset,
    refreshInitState,
    setPanelDefaultLang,
    probeCurrent
  }
})
