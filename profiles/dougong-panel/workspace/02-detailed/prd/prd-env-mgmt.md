# 斗拱面板 环境管理（env-mgmt）PRD

| 属性 | 值 |
|------|-----|
| 版本 | v1.9 |
| 状态 | 稳定（v1.9 增量 ⚠️A23 口径已于 2026-12-09 经 Gate 1 用户逐项拍板；含用户裁决增补） |
| 最后更新 | 2026-12-09（v1.9 v0.7.1 环境包管理增量轮：php_fpm/python/node 三类已装环境的「包与扩展管理」——PHP 扩展〔发行版 php-* 包通道〕、Python pip 包〔python3 -m pip 系统级〕、Node npm/bun/pnpm 全局包的清单查看/安装/升级/卸载〔批量仅卸载多选〕；新表 env_package_task〔迁移 027，四态机同构复用 env_task_status/env_task_action 取值域〕；IN 13→14、FR +FR-14、OUT +8〔16~23〕、规则 +⚠️A23、N2 +8〔35→43〕、T4 +3 形态；⚠️A23 口径已于 2026-12-09 经 Gate 1 用户逐项拍板。**用户裁决增补（同日，不升版本——本轮未落码未提交）**：指定版本安装与切换（五通道，OUT-18 转入 IN-14）、bun/pnpm 面板代装（经 npm 安装，OUT-21 部分转入）、卸载警示按面板实际使用情况判断（两条进程内读契约）、非 Linux 隐藏页签（原如实报错口径改述）；IN 仍 14 项（IN-14 扩写）、OUT 24 行不变（-10/-18/-21 三行改述）、N2 +3（43→46）。v1.8 用户裁决落实——环境设置页产品局限修 4 处 + 配置文件读取大小上限〔生效结果如实回报、多文件写回全有或全无、只读输入框置为不可编辑、Redis 内存上限提示修正、读取上限 1 MB〕；环境页四类中断类操作二次确认登记为补齐；历史版本回看转入 OUT-15；待对齐-7 关闭、待对齐-8 部分关闭；FR-06/11/12/13 修订、规则 +2、N2 +4） |
| 输入 | D0 增量澄清拍板（随 business-arch-env-mgmt.md ⚠️A1~A23 承载；v1.2 轮 d0-clarification-2026-11-17-bootstrap.md 拍板 Q1~Q4；v1.3 轮 d0-clarification-db-tools-integration-2026-11-19.md 拍板 Q1；v1.6 轮 d0-clarification-v0.7-iteration-2026-11-30.md §1.3 C5 + §1.6 文档同步包；**v1.9 轮 d0-clarification-v071-env-packages-2026-12-09.md v1.2 Q1~Q11 用户裁决〔2026-12-09 拍板〕**）、D1 三文档（business-arch/application-arch/function-list-env-mgmt.md v1.7）、domain-model.md v1.32、idea.md §3/§4.1/§7（R-02/R-03/R-08/R-09/R-14/ADR-018）、install.sh 支持矩阵（Debian 11+/Ubuntu 20.04+/RHEL 9 系）、v0.6.0 发布说明（CHANGELOG.md：环境设置页）、用户裁决（2026-11-30：环境设置页产品局限修 4 处 + 读取大小上限；环境页四类操作二次确认为补齐；原待对齐-7/-8 的处理结论）、**用户原话（v0.7.1 增量）：「环境管理里面，像 php 可以管理插件安装啊，python 的 pip 管理啊，node 的 npm、bun、pnpm 包等好用的管理功能也给加进去啊」** |
| 下游 | D3 API 设计（02-detailed/api/api-env-mgmt.md）、D4 交互设计（02-detailed/interaction/{admin,readonly}/env-mgmt/） |

## 第一部分：业务目标（G1）

为登录运维者提供**运行环境本体的供给与治理能力**：面板此前只能「接管已有环境」（site-mgmt 接管 nginx、database-mgmt 纳管已运行数据库实例、docker-mgmt 管理已有 daemon 的容器），缺失「从无到有安装环境本体」的能力（v0.1.2 用户反馈第 4 项）。本模块补位软件包层：经发行版包管理器（apt / dnf·yum 双系探测择一，⚠️A2）安装、升级、卸载八类常用运行环境（nginx、Apache、Docker、MySQL、Redis、PHP-FPM、MongoDB、Node.js，⚠️A1——v1.1 扩 MongoDB〔数据库类用户点名缺失〕，v1.3 扩 Node.js〔db-tools 集成联动〕），提供已装环境的版本/服务状态观测与服务启停自启入口（复用 systemd 通道，衔接 service-mgmt 通用单元治理）。安装/卸载为**异步任务**（包安装可达数分钟，⚠️A3），任务台账持久化（面板重启后可观测、在途互斥跨重启一致）。安全纪律贯穿：apt/yum 包操作最小权限、幂等（升级=重装，⚠️A4）、审计留痕（R-03）、外部命令一律字面量参数数组（R-08）、服务端校验（R-14），沿用 R-01~R-18 与 SEC-GATE 纪律。服务对象：管理员（admin）执行全部变更，只读用户（readonly）查看环境全景与任务状态输出（ADR-018）。

**v1.2 安装后配置就绪增量（产品定调「好面板的标准是装完即配置就绪」）**：实证痛点（DBM_005 诊断轮终裁）——env-mgmt 经 apt 装完 MySQL 只有 root@localhost（auth_socket 无密码），面板 db-mgmt 走 TCP+密码验证通道连不上，用户无法自助建第一个账户，**装完 ≠ 可用**。本轮补位：数据库类环境（MySQL/Redis/MongoDB）安装/升级成功后，worker 自动执行 post-install bootstrap——经引导通道建管理账户/设随机强密码（MySQL dougong@localhost 全权账户 / Redis requirepass / MongoDB admin root 用户），并自动注册实例与凭据到 database-mgmt（**装完即可管**）；引导为独立后置步骤，结果经任务台账独立维度呈现（安装成功但引导失败如实标注，⚠️A11~A15）。PHP/nginx/Apache/Docker 装完即用无引导。

**v1.3 Node 环境增量（db-tools 集成联动，D0 拍板 2026-11-19）**：db-tools 集成 mongo-express（Node 承载）需 Node 运行时（d0-clarification-db-tools-integration-2026-11-19.md Q1「一步到位」）。本轮目录 +Node.js 条目（七→八环境）：NodeSource 官方源三系代配（⚠️A10 同构，写入审计）+ LTS 大版本轨道钉死（版本号 D3 定稿）+ 包名 nodejs 三系同 + npm 随 Node 包供给不单独安装（⚠️A16）；**Node 为运行时型环境（无常驻 systemd 服务单元）**——服务态字段不适用 null 如实呈现、服务启停/自启入口对 Node 条目禁用（呈现「运行时环境无常驻服务」说明）、装完即用无引导（⚠️A17）。Node 环境实况被 db-tools 依赖就绪度消费（进程内读契约，单向）；Python 环境本轮不做（OUT，归未来）。

**v1.6 v0.7 迭代增量轮（2026-11-30，d0-clarification-v0.7-iteration-2026-11-30.md）**：本轮两件事。①**环境新版本提示（C5）**——此前「检测可升级版本并提示」列为二期，用户盘点功能列表后选定本轮纳入：对已装环境提示「有新版本可升」，只提示、不自动升级（升级仍由管理员主动发起）。②**v0.6.0 环境设置页文档补登**——v0.6.0 已发布「每个环境有独立设置页：服务启停、常用配置、配置文件、版本切换」，但设计文档没有跟上；本轮按后端路由（/env/env/{profile,config-file,save-config-file,save-settings,versions}）、服务实现（service/envmgmt/config.go）与适配层（adapter/envpack/versions.go）把 PRD、功能清单、API 与 PageSpec 补登到与实况一致。随之修订三项旧边界：「可升级版本检测」由二期转入、「指定版本安装」由 OUT 转入、「运行环境内部配置管理不做」收窄为「站点/实例/容器等业务配置不做，环境主配置文件归本模块」。

**v1.9 环境包管理增量轮（2026-12-09，d0-clarification-v071-env-packages-2026-12-09.md，用户原话「像 php 可以管理插件安装啊，python 的 pip 管理啊，node 的 npm、bun、pnpm 包等好用的管理功能也给加进去啊」）**：环境本体装好之后，日常运维高频动作发生在**环境里面的包一层**——PHP 站点扩展、Python 系统工具包、Node 全局工具，此前只能 SSH 手敲。本轮在环境设置页新增「包与扩展」页签（php_fpm/python/node 三类环境）：清单查看（两角色）、安装/升级/卸载（admin，异步任务）。通道全部为该环境的既有事实通道：PHP 扩展=发行版 php-* 包（apt/dnf，ExtraPkgsByFamily 既成先例；pecl 因需源码编译 OUT）、Python=`python3 -m pip` 系统级（PEP 668 受保护系统自动 `--break-system-packages` 并如实警示，用户确认 2026-12-09）、Node=npm/bun/pnpm 全局包（LookPath 检出哪个管哪个；未检出的 bun/pnpm 可由面板经 npm 代装——用户裁决）。任务台账新表 env_package_task（四态机同构，沿 tool_deploy_task/app_task 独立建表先例；状态/动作复用 env_task_status/env_task_action 取值域，同域不另立枚举）；互斥双层——同环境+同管理器包任务互斥、与环境级任务同环境双向互斥（apt/dpkg 锁前置拦截）。面板依赖包（pm2/mongo-express/phpMyAdmin 五扩展/包管理器自身与本体）卸载加重警示不硬阻断（知情决策，⚠️A6 同构）——**警示按面板实际使用情况判断，没用到不提示（用户裁决 Q7）**。⚠️A23 为本轮横切口径。**用户裁决增补（2026-12-09，Gate 1 逐项选择确认）**：①五个通道都支持查看可用版本并指定版本安装/切换（含更旧版本，Q8/Q11）；②bun/pnpm 面板代装（经 npm 安装，Q3/Q10）；③非 Linux 不显示「包与扩展」页签（Q9）；④PHP 扩展装卸后 php-fpm 不自动重启（用户确认）。

与既有模块的四层分界（AA 附录B）：环境本体（软件包层）=本模块；已运行数据库实例（实例层）=database-mgmt；容器（容器层）=docker-mgmt；全部 systemd 单元通用治理（通用单元层）=service-mgmt；nginx 站点配置与证书（站点层）=site-mgmt。**安装后配置就绪的边界**：触发与结果呈现（worker 后置步骤/服务就绪/引导结果入任务台账）归本模块；建账户/设密码/注册实例与凭据归 database-mgmt 实例层（经进程内 OHS BootstrapAfterInstall，单向消费，⚠️A12）。**v1.3 +db-tools 分界**：数据库集成工具部署与安全访问（工具集成层）=db-tools（新模块，ADR-032）；本模块供给 Node/PHP-FPM 环境本体并被其消费环境实况（依赖就绪度读契约），不代装工具、不介入工具部署。**v1.9 包层分界**：环境内部的系统级/全局级包（PHP 扩展包、系统 pip 包、npm/bun/pnpm 全局包）=本模块（软件包层的自然延伸，⚠️A23）；项目级/应用级依赖（venv 内 pip 包、项目 node_modules）=app-mgmt 应用语义层；工具部署的钉版本 npm 全局包（mongo-express）由 db-tools 部署通道自管——本模块清单如实呈现、卸载加重警示不硬阻断（Q7；警示按面板是否实际在用判断）。

## 第二部分：功能范围（G2）

**IN（做什么）**：

| # | 能力 | 依据 |
|---|------|------|
| 1 | 环境列表查看：内置八环境目录条目（v1.1 六→七：+MongoDB；v1.3 七→八：+Node.js；显示名/描述/关联模块提示）+ 实况（已装/版本/服务运行/自启/通道可用性/在途任务标记；Node 服务态不适用 null，⚠️A17）合并呈现 | D1 AA S-53-01（⚠️A1/A2/A7）+ v1.1 ⚠️A1/A10 + v1.3 ⚠️A16/A17 |
| 2 | 环境实况探测（机制）：逐环境包管理器查询已装版本（⚠️A7 映射，v1.1 起为有序候选包名数组——任一命中即已装，包名不在包数据库=未装而非探测失败，⚠️A9）+ systemd 单元状态查询（⚠️A8 规范全名）+ 包管理器通道探测（apt/dnf·yum 择一）；纯读每请求实时探测不缓存；三态如实（通道级不可用/条目级探测失败/未装，⚠️A9） | D1 AA S-53-02 + v1.1 ⚠️A9 |
| 3 | 环境安装与升级：通道可用性前置→先刷新包索引→安装（已装环境同动作为升级到仓库最新版，幂等 ⚠️A4）→需第三方官方仓库的环境（v1.3 清单：MongoDB 三系 + RHEL 系 docker-ce + Node.js NodeSource 三系，⚠️A10/A16）先由面板写入仓库源配置（审计留痕，⚠️A2；v1.0 实现为空转日志，v1.1 补真实现）→异步任务执行 | D1 AA C-14-01 + v1.1 ⚠️A10 + v1.3 ⚠️A16 |
| 4 | 环境卸载：强确认交互（风险提示：本域服务运行实况 + 关联模块影响静态警示）→包 remove（保留系统配置与数据目录，⚠️A6）→异步任务执行 | D1 AA C-14-02 |
| 5 | 环境变更任务跟踪：任务状态（pending → running → succeeded/failed，⚠️A3）、动作、目标环境、命令输出尾部（排障）、失败原因；同环境在途互斥；任务台账跨重启留存 | D1 AA C-14-03 |
| 6 | 环境服务启停与自启：对已装环境执行服务 start/stop/restart 与自启 enable/disable（经 systemd 通道，操作对象限定目录环境单元 ⚠️A7）；结果如实反馈 | D1 AA S-54-01 |
| 7 | 安装后配置就绪（v1.2，C-14-04 机制型）：数据库类环境（MySQL/Redis/MongoDB）安装/升级成功后自动引导——确保 DB 服务就绪（幂等 start，⚠️A15）→ 经 database-mgmt OHS 建管理账户/设随机强密码 + 注册实例与凭据（装完即可管，⚠️A11/A12）→ 引导结果独立维度入任务台账（bootstrap_status/note，⚠️A14）；幂等保守不覆盖用户已有配置（⚠️A13）；引导审计、密码密文零回显 | D1 AA C-14-04 + D0 拍板 Q1~Q4（2026-11-17） |
| 8 | Node 环境供给（v1.3，⚠️A16/A17 横切口径）：Node.js 目录条目（包名 nodejs 三系同）经 NodeSource 官方源三系代配安装（LTS 大版本轨道钉死，版本号 D3 定稿；npm 随 nodejs 包供给不单独安装）；版本查询 node --version（R-08 参数数组）；运行时型无服务单元——服务态 null/启停自启入口禁用/装完即用无引导；环境实况被 db-tools 依赖就绪度消费（进程内读契约） | D1 BA/AA/FL v1.2 ⚠️A16/A17 + db-tools D0 拍板 Q1（2026-11-19） |
| 9 | Python 环境供给（v1.4，⚠️A18 横切口径）：Python 目录条目（发行版仓库包，**无第三方源代配**——apt python3/python3-venv/python3-pip 三包候选〔Debian 系 venv 支撑需 python3-venv 单独包〕、rpm 系 python3〔venv/pip 自含〕，候选包名矩阵 D3 定稿）；版本查询 python3 --version 且 venv/pip 能力位一并探测（R-08 参数数组）；运行时型无服务单元（⚠️A17 同构）——服务态 null/启停自启入口禁用/装完即用无引导；就绪度（含 venv/pip 能力位）被 app-mgmt 依赖就绪度消费（进程内读契约） | D1 BA/AA/FL v1.3 ⚠️A18 + app-mgmt D0 拍板 Q2（2026-11-20） |
| 10 | 环境新版本检测与提示（v1.6，C5，⚠️A21）：对已装环境只读检测仓库是否有更新版本，结论三态（有新版本 / 已是最新 / 无法判断）；依据本机包索引、不刷新索引、按环境缓存；有新版本时在环境列表与环境设置页版本栏显示「有新版本可升」；**只提示、不自动升级**；两角色同等可见 | D1 AA S-53-03 + D0 v0.7 §1.3 C5 |
| 11 | 仓库版本列表与切换（v1.6 补登，v0.6.0 已发布，⚠️A22）：版本页列出仓库可安装的全部版本并标明「当前」（两角色可看）；管理员可「升级到最新」或「切换」到任一指定版本（含更旧版本，走既有安装类任务通道与互斥；任务动作仍记安装/升级）；运行时型环境同样适用 | D1 AA C-14-05 |
| 12 | 环境配置文件编辑（v1.6 补登，v0.6.0 已发布，⚠️A20）：环境设置页查看/编辑环境主配置文件（内置清单：nginx.conf、Apache 主配置、daemon.json、mysqld.cnf、redis.conf、php.ini、www.conf、mongod.conf）；保存=内存保留原内容 → 写入 → 配置校验（nginx/Apache）→ 失败自动还原 → 通过后重载或重启服务；两角色可看、管理员保存；保存审计不含内容；**v1.8 设计补全：读取大小上限（1 MB）；生效结果如实回报——生效失败不回滚文件，界面必须提示并给出「重启服务」入口；服务未运行时不因保存而启动** | D1 AA S-54-02 |
| 13 | 常用设置修改（v1.6 补登，v0.6.0 已发布，⚠️A20）：环境设置页以表单修改常用参数（内置清单，控件类型 文本/数字/开关）；取值白名单校验，不合法整体拒绝并指明项名；按文件分组整行替换写回（缺项追加），走配置文件同一校验与生效流程；两角色可看、管理员保存；保存审计不含取值；**v1.8 设计补全：多文件写回全有或全无；界面只提交改动过的项；Redis「内存上限」提示修正为「填 0 表示不限制」** | D1 AA S-54-03 |
| 14 | 包与扩展管理（v1.9，⚠️A23）：php_fpm/python/node 三类已装环境的「包与扩展」页签——**PHP 扩展**（发行版 php-* 扩展包：清单=已装扩展包查询〔滤除 php-common/cli/fpm 等基础包〕+ php -m 已加载扩展参考展示；安装/卸载/升级经 apt·dnf 通道；pecl 不做）；**Python pip 包**（python3 -m pip 系统级：清单=pip list；安装/卸载/升级；PEP 668 受保护系统自动 --break-system-packages，用户确认）；**Node 全局包**（npm/bun/pnpm 按 LookPath 检出、页签内二级页签选择、只管全局 -g；npm 镜像沿 tools.npm_registry）；操作集=清单（两角色）/安装（单包，可指定版本）/升级（单包，装到最新）/卸载（单包+清单多选批量，逐包串行任一失败任务 failed 不回滚）；异步任务落新表 env_package_task（四态机同构，迁移 027）；互斥双层（同环境+同管理器；与环境级任务同环境双向互斥）；包名白名单正则逐管理器（R-08/R-14）；面板依赖包卸载加重警示不硬阻断；用户级包/批量安装升级 OUT；**用户裁决增补（2026-12-09）：⑤可用版本查询——五个通道都能查看某个包的可用版本与相对当前版本的新旧（两角色可看；联网查询，用户打开版本选择时才查这一个包，清单页不自动逐包检测）；⑥指定版本安装与切换——安装时可指定版本，已装包指定版本=切换（可新可旧；任务动作仍记安装/升级），目标版本落任务台账与审计，确认弹层写明目标版本比当前新还是旧；⑦bun/pnpm 代装——未检出的 bun/pnpm 在页签内「安装」（经 npm 全局安装，走同一包安装任务与 npm 源配置；pnpm 全局命令由面板注入全局目录环境变量，不执行 pnpm setup、不改写 shell 配置）；⑧卸载警示按实际使用情况判断——经两条进程内读契约读取「应用管理里是否有 Node 项目」「数据库工具是否已部署」，没用到不提示，读取失败保守提示；⑨非 Linux 不显示本页签（环境概要下发 packageSupported；接口仍如实拒绝）** | 用户原话（v0.7.1）+ D0 Q1~Q11（2026-12-09 用户裁决）+ D1 AA C-14-06 |

