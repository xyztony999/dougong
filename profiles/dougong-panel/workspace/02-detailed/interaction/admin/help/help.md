# PageSpec · help（帮助与文档） · 管理员（admin）

| 属性 | 值 |
|------|-----|
| 版本 | v1.1 |
| 状态 | 草稿（v1.1 官网发布上线增量（D4 2027-01-02）：**面板内置帮助（S-98）无新增页面 / 路由 / Action / 字段 / 交互变化**；唯一数据源升级至 api-help v1.1（§3.7 部署契约）与 help-frontend-contract v1.1（§4.9）；上线约定仅涉及官网静态站与部署流水线（见 `../guest/help/help.md` v1.1 §4.7），面板侧不适用；D4 初始生成（v1.0）：**2026-12-26 用户复核：⚠️A1~A16、7 项交互确认默认与 D4 自行裁定默认全部按默认口径确认**；Gate 1 修复轮已清理 §4.4.1 草稿问句并按用户拍板写死筛选保留 `code` 规则，不升版本） |
| 最后更新 | 2027-01-02（v1.1 官网发布上线增量（依据 api-help.md v1.1 §3.7、help-frontend-contract.md v1.1 §4.9、prd-help.md v1.1 FR-29~36、D1 三文档 v1.1 ⚠️A17~A22）：**面板帮助无新增页面 / 路由 / Action / 字段 / 可视交互**；头部唯一数据源与 §2 / §8 第 19 项 / §9 v1.1 行 / §10.1~10.3 / 待复核增量说明与跨模块 XM-8~XM-10 同步；官网页面与上线约定见 `../guest/help/help.md` v1.1）；2026-12-26（**Gate 1 修复轮，不升版本**：§4.4.1 写死「筛选变化保留 `code`（Drawer 继续显示该错误码）；关闭 Drawer 只移除 `code`；点「清空筛选」只移除 family/module/keyword 不清 `code`」并删除草稿问句；§8 / 10.1 / 10.2 同步搜索分词 / 匹配边界与错误码保留规则；§10.3 改为「临时脚本未入库、不可复跑」并注明脚本范围；待复核 / 跨模块删除旧契约说明并改记已对齐；**2026-12-26 用户复核：⚠️A1~A16 与全部默认项按默认口径确认**；v1.0 首次生成：面板内置帮助 `/help` 视图组（hybrid：帮助首页 / 文档阅读 / 帮助搜索 / 错误码查询 + 错误码详情 NDrawer）；S-98-01~04 / FR-13~16 / 管理员章 4 个菜单行全覆盖；**0 新增 HTTP 接口**；既有复用 `GET /panel/menu/list`（帮助页不直接调用）与 `GET /panel/system/version`（可选 `versionGet({silent:true})`）；5 个本地数据 Action（8 个物理生成文件）+ 3 个纯函数 + `copyText` 与 `api-help.md` v1.0 §3.5/§3.6 逐一对齐；4 条路由；无表单 / 无写操作 / 无审计 / 无新权限键；官网页面见 `../guest/help/help.md`；FX 质量清单与输出校验） |
| 用户类型 | admin（管理员；与只读用户同一帮助界面与数据，无差异；管理员访问官网时以访客身份，见 `../guest/help/help.md`） |
| 唯一数据源 | `02-detailed/api/api-help.md` v1.0 + **v1.1**（§3.1 / §3.3 / §3.4 / §3.5 / §3.6 / §4.1 / §4.2 / §4.6；§3.7 部署契约为官网发布上线、不改面板帮助接口/字段）+ `02-detailed/api/help-frontend-contract.md` v1.0 + **v1.1**（§2 / §3 / §5 / §6 / §7；§4.9 部署与上线契约仅官网）；`prd-help.md` v1.0 + **v1.1** FR-13~16（面板帮助）/ FR-29~36（官网发布上线，面板不适用）；`function-list-help.md` v1.0 + **v1.1** 管理员章 4 个菜单行（不变）；`application-arch-help.md` v1.0 + **v1.1** S-98 / 附录B |
| 组件体系 | Vue 3 + Naive UI（`NInput` / `NButton` / `NCard` / `NTag` / `NAlert` / `NDrawer` / `NDrawerContent` / `NSelect` / `NSpin` / `NEmpty` / `NResult` / `NText` / `NIcon` / `NTooltip` / `NBreadcrumb` 等既有组件；不使用新增 UI 依赖）；图标沿用面板 `@vicons/ionicons5`（菜单图标 `HelpCircleOutline` 已核对存在，其余图标代码阶段按实际导出核对；无图标则以文字按钮呈现）；帮助页沿用面板 Naive UI 主题与暗色模式，**不引入官网 M3 令牌**。落点：`frontend/src/views/help/index.vue`（路由懒加载壳）+ `frontend/src/views/help/components/`、`frontend/src/views/help/data.ts`（`@/generated/help/*.json` 静态导入）、`frontend/src/types/help.ts`、`frontend/src/utils/helpSearch.ts`、`frontend/src/router/index.ts`（4 条路由）、`frontend/src/layouts/MainLayout.vue`（`MENU_ICONS.help`）、`frontend/src/i18n/locales/en-US/core.ts`（`'帮助': 'Help'` 及帮助页新增中文原文的英文词条） |
| 确认方式 | headless run：7 项交互确认依据 D3 契约（api-help v1.0 D-01~D-16 / §3.5 / §3.6）+ PRD FR-13~16 + FL 管理员章 + go-vue3 栈规约推导；无人值守，默认项全部列入文末「待复核」；**v1.1 增量（官网发布上线）：面板帮助无新增页面 / 路由 / Action / 字段 / 可视交互，7 项交互确认与 D4-1~D4-16 全部沿用 v1.0（已用户确认），无新增面板侧默认项** |

## 第 1 节 模块元信息

| 项 | 值 | 确认依据 |
|----|-----|---------|
| 模块编码 | help（面板路由前缀 `/help`；无后端域前缀、无 HTTP 接口） | api §3.1 / D-01 / D-10 |
| 业务类型 | **内容 / 工具型只读**——三类业务单据（主数据 `master_data` / 业务单据 `business_doc` / 申请单据 `application_doc`）均不适用：无聚合根、无状态机、无写操作、无持久化；等价落法为「纯前端内嵌只读帮助 + 本地检索」 | api 1.4 功能类型判定（工具类）；PRD 第六部分 0 状态机；分册 2.1 |
| 页面类型 | **hybrid**（单路由前缀 `/help` 下 4 个视图：帮助首页 `/help`、文档阅读 `/help/docs/:slug(.*)`、帮助搜索 `/help/search`、错误码查询 `/help/error-codes` + 错误码详情 NDrawer（`?code=`）；多个独立区块组合，命中分册 2.2 hybrid 判据；不采用 code 型：无拖拽 / 画布 / 实时试算） | 分册 2.2；api §3.5 / §4.1.4；PRD FR-13~16 |
| UI 框架 | Naive UI + 既有 `MainLayout`；沿用面板主题 / 暗色模式 / 字体（`frontend/src/theme.ts`）；无新增样式体系 | 栈版本表；frontend-01-architecture |
| 状态管理 | **不新增 Pinia store**（帮助数据静态只读；跨页无需共享）：页面局部状态——`q`（与路由 query 同步）、`activeCategory`（首页展开分类，默认空）、错误码筛选 `family` / `module` / `keyword`（与路由 query 同步）、展开集合 / 侧栏 NDrawer 开关、复制反馈、帮助首页 `versionInfo`（`versionGet({silent:true})` 一次性结果）；语言取既有 `currentLang`（`@/i18n`）；无 localStorage / Cookie 写入 | help-frontend-contract §3.2 / §3.3 |
| 错误处理 | **新增 HTTP 接口 0 个、运行时业务错误码 0 个**。未登录 / 会话过期 → 既有路由守卫导向 `/login`（`AUTH_001` / `AUTH_002` 既有语义）；`AUTH_008` / `RATE_LIMITED` 仅可能随既有 `versionGet` 等既有接口出现，由既有 `http.ts` 拦截器统一处理（帮助页不新增错误分支；`versionGet` 传 `silent: true` 静默降级）；生成数据模块加载异常（异常构建产物 / 静态资源加载失败）→ 页面级 `NResult` error「帮助内容加载失败」+ 说明「请重试；如果仍然失败，可能是帮助数据没有完整加载。」+「重试」；文档 slug 不存在 → 友好空态 + 返回帮助首页 / 搜索；目标语言文档缺失（构建已拦截）→ `NAlert` warning + 回退中文；搜索索引异常同页面级错误；错误码直达 `code` 不存在 → NDrawer 空态提示（不报错、列表仍可用）；搜索 / 筛选无结果 → 空态引导；筛选 query 非法（`family` / `module` 不在目录）→ 忽略并回退全部；复制失败 / 剪贴板不可用 → 选中文本 + 提示手动复制；不新增错误码、不写审计、无权限键 | api §3.4 / §3.5 / §3.6 错误处理表；help-frontend-contract §3.6 |
| 只读边界 | 帮助页无任何写操作 / 按钮 / 表单；不展示编辑、收藏、评论、反馈入口；不新增权限键；不写审计；登录会话即可（admin / readonly / 自定义角色登录用户同一界面同一数据） | PRD ADR-018 / api D-15 / §3.3 |

**7 项交互确认**（headless 推导，逐项落点）：① 模块元信息见本节；② 查询条件：文档 `slug`（路由路径）、搜索 `q`（`/help/search?q=`）、错误码 `code` / `family` / `module` / `keyword`（`/help/error-codes` query）——全部为本地数据 / 纯函数过滤，**无 API 查询参数**；③ 表格列：面板不使用分页数据表格——帮助首页分类卡片（9 类）+ 展开文档行、文档阅读侧栏 / 正文 / 上下篇、搜索结果列表、错误码分组列表 + 详情 NDrawer（逐字段见 4.1~4.4）；④ operList：**不适用**（无 API、无 operList 字段、无权限按钮；全部按钮为本地只读交互：复制、展开 / 收起、目录滚动、搜索、清空筛选、关闭 Drawer、跳转）；⑤ 表单分组：**无表单提交**（第 5 节；仅只读查询控件：搜索框、错误码关键词、码族 / 模块 `NSelect`）；⑥ 详情 Card：文档阅读页（4.2）+ 错误码详情 NDrawer（4.4.2）；无 `code` query 时不打开 Drawer；⑦ 页面类型覆盖：hybrid（单路由前缀 4 视图 + NDrawer）；不设独立表单路由；不采用 code 型。

## 第 2 节 Action 定义（与契约一一对应；本模块 0 个新增 HTTP Action）

> **S7 一致性**：`api-help.md` v1.0 明确**新增后端 HTTP 接口 0 个**（D-01 / §3.1）；面板内置帮助数据为构建期生成并随前端构建内嵌的静态 JSON（`/help` 路由懒加载），帮助页不调用任何 `/help/...` 服务接口（`api-help` §3.5 / `help-frontend-contract` §1 / §3.2）。本文件**新增 HTTP Action = 0 个**（读 0 / 写 0 / POST 0 / CSRF 0）；**既有复用 HTTP 接口 2 条**（`GET /panel/menu/list`、`GET /panel/system/version`，仅登记使用方式，契约不变）；其余 Action 为与 `api-help` §3.5 / §3.6 及 `help-frontend-contract` §3 一一对应的本地静态数据、纯函数与浏览器本地能力。官网访客视角见 `../guest/help/help.md` 第 2 节。

**Action 表 A：既有 HTTP Action（复用，契约不改动；读 2 / 写 0）**

| Action | 方法 | 路径 | 页面 | 权限 | CSRF |
|--------|------|------|------|------|------|
| menuList | GET | /panel/menu/list | 侧栏菜单「帮助」入口（既有 `MainLayout` / `panelStore` 加载；**帮助页不直接调用**）；服务端下发菜单节点 `{key:"help", title:"帮助", path:"/help", icon:"help", order:920, children:null}`（无 Permission） | 登录会话；菜单可见性：无 `Permission` + `Visibility` 含 admin / readonly → 内置 admin/readonly 与自定义角色登录用户均可见；既有错误码由布局既有错误态处理 | —（GET） |
| versionGet | GET | /panel/system/version | 帮助首页（`/help`）可选展示当前面板版本（`versionGet({ silent: true })`；`data.version`） | 登录会话（既有权限与错误码）；`silent: true` 静默失败，不阻塞帮助页 | —（GET） |

**Action 表 B：本地契约 Action（无 HTTP；`frontend/src/generated/help/` 5 个逻辑 Action / 8 个物理文件 + 3 个纯函数 + `copyText`）**

