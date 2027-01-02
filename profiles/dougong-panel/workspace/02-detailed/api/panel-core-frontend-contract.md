# 斗拱面板 面板基座（panel-core）前端调用契约 —— 侧栏菜单显示偏好（v1.0）+ 登录后新版本提醒（v1.1 增量）

| 属性 | 值 |
|------|-----|
| 版本 | v1.1 |
| 状态 | 稳定 |
| 最后更新 | 2027-01-02 |
| 对应后端接口契约 | `api-panel-core.md` v3.12（增量 v3.11：menu-prefs 两接口，D-P35/D-P36；增量 v3.12：update-check 响应内嵌发布说明 / 发布链接 + 登录后自动检查与弹窗契约，D-P37/D-P38） |
| 对应 PRD | `prd-panel-core.md` v1.15（FR-26 登录后新版本提醒 / FR-16 修订 / FR-23 修订；v1.14 FR-25 侧栏菜单显示偏好 / FR-09 扩展） |
| 对应 D1 | BA v1.10（2.4.2.5 登录后新版本提醒）、AA·FL v1.11（S-12-05 登录后新版本提醒，admin 菜单行「新版本提醒弹窗」）；v1.0 对应 BA v1.9（2.3.1.3 菜单显示偏好）、AA v1.10（S-09-03 / S-09-02）、FL v1.10（管理员 / 只读章「菜单显示设置」行） |
| 对应 D4 | `interaction/{admin,readonly}/panel-core/panel-core.md`（PageSpec 将引用本契约；交互细节与文案以 D4 定稿为准） |

| 输入 | 说明 |
|------|------|
| D0 澄清报告 | `00-architecture/d0-clarification-menu-visibility-2026-12-28.md`（§2 用户拍板 / §3 行为与设计约束）；**v1.1 增量** `00-architecture/d0-clarification-online-update-popup-2027-01-02.md`（§2 用户拍板 / §3 行为与设计约束） |
| 后端契约 | `api-panel-core.md` v3.12（3.3 权限矩阵、3.4 公共规范、4.1.4 接口清单与详情、增量 v3.11 / v3.12；v1.1 增量见 D-P37/D-P38 与增量 v3.12 §A/§E） |
| 现有前端结构 | `frontend/src/api/panel.ts`（集中请求封装 `request`，`RequestOptions.silent` 抑制全局错误提示）、`frontend/src/types/panel.ts`（`PanelMenuItem` / `MenuListData` / `UpdateCheckResultData`）、`frontend/src/stores/panel.ts`（`usePanelStore`：`menuItems` / `loadMenu` / `updateStatus`）、`frontend/src/stores/auth.ts`（`applySession` / `reset` / `isAdmin` / `probeCurrent`）、`frontend/src/layouts/MainLayout.vue`（`toMenuOptions` / `headerTitle` / onMounted 加载）、`frontend/src/views/panel-core/settings/index.vue`（四分组卡片容器，`?tab=update` 标签）、`frontend/src/views/panel-core/settings/components/UpdateCheckCard.vue`（更新卡：开关 / 检查 / 下载 / 2s 轮询 / 下载并校验） |
| 现有后端结构 | `backend/internal/api/panel/routes.go`（`/panel` 会话组与 `own` CSRF 组；update-check 路由既有）、`backend/internal/api/panel/handler.go`（`UpdateCheck` 处理器既有）、`backend/internal/service/panel/updatecheck.go`（`UpdateCheck` / `GitHubReleaseSource.LatestVersion` / `LatestRelease`）、`backend/internal/service/panel/dto.go`（`UpdateCheckResult`）、`backend/internal/service/panel/appearance.go`（`PrefStore` 接口 / `AppearanceView`）、`backend/internal/service/panel/menu.go`（`MenuRegistry` / `TreeFor`）、`backend/internal/store/monitoring/pref.go`（`user_pref` 读写）、`backend/internal/store/migrations/028_user_pref.sql`（`user_pref` 表） |

## 1. 总则

