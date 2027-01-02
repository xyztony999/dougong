# PageSpec · help（帮助与文档） · 访客（guest）

| 属性 | 值 |
|------|-----|
| 版本 | v1.1 |
| 状态 | 草稿（v1.1 官网发布上线增量（D4 2027-01-02）：官网正式上线 Cloudflare Pages 项目 `dougong`（`https://dougong.tonyxyz.com`，默认域名 `https://dougong.pages.dev` 并存）；**无新增页面/路由/Action/字段/可视交互**；新增 §4.7 上线约定与安全响应头（公开地址、404/SPA 回退、`site/public/_headers` 安全响应头与缓存、canonical/OG 本轮不新增、上线核验 V-01~V-12）；§4.5 / §4.6 / §7 / §8 / §9 / §10 / 待复核同步；⚠️A17~A22 设计默认待复核；D4 初始生成（v1.0）：**2026-12-26 用户复核：⚠️A1~A16、7 项交互确认默认与 D4 自行裁定默认全部按默认口径确认**；Gate 1 修复轮已清理 §4.3.1 草稿推演并按用户拍板写死筛选保留 hash 规则，不升版本；2027-01-02 Gate 1 修复轮（F-01/W-03）：`HELP_DEPLOY_PATHS` 8→9（含 `.github/workflows/release.yml`）、§4.7.5 拆为 V-01~V-12，不升版本） |
| 最后更新 | 2027-01-02（v1.1 官网发布上线增量（依据 D0 澄清报告 d0-clarification-site-deploy-2027-01-02.md 用户拍板、prd-help.md v1.1 FR-29~FR-36、api-help.md v1.1 §3.7、help-frontend-contract.md v1.1 §4.9、D1 三文档 v1.1 ⚠️A17~A22）：无新增页面/路由/Action/字段/可视交互；新增 §4.7（上线约定与安全响应头：公开地址/托管目标、404/SPA 回退、`_headers` 头与缓存、canonical/OG 不新增、上线核验、上线 Action 对齐表）；§1 模块元信息补上线形态与公开地址；§2 声明上线契约非 HTTP、不新增 Action；§3 外链白名单扩展官方站点主机并补部署常量；§4.5 / §4.6 / §7 同步 Cloudflare Pages 404 行为与正式上线 `SITE_BASE=/`；§8 增第 22 项并同步外链/跨端/跨模块口径；§9 追加 v1.1 行；§10.1/10.2/10.3 与待复核同步（7 项交互确认沿用 + D4-G17~D4-G20））；2026-12-26（**Gate 1 修复轮，不升版本**：§4.3.1 写死「筛选变化保留当前有效 hash 不变；新点击条目不修改 hash，仅「复制链接」生成含 `#<code>` 的 URL（不强制跳转）；无效 `#code` 显示可关闭提示条且不自动清除 hash」并删除草稿推演；§3 外链白名单补仓库前缀匹配（LICENSE / 安全报告等）；§4.2.3 / 4.3.2 同步搜索分词 / 匹配边界口径；§8 / 10.2 / 待复核删除旧契约说明并改记「已对齐」；§10.3 改为「临时脚本未入库、不可复跑」并注明脚本范围；**2026-12-26 用户复核：⚠️A1~A16 与全部默认项按默认口径确认**；v1.0 首次生成：官网静态站访客视角——中文 5 类页面路由 + 英文 `/en/` 镜像 + 404；S-99~S-102 / FR-17~28 / 访客章 12 个菜单行全覆盖；0 新增 HTTP 接口、0 登录、0 写操作；10 个生成数据文件 + 3 个纯函数 + 2 项浏览器本地能力与 `api-help.md` v1.0 §3.5/§3.6 逐一对齐；`help_site_theme` 三态主题与无闪烁首屏；Material 3 令牌；文档搜索与错误码大全；下载与版本；404；FX 质量清单与输出校验） |
| 用户类型 | guest（访客，未认证操作者；管理员 / 只读用户也以访客身份访问官网，不重复计入其章节） |
| 唯一数据源 | `02-detailed/api/api-help.md` v1.0 + **v1.1**（§3.1 / §3.3 / §3.4 / §3.5 / §3.6 / **§3.7 官网发布上线与部署契约** / §4.1 / §4.2 / §4.4 / §4.5 / §4.6）+ `02-detailed/api/help-frontend-contract.md` v1.0 + **v1.1**（§2 / §4 含 **§4.9 部署与上线契约** / §5 / §6 / §7）；`prd-help.md` v1.0 FR-17~28 + **v1.1 FR-29~36**；`function-list-help.md` v1.0 + **v1.1** 访客章 12 个菜单行（不变）；`application-arch-help.md` v1.0 + **v1.1** 附录D.7 / 附录E；`domain-model.md` v1.43（零新领域对象） |
| 组件体系 | 官网 `site/` 独立 Vue3 + Vite + TypeScript + pnpm 工程；自建 Material 3 令牌与组件（不引入 React / MUI / Naive UI / 重型 UI 库）；图标只用 `lucide-vue-next` 具名按需导入（真实导出名由 `vue-tsc` 编译期校验，本稿只约定图标语义与对齐容器，不锁定未安装包的导出名）；真实斗拱 logo 同源拷贝；落点：`site/src/layouts/`、`site/src/views/`、`site/src/components/`、`site/src/composables/`、`site/src/router/`、`site/src/i18n/`、`site/src/styles/`、`site/src/data/help.ts`、`site/src/types/help.ts`、`site/src/utils/helpSearch.ts` |
| 确认方式 | headless run：7 项交互确认依据 D3 契约（api-help v1.0 D-01~D-16 / §3.5 / §3.6 **与 v1.1 D-17~D-21 / §3.7**）+ PRD FR-17~28 **与 v1.1 FR-29~36** + FL 访客章 + AA 附录E **/ 附录D.7** + 栈规约推导；无人值守，默认项全部列入文末「待复核」；**v1.1 增量无新增页面/路由/Action/可视交互，7 项交互确认按栈规约默认沿用 v1.0，新增 D4-G17~D4-G20 上线约定默认列于待复核** |

## 第 1 节 模块元信息

| 项 | 值 | 确认依据 |
|----|-----|---------|
| 模块编码 | help（访客视角：官网静态站；无后端域前缀、无 HTTP 接口；中文路由前缀 `/`，英文路由前缀 `/en/`） | api 1.2 / D-01 / D-12 |
| 业务类型 | **内容 / 工具型只读**——三类业务单据（主数据 `master_data` / 业务单据 `business_doc` / 申请单据 `application_doc`）均不适用：无聚合根、无状态机、无写操作、无持久化；等价落法为「构建期数据消费 + 公开只读静态站」 | api 1.4 功能类型判定（工具类）；PRD 第六部分 0 状态机；分册 2.1 |
| 页面类型 | **hybrid**（多路由静态站：全站外壳 + 首页 Hero / 安装命令 / 功能卡片 / 文档入口卡片 / 搜索；文档站侧栏 + 分类总览 + 文档正文 + 页内目录 + 搜索结果；错误码大全筛选 + 分组列表 + 条目展开详情；下载与版本三区块；404；多个独立区块组合，命中分册 2.2 hybrid 判据；不采用 code 型：无拖拽 / 画布 / 实时试算 / 第三方深度集成） | 分册 2.2；api §4.2 路由表；PRD FR-17~28 |
| UI 框架 | Vue 3 + 自建 Material 3 组件与令牌（浅 / 深两套，AA 附录E）；不引入 Naive UI / React / MUI / 重型 UI 库 | go-vue3 栈规约；api D-12；AA 附录E |
| 状态管理 | **不新增 Pinia**（`site/package.json` 依赖清单不含 Pinia）：`site/src/composables/useTheme.ts`（三态主题 + localStorage + matchMedia）、`useSiteLang.ts`（路由前缀 → 语言 + 等价路由生成）、页面局部状态（文档搜索 `q`、错误码筛选 `family`/`module`/`keyword` 与已展开条目集合、版本区首屏截断与已展开说明集合、抽屉 / 菜单 / 复制反馈开关）；无业务全局 store、无持久化（仅 localStorage 主题键 `dougong-site-theme`） | help-frontend-contract §4.1 / §4.3 / §4.4 |
| 错误处理 | 本模块 **0 新增 HTTP 接口、0 运行时业务错误码、0 任何 XHR / fetch**（静态数据本地导入）。数据模块加载异常 → 页面级错误态 + 「重试」；文档 slug 不存在 / 未知路由 / 未知语言前缀 → 404 视图（4.5）；目标语言文档缺失（构建校验已拦截）→ 顶部提示 + 回退中文；搜索空 / 无结果 / 特殊字符 → 引导 + 转义；错误码直达码不存在 / 筛选无结果 → 空态提示；localStorage 不可用 / 值非法 / 无 `matchMedia` → 回落 `system` / `light`；内联主题脚本异常 → 默认浅色渲染；复制失败 / 剪贴板不可用 → 选中文本 + 手动复制提示；外链白名单构建期校验（本页不新增外链）。**不出现** `AUTH_*` / `RATE_LIMITED` 等面板错误码（官网无接口、无登录）；不写审计、不新增权限键 | api §3.4 / §3.5 错误处理表；help-frontend-contract §4.8 |
| 只读与隐私边界 | 无登录、无表单、无写操作、无评论 / 收藏 / 反馈、无搜索词 / 访问统计收集、无 Cookie、无遥测、无外呼；localStorage 仅 `dougong-site-theme`；外链仅白名单（用户点击由浏览器发起，不属站点外呼）；示例仅 `example.com` / `203.0.113.10`（内容构建期强制） | PRD R-09 / ADR-018 / api D-14 |
| 上线形态与公开地址（v1.1 增量） | 官网正式上线 **Cloudflare Pages 项目 `dougong`**（生产分支 `main`、纯静态托管 `site/dist`、无 Functions / Workers）；公开地址 **`https://dougong.tonyxyz.com/`**（自定义域名，CNAME → `dougong.pages.dev`，Cloudflare 代理与自动 HTTPS）与默认域名 `https://dougong.pages.dev/` 并存；GitHub Actions `.github/workflows/deploy-site.yml`（`deploy-site`）自动部署（push main 路径过滤 + `workflow_dispatch`）；**正式上线 `SITE_BASE=/`（根域名、不设子路径）**；首次上线由主会话门控后本机 wrangler 执行并线上核验（4.7） | api §3.7.1 / §3.7.2 / D-17 / D-18；help-frontend-contract §4.9；PRD FR-29~34 |

**7 项交互确认**（headless 推导，逐项落点）：① 模块元信息见本节；② 查询条件：文档搜索 `q`（`/docs?q=` 或 `/en/docs?q=`）、错误码大全 `family` / `module` / `keyword`（query）+ 直达 hash `#<code>`；无服务端查询、无分页；③ 表格列：官网不使用分页数据表格——错误码按「码族 → 模块 → 条目」分组卡片呈现（字段见 4.3.2）、版本以卡片列表呈现（字段见 4.4.4）、文档以卡片 / 列表行呈现（字段见 4.2.1）；④ operList：**不适用**（无 API、无 operList 字段、无权限按钮；全部按钮为本地只读交互：复制、展开 / 收起、筛选、主题 / 语言、跳转，见 4.6）；⑤ 表单分组：**无表单提交**（第 5 节；仅只读查询控件：搜索框、码族 chips、模块 select、关键词输入、主题菜单）；⑥ 详情 Card：文档页（4.2.2）、错误码条目展开详情（4.3.2）、版本卡（4.4.4）、发布说明安全 HTML（4.2.2 / 4.4.4）；⑦ 页面类型覆盖：hybrid（多路由页面区块组合）；不采用 code 型；不设独立表单路由；文档页 `/docs/:slug` 同时是文档详情页。

## 第 2 节 Action 定义（与契约一一对应；本模块 0 个 HTTP Action）

> **S7 一致性**：`api-help.md` v1.0 明确**新增后端 HTTP 接口 0 个**（D-01 / §3.1 / §3.3），官网为纯静态站、**不调用任何接口**（`help-frontend-contract.md` §4.2 末「静态站无登录、无会话、无写表单；任何页面不发起帮助相关 XHR / fetch」）。因此本文件 **HTTP Action = 0 个**（读 0 / 写 0 / POST 0 / CSRF 0 / operList 不适用）；下表 Action 全部为**与 `api-help.md` §3.5 / §3.6 及 `help-frontend-contract.md` §2 / §4 / §5 一一对应的本地静态数据、纯函数与浏览器本地能力**，不新增接口、不虚构字段。面板内置帮助的「既有 HTTP 复用」与本地 Action 见 `../admin/help/help.md` 第 2 节。

**Action 表 A：数据读取 Action（本地静态导入，7 个逻辑 Action / 10 个物理生成文件；`site/src/data/help.ts` 统一导出，组件不直接读文件系统、不 fetch）**

| Action | 类型 | 路径 / 数据源（`site/src/generated/help/`） | 使用页面 | 权限 | 网络 / CSRF |
|--------|------|------------------------------------------|---------|------|------------|
| helpMeta | 本地静态导入 | `meta.json`（`HelpMeta`：`schemaVersion` / `languages` / `docCount` / `errorCount` / `categories`） | 首页（文档数 / 错误码数 / 分类顺序）、错误码大全（总数展示可由 `errors.total` 承担） | 公开只读 | 无请求 / — |
| helpNav | 本地静态导入 | `nav.zh-CN.json`、`nav.en-US.json`（`HelpNav`；按站点语言取其一） | 首页文档入口卡片、文档站侧栏 / 分类总览、上下篇标题回查、搜索结果分类标题映射 | 公开只读 | 无 / — |
| helpDocs | 本地静态导入 | `docs.zh-CN.json`、`docs.en-US.json`（`HelpDocs`；按站点语言取其一） | 文档页、文档内链、上下篇、更新日志文档页 | 公开只读 | 无 / — |
| helpErrors | 本地静态导入 | `errors.json`（`HelpErrorCodeCatalog`：`schemaVersion` / `total` / `families` / `entries[]`） | 错误码大全页、文档页「相关错误码」快捷查看、文档入口卡计数 | 公开只读 | 无 / — |
| helpSearchIndex | 本地静态导入 | `search.zh-CN.json`、`search.en-US.json`（`HelpSearchIndex`；按站点语言取其一） | 文档站搜索结果（`/docs?q=`） | 公开只读 | 无 / — |
| helpVersions | 本地静态导入 | `versions.json`（`HelpVersionManifest`：`schemaVersion` / `latest` / `releases[]`）；仅官网产出 | 首页（`latest`）、文档页（`category=changelog` 的「历史版本」区块）、下载与版本页 | 公开只读 | 无 / — |
| helpDownloadGuide | 本地静态导入 | `download-guide.json`（`HelpDownloadGuide`）；仅官网产出 | 首页 Hero 安装命令、下载与版本页（安装 / 升级 / 镜像 / 要求 / 安装后 / 校验与签名） | 公开只读 | 无 / — |

**Action 表 B：纯函数 Action（3 个，`site/src/utils/helpSearch.ts`；与 `api-help.md` §3.5 逐字一致，无 DOM / 无网络 / 无存储依赖）**

| Action | 类型 | 路径 / 签名 | 使用页面 | 权限 | 网络 / CSRF |
|--------|------|------------|---------|------|------------|
| searchHelp | 纯函数 | `site/src/utils/helpSearch.ts`：`searchHelp(index: HelpSearchIndex, query: string): HelpSearchResult[]`（分值 / 排序 / 上限 / 归一化按 §3.5） | 文档站搜索结果（`/docs?q=`，FR-23） | 公开只读 | 无 / — |
| filterErrorCodes | 纯函数 | `site/src/utils/helpSearch.ts`：`filterErrorCodes(catalog: HelpErrorCodeCatalog, filter: { family?: string; module?: string; keyword?: string }): HelpErrorCodeEntry[]` | 错误码大全页（FR-24） | 公开只读 | 无 / — |
| groupErrorCodes | 纯函数 | `site/src/utils/helpSearch.ts`：`groupErrorCodes(catalog: HelpErrorCodeCatalog): Array<{ family: string; modules: Array<{ module: string; entries: HelpErrorCodeEntry[] }> }>` | 错误码大全页（FR-24；分组顺序 = `HELP_ERROR_FAMILY_ORDER`，组内 `module` 字典序、条目 `order` 升序） | 公开只读 | 无 / — |

**Action 表 C：浏览器本地能力 Action（2 个；`help-frontend-contract.md` §4.4 主题契约与 §4.8 降级）**

| Action | 类型 | 路径 / 键 | 使用页面 | 权限 | 网络 / CSRF |
|--------|------|----------|---------|------|------------|
| helpThemeStorage | 本机浏览器存储 + DOM 属性 | `localStorage['dougong-site-theme']`（值 ∈ `help_site_theme`：`system` / `light` / `dark`；缺省 / 非法 → `system`）；解析结果写 `document.documentElement.dataset.theme` 与 `style.colorScheme`；`<head>` 内联同步脚本首屏读取（无闪烁） | 全站外壳（4.1.1） | 本机浏览器 | 无 / — |
| copyText | 浏览器剪贴板 | `navigator.clipboard.writeText(text)`；失败 / 不可用 → 选中对应文本并提示手动复制（`help-frontend-contract` §4.8「复制按钮失败」） | 首页安装命令、文档页代码块、错误码条目「复制链接」、下载页所有命令代码块（4.1.2 / 4.2.2 / 4.3.2 / 4.4.2 / 4.4.3） | 本机浏览器 | 无 / — |

> **UI 本地动作声明（非 Action、不发请求、不计入上表）**：路由跳转（`router.push` / `router.replace`）、展开 / 收起（首页文档列表 / 错误码条目 / 版本说明）、抽屉与下拉菜单开关、筛选 chips 选中、锚点滚动与目录高亮、语言切换（生成等价路由并更新 `<html lang>` / `document.title`）；逐页「页面 Action 对齐表」见 4.1.4 / 4.2.4 / 4.3.3 / 4.4.5 / 4.5。
>
> **既有接口复用**：**0 个**——官网不调用 `GET /panel/menu/list`、`GET /panel/system/version` 或任何 `/help/...` 接口；不存在 `site/src/api/help.ts`。**不新增 `site/src/utils/helpSearch.ts` 之外的检索 / 筛选实现**（面板端各自实现同一纯函数契约；以测试向量对齐，见 `help-frontend-contract.md` §6 C-2）。
>
> **v1.1 增量（官网发布上线）**：`api-help.md` v1.1 §3.7 与 `help-frontend-contract.md` v1.1 §4.9 为**非 HTTP 部署/上线契约**（Cloudflare Pages 托管与域名、`.github/workflows/deploy-site.yml`、`site/public/_headers`、`site/README.md`、上线核验），**不新增页面 Action（HTTP Action 仍 0 个；Action 表 A/B/C 与 v1.0 完全一致；无新增生成数据文件 / TS 类型 / 字段）**；`site/public/_headers` 为静态托管响应头配置文件（非页面 Action、非前端数据导入）；`site/dist/404.html` 沿用既有 `copy404Plugin`；上线后页面交互（主题 / 语言 / 搜索 / 错误码 / 下载）与 v1.0 一致（4.7）。

**刷新纪律**：

