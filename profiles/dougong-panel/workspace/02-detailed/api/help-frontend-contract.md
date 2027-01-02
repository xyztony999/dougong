# 斗拱面板 帮助与文档（help）前端调用契约

| 属性 | 值 |
|------|-----|
| 版本 | v1.1 |
| 状态 | 草稿（v1.1 官网发布上线增量（D3 2027-01-02）：与 `api-help.md` v1.1 同步——§4.1 工程与构建补部署目标/流水线/`_headers`/部署文档；新增 §4.9 部署与上线契约（Cloudflare Pages 托管与域名、`.github/workflows/deploy-site.yml`、404/SPA 回退、`site/public/_headers`、canonical/OG 不新增、部署文档与官网入口、上线核验）；§6 新增 C-9 部署契约一致性；§7 新增 FH-17~FH-20 上线验收项；§8 追加 v1.1 行；无新增 HTTP 接口/生成数据字段/枚举；⚠️A17~A22 设计默认待复核；D3 初始生成（v1.0）：与 `api-help.md` v1.0 同步；**2026-12-26 用户复核：⚠️A1~A16 全部按默认口径确认**；Gate 1 修复轮已同步搜索分词 / 匹配边界、错误码筛选保留 hash、测试契约与 §4.6 口径；**Gate 1 WARN 建议 W-R3 修复**：§3.1 i18n 词条固定 `core.ts`、§3.4 外链渲染写死构建期 `target="_blank"` + `rel` 与站内链接委托 SPA，不升版本；2027-01-02 Gate 1 修复轮（F-01/W-03）：paths 8→9（含 `.github/workflows/release.yml`）、§4.9.5 V-01~V-12 拆分与对齐，不升版本） |
| 最后更新 | 2027-01-02（v1.1 官网发布上线增量（依据 D0 澄清报告 d0-clarification-site-deploy-2027-01-02.md 用户拍板、prd-help.md v1.1 FR-29~FR-36、domain-model.md v1.43、D1 三文档 v1.1 ⚠️A17~A22，与 `api-help.md` v1.1 同步）：§4.1 产出/部署与构建契约（Cloudflare Pages 项目 `dougong`、自定义域名 `dougong.tonyxyz.com`、`deploy-site` 自动部署、`site/public/_headers`、`site/README.md`）；新增 §4.9（4.9.1 托管目标与域名、4.9.2 自动部署流水线、4.9.3 站点必要调整与 `_headers`、4.9.4 部署文档与同步、4.9.5 上线核验、4.9.6 降级与边界）；§6 新增 C-9；§7 新增 FH-17~FH-20；§8 更新记录）；2026-12-26（**Gate 1 修复轮，不升版本**：§3.5 补搜索分词 / 匹配边界与同一测试向量、错误码筛选规则；§4.6 写死错误码大全筛选保留当前有效 hash、无效 `#code` 提示条不自动清除 hash、新点击条目不改 hash、仅「复制链接」生成含 `#<code>` 的 URL，并与面板保留 `code` 规则同口径；§7 FH-15/FH-16 与 §6 C-2 同步 `node --test scripts/help/__tests__/` 与测试向量；**2026-12-26 用户复核：⚠️A1~A16 全部按默认口径确认**；v1.0 首次生成：面板内置帮助 + 官网静态站的前端调用契约——无新增 HTTP 接口；生成数据文件与导入路径；面板路由/菜单/图标/i18n 接入；官网路由/主题三态/双语字典/页面绑定；搜索与错误码查询纯函数契约；TS 类型；错误/空态/降级；验收清单） |
| 输入 | `api-help.md` v1.0（§3.5 前端调用契约 / §3.6 构建与数据契约 / §4 领域对象数据契约，权威源）与 **v1.1（§3.7 官网发布上线与部署契约）**、`prd-help.md` v1.0（FR-13~28）与 **v1.1（FR-29~36 官网发布上线）**、`domain-model.md` v1.39 与 **v1.43（零新领域对象）**、D1 三文档 v1.0 与 **v1.1（AA 附录D.7 / FL v1.1、FL 访客 12 / 管理员 4 / 只读 4 菜单行不变）**、`frontend-01-architecture.md`（api/types/stores/router 约定）、`backend-02-api-conventions.md`（包络/错误码总体约定） |
| 下游 | D4 交互设计（PageSpec：`../interaction/{guest,admin,readonly}/help/help.md`，已产出；v1.1 官网 guest PageSpec 增补上线约定——部署 URL、404 页面、安全头/可访问性必核项）；前端代码阶段（`frontend/src/views/help/*` 与 `site/*`）；部署实现与主会话首次上线（`site/README.md`、`_headers`、`deploy-site` 流水线与上线核验） |
| 一致性声明 | 本文件与 `api-help.md` §3.5 / §3.6 / §4 / **§3.7** 字段或契约不一致时，以 `api-help.md` 为权威并同步修正本文件；本文件不引入任何新增 HTTP 接口、权限键、审计码或运行时错误码；v1.1 部署与上线契约以 `api-help.md` §3.7 为准，本文件 §4.9 为前端/站点侧同步口径 |

## 1. 总则

- **零新增 HTTP 调用**：面板内置帮助与官网静态站均不调用本模块的服务端接口（不存在 `/help/...` HTTP 接口；D1 结论 ⚠️A5 / ⚠️A6）。面板帮助数据来自构建期生成、随前端构建内嵌的静态 JSON（`@/generated/help/*.json`）；官网数据来自 `site/src/generated/help/*.json`。
- **既有接口仅复用**：面板帮助流程只依赖既有接口 —— `GET /panel/menu/list`（由既有 `panelStore`/`menuList()` 加载，帮助页不直接调用）与可选的 `GET /panel/system/version`（`versionGet({ silent: true })`，帮助首页展示当前版本，失败静默）；会话与语言由既有 `authStore` / `@/i18n` 提供。
- **单一事实源**：两端共用 `docs/help/` 源、同一 `errors.json`（错误码目录）、同一搜索索引结构与同一搜索算法契约；构建校验失败即阻断两端产出。
- **只读与隐私**：两端均无写操作、无表单提交、不写审计、不收集任何用户数据/搜索词/访问统计；官网主题偏好仅存本机浏览器 localStorage。
- **字段纪律**：生成 JSON 为 `schemaVersion: 1`、UTF-8、LF、确定性排序、无构建时间戳；可空字段显式 `null`（JSON null ≠ TS undefined）；前端 TS 类型逐字段/可空性对齐；日期 `YYYY-MM-DD`。
- **安全纪律**：文档 `html` 为构建期受控 Markdown 子集生成的安全 HTML（白名单标签/属性；无 script/iframe/事件属性/危险协议）；前端渲染构建产物时不接受用户 HTML；搜索高亮必须对纯文本先转义再包裹 `<mark>`；外链仅白名单并带 `rel="noopener noreferrer"`；不引入外部字体/脚本/CDN/第三方文档平台运行时；零外呼。
- **部署与上线（2027-01-02 增量，v1.1）**：官网静态站正式托管上线 Cloudflare Pages 项目 `dougong`（生产分支 `main`；默认域名 `dougong.pages.dev`；自定义域名 `dougong.tonyxyz.com`，CNAME → `dougong.pages.dev`，HTTPS 自动），并经 GitHub Actions `.github/workflows/deploy-site.yml`（`deploy-site`）自动部署；**无新增 HTTP 调用、无新增生成数据字段/路由/页面**；部署契约见 `api-help.md` §3.7 与本文件 §4.9（站点侧变更仅 `site/public/_headers` 与部署文档/文档同步；404 回退机制沿用既有 `copy404Plugin`；canonical/OG 本轮不新增）。

## 2. 生成数据文件与导入路径

| 目标 | 目录 | 文件 | 是否入库 | 消费方 |
|------|------|------|---------|--------|
| 面板内置帮助 | `frontend/src/generated/help/` | `meta.json`、`nav.zh-CN.json`、`nav.en-US.json`、`docs.zh-CN.json`、`docs.en-US.json`、`errors.json`、`search.zh-CN.json`、`search.en-US.json` | 否（构建期由 `scripts/help/cli.mjs build --target frontend` 生成；目录入 `.gitignore`） | `frontend/src/views/help/`（路由懒加载） |
| 官网静态站 | `site/src/generated/help/` | 同上 8 个 + `versions.json`、`download-guide.json` | 否（构建期由 `scripts/help/cli.mjs build --target site` 生成；目录入 `.gitignore`） | `site/src/` 页面与组件 |

- 面板导入示例（静态导入仅出现在 `/help` 路由懒加载模块内；Vite 将生成 JSON 编入该路由异步块，不进入首屏主包）：

```ts
// frontend/src/views/help/data.ts（示意）
import meta from '@/generated/help/meta.json'
import navZh from '@/generated/help/nav.zh-CN.json'
import navEn from '@/generated/help/nav.en-US.json'
import docsZh from '@/generated/help/docs.zh-CN.json'
import docsEn from '@/generated/help/docs.en-US.json'
import errors from '@/generated/help/errors.json'
import searchZh from '@/generated/help/search.zh-CN.json'
import searchEn from '@/generated/help/search.en-US.json'
```

- 官网导入示例：`site/src/data/help.ts`（示意）静态导入 `site/src/generated/help/` 下对应文件；站点不发起任何帮助相关 HTTP 请求。
- 运行时数据加载失败（异常构建产物/静态资源加载异常）→ 页面级错误态 + 重试，不白屏、不虚构内容（见 §3.6 / §4.8）。
- 生成文件字段结构以 `api-help.md` §3.5 TS 类型与 §3.6.3 字段表为准；本文件 §5 复列共享 TS 类型。

## 3. 面板内置帮助前端契约

### 3.1 路由与菜单接入

