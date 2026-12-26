/**
 * v0.8.1 B4 account-auth 角色与权限管理（PageSpec admin v1.10 / readonly v1.8；api-account-auth.md v2.12）测试：
 *   ① API 层 5 个新 Action（roleList / permissionList / roleCreate / roleUpdate / roleDelete）
 *   ② 类型层与纯函数：SessionUser/UserListItem 扩展、RoleItem/PermissionItem、权限目录 42 键同步、
 *      implies 补齐与锁定、角色名称/说明校验、AUTH_019~023 文案、权限名回退表
 *   ③ authStore.can(permission)：内置 admin 全权 / readonly 仅查看键 / 自定义角色权限集合
 *   ④ 路由与菜单：/roles 路由 meta permission=account.role.manage + 守卫按 can 判定
 *   ⑤ 角色管理页与弹窗：内置角色无按钮、保留权限置灰、管理类自动含查看、至少 1 项、
 *      AUTH_022/AUTH_012 字段级、AUTH_023/AUTH_020 提示、删除被引用禁用 + AUTH_021
 *   ⑥ 用户管理角色展示与指派：roleName 列、新增用户弹窗角色下拉来自 roleList（内置标注）、失败降级可重试
 *   ⑦ 只读行为不变：权限判定仍隐藏既有写入口（用户/审计负空间）
 *   ⑧ 文案：新增源 t() 字面量键都在 EN_US_DICT 且英文不含中文
 */
import { afterEach, describe, expect, it } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import apiSource from '@/api/auth.ts?raw'
import typesSource from '@/types/auth.ts?raw'
import storeSource from '@/stores/auth.ts?raw'
import httpSource from '@/api/http.ts?raw'
import routerSource from '@/router/index.ts?raw'
import rolePageSource from '../role-list/index.vue?raw'
import roleModalSource from '../role-list/components/RoleFormModal.vue?raw'
import userListSource from '../user-list/index.vue?raw'
import userCreateSource from '../user-list/components/UserCreateModal.vue?raw'
import auditListSource from '../audit-log-list/index.vue?raw'
import enumsSource from '@/types/enums.ts?raw'
import { EN_US_DICT } from '@/i18n/locales/en-US'
import { resetLang, setLang } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import {
  PERMISSION_NAME_FALLBACK,
  ROLE_DESC_MAX,
  ROLE_ERROR_TEXT,
  ROLE_LIMIT,
  ROLE_NAME_MAX,
  ROLE_NAME_MIN,
  extractRoleUserCount,
  impliedPermissionCodes,
  localizedText,
  normalizePermissions,
  permissionCategoryLabel,
  permissionDisplayName,
  roleInUseText,
  validRoleDescription,
  validRoleName
} from '@/types/auth'
import type { PermissionItem, SessionUser } from '@/types/auth'

function templateOf(src: string): string {
  return src.slice(src.indexOf('<template>')).replace(/<!--[\s\S]*?-->/g, '')
}

