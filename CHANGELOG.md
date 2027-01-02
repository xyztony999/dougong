# 更新日志 / Changelog

发布说明按版本倒序排列；每个版本的完整说明也会作为 GitHub Release 正文发布。

## v0.8.4 - 2027-01-02

功能版本：管理员登录后新版本弹窗提醒；官网正式上线 Cloudflare Pages 并改版为「青墨」视觉系统；更新检查响应补充发布说明与发布链接；官网自动部署改用 Cloudflare Pages Git 集成（无需 GitHub Actions 与仓库 Secrets）。

### 变更内容

**登录后新版本提醒（面板基座）**
- 管理员登录成功后，若设置页「更新与升级」已开启「更新检查」，自动检查一次新版本：每次登录成功触发一次，刷新/切换页面不重复；`update_check=0` 时零外呼不弹窗；只读与自定义角色不自动检查、不弹窗；检查失败静默不重试；仍无后台定时检查、无自动下载、无自动安装
- 检测到新版本时弹出窗口：显示新版本号与当前版本对照、本次更新内容（来自 GitHub Releases 最新发布的正文，按纯文本安全渲染、可滚动；过长截断并提示、空说明有兜底）、在 GitHub 查看发布页链接（仅 https）
- 「开始更新」：仅在已开启「允许面板内在线更新」时可用——关闭弹窗并跳到设置页「更新与升级」标签，自动发起下载并校验；安装仍走原有输入目标版本号强确认与进度/回滚流程；未开启在线更新时按钮禁用并提示，可前往设置页。关闭方式「稍后」/ ESC / 遮罩仅关闭本次，不写入偏好存储
- `POST /panel/system/update-check` 响应向后兼容扩展 `releaseNotes`（最多 8000 字符，超出截断）、`releaseNotesTruncated` 布尔、`releaseUrl`（仅 https 且不超过 2048 字符）；与版本号同一次 GitHub Releases 请求读取发布正文与链接，不新增外呼；响应体上限 1 MiB；HTTP 接口数 23 不变，错误码/枚举/数据库迁移/权限键/审计码零新增
- 设置页更新检查开关提示文案同步更新；补齐后端 service/api 测试、前端组件/store/API 测试与浏览器 e2e（管理员弹窗/稍后关闭/刷新不重弹/开始更新自动下载、未开启在线更新禁用提示、只读账号不弹窗不请求）

**官网正式上线与自动部署**
- 官网正式上线：自定义域名 **https://dougong.tonyxyz.com**（CNAME → `dougong.pages.dev`，Cloudflare 代理与自动 HTTPS）与默认域名 **https://dougong.pages.dev**（Cloudflare Pages 项目 `dougong`，生产分支 `main`）
- 自动部署改用 **Cloudflare Pages Git 集成**：每次 push 到 `main` 由 Cloudflare Pages 自动拉取、构建并发布（构建命令 `cd site && pnpm install --frozen-lockfile && pnpm run build`，输出 `site/dist`，环境变量 `NODE_VERSION=22`、`PNPM_VERSION=12.30.1`），不再需要 GitHub Actions 部署工作流或配置任何 GitHub Secrets
- 站点深链支持：`site/public/_redirects` 将已知 SPA 路由（`/docs`、`/docs/*`、`/download`、`/en`、`/en/docs`、`/en/docs/*`、`/en/download` 及尾斜杠）内部改写为首页壳（HTTP 200），未知路径仍返回 HTTP 404 并渲染 NotFound；`site/public/_headers` 提供安全响应头与静态资源/入口缓存策略
- 保持零外链与零遥测：在 Cloudflare 区域配置仅匹配 `dougong.tonyxyz.com` 的主机级 `disable_rum` 规则，排除区域 Web Analytics / RUM 自动注入的外部脚本
- 新增 `site/README.md`（站点结构、视觉系统、本地构建预览、Cloudflare Pages 托管与 Git 集成自动部署配置、安全纪律）；项目 `README.md` 增加官网入口；`docs/help` 中英文帮助与 FAQ 同步官网地址；帮助构建脚本白名单加入官方站点主机并补测试

**官网视觉改版「青墨」**
- 官网整体配色与版式重做：冷灰青纸面 + 墨青主色 + 朱砂印章点缀（源自项目真实 logo 的朱砂与墨青），取代原暖米色与陶土色卡片风格；标题采用系统衬线栈、正文与控件采用系统无衬线栈，代码块统一为深色终端样式
- 首页新增纯内联 SVG 斗拱立面图纸（装饰，无外部图片），以标题/图版双栏布局呈现；功能与文档索引改为细分隔线图录式布局，去掉千篇一律的圆角卡片堆叠；文档站、下载页、错误码大全同步重排
- 保持跟随系统/浅色/深色三主题、中英双语、真实斗拱 logo、响应式与无障碍（对比度、键盘焦点、减弱动效）、零外部字体与零外链请求；既有站点测试保持通过

### 安装与升级

```bash
# 新装 / 升级（升级=重跑，数据目录 /var/lib/dougong 不动）
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.8.4
```

国内服务器 GitHub RST：`DOUGONG_MIRROR=<镜像前缀> DOUGONG_VERSION=v0.8.4 ...`（见 README「国内服务器安装」）。

### 升级注意

- 本版无数据库迁移；升级后重启面板即可。
- 登录后新版本弹窗默认不会触发：需由管理员在设置页「更新与升级」开启「更新检查」；如需在面板内直接下载安装，还需开启「允许面板内在线更新」。只读与自定义角色不自动检查、不弹窗。
- 同步更新检查仍是手动检查 + 管理员登录后一次检查，不做后台定时轮询，不自动下载、不自动安装。
- 官网已正式上线并由 Cloudflare Pages Git 集成自动部署；服务器升级面板仍使用同一条 `install.sh` 命令，不在仓库保存任何 Cloudflare 凭据。

## v0.8.3 - 2026-12-29

功能版本：新增侧栏菜单显示/隐藏偏好（按账号保存）；设置页改为顶部胶囊分类导航 + 双列卡片；新增三套配色主题（共六套），刷新木构与靛蓝配色并重做外观主题选择器。

### 变更内容

**侧栏菜单显示 / 隐藏（按账号偏好）**
- 设置页「常规」新增「菜单显示」卡片：列出当前账号可见的全部侧栏菜单，逐项开关，每次切换即保存；「面板设置」固定显示不可隐藏；「显示全部」一键恢复；加载失败可重试，保存失败自动回滚并提示
- 偏好按账号保存在 `user_pref` 的 `panel.hiddenMenus` 键中：管理员、只读与自定义角色各自维护自己的侧栏，互不影响，默认全部显示；隐藏只影响侧栏入口，权限、接口拦截与直接输入地址/书签访问不变（隐藏 ≠ 禁用）；除「面板设置」外全部菜单可隐藏（含分组与子菜单，分组下可见子项全部隐藏时分组自动隐藏）
- 新增接口 `GET /panel/menu-prefs/get` 与 `POST /panel/menu-prefs/update`（HTTP 21→23；两角色可改自己的偏好，POST 需 CSRF；不新增错误码/枚举/数据库迁移/权限键，不写审计）；`/panel/menu/list` 契约与响应结构不变，前端侧栏按偏好过滤
- 新增后端 service/api 测试（账号隔离、只读/自定义角色边界、非法与受保护 Key 拒绝、分组缩放、显示全部、无审计、`menu/list` 快照不变）与前端测试（过滤纯函数、卡片、store、API）；e2e 增加隐藏→侧栏消失→显示全部恢复用例与 `/panel/menu-prefs/get` 读检查

**六套配色主题与设置页改版**
- 设置页改为顶部胶囊标签（常规 / 网络与访问 / 安全与证书 / 更新与升级）+ 双列卡片布局：短卡并排、长卡整行跨列；监听配置/会话时长/HTTPS/建议启用 HTTPS 等页面级提示保持置顶，不随标签隐藏；标签状态写入 `?tab=`，刷新与直达可用；窄屏自动单列
- 外观卡配色主题选择改为 2×3 色板卡片网格（主题名 + 四个色点预览，当前主题高亮），明暗模式选择保留
- 新增三套配色主题：**松林 · 苔绿**（forest）、**暮色 · 梅紫**（dusk）、**墨纸 · 朱砂**（ink；黑白水墨 + 朱砂导航强调，木构与墨纸的标题使用系统衬线栈）
- **木构 · 暖调**参考暖纸 / 墨色 / 砖红（暖纸底、纸白卡片、墨色文字、砖红强调；暗色走暖灯纸感）；**靛蓝 · 冷调**改为深海军蓝底 + 电光蓝强调（亮色冷蓝白）；**明亮 · 青绿**保持原有配色
- 后端 appearance 配色白名单扩展为 `wood / indigo / bright / forest / dusk / ink`，非法值 `AUTH_012` 提示文案同步更新；全部 6 主题 × 暗/亮令牌通过对比度守卫与真实浏览器截图核对
- 更新视觉规格至 v2.4、面板枚举表与 API/PageSpec 配色取值域、README 说明；字体子集按新增界面文案重建

**在线更新**
- 修复面板内「在线更新 → 下载并校验」必然报「安装包结构不符：根目录只允许一个文件 dougong-linux-amd64.tar.gz（发现 "dougong-linux-amd64"）」（`PANEL_019`，`stage=package`）的问题：包结构校验误把发布资产名当作包内文件名，实际发布包根目录内是二进制 `dougong-linux-<arch>`；现按真实发布包结构校验，并补充旧错误结构被拒绝的回归测试

### 安装与升级

```bash
# 新装 / 升级（升级=重跑，数据目录 /var/lib/dougong 不动）
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.8.3
```

国内服务器 GitHub RST：`DOUGONG_MIRROR=<镜像前缀> DOUGONG_VERSION=v0.8.3 ...`（见 README「国内服务器安装」）。

### 升级注意

- 本版无数据库迁移；既有账号的菜单显示偏好默认全部显示，首次进入设置页「菜单显示」即可按需隐藏。
- 既有账号已选的配色主题（木构 / 靛蓝 / 明亮）继续有效，配色细节会随 v2.4 令牌更新；新增的松林 / 暮色 / 墨纸可在设置页「外观」卡直接选择。
- 菜单隐藏只是侧栏显示偏好，不改变权限与直接访问；管理员 / 只读 / 自定义角色都只能改自己的侧栏，无需分配新权限键。
- `install.sh` 自 v0.8.2 重发后已带彩色与符号输出；升级后重新执行安装脚本不会改动面板数据目录。
- 本版包含 v0.8.2 的全部功能（迁移、服务器安全、帮助文档与官网等）。

## v0.8.2 - 2026-12-26

功能版本：新增「迁移」模块（宝塔面板 → 斗拱面板）、「服务器安全」模块（SSH 安全防护、fail2ban 登录防护、Linux 系统用户与权限、安全巡检与加固）以及帮助文档与官网（面板内置帮助 + 独立官网静态站）；同时把 Go 模块根移到仓库根目录，并重做三主题暗色配色、统一侧栏菜单图标。

### 变更内容

**迁移（宝塔 → 斗拱）**
- 新增「迁移」页（`/migration`，四个页签：迁移预览 / 任务台账 / 标准版切换 / 宝塔残留清理）与 `dougong migrate-bt` 命令行（8 个动作：scan / preview / apply / rollback / status / standard-switch / cleanup / cleanup-restore）
- 只读扫描宝塔 `/www/server` 遗留：网站与证书、数据库（MySQL / MariaDB / MongoDB / Redis / PostgreSQL 识别）、计划任务与防火墙、环境与容器（含宝塔 Node 项目与 Docker）；按可迁 / 需人工 / 不可迁给出预览清单
- 勾选 + 强确认后执行接管登记（外部环境、nginx 配置根、数据库实例与凭据、计划任务、防火墙规则、Node 项目），支持整批回滚；执行前生成迁移前快照（默认保留最近 3 批次、不自动删除）
- 标准版切换：预检计划 → 分步执行 → 失败自动回滚 → 可人工回滚（首批支持 Debian / Ubuntu apt 六类服务：nginx / mysql / mariadb / redis / php-fpm / mongodb / node）
- 宝塔残留清理：默认保留；强确认后停用宝塔面板服务并移除自启，将面板程序与残留移动（而非删除）到隔离目录，可恢复；清理清单与 manifest 带 sha256 校验；隔离目录不自动删除
- 全机同一时刻只允许一个迁移任务；任务台账、逐项结果与审计完整记录；新增错误码 `MIG_001~026`、权限键 `migration.view` / `migration.manage` 与菜单「迁移」

**服务器安全**
- 新增「服务器安全」页（`/security`，七个页签：SSH 安全防护 / 登录防护 / 系统用户 / 用户组与 sudo / 安全巡检 / 安全更新 / 任务记录），共 41 个接口
- SSH 安全防护：结构化编辑常用安全项（端口、PermitRootLogin、PasswordAuthentication、PubkeyAuthentication、PermitEmptyPasswords、MaxAuthTries、AllowUsers/DenyUsers 等），优先写 drop-in 并兼容 Include；改前备份，`sshd -t` 校验或重载失败自动回滚，重载前检查防火墙放行与防锁死（不能同时关闭密码登录与公钥登录）；authorized_keys 公钥管理（查看指纹 / 注释、粘贴添加、删除、权限修正，不显示私钥）
- fail2ban 登录防护：经环境管理包管理器通道安装 / 启停、sshd jail 参数（enabled / maxretry / findtime / bantime / ignoreip）、封禁列表查看与解封、状态与日志
- Linux 系统用户与权限：系统用户与用户组查看 / 创建 / 删除、锁定 / 解锁、`sudoers.d` 授权项管理（`visudo -c` 校验、失败回滚）、重置密码（stdin 传入，不落日志不回显）；root 与系统账号受保护
- 安全巡检与加固：12 项基线巡检（空口令、多余 UID 0、root SSH 登录、密码登录、SSH 端口、开放端口与防火墙对照、待更新安全补丁、SELinux/AppArmor、fail2ban 状态、authorized_keys 权限等）+ 5 项可一键修复 + 系统安全更新列表 / 刷新 / 安装（apt / dnf，强确认，不自动重启）
- 新增迁移 050 `security_task` 任务台账（fail2ban 安装与安全更新安装异步任务）；错误码 `SEC_001~044`、23 个审计动作码、权限键 `security.view` / `security.manage` 与菜单「服务器安全」

**帮助文档与官网**
- 面板内置帮助 `/help`（帮助首页 / 文档阅读 / 搜索 / 错误码查询）与侧栏「帮助」菜单；登录即可查看，中英双语
- 错误码大全全量收录 389 个错误码（20 个码族：含 `MIG_`、`SEC_` 与 K8s 等包外定义，排除测试码），每条含中英固定文案、含义、触发原因、处理建议与相关接口；`helpgen` 导出/校验工具与 CI 门禁保证注册表、目录、释义、API 文档一致
- 帮助内容源 `docs/help`：中英成对 29 篇文档（快速开始、各模块手册含迁移与服务器安全、错误码说明、CLI 与配置参考、FAQ、排障、安全与权限、更新日志、迁移指南）与 45 个版本的英文发布摘要；`scripts/help/cli.mjs` 提供构建与校验（Node ESM 零第三方依赖）
- 官网静态站 `site/`（独立 Vue3 + Vite 工程）：首页、文档站、错误码大全（`#CODE` 直达）、下载与版本页；Material 3 浅色 / 深色主题（跟随系统 + 本地记忆）、真实斗拱 logo、中英双语路由（`/` 与 `/en/`），纯静态产物、零遥测、零外链请求
- 构建与 CI：`make help-data` / `make help-check` / `make web-site`；CI 新增帮助脚本测试与官网 job；`frontend` 构建 / 类型检查前自动生成帮助数据

