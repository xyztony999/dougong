# 斗拱面板 帮助与文档（help）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v1.1 |
| 状态 | 草稿（v1.1 官网发布上线增量（D3 2027-01-02）：新增 §3.7 官网发布上线与部署契约〔Cloudflare Pages 托管与域名 / `.github/workflows/deploy-site.yml` 自动部署流水线 / 部署凭证与缺失保护 / 上线站点必要调整 / 部署文档与同步范围 / 线上核验〕与 D-17~D-21 设计决策；§3.4 外链/主机白名单扩展正式官网站点主机并新增部署常量；§4.6 新增外部平台与仓库配置契约 XM-8~XM-10；§5.1 对外契约清单补部署契约；§6.1 追加 v1.1 变更行并同步 §6.4/§6.5；**无新增 HTTP 接口 / 运行时错误码 / 枚举 / 表 / 迁移**；⚠️A17~A22 设计默认待复核；D3 初始生成（v1.0）：**2026-12-26 用户复核：⚠️A1~A16 全部按默认口径确认**；Gate 1 修复轮已订正 §3.4 外链白名单匹配、§3.5 搜索分词/匹配边界、§3.6.2 版本清单/下载说明/测试契约与 §6.4/§6.5 自检，不升版本；2027-01-02 Gate 1 修复轮（F-01/W-03）订正 §3.4/§3.6.2/§3.7.2/§3.7.6 与 §4.6/§6.4/§6.5，不升版本） |
| 最后更新 | 2027-01-02（v1.1 官网发布上线增量（依据 D0 澄清报告 d0-clarification-site-deploy-2027-01-02.md 用户拍板、prd-help.md v1.1 FR-29~FR-36、domain-model.md v1.43、D1 三文档 v1.1 ⚠️A17~A22）：新增 §3.7.1~§3.7.7（托管目标与域名、自动部署流水线、部署凭证与缺失保护、上线站点必要调整、部署文档与同步范围、上线核验、接口/错误码/枚举/DDL 边界）；§1.2/1.3（D-17~D-21）、§3.1/3.2/3.4（官方站点主机白名单与部署常量）、§3.6.4（`.gitignore` `.wrangler/`、部署契约）、§4.6（XM-8~XM-10）、§5.1（部署契约清单）、§6.1 变更记录（v1.1 行）、§6.4/§6.5 自检同步）；2026-12-26（**Gate 1 修复轮，不升版本**：§3.4 `HELP_EXTERNAL_LINK_ALLOWLIST` 补仓库前缀匹配（LICENSE / 安全报告等仓库内公开链接）；§3.5 补搜索分词/匹配边界规则与同一测试向量、错误码直达/保留规则；§3.6.2 版本清单 `assets[]` 固定 6 项（与 §4.4.1、`.github/workflows/release.yml` 第 59–61、91–96 行一致）、下载说明 `upgradeCommand === installCommand` 严格相等且 64 位 hex 字面量命中即失败、测试写死 `node --test scripts/help/__tests__/` 与必测清单；§3.6.4 同步 Makefile/CI；§6.4/§6.5 自检同步；**Gate 1 WARN 建议修复**：§3.6.4 CI `site` job `pnpm exec vitest run` 写死必跑并读取同一 `scripts/help/__tests__/search-vectors.json` 测试向量；**2026-12-26 用户复核：⚠️A1~A16 全部按默认口径确认**；v1.0 首次生成：基于 prd-help.md v1.0（FR-01~28，完备性 G 5/5·T 7/7·N 4/4）、domain-model.md v1.39（help 支撑域：0 聚合根 / 3 域内对象-实体 / 2 值对象 / 无子流程 / 无关联领域对象 / 0 状态机）、D1 三文档 v1.0（BA/AA/FL；⚠️A1~A16）与既有模块契约；**本模块新增后端 HTTP 接口 0 个**（面板内置帮助纯前端内嵌 + 官网纯静态，D1 结论 ⚠️A5 / ⚠️A6）；落定构建/数据契约（`backend/cmd/helpgen` 错误码导出/校验工具、`scripts/help/cli.mjs` 共享构建/校验脚本、frontmatter 与生成数据 schema、`error-codes.json` / `nav` / `docs` / `search` / `versions` / `download-guide` 契约）与前端调用契约（面板内置帮助 + 官网静态站）；错误码 0 新增（`HELP_` 前缀保留未分配；全仓非测试 Go 源码与既有 api-*.md 扫描 `HELP_` 命中 0；当前业务错误码符号 389 个（20 个码族，以生成器实跑为准））；3 项 help 枚举定稿引用；M1~M5 机械自检与 GL 逐条核查见 §6.4/§6.5；2027-01-02 Gate 1 修复轮（不升版本）：F-01 paths 8→9（增补 `.github/workflows/release.yml`）、W-03 上线核验 ①~⑫ 对应 V-01~V-12） |
| 输入 | prd-help.md v1.0（FR-01~28；⚠️A1~A16 设计默认，2026-12-26 用户复核：全部按默认口径确认）与 **v1.1（FR-29~FR-36 官网发布上线；⚠️A17~A22 设计默认待复核）**、domain-model.md v1.39（帮助与文档 help 支撑域：无聚合根；域内对象-实体 帮助文档条目 / 错误码目录条目 / 版本文档条目；值对象 错误码释义 / 下载与校验说明；无子流程；无关联领域对象；0 状态机）与 **v1.43（2027-01-02 增量：零新领域对象）**、D1 三文档 v1.0 / **v1.1（2027-01-02 官网发布上线增量：L2 官网发布上线阶段 / S-109~S-111 / FL 机制型 20；AA 附录B XM-8~XM-10）**、D0 澄清报告 `d0-clarification-site-deploy-2027-01-02.md`（用户拍板：Cloudflare Pages 项目 `dougong`、自定义域名 `dougong.tonyxyz.com`、直接上线、范围=部署为主+必要同步）、workspace/01-solution/04-business-enum.md（help_doc_category / help_doc_lang / help_site_theme 定稿 + panel_role 既有引用；本次零新增枚举）、backend-02-api-conventions.md（go-vue3 栈规约）、frontend-01-architecture.md（api/types/stores/router 约定）、既有模块 API 契约（api-panel-core.md v3.9 §D-P07 / GET /panel/menu/list / GET /panel/system/version；api-account-auth.md v2.13 §3.4 会话与认证错误码；api-migration.md v1.0 仅作构建契约体例与模板裁剪参考） |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3）；**本模块不新增后端 HTTP 接口**（D1 结论 ⚠️A5 / ⚠️A6）：面板内置帮助数据构建期生成并随前端构建内嵌（`/help` 路由懒加载）；官网为独立静态站；复用既有面板会话/路由守卫与既有接口（`GET /panel/menu/list`、`GET /panel/system/version`，均不改动）；构建/校验工具与数据文件契约见 §3.6；**v1.1 增量：官网发布上线与部署契约见 §3.7**（Cloudflare Pages 托管与域名、`deploy-site` 自动部署流水线、部署凭证与缺失保护、`site/public/_headers`、404/SPA 回退、上线核验与部署文档；无新增 HTTP 接口/错误码/枚举/DDL）；零持久化、零 DDL、零迁移、零新增权限键、零新增审计动作码、零新增运行时错误码（`HELP_` 前缀保留未分配）；面板/官网运行时零外部网络（R-09；CI 部署与 Cloudflare 托管在发布侧，不改运行时零外呼） |

## 1. 模块设计概述

### 1.1 业务背景及目标

帮助与文档（help）是斗拱面板的新增第 17 个业务模块（D0 澄清 2026-12-25 Q1~Q10；prd-help.md v1.0）：建设**帮助内容单一事实源**（仓库 `docs/help/` 成对中英双语 Markdown + 错误码目录 + 版本与下载清单），并在两处交付：**面板内置帮助**（登录用户在 `/help` 离线查阅，纯前端内嵌、`/help` 路由懒加载）与**官网静态站**（独立 `site/`、Vue3 + Vite、Material 3 浅/深两套令牌、真实斗拱 logo、响应式 860/520、中英双语、首页 + 文档站 + 下载/版本页、公开只读）。服务对象：管理员（admin）与只读用户（readonly）（含自定义角色登录用户）在面板内使用纯只读帮助；访客（未认证操作者）浏览官网公开页面；管理员/只读用户亦可以访客身份访问官网。本模块**不新增后端 HTTP 接口**：面板帮助不调用服务端帮助 API，数据来自构建期生成并随前端构建内嵌的 JSON；错误码目录全量收录既有业务错误码（`errcode` 注册表 + 各 `api-*.md §3.4`，含 `MIG_001~026` 与包外 `K8S_001~005` 等）并在构建/CI 以遗漏、多余、文案不一致、旧名、缺英文任一即失败；全流程零遥测、零外呼、无第三方文档平台运行时、不新增敏感权限、不新增表与迁移；示例仅 `example.com` / `203.0.113.10`。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | 帮助内容组织（S-96-01~04，FR-01~04）；帮助内容构建与校验（S-97-01~03，FR-05~07）；错误码目录（D-01-01~03，FR-08~10）；版本与下载清单（D-02-01~02，FR-11~12）；面板内置帮助页面（S-98-01~04，FR-13~16）；官网静态站（S-99~S-102，FR-17~28）；构建期数据契约与前端调用契约（本文档 §3.5/§3.6/§4）；**官网发布上线（2027-01-02 增量：S-109-01~03 官网托管与域名上线 / S-110-01~03 官网自动部署流水线 / S-111-01~02 官网上线配套与文档，FR-29~36；托管/部署契约见 §3.7）** |
| 本模块不做（接口边界） | ① 新增后端 HTTP 接口（0 个；面板帮助纯前端内嵌，官网纯静态）；② 新增权限键/敏感权限/审计动作码/运行时错误码/面板配置键/数据库表/迁移；③ 取消/修改既有面板接口（`GET /panel/menu/list`、`GET /panel/system/version` 等仅复用不改动）；④ 第三方文档平台运行时、外部字体/脚本/CDN、运行时外呼；⑤ 遥测/统计/搜索词收集/用户数据；⑥ 社区/评论/评分/工单/用户反馈表单；⑦ 在线文档编辑/内容管理后台/审批流/翻译平台；⑧ 历史版本文档站/历史版本文档路由；⑨ **官网内容/视觉改版、Cloudflare Workers/Functions 或后端服务、迁移 `tonyxyz.com` / `tonyxyz.cn` 或其他域名 DNS、改其他 Cloudflare Pages 项目（`ai-project-engine` / `tinypost` / `tonyxyz` / `stack-icons`）**（2027-01-02 修订：原「自动发布公网/自动部署托管」由 D0 用户拍板改做，见 §3.7）；⑩ 官网登录/账户/写操作/表单提交；⑪ 首页展示错误码列表（Q9 边界）；⑫ 帮助内容/错误码 CSV·JSON 导出/离线文档打包/文档下载；⑬ 中英以外语言与机器翻译批量产出；⑭ 反向修改/替代仓库源文档（README/CHANGELOG/SECURITY/CONTRIBUTING/RELEASING）——**2027-01-02 显式例外**：`README.md` 仅追加官网入口链接、新增 `site/README.md` 部署文档、`docs/help` 受影响官网说明中英成对同步，不改 `docs/RELEASING.md`；⑮ 各业务模块功能/接口/错误码定义/审计/权限实现（归各既有模块）；⑯ 用户自定义判定规则/分类/外链白名单（编译期常量 + 代码评审）；**⑰ 自动 commit/push/发版、写 v0.8.4 发布说明、改版本号；Cloudflare 账号 ID / API Token / OAuth 凭证 / wrangler 配置 / `.wrangler/` 状态写入仓库、文档、报告与 Git（ER-05 红线）** |
| 与存储的关系 | **零持久化、零新表、零迁移、零 SQL、零 DDL**（迁移号自 050 起保留未用）；事实源为仓库文件：`docs/help/` Markdown + frontmatter、`docs/help/error-codes/meta.json`、`docs/help/releases/download-guide.json`、`CHANGELOG.md` + `docs/help/en/changelog/<tag>.md`、`SECURITY.md` / `install.sh` / `README.md`、`backend/internal/errcode` 与各 `api-*.md §3.4`；`docs/help/generated/error-codes.json` 为构建期生成并提交入库的校验产物（不入 SQLite）；`frontend/src/generated/help/`、`site/src/generated/help/`、`site/dist/` 为构建产物（不入库）；主题偏好仅存本机浏览器 localStorage（`dougong-site-theme`）。无领域事件/MQ、无异步任务、无审计写入。**2027-01-02 增量**：部署配置与文档为仓库资产——`.github/workflows/deploy-site.yml`、`site/README.md`、`site/public/_headers`、`.gitignore`（增补 `.wrangler/`）、`README.md` 官网入口、`docs/help` 受影响说明；Cloudflare Pages 项目/域名/HTTPS 证书与 GitHub Actions 运行状态为外部平台资源/执行态（不落库）；GitHub Secrets 仅变量名与权限入文档（真实值只在仓库 Secrets 与操作者本机登录态）；上线核验记录只写公开域名与结果 |
| 与 D1/D2 的承接 | D1 ⚠️A1~A16（2026-12-26 用户复核：全部按默认口径确认）；D2 PRD FR-01~28 与 domain-model v1.39；D1 AA 附录B 唯一跨模块待同步项 XM-1（panel-core 菜单与路由挂载）。**2027-01-02 增量**：D0 澄清报告 `d0-clarification-site-deploy-2027-01-02.md`（用户拍板）；D1 三文档 v1.1（⚠️A17~A22 设计默认待复核；AA 附录B XM-8~XM-10）；D2 PRD FR-29~FR-36 与 domain-model v1.43（零新领域对象）；本模块不代改 panel-core/account-auth 等提供方文档 |

> **待复核（设计默认与用户复核）**：本文档承接的 ⚠️A1~A16 设计默认与 D1/D2 口径**2026-12-26 用户复核：全部按默认口径确认（不改判）**；D3 决策 D-01~D-16 按本文档落定执行。**2027-01-02 增量（官网发布上线）：新增 ⚠️A17~⚠️A22 设计默认待复核（业务层依 D0 用户拍板），D3 落定决策 D-17~D-21 与 §3.7 契约；D3 定稿 `paths` 最终清单、部署 job 不重复跑 site vitest、`site/public/_headers` 头/缓存策略、canonical/OG 不新增与部署文档/白名单同步范围；原 ⚠️A7 / ⚠️A14「不自动发布公网」边界修订为 §3.7 发布上线契约。**

### 1.3 设计决策

| # | 决策 | 理由 |
|---|------|------|
| D-01 | **不新增后端 HTTP 接口（0 个）**：面板内置帮助采用纯前端内嵌（构建期生成 JSON，随前端构建由既有 `go:embed` 内嵌，`/help` 路由懒加载，不进入首屏主包）；官网为独立 `site/` 纯静态站；帮助页不调用任何 `/help/...` 服务接口 | D1 结论（⚠️A5 / ⚠️A6）；零新接口/权限键/错误码/审计码/表/迁移，离线可用、零外呼；文档与错误码体量可控（数十篇文档 + 约 389 条错误码，以生成器实跑为准），本地检索无服务端分页；D3 复核构建体积由 D4/代码阶段实测 |
| D-02 | **数据文件布局与命名**：帮助源 `docs/help/{zh,en}/**/*.md`；校验产物 `docs/help/generated/error-codes.json`（提交入库）；面板生成目录 `frontend/src/generated/help/`、官网生成目录 `site/src/generated/help/`（构建产物不入库）；每次输出 `meta.json`、`nav.<lang>.json`、`docs.<lang>.json`、`errors.json`、`search.<lang>.json`，官网另出 `versions.json`、`download-guide.json`；全部 `schemaVersion: 1`、UTF-8、LF、2 空格缩进、确定性排序、**无构建时间戳/随机值** | D1 附录D、D2 FR-05；同一份内容两处消费（面板/官网输出结构一致，仅官网多版本/下载数据）；确定性产物便于 diff/CI 校验（N3） |
| D-03 | **文档源格式与安全渲染链**：Markdown + frontmatter（简单 YAML 子集：标量字符串/整数/内联数组/块列表，不支持嵌套、锚点、多行标量；未知字段失败）；**构建期由 `scripts/help/` 将 Markdown 转为受控安全 HTML 片段**（支持标题 h2~h4、段落、无序/有序列表、围栏代码块（语言标记）、行内代码、强调/加粗、链接、表格、引用块；不解析原始 HTML（内容中的 HTML 标签按原文转义并触发 FR-07 失败）；不支持图片语法；外链仅白名单；文档内相对链接按 slug 解析校验并改写为目标语言路由）；运行时直接渲染生成的安全 HTML，不引入 Markdown 渲染依赖、不执行文档内脚本 | D0 Q10 安全底线、FR-07/N3；避免运行时 XSS 面与额外依赖；两处（面板/官网）渲染一致；不依赖第三方文档平台 |
| D-04 | **分类、语言与主题枚举**：`help_doc_category` 9 值（固定顺序：quick_start / module_manual / reference / error_codes / faq / troubleshooting / security / changelog / migration）；`help_doc_lang` 2 值（zh-CN / en-US，由 `zh/`、`en/` 目录隐含）；`help_site_theme` 3 值（system / light / dark，本机 localStorage `dougong-site-theme`）；分类标题（中英）为构建脚本编译期常量；同分类内 `order` 唯一升序（重复失败），文档 `prev`/`next` 由同分类排序推导；分类顺序固定 | D2 FR-01/02/18/19；枚举池 04-business-enum.md 已定稿；排序/前后篇/导航在构建期确定性计算 |
| D-05 | **错误码目录生成与完整性（`backend/cmd/helpgen`）**：Go 工具以 `go/parser` AST 扫描 `backend` 非测试 Go 源码中全部错误码字面量定义——`internal/errcode` 包内的 `New("CODE","zh","en")` 与包外的 `errcode.New("CODE","zh","en")`（如 `internal/service/k8smgmt/errors.go` 的 `K8S_001~005`）；排除 `TEST_*`；同一 `code` 多处定义须中英文案完全一致（不一致失败）；合并 `meta.json` 释义；按码族→模块映射与固定排序生成 `docs/help/generated/error-codes.json`；`check` 模式重算并与已提交文件逐字段比对，同时交叉核对各 `api-*.md §3.4`（api 文档出现的业务码须在目录；目录中未在任何 api 文档出现的码须登记 `exemptions.json`，否则失败）；退出码 0/1/2 | D0 Q10、FR-08~10、D2 附录 D.3；覆盖 `internal/errcode` 之外的 K8S 定义与重复定义（`api/k8smgmt/module.go` 内联 `K8S_004`）；固定文案只取自注册表，不手抄 |
| D-06 | **错误码释义元数据（`meta.json`）与豁免文件**：`docs/help/error-codes/meta.json` 以 code 为键，值仅允许 `{meaning:{zh,en}, trigger:{zh,en}, suggestion:{zh,en}, relatedInterfaces:string[]}` 四组字段（`relatedInterfaces` 可空数组）；**禁止出现 `messageZh`/`messageEn` 或任何固定文案字段**；每个目录条目必须齐全双语释义（缺/空/多/旧名即失败）；`exemptions.json` 形如 `{ "codes": [{"code":"…","reason":"…"}] }`（缺省视为空；每个豁免须有非空 reason；仅用于「注册表存在但 api §3.4 未显式列出」的码）；释义与豁免均为人工维护、随代码评审 | D2 FR-08、D0 Q10；固定文案来源单一（注册表），meta 只补充用户可读释义；豁免显式可审计，不允许静默跳过 |
| D-07 | **错误码全局唯一与 `HELP_` 前缀预留**：本模块**不新增运行时业务错误码（0 个）**，不调用 `errcode.New`，不注册任何 `HELP_` 编码；`HELP_` 前缀保留未分配（已扫描全仓非测试 Go 源码与既有 `api-*.md`：`HELP_` 命中 0；当前业务错误码符号 389 个（20 个码族，含 19 个编号码族〔含 `SEC_`〕与通用码 `RATE_LIMITED` / `NOT_FOUND` / `INTERNAL`；以生成器实跑为准））；既有会话/守卫/接口错误码复用（AUTH_001/002/008、RATE_LIMITED，见 §3.4）；构建/校验工具失败不使用业务错误码，以进程退出码 0/1/2 + stderr 诊断呈现；如未来新增 `HELP_` 码，`helpgen` 自动纳入目录（无需改契约） | D0 Q10「错误码族按 HELP_ 预留」、D1 ⚠️A3、D2 PRD 边界；避免为纯只读/构建期能力造码；`HELP_` 保留不冲突 |
| D-08 | **共享构建/校验脚本（`scripts/help/cli.mjs`）**：Node ESM、零第三方运行时依赖、只读本地文件、零网络；命令 `build --target frontend` / `build --target site` / `verify`；执行内容=文档 frontmatter 与双语配对校验 + 覆盖清单校验（`docs/help/coverage.json`：18 个已发布模块及页面/页签 key → 手册文档 slug）+ 链接/错误码引用校验 + 合规/示例规范校验 + 安全 Markdown 转换 + 搜索索引生成 + 错误码目录读取校验 + 版本清单生成（site）+ 下载说明校验（site）+ 输出确定性数据文件；任一校验失败非 0 退出、定位到文件/字段，不产半成品 | D2 FR-05~07 / FR-11 / FR-12；同一脚本产出两处数据保证同源；构建失败阻断；无外部平台运行时 |
| D-09 | **版本清单与下载/校验说明数据**：版本清单在构建期解析 `CHANGELOG.md` 正式小节（标题正则 `^## (v\d+\.\d+\.\d+) - (\d{4}-\d{2}-\d{2})$`；未发布草稿与不符标题跳过），英文摘要来自 `docs/help/en/changelog/<tag>.md`（按 tag 一一对应，缺失失败）；产出 `versions.json`（`tag/version/date/notes/notesEn/summary/summaryEn/releaseUrl/assets[]/latest`；`notes`/`notesEn` 为安全 HTML，`summary`/`summaryEn` 为纯文本 ≤200 字；`releaseUrl`=`https://github.com/xyztony999/dougong/releases/tag/<tag>`；`assets[]` 按 `release.yml` 产物名生成静态下载链接；倒序、首项 `latest:true`）；**不调用 GitHub API、不编造版本/哈希**。下载与校验说明人工维护于 `docs/help/releases/download-guide.json`（中英双语结构化数据），构建期校验其 `installCommand` 出现在 `README.md`、`verification.identity`/`issuer`/`skipEnv` 与 `SECURITY.md`/`install.sh` 一致、外链白名单合规；输出 `download-guide.json`（仅 site） | D2 FR-11/12/20/26~28、⚠️A10、ADR-037；不运行时外呼；命令与安全策略与源文档一致；版本历史以 CHANGELOG 为准 |
| D-10 | **面板内置帮助前端接入**：新增前端路由 `/help`（`name: 'help'`，`meta: { title: '帮助' }`，位于 MainLayout 的 `requiresAuth` 子路由下，**无 `permission` 约束**，懒加载 `@/views/help/index.vue`；子路由/查询参数由 D4 落定，见 §3.5）；后端 `ModuleMenuRegistry` 新增菜单项 `{Key:"help", Title:"帮助", Path:"/help", Icon:"help", Order:920, Visibility:[]string{admin, readonly}}`（**无 Permission**；按既有 `menuVisible` 规则无 Permission + Visibility 含 admin/readonly → 内置 admin/readonly 与自定义角色登录用户均可见；未登录不可调用）；前端 `MainLayout.vue` `MENU_ICONS` 新增 `help: HelpCircleOutline`（`@vicons/ionicons5` 真实导出，已核对存在）；en-US 字典新增 `'帮助': 'Help'`（菜单/顶栏标题经 `t()` 翻译）；帮助页从 `@/generated/help/*.json` 本地导入数据，不直接 fetch；不新增 `frontend/src/api/help.ts`（无 HTTP 调用） | D1 AA S-98、D2 FR-13~16、⚠️A6；不新增权限键；登录会话即可；沿用 Naive UI/主题/语言；离线可用、零外呼；现有菜单权限测试需同步补 help 项预期 |
| D-11 | **搜索契约（面板与官网共用算法）**：构建期按语言分别生成 `search.<lang>.json`（文档记录：slug/title/summary/category/text/headings/relatedErrorCodes；错误码记录：code/family/module/message/meaning/trigger/suggestion/interfaces——message/meaning/trigger/suggestion 为当前语言文本）；运行时纯前端检索：查询归一化（trim、压缩空白、小写，错误码匹配另做大写）、最大长度 `HELP_SEARCH_MAX_QUERY_LENGTH=128`；匹配与分值见 §3.5；同一记录取最高分不累加；结果按「分值降序 → 类型（error 先于 doc）→ 标题/code 字典序」稳定排序，限制 `HELP_SEARCH_RESULT_LIMIT=50`；空查询不检索；纯前端、无后端、零外呼、**不落库、不记录搜索词**；面板与官网各自实现同一纯函数契约（`utils/helpSearch.ts`，单测覆盖） | D2 FR-15/23、⚠️A9；错误码精确优先（按错误码直搜）；本地内存检索适合当前体量；无服务端查询/分页 |
| D-12 | **官网静态站工程、路由、主题与双语**：独立目录 `site/`（Vue3 + Vite + TypeScript，pnpm 独立工程）；`vite.config.ts` `base` 取构建环境变量 `SITE_BASE`（未设置时 `/`）；路由 `createWebHistory(import.meta.env.BASE_URL)`；中文路由 `/`、`/docs`、`/docs/:slug`、`/docs/error-codes`、`/download`；英文前缀 `/en`、`/en/docs`、`/en/docs/:slug`、`/en/docs/error-codes`、`/en/download`；构建产物 `site/dist/`（含 `index.html` 与 `404.html` 回退副本）；主题 `help_site_theme` 三态（localStorage `dougong-site-theme`，缺省 system）+ `site/index.html` `<head>` 内联无闪烁脚本 + `data-theme`/`color-scheme`；官网 UI 字典 `site/src/i18n/zh-CN.json` / `en-US.json`（扁平语义键，键集一致、值非空，构建校验）；真实斗拱 logo 自 `frontend/public/favicon.svg` / `docs/assets/logo.svg` 同源拷贝至 `site/public/`（深色模式深色块转浅色）；图标 `lucide-vue-next` 具名按需导入（真实导出名由 `vue-tsc` 校验；不预列未核对图标名）；字体自托管同源子集或系统栈；响应式 860/520；无外部资源 | D1 ⚠️A7/A11、D2 FR-17~28；公开只读、纯静态；2027-01-02 修订：官网经 Cloudflare Pages 托管与 GitHub Actions `deploy-site` 自动部署（§3.7 / D-17~D-21，原「不自动发布公网」作废）；不引入 React/MUI/重型 UI 库 |
| D-13 | **构建、Makefile、CI 与忽略规则**：`frontend/package.json` 的 `build` / `typecheck` / `dev` 前执行 `node ../scripts/help/cli.mjs build --target frontend`（`help:build` 脚本可单独调用）；`site/package.json`（新建）`dev` / `build` / `typecheck` 前执行 `node ../scripts/help/cli.mjs build --target site`；根 `Makefile` 新增 `help-data`（`go run ./backend/cmd/helpgen export`）、`help-check`（`go run ./backend/cmd/helpgen check` + `node scripts/help/cli.mjs verify` + `node --test scripts/help/__tests__/`）、`web-site`（`cd site && pnpm install --frozen-lockfile && pnpm run build`）；既有 `web` / `build-linux` / `test` 不变（`make web` 仍构建前端并同步 `backend/web/dist`）；CI 后端 job 的 `go test ./...` 覆盖 `backend/cmd/helpgen` 测试（error-codes 完整性与一致性断言）、前端 job 的 `pnpm run build` 自动执行帮助构建校验并追加 `node --test scripts/help/__tests__/` 步骤、新增 `site` job（pnpm install / build / vitest）；`.gitignore` 增补 `site/node_modules/`、`site/dist/`、`frontend/src/generated/help/`、`site/src/generated/help/`；`docs/help/generated/error-codes.json` 入库 | D1 ⚠️A14、D2 FR-05~12；CI 强制错误码/内容完整性；`make web` 与 release 二进制形态不变；生成数据不入库、校验产物入库；目标名本文件落定（D2 待对齐-1 关闭） |
| D-14 | **安全与合规边界**：文档/数据/页面零凭据、零私钥、零真实服务器信息、零真实路径（产品公开路径说明经评审登记白名单常量）；示例域名/IP 仅 `example.com` / `203.0.113.10`；外链白名单 `github.com/xyztony999/dougong`、`raw.githubusercontent.com/xyztony999/dougong/...`、`token.actions.githubusercontent.com`；Markdown 构建期转安全 HTML（禁 script/iframe/事件属性/`javascript:`/style 注入；代码块与行内内容转义）；搜索高亮必须前端先转义再包 `<mark>`；官网无登录/无表单/无写操作；localStorage 仅主题偏好；2027-01-02 修订：官网经 Cloudflare Pages 托管与 GitHub Actions `deploy-site` 自动部署（凭证零入库，见 §3.7 / D-17~D-21），不自动 commit·push·release、不写 v0.8.4 发布说明、不改版本号与 `docs/RELEASING.md`；外链白名单另含正式官网站点主机（§3.4 扩展）；`SITE_BASE` 仅构建期环境变量 | D0 安全底线、D2 FR-07/14/17/22、⚠️A13；XSS 与信息泄露防线；零遥测零外呼 |
| D-15 | **权限模型与跨模块接入**：**不新增权限键**；面板内置帮助无 Permission、登录会话即可（admin/readonly/自定义角色登录用户），未登录由既有路由守卫导向 `/login`；官网公开只读（访客、管理员/只读用户以访客身份）；不写审计、不新增审计码；跨模块仅 1 项待同步项 XM-1（panel-core 菜单与路由挂载，见 §4.6）；account-auth 会话/守卫/错误码复用；各模块文档、errcode 注册表、`api-*.md §3.4`、migration 产物、发布材料与真实 logo/字体资产均只读消费；不修改既有模块接口与文档 | D1 AA 附录B、D2 第三部分/4.10、⚠️A16；只读边界（ADR-018）；最小接入面 |
| D-16 | **错误字段/数据格式纪律**：全部生成 JSON 字段 camelCase、UTF-8、LF、2 空格缩进、`schemaVersion: 1`；可空字段显式 `null`（如 `source`、`prev`、`next`、`latest`）；日期 `YYYY-MM-DD`（文档 `updated`、版本 `date`）；不出现构建时间戳；`entries[]`/`releases[]`/`docs` 等顺序确定；`errors.json` 与 `error-codes.json` 同结构；`notes`/`notesEn`/`html` 均为构建期安全 HTML；`text`/`summary`/`excerpt` 为纯文本 | D2 附录/FR 输入输出纪律；前端类型逐形状对齐（JSON null ≠ TS undefined）；确定性产物可 diff |
| D-17 | **官网托管与域名契约（2027-01-02 增量；业务层依 D0 用户拍板）**：Cloudflare Pages 项目 `dougong`（生产分支 `main`、纯静态托管 `site/dist`、无 Functions/Workers）；默认域名 `dougong.pages.dev`；自定义域名 `dougong.tonyxyz.com`（CNAME → `dougong.pages.dev`，Cloudflare 代理与自动 HTTPS）；2027-01-02 已完成项目创建、首次部署、自定义域名绑定与 Cloudflare Pages Git 集成连接（后续由 Git 集成自动构建部署）；不改其他 Cloudflare Pages 项目与域名 DNS；账号/凭据不入库、不入文档、不入报告 | D0 2027-01-02 用户拍板、D1 ⚠️A17、D2 FR-29~31；§3.7.1、§4.6 XM-8、§5.1 |
| D-18 | **自动部署契约（2027-01-02 用户批注修正；替代原 GitHub Actions 工作流方案）**：使用 **Cloudflare Pages Git 集成**（Cloudflare 侧自动构建部署）——GitHub 仓库 `xyztony999/dougong`、生产分支 `main`；每次 push main 由 Cloudflare Pages 自动拉取、构建并部署，**无 GitHub Actions 工作流、无仓库 Secrets、无 `deploy-site.yml`**；项目 `dougong` 构建配置：root dir `site`、build command `pnpm install --frozen-lockfile && pnpm run build`、output dir `dist`、环境变量 `NODE_VERSION=22`、`PNPM_VERSION=12.30.1`；预览部署关闭（仅生产 main 自动发布）；CI `ci.yml` 的 site job 保持 build + vitest 门禁不变；详见 §3.7.2（修订） | 原 D0 §3.2（参考 ai-project-engine/TinyPost）+ 2027-01-02 用户批注「用 Cloudflare 的方式，不用配置 Secrets」；D2 FR-32~FR-35；§3.7.2 |
| D-19 | **部署凭证、安全与零 Secrets 契约（2027-01-02 批注修正）**：自动部署由 Cloudflare Pages Git 集成完成，仓库与 GitHub 不保存任何 Cloudflare 账号 ID/API Token/OAuth/Secrets；仅需在 Cloudflare 侧通过 GitHub App 授权访问仓库（平台设置，不入库）；Cloudflare 账号 ID、Token、OAuth 凭证、wrangler 配置与本机 `.wrangler/` 状态绝不写入仓库/设计文档/报告/Git（`.gitignore` 保留 `.wrangler/`）；报告只写公开域名与验证结果；本地调试 wrangler 在仓库外临时目录执行；不再需要原方案的 `CLOUDFLARE_API_TOKEN` / `CLOUDFLARE_ACCOUNT_ID` Secrets 与缺失保护提示 | D0 §3.2、D1 ⚠️A20、ER-05、2027-01-02 用户批注；§3.7.3 |
| D-20 | **上线站点必要调整契约（D3 定稿）**：① 404/SPA 回退——`site/vite.config.ts` 既有 `copy404Plugin` 在构建后把 `index.html` 复制为 `site/dist/404.html`（必须存在且与 `index.html` 字节一致）；Cloudflare Pages 对未知路径返回 404 状态并渲染站点 NotFound（上线实测确认）；新增 `site/public/_redirects`（已知 SPA 深链 `/docs`、`/docs/`、`/docs/*`、`/download`、`/download/`、`/en`、`/en/`、`/en/docs`、`/en/docs/`、`/en/docs/*`、`/en/download`、`/en/download/` 内部改写为 `/ 200`；未知路径不匹配时仍由 `404.html` 返回 HTTP 404；不改前端路由）；② 新增 `site/public/_headers`（Vite 原样复制到 `site/dist/_headers`，仅 Cloudflare Pages 生效）：安全响应头 `X-Content-Type-Options: nosniff`、`X-Frame-Options: DENY`、`Referrer-Policy: strict-origin-when-cross-origin`、`Permissions-Policy: camera=(), microphone=(), geolocation=()`；缓存 `/assets/*` 为 `public, max-age=31536000, immutable`、`/`、`/index.html`、`/404.html` 为 `public, max-age=0, must-revalidate`（见 §3.7.4）；不设置 CSP（上线必要调整范围外，后续如需单独评估）；不引入外链/外部资源；③ **canonical/OG 本轮不新增**（SPA 单一 `index.html` 无法为多路由提供正确 canonical，且不属上线必需调整；现有 `<title>` / `<meta name="description">` / `<meta name="color-scheme">` / favicon / `<html lang>` / 首屏内联主题脚本保持不变）；④ 保持三主题、中英双语、真实斗拱 logo、Material 3 样式与既有 site vitest 4 文件 32 用例基线；不新增页面/不改内容视觉 | D0 §3.3 / §4 待复核项 2/3、D1 ⚠️A21、D2 FR-36；§3.7.4 |
| D-21 | **部署文档与同步范围契约（2027-01-02 批注修正）**：新增 `site/README.md`（站点结构、视觉系统、本地开发/构建/预览命令、Cloudflare Pages 项目 `dougong` 与两域名、Cloudflare Pages Git 集成自动部署与构建配置〔无 GitHub Actions/Secrets〕、零外呼 RUM 排除说明、安全纪律）；`README.md` 仅追加官网入口链接 `https://dougong.tonyxyz.com`；`docs/help` 受影响说明中英成对同步（`zh/en modules/help.md`、`zh/en faq/common.md`，`updated: 2027-01-02`）；`scripts/help/lib/constants.mjs` 官方站点主机白名单与测试；不改 `docs/RELEASING.md` | D0 §3.3、D2 FR-35、2027-01-02 用户批注；§3.7.5、§3.7.6 |

