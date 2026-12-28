/**
 * 侧栏菜单显示偏好过滤纯函数（api-panel-core.md v3.11 D-P35/D-P36；
 * 前端契约 panel-core-frontend-contract.md v1.0 §6 / §9 验收清单）：
 * - filterMenuByHidden：隐藏叶子保留兄弟 / 隐藏分组整组消失 / 分组可见子项全部隐藏则分组消失 /
 *   部分子项隐藏保留剩余子项 / 顺序不变 / 不修改入参 / 未知与暂不可见 Key 忽略 / children:null 正常；
 * - collectMenuKeys：收集分组与子项 Key；
 * - toggleVisibleHidden：只提交当前可见菜单的隐藏项（不提交暂不可见已存 Key）、面板设置绝不进入提交、
 *   数据不修改入参。
 */
import { describe, expect, it } from 'vitest'
import { collectMenuKeys, filterMenuByHidden, toggleVisibleHidden } from '@/layouts/menuVisibility'
import { MENU_PREFS_PROTECTED_KEY, type PanelMenuItem } from '@/types/panel'

function leaf(key: string, title: string, order: number, path = `/${key}`): PanelMenuItem {
  return { key, title, path, icon: 'x', order, children: null }
}

function fixture(): PanelMenuItem[] {
  return [
    leaf('monitoring', '系统监控', 10),
    {
      key: 'user-security',
      title: '用户与安全',
      path: '',
      icon: 'people',
      order: 20,
      children: [
        leaf('users', '用户管理', 21),
        leaf('roles', '角色管理', 22, '/roles'),
        leaf('sessions', '在线会话', 23)
      ]
    },
    leaf('services', '服务管理', 30),
    leaf('panel-settings', '面板设置', 900, '/settings')
  ]
}

function keys(items: PanelMenuItem[]): string[] {
  return items.map((it) => it.key)
}

describe('filterMenuByHidden：叠加隐藏集合过滤侧栏菜单树', () => {
  it('隐藏叶子：只去掉该项，兄弟菜单与分组原样保留（顺序不变）', () => {
    const out = filterMenuByHidden(fixture(), ['monitoring'])
    expect(keys(out)).toEqual(['user-security', 'services', 'panel-settings'])
    const group = out.find((it) => it.key === 'user-security')
    expect(group?.children?.map((c) => c.key)).toEqual(['users', 'roles', 'sessions'])
  })

  it('隐藏分组：整组不显示（即使子项自身未隐藏）', () => {
    const out = filterMenuByHidden(fixture(), ['user-security'])
    expect(keys(out)).toEqual(['monitoring', 'services', 'panel-settings'])
    expect(out.some((it) => it.key === 'users' || it.key === 'roles')).toBe(false)
  })

  it('分组自身未隐藏但可见子项全部隐藏 → 分组不显示', () => {
    const out = filterMenuByHidden(fixture(), ['users', 'roles', 'sessions'])
    expect(keys(out)).toEqual(['monitoring', 'services', 'panel-settings'])
  })

  it('父分组未隐藏、部分子项隐藏 → 保留剩余子项（顺序不变）', () => {
    const out = filterMenuByHidden(fixture(), ['roles'])
    const group = out.find((it) => it.key === 'user-security')
    expect(group?.children?.map((c) => c.key)).toEqual(['users', 'sessions'])
    expect(keys(out)).toEqual(['monitoring', 'user-security', 'services', 'panel-settings'])
  })

  it('隐藏集合中的未知 Key / 暂不可见 Key 被忽略，不报错', () => {
    const out = filterMenuByHidden(fixture(), ['files-quota', 'ghost-key', 'monitoring'])
    expect(keys(out)).toEqual(['user-security', 'services', 'panel-settings'])
  })

  it('children:null 的叶子正常工作；Set 与数组入参等价', () => {
    const items = fixture()
    expect(keys(filterMenuByHidden(items, new Set(['services'])))).toEqual([
      'monitoring',
      'user-security',
      'panel-settings'
    ])
    expect(filterMenuByHidden(items, ['services'])).toEqual(
      filterMenuByHidden(items, new Set(['services']))
    )
  })

  it('不修改输入数组与节点对象（可冻结输入）', () => {
    const items = fixture()
    const snapshot = JSON.parse(JSON.stringify(items)) as PanelMenuItem[]
    const deepFreeze = (value: unknown): void => {
      if (typeof value !== 'object' || value === null) return
      Object.freeze(value)
      for (const v of Object.values(value as Record<string, unknown>)) deepFreeze(v)
    }
    deepFreeze(items)

    const out = filterMenuByHidden(items, ['roles'])
    expect(items).toEqual(snapshot)
    const group = out.find((it) => it.key === 'user-security')
    expect(group).not.toBe(items[1]) // 返回新对象，不改原节点
    expect(group?.children).not.toBe(items[1].children)
  })

  it('空菜单 → 空数组；除固定项外全部隐藏 → 只剩面板设置', () => {
    expect(filterMenuByHidden([], ['monitoring'])).toEqual([])
    expect(
      keys(
        filterMenuByHidden(fixture(), [
          'monitoring',
          'user-security',
          'services',
          'panel-settings'
        ])
      )
    ).toEqual(['panel-settings'])
  })

  it('面板设置（panel-settings）固定显示：即使隐藏集合误含也不隐藏', () => {
    const out = filterMenuByHidden(fixture(), [MENU_PREFS_PROTECTED_KEY])
    expect(keys(out)).toContain('panel-settings')
  })
})