**界面与主题**
- 三主题暗色配色按 Material 3 / Material UI 暗色体系重做：木构 / 靛蓝 / 明亮暗色改为带主题倾向的低彩度炭底（三档表面 + 清晰边线）、柔和非纯白文字、浅色低饱和主色与运行 / 警告 / 失败语义色；主按钮文字按主题取深色 `onPrimary`，对比度全部达标
- 暗色侧栏当前项由高饱和实底胶囊改为 `accent-nav` 混入侧栏底的低彩度容器底 + 浅色文字（悬停略加深）；亮色保持实底胶囊 + 白字不变；焦点环使用 `accent-nav`；修正明亮暗色边线误用的偏橄榄色
- 侧栏菜单图标唯一性：防火墙改用火焰图标、服务器安全保留盾牌、角色管理改用钥匙、一键部署改用火箭、Kubernetes 改用网络拓扑图标，互相不再撞图标；`menuIcons.test.ts` 校验后端菜单图标键与前端解析出的图标组件均唯一，规则写入 CONTRIBUTING
- 安装脚本 `install.sh` 输出视觉改版：品牌横幅、分阶段标题、状态符号与层级排版；真终端按终端能力自动启用斗拱品牌色系 16/256 色，成功 / 警告 / 错误与访问地址分色展示；管道、日志、`NO_COLOR`、`TERM=dumb` 或非 UTF-8 环境自动退化为无 ANSI 纯文本，可用仅展示层开关 `DOUGONG_COLOR=auto|always|never`、`DOUGONG_ASCII=1` 调试；功能逻辑、安全校验流程、双语提示与退出码保持不变

**构建与仓库**
- Go 模块根从 `backend/` 移到仓库根目录（`go.mod` / `go.sum` 位于仓库根，module 路径仍为 `github.com/dougong/dougong`，包导入路径改为 `github.com/dougong/dougong/backend/...`）；CI / Release / 集成测试、README、CONTRIBUTING 与 `scripts/test-linux.sh` 同步更新；`make` 常用命令用法不变
- 删除误跟踪的 `backend/cookies.txt` 并加入 `.gitignore`；忽略仓库根 `*.exe` 与帮助 / 官网构建产物

### 安装与升级

```bash
# 新装 / 升级（升级=重跑，数据目录 /var/lib/dougong 不动）
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.8.2
```

国内服务器 GitHub RST：`DOUGONG_MIRROR=<镜像前缀> DOUGONG_VERSION=v0.8.2 ...`（见 README「国内服务器安装」）。

### 升级注意

- 首次启动自动执行迁移 049（`migration_task`）与 050（`security_task`），均为纯建表，无需手工操作。
- 权限目录新增 `migration.view` / `migration.manage` / `security.view` / `security.manage`（共 42 键，内置 readonly 17 个查看键）；内置 admin 默认拥有，自定义角色需在「角色管理」中按需勾选。
- 新增侧边菜单「服务器安全」（Order 710）、「迁移」（Order 860）、「帮助」（Order 920）。
- 源码构建：Go 模块根已移到仓库根 `go.mod`（在仓库根执行 `go build ./...`）；`make build-linux` / `make web` / `make dev` 用法不变。帮助与官网新增 `make help-check`、`make web-site`；`frontend` 的 `pnpm run build` / `typecheck` / `dev` 会先生成帮助数据（需 Node 22）。
- 迁移、SSH 安全与系统账号/安全更新的部分操作依赖 Linux + systemd 目标环境（如真实 sshd、fail2ban、apt/dnf、`useradd`、`visudo`、ufw/firewalld）；Windows 开发机上相关写接口会按契约返回「当前系统不支持」，建议先在 Linux 测试机完成验证与演练。

## v0.8.1 - 2026-12-21

功能版本：新增备份自动还原、告警通知渠道、监控历史落库、面板在线更新、PHP 多版本与 PHP-FPM pool 管理、文件版本历史与磁盘配额、网站证书导出与 TLS / OCSP 设置、Apache / Caddy 支持、环境包管理增强、防火墙增强与自定义角色权限；同时补齐文档同步，并让安装脚本默认校验发布签名。

### 变更内容

**备份与恢复**
- 可以一键还原备份（仅管理员）：从一条成功执行的备份记录发起，覆盖站点目录、MySQL / MariaDB、MongoDB、PostgreSQL 四类来源；还原前须手工输入该执行记录的编号确认
- 还原前会为每个将被覆盖的来源自动创建恢复前快照（保留 7 天，可提前手动删除）；还原后可回退到还原前状态（会新建一条还原记录）
- 同一时间只允许一个还原任务；还原记录在「备份」页的还原记录中查看，可按来源查看成功 / 失败 / 跳过明细
- 修复 S3 站点目录备份在保留份数大于 1 时，轮转删除旧代际导致较新记录缺少文件的问题（改为只删除没有任何保留记录引用的对象）

**告警通知**
- 告警规则可以绑定通知渠道：SMTP 邮件、通用 Webhook、企业微信机器人、钉钉机器人、飞书机器人、Telegram（最多 10 条渠道）
- 渠道密钥加密保存，保存后只显示「已设置」不回显；可以发送测试消息；告警解除时可选择发送恢复通知
- 发送失败会重试（单个事件单个渠道最多 3 次，每次超时 10 秒），结果记入发送记录（保留 30 天），不影响告警本身

**监控**
- 监控指标落库：支持 7 天、30 天和自定义时间段回看（默认保留 30 天，可设 7~365 天，长窗口自动降采样），重启不丢历史
- 多磁盘、多网卡的历史趋势可按设备分别查看；历史页的设备下拉数据来自落库明细
- 可以调整进程优先级（nice 值 -20~19，仅管理员）
- 新增历史保留设置：修改保留天数即时生效，可查看落库最早可回看时间与磁盘占用估算

**面板在线更新**
- 设置页新增在线更新（默认关闭，与「检查更新」是两个独立开关，需同时开启才可用）：检查 GitHub Releases 上的最新版本 → 下载并校验 → 安装并重启 → 失败自动回滚；安装与回退前需输入目标版本号确认
- 校验顺序：sha256 摘要 → Sigstore 签名校验（离线校验签名证书链、身份与颁发方）→ 包结构检查 → 可执行性预检（版本号与迁移清单）→ 回滚安全判定（含非纯新增迁移的版本不允许在面板内安装）
- 换入后由独立守护进程看护，120 秒内新版本未正常监听会自动换回上一版；保留一个上一版可手动回退
- 可用配置文件里的 `update.api_base_url` / `update.download_base_url` 指向镜像（仅 https，页面不可改）

**一键部署**
- 新增本地自定义模板：可以创建、编辑、删除自己的 compose 模板（保存前做语法校验，支持 `{{占位符}}`）
- 已部署应用可以修改配置（端口映射、内存 / CPU 限制）、升级（更新镜像）与备份（数据与编排归档，可保留多份并下载）
- 内置模板从 8 个增加到 16 个：新增 Uptime Kuma、Vaultwarden、n8n、Ghost、Memos、Syncthing、NocoDB、FreshRSS

**PHP 多版本与 PHP-FPM pool**
- Debian / Ubuntu 环境可以同时安装多个 PHP 版本（8.1~8.4，来自 sury 源）：在环境页的「PHP 版本」页签安装、切换默认版本、卸载（在用的版本会被阻止）
- 新建 / 编辑站点可以选择 PHP 版本与对应的 PHP-FPM pool；建站弹窗内可以直接新建 pool
- 新增 PHP-FPM pool 管理：创建、编辑、删除自定义 pool（已有 pool 只读展示）

**文件管理**
- 目录内搜索：按文件名在当前目录内搜索（最多返回 500 条），跳过受保护目录
- 路径输入跳转：输入路径直接跳转到受管根内的目录
- 文件版本历史：编辑保存时自动留一份旧版本（默认保留 20 版、总容量上限 512 MiB，可调）；可查看、恢复、下载历史版本
- 磁盘配额页（`/files/quota`）：按目录统计占用并可设软配额（每 5 分钟采样，达到 80% 预警、超过告警，不阻断写入），告警记录保留 200 条；菜单「磁盘配额」两角色可见

**网站管理**
- 证书导出：把证书与私钥打包成 ZIP 下载（仅内置管理员，写 security 审计）
- 安全响应头可以逐项自定义（4 项）；TLS 可设版本（仅 TLS 1.2 / 1.3）与加密套件预设或自定义白名单；支持 OCSP 装订开关
- 支持 Apache 与 Caddy 站点（首批覆盖面板创建的站点：创建、启停、反向代理、证书部署、安全头、TLS / OCSP）；存量 nginx 站点不迁移
- 未被加载的 nginx 配置块可以一键迁移到已加载的配置目录（迁移前先校验，失败自动回滚）

**环境管理**
- 包清单支持「有新版本」检测（用户主动触发）；支持批量安装 / 升级（最多 20 个，逐包串行）
- 新增 pecl 通道，可以安装 PHP 扩展（Debian / Ubuntu；自动补装 phpX.Y-dev 与 php-pear）
- 可以查看依赖树（深度 10、最多 500 个节点），以及导出包清单 CSV（仅管理员）
- 配置文件保存后自动留存历史快照（默认 20 份、单份不超过 1 MiB），可以只读回看历史版本

**防火墙**
- 新增端口转发、地址伪装、ICMP 阻断、出站规则、按地区 / 国家封禁、ufw 应用配置规则（能力按防火墙后端分派：转发 / 伪装 / ICMP / 地区封禁仅 firewalld，应用配置仅 ufw，出站规则两者都支持）
- 高风险操作（端口转发、地址伪装、地区封禁）需要二次确认；命中面板端口或当前访问来源时优先给面板端口保护提示
- 地区封禁按需联网拉取国家地址表并缓存到数据目录（可用 `firewall.geoip_base_url` 指定来源），不内置离线库

**角色与权限**
- 新增「角色管理」页：可以创建、编辑、删除自定义角色（内置 admin / readonly 不可删除），按 38 个权限键（查看 / 管理 / 敏感）自由组合
- 7 个保留权限只属于内置管理员（含证书导出、容器终端、面板更新、账户与角色管理、审计导出、数据库工具访问等）
- 创建用户时可以选择任一角色；菜单与页面按当前账号权限显隐，全部 15 个模块的接口按权限键判定（只读角色行为不变）；权限变更即时生效并写审计

**文档与安装脚本**
- 文档大同步：文件管理、监控、备份、环境、容器、一键部署、网站 7 个模块的 PRD / API / 页面规格与已发布代码对齐；补上 Kubernetes 接管文档；README 功能表补齐 v0.7 / v0.8 已发布能力
- install.sh 默认校验发布包的 Sigstore 签名（校验签名证书身份与颁发方；sha256 始终校验）。未安装 cosign 时会明确报错，并给出 `DOUGONG_SKIP_SIGSTORE=1` 的显式跳过方式
- 新增 SECURITY.md（漏洞报告方式、支持版本、发布签名校验说明）；前端去掉硬编码的 3 位色值（#666）

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.8.1
```

### 升级注意

- 新增迁移 036 到 048：备份还原记录、监控分钟历史表、通知渠道与发送记录、在线更新开关、PHP 版本任务目标列、部署模板、部署任务与备份、一键部署应用镜像与资源列、文件版本历史、目录配额与告警、包任务 pecl、环境配置历史、自定义角色与用户角色关联。首次启动自动执行
- install.sh 现在默认校验 Sigstore 签名：服务器需先安装 cosign（https://github.com/sigstore/cosign），否则安装 / 升级会明确失败；如暂时无法安装 cosign，可显式设置 `DOUGONG_SKIP_SIGSTORE=1` 跳过签名校验（sha256 仍会校验）
- 面板在线更新默认关闭：需同时打开「检查更新」与「在线更新」两个开关；可用 `update.api_base_url` / `update.download_base_url` 指向镜像（仅 https）
- 新增配置键：`cron.mongorestore_bin`、`cron.psql_bin`（还原需要本机已安装 mongorestore / psql）、`sites.apache_bin`、`sites.apache_conf_root`、`sites.caddy_bin`、`sites.caddy_conf_root`、`firewall.geoip_base_url`；未配置时按默认值或自动探测
- 角色与权限：可创建自定义角色并授予 38 个权限键中的任意组合；证书导出（含私钥）、容器终端等 7 个保留权限仅内置管理员拥有，不会随 `site.manage` / `docker.manage` 授予自定义角色
- 备份还原只由管理员手工触发，不做定时自动还原，也不跨服务器；恢复前快照保留 7 天，可手动删除
- 监控历史落库默认保留 30 天（可设 7~365 天），会占用面板数据目录磁盘
- 无其它破坏性变更；升级会自动重启一次面板服务
- 本版本包含 v0.8.0 的全部内容
- 从源码自行构建需要 Go 1.26.12 及以上（以 `backend/go.mod` 为准）
- 发布包附带 Sigstore 签名（`*.sigstore.json`）。install.sh 已自动校验；也可手动校验：
  ```bash
  cosign verify-blob sha256sums.txt --bundle sha256sums.txt.sigstore.json \
    --certificate-identity "https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/v0.8.1" \
    --certificate-oidc-issuer "https://token.actions.githubusercontent.com"
  ```

## v0.8.0 - 2026-12-19

功能版本：数据库、文件、备份、监控、环境和部署都加了新能力；一键部署提供内置应用目录（宝塔式一键部署常用应用与框架）；界面支持英文（按账号记忆），提供三套配色主题（默认靛蓝），备份支持 PostgreSQL。

### 变更内容

**界面与主题**
- 新增三套配色主题：木构·暖调、靛蓝·冷调、明亮·青绿。默认使用靛蓝，在设置页「外观」卡切换，选择记在当前账号上；木构与靛蓝的暗色配色已重新调整（中性炭底与更清楚的三档表面层次，木构用黄铜主色与暗漆红侧栏胶囊，靛蓝用靛紫蓝主色与靛蓝侧栏胶囊），亮色不受影响
- 设置页「外观」卡可以选择跟随系统、浅色或深色（与配色主题相互独立）；顶栏提供明暗切换图标按钮（日/月，点击在浅色与深色间切换）。默认跟随系统；文件编辑和站点配置编辑器跟随同一次选择
- 界面支持简体中文与 English：按账号偏好保存，顶栏语言切换图标按钮和设置页「界面语言」卡可以切换，切换后立即生效；登录页与首次初始化向导跟随面板的默认语言（配置文件中的 `lang` 项）。语言设置只保留这一处（设置页原来重复的面板默认语言项已合并移除）
- 设置页去掉说明性提示文案，只保留字段标签、校验与必要的安全提示
- 后端返回的错误提示和字段校验说明也按当前语言返回英文；运行日志、审计详情和命令原始输出保持原文

**数据库**
- 可以安装并管理本机 PostgreSQL：发现实例、库、表浏览，以及 SQL 工作台
- MySQL / MariaDB 可以建表、插入一行
- 管理员可以改 Redis 的键：写入、按类型追加、删除、设置过期时间
- MySQL、MariaDB、PostgreSQL 可以执行一条 SQL。一次只执行一条，最多返回 1000 行
- MongoDB Compass 的说明改成：SSH 填在 Compass 自己的 Proxy/SSH 里，连接地址用服务器上的 `mongodb://localhost:<端口>/`

**环境**
- MySQL / MariaDB 可以跨大版本升级。确认时会说明数据库会重启、不能降级、面板不会自动备份
- 卸载 MySQL / MariaDB 时可以另外选择删除数据和配置。普通卸载仍然保留数据和配置
- 环境目录增加 PostgreSQL

**文件**
- 大文件上传中断后，可以接着传还没传完的块
- 回收站可以按保留天数自动清理，默认关闭
- 管理员可以把一个目录打包成 tar.gz 下载。文件太多或太大时会拒绝并说明原因

**备份**
- 备份目标可以选 S3 兼容存储，包括阿里云 OSS 的 S3 接口。密钥加密保存，页面不回显
- 目录备份可以只上传有变化的文件。数据库备份仍是全量
- PostgreSQL 实例可以作为备份源：用 pg_dump 逻辑备份成压缩的 SQL 文件，纳入备份历史与下载（粒度与 MySQL 相同；目前支持本机 TCP 连接的实例，需要 PostgreSQL 14 及以上）

**监控**
- 可以给 CPU、内存、磁盘使用率和负载设告警。告警只在面板里提示
- 管理员可以在进程列表里结束或强制结束进程

**证书**
- 面板证书可以用 DNS-01 申请，并复用网站管理里已有的 DNS 凭据。通配符只能走 DNS-01

