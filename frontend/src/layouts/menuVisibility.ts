/**
 * 侧栏菜单显示偏好过滤纯函数（panel-core v3.11 D-P35/D-P36；
 * 前端契约 panel-core-frontend-contract.md v1.0 §6）。
 *
 * 隐藏 ≠ 禁用：隐藏只影响侧栏渲染，不改变权限、接口拦截、直接 URL 访问与当前页面
 * （当前页被隐藏不跳转）；顶栏标题 / 面包屑 / 路由高亮仍取未过滤的菜单树。
 */
import { MENU_PREFS_PROTECTED_KEY, type PanelMenuItem } from '@/types/panel'

/**
 * 在角色 / 有效权限过滤后的菜单树上叠加当前账号隐藏集合，返回侧栏渲染用菜单树。
 * 规则（api-panel-core v3.11 D-P36 / prd v1.14 FR-09/FR-25）：
 * 1) 节点自身 key 在 hidden 中 → 丢弃该节点（分组则整组不显示）；
 * 2) 分组未隐藏但其可见子项过滤后为空 → 丢弃该分组；
 * 3) 叶子未隐藏 → 保留；保留原顺序；不修改输入数组 / 对象；
 * 4) hidden 中不存在于当前菜单树的 Key 直接忽略（含已登记但暂不可见的 Key）；
 * 5) 面板设置（panel-settings）固定显示，即使隐藏集合里误含也不隐藏。
 */
export function filterMenuByHidden(
  items: ReadonlyArray<PanelMenuItem>,
  hidden: ReadonlySet<string> | readonly string[]
): PanelMenuItem[] {
  const set = hidden instanceof Set ? hidden : new Set(hidden)
  const out: PanelMenuItem[] = []
  for (const it of items) {
    if (it.key !== MENU_PREFS_PROTECTED_KEY && set.has(it.key)) continue
    const kids = it.children ?? null
    if (kids != null && kids.length > 0) {
      const filteredKids = filterMenuByHidden(kids, set)
      if (filteredKids.length === 0) continue // 分组自身未隐藏但可见子项全部隐藏 → 分组不显示
      out.push({ ...it, children: filteredKids })
    } else {
      out.push({ ...it })
    }
  }
  return out
}

/**
 * 收集菜单树中全部分组与子项的 Key（保持原顺序；用于计算当前可见菜单的隐藏集合）。
 */
export function collectMenuKeys(items: ReadonlyArray<PanelMenuItem>): string[] {
  const keys: string[] = []
  const walk = (list: ReadonlyArray<PanelMenuItem>): void => {
    for (const it of list) {
      keys.push(it.key)
      const kids = it.children ?? null
      if (kids != null && kids.length > 0) walk(kids)
    }
  }
  walk(items)
  return keys
}

/**
 * 计算「本次切换后要提交的隐藏 Key 列表」（契约 §7：只提交当前可见菜单中的隐藏项）：
 * - 先取 hiddenMenus ∩ 当前可见菜单 Key（不在当前菜单树中的保留 Key 不提交，服务端会自动保留）；
 * - 面板设置（panel-settings）绝不进入提交列表；
 * - nextOn=true（开关开启 = 显示）从集合移除被切换 Key；nextOn=false（隐藏）加入集合；
 * - 被切换 Key 不在当前可见菜单时不改动（不把非法 Key 提交给服务端）。
 * 返回按字典序排序的新数组，不修改入参。
 */
export function toggleVisibleHidden(
  hidden: ReadonlyArray<string>,
  visibleKeys: ReadonlySet<string> | readonly string[],
  key: string,
  nextOn: boolean
): string[] {
  const visible = visibleKeys instanceof Set ? visibleKeys : new Set(visibleKeys)
  const next = new Set(
    hidden.filter((k) => visible.has(k) && k !== MENU_PREFS_PROTECTED_KEY)
  )
  if (visible.has(key) && key !== MENU_PREFS_PROTECTED_KEY) {
    if (nextOn) next.delete(key)
    else next.add(key)
  }
  return [...next].sort()
}
