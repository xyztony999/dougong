# 参与贡献 / Contributing

斗拱是一个「嵌入你的服务器，而不是重装它」的服务器运维面板：接管机器上已经在跑的 nginx、MySQL、Redis、systemd 服务和 Docker，零遥测，所有变更留审计。动手改代码之前，建议先花十分钟读一遍 [README](README.md) 和下面的「必须遵守的约定」——这个仓库对安全和可审计性的要求比一般项目严，有些写法在别处很常见，在这里是过不了门控的。

## 开发环境

| 依赖 | 版本 | 说明 |
|---|---|---|
| Go | 以 [`go.mod`](go.mod) 的 `go` 指令为准（当前 1.26） | CI 用同一个文件选版本，本机版本低了会自动下载对应工具链 |
| Node.js | 22 或更高 | 前端构建与 Playwright；pnpm 12 要求 Node ≥ 22，CI 用 22 |
| pnpm | 12（版本由 `frontend/package.json` 的 `packageManager` 钉住） | 前端依赖与脚本、e2e 依赖 |
| make | 可选 | 仓库根的 `Makefile` 只是常用命令的 shortcuts，没有它也可以照着里面的命令手动执行 |

```bash
git clone https://github.com/xyztony999/dougong.git && cd dougong
cd frontend && pnpm install --frozen-lockfile && cd ..     # 前端依赖
make check                         # 后端 go build + go vet
make test                          # 后端单元测试
```

### 目录结构

```
backend/
  cmd/dougong/          面板入口：服务启动、管理 CLI（dougong status / reset-password / …）
  cmd/noshellcheck/     CI 检查工具：禁止用 shell 字符串拼接执行外部命令
  cmd/vulnpolicy/       CI 检查工具：给 govulncheck 的结果按严重度分级
  internal/
    api/<模块>/          HTTP 层（薄壳：绑定参数 → 调 service → 统一包络），中间件在 api/middleware
    service/<模块>/      业务逻辑，不感知 HTTP
    store/<模块>/        数据访问；SQL 只允许出现在这一层
    store/migrations/    数据库迁移，NNN_模块名.sql，启动时按编号顺序自动执行
    adapter/             外部系统适配：nginx、systemd(D-Bus)、Docker、各数据库客户端……外部命令都在这里
    errcode/             各模块的业务错误码（AUTH_001、SITE_007……）
    config/              配置定义与加载（配置文件 + 环境变量覆盖）
  web/dist/             前端构建产物，go:embed 内嵌进二进制（不入库）
frontend/               Vue 3 + TypeScript + Naive UI + Vite；接口层只在 src/api/
e2e/                    Playwright 冒烟，独立的 Node 包（说明见 e2e/README.md）
.github/
  workflows/ci.yml      每次 push / PR：前端构建与单测、后端 gofmt/vet/test、禁 shell 拼接、漏洞扫描
  workflows/integration.yml   装 nginx/MySQL/Redis 后的实联测试 + Playwright 冒烟
  workflows/release.yml       打 v* tag 触发：构建 → 打包 → Sigstore 签名 → 发布
  workflows/signing-rehearsal.yml   手动演练签名链路，不发 Release
  actions/sigstore-sign/      签名与当场校验（上面两个工作流共用）
  scripts/                    集成测试的环境准备、冒烟、现场收集脚本
  noshellcheck/allowlist.txt  禁 shell 拼接检查的存量豁免登记
docs/RELEASING.md       发版规定
profiles/dougong-panel/ 设计档案：业务规则、架构、PRD、接口契约、各轮门控报告
install.sh              一键安装 / 升级脚本
```

### 把面板在本机跑起来

**开发联调**（改前端时用，热更新）。面板首次启动时监听的是随机高位端口，所以开发联调要显式指定端口，让 Vite 的代理找得到它：

```bash
# 终端一：后端，监听 127.0.0.1:8080
cd backend && DOUGONG_ADDR=127.0.0.1:8080 go run ./cmd/dougong
# 终端二：前端开发服务器，访问 http://localhost:5173
make dev
```

后端地址不是 8080 时用 `DG_BACKEND_ADDR` 告诉 Vite。开发模式下数据落在 `backend/dougong.json` 和 `backend/data/`，浏览器里第一次访问走初始化向导。这些运行期文件不入库——`git status` 里冒出来的 `*.key` 之类不要提交。

**完整形态**（接近用户装到的样子）：`make build-dev` 构建出内嵌了前端的单文件 `backend/dougong`（Windows 上是 `dougong.exe`），直接运行即可，不需要 Vite。

