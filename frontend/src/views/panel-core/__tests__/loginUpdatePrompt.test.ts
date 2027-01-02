/**
 * v1.16 登录后新版本提醒源码断言（PageSpec panel-core admin v1.16 / readonly v1.14 第 7 节；
 * api-panel-core.md v3.12 D-P37/D-P38；前端契约 panel-core-frontend-contract.md v1.1 §11）：
 *   ① 类型与 API：UpdateCheckResultData additive 三字段、updateCheckRun silent 选项（零新增 API 函数）；
 *   ② 状态：panelStore 三个瞬态 + 六个动作（仅管理员、每次登录一次、失败静默、消费清零、零持久化）；
 *      authStore.applySession 置标记 / reset 清空 / probeCurrent 不置标记；
 *   ③ MainLayout：onMounted 调 runLoginUpdateCheck；根级挂载 NewVersionDialog 单实例；
 *   ④ NewVersionDialog：标题（发现新版本 + 版本号）/ 当前 → 新版本 / 可滚动发布说明纯文本安全渲染
 *      （无 v-html）/ 截断与空态兜底 / https 外链新窗口 rel="noopener noreferrer"/ 开始更新 / 稍后 /
 *      前往设置页 / canDownload=false 禁用 + 提示；a11y（aria-labelledby、焦点陷阱、ESC/遮罩关闭）；
 *   ⑤ UpdateCheckCard：开关开启确认文案更新；挂载取得状态后消费自动下载标记一次；
 *      已开启 + 无进行中任务 + 无已就绪暂存 → 自动调用 updateDownload 一次；
 *   ⑥ i18n：新增 t() 键均有英文译文、无 emoji / 感叹号堆叠；readonly 不弹窗（负空间）。
 */
import { describe, expect, it } from 'vitest'
import apiSource from '@/api/panel.ts?raw'
import typesSource from '@/types/panel.ts?raw'
import storeSource from '@/stores/panel.ts?raw'
import authStoreSource from '@/stores/auth.ts?raw'
import layoutSource from '@/layouts/MainLayout.vue?raw'
import dialogSource from '@/components/NewVersionDialog.vue?raw'
import cardSource from '@/views/panel-core/settings/components/UpdateCheckCard.vue?raw'
import { EN_US_DICT } from '@/i18n/locales/en-US'

const EMOJI = /[\u{1F300}-\u{1FAFF}]/u
const CJK = /[\u4e00-\u9fff]/

function templateOf(src: string): string {
  return src.slice(src.indexOf('<template>')).replace(/<!--[\s\S]*?-->/g, '')
}

