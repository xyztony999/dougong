# D0 增量澄清 · v0.7.1 环境包管理（env-mgmt 包与扩展增量）

| 属性 | 值 |
|------|-----|
| 版本 | v1.2 |
| 状态 | **已拍板**（2026-12-09 用户经 Gate 1 逐项选择确认 Q1~Q9，并确认增补选择 Q10/Q11）：Q1/Q2/Q4/Q5/Q6 采推荐口径；**Q3/Q7/Q8/Q9 四项用户改选**（面板代装 bun/pnpm、卸载警示按实际使用情况判断、指定版本本轮纳入、非 Linux 隐藏页签）——本文档与下游 api/prd/PageSpec/BA/AA/FL/domain-model 已按裁决增补，进入代码阶段 |
| 最后更新 | 2026-12-09（v1.2 用户裁决落实：Q3 面板代装 bun/pnpm〔经 npm 安装，Q10〕、Q7 卸载警示按实际使用情况判断〔新增两条进程内读契约〕、Q8 指定版本本轮纳入〔五通道，Q11；新增版本列表接口与 ENV_013〕、Q9 非 Linux 隐藏「包与扩展」页签〔profile 增 packageSupported〕；v1.1 Gate 1 主会话复核订正并入——Q1/Q2/Q5/Q7 推荐口径按实机只读核对与代码实况补正；v1.0 首次生成同日） |
| 输入 | 用户原话（v0.7.1 增量需求）：「环境管理里面，像 php 可以管理插件安装啊，python 的 pip 管理啊，node 的 npm、bun、pnpm 包等好用的管理功能也给加进去啊」；prd-env-mgmt.md v1.8、api-env-mgmt.md v1.8、BA/AA/FL env-mgmt v1.6、PageSpec admin/readonly v1.7、domain-model.md v1.31、04-business-enum.md；后端实况（internal/adapter/envpack/gateway.go·versions.go、internal/adapter/toolx/gateway.go、internal/service/envmgmt/{service,worker,dto,config}.go、internal/api/envmgmt/module.go、internal/errcode/envmgmt.go、internal/store/migrations/）；前端实况（frontend/src/views/env-mgmt/detail.vue 四页签）；**用户裁决（2026-12-09，Gate 1 选择题五轮）与本机 WSL 隔离目录实测（bun 1.4.3 / pnpm 12.14.0 / npm 11）、服务器只读核对（pip 24 `pip index versions` 输出形态）** |
| 下游 | prd-env-mgmt.md v1.9、api-env-mgmt.md v1.9、BA/AA/FL v1.7、PageSpec admin/readonly v1.8、domain-model.md v1.32、04-business-enum.md（package_manager 入池）、api-app-mgmt.md 与 api-db-tools.md（两条使用情况读契约的提供方跨模块登记，不升版本）——**本轮尚未落码未提交，用户裁决增补并入同一版本号（不另升版本），各文档更新记录以「用户裁决增补」标注** |

## 1. 现象（用户痛点）

面板环境管理目前只管「环境本体」：九环境的安装/升级/卸载/版本切换/配置文件/常用设置。但环境装好之后，日常运维高频动作发生在**环境里面的包一层**：

- PHP 装完 php-fpm，站点要用 redis/xdebug/intl 等扩展，只能 SSH 上去 `apt install php-redis` 手敲，还得记住各发行版包名差异；
- Python 装完，想给系统解释器装个工具包（ansible、awscli 之类），面板没有入口；
- Node 装完，面板自己会随装 PM2（npm 全局），db-tools 的 mongo-express 也是 npm 全局装的——用户想装/卸别的全局工具（yarn、typescript、pm2 的替代品等），同样只能 SSH。

宝塔等成熟面板在软件层提供 PHP 扩展安装与软件包管理；用户点名要求补齐（「好用的管理功能也给加进去」）。

**代码实况佐证（面板已有的能力零件，说明该增量是「收拢」而非「从零」）**：
- `envpack.NpmInstallGlobal`（npm install -g，含 --registry 镜像注入）已存在——Node 随装 PM2 在用；
- `toolx.NpmInstall/NpmRemove`（npm 全局精确版本装卸）已存在——db-tools 部署 mongo-express 在用；
- `toolx.PhpExtensions`（php -m 清单）已存在——db-tools phpMyAdmin 依赖检测在用；
- `envpack.ProbePipAvailable`（python3 -m pip --version）已存在——Python 就绪度在用；
- `envpack.ListVersions / InstallAtVersion`（发行版通道的版本列表与指定版本安装）已存在——环境本体的版本切换在用（⚠️A22），包级直接复用；
- PHP-FPM 目录条目的 ExtraPkgsByFamily（apt php-mysqli/mbstring/zip/gd/curl，rpm php-mysqlnd/mbstring/gd）就是「经发行版包管理器装 PHP 扩展」的既成先例。**Gate 1 代码对齐订正**：实机只读核对 Ubuntu 24.04 官方源无 `php-mysqli` 包（apt-cache policy 候选为 none），真实元包为 `php-mysql`——该随装项自 v0.1.15 起在 apt 系一直 best-effort 失败，代码阶段订正为 `php-mysql`。

缺的只是：统一的清单查看 + 用户可发起的安装/升级/卸载 + 指定版本 + 任务化与审计。

## 2. 目标

在既有 env-mgmt 模块内，为**已装环境**提供包/扩展级管理能力（环境设置页新增「包与扩展」页签）：

1. **PHP（php_fpm）**：扩展清单查看 + 扩展安装/升级/卸载（经发行版包管理器 php-* 扩展包通道）；
2. **Python**：pip 包清单查看 + 安装/升级/卸载（python3 -m pip 系统级通道）；
3. **Node.js（node）**：npm / bun / pnpm 全局包清单查看 + 安装/升级/卸载（按该环境实际检出的包管理器）；未检出的 bun / pnpm 可由面板经 npm 代装（用户裁决 Q3/Q10）。

**用户裁决增补的目标（2026-12-09）**：①五个通道（distro / pip / npm / bun / pnpm）都支持查看可用版本并**指定版本安装与切换**（含切到更旧版本，Q8/Q11）；②卸载面板依赖包的加重警示**按面板实际使用情况判断**——没用到就不提示（Q7）；③非 Linux（如开发机）**不显示**「包与扩展」页签（Q9）。

安全与工程纪律全程沿用既有口径：外部命令一律字面量参数数组（R-08）、服务端校验全部输入（R-14）、变更留审计（R-03）、异步任务四态机与在途互斥（⚠️A3 同构）、只读边界（ADR-018：清单与版本列表两角色可看、变更 admin 专属）、不执行下载即运行的脚本、不改写用户的 shell 配置（面板自己运行的命令用注入环境变量的方式适配，Q10）。

