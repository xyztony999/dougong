/**
 * 在线更新纯函数测试（v0.8.1 B1，api-panel-core.md v3.8 D-P29~D-P34；PageSpec panel-core v1.14 Card 8）：
 * 版本号强确认比对 / 按钮可用性预判（下载 / 安装 / 回退）/ 失败态与最近结果文案 / 重启等待探测结论 /
 * PANEL_021·024·025 响应 data 收窄，以及新增错误码文案的 i18n。
 */
import { afterEach, describe, expect, it } from 'vitest'
import { resetLang, setLang } from '@/i18n'
import {
  PANEL_UPDATE_ERROR_TEXT,
  aboutUpdateStatusText,
  normalizeVersionInput,
  panelDataEnvProblems,
  panelDataMigrations,
  panelDataReason,
  restartProbeOutcome,
  updateCanDownload,
  updateCanRollback,
  updateCheckLabel,
  updateDownloadSourceText,
  updateEnvItemLabel,
  updateEnvProblems,
  updateFailureText,
  updateInstallable,
  updateLastResultText,
  updateMigrationsText,
  updatePreviousText,
  updateTaskActive,
  versionInputMatches
} from '@/types/panel'
import type { PanelUpdateStatusData } from '@/types/panel'

const identity = (s: string): string => s

const CHECKS_OK = { sha256: true, sigstore: true, package: true, executable: true, rollbackSafe: true }

function status(over: Partial<PanelUpdateStatusData>): PanelUpdateStatusData {
  return {
    onlineUpdate: { enabled: true, effectMode: 'immediate' },
    currentVersion: '0.8.0',
    state: 'idle',
    progress: null,
    error: null,
    migrations: null,
    staged: null,
    previous: { version: '0.7.9', available: true, reason: null },
    envCheck: {
      supported: true,
      items: [
        { key: 'linux', ok: true, reason: null },
        { key: 'systemd', ok: true, reason: null },
        { key: 'writable', ok: true, reason: null },
        { key: 'binaryPath', ok: true, reason: null }
      ]
    },
    source: { apiBaseUrl: 'https://api.example.com', downloadBaseUrl: '' },
    lastResult: null,
    ...over
  }
}

const READY = status({
  state: 'ready',
  staged: { version: '0.8.1', sizeBytes: 1024, sha256: 'abc', verifiedAt: '2026-12-21T00:00:00Z', checks: CHECKS_OK }
})

afterEach(() => {
  resetLang()
})

describe('版本号强确认（api D-P32：忽略首尾空白与前导 v）', () => {
  it('normalizeVersionInput / versionInputMatches', () => {
    expect(normalizeVersionInput('  v0.8.1 ')).toBe('0.8.1')
    expect(normalizeVersionInput('V1.2.3')).toBe('1.2.3')
    expect(normalizeVersionInput('1.2.3')).toBe('1.2.3')
    expect(normalizeVersionInput('vv')).toBe('v')
    expect(versionInputMatches(' v0.8.1 ', '0.8.1')).toBe(true)
    expect(versionInputMatches('0.8.1', 'v0.8.1')).toBe(true)
    expect(versionInputMatches('0.8.1', '0.8.2')).toBe(false)
    expect(versionInputMatches('', '0.8.1')).toBe(false)
    expect(versionInputMatches('   ', '0.8.1')).toBe(false)
    expect(versionInputMatches('0.8.1', null)).toBe(false)
    expect(versionInputMatches('0.8.1', undefined)).toBe(false)
  })
})