### 1.4 领域对象总览

| 聚合根 | 域内对象 / 值对象 | 子流程 | 关联领域对象 |
|--------|-------------------|--------|-------------|
| —（**0 聚合根**；内容/目录/清单均为只读内容源与构建期投影，无一致性边界、无生命周期入口、无状态机，详见 domain-model.md v1.39 第一部分） | 域内对象-实体 3 个：帮助文档条目（help_doc_entry）、错误码目录条目（error_code_entry）、版本文档条目（release_entry）；值对象 2 个：错误码释义（error_code_description）、下载与校验说明（download_verification_guide） | 无 | 无（不持有任何外部域聚合根 ID，不落库；跨域为只读消费 + 遵奉会话/路由守卫 + panel-core 菜单接入，见 §1.5 / §4.6） |

**领域对象清单（与 domain-model.md v1.39 第三部分一致）**：

| 对象名 | 分类 | 标识 | 事实源 / 载体 | 对应 FR | 详述章节 |
|--------|------|------|---------------|---------|---------|
| 帮助文档条目（help_doc_entry） | 域内对象-实体（投影集合条目） | `lang + slug` | `docs/help/{zh,en}/**/*.md` + frontmatter；构建期派生为 `docs.<lang>.json` / `nav.<lang>.json` / `search.<lang>.json` | FR-01~07、FR-13~14、FR-22~25 | §4.1 |
| 错误码目录条目（error_code_entry） | 域内对象-实体（只读参考目录投影条目） | `code` | `backend/internal/errcode` + 包外 `errcode.New` 定义 + 各 `api-*.md §3.4` + `meta.json` → `docs/help/generated/error-codes.json`（入库校验产物）→ 生成 `errors.json` | FR-08~10、FR-16、FR-24 | §4.2 |
| 错误码释义（error_code_description） | 值对象（内嵌错误码目录条目） | 无（随 code 1:1） | `docs/help/error-codes/meta.json`（人工维护，每次构建整体替换） | FR-08 | §4.3 |
| 版本文档条目（release_entry） | 域内对象-实体（构建期投影条目） | `tag/version` | `CHANGELOG.md` 正式小节 + `docs/help/en/changelog/<tag>.md` → `versions.json`（仅官网） | FR-11、FR-25、FR-26 | §4.4 |
| 下载与校验说明（download_verification_guide） | 值对象（构建期整理） | 无（单例内容） | `docs/help/releases/download-guide.json`（人工维护）+ 与 `README.md` / `SECURITY.md` / `install.sh` 一致性校验 → `download-guide.json`（仅官网） | FR-12、FR-20、FR-27、FR-28 | §4.5 |

**构建期派生数据（过程数据 P7，不入领域对象清单）**：`meta.json`、`nav.<lang>.json`、`docs.<lang>.json`、`search.<lang>.json`、`errors.json`、`versions.json`、`download-guide.json`（均为确定性构建产物、不入库）；面板/官网打包后的静态资源。**过程数据（P1/P2/P3）**：搜索关键词、筛选条件、加载/展开/复制状态、主题偏好（本机 localStorage）、当前语言（目录/URL 派生）。

**2027-01-02 增量（官网发布上线，domain-model v1.43）：零新领域对象**——Cloudflare Pages 项目/自定义域名/默认域名/HTTPS 自动证书/GitHub Actions 运行属外部平台资源与执行态（P6）；`.github/workflows/deploy-site.yml`、`site/README.md`、`site/public/_headers`、`.gitignore` `.wrangler/`、README 官网入口属仓库配置/文档资产；GitHub Secrets 变量名与权限属仓库设置变量名（真实值不入库）；首次上线/部署触发/线上核验记录属过程数据（P7，Gate 报告/INDEX）；上述均不入领域对象清单，无新增聚合根/域内对象/值对象/子流程/关联领域对象（详证见 `prd-help.md` 4.11 / 第六部分与 `domain-model.md` v1.43 增量）。**部署/上线失败表达**：本增量无新增运行时业务错误码——部署流水线结果以 GitHub Actions 运行状态 / 步骤日志 / 退出码与 wrangler 平台输出表达；首次上线与线上核验结果以核验记录表达；不进入 API 包络、不占 `HELP_` 前缀。

**功能类型判定（分册 Step 1）**：无聚合根 → **工具类**（内容/工具混合型 + 集成对接型 + 部署运维（CI/CD 发布）型：构建期生成/校验工具 + 只读内容与静态站 + 官网托管上线与自动部署）；Step 2 混合模式不适用（工具类跳过管理模式；无持久化领域对象、无自管/托管数据）；裁剪说明：第 2 章按 0 聚合根说明（无跨聚合）；第 3 章必填（虽无新增 HTTP，含接口规范/依赖/权限/公共规范、构建契约与部署契约 §3.7）；第 4 章按 5 个领域对象/值对象逐对象展开（增量零新对象，无状态模型与子流程，逐节注明不适用；部署契约为 §3.7 基础设施/应用层契约，不新增对象章节）；第 5 章列对外契约清单（无新增 HTTP 接口、无 SQL、无 DDL，新增部署契约见 §5.1）。

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| account-auth | 遵奉者（复用既有） | 面板内置帮助位于 HttpOnly Cookie 会话与前端路由守卫之后（R-02）；不新增权限键、不新增审计动作码；复用既有错误码 `AUTH_001/002/008`、`RATE_LIMITED`；不写审计（纯只读） |
| panel-core | 框架 + 菜单/路由承载（XM-1 待同步项）+ 既有接口复用 | 新增侧边菜单「帮助」与前端路由 `/help`：`MenuItem{Key:"help", Title:"帮助", Path:"/help", Icon:"help", Order:920, 无 Permission, Visibility:[admin,readonly]}`（§4.6）；复用既有 `GET /panel/menu/list`（菜单树下发）与 `GET /panel/system/version`（可选当前版本展示）；不新增 `/help/...` HTTP 接口；路由位于 panel-core 全局中间件链（Entry → Host → RateLimit）之后的登录会话内 |
| 各业务模块文档与仓库文档 | 只读消费（构建/内容建设） | 功能手册、更新日志、校验说明、CLI/配置参考、安全与权限取材自各模块 BA/FL/PRD/PageSpec、`README.md` / `CHANGELOG.md` / `SECURITY.md` / `CONTRIBUTING.md` / `docs/RELEASING.md`；不反向修改。**2027-01-02 增量显式例外**：`README.md` 仅追加官网入口链接 `https://dougong.tonyxyz.com`；`docs/help` 受影响官网说明（modules/help 与 faq/common 中英成对）由本模块同步更新；不改 `docs/RELEASING.md` |
| 错误码注册表 + 各 `api-*.md §3.4` | 只读消费（构建/测试期） | `helpgen` 抽取 `errcode.New` 定义（含包外 `K8S_001~005` 等；排除 `TEST_*`）与固定文案，合并 `meta.json`，交叉核对各 `api-*.md §3.4`；不修改注册表与 api 文档 |
| migration | 只读消费（内容建设） | 迁移指南与 `MIG_001~026` 排障内容以 `prd-migration.md` / `api-migration.md` / PageSpec / CLI 契约为准；migration 产物落定后定稿 |
| 发布流程与资产 | 只读消费 / 同源复用 | `.github/workflows/release.yml` 产物命名与签名口径、`install.sh` 行为、`SECURITY.md` 校验链；真实斗拱 logo（`frontend/public/favicon.svg` / `docs/assets/logo.svg`）与面板字体同源复用（不自造） |
| 本机构建/浏览器环境（非业务域） | 构建工具链 + 浏览器能力 | Node 22/pnpm（`scripts/help/cli.mjs`、`site/` 构建、`frontend` 构建）、Go 1.26（`backend/cmd/helpgen`）；浏览器 localStorage（主题偏好）、`matchMedia`、剪贴板 API；构建期零网络（R-09） |
| Cloudflare Pages（外部平台，2027-01-02 增量） | ACL（外部平台） | 托管官网纯静态产物 `site/dist`：项目 `dougong`（生产分支 `main`）、默认域名 `dougong.pages.dev`、自定义域名 `dougong.tonyxyz.com`（CNAME → `dougong.pages.dev`，Cloudflare 代理与自动 HTTPS）；本域只引用公开域名/项目名，不引入运行时代码/SDK；不迁移其他域名 DNS、不改其他 Pages 项目；账号/凭据不入库（§3.7.1） |
| GitHub Actions + GitHub Secrets（外部 CI，2027-01-02 增量） | 遵奉者（外部 CI） | 按 GitHub Actions 语法定义 `.github/workflows/deploy-site.yml`（`deploy-site`：push main 路径过滤 + `workflow_dispatch`、`permissions: contents: read`、`concurrency: deploy-site`、Node 22 + pnpm 构建 `site`、`cloudflare/wrangler-action@v3` 部署 `site/dist --project-name=dougong --branch=main`）；Secrets 仅写变量名与权限（`CLOUDFLARE_API_TOKEN` / `CLOUDFLARE_ACCOUNT_ID`），真实值只在仓库 Secrets 与操作者本机登录态（§3.7.2 / §3.7.3） |

## 2. 跨聚合根设计

本模块 **0 聚合根**，无跨聚合根不变量、无跨聚合根编排（第 2 章按 0 聚合根裁剪说明）。

```
docs/help/（事实源）
├── 帮助文档条目（域内对象-实体，标识 lang+slug）
│     ← docs/help/{zh,en}/**/*.md + frontmatter（成对同 slug）
├── 错误码目录条目（域内对象-实体，标识 code）
│     ├── 内嵌 → 错误码释义（值对象，meta.json）
│     └── ← errcode 注册表 + 包外 errcode.New 定义 + 各 api-*.md §3.4
├── 版本文档条目（域内对象-实体，标识 tag）
│     ← CHANGELOG.md 正式小节 + docs/help/en/changelog/<tag>.md
└── 下载与校验说明（值对象）
      ← docs/help/releases/download-guide.json + README/SECURITY/install.sh 一致性校验

构建期派生（P7，零台账不入库）：
  meta.json / nav.<lang>.json / docs.<lang>.json / errors.json / search.<lang>.json
  [+ site: versions.json / download-guide.json]
        │
        ├──→ frontend/src/generated/help/（面板内置帮助数据，随前端构建内嵌，/help 路由懒加载）
        └──→ site/src/generated/help/（官网静态站数据，随 site 构建输出 site/dist/）
```

对象关系与一致性说明：

| 关系 | 说明 | 一致性保证 |
|------|------|-----------|
| 帮助文档条目 ↔ 错误码目录条目 | 文档 `relatedErrorCodes` 可引用错误码或码族（如 `MIG_007`、`MIG_`）；迁移指南引用 `MIG_001~026` | 构建校验（FR-06）：引用必须存在（错误码或码族）；不成立即构建失败 |
| 错误码目录条目 ↔ 错误码释义 | 1:1 内嵌；释义 meta 以 code 为键 | 生成/校验（`helpgen`）：meta 键集合 = 注册表符号集合；每条释义中英齐全；无多余/旧名/固定文案字段 |
| 版本文档条目 ↔ 帮助文档条目 | 更新日志页（`category=changelog`）与 `versions.json` 共用 `CHANGELOG.md` 同一正式小节与英文摘要 | 构建校验：英文摘要按 tag 一一对应；小节格式不符失败 |
| 下载与校验说明 ↔ 发布材料 | 安装命令/校验身份/颁发方/跳过变量来自 `README.md` / `SECURITY.md` / `install.sh` | 构建校验：关键命令/常量必须在源文档出现；外链白名单；无虚构哈希 |
| 所有生成数据 ↔ 两处消费 | 面板与官网共用同一份源与同一生成脚本（`scripts/help/cli.mjs`），字段结构一致（官网另含版本/下载数据） | 同一脚本一次产出；CI `help-check`/构建校验失败阻断 |

## 3. 应用/基础设施层设计

### 3.1 接口规范

| 项 | 规范 |
|----|------|
| 本模块新增 HTTP 接口 | **0 个**（D-01）：无 `/help/...` 服务端接口、无 `/api/v1` 路径、无 WebSocket；面板内置帮助数据由构建期生成并随前端构建内嵌（`/help` 路由懒加载），官网为纯静态站 |
| 既有复用接口（契约不变，仅登记使用方式） | ① `GET /panel/menu/list`（api-panel-core.md v3.9 §D-P07 / 4.1.4）：下发菜单树，含新增节点 `{key:"help", title:"帮助", path:"/help", icon:"help", order:920}`（无 `children`；无 Permission）；前端由既有 `panelStore` 加载，帮助页不直接调用；② `GET /panel/system/version`（api-panel-core.md v3.9 4.1.4）：帮助首页展示当前面板版本（可选；`frontend/src/api/panel.ts` 既有 `versionGet({silent:true})`）；失败静默降级不阻塞帮助页。两接口均**不改动**契约与错误码（复用既有包络/守卫/错误码） |
| 构建/校验 CLI（非 HTTP、非运行时） | `backend/cmd/helpgen export` / `check`（§3.6）；`scripts/help/cli.mjs build --target frontend` / `--target site` / `verify`（§3.6）；退出码 0=成功 / 1=校验或生成失败 / 2=用法或参数错误（沿 api-panel-core D-P17 CLI 退出码约定） |
| 数据文件契约（非 HTTP，前后端/两处交付共享） | `docs/help/generated/error-codes.json`（入库校验产物）；生成目录 `frontend/src/generated/help/` 与 `site/src/generated/help/` 下的 `meta.json`、`nav.<lang>.json`、`docs.<lang>.json`、`errors.json`、`search.<lang>.json`，官网另含 `versions.json`、`download-guide.json`；字段与顺序见 §3.5/§3.6/§4 |
| 部署契约（非 HTTP，2027-01-02 增量） | Cloudflare Pages 托管与域名（§3.7.1）、GitHub Actions `.github/workflows/deploy-site.yml`（`deploy-site`，§3.7.2）、部署凭证与缺失保护（§3.7.3）、`site/public/_headers` 与 404/SPA 回退（§3.7.4）、`site/README.md` 与文档同步（§3.7.5）、上线核验（§3.7.6）；均为非 HTTP 契约，不改变本模块 **0 个新增 HTTP 接口**口径 |
| HTTP 方法 / 响应包络 / 认证 / CSRF / 中间件链 | 本模块无新增 HTTP 接口，故不定义新的方法/包络/CSRF；既有复用接口保持既有契约（GET；包络 `{code,message,data}`；HttpOnly Cookie 会话；全局链 EntryPathGuard → HostGuard → RateLimit 之后） |
| 用户类型标注 | 面板内置帮助：登录会话即可（admin / readonly / 自定义角色登录用户；无 Permission；访客未登录由前端路由守卫导向 `/login`）；官网：访客（未认证操作者）公开只读（管理员/只读用户以访客身份访问）；见 §3.3 |
| 路径格式 | 本模块新增 HTTP 接口 0 个 → 无接口路径（M2 N/A 有据）；既有复用接口 `/panel/menu/list`、`/panel/system/version` 为既有 `/panel/{resource}/{action}` 三段式，不在本模块改动 |
| 分页/筛选 | 无服务端分页/查询参数（纯前端本地过滤）；搜索/筛选的查询归一化与上限见 §3.5（`HELP_SEARCH_MAX_QUERY_LENGTH=128`、`HELP_SEARCH_RESULT_LIMIT=50`） |
| 可空/时间/编码纪律 | JSON 字段 camelCase；`schemaVersion: 1`；UTF-8、LF、2 空格缩进；可空字段显式 `null`（`source`、`prev`、`next`、`latest`）；日期 `YYYY-MM-DD`（`updated`、`date`）；无构建时间戳；确定性排序（D-16） |
| 超时/限制 | 构建期无网络；搜索查询最大长度 128、结果上限 50；无运行时超时/并发约束（静态数据与本地检索） |

