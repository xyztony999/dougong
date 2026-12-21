/**
 * v0.8.1 B4 env-mgmt 环境管理增强（PageSpec admin/readonly v1.10；api-env-mgmt.md v1.12）测试：
 *   ① API 层：5 个新读 GET + 批量安装/升级写 POST（路径与方法）
 *   ② 类型层：更新检测 / 依赖树 / 配置历史 DTO 与 historyRecorded
 *   ③ 纯函数：PECL 包名白名单、批量输入解析与校验、检查结果标注、依赖树标签、配置历史行级对比
 *   ④ 包与扩展页签：检查更新仅用户主动、切换/刷新/终态清空；批量安装/升级；依赖树；导出清单（admin）
 *   ⑤ PECL 通道：php_fpm 双通道、非 Debian/Ubuntu 不可选说明；ENV_016 文案分流
 *   ⑥ 配置历史：历史版本按钮两角色可用、抽屉只读回看与对比、无恢复/导出/下载、historyRecorded=false 提示
 *   ⑦ 只读负空间（ADR-018）：导出不渲染、写入口不渲染；检查更新/依赖树/配置历史只读可用
 *   ⑧ 文案：新增源 t() 字面量键都在 EN_US_DICT 且英文不含中文；样式仅主题令牌
 */
import { afterEach, describe, expect, it } from 'vitest'
import apiSource from '@/api/env.ts?raw'
import storeSource from '@/stores/env.ts?raw'
import typesSource from '@/types/env.ts?raw'
import detailSource from '../detail.vue?raw'
import metaSource from '../packageMeta.ts?raw'
import historyMetaSource from '../configHistoryMeta.ts?raw'
import paneSource from '../components/EnvPackagePane.vue?raw'
import drawerSource from '../components/ConfigHistoryDrawer.vue?raw'
import { EN_US_DICT } from '@/i18n/locales/en-US'
import {
  PECL_UNSUPPORTED_NOTE,
  invalidBatchPackages,
  installNoteText,
  managerLabel,
  packageNamePlaceholder,
  packageNameRuleText,
  parseBatchPackageInput,
  peclUnavailableText,
  treeNodeLabel,
  upgradeAvailabilityLabel,
  upgradeCheckNoteText,
  validPackageName
} from '../packageMeta'
import { diffLines, diffSummary, historySourceLabel } from '../configHistoryMeta'
import type { EnvPackageUpdateItem } from '@/types/env'
import { PACKAGE_BATCH_MAX, CONFIG_HISTORY_KEEP } from '@/types/env'
import { resetLang, setLang } from '@/i18n'

function templateOf(src: string): string {
  return src.slice(src.indexOf('<template>')).replace(/<!--[\s\S]*?-->/g, '')
}