## 3. 范围

**IN（本轮做）**：

| # | 能力 | 说明 |
|---|------|------|
| 1 | 包/扩展清单查看 | php_fpm / python / node 三类环境；两角色同等可见（ADR-018）；实时探测零台账（包管理器/pip/npm 元数据为事实源，与环境实况投影同哲学） |
| 2 | 包安装（单包；可指定版本） | admin；异步任务；不指定版本=装最新版，指定版本=装该版本（已装包则是切换，可新可旧）——**用户裁决 Q8：指定版本本轮纳入** |
| 3 | 包升级（单包） | admin；异步任务；升级到该通道最新版（Q4 纳入，恒单包） |
| 4 | 包卸载（单包 + 清单多选批量） | admin；强确认；面板依赖包加重警示不硬阻断——**警示按面板实际使用情况判断，没用到不提示（用户裁决 Q7）** |
| 5 | 包任务台账 | 新表 env_package_task（四态机同构复用 env_task_status 取值域）；输出尾部、发起者、重启恢复、两角色可看；记录目标版本（未指定为空） |
| 6 | 在途互斥 | 同环境+同包管理器互斥；与环境级任务（env_install_task）同环境双向互斥（Q5） |
| 7 | 审计 | env_package_install_started / env_package_upgrade_started / env_package_uninstall_started / env_package_task_finished（沿 env_ 前缀风格；指定版本的发起审计 detail 含 version） |
| 8 | 可用版本查询 | **用户裁决 Q8/Q11**：五通道版本列表（两角色可看；相对当前版本的新旧关系由服务端给出；联网查询——用户打开版本选择时才查，属用户主动触发的 R-09 例外） |
| 9 | bun / pnpm 代装 | **用户裁决 Q3/Q10**：node 环境未检出的 bun/pnpm 在页签内提供「安装」入口——经 npm 全局安装（npm 包 `bun` / `pnpm`，镜像沿 tools.npm_registry），复用包安装任务、台账与审计 |
| 10 | 非 Linux 页签隐藏 | **用户裁决 Q9**：非 Linux 不渲染「包与扩展」页签（环境概要下发 packageSupported=false）；接口侧仍如实拒绝，不虚构 |

**OUT（本轮不做，逐项给理由）**：

| # | 事项 | 理由与归属 |
|---|------|-----------|
| 1 | pecl 通道安装 PHP 扩展 | pecl 安装常态需要源码编译与 build 工具链（phpize/make），与既有 OUT-1「源码编译安装不做」直接冲突；且 pecl 产物绕过包管理器数据库，卸载/升级不可台账化。PHP 扩展只走发行版包通道（Q1） |
| 2 | 用户级包（pip --user、npm 项目级依赖、bun/pnpm 项目级） | 面板以 root 运行，「--user」语义含糊（root 的 user site 无运维意义）；项目级依赖（requirements.txt / node_modules）归 app-mgmt 应用语义层，本模块只管系统级/全局级（Q6） |
| 3 | 包版本钉死安装（pip pkg==1.2.3、npm pkg@x.y.z、apt pkg=ver） | **用户裁决（2026-12-09）：自 OUT 转入 IN-2/IN-8**——首批即支持指定版本安装与切换（五通道，Q8/Q11）；原「成本高、需求未点名」的判断经用户点名后不再成立。**与既有能力区分**：db-tools 的 npm 全局精确版本安装（mongo-express 钉版本）是工具部署通道内部机制，与本轮包管理入口互不影响 |
| 4 | 批量安装 / 批量升级 | 多包一次装的依赖解析、部分失败语义（3 个装成 2 个）难如实表达为单一任务终态；单包操作已覆盖高频场景；卸载批量保留（不引入新依赖、风险可控，Q4） |
| 5 | 包级「有可升级版本」检测（pip list --outdated / npm outdated） | 需要联网逐包查询 registry，慢（数十包可达分钟级）且与「检测只读不联网」的既有 C5 纪律（⚠️A21 环境级检测只读本机索引）不一致；用户要升级直接点「升级」即可（升级到最新语义），无需先检测。**与 IN-8 的区分**：版本列表是用户打开某个包的版本选择时才查这一个包，不是清单页自动逐包检测 |
| 6 | bun / pnpm 自身的镜像源配置 | **用户裁决修订（2026-12-09）**：bun/pnpm **本体的安装**自 OUT 转入 IN-9（经 npm 代装，下载走 npm 源配置）；**bun/pnpm 自身的源配置仍不做**（不代写 bunfig.toml / .npmrc，bun/pnpm 命令不注入镜像参数） |
| 7 | 其余六环境（nginx/apache/docker/mysql/redis/mongodb）的模块/插件管理 | nginx 动态模块、MySQL 插件、Redis 模块等各有一套加载与配置语义，超出「包管理器清单装卸」通道能力，需求未点名；目录扩展走面板版本迭代（⚠️A1 同构） |
| 8 | 卸载面板依赖包的硬阻断 | 面板无法可靠判断包是否仍被用户自有进程使用（如用户自建的 pm2 进程）；沿环境卸载「知情决策不硬阻断」口径（⚠️A6），以加重警示替代——警示按面板自身使用情况判断（用户裁决 Q7，IN-4） |
| 9 | Windows / 无包管理器环境支持 | 沿既有 OUT-10 与 ENV_001 退化口径：**非 Linux 不显示「包与扩展」页签（用户裁决 Q9，原为「页签保留、接口如实报错」）**；接口侧仍如实拒绝 ENV_001/ENV_009，不虚构 |
| 10 | 包清单导出、包依赖树查看 | 低频；依赖关系展示需要各管理器额外查询（npm ls 全树/pip show），首批清单只呈现 名称+版本 |

## 4. 拍板问题（Q1~Q11；2026-12-09 用户经 Gate 1 逐项选择确认，结论见各节「裁决」）

### Q1 PHP 扩展：清单来源与安装通道

**问题**：扩展清单从哪读（`php -m`？pecl list？apt 已装 php\*- 包查询？）；安装走什么通道（apt/dnf？pecl 是否纳入？）。

