/**
 * v0.8.1 B1 面板内在线更新源码断言（PageSpec panel-core v1.14 Card 8 / 关于页更新状态行 / 第 7 节重启等待；
 * api-panel-core.md v3.8 D-P29~D-P34）：
 *   ① api 层：/panel/update 四接口与写接口 POST；versionGet / updateStatus 支持 silent 探测
 *   ② 更新 Card：两个独立开关、检查结果 canDownload →「下载并校验」、在线更新区各行、2s 轮询与清理、
 *      安装 / 回退入口的可用性预判、自动回退失败的页面级 NAlert、只读负空间
 *   ③ 确认框：宽 520px、输入目标版本号强确认（不提供「不再询问」）、PANEL_016~025 分流
 *   ④ 重启等待遮罩：3s 探测 / 150s 超时文案与「重试」/ 版本等于目标整页刷新 / 已回退与回退失败结论
 *   ⑤ 关于页更新状态行 + 「更新设置」链接；App.vue 在 provider 内挂载遮罩
 */
import { describe, expect, it } from 'vitest'
import apiSource from '@/api/panel.ts?raw'
import httpSource from '@/api/http.ts?raw'
import typesSource from '@/types/panel.ts?raw'
import storeSource from '@/stores/panel.ts?raw'
import cardSource from '@/views/panel-core/settings/components/UpdateCheckCard.vue?raw'
import confirmSource from '@/views/panel-core/settings/components/UpdateConfirmModal.vue?raw'
import maskSource from '@/components/UpdateRestartMask.vue?raw'
import aboutSource from '@/views/panel-core/about/index.vue?raw'
import appSource from '@/App.vue?raw'

const EMOJI = /[\u{1F300}-\u{1FAFF}]/u

function templateOf(src: string): string {
  return src.slice(src.indexOf('<template>')).replace(/<!--[\s\S]*?-->/g, '')
}

describe('① api 层', () => {
  it('/panel/update 四接口：status 为 GET，download / install / rollback 为 POST', () => {
    expect(apiSource).toContain("request<PanelUpdateStatusData>('/panel/update/status', { silent: options.silent })")
    const download = apiSource.slice(apiSource.indexOf('export function updateDownload('))
    expect(download).toContain("request<PanelUpdateStatusData>('/panel/update/download', { method: 'POST' })")
    expect(apiSource).toContain("'/panel/update/install', { method: 'POST', body: req }")
    expect(apiSource).toContain("'/panel/update/rollback', { method: 'POST', body: req }")
    expect(apiSource).toContain("request<PanelVersionData>('/panel/system/version', { silent: options.silent })")
    expect(apiSource).toContain('23 Action 与 api-panel-core.md v3.12')
  })

  it('http：silent 选项——业务错误不触发全局提示（重启等待期探测 / 登录后自动检查用；AUTH_001/002 跳登录沿用既有行为）', () => {
    expect(httpSource).toContain('silent?: boolean')
    expect(httpSource).toContain('handleGlobalError(err, options.silentAuth === true, options.silent === true)')
    expect(httpSource).toContain('unwrapEnvelope<T>(res, options.silentAuth === true, options.silent === true)')
    expect(httpSource).toContain('async function unwrapEnvelope<T>(res: Response, silentAuth: boolean, silent = false)')
    expect(httpSource).toContain('if (silent) return')
  })

  it('types：onlineUpdate 开关组、canDownload additive、PANEL_016~025 与页面级文案表（不入拦截器）', () => {
    expect(typesSource).toContain('onlineUpdate?: PanelOnlineUpdateConfig')
    expect(typesSource).toContain('onlineUpdate?: boolean')
    expect(typesSource).toContain('canDownload?: boolean')
    for (const code of ['PANEL_016', 'PANEL_017', 'PANEL_018', 'PANEL_019', 'PANEL_020', 'PANEL_021', 'PANEL_022', 'PANEL_023', 'PANEL_024', 'PANEL_025']) {
      expect(typesSource).toContain(`| '${code}'`)
      expect(typesSource).toContain(`${code}: '`)
    }
    const interceptorTable = typesSource.slice(
      typesSource.indexOf('export const PANEL_ERROR_TEXT'),
      typesSource.indexOf('/** ---- GET /panel/config/detail')
    )
    expect(interceptorTable).not.toContain('PANEL_016')
    expect(typesSource).toContain('export function versionInputMatches(')
    expect(typesSource).toContain('export function updateInstallable(')
    expect(typesSource).toContain('export function updateCanRollback(')
    expect(typesSource).toContain('export function restartProbeOutcome(')
  })
})