**Windows / macOS 开发机的局限**：面板要接管的 systemd、ufw、Docker、crontab、nginx 在这类机器上多半不存在，对应页面会如实显示「不可用」或空清单，这是预期行为，端到端冒烟在这类机器上也应全绿。依赖这些组件的真实行为只能在 Linux 上验证，CI 的集成测试覆盖了其中一部分。

## 分支与提交

### 分支

仓库只有 `main` 一条长期分支，历史是线性的（没有 merge commit）。

- 从最新的 `main` 切出短生命周期的分支，名字用 `feat/<模块>-<主题>` 或 `fix/<模块>-<主题>`，例如 `fix/site-mgmt-cert-scan`。
- 合回 `main` 用 squash 或 rebase，不产生 merge commit。
- 不直接往 `main` 上推提交。

### 提交信息

采用 Conventional Commits：`类型(范围): 摘要`。

**类型**：`feat` 新功能 · `fix` 修复 · `docs` 只改文档 · `test` 只改测试 · `refactor` 不改行为的重构 · `perf` 性能 · `build` 构建与依赖 · `ci` CI 配置 · `chore` 杂项（如 `chore(changelog): …`）。有破坏性变更时在类型后加 `!`，例如 `feat(api)!: …`。

**范围**：写受影响的模块短名，例如 `site-mgmt`、`account-auth`、`panel-core`、`db-tools`、`env-mgmt`、`app-mgmt`、`cron-backup`、`docker-mgmt`、`monitoring`、`frontend`、`install.sh`；跨模块的写主要的那一个。

**摘要**：一行说清做了什么，英文祈使句，句末不加句号。正文（可省略）说明为什么这么改、有什么影响，用中文没问题。一个提交只做一件事；不要把无关的格式化改动、生成文件混进来。

```
fix(site-mgmt): skip db-tools landing block when scanning certificates

证书扫描把数据库工具的落地块也当成站点扫了进来，列表里多出一行影子证书。
落地块文件名固定，扫描时直接排除。
```

### 提 PR 之前

- 本地跑过下面「测试与门控」里列出的命令，并且 CI 全绿（或者清楚知道哪一项是已知的非阻断告警）。
- 用户能感知到的变化，在 [`CHANGELOG.md`](CHANGELOG.md) 顶部的「未发布」小节记一条，用用户看得懂的话写清楚变成了什么样、要不要做什么。
- 改了接口、页面结构或业务规则的，同步更新 `profiles/dougong-panel` 下对应的接口契约 / PRD / 规则表——设计档案和代码放在同一个仓库里，不允许各说各话。
- PR 描述里写清楚：改了什么、怎么验证的、哪部分没验证到以及原因。

## 测试与门控

### 各项检查与它在 CI 里的对应

| 检查 | 本地命令 | CI 里 | 目前是否阻断 |
|---|---|---|---|
| 前端类型检查 + 构建 | `cd frontend && pnpm run build` | `ci.yml` | 阻断 |
| 前端单元测试 | `cd frontend && pnpm exec vitest run` | `ci.yml` | 阻断 |
| 后端格式 / 编译 / vet | `cd backend && gofmt -l .`、`make check` | `ci.yml` | 阻断 |
| 后端单元测试（带竞态检测） | `cd backend && go test -race ./...` | `ci.yml` | 阻断 |
| 禁止 shell 字符串拼接执行外部命令 | `make check-noshell` | `ci.yml` | 暂不阻断 |
| 漏洞扫描（govulncheck、pnpm audit） | `make vuln`（Go 部分） | `ci.yml` | 暂不阻断 |
| 实联集成测试（nginx / MySQL / Redis） | 只在 CI 上跑 | `integration.yml` | 暂不阻断 |
| Playwright 冒烟 | `make e2e` | `integration.yml` | 暂不阻断 |

标着「暂不阻断」的几项是新加的，它们在现有代码上还有报告项（存量漏洞、测试在 runner 上还没跑顺等）。这些步骤失败时 CI 会显示为警告而不是红色。什么时候转成阻断、以及之前要先把存量清掉，由维护者决定——但新写的代码不应该再往里添新的报告项。

### 禁 shell 拼接检查

业务规则 R-08：外部命令一律用参数数组（`exec.CommandContext(ctx, name, args...)`），不把运行时拼出来的字符串交给 shell。检查规则与豁免写法见 `backend/cmd/noshellcheck` 的包注释。要点：

- 参数数组形式的调用不需要任何标注。
- 确属设计需要时，在命中的那一行或其上一行写 `//noshellcheck:allow <理由>`；没写理由、或标注已经不再对应任何命中，检查会直接报错。
- 存量代码暂不方便改的，登记在 `.github/noshellcheck/allowlist.txt`，那一行代码一变登记即失效。

### 漏洞扫描的口径