- **范围（v1.0）**：§1~§10 覆盖 v0.8.2 侧栏菜单显示偏好增量的前端调用面与渲染 / 卡片契约——`frontend/src/api/panel.ts` 两个 API 函数、`frontend/src/types/panel.ts` 两个类型、`frontend/src/stores/panel.ts` 状态与动作、`MainLayout` 侧栏过滤纯函数、设置页「菜单显示」卡片数据绑定。**不包含**设置页整体布局改版、主题 / 配色改动与菜单自定义（排序 / 改名 / 改图标 / 链接 / 搜索 / 收藏 / 最近访问）。
- **范围（v1.1 增量）**：§11 覆盖新版本登录后弹窗提醒增量的前端调用与交互契约——`UpdateCheckResultData` 响应类型 additive 扩展、`updateCheckRun` 静默选项、登录成功触发落点（`authStore.applySession` + `MainLayout` 一次性内存标记）、弹窗组件 `NewVersionDialog`（发布说明纯文本安全渲染 / 「在 GitHub 查看」外链 / 「开始更新」「稍后」）、「开始更新」跳转设置页「更新与升级」自动发起既有 `POST /panel/update/download` 衔接、设置页更新检查开关提示文案与错误处理 / 验收清单 / 待复核。两增量互相独立，v1.0 内容继续有效。
- **契约不变**：`GET /panel/menu/list` 请求 / 响应结构与语义完全不变（仍由服务端按角色 / 有效权限过滤下发全部可见菜单树，分组 → 子项两级，`children` 叶子为 `null`）；前端在渲染侧栏时叠加隐藏集合过滤，不修改 `panelStore.menuItems` 原始数据。
- **隐藏语义**：隐藏 ≠ 禁用——隐藏只让菜单项从侧栏消失，不改变权限、接口拦截、直接 URL 访问与当前页面（当前页被隐藏不强制跳转）；顶栏标题 / 面包屑 / 路由高亮仍取未过滤的 `panelStore.menuItems`。
- **按账号个人偏好**：管理员、只读用户与自定义角色各自维护自己的隐藏列表、互不影响；接口只读写当前会话账号本人偏好（无他人账号参数）；不写审计、不新增权限键；持久化以服务端 `user_pref` 键 `panel.hiddenMenus` 为最终依据，`localStorage` 仅可作加载期缓存、不作最终依据（退出登录不串用他人偏好）。
- **请求约定**：全部走 `@/api/http` 的 `request`（自动带会话 Cookie、POST 自动带 `X-CSRF-Token`、统一响应包络 `{code, message, data}` 与错误拦截）；页面 / 组件不直接 `fetch`。POST 不带 CSRF 由全局拦截器按 AUTH_003 处理。
- **栈规约**：激活栈 go-vue3——后端 API 规约 `C:\Users\zhang\.ai-project-engine\stacks\go-vue3\skills\stack-specs\backend-02-api-conventions.md`（响应包络 `{code, message, data}`、路径三段式、错误码分段、不信任前端）；前端规约 `C:\Users\zhang\.ai-project-engine\stacks\go-vue3\skills\stack-specs\SKILL.md`（Vue3 + TS + Vite + Naive UI + Pinia）；格式沿用本模块既有 `api-panel-core.md` 与仓库前端调用契约文档惯例（参考 `server-security-frontend-contract.md` 章节结构）。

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

## 11. v1.1 增量：登录后新版本提醒（登录后自动检查 + 弹窗 + 设置页跳转）

### 11.1 范围与总则

- **目标**：管理员登录成功后，若更新检查开关开启，前端自动检查一次新版本（复用既有 `POST /panel/system/update-check`）；有新版本时弹窗展示新版本号、当前 → 新版本、发布说明与「在 GitHub 查看」发布链接，并提供「开始更新」（在线更新开关开启时关闭弹窗并跳转设置页「更新与升级」自动发起下载并校验）与「稍后」（仅关闭本次）。只读用户与自定义角色不自动检查、不弹窗；失败静默不重试；不新增偏好存储、权限键、审计码、错误码、配置键、数据库迁移。
- **接口复用**：零新增 HTTP 接口 / 零新增前端 API 函数——复用 `POST /panel/system/update-check`（响应 additive 扩展 `releaseNotes` / `releaseNotesTruncated` / `releaseUrl`，D-P37）、`POST /panel/update/download`、`GET /panel/update/status`、`GET /panel/config/detail`；设置页跳转复用既有 `/settings?tab=update` 标签查询参数。
- **过程数据**：登录后触发标记、弹窗展示态、自动下载标记均为前端瞬态（Pinia 内存态），不写 `localStorage` / `sessionStorage` / `user_pref`；刷新 / 切页不重复触发与弹窗；退出后重新登录再触发。
- **触发仅管理员**：`authStore.isAdmin`（`currentUser.role === 'admin'`）；只读与自定义角色不调用 update-check、不弹窗。
- **安全渲染**：发布说明按不可信输入处理——仅以文本插值 / `white-space: pre-wrap` 渲染，**禁止 `v-html`、禁止完整 Markdown 渲染器、禁止渲染原始 HTML**；发布链接仅 https 且新窗口 `rel="noopener noreferrer"`；空发布说明给兜底提示，空 / 非法链接不显示外链。
- **请求约定**：全部走 `@/api/http` 的 `request`（`silent: true` 抑制全局错误提示，用于登录自动检查）；页面 / 组件不直接 `fetch`。POST 自动带 `X-CSRF-Token`。

### 11.2 接口契约摘要（前后端对齐）