**容器与部署**
- 镜像页可以在本机按目录里的 Dockerfile 构建，并看到构建日志。不推送到仓库
- 一键部署提供内置应用目录（模板随面板版本发布，不访问远端商店）：首批 8 个应用/框架——WordPress、Cloudreve、Halo、Typecho、Alist、Gitea、Wiki.js、Nextcloud。选择模板后填写安装目录、访问端口、域名等即可一键部署；填写域名时自动在网站管理创建反向代理站点（已有覆盖该域名的有效证书时自动开启 HTTPS）；需要数据库的应用（WordPress、Typecho、Nextcloud）复用已装 MySQL / MariaDB 自动建库建用户；部署结果中一次性显示数据库连接信息与管理员凭证（Nextcloud），不保存、不回显
- 已部署应用列表实时显示状态，管理员可启动 / 停止 / 重启、查看日志、移除应用（默认保留安装目录与数据库；可选同时删除安装目录与应用创建的数据库、用户；自动创建的站点随移除清理）
- 可以接管本机已有的 Kubernetes 集群：查看命名空间、工作负载、Pod 和 Pod 日志，管理员可以改副本、滚动重启、删除 Pod

**修复**
- 修复表格悬停时底色半透明导致右侧固定操作列下方文字透出、与按钮重叠的问题（站点列表等）

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.8.0
```

### 升级注意

- 新增迁移 029 到 035：PostgreSQL 实例、告警规则、回收站清理设置、备份目标、Kubernetes 凭据、PostgreSQL 环境任务、一键部署应用登记表（quick_deploy_app）。首次启动自动执行
- 配置文件新增 `cron.pg_dump_bin`（缺省 `pg_dump`，也可用环境变量 `DOUGONG_PG_DUMP_BIN` 指定）；PostgreSQL 备份需要本机已安装 `pg_dump`（14 及以上）
- 一键部署的应用容器通过 `host.docker.internal` 连接宿主机上的 MySQL / MariaDB（需要该实例已安装、可达且已配置登录信息）；不再提供旧的演示模板（请求回显 / 静态页面 / 文字回显）
- 无其它配置变更；升级会自动重启一次面板服务
- 本版本于 2026-12-19 重新发布：先后并入「界面语言（英文）」「PostgreSQL 备份」「三套配色主题可切换（默认靛蓝）」「外观与语言接口」「表格悬停透底修复」「一键部署应用目录（内置 8 个应用/框架模板，自动建站反代、复用已装 MySQL/MariaDB 自动建库、已部署应用管理；新增迁移 035）」与「界面与主题调整（顶栏明暗/语言图标按钮、设置页文案精简、语言设置合并为一张卡、木构/靛蓝暗色配色重做）」；此前下载的 v0.8.0 安装包不含这些内容，重新下载安装即可，安装与升级步骤不变
- 本版本包含 v0.7.6 的全部内容
- 从源码自行构建需要 Go 1.26.12 及以上（以 `backend/go.mod` 为准）
- 发布包附带 Sigstore 签名（`*.sigstore.json`）。签名需手动校验（安装脚本只做 sha256 校验）：
  ```bash
  cosign verify-blob sha256sums.txt --bundle sha256sums.txt.sigstore.json \
    --certificate-identity "https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/v0.8.0" \
    --certificate-oidc-issuer "https://token.actions.githubusercontent.com"
  ```

## v0.7.6 - 2026-12-15

补上用 MongoDB Compass 连接的说明。mongo-express 仍然保留。

### 变更内容

**数据库**
- MongoDB 实例页增加「用 MongoDB Compass 连接」：给出可复制的 SSH 隧道命令和 Compass 地址。本机端口固定 27018，数据库端口不需要对公网开放
- 密码不出现在命令或地址里。认证库是 admin
- 套接字实例不生成隧道命令，说明改用本页或 mongo-express
- 浏览器里的管理方式不变：继续用实例页，或到数据库工具打开 mongo-express

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.7.6
```

### 升级注意

- 没有新的数据库迁移
- 无配置变更；升级会自动重启一次面板服务
- 本版本包含 v0.7.5 的全部内容
- 从源码自行构建需要 Go 1.26.12 及以上（以 `backend/go.mod` 为准）
- 发布包附带 Sigstore 签名（`*.sigstore.json`）。签名需手动校验（安装脚本只做 sha256 校验）：
  ```bash
  cosign verify-blob sha256sums.txt --bundle sha256sums.txt.sigstore.json \
    --certificate-identity "https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/v0.7.6" \
    --certificate-oidc-issuer "https://token.actions.githubusercontent.com"
  ```

## v0.7.5 - 2026-12-15

体验修整版本：计划任务可以按时间来填，监控概览可以加自己的卡片，并修了几处实测问题。

### 变更内容

**计划任务**
- 表达式下面显示人话（例如「每天 4 点 10 分」）。任务列表、系统预置任务和新建预览都会显示
- 新建和编辑可以「按时间选择」：每天、每小时、每周、每月、每隔若干分钟；也可以继续手填五段式。新建默认每天 4 点 0 分
- 数字 7 只在「周」里表示周日。小时里的 7 是 7 点

**监控概览**
- 「自定义」对话框不再铺满屏幕。底部那句自动保存说明已去掉；改完仍按账号自动保存
- 可以添加说明卡（标题和一段文字，最多 8 张）和快捷入口（从已有页面里选一个，钉在概览上）
- 说明卡和快捷入口与原来的四张卡排在一起，可以排序、隐藏或删除。四张系统卡不能删除

**网站**
- 新建站点弹窗右上角的关闭按钮可以关掉弹窗，并清空已填内容

**加载指示**
- 「包与扩展」初次打开时，等待圈不再变回半弧

**证书**
- 已经安装到面板的网站证书，续期或替换成功后，面板会改用新的证书材料。若当时已经换成别的证书，或已经解除面板证书，则不改动

**依赖**
- 升级 go-jose 到 4.1.6、golang.org/x/net 到 0.64.0，避开发布检查里拦住的已知问题

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.7.5
```

### 升级注意

- 没有新的数据库迁移。已保存的概览布局继续有效
- 概览布局内容上限从 4KB 调整到 16KB，用来放下说明卡正文
- 无其它配置变更；升级会自动重启一次面板服务
- 本版本包含 v0.7.4 的全部内容
- 从源码自行构建需要 Go 1.26.12 及以上（以 `backend/go.mod` 为准）
- 发布包附带 Sigstore 签名（`*.sigstore.json`）。签名需手动校验（安装脚本只做 sha256 校验）：
  ```bash
  cosign verify-blob sha256sums.txt --bundle sha256sums.txt.sigstore.json \
    --certificate-identity "https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/v0.7.5" \
    --certificate-oidc-issuer "https://token.actions.githubusercontent.com"
  ```

## v0.7.4 - 2026-12-11

体验修整版本：加载指示统一、环境详情加载占位，以及监控概览重排版与概览自定义（用户实测反馈）。

### 变更内容

**面板**
- 加载指示统一为「整环 + 固定缺口」的经典旋转形态：原先的弧长伸缩动画在截图中总像半弧；系统开启「减少动态效果」时转圈仍保持旋转
- 环境详情页在数据加载期间显示完整高度的占位区，加载转圈不再被折叠的容器裁成半弧

**监控概览**
- 重排版：实时快照大卡拆为「算力」（CPU、内存、负载）与「存储与网络」（磁盘、IO、网卡明细）两张等宽卡，与系统信息三栏并排（窄屏自动折叠）；TOP 进程列宽更紧凑
- TOP 进程条数可选（10/25/50 行），数据仍随快照同源刷新不新增请求
- 新增「自定义」：卡片显隐与拖拽排序（附上移/下移按钮，键盘与触屏可用）、统计条模块入口（网站/数据库/容器/项目/环境）显隐——布局按账号记忆，admin 与 readonly 各自保存自己的视图；入口隐藏只影响概览展示，不改变模块权限

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.7.4
```

### 升级注意

- 新增一张用户偏好表（迁移 028，首次启动自动创建，按账号存概览布局）；既有表结构与数据不变
- 无其它配置变更；升级会自动重启一次面板服务
- 本版本包含 v0.7.3 的全部内容
- 从源码自行构建需要 Go 1.26.12 及以上（以 `backend/go.mod` 为准）
- 发布包附带 Sigstore 签名（`*.sigstore.json`）。签名需手动校验（安装脚本只做 sha256 校验）：
  ```bash
  cosign verify-blob sha256sums.txt --bundle sha256sums.txt.sigstore.json \
    --certificate-identity "https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/v0.7.4" \
    --certificate-oidc-issuer "https://token.actions.githubusercontent.com"
  ```

## v0.7.3 - 2026-12-10

界面修整版本：关于页版式调整与内容充实（v0.7.2 上线后用户反馈）。

### 变更内容

**面板**
- 关于页内容整体居中，宽屏下不再贴在左侧
- 页面顶部新增品牌行：面板图标、产品名与定位口号移出卡片单独成行
- 项目卡新增「版本历史」「参与贡献」两个入口，并列出技术栈（Go、Vue 3、Naive UI、SQLite）
- 界面字体子集随新增文案重建（首屏约 302 KB）

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.7.3
```

### 升级注意

- 无数据库迁移、无配置变更；升级会自动重启一次面板服务
- 本版本包含 v0.7.2 的全部内容
- 从源码自行构建需要 Go 1.26.12 及以上（以 `backend/go.mod` 为准）
- 发布包附带 Sigstore 签名（`*.sigstore.json`）。签名需手动校验（安装脚本只做 sha256 校验）：
  ```bash
  cosign verify-blob sha256sums.txt --bundle sha256sums.txt.sigstore.json \
    --certificate-identity "https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/v0.7.3" \
    --certificate-oidc-issuer "https://token.actions.githubusercontent.com"
  ```

## v0.7.2 - 2026-12-10

体验修整版本：环境管理的设置与包版本选择输入体验、关于页充实，以及一项加载动画修复（v0.7.1 上线实测反馈）。

### 变更内容

**环境管理**
- 常用设置里带单位的大小类字段（PHP 的内存上限、上传文件上限、POST 上限，Nginx 的上传大小限制，Redis 的内存上限）改为只填数字：MB 单位固定显示在输入框外，保存时自动补上单位，打开设置时也不再显示单位。填 0（不限制）、-1 或 1G、512k 这类特殊写法时自动回到原来的文本框，行为不变
- 「查看可用版本」和「其他版本」的版本列表改为稳定版在前、测试版（预发布）在后，下拉分成两组
- PHP 扩展清单为空时的提示改为说明文字：已加载扩展（php -m）是 PHP 自带组件、不能单独卸载；清单列出的是可管理的扩展包，没装过扩展包时这里就是空的

**面板**
- 关于页改为三卡布局：版本信息、运行环境（Go 版本、操作系统、架构、已运行时长）、项目（定位说明与开源地址、问题反馈入口）
- 修复：系统开启「减少动态效果」时，加载转圈被全局动效兜底冻结成一段静止的弧线；现在加载指示保持旋转，其余动效仍跟随系统设置

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.7.2
```

### 升级注意

- 无数据库迁移、无配置变更；升级会自动重启一次面板服务
- 本版本包含 v0.7.1 的全部内容；从更早版本直接升级的服务器请一并阅读 v0.7.1 的升级注意事项（迁移 027、Linux 才显示「包与扩展」页签等）
- 从源码自行构建需要 Go 1.26.12 及以上（以 `backend/go.mod` 为准）
- 发布包附带 Sigstore 签名（`*.sigstore.json`）。签名需手动校验（安装脚本只做 sha256 校验）：
  ```bash
  cosign verify-blob sha256sums.txt --bundle sha256sums.txt.sigstore.json \
    --certificate-identity "https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/v0.7.2" \
    --certificate-oidc-issuer "https://token.actions.githubusercontent.com"
  ```

## v0.7.1 - 2026-12-10

功能版本：环境管理新增「包与扩展」（PHP 扩展、pip 包、npm / bun / pnpm 全局包的查看、安装、升级、卸载与指定版本），界面整体换为控制室主题并自带字体，以及三项修复。

### 变更内容

**环境管理：包与扩展**
- PHP-FPM、Python、Node.js 的环境设置页新增「包与扩展」页签：查看已安装的 PHP 扩展包、pip 包与全局 npm 包，可按包名筛选；Node.js 同时装有多个包管理器（npm / bun / pnpm）时用页签切换
- 安装包：输入包名时即时校验命名规则；可点「查看可用版本」从列表里选一个版本安装（不选则装最新版）
- 已安装的包可以点「其他版本」切换到指定版本（选比当前旧的版本时会提示）
- 升级与卸载：单包操作前需确认；勾选多个包可批量卸载（一次最多 20 个，逐个执行，中途失败会停下并写明哪些没处理）
- Node.js 没装 bun / pnpm 时，可在页签里点「安装」由面板经 npm 代为安装；装完会提示它的命令目录需要自行加入 PATH（面板不改动 shell 配置）
- PHP 扩展页签附「已加载扩展（php -m）」参考清单；扩展的安装、升级、卸载完成后提示重启 PHP-FPM 才生效，不会自动重启
- 面板自身依赖的包（PM2、mongo-express、npm、phpMyAdmin 所需的 PHP 扩展、pip 等）卸载前会弹窗加重警示，并且只在面板实际用到时才提示；警示不强制拦截
- 在受发行版保护的系统 Python（PEP 668）上安装时，面板以系统级方式安装，并在弹窗与任务输出里如实注明
- 以上操作都是后台任务：任务抽屉新增「包任务」页签，可查看列表、详情与运行日志；只读用户可以查看，但不能操作

**界面**
- 整体主题重做为「控制室」风格（深色优先，跟随系统的明暗设置）：重新定义底色、文字与状态色，朱红只用于导航选中项，界面里的数字使用等宽字形
- 环境卡片的版本行与「有新版本可升」标记不再重叠；环境设置页头部不再过亮
- 侧栏图标订正：服务管理改用电源图标，数据库改用数据库图标；键盘操作时的焦点环在全站统一
- 面板自带界面字体（中文思源黑体、英文与数字 Roboto），观感不再取决于访问设备装了什么字体；按界面用字裁剪，其余汉字在出现时按需加载
- 日志、终端、配置等处的等宽字体统一，并且不带连字（`!=`、`=>` 不会被合成一个符号）；Windows 11 上终端字体随之变为 Cascadia Mono
- 深色模式下打开页面不再先闪一下白底