| 项 | 契约 |
|----|------|
| 路由 | `frontend/src/router/index.ts` 在 `/`（`MainLayout`，`meta.requiresAuth: true`）的 `children` 中新增 4 条同组件懒加载路由（D4 已定）：`/help`（`name:'help'`，`meta:{title:'帮助'}`）、`/help/docs/:slug(.*)`（`name:'help-doc'`）、`/help/search`（`name:'help-search'`，query `q`）、`/help/error-codes`（`name:'help-error-codes'`，query `code` / `family` / `module` / `keyword`）；**不设 `permission`、不设 `roles`**（登录会话即可，含自定义角色登录用户）；均位于 `/help` 之下；未登录由既有路由守卫导向 `/login` |
| 菜单项（服务端下发） | 由 panel-core `ModuleMenuRegistry` 登记并随 `GET /panel/menu/list` 下发：`{ "key": "help", "title": "帮助", "path": "/help", "icon": "help", "order": 920, "children": null }`（无 `Permission` → `MenuItem.Permission=""`，`Visibility=[admin, readonly]`；内置 admin/readonly 与自定义角色登录用户均可见，见 api-help §4.6 XM-1） |
| 菜单渲染 | `frontend/src/layouts/MainLayout.vue` 既有 `toMenuOptions` 按 `t(it.title)` 翻译（菜单接口 title 为中文）；`MENU_ICONS` 新增 `help: HelpCircleOutline`（`@vicons/ionicons5` 既有导出，已核对存在；未命中兜底 `AppsOutline` 仍保留）；顶栏标题经 `route.meta.title` → `t('帮助')` 显示 |
| i18n 词条 | `frontend/src/i18n/locales/en-US/core.ts` 新增 `'帮助': 'Help'`；帮助页新增界面文案的每一条中文原文必须在 en-US 字典有对应英文（沿用面板 `t('中文原文')` 机制；缺词条由前端单测 / 评审拦截；帮助页新增文案归入 `core.ts` 与既有分组约定一致） |
| 只读边界 | 帮助页无任何写操作/按钮/表单；不展示编辑/收藏/评论/反馈入口；不新增权限键；不写审计 |

### 3.2 既有 API 复用（不改动契约）

| 既有函数 / 接口 | 响应数据（既有契约） | 帮助页使用方式 | 失败处理 |
|----------------|---------------------|---------------|---------|
| `frontend/src/api/panel.ts` `menuList()`（`GET /panel/menu/list`） | `data={items:[{key,title,path,icon,order,children}]}`（`children` 可为 `null`；服务端按有效权限过滤） | 由既有 `panelStore` 调用并驱动侧栏；帮助页**不直接调用**；菜单项 `help` 出现即入口可达 | 沿用既有菜单错误态（`panelStore.menuError`）与既有错误提示；不新增错误码 |
| `frontend/src/api/panel.ts` `versionGet({ silent: true })`（`GET /panel/system/version`） | `data={version, gitCommit, buildTime, goVersion, os, arch, startedAt}` | 帮助首页可选展示当前面板版本（`version` 字段）；不参与搜索/文档数据 | `silent: true` 静默失败；不阻塞帮助页，可显示占位「—」或不展示版本行 |
| 会话 / 权限 / 路由守卫（既有 `authStore` + `router` 守卫 + `http.ts` 拦截器） | 既有 AUTH_001/002/008、RATE_LIMITED 语义 | `/help` 位于 `requiresAuth` 子路由；会话过期/未登录既有处理（跳 `/login`）；无 Permission 校验 | 沿用既有全局拦截器处理；不新增错误码/权限键 |
| `@/i18n` `currentLang`（既有全局语言状态） | `'zh-CN' \| 'en-US'` | 帮助页按 `currentLang` 选择 `nav/docs/search` 对应语言数据；切语言无需刷新 | 语言缺文档由构建校验拦截；运行时异常回退中文并提示（不白屏） |

- **不新增 `frontend/src/api/help.ts`**（无 HTTP 调用）；**不新增 Pinia store**（帮助数据静态只读，无需跨页共享状态；搜索/筛选为页面内 computed 状态）；不直接 `fetch`。

### 3.3 数据加载与语言切换

- 进入 `/help` 时由路由异步块加载生成 JSON（`@/generated/help/*`）；数据为只读常量；不请求服务端、不写入 localStorage/sessionStorage/Cookie。
- 语言：`currentLang === 'zh-CN'` → 使用 `nav.zh-CN.json`、`docs.zh-CN.json`、`search.zh-CN.json`；`en-US` → 对应英文文件；`errors.json` 同时含 `messageZh/messageEn/meaningZh/meaningEn/...`，界面按当前语言选字段（`message` → `messageZh`/`messageEn`；`meaning`/`trigger`/`suggestion` 同理；`code/family/module/relatedInterfaces` 语言无关）。
- 切换语言保持当前帮助页面位置（文档 slug / 错误码 code / 搜索关键词），不重置到帮助首页；若目标语言缺该文档（构建已拦截）→ 提示并保留当前页/回退中文。
- 分类标题使用 `nav.<lang>.categories[].title`（构建期按语言生成）；不要在组件内硬编码分类中文/英文标题。
- 帮助数据按 `/help` 路由懒加载，不进入首屏主包；首屏主包仅增路由配置/图标映射/少量文案词条。

### 3.4 页面数据绑定与功能（对应 FR-13~16 / S-98-01~04）

| FR / 子模块 | 页面 / 组件（D4 已定布局，见各端 PageSpec） | 数据源 | 关键字段与行为 | 空态 / 错误 / 只读 |
|------------|------------------------|--------|---------------|-------------------|
| FR-13 帮助入口与帮助首页（S-98-01） | `/help` 帮助首页 | `meta.json`、`nav.<lang>.json`、既有 `versionGet({silent:true})` | 分类入口卡片（`nav.categories` 9 类，按 `order`）、搜索框、文档元信息（`meta.docCount`、各分类文档数可由 `nav` 计算、当前面板 `version`）；点击卡片进入分类/文档 | 数据加载失败 → 页面级错误态+重试；版本接口失败静默；未登录由路由守卫跳登录 |
| FR-14 帮助文档阅读（S-98-02） | 文档页（`/help/docs/:slug(.*)`，D4 已定） | `docs.<lang>.json`、`nav.<lang>.json` | 按 `slug` 取 `HelpDoc`：`title`/`summary`/`updated`、`html` 安全片段、`headings` 页内目录、`prev`/`next` 上下篇、`category` 对应分类导航高亮、`relatedErrorCodes` 快捷查看（D4 已定：精确码 → 错误码查询 `?code=`；码族 → `?family=` / `?keyword=`）；中英随 `currentLang`；只读 | `slug` 不存在 → 友好提示 + 返回帮助首页入口；渲染异常 → 错误边界降级；不显示编辑入口 |
| FR-15 帮助搜索（S-98-03） | 帮助搜索框 + 结果列表（`/help/search?q=`；首页 Hero 大搜索框 + 文档页 / 错误码查询顶部紧凑搜索框，D4 已定） | `search.<lang>.json` | 调用 `searchHelp(index, query)`（§3.5）；结果分组 / 高亮 / 跳转：`type='doc'` → 对应 slug 文档；`type='error'` → 错误码查询页 `?code=`；空关键词不检索；200ms 防抖（D4 已定） | 索引加载失败 → 提示重试；无结果 → 引导查看错误码大全 / 浏览分类；特殊字符安全转义；不记录搜索词 |
| FR-16 错误码查询（S-98-04） | 帮助页错误码查询视图（`/help/error-codes` + `?code=` 详情 NDrawer，D4 已定） | `errors.json` | `HELP_ERROR_FAMILY_ORDER` 分组；`family`/`module` 筛选 + 关键词（错误码精确 / 前缀优先，其次文案 / 释义 / 接口；分词 / 匹配边界见 §3.5）；条目详情展示 `code/family/module/message/meaning/trigger/suggestion/relatedInterfaces`（按语言选字段）+ 中英固定文案 `messageZh` + `messageEn` 同时展示（D4 已定）；直达 `?code=`（D4 已定）；筛选保留 `code`、关闭 Drawer 只移除 `code`、清空筛选不清 `code` | 无匹配 / 直达不存在 → 空态提示；筛选非法 → 忽略且不生效；只读无写入口 |

- **错误码双语展示**：固定文案同时存在 `messageZh` 与 `messageEn`；D4 已定：面板与官网条目详情均**同时展示** `messageZh` 与 `messageEn` 固定文案（中文 / English 两行），释义（含义 / 触发原因 / 处理建议）按当前语言取字段；不新增数据字段。
- **文档 HTML 渲染**：仅渲染 `HelpDoc.html`（构建期白名单产物），使用受控 `v-html` 容器（不加用户输入）；不得在运行时自行解析 Markdown；`headings` 目录锚点使用生成 `id`（`h-<n>`）；**外链由构建期统一加 `target="_blank"` 与 `rel="noopener noreferrer"`，点击不在同源内打开**；站内文档链接按目标语言路由前缀改写，由页面容器委托点击走 SPA 路由（D4 已定，与 guest PageSpec 4.2.2 / D4-G7 一致）。
- **搜索关键词展示**：高亮函数对 `title`/`summary`/`excerpt` 纯文本处理：先 `escapeHtml` 再按匹配片段包裹 `<mark>`；不得对 `HelpDoc.html` 做字符串替换高亮。

### 3.5 搜索与错误码查询前端契约（与官网同一算法）

**纯函数（`frontend/src/utils/helpSearch.ts`，无 DOM/无网络/无存储依赖；单测逐条覆盖）**：

```ts
export function searchHelp(index: HelpSearchIndex, query: string): HelpSearchResult[]
export function filterErrorCodes(catalog: HelpErrorCodeCatalog, filter: { family?: string; module?: string; keyword?: string }): HelpErrorCodeEntry[]
export function groupErrorCodes(catalog: HelpErrorCodeCatalog): Array<{ family: string; modules: Array<{ module: string; entries: HelpErrorCodeEntry[] }> }>
```

