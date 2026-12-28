# 斗拱面板 面板基座（panel-core）前端调用契约 —— 侧栏菜单显示偏好（v0.8.2 增量）

| 属性 | 值 |
|------|-----|
| 版本 | v1.0 |
| 状态 | 稳定 |
| 最后更新 | 2026-12-28 |
| 对应后端接口契约 | `api-panel-core.md` v3.11（增量 v3.11：menu-prefs 两接口，D-P35/D-P36） |
| 对应 PRD | `prd-panel-core.md` v1.14（FR-25 侧栏菜单显示偏好 / FR-09 扩展） |
| 对应 D1 | BA v1.9（2.3.1.3 菜单显示偏好）、AA v1.10（S-09-03 / S-09-02）、FL v1.10（管理员 / 只读章「菜单显示设置」行） |
| 对应 D4 | `interaction/{admin,readonly}/panel-core/panel-core.md`（PageSpec 将引用本契约；交互细节与文案以 D4 定稿为准） |

| 输入 | 说明 |
|------|------|
| D0 澄清报告 | `00-architecture/d0-clarification-menu-visibility-2026-12-28.md`（§2 用户拍板 / §3 行为与设计约束） |
| 后端契约 | `api-panel-core.md` v3.11（3.3 权限矩阵、3.4 公共规范、4.1.4 接口清单与详情、增量 v3.11） |
| 现有前端结构 | `frontend/src/api/panel.ts`（集中请求封装 `request`）、`frontend/src/types/panel.ts`（`PanelMenuItem` / `MenuListData`）、`frontend/src/stores/panel.ts`（`usePanelStore`：`menuItems` / `loadMenu`）、`frontend/src/layouts/MainLayout.vue`（`toMenuOptions` / `headerTitle`）、`frontend/src/views/panel-core/settings/index.vue`（四分组卡片容器） |
| 现有后端结构 | `backend/internal/api/panel/routes.go`（`/panel` 会话组与 `own` CSRF 组）、`backend/internal/api/panel/handler.go`（Appearance / Language 处理器先例）、`backend/internal/service/panel/appearance.go`（`PrefStore` 接口 / `AppearanceView`）、`backend/internal/service/panel/menu.go`（`MenuRegistry` / `TreeFor`）、`backend/internal/store/monitoring/pref.go`（`user_pref` 读写）、`backend/internal/store/migrations/028_user_pref.sql`（`user_pref` 表） |

## 1. 总则

- **范围**：本契约覆盖 v0.8.2 侧栏菜单显示偏好增量的前端调用面与渲染 / 卡片契约——`frontend/src/api/panel.ts` 两个 API 函数、`frontend/src/types/panel.ts` 两个类型、`frontend/src/stores/panel.ts` 状态与动作、`MainLayout` 侧栏过滤纯函数、设置页「菜单显示」卡片数据绑定。**不包含**设置页整体布局改版、主题 / 配色改动与菜单自定义（排序 / 改名 / 改图标 / 链接 / 搜索 / 收藏 / 最近访问）。
- **契约不变**：`GET /panel/menu/list` 请求 / 响应结构与语义完全不变（仍由服务端按角色 / 有效权限过滤下发全部可见菜单树，分组 → 子项两级，`children` 叶子为 `null`）；前端在渲染侧栏时叠加隐藏集合过滤，不修改 `panelStore.menuItems` 原始数据。
- **隐藏语义**：隐藏 ≠ 禁用——隐藏只让菜单项从侧栏消失，不改变权限、接口拦截、直接 URL 访问与当前页面（当前页被隐藏不强制跳转）；顶栏标题 / 面包屑 / 路由高亮仍取未过滤的 `panelStore.menuItems`。
- **按账号个人偏好**：管理员、只读用户与自定义角色各自维护自己的隐藏列表、互不影响；接口只读写当前会话账号本人偏好（无他人账号参数）；不写审计、不新增权限键；持久化以服务端 `user_pref` 键 `panel.hiddenMenus` 为最终依据，`localStorage` 仅可作加载期缓存、不作最终依据（退出登录不串用他人偏好）。
- **请求约定**：全部走 `@/api/http` 的 `request`（自动带会话 Cookie、POST 自动带 `X-CSRF-Token`、统一响应包络 `{code, message, data}` 与错误拦截）；页面 / 组件不直接 `fetch`。POST 不带 CSRF 由全局拦截器按 AUTH_003 处理。
- **栈规约**：本会话 Profile 绑定为无后端栈规约 / 无前端栈规约；格式沿用本模块既有 `api-panel-core.md` 与仓库前端调用契约文档惯例（参考 `server-security-frontend-contract.md` 章节结构）。