describe('按钮可用性预判（PageSpec Card 8 按钮与交互流；服务端为权威）', () => {
  it('updateCanDownload：idle / failed / ready 可发起或重新下载，进行中不可', () => {
    expect(updateCanDownload('idle')).toBe(true)
    expect(updateCanDownload('failed')).toBe(true)
    expect(updateCanDownload('ready')).toBe(true)
    expect(updateCanDownload('downloading')).toBe(false)
    expect(updateCanDownload('verifying')).toBe(false)
    expect(updateCanDownload('installing')).toBe(false)
    expect(updateCanDownload(undefined)).toBe(false)
    expect(updateTaskActive('downloading')).toBe(true)
    expect(updateTaskActive('verifying')).toBe(true)
    expect(updateTaskActive('installing')).toBe(true)
    expect(updateTaskActive('ready')).toBe(false)
  })

  it('updateInstallable：ready + 五项结论全 true + 环境预检通过', () => {
    expect(updateInstallable(READY)).toBe(true)
    expect(updateInstallable(status({ state: 'idle', staged: READY.staged }))).toBe(false)
    expect(
      updateInstallable(status({ ...READY, staged: { ...(READY.staged as NonNullable<typeof READY.staged>), checks: { ...CHECKS_OK, sigstore: false } } }))
    ).toBe(false)
    expect(
      updateInstallable(
        status({ ...READY, envCheck: { supported: false, items: [{ key: 'systemd', ok: false, reason: 'no unit' }] } })
      )
    ).toBe(false)
    expect(updateInstallable(null)).toBe(false)
    expect(updateInstallable(undefined)).toBe(false)
  })

  it('updateCanRollback：上一版可用 + 无进行中任务 + 环境预检通过', () => {
    expect(updateCanRollback(status({}))).toBe(true)
    expect(updateCanRollback(status({ state: 'failed' }))).toBe(true)
    expect(updateCanRollback(status({ state: 'ready' }))).toBe(false)
    expect(updateCanRollback(status({ state: 'downloading' }))).toBe(false)
    expect(
      updateCanRollback(status({ previous: { version: '0.7.9', available: false, reason: 'used by auto rollback' } }))
    ).toBe(false)
    expect(updateCanRollback(status({ previous: null }))).toBe(false)
    expect(
      updateCanRollback(
        status({ envCheck: { supported: false, items: [{ key: 'linux', ok: false, reason: 'windows' }] } })
      )
    ).toBe(false)
  })
})

