# PageSpec · help（帮助与文档） · 只读用户（readonly）

| 属性 | 值 |
|------|-----|
| 版本 | v1.1 |
| 状态 | 草稿（v1.1 官网发布上线增量（D4 2027-01-02）：**面板内置帮助（S-98）无新增页面 / 路由 / Action / 字段 / 交互变化**，readonly 与 admin 同界面同数据无差异（负空间 0 项不变）；唯一数据源升级至 api-help v1.1（§3.7 部署契约）与 help-frontend-contract v1.1（§4.9）；上线约定仅涉及官网静态站与部署流水线（见 `../guest/help/help.md` v1.1 §4.7），面板侧不适用；D4 初始生成（v1.0）：**2026-12-26 用户复核：⚠️A1~A16、7 项交互确认默认与 D4 自行裁定默认全部按默认口径确认**；Gate 1 修复轮已同步 admin 的筛选保留 `code` 规则、搜索分词 / 匹配边界与契约一致性注记，不升版本） |
| 最后更新 | 2027-01-02（v1.1 官网发布上线增量（依据 api-help.md v1.1 §3.7、help-frontend-contract.md v1.1 §4.9、prd-help.md v1.1 FR-29~36、D1 三文档 v1.1 ⚠️A17~A22）：**面板帮助无新增页面 / 路由 / Action / 字段 / 可视交互**；头部唯一数据源与 §2 增量说明 / §8 第 12 项 / §9 v1.1 行 / §10.1~10.3 / 待复核增量说明与跨模块 XM-8~XM-10 同步；官网页面与上线约定见 `../guest/help/help.md` v1.1）；2026-12-26（**Gate 1 修复轮，不升版本**：§8 第 9 项同步 admin 搜索分词 / 匹配边界、同一测试向量与错误码保留 `code` 规则；§10.2 / 10.3 同步契约一致性与自检范围（临时脚本未入库、不可复跑）；待复核 D4-R5 / 跨模块契约说明改为「已对齐」；**2026-12-26 用户复核：⚠️A1~A16 与全部默认项按默认口径确认**；v1.0 首次生成：只读视角 `/help`（hybrid：帮助首页 / 文档阅读 / 帮助搜索 / 错误码查询 + 错误码详情 NDrawer）与 admin 文档 **完全一致、无负空间差异**；S-98-01~04 / FR-13~16 / 只读用户章 4 个菜单行全覆盖；**0 新增 HTTP 接口 / 0 POST / 0 CSRF / 0 写操作**；既有复用 `GET /panel/menu/list`（帮助页不直接调用）与 `GET /panel/system/version`（可选 `silent`）；5 个本地数据 Action（8 个物理生成文件）+ 3 个纯函数 + `copyText`；**负空间 0 项**；4 条路由；无表单；官网页面见 `../guest/help/help.md`；FX 质量清单与输出校验） |
| 用户类型 | readonly（只读用户；admin 与 readonly 同一帮助界面与数据；只读用户访问官网时以访客身份，见 `../guest/help/help.md`） |
| 唯一数据源 | `02-detailed/api/api-help.md` v1.0 + **v1.1**（§3.1 / §3.3 / §3.4 / §3.5 / §3.6 / §4.1 / §4.2 / §4.6；§3.7 部署契约为官网发布上线、不改面板帮助接口/字段）+ `02-detailed/api/help-frontend-contract.md` v1.0 + **v1.1**（§2 / §3 / §5 / §6 / §7；§4.9 部署与上线契约仅官网）；`prd-help.md` v1.0 + **v1.1** FR-13~16（面板帮助）/ FR-29~36（官网发布上线，面板不适用）；`function-list-help.md` v1.0 + **v1.1** 只读用户章 4 个菜单行（不变）；admin 视角 PageSpec `../admin/help/help.md` v1.0 + **v1.1**（本文件为只读视角对照 / 确认文档；v1.1 两角色同口径） |
| 组件体系 | Vue 3 + Naive UI + 既有 `MainLayout`（同 admin；只读视角不隐藏任何帮助视图或按钮——帮助无写入口，无负空间）；落点与 admin 相同：`frontend/src/views/help/index.vue` + `components/`、`data.ts`、`frontend/src/types/help.ts`、`frontend/src/utils/helpSearch.ts`、`frontend/src/router/index.ts`、`frontend/src/layouts/MainLayout.vue`（`MENU_ICONS.help`）、`frontend/src/i18n/locales/en-US/` 词条 |
| 确认方式 | headless run：7 项交互确认依据 D3 契约（api-help v1.0 D-01~D-16 / §3.3 权限矩阵 / §3.5）+ PRD FR-13~16 + FL v1.0（只读用户章 4 菜单行）+ admin PageSpec v1.0 推导；无人值守，默认项见文末「待复核（无人值守默认项）」；**v1.1 增量（官网发布上线）：面板帮助无新增页面 / 路由 / Action / 字段 / 可视交互，7 项交互确认与 D4-R1~D4-R5 全部沿用 v1.0（已用户确认），无新增面板侧默认项** |

## 第 1 节 模块元信息