| Action / 数据 | 策略 |
|---------------|------|
| helpMeta / helpNav / helpDocs / helpErrors / helpSearchIndex / helpVersions / helpDownloadGuide | 构建期生成、随 `site` 站点静态资源打包；进入页面本地读取，**无网络加载、无轮询、无重试请求、无缓存失效**；语言切换只改用对应语言的静态数据，不刷新页面 |
| searchHelp | 输入变化 200ms 防抖后本地计算；`q` 写入 URL query（`router.replace`）；无请求、无分页、无服务端校验；空查询不计算 |
| filterErrorCodes / groupErrorCodes | 筛选或关键词变化后本地计算（关键词 200ms 防抖）；筛选同步到 URL query（`router.replace`）；无请求 |
| helpThemeStorage | 首屏内联脚本同步读取一次；用户切换时写入 localStorage 并立即应用；`system` 态监听 `matchMedia('(prefers-color-scheme: dark)')` 的 `change` 实时解析；不请求任何外部资源 |
| 页面隐藏 / 卸载 | 无定时器 / 无 SSE / 无 WebSocket / 无防抖残留（卸载清理防抖定时器）；无滚动监听泄漏（IntersectionObserver 在卸载断开） |

## 第 3 节 字典 Key 清单

| Key | 取值（= `01-solution/04-business-enum.md` 定稿） | 用途 |
|-----|-----------------------------------------------|------|
| help_doc_category | quick_start / module_manual / reference / error_codes / faq / troubleshooting / security / changelog / migration | 文档分类：导航 / 侧栏 / 文档入口卡片 / 搜索索引 `category`；分类标题由 `nav.<lang>.json` 的 `categories[].title` 构建期常量给出（zh：快速开始 / 功能手册 / CLI 与配置参考 / 错误码大全 / 常见问题 / 排障指南 / 安全与权限 / 更新日志 / 迁移指南），页面**不硬编码分类标题** |
| help_doc_lang | zh-CN / en-US | 站点语言：由 URL 前缀决定（zh-CN = 无前缀 `/`；en-US = `/en/`）；路由 `meta.lang`；`<html lang>` 为 `zh-CN` / `en`；数据按语言取 `nav/docs/search` 对应文件，`errors` / `versions` / `download-guide` 按语言字段取值 |
| help_site_theme | system / light / dark | 官网主题三态：`localStorage['dougong-site-theme']`；缺省 / 非法 → `system`；`system` 按 `prefers-color-scheme` 解析为 `light` / `dark` 写入 `data-theme`；`light` / `dark` 直接使用 |

**非字典取值集合（编译期常量 / 构建约定，不入枚举池）**：

| 常量 / 集合 | 取值 | 用途 |
|------------|------|------|
| `HELP_ERROR_FAMILY_ORDER` | `AUTH`,`APP`,`CB`,`CERT`,`DBM`,`DBT`,`DK`,`ENV`,`FILE`,`FW`,`K8S`,`MON`,`PANEL`,`QD`,`SITE`,`SVC`,`TERM`,`MIG`,`COMMON` | 错误码大全分组顺序与码族 chips 顺序（`errors.families` 已按此顺序输出） |
| `HELP_ERROR_COMMON_ORDER` | `RATE_LIMITED`,`NOT_FOUND`,`INTERNAL` | 通用码在 COMMON 族内的固定顺序（目录 `order` 已确定，页面不再排序） |
| 错误码 `family` / `module` | 码族前缀 / 模块映射常量（如 `MIG` → `migration`；`COMMON` → `panel-core` / `common`） | 分组标题、模块筛选选项、条目标签（取值即数据字段，不翻译） |
| `HELP_SEARCH_MAX_QUERY_LENGTH` / `HELP_SEARCH_RESULT_LIMIT` | `128` / `50` | 搜索输入 `maxlength=128`；结果上限 50（超限提示见 4.2.3） |
| 搜索分值表 | 错误码精确 1000 / 错误码前缀 800 / 文档标题精确 600 / 文档标题包含 400 / 错误码 `message` 200 / 文档 `summary` 150 / 文档 `headings` 120 / 错误码 `interfaces` 100 / 错误码 `meaning` 80 / 错误码 `trigger` 60 / 错误码 `suggestion` 50 / 文档 `text` 20 | 仅在 `searchHelp` 内实现，页面不重复实现、不改权重（api-help §3.5） |
| `HELP_SITE_BREAKPOINTS` | `860px` / `520px`；内容最大宽 1200px；文档侧栏 280px；页内目录 220px（≥960px 显示）；顶栏 64px | 响应式与布局（AA 附录E；4.1.1 / 4.2.2） |
| `HELP_SITE_THEME_STORAGE_KEY` | `dougong-site-theme` | 主题偏好 localStorage 键 |
| `HELP_SITE_THEME_VALUES` | `system`,`light`,`dark` | 主题取值（同 `help_site_theme`） |
| `HELP_SITE_BASE_ENV` | `SITE_BASE`（未设置时 `/`） | 构建期基础路径；`createWebHistory(import.meta.env.BASE_URL)`；**正式上线使用默认 `/`（根域名，不设子路径）** |
| `HELP_SITE_PROJECT` / `PRODUCTION_BRANCH` / `DEFAULT_DOMAIN` / `CUSTOM_DOMAIN` / `OFFICIAL_HOSTS` | `dougong` / `main` / `dougong.pages.dev` / `dougong.tonyxyz.com` / `dougong.tonyxyz.com`,`dougong.pages.dev` | 官网托管与域名契约（api-help §3.7.1 / D-17）；`HELP_SITE_OFFICIAL_HOSTS` 同时用于 `scripts/help` 官方站点主机白名单（api-help §3.4 / §3.6.2） |
| `HELP_SITE_HEADERS_FILE` / `_headers` 规则 | `site/public/_headers` → 构建产物 `site/dist/_headers`；`/*` 四个安全头（`X-Content-Type-Options: nosniff`、`X-Frame-Options: DENY`、`Referrer-Policy: strict-origin-when-cross-origin`、`Permissions-Policy: camera=(), microphone=(), geolocation=()`）；`/assets/*` `Cache-Control: public, max-age=31536000, immutable`；`/`、`/index.html`、`/404.html` `Cache-Control: public, max-age=0, must-revalidate`；不设 CSP | 静态托管响应头与缓存（api-help §3.7.4 / D-20；仅 Cloudflare Pages 生效，本地 dev/preview 不生效；非页面 Action；4.7） |
| `HELP_DEPLOY_*`（v1.1） | `HELP_DEPLOY_WORKFLOW=.github/workflows/deploy-site.yml`（`deploy-site`）；`HELP_DEPLOY_CONCURRENCY_GROUP=deploy-site`（`cancel-in-progress: true`）；`HELP_DEPLOY_PATHS` 9 项（`site/**`、`scripts/help/**`、`docs/help/**`、`README.md`、`CHANGELOG.md`、`SECURITY.md`、`install.sh`、`.github/workflows/release.yml`、`.github/workflows/deploy-site.yml`）；`HELP_DEPLOY_SECRET_TOKEN=CLOUDFLARE_API_TOKEN`（权限 `Account → Cloudflare Pages → Edit`）；`HELP_DEPLOY_SECRET_ACCOUNT=CLOUDFLARE_ACCOUNT_ID`；跳过提示 `CLOUDFLARE_API_TOKEN 未配置，跳过部署（仅验证构建）。配置方法见 site/README.md。`；`HELP_DEPLOY_WRANGLER_IGNORE=.wrangler/` | 部署流水线与凭证保护（api-help §3.7.2 / §3.7.3 / D-18 / D-19；供 `site/README.md` 与流水线实现对齐；不属页面交互） |
| 下载说明上限 | `HELP_DOWNLOAD_GUIDE_MAX_MIRRORS=10`、`HELP_RELEASE_NOTES_MAX_SUMMARY=200` | 数据构建期已约束/截断，页面原样展示 |
| 版本产物 `assets[]` | 固定 6 项：`dougong-linux-amd64.tar.gz`、`dougong-linux-amd64.tar.gz.sigstore.json`、`dougong-linux-arm64.tar.gz`、`dougong-linux-arm64.tar.gz.sigstore.json`、`sha256sums.txt`、`sha256sums.txt.sigstore.json` | 下载页产物链接（api-help §4.4.1 / §3.6.2；已对照 `release.yml` 第 59–61、91–96 行核对） |
| `HELP_EXTERNAL_LINK_ALLOWLIST` | `github.com/xyztony999/dougong`（仓库前缀）、`raw.githubusercontent.com/xyztony999/dougong/`（仓库 raw 前缀）、`token.actions.githubusercontent.com`（主机精确）、`dougong.tonyxyz.com` 与 `dougong.pages.dev`（正式官网站点主机，v1.1 扩展） | 外链白名单（构建期按主机 + 仓库路径前缀 / 主机精确匹配，仅 `https`；`github.com/xyztony999/dougong` 前缀放行仓库内任意公开链接，含 LICENSE `/blob/main/LICENSE`、`/issues`、`/security/advisories`、Releases；官方站点主机按主机精确匹配放行官网任意路径，不放行 `*.tonyxyz.com` 其他子域或伪装后缀；页面本身不新增白名单外链接；README 与 docs/help 可引用官网地址/链接，v1.1） |
| 页面本地路径常量 | `/docs`、`/docs/error-codes`、`/download`、`/en`、`/en/docs`、`/en/docs/error-codes`、`/en/download`、`/download#install`、`/download#verify`、`/download#versions` | 站内导航锚点与等价语言路由生成 |
| 首页版本区首屏数量 | `5`（D4 默认，见待复核 D4-G9） | `/download` 版本列表默认展示最近 5 个版本，可一次展开全部 |

**状态颜色方案**：**不适用**（官网无状态字段 / 无状态机）。分类 / 码族 chip 用 M3 语义令牌 `primaryContainer` 底 + `onPrimaryContainer` 字、圆角 8px、Label 14/20；条目展开 / 收起用 `surfaceContainerLow` 与 `outlineVariant` 分隔（AA 附录E E.4）；所有页面组件只引用 CSS 变量（`--md-sys-color-*`），**禁止写死颜色值**；深色由 `[data-theme="dark"]` 令牌覆盖，不逐组件切换颜色。

**度量与格式化**：日期（`updated`、`date`）`YYYY-MM-DD` 原样展示，不做本地时区转换；`tag` 原样展示（如 `v1.2.0`），`version` 仅用于数据标识、不另拼展示；`latest` 为 `true` 显示「最新」徽标；`order` / `schemaVersion` / `source` 不展示（`order` 仅用于数据排序）；按语言取值——zh-CN 取 `notes` / `summary` / `requirements.zh` / `afterInstall.zh` / `verification.*.zh` / `label.zh` / `note.zh` / `title.zh` / `detail.zh` 与错误码 `*Zh`，en-US 取 `notesEn` / `summaryEn` / `.en` 与错误码 `*En`；空数组 `relatedInterfaces` 显示「—」；长命令 / 代码块横向滚动不折行；所有文案不含 emoji、感叹号堆叠、系统腔（ER-04）。

## 第 4 节 列表页（官网页面与区块）

### 4.1 全站外壳与首页（`/`、`/en`，FR-17~21 / S-99、S-100）

#### 4.1.1 全站外壳（`SiteHeader` / `SiteFooter` / 主题 / 语言）

**主题无闪烁首屏**（`site/index.html` `<head>`，在样式与主脚本之前同步执行；契约 §4.4）：

1. `try` 读取 `localStorage.getItem('dougong-site-theme')`（异常则视为 `system`，且本次会话只保留内存态）；
2. 值 ∈ `system` / `light` / `dark`，否则按 `system`；
3. `system` → 若 `window.matchMedia` 存在且 `matchMedia('(prefers-color-scheme: dark)').matches` 为真则 `dark`，否则 `light`；无 `matchMedia` → `light`；
4. 写入 `document.documentElement.dataset.theme = resolved` 与 `document.documentElement.style.colorScheme = resolved`；
5. 整个脚本 `try/catch` 包裹，异常时写入 `light`（页面按默认浅色渲染，不影响可用性）；`<head>` 同时声明 `<meta name="color-scheme" content="light dark">`。

**顶栏（`SiteHeader`，高 64px，`surface` 底 + 底部 1px `outlineVariant`，吸顶）**：

| 区域 | 内容 | 数据源 / 行为 |
|------|------|--------------|
| 左侧品牌 | 真实斗拱 logo（`site/public/favicon.svg` 同源拷贝，32px，`alt` 为「斗拱面板」/「Dougong Panel」）+ 品牌名（`ui.brand.name`） | `RouterLink` → `/` 或 `/en`；logo 加载失败显示文本品牌名占位不破版 |
| 中部导航 | 首页 / 文档 / 下载（`ui.nav.home` / `ui.nav.docs` / `ui.nav.download`） | 分别链至 `/`、`/docs`、`/download`（当前语言前缀）；当前路由（含子路径 `/docs/...`）以 `aria-current="page"` 与主色指示高亮；点击 `router.push` |
| 右侧操作 | 语言切换（文字按钮，zh 显示「English」/ en 显示「中文」）、主题按钮（40×40 圆形图标按钮 + 下拉三态菜单） | 语言：生成等价路由（4.1.1 语言表）；主题：见下「主题切换交互」 |
| 跳转链接 | 页面第一个可聚焦元素：`跳到正文`（`ui.a11y.skipToContent`，聚焦时可见） | 指向 `<main id="main-content" tabindex="-1">` |
| 窄屏（≤860px） | 中部导航收进菜单按钮（40×40，`aria-label`「打开导航菜单」/「关闭导航菜单」，`aria-expanded`）→ 左侧抽屉 | 抽屉含首页 / 文档 / 下载；scrim 遮罩点击、ESC 关闭；打开时锁定 body 滚动、焦点移入抽屉，关闭后焦点回到触发按钮；关闭后路由变化自动关闭 |
| ≤520px | 保留 logo、品牌名、语言、主题、菜单按钮；隐藏顶栏横向导航；顶栏高度 64px 保持；内边距 12px | 响应式 |

**主题切换交互（D4 默认，见待复核 D4-G4）**：主题按钮图标随当前主题**偏好**显示（`system` = 显示器语义、`light` = 太阳语义、`dark` = 月亮语义；只用 `lucide-vue-next` 真实导出名，代码阶段核对）；`aria-label` 为「外观：跟随系统 / 浅色 / 深色」。点击打开下拉菜单（`role="menu"`，3 项 `role="menuitemradio"`：「跟随系统」「浅色」「深色」，当前项 `aria-checked="true"` 并带对勾）；键盘 ↑ / ↓ 移动、Enter / Space 选择、Esc 关闭并回到按钮、点击外部关闭。选择后：写入 `localStorage['dougong-site-theme']`（值严格为 `system` / `light` / `dark`）→ 立即解析并写 `data-theme` / `color-scheme` → 不刷新页面、不请求外部资源。`system` 态监听 `matchMedia('(prefers-color-scheme: dark)')` 的 `change` 并实时更新 `data-theme`；切换到 `light` / `dark` 后停止跟随。localStorage 不可用（抛异常）→ 主题仅本次会话内存态，缺省 `system`，不抛错。深色模式：logo 的深色块通过 CSS 变量 / `[data-theme="dark"]` 规则转为浅色（保持源 SVG 造型，不改源文件语义）；页面以 `[data-theme="dark"]` 令牌覆盖生效。

**语言切换（`LangSwitch`，语言路由映射）**：

| 当前页面 | zh-CN → en-US | en-US → zh-CN | 保留 |
|---------|---------------|---------------|------|
| 首页 | `/` → `/en` | `/en` → `/` | — |
| 文档站 / 搜索 | `/docs`（含 `?q=`）→ `/en/docs`（同 `q`） | `/en/docs` → `/docs`（同 `q`） | `q` |
| 错误码大全 | `/docs/error-codes`（含 `?family`/`?module`/`?keyword`/`#code`）→ `/en/docs/error-codes`（同 query 与 hash） | 反向同规则 | query 与 hash |
| 文档页 | `/docs/<slug>` → `/en/docs/<slug>` | `/en/docs/<slug>` → `/docs/<slug>` | slug |
| 下载页 | `/download`（含 `#install`/`#verify`/`#versions`）→ `/en/download`（同 hash） | 反向同规则 | hash |
| 404 页 | → `/en`（目标语言首页） | → `/` | — |

切换用 `router.push`（不整页刷新）；更新 `<html lang>`（`zh-CN` / `en`）与 `document.title`（模板：zh `{页面标题} · 斗拱面板`；en `{页面标题} · Dougong Panel`）；页面 UI 文案由 `t(key)` 取 `site/src/i18n/zh-CN.json` / `en-US.json`（键集 / 占位符一致由构建校验），文档内容取对应语言数据；若目标语言文档缺失（构建校验已拦截），进入目标路由后在文档页顶部显示提示「这篇文档暂时没有当前语言版本，下面显示的是中文内容。」并回退中文 `docs.zh-CN.json` 同 slug 内容，不白屏（404 与缺失处理见 4.5）。

**页脚（`SiteFooter`，`surfaceContainerLow` 底 + 顶部 1px `outlineVariant`）**：

| 分组 | 链接（当前语言路由） | 说明 |
|------|-------------------|------|
| 文档（`ui.footer.docs`） | 文档首页（`/docs`）、错误码大全（`/docs/error-codes`） | 站内 `RouterLink` |
| 下载（`ui.footer.download`） | 下载与版本（`/download`） | 站内 `RouterLink` |
| 项目（`ui.footer.project`） | GitHub 仓库（`https://github.com/xyztony999/dougong`，外链）、许可证 GPL-3.0（`https://github.com/xyztony999/dougong/blob/main/LICENSE`，外链） | 外链 `target="_blank" rel="noopener noreferrer"` + 「（在新窗口打开）」视觉 / 读屏提示（`ui.a11y.external`）；仅白名单（`github.com/xyztony999/dougong` 仓库前缀放行，含仓库内 LICENSE / 安全报告等公开链接） |
| 底栏 | 「斗拱面板以 GPL-3.0 许可证开源。」（`ui.footer.note`） | BodySmall `onSurfaceVariant`；≤520px 各分组单列堆叠 |

**无障碍**：顶栏 / 页脚使用语义化 `<header>` / `<nav aria-label>` / `<footer>` / `<main>`；全部交互元素可 Tab 聚焦、`:focus-visible` 2px `primary` 焦点环 + 2px 偏移；装饰性图标 `aria-hidden="true"`；图片 / logo 有 `alt`；`prefers-reduced-motion: reduce` 时关闭平滑滚动与过渡动画（AA 附录E E.1 / E.3）。

#### 4.1.2 首页 Hero 与安装命令（FR-20 / S-100-01）

路由：`/`（zh）/ `/en`（en）；页面由 `SiteLayout`（4.1.1）包裹，`<main>` 内从上到下为 Hero、功能卡片、文档入口卡片。

| 区块 | 内容与文案（zh；en 同键英文在 `site/src/i18n/en-US.json`） | 数据源 | 行为 / 异常 |
|------|--------------------------------------------------------|--------|------------|
| Hero 标题（H1，Display 57/64；≤860px 降一级） | 「轻量的开源服务器运维面板」（`ui.home.hero.title`） | UI 字典 | 静态文案 |
| Hero 简介（Body 16/24） | 「斗拱面板用一个 Go 二进制和一个内嵌网页，把站点、证书、数据库、容器、计划任务和备份管起来。零遥测、零外呼，数据留在你自己的服务器上。」（`ui.home.hero.lead`） | UI 字典 | 静态文案 |
| 主 / 次 CTA | 主 CTA「浏览文档」（filled primary）→ `/docs`；次 CTA「下载与版本」（outlined）→ `/download` | 本地路由 | 不发起网络请求 |
| 安装命令区 | 标签「一键安装」（`ui.home.hero.installLabel`）；代码块显示 `installCommand`（等宽、`surfaceContainerHigh`、圆角 12px、横向滚动不折行）；右上角复制按钮「复制」（32×32，文字 / 图标均可，`aria-label`「复制安装命令」）；下方说明「在 systemd 发行版上以 root 执行。脚本会先校验 sha256，再用 Sigstore 校验签名。」（`ui.home.hero.installNote`） | `download-guide.json` → `installCommand` | 复制 → `copyText`：成功按钮 1.5s 显示「已复制」（`aria-live="polite"` 提示「已复制」）；失败 / 剪贴板不可用 → 选中代码文本并提示「复制失败，已选中内容，请手动复制。」（`ui.copy.failed`） |
| 最新版本入口 | 「最新版本 {tag}」（`ui.home.hero.latest`，tag 取 `versions.latest`）→ `/download#versions`；`versions.latest === null` 时不渲染该入口（不编造版本） | `versions.json` → `latest` | 本地 `RouterLink`（`/download` 版本区带 `#versions` 锚点） |
| 校验说明入口 | 「安装脚本如何校验签名」→ `/download#verify` | 静态路由 | 本地 `RouterLink` |
| 布局 | 首屏 `surface` 底；内容最大宽 1200px 居中；上下留白 64px / 32px；≤860px 单列、标题降一级、代码块横向滚动；≤520px 内边距 16px | AA 附录E E.4 | 响应式 |