## 2. 接口契约摘要（前后端对齐）

| 接口 | 方法 | 鉴权 | CSRF | 请求 body | 响应 `data` | 失败 |
|------|------|------|------|-----------|-------------|------|
| `/panel/menu-prefs/get` | GET | 登录会话即可（admin / readonly / 自定义角色；不挂 RequirePerm，仅本人） | — | 无 | `{ hidden: string[], explicit: boolean }` | AUTH_001 / AUTH_002；INTERNAL（500） |
| `/panel/menu-prefs/update` | POST | 登录会话即可（admin / readonly / 自定义角色；不挂 RequirePerm，仅本人） | ✓ | `{ hidden: string[], clearAll?: boolean }` | `{ hidden: string[], explicit: true }` | AUTH_001 / AUTH_002 / AUTH_003；AUTH_012（fields）；INTERNAL（500） |

**字段与语义**：

- `hidden`：该账号隐藏的菜单 Key 列表（菜单注册表稳定 `key`，如 `monitoring` / `user-security` / `users` / `roles`）；服务端去重并按字典序升序输出。读取时清洗：丢弃未在菜单注册表登记与 `panel-settings` 的项；**保留已登记但当前账号暂不可见的 Key**（权限变化不自动清除偏好）。GET 无记录 / 损坏 / 非 JSON 字符串数组 → `hidden: []`、`explicit: false`；存储值为合法 JSON 字符串数组 → `explicit: true`（即使清洗后为空）。
- `explicit`：是否存在合法账号偏好记录（沿 `appearance/get` 的 `explicit` 语义）；`false` 时按空数组「全部显示」。
- `hidden`（POST 入参）：必填字符串数组；普通保存时逐项须为**当前账号可见**（`/panel/menu/list` 过滤后的菜单树中的分组与子项 Key）、菜单注册表存在、且非 `panel-settings`；未知 / 无权 / 非法 / `panel-settings` → AUTH_012（fields `field=hidden`）；重复 Key 去重接受；序列化 JSON 超 4096 字节 → AUTH_012（fields `field=hidden`）。
- `clearAll`：可选布尔，默认 `false`；`true` 时 `hidden` 必须缺省或为空数组（否则 AUTH_012 `field=hidden`），服务端清空本账号全部隐藏项（含暂不可见的已存项）；响应 `hidden: []`、`explicit: true`。
- **保存合并语义**：普通保存新隐藏列表 = 本次提交项 ∪ 旧列表中「已登记且当前账号暂不可见」的保留项（去重 + 字典序）；因此 POST 成功响应返回的 `hidden` 可能是合并保留项后的**完整有效列表**（可能包含当前菜单树中看不到的 Key），前端必须用响应值覆盖本地隐藏集合，不要只合并自己提交的列表。
- **不写审计、不新增权限键、不新增数据库迁移**；`panel-settings` 固定显示不可隐藏。

**示例**：

```json
// GET /panel/menu-prefs/get → data
{ "hidden": ["files-quota", "monitoring"], "explicit": true }

// POST /panel/menu-prefs/update 请求（用户隐藏「回收站」后，前端提交当前可见菜单中的隐藏项）
{ "hidden": ["files-trash", "monitoring"] }

// POST /panel/menu-prefs/update 请求（「显示全部」）
{ "hidden": [], "clearAll": true }

// 校验失败（HTTP 200 包络，code 非 0）
{
  "code": "AUTH_012",
  "message": "参数错误",
  "data": { "fields": [ { "field": "hidden", "message": "不能隐藏面板设置或无权访问的菜单项" } ] }
}
```

## 3. 类型定义（`frontend/src/types/panel.ts` 追加）