| 接口 | 方法 | 鉴权 | CSRF | 请求 body | 响应 `data` | 失败 |
|------|------|------|------|-----------|-------------|------|
| `/panel/system/update-check` | POST | admin（不变） | ✓ | 无 | `UpdateCheckResultData`：既有 `currentVersion` / `latestVersion` / `updateAvailable` / `checkedAt` / `canDownload` + **v3.12 additive** `releaseNotes: string \| null`、`releaseNotesTruncated: boolean`、`releaseUrl: string \| null` | AUTH_001 / AUTH_002 / AUTH_003；AUTH_008（只读 / 自定义角色越权）；PANEL_004（更新检查未开启）；PANEL_005（版本源异常）；INTERNAL |
| `/panel/update/download`（既有，跳转后自动发起） | POST | admin + CSRF | ✓ | 无 | `PanelUpdateStatusData`（既有响应，此刻 state=downloading；进度经 `status` 2s 轮询） | PANEL_016（在线更新未开启）/ PANEL_017（已有任务）/ PANEL_020 等既有异步失败态（经 status.error 呈现）；复用既有处理 |
| `/panel/update/status`（既有） | GET | admin+readonly | — | 无 | `PanelUpdateStatusData`（既有：`onlineUpdate.enabled`、`state`、`staged`、`previous`、`envCheck`、`lastResult` 等） | 既有 |
| `/panel/config/detail`（既有） | GET | admin+readonly | — | 无 | 既有（`updateCheck.enabled` / `onlineUpdate.enabled` 等） | 既有 |

**`POST /panel/system/update-check` 响应字段语义（v3.12，D-P37）**：

- 旧字段类型与语义不变：`currentVersion`、`latestVersion`、`updateAvailable`、`checkedAt`、`canDownload`（=`updateAvailable && online_update=1`）。
- `releaseNotes`：发布说明（GitHub Releases latest 同一响应 `body`）；去首尾空白，空 / 缺失 → `null`；按 Unicode 码点截断至 `UPDATE_CHECK_RELEASE_NOTES_MAX_CHARS`（8000 字符）；`updateAvailable=false` 时为 `null`。
- `releaseNotesTruncated`：`true` 表示发布说明超长被截断（前端在发布说明区域末尾显示「内容过长，已截断」类提示，文案 D4 定稿）；未截断 / `releaseNotes=null` / 无新版本恒 `false`。
- `releaseUrl`：发布链接（同一响应 `html_url`）；仅接受 `https://` 绝对 URL（≤2048 字符），否则 `null`；`null` 时不显示「在 GitHub 查看」。
- **两个调用方共用同一响应**：设置页手动检查（既有，`silent` 默认 false——失败按既有提示展示）与登录后自动检查（v1.1 新增，`silent: true`——任何失败静默不打扰、不弹窗、不重试）。

**示例**：

```json
// 登录后自动检查 / 手动检查共用的成功响应 data（有新版本）
{
  "currentVersion": "0.8.3",
  "latestVersion": "0.8.4",
  "updateAvailable": true,
  "checkedAt": "2027-01-02T08:00:00Z",
  "canDownload": true,
  "releaseNotes": "本次更新：\n- 登录后自动检查新版本并弹窗提醒\n- 支持在弹窗中查看发布说明与链接",
  "releaseNotesTruncated": false,
  "releaseUrl": "https://github.com/xyztony999/dougong/releases/tag/v0.8.4"
}

// 无新版本：additive 三字段仍恒下发（null / false / null）
{
  "currentVersion": "0.8.3",
  "latestVersion": "0.8.3",
  "updateAvailable": false,
  "checkedAt": "2027-01-02T08:00:00Z",
  "canDownload": false,
  "releaseNotes": null,
  "releaseNotesTruncated": false,
  "releaseUrl": null
}
```

**行为约束**：登录自动检查仅管理员；每次登录成功一次（刷新 / 切页不重复；退出重登再触发）；`update_check=0` 时后端返回 PANEL_004（零版本源外呼），前端静默结束；检查失败（PANEL_004 / PANEL_005 / 网络 / INTERNAL）静默不弹窗、不弹错、不重试；无新版本不弹窗；不新增接口 / 错误码 / 权限键 / 审计码 / 配置键 / 迁移。

### 11.3 类型定义（`frontend/src/types/panel.ts` 扩展）

```ts
/** ---- POST /panel/system/update-check（过程数据不落库，D-P09；v3.12 additive，D-P37） ---- */

export interface UpdateCheckResultData {
  currentVersion: string
  latestVersion: string | null
  updateAvailable: boolean
  checkedAt: string
  /** v3.8 additive（D-P34）：=updateAvailable 且 online_update=1——页面据此出现「下载并校验」入口 */
  canDownload?: boolean
  /** v3.12 additive（D-P37）：发布说明（纯文本；空/缺失为 null；超长已截断时为 true；不落库） */
  releaseNotes?: string | null
  /** v3.12 additive：releaseNotes 是否因超长被截断（前端据此显示截断提示；未截断/空为 false） */
  releaseNotesTruncated?: boolean
  /** v3.12 additive：发布链接（仅 https 绝对 URL，否则 null；null 时不显示「在 GitHub 查看」） */
  releaseUrl?: string | null
}
```

约定：新增字段为可选属性（`?`，与既有 `canDownload?` 口径一致，兼容旧后端）；后端 v3.12 恒下发三字段；前端展示时 `releaseNotes` 按不可信纯文本处理（不做 HTML 解析）、`releaseUrl` 需为 `https://` 才渲染外链（服务端已校验，前端可再做一层 `startsWith('https://')` 防御）。

### 11.4 API 函数清单（`frontend/src/api/panel.ts`：零新增函数，扩展既有 `updateCheckRun`）