#### 4.1.3 功能卡片、文档入口卡片与搜索（FR-21 / S-100-02）

**功能卡片区**（标题「功能」`ui.home.features.title` + 说明「已经发布并可以在面板里使用的功能。」`ui.home.features.lead`；网格 >860px 三列 / 520–860px 两列 / ≤520px 单列；卡片 `surfaceContainerLow`、圆角 16px、内边距 24px、1px `outlineVariant` 描边、hover 提升 level1）：

| # | 卡片标题（`ui.home.features.<key>.title`） | 说明文案（`ui.home.features.<key>.desc`） | 依据 |
|---|------------------------------------------|-----------------------------------------|------|
| 1 | 站点与证书 | 导入已有 nginx 站点，可视化编辑配置；写入前先备份并用 nginx -t 校验，失败自动回滚；支持申请和导入证书。 | README 功能表行 37；R-06 / R-07 |
| 2 | 数据库 | 接管 MySQL/MariaDB、Redis、MongoDB 与 PostgreSQL，管理库、用户、表和备份。 | 行 39 |
| 3 | 容器与应用 | 接管已有 Docker 的容器、镜像、卷、网络与 Compose 项目，支持镜像构建与容器内终端。 | 行 44 |
| 4 | 文件与终端 | 在线浏览、上传、编辑文件与回收站；浏览器终端基于 xterm.js 和 PTY。 | 行 36 / 42 |
| 5 | 服务与监控 | 启停 systemd 服务、查看日志；查看 CPU、内存、磁盘、网络与负载趋势，配置告警规则。 | 行 34 / 35 |
| 6 | 计划任务与备份 | 管理 cron 任务；备份站点与数据库到本地、rsync 或 S3 兼容目标，按保留份数轮转。 | 行 48 |
| 7 | 防火墙与安全 | 管理 ufw / firewalld 端口规则与 IP 黑白名单；全变更审计、HttpOnly 会话、CSRF 与角色权限。 | 行 43 / 23 |
| 8 | 环境与迁移 | 安装和升级常见运行环境；从宝塔面板迁移站点、数据库、计划任务与防火墙。 | 行 41；PRD FR-04 / FR-25 |
| 9 | Kubernetes 管理 | 接管本机已有集群，查看命名空间、Deployment、Pod 与日志。 | 行 47 |

> 功能卡片文案为 UI 字典静态值（`site/src/i18n`），**不是生成数据字段**；以已发布功能为限，不写未发布 / 内部能力（PRD FR-21）。卡片不为链接，不诱导点击；移动端按网格重排。

**文档入口卡片区**（标题「文档」`ui.home.docs.title` + 说明「按主题浏览文档，或直接搜索。」`ui.home.docs.lead`；9 张卡片来自 `nav.<lang>.json` 的 `categories[]`（按 `order`），`error_codes` 单独映射到错误码大全页）：

| 分类（`help_doc_category`） | 卡片标题 | 卡片说明（`ui.home.docCards.<category>.desc`） | 计数（`ui.home.docCards.count` / `ui.home.docCards.errorCount`） | 点击目标（D4 默认 D4-G6） |
|---------------------------|---------|-----------------------------------------------|--------------------------------------------------------------|--------------------------|
| quick_start | `nav` 分类标题（快速开始） | 第一次安装、初始化与基本设置。 | `docs.length` 篇文档 | 该分类首篇 `/docs/<docs[0].slug>` |
| module_manual | `nav` 分类标题（功能手册） | 每个面板功能怎么用，按模块和页面整理。 | `docs.length` 篇文档 | 首篇 |
| reference | `nav` 分类标题（CLI 与配置参考） | 命令行子命令、配置键与示例。 | `docs.length` 篇文档 | 首篇 |
| error_codes | `nav` 分类标题（错误码大全） | 按码族和模块查全部错误码与处理建议。 | `meta.errorCount` 个错误码 | `/docs/error-codes`（固定路由） |
| faq | `nav` 分类标题（常见问题） | 使用中常遇到的问题与回答。 | `docs.length` 篇文档 | 首篇 |
| troubleshooting | `nav` 分类标题（排障指南） | 遇到故障时按步骤定位与恢复。 | `docs.length` 篇文档 | 首篇 |
| security | `nav` 分类标题（安全与权限） | 安全模型、角色权限、审计与发布签名。 | `docs.length` 篇文档 | 首篇 |
| changelog | `nav` 分类标题（更新日志） | 每个版本的变更与发布说明。 | `docs.length` 篇文档 | 首篇 |
| migration | `nav` 分类标题（迁移指南） | 从宝塔面板迁移到斗拱的完整步骤。 | `docs.length` 篇文档 | 首篇 |

> 分类标题不在组件内硬编码，取 `nav.categories[].title`（构建期按语言生成）；`docs` 为空（构建校验拦截空分类）时兜底跳 `/docs`。卡片为 `RouterLink`，整卡可点、键盘可达（`:focus-visible`）。**首页不渲染任何错误码列表 / 表格 / 条目**（PRD FR-21 显式边界；错误码只在错误码大全页与搜索结果中出现）。

**首页搜索框**（M3 搜索栏：高 56px、全圆 28px、`surfaceContainerHigh` 底、前置搜索图标 20px、占位「搜索文档和错误码」`ui.search.placeholder`；聚焦态 `primary` 2px 描边；`maxlength=128`；`aria-label`「搜索文档和错误码」）：

- 提交方式：Enter 或点击右侧搜索按钮。关键词 `trim()` 后非空 → `router.push('/docs?q=<encodeURIComponent(keyword)>')`（en → `/en/docs?q=...`）；结果页由 `searchHelp(searchIndex, q)` 本地计算（4.2.3）。
- 空 / 全空白提交 → **不跳转**，聚焦输入框并在输入框下方显示提示「输入关键词后再搜索。」（`ui.home.search.emptyHint`，`aria-live="polite"`）。
- 不记录搜索词到任何存储；输入内容仅存在组件内存与 URL query。

#### 4.1.4 首页状态、响应式与页面 Action 对齐表

**状态**：数据模块加载异常 → 页面级错误态（4.5 同款 `SiteErrorState`）「页面内容加载失败」+ 说明「请重试；如果仍然失败，可能是静态资源没有完整加载。」+「重试」按钮；`versions.latest === null` → 隐藏最新版本入口（不显示空链接）；`versions.releases` 为空（构建校验已拦截）→ 首页不展示版本信息、下载页版本区显示「暂无版本信息。」；`nav.categories` 为空（构建校验拦截）→ 文档入口区不渲染，不编造分类；`download-guide` 字段缺失构建期已阻断。

**页面 Action 对齐表（首页）**：

| # | 触发 / 区块 | Action | 数据源 / 契约 | 说明 |
|---|------------|--------|--------------|------|
| 1 | 打开 `/` 或 `/en` | helpMeta、helpNav、helpVersions、helpDownloadGuide | `meta.json`、`nav.<lang>.json`、`versions.json`、`download-guide.json`（§3.6.3） | 本地静态导入；无请求 |
| 2 | Hero 复制安装命令 | copyText | `download-guide.installCommand`（§4.5.4） | 剪贴板 API；失败降级 |
| 3 | Hero 最新版本入口 | —（本地路由） | `versions.latest`（§4.4.4） | → `/download#versions` |
| 4 | Hero 校验说明入口 | —（本地路由） | 静态路径 | → `/download#verify` |
| 5 | 功能卡片 | —（UI 字典静态文案） | `ui.home.features.*` | 非数据字段、无跳转 |
| 6 | 文档入口卡片点击 | helpNav、helpErrors（仅 `error_codes` 计数） | `nav.categories[].docs[0].slug`、`meta.errorCount` | → `/docs/<slug>` 或 `/docs/error-codes` |
| 7 | 首页搜索提交 | —（路由跳转）；结果页执行 searchHelp | `router.push('/docs?q=')` | 空提交不跳转 |
| 8 | 主题切换 | helpThemeStorage | `localStorage['dougong-site-theme']`（§4.4） | 不请求外部资源 |
| 9 | 语言切换 | —（本地路由 + 数据按语言取） | `nav` / `docs` / `search` 语言文件 | 等价路由（4.1.1 表） |

### 4.2 文档站：分类总览、文档阅读与全文搜索（`/docs`、`/docs/:slug(.*)`；`/en/docs...`，FR-22~23 / S-101-01~02）

**文档站布局（`DocsLayout`，包裹 `/docs`、`/docs/:slug`、`/docs/error-codes` 及其 `/en/` 镜像）**：

| 区域 | 内容 | 行为 / 响应式 |
|------|------|--------------|
| 左侧栏（`DocSidebar`，宽 280px，`surface` 底，sticky 顶距 64px，自身滚动） | 顶部「文档目录」（`ui.docs.sidebarTitle`）；按 `nav.categories[].order` 列出 9 个分类标题（Label 14/20 `onSurfaceVariant`）及各自文档（`docs[].title`，按 `order`）；当前文档所在项 `primaryContainer` 底 + `onPrimaryContainer` 字、圆角 8px | 点击文档 → `router.push('/docs/<slug>')`（保持当前语言前缀）；页面加载后把当前项滚动到侧栏可视区；≤860px 隐藏侧栏，改为顶部工具条的「文档目录」按钮（`aria-label`「打开文档目录」）打开左侧抽屉（scrim 遮罩 + 左滑入；ESC / 遮罩 / 路由变化关闭；焦点返回按钮；body 滚动锁定） |
| 主内容区 | 顶部搜索栏（`SearchBar`，M3 搜索栏 56px，占位「搜索文档和错误码」）+ `<main>`；内容最大宽 1200px 计（含侧栏 / 目录）；主栏正文宽 ≤820px | 搜索提交 → `/docs?q=<kw>`（en → `/en/docs?q=`）；搜索框在文档站布局内常驻（总览页、文档页、错误码大全页） |
| 页内目录（`DocToc`，宽 220px，仅文档页） | 标题「本页目录」+ `doc.headings`（h2/h3/h4 三级缩进：h2 0、h3 12px、h4 24px）；点击滚动到对应 `#h-<n>`；当前阅读标题 `primary` 指示（滚动监听，降级不影响点击） | 仅 ≥960px 显示；<960px 不显示右侧目录（文档页顶部提供可折叠的「本页目录（n）」按钮，展开后列出相同标题）；`prefers-reduced-motion: reduce` 时点击即时跳转不做平滑滚动 |
| 页脚 | `SiteFooter`（4.1.1） | 全站一致 |

#### 4.2.1 分类总览（`/docs`、`/en/docs`；无 `q` 或 `q` 为空白）

- 顶部：H1「文档」（`ui.docs.title`）+ 说明「按分类浏览全部文档。」（`ui.docs.lead`）；数据规模行「共 {meta.docCount} 篇文档，{meta.errorCount} 个错误码」（`ui.docs.stats`，`meta.docCount` / `meta.errorCount`）。
- 主体：按 `nav.categories[].order` 逐分类渲染区块：分类标题（`categories[].title`，H2）+ 文档列表（逐篇：标题 `docs[].title` 为 `RouterLink` → `/docs/<slug>`；摘要 `docs[].summary`；更新日期「更新于 {docs[].updated}」`ui.docs.updated`）。文档行样式：`surfaceContainerLow` 卡片或列表行（圆角 12px、1px `outlineVariant`、内边距 16×24px、hover level1）。
- 空态：`nav.categories` 全为空（构建校验已拦截）→ 显示「文档正在整理中。」（`ui.docs.empty`）+ 返回首页链接。
- 页面 Action 对齐见 4.2.4。

#### 4.2.2 文档阅读页（`/docs/:slug(.*)`、`/en/docs/:slug(.*)`）

**数据与查找**：用路由语言取 `docs.<lang>.json`；`slug` 可含 `/`（如 `modules/account-auth`），由路由参数 `:slug(.*)` 捕获；`docs.docs[slug]` 即为 `HelpDoc`。`docs.docs[slug]` 不存在 → **不渲染空白**，走 4.5 的 404 视图（保留当前 URL，不自动重定向）；目标语言缺该文档但中文存在（构建校验已拦截的兜底）→ 顶部提示（4.1.1）+ 回退中文内容。

**页面结构（从上到下）**：

| 区块 | 内容与字段 | 说明 / 交互 |
|------|-----------|------------|
| 面包屑 | 「文档」（`RouterLink` → `/docs`） / `nav` 中该 `category` 的标题 / `doc.title` | 当前项不可点；`nav` 分类标题由构建期给出 |
| 标题区 | H1 `doc.title`；摘要 `doc.summary`（Body 16/24 `onSurfaceVariant`）；元信息行：分类 chip（`doc.category` → `nav` 分类标题）+「更新于 {doc.updated}`（`ui.docs.updated`） | 只展示契约字段；不展示 `source` / `order` / `schemaVersion` |
| 相关错误码（`doc.relatedErrorCodes.length > 0` 时） | 标签「相关错误码」（`ui.docs.relatedErrorCodes`）+ chips：精确码显示 `code`；码族显示原值（如 `MIG_`） | 点击规则（D4 默认 D4-G7）：若值在 `errors.entries[].code` 中精确存在（大小写不敏感）→ `/docs/error-codes#<code>`；否则去掉末尾 `_` 后若在 `errors.families` 中 → `/docs/error-codes?family=<F>`；否则 → `/docs/error-codes?keyword=<encodeURIComponent(原值)>`。`helpErrors` 仅用于解析与跳转，不修改文档数据 |
| 正文 | `<div class="m3-doc" v-html="doc.html">`（**仅构建期生成的安全 HTML**，不接受任何用户输入，不在运行时解析 Markdown；`help-frontend-contract` §3.4 / §4.7） | 样式：h2/h3/h4 按字号阶梯；p Body 16/24；`pre` `surfaceContainerHighest` 底、圆角 12px、等宽 14/22、横向滚动不折行、顶部工具栏（语言标签（若 `code` 有 `language-xxx` 类）+「复制」按钮 32×32，渲染后 DOM 注入，不改写 `html` 字符串）；`code` 行内 `surfaceContainerHigh` 底圆角 4px；`table` 外层横向滚动容器（圆角 12px + 1px `outlineVariant`、表头 `surfaceContainerHigh`、单元格 12×16px）；`blockquote` 渲染为提示块（`surfaceContainer` 底 + 3px `primary` 左边框 + 圆角 12px；D3 受控 Markdown 子集未定义额外 callout 语法，本稿不新增）；`a` 链接颜色 `primary`、下划线；`hr` `outlineVariant`。`v-html` 容器仅渲染 `doc.html` 字符串 |
| 标题锚点与页内目录 | `doc.headings[]`（`id` 为 `h-<n>`、`level` 2/3/4、`text`）；正文标题已带对应 `id` | 页内目录见 4.2 布局；点击目录项 → 滚动到 `document.getElementById(id)` 并更新地址栏 hash（`history.replaceState`，不触发路由重载）；进入带 `#h-<n>` 的链接时定位到该标题；`DocToc` 当前项高亮用 IntersectionObserver，卸载时断开；`prefers-reduced-motion: reduce` 禁用平滑滚动 |
| 文档内链接处理 | 构建期（`--target site`）已将相对文档链接改写为当前语言官网路由前缀（zh `/docs/<slug>`、en `/en/docs/<slug>`，C-7）；外链仅白名单并带 `rel="noopener noreferrer"`（api-help §3.6.2） | 渲染完成后由 `m3-doc` 容器委托点击处理：站内链接（`/docs/...`、`/en/docs/...`）先将其 `href` 前缀补上 `import.meta.env.BASE_URL`（子路径部署 `/base/docs/...`），普通左键点击 `preventDefault()` 后 `router.push(slug 路由)`（不整页刷新）；Ctrl / Cmd / 中键 / 新标签按补全后的 `href` 打开；外链（`target="_blank"` + `rel`）原生打开并显示外链提示；`#` 开头 hash 链接原生滚动。**文档正文内代码块复制**：点击注入的「复制」按钮 → `copyText` 复制该代码块纯文本；成功 1.5s 显示「已复制」；失败选中代码块文本并提示「复制失败，已选中内容，请手动复制。」 |
| 相关错误码快捷查看 | 见上「相关错误码」行 | 只读跳转 |
| 更新日志文档页附加区块 | 若 `doc.category === 'changelog'`：正文与相关错误码之后追加「历史版本」区块（`ui.changelog.history`），取 `versions.releases` 倒序，逐条：`tag` + 「最新」徽标（`latest` 为真时）+ `date` + 当前语言 `notes`（zh 取 `notes`、en 取 `notesEn`，安全 HTML 直接用 `v-html` 渲染，缺语言时回落另一语言并提示）+ `releaseUrl` 外链「在 GitHub 查看这个版本」（`target="_blank" rel="noopener noreferrer"` + 外链提示）；不展示 `assets[]`（产物链接只在下载页）。所有 `category=changelog` 文档页遵循同一规则（D4 默认 D4-G8） | `versions.json`；`helpVersions` |
| 上一篇 / 下一篇 | 底部两张导航卡：`prev` 非 `null` → 「上一篇」+ `docs.docs[prev].title`（缺失时回退 `nav` 标题 / 原 slug 值），`RouterLink` → 当前语言 `/docs/<prev>`；`next` 同理为「下一篇」；为 `null` 时该侧不渲染（占位保持左右布局） | 进入新文档后主内容滚动到顶部；保留语言前缀 |
| 页面底部 | 返回文档首页链接（`/docs`）+ 无评论 / 收藏 / 编辑入口 | 只读 |

**异常与降级**：渲染过程抛出异常（如异常构建产物）→ 错误边界降级为页面内错误态「文档内容显示失败」+ 说明「请重试或返回文档首页。」+「重试」「返回文档首页」；节点加载失败不白屏。目标语言缺失 → 4.1.1 提示 + 回退中文（若中文也不存在 → 404）。`headings` 为空 → 不显示页内目录；`relatedErrorCodes` 为空 → 不显示相关错误码区块。

#### 4.2.3 文档全文搜索（`/docs?q=<keyword>`、`/en/docs?q=`）