### 3.2 依赖与约束

| 依赖 | 类型 | 约束 |
|------|------|------|
| account-auth 会话与前端路由守卫（既有） | 遵奉者 | 面板内置帮助位于登录会话与既有路由守卫之后（R-02）；**不新增权限键、不新增审计动作码**；仅复用错误码 `AUTH_001/002/008`、`RATE_LIMITED`；不写审计（纯只读） |
| panel-core（S-09 / S-10 菜单与路由挂载；既有 `GET /panel/menu/list`、`GET /panel/system/version`） | 框架 + 跨模块待同步项 XM-1 | 新增菜单项 `help`（无 Permission、Visibility `[admin, readonly]`、Order 920、Icon help）与前端路由 `/help`；登记为待同步项，panel-core 菜单清单文档与代码阶段落实（本轮不代改）；复用既有接口不改契约 |
| 各业务模块文档 + 仓库文档（README / CHANGELOG / SECURITY / CONTRIBUTING / docs/RELEASING） | 只读消费（构建/内容建设） | 仅只读取材；不反向修改；覆盖清单 `docs/help/coverage.json` 覆盖 18 个已发布模块及页面/页签 key；构建校验缺失即失败 |
| 错误码注册表（`backend/internal/errcode` + 包外 `errcode.New` 定义，如 `internal/service/k8smgmt/errors.go`） | 只读消费（构建/测试期） | `helpgen` AST 扫描 `errcode.New`/`New` 字面量（排除 `TEST_*`；同码多定义文案一致）；不修改注册表；固定文案只取自注册表 |
| 各 `api-*.md §3.4` | 只读消费（构建/测试期） | 覆盖交叉核对（api 文档出现的业务码须在目录；目录未在 api 文档出现的码须登记豁免），不修改 api 文档 |
| migration 产物（`prd-migration.md` / `api-migration.md` / PageSpec / CLI 契约 / `MIG_001~026`） | 只读消费（内容建设） | 迁移指南与 `MIG_` 排障来源；migration 产物落定后定稿（未定稿则构建校验拦截） |
| 发布流程与资产（`release.yml` / `install.sh` / `SECURITY.md` / `README.md`；`frontend/public/favicon.svg` / `docs/assets/logo.svg` / 面板字体） | 只读消费 / 同源复用 | 版本产物命名与签名口径一致；logo/字体同源拷贝（不自造）；不修改源资产 |
| 构建工具链（Go 1.26 / Node 22 / pnpm；`scripts/help/cli.mjs`） | 构建期运行环境 | Node ESM 零第三方运行时依赖；构建只读本地文件、**零网络**；Go 工具仅标准库 + `internal/errcode`；不引入第三方文档平台运行时 |
| 浏览器能力（localStorage / matchMedia / 剪贴板） | 客户端能力 | localStorage 仅存 `dougong-site-theme`；剪贴板仅复制命令/代码块；不支持时降级不报错；不向服务端写入 |
| Cloudflare Pages 托管平台（外部平台，2027-01-02 增量） | ACL（外部平台） | 托管 `site/dist`、项目 `dougong`（生产分支 `main`、纯静态无 Functions/Workers）、默认域名 `dougong.pages.dev`、自定义域名 `dougong.tonyxyz.com`（CNAME → `dougong.pages.dev`、HTTPS 自动）；仅经主会话本机 wrangler 与 `deploy-site` 流水线操作；账号/凭据不入库；不迁移其他域名 DNS、不改其他 Pages 项目（§3.7.1） |
| GitHub Actions + GitHub Secrets（外部 CI，2027-01-02 增量） | 遵奉者（外部 CI） | `.github/workflows/deploy-site.yml`（`deploy-site`）按标准动作编写（`actions/checkout@v4`、`pnpm/action-setup@v4`、`actions/setup-node@v4`、`cloudflare/wrangler-action@v3`）；Secrets 仅变量名与权限，真实值只在仓库 Secrets 与操作者本机登录态；未配置 `CLOUDFLARE_API_TOKEN` 只构建跳过部署并提示；既有 `ci.yml` 不改（§3.7.2 / §3.7.3） |
| 官方站点主机白名单（2027-01-02 增量） | 本模块校验常量扩展 | `scripts/help/lib/constants.mjs` 扩展 `HELP_SITE_OFFICIAL_HOSTS`（`dougong.tonyxyz.com` / `dougong.pages.dev`）并接入 `isAllowedExternalUrl` / `isAllowedHostForText`；docs/help 内容可引用官网地址/链接（仅 https + 主机精确匹配）；其他外部域名仍拒绝（§3.4 / §3.6.2） |
| 外部系统 / 第三方服务 | 无外部业务系统；发布侧外部平台见上（2027-01-02 增量） | 无运行时外呼（R-09）；用户点击 GitHub Releases 等外链由浏览器发起不属站点外呼；官网静态运行时仍零遥测零外呼；Cloudflare Pages 与 GitHub Actions 为发布/托管侧外部平台（§3.7） |

### 3.3 权限模型

**角色定义**（枚举 `panel_role` 既有定稿，admin / readonly；自定义角色 code `custom-<id>` 为运行期标识、不在枚举池；官网访客为未认证读者）：

| 角色 | 定义 | 可获得方式 |
|------|------|-----------|
| 访客（未认证操作者） | 官网公开读者：只读浏览首页/文档站/下载版本页；**不可访问面板内置帮助**（未登录由前端路由守卫导向 `/login`） | 公开静态站点（无需账号） |
| 管理员（admin） | 面板内置帮助全部只读功能 + 官网（以访客身份） | account-auth 初始化/用户管理创建（内置 admin；权限通配） |
| 只读用户（readonly） | 面板内置帮助同一只读功能 + 官网（以访客身份） | 管理员创建并指派（内置 readonly；自定义角色登录用户同样可读面板帮助） |
| 自定义角色登录用户 | 面板内置帮助只读功能（无 Permission，登录会话即可）+ 官网（以访客身份） | account-auth 角色与权限管理创建并指派（code `custom-<id>`，非枚举值） |

**操作权限矩阵**：

| 操作 / 资源 | 访客（未认证） | 管理员（admin） | 只读用户（readonly） | 自定义角色登录用户 | 校验方式 |
|------------|----------------|----------------|---------------------|-------------------|---------|
| 面板内置帮助页面 `/help`（帮助首页 / 文档阅读 / 帮助搜索 / 错误码查询） | ✗（未登录 → `/login`） | ✓ | ✓ | ✓（登录即可） | 前端路由守卫 `requiresAuth`（MainLayout 布局路由）；**无 Permission meta**；后端无 help HTTP 接口；不新增权限键 |
| 面板侧栏菜单项「帮助」 | ✗（未登录无菜单） | ✓ | ✓ | ✓ | 既有 `GET /panel/menu/list` 菜单过滤：`MenuItem.Permission` 为空 + `Visibility` 含 admin 与 readonly → 内置 admin/readonly 与自定义角色均可见（既有 `menuVisible` 规则） |
| 官网首页 / 文档站 / 下载与版本页（全部公开页面） | ✓ | ✓（以访客身份） | ✓（以访客身份） | ✓（以访客身份） | 官网静态公开只读，无登录、无会话、无写操作 |
| 帮助内容读取 / 本地搜索 / 错误码查询 / 版本查看 | ✗（面板） / ✓（官网） | ✓ | ✓ | ✓ | 纯前端本地数据（生成 JSON）；无服务端写、无用户数据落库、不记录搜索词 |
| 写操作（内容编辑 / 收藏 / 评论 / 反馈 / 表单提交） | — 无 | — 无 | — 无 | — 无 | 本模块无写接口、无写入口、无审计动作码（OUT） |
| 审计写入 | — | — | — | — | 不写审计（R-03 仅变更类操作；本模块纯只读） |

**数据权限规则**：无行级隔离（全部内容为公开只读或面板登录可读）；无用户私有数据、无敏感字段；`localStorage` 主题偏好仅存本机浏览器，不写服务端/账号偏好；面板内置帮助与官网内容完全同源同数据（管理员/只读用户同一数据）。

### 3.4 公共规范

**错误码**（本模块**新增业务错误码 0 个**；不调用 `errcode.New`、不注册 `HELP_` 编码；`HELP_` 前缀保留未分配；全仓非测试 Go 源码与既有 `api-*.md` 扫描 `HELP_` 命中 0；当前业务错误码符号 389 个（20 个码族，含 19 个编号码族〔含 `SEC_`〕与通用码 `RATE_LIMITED` / `NOT_FOUND` / `INTERNAL`；以 `docs/help/generated/error-codes.json` 实跑为准）——本模块错误码目录全量收录，见 §4.2；以下为复用既有错误码与保留前缀说明）：

| code | 标识 | HTTP 语义（既有） | 说明（使用场景 / 来源） |
|------|------|------------------|------------------------|
| 0 | OK | 成功 | 既有响应包络成功码（复用；本模块无新增 HTTP 接口） |
| —（新增 0 个） | — | — | **本模块不新增、不注册任何业务错误码**（不写 `errcode` 注册表；不新增 `HELP_xx` 编号；所有帮助/官网纯只读/构建期能力无运行时业务错误） |
| —（2027-01-02 增量新增 0 个） | — | — | **官网发布上线（S-109~S-111 / FR-29~36）不新增运行时业务错误码**（全局唯一性维持：新增 0 个，`HELP_` 前缀仍保留未分配）；部署/构建失败以 GitHub Actions 运行状态 + 步骤日志 + 非 0 退出表达（不进入 API 包络、不占 `HELP_`）；首次上线与线上核验失败以核验记录表达；Cloudflare/wrangler 平台错误不属本模块错误码体系 |
| HELP_（保留） | — | — | 预留给 help 域未来运行时错误码；当前**未分配**（`HELP_` 前缀与既有 389 个业务错误码无冲突）；如未来引入 `HELP_` 族，由 `helpgen` 自动纳入错误码目录并需同步更新本表（本次无码） |
| AUTH_001 | UNAUTHENTICATED | 401 | 未登录——面板内置帮助路由 `/help` 在未登录时由既有路由守卫导向登录页；既有接口（`/panel/menu/list` 等）未登录复用本码（api-account-auth.md §3.4） |
| AUTH_002 | SESSION_EXPIRED | 401 | 会话过期——前端 http.ts/路由守卫既有处理（跳登录）；复用，非本模块新增 |
| AUTH_008 | FORBIDDEN | 403 | 权限不足——既有接口通用（本模块不新增权限守卫；帮助页无权限键，仅登录会话）；复用，非本模块新增 |
| RATE_LIMITED | （跨模块公共码） | 429 | 访问频次超限——panel-core 全局中间件；既有接口可能返回；本模块不定义限流码（api-panel-core.md §3.4）；复用 |
| NOT_FOUND | （通用码） | — | `errcode` 注册表既有通用码（`common` 模块）；错误码目录全量收录；非本模块新增 |
| INTERNAL | （通用码） | 500 语义 | `errcode` 注册表既有通用码（`common` 模块）；错误码目录全量收录；非本模块新增 |

> **构建/校验工具错误不是业务错误码**：`backend/cmd/helpgen` 与 `scripts/help/cli.mjs` 以进程退出码表达结果——`0`=成功；`1`=校验/生成失败（输出诊断行：规则/文件/字段/原因）；`2`=用法或参数错误；不写 `errcode` 注册表、不进入 API 包络、不占用 `HELP_` 前缀。**全局唯一性**：新增错误码集合为空（0 个），`HELP_` 前缀未被现有错误码占用；错误码目录的 `code` 集合与注册表严格相等（§4.2）。

**枚举引用**（全部引用枚举池 `04-business-enum.md`；M3 核对；本模块无内联重定义）：

| 枚举标识 | 取值 | 来源池 | 用途 |
|---------|------|--------|------|
| help_doc_category | quick_start \| module_manual \| reference \| error_codes \| faq \| troubleshooting \| security \| changelog \| migration | 04-business-enum.md（D2 定稿） | 文档 frontmatter `category`、导航/分类树、搜索索引 `category`、官网文档入口卡片映射 |
| help_doc_lang | zh-CN \| en-US | 04-business-enum.md（D2 定稿） | 文档目录 `zh/` `en/`、生成数据语言、官网 URL 前缀（`/` 与 `/en/`） |
| help_site_theme | system \| light \| dark | 04-business-enum.md（D2 定稿） | 官网主题模式（localStorage `dougong-site-theme`；缺省 system；首屏内联脚本解析） |
| panel_role | admin \| readonly | 04-business-enum.md（既有定稿） | 角色定义与权限矩阵（自定义角色 code 非枚举值） |
| 说明 | 错误码 `family` / `module` 为码族前缀与模块映射常量（编译期，不入枚举池）；`schemaVersion`、搜索权重、常量值非枚举 | — | 不在 DTO/数据中内联定义新枚举 |

> **2027-01-02 增量**：枚举零新增、零扩值——部署相关值（项目名 `dougong`、生产分支 `main`、域名 `dougong.tonyxyz.com` / `dougong.pages.dev`、Secrets 变量名、路径过滤、响应头名/缓存指令、HTTP 头值）均为配置常量/外部平台标识，非业务枚举、不入枚举池；`help_doc_category` / `help_doc_lang` / `help_site_theme` / `panel_role` 引用与取值保持不变（M3 核对通过）。

**审计动作码**：**无新增（0 条）**——本模块纯只读/构建期能力，不产生变更类操作，不写审计（R-03 仅变更类操作留痕；帮助页/官网均不写审计；无审计字典登记）。

**业务常量**（编译期常量 / 仓库路径约定，非枚举池条目；D-02 / D-04 / D-13 / D-14 / D-16）：

| 常量 | 值 | 说明 |
|------|-----|------|
| HELP_DOC_ROOT | `docs/help` | 帮助文档源根目录（`zh/`、`en/` 成对文件） |
| HELP_DOC_LANGS | `zh-CN`,`en-US` | 支持语言（`help_doc_lang`） |
| HELP_DOC_CATEGORIES | `quick_start`,`module_manual`,`reference`,`error_codes`,`faq`,`troubleshooting`,`security`,`changelog`,`migration` | 顶层分类固定顺序（`help_doc_category` 9 值） |
| HELP_COVERAGE_FILE | `docs/help/coverage.json` | 模块 × 页面/页签覆盖清单 |
| HELP_ERROR_META_FILE | `docs/help/error-codes/meta.json` | 错误码双语释义元数据（人工维护） |
| HELP_ERROR_EXEMPTIONS_FILE | `docs/help/error-codes/exemptions.json` | 错误码 api 文档覆盖豁免清单（默认空） |
| HELP_ERROR_CODES_FILE | `docs/help/generated/error-codes.json` | 错误码权威目录（构建期生成并提交入库的校验产物） |
| HELP_RELEASES_GUIDE_FILE | `docs/help/releases/download-guide.json` | 安装/升级/校验说明源（人工维护，构建期校验） |
| HELP_EN_CHANGELOG_DIR | `docs/help/en/changelog` | 英文发布摘要目录（`<tag>.md`，与 CHANGELOG 正式小节一一对应） |
| HELP_GENERATED_FRONTEND_DIR | `frontend/src/generated/help` | 面板内置帮助生成数据目录（不入库） |
| HELP_GENERATED_SITE_DIR | `site/src/generated/help` | 官网生成数据目录（不入库） |
| HELP_SCHEMA_VERSION | `1` | 全部生成 JSON 的 `schemaVersion` |
| HELP_PUBLISHED_MODULES | `account-auth`,`panel-core`,`monitoring`,`service-mgmt`,`file-manager`,`site-mgmt`,`database-mgmt`,`terminal`,`firewall`,`docker-mgmt`,`cron-backup`,`env-mgmt`,`db-tools`,`app-mgmt`,`k8s-mgmt`,`migration`,`help`,`server-security` | 已发布模块覆盖清单（18 个；`coverage.json` 模块集合必须等于此集合） |
| HELP_ALLOWED_EXAMPLE_DOMAINS | `example.com` | 文档/示例唯一允许的示例域名 |
| HELP_ALLOWED_EXAMPLE_IPS | `203.0.113.10` | 文档/示例唯一允许的示例 IP |
| HELP_EXTERNAL_LINK_ALLOWLIST | `github.com/xyztony999/dougong`（仓库前缀）、`raw.githubusercontent.com/xyztony999/dougong/`（仓库 raw 前缀）、`token.actions.githubusercontent.com`（主机精确）、`dougong.tonyxyz.com` 与 `dougong.pages.dev`（正式官网站点主机，2027-01-02 扩展） | 外部链接白名单（其余外部链接构建校验失败）。**匹配方式**：仅 `https`；主机小写比较；前两项按「主机 + 仓库路径前缀」放行——`github.com/xyztony999/dougong` 放行该仓库根及任意仓库内公开路径（含 `/blob/main/LICENSE`、`/issues`、`/security/advisories`、`/releases/...`），`raw.githubusercontent.com/xyztony999/dougong/` 放行仓库 raw 文件（含 `install.sh`），`token.actions.githubusercontent.com` 仅作发布工作流身份 / Sigstore 颁发方说明的精确主机匹配；**2027-01-02 扩展：正式官网站点主机 `dougong.tonyxyz.com`（自定义域名）与 `dougong.pages.dev`（Cloudflare Pages 默认域名）按主机精确匹配放行官网任意路径（仅 `https`；不放行 `*.tonyxyz.com` 其他子域、伪装后缀或 `http`）**；其他域名、伪装前缀（如 `github.com/xyztony999/dougong-evil`）或 `http` 一律失败。对应常量 `HELP_SITE_OFFICIAL_HOSTS`（`scripts/help/lib/constants.mjs`）同时用于 `isAllowedHostForText`（允许 docs/help 文本示例出现官网主机）；`README.md` 不在 docs/help 合规扫描范围（仅 `installCommand` 逐字校验与 64 位 hex 禁止） |
| HELP_SITE_THEME_STORAGE_KEY | `dougong-site-theme` | 官网主题偏好 localStorage 键 |
| HELP_SITE_THEME_VALUES | `system`,`light`,`dark` | 主题取值（`help_site_theme`） |
| HELP_SITE_BASE_ENV | `SITE_BASE`（缺省 `/`） | 官网构建基础路径环境变量（构建期，仅 `site/`） |
| HELP_SITE_BREAKPOINTS | `1100px`,`960px`,`860px`,`640px`,`520px` | 官网响应式断点；内容最大宽 1200px；文档侧栏 264px；文档页内目录 210px（≥961px 显示）；2027-01-02 视觉改版同步 |
| HELP_SEARCH_MAX_QUERY_LENGTH | `128` | 搜索查询最大长度（超出截断） |
| HELP_SEARCH_RESULT_LIMIT | `50` | 本地搜索结果上限（契约值 50；D4 已按 50 落地） |
| HELP_MENU_KEY / TITLE / PATH / ICON / ORDER | `help` / `帮助` / `/help` / `help` / `920` | 面板菜单项与路由契约（XM-1；`Order 920` 位于 panel-settings 900 / panel-about 910 之后） |
| HELP_PANEL_ICON_COMPONENT | `HelpCircleOutline`（`@vicons/ionicons5`，已核对导出存在） | 面板菜单图标映射（`MainLayout.vue` `MENU_ICONS.help`） |
| HELP_TOOL_EXIT_OK / FAIL / USAGE | `0` / `1` / `2` | 构建/校验工具退出码（沿 api-panel-core D-P17） |
| HELP_ERROR_FAMILY_ORDER | `AUTH`,`APP`,`CB`,`CERT`,`DBM`,`DBT`,`DK`,`ENV`,`FILE`,`FW`,`K8S`,`MON`,`PANEL`,`QD`,`SITE`,`SVC`,`TERM`,`MIG`,`SEC`,`COMMON` | 错误码码族固定排序（目录 `order`/`families` 顺序） |
| HELP_ERROR_COMMON_ORDER | `RATE_LIMITED`,`NOT_FOUND`,`INTERNAL` | 通用码（family=COMMON）固定顺序 |
| HELP_RELEASE_NOTES_MAX_SUMMARY | `200` | 版本 `summary`/`summaryEn` 纯文本摘要最大字符数（超出截断） |
| HELP_DOWNLOAD_GUIDE_MAX_MIRRORS | `10` | `mirrorExamples` 最大条数（D-09） |
| HELP_MARKDOWN_ALLOWED_HEADINGS | `h2,h3,h4` | 文档正文允许标题级别（文档标题为 h1 由页面渲染） |
| HELP_BUILD_TARGETS | `frontend`,`site` | `scripts/help/cli.mjs build --target` 取值 |
| HELP_SITE_PROJECT / PRODUCTION_BRANCH | `dougong` / `main` | Cloudflare Pages 项目名与生产分支（§3.7.1；D-17） |
| HELP_SITE_DEFAULT_DOMAIN / CUSTOM_DOMAIN | `dougong.pages.dev` / `dougong.tonyxyz.com` | 官网默认域名与自定义域名（自定义域名 CNAME → `dougong.pages.dev`，Cloudflare 代理与自动 HTTPS；§3.7.1；D-17） |
| HELP_SITE_OFFICIAL_HOSTS | `dougong.tonyxyz.com`,`dougong.pages.dev` | 官方站点主机白名单（`scripts/help/lib/constants.mjs` 必落；`isAllowedExternalUrl` / `isAllowedHostForText` 仅 https + 主机精确匹配；§3.4 / D-21） |
| HELP_SITE_HEADERS_FILE | `site/public/_headers` → 构建产物 `site/dist/_headers` | 安全响应头与缓存策略文件（Vite 原样复制；仅 Cloudflare Pages 生效；具体头/缓存见 §3.7.4；D-20） |
| HELP_DEPLOY_WRANGLER_IGNORE | `.wrangler/` | 本地 wrangler 状态目录，`.gitignore` 增补忽略（§3.7.3；D-19） |
| HELP_DEPLOY_PROVIDER | Cloudflare Pages Git 集成（Cloudflare 侧构建，无 GitHub Actions / 无 Secrets） | 官网自动部署方式（2027-01-02 批注修正；§3.7.2；D-18） |
| HELP_DEPLOY_REPO | `xyztony999/dougong`（生产分支 `main`） | Git 集成仓库与生产分支（§3.7.2；D-18） |
| HELP_DEPLOY_ROOT_DIR | `site` | Cloudflare Pages root directory（v2 root directory 策略；仓库根无 package.json，根目录必须为 site；§3.7.2；D-18） |
| HELP_DEPLOY_BUILD_COMMAND | `pnpm install --frozen-lockfile && pnpm run build` | Cloudflare Pages 构建命令（root dir 为 site；§3.7.2；D-18） |
| HELP_DEPLOY_OUTPUT_DIR | `dist` | Cloudflare Pages 构建输出目录（相对 root directory site；§3.7.2；D-18） |
| HELP_DEPLOY_NODE_VERSION | `22` | Cloudflare 构建环境变量 `NODE_VERSION`（§3.7.2） |
| HELP_DEPLOY_PNPM_VERSION | `12.30.1` | Cloudflare 构建环境变量 `PNPM_VERSION`（与 `site/package.json` 的 `packageManager` 一致；§3.7.2） |

**配置项**：无新增 `panel_config` 表项、无新增配置文件键、无新增环境变量读取（除官网构建期可选 `SITE_BASE`，仅 `site/` 构建使用，不属面板配置）。**2027-01-02 增量**：无新增面板配置项/配置文件键/环境变量读取；部署配置位于 `.github/workflows/deploy-site.yml` 与 `site/README.md`（工作流环境变量 `CF_TOKEN` 仅在 Actions 运行期使用，非面板配置）；GitHub Secrets 属仓库设置，不写入面板配置或数据库。

**生成数据通用格式**：UTF-8、LF、2 空格缩进、`schemaVersion: 1`、确定性排序、无构建时间戳；可空字段显式 `null`；日期 `YYYY-MM-DD`；安全 HTML 片段仅由受控 Markdown 子集生成（白名单标签：h2~h4、p、ul、ol、li、pre、code、strong、em、a、table、thead、tbody、tr、th、td、blockquote、hr、br）；禁止 `script`/`iframe`/`object`/`style`/事件属性/`javascript:` 链接/`data:` 链接/内联样式；外部链接仅白名单并附 `rel="noopener noreferrer"`。

### 3.5 前端调用契约（frontend 页面所需）