**修复**
- 面板重启后，处于「等待中」的环境任务不会再永久占住对应环境、导致之后无法再发起操作
- 配置文件里的 npm 镜像源（`tools.npm_registry`）此前对环境管理中的 npm 安装不生效，现已生效
- Ubuntu / Debian 上随 PHP-FPM 安装的数据库扩展包由 php-mysqli 改为 php-mysql（官方源里没有前者，这一步此前一直没装上）

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.7.1
```

### 升级注意

- 新增一张数据表（包任务记录，迁移 027），首次启动时自动创建；既有表结构不变
- 「包与扩展」页签只在 Linux 上显示；其它系统上不显示（相关接口如实返回不支持）
- 包的安装与升级会访问 pip / npm 的软件源（npm 使用配置文件里的镜像源）。这是用户主动发起的操作；面板其余功能不联网上报
- 通过「包与扩展」卸载 npm、pip 这类包管理器自身只会有警示、不会被拦截。卸掉 npm 后，Node.js 页签会自动改用仍然存在的 bun / pnpm；想找回 npm 需重新安装 Node.js
- 发布包体积比上一版增加约 1.1 MB（自带字体）
- 从源码自行构建需要 Go 1.26.12 及以上（以 `backend/go.mod` 为准）
- 发布包附带 Sigstore 签名（`*.sigstore.json`）。签名需手动校验（安装脚本只做 sha256 校验）：
  ```bash
  cosign verify-blob sha256sums.txt --bundle sha256sums.txt.sigstore.json \
    --certificate-identity "https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/v0.7.1" \
    --certificate-oidc-issuer "https://token.actions.githubusercontent.com"
  sha256sum -c sha256sums.txt --ignore-missing
  ```

## v0.7.0 - 2026-12-01

功能版本：站点删除与管理（含多配置块站点按块操作）、备份增强、容器内终端、防火墙管理、服务日志、应用健康检查、访问频次管控、面板更换域名后的证书自救，以及一批界面文案与视觉改版。

### 变更内容

**网站管理**
- 面板创建的站点可以删除：删除前预检影响（将解除哪些证书部署、网站根目录能否进回收站），需输入站点域名确认；可选把网站根目录一起移入文件管理的回收站，之后可在回收站还原
- 存量导入的站点提供「移出管理」，之后可在列表上方的「已移出的站点」里随时重新纳入
- 新增 nginx 配置加载目录检测：面板选择写入目录前先识别 nginx 实际加载了哪些目录；定制的 nginx.conf 下，新建站点会写入已被加载的目录，不再出现「写入成功但永不生效」
- 站点详情新增「安全响应头」开关（HSTS、X-Content-Type-Options、X-Frame-Options、Referrer-Policy 一组预设，默认关，仅 HTTPS 站点）
- 站点列表新增「来源」列（面板创建 / 存量导入 / 旧版建站）与「是否被 nginx 加载」标记；证书列表不再出现数据库工具落地块产生的重复记录
- 多配置块（server 块）站点的详情抽屉顶部新增「server 块」清单：显示每一块的标识、监听端口、启停状态与证书引用，点击即可切换查看
- 顶部启停开关、站点信息编辑、反向代理、安全响应头、源码编辑与日志改为作用于**当前选中的块**（此前固定作用于第一块）；80 与 443 两块的站点现在可以分别管理
- 站点列表展开的块清单可直接点击某一块打开详情

**备份**
- 备份任务支持启用 / 停用（停用后不按时自动备份，手动备份不受影响）；编辑备份任务时自动带回原定义，不再需要重选备份源与目标；只读用户可查看任务完整定义
- MongoDB 实例可作为备份源（mongodump 归档，纳入备份历史与下载；本机套接字方式的实例暂不支持；还原不在本版）

**终端与文件管理**
- 容器页为运行中的容器新增「终端」入口：在浏览器里直接操作容器命令行（仅管理员；与主机终端共用并发上限、空闲时限与登录失效联动；自动探测 bash / sh；容器停止、重启或删除时如实提示断开原因）
- 终端空闲临近断开时在终端上方提示并逐秒倒计时，按任意键或点「继续使用」即可继续
- 终端粘贴大段文本（超过 30 行或 4096 字符，可配置）前先弹确认；只有点击「继续粘贴」才会粘贴；超过 16 KB 的粘贴自动分帧发送，不再因超长被断开
- 文件管理：目录的「权限」操作可勾选「应用到目录内全部内容」（默认关、需二次确认、单次上限 5 万条目，部分失败逐条列出）；回收站新增「来源」列

**面板设置与安全**
- 设置页可修改会话时长（1 分钟 ~ 30 天，重启生效；同时显示当前生效值与待生效值；调小后重启，超出新时长的登录即失效）
- 新增接口访问频次管控：默认每个来源地址每分钟 600 次，登录等认证入口每分钟 20 次（配置文件可调）；超限返回 429 与等待秒数；不计入登录锁定
- 新增可信代理配置（默认只信任本机回环地址，`DOUGONG_TRUSTED_PROXIES` 可覆盖）：未登记的代理转发的来源地址不再被采信
- 安全入口重新生成 / 开启 / 关闭后，数据库工具自动跟随，不再需要卸载重装（旧装机升级后首次启动自动迁移）
- 数据库实例改密后，已部署的数据库工具打开时自动换用新的登录信息（mongo-express 立即生效）
- 面板更换绑定域名后，设置页与证书页会明确提示「证书属于旧域名，需要为新域名单独申请」，并提供「为当前域名申请」（直接替换旧证书，不再被「已有有效证书」拦截）；与当前域名不符的证书不再继续自动续期
- 网站管理里已有的有效证书可以「安装到面板」（证书页行操作，或设置页「安装已有证书」），面板证书也可以「解除」（解除后面板改为明文 HTTP，证书记录本身保留）；证书页顶部新增「面板访问证书」卡片，证书行标注「已安装到面板」
- HTTPS 模式的修改（含安装 / 解除面板证书）在重启面板服务后生效：待重启期间设置页与证书页常驻提示，并显示当前实际按哪种模式在服务
- 新增两条紧急救援命令：`dougong https-off`（强制关闭面板 HTTPS）、`dougong cert-detach`（解除面板证书），交互式管理菜单同步新增两项；`dougong info` 新增「实际监听」一行，现场探测面板端口实际是 HTTPS 还是明文，以及正在使用的证书域名与有效期

**运维观测与应用**
- 监控页按网卡分别展示收发速率；网络合计只统计物理网卡
- 服务管理详情新增「日志」页签：查看任意服务最近 200 / 500 / 1000 行运行日志，支持实时跟随；面板托管应用的运行日志仅管理员可看
- 环境管理：已装环境显示「有新版本可升」；停止 / 重启 / 升级 / 切换版本均需二次确认，切换时写明目标版本比当前新 / 旧（降级数据库时提示先备份）
- 环境配置保存后如实回报生效结果：重载或重启失败不再误报成功，页面提供「重启服务」与「稍后处理」；保存 Docker 配置前强提醒（会自动重启 Docker，运行中的容器会中断）；超过 1 MB 的配置文件不再在面板中打开；只读角色的配置输入置为不可编辑
- 应用管理：新增健康检查（本机 HTTP 地址、检查间隔、期望状态码；列表显示健康 / 异常 / 未知；只检查不自动重启）
- 防火墙：firewalld 新增「服务规则」「IP 黑白名单」「区域」三个页签；ufw 支持 IP 黑白名单；涉及面板自身端口、无法确认访问地址或切到不放行面板端口的区域时，额外要求二次确认

**账户与审计**
- 新建用户时用户名输入框移开焦点即提示是否可用；在线会话来源地址悬停可看浏览器与设备信息；个人安全设置显示动态码绑定时间
- 审计日志全部动作码均有中文释义，「动作」筛选支持搜索与直接输入

**修复**
- 主机未安装 crontab 时计划任务页不再报内部错误（显示空态）
- 环境管理与应用管理的服务操作此前不检查 systemd 执行结果，失败也回成功——已修
- 开发代理缺少 `/app` 前缀导致应用管理接口在开发模式下 404——已修
- 数据库工具的自动落地块改写入「已被 nginx 加载且可写」的目录；目录未被加载时如实提示
- 面板更换域名后无法为新域名申请证书、也无法解除旧域名证书（报「该站点未部署此证书」）——已修

**界面**
- 全站用户可见文案改为口语表达（去除「凭据」「通道未装配」等内部术语），后端错误消息同步
- 品牌主题改版（借鉴 Material 的色调、形状与运动令牌，亮暗各一套）

**工程化**
- CI 新增漏洞扫描（govulncheck + npm audit）、禁止 shell 字符串拼接执行外部命令的检查、GitHub Actions 集成测试、Playwright 冒烟（独立 `e2e/` 包）
- 发布件经 Sigstore 无密钥签名（`.sigstore.json` 随 Release 发布），新增 CONTRIBUTING.md
- 已知第三方依赖漏洞清零（x/net、go-jose、gorilla/websocket、lego 升级）

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.7.0
```

### 升级注意

- 数据库迁移 021 ~ 026 自动执行（备份任务启停列、应用健康检查配置、站点移出管理登记表、数据库工具登录信息同步时间、回收站来源）；升级后备份任务全部保持启用
- **监控网络合计口径变更**：只统计物理网卡，不再计入回环与虚拟接口，升级后合计数值通常低于旧版；趋势缓冲随面板重启清零，不出现新旧口径混合
- 应用日志接口路径由 `/app/log` 改为 `/app/log/tail`，恢复码剩余数量接口改为 `/auth/recovery-codes/count`：前后端需同版本发布
- 升级后首次启动会对已安装的数据库工具执行一次访问配置迁移（nginx 配置产生一次受管变更）；MongoDB 备份需要 MongoDB Database Tools 100.3 及以上
- 配置文件新增 `ratelimit.*` 与 `trusted_proxies` 键（缺省即默认值）；会话时长、访问频次上限、可信代理修改后需重启面板生效
- 从源码自行构建需要 Go 1.26.11 及以上（以 `backend/go.mod` 为准）
- 本版发布包首次附带 Sigstore 签名（`*.sigstore.json`）。签名需手动校验（安装脚本只做 sha256 校验）：
  ```bash
  cosign verify-blob sha256sums.txt --bundle sha256sums.txt.sigstore.json \
    --certificate-identity "https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/v0.7.0" \
    --certificate-oidc-issuer "https://token.actions.githubusercontent.com"
  sha256sum -c sha256sums.txt --ignore-missing
  ```
  说明见 README「校验发布包」
- 本版本于 2026-12-01 两次重新发布：第一次并入「多配置块站点按块操作」（见「网站管理」末三条），第二次并入「面板更换域名后的证书自救」（见「面板设置与安全」后四条与「修复」末条）；此前下载的 v0.7.0 安装包不含这些内容，重新下载安装即可，安装与升级步骤不变。第二次并入的增量没有数据库迁移
- HTTPS 模式的修改（含「安装到面板」「解除面板证书」）需重启面板服务后才改变实际监听形态；`dougong https-off` / `dougong cert-detach` 在 systemd 下默认询问后自动重启面板服务（`--yes` 跳过询问、`--no-restart` 只改配置）

## v0.6.11 - 2026-11-30

安全修复：关闭安全入口路径后，已安装的数据库工具可能被未登录的访客直接访问。

### 变更内容

**安全修复：关闭安全入口后，工具的访问校验可能被绕过**
- 触发条件：安装 phpMyAdmin / mongo-express 时安全入口路径处于开启状态，之后又把它关闭（在面板设置里关闭，或执行 `dougong entrypath off`）。此时工具的访问校验请求仍带着旧的入口前缀，面板对这条地址回了 200 的页面首页，nginx 据此认为访客已登录——mongo-express 可以在没有面板会话的情况下直接打开（它的登录验证由 nginx 在服务端代为注入）
- 修复：安全入口关闭后，带入口前缀的内部校验地址一律返回 404。升级即生效，不需要重装工具
- 不受影响的部署：从未开启过安全入口路径，或开启后一直没有关闭。重新生成入口路径的情形原本就会拒绝访问（工具报 500），不存在绕过

**安全加固：发布件改用 Go 1.26.11 构建**
- 此前的发布件与 CI 使用 Go 1.26.0，其标准库带有多个已知漏洞（govulncheck 实跑：代码可达的漏洞 35 个，绝大多数来自标准库）
- 构建工具链升到 1.26.11 后，代码可达的漏洞降为 8 个；余下的都在第三方依赖里，将在后续版本处理
- 对使用无影响：没有接口、数据或行为变化

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.6.11
```

### 升级注意

- 无数据库迁移；不影响从未开启安全入口路径的部署
- 从源码自行构建需要 Go 1.26.11 及以上（以 `backend/go.mod` 为准）
- 受影响的部署升级后，工具访问会从「可被绕过」变为拒绝（打开报 500）。这是预期的安全行为：需要继续使用工具的，请在安全入口处于想要的状态下重新安装工具（数据库数据不受影响）。工具配置自动跟随安全入口变更的能力将在后续版本提供

## v0.6.10 - 2026-11-30

修复：面板升级后 phpMyAdmin 再次报 403 的问题——程序目录迁出面板数据目录，不再依赖手工放宽权限。

### 变更内容

**修复：升级或重装后 phpMyAdmin 报 403（目录权限冲突）**
- phpMyAdmin 的程序文件此前放在面板数据目录里，而数据目录按设计只有 root 能进（安装脚本每次运行都会把它收紧为 0700），网页服务器进程（nginx / PHP-FPM 以普通用户身份运行）读不到这些文件，于是返回 403；此前只能手工放宽数据目录权限，但每次升级都会被重置
- 现在 phpMyAdmin 的程序目录改放到 `/var/www/dougong-tools/phpmyadmin`，网页服务器可以直接读取；密码、密钥等敏感文件仍留在数据目录里不动，数据目录继续保持 0700
- 安装时显式设置程序目录的权限（目录 755、文件 644），不再受运行环境 umask 影响
- 顺带修复「The $cfg['TempDir'] is not accessible」警告：phpMyAdmin 的临时目录此前对 PHP 进程不可写
- 对旧版本装好的 phpMyAdmin：「升级」会提示先卸载再重装（程序目录位置变了）；「卸载」会正确清理旧位置的文件

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.6.10
```

### 升级注意

- 无数据库迁移；mongo-express 不受影响
- **已装 phpMyAdmin 的服务器：升级后请卸载再重新安装一次 phpMyAdmin**（数据库数据不受影响），程序目录才会落到新位置
- 之前如果为了 phpMyAdmin 手工放宽过面板数据目录权限，重装后不再需要——安装脚本会自动把数据目录收紧回 0700，且 phpMyAdmin 不会再受影响

## v0.6.9 - 2026-11-29

修复：面板启用 HTTPS 时工具访问全链路的三处问题——phpMyAdmin 配置文件生成语法错误（500 之前的「配置读取失败」）、gating 回环调用 500、mongo-express 只监听 IPv6 回环 502（上一版 2087 修复的收尾）。

### 变更内容

**修复：phpMyAdmin 配置文件生成语法错误（「Failed to read configuration file!」）**
- 面板生成的 phpMyAdmin 配置里，重认证跳转地址的表达式把结构性闭合引号也转义了，生成的 PHP 字符串永不闭合、吞掉下一行——phpMyAdmin 报配置读取失败（该文件只在装完工具后第一次真正打开时才被 PHP 加载，所以此前一直没暴露）
- 已修正生成逻辑，并加静态配平回归锁；升级后需重装一次 phpMyAdmin（或按 Release 附带说明改一行）

**修复：phpMyAdmin 登录后一切点击报「error (rejected)」/ 配置文件语法错误（signon 回调两处）**
- phpMyAdmin 的 signon 机制要求配置里的回调脚本定义 `get_login_credentials()` 函数（并在登录时调用它拿凭据）；面板生成的回调脚本缺这个函数，phpMyAdmin 一调用就 fatal，呈现只有「Error」两个字的页面
- 回调脚本已按 phpMyAdmin 契约重写：登录请求（带令牌）验签通过后把数据库凭据持久化进 PHP 会话；后续不带令牌的 AJAX 请求直接读会话凭据——否则 phpMyAdmin 会把 AJAX 当成未登录、302 跳回面板重认证（跨源），前端 fetch 被拦，表现为「Error in processing request / error (rejected)」
- TLS 面板下回调同样跳过回环证书校验

**修复：HTTPS 面板下工具 gating 回环调用 500**
- 上一版让工具落地块加上了 2087 HTTPS 监听，但面板内部的会话校验子请求（gating）与 phpMyAdmin 重认证回调仍按明文 `http://127.0.0.1:端口` 发往面板——面板是 HTTPS 监听时，Go 会对该请求回 400（"Client sent an HTTP request to an HTTPS server"），nginx 转成 500 给浏览器
- 现在这两类内部调用跟随面板 TLS 状态自动走 https：gating 子请求带 `proxy_ssl_verify off`（仅回环目标；安全仍由本机回环 + 内部秘密头 + 会话校验三层承载），signon 回调的 curl 同步豁免证书校验
- 用 IP 明文访问面板的部署行为完全不变

**修复：mongo-express 只监听 IPv6 回环导致 502**
- mongo-express 1.0.0 **不支持用环境变量设置监听地址**（实测其 config.default.js 只有 BASEURL/COOKIESECRET/SESSIONSECRET/SSL/GRIDFS 等变量的 env 读取），服务回落默认 `localhost`——新版 Node 把 localhost 解析到 IPv6 的 `::1`，只监听 IPv6 回环，nginx 按 IPv4 转发连不上（502）
- 现在安装/升级 mongo-express 时会在包目录生成 `config.js` 覆盖文件，把监听地址钉死在 127.0.0.1 回环（升级会自动重写，无需手工处理）

**升级注意**：已经装了工具且面板开 HTTPS 的服务器，升级后需要**卸载重装**一次两个工具（或按 release 附带的手工补丁说明改两处文件），让 gating 配置重新生成为新形态；卸载重装不影响任何数据库数据。

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.6.9
```

## v0.6.8 - 2026-11-28

修复：数据库工具（phpMyAdmin / mongo-express）在域名经 Cloudflare 代理或面板启用 HTTPS 时进不去的问题。工具独立访问新增 HTTPS 端口 2087，与面板共用证书。

### 变更内容

**修复：两种常见部署形态下数据库工具无法访问**
- 域名走了 Cloudflare 橙云（代理）时，浏览器与服务器之间只经过 Cloudflare 的固定端口转发，面板自动创建的工具独立访问端口 18090 不在其列——经域名访问永远「连接被拒绝」。现版本工具落地块在面板启用 HTTPS 且有证书时自动增加 **HTTPS 监听端口 2087**（2087 在 Cloudflare 可转发端口列表内），访问地址变为 `https://域名:2087/dbtool/...`
- 面板启用 HTTPS 后，登录会话 Cookie 带 Secure 标记，浏览器不会把它发给 http:// 的 18090——即便防火墙放行也会被挡在登录门外。2087 与面板同为 https，会话校验正常
- 已装工具的面板升级后自动补齐：旧版本创建的纯 http 落地块会在安装/打开工具/绑定域名时自动刷新出 2087 监听，无需卸载重装
- 面板证书续期/更换后自动生效：落地块带证书指纹标记，证书变化即触发 nginx 重载
- 工具卡片与安装完成提示同步新地址与端口放行话术（HTTPS 形态提示放行 2087；用 IP 访问面板的形态仍走 http://IP:18090 不变）