- 当 `q`（`trim()` 后）非空：`/docs` 主区域切换为**搜索结果视图**（不新增 `/docs/search` 路由；D4 默认 D4-G2）；当 `q` 为空或空白：按 4.2.1 展示分类总览。URL 是搜索关键词的唯一来源（可分享、可后退、刷新保留）。
- 顶部搜索栏预填 `q`（`maxlength=128`）；在搜索结果视图输入：200ms 防抖 + `router.replace({ path: '/docs', query: q ? { q: trimmed } : {} })`；Enter 立即更新；清空输入并提交 → 回到分类总览（无 `q`）。不写 localStorage / sessionStorage / Cookie，不 `console.log` 关键词，不上报。
- 计算：`const results = searchHelp(searchIndex, q)`（`helpSearchIndex` 按当前语言）；`q` 超过 128 字符按契约截断；分词与匹配边界按 `api-help.md` §3.5 / `help-frontend-contract.md` §3.5：按空白切词项、多词 AND；中文词项子串匹配（≥2 字整体未命中时按相邻二元组）；英文 / 数字词项按词边界匹配（不做英文子串匹配）；错误码词项大写全等 / 前缀匹配；大小写不敏感；结果按契约排序（分值降序 → 错误码先于文档 → 标题 / code 字典序），最多 50 条。页面按类型分组展示：先「错误码（n）」（`ui.search.groupErrors`），后「文档（n）」（`ui.search.groupDocs`）；组内保持 `results` 原顺序。
- 结果行：
  - 错误码结果（`type:'error'`）：`code` + `title`（`code + ' ' + message`，`message` 为当前语言固定文案）+ `family` / `module` 标签 + `excerpt`（命中片段）→ 点击整行 `RouterLink` → `/docs/error-codes#<code>`（en → `/en/docs/error-codes#<code>`）；直达后错误码大全页自动展开并滚动到该条目（4.3.2）。
  - 文档结果（`type:'doc'`）：`title` + 分类标题（`category` 经 `nav` 映射；取不到时显示原值）+ `excerpt` → 点击整行 `RouterLink` → `/docs/<slug>`（en → `/en/docs/<slug>`）。
  - 高亮：仅对 `title` / `excerpt` 纯文本处理——先 `escapeHtml`，再对匹配片段（不区分大小写）包裹 `<mark>`；**不得**对 `doc.html` 或任何 HTML 字符串做替换高亮；`<mark>` 样式 `primaryContainer` 底 + `onPrimaryContainer` 字、圆角 4px。高亮函数位于页面组件或 `utils` 内，纯文本输入。
- 结果计数：「找到 {n} 条和「{q}」相关的内容。」（`ui.search.summary`）；当 `results.length === 50` 时追加提示「最多显示 50 条结果。没有找到目标时，可以换一个更具体的关键词。」（`ui.search.limit`）。
- 空查询（`q` 为空）：不计算、不显示结果；显示引导：标题「输入错误码或关键词开始搜索」（`ui.search.emptyTitle`）+ 说明「可以输入错误码（如 AUTH_001），也可以输入功能名称或问题描述，例如「备份」。」（`ui.search.emptyDesc`）+ 按钮「查看错误码大全」→ `/docs/error-codes`、「浏览文档分类」→ `/docs`（清空 q）。
- 无结果（`q` 非空且 `results.length === 0`）：标题「没有找到和「{q}」相关的内容。」（`ui.search.noResultTitle`）+ 说明「换个关键词试试，或者直接查看错误码大全、浏览文档分类。」（`ui.search.noResultDesc`）+ 按钮「查看错误码大全」「浏览文档分类」「清空关键词」（清空输入与 `q`，回到分类总览）。
- 特殊字符 / 超长输入：全部按纯文本处理（`q` 只进入纯函数与转义后的高亮）；`maxlength=128` 且纯函数截断；不执行 HTML；不抛异常。索引数据加载失败 → 页面级错误态 +「重试」。
- 页面 Action 对齐见 4.2.4。

#### 4.2.4 文档站页面 Action 对齐表

| # | 触发 / 区块 | Action | 数据源 / 契约 | 说明 |
|---|------------|--------|--------------|------|
| 1 | 打开 `/docs`（无 q） | helpNav、helpMeta | `nav.<lang>.json`、`meta.json` | 本地导入；分类总览 |
| 2 | 文档页打开 / 切换 slug | helpDocs、helpNav（+ `category=changelog` 时 helpVersions） | `docs.<lang>.json`、`nav.<lang>.json`、`versions.json` | 本地查找；不存在 → 404 |
| 3 | 文档页相关错误码点击 | helpErrors（解析 code / family） | `errors.json` | 按 4.2.2 规则跳错误码大全 |
| 4 | 文档页上一篇 / 下一篇 | helpDocs、helpNav | `doc.prev` / `doc.next` | 本地路由 |
| 5 | 文档页代码块「复制」 | copyText | `doc.html` 中对应 `pre` 纯文本 | DOM 注入按钮；失败降级 |
| 6 | 文档站搜索输入 / 提交 | searchHelp | `search.<lang>.json`（`helpSearchIndex`）；`utils/helpSearch.ts` | 200ms 防抖 + `router.replace`；Enter 立即 |
| 7 | 搜索结果点击（错误码 / 文档） | —（本地路由） | `HelpSearchResult.code` / `.slug` | 错误码 → `/docs/error-codes#<code>`；文档 → `/docs/<slug>` |
| 8 | 空查询引导按钮 / 无结果引导按钮 | —（本地路由） | 固定路由 | 错误码大全 / 文档分类 |
| 9 | 文档站语言切换 / 主题切换 | 全站能力 | nav / docs / search 语言数据；`dougong-site-theme` | 见 4.1.1 |

### 4.3 错误码大全页（`/docs/error-codes`、`/en/docs/error-codes`，FR-24 / S-101-03）

#### 4.3.1 路由、直达与数据

- 路由固定为 `/docs/error-codes`（en `/en/docs/error-codes`），**必须声明在 `/docs/:slug(.*)` 之前**（静态路由优先，双保险）；`docs.docs['error-codes']` 即使存在同名 slug 也不得遮蔽大全页。
- 数据：`helpErrors`（`errors.json`，`HelpErrorCodeCatalog`）；用 `filterErrorCodes` + `groupErrorCodes` 本地计算（§3.5）。
- URL 查询参数：`family`（码族）、`module`（所属模块）、`keyword`（关键词）；直达 hash `#<CODE>`（如 `/docs/error-codes#MIG_007`，D4-G3）。进入页面：读取 query 初始化筛选（非法 `family` / `module` 值忽略 = 不筛选，不报错；`keyword` 截断 128）；读取 hash 中 `#` 后的值，按 `code` 大小写不敏感在 `errors.entries` 中定位条目 → 自动展开并滚动到该条目；找不到 → 在列表顶部显示提示条（不报错，保留筛选与列表，**不自动清除地址栏 hash**）：「没有找到错误码「{code}」。可以关闭这条提示，在下面按码族或关键词查找。」（`ui.errors.badHash`）+「知道了」关闭按钮（关闭后筛选与列表保留）。
- 筛选变化同步 URL：`router.replace({ query: { family?, module?, keyword? }, hash: route.hash })`——**保留当前 URL hash 不变**（含当前无效 `#code`：进入页面读到无效 `#code` 时显示提示条且不自动清除 hash，提示条可关闭、筛选与列表保留）；新点击条目（展开 / 收起）不修改 hash；仅条目「复制链接」生成含 `#<code>` 的完整 URL（不强制跳转、不改地址栏）；`family` / `module` 非法值忽略、不生效且不写入筛选 query。
- 页面布局：复用 `DocsLayout`（4.2）——左侧 `DocSidebar`（导航），无右侧页内目录；主区最大宽 820px 左右（可放宽至 920px 以显示 code 行）。页面错误（`errors.json` 加载异常）→ 页面级错误态「错误码目录加载失败」+「重试」。

#### 4.3.2 筛选区、分组列表与条目展开详情

**页头**：H1「错误码大全」（`ui.errors.title`）+ 说明「面板返回的全部错误码。可以按码族、模块或关键词筛选，也可以直接打开带错误码的链接。」（`ui.errors.lead`）。

**筛选区**（只读查询控件，无表单提交；布局：搜索框整行 + 码族 chips 一行 + 模块下拉与清空按钮）：

| 控件 | 组件 / 交互 | 绑定 / 选项 | 行为 |
|------|------------|------------|------|
| 错误码搜索 | M3 搜索栏或输入框（高 44px / 56px 均可；`type="search"`；占位「搜索错误码、文案或含义，例如 MIG_007」`ui.errors.searchPlaceholder`；`aria-label`「搜索错误码」；`maxlength=128`） | `keyword` | 输入 200ms 防抖后写回 URL query（`router.replace`，保留当前 hash）；过滤逻辑由 `filterErrorCodes` 执行（关键词分词 / 匹配边界按 `api-help.md` §3.5：中文子串 + 二元组、英文词边界、多词 AND、大小写不敏感；结果按目录 `order` 升序）；清空输入等于无关键词 |
| 码族筛选 | 横向可滚动的 chips 行（`role="group"`，`aria-label`「按码族筛选」）：首项「全部码族」+ `errors.families` 逐项（显示码族原文，如 `AUTH`、`MIG`、`COMMON`） | `family` | 点击 chip 设置 / 取消 `family`（单选：点已选 = 回到全部）；选中 chip `primaryContainer` 底 + `onPrimaryContainer` 字；`aria-pressed` 或 radio 语义；变化写回 URL query |
| 模块筛选 | 原生 `<select>`（M3 外观，`aria-label`「按所属模块筛选」）：首项「全部模块」+ 从 `errors.entries` 去重并按目录中首次出现顺序列出 `module` 原文（如 `account-auth`、`migration`、`common`） | `module` | 选择后设置 `module` 并写回 URL query |
| 清空筛选 | 文本按钮「清空筛选」（`ui.errors.clear`）；仅当 `family` / `module` / `keyword` 任一非空时显示 | — | 清空三项，`router.replace` 去掉 `family`/`module`/`keyword`（保留 hash / 当前视图） |

**结果计数**：「共 {errors.total} 个错误码，覆盖 {errors.families.length} 个码族」（无筛选时，`ui.errors.total`）或「当前显示 {filtered.length} 个错误码（共 {errors.total} 个）」（有筛选时，`ui.errors.filtered`）；`filtered.length === 0` 时不显示分组。

**分组列表**：`filtered = filterErrorCodes(errors, { family, module, keyword })`；`groups = groupErrorCodes({ ...errors, entries: filtered })`（同一纯函数，仅传入过滤后的条目副本；分组顺序 = `HELP_ERROR_FAMILY_ORDER`，组内 `module` 字典序，条目 `order` 升序）。逐组渲染：

- 码族区块标题（H2）：码族原文 + 该族条目数（如 `AUTH · 3`）。
- 模块子标题（H3）：模块原文 + 条目数（如 `account-auth · 3`）。
- 条目卡片（`ErrorCodeCard`，每个条目一张，默认收起）：卡片头（`<button type="button">` 整行可点，`aria-expanded`、`aria-controls`）：左侧 `code`（等宽字体、主色） + 当前语言固定文案 `message`（zh 取 `messageZh`，en 取 `messageEn`）；右侧展开 / 收起箭头图标（语义图标，`aria-hidden`）+ 视觉隐藏文字「展开详情 / 收起详情」。卡片样式 `surfaceContainerLow` 底、圆角 12px、1px `outlineVariant`、内边距 16×20px；hover / 聚焦 `outline`；`outlineVariant` 分隔。
- 展开状态：页面局部维护展开集合（可同时展开多条）；hash 直达的条目自动加入集合并滚动到可视区（`scrollIntoView({ block: 'start' })`，`scroll-margin-top: 80px` 避开吸顶顶栏；`prefers-reduced-motion` 时即时）。用户点击卡片头切换该条展开 / 收起；不修改 URL hash（「复制链接」负责生成直达链接）。
- **展开详情内容**（字段全部来自 `HelpErrorCodeEntry`，不新增字段）：

| 区块 | 显示字段 | 说明 |
|------|---------|------|
| 固定文案 | 中文：`messageZh`；English：`messageEn` | **两者始终同时展示**（FR-16 / FR-24「中英固定文案」）；标签「中文」「English」；小字说明「固定文案取自错误码注册表，与面板返回一致。」（`ui.errors.fixedFrom`） |
| 含义 | 当前语言：zh → `meaningZh`，en → `meaningEn` | 标签「含义」（`ui.errors.meaning`） |
| 触发原因 | 当前语言：zh → `triggerZh`，en → `triggerEn` | 标签「触发原因」（`ui.errors.trigger`） |
| 处理建议 | 当前语言：zh → `suggestionZh`，en → `suggestionEn` | 标签「处理建议」（`ui.errors.suggestion`） |
| 相关接口 | `relatedInterfaces[]` 逐项等宽字体展示；为空数组时显示「—」 | 标签「相关接口」（`ui.errors.relatedInterfaces`）；接口字符串为数据原文（如 `GET /panel/menu/list`），不自动加链接（避免虚构接口路径） |
| 所属模块 / 码族 | `module` / `family`（已在分组标题呈现，展开详情中以 Label 小标签重复展示便于单独复制阅读） | 不翻译模块 key |
| 操作 | 文本按钮「复制链接」（`ui.errors.copyLink`）→ `copyText(location.origin + base + 当前语言错误码页路径 + '#' + code)`；成功 1.5s 显示「已复制」，失败走 `copyText` 降级；无其他写操作 | 仅本地只读 |

**空态**：`filtered.length === 0` → 空态卡片：标题「没有符合条件的错误码。」（`ui.errors.emptyTitle`）+ 说明「可以清空筛选，或换一个关键词试试。」（`ui.errors.emptyDesc`）+ 按钮「清空筛选」（`ui.errors.clear`）。`errors.entries` 为空（构建期已拦截）→ 同样展示空态（「错误码目录暂时不可用。」`ui.errors.catalogEmpty`），不报错。

#### 4.3.3 页面 Action 对齐表

| # | 触发 / 区块 | Action | 数据源 / 契约 | 说明 |
|---|------------|--------|--------------|------|
| 1 | 打开 `/docs/error-codes` | helpErrors | `errors.json`（`HelpErrorCodeCatalog`） | 本地导入 |
| 2 | 关键词输入 / `keyword` query | filterErrorCodes | `site/src/utils/helpSearch.ts`（§3.5） | 200ms 防抖；`router.replace` |
| 3 | 码族 chip / 模块 select / 清空筛选 | filterErrorCodes | 同上 | 变化写回 query；非法值忽略 |
| 4 | 分组展示 | groupErrorCodes | 同上 | 传入过滤后的目录副本；顺序固定 |
| 5 | hash 直达 `#<code>` / 展开收起 | helpErrors（代码定位）；本地状态 | `errors.entries[].code` | 无效码顶部提示；不报错 |
| 6 | 条目「复制链接」 | copyText | 当前 URL + `#<code>` | 剪贴板 API；失败降级 |
| 7 | 搜索框 / 主题 / 语言 | 全站能力 | `search.<lang>.json`；`dougong-site-theme`；语言路由 | 同 4.2.4 / 4.1.1 |

### 4.4 下载与版本页（`/download`、`/en/download`，FR-26~28 / S-102）

#### 4.4.1 页面结构与锚点

- 路由 `/download`（en `/en/download`）；`SiteLayout` 包裹；`<main>` 顶端页头：H1「下载与版本」（`ui.download.title`）+ 说明「安装、升级、校验签名，以及每个版本的发布说明都在这里。」（`ui.download.lead`）+ 页内锚点导航（三个文本链接）：安装与升级（`#install`）、校验与签名（`#verify`）、版本列表（`#versions`）。三个区块自上而下，分别带 `id="install"` / `id="verify"` / `id="versions"` 与 `scroll-margin-top: 80px`；进入带 hash 的链接（如 `/download#verify`）时滚动到对应区块（`prefers-reduced-motion` 即时）。
- 数据：`helpDownloadGuide`（`download-guide.json`，`HelpDownloadGuide`）+ `helpVersions`（`versions.json`，`HelpVersionManifest`）；全部字段按当前语言取（`HelpBilingualText` 用 `.zh` / `.en`；`requirements` / `afterInstall` 用 `.zh[]` / `.en[]`；`steps[].title` / `.detail`、`manualCommands[].title`、`mirrorExamples[].label` / `.note` 同理）。页面组件只读数据，不写回、不改写命令文本。
- 页面数据加载异常 → 页面级错误态「下载信息加载失败」+「重试」。

#### 4.4.2 安装与升级命令区（`#install`，FR-27 / S-102-02）

| 区块 | 内容与字段 | 交互 / 异常 |
|------|-----------|------------|
| 区块标题 | H2「安装与升级」（`ui.download.install.title`） | — |
| 安装命令 | 标签「安装命令」（`ui.download.install.installLabel`）；代码块 `installCommand`（`surfaceContainerHigh`、圆角 12px、等宽 14/22、横向滚动不折行）；右上角「复制」按钮 32×32（`aria-label`「复制安装命令」） | 复制 → `copyText`；成功「已复制」1.5s；失败选中命令文本 + 提示「复制失败，已选中内容，请手动复制。」 |
| 升级命令 | 标签「升级命令」（`ui.download.install.upgradeLabel`）；代码块 `upgradeCommand` +「复制」按钮；下方说明 `upgradeNote` 当前语言（如「升级时重复执行同一命令：替换二进制并重启，配置和数据目录不动。」由数据给出） | 同上；命令与 `installCommand` 相同（数据契约） |
| 镜像与安装方式 | 标题 H3「国内镜像、指定版本与本地安装」（`ui.download.install.mirrorsTitle`）；`mirrorExamples[]` 逐项卡片：标签 `label`（当前语言）、代码块 `command` +「复制」按钮、可选 `note`（当前语言；为 `null` 不显示）；`mirrorExamples` 为空则不渲染本小节 | 每项复制同 `copyText`；最多 10 项（构建期约束） |
| 系统要求 | 标题 H3「系统要求」（`ui.download.install.requirementsTitle`）；`requirements` 当前语言数组逐条无序列表 | 无交互 |
| 安装之后 | 标题 H3「安装之后」（`ui.download.install.afterInstallTitle`）；`afterInstall` 当前语言数组逐条有序列表 | 无交互 |
| 内容边界 | 命令文本逐字来自构建数据（构建期与 `README.md` / `install.sh` 一致性校验）；不出现真实服务器地址、账号、密钥、真实路径；示例仅 `example.com` / `203.0.113.10`（内容阶段强制） | 长命令横向滚动不折行 |

#### 4.4.3 校验与签名说明区（`#verify`，FR-28 / S-102-03）

| 区块 | 内容与字段 | 样式 / 交互 |
|------|-----------|------------|
| 区块标题与摘要 | H2「校验与签名」（`ui.download.verify.title`）；`verification.summary` 当前语言段落 | Body 16/24 |
| 身份与颁发方 | 定义列表两行：「证书身份」（`ui.download.verify.identity`）→ `verification.identity`（等宽字体、可换行）；「颁发方」（`ui.download.verify.issuer`）→ `verification.issuer`（等宽字体）；均原样展示，不拼改 | `surfaceContainerLow` 卡片、圆角 12px |
| 校验步骤 | `verification.steps[]` 有序列表：序号 + `title`（当前语言，加粗）+ `detail`（当前语言）；顺序即数据顺序（sha256 始终校验 → Sigstore 签名校验等，由数据描述） | 步骤之间 `outlineVariant` 分隔 |
| 跳过签名校验 | 提示块（warning 语义，`secondaryContainer` 底 + 深色次级容器 / 文字可读）：标签「跳过签名校验」（`ui.download.verify.skipLabel`）+ `verification.skipEnv`（等宽，如 `DOUGONG_SKIP_SIGSTORE=1`）+ `verification.skipNote` 当前语言 | 只展示数据；不提供开关/按钮；不鼓励跳过 |
| 手工校验 | 标题 H3「手工校验」（`ui.download.verify.manualTitle`）；`verification.manualCommands[]` 逐项：标题 `title`（当前语言）+ 代码块 `command` +「复制」按钮（32×32） | 复制同 `copyText`；命令等宽横向滚动；不虚构哈希 / 产物名（内容不含） |
| 外部链接 | 若数据文本内含外链（仅白名单），按外链规则 `target="_blank" rel="noopener noreferrer"` + 提示；本稿不新增额外外链 | — |

