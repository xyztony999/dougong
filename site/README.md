# 斗拱官网静态站（dougong site）

斗拱面板的公开文档站与官网：Vue 3 + Vite + TypeScript 纯静态站点，内容与面板内置帮助同源（`docs/help/`），由 Cloudflare Pages Git 集成在每次 `main` 推送后自动构建并部署到项目 `dougong`。

## 站点结构

| 路径 | 说明 |
|------|------|
| `site/src/` | 站点源码（页面视图、组件、路由、主题、双语字典、样式与纯函数工具） |
| `site/src/styles/tokens.css` | 设计令牌（「青墨」视觉系统：浅/深两套颜色、字体、间距与语义令牌） |
| `site/src/styles/base.css` | 全局布局与组件样式（仅引用令牌，不散落颜色字面量） |
| `site/public/` | 原样复制的静态资源：`favicon.svg`、`logo.svg`、Cloudflare Pages 响应头 `_headers` 与 SPA 深链规则 `_redirects` |
| `site/src/generated/help/` | `scripts/help/cli.mjs build --target site` 生成的帮助数据（构建产物，不入库） |
| `site/dist/` | 构建输出目录（纯静态产物，不入库；含 `index.html`、`404.html`、`_headers`、`_redirects`、`assets/*`） |
| `scripts/help/` | 共享帮助内容构建/校验脚本（`node scripts/help/cli.mjs build --target site` / `verify`），读取 `docs/help/`、`CHANGELOG.md`、`README.md`、`SECURITY.md`、`install.sh` 与 `.github/workflows/release.yml` |

`site/package.json` 的 `dev` / `build` / `typecheck` 会先执行 `node ../scripts/help/cli.mjs build --target site`（生成帮助数据并做内容校验），再执行 `vue-tsc` 与 `vite`；内容或校验失败时构建非 0 退出，不产半成品。

## 视觉系统（青墨）

- **来源**：项目真实 logo 的朱砂 `#D9482B` 与墨青 `#2E3742`，加上「斗拱」木构图纸的承托结构意象；不以暖米色/陶土色或通用卡片堆叠作为默认风格。
- **配色**：冷灰青纸面（浅色）/ 深青墨面（深色），墨青主色做交互，朱砂只作小面积印章式强调（导航下划线、选中态、徽标、图纸印章）；代码块统一为深色终端块，是页面的视觉锚点。
- **字体**：标题用系统衬线栈（Noto Serif SC / Songti SC / SimSun / Georgia），正文与控件用系统无衬线（Roboto / Noto Sans SC / Microsoft YaHei），等宽用系统等宽栈；不加载任何外部字体，保持零外链请求。
- **图形**：首页斗拱立面图版 `site/src/components/DougongPlate.vue` 为纯内联 SVG（线条 + 朱砂「拱」印），无外部图片。
- **主题**：跟随系统 / 浅色 / 深色三态，存 `localStorage['dougong-site-theme']`；全部颜色走 `tokens.css` 的令牌，切换无闪烁。
- **无障碍**：文本对比度 ≥ WCAG AA，焦点可见，支持 `prefers-reduced-motion`，键盘可操作。

## 本地开发 / 构建 / 预览

以下命令在 `site/` 目录执行：

```bash
cd site
pnpm install --frozen-lockfile   # 按锁文件安装依赖
pnpm run dev                     # 生成帮助数据并启动 Vite 开发服务器
pnpm run build                   # 帮助数据生成/校验 → vue-tsc --noEmit → vite build（产出 site/dist）
pnpm run typecheck               # 帮助数据生成/校验 → vue-tsc --noEmit
pnpm test                        # 运行 site 单测（vitest run）
pnpm exec vite preview           # 本地预览已构建的 site/dist
```

正式上线使用默认基础路径 `SITE_BASE=/`（不设子路径）。

## Cloudflare Pages 托管与域名

- 托管平台：Cloudflare Pages，纯静态托管 `site/dist`（无 Functions / Workers / 后端服务）。
- 项目名：`dougong`；生产分支：`main`。
- 自定义域名：`https://dougong.tonyxyz.com`（CNAME 指向 `dougong.pages.dev`，由 Cloudflare 代理并自动签发/续期 HTTPS 证书）。
- 默认域名：`https://dougong.pages.dev`（与自定义域名并存）。
- **SPA 深链**：`site/public/_redirects` 将已知站内路由（`/docs`、`/docs/*`、`/download`、`/en`、`/en/docs`、`/en/docs/*`、`/en/download` 及尾斜杠）内部改写为 `/ 200`（HTTP 200 返回 SPA 壳，前端路由渲染对应页面）；未知路径不匹配规则，仍由 `404.html`（`index.html` 副本）返回 HTTP 404 并渲染站点 NotFound。
- **响应头与缓存**：`site/public/_headers` 经 Vite 原样复制为 `site/dist/_headers`，由 Cloudflare Pages 施加安全响应头（`X-Content-Type-Options`、`X-Frame-Options`、`Referrer-Policy`、`Permissions-Policy`）与缓存策略（`/assets/*` immutable；`/`、`/index.html`、`/404.html` no-cache）；不设置 CSP。
- **零外呼/零遥测**：自定义域名所在 Cloudflare 区域若开启 Web Analytics / RUM 自动注入，会在 HTML 末尾注入外部 beacon；需在该区域配置仅匹配 `http.host eq "dougong.tonyxyz.com"` 的 Configuration Rule（`http_config_settings` phase、`action: set_config`、`action_parameters: {disable_rum: true}`）排除本主机 RUM（其他主机不受影响；2027-01-02 已配置并实测零外链）。