describe('在线更新区文案（Card 8 各行）', () => {
  it('失败态：优先 status.error.reason，缺失按 code 取固定文案；非 failed → null', () => {
    expect(
      updateFailureText(status({ state: 'failed', error: { stage: 'download', code: 'PANEL_020', reason: '发布源不可达' } }))
    ).toBe('发布源不可达')
    expect(updateFailureText(status({ state: 'failed', error: { stage: 'sigstore', code: 'PANEL_019', reason: '' } }))).toBe(
      '安装包校验未通过'
    )
    expect(updateFailureText(status({ state: 'failed', error: null }))).toBe('更新失败')
    expect(updateFailureText(status({}))).toBeNull()
    expect(updateFailureText(null)).toBeNull()
  })

  it('上一版 / 更新来源 / 环境项与校验项显示名 / 迁移清单', () => {
    expect(updatePreviousText(null)).toBe('没有上一版')
    expect(updatePreviousText(undefined)).toBe('没有上一版')
    expect(updatePreviousText({ version: '0.7.9', available: false, reason: null })).toBe(
      '上一版 0.7.9（已用掉，不可再回退）'
    )
    expect(updatePreviousText({ version: '0.7.9', available: true, reason: null })).toBe('上一版 0.7.9，可回退')
    expect(updateDownloadSourceText('')).toBe('发布页默认地址')
    expect(updateDownloadSourceText(null)).toBe('发布页默认地址')
    expect(updateDownloadSourceText('https://mirror.example.com/dougong')).toBe('https://mirror.example.com/dougong')
    expect(['linux', 'systemd', 'writable', 'binaryPath', 'other'].map(updateEnvItemLabel)).toEqual([
      'Linux',
      '面板服务由 systemd 托管',
      '安装位置可写',
      '面板程序路径可定位',
      'other'
    ])
    expect((['sha256', 'sigstore', 'package', 'executable', 'rollbackSafe'] as const).map(updateCheckLabel)).toEqual([
      'SHA-256 校验',
      '签名验证',
      '包结构',
      '可运行检查',
      '数据库变更可回退'
    ])
    expect(updateMigrationsText([{ id: '040', kind: 'drop_column' }, { id: '041', kind: '' }])).toEqual([
      '040（drop_column）',
      '041'
    ])
    expect(updateMigrationsText(null)).toEqual([])
    // 环境不满足项（PANEL_021 前端预判）
    expect(
      updateEnvProblems({
        supported: false,
        items: [
          { key: 'linux', ok: true, reason: null },
          { key: 'systemd', ok: false, reason: 'dougong.service not found' },
          { key: 'writable', ok: false, reason: null }
        ]
      })
    ).toEqual([
      { key: 'systemd', label: '面板服务由 systemd 托管', reason: 'dougong.service not found' },
      { key: 'writable', label: '安装位置可写', reason: null }
    ])
    expect(updateEnvProblems(undefined)).toEqual([])
  })

  it('最近一次结果三态 + 无记录', () => {
    expect(updateLastResultText(null, identity)).toEqual({ tone: 'default', text: '尚无更新记录' })
    expect(
      updateLastResultText(
        { outcome: 'success', fromVersion: '0.8.0', toVersion: '0.8.1', at: '12-21 10:00', reason: null },
        identity
      )
    ).toEqual({ tone: 'success', text: '12-21 10:00 已更新到 0.8.1' })
    expect(
      updateLastResultText(
        { outcome: 'rolled_back', fromVersion: '0.8.0', toVersion: '0.8.1', at: '12-21 10:00', reason: null },
        identity
      )
    ).toEqual({ tone: 'warning', text: '12-21 10:00 更新到 0.8.1 后未能启动，已自动回退到 0.8.0' })
    expect(
      updateLastResultText(
        { outcome: 'failed', fromVersion: '0.8.0', toVersion: '0.8.1', at: '12-21 10:00', reason: 'guard lost' },
        identity
      )
    ).toEqual({
      tone: 'error',
      text: '12-21 10:00 更新到 0.8.1 后未能启动，自动回退也未成功：guard lost。请在服务器终端重新运行安装脚本'
    })
  })

  it('关于页更新状态行：仅 rolled_back / failed 呈现', () => {
    expect(aboutUpdateStatusText(null)).toBeNull()
    expect(aboutUpdateStatusText(undefined)).toBeNull()
    expect(
      aboutUpdateStatusText({ outcome: 'success', fromVersion: 'a', toVersion: 'b', at: '', reason: null })
    ).toBeNull()
    expect(
      aboutUpdateStatusText({ outcome: 'rolled_back', fromVersion: '0.8.0', toVersion: '0.8.1', at: '', reason: null })
    ).toEqual({ tone: 'warning', text: '上次更新到 0.8.1 未能启动，已自动回退到 0.8.0' })
    expect(
      aboutUpdateStatusText({ outcome: 'failed', fromVersion: '0.8.0', toVersion: '0.8.1', at: '', reason: 'guard lost' })
    ).toEqual({ tone: 'error', text: '上次更新失败：guard lost' })
  })
})

