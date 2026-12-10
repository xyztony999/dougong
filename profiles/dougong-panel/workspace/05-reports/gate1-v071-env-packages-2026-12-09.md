# Gate 1 复核报告 — v0.7.1 增量「环境包管理」（env-mgmt 包与扩展）

| 属性 | 值 |
|------|-----|
| 日期 | 2026-12-09 |
| 复核人 | **主会话**。原计划派 Gate 1 只读子代理，因子代理月度额度用尽（12-17 重置）无法派出——**这是主会话复核，不是独立子代理 Gate**。被复核的 D1~D4 主体由设计子代理产出（中途因同一额度问题中断）；domain-model 第八部分以后的清单行与枚举池由主会话补写。补写者与复核者是同一方，独立性弱于常规 Gate，已按更保守的口径处理：凡涉及已发布行为或安全边界的判断不直接定案，单列为待用户确认项（U-1~U-5）。 |
| 需求输入 | 00-architecture/d0-clarification-v071-env-packages-2026-12-09.md v1.1（Q1~Q9 推荐口径 + Gate 1 订正并入；**首检后经用户裁决升 v1.2，Q1~Q11 已拍板，见 §9**；用户原话「像 php 可以管理插件安装啊，python 的 pip 管理啊，node 的 npm、bun、pnpm 包等好用的管理功能也给加进去啊」） |
| 文档基线 | api-env-mgmt **v1.9**；prd-env-mgmt **v1.9**；BA/AA/FL env-mgmt **v1.7**；PageSpec env-mgmt admin/readonly **v1.8/v1.8**；domain-model **v1.32**；04-business-enum（+package_manager）；api-account-auth **v2.6**（审计动作码字典 173→177）；PageSpec account-auth admin/readonly（指针同步，不升版）；**首检后用户裁决增补并入各文档现有版本（不升版本，更新记录以「用户裁决增补」标注）：D0 v1.2，api-app-mgmt v1.6 / api-db-tools v1.9 跨模块登记两条读契约（见 §9）** |
| 判定 | 首检 **WARN**（FAIL 0 / WARN 13 / 待用户确认 5 组 / INFO 7）→ 终态 **PASS**（2026-12-09 用户经选择题五轮逐项裁决，四项改选已落实为设计增补，见 §9）。13 条 WARN 的订正已全部落盘并经跨文档机械核验；§1~§8 保留首检原貌。 |

## 1. 机械核验

脚本只读，位于会话临时目录（E:\Temp\dg-v071\gate1\：verify_gate1.py / xcheck_gate1.py / counts_gate1.py）；订正脚本 apply_gate1.py / apply_acct.py / apply_evidence.py 每处替换断言命中次数，全部命中才写文件。

| # | 检查 | 方法 | 结果 |
|---|------|------|------|
| M1 | 版本头与更新记录 | 头部解析 + 更新记录最新行对读 | api v1.9 / prd v1.9 / BA·AA·FL v1.7 / PageSpec v1.8·v1.8 / domain-model v1.32 / D0 v1.1 / api-account-auth v2.6 均一致；PageSpec account-auth v1.9·v1.7 为「订正不升版」注记 |
| M2 | env-mgmt 端点集合 | 3.3 矩阵脚本提取（合并行展开） | **22**（GET 10 / POST 12），全部三段式，无四段式路径残留 |
| S7 | Action ↔ 接口 | 集合比对 | admin **22/22 严格相等**；readonly 只读 **10** + 负空间 **12** = 22，两者不相交；只读均为 GET、负空间均为 POST |
| S8 | 字典 Key ↔ 枚举池 | 池行解析（转义竖线） | package_manager 五值 npm/bun/pnpm/pip/distro 与 api 3.4、PageSpec 第 3 节同值；env_task_action / env_task_status 注记承载表扩展 |
| 错误码 | ENV_001~012 | api 3.4 表提取 + errcode 源码对读 | 文档 12 码齐全；代码现有 ENV_001~008，009~012 无撞码 |
| 决策 | D-01~D-30 | 表行编号连续性 | 连续无缺号；本轮新增 D-27~D-30 |
| 网关 | EnvPackGateway v1.9 方法数 | 契约块逐行计数 | **16**（头部原写 +12，已订正 → W-01） |
| SQL / DDL | #1~#18、迁移 027 | 表行提取 + migrations 目录对照 | SQL 18 行齐全；DDL 含 env_package_task；迁移目录至 026（024 留空不复用），**027 空闲** |
| 审计 | 新增四码与字典 | 全仓源码检索 + 字典表逐行计数 | 代码无 env_package_* 重名；api-account-auth 3.4 字典 **177 行、无重复**、四码按字典序落位（登记前为 173 → W-13） |
| 编码 | 子模块 / 口径编号 | AA·BA 标题提取 | AA 子模块 **12**（C-14-06 新增）；BA L4 业务活动 **12**（2.2.1.6 新增）；⚠️A23 在位 |
| 计数 | PRD 与 FL 自述数 | 表行实测 | PRD IN **14** / OUT **23** / N2 **43**（35+8）/ FR **14**；FL 菜单行 admin **11** / readonly **7** |
| 形态 | CR / 换行 / 引号 | 文件类型与 INDEX 自检 | 9 份设计文档 LF 无 CR；INDEX CRLF 保留、引号异常行 0 |
| 引擎 | engine-cli check | 实跑 | **11 pass / 0 warn / 0 fail**（INDEX 登记后复跑） |