| Action | 类型 | 路径 / 数据源 | 页面 | 权限 | 网络 / CSRF |
|--------|------|--------------|------|------|------------|
| helpMeta | 本地静态导入 | `@/generated/help/meta.json`（`HelpMeta`：`schemaVersion` / `languages` / `docCount` / `errorCount` / `categories`） | 帮助首页（文档数 / 错误码数 / 分类顺序） | 登录会话（`requiresAuth`；无 Permission） | 无请求 / — |
| helpNav | 本地静态导入 | `@/generated/help/nav.zh-CN.json`、`nav.en-US.json`（`HelpNav`；按 `currentLang` 取其一） | 帮助首页分类卡片与文档行、文档阅读侧栏、上下篇标题回查 | 登录会话 | 无 / — |
| helpDocs | 本地静态导入 | `@/generated/help/docs.zh-CN.json`、`docs.en-US.json`（`HelpDocs`；按 `currentLang` 取其一） | 文档阅读（`docs[slug]`） | 登录会话 | 无 / — |
| helpErrors | 本地静态导入 | `@/generated/help/errors.json`（`HelpErrorCodeCatalog`） | 错误码查询（分组 / 筛选 / 详情）、文档「相关错误码」快捷查看、首页错误码计数 | 登录会话 | 无 / — |
| helpSearchIndex | 本地静态导入 | `@/generated/help/search.zh-CN.json`、`search.en-US.json`（`HelpSearchIndex`；按 `currentLang` 取其一） | 帮助搜索（`/help/search?q=`） | 登录会话 | 无 / — |
| searchHelp | 纯函数 | `frontend/src/utils/helpSearch.ts`：`searchHelp(index: HelpSearchIndex, query: string): HelpSearchResult[]`（与官网同一算法 / 分值 / 排序 / 上限，api-help §3.5） | 帮助搜索（FR-15） | 登录会话 | 无 / — |
| filterErrorCodes | 纯函数 | `frontend/src/utils/helpSearch.ts`：`filterErrorCodes(catalog: HelpErrorCodeCatalog, filter: { family?: string; module?: string; keyword?: string }): HelpErrorCodeEntry[]` | 错误码查询筛选（FR-16） | 登录会话 | 无 / — |
| groupErrorCodes | 纯函数 | `frontend/src/utils/helpSearch.ts`：`groupErrorCodes(catalog: HelpErrorCodeCatalog): Array<{ family: string; modules: Array<{ module: string; entries: HelpErrorCodeEntry[] }> }>` | 错误码查询分组（FR-16） | 登录会话 | 无 / — |
| copyText | 浏览器剪贴板 | `navigator.clipboard.writeText(text)`；失败 / 不可用 → 选中文本 + 提示「复制失败，已选中内容，请手动复制。」 | 文档页代码块「复制」、错误码详情「复制错误码」（4.2.2 / 4.4.2） | 本机浏览器 | 无 / — |

> **operList 声明**：本模块无 API 响应、无 operList 字段（全仓既有模块一致）；按钮可见 / 可用性只由「登录会话 + 本地只读状态」决定（不涉及角色 / 权限键差异）——帮助页全部入口对 admin / readonly / 自定义角色登录用户一致，见第 8 节第 6 项。
>
> **不新增**：`frontend/src/api/help.ts`（无 HTTP 调用）、Pinia store、权限键、审计动作码、运行时错误码、面板配置项、数据库表 / 迁移；`/help` 路由组件懒加载，不进入首屏主包。
>
> **v1.1 增量（2027-01-02 官网发布上线）**：`api-help.md` v1.1 §3.7 与 `help-frontend-contract.md` v1.1 §4.9 的部署/上线契约仅涉及官网静态站（Cloudflare Pages 项目 `dougong`、`deploy-site` 流水线、`site/public/_headers`、`site/README.md`、上线核验），**面板内置帮助无新增页面 / 路由 / Action / 字段 / 交互变化**；本文件 Action 表 A/B 不变，无新增 HTTP 调用；官网页面与上线约定见 `../guest/help/help.md` v1.1 §4.7。
>
> **非 Action 的 UI 本地交互**：首页分类卡片展开 / 收起、文档侧栏展开 / 抽屉开关、页内目录滚动与高亮、搜索框输入（防抖后写 URL）、错误码筛选 chips / `NSelect`、Drawer 开关、返回帮助首页；逐页「页面 Action 对齐表」见 4.1.4 / 4.2.3 / 4.3.2 / 4.4.3 / 4.5。

**刷新纪律**：

| Action / 数据 | 策略 |
|---------------|------|
| helpMeta / helpNav / helpDocs / helpErrors / helpSearchIndex | 随 `/help` 路由异步块一次静态加载；**无网络加载、无轮询、无重试请求**；语言切换由 `currentLang` 计算改用对应语言 JSON，不刷新页面、不重置当前 slug / `q` / `code` / 筛选 |
| versionGet | 帮助首页挂载时调用一次（`silent: true`）；不轮询；本次进入帮助首页期间复用同一结果（页面局部 `versionInfo`）；失败静默，不阻塞页面 |
| menuList | 由既有 `panelStore` / `MainLayout` 负责加载与刷新；帮助页不直接调用、不改变既有菜单刷新策略 |
| searchHelp / filterErrorCodes / groupErrorCodes | 纯前端 `computed`；搜索框与关键词输入 200ms 防抖；URL query 变化触发重算；无请求、无分页、无服务端校验 |
| 错误码 Drawer（`?code=`） | 打开 / 切换由 `code` query 驱动；数据本地 `errors.entries` 查找，无请求；关闭只移除 `code` query，不重拉数据 |
| 页面隐藏 / 卸载 | 无定时器（防抖定时器在 `onUnmounted` 清理）、无 SSE、无 WebSocket、无轮询；无 `IntersectionObserver` 泄漏（卸载断开） |

## 第 3 节 字典 Key 清单

| Key | 取值（= `01-solution/04-business-enum.md` 定稿） | 用途 |
|-----|-----------------------------------------------|------|
| help_doc_category | quick_start / module_manual / reference / error_codes / faq / troubleshooting / security / changelog / migration | 文档分类：首页分类卡片 / 文档行、文档阅读侧栏与面包屑、搜索索引 `category`；分类标题取 `nav.<lang>.json` 的 `categories[].title`（构建期常量；zh：快速开始 / 功能手册 / CLI 与配置参考 / 错误码大全 / 常见问题 / 排障指南 / 安全与权限 / 更新日志 / 迁移指南），页面**不硬编码分类标题** |
| help_doc_lang | zh-CN / en-US | 面板当前语言 `currentLang`（`@/i18n`）：决定取 `nav` / `docs` / `search` 的 zh-CN 或 en-US 文件；`errors.json` 按字段 `*Zh` / `*En` 取值；不改变 URL 路径 |
| help_site_theme | system / light / dark | **不适用**（仅官网主题，见 `../guest/help/help.md` 第 3 节）；面板帮助沿用面板既有 Naive UI 主题 / 暗色模式，不新增主题存储 |

**非字典取值集合（编译期常量 / 契约常量，不入枚举池）**：

| 常量 / 集合 | 取值 | 用途 |
|------------|------|------|
| `HELP_MENU_KEY` / `TITLE` / `PATH` / `ICON` / `ORDER` | `help` / `帮助` / `/help` / `help` / `920` | 菜单项与路由契约（api §3.4 / §4.6；XM-1） |
| `HELP_PANEL_ICON_COMPONENT` | `HelpCircleOutline`（`@vicons/ionicons5` 真实导出，已核对存在） | `MainLayout.vue` `MENU_ICONS.help` |
| `HELP_ERROR_FAMILY_ORDER` | `AUTH`,`APP`,`CB`,`CERT`,`DBM`,`DBT`,`DK`,`ENV`,`FILE`,`FW`,`K8S`,`MON`,`PANEL`,`QD`,`SITE`,`SVC`,`TERM`,`MIG`,`COMMON` | 错误码分组顺序与码族 `NSelect` 顺序（`errors.families` 已排序） |
| `HELP_SEARCH_MAX_QUERY_LENGTH` / `HELP_SEARCH_RESULT_LIMIT` | `128` / `50` | 搜索框 `maxlength=128`；结果上限 50（超限提示见 4.3.2） |
| 搜索分值表 | 错误码精确 1000 / 错误码前缀 800 / 文档标题精确 600 / 文档标题包含 400 / 错误码 `message` 200 / 文档 `summary` 150 / 文档 `headings` 120 / 错误码 `interfaces` 100 / 错误码 `meaning` 80 / 错误码 `trigger` 60 / 错误码 `suggestion` 50 / 文档 `text` 20 | 只在 `searchHelp` 内实现，页面不改权重 |
| 页面本地常量 | 搜索防抖 200ms；文档正文最大宽 820px；侧栏 240px；页内目录 200px（≥1280px 显示）；错误码 Drawer 宽 560px（窄屏 100%）；复制反馈 1.5s | D4 默认（见待复核 D4-3 / D4-4 / D4-6 / D4-9） |
| 路由与 query 键 | 路由：`/help`、`/help/docs/:slug(.*)`、`/help/search`、`/help/error-codes`；query：`q`、`code`、`family`、`module`、`keyword` | D4 默认（见 D4-1 / D4-3 / D4-4） |
| 面板文档链接前缀 | `/help/docs/`（构建 `--target frontend` 时把文档内相对链接改写为该前缀，如 `/help/docs/modules/account-auth`） | D4-2（已定）；api §4.1.4（D4 已定前缀：面板 `/help/docs/`、官网 `/docs/`、`/en/docs/`） |

**状态颜色方案**：**不适用**（帮助无状态字段 / 无状态机）。分类 / 码族标签使用 Naive UI 既有标签组件语义（`NTag` 默认 `default` / `info` 类型，跟随当前 Naive UI 主题，不写死颜色值）；文档正文样式（标题 / 表格 / 代码块 / 引用块）使用 Naive UI 主题变量（`var(--n-*)` 或面板既有 CSS 变量），不新增主题色；危险 / 错误提示用 `NAlert` `type="error"`，降级提示用 `warning` / `info`。**度量与格式化**：日期（`updated`）`YYYY-MM-DD` 原样展示（不转换时区）；计数为整数原样；`order` / `schemaVersion` / `source` 不展示；空值 / 空数组显示「—」；`relatedInterfaces` 等宽字体；不虚构任何指标或时间。

## 第 4 节 列表页（面板内置帮助视图）

### 4.1 帮助页外壳与帮助首页（`/help`，FR-13 / S-98-01）

**路由与守卫**：`/help` 位于 `MainLayout`（父路由 `meta.requiresAuth: true`）children；`meta.title: '帮助'`；**不设 `permission` / `roles`**；未登录 / 会话过期由既有路由守卫导向 `/login`（`AUTH_001` / `AUTH_002` 既有语义）；登录后的 admin / readonly / 自定义角色均可访问，读取同一生成数据。

#### 4.1.1 页面外壳（`frontend/src/views/help/index.vue` 按 `route.name` 渲染 4 个子视图；共用 `HelpShell` 布局）

| 区域 | 首页（`/help`） | 文档阅读 / 错误码查询 | 帮助搜索（`/help/search`） |
|------|----------------|---------------------|--------------------------|
| 顶部操作条 | 不显示紧凑搜索（首页 Hero 自带大搜索框） | 显示面包屑（`帮助` → 当前视图 / 分类 / 文档标题）+ 紧凑搜索框（占位「搜索帮助文档和错误码」，`maxlength=128`；提交非空 → `/help/search?q=<kw>`；空 → 聚焦 + 提示「输入关键词后再搜索。」） | 不显示紧凑搜索（页面自带大搜索框） |
| 页面标题 | 顶栏 `headerTitle` 经 `meta.title` → `t('帮助')` 显示（英文界面 `Help`）；页内 Hero 标题「帮助」 | 顶栏仍显示「帮助」；页内面包屑 / 标题见 4.2 / 4.4 | 顶栏「帮助」；页内标题「搜索」 |
| 容器 | 最大宽约 1120px 居中（跟随面板既有页面内容区留白）；无左侧全局菜单变动（既有 MainLayout 侧栏） | 文档页三栏 / 错误码页侧栏 + 列表（见 4.2 / 4.4） | 单栏居中，最大宽约 820px |
| 页脚 / 额外导航 | 无（沿用面板 `MainLayout`） | 无 | 无 |

> 说明：面板全局顶栏标题（`headerTitle`）已通过 `route.meta.title` 取「帮助」并 `t()` 翻译（`MainLayout.vue:185-200` 相关逻辑）；侧栏菜单高亮按最长路径前缀匹配（`frontend/src/layouts/menuHighlight.ts:24-33`：`/help/docs/...`、`/help/search`、`/help/error-codes` 均命中 `/help`）。

#### 4.1.2 帮助首页主体（`/help`）