| 项 | 值 | 确认依据 |
|----|-----|---------|
| 模块编码 | help（面板路由前缀 `/help`；无后端域前缀、无 HTTP 接口） | api §3.1 / D-01 / D-10 |
| 业务类型 | 同 admin：**内容 / 工具型只读**（三类业务单据均不适用；无聚合根、无状态机、无写操作、无持久化） | api 1.4；分册 2.1；admin 第 1 节 |
| 页面类型 | **hybrid**（与 admin 同：`/help` 4 视图 + 错误码详情 NDrawer；无写入口、无负空间） | 分册 2.2；admin 第 1 节 |
| UI 框架 | Naive UI + 既有 `MainLayout`、面板既有主题 / 暗色模式（同 admin；不引入官网 M3 令牌） | 栈版本表；admin 头部 |
| 状态管理 | 同 admin：**不新增 Pinia store**；页面局部状态（`q` / `activeCategory` / 错误码 `family` / `module` / `keyword` / 展开集合 / Drawer 开关 / 复制反馈 / `versionInfo`）；语言取既有 `currentLang`；无持久化 | help-frontend-contract §3.2 / §3.3 |
| 错误处理 | 同 admin：**0 新增 HTTP 接口、0 运行时业务错误码**；未登录 / 会话过期 → 既有路由守卫跳 `/login`（`AUTH_001` / `AUTH_002` 既有语义）；`AUTH_008` / `RATE_LIMITED` 仅可能随既有 `versionGet` 等既有接口出现，由既有 `http.ts` 拦截器处理（帮助页无新增错误分支；`versionGet` `silent: true` 静默）；数据模块加载异常 / slug 不存在 / 目标语言缺失 / 直达 code 不存在 / 搜索无结果 / 复制失败 → 与 admin 第 1 节及 4.1~4.4 完全一致；不写审计、无权限键 | api §3.3 权限矩阵 / §3.5 / §3.6；admin 第 1 节 |
| 只读边界 | 帮助页**本身即纯只读**：无任何写操作 / 写按钮 / 表单；不展示编辑、收藏、评论、反馈入口；不新增权限键；不写审计。**readonly 与 admin 完全同界面、同数据、同功能**（FL v1.0 只读用户章：「帮助无变更入口，无负空间差异」）；无任何只读不可见项 | FL 只读用户章；ADR-018；api §3.3 |

**7 项交互确认**（headless 推导，只读视角；与 admin 完全一致）：① 模块元信息见本节；② 查询条件：文档 `slug`（路径）、搜索 `q`（`/help/search?q=`）、错误码 `code` / `family` / `module` / `keyword`（`/help/error-codes` query）——全为本地数据 / 纯函数；③ 表格列 / 列表结构：帮助首页 9 类分类卡片 + 展开文档行、文档阅读侧栏 / 正文 / 上下篇、搜索结果列表（错误码组 / 文档组）、错误码分组列表 + 详情 NDrawer（与 admin 同，字段见 4.1~4.4）；④ operList：**不适用**（无 API / 无 operList 字段 / 无权限按钮；全部按钮为本地只读交互；**无写操作按钮，故无负空间**）；⑤ 表单分组：**无表单提交**（第 5 节；只读查询控件 6 类同 admin）；⑥ 详情 Card：文档阅读页（4.2）+ 错误码详情 NDrawer（4.4.2），同 admin；⑦ 页面类型覆盖：hybrid（单路由前缀 4 视图 + NDrawer），同 admin。

## 第 2 节 Action 定义（与 API 一一对应；只读视角）

> **S7 一致性**：与 admin 第 2 节完全一致——**新增 HTTP 接口 0 ↔ 新增 HTTP Action 0**；既有复用 2 条（均为 GET）；本地 5 个数据 Action（8 个物理生成文件）+ 3 个纯函数 + `copyText`；**0 POST / 0 CSRF / 0 写接口**。帮助模块无任何写操作，因此 **readonly 负空间 = 0 项**（与 migration 的 6 项 POST 负空间不同：帮助无写入口可隐藏）。
>
> **v1.1 增量（2027-01-02 官网发布上线）**：`api-help.md` v1.1 §3.7 / `help-frontend-contract.md` v1.1 §4.9 的部署与上线契约仅涉及官网静态站与部署流水线，**面板内置帮助无新增页面 / 路由 / Action / 字段 / 交互变化**；readonly 与 admin 仍完全同界面、同数据、无负空间；Action 表与 v1.0 完全一致（官网约定见 `../guest/help/help.md` v1.1 §4.7）。

**只读 Action 表（全部对 readonly 可达；均无 `permission` 约束——登录会话即可）**：

| Action | 方法 / 类型 | 路径 / 数据源 | 页面 | readonly 权限 | CSRF / 网络 |
|--------|------------|--------------|------|--------------|------------|
| menuList | GET（既有） | /panel/menu/list | 侧栏「帮助」菜单入口（既有 `MainLayout` / `panelStore` 加载；**帮助页不直接调用**）；菜单节点 `{key:"help", title:"帮助", path:"/help", icon:"help", order:920, children:null}`（无 Permission） | 登录会话；菜单可见（无 Permission + Visibility 含 readonly） | —（GET） |
| versionGet | GET（既有） | /panel/system/version | 帮助首页（`/help`）可选当前面板版本（`versionGet({ silent: true })`） | 登录会话；`silent: true` 静默失败，不阻塞 | —（GET） |
| helpMeta / helpNav / helpDocs / helpErrors / helpSearchIndex | 本地静态导入 | `@/generated/help/` 下 8 个生成文件（`meta.json`、`nav.zh-CN.json`、`nav.en-US.json`、`docs.zh-CN.json`、`docs.en-US.json`、`errors.json`、`search.zh-CN.json`、`search.en-US.json`） | 帮助首页 / 文档阅读 / 帮助搜索 / 错误码查询（与 admin 4.1~4.4 相同） | 登录会话（`requiresAuth`；无 Permission） | 无请求 / — |
| searchHelp / filterErrorCodes / groupErrorCodes | 纯函数 | `frontend/src/utils/helpSearch.ts`（api §3.5） | 帮助搜索 / 错误码查询筛选 / 错误码分组 | 登录会话 | 无 / — |
| copyText | 浏览器剪贴板 | `navigator.clipboard.writeText`（失败 → 选中文本 + 手动复制提示） | 文档页代码块「复制」、错误码详情「复制错误码」 | 本机浏览器 | 无 / — |