跨文档一致性合计 **58 项检查全过**（订正后首轮 6 项未过，逐项确认为核验脚本自身的解析问题——取段下标、合并单元格展开、把 5.1 服务清单混入接口全集——修正脚本后全过；未出现文档侧返工）。

## 2. G1-01~G1-11 逐项结论

| 项 | 结论 | 证据 |
|----|------|------|
| G1-01 | WARN→已订正 | BA/AA/FL v1.7 与 api/prd/PageSpec 主体一致；⚠️A23 ⑧ 与附录A 软警示行按完整包名列依赖清单，随 W-10 改为按去版本段扩展名匹配 |
| G1-02 | PASS | prd v1.9 IN-14 / FR-14 / OUT-16~23 / N2 43 行逐项覆盖 D0 Q1~Q9 的推荐口径；第六部分明示状态机定义仍 1 个、承载台账 2 张 |
| G1-03 | PASS | 六个接口的请求、响应、校验链、错误码、权限、CSRF、幂等齐全（api 4.3.4）；变更类型如实（interface_added×6 / table_added / enum_added / rule_added×4） |
| G1-04 | PASS | 页面类型无新增（环境设置页内扩第五页签）；安装弹窗 / 卸载确认 / 在途横幅形态齐备，确认类按钮不自带执行（PageSpec 4.2.2 入口链路 15 行） |
| G1-05 | PASS | 清单响应字段与 4.2.10 表格逐项对齐；订正后补齐 externallyManaged 与 packages[].warning 两个此前无数据源的呈现依据（W-09 / W-10） |
| G1-06 | PASS | 新派生值有定义：taskScope（在途任务所在台账）、externallyManaged（python3 标准库目录下标记文件存在性）、warning（命中编译期清单） |
| G1-07 | PASS | 零新状态枚举；package_manager 五值入池，与 package_manager_family 平行不合并，理由写明 |
| G1-08 | WARN→已订正 | 包任务台账路径原为四段式，违反模块自身「三段式」约定（W-02） |
| G1-09 | PASS | 各文档更新记录最新行 = 头部版本；订正按「不升版本」惯例并入 v1.9/v1.8/v1.7 行 |
| G1-10 | PASS | INDEX 已登记本轮增量（env-mgmt 四个阶段行 + gate1；panel-core 视觉与字体轮）；engine check 11 pass |
| G1-11 | PASS | domain-model v1.32 聚合根判定 A1~A4 齐全、零关联领域对象成立；PageSpec Action ↔ api 全覆盖（S7 行） |

## 3. 取证：代码实况与实机只读核对

**代码实况**（决定订正口径的几处）：

- `backend/internal/store/envmgmt/task_repo.go:147` 的 FailRunningAll 只终态化 `status='running'`；`backend/internal/service/envmgmt/worker.go:233` 的注释却写「pending 一并终态化」；`backend/internal/store/envmgmt/task_repo_test.go:69` 的测试断言 pending 行不动。三者不一致 → W-11。
- `backend/internal/service/envmgmt/service.go:130` 的 PHP-FPM 随装扩展，apt 系第一项是 `php-mysqli`；`backend/internal/service/envmgmt/worker.go:146` 逐包 best-effort 安装，失败只写 `[warn]` 注记 → U-5。
- `backend/internal/service/dbtools/consts.go:136` 的 phpMyAdmin 必需扩展清单与 `backend/internal/adapter/toolx/gateway.go:392` 的 PhpExtensions，是 D-30 警示清单的事实来源。