| 区块 | 内容与文案（中文原文经 `t()`；en-US 字典需有对应英文） | 数据源 | 交互 / 异常 |
|------|--------------------------------------------------|--------|------------|
| Hero 标题 | 「帮助」 | UI 文案（`t('帮助')`） | — |
| Hero 说明 | 「这里收着斗拱面板的功能说明、常见问题、排障步骤和全部错误码。内容随面板版本一起发布，离线也能查。」 | UI 文案（`t('帮助说明…')`，实际以中文原文为 key） | 静态 |
| 大搜索框 | `NInput`（size large，圆角沿用 Naive UI，前置搜索语义；占位「搜索帮助文档和错误码，例如 MIG_007」；`maxlength=128`；`aria-label`「搜索帮助文档和错误码」）+ 搜索按钮「搜索」 | 本地输入 → `q` | Enter 或点击「搜索」：`trim()` 非空 → `router.push({ name: 'help-search', query: { q } })`；空 / 全空白 → 不跳转，聚焦输入框并显示提示「输入关键词后再搜索。」（`aria-live="polite"`）；不记录输入 |
| 信息行 | 「共 {meta.docCount} 篇文档 · {meta.errorCount} 个错误码 · 最近更新 {latestUpdated}」；若 `versionGet` 成功且 `version` 非空追加「· 当前面板版本 {version}」 | `meta.json` → `docCount` / `errorCount`；`nav.<lang>.categories[].docs[].updated` 最大值 → `latestUpdated`（派生计算，不新造字段）；`versionGet({silent:true})` → `version` | `versionGet` 失败 / 超时 / 无 `version`：不显示版本项（不显示「加载失败」，不阻塞页面）；`nav` 为空时显示「—」；不显示 `source` / `schemaVersion` |
| 分类入口卡片（9 张） | 按 `nav.categories[].order` 渲染 9 张 `NCard` 可点卡片（`<button type="button">` 语义或 `NCard` + `tabindex=0` + Enter/Space；hover / focus 可见）：分类标题 `categories[].title`（不硬编码）+ 计数「{docs.length} 篇文档」；卡片网格自适应（≥1100px 三列，其余两列 / 单列随面板内容区宽度，用 CSS grid `auto-fill, minmax(240px, 1fr)` 保持可读） | `helpNav` → `categories[]` | 点击卡片：设 `activeCategory = category`（再次点击同卡收起；单展开手风琴，默认全折叠）；不在卡片点击时直接跳文档；0 篇文档的分类（构建校验拦截）卡片禁用并显示「暂无文档」 |
| 分类文档展开区（`activeCategory` 非空时） | 卡片网格下方展开该分类文档列表：每行 `docs[].title`（主色链接 / 按钮）+ `docs[].summary` + 「更新于 {docs[].updated}」；点击标题或「阅读」→ `router.push({ name: 'help-doc', params: { slug: docs[].slug } })`；行样式 `NCard` 或无边框列表 + 分隔线；`aria-expanded` 标注卡片展开状态 | `helpNav` → `categories[].docs[]` | 键盘可达：卡片 Enter/Space 展开，文档标题为 `<RouterLink>` 或按钮；展开区无文档时显示「这个分类暂时没有文档。」（构建期应拦截） |
| 错误码查询入口横幅 | 一张横向提示卡 / `NAlert` info：「遇到报错时，可以在错误码查询里按错误码、码族或关键词查全部 {meta.errorCount} 个错误码，看含义、触发原因和处理建议。」+ 按钮「打开错误码查询」→ `router.push({ name: 'help-error-codes' })` | `meta.errorCount`；UI 文案 | 与分类卡片区分（错误码目录不是文档分类）；纯只读跳转 |
| 数据加载异常 | 页面级 `NResult` error：「帮助内容加载失败」+ 说明「请重试；如果仍然失败，可能是帮助数据没有完整加载。」+「重试」（`location.reload()` 或重新进入路由触发异步块加载） | — | 不白屏、不虚构内容；无接口可重试，重试=重新加载帮助异步资源 |

#### 4.1.3 首页错误 / 空态

`nav.categories` 为空（构建校验拦截，运行时兜底）→ 分类区显示 `NEmpty`「帮助内容暂时不可用。」+ 说明「请重新加载面板后再试。」；`versionGet` 失败静默（见上）；不显示编辑 / 收藏 / 评论 / 反馈入口；不写审计、不写 localStorage。

#### 4.1.4 首页页面 Action 对齐表

| # | 触发 / 区块 | Action | 数据源 / 接口 | 说明 |
|---|------------|--------|--------------|------|
| 1 | 侧栏「帮助」菜单点击（既有 `MainLayout`） | menuList | `GET /panel/menu/list`（既有；帮助页不直接调用） | 菜单项 `help` → `router.push('/help')`；图标 `HelpCircleOutline` |
| 2 | 打开 `/help` | helpMeta、helpNav；versionGet（silent） | `meta.json`、`nav.<lang>.json`；`GET /panel/system/version`（既有） | 静态数据 + 可选版本；无其他请求 |
| 3 | 大搜索框提交 | —（本地路由）；结果页执行 searchHelp | `router.push({ name:'help-search', query:{ q } })` | 空提交不跳转并提示 |
| 4 | 点击分类卡片 | —（本地状态 `activeCategory`） | `nav.categories[]` | 单展开手风琴，默认折叠 |
| 5 | 点击分类下文档标题 / 「阅读」 | helpDocs（目标页加载时）；helpNav | `nav.categories[].docs[].slug` | 跳 `/help/docs/<slug>` |
| 6 | 点击「打开错误码查询」 | helpErrors（目标页加载） | 路由 `/help/error-codes` | 本地跳转 |
| 7 | 语言切换（既有 `MainLayout` 顶栏语言按钮） | —（数据按 `currentLang` 取） | `nav` / `docs` / `search` 语言文件 | 不重载页面、保持当前页 / slug / query |
| 8 | 未登录 / 会话过期 | —（既有路由守卫） | 既有 `authStore` + router guard（`AUTH_001` / `AUTH_002` 既有语义） | 跳 `/login` |

### 4.2 文档阅读（`/help/docs/:slug(.*)`，FR-14 / S-98-02）

**路由与参数**：path `/help/docs/:slug(.*)`（`name: 'help-doc'`）；`slug` 可含 `/`（如 `modules/account-auth`）；无 query 参数；页面读取 `route.params.slug`（字符串）。`docs.<lang>.docs[slug]` 不存在 → 下方表格「未找到态」；目标语言缺文档但中文存在（构建已拦截）→ 下方表格「目标语言缺失」提示。

#### 4.2.1 页面结构（三栏；`docs.<lang>` 按 `currentLang` 取数）

| 区域 | 内容与字段 | 行为 / 响应式 |
|------|-----------|--------------|
| 顶部操作条（`HelpShell`） | 面包屑：`帮助`（链接 → `/help`） / 分类标题（`nav` 中 `doc.category` 对应 `title`） / `doc.title`；右侧紧凑搜索框（见 4.1 外壳） | 面包屑当前项纯文本；无页面写操作 |
| 左侧文档目录（`HelpDocSidebar`，宽 240px，sticky，顶距随面板顶栏；自身滚动） | 按 `nav.categories[].order` 渲染 9 个分类分组：每个分类标题为可折叠按钮（`aria-expanded`）；**当前文档所在分类默认展开**并列出 `docs[]`（`title`），当前文档项 `primaryContainer` 等价高亮（Naive UI 主题主色浅底 + 主色文字）；其余分类默认折叠，点击标题展开 / 收起 | 点击文档 → `router.push({ name:'help-doc', params:{ slug } })`；切换文档后当前分类自动展开；≤960px 左侧目录隐藏，改为顶部按钮「文档目录」（`aria-label`「打开文档目录」）→ `NDrawer`（left，宽 300px；`NDrawerContent` 内同结构目录；关闭后焦点回按钮；路由变化自动关闭） |
| 主内容（最大宽 820px） | 见下「文档内容区」 | — |
| 右侧页内目录（`HelpDocToc`，宽 200px，仅 ≥1280px 显示，sticky） | 标题「本页目录」；`doc.headings[]` 逐项（`level` 2/3/4 缩进 0 / 12px / 24px，`text`）；当前阅读标题主色文字 / 左边框指示 | 点击 → 滚动到 `document.getElementById(heading.id)`（`id` 为构建期 `h-<n>`；考虑 sticky 偏移，使用 CSS `scroll-margin-top`）；更新地址栏 hash（`history.replaceState`，不触发路由）；`IntersectionObserver` 高亮当前标题（卸载断开）；`prefers-reduced-motion: reduce` 时即时滚动；<1280px 时右侧目录不显示，改为正文上方折叠按钮「本页目录（{n}）」（点击展开 / 收起同列表） |

#### 4.2.2 文档内容区（从上到下）

| 区块 | 内容与字段 | 说明 / 异常 |
|------|-----------|------------|
| 文章头 | H1 `doc.title`；导语 `doc.summary`；元信息：`NTag` 分类（`nav` 分类标题）+「更新于 {doc.updated}」 | 只展示契约字段；不展示 `source` / `order` / `schemaVersion` |
| 相关错误码（`doc.relatedErrorCodes.length > 0` 时） | 标签「相关错误码」+ `NTag` / 文本按钮 chips（原值展示，如 `MIG_007`、`MIG_`） | 点击规则（D4-7）：值在 `errors.entries[].code` 中精确存在（大小写不敏感）→ `router.push({ name:'help-error-codes', query:{ code: 该 code } })`；否则去尾 `_` 后若在 `errors.families` → `query:{ family: F }`；否则 `query:{ keyword: 原值 }`。`helpErrors` 仅用于解析，不改数据 |
| 正文（`HelpDocBody`） | `<div class="help-doc-body" v-html="doc.html">`（仅构建期安全 HTML；不接受用户输入、不在运行时解析 Markdown） | 样式（使用 Naive UI 主题变量）：h2/h3/h4 字号阶梯；p；`ul` / `ol`；`pre` 代码块（等宽、横向滚动不折行、浅色 / 暗色主题底色、圆角 8px、顶部工具栏：若 `code` 有 `language-xxx` 类则显示语言标签 +「复制」按钮）；行内 `code` 底色强调；`table` 外包横向滚动容器（圆角 + 边框，表头底色，单元格内边距）；`blockquote` 引用提示块（左侧 3px 主色边 + 底色 + 圆角 8px；D3 受控 Markdown 子集未定义额外 callout 语法，本稿不新增）；`a` 主色链接；`hr` 分隔线。`v-html` 只渲染 `doc.html` 字符串 |
| 代码块复制 | 渲染完成后由 `helpDocEnhance.ts` 对 `.help-doc-body pre` 注入工具栏 /「复制」按钮（DOM 后处理，**不改写 `doc.html` 字符串**） | 点击「复制」→ `copyText(pre.textContent)`；成功按钮 1.5s 显示「已复制」；失败 / 不可用 → 选中该代码块文本（Selection API）并提示「复制失败，已选中内容，请手动复制。」（`useMessage()` 或内联提示均可，需 `aria-live` 友好）；不写存储 |
| 文档内链接 | 构建 `--target frontend` 已将相对文档链接改写为 `/help/docs/<slug>`（D4-2；C-7）；外链构建期带 `rel="noopener noreferrer"`，本稿统一由构建期加 `target="_blank"`（外链新窗口；与 api-help §3.4 一致） | 容器事件委托：点击 `.help-doc-body a`——若为站内 `/help/docs/...` 链接，`preventDefault()` 后 `router.push(href)`（SPA 不整页刷新；支持 Ctrl / Cmd / 中键原生打开——`href` 已是绝对应用路径）；`#` 开头 hash 原生滚动；外链按 `target="_blank"` 原生打开；不执行文档内脚本 |
| 上一篇 / 下一篇 | 底部两张导航卡：`doc.prev` 非 `null` → 「上一篇」+ 标题（`docs.docs[prev].title`，取不到回退 `nav` 标题 / slug 原值）＋ `router.push` 到 `/help/docs/<prev>`；`doc.next` 同理「下一篇」；`null` 时该侧不渲染（布局占位） | 切换后主内容区 / 窗口滚动到顶部；保留当前语言 |
| 未找到态（slug 不存在） | `NResult` / `NEmpty`：「没有找到这篇帮助文档」+ 说明「链接可能已经失效，或者这篇文档调整了位置。可以回到帮助首页重新查找。」+ 按钮「返回帮助首页」→ `/help`、「去搜索」→ `/help/search`（聚焦搜索框） | 不显示空白 / 500；保留 URL 不自动重定向；不请求接口 |
| 目标语言缺失（构建已拦截，运行时兜底） | 顶部 `NAlert` warning：「这篇文档暂时没有当前语言版本。」+ 说明「下面显示的是中文内容。」；主体改用 `docs.zh-CN.docs[slug]` 渲染；若中文也不存在 → 未找到态 | 保留导航；不白屏；语言切换回来恢复正常 |
| 渲染异常 | 错误边界（`onErrorCaptured` / try-catch 渲染准备）→ `NResult` error「文档内容显示失败」+ 说明「请重试或返回帮助首页。」+ 按钮「重试」「返回帮助首页」 | 不白屏；不虚构内容 |

**只读**：无编辑 / 收藏 / 评论 / 反馈按钮；不展示 `source`；不写审计。

#### 4.2.3 文档页页面 Action 对齐表