/** 取源码中某导出函数体（从 export function 起，到下一个顶层 export function / 结尾） */
function bodyOf(src: string, name: string): string {
  const start = src.search(new RegExp(`export (?:async )?function ${name}\\(`))
  expect(start, `缺少函数 ${name}`).toBeGreaterThanOrEqual(0)
  const next = src.slice(start + 1).search(/\nexport (async )?function \w+\(/)
  return next === -1 ? src.slice(start) : src.slice(start, start + 1 + next)
}

/** <script setup> 内某函数体（与 envPackageV071.test.ts 同口径） */
function setupFn(src: string, decl: string): string {
  const start = src.indexOf(decl)
  expect(start, `缺少 ${decl}`).toBeGreaterThanOrEqual(0)
  const indent = src.slice(src.lastIndexOf('\n', start) + 1, start)
  const rest = src.slice(start)
  const close = new RegExp(`\\n${indent}\\}(?:\\)|)\\n`).exec(rest)
  return close === null ? rest : rest.slice(0, close.index + indent.length + 2)
}

const paneTemplate = templateOf(paneSource)
const detailTemplate = templateOf(detailSource)
const drawerTemplate = templateOf(drawerSource)

afterEach(() => {
  resetLang()
})

describe('① API 层（v1.12 +5 读 GET；批量 install/upgrade 为既有 POST 的 additive 形态）', () => {
  it('五个新读接口路径与查询参数（无 POST / 无 CSRF）', () => {
    const check = bodyOf(apiSource, 'envPackageUpgradeCheck')
    expect(check).toContain("'/env/package/upgrade-check'")
    expect(check).toContain('query: { envType, manager, phpVersion }')
    expect(check).not.toContain("method: 'POST'")

    const tree = bodyOf(apiSource, 'envPackageTree')
    expect(tree).toContain("'/env/package/tree'")
    expect(tree).toContain('query: { envType, manager, packageName, phpVersion }')
    expect(tree).not.toContain("method: 'POST'")

    const list = bodyOf(apiSource, 'envConfigHistoryList')
    expect(list).toContain("'/env/config-history/list'")
    expect(list).toContain('query: { envType, fileId, phpVersion }')

    const content = bodyOf(apiSource, 'envConfigHistoryContent')
    expect(content).toContain("'/env/config-history/content'")
    expect(content).toContain('query: { envType, fileId, historyId, phpVersion }')
    expect(content).not.toContain("method: 'POST'")
  })

  it('导出清单走流式下载（GET /env/package/export，不套 JSON 包络）', () => {
    const exp = bodyOf(apiSource, 'envPackageExport')
    expect(exp).toContain("'/env/package/export'")
    expect(exp).toContain('downloadFile(')
    expect(exp).toContain('URL.createObjectURL(blob)')
  })

  it('批量安装 / 批量升级：POST 带 packageNames（≤20，不带 version），与单包函数分开', () => {
    const bi = bodyOf(apiSource, 'envPackageBatchInstall')
    expect(bi).toContain("'/env/package/install'")
    expect(bi).toContain("method: 'POST'")
    expect(bi).toContain('body: { envType, manager: opts.manager, packageNames, phpVersion: opts.phpVersion }')
    expect(bi).not.toContain('version:')
    const bu = bodyOf(apiSource, 'envPackageBatchUpgrade')
    expect(bu).toContain("'/env/package/upgrade'")
    expect(bu).toContain("method: 'POST'")
    expect(bu).toContain('body: { envType, manager, packageNames, phpVersion }')
    expect(bu).not.toContain('version:')
  })
})

describe('② 类型层（api v1.12 字段如实）', () => {
  it('更新检测 DTO：逐包三态 upgradeAvailable 可空 + latest/note 可空 + indexBased/checkedAt', () => {
    expect(typesSource).toMatch(
      /export interface EnvPackageUpdateItem \{[\s\S]*?latest: string \| null[\s\S]*?upgradeAvailable: boolean \| null[\s\S]*?note: string \| null[\s\S]*?\n\}/
    )
    expect(typesSource).toMatch(
      /export interface EnvPackageUpgradeCheckData \{[\s\S]*?phpVersion: string \| null[\s\S]*?checkedAt: string[\s\S]*?indexBased: boolean[\s\S]*?items: EnvPackageUpdateItem\[\]/
    )
  })

  it('依赖树 DTO：root/dependencies/depth + truncated/note', () => {
    expect(typesSource).toMatch(
      /export interface EnvPackageTreeNode \{[\s\S]*?name: string[\s\S]*?version: string[\s\S]*?depth: number[\s\S]*?dependencies: EnvPackageTreeNode\[\][\s\S]*?\n\}/
    )
    expect(typesSource).toMatch(
      /export interface EnvPackageTreeData \{[\s\S]*?root: EnvPackageTreeNode[\s\S]*?truncated: boolean[\s\S]*?note: string \| null[\s\S]*?\n\}/
    )
  })

  it('配置历史 DTO：列表不含 content、内容含 content；保存响应 +historyRecorded', () => {
    const listItem = typesSource.match(/export interface EnvConfigHistoryItem \{[\s\S]*?\n\}/)?.[0] ?? ''
    expect(listItem).toContain('savedAt: string')
    expect(listItem).toContain('savedBy: string')
    expect(listItem).toContain("source: 'config_file' | 'settings'")
    expect(listItem).not.toContain('content')
    expect(typesSource).toMatch(/export interface EnvConfigHistoryContentData \{[\s\S]*?content: string[\s\S]*?\n\}/)
    expect(typesSource).toMatch(/export interface EnvSaveConfigFileData \{[\s\S]*?historyRecorded: boolean[\s\S]*?\n\}/)
    expect(typesSource).toMatch(/export interface EnvSaveSettingsData \{[\s\S]*?historyRecorded: boolean[\s\S]*?\n\}/)
    expect(PACKAGE_BATCH_MAX).toBe(20)
    expect(CONFIG_HISTORY_KEEP).toBe(20)
  })
})

describe('③ 纯函数：PECL / 批量 / 检查更新 / 依赖树', () => {
  it('PECL 包名白名单：首字符字母、最多 64 字符（与 api 常量 PECL_NAME_PATTERN 同值）', () => {
    expect(validPackageName('pecl', 'redis')).toBe(true)
    expect(validPackageName('pecl', 'Xdebug')).toBe(true)
    expect(validPackageName('pecl', 'redis-2.0_rc1')).toBe(true)
    expect(validPackageName('pecl', '1redis')).toBe(false)
    expect(validPackageName('pecl', '-redis')).toBe(false)
    expect(validPackageName('pecl', 're dis')).toBe(false)
    expect(validPackageName('pecl', 'a'.repeat(64))).toBe(true)
    expect(validPackageName('pecl', 'a'.repeat(65))).toBe(false)
    expect(metaSource).toContain('const PECL_NAME_RE = /^[A-Za-z][A-Za-z0-9_.-]{0,63}$/')
    expect(packageNameRuleText('pecl')).toContain('PECL')
    expect(installNoteText('pecl')).toContain('PECL')
    expect(packageNamePlaceholder('pecl')).toBe('如 redis')
  })

  it('管理器显示名：pecl 为「PECL 扩展」；非 Debian 提示文案为既定口径', () => {
    expect(managerLabel('pecl', null)).toBe('PECL 扩展')
    expect(managerLabel('pecl', 'apt')).toBe('PECL 扩展')
    expect(PECL_UNSUPPORTED_NOTE).toBe('该系统暂不支持 PECL 扩展通道（二期）')
  })

  it('ENV_016 原因分流（unsupported_distro / version_not_installed / pecl_tool_missing / build_tools_missing）', () => {
    expect(peclUnavailableText('unsupported_distro')).toBe('该系统暂不支持 PECL 扩展')
    expect(peclUnavailableText('version_not_installed')).toBe('请先安装该 PHP 版本')
    expect(peclUnavailableText('pecl_tool_missing')).toBe('PECL 命令不可用')
    expect(peclUnavailableText('build_tools_missing')).toBe(
      '缺少编译工具链（cc / make），请先在服务器上安装'
    )
    expect(peclUnavailableText('custom')).toBe('custom')
    expect(peclUnavailableText(null)).toBe('PECL 扩展通道不可用')
  })

  it('批量输入解析与白名单校验（换行/逗号/分号切分、去重保序）', () => {
    expect(parseBatchPackageInput('requests\nflask, redis；requests')).toEqual([
      'requests',
      'flask',
      'redis'
    ])
    expect(parseBatchPackageInput('   ')).toEqual([])
    const npmNames = ['typescript', 'Bad Name', '-bad', 'eslint']
    expect(invalidBatchPackages('npm', npmNames)).toEqual(['Bad Name', '-bad'])
    expect(invalidBatchPackages('pip', ['requests', 'bad name'])).toEqual(['bad name'])
  })

  it('检查更新标注：取服务端三态（true/false/null），null 说明原因；indexBased 决定是否注明本机索引', () => {
    const item = (over: Partial<EnvPackageUpdateItem>): EnvPackageUpdateItem => ({
      packageName: 'pkg',
      current: '1.0.0',
      latest: '1.1.0',
      upgradeAvailable: true,
      note: null,
      ...over
    })
    expect(upgradeAvailabilityLabel(item({}))).toBe('可升级到 1.1.0')
    expect(upgradeAvailabilityLabel(item({ upgradeAvailable: null, latest: null, note: '离线' }))).toBe(
      '无法判断'
    )
    expect(upgradeAvailabilityLabel(item({ upgradeAvailable: false }))).toBe('')
    expect(upgradeAvailabilityLabel(undefined)).toBe('')
    expect(upgradeCheckNoteText(true, '10:00:00')).toBe(
      '检查于 10:00:00 · 基于本机包索引（升级会先刷新索引）'
    )
    expect(upgradeCheckNoteText(false, '10:00:00')).toBe('检查于 10:00:00')
  })

  it('依赖树节点标签：name@version；version 为空只显示 name', () => {
    expect(treeNodeLabel({ name: 'pkg', version: '1.2.3' })).toBe('pkg@1.2.3')
    expect(treeNodeLabel({ name: 'pkg', version: '' })).toBe('pkg')
  })
})

describe('④ 配置历史纯函数（来源标签 / 行级对比）', () => {
  it('来源标签：config_file=配置文件保存 / settings=常用设置保存（en-US 随语言切换）', () => {
    expect(historySourceLabel('config_file')).toBe('配置文件保存')
    expect(historySourceLabel('settings')).toBe('常用设置保存')
    setLang('en-US')
    expect(historySourceLabel('settings')).toBe('Common settings save')
  })

  it('diffLines：相同/新增/删除行与行号正确；末尾换行不单独成行', () => {
    const same = diffLines('a\nb\n', 'a\nb\n')
    expect(same.every((l) => l.kind === 'same')).toBe(true)
    expect(same).toHaveLength(2)

    const added = diffLines('a\nb\n', 'a\nb\nc\n')
    expect(added.map((l) => l.kind)).toEqual(['same', 'same', 'add'])
    expect(added[2]).toMatchObject({ text: 'c', oldNo: null, newNo: 3 })

    const removed = diffLines('a\nb\nc\n', 'a\nc\n')
    expect(removed.map((l) => l.kind)).toEqual(['same', 'del', 'same'])
    expect(removed[1]).toMatchObject({ text: 'b', oldNo: 2, newNo: null })

    const changed = diffLines('a\nold\n', 'a\nnew\n')
    expect(diffSummary(changed)).toEqual({ added: 1, removed: 1 })

    expect(diffSummary(diffLines('', 'x\ny\n'))).toEqual({ added: 2, removed: 0 })
  })
})

describe('⑤ 包与扩展页签：检查更新（仅用户主动）', () => {
  it('「检查更新」按钮两角色可点；仅点击时调用；不从清单加载/进入页签预取/不轮询', () => {
    expect(paneTemplate).toMatch(/<n-button size="small" :loading="checking" @click="runUpgradeCheck">/)
    expect(paneTemplate).toContain("{{ t('检查更新') }}")
    const run = setupFn(paneSource, 'async function runUpgradeCheck(')
    expect(run).toContain('await envPackageUpgradeCheck(')
    expect(run).toContain('props.envType, mgr, phpVersionParam.value')
    expect(setupFn(paneSource, 'async function loadList(')).not.toContain('envPackageUpgradeCheck(')
    expect(setupFn(paneSource, 'async function enter(')).not.toContain('envPackageUpgradeCheck(')
    expect(paneSource).not.toMatch(/setInterval\([^)]*envPackageUpgradeCheck/)
    expect(paneSource).not.toMatch(/setTimeout\([^)]*envPackageUpgradeCheck/)
  })

  it('结果不缓存：切换管理器 / 刷新 / 切换 PHP 版本 / 环境变更 / 包任务终态均清空', () => {
    expect(setupFn(paneSource, 'async function switchManager(')).toContain('clearCheckResult()')
    expect(setupFn(paneSource, 'async function enter(')).toContain('clearCheckResult()')
    expect(setupFn(paneSource, 'function onTaskSettled(')).toContain('clearCheckResult()')
    // 安装状态/版本切换 watch 也清空
    const watchBlock = paneSource.slice(paneSource.indexOf('// 环境装上/卸掉'))
    expect(watchBlock.match(/clearCheckResult\(\)/g)?.length ?? 0).toBeGreaterThanOrEqual(2)
  })

  it('ENV_018：结果区 NAlert warning + 原因 + 重试（不清空既有清单）', () => {
    const run = setupFn(paneSource, 'async function runUpgradeCheck(')
    expect(run).toContain("e.is('ENV_018')")
    expect(run).toContain("checkError.value = reasonOf(e.data, t('请稍后重试'))")
    expect(paneTemplate).toContain(':title="t(\'检查更新失败\')"')
    const seg = paneTemplate.slice(paneTemplate.indexOf(':title="t(\'检查更新失败\')"'))
    expect(seg.slice(0, 300)).toContain('@click="runUpgradeCheck">{{ t(\'重试\') }}')
    // 结果说明与无法判断 tooltip 走服务端 note
    expect(paneTemplate).toContain('{{ checkNoteText }}')
    expect(paneSource).toContain('upgradeCheckNoteText(checkResult.value.indexBased, formatTime(checkResult.value.checkedAt))')
    expect(paneSource).toContain('h(NTooltip, null, { trigger: () => text, default: () => note })')
  })
})

describe('⑥ 批量安装 / 升级所选 / 依赖树 / 导出清单', () => {
  it('批量安装：工具栏按钮只开弹窗；弹窗内确认才调用 envPackageBatchInstall；≤20 且白名单校验', () => {
    const open = setupFn(paneSource, 'function openBatchInstall(')
    expect(open).not.toContain('envPackageBatchInstall(')
    expect(open).toContain('batchInstallShow.value = true')
    expect(open).toContain('if (!authStore.isAdmin) return')
    const confirm = setupFn(paneSource, 'async function onConfirmBatchInstall(')
    expect(confirm).toContain('await envPackageBatchInstall(')
    expect(confirm).toContain('batchInstallNames.value')
    expect(paneSource).toContain('batchInstallNames.value.length > PACKAGE_BATCH_MAX')
    expect(paneSource).toContain('invalidBatchPackages(currentManager.value, batchInstallNames.value)')
    expect(paneTemplate).toContain(":title=\"t('批量安装')\"")
    expect(paneTemplate).toContain('{{ t(\'将按顺序逐个安装，任一失败时其余已成功的不会撤销。\') }}')
    expect(paneTemplate).toContain(':disabled="!canConfirmBatchInstall"')
    expect(paneTemplate).toContain('每行一个包名')
  })

  it('升级所选：多选操作条按钮只开弹窗；确认后调用 envPackageBatchUpgrade；与卸载所选并存', () => {
    const req = setupFn(paneSource, 'function requestBatchUpgrade(')
    expect(req).not.toContain('envPackageBatchUpgrade(')
    expect(req).toContain('batchUpgradeTargets.value = [...selectedNames.value]')
    const run = setupFn(paneSource, 'async function doBatchUpgrade(')
    expect(run).toContain('await envPackageBatchUpgrade(')
    expect(paneTemplate).toContain("{{ t('升级所选（{n}）', { n: selectedNames.length }) }}")
    expect(paneTemplate).toContain("@click=\"requestBatchUpgrade\"")
    expect(paneTemplate).toContain("@click=\"requestBatchUninstall\"")
    expect(paneTemplate).toContain(":title=\"t('升级所选')\"")
  })

  it('依赖树：行内按钮两角色可用（独立列，不藏 admin 操作列）；每次打开重查；truncated/note/ENV_017 重试', () => {
    const colStart = paneSource.indexOf("title: t('依赖树')")
    const adminIdx = paneSource.indexOf('if (authStore.isAdmin) {', paneSource.indexOf('const columns ='))
    expect(colStart).toBeGreaterThan(-1)
    expect(colStart).toBeLessThan(adminIdx) // 依赖树列在 admin 门控之前 → 两角色都有
    const open = setupFn(paneSource, 'function openTree(')
    expect(open).not.toContain('envPackageTree(')
    expect(open).toContain('treeShow.value = true')
    expect(open).toContain('void loadTree(row.name)')
    const load = setupFn(paneSource, 'async function loadTree(')
    expect(load).toContain('await envPackageTree(')
    expect(load).toContain("e.is('ENV_017')")
    expect(load).toContain("e.is('ENV_012')")
    expect(paneTemplate).toContain("{{ t('依赖树较大，已截断显示') }}")
    expect(paneTemplate).toContain('treeData.note')
    expect(paneTemplate).toContain('@click="loadTree(treeTargetName)"')
    expect(paneTemplate).toContain('<NTree :data="treeOptions"')
  })

  it('导出清单：admin 专属按钮（readonly 不渲染）；点击调用 envPackageExport 并提示下载；函数内再拦', () => {
    expect(paneTemplate).toMatch(/v-if="authStore\.isAdmin"[\s\S]{0,200}@click="doExport"[\s\S]{0,120}导出清单/)
    const fn = setupFn(paneSource, 'async function doExport(')
    expect(fn).toContain('if (!authStore.isAdmin || exporting.value) return')
    expect(fn).toContain('await envPackageExport(')
    expect(fn).toContain("message.success(t('包清单已开始下载'))")
    expect(fn).toContain("e.is('ENV_004')")
    expect(fn).toContain("e.is('ENV_009') || e.is('ENV_001')")
  })
})

describe('⑦ PECL 通道（仅 php_fpm；Debian/Ubuntu 外不可选）', () => {
  it('php_fpm 显示双通道页签；peclSupported 来自清单 managers；非支持时灰字说明且不可选', () => {
    expect(paneSource).toContain("() => props.envType === 'php_fpm' && peclManager.value?.available === true")
    expect(paneTemplate).toContain("<template v-if=\"envType === 'php_fpm'\">")
    expect(paneTemplate).toContain('<n-tab name="pecl" :disabled="!peclSupported">{{ t(\'PECL 扩展\') }}</n-tab>')
    expect(paneTemplate).toContain("{{ t('该系统暂不支持 PECL 扩展通道（二期）') }}")
    const sw = setupFn(paneSource, 'async function switchManager(')
    expect(sw).toContain("if (next === 'pecl' && !peclSupported.value) return")
  })

  it('ENV_016 在清单加载 / 写入 / 检查更新 / 依赖树均有分流文案', () => {
    const load = setupFn(paneSource, 'async function loadList(')
    expect(load).toContain("if (e instanceof ApiError && e.is('ENV_016'))")
    expect(load).toContain('peclUnavailableText(reasonOf(e.data, null))')
    const write = setupFn(paneSource, 'function handleWriteError(')
    expect(write).toContain("if (e.is('ENV_016'))")
    expect(write).toContain('message.error(peclUnavailableText(reasonOf(e.data, null)))')
    const run = setupFn(paneSource, 'async function runUpgradeCheck(')
    expect(run).toContain("e.is('ENV_016')")
    const tree = setupFn(paneSource, 'async function loadTree(')
    expect(tree).toContain("e.is('ENV_016')")
  })

  it('PECL 空清单不套用「已加载扩展」解释（仅系统包管理器通道）', () => {
    expect(paneSource).toContain("if (phpLoadedHint.value && currentManager.value !== 'pecl') {")
  })
})

describe('⑧ 配置历史回看（4.2.6a；两角色只读）', () => {
  it('「历史版本」按钮两角色可用（不进 admin 门控），文件不存在禁用；不渲染保存按钮以外的写入口', () => {
    const seg = detailTemplate.slice(detailTemplate.indexOf('{{ t(\'保存文件\') }}'))
    expect(seg).toContain('{{ t(\'历史版本\') }}')
    expect(seg).toContain('@click="historyShow = true"')
    expect(seg).toContain(':disabled="fileId === \'\' || selectedFile?.exists !== true"')
    // 历史版本按钮自身没有 admin 门控（admin 门控只属于相邻的保存文件按钮）
    const histBtn = seg.slice(seg.indexOf('<!-- v1.10：历史版本'), seg.indexOf('{{ t(\'历史版本\') }}') + 20)
    expect(histBtn).not.toContain('authStore.isAdmin')
  })

  it('保存响应 historyRecorded=false 时两页签追加 info 提示；保存成功且抽屉打开则重拉清单', () => {
    expect(detailSource).toContain('historyNotice.value = res.historyRecorded === false')
    expect(detailTemplate).toContain("{{ t('本次保存的历史快照未留存（不影响已保存的配置）') }}")
    expect(detailSource).toContain('if (historyShow.value) historyReloadTick.value += 1')
    expect(detailTemplate).toContain('<config-history-drawer')
    expect(detailTemplate).toContain(':reload-tick="historyReloadTick"')
  })

  it('抽屉：只读内容 + 与当前对比（仅前端 diff）+ 空态 + 底部说明；无恢复/导出/下载按钮', () => {
    expect(drawerSource).toContain('await envConfigHistoryList(')
    expect(drawerSource).toContain('await envConfigHistoryContent(')
    expect(drawerTemplate).toContain(":title=\"t('历史版本 · {label}', { label: fileLabel })\"")
    expect(drawerTemplate).toContain('暂无历史版本——每次在面板中保存成功后，这里会保留一份当时的文件内容')
    expect(drawerTemplate).toContain("{{ t('与当前对比') }}")
    expect(drawerTemplate).toContain("{{ t('+ 当前新增') }}")
    expect(drawerTemplate).toContain("{{ t('- 历史版本') }}")
    expect(drawerTemplate).toContain(':value="contentData.content"')
    expect(drawerTemplate).toContain('disabled')
    expect(drawerTemplate).toContain('保留最近 20 份保存后的内容。需要恢复时，可复制历史内容到编辑框后重新保存（会生成一份新的历史版本）。')
    // 无恢复/导出/下载入口（后端亦不提供）
    expect(drawerSource).not.toMatch(/historyRestore|restoreVersion|导出历史|下载历史/)
    expect(drawerTemplate).not.toMatch(/>\s*\{\{\s*t\('恢复'\)\s*\}\}/)
    expect(drawerTemplate).not.toContain('导出')
    expect(drawerTemplate).not.toContain('下载')
  })

  it('同一版本不重复请求（缓存）；ENV_019 → 抽屉内 warning + 重拉清单；ENV_004 → 环境未安装', () => {
    expect(drawerSource).toContain('const cached = contentCache.get(item.id)')
    expect(drawerSource).toContain('contentCache.set(item.id, data)')
    const open = setupFn(drawerSource, 'async function openItem(')
    expect(open).toContain("e.is('ENV_019')")
    expect(open).toContain("contentError.value = t('历史版本不存在或已被移除')")
    expect(open).toContain('await loadList()')
    const list = setupFn(drawerSource, 'async function loadList(')
    expect(list).toContain("e.is('ENV_004')")
    expect(list).toContain("listError.value = t('环境未安装')")
    expect(drawerSource).toContain('diffLines(contentData.value.content, props.currentContent)')
  })
})

describe('⑨ 只读负空间（ADR-018）', () => {
  it('写入口全部 admin 门控：安装包 / 批量安装 / 升级所选 / 导出清单；只读可用检查更新与依赖树', () => {
    expect(paneTemplate).toMatch(/<n-button\s+v-if="authStore\.isAdmin"\s+type="primary"[\s\S]{0,160}安装包/)
    expect(paneTemplate).toMatch(/v-if="authStore\.isAdmin"[\s\S]{0,160}@click="openBatchInstall"/)
    expect(paneTemplate).toMatch(/v-if="authStore\.isAdmin"[\s\S]{0,160}@click="doExport"/)
    expect(paneTemplate).toMatch(/v-if="authStore\.isAdmin && selectedNames\.length > 0" class="batch"/)
    // 检查更新入口无 admin 门控（两角色可点）
    const checkBtn = paneTemplate.slice(paneTemplate.indexOf("{{ t('批量安装') }}"), paneTemplate.indexOf("{{ t('检查更新') }}") + 30)
    expect(checkBtn).toContain('runUpgradeCheck')
    expect(checkBtn).not.toContain('authStore.isAdmin')
  })

  it('导出/批量写函数内部同样拦只读（被程序触发也不发请求）', () => {
    expect(setupFn(paneSource, 'async function doExport(')).toContain('if (!authStore.isAdmin || exporting.value) return')
    expect(setupFn(paneSource, 'function openBatchInstall(')).toContain('if (!authStore.isAdmin) return')
    expect(setupFn(paneSource, 'function requestBatchUpgrade(')).toContain('if (!authStore.isAdmin || overBatchMax.value || writeLocked.value) return')
  })
})

describe('⑩ 文案 / 卫生', () => {
  it('新增源所有 t() 字面量键都在 EN_US_DICT 且英文不含中文', () => {
    const sources = [apiSource, typesSource, metaSource, historyMetaSource, detailSource, paneSource, drawerSource, storeSource]
    const keys = new Set<string>()
    for (const src of sources) {
      for (const m of src.matchAll(/\bt\(\s*'([^']*)'/g)) keys.add(m[1])
    }
    for (const key of keys) {
      expect(EN_US_DICT[key], `缺少英文词条：${key}`).toBeDefined()
      expect(EN_US_DICT[key]).not.toMatch(/[\u4e00-\u9fff]/)
    }
  })

  it('新组件无 fetch / storage / 裸 any；样式只用主题令牌', () => {
    for (const src of [drawerSource, paneSource]) {
      expect(src).not.toMatch(/\bfetch\s*\(/)
      expect(src).not.toMatch(/localStorage|sessionStorage/)
      expect(src).not.toMatch(/(?::\s*any\b|as\s+any\b|<any>)/)
    }
    const style = drawerSource.slice(drawerSource.indexOf('<style scoped>'))
    expect(style).not.toMatch(/#[0-9a-fA-F]{3,8}\b/)
    expect(style).not.toMatch(/rgba?\(/)
    expect(style).toContain('var(--dg-font-mono)')
  })

  it('模板文案不含错误码 / 全角感叹号 / 内部术语', () => {
    for (const tpl of [paneTemplate, detailTemplate, drawerTemplate]) {
      expect(tpl.match(/ENV_\d{3}/g)).toBeNull()
      expect(tpl.includes('！')).toBe(false)
      for (const term of ['在途', '幂等', '台账', '投影']) {
        expect(tpl.includes(term), term).toBe(false)
      }
    }
  })
})