**负空间声明**：

| 项 | 取值 |
|----|------|
| readonly 不可见的 admin 写 Action | **0 个**——帮助模块无写接口、无写操作、无编辑 / 收藏 / 评论 / 反馈 / 表单提交入口；不存在需要 readonly 隐藏的按钮或弹层 |
| 只读功能差异 | **无差异**——帮助首页 / 文档阅读 / 帮助搜索 / 错误码查询 / 错误码详情 NDrawer / 复制代码块 / 目录滚动 / 语言随面板切换全部对 readonly 可用（FL 只读用户章：与管理员视角同一功能、同一数据；「帮助无变更入口，无负空间差异」） |
| 越界兜底 | 帮助无后端写接口；若未来新增帮助写能力（当前 OUT）须另登记权限键并同步本表；既有 `versionGet` 越权由既有鉴权与 `AUTH_008` 负责（非本模块新增） |

**operList 声明**：不适用（无 API、无 operList 字段、无权限按钮）。**刷新纪律**：与 admin 第 2 节完全相同（静态数据随 `/help` 异步块一次加载；`versionGet` 仅首页一次 `silent`；`menuList` 由既有布局负责；搜索 / 筛选本地 `computed` + 200ms 防抖；无轮询 / 无 SSE / 无 WebSocket；防抖定时器与 `IntersectionObserver` 卸载清理）。

## 第 3 节 字典 Key 清单

同 admin 文档第 3 节：**2 个枚举**——`help_doc_category`（9 值，分类标题取 `nav.<lang>.json` 不硬编码）、`help_doc_lang`（zh-CN / en-US，随 `currentLang`）；`help_site_theme` 不适用（仅官网，见 `../guest/help/help.md`）。取值、非字典常量集合（`HELP_MENU_*` / `HELP_PANEL_ICON_COMPONENT` / `HELP_ERROR_FAMILY_ORDER` / `HELP_SEARCH_*` / 搜索分值表 / 页面本地常量 / 路由与 query 键 / 文档链接前缀 `/help/docs/`）、状态颜色不适用声明（Naive UI 既有标签语义，不写死颜色）、度量与格式化规则（日期 `YYYY-MM-DD` 原样、不展示 `order` / `schemaVersion` / `source`、空值「—」）均与 admin 完全一致（两角色同数据同呈现）。

## 第 4 节 列表页

### 4.1 帮助页外壳与帮助首页（`/help`，只读视图）

与 admin 4.1 **完全一致**：`/help` 位于 `MainLayout` `requiresAuth` children，`meta.title: '帮助'`，无 `permission` / `roles`；未登录 / 会话过期由既有守卫跳 `/login`；页面外壳（首页 Hero / 文档阅读与错误码查询顶部条 + 紧凑搜索 / 搜索页）、首页区块（Hero、大搜索框、信息行 `docCount` / `errorCount` / 最近更新 / 可选 `version`、9 张分类卡片 + 单展开文档行、错误码查询入口横幅）全部同等渲染；**无写入口**（帮助本就无写入口，无需隐藏任何内容）。

### 4.2 文档阅读（`/help/docs/:slug(.*)`，只读视图）

与 admin 4.2 **完全一致**：三栏（侧栏 240px / 正文 ≤820px / 页内目录 200px ≥1280px 显示，<1280px 折叠「本页目录（n）」，≤960px 侧栏进 `NDrawer`）；面包屑、标题 / 摘要 / 分类 / 更新日期、相关错误码 chips（精确码 → `?code=`；码族 → `?family=`；否则 `?keyword=`）、受控安全 HTML 正文、代码块「复制」（DOM 注入）、内链 `/help/docs/<slug>` 委托拦截走 SPA、外链新窗口、上一篇 / 下一篇、页内目录滚动与锚点、未找到态、目标语言缺失回退提示、渲染异常错误边界**全部对 readonly 可用**；无编辑 / 收藏 / 评论 / 反馈入口（与 admin 相同，无差异）。

### 4.3 帮助搜索（`/help/search?q=<keyword>`，只读视图）

与 admin 4.3 **完全一致**：`/help/search?q=`；`searchHelp(index, q)` 同算法 / 上限 / 排序；200ms 防抖 + `router.replace`；错误码组在前、文档组在后；高亮先转义再 `<mark>`；空查询 / 无结果引导（查看错误码大全 / 浏览文档分类 / 清空关键词）；50 条上限提示；**对 readonly 全部可用**，无隐藏项。

### 4.4 错误码查询（`/help/error-codes`，只读视图）

#### 4.4.1 列表与筛选（只读视图）

与 admin 4.4.1 **完全一致**：搜索关键词（分词 / 匹配边界按 `api-help.md` §3.5：中文子串 + 连续二元组、英文词边界、多词 AND、大小写不敏感）+ 码族 `NSelect` + 模块 `NSelect` + 清空筛选（`family` / `module` / `keyword` 与 query 同步；非法值忽略且不生效）；**筛选变化保留 `code`（Drawer 继续显示该错误码）；关闭 Drawer 只移除 `code`；点「清空筛选」只移除 `family` / `module` / `keyword`，不清除 `code`**；分组列表（`filterErrorCodes` + `groupErrorCodes`，`HELP_ERROR_FAMILY_ORDER`）；点击条目行或直达 `?code=` 打开 NDrawer 详情；无分页；**对 readonly 全部可用**，无隐藏项。

#### 4.4.2 错误码详情 NDrawer（只读视图）

与 admin 4.4.2 **完全一致**：`code` / 当前语言 `message` / `family` / `module` / `messageZh` + `messageEn` 同时展示 / 含义 / 触发原因 / 处理建议按 `currentLang` / `relatedInterfaces` 空显示「—」；「复制错误码」与「关闭」；未找到码空态；**对 readonly 全部可用**，无编辑 / 删除入口。