**回答一个常见疑问**：Cloudflare「源站证书」（Origin CA）只被 Cloudflare 边缘信任，浏览器/Windows 不认是设计使然——它必须搭配橙云代理使用；若域名是灰云（仅 DNS）直连源站，浏览器访问 https 会报 `ERR_CERT_AUTHORITY_INVALID`。请保持域名橙云代理，或在面板设置里为域名签发 Let's Encrypt 证书。

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.6.8
```

### 升级注意

- 无数据库迁移；已安装的 phpMyAdmin / mongo-express 与其数据完全不受影响
- 升级后请**在防火墙/云安全组放行 TCP 2087**（用 IP 访问面板的形态放行 18090 即可），否则工具地址会连接超时
- 域名在 Cloudflare 代理（橙云）下工具地址为 `https://域名:2087/...`；灰云直连时该地址要求面板有公信证书（Let's Encrypt），否则浏览器仍会提示证书告警


## v0.6.7 - 2026-11-28

改进：紧急救援 CLI 增加一键关闭两步验证；升级/安装后的访问地址话术按面板实际状态显示。

### 变更内容

**新增：紧急关闭两步验证（CLI）**
- 两步验证彻底丢失（换机后 passkey 出不来、动态码不可用、恢复码用尽）时，服务器终端执行 `dougong disable-2fa -username <用户名> -yes` 即可清除该用户的动态码、passkey 与恢复码，登录恢复为仅用户名+密码（全部清除、不可恢复，操作记入审计）
- 不带 `-yes` 只显示将要执行的内容，不会真的清除；终端输入 `dougong` 打开的管理菜单也新增了这一项（第 11 项，需输入 y 确认）

**安装/升级后的访问地址提示更准确**
- 安装/升级完成后的地址提示现在会读取面板实际配置：已经初始化的面板不再显示「完成初始化向导」，改为「面板已就绪」
- 已绑定域名的面板只显示域名地址（并注明仅此地址可访问，IP 直连已被拦截）；未绑定域名仍显示本机 IP 地址列表
- `dougong status` 与面板启动日志同步同一套地址结论

**登录页：恢复码回归「恢复手段」定位**
- 恢复码从登录方式分段条中移出：方式条只有「密码 / passkey」，方式区底部提供安静的入口「登录遇到问题？用恢复码登录」，点击后进入独立的恢复码登录页（随时可返回密码登录）

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.6.7
```

### 升级注意

- 无数据库迁移，登录接口与既有因子（passkey/动态码/恢复码）全部保留
- 「紧急关闭两步验证」作用于单个用户且需显式确认，正常情况下不需要也不会触发；它不吊销该用户已登录的会话

## v0.6.6 - 2026-11-28

改进：登录页按登录方式分段切换。

### 变更内容

**登录页改版**
- 登录方式改为页内分段切换：密码 / passkey / 恢复码三段，点哪段就用哪种方式，同屏只显示当前方式的表单
- 用户名放在最上面，三种方式共用，切换方式不用重填
- passkey 从按钮下的小链接升级为带指纹图标的大按钮；没填用户名时点击会先提示，并帮你把光标移到用户名框
- 恢复码段独立成表单（之前切到恢复码时密码框还留在页面上，容易看混）
- 密码登录后需要 passkey 验证的那一步，新增「返回重新登录」，不想继续可以退回重来
- 浏览器不支持 passkey 时，分段条里不会出现 passkey 段

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.6.6
```

### 升级注意

- 纯登录页界面调整，无数据库迁移；登录接口与流程不变，已注册的 passkey、恢复码、动态码登录都不受影响

## v0.6.5 - 2026-11-27

修复：passkey 登录提示「passkey 验证失败，请重试或用密码登录」——注册时漏存认证器标志位。

### 变更内容

**修复：passkey 登录被拒（BackupEligible 标志不一致）**
- v0.6.3/v0.6.4 注册 passkey 时只保存了 ID、公钥和签名计数，漏存认证器上报的标志位（flags，其中 BackupEligible 表示「这个 passkey 会不会同步备份」）。登录校验时服务端按「不会同步」处理，而手机、密码管理器里的 passkey 大多会同步，两边对不上就被当成异常拒绝（服务日志：Backup Eligible flag inconsistency detected during login validation）
- 现在注册即保存标志位，每次 passkey 登录成功后随之更新

**升级前注册的 passkey 自动补全，不用重新注册**
- 老数据缺这一项：首次登录若因此被拒，会按本次认证器上报的值补一次并存下来，之后按正常规则校验
- 已存过标志位、两边仍对不上的照旧拒绝（换了认证器、passkey 被复制属于真异常）

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.6.5
```

### 升级注意

- 本版包含数据库迁移 020（给 passkey 表补一列 flags，默认 0），升级自动执行，不动现有数据；稳妥起见升级前备份 /var/lib/dougong
- 升级后直接用原来的 passkey 登录即可，无需重新注册；若仍提示验证失败，请把 `journalctl -u dougong | grep -i webauthn` 的输出发来

## v0.6.4 - 2026-11-27

修复：经 Cloudflare 等反向代理使用 passkey 时验证失败。

### 变更内容

**修复：反代/CDN 后 passkey 验证失败（AUTH_015）**
- 浏览器 WebAuthn 的 origin 带非默认端口（如 :2083），而反向代理/CDN 转发给源站的 Origin 头可能被归一化或去掉端口，服务端此前只接受单一 origin，校验不通过。现在允许同主机的多种 origin 形态（带/不带端口、http/https），经 Cloudflare 橙云可正常使用 passkey
- 服务端现在会把 WebAuthn 校验失败的真实原因写入日志（journalctl 可见），便于排查

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.6.4
```

### 升级注意

- 仅修复 passkey 的 origin 校验，无数据库迁移；若之前已注册 passkey，升级后直接重试登录即可，无需重新注册

## v0.6.3 - 2026-11-27

登录安全适配：支持 passkey（无密码登录 + 密码后第二因素）、一次性恢复码、新设备识别。

### 变更内容

**新增：passkey（WebAuthn）登录**
- 个人安全设置里可以「添加 passkey」（用本机指纹/面部/安全密钥注册）；注册后可在登录页点「使用 passkey 登录」免密码进入
- 也可把 passkey 当作第二因素：输入密码后，若账户没有动态码（TOTP）但有 passkey，会要求再用 passkey 确认一次
- passkey 需要 HTTPS 或 localhost 安全上下文；用 IP 直连时面板会提示改用 HTTPS 域名

**新增：恢复码**
- 个人安全设置里可生成 10 个一次性恢复码（明文只显示一次，请妥善保存）；passkey 或动态码丢失时，登录页可「用恢复码登录」，每个码只能用一次
- 重新生成会使旧码全部作废

**新增：新设备识别**
- 登录成功后若来自新设备（浏览器指纹首次出现），会话带 newDevice 标记并记入审计，便于发现异常登录

**其它**
- 登录页在浏览器不支持 passkey 时自动隐藏相关按钮

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.6.3
```

### 升级注意

- 本版包含数据库迁移 019（新增 passkey/恢复码/设备三张表），升级自动执行，不动现有数据；稳妥起见升级前备份 /var/lib/dougong
- passkey 默认不启用，需用户在个人安全设置里主动添加；不添加则登录方式与之前完全一致
- 通过 IP 直连面板时无法使用 passkey（WebAuthn 要求域名或 localhost），请绑定域名并启用 HTTPS 后使用

## v0.6.2 - 2026-11-25

两处修复：检查更新一直报「版本源不可达」；绑定域名后不知道该怎么继续访问。

### 变更内容

**修复：检查更新可用**
- 此前版本源没有接线，点「检查更新」永远报「版本源不可达，可稍后手动重试」。现在接上了 GitHub 发布源，开启更新检查后点「检查更新」能拿到最新版本并提示是否有更新

**修复：绑定域名后给出访问链接**
- 绑定域名后 IP 直连会被拒绝（404），此前界面没有提示该怎么继续。现在绑定成功后显示醒目的「请改用域名访问」提示和可点链接，点一下即跳到域名地址
- 不自动跳转：避免域名还没解析/配好时把你锁在网页外；万一锁住，服务器上 `dougong unbind-domain` 可解绑恢复

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.6.2
```

### 升级注意

- 本版无数据库迁移、无配置变更
- 检查更新默认仍关闭（不会自动外呼），需在设置里开启后手动点击

## v0.6.1 - 2026-11-25

修复：导入证书后界面仍显示「自签证书 正在使用」。

### 变更内容

**修复：导入证书即启用**
- 此前导入证书只是把证书存起来，HTTPS 模式还停在原来的「自签」，界面谎报「自签证书 正在使用」（实际已在用你导入的证书），这时点「重新生成自签证书」还会把导入的证书覆盖掉
- 现在导入证书成功后自动切换到「上传证书」模式，界面「上传证书 正在使用」与实际一致，导入了就用上

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.6.1
```

### 升级注意

- 本版仅修复导入证书的模式切换，无数据库迁移、无配置变更
- 升级后重新导入一次证书（或导入新证书），即会正确显示「上传证书 正在使用」

## v0.6.0 - 2026-11-25

环境管理按宝塔的方式进到每个环境里改配置、换版本；面板 HTTPS 和证书收成一张卡；安装确认等提示改成直说结果。

### 变更内容

**环境管理：每个环境有独立设置页**
- 已安装的环境点「设置」（或点卡片）进入该环境：服务启停、常用配置、配置文件、版本切换
- nginx / Apache / PHP-FPM / MySQL / Redis / MongoDB 提供常用项表单；改配置文件时 nginx 会先校验，失败则回滚
- 可从仓库版本列表切换或升级到最新

**面板 HTTPS：设置和证书合成一张卡**
- 四种方式（关闭 / 自签 / 上传 / Let's Encrypt）选一个再操作，不再分两块互相绕
- 已导入的证书可以直接启用，不必再贴一遍；Let's Encrypt 已签发时点启用即可
- 导入证书后颁发者空白：CN 为空时改读组织名，旧证书打开时也会从文件补出来

**提示文案**
- 安装确认、域名绑定、安全入口等提示改成直接说会怎样、接下来做什么

**修复：新服务器首次安装 phpMyAdmin / mongo-express 失败**
- 自动落地块尚不存在时，被误判成读取失败导致装不上。现已按「文件不存在」继续自动建块

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.6.0
```

### 升级注意

- 无数据库迁移、无配置变更，升级后原有设置不变
- 升级后请刷新一次已打开的面板页面

## v0.5.1 - 2026-11-24

修复：HTTPS 设置里导入证书时，私钥粘贴进去报「证书解析失败或与私钥不配对」。

### 变更内容

**修复：私钥 PEM 导入失败**
- 私钥输入框此前是单行框，粘贴多行 PEM 时换行会被浏览器折成空格，私钥格式被破坏，导致导入失败。现在私钥和证书一样是多行文本域，粘贴多行 PEM 不再被破坏
- 私钥仍默认遮罩显示（旁边有「显示私钥 / 隐藏私钥」开关可临时核对），遮罩不再影响多行粘贴
- 后端解析前会对 PEM 容错整理：即便粘贴进来的格式带了多余空格、挤成一行，也会先整理成标准格式再解析；只整理空白，证书与私钥是否配对的校验照常严格

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.5.1
```

### 升级注意

- 本版仅修复证书导入，无数据库迁移、无配置变更，升级后原有设置不变
- 在 v0.5.0 及更早版本里，私钥框是单行的，多行 PEM 粘进去都会被折坏、无法导入；升级到本版后即可正常导入（如 Cloudflare Origin CA 证书）

## v0.5.0 - 2026-11-24

两处修复：一是侧栏切换页面时的体验——点了一个功能要等很久才有反应、有时干脆没反应；二是开启「安全入口路径」后面板在浏览器里打不开（一片空白）。

### 变更内容

**修复：侧栏切换页面有反馈、失败可恢复**
- 点击侧栏菜单项后，被点的项立即高亮；切换超过 200ms 还没完成时，顶栏显示「正在加载页面…」，完成或失败即消失
- 页面文件没下载下来时不再静默：网络原因会提示「页面没加载出来。请检查网络后再点一次」，再点一次自动重试；面板升级后旧页面引用的文件已不存在时，自动重新加载并打开刚才点的页面（同一目标 30 秒内至多自动一次），并提示「面板已更新，页面已重新打开」
- 弹窗、抽屉正在关闭时，落在侧栏上的点击照常生效（此前会被遮罩吃掉）

**修复：开启安全入口路径后面板打不开（白屏）**
- 此前开启安全入口路径后，用浏览器打开入口地址是一片空白：网关要求每个请求都带入口路径前缀，而页面引用的脚本、图标和所有接口地址都没带。现在页面、脚本、图标、接口、WebSocket 全部位于入口路径之下，开启后面板正常可用
- 安全口径不变：未携带入口路径的访问仍返回标准 404；不依赖浏览器 Cookie
- 设置页里开启、重新生成、关闭安全入口后，页面会自动跳到对应的新地址（开启 / 重新生成跳到入口路径下的设置页，关闭跳到根地址），并再次展示入口路径供复制保存

**其它**
- 面板自己压缩页面文件传输（gzip），慢链路下首次打开页面明显更快；已不存在的页面文件返回标准 404（供前端识别「面板已升级」）

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.5.0
```

### 升级注意

- **升级后请刷新一次已打开的面板页面**：升级前已打开的旧页面引用的文件已不存在，需手动刷新一次才能用上本版修复（之后打开的页面不受影响）
- **自动重新加载会丢失当前页未保存的输入**：面板升级触发的自动重新加载会刷新页面，正在编辑而未保存的内容会丢
- **安全入口的书签 / 链接必须带入口路径**：开启安全入口后，丢了入口路径前缀的地址会看到 404，这是预期的安全行为；请保存带入口路径的完整地址

### 升级后建议在服务器上验证

下面几项依赖 Linux 服务器环境，在开发机上无法验证：

- 开启安全入口路径后，用浏览器打开入口地址能正常登录、各页面可用；终端能建立会话
- 慢链路下点击侧栏切换页面能看到加载提示；面板升级后旧页面能自动重新加载

### 已知遗留

- 终端与容器日志跟随的真实会话依赖 Linux 环境（开发机 Windows 无法创建终端进程），本版已在浏览器里确认其连接地址正确走在入口路径之下

## v0.4.0 - 2026-11-23

界面重组：按部署方式把入口分成「网站管理」和「容器管理」两块——不用容器部署的项目（nginx 站点、Python、Node）都归到网站管理，用容器部署的都归到容器管理。新增 Node 项目托管和容器管理的「应用」页签；修复一处从早期版本起就存在的问题：带二次确认的按钮，点一下就会执行。

### 变更内容

**调整：网站管理改为三个分栏，「应用管理」菜单移除**
- 网站管理页现在有三个分栏：「网站」（原有的 nginx 站点，功能不变）、「Python 项目」、「Node 项目」。当前分栏会记在地址栏里（例如 `/sites?tab=node`），刷新或分享链接后位置不丢
- 侧栏不再有「应用管理」。旧地址 `/app` 会自动跳到「Python 项目」分栏；监控页资源条里的「应用」改名为「项目」，点击进入「Python 项目」分栏
- 项目列表还没加载完时显示「检测中」，不再先闪一下「还没有项目」「环境不完整」