```ts
/** ---- GET /panel/menu-prefs/get · POST /panel/menu-prefs/update（v3.11 新增，D-P35/D-P36） ---- */

/** 账号侧栏菜单显示偏好视图（读取与保存响应同形） */
export interface MenuPrefsData {
  /** 隐藏的菜单 Key（去重、字典序；可能含当前账号暂不可见的已登记 Key——权限变化保留偏好） */
  hidden: string[]
  /** 是否存在合法账号偏好记录（false=未设置/损坏，按空数组「全部显示」回落） */
  explicit: boolean
}

/** 保存请求：普通保存传 hidden（仅当前账号可见菜单 Key）；「显示全部」传 clearAll: true */
export interface MenuPrefsUpdateReq {
  /** 期望隐藏的菜单 Key 列表（普通保存必填；clearAll=true 时须缺省或为空数组） */
  hidden?: string[]
  /** true=清空本账号全部隐藏项（含暂不可见的已存项） */
  clearAll?: boolean
}
```

约定：`PanelMenuItem` 与 `MenuListData` 保持不变（`key` / `title` / `path` / `icon` / `order` / `children?: PanelMenuItem[] | null`）；`children` 叶子为 `null` 的双防护沿用现有 `toMenuOptions` 写法。

## 4. API 函数清单（`frontend/src/api/panel.ts` 追加 2 个）

```ts
/** ---- menu-prefs（v3.11 新增，D-P35/D-P36：账号级侧栏菜单显示偏好；两角色与自定义角色改自己的） ---- */

/** 读取当前账号的隐藏菜单列表（布局挂载时与 menuList 并行调用；失败由调用方按空数组回落） */
export function menuPrefsGet(): Promise<MenuPrefsData> {
  return request<MenuPrefsData>('/panel/menu-prefs/get')
}

/** 保存当前账号的隐藏菜单列表（hidden 普通保存 / clearAll 显示全部；响应为合并保留项后的完整有效列表） */
export function menuPrefsUpdate(req: MenuPrefsUpdateReq): Promise<MenuPrefsData> {
  return request<MenuPrefsData>('/panel/menu-prefs/update', { method: 'POST', body: req })
}
```

- 文件头注释与导入类型同步更新（`MenuPrefsData` / `MenuPrefsUpdateReq`）；原「21 Action 与 api-panel-core.md v3.8 接口一一对应」注释按 D4 PageSpec 定稿的 Action 数刷新（接口函数 2 个对应 v3.11 新增 2 接口）。
- 命名映射（供 D4 PageSpec / 前端实现引用）：`menuPrefsGet` ↔ GET `/panel/menu-prefs/get`；`menuPrefsUpdate` ↔ POST `/panel/menu-prefs/update`。

## 5. 状态管理（`frontend/src/stores/panel.ts` 追加）

在 `usePanelStore` 内新增（与 `menuItems` / `loadMenu` 同区域）：

| 状态 / 动作 | 类型 | 说明 |
|-------------|------|------|
| `hiddenMenus` | `Ref<string[]>` | 当前账号隐藏菜单 Key（初始 `[]`；以服务端响应 / 保存响应为准） |
| `menuPrefsLoaded` | `Ref<boolean>` | 是否已成功/按回落读取过偏好（初始 `false`；用于避免加载态误导） |
| `menuPrefsError` | `Ref<boolean>` | 读取失败标记（失败按空数组回落，不阻断侧栏；供卡片重试） |
| `loadMenuPrefs(): Promise<void>` | 动作 | `menuPrefsGet()` → 成功：`hiddenMenus = data.hidden`、`menuPrefsLoaded = true`、`menuPrefsError = false`；失败：`hiddenMenus = []`（全部显示回落）、`menuPrefsError = true`（不弹全局错误也可，由卡片按需提示；侧栏始终可用） |
| `saveMenuPrefs(req: MenuPrefsUpdateReq): Promise<MenuPrefsData>` | 动作 | 调 `menuPrefsUpdate(req)`；成功用响应 `data.hidden` 覆盖 `hiddenMenus` 并返回响应；失败抛出（由调用方回滚乐观状态并提示「菜单显示没有保存到账号」类文案） |
| `clearHiddenMenus(): Promise<MenuPrefsData>` | 动作 | 调 `saveMenuPrefs({ clearAll: true })`（「显示全部」） |
| `resetMenuPrefs(): void` | 动作 | 清空 `hiddenMenus = []`、`menuPrefsLoaded = false`、`menuPrefsError = false`（退出登录或切换账号时调用，防止串用上一账号偏好） |