- **数量与归一化**：`query.trim()` 后压缩连续空白；空 → `[]`；超过 `HELP_SEARCH_MAX_QUERY_LENGTH=128` 截断；匹配时文本字段与词项统一 `toLowerCase()` 后比较（错误码另转 `toUpperCase()` 比较）；仅做 trim、空白压缩、长度截断，不做全半角 / 简繁转换 / 同义词 / 拼写纠错 / 词干还原。
- **分词与匹配边界（与 `api-help.md` §3.5、PRD FR-15 同一口径）**：
  - 词项切分：归一化后的查询按空白（一个或多个空格）切分为词项 `terms`；每个词项独立匹配；**同一记录须对每个词项至少命中一个匹配项（多词 AND）**才进入结果；空词项丢弃；单词查询时 AND 退化为单词匹配。
  - 中文词项（含 CJK 字符 `[\u3400-\u9FFF]`）：按**子串**匹配（大小写不敏感）；若词项按字符数 ≥2 且整体子串未命中，则切为相邻**二元组**（`term[i..i+2]`，去重；仅保留含至少一个 CJK 字符的二元组），字段包含任一该二元组即视为该字段命中（同一字段只计一次该字段对应分值，不按二元组个数累加）。
  - 英文 / 数字词项（不含 CJK 字符）：按**词边界**匹配——字段小写后需出现该词项，且词项前后相邻字符不得为 ASCII 字母或数字（等价正则 `(?<![a-z0-9])term(?![a-z0-9])`；空白、标点、`_`、`-`、路径分隔符等均视为边界）；不做英文子串匹配（如 `site` 不命中 `website`，`nginx` 命中 `nginx.conf`）。
  - 错误码匹配：每个词项 `toUpperCase()` 后与 `code` 比较（`code` 始终大写）——与 `code` 全等计「错误码精确」，为 `code` 前缀计「错误码前缀」；不要求该词项另命中文本字段。
  - 分值表的「精确 / 包含」均针对单个词项：标题精确 = 字段小写与词项小写全等；包含 = 按上述词项匹配规则命中该字段；每条记录取所有（词项 × 匹配项）中的**最高分**（不累加）；多词记录满足 AND 后按最高单项分计。
  - **同一测试向量（C-2）**：`scripts/help/__tests__/search-vectors.json` 维护 ≥10 组固定用例（中文子串、中文二元组、英文词边界、英文不匹配子串、错误码精确、错误码前缀、多词 AND、无结果、特殊字符、超长截断、大小写），面板 `frontend/src/utils/__tests__/helpSearch.test.ts` 与官网 `site/src/utils/__tests__/helpSearch.test.ts` 各自读取同一文件断言输出顺序 / 分数 / 截断完全一致。
- **分值**（同一记录取最高分，不累加）：错误码精确 1000；错误码前缀 800；文档标题精确 600；文档标题包含 400；错误码 `message` 包含 200；文档 `summary` 包含 150；文档 `headings` 包含 120；错误码 `interfaces` 包含 100；错误码 `meaning` 包含 80；错误码 `trigger` 包含 60；错误码 `suggestion` 包含 50；文档 `text` 包含 20。
- **排序与上限**：`score` 降序 → 类型（`error` 先于 `doc`）→ `title`/`code` 字典序升序；截断 `HELP_SEARCH_RESULT_LIMIT=50`。
- **结果形状**：`HelpSearchResult`（§5）；错误码 `title = code + ' ' + message`，`excerpt` 取命中的 `meaning`/`trigger`/`message` 片段；文档 `excerpt` 取首个命中位置（按命中词项或二元组的首个匹配下标）上下文约 40 字纯文本。
- **错误码筛选**：`filterErrorCodes` 关键词按上述归一化与分词 / 匹配边界规则，在 `code` / `message` / `meaning` / `trigger` / `suggestion` / `interfaces` 上判定——**文本字段双语同查**：`message` / `meaning` / `trigger` / `suggestion` 各自同时匹配 `messageZh`+`messageEn`、`meaningZh`+`meaningEn`、`triggerZh`+`triggerEn`、`suggestionZh`+`suggestionEn`（不区分当前界面语言，中文或英文关键词命中同一记录）；词项大写与 `code` 全等或为前缀即命中该字段（不要求另命中文本字段）；多词 AND；`family` / `module` 精确匹配；结果按目录 `order` 升序；`filterErrorCodes(catalog, {})` 返回全部；`groupErrorCodes` 分组顺序=`HELP_ERROR_FAMILY_ORDER`，组内 `module` 字典序、条目 `order` 升序。
- **错误码直达**：以 `code` 精确（大小写不敏感）定位条目；不存在 → 调用方展示空态（函数返回 `undefined`/空数组，不抛异常）。
- **禁止**：任何 `console.log` 记录搜索词、任何上报、任何 localStorage 存储搜索历史（页面内临时输入态可保留于组件内存与 URL query，不得持久化）。

### 3.6 面板错误处理 / 空态 / 权限边界

| 场景 | 处理 |
|------|------|
| 未登录访问 `/help` | 既有路由守卫跳转 `/login`（`AUTH_001/002` 既有语义）；不留存储 |
| 会话过期（页面停留） | 不调用受保护接口（帮助数据本地）；后续操作/刷新时既有全局拦截器/守卫跳登录；帮助页不主动轮询 |
| 生成数据模块加载异常（异常构建） | 页面级错误态 + 重试按钮；不白屏；不虚构内容 |
| 文档 slug 不存在 / 错误码直达不存在 | 友好提示 + 返回帮助首页/错误码列表入口；不显示 500/空白 |
| 目标语言文档缺失（构建已拦截） | 提示该语言内容暂缺并回退中文；保留导航 |
| 搜索空查询 / 无结果 / 特殊字符 | 空查询不检索展示引导；无结果展示查看错误码大全/浏览分类引导；特殊字符转义处理（不执行 HTML） |
| 复制代码块失败 | 选中文本并提示手动复制 |
| 任意写操作请求 | 无此类接口/入口（只读）；不新增权限键；不写审计 |

## 4. 官网静态站前端契约

### 4.1 工程与构建

| 项 | 契约 |
|----|------|
| 目录 | `site/`（独立 Vue3 + Vite + TypeScript + pnpm 工程；`site/package.json`、`site/pnpm-lock.yaml`、`site/vite.config.ts`、`site/index.html`、`site/src/`、`site/public/`、`site/dist/`）；**v1.1 新增**：`site/README.md`（部署文档）、`site/public/_headers`（安全响应头与缓存策略） |
| 依赖 | `vue`（3.x）、`vue-router`（4.x）、`lucide-vue-next`（仅图标，具名按需导入）；devDeps：`vite`、`@vitejs/plugin-vue`、`typescript`、`vue-tsc`、`vitest`；**不引入** React / MUI / 重型 UI 库 / 外部字体 / 图标字体 / 第三方文档平台运行时 |
| scripts | `"dev": "node ../scripts/help/cli.mjs build --target site && vite"`；`"build": "node ../scripts/help/cli.mjs build --target site && vue-tsc --noEmit && vite build"`；`"typecheck": "node ../scripts/help/cli.mjs build --target site && vue-tsc --noEmit"`；`"test": "vitest run"`（`build` 前先生成/校验帮助数据；校验失败即非 0 退出，不产半成品）；v1.1 上述脚本不变；本地预览命令 `pnpm exec vite preview` 写入 `site/README.md`（不新增 package.json 脚本） |
| Vite 配置 | `base: process.env.SITE_BASE` 未设置时 `'/'`（构建期环境变量，非运行时配置）；`build.outDir: 'dist'`；构建后生成 `site/dist/404.html`（`index.html` 副本，供无重写静态托管回退）；静态资源全部本地（无外部 URL）；`site/public/**` 原样复制到 `site/dist/`（含 `favicon.svg`、`logo.svg` 与 v1.1 新增 `_headers`） |
| 产出 | `site/dist/`（纯静态文件，含 `index.html`、`404.html`、`_headers`、`favicon.svg`、`logo.svg`、`assets/*`；不入库）；**2027-01-02 起由 GitHub Actions `deploy-site` 自动部署到 Cloudflare Pages 项目 `dougong`（生产分支 `main`）；首次上线由主会话门控后本机 wrangler 执行（§4.9 / api-help §3.7）** |
| 路由基址 | `createWebHistory(import.meta.env.BASE_URL)`；所有站内绝对路径用 `import.meta.env.BASE_URL` 拼接（`SITE_BASE` 子路径部署可用）；静态托管需支持 history 重写或 `404.html` 回退；**v1.1：正式上线使用默认 `SITE_BASE=/` 与根域名（不设子路径）** |
| 数据导入 | `site/src/generated/help/*.json` 由构建脚本生成（不入库）；`site/src/data/help.ts` 统一导入/导出类型化数据；组件不直接读文件系统、不 fetch；v1.1 生成数据字段零变更，**无新增 TS 类型/数据字段** |
| 部署目标（v1.1） | Cloudflare Pages 项目 `dougong`（生产分支 `main`，纯静态托管、无 Functions/Workers）；默认域名 `https://dougong.pages.dev`；自定义域名 `https://dougong.tonyxyz.com`（CNAME → `dougong.pages.dev`，Cloudflare 代理与自动 HTTPS） |
| 部署流水线（v1.1） | `.github/workflows/deploy-site.yml`（`deploy-site`）：push main 路径过滤 9 项（含 `.github/workflows/release.yml`）+ `workflow_dispatch`；`permissions: contents: read`；`concurrency: deploy-site` cancel-in-progress；Node 22 + pnpm 构建 `site`；`cloudflare/wrangler-action@v3` 部署 `site/dist --project-name=dougong --branch=main`；未配置 `CLOUDFLARE_API_TOKEN` 只构建跳过部署并提示；部署 job 不重复跑 site vitest（既有 `ci.yml` site job 不变）；详见 api-help §3.7.2 与 §4.9.2 |
| 安全响应头与缓存（v1.1） | 新增 `site/public/_headers`（随构建复制到 `site/dist/_headers`，仅 Cloudflare Pages 生效）：`X-Content-Type-Options: nosniff`、`X-Frame-Options: DENY`、`Referrer-Policy: strict-origin-when-cross-origin`、`Permissions-Policy: camera=(), microphone=(), geolocation=()`；`/assets/*` immutable 1 年；`/`、`/index.html`、`/404.html` 不缓存复用（`max-age=0, must-revalidate`）；不设置 CSP；不引用外链；详见 §4.9.3 |

