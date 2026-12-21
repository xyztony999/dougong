/**
 * v0.8.1 B2 env-mgmt PHP 多版本并存（PageSpec env-mgmt v1.9 4.2.11；api v1.11）测试：
 *   ① api 层 3 个新 Action（/env/php/*）+ 既有接口 phpVersion 可选参数
 *   ② 类型层：EnvPhpVersionItem / EnvPhpVersionsData / EnvProfileData 扩展 / EnvTaskItem.targetVersion
 *   ③ 设置页：第六页签（仅 php_fpm）、多版本切换器（已装 ≥2；默认版本置顶；三页签 + 头部）与
 *      phpVersion 寻址（profile/config-file/save/settings/service/packages）
 *   ④ PHP 版本页签：清单列 / 操作列分流 / 安装无确认弹层 / 卸载强确认 NModal（ENV_015 三分支、
 *      弹层不关闭不刷新）/ 5s 轮询终态即停 / 终态重拉
 *   ⑤ 任务 Drawer「目标版本」列
 *   ⑥ 只读负空间：切换器只读可用；安装/升级/卸载按钮与确认弹层不渲染
 *   ⑦ 中英文文案键齐备、无 fetch/storage/裸 any
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import apiSource from '@/api/env.ts?raw'
import typesSource from '@/types/env.ts?raw'
import detailSource from '../detail.vue?raw'
import paneSource from '../components/EnvPhpVersionsPane.vue?raw'
import packagePaneSource from '../components/EnvPackagePane.vue?raw'
import columnsSource from '../taskColumns.ts?raw'
import { EN_US_DICT } from '@/i18n/locales/en-US'
import {
  envPhpInstall,
  envPhpUninstall,
  envPhpVersions,
  envProfile,
  envServiceOp
} from '@/api/env'

function templateOf(src: string): string {
  return src.slice(src.indexOf('<template>')).replace(/<!--[\s\S]*?-->/g, '')
}

function fnBody(src: string, marker: string): string {
  const start = src.indexOf(marker)
  expect(start, `缺少 ${marker}`).toBeGreaterThan(-1)
  const rest = src.slice(start + marker.length)
  const next = rest.search(/\n(?:export\s+)?(?:async\s+)?function\s|\n<\/script>/)
  return next === -1 ? src.slice(start) : src.slice(start, start + marker.length + next)
}

const detailTemplate = templateOf(detailSource)
const paneTemplate = templateOf(paneSource)

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe('① api 层（/env/php 3 接口 + phpVersion 可选参数）', () => {
  it('envPhpVersions / envPhpInstall / envPhpUninstall 路径与方法', () => {
    expect(fnBody(apiSource, 'export function envPhpVersions')).toContain("'/env/php/versions'")
    expect(fnBody(apiSource, 'export function envPhpVersions')).not.toContain("method: 'POST'")
    const install = fnBody(apiSource, 'export function envPhpInstall')
    expect(install).toContain("'/env/php/install'")
    expect(install).toContain("method: 'POST'")
    expect(install).toContain('body: { phpVersion }')
    const uninstall = fnBody(apiSource, 'export function envPhpUninstall')
    expect(uninstall).toContain("'/env/php/uninstall'")
    expect(uninstall).toContain("method: 'POST'")
    expect(uninstall).toContain('body: { phpVersion }')
  })

  it('既有接口带可选 phpVersion：profile / config-file / save / settings / service / package*', () => {
    expect(fnBody(apiSource, 'export function envProfile')).toContain('query: { envType, phpVersion }')
    expect(fnBody(apiSource, 'export function envConfigFile')).toContain('query: { envType, fileId, phpVersion }')
    expect(fnBody(apiSource, 'export function envSaveConfigFile')).toContain(
      'body: { envType, fileId, content, phpVersion }'
    )
    expect(fnBody(apiSource, 'export function envSaveSettings')).toContain(
      'body: { envType, values, phpVersion }'
    )
    expect(fnBody(apiSource, 'export function envServiceOp')).toContain('body: { envType, phpVersion }')
    expect(fnBody(apiSource, 'export function envPackageList')).toContain(
      'query: { envType, manager, phpVersion }'
    )
    expect(fnBody(apiSource, 'export function envPackageVersions')).toContain(
      'query: { envType, manager, packageName, phpVersion }'
    )
    expect(fnBody(apiSource, 'export function envPackageInstall')).toContain('phpVersion: opts.phpVersion')
    expect(fnBody(apiSource, 'export function envPackageUpgrade')).toContain(
      'body: { envType, manager, packageName, phpVersion }'
    )
    expect(fnBody(apiSource, 'export function envPackageUninstall')).toContain(
      'body: { envType, manager, packageNames, phpVersion }'
    )
  })

  it('运行时：PHP 版本接口与按版本寻址查询参数正确', async () => {
    const calls: Array<{ url: string; method: string; body: unknown }> = []
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init?: RequestInit) => {
        calls.push({
          url: String(url),
          method: init?.method ?? 'GET',
          body: init?.body === undefined ? undefined : JSON.parse(String(init.body))
        })
        return new Response(JSON.stringify({ code: 0, message: '', data: {} }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' }
        })
      })
    )
    await envPhpVersions()
    await envPhpInstall('8.3')
    await envPhpUninstall('8.1')
    await envProfile('php_fpm', '8.3')
    await envServiceOp('restart', 'php_fpm', '8.3')
    expect(calls.map((c) => c.url)).toEqual([
      '/env/php/versions',
      '/env/php/install',
      '/env/php/uninstall',
      '/env/env/profile?envType=php_fpm&phpVersion=8.3',
      '/env/service/restart'
    ])
    expect(calls.map((c) => c.method)).toEqual(['GET', 'POST', 'POST', 'GET', 'POST'])
    expect(calls[1].body).toEqual({ phpVersion: '8.3' })
    expect(calls[2].body).toEqual({ phpVersion: '8.1' })
    expect(calls[4].body).toEqual({ envType: 'php_fpm', phpVersion: '8.3' })
  })
})

describe('② 类型层（v1.11 字段如实）', () => {
  it('EnvPhpVersionItem / EnvPhpVersionsData / profile 扩展 / task.targetVersion', () => {
    for (const field of [
      'installed: boolean | null',
      'inTrack: boolean',
      'installable: boolean',
      'installBlock: PhpVersionInstallBlock',
      'serviceRunning: boolean | null',
      'serviceEnabled: boolean | null',
      'isDefault: boolean',
      'inUseBySites: boolean | null',
      'runningTaskId: number | null'
    ]) {
      expect(typesSource, field).toContain(field)
    }
    expect(typesSource).toMatch(/export interface EnvPhpVersionsData \{[\s\S]*?supported: boolean[\s\S]*?versions: EnvPhpVersionItem\[\][\s\S]*?\n\}/)
    expect(typesSource).toMatch(/export interface EnvProfileData \{[\s\S]*?phpVersion: string \| null[\s\S]*?phpVersions: EnvPhpVersionRef\[\][\s\S]*?defaultPhpVersion: string \| null[\s\S]*?multiVersionSupported: boolean[\s\S]*?\n\}/)
    expect(typesSource).toMatch(/export interface EnvTaskItem \{[\s\S]*?targetVersion: string \| null[\s\S]*?\n\}/)
    expect(typesSource).toMatch(/export interface EnvItem \{[\s\S]*?phpVersions\?: string\[\] \| null[\s\S]*?defaultPhpVersion\?: string \| null[\s\S]*?multiVersionSupported\?: boolean \| null[\s\S]*?\n\}/)
  })
})

describe('③ 环境设置页：PHP 版本页签与多版本切换器', () => {
  it('tab 联合含 php-versions；仅 php_fpm 渲染第六页签（懒挂载）', () => {
    expect(detailSource).toContain(
      "ref<'service' | 'settings' | 'files' | 'versions' | 'packages' | 'php-versions'>('service')"
    )
    expect(detailSource).toContain("import EnvPhpVersionsPane from './components/EnvPhpVersionsPane.vue'")
    expect(detailTemplate).toMatch(
      /v-if="envType === 'php_fpm'"\s+name="php-versions"\s+:tab="t\('PHP 版本'\)"\s+display-directive="show:lazy"/
    )
    expect(detailTemplate).toContain('<env-php-versions-pane')
    expect(detailTemplate).toContain('@view-task="(id: number) => openTaskDrawer(\'env\', id)"')
    expect(detailTemplate).toContain('@changed="onPhpVersionsChanged"')
    const changed = fnBody(detailSource, 'function onPhpVersionsChanged')
    expect(changed).toContain('loadProfile()')
    expect(changed).toContain('store.loadList()')
  })

  it('多版本切换器条件：php_fpm 且已装 ≥2；默认版本标注；缺省=默认版本', () => {
    const sw = fnBody(detailSource, 'const versionSwitcherVisible')
    expect(sw).toContain("envType.value === 'php_fpm'")
    expect(sw).toContain('installedPhpVersions.value.length >= 2')
    expect(detailSource).toContain('.filter((v) => v.installed)')
    expect(detailSource).toContain("t('{version}（默认）', { version: v.version })")
    const profileFn = fnBody(detailSource, 'async function loadProfile')
    expect(profileFn).toContain('envProfile(envType.value, phpVersionParam())')
    expect(profileFn).toContain('data.phpVersion ?? data.defaultPhpVersion ?? installed[0] ?? null')
  })

  it('切换器置于头部（两角色）与「常用配置 / 配置文件 / 包与扩展」三页签顶部', () => {
    expect(detailTemplate).toContain('<div v-if="versionSwitcherVisible" class="ver-switch ver-switch--head">')
    const headIdx = detailTemplate.indexOf('ver-switch--head')
    expect(detailTemplate.slice(headIdx - 200, headIdx + 200)).not.toContain('authStore.isAdmin')
    expect(detailTemplate.match(/class="ver-switch-bar"/g)?.length).toBe(3)
    // 三处切换器都绑定同一 onPhpVersionChange
    expect(detailTemplate.match(/@update:value="onPhpVersionChange"/g)?.length).toBe(4)
    const change = fnBody(detailSource, 'async function onPhpVersionChange')
    expect(change).toContain('loadProfile()')
    expect(change).toContain("if (tab.value === 'files') await loadFile()")
    // 版本 / PHP 版本页签不受切换器影响（不传 phpVersion）
    expect(fnBody(detailSource, 'async function loadVersions')).not.toContain('phpVersionParam')
  })

  it('phpVersion 寻址贯通：配置文件 / 保存 / 常用配置 / 服务操作 / 包页签', () => {
    expect(fnBody(detailSource, 'async function loadFile')).toContain(
      'envConfigFile(envType.value, fileId.value, phpVersionParam())'
    )
    expect(detailSource).toContain('envSaveSettings(envType.value, values, phpVersionParam())')
    expect(detailSource).toContain('phpVersionParam()\n    )')
    expect(detailSource).toContain('envServiceOp(op, envType.value, phpVersionParam())')
    expect(detailSource).toContain("envServiceOp('restart', envType.value, phpVersionParam())")
    expect(detailTemplate).toContain(':php-version="envType === \'php_fpm\' ? selectedPhpVersion : null"')
    // 包页签消费 phpVersion 并重拉
    expect(packagePaneSource).toContain('phpVersion?: string | null')
    expect(packagePaneSource).toContain('phpVersionParam.value')
    expect(packagePaneSource).toContain('() => props.phpVersion')
    expect(packagePaneSource).toContain('envPackageList(\n      props.envType')
  })
})

describe('④ PHP 版本页签（EnvPhpVersionsPane）', () => {
  it('数据源 envPhpVersions / envPhpInstall / envPhpUninstall；挂载加载与卸载清理', () => {
    expect(paneSource).toContain('envPhpVersions()')
    expect(paneSource).toContain('envPhpInstall(row.version)')
    expect(paneSource).toContain('envPhpUninstall(row.version)')
    expect(paneSource).toContain('onMounted(() => {\n  void loadVersions()\n})')
    expect(paneSource).toContain('onUnmounted(() => {\n  stopPoll()\n})')
  })

  it('顶部提示：supported=false 信息提示；通道不可用 warning（ENV_001 同文案）', () => {
    expect(paneTemplate).toContain('data.supported === false')
    expect(paneTemplate).toContain("t('该系统暂不支持多版本 PHP，面板将使用发行版自带 PHP-FPM')")
    expect(paneTemplate).toContain('data.channel.available === false')
    expect(paneTemplate).toContain("t('包管理器不可用（未检出 apt/dnf/yum）——无法安装/卸载')")
  })

  it('版本表列：版本（非面板轨道 / 默认）/ 状态三态 / 服务 / 使用情况三态 / 操作', () => {
    for (const title of ['版本', '状态', '服务', '使用情况', '操作']) {
      expect(paneSource).toContain(`title: t('${title}')`)
    }
    expect(paneSource).toContain("t('非面板轨道')")
    expect(paneSource).toContain("t('默认')")
    expect(paneSource).toContain("t('已安装')")
    expect(paneSource).toContain("t('未安装')")
    expect(paneSource).toContain("t('探测不可用')")
    expect(paneSource).toContain("t('有站点在用')")
    expect(paneSource).toContain("t('未被站点使用')")
    expect(paneSource).toContain("t('使用情况未知')")
    expect(paneSource).toContain('row.inUseBySites === true')
    expect(paneSource).toContain('row.inUseBySites === false')
  })

  it('安装 / 升级无确认弹层（点击即发起）；按钮受 admin + 在途互斥 + installBlock 控制', () => {
    expect(paneSource).toContain('onClick: () => void onInstall(row)')
    expect(paneSource).not.toContain('NPopconfirm')
    expect(paneSource).toContain("if (!row.installable && row.installed !== true) return")
    expect(paneSource).toContain("t('非面板轨道，不支持安装')")
    expect(paneSource).toContain("t('该环境已有任务进行中')")
    expect(paneSource).toContain('anyRunning.value')
    expect(paneSource).toContain('row.inTrack')
    expect(paneSource).toContain("t('已发起安装 PHP {version}', { version: row.version })")
    expect(paneSource).toContain("t('已发起升级 PHP {version}', { version: row.version })")
  })

  it('卸载强确认 NModal：两段警示 + 服务运行提示 + 确认按钮；ENV_015 三分支弹层内呈现且不关闭', () => {
    expect(paneTemplate).toContain(':mask-closable="false"')
    expect(paneTemplate).toContain('将卸载 PHP {version} 及其已安装的扩展包，卸载后不可恢复；该版本的配置文件（pool.d）保留在服务器上')
    expect(paneTemplate).toContain("t('该版本上的站点服务将立即中断')")
    expect(paneTemplate).toContain("t('卸载 PHP {version}', { version: uninstallRow?.version ?? '' })")
    expect(paneSource).toContain('e.is(\'ENV_015\')')
    expect(paneSource).toContain("reason === 'in_use'")
    expect(paneSource).toContain("reason === 'usage_unknown'")
    expect(paneSource).toContain("reason === 'last_installed'")
    expect(paneTemplate).toContain('以下站点仍在使用 PHP {version}，请先切换这些站点的 PHP 版本：{sites}')
    expect(paneTemplate).toContain('<router-link to="/sites">{{ t(\'到网站管理切换这些站点的 PHP 版本\') }}</router-link>')
    expect(paneTemplate).toContain('暂时无法确认该版本是否仍被站点使用，请稍后重试或到网站管理确认')
    expect(paneTemplate).toContain('至少保留一个 PHP 版本；如需移除 PHP-FPM 请使用环境卸载')
    // ENV_015 分支直接 return：不关闭弹层、不刷新清单
    const confirm = paneSource.slice(paneSource.indexOf('async function confirmUninstall'))
    const guardSeg = confirm.slice(confirm.indexOf("if (e.is('ENV_015'))"), confirm.indexOf("if (e.is('ENV_003'))"))
    expect(guardSeg).toContain('return')
    expect(guardSeg).not.toContain('uninstallRow.value = null')
    expect(guardSeg).not.toContain('loadVersions()')
  })

  it('在途任务横幅 + 5s 轮询终态即停 + 目标版本匹配 + 终态重拉 / emit changed', () => {
    expect(paneTemplate).toContain("t('PHP {version}：{action} {status}'")
    expect(paneTemplate).toContain('runningBanner')
    expect(paneSource).toContain('envTaskDetail(taskId)')
    expect(paneSource).toContain('setInterval(')
    expect(paneSource).toContain('}, 5000)')
    expect(paneSource).toContain('stopPoll()')
    expect(paneSource).toContain("emit('changed')")
    expect(paneSource).toContain('detail.targetVersion')
    expect(paneSource).toContain('isTargetRow')
  })

  it('只读负空间：不渲染安装 / 升级 / 卸载按钮与确认弹层触发入口', () => {
    const guardIdx = paneSource.indexOf("if (!authStore.isAdmin) return '—'")
    expect(guardIdx).toBeGreaterThan(-1)
    expect(paneSource.indexOf("t('安装')")).toBeGreaterThan(guardIdx)
    expect(paneSource.indexOf("t('升级')")).toBeGreaterThan(guardIdx)
    expect(paneSource.indexOf("t('卸载')")).toBeGreaterThan(guardIdx)
    // 查看任务两角色可用（在 admin 守卫之前）
    expect(paneSource.indexOf("t('查看任务')")).toBeLessThan(guardIdx)
    expect(paneSource).toContain('if (!authStore.isAdmin || actingVersion.value !== null || anyRunning.value) return')
  })
})

describe('⑤ 任务 Drawer「目标版本」列', () => {
  it('环境任务表增加目标版本列（targetVersion 空显示「—」）', () => {
    expect(columnsSource).toContain("title: t('目标版本')")
    expect(columnsSource).toContain("key: 'targetVersion'")
    expect(columnsSource).toContain('row.targetVersion')
    expect(columnsSource).toContain(": '—'")
  })
})

describe('⑥ 文案 / 卫生', () => {
  it('新增源所有 t() 字面量键都在 EN_US_DICT 且英文不含中文', () => {
    const sources = [apiSource, typesSource, detailSource, paneSource, packagePaneSource, columnsSource]
    const keys = new Set<string>()
    for (const src of sources) {
      for (const m of src.matchAll(/\bt\(\s*'([^']*)'/g)) keys.add(m[1])
    }
    for (const key of keys) {
      expect(EN_US_DICT[key], `缺少英文词条：${key}`).toBeDefined()
      expect(EN_US_DICT[key]).not.toMatch(/[\u4e00-\u9fff]/)
    }
  })

  it('新增视图无 fetch / storage / 裸 any；样式仅用主题变量', () => {
    for (const src of [detailSource, paneSource]) {
      expect(src).not.toMatch(/\bfetch\s*\(/)
      expect(src).not.toMatch(/localStorage|sessionStorage/)
      expect(src).not.toMatch(/(?::\s*any\b|as\s+any\b|<any>)/)
    }
    const style = paneSource.slice(paneSource.indexOf('<style scoped>'))
    expect(style).not.toMatch(/#[0-9a-fA-F]{3,8}\b/)
    expect(style).not.toMatch(/rgba?\(/)
  })
})