```ts
/**
 * 触发单次版本检查（I-P05：update_check=1 且 admin；v3.12 起亦供登录后自动检查复用）。
 * options.silent=true 抑制全局错误提示（登录后自动检查：任何失败静默、不重试）；
 * 设置页手动检查不传参，行为与既有完全一致。
 */
export function updateCheckRun(options: { silent?: boolean } = {}): Promise<UpdateCheckResultData> {
  return request<UpdateCheckResultData>('/panel/system/update-check', {
    method: 'POST',
    silent: options.silent
  })
}
```

- **零新增 API 函数**：`updateStatus(options)` / `updateDownload()` / `updateInstall(req)` / `updateRollback(req)` / `configDetail()`（既有函数名以实际文件为准）零变化；前端 API 函数与 23 个 HTTP 接口的对应关系不变。
- 命名映射（供 D4 PageSpec / 前端实现引用）：`updateCheckRun` ↔ POST `/panel/system/update-check`（手动 + 登录自动共用）；`updateDownload` ↔ POST `/panel/update/download`（弹窗「开始更新」跳转后由更新卡自动调用）；`updateStatus` ↔ GET `/panel/update/status`。

### 11.5 状态管理（`frontend/src/stores/panel.ts` 增量）

在 `usePanelStore` 内新增（全部为瞬态内存态，**不持久化**——不写 `localStorage` / `sessionStorage` / `user_pref`）：

| 状态 / 动作 | 类型 | 说明 |
|-------------|------|------|
| `loginUpdatePending` | `Ref<boolean>` | 登录成功后一次性自动检查标记（初始 `false`；仅 `authStore.applySession` 置 `true`） |
| `loginUpdateNotice` | `Ref<UpdateCheckResultData \| null>` | 登录后新版本提醒弹窗数据（非 `null` 即弹窗可见；仅当 `updateAvailable === true` 时置值） |
| `pendingUpdateAutoDownload` | `Ref<boolean>` | 「开始更新」跳转设置页后自动发起一次下载的瞬态标记（初始 `false`） |
| `markLoginUpdatePending(): void` | 动作 | `loginUpdatePending = true`（仅由 `authStore.applySession` 登录成功回调调用） |
| `runLoginUpdateCheck(): Promise<void>` | 动作 | ①若 `!loginUpdatePending` 直接返回；②**同步消耗标记** `loginUpdatePending = false`（确保只触发一次，刷新后标记已失不重复）；③若 `!authStore.isAdmin` 直接返回（只读 / 自定义角色不调用接口、不弹窗）；④`try { const data = await updateCheckRun({ silent: true }); if (data.updateAvailable === true) loginUpdateNotice = data } catch { /* 静默：不弹窗、不提示、不重试 */ }` |
| `dismissLoginUpdateNotice(): void` | 动作 | `loginUpdateNotice = null`（「稍后」/ ESC / 遮罩：仅关闭本次，不写任何存储） |
| `requestUpdateAutoDownload(): void` | 动作 | `pendingUpdateAutoDownload = true`（仅当 `canDownload === true` 时调用） |
| `consumeUpdateAutoDownload(): boolean` | 动作 | 读取并清零 `pendingUpdateAutoDownload` 后返回原值（设置页更新卡自动下载前消费一次） |
| `resetLoginUpdatePrompt(): void` | 动作 | `loginUpdatePending = false`、`loginUpdateNotice = null`、`pendingUpdateAutoDownload = false`（退出 / 会话失效时由 `authStore.reset()` 调用，不串用账号状态） |

**`authStore` 接线（`frontend/src/stores/auth.ts`）**：

- `applySession(data)` 成功后（密码 / TOTP / passkey / 恢复码登录及初始化完成均经此写入登录态）调用 `usePanelStore().markLoginUpdatePending()`——即「登录成功回调」触发点。
- `reset()` 在既有 `usePanelStore().resetMenuPrefs()` 之外追加 `usePanelStore().resetLoginUpdatePrompt()`。
- `probeCurrent()`（页面刷新 / 首访会话探测）**不调用** `applySession` → 刷新不置标记、不重复触发自动检查与弹窗。
- 自定义角色 `role !== 'admin'` → `isAdmin` 为 false → 不调用 update-check、不弹窗。

### 11.6 登录后触发契约（`authStore.applySession` + `MainLayout.vue`）

1. 管理员成功登录（`authStore.applySession`）→ `panelStore.markLoginUpdatePending()`（内存标记，零持久化）。
2. 登录后进入主界面（`MainLayout.vue` `onMounted`，与 `loadMenu()` / `loadMenuPrefs()` 并行且互不依赖）→ 调用 `panelStore.runLoginUpdateCheck()`：
   - 非管理员或标记为假 → 不发起任何请求；
   - 管理员且标记为真 → 同步消耗标记 → `updateCheckRun({ silent: true })` 恰好一次；
   - 成功且 `updateAvailable === true` → `loginUpdateNotice = data` → 弹窗组件显示；
   - 成功但 `updateAvailable === false` → 不弹窗；
   - 失败（PANEL_004 / PANEL_005 / AUTH_* / 网络 / INTERNAL）→ 静默忽略（`silent: true` 抑制全局错误；`catch` 不弹提示、不弹窗、不重试；AUTH_001/002 的全局跳登录仍按既有拦截器行为）。