### 4.2 路由契约

| 语言 | 路由（path） | 页面（D4 已定布局，见 guest PageSpec） | 数据源 | 说明 |
|------|-------------|------------------|--------|------|
| 中文（默认） | `/` | 官网首页 | `meta`、`nav.zh-CN`、`versions`、`download-guide` | Hero/安装命令/功能卡片/文档入口/搜索框；**不展示错误码列表** |
| 中文 | `/docs` | 文档站首页（分类总览，不重定向；D4 已定） | `nav.zh-CN` | 分类 / 文档入口；侧栏布局 |
| 中文 | `/docs/:slug` | 文档详情页（含参考/指南/更新日志/迁移指南等分类） | `nav.zh-CN`、`docs.zh-CN`、`versions`（更新日志） | `slug` 含路径（如 `modules/account-auth`）；不存在 → 404 页面 |
| 中文 | `/docs/error-codes` | 错误码大全页 | `errors` | 与文档 slug 路由优先级：`error-codes` 固定页优先（路由顺序/匹配规则） |
| 中文 | `/download` | 下载与版本页 | `versions`、`download-guide`、`nav.zh-CN`（或文案） | 版本列表/安装升级/校验签名 |
| 英文 | `/en`、`/en/docs`、`/en/docs/:slug`、`/en/docs/error-codes`、`/en/download` | 对应英文页面 | 对应 `*.en-US.json` + 双语共享 `errors`/`versions`/`download-guide` 按语言字段 | 规则同上；`<html lang="en">` |
| 其他 | 未知路径 / 未知语言前缀 | 404 页面（含返回首页/文档入口，文案 D4） | — | 不白屏；history 模式由托管方重写或 `404.html` 兜底 |

- 路由 meta 标注 `lang: 'zh-CN' | 'en-US'`；文档页从 `docs.<lang>` 读取；`/docs/error-codes` 与 `/docs/:slug` 的匹配顺序必须保证固定页优先；文档 slug 列表来自生成 `nav`（构建期已校验）。
- `<html lang>` 与 `document.title` 随路由/语言更新（`title` 来自文档/页面 UI 字典；不引入 SSR/预渲染）。
- 语言切换：生成对应目标路由（保持等价页面：文档 slug、错误码页、下载页、首页），不丢当前页面；同页内 `zh-CN` ↔ `en-US` 切换由构建生成的 `docs.en-US.json` 提供对应内容（slug 相同）。
- 静态站无登录、无会话、无写表单；任何页面不发起帮助相关 XHR/fetch。

### 4.3 页面数据绑定（对应 FR-17~28 / S-99~S-102）

| FR / 子模块 | 页面 / 区域 | 数据源 | 关键字段与行为 | 空态 / 错误 |
|------------|------------|--------|---------------|------------|
| FR-17 官网导航与页脚（S-99-01） | 全站顶栏/页脚 | 站点 UI 字典、logo 资产、`nav.<lang>` 分类入口 | 顶栏：真实斗拱 logo（32px）+ 品牌名 + 首页/文档/下载导航 + 语言切换 + 主题切换；页脚：文档、下载、GitHub 仓库、许可证链接；响应式 860/520（折叠菜单/抽屉）；键盘可达 + 可见焦点；当前路由高亮；外链 `rel="noopener noreferrer"` | 资源加载失败回退占位/文本；未知路由 → 404；外链白名单由构建校验 |
| FR-18 浅色与深色主题（S-99-02） | 全站主题 | `localStorage['dougong-site-theme']`、`prefers-color-scheme`、`data-theme` | 主题三态 `system/light/dark`（缺省 `system`）；首屏内联脚本无闪烁（§4.4）；Material 3 浅/深令牌（D1 AA 附录E）；切换持久化 + 立即应用；`system` 跟随 `matchMedia` 变化；深色 logo 深色块转浅色；不写服务端 | localStorage/值非法 → 回落 `system`；无 matchMedia → 默认浅色；内联脚本失败 → 默认浅色渲染 |
| FR-19 中英双语切换（S-99-03） | 全站语言 | UI 字典 `zh-CN.json`/`en-US.json`、`docs.<lang>`、URL 前缀 | 中文 `/`、英文 `/en/`；切换保持等价页面位置；`<html lang>`/`document.title` 更新；导航/搜索/错误码/下载页均双语 | 目标语言文档缺失（构建已拦截）→ 提示并保留当前页/回退中文；字典缺键构建失败 |
| FR-20 首页 Hero 与安装命令（S-100-01） | `/` Hero | `download-guide`、`versions.latest`、UI 字典 | 品牌标语/简介、`installCommand` 代码块 + 复制按钮、最新版本入口（`versions.latest`）、校验说明入口；≤860px 单列 | 版本数据缺失（构建已拦截）→ 不渲染版本入口；剪贴板不可用 → 选中文本+手动复制提示 |
| FR-21 功能卡片与文档入口（S-100-02） | `/` 功能卡片与文档入口、搜索框 | UI 字典/功能卡片文案、`nav.<lang>.categories` | 已发布功能卡片网格；9 类文档入口卡片（`nav.categories` → 路由映射）；搜索框提交跳转文档站搜索；**不展示错误码列表**；响应式网格（>860 三列 / 520–860 两列 / ≤520 单列） | 空搜索不跳转，聚焦输入并提示「输入关键词后再搜索。」（D4 已定）；分类缺失由构建校验拦截 |
| FR-22 文档分类导航与文档页（S-101-01） | `/docs...` 文档站 | `nav.<lang>`、`docs.<lang>` | 侧栏分类/目录（按 `order`）、文档标题/摘要/`updated`/`html`/`headings`、面包屑、上一篇/下一篇、页内目录（≥960px）、≤860px 侧栏抽屉；引用 `versions` 数据渲染更新日志页 | slug 不存在 → 404 + 文档首页入口；渲染异常 → 错误边界；`html` 仅构建安全片段 |
| FR-23 文档全文搜索（S-101-02） | 文档站搜索（首页搜索框跳转） | `search.<lang>` | `searchHelp(index, query)`（同 §3.5）；结果分组 / 高亮 / 跳转（文档页或错误码大全）；关键词由 `/docs?q=<keyword>`（en `/en/docs?q=`）承载（D4 已定）；输入 200ms 防抖 + `router.replace` | 索引加载失败提示重试；空查询提示；无结果引导；不记录搜索词 |
| FR-24 错误码大全页（S-101-03） | `/docs/error-codes` | `errors` | 全量目录（`family`/`module` 分组顺序 + `order`）；筛选/搜索；条目详情双语字段；直达链接 `/docs/error-codes#<code>`（en `/en/docs/error-codes#<code>`，D4 已定）；筛选保留当前 hash、无效 `#code` 提示条不自动清除 hash；直达码不存在 → 空态 | 目录加载失败 → 错误提示重试；筛选无结果 → 空态；构建已校验数据完整 |
| FR-25 参考、指南与更新日志页面（S-101-04） | `/docs/*` 各分类文档 + 更新日志 | `docs.<lang>`、`versions` | CLI/配置参考、FAQ/排障、安全与权限、迁移指南等走统一文档页；更新日志页按 `versions.releases` 倒序展示版本号/日期/`notes`（当前语言安全 HTML）/`releaseUrl` | 文档缺失/摘要缺失由构建校验拦截；slug 不存在 → 404 |
| FR-26 版本列表与发布说明（S-102-01） | `/download` 版本区 | `versions` | 倒序、`latest` 置顶/高亮；版本号/日期/说明摘要与展开（`summary`/`summaryEn` + `notes`/`notesEn`）；Release 与 6 个产物链接；外链新窗口 `noopener noreferrer`；首屏最近 5 个可展开全部（D4 已定） | 版本为空（构建拦截）→ 不编造；链接缺失（构建拦截）→ 不渲染断链 |
| FR-27 安装与升级命令（S-102-02） | `/download` 安装升级区 | `download-guide` | `installCommand`、`upgradeCommand`、`upgradeNote`、`mirrorExamples[]`、`requirements`、`afterInstall`（按语言取 `zh`/`en`）；代码块复制；命令与源文档一致 | 复制失败 → 手动复制提示；不得出现真实服务器信息；长命令横向滚动 |
| FR-28 校验与签名说明（S-102-03） | `/download` 校验区 | `download-guide.verification` | `summary`、`identity`、`issuer`、`steps[]`、`skipEnv`、`skipNote`、`manualCommands[]`（按语言取）；代码块复制；不虚构哈希/产物名 | 源信息不一致由构建校验拦截；长命令横向滚动 |

### 4.4 主题契约（`help_site_theme`）

- **存储**：`localStorage` 键 `dougong-site-theme`，值 ∈ `help_site_theme`（`system` / `light` / `dark`），缺省/非法值按 `system` 处理；仅本机、不写服务端/账号偏好、不跨设备同步。
- **解析**：`system` → `window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'`；`light`/`dark` 直接使用；解析结果写入 `document.documentElement.dataset.theme = 'light' | 'dark'` 与 `document.documentElement.style.colorScheme = resolved`。
- **无闪烁首屏**：`site/index.html` `<head>` 内联同步脚本（在样式与主脚本之前执行）按上述规则计算并设置 `data-theme`/`color-scheme`；`try/catch` 包裹 localStorage 访问，异常回落 `system`；`<meta name="color-scheme" content="light dark">`；CSS 令牌以 `[data-theme="dark"]` 覆盖（令牌见 D1 AA 附录E：M3 色彩角色浅/深、字体阶梯、形状、间距、高度、组件口径）。
- **切换**：用户切换写入 localStorage（`light`/`dark`/`system`）并立即应用；提供恢复 `system` 的入口（D4 已定：三态下拉菜单：跟随系统 / 浅色 / 深色）；切换不触发页面刷新、不请求外部资源。
- **跟随系统**：仅当存储值为 `system` 时监听 `matchMedia('(prefers-color-scheme: dark)')` 的 `change` 事件并更新；手动 `light`/`dark` 不受系统变化影响。
- **深色 logo**：真实斗拱 logo（同源拷贝 `site/public/favicon.svg`）在深色模式下深色块转浅色以保证对比；允许站点侧用 `data-theme="dark"` CSS 规则覆盖填充色/滤镜，不自造图形、不改源文件语义。
- **降级**：无 `matchMedia` → 解析为 `light`；localStorage 不可用 → 主题仅当前会话内存态（默认 `system`）；内联脚本异常 → 默认浅色渲染，页面可用。