> 完整页面级调用契约、页面数据绑定与验收清单见同目录 `help-frontend-contract.md`；本节为与 API 文档模板对齐的权威摘要（字段/类型/路由/主题/搜索/错误处理），两者不一致时以本节 + §3.6 为准并同步修正配套文档。本模块**不新增 `frontend/src/api/help.ts`**、**不新增 HTTP 调用**。

**调用层与数据入口**：

- **面板内置帮助**：`frontend/src/views/help/index.vue` 路由懒加载；数据从 `@/generated/help/*.json` 本地静态导入（Vite JSON 模块，随 `/help` 异步块加载，不进入首屏主包）；类型定义 `frontend/src/types/help.ts`；纯函数 `frontend/src/utils/helpSearch.ts`（本地搜索与错误码过滤，单测覆盖）。页面不调用 `/help/...` 接口、不直接 `fetch`。
- **既有 API 复用（面板）**：① `panelStore` 通过既有 `frontend/src/api/panel.ts` 的 `menuList()`（`GET /panel/menu/list`）获得菜单项 `help`（由布局进程/既有 Menu 渲染；帮助页不直接调用）；② 帮助首页可选展示当前面板版本，调用既有 `versionGet({ silent: true })`（`GET /panel/system/version`），失败静默不阻塞；③ 会话与语言由既有全局 `authStore` / `i18n`（`currentLang`）提供，帮助页不新增登录/语言接口。
- **官网静态站**：`site/` 工程从 `site/src/generated/help/*.json` 本地导入；无任何 HTTP 请求/无后端；页面组件与路由见 §3.5 官网部分与 `help-frontend-contract.md`。

**TS 类型（生成数据与前端消费，逐字段权威；可空显式 `| null`）**：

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

**前端数据文件与页面绑定**：

| 页面 / FR | 数据源（本地导入） | 关键字段 / 行为 | 面板 / 官网 |
|----------|-------------------|----------------|------------|
| 帮助入口与帮助首页（S-98-01 / FR-13） | `meta.json`、`nav.<lang>.json` | 9 类分类卡片（`nav.categories`）、`meta.docCount`、当前面板版本（既有 `versionGet({silent:true})`，失败静默）；搜索入口 | 面板 `/help` |
| 帮助文档阅读（S-98-02 / FR-14） | `docs.<lang>.json`、`nav.<lang>.json` | 按 `lang + slug` 取 `HelpDoc`；`html` 安全片段渲染；`headings` 目录；`prev`/`next`；`updated`；中英随 `currentLang`；只读 | 面板 |
| 帮助搜索（S-98-03 / FR-15） | `search.<lang>.json` | 本地 `searchHelp(index, query)`；结果跳转 `HelpDoc` 或错误码条目；高亮安全转义 | 面板 |
| 错误码查询（S-98-04 / FR-16） | `errors.json` | 按 `family`/`module` 分组筛选 + 关键词；条目详情双语字段；错误码直达 | 面板 |
| 官网外壳与呈现（S-99 / FR-17~19） | 站点 UI 字典 + 主题脚本 + logo | 顶栏/页脚/响应式；主题三态 localStorage；中英切换保持等价路由 | 官网 |
| 官网首页（S-100 / FR-20~21） | `meta.json`、`nav.<lang>.json`、`versions.json`、`download-guide.json` | Hero 安装命令（`download-guide.installCommand`）、最新版本入口（`versions.latest`）、文档入口卡片（`nav.categories`）、搜索框（跳转文档站搜索）；**不展示错误码列表** | 官网 |
| 文档分类导航与文档页（S-101-01 / FR-22） | `nav.<lang>.json`、`docs.<lang>.json` | 侧栏分类/目录、文档详情（`html`/`headings`/`prev`/`next`/`updated`）、页内目录（≥960px）、窄屏抽屉 | 官网 |
| 文档全文搜索（S-101-02 / FR-23） | `search.<lang>.json` | 同搜索契约；结果跳转；关键词由查询参数 `/docs?q=<keyword>`（en `/en/docs?q=`）承载 | 官网 |
| 错误码大全页（S-101-03 / FR-24） | `errors.json` | 全量目录分组/筛选/搜索；条目详情；直达链接 `/docs/error-codes#<code>`（en `/en/docs/error-codes#<code>`）；筛选保留当前 hash 不变、新点击条目不修改 hash、仅「复制链接」生成含 `#<code>` 的完整 URL | 官网 |
| 参考、指南与更新日志页面（S-101-04 / FR-25） | `docs.<lang>.json`、`versions.json` | 文档页承载 CLI/配置参考、FAQ/排障、安全与权限、迁移指南；更新日志页展示 `versions.releases`（`notes`/`notesEn` 安全 HTML、`date`、`releaseUrl`） | 官网 |
| 版本列表与发布说明（S-102-01 / FR-26） | `versions.json` | 倒序、`latest` 置顶/高亮；版本号/日期/说明摘要与展开/Release 与产物链接；不调 GitHub API | 官网 |
| 安装与升级命令（S-102-02 / FR-27） | `download-guide.json` | `installCommand` / `upgradeCommand` / `upgradeNote` / `mirrorExamples` / `requirements` / `afterInstall`；代码块复制 | 官网 |
| 校验与签名说明（S-102-03 / FR-28） | `download-guide.json` | `verification.steps` / `identity` / `issuer` / `skipEnv` / `skipNote` / `manualCommands`；代码块复制 | 官网 |

**面板内置帮助前端接入约定（供 D4 PageSpec）**：

- 路由：`frontend/src/router/index.ts` 在 `/`（MainLayout，`requiresAuth: true`）children 增加 `{ path: 'help', name: 'help', component: () => import('@/views/help/index.vue'), meta: { title: '帮助' } }`；**不设 `permission` / `roles`**（登录会话即可）；D4 已定子路由与查询参数（均位于 `/help` 之下）：`/help/docs/:slug(.*)`（文档阅读）、`/help/search?q=<keyword>`（帮助搜索）、`/help/error-codes?code=<CODE>&family=&module=&keyword=`（错误码查询与详情 Drawer；筛选变化保留 `code`，关闭 Drawer 只移除 `code`）。
- 菜单：后端 `ModuleMenuRegistry` 登记 `help`（见 §4.6）；前端 `MainLayout.vue` 的 `MENU_ICONS` 增 `help: HelpCircleOutline`（`@vicons/ionicons5`）；en-US 字典新增 `'帮助': 'Help'`（菜单与顶栏标题经 `t(it.title)` 翻译）；`router` 的 `meta.title: '帮助'` 同由 `t()` 取值。
- 语言：文档内容按 `currentLang`（`@/i18n`，zh-CN / en-US）选择 `docs.<lang>.json` / `nav.<lang>.json` / `search.<lang>.json`；界面文案走面板 i18n `t()`；切语言无需刷新，不重置当前 slug（若目标语言缺文档由构建校验拦截；运行时兜底见错误处理）。
- 会话/守卫：未登录由既有路由守卫导向 `/login`（AUTH_001/002 既有语义）；不新增权限键；帮助页无写操作、不写审计。

**搜索契约（面板与官网实现同一纯函数 `searchHelp(index, query)`；D-11）**：

- 输入：`index: HelpSearchIndex`（当前语言）、`query: string`（先 trim、压缩连续空白；空 → 返回 `[]`；超过 `HELP_SEARCH_MAX_QUERY_LENGTH=128` 截断；匹配时小写化，错误码匹配另做大写比较）。
- **分词与匹配边界（面板 / 官网同一口径；与 PRD FR-15 一致）**：
  - 词项切分：归一化后的查询按空白（一个或多个空格）切分为词项 `terms`；每个词项独立匹配；**同一记录须对每个词项至少命中一个匹配项（多词 AND）**才进入结果；空词项丢弃；仅单词查询时 AND 退化为单词匹配。
  - 中文词项（含 CJK 字符 `[\u3400-\u9FFF]`）：按**子串**匹配（大小写不敏感）；若词项按字符数 ≥2 且整体子串未命中，则切为相邻**二元组**（`term[i..i+2]`，去重；仅保留含至少一个 CJK 字符的二元组），字段包含任一该二元组即视为该字段命中（同一字段只计一次该字段对应分值，不按二元组个数累加）。
  - 英文 / 数字词项（不含 CJK 字符）：按**词边界**匹配——字段小写后需出现该词项，且词项前后相邻字符不得为 ASCII 字母或数字（等价正则 `(?<![a-z0-9])term(?![a-z0-9])`；空白、标点、`_`、`-`、路径分隔符等均视为边界）；不做英文子串匹配（如 `site` 不命中 `website`，`nginx` 命中 `nginx.conf`）。
  - 错误码匹配：每个词项 `toUpperCase()` 后与 `code` 比较（`code` 始终大写）——与 `code` 全等计「错误码精确」，为 `code` 前缀计「错误码前缀」；不要求该词项另命中文本字段。
  - 大小写与归一化：文本字段与词项统一 `toLowerCase()` 后比较；错误码及其前缀比较另用 `toUpperCase()`；仅做 trim、空白压缩与长度截断，不做全半角 / 简繁转换 / 同义词 / 拼写纠错 / 词干还原。
  - 上表「精确 / 包含」均针对单个词项：标题精确 = 字段小写与词项小写全等；包含 = 按上述词项的匹配规则命中该字段；每条记录取所有（词项 × 匹配项）中的**最高分**（不累加）；多词记录满足 AND 后按最高单项分计。文档 `excerpt` 取最早命中位置（按命中词项或二元组的首个匹配下标）上下文约 40 字纯文本；错误码 `excerpt` 优先取命中的 `meaning` / `trigger` / `message` 片段。
  - **同一测试向量（C-2）**：`scripts/help/__tests__/search-vectors.json` 维护 ≥10 组固定用例（中文子串、中文二元组、英文词边界、英文不匹配子串、错误码精确、错误码前缀、多词 AND、无结果、特殊字符、超长截断、大小写），面板 `frontend/src/utils/__tests__/helpSearch.test.ts` 与官网 `site/src/utils/__tests__/helpSearch.test.ts` 各自读取同一文件断言输出顺序 / 分数 / 截断完全一致。
- 匹配与分值（同一记录多项命中取最高分，不累加；未命中不计）：

| 匹配项 | 分值 |
|--------|------|
| 错误码精确匹配（查询大写后 === `code`） | 1000 |
| 错误码前缀匹配（`code` 以查询大写开头） | 800 |
| 文档标题精确匹配（小写后全等） | 600 |
| 文档标题包含（含前缀） | 400 |
| 错误码本地化固定文案包含（`message`） | 200 |
| 文档摘要包含（`summary`） | 150 |
| 文档标题（`headings`）包含 | 120 |
| 错误码相关接口包含（`interfaces`） | 100 |
| 错误码含义包含（`meaning`） | 80 |
| 错误码触发原因包含（`trigger`） | 60 |
| 错误码处理建议包含（`suggestion`） | 50 |
| 文档正文包含（`text`） | 20 |

- 排序：`score` 降序 → 类型（`error` 先于 `doc`）→ `title`/`code` 字典序升序；截断 `HELP_SEARCH_RESULT_LIMIT=50`；结果项：错误码 `title` = `code + ' ' + message`，`excerpt` 取命中的 `meaning`/`trigger`/`message` 片段；文档 `excerpt` 取首个命中位置上下文（约 40 字）纯文本。
- 约束：纯前端、零外呼、不落库、不记录搜索词；高亮时先对纯文本转义再包裹 `<mark>`（不得对生成 HTML 直接高亮）；空查询不发起检索；无结果展示引导（错误码大全 / 浏览分类，文案见各端 PageSpec）。

**错误码查询契约（面板/官网一致）**：

- 数据源 `errors.json`（`HelpErrorCodeCatalog`）；分组顺序=`family` 按 `HELP_ERROR_FAMILY_ORDER`、`module` 键稳定；条目按 `order` 升序。
- 筛选：`family?`、`module?`、`keyword?`；关键词按 §3.5 归一化与分词/匹配边界规则（中文子串 + 连续二元组、英文词边界、大小写不敏感、多词 AND）在 `code` / `message` / `meaning` / `trigger` / `suggestion` / `interfaces` 上判定——**文本字段双语同查**：`message` / `meaning` / `trigger` / `suggestion` 各自同时匹配中英两组字段（`messageZh` + `messageEn`、`meaningZh` + `meaningEn`、`triggerZh` + `triggerEn`、`suggestionZh` + `suggestionEn`，不区分当前界面语言，中文或英文关键词都能命中同一条目）；词项大写与 `code` 全等或为前缀即命中该字段（不要求另命中文本字段）；`family` / `module` 精确匹配；结果按目录 `order` 升序；无匹配 → 空态（不报错）；筛选值非法 → 忽略（不生效，不报错）。
- 条目详情展示：`code` / `family` / `module` / 当前语言 `message`（zh 取 `messageZh`、en 取 `messageEn`）/ 当前语言 `meaning`/`trigger`/`suggestion` / `relatedInterfaces`；面板同时展示 `messageZh` + `messageEn` 固定文案。直达与保留规则：面板 `/help/error-codes?code=<CODE>` 驱动详情 Drawer（`code` 大小写不敏感精确匹配；筛选 `family`/`module`/`keyword` 变化经 `router.replace` 同步并保留 `code` 不变，Drawer 继续显示该错误码；关闭 Drawer 只移除 `code`；点「清空筛选」只移除 `family`/`module`/`keyword`，不清 `code`）；官网 `/docs/error-codes#<code>` 直达并展开 / 滚动到条目（筛选变化 `router.replace` 保留当前 hash 不变；进入时读到无效 `#code` 在列表顶部显示可关闭提示条且不自动清除 hash，筛选与列表保留）；两端新点击条目（展开 / 收起）均不修改 hash，仅「复制链接」生成含 `#<code>` 的完整 URL（不强制跳转）；直达码不存在 → 空态提示。

**官网主题与双语前端契约**：

- 主题：`localStorage['dougong-site-theme']` ∈ `system|light|dark`（缺省/非法 → `system`）；解析：`system` 时取 `window.matchMedia('(prefers-color-scheme: dark)').matches`；写入 `document.documentElement.dataset.theme = 'light'|'dark'` 与 `document.documentElement.style.colorScheme = resolved`；`site/index.html` `<head>` 内联同步脚本在样式/主脚本前执行（try/catch，localStorage 不可用回落 `system`），首屏无闪烁；`system` 态监听 `matchMedia` 变化；切换写入 localStorage 并立即应用；不写服务端/账号偏好；提供恢复 `system` 入口（三态下拉菜单：跟随系统 / 浅色 / 深色）。
- 双语：URL 前缀决定语言（`/` 中文、`/en/` 英文，与 `help_doc_lang` 对应）；切换语言保持等价页面位置（文档 slug、错误码锚点、下载页）；更新 `<html lang>` 与 `document.title`；官网 UI 字典 `site/src/i18n/zh-CN.json` / `en-US.json`（扁平语义键，键集一致、值非空、占位符一致；构建校验）；文档内容取 `docs.<lang>.json`。
- 图标/logo/字体/响应式：见 §3.4 常量与 D1 附录E；`lucide-vue-next` 具名导入（真实导出名由 `vue-tsc` 校验）；真实斗拱 logo 同源拷贝（深色模式深色块转浅色，由 D4 样式口径实现，不改源造型）；字体栈同面板 `theme.ts`（自托管同源或系统回退）；断点 860px/520px、内容最大宽 1200px；键盘可达、焦点可见。

**错误处理/空态（前端；非 HTTP 错误码）**：

| 场景 | 面板内置帮助 | 官网静态站 |
|------|-------------|-----------|
| 未登录 / 会话过期访问 | 既有路由守卫导向 `/login`（AUTH_001/002 既有语义） | 不适用（公开页面无登录） |
| 生成数据加载失败（异常构建产物/网络仅静态资源加载失败） | 页面级错误态 + 重试（不白屏、不虚构内容） | 页面级错误态 + 重试（不白屏） |
| 文档 slug 不存在 | 友好错误提示 + 返回帮助首页入口 | 404 页面 + 返回文档首页入口 |
| 当前语言文档缺失（构建已拦截） | 提示并保留当前页/回退中文 | 同左（提示并保留当前页/回退中文） |
| 搜索索引加载失败 / 空查询 / 无结果 / 特殊字符 | 索引失败提示重试；空查询展示引导；无结果引导；特殊字符安全转义（不执行 HTML） | 同左 |
| 错误码无匹配 / 直达码不存在 / 筛选值非法 | 空态提示；无效筛选回退全部；不报错 | 同左（直达码不存在为空态） |
| 当前面板版本接口失败（可选） | `versionGet({silent:true})` 静默失败，不展示或显示「—」，不阻塞帮助页 | 不适用 |
| 复制命令/代码块失败 | 选中文本并提示手动复制 | 同左 |
| localStorage 不可用 / 值非法 / 无 matchMedia | 不适用（面板沿用既有主题） | 回落 `system`（无 matchMedia → light）；内联脚本失败按默认浅色渲染 |
| 官网语言前缀未知 / 路由不存在 | 不适用 | 404 页面（不自动重定向；未知语言前缀按中文 404） |
| 静态托管刷新 404 / 子路径部署 | 不适用 | 托管方重写或 `404.html` 回退；`SITE_BASE` 正确配置（默认 `/`） |
| 图标/logo/字体加载失败 | 沿用面板既有回退（图标兜底 AppsOutline） | 文本/占位/系统字体回退，不破版 |

### 3.6 构建/生成工具与数据契约

> 本模块的「后端接口」形态为**构建期 CLI + 确定性数据文件契约**（无运行时 HTTP 接口）。所有命令均从仓库根目录执行（Go 模块根为仓库根 `github.com/dougong/dougong`），零网络、只读本地文件（除明确输出文件外）。

#### 3.6.1 `backend/cmd/helpgen`（Go 错误码导出/校验工具）

| 项 | 契约 |
|----|------|
| 位置 | `backend/cmd/helpgen/main.go`（Go 1.26；仅标准库 + `github.com/dougong/dougong/backend/internal/errcode`；不引入重型依赖；不写 `errcode` 注册表） |
| 命令行 | `go run ./backend/cmd/helpgen export [flags]`；`go run ./backend/cmd/helpgen check [flags]`（从仓库根执行；等价于在 `backend/` 下 `go run ./cmd/helpgen …`） |
| flags（默认值） | `-out`（默认 `docs/help/generated/error-codes.json`；`check` 用 `-in` 默认同值）；`-meta`（默认 `docs/help/error-codes/meta.json`）；`-exempt`（默认 `docs/help/error-codes/exemptions.json`）；`-api-dir`（默认 `profiles/dougong-panel/workspace/02-detailed/api`）；`-backend-dir`（默认 `backend`） |
| 错误码定义扫描（export） | 递归遍历 `-backend-dir` 下非 `*_test.go` 的 `.go` 文件，`go/parser` 解析 AST：① `package errcode` 文件内未限定的 `New("CODE","zh","en")` 调用；② 其他包内 `errcode.New("CODE","zh","en")` 选择器调用（含 `internal/service/k8smgmt/errors.go` 等包外定义）；要求 3 个字符串字面量参数（缺英文/非字面量 → 失败诊断）；**排除 `TEST_` 前缀符号**；同一 `code` 多处定义：中英文案必须逐字一致，否则失败；同时校验 `errcode.All()`（`internal/errcode` 运行时注册表）中的 sentinel 均被覆盖且文案一致 |
| 固定文案来源 | `messageZh`/`messageEn` 只取自上述定义；`meta.json` 不提供/不允许覆盖固定文案（出现 `message*` 字段 → 失败） |
| 码族/模块映射 | `family` = `code` 首个 `_` 前前缀（无 `_` 的 `RATE_LIMITED` / `NOT_FOUND` / `INTERNAL` 归 `COMMON`）；`module` 按编译期映射：AUTH→`account-auth`、APP→`app-mgmt`、CB→`cron-backup`、CERT→`site-mgmt`、DBM→`database-mgmt`、DBT→`db-tools`、DK→`docker-mgmt`、ENV→`env-mgmt`、FILE→`file-manager`、FW→`firewall`、K8S→`k8s-mgmt`、MON→`monitoring`、PANEL→`panel-core`、QD→`app-mgmt`、SITE→`site-mgmt`、SVC→`service-mgmt`、TERM→`terminal`、MIG→`migration`、SEC→`server-security`；特殊：`RATE_LIMITED`→`panel-core`、`NOT_FOUND`→`common`、`INTERNAL`→`common` |
| 排序 | family 按 `HELP_ERROR_FAMILY_ORDER`；同族按 code 数字后缀升序（无数字后缀按 `HELP_ERROR_COMMON_ORDER` 顺序），再按 code 字典序；`order` 从 1 连续递增；`families` 为实际出现码族按固定顺序去重列表；`total = entries.length` |
| 合并释义 | 用 `meta.json` 按 `code` 合并 `meaningZh/meaningEn/triggerZh/triggerEn/suggestionZh/suggestionEn/relatedInterfaces`；meta 键集合必须与注册表符号集合完全相等（缺/多/旧名 → 失败）；`relatedInterfaces` 缺省视为 `[]` |
| api 文档核对 | 遍历 `-api-dir` 下 `api-*.md`，定位 3 级标题 `### 3.4 …` 至下一个 `###`/`##`/`#` 标题的区间，提取错误码符号（正则匹配编号码族 `[A-Z][A-Z0-9]*_\d{3}` 与 `RATE_LIMITED`、`NOT_FOUND`、`INTERNAL`）；区间内出现的符号必须存在于目录（否则失败并列出文件/符号）；目录中未在任何 api 文档 §3.4 出现的 code 必须列入 `exemptions.json`（每个 `{code, reason}`，reason 非空且 code 存在）否则失败；豁免中未知 code/无 reason/重复 → 失败 |
| `export` 输出 | `docs/help/generated/error-codes.json`（`HelpErrorCodeCatalog`：`{schemaVersion:1,total,families,entries[]}`；确定性 JSON，2 空格缩进、LF、无时间戳；原子写：先写临时文件再改名；失败不覆盖既有文件） |
| `check` 校验 | 重算目录并与 `-in` 已提交文件逐字段比较（缺失/多余/顺序/字段/文案任一差异 → 失败并输出 diff 摘要）；执行上述 meta/豁免/api 文档/重复定义/英文缺漏/旧名/固定文案一致性全部断言；不写任何文件；供 CI（`go test` 或直接运行）使用 |
| 退出码与输出 | `0` 成功（stdout 摘要：`helpgen: ok (N error codes, F families)` 类文本）；`1` 校验/生成失败（stderr 逐条诊断：`<文件>:<行>: <规则>: <说明>`，含全部违规不早停）；`2` 用法/参数错误（未知子命令、未知 flag） |
| 测试 | `backend/cmd/helpgen/helpgen_test.go`：对当前仓库执行 `check`（CI 门禁）；构造临时夹具覆盖缺码/多码/文案不一致/缺英文/旧名/缺释义/meta 多字段/豁免缺失等失败用例；断言排序与确定性 |

#### 3.6.2 `scripts/help/cli.mjs`（共享构建与校验脚本，Node ESM 零第三方依赖）