**口径（已拍板）**：
- **管理对象 = 发行版 php-\* 扩展包**（apt/dnf/yum 通道，与环境本体安装同通道同纪律）：安装 = `apt-get install php-<名>`（rpm 系同构），卸载 = remove，升级 = 索引刷新后 --only-upgrade / dnf update。ExtraPkgsByFamily（apt 元包 php-mysql 等）即既成先例——清单里原写的 `php-mysqli` 并非 Ubuntu/Debian 官方源包名，见 §1 代码对齐订正；
- **清单来源 = 已安装的 php-\* 扩展包查询**（dpkg-query / rpm -qa，带版本；**apt 系查询带 Status 字段只留已装两态**——实机只读核对 Ubuntu 24.04：`dpkg-query -W 'php-*'` 会把「已知但未装」的包名一并返回〔一台机器 114 行里 98 行状态为 unknown ok not-installed〕，不过滤就会列出几十个没装的扩展），编译期排除清单滤掉运行时基础包（php-common、php-cli、php-fpm、phpX.Y-common/cli/fpm 等——主包卸载属「环境卸载」不属扩展管理，且基础包不可经本页签卸载、服务端拒绝）；**apt 系只呈现带版本段的真实扩展包 phpX.Y-<名>，不带版本段的元包（php-<名>，如 php-mysql→php8.3-mysql）不单列**（元包是指向真实包的空壳，单列会让同一扩展出现两行、卸掉空壳后扩展还在——实机 php-curl 与 php8.3-curl 并存）；rpm 系无元包层、按名全列；实机模拟核对（apt-get -s，不改系统）：卸载真实包 php8.3-curl 连同元包一并移除、只卸元包则真实包仍在、卸载基础包 php8.3-common 连锁移除 15 个包（整个 PHP）——分别是「元包不单列」「基础包不可经本页签卸载」的依据；
- **`php -m` 已加载扩展作为页签顶部参考展示**（只读 chip 清单，沿 toolx.PhpExtensions 口径：30s 超时、小写归一、段标题剔除；php CLI 缺席时参考区不显示、不影响包清单）——标注「已加载扩展含内置组件，内置扩展不能单独卸载」；
- **不做扩展名↔包名智能映射**（mysqli→php-mysql 这类映射因发行版/版本而异，维护性差）：安装弹窗用户输入包名（约定 `php-` 前缀，placeholder 示例 php-redis），包不存在时包管理器如实报错、输出尾部呈现；
- **pecl 不纳入**（OUT-1，理由见范围表）。

**理由**：包管理器数据库是唯一可装卸对称、可版本呈现、可审计的事实源；`php -m` 混入内置模块（Core/date/json 等）无法卸载，直接作为管理清单会造成「列表里有但卸不掉」的虚假 affordance。

**裁决（2026-12-09）**：用户采本口径（含 Gate 1 订正的 apt 系清单规则与基础包卸载拒绝）。

### Q2 Python：pip 口径（哪个 pip、是否 --user、PEP 668）

**问题**：系统 pip3 还是按环境的 `python3 -m pip`？是否 --user？Debian 12+/Ubuntu 24.04+ 的 PEP 668 externally-managed 限制怎么处理？

**口径（已拍板）**：
- **`python3 -m pip`**（系统 python3 单版本——本模块 Python 环境即发行版仓库 python3，与 ProbePipAvailable 既有探测口径一致；不依赖 pip3 独立可执行名）；
- **系统级安装，不用 --user**（面板 root 运行，--user 落 /root/.local 无运维意义；venv 内包归 app-mgmt 应用语义，OUT-2）；
- **清单** = `python3 -m pip list --format=json --disable-pip-version-check`（解析容错：剥离 pip 可能前置输出的警告行再取 JSON）；
- **PEP 668**：探测 python3 自报的标准库目录（`python3 -c 'import sysconfig; print(sysconfig.get_path("stdlib"))'`）下的 `EXTERNALLY-MANAGED` 标记文件，存在时，install/uninstall 命令**自动附加 `--break-system-packages`**（面板定位=系统级运维工具，root 责任自担，与宝塔实机行为一致）；确认弹窗与任务输出如实注记「该系统的 Python 受发行版保护，面板以系统级方式安装」——探测结论经清单响应 `externallyManaged` 字段下发，供确认弹窗渲染；标记不存在时不附加（Gate 1 订正：原写固定 glob `/usr/lib/python3.*/`，漏掉 Fedora/RHEL 系的 `/usr/lib64/python3.X/` 布局，python3 不在 /usr 前缀时又会误判）；
- pip 不可用（pipAvailable=false，v0.1.15 前存量主机）→ ENV_009 如实拒绝，提示「先升级 Python 环境补齐 pip」（既有升级补装机制 FR-09/ExtraPkgs）。

**理由**：--break-system-packages 是敏感项故单列请用户确认。

**裁决（2026-12-09）**：用户选「自动附加并提示」（备选「拒绝并引导用 venv」会让 Debian 12+ 上本功能整体不可用，与「好用的管理功能」诉求相悖；面板如实警示 + 审计留痕是折中）。

### Q3 Node：npm/bun/pnpm 检出与多管理器并存 UI

**问题**：三个包管理器怎么检出？并存时 UI 怎么选？全局（-g）还是项目级？

**口径（已拍板；第三条为用户改选）**：
- **管理对象 = 全局包**（npm ls -g / bun 全局 / pnpm -g；项目级依赖归 app-mgmt，OUT-2）；
- **检出 = LookPath + --version**（npm 随 nodejs 供给恒有（⚠️A16）；bun/pnpm 检出才纳入管理）；检出的管理器进入 `package_manager` 可用集，版本号随清单响应下发；
- **bun/pnpm 未检出时面板可代装**（用户改选「面板代装」，原推荐「不代装」不采纳）——做法见 Q10；代装入口在页签内，仍走包安装任务与既有互斥、台账、审计；
- **多管理器并存 UI = 页签内二级页签（NTabs 子页签：npm / bun / pnpm）**，只显示检出的；单管理器（常态：只有 npm）不渲染选择器；切换子页签重拉对应清单；**不做跨管理器聚合视图**（同名包在 npm 与 pnpm 全局各装一份是常态，聚合会制造「卸了还在」的错觉）；
- manager 参数服务端校验：node 环境仅接受 npm/bun/pnpm 且必须检出可用（否则 ENV_009）；
- npm 安装沿既有 `NpmInstallGlobal`（--no-audit --no-fund --registry tools.npm_registry 镜像）；bun/pnpm 命令不注入镜像（其自身源配置不做，OUT-6）；
- **pnpm 全局命令的运行环境**：pnpm 的全局目录由 `PNPM_HOME` 决定，全局 `add/remove` 还要求其 bin 目录在 PATH 里——面板运行的每条 pnpm 全局命令统一注入（Q10「运行环境注入」一条），不依赖服务进程的登录环境；
- bun/pnpm 的清单命令输出格式随版本漂移（bun pm ls -g 无稳定 JSON）：**bun 清单解析文本输出、pnpm 清单用 --json**；解析失败 → 空清单 + note 如实（不虚构），输出格式归实机验证待对齐项。**本机 WSL 隔离目录实测（bun 1.4.3 / pnpm 12.14.0，2026-12-09）**：bun `pm ls -g` 为「首行全局目录与计数 + 每行『│ 名@版本』」纯文本、`--json` 不生效、scoped 包形如 ` @eslint/js@10.0.1`（按最后一个 @ 切分）、**全局目录里一个包都没有时退出码 1 且报 No package.json was found——按空清单处理，不报错**；pnpm `list -g --depth=0 --json` 输出为**数组**（含 path/private/dependencies），空目录时 dependencies 为空对象、退出码 0。