**实机只读核对**（一台 Ubuntu 24.04；只执行 dpkg-query / apt-cache policy / apt-get -s 模拟 / sysconfig 等纯读命令，未改动系统；原始输出只留在本机会话临时目录，服务器的具体配置未写入任何文档）：

| 事实 | 对设计的影响 |
|------|-------------|
| `dpkg-query -W 'php-*'` 返回 114 行，其中 98 行状态为 `unknown ok not-installed`、版本为空 | 原设计的 PHP 清单查询不带状态过滤，会把这 98 个没装的包名列成「已装扩展」→ W-07 |
| apt 官方源无 `php-mysqli` 包（候选为 none），MySQL 扩展元包是 `php-mysql`，依赖真实包 `phpX.Y-mysql` | 现有随装清单里的包名是错的（U-5）；原警示清单按 `php-mysqli` 匹配，对真实包不告警（W-10） |
| 元包与真实包并存（如 `php-curl` 与 `php8.3-curl`） | 清单单列两者会让同一扩展出现两行 → apt 系只列带版本段的真实包（W-07） |
| `apt-get -s` 模拟：卸载 `php8.3-curl` 连同元包一并移除；只卸元包则真实包仍在；卸载 `php8.3-common` 连锁移除 15 个包 | 分别是「元包不单列」与「基础包拒绝卸载」（U-3）的依据 |
| python3 自报标准库目录下存在 `EXTERNALLY-MANAGED` | Q2 的 `--break-system-packages` 决策对本机是直接生效的，不是理论情况 |
| `pip list --format=json` 与 `npm ls -g --depth=0 --json` 的输出形状与设计一致；npm 全局清单里含 npm 自身 | 解析假设成立；警示清单补 npm 自身（W-10） |

未实测：bun / pnpm（该机未安装）、RHEL 系全部行为（无可用机器）→ 见 INFO I-2 / I-3。

## 4. D0 Q1~Q9 落点

| Q | 决策点 | 落点 | 结论 |
|---|--------|------|------|
| Q1 | PHP 扩展：发行版 php-* 包通道、清单=已装包查询 + php -m 参考、不做扩展名↔包名映射、pecl 不做 | api D-27①、prd FR-14 ①、PageSpec 4.2.10 | 一致；复核补入 apt 系细则（带状态过滤、只列真实包、基础包拒绝卸载） |
| Q2 | pip：python3 -m pip 系统级、PEP 668 自动 --break-system-packages 并如实警示 | api D-27② / D-29、PageSpec 安装弹窗 | 一致；探测方式由固定路径改为 python3 自报目录（W-08），弹窗提示补数据源（W-09） |
| Q3 | Node：npm/bun/pnpm 检出即管理、全局包、二级页签、不聚合、不代装 | api D-27③、PageSpec manager 二级页签 | 一致 |
| Q4 | 操作集：清单 / 安装 / 升级单包，卸载多选批量逐包串行 | api 4.3.4、prd FR-14 ②③ | 一致 |
| Q5 | 新表 env_package_task（迁移 027）+ 双层互斥、复用 env_task_status 取值域 | api D-28、DDL、I-13/I-14、domain-model v1.32 | 一致；重启恢复口径在文档内自相矛盾（W-11） |
| Q6 | 包名白名单（首字符非 `-`）、只允许系统级 / 全局级、装卸前置已装校验 | api D-29、ENV_012 | 一致；已装判定明确以包数据库为准（W-07） |
| Q7 | 面板依赖包卸载加重警示不硬阻断、无跨模块动态检测 | api D-30、PageSpec 卸载确认、BA/AA 软警示方向 | 一致；清单匹配规则与文案下发方式订正（W-10） |
| Q8 | 版本钉死不做 | prd OUT-18、PageSpec「不提供升级到指定版本」 | 一致 |
| Q9 | Windows 退化如实 | api ENV_009 说明、prd FR-14 ⑥ | 一致 |

## 5. 跨模块契约核对

