# D0 需求澄清：官网正式上线 Cloudflare Pages + GitHub Actions 部署流水线（help 增量）

| 属性 | 值 |
|------|-----|
| 日期 | 2027-01-02 |
| 模块 | help（帮助文档与官网静态站：`site/` + 部署流水线 + 文档） |
| 启动模式 | 增量模式（help 已有完整设计与实现；不新建模块条目，note 追加增量说明） |
| 执行方式 | 工作流模式（完整增量；Gate WARN 能修复的直接执行修复并记录） |
| 需求原文 | `/pipeline 与此同时，给斗拱面板项目正式上官网吧，参照ai-project-engine，TinyPost等项目，部署在Cloudflare Pages上面，Github Actions侧增加Clougflare Pages部署流水线` |
| 基线版本 | v0.8.3（tag `v0.8.3@c3c2f3a`） |

## 1. 需求与目标

斗拱官网静态站 `site/` 已随 `help` 模块交付（首页、文档站、下载/版本页、错误码大全、搜索、中英双语、三主题、真实 logo），但 v0.8.2 阶段把「官网独立域名/托管流水线与自动部署」列为不做（`prd-help.md` OUT-20）。本次增量把官网正式上线到 Cloudflare Pages：创建 Pages 项目并完成首次部署与线上验证，补齐自定义域名，并在 GitHub Actions 增加自动部署流水线，同步部署文档、官网入口与 help 模块设计文档。

**参照项目**：`D:/Project/ai-project-engine/.github/workflows/deploy-website.yml`（`cloudflare/wrangler-action@v3` + GitHub Secrets + 无 token 时只构建跳过部署 + 路径过滤 + `workflow_dispatch` + `concurrency`）；`D:/Project/TinyPost/website/`（静态站与 Cloudflare Pages 本地 wrangler 部署/`.wrangler/` 忽略约定）。

## 2. 用户拍板（2027-01-02，AskUserQuestion）

| 问题 | 用户选择 |
|------|---------|
| 执行方式 | **工作流模式** |
| 阶段计划 | **完整增量**：D0 → D1-D4 增量设计 → Gate 1 → 实现 → 构建门禁 → Gate 2 → INDEX/文档同步 |
| WARN 策略 | **能修复的直接执行修复**（用户原话）：Gate 1 / Gate 2 出现 WARN 时，主会话对可修复项自动指派修复并复检/记录；确需用户取舍或无法修复的项再暂停询问 |
| 域名与项目名 | Cloudflare Pages 项目名 **`dougong`**；自定义域名 **`dougong.tonyxyz.com`**（CNAME → `dougong.pages.dev`，HTTPS 自动；参照 `engine.tonyxyz.com` / `tinypost.tonyxyz.com` 命名） |
| 本次是否直接上线 | **直接上线并验证**：主会话用本机已登录的 wrangler 创建/确认 Pages 项目 `dougong`、首次部署 `site/dist`、绑定自定义域名并线上验证；同时落 GitHub Actions 部署流水线 |
| 官网内容范围 | **部署为主 + 必要同步**：以 Cloudflare Pages 上线 + GitHub Actions 流水线 + 部署文档 + README 官网入口 + help 设计文档增量为范围；站点内容只做上线必需调整，不做内容/视觉改版 |

## 3. 行为与设计约束

### 3.1 部署目标与线上事实

- **Cloudflare Pages 项目**：项目名 `dougong`（生产分支 `main`）；默认域名 `dougong.pages.dev`；自定义域名 `dougong.tonyxyz.com`（CNAME 指向 `dougong.pages.dev`，Cloudflare 代理与自动 HTTPS）。
- **站点构建**：`cd site && pnpm install --frozen-lockfile && pnpm run build`（内部执行 `node ../scripts/help/cli.mjs build --target site && vue-tsc --noEmit && vite build`），产物 `site/dist/`（不入库）。`site/vite.config.ts` 的 `copy404Plugin` 会把 `index.html` 复制为 `404.html`；Cloudflare Pages 对未知路径返回 404 状态并渲染站点 NotFound（需上线实测确认）。
- **首次部署（主会话执行）**：本机 wrangler 已登录且有 Pages 管理权限（只读核对过项目列表，不落盘任何账号/凭据信息）：
  1. `wrangler pages project list` 确认 `dougong` 不存在后创建（`wrangler pages project create dougong --production-branch main`，命令形式以 wrangler 4.177 实际帮助为准）；
  2. 构建 `site/dist` 后 `wrangler pages deploy site/dist --project-name=dougong --branch=main`；
  3. 绑定自定义域名 `dougong.tonyxyz.com`（优先 `wrangler pages domain add dougong.tonyxyz.com --project-name=dougong` 或等效 API；若 DNS 需手工 CNAME，则记录需要用户执行的 DNS 记录并说明验证状态）；
  4. 线上核对：`https://dougong.tonyxyz.com/`、`/en/`、文档页、下载/版本页、错误码页、搜索、未知路径 404 状态与页面、HTTPS 证书、`https://dougong.pages.dev/`；核对零控制台错误、零意外外链请求、三主题/中英切换可用（至少冒烟）。