3. 同一登录会话内刷新 / 切页 / 路由切换：内存标记已消耗且 `probeCurrent` 不置标记 → 不重复触发与弹窗。
4. 退出登录（`authStore.reset()`）→ 清空标记 / 弹窗 / 自动下载标记；重新登录（再次 `applySession`）→ 再触发一次（若仍有新版本则再次提醒）。
5. 不做「跳过此版本」「不再提醒」持久化；不写 `user_pref` / `localStorage` / `sessionStorage`。

### 11.7 弹窗组件契约（建议 `frontend/src/components/NewVersionDialog.vue`，挂载于 `MainLayout.vue` 根级单实例；组件名 / 视觉由 D4 定稿）

**显示驱动**：`panelStore.loginUpdateNotice !== null` 时显示；`dismissLoginUpdateNotice()` 置 `null` 即关闭。

**内容结构**：

| 区域 | 数据来源 | 展示规则 |
|------|---------|---------|
| 标题 | `latestVersion` | 含「发现新版本」与 `v{latestVersion}`（新版本号醒目；文案与 i18n 英文由 D4 定稿） |
| 版本对照 | `currentVersion` → `latestVersion` | 当前版本 → 新版本号（清晰对照，如 `v0.8.3 → v0.8.4`） |
| 本次更新内容 | `releaseNotes` | 可滚动区域（如 `max-height: 240px; overflow-y: auto`）；**纯文本渲染**（`{{ releaseNotes }}` + `white-space: pre-wrap` 保留换行，禁止 `v-html` / 不解析 Markdown / 不渲染原始 HTML）；`releaseNotesTruncated === true` 时在区域末尾显示截断提示（如「内容过长，已截断」类文案，D4 定稿）；`releaseNotes == null || releaseNotes.trim() === ''` 时显示兜底提示（如「本次发布未提供更新说明」类文案，D4 定稿） |
| 发布链接 | `releaseUrl` | 仅 `releaseUrl` 非空且以 `https://` 开头时渲染 `<a :href="releaseUrl" target="_blank" rel="noopener noreferrer">`（文案如「在 GitHub 查看」）；点击为独立外链，**不关闭弹窗**；`releaseUrl` 为 `null` 时不渲染该链接 |
| 主按钮「开始更新」 | `canDownload` | 仅 `canDownload === true` 可用：点击 → `dismissLoginUpdateNotice()` → `panelStore.requestUpdateAutoDownload()` → `router.push({ path: '/settings', query: { tab: 'update' } })`；`canDownload !== true` 时按钮禁用，并展示提示（如「需先在设置页开启在线更新」类文案，D4 定稿）+ 提供跳转设置页「更新与升级」入口（如「前往设置页」链接/按钮：点击 → `dismissLoginUpdateNotice()` → `router.push({ path: '/settings', query: { tab: 'update' } })`，**不置** `pendingUpdateAutoDownload`、不自动下载） |
| 次按钮「稍后」 | — | 点击 → `dismissLoginUpdateNotice()`（仅关闭本次弹窗；不写偏好 / 本地持久化；不置自动下载标记） |
| 关闭方式 | — | ESC 键 / 遮罩点击与「稍后」等价（均仅关闭本次）；关闭后不自动再次弹出（同一登录会话不再触发） |

**无障碍与主题**：`role="dialog" aria-modal="true"` + `aria-labelledby` 指向标题；打开时焦点移入弹窗并在弹窗内循环、关闭后还原焦点；`n-modal` 或 Naive 等价组件沿用既有主题令牌（`var(--dg-*)` / Naive 组件），兼容木构 / 靛蓝 / 明亮三套主题 × 暗 / 亮模式，不新增硬编码色值；发布说明区域可键盘滚动；移动端窄屏不横向溢出；中英双语 i18n（新增文案键中英成对）。

**边界行为**：已有更新任务进行中或已有已就绪暂存版本时，「开始更新」仍按上述流程跳转设置页更新卡展示现有状态、不重复发起（见 11.8）；弹窗不阻塞登录后的页面加载与其它操作。

### 11.8 设置页「更新与升级」衔接与自动下载契约（`settings/index.vue` + `UpdateCheckCard.vue`）