#### 4.4.4 版本列表与发布说明区（`#versions`，FR-26 / S-102-01）

**数据与顺序**：`versions.releases` 已由构建期倒序（最新在前）并标记 `latest`；页面不再重排；`versions.latest === null` 或 `releases.length === 0` → 显示空态「暂无版本信息。」（`ui.download.versions.empty`），不编造版本。**首屏默认展示前 5 个版本**（D4 默认 D4-G9，常量 `5`）；`releases.length > 5` 时在列表底部显示「显示全部版本（共 {n} 个）」（`ui.download.versions.showAll`）按钮，点击一次展开全部（不再收起）；`releases.length <= 5` 不显示按钮。

**版本卡片（`ReleaseCard`，逐条）**：

| 字段 / 区块 | 内容与显示 | 说明 |
|------------|-----------|------|
| 头部 | `tag`（如 `v1.2.0`，Title 22/28）+ `latest === true` 时「最新」徽标（`primaryContainer` 底 + `onPrimaryContainer` 字、全圆）+「发布于 {date}」（`ui.download.versions.released`，`date` 原样） | 最新版卡片可加 `primary` 1px 描边 / 轻强调，与徽标一致；不使用仅颜色区分状态 |
| 摘要 | 当前语言 `summary`（zh 取 `summary`，en 取 `summaryEn`）纯文本一段 | 构建期已截断 ≤200 字 |
| 完整说明 | 展开 / 收起按钮（文本按钮 + 箭头语义图标，`aria-expanded`、`aria-controls`）：`ui.download.versions.expand`「展开完整说明」/ `ui.download.versions.collapse`「收起完整说明」；展开区域渲染当前语言安全 HTML（zh `notes`，en `notesEn`）于 `.m3-release-notes`（`v-html` 构建期安全 HTML；标题 / 列表 / 段落 / 代码块 / 表格按 M3 文档样式；外链原生打开） | 初始展开集合 = 最新一条 `tag`（若有），其余默认收起；用户可逐条切换；`latest` 不论是否展开都显示徽标；`summary` 与 `notes` 语言一致（en 用 `summaryEn` + `notesEn`） |
| Release 链接 | 外链「在 GitHub 查看 Release」（`ui.download.versions.releaseLink`）→ `releaseUrl`；`target="_blank" rel="noopener noreferrer"` + 外链新窗口提示 | 外链由浏览器发起；不调用 GitHub API |
| 产物链接 | 小标题「发布产物」（`ui.download.versions.assetsTitle`）；`assets[]` 逐项外链：显示 `name`（等宽小字）+「下载」语义按钮或整行链接，链接地址 `url`；`target="_blank" rel="noopener noreferrer"` + 外链提示；预期 6 项（`dougong-linux-amd64.tar.gz`、`dougong-linux-amd64.tar.gz.sigstore.json`、`dougong-linux-arm64.tar.gz`、`dougong-linux-arm64.tar.gz.sigstore.json`、`sha256sums.txt`、`sha256sums.txt.sigstore.json`，以数据为准，缺失不补造；`assets` 为空不渲染本小块） | 链接由数据给出（`https://github.com/xyztony999/dougong/releases/download/<tag>/<name>` 形式）；页面不拼造 URL；外链新窗口 |
| 布局 | 版本卡片 `surfaceContainerLow` 底、圆角 16px、1px `outlineVariant`、内边距 24px；卡片间距 16px；产物链接换行排列；≤520px 头部纵向排列、链接换行不溢出 | 响应式 |

> 说明：`notes` / `notesEn` 为构建期安全 HTML（白名单 Markdown 子集；外链白名单），页面只用 `v-html` 渲染，不接受用户输入；不在运行时解析 Markdown；不展示 `version` / `schemaVersion` / `latest` 原始字段（`latest` 转为徽标）。下载页**不展示 GitHub API 实时数据**（数据全部来自 `versions.json`）。

#### 4.4.5 页面 Action 对齐表

| # | 触发 / 区块 | Action | 数据源 / 契约 | 说明 |
|---|------------|--------|--------------|------|
| 1 | 打开 `/download` / `/en/download` | helpVersions、helpDownloadGuide、helpNav（语言切换/导航） | `versions.json`、`download-guide.json`、`nav.<lang>.json` | 本地导入 |
| 2 | 锚点导航 / 带 hash 进入（`#install` / `#verify` / `#versions`） | —（本地滚动） | 静态锚点 | 滚动到区块；不请求 |
| 3 | 安装 / 升级 / 镜像 / 手工校验命令「复制」 | copyText | `download-guide.installCommand` / `.upgradeCommand` / `.mirrorExamples[].command` / `.verification.manualCommands[].command` | 成功 1.5s「已复制」；失败降级 |
| 4 | 展开 / 收起版本说明 | —（本地状态） | `releases[].notes` / `notesEn`（安全 HTML） | 不改 URL、不请求 |
| 5 | 「显示全部版本」 | —（本地状态） | `releases[]` | 首次 5 → 全部 |
| 6 | Release 链接 / 产物链接点击 | —（浏览器外链） | `releaseUrl` / `assets[].url` | 新窗口 `rel="noopener noreferrer"`；非站点请求 |
| 7 | 主题 / 语言切换 | 全站能力 | 4.1.1 | 语言切换保留 hash |

### 4.5 404 与未知路由（FR-17 / FR-19 / FR-22 异常路径）

- 路由：Vue Router 末尾 catch-all `/:pathMatch(.*)*`（覆盖 `/en/...` 未知路径与 `/fr/...` 等未知语言前缀；`/docs/<不存在 slug>` 在文档页判定后复用同一 `NotFoundView`，保留当前 URL 不重定向）。`site/dist/404.html` 为 `index.html` 副本（构建期 `copy404Plugin` 复制）；**正式上线 Cloudflare Pages 对未知路径返回 HTTP 404 状态并用 `404.html` 渲染本视图（上线实测确认，核验项 V-07：已知 SPA 深链由 `site/public/_redirects` 200 内改写、未知路径由 `404.html` 返回 HTTP 404；不改路由）**；该回退亦兼容无 history 重写的静态托管。
- 页面（`SiteLayout` 包裹，保留顶栏与页脚；`<main id="main-content">`）：小标签「404」；H1「没有找到这个页面」（`ui.notFound.title`）；说明「这个地址可能写错了，或者页面已经移动。」（`ui.notFound.desc`）；按钮「回到首页」（`/` 或 `/en`）、「浏览文档」（`/docs` 或 `/en/docs`）。
- 语言判定：URL 路径以 `/en` 开头 → `en-US`（英文文案 + `/en` 首页 / 文档链接）；其余（含未知前缀如 `/fr/...`）→ `zh-CN`（中文文案 + `/` 链接）；**不自动重定向**（D4 默认 D4-G12）。`document.title` 为「页面未找到 · 斗拱面板」/「Page not found · Dougong Panel」。顶栏语言切换按 4.1.1 表指向目标语言首页；主题控件正常可用。
- 无数据 Action / 无网络请求；**正式上线使用默认 `SITE_BASE=/` 与根域名**（`SITE_BASE` 子路径仍仅构建期可选、不用于正式上线）；Cloudflare Pages 以 `404.html` 返回 404 状态并渲染本视图（`help-frontend-contract.md` v1.1 §4.8 / §4.9）。

### 4.6 入口链路总表（触发 → 路由 / 视图 → Action / 数据源）

| # | 触发 | 路由 / 视图 | Action | 数据源 / 契约 |
|---|------|------------|--------|--------------|
| 1 | 打开官网任意页面 | 全站外壳（SiteHeader / SiteFooter） | helpThemeStorage；UI 字典；helpNav | `localStorage['dougong-site-theme']`；`site/src/i18n/*.json`；`nav.<lang>.json` |
| 2 | 进入 `/` / `/en` | 首页（4.1） | helpMeta、helpNav、helpVersions、helpDownloadGuide | `meta.json`、`nav.<lang>.json`、`versions.json`、`download-guide.json` |
| 3 | 首页复制安装命令 | 首页 Hero | copyText | `download-guide.installCommand` |
| 4 | 首页最新版本入口 | `/download#versions` | —（路由 + helpVersions） | `versions.latest` |
| 5 | 首页校验说明入口 | `/download#verify` | —（路由） | 静态路径 |
| 6 | 首页文档入口卡片 | `/docs/<首篇 slug>` 或 `/docs/error-codes` | helpNav（+ helpErrors 计数） | `nav.categories[].docs[0].slug`；`meta.errorCount` |
| 7 | 首页搜索提交 | `/docs?q=<kw>` | searchHelp（结果页） | `search.<lang>.json` |
| 8 | 进入 `/docs`（无 q） | 分类总览（4.2.1） | helpNav、helpMeta | `nav.<lang>.json`、`meta.json` |
| 9 | 进入 `/docs/<slug>` | 文档阅读（4.2.2） | helpDocs、helpNav（+ helpVersions 若 changelog） | `docs.<lang>.json`、`nav.<lang>.json`、`versions.json` |
| 10 | 文档页代码块复制 | 文档阅读 | copyText | `doc.html` 对应代码块纯文本 |
| 11 | 文档页相关错误码 / 上下篇 / 站内链接 | 文档阅读 | helpErrors / helpDocs（+ 本地路由） | `errors.json` / `doc.prev` / `doc.next` / `doc.html` 链接 |
| 12 | 文档站搜索输入 / 提交 | `/docs?q=<kw>` 搜索结果（4.2.3） | searchHelp | `search.<lang>.json` |
| 13 | 搜索结果点击错误码 / 文档 | `/docs/error-codes#<code>` / `/docs/<slug>` | —（路由） | `HelpSearchResult.code` / `.slug` |
| 14 | 进入 `/docs/error-codes` | 错误码大全（4.3） | helpErrors、filterErrorCodes、groupErrorCodes | `errors.json`；`utils/helpSearch.ts` |
| 15 | 错误码筛选 / 搜索 / 清空 | 错误码大全 | filterErrorCodes、groupErrorCodes | 同上；URL query 同步 |
| 16 | 错误码直达 hash / 展开 / 「复制链接」 | 错误码大全 | helpErrors（定位）；copyText | `errors.entries`；当前 URL + `#<code>` |
| 17 | 进入 `/download` / `/en/download` | 下载与版本（4.4） | helpDownloadGuide、helpVersions | `download-guide.json`、`versions.json` |
| 18 | 安装 / 升级 / 镜像 / 手工校验命令复制 | 下载与版本 | copyText | `download-guide` 对应命令字段 |
| 19 | 版本「展开完整说明」/「显示全部版本」 | 下载与版本 | —（本地状态） | `releases[].notes` / `notesEn`、`releases[]` |
| 20 | Release / 产物链接点击 | 浏览器新窗口 | —（外链） | `releaseUrl` / `assets[].url` |
| 21 | 主题切换 / 系统主题变化（system 态） | 全站外壳 | helpThemeStorage | `dougong-site-theme`；`matchMedia` |
| 22 | 语言切换 | 等价路由（4.1.1 表） | —（路由 + 按语言取数） | `nav/docs/search` 语言文件；`errors`/`versions`/`download-guide` 语言字段 |
| 23 | 未知路径 / 未知语言前缀 / 未知文档 slug | 404（4.5） | — | 无数据请求 |
| 24 | 通过正式上线地址访问（`https://dougong.tonyxyz.com` / `https://dougong.pages.dev`） | 全站页面（同源静态资源，4.7） | 无新增 Action（沿用 1~23） | Cloudflare Pages 项目 `dougong`（生产分支 `main`）；构建产物 `site/dist` |

> 全表 **0 写请求、0 POST、0 CSRF、0 新增 HTTP 接口**；外链点击由浏览器发起（不属站点请求）；所有触发均不写审计、不记录用户行为。**v1.1 增量**：官网经 GitHub Actions `deploy-site` 自动部署到 Cloudflare Pages 项目 `dougong`；首次上线由主会话门控后本机 wrangler 执行（4.7）；上线不新增页面/路由/Action。

### 4.7 上线约定与安全响应头（2027-01-02 增量，v1.1）

> **2027-01-02 用户批注修正**：自动部署改为 **Cloudflare Pages Git 集成**（Cloudflare 侧自动构建部署，无 GitHub Actions 工作流、无 Secrets）；§4.7.1 自动部署/首次上线行已修订，旧文中 `deploy-site`/Secrets 表述以修订为准。官网同时按用户要求改版为「青墨」视觉系统（见 §4.7.7）。

> 对应 `api-help.md` v1.1 §3.7 与 `help-frontend-contract.md` v1.1 §4.9；**本增量无新增页面 / 路由 / 组件 / 生成数据字段 / 页面 Action / 可视交互**，仅上线托管、响应头与文档同步约定。

**4.7.1 公开地址与托管目标**

| 项 | 契约 |
|----|------|
| 托管平台 / 项目 | Cloudflare Pages 项目 `dougong`（生产分支 `main`、纯静态托管 `site/dist`、无 Functions / Workers / 后端服务） |
| 自定义域名（正式公开地址） | `https://dougong.tonyxyz.com/`（CNAME → `dougong.pages.dev`，Cloudflare 代理与自动 HTTPS 证书） |
| 默认域名 | `https://dougong.pages.dev/` 并存 |
| 自动部署 | **Cloudflare Pages Git 集成**（Cloudflare 侧自动构建部署）：仓库 `xyztony999/dougong`、生产分支 `main`；每次 push main 自动构建部署；构建配置 Root directory 仓库根、Build command `cd site && pnpm install --frozen-lockfile && pnpm run build`、Build output directory `site/dist`、环境变量 `NODE_VERSION=22` / `PNPM_VERSION=12.30.1`；预览部署关闭；无 GitHub Actions 工作流、无 Secrets；页面行为不变；既有 `ci.yml` site job（build + vitest）不变 |
| 首次上线（2027-01-02 已完成） | 主会话已完成 Cloudflare Pages 项目 `dougong` 创建、首次部署 `site/dist`、自定义域名绑定与 Cloudflare Pages Git 集成连接，并按 §4.7.5 V-01~V-12 完成线上核验（记录见 `gate2-2027-01-02-help.md §10`）；后续 push main 由 Git 集成自动构建部署；账号/凭据不入库、不入文档/报告 |
| 构建基址 | 正式上线 `SITE_BASE=/`（根域名，不设子路径）；`SITE_BASE` 子路径仅保留为构建期可选能力 |

**4.7.2 404 / SPA 回退（与 4.5 一致）**

- `site/vite.config.ts` 既有 `copy404Plugin` 构建后把 `index.html` 复制为 `site/dist/404.html`（必须存在且与 `index.html` 内容一致）；
- 新增 `site/public/_redirects`（Vite 原样复制到 `site/dist/_redirects`，仅 Cloudflare Pages 生效）：已知站内 SPA 深链（`/docs`、`/docs/`、`/docs/*`、`/download`、`/download/`、`/en`、`/en/`、`/en/docs`、`/en/docs/`、`/en/docs/*`、`/en/download`、`/en/download/`）内部改写为 `/ 200`（HTTP 200 返回同一 SPA 壳，由前端路由渲染对应页面），页面交互与 v1.0 一致；
- 未知路径不匹配 `_redirects` 规则，Cloudflare Pages 返回 **HTTP 404 状态**并渲染 `404.html`（SPA 启动后由前端路由渲染 4.5 的 NotFound 视图）；
- 自定义域名所在 Cloudflare 区域若启用 Web Analytics / RUM 自动注入，需以主机级 `disable_rum` Configuration Rule（仅 `http.host eq "dougong.tonyxyz.com"`）排除本主机，避免注入外部 beacon、保持零外链承诺（上线核验 V-11 已实测）；
- 不改前端路由。

**4.7.3 安全响应头与缓存（`site/public/_headers` → `site/dist/_headers`，仅 Cloudflare Pages 生效）**

| 规则路径 | Header | 值 |
|---------|--------|----|
| `/*` | `X-Content-Type-Options` | `nosniff` |
| `/*` | `X-Frame-Options` | `DENY` |
| `/*` | `Referrer-Policy` | `strict-origin-when-cross-origin` |
| `/*` | `Permissions-Policy` | `camera=(), microphone=(), geolocation=()` |
| `/assets/*` | `Cache-Control` | `public, max-age=31536000, immutable` |
| `/` | `Cache-Control` | `public, max-age=0, must-revalidate` |
| `/index.html` | `Cache-Control` | `public, max-age=0, must-revalidate` |
| `/404.html` | `Cache-Control` | `public, max-age=0, must-revalidate` |

- 文件由 Vite 从 `site/public/` 原样复制到 `site/dist/_headers`；本地 `vite dev` / `vite preview` 不应用；不设置 CSP；文件无外链；不改变任何页面 UI、主题、语言、搜索与错误码交互。
- **canonical / OG 元信息**：本轮不新增（SPA 单一 `site/index.html` 无法为多路由提供正确 canonical，且不属上线必需调整）；现有 `<title>`、`<meta name="description">`、`<meta name="color-scheme">`、favicon、`<html lang>` 与 `<head>` 首屏内联主题脚本保持不变；不新增外链资源；页脚 / 导航既有外链与视觉不变。

**4.7.4 页面与基线保持**

- 页面清单与路由（§7）、主题三态、中英双语、真实斗拱 logo、搜索与错误码交互、下载与版本页全部保持不变；不新增页面 / 路由 / Action；既有 `site` vitest 4 文件 32 用例与站点构建继续通过。**2027-01-02 视觉改版（用户指示）**：官网视觉改为「青墨」设计系统（见 §4.7.7），替代原 Material 3 暖色样式；仅改样式/布局/字体与首页装饰图形，不改数据、路由与交互契约。
- 部署文档与官网入口（非页面交互）：`site/README.md` 记录站点结构、视觉系统「青墨」、本地开发/构建/预览命令（`pnpm exec vite preview`）、项目与域名、Cloudflare Pages Git 集成自动部署与构建配置（无 GitHub Actions/Secrets）、`_redirects`/`_headers` 与 RUM 排除说明、安全纪律；`README.md` 追加官网入口 `https://dougong.tonyxyz.com`；`docs/help` 受影响说明（`zh/en modules/help`、`zh/en faq/common`）中英成对同步并更新 `updated: 2027-01-02`；`docs/RELEASING.md` 不改。

**4.7.5 上线核验（主会话门控后执行；只写公开域名与结果）**

| # | 核验项 | 通过标准 |
|---|--------|---------|
| V-01 | 中文首页 | `https://dougong.tonyxyz.com/` 可访问，标题 / 主题 / 导航正常 |
| V-02 | 英文首页 | `https://dougong.tonyxyz.com/en/` 可访问且内容 / `<html lang>` 正确 |
| V-03 | 文档页 | `/docs` 与文档 slug 页（如 `/docs/modules/help`）渲染正常 |
| V-04 | 下载/版本页 | `/download` 版本列表与安装 / 校验区块正常 |
| V-05 | 错误码大全页 | `/docs/error-codes` 目录与条目正常 |
| V-06 | 搜索 | 文档与错误码搜索可用（关键词经查询参数承载） |
| V-07 | 未知路径 404 | 未知路径返回 HTTP 404 状态并渲染站点 NotFound 页面（不白屏） |
| V-08 | HTTPS | 证书有效，无混合内容 |
| V-09 | 默认域名 | `https://dougong.pages.dev/` 可访问 |
| V-10 | 控制台 | 零控制台错误 |
| V-11 | 外链请求 | 零意外外链请求（仅本地资源） |
| V-12 | 主题与双语 | 三主题（跟随系统 / 浅色 / 深色）与中英切换可用（至少冒烟） |

> 记录只写公开域名、逐项通过/失败、验证方式与时间；不写账号 ID / Token / OAuth 凭证 / wrangler 配置 / 真实服务器信息；失败项阻断上线结论并修复复验，不臆造通过。