### 4.5 双语契约

| 项 | 契约 |
|----|------|
| UI 字典文件 | `site/src/i18n/zh-CN.json`、`site/src/i18n/en-US.json`（UTF-8 JSON、扁平语义化键；值字符串可含 `{name}` 占位符）；`site/src/i18n/index.ts` 导出 `t(key, params?)`、`currentSiteLang` 等；组件只通过字典取 UI 文案 |
| 字典校验 | 构建/CI 校验：两文件键集完全一致、值非空、占位符集合一致、无遗留占位；缺失/多余即失败（不静默回落） |
| 文档/错误码数据 | 文档正文与错误码释义来自 `docs.<lang>.json` / `nav.<lang>.json` / `search.<lang>.json`（按语言）；`errors.json`/`versions`/`download-guide` 含双语字段，页面按语言取；**不写入 UI 字典** |
| 路由与切换 | 中文默认 `/`、英文前缀 `/en/`；切换语言生成目标语言等价路由（同 slug/同错误码页/同下载页/同首页）；不重新加载页面；切换保留等价页面位置（同 slug / query / hash） |
| 页面语言属性 | `<html lang>`（`zh-CN` / `en`）与 `document.title` 随语言/路由更新；导航/搜索/错误码/下载页均双语 |
| 新增语言 | 不做（仅中英；OUT）；字典/数据类型以 `HelpLang` 两值为限 |

### 4.6 搜索与错误码大全页交互契约

- 搜索：与 §3.5 相同的 `searchHelp(index, query)` 纯函数与分词 / 匹配边界 / 分值 / 排序 / 上限（`HELP_SEARCH_MAX_QUERY_LENGTH=128`、`HELP_SEARCH_RESULT_LIMIT=50`）；索引取 `search.<lang>.json`；关键词由查询参数承载：`/docs?q=<keyword>`（en `/en/docs?q=`），输入 200ms 防抖后 `router.replace` 同步，Enter 立即；结果跳转：文档 → 当前语言文档路由（`/docs/<slug>` 或 `/en/docs/<slug>`）；错误码 → `/docs/error-codes#<code>`（en `/en/docs/error-codes#<code>`）；首页/文档站搜索框共用同一搜索页面/组件；搜索结果关键词不写入 localStorage / sessionStorage / Cookie；URL 查询参数可分享、可后退；不记录搜索词。
- 错误码大全页：数据 `errors.json`；分组顺序 `HELP_ERROR_FAMILY_ORDER`、条目 `order`；筛选 / 关键词规则同 §3.5 `filterErrorCodes`；筛选条件由 query `family` / `module` / `keyword` 承载（en 同规则），**筛选变化经 `router.replace` 同步并保留当前有效 hash 不变**；直达链接固定为 `/docs/error-codes#<code>`（大小写不敏感；en `/en/docs/error-codes#<code>`）→ 自动展开并滚动到该条目；**进入页面读到无效 `#code` 时在列表顶部显示可关闭提示条且不自动清除 hash（提示条关闭后筛选与列表保留）**；**新点击条目（展开 / 收起）不修改 hash，仅条目「复制链接」生成含 `#<code>` 的完整 URL（不强制跳转、不改地址栏）**；直达码不存在 → 空态提示（不报错）；中英固定文案 `messageZh` + `messageEn` 同时展示，释义按当前语言字段展示。
- 面板错误码查询同口径：`/help/error-codes?code=<CODE>` 驱动详情 NDrawer；筛选 `family` / `module` / `keyword` 变化经 `router.replace` 同步并**保留 `code` 不变**（Drawer 继续显示该错误码）；关闭 Drawer 只移除 `code`；点「清空筛选」只移除 `family` / `module` / `keyword`，不清 `code`；非法筛选值忽略且不生效。
- 面板与官网对同一 `query` + 同语言索引必须返回一致结果顺序（同一算法；两端单测读取同一 `scripts/help/__tests__/search-vectors.json` 测试向量断言一致，C-2）。

### 4.7 图标、Logo、字体、响应式与无障碍契约

| 项 | 契约 |
|----|------|
| 图标 | `lucide-vue-next` 具名按需导入（只使用安装版本真实导出名；由 `vue-tsc` 编译期校验；禁止 `chart` / `alert` 等不存在的历史旧名；不预列未核对图标清单，代码阶段按安装版本真实导出名逐个核对；D4 已定额，语义清单见 guest PageSpec 4.1.1 / 4.7）；不使用图标字体/CDN；图标容器统一 `display:inline-flex; align-items:center; justify-content:center; flex:none` 与固定尺寸，避免通用后代选择器（如 `.m3-doc span`）覆盖导致错位；与文字用 flex `gap` 对齐 |
| 真实 logo | 源 `frontend/public/favicon.svg` / `docs/assets/logo.svg` 同源拷贝至 `site/public/`（`favicon.svg` 兼作 favicon）；不自造图形；深色模式深色块转浅色（§4.4）；顶栏 logo 32px、Hero / 页脚按 D4 视觉规格（见 guest PageSpec 与 AA 附录E） |
| 字体 | 与面板 `frontend/src/theme.ts` 同源字体栈（自托管同源子集或系统回退）；等宽栈用于代码/命令/错误码；不引入外部字体/CDN；代码块/命令横向滚动不折行 |
| 响应式 | 断点 860px / 520px；内容最大宽 1200px；文档侧栏 280px（≤860px 折叠抽屉）；页内目录 220px（≥960px 显示）；卡片网格 >860 三列 / 520–860 两列 / ≤520 单列 |
| 无障碍 | 键盘可达、可见焦点（`focus-visible`）、语义化标题与 landmark、外链新窗口提示（D4 已定：视觉 / 读屏「在新窗口打开」）、颜色对比满足 M3 浅/深可读性、尊重 `prefers-reduced-motion`；图片/logo 有 `alt`；图标装饰性 `aria-hidden` |

### 4.8 错误 / 空态 / 降级（官网）

| 场景 | 处理 |
|------|------|
| 数据文件加载失败 | 页面级错误态 + 重试；不白屏、不虚构内容 |
| 文档 slug 不存在 / 未知路由 | 404 页面（返回首页/文档入口）；语言前缀未知 → 中文 404（不自动重定向） |
| 目标语言文档缺失（构建已拦截） | 提示并保留当前页/回退中文数据；不白屏 |
| 搜索索引加载失败 / 空查询 / 无结果 / 特殊字符 | 失败提示重试；空查询提示输入；无结果引导（错误码大全/分类）；特殊字符安全转义/截断；不记录 |
| 错误码直达码不存在 / 筛选无结果 | 空态提示；不报错；筛选非法回退全部 |
| 主题 localStorage 不可用/非法/无 matchMedia | 回落 `system`/`light`；不抛错；内联脚本异常按默认浅色 |
| 复制按钮失败 | 选中文本并提示手动复制 |
| 外链目标/图标/字体/logo 资源缺失 | 文本/占位/系统字体回退不破版；构建已确保本地资源存在；外链白名单由构建校验 |
| 静态托管刷新 404 / 子路径 | 托管方重写或 `404.html` 回退；`SITE_BASE` 正确（资源路径含 base） |
| 用户尝试写操作/登录/表单 | 无此类页面/入口（OUT）；无登录/无表单 |

### 4.9 部署与上线契约（2027-01-02 增量，v1.1）

> **2027-01-02 用户批注修正**：自动部署改为 **Cloudflare Pages Git 集成**（Cloudflare 侧自动构建部署，无 GitHub Actions 工作流、无仓库 Secrets）；§4.9.2 已重写，其余章节旧 `deploy-site`/Secrets 表述以 §4.9.2 为准；官网视觉同步改为「青墨」设计系统（§4.9.3 视觉系统行）。

> 与 `api-help.md` v1.1 §3.7 同步；官网静态站前端与构建侧的上线约定。**不新增页面/路由/组件/生成数据字段**；`site/src/**` 页面代码仅在有上线必需调整时变更（本轮不新增 canonical/OG 注入逻辑、不改主题/双语/路由行为）。

#### 4.9.1 托管目标与域名

| 项 | 契约 |
|----|------|
| 托管项目 | Cloudflare Pages 项目 `dougong`（生产分支 `main`）；纯静态托管 `site/dist`（无 Functions / Workers / 后端服务） |
| 公开地址 | 自定义域名 `https://dougong.tonyxyz.com/`；默认域名 `https://dougong.pages.dev/` 并存 |
| 域名接入 | `dougong.tonyxyz.com` CNAME → `dougong.pages.dev`，Cloudflare 代理与自动 HTTPS 证书；优先 wrangler / 等效 API 自动绑定，需手工 CNAME 时记录步骤并核对验证状态；不迁移其他域名 DNS、不改其他 Cloudflare Pages 项目 |
| 首次上线 | 主会话门控后用本机已登录 wrangler 创建/确认项目、首次部署 `site/dist`（`wrangler pages deploy site/dist --project-name=dougong --branch=main`，命令形式以本机 wrangler 帮助为准）、绑定自定义域名并线上核验（§4.9.5）；账号/凭据不入库、不入文档/报告 |

#### 4.9.2 自动部署（Cloudflare Pages Git 集成；2027-01-02 批注修正）