- **凭证保密（仓库硬规则 + help ER-05 安全底线）**：Cloudflare 账号 ID、API Token、OAuth 凭证、wrangler 配置绝不写入仓库、设计文档、报告与 Git；报告只写公开域名、执行结果与验证命令，不带账号信息/真实服务器配置。

### 3.2 GitHub Actions 部署流水线（D3/实现定稿）

- 新增 `.github/workflows/deploy-site.yml`（名称 `deploy-site`），参照 `ai-project-engine/.github/workflows/deploy-website.yml` 与 TinyPost 静态站做法：
  - **触发**：`push` 到 `main` 且仅站点/文档源路径变化 + `workflow_dispatch`。`paths` 建议覆盖 `site/**`、`scripts/help/**`、`docs/help/**`、`README.md`、`CHANGELOG.md`、`SECURITY.md`、`install.sh`、`.github/workflows/deploy-site.yml`；最终清单按 `scripts/help/cli.mjs build --target site` 实际输入核对（D3/实现定稿）。
  - **权限与并发**：`permissions: contents: read`；`concurrency: { group: deploy-site, cancel-in-progress: true }`。
  - **构建步骤**：`actions/checkout@v4`；`pnpm/action-setup@v4`（`package_json_file: site/package.json`）；`actions/setup-node@v4`（node 22，`cache: pnpm`，`cache-dependency-path: site/pnpm-lock.yaml`）；`cd site && pnpm install --frozen-lockfile && pnpm run build`；可选在同 job 跑 `pnpm exec vitest run`（CI `site` job 已跑；D3 定稿是否在部署 job 重复）。
  - **部署步骤**：`cloudflare/wrangler-action@v3`，`apiToken: ${{ secrets.CLOUDFLARE_API_TOKEN }}`、`accountId: ${{ secrets.CLOUDFLARE_ACCOUNT_ID }}`、`command: pages deploy site/dist --project-name=dougong --branch=main`。
  - **Secrets 缺失保护**：`env.CF_TOKEN` 为空时只构建验证并跳过部署步骤、打印配置提示（不让 `main` 变红）；配置方法写入部署文档：GitHub 仓库 Settings → Secrets and variables → Actions 添加 `CLOUDFLARE_API_TOKEN`（权限 `Account → Cloudflare Pages → Edit`）与 `CLOUDFLARE_ACCOUNT_ID`（只写变量名与权限，不写真实值）。
  - 现有 `ci.yml` 的 `site` job（build + vitest）保持不变，不重复改造；如设计发现需补路径/缓存再定。

### 3.3 站点与文档必要同步