**4.7.6 上线约定页面 Action 对齐表**

| # | 触发 / 区块 | Action | 数据源 / 契约 | 说明 |
|---|------------|--------|--------------|------|
| 1 | 通过正式上线地址访问 `https://dougong.tonyxyz.com/` 或 `https://dougong.pages.dev/` | 无新增 Action（沿用 4.6 入口链路 1~23） | `site/dist` 静态资源；Cloudflare Pages 项目 `dougong` | 无 XHR / fetch；无新增接口 |
| 2 | 未知路径请求 | 无数据 Action → 4.5 NotFound 视图 | `site/dist/404.html`（= `index.html` 副本） | 已知 SPA 深链由 `site/public/_redirects` 200 内改写；未知路径 Cloudflare Pages 返回 HTTP 404 状态并渲染 `404.html` |
| 3 | 浏览器读取响应头 / 缓存 | 无页面 Action（托管层配置） | `site/public/_headers` → `site/dist/_headers` | 仅 Cloudflare Pages 生效；不改页面交互 |
| 4 | 主题 / 语言 / 搜索 / 错误码 / 下载 / 复制交互 | 同 v1.0（4.1~4.4 / 4.6） | 同 v1.0 生成数据与纯函数 | 无新增/变更 Action、无字段变化 |

**4.7.7 视觉系统改版（2027-01-02，v1.1 批注）**

- **设计方向**：「青墨」——从真实 logo 的朱砂 `#D9482B` 与墨青 `#2E3742`、以及「斗拱」木构图纸的承托结构提炼；冷灰青纸面（浅色）/ 深青墨面（深色），墨青主色负责交互，朱砂仅作小面积印章式强调（导航下划线、选中态、徽标、图纸印章），彻底替换原暖米+陶土配色的通用卡片风格。
- **字体**：标题用系统衬线栈（Noto Serif SC / Songti SC / SimSun / Georgia），正文与控件用系统无衬线栈（Roboto / Noto Sans SC / Microsoft YaHei），等宽用系统等宽栈；不加载任何外部字体。
- **图形与布局**：首页新增纯内联 SVG 斗拱立面图版 `site/src/components/DougongPlate.vue`（线条 + 朱砂「拱」印，`aria-hidden` 装饰）；首页为标题/图版双栏 hero + 深色终端安装条；功能与文档索引改为细分隔线网格/目录行，不使用圆角卡片堆叠；文档站侧栏/正文/目录用细线分隔，代码块统一深色终端块。
- **令牌与基线**：新增设计令牌 `site/src/styles/tokens.css`（`--md-*` + `--site-*`，浅/深两套；对比度达到 WCAG AA）；断点 1100 / 960 / 860 / 640 / 520px；保持三主题（跟随系统/浅/深）、中英双语、真实 logo、零遥测/零外链/零外部字体、键盘可达与 reduced-motion；既有 `site` vitest 4 文件 32 用例通过。

## 第 5 节 表单页

**无表单页 / 无提交 / 无登录**——官网没有表单提交、写操作、登录或账号入口；以下仅列出**只读查询控件**（不提交到服务器、无草稿态、无校验错误态、无「保存 / 提交 / 取消」按钮）：

| 控件 | 位置 | 绑定 | 行为与约束 |
|------|------|------|-----------|
| 首页搜索框 | 首页 Hero（4.1.3） | 输入本地状态 → `q` | `maxlength=128`；Enter / 搜索按钮提交；`trim()` 空 → 不跳转 + 提示「输入关键词后再搜索。」；非空 → `router.push('/docs?q=...')`（保留语言前缀） |
| 文档站搜索框 | 文档站布局顶部（4.2）；搜索结果视图内 | `q`（URL 唯一来源） | 搜索结果视图中输入 200ms 防抖 + `router.replace`；Enter 立即；空 → 回到分类总览；`maxlength=128` |
| 错误码关键词 | 错误码大全（4.3.2） | `keyword`（URL query） | 200ms 防抖 + `router.replace`；空 = 不过滤；`maxlength=128`；纯文本不执行 HTML |
| 码族 chips | 错误码大全（4.3.2） | `family`（URL query） | 单选（「全部码族」+ `errors.families`）；点击切换并 `router.replace`；非法值忽略 |
| 模块下拉 | 错误码大全（4.3.2） | `module`（URL query） | 原生 `<select>`；选项由 `errors.entries[].module` 去重；变化 `router.replace`；非法值忽略 |
| 主题三态菜单 | 全站顶栏（4.1.1） | `help_site_theme`（localStorage） | 选择即写 `dougong-site-theme` 并应用；不提交服务端；localStorage 不可用仅内存态 |
| 语言切换按钮 | 全站顶栏（4.1.1） | 路由前缀 | 生成等价目标语言路由；不提交；保留 slug / q / query / hash |

> 无表单分组、无条件显隐、无表单类型划分（不适用）；无「新增 / 编辑 / 删除」入口；无评论 / 反馈 / 订阅表单（OUT）。

## 第 6 节 详情页

**无独立于页面的「详情路由」**——详情内容由以下三处只读区块承载（无详情 API，无编辑 / 收藏 / 评论）：

- **文档详情（文档页 `/docs/:slug(.*)`）**：区块顺序为面包屑 → 标题 / 摘要 / 分类 / 更新日期 → 相关错误码 chips → 受控安全 HTML 正文（含标题锚点、代码块复制、表格横向滚动、引用提示块）→ 更新日志文档页附加「历史版本」区块 → 上一篇 / 下一篇；数据源 `HelpDoc`（字段：`slug`/`title`/`summary`/`category`/`updated`/`relatedErrorCodes`/`html`/`headings`/`prev`/`next`；`lang` 由路由语言确定；`modules` / `source` / `order` 不展示）与 `versions.releases`（仅 changelog）。详见 4.2.2。
- **错误码条目详情（错误码大全页内展开卡片）**：字段 `code` / `family` / `module` / `messageZh` / `messageEn`（始终同时展示）/ `meaningZh` 或 `meaningEn`（当前语言）/ `triggerZh` 或 `triggerEn` / `suggestionZh` 或 `suggestionEn` / `relatedInterfaces[]`；只读，无单独路由；直达链接通过 `#<code>` 定位并展开。详见 4.3.2。
- **版本发布说明（`/download` 版本卡展开区域）**：字段 `tag` / `date` / `latest`（徽标）/ `summary` 或 `summaryEn` / `notes` 或 `notesEn`（安全 HTML）/ `releaseUrl` / `assets[]`；倒序、最新置顶。详见 4.4.4。

**只读边界**：三处详情均无编辑、收藏、评论、评分、反馈、订阅入口；不显示内部维护字段（`source`、`order`、`schemaVersion`、`version`）；不显示任何凭据 / 真实服务器信息（内容构建期合规扫描 + 本稿示例仅公共仓库地址与错误码符号）。

## 第 7 节 路由定义

| 路由（zh-CN） | 路由（en-US） | name（zh / en） | 页面 / 视图 | meta |
|--------------|--------------|----------------|------------|------|
| `/` | `/en` | `site-home` / `site-home-en` | 首页（4.1） | `{ lang: 'zh-CN' }` / `{ lang: 'en-US' }` |
| `/docs`（可带 `?q=`） | `/en/docs`（可带 `?q=`） | `site-docs` / `site-docs-en` | 文档分类总览 / 搜索结果（4.2.1 / 4.2.3） | `{ lang: 'zh-CN' }` / `{ lang: 'en-US' }` |
| `/docs/error-codes` | `/en/docs/error-codes` | `site-error-codes` / `site-error-codes-en` | 错误码大全（4.3） | `{ lang: 'zh-CN' }` / `{ lang: 'en-US' }`；**声明在 `/docs/:slug(.*)` 之前** |
| `/docs/:slug(.*)` | `/en/docs/:slug(.*)` | `site-doc` / `site-doc-en` | 文档阅读（含参考 / 指南 / 更新日志 / 迁移指南；4.2.2） | `{ lang: 'zh-CN' }` / `{ lang: 'en-US' }`；`slug` 可含 `/`（如 `modules/account-auth`） |
| `/download` | `/en/download` | `site-download` / `site-download-en` | 下载与版本（4.4） | `{ lang: 'zh-CN' }` / `{ lang: 'en-US' }`；支持 hash `#install` / `#verify` / `#versions` |
| `/:pathMatch(.*)*` | 同左（catch-all 覆盖 `/en/...` 与未知前缀） | `site-not-found` | 404 视图（4.5）；未知文档 slug 在文档页判定后复用同一视图 | 无 `lang`（组件按路径是否以 `/en` 开头判定英文 / 否则中文） |

- **路由模式**：`createWebHistory(import.meta.env.BASE_URL)`；契约路由 `/docs/:slug` 与 `/en/docs/:slug` 的 `slug` 可含 `/`（如 `modules/account-auth`），在 vue-router 4 中由 `/docs/:slug(.*)` 与 `/en/docs/:slug(.*)` 等价承载，对外 URL 形态不变；`vite.config.ts` 的 `base` 取 `SITE_BASE`（未设置时 `/`）；路由 path 为不带 base 的应用内路径；站内硬编码链接通过 `router.push` 或 `BASE_URL` 拼接；**v1.1 正式上线使用默认 `SITE_BASE=/` 与根域名（不设子路径）；Cloudflare Pages 对未知路径返回 HTTP 404 状态并由 `site/dist/404.html`（`index.html` 副本）渲染 404 视图（4.5 / 4.7.2，核验项 V-07）；`SITE_BASE` 子路径仅保留为构建期可选能力、不用于本次上线**。
- **路由顺序**：`/docs/error-codes`（及 `/en/docs/error-codes`）静态段路由先于 `/docs/:slug(.*)` 注册（vue-router 4 静态段优先级更高，双保险）；`/:pathMatch(.*)*` 最后注册。
- **守卫**：**无登录 / 无权限守卫**（公开只读）；`router.afterEach`（或 `route` watch）统一更新 `<html lang>`（`zh-CN` / `en`）与 `document.title`（zh `{页面标题} · 斗拱面板`、en `{页面标题} · Dougong Panel`；文档页取 `doc.title`，错误码 / 下载 / 首页 / 404 取 UI 字典对应标题）；切换语言用 `router.push` 保持等价页面位置（4.1.1 表），不整页刷新。
- **滚动行为**：`scrollBehavior(to, from, savedPosition)`：`savedPosition` 优先（后退恢复位置）；`to.hash` 存在 → 等渲染后 `scrollIntoView` 到 `document.getElementById(hash.slice(1))`（找不到则不动）；否则回到顶部；`prefers-reduced-motion` 时 `behavior: 'auto'`。
- **站内链接改写（D4 默认 D4-G7）**：构建期 `--target site` 把文档内相对链接改写为当前语言前缀 `/docs/<slug>` / `/en/docs/<slug>`（C-7）；文档页与发布说明渲染后对站内链接补 `BASE_URL` 并由容器委托点击走 SPA 路由（详见 4.2.2）；外链仅白名单并带 `target="_blank" rel="noopener noreferrer"`。
- **顶栏导航与站点入口**：首页 `/`、文档 `/docs`、下载 `/download`（en 对应 `/en`、`/en/docs`、`/en/download`）；语言切换按钮与主题按钮不占路由；无侧边全局菜单、无登录 / 账户入口。**v1.1 增量**：官网正式上线公开地址 `https://dougong.tonyxyz.com`（默认域名 `https://dougong.pages.dev` 并存）；导航 / 页脚既有外链与视觉保持不变（4.7.3）；无新增路由或入口。

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | Action ↔ `api-help.md` v1.0 / v1.1 / `help-frontend-contract.md` v1.0 / v1.1 一一对应（S7） | ✅ **0 个新增 HTTP 接口 ↔ 0 个 HTTP Action**（`api-help` D-01 / §3.1；v1.1 §3.7 部署契约为非 HTTP，不新增 Action）；官网 0 XHR / fetch；10 个官网生成数据文件（`meta.json`、`nav.zh-CN.json`、`nav.en-US.json`、`docs.zh-CN.json`、`docs.en-US.json`、`errors.json`、`search.zh-CN.json`、`search.en-US.json`、`versions.json`、`download-guide.json`）全部映射到 7 个数据 Action；3 个纯函数逐字一致；2 项浏览器本地能力（`dougong-site-theme`、剪贴板）；v1.1 无新增生成数据文件 / TS 字段 / Action；无未覆盖契约、无虚构接口 / 字段 |
| 2 | 枚举 ↔ `04-business-enum.md` 定稿（S8） | ✅ `help_doc_category`（9 值）/ `help_doc_lang`（2 值）/ `help_site_theme`（3 值）逐值一致；无内联重定义、无其他业务枚举；非字典常量在第 3 节声明 |
| 3 | POST / CSRF | ✅ 0 个 POST、0 个写操作、0 CSRF；所有 Action 无网络请求（浏览器本地能力仅 localStorage / 剪贴板） |
| 4 | 字段零臆造（逐字段对照 §3.5 TS 类型） | ✅ `HelpMeta`（`docCount` / `errorCount` / `categories`）；`HelpNav`（`categories[].{category,title,order,docs[].{slug,title,summary,order,updated}}`）；`HelpDoc`（`slug` / `title` / `summary` / `category` / `updated` / `relatedErrorCodes` / `html` / `headings` / `prev` / `next`；`modules` / `source` / `order` / `lang` 不展示）；`HelpErrorCodeEntry`（`code` / `family` / `module` / `messageZh` / `messageEn` / `meaningZh` / `meaningEn` / `triggerZh` / `triggerEn` / `suggestionZh` / `suggestionEn` / `relatedInterfaces` / `order` 仅排序）；`HelpSearchResult`（`type` / `score` 仅内部排序不展示 / `code` / `family` / `module` / `title` / `excerpt` 或 `slug` / `category`）；`HelpReleaseEntry`（`tag` / `version` 不单独展示 / `date` / `notes` / `notesEn` / `summary` / `summaryEn` / `releaseUrl` / `assets[].{name,url}` / `latest`）；`HelpDownloadGuide`（`installCommand` / `upgradeCommand` / `upgradeNote` / `mirrorExamples[].{label,command,note}` / `requirements` / `afterInstall` / `verification.{summary,identity,issuer,steps[].{title,detail},skipEnv,skipNote,manualCommands[].{title,command}}`）；无新增数据字段（UI 字典键以 `ui.` 前缀区分） |
| 5 | 错误处理与错误码 | ✅ 官网 0 运行时业务错误码、0 接口错误；空态 / 错误态 / 降级按 `help-frontend-contract` §4.8 与 `api-help` §3.5 错误处理表逐项落地（4.1~4.5）；无自造错误码；不展示面板 `AUTH_*` / `RATE_LIMITED` |
| 6 | 角色与只读边界（FL 访客章 12 菜单行 / FR-17~28） | ✅ S-99-01 → 4.1.1；S-99-02 → 4.1.1 / 4.1.4；S-99-03 → 4.1.1；S-100-01 → 4.1.2；S-100-02 → 4.1.3；S-101-01 → 4.2.1 / 4.2.2；S-101-02 → 4.2.3；S-101-03 → 4.3；S-101-04 → 4.2.2 / 4.4.4；S-102-01 → 4.4.4；S-102-02 → 4.4.2；S-102-03 → 4.4.3；无登录、无写操作、无权限键、无审计 |
| 7 | 全站外壳（FR-17） | ✅ 真实斗拱 logo 32px 同源；`lucide-vue-next` 真实导出名（代码阶段 `vue-tsc` 校验）+ 统一对齐容器；导航高亮 `aria-current`；语言 / 主题按钮 40×40；响应式 860 / 520；外链白名单 + `rel="noopener noreferrer"` + 新窗口提示；页脚分组链接 |
| 8 | 主题（FR-18） | ✅ `help_site_theme` 三态；localStorage `dougong-site-theme`；首屏内联脚本无闪烁；`system` 跟随 `matchMedia`；深色 logo 深色块转浅色；降级：localStorage 不可用 → 会话内存态、无 matchMedia → light、脚本异常 → light；不写服务端 |
| 9 | 双语（FR-19） | ✅ 中文 `/`、英文 `/en/`；等价路由映射表（4.1.1）；`<html lang>` 与 `document.title` 更新；`nav/docs/search` 按语言取数；`errors` / `versions` / `download-guide` 按语言字段取；UI 字典键集 / 占位符一致（构建校验）；缺译文提示 + 回退中文 |
| 10 | 首页边界（FR-20 / FR-21） | ✅ 首页仅 Hero（标语 / 简介 / 安装命令 / 最新版本 / 校验入口）/ 功能卡片（9 张已发布功能）/ 文档入口卡片（9 类）/ 搜索框；**无错误码列表 / 表格 / 条目**；空搜索不跳转并提示；响应式网格 3 / 2 / 1 列 |
| 11 | 文档站与文档页（FR-22） | ✅ 分类总览 + 侧栏 280px + 正文 + 页内目录 220px（≥960px）；面包屑 / 标题 / 摘要 / 更新日期 / 正文安全 HTML / 相关错误码 / 上下篇；代码块复制 DOM 注入；表格横向滚动；`blockquote` 提示块；标题锚点 `h-<n>`；slug 不存在 → 404；只渲染构建安全 HTML、不接受用户输入、不运行时解析 Markdown |
| 12 | 文档搜索（FR-23） | ✅ `searchHelp` 同一算法（分值 / 排序 / 上限 50 / 查询上限 128）；`/docs?q=`；200ms 防抖 + `router.replace`；错误码组在前、文档组在后；高亮先转义再 `<mark>`；空查询 / 无结果引导；不记录搜索词、不 `console.log` |
| 13 | 错误码大全（FR-24） | ✅ 静态路由先于 `:slug(.*)`；`filterErrorCodes` + `groupErrorCodes`；`family` / `module` / `keyword` query 同步；非法筛选忽略；`#<code>` 直达展开 + 滚动；无效码空态提示不报错；条目详情同时展示 `messageZh` / `messageEn` + 当前语言释义 + `relatedInterfaces`；只读 |
| 14 | 下载与版本（FR-26~28） | ✅ `versions.releases` 倒序；最新置顶 / 徽标；首屏 5 个 + 「显示全部版本」；摘要 + 展开安全 HTML（当前语言 `notes` / `notesEn`）；`releaseUrl` + 6 个产物链接外链新窗口；`download-guide` 安装 / 升级 / 镜像 / 要求 / 安装后 / 校验签名全字段；不调 GitHub API；不虚构哈希 / 产物名；空版本不编造 |
| 15 | 404 与静态部署 | ✅ 未知路径 / 未知语言前缀 / 未知 slug → 404 视图，不自动重定向；**正式上线 Cloudflare Pages 未知路径返回 HTTP 404 状态并由 `404.html` 渲染 404 视图（4.5 / 4.7.2；V-07）；已知 SPA 深链由 `site/public/_redirects` 200 内改写、未知路径仍 404.html 404；正式上线 `SITE_BASE=/` 根域名**；`404.html` 回退机制同 v1.0；未知前缀中文 404；文档链接补 `BASE_URL` |
| 16 | 复制与降级 | ✅ 全部代码块 / 命令 / 错误码链接复制走 `copyText`；成功 1.5s 反馈；失败选中文本 + 手动复制提示；不阻断阅读 |
| 17 | 零外呼 / 安全 / 隐私 | ✅ 构建产物无外部字体 / 脚本 / CDN / 图标字体 / 第三方文档平台运行时；0 XHR / fetch；外链仅白名单（`github.com/xyztony999/dougong` 仓库前缀放行仓库内公开链接含 `/blob/main/LICENSE`、`/issues`、`/security/advisories`、Releases；`raw.githubusercontent.com/xyztony999/dougong/` 前缀放行安装脚本等 raw 文件；`token.actions.githubusercontent.com` 主机精确匹配；**v1.1 扩展正式官网站点主机 `dougong.tonyxyz.com`、`dougong.pages.dev`（https + 主机精确匹配）**；仅 `https`）由用户点击；localStorage 仅主题键；无 Cookie / 统计 / 搜索词存储；无真实服务器信息 / 凭据 / 私钥；示例仅 `example.com` / `203.0.113.10`；**v1.1：`site/public/_headers` 无外链、不设 CSP；页面不新增外部资源** |
| 18 | 无障碍与响应式 | ✅ 语义化 landmark；`跳到正文`；`:focus-visible` 2px 焦点环；抽屉 / 菜单 / 折叠 / 筛选 chips 键盘与 aria；`aria-expanded` / `aria-current` / `aria-pressed`；`prefers-reduced-motion`；断点 860 / 520；图标容器 `inline-flex` 对齐（AA 附录E E.6） |
| 19 | 跨端一致性（C-1~C-9） | ✅ 与面板共用同一源与构建脚本输出（`meta` / `nav` / `docs` / `errors` / `search` 结构一致；官网多 `versions` / `download-guide`）；搜索算法同一契约；高亮纯文本转义；文档链接按目标前缀改写；静态构建无外部资源；**v1.1：C-9 部署契约一致性（api-help §3.7 ↔ help-frontend-contract §4.9 ↔ deploy-site ↔ site/README ↔ `_headers` ↔ 白名单）** |
| 20 | 跨模块边界（XM） | ✅ 官网不依赖 XM-1（面板菜单 / 路由挂载归面板帮助）；同源复用 logo / 字体 / 发布资产（XM-6）；不调用面板既有接口、不新增权限键 / 审计码 / 错误码；**v1.1：XM-8 Cloudflare Pages（托管目标，ACL 外部平台）、XM-9 GitHub Actions + GitHub Secrets（`deploy-site`，遵奉外部 CI）、XM-10 仓库文档与配置资产（`site/README.md`/README 入口/docs-help 中英同步/`_headers`/白名单/`.gitignore`）** |
| 21 | 契约一致性（Gate 1 修复轮后 + v1.1） | ✅ `api-help.md` §3.6.2「版本清单生成」已收敛为确定契约：`assets[]` 固定 6 项（`dougong-linux-amd64.tar.gz`、`dougong-linux-amd64.tar.gz.sigstore.json`、`dougong-linux-arm64.tar.gz`、`dougong-linux-arm64.tar.gz.sigstore.json`、`sha256sums.txt`、`sha256sums.txt.sigstore.json`），与 §4.4.1 及 `.github/workflows/release.yml` 第 59–61、91–96 行一致；下载说明校验（`upgradeCommand === installCommand` 严格相等、64 位 hex 字面量命中即失败）与测试契约（`node --test scripts/help/__tests__/`）同 §3.6.2；**v1.1：`api-help.md` v1.1 §3.7 / `help-frontend-contract.md` v1.1 §4.9 部署与上线契约已对齐并同步至本稿 §4.7（公开地址、404/SPA 回退、`_headers` 头与缓存、canonical/OG 不新增、上线核验 V-01~V-12、无新增页面/Action/字段）**；本稿按契约执行，无草稿推演或未定措辞 |
| 22 | 上线约定与安全响应头（v1.1 增量） | ✅ 公开地址 `https://dougong.tonyxyz.com`（默认 `https://dougong.pages.dev` 并存）、Cloudflare Pages 项目 `dougong`（main、纯静态）、`deploy-site` 自动部署（无 token 只构建跳过部署并提示）；`404.html` 回退与 HTTP 404 状态；`site/public/_headers` 四个安全头 + 缓存策略（无 CSP、无外链，与 api-help §3.7.4 逐条一致）；canonical/OG 不新增；三主题/中英/真实 logo/M3/路由/既有 32 用例不变；**无新增页面/路由/Action/字段**；V-01~V-12 核验项与记录纪律见 §4.7.5 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.0 | 2026-12-26 | initial | 首次生成（访客视角；数据源 `api-help.md` v1.0 / `help-frontend-contract.md` v1.0 / `prd-help.md` v1.0 FR-17~28 / FL v1.0 访客章 12 菜单行）：官网静态站 5 类路由（`/`、`/docs`、`/docs/error-codes`、`/docs/:slug(.*)`、`/download`）+ `/en/` 镜像 + 404（`/:pathMatch(.*)*`）；**0 新增 HTTP 接口 / 0 XHR / 0 写操作 / 0 CSRF**；10 个生成数据文件 → 7 个数据 Action；3 个纯函数 `searchHelp` / `filterErrorCodes` / `groupErrorCodes` 逐字对齐；2 项浏览器本地能力（`dougong-site-theme`、剪贴板）；全站外壳 / 三态主题无闪烁 / 中英双语等价路由 / 首页 Hero 与安装命令 / 9 功能卡片 / 9 类文档入口卡片（首页不展示错误码列表）/ 文档站侧栏 + 文档页 + 页内目录 + 搜索 / 错误码大全筛选分组 + `#<code>` 直达 + 条目展开 / 下载与版本（安装、升级、镜像、校验签名、版本列表首屏 5 + 展开）/ 404；7 项交互确认默认与 D4-G1~D4-G16 列于「待复核」；FX 质量清单与输出校验见第 10 节；**2026-12-26 用户复核：⚠️A1~A16 与全部默认项按默认口径确认** |
| v1.0（Gate 1 修复轮，不升版本） | 2026-12-26 | rule_changed（文档同步） | Gate 1 FAIL 修复：§4.3.1 写死「筛选变化保留当前有效 hash 不变；新点击条目不修改 hash，仅「复制链接」生成含 `#<code>` 的 URL（不强制跳转）；无效 `#code` 显示可关闭提示条且不自动清除 hash」并删除草稿推演；§3 / 页脚外链白名单改为仓库前缀 / 主机精确匹配（LICENSE 等仓库内公开链接放行）；§4.2.3 / §4.3.2 同步搜索分词 / 匹配边界口径；§8 / 10.2 / 待复核清理旧契约说明并改记已对齐；§10.3 改为「临时脚本未入库、不可复跑」并注明脚本范围；D4-G3 / D4-G16 同步 |
| v1.1 | 2027-01-02 | rule_added / rule_changed | 官网发布上线增量（依据 D0 d0-clarification-site-deploy-2027-01-02.md 用户拍板、prd-help v1.1 FR-29~36、api-help v1.1 §3.7、help-frontend-contract v1.1 §4.9、D1 v1.1 ⚠️A17~A22）：**无新增页面 / 路由 / Action / 字段 / 可视交互**；§1 模块元信息补上线形态与公开地址；§2 声明上线契约为非 HTTP、不新增 Action（Action 表 A/B/C 不变）；§3 外链白名单扩展官方站点主机（`dougong.tonyxyz.com` / `dougong.pages.dev`）并补部署常量；**§4.7 上线约定与安全响应头**（公开地址与托管目标、404/SPA 回退、`site/public/_headers` 四个安全头与缓存策略、canonical/OG 不新增、页面与基线保持、上线核验 V-01~V-12 与记录纪律、上线约定页面 Action 对齐表）；§4.5 / §4.6 / §7 同步 Cloudflare Pages 404 行为与正式上线 `SITE_BASE=/`；§8 +第 22 项并同步外链 / 跨端 C-9 / 跨模块 XM-8~XM-10 / 契约一致性；§10.1/10.2/10.3 同步；待复核新增 2027-01-02 增量 7 项交互确认默认（沿用 v1.0）与 D4-G17~D4-G20 |
| v1.1（Gate 1 修复轮，不升版本） | 2027-01-02 | rule_changed（文档同步） | Gate 1 FAIL/WARN 修复：F-01 `HELP_DEPLOY_PATHS` 8→9 项（增补 `.github/workflows/release.yml`），§3 常量、§4.7.1 自动部署行、XM-9 同步；W-03 §4.7.5 上线核验拆为 V-01~V-12（V-10 控制台 / V-11 外链请求 / V-12 主题与双语，与 api-help §3.7.6 ①~⑫、help-frontend-contract §4.9.5 逐项对齐），§1 / §8 第 21~22 项 / §10.2 / 待复核 D4-G19 与全稿 V-01~V-12 引用同步；无新增页面 / 路由 / Action / 字段，Action 表 A/B/C 不变 |
| v1.1（2027-01-02 批注修正，不升版本） | 2027-01-02 | 用户批注与视觉要求：① 自动部署改为 Cloudflare Pages Git 集成（无 GitHub Actions/Secrets；§4.7.1、首次上线已更新）；② 新增 §4.7.7「青墨」视觉系统改版并同步 §4.7.4 基线说明；无新增页面 / 路由 / Action / 字段，Action 表 A/B/C 不变 |
| v1.1（上线实测修正，不升版本） | 2027-01-02 | 上线实测修正：① 新增 `site/public/_redirects` 已知 SPA 深链 200 内改写（未知路径仍 404，4.7.2 / §8 第 15 项 / D4-G18 同步）；② 自定义域名以主机级 disable_rum Configuration Rule 排除 Cloudflare RUM 注入保持零外链（4.7.2 / D4-G18）；不改前端路由/Action/页面 |