| 项 | 契约 |
|----|------|
| 集成方式 | Cloudflare Pages 项目 `dougong` 的 Git 集成（Cloudflare 侧自动构建部署）；仓库无 `.github/workflows/deploy-site.yml`、无 GitHub Secrets；不需要 `CLOUDFLARE_API_TOKEN` / `CLOUDFLARE_ACCOUNT_ID` |
| 仓库与分支 | GitHub `xyztony999/dougong`，生产分支 `main`；预览部署关闭（`preview_deployment_setting: none`）；仅 main 推送触发生产部署 |
| 触发与构建 | 每次 push `main` 自动触发；Cloudflare Pages 构建配置：Root directory `site`（v2 root directory 策略，仓库根无 package.json）、Build command `pnpm install --frozen-lockfile && pnpm run build`、Build output directory `dist`（相对 `site`）、Build caching 开启、环境变量 `NODE_VERSION=22` 与 `PNPM_VERSION=12.30.1`（明文构建变量，非凭据）；构建内部执行帮助数据生成/校验 → `vue-tsc --noEmit` → `vite build`，产出 `site/dist` 含 `404.html`、`_headers`、`_redirects` |
| 测试口径 | 仓库 `.github/workflows/ci.yml` 的 `site` job 保持 `pnpm run build` + `pnpm exec vitest run`（不依赖部署平台）；Cloudflare 构建日志用于排错 |
| 与面板/前端关系 | 部署只操作 `site/dist` 与 Cloudflare Pages；不改 `frontend/`、`backend/` 构建与运行；`site/dist` 不入库；`.gitignore` 保留 `.wrangler/`；本机 wrangler 在仓库外临时目录执行 |

#### 4.9.3 站点必要调整与 `_headers`

| 项 | 契约 |
|----|------|
| 404 / SPA 回退 | 沿用 `site/vite.config.ts` 既有 `copy404Plugin`：构建后 `site/dist/404.html` = `index.html` 副本（必须存在且与 `index.html` 内容一致）；新增 `site/public/_redirects`（Vite 复制到 `site/dist/_redirects`）：已知 SPA 深链（`/docs`、`/docs/`、`/docs/*`、`/download`、`/download/`、`/en`、`/en/`、`/en/docs`、`/en/docs/`、`/en/docs/*`、`/en/download`、`/en/download/`）内部改写为 `/ 200`（HTTP 200 返回 SPA 壳，由前端路由渲染）；未知路径不匹配规则，Cloudflare Pages 返回 HTTP 404 状态并渲染 `404.html` 站点 NotFound（上线实测确认）；不改前端路由 |
| 安全响应头与缓存文件 | 新增 `site/public/_headers`（Vite 原样复制到 `site/dist/_headers`；仅 Cloudflare Pages 生效，本地 `vite dev` / `vite preview` 不生效）；内容与规则同 `api-help.md` §3.7.4：`/*` 四个安全头（`X-Content-Type-Options: nosniff`、`X-Frame-Options: DENY`、`Referrer-Policy: strict-origin-when-cross-origin`、`Permissions-Policy: camera=(), microphone=(), geolocation=()`）；`/assets/*` 缓存 `Cache-Control: public, max-age=31536000, immutable`；`/`、`/index.html`、`/404.html` 缓存 `Cache-Control: public, max-age=0, must-revalidate`；文件无外链；不设置 CSP |
| canonical / OG 元信息 | **本轮不新增**（设计定稿）：SPA 单一 `site/index.html` 无法为多路由提供正确 canonical，且不属上线必需调整；现有 `<title>`、`<meta name="description">`、`<meta name="color-scheme">`、favicon、`<html lang>` 与 `<head>` 内联主题脚本保持不变；不新增外链资源 |
| 基线 | 站点路由（§4.2）、主题三态（§4.4）、双语（§4.5）、搜索/错误码（§4.6）、图标/logo/字体/响应式/无障碍（§4.7）与既有 site vitest 4 文件 32 用例保持不变；不新增页面、不改内容/视觉；正式上线 `SITE_BASE=/`；2027-01-02 视觉改版（用户要求）：官网采用「青墨」设计系统（tokens.css：冷灰青纸/墨青/朱砂 + 衬线标题 + 无衬线正文；首页 `DougongPlate.vue` 内联 SVG 斗拱图纸；目录/特性用细分隔线扁平布局）；仍无外部字体/外链/遥测，三主题/中英双语不变 |
| 自定义域名零外呼 | 自定义域名所在 Cloudflare 区域 Web Analytics / RUM 自动注入须以主机级 `disable_rum` Configuration Rule 排除 `dougong.tonyxyz.com`（见 api-help.md §3.7.4）；2027-01-02 上线核验已配置（V-11 零外链） |
| 视觉系统（2027-01-02 改版） | 设计令牌 `site/src/styles/tokens.css`（浅/深两套：`--md-*` + `--site-*`）；色板来源真实 logo 朱砂 `#D9482B` 与墨青 `#2E3742`，主色墨青、朱砂仅小面积强调；标题系统衬线、正文系统无衬线；代码块统一深色终端底；`DougongPlate.vue` 为纯内联 SVG；不加载外部字体/图片/脚本 |

#### 4.9.4 部署文档、官网入口与文档同步

| 项 | 契约 |
|----|------|
| `site/README.md`（新增） | 必需章节：站点结构；视觉系统「青墨」；本地开发/构建/预览命令（`cd site && pnpm install --frozen-lockfile`、`pnpm run dev`、`pnpm run build`、`pnpm run typecheck`、`pnpm test`、预览 `pnpm exec vite preview`）；Cloudflare Pages 项目 `dougong` 与域名 `dougong.tonyxyz.com` / `dougong.pages.dev`；Cloudflare Pages Git 集成自动部署与构建配置（root dir / build command / output dir / `NODE_VERSION=22` / `PNPM_VERSION=12.30.1`，无 GitHub Actions / Secrets）；SPA 深链 `_redirects`、`_headers` 与 RUM 排除说明；安全纪律（不提交账号/Token/wrangler 状态） |
| `README.md`（项目根） | 仅追加官网入口链接 `https://dougong.tonyxyz.com`（不改写其他内容；不改变 `download-guide.json` 的 `installCommand` 逐字校验） |
| `docs/help` 中英成对同步 | 必改：`docs/help/zh/modules/help.md` + `docs/help/en/modules/help.md`（补官网正式上线地址 `https://dougong.tonyxyz.com`、默认域名 `https://dougong.pages.dev`，替换「子路径部署」表述）；`docs/help/zh/faq/common.md` + `docs/help/en/faq/common.md`（FAQ 补官网正式上线地址）；`updated: 2027-01-02`；其他 docs/help 文档与历史 changelog 摘要不改；不得出现禁用词（待定/占位/草稿/未发布等） |
| `scripts/help` 白名单同步 | `scripts/help/lib/constants.mjs` 新增 `HELP_SITE_OFFICIAL_HOSTS` 等官方站点主机常量并接入 `isAllowedExternalUrl` / `isAllowedHostForText`（仅 https + 主机精确匹配）；测试补放行/拒绝用例（`api-help.md` §3.6.2）；`make help-check` / `cli verify` 通过 |
| 不改动 | 不改 `docs/RELEASING.md`；不写 v0.8.4 发布说明；不改版本号；不自动 commit/push/发版 |

#### 4.9.5 上线核验（站点侧必核项）

| # | 核验项 | 通过标准 |
|---|--------|---------|
| V-01 | 中文首页 | `https://dougong.tonyxyz.com/` 可访问，标题/主题/导航正常 |
| V-02 | 英文首页 | `https://dougong.tonyxyz.com/en/` 可访问且内容/`html lang` 正确 |
| V-03 | 文档页 | `/docs` 与 `/docs/modules/help`（或等价 slug）可访问并渲染正文/导航 |
| V-04 | 下载/版本页 | `/download` 版本列表与安装/校验区块正常 |
| V-05 | 错误码大全页 | `/docs/error-codes` 目录与条目正常 |
| V-06 | 搜索 | 文档与错误码搜索可用（关键词经查询参数承载） |
| V-07 | 未知路径 404 | 未知路径返回 HTTP 404 状态并渲染站点 NotFound 页面（不白屏） |
| V-08 | HTTPS | 证书有效（自动签发/续期由 Cloudflare 管理）；无混合内容 |
| V-09 | 默认域名 | `https://dougong.pages.dev/` 可访问 |
| V-10 | 控制台 | 零控制台错误 |
| V-11 | 外链请求 | 零意外外链请求（仅本地资源） |
| V-12 | 主题与双语 | 三主题（跟随系统 / 浅色 / 深色）与中英切换可用（至少冒烟） |
| 记录 | 记录格式 | 只写公开域名、逐项通过/失败、验证方式与时间；**不写账号 ID/Token/OAuth 凭证/wrangler 配置/真实服务器信息**；记录在 Gate 报告 / INDEX；失败项阻断上线结论并修复复验，不臆造通过 |

#### 4.9.6 降级与边界

| 场景 | 处理 |
|------|------|
| 未配置 `CLOUDFLARE_API_TOKEN` | 构建照常、跳过部署、打印固定提示（指向 `site/README.md`）；`main` 不变红 |
| `CLOUDFLARE_API_TOKEN` 已配置但 `CLOUDFLARE_ACCOUNT_ID` 缺失/凭证无效 | 部署步骤失败并提示检查 Secrets（不回显值），线上保留既有版本；补齐后重跑/`workflow_dispatch` |
| 站点构建失败（校验 / `vue-tsc` / 打包） | 不执行部署，流水线失败，线上保留既有版本 |
| 并发 push / 手动触发 | `concurrency: deploy-site` + `cancel-in-progress: true` 取消旧运行，只保留最新 |
| `_headers` 语法错误或引入外链 | 按 Cloudflare Pages 静态头规则校验并修正；不引入外链资源；构建/上线复验 |
| 未知路径未返回 404 状态 / NotFound 未渲染 | 记录实测并回 D3/D4 调整后复验，不臆造通过 |
| 部署影响面板/前端 | 不涉及：部署只操作 `site/dist` 与 Cloudflare Pages，不改面板二进制/服务/数据，不改 `frontend` 构建 |
| 凭证/账号信息误入文件 | ER-05 红线：阻断、清理并按需轮换；`.gitignore` 已忽略 `.wrangler/`；文档与报告只写公开域名与变量名 |

## 5. 共享生成数据类型（TS）

> 与 `api-help.md` §3.5 完全一致的权威类型；两端各自维护同形类型文件（面板 `frontend/src/types/help.ts`、官网 `site/src/types/help.ts`），如生成器新增字段需同步两者与本文/`api-help.md`。