| # | 触发 / 区块 | Action | 数据源 / 接口 | 说明 |
|---|------------|--------|--------------|------|
| 1 | 进入 `/help/docs/<slug>` | helpDocs、helpNav、helpErrors（仅解析 `relatedErrorCodes` 时按需使用同一已加载数据） | `docs.<lang>.json`、`nav.<lang>.json`、`errors.json` | 静态导入；不存在 → 未找到态 |
| 2 | 侧栏点击文档 / 上一篇 / 下一篇 | —（本地路由） | `nav.categories[].docs[].slug`、`doc.prev` / `doc.next` | `router.push`；无需重新请求 |
| 3 | 页内目录点击 / 标题锚点 | —（本地滚动） | `doc.headings[]`（`id` / `level` / `text`） | 滚动 + `history.replaceState` |
| 4 | 代码块「复制」 | copyText | `.help-doc-body pre` 纯文本 | DOM 注入按钮；失败选中 + 提示 |
| 5 | 文档内站内链接 | —（本地路由） | 构建改写后的 `/help/docs/<slug>` | 委托点击 `preventDefault` + `router.push` |
| 6 | 文档内外链 | —（浏览器新窗口） | 构建期白名单外链 | `target="_blank" rel="noopener noreferrer"`；非帮助页请求 |
| 7 | 相关错误码 chips 点击 | —（本地路由；目标页用 helpErrors） | `errors.entries[].code` / `errors.families` | 按 4.2 规则生成 `code` / `family` / `keyword` query |
| 8 | 紧凑搜索框提交 / 面包屑「帮助」 | —（本地路由） | 路由 `/help/search` / `/help` | 见 4.1 外壳 |
| 9 | 语言切换（既有顶栏） | —（数据按 `currentLang` 取） | `docs` / `nav` / `errors` 语言字段 | 保持 slug；缺失回退中文 + 提示 |

### 4.3 帮助搜索（`/help/search?q=<keyword>`，FR-15 / S-98-03）

**路由与数据**：path `/help/search`（`name: 'help-search'`）；query `q`（可选，字符串；空白视为空）。数据：`helpSearchIndex`（按 `currentLang` 取 `search.<lang>.json`）+ 纯函数 `searchHelp(index, query)`（§3.5）；另用 `helpNav` 将结果 `category` 映射为分类标题（取不到显示原值）、`helpDocs` 不强制（结果已含 `title` / `excerpt`）。

#### 4.3.1 页面结构、结果与空态

| 区块 | 内容与文案 | 行为 / 约束 |
|------|-----------|------------|
| 页头 | 面包屑 `帮助` / `搜索`；H1「搜索」；大搜索框（`NInput` size large，预填 `q`，自动聚焦（进入页面时若 `q` 为空）；占位「搜索帮助文档和错误码，例如 MIG_007」；`maxlength=128`；`aria-label`「搜索帮助文档和错误码」）+「搜索」按钮 | 输入变化：200ms 防抖后若在搜索页，`router.replace({ name:'help-search', query: q.trim() ? { q: q.trim() } : {} })`；Enter / 点击「搜索」立即更新（`router.replace`）；同步外部 `route.query.q` 变化到输入框（浏览器后退 / 前进）；空查询不执行 `searchHelp` |
| 结果摘要（`q` 非空且结果非空） | 「找到 {n} 条和「{q}」相关的内容。」；`results.length === 50` 时追加 `NAlert` info / 文本提示「最多显示 50 条结果。没有找到目标时，可以换一个更具体的关键词。」 | 文案为中文原文 `t()`；数量来自 `results.length` |
| 结果分组 | 先「错误码（{errors.length}）」组（`results` 中 `type === 'error'`，保持 `searchHelp` 原顺序），后「文档（{docs.length}）」组（`type === 'doc'`，保持原顺序）；某组为空则不显示该组标题 | 结果按契约分值 / 排序 / 上限输出，页面不重排、不加分 |
| 错误码结果行 | `NCard` / 列表行（可点，`<button>` 或 `RouterLink`）：`code`（等宽、主色）+ `title`（`code + ' ' + message`，`message` 当前语言）+ `family` / `module` 标签 + `excerpt`（高亮命中片段） | 点击 → `router.push({ name:'help-error-codes', query:{ code: result.code } })`；直达 Drawer 展开（4.4.2） |
| 文档结果行 | `NCard` / 列表行：`title`（主色）+ 分类 `NTag`（`nav` 映射）+ `excerpt`（高亮命中片段） | 点击 → `router.push({ name:'help-doc', params:{ slug: result.slug } })` |
| 高亮 | 仅对 `title` / `excerpt` 纯文本：先 `escapeHtml`，再对匹配片段（不区分大小写）包裹 `<mark>`（`primaryContainer` 等价高亮样式 / Naive UI 主题主色浅底）；**不得**对 `doc.html` 做替换高亮；特殊字符按纯文本处理 | 高亮函数纯文本输入；`v-html` 仅用于已转义 + `<mark>` 的文本（或拆段渲染，避免执行任何用户内容） |
| 空查询（`q` 为空） | 引导卡：标题「输入错误码或关键词开始搜索」+ 说明「可以输入错误码（如 AUTH_001），也可以输入功能名称或问题描述，例如「备份」。」+ 按钮「查看错误码大全」→ `/help/error-codes`、「浏览文档分类」→ `/help` | 不计算、不展示结果；不记录输入 |
| 无结果（`q` 非空，`results.length === 0`） | 空态：标题「没有找到和「{q}」相关的内容。」+ 说明「换个关键词试试，或者直接查看错误码大全、浏览文档分类。」+ 按钮「查看错误码大全」→ `/help/error-codes`、「浏览文档分类」→ `/help`、「清空关键词」（清空输入并 `router.replace` 去掉 `q`，留在搜索页显示空查询引导） | 不报错；不写存储 |
| 数据异常 | `search` 索引加载异常 → 页面级 `NResult` error「帮助内容加载失败」+「重试」 | 不白屏 |

#### 4.3.2 搜索页页面 Action 对齐表

| # | 触发 / 区块 | Action | 数据源 / 接口 | 说明 |
|---|------------|--------|--------------|------|
| 1 | 打开 `/help/search`（含或不含 `q`） | helpNav、helpSearchIndex | `nav.<lang>.json`、`search.<lang>.json` | 静态导入；空 `q` 不计算 |
| 2 | 输入 / Enter / 点击「搜索」/ 清空 | searchHelp；`router.replace` 同步 `q` | `search.<lang>.json`（`HelpSearchIndex`）；`utils/helpSearch.ts` | 200ms 防抖；Enter 立即；无请求 |
| 3 | 点击错误码结果 | —（本地路由；目标页用 helpErrors） | `HelpSearchResult.code`（`type:'error'`） | → `/help/error-codes?code=<code>` |
| 4 | 点击文档结果 | —（本地路由；目标页用 helpDocs） | `HelpSearchResult.slug`（`type:'doc'`） | → `/help/docs/<slug>` |
| 5 | 空查询 / 无结果引导按钮 | —（本地路由） | 固定路由 `/help/error-codes` / `/help` | 清空关键词留在本页空查询态 |
| 6 | 语言切换（既有顶栏） | —（数据按 `currentLang` 取） | `search` / `nav` 语言文件 | 保持 `q`；不重置输入 |

### 4.4 错误码查询（`/help/error-codes`，FR-16 / S-98-04）

#### 4.4.1 列表与筛选

**路由与 query**：path `/help/error-codes`（`name: 'help-error-codes'`）；query：`code`（错误码直达，精确查找，大小写不敏感）、`family`（码族）、`module`（所属模块）、`keyword`（关键词，≤128）；未知 query 忽略。进入时读取 query 初始化；筛选变化经 `router.replace` 同步并**保留 `code` 不变**（Drawer 继续显示该错误码）；关闭 Drawer 只移除 `code`；点「清空筛选」只移除 `family` / `module` / `keyword`，不清除 `code`；`family` / `module` 非法值忽略、不生效且不写入筛选 query。

**页头**：H1「错误码查询」+ 说明「按错误码、码族或关键词查面板的全部错误码。这里显示的固定文案与面板实际返回的一致。」；数据来自 `helpErrors`（`errors.json`）；用 `filterErrorCodes` + `groupErrorCodes` 计算。

**筛选区**（只读查询控件；`NInput` / `NSelect` / `NButton`）：

| 控件 | 形式与文案 | 绑定 / 选项 | 行为 |
|------|-----------|------------|------|
| 关键词搜索 | `NInput`（clearable；占位「输入错误码或关键词，例如 AUTH_001」；`aria-label`「搜索错误码」；`maxlength=128`） | `keyword` | 输入 200ms 防抖后设置 `keyword` 并 `router.replace`；清空即无关键词；过滤由 `filterErrorCodes` 完成（错误码精确 / 前缀优先，其次文案 / 含义 / 触发 / 建议 / 接口） |
| 码族筛选 | `NSelect`（`aria-label`「按码族筛选」；options：`{ label: '全部码族', value: '' }` + `errors.families` 每项 `{ label: family, value: family }`；clearable） | `family` | 选中后设置 `family` 并 `router.replace`；空值等于不筛选 |
| 模块筛选 | `NSelect`（`aria-label`「按所属模块筛选」；options：`{ label: '全部模块', value: '' }` + 从 `errors.entries[].module` 去重按目录首次出现顺序生成） | `module` | 选中后设置 `module` 并 `router.replace`；空值等于不筛选 |
| 清空筛选 | `NButton` text「清空筛选」；仅当 `family` / `module` / `keyword` 任一非空时显示 | — | 清空三项并 `router.replace` 去掉 `family` / `module` / `keyword`（保留 `code`） |

**数据校验与容错**：`family` query 不在 `errors.families` → 忽略（不筛选，不报错）；`module` query 不在条目的 `module` 集合 → 忽略；`keyword` 超长按 128 截断；`errors.entries` 加载异常 → 页面级 `NResult` error「错误码目录加载失败」+「重试」。

**结果摘要行**：无筛选时「共 {errors.total} 个错误码，覆盖 {errors.families.length} 个码族」；有筛选时「当前显示 {filtered.length} 个错误码（共 {errors.total} 个）」；`filtered.length === 0` 不渲染分组。

**分组列表**：`filtered = filterErrorCodes(errors, { family: family || undefined, module: module || undefined, keyword: keyword || undefined })`；`groups = groupErrorCodes({ ...errors, entries: filtered })`（同一纯函数，传入过滤后的目录副本；分组顺序 = `HELP_ERROR_FAMILY_ORDER`，组内 `module` 字典序，条目 `order` 升序）。渲染：

- 码族分组标题（H2 / 小节头）：`family` 原文 + 该族条目数（如 `AUTH · 3`）。
- 模块子分组标题（H3）：`module` 原文 + 条目数（如 `account-auth · 3`）。
- 条目行（`ErrorCodeRow`，可点 / 可聚焦）：`code`（等宽、主色）+ 当前语言固定文案 `message`（zh 取 `messageZh`，en 取 `messageEn`）+ `NTag` 显示 `family` / `module`（或由分组标题承担，行内保留 `code` + `message` + 「详情」即可）+ 右侧「详情」文本 / 箭头语义；整行作为 `<button type="button">`（或角色行 + 键盘处理），hover / focus 有可见反馈；无删除 / 编辑 / 复制按钮（复制在 Drawer 内）。**无分页**（全量本地渲染，符合契约 §3.5「无服务端分页」）；条目较多时首屏一次性渲染，浏览器原生滚动，不实现虚拟滚动（数据体量约 345 条，页面性能由实现阶段验证）。
- 点击条目：`router.push({ name:'help-error-codes', query: { ...当前有效筛选, code: entry.code } })`（保留 `family` / `module` / `keyword`）；Drawer 打开。
- 空态：`filtered.length === 0` → `NEmpty`「没有找到符合条件的错误码。」+ 说明「可以清空筛选，或换一个关键词试试。」+ 按钮「清空筛选」。

#### 4.4.2 错误码详情 NDrawer（`?code=<CODE>`）

| 项 | 内容 |
|----|------|
| 打开条件 | `route.query.code` 非空；在 `errors.entries` 中按 `code` 大小写不敏感精确查找；命中显示条目（展示规范 `entry.code`），未命中显示未找到态（不关 Drawer、不报错） |
| 形态 | Naive UI `NDrawer`（placement right；宽 560px；窄屏 100%；`NDrawerContent` 可滚动）；`@update:show(false)` / 关闭按钮 / `Esc` / 遮罩点击 → 移除 `code` query（`router.replace`，保留当前筛选）；不写任何数据 |
| 头部 | `entry.code`（Title 22/28 等宽）+ 当前语言固定文案 `message`；`NTag`：`family`、`module`、`所属模块` 标签；关闭按钮（`aria-label`「关闭错误码详情」） |
| 固定文案区块 | 标签「固定文案」；两行：`中文：{messageZh}`、`English：{messageEn}`（**始终同时展示**，符合 FR-16「中英固定文案」）；小字「固定文案取自错误码注册表，与面板返回一致。」 |
| 释义区块 | 「含义」：当前语言 `meaningZh`（zh）/ `meaningEn`（en）；「触发原因」：`triggerZh` / `triggerEn`；「处理建议」：`suggestionZh` / `suggestionEn`；均按 `currentLang` 取字段 |
| 相关接口区块 | 标签「相关接口」；`relatedInterfaces[]` 逐项等宽字体展示；为空数组显示「—」；不自动加链接、不拼造接口地址 |
| 操作区 | `NButton`「复制错误码」→ `copyText(entry.code)`：成功按钮短暂（1.5s）显示「已复制」；失败选中文本并提示「复制失败，已选中内容，请手动复制。」；`NButton`「关闭」→ 移除 `code` query；无其他操作 / 无编辑 / 无删除 |
| 未找到态（`?code=XXX` 无对应条目） | `NResult` / `NEmpty`：「没有找到错误码「{XXX}」」+ 说明「请检查错误码是否完整，或者关闭后在列表里按关键词查找。」+「关闭」按钮（移除 `code`）；列表仍可用；不报错、不写日志 |
| 字段边界 | 只展示 `code` / `family` / `module` / `messageZh` / `messageEn` / `meaningZh` 或 `meaningEn` / `triggerZh` 或 `triggerEn` / `suggestionZh` 或 `suggestionEn` / `relatedInterfaces`；**不展示** `order` / `schemaVersion`；不展示任何凭据 / 环境信息；不虚构字段 |