**加载时机与失败降级**：

- `MainLayout.vue` `onMounted` 中与 `panelStore.loadMenu()` 并行调用 `panelStore.loadMenuPrefs()`；两者互不依赖。
- 侧栏渲染使用 `menuItems`（服务端按角色过滤后的可见树）叠加 `hiddenMenus`；`loadMenuPrefs` 尚未完成时 `hiddenMenus` 为 `[]`（先全部显示，不隐藏任何菜单，避免侧栏闪烁丢项）；偏好加载失败同样按「全部显示」回落。
- 退出登录 / 切换账号：调用 `resetMenuPrefs()` 并在下一次布局挂载重新 `loadMenuPrefs()`；不将 `localStorage` 作为偏好最终依据（如做加载期缓存，必须按账号隔离并在登录后以服务端 GET 结果覆盖）。

## 6. 侧栏过滤契约（`MainLayout.vue` + 纯函数模块）

**纯函数模块**（建议新增 `frontend/src/layouts/menuVisibility.ts`，便于单测）：

```ts
import type { PanelMenuItem } from '@/types/panel'

/**
 * 在角色/权限过滤后的菜单树上叠加当前账号隐藏集合，返回侧栏渲染用菜单树。
 * 规则（api-panel-core v3.11 D-P36 / prd v1.14 FR-09/FR-25）：
 * 1) 节点自身 key 在 hidden 中 → 丢弃该节点（分组则整组不显示）；
 * 2) 分组未隐藏但其可见子项过滤后为空 → 丢弃该分组；
 * 3) 叶子未隐藏 → 保留；保留原顺序；不修改输入数组/对象；
 * 4) hidden 中不存在于当前菜单树的 Key 直接忽略（含已登记但暂不可见的 Key）。
 */
export function filterMenuByHidden(
  items: PanelMenuItem[],
  hidden: ReadonlySet<string> | readonly string[]
): PanelMenuItem[] {
  const set = hidden instanceof Set ? hidden : new Set(hidden)
  const out: PanelMenuItem[] = []
  for (const it of items) {
    if (set.has(it.key)) continue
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
```

**`MainLayout.vue` 接入要点**：

- `toMenuOptions(panelStore.menuItems)` 改为对 `filterMenuByHidden(panelStore.menuItems, panelStore.hiddenMenus)` 的结果调用（`menuOptions` computed 依赖 `panelStore.hiddenMenus`，保存后自动重算，无需刷新页面）。
- **顶栏标题与面包屑**：`headerTitle` 的兜底查找与 `useDbCrumbs` 仍使用未过滤的 `panelStore.menuItems`——当前页面被隐藏时标题仍正确、页面仍可达（不跳转）。
- 菜单高亮（`menuHighlight` / `resolveMenuValue`）与路由逻辑不改：当前路由若被隐藏，侧栏无高亮项但页面正常显示，用户可通过直接 URL / 浏览器后退继续访问。
- 菜单图标映射 `MENU_ICONS` 不新增条目（不新增菜单项）；`menuIcons.test.ts` 等既有守卫继续通过。
- 空态：过滤后侧栏无任何菜单项时按现有 `n-menu` 空态 / 不渲染菜单处理，不报错（`menuItems.length === 0` 的既有加载 / 失败态不变）。

## 7. 设置页「菜单显示」卡片契约（`settings/index.vue` 挂载）

**组件位置**：建议新增 `frontend/src/views/panel-core/settings/components/MenuVisibilityCard.vue`（卡片标题「菜单显示」，具体文案与组件名归 D4 定稿），在 `frontend/src/views/panel-core/settings/index.vue` 的「常规」分组内挂载（现有顺序：`appearance-card` → `language-card`，本卡片挂在 `language-card` 之后或按 D4 定稿；**不改动设置页四分组整体布局与 Card 既有结构**，样式基于 `n-card` + `var(--dg-*)` 令牌，不写死单列假设，便于后续双列卡片布局迁移）。两角色（admin / readonly）与自定义角色均可见、可操作（仅影响本人侧栏；只读角色写入本人偏好属既有个人偏好先例，不受 ADR-018 禁变更限制）。