**OUT（不做什么）**：

| # | 事项 | 归属 |
|---|------|------|
| 1 | 源码编译安装（仅发行版仓库包，含个别官方仓库源配置） | 不做（D0 增量澄清 OUT） |
| 2 | PHP 多版本并存与切换（sury.org/ondrej PPA 5.6~8.6 coinstallable，各版本独立 phpX.Y-fpm） | **二期另起轮**（v1.2 登记方向；本轮 OUT，用户拍板） |
| 2a | MySQL 版本升级路径（mysql-apt-config 单版本原地升级，不支持降级/禁跳系列/须备份） | **二期另起轮**（v1.2 登记方向；本轮 OUT，用户拍板） |
| 3 | 「应用市场/插件商店」形态（目录内置八环境，按本项目轻量定位裁剪宝塔软件商店面） | 不做（D0 OUT；目录扩展走面板版本迭代 ⚠️A1） |
| 4 | 任务取消（包管理器中断态不安全） | 不做（⚠️A3 OUT） |
| 5 | purge 卸载与数据目录清理 | 二期（⚠️A6 OUT） |
| 6 | 自动升级（检测到新版本后自动执行升级） | 不做（**v1.6 修订**：新版本检测与提示已自二期转入 IN-10——仍只提示、不自动升级，⚠️A21；升级=用户主动发起） |
| 7 | 跨大版本原地升级路径规划（如 MySQL mysql-apt-config 系列升级）与升级前备份/回滚保障 | 不做（**v1.6 修订**：指定版本切换已自 OUT 转入 IN-11 ⚠️A22——可切到更旧版本，但面板不做备份与回滚保障，切换前界面提示风险；系列升级方向仍为二期） |
| 8 | 运行环境的业务配置管理（nginx 站点配置归 site-mgmt、MySQL 实例归 database-mgmt、容器归 docker-mgmt、全部系统服务清单归 service-mgmt） | 不做（四层分界，AA 附录B）；**例外一**：安装后配置就绪的建账户/设密码/注册实例与凭据归 database-mgmt 实例层，本模块经 OHS 触发并呈现结果（IN-7，非本模块自行治理实例内部配置）；**例外二（v1.6 补登）**：环境自身的主配置文件编辑与常用设置修改归本模块（IN-12/IN-13，⚠️A20）——本模块由「止步软件包层」扩展为「软件包层 + 环境主配置文件」，站点/实例/容器等业务配置仍不做 |
| 9 | 卸载前跨模块动态数据计数（容器数/纳管实例数/站点数） | 不做（无跨模块硬调用，AA 附录B 软引导口径；风险提示=静态警示文案+本域 systemd 服务实况，见 4.2 FR-04 落地口径） |；**v1.9 用户裁决注（2026-12-09）**：包与扩展的卸载警示自本轮起经两条进程内读契约读取 app-mgmt/db-tools 档案、判断面板是否在用（D0 Q7）——属只读存在性判断，非计数；环境卸载的跨模块动态计数仍不做
| 10 | Windows/无 systemd 环境支持 | 不做（install.sh 支矩阵外，如实报错）；**v1.9 用户裁决修订：非 Linux 上「包与扩展」页签不显示（原为页签保留、接口如实报错）——接口侧仍如实拒绝** |
| 11 | 环境页面外壳与导航挂载 | panel-core（应用骨架与导航） |
| 12 | Python 多版本共存（pyenv/自选版本；**v1.4 修订：Python 环境本体已由 v1.3 OUT 转为 IN-9 供给**） | 不做（系统 python3 单版本，沿 PHP 多版本二期先例；目录扩展走面板版本迭代 ⚠️A1） |
| 13 | 数据库集成工具部署（phpMyAdmin/mongo-express 本体） | db-tools（工具集成层，ADR-032；本模块仅 Node/PHP-FPM 环境供给与实况被消费，不代装工具） |
| 14 | mongodb-database-tools（MongoDB 命令行工具包，提供 mongodump）的安装与版本管理 | 不做——**v1.7 跨模块登记**：面板的 MongoDB 备份功能需要系统装有 mongodb-database-tools〔mongodump 100.3 及以上〕；环境管理只安装 MongoDB 服务端发行版包〔mongodb-org，⚠️A7/A10〕，不单独安装、不检查、不升级该工具包（mongodb-org 元包通常随带工具包，但面板不以此为保证）；缺失或版本过旧时备份任务如实失败并提示「请安装 mongodb-database-tools」，环境管理不自动补装；本模块 FR 行为不变。口径归 cron-backup（备份执行侧；prd-cron-backup.md v1.1 OUT-14 与 N2「mongodump 缺失或版本过旧」） |
| 15 | 环境主配置文件的历史版本回看（保存前内容的留存、版本对比、一键恢复） | 不做（**v1.8 用户裁决：留在 OUT**）。保存管线只在内存里保留原内容用于「校验失败自动还原」，不落备份文件；生效失败后的恢复方式=手动改回并再次保存，或经「重启服务」入口重试（FR-12 ⑨，⚠️A20） |
| 16 | pecl 通道安装 PHP 扩展 | 不做（**v1.9**，D0 Q1）——pecl 安装常态需源码编译与 build 工具链（phpize/make），与 OUT-1「源码编译安装不做」直接冲突；pecl 产物绕过包管理器数据库，卸载/升级不可台账化；PHP 扩展只走发行版 php-* 包通道 |
| 17 | 用户级/项目级包管理（pip --user、venv 内包、项目 node_modules） | 不做（**v1.9**，D0 Q2/Q3）——面板 root 运行 --user 语义含糊；项目级依赖归 app-mgmt 应用语义层（venv/requirements.txt）；本模块只管系统级/全局级 |
| 18 | 包版本钉死安装与包级降级（pip pkg==ver、npm pkg@ver、apt pkg=ver） | **v1.9 用户裁决修订（2026-12-09）：转入 IN-14**——首批即支持查看可用版本并指定版本安装/切换（五个通道，含切到更旧版本；界面写明目标版本比当前新还是旧）；原「成本高且需求未点名」的判断经用户点名后不再成立（db-tools 工具部署通道的钉版本 npm 安装为内部机制，不受影响） |
| 19 | 批量安装/批量升级 | 不做（**v1.9**，D0 Q4）——多包并装的依赖解析与部分失败语义无法压缩为单一任务终态；批量仅保留卸载多选（逐包串行、任一失败任务 failed、已成功不回滚如实呈现） |
| 20 | 包级「有可升级版本」检测（pip list --outdated / npm outdated） | 不做（**v1.9**，D0 Q4）——需联网逐包查询 registry、慢且与「检测只读不联网」的 C5 纪律（⚠️A21）不一致；用户要升级直接点「升级」（装到最新语义），无需先检测；**与 IN-14 ⑤ 的区分**：可用版本查询是用户对某一个包主动打开版本选择时才查，不是清单页自动逐包检测 |
| 21 | bun / pnpm 自身的镜像源配置 | 不做（**v1.9**，D0 Q3）——**用户裁决修订（2026-12-09）：bun/pnpm 本体的安装转入 IN-14**（面板经 npm 全局安装代装，下载走 npm 源配置 tools.npm_registry）；bun/pnpm 自身的源配置仍不代写（bunfig.toml / .npmrc），其命令不注入镜像参数 |
| 22 | 其余六环境（nginx/apache/docker/mysql/redis/mongodb）的模块/插件管理 | 不做（**v1.9**，D0 范围）——nginx 动态模块、MySQL 插件、Redis 模块等各有一套加载与配置语义，超出「包管理器清单装卸」通道能力；目录扩展走面板版本迭代（⚠️A1 同构） |
| 23 | 包清单导出与包依赖树查看 | 不做（**v1.9**）——低频；依赖树需各管理器额外查询（npm ls 全树/pip show），首批清单只呈现名称+版本；审计与清单导出归 account-auth / 各事实源 CLI |

## 第三部分：角色定义（G3）