| 契约 | 侧 | 结果 |
|------|----|------|
| 审计动作码四码 | api-env-mgmt 3.4 权威 ↔ api-account-auth 3.4 字典 ↔ PageSpec account-auth | **登记前字典缺四码**（173）→ W-13：字典 173→177、PageSpec 指针与交接句同步；前端常量 AUDIT_ACTION_TEXT 代码阶段同步 |
| app-mgmt（PM2 就绪度）、db-tools（phpMyAdmin 依赖检测、mongo-express 实况） | env-mgmt 软警示方向 | 零新契约、零跨模块调用；卸载后由各模块既有探测呈现缺位，两侧文档口径一致 |
| service-mgmt | php-fpm 重启入口复用 | 复用既有 `POST /env/service/restart`，不新增接口；包操作不触碰 systemd |
| panel-core | 菜单与配置 | 零新菜单行（承载于环境设置页页签）、零新配置键（npm 镜像沿 tools.npm_registry） |
| npm 全局安装通道 | envpack.NpmInstallGlobal 既有实现 | 复用，仅新增卸载方法；镜像注入口径不变 |

## 6. 发现清单

### FAIL：无

### WARN（订正已全部落盘）

- **W-01** api 头部写「EnvPackGateway 契约 +12 方法」，契约块实数 16、变更记录行也写 16。头部订正为 +16。
- **W-02** 包任务台账路径 `/env/package/task/list|detail` 是四段式，违反本模块 3.1 自己声明的三段式约定，后端现有路由也没有四段式先例。改为 `/env/package-task/list|detail`；api 14 处、admin 与 readonly PageSpec 各 2 处、prd 2 处同步。
- **W-03** api 1.5 脚注仍写「本模块单聚合根（env_install_task）」，与新增聚合根矛盾。改为两聚合根同构、无跨聚合流程。
- **W-04** api 3.2 存储行仍写「env_install_task 单表」。补 env_package_task。
- **W-05** api 3.4 枚举标题写「入池 4 项」，实际 5 项。订正。
- **W-06** ENV_009 把「php CLI 与 php-fpm 皆缺席」归为包管理器不可用，而 D-27① 规定 php CLI 缺席只是不显示参考区。删去该归码，两者统一。
- **W-07** PHP 扩展清单查询不带状态过滤，会把「已知但未装」的包名列成已装（实机 114 行里 98 行是这种），也不区分元包与真实包。订正为：apt 系查询带 `${Status}` 只留已装两态；只列带版本段的真实扩展包、元包不单列；已装判定以包数据库为准；基础包名卸载在服务端拒绝（拒绝本身见 U-3）。
- **W-08** PEP 668 标记探测写死 `/usr/lib/python3.*/`，漏掉 Fedora/RHEL 系的 `/usr/lib64/python3.X/` 布局，python3 不在 /usr 前缀时又会误判。改为取 python3 自报的标准库目录。
- **W-09** PageSpec 安装弹窗的 PEP 668 注记写「服务端 note/响应标记」，但清单响应里没有对应字段，弹窗无从判断。清单响应补 `externallyManaged`（python 条目 true/false，其余 null）。
- **W-10** 面板依赖包清单按完整包名匹配（`php-mysqli` 等）：对带版本段的真实包不告警（实机在装的是 `php8.3-mysql`）、漏 RHEL 系的 `php-pecl-zip`、漏 npm 自身；且要求前端复制一份清单与匹配规则。改为按去版本段后的扩展名匹配、补 npm 自身，警示文案由服务端经 `packages[].warning` 下发。
- **W-11** 重启恢复口径自相矛盾：I-04 / I-15 / D0 写「pending 一并终态化」，SQL #8 / #18 与 D-28 只写 running。代码实况只处理 running，而 worker 重启后不续跑 pending——遗留的 pending 行会让该环境永久停在「任务进行中」，界面无法清除（既有潜在缺陷）。文档两处 SQL 条件明确为 running + 遗留 pending；代码修正与既有测试的改动见 U-4。
- **W-12** InstallOnlyUpgrade 签名缺 timeout 参数，同通道其余方法都有。补齐。
- **W-13** 审计动作码字典未登记本轮四码（api-account-auth 3.4 仍 173 码）。上一轮证书增量在同一位置出过同类问题（当时 W-06）。本轮登记为 v2.6、字典 173→177，PageSpec account-auth 指针与交接句同步。

### 待用户确认（WARN 暂停项）