**数据源**：

| 数据 | 来源 | 说明 |
|------|------|------|
| 可切换菜单树 | `panelStore.menuItems`（`/panel/menu/list`，服务端按角色 / 有效权限过滤） | **不过滤**（含当前被隐藏的分组 / 子项，用户可在此恢复）；两级：分组（`path === ''` 或 `children` 非空）→ 子项；菜单标题显示沿用现有 `t(title)` 翻译 |
| 当前隐藏集合 | `panelStore.hiddenMenus`（GET `/panel/menu-prefs/get`；若 `!menuPrefsLoaded` 卡片挂载时可触发 `loadMenuPrefs()`） | 开关状态 = `!hiddenMenus.includes(item.key)` |
| 只读固定项 | `panelStore.menuItems` 中 `key === 'panel-settings'`（「面板设置」） | 固定开启、不可关闭：置灰 `n-switch`（`disabled` + `:value="true"`）或列在说明处不提供开关（D4 定稿）；绝不进入提交的 `hidden` |

**交互契约（保存方式由 D4 定稿；契约同时支持以下两种实现，前端实现按 PageSpec 选择其一，不混用）**：

1. **每次切换即保存（推荐默认）**：用户切换某项开关 → 立即乐观更新本地显示状态 → 计算当前可见菜单中的隐藏 Key 集合（取当前 `hiddenMenus` 与当前可见菜单树 Key 的交集，再按本次切换增删被切换的 Key；**不要**把不在当前菜单树中的保留 Key 剔除出本地 `hiddenMenus` 集合——提交时只提交当前可见菜单中的隐藏项，服务端会保留暂不可见项）→ 调 `saveMenuPrefs({ hidden: visibleHiddenKeys })` → 成功：以响应 `hidden` 覆盖本地 `hiddenMenus`（侧栏即时更新）+ `message.success(t('已保存'))` 类轻提示；失败：把开关状态回滚到切换前（用上次成功保存的 `hiddenMenus` 重算）+ `message.warning(t('菜单显示没有保存到账号，请稍后重试'))` 类文案（具体文案 D4 定稿，避免技术术语）。同一时间只允许一个在途保存（请求进行中禁用开关或排队最后一次变更，避免乱序覆盖）。
2. **显式保存按钮（如 D4 选择）**：切换只改组件本地待保存集合（显示未保存提示）→ 点击「保存」提交 `hidden`（当前可见菜单中的隐藏项）→ 成功 / 失败处理同上；离开页面前若未保存按 D4 提示策略处理。

**「显示全部」**：当 `hiddenMenus.length > 0`（含保留的暂不可见项）时可用 / 可见；点击调 `clearHiddenMenus()`（`POST {hidden: [], clearAll: true}`）→ 成功 `hiddenMenus = []`、所有可见开关恢复开启、侧栏恢复全部菜单、轻提示已保存；失败保持原 `hiddenMenus` 并提示（同失败文案）。`hiddenMenus.length === 0` 时按钮禁用或隐藏（D4 定稿）。

**分组开关（如 D4 启用）**：切换分组开关只在 `hiddenMenus` 中增删该分组自身的 `key`（不自动改写子项 Key）；服务端与侧栏均按「分组隐藏 → 整组不显示；分组未隐藏但可见子项全部隐藏 → 分组不显示」处理。取消隐藏分组后子项按各自偏好恢复显示。

**固定说明与可访问性**：

- 卡片内需有一句平实提示（不写内部术语）：「隐藏只影响侧栏显示，不影响权限和直接访问」（具体文案与 i18n 英文对照由 D4 / i18n 字典定稿）。
- 视觉沿用 `theme.ts` 设计令牌（`var(--dg-*)` / Naive `n-card` / `n-switch` / `n-button`），不新增硬编码色值；兼容木构 / 靛蓝 / 明亮三套主题 × 暗 / 亮模式（6 套令牌自动生效）。
- 键盘可达（`n-switch` 原生可聚焦、Tab 顺序与菜单树阅读顺序一致）、焦点可见、最小点击目标 ≥ 触屏可用尺寸；移动端不横向溢出（窄屏纵向堆叠）；加载 / 空态 / 错误态（`menuPrefsError` 时卡片提示可重试，不阻断设置页其他卡片）。