**裁决（2026-12-09）**：用户改选「面板代装 bun/pnpm」；其余（全局包、二级页签、不聚合、npm 镜像沿既有配置）采本口径。

### Q4 操作集：是否含升级、是否批量

**问题**：list / install / uninstall 之外，upgrade 纳不纳？批量纳不纳？

**口径（已拍板）**：
- **升级纳入（单包）**：三通道升级都是既有安装命令的同形变体，成本可控——pip `install -U <pkg>`、npm `install -g <pkg>@latest`（bun `add -g`/pnpm `add -g` 重装即升级）、distro 通道 apt `--only-upgrade` / dnf·yum `update`（先刷新索引，⚠️A4 同构语义）；任务 action=upgrade；升级恒到最新版（要指定版本走安装入口，Q8）；
- **批量：安装/升级单包，卸载支持清单多选批量**（二选一结论=「单条为主 + 卸载多选」）：卸载不引入新依赖、部分失败语义可用「逐包串行执行、任一失败任务 failed、已成功不回滚如实呈现」表达（输出环逐包 [pkg <名>] 注记）；批量安装/升级的部分成功语义无法压缩为单一终态且依赖解析相互影响，OUT-4；
- 批量卸载审计 detail 含包名数组；发起审计一次、终态审计一次（不为每包单独记审计——任务是审计对象，与既有 env_task_finished 粒度一致）。

**裁决（2026-12-09）**：用户选「单包装升 + 批量卸载」。

### Q5 任务台账与在途互斥：复用 env_install_task 还是新表

**问题**：包操作任务记到哪？与环境级安装/升级/卸载任务怎么互斥？

**口径（已拍板）**：**新表 env_package_task（迁移 027_env_package_task.sql，纯建新表无表重建）+ 双层互斥**。

- **新表而非复用，理由**：①先例——db-tools（tool_deploy_task）、app-mgmt（app_task）与 env_install_task 同构四态机但各自独立建表（枚举池「平行不合并，沿 backup_run_status 独立先例」），域内新增第二台账沿同一先例；②寻址维度不同——包任务按 envType+manager+包名 三维，复用则须给 env_install_task 加 manager/package_names 两列并把 action CHECK 扩值（表重建迁移），既污染「环境变更任务」语义，又让环境列表在途标记（runningTaskId 按 env_type 归组）混入包任务；③互斥粒度不同——环境级是同 env_type 唯一在途（I-01），包级需要「同环境+同管理器」粒度（npm 与 bun 全局目录不同可并行；pip 与 apt 无共享锁），塞进同一张表会让 InFlight 查询语义分裂；
- **表结构**：与 env_install_task 同构（id/env_type/manager/action/status/output_tail/error/requested_by/四时间戳；package_names TEXT JSON 数组——单包操作一项，批量卸载多项；**version TEXT——目标版本，未指定为空串（用户裁决 Q8 增补列）**；env_type CHECK 收窄为 php_fpm/python/node 三值，manager CHECK 五值，R-14 数据库层兜底）；**无 bootstrap 两列**（包任务不触发安装后配置就绪引导——引导仅数据库环境本体 install/upgrade，D-15 不变）；
- **状态机与动作枚举复用**：status 取值域 = env_task_status（pending/running/succeeded/failed，四态机同构、终态不可逆、重启恢复 running→failed「面板重启中断」、pending 一并终态化——RecoverInFlight 同构扩展扫新表；Gate 1 代码对齐：现有 FailRunningAll 实况只处理 running，与 worker 注释「pending 一并终态化」不符——遗留 pending 会永久占住该环境互斥且界面无法清除，本轮两表一并修正）；action 取值域 = env_task_action（install/upgrade/uninstall）——**同域复用取值域，不另立 package_task_status/package_task_action 枚举**（区别于 db-tools 跨域独立先例：包任务在 env-mgmt 域内，枚举池仅注记承载表扩展，避免同域同值枚举增殖）；
- **互斥双层**：①**包级**——同 env_type+manager 存在 pending/running 包任务 → 拒绝（新错误码 ENV_011，data.taskId）；不同 manager（npm vs bun）可并行；②**环境级双向**——创建包任务时检查 env_install_task 同 env_type 在途 → 拒绝（复用 ENV_003，data 增 taskScope:"env"）；创建环境任务时检查 env_package_task 同 env_type 在途（任一 manager）→ 拒绝（ENV_003，data 增 taskScope:"package"）。**既有 createTask 的互斥判定需扩展为跨两表查询**（同事务内，SQLite 单写者串行原子性不变，I-01 语义扩展）；
- **dpkg 锁兜底**：即便互斥被绕过（面板外并发），apt/dpkg 自身锁会让后到命令失败、任务 failed 输出尾部如实呈现——互斥是 UX 前置（避免晦涩的 lock 报错），不是唯一防线；
- **worker 复用既有形态**（goroutine 创建即触发、输出环 200 行、PKG_OP_TIMEOUT=600s 经 envpack 统一 run 通道、清单类只读命令 30s 沿 QUERY_TIMEOUT 量级）；包任务链**不含**仓库代配/索引刷新（distro 通道升级与指定版本安装除外）/引导/PM2 随装步骤。

**迁移号**：021~026 已用（024 留空不复用，firewall v1.30 既有口径）→ **027_env_package_task.sql**。

**裁决（2026-12-09）**：用户选「独立任务表 + 双层互斥」；重启恢复口径选「含遗留等待任务」（修正既有 FailRunningAll 与其测试）。

### Q6 安全：包名校验、层级限定