| 项 | 契约 |
|----|------|
| 位置 | `scripts/help/cli.mjs`（入口，可拆分同目录模块；仅 Node 22 标准库 `node:fs` / `node:path` / `node:url` 等；**零第三方依赖**）；工作目录无关（以脚本自身位置解析仓库根） |
| 命令 | `node scripts/help/cli.mjs build --target frontend`；`node scripts/help/cli.mjs build --target site`；`node scripts/help/cli.mjs verify`；`--target` 缺省/非法 → 退出 2 |
| 输入（只读） | `docs/help/zh/**/*.md`、`docs/help/en/**/*.md`（frontmatter + Markdown）；`docs/help/coverage.json`；`docs/help/generated/error-codes.json`；`CHANGELOG.md`；`docs/help/en/changelog/<tag>.md`；`docs/help/releases/download-guide.json`；`README.md`、`SECURITY.md`、`install.sh`（仅一致性校验/白名单核对，不修改）；`site/src/i18n/{zh-CN,en-US}.json`（仅 build/verify 校验键集与占位符，site 构建前须存在） |
| 输出（target） | `frontend` → `frontend/src/generated/help/`：`meta.json`、`nav.zh-CN.json`、`nav.en-US.json`、`docs.zh-CN.json`、`docs.en-US.json`、`errors.json`、`search.zh-CN.json`、`search.en-US.json`；`site` → `site/src/generated/help/`：同上 8 个 + `versions.json`、`download-guide.json`；`verify` → 不写文件仅校验；输出前清空目标目录内已知文件/覆盖写入（幂等），失败不产半成品（先写临时目录后整体替换或逐文件原子写） |
| 文档解析/校验 | frontmatter 简单 YAML 子集（`---` 起止；`key: value`；字符串/整数/内联数组 `[a,b]`/块列表 `- item`；未知键/嵌套/多行 → 失败）；字段见 §3.6.3；Markdown 结构转换见 §4.1；zh/en 成对同 slug、同 category、同 order；分类/排序唯一性；覆盖清单校验（模块集合 = `HELP_PUBLISHED_MODULES` 18 个；每模块 `pages[]` 非空且唯一、`docs[]` 非空且均指向真实 `module_manual` 文档；每页面/页签 key 非空）；相对链接与 `relatedErrorCodes` 引用存在性；错误码目录结构/字段/排序与 `meta` 完整性（Node 层，不重复校验注册表）；版本清单/英文摘要（site 或 verify 均校验）；`download-guide.json` 字段与源文档一致性；合规扫描（示例域名/IP 白名单、真实信息/凭据/私钥/路径模式、外部资源引用、危险 HTML 语法、未发布功能/内部术语词表、外链白名单）；全部失败项汇总输出并退出 1 |
| Markdown → 安全 HTML | 仅受控子集：ATX 标题 h2~h4（自动生成 `id="h-<n>"` 与 `headings[]` 条目）、段落、无序/有序列表、围栏代码块（```lang）、行内代码、加粗/斜体、链接 `[text](target)`、表格、引用块 `>`；其余（原始 HTML、图片 `![...]`、HTML 实体注入、危险协议）→ 转义显示并记录合规失败（FR-07）；代码/行内文本一律 HTML 转义；链接：相对链接按当前 slug 解析为目标 slug 并校验存在 + 改写为当前语言路由前缀；外链仅 `HELP_EXTERNAL_LINK_ALLOWLIST`（按 §3.4 仓库前缀 / 主机精确匹配）并输出 `rel="noopener noreferrer"`；输出 `HelpDoc.html` 安全 HTML |
| 搜索索引生成 | 按语言生成 `search.<lang>.json`：文档 `text` = 去掉 Markdown 标记的纯文本（含标题文本）、`headings` 为标题文本数组；错误码取当前语言 `messageZh` / `messageEn`、`meaningZh` / `meaningEn` 等；文档/错误码顺序确定（分类顺序 + order；错误码目录顺序） |
| 版本清单生成 | 仅 `--target site` 或 `verify`；解析 `CHANGELOG.md` 正式小节（标题正则 `^## (v\d+\.\d+\.\d+) - (\d{4}-\d{2}-\d{2})$`；日期合法、tag 唯一、版本号语义化；未发布草稿与不符标题跳过）；`docs/help/en/changelog/<tag>.md` 必须一一存在（缺失失败）；`notes`/`notesEn` 转安全 HTML、`summary`/`summaryEn` 纯文本 ≤200 字（超出截断）；`assets[]` **固定 6 项**（与 `.github/workflows/release.yml` 第 59–61、91–96 行一致）：`dougong-linux-amd64.tar.gz`、`dougong-linux-amd64.tar.gz.sigstore.json`、`dougong-linux-arm64.tar.gz`、`dougong-linux-arm64.tar.gz.sigstore.json`、`sha256sums.txt`、`sha256sums.txt.sigstore.json`，每项 `url` = `https://github.com/xyztony999/dougong/releases/download/<tag>/<name>`；`releaseUrl` = `https://github.com/xyztony999/dougong/releases/tag/<tag>`；`latest` 首项 `true`、其余 `false`；倒序输出（最新在前）；空清单失败（若 CHANGELOG 无正式小节）；不调用 GitHub API、不编造版本或哈希 |
| 下载说明校验 | `download-guide.json` 源字段见 §4.5；校验：必填 / 双语非空、`mirrorExamples` ≤10；`installCommand` 逐字出现在 `README.md` 中；**`upgradeCommand === installCommand`（严格字符串相等，不允许差异、省略或说明替代）**；`verification.identity` 含发布工作流身份前缀且出现在 `SECURITY.md`；`verification.issuer` = `https://token.actions.githubusercontent.com` 且出现在 `SECURITY.md`；`verification.skipEnv` = `DOUGONG_SKIP_SIGSTORE=1` 且出现在 `SECURITY.md` 或 `install.sh`；外链白名单（按 §3.4 仓库前缀 / 主机匹配）；**强制禁止说明文本中出现 64 位 hex 字面量**——对 `download-guide.json` 全部字符串字段与 `README.md` / `SECURITY.md` / `install.sh` 全文扫描正则 `\b[0-9a-fA-F]{64}\b`，**命中即校验失败、无任何豁免例外**；校验说明统一链接官方 `sha256sums.txt` / GitHub Releases，不内嵌具体哈希；`manualCommands` 非空。**失败语义**：任一校验项失败 → 统一失败规则（退出码 `1`、stderr 输出 `文件:行/字段: 规则: 说明`，一次列出全部违规项，不产出 / 不覆盖输出文件） |
| 确定性/退出码 | 输出文件内容对同一输入完全一致（稳定排序、无时间戳/随机值）；`0` 成功；`1` 任一校验/生成失败（stderr 逐条输出 `文件:行/字段: 规则: 说明`）；`2` 用法错误；不联网、不修改输入文件 |
| 测试 | **运行方式**：使用 Node 内置测试运行器 `node --test`（零第三方依赖）；测试目录 `scripts/help/__tests__/`；运行命令 `node --test scripts/help/__tests__/`（不引入 vitest / jest 等第三方测试框架）；**纳入 `make help-check` 与 CI**：`make help-check` 在 `go run ./backend/cmd/helpgen check` 与 `node scripts/help/cli.mjs verify` 之后执行 `node --test scripts/help/__tests__/`；CI frontend job 追加 `node --test scripts/help/__tests__/` 步骤（失败即非 0 退出并阻断）。**必测清单**：① frontmatter 解析（合法 / 缺字段 / 未知字段 / 类型错误 / 嵌套 / 非法日期 / 内联数组与块列表）；② Markdown 安全渲染（标题 id 与 headings、链接改写、代码块 / 行内转义、表格、引用块；XSS 用例：`<script>`、`<iframe>`、事件属性、`javascript:` / `data:` 链接、原始 HTML、图片语法、HTML 实体注入均被转义或拒绝并记录合规失败）；③ 双语完整性（zh/en 不成对、slug / category / order 不一致失败）；④ 覆盖清单（模块集合 ≠ `HELP_PUBLISHED_MODULES`、空 pages / docs、未知 slug 失败）；⑤ 链接与错误码引用（相对链接不存在、`relatedErrorCodes` 不存在失败）；⑥ 合规与示例规范（非 `example.com` / `203.0.113.10` 的示例域名 / IP、真实信息 / 凭据 / 私钥 / 路径模式、外部资源引用、外链白名单外链接、未发布功能 / 内部术语词表、危险 HTML 语法失败）；⑦ 搜索索引生成（`search.<lang>.json` 的 `text` / `headings` / 错误码当前语言字段 / 顺序确定性）；⑧ 版本清单生成（`CHANGELOG` 解析、英文摘要缺失失败、`notes` / `summary` 截断、固定 6 项 `assets[]` 与 `url`、`releaseUrl`、`latest` / 倒序、空清单失败）；⑨ 下载说明校验（`upgradeCommand === installCommand` 严格相等、64 位 hex 字面量命中即失败、identity / issuer / skipEnv 与源文档一致、外链白名单、`manualCommands` 非空）；⑩ 确定性（同输入重复生成字节一致、无时间戳；失败不覆盖既有输出、不产半成品）。`scripts/help/cli.mjs` 自身校验项的失败用例与上述必测清单对应；`backend/cmd/helpgen` 测试另见 §3.6.1 |

> **2027-01-02 增量（v1.1）**：① **外链/主机白名单扩展**——`scripts/help/lib/constants.mjs` 新增官方站点主机常量 `HELP_SITE_OFFICIAL_HOSTS = ['dougong.tonyxyz.com', 'dougong.pages.dev']` 与 `HELP_SITE_DEFAULT_DOMAIN` / `HELP_SITE_CUSTOM_DOMAIN`；`isAllowedExternalUrl` 增加「仅 `https` + 主机精确匹配官方站点主机」放行（任意路径）；`isAllowedHostForText` 同步允许这两主机（用于 docs/help 示例域名合规扫描）；其他域名/子域（如 `evil.tonyxyz.com`）、伪装后缀或 `http` 仍失败。测试补充：官方站点 https URL 与主机文本放行；`http://dougong.tonyxyz.com`、`https://evil.tonyxyz.com`、`https://dougong.tonyxyz.com.evil.com`、`https://dougong.pages.dev.evil.com`、`https://dougong.pages.dev@evil.com` 等拒绝用例。② **构建输入清单（供 §3.7.2 部署 `paths` 核对）**：`docs/help/**`、`scripts/help/**`、`site/**`、`README.md`、`CHANGELOG.md`、`SECURITY.md`、`install.sh`、`.github/workflows/release.yml`（`scripts/help/lib/validate.mjs` 生成 `versions.json` 时读取 `release.yml` 核对发布产物名）；`scripts/help` 仍只读本地文件、零网络、零第三方依赖，不读取 `.github/workflows/deploy-site.yml`、`site/README.md` 或任何 Cloudflare 配置（内容构建与部署契约互不耦合）。③ 其余命令 / 退出码 / 输出清单 / 校验规则与测试清单不变。④ docs/help 同步新增的官网 URL 必须通过上述白名单校验（`make help-check` / `cli verify`）。

#### 3.6.3 源文件与生成数据结构（字段级）

**frontmatter（`docs/help/{zh,en}/**/*.md`）**：

| 字段 | 必填 | 类型 | 说明 / 校验 |
|------|------|------|-------------|
| `slug` | 是 | string | 与文件相对路径一致（去 `.md`，如 `modules/account-auth`）；zh/en 成对文件同 slug；全库同语言唯一 |
| `title` | 是 | string | 当前语言标题（非空） |
| `summary` | 是 | string | 摘要（非空，≤120 字） |
| `category` | 是 | enum | ∈ `help_doc_category`（9 值）；zh/en 必须一致 |
| `order` | 是 | integer | 分类内排序（≥0）；同分类内唯一；zh/en 必须一致 |
| `updated` | 是 | date | `YYYY-MM-DD`（合法日期） |
| `modules` | 否 | string[] | 关联模块 key（∈ `HELP_PUBLISHED_MODULES`，去重） |
| `relatedErrorCodes` | 否 | string[] | 错误码（须在 `errors.json`）或码族（如 `MIG_`，须为注册表存在的码族） |
| `source` | 否 | string | 取材来源（维护者说明，不面向用户；可空 → 生成 `source: null`） |

> 未列出的 frontmatter 字段 → 校验失败（防止拼写错误静默丢失）；缺英文/缺中文 → 失败；`slug`/`category`/`order` 不一致 → 失败。

**`docs/help/coverage.json`**：

```json
{
  "schemaVersion": 1,
  "modules": [
    { "key": "account-auth", "pages": ["login", "init-wizard", "users", "sessions", "audit-logs", "profile", "roles"], "docs": ["modules/account-auth"] }
  ]
}
```

> 校验：`modules[].key` 集合 === `HELP_PUBLISHED_MODULES`（18 个，含 `help` 与 `server-security`）；每模块 `pages[]` 至少 1 项、元素非空且模块内唯一（页面/页签 key 命名与 D4 PageSpec / 内容阶段对齐）；`docs[]` 至少 1 项且每个 slug 存在、`category === 'module_manual'`；禁止重复 key/重复 doc。

**`docs/help/error-codes/meta.json`**（键 = 错误码；值仅允许四组字段）：

```json
{
  "AUTH_001": {
    "meaning": { "zh": "尚未登录或会话不可用", "en": "Not signed in or session unavailable" },
    "trigger": { "zh": "未携带有效会话访问受保护页面或接口", "en": "Accessing a protected page or API without a valid session" },
    "suggestion": { "zh": "请先登录后再访问", "en": "Sign in and try again" },
    "relatedInterfaces": ["GET /panel/menu/list", "GET /panel/system/version"]
  }
}
```

> 校验：键集合 === 注册表业务错误码集合（排除 `TEST_*`，含 `MIG_001~026`、`K8S_001~005` 与 `RATE_LIMITED`/`NOT_FOUND`/`INTERNAL`）；`meaning/trigger/suggestion` 各含非空 `zh`+`en`；`relatedInterfaces` 为字符串数组（可空）；禁止额外键（尤其 `messageZh`/`messageEn`/`family`/`module`）；示例内容仅为字段形状示意。

**`docs/help/error-codes/exemptions.json`**：

```json
{ "codes": [] }
```

> 允许的豁免项：`{"code":"<CODE>","reason":"<非空原因>"}`；仅用于「注册表存在但任何 `api-*.md §3.4` 未列出」的码；code 必须存在于注册表且不重复；缺失文件视为空列表。

**`docs/help/generated/error-codes.json`**（= 生成 `errors.json` 结构）：`{schemaVersion:1,total,families,entries}`，`entries[]` 字段：`code`、`family`、`module`、`messageZh`、`messageEn`、`meaningZh`、`meaningEn`、`triggerZh`、`triggerEn`、`suggestionZh`、`suggestionEn`、`relatedInterfaces`、`order`；`families` 按 `HELP_ERROR_FAMILY_ORDER`；`order` 1..N 连续；示例（仅示意）：

```json
{
  "schemaVersion": 1,
  "total": 2,
  "families": ["AUTH", "MIG"],
  "entries": [
    { "code": "AUTH_001", "family": "AUTH", "module": "account-auth", "messageZh": "未登录", "messageEn": "Not signed in", "meaningZh": "…", "meaningEn": "…", "triggerZh": "…", "triggerEn": "…", "suggestionZh": "…", "suggestionEn": "…", "relatedInterfaces": [], "order": 1 },
    { "code": "MIG_007", "family": "MIG", "module": "migration", "messageZh": "…", "messageEn": "…", "meaningZh": "…", "meaningEn": "…", "triggerZh": "…", "triggerEn": "…", "suggestionZh": "…", "suggestionEn": "…", "relatedInterfaces": ["POST /migration/task/apply"], "order": 2 }
  ]
}
```

> 示例中 `…` 仅表示文本字段省略；真实文件必须逐字段完整（无省略号占位）；`total` 与 `entries.length` 相等（实际值以生成器实跑为准，不写死）。

**`docs/help/releases/download-guide.json`**：结构 = `HelpDownloadGuide`（§3.5 TS 类型）；字段：`schemaVersion:1`；`installCommand` / `upgradeCommand`（字符串；`upgradeCommand` 与 `installCommand` 相同）；`upgradeNote`（`{zh,en}`）；`mirrorExamples[]`（`{label:{zh,en}, command, note:{zh,en}|null}`，≤10 项）；`requirements:{zh[],en[]}`；`afterInstall:{zh[],en[]}`；`verification:{summary:{zh,en}, identity, issuer, steps[{title:{zh,en},detail:{zh,en}}], skipEnv, skipNote:{zh,en}, manualCommands[{title:{zh,en},command}]}`；证据/示例占位由内容阶段填写；校验规则见 §3.6.2 下载说明校验与 §4.5。

**生成数据文件清单（输出契约）**：

| 文件 | 目标 | 结构 / 字段 | 说明 |
|------|------|------------|------|
| `meta.json` | frontend + site | `HelpMeta`：`{schemaVersion,languages,docCount,errorCount,categories:[{category,order}]}` | 文档数/错误码数/分类顺序（无时间戳） |
| `nav.<lang>.json` | frontend + site | `HelpNav`：`{schemaVersion,lang,categories:[{category,title,order,docs:[{slug,title,summary,order,updated}]}]}` | 分类标题由构建常量生成（中/英）；文档按 `order` 升序 |
| `docs.<lang>.json` | frontend + site | `HelpDocs`：`{schemaVersion,lang,docs:{[slug]:HelpDoc}}` | `HelpDoc`：slug/lang/title/summary/category/order/updated/modules/relatedErrorCodes/source/html/headings/prev/next；`prev`/`next` 为同分类前后 slug（无则 `null`）；`html` 为安全 HTML；`source` 可空 |
| `errors.json` | frontend + site | `HelpErrorCodeCatalog`（同 `error-codes.json`） | 全量错误码目录（双语固定文案 + 双语释义 + 相关接口） |
| `search.<lang>.json` | frontend + site | `HelpSearchIndex`：`{schemaVersion,lang,docs:[HelpSearchDocRecord],errors:[HelpSearchErrorRecord]}` | 当前语言检索索引；错误码字段取当前语言文本；顺序=导航顺序/目录顺序 |
| `versions.json` | site | `HelpVersionManifest`：`{schemaVersion,latest,releases:[HelpReleaseEntry]}` | 仅官网；倒序、最新置顶；`latest=null` 仅当无正式版本（构建失败已拦截）；字段见 §4.4 |
| `download-guide.json` | site | `HelpDownloadGuide` | 仅官网；源文件校验通过后原样结构输出（确定性） |

#### 3.6.4 构建、包脚本、Makefile 与 CI 契约（D-13）

| 位置 | 契约（实现期须逐条对齐） |
|------|------------------------|
| `frontend/package.json` | scripts：`"help:build": "node ../scripts/help/cli.mjs build --target frontend"`；`"dev": "node ../scripts/help/cli.mjs build --target frontend && vite"`；`"build": "node ../scripts/help/cli.mjs build --target frontend && vue-tsc --noEmit && vite build"`；`"typecheck": "node ../scripts/help/cli.mjs build --target frontend && vue-tsc --noEmit"`；`"test": "vitest run"`（vitest 可单测 help 纯函数；构建校验由 build 前置执行） |
| `site/package.json`（新建） | 独立 pnpm 工程（`packageManager` 与 frontend 同版本）；scripts：`"dev": "node ../scripts/help/cli.mjs build --target site && vite"`；`"build": "node ../scripts/help/cli.mjs build --target site && vue-tsc --noEmit && vite build"`；`"typecheck": "node ../scripts/help/cli.mjs build --target site && vue-tsc --noEmit"`；`"test": "vitest run"`；依赖仅 Vue3 / vue-router / vite / typescript / vue-tsc / `lucide-vue-next`（轻量图标；不引入 React/MUI/重型 UI 库/外部字体）。**v1.1：上述 scripts 保持不变；本地预览命令 `pnpm exec vite preview` 写入 `site/README.md`，不新增 package.json 脚本** |
| `site/vite.config.ts` | `base` 取构建环境变量 `SITE_BASE`（未设置时 `/`）；`build.outDir: 'dist'`；构建后生成 `site/dist/404.html`（`index.html` 副本，供静态托管回退）；资源全部本地打包（无外部 URL 资源） |
| 根 `Makefile`（新增目标，不改既有） | `help-data:` `go run ./backend/cmd/helpgen export`；`help-check:` `go run ./backend/cmd/helpgen check` 后 `node scripts/help/cli.mjs verify` 后 `node --test scripts/help/__tests__/`；`web-site:` `cd site && pnpm install --frozen-lockfile && pnpm run build`；既有 `web` / `build-linux` / `test` / `check` 目标不变（`make web` 时 `frontend` 的 `pnpm run build` 自动执行 help 数据构建与校验；`make build-linux` 仍单二进制内嵌） |
| CI（`.github/workflows/ci.yml`） | backend job：既有 `go test -race -count=1 ./...` 覆盖 `backend/cmd/helpgen` 测试（错误码目录一致性 / 完整性断言，失败即 CI 失败）；frontend job：既有 `pnpm run build`（内含 help 构建 / 校验）、`vitest run` 后追加 `node --test scripts/help/__tests__/`（测试目录 `scripts/help/__tests__/`；失败即阻断）；新增 `site` job：working-directory `site`，`pnpm install --frozen-lockfile`、`pnpm run build`、`pnpm exec vitest run`（必跑；读取同一 `scripts/help/__tests__/search-vectors.json` 测试向量，C-2）；不新增外部服务 / 不联网依赖（pnpm install 除外，属依赖安装） |
| `.gitignore` | 增补：`site/node_modules/`、`site/dist/`、`frontend/src/generated/help/`、`site/src/generated/help/`；**2027-01-02 增量：增补 `.wrangler/`（本地 wrangler 状态不入库，D-19）**；`docs/help/generated/error-codes.json` 入库（校验产物）；`docs/help/` 源文件与 `docs/help/error-codes/meta.json`、`coverage.json`、`releases/download-guide.json`、`en/changelog/*.md` 入库 |
| 部署流水线与托管（2027-01-02 增量，v1.1） | 新增 `.github/workflows/deploy-site.yml`（`deploy-site`；§3.7.2）；`site/README.md` 部署文档；`site/public/_headers` 安全响应头与缓存策略（§3.7.4）；`README.md` 官网入口、`docs/help` 中英成对同步与 `scripts/help` 官方站点主机白名单（§3.4 / §3.7.5）；既有 `ci.yml` 不改（`site` job 保持 build + vitest）；`site/package.json`、`site/vite.config.ts` 既有构建配置不变（`_headers` 由 `site/public/` 原样复制） |
| 不影响既有 | 不改变 `make web` 产物形态（前端 dist → `backend/web/dist` → `go:embed`）；不改变 release 二进制/签名流程；官网构建与发布互不影响（`site/dist` 不入库）；**2027-01-02 增量：官网经 `deploy-site` 自动部署到 Cloudflare Pages 项目 `dougong`（生产分支 `main`），首次上线由主会话门控后本机 wrangler 执行（§3.7）；部署流水线不改面板构建/运行，预计不改 Go 代码** |

### 3.7 官网发布上线与部署契约（2027-01-02 增量，v1.1）

> **2027-01-02 用户批注修正**：自动部署由原 `.github/workflows/deploy-site.yml` GitHub Actions + Secrets 方案改为 **Cloudflare Pages Git 集成**（Cloudflare 侧自动构建部署，无 GitHub Actions 工作流、无仓库 Secrets），见 D-18/D-19 与 §3.7.2/§3.7.3 修订；本节其余位置涉及 `deploy-site` 工作流、`CLOUDFLARE_API_TOKEN`/`CLOUDFLARE_ACCOUNT_ID`、`paths` 过滤的旧描述均为历史记录，以修订后 §3.7.2/§3.7.3 为准。同时 2027-01-02 官网视觉改版为「青墨」设计系统（见 §3.7.4 基线保持行、`site/src/styles/tokens.css` 与 `site/README.md`）。

> 本节为官网发布上线（S-109~S-111，FR-29~36）的构建/部署/上线契约。覆盖映射：FR-29（S-109-01 Cloudflare Pages 项目与站点托管）/ FR-30（S-109-02 自定义域名与 HTTPS 接入）/ FR-31（S-109-03 首次上线与线上核验）/ FR-32（S-110-01 部署触发与变更范围）/ FR-33（S-110-02 站点构建与自动发布）/ FR-34（S-110-03 部署凭证与安全保护）/ FR-35（S-111-01 部署文档与官网入口）/ FR-36（S-111-02 上线站点必要调整）。**本模块新增 HTTP 接口仍为 0 个**；本节全部为非 HTTP 契约（外部平台托管、CI 工作流、站点静态文件与文档同步），不改变 §3.5/§3.6 数据契约与 §4 对象字段。

#### 3.7.1 托管目标与域名契约（D-17 / FR-29~30）

| 项 | 契约 |
|----|------|
| 托管平台 / 项目 | Cloudflare Pages 项目名 `dougong`（生产分支 `main`）；纯静态托管 `site/dist`（无 Functions / Workers / 后端服务） |
| 默认域名 | `https://dougong.pages.dev/`（项目默认域名） |
| 自定义域名 | `https://dougong.tonyxyz.com/`（CNAME → `dougong.pages.dev`；Cloudflare 代理与自动 HTTPS 证书；优先经 wrangler / 等效 API 自动绑定，DNS 需手工 CNAME 时记录需要用户执行的步骤与验证状态） |
| 首次上线（2027-01-02 已完成） | 项目 `dougong` 已创建、首次部署 `site/dist`、绑定自定义域名 `dougong.tonyxyz.com`（CNAME → `dougong.pages.dev`、HTTPS 自动）并完成 Cloudflare Pages Git 集成连接；线上核验见 §3.7.6（V-01~V-12 全过）；后续由 Git 集成自动构建部署、无需 Secrets |
| 不改动范围 | 不迁移 `tonyxyz.com` / `tonyxyz.cn` 或其他域名 DNS；不改其他 Cloudflare Pages 项目（`ai-project-engine`、`tinypost`、`tonyxyz`、`stack-icons`）；不删除/覆盖其他项目配置 |
| 敏感信息 | Cloudflare 账号 ID / API Token / OAuth 凭证 / wrangler 配置 / 本机 `.wrangler/` 状态绝不写入仓库、设计文档、报告与 Git；执行记录只写公开域名与结果 |

#### 3.7.2 自动部署契约（Cloudflare Pages Git 集成；2027-01-02 用户批注修正）

> 2027-01-02 用户批注：自动部署改用 Cloudflare Pages 自带的 Git 集成（Cloudflare 侧构建/部署），**不再使用 `.github/workflows/deploy-site.yml`，不需要配置任何 GitHub Secrets**。以下为现行契约；旧 3.7.2 的 GitHub Actions 工作流 / paths 过滤 / Secrets 内容已作废。