### 4.5 入口链路（只读视图）

与 admin 4.5 入口链路总表 **17 条完全一致**（侧栏菜单 `menuList`（既有，不直接调用）→ `/help`；`helpMeta` / `helpNav` / `versionGet(silent)`；搜索 `searchHelp`；分类卡片展开；文档阅读 `helpDocs` / `helpNav` / `helpErrors` / `copyText`；相关错误码；上下篇；目录滚动；搜索结果跳转；错误码查询 `helpErrors` + `filterErrorCodes` + `groupErrorCodes`；Drawer `?code=`；语言切换；错误态 / 空态）。**全表 0 写请求、0 POST、0 CSRF、0 新增 HTTP 接口**；无 readonly 专属入口或隐藏入口。

**只读功能覆盖映射**（与 admin 相同）：S-98-01 帮助入口与帮助首页 → 4.1（FR-13）；S-98-02 帮助文档阅读 → 4.2（FR-14）；S-98-03 帮助搜索 → 4.3（FR-15）；S-98-04 错误码查询 → 4.4（FR-16）。

## 第 5 节 表单页

**无**——帮助页无任何表单提交入口（同 admin）：只读查询控件 6 类（大搜索框 / 紧凑搜索框 / 错误码关键词 / 码族 `NSelect` / 模块 `NSelect` /「清空筛选」按钮）对 readonly 全部可用，绑定与行为同 admin 第 5 节；无保存 / 提交 / 取消按钮；无草稿态、无表单分组、无字段校验错误态；无写入口可隐藏（负空间 0 项）。

## 第 6 节 详情页

同 admin：无独立详情路由——文档阅读页（`/help/docs/:slug(.*)`，面包屑 / 标题 / 摘要 / 分类 / 更新日期 / 相关错误码 / 受控安全 HTML 正文 / 页内目录 / 上一篇 / 下一篇）与错误码详情 NDrawer（`?code=` 驱动，头部 / 固定文案（中英同时）/ 含义 / 触发原因 / 处理建议（按当前语言）/ 相关接口 / 复制错误码 / 关闭 / 未找到态）对 readonly 完全可看、可复制、可关闭；无编辑 / 收藏 / 评论 / 反馈；无只读差异项。

## 第 7 节 路由定义

| 路由 | name | meta | 说明 |
|------|------|------|------|
| `/help` | `help` | `{ title: '帮助' }`（MainLayout 父路由 `requiresAuth: true` 继承；**无 `permission`、无 `roles`**） | 帮助首页 |
| `/help/docs/:slug(.*)` | `help-doc` | `{ title: '帮助' }` | 文档阅读；`slug` 可含 `/` |
| `/help/search` | `help-search` | `{ title: '帮助' }` | 帮助搜索；query `q` |
| `/help/error-codes` | `help-error-codes` | `{ title: '帮助' }` | 错误码查询 + 详情 NDrawer；query `code` / `family` / `module` / `keyword` |

**守卫顺序**（与 admin 相同）：`MainLayout` 父路由 `requiresAuth` 会话探测 → 未登录 / 会话过期跳 `/login`（`AUTH_001` / `AUTH_002` 既有语义）→ **无 Permission 校验、无角色校验** → 渲染。readonly 登录后即可访问全部 4 条路由与全部只读交互；后端无帮助 HTTP 接口，不存在帮助侧写权限边界；既有 `versionGet` 沿用既有鉴权与全局拦截器（`AUTH_008` / `RATE_LIMITED` 仅既有语义，非新增）。