- 新增 `site/README.md`（或等效部署文档）：站点结构、本地开发/构建/预览命令、Cloudflare Pages 项目名 `dougong` 与域名 `dougong.tonyxyz.com`、GitHub Actions 部署说明与 Secrets 配置方法、手动部署命令（wrangler 登录/部署）、安全纪律（不提交账号/Token/wrangler 状态）。
- `.gitignore` 增补 `.wrangler/`（若未忽略）防止本地 wrangler 状态入库。
- 站点必要调整（不做视觉/内容改版）：上线所需 URL/canonical/OG 等元信息（如适用）、页脚/导航外链与站点地址、Cloudflare Pages 404 行为确认、安全响应头（`site/public/_headers` 若 D3/D4 决定加，至少考虑 `X-Content-Type-Options` / `Referrer-Policy` 等；不引入外链/不破坏零遥测零外链承诺）；站点既有三主题、中英双语、真实 logo、Material 3 样式与既有测试保持不变。
- 项目 `README.md`（中英如有对应）增加官网入口链接 `https://dougong.tonyxyz.com`；`docs/help` 中官网相关说明如涉及站点地址/未上线表述同步更新（中英成对）；帮助文档与站点构建校验（`make help-check` / `scripts/help` 测试）保持通过。
- **设计文档增量**（help 模块，走 design skill 变更管理路径，只改受影响节 + 更新记录 / CHANGELOG，不重写全量文档）：
  - D1：`business-arch-help.md` / `application-arch-help.md` / `function-list-help.md` 增量（官网部署/发布运维能力、子模块/功能清单加项或扩展、更新记录；聚合视图 `business-arch.md` / `function-list.md` 如涉及同步）；
  - D2：`prd-help.md` 修订 OUT-20（官网独立域名/托管与自动部署由「不做」改为「做」），补充/修订 FR、角色/规则、非功能约束（部署自动化、质量门禁、安全保密、可用性）与待复核记录；`domain-model.md` 按需补注（预计无新领域对象、无表、无迁移、无枚举）；
  - D3：`api-help.md` 构建/部署契约增补（站点构建目标、部署流水线契约、域名/托管与 404 行为说明；预计无新增 HTTP 接口、无错误码/枚举/数据库变更）；如有 `help-frontend-contract.md` 同步部署与页面契约；
  - D4：官网 PageSpec（公开静态站）增补上线约定（部署 URL、404 页面、安全头/可访问性必核项；若无可视交互变更则注明无新增页面/Action）；
  - 更新 `05-reports/` Gate 1 / Gate 2 报告与 `workspace/INDEX.md` help 模块 note。**并发提醒**：另一条 panel-core 登录更新弹窗增量工作流同时在跑，共享文件（`INDEX.md`、`00-architecture/CHANGELOG.md`、`doc-center.json`、聚合视图）写入时须保留对方条目、避免整文件覆盖；收尾由主会话统一复核 `engine-cli check`（11 pass）。
- **验收与核实**（实现与主会话均执行）：`cd site && pnpm install --frozen-lockfile && pnpm run build` 通过；`cd site && pnpm exec vitest run` 通过（既有 4 文件 32 用例）；`make help-check` 或 `node scripts/help/cli.mjs verify` 通过；`.github/workflows/deploy-site.yml` YAML 语法/结构校验通过（解析器或 actionlint 若可用）；`git diff --check`；线上 URL 实测（§3.1 第 4 条）。

### 3.4 非目标 / 不得改变

- 不做官网内容/视觉改版，不新增博客/定价/登录/账户等页面；不改变站点零遥测、零外链请求、三主题、中英双语、Material 3 既有设计与测试基线。
- 不做 Cloudflare Workers/Functions 或后端服务；不迁移现有 `tonyxyz.com` / `tonyxyz.cn` 或其他域名 DNS；不改其他 Cloudflare Pages 项目（`ai-project-engine`、`tinypost`、`tonyxyz`、`stack-icons`）。
- 不改面板前端/后端业务功能与既有 `help` 构建行为（除非部署必需且经设计证明）；预计不改 Go 代码。
- 不写 v0.8.4 发布说明、不改版本号（是否发版由用户后续决定）；**不自动 commit / push / 发版**；但「直接上线并验证」授权主会话用本机已登录 wrangler 操作 Cloudflare 线上资源（创建/确认 `dougong` 项目、首次部署、绑定自定义域名、线上验证）。仓库改动交付后按用户指令再提交推送。
- 不把 Cloudflare 账号 ID / Token / wrangler 配置 / 任何真实服务器配置信息写入仓库或报告（示例仅公开域名与 `example.com` / `203.0.113.x`）。

## 4. 待设计复核默认项

1. 部署工作流 `paths` 过滤的最终清单；部署 job 是否重复跑 site vitest（或仅 build 交 CI）。
2. 是否增加 `site/public/_headers` 安全响应头及具体头/缓存策略。
3. 站点 URL / canonical / OG 元信息与 README/帮助文档同步范围（中英成对）。
4. 自定义域名绑定与 DNS 方式（wrangler 是否自动建 CNAME；如不能则给出并核对用户手工步骤）。
5. help 设计文档各文件增量版本号/记录，以及 `api-help.md` 构建部署契约落节。