```ts
export type HelpLang = 'zh-CN' | 'en-US'
export type HelpDocCategory =
  | 'quick_start' | 'module_manual' | 'reference' | 'error_codes'
  | 'faq' | 'troubleshooting' | 'security' | 'changelog' | 'migration'
export type HelpSiteTheme = 'system' | 'light' | 'dark'

export interface HelpMeta {
  schemaVersion: 1
  languages: HelpLang[]
  docCount: number
  errorCount: number
  categories: { category: HelpDocCategory; order: number }[]
}

export interface HelpNavDoc { slug: string; title: string; summary: string; order: number; updated: string }
export interface HelpNavCategory { category: HelpDocCategory; title: string; order: number; docs: HelpNavDoc[] }
export interface HelpNav { schemaVersion: 1; lang: HelpLang; categories: HelpNavCategory[] }

export interface HelpDocHeading { id: string; level: 2 | 3 | 4; text: string }
export interface HelpDoc {
  slug: string; lang: HelpLang; title: string; summary: string; category: HelpDocCategory
  order: number; updated: string; modules: string[]; relatedErrorCodes: string[]; source: string | null
  html: string; headings: HelpDocHeading[]; prev: string | null; next: string | null
}
export interface HelpDocs { schemaVersion: 1; lang: HelpLang; docs: Record<string, HelpDoc> }

export interface HelpErrorCodeEntry {
  code: string; family: string; module: string
  messageZh: string; messageEn: string
  meaningZh: string; meaningEn: string
  triggerZh: string; triggerEn: string
  suggestionZh: string; suggestionEn: string
  relatedInterfaces: string[]; order: number
}
export interface HelpErrorCodeCatalog {
  schemaVersion: 1; total: number; families: string[]; entries: HelpErrorCodeEntry[]
}

export interface HelpSearchDocRecord {
  slug: string; title: string; summary: string; category: HelpDocCategory
  text: string; headings: string[]; relatedErrorCodes: string[]
}
export interface HelpSearchErrorRecord {
  code: string; family: string; module: string
  message: string; meaning: string; trigger: string; suggestion: string; interfaces: string[]
}
export interface HelpSearchIndex { schemaVersion: 1; lang: HelpLang; docs: HelpSearchDocRecord[]; errors: HelpSearchErrorRecord[] }
export type HelpSearchResult =
  | { type: 'error'; score: number; code: string; family: string; module: string; title: string; excerpt: string }
  | { type: 'doc'; score: number; slug: string; title: string; category: HelpDocCategory; excerpt: string }

export interface HelpReleaseAsset { name: string; url: string }
export interface HelpReleaseEntry {
  tag: string; version: string; date: string
  notes: string; notesEn: string; summary: string; summaryEn: string
  releaseUrl: string; assets: HelpReleaseAsset[]; latest: boolean
}
export interface HelpVersionManifest { schemaVersion: 1; latest: string | null; releases: HelpReleaseEntry[] }

export interface HelpBilingualText { zh: string; en: string }
export interface HelpDownloadGuide {
  schemaVersion: 1
  installCommand: string; upgradeCommand: string; upgradeNote: HelpBilingualText
  mirrorExamples: { label: HelpBilingualText; command: string; note: HelpBilingualText | null }[]
  requirements: { zh: string[]; en: string[] }
  afterInstall: { zh: string[]; en: string[] }
  verification: {
    summary: HelpBilingualText; identity: string; issuer: string
    steps: { title: HelpBilingualText; detail: HelpBilingualText }[]
    skipEnv: string; skipNote: HelpBilingualText
    manualCommands: { title: HelpBilingualText; command: string }[]
  }
}
```

## 6. 跨端一致性要求

| # | 要求 | 校验方式 |
|---|------|---------|
| C-1 | 面板与官网展示的文档/错误码/搜索索引来自同一构建脚本与同一源（`docs/help` + `error-codes.json`）；输出结构一致（官网多 `versions.json`、`download-guide.json`） | `scripts/help/cli.mjs` 同一实现；CI `help-check`/构建；回归对比两端生成的 meta/docCount/errorCount 一致 |
| C-2 | 搜索算法两端一致（同分词 / 匹配边界、同分值、同排序、同上限） | 同一测试向量 `scripts/help/__tests__/search-vectors.json`（≥10 组：中文子串、中文二元组、英文词边界、英文不匹配子串、错误码精确、错误码前缀、多词 AND、无结果、特殊字符、超长截断、大小写）在面板与官网单测（vitest）断言输出顺序 / 分数 / 截断一致 |
| C-3 | 错误码字段与文案一致（`messageZh/messageEn` 取注册表；释义取 meta；无手抄） | `helpgen check` + 构建校验；前端类型逐字段对齐 |
| C-4 | 主题偏好仅 localStorage 单键 `dougong-site-theme`、三态、无闪烁；不写服务端 | E2E/单测（localStorage 读写、无网络请求）；代码评审 |
| C-5 | 面板帮助无 `/help` HTTP 请求、不写审计/权限键；官网无任何 XHR/fetch/外部资源请求 | 网络面板/单测 spy 校验零请求；构建产物外部 URL 扫描 |
| C-6 | 文档安全 HTML 两端渲染一致（同一 `html` 字段）；高亮仅对纯文本转义后处理 | 构建产物检查 + XSS 样本测试（script/iframe/事件属性/`javascript:` 被转义或拒绝） |
| C-7 | 链接与语言路由映射一致（文档 slug 相对链接在面板/官网分别指向对应路由前缀；外链同白名单） | 构建期链接改写 + 单元测试/抽查 |
| C-8 | 面板 `/help` 路由懒加载、不进入首屏主包；官网静态构建 `site/dist` 无外部资源 | 构建产物 chunk 分析；`site/dist` 扫描 |
| C-9 | 部署契约一致性（2027-01-02 增量，v1.1）：`api-help.md` §3.7 ↔ 本文件 §4.9 ↔ `.github/workflows/deploy-site.yml` ↔ `site/README.md` ↔ `site/public/_headers` ↔ `scripts/help` 官方站点主机白名单 ↔ `docs/help` 中英成对同步一致（项目名 `dougong` / 分支 `main` / 域名 / paths 9 项（含 `.github/workflows/release.yml`） / Secrets 变量名与权限 / 头与缓存清单 / 白名单主机） | `.github/workflows/deploy-site.yml` YAML 语法/结构校验；`cd site && pnpm install --frozen-lockfile && pnpm run build` 产物断言（`site/dist/404.html` 与 `index.html` 一致、`site/dist/_headers` 存在且内容与 §4.9.3 一致、无外部资源）；`make help-check`（含白名单放行/拒绝用例）通过；`site/README.md`/`README.md`/docs/help 对照 §4.9.4 逐项核对；上线核验记录（§4.9.5） |

## 7. 验收清单（前端阶段 / D4 联调逐条）