**侧边菜单**：与 admin 同项——`{Key:'help', Title:'帮助', Path:'/help', Icon:'help', Order:920, Permission:'', Visibility:[admin, readonly]}`（XM-1 待 panel-core 同步）；**readonly 可见**（无 Permission + Visibility 含 readonly，既有 `menuVisible` 规则）；自定义角色登录用户同样可见。`MENU_ICONS.help = HelpCircleOutline`（已核对导出存在）；en-US 字典 `'帮助': 'Help'`；菜单高亮按最长路径前缀（`menuHighlight.ts:24-33`），`/help/...` 均高亮 `/help`；4 条路由均指向同一懒加载组件 `@/views/help/index.vue`，不进入首屏主包。

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | 只读 Action ↔ `api-help.md` v1.0 / `help-frontend-contract.md` v1.0 / admin 第 2 节 | ✅ 既有 GET 2（`menuList` 不直接调用 / `versionGet` 可选 silent）+ 本地数据 5（8 个生成文件）+ 纯函数 3（`searchHelp` / `filterErrorCodes` / `groupErrorCodes`）+ `copyText`；**0 新增 HTTP 接口 / 0 POST / 0 CSRF / 0 写接口**；无未覆盖、无虚构接口 / 字段 |
| 2 | 负空间 | ✅ **0 项**——帮助无写操作、无写接口、无编辑 / 收藏 / 评论 / 反馈 / 表单；FL 只读用户章明确「帮助无变更入口，无负空间差异」；与 migration（6 个 POST 负空间）区别已声明；只读功能与 admin 完全一致 |
| 3 | 枚举 ↔ `04-business-enum.md` 定稿（S8） | ✅ `help_doc_category`（9 值）/ `help_doc_lang`（2 值）逐值同 admin 第 3 节与枚举池；`help_site_theme` 不适用（仅官网）；无内联重定义 |
| 4 | 字段零臆造 / 数据契约 | ✅ 引用字段与 admin 第 8 节第 4 项完全一致（`HelpMeta` / `HelpNav` / `HelpDoc` / `HelpErrorCodeEntry` / `HelpErrorCodeCatalog` / `HelpSearchResult` / `versionGet` 既有 `version`）；不展示 `source` / `order` / `schemaVersion`；无新增数据字段 |
| 5 | 观测能力与 admin 同等 | ✅ 帮助首页 / 分类卡片与展开 / 文档阅读（侧栏、正文、目录、相关错误码、上下篇）/ 帮助搜索 / 错误码查询（筛选、分组、Drawer 详情）/ 复制 / 目录滚动 / 语言随面板切换全部对 readonly 可用；无隐藏按钮 / 视图 |
| 6 | 只读无写入口 | ✅ 无编辑 / 收藏 / 评论 / 反馈 / 表单提交 / 上传下载按钮；无弹层提交；无确认框；无审计写入 |
| 7 | 错误处理 / 错误码 | ✅ 0 新增错误码；未登录 / 会话过期沿用 `AUTH_001` / `AUTH_002`（既有守卫跳登录）；`AUTH_008` / `RATE_LIMITED` 仅随既有接口全局拦截器处理（帮助页无新增分支）；`versionGet` `silent` 静默；数据加载异常 / slug 不存在 / 缺语言 / 直达 code 不存在 / 无结果 / 复制失败与 admin 相同（4.1~4.4、admin 4.1~4.4）；无写侧错误分支 |
| 8 | 路由 / 菜单 / 权限 | ✅ 4 条路由同 admin（无 permission / roles）；菜单 Visibility 含 readonly、无 Permission → 可见；登录会话即可；自定义角色登录用户同；XM-1 待 panel-core 同步；不新增权限键 / 审计码 |
| 9 | 查询参数 / 搜索 / 错误码 / 语言 / 响应式 / 无障碍 | ✅ 与 admin 第 8 节第 8~15 项完全一致（`q` / `code` / `family` / `module` / `keyword`；筛选变化保留 `code`（Drawer 继续显示该错误码）、关闭 Drawer 只移除 `code`、清空筛选不清 `code`；`searchHelp` 同一分词 / 匹配边界（中文子串 + 连续二元组、英文词边界、多词 AND）与上限；`filterErrorCodes` / `groupErrorCodes`；同一测试向量 `scripts/help/__tests__/search-vectors.json`；Drawer 中英固定文案；`currentLang` 切换保留状态；侧栏抽屉 / 目录折叠 / Drawer 窄屏；键盘与 `aria`；卸载清理） |
| 10 | 跨模块与 scope | ✅ 仅 XM-1（panel-core 菜单与路由挂载，待同步）；account-auth 会话 / 路由守卫既有复用（XM-2）；不新增权限键 / 审计码 / 错误码 / 表 / 迁移；官网页面（S-99~S-102）不在本文档（见 `../guest/help/help.md`；readonly 访问官网按访客身份）；无新增面板 API / Pinia store / 依赖 |
| 11 | 数据加载与降级 | ✅ 同 admin 第 8 节第 18 项：静态数据随 `/help` 异步块一次加载；无接口 / 无轮询 / 无 SSE / 无 WebSocket；数据异常 → 页面级 `NResult` +「重试」；不写 localStorage / Cookie；不记录搜索词 / 访问日志 |
| 12 | v1.1 增量（官网发布上线） | ✅ 面板内置帮助（S-98）无新增页面 / 路由（4 条不变）/ Action（既有 GET 2 + 本地 5 + 纯函数 3 + copyText 不变）/ 字段 / 可视交互；readonly 与 admin 仍完全同界面同数据、负空间 0 项；`api-help.md` v1.1 §3.7 与 `help-frontend-contract.md` v1.1 §4.9 部署契约仅涉及官网静态站与部署流水线（`../guest/help/help.md` v1.1 §4.7），不产生面板 HTTP 调用 / 权限键 / 审计码 / 错误码 / 字段；本文件与 v1.0 行为一致 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.0 | 2026-12-26 | initial | 首次生成（只读用户面板帮助视角；数据源 `api-help.md` v1.0 / `help-frontend-contract.md` v1.0 / admin PageSpec v1.0）：`/help`（hybrid：帮助首页 / 文档阅读 / 帮助搜索 / 错误码查询 + 错误码详情 NDrawer，与 admin **完全一致**）；**只读 Action = 既有 GET 2 + 本地数据 5（8 文件）+ 纯函数 3 + `copyText`；负空间 0 项**（帮助无写操作、无写入口，无只读差异）；4 条路由同 admin（无 permission / roles）；2 枚举引 admin 第 3 节；0 新增 HTTP / 0 POST / 0 CSRF；错误码 0 新增（`AUTH_001` / `AUTH_002` 既有守卫、`versionGet` silent）；7 项交互确认默认 + D4-R1~D4-R5 列于「待复核」；FX 质量清单与输出校验见第 10 节；**2026-12-26 用户复核：⚠️A1~A16 与全部默认项按默认口径确认** |
| v1.0（Gate 1 修复轮，不升版本） | 2026-12-26 | rule_changed（文档同步） | Gate 1 FAIL 修复：§4.4.1 / 4.4.2 同步 admin 的「筛选变化保留 `code`（Drawer 继续显示该错误码）；关闭 Drawer 只移除 `code`；点「清空筛选」只移除 family/module/keyword 不清 `code`」规则；§8 第 9 项 / 10.2 同步搜索分词 / 匹配边界、同一测试向量与契约一致性；待复核 D4-R5 / 跨模块契约说明改为「已对齐」；§10.3 改为「临时脚本未入库、不可复跑」并注明脚本范围 |
| v1.1 | 2027-01-02 | rule_changed（文档同步） | 官网发布上线增量（依据 api-help.md v1.1 §3.7、help-frontend-contract.md v1.1 §4.9、prd-help.md v1.1 FR-29~36、D1 三文档 v1.1 ⚠️A17~A22）：**面板内置帮助无新增页面 / 路由 / Action / 字段 / 可视交互**，readonly 与 admin 同口径、负空间 0 项不变；头部唯一数据源升级 api-help v1.1 / help-frontend-contract v1.1；§2 增 v1.1 增量说明；§8 +第 12 项增量一致性；§9 追加本行；§10.1/10.2/10.3 与待复核增量说明、跨模块 XM-8~XM-10（不影响面板帮助）同步；官网上线约定见 `../guest/help/help.md` v1.1 §4.7 |
| v1.1（Gate 1 修复轮，不升版本） | 2027-01-02 | rule_changed（文档同步） | Gate 1 修复轮：面板帮助无接口 / 字段 / 交互变化；同步官网契约上移（guest v1.1 §4.7 上线核验编号 V-01~V-12、paths 9 项含 .github/workflows/release.yml、§4.7 四安全头与缓存已定稿），§9 追加本行；§10.3 自检引用与计数同步 |