#### 4.4.3 错误码查询页面 Action 对齐表

| # | 触发 / 区块 | Action | 数据源 / 接口 | 说明 |
|---|------------|--------|--------------|------|
| 1 | 打开 `/help/error-codes`（可带 `code` / `family` / `module` / `keyword`） | helpErrors | `errors.json`（`HelpErrorCodeCatalog`） | 静态导入；非法 query 忽略 |
| 2 | 关键词输入 / 清空 | filterErrorCodes（+ groupErrorCodes） | `utils/helpSearch.ts`；`errors.json` | 200ms 防抖 + `router.replace` |
| 3 | 码族 / 模块 `NSelect` 变化、清空筛选 | filterErrorCodes（+ groupErrorCodes） | 同上 | `router.replace` 同步 query；保留 `code` |
| 4 | 点击错误码条目行 | —（本地路由；Drawer 由 `code` 驱动） | `errors.entries[].code` | `router.push` 带 `code` 与当前筛选 |
| 5 | 详情 Drawer 打开（含直达 `?code=`） | helpErrors（本地查找） | `errors.entries[]` | 大小写不敏感精确匹配；未命中 → 未找到态 |
| 6 | Drawer「复制错误码」/「关闭」/ 遮罩 / Esc | copyText；`router.replace` 移除 `code` | 剪贴板；本地路由 | 保留筛选 |
| 7 | 语言切换（既有顶栏） | —（数据按 `currentLang` 取） | `errors.json` 的 `*Zh` / `*En` 字段 | 保持 `code` 与筛选；Drawer 不关 |
| 8 | 紧凑搜索框提交（外壳） | —（本地路由） | 路由 `/help/search` | 见 4.1 外壳 |

### 4.5 入口链路总表（面板帮助；触发 → 视图 / 弹层 → Action → 数据源 / 接口）

| # | 触发 | 视图 / 弹层 | Action | 数据源 / 接口 |
|---|------|------------|--------|--------------|
| 1 | 侧栏「帮助」菜单（既有 `MainLayout`） | 跳转 `/help` | menuList（既有，帮助页不直接调用） | `GET /panel/menu/list`（既有，菜单节点 `help`，无 Permission） |
| 2 | 打开 `/help` | 帮助首页（无弹层） | helpMeta、helpNav；versionGet（silent） | `meta.json`、`nav.<lang>.json`；`GET /panel/system/version`（既有） |
| 3 | 首页大搜索框提交 | 跳转 `/help/search?q=` | searchHelp（结果页） | `search.<lang>.json`；`utils/helpSearch.ts` |
| 4 | 首页点击分类卡片 | 页内展开文档列表（无路由） | —（本地状态） | `nav.categories[]` |
| 5 | 首页展开区点击文档 / 直接访问 `/help/docs/<slug>` | 文档阅读 | helpDocs、helpNav、helpErrors（按需） | `docs.<lang>.json`、`nav.<lang>.json`、`errors.json` |
| 6 | 文档页代码块「复制」 | 文档阅读（无弹层） | copyText | `.help-doc-body pre` 纯文本 |
| 7 | 文档页相关错误码 chips | 跳转 `/help/error-codes?code=/family=/keyword=` | helpErrors（目标页） | `errors.json` |
| 8 | 文档页上一篇 / 下一篇 / 侧栏文档 | 文档阅读（切换 slug） | —（本地路由） | `doc.prev` / `doc.next` / `nav` |
| 9 | 文档页页内目录 / 标题锚点 | 文档阅读（本地滚动） | —（本地状态） | `doc.headings[]` |
| 10 | 搜索框输入 / Enter / 清空 / 引导按钮 | 帮助搜索（`/help/search`） | searchHelp | `search.<lang>.json`；`utils/helpSearch.ts` |
| 11 | 搜索结果点击错误码 / 文档 | 跳转错误码查询（Drawer）/ 文档阅读 | helpErrors / helpDocs（目标页） | `errors.json` / `docs.<lang>.json` |
| 12 | 首页「打开错误码查询」/ 直接访问 `/help/error-codes` | 错误码查询 | helpErrors、filterErrorCodes、groupErrorCodes | `errors.json`；`utils/helpSearch.ts` |
| 13 | 错误码筛选变化 / 清空筛选 | 错误码查询（无弹层） | filterErrorCodes、groupErrorCodes | 同上；`router.replace` 同步 query |
| 14 | 点击错误码条目 / 直达 `?code=<CODE>` | NDrawer 错误码详情 | helpErrors（本地查找） | `errors.entries[]` |
| 15 | Drawer「复制错误码」/「关闭」 | NDrawer | copyText；`router.replace` 移除 `code` | 剪贴板；本地路由 |
| 16 | 语言切换（既有 `MainLayout` 顶栏按钮） | 当前视图刷新数据 | —（`currentLang` 变化） | `nav` / `docs` / `search` 切对应语言 JSON；`errors` 切字段；保持 slug / query / Drawer |
| 17 | 数据模块加载异常 / slug 不存在 / 直达 code 不存在 | 页面级 / 页内错误态或空态 | —（无接口重试） | 本地数据判定；不写日志 / 不请求 |

> 全表 **0 写请求、0 POST、0 CSRF、0 新增 HTTP 接口**；仅既有 `GET /panel/menu/list`（布局加载，帮助页不直接调用）与 `GET /panel/system/version`（首页可选、silent）；无审批 / 无弹层提交 / 无表单；帮助内容与状态不写审计。

## 第 5 节 表单页

**无表单页 / 无提交**——帮助页没有任何写操作、表单提交或草稿状态；仅以下只读查询控件（不调用接口、无校验错误态、无「保存 / 提交 / 取消」按钮）：

| 控件 | 位置 | 绑定 | 行为与约束 |
|------|------|------|-----------|
| 大搜索框 | 首页 Hero / 搜索页 | `q`（搜索页与 route.query `q` 同步） | `maxlength=128`；首页：Enter / 搜索按钮 `trim()` 非空 → 跳 `/help/search?q=`，空 → 聚焦 + 提示；搜索页：200ms 防抖 `router.replace`，Enter 立即，空 → 空查询引导；不写存储、不记录关键词 |
| 紧凑搜索框 | 文档页 / 错误码查询顶部条 | 本地输入 | 仅提交跳转 `/help/search?q=`；空提交聚焦 + 提示；不回显当前页筛选 |
| 错误码关键词 | 错误码查询 | `keyword`（route.query 同步） | 200ms 防抖 `router.replace`；`maxlength=128`；清空 = 无关键词 |
| 码族 `NSelect` | 错误码查询 | `family` | options：全部码族 + `errors.families`；clearable；变化 `router.replace` |
| 模块 `NSelect` | 错误码查询 | `module` | options：全部模块 + 条目 `module` 去重（目录首次出现顺序）；clearable；变化 `router.replace` |
| 「清空筛选」按钮 | 错误码查询 | — | 重置 `family` / `module` / `keyword`，`router.replace` 去掉对应 query（保留 `code`） |

> 无表单字段分组、无条件显隐、无表单类型（Dialog / 独立页）划分——均不适用；无新增 / 编辑 / 删除 / 导入导出入口。

## 第 6 节 详情页

**无独立详情路由**——帮助页的详情内容由以下两处承载（均为只读，无详情 API、无编辑 / 收藏 / 评论 / 反馈）：

- **文档阅读页（`/help/docs/:slug(.*)`）**：区块为面包屑 → 文章头（标题 / 摘要 / 分类 / 更新日期）→ 相关错误码 chips → 受控安全 HTML 正文（标题锚点、代码块复制、表格横向滚动、引用提示块、站内 / 外链处理）→ 上一篇 / 下一篇；数据源 `HelpDoc`（字段：`slug` / `title` / `summary` / `category` / `updated` / `relatedErrorCodes` / `html` / `headings` / `prev` / `next`；`modules` / `source` / `order` / `lang` 不展示）。详见 4.2。
- **错误码详情 NDrawer（`/help/error-codes?code=<CODE>`）**：头部（`code` / 当前语言 `message` / `family` / `module`）；固定文案（`messageZh` + `messageEn` 同时展示）；含义 / 触发原因 / 处理建议（按 `currentLang` 取 `*Zh` / `*En`）；相关接口（`relatedInterfaces[]`）；操作「复制错误码」「关闭」；未找到码显示空态提示。详见 4.4.2。

**只读视角**：`readonly` 与 admin 完全一致（无负空间差异；帮助无变更入口）——见 `../readonly/help/help.md`。官网页面见 `../guest/help/help.md`。

## 第 7 节 路由定义

| 路由 | name | meta | 页面 / 说明 |
|------|------|------|------------|
| `/help` | `help` | `{ title: '帮助' }`（MainLayout 父路由 `requiresAuth: true` 继承；**无 `permission`、无 `roles`**） | 帮助首页（4.1） |
| `/help/docs/:slug(.*)` | `help-doc` | `{ title: '帮助' }` | 文档阅读（4.2）；`slug` 可含 `/`（如 `modules/account-auth`） |
| `/help/search` | `help-search` | `{ title: '帮助' }` | 帮助搜索（4.3）；query `q`（可选，≤128） |
| `/help/error-codes` | `help-error-codes` | `{ title: '帮助' }` | 错误码查询 + 详情 NDrawer（4.4）；query `code` / `family` / `module` / `keyword` |