/** 去掉注释（块注释 / 行注释 / HTML 注释）后的代码——禁用项断言只看代码，不误伤注释里的规则说明 */
function codeOf(src: string): string {
  return src
    .replace(/<!--[\s\S]*?-->/g, '')
    .replace(/\/\*[\s\S]*?\*\//g, '')
    .replace(/(^|[^:])\/\/.*$/gm, '$1')
}

function bodyBetween(src: string, startMarker: string, endMarker: string): string {
  const start = src.indexOf(startMarker)
  const end = src.indexOf(endMarker, start + startMarker.length)
  expect(start, `未找到 ${startMarker}`).toBeGreaterThan(-1)
  expect(end, `未找到 ${endMarker}`).toBeGreaterThan(start)
  return src.slice(start, end)
}

function tKeysOf(src: string): string[] {
  const keys: string[] = []
  for (const m of src.matchAll(/\bt\(\s*'([^']*)'/g)) keys.push(m[1])
  return keys
}

describe('① 类型与 API（v3.12 additive；零新增 API 函数）', () => {
  it('UpdateCheckResultData 扩展 releaseNotes / releaseNotesTruncated / releaseUrl（可选，兼容旧后端）', () => {
    expect(typesSource).toContain('releaseNotes?: string | null')
    expect(typesSource).toContain('releaseNotesTruncated?: boolean')
    expect(typesSource).toContain('releaseUrl?: string | null')
    expect(typesSource).toContain('export function releaseLinkAvailable(')
    expect(typesSource).toContain('export function updateAutoDownloadAllowed(')
    // 旧字段类型与语义不变
    expect(typesSource).toContain('currentVersion: string')
    expect(typesSource).toContain('latestVersion: string | null')
    expect(typesSource).toContain('updateAvailable: boolean')
    expect(typesSource).toContain('checkedAt: string')
    expect(typesSource).toContain('canDownload?: boolean')
  })

  it('updateCheckRun(options: { silent?: boolean } = {}) 透传 silent；接口数 23 不变', () => {
    expect(apiSource).toContain('export function updateCheckRun(options: { silent?: boolean } = {}): Promise<UpdateCheckResultData>')
    expect(apiSource).toContain("request<UpdateCheckResultData>('/panel/system/update-check', {")
    expect(apiSource).toContain('silent: options.silent')
    expect(apiSource).toContain('23 Action 与 api-panel-core.md v3.12')
    // 零新增 API 函数：update/status、download、install、rollback 名称不变
    for (const fn of ['updateStatus', 'updateDownload', 'updateInstall', 'updateRollback']) {
      expect(apiSource).toContain(`export function ${fn}(`)
    }
    // 仍走统一 request（不直接 fetch）
    expect(apiSource).not.toMatch(/fetch\(/)
  })
})

describe('② 状态：panelStore 瞬态与动作 + authStore 接线', () => {
  it('panelStore 三个瞬态 ref 与六个动作导出', () => {
    expect(storeSource).toContain('const loginUpdatePending = ref(false)')
    expect(storeSource).toContain('const loginUpdateNotice = ref<UpdateCheckResultData | null>(null)')
    expect(storeSource).toContain('const pendingUpdateAutoDownload = ref(false)')
    for (const fn of [
      'markLoginUpdatePending',
      'runLoginUpdateCheck',
      'dismissLoginUpdateNotice',
      'requestUpdateAutoDownload',
      'consumeUpdateAutoDownload',
      'resetLoginUpdatePrompt'
    ]) {
      expect(storeSource).toContain(`function ${fn}(`)
      // setup store 必须 return 供组件访问
      expect(storeSource).toContain(`    ${fn},`)
    }
  })

  it('runLoginUpdateCheck：消费即清零 / 仅管理员 / silent=true / 仅 updateAvailable=true 弹窗 / 失败静默', () => {
    const body = bodyBetween(storeSource, 'async function runLoginUpdateCheck()', 'function dismissLoginUpdateNotice')
    expect(body).toContain('if (!loginUpdatePending.value) return')
    expect(body).toContain('loginUpdatePending.value = false')
    expect(body).toContain('if (!useAuthStore().isAdmin) return')
    expect(body).toContain('fetchUpdateCheckRun({ silent: true })')
    expect(body).toContain('if (data.updateAvailable === true) loginUpdateNotice.value = data')
    // 失败静默：catch 内不弹提示、不重试（无 message / notifyError / 递归调用）
    const catchBlock = body.slice(body.indexOf('catch'))
    expect(catchBlock).not.toContain('message.')
    expect(catchBlock).not.toContain('notifyError')
    expect(catchBlock).not.toContain('runLoginUpdateCheck(')
    // 静默调用不经过设置页手动检查函数
    expect(body).not.toContain('message.')
  })

  it('consumeUpdateAutoDownload 读取并清零后返回原值；resetLoginUpdatePrompt 清空三项', () => {
    const consume = bodyBetween(storeSource, 'function consumeUpdateAutoDownload()', 'function resetLoginUpdatePrompt')
    expect(consume).toContain('const pending = pendingUpdateAutoDownload.value')
    expect(consume).toContain('pendingUpdateAutoDownload.value = false')
    expect(consume).toContain('return pending')
    const reset = bodyBetween(storeSource, 'function resetLoginUpdatePrompt()', '\n  }')
    expect(reset).toContain('loginUpdatePending.value = false')
    expect(reset).toContain('loginUpdateNotice.value = null')
    expect(reset).toContain('pendingUpdateAutoDownload.value = false')
  })

  it('零持久化：不写 localStorage / sessionStorage / indexedDB / document.cookie', () => {
    const storeCode = codeOf(storeSource)
    const dialogCode = codeOf(dialogSource)
    expect(storeCode).not.toContain('localStorage')
    expect(storeCode).not.toContain('sessionStorage')
    expect(storeCode).not.toContain('indexedDB')
    expect(storeCode).not.toContain('document.cookie')
    expect(dialogCode).not.toContain('localStorage')
    expect(dialogCode).not.toContain('sessionStorage')
  })

  it('authStore：applySession 置标记；reset 调 resetLoginUpdatePrompt；probeCurrent 不置标记', () => {
    const applyBody = bodyBetween(authStoreSource, 'function applySession(', 'function reset()')
    expect(applyBody).toContain('usePanelStore().markLoginUpdatePending()')
    const resetBody = bodyBetween(authStoreSource, 'function reset()', 'async function refreshInitState')
    expect(resetBody).toContain('resetLoginUpdatePrompt()')
    const probeStart = authStoreSource.indexOf('async function probeCurrent')
    const probeEnd = authStoreSource.indexOf('return {', probeStart)
    expect(probeStart).toBeGreaterThan(-1)
    expect(probeEnd).toBeGreaterThan(probeStart)
    const probeBody = authStoreSource.slice(probeStart, probeEnd)
    expect(probeBody).not.toContain('applySession')
    expect(probeBody).not.toContain('markLoginUpdatePending')
    // 只读 / 自定义角色不弹窗由 isAdmin（role === 'admin'）保证
    expect(authStoreSource).toContain("currentUser.value?.role === 'admin'")
  })
})

describe('③ MainLayout 接入', () => {
  it('onMounted 调 runLoginUpdateCheck（与 loadMenu / loadMenuPrefs 并行）；根级挂载 NewVersionDialog 单实例', () => {
    expect(layoutSource).toContain("import NewVersionDialog from '@/components/NewVersionDialog.vue'")
    const mountedBody = bodyBetween(layoutSource, 'onMounted(() => {', 'function retryMenu')
    expect(mountedBody).toContain('void panelStore.loadMenu()')
    expect(mountedBody).toContain('void panelStore.loadMenuPrefs()')
    expect(mountedBody).toContain('void panelStore.runLoginUpdateCheck()')
    const tpl = templateOf(layoutSource)
    expect(tpl).toContain('<new-version-dialog />')
    expect(layoutSource.split('<new-version-dialog').length - 1).toBe(1)
  })
})

describe('④ NewVersionDialog（登录后新版本提醒弹窗）', () => {
  const tpl = templateOf(dialogSource)

  it('显示驱动：loginUpdateNotice !== null；ESC / 遮罩 / 关闭按钮与「稍后」等价（仅关闭本次）', () => {
    expect(dialogSource).toContain('const notice = computed(() => panelStore.loginUpdateNotice)')
    expect(dialogSource).toContain('get: () => notice.value !== null')
    expect(dialogSource).toContain('if (!value) panelStore.dismissLoginUpdateNotice()')
    expect(tpl).toContain('v-model:show="visible"')
    expect(tpl).toContain('preset="card"')
    expect(tpl).toContain(':mask-closable="true"')
    expect(dialogSource).toContain('panelStore.dismissLoginUpdateNotice()')
  })

  it('标题「发现新版本」+ 新版本号；当前版本 → 新版本对照', () => {
    expect(tpl).toContain('id="new-version-dialog-title"')
    expect(tpl).toContain(`{{ t('发现新版本') }}`)
    expect(tpl).toContain('v{{ latestVersion }}')
    expect(tpl).toContain(`{{ t('当前版本') }}`)
    expect(tpl).toContain('v{{ currentVersion }}')
    expect(tpl).toContain(`{{ t('新版本') }}`)
    expect(dialogSource).toContain("const currentVersion = computed(() => notice.value?.currentVersion ?? '')")
    expect(dialogSource).toContain("const latestVersion = computed(() => notice.value?.latestVersion ?? '')")
  })

  it('发布说明：可滚动纯文本（pre-wrap / tabindex 键盘可滚动）、禁止 v-html / innerHTML；截断与空态兜底', () => {
    const dialogCode = codeOf(dialogSource)
    expect(tpl).toContain('<div class="notes-text">{{ notes }}</div>')
    expect(dialogCode).not.toContain('v-html')
    expect(dialogCode).not.toContain('innerHTML')
    expect(dialogCode).not.toContain('marked')
    expect(dialogSource).toContain('white-space: pre-wrap')
    expect(dialogSource).toContain('max-height: 240px')
    expect(dialogSource).toContain('overflow-y: auto')
    expect(tpl).toContain('role="region"')
    expect(tpl).toContain('tabindex="0"')
    expect(tpl).toContain(`:aria-label="t('更新说明')"`)
    expect(tpl).toContain('v-if="hasNotes"')
    expect(tpl).toContain('v-if="truncated"')
    expect(tpl).toContain(`{{ t('内容过长，已截断') }}`)
    expect(tpl).toContain(`{{ t('本次发布未提供更新说明') }}`)
    expect(dialogSource).toContain("const truncated = computed(() => notice.value?.releaseNotesTruncated === true)")
    expect(dialogSource).toContain("const hasNotes = computed(() => notes.value.trim() !== '')")
  })

  it('「在 GitHub 查看」：仅 releaseUrl 为 https 合法地址时渲染；新窗口 rel="noopener noreferrer"；不关闭弹窗', () => {
    expect(dialogSource).toContain('releaseLinkAvailable(notice.value?.releaseUrl)')
    expect(tpl).toContain('v-if="releaseUrl !== null"')
    expect(tpl).toContain(':href="releaseUrl"')
    expect(tpl).toContain('target="_blank"')
    expect(tpl).toContain('rel="noopener noreferrer"')
    expect(tpl).toContain(`{{ t('在 GitHub 查看') }}`)
    // 外链是 <a>（不是按钮事件），不会触发 dismiss
    const linkBlock = tpl.slice(tpl.indexOf('<a'), tpl.indexOf('</a>'))
    expect(linkBlock).not.toContain('dismissLoginUpdateNotice')
    expect(linkBlock).not.toContain('@click')
  })

  it('「开始更新」仅 canDownload=true 可用：关闭弹窗 → 置自动下载标记 → 跳 /settings?tab=update', () => {
    expect(dialogSource).toContain("const canDownload = computed(() => notice.value?.canDownload === true)")
    expect(tpl).toContain(':disabled="!canDownload"')
    expect(tpl).toContain(`{{ t('开始更新') }}`)
    const fn = bodyBetween(dialogSource, 'function onStartUpdate()', 'function onGoSettings()')
    expect(fn).toContain('if (!canDownload.value) return')
    expect(fn).toContain('panelStore.dismissLoginUpdateNotice()')
    expect(fn).toContain('panelStore.requestUpdateAutoDownload()')
    expect(fn).toContain("router.push({ path: '/settings', query: { tab: 'update' } })")
  })

  it('canDownload=false：禁用 + 提示「需先在设置页开启在线更新」+「前往设置页」仅跳转不置自动下载标记', () => {
    expect(tpl).toContain(`{{ t('需先在设置页开启在线更新') }}`)
    expect(tpl).toContain(`{{ t('前往设置页') }}`)
    const fn = bodyBetween(dialogSource, 'function onGoSettings()', 'function onLater()')
    expect(fn).toContain('panelStore.dismissLoginUpdateNotice()')
    expect(fn).toContain("router.push({ path: '/settings', query: { tab: 'update' } })")
    expect(fn).not.toContain('requestUpdateAutoDownload')
  })

  it('「稍后」仅关闭本次；无障碍 aria-labelledby + 焦点陷阱/自动聚焦；无硬编码色值、无 emoji / 感叹号', () => {
    const later = bodyBetween(dialogSource, 'function onLater()', '</script>')
    expect(later).toContain('panelStore.dismissLoginUpdateNotice()')
    expect(later).not.toContain('requestUpdateAutoDownload')
    expect(tpl).toContain(`{{ t('稍后') }}`)
    expect(tpl).toContain('aria-labelledby="new-version-dialog-title"')
    expect(tpl).toContain(':auto-focus="true"')
    expect(tpl).toContain(':trap-focus="true"')
    expect(tpl).toContain('style="width: 520px; max-width: calc(100vw - 32px)"')
    expect(dialogSource).not.toMatch(/#[0-9a-fA-F]{6}/)
    expect(codeOf(dialogSource)).not.toMatch(/(axios|fetch)\(/)
    expect(dialogSource).not.toContain('！')
    expect(dialogSource).not.toMatch(EMOJI)
    // 三主题 × 暗/亮令牌
    expect(dialogSource).toContain('var(--dg-line)')
    expect(dialogSource).toContain('var(--dg-text-2)')
    expect(dialogSource).toContain('var(--dg-surface-0)')
  })
})

describe('⑤ UpdateCheckCard：文案更新 + 跳转后自动下载一次性消费', () => {
  it('更新检查开关开启确认文案改为如实描述（旧「不会自动外呼」表述不再出现）', () => {
    expect(cardSource).toContain(`t('开启后管理员登录时会自动检查一次，也可手动检查')`)
    expect(cardSource).not.toContain('开启后可手动检查新版本，面板不会自动外呼')
    // 关闭确认文案与开关逻辑不变
    expect(cardSource).toContain(`t('关闭后完全禁止外呼')`)
    expect(cardSource).toContain('configUpdate({ updateCheck: !enabled.value })')
    // 手动检查仍不传参（与登录后自动检查共用同一接口）
    expect(cardSource).toContain('result.value = await updateCheckRun()')
  })

  it('挂载取得 updateStatus 后消费自动下载标记一次；判定顺序复用 updateAutoDownloadAllowed；复用 onDownload', () => {
    expect(cardSource).toContain('await panelStore.loadUpdateStatus()')
    expect(cardSource).toContain('panelStore.consumeUpdateAutoDownload()')
    expect(cardSource.split('panelStore.consumeUpdateAutoDownload()').length - 1).toBe(1)
    expect(cardSource).toContain('updateAutoDownloadAllowed(panelStore.updateStatus, props.detail.onlineUpdate?.enabled)')
    const auto = bodyBetween(cardSource, 'async function maybeAutoDownload()', 'let unmounted = false')
    expect(auto).toContain('await onDownload()')
    // consume 在 loadUpdateStatus 之后
    const init = bodyBetween(cardSource, 'async function initUpdateCard()', 'onMounted(')
    expect(init).toContain('await panelStore.loadUpdateStatus()')
    expect(init.indexOf('loadUpdateStatus')).toBeLessThan(init.indexOf('maybeAutoDownload'))
    // 不新增下载函数：仍复用 updateDownload + 既有 2s 轮询
    expect(cardSource).toContain('panelStore.setUpdateStatus(await updateDownload())')
    expect(cardSource).toContain('const POLL_INTERVAL_MS = 2000')
    // 卸载清理与既有错误处置不变
    expect(cardSource).toContain("err.is('PANEL_017')")
    expect(cardSource).toContain("err.is('PANEL_016')")
  })
})

describe('⑥ i18n：新增 t() 键中英成对；readonly 负空间', () => {
  it('NewVersionDialog 与 UpdateCheckCard 全部 t() 键在 EN_US_DICT 有英文译文且不含中文', () => {
    const keys = new Set<string>()
    for (const src of [dialogSource, cardSource]) {
      for (const key of tKeysOf(src)) keys.add(key)
    }
    expect(keys.size).toBeGreaterThan(20)
    for (const key of keys) {
      expect(EN_US_DICT[key], `缺少英文词条：${key}`).toBeDefined()
      expect(EN_US_DICT[key], `英文含中文：${key}`).not.toMatch(CJK)
    }
  })

  it('v1.16 关键文案键均有英文译文（发现新版本 / 开始更新 / 稍后 / 在 GitHub 查看 / 前往设置页 / 兜底 / 截断 / 开关确认）', () => {
    for (const key of [
      '发现新版本',
      '新版本',
      '更新说明',
      '当前版本',
      '本次发布未提供更新说明',
      '内容过长，已截断',
      '在 GitHub 查看',
      '开始更新',
      '稍后',
      '前往设置页',
      '需先在设置页开启在线更新',
      '开启后管理员登录时会自动检查一次，也可手动检查'
    ]) {
      expect(EN_US_DICT[key], `缺少英文词条：${key}`).toBeDefined()
      expect(EN_US_DICT[key], `英文含中文：${key}`).not.toMatch(CJK)
    }
  })

  it('readonly 负空间：弹窗仅由登录后自动检查置值（非管理员不调用 update-check，不弹窗）', () => {
    // 仅管理员路径调用 updateCheckRun({ silent: true })；手动检查与写入入口仍受 isAdmin 保护
    expect(storeSource).toContain('if (!useAuthStore().isAdmin) return')
    expect(cardSource).not.toContain('updateCheckRun({ silent: true })')
    expect(cardSource).toContain('<template v-if="authStore.isAdmin">')
    expect(cardSource).toContain('<n-button :disabled="!enabled" :loading="checking" @click="onCheck">')
    expect(dialogSource).not.toContain('updateCheckRun')
  })
})