describe('② 更新 Card（Card 8）', () => {
  const t = templateOf(cardSource)

  it('标题「更新与升级」；两个相互独立的开关（NPopconfirm 文案逐字）→ configUpdate', () => {
    expect(t).toContain(`t('更新与升级')`)
    expect(cardSource).toContain('configUpdate({ updateCheck: !enabled.value })')
    expect(cardSource).toContain('configUpdate({ onlineUpdate: !onlineEnabled.value })')
    expect(cardSource).toContain(`t('开启后管理员登录时会自动检查一次，也可手动检查')`)
    expect(cardSource).toContain(`t('关闭后完全禁止外呼')`)
    expect(cardSource).toContain(`t('开启后可在面板内下载并安装更新，每次更新都需你手动发起并确认')`)
    expect(cardSource).toContain(`t('关闭后不能在面板内下载、安装或回退更新')`)
    expect(cardSource).toContain(`t('允许面板内在线更新')`)
    expect(cardSource).toContain(`t('开关已保存，变更已记入审计')`)
  })

  it('检查结果：canDownload=true 出现主按钮「下载并校验」；否则灰字提示', () => {
    expect(cardSource).toContain('result.value.canDownload === true')
    expect(cardSource).toContain('result.value.canDownload !== true')
    expect(cardSource).toContain(`t('开启「允许面板内在线更新」后可在此下载并安装')`)
    expect(t).toContain(`{{ t('下载并校验') }}`)
    expect(cardSource).toContain("t('有新版本：{version}'")
  })

  it('在线更新区：环境检查四项 / 当前版本·上一版·更新来源 / 任务状态 / 已下载版本（五项结论 + sha256 复制）/ 最近一次结果', () => {
    expect(t).toContain(`{{ t('在线更新') }}`)
    expect(t).toContain(`{{ t('环境检查') }}`)
    expect(cardSource).toContain("dictItem(PANEL_UPDATE_STATE, status.value.state)")
    expect(cardSource).toContain("t('正在校验')")
    expect(cardSource).toContain("t('版本 {version} 已校验通过，可以安装'")
    expect(cardSource).toContain("t('正在安装并重启面板')")
    expect(cardSource).toContain('updatePreviousText(status.value?.previous)')
    expect(cardSource).toContain('updateDownloadSourceText(status.value?.source?.downloadBaseUrl)')
    expect(cardSource).toContain(`{{ t('已下载的版本') }}`)
    expect(cardSource).toContain('updateCheckLabel(key)')
    expect(cardSource).toContain('copyText(sha)')
    expect(cardSource).toContain('updateLastResultText(status.value?.lastResult, formatDateTime)')
    expect(t).toContain(`{{ t('最近一次结果') }}`)
    expect(t).toContain('<n-progress')
    expect(t).toContain('v-if="staged !== null"')
    // idle 不显示任务状态
    expect(t).toContain(`v-if="stateDict !== null && status.state !== 'idle'"`)
  })

  it('轮询：downloading / verifying / installing 每 2s、页面隐藏暂停、卸载清理；下载同步拒绝 PANEL_017 / 016 分流', () => {
    expect(cardSource).toContain('const POLL_INTERVAL_MS = 2000')
    expect(cardSource).toContain('if (!document.hidden) void panelStore.loadUpdateStatus(true)')
    expect(cardSource).toContain('clearInterval(pollTimer)')
    expect(cardSource).toContain("document.removeEventListener('visibilitychange', onVisibility)")
    expect(cardSource).toContain("err.is('PANEL_017')")
    expect(cardSource).toContain("err.is('PANEL_016')")
    expect(cardSource).toContain('panelStore.setUpdateStatus(await updateDownload())')
  })

  it('安装 / 回退入口的可用性预判；自动回退失败页面级 NAlert；只读负空间', () => {
    expect(cardSource).toContain('const installable = computed(() => updateInstallable(status.value))')
    expect(cardSource).toContain('const canRollback = computed(() => updateCanRollback(status.value))')
    expect(t).toContain(`@click="openConfirm('install')"`)
    expect(t).toContain(`@click="openConfirm('rollback')"`)
    expect(t).toContain('<UpdateConfirmModal v-model:show="confirmOpen" :mode="confirmMode" :status="status"')
    expect(t).toContain('v-if="panelStore.updateRestartFailure !== null"')
    expect(t).toContain('@close="panelStore.setUpdateRestartFailure(null)"')
    expect(t).toContain('<div v-if="authStore.isAdmin" class="actions">')
    expect(t).toContain('<template v-if="authStore.isAdmin">')
    // 负空间：不出现 class="hint"（prefsWiring 既有约束），不用原生 alert / confirm
    expect(cardSource).not.toContain('class="hint"')
    expect(cardSource).not.toContain('window.alert')
    expect(cardSource).not.toContain('window.confirm')
    expect(t).not.toMatch(EMOJI)
  })
})