- **声明位置**：`frontend/src/router/index.ts` 的 `/`（`MainLayout`，`meta.requiresAuth: true`）`children` 中新增上述 4 条路由，均指向同一懒加载组件 `() => import('@/views/help/index.vue')`；`/help` 记录与 `api-help.md` §3.5 约定原样一致，其余 3 条为 `/help` 下子路径（D4-1）。4 条路由共用同一异步 chunk（Vite 按同一动态 import 去重），帮助数据不进入首屏主包。
- **守卫顺序**：进入 `MainLayout` 父路由 → 既有会话探测 / `requiresAuth` 守卫（未登录 → `/login`，`AUTH_001` / `AUTH_002` 既有语义）→ **无 Permission 校验、无角色校验** → 渲染视图。后端无帮助 HTTP 接口，不存在帮助侧越权边界；既有 `versionGet` 由既有鉴权 / 拦截器处理。
- **query 规范**：`/help/search`：`q`（字符串；trim；空白视为未提供；超长截断 128）；`/help/error-codes`：`code`（错误码精确，大小写不敏感；未命中显示 Drawer 空态）、`family`（须 ∈ `errors.families`，否则忽略）、`module`（须存在于条目 `module`，否则忽略）、`keyword`（≤128）；未知 query 参数忽略；非法值不报错、不破坏页面。
- **侧边菜单（本模块贡献，XM-1 待同步）**：`{Key:'help', Title:'帮助', Path:'/help', Icon:'help', Order:920, Permission:'', Visibility:[admin, readonly]}`（api §4.6 / D-10；`Permission` 为空）；`Order 920` 位于 panel-settings 900 / panel-about 910 之后；服务端 `GET /panel/menu/list` 对登录用户返回节点 `{key:"help", title:"帮助", path:"/help", icon:"help", order:920}`（无 `children`）；无 Permission + Visibility `[admin, readonly]` → 内置 admin/readonly 与自定义角色登录用户均可见（既有 `menuVisible` 规则）；**panel-core 菜单清单文档与代码阶段待同步（XM-1，本稿不代改）**。
- **图标与 i18n**：`frontend/src/layouts/MainLayout.vue` 的 `MENU_ICONS` 新增 `help: HelpCircleOutline`（`@vicons/ionicons5` 既有导出，已核对存在；未命中兜底 `AppsOutline` 保留）；`toMenuOptions` 按 `t(it.title)` 翻译 → en-US 字典新增 `'帮助': 'Help'`；`router` 的 `meta.title: '帮助'` 同样经 `t()`；帮助页新增的全部中文原文（`t('...')`）须在 `frontend/src/i18n/locales/en-US/` 对应分组补齐英文词条（缺词条由前端单测 / 评审拦截）。
- **菜单高亮**：既有 `resolveMenuValue` / `matchMenuPath` 按最长路径前缀匹配（`frontend/src/layouts/menuHighlight.ts:24-33`），`/help/docs/...`、`/help/search`、`/help/error-codes` 均高亮 `/help`；无需改布局高亮逻辑。
- **语言路由**：面板不设语言路径前缀；语言由既有 `currentLang`（zh-CN / en-US）决定，切换语言保持当前路由与 query / Drawer 状态，不整页刷新（见 D4-8）。

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | Action ↔ `api-help.md` v1.0 / `help-frontend-contract.md` v1.0 一一对应（S7） | ✅ **新增 HTTP 接口 0 ↔ 新增 HTTP Action 0**；既有复用 2 条（`menuList` `GET /panel/menu/list` 由布局加载、帮助页不直接调用；`versionGet` `GET /panel/system/version` 首页可选 `silent:true`）；本地 5 个逻辑 Action ↔ 8 个前端生成文件（`meta.json`、`nav.zh-CN.json`、`nav.en-US.json`、`docs.zh-CN.json`、`docs.en-US.json`、`errors.json`、`search.zh-CN.json`、`search.en-US.json`）；3 个纯函数逐字一致；`copyText` 对应 §3.6 / §3.5 复制失败降级；无未覆盖契约、无虚构接口 / 字段 |
| 2 | 枚举 ↔ `04-business-enum.md` 定稿（S8） | ✅ `help_doc_category`（9 值）/ `help_doc_lang`（2 值）逐值一致；`help_site_theme` 不适用于面板（仅官网）；`panel_role` 页面无角色差异逻辑，不参与筛选；无内联重定义；非字典常量已在第 3 节声明 |
| 3 | POST / CSRF / 写接口 | ✅ 0 个 POST、0 个写操作、0 CSRF；仅既有 GET `versionGet`（+ 布局既有 `menuList`，帮助页不直接调用）；不新增 `/help/...` HTTP 接口、不新增 `frontend/src/api/help.ts` |
| 4 | 字段零臆造（逐字段对照 §3.5 TS 类型） | ✅ `HelpMeta`（`docCount` / `errorCount` / `categories`；`latestUpdated` 为 `nav` 中 `updated` 最大值的派生展示，不新造数据字段；`errors.families.length` 用于计数）；`HelpNav`（`categories[].{category,title,order,docs[].{slug,title,summary,order,updated}}`）；`HelpDoc`（`slug` / `title` / `summary` / `category` / `updated` / `relatedErrorCodes` / `html` / `headings[].{id,level,text}` / `prev` / `next`；`modules` / `source` / `order` / `lang` 不展示）；`HelpErrorCodeEntry`（`code` / `family` / `module` / `messageZh` / `messageEn` / `meaningZh` / `meaningEn` / `triggerZh` / `triggerEn` / `suggestionZh` / `suggestionEn` / `relatedInterfaces` / `order` 仅排序）；`HelpErrorCodeCatalog`（`total` / `families` / `entries`）；`HelpSearchResult`（`type` / `score` 不展示 / `code` / `family` / `module` / `title` / `excerpt` 或 `slug` / `category`）；`versionGet` 既有响应 `data.version`；无新增数据字段（UI 文案 key 为中文原文 `t()`，非数据字段） |
| 5 | 错误处理与错误码 | ✅ 本模块 0 新增错误码、0 运行时业务错误码；未登录 / 会话过期沿用 `AUTH_001` / `AUTH_002`（既有守卫跳登录）；`AUTH_008` / `RATE_LIMITED` 仅随既有接口由全局拦截器处理，帮助页无新增错误分支；数据加载异常 / slug 不存在 / 目标语言缺失 / 直达 code 不存在 / 搜索无结果 / 复制失败 / `versionGet` 静默失败均按 `help-frontend-contract` §3.6 与 `api-help` §3.5 错误处理表落地；不写审计、不写日志搜索词 |
| 6 | 角色与只读边界（FL 管理员章 4 菜单行 / FR-13~16） | ✅ S-98-01 帮助首页 → 4.1；S-98-02 文档阅读 → 4.2；S-98-03 帮助搜索 → 4.3；S-98-04 错误码查询 → 4.4；FR-13~16 全覆盖；登录会话即可（无 Permission / 无 roles）；admin / readonly / 自定义角色同一数据同一界面；**无负空间**（帮助无写入口，见 readonly 文档）；帮助页不展示官网的 M3 / 主题 / 语言切换入口（官网见 guest 文档） |
| 7 | 路由与菜单（FR-13 / XM-1） | ✅ 4 条路由均在 `/` children 下、同一懒加载组件 `@/views/help/index.vue`；`/help` 记录与契约一致；无 `permission` / `roles`；菜单节点 `{key:"help", title:"帮助", path:"/help", icon:"help", order:920}`、Order 920、无 Permission；`MENU_ICONS.help = HelpCircleOutline`（已核对导出）；`'帮助': 'Help'` en-US 词条；菜单高亮前缀匹配已核对 `menuHighlight.ts:24-33`；`/help` 路由懒加载不进首屏主包；XM-1 待 panel-core 同步，本稿不代改提供方文档 |
| 8 | 查询参数与 URL 状态 | ✅ 仅本地 query：`q`（搜索）、`code` / `family` / `module` / `keyword`（错误码）；搜索 / 关键词 200ms 防抖 + `router.replace`；**筛选变化保留 `code`（Drawer 继续显示该错误码）；关闭 Drawer 只移除 `code`；点「清空筛选」只移除 `family` / `module` / `keyword`，不清除 `code`**；非法 `family` / `module` 忽略且不生效；空 `q` 显示引导；URL 可分享 / 可后退 / 刷新保留；无服务端查询参数伪造 |
| 9 | 搜索算法契约（FR-15） | ✅ `searchHelp` 同一纯函数契约：归一化（trim、压缩空白、小写、错误码大写）、分词与匹配边界按 api-help §3.5（按空白切词项、多词 AND；中文词项子串 + 相邻二元组；英文 / 数字词项词边界、不做英文子串；错误码全等 / 前缀）、`HELP_SEARCH_MAX_QUERY_LENGTH=128`、分值表 12 项（1000 / 800 / 600 / 400 / 200 / 150 / 120 / 100 / 80 / 60 / 50 / 20）、最高分不累加、排序（分值 → error 先于 doc → title / code 字典序）、上限 50；分组错误码在前、文档在后（组内原序）；高亮先转义再 `<mark>`；无存储、无 `console.log`；与官网同算法（C-2 同一测试向量 `scripts/help/__tests__/search-vectors.json`） |
| 10 | 错误码查询契约（FR-16） | ✅ `filterErrorCodes` / `groupErrorCodes` 签名与规则逐字对齐；`family` / `module` / `keyword` 与官网同一规则（关键词按 api-help §3.5 分词 / 匹配边界、多词 AND；`family` / `module` 精确匹配；非法值忽略）；分组顺序 `HELP_ERROR_FAMILY_ORDER`、模块字典序、条目 `order` 升序；Drawer 字段与 `HelpErrorCodeEntry` 一一对应；固定文案 `messageZh` + `messageEn` 同时展示；释义按 `currentLang`；`relatedInterfaces` 空显示「—」；非法 `code` 空态；无分页；Drawer 由 `code` query 驱动，可后退 / 可分享；筛选保留 `code`、关闭 Drawer 只移除 `code`、清空筛选不清 `code`；不展示 `order` / `schemaVersion` |
| 11 | 文档阅读契约（FR-14） | ✅ 仅渲染构建期安全 HTML（`v-html` 仅 `doc.html`）；不运行时解析 Markdown、不接受用户输入；`headings` id `h-<n>` 锚点与 `DocToc` 一致；`prev` / `next` 用 slug 相邻；`relatedErrorCodes` 精确码 / 码族 / 回退 keyword 三类映射；代码块复制 DOM 注入不改 `html`；内链 `/help/docs/<slug>` 委托拦截走 SPA；外链 `target="_blank" rel="noopener noreferrer"`；`blockquote` 提示块；表格横向滚动；不展示 `source`；渲染异常错误边界 |
| 12 | 语言切换（FR-14） | ✅ 既有 `currentLang` 切换；保持当前路由（含 `slug`）、`q`、`code` / `family` / `module` / `keyword` 与 Drawer 状态；`nav` / `docs` / `search` 切对应语言文件，`errors` 切 `*Zh` / `*En`；目标语言文档缺失（构建已拦截）显示 `NAlert` warning 并回退中文；不整页刷新；新增中文原文均有 en-US 词条 |
| 13 | 帮助首页信息与首页边界（FR-13） | ✅ 9 类分类卡片来自 `nav.categories`（按 `order`），标题不硬编码，计数 `docs.length`；信息行 `docCount` / `errorCount` / 最近更新（`updated` 最大值）/ 当前版本（`versionGet` 可选，失败隐藏）；分类卡片点击展开文档行（不直接跳转）；错误码查询横幅独立入口；不把错误码列表塞进帮助首页；空数据 `NEmpty`；版本失败不阻塞 |
| 14 | 复制与降级 | ✅ 代码块复制与错误码复制走 `copyText`；成功 1.5s 反馈；失败 / 剪贴板不可用选中文本并提示「复制失败，已选中内容，请手动复制。」；不阻断阅读 |
| 15 | 响应式与无障碍 | ✅ 侧栏 ≤960px 进 `NDrawer`；页内目录 ≥1280px 显示、否则正文上方折叠；错误码 Drawer 宽 560px / 窄屏 100%；键盘可达、焦点可见（Naive UI 主题）；面包屑 / 分组标题语义层级；`aria-expanded` / `aria-label`；`prefers-reduced-motion` 时目录 / 锚点即时滚动；防抖定时器与 `IntersectionObserver` 卸载清理 |
| 16 | 时间 / 格式 / 文案纪律 | ✅ 日期原样 `YYYY-MM-DD`；不展示 `order` / `schemaVersion` / `source`；空值 / 空数组「—」；无 emoji / 感叹号堆叠 / 系统腔；示例错误码来自契约（如 `AUTH_001`、`MIG_007`）；不出现真实服务器地址 / 凭据 / 私钥 / 真实路径；无外部字体 / 脚本 / CDN |
| 17 | 跨模块与 scope | ✅ 仅 XM-1（panel-core 菜单与路由挂载，待同步）；既有 `GET /panel/menu/list` / `GET /panel/system/version` 不改契约；account-auth 会话 / 路由守卫复用（XM-2）；不新增权限键 / 审计码 / 错误码 / 表 / 迁移；官网页面（S-99~S-102）不在本文档，见 guest 文档；admin 与 readonly 文档同一数据；无新增面板 API / Pinia store / 依赖 |
| 18 | 数据加载与降级 | ✅ 帮助数据随 `/help` 异步块静态导入，无接口 / 无轮询 / 无 SSE / 无 WebSocket；加载异常 → 页面级 `NResult` +「重试」；`versionGet` 仅首页一次、`silent`；不写 localStorage / Cookie；不记录搜索词 / 访问日志；`menuList` 沿用布局既有错误态 |
| 19 | v1.1 增量（官网发布上线） | ✅ 面板内置帮助（S-98）无新增页面 / 路由（4 条不变）/ Action（既有 GET 2 + 本地 5 + 纯函数 3 + copyText 不变）/ 字段 / 可视交互；`api-help.md` v1.1 §3.7 与 `help-frontend-contract.md` v1.1 §4.9 部署契约仅涉及官网静态站与部署流水线（`../guest/help/help.md` v1.1 §4.7），不产生面板 HTTP 调用 / 权限键 / 审计码 / 错误码 / 字段；本文件与 v1.0 行为一致 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.0 | 2026-12-26 | initial | 首次生成（管理员面板帮助视角；数据源 `api-help.md` v1.0 / `help-frontend-contract.md` v1.0 / `prd-help.md` v1.0 FR-13~16 / FL v1.0 管理员章 4 菜单行）：面板内置帮助 `/help` 视图组（hybrid：帮助首页 `/help`、文档阅读 `/help/docs/:slug(.*)`、帮助搜索 `/help/search?q=`、错误码查询 `/help/error-codes` + 错误码详情 NDrawer `?code=`）；**0 新增 HTTP 接口 / 0 POST / 0 CSRF / 0 写操作**；既有复用 `GET /panel/menu/list`（帮助页不直接调用）与 `GET /panel/system/version`（可选 `versionGet({silent:true})`）；5 个本地数据 Action（8 个生成文件）+ 3 个纯函数 `searchHelp` / `filterErrorCodes` / `groupErrorCodes` + `copyText`；4 条路由（同懒加载组件、无 permission / roles）；菜单项 `help`（Order 920、无 Permission、`HelpCircleOutline`、`'帮助': 'Help'`）；文档内相对链接前缀 `/help/docs/<slug>`；7 项交互确认默认 + D4-1~D4-16 列于「待复核」；FX 质量清单与输出校验见第 10 节；**2026-12-26 用户复核：⚠️A1~A16 与全部默认项按默认口径确认** |
| v1.0（Gate 1 修复轮，不升版本） | 2026-12-26 | rule_changed（文档同步） | Gate 1 FAIL 修复：§4.4.1 写死「筛选变化保留 `code`（Drawer 继续显示该错误码）；关闭 Drawer 只移除 `code`；点「清空筛选」只移除 family/module/keyword 不清 `code`」并删除草稿问句；§8 第 8~10 项 / 10.1 / 10.2 同步搜索分词 / 匹配边界、同一测试向量与错误码保留规则；待复核 D4-16 / 跨模块契约说明改为「已对齐」；§10.3 改为「临时脚本未入库、不可复跑」并注明脚本范围；D4-4 / D4-11 同步 |
| v1.1 | 2027-01-02 | rule_changed（文档同步） | 官网发布上线增量（依据 api-help.md v1.1 §3.7、help-frontend-contract.md v1.1 §4.9、prd-help.md v1.1 FR-29~36、D1 三文档 v1.1 ⚠️A17~A22）：**面板内置帮助无新增页面 / 路由 / Action / 字段 / 可视交互**；头部唯一数据源升级 api-help v1.1 / help-frontend-contract v1.1；§2 增 v1.1 增量说明（部署契约为官网、面板 Action 表不变）；§8 +第 19 项增量一致性；§9 追加本行；§10.1/10.2/10.3 与待复核增量说明、跨模块 XM-8~XM-10（不影响面板帮助）同步；官网上线约定见 `../guest/help/help.md` v1.1 §4.7 |
| v1.1（Gate 1 修复轮，不升版本） | 2027-01-02 | rule_changed（文档同步） | Gate 1 修复轮：面板帮助无接口 / 字段 / 交互变化；同步官网契约上移（guest v1.1 §4.7 上线核验编号 V-01~V-12、paths 9 项含 .github/workflows/release.yml、§4.7 四安全头与缓存已定稿），§9 追加本行；§10.3 自检引用与计数同步 |