- **跳转定位**：`/settings?tab=update`——复用既有设置页标签查询参数（`settings/index.vue` 的 `tabFromQuery` 已支持 `update` = 「更新与升级」标签，`watch(route.query.tab)` 同步激活）；不新增路由 / 不改标签结构。
- **自动下载标记消费**：`UpdateCheckCard.vue` 在挂载并取得更新状态（既有 `loadUpdateStatus()` / `updateStatus`）后调用 `const auto = panelStore.consumeUpdateAutoDownload()`（仅消费一次；直接打开设置页时标记为 `false`，行为与既有完全一致）。`auto === true` 时按以下顺序判定：
  1. **在线更新开关未开启**（`status.onlineUpdate.enabled !== true`，或已加载的 `configDetail.onlineUpdate !== true`）→ **不调用** `updateDownload()`，保持既有「在线更新未开启」状态展示（弹窗侧本应禁用按钮，此为兜底）；
  2. **已有进行中任务**（`status.state` ∈ `downloading` / `verifying` / `installing`）或**已有已就绪暂存版本**（`status.staged !== null`）→ **不调用** `updateDownload()`，仅展示现有状态（进行中继续既有 2s 轮询；已就绪由管理员按既有流程点击「安装并重启」并输入目标版本号强确认）；
  3. 否则 → 自动调用 `updateDownload()` **一次**（等同管理员点击「下载并校验」：异步受理后沿用既有 2s 轮询 / 进度 / 校验结果展示 / `panel_update_downloaded` 审计；不新增确认步骤——下载并校验为既有显式动作的自动发起，安装仍须强确认）；
  4. 自动调用若被同步拒绝（PANEL_016 / PANEL_017 等）→ 复用既有 `UpdateCheckCard` 错误处理（提示 + 重拉 `updateStatus`；不弹窗内新增错误码或提示体系）。
- **幂等 / 防重复**：自动下载仅由 `pendingUpdateAutoDownload` 瞬态标记触发一次；标记在消费时清零；页面刷新 / 再次进入设置页不自动下载。
- **既有能力不变**：手动「检查更新」按钮、更新检查 / 在线更新两开关、下载并校验 / 安装并重启 / 回滚到上一版按钮、确认弹窗（输入目标版本号）、2s 轮询、`UpdateRestartMask` 重启等待遮罩均保持既有行为（见 v1.0 与 PageSpec v1.14）。

### 11.9 设置页开关提示文案与用户文档同步

- **更新检查开关开启确认文案（`UpdateCheckCard.vue`）**：原「开启后可手动检查新版本，面板不会自动外呼」类表述与新行为冲突，改为如实描述——建议「开启后管理员登录时会自动检查一次，也可手动检查」（精确中文措辞与英文 i18n 文本由 D4 定稿；关闭确认文案「关闭后完全禁止检查外呼」语义不变）；仅文案变更，不改变 `configUpdate({ updateCheck })` 接口调用与开关逻辑。
- **在线更新开关关闭态提示**：弹窗「开始更新」禁用提示与更新卡既有文案可共用「需先在设置页开启在线更新」类文案（由 D4 统一）。
- **用户文档同步**：帮助文档 / README 中「不会自动检查 / 仅手动检查」类表述按 D4 提供的受影响清单同步更新为新的行为描述（本契约仅登记范围，不涉及接口）。

### 11.10 错误处理表（v1.1 增量）

| 场景 | 响应 / 状态 | 前端处理 |
|------|-------------|---------|
| 登录后自动检查：更新检查未开启 | PANEL_004（update_check=0，零版本源外呼） | 静默结束（不弹窗、不提示、不重试）；不视为异常 |
| 登录后自动检查：版本源不可达 / 超时 / 格式不符 / 响应体超限 | PANEL_005 | 静默结束（不弹全局错误、不弹窗、不重试）；登录与面板功能不受影响 |
| 登录后自动检查：网络错误 / 会话失效 / CSRF 失败 / INTERNAL | 请求异常 / AUTH_001 / AUTH_002 / AUTH_003 / INTERNAL | 静默结束不重试（`silent: true` 抑制全局业务提示；AUTH_001/002 的全局跳登录沿用既有拦截器行为） |
| 登录后自动检查：无新版本 | `updateAvailable: false` | 不弹窗（additive 字段不参与判断） |
| 只读 / 自定义角色登录 | — | 不调用 update-check、不弹窗（`isAdmin` 判定；即使绕过调用，服务端 AUTH_008 拒绝） |
| 同一登录会话内刷新 / 切页 | — | 不重复触发自动检查与弹窗（内存标记已消耗；刷新不调用 `applySession`） |
| 发布说明为空 / 缺失 | `releaseNotes: null` | 弹窗显示兜底提示（如「本次发布未提供更新说明」类文案），版本号与按钮正常 |
| 发布说明超长被截断 | `releaseNotesTruncated: true` | 在发布说明区域末尾显示截断提示（如「内容过长，已截断」类文案）；内容仍可滚动查看 |
| 发布说明含 HTML / 脚本 / Markdown | `releaseNotes` 原始文本 | 以纯文本渲染（文本节点 / `pre-wrap`），不执行脚本、不解析 HTML；不引入 Markdown 渲染器 |
| 发布链接为空或非 https | `releaseUrl: null` | 不显示「在 GitHub 查看」外链；弹窗其余内容正常 |
| 在线更新开关关闭（`online_update=0`，`canDownload=false`）时查看弹窗 | `canDownload: false` | 「开始更新」禁用 + 提示需先在设置页开启在线更新 + 提供跳转设置页「更新与升级」入口（不自动下载、不置自动下载标记） |
| 已有进行中更新任务 / 已有暂存版本时点「开始更新」 | 既有 `GET /panel/update/status` 状态 | 跳转设置页更新卡展示现有状态、不重复发起下载；进行中继续既有轮询；已就绪由管理员按既有流程强确认安装 |
| 跳转后自动发起下载被拒（任务进行中 / 开关关闭 / 其它同步拒绝） | PANEL_016 / PANEL_017 等 | 复用 `UpdateCheckCard` 既有错误处理（提示 + 重拉 status）；不新增错误码与提示语体系 |
| 弹窗点「稍后」/ ESC / 遮罩 | — | 仅关闭本次弹窗；不写偏好 / 本地持久化；不置自动下载标记；同一登录会话刷新不再弹；重新登录且仍有新版本会再次提醒 |
| 「在 GitHub 查看」被点击 | `releaseUrl`（https） | 新窗口打开（`target="_blank" rel="noopener noreferrer"`），不关闭弹窗、不影响自动检查状态 |
| 设置页「检查更新」手动检查失败 | PANEL_004 / PANEL_005 等 | 保持既有行为与既有错误文案（不被登录自动检查的静默策略影响） |