## 自动部署（Cloudflare Pages Git 集成）

部署使用 **Cloudflare Pages 自带的 Git 集成**（Cloudflare 侧自动构建与发布），**不使用 GitHub Actions 工作流，也不需要配置任何 GitHub Secrets**：

- 仓库连接：GitHub `xyztony999/dougong`，生产分支 `main`。
- 触发：每次 `push` 到 `main` 由 Cloudflare Pages 自动拉取仓库、构建并部署（预览部署关闭，仅在 Cloudflare 侧做生产部署）。
- 构建配置（Cloudflare Pages 项目 `dougong` → Settings → Build）：
  - Root directory：`site`（Cloudflare Pages v2 root directory 策略在 `site/` 识别 `package.json` 并准备 pnpm；仓库根没有 `package.json`，根目录必须设为 `site`，仓库其余路径仍在构建容器内可读，构建脚本的 `../scripts/help` 与 `../docs/help` 可正常访问）
  - Build command：`pnpm install --frozen-lockfile && pnpm run build`
  - Build output directory：`dist`（相对 root directory `site`）
  - 环境变量：`NODE_VERSION=22`、`PNPM_VERSION=12.30.1`（与 `site/package.json` 的 `packageManager` 一致；均为明文构建变量，不是凭据）
- 首次连接：在 Cloudflare Pages 项目 `dougong` 的 Settings → Build 中安装并授权 Cloudflare GitHub App 访问 `xyztony999/dougong`，保存 Git 集成与上述构建配置即可；不需要在 GitHub 仓库或流水线里保存 Cloudflare 账号 ID / API Token。
- 质量门禁：`.github/workflows/ci.yml` 的 `site` job 仍在每次 push / PR 运行 `pnpm run build` 与 `pnpm exec vitest run`；Cloudflare 构建失败时可在 Pages 部署日志中查看并修复后重新推送。
- 应急：若 Cloudflare 构建不可用，可在本地构建后用已登录的 wrangler 手动部署（仅在确认 Git 集成未接管时使用；本项目的 Git 集成建立后不应回退为 Direct Upload）。本机调试/检查账号时请把 wrangler 放在仓库外临时目录执行，避免在仓库内生成含账号信息的 `.wrangler/` 状态。

## 官网模板骨架（DR-05）

站点按引擎规则 DR-05 对齐 `engine/templates/website/` 骨架，保留现有 Vue 3 + Vite 站点与 Cloudflare Pages Git 集成部署链路：

| 文件 | 作用 |
|------|------|
| `site.config.json` | 站点配置与版本源唯一声明（`product` / `siteUrl` / `versionSources` / `docs` / `assets` / `requiredPages`；版本源为仓库根 `CHANGELOG.md` 最新版本小节） |
| `scripts/sync-docs.mjs` | 模板的配置驱动同步脚本（零依赖） |
| `scripts/check-site.mjs` | 站点检查：无残留占位符、版本源可提取、必需页面存在 |
| `.vitepress/config.mts` | 模板 VitePress 配置骨架（本站当前不使用 VitePress 构建） |

模板检查（在 `site/` 下）：`node scripts/sync-docs.mjs && node scripts/check-site.mjs`。`site.config.json` 的 `siteUrl` 必须与 `profiles/dougong-panel/profile.yaml` 的 `website.url` 一致。

## 安全纪律

- Cloudflare 账号 ID、API Token、OAuth 凭证、wrangler 配置与本机 `.wrangler/` 状态绝不写入仓库、文档、报告或 Git；`.wrangler/` 已加入 `.gitignore`。
- 文档与报告只写公开域名（`dougong.tonyxyz.com` / `dougong.pages.dev`）、项目名与公开构建配置，不写任何真实凭据值。
- 自动部署走 Cloudflare Pages Git 集成，不在仓库或 GitHub 中保存任何 Cloudflare 凭据。
- `site/dist/` 与 `site/src/generated/help/` 为构建产物，不入库；站点不引入外链资源与第三方字体。