**口径（已拍板）**：
- **包名白名单正则（编译期，逐 manager）**，进入 argv 前收窄（R-08 同 VERSION_PATTERN/ValidPkgVersion 先例）；不合 → AUTH_012 field=packageName：
  - pip：`^[A-Za-z0-9]([A-Za-z0-9._-]*[A-Za-z0-9])?$`（PEP 503 规范名，不含 extras/版本说明符，≤128 字符）；
  - npm/bun/pnpm：`^(@[a-z0-9-~][a-z0-9-._~]*/)?[a-z0-9-~][a-z0-9-._~]*$`（含 scoped 包，≤214 字符）；
  - distro（PHP 扩展）：`^php([0-9.]+)?-[a-z0-9][a-z0-9.+-]{0,63}$`（php-<名> 或版本化 phpX.Y-<名>）；
- **版本串白名单**（用户裁决 Q8 增补）：指定版本复用环境本体的 VERSION_PATTERN（`^[A-Za-z0-9][A-Za-z0-9.+:~_-]{0,63}$`，D-23 先例），不合 → AUTH_012 field=version；
- **首字符恒非 `-`**（包名与版本串正则的共同性质）——杜绝 argv 选项注入（如 `--registry=恶意源`、`-U`）；命令形态仍一律字面量参数数组、不经 shell（R-08），distro 通道沿用 `apt-get -y --force-confdef --force-confold` 无人值守三保险（D-05 实机教训）；
- **只允许系统级/全局级**（Q2/Q3 已定）：pip 无 --user、npm/bun/pnpm 恒 -g、PHP 恒系统包——不提供层级选择参数（请求里没有的选项用户就注入不了，R-14 服务端校验 manager 与环境组合合法）；
- 卸载/升级前置校验包已安装（清单来源同查询；未装 → ENV_012 如实拒绝，非静默成功——幂等语义沿环境卸载 ENV_004 先例）。

**裁决（2026-12-09）**：用户选「白名单 + 只允许系统级」。

### Q7 卸载保护：面板自身依赖怎么办

**问题**：PM2（app-mgmt Node 项目托管）、mongo-express（db-tools）、phpMyAdmin 依赖的 PHP 扩展都在可卸载清单里。保护还是强确认？

**口径（已拍板；第三条为用户改选）**：**不硬阻断，面板依赖包加重警示——警示按面板实际使用情况判断**（知情决策，沿 ⚠️A6 环境卸载口径）：

- **编译期「面板依赖包清单」**（非用户可配，随面板版本更新）——包与它影响的面板功能、警示文案：
  - node/npm → `pm2`（「PM2 由面板随 Node 安装，用于应用管理的 Node 项目托管；卸载后 Node 项目将无法启动，可在环境管理升级 Node 补装」）、`mongo-express`（「mongo-express 是数据库工具集成部署的组件；卸载后该工具不可用，可到数据库工具页重新安装」）、`npm`（「npm 是 Node 自带的包管理器；卸载后无法再管理全局包，重新安装 Node 可恢复」）、`bun` / `pnpm`（「{name} 是经 npm 安装的包管理器；卸载后用它装的全局包无法再经面板管理，重新安装可恢复」——用户裁决 Q3 增补）；
  - php_fpm/distro → PHP 的 mysql 系·mbstring·zip·gd·curl 扩展，**按去版本段后的扩展名匹配**（apt 真实包 phpX.Y-mysql、元包 php-mysql；rpm 系 php-mysqlnd、php-pecl-zip。Gate 1 订正：原按完整包名 `php-mysqli` 等匹配，会漏掉带版本段的真实包，且 `php-mysqli` 并非 Ubuntu/Debian 官方源包名）（「该扩展是数据库工具 phpMyAdmin 的运行依赖；卸载后 phpMyAdmin 将不可用」）；
  - python/pip → `pip`、`setuptools`（「卸载后 Python 包管理本身将不可用」）；
- **在用判定（服务端，清单接口生成 warning 时逐包执行；用户改选「按实际使用情况判断」，原推荐「编译期清单命中即警示、不做跨模块动态检测」不采纳）**：
  - `pm2` 在用 ⇔ 应用管理里存在 Node 项目（经 app-mgmt 读契约 HasNodeProjects）；
  - `mongo-express` 在用 ⇔ 数据库工具 mongo-express 已部署（经 db-tools 读契约 ToolDeployed）；
  - PHP 扩展在用 ⇔ 数据库工具 phpMyAdmin 已部署（同上）；
  - 包管理器自身与本体（`npm`、`pip`、`setuptools`、`bun`、`pnpm`）恒在用——面板的包管理能力本身依赖它们；
  - **读契约不可用或读取失败 → 保守按「在用」处理**（宁多警示不漏警示）；
- **两条进程内读契约（新增，消费方定义、main 装配注入——沿 BootstrapAfterInstall OHS 先例）**：env-mgmt 定义 `PanelUsageGateway { HasNodeProjects(ctx) (bool, error); ToolDeployed(ctx, toolType string) (bool, error) }`；提供方——app-mgmt `HasNodeProjects`（新增读方法：应用档案中 runtime=node 的条目数 ≥1）、db-tools `ToolDeployed`（新增读方法：工具档案存在即已部署）；Go 包依赖方向不变（仍为 app-mgmt/db-tools → env-mgmt，env-mgmt 不 import 对方包，避免环形导入）——**这是本增量唯一新增的跨模块依赖，用户知悉并选择**；
- 警示文案由服务端随清单下发（清单响应 packages[].warning，在用且命中为文案、否则 null——清单、在用判定与文案单点维护，前端只呈现不复制）；命中警示呈现于卸载确认弹层（NAlert warning），**服务端不拒绝**；审计 detail 不单独记「命中警示」（确认交互归前端，与环境卸载风险提示呈现记录同粒度——detail 含包名即足）；
- 通用卸载确认：单包 NPopconfirm（写明包名与「将立即卸载」）；批量 NModal 列出全部包名；
- 卸载后 app-mgmt PM2 就绪度探测 / db-tools 依赖检测如实呈现缺位并各自引导补装（其既有机制）。

**理由**：用户要的是「没用到就别拿警示打扰」——静态清单命中即警示在没部署 phpMyAdmin、没有 Node 项目的主机上会产生三条以上无意义的加重确认；代价是多一层对 app-mgmt/db-tools 档案的只读依赖（进程内、无 HTTP、不持对方聚合根 ID）。

**裁决（2026-12-09）**：用户改选「按实际使用情况判断」；「基础包卸载直接拒绝」采本口径。

### Q8 升级与版本钉死的边界

**口径（已拍板；用户改选）**：升级=各通道「装到最新」单包动作（Q4 已纳入）；**指定版本（指定版本安装与切换到更旧版本）本轮纳入**——原推荐「版本钉死 OUT，用户确需钉版本可 SSH 自助」不采纳，理由（各管理器版本清单查询 + 比较呈现成本高且需求未点名）经用户点名后不再成立。落地口径：