## 第 10 节 FX 质量清单与输出校验

### 10.1 FX 质量清单（分册 9 节结构逐节落实）

> FX-001~FX-141 逐条清单文件未随引擎 payload 发布（全仓既有先例）。本节按分册 9 节结构与编号范围逐节自查（管理员视角适用项），并以第 8 节全局一致性自查 + 10.2 输出校验替代可机械执行部分；全量 141 项留待 Gate 1 validation 执行。

| 章节 | 编号范围 | 项数 | 落实与结果 |
|------|---------|------|-----------|
| 第 1 节 模块元信息 | FX-001~005 | 5 | ✅ 5/5——模块编码 `/help`；用户类型 admin；唯一数据源版本；业务类型（工具类只读，三型不适用有据）与页面类型 hybrid；组件体系（Naive UI + 既有主题）齐备；错误处理与只读边界列明 |
| 第 2 节 Action 定义 | FX-006~016 | 11 | ✅ 11/11（0 新增 HTTP 的等价落实）——既有 HTTP 2（menuList / versionGet，均为 GET）；本地数据 5 + 纯函数 3 + copyText；S7 对账；0 POST / CSRF；operList 不适用声明；刷新纪律 6 行；UI 本地动作声明；入口链路总表 4.5（17 条）；无虚构接口 / 字段 |
| 第 3 节 字典 Key 清单 | FX-017~020 | 4 | ✅ 4/4——2 枚举与池同值（S8）；`help_site_theme` 不适用声明；`panel_role` 无角色逻辑说明；非字典常量 / 集合全列（菜单 / 图标 / 搜索上限 / 分值 / 布局 / 路由与 query / 文档链接前缀）；状态颜色不适用 + Naive UI 语义标签；度量与格式化 |
| 第 4 节 列表页 | FX-021~051 | 31 | ✅ 31/31（面板视图适用项）——帮助页外壳 / 帮助首页（Hero、信息行、9 分类卡片、单展开文档行、错误码入口横幅、异常态）、文档阅读（侧栏、目录、面包屑、正文、相关错误码、上下篇、未找到 / 缺语言 / 渲染异常、响应式）、帮助搜索（搜索框、分组结果、错误码 / 文档结果行、高亮、空查询 / 无结果 / 上限提示、防抖与 URL）、错误码查询（搜索 / 码族 / 模块 / 清空、计数、分组、条目行、空态、非法 query 容错、响应式）；每页含 Action 对齐表；「表格列」以分组列表 / 字段表等价落实并说明（无分页表格） |
| 第 5 节 表单页 | FX-052~112 | 61 | ✅ N/A 有据——帮助页无表单提交 / 无写操作；第 5 节列出 6 类只读查询控件（大搜索框 / 紧凑搜索框 / 错误码关键词 / 码族 NSelect / 模块 NSelect / 清空筛选）及其绑定、行为、约束；独立表单路由 / 草稿态 / 分步表单 / 保存提交按钮均不适用 |
| 第 6 节 详情页 | FX-113~121 | 9 | ✅ 9/9——文档阅读页（4.2 区块 / 字段）、错误码详情 NDrawer（4.4.2 头部 / 固定文案 / 释义 / 相关接口 / 操作 / 未找到态）；无独立详情路由 / 无详情 API 已声明；只读边界与 readonly 指向 |
| 第 7 节 路由定义 | FX-122~125 | 4 | ✅ 4/4——4 条路由表、name、meta（`title: '帮助'`，无 permission / roles）、守卫顺序、`requiresAuth` 继承、query 规范、侧边菜单（XM-1 待同步）、`HelpCircleOutline` 与 `'帮助': 'Help'`、菜单高亮前缀匹配、懒加载 |
| 第 8 节 全局一致性 | FX-126~137 | 12 | ✅ 12/12——第 8 节 19 项检查覆盖 S7 / S8 / POST-CSRF / 字段零臆造 / 错误处理 / 角色与只读 / 路由与菜单 / 查询参数 / 搜索算法 / 错误码查询 / 文档阅读 / 语言切换 / 首页信息与边界 / 复制降级 / 响应式无障碍 / 时间格式文案 / 跨模块 scope / 数据加载降级 / v1.1 增量一致性（第 19 项） |
| 第 9 节 文档版本与变更记录 | FX-138~141 | 4 | ✅ 4/4——版本 v1.1、日期 2027-01-02、变更类型 initial、v1.0（Gate 1 修复轮，不升版本）`rule_changed` 行与 v1.1 `rule_changed（文档同步）` 行、变更说明与数据源；头部最后更新与第 9 节一致 |

### 10.2 输出校验（本稿机械自查）

| # | 检查 | 结果 |
|---|------|------|
| 1 | 路由 ↔ 契约：4 条路由均在 `/help` 前缀下（`/help` 记录与 api-help §3.5 一致 + 3 条子路径）；均无 permission / roles；与 `api-help` §3.5 / `help-frontend-contract` §3.1 一致；FR-13~16 全部有落点 | ✅（详见 10.3 核验输出） |
| 2 | Action / 数据 ↔ 契约：新增 HTTP Action 0；既有复用 2（`menuList` / `versionGet`，GET）；8 个前端生成文件全部引用且无额外文件；3 个纯函数签名与 §3.5 逐字一致；`copyText` 与 §3.6 复制失败降级对应；无 `/help/...` HTTP 调用、无 `frontend/src/api/help.ts`、无 Pinia | ✅ |
| 3 | 字段零臆造：第 8 节第 4 项逐类型核对；无 `source` / `order` / `schemaVersion` 展示；`HelpDoc` / `HelpErrorCodeEntry` / `HelpSearchResult` / `HelpMeta` / `HelpNav` 只引用契约字段；`latestUpdated` 为 `updated` 最大值的派生展示（不新造字段） | ✅ |
| 4 | 枚举：`help_doc_category` 9 值 / `help_doc_lang` 2 值逐值等于 `04-business-enum.md`；`help_site_theme` 不适用声明；无内联重定义 | ✅ |
| 5 | 4 个管理员菜单行（S-98-01~04）逐项映射到 4.1~4.4；FR-13~16 逐条覆盖 | ✅ |
| 6 | 章节齐全：头部属性表 + 第 1~10 节 + 待复核；第 9 节含 v1.0 initial 行、v1.0（Gate 1 修复轮，不升版本）行与 v1.1（2027-01-02 官网发布上线增量）行；头部最后更新 2027-01-02；无空模板 / 待办 / 占位标记 | ✅ |
| 7 | 用户可见文案为直白中文（ER-04），无 emoji / 感叹号堆叠；未出现真实服务器地址 / 凭据 / 私钥 / 真实路径（ER-05）；无外部字体 / 脚本 / CDN 引用；示例仅契约错误码与公共路径 | ✅ |
| 8 | 表格列数一致、无未转义竖线；无 markdown 语法错误（标题层级、代码块闭合） | ✅（脚本校验，详见 10.3） |
| 9 | 与 readonly / guest 文档口径一致：同一数据同界面（readonly 无负空间）；官网页面不在本文档；语言切换 / 搜索分词与匹配边界 / 错误码保留规则 / 字段一致 | ✅ |
| 10 | 契约一致性：`api-help.md` §3.6.2 版本清单生成行已收敛为确定契约（`assets[]` 固定 6 项，与 §4.4.1 / `release.yml` 第 59–61、91–96 行一致）；下载说明校验与 `node --test scripts/help/__tests__/` 测试契约已同步；第 8 节、待复核与 guest 文档一致 | ✅ |
| 11 | v1.1 增量（官网发布上线）：面板帮助 Action 表（既有 GET 2 / 本地 5 / 纯函数 3 / copyText）不变；4 条路由不变；无新增字段 / 页面 / 交互；`api-help.md` v1.1 §3.7 部署契约不涉及面板帮助（仅官网，见 guest v1.1 §4.7）；与 readonly v1.1 同口径 | ✅（脚本校验，详见 10.3） |

### 10.3 自检结论（临时脚本未入库、不可复跑）

本稿自检使用系统临时目录脚本 `E:/Temp/validate_d4_help.py`（**未入库、不可复跑**，不属于仓库产物；2027-01-02 新增，覆盖 v1.1 增量）；当次记录：`python -I -X utf8 E:/Temp/validate_d4_help.py` → `PASSED: 261`、`FAILED: 0`、`ALL PASS`（临时脚本未入库、不可复跑；v1.0 轮次自检为历史记录，本轮以本脚本重新核验）。脚本范围仅覆盖：头部属性表 / 唯一数据源 v1.1 / 第 9 节 v1.1 行 / 10.1~10.3 版本与日期、章节 1~10 + 待复核、面板 4 条路由与 §8 增量声明（无新增页面 / 路由 / Action / 字段 / 交互）、§8 第 19 项与检查项计数 / 10.1 对齐、XM-8~XM-10 / 待复核增量说明（D4 默认与交互确认全部沿用 v1.0）、表格列一致与代码块闭合、占位 / 敏感模式（32 位十六进制、Bearer、`CLOUDFLARE_*` 赋值、JWT、邮箱）、错字与旧口径扫描；**不覆盖**：浏览器渲染、真实构建 / 单测 / `make help-check` 运行、线上核验 V-01~V-12（主会话门控后执行）、视觉检查（留待代码阶段与 Gate 1 validation / Gate 2 复核）。本表第 1~11 项为当次核对记录；复核判据与命令见 10.2。

## 待复核（无人值守默认项）

> 本节为 D4 在无人值守下按 `api-help.md` v1.0、`help-frontend-contract.md` v1.0、`prd-help.md` v1.0、FL v1.0、go-vue3 栈规约与 AA 附录B 取的全部默认；无 ADR 冲突项。本文件共列 **7 项交互确认默认 + 16 项 D4 自行裁定默认（D4-1~D4-16）**。**2026-12-26 用户复核：全部按默认口径确认（⚠️A1~A16、7 项交互确认默认与 D4-1~D4-16 均不改判）。** **2027-01-02 增量（官网发布上线）：面板内置帮助无新增交互确认项与 D4 默认项；7 项交互确认默认与 D4-1~D4-16 全部沿用 v1.0（用户已确认）；上游契约升级至 api-help v1.1 / help-frontend-contract v1.1 对面板帮助无行为变化；新增上线约定默认（D4-G17~D4-G20）见 `../guest/help/help.md` v1.1 待复核（面板侧不适用；上游设计默认 ⚠️A17~A22 同见 guest v1.1 待复核）。**

### 7 项交互确认默认（分册 Step 4；管理员视角）

| # | 确认项 | 取值（默认） | 依据 |
|---|--------|-------------|------|
| 1 | 模块元信息 | 模块编码 help（面板路由前缀 `/help`）；用户类型 admin；业务类型=内容 / 工具型只读（三类业务单据均不适用）；页面类型=hybrid（单路由前缀 4 视图 + NDrawer）；组件体系=Naive UI + 既有主题 | api 1.4 / D-10 / FL 管理员章 / 分册 2.2 |
| 2 | 查询条件 | 文档 `slug`（路径）；搜索 `q`（`/help/search?q=`）；错误码 `code` / `family` / `module` / `keyword`（`/help/error-codes` query）；全部本地数据 / 纯函数，无 API 查询参数 | api §3.5 / §4.1.4 |
| 3 | 表格列 / 列表结构 | 面板不使用分页表格：帮助首页 9 类分类卡片 + 展开文档行；文档阅读侧栏 / 正文 / 上下篇；搜索结果列表（错误码组 / 文档组）；错误码查询分组列表 + NDrawer 详情（字段见 4.1~4.4） | api §4.1 / §4.2；分册 3.1（无分页数据表，等价映射） |
| 4 | operList | **不适用**（无 API / 无 operList 字段 / 无权限按钮）；全部按钮为本地只读交互（复制、展开 / 收起、目录滚动、搜索、清空筛选、关闭 Drawer、跳转）；无写入口 | api §3.3 / §3.5；第 2 节 |
| 5 | 表单分组 | 无表单提交；只读查询控件 6 类见第 5 节；无保存 / 提交 / 取消按钮 | api §3.5；第 5 节 |
| 6 | 详情 Card | 文档阅读页（4.2 区块）；错误码详情 NDrawer（4.4.2 头部 / 固定文案 / 释义 / 相关接口 / 操作 / 未找到态）；无独立详情路由 | api §4.1 / §4.2；第 6 节 |
| 7 | 页面类型覆盖 | hybrid（单路由前缀 `/help` 下 4 视图 + NDrawer）；不采用 code 型；不设独立表单路由；不设独立详情路由 | 分册 2.2 |