**i18n 文案键（中英均需，具体措辞 D4 定稿）**：卡片标题「菜单显示」、说明「隐藏只影响侧栏显示，不影响权限和直接访问」、按钮「显示全部」、保存成功「已保存」、保存失败「菜单显示没有保存到账号」类文案、固定项提示（如「面板设置固定显示」）、加载失败重试文案。

## 8. 错误处理表

| 场景 | 响应 / 状态 | 前端处理 |
|------|-------------|---------|
| 未登录 / 会话过期 | AUTH_001 / AUTH_002 | 全局 http 拦截器跳转登录页（既有行为，本页不单独处理） |
| CSRF 失败（POST 缺 token） | AUTH_003 | 全局拦截器提示并刷新会话 CSRF（既有行为）；开关乐观状态回滚并提示「菜单显示没有保存到账号」类文案 |
| 保存字段校验失败（hidden / clearAll 非法、含 `panel-settings` 或不可见 Key、超长） | AUTH_012（fields `field=hidden` 或 `field=clearAll` 或 `body`） | 不改变服务端偏好；界面回滚开关到上次成功状态（或重拉 GET 校正）+ `message.warning`「菜单显示没有保存到账号」类文案；可附带 fields 中的服务端可读消息（不展示错误码与内部术语） |
| 存储读写失败 | INTERNAL（500） | 同保存失败回滚 + 提示；读取失败按空数组全部显示回落，不阻断侧栏与设置页其他卡片，卡片展示可重试入口 |
| 网络错误 / 超时 | request 抛错（既有拦截器统一提示） | 同保存失败回滚；不静默丢弃用户操作 |
| GET `/panel/menu-prefs/get` 失败 | — | `hiddenMenus = []`、`menuPrefsError = true`、`menuPrefsLoaded = true`（按全部显示回落）；侧栏正常显示全部菜单；卡片可重试 `loadMenuPrefs()` |
| 当前页面被隐藏 | — | 不跳转、不报错；页面正常访问（隐藏 ≠ 禁用）；侧栏无该项高亮；顶栏标题仍正确 |
| 权限变化（某菜单再次不可见） | — | 菜单树由 `/panel/menu/list` 服务端过滤决定；本地 `hiddenMenus` 保留服务端返回的已存 Key（不主动清除）；重新获得权限后按原隐藏偏好继续隐藏 |
| 保存成功但侧栏未更新 | — | 检查是否用响应 `hidden` 覆盖 `hiddenMenus`（不得只合并提交项）与 `menuOptions` 是否依赖 `hiddenMenus`；不依赖页面刷新 |

## 9. 验收清单（前端 / D4 联调逐条）