| 项 | 契约 |
|----|------|
| 集成方式 | Cloudflare Pages 项目 `dougong` 的 Git 集成（Cloudflare 侧自动构建/部署）；仓库中不保留 `.github/workflows/deploy-site.yml`，不配置 GitHub Secrets |
| 仓库与分支 | GitHub `xyztony999/dougong`；生产分支 `main`；预览部署关闭（`preview_deployment_setting: none`、`pr_comments_enabled: false`）；仅 `main` 推送触发生产部署 |
| 触发 | 每次 push 到 `main` 由 Cloudflare Pages 自动拉取仓库、构建并部署（不做 paths 过滤；`site/**`、`scripts/help/**`、`docs/help/**`、`README.md`、`CHANGELOG.md`、`SECURITY.md`、`install.sh`、`.github/workflows/release.yml` 等均为站点构建输入） |
| 构建配置 | Root directory：`site`（Cloudflare Pages v2 root directory 策略在 `site/` 识别 `package.json` 并准备 pnpm；仓库根无 `package.json`，不可填仓库根；完整仓库已克隆，`site/` 可访问 `../scripts/help` 与 `../docs/help`）；Build command：`pnpm install --frozen-lockfile && pnpm run build`（内部 `node ../scripts/help/cli.mjs build --target site` + `vue-tsc --noEmit` + `vite build`，产出 `site/dist` 含 `404.html`、`_headers`、`_redirects`）；Build output directory：`dist`（相对 `site`）；Build caching：开启；环境变量：`NODE_VERSION=22`、`PNPM_VERSION=12.30.1`（明文构建变量，非凭据） |
| 首次连接 | 在 Cloudflare Pages 项目设置中安装并授权 Cloudflare GitHub App 访问 `xyztony999/dougong`，配置上述构建项并启用生产部署；2027-01-02 由主会话完成并线上核验 |
| 质量门禁 | 仓库 `.github/workflows/ci.yml` 的 `site` job 保持 `pnpm run build` + `pnpm exec vitest run`（不依赖部署平台）；Cloudflare 构建失败时查看 Pages 部署日志并修复后重新推送 |
| 失败语义 | 构建失败 → 不上传新版本，线上保留既有部署；部署平台/配置问题在 Cloudflare 部署日志中可见并修复后重推；不自动修改仓库内容 |
| 手动兜底 | 项目转为 Git 集成后不再回退 Direct Upload；本机 wrangler 仅用于平台初始化/排错（在仓库外临时目录执行，避免在仓库内生成 `.wrangler/`） |

#### 3.7.3 部署凭证、缺失保护与安全契约（D-19 / FR-34；2027-01-02 批注修正）

| 项 | 契约 |
|----|------|
| 零 Secrets 方案 | 自动部署走 Cloudflare Pages Git 集成，仓库与 GitHub 不保存任何 Cloudflare 账号 ID、API Token、OAuth 凭证或 Secrets；不需要 `CLOUDFLARE_API_TOKEN` / `CLOUDFLARE_ACCOUNT_ID` |
| 平台授权 | 仅由 Cloudflare 侧通过 GitHub App 授权访问仓库 `xyztony999/dougong`（Cloudflare 账号设置，不入库、不写入报告）；Cloudflare 项目构建配置中的环境变量仅 `NODE_VERSION=22` 与 `PNPM_VERSION=12.30.1`（明文构建变量，非凭据） |
| 敏感信息零入库（ER-05） | Cloudflare 账号 ID、API Token、OAuth 凭证、wrangler 配置与本机 `.wrangler/` 状态绝不写入仓库、设计文档、报告与 Git；报告只写公开域名（`dougong.tonyxyz.com` / `dougong.pages.dev`）与验证结果；误入时按阻断项清理并按需轮换凭据 |
| 本地 wrangler 状态 | `.gitignore` 保留 `.wrangler/`；本机 wrangler 登录态/配置只留操作者本机，且应在仓库外临时目录执行，避免生成在仓库内；不入库、不入文档/报告 |
| 零外呼核对 | 自定义域名经 Cloudflare 代理时区域 RUM/Web Analytics 自动注入须以主机级 `disable_rum` Configuration Rule 排除 `dougong.tonyxyz.com`（见 §3.7.4）；上线核验 V-11 已实测零外链 |

#### 3.7.4 上线站点必要调整契约（D-20 / FR-36）

| 项 | 契约 |
|----|------|
| 404/SPA 回退 | `site/vite.config.ts` 的 `copy404Plugin` 在构建后把 `index.html` 复制为 `site/dist/404.html`（必须存在且与 `index.html` 内容一致）；Cloudflare Pages 对未知路径返回 404 状态并渲染站点 NotFound（上线实测确认，见 §3.7.6）；新增 `site/public/_redirects`（Vite 原样复制到 `site/dist/_redirects`，仅 Cloudflare Pages 生效；UTF-8、LF）：对已知 SPA 深链 `/docs`、`/docs/`、`/docs/*`、`/download`、`/download/`、`/en`、`/en/`、`/en/docs`、`/en/docs/`、`/en/docs/*`、`/en/download`、`/en/download/` 内部改写为 `/ 200`（HTTP 200 返回 SPA 壳，由前端路由渲染对应页面；V-02~V-05 实测）；未知路径不匹配这些规则，Cloudflare Pages 返回 HTTP 404 状态并渲染 `404.html`（站点 NotFound；V-07 实测）；不改前端路由 |
| 安全响应头与缓存文件 | 新增 `site/public/_headers`（Vite 原样复制为 `site/dist/_headers`；Cloudflare Pages 读取；本地 `vite dev` / `vite preview` 不生效）；文件内容（UTF-8、LF、无外链）： |

```
/*
  X-Content-Type-Options: nosniff
  X-Frame-Options: DENY
  Referrer-Policy: strict-origin-when-cross-origin
  Permissions-Policy: camera=(), microphone=(), geolocation=()

/assets/*
  Cache-Control: public, max-age=31536000, immutable

/
  Cache-Control: public, max-age=0, must-revalidate

/index.html
  Cache-Control: public, max-age=0, must-revalidate

/404.html
  Cache-Control: public, max-age=0, must-revalidate
```

| 项 | 契约 |
|----|------|
| 头/缓存规则表 | `/*`：`X-Content-Type-Options: nosniff`、`X-Frame-Options: DENY`、`Referrer-Policy: strict-origin-when-cross-origin`、`Permissions-Policy: camera=(), microphone=(), geolocation=()`；`/assets/*`：`Cache-Control: public, max-age=31536000, immutable`；`/`、`/index.html`、`/404.html`：`Cache-Control: public, max-age=0, must-revalidate`；不设置 CSP 与其他头（上线必要调整范围外；如后续加 CSP 须另评估并保证内联主题脚本/本地资源可用） |
| canonical / OG 元信息 | **本轮不新增**（设计定稿）：SPA 单一 `site/index.html` 无法为多路由提供正确 canonical，且不属上线必需调整；现有 `<title>`、`<meta name="description">`、`<meta name="color-scheme">`、favicon、`<html lang>` 与 `<head>` 首屏内联主题脚本保持不变；不引入外链资源 |
| 基线保持 | 三主题（`help_site_theme`）、中英双语（`help_doc_lang`）、真实斗拱 logo、Material 3 样式、站点路由（§3.5 / help-frontend-contract §4.2）与既有 `site` vitest 4 文件 32 用例不变；不新增页面/不改内容视觉；`SITE_BASE` 正式上线使用默认 `/`（不设子路径）；2027-01-02 视觉改版（用户要求）：官网改为「青墨」设计系统——冷灰青纸面 + 墨青主色 + 朱砂印章强调（源自真实 logo `#D9482B` / `#2E3742`），标题系统衬线、正文无衬线，首页新增内联 SVG 斗拱图纸 `DougongPlate.vue`，结构采用细分隔线目录/图录布局替代圆角色卡堆叠；仍零外部字体/外链/遥测，三主题与中英双语保持 |
| 自定义域名零外呼（Cloudflare RUM 排除） | 自定义域名所在 Cloudflare 区域若启用 Web Analytics / RUM 自动注入（规则 host `*`），Cloudflare 会在 HTML 响应末尾注入外部 beacon（`static.cloudflareinsights.com`），违反站点零外呼承诺；须为该区域配置仅匹配 `http.host eq "dougong.tonyxyz.com"` 的 Configuration Rule（`http_config_settings` phase，`action: set_config`、`action_parameters: {disable_rum: true}`）关闭本主机 RUM（其他主机不受影响）；2027-01-02 上线核验已配置并实测零外链（V-11） |
| 站点构建产物核对 | `site/dist/` 含 `index.html`、`404.html`、`_headers`、`_redirects`、`favicon.svg`、`logo.svg`、`assets/*`；无外部 URL 资源；`_headers` 不引用外链；`_redirects` 仅指向本地 `/ 200`；`site/dist` 不入库 |

#### 3.7.5 部署文档、官网入口与文档同步契约（D-21 / FR-35）

| 项 | 契约 |
|----|------|
| `site/README.md`（新增） | 必需章节：站点结构；视觉系统「青墨」；本地开发/构建/预览命令（`cd site && pnpm install --frozen-lockfile`、`pnpm run dev`、`pnpm run build`、`pnpm run typecheck`、`pnpm test`、预览 `pnpm exec vite preview`）；Cloudflare Pages 项目 `dougong`（分支 `main`）与域名 `dougong.tonyxyz.com` / `dougong.pages.dev`；Cloudflare Pages Git 集成自动部署与构建配置（root dir / build command / output dir / `NODE_VERSION=22` / `PNPM_VERSION=12.30.1`，无 GitHub Actions/Secrets）；SPA 深链 `_redirects` 与 `_headers`；RUM 排除说明；安全纪律（不提交账号/Token/wrangler 状态） |
| `README.md`（项目根） | 仅追加官网入口链接 `https://dougong.tonyxyz.com`（如有英文对应说明按需同步；不改写其他内容；不改变 `download-guide.json` 的 `installCommand` 逐字校验与 64 位 hex 禁止规则） |
| `docs/help` 中英成对同步清单 | 必改：① `docs/help/zh/modules/help.md` + `docs/help/en/modules/help.md`（官网已正式上线地址 `https://dougong.tonyxyz.com`、默认域名 `https://dougong.pages.dev`；将「子路径部署」表述改为正式上线表述）；② `docs/help/zh/faq/common.md` + `docs/help/en/faq/common.md`（「帮助内容需要联网吗 / Does help content need a network connection」答案补官网正式上线地址）。上述文件 `updated: 2027-01-02`，同 slug 成对；其他 docs/help 文档不改（当前扫描无「未上线」表述；`docs/help/en/changelog/v*.md` 历史摘要不改）；不得出现禁用词（待定/占位/草稿/未发布等） |
| `scripts/help` 白名单同步 | `scripts/help/lib/constants.mjs` 新增 `HELP_SITE_OFFICIAL_HOSTS`（`dougong.tonyxyz.com`、`dougong.pages.dev`）、`HELP_SITE_DEFAULT_DOMAIN`、`HELP_SITE_CUSTOM_DOMAIN`；`isAllowedExternalUrl` 仅放行 https + 上述主机精确匹配；`isAllowedHostForText` 同步允许两主机（避免 docs/help 新增官网地址触发 `compliance-example-domain` / `compliance-external-link`）；测试补放行与拒绝用例（§3.6.2） |
| 不改动 | 不改 `docs/RELEASING.md`（面板发版流程不变）；不写 v0.8.4 发布说明；不改版本号；不自动 commit/push/发版；不改其他 docs/help 文档与错误码目录 |

#### 3.7.6 上线核验契约（FR-31）

| 项 | 契约 |
|----|------|
| 执行时机 / 执行者 | 2027-01-02 已由主会话完成首次上线、域名绑定与 Cloudflare Pages Git 集成连接，并按 V-01~V-12 完成线上核验（记录见 `gate2-2027-01-02-help.md §10`）；后续每次 push main 由 Cloudflare Pages Git 集成自动构建部署；核验记录只写公开域名、逐项通过/失败、验证方式与时间 |
| 核验项（逐项记录通过/失败） | 共 12 项，编号与 `help-frontend-contract.md` §4.9.5 / guest PageSpec §4.7.5 的 V-01~V-12 逐项对应：① / V-01 `https://dougong.tonyxyz.com/`（中文首页）；② / V-02 `https://dougong.tonyxyz.com/en/`（英文首页）；③ / V-03 文档页（如 `/docs`、`/docs/modules/help`）；④ / V-04 下载/版本页（`/download`）；⑤ / V-05 错误码大全页（`/docs/error-codes`）；⑥ / V-06 搜索（文档/错误码，关键词由查询参数承载）；⑦ / V-07 未知路径返回 HTTP 404 状态并渲染站点 NotFound 页面；⑧ / V-08 HTTPS 证书有效；⑨ / V-09 `https://dougong.pages.dev/` 可访问；⑩ / V-10 零控制台错误；⑪ / V-11 零意外外链请求（仅本地资源）；⑫ / V-12 三主题（跟随系统/浅色/深色）与中英切换可用（至少冒烟） |
| 记录格式 | 只写公开域名、核验项通过/失败、验证命令/方式与时间；不写账号 ID、Token、OAuth 凭证、wrangler 配置或真实服务器信息；记录在 Gate 报告 / INDEX |
| 失败处理 | 任一核验项失败（404 状态不符/NotFound 未渲染/控制台错误/意外外链请求/主题或双语不可用/证书异常）→ 上线结论记为未通过并修复/回退后复验，不把问题留给用户；未知路径行为与预期不符 → 记录实测并回 D3/D4 调整（如 404.html 机制 / `_headers`）后再验，不臆造通过 |
| 首次上线顺序 | 确认/创建项目 `dougong` → 构建 `site/dist`（`cd site && pnpm install --frozen-lockfile && pnpm run build`）→ 首次部署 `site/dist` → 绑定自定义域名 `dougong.tonyxyz.com`（必要时记录用户手工 CNAME 步骤）→ 按上表逐项核验 |

#### 3.7.7 接口 / 错误码 / 枚举 / 存储边界（2027-01-02 增量，v1.1）

| 维度 | 结论 |
|------|------|
| HTTP 接口 | **新增 0 个**；无新路由/无新方法/无新包络/无新 WebSocket；复用既有接口不变（§4.6） |
| 错误码 | **新增 0 个**；`HELP_` 前缀保留未分配；部署/构建/上线失败以 GitHub Actions 运行状态 + 步骤日志 + 非 0 退出与 wrangler/Cloudflare 平台输出表达；不进入 API 包络、不占错误码族；全局唯一性维持 |
| 枚举 | **新增 0 个、扩值 0 个**；部署配置值（项目名/分支/域名/Secrets 变量名/路径/响应头/缓存指令）为配置常量或外部平台标识，不入枚举池（§3.4） |
| 表 / 迁移 / 审计 / 权限 | **0 新表、0 迁移、0 SQL/DDL、0 新审计动作码、0 新权限键**（详见 §1.2 / §5.2 / §5.3） |
| 外部平台 | Cloudflare Pages（ACL 外部平台，D-17）；GitHub Actions + GitHub Secrets（遵奉外部 CI，D-18/D-19）；不改其他 Pages 项目与域名 DNS |
| 数据契约（生成 JSON） | 不变（§3.5 TS 类型与 §3.6.3 字段表零变更；`versions.json`/`download-guide.json` 等输出保持原结构） |

## 4. 聚合根与领域对象详细设计

> 本模块 **0 聚合根**；以下按 domain-model.md v1.39（v1.43 增量零新对象）的 3 个域内对象-实体与 2 个值对象逐对象展开（第 4.1~4.5 节），4.6 节为跨模块接入与既有契约。各对象均**无状态机、无子流程、无领域事件/MQ、无独立表**（逐节注明不适用）。

### 4.1 帮助文档条目（help_doc_entry，域内对象-实体，构建期投影，零台账）

#### 4.1.1 领域模型

- **表结构组合**：无表（零持久化）；事实源为 `docs/help/zh/**/*.md` 与 `docs/help/en/**/*.md`（Markdown + frontmatter），随代码提交/代码评审；构建期投影为 `nav.<lang>.json` / `docs.<lang>.json` / `search.<lang>.json` / `meta.json`。
- **标识**：`lang + slug`（`HelpLang` + `slug`）；全库同语言 `slug` 唯一；zh/en 成对同 slug。
- **领域对象角色**：域内对象-实体（投影集合条目，按 slug 区分个体、可寻址；非值对象）；**A1-A4 全不通过**（无运行时一致性边界/无跨域聚合 ID 引用/无面板生命周期入口/无状态机），与 file_entry / 系统 service / 迁移项投影同构（domain-model v1.39）。
- **字段表（`HelpDoc`；来源与约束）**：

| 字段 | 类型 | 来源 | 约束 / 说明 |
|------|------|------|-------------|
| `slug` | string | frontmatter/path | 与文件相对路径一致（去 `.md`）；全库同语言唯一；zh/en 成对同 slug；不得为空 |
| `lang` | HelpLang | 目录 | `zh/`→`zh-CN`；`en/`→`en-US`（枚举 `help_doc_lang`） |
| `title` | string | frontmatter | 非空；当前语言标题 |
| `summary` | string | frontmatter | 非空；≤120 字 |
| `category` | HelpDocCategory | frontmatter | 枚举 `help_doc_category` 9 值；zh/en 一致 |
| `order` | integer | frontmatter | ≥0；同分类唯一；zh/en 一致；决定导航/前后篇顺序 |
| `updated` | string | frontmatter | `YYYY-MM-DD` 合法日期（最后更新日期，非构建时间） |
| `modules` | string[] | frontmatter | 可空；元素 ∈ `HELP_PUBLISHED_MODULES`；去重 |
| `relatedErrorCodes` | string[] | frontmatter | 可空；元素为 `errors.json` 中存在的 `code` 或注册表存在的码族（如 `MIG_`）；去重 |
| `source` | string \| null | frontmatter | 可空（缺省 `null`）；取材来源说明（仅维护者可见，不向用户展示） |
| `html` | string | 构建期 | 受控 Markdown 转安全 HTML 片段（§3.4 白名单；`headings` 标题带 `id="h-<n>"`）；不来自原始 HTML |
| `headings` | {id,level,text}[] | 构建期 | 文档正文 h2~h4 的目录（顺序即出现顺序；`level` ∈ 2/3/4） |
| `prev` / `next` | string \| null | 构建期 | 同分类按 `order` 相邻的前/后 slug；无则 `null` |

- **不变量（I-H01~I-H08）**：
  - I-H01 `slug` 与路径一致且同语言唯一；zh/en 成对（缺一失败）。
  - I-H02 成对文件的 `category`、`order`、`slug` 完全一致；`order` 同分类内唯一（重复失败）。
  - I-H03 `category` ∈ `help_doc_category`；`order` 为非负整数；`updated` 为合法日期；`summary` 非空 ≤120 字。
  - I-H04 frontmatter 仅允许定义字段（`slug/title/summary/category/order/updated/modules/relatedErrorCodes/source`）；未知字段失败。
  - I-H05 相对链接解析目标 slug 存在（同语言）；`relatedErrorCodes` 引用存在（错误码或码族）；外链仅白名单。
  - I-H06 原始 HTML/图片语法/危险协议/内联样式 → 禁止（转义显示并合规失败）；`html` 仅由白名单 Markdown 子集生成。
  - I-H07 `prev`/`next` 与同分类 `order` 相邻关系一致；`headings[].id` 文档内唯一且与 `html` 内标题 id 一致。
  - I-H08 文档 `category` 覆盖校验：9 个分类均有内容或对应生成页；18 个已发布模块与页面/页签均被 `coverage.json` 覆盖（缺失失败）。
- **领域服务/编译期常量**：`scripts/help/` 文档解析与校验、安全 Markdown 渲染、目录/索引生成（无运行时领域服务）；分类标题中英常量、`HELP_PUBLISHED_MODULES`、链接/外链/示例白名单、`HELP_SEARCH_*` 等见 §3.4。
- **标签池**：无（不适用）。

#### 4.1.2 状态模型

无状态机（N/A）：帮助文档条目事实源在仓库（随代码提交/评审），`updated` 为内容元信息而非状态字段；面板/官网构建期整值取快照（无运行时状态流转）；`help_doc_category`/`help_doc_lang` 为静态分类/语言枚举，非状态机（PRD 第六部分辨析）。

#### 4.1.3 子流程设计

无子流程（N/A）：构建期文档解析/校验/生成是确定性机制链路，无独立聚合生命周期与状态。

#### 4.1.4 数据契约与读取/渲染接口

- **输出数据**：`nav.<lang>.json`（分类/文档导航）、`docs.<lang>.json`（`HelpDoc` 映射）、`search.<lang>.json` 文档记录、`meta.json`（分类顺序/文档数）；结构见 §3.5/§3.6.3。
- **读取消费**：面板内置帮助（§3.5 面板：帮助首页/文档阅读/帮助搜索）与官网文档站（官网：分类导航与文档页/全文搜索/参考与更新日志页面）；均本地导入，无 HTTP 接口。
- **排序与导航**：分类顺序=`HELP_DOC_CATEGORIES`；分类内 `order` 升序、同 order 不允许（构建失败）；`prev`/`next` 由同分类相邻推导；官网/面板共用同一 `nav` 数据。
- **Markdown 渲染**：构建期安全 HTML（§3.4 白名单 + §3.6.2 规则）；前端以受控方式渲染 `html`（仅对构建产物，不接收用户输入）；标题目录由 `headings` 生成；文档内链接在构建期按语言前缀改写（面板 `/help/docs/`、官网 `/docs/` 与 `/en/docs/`，由构建 target 分别改写）。
- **对应 FR**：FR-01~07（组织/构建/校验）、FR-13~14（面板帮助首页/文档阅读）、FR-22、FR-25（官网文档页/参考指南）。
- **示例（字段示意，非真实内容）**：

```json
{
  "schemaVersion": 1,
  "lang": "zh-CN",
  "docs": {
    "modules/migration": {
      "slug": "modules/migration",
      "lang": "zh-CN",
      "title": "迁移",
      "summary": "把宝塔面板上的站点、数据库与环境迁移到斗拱。",
      "category": "module_manual",
      "order": 10,
      "updated": "2026-12-25",
      "modules": ["migration"],
      "relatedErrorCodes": ["MIG_"],
      "source": "prd-migration.md / api-migration.md",
      "html": "<h2 id=\"h-1\">迁移前先看</h2><p>……</p>",
      "headings": [{ "id": "h-1", "level": 2, "text": "迁移前先看" }],
      "prev": "modules/env-mgmt",
      "next": null
    }
  }
}
```

#### 4.1.5 领域事件与集成

无领域事件/MQ（N/A）；集成方式为构建期只读消费各模块文档/仓库文档与发布材料（§1.5 / §4.6），以及 `panel-core` 菜单/路由接入（XM-1）；无仓储契约（无持久化）。

### 4.2 错误码目录条目（error_code_entry，域内对象-实体，只读参考目录投影条目）

#### 4.2.1 领域模型

- **表结构组合**：无表（零持久化）；权威源 `backend/internal/errcode` + 包外 `errcode.New` 定义 + 各 `api-*.md §3.4` + `meta.json`；构建期生成 `docs/help/generated/error-codes.json`（提交入库的校验产物、不入 SQLite）。
- **标识**：`code`（全局唯一业务错误码符号；排除 `TEST_*`）。
- **领域对象角色**：域内对象-实体（只读参考目录投影条目；按 `code` 区分个体、可寻址）；A1-A4 全不通过（无运行时一致性边界/无聚合 ID 引用/无生命周期入口/无状态机）。
- **字段表（`HelpErrorCodeEntry`；来源/约束）**：

| 字段 | 类型 | 来源 | 约束 / 说明 |
|------|------|------|-------------|
| `code` | string | 注册表（Go 源码字面量） | 业务错误码符号（`<FAMILY>_<3位数字>` 或 `RATE_LIMITED`/`NOT_FOUND`/`INTERNAL`）；唯一；排除 `TEST_*` |
| `family` | string | 派生 | 码族（`AUTH`/`APP`/.../`MIG`/`SEC`/`COMMON`）；排序按 `HELP_ERROR_FAMILY_ORDER` |
| `module` | string | 映射常量 | 所属模块 key（§3.6.1 映射；`RATE_LIMITED→panel-core`、`NOT_FOUND/INTERNAL→common`） |
| `messageZh` | string | 注册表 `errcode.New` 第 2 参 | 中文固定文案（逐字取自注册表；禁手抄） |
| `messageEn` | string | 注册表 `errcode.New` 第 3 参 | 英文固定文案（非空、不得含汉字；逐字取自注册表） |
| `meaningZh` / `meaningEn` | string | `meta.json` | 含义（用户可理解；双语非空） |
| `triggerZh` / `triggerEn` | string | `meta.json` | 触发原因（双语非空） |
| `suggestionZh` / `suggestionEn` | string | `meta.json` | 处理建议（双语非空） |
| `relatedInterfaces` | string[] | `meta.json` | 相关接口/命令（可空数组；如 `GET /panel/menu/list`、`dougong migrate-bt scan`） |
| `order` | integer | 生成器 | 1..N 连续（family 固定顺序 → 编号/通用码顺序 → code 字典序） |

- **不变量（I-H09~I-H16）**：
  - I-H09 目录 `code` 集合 === 注册表业务错误码符号集合（排除 `TEST_*`；含 `MIG_001~026` 与包外 `K8S_001~005` 等）；遗漏/多余/旧名/重复 → 失败。
  - I-H10 `messageZh`/`messageEn` 与注册表定义逐字一致；`messageEn` 非空且不含汉字。
  - I-H11 同一 `code` 多处定义（如 `K8S_004`）文案必须一致，否则失败。
  - I-H12 `meta.json` 键集合 = 注册表符号集合；每条 `meaning/trigger/suggestion` 中英非空；`relatedInterfaces` 为字符串数组；禁止 `message*` 等额外字段。
  - I-H13 `family`/`module` 符合映射常量；未知码族或无法映射 → 失败；`order` 连续唯一。
  - I-H14 各 `api-*.md §3.4` 出现的业务码均在目录；目录中未在任何 api 文档 §3.4 列出的码须登记 `exemptions.json`（含非空 reason）否则失败。
  - I-H15 `errors.json` 与 `error-codes.json` 结构一致、排序一致；`total === entries.length`。
  - I-H16 目录构建确定性：同输入同输出（无时间戳/随机值）；`export` 失败不覆盖既有文件；`check` 不写文件。