### 11.11 验收清单（前端 / D4 联调逐条）

- [ ] `UpdateCheckResultData` 含 `releaseNotes?` / `releaseNotesTruncated?` / `releaseUrl?`；`updateCheckRun(options)` 支持 `silent` 透传且设置页手动检查不传参行为不变；零新增 API 函数。
- [ ] `panelStore` 含 `loginUpdatePending` / `loginUpdateNotice` / `pendingUpdateAutoDownload` 与 `markLoginUpdatePending` / `runLoginUpdateCheck` / `dismissLoginUpdateNotice` / `requestUpdateAutoDownload` / `consumeUpdateAutoDownload` / `resetLoginUpdatePrompt`；`authStore.applySession` 置标记、`authStore.reset` 清空。
- [ ] 管理员密码 / TOTP / passkey / 恢复码登录成功后自动调用 `POST /panel/system/update-check` 一次（`silent: true`）；刷新页面、切换路由不再调用；退出后重新登录再次调用。
- [ ] 只读用户与自定义角色登录不调用 update-check、不弹窗；管理员且 `update_check=0` 时后端 PANEL_004 返回后前端静默不弹窗不提示。
- [ ] 检查失败（PANEL_005 / 网络 / INTERNAL）静默（无全局 toast、无弹窗、无重试）；`updateAvailable=false` 不弹窗。
- [ ] 弹窗展示：标题含「发现新版本」与 `latestVersion`；当前 → 新版本对照正确；发布说明可滚动、换行保留、HTML 按纯文本显示（XSS 用例不执行）；截断标记与空发布说明兜底提示正确；`releaseUrl` 为空隐藏外链、https 链接新窗口打开且 `rel="noopener noreferrer"`、不关闭弹窗。
- [ ] 「开始更新」：`canDownload=true` 关闭弹窗 → 跳转 `/settings?tab=update` → 更新卡自动发起 `POST /panel/update/download` 一次并沿用 2s 轮询；已有进行中任务 / 已就绪暂存版本 / 开关关闭时不重复发起；`canDownload=false` 时按钮禁用 + 提示 + 跳转不带自动下载；跳转定位到「更新与升级」标签。
- [ ] 「稍后」/ ESC / 遮罩仅关闭本次弹窗；不写 `localStorage` / `sessionStorage` / `user_pref`；同一登录会话不重复弹；重新登录仍有新版本再次弹窗。
- [ ] 设置页更新检查开关开启确认文案已改为如实描述（中英成对）；帮助 / README 相关表述按清单同步。
- [ ] 三主题（木构 / 靛蓝 / 明亮）× 暗 / 亮可用；键盘可达（Tab 聚焦、ESC 关闭、焦点进入 / 还原）、移动端窄屏不横向溢出；既有在线更新与菜单显示测试继续通过（`settings` / `UpdateCheckCard` / `panelUpdate.test.ts` 等）。

### 11.12 待复核（无人值守默认项）