## 第 10 节 FX 质量清单与输出校验

### 10.1 FX 质量清单（分册 9 节结构逐节落实）

> FX-001~FX-141 逐条清单文件未随引擎 payload 发布（全仓既有先例）。本节按分册 9 节结构与编号范围逐节自查（访客视角适用项），并以第 8 节全局一致性自查 + 10.2 输出校验替代可机械执行部分；全量 141 项留待 Gate 1 validation 执行。

| 章节 | 编号范围 | 项数 | 落实与结果 |
|------|---------|------|-----------|
| 第 1 节 模块元信息 | FX-001~005 | 5 | ✅ 5/5——模块编码 / 访客用户类型 / 唯一数据源版本 / 业务类型（工具类只读，三型不适用有据）与页面类型 hybrid / 组件体系（独立 Vue3 + M3、lucide 真实导出名约束）齐备；只读与隐私边界列明 |
| 第 2 节 Action 定义 | FX-006~016 | 11 | ✅ 11/11（0 HTTP 新增的等价落实）——0 HTTP Action 声明 + 7 数据 Action（10 文件）+ 3 纯函数 + 2 浏览器本地能力；S7 对账；0 POST / CSRF；刷新纪律 6 行；operList 不适用；UI 本地动作声明；逐页 Action 对齐表（4.1.4 / 4.2.4 / 4.3.3 / 4.4.5）；入口链路总表 4.6（24 条，含 v1.1 正式上线地址访问）；无虚构接口 / 字段 |
| 第 3 节 字典 Key 清单 | FX-017~020 | 4 | ✅ 4/4——3 枚举与池同值（S8）；非字典常量 / 集合全列；状态颜色不适用 + M3 令牌引用口径；度量与格式化规则（日期原样、按语言字段、空值「—」、无写死颜色） |
| 第 4 节 列表页 | FX-021~051 | 31 | ✅ 31/31（访客页面区块适用项）——全站外壳（顶栏 / 页脚 / 主题 / 语言 / 响应式抽屉 / 无障碍）、首页 Hero / 安装命令 / 功能卡片 / 文档入口卡片 / 搜索、文档站布局 / 分类总览 / 文档阅读 / 页内目录 / 搜索、错误码大全筛选 / 分组 / 展开详情 / 直达、下载与版本（安装 / 升级 / 镜像 / 要求 / 安装后 / 校验签名 / 版本列表 / 首屏 5 + 显示全部）、404；每页含空态 / 错误态 / 降级 / 响应式 / Action 对齐表；「表格列」以分组卡片字段表替代并说明（无分页表格）；**v1.1 新增 4.7 上线约定与安全响应头（公开地址 / 404 行为 / `_headers` / 不新增 canonical-OG / 上线核验 / 上线约定 Action 对齐表）** |
| 第 5 节 表单页 | FX-052~112 | 61 | ✅ N/A 有据——官网无表单提交、无登录、无写操作；第 5 节列出 7 类只读查询控件（搜索框 / 关键词 / 码族 chips / 模块 select / 主题菜单 / 语言按钮）及其行为与约束；独立表单路由 / 草稿态 / 分步表单 / 保存提交按钮均不适用 |
| 第 6 节 详情页 | FX-113~121 | 9 | ✅ 9/9——文档详情（4.2.2 区块 / 字段）、错误码条目展开详情（4.3.2 六区块字段）、版本发布说明（4.4.4）；无独立详情路由 / 无详情 API 已声明；只读边界 |
| 第 7 节 路由定义 | FX-122~125 | 4 | ✅ 4/4——zh / en 路由表（5 类 + catch-all）、name、meta `lang`、静态路由先于 `:slug(.*)`、`createWebHistory(BASE_URL)`、无守卫、`scrollBehavior`、`SITE_BASE`（**v1.1 正式上线默认 `/` 根域名**）、`404.html` 回退（**v1.1：Cloudflare Pages 未知路径 HTTP 404 状态 + `404.html` 渲染 404 视图**）、文档链接前缀改写；v1.1 无新增路由 |
| 第 8 节 全局一致性 | FX-126~137 | 12 | ✅ 12/12——第 8 节 22 项检查覆盖 S7 / S8 / CSRF / 字段零臆造 / 错误处理 / 12 菜单行覆盖 / 外壳 / 主题 / 双语 / 首页边界 / 文档站 / 搜索 / 错误码 / 下载 / 404 / 复制 / 零外呼隐私 / 无障碍 / 跨端一致性 C-1~C-9 / 跨模块边界 XM-1~XM-10 / 契约一致性 / **v1.1 上线约定与安全响应头（第 22 项）** |
| 第 9 节 文档版本与变更记录 | FX-138~141 | 4 | ✅ 4/4——版本 v1.1、日期 2027-01-02、变更类型 initial（v1.0）与 Gate 1 修复轮 `rule_changed` 行、**v1.1 `rule_added / rule_changed` 行**、变更说明与数据源；头部最后更新与第 9 节一致 |

### 10.2 输出校验（本稿机械自查）

| # | 检查 | 结果 |
|---|------|------|
| 1 | 路由 ↔ 契约：zh 5 类路由（`/`、`/docs`、`/docs/error-codes`、`/docs/:slug(.*)`、`/download`）与 `/en/` 镜像 + catch-all；`/docs/error-codes` 声明在 `/docs/:slug(.*)` 之前；与 `api-help.md` §4.2 / `help-frontend-contract.md` §4.2 一致；FR-17~28 全部有落点 | ✅（详见 10.3 核验输出） |
| 2 | Action / 数据 ↔ 契约：0 HTTP Action；10 个官网生成数据文件全部引用且无额外文件；3 个纯函数签名与 §3.5 逐字一致；无 `fetch` / `XMLHttpRequest` / `/help/...` HTTP 调用；无 CSRF / POST | ✅ |
| 3 | 字段零臆造：第 8 节第 4 项逐类型核对；`assets[]` 6 项资产名逐字与 §4.4.1 / `release.yml` 一致；无 `source` / `order` / `schemaVersion` / `version` 展示；UI 字典键统一 `ui.` 前缀与数据字段区分 | ✅ |
| 4 | 枚举：`help_doc_category` 9 值 / `help_doc_lang` 2 值 / `help_site_theme` 3 值逐值等于 `04-business-enum.md`；无内联重定义 | ✅ |
| 5 | 12 个访客菜单行（S-99-01~03、S-100-01~02、S-101-01~04、S-102-01~03）逐项映射到第 4 节；FR-17~28 逐条覆盖 | ✅ |
| 6 | 章节齐全：头部属性表 + 第 1~10 节 + 待复核；第 9 节含 v1.0 initial 行、v1.0（Gate 1 修复轮，不升版本）行与 v1.1（2027-01-02 官网发布上线增量）行；头部最后更新 2027-01-02；无空模板 / 待办 / 占位标记 | ✅ |
| 7 | 用户可见文案为直白中文（ER-04），无 emoji / 感叹号堆叠；未出现真实服务器地址 / 凭据 / 私钥 / 真实路径（ER-05）；外链仅契约白名单 / 公共仓库；示例仅 `example.com` / `203.0.113.10` | ✅ |
| 8 | 表格列数一致、无未转义竖线；无 markdown 语法错误（标题层级、代码块闭合） | ✅（脚本校验，详见 10.3） |
| 9 | 契约一致性：`api-help.md` §3.6.2 版本清单生成行已收敛为确定契约（`assets[]` 固定 6 项，与 §4.4.1 / `release.yml` 第 59–61、91–96 行一致）；下载说明校验与 `node --test scripts/help/__tests__/` 测试契约已同步；第 8 节第 21 项与待复核 D4-G16 一致 | ✅ |
| 10 | 上线约定与安全响应头（v1.1）：§4.7 / §8 第 22 项与 `api-help.md` v1.1 §3.7（D-17~D-21）及 `help-frontend-contract.md` v1.1 §4.9 逐项一致：公开地址 `https://dougong.tonyxyz.com`（默认 `https://dougong.pages.dev`）、Cloudflare Pages 项目 `dougong`（main、纯静态）、`deploy-site` 流水线摘要、404/SPA 回退（已知 SPA 深链由 `site/public/_redirects` 200 内改写；未知路径 HTTP 404 状态 + `404.html`）、自定义域名主机级 disable_rum 排除 Cloudflare RUM 注入、`_headers` 四个安全头 + 缓存策略（无 CSP、无外链）、canonical/OG 不新增、页面基线保持、V-01~V-12 核验项与记录纪律；无新增页面 / 路由 / Action / 字段 | ✅（脚本校验，详见 10.3） |

### 10.3 自检结论（临时脚本未入库、不可复跑）

本稿自检使用系统临时目录脚本 `E:/Temp/validate_d4_help.py`（**未入库、不可复跑**，不属于仓库产物；2027-01-02 新增，覆盖 v1.1 增量）；当次记录：`python -I -X utf8 E:/Temp/validate_d4_help.py` → `PASSED: 261`、`FAILED: 0`、`ALL PASS`（临时脚本未入库、不可复跑；v1.0 轮次自检为历史记录，本轮以本脚本重新核验）。脚本范围仅覆盖：头部属性表 / 唯一数据源 v1.1 / 第 9 节 v1.1 行 / 10.1~10.3 版本与日期、章节 1~10 + 待复核、Action 表 A/B/C 行数（7 / 3 / 2）与 4.6 入口链路 24 条、4.7.1~4.7.6 与 V-01~V-12、`_headers` 四个安全头与缓存值、待复核增量 7 项交互确认与 D4-G17~D4-G20、XM-8~XM-10、表格列一致与代码块闭合、占位 / 敏感模式（32 位十六进制、Bearer、`CLOUDFLARE_*` 赋值、JWT、邮箱）、错字与旧口径扫描；**不覆盖**：浏览器渲染、真实构建 / 单测 / `make help-check` 运行、线上核验 V-01~V-12（主会话门控后执行）、视觉检查（留待代码阶段与 Gate 1 validation / Gate 2 复核）。本表第 1~10 项为当次核对记录；复核判据与命令见 10.2。

## 待复核（无人值守默认项）

> 本节为 D4 在无人值守下按 `api-help.md` v1.0、`help-frontend-contract.md` v1.0、`prd-help.md` v1.0、FL v1.0、AA 附录E 与 go-vue3 栈规约取的全部默认；无 ADR 冲突项。本文件共列 **7 项交互确认默认 + 16 项 D4 自行裁定默认（D4-G1~D4-G16）**。**2026-12-26 用户复核：全部按默认口径确认（⚠️A1~A16、7 项交互确认默认与 D4-G1~D4-G16 均不改判）。** **2027-01-02 增量（官网发布上线）：无新增页面 / 路由 / Action / 可视交互；7 项交互确认按栈规约默认沿用 v1.0 且增量无变化（逐项见下）；新增 D4-G17~D4-G20（上线约定默认，待复核）；⚠️A17~A22 设计默认待复核。**

