/**
 * server-security 交付结构断言（PageSpec admin/readonly v1.0 + 前端契约 v1.0）：
 * - 路由 /security（permission security.view）+ Vite dev proxy /security（bypass 保留 SPA 路由）+ 菜单图标 shield；
 * - 7 页签顺序与 key、按需挂载（display-directive=show）、readonly 负空间（canManage 门控）；
 * - 41 接口函数全部接线（读 15 在 store / 写 26 在 views）、两步强确认（首次 confirmDanger=false →
 *   SEC_004 → DangerConfirmModal → confirmDanger=true + 勾选标记）、2s 轮询与卸载清理；
 * - 脱敏与安全纪律（无 v-html、无直接 fetch/axios、密码不落存储、无导出/下载入口）；
 * - i18n 分组注册与无冲突/无中文残留。
 */
import { existsSync, readFileSync, readdirSync, statSync } from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
import indexSource from '../index.vue?raw'
import sshSource from '../tabs/SshTab.vue?raw'
import fail2banSource from '../tabs/Fail2banTab.vue?raw'
import usersSource from '../tabs/UsersTab.vue?raw'
import sudoSource from '../tabs/SudoTab.vue?raw'
import checkSource from '../tabs/CheckTab.vue?raw'
import updatesSource from '../tabs/UpdatesTab.vue?raw'
import tasksSource from '../tabs/TasksTab.vue?raw'
import actionSource from '../useSecurityAction.ts?raw'
import storeSource from '@/stores/security.ts?raw'
import pollingSource from '@/composables/useSecurityTaskPolling.ts?raw'
import { DICTIONARY_GROUPS, EN_US_DICT, detectDictionaryConflicts } from '@/i18n/locales/en-US'

const FRONTEND_ROOT = path.resolve(__dirname, '../../../..')
const VIEWS_DIR = path.resolve(__dirname, '..')

function readFrontend(rel: string): string {
  return readFileSync(path.join(FRONTEND_ROOT, rel), 'utf8')
}

function walk(dir: string, out: string[] = []): string[] {
  for (const name of readdirSync(dir)) {
    const p = path.join(dir, name)
    if (statSync(p).isDirectory()) {
      if (name !== '__tests__') walk(p, out)
    } else if (p.endsWith('.vue') || p.endsWith('.ts')) {
      out.push(p)
    }
  }
  return out
}

const GET_ACTIONS = [
  'securityTaskList',
  'securityTaskDetail',
  'securitySshStatus',
  'securitySshConfig',
  'securitySshKeyList',
  'securityFail2banStatus',
  'securityFail2banLogs',
  'securityJailGet',
  'securityBanList',
  'securityUserList',
  'securityUserDetail',
  'securityGroupList',
  'securitySudoList',
  'securityCheckScan',
  'securityUpdateList'
]

const POST_ACTIONS = [
  'securitySshUpdate',
  'securitySshKeyAdd',
  'securitySshKeyDelete',
  'securitySshKeyFixPermissions',
  'securityFail2banInstall',
  'securityFail2banStart',
  'securityFail2banStop',
  'securityFail2banRestart',
  'securityFail2banEnable',
  'securityFail2banDisable',
  'securityJailUpdate',
  'securityBanUnban',
  'securityUserCreate',
  'securityUserDelete',
  'securityUserLock',
  'securityUserUnlock',
  'securityUserResetPassword',
  'securityGroupCreate',
  'securityGroupDelete',
  'securityGroupAddMember',
  'securityGroupRemoveMember',
  'securitySudoSave',
  'securitySudoDelete',
  'securityCheckFix',
  'securityUpdateRefresh',
  'securityUpdateInstall'
]

function allViewFiles(): string[] {
  return walk(VIEWS_DIR).filter((p) => !p.endsWith('.test.ts'))
}

const VIEW_SOURCES = allViewFiles()
  .map((p) => readFileSync(p, 'utf8'))
  .join('\n')