### D4 自行裁定的默认（管理员视角；D4-1~D4-16）

| # | 默认项 | 取值 | 理由 |
|---|--------|------|------|
| D4-1 | 面板路由结构 | 在 `/`（MainLayout，`requiresAuth`）children 新增 4 条路由：`/help`（name `help`，与 api-help §3.5 约定原样一致）、`/help/docs/:slug(.*)`（`help-doc`）、`/help/search`（`help-search`）、`/help/error-codes`（`help-error-codes`）；均指向同一懒加载组件 `@/views/help/index.vue`；无 permission / roles；不采用 query `view` 分派；`slug` 可含 `/` | api §3.5（D4 已落定子路由与查询参数，均位于 `/help` 之下）；构建期相对链接需稳定路径前缀（C-7）；共用异步 chunk |
| D4-2 | 文档内相对链接前缀 | 构建 `--target frontend` 时相对文档链接改写为 `/help/docs/<slug>`；`--target site` 为 `/docs/<slug>` 或 `/en/docs/<slug>`；面板文档页容器委托点击 `/help/docs/...` → `router.push`（SPA）；外链由构建期带 `target="_blank" rel="noopener noreferrer"` | api §4.1.4（D4 已定前缀：面板 `/help/docs/`、官网 `/docs/` 与 `/en/docs/`）；C-7；外链 `target` 已统一为 `_blank` |
| D4-3 | 帮助搜索交互 | `/help/search?q=`；页面输入 200ms 防抖 + `router.replace` 同步 `q`；Enter / 搜索按钮立即；空 / 空白不检索展示引导；首页空提交不跳转并提示「输入关键词后再搜索。」；`q` 上限 128（输入 `maxlength` + 算法截断）；结果上限 50 超限提示；分组错误码在前、文档在后（组内保持 `searchHelp` 排序）；高亮先转义再 `<mark>` | api §3.5 搜索契约；PRD FR-15 / FR-21；D-11 |
| D4-4 | 错误码查询与详情 | 单页 `/help/error-codes` 列表 + `?code=` 驱动 NDrawer（宽 560px、窄屏 100%）；筛选 `family` / `module` / `keyword` 读初始 query 并 `router.replace` 同步（关键词 200ms 防抖），非法值忽略且不生效；**筛选变化保留 `code`（Drawer 继续显示该错误码）；关闭 Drawer 只移除 `code`；点「清空筛选」只移除 `family` / `module` / `keyword`，不清除 `code`**；直达 `code` 大小写不敏感精确匹配，未命中在 Drawer 显示未找到态；固定文案 `messageZh` + `messageEn` 始终同时展示，释义按 `currentLang`；`relatedInterfaces` 空显示「—」；不展示 `order` / `schemaVersion`；条目列表无分页、不做虚拟滚动；搜索关键词按 api-help §3.5 分词 / 匹配边界 | api §3.5 错误码查询契约；PRD FR-16（中英固定文案）；既有 `NDrawer` 先例（migration 项详情） |
| D4-5 | 帮助首页分类卡片与展开 | 9 张卡片来自 `nav.categories`（按 `order`）；点击卡片在本页下方展开该分类文档列表（单展开手风琴，默认全折叠，再次点击收起）；文档行显示 `title` / `summary` / 「更新于 `updated`」，点击跳 `/help/docs/<slug>`；卡片不直接跳首篇；信息行含 `docCount` / `errorCount` / 最近更新（`updated` 最大值）/ 当前版本（`versionGet` 可选）；另设「打开错误码查询」横幅入口 | 契约 §3.4 页面数据绑定 FR-13（「点击卡片进入分类 / 文档」D4 已定：页内展开）；避免新增分类路由；保留只读单页 |
| D4-6 | 文档页版式与响应式 | ≥1280px 三栏（侧栏 240px + 正文 ≤820px + 页内目录 200px）；<1280px 页内目录折叠为正文上方「本页目录（n）」；≤960px 侧栏收进 `NDrawer`（按钮「文档目录」）；正文代码块横向滚动不折行；`blockquote` 按提示块样式；代码块复制按钮渲染后 DOM 注入（不改写 `doc.html`）；`headings` 三级缩进；面包屑 + 上一篇 / 下一篇；语言切换保留 slug | api §4.1.4；help-frontend-contract §3.4 / §3.6；面板内容区宽度（MainLayout 侧栏占位）取 1280 断点 |
| D4-7 | 文档页相关错误码映射 | `relatedErrorCodes` 元素若为 `errors.entries[].code` 精确存在（大小写不敏感）→ `/help/error-codes?code=<code>`；否则去尾 `_` 后若在 `errors.families` → `?family=<F>`；否则 → `?keyword=<原值>` | api §4.1.1 `relatedErrorCodes` 可为错误码或码族；`errors.families` 数据字段；不给不存在的条目录制链接 |
| D4-8 | 语言切换与缺失回退 | 沿用既有 `MainLayout` 顶栏语言按钮（不新增帮助页语言控件）；保持当前路由（含 slug）、`q`、错误码 query 与 Drawer 状态；`nav` / `docs` / `search` 按 `currentLang` 切对应语言 JSON，`errors` 切 `*Zh` / `*En` 字段；目标语言缺文档（构建已拦截）→ `NAlert` warning「这篇文档暂时没有当前语言版本。」+ 回退中文内容；不整页刷新；新增中文原文全部 `t()` 并有 en-US 词条 | help-frontend-contract §3.3；api §3.5 面板接入约定；PRD FR-14 |
| D4-9 | 复制行为 | `navigator.clipboard.writeText`；成功按钮短暂（1.5s）显示「已复制」；失败 / 不可用选中对应文本并提示「复制失败，已选中内容，请手动复制。」；不写存储、不额外请求权限（仅浏览器自身） | api §3.5 错误处理表；help-frontend-contract §3.6；ER-04 人话 |
| D4-10 | 帮助首页信息行 | 「共 {docCount} 篇文档 · {errorCount} 个错误码 · 最近更新 {max(updated)}」；`versionGet({silent:true})` 的 `version` 非空时追加「· 当前面板版本 {version}」，失败 / 无版本则不显示版本项（不阻塞、不显示错误）；不展示 `source` / `order` / `schemaVersion` | api §3.5 / §4.6（`versionGet` 既有）；避免虚构 `meta` 未提供字段（`latestUpdated` 为派生展示） |
| D4-11 | 搜索高亮与特殊字符 | 仅对 `title` / `excerpt` 纯文本：先 `escapeHtml` 再包裹 `<mark>`；匹配不区分大小写；输入按纯文本处理、`maxlength=128` + 算法截断；不对 `doc.html` 做高亮；无结果 / 空查询引导按钮见 4.3 | api §3.5 搜索契约；help-frontend-contract §3.4；PRD FR-15 |
| D4-12 | 视图空态 / 错误态 / 未找到态 | 数据模块加载异常（异常构建）→ 页面级 `NResult` error「帮助内容加载失败」+「重试」（`location.reload()` 或重新进入路由）；未知 slug → 4.2 未找到态（返回帮助首页 / 去搜索）；搜索无结果 / 空查询 → 4.3 引导；错误码直达未命中 → 4.4.2 未找到态；帮助页不设独立 404 路由（统一在 `/help` 视图内处理） | api §3.5 错误处理表；help-frontend-contract §3.6 |
| D4-13 | 菜单、图标与 i18n | 菜单项 `{Key:'help', Title:'帮助', Path:'/help', Icon:'help', Order:920, Permission:'', Visibility:[admin, readonly]}`；`MENU_ICONS.help = HelpCircleOutline`；en-US 字典新增 `'帮助': 'Help'`；帮助页全部中文原文进 `t()` 并补 en-US；页内交互以文本按钮与 Naive UI 既有组件为主，如用图标只用已核对导出（无新增图标依赖） | api §3.5 / §4.6 XM-1；`frontend/src/layouts/MainLayout.vue` `MENU_ICONS`；已核对 `HelpCircleOutline` 导出存在 |
| D4-14 | 页内目录滚动与锚点 | 标题 id 为构建期 `h-<n>`；目录点击滚动到 `document.getElementById(id)` 并通过 `history.replaceState` 更新 hash（不触发路由）；滚动监听高亮当前标题（降级不影响点击）；`prefers-reduced-motion` 时即时滚动；<1280px 折叠目录；不改写 `doc.html` 字符串 | 契约 `HelpDoc.headings[].id` 与 `html` 标题 id 一致；PRD FR-14 锚点 / 目录 |
| D4-15 | 只读与 scope | admin 与 readonly 同一界面同一数据、**无负空间**；本文件不写官网页面（S-99~S-102 见 `../guest/help/help.md`）；无表单、无写入、无审计、无权限键、无新增 HTTP；帮助页不新增语言 / 主题切换入口（沿用既有顶栏） | FL 管理员章 / 只读章「帮助无变更入口，无负空间差异」；ADR-018；api §3.3 |
| D4-16 | 设计默认承接与契约说明 | **2026-12-26 用户复核：⚠️A1~A16 全部按默认口径确认（不改判）**；不改 D2 / D3 字段与接口；`api-help.md` §3.6.2 版本清单生成行已收敛为确定契约——`assets[]` 固定 6 项（与 §4.4.1、`release.yml` 第 59–61、91–96 行一致）；面板帮助不消费 `versions.json` / `download-guide.json`（仅官网），本稿按契约执行 | D1 附录C；D3 §4.4.1 / §3.6.2；guest 文档第 8 节第 21 项 |

### 跨模块 / 契约说明

| 编号 | 提供方 / 事项 | 同步状态与对 PageSpec 的影响 |
|------|-------------|----------------------------|
| XM-1 | panel-core 菜单与路由挂载 | **跨模块待同步项**：`ModuleMenuRegistry` 新增 `help` 菜单项（Key `help` / Title 帮助 / Path `/help` / Icon `help` / Order 920 / 无 Permission / Visibility `[admin, readonly]`）；`GET /panel/menu/list` 对登录用户返回该节点；panel-core 菜单清单文档与代码阶段落实（本稿不代改 panel-core 文档 / 代码）；前端路由与 `MENU_ICONS.help` 由本模块前端阶段实现（D-10） |
| XM-2 | account-auth 会话 / 路由守卫 | 既有复用：帮助页位于 `requiresAuth` 布局下；不新增权限键 / 审计码 / 错误码；复用 `AUTH_001` / `AUTH_002`（既有）与 `AUTH_008` / `RATE_LIMITED`（仅随既有接口，全局拦截器处理）；不写审计 |
| XM-6 | 发布资产（logo / 字体） | 面板帮助沿用面板既有主题与字体，不额外消费官网 logo / 字体资产；官网同源复用见 guest 文档 |
| XM-7 | 根构建与 CI | 前端 `pnpm run build` / `typecheck` / `dev` 前置 `node ../scripts/help/cli.mjs build --target frontend`（生成 `frontend/src/generated/help/`，目录不入库）；本稿不新增额外构建目标；`make web` 形态不变 |
| 契约一致性 | `api-help.md` §3.6.2 / §4.4.1 / v1.1 §3.7；`help-frontend-contract.md` v1.1 §4.9 | **已对齐（Gate 1 修复轮 + v1.1）**：§3.6.2 `assets[]` 固定 6 项、下载说明与测试契约保持；**v1.1 部署与上线契约仅涉及官网静态站与部署流水线，不新增面板 HTTP 接口 / 字段 / 页面 / Action；面板帮助行为不变**；本稿按契约执行，无草稿推演或未定措辞 |
| XM-8 / XM-9 / XM-10 | Cloudflare Pages / GitHub Actions + GitHub Secrets / 仓库文档与配置资产（v1.1） | **不影响面板内置帮助**：官网发布上线、部署流水线、`site/README.md` / `README.md` 官网入口 / `docs/help` 中英同步 / `site/public/_headers` / `scripts/help` 官方站点主机白名单 / `.gitignore` `.wrangler/` 均为官网与仓库资产；面板帮助 Action 表、路由、字段与交互不变（官网见 guest v1.1 §4.7） |
| 官网页面 | S-99~S-102 | 管理员访问官网时以访客身份，与 `../guest/help/help.md` v1.1 一致，不在本文档重复；只读用户文档见 `../readonly/help/help.md` v1.1 |