- **U-1 D0 Q1~Q9 九项推荐口径整体拍板**（见 §4）。最需要明确的是 **Q2**：受发行版保护的系统上，pip 安装/卸载自动附加 `--break-system-packages`。这意味着面板以系统级方式改动发行版管理的 Python 包，可能影响依赖这些包的系统工具；备选口径「拒绝并引导用 venv」会让 Debian 12+ / Ubuntu 24.04+ 上本功能整体不可用。推荐维持自动附加 + 弹窗如实提示 + 审计留痕。
- **U-2 PHP 扩展装卸后不自动重启 php-fpm**：界面提示「如需让扩展生效，请重启 PHP-FPM 服务」并给既有重启入口。备选是装完自动重启，会中断正在运行的站点请求。推荐不自动重启。
- **U-3 基础包卸载在服务端直接拒绝**（W-07 引出的判断）：`phpX.Y-common/cli/fpm` 这类运行时基础包不出现在清单里，直接调接口卸载也拒绝并提示走「环境卸载」。依据是实机模拟——卸载 `php8.3-common` 会连锁移除 15 个包即整个 PHP。这与「面板依赖包不硬阻断」是两回事：那是扩展，这是环境本体。
- **U-4 重启恢复扩大到遗留 pending**（W-11 引出的判断）：会改变 env_install_task 的既有行为（现在遗留 pending 不会被终态化），需要同时改一条既有测试断言。推荐一并修正，否则包任务台账会复制同一个隐患。
- **U-5 订正既有的随装包名**：PHP-FPM 安装/升级时随装的扩展里，apt 系的 `php-mysqli` 在 Ubuntu/Debian 官方源不存在，这一项自 v0.1.15 起一直静默失败（失败只进任务输出的 `[warn]` 注记）。订正为 `php-mysql`，改动一行加一条测试。

### INFO

- **I-01** pip 清单会包含发行版经 apt 安装的 Python 包（pip 元数据同样收录）；在受保护系统上装卸这类包会动到系统组件，提示对它们同样成立。卸载发行版包时 pip 的真实表现归 Linux 冒烟核对。
- **I-02** bun / pnpm 的清单输出格式未实测（核对所用机器未安装），prd 待对齐-9 保留。
- **I-03** RHEL 系的包名（php-mysqlnd / php-pecl-zip）与 dnf 行为未实测，为已知打包惯例，归 Linux 冒烟。
- **I-04** 环境列表的在途标记只跟环境任务、不跟包任务（设计选择：既有查询语义不变）；用户点环境级操作时才得到「该环境已有包操作任务」的提示。可接受，后续可在环境卡加「有包任务进行中」标记。
- **I-05** domain-model 第六部分「审计动作码中文释义字典（48 码…）」是 v1.30 时的快照，未随字典增长维护，非本轮引入。
- **I-06** FL / AA 层未写「元包不单列」「基础包拒绝卸载」等实现细则，层级适当，细则归 api。
- **I-07** 「升级」对已是最新版的包：任务以成功结束，输出为各管理器自己的「已是最新」文案，不另设状态。

## 7. FX 清单替代做法（任务书 §2.7）

FX-001~141 逐条清单仍不随 payload 发布（沿用各 PageSpec 第 9 节注记声明）。替代抽查 admin PageSpec 第 8 节第 1 / 2 / 3 / 5 / 6 / 11 / 14 项与 readonly 第 8 节第 1~7 项——Action 计数、字典 Key、POST 携带 CSRF、错误码文案映射、入口链路 15 行、包页签如实呈现各项到对应节验证属实。其余历史行按「只复核改动部分」原则未重审。

## 8. 未覆盖与限制

- **非独立复核**：由主会话完成（子代理额度用尽）。设计子代理在 domain-model 中途中断，未留下独立的设计阶段自检报告；domain-model v1.32 的业务域清单行、领域对象清单行、集成行、存储映射、更新记录与枚举池 package_manager 行由主会话补写，属「自己写、自己核」。
- **本报告不覆盖控制室主题轮与字体轮**：两轮是实现轮，已在实现过程中逐项验证（前端 1100 用例、端到端 21/21、真实浏览器字体核对），记录见 frontend/tasks.md 的 A-F67~A-F78，不在本 Gate 范围内。
- **实机验证未做**：本轮只做了只读核对与 apt 模拟；真正的安装 / 升级 / 卸载、pip 与 npm 的变更类操作、bun / pnpm、RHEL 系行为，全部归代码阶段之后的 Linux 实机冒烟。
- **Windows 开发机的局限**：本机没有 dpkg / pip（系统级）/ npm 全局目录等真实环境，包管理页签在本机只能验证「如实拒绝」的退化路径，正常路径无法在开发机联调。
- 各文档未改动的历史章节未通读；代码事实以本报告 §3 列出的几处为限，其余沿用设计代理的取证。