- [ ] `frontend/src/types/panel.ts` 含 `MenuPrefsData` / `MenuPrefsUpdateReq`；`frontend/src/api/panel.ts` 含 `menuPrefsGet` / `menuPrefsUpdate`（路径 / 方法 / 请求体与 §2 一致，不直接 fetch）。
- [ ] `panelStore` 含 `hiddenMenus` / `menuPrefsLoaded` / `menuPrefsError` 与 `loadMenuPrefs` / `saveMenuPrefs` / `clearHiddenMenus` / `resetMenuPrefs`；`MainLayout` onMounted 并行 `loadMenu` + `loadMenuPrefs`；退出登录重置（不串用账号偏好）。
- [ ] 过滤纯函数单测：隐藏叶子保留兄弟；隐藏分组整组消失；分组可见子项全部隐藏则分组消失；父分组未隐藏、子项部分隐藏保留剩余子项；顺序不变；不修改入参；隐藏集合中的未知 Key / 暂不可见 Key 被忽略；`children: null` 正常工作。
- [ ] 侧栏使用过滤结果渲染，保存成功无需刷新即时更新；直接输入被隐藏页面地址 / 书签仍可访问；当前页被隐藏不跳转；顶栏标题 / 面包屑仍取未过滤菜单树。
- [ ] 设置页「菜单显示」卡片在「常规」分组可见（两角色与自定义角色均可操作），列出当前账号可见菜单树（含被隐藏项可恢复）；「面板设置」固定开启不可隐藏；除面板设置外全部菜单（含分组与子菜单）可切换。
- [ ] 切换保存：成功 toast「已保存」类提示并更新侧栏；失败回滚开关并提示「菜单显示没有保存到账号」类人话；在途防重。
- [ ] 「显示全部」：有隐藏项时可用，调用 `{clearAll: true}`，成功后全部恢复显示且本地 `hiddenMenus` 为空。
- [ ] 账号隔离：管理员与只读（及两个不同账号）各自隐藏不同菜单互不影响；刷新 / 重新登录保持；同一浏览器切换账号不串用。
- [ ] `panel-settings` 永不可隐藏：卡片无可用关闭入口；即使构造请求含 `panel-settings` 也被服务端 AUTH_012 拒绝且原偏好不变。
- [ ] 无审计副作用：保存 / 显示全部不新增审计日志；不新增权限键；`/panel/menu/list` 请求与响应结构零变化（既有页面与守卫不受影响）。
- [ ] 三主题（木构 / 靛蓝 / 明亮）× 暗 / 亮可用；键盘 Tab 可达、焦点可见；移动端（≤520px）不横向溢出；文案中英双语（用现有 `t()`）。
- [ ] 既有守卫：`menuIcons.test.ts`、`stores/__tests__/panel.test.ts` 等既有前端测试继续通过；新增 store / api / 过滤 / 卡片单测。

## 10. 待复核（无人值守默认项）

| 编号 | 事项 | 本契约默认 | 定稿阶段 |
|------|------|-----------|---------|
| F-01 | 卡片标题 / 说明 / 提示文案与 i18n 英文 | 标题「菜单显示」；说明「隐藏只影响侧栏显示，不影响权限和直接访问」；失败提示「菜单显示没有保存到账号」类文案 | D4 / i18n 字典定稿（不改变接口与调用契约） |
| F-02 | 保存方式 | 契约同时支持「每次切换即保存」与「显式保存按钮」；推荐每次切换即保存 + toast「已保存」 | D4 定稿（PageSpec） |
| F-03 | 分组开关形态与「面板设置」固定呈现 | 分组开关只切换分组自身 Key（不改写子项）；「面板设置」置灰固定开启或不出现在可切换项；取消隐藏分组后子项按各自偏好恢复 | D4 定稿 |
| F-04 | 卡片组件名 / 挂载顺序与样式细节 | 建议 `MenuVisibilityCard.vue`，挂「常规」分组现有 `language-card` 之后；不改设置页整体布局，保留双列卡片布局迁移性 | D4 / 前端实现阶段 |
| F-05 | 偏好加载失败的全局提示策略 | 读取失败按空数组回落、不阻断侧栏，卡片内展示重试；成功 / 失败默认使用 `message.warning` 类提示 | D4 定稿 |
| F-06 | 在途保存并发策略 | 同一时间只允许一个保存请求；请求期间禁用开关或排队最后一次变更 | 前端实现阶段（不改变接口契约） |

## 11. 更新记录

| 版本 | 日期 | 更新说明 |
|------|------|---------|
| v1.0 | 2026-12-28 | 首次生成（v0.8.2 侧栏菜单显示偏好增量 D3 前端调用契约）：依据 api-panel-core.md v3.11（D-P35/D-P36）、prd-panel-core.md v1.14（FR-25 / FR-09 扩展）与 D1 AA S-09-03 / FL v1.10；定义 `MenuPrefsData` / `MenuPrefsUpdateReq` 类型、`menuPrefsGet` / `menuPrefsUpdate` 两个 API 函数、`panelStore` 状态与动作、`filterMenuByHidden` 纯函数过滤规则、`MainLayout` 接入要点（顶栏标题仍取未过滤菜单）、设置页「菜单显示」卡片数据源 / 保存与回退 / 显示全部 / 固定项 / 三主题与可访问性、错误处理表、验收清单与 6 项待复核（F-01~F-06，D4 / 实现阶段定稿，不改变接口与调用契约） |