**新增：Node 项目托管（由 PM2 管理进程）**
- 在「网站管理 › Node 项目」里创建 Node 项目：填写应用名、代码目录和监听端口，启动方式选「启动文件」（如 server.js）或「npm 脚本」（如 start）。项目里有 package.json 时会自动执行 npm install
- 进程交给 PM2 管理（进程名 `dougong-app-<应用名>`，在服务器上可以用 `pm2 list` 看到）。列表显示运行状态、重启次数和内存占用；可以启动 / 停止 / 重启、看日志、修改 .env 和启动参数、建站、删除
- 「开机自启」开关：打开会同时启动项目，关闭会同时停止项目（切换前会先确认）；平时的手动启停不影响这个设置
- 环境管理里安装或升级 Node.js 时，会顺带安装 PM2 并设置开机自启。这两步如果失败，不影响 Node.js 的安装结果，原因会写在任务输出里
- 创建 Node 项目需要环境管理里有 Node.js；缺 node、npm 或 PM2 时分栏顶部会提示到环境管理处理
- 原应用管理里的「容器运行」选项已移除（它在 v0.3.0、v0.3.1 里本来就无法使用）。需要用容器部署，请到「容器管理 › 应用」

**新增：容器管理的「应用」页签**
- 填写名称、镜像、主机端口和容器端口，就能创建并启动一个应用；可以再加环境变量、挂载和重启策略
- 应用的端口只开放给本机（127.0.0.1），点「建站」配置反向代理后才对外提供访问
- 支持启动 / 停止 / 重启、看日志、建站、删除。删除会移除容器和项目目录，需要输入应用名才能确认

**新增：Compose 项目停止后仍可见，可以删除**
- 已经停止、下面没有容器的 Compose 项目，现在仍然出现在列表里（状态显示「未运行」），可以直接再启动。v0.3.1 更新日志里提到的「停止后从列表消失」问题就此解决
- 每个 Compose 项目新增「删除项目」：停止并移除全部容器；由面板创建的项目还会删除项目目录，确认框里会写明是否会删除目录。v0.3.1 更新日志里提到的「项目名被占用」问题就此解决

**修复：带二次确认的按钮，点一下就会执行（自 v0.1.0 起）**
- 容器页的停止、重启、暂停、删除，以及 Compose 页的启动、重启、停止：此前的确认气泡是在操作已经执行之后才出现的，点「确认」还会再执行一遍。也就是说在 v0.1.0 到 v0.3.1 里，点一下「删除」，容器就被删掉了
- 现在这些按钮点一下只弹出确认，点「确认」之后才执行，并且只执行一次

**其它**
- 「参数」页签现在按项目实际保存的启动参数预填（此前会显示创建表单里上次输入的内容）
- 新增错误提示：Node 环境不完整、Node 启动参数不合法、「容器运行」已移除、应用不存在、应用名格式不对、主机端口已被占用、应用操作失败、Compose 项目删除失败

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.4.0
```

### 升级注意

- **操作方式有变化**：容器页和 Compose 页里带确认的按钮，现在是点「确认」之后才执行。旧版本是点一下就直接执行，如果已经习惯旧的操作方式，请注意现在多一步确认
- **旧版本也有同样的问题**：v0.1.0 到 v0.3.1 都存在「带确认的按钮点一下就执行」的情况，包括删除容器。建议尽快升级
- **升级会重建应用表**：本版包含数据库迁移 018（应用表增加「运行时」一列）。迁移在一个事务里完成，已经验证过带着现有项目数据升级时数据不变；稳妥起见，升级前建议备份 `/var/lib/dougong`。升级后原有的应用都归为 Python 项目，出现在「网站管理 › Python 项目」
- **界面位置有变化**：侧栏的「应用管理」菜单没有了，Python 项目在「网站管理 › Python 项目」；容器管理多了「应用」页签

### 升级后建议在服务器上验证

下面几项依赖 Linux 服务器环境，在开发机上无法验证：

- 在环境管理里把 Node.js「升级」一次：任务输出里应能看到 PM2 安装成功，`pm2 -v` 能输出版本号
- 创建一个 Node 项目并打开「开机自启」：`pm2 list` 里能看到 `dougong-app-<应用名>`；重启服务器后项目自动恢复运行
- 创建一个 Python（FastAPI）项目：服务被 systemd 启动
- 给一个 Python 项目、Node 项目或容器应用「建站」：用域名可以访问

### 已知遗留

- Compose 项目停止后，在列表里会排到末尾（运行中的项目排在前面），不影响使用
- Node 项目的日志由 PM2 写入文件，面板不会自动清理，长期运行需要自行清理（例如 `pm2 flush`）

## v0.3.1 - 2026-11-23

修复：v0.3.0 新增的容器管理四项创建能力实际上无法使用——界面上没有创建按钮，后端也有多处必然失败。本版补齐入口并修复后端，已在真实 Docker 环境完成端到端验证；同时修复 Compose「启动」和网络删除提示两处历史问题。

### 变更内容

**修复：容器管理四项创建无法使用（v0.3.0 遗留）**
- v0.3.0 里四个创建弹窗已经实现，但容器 / Compose / 卷 / 网络四个页签的工具栏都没有按钮能打开它们，所以界面上无法创建——现已补齐「创建容器 / 新建项目 / 创建卷 / 创建网络」按钮（管理员专属，只读账号不显示）
- 创建容器表单补全：多组端口映射、多组环境变量、多组挂载可动态增删；重启策略下拉；网络下拉选择（留空使用默认 bridge）
- 新建 Compose 项目：修复「创建并启动」必然失败（传给执行器的指令不合法）；归属标签改写到服务级（此前写在文件顶层，被 Docker 拒绝）；启动失败且项目下没有容器时自动清理已写入的文件
- 创建失败时弹窗保持打开并显示具体原因（此前只弹出未格式化的错误）；「创建后自动启动」开关此前不生效（固定为开启），现已生效
- 新增九条错误码的中文提示（容器名非法、端口映射格式、环境变量格式、挂载格式、创建失败等）

**修复：Compose 项目「启动」一直失败（历史问题）**
- 面板生成的命令把 `-d` 放在了 `up` 前面，Docker 直接拒绝——该按钮自 v0.1.0 起点击必然失败，现已修正

**修复：删除被容器占用的网络时提示有误（历史问题）**
- 此前提示「预定义网络不可删除」，现正确提示「网络被容器接入，无法删除」——Docker 对这两种情况返回相同的错误类别，现按具体原因区分

**订正：容器名输入提示**
- 容器名允许大写字母、点和下划线（与 Docker 原生规则一致），输入提示与报错文案此前误写为「小写字母/数字/连字符」，已订正

**同步带上：登录后默认进入监控总览页**（同期的界面调整，随本版二进制一并发布）
- 登录后默认打开「监控」页（原为「用户与安全」）；监控页首屏新增资源数量条（站点 / 数据库 / 容器 / 应用 / 环境，点击可跳转）

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.3.1
```

### 升级注意

- 本版没有数据库迁移，升级不改动既有数据
- **已知遗留（后续版本修复）**：Compose 项目执行「停止」后，项目下已无容器时不会出现在列表里，也无法在面板中再次启动。需要继续使用时，请在服务器上进入项目目录手动启动：`cd /opt/dougong-compose/<项目名> && docker compose up -d`
- **已知遗留（后续版本修复）**：应用管理的「容器运行」选项在 v0.3.0 中同样不可用，本版未修复，将随「网站 / 容器」界面调整一并处理——请暂时不要使用该选项（「venv 运行」不受影响）

## v0.3.0 - 2026-11-22

新功能：容器管理新增「创建容器 / 创建卷 / 创建网络 / 新建 Compose 项目」四项创建能力；应用管理新增「容器运行」形态（单应用 compose 编排）；修复环境管理 Python 预装主机 pip 缺位。

### 变更内容

**新增：容器管理四项创建能力**
- 创建容器：表单填写镜像（本地缺失时自动先拉取，拉取失败不创建）/容器名/端口映射/环境变量/挂载/重启策略/网络选择（下拉），创建即启动；服务端逐项校验（端口映射格式、环境变量格式等，非法值如实拒绝）
- 创建卷：名称 + 驱动（默认 local）；重名与 daemon 拒绝如实透传
- 创建网络：名称 + 驱动（默认 bridge）+ 子网与网关可选；重名/子网冲突如实透传
- 新建 Compose 项目：粘贴 compose.yml 文本（服务端 YAML 语法校验，报错带行号）→ 面板自动创建目录并落盘 → 自动 `compose up -d` → 项目进入 Compose 列表接管；项目名小写连字符，重名如实拒绝
- 新增错误码 DK_019~027（容器名非法/端口映射格式/环境变量格式/挂载格式/创建失败/卷创建失败/网络创建失败/YAML 校验失败/项目重名）
- 新增四条审计动作（container_created/volume_created/network_created/compose_project_created）

**新增：应用管理「容器运行」形态**
- 创建应用时可选 venv 运行（既有）或容器运行：填镜像（必填）/端口/环境变量/挂载/重启策略，面板生成单应用 compose 编排（含 dougong-app 归属标签）并自动启动
- 容器化应用的启停/重启/日志走容器通道（与 venv 形态的 systemd 通道并存，互不干扰）
- 建站反向代理对容器化应用同等适用（反代到容器映射端口）
- 含数据库迁移 017（应用表启动方式扩 container 值）

**修复：环境管理 Python 预装主机 pip 缺位**
- 此前 Python 已预装的系统（如 RHEL 自带 python3）会显示「已安装」但实际缺 pip/venv 支撑，应用管理创建应用时被如实拒绝且无补装路径
- 现已修复：环境管理 Python 条目升级动作会自动补装 python3-venv/python3-pip 支撑包；应用管理创建表单的缺失分层提示与到环境管理的引导同步就绪

**修复：应用管理空态双渲染**
- 应用列表为空时，表格默认「无数据」与自定义提示同时出现——现已收敛为单一空态视图

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.3.0
```

### 升级注意

- 含数据库迁移 015~017（应用管理两张新表 + 应用表启动方式扩 container 值 + 环境类型扩 python 值），升级时自动执行，既有数据不受影响
- 容器管理四项创建为管理员专属操作，只读账号不受影响
- 环境管理 Python 条目升级后若系统已有 python3 但缺 pip，面板「状态」栏会如实呈现缺失项——到环境管理点「升级」即可补装

## v0.2.0 - 2026-11-21

新模块：**应用管理**——在面板上一站式托管 Python 应用（venv + systemd 路线）；环境管理新增 Python 运行环境。

### 变更内容

**新增：应用管理（Python 应用托管）**
- 把部署一个 Python 应用要手工做的六件事收拢成一个页面：创建应用（自动建 venv → 按 requirements.txt 装依赖 → 生成系统服务）→ 启停/重启/开机自启 → 参数修改 → 看日志 → 一键建站对外暴露 → 删除
- 创建前逐项校验并如实提示：应用名重复 / 代码目录或入口文件不存在 / Python 环境未装（引导到环境管理安装）/ 端口被占用
- 应用默认只监听本机（127.0.0.1），对外暴露走面板建站的反向代理（可一键创建，也可选填域名）；端口被占用时如实报错，不会偷偷换端口
- 服务异常退出自动拉起（systemd Restart=on-failure）；创建/删除/依赖安装为后台任务，失败原因可见、可重试
- 删除应用绝不静默删代码：代码目录默认保留，只有显式勾选才连目录一起删；已建的站点不受影响
- 应用环境变量（.env）与启动参数可视化编辑，保存前备份、写坏自动还原；保存后提示重启生效
- **日志仅管理员可看**；只读账号可查看应用清单与任务状态（与其他模块一致的只读边界）

**新增：环境管理支持 Python 运行环境**
- 环境目录八环境 → 九环境（+Python，发行版仓库包，无需第三方源；Debian 系自动补装 python3-venv/pip 支撑）
- Python 为运行时型环境：无后台服务，装完即用；就绪度细分到 venv/pip 能力位（应用管理创建前置检查消费）

**修复**
- 应用任务重试语义修正：失败任务的「重试」此前不会真正重新执行（任务停在执行中），现已修正并有回归测试锁定（新模块随本轮首发，不影响既有功能）

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.2.0
```

### 升级注意

- 含数据库迁移 015/016（应用管理两张新表 + 环境类型扩 Python），升级时自动执行，既有数据不受影响
- 环境管理新增 Python 条目；此前安装过第三方 Python 的服务器上，面板按发行版包检测结果如实呈现（自装形态以实际包数据库为准）

## v0.1.17 - 2026-11-20

CLI 交互式救援菜单（宝塔 `bt` 风格）+ 界面文案全面「说人话」。

### 变更内容

**新增：`dougong` 交互式管理菜单与紧急救援命令**
- 在终端输入 `dougong` 不再直接启动服务（避免与已运行的 systemd 服务撞端口），而是弹出编号菜单：查状态/版本、重置密码、改用户名、解除域名绑定、关安全入口、改端口、启停服务
- 新增救援命令（被锁在面板外时救回访问）：
  - `dougong rename-user -username <旧> -new <新>`：强制修改面板用户名（会话级联吊销 + 审计）
  - `dougong unbind-domain`：解除域名绑定，绑域名后 DNS 未生效/域名失联时一键恢复 IP 直连（即时生效）
- 新增 `dougong start|serve` 显式启动别名；**兼容既有部署**：非交互场景（systemd/管道）裸 `dougong` 仍启动服务，新装 install.sh 改用 `dougong start`
- 新增审计动作 `username_changed`（修改用户名，security）

**改进：全局面文案净化（无功能变更）**
- 数据库工具：安装/卸载/打开提示去掉「nginx 落点」「独立访问块」「signon 令牌」「经面板会话安全访问」等内部说法，改为直白描述；「轮换凭据」→「重置密码」，「目录版本」→「最新版本」
- 环境管理：「实况」→「状态」、「治理」→「管理」、「引导（幂等）」→「自动配置（不会重复配置）」、「保守跳过」→「已跳过自动配置」
- 数据库管理：「纳管」→「移除/托管」、「凭据」→「账号密码」、「治理/观测」→「管理/查看」、「密码不回显」→「密码保存后不再显示」；导航标题与面包屑「MySQL/Redis/MongoDB 治理」→「管理」
- 网站管理：「反代」→「反向代理」、「未纳管」→「未托管」、证书「存量导入」→「手动导入」
- 其它：容器「兜底」、防火墙「放行」、备份导入「幂等」、文件权限「实况」、HTTPS 私钥「回显」、DNS「凭据」等统一改为常用说法；审计日志与错误码文案同步

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.1.17
```

升级后验证：①终端输入 `dougong` 弹出管理菜单（选 2 看版本、0 退出）；②`dougong unbind-domain` 可解除域名绑定恢复 IP 访问、`dougong rename-user` 可改用户名；③systemd 服务正常运行（`systemctl status dougong`）；④各界面提示均为通俗表述。

## v0.1.16 - 2026-11-20

数据库工具**自动 nginx 落地**：IP 直连面板也能一键安装/打开 phpMyAdmin、mongo-express，无需手动建反代站点；工具访问与面板域名绑定联动（对齐宝塔「绑域名后仅域名访问」）。

### 变更内容

**新增：工具自动落地（IP 直连可用）**
- 痛点：v0.1.14/15 安装工具报 DBT_012——经 IP+端口直连面板（未绑域名）时 nginx 没有面板 server 块，工具路径无处承载
- 修复：安装时若 nginx 无面板落点，**自动创建专用工具 server 块**（`dougong-tools.conf`，监听端口 **18090**）；工具经 `http://IP:18090/dbtool/...` 访问，面板会话 cookie 跨端口共享、gating 照常校验
- 既有面板域 server 块（绑域名/反代面板）优先沿用；端口被占用如实报错引导

**新增：工具访问与域名绑定联动**
- 未绑域名：工具块认 IP/任意 Host；**绑定域名后工具块只认该域名、其余 Host 返回 404**（镜像面板 HostGuard 强校验）——与面板「绑域名后仅域名访问」一致
- 绑定/解绑域名经面板配置变更钩子同步刷新工具块（打开时惰性兜底自愈）

**修复：绑定域名后工具 gating 失效（HostGuard 误拦内部端点）**
- 根因：HostGuard 全局包装器连同内部 gate/signon 鉴权端点一起拦，绑域名后 nginx 鉴权子请求 Host 不匹配 → 404 → 工具全挂
- 修复：内部 gate/signon 端点**最小化豁免** HostGuard/EntryPathGuard（仅 2 个路径前缀）；其安全仍由 loopback 源 + 秘密头 + 会话/令牌承载，**不放宽鉴权**；非内部路径强校验不变