## 9. 用户裁决与设计增补（2026-12-09，首检后）

首检按 WARN 策略暂停，待确认项逐项做成选择题呈请用户，共五轮。用户对其中**四项改选**（与首检推荐不同），并对改选引出的两项做法作了确认。设计文档已按裁决增补，增补后重新做了跨文档机械核验。本节是 Gate 1 的终态记录。

### 9.1 裁决记录

| 项 | 首检推荐 | 用户裁决 | 对设计的影响 |
|---|---|---|---|
| Q1 PHP 扩展清单与通道 | apt 系只列已装的真实扩展包；基础包不可经页签卸载 | 采推荐（含订正） | 无 |
| Q2 pip 与发行版保护 | 自动附加 `--break-system-packages` 并如实提示 | 自动附加并提示 | 无 |
| Q3 bun / pnpm 未检出 | 不代装，提示自行安装 | **改选：面板代装** | 页签内新增代装入口；做法见 Q10 |
| Q4 操作集 | 升级单包；批量仅卸载 | 单包装升 + 批量卸载 | 无 |
| Q5 台账与互斥 | 独立任务表 + 双层互斥；重启恢复含遗留等待任务 | 采推荐 | 代码阶段一并修正既有重启恢复及其测试 |
| Q6 包名校验 | 白名单 + 只允许系统级 | 采推荐 | 版本串纳入同一白名单思路 |
| Q7 面板依赖包卸载警示 | 命中编译期清单即加重警示 | **改选：按面板实际使用情况判断** | 新增两条进程内读契约；警示改由服务端按在用情况下发 |
| Q8 指定版本安装 | 本轮不做 | **改选：本轮纳入** | 新增版本列表接口、安装可带版本、台账加目标版本列、新错误码 ENV_013 |
| Q9 非 Linux 表现 | 页签保留，接口如实报错 | **改选：非 Linux 隐藏页签** | 环境概要加 `packageSupported`，前端据此决定是否渲染页签 |
| Q10 代装方式（改选后新增） | — | 用 npm 安装 | 零新接口；pnpm 命令注入运行环境，不执行 `pnpm setup` |
| Q11 指定版本范围（改选后新增） | — | 全部五种通道 | 版本列表查询覆盖五个通道，各取不同来源 |

### 9.2 裁决依据的实测

改选的几项不能凭印象落设计。先在本机 WSL 的隔离目录里（独立 HOME，不碰全局环境）跑了 bun / pnpm，并在用户服务器上只读跑了 pip 的版本查询。下表只记一般性事实，不含任何服务器标识。

| 实测事实 | 环境 | 进了哪条设计 |
|---|---|---|
| pnpm 全局装/卸要求全局 bin 目录在 PATH 里：只设 `PNPM_HOME` 不改 PATH 报 `ERR_PNPM_GLOBAL_BIN_DIR_NOT_IN_PATH`；两者给齐后装、列、卸都正常；`list -g --json` 只需 `PNPM_HOME` | WSL，pnpm 12.14.0 | 面板运行的每条 pnpm 全局命令注入 `PNPM_HOME` 与 PATH |
| `pnpm setup` 要联网下载约 24 MB 的独立可执行包，并会改写当前用户的 shell 配置 | WSL（慢网下数分钟未下完，中止） | 面板不执行它，改以任务注记告知命令目录 |
| bun `add -g` 开箱可用；全局目录 `<HOME>/.bun/install/global`；`pm ls -g` 是纯文本、`--json` 不生效；全局目录为空时退出码 1（报 No package.json was found） | WSL，bun 1.4.3 | bun 不注入；清单按文本解析；空目录按空清单处理 |
| pnpm `list -g --depth=0 --json` 的输出是数组，依赖在首项的 `dependencies` 里 | WSL | 清单解析取数组首项 |
| bun 的 `pm view` / `info` 在没有 package.json 的目录直接报错 | WSL | npm 系三个通道的版本列表改为直查 npm 源的包元数据 |
| pip `index versions` 的输出是「包名 (最新版)」加「Available versions: …」；包不存在与源不可达是同一句 `No matching distribution found` | 服务器只读，pip 24.0 | ENV_013 的失败原因只能如实合写 |