## 第 10 节 FX 质量清单与输出校验

### 10.1 FX 质量清单（分册 9 节结构逐节落实）

> FX-001~FX-141 逐条清单文件未随引擎 payload 发布（全仓既有先例）。本节按分册 9 节结构与编号范围逐节自查（只读视角适用项），并配合第 8 节全局一致性自查与 10.2 输出校验；全量 141 项留待 Gate 1 validation 执行。

| 章节 | 编号范围 | 项数 | 落实与结果 |
|------|---------|------|-----------|
| 第 1 节 模块元信息 | FX-001~005 | 5 | ✅ 5/5——模块编码 / 用户类型 readonly / 数据源版本（含 admin PageSpec）/ 业务与页面类型 / 组件体系齐备；错误处理与只读边界（与 admin 同界面同数据、无负空间）列明 |
| 第 2 节 Action 定义 | FX-006~016 | 11 | ✅ 11/11（只读适用项）——只读 Action 表（既有 GET 2 + 本地数据 5 + 纯函数 3 + copyText）；负空间 0 项声明（帮助无写操作）；0 POST / CSRF；S7 对账；刷新纪律同 admin；operList 不适用；入口链路同 admin 17 条 |
| 第 3 节 字典 Key 清单 | FX-017~020 | 4 | ✅ 4/4——2 枚举引 admin 第 3 节同值、`help_site_theme` 不适用声明、非字典常量同 admin、状态颜色与格式化同 admin |
| 第 4 节 列表页 | FX-021~051 | 31 | ✅ 只读适用项全过——4.1 外壳与首页、4.2 文档阅读、4.3 帮助搜索、4.4 错误码查询 + NDrawer、4.5 入口链路，全部同 admin 无差异；无写入口可隐藏（负空间 0）；空态 / 错误态 / 未找到态 / 响应式同 admin |
| 第 5 节 表单页 | FX-052~112 | 61 | ✅ N/A 有据——readonly 无任何表单提交入口（帮助无表单）；只读查询控件 6 类同 admin 第 5 节；无写入口（负空间 0 项） |
| 第 6 节 详情页 | FX-113~121 | 9 | ✅ 9/9——文档阅读页（4.2）、错误码详情 NDrawer（4.4.2）同 admin；无独立详情路由 / 无详情 API 声明；只读边界 |
| 第 7 节 路由定义 | FX-122~125 | 4 | ✅ 4/4——4 条路由表同 admin、meta `title: '帮助'`（无 permission / roles）、守卫顺序（`requiresAuth` only）、侧边菜单（Visibility 含 readonly、XM-1 待同步）、`HelpCircleOutline` 与 `'帮助': 'Help'`、懒加载 |
| 第 8 节 全局一致性 | FX-126~137 | 12 | ✅ 12/12 适用项全过（第 8 节）——S7、负空间 0、S8 2 枚举、字段零臆造、观测同等、只读无写入口、错误码 / 错误处理、路由 / 菜单 / 权限、查询 / 搜索 / 错误码 / 语言同 admin、跨模块与 scope、数据加载降级、v1.1 增量一致性（第 12 项） |
| 第 9 节 文档版本与变更记录 | FX-138~141 | 4 | ✅ 4/4——版本 v1.1、日期 2027-01-02、变更类型 initial、v1.0（Gate 1 修复轮，不升版本）`rule_changed` 行与 v1.1 `rule_changed（文档同步）` 行、变更说明与数据源；头部最后更新与第 9 节一致 |

### 10.2 输出校验（本稿机械自查）