function bodyOf(src: string, name: string): string {
  const start = src.search(new RegExp(`(?:async )?function ${name}\\(`))
  expect(start, `缺少函数 ${name}`).toBeGreaterThanOrEqual(0)
  const rest = src.slice(start + 1)
  const next = rest.search(/\n(?:export )?(?:async )?function \w+\(/)
  return next === -1 ? src.slice(start) : src.slice(start, start + 1 + next)
}

const roleTemplate = templateOf(rolePageSource)
const modalTemplate = templateOf(roleModalSource)
const userListTemplate = templateOf(userListSource)
const userCreateTemplate = templateOf(userCreateSource)

afterEach(() => {
  resetLang()
  setActivePinia(createPinia())
})

const perms: PermissionItem[] = [
  {
    code: 'site.view',
    group: 'site',
    name: { zh: '查看站点', en: 'View sites' },
    description: { zh: '查看站点', en: 'View sites' },
    category: 'view',
    reserved: false,
    implies: []
  },
  {
    code: 'site.manage',
    group: 'site',
    name: { zh: '管理站点', en: 'Manage sites' },
    description: { zh: '管理站点', en: 'Manage sites' },
    category: 'manage',
    reserved: false,
    implies: ['site.view']
  },
  {
    code: 'site.cert_export',
    group: 'site',
    name: { zh: '导出证书', en: 'Export certificates' },
    description: { zh: '导出证书', en: 'Export certificates' },
    category: 'sensitive',
    reserved: true,
    implies: ['site.view']
  },
  {
    code: 'env.view',
    group: 'env',
    name: { zh: '查看环境', en: 'View environments' },
    description: { zh: '查看环境', en: 'View environments' },
    category: 'view',
    reserved: false,
    implies: []
  },
  {
    code: 'env.manage',
    group: 'env',
    name: { zh: '管理环境', en: 'Manage environments' },
    description: { zh: '管理环境', en: 'Manage environments' },
    category: 'manage',
    reserved: false,
    implies: ['env.view']
  }
]

describe('① API 层（v2.12 +5 Action：2 GET 2 角色 + 3 POST CSRF）', () => {
  it('roleList / permissionList 为 GET；roleCreate / roleUpdate / roleDelete 为 POST+CSRF（统一注入）', () => {
    const list = bodyOf(apiSource, 'roleList')
    expect(list).toContain("'/auth/role/list'")
    expect(list).not.toContain("method: 'POST'")
    const permsApi = bodyOf(apiSource, 'permissionList')
    expect(permsApi).toContain("'/auth/permission/list'")
    expect(permsApi).not.toContain("method: 'POST'")
    for (const [fn, path] of [
      ['roleCreate', '/auth/role/create'],
      ['roleUpdate', '/auth/role/update'],
      ['roleDelete', '/auth/role/delete']
    ] as const) {
      const body = bodyOf(apiSource, fn)
      expect(body, fn).toContain(`'${path}'`)
      expect(body, fn).toContain("method: 'POST'")
    }
    expect(apiSource).toContain('34 Action')
  })
})

describe('② 类型层与纯函数', () => {
  it('SessionUser +roleName/+permissions；UserListItem +roleName/+roleId；user/create role 接受自定义 code', () => {
    expect(typesSource).toMatch(/export interface SessionUser \{[\s\S]*?roleName: string[\s\S]*?permissions: string\[\][\s\S]*?\n\}/)
    expect(typesSource).toMatch(/export interface UserListItem \{[\s\S]*?roleName: string[\s\S]*?roleId: number \| null[\s\S]*?\n\}/)
    expect(typesSource).toMatch(/export interface UserCreateReq \{[\s\S]*?role: string[\s\S]*?\n\}/)
    expect(typesSource).toMatch(/export interface RoleItem \{[\s\S]*?id: number \| null[\s\S]*?builtin: boolean[\s\S]*?userCount: number[\s\S]*?\n\}/)
    expect(typesSource).toMatch(/export interface PermissionItem \{[\s\S]*?reserved: boolean[\s\S]*?implies: string\[\][\s\S]*?\n\}/)
    for (const code of ['AUTH_019', 'AUTH_020', 'AUTH_021', 'AUTH_022', 'AUTH_023']) {
      expect(typesSource).toContain(`'${code}'`)
    }
    expect(ROLE_NAME_MIN).toBe(2)
    expect(ROLE_NAME_MAX).toBe(32)
    expect(ROLE_DESC_MAX).toBe(128)
    expect(ROLE_LIMIT).toBe(50)
  })

  it('角色名称 / 说明校验（去空白 2~32；说明 ≤128）', () => {
    expect(validRoleName('ab')).toBe(true)
    expect(validRoleName('  ab  ')).toBe(true)
    expect(validRoleName(' a ')).toBe(false)
    expect(validRoleName('')).toBe(false)
    expect(validRoleName('a'.repeat(32))).toBe(true)
    expect(validRoleName('a'.repeat(33))).toBe(false)
    expect(validRoleName('运维人员')).toBe(true)
    expect(validRoleDescription('')).toBe(true)
    expect(validRoleDescription('a'.repeat(128))).toBe(true)
    expect(validRoleDescription('a'.repeat(129))).toBe(false)
  })

  it('normalizePermissions：补齐 implies、按目录序、去重、丢弃未知码', () => {
    expect(normalizePermissions(['site.manage'], perms)).toEqual(['site.view', 'site.manage'])
    expect(normalizePermissions(['env.manage', 'site.manage', 'site.manage'], perms)).toEqual([
      'site.view',
      'site.manage',
      'env.view',
      'env.manage'
    ])
    expect(normalizePermissions(['unknown.code', 'env.view'], perms)).toEqual(['env.view'])
  })

  it('impliedPermissionCodes：管理类自动包含的查看权限（含规范化后同时选中 view 的锁定）', () => {
    const implied = impliedPermissionCodes(['site.manage'], perms)
    expect([...implied]).toEqual(['site.view'])
    const implied2 = impliedPermissionCodes(['site.manage', 'site.view'], perms)
    expect(implied2.has('site.view')).toBe(true) // 即使已在 selected 中也属自动包含（锁定）
    expect(impliedPermissionCodes(['env.view'], perms).size).toBe(0)
  })

  it('localizedText：对象按当前语言取值、字符串直通；权限类别标签与权限名回退', () => {
    expect(localizedText({ zh: '中文', en: 'English' })).toBe('中文')
    setLang('en-US')
    expect(localizedText({ zh: '中文', en: 'English' })).toBe('English')
    expect(localizedText('plain')).toBe('plain')
    expect(permissionCategoryLabel('view')).toBe('View')
    expect(permissionCategoryLabel('manage')).toBe('Manage')
    expect(permissionCategoryLabel('sensitive')).toBe('Sensitive')
    resetLang()
    expect(permissionCategoryLabel('view')).toBe('查看')
    expect(permissionCategoryLabel('other')).toBe('other')
    expect(permissionDisplayName('account.role.manage')).toBe('管理角色与权限')
    expect(permissionDisplayName('no.such.perm')).toBe('no.such.perm')
    expect(Object.keys(PERMISSION_NAME_FALLBACK).length).toBe(42)
    expect(PERMISSION_NAME_FALLBACK['site.cert_export']).toBeDefined()
    expect(PERMISSION_NAME_FALLBACK['terminal.use']).toBeDefined()
    expect(PERMISSION_NAME_FALLBACK['security.view']).toBeDefined()
    expect(PERMISSION_NAME_FALLBACK['security.manage']).toBeDefined()
  })

  it('AUTH_019~023 文案与 AUTH_021 userCount 收窄', () => {
    expect(ROLE_ERROR_TEXT.AUTH_019).toBe('角色不存在，请刷新后重试')
    expect(ROLE_ERROR_TEXT.AUTH_020).toBe('内置角色不可修改或删除')
    expect(ROLE_ERROR_TEXT.AUTH_022).toBe('角色名称已被使用')
    expect(ROLE_ERROR_TEXT.AUTH_023).toBe('自定义角色已达上限（50）')
    expect(extractRoleUserCount({ userCount: 3 })).toBe(3)
    expect(extractRoleUserCount({})).toBeNull()
    expect(roleInUseText(3)).toBe('该角色仍被 3 个用户使用，请先删除或调整这些用户')
    expect(roleInUseText(null)).toBe('该角色仍被用户使用，请先删除或调整这些用户')
    setLang('en-US')
    expect(roleInUseText(2)).toBe(
      'This role is still used by 2 users. Delete or reassign those users first'
    )
  })

  it('AUTH_008 data.missingPermission → 提示缺失权限名（http.ts）', () => {
    expect(httpSource).toContain("'missingPermission' in err.data")
    expect(httpSource).toContain("t('权限不足：缺少 {permission}', { permission: permissionDisplayName(missing) })")
  })
})

describe('③ authStore.can(permission)（admin 全权 / readonly 查看键 / 自定义角色）', () => {
  function user(over: Partial<SessionUser>): SessionUser {
    return {
      id: 1,
      username: 'u',
      role: 'readonly',
      roleName: '只读用户',
      permissions: [],
      ...over
    }
  }

  it('内置 admin 恒为 true（通配）；README 权限键无需在列表中', () => {
    const store = useAuthStore()
    store.currentUser = user({ role: 'admin', roleName: '管理员', permissions: ['panel.view'] })
    expect(store.can('firewall.manage')).toBe(true)
    expect(store.can('account.role.manage')).toBe(true)
    expect(store.isAdmin).toBe(true)
  })

  it('内置 readonly 仅持查看键：查看可、管理/导出/保留权限不可（行为与现状一致）', () => {
    const store = useAuthStore()
    store.currentUser = user({
      permissions: ['panel.view', 'account.user.view', 'account.audit.view', 'firewall.view']
    })
    expect(store.can('firewall.view')).toBe(true)
    expect(store.can('firewall.manage')).toBe(false)
    expect(store.can('account.audit.export')).toBe(false)
    expect(store.can('account.role.manage')).toBe(false)
    expect(store.can('terminal.use')).toBe(false)
    expect(store.isAdmin).toBe(false)
  })

  it('自定义角色按 permissions 判定；未登录恒 false；兼容通配 * 与旧响应缺 permissions', () => {
    const store = useAuthStore()
    expect(store.can('env.view')).toBe(false)
    store.currentUser = user({ role: 'readonly', roleName: '运维', permissions: ['env.view', 'env.manage'] })
    expect(store.can('env.manage')).toBe(true)
    expect(store.can('firewall.manage')).toBe(false)
    store.currentUser = user({ permissions: ['*'] })
    expect(store.can('anything')).toBe(true)
    store.currentUser = { ...user({}), permissions: undefined as unknown as string[] }
    expect(store.can('env.view')).toBe(false)
    expect(storeSource).toContain('function can(permission: string): boolean')
  })
})

describe('④ 路由与守卫：/roles 仅保留权限 account.role.manage 可达', () => {
  it('路由 meta 声明 permission；守卫按 auth.can 判定 → 403', () => {
    expect(routerSource).toContain("path: 'roles'")
    expect(routerSource).toContain("title: '角色管理', permission: 'account.role.manage'")
    expect(routerSource).toContain('auth.can(to.meta.permission)')
    expect(routerSource).toMatch(/permission: 'terminal\.use'/)
    expect(routerSource).toMatch(/permission: 'site\.manage'/)
  })
})

describe('⑤ 角色管理页（/roles）', () => {
  it('表格列：角色名称（内置 Tag）、角色标识（等宽）、说明（空—）、权限数（tooltip）、使用人数、更新时间、操作', () => {
    expect(rolePageSource).toContain("title: t('角色名称')")
    expect(rolePageSource).toContain("default: () => t('内置')")
    expect(rolePageSource).toContain("title: t('角色标识')")
    expect(rolePageSource).toContain("title: t('权限数')")
    expect(rolePageSource).toContain("title: t('使用人数')")
    expect(rolePageSource).toContain("title: t('更新时间')")
    expect(rolePageSource).toContain('permissionCountText')
    expect(rolePageSource).toContain("t('全部 {n} 项', { n: total })")
    expect(rolePageSource).toContain("names.join(t('、'))")
  })

  it('内置角色行不渲染任何按钮；自定义角色行「编辑」「删除」', () => {
    const cols = rolePageSource.slice(rolePageSource.indexOf('const columns = computed'))
    expect(cols).toContain("if (row.builtin) return h('span', { class: 'muted' }, '—')")
    expect(cols).toContain("default: () => t('编辑')")
    expect(cols).toContain("default: () => t('删除')")
  })

  it('删除：被使用中禁用 + Tooltip 人数；否则 NPopconfirm（确认回调才执行）；AUTH_021 warning 展示 userCount', () => {
    expect(rolePageSource).toContain('row.userCount > 0')
    expect(rolePageSource).toContain("t('仍被 {n} 个用户使用，请先处理这些用户', { n: row.userCount })")
    expect(rolePageSource).toContain("t('确认删除角色「{name}」？删除后不可恢复。', { name: row.name })")
    expect(rolePageSource).toContain('onPositiveClick: () => void onDelete(row)')
    expect(bodyOf(rolePageSource, 'onDelete')).toContain('await roleDelete({ roleId: role.id })')
    expect(bodyOf(rolePageSource, 'onDelete')).toContain("e.is('AUTH_021')")
    expect(bodyOf(rolePageSource, 'onDelete')).toContain('roleInUseText(count)')
    expect(bodyOf(rolePageSource, 'onDelete')).toContain('message.warning(')
  })

  it('新建角色：自定义角色达 50 禁用 + Tooltip；打开弹窗不发请求；权限页权限键 gate', () => {
    expect(rolePageSource).toContain('const limitReached = computed(() => customCount.value >= ROLE_LIMIT)')
    expect(roleTemplate).toContain("authStore.can('account.role.manage')")
    expect(roleTemplate).toContain(':disabled="limitReached" @click="openCreate"')
    expect(roleTemplate).toContain("{{ t('自定义角色已达上限（50）') }}")
    const open = bodyOf(rolePageSource, 'openCreate')
    expect(open).not.toMatch(/role(Create|Update|Delete)\(/)
    expect(open).toContain('modalShow.value = true')
  })

  it('创建 / 编辑提交：分别调用 roleCreate / roleUpdate；成功提示并重拉列表', () => {
    const submit = bodyOf(rolePageSource, 'onSubmit')
    expect(submit).toContain('await roleCreate(')
    expect(submit).toContain('await roleUpdate(')
    expect(submit).toContain("message.success(t('角色已创建'))")
    expect(submit).toContain("message.success(t('角色已保存'))")
    expect(submit).toContain('await load()')
  })

  it('错误分流：AUTH_022 角色名称内联；AUTH_012 fields 映射 name/description/permissions；AUTH_023/AUTH_020 横幅；AUTH_019 提示并刷新', () => {
    const submit = bodyOf(rolePageSource, 'onSubmit')
    expect(submit).toContain("e.is('AUTH_022')")
    expect(submit).toContain("fieldErrors.value = { ...fieldErrors.value, name: t('角色名称已被使用') }")
    expect(submit).toContain("f.field === 'name'")
    expect(submit).toContain("f.field === 'description'")
    expect(submit).toContain("f.field === 'permissions'")
    expect(submit).toContain("e.is('AUTH_023')")
    expect(submit).toContain("e.is('AUTH_020')")
    expect(submit).toContain("e.is('AUTH_019')")
    expect(submit).toContain("message.success(t('角色已创建'))")
  })

  it('加载失败态：NAlert error + 重试（不呈现裸空表格）', () => {
    expect(roleTemplate).toContain('v-if="!loading && loadError"')
    expect(roleTemplate).toContain(":title=\"t('角色列表加载失败')\"")
    expect(roleTemplate).toContain('@click="load">{{ t(\'重试\') }}')
    expect(bodyOf(rolePageSource, 'load')).toContain('await Promise.all([roleList(), permissionList()])')
  })
})

describe('⑥ 角色新建 / 编辑弹窗（5.5 / 4.4a）', () => {
  it('表单字段与校验：名称 2~32 必填、说明 ≤128、权限至少 1 项（未选禁用保存并提示）', () => {
    expect(roleModalSource).toContain('validRoleName(name.value)')
    expect(roleModalSource).toContain('validRoleDescription(description.value)')
    expect(roleModalSource).toContain('selected.value.length > 0')
    expect(roleModalSource).toContain("t('请至少选择一个权限')")
    expect(modalTemplate).toContain(':disabled="!canSave"')
    expect(modalTemplate).toContain(':maxlength="ROLE_NAME_MAX"')
    expect(modalTemplate).toContain(':maxlength="ROLE_DESC_MAX"')
  })

  it('权限目录按模块分组勾选；保留权限置灰不可选 + Tooltip「该权限仅内置管理员可用」', () => {
    expect(roleModalSource).toContain('props.groups.map((g) =>')
    expect(roleModalSource).toContain(':disabled="item.reserved || isLocked(item)"')
    expect(roleModalSource).toContain("t('该权限仅内置管理员可用')")
    expect(roleModalSource).toContain("{{ t('仅管理员') }}")
    expect(roleModalSource).toContain('permissionCategoryLabel(item.category)')
    expect(modalTemplate).toContain('v-for="g in grouped"')
  })

  it('勾选联动：管理类自动包含并锁定同模块查看权限；取消 view 时若仍被 manage 包含保持勾选', () => {
    const toggle = bodyOf(roleModalSource, 'onToggle')
    expect(toggle).toContain('if (item.reserved) return')
    expect(toggle).toContain('normalizePermissions([...selected.value, item.code], props.items)')
    expect(toggle).toContain('impliedPermissionCodes(without, props.items).has(item.code)')
    expect(roleModalSource).toContain('const impliedSet = computed(() => impliedPermissionCodes(selected.value, props.items))')
    expect(modalTemplate).toContain("t('由所选管理权限自动包含')")
    expect(modalTemplate).toContain('管理类权限自动包含同模块的查看权限；权限保存后对该角色的在线用户下一次操作立即生效。')
  })

  it('提交 emit 规范化后的权限集合（补齐 implies）；编辑回填 role；父页按 mode 调用对应 Action', () => {
    const submit = bodyOf(roleModalSource, 'onSubmit')
    expect(submit).toContain('permissions: normalizePermissions(selected.value, props.items)')
    expect(roleModalSource).toContain('name.value = props.role.name')
    expect(roleModalSource).toContain('selected.value = normalizePermissions(')
    expect(roleModalSource).toContain("props.mode === 'edit' ? t('编辑角色') : t('新建角色')")
  })
})

describe('⑦ 用户管理：角色展示 roleName 与角色指派来自 roleList', () => {
  it('用户列表角色列显示 roleName（为空回退 panel_role 字典）；列宽 140 + 省略 tooltip', () => {
    expect(userListSource).toContain("key: 'roleName'")
    expect(userListSource).toContain('row.roleName !== undefined && row.roleName !== \'\'')
    expect(userListSource).toContain('? row.roleName')
    expect(userListSource).toContain('dictItem(PANEL_ROLE, row.role).label')
    expect(userListSource).toMatch(/key: 'roleName',\s+width: 140,\s+ellipsis: \{ tooltip: true \}/)
    // 写入口按权限键判定（account.user.manage 为保留权限，admin/readonly 结果与现状一致）
    expect(userListSource).toContain("authStore.can('account.user.manage')")
  })

  it('新增用户弹窗：打开时加载 roleList（未加载才查）；内置角色标注「内置」；自定义直接列名', () => {
    expect(userCreateSource).toContain('await roleList()')
    expect(userCreateSource).toContain('if (visible && !rolesLoaded.value) void loadRoles()')
    expect(userCreateSource).toContain("role.builtin ? t('{name}（内置）', { name: role.name }) : role.name")
    expect(userCreateSource).toContain('value: role.code')
  })

  it('roleList 加载失败降级内置两角色且可重试；提交传 role code；AUTH_012 fields.role 字段级内联并刷新角色', () => {
    expect(userCreateSource).toContain('rolesError.value = true')
    expect(userCreateSource).toContain('if (roles.value.length > 0)')
    expect(userCreateSource).toContain('降级为内置两角色')
    expect(userCreateTemplate).toContain('v-if="rolesError"')
    expect(userCreateTemplate).toContain('@click="loadRoles"')
    expect(userCreateSource).toContain("if (f.field === 'role')")
    expect(userCreateSource).toContain("roleFieldError.value = t('角色不存在，请刷新后重试')")
    expect(userCreateSource).toContain('void loadRoles()')
    expect(userCreateTemplate).toContain(':feedback="roleFieldError ?? undefined"')
  })

  it('只读负空间不变：审计导出按钮按 account.audit.export 判定（保留权限，只读仍无入口）', () => {
    expect(auditListSource).toContain("authStore.can('account.audit.export')")
  })
})

describe('⑧ 权限目录 / 字典 / 文案', () => {
  it('权限目录回退表含 42 键，7 个保留权限与 api v2.14 目录一致（含 site.cert_export / terminal.use）', () => {
    const names = Object.keys(PERMISSION_NAME_FALLBACK)
    expect(names.length).toBe(42)
    for (const key of [
      'panel.update',
      'account.user.manage',
      'account.role.manage',
      'account.audit.export',
      'site.cert_export',
      'terminal.use',
      'dbtools.access'
    ]) {
      expect(names, key).toContain(key)
    }
    // v2.14（B.1）：server-security 两键（非保留，manage 蕴含 view）
    expect(names).toContain('security.view')
    expect(names).toContain('security.manage')
    expect(PERMISSION_NAME_FALLBACK['security.view']).toEqual({
      zh: '查看 SSH 配置、登录防护、系统用户与授权、安全巡检与安全更新',
      en: 'View SSH configuration, login protection, system users/grants, security checks and updates'
    })
    expect(PERMISSION_NAME_FALLBACK['security.manage']).toEqual({
      zh: '管理服务器安全：SSH 配置、公钥、fail2ban、系统用户与授权、巡检修复、安全更新',
      en: 'Manage server security: SSH configuration, keys, fail2ban, system users/grants, check fixes and updates'
    })
  })

  it('新增源 t() 字面量键都在 EN_US_DICT 且英文不含中文；角色管理页文案无内部术语', () => {
    const sources = [apiSource, typesSource, storeSource, httpSource, rolePageSource, roleModalSource, userListSource, userCreateSource, auditListSource]
    const keys = new Set<string>()
    for (const src of sources) {
      for (const m of src.matchAll(/\bt\(\s*'([^']*)'/g)) keys.add(m[1])
    }
    for (const key of keys) {
      expect(EN_US_DICT[key], `缺少英文词条：${key}`).toBeDefined()
      expect(EN_US_DICT[key]).not.toMatch(/[\u4e00-\u9fff]/)
    }
    for (const tpl of [roleTemplate, modalTemplate, userListTemplate, userCreateTemplate]) {
      expect(tpl.match(/AUTH_\d{3}/g)).toBeNull()
      expect(tpl.includes('！')).toBe(false)
      expect(tpl.includes('幂等')).toBe(false)
    }
    expect(enumsSource).toContain('api-account-auth.md v2.12 §3.4')
  })

  it('en-US 角色文案可用（新建角色 / 权限保存提示）', () => {
    setLang('en-US')
    expect(EN_US_DICT['新建角色']).toBe('New role')
    expect(EN_US_DICT['权限集合']).toBe('Permissions')
    expect(EN_US_DICT['自定义角色已达上限（50）']).toBe('Custom role limit reached (50)')
  })
})
