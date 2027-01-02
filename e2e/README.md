# Playwright 冒烟（e2e/）

用真实浏览器对面板做三件事。除了首次运行时初始化一个管理员账号与「菜单显示」用例临时改动的账号个人偏好（用例结束即恢复为「显示全部」），**不做任何写操作**，不改面板里的任何配置。

| 用例文件 | 覆盖内容 |
|---|---|
| `tests/login.spec.ts` | 没登录访问受保护页会回到登录页；空表单、错误密码都进不去；正确密码进入监控概览；刷新后会话保持；登出后受保护页进不去 |
| `tests/sidebar-tour.spec.ts` | 把后端下发的**每一个**侧栏页面都点开一遍：地址正确、顶栏标题正确、页面主体非空，且没有前端未捕获异常、没有 5xx、没有丢会话、没有服务端内部错误 |
| `tests/read-ops.spec.ts` | 16 个不依赖宿主机环境的关键读接口必须成功且数据形态正确；另核对「关于」页的版本号与接口一致、「监控概览」页展示了 CPU 与内存、审计日志里有刚才的登录记录 |
| `tests/menu-visibility.spec.ts` | 设置页「菜单显示」卡片关闭一个菜单开关即保存，对应侧栏菜单项消失；点「显示全部」后菜单重新出现（个人偏好，用例前后自动复位） |
| `tests/login-update-prompt.spec.ts` | 登录后新版本提醒（接口经 `page.route` 拦截伪造）：管理员弹窗渲染（版本号 / 发布说明纯文本 / https 外链）、「稍后」关闭后刷新不重弹、再次登录「开始更新」跳设置页更新标签并自动发起一次下载；`canDownload=false` 时禁用 + 提示 + 「前往设置页」不下载；只读账号登录不弹窗、不发 update-check（临时创建只读账号，用例结束删除） |

这个目录是独立的 Node 包（自己的 `package.json` / `pnpm-lock.yaml`，用 pnpm 安装，版本由 `packageManager` 钉住），不依赖也不改动 `frontend/` 里的任何东西。

## 巡检的判据

侧栏巡检对每个页面记录三类情况：

- **判失败**：前端抛出未捕获异常；接口返回 HTTP 5xx 或非 JSON；接口返回 `AUTH_001` / `AUTH_002`（会话丢了）或 `INTERNAL`（服务端把没归类的异常漏给了用户）。这些在任何环境下都不该出现。
- **只记录、不判失败**：其余业务错误码。宿主机没有对应组件时接口如实返回业务码是预期行为——没有 systemd 是 `SVC_008`，没有 ufw / firewalld 是 `FW_009`，没有 Docker 是 `DK_002`。这些会打印在测试输出里，方便对照环境。
- 菜单里**少**了任何一个已登记的页面会直接判失败；以后后端**新增**菜单页，会自动纳入巡检，不用改测试。

## 本地怎么跑

### 方式一：一条命令

在仓库根目录执行：

```bash
make e2e
```

它会依次：构建前端并内嵌 → 构建本机开发二进制 `backend/dougong`（Windows 上是 `dougong.exe`）→ 在 `e2e/` 里 `pnpm install --frozen-lockfile` → 运行 Playwright。Playwright 发现没有面板在跑，会自己把这个二进制拉起来：监听 `127.0.0.1:18687`，数据放在系统临时目录下的 `dougong-e2e/`，第一次运行时初始化账号 `e2e-admin` / `e2e-local-only`。

第一次需要下载 Playwright 自带的 Chromium（一次性下载到用户目录的缓存里，不在仓库内；下载不动时见下文的 Windows 说明）。只想下载浏览器、不跑测试：

```bash
cd e2e && pnpm exec playwright install chromium
```

### 方式二：对着已经在跑的面板

开发联调时（后端 `cd backend && go run ./cmd/dougong`，或用 `make build-dev` 构建出的二进制），把地址和账号给测试即可，这时不会再拉起新的面板：

```bash
cd e2e
E2E_BASE_URL=http://127.0.0.1:8080 E2E_USERNAME=admin E2E_PASSWORD='你的密码' pnpm exec playwright test
```

> 面板开着「安全入口路径」时不适用：测试假定页面在根路径下。另外每跑一轮会往登录失败计数里加 1（有用例故意输错密码），但测试开跑前的成功登录会把它清零，不会把账号锁住。

### 环境变量

| 变量 | 作用 | 缺省 |
|---|---|---|
| `E2E_BASE_URL` | 已经在跑的面板地址；给了就不再自己拉起面板 | 不设 |
| `E2E_USERNAME` / `E2E_PASSWORD` | 面板管理员账号 | `e2e-admin` / `e2e-local-only` |
| `E2E_BINARY` | 让测试自己拉起面板时用的二进制 | `backend/dougong`（Windows：`backend/dougong.exe`） |
| `E2E_DATA_DIR` | 自己拉起面板时的数据目录 | 系统临时目录下的 `dougong-e2e/` |
| `E2E_PORT` | 自己拉起面板时监听的端口 | `18687` |
| `E2E_BROWSER_CHANNEL` | 改用系统浏览器，如 `msedge`、`chrome` | 不设（用 Playwright 自带的 Chromium） |
| `E2E_TOLERATE_CODES` | 把指定的错误码从「判失败」降为「只记录」，逗号分隔 | 不设 |

换账号或想从头来过：把 `E2E_DATA_DIR` 指向一个新目录（或删掉临时目录里的 `dougong-e2e/`）。

### Windows 开发机上的一点

- **Chromium 下载慢或下不动**：`E2E_BROWSER_CHANNEL=msedge` 改用系统自带的 Edge，不需要下载。
- 宿主机没有 `crontab`、`nginx`、`systemd` 等组件时不需要任何特殊参数：面板对这些情况返回空清单或对应的业务码，巡检会把业务码打印出来供对照，不判失败（v0.7 起「没有 crontab」的计划任务页也是正常空态）。

```powershell
# PowerShell 示例
$env:E2E_BROWSER_CHANNEL = 'msedge'; pnpm exec playwright test
```

### 看结果、查失败

- 终端里逐条列出结果，巡检还会打印点了哪些页面、哪些接口返回了业务码。
- 失败的用例会在 `e2e/test-results/` 下留下截图和 trace，可直接回放：

  ```bash
  pnpm exec playwright show-trace test-results/<用例目录>/trace.zip
  ```

- 调试单个用例：`pnpm exec playwright test tests/login.spec.ts`；想看浏览器界面：`pnpm exec playwright test --headed`；交互式调试：`pnpm run test:ui`。

## 在 CI 里

`.github/workflows/integration.yml` 在装好 nginx / MySQL / Redis 的 runner 上，用 `install.sh` 装好面板后运行这套测试（`E2E_BASE_URL` 指向装好的那套面板）。它和整个集成工作流一样目前是**非阻断**的。

## 为什么这里几乎没有写操作的用例

建站、改配置、装环境这类写路径由两处覆盖：后端各模块的 Go 测试（带假网关的端到端用例），以及 `.github/scripts/integration-smoke.mjs`（经接口做最小的一组写操作：初始化、建站、保存数据库凭据）。浏览器层的写操作要处理各种确认弹窗与后台任务轮询，放进冒烟会让它又慢又容易抖，所以刻意不放在这里。唯一的例外是 `tests/menu-visibility.spec.ts`：它只改当前账号的侧栏菜单显示偏好（不影响面板配置与权限），验证后立即用「显示全部」恢复。