| # | 检查 | 结果 |
|---|------|------|
| 1 | 只读 Action 与 admin / api-help 一致：既有 GET 2（`menuList` / `versionGet`）+ 本地数据 5（8 文件）+ 纯函数 3 + `copyText`；0 新增 HTTP；全部为读或本地能力（无 POST） | ✅ |
| 2 | 负空间 0 项与 FL 只读用户章 / api §3.3 权限矩阵一致（帮助无写接口、无写入口）；admin 与 readonly 文档视图 / 字段 / 行为完全一致 | ✅（详见 10.3 核验输出） |
| 3 | 枚举：`help_doc_category` 9 值 / `help_doc_lang` 2 值逐值等于枚举池；无内联重定义；`help_site_theme` 不适用 | ✅ |
| 4 | 字段 / 数据零臆造：与 admin 第 8 节第 4 项一致（同 TS 类型字段）；无 `source` / `order` / `schemaVersion` 展示；无自造接口 / 字段 | ✅ |
| 5 | 4 个只读用户菜单行（S-98-01、S-98-02、S-98-03、S-98-04）逐项映射到 4.1~4.4；FR-13、FR-14、FR-15、FR-16 逐条覆盖；与 admin 完全同口径 | ✅ |
| 6 | 章节齐全：头部属性表 + 第 1~10 节 + 待复核；第 9 节含 v1.0 initial 行、v1.0（Gate 1 修复轮，不升版本）行与 v1.1（2027-01-02 官网发布上线增量）行；头部最后更新 2027-01-02；无空模板 / 待办 / 占位标记 | ✅ |
| 7 | 路由 `/help` 4 条与菜单（无 Permission、Visibility `[admin, readonly]`、Order 920、`HelpCircleOutline`、`'帮助': 'Help'`）一致；无负空间条目 | ✅ |
| 8 | 用户可见文案为直白中文（ER-04），无 emoji / 感叹号堆叠；无真实服务器地址 / 凭据 / 私钥 / 真实路径（ER-05）；无外部字体 / 脚本 / CDN 引用 | ✅ |
| 9 | 表格列数一致、无未转义竖线；无 markdown 语法错误（标题层级、代码块闭合） | ✅（脚本校验，详见 10.3） |
| 10 | 契约一致性：`api-help.md` §3.6.2 版本清单生成行已收敛为确定契约（`assets[]` 固定 6 项，与 §4.4.1 / `release.yml` 第 59–61、91–96 行一致）；下载说明校验与 `node --test scripts/help/__tests__/` 测试契约已同步；与 admin / guest 文档一致 | ✅ |
| 11 | v1.1 增量（官网发布上线）：只读 Action 表（既有 GET 2 / 本地 5 / 纯函数 3 / copyText）不变；负空间 0 项不变；4 条路由不变；无新增字段 / 页面 / 交互；`api-help.md` v1.1 §3.7 部署契约不涉及面板帮助（仅官网，见 guest v1.1 §4.7）；与 admin v1.1 同口径 | ✅（脚本校验，详见 10.3） |

### 10.3 自检结论（临时脚本未入库、不可复跑）

本稿自检使用系统临时目录脚本 `E:/Temp/validate_d4_help.py`（**未入库、不可复跑**，不属于仓库产物；2027-01-02 新增，覆盖 v1.1 增量）；当次记录：`python -I -X utf8 E:/Temp/validate_d4_help.py` → `PASSED: 261`、`FAILED: 0`、`ALL PASS`（临时脚本未入库、不可复跑；v1.0 轮次自检为历史记录，本轮以本脚本重新核验）。脚本范围仅覆盖：头部属性表 / 唯一数据源 v1.1 / 第 9 节 v1.1 行 / 10.1~10.3 版本与日期、章节 1~10 + 待复核、只读 4 条路由 / 负空间 0 项 / §8 第 12 项增量声明（无新增页面 / 路由 / Action / 字段 / 交互）、§8 检查项计数 / 10.1 对齐、XM-8~XM-10 / 待复核增量说明（D4 默认与交互确认全部沿用 v1.0）、表格列一致与代码块闭合、占位 / 敏感模式（32 位十六进制、Bearer、`CLOUDFLARE_*` 赋值、JWT、邮箱）、错字与旧口径扫描；**不覆盖**：浏览器渲染、真实构建 / 单测 / `make help-check` 运行、线上核验 V-01~V-12（主会话门控后执行）、视觉检查（留待代码阶段与 Gate 1 validation / Gate 2 复核）。本表第 1~11 项为当次核对记录；复核判据与命令见 10.2。

## 待复核（无人值守默认项）

> 本节为 D4 在无人值守下按 `api-help.md` v1.0、`help-frontend-contract.md` v1.0、`prd-help.md` v1.0、FL v1.0（只读用户章）、admin PageSpec v1.0 与 go-vue3 栈规约取的全部默认；无 ADR 冲突项。本文件共列 **7 项交互确认默认 + 5 项 D4 自行裁定默认（D4-R1~D4-R5）**。**2026-12-26 用户复核：全部按默认口径确认（⚠️A1~A16、7 项交互确认默认与 D4-R1~D4-R5 均不改判）。** **2027-01-02 增量（官网发布上线）：面板内置帮助无新增交互确认项与 D4 默认项；7 项交互确认默认与 D4-R1~D4-R5 全部沿用 v1.0（用户已确认）；上游契约升级至 api-help v1.1 / help-frontend-contract v1.1 对面板帮助无行为变化；新增上线约定默认（D4-G17~D4-G20）见 `../guest/help/help.md` v1.1 待复核（面板侧不适用；上游设计默认 ⚠️A17~A22 同见 guest v1.1 待复核）。**

### 7 项交互确认默认（分册 Step 4；只读视角）

| # | 确认项 | 取值（默认） | 依据 |
|---|--------|-------------|------|
| 1 | 模块元信息 | 模块编码 help（面板路由前缀 `/help`）；用户类型 readonly；业务类型=内容 / 工具型只读；页面类型=hybrid；组件体系=Naive UI + 既有主题 | api 1.4 / D-10 / FL 只读用户章 / admin 第 1 节 |
| 2 | 查询条件 | 文档 `slug`（路径）；搜索 `q`（`/help/search?q=`）；错误码 `code` / `family` / `module` / `keyword`（`/help/error-codes` query）；全为本地只读查询，无 API 参数 | api §3.5；admin 第 1 节 |
| 3 | 表格列 / 列表结构 | 与 admin 完全相同（帮助首页分类卡片 + 展开文档行、文档侧栏 / 正文 / 上下篇、搜索结果列表、错误码分组列表 + NDrawer） | admin 第 1 / 4 节 |
| 4 | operList | **不适用**（无 API / 无 operList 字段 / 无权限按钮）；全部按钮为本地只读交互；**无写操作按钮，负空间 0 项** | api §3.3；第 2 节 |
| 5 | 表单分组 | 无表单提交；只读查询控件 6 类同 admin 第 5 节 | 第 5 节 |
| 6 | 详情 Card | 文档阅读页（4.2）；错误码详情 NDrawer（4.4.2）；同 admin | admin 第 6 节 |
| 7 | 页面类型覆盖 | hybrid（单路由前缀 4 视图 + NDrawer）；不采用 code 型；不设独立表单 / 详情路由；与 admin 同 | 分册 2.2 |