describe('重启等待探测结论（PageSpec Card 8 重启等待遮罩）', () => {
  const rolledBack = {
    outcome: 'rolled_back' as const,
    fromVersion: '0.8.0',
    toVersion: '0.8.1',
    at: '',
    reason: null
  }

  it('探测版本等于目标（可带前导 v）→ done', () => {
    expect(restartProbeOutcome('0.8.1', '0.8.1', null)).toBe('done')
    expect(restartProbeOutcome('v0.8.1', '0.8.1', rolledBack)).toBe('done')
  })

  it('版本未变：rolled_back / failed（且目标版本一致）→ 对应结论；无记录或别的任务 → waiting', () => {
    expect(restartProbeOutcome(null, '0.8.1', rolledBack)).toBe('rolled_back')
    expect(restartProbeOutcome('0.8.0', '0.8.1', rolledBack)).toBe('rolled_back')
    expect(
      restartProbeOutcome('0.8.0', '0.8.1', { ...rolledBack, outcome: 'failed', reason: 'x' })
    ).toBe('failed')
    expect(restartProbeOutcome('0.8.0', '0.8.1', null)).toBe('waiting')
    expect(restartProbeOutcome('0.8.0', '0.8.1', { ...rolledBack, toVersion: '0.9.0' })).toBe('waiting')
    expect(
      restartProbeOutcome('0.8.0', '0.8.1', { ...rolledBack, outcome: 'success' })
    ).toBe('waiting')
  })
})

describe('PANEL_021 / 024 / 025 响应 data 收窄', () => {
  it('panelDataReason：非空字符串才返回', () => {
    expect(panelDataReason({ reason: '磁盘空间不足' })).toBe('磁盘空间不足')
    expect(panelDataReason({ reason: '' })).toBeNull()
    expect(panelDataReason({})).toBeNull()
    expect(panelDataReason(null)).toBeNull()
  })

  it('panelDataMigrations：仅保留 id 为字符串的条目', () => {
    expect(
      panelDataMigrations({
        version: '0.8.1',
        migrations: [{ id: '040', kind: 'rebuild_table' }, { kind: 'x' }, 'junk']
      })
    ).toEqual([{ id: '040', kind: 'rebuild_table' }])
    expect(panelDataMigrations({ migrations: 'nope' })).toEqual([])
    expect(panelDataMigrations(null)).toEqual([])
  })

  it('panelDataEnvProblems：仅 ok=false 的条目，带显示名与原因', () => {
    expect(
      panelDataEnvProblems({
        items: [
          { key: 'linux', ok: true, reason: null },
          { key: 'systemd', ok: false, reason: 'dougong.service not found' },
          { key: 'writable', ok: false, reason: null }
        ]
      })
    ).toEqual([
      { key: 'systemd', label: '面板服务由 systemd 托管', reason: 'dougong.service not found' },
      { key: 'writable', label: '安装位置可写', reason: null }
    ])
    expect(panelDataEnvProblems({})).toEqual([])
  })
})

describe('PANEL_016~025 文案 i18n（页面级分流，不入拦截器）', () => {
  it('十个错误码文案齐全，切英文后取英文', () => {
    const codes = ['PANEL_016', 'PANEL_017', 'PANEL_018', 'PANEL_019', 'PANEL_020', 'PANEL_021', 'PANEL_022', 'PANEL_023', 'PANEL_024', 'PANEL_025']
    for (const c of codes) expect(PANEL_UPDATE_ERROR_TEXT[c]).toBeTruthy()
    expect(PANEL_UPDATE_ERROR_TEXT.PANEL_022).toBe('输入的版本号不一致，请核对后重新输入')
    expect(PANEL_UPDATE_ERROR_TEXT.PANEL_025).toBe(
      '该版本的数据库变更不能在面板内回退，请在服务器终端执行安装脚本升级'
    )
    setLang('en-US')
    expect(PANEL_UPDATE_ERROR_TEXT.PANEL_017).toBe('An update task is already running. Wait for it to finish')
    expect(PANEL_UPDATE_ERROR_TEXT.PANEL_022).toBe(
      'The version you entered does not match. Check it and try again'
    )
    expect(updatePreviousText(null)).toBe('No previous version')
    expect(updateLastResultText(null, identity).text).toBe('No updates yet')
    expect(aboutUpdateStatusText({ outcome: 'failed', fromVersion: 'a', toVersion: 'b', at: '', reason: 'x' })?.text).toBe(
      'The last update failed: x'
    )
  })
})