- **领域服务/编译期常量**：`backend/cmd/helpgen`（export/check）、`scripts/help/cli.mjs` 读取校验；码族→模块映射、`HELP_ERROR_FAMILY_ORDER`、`HELP_ERROR_COMMON_ORDER`、`HELP_PUBLISHED_MODULES`；无运行时服务。
- **标签池**：无（不适用）。

#### 4.2.2 状态模型

无状态机（N/A）：只读参考目录投影，构建期整值生成；无运行时状态字段；`family/module` 为静态分类/映射常量。

#### 4.2.3 子流程设计

无子流程（N/A）：`helpgen` 导出/校验与 `scripts/help` 读取校验为构建期确定性机制链路，无独立聚合生命周期。

#### 4.2.4 数据契约与接口设计

- **生成接口（构建期 CLI，非 HTTP）**：`go run ./backend/cmd/helpgen export` / `check`（§3.6.1）；`check` 为 CI 门禁，任何目录/注册表/释义/api 文档/豁免不一致 → 退出码 1。
- **输出文件**：`docs/help/generated/error-codes.json`（入库校验产物）→ 构建生成 `errors.json`（frontend + site）；结构见 §3.5 `HelpErrorCodeCatalog` / §3.6.3；示例见 §3.6.3。
- **消费接口（前端本地数据，非 HTTP）**：面板错误码查询（FR-16）/官网错误码大全页（FR-24）读取 `errors.json`，按 §3.5 错误码查询契约分组/筛选/详情；文档 `relatedErrorCodes` 引用校验（FR-06）；`helpgen` 目录写入不涉及运行时 API。
- **字段示例（错误码目录条目）**：

```json
{
  "code": "MIG_007",
  "family": "MIG",
  "module": "migration",
  "messageZh": "迁移前备份失败",
  "messageEn": "Pre-migration backup failed",
  "meaningZh": "迁移执行前生成迁移前快照失败。",
  "meaningEn": "The pre-migration snapshot could not be created before the migration started.",
  "triggerZh": "快照目录不可写、磁盘空间不足或备份文件读取失败。",
  "triggerEn": "The snapshot directory is not writable, disk space is insufficient, or a file cannot be read.",
  "suggestionZh": "检查数据目录权限与磁盘空间后重新发起迁移。",
  "suggestionEn": "Check data directory permissions and free disk space, then retry the migration.",
  "relatedInterfaces": ["POST /migration/task/apply"],
  "order": 181
}
```

> 示例中固定文案按示意填写，真实值必须以注册表定义为准（`helpgen` 自动取值，不手抄）；`order` 示意值以生成器实跑为准。
- **对应 FR**：FR-08~10（释义/生成/完整性）、FR-16（面板错误码查询）、FR-24（官网错误码大全）、FR-06（文档引用校验）。

#### 4.2.5 领域事件与集成

无领域事件/MQ（N/A）；集成方式为构建/测试期只读消费 errcode 注册表与各 `api-*.md §3.4`（§1.5 / §4.6）；无仓储契约（无持久化）。

### 4.3 错误码释义（error_code_description，值对象）

#### 4.3.1 领域模型

- **载体**：`docs/help/error-codes/meta.json`（以 `code` 为键的映射对象；人工维护，随代码评审；每次构建整体替换、不可变）；不独立落表。
- **字段**：`meaning: {zh, en}`、`trigger: {zh, en}`、`suggestion: {zh, en}`、`relatedInterfaces: string[]`（可空数组）；无 `message*` 字段（固定文案由注册表提供，见 §4.2）。
- **不变量（I-H17~I-H20）**：
  - I-H17 meta 键集合 === 注册表业务错误码集合（排除 `TEST_*`；含 `MIG_*`/`K8S_*`/通用码）；缺/多/旧名 → 失败。
  - I-H18 `meaning/trigger/suggestion` 的 `zh` 与 `en` 均非空字符串；`relatedInterfaces` 为字符串数组（无 null 元素）。
  - I-H19 禁止额外字段（`messageZh`/`messageEn`/`family`/`module`/`order` 等）；出现即失败（防固定文案漂移）。
  - I-H20 释义为值对象（无独立标识、不区分个体，随所属 `code`）；每次构建随目录条目整体替换；不含凭据/私钥/真实服务器信息（合规校验 FR-07）。
- **标签池**：无。

#### 4.3.2 状态模型

无状态机（N/A）：值对象无生命周期状态；仅随仓库提交更新。

#### 4.3.3 子流程设计

无子流程（N/A）。

#### 4.3.4 数据契约与接口设计

- **数据源文件**：`docs/help/error-codes/meta.json`（结构见 §3.6.3）；`helpgen export` 读取合并，`helpgen check` 校验完整性；Node 构建读取生成后的 `error-codes.json`，不直接读取 meta。
- **校验接口（构建期/CI）**：=`helpgen check` 的 meta 断言（I-H12 / I-H17~I-H19）；错误信息含缺失 code 列表、多余 code 列表、字段名与文件位置；失败退出 1。
- **对应 FR**：FR-08（释义维护）、FR-09（目录生成合并）、FR-10（完整性校验）。

#### 4.3.5 领域事件与集成

无领域事件/MQ（N/A）；集成仅构建期读取（同 §4.2.5）。

### 4.4 版本文档条目（release_entry，域内对象-实体，构建期投影条目）

#### 4.4.1 领域模型

- **载体**：`CHANGELOG.md` 正式发布小节 + `docs/help/en/changelog/<tag>.md` 英文摘要 → 构建期生成 `site/src/generated/help/versions.json`（仅官网；不落库）。
- **字段表（`HelpReleaseEntry`）**：

| 字段 | 类型 | 来源 | 约束 / 说明 |
|------|------|------|-------------|
| `tag` | string | `CHANGELOG.md` 标题 | `vX.Y.Z` 形式；唯一；与英文摘要文件 `<tag>.md` 一一对应 |
| `version` | string | 派生 | 去 `v` 前缀的版本号（`X.Y.Z`） |
| `date` | string | `CHANGELOG.md` 标题 | `YYYY-MM-DD` 合法日期 |
| `notes` | string | 小节正文 | 构建期转安全 HTML（中文，受控 Markdown 子集）；不含草稿小节 |
| `notesEn` | string | `docs/help/en/changelog/<tag>.md` | 构建期转安全 HTML（英文摘要）；不得为空 |
| `summary` / `summaryEn` | string | 构建期 | 纯文本摘要（≤`HELP_RELEASE_NOTES_MAX_SUMMARY=200` 字，超出截断） |
| `releaseUrl` | string | 派生 | `https://github.com/xyztony999/dougong/releases/tag/<tag>` |
| `assets` | HelpReleaseAsset[] | 常量 + tag | 固定 6 项：`dougong-linux-amd64.tar.gz`、`dougong-linux-amd64.tar.gz.sigstore.json`、`dougong-linux-arm64.tar.gz`、`dougong-linux-arm64.tar.gz.sigstore.json`、`sha256sums.txt`、`sha256sums.txt.sigstore.json`；`url`=`https://github.com/xyztony999/dougong/releases/download/<tag>/<name>` |
| `latest` | boolean | 构建期 | 列表首项 `true`，其余 `false` |

- **`versions.json` 顶层**：`{schemaVersion:1, latest: string | null, releases: HelpReleaseEntry[]}`；`latest` = 首项 `tag`（无正式版本时构建失败，不产出 `latest:null` 文件）。
- **不变量（I-H21~I-H26）**：
  - I-H21 仅解析 `CHANGELOG.md` 中匹配 `^## (v\d+\.\d+\.\d+) - (\d{4}-\d{2}-\d{2})$` 的正式小节（未发布草稿与不符标题跳过）；无正式小节 → 失败。
  - I-H22 每个正式 tag 必须有对应 `docs/help/en/changelog/<tag>.md`（非空）；缺失 → 失败。
  - I-H23 `tag` 唯一、版本号语义化、日期合法；小节按 CHANGELOG 出现顺序倒序输出（最新在前）；`latest` 与首项一致。
  - I-H24 不改写/编造版本、日期、发布说明与产物；不调用 GitHub API；`assets[]` 固定 6 项命名与 release.yml 一致。
  - I-H25 `notes` 仅含白名单 Markdown 子集转换的安全 HTML（不含原始 HTML/危险链接）；`summary` 为纯文本。
  - I-H26 同输入同输出（无时间戳/随机值）；构建确定性可 diff。
- **标签池**：无（非枚举）。

#### 4.4.2 状态模型

无状态机（N/A）：构建期投影；`latest` 为首项派生标记，非生命周期状态。

#### 4.4.3 子流程设计

无子流程（N/A）。

#### 4.4.4 数据契约与接口设计

- **构建生成**：`scripts/help/cli.mjs build --target site`（或 `verify`）解析 `CHANGELOG.md` 与英文摘要生成 `versions.json`（§3.6.2）；无运行时接口。
- **消费**：官网下载/版本页（FR-26：版本列表/发布说明/链接）、官网更新日志页（FR-25：版本小节）、官网首页最新版本入口（FR-20：`latest`）；面板帮助不消费 `versions.json`（帮助首页当前版本取既有 `/panel/system/version`）。
- **对应 FR**：FR-11（版本清单生成）、FR-25、FR-26、FR-20（最新版本入口）。

#### 4.4.5 领域事件与集成

无领域事件/MQ（N/A）；集成仅构建期读取 `CHANGELOG.md`，并按白名单链接到 GitHub Releases（用户点击）；无仓储契约。

### 4.5 下载与校验说明（download_verification_guide，值对象）

#### 4.5.1 领域模型

- **源文件**：`docs/help/releases/download-guide.json`（人工维护、随代码评审；双语结构化数据）；构建期校验后原样结构输出 `site/src/generated/help/download-guide.json`（仅官网）；不落库。
- **字段（`HelpDownloadGuide`，见 §3.5 TS 类型）**：
  - `schemaVersion: 1`；`installCommand: string`（与 `README.md` 安装命令逐字一致）；`upgradeCommand: string`（= `installCommand`，升级=重跑同一命令）；`upgradeNote: {zh,en}`（数据目录不动说明）。
  - `mirrorExamples[]`（≤10 项）：`{label:{zh,en}, command, note:{zh,en}|null}`（国内镜像/指定版本/本地二进制模式等用法示例，命令与 README/install.sh 一致）。
  - `requirements: {zh: string[], en: string[]}`（系统要求，如 systemd 发行版）；`afterInstall: {zh[], en[]}`（安装后访问说明）。
  - `verification`：`summary:{zh,en}`；`identity: string`（含 `https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/<tag>` 前缀语义）；`issuer: string`（`https://token.actions.githubusercontent.com`）；`steps: [{title:{zh,en}, detail:{zh,en}}]`（sha256 → Sigstore → cosign 自愈 → 失败中止）；`skipEnv: string`（`DOUGONG_SKIP_SIGSTORE=1`）；`skipNote:{zh,en}`（显式跳过说明 + sha256 仍校验 + 风险）；`manualCommands: [{title:{zh,en}, command}]`（手工校验命令示例）。
- **不变量（I-H27~I-H32）**：
  - I-H27 所有必填字段非空；双语对象 `zh`/`en` 均非空；`mirrorExamples` ≤10 项。
  - I-H28 `installCommand` 逐字出现在 `README.md`；`upgradeCommand === installCommand`。
  - I-H29 `verification.identity` 含发布工作流身份路径前缀且出现在 `SECURITY.md`；`issuer === https://token.actions.githubusercontent.com` 且出现在 `SECURITY.md`；`skipEnv === DOUGONG_SKIP_SIGSTORE=1` 且出现在 `SECURITY.md` 或 `install.sh`。
  - I-H30 不出现虚构哈希/产物名（说明文本不写具体哈希值；产物名固定 6 项见 §4.4）；外链仅白名单；示例域名/IP 合规（FR-07）。
  - I-H31 `manualCommands` 非空且命令不引用非白名单资源；代码块展示由前端转义复制。
  - I-H32 同输入同输出（确定性；无时间戳）；源文件缺失或校验失败 → 构建失败，不产出半成品。
- **标签池**：无。

#### 4.5.2 状态模型

无状态机（N/A）：值对象，随构建整体替换。

#### 4.5.3 子流程设计

无子流程（N/A）。

#### 4.5.4 数据契约与接口设计

- **源文件与校验**：`docs/help/releases/download-guide.json` → `scripts/help/cli.mjs` 校验（§3.6.2 下载说明校验）→ `site/src/generated/help/download-guide.json`；无运行时接口。
- **消费**：官网首页 Hero 安装命令（FR-20：`installCommand`、`upgradeCommand`、`upgradeNote`）、下载页安装升级命令（FR-27：`mirrorExamples`/`requirements`/`afterInstall`）、校验与签名说明（FR-28：`verification.*`）；面板帮助的 CLI/配置参考通过普通文档（`category=reference`）呈现，不直接消费 `download-guide.json`。
- **对应 FR**：FR-12（下载与校验说明整理）、FR-20、FR-27、FR-28。

#### 4.5.5 领域事件与集成

无领域事件/MQ（N/A）；集成仅构建期校验（读取 `README.md`/`SECURITY.md`/`install.sh` 做一致性断言，不修改）；无仓储契约。

### 4.6 跨模块接入与既有契约（无聚合根）

| 编号 | 对接方 | 契约内容 | 状态 |
|------|--------|---------|------|
| XM-1 | panel-core（S-09 / S-10 菜单与路由挂载；`GET /panel/menu/list` / `GET /panel/system/version` 既有） | 菜单项登记：`panelsvc.MenuItem{Key:"help", Title:"帮助", Path:"/help", Icon:"help", Order:920, Permission:"", Visibility:[]string{storeauth.RoleAdmin, storeauth.RoleReadonly}}`；`GET /panel/menu/list` 对登录用户返回节点 `{"key":"help","title":"帮助","path":"/help","icon":"help","order":920}`（无 `children`）；前端路由 `/help` 挂载于 MainLayout `requiresAuth` 子路由；既有接口响应/错误码/权限不改 | **跨模块待同步项**（panel-core 菜单清单文档与代码阶段落实；本模块不代改 panel-core 文档/代码）；前端路由与菜单图标映射由本模块前端阶段实现（D-10） |
| XM-2 | account-auth（S-03 会话鉴权 / 前端路由守卫；既有错误码） | 面板内置帮助位于登录会话与路由守卫之后（`requiresAuth`）；**无 Permission、不新增权限键、不新增审计动作码**；复用 `AUTH_001/002/008`、`RATE_LIMITED`（既有错误码表 §3.4）；不写审计 | 既有复用（无新增契约） |
| XM-3 | 各业务模块文档与仓库文档 | 只读消费（构建期/内容建设）：功能手册、更新日志、校验说明、CLI/配置参考、安全与权限；不反向修改 | 只读消费 |
| XM-4 | errcode 注册表 + 各 `api-*.md §3.4` | 只读消费（构建/测试期）：`helpgen` AST 抽取 + 注册表核对 + api 文档覆盖交叉校验；不注册/不修改错误码；不修改 api 文档 | 只读消费 |
| XM-5 | migration 产物 | 只读消费（内容建设）：迁移指南与 `MIG_001~026`；migration 产物落定后定稿 | 只读消费 |
| XM-6 | 发布流程与资产 | 只读消费 / 同源复用：`release.yml` 产物命名、`install.sh` 校验行为、`SECURITY.md` 校验链；`frontend/public/favicon.svg` / `docs/assets/logo.svg` / 面板字体同源 | 只读消费 / 同源复用 |
| XM-7 | 根构建与 CI | 新增 `backend/cmd/helpgen` 测试、`scripts/help/cli.mjs`、`Makefile` 目标 `help-data`/`help-check`/`web-site`、CI `site` job 与前端/后端既有 job 步骤（§3.6.4）；不改既有 `make web` 与 release 二进制 | 设计默认（实现阶段落地） |
| XM-8 | Cloudflare Pages（外部平台，2027-01-02 增量） | 托管目标与域名契约（§3.7.1 / D-17）：项目 `dougong`（生产分支 `main`、纯静态托管 `site/dist`、无 Functions/Workers）、默认域名 `dougong.pages.dev`、自定义域名 `dougong.tonyxyz.com`（CNAME → `dougong.pages.dev`、Cloudflare 代理与自动 HTTPS）；首次上线/域名绑定/线上核验由主会话门控后本机 wrangler 执行；不迁移其他域名 DNS、不改其他 Pages 项目；账号/凭据不入库 | 外部平台（ACL；本次直接上线由主会话执行） |
| XM-9 | GitHub Actions + GitHub Secrets（2027-01-02 增量） | 自动部署流水线契约（§3.7.2 / §3.7.3 / D-18、D-19）：新增 `.github/workflows/deploy-site.yml`（`deploy-site`；push main 路径过滤 9 项 + `workflow_dispatch`；`permissions: contents: read`；`concurrency: deploy-site`；Node 22 + pnpm 构建；`cloudflare/wrangler-action@v3` 部署；未配置 `CLOUDFLARE_API_TOKEN` 只构建跳过部署并提示）；既有 `ci.yml` 不改；Secrets 仅变量名与权限（`CLOUDFLARE_API_TOKEN` / `CLOUDFLARE_ACCOUNT_ID`），真实值只在仓库 Secrets 与操作者本机登录态 | 仓库内新增 + 仓库设置（外部 CI 遵奉） |
| XM-10 | 仓库文档与配置资产（2027-01-02 增量） | 部署文档与同步契约（§3.7.4 / §3.7.5 / D-20、D-21）：新增 `site/README.md`；新增 `site/public/_headers`；`README.md` 仅追加官网入口链接 `https://dougong.tonyxyz.com`；`docs/help` 受影响说明中英成对同步（modules/help、faq/common）；`scripts/help/lib/constants.mjs` 官方站点主机白名单扩展；`.gitignore` 增补 `.wrangler/`；不改 `docs/RELEASING.md` 与既有生成数据字段 | 本模块新增 / 增量同步 |

**既有接口复用说明（不改动）**：

| 接口 | 既有契约 | 帮助模块使用方式 | 权限/错误码 |
|------|---------|----------------|------------|
| `GET /panel/menu/list` | api-panel-core.md v3.9 D-P07 / 4.1.4：`data={items:[{key,title,path,icon,order,children}]}`（`children` 可为 `null`）；按有效权限过滤；无 Permission 旧项回退 Visibility | `panelStore` 加载菜单树，渲染「帮助」项（`key=help`、`path=/help`、`icon=help`、`order=920`，`children:null`）；帮助页不直接调用 | 登录会话；builtin admin/readonly 与自定义角色可见（因无 Permission + Visibility 含 admin+readonly）；错误码沿用既有（AUTH_001/002/008、RATE_LIMITED） |
| `GET /panel/system/version` | api-panel-core.md v3.9 4.1.4：`data={version, gitCommit, buildTime, goVersion, os, arch, startedAt}` | 帮助首页可选展示当前面板版本（`versionGet({silent:true})`）；失败静默降级，不阻塞帮助页 | 两角色；错误码沿用既有 |

> 本模块**不新增任何 HTTP 接口、不新增任何后端路由组、不新增权限键/审计动作码/运行时错误码/表/迁移**；跨模块唯一待同步项仍为 XM-1（panel-core 菜单登记与路由接入）。**2027-01-02 增量**新增外部平台与仓库配置契约 XM-8~XM-10（Cloudflare Pages / GitHub Actions 与 Secrets / README·site/README.md·docs/help·`_headers`·`constants.mjs` 白名单·`.gitignore`），**无新增跨模块业务契约**（不改其他模块文档与接口，不改面板前后端，预计不改 Go 代码）。

## 5. 模块清单汇总

### 5.1 对外服务清单

**HTTP 接口**：本模块新增 **0 个**（无 `/help/...` 接口）；既有复用接口 2 个（§4.6，均不改动）。**2027-01-02 增量（v1.1）仍为 0 个**：部署/上线契约全部为非 HTTP 契约（§3.7）。

**构建/数据与部署契约（对外提供）**：

| 契约 / 产物 | 类型 | 消费方 | 定义位置 |
|------------|------|--------|---------|
| `go run ./backend/cmd/helpgen export` / `check` | 构建期 CLI | 构建/CI（`help-check`、Go 测试） | §3.6.1、§4.2 |
| `node scripts/help/cli.mjs build --target frontend` / `--target site` / `verify` | 构建期 CLI | frontend/site 构建、CI | §3.6.2、§3.6.4 |
| `docs/help/generated/error-codes.json` | 数据文件（入库校验产物） | `scripts/help` 构建、CI 校验、审阅 | §3.6.3、§4.2 |
| `frontend/src/generated/help/{meta,nav.<lang>,docs.<lang>,errors,search.<lang>}.json` | 数据文件（构建产物，不入库） | 面板内置帮助前端 | §3.5、§3.6.3、§4.1/§4.2 |
| `site/src/generated/help/{meta,nav.<lang>,docs.<lang>,errors,search.<lang>,versions,download-guide}.json` | 数据文件（构建产物，不入库） | 官网静态站前端 | §3.5、§3.6.3、§4.1/§4.2/§4.4/§4.5 |
| `GET /panel/menu/list`（既有）+ 菜单项 `help` | HTTP 既有接口 + 登记 | 面板布局（`panelStore`） | §4.6（XM-1） |
| `GET /panel/system/version`（既有） | HTTP 既有接口 | 帮助首页（可选当前版本） | §4.6 |
| `localStorage['dougong-site-theme']` | 浏览器本地键（仅官网） | 官网主题 | §3.5、D-12 |
| Cloudflare Pages 托管契约（项目 `dougong` / 自定义域名 `dougong.tonyxyz.com` / 默认域名 `dougong.pages.dev` / HTTPS 自动 / 404 行为） | 外部平台部署目标（2027-01-02 增量） | 主会话首次上线、`deploy-site` 流水线、官网线上访问 | §3.7.1、§3.7.4、§3.7.6、D-17/D-20 |
| `.github/workflows/deploy-site.yml`（`deploy-site`） | CI 工作流契约（2027-01-02 增量） | GitHub Actions / 维护者 / `main` 发布 | §3.7.2、§3.7.3、D-18/D-19 |
| `site/public/_headers`（构建产物 `site/dist/_headers`） | 静态响应头/缓存配置（2027-01-02 增量） | Cloudflare Pages 响应头与缓存 | §3.7.4、D-20 |
| `site/README.md` + `README.md` 官网入口 + `docs/help` 中英成对同步 + `scripts/help` 官方站点主机白名单 | 文档/校验白名单契约（2027-01-02 增量） | 维护者 / 构建 / CI（`make help-check`、`make web-site`） | §3.4、§3.6.2、§3.7.5、D-21 |

### 5.2 SQL 清单

**无 SQL**（本模块零持久化、零查询、零事务；不新增数据表、不读写 SQLite；错误码目录与版本清单为仓库文件/生成产物，非数据库数据）。

### 5.3 DDL

**无 DDL**：不新增表、不新增索引、不新增迁移（迁移号自 050 起保留未用；本模块零持久化与零领域事件/异步任务）。`docs/help/generated/error-codes.json` 为仓库内 JSON 文件，不属于数据库 DDL。

## 6. 更新记录

### 6.1 变更记录