**改进：部署失败原因可见**
- 任务详情不再只显示「DBT_012 部署操作失败」，带上具体原因（如端口占用/落点冲突），便于排查

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.1.16
```

升级后验证（数据库工具）：①IP 直连面板装 phpMyAdmin/mongo-express 不再报 DBT_012，自动建工具块；②**放行工具端口 18090**（防火墙/云安全组）后经 `http://IP:18090/dbtool/...` 打开（未登录/readonly 不可达）；③绑定面板域名后工具仅经 `http://域名:18090/...` 访问，IP 访问 404；④卸载工具清理自动块（不删数据库数据）。工具本体仍仅绑 localhost，18090 经面板会话 gating。

## v0.1.15 - 2026-11-19

修复 v0.1.14 数据库工具集成的三个实机问题（PHP-FPM 启动 / phpMyAdmin 扩展依赖 / mongo-express 服务重载）。

### 变更内容

**修复：PHP-FPM 服务启动报 `unit not found`（Ubuntu/Debian）**
- 根因：单元解析把「字面名 `php-fpm.service`」当命中——systemd `LoadUnit` 对不存在的单元也返回对象路径（`LoadState=not-found`，调用无错误），旧逻辑只判错误为空便用了字面名，**版本化单元扫描分支永远走不到**（真实单元是 `php8.3-fpm.service` 等）
- 修复：单元解析排除 `not-found`/空装载态，字面名不存在时落版本化正则扫描（`phpX.Y-fpm.service`）；RHEL 系 `php-fpm.service` 真实存在则直用不受影响

**修复：phpMyAdmin 安装报 PHP 扩展缺失（mysqli/mbstring/zip/gd/curl）**
- 根因：环境管理安装 PHP-FPM 只装 `php-fpm` 主包，不含 phpMyAdmin 必需扩展，且面板无补装扩展入口（引导成死路）
- 修复：PHP-FPM 安装/升级时**随主包一并安装必需扩展**（apt：php-mysqli/php-mbstring/php-zip/php-gd/php-curl；RHEL 系：php-mysqlnd/php-mbstring/php-gd，zip/curl 多内置）；best-effort（发行版差异致个别扩展包缺失不阻断主包，phpMyAdmin 依赖检测仍如实报告）

**修复：mongo-express 安装报 `daemon-reload … InvalidArgs`**
- 根因：systemd `Manager.Reload()` 是**无参方法**，代码误传了一个布尔实参 → DBus `InvalidArgs`，单元写入后重载失败致安装中止
- 修复：`DaemonReload` 去掉多余实参（Reload 零参数）

**修复：安装脚本选 English 后 `$2: unbound variable` 中断**
- 根因：`msg()` 在 `set -u` 下英文分支取 `$2`，而 4 处提示把中英文塞进单参数（中文走 `$1` 无恙、英文走 `$2` 崩溃）——故仅英文版中断
- 修复：`msg()` 改 `${2:-${1:-}}`/`${1:-}` 防 unbound（英文缺省回退）；4 处单参数提示拆为规范双语两参数

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.1.15
```

升级后验证：①环境管理安装 PHP-FPM 后可正常启动（Ubuntu 自动解析版本化单元），且 mysqli/mbstring/zip/gd/curl 扩展随装；②数据库工具页安装 phpMyAdmin 不再报扩展缺失；③安装 mongo-express 不再报 daemon-reload InvalidArgs，服务正常拉起。

## v0.1.14 - 2026-11-19

数据库**现成 Web 工具集成**（宝塔式）：面板一键部署 phpMyAdmin / mongo-express 作高级管理，复用环境管理已管理的 PHP/Node 运行时；访问经面板会话 gating，工具不直接公网暴露（新模块 db-tools，ADR-032）。

### 变更内容

**新增：数据库工具集成（db-tools）**
- **phpMyAdmin**（管 MySQL/MariaDB）：复用 PHP-FPM 环境，下载钉版本 + sha256 校验 → 部署 → 经面板 nginx 以 PHP 站点承载；PHP 扩展依赖检测（缺失引导补装）
- **mongo-express**（管 MongoDB）：npm 安装 → systemd 服务 → 面板 nginx 反代；目标实例选择 + 凭据从面板保险库取出注入
- 工具管理页：状态/版本/运行态/依赖就绪度，安装/升级/卸载（异步任务台账），卸载**不删除数据库数据**（强确认）
- 数据库治理页/库行新增「高级管理」入口（admin）；**面板内轻量表/文档浏览保留**作快速入口，两者并存

**新增：Node.js 环境纳入环境管理（env-mgmt v1.3）**
- 八环境目录 +Node.js（LTS 22.x 轨道，NodeSource 官方源三系代配，npm 随包）；版本经 `node --version` 探测
- Node 为运行时非 systemd 服务，无 start/stop 语义（服务操作如实拒绝）；为 mongo-express 与未来 Node 项目铺路

**安全：面板会话 gating 反代（不可妥协底线）**
- 工具**仅绑 localhost**，不暴露独立公网端口；唯一访问路径=面板域下工具路径 nginx 反代，经 `auth_request` 校验面板登录会话 + admin 角色（无会话/readonly→401）
- phpMyAdmin **signon 桥接**：HMAC-SHA256 令牌 + 60s 时效 + 一次性防重放 + 实例/会话双绑定；MySQL 凭据经 loopback 服务端注入，**永不进浏览器**
- mongo-express basic auth 面板生成经 nginx 服务端注入；凭据 AES-256-GCM 密文零回显
- 内部鉴权端点 loopback 源校验 + 秘密头双防护；下载为用户主动发起（零遥测例外）

**修复（实机反馈）**
- 实例清单工具菜单重复登记致侧栏双项 → 去重
- env_type 前端/文档同步八值（含 node），env-mgmt 页面可见 Node.js 安装入口

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.1.14
```

升级后验证（数据库工具）：①环境管理可安装 Node.js（LTS 22.x）与 PHP-FPM；②数据库工具页安装 phpMyAdmin（需要 PHP-FPM + 扩展）/mongo-express（需要 Node + 目标 Mongo 实例已纳管配凭据）；③「打开」经面板会话进入工具（未登录/readonly 不可达）；④卸载工具不删除数据库数据。工具仅绑 localhost 经面板反代，无需额外放行公网端口。

## v0.1.13 - 2026-11-19

修复 MongoDB 浏览系统集合报「参数错误」（v0.1.12 表级/文档治理增量实机热修）。

### 变更内容

**修复：MongoDB 文档浏览系统集合被误拦（AUTH_012）**
- 痛点：集合清单会列出 MongoDB 系统集合（`system.profile` / `system.js` 等），点「浏览文档」报 `AUTH_012 参数错误：集合名须非空且不含 …/system. 保留前缀`
- 根因：浏览/治理已存在集合的共用校验路径误用了**建集合专属**的 `system.` 保留前缀禁令——该禁令本意是「用户不可创建系统集合」，不该限制浏览真实存在的系统集合
- 修复：拆分校验——通用形态校验（非空/禁 `$` 前缀/禁空字符/长度上限，任何操作均禁）与建集合专属 `system.` 禁令分离；访问已存在集合（含存在性核验）只走形态校验，**系统集合可正常浏览**；建集合仍禁 `system.` 前缀（创建约束不变）
- 回归测试：浏览 `system.profile` 放行 + 形态校验仍拒空名/`$`/空字符 + 建集合仍拒 `system.`

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.1.13
```

升级后验证：MongoDB 库 → 浏览集合 → 点系统集合（如 `system.profile`）「浏览文档」不再报参数错误，可正常分页查看。

## v0.1.12 - 2026-11-18

数据库管理**体验与表级治理**大增量：实例清单不再被冗余连接困扰，MySQL 能管到表与行，MongoDB 不再只读，浏览有面包屑返回导航（api-database-mgmt v2.3.1，接口 30→44）。

### 变更内容

**改进：实例清单 TCP 优先纳管（实机反馈「为什么有好几个连接」）**
- 痛点：同一台本机 MySQL 的 socket 端点与 TCP 端点各登记一行，平铺呈现令人困惑（宝塔等面板均走 TCP，socket 管理极少见）
- 修复：探测改为 **TCP 优先两阶段**——本机 TCP 可达时 socket 不再登记为独立实例；仅当实例关闭 TCP（`skip-networking`）时 socket 才兜底发现（不丢发现能力）。清单常见情况天然一行 TCP
- 存量清理：重新探测时保守清理**无凭据**的冗余 socket 行（审计留痕）；**已配凭据**的 socket 行保留并标注，引导改配 TCP 后手动移除（不自动迁移凭据，避免丢失）

**改进：连接状态/凭据标签语义可见（实机反馈「绿条是什么」）**
- 「连接状态」绿/橙标签与「凭据」标签加悬停提示与图例：绿=可达（面板能连上）、橙=不可达；仅反映连通性，不代表凭据正确

**新增：MySQL/MariaDB 表级治理（实机反馈「为什么不能管理库里的表」）**
- 数据库行新增「浏览」入口 → **表清单**（表名/引擎/行数/数据大小/排序规则/注释）→ **表详情**（分页数据浏览 + 结构两 Tab）
- 行级治理：**单列主键**表支持行编辑/删除（无单列主键的表禁用并如实提示原因）；删表不可逆强确认
- 数据浏览经 JSON 逐行聚合通道，含换行/制表符的值不再解析脆弱

**新增：MongoDB 库/集合/文档治理（实机反馈「为什么只能只读」，废止 D-18 只读投影，ADR-031）**
- 数据库行「浏览集合」「删除库」（系统库保护）→ **集合清单**（新建集合/浏览文档/删除集合）→ **文档浏览**（JSON 分页 + 插入/编辑/删除）
- MongoDB 库随首集合写入产生（隐式建库语义），界面如实说明

**新增：顶栏面包屑返回导航（实机反馈「点浏览后怎么回去」）**
- 数据库 → 治理·实例标识 → 库 → 表/集合，逐级可点返回；动态段取实例档案与路由参数

**角色口径（沿 Redis key 浏览先例）**
- 表/集合/结构等**元数据**两角色（admin/readonly）均可看；**行数据/文档内容**与全部写操作 **admin 专属**，readonly 见「数据内容仅管理员可见」负空间

**修复：DBM_029 跨层错误码同步（A-DB13）**
- 引擎操作被拒（凭据账户权限不足）错误码后端/前端双侧对齐，Mongo 治理接口此类错误不再被静默吞掉；两个 Mongo 弹窗判定分支同步订正

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.1.12
```

升级后验证（数据库管理）：①实例清单同一本机服务仅一行 TCP（重新探测可清理冗余 socket 行）；②MySQL 库行「浏览」可见表清单/表数据/结构，单列主键表可编辑/删除行；③MongoDB 库行可浏览集合/文档并增删改、可删库；④进入治理/浏览页顶栏面包屑可逐级返回。已有实例与凭据不受影响（探测策略仅影响新登记与冗余清理，已配凭据 socket 行保留）。

## v0.1.11 - 2026-11-17

环境安装后**配置就绪**：装完数据库环境即可在面板直接治理，不再「装完 ≠ 可用」。

### 变更内容

**新增：环境安装后自动引导配置（env-mgmt + database-mgmt 联动，api-env-mgmt v1.2 / api-database-mgmt v2.2）**
- 痛点：经环境管理 apt 装完 MySQL 只有 root@localhost（auth_socket 无密码），面板走 TCP+密码连不上，用户无法自助建第一个账户（DBM_005 诊断轮终裁）
- 修复：MySQL/Redis/MongoDB 安装/升级成功后，worker 自动执行引导——建管理账户/设随机强密码并注册实例与凭据到数据库管理（**装完即可管**）：
  - **MySQL**：经 unix socket 以 root auth_socket 免密建 `dougong@localhost`（ALL PRIVILEGES WITH GRANT OPTION，**不动 root**）
  - **Redis**：CONFIG SET requirepass 随机密码 + CONFIG REWRITE 持久化（仅未设置时写）+ bind 本机校验
  - **MongoDB**：localhost exception 建 admin 库 root 角色用户
- 安全：随机强密码（crypto/rand）AES-256-GCM 密文落库、**永不回显**；账户限本机、bind 本机不公网暴露；引导动作审计留痕
- 幂等保守：已配置凭据/账户已存在/requirepass 已设/已有用户 → 跳过不覆盖用户已有配置
- 引导结果独立呈现：任务状态仍为包安装结果，新增引导结果维度（任务列表「引导」列 + 任务详情横幅）；**安装成功但引导失败**如实标注「已安装·引导失败」+ 原因 + 「重新安装/升级以重试引导」指引（不混淆「已装」与「可治理」）
- PHP/nginx/Apache/Docker 装完即用无引导

**随附（本批攒批，详见下方草稿节）**
- DBM_005 凭据弹窗 UX 小修：DBM_005/006 内联服务器原文 reason + 按引擎族排查指引 + 文案订正（database-mgmt v2.1，前端域内）
- ACME v2.4 链路修复：HTTP-01 webroot 迁出 0700 数据目录（v0.1.7）→ 挑战注入/复原后 reload nginx（v0.1.8）→ 存量纳管跳过面板托管路径影子行（v0.1.9）
- **证书弹窗 UI 三项修复（实机反馈）**：①申请/部署/解除部署/替换/DNS 凭证五个弹窗右上角 X 点击无反应——onClose 未回写受控 show，五弹窗统一补回写；②「DNS 凭证管理」标题去掉冗余括注；③新建站点/站点详情/证书申请三处域名输入由 select tag 形态改为**动态标签**（消除下拉箭头与「无数据」空态噪音，匹配「输入域名后回车添加」交互）

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.1.11
```

升级后验证（配置就绪）：在环境管理装 MySQL/Redis/MongoDB 后，系统自动创建管理账户并注册实例到数据库管理——打开数据库页即可直接治理（无需手动建第一个账户）；若引导失败，任务详情独立呈现「已安装·引导失败」与原因，重新安装/升级可幂等重试。已有环境/已有配置不受影响（保守跳过不覆盖）。

## v0.1.10 - 2026-11-17

reload 对存量坏 pid 文件鲁棒化：`nginx -s reload` 因 pid 文件空/缺失失败时，回退解析 master PID 直接 SIGHUP。

### 变更内容

**修复：reload 回退通道（nginxx v2.7，D-05 补强）**
- 实机根因：存量 nginx 的 `/run/nginx.pid` 为**空文件**——`nginx -s reload` 报 `invalid PID number ""`，systemd `ExecReload`（`kill -HUP $(cat /run/nginx.pid)`）同败，而 master 实际存活 → 部署/续期写盘的新配置永不生效（表现为「证书还是老的」；用户被迫 `pkill -9` 重启才生效）
- 回退链：`nginx -s reload` 失败且输出为 pid 文件类错误 → `systemctl show nginx.service --property=MainPID` → 否则扫 `/proc` cmdline 的 `nginx: master process` → 经 Go `os.Process.Signal(SIGHUP)`（无 shell，R-08）；回退成功在输出注明 master pid；解析/发信号失败保留原错误（D-05 配置保留语义不变）
- 回归锁：TestIsPidFileErr / TestMasterPidFromProc（procfs 目录注入，跨平台可跑）
- 服务器侧仍建议根治：查明 pid 文件为何为空（`grep -n pid /etc/nginx/nginx.conf`、`cat /etc/systemd/system/nginx.service.d/override.conf`），必要时 `systemctl restart nginx` 一次让 master 重写

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.1.10
```

## v0.1.9 - 2026-11-17

修复证书「存量导入」影子行：ACME 证书部署到站点后，存量自动纳管把面板托管证书文件又导入为一行「存量导入」（与 ACME 行同到期日）。

### 变更内容