高危和严重让步骤失败，中低危只出现在报告里。查不到严重度的漏洞按高危处理，不会比 govulncheck 本身更宽松。Go 漏洞库本身不带严重度，所以严重度来自 GitHub Advisory Database（需要联网）。细节见 `backend/cmd/vulnpolicy` 的包注释。

### 写测试

- 后端核心逻辑用表驱动测试；依赖外部系统的地方通过接口注入假实现，测试不碰真实的 nginx / systemd / 数据库，也不访问外网。
- 前端的 composable 与工具函数要有单测。
- 会改变用户可见行为的缺陷修复，先写一个能复现问题的失败测试，再修。
- 数据库迁移：编号由维护者统一分配——多人并行开发时会按批次预留号段，用不到的编号空着也不复用，所以编号中间有空洞是正常的；提 PR 之前先确认自己该用哪个编号。只加列的迁移和重建表的迁移都要用带数据的库验证一遍升级过程；迁移编号写进 CHANGELOG 的「升级注意」。

### 必须遵守的约定

这些是硬约束，违反了过不了评审。完整版本在 `profiles/dougong-panel/knowledge/`（业务规则表）和各模块的接口契约里。

**安全**

- 外部命令只走参数数组（见上）。
- SQL 一律参数化，表名、列名需要动态化时走白名单；SQL 只出现在 `internal/store`。
- 不硬编码任何密钥或口令；凭据来自配置或环境变量，密码不进命令行参数、不写日志。
- 用户给的路径先解析真实路径再做前缀校验，防止 `../` 和符号链接逃逸。
- handler 层对全部输入做服务端校验，不信任前端；变更类接口都要过 CSRF 校验（`X-CSRF-Token` + 同源）和角色校验；所有变更写审计。
- 不做任何遥测或对外回传，用户主动申请 ACME 证书除外。

**后端代码**

- 接口统一返回 HTTP 200 + `{"code","message","data"}`；成功时 `code` 是数字 0，失败时是字符串错误码，在 `internal/errcode` 对应模块的文件里定义，不要新造数字码。
- 错误包装用 `%w`，不要裸传；handler / service 里不 `panic`；日志用 `slog`，不要用 `log.Println` 或 `fmt.Print` 调试输出。
- 依赖方向单向：`api → service → store / adapter`，不要反向引用。
- 引入新的第三方依赖要在 PR 里说明理由；标准库能做的不引依赖。

**前端代码**

- `<script setup lang="ts">` + 组合式 API；不用 `any`；组件库只用 Naive UI。
- 所有请求走 `src/api/`，页面和组件里不直接 `fetch`。
- 菜单图标必须唯一：后端每个菜单项登记的 `Icon` 键互不相同（`backend/cmd/dougong/main.go` / `menus.go` / `help_menu.go`），且每个键在 `frontend/src/layouts/MainLayout.vue` 的 `MENU_ICONS` 里解析到的图标组件也互不相同；新增或调整菜单项时同步 `frontend/src/layouts/__tests__/menuIcons.test.ts`，该测试会拦住任何重复图标。

**文案**

面向用户的文字（提示、按钮、错误消息、CHANGELOG）用平实的自然语言：说清结果、原因和下一步；不用内部术语（「纳管」「幂等」「落点」这类词不要出现在用户眼前），不用感叹号和表情符号。

## 发版

发版的规则、版本号方案和打 tag 前的检查清单都在 [docs/RELEASING.md](docs/RELEASING.md)，以那份文档为准，这里不重复。只补充和发布流水线本身有关的三点：

- `release.yml` 的步骤是：构建前端并内嵌 → 构建 linux amd64/arm64 两个二进制并打入版本号 → 打包并生成 `sha256sums.txt` → **Sigstore 无密钥签名并当场校验** → 创建 GitHub Release。签名这一步不过，Release 不会发出去；`CHANGELOG.md` 里没有对应 tag 的小节，同样拒发。
- 签名用的是 GitHub OIDC 身份，仓库里不保存任何私钥；用户校验的方法见 [SECURITY.md](SECURITY.md) 的「发布签名校验」。校验命令里的身份和颁发方两个取值定义在 `release.yml` 顶部的环境变量里，改了那里要同步改 `SECURITY.md`、`README.md`、`install.sh` 与 `backend/internal/service/panel/updatetypes.go`。
- 想在真正打 tag 之前确认签名链路是通的，在 Actions 页面手动运行 **Signing rehearsal** 工作流：它用同一个签名步骤签一个临时文件，不会发出 Release。

## 报告问题

提 issue 时请带上：面板版本（`dougong version`）、操作系统、复现步骤、`journalctl -u dougong` 里相关的几行日志。注意日志里不要带密码、令牌或私钥。