describe('collectMenuKeys：收集分组与子项 Key', () => {
  it('按原顺序返回全部分组与子项 Key', () => {
    expect(collectMenuKeys(fixture())).toEqual([
      'monitoring',
      'user-security',
      'users',
      'roles',
      'sessions',
      'services',
      'panel-settings'
    ])
  })

  it('空菜单 → 空数组', () => {
    expect(collectMenuKeys([])).toEqual([])
  })
})

describe('toggleVisibleHidden：计算本次要提交的隐藏 Key', () => {
  const visible = new Set(collectMenuKeys(fixture()))

  it('隐藏可见项：加入隐藏集合；开启（nextOn=true）从集合移除', () => {
    expect(toggleVisibleHidden(['roles'], visible, 'monitoring', false)).toEqual([
      'monitoring',
      'roles'
    ])
    expect(toggleVisibleHidden(['monitoring', 'roles'], visible, 'roles', true)).toEqual([
      'monitoring'
    ])
  })

  it('只提交当前可见菜单中的隐藏项：不在当前菜单树的已存 Key 不提交（服务端自动保留）', () => {
    const next = toggleVisibleHidden(['roles', 'files-quota', 'ghost-key'], visible, 'services', false)
    expect(next).toEqual(['roles', 'services'])
  })

  it('面板设置绝不进入提交的 hidden；被保护项切换不生效', () => {
    expect(
      toggleVisibleHidden([MENU_PREFS_PROTECTED_KEY, 'roles'], visible, 'services', false)
    ).toEqual(['roles', 'services'])
    expect(
      toggleVisibleHidden([MENU_PREFS_PROTECTED_KEY], visible, MENU_PREFS_PROTECTED_KEY, false)
    ).toEqual([])
  })

  it('不可见 / 未知 Key 的切换不改变结果', () => {
    expect(toggleVisibleHidden(['roles'], visible, 'ghost-key', false)).toEqual(['roles'])
    expect(toggleVisibleHidden(['roles'], visible, 'roles', true)).toEqual([])
  })

  it('不修改入参数组；结果按字典序稳定排序', () => {
    const hidden = ['roles', 'monitoring']
    const next = toggleVisibleHidden(hidden, visible, 'services', false)
    expect(hidden).toEqual(['roles', 'monitoring'])
    expect(next).toEqual(['monitoring', 'roles', 'services'])
  })
})