| 角色 | 英文 | 职责与权限 | 获得方式 |
|------|------|-----------|---------|
| 管理员 | admin | 查看环境全景与任务 + 全部变更类操作（安装/升级/卸载/服务启停自启/**版本切换/配置文件保存/常用设置保存**，v1.6 补登与增量；**包与扩展的安装〔可指定版本〕/升级/卸载、bun/pnpm 代装**，v1.9） | account-auth 初始化/用户管理创建 |
| 只读用户 | readonly | 同等查看环境列表（目录+实况+**新版本提示**）、任务状态/输出、**仓库版本列表、配置文件内容、常用项当前值**（ADR-018 全可看；v1.6）、**包与扩展清单、可用版本列表及包任务状态/输出（v1.9）**；**常用配置的输入框与开关对只读角色置为不可编辑（disabled），不只是没有保存按钮（v1.8 补齐）**；一切变更无入口（界面不提供）+ 越界请求被全局边界管控拒绝（account-auth S-03-02） | 管理员创建并指派 |

访客（未认证操作者）不涉及：本模块全部功能位于登录会话之后（R-02）。角色差异边界：全部写类操作为 admin 专属；查看类动作不写审计（R-03 语义为「变更」留痕）；异步任务终态（succeeded/failed）由任务执行链写审计。

## 第四部分：功能需求明细

> 与 AA（application-arch-env-mgmt.md）12 个功能子模块一一对应（v1.9 +C-14-06），覆盖 FL（function-list-env-mgmt.md）admin 11 个菜单行（readonly 7 个只读行同 FR 只读视角；v1.7 口径）；变更类 FR 全部记审计。

### 4.1 环境目录与实况（S-53）

| 编号 | 需求 | 主流程与规则 | 审计 |
|------|------|-------------|------|
| FR-01 | 环境列表查看（S-53-01） | 呈现内置八环境（⚠️A1，v1.1 六→七 +MongoDB，v1.3 七→八 +Node.js）全景列表：显示名、描述、关联模块提示（Docker→docker-mgmt、MySQL/MongoDB→database-mgmt、nginx/PHP-FPM→site-mgmt、PHP-FPM/Node→db-tools 等）、已装版本（⚠️A7 映射查询）、服务运行/自启状态（systemd 单元查询；**Node 运行时型无服务单元——服务态字段不适用 null 如实呈现，⚠️A17**）、包管理器通道可用性（apt/dnf·yum 探测择一，⚠️A2——通道不可用时变更能力如实标注不可用）、在途任务标记；实况每请求实时探测不缓存不虚构（nginx 未检出返回未安装，与 site-mgmt 投影真实性同哲学）；未装条目呈现安装入口、已装呈现升级/卸载/服务运维入口（admin；readonly 负空间；**Node 条目服务运维入口禁用——呈现「运行时环境无常驻服务」说明，⚠️A17**）；两角色同等可看（ADR-018） | —（查看类） |
| FR-02 | 环境实况探测（S-53-02，机制型） | 逐环境探测三路：①已装与版本——按发行版族包名映射（⚠️A7 编译期数据；v1.1 起每环境为**有序候选包名数组**：任一命中即已装〔含用户经官方源自装的 docker-ce/mysql-community-server 等形态〕，全部候选均查无〔包名不在包数据库〕=未装而非探测错误；dpkg 侧按 Status 字段判定 install/hold ok installed——数据字段判定，不受 locale 本地化消息影响，⚠️A9）；②服务运行/自启——按单元名映射（⚠️A8 规范全名 .service 后缀）经 systemd 通道查询（复用 service-mgmt SysdGateway 适配层资产；**Node 单元映射空——服务态/自启态字段不适用 null，不发起单元查询，⚠️A17**）；③通道可用性——apt/dnf/yum 二进制存在性探测择一（Debian 系 apt、RHEL 系 dnf 无则回退 yum）；**Node 版本查询经 node --version（R-08 参数数组，⚠️A16；node 二进制不存在=未装如实）**；纯读机制，被列表/安装/卸载/服务运维共同消费，**并被 db-tools 依赖就绪度消费（v1.3，进程内读契约：PHP-FPM/Node/nginx 已装态与版本）**；探测失败如实呈现（不虚构已装/运行态；条目级探测失败 installed=null「探测不可用」与通道级不可用〔channel.available=false 页头横幅〕与未装〔installed=false〕三态如实区分，⚠️A9） | —（查看类机制） |
| FR-10 | 环境新版本检测（S-53-03，v1.6 C5） | 对已装环境检测仓库里是否有比当前更新的版本，结论三态——**有新版本**（仓库候选版本比已装版本新）/ **已是最新**（候选等于已装）/ **无法判断**（未装、通道不可用、检测命令失败、拿不到候选版本）：①检测只读——不刷新包索引、不联网，依据本机现有包索引（结论反映最近一次索引刷新时仓库的状态；「升级到最新」动作自身先刷新索引〔D-05〕，真正升级拿到的仍是最新版）；②结论按环境缓存一段时间（时长与失效时机 D3 定稿；环境的安装/升级/卸载/切换任务进入终态后，该环境结论立即失效、下次请求重检）；③呈现——有新版本：环境列表卡片版本旁「有新版本可升」标记 + 环境设置页版本栏提示可升级到的版本；已是最新与无法判断：不显示标记（无法判断不冒充「已是最新」，也不以报错打扰列表）；④**只提示、不自动升级**——不产生任务、不写审计、不弹强制升级窗口，升级仍由管理员在版本栏主动点击（FR-11）；⑤两角色同等可见（ADR-018）；⑥检测耗时较长时列表先出、标记后到，不阻塞环境列表加载（D4 定节奏） | —（查看类） |

### 4.2 环境安装与变更（C-14）

| 编号 | 需求 | 主流程与规则 | 审计 |
|------|------|-------------|------|
| FR-03 | 环境安装与升级（C-14-01） | 安装目录环境（已装环境同动作为升级，幂等 ⚠️A4）：通道可用性前置（不可用如实拒绝）；发起即创建异步任务（pending，⚠️A3）并立即返回 taskId；任务执行链：仓库源代配（v1.1 次序前移至索引刷新**之前**——新写入源须参与本次 makecache/update；需第三方官方仓库的环境清单 v1.3 扩为：MongoDB〔mongodb-org，apt/dnf/yum 三系均需〕+ RHEL 系 docker-ce + Node.js〔nodejs，NodeSource 三系均需，v1.3 ⚠️A16〕，⚠️A10/A16；写入发行版仓库源配置并审计留痕 ⚠️A2；不支持的目标发行版/代际→任务 failed 如实，不写任何文件）→ 刷新包索引（apt update / dnf makecache）→ 包安装（最小权限、字面量参数数组 R-08；安装目标=候选数组首选〔发行版原生包优先；mongodb-org 例外〕）→ 终态落库；安装完成后不强制 start/enable（尊重包脚本默认行为，⚠️A5；数据库类引导路径可启动服务，⚠️A15；Node 运行时型无服务联动，⚠️A17），实况经 FR-02 如实反映；**数据库类环境安装成功后衔接 FR-07 安装后配置就绪引导（worker 后置步骤）**；任务输出尾部与失败原因经 FR-05 呈现，不虚构成功 | env_install_started（创建任务）+ env_repo_configured（代配写入时，v1.1 补实现）+ 任务终态审计（change，detail 含动作/版本） |
| FR-04 | 环境卸载（C-14-02） | 卸载已装环境：强确认交互——风险提示分两层（**落地口径，对 BA ⚠️A6「列出警示」的细化**）：①本域实况——目标环境服务单元正在运行时警示加重（systemd 实况，本模块通道）；②关联模块影响——静态警示文案（「卸载 Docker/Nginx/MySQL/MongoDB 后对应容器/站点/数据库模块将失去运行环境，请先自行到对应模块确认数据已处置」，v1.1 补 MongoDB），**不做跨模块动态计数**（OUT-9，无跨模块硬调用）；知情决策不硬阻断；执行包 remove（保留系统配置与数据目录，⚠️A6；v1.1 卸载目标=候选数组中实际命中〔已装〕的包，非盲删首选）；异步任务执行（同 FR-03 通道）；卸载后环境条目回未装态（已配第三方源文件保留不回收——重装即用，源文件无安全残留风险〔仅含仓库 URL 与公钥〕） | env_uninstall_started + 任务终态审计（detail 含风险提示呈现记录） |
| FR-05 | 环境变更任务跟踪（C-14-03） | 异步任务的观测与结果确认：任务状态 pending → running → succeeded / failed（⚠️A3）；呈现目标环境、动作（install/upgrade/uninstall）、发起者、发起时间、命令输出尾部（排障，行数上限编译期常量）、失败原因、**引导结果（bootstrap_status succeeded/failed/skipped，NULL=无引导步骤 + bootstrap_note 摘要，v1.2 ⚠️A14）**；同环境在途任务互斥（pending/running 存在时新变更请求如实拒绝）；任务台账持久化（跨重启留存）；面板重启时在途 running 任务标 failed（error=面板重启中断，如实呈现）；任务取消不做（OUT-4）；两角色可看（ADR-018） | 任务终态结果一并留痕（succeeded/failed 均记） |
| FR-07 | 安装后配置就绪（C-14-04，v1.2 机制型） | 数据库类环境（MySQL/Redis/MongoDB）安装/升级成功后的自动配置引导（独立后置步骤，⚠️A11）：①服务就绪——确保 DB 服务 active（幂等 start，等待引擎就绪有界重试，⚠️A15；enable 不强制）；②建账户/设密码——经 database-mgmt 进程内 OHS（BootstrapAfterInstall）由引导通道执行（⚠️A12）：**MySQL** 经 unix socket 以 root auth_socket 免密建连（引导通道，区别于 TCP+密码验证通道）建 dougong@localhost（ALL PRIVILEGES ON *.* WITH GRANT OPTION，随机强密码，**不动 root 的 auth_socket**）；**Redis** CONFIG GET requirepass 判未设置→CONFIG SET requirepass 随机密码 + CONFIG REWRITE 持久化 + bind 本机校验（仅未设置时写）；**MongoDB** localhost exception 免认证连 localhost 建 admin 库 dougong root 角色用户随机密码；③注册——经治理通道（TCP）Ping 验证新凭据可连→AES-256-GCM 加密 UPSERT db_instance（本机默认 identity）+ conn_state=reachable + version 刷新（装完即可管）；④幂等保守（⚠️A13）——目标实例已配置凭据 / MySQL 账户已存在 / Redis requirepass 已设 / MongoDB 已有用户 → 跳过不覆盖（bootstrap_status=skipped）；⑤结果——bootstrap_status(succeeded/failed/skipped)+note 入任务台账与输出尾部 [bootstrap] 行（⚠️A14）；安装成功但引导失败 → 任务 status=succeeded + bootstrap_status=failed，呈现「已安装·引导失败」+原因+「重新安装/升级以重试引导」恢复指引（幂等重跑）；密码 crypto/rand 随机强密码、密文落库、**永不回显**（审计 detail/输出/响应均不含密码）；PHP/nginx/Apache/Docker/Node 装完即用无引导（Node 为 v1.3 运行时型，⚠️A17），卸载无引导 | env_bootstrap（引导动作，object_type=env，detail 含 envType/status，**不含密码**）+ database-mgmt instance_bootstrapped（实例注册，脱敏） |
| FR-08 | Node 环境供给（v1.3，⚠️A16/A17 横切口径） | Node.js 目录条目供给（七→八环境，⚠️A1）：①安装——NodeSource 官方源三系代配（apt keyring HTTPS 下载 / yum repo 文件，⚠️A10 同构机制：os-release 判定发行版与代际、写入审计 env_repo_configured、次序前移至索引刷新之前；不支持组合任务 failed 如实）→刷新索引→安装 nodejs（三系包名同，LTS 大版本轨道钉死——NodeSource 仓库轨道为面板编译期选定，具体 LTS 版本号 D3 定稿；⚠️A4 升级语义不变=轨道内仓库最新版）；**npm 随 nodejs 包供给不单独安装**；②观测——已装判定经包管理器候选查询（nodejs），版本查询经 node --version（R-08 参数数组；二进制不存在=未装如实）；**运行时型无服务单元：单元映射空，服务态/自启态字段不适用 null 如实呈现，不发起单元查询（⚠️A17）**；③服务运维——启停/自启入口对 Node 条目禁用（呈现「运行时环境无常驻服务」说明），服务操作请求对 node 如实拒绝（不在操作对象集）；④无引导——装完即用（非数据库类，⚠️A11 无引导集 +Node）；⑤被消费——环境实况（Node 已装态/版本）经进程内读契约供 db-tools 依赖就绪度（FR-02），依赖缺失时 db-tools 安装拒绝软引导回本模块安装页；⑥**随装 PM2（v1.5，ADR-033，⚠️A19）**——安装 / 升级任务在 nodejs 装好后经 npm 全局安装 pm2，并执行 pm2 startup systemd 注册开机自启（开机恢复 PM2 已保存的进程列表）；两步都是尽力而为：失败不改变任务终态，只在任务输出里以 [warn] 注记——Node 项目创建时会因缺 PM2 被拒并引导回本模块升级补装；卸载 Node 不执行任何 PM2 命令（不动已保存的进程列表，面板无法判断是否仍有项目依赖）；⑦被消费（v1.5）——Node 就绪度（node / npm / PM2 是否可用 + node 版本）经进程内读契约供 app-mgmt 创建 Node 项目做前置校验，缺项时 app-mgmt 拒绝并软引导回本模块 | env_install_started/任务终态审计（复用 FR-03 通道）+ env_repo_configured（NodeSource 代配写入） |
| FR-09 | Python 环境供给（v1.4，⚠️A18 横切口径） | Python 目录条目供给（八→九环境，⚠️A1）：①安装——**发行版仓库包，无第三方源代配**（区别于 Node/MongoDB；⚠️A7 有序候选数组：apt 系 python3/python3-venv/python3-pip 三包候选〔Debian 系 venv 支撑需 python3-venv 单独包〕、rpm 系 python3〔venv/pip 自含〕；候选包名矩阵 D3 定稿）→刷新索引→按候选安装；②观测——已装判定经包管理器候选查询，版本查询经 python3 --version（R-08 参数数组）且 **venv/pip 能力位一并探测**（python3 -m venv 支撑判定/pip 可执行判定，能力位呈现于就绪度分层）；**运行时型无服务单元：单元映射空，服务态/自启态字段不适用 null 如实呈现，不发起单元查询（⚠️A17 同构）**；③服务运维——启停/自启入口对 Python 条目禁用（同 Node 呈现说明），服务操作请求对 python 如实拒绝；④无引导——装完即用（⚠️A11 无引导集 +Python）；⑤被消费——环境实况（Python 已装态/版本/venv·pip 能力位）经进程内读契约供 app-mgmt 依赖就绪度（应用创建前置 FR-11/实况探测），Python 环境缺失时 app-mgmt 创建拒绝软引导回本模块安装页 | env_install_started/任务终态审计（复用 FR-03 通道；无代配步骤无 env_repo_configured） |
| FR-11 | 仓库版本列表与切换（C-14-05，v1.6 补登 v0.6.0） | ①**版本列表**：列出仓库中该环境可安装的全部版本，标明「当前」（已装包版本；列表里找不到完全相同的版本串时按前缀匹配，仍找不到则把当前版本置顶补入）；来源为本机包索引（只读，不联网）；运行时型环境（Node.js/Python）同样适用；两角色可看；通道不可用如实拒绝；仓库无候选 → 空列表（提示「仓库里没有读到版本」）；②**切换**：管理员对已装环境发起「切换到指定版本」（含比当前旧的版本），或「升级到最新」（不带版本号的升级 ⚠️A4）——请求携带目标版本（格式受限，防注入）；服务端按既有安装通道创建异步任务（先刷新包索引 → 按指定版本安装），任务动作按实况仍记为安装或升级（切换到更旧版本时记为升级，如实说明），同环境在途互斥；③切换遵循包管理器语义，不动环境数据目录；数据库类环境切换成功后同样走安装后配置就绪引导（幂等保守，已配置则跳过 ⚠️A13）；④失败原因与输出经任务跟踪如实呈现（FR-05）；⑤**二次确认（v1.8 补齐，代码阶段必须落）**：「升级到最新」执行前须经确认弹层（写明将升级到仓库最新版）；「切换」执行前须经确认弹层（写明目标版本及其比当前新还是旧）；v0.6.0 实况为「升级到最新」点击直接执行、「切换」已有轻量确认但未写明新旧关系——本条为补齐；跨大版本切换的风险由管理员自行判断，面板不拦截（OUT-7）；⑥审计：发起审计 detail 含目标版本 | env_install_started / env_upgrade_started（复用，detail +version）+ 任务终态审计 |
| FR-14 | 包与扩展管理（C-14-06，v1.9，⚠️A23） | 对 php_fpm / python / node 三类**已装**环境提供包/扩展级管理（环境设置页「包与扩展」页签；其余六环境无此页签）：①**通道与清单**——PHP 扩展：管理对象=发行版 php-* 扩展包（apt/dnf·yum 通道，与环境本体同纪律），清单=已装 php-* 扩展包查询（dpkg-query/rpm，按包数据库已装状态过滤〔apt 系查询带 Status 字段，只留已装两态〕，编译期排除清单滤除 php-common/php-cli/php-fpm 及版本化基础包——主包卸载属「环境卸载」；apt 系只列带版本段的真实扩展包、元包不单列；基础包不可经本页签卸载），`php -m` 已加载扩展作参考展示（php CLI 缺席时参考区不显示不影响包清单；标注「已加载扩展含内置组件，内置扩展不能单独卸载」）；Python：`python3 -m pip list --format=json --disable-pip-version-check`（系统级，无 --user；解析容错剥离前置警告行）；Node：npm/bun/pnpm 经 LookPath+--version 检出（未检出的 bun/pnpm 可由面板经 npm 代装——用户裁决，见 ⑥⑦），全局包清单（npm ls -g --depth=0 --json / pnpm list -g --json / bun pm ls -g 文本解析），多管理器并存=页签内二级页签选择、不做跨管理器聚合视图；清单两角色同等可看（ADR-018）、实时探测零台账（包管理器/pip/npm 元数据为事实源）；②**安装/升级（单包）**——admin；包名白名单正则逐管理器校验（首字符恒非 `-` 杜绝 argv 选项注入；不合 → 字段级校验失败，R-08 参数数组）；不指定版本=装/升到该通道最新版，指定版本见 ⑥：pip `install [-U] <pkg>`（PEP 668：python3 自报的标准库目录下 EXTERNALLY-MANAGED 标记存在时自动附加 `--break-system-packages` 并如实警示，用户确认 2026-12-09；探测结论经清单响应 externallyManaged 下发）、npm `install -g <pkg>[@latest]`（--no-audit --no-fund --registry 沿 tools.npm_registry）、bun `add -g`、pnpm `add -g`、distro 通道 apt-get（无人值守三保险 D-05 同构）/dnf·yum，升级先刷新包索引（⚠️A4 同构语义）；pip/bun/pnpm 安装联网为用户主动 R-09 例外语义（app-mgmt pip 先例）；③**卸载（单包+清单多选批量）**——admin；强确认（单包气泡确认写明包名；批量弹层列出全部包名；逐包串行执行、输出环逐包注记、任一失败任务 failed、已成功卸载不回滚如实呈现）；前置已装校验（未装 → 如实拒绝非静默成功）；**面板依赖包加重警示不硬阻断**（编译期清单，警示文案由服务端随清单下发：npm 全局 pm2〔app-mgmt Node 项目托管〕/mongo-express〔db-tools〕/npm 自身/bun·pnpm 本体〔经 npm 安装的包管理器〕、distro 通道 PHP 的 mysql 系·mbstring·zip·gd·curl 扩展〔按去版本段后的扩展名匹配，覆盖 apt 真实包 phpX.Y-mysql 与 rpm 系 php-mysqlnd·php-pecl-zip；phpMyAdmin 运行依赖〕、pip 之 pip·setuptools；**警示按面板实际使用情况判断——见 ⑥ 段末的⑧**）；④**任务与互斥**——变更一律异步任务落 env_package_task（四态机同构：pending→running→succeeded/failed、输出尾部 200 行、超时上限沿包操作 600s、面板重启恢复 running→failed「面板重启中断」、两角色可看）；互斥双层：同环境+同管理器在途互斥（npm 与 bun 全局目录不同可并行）、与环境级任务同环境**双向**互斥（apt/dpkg 全局锁前置拦截，避免晦涩锁报错；dpkg 自身锁为兜底非唯一防线）；包任务不触发仓库代配/安装后引导/PM2 随装步骤；⑤**生效提示**——PHP 扩展装卸后 php-fpm 服务不自动重启（⚠️A5 同构不强制联动），任务终态后界面提示「如需让扩展生效，请重启 PHP-FPM 服务」并给既有重启入口；⑥**指定版本安装与切换（用户裁决 2026-12-09）**——管理员可查看某个包的可用版本（五个通道：系统包管理器复用环境本体的版本列表与比较；pip 用 pip 自身的查询；npm/bun/pnpm 查 npm 源的包元数据，源与安装命令同一配置；两角色可看；联网查询，用户打开版本选择时才查这一个包），并在安装时指定版本——已装包指定版本=切换到该版本（可新可旧），确认弹层写明目标版本比当前新还是旧；版本串经白名单校验；任务动作仍记安装或升级，目标版本落任务台账与审计；查不到可用版本如实提示原因（包在源里不存在与源不可达可能显示为同一句原因——pip 如此，如实合写不臆测）；⑦**bun/pnpm 代装（用户裁决 2026-12-09）**——node 环境未检出的 bun/pnpm 在页签内提供「安装」（管理员），经 npm 全局安装（走同一包安装任务、互斥、台账、审计与 npm 源配置；可选版本）；装完后该管理器出现在二级页签；本体出现在 npm 清单里，升级/卸载在那一行操作；面板运行 pnpm 全局命令时自行注入全局目录环境变量（PNPM_HOME 与 PATH），**不执行 pnpm setup、不改写 shell 配置**——任务输出告知全局命令目录位置，终端里直接使用需管理员自行加入 PATH；⑧**卸载警示按面板实际使用情况判断（用户裁决 2026-12-09）**——pm2 仅当应用管理里存在 Node 项目时提示；mongo-express 仅当该数据库工具已部署时提示；PHP 扩展仅当 phpMyAdmin 已部署时提示；包管理器自身与本体（npm/pip/setuptools/bun/pnpm）恒提示；经两条进程内读契约读取（应用管理「是否存在 Node 项目」、数据库工具「是否已部署」），读取失败保守按在用提示；⑨**非 Linux 不显示本页签（用户裁决 2026-12-09）**——环境概要下发 packageSupported=false 时页签不渲染（开发机上 Node/Python 设置页只有「版本」页签）；接口侧仍按二进制探测如实拒绝，不虚构（ENV_001 同构口径） | env_package_install_started / env_package_upgrade_started / env_package_uninstall_started（detail={envType, manager, 包名〔数组〕，指定版本时含目标版本}）+ env_package_task_finished（终态，detail 含 action/status/error 摘要；批量卸载一次发起一次终态，不逐包记审计） |

### 4.3 环境服务运维（S-54）

| 编号 | 需求 | 主流程与规则 | 审计 |
|------|------|-------------|------|
| FR-06 | 环境服务启停与自启（S-54-01） | 对已装环境执行服务启动/停止/重启与自启 enable/disable：经 systemd 通道生效（复用 service-mgmt SysdGateway 适配层资产，进程内共享非模块调用）；操作对象限定目录环境对应服务单元（⚠️A7 映射，不开放任意单元——全部系统服务清单治理归 service-mgmt；**Node 运行时型无服务单元不在操作对象集——入口禁用，对 node 的服务操作请求如实拒绝，⚠️A17**）；结果与失败原因如实呈现；未装环境的服务操作拒绝；**二次确认（v1.8 补齐，代码阶段必须落）**：「停止」「重启」执行前须经确认弹层（停止：「确认停止该服务？运行中的服务将被中断。」；重启：「确认重启该服务？服务将短暂中断。」），「启动」与自启开关不需确认；v0.6.0 实况为点击直接执行——本条为补齐，界面规格（PageSpec）已按需确认编写 | env_service_started/stopped/restarted/enabled/disabled（change） |
| FR-12 | 环境配置文件编辑（S-54-02，v1.6 补登 v0.6.0） | ①环境设置页「配置文件」栏列出该环境的主配置文件（内置清单，按发行版常见路径探测：nginx → nginx.conf；Apache → apache2.conf / httpd.conf；Docker → daemon.json；MySQL → mysqld.cnf，回退 my.cnf；Redis → redis.conf；PHP-FPM → php.ini、www.conf〔apt 系经通配符定位版本化目录〕；MongoDB → mongod.conf），每个文件带「是否存在」标记；②两角色均可查看文件内容；③管理员保存：文件不超过读取大小上限（⑧）→ 读入原内容留在内存 → 写入新内容（保持文件权限）→ 能校验的环境先校验（nginx：`nginx -t`，找不到 nginx 视为校验失败；Apache：apache2ctl / apachectl configtest 或 httpd -t，找不到校验器则跳过校验）→ 校验失败自动还原原内容并返回失败原因 → 通过后**使配置生效，并把生效结果带回界面（v1.8 设计补全）**：有服务单元且服务运行中——nginx 平滑重载，其他环境重启服务（等待完成，上限 90 秒）；无服务单元或服务未运行——不生效，如实说明「服务当前未运行，新配置将在服务下次启动时生效」（不因保存配置而顺带启动服务）；**生效失败时文件不回滚**——配置已通过校验、是用户想要的内容，失败原因通常在服务进程一侧；界面必须提示「配置已保存，但服务未能重新加载」+ 失败原因，并给出「重启服务」入口（经确认弹层，复用服务重启）；nginx 重载失败不再自动改做重启，是否重启由管理员决定 → 审计 env_config_updated（记录生效结果）；④文件不存在 / 读取失败 / 未知的文件标识 → 如实拒绝并说明原因；⑤Node.js、Python 无主配置文件，不提供本能力；⑥不提供上传下载、历史版本回看（OUT-15）与多文件批量操作；⑦配置文件内容为文件系统事实，面板不持久化、不入库；⑧**读取大小上限（v1.8）**：文件超过上限（编译期常量，D3 定值 1 MB）时拒绝读取并提示上限是多少（「文件大小超过读取上限 1 MB，无法在面板中打开」），设置页标注该文件不能在面板中查看和编辑；保存时内容同样不得超过上限；⑨**生效失败后的恢复方式（v1.8）**：手动修改后再次保存，或经「重启服务」入口重试；不提供一键还原保存前内容（OUT-15） | env_config_updated（change；detail={envType, fileId, path}，不含文件内容） |
| FR-13 | 常用设置修改（S-54-03，v1.6 补登 v0.6.0） | ①环境设置页「常用配置」栏按内置清单呈现常用项——键、显示名、提示、控件类型（文本 / 数字 / 开关）、所属文件、当前值（自对应配置文件按项匹配读取；文件不存在或未找到该项 → 空值；**匹配到的是被注释的示例行且取值为占位符形态〔如 Redis 默认配置的 `# maxmemory <bytes>`〕时同样按空值处理，v1.8**）；清单范围：nginx 工作进程数 / 单进程连接数 / Keepalive 超时 / 上传大小限制 / Gzip；Apache 请求超时 / KeepAlive / KeepAlive 最大请求数 / KeepAlive 超时；PHP-FPM 内存上限 / 上传文件上限 / POST 上限 / 最长执行时间 / FPM 最大子进程；MySQL 端口 / 最大连接数 / 监听地址；Redis 端口 / 监听地址 / 内存上限 / 空闲超时；MongoDB 端口 / 监听地址（Docker、Node.js、Python 无常用项，不显示此栏）；②两角色均可查看；③管理员保存：请求携带所改各项的键值——未知键 → 字段级校验失败；取值校验（去空白后非空、仅字母数字与 `. _ : + / = , -`、长度 ≤ 64）不合法 → 整体拒绝并指明项名；按键所属文件分组，先在内存中算出每个涉及文件的新内容，再逐个写入（已有该项 → 整行替换并保留缩进；没有 → 追加到文件末尾）；**涉及多个文件时任一文件写入失败，已写入的文件全部恢复为保存前内容——全有或全无（v1.8 设计补全）**；写回后走 FR-12 同一校验与生效流程（生效只做一次，生效结果同样带回界面）；Redis「内存上限」提示为「如 256mb；填 0 表示不限制」（**v1.8 修正**：原提示「空表示不限制」与取值校验不符——Redis 自身以 0 表示不限制，空值在配置文件里是非法写法，故按现有校验修正提示）；④审计 env_config_updated（记录环境与所改项名，不记录取值）；⑤只改所提交的项，未提交的项不动；**界面只提交改动过的项（v1.8 补齐：v0.6.0 实况为提交表单内全部项，未改动的空值或占位值会阻断保存）**；涉及的文件同样受读取大小上限约束（FR-12 ⑧） | env_config_updated（change；detail={envType, keys}，不含取值） |

## 第五部分：业务规则汇总

| 编号 | 规则 | 来源 |
|------|------|------|
| R-03 | 全部变更类操作写审计：安装/升级/卸载发起与终态、仓库源写入、服务启停自启、**版本切换（v1.6，detail 含目标版本）、配置文件保存与常用设置保存（v1.6，env_config_updated，detail 不含文件内容与取值）、包与扩展的安装/升级/卸载发起与终态（v1.9，env_package_* 四动作码，detail 含 manager 与包名〔数组〕）**；任务终态结果一并留痕；经 account-auth 审计契约（OHS） | idea.md §4.1 M1 / kb |
| R-08 | 外部命令一律字面量参数数组：apt/dnf/yum 及其子命令、systemctl、**配置校验命令（nginx -t、apache2ctl configtest 等，v1.6）、包管理命令（python3 -m pip、npm/bun/pnpm、dpkg-query/rpm 清单查询，v1.9）与包名白名单正则（逐管理器、首字符恒非 `-` 杜绝 argv 选项注入，进入参数前收窄——沿 VERSION_PATTERN 先例）；**版本串白名单（v1.9 用户裁决增补：指定版本复用目标版本格式校验）与 pnpm 命令的环境变量注入（Go 组装环境、不经 shell）**——不拼 shell 字符串、不注入用户输入 | idea.md §7 / kb |
| R-14 | 服务端校验全部输入：envType ∈ 九值目录（v1.4 +python）、服务动作 ∈ 枚举（node/python 不在服务操作对象集，⚠️A17）、任务查询参数、**目标版本格式（v1.6）、配置文件标识（内置清单内，v1.6）、常用项键与取值（内置清单 + 取值白名单，v1.6）、包管理请求的 manager ∈ package_manager 枚举且与环境组合合法（node→npm/bun/pnpm、python→pip、php_fpm→distro）、包名 ∈ 逐管理器白名单正则、目标版本格式白名单（v1.9 用户裁决增补）、批量卸载包数上限（v1.9）**——不信任前端 | idea.md §7 / kb |
| R-02 | 本模块全部接口位于 HttpOnly Cookie 会话之后；遵奉同源 + CSRF 全站协议 | idea.md §5.4 / kb |
| ADR-018 | 只读边界：环境列表/任务状态输出两角色同等；一切变更 admin 专属——readonly 界面无入口 + 越界请求被全局边界管控拒绝并提示原因 | D0 / kb |
| ⚠️A1 | 八环境静态目录（编译期数据非用户可配；v1.1 六→七：+MongoDB〔env_type=mongodb〕；v1.3 七→八：+Node.js〔env_type=node〕）；目录扩展走面板版本迭代 | D0 增量澄清（2026-11-16）+ v1.1 增量轮（2026-11-17，用户点名）+ v1.3 db-tools D0 拍板（2026-11-19） |
| ⚠️A8 | systemd 单元名一律规范全名（含 .service 后缀，映射表承载）：EnableUnitFiles/DisableUnitFiles 的 DBus 契约不自动补后缀（无后缀名 systemd 直接回 InvalidArgs——W1 实机缺陷 1 根因；StartUnit/LoadUnit 有服务端补全故仅 enable/disable 报错），目录统一全名消除不对称 | v1.1 增量轮拍板（2026-11-17，根因见 api D-13） |
| ⚠️A9 | 已装探测三态如实区分：通道级不可用（channel.available=false，页头横幅）/ 条目级探测失败（installed=null「探测不可用」——仅真错误：命令超时/通道异常等）/ 未装（installed=false——含包名完全不在包数据库形态）；dpkg 侧以 Status 字段判定（install/hold ok installed=已装；deinstall ok config-files=未装），包名不在数据库按未装呈现非错误；命令环境注入 LC_ALL=C 消除输出本地化影响；候选包名数组任一命中即已装 | v1.1 增量轮拍板（2026-11-17，W1 实机缺陷 2 根因修复口径，经主会话确认中 ⚠️） |
| ⚠️A10 | 第三方源代配机制（v1.0 设计声明 D-06、实现空转，v1.1 补真）：按 /etc/os-release 判定（ID+VERSION_CODENAME / ID_LIKE+VERSION_ID）目标发行版与代际；apt=写 /etc/apt/sources.list.d/mongodb-org-8.0.list（signed-by 引用面板经 HTTPS 下载的官方公钥 .asc，落 /usr/share/keyrings/，不依赖 curl/gpg 命令）；dnf/yum=写 /etc/yum.repos.d/{mongodb-org-8.0,docker-ce}.repo（gpgkey URL 内联）；MongoDB 版本轨道 8.0 ⚠️（现行稳定主轨，Debian12/Ubuntu22.04+/RHEL8/9 支持；待主会话确认）；代配清单：MongoDB 三系 + docker-ce RHEL 系（apt 系 docker 装发行版原生 docker.io 不代配；MySQL 官方源不代配——Debian12 无 mysql-server 属已知限制如实失败）；不支持组合任务 failed 如实 | v1.1 增量轮拍板（2026-11-17，经主会话确认中 ⚠️） |
| ⚠️A2 | apt + dnf·yum 双系探测择一（Debian 系 apt / RHEL 系 dnf 无则 yum）；第三方官方仓库源由面板代配（写入审计留痕）；两者皆无（非 Linux/无包管理器）时变更能力如实不可用 | D0 拍板 |
| ⚠️A3 | 异步任务 pending → running → succeeded/failed；同环境在途互斥；取消不做；任务台账持久化 | D0 拍板（持久化口径 D2 落定：**落 SQLite**） |
| ⚠️A4 | 已装环境再次安装=升级（先刷新包索引，安装仓库最新版，幂等）。**v1.6 修订**：「检测可升级版本并提示」已自二期转入（⚠️A21）；「指定版本切换」已自 OUT 转入（⚠️A22，v0.6.0 已发布）；升级=安装到仓库最新版的幂等语义不变 | D0 拍板 + v1.6 修订（d0-clarification-v0.7-iteration-2026-11-30.md C5 / §1.6） |
| ⚠️A5 | 安装完成后不强制 start/enable，尊重发行版包脚本默认行为；实况如实呈现 | D0 拍板 |
| ⚠️A6 | 卸载=包 remove（保留系统配置与数据目录）；强确认+风险提示（本域服务实况+关联模块静态警示，动态计数不做）；purge 二期不做 | D0 拍板（落地口径本 PRD FR-04 细化） |
| ⚠️A7 | 每环境每发行版族的包名、systemd 单元名、版本查询方式经目录条目编译期映射表承载（v1.1 起包名=有序候选数组、单元名=规范全名：Debian 系 nginx=[nginx]/apache=[apache2]/docker=[docker.io,docker-ce]/mysql=[mysql-server,mysql-community-server]/redis=[redis-server]/php-fpm=[php-fpm]/mongodb=[mongodb-org]；RHEL 系 nginx=[nginx]/apache=[httpd]/docker=[docker-ce,docker]/mysql=[mysql-server,mysql-community-server]/redis=[redis]/php-fpm=[php-fpm]/mongodb=[mongodb-org]；单元名 apt：nginx.service/apache2.service/docker.service/mysql.service/redis-server.service/php-fpm 版本化解析/mongod.service，dnf·yum：nginx.service/httpd.service/docker.service/mysqld.service/redis.service/php-fpm.service/mongod.service；**v1.3 +node：包名 nodejs 三系同、单元映射空（运行时型 ⚠️A17）、版本查询 node --version、需官方仓库源=true（NodeSource 三系 ⚠️A16）**） | D0 拍板 + v1.1 增量轮修订（多候选+全名）+ v1.3 Node 增量 |
| ⚠️A11 | 安装后配置就绪：数据库类（MySQL/Redis/MongoDB）安装/升级成功后 worker 自动引导（建账户/设密码+注册实例凭据到 database-mgmt，装完即可管）；PHP/nginx/Apache/Docker/Node 装完即用无引导（Node 为 v1.3 运行时型，⚠️A17）；卸载无引导；引导为独立后置步骤 | v1.2 D0 拍板（2026-11-17，d0-clarification-2026-11-17-bootstrap.md） |
| ⚠️A12 | 引导通道与账户：MySQL unix socket root auth_socket 免密建 dougong@localhost（ALL PRIVILEGES *.* WITH GRANT OPTION，不动 root）/ Redis CONFIG SET requirepass+CONFIG REWRITE（仅未设置时写）+bind 本机校验 / MongoDB localhost exception 建 admin root 用户；随机强密码 crypto/rand，AES-256-GCM 密文落库零回显；经 db-mgmt 进程内 OHS BootstrapAfterInstall | v1.2 D0 拍板 Q1/Q2/Q4 |
| ⚠️A13 | 引导幂等保守：目标实例已配置凭据 / MySQL 账户已存在 / Redis requirepass 已设 / MongoDB 已有用户 → 跳过不覆盖（bootstrap_status=skipped）；已装/已配置不重复引导；引导动作审计留痕 | v1.2 D0 拍板（conffile 保守先例） |
| ⚠️A14 | 引导失败独立维度：任务 status=包操作结果；bootstrap_status(succeeded/failed/skipped，NULL=无引导步骤)+bootstrap_note；安装成功但引导失败 → succeeded+bootstrap_status=failed，呈现「已安装·引导失败」+原因+恢复指引（重新安装/升级幂等重跑）；不混淆「已装」与「可治理」 | v1.2 D0 拍板 Q3 |
| ⚠️A15 | 引导服务联动细化（⚠️A5 细化）：引导路径可为配置而幂等 start DB 服务并等待引擎就绪（有界重试），enable 仍不强制；非引导环境维持 ⚠️A5 | v1.2 D0 拍板 |
| ⚠️A16 | Node 环境供给：NodeSource 官方源三系代配（apt keyring HTTPS 下载 / yum repo 文件，⚠️A10 同构，写入审计 env_repo_configured，次序前移至索引刷新之前）；LTS 大版本轨道钉死（NodeSource 仓库轨道编译期选定，具体版本号 D3 定稿；⚠️A4 升级语义不变=轨道内仓库最新版）；包名 nodejs 三系同；npm 随 nodejs 包供给不单独安装；版本查询 node --version（R-08 参数数组）；不支持组合任务 failed 如实 | v1.3 db-tools D0 拍板 Q1（2026-11-19） |
| ⚠️A17 | 运行时型环境无服务：Node 无常驻 systemd 服务单元——目录条目单元映射空，服务态/自启态字段不适用（null 如实呈现，不虚构），服务启停/自启入口对 Node 条目禁用（呈现「运行时环境无常驻服务」说明），服务操作请求对 node 如实拒绝；装完即用无引导（⚠️A11 无引导集 +Node）；⚠️A5 服务联动对 Node 不适用 | v1.3 db-tools D0 拍板（2026-11-19） |
| 本域推导 | 引导凭据安全：随机强密码（crypto/rand，不弱默认）；账户 host 限本机、bind 本机不公网暴露；密码密文落库（沿 CredentialVault/db-cred.key 0600 先例）永不回显（审计 detail/任务输出/响应均不含密码/密文/密钥） | v1.2 ⚠️A12/A13 + R-03 脱敏先例 |
| 本域推导 | 幂等语义：升级幂等（重复安装=终态一致）；服务启停幂等（重复 start 对已运行服务无副作用）；卸载幂等（未装时报 NOT_INSTALLED 如实拒绝，非静默成功）；引导幂等（已配置跳过，重新安装/升级重跑终态一致） | ⚠️A4/⚠️A13/同构先例 |
| 本域推导 | 越界拒绝不记审计：R-03 语义为「变更」留痕（与 site-mgmt/service-mgmt 同口径） | R-03 字面口径 |
| 本域推导 | 任务执行最小权限：包操作经专用低权执行通道（root 身份运行面板时以能力最小化方式执行；实现细节归 D3/后端工程，业务口径=不提权不扩散） | D0「最小权限」拍板 |
| ⚠️A20 | 环境配置管理（v1.6 补登，v0.6.0 已发布）：环境设置页承载①环境主配置文件编辑——内置清单按发行版常见路径探测；保存=内存保留原内容→写入→配置校验〔nginx/Apache〕→失败自动还原→通过后重载或重启服务；②常用设置——内置清单（键/显示名/提示/控件类型/所属文件），取值白名单字符与长度校验，整行替换、缺项追加，按文件分组读改写；两角色可看、admin 保存（**只读角色的输入框与开关置为不可编辑，v1.8**）；保存审计不含内容；Node/Python 无配置项；配置内容为文件系统事实不入库；**v1.8 设计补全**：读取大小上限 1 MB、生效结果如实回报（生效失败不回滚）、多文件写回全有或全无、历史版本回看不做（OUT-15） | v1.6 补登（d0-clarification-v0.7-iteration-2026-11-30.md §1.6 文档同步包）+ v1.8 用户裁决（2026-11-30） |
| 用户裁决（v1.8） | **配置生效结果如实回报**：保存成功与配置生效是两件事——生效失败时文件保留（不回滚），界面必须提示并给出「重启服务」入口；服务未运行时不因保存而启动；校验失败仍自动还原（校验是对内容本身的前置把关，与生效失败性质不同） | 用户裁决（2026-11-30，环境设置页产品局限 a） |
| 用户裁决（v1.8） | **中断类操作二次确认（补齐，代码阶段必须落）**：停止服务、重启服务、升级到最新、切换版本四类操作执行前须经确认弹层，弹层写明将发生什么（服务将中断 / 目标版本及其比当前新还是旧）；v0.6.0 实况为停止、重启、升级到最新点击直接执行，切换有轻量确认但未写明新旧关系 | 用户裁决（2026-11-30）；栈规则重启类操作须确认 |
| ⚠️A21 | 环境新版本提示（v1.6 新增）：已装环境检测仓库是否有更新版本，结论三态（有新版本/已是最新/无法判断）；只读依据本机包索引、不刷新索引、不联网；按环境缓存、任务终态重检；只提示不自动升级、不产生任务；「无法判断」不显示提示 | v1.6 新增（v0.7 迭代 C5） |
| ⚠️A22 | 仓库版本列表与切换（v1.6 补登，v0.6.0 已发布）：版本列表（标明当前，两角色可看）+ 指定版本切换（admin；含更旧版本，界面提示新旧关系；走既有安装类任务通道与互斥；任务动作仍记 install/upgrade；不动数据目录；Node/Python 同样适用） | v1.6 补登（d0-clarification-v0.7-iteration-2026-11-30.md §1.6 文档同步包） |
| ⚠️A23 | 包与扩展管理口径（v1.9 新增，D0 v1.2 Q1~Q11；2026-12-09 用户经 Gate 1 逐项拍板）：①范围=php_fpm/python/node 三类已装环境（其余六环境无包管理页签；非 Linux 不显示本页签——用户裁决 Q9，环境概要下发 packageSupported=false，接口仍如实拒绝）；②通道=PHP 扩展走发行版 php-* 包（apt/dnf·yum，pecl OUT——源码编译冲突；清单=已装扩展包查询滤基础包 + php -m 参考展示；不做扩展名↔包名映射）、Python 走 python3 -m pip 系统级（无 --user；PEP 668 EXTERNALLY-MANAGED 标记存在时自动 --break-system-packages 并如实警示）、Node 走 npm/bun/pnpm 全局包（LookPath 检出、二级页签选择、不聚合视图、npm 镜像沿 tools.npm_registry）；③操作集=清单（两角色）/可用版本查询（两角色；五通道；联网、用户打开版本选择时才查——用户裁决 Q8/Q11）/安装（单包；可指定版本，已装包指定版本=切换可新可旧）/升级（单包装到最新，纳入）/卸载（单包+多选批量，逐包串行任一失败任务 failed 不回滚）；批量安装升级/包级自动可升级检测 OUT；④bun/pnpm 代装（用户裁决 Q3/Q10）=未检出的 bun/pnpm 由面板经 npm 全局安装（复用包安装任务与 npm 源配置）；pnpm 全局命令由面板注入全局目录环境变量（PNPM_HOME 与 PATH），不执行 pnpm setup、不改写 shell 配置；bun/pnpm 自身的源配置 OUT；⑤台账=新表 env_package_task（四态机同构，沿 tool_deploy_task/app_task 独立建表先例；status/action 复用 env_task_status/env_task_action 取值域，同域不另立枚举；+目标版本列；迁移 027）；⑥互斥双层=同环境+同管理器包任务互斥 + 与环境级任务同环境双向互斥（dpkg 全局锁前置拦截；dpkg 自身锁为兜底）；⑦安全=包名白名单正则逐管理器（首字符非 `-`）+ 目标版本格式白名单（用户裁决增补）+ R-08 参数数组 + 只允许系统级/全局级；⑧卸载保护=编译期面板依赖包清单（pm2/mongo-express/npm 自身/bun·pnpm 本体/PHP 的 mysql 系·mbstring·zip·gd·curl 扩展〔去版本段匹配，rpm 系含 php-mysqlnd·php-pecl-zip〕/pip·setuptools）命中加重警示不硬阻断（知情决策 ⚠️A6 同构）；**警示按面板实际使用情况判断（用户裁决 Q7）**——pm2 仅当应用管理里存在 Node 项目、mongo-express 仅当该工具已部署、PHP 扩展仅当 phpMyAdmin 已部署；包管理器自身与本体恒在用；经两条进程内读契约读取（app-mgmt HasNodeProjects / db-tools ToolDeployed），读取失败保守按在用；⑨PHP 扩展装卸后 php-fpm 不自动重启（⚠️A5 同构；用户确认），界面提示需重启生效并给既有入口；⑩Windows/二进制缺席 LookPath 未检出如实拒绝（ENV_001 同构退化，不虚构） | v1.9 D0 拍板（d0-clarification-v071-env-packages-2026-12-09.md v1.2 Q1~Q11 用户裁决，2026-12-09） |

## 第六部分：状态流转（T2）

本域有 **1 个状态机定义**：任务四态机 env_task_status（⚠️A3，持久化）。**v1.9**：包与扩展任务（env_package_task）复用同一状态机定义与取值域（同构四态、终态不可逆、重启恢复同口径）——状态机定义仍 1 个，承载台账 2 张（环境级 env_install_task + 包级 env_package_task，见辨析表）。

| 当前状态 | 目标状态 | 触发 | 备注 |
|---------|---------|------|------|
| pending | running | worker 取出任务开始执行 | 创建即 pending（发起接口同步返回 taskId） |
| running | succeeded | 包操作命令链执行成功（退出码 0） | 终态；输出尾部定格 |
| running | failed | 包操作失败 / 仓库源写入失败 / 执行超时（上限编译期常量） | 终态；error+输出尾部定格 |
| running | failed | 面板重启恢复（启动扫描 running 任务） | error=「面板重启中断」（如实呈现，不虚构成功） |

**辨析表**（易混淆项澄清，防伪状态机）：

| 易混淆项 | 辨析 | 结论 |
|---------|------|------|
| 服务运行/自启状态 | systemd 实况投影（运行中/停止/自启开/关），随系统实况实时变化，无面板侧状态迁移存储 | 实况投影，非状态机 |
| 环境已装/未装 | 包管理器数据库实况的探测结论（已装+版本），非面板侧状态 | 实况投影，非状态机 |
| 「探测不可用」两义（v1.1 澄清，⚠️A9） | 通道级（页头：包管理器通道不存在）与条目级（卡片角标：该环境查询真错误）不同层语义，前者禁变更操作、后者仅该环境实况未知 | 分层判定值，非状态机 |
| 任务取消 | OUT-4 不做（包管理器中断态不安全）；「不提供」即无取消状态 | 显式 OUT |
| 通道可用性 | 环境探测的整值刷新结论（apt/dnf/yum/null），非对象状态 | 域级判定值 |
| Node 服务态（v1.3，⚠️A17） | 运行时型环境无常驻服务单元——服务态/自启态字段不适用（null），非「停止」态亦非探测失败；服务操作入口禁用为动作集约束非状态迁移 | 不适用语义（null），非状态机 |
| 引导结果 bootstrap_status（v1.2，⚠️A14） | 安装后配置就绪引导的一次性结果维度（succeeded/failed/skipped，NULL=无引导步骤），随任务终态定格，无流转语义；**与任务 status 独立**——任务 status 仍为包操作四态机，引导失败不改变任务 succeeded（包已装），仅 bootstrap_status=failed 标注「已安装·引导失败」 | 结果维度，非状态机（不新增状态机，仍 1 个 env_task_status） |
| 「有新版本可升」（v1.6，⚠️A21） | 新版本检测的只读结论（有新版本/已是最新/无法判断），随本机包索引与缓存时间变化，无生命周期流转 | 探测结论，非状态机 |
| 指定版本切换任务（v1.6，⚠️A22） | 走既有 env_task_status 四态机；切换到更旧版本不新增动作值（动作按实况仍记 install/upgrade） | 复用既有状态机与动作枚举，非新状态机 |
| 配置文件内容 / 常用项取值（v1.6，⚠️A20） | 文件系统事实，面板不持久化、不入库；保存=替换文件内容并使服务重载 | 外部事实源，非状态机 |
| 配置生效结果（v1.8） | 保存动作的一次性结果维度（已生效 / 生效失败 / 无需生效 + 动作 + 原因），随保存响应带回界面并写入审计 detail，无生命周期流转 | 结果维度，非状态机（仍 1 个 env_task_status） |
| 包与扩展任务（v1.9，⚠️A23） | env_package_task 复用 env_task_status 四态机定义与 env_task_action 取值域（install/upgrade/uninstall）——同域同构，非新状态机定义、非新动作枚举；台账为第二张表（沿 tool_deploy_task/app_task 独立建表先例），互斥粒度不同（同环境+同管理器） | 复用既有状态机定义（仍 1 个 env_task_status），新承载表非新状态机 |
| 包/扩展清单（v1.9） | php-* 已装包、pip list、npm/bun/pnpm 全局清单为各事实源（包数据库/pip 元数据/npm 全局目录）的只读投影，实时查询不缓存不落库，无生命周期流转 | 实况投影，非状态机（零包台账，与环境条目投影同哲学） |
| 面板依赖包警示命中（v1.9） | 卸载确认交互的前端呈现依据（编译期清单命中判定），不入库、不阻断、无流转 | 交互判定值，非状态机 |

无审批类状态流转（T3 N/A 依据）：环境变更为管理员即时发起的异步执行，无提交/授权环节；唯一授权边界=角色判定（ADR-018），属访问控制非审批流。

## 第七部分：查询与导出需求（T4/T5）

**查询（T4）**：

| 查询形态 | 筛选/排序维度 | 说明 |
|---------|-------------|------|
| 环境全景查询 | 无筛选（八条目全量，通道状态随响应） | 目录+实况合并呈现；两角色同等 |
| 任务列表查询 | envType? / status? 筛选，发起时间倒序 | 任务台账（低频操作量级小）；含引导结果角标（bootstrap_status）；两角色同等 |
| 单任务详情 | taskId 定位 | 输出尾部+失败原因+引导结果（bootstrap_status/note）；两角色同等 |
| 环境设置页概要查询（v1.6 补登） | envType（精确寻址） | profile：环境条目实况 + 是否有服务 + 配置文件清单（含是否存在）+ 常用项当前值；两角色同等 |
| 配置文件内容查询（v1.6 补登） | envType + fileId（内置清单内） | config-file：文件内容全文；两角色同等 |
| 仓库版本列表查询（v1.6 补登；v1.6 C5 扩展） | envType | versions：当前版本 + 版本列表 + 新版本检测结论（latest / upgradeAvailable）；两角色同等 |
| 新版本检测查询（v1.6 C5） | 无参数（全部已装环境，逐环境一条结论） | upgrade-check：三态结论 + 缓存时刻；结果缓存；两角色同等 |
| 包/扩展清单查询（v1.9） | envType + manager?（可省略=默认通道：php_fpm→distro、python→pip、node→npm） | package/list：可用管理器集（含版本）+ 包清单（名称/版本）+ php 的 php -m 参考区；实时查询不缓存；两角色同等 |
| 包任务列表查询（v1.9） | envType? / manager? / status? 筛选，发起时间倒序 | package-task/list：包任务台账（含包名摘要）；两角色同等 |
| 包任务详情（v1.9） | taskId 定位 | package-task/detail：输出尾部（逐包注记）+失败原因；两角色同等 |
| 可用版本列表查询（v1.9 用户裁决增补） | envType + manager? + packageName | package/versions：该包可用版本（新→旧）、当前版本、新旧关系、最新版；联网查询（用户打开版本选择时才查）；两角色同等 |

**导出（T5）**：无集合导出需求（环境八条目/任务低频台账；审计导出归 account-auth）。

**被引用关系（T1a）**：

| 被引用能力 | 消费方 | 方式 |
|-----------|--------|------|
| 环境未装实况（软引导） | docker-mgmt / database-mgmt / site-mgmt / db-tools（v1.3）引导态 | 关联模块 PageSpec 呈现「到环境管理安装」指引链接（无跨模块 API 硬依赖，AA 附录B）；db-tools 依赖缺失（PHP-FPM/Node/nginx）安装拒绝引导 |
| 环境实况读契约（v1.3） | db-tools 依赖就绪度（S-58-02/C-15-01） | 进程内读契约（PHP-FPM/Node/nginx 已装态与版本，单向）；Node 环境供给为 db-tools mongo-express 集成运行前置（FR-08） |
| 环境实况读契约（v1.4） | app-mgmt 依赖就绪度（S-60-02/C-16-01） | 进程内读契约（Python 已装态/版本/venv·pip 能力位，单向）；Python 环境供给为 app-mgmt 应用创建运行前置（FR-09）；缺失时 app-mgmt 创建拒绝软引导回本模块安装页 |
| 包与扩展管理的影响面（v1.9，⚠️A23；用户裁决增补） | app-mgmt / db-tools（读契约被消费 + 软警示被消费方向） | 卸载面板依赖包（pm2/mongo-express/PHP 五扩展）时先经两条进程内读契约判断面板是否实际在用（app-mgmt「是否存在 Node 项目」、db-tools「工具是否已部署」——新增提供，main 装配注入），在用才在确认弹层加重警示（无硬阻断；读取失败保守按在用）；卸载后 app-mgmt 的 PM2 就绪度探测与 db-tools 的依赖检测/工具实况如实呈现缺位并引导补装——均为其既有探测行为 |
| 消费方视角 | account-auth | 消费其审计写入（R-03）、会话鉴权与只读边界（R-02/ADR-018）契约 |
| 消费方视角 | service-mgmt | 共享 SysdGateway systemd 适配层资产（进程内适配器共享，非模块调用） |
| 消费方视角（v1.2） | database-mgmt | 消费其进程内 OHS BootstrapAfterInstall（建账户/设密码/注册实例与凭据，⚠️A12）——安装后配置就绪引导（单向依赖，与 cron-backup 消费 DumpStream 同构）；引导结果回传任务台账 |

## 第八部分：非功能性要求与异常场景

**N1 非功能性（已锁定项）**：八环境目录为编译期数据（v1.1 六→七，v1.3 七→八 +Node）；实况探测每请求实时（无缓存层）；任务台账量级小（低频安装/卸载积累）；包操作超时上限与任务输出尾部行数上限为编译期常量（D3 定值）；任务台账全量保留（低频事件，不建清理任务——避免常驻 goroutine）；代配公钥下载与源文件写入可注入测试（探测/文件 IO/HTTP 依赖注入——CI runner 环境无关，v0.1.2 CI 环境耦合 4 起教训预防）；**安装后配置就绪引导全注入化（v1.2）——MySQL socket root 建连/Redis CONFIG/MongoDB localhost exception 建用户/凭据注册均经网关接口注入替身，零 runner 实况引擎依赖（CI 环境耦合第 7 起预防；引擎实联归 Linux 目标环境冒烟）**。未锁定项（移交 D3）：任务输出尾部行数上限与包操作超时上限具体值；仓库源写入的具体路径与文件名；需官方仓库的环境-发行版组合清单（编译期映射表内容，v1.3 +NodeSource 三系）；**Node LTS 大版本轨道具体版本号与 NodeSource 源配置细节（v1.3，⚠️A16）**；面板数据目录/日志对任务执行的承载细节；引导服务就绪等待上限与随机密码长度（D3 定值）。**v1.6 增补**：新版本检测为只读命令（RHEL 系单条检测可达数秒）——列表页异步加载标记、服务端按环境缓存（时长 D3 定）；版本列表查询同为只读命令（超时 D3 定）；配置文件为整文件读取（主配置文件通常 KB 级；**v1.8：读取大小上限为编译期常量 1 MB，D3 定值**）。**v1.9 增补（包与扩展管理）**：包清单为只读命令（dpkg-query/rpm -qa、pip list、npm ls -g 等，超时沿已装查询 30s 量级，D3 定值）——清单量级通常数十至数百包，响应不分页（全量下发前端筛选）；包变更为异步任务（超时沿包操作 600s 上限、输出尾部 200 行、任务台账全量保留——与 env_install_task 同一套纪律与量级判断）；包名白名单正则、基础包排除清单（php-common/cli/fpm 等）、面板依赖包警示清单均为编译期常量；pip/npm/bun/pnpm 清单输出解析全注入化（伪执行器承载各管理器输出分支断言，零 runner 实况依赖——沿 envpack 全注入先例，CI 环境耦合预防）；bun/pnpm 清单输出格式随版本漂移，实联归 Linux 目标环境冒烟（待对齐-9）。

**N2 异常场景**：

| 场景 | 处理 |
|------|------|
| 包管理器通道不可用（非 Linux / apt 与 dnf·yum 皆无） | 变更类接口如实拒绝（ENV_001 语义）；列表照常呈现目录+通道不可用标注（观测不依赖通道——版本探测经通道时已装态呈现「探测不可用」，如实） |
| 逐环境包查询失败 vs 未装（v1.1 三态区分，⚠️A9） | 包名不在包数据库（dpkg "no packages found matching" / rpm "not installed"）=**未装**如实呈现（installed=false），非错误；仅真探测错误（命令超时/通道异常）条目级 installed=null「探测不可用」；通道级不可用与条目级失败分列呈现（页头横幅 vs 卡片角标） |
| 目标发行版/代际不在 MongoDB/NodeSource 等第三方源支持矩阵（v1.1 ⚠️A10，v1.3 +Node ⚠️A16） | 任务终态 failed（error 明示不支持组合），不写任何源文件；面板不虚构仓库可用性 |
| 包安装失败（网络不通/仓库不可达/依赖冲突） | 任务终态 failed + 命令输出尾部 + 失败原因如实呈现；不自动重试（操作者决策后重新发起，升级幂等） |
| 包操作超时 | 任务终态 failed（超时上限编译期常量）；输出尾部定格 |
| 同环境重复发起变更 | 在途互斥拒绝（pending/running 存在时，ENV_003 语义，data.taskId 指向在途任务） |
| 面板重启时任务在途 | 启动恢复：running 任务标 failed（error=面板重启中断）；不虚构 succeeded |
| 卸载时服务仍在运行 | 风险提示加重（本域 systemd 实况），知情决策不硬阻断 |
| 仓库源写入失败 | 任务终态 failed（不进入安装步骤）；已写入部分如实呈现于输出尾部 |
| 服务操作失败（systemd 拒绝/单元不存在） | 失败原因如实呈现（ENV_006 语义）；不虚构成功 |
| 未装环境发起卸载/服务操作 | 如实拒绝（NOT_INSTALLED 语义），非静默成功 |
| 对 Node 发起服务启停/自启（v1.3，⚠️A17） | 如实拒绝（运行时型无服务单元，不在操作对象集）；界面入口本就禁用并呈现说明；非静默成功 |
| node --version 查询失败/二进制不存在（v1.3，⚠️A16） | 二进制不存在=未装如实（installed=false）；查询真错误（超时等）=条目级探测不可用（installed=null，⚠️A9 三态同口径）；不虚构版本 |
| readonly 越界发起任何变更 | 全局边界管控拒绝并提示边界原因（ADR-018）；界面本就无入口 |
| 空任务列表 | 返回空列表 + 引导，非错误 |
| 安装成功但引导失败（v1.2，⚠️A14） | 任务 status=succeeded（包已装）+ bootstrap_status=failed + note 原因（如 socket 建连失败/CREATE USER 被拒/验证通道连不上/注册失败）；呈现「已安装·引导失败」+「重新安装/升级以重试引导」恢复指引；不虚构可治理 |
| 引导通道建连失败（MySQL socket 无 root auth_socket / 服务未就绪 / Redis/MongoDB 连不上） | 有界重试等待引擎就绪后仍失败 → bootstrap_status=failed + note 如实原因；不影响包安装 succeeded |
| 用户已有配置（账户已存在 / requirepass 已设 / MongoDB 已有用户 / 实例已配凭据） | 保守跳过不覆盖（bootstrap_status=skipped + note 说明）；不重置用户密码、不覆盖已有凭据（⚠️A13） |
| 引导注册验证失败（新凭据经 TCP 治理通道 Ping 不通） | bootstrap_status=failed + note（账户已建但面板验证通道连不上，如实呈现排查指引）；不写入未验证凭据（沿 D-03 先验证后落库哲学） |
| 非数据库环境 / 卸载 | 无引导步骤（bootstrap_status=NULL），任务照常终态（Node 为 v1.3 无引导集成员，⚠️A17） |
| 新版本检测失败 / 拿不到候选版本（v1.6 C5） | 结论「无法判断」：不显示标记、不以报错打扰列表；原因记日志，接口以 note 说明 |
| 本机包索引过期导致结论滞后（v1.6 C5） | 如实口径：检测依据本机索引，结论可能滞后；「升级到最新」动作自身先刷新索引（D-05），升级结果不受影响；界面说明「检测基于本机索引」 |
| 环境有任务进行中时查看版本 / 发起切换（v1.6） | 列表照常可看；发起切换被同环境互斥拒绝（ENV_003，data.taskId 指向在途任务） |
| 切换到比当前更旧的版本（v1.6 补登） | 允许；确认提示写明目标版本及比当前旧；任务动作仍记 upgrade；失败如实呈现；面板不做备份与回滚（OUT-7） |
| 指定版本在仓库中不存在（v1.6 补登） | 包管理器安装失败 → 任务 failed，输出尾部如实呈现 |
| 配置校验失败（v1.6 补登） | 自动还原保存前内容（文件回到原样），返回失败原因（ENV_008 data.reason）；服务不受影响 |
| 配置文件不存在 / 读取失败 / 未知的文件标识（v1.6 补登） | 如实拒绝（ENV_007，data 携带路径与原因）；设置页显示「文件不存在」且不可编辑 |
| 常用项取值不合法（v1.6 补登） | 整体拒绝（ENV_008 / 字段级校验失败），不写入任何文件，指明项名 |
| 常用项所属配置文件不存在（v1.6 补登） | 拒绝保存（ENV_007，data.fileId）；该项当前值显示为空 |
| 保存配置后服务重载 / 重启失败（v1.6 补登；**v1.8 设计补全**） | 文件已保存且校验通过，**不回滚**；接口把生效结果与失败原因带回界面，界面必须提示「配置已保存，但服务未能重新加载」+ 原因 +「重启服务」入口（经确认弹层）；审计记录生效结果；nginx 重载失败不再自动改做重启，是否重启由管理员决定；再次保存同一内容也会重新尝试生效 |
| 保存配置时服务未运行 / 该环境无服务单元（v1.8） | 不生效、不因保存而启动服务；界面如实说明「已保存；服务当前未运行，新配置将在服务下次启动时生效」（无服务单元的环境只提示「已保存」） |
| 配置文件超过读取大小上限（v1.8） | 拒绝读取并提示上限（「文件大小超过读取上限 1 MB，无法在面板中打开」）；设置页标注该文件不能在面板中查看和编辑、保存入口禁用；常用项中来自该文件的当前值为空；保存时内容超过上限同样拒绝 |
| 多文件写回中途失败（v1.8） | 已写入的文件全部恢复为保存前内容，整体返回失败并说明是哪个文件写失败；不生效；若某个文件恢复失败，如实提示需要人工检查的文件路径 |
| 中断类操作被误点（停止 / 重启 / 升级到最新 / 切换版本，v1.8） | 先经确认弹层，取消则不执行；确认弹层写明将发生什么（服务将中断 / 目标版本及其比当前新还是旧） |
| 对 Node / Python 打开环境设置页（v1.6 补登；**v1.9 修订**） | 设置页显示版本栏与「包与扩展」页签（v1.9 起 Node/Python 有包管理能力；仍无服务操作、无常用配置、无配置文件）；**非 Linux 上不显示「包与扩展」页签（v1.9 用户裁决），只有版本栏**，如实呈现运行时型无服务无配置 |
| 包管理器不可用（v1.9：bun/pnpm/pip 二进制未检出、环境未装、环境不支持包管理；pnpm 全局目录无法确定） | 如实拒绝（ENV_009 语义，data.reason 写明未检出的二进制或不支持原因）；清单接口同语义如实报错；**bun/pnpm 未检出时页签内另给「安装」入口（面板经 npm 代装，用户裁决）**；非 Linux 上页签不显示、接口仍如实拒绝（沿 ENV_001 退化口径） |
| 包名不合法（v1.9） | 字段级校验失败（AUTH_012 field=packageName，逐管理器白名单正则——首字符恒非 `-`）；不进入任何命令参数 |
| 对未安装的包发起卸载/升级（v1.9） | 如实拒绝（ENV_012 语义，非静默成功——沿环境卸载 ENV_004 幂等口径）；清单实时查询为准（面板外刚卸的包同样如实拒绝） |
| 包任务与环境任务并发（v1.9） | 同环境+同管理器包任务在途 → 新包操作拒绝（ENV_011 语义，data.taskId）；环境级任务在途 → 该环境包操作拒绝、包任务在途 → 该环境的环境级安装/升级/卸载/切换拒绝（ENV_003 语义扩展，data.taskScope 区分台账）；不同管理器（npm vs bun）可并行；dpkg 自身锁为兜底非唯一防线 |
| PEP 668 受保护系统（Debian 12+/Ubuntu 24.04+，v1.9） | 探测到 EXTERNALLY-MANAGED 标记 → pip install/uninstall 自动附加 --break-system-packages（面板=系统级运维工具，root 责任自担）；确认弹窗与任务输出如实注记「该系统的 Python 受发行版保护，面板以系统级方式安装」；标记不存在不附加 |
| 批量卸载部分失败（v1.9） | 逐包串行执行、输出环逐包注记；任一包失败 → 任务 failed（error 写明失败包名），已成功卸载的包不回滚、如实呈现（卸载无还原语义） |
| bun/pnpm 清单输出解析失败（v1.9） | 空清单 + note 如实说明（「未能解析包清单输出」），不虚构包、不报错打断页签（bun pm ls -g 无稳定 JSON，格式随版本漂移——实机验证归待对齐-9）；**bun 全局目录里一个包都没有时清单命令退出码非 0（本机实测）——同样按空清单处理，不报错** |
| 查不到包的可用版本（v1.9 用户裁决增补） | 如实提示（ENV_013 语义 + 原因）：版本查询命令失败/超时、包在源里不存在、源不可达——pip 对后两者报同一句，原因如实合写不臆测；版本选择区可重试，安装弹窗仍可改为不指定版本（装最新） |
| 指定版本在源里不存在（v1.9 用户裁决增补） | 包管理器安装失败 → 任务 failed，输出尾部如实呈现；已装包的当前版本不受影响（切换未发生） |
| 面板使用情况读不到（v1.9 用户裁决增补） | 卸载警示的在用判定读取失败（应用管理/数据库工具服务不可用）→ 保守按「在用」提示加重警示，不因读不到而漏警示；卸载本身不受阻 |
| PHP 扩展装卸完成后的生效（v1.9） | php-fpm 不自动重启（⚠️A5 同构不强制联动）；任务终态后界面提示「如需让扩展生效，请重启 PHP-FPM 服务」并给既有重启入口（经确认弹层）；服务未运行时提示下次启动生效 |

**N3 业务规则细节**：见第五部分规则汇总；补充——任务创建与首次状态落库同事务（创建即持久，防发起即失忆）；互斥判定与任务创建同事务原子（防并发双开）；服务启停对已处目标态幂等；**引导结果与任务终态同事务落库（bootstrap_status/note 随终态定格，防引导结果失忆）；引导凭据注册与审计同事务（db-mgmt 侧 R-03）**。**v1.9 包任务同构补充**：env_package_task 的创建+发起审计同事务、终态+终态审计同事务、双层互斥判定（跨 env_install_task 与 env_package_task 两表）在创建事务内原子完成（SQLite 单连接写串行不变）；重启恢复启动扫描两表（running→failed「面板重启中断」、pending 一并终态化）。

**N4 历史需求**：任务台账即环境变更历史（动作/发起者/终态/输出尾部）；操作追溯经 account-auth 审计日志（object_type=env_install_task；**v1.9：包与扩展变更历史同口径——env_package_task 台账即包操作历史，object_type=env_package_task**）；无独立环境变更历史表（台账即历史）。

## 第九部分：假设与待对齐项

**跨业务域集成**（Step 9）：

| 模式 | 集成点 | 说明 |
|------|--------|------|
| 遵奉者 | 会话鉴权与只读边界协议 | 全部接口位于登录会话后（R-02）；查看两角色同等、变更 admin 专属（ADR-018） |
| OHS（消费） | 审计写入接口（account-auth S-04） | 全部变更类操作 + 任务终态写审计（R-03） |
| OHS（消费，v1.2） | database-mgmt BootstrapAfterInstall | 安装后配置就绪引导：建账户/设密码/注册实例与凭据归 db-mgmt 实例层（进程内 OHS，单向依赖 env-mgmt→db-mgmt，⚠️A12）；引导结果（status+摘要，不含密码）回传任务台账；契约见 api-database-mgmt.md §5.1 |
| 共享适配层（非业务域集成） | service-mgmt SysdGateway | systemd 查询与操作复用同一适配器实现（进程内共享）；本模块服务操作限定目录环境单元，service-mgmt 保持全部单元治理；引导前确保 DB 服务 active 亦经此通道（⚠️A15） |
| OHS（提供，v1.3） | db-tools 环境实况读契约 | 依赖就绪度数据源：PHP-FPM/Node/nginx 已装态与版本（进程内读，单向被消费）；Node 环境供给（FR-08）为 db-tools mongo-express 集成运行前置；依赖缺失时 db-tools 安装拒绝软引导回本模块安装页（无跨模块 API 硬依赖） |
| OHS（提供，v1.4） | app-mgmt 环境实况读契约 | 依赖就绪度数据源：Python 已装态/版本/venv·pip 能力位（进程内读，单向被消费；能力位扩展字段口径归 D3——prd-app-mgmt.md 待对齐-3）；Python 环境供给（FR-09）为 app-mgmt 应用创建运行前置；缺失时软引导回本模块安装页（无跨模块 API 硬依赖） |
| 本机资源（非业务域） | apt/dnf/yum、systemd、**python3 -m pip、npm/bun/pnpm（v1.9）** | 经 envpack 适配器（R-08 参数数组）执行包操作与包清单查询；本机系统组件访问非外部业务系统对接（与 monitoring/service-mgmt 本机口径一致） |
| 包索引源（PyPI / npm registry，v1.9） | R-09 用户主动例外 | pip/npm/bun/pnpm 安装与升级联网拉取包索引源——用户主动发起的例外语义（与 app-mgmt pip 依赖安装、db-tools npm 下载、ACME 外呼同判）；清单查询（pip list/npm ls -g/dpkg-query）纯本机只读不外呼；面板零遥测不变；npm 镜像沿 tools.npm_registry 既有配置；**v1.9 用户裁决增补：可用版本列表查询同样联网（pip index versions / npm 源包元数据），用户打开版本选择时才查——并入同一例外** |
| OHS（消费，v1.9 用户裁决增补）+ 软警示方向 | app-mgmt / db-tools | 经两条进程内读契约读取「应用管理里是否存在 Node 项目」「数据库工具是否已部署」（消费方定义接口、main 装配注入；Go 包依赖方向不变），卸载面板依赖包（pm2/mongo-express/PHP 五扩展）命中编译期清单**且面板实际在用**才加重警示；读取失败保守按在用；卸载后其各自既有就绪度探测/依赖检测如实呈现缺位并引导补装 |
| 消费方视角（v1.7 登记） | cron-backup（MongoDB 备份） | 本模块供给的 MongoDB 环境是面板 MongoDB 备份功能的运行前提之一；备份执行另需系统装有 mongodb-database-tools（提供 mongodump）——该工具包的安装与版本管理不在本模块（OUT-14）：环境管理不负责安装，缺失或版本过旧时备份任务会失败并提示安装，本模块不自动补装；无跨模块硬调用（cron-backup 自行运行 mongodump，口径见 prd-cron-backup.md v1.1） |

**过程数据分类**（前置过滤，均不入领域对象清单）：

| 数据项 | 类别 | 处理方式 |
|--------|------|---------|
| 环境列表/任务列表筛选参数（envType/status） | P1 查询条件 | 接口查询参数，服务端校验（R-14） |
| 服务运行/自启状态、已装版本、通道可用性 | P2 展示数据 | 实时探测投影（响应即消亡，与 systemd_service 投影同构） |
| 任务在途标记（列表条目上） | P2 展示数据 | 由在途任务台账派生 |
| 安装/卸载/服务操作在途状态（按钮 loading） | P3 UI 交互状态 / P7 计算中间值 | 任务创建同步返回 + 任务详情轮询呈现；服务操作同步终态 |
| 命令输出尾部 ring 缓冲（执行中） | P7 计算中间值 | 执行链内存态，终态定格落库（output_tail 字段） |
| 引导随机强密码明文（v1.2） | P7 计算中间值 / 敏感 | 仅引导建连与加密内存态使用，加密后密文落 db_instance.cred_cipher（db-mgmt 侧），明文不落库不入审计不入输出（⚠️A12 零回显）；引导结果摘要（bootstrap_note）不含密码 |
| 环境目录条目（八环境静态清单+包名/单元名映射，v1.3 +node） | 编译期常量（技术载体） | 非用户可配数据，不入领域对象清单（与枚举池同性质，env_type 枚举入池承载标识语义，八值含 node） |
| 配置文件内容 / 常用项当前值 / 仓库版本列表 / 新版本检测结论（v1.6） | P2 展示数据（文件系统与包索引的只读投影）+ 编译期常量（配置文件清单、常用项清单） | 每次请求实时读取或按缓存读取，响应即消亡；不入领域对象清单、不入库；检测结论的服务端缓存为进程内短期缓存（面板重启清空） |
| 指定版本的目标版本串（v1.6） | P4 请求/响应结构 | 任务发起请求的参数，经格式校验后进入任务执行；仅内存态随任务消费，不落库（在途任务面板重启即标 failed，无需持久化） |
| 配置生效结果（已生效 / 生效失败 / 无需生效 + 动作 + 原因，v1.8） | P4 请求/响应结构 | 保存接口响应的一次性结果，随响应带回界面并写入审计 detail；不持久化、不入领域对象 |
| 包/扩展清单、可用管理器集与版本、php -m 已加载扩展（v1.9） | P2 展示数据（包数据库/pip 元数据/npm 全局目录的只读投影） | 每次请求实时查询，响应即消亡；零包台账不入库（与环境实况投影同哲学） |
| 包可用版本列表（v1.9 用户裁决增补） | P2 展示数据（包索引源/npm 源的只读投影） | 用户打开版本选择时实时查询，响应即消亡，不缓存不入库 |
| 包管理请求的 manager/packageName/packageNames/version（v1.9） | P4 请求/响应结构 | 白名单校验后进入任务执行；包名数组与目标版本随任务落库（env_package_task.package_names / version，台账字段非过程数据）；在途任务面板重启即标 failed |
| 面板依赖包警示命中与在用判定（v1.9） | P2 展示数据（服务端判定后随清单下发）+ 编译期常量 | 服务端按编译期清单命中并经读契约判断面板是否在用，结论以 packages[].warning 下发，前端只呈现；不入库不入审计 detail（确认交互归前端，与环境卸载风险提示同粒度） |

**假设与待对齐清单**：

| 编号 | 内容 | 状态 |
|------|------|------|
| 待对齐-1 | env_install_task 表结构 DDL（输出尾部字段形态、索引）；任务输出尾部行数上限与包操作超时上限具体值 | D3 拍板 |
| 待对齐-2 | 官方仓库源代配的落点路径与文件名约定；需代配的环境-发行版组合清单（编译期映射表内容） | D3 定 |
| 待对齐-3 | 环境列表页在途任务的呈现节奏（轮询间隔/手动刷新组合） | D4 定 |
| 待对齐-4（v1.2） | 安装后配置就绪引导细则：BootstrapAfterInstall OHS 签名与引导结果结构、各引擎引导通道网关方法、本机默认 identity 与 socket 候选、服务就绪等待上限与随机密码长度、bootstrap_status/note 字段与迁移、env_bootstrap/instance_bootstrapped 审计动作码 | D3 拍板（api-env-mgmt + api-database-mgmt） |
| 待对齐-5（v1.3） | Node 增量细则：LTS 大版本轨道具体版本号、NodeSource 源配置落点（apt keyring/yum repo 文件名，⚠️A10 同构）、env_type CHECK 扩 node 八值迁移（表重建）、node 服务操作拒绝错误码语义、Node 条目 PageSpec 呈现（服务态 null/入口禁用说明） | D3/D4 拍板（api-env-mgmt + PageSpec） |
| 待对齐-6（v1.6 C5） | 新版本检测细则：各包管理器的检测命令口径与版本先后判定、结论缓存时长、列表页呈现节奏（列表先出、标记后到）、rpm 系「可升级到的版本」取法 | **已关闭（api-env-mgmt.md v1.6 D-24 定稿）**：apt 系 `apt-cache policy` + `compare-versions`；rpm 系 `dnf` 或 `yum check-update --cacheonly`（W-04 补 `--cacheonly`）；缓存 TTL 600s、任务终态失效；列表先出标记后到（upgrade-check 异步）；rpm 系 latest 取 check-update 输出 |
| 待对齐-7（v1.6 补登；**v1.8 已裁决**） | 配置保存后的「生效结果」未回报：重载或重启服务失败时文件已保存且接口仍返回成功（v0.6.0 实现如此）；是否增加生效结果提示与失败处理 | **已裁决（用户裁决，2026-11-30）**：生效结果与失败原因随保存接口带回界面；生效失败不回滚文件、界面必须提示并给出「重启服务」入口；服务未运行时不因保存而启动；nginx 重载失败不再自动改做重启。落稿：FR-12 ③⑨、第五部分规则、N2、api-env-mgmt.md v1.7（D-21/D-25）、PageSpec admin/readonly v1.7；代码阶段落 |
| 待对齐-8（v1.6 补登；**v1.8 部分关闭**） | v0.6.0 配置能力的已知局限：Redis「内存上限」提示写「空表示不限制」但空值被校验拒绝；配置文件读取无大小上限；无历史版本回看；常用项清单为编译期数据不可扩展 | **用户裁决（2026-11-30）：修 4 处 + 读取大小上限**——①Redis「内存上限」提示按现有校验修正为「填 0 表示不限制」，并约定示例占位行按未配置读取（FR-13 ①）；②配置文件读取加大小上限 1 MB（FR-12 ⑧）；③只读角色常用配置输入框置为不可编辑（第三部分、PageSpec）；④多文件写回全有或全无（FR-13 ③）；**历史版本回看不做，转入 OUT-15**；常用项清单为编译期数据不可扩展=既定设计（⚠️A20，非缺陷）。代码阶段落 |
| 待对齐-9（v1.9） | 包管理实机细则：bun pm ls -g / pnpm list -g --json 输出格式与解析容错（bun 无稳定 JSON，随版本漂移）；pip list JSON 前置警告行剥离规则；PHP 基础包排除清单的 rpm 系包名形态；apt 系「已装状态过滤 + 元包不单列」在实机的回归（Gate 1 订正 W-07）；面板依赖包警示清单的维护节奏；**pnpm/bun 更早版本的全局目录约定**（v1.9 用户裁决增补：注入规则按 pnpm 12 / bun 1.4 本机实测与 pip 24 服务器只读核对定稿，pnpm 9/10 等更早版本的目录约定与报错形态待实机验证）。**已关闭子项**：EXTERNALLY-MANAGED 探测改 python3 自报标准库目录（api D-29，Gate 1 订正 W-08），不再依赖固定路径集 | D3 定稿 + Linux 实机冒烟验证（api-env-mgmt v1.9 承载契约） |
| 说明 | ⚠️A1~A17 为 D0 增量澄清拍板（A1~A7 2026-11-16；A8~A10 W1 修复轮；A11~A15 2026-11-17；A16~A17 本轮 2026-11-19 db-tools D0，记录于 BA/AA 附录与 d0-clarification-2026-11-17-bootstrap.md / d0-clarification-db-tools-integration-2026-11-19.md），**⚠️A23 为 v1.9 包管理增量 D0 口径（d0-clarification-v071-env-packages-2026-12-09.md v1.2 Q1~Q11，2026-12-09 用户经 Gate 1 逐项拍板）**，本 PRD 沿用为 FR 依据；用户改判的四项（代装/按使用情况警示/指定版本/非 Linux 隐藏页签）已同步 BA/AA/FL/PRD 与 api/PageSpec | 已登记（D0/D1） |
| 说明 | BA ⚠️A6「列出警示（Docker 有容器/MySQL 有实例/nginx 有站点时列出）」在本 PRD 落地为「本域服务实况警示+关联模块静态影响文案」，动态跨模块计数显式 OUT-9（无跨模块硬调用纪律）；如需动态计数二期与关联模块 OHS 联动设计 | 本 PRD 细化（Gate 1 呈现） |

## 附录：PRD 完备性检查报告

**功能类型**：主数据/台账混合型——环境全景为实况投影台账（只读）+ 环境变更任务为单据型（四态状态机、异步执行、无审批）+ **包与扩展任务为单据型（v1.9，同构四态复用，第二台账 env_package_task）+ 包/扩展清单为实况投影（只读，零台账）**；无集合导出；无外部系统集成（apt/dnf·yum/systemd/pip/npm/bun/pnpm 为本机系统组件；PyPI/npm registry 联网为用户主动 R-09 例外）。

### 第一层：通用必检项 G1-G5

| # | 检查项 | 结果 | 依据 |
|---|--------|------|------|
| G1 | 业务目标 | ✅ | 第一部分：环境本体供给能力补位（软件包层）、四层分界、安全纪律 |
| G2 | 功能范围 | ✅ | 第二部分：IN 14 项（v1.6 +新版本检测与提示 / 仓库版本列表与切换 / 环境配置文件编辑 / 常用设置修改；**v1.9 +IN-14 包与扩展管理**）/ OUT 24 行（编号 1~23 含 2a；v1.6 OUT-6/7/8 三项修订；v1.7 +OUT-14；v1.8 +OUT-15；**v1.9 +OUT-16~23 八行**〔pecl / 用户级项目级包 / 版本钉死 / 批量安装升级 / 包级可升级检测 / bun·pnpm 本体与镜像 / 其余六环境插件 / 清单导出与依赖树〕；**v1.9 用户裁决：-10/-18/-21 三行改述〔非 Linux 隐藏页签 / 版本钉死转入 IN-14 / bun·pnpm 本体安装转入、自身源配置仍不做〕**） |
| G3 | 角色定义 | ✅ | 第三部分：2 角色 + 访客不涉及声明（v1.9：包清单与可用版本列表两角色、包变更 admin 同步登记） |
| G4 | 领域对象 | ✅ | domain-model.md（v1.32：**+env_package_task 新聚合根**〔四态任务状态机复用 env_task_status 取值域，落 SQLite，迁移 027〕；env_install_task 聚合根不变；环境条目/发行版映射不变；包清单为零台账只读投影） |
| G5 | 对象关系 | ✅ | domain-model.md「与上级关系」列；无子流程（两任务状态机均为聚合根本体）；无关联领域对象（app-mgmt/db-tools 档案经进程内读契约读取、不持对方聚合根 ID） |

### 第二层：按类型必检项 T

| # | 检查项 | 适用性 | 结果 | 依据 |
|---|--------|--------|------|------|
| T1 | 业务字段 | 适用 | ✅ | domain-model.md 领域对象清单（任务全字段/条目投影字段；v1.9 +env_package_task 全字段） |
| T1a | 被引用关系 | 适用 | ✅ | 第七部分：软引导被消费（v1.3 +db-tools）+ 环境实况读契约被 db-tools 消费（v1.3）+ 消费方视角五条（v1.2 +database-mgmt BootstrapAfterInstall OHS）+ **v1.9 包管理影响面（app-mgmt/db-tools 软警示方向，零新契约）** |
| T2 | 状态流转 | 适用 | ✅ | 第六部分：env_task_status 四态机（1 个定义，v1.9 起 2 张台账承载）+ 14 项辨析（v1.3 +Node 服务态 null 不适用语义，v1.6 +3〔新版本结论/切换任务/配置内容〕，v1.8 +配置生效结果，**v1.9 +3〔包任务复用状态机定义/包清单投影/警示命中判定〕**；均非新状态机定义） |
| T3 | 审批规则 | 无审批语义 | ➖ N/A | 管理员即时发起异步执行，无授权环节 |
| T4 | 查询筛选条件 | 适用 | ✅ | 第七部分：环境全景/任务筛选/单任务三形态 + v1.6 四形态（环境设置页概要 / 配置文件内容 / 仓库版本列表 / 新版本检测）+ **v1.9 四形态（包清单 / 可用版本列表〔用户裁决增补〕/ 包任务列表 / 包任务详情）** |
| T5 | 导出需求 | 无导出 | ➖ N/A | 第七部分（v1.9：包清单导出 OUT-23） |
| T6 | 对接系统 | 无外部系统 | ➖ N/A | 包管理器/systemd 为本机组件（第九部分声明）；v1.6：配置校验命令与版本查询命令同为无外部系统对接；**v1.9：PyPI/npm registry 为用户主动 R-09 例外（第九部分登记），清单查询纯本机** |
| T9 | 输入输出规格 | 适用 | ✅ | FR-01~14 的 I/O 描述（任务输出尾部/实况投影/终态反馈/引导结果/版本列表/配置文件内容/常用项/新版本结论/**包清单与包任务输出**） |

### 第三层：加分项 N1-N4

| # | 检查项 | 结果 | 说明 |
|---|--------|------|------|
| N1 | 非功能性要求 | ✅（部分锁定） | 九条目/实时探测/量级/台账全量保留/引导全注入化已锁定；上限值与映射表内容、引导等待上限/密码长度、Node LTS 版本号与 NodeSource 源细节、v1.6 新版本检测缓存时长与命令超时 D3 定（待对齐-1/-2/-4/-5/-6）；**v1.9：包清单只读 30s 量级/包变更沿 600s/白名单正则与两张编译期清单/解析全注入化已锁定，bun·pnpm 输出格式实机验证归待对齐-9；**用户裁决增补：版本列表查询超时 15s、返回上限 100，HTTP 客户端与命令均走注入面** |
| N2 | 异常场景 | ✅ | 46 个异常分支（机械核验表行数；v1.6 +11；v1.8 +4；**v1.9 +11：原 +8〔包管理器不可用、包名不合法、未装包卸/升、包任务与环境任务并发、PEP 668、批量卸载部分失败、bun/pnpm 清单解析失败、PHP 扩展生效提示〕+ 用户裁决增补 +3〔查不到可用版本、指定版本在源里不存在、面板使用情况读不到〕；另修订 Node/Python 设置页行 +包与扩展页签〔非 Linux 不显示〕与包管理器不可用行〔未检出可代装〕**） |
| N3 | 业务规则细节 | ✅ | 第五部分规则汇总 32 条（机械核验；v1.6 +⚠️A20~A22 三条，R-03/R-08/R-14 扩展；v1.8 +配置生效结果如实回报、中断类操作二次确认两条；**v1.9 +⚠️A23 一条，R-03/R-08/R-14 再扩展**）+ 事务补充（引导结果与终态同事务；**v1.9 包任务创建/互斥/终态同事务、重启恢复两表扫描**） |
| N4 | 历史需求 | ✅ | 任务台账即历史 + 审计追溯 |

### 检查结论

```
## PRD 完备性检查 — 通过

功能类型：主数据/台账混合型（环境实况投影台账 + 环境变更任务单据 + 安装后配置就绪后置机制 + 包与扩展任务单据与包清单投影〔v1.9〕）
检查项：G 5/5 通过；T 适用项 6/6 通过（T1/T1a/T2/T4/T9 + 幂等并入 N3，T3/T5/T6 N/A 有据）；N 4/4
v1.2 增量复核：FR-07 安装后配置就绪（机制型，无新状态机——引导结果为独立维度并入 T2 辨析）；G2 IN 7/OUT 12；T1a +db-mgmt OHS 消费；N2 +5 引导异常分支；领域对象 env_install_task +引导结果字段（domain-model v1.22）；枚举 +bootstrap_status 入池
v1.3 增量复核：FR-08 Node 环境供给（⚠️A16/A17 横切口径，无新状态机——Node 服务态 null 并入 T2 辨析）；G2 IN 8/OUT 14；T1a +db-tools 环境实况读契约被消费；N2 +2 Node 异常分支；领域对象零新增（环境条目 env_type 八值同步 +node，domain-model v1.24）；枚举 env_type 扩 node 八值（D1 已登记入池，本轮 D2 确认）；待对齐-5 移交 D3/D4
v1.4 增量复核：FR-09 Python 环境供给（⚠️A18 横切口径，无新状态机——Python 服务态 null 并入 T2 辨析沿 Node 同判）；G2 IN 9/OUT 13（OUT-12 修订为多版本 OUT）；T1a +app-mgmt 环境实况读契约被消费；领域对象零新增（环境条目 env_type 九值同步 +python，domain-model v1.27）；枚举 env_type 扩 python 九值（D1 已登记入池，本轮 D2 确认）；能力位扩展字段/候选包名矩阵移交 D3（prd-app-mgmt.md 待对齐-3）
v1.5 增量复核：FR-08 增补 ⑥随装 PM2 / ⑦Node 就绪度被 app-mgmt 消费（⚠️A19，无新状态机、无新环境条目——PM2 是 Node 的随装件，失败不改变任务终态）；G2 IN 9/OUT 13 不变；T1a +app-mgmt Node 就绪度读契约被消费；N2 +PM2 安装失败 / 开机自启注册失败两条（均为尽力而为分支）；领域对象零新增、枚举零新增；随装结果只进任务输出环，不入台账字段
v1.6 增量复核：FR-10 环境新版本检测（C5，查看类只读探测，三态结论，非状态机）+ FR-11 仓库版本列表与切换 / FR-12 环境配置文件编辑 / FR-13 常用设置修改（v0.6.0 已发布能力补登）；G2 IN 13/OUT 14 行（OUT-6 自动升级不做、OUT-7 系列升级与回滚保障不做、OUT-8 +例外二）；T4 +4 查询形态；N2 +11、N3 +3；第六部分辨析 +3（新版本结论/切换任务/配置内容均非新状态机）；领域对象零新增（配置内容、版本列表、检测结论均为只读投影或编译期常量，过程数据表 +2 类）；枚举零新增（常用项控件类型 text/number/switch 为编译期控件类型，非枚举池条目）；待对齐 +3（-6 检测细则 D3/D4、-7 配置生效结果未回报、-8 v0.6.0 已知局限）
v1.7 登记复核：OUT +1（OUT-14 mongodb-database-tools 的安装与版本管理不做——面板 MongoDB 备份的依赖登记，口径归 cron-backup）、第九部分集成表 +1（消费方视角 cron-backup）；FR 零变更、IN 13 不变、枚举与状态机零新增；完备性结论不变

v1.8 增量复核：用户裁决落实（环境设置页产品局限修 4 处 + 读取大小上限；四类中断类操作二次确认补齐）——FR-06 / FR-11 / FR-12 / FR-13 修订（无新 FR），G3 只读角色行、第五部分规则 +2、第六部分辨析 +1（配置生效结果为结果维度，非状态机）、N1 读取上限定值、N2 +4、过程数据 +1、OUT +1（OUT-15）；待对齐-7 关闭、待对齐-8 部分关闭；G 5/5、T 适用 6/6、N 4/4 结论不变；领域对象零新增、枚举零新增、无迁移；除标注「v0.6.0 已发布」的既有行为外，本轮全部为设计补全，代码阶段落

v1.9 增量复核：包与扩展管理（d0-clarification-v071-env-packages-2026-12-09.md v1.2 Q1~Q11 用户裁决，⚠️A23 已拍板）——FR +1（FR-14，C-14-06 承载）；G2 IN 13→14 / OUT +8（16~23）；G3 两角色行同步（包清单两角色/包变更 admin）；第五部分 +⚠️A23、R-03/R-08/R-14 扩展；第六部分状态机定义仍 1 个（env_task_status 复用，承载台账 2 张）+ 辨析 +3；第七部分 T4 +3 形态、T1a +包管理影响面（软警示）；N1 增补（清单只读/解析全注入化/编译期两清单）；N2 +8（35→43）+1 行修订；N3 +包任务事务补充；第九部分集成 +2 行（PyPI/npm registry R-09 用户主动例外 / app-mgmt·db-tools 软警示）、过程数据 +3 类、待对齐-9；**新聚合根 env_package_task（domain-model v1.32，迁移 027_env_package_task.sql）**；枚举 +package_manager 入池（npm/bun/pnpm/pip/distro 五值）、env_task_status/env_task_action 取值域复用注记（零新状态/动作枚举）；G 5/5、T 适用 6/6、N 4/4 结论不变。**用户裁决增补复核（2026-12-09）**：IN 集合不变（IN-14 扩写 ⑤~⑨）；OUT 行数不变（-10/-18/-21 三行改述）；FR-14 +⑥~⑨ 段（指定版本/代装/按使用情况警示/非 Linux 隐藏页签）；N2 +3（43→46）；第七部分 T4 +1 形态、T1a +两条读契约；领域对象零新增（env_package_task +目标版本列——迁移 027 尚未落码，仍为纯建表）；G 5/5、T 适用 6/6、N 4/4 结论不变

可进入 API 设计阶段（D3，本技能 d3-api.md）
```

## 更新记录

| 版本 | 日期 | 更新说明 |
|------|------|---------|
| v1.9 | 2026-12-09 | v0.7.1 环境包管理增量轮（用户原话「像 php 可以管理插件安装啊，python 的 pip 管理啊，node 的 npm、bun、pnpm 包等好用的管理功能也给加进去啊」；d0-clarification-v071-env-packages-2026-12-09.md v1.2 Q1~Q11 用户裁决〔2026-12-09 拍板〕；D1 BA/AA/FL v1.7 级联）：①G1 +v1.9 增量段（包层三通道/新台账/双层互斥/面板依赖包警示）与包层分界声明；②G2 IN +1（IN-14 包与扩展管理）/ OUT +8（OUT-16 pecl / OUT-17 用户级项目级包 / OUT-18 版本钉死 / OUT-19 批量安装升级 / OUT-20 包级可升级检测 / OUT-21 bun·pnpm 本体与镜像 / OUT-22 其余六环境插件 / OUT-23 清单导出与依赖树）；③FR +FR-14（C-14-06：三环境通道与清单/单包安装升级/单包+多选批量卸载/任务与双层互斥/生效提示/Windows 退化）；④G3 两角色行、第四部分对应说明（12 子模块/admin 11 菜单行）同步；⑤第五部分 +⚠️A23（九项横切口径）、R-03/R-08/R-14 扩展（env_package_* 四审计码/包管理命令与包名白名单/manager 与包名校验）；⑥第六部分状态机定义仍 1 个（env_task_status 复用，台账 2 张）+ 辨析 +3；⑦第七部分 T4 +3 形态、T1a +包管理影响面（软警示方向）；⑧N1 增补（清单只读 30s 量级/变更沿 600s/解析全注入化/编译期清单）、N2 +8（35→43）+ Node/Python 设置页行修订、N3 +包任务事务补充；⑨第九部分集成 +2 行（PyPI/npm registry R-09 用户主动例外 / app-mgmt·db-tools 软警示）、过程数据 +3 类、待对齐-9；⑩完备性增量复核通过（G 5/5、T 适用 6/6、N 4/4）；**新聚合根 env_package_task（domain-model v1.32，迁移 027_env_package_task.sql 纯建新表）**；枚举 +package_manager 入池（五值），env_task_status/env_task_action 取值域复用注记；**Gate 1 订正（不升版本，2026-12-09，主会话复核）**：FR-14 ①③ 与 ⚠️A23 ⑦ 随 api v1.9 订正同步（apt 系清单带已装状态过滤、只列版本化真实包、基础包不可经本页签卸载；PEP 668 探测口径改 python3 自报标准库目录；面板依赖清单按去版本段扩展名匹配并补 npm 自身，警示文案由服务端随清单下发）；包任务路径改三段式 /env/package-task/*；待对齐-9 关闭 EXTERNALLY-MANAGED 路径集子项 |；**用户裁决增补（不升版本，2026-12-09；Q1~Q11 逐项选择确认，本轮未落码未提交）**：IN-14 扩写 ⑤~⑨（可用版本查询 / 指定版本安装与切换 / bun·pnpm 代装 / 卸载警示按实际使用情况判断 / 非 Linux 隐藏页签）；-10、-18、-21 三行改述、-9 行加注；FR-14 同步；R-08/R-14 补版本串白名单与环境变量注入；第七部分 T4 +1、T1a +两条进程内读契约；N2 +3（43→46）；待对齐-9 补注；与 api v1.9（D-31/D-32、ENV_013、GET /env/package/versions）、PageSpec v1.8、BA/AA/FL v1.7、domain-model v1.32、api-app-mgmt / api-db-tools 提供方登记同步
| v1.8 | 2026-11-30 | 用户裁决落实（对 v0.6.0 已发布行为的设计补全，代码阶段落；原待对齐-7/-8 的处理结论）：**一、环境设置页产品局限修 4 处 + 读取大小上限**——①FR-12 ③修订：保存后生效结果带回界面（有服务且运行中→nginx 平滑重载 / 其余重启服务〔≤90s〕；服务未运行或无服务单元→不生效并说明，不因保存而启动）；生效失败**不回滚文件**（配置已通过校验且是用户想要的内容），界面必须提示并给出「重启服务」入口；nginx 重载失败不再自动改做重启；审计记录生效结果；FR-12 +⑧读取大小上限（编译期常量 1 MB，超限拒绝读取并提示上限）、+⑨生效失败后的恢复方式；②FR-13 ③修订：多文件写回全有或全无（任一文件写失败，已写入文件全部恢复）；⑤界面只提交改动过的项（v0.6.0 实况为提交全部项）；FR-13 ①：示例占位行按未配置读取，Redis「内存上限」提示修正为「填 0 表示不限制」（按现有校验修正提示：Redis 自身以 0 表示不限制，空值是非法写法）；③G3 只读角色行：常用配置输入框与开关置为不可编辑（disabled）；**二、环境页四类操作二次确认登记为补齐**——FR-06（停止/重启）、FR-11（升级到最新/切换）：v0.6.0 实况为停止、重启、升级到最新点击直接执行，切换有轻量确认但未写明新旧关系，代码阶段必须落；**三、范围与登记**——OUT +1（OUT-15 历史版本回看不做）；第五部分 +2 条规则、⚠️A20 补注；第六部分辨析 +1；N1 读取上限定值；N2 +4（生效失败行改述 + 服务未运行时保存 / 超读取上限 / 多文件写回中途失败 / 中断类操作确认）；过程数据 +1；待对齐-7 关闭、待对齐-8 部分关闭；④完备性增量复核通过（G 5/5、T 适用 6/6、N 4/4）；领域对象零新增、枚举零新增、无迁移；**Gate 1 订正（不升版本）**：输入指针 D1 三文档 v1.5→v1.6（W-01）；待对齐-6 状态由「D3/D4 拍板」改为「已关闭」（api v1.6 D-24 定稿，W-03） |
| v1.7 | 2026-11-30 | 跨模块登记（批4 cron-backup MongoDB 备份的依赖登记；口径见 prd-cron-backup.md v1.1 OUT-14 与 N2）：①OUT +1 行（OUT-14：mongodb-database-tools 的安装与版本管理不做——面板的 MongoDB 备份功能需要系统装有 mongodb-database-tools，环境管理不负责安装，缺失或版本过旧时备份任务失败并提示安装，不自动补装）；②第九部分跨业务域集成 +1 行（消费方视角：cron-backup MongoDB 备份）。**FR-01~13 行为零变更**、IN 集合不变、无新枚举、无新状态机、无迁移；完备性检查结论不变 |
| v1.6 | 2026-11-30 | v0.7 迭代增量轮（d0-clarification-v0.7-iteration-2026-11-30.md §1.3 C5 + §1.6 文档同步包，D1 BA/AA/FL v1.5 级联）：**①C5 环境新版本提示**——G2 IN +FR-10（只读三态检测、依据本机包索引、按环境缓存、只提示不自动升级，⚠️A21），OUT-6 改述为「自动升级不做」；**②v0.6.0 环境设置页文档补登**（功能已做、文档未跟上）——FR-11 仓库版本列表与切换（⚠️A22）、FR-12 环境配置文件编辑、FR-13 常用设置修改（⚠️A20），OUT-7 改述（指定版本切换转入；系列升级与回滚保障不做）、OUT-8 +例外二（环境主配置文件归本模块）；③⚠️A4 修订（检测提示与指定版本切换均转入），R-03/R-08/R-14 扩展（审计动作 env_config_updated、配置校验命令参数数组、版本/文件标识/常用项校验）；④第三部分角色、第四部分对应关系、第六部分辨析 +3、第七部分 T4 +4 形态、N1 增补、N2 +11、过程数据 +2 类；⑤第九部分 待对齐-6（检测细则 D3/D4）、待对齐-7（配置生效结果未回报）、待对齐-8（v0.6.0 已知局限）；⑥完备性增量复核通过（G 5/5、T 适用 6/6、N 4/4）；领域对象零新增、枚举零新增、无迁移。C5 部分为新设计待落码；补登部分已随 v0.6.0 落码；⑦记录整理：更新记录中重复的两行 v1.1 合并为一行（补录概述行并入详述行，信息全部保留） |
| v1.5 | 2026-11-23 | 宝塔式重组增量轮（ADR-033，d0-clarification-baota-restructure-2026-11-23.md，Gate 1 用户拍板「Node 项目用 PM2 托管」，D1 BA/AA/FL v1.4 级联）：①FR-08 增补 ⑥随装 PM2 并注册开机自启（尽力而为）/ ⑦Node 就绪度读契约供 app-mgmt；②完备性增量复核通过；③G2 范围与 OUT 不变（PM2 多版本、PM2 集群模式、日志轮转不在本轮）。本行为已于同轮落码，文档在 Gate 2 核对时补登 |
| v1.4 | 2026-11-20 | Python 环境增量轮（app-mgmt 集成联动，d0-clarification-app-mgmt-2026-11-20.md Q2 拍板，D1 BA/AA/FL v1.3 级联）：①G2 IN +1（IN-9 Python 环境供给）/ OUT-12 修订（Python 本体转 IN-9 供给；Python 多版本共存登记 OUT）；②FR-09 Python 环境供给（发行版仓库包无第三方源代配→按候选安装〔apt python3/python3-venv/python3-pip 三包候选·rpm python3〕→python3 --version+venv/pip 能力位探测→服务态 null/入口禁用→无引导→app-mgmt 读契约被消费）；③T1a/第九部分集成 +app-mgmt 环境实况读契约被消费两处；④完备性增量复核通过（G 5/5、T 适用 6/6、N 4/4）；domain-model v1.27（环境条目九值+python/发行版映射 +python，零新对象）；枚举 env_type 扩 python 九值（D1 登记本轮确认，DDL CHECK 迁移归 D3）；能力位扩展字段/候选包名矩阵移交 D3 |
| v1.3 | 2026-11-19 | Node 环境增量轮（db-tools 集成联动，d0-clarification-db-tools-integration-2026-11-19.md Q1 拍板，D1 BA/AA/FL v1.2 级联）：①G1 +v1.3 增量段（NodeSource 三系代配+LTS 轨道钉死+npm 随包 ⚠️A16；运行时型无服务单元 ⚠️A17）+db-tools 分界声明；②G2 IN +1（IN-8 Node 环境供给）/ OUT +2（Python 归未来 / db-tools 工具边界），IN-1/IN-3 八环境与代配清单同步；③FR-08 Node 环境供给（代配→安装 nodejs→node --version 观测→服务态 null/入口禁用→无引导→db-tools 读契约被消费）+FR-01/02/03/06/07 Node 语义同步；④第五部分 +⚠️A16/A17、⚠️A1/A7/A11 八环境与 node 映射同步、R-14 八值校验（订正「六值」滞后）；⑤T2 辨析 +Node 服务态 null（非新状态机，仍 1 个 env_task_status）；⑥T4 八条目/T1a +db-tools 读契约被消费；⑦N1 八条目+Node LTS 未锁定项/N2 +2 Node 异常分支（18 个）/N3 +A16/A17；⑧第九部分集成 +OHS 提供 db-tools 读契约/过程数据八环境/待对齐-5；⑨完备性增量复核通过（G 5/5、T 适用 6/6、N 4/4）+订正第四部分「6 子模块/admin 7 菜单」滞后计数（7 子模块/admin 6 菜单，FL v1.2 同口径）；domain-model v1.24（环境条目八值+node 运行时型/发行版映射 +node，零新对象）；枚举 env_type 扩 node 八值（D1 登记本轮确认，DDL CHECK 迁移归 D3） |
| v1.2 | 2026-11-17 | 安装后配置就绪增量轮（d0-clarification-2026-11-17-bootstrap.md，D0 拍板 Q1~Q4）：①G1 +产品定调「装完即配置就绪」与 DBM_005 实证痛点、引导边界（触发/呈现归 env-mgmt，建账户/注册归 db-mgmt OHS）；②G2 IN +1（IN-7 安装后配置就绪 C-14-04 机制型）/ OUT +2 二期方向登记（PHP 多版本 sury 源 / MySQL 升级 mysql-apt-config，本轮 OUT）+OUT-8 引导例外注；③FR-07 安装后配置就绪（服务就绪→建账户/设密码〔MySQL dougong@localhost ALL WITH GRANT OPTION socket root auth_socket 引导通道 / Redis CONFIG SET+REWRITE / MongoDB localhost exception admin root〕→TCP 验证注册→幂等保守→独立结果维度）+FR-03 衔接/FR-05 引导结果字段；④第五部分 +⚠️A11~A15 + 引导凭据安全/幂等推导规则；⑤T2 辨析 +bootstrap_status 结果维度（非新状态机）；⑥T4 任务详情+引导字段/T1a +db-mgmt OHS 消费；⑦N1 引导全注入化（CI 第 7 起预防）/N2 +5 引导异常分支/N3 引导结果与终态同事务；⑧第九部分集成 +OHS 消费 db-mgmt/过程数据 +引导密码明文 P7 敏感/待对齐-4；⑨完备性增量复核通过（G 5/5、T 适用 6/6、N 4/4）；domain-model v1.22（env_install_task +bootstrap_status/note）；枚举 +bootstrap_status 入池 |
| v1.1 | 2026-11-17 | W1 实机冒烟缺陷修复轮（v0.1.2 用户服务器实测反馈 3 项）：①缺陷 1（enable nginx 报 DBus InvalidArgs）→ ⚠️A8 systemd 单元名规范全名拍板；②缺陷 2（Docker/MySQL/Redis/PHP-FPM 卡片误显「探测不可用」）→ ⚠️A9 三态如实区分（dpkg Status 字段判定 + LC_ALL=C + 包名不在数据库=未装非错误）+ ⚠️A7 映射表多候选包名（docker.io/docker-ce、mysql-server/mysql-community-server 覆盖官方源自装形态）；③需求 3（用户点名缺 MongoDB）→ ⚠️A1 六→七环境目录（env_type +mongodb 三方 S8 同值同步：枚举池/api DDL CHECK/PageSpec/前端）+ ⚠️A10 第三方源代配补真（v1.0 D-06 声明空转，本轮实现：os-release 判定 + apt keyring / dnf·yum repo 文件写入 + env_repo_configured 审计；次序前移——仓库源配置写入先于索引刷新，新写入源须参与本次 update/makecache；MongoDB 8.0 轨道 ⚠️待主会话终确认）；④FR-01~06 同步七环境与三态/多候选口径；N2 异常分支 +2、辨析表 +1（探测不可用两义）；N1 补可注入测试纪律（CI 环境耦合预防第 5 起）。〔记录说明：v1.1 当轮正文已升级而更新记录行一度缺失，事后补录过一行概述（⚠️A8 单元名规范全名 / ⚠️A9 探测三态+多候选+dpkg Status 字段 / ⚠️A10 代配补真〔os-release/apt keyring/yum repo/次序前移〕/ FR-01~06 同步 / MongoDB 8.0 轨道 ⚠️）；v1.6 轮将该补录行与本详述行合并为此一行，两行信息全部保留〕 |
| v1.0 | 2026-11-16 | 初始生成：基于 D0 增量澄清拍板（⚠️A1~A7）与 D1 三文档 v1.0 成文；完备性检查通过（G 5/5、T 适用 6/6、N 4/4）；领域建模落盘 domain-model.md v1.19（支撑域判定 + 1 聚合根 env_install_task〔四态任务状态机落 SQLite〕+ 1 域内对象-实体 环境条目投影〔零台账，包管理器/systemd 实况同 site 投影哲学〕+ 1 值对象 发行版映射〔编译期〕）；枚举 4 项新增定稿入池（env_type/env_task_action/env_task_status/package_manager_family）；D2 落定：任务台账持久化/重启恢复 running→failed/卸载风险提示两层口径（本域实况+静态警示，动态计数 OUT-9）；待对齐 3 项移交 D3/D4 |