| 版本 | 日期 | 变更类型 | 变更摘要 | 目标节号 |
|------|------|---------|---------|---------|
| v1.0 | 2026-12-26 | `initial` + `rule_added` | 首次生成（基于 prd-help.md v1.0 / domain-model.md v1.39 / D1 三文档 v1.0；⚠️A1~A16 设计默认；2026-12-26 用户复核：全部按默认口径确认）：**新增后端 HTTP 接口 0 个**（面板内置帮助纯前端内嵌 + 官网纯静态；不新增 `/help/...` 接口/权限键/审计码/运行时错误码/表/迁移）；落定构建/数据契约：`backend/cmd/helpgen export` / `check`（错误码 AST 导出与完整性校验）、`scripts/help/cli.mjs build --target frontend` / `--target site` / `verify`（文档校验/安全渲染/搜索索引/版本清单/下载说明）、frontmatter 与 `coverage.json` / `meta.json` / `exemptions.json` / `error-codes.json` / `nav` / `docs` / `search` / `versions` / `download-guide` 数据 schema、`frontend`/`site` 包脚本与 `Makefile` 目标 `help-data`/`help-check`/`web-site`、CI 步骤与 `.gitignore`；前端调用契约 §3.5（面板 `/help` 路由/菜单/图标/数据导入/搜索与错误码查询算法；官网路由/主题三态/双语字典/页面绑定/搜索）与配套 `help-frontend-contract.md`；数据结构 §4.1~§4.5（3 域内对象-实体 + 2 值对象，无聚合根/无状态机/无子流程/无关联领域对象）；跨模块接入 §4.6（XM-1 panel-core 菜单登记待同步；既有接口 `GET /panel/menu/list`、`GET /panel/system/version` 复用不改）；错误码 0 新增（`HELP_` 前缀保留未分配，扫描 0 命中；复用 AUTH_001/002/008、RATE_LIMITED）；枚举 3 项（`help_doc_category`/`help_doc_lang`/`help_site_theme`）定稿引用 + `panel_role`；SQL/DDL 无；M1~M5 机械自检与 GL 逐条核查通过 | 1.3 / 3.1~3.6 / 4.1~4.7 / 5.1~5.3 / 6.4 / 6.5 |
| v1.0（Gate 1 修复轮，不升版本） | 2026-12-26 | `rule_changed`（文档同步） | Gate 1 FAIL 修复：① §3.6.2「版本清单生成」写死 `assets[]` 固定 6 项（`dougong-linux-amd64.tar.gz`、`dougong-linux-amd64.tar.gz.sigstore.json`、`dougong-linux-arm64.tar.gz`、`dougong-linux-arm64.tar.gz.sigstore.json`、`sha256sums.txt`、`sha256sums.txt.sigstore.json`，与 §4.4.1 与 `release.yml` 第 59–61、91–96 行一致）并清理草稿推演；② §3.6.2「下载说明校验」写死 `upgradeCommand === installCommand` 严格相等、禁止说明文本 64 位 hex 字面量命中即失败（无豁免）与失败语义；③ §3.6.2「测试」写死 `node --test scripts/help/__tests__/`、纳入 `help-check` / CI 与 10 项必测清单，§3.6.4 / D-13 同步；④ §3.5 补搜索分词 / 匹配边界规则（中文子串 + 连续二元组、英文词边界、多词 AND、大小写与同一测试向量）并落定 D4 路由 / query / 错误码直达与保留规则；⑤ §3.4 `HELP_EXTERNAL_LINK_ALLOWLIST` 补仓库前缀匹配（LICENSE / 安全报告等仓库内公开链接）；⑥ §1.2 与头部注明 2026-12-26 用户复核：⚠️A1~A16 全部按默认口径确认；§6.4 / §6.5 自检同步 | 1.2 / 1.3 / 3.4 / 3.5 / 3.6.2 / 3.6.4 / 6.1 / 6.4 / 6.5 |
| v1.0（Gate 1 WARN 建议修复，不升版本） | 2026-12-26 | `rule_changed`（文档同步） | Gate 1 WARN 建议 W-R3 修复：§3.6.4 CI `site` job 去掉条件限定，`pnpm exec vitest run` 写死必跑并读取同一 `scripts/help/__tests__/search-vectors.json` 测试向量（与 D-13、C-2、FH-15 / FH-16 一致） | 3.6.4 / 6.1 / 6.4 / 6.5 |
| v1.0（Gate 2 自动修复轮，不升版本） | 2026-12-26 | `rule_changed`（文档同步） | Gate 2 I-03 口径统一：§3.5 错误码筛选明确「文本字段双语同查」（`message/meaning/trigger/suggestion` 同时匹配中英字段，不区分当前界面语言），与前端实现及测试一致 | 3.5 / 6.1 |
| v1.1 | 2027-01-02 | `structural` + `rule_added` | 官网发布上线增量（依据 D0 澄清报告 d0-clarification-site-deploy-2027-01-02.md 用户拍板、prd-help.md v1.1 FR-29~FR-36、domain-model.md v1.43、D1 三文档 v1.1 ⚠️A17~A22）：① 新增 **§3.7 官网发布上线与部署契约**（3.7.1 托管目标与域名〔Cloudflare Pages 项目 `dougong`（生产分支 `main`、纯静态托管 `site/dist`、无 Functions/Workers）、默认域名 `dougong.pages.dev`、自定义域名 `dougong.tonyxyz.com`（CNAME → `dougong.pages.dev`、Cloudflare 代理与自动 HTTPS）、主会话本机 wrangler 首次上线与核验〕；3.7.2 `.github/workflows/deploy-site.yml`（`deploy-site`）自动部署流水线〔push main 路径过滤 9 项（含 `.github/workflows/release.yml`，F-01 修正）+ `workflow_dispatch`、`permissions: contents: read`、`concurrency: deploy-site` cancel-in-progress、Node 22 + pnpm 构建、`cloudflare/wrangler-action@v3` 部署；**D3 定稿：部署 job 不重复跑 site vitest，既有 `ci.yml` site job 保持不变**；`paths` 最终清单已按构建实际输入核对〕；3.7.3 部署凭证与缺失保护〔GitHub Secrets 仅变量名与权限、无 `CLOUDFLARE_API_TOKEN` 只构建跳过部署并打印固定提示、凭证与账号信息零入库、`.gitignore` 增补 `.wrangler/`〕；3.7.4 上线站点必要调整〔404/SPA 回退确认且原定不新增 `_redirects`（后经上线实测修正为新增，见 v1.1 上线实测修正行）、新增 `site/public/_headers` 安全响应头与缓存策略、canonical/OG 本轮不新增、既有三主题/中英/真实 logo/Material 3/32 用例不变〕；3.7.5 部署文档与同步范围〔`site/README.md`、`README.md` 官网入口、`docs/help` modules/help 与 faq/common 中英成对同步、`scripts/help` 官方站点主机白名单扩展、不改 `docs/RELEASING.md`〕；3.7.6 上线核验 12 项与记录纪律；3.7.7 接口/错误码/枚举/存储边界）；② 新增 D-17~D-21 设计决策；③ §3.4 外链/主机白名单扩展正式官网主机 `dougong.tonyxyz.com` / `dougong.pages.dev` 并新增部署常量（`HELP_SITE_PROJECT` / `HELP_SITE_DEFAULT_DOMAIN` / `HELP_SITE_CUSTOM_DOMAIN` / `HELP_SITE_OFFICIAL_HOSTS` / `HELP_SITE_HEADERS_FILE` / `HELP_DEPLOY_*` 等）；④ §3.6.2 外链白名单测试与构建输入清单、§3.6.4 部署契约与 `.gitignore` `.wrangler/`、§4.6 新增 XM-8~XM-10、§5.1 对外契约清单 +4 行；**无新增 HTTP 接口 / 运行时错误码（`HELP_` 仍保留未分配）/ 枚举 / 表 / 迁移 / 权限键 / 审计码**；M1~M5 机械自检与 GL 逐条核查通过（§6.4/§6.5 同步） | 1.2 / 1.3 / 1.4 / 1.5 / 3.1 / 3.2 / 3.4 / 3.6.2 / 3.6.4 / 3.7 / 4.6 / 5.1 / 6.1 / 6.4 / 6.5 |
| v1.1（Gate 1 修复轮，不升版本） | 2027-01-02 | `rule_changed`（文档同步） | Gate 1 FAIL/WARN 修复：① F-01：`paths` 最终清单 8→9 项，增补 `.github/workflows/release.yml`（`scripts/help/lib/validate.mjs` 生成 `versions.json` 时读取 `release.yml` 核对发布产物名）——§3.7.2 YAML/流水线契约/核对表与结论、§3.4 `HELP_DEPLOY_PATHS`、§3.6.2 构建输入清单、D-18、§4.6 XM-9 同步；② W-03：§3.7.6 核验项 ①~⑫ 显式对应 `help-frontend-contract.md` §4.9.5 / guest PageSpec §4.7.5 的 V-01~V-12（V-10 零控制台错误、V-11 零意外外链请求、V-12 主题与双语）；③ D1/D2 W-02 定稿表述（`site/public/_headers` 已定稿、canonical/OG 本轮不新增）与 W-01 官方站点主机白名单在 PRD FR-07 的对齐同步；不改接口/字段/错误码/枚举/DDL | 1.3 / 3.4 / 3.6.2 / 3.7.2 / 3.7.6 / 4.6 / 6.1 |
| v1.1（上线实测修正，不升版本） | 2027-01-02 | `rule_changed`（文档同步） | 上线实测发现并修正：① Cloudflare Pages 对非文件路径默认返回 `404.html`（404 状态），深链 `/en/`、`/docs`、`/download` 实测 404；新增 `site/public/_redirects`（12 条已知 SPA 深链 → `/ 200` 改写，未知路径仍 404）并同步 §3.7.4 / D-20 / 站点产物核对（V-02~V-05 200、V-07 404）；② 自定义域名经 Cloudflare 代理时区域 Web Analytics/RUM 自动注入外部 beacon（V-11 失败）；以主机级 `disable_rum` Configuration Rule（仅 `dougong.tonyxyz.com`）排除并实测零外链；不改接口/字段/错误码/枚举 | 1.3 / 3.7.4 / 3.7.6 / 6.1 |
| v1.1（2027-01-02 批注修正，不升版本） | 2027-01-02 | `rule_changed`（文档同步） | ① 用户批注：自动部署由 GitHub Actions `.github/workflows/deploy-site.yml` + Secrets 改为 Cloudflare Pages Git 集成（无 GitHub Actions/Secrets；push main 自动构建部署；构建命令/输出目录/环境变量见 §3.7.2 修订）；D-18/D-19/D-21、§3.4 部署常量与 §3.7.1~§3.7.3 同步；② 官网视觉改版为「青墨」设计系统（冷灰青纸+墨青+朱砂、衬线标题、DougongPlate 图纸、细分隔线目录布局；断点/侧栏/目录宽度见 §3.4），仍零外链/零遥测/三主题/中英双语；不改接口/字段/错误码/枚举 | 3.4 / 3.7.1 / 3.7.2 / 3.7.3 / 3.7.4 / 3.7.5 / 3.7.6 / 6.1 |

### 6.2 变更类型词汇表

| 变更类型 | 含义 | 需要目标节号 |
|---------|------|------------|
| `initial` | 首次生成 | 否 |
| `structural` | 章节增删/重组 | 否 |
| `table_added` / `table_changed` | 新增/变更数据表 | 是 |
| `field_added` / `field_changed` / `field_removed` | 字段增删改 | 是 |
| `enum_added` / `enum_value_added` / `enum_value_changed` | 枚举增删改 | 是 |
| `interface_added` / `interface_changed` / `interface_removed` | 接口增删改 | 是 |
| `state_added` / `state_changed` / `flow_added` / `flow_changed` | 状态/流转增删改 | 是 |
| `rule_added` / `rule_changed` | 规则增删改 | 是 |
| `event_added` / `event_changed` | 领域事件增删改 | 是 |

### 6.3 版本号规则

语义化版本：vMAJOR.MINOR——结构/接口/数据契约增删改升 MAJOR；字段/枚举/规则微调升 MINOR；本文档随模块迭代在 6.1 追加行。

### 6.4 机械自检表（M1~M5，Step 6 全文档核对）

| # | 机械自检项 | 结果 | 说明 |
|---|-----------|------|------|
| M1 | 章节结构完整（🔒 1.x / 2.x / 3.x / 4.x / 5.x / 6.x 齐备） | ✅ | 1.1~1.5 / 2（0 聚合根说明）/ 3.1~3.7 / 4.1~4.6 / 5.1~5.3 / 6.1~6.5 齐备；第 2 章按 0 聚合根裁剪；4.1~4.5 均含 5 小节并注明无状态机/无子流程/无事件；无聚合根遵循工具类裁剪；v1.1 新增 §3.7 部署契约（3.7.1~3.7.7 七小节） |
| M2 | 接口路径格式（`/domain/resource/action` 三段式） | ✅（0 新增，N/A 有据） | 本模块新增 HTTP 接口 **0 个**，无接口路径；既有复用接口 `GET /panel/menu/list`、`GET /panel/system/version` 为既有 `/panel/{resource}/{action}` 三段式且不改动；构建工具命令、数据文件、部署工作流与外部平台配置不属 HTTP 路径（§3.1 / §3.7 / D-01） |
| M3 | 枚举引用有定义且无重复 | ✅ | `help_doc_category`（9 值）/ `help_doc_lang`（2 值）/ `help_site_theme`（3 值）均在 `04-business-enum.md` 定稿；`panel_role` 既有定稿引用；§3.4 表逐项列来源池；无内联重定义（`family`/`module`/`schemaVersion`/部署配置值等为编译期常量/派生/外部平台标识，非枚举）；v1.1 零新增枚举、零扩值 |
| M4 | 未完成标记残留（🔒 章节无空模板待填项） | ✅ | 全文无空模板待填项、待办占位标记、未定标记或草稿推演文本；JSON 示例中的 `…` 仅为省略示意（非真实文件占位；真实文件字段完整由 `helpgen`/`scripts/help` 强制）；§3.6.2 版本清单 / 下载说明 / 测试行与 §3.7 部署契约均为确定契约（§3.7 含 deploy-site 参考 YAML 与 `_headers` 文件内容，无待填项） |
| M5 | 变更记录（6.1 含本次更新行） | ✅ | 6.1 含 v1.0 行（`initial` + `rule_added`）、v1.0（Gate 1 修复轮）与 v1.0（Gate 2 自动修复轮）`rule_changed` 行、v1.1（2027-01-02）`structural` + `rule_added` 行（含目标节号）；6.2/6.3 在位；Step 7 变更摘要=6.1 的 v1.1 行及 v1.0 行 |

### 6.5 逐条核查（Step 6 全局模板合规 GL 逐条；结合 validation API 完整性清单与项目级裁剪）

| 编号 | 核查项 | 结果 | 证据 |
|------|--------|------|------|
| GL-001a | 文档头日期 ≥ 更新记录最新条目日期 | ✅ | 头部最后更新 2027-01-02 = 6.1 最新行（v1.1 官网发布上线增量）日期 2027-01-02 |
| GL-001b | 必填章节存在且内容非空 | ✅ | 1~6 章全部非空（M1）；§3.7 部署契约 3.7.1~3.7.7 七小节齐备 |
| GL-002 | 选填/不填章节已注明跳过原因 | ✅ | 第 2 章 0 聚合根说明；4.1.2~4.5.2 无状态机、4.1.3~4.5.3 无子流程、4.1.5~4.5.5 无事件/MQ 均注明不适用；无表/无 SQL/无 DDL 在 1.2/5.2/5.3 注明；§3.7 为部署/基础设施层契约（非聚合根章节，不新增 4.x 对象节） |
| GL-003 | 混合模式声明与确认结果一致 | ✅（不适用有据） | 分册 Step 1 判定工具类 → Step 2 跳过混合模式；1.4 声明无持久化领域对象/无自管/托管数据、无 manage_mode；3.3 权限模型与之一致（无数据归属字段） |
| GL-004 | 领域对象总览与第 4 章一一对应 | ✅ | 1.4 五个对象（帮助文档条目 / 错误码目录条目 / 错误码释义 / 版本文档条目 / 下载与校验说明）↔ §4.1~§4.5；构建派生数据（meta/nav/docs/search/errors/versions/download-guide）在 1.4 注明为 P7 过程数据 |
| GL-005 | 子流程与第 4 章一一对应 | ✅ | 无子流程（domain-model v1.39 第四部分；§4.1.3~§4.5.3 一致注明无子流程） |
| GL-006 | 关联领域对象与关联域调用一一对应 | ✅ | 无关联领域对象（domain-model v1.39 第五部分）；§4.6 全部为只读消费/接入登记/OHS 既有复用（不持聚合 ID） |
| GL-007 | 第 3 章角色与页面/数据结构允许角色一致 | ✅ | §3.3 角色矩阵：面板帮助登录会话即可（admin/readonly/自定义角色登录用户，无 Permission）；官网访客公开只读；只读无写入口；无状态流转（0 状态机）需对应角色 |
| GL-008 | 第 3 章依赖方与领域事件消费方一致 | ✅ | 无 MQ/领域事件；§3.2 依赖表 ↔ §1.5 上下文映射 ↔ §4.6 跨模块接入一致（XM-1~XM-10 + 既有 account-auth/panel-core）；v1.1 新增 Cloudflare Pages / GitHub Actions + GitHub Secrets / 官方站点主机白名单依赖（§3.2 / §3.7） |
| GL-009 | 接口路径全部为三级路径格式 | ✅（0 新增，N/A 有据） | 新增 HTTP 接口 0 个；既有复用接口 2 条为既有三段式 `/panel/menu/list`、`/panel/system/version`（M2 / §3.1） |
| GL-010 | HTTP 方法统一 POST（通用模板）/ 项目级裁剪 | ✅（N/A 项目裁剪） | 新增 HTTP 接口 0 个；既有复用接口均为既有无改动 GET；项目级读 GET/写 POST 约定见 backend-02 §3 与既有 api 文档 |
| GL-011 | 响应格式统一 Result\<T\>（通用模板）/ 项目包络 | ✅（N/A 项目裁剪） | 本模块无新增 HTTP 接口，无新包络；既有复用接口沿用项目包络 `{code,message,data}`（§3.1 / 既有契约） |
| GL-012 | 写操作接口全部包含权限校验规则 | ✅（0 写接口，N/A 有据） | 本模块新增写接口 0 个；无写操作（纯只读/构建期）；§3.3 无写入口/无新增权限键 |
| GL-013 | 状态定义与流转表完整（含触发与终态） | ✅（0 状态机，N/A 有据） | 0 状态机（PRD 第六部分 / domain-model v1.39）；§3.4 枚举/§4.x 注明 `help_doc_category`/`help_doc_lang`/`help_site_theme` 均非状态机；工具类无生命周期 |
| GL-014 | 不变量与接口/校验一致 | ✅ | I-H01~I-H08（§4.1.1）、I-H09~I-H16（§4.2.1）、I-H17~I-H20（§4.3.1）、I-H21~I-H26（§4.4.1）、I-H27~I-H32（§4.5.1）与 §3.6 工具校验项一一对应；无悬空不变量 |
| GL-015 | 错误码全局唯一且与接口/场景对应 | ✅ | 本模块新增业务错误码 0 个（v1.1 增量仍为 0；部署/上线失败以 GitHub Actions 运行状态/日志/退出码与 wrangler 平台输出表达，不占错误码族）；`HELP_` 前缀保留未分配（扫描全仓非测试 Go 源码与既有 `api-*.md` 命中 0；当前业务错误码符号 389 个 / 20 族不含 HELP_；以生成器实跑为准）；§3.4 复用既有 AUTH_001/002/008、RATE_LIMITED、NOT_FOUND/INTERNAL；构建工具使用退出码 0/1/2 不占错误码族；错误码目录全量收录见 §4.2 |
| GL-016 | 错误码含权限拒绝/鉴权复用 | ✅ | §3.4 表列 AUTH_001/002/008（未登录/会话过期/权限不足）与 RATE_LIMITED（429）复用说明；本模块无新增权限守卫；§3.3 角色矩阵注明前端路由守卫/既有菜单守卫 |
| GL-017 | DDL 与字段表/索引/约束一致 | ✅（N/A 无表无 DDL） | 0 表/0 DDL/0 迁移（§1.2/§5.2/§5.3；domain-model v1.39/v1.43 存储映射说明“零持久化、零数据库表、零迁移”）；领域对象字段表为仓库数据文件/内存投影字段，非数据库列；v1.1 部署配置为仓库文件/外部平台配置，非数据库对象 |
| GL-018 | 业务常量与接口/校验一致 | ✅ | §3.4 业务常量（路径/白名单/搜索上限/排序/错误码码族/菜单项/断点/退出码等）与 §3.6.1/§3.6.2 校验项、§4.x 不变量、§3.5 前端契约一致；无悬空常量；v1.1 部署常量（`HELP_SITE_*` / `HELP_DEPLOY_*` / `HELP_SITE_OFFICIAL_HOSTS` / `HELP_SITE_HEADERS_FILE`）与 §3.7 部署契约、§3.6.2 白名单测试、`help-frontend-contract.md` §4.9 一致 |
| GL-019 | 审计动作码与接口/场景一致 | ✅（0 新增，N/A 有据） | 本模块无新增审计动作码（§3.4）；纯只读/构建期能力不写审计；无写接口/无变更动作；R-03 不适用；v1.1 官网发布上线/部署/上线核验亦不写审计（部署运行记录归 GitHub Actions / Cloudflare Pages，核验记录归 Gate 报告/INDEX） |
| GL-020 | 跨模块契约与同步登记 | ✅ | §4.6 XM-1 panel-core 菜单/路由挂载（待同步项，登记 D1 AA 附录B）；account-auth 会话/守卫既有复用；只读消费各模块文档/errcode 注册表/api §3.4/migration 产物/发布材料/logo·字体资产；v1.1 新增 XM-8~XM-10（Cloudflare Pages 外部平台 / GitHub Actions + GitHub Secrets / README·site/README.md·docs/help·`_headers`·`constants.mjs` 白名单·`.gitignore`），无新增跨模块业务契约；§1.5 / §3.2 / §4.6 三处一致；不代改提供方文档 |
| GL-021 | API/契约文档引用的所有枚举在枚举池有定义 | ✅ | §3.4 枚举表 4 行（help_doc_category / help_doc_lang / help_site_theme 定稿 + panel_role 既有）全部对应 `04-business-enum.md`；无未入池业务枚举（family/module/schemaVersion/搜索权重为编译期常量，非枚举）；v1.1 零新增枚举/零扩值（部署配置值为配置常量/外部平台标识，不入池） |
| GL-022 | 枚举池无重复定义 | ✅ | 3 项 help 枚举在池中各有 1 行且无重复标识；`panel_role` 仅引用不重定义 |
| GL-023 | 枚举字段取值与枚举池一致 | ✅ | §3.4 表取值与池行逐值一致（9 / 2 / 3 / 2 值；与 D2 PRD/domain-model/枚举池一致） |
| GL-024 | 枚举字段不内联定义新枚举 | ✅ | §3.5 TS 联合类型与 §3.6.3 JSON 字段仅引用 §3.4 表已列枚举；`family`/`module` 等标注为编译期常量/派生 |
| GL-026 | 所有枚举字段均来源于枚举池 | ✅ | `category`→help_doc_category；`lang`→help_doc_lang；主题→help_site_theme；角色→panel_role；无其他枚举字段 |
| GL-027 | 每个枚举引用标注来源池文件名+章节号 | ✅ | §3.4 枚举表含「来源池」列（`04-business-enum.md`；3 项 D2 定稿 + panel_role 既有定稿） |
| GL-028 | 系统/业务枚举引用指向正确池文件 | ✅ | 业务枚举均指 `04-business-enum.md`；构建退出码/HTTP 约定等公共约定在 §3.1/§3.4 注明非业务枚举池 |
| GL-029 | detail 接口 AO 含 withXxx 布尔开关（通用模板）/ 项目级裁剪 | ✅（N/A） | 本模块无 detail HTTP 接口（0 新增 HTTP）；数据文件一次性完整输出（`docs` 映射/`errors.entries`），无 withXxx 开关 |
| GL-030 | 主表查询不受开关影响 / 子表查询包裹（通用模板） | ✅（N/A） | 无表、无子表、无接口；数据文件为完整静态快照 |
| GL-031 | 主数据类含 options 接口（通用模板） | ✅（N/A） | 本模块为工具/内容型（无聚合根），非主数据类；分类/码族候选由生成数据 `nav`/`errors` 提供 |
| GL-032 | 枚举字典统一走 dict/batch（通用模板） | ✅（N/A 项目裁剪） | 项目无 dict/batch HTTP 端点；枚举由编译期常量经前端 enums/类型共享（沿既有 15 模块）；本模块 3 枚举已入 `04-business-enum.md` 与前端类型 |
| GL-CHK | 接口/字段/错误码/枚举/常量交叉引用无悬空 | ✅ | 28 FR（v1.0）+ **FR-29~36（v1.1）** ↔ 3 枚举 ↔ 0 新增错误码 ↔ 5 对象 ↔ XM-1~XM-10 ↔ `helpgen`/`scripts/help` CLI ↔ 生成数据文件（§3.5/§3.6/§4）↔ 部署契约（§3.7：Cloudflare Pages / `deploy-site` / `_headers` / `site/README.md` / 白名单 / 上线核验）全部可互查；§3.6.2 版本清单固定 6 项 `assets[]` / 下载说明校验（`upgradeCommand === installCommand`、64 位 hex 字面量拒绝）/ `node --test scripts/help/__tests__/` 测试契约与 §4.4.1、§3.5、§3.6.4 一致；无空模板待填项或草稿推演 |
| GL-CHK2 | 前端调用契约与数据/既有接口一致 | ✅ | §3.5 页面绑定（FR-13~28）↔ §3.6.3 生成文件字段 ↔ §4.1~§4.5 对象字段逐项一致；面板路由 `/help`/菜单 `help`/图标 `HelpCircleOutline` 与 §4.6 XM-1 一致；官网路由/主题/localStorage `dougong-site-theme` 与 §3.4 常量一致；无前端 `/help` HTTP 调用（D-01）；v1.1 与 `help-frontend-contract.md` v1.1 §4.9 部署与上线契约同步（`_headers`、404/SPA 回退、canonical/OG 不新增、`site/README.md`/README 入口/docs/help 同步/上线核验） |
| GL-CHK3 | 构建工具契约与数据契约/源文件一致 | ✅ | §3.6.1 `helpgen export` / `check` 与 §4.2/§4.3 错误码字段/排序/映射/豁免一致；§3.6.2 `scripts/help` 校验项与 §4.1/§4.4/§4.5 不变量一致；§3.6.4 包脚本/Makefile/CI 与 D-13 一致；`installCommand`/身份/颁发方/`skipEnv` 源一致性断言见 §3.6.2；v1.1 追加：`scripts/help` 官方站点主机白名单（§3.4/§3.6.2）与 §3.7.5 docs/help 同步清单一致；§3.7.2 部署 `paths` 清单已对照 `scripts/help` 实际构建输入（§3.7.2 核对表） |

> 本章 Step 5（逐章模板检查）已随撰写逐章执行：每章完成后核对 M1~M5 与 GL 项；Step 6 汇总结果全部 ✅；Gate 1 修复轮已同步订正 §3.4 / §3.5 / §3.6.2 / §3.6.4 并复核 M4 / M5 / GL-001a / GL-018 / GL-CHK / GL-CHK3；**v1.1 官网发布上线增量（2027-01-02）已复核 M1~M5（M1 含 §3.7、M2 0 新增 HTTP、M3 零新增枚举、M4 无占位、M5 v1.1 变更行）与 GL 受影响项（GL-001a / GL-002 / GL-008 / GL-015 / GL-017~GL-021 / GL-CHK~GL-CHK3）**；不合规项 0。Step 7 变更摘要=6.1 的 v1.1 行（2027-01-02，`structural` + `rule_added`）及 v1.0 各行。