- **新增接口 `GET /env/package/versions`**（两角色可看；query envType/manager/packageName）：返回该包在当前通道的可用版本列表（新→旧，上限 100）、当前已装版本、每项相对当前版本的新旧关系（newer / same / older / null）与最新版本；**联网查询**——用户在安装弹窗里点「查看可用版本」时才查这一个包（R-09 用户主动例外，与安装同判；清单页不自动逐包检测，OUT-5 不变）；
- **各通道版本来源**（用户确认「全部五种通道」，Q11）：distro → 复用环境本体的 `apt-cache madison` / `dnf|yum list --showduplicates --cacheonly`（只读本机索引，不联网）与 dpkg / rpm 版本比较（D-23 既有能力）；pip → `python3 -m pip index versions <pkg>`（沿 pip 自身的源配置；输出为「包名 (最新版)」+「Available versions: …」，服务器只读核对 pip 24.0 确认；**包不存在与源不可达是同一句报错 No matching distribution found，失败原因只能如实合写**）；npm/bun/pnpm → 面板直连 npm 源的包元数据（`GET {源地址}/{包名}`，源=面板配置 tools.npm_registry，与 npm 安装命令同源；scoped 包的 `/` 转 `%2f`；404=源里没有这个包）——**不调用各管理器自己的查询子命令**：本机实测 bun 的 `bun pm view` / `bun info` 在没有 package.json 的目录直接报错，不可用于任意目录；
- **指定版本安装**：`POST /env/package/install` 增可选 `version`（白名单见 Q6）；命令形态 pip `install <pkg>==<ver>`、npm `install -g <pkg>@<ver>`、bun/pnpm `add -g <pkg>@<ver>`、distro 复用既有 `InstallAtVersion`（apt `pkg=ver` / rpm `pkg-ver`）；**已装包指定版本=切换**（可新可旧），任务 action 按实况判定（未装=install / 已装=upgrade——切到更旧版本也记 upgrade，沿 D-23 不扩枚举）；目标版本落台账（env_package_task.version）、任务输出环注记 `[version] <ver>`、发起审计 detail 含 version；「升级」动作不变（恒到最新）；
- **失败如实**：版本列表查不到 → 新错误码 ENV_013（data.reason）；指定版本在源里不存在 → 包管理器安装失败，任务 failed、输出尾部如实呈现（沿环境本体的同类场景）。

**裁决（2026-12-09）**：用户改选「本轮纳入」。

### Q9 Windows 开发机退化口径

**口径（已拍板；用户改选）**：**非 Linux 不显示「包与扩展」页签**——环境概要接口（`GET /env/env/profile`）新增布尔字段 `packageSupported`（Linux 且环境属于 php_fpm/python/node 三类为 true，其余 false），前端仅在该字段为 true 时渲染页签；开发机（Windows）上 Node/Python 的设置页回到只有「版本」一个页签，不再出现「包管理器不可用」的报错页。接口侧不变：非 Linux 上直调包管理接口仍按二进制探测如实拒绝（ENV_001/ENV_009，不虚构）；GOOS 判定只出现在 profile 这一个字段上（原推荐「页签保留、如实报错、零 GOOS 特判」不采纳）。

**裁决（2026-12-09）**：用户改选「非 Linux 隐藏页签」。

### Q10 bun/pnpm 代装方式（Q3 改选后的做法，2026-12-09 用户确认）

**口径**：**经 npm 安装**（备选「官方发布包下载 + sha256 校验落 /usr/local/bin」「执行官方安装脚本」不采纳——前者要为 amd64/arm64 各钉一份版本与校验值并随面板发版维护，后者是「下载即执行」且会改写 shell 配置，都不符合面板既有纪律）。

- **入口**：页签内未检出的 bun/pnpm 呈现「未检测到 pnpm」+「安装」按钮（admin；readonly 只见说明文字）→ 打开安装弹窗（包名锁定为 bun 或 pnpm、不可改；版本可选，Q8）→ 确认 → `POST /env/package/install {envType:"node", manager:"npm", packageName:"pnpm"}`；
- **本质是一次普通的 npm 全局包安装任务**：manager=npm、package_names=["bun"]、审计 env_package_install_started——零新接口、零新枚举、零新任务形态；装完后清单接口的 managers[] 里该管理器变为可用，二级页签出现；bun/pnpm 本体出现在 npm 清单里（同一 npm 全局前缀下），升级、卸载都在那一行操作（卸载警示恒在用，Q7）；
- **运行环境注入（pnpm）**：pnpm 的全局目录由 `PNPM_HOME` 决定，全局 `add/remove` 还要求其 `bin` 子目录在 PATH 里——本机 WSL 隔离目录实测（pnpm 12.14.0）：只设 PNPM_HOME 不改 PATH 时 `pnpm add -g` 报 ERR_PNPM_GLOBAL_BIN_DIR_NOT_IN_PATH，PNPM_HOME 未设置时同样因默认目录不在 PATH 而报错，两者都给齐后装/列/卸均正常；`pnpm list -g --json` 只需 PNPM_HOME。**面板运行的每条 pnpm 全局命令统一注入**：`PNPM_HOME`（服务环境已设置则原样使用，否则取 pnpm 自身默认目录 `<HOME>/.local/share/pnpm`；HOME 也取不到 → ENV_009，reason 写明「服务环境未设置 PNPM_HOME，无法确定 pnpm 全局目录」）+ PATH 前置 `${PNPM_HOME}/bin`；
- **不执行 `pnpm setup`**：实测 pnpm 12 的 `pnpm setup` 要联网下载约 24 MB 的独立可执行包（慢网下数分钟才下载一大半），其用途还包括改写当前用户的 shell 配置（pnpm 自身报错提示原文：Run "pnpm setup" to update your shell configuration）——两者都不是面板该替用户做的事；任务输出里以注记告知全局命令目录的位置，管理员要在终端里直接用 pnpm 全局命令时自行 `pnpm setup` 或把该目录加入 PATH；
- **bun 无需注入**：实测 `bun add -g` 开箱可用，全局目录 `<HOME>/.bun/install/global`、命令目录 `<HOME>/.bun/bin`，不改 shell 配置；命令目录同样默认不在 PATH，注记方式同上；
- **版本适配范围**：以上为 pnpm 12 / bun 1.4 的行为，更早版本的目录约定与报错形态可能不同（pnpm 9/10 的全局 bin 目录即 PNPM_HOME 本身）——归 prd 待对齐-9 实机验证项，解析与注入逻辑全注入化、伪执行器覆盖各版本分支。

