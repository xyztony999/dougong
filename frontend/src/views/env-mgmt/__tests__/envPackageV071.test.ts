/**
 * v0.7.1 env-mgmt「包与扩展」页签测试（PageSpec v1.8 4.2.10/4.3.3 + 用户裁决增补）。
 * 沿 envV07.test.ts 源码断言先例——逐环断言「触发 → 弹层 → Action → 端点」在代码里真实
 * 连通，并跨层读后端路由与包名白名单，守住前后端同源同值：
 *
 *   ① 接口对齐：api 层 7 个 Action 的路径/方法 ↔ 后端 module.go 路由注册
 *   ② 类型层：packageSupported 与三组 DTO 字段如实（可空字段不写成非空）
 *   ③ 页签接入：仅 profile.packageSupported 渲染；页签消失时回到「版本」
 *   ④ 安装弹窗：触发按钮只开弹窗，弹窗内的「确认安装」才发请求
 *   ⑤ 升级 / 卸载：气泡确认才执行；命中面板依赖警示的卸载改走弹窗
 *   ⑥ 批量卸载：上限 20、超限禁用、勾选集跨管理器清空
 *   ⑦ 只读角色：无安装/升级/卸载/勾选/代装入口（负空间，ADR-018）
 *   ⑧ 在途任务：单一 5s 轮询、终态重拉包清单、不重拉环境全景、卸载清理
 *   ⑨ 代装 bun/pnpm：未检出给入口、走 npm、完成后告知全局命令目录；npm 自身缺席不给入口
 *   ⑩ PHP 扩展：终态提示重启生效但不自动重启
 *   ⑪ 指定版本：按需查询、ENV_013 弹窗内提示、切换版本必须选非当前版本
 *   ⑫ 错误分流：ENV_003 按作用域、ENV_009/010/011/012 文案落位
 *   ⑬ 任务 Drawer：环境任务 / 包任务类型切换，包任务无「引导」列
 *   ⑭ 文案卫生 + 纯函数行为 + 包名白名单与后端正则同值
 */
import { readFileSync } from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
import apiSource from '@/api/env.ts?raw'
import storeSource from '@/stores/env.ts?raw'
import typesSource from '@/types/env.ts?raw'
import detailSource from '../detail.vue?raw'
import indexSource from '../index.vue?raw'
import metaSource from '../packageMeta.ts?raw'
import {
  PKG_BATCH_UNINSTALL_MAX,
  canProxyInstall,
  globalCommandDirOf,
  inFlightBannerText,
  installNoteText,
  isProxyInstallTask,
  managerLabel,
  matchPackageFilter,
  missingManagerNote,
  packageNamesBrief,
  packageTaskDoneText,
  packageTaskFailedText,
  packageNamePlaceholder,
  packageNameRuleText,
  phpExtEffectText,
  proxyInstallDoneText,
  validPackageName,
  versionRelationLabel
} from '../packageMeta'
import drawerSource from '../components/EnvTaskDrawer.vue?raw'
import packageTaskPanelSource from '../components/EnvPackageTaskPanel.vue?raw'
import paneSource from '../components/EnvPackagePane.vue?raw'
import columnsSource from '../taskColumns.ts?raw'
import { packageNamesText } from '../taskColumns'

/** 后端源码（跨层断言：路由注册与包名白名单的事实源） */
const BACKEND = path.resolve(__dirname, '../../../../../backend/internal')
const backendRoutes = readFileSync(path.join(BACKEND, 'api/envmgmt/module.go'), 'utf8')
const backendPackage = readFileSync(path.join(BACKEND, 'service/envmgmt/package.go'), 'utf8')

/** 模板段（用户可见文案与控件所在）；剥除 HTML 注释 */
function templateOf(src: string): string {
  return src.slice(src.indexOf('<template>')).replace(/<!--[\s\S]*?-->/g, '')
}

const paneTemplate = templateOf(paneSource)
const panelTemplate = templateOf(packageTaskPanelSource)
const drawerTemplate = templateOf(drawerSource)