/** 剔除注释（注释可引用设计术语，非用户可见/运行期渲染） */
function stripComments(text: string): string {
  return text
    .replace(/\/\*[\s\S]*?\*\//g, ' ')
    .replace(/<!--[\s\S]*?-->/g, ' ')
    .replace(/(^|\s)\/\/.*$/gm, '$1 ')
}

describe('路由 / 代理 / 菜单图标（PageSpec 第 7 节 + api D-17 / B.2）', () => {
  const routerSource = readFrontend('src/router/index.ts')
  const viteSource = readFrontend('vite.config.ts')
  const layoutSource = readFrontend('src/layouts/MainLayout.vue')

  it('路由 /security：name=security，懒加载 views/security/index.vue，meta title 服务器安全 + permission security.view', () => {
    expect(routerSource).toContain("path: 'security'")
    expect(routerSource).toContain("name: 'security'")
    expect(routerSource).toContain("import('@/views/security/index.vue')")
    expect(routerSource).toContain("meta: { title: '服务器安全', permission: 'security.view' }")
  })

  it('Vite proxy /security：bypass 只代理 /security/… 接口，直达页面 /security 交回 Vite', () => {
    expect(viteSource).toContain("'/security': {")
    expect(viteSource).toContain("if (!url.startsWith('/security/')) return url")
    expect(viteSource).toContain('changeOrigin: true')
  })

  it('侧边菜单图标 shield 映射在位（MainLayout 已有，零新增映射）', () => {
    expect(layoutSource).toContain('shield: ShieldCheckmarkOutline')
    expect(layoutSource).toContain('MENU_ICONS[name] ?? AppsOutline')
  })
})

describe('页面容器 index.vue 与七页签（PageSpec 4.1 / §2.2）', () => {
  it('7 页签顺序 ssh → fail2ban → users → sudo → check → updates → tasks', () => {
    const keys = [...indexSource.matchAll(/\{ key: '([a-z0-9]+)', label: '[^']+' \}/g)].map((m) => m[1])
    expect(keys).toEqual(['ssh', 'fail2ban', 'users', 'sudo', 'check', 'updates', 'tasks'])
  })

  it('页签文案与页面标题 / 说明条', () => {
    for (const label of ['SSH 防护', '登录防护', '系统用户', '用户组与 sudo', '安全巡检', '安全更新', '任务记录']) {
      expect(indexSource).toContain(`label: '${label}'`)
    }
    expect(indexSource).toContain("t('服务器安全')")
    expect(indexSource).toContain('管理 SSH 登录、fail2ban 登录防护')
  })

  it('?tab= 直达：7 值白名单 + 非法值回落 ssh + router.replace 写回地址栏', () => {
    expect(indexSource).toContain("route.query.tab")
    expect(indexSource).toContain('function tabFromQuery')
    expect(indexSource).toContain("router.replace({ query: { ...route.query, tab: tab === 'ssh' ? undefined : tab } })")
  })

  it('display-directive="show"：进入页签才挂载、切走保留已加载数据', () => {
    expect(indexSource).toContain('display-directive="show"')
  })

  it('页头在途任务横幅 + 进入页面 loadInFlight + 卸载清理轮询（dispose/closeTask）', () => {
    expect(indexSource).toContain('store.inFlightTaskId !== null')
    expect(indexSource).toContain('viewInFlightTask')
    expect(indexSource).toContain('store.loadInFlight()')
    expect(indexSource).toContain('store.closeTask()')
    expect(indexSource).toContain('store.dispose()')
    expect(indexSource).toContain('onUnmounted(')
  })

  it('终态 toast：成功「任务完成」/ 失败「任务失败：{error}」', () => {
    expect(indexSource).toContain("t('任务完成')")
    expect(indexSource).toContain("t('任务失败：{error}'")
  })
})

describe('文件落点齐全（frontend-contract §1.2 / §2.2）', () => {
  const required = [
    'index.vue',
    'securityMeta.ts',
    'useSecurityAction.ts',
    'tabs/SshTab.vue',
    'tabs/Fail2banTab.vue',
    'tabs/UsersTab.vue',
    'tabs/SudoTab.vue',
    'tabs/CheckTab.vue',
    'tabs/UpdatesTab.vue',
    'tabs/TasksTab.vue',
    'components/DangerConfirmModal.vue',
    'components/SshConfigViewer.vue',
    'components/SshKeyPanel.vue',
    'components/Fail2banLogs.vue',
    'components/JailForm.vue',
    'components/BanTable.vue',
    'components/UserDetailDrawer.vue',
    'components/UserCreateModal.vue',
    'components/UserResetPasswordModal.vue',
    'components/GroupPanel.vue',
    'components/SudoGrantForm.vue',
    'components/CheckItemTable.vue',
    'components/TaskDetailDrawer.vue'
  ]
  it('views/security 下 23 个文件全部存在', () => {
    for (const rel of required) {
      expect(existsSync(path.join(VIEWS_DIR, rel)), rel).toBe(true)
    }
  })

  it('shared 层文件存在：types/security.ts、api/security.ts、stores/security.ts、composables/useSecurityTaskPolling.ts', () => {
    for (const rel of [
      'src/types/security.ts',
      'src/api/security.ts',
      'src/stores/security.ts',
      'src/composables/useSecurityTaskPolling.ts',
      'src/i18n/locales/en-US/security.ts'
    ]) {
      expect(existsSync(path.join(FRONTEND_ROOT, rel)), rel).toBe(true)
    }
  })
})

describe('41 接口接线：读 15 在 store / 写 26 在 views', () => {
  it('15 个读接口函数全部在 stores/security.ts 调用', () => {
    for (const fn of GET_ACTIONS) {
      expect(storeSource, fn).toContain(`${fn}(`)
    }
  })

  it('26 个写接口函数全部在 views/security 中被调用', () => {
    for (const fn of POST_ACTIONS) {
      expect(VIEW_SOURCES, fn).toContain(fn)
    }
  })

  it('views 不直接 import api/http 的 fetch；所有写调用经 api/security 导出函数', () => {
    expect(VIEW_SOURCES).not.toContain('fetch(')
    expect(VIEW_SOURCES).not.toContain('axios')
    expect(VIEW_SOURCES).not.toContain("from '@/api/http'")
  })
})

describe('两步强确认与统一错误入口（PageSpec 1.1 / §6.1.2）', () => {
  it('runWrite 首次不带 confirmDanger；SEC_004 → 打开确认弹层并记录重试', () => {
    expect(actionSource).toContain('const result = await options.submit(false, {})')
    expect(actionSource).toContain("if (view.code === 'SEC_004')")
    expect(actionSource).toContain('openConfirm(options, view)')
    expect(actionSource).toContain('confirmDanger')
    expect(actionSource).toContain('SecurityConfirmFlags')
    expect(actionSource).toContain('flags: SecurityConfirmFlags')
  })

  it('确认后带 confirmDanger:true + 勾选标记重试同一请求', () => {
    expect(actionSource).toContain('await p.submit(true, flags)')
    expect(actionSource).toContain('confirmExecute')
    expect(actionSource).toContain('cancelConfirm')
  })

  it('DangerConfirmModal：risks[].message 原样展示 + 两个条件必选勾选 + 未勾选禁用确认', () => {
    const modal = readFileSync(path.join(VIEWS_DIR, 'components/DangerConfirmModal.vue'), 'utf8')
    expect(modal).toContain('risk.message')
    expect(modal).toContain('我确认当前没有可用公钥，仍要关闭密码登录')
    expect(modal).toContain('我确认同时删除该用户的家目录')
    expect(modal).toContain('canConfirm')
    expect(modal).toContain(':disabled="!canConfirm"')
    expect(modal).toContain('needNoKeysAck')
    expect(modal).toContain('needRemoveHomeConfirm')
  })

  it('错误分流锚点：回滚持久提示 / 回滚失败不可遮罩关闭 / SEC_035 / SEC_040 / SEC_041 / SEC_042', () => {
    expect(actionSource).toContain("'SEC_007'")
    expect(actionSource).toContain("'SEC_010'")
    expect(actionSource).toContain('closable: false')
    expect(actionSource).toContain('maskClosable: false')
    expect(actionSource).toContain("case 'SEC_035'")
    expect(actionSource).toContain("case 'SEC_040'")
    expect(actionSource).toContain("case 'SEC_041'")
    expect(actionSource).toContain("case 'SEC_042'")
    expect(actionSource).toContain('isGloballyHandledCode')
    expect(actionSource).toContain('formErrors')
  })

  it('26 个写动作全部走 runWrite（两步强确认）；硬拒绝 SEC_011/012 在 SSH 表单行内', () => {
    const files = allViewFiles().filter((p) => p.endsWith('.vue'))
    for (const fn of POST_ACTIONS) {
      const owner = files.find((p) => readFileSync(p, 'utf8').includes(fn))
      expect(owner, fn).toBeDefined()
      const src = readFileSync(owner as string, 'utf8')
      expect(src, `${fn} 未走 runWrite`).toContain('runWrite')
      expect(src, `${fn} 未拼接 confirmDanger`).toContain('confirmDanger: true')
    }
    expect(sshSource).toContain("view.code === 'SEC_011'")
    expect(sshSource).toContain("view.code === 'SEC_012'")
    expect(sshSource).toContain('sshErrors.port')
  })

  it('SSH 风险勾选 acknowledgeNoKeys 仅确认后追加（false 时不带）', () => {
    expect(sshSource).toContain('flags.acknowledgeNoKeys === true')
    expect(sshSource).toContain('acknowledgeNoKeys: true')
    const checkTable = readSource('tabs/CheckTab.vue')
    expect(checkTable).toContain('flags.acknowledgeNoKeys === true')
  })

  it('删除用户 removeHome 需 confirmRemoveHome', () => {
    expect(usersSource).toContain('confirmRemoveHome: true')
    expect(usersSource).toContain('removeHome')
  })
})

function readSource(rel: string): string {
  return readFileSync(path.join(VIEWS_DIR, rel), 'utf8')
}

describe('readonly 负空间（PageSpec readonly 第 2 节 26 项）', () => {
  it('六个系统/写页签均以 authStore.can(security.manage) 门控写入口', () => {
    for (const [name, src] of [
      ['SshTab', sshSource],
      ['Fail2banTab', fail2banSource],
      ['UsersTab', usersSource],
      ['SudoTab', sudoSource],
      ['CheckTab', checkSource],
      ['UpdatesTab', updatesSource]
    ] as const) {
      expect(src, name).toContain("authStore.can('security.manage')")
      expect(src, name).toContain('canManage')
    }
  })

  it('SSH：编辑表单仅 canManage 且已安装渲染；公钥面板写按钮 canManage 门控', () => {
    expect(sshSource).toContain('v-if="canManage && sshd !== null && sshd.installed"')
    const panel = readSource('components/SshKeyPanel.vue')
    expect(panel).toContain('if (canManage.value && !u.permission.symlinkBlocked)')
    expect(panel).toContain('v-if="canManage"')
  })

  it('fail2ban：安装/服务操作按钮仅 admin；readonly 无安装进度区', () => {
    expect(fail2banSource).toContain('<div v-if="canManage" class="sec-install-bar">')
    expect(fail2banSource).toContain('<n-space v-if="canManage"')
    expect(fail2banSource).toContain('canManage && installTaskId !== null')
  })

  it('users：无新建/操作列写按钮给 readonly；详情 Drawer 底部操作区 admin 且 isRegular', () => {
    expect(usersSource).toContain('v-if="canManage" type="primary" size="small"')
    expect(usersSource).toContain('if (canManage.value && row.isRegular)')
    const drawer = readSource('components/UserDetailDrawer.vue')
    expect(drawer).toContain('v-if="canManage && detail !== null && detail.isRegular"')
  })

  it('sudo：新建/编辑/删除按钮 admin 且 managed；外部文件只读；巡检/更新无选择列与写按钮', () => {
    expect(sudoSource).toContain('if (!canManage.value || !row.managed)')
    expect(sudoSource).toContain('v-if="canManage && store.sudoList !== null && store.sudoList.dirAvailable"')
    expect(readSource('components/GroupPanel.vue')).toContain('if (!canManage.value || row.isSystem)')
    expect(checkSource).toContain('v-if="canManage"')
    expect(readSource('components/CheckItemTable.vue')).toContain('if (props.canManage)')
    expect(updatesSource).toContain('if (canManage.value)')
  })

  it('tasks 页签两角色同等可看（无写控件）；空态文案只读化', () => {
    expect(tasksSource).toContain('管理员安装 fail2ban 或安装安全更新后')
    expect(tasksSource).not.toContain('confirmDanger')
    expect(tasksSource).not.toContain('runWrite')
  })
})

describe('任务轮询与终态刷新（D4-4 / §6.1.6）', () => {
  it('store 使用 createSecurityTaskPoller + silent 轮询 + 共享句柄', () => {
    expect(storeSource).toContain('createSecurityTaskPoller')
    expect(storeSource).toContain('securityTaskDetail(taskId, { silent: true })')
    expect(storeSource).toContain('function syncPoll')
    expect(storeSource).toContain('function startPoll')
    expect(storeSource).toContain('function retryPoll')
    expect(storeSource).toContain('function dispose')
  })

  it('轮询器：2000ms / 3 次失败 / SEC_042 停止（源码锚点）', () => {
    expect(pollingSource).toContain('SECURITY_POLL_INTERVAL_MS')
    expect(pollingSource).toContain('SECURITY_POLL_MAX_FAILURES')
    expect(pollingSource).toContain("errorCodeOf(e) === 'SEC_042'")
    expect(pollingSource).toContain('clearInterval(timer)')
  })

  it('终态后关联页签刷新：fail2ban_install → fail2ban 数据；security_update_install → update 列表', () => {
    expect(fail2banSource).toContain("ev.action !== 'fail2ban_install'")
    expect(updatesSource).toContain("ev.action !== 'security_update_install'")
    expect(tasksSource).toContain('store.terminalEpoch')
  })

  it('安装任务终态：succeeded 提示 / failed 展示 task.error + 重新安装；pollFailed 可重试', () => {
    expect(fail2banSource).toContain("ev.status === 'succeeded'")
    expect(fail2banSource).toContain('installError')
    expect(fail2banSource).toContain('store.retryPoll()')
    expect(fail2banSource).toContain('重新安装')
  })
})

describe('敏感数据与安全纪律（FE-SEC-14）', () => {
  it('全部 views：无 v-html、无原生 alert/confirm、无 any、无其他组件库、无导出/下载', () => {
    for (const file of allViewFiles()) {
      const src = stripComments(readFileSync(file, 'utf8'))
      expect(src, file).not.toContain('v-html')
      expect(src, file).not.toMatch(/: any\b|as any\b/)
      expect(src, file).not.toMatch(/from '(antd|element-ui|element-plus|ant-design-vue)'/)
      expect(src, file).not.toMatch(/(^|\W)(alert|confirm)\(/)
      expect(src, file).not.toMatch(/\b(exportAuditLog|downloadFile|Blob\()/)
    }
  })

  it('重置密码弹窗：密码只在本组件 ref；成功/关闭/afterLeave/卸载清空；不写存储/console', () => {
    const modal = readSource('components/UserResetPasswordModal.vue')
    expect(modal).toContain('show-password-on="click"')
    expect(modal).toContain('clearSecrets')
    expect(modal).toContain('onUnmounted(')
    expect(modal).toContain('@after-leave="onAfterLeave"')
    const code = stripComments(modal)
    expect(code).not.toContain('localStorage')
    expect(code).not.toContain('sessionStorage')
    expect(code).not.toContain('console.')
    expect(code).not.toContain('useSecurityStore')
    // 密码不进入 risks 文案
    expect(code).not.toContain('risks')
  })

  it('公钥面板不展示公钥原文（添加后不回显、列表只显示类型/指纹/注释/行号）', () => {
    const panel = readSource('components/SshKeyPanel.vue')
    expect(panel).toContain('不显示公钥原文')
    expect(panel).toContain('addShow.value = false')
    expect(panel).toContain("publicKey.value = ''")
  })

  it('原文 / 日志 / 输出 / 证据 使用 pre 或文本插值（无 v-html）', () => {
    expect(readSource('components/SshConfigViewer.vue')).toContain('<pre class="sec-pre">{{ currentFile.content }}</pre>')
    expect(readSource('components/Fail2banLogs.vue')).toContain('<pre v-if="store.logs.lines.length > 0" class="sec-pre">')
    expect(readSource('components/TaskDetailDrawer.vue')).toContain('<pre v-if="detail.outputTail !== \'\'" class="sec-pre">{{ detail.outputTail }}</pre>')
  })

  it('示例地址仅使用文档保留值（203.0.113.10 / example.com）', () => {
    for (const file of allViewFiles()) {
      const src = stripComments(readFileSync(file, 'utf8'))
      const ips = src.match(/\b(?:\d{1,3}\.){3}\d{1,3}\b/g) ?? []
      for (const ip of ips) {
        expect(['203.0.113.10', '0.0.0.0'], `${file}: ${ip}`).toContain(ip)
      }
    }
  })
})

describe('i18n（FE-SEC-15）', () => {
  it('DICTIONARY_GROUPS 注册 security 分组、无空译文/中文残留、无冲突', () => {
    const group = DICTIONARY_GROUPS.security
    expect(group).toBeDefined()
    expect(Object.keys(group).length).toBeGreaterThan(400)
    for (const [key, value] of Object.entries(group)) {
      expect(value.trim(), `空译文: ${key}`).not.toBe('')
      expect(value, `译文含中文: ${key}`).not.toMatch(/[\u4e00-\u9fff]/)
    }
    expect(detectDictionaryConflicts(DICTIONARY_GROUPS)).toEqual([])
  })

  it('菜单标题「服务器安全」→ Server Security（core.ts）', () => {
    expect(EN_US_DICT['服务器安全']).toBe('Server Security')
  })

  it('页签文案在 en-US 字典中有译文', () => {
    for (const label of ['SSH 防护', '登录防护', '系统用户', '用户组与 sudo', '安全巡检', '安全更新', '任务记录']) {
      expect(EN_US_DICT[label], label).toBeDefined()
      expect(EN_US_DICT[label], label).not.toMatch(/[\u4e00-\u9fff]/)
    }
  })
})