### D4 自行裁定的默认（只读视角；D4-R1~D4-R5）

| # | 默认项 | 取值 | 理由 |
|---|--------|------|------|
| D4-R1 | readonly 与 admin 完全同界面同数据（无负空间） | 帮助首页 / 文档阅读 / 帮助搜索 / 错误码查询 / 错误码详情 NDrawer / 复制 / 目录 / 筛选 / 语言随面板切换全部对 readonly 可用；不隐藏任何按钮或视图；负空间 0 项 | 帮助纯只读无写操作（ADR-018）；FL 只读用户章「与管理员视角同一功能、同一数据」「帮助无变更入口，无负空间差异」；api §3.3 |
| D4-R2 | 菜单可见性与权限 | 菜单项 `{Key:'help', Title:'帮助', Path:'/help', Icon:'help', Order:920, Permission:'', Visibility:[admin, readonly]}`；无 Permission → 登录会话即可，readonly 与自定义角色登录用户均可见；4 条路由无 `permission` / `roles` | api §3.3 / §4.6 XM-1；既有 `menuVisible` 规则；FL 只读用户章 4 菜单行 |
| D4-R3 | 错误处理可达面 | 0 新增业务错误码；未登录 / 会话过期 → 既有守卫跳 `/login`（`AUTH_001` / `AUTH_002` 既有语义）；`versionGet` `silent` 静默；`AUTH_008` / `RATE_LIMITED` 仅随既有接口由全局拦截器处理（帮助页无新增分支）；数据加载异常 / slug 不存在 / 缺语言 / 直达 code 不存在 / 无结果 / 复制失败 → 同 admin | admin 第 1 节 / 第 8 节第 7 项；api §3.4 / §3.5 |
| D4-R4 | 官网访问定位 | readonly 访问官网以访客身份，页面与交互同 `../guest/help/help.md`；本文档仅覆盖面板内置帮助（S-98），不重复计入官网 12 菜单行 | FL 附录A：管理员 / 只读用户以访客身份访问官网，不重复计入其章节 |
| D4-R5 | 设计默认承接 | **2026-12-26 用户复核：⚠️A1~A16 全部按默认口径确认（不改判）**；admin 文档 D4-1~D4-16 的默认口径全部沿用；不改 D2 / D3 字段与接口；`api-help.md` §3.6.2 版本清单生成行已收敛为确定契约（`assets[]` 固定 6 项，与 §4.4.1、`release.yml` 第 59–61、91–96 行一致）；面板帮助不消费 `versions.json` / `download-guide.json` | D1 附录C；admin 待复核 D4-1~D4-16；guest 第 8 节第 21 项 |

### 跨模块 / 契约说明

| 编号 | 提供方 / 事项 | 同步状态与对 PageSpec 的影响 |
|------|-------------|----------------------------|
| XM-1 | panel-core 菜单与路由挂载 | **跨模块待同步项**：`ModuleMenuRegistry` 新增 `help` 菜单项（无 Permission、Visibility 含 admin 与 readonly、Order 920、Icon help）；`GET /panel/menu/list` 下发该节点；panel-core 菜单清单文档与代码阶段落实（本稿不代改）；readonly 可见该菜单项，前端路由挂载见第 7 节 |
| XM-2 | account-auth 会话 / 路由守卫 | 既有复用：`/help` 位于 `requiresAuth` 布局下；不新增权限键 / 审计码 / 错误码；复用 `AUTH_001` / `AUTH_002`（既有守卫）与 `AUTH_008` / `RATE_LIMITED`（仅随既有接口）；不写审计 |
| XM-7 | 根构建与 CI | 前端构建前置 `node ../scripts/help/cli.mjs build --target frontend` 生成 `frontend/src/generated/help/`（不入库）；readonly 与 admin 消费同一生成数据；`make web` 形态不变 |
| 契约一致性 | `api-help.md` §3.6.2 / §4.4.1 / v1.1 §3.7；`help-frontend-contract.md` v1.1 §4.9 | **已对齐（Gate 1 修复轮 + v1.1）**：§3.6.2 `assets[]` 固定 6 项、下载说明与测试契约保持；**v1.1 部署与上线契约仅涉及官网静态站与部署流水线，不新增面板 HTTP 接口 / 字段 / 页面 / Action；面板帮助行为不变**；本稿按契约执行，无草稿推演或未定措辞 |
| XM-8 / XM-9 / XM-10 | Cloudflare Pages / GitHub Actions + GitHub Secrets / 仓库文档与配置资产（v1.1） | **不影响面板内置帮助**：官网发布上线、部署流水线、`site/README.md` / `README.md` 官网入口 / `docs/help` 中英同步 / `site/public/_headers` / `scripts/help` 官方站点主机白名单 / `.gitignore` `.wrangler/` 均为官网与仓库资产；面板帮助 Action 表、路由、字段与交互不变，readonly 可见性不变（官网见 guest v1.1 §4.7） |
| 官网页面 | S-99~S-102 | readonly 以访客身份访问，页面 / 交互与 `../guest/help/help.md` v1.1 完全一致（含上线约定 §4.7）；不在本文档重复 |
| admin 文档 | 管理员视角 PageSpec | `../admin/help/help.md` v1.0 + v1.1（本文档为只读视角对照文档；两角色同界面同数据无差异） |