/** 取源码中某导出函数体（从 export function 起，到下一个顶层 export function / 结尾） */
function bodyOf(src: string, name: string): string {
  const start = src.indexOf(`export function ${name}(`)
  expect(start, `缺少函数 ${name}`).toBeGreaterThanOrEqual(0)
  const next = src.slice(start + 1).search(/\nexport (async )?function \w+\(/)
  return next === -1 ? src.slice(start) : src.slice(start, start + 1 + next)
}

/** 取 <script setup> 内某函数体：从声明起，到与声明行同缩进的收尾行（`}` / `})`）为止。
 *  函数体内各行的缩进只会比声明行更深，所以同缩进的收尾行即函数边界（store 内函数缩进 2 空格）。 */
function setupFn(src: string, decl: string): string {
  const start = src.indexOf(decl)
  expect(start, `缺少 ${decl}`).toBeGreaterThanOrEqual(0)
  const indent = src.slice(src.lastIndexOf('\n', start) + 1, start)
  const rest = src.slice(start)
  const close = new RegExp(`\\n${indent}\\}(\\)|)\\n`).exec(rest)
  return close === null ? rest : rest.slice(0, close.index + indent.length + 2)
}

/** 包任务对象的最小替身（纯函数测试用） */
function taskOf(over: Partial<Parameters<typeof packageTaskDoneText>[0]> = {}): Parameters<typeof packageTaskDoneText>[0] {
  return {
    id: 7,
    envType: 'node',
    manager: 'npm',
    action: 'install',
    packageNames: ['typescript'],
    version: null,
    status: 'succeeded',
    requestedBy: 'admin',
    createdAt: '2026-12-10T00:00:00Z',
    startedAt: null,
    finishedAt: null,
    error: null,
    outputTail: '',
    ...over
  }
}

describe('① 接口对齐（api 层 7 个 Action ↔ 后端路由，跨层断言）', () => {
  const ACTIONS: ReadonlyArray<[string, 'GET' | 'POST', string]> = [
    ['envPackageList', 'GET', '/env/package/list'],
    ['envPackageVersions', 'GET', '/env/package/versions'],
    ['envPackageInstall', 'POST', '/env/package/install'],
    ['envPackageUpgrade', 'POST', '/env/package/upgrade'],
    ['envPackageUninstall', 'POST', '/env/package/uninstall'],
    ['envPackageTaskList', 'GET', '/env/package-task/list'],
    ['envPackageTaskDetail', 'GET', '/env/package-task/detail']
  ]

  it('每个 Action 的路径与方法在 api 层与后端路由注册上一致（无虚构接口、无遗漏）', () => {
    for (const [name, method, full] of ACTIONS) {
      const body = bodyOf(apiSource, name)
      expect(body, name).toContain(`'${full}'`)
      if (method === 'POST') {
        expect(body, name).toContain("method: 'POST'")
      } else {
        expect(body, name).not.toContain("method: 'POST'")
      }
      // 后端：GET 走 readBoth（两角色）、POST 走 write（admin + CSRF）
      const group = method === 'GET' ? 'readBoth' : 'write'
      const handler = name.slice(3, 4).toLowerCase() + name.slice(4)
      expect(backendRoutes, name).toContain(`${group}.${method}("${full.slice(4)}", m.${handler})`)
    }
  })

  it('api 层头注释与 Action 数同步（v1.12 起 31 个，读 17 / 写 14）', () => {
    expect(apiSource).toContain('31 Action')
    // 31 个函数承载 31 Action（envServiceOp 覆盖 5 个服务动作；另含既有跨大版本升级/卸载清数据入口）
    const exported = apiSource.match(/^export (?:async )?function env\w+\(/gm) ?? []
    expect(exported.length).toBe(31)
    for (const [name] of ACTIONS) {
      expect(exported, name).toContain(`export function ${name}(`)
    }
  })

  it('install 的 version 省略即不带该键；uninstall 提交 packageNames 数组；v1.11 可带 phpVersion', () => {
    const install = bodyOf(apiSource, 'envPackageInstall')
    expect(install).toContain(
      'body: { envType, manager: opts.manager, packageName, version: opts.version, phpVersion: opts.phpVersion }'
    )
    expect(bodyOf(apiSource, 'envPackageUninstall')).toContain(
      'body: { envType, manager, packageNames, phpVersion }'
    )
  })

  it('包任务清单筛选参数只有接口真实支持的 envType/manager/status/page/pageSize（不虚构）', () => {
    const body = bodyOf(apiSource, 'envPackageTaskList')
    expect(body).toContain('envType: q.envType')
    expect(body).toContain('manager: q.manager')
    expect(body).toContain('status: q.status')
    expect(body).toContain('pageSize: q.pageSize')
    expect(body).not.toContain('packageName')
  })
})

describe('② 类型层（api v1.9 字段如实）', () => {
  it('EnvProfileData.packageSupported：布尔，非 Linux 为 false', () => {
    expect(typesSource).toMatch(/export interface EnvProfileData \{[\s\S]*?packageSupported: boolean[\s\S]*?\n\}/)
  })

  it('清单响应：managers 全候选集、packages 带 warning、loadedExtensions 与 externallyManaged 可空', () => {
    expect(typesSource).toMatch(/export interface EnvPackageListData \{[\s\S]*?managers: EnvPackageManager\[\][\s\S]*?packages: EnvPackageEntry\[\][\s\S]*?loadedExtensions: string\[\] \| null[\s\S]*?externallyManaged: boolean \| null[\s\S]*?note: string \| null[\s\S]*?\n\}/)
    expect(typesSource).toMatch(/export interface EnvPackageEntry \{[\s\S]*?warning: string \| null[\s\S]*?\n\}/)
    expect(typesSource).toMatch(/export interface EnvPackageManager \{[\s\S]*?available: boolean[\s\S]*?version: string \| null[\s\S]*?\n\}/)
  })

  it('可用版本：relation 为可空联合（服务端比较给出，前端不自行推导）', () => {
    expect(typesSource).toMatch(/export interface EnvPackageVersionItem \{[\s\S]*?relation: 'newer' \| 'same' \| 'older' \| null[\s\S]*?\n\}/)
    expect(typesSource).toMatch(/export interface EnvPackageVersionsData \{[\s\S]*?current: string \| null[\s\S]*?latest: string \| null[\s\S]*?note: string \| null[\s\S]*?\n\}/)
  })

  it('包任务：带 packageNames / version / outputTail，不带引导字段（包任务无引导步骤）', () => {
    const item = typesSource.match(/export interface EnvPackageTaskItem \{[\s\S]*?\n\}/)?.[0] ?? ''
    expect(item).toContain('packageNames: string[]')
    expect(item).toContain('version: string | null')
    expect(item).not.toContain('bootstrap')
    expect(typesSource).toMatch(/export interface EnvPackageTaskDetail extends EnvPackageTaskItem \{\s*outputTail: string\s*\}/)
  })
})

describe('③ 页签接入（profile.packageSupported 门控）', () => {
  it('「包与扩展」仅在 packageSupported === true 时渲染；首次进入才挂载、切走保留', () => {
    expect(detailSource).toContain("ref<'service' | 'settings' | 'files' | 'versions' | 'packages' | 'php-versions'>('service')")
    expect(detailSource).toMatch(
      /<n-tab-pane\s+v-if="profile\?\.packageSupported === true"\s+name="packages"\s+:tab="t\('包与扩展'\)"\s+display-directive="show:lazy"/
    )
    expect(detailSource).toContain('<env-package-pane')
  })

  it('停在「包与扩展」而页签消失（packageSupported 变 false）→ 回到「版本」，不停在已不存在的页签上', () => {
    expect(detailSource).toContain("if (tab.value === 'packages' && profile.value.packageSupported !== true) tab.value = 'versions'")
  })

  it('切换环境时页签组件按环境重建（key），不沿用上一个环境的清单与勾选', () => {
    expect(detailSource).toMatch(/<env-package-pane\s+:key="envType"/)
  })
})

describe('④ 安装弹窗（触发只开弹窗，确认才执行）', () => {
  it('「安装包」触发按钮只打开弹窗：openInstall 不调接口；弹窗内「确认安装」才发请求', () => {
    const open = setupFn(paneSource, 'function openInstall(')
    expect(open).not.toContain('envPackageInstall(')
    expect(open).toContain('installShow.value = true')
    expect(paneTemplate).toContain(`@click="openInstall({ kind: 'install' })"`)
    expect(paneTemplate).toContain('@click="onConfirmInstall"')
    expect(setupFn(paneSource, 'async function onConfirmInstall(')).toContain('await envPackageInstall(')
  })

  it('包名前端即时白名单：不过白名单时确认按钮禁用并给规则说明', () => {
    expect(paneSource).toContain('formManager.value !== null && validPackageName(formManager.value, installName.value)')
    expect(paneSource).toContain('if (!nameLocked.value && !nameValid.value) return false')
    expect(paneTemplate).toContain('packageNameRuleText(formManager)')
    expect(paneTemplate).toContain(':disabled="!canConfirm"')
  })

  it('PEP 668 注记仅 python 且清单响应 externallyManaged === true 时渲染', () => {
    expect(paneSource).toContain("formManager.value === 'pip' && listData.value?.externallyManaged === true")
    expect(paneTemplate).toContain('该系统的 Python 受发行版保护，面板将以系统级方式安装（--break-system-packages）')
  })

  it('从「其他版本」/「安装 bun·pnpm」进入时包名锁定不可编辑', () => {
    expect(paneSource).toContain("const nameLocked = computed(() => installMode.value.kind !== 'install')")
    expect(paneTemplate).toContain(':disabled="nameLocked"')
  })
})

describe('⑤ 升级 / 卸载（气泡确认才执行；命中警示走弹窗）', () => {
  it('升级：触发按钮无执行点，气泡确认（onPositiveClick）才调 doUpgrade → envPackageUpgrade', () => {
    expect(paneSource).toContain('{ onPositiveClick: () => void doUpgrade(row) }')
    expect(paneSource).toContain("t('将把 {name} 升级到最新版本。', { name: row.name })")
    expect(setupFn(paneSource, 'async function doUpgrade(')).toContain('await envPackageUpgrade(')
  })

  it('卸载：未命中警示走气泡「将卸载 X。」；命中警示（服务端下发 warning）的按钮只打开弹窗', () => {
    expect(paneSource).toContain('{ onPositiveClick: () => void doUninstall([row.name]) }')
    expect(paneSource).toContain("t('将卸载 {name}。', { name: row.name })")
    expect(paneSource).toContain('row.warning !== null')
    expect(paneSource).toContain('onClick: () => openUninstall([row.name])')
    const open = setupFn(paneSource, 'function openUninstall(')
    expect(open).toContain('uninstallTargets.value = names')
    expect(open).not.toContain('envPackageUninstall(')
  })

  it('卸载弹窗：警示文案取清单响应 warning（逐包列出）；「确认卸载」是唯一执行点', () => {
    expect(paneSource).toContain("warning: byName.value.get(n)?.warning ?? null")
    expect(paneTemplate).toContain('<n-alert\n        v-for="w in uninstallWarnings"')
    expect(paneTemplate).toContain('{{ w.warning }}')
    expect(paneTemplate).toContain('@click="uninstallTargets !== null && doUninstall(uninstallTargets)"')
    expect(setupFn(paneSource, 'async function doUninstall(')).toContain('await envPackageUninstall(')
  })
})

describe('⑥ 批量卸载（上限 20）', () => {
  it('PKG_BATCH_UNINSTALL_MAX = 20；超限禁用入口并提示；触发按钮只开弹窗', () => {
    expect(PKG_BATCH_UNINSTALL_MAX).toBe(20)
    expect(paneTemplate).toContain(':disabled="overBatchMax || writeLocked"')
    expect(paneTemplate).toContain('@click="requestBatchUninstall"')
    expect(paneTemplate).toContain("{{ t('一次最多卸载 {max} 个包，请减少勾选', { max: PKG_BATCH_UNINSTALL_MAX }) }}")
    const req = setupFn(paneSource, 'function requestBatchUninstall(')
    expect(req).toContain('if (overBatchMax.value || writeLocked.value) return')
    expect(req).not.toContain('envPackageUninstall(')
  })

  it('勾选集跨管理器切换自动清空；清单刷新后已不在的包不留在勾选集里', () => {
    expect(setupFn(paneSource, 'async function switchManager(')).toContain('checkedNames.value = []')
    expect(setupFn(paneSource, 'async function loadList(')).toContain(
      'checkedNames.value = checkedNames.value.filter((n) => names.has(String(n)))'
    )
  })

  it('批量卸载如实告知「逐个卸载、中途失败停下、已卸载不恢复」', () => {
    expect(paneTemplate).toContain('逐个卸载；中途失败会停下，已卸载的包不会恢复。')
  })
})

describe('⑦ 只读角色（ADR-018 负空间）', () => {
  it('勾选列与操作列只在 admin 时加进表格', () => {
    const cols = setupFn(paneSource, 'const columns = computed<DataTableColumns<EnvPackageEntry>>(')
    const guard = cols.indexOf('if (authStore.isAdmin) {')
    expect(guard).toBeGreaterThan(-1)
    expect(cols.indexOf("{ type: 'selection' }")).toBeGreaterThan(guard)
    expect(cols.indexOf("title: t('操作')")).toBeGreaterThan(guard)
  })

  it('「安装包」「卸载所选」条、未检出管理器的「安装」、PHP「重启服务」均 admin 专属渲染', () => {
    expect(paneTemplate).toMatch(/<n-button\s+v-if="authStore\.isAdmin"\s+type="primary"[\s\S]{0,160}安装包/)
    expect(paneTemplate).toContain('v-if="authStore.isAdmin && selectedNames.length > 0" class="batch"')
    // 未检出管理器的「安装」：admin 专属，且只在可代装（bun/pnpm、npm 可用）时渲染
    expect(paneTemplate).toMatch(
      /<n-button\s+v-if="authStore\.isAdmin && canProxyInstall\(m\.manager, npmAvailable\)"\s+size="tiny"/
    )
    expect(paneTemplate).toContain('v-if="serviceRunning === true && authStore.isAdmin"')
    // 写入口函数自身也拦：readonly 即使被程序触发也不发请求
    expect(setupFn(paneSource, 'function openInstall(')).toContain('if (!authStore.isAdmin) return')
    expect(setupFn(paneSource, 'function openUninstall(')).toContain('if (!authStore.isAdmin || names.length === 0) return')
  })
})

describe('⑧ 在途任务（单一轮询、终态刷新边界）', () => {
  it('store：包任务详情 running/pending 5s 轮询终态即停，失败即停', () => {
    const poll = setupFn(storeSource, 'function schedulePackagePoll(')
    expect(poll).toContain('}, 5000)')
    expect(poll).toContain('envPackageTaskDetail(tid)')
    expect(poll).toContain('.catch(() => stopPackagePoll())')
    expect(poll).toContain('if (!isInFlight(d.status)) stopPackagePoll()')
  })

  it('store：同一任务在途→终态才触发（重拉包任务清单 + 通知页签）；不重拉环境全景', () => {
    const arrived = setupFn(storeSource, 'function onPackageDetailArrived(')
    expect(arrived).toContain('prev.id === d.id && isInFlight(prev.status) && !isInFlight(d.status)')
    expect(arrived).toContain('void loadPackageTasks(1)')
    expect(arrived).toContain('packageTaskSettledHook.value?.(d)')
    expect(arrived).not.toContain('loadList()')
    expect(arrived).not.toContain('loadUpgradeCheck')
  })

  it('页签：登记终态回调、终态重拉包清单；在途期间写入口全部禁用', () => {
    expect(paneSource).toContain('store.packageTaskSettledHook = onTaskSettled')
    expect(setupFn(paneSource, 'function onTaskSettled(')).toContain('void loadList()')
    expect(paneSource).toContain(
      'const writeLocked = computed(() => inFlightTask.value !== null || envTaskInFlight.value)'
    )
    expect(paneSource).toContain("t.envType !== props.envType || t.manager !== currentManager.value")
  })

  it('进入页签 / 手动刷新 = 清单 + 接管在途包任务（轮询自停后的兜底恢复）', () => {
    const enter = setupFn(paneSource, 'async function enter(')
    expect(enter).toContain('await loadList()')
    expect(enter).toContain('await resumeInFlight()')
    const resume = setupFn(paneSource, 'async function resumeInFlight(')
    expect(resume).toContain('await envPackageTaskList({ envType: props.envType, manager: mgr, pageSize: 20 })')
    expect(resume).toContain("data.items.find((t) => isTaskInFlight(t.status))")
    expect(paneTemplate).toContain(':loading="listLoading" @click="enter">{{ t(\'刷新\') }}</n-button>')
  })

  it('页面卸载清理：停包任务轮询并清详情（列表页与设置页都承载任务 Drawer）', () => {
    for (const [name, src] of [
      ['detail', detailSource],
      ['index', indexSource]
    ] as const) {
      expect(src, name).toContain('store.stopPackagePoll()')
      expect(src, name).toContain('store.clearPackageTaskDetail()')
    }
    const unmount = setupFn(paneSource, 'onUnmounted(')
    expect(unmount).toContain('store.packageTaskSettledHook = null')
  })
})

describe('⑨ 代装 bun / pnpm（用户裁决：面板经 npm 安装）', () => {
  it('未检出的管理器给灰字说明 + 「安装」入口；代装走 npm 通道', () => {
    expect(paneSource).toContain("const missingManagers = computed(() => (listData.value?.managers ?? []).filter((m) => !m.available))")
    expect(paneTemplate).toContain('{{ missingManagerNote(m.manager, npmAvailable) }}')
    expect(paneTemplate).toContain(`openInstall({ kind: 'proxy', name: m.manager === 'pnpm' ? 'pnpm' : 'bun' })`)
    expect(paneSource).toContain("installMode.value.kind === 'proxy' ? 'npm' : currentManager.value")
  })

  it('代装入口只在 bun / pnpm 且 npm 可用时出现：npm 自身缺席没有安装通道，只留说明', () => {
    // npm 自己未检出 → 没有「安装」（不能经 npm 装 npm）；此时 bun/pnpm 也不给入口
    expect(canProxyInstall('bun', true)).toBe(true)
    expect(canProxyInstall('pnpm', true)).toBe(true)
    expect(canProxyInstall('npm', true)).toBe(false)
    expect(canProxyInstall('bun', false)).toBe(false)
    expect(canProxyInstall('pnpm', false)).toBe(false)
    expect(missingManagerNote('npm', false)).toBe('未检测到 npm，重新安装 Node 后可恢复')
    expect(missingManagerNote('bun', false)).toBe('未检测到 bun，需先有 npm 才能由面板安装')
    expect(missingManagerNote('pnpm', true)).toBe('未检测到 pnpm')
    // 模板里按钮受同一判定门控（不是只看角色）
    expect(paneTemplate).toMatch(
      /<n-button\s+v-if="authStore\.isAdmin && canProxyInstall\(m\.manager, npmAvailable\)"/
    )
    // 后端同口径：清单请求省略 manager 且默认管理器未检出时退到第一个检出的候选（跨层）
    expect(backendPackage).toContain('func (s *Service) resolveListFallback(')
    expect(backendPackage).toContain('if ec != nil && manager == "" {')
  })

  it('代装完成：目录取任务输出 [note] 注记，取不到不虚构；如实告知需自行加入 PATH', () => {
    // 终态回调只重拉清单与出提示：不再发起安装、也不碰 shell 配置
    const settled = setupFn(paneSource, 'function onTaskSettled(')
    expect(settled).not.toContain('envPackageInstall(')
    expect(settled).toContain('message.success(proxyInstallDoneText(')
    expect(proxyInstallDoneText('pnpm', '/root/.local/share/pnpm')).toBe(
      '已安装 pnpm。它的全局命令目录是 /root/.local/share/pnpm，在终端里直接使用需要把该目录加入 PATH'
    )
    expect(proxyInstallDoneText('bun', '')).toBe('已安装 bun')
  })
})

describe('⑩ PHP 扩展生效提示（不自动重启）', () => {
  it('终态提示条内「重启服务」经二次确认，复用页面的服务重启；终态回调不触发重启', () => {
    expect(paneTemplate).toContain('确认重启 PHP-FPM？服务将短暂中断。')
    expect(paneTemplate).toContain('@positive-click="emit(\'restart-service\')"')
    expect(setupFn(paneSource, 'function onTaskSettled(')).not.toContain('restart-service')
    expect(detailSource).toContain(`@restart-service="onServiceOp('restart')"`)
  })

  it('服务未运行时改提示下次启动生效，不渲染重启按钮', () => {
    expect(paneTemplate).toContain('<div v-if="serviceRunning === true && authStore.isAdmin" class="alert-actions">')
    expect(phpExtEffectText(true)).toBe('如需让扩展生效，请重启 PHP-FPM 服务')
    expect(phpExtEffectText(false)).toBe('服务当前未运行，扩展将在服务下次启动时生效')
    expect(phpExtEffectText(null)).toBe('服务当前未运行，扩展将在服务下次启动时生效')
  })

  it('php -m 参考区仅 php_fpm 且 loadedExtensions 非 null 时渲染', () => {
    expect(paneTemplate).toContain('v-if="envType === \'php_fpm\' && listData?.loadedExtensions != null"')
    expect(paneTemplate).toContain('已加载扩展（php -m）')
  })

  it('常驻结果条只用于失败原因与 PHP 生效提示；其余成功只弹提示条（不留多余的「完成」横幅）', () => {
    expect(paneTemplate).toContain(
      `v-if="settled !== null && (settled.status !== 'succeeded' || envType === 'php_fpm')"`
    )
    const settled = setupFn(paneSource, 'function onTaskSettled(')
    expect(settled).toContain("if (props.envType !== 'php_fpm') message.success(packageTaskDoneText(task))")
  })
})

describe('⑮ 视觉约定（沿用控制室主题轮与全仓惯例）', () => {
  it('二级管理器页签用分段型：深色主题下选中项为实底，不会看反（PageSpec 写的卡片型在深色下未选中项反而更亮）', () => {
    expect(paneSource).toContain(`v-model:value="managerTab" type="segment" size="small"`)
    expect(paneSource).not.toContain('type="card"')
  })

  it('行内「卸载」为描边按钮：危险操作按钮一律 ghost，与全仓惯例一致（实心红一排会抢过主题）', () => {
    expect(paneSource).not.toMatch(/type: 'error',\s+disabled/)
    expect(paneSource).not.toMatch(/type: 'error', disabled/)
    expect((paneSource.match(/type: 'error',\s+ghost: true/g) ?? []).length).toBe(2)
  })

  it('页签内样式只用主题令牌，不写死色值', () => {
    const style = paneSource.slice(paneSource.indexOf('<style scoped>'))
    expect(style).not.toMatch(/#[0-9a-fA-F]{3,8}\b/)
    expect(style).not.toMatch(/rgba?\(/)
    expect(style).toContain('var(--dg-font-mono)')
  })
})

describe('⑪ 指定版本（按需联网查询）', () => {
  it('「查看可用版本」才发起查询；包名不过白名单时按钮禁用', () => {
    expect(paneTemplate).toContain(':disabled="!nameLocked && !nameValid" @click="loadVersions">{{ t(\'查看可用版本\') }}</n-button>')
    expect(setupFn(paneSource, 'async function loadVersions(')).toContain('await envPackageVersions(')
    // 清单与页签挂载都不预取版本
    expect(setupFn(paneSource, 'async function loadList(')).not.toContain('envPackageVersions(')
    expect(setupFn(paneSource, 'async function enter(')).not.toContain('envPackageVersions(')
  })

  it('查询失败 → 弹窗内「查不到可用版本」+ 原因 + 重试，不弹全局错误、不影响不指定版本直接安装', () => {
    expect(setupFn(paneSource, 'async function loadVersions(')).toContain("versionsError.value = e instanceof ApiError ? reasonOf(e.data, t('请稍后重试')) : t('请稍后重试')")
    expect(paneTemplate).toContain(':title="t(\'查不到可用版本\')"')
    const seg = paneTemplate.slice(paneTemplate.indexOf(':title="t(\'查不到可用版本\')"'))
    expect(seg.slice(0, 400)).toContain('@click="loadVersions">{{ t(\'重试\') }}</n-button>')
  })

  it('切换版本：必须选一个非当前版本才能确认；更旧版本弹窗内提示；标注取服务端 relation', () => {
    const can = setupFn(paneSource, 'const canConfirm = computed(')
    expect(can).toContain("installMode.value.kind === 'switch' && (installVersion.value === null || installVersion.value === currentVersion.value)")
    expect(paneSource).toContain("if (mode.kind === 'switch') void loadVersions()")
    expect(paneTemplate).toContain("v-if=\"selectedVersion?.relation === 'older'\" class=\"field-warn\">{{ t('注意：这一版比当前版本旧') }}")
    expect(paneSource).toContain('const tag = versionRelationLabel(v.relation)')
    expect(paneSource).toContain("t('确认安装 {version}', { version: installVersion.value })")
  })

  it('改包名后此前的版本查询结果作废（重新查询，不沿用别的包的版本）', () => {
    const w = paneSource.slice(paneSource.indexOf('watch(installName, () => {'))
    expect(w.slice(0, 200)).toContain('resetVersionState()')
  })
})

describe('⑫ 错误分流（说人话）', () => {
  it('ENV_003 按 taskScope 区分「环境任务 / 包操作任务」并引导查看对应类型的任务', () => {
    const fn = setupFn(paneSource, 'function handleWriteError(')
    expect(fn).toContain("const scope = (e.data as Record<string, unknown> | null)?.taskScope")
    expect(fn).toContain("t('该环境已有包操作任务进行中') : t('该环境已有环境任务进行中')")
    expect(fn).toContain("emit('view-task', taskId, kind)")
    // 设置页与列表页的环境级操作同样按作用域分流
    for (const [name, src] of [
      ['detail', detailSource],
      ['index', indexSource]
    ] as const) {
      expect(src, name).toContain("const kind = data?.taskScope === 'package' ? 'package' : 'env'")
      expect(src, name).toContain("t('该环境已有包操作任务进行中') : t('该环境已有环境任务进行中')")
      expect(src, name).not.toContain("message.error('该环境已有任务进行中')")
    }
  })

  it('ENV_011 / ENV_009 / ENV_004 / ENV_012 各自落位', () => {
    const fn = setupFn(paneSource, 'function handleWriteError(')
    expect(fn).toContain("message.error(t('该包管理器已有任务进行中'))")
    expect(fn).toContain("e.is('ENV_009') || e.is('ENV_001')")
    expect(fn).toContain("message.error(t('包管理器不可用：{reason}', { reason: reasonOf(e.data, t('未检出命令')) }))")
    expect(fn).toContain("message.error(t('环境未安装'))")
    expect(fn).toContain("t('包未安装：{name}', { name })")
    // 包未安装 → 提示并刷新清单
    const env12 = fn.slice(fn.indexOf("e.is('ENV_012')"))
    expect(env12.slice(0, 400)).toContain('void loadList()')
  })

  it('ENV_009 → 页签内警示条 + 原因 + 写入口禁用；ENV_010 → 加载失败态 + 重试', () => {
    const load = setupFn(paneSource, 'async function loadList(')
    expect(load).toContain("managerUnavailable.value = reasonOf(e.data, t('包管理器不可用'))")
    expect(paneTemplate).toContain('v-else-if="managerUnavailable !== null" type="warning" class="pkg-alert" :title="t(\'包管理器不可用\')"')
    expect(paneTemplate).toContain('{{ managerUnavailable }}')
    expect(paneTemplate).toContain('v-else-if="listError !== null" status="error" :title="t(\'包清单加载失败\')" :description="listError"')
  })

  it('AUTH_012 字段级提示落在弹窗对应控件下方（不再重复弹提示）', () => {
    const fn = setupFn(paneSource, 'function handleWriteError(')
    const seg = fn.slice(fn.indexOf("e.is('AUTH_012')"))
    expect(seg).toContain("if (f.field === 'packageName') nameFieldError.value = f.message")
    expect(seg).toContain("if (f.field === 'version') versionFieldError.value = f.message")
    expect(seg.slice(0, seg.indexOf('return'))).not.toContain('message.')
  })
})

describe('⑬ 任务 Drawer（环境任务 / 包任务）', () => {
  it('顶部类型切换；默认「环境任务」，父组件经 v-model:kind 定位', () => {
    expect(drawerSource).toContain("const kind = defineModel<'env' | 'package'>('kind', { default: 'env' })")
    expect(drawerTemplate).toContain('<n-tab-pane name="env" :tab="t(\'环境任务\')">')
    expect(drawerTemplate).toContain('<n-tab-pane name="package" :tab="t(\'包任务\')">')
    expect(drawerTemplate).toContain('<env-package-task-panel />')
    expect(drawerSource).toContain(`@update:value="onKindChange"`)
    expect(setupFn(drawerSource, 'function onKindChange(')).toContain('void store.loadPackageTasks(1)')
    for (const [name, src] of [
      ['detail', detailSource],
      ['index', indexSource]
    ] as const) {
      expect(src, name).toContain('v-model:kind="drawerKind"')
    }
  })

  it('「包任务历史」入口直接定位到包任务', () => {
    expect(paneTemplate).toContain('@click="emit(\'open-history\')">{{ t(\'包任务历史\') }}</n-button>')
    expect(detailSource).toContain(`@open-history="openTaskDrawer('package')"`)
    expect(setupFn(detailSource, 'function openTaskDrawer(')).toContain("const load = kind === 'package' ? store.loadPackageTasks(1) : store.loadTasks(1)")
  })

  it('包任务列表：序号 + ID 链接、管理器/包名列、无「引导」列；包名简写与目标版本后缀', () => {
    const cols = bodyOf(columnsSource, 'packageTaskColumns')
    expect(cols).toContain("{ title: t('序号'), key: 'index', width: 60")
    expect(cols).toContain("title: 'ID'")
    expect(cols).toContain("dictItem(PACKAGE_MANAGER, row.manager).label")
    expect(cols).toContain("dictItem(ENV_PACKAGE_TASK_ACTION, row.action).label")
    expect(cols).not.toContain('引导')
    expect(cols).not.toContain('bootstrap')
    expect(packageNamesText({ packageNames: ['typescript'], version: '5.6.3' })).toBe('typescript@5.6.3')
    expect(packageNamesText({ packageNames: ['a', 'b', 'c'], version: null })).toBe('a、b 等 3 个')
    expect(panelTemplate).toContain('暂无包操作任务')
    expect(panelTemplate).toContain('从上方任务列表点击「ID」查看')
  })

  it('包任务筛选：环境限三类、管理器五值、状态四值', () => {
    const m = columnsSource.match(/export const packageEnvTypeOptions: SelectOption\[\] = \((\[[^\]]+\]) as const\)/)
    expect(m?.[1]).toBe("['php_fpm', 'python', 'node']")
    expect(columnsSource).toContain('Object.keys(PACKAGE_MANAGER) as PackageManager[]')
    expect(panelTemplate).toContain(':options="statusOptions"')
  })
})

describe('⑭ 文案卫生与纯函数', () => {
  it('用户可见模板段无错误码字样、无感叹号、无 emoji、无内部术语', () => {
    for (const [name, tpl] of [
      ['pane', paneTemplate],
      ['panel', panelTemplate],
      ['drawer', drawerTemplate]
    ] as const) {
      expect(tpl.match(/[A-Z]+_\d{3}/g), name).toBeNull()
      expect(tpl.includes('！'), name).toBe(false)
      expect(tpl.match(/[\u{1F300}-\u{1FAFF}\u{2700}-\u{27BF}]/u), name).toBeNull()
      for (const term of ['在途', '幂等', '台账', '投影']) {
        expect(tpl.includes(term), `${name} 含「${term}」`).toBe(false)
      }
    }
  })

  it('validPackageName：pip / npm 系 / distro 白名单，首字符恒非连字符', () => {
    // pip
    expect(validPackageName('pip', 'requests')).toBe(true)
    expect(validPackageName('pip', 'Flask')).toBe(true)
    expect(validPackageName('pip', 'zope.interface')).toBe(true)
    expect(validPackageName('pip', 'requests-oauthlib')).toBe(true)
    expect(validPackageName('pip', '-r')).toBe(false)
    expect(validPackageName('pip', 'a'.repeat(129))).toBe(false)
    expect(validPackageName('pip', '')).toBe(false)
    // npm 系：范围包、点与下划线、~ 前缀；拒绝大写、空格、协议、选项形态
    for (const m of ['npm', 'bun', 'pnpm'] as const) {
      expect(validPackageName(m, 'typescript'), m).toBe(true)
      expect(validPackageName(m, '@vue/cli'), m).toBe(true)
      expect(validPackageName(m, '@babel/core'), m).toBe(true)
      expect(validPackageName(m, 'lodash._'), m).toBe(true)
      expect(validPackageName(m, '~pkg'), m).toBe(true)
      expect(validPackageName(m, '-typescript'), m).toBe(false)
      expect(validPackageName(m, 'TypeScript'), m).toBe(false)
      expect(validPackageName(m, '--registry=evil.example'), m).toBe(false)
      expect(validPackageName(m, 'a b'), m).toBe(false)
      expect(validPackageName(m, '@/cli'), m).toBe(false)
      expect(validPackageName(m, 'a'.repeat(215)), m).toBe(false)
    }
    // distro：带版本段与不带版本段都合法；拒绝选项形态
    expect(validPackageName('distro', 'php-redis')).toBe(true)
    expect(validPackageName('distro', 'php8.3-xdebug')).toBe(true)
    expect(validPackageName('distro', '-php-redis')).toBe(false)
  })

  it('validPackageName：distro 细则（php 前缀 + 版本段可选 + 扩展名）', () => {
    expect(validPackageName('distro', 'php-pecl-zip')).toBe(true)
    expect(validPackageName('distro', 'php')).toBe(false)
    expect(validPackageName('distro', 'php8.3')).toBe(false)
    expect(validPackageName('distro', '-php-redis')).toBe(false)
    expect(validPackageName('distro', 'php-Redis')).toBe(false)
    // 输入首尾空白不算包名的一部分
    expect(validPackageName('npm', '  typescript ')).toBe(true)
    expect(validPackageName('npm', ' ')).toBe(false)
  })

  it('包名白名单与后端正则同源同值（跨层：逐条比对字面量）', () => {
    const feNpm = metaSource.match(/const NPM_NAME_RE = \/(.+)\/\n/)?.[1] ?? ''
    const beNpm = backendPackage.match(/var npmPackageNameRe = regexp\.MustCompile\(`(.+)`\)/)?.[1] ?? ''
    expect(feNpm.replace(/\\\//g, '/')).toBe(beNpm)
    const fePip = metaSource.match(/pip: \/(.+)\/,\n/)?.[1] ?? ''
    const bePip = backendPackage.match(/ManagerPip:\s+regexp\.MustCompile\(`(.+)`\)/)?.[1] ?? ''
    expect(fePip).toBe(bePip)
    const feDistro = metaSource.match(/distro: \/(.+)\/\n/)?.[1] ?? ''
    const beDistro = backendPackage.match(/ManagerDistro: regexp\.MustCompile\(`(.+)`\)/)?.[1] ?? ''
    expect(feDistro).toBe(beDistro)
    // 长度上限同值
    expect(backendPackage).toContain('len(name) <= 128')
    expect(backendPackage).toContain('len(name) <= 214')
    expect(metaSource).toContain('t.length <= 128')
    expect(metaSource).toContain('t.length <= 214')
  })

  it('versionRelationLabel：取服务端 relation，null 不虚构', () => {
    expect(versionRelationLabel('same')).toBe('当前')
    expect(versionRelationLabel('newer')).toBe('更新')
    expect(versionRelationLabel('older')).toBe('更旧')
    expect(versionRelationLabel(null)).toBe('')
  })

  it('globalCommandDirOf：取 [note] 注记行里的目录；没有注记返回空串', () => {
    const tail = '[upgrade]\nadded 1 package\n[note] 全局命令目录：/root/.local/share/pnpm；在终端里直接使用需自行加入 PATH\n'
    expect(globalCommandDirOf(tail)).toBe('/root/.local/share/pnpm')
    expect(globalCommandDirOf('added 1 package')).toBe('')
    expect(globalCommandDirOf('[note] 该系统的 Python 受发行版保护，面板以系统级方式安装')).toBe('')
  })

  it('isProxyInstallTask：仅 npm 通道安装 bun/pnpm 本体', () => {
    expect(isProxyInstallTask(taskOf({ packageNames: ['pnpm'] }))).toBe(true)
    expect(isProxyInstallTask(taskOf({ packageNames: ['bun'] }))).toBe(true)
    expect(isProxyInstallTask(taskOf({ packageNames: ['typescript'] }))).toBe(false)
    expect(isProxyInstallTask(taskOf({ packageNames: ['pnpm'], manager: 'pnpm' }))).toBe(false)
    expect(isProxyInstallTask(taskOf({ packageNames: ['pnpm'], action: 'uninstall' }))).toBe(false)
  })

  it('packageNamesBrief / inFlightBannerText / 结果文案', () => {
    expect(packageNamesBrief(['a'])).toBe('a')
    expect(packageNamesBrief(['a', 'b'])).toBe('a、b')
    expect(packageNamesBrief(['a', 'b', 'c', 'd'])).toBe('a、b 等 4 个')
    expect(inFlightBannerText('install', ['typescript'], null)).toBe('安装 typescript 进行中')
    expect(inFlightBannerText('install', ['typescript'], '5.6.3')).toBe('安装 typescript 5.6.3 进行中')
    expect(inFlightBannerText('uninstall', ['a', 'b', 'c'], null)).toBe('卸载 a、b 等 3 个 进行中')
    expect(packageTaskDoneText(taskOf())).toBe('安装 typescript 完成')
    expect(packageTaskDoneText(taskOf({ action: 'upgrade', version: '5.7.0' }))).toBe('升级 typescript 5.7.0 完成')
    expect(packageTaskFailedText(taskOf({ action: 'uninstall', packageNames: ['a', 'b'], status: 'failed' }))).toBe('卸载 a、b 失败')
  })

  it('managerLabel：distro 带上实际族，其余为管理器名', () => {
    expect(managerLabel('distro', 'apt')).toBe('系统包管理器（apt）')
    expect(managerLabel('distro', null)).toBe('系统包管理器')
    expect(managerLabel('pip', 'apt')).toBe('pip')
    expect(managerLabel('pnpm', null)).toBe('pnpm')
  })

  it('安装弹窗文案按管理器区分；规则说明与占位符', () => {
    expect(installNoteText('pip')).toBe('安装到系统 Python（python3 -m pip），不指定版本时装最新版')
    expect(installNoteText('npm')).toBe('全局安装（-g），不指定版本时装最新版')
    expect(installNoteText('bun')).toBe('全局安装（-g），不指定版本时装最新版')
    expect(installNoteText('distro')).toContain('phpX.Y-redis')
    expect(packageNamePlaceholder('pip')).toBe('如 requests')
    expect(packageNamePlaceholder('distro')).toBe('如 php-xdebug')
    expect(packageNamePlaceholder('npm')).toBe('如 yarn')
    for (const m of ['npm', 'bun', 'pnpm', 'pip', 'distro'] as const) {
      expect(packageNameRuleText(m).length).toBeGreaterThan(0)
      expect(packageNameRuleText(m)).not.toContain('！')
    }
  })

  it('matchPackageFilter：大小写不敏感的包含匹配（本地筛选，不请求服务端）', () => {
    expect(matchPackageFilter('@vue/cli', 'VUE')).toBe(true)
    expect(matchPackageFilter('php8.3-redis', ' redis')).toBe(true)
    expect(matchPackageFilter('typescript', '')).toBe(true)
    expect(matchPackageFilter('typescript', 'yarn')).toBe(false)
    // 筛选只过滤显示：清单接口没有筛选参数
    expect(bodyOf(apiSource, 'envPackageList')).not.toContain('keyword')
    expect(bodyOf(apiSource, 'envPackageList')).not.toContain('filter')
  })
})

/** ---- fix 轮（2026-12-10，随下一版）：版本稳定优先 / PHP 空态 / 设置数字控件 ---- */

const backendVersions = readFileSync(path.join(BACKEND, 'service/envmgmt/package_versions.go'), 'utf8')
const backendConfig = readFileSync(path.join(BACKEND, 'service/envmgmt/config.go'), 'utf8')

describe('fix 轮（2026-12-10）：版本稳定优先、PHP 空态、设置数字控件', () => {
  it('版本分组：稳定版在前、测试版在后，标记来自后端 prerelease（api-env-mgmt v1.10）', () => {
    expect(paneSource).toContain('stable = vs.filter((v) => !v.prerelease)')
    expect(paneSource).toContain('稳定版')
    expect(paneSource).toContain('测试版（预发布）')
    expect(typesSource).toContain('prerelease: boolean')
    expect(backendVersions).toContain('json:"prerelease"')
    expect(backendVersions).toContain('list = stableFirst(reverseStrings(reg.Versions))')
    expect(backendVersions).toContain('func isNpmPrerelease')
  })

  it('PHP 空清单：loadedExtensions 有值时给解释性空态，不再是通用「清单为空」', () => {
    expect(paneSource).toContain("props.envType === 'php_fpm' && (listData.value.loadedExtensions?.length ?? 0) > 0")
    expect(paneSource).toContain('还没有安装任何 PHP 扩展包')
    expect(paneSource).toContain('不能单独卸载')
  })

  it('设置：带单位的大小字段=数字输入 + 固定 MB 后缀；单位不进输入框（api-env-mgmt v1.10）', () => {
    expect(typesSource).toContain('unit?: string')
    expect(detailSource).toContain("settingControl(s) === 'number'")
    expect(detailSource).toContain(':show-button="false"')
    expect(detailSource).toContain('num-unit')
    expect(detailSource).toContain('function numberValueOf')
    // 后端：读剥单位（profile）、写补单位（save）两处接线都在
    expect(backendConfig).toContain('Value: displaySettingValue(d.Unit, val)')
    expect(backendConfig).toContain('v = storeSettingValue(d.Unit, v)')
    expect(backendConfig).toContain('Unit: d.Unit,')
  })
})