**修复：存量纳管跳过面板托管路径（api-site-mgmt v2.6，A-SM5/FR-25 判重补全）**
- 根因：`importExistingCerts` 判重集只含 imported 行的 OriginPath；部署使站点 `ssl_certificate` 指向面板托管路径（ACME 行 StoragePath），该路径不在判重集 → 每次扫描新增一行影子「存量导入」
- 修复：判重集并入**全部证书行的 StoragePath**（托管路径一律不纳管）；回归锁 TestImportSkipsManagedStoragePath
- 已产生的影子行：升级后在证书列表直接删除该行即可（imported 删除=仅解除管理关系，不触碰任何文件），不再复发

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.1.9
```

## v0.1.8 - 2026-11-17

修复 ACME HTTP-01 持续 404 的最终根因：挑战配置写盘后**未 reload nginx**（v0.1.4~v0.1.7 实机全部命中）。

### 变更内容

**修复：挑战注入/复原后 reload nginx（site-mgmt）**
- 根因：`applyPipeline` 按 D-05 设计不含 reload（由调用方呈现），而 HTTP-01 挑战注入路径从不调用——挑战 location 写进了配置文件，**运行中的 nginx 仍是旧配置**：80 端口裸 `return 301` 把 LE 带到无挑战入口的 443 → 每次尝试均 404（fake 网关测试无法暴露，故连逃四个版本）
- 修复：注入写回成功后 reload（失败=复原+报错，不留半注入态）；cleanup 复原后 reload（best-effort，D-05 日志呈现）；单文件/dormant 与 v2.3 多文件两条路径均覆盖
- 回归锁：E2E 断言 reload ≥2 次（注入+复原）
- 面板证书 ACME 通道本就带 reload（panel/acme.go），仅 site-mgmt 挑战路径缺失

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
dougong version   # 应为 v0.1.8
```

升级后对 renew_failed 证书点「更新证书」重试。HTTP-01 至此五层全通：同文件多块注入+跳转包裹（v2.2）→ 跨文件+catch-all 兜底（v2.3）→ webroot 公共可读（v2.4）→ **reload 生效（v2.5/v0.1.8）**；存量 HTTPS 域名仍推荐 DNS-01 最稳。

## v0.1.7 - 2026-11-17

HTTP-01 签发链路第二层根因修复：挑战 webroot 迁出 0700 数据目录（v0.1.6 修好注入后仍会 403 的隐藏缺陷）。

### 变更内容

**修复：ACME HTTP-01 webroot 迁移至 /var/www/dougong-acme（api-site-mgmt v2.4，D-19）**
- 根因：webroot 原为 `{数据目录}/acme-webroot`，而数据目录权限 0700 root——nginx worker（www-data/nginx）不可穿越，挑战文件永远读不到（UNIX 权限 403；RHEL SELinux 下 var_t 上下文同样拒绝 httpd 读取）
- 迁移至 `/var/www/dougong-acme`：Debian/RHEL 标准 httpd 内容目录（SELinux httpd_sys_content_t 覆盖），目录 0755、挑战文件 0644；certbot webroot 插件同族路径
- 三处派生同源收敛（acme 网关 / 面板证书通道 / site-mgmt），账户密钥、写前备份、托管证书仍留 0700 数据目录——安全面零变化
- 与 v0.1.6 的跨文件/默认兜底块注入（v2.3）叠加后，HTTP-01 覆盖：单文件多块、跨文件 80/443、全局 catch-all 重定向、worker 可读性四层全通

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash   # 重复执行即升级
```

升级后对 renew_failed 证书点「更新证书」重试。**若仍失败**请附：`dougong version` 输出 + `nginx -T 2>/dev/null | grep -B2 -A18 "server_name <你的域名>"` 片段，用于定位剩余拓扑。

## v0.1.6 - 2026-11-17

修复存量 nginx 拓扑下 ACME HTTP-01 签发 404（v0.1.5 修复未覆盖的两类拓扑，二次实机反馈）。

### 变更内容

**修复：HTTP-01 挑战注入覆盖全部存量拓扑（api-site-mgmt v2.3，D-19）**
- 实机报错：`Invalid response from https://<域名>/.well-known/acme-challenge/…: 404`——v0.1.5 的多块注入只覆盖 siteId 所在**单个文件**；两类常见存量拓扑仍落空：①80 与 443 server 块**分属不同 conf 文件**；②域名仅 443 在服、http 首跳落在**全局 catch-all 重定向块**（`listen 80 default_server; server_name _; return 301 https://…`，server_name 不匹配域名故被 v0.1.5 跳过）
- v2.3：注入范围扩至**全扫描跨文件**的所有匹配 server_name 块；匹配块中无 80 端口时追加注入 **80 默认兜底块**（default_server 优先、否则扫描序首个 80 块——LE 首跳实际落点）并包裹其 server 级跳转；逐文件经 R-06 安全管线写回、cleanup 逆序逐文件字节级复原
- 回归锁：TestCertRequestHTTP01CrossFile 与 TestCertRequestHTTP01DefaultCatchAll（onIssue 钩子快照注入态 + 复原断言）

### 安装与升级

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash   # 重复执行即升级
```

升级后对 renew_failed 证书点「更新证书」重试，或重新「申请证书」。国内服务器见 README「国内服务器安装」三通道（镜像前缀/指定版本/本地二进制）。

## v0.1.5 - 2026-11-17

数据库管理 MongoDB 支持轮 + 两项 v0.1.4 实测反馈修复（环境页刷新 / 凭据验证 INTERNAL）。

### 变更内容

**修复：数据库实例凭据保存/验证返回「内部错误」（阻断级）**
- 根因（代码实证）：凭据验证失败时引擎侧错误未映射业务码——当宿主机没有 `mysql`/`redis-cli` 客户端（如数据库跑在 Docker 容器、仅映射端口）或客户端输出未被识别的报错时，错误一路透传被兜底为裸 `INTERNAL`。此前版本在实例列表看到的「凭据验证失败：认证被拒/连接失败」提示在这类场景下根本走不到
- 与密码字符无关：经查全部通道为 `MYSQL_PWD`/`REDISCLI_AUTH` 环境变量注入子进程，密码含 `@`/数字/空格均不受影响（此前用户反馈中的猜测已证伪并在测试中固化）
- 修复：新增错误码 **DBM_021（引擎客户端通道不可用）**——明确提示「宿主机未安装 mysql/redis-cli」，与「网络不通」区分；凭据验证语境下未分类失败统一归 DBM_006；凭据弹窗内联呈现两类提示
- 附带修复：TCP 连接模式显式 `--protocol=TCP`——mysql 客户端对 `-h localhost` 会特例改走本机 socket 并忽略端口，容器/远端 TCP 实例此前连错通道

**修复：环境页任务完成后状态不刷新**
- 任务详情轮询到终态（成功/失败）即停止，但环境卡片仍显示旧的「已安装/版本/服务状态/任务进行中」。现任务一到终态自动重拉环境全景与任务列表；轮询纪律不变（执行中 5 秒、无后台长连接）

**新增：数据库管理支持 MongoDB**
- 实例发现：mongod 默认 socket（`/tmp/mongodb-27017.sock`）与 `localhost:27017` 端口探测，随实例清单统一纳管（凭据弹窗默认端口 27017）
- 凭据连接：SCRAM 认证（admin 库）；连接通道为进程内官方 mongo-driver（新增 Go 依赖，纯 Go 静态链接——**不依赖宿主机安装 mongosh**，从根上避开本轮 DBM_021 修复的「客户端缺席」缺陷类）
- 库列表：名称/大小/集合数只读投影（MongoDB 为隐式建库语义，不提供建/删库——与 MySQL 面的差异如实裁剪）
- 用户管理：创建（用户名/密码/首库首角色）/删除（连带回收全部角色）/库级角色三档（只读 read / 读写 readWrite / 库管理 dbAdmin）授予与回收
- 状态概览：serverStatus 白名单摘要（版本/运行时长/连接/内存/增删改查计数）
- 新增错误码 **DBM_022（引擎操作被拒）**：凭据账户权限不足（如查看 serverStatus 需 clusterMonitor 类权限）时如实提示，不再裸「内部错误」
- 集合/文档级浏览、mongodump 备份导出导入为二期（后续版本）

**内部改进（随本版带出）**
- 数据库接口引擎校验由两族重构为三族（MySQL 族/Redis/MongoDB）——重构前 Redis 系接口会误放行 MongoDB 实例
- 面板单二进制体积约 33MB → 41.7MB（mongo-driver 静态链接的预期代价）
- 证书：修复 HTTP-01 验证在服务器级 301 重定向之后的注入失效（多 server 块场景改注入到重定向目标块）
- 品牌标识：斗拱几何 Logo 上线（浏览器页签 / 侧栏 / 登录页 / 关于页），README 增加徽章行（Release / CI / License / Go 版本 / 下载量）

### 安装与升级

- 从 v0.1.x 升级：服务器上重跑安装命令即可（自动下载最新版、sha256 校验、原地替换二进制并重启 systemd 服务；数据目录 `/var/lib/dougong` 不动）
- 新安装：`curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | bash`
- 国内服务器：`DOUGONG_MIRROR=https://ghproxy.com sudo -E bash install.sh`
- 数据库迁移 011（实例档案表 engine 扩 MongoDB 值）随启动自动执行，既有实例档案与凭据密文不受影响

### 升级后建议验证

1. **凭据保存**：此前报「内部错误」的实例重新配置凭据——若宿主机缺客户端应看到明确提示「引擎客户端通道不可用（宿主机未安装 mysql/redis-cli）」，安装 `mysql-client`/`redis-tools` 后即可正常治理；密码含特殊字符不再有任何影响
2. **环境页刷新**：发起安装/升级/卸载后盯任务详情到终态——环境卡片的已安装状态/版本/服务态与「任务进行中」标记应自动落定，无需手动刷新
3. **MongoDB 全链**：环境页安装 MongoDB → 数据库页应自动发现实例（端口/socket 探测）→ 配置凭据（admin 库管理员账户）→ 库列表/建用户/角色授予回收
4. **权限提示**：若配置的凭据账户权限不足，状态概览等操作应提示「引擎操作被拒（凭据账户权限不足）」而非「内部错误」——serverStatus 需 clusterMonitor 类权限，用户/角色管理需 userAdmin 类权限

## v0.1.4 - 2026-11-17

环境管理升级链路热修（v0.1.3 服务器实测反馈）。

### 变更内容

- **修复环境升级在 conffile 冲突时失败**：升级中若新包携带的配置文件（如 `/etc/nginx/nginx.conf`）与本地已修改版本冲突，dpkg 会弹出交互式 Y/N 提示——无人值守环境下无 stdin 可读，直接失败（实机案例：Ubuntu 原生 nginx 1.24 经 nginx.org 源升 1.30 时卡死）。现采用无人值守标准三保险：`DEBIAN_FRONTEND=noninteractive` + `--force-confdef` + `--force-confold`——**本地已修改的配置保持现版不被覆盖**，发行版新版落 `.dpkg-dist` 旁置文件供事后对比
- **修复 MongoDB 源代配后签名验证失败（NO_PUBKEY）**：生成的 apt 单行源里 `arch` 与 `signed-by` 两个选项误用逗号分隔——apt 把整串并入 arch 值，`signed-by` 被静默丢弃，退回默认信任库后无法验证 MongoDB 官方源签名。已改为空格分隔并修正组件名（Ubuntu 用 `multiverse`、Debian 用 `main`，不再附加多余 `main`）；密钥本身无误（armored `.asc` 在 Ubuntu 24.04 实测可用）
- **修复刷新页面偶发裸 JSON 404**：九个页面路由与后端模块 API 前缀同名（`/env` `/sites` `/services` `/files` `/monitoring` `/terminal` `/firewall` `/docker` `/cron`），侧栏点击走前端路由无感，但**直接打开/刷新/收藏夹**这些地址会被后端按「模块前缀未知路径」吐 `NOT_FOUND` JSON 而非页面。现按浏览器导航特征（`Accept: text/html`）区分：导航回 SPA 页面，API 客户端维持 404 包络契约
- **修复未安装环境显示「已停止/自启关」**：systemd 的 LoadUnit 对不存在的单元也返回 `not-found` 形态的属性（inactive），被误映射为服务已停止。现该形态服务态如实为空，未安装环境不再渲染服务状态行
- 包操作命令由 `apt` 改为 `apt-get`（脚本场景稳定接口，消除 apt 自身的 WARNING 噪音）

### 安装与升级

- 服务器重跑安装命令即可（同 v0.1.3 方式；数据不动）
- **若你的服务器已卡在半配置状态**（升级报 `end of file on stdin at conffile prompt`），先手动解卡再升级面板：
  `sudo DEBIAN_FRONTEND=noninteractive apt-get -o Dpkg::Options::="--force-confdef" -o Dpkg::Options::="--force-confold" -f install`
  然后在面板重新发起升级，即可带新策略完成

## v0.1.3 - 2026-11-17

环境管理实机缺陷修复轮（v0.1.2 上线后的第一批服务器实测反馈）+ 面板 UI 打磨轮。

### 变更内容

**环境管理修复**
- 修复已安装服务「启用」报错 `org.freedesktop.DBus.Error.InvalidArgs`：目录表 systemd 单元名全部改为规范全名（如 `nginx.service`）——`EnableUnitFiles` 不像 `StartUnit` 那样自动补全后缀
- 修复 Docker / MySQL / Redis / PHP-FPM 卡片误显「探测不可用」：`dpkg-query` 对未装包的输出未被「未安装」判定覆盖，现改用包状态字段判定（不受系统语言影响），未装环境将如实显示灰色「未安装」
- 包名多候选检测：自装 `docker-ce`、`mysql-community-server` 等官方源形态可被正确识别为已安装
- 新增 **MongoDB 8.0** 环境（第七个环境）：自动配置 MongoDB 官方软件源（apt/dnf/yum 三系，含公钥下载与审计）后安装 `mongodb-org`

**面板 UI**
- 修复菜单图标重复：服务管理、文件管理及「用户与安全」四个子菜单此前因图标键未映射全部回退为同一兜底图标，现各有专属图标
- 清理提示文案：403 页内部术语（ADR-018）、站点空态、防火墙状态卡重复前缀、环境卡片「安装后可配合「X」模块使用」软引导行等
- 环境卡片描述去除模块括注；`/env/env/list` 响应移除 `relatedModule` 字段

**其他修复（随本版带出）**
- CLI / 服务端按已安装服务解析数据目录，不再依赖启动时的工作目录
- 证书：已有导入证书的域名允许发起 ACME 接管（CERT_003 语义修正）
- 证书页补充说明：导入证书为何不显示「更新证书」按钮
- 安装脚本：中英双语交互选择；大陆服务器下载路径友好化（镜像前缀 + 版本固定）

### 安装与升级

- **新安装**：`curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | bash`
- **从 v0.1.1 / v0.1.2 升级**：服务器上重跑同一条命令即可（自动下载最新版、sha256 校验、原地替换二进制并重启 systemd 服务；数据目录 `/var/lib/dougong` 不动）
- **国内服务器**（github 直连易被重置）：`DOUGONG_MIRROR=https://ghproxy.com sudo -E bash install.sh`；镜像不代理 API 时可固定版本：`DOUGONG_VERSION=v0.1.3`
- 数据库迁移 010（env_type 枚举扩 MongoDB）随启动自动执行

### 升级后建议验证

1. 环境管理页对已装 nginx 执行 启用/停用/启动 不再报错
2. 未安装的环境显示灰「未安装」而非橙「探测不可用」
3. MongoDB 安装全链（源代配 → 安装 → mongod 服务实况）
4. 若此前自装 docker-ce：Docker 卡片应显示已安装

## v0.1.2 - 2026-11-16

（本版 tag 曾按用户指示强制重指向，包含下列全部内容）

- 新增**环境管理**模块：nginx / Apache / Docker / MySQL / Redis / PHP-FPM 六环境安装·升级·卸载（apt 与 dnf/yum 双包管理器，异步任务台账）
- **站点列表聚合**：同配置文件的 80/443 server 块合并为一条目，可展开块清单
- **证书增强**：新增更新/替换证书；DNS-01 自动化验证（Cloudflare / 阿里云 DNS / DNSPod 凭证管理、自动 TXT、泛域名证书）
- **面板 IA 重构**：顶栏显示当前页标题；侧栏新增「用户与安全」分组（用户/会话/审计/个人安全，修复此前不可达）；设置页四分组重排；首启/登录页 dark mode 完整适配与文案净化
- 新增服务端管理 CLI：`dougong status / info / reset-password / set-port / entrypath / service`
- 数据库迁移 008/009；升级方式同上（重跑 install.sh）

## v0.1.1 - 2026-11-16

- 修复登录后侧栏整体消失（后端叶子菜单 `children:null` 挡崩前端渲染）
- CLI 优化：默认静默 gin 调试横幅（`DOUGONG_DEBUG=1` 恢复），新增 `dougong version`

## v0.1.0 - 2026-11-16

首个发布版本：单二进制面板（监控 / 服务 / 文件 / 网站 / 数据库 / 终端 / 防火墙 / 容器 / 计划任务与备份 / 账户与安全 十一模块），Linux amd64/arm64，一键安装脚本。