首检 INFO 的 I-02（bun / pnpm 清单格式未实测）至此对当前版本关闭；更早版本的目录约定与报错形态本机测不到，归实机验证（9.5）。

### 9.3 设计增补落点

本轮尚未落码、未提交，所以增补并入各文档的现有版本号，不另升版本；更新记录以「用户裁决增补」标注。

- **D0** → v1.2，状态改为已拍板：IN 加 3 行（可用版本查询 / 代装 / 非 Linux 页签隐藏），OUT 三行改述，新增 Q10、Q11。
- **api-env-mgmt.md v1.9**：接口 22 → **23**（新增 `GET /env/package/versions`）；install 请求加可选 `version`；`env_package_task` 加目标版本列；环境概要加 `packageSupported`；新错误码 ENV_013；D-30 改述，新增 D-31、D-32；网关契约 16 → **23** 个方法；pnpm 运行环境注入；bun 空清单规则与 pnpm 数组格式写入 D-27。
- **prd-env-mgmt.md v1.9**：IN-14 扩写、FR-14 补四项、OUT 三行改述，异常表 43 → **46** 行。
- **PageSpec admin / readonly v1.8**：Action 22 → **23**；安装弹窗加「查看可用版本」与版本下拉；已装包行加「其他版本」；未检出的 bun / pnpm 加「安装」入口；页签显示条件改为 `packageSupported`；入口链路 15 → **17** 行；只读界面登记「接口开放但无界面入口」1 项。
- **BA / AA / FL env-mgmt v1.7、domain-model v1.32、04-business-enum**：口径行同步，菜单行数不变。
- **api-app-mgmt.md v1.6 / api-db-tools.md v1.9**：登记两条读契约的提供方（9.5 I-08）。

### 9.4 增补后的复核

- **机械核验**：脚本 `verify_v12.py`（会话临时目录，只读），**91 项全过**——版本头与更新记录对读；接口全集 23 与 admin Action 23/23 逐项对应；只读 10 + 负空间 12 + 接口开放无入口 1 = 23 且互不相交；错误码 13 码齐全且与代码对读无撞码；决策 D-01~D-32 连续；网关方法数 23；SQL 18 条，DDL 与迁移 027 含目标版本列；PRD 异常表 46 行；入口链路 17 行；13 份文档换行一致；被推翻的口径没有留在现行表述里（16 处命中逐处判定，均为更新记录或已否定表述）。
- **引擎检查**：`engine-cli check` 11 全过（INDEX 登记后复跑）。
- **泄漏扫描**：本轮新增内容 0 命中。
- **仍是主会话自核**（子代理额度未恢复），独立性限制同 §8。

### 9.5 呈请知悉（INFO，不需要决定）

- **I-08 提供方文档没有升版本**：两条读契约登记进 api-app-mgmt.md 与 api-db-tools.md 时沿用了现有版本号。这两份文档的当前版本号被 45 处引用（5 + 40）指着，升号会连带改一片指针；本次只是进程内读契约、没有 HTTP 接口变更，所以按「跨模块登记、不升版本」处理，两份文档的头部与更新记录都有标注。
- **I-09 历史文档里写着服务器主机名**：11 月 17 日提交的 4 份文档（INDEX、prd-env-mgmt 的 v1.1 更新记录、当日两份 Gate 报告）里有用户服务器的主机名，与「服务器信息不进仓库」的约束不符，属本轮之前的遗留。工作区已做正向清除（现在 0 处）；**git 历史里的旧提交仍含该主机名，是否改写历史由用户决定**（改写会变更已推送的提交哈希）。
- **I-10 代码阶段的 Linux 实机验证项**（本机测不到，归实机冒烟）：pnpm 9/10 与 bun 更早版本的全局目录约定、报错形态；代装后在终端里直接用 pnpm / bun 全局命令时的 PATH；pip 卸载发行版经 apt 安装的包的真实表现；RHEL 系的包名。

### 9.6 终态

**PASS**（2026-12-09）。U-1~U-5 全部有了结论，进入代码阶段。子代理额度未恢复，代码阶段同样由主会话串行执行（先后端后前端），完成后做 Gate 2。