| # | 验收项 | 通过标准 |
|---|--------|---------|
| FH-01 | 生成数据接入 | `pnpm run build`（frontend）与 `site` 构建前均执行 `scripts/help/cli.mjs build --target ...` 且成功；生成目录文件齐全（8 / 10 个）且类型检查通过 |
| FH-02 | 无新增 HTTP | 帮助页与站点的网络请求零新增（面板仅既有菜单/版本/会话请求；官网零 XHR/fetch）；无 `frontend/src/api/help.ts` |
| FH-03 | 面板路由与守卫 | 未登录访问 `/help` 跳 `/login`；登录后 admin/readonly/自定义角色可访问；无 `permission` 约束 |
| FH-04 | 面板菜单与图标 | `GET /panel/menu/list` 含 `help` 节点（key/title/path/icon/order 与 §3.1 一致）；侧栏显示「帮助」且图标为 `HelpCircleOutline` 对齐正常；英文界面显示 `Help` |
| FH-05 | 面板首页/文档/搜索/错误码 | 9 类分类卡片、文档渲染（`html`/`headings`/prev/next）、本地搜索（错误码精确优先、无结果引导）、错误码分组筛选/详情/直达 均可用；中英切换不刷新且数据切换正确 |
| FH-06 | 官网路由与导航 | `/`、`/docs`、`/docs/:slug`、`/docs/error-codes`、`/download` 及 `/en/...` 均可达；未知路径 404；语言切换保持等价页；`<html lang>`/`document.title` 正确 |
| FH-07 | 首页边界 | 首页不含错误码列表；仅含 Hero/安装命令/功能卡片/文档入口卡片/搜索框 |
| FH-08 | 主题 | 首访按系统主题无闪烁；三态切换持久化到 `dougong-site-theme`；刷新保持；`system` 跟随系统；深色 logo 深色块转浅色；不写服务端 |
| FH-09 | 官网搜索与错误码大全 | 搜索按错误码直搜命中；错误码大全分组/筛选/详情/直达链接可用；两语言数据正确 |
| FH-10 | 官网下载页 | 版本倒序/最新置顶/说明展开/Release 与 6 个产物链接；安装升级命令可复制；校验说明完整且不虚构哈希 |
| FH-11 | 双语字典 | `site/src/i18n/zh-CN.json` 与 `en-US.json` 键集/占位符一致；面板新增 `'帮助': 'Help'` 与帮助页中文原文均有英文词条 |
| FH-12 | 安全与零外呼 | 构建产物无外部字体/脚本/CDN/图标字体引用；无外部请求；XSS 样本被转义/拒绝；外链白名单；示例仅 `example.com`/`203.0.113.10` |
| FH-13 | 响应式与无障碍 | 1100px / 960px / 860px / 640px / 520px 断点布局正确（2027-01-02 视觉改版同步）；键盘可达与焦点可见；`prefers-reduced-motion` 生效；图标对齐无错位；文本对比度达到 WCAG AA |
| FH-14 | 错误/空态/降级 | 未知 slug 404、空搜索引导、副本失败提示、localStorage 异常回落、数据加载失败错误态 + 重试均符合 §3.6/§4.8 |
| FH-15 | 单测 | `utils/helpSearch.ts`（搜索 / 筛选 / 分组 / 分词与边界：中文子串 + 二元组、英文词边界、多词 AND）与主题 / 字典 / 路由等纯函数单测通过；两端读取同一 `scripts/help/__tests__/search-vectors.json` 测试向量断言一致（C-2）；构建脚本测试使用 Node 内置运行器：`node --test scripts/help/__tests__/`（目录 `scripts/help/__tests__/`，零第三方测试框架）通过 |
| FH-16 | 构建与 CI | `make help-check`（含 `go run ./backend/cmd/helpgen check`、`node scripts/help/cli.mjs verify`、`node --test scripts/help/__tests__/`）、`make web`、`make web-site` 均通过（实现期实跑）；CI frontend job 追加 `node --test scripts/help/__tests__/` 步骤，frontend / site / backend 相应步骤绿；既有 `make web` 与 release 二进制形态不变 |
| FH-17 | 部署方式（v1.1，2027-01-02 批注修正） | 自动部署使用 Cloudflare Pages Git 集成（项目 `dougong`、仓库 `xyztony999/dougong`、生产分支 `main`、预览关闭；Root directory `site`、构建命令 `pnpm install --frozen-lockfile && pnpm run build`、输出目录 `dist`（相对 `site`）、环境变量 `NODE_VERSION=22` / `PNPM_VERSION=12.30.1`）；仓库中无 `.github/workflows/deploy-site.yml`、无 GitHub Secrets/Cloudflare 凭据；既有 `.github/workflows/ci.yml` 的 site job 未变（build + vitest）；`.gitignore` 含 `.wrangler/` |
| FH-18 | 站点上线必要调整（v1.1） | `site/public/_headers` 存在且内容/规则与 api-help §3.7.4 一致（4 个安全头 + 缓存策略；无外链；不设 CSP）；`site/public/_redirects` 存在（12 条已知 SPA 深链→`/ 200`，未知路径仍 `404.html` 404）；`cd site && pnpm install --frozen-lockfile && pnpm run build` 通过，`site/dist/404.html` 存在且与 `index.html` 一致、`site/dist/_headers`/`_redirects` 与 `site/public/` 一致、`site/dist` 无外部 URL 资源；`site/index.html` 未新增 canonical/OG 或外链；`cd site && pnpm exec vitest run` 通过（既有 4 文件 32 用例）；视觉改版不新增页面/路由/组件字段（新增装饰组件 `DougongPlate.vue` 为内联 SVG） |
| FH-19 | 部署文档、官网入口与白名单同步（v1.1，2027-01-02 批注修正） | `site/README.md` 存在且含站点结构/视觉系统/本地开发构建预览命令/Cloudflare Pages 项目与域名/Cloudflare Pages Git 集成自动部署与构建配置（无 GitHub Actions/Secrets）/`_redirects` 与 RUM 排除/安全纪律，且无任何真实账号 ID/Token/wrangler 配置；`README.md` 含官网入口 `https://dougong.tonyxyz.com` 且其余内容与 `installCommand` 校验不破；`docs/help/zh/modules/help.md` + `en/modules/help.md`、`zh/faq/common.md` + `en/faq/common.md` 已中英成对更新（`updated: 2027-01-02`）且无禁用词；`scripts/help/lib/constants.mjs` 白名单扩展并有放行/拒绝测试；`make help-check` 通过；`docs/RELEASING.md` 未改动 |
| FH-20 | 上线核验记录（v1.1，主会话门控后执行） | 主会话完成首次上线与域名绑定并按 §4.9.5 V-01~V-12 逐项核验：`https://dougong.tonyxyz.com/`、`/en/`、文档页、`/download`、`/docs/error-codes`、搜索、未知路径 404 状态与 NotFound、HTTPS、`https://dougong.pages.dev/`、零控制台错误、零意外外链请求、三主题/中英切换冒烟；核验记录写入 Gate 报告 / INDEX 且只含公开域名与结果（无账号/凭据）；失败项记录为未通过并修复复验 |

## 8. 更新记录

| 版本 | 日期 | 更新说明 |
|------|------|---------|
| v1.0 | 2026-12-26 | 初始生成：与 `api-help.md` v1.0 同步的前端调用契约；面板内置帮助（路由/菜单/图标/i18n/既有 API 复用/数据导入/页面绑定/搜索与错误码查询纯函数/错误与空态/只读边界）；官网静态站（独立 `site/` 工程/脚本/路由契约/页面数据绑定/主题三态与无闪烁/双语字典与路由/搜索与错误码大全/图标·logo·字体·响应式·无障碍/错误降级/静态部署）；共享生成数据类型（`HelpMeta` / `HelpNav` / `HelpDocs` / `HelpErrorCodeCatalog` / `HelpSearchIndex` / `HelpSearchResult` / `HelpVersionManifest` / `HelpDownloadGuide`）；跨端一致性要求与验收清单 FH-01~FH-16；**2026-12-26 用户复核：⚠️A1~A16 全部按默认口径确认** |
| v1.0（Gate 1 修复轮，不升版本） | 2026-12-26 | Gate 1 FAIL 修复：§3.5 写死搜索分词 / 匹配边界（中文子串 + 连续二元组、英文词边界、多词 AND、大小写处理、同一测试向量 `scripts/help/__tests__/search-vectors.json`）与 `filterErrorCodes` 规则；§3.1 面板路由落定为 D4 的 4 条路由；§4.6 写死错误码大全筛选保留当前有效 hash、无效 `#code` 提示条不自动清除 hash、新点击条目不修改 hash、仅「复制链接」生成含 `#<code>` 的 URL，并同步面板保留 `code` 规则；§6 C-2 与 §7 FH-15 / FH-16 同步 `node --test scripts/help/__tests__/` 与测试向量；§4.6 删除「哈希或约定参数」类未定措辞 |
| v1.0（Gate 1 WARN 建议修复，不升版本） | 2026-12-26 | Gate 1 WARN 建议 W-R3 修复：§3.1 i18n 词条固定 `frontend/src/i18n/locales/en-US/core.ts`（固定 locale 分组路径，删除可选措辞）；§3.4 文档 HTML 渲染写死外链由构建期统一加 `target="_blank"` 与 `rel="noopener noreferrer"`、站内链接改写并委托走 SPA（删除二选一措辞）；更新记录与头部同步 |
| v1.0（Gate 2 自动修复轮，不升版本） | 2026-12-26 | Gate 2 I-03 口径统一：§3.5 `filterErrorCodes` 明确文本字段双语同查（`messageZh`+`messageEn` 等同时匹配，不区分当前界面语言），与实现及测试一致 |
| v1.1 | 2027-01-02 | 官网发布上线增量（依据 D0 澄清报告 d0-clarification-site-deploy-2027-01-02.md 用户拍板、prd-help.md v1.1 FR-29~FR-36、domain-model.md v1.43、D1 三文档 v1.1 ⚠️A17~A22，与 `api-help.md` v1.1 §3.7 同步）：① §1 总则补部署与上线说明；② §4.1 工程与构建同步（目录新增 `site/README.md`/`site/public/_headers`、Vite 复制 `public/**`、产出由 `deploy-site` 自动部署到 Cloudflare Pages 项目 `dougong`、新增部署目标/流水线/安全响应头与缓存行）；③ 新增 §4.9 部署与上线契约（4.9.1 托管目标与域名〔Cloudflare Pages `dougong`、`dougong.pages.dev`、`dougong.tonyxyz.com` CNAME→`dougong.pages.dev` 自动 HTTPS〕、4.9.2 自动部署流水线〔`deploy-site`：push main paths 9 项（含 `.github/workflows/release.yml`）+ `workflow_dispatch`、只读权限、并发取消、Node 22 + pnpm、wrangler-action、无 token 只构建跳过部署并提示、不重复跑 vitest、`ci.yml` 不变〕、4.9.3 站点必要调整〔`copy404Plugin` 404/SPA 回退原定不新增 `_redirects`（后经上线实测修正为新增，见 v1.1 上线实测修正行）、`site/public/_headers` 四个安全头与缓存策略、canonical/OG 不新增、基线保持 `SITE_BASE=/`〕、4.9.4 部署文档与同步〔`site/README.md`、`README.md` 官网入口、docs/help modules/help 与 faq/common 中英成对、`scripts/help` 官方站点主机白名单、不改 `docs/RELEASING.md`〕、4.9.5 上线核验 V-01~V-12 与记录纪律、4.9.6 降级与边界）；④ §6 新增 C-9 部署契约一致性；⑤ §7 新增 FH-17~FH-20；**无新增 HTTP 接口/生成数据字段/枚举/页面/路由**；⚠️A17~A22 设计默认待复核 |
| v1.1（Gate 1 修复轮，不升版本） | 2027-01-02 | Gate 1 FAIL/WARN 修复：① F-01：部署 `paths` 8→9 项（增补 `.github/workflows/release.yml` 作为版本清单发布产物名核对输入），§4.1 部署流水线、§4.9.2 工作流、§6 C-9、§7 FH-17 同步；② W-03：§4.9.5 上线核验拆为 V-01~V-12（V-10 控制台 / V-11 外链请求 / V-12 主题与双语，与 api-help §3.7.6 ①~⑫ 及 PRD FR-31 12 项逐项对齐），§7 FH-20 同步；不改接口/字段/错误码/枚举 |
| v1.1（上线实测修正，不升版本） | 2027-01-02 | 上线实测修正：① 新增 `site/public/_redirects`（已知 SPA 深链 → `/ 200`，未知路径仍 404）并同步 §4.1 构建、§4.9.3；② 自定义域名以主机级 `disable_rum` Configuration Rule 排除 Cloudflare RUM 注入（§4.9.3）；不改接口/字段/枚举 |
| v1.1（2027-01-02 批注修正，不升版本） | 2027-01-02 | 用户批注：自动部署改 Cloudflare Pages Git 集成（无 GitHub Actions/Secrets；§4.9.2 重写、FH-17/FH-19 更新）；官网视觉改为「青墨」设计系统（§4.9.3 视觉系统行、FH-13 断点）；无新增接口/字段/枚举 |