### Q11 指定版本的支持范围（Q8 改选后的做法，2026-12-09 用户确认）

**口径**：**全部五种通道**（distro / pip / npm / bun / pnpm）都支持查看可用版本、指定版本安装与切换（备选「只 pip 和 npm 系」「只 pip」不采纳）——体验一致；distro 通道直接复用环境本体已有的版本列表与比较逻辑，新增工作量主要在 pip 与 npm 系三通道。

## 5. 跨模块约束与登记

| 模块 | 关系 | 说明 |
|------|------|------|
| app-mgmt | **读契约被消费（v0.7.1 用户裁决 Q7）+ 软警示被消费方向** | ①新增进程内读契约 `HasNodeProjects(ctx)`（应用档案中 runtime=node 的条目数 ≥1）——env-mgmt 卸载警示的在用判定消费（pm2 ⇔ 存在 Node 项目）；契约由消费方 env-mgmt 定义接口、main 装配注入，Go 包依赖方向不变；提供方登记 api-app-mgmt.md §5.1。②pm2 卸载影响 Node 项目托管：PM2 就绪度探测卸载后如实缺位，app-mgmt 创建 Node 项目拒绝并引导回环境管理升级补装——既有机制自动兜住 |
| db-tools | **读契约被消费（v0.7.1 用户裁决 Q7）+ 软警示被消费方向** | ①新增进程内读契约 `ToolDeployed(ctx, toolType)`（工具档案存在即已部署）——env-mgmt 卸载警示的在用判定消费（mongo-express ⇔ mongo_express 已部署；PHP 扩展 ⇔ phpmyadmin 已部署）；提供方登记 api-db-tools.md §5.1。②卸载后 mongo-express 工具实况探测、phpMyAdmin 依赖检测（php -m 比对）如实呈现缺位并引导补装——既有探测行为 |
| R-09 零外呼 | 例外语义登记 | pip install / npm·bun·pnpm install 联网拉取 registry 为**用户主动发起**的例外（与 app-mgmt pip 依赖安装、db-tools npm 下载、ACME 外呼同一例外语义）；**v1.2 增补：包版本列表查询（pip index versions / npm 源元数据）同样联网，用户打开版本选择时才查——并入同一例外**；清单查询（pip list / npm ls -g / dpkg-query）纯本机只读不外呼；面板零遥测不变 |
| account-auth | 遵奉 | R-02 会话+CSRF、R-03 审计（4 个新动作码）、ADR-018 只读边界（清单与版本列表两角色/变更 admin） |
| panel-core | 零变更 | 无新菜单行（承载于环境设置页页签内）、无新配置键（npm 镜像沿 tools.npm_registry 既有配置）；main 装配 +1 处（PanelUsageGateway 适配器注入 env-mgmt） |
| service-mgmt | 无涉 | 包操作不触碰 systemd 单元；PHP 扩展装卸后 php-fpm 服务**不自动重启**（新扩展经 php-fpm 重载才生效——界面包任务终态后提示「如需让扩展生效，请重启 PHP-FPM 服务」并给既有重启入口，不自动执行，沿 ⚠️A5 不强制联动口径）——**用户确认（2026-12-09）**：采「不自动重启」（备选「扩展安装成功后自动重启 php-fpm」有中断风险，不采纳） |

## 6. 验收口径（Gate 1 机械核验提示）

1. **文档级联完整**：D0（本文档）→ PRD v1.9（IN-14/FR-14/N2/OUT-16~23，OUT-18/21/9 三行按用户裁决改述）→ api v1.9（接口 16→**23**、D-27~D-**32**、ENV_009~**013**、迁移 027、网关契约扩展、profile +packageSupported、env_package_task +version 列）→ BA/AA/FL v1.7（BA 业务活动 11→12、AA 子模块 11→12〔C-14-06〕、FL admin 10→11 / readonly 6→7 菜单行）→ PageSpec admin v1.8（Action 16→**23**，S7 23/23；入口链路 10→**17**）/ readonly v1.8（只读 Action 7→**11** + 负空间 9→12 = **23** 全集）→ domain-model v1.32（+env_package_task 聚合根行、+version 列、第六部分软警示行改述为读契约消费）→ 枚举池（+package_manager 1 项；env_task_status/env_task_action 注记承载表扩展，零新状态枚举）→ api-app-mgmt / api-db-tools（两条读契约的提供方跨模块登记，不升版本）；
2. **编号接力无冲突**：错误码 ENV_009~ENV_**013**（现到 ENV_008）；审计码 env_package_* 4 个（现 11 个 env_* 码无重名）；迁移号 027（021~026 已用、024 留空不复用）；api 设计决策 D-27 起（现到 D-26）；PRD FR-14 起（现到 FR-13）、OUT-16 起（现到 OUT-15）、N2 行数 35→**46**（+11）；BA ⚠️A23 起（现到 ⚠️A22）；
3. **S7/S8 计数**：admin PageSpec Action=23 与 api 接口 23 一一对应；readonly 11 只读 + 12 负空间 = 23；字典 Key 6→7（+package_manager 五值）；
4. **口径一致性**：R-08 参数数组（包名与版本串白名单正则先于 argv）、OpTimeout=600s（变更命令沿 envpack run 通道）、只读清单 30s、在途互斥 ENV_003（taskScope 扩展）/ENV_011、重启恢复两表扫描、非 Linux 隐藏页签而接口仍如实拒绝、ADR-018 边界、审计发起+终态两段且 detail 含 manager/包名/版本；
5. **用户可见文案说人话**：页签名「包与扩展」；错误文案不出现内部术语（如「ENV_011」呈现为「该包管理器已有任务进行中」、ENV_013 呈现为「查不到可用版本」+ 原因）；PEP 668 警示写「该系统的 Python 受发行版保护，面板将以系统级方式安装」。

## 7. 拍板结论速览表（Q1~Q11）