| 编号 | 事项 | 本契约默认 | 定稿阶段 |
|------|------|-----------|---------|
| F-01 | 更新检查响应扩展字段命名与形态（R-01） | 既有 5 字段不变，additive 扩展 `releaseNotes?: string \| null`、`releaseNotesTruncated?: boolean`、`releaseUrl?: string \| null`（恒下发；无新版本为 null / false / null） | 后端 v3.12 已定稿（api-panel-core.md D-P37）；待用户复核（D2 待复核-12） |
| F-02 | 发布说明截断上限与发布链接校验（R-02） | `UPDATE_CHECK_RELEASE_NOTES_MAX_CHARS=8000`（Unicode 码点，超出置 truncated）；`UPDATE_CHECK_RELEASE_URL_MAX_LEN=2048` 且仅 `https://` 绝对 URL；响应体上限 1 MiB；均编译期常量、不可配 | 后端 v3.12 已定稿（D-P37）；待用户复核（D2 待复核-13） |
| F-03 | 登录自动检查前端触发落点（R-03） | `authStore.applySession`（登录成功回调）置一次性内存标记 `loginUpdatePending`；`MainLayout` onMounted 消费并调用 `updateCheckRun({ silent: true })`；刷新（`probeCurrent`）不触发；零持久化存储 | D3 已定稿（D-P38 / 本契约 §11.5~11.6）；D4 可在 PageSpec 引用；待用户复核（D2 待复核-14） |
| F-04 | 登录自动检查结果与设置页更新卡状态衔接（R-04） | 登录自动检查结果仅用于弹窗展示（`loginUpdateNotice`），不复用设置页更新卡的 `updateCheckResult` / 手动检查结果；弹窗关闭后设置页仍由「检查更新」手动填充 | D3 / D4 默认；待用户复核（D2 待复核-15） |
| F-05 | 弹窗形态、文案、安全渲染与无障碍细节（R-05） | 建议组件 `NewVersionDialog.vue` 挂 `MainLayout` 根级；标题含「发现新版本」+ 版本号；可滚动发布说明纯文本（`pre-wrap`，禁止 `v-html`）；截断 / 空态兜底文案、按钮文案（开始更新 / 稍后 / 在 GitHub 查看 / 前往设置页）与布局 / 窄屏 / 焦点细节由 D4 定稿 | D4 定稿；待用户复核（D2 待复核-16） |
| F-06 | 已有进行中任务 / 暂存版本时的处理（R-06） | 点「开始更新」仍跳转设置页更新卡展示现有状态、不重复发起 `updateDownload`；遇 PANEL_016 / PANEL_017 等复用既有错误处理与重拉 status | D3 已定稿（D-P38 / 本契约 §11.8）；D4 可在 PageSpec 引用；待用户复核（D2 待复核-17） |
| F-07 | 设置页开关提示文案与用户文档同步（R-07） | 更新检查开关开启确认文案改为如实描述「开启后管理员登录时会自动检查一次，也可手动检查」（中英成对）；帮助 / README 受影响表述按 D4 清单同步 | D4 / 文档同步定稿；待用户复核（D2 待复核-18） |

> **用户确认记录（2027-01-02）**：用户 2027-01-02 已确认采纳本契约全部默认（F-01~F-07 按现状采纳、原默认内容不变；对应 PRD 待复核-12~18 与 admin D4 7 项交互确认默认）。

## 12. 更新记录

| 版本 | 日期 | 更新说明 |
|------|------|---------|
| v1.0 | 2026-12-28 | 首次生成（v0.8.2 侧栏菜单显示偏好增量 D3 前端调用契约）：依据 api-panel-core.md v3.11（D-P35/D-P36）、prd-panel-core.md v1.14（FR-25 / FR-09 扩展）与 D1 AA S-09-03 / FL v1.10；定义 `MenuPrefsData` / `MenuPrefsUpdateReq` 类型、`menuPrefsGet` / `menuPrefsUpdate` 两个 API 函数、`panelStore` 状态与动作、`filterMenuByHidden` 纯函数过滤规则、`MainLayout` 接入要点（顶栏标题仍取未过滤菜单）、设置页「菜单显示」卡片数据源 / 保存与回退 / 显示全部 / 固定项 / 三主题与可访问性、错误处理表、验收清单与 6 项待复核（F-01~F-06，D4 / 实现阶段定稿，不改变接口与调用契约） |
| v1.1 | 2027-01-02 | 增量 D3 前端调用契约（登录后新版本提醒，依据 api-panel-core.md v3.12 增量 v3.12 D-P37/D-P38、prd-panel-core.md v1.15 FR-26 / FR-16 修订 / FR-23 修订、D1 BA v1.10 / AA·FL v1.11）：新增 §11（v1.1 增量）——接口契约摘要（复用 `POST /panel/system/update-check`，响应 additive 扩展 `releaseNotes` / `releaseNotesTruncated` / `releaseUrl`；弹窗「开始更新」跳转后复用既有 `POST /panel/update/download` 与 `GET /panel/update/status`）；`UpdateCheckResultData` 类型扩展；`updateCheckRun(options: { silent?: boolean })` 扩展（零新增 API 函数）；`panelStore` 新增瞬态状态 `loginUpdatePending` / `loginUpdateNotice` / `pendingUpdateAutoDownload` 与六个动作；`authStore.applySession` 登录成功置标记 + `MainLayout` 消费（每次登录一次、刷新不重复、退出重登再触发、仅管理员、失败静默、零持久化）；弹窗组件 `NewVersionDialog.vue` 契约（新版本号 / 当前 → 新版本 / 可滚动发布说明纯文本安全渲染 / 截断与空态兜底 / 「在 GitHub 查看」https 外链 / 「开始更新」「稍后」/ `canDownload=false` 禁用并提示先开启 / 已有任务或暂存版本不重复发起 / a11y 与三主题）；设置页「更新与升级」`?tab=update` 与自动下载一次性消费契约；更新检查开关开启确认文案与用户文档同步清单；错误处理表；验收清单；7 项待复核（F-01~F-07，对应 D2 待复核-12~18）；**用户 2027-01-02 已确认采纳全部默认（F-01~F-07 按现状采纳，原默认内容不变）** |