### 7 项交互确认默认（分册 Step 4；访客视角）

| # | 确认项 | 取值（默认） | 依据 |
|---|--------|-------------|------|
| 1 | 模块元信息 | 模块编码 help；用户类型 guest；业务类型=内容 / 工具型只读（三类业务单据均不适用）；页面类型=hybrid；组件体系=独立 Vue3 + 自建 M3 组件 + lucide-vue-next | api 1.4 / D-12 / FL 访客章 / 分册 2.2 |
| 2 | 查询条件 | 文档搜索 `q`（`/docs?q=` 或 `/en/docs?q=`）；错误码大全 `family` / `module` / `keyword`（query）+ 直达 hash `#<code>`；无服务端查询、无分页 | api §3.5 / §4.2 |
| 3 | 表格列 / 列表结构 | 官网不使用分页表格：错误码按码族 → 模块 → 条目分组卡片 + 展开详情（字段见 4.3.2）；版本卡片列表（字段见 4.4.4）；文档列表行（标题 / 摘要 / 更新日期，见 4.2.1） | api §4.1 / §4.2 / §4.4；分册 3.1（无分页数据表，等价映射） |
| 4 | operList | **不适用**（无 API / 无 operList 字段 / 无权限按钮）；全部按钮为本地只读交互（复制、展开 / 收起、筛选、主题 / 语言、跳转）；无写入口、无负空间 | api §3.3 / §3.5；第 2 节 |
| 5 | 表单分组 | 无表单提交；只读查询控件 7 类见第 5 节；无保存 / 提交 / 取消按钮 | api §3.5；第 5 节 |
| 6 | 详情 Card | 文档页（4.2.2 区块）；错误码条目展开详情（4.3.2 六区块）；版本发布说明（4.4.4）；无独立详情路由 | api §4.1~§4.5；第 6 节 |
| 7 | 页面类型覆盖 | hybrid（多路由页面区块组合）；不采用 code 型；不设独立表单路由；文档页 `/docs/:slug` 即文档详情页 | 分册 2.2 |

### D4 自行裁定的默认（访客视角；D4-G1~D4-G16）

| # | 默认项 | 取值 | 理由 |
|---|--------|------|------|
| D4-G1 | 官网路由与 404 | zh：`/`、`/docs`、`/docs/error-codes`、`/docs/:slug(.*)`、`/download`；en：对应 `/en/` 前缀；`/:pathMatch(.*)*` 兜底 404；`/docs/error-codes` 先于 `/docs/:slug(.*)` 注册；未知路径 / 未知语言前缀不自动重定向（未知前缀按中文 404） | api §4.2 路由表；vue-router 4 静态优先；静态托管 `404.html` 回退 |
| D4-G2 | 文档搜索路由与交互 | 复用 `/docs?q=`（不新增 `/docs/search` 路由）；`q` 为空白展示分类总览；搜索结果视图输入 200ms 防抖 + `router.replace`；Enter 立即；空提交不跳转并提示；结果错误码组在前、文档组在后；上限 50 超出提示；URL 为关键词唯一来源 | PRD FR-21 / FR-23（关键词由 `/docs?q=` 承载，D4-G2 已定）；契约路由表；减少路由面 |
| D4-G3 | 错误码大全交互 | 列表内展开条目卡片（不用抽屉 / 独立详情路由）；`#<CODE>` 直达自动展开 + 滚动；**无效 `#code` 在列表顶部显示可关闭提示条且不自动清除 hash（提示条关闭后筛选与列表保留）**；筛选 `family` / `module` / `keyword` 经 query 携带并 `router.replace` 同步（关键词 200ms 防抖），**保留当前有效 hash 不变**；非法筛选值忽略且不生效；**新点击条目（展开 / 收起）不修改 hash**；仅条目「复制链接」生成含 `#<code>` 的完整 URL（不强制跳转、不改地址栏）；条目详情同时展示 `messageZh` + `messageEn`，释义按当前语言取；`relatedInterfaces` 为空显示「—」且不自动加链接 | api §3.5 错误码查询契约（直达 `/docs/error-codes#<code>`）；FR-24 中英固定文案；help-frontend-contract §4.6 |
| D4-G4 | 主题切换交互 | 顶栏 40×40 圆形图标按钮 + 下拉菜单三态（「跟随系统 / 浅色 / 深色」，`role="menuitemradio"`，`aria-checked`）；缺省 / 非法 → `system`；写入 localStorage `dougong-site-theme`；`system` 监听 `matchMedia` 变化；首屏内联同步脚本无闪烁；localStorage 不可用仅会话内存态；无 `matchMedia` → `light`；脚本异常 → `light` | api D-12 / §3.5；AA 附录E E.5（D4-G4 已定：三态下拉菜单）；契约 §4.4 |
| D4-G5 | 首页 Hero 与文案 | 主 CTA「浏览文档」→ `/docs`；次 CTA「下载与版本」→ `/download`；安装命令取 `installCommand`；最新版本入口取 `versions.latest` → `/download#versions`（`latest` 为 null 不渲染）；校验说明入口 → `/download#verify`；功能卡片 9 张来自已发布功能（文案在 UI 字典，非数据字段）；首页不渲染任何错误码列表 / 表格 / 条目 | PRD FR-20 / FR-21；AA 附录E E.4；契约 §3.5 |
| D4-G6 | 文档入口卡片映射 | 9 张来自 `nav.<lang>.categories`；`error_codes` → `/docs/error-codes`（计数 `meta.errorCount`），其余 → 该分类首篇 `/docs/<docs[0].slug>`；空分类（构建拦截）兜底 `/docs`；分类标题取 `nav` 不硬编码 | 契约 §4.3 FR-21；avoid 新路由 |
| D4-G7 | 文档页布局、链接与代码块 | 三栏（侧栏 280px / 正文 ≤820px / 页内目录 220px，≥960px 显示目录；≤860px 侧栏抽屉）；`prev`/`next` 取 `docs` 中相邻标题；`relatedErrorCodes`：精确码 → `/docs/error-codes#<code>`，码族前缀（`MIG_`）→ `/docs/error-codes?family=MIG`，否则 `?keyword=<原值>`；`blockquote` 渲染为提示块（不新增 Markdown 语法）；代码块复制按钮由渲染后 DOM 注入（不改写 `html` 字符串）；构建期 site target 把相对链接改写为 `/docs/<slug>` / `/en/docs/<slug>`，渲染后补 `BASE_URL` 并由容器委托点击走 SPA 路由；外链 `target="_blank" rel="noopener noreferrer"` | api §4.1.4（D4 已定前缀：面板 `/help/docs/`、官网 `/docs/`、`/en/docs/`）；help-frontend-contract §3.4 / §4.7；C-7；FR-22 |
| D4-G8 | 更新日志文档页附加版本列表 | 凡 `category === 'changelog'` 的文档页，在正文与相关错误码之后追加「历史版本」区块：`versions.releases` 倒序，逐条 `tag` / `latest` 徽标 / `date` / 当前语言 `notes`（或 `notesEn`）安全 HTML / `releaseUrl` 外链；不展示 `assets[]`（产物链接只在下载页）；缺当前语言时回落另一语言并提示 | api §4.4.4（官网更新日志页消费 versions）；FR-25；避免内容阶段未定 slug 的硬编码 |
| D4-G9 | 下载页版本首屏数量与展开 | 默认展示前 5 个版本；多于 5 个时显示「显示全部版本（共 {n} 个）」一次展开（不收起）；最新版默认展开完整说明，其余默认收起；产物链接以数据 `assets[]` 为准（预期 6 项：`dougong-linux-amd64.tar.gz`、`dougong-linux-amd64.tar.gz.sigstore.json`、`dougong-linux-arm64.tar.gz`、`dougong-linux-arm64.tar.gz.sigstore.json`、`sha256sums.txt`、`sha256sums.txt.sigstore.json`），`assets` 为空不渲染产物块、不补造；页面锚点 `#install` / `#verify` / `#versions` | PRD FR-26（首屏数量 D4-G9 已定 5）；api §4.4.1；`release.yml` 第 59–61、91–96 行核对 |
| D4-G10 | 语言切换与页面标题 | 顶栏文字按钮（zh 显示「English」，en 显示「中文」），`router.push` 等价路由（保留 slug / `q` / `family` / `module` / `keyword` / hash），不整页刷新；404 页切换指向目标语言首页；`<html lang>` 为 `zh-CN` / `en`；`document.title` 模板「{页面标题} · 斗拱面板」/「{页面标题} · Dougong Panel」；目标语言文档缺失时顶部提示 + 回退中文 | api §3.5 双语契约；help-frontend-contract §4.5；PRD FR-19 |
| D4-G11 | 复制交互 | 所有代码块 / 命令 / 错误码链接复制用 `navigator.clipboard.writeText`；成功按钮短暂（1.5s）显示「已复制」并 `aria-live="polite"` 告知；失败 / 不可用选中对应文本并提示「复制失败，已选中内容，请手动复制。」；不写存储、不额外请求权限（仅浏览器自身） | 契约 §3.6 / §4.8；ER-04 人话 |
| D4-G12 | 404 页面 | 未知 slug、未知路由、未知语言前缀共用 404 视图；H1「没有找到这个页面」+ 说明 +「回到首页」「浏览文档」；不自动重定向；未知语言前缀（如 `/fr/...`）显示中文 404；静态托管刷新由 `404.html` 回退；`<title>` 为「页面未找到 · 斗拱面板」/「Page not found · Dougong Panel」 | PRD FR-17 / FR-19 / FR-22 异常路径（D4-G12 已定）；契约 §4.2 / §4.8 |
| D4-G13 | 图标、logo 与视觉令牌 | 官网图标只用 `lucide-vue-next` 真实导出名（代码阶段按安装版本核对并用 `vue-tsc` 校验；本稿只给语义：菜单 / 搜索 / 主题 / 复制 / 外链 / 展开箭头等，不锁定导出名）；统一 `inline-flex` 图标容器；真实斗拱 logo 32px（顶栏）+ 页脚，深色由 CSS 变量 / `[data-theme="dark"]` 使深色块转浅色（不自造图形）；颜色 / 字体 / 形状 / 间距 / 高度全量按 AA 附录E 令牌，本稿只引用令牌名不重定义颜色值 | AA 附录E；api D-12 / §3.5；help-frontend-contract §4.7 |
| D4-G14 | 响应式与抽屉 | 断点 860px / 520px；顶栏 ≤860px 折叠为菜单按钮 + 左侧抽屉；文档侧栏 ≤860px 折叠为抽屉（scrim + 左侧滑入，ESC / 遮罩关闭，焦点返回触发按钮，body 滚动锁定）；≤520px 单列、顶栏简化、页脚堆叠；卡片网格 >860px 三列 / 520–860px 两列 / ≤520px 单列 | AA 附录E E.4 / E.6；契约 §4.7 |
| D4-G15 | 外链与无障碍 | 白名单外链 `target="_blank" rel="noopener noreferrer"` + 视觉 / 读屏「在新窗口打开」提示；键盘可达、`:focus-visible` 2px `primary` 焦点环；`跳到正文` 链接；抽屉 / 菜单 / 折叠 / chips 的 aria 与键盘；`prefers-reduced-motion` 禁用平滑滚动与过渡 | PRD FR-17 / N1；help-frontend-contract §4.7 |
| D4-G16 | 设计默认承接与契约说明 | **2026-12-26 用户复核：⚠️A1~A16 全部按默认口径确认（不改判）**；不改 D2 / D3 字段与接口；`api-help.md` §3.6.2 版本清单生成行已收敛为确定契约——`assets[]` 固定 6 项（与 §4.4.1、`release.yml` 第 59–61、91–96 行一致）；本稿按契约执行 | D1 附录C；D3 §4.4.1 / §3.6.2；本稿第 8 节第 21 项 |

### 2027-01-02 增量：7 项交互确认默认（无人值守；官网发布上线）

| # | 确认项 | 取值（默认） | 依据 |
|---|--------|-------------|------|
| 1 | 模块元信息 | 无变化：模块编码 help（官网静态站，中文 `/`、英文 `/en/`）；业务类型=内容 / 工具型只读；页面类型=hybrid；增量仅新增上线形态与公开地址（§1） | api 1.4 / §3.7 / FL v1.1 |
| 2 | 查询条件 | 无变化：文档搜索 `q`、错误码 `family` / `module` / `keyword` + `#<code>`；无新增查询参数 / 无服务端查询（部署契约为非 HTTP） | api §3.5 / §3.7 |
| 3 | 表格列 / 列表结构 | 无变化：官网沿用分组卡片 / 列表 / 展开详情，无分页表格；无新增字段或数据文件 | api §3.5 / §3.7 |
| 4 | operList | 不适用（无 API / 无 operList / 无权限按钮）；无新增 Action；部署与响应头对页面按钮无影响 | api §3.3 / §3.7 / 第 2 节 |
| 5 | 表单分组 | 无表单提交；只读查询控件 7 类不变（第 5 节） | 第 5 节 |
| 6 | 详情 Card | 无变化：文档页 / 错误码展开详情 / 版本发布说明（第 6 节） | 第 6 节 |
| 7 | 页面类型覆盖 | 仍为 hybrid；**不新增页面 / 路由 / 表单路由**；上线约定为站外托管 / 响应头 / 文档配置（§4.7） | 分册 2.2 / api §3.7 |

### D4 自行裁定的默认（2027-01-02 增量；D4-G17~D4-G20）

| # | 默认项 | 取值 | 理由 |
|---|--------|------|------|
| D4-G17 | 上线地址与托管目标 | Cloudflare Pages 项目 `dougong`（生产分支 `main`、纯静态 `site/dist`、无 Functions / Workers）；自定义域名 `https://dougong.tonyxyz.com`（CNAME → `dougong.pages.dev`，Cloudflare 代理与自动 HTTPS）；默认域名 `https://dougong.pages.dev` 并存；正式上线 `SITE_BASE=/`（根域名，不设子路径）；首次上线由主会话门控后本机 wrangler 执行并核验；账号 / 凭据不入库 | api-help §3.7.1 / D-17；help-frontend-contract §4.9.1；PRD FR-29~31 |
| D4-G18 | 上线站点必要调整（2027-01-02 批注修正） | 404/SPA 回退沿用 `copy404Plugin`（`site/dist/404.html` = `index.html` 副本）；已知 SPA 深链由 `site/public/_redirects` 200 内改写、未知路径仍 404.html 404；新增 `site/public/_headers` 四个安全头与缓存策略；不设 CSP；自定义域名以主机级 disable_rum Configuration Rule 排除 Cloudflare RUM 注入保持零外链；2027-01-02 视觉改版为「青墨」设计系统（§4.7.7）；三主题 / 中英 / 真实 logo / 路由 / 既有 32 用例不变 | api-help §3.7.4 / D-20；help-frontend-contract §4.9.3；PRD FR-36；§4.7.2 / §4.7.3 / §4.7.7 |
| D4-G19 | 上线核验与记录 | 主会话门控后按 §4.7.5 V-01~V-12 逐项核验（中文 / 英文首页、文档页、下载页、错误码页、搜索、未知路径 404 状态与 NotFound、HTTPS、默认域名、零控制台错误、零意外外链请求、三主题 / 中英冒烟）；记录只写公开域名、逐项结果、验证方式与时间，不写账号 / 凭据 / wrangler 配置；失败项阻断上线结论并修复复验，不臆造通过 | api-help §3.7.6；help-frontend-contract §4.9.5；PRD FR-31 |
| D4-G20 | 部署文档、入口与同步 | 新增 `site/README.md`（结构、本地开发 / 构建 / 预览含 `pnpm exec vite preview`、项目与域名、Actions / Secrets 配置方法仅变量名与权限、手动 wrangler 命令、安全纪律）；`README.md` 追加官网入口 `https://dougong.tonyxyz.com`；`docs/help` 的 `zh/en modules/help` 与 `zh/en faq/common` 中英成对同步并更新 `updated: 2027-01-02`；`scripts/help` 扩展官方站点主机白名单（`HELP_SITE_OFFICIAL_HOSTS`，https + 主机精确匹配）；不改 `docs/RELEASING.md`、不写 v0.8.4 发布说明、不改版本号、不自动 commit / push / 发版 | api-help §3.7.5 / D-21；help-frontend-contract §4.9.4；PRD FR-35；§3 常量 |

### 跨模块 / 契约说明

| 编号 | 提供方 / 事项 | 同步状态与对 PageSpec 的影响 |
|------|-------------|----------------------------|
| XM-1 | panel-core 菜单与路由挂载 | **不影响官网**（仅面板内置帮助的菜单 `/help` 与路由挂载，见 `../admin/help/help.md`）；官网为独立静态站，不调用任何面板接口 |
| XM-6 | 发布流程与资产 | 只读消费 / 同源复用：`releaseUrl` 与 6 个产物链接来自 `versions.json`（构建期按 `release.yml` 生成）；真实斗拱 logo 与字体同源复用，不修改源资产；**v1.1：官网经 Cloudflare Pages 托管（项目 `dougong`）与 GitHub Actions `deploy-site` 自动部署** |
| XM-7 | 根构建与 CI | `site` 构建前执行 `node ../scripts/help/cli.mjs build --target site`；`site/dist` 不入库；**v1.1：经 `deploy-site` 自动部署到 Cloudflare Pages（既有 `ci.yml` 不改；§4.7）** |
| XM-8 | Cloudflare Pages（外部平台，v1.1） | 托管官网 `site/dist`（项目 `dougong`、生产分支 `main`、`dougong.tonyxyz.com` / `dougong.pages.dev`、纯静态）；首次上线 / 域名绑定 / 线上核验由主会话门控后本机 wrangler 执行；不影响页面交互与 Action；账号 / 凭据不入库 |
| XM-9 | GitHub Actions + GitHub Secrets（v1.1） | `.github/workflows/deploy-site.yml`（`deploy-site`）push main 路径过滤 9 项（含 `.github/workflows/release.yml`）+ `workflow_dispatch`、只读权限、并发取消、Node 22 + pnpm 构建、wrangler-action 部署、无 token 只构建跳过部署并提示；Secrets 仅变量名与权限；既有 `ci.yml` 不改；不影响页面 Action / 字段 |
| XM-10 | 仓库文档与配置资产（v1.1） | `site/README.md`、`README.md` 官网入口、`docs/help` 中英成对同步、`site/public/_headers`、`scripts/help` 官方站点主机白名单、`.gitignore` `.wrangler/`；不改 `docs/RELEASING.md`；均为非页面资产，不新增页面元素 / 字段 |
| 契约一致性 | `api-help.md` §3.6.2 / §4.4.1 / **v1.1 §3.7**；`help-frontend-contract.md` v1.1 §4.9 | **已对齐（Gate 1 修复轮 + v1.1 增量）**：§3.6.2 `assets[]` 固定 6 项、下载说明与测试契约保持；v1.1 部署与上线契约（公开地址、404/SPA 回退、`_headers` 头与缓存、canonical/OG 不新增、上线核验 V-01~V-12、无新增页面 / Action / 字段）与 api-help §3.7 / help-frontend-contract §4.9 逐项一致；本稿按契约执行，无草稿推演或未定措辞 |
| 面板帮助 | S-98 页面 | 面板内置帮助的 PageSpec 见 `../admin/help/help.md`（管理员）与 `../readonly/help/help.md`（只读用户）；管理员 / 只读用户访问官网时按访客身份，与本文件一致 |