| Q | 决策点 | 结论 | 状态 |
|---|--------|------|------|
| Q1 | PHP 扩展清单与通道 | 管理对象=发行版 php-* 扩展包（apt/dnf 通道）；清单=已装 php-* 包查询（滤基础包）+ php -m 参考展示；pecl OUT；不做扩展名↔包名映射 | ✅ 用户确认（采推荐口径，含 Gate 1 订正） |
| Q2 | Python pip 口径 | python3 -m pip 系统级、无 --user；PEP 668 → EXTERNALLY-MANAGED 标记存在时自动 --break-system-packages 并如实警示 | ✅ 用户确认「自动附加并提示」 |
| Q3 | Node 多管理器 | npm/bun/pnpm LookPath 检出、全局包（-g）、页签内二级页签选择、不聚合视图；**面板代装 bun/pnpm（改选）**；npm 镜像沿 tools.npm_registry | ✅ 用户改选「面板代装」 |
| Q4 | 操作集 | list/install/upgrade/uninstall；升级纳入（单包、装到最新）；批量仅卸载多选（逐包串行、任一失败任务 failed 不回滚） | ✅ 用户确认「单包装升 + 批量卸载」 |
| Q5 | 台账与互斥 | 新表 env_package_task（迁移 027）；状态/动作复用 env_task_status/env_task_action 取值域；互斥=同环境+同管理器（ENV_011）+ 与环境级任务同环境双向互斥（ENV_003 +taskScope）；重启恢复含遗留 pending | ✅ 用户确认「独立任务表 + 双层互斥」「重启恢复含遗留等待任务」 |
| Q6 | 包名校验与层级 | 逐 manager 白名单正则（首字符非 -）+ R-08 参数数组；只允许系统级/全局级；装卸前置已装校验（ENV_012） | ✅ 用户确认「白名单 + 只允许系统级」 |
| Q7 | 卸载保护 | 不硬阻断；面板依赖包清单命中**且面板实际在用**才加重警示——在用判定经两条进程内读契约（app-mgmt HasNodeProjects / db-tools ToolDeployed），读取失败保守按在用；基础包卸载直接拒绝 | ✅ 用户改选「按实际使用情况判断」 |
| Q8 | 版本钉死 | **本轮纳入**：新增版本列表接口（联网、用户打开版本选择时才查）+ install 可带 version（已装即切换，可新可旧；目标版本落台账） | ✅ 用户改选「本轮纳入」 |
| Q9 | 非 Linux 表现 | **隐藏「包与扩展」页签**（profile.packageSupported=false）；接口仍按二进制探测如实拒绝 | ✅ 用户改选「非 Linux 隐藏页签」 |
| Q10 | 代装方式 | 经 npm 安装（npm 包 bun / pnpm，复用包安装任务与 npm 源配置）；pnpm 命令注入 PNPM_HOME 与 PATH、不执行 pnpm setup；bun 无需注入 | ✅ 用户确认「用 npm 安装」 |
| Q11 | 版本指定范围 | 全部五种通道（distro 复用环境本体既有能力；pip index versions；npm 系查 npm 源元数据） | ✅ 用户确认「全部五种通道」 |

## 更新记录

| 版本 | 日期 | 更新说明 |
|------|------|---------|
| v1.2（代码对齐订正，不升版本） | 2026-12-10 | Gate 2 用户确认（报告 05-reports/gate2-v071-env-packages-2026-12-10.md）：①npm 缺席时的清单口径——Q3 前提「npm 随 nodejs 恒有」（⚠️A16）未覆盖 npm 被卸载的情形（本功能对卸载 npm 仅警示不拒绝）；清单请求省略 manager 且默认管理器未检出时退到检出的候选管理器（变更类接口不回退），代装「安装」入口仅在 npm 自身可用时出现；②Q2 包名白名单首字符类收窄为不含连字符（与「首字符恒非 -」一致）；③Q1「不带版本段即元包」规则登记局限（个别真实库包同形态会被隐藏）；④实现层已接受的呈现偏差（二级页签 segment 型等）见 PageSpec 与 api 的代码对齐订正 |
| v1.2 | 2026-12-09 | 用户裁决落实（Gate 1 选择题五轮确认；本轮尚未落码未提交，增补并入原版本号）：①Q3 改选「面板代装 bun/pnpm」+ 新增 Q10 代装方式（经 npm 安装；pnpm 命令注入 PNPM_HOME 与 PATH、不执行 pnpm setup——本机 WSL 隔离目录实测为据）；②Q7 改选「按实际使用情况判断」——新增两条进程内读契约（app-mgmt HasNodeProjects / db-tools ToolDeployed，消费方定义接口、main 装配注入，Go 包依赖方向不变）、读取失败保守按在用；③Q8 改选「本轮纳入」+ 新增 Q11 范围（五通道）——新增接口 GET /env/package/versions、install 可带 version、env_package_task +version 列、新错误码 ENV_013、版本串白名单；④Q9 改选「非 Linux 隐藏页签」——profile +packageSupported；⑤IN +3（可用版本查询 / 代装 / 页签隐藏）、OUT-3/6/9 三行改述为已转入或收窄；⑥§5 跨模块约束改述（app-mgmt/db-tools 新增读契约提供方登记，R-09 例外并入版本列表查询，php-fpm 不自动重启经用户确认）；⑦§6/§7 计数与结论表更新；下游文档同步「用户裁决增补」（api D-31/D-32、prd FR-14/N2、PageSpec 入口链路与弹窗、BA/AA/FL 口径行、domain-model、api-app-mgmt / api-db-tools 提供方登记） |
| v1.1 | 2026-12-09 | Gate 1 主会话复核订正（子代理额度用尽，由主会话独立复核——非独立子代理 Gate）：①Q1 补 apt 系清单规则（查询带 Status 只留已装两态——实机 dpkg-query 通配查询连「已知未装」包名一并返回；只呈现带版本段的真实扩展包、元包不单列；基础包不可经本页签卸载、服务端拒绝 ⚠️）；②Q2 PEP 668 探测改 python3 自报标准库目录（原固定 glob 漏 RHEL 系 /usr/lib64 布局），探测结论经清单响应 externallyManaged 下发；③Q5 标注重启恢复的代码对齐（FailRunningAll 实况只处理 running，遗留 pending 永久占互斥）；④Q7 面板依赖清单按去版本段扩展名匹配、补 npm 自身、警示文案服务端下发；⑤订正 `php-mysqli` 包名（Ubuntu/Debian 官方源无此包，真实元包 php-mysql——既有随装缺陷，代码阶段订正）；⑥§6 核验提示订正（D-27~D-30、N2 +8）；包任务台账路径改三段式 /env/package-task/* |
| v1.0 | 2026-12-09 | 首次生成：v0.7.1 环境包管理增量 D0 澄清——现象/目标/IN 7 项/OUT 10 项/Q1~Q9 推荐口径（PHP 扩展走发行版包通道+php -m 参考、pip 系统级+PEP 668 自动 break-system-packages、Node 三管理器检出+二级页签、升级纳入+批量仅卸载、新表 env_package_task 迁移 027+双层互斥、包名白名单、面板依赖包加重警示不硬阻断、版本钉死 OUT、Windows 退化如实）；跨模块约束（app-mgmt/db-tools 软警示、R-09 例外登记、php-fpm 不自动重启）；验收口径与 Gate 1 机械核验提示 |