describe('③ 安装 / 回退强确认框', () => {
  const t = templateOf(confirmSource)

  it('宽 520px；输入目标版本号（可带前导 v）不一致时禁用；不提供「不再询问」', () => {
    expect(confirmSource).toContain('style="width: 520px"')
    expect(confirmSource).toContain('versionInputMatches(versionInput.value, target.value)')
    expect(t).toContain(':disabled="!matched || envProblems.length > 0"')
    expect(t).not.toContain('不再询问')
    expect(confirmSource).toContain("t('安装并重启 — {version}'")
    expect(confirmSource).toContain("t('回退到上一版 — {version}'")
    expect(confirmSource).toContain("t('输入版本号 {version}'")
    expect(confirmSource).toContain("t('目标版本号')")
  })

  it('提交 install / rollback {version} → 成功进入重启等待；PANEL_016~025 分流齐全', () => {
    expect(confirmSource).toContain('updateInstall({ version: versionInput.value.trim() })')
    expect(confirmSource).toContain('updateRollback({ version: versionInput.value.trim() })')
    expect(confirmSource).toContain('panelStore.beginRestartWait(res.toVersion, props.mode)')
    for (const code of ['PANEL_022', 'PANEL_021', 'PANEL_025', 'PANEL_018', 'PANEL_023', 'PANEL_017', 'PANEL_024', 'PANEL_016']) {
      expect(confirmSource).toContain(`case '${code}':`)
    }
    expect(confirmSource).toContain("t('面板程序替换失败，已恢复原状，面板继续以当前版本运行：{reason}'")
    expect(confirmSource).toContain('panelDataEnvProblems(err.data)')
    expect(confirmSource).toContain('updateMigrationsText(panelDataMigrations(err.data))')
    expect(confirmSource).toContain(`'当前版本 {from} → 目标版本 {to}。提交后约 5 秒内面板自动重启，页面会短暂无法访问；新版本未能启动时自动回退到当前版本。'`)
    expect(confirmSource).toContain(`'回退后数据保持现状、不降级。提交后约 5 秒内面板自动重启；未能启动时自动换回当前版本。'`)
  })
})

describe('④ 重启等待遮罩', () => {
  const t = templateOf(maskSource)

  it('3s 静默探测 versionGet；版本等于目标 → toast + 整页刷新；150 秒超时文案与「重试」', () => {
    expect(maskSource).toContain('const PROBE_INTERVAL_MS = 3000')
    expect(maskSource).toContain('const RESTART_TIMEOUT_MS = 150_000')
    expect(maskSource).toContain('versionGet({ silent: true })')
    expect(maskSource).toContain('updateStatus({ silent: true })')
    expect(maskSource).toContain('window.location.reload()')
    expect(maskSource).toContain(`t('正在重启面板，稍后将自动恢复')`)
    expect(maskSource).toContain('t(\'面板重启耗时较长，请在服务器终端执行 `systemctl status dougong` 检查\')')
    expect(t).toContain(`{{ t('重试') }}`)
    expect(maskSource).toContain(`t('已更新到 {version}'`)
    expect(maskSource).toContain(`t('已回退到 {version}'`)
    expect(maskSource).toContain(`t('新版本 {toVersion} 未能启动，已回退到 {fromVersion}'`)
    expect(maskSource).toContain(`t('自动回退也未成功，请在服务器终端重新运行安装脚本')`)
    expect(maskSource).toContain('restartProbeOutcome(version, store.restartTarget, null)')
    expect(maskSource).toContain('store.endRestartWait()')
    expect(maskSource).toContain('store.setUpdateRestartFailure(')
  })

  it('App.vue：遮罩挂在 message provider 内（需要 useMessage）', () => {
    const t = templateOf(appSource)
    const providerAt = t.indexOf('<n-message-provider>')
    const maskAt = t.indexOf('<UpdateRestartMask />')
    expect(providerAt).toBeGreaterThan(-1)
    expect(maskAt).toBeGreaterThan(providerAt)
    expect(maskAt).toBeLessThan(t.indexOf('</n-message-provider>'))
    expect(appSource).toContain("import UpdateRestartMask from '@/components/UpdateRestartMask.vue'")
  })

  it('store：restartMask / restartTarget / restartKind / updateRestartFailure 与 loadUpdateStatus(silent)', () => {
    expect(storeSource).toContain('async function loadUpdateStatus(silent = false): Promise<void>')
    expect(storeSource).toContain("fetchUpdateStatus(silent ? { silent: true } : {})")
    expect(storeSource).toContain('function beginRestartWait(target: string, kind: RestartWaitKind): void')
    expect(storeSource).toContain('function endRestartWait(): void')
    expect(storeSource).toContain('function setUpdateStatus(data: PanelUpdateStatusData): void')
  })
})

describe('⑤ 关于页更新状态行', () => {
  it('另拉 updateStatus 一次；仅自动回退 / 回退失败呈现；链接「更新设置」→ /settings；无操作按钮', () => {
    const t = templateOf(aboutSource)
    expect(aboutSource).toContain('updateStatus()')
    expect(aboutSource).toContain('aboutUpdateStatusText(lastUpdateResult.value)')
    expect(t).toContain(`{{ t('更新状态') }}`)
    expect(t).toContain('to="/settings"')
    expect(t).toContain(`{{ t('更新设置') }}`)
    expect(aboutSource).not.toContain('updateInstall(')
    expect(aboutSource).not.toContain('updateDownload(')
    expect(aboutSource).not.toContain('updateRollback(')
  })
})
