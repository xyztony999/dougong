# Gate 1 报告 — v0.7 迭代（设计→代码门控）：env-mgmt + app-mgmt（设计批 3 后两个模块）

- **日期**：2026-11-30
- **增量**：d0-clarification-v0.7-iteration-2026-11-30.md（C5 环境新版本提示 / C6 应用健康检查 / 环境设置页文档补登 / Q13 环境设置页产品局限 / 用户裁决 1 服务日志可见范围）
- **复核人**：Gate 1 只读子代理（范围：env-mgmt、app-mgmt 各 7 份文档 + 聚合文档对应段 + 分派的 6 项跨模块契约；monitoring / service-mgmt 不在本报告范围）
- **文档基线**：env-mgmt BA v1.6 / AA v1.6 / FL v1.6 / PRD v1.8 / API v1.7 / PageSpec admin v1.7 / readonly v1.7；app-mgmt BA v2.1 / AA v2.2 / FL v2.1 / PRD v1.5 / API v1.6 / PageSpec admin v1.4 / readonly v1.4
- **方法说明**：语义复核以 `git diff HEAD` 的改动段落及其直接依赖为主；未改动章节只在被引用时读。CH/GL 条目按「适用 / 不适用」取舍：MQ、TransactionTemplate、审批流、VARCHAR(32) 主键、标签池、金额/数量字段、MySQL utf8mb4 等演示栈条目不适用 go-vue3，未逐条列；适用的 GL-009/010/011、GL-021/022、CH3-005~015、CH4-043~055 已并入下列 M/G 检查。脚本在 `E:\Temp\dg-v07\gate1\`（ea_mech.py / ea_mech2.py / ea_mech3.py / ea_counts.py，输出在 ea_out\）。

## 1. 机械核验（实跑）

| # | 检查 | 方法 | 结果 |
|---|------|------|------|
| M1 | 版本头 = 更新记录最新一行；「输入 / 唯一数据源」指针 | ea_mech.py | ✅ 14/14 一致、无重复版本行、更新记录日期单调（api-app-mgmt 的 v1.1 行错位在「机械自检记录」表，属 v1.2 前遗留）。❌ 文档头与 1.1 概述处的指针滞后 14 处（api-app-mgmt 正文另有 3 处引 api-env-mgmt v1.4），见 W-01 |
| M2 | 接口表 / 3.3 矩阵 / 5.1 对外服务清单三处端点集合；三段式；方法与权限 | ea_mech.py | ✅ env-mgmt 16 = 16 = 16（5.1 多列一次 install）；app-mgmt 17 = 17 = 17；非三段式 0；接口表权限与矩阵不一致 0；GET/POST = 7/9、5/12。批 3 四模块合计 4 + 8 + 16 + 17 = 45，全部三段式，「45 个」属实 |
| M3 | 枚举：api 引用均在池且逐值一致；新值入池；池无重号 | ea_mech.py | ✅ 池 65 个标识无重复；api-env-mgmt 5 项、api-app-mgmt 4 项逐值一致；app_health_status 已在池（04-business-enum.md L74）。apply.outcome、控件类型、upgradeAvailable 均声明为不入池的编译期取值 |
| M4 | 改动行的占位 / 过时状态词 | ea_mech.py（git diff -U0 取 + 行） | 改动行命中 14 处，其中未闭合 2 处（W-02 b）；另有 3 处未改动行与改动行互相矛盾（W-02 a、c） |
| M5 | 表格列数 / 围栏成对 / CR / 章节编号 | ea_mech.py（python 读 bytes） | ✅ 19 份文档表格列数不齐 0、围栏均成对；章节编号除 api-env-mgmt 缺第 2 章（既有「不适用」）外连续。行尾见 I-03 |
| S7 | admin PageSpec Action ↔ api；readonly 可达 Action = 矩阵 ✓；负空间逐项对应 | ea_mech.py | ✅ env：16 ↔ 16，只读 7 ↔ 7，负空间 9 且 9 个名字均在 readonly 文档出现；app：17 ↔ 17，只读 3 ↔ 3，负空间 14（3 个以「Start/Stop/Restart」缩写书写，逐一对上） |
| S8 | PageSpec 字典 Key 取值 = 枚举池 | ea_mech.py | ✅ env admin 6/6（readonly 引用 admin）；app admin / readonly 各 6/6 |
| 计数 | BA L4 / AA 子模块 / FL 菜单行 / PRD IN·OUT·FR·N2·规则 / api D 与 I 编号 | ea_counts.py | ✅ env：11 / 11 / 10+6 / 13·16·13·35·31 / D-01~26·I-01~12 连续；app：11 / 11 / 11+3 / 12·14·13·18 / D-01~21·I-01~10 连续 |
| 错误码 | 新增码有定义、前缀属本模块、无撞码；跨模块码在提供方有定义 | ea_mech2.py | ✅ ENV_007 / ENV_008 仅 api-env-mgmt 定义（代码 errcode/envmgmt.go 已有）；APP_017 仅 api-app-mgmt 定义（设计态，代码未落）；AUTH_012 / AUTH_008 在 api-account-auth 定义；审计码 app_health_updated、env_config_updated 已在 api-account-auth 释义表登记（L253、L254） |
| 迁移 | 迁移号与 D0 §4 终表一致、不与现有文件撞号 | ea_mech2.py + 对照 018_app_runtime.sql | ✅ 022 仅 api-app-mgmt 声明；migrations 目录现最高 020；021/023/024/025/026 归属与终表一致。022 的 SQL 与 018 先例逐列一致（15 列，sqlite_sequence 两条语句相同） |
| 子模块编码 | 新码在 AA 与 FL 同现且一致；全工作区无跨模块重号 | ea_mech2.py | ✅ S-53-03 / C-14-05 / S-54-02 / S-54-03 / S-61-05 只出现在自身 AA·FL·PRD 与聚合 function-list·INDEX；S-74~S-77 未用，符合 D0 §3 |
| 契约代码块 | 「与另一文档逐字一致」的代码块字节级比对 | ea_mech2.py | 本组 14 份无此类代码块。api-env-mgmt 4.2.1 两张清单表声称「与 envFileDefs / envSettingDefs 同值」，对照 service/envmgmt/config.go L163–L276：文件 8 条、常用项 23 条的 id / 候选路径 / 键 / 类型 / 归属文件全部一致；仅 redis maxmemory 的提示是设计目标改动（现文案「如 256mb，空表示不限制」） |

## 2. G1-01 ~ G1-11 逐项结论

- **G1-01 架构与模块设计一致** ✅：env-mgmt BA 新增 4 个 L4（2.1.1.3 / 2.2.1.5 / 2.3.1.2 / 2.3.1.3）↔ AA S-53-03 / C-14-05 / S-54-02 / S-54-03 ↔ FL 4 个管理员行 + 4 个只读行；app-mgmt BA 2.3.1.5 ↔ AA S-61-05 ↔ FL「健康检查」「健康状态（只读）」。聚合 business-arch.md（L4 7→11、10→11）与 function-list.md（菜单行 10/6、11/3）同值。
- **G1-02 PRD 覆盖** ✅：C5 → prd-env-mgmt FR-10、IN-10、OUT-6（自动升级不做）、⚠️A21；补登 → FR-11~13；Q13 → FR-12 ③⑧⑨、FR-13 ①③⑤、G3 只读角色行、OUT-15、N2 +4；二次确认 → FR-06、FR-11 ⑤。C6 → prd-app-mgmt FR-13、IN-12、OUT-6（处置与告警不做）、⚠️A14、N1-6、N2 13~18。两角色边界与「不做」均有落点。
- **G1-03 API 完整** ✅：新增 / 变更端点的请求字段（必填 / 可选 / 缺省）、响应、错误码、权限、CSRF 均齐全——save-config-file 与 save-settings 响应 `apply{outcome, action, reason, unit}`；profile 的 configFiles[] +sizeBytes / tooLarge；upgrade-check 三态；`POST /app/app/health` 的 url / intervalSeconds / expectedStatus 取值域与 APP_017 data.field；`GET /app/log/tail` 路径订正登记为 interface_changed。变更类型如实（小项见 I-08）。
- **G1-04 交互覆盖页面类型** ✅：env 列表页 + 设置页（四页签 + 头部操作区 + 抽屉）；app 列表 + 运维抽屉（四页签）。readonly 两份均有差异表。
- **G1-05 api 字段 ↔ PageSpec 字段** ✅：HealthView 8 个字段、APP_017 的 data.field、apply 四字段、profile / versions / upgrade-check 的字段名与可空性在 PageSpec 用法一致（小项见 I-06）。
- **G1-06 状态定义完整** ✅：app_health_status 三值各有触发条件（FR-13 ②③、D-19~D-21、N2 13~18，含重定向 3xx、应用未运行、面板刚启动）；apply.outcome 与 upgradeAvailable 的取值及触发条件在 D-24 / D-25 写明；均声明为非生命周期状态、不驱动自动动作。
- **G1-07 枚举统一无冲突** ✅：见 M3。
- **G1-08 路径规范** ✅：33/33 三段式；`/app/app/service/…` 笔误已订正（全文 0 命中）。
- **G1-09 更新记录** ✅：14 份齐备且与版本头一致；升幅与文档自身 6.3 规则的出入见 W-09。
- **G1-10 INDEX** ✅（一处字段名除外）：env-mgmt / app-mgmt 块的终稿版本、L4 与菜单行计数、「待代码阶段落码」状态与文档一致；api 行的 health 字段名与 api 文档不符，见 W-07。
- **G1-11 跨阶段模型一致** ✅：domain-model.md v1.30 的 app 行内嵌健康检查三列 + app_health_status，与 api-app-mgmt 4.1.1、迁移 022 一致；env-mgmt 零新对象、apply 取值不入池，与 api 1.4 一致；PageSpec Action ↔ api 见 S7。

**入口可达性**（D0 §4）：env——「有新版本可升」标记（envList 后异步 envUpgradeCheck）、设置页路由 `/env/:envType`（admin / readonly 第 7 节均登记）、「保存配置」「保存文件」「升级到最新」「切换」、警示条「重启服务」（NPopconfirm → envServiceRestart）/「稍后处理」（仅本地清除）；app——「健康」列、运维抽屉「健康检查」页签（「保存并检查」「关闭健康检查」）。逐条走通触发 → 弹窗 → Action → 端点；确认类按钮均为「只打开弹层」；一次点击最多一个写请求；健康检查页签在抽屉内按应用区分，不涉及同一组件多分栏。

**PageSpec 第 8 节抽查（FX 替代做法）**：FX-001~141 清单全文不可得，改查自查表。抽查行：env admin 第 1/2/3/4/8/11/12/13 行，app admin 第 1/2/11/12/13 行，env readonly 第 1~6 行，app readonly 第 1~3、9 行。声明属实的：S7/S8 计数、CSRF 9 个 POST、只读可进设置页、null 不显示标记、健康检查入口链路与关闭二次确认、站点删除关系 4 场景、17 个 Action 路径三段式。不实的：env 第 11 行「11 条入口」实为 10 行；env 与 app 的脚注「12 项 / 10 项」实为 13 行；app 第 2 行「入池为聚合文档待同步项」已过时（并入 W-02、W-08）。

## 3. 裁决符合性（D0 §1、§3、§4、§8）

| 裁决 | 落点 | 结论 |
|------|------|------|
| §1.3 C5 新版本提示、不自动升级 | BA ⚠️A21；PRD FR-10 / OUT-6；api D-24；PageSpec 4.1.1、4.2.7 | 一致 |
| §1.6 环境设置页文档补登（prd / 功能清单 / api / PageSpec / tasks） | PRD FR-11~13；FL；api v1.6；PageSpec v1.6 | 一致；tasks.md 归 B 阶段（I-10） |
| §8.1 停止 / 重启 / 升级 / 切换版本补二次确认 | PRD FR-06、FR-11 ⑤；BA 2.3.1.1 / 2.2.1.5；FL；PageSpec 4.2.2（登记为补齐） | 一致（见 I-01） |
| §8.1 环境配置维护不另立模块 | AA：S-54-02 / S-54-03、C-14-05 挂既有模块 | 一致 |
| §8.1 新版本检测不自动刷新包索引、缓存 600 秒 | api D-24、UPGRADE_CHECK_CACHE_TTL = 600s、I-11 | 一致；实现细节见 W-04 |
| §3 Q13：重载失败提示 / 多文件回滚 / 只读输入框 / Redis 提示 / 读取上限；历史版本回看不做 | api D-25、D-22、D-26；PRD FR-12 ③⑧⑨、FR-13 ①③⑤、OUT-15；PageSpec 4.2.5 / 4.2.6 / 4.2.9 | 一致 |
| §3 Q9 服务日志可见范围（app-mgmt 侧） | api D-11、1.5、3.3（v1.5）；PRD ⚠️A8、FR-09、第九部分 | 一致 |
| §8.1 健康地址仅限本机、端口不限；健康状态不轮询 | api D-19~D-21；PageSpec 健康列说明 | 一致；PRD 待对齐-8 / -9 未回填关闭（W-03） |
| §4 迁移 022；表重建须带数据测升级 | api 增量 v1.3 E 节（自增序号两条语句 + 三个升级测试）；domain-model 存储映射 | 一致 |
| §4 错误码只在所辖前缀接力；子模块编码既有模块内递增 | APP_017；env 零新增；S-53-03 等 5 个码 | 一致 |
| §4 新增入口逐个核验；确认类按钮不自带执行 | PageSpec 4.2.2、4.3.1 | 一致 |
| §4 面向用户文案用自然语言 | PageSpec 文案约束；抽查新文案 | 一致（小项 I-06） |
| §8.4「待入池」类过时表述统一更新 | app-mgmt 两处未更新 | 缺失（W-02 b） |

与 D0 裁决矛盾：无。

## 4. 跨模块契约核对

| # | 契约 | 本侧（提供方 / 消费方） | 对侧 | 结论 |
|---|------|------|------|------|
| 1 | APP_UNIT_PREFIX = `dougong-app-` 与「应用日志仅管理员」→ service-mgmt 日志屏蔽 | api-app-mgmt 3.4 常量、D-11（v1.5）、1.5、增量 v1.5 A；PRD ⚠️A8 与第九部分；代码 service/appmgmt/dto.go L26 `UnitPrefix = "dougong-app-"` | api-service-mgmt v1.2 D-12、L152 常量、1.5 L56：readonly ∧ 前缀命中 → AUTH_008（data.reason = app_log_admin_only）、先于存在性校验、跟随续取同样受限、同值由跨包测试锁定 | ✅ 逐项一致（判定规则、错误码、次序、锁定方式） |
| 2 | app-mgmt ↔ site-mgmt 建站联动 | api-app-mgmt 1.5、D-12、增量 v1.4；AA v2.2 附录 B；PRD FR-10 与跨模块登记；PageSpec 4.1.1 | api-site-mgmt D-24（标记 `# dougong: site type=…`、`dougong-` 前缀归「旧版建站」）、D-25（SITE_017 文件独占）、D-26（移出管理仅存量导入）、1.5 L77、5.1 L594 `sitesvc.CreateSite` ← S-61-04 | ✅ 一致。对侧现为 v3.1（本侧指针写 v3.0，并入 W-01） |
| 3 | env-mgmt ↔ service-mgmt 服务操作边界 | AA 2.2.2、api 1.5 / D-09：复用 SysdGateway 共享适配层，非模块间调用；D-25 引 service-mgmt D-01 的 90 秒 | api-service-mgmt D-01（Job 完成或 90 秒，超时 SVC_006）；其文档未提及 env-mgmt 共享一事 | ✅ 边界一致（不自带 adapter，无 HTTP / 模块调用）。目标行为的充分性见 W-05 |
| 4 | app-mgmt ↔ env-mgmt 运行环境与就绪度 | api-app-mgmt 1.5、3.2、4.4、5.1：消费 PythonReadiness，不代装环境 | api-env-mgmt 5.1：提供 PythonReadiness 与 NodeReadiness | ⚠️ Python 一致；Node 就绪度对侧已登记、本侧主文未列（W-12） |
| 5 | app-mgmt ↔ docker-mgmt Compose 消费行「v2.0 起已下线」 | AA 2.2.2.4 已标注；api-app-mgmt 1.2「不做」、1.5 / 3.2 / 5.1 无 docker-mgmt 行 | api-docker-mgmt 1.5 无 app-mgmt 行；D-11（v1.1 行）已注明归属标签口径自 v1.2 修订 | ✅ 不再是在用契约。遗留见 W-06 |
| 6 | `/app/app/service/start…` 笔误 | api-app-mgmt 增量 v1.2 A 表已订正为 `/app/service/…`；api / PageSpec / 架构文档 / INDEX 全文 0 命中 | — | ✅ 已处理 |

## 5. 发现清单

**FAIL：无。**

**WARN（12 条）**

- **W-01 过时的版本指针**（14 处）：prd-env-mgmt 输入引 FL v1.5、BA/AA/FL v1.5（现 v1.6）、domain-model v1.27（现 v1.30）；api-env-mgmt 输入引 BA/AA/FL v1.5、domain-model v1.27；PageSpec env admin「确认方式」引 FL v1.5；FL-env 1.1 引 AA v1.5；prd-app-mgmt 输入引 domain-model v1.27、prd-env-mgmt v1.4（现 v1.8）、api-site-mgmt v3.0（现 v3.1）；api-app-mgmt 输入引 domain-model v1.27、api-env-mgmt v1.4（现 v1.7）、api-site-mgmt v3.0（正文 D-08 / 4.4 / 5.1 另有 3 处引 api-env-mgmt v1.4）；FL-app 1.1 引 AA v2.1（现 v2.2）。建议统一改到当前版本。
- **W-02 过时的状态词 / 措辞**：(a) api-app-mgmt 3.2（L117）与 5.1（L414）仍写 site-mgmt 提供方登记为「跨模块待同步项」，与同文 D-12、1.5、增量 v1.4「已登记」矛盾；(b) api-app-mgmt 增量 v1.3 C 节（L595）与 PageSpec admin app 第 8 节第 2 行（L246）仍写 app_health_status「聚合文档待同步」，池内已有（D0 §8.4 要求更新）；(c) api-env-mgmt D-05 理由栏仍写「检测可升级版本并提示二期 OUT」，与 D-24、⚠️A21 矛盾。
- **W-03 PRD 待对齐项未回填关闭**：prd-env-mgmt 待对齐-6（api v1.6 D-24 已关闭）；prd-app-mgmt 待对齐-8、-9（D0 §8.1 已接受「端口不限」「不轮询」）、-10（api 增量 v1.3 E 节已定稿）。建议在第四列写「已裁决 / 已定稿」并指向落点。
- **W-04 rpm 系只读命令可能触发联网刷新**：D-24 写「不刷新索引、不联网」，但列出的 rpm 命令 `dnf|yum check-update`、`dnf|yum list --showduplicates`（D-23）未带 `-C / --cacheonly`（代码 adapter/envpack/versions.go L35 亦无）。dnf 在元数据过期时会自动重新下载，与 ⚠️A21、不变量 I-11 的声明相悖，且首次调用可能长达数十秒。建议在 D-23 / D-24 明确 rpm 系命令一律带 `--cacheonly`，并在 RHEL 实机验证；apt 系 `apt-cache` 不受影响。需主会话裁定。
- **W-05 服务操作的目标行为不够显式，且 app-mgmt 有同一缺陷**：D-25 只对「配置生效」路径写明须检查 JobResult 与超时；`POST /env/service/*` 路径靠 D-09「等待终态语义同 service-mgmt」+ ENV_006 间接推出，设计文档未登记现状缺陷（仅批次报告登记）。代码取证：sysd 网关对 Job 非 done 返回 `JobResult{Succeeded:false}` 且 err 为 nil（adapter/sysd/gateway.go L251；等待超时则返回 ErrJobTimeout 错误），env-mgmt ServiceOp 丢弃 JobResult 只看 err（service/envmgmt/dto.go L183–187），所以 systemd 侧 Job 失败仍回 ok（超时分支已走 ENV_006）；app-mgmt ServiceOp 同样丢弃（service/appmgmt/service.go L596–600，批次报告未列）。建议：api-env-mgmt D-09 与 api-app-mgmt D-10 各补一句「须检查 JobResult：Succeeded=false → ENV_006 / APP_010，data.reason 取 Reason；超时同码；v0.6.x 实况丢弃结果」，代码阶段两处一并修。
- **W-06 api-app-mgmt 4.3 create 详情仍把 container / Compose 分支写成在用的请求分支**（L338，含「经 docker-mgmt Compose 项目创建通道」），与 v1.2 增量「startMode=container → APP_014」及 AA 的下线标注不一致。建议在该段前加「v1.2 起下线，以下为历史记录」。
- **W-07 INDEX app-mgmt api 行字段名不符**：写 `health{status, checkedAt, reason, elapsedMs}`，api-app-mgmt HealthView 为 `detail` / `latencyMs`。建议改为 status / checkedAt / detail / latencyMs。
- **W-08 PageSpec 计数与交叉引用陈旧**：env admin 第 8 节实为 13 行而脚注写「12 项」，第 11 行写「11 条入口」而 4.2.2 实为 10 行，4.2.2 卸载行引「4.2.6」应为 4.2.8，4.2.5 表「文本 / 数字型」行重复（L197–198）；app admin 第 8 节实为 13 行而脚注写「10 项」，4.3 标题「三 Tab」实为四个；app readonly 第 2 节标题「负空间 13」应为 14。
- **W-09 版本号升幅与文档自身 6.3 规则不符**：两份 api 文档 6.3 均规定「接口增删改升 MAJOR」，而 api-env-mgmt v1.5 → v1.6（+6 接口）、api-app-mgmt v1.2 → v1.3（+1 接口）与 v1.5 → v1.6（路径订正）只升了 MINOR；同批 site-mgmt 则升了主版本。INDEX 与各文档交叉引用已钉在现版本号上，建议主会话裁定：接受偏差并在更新记录注明，或代码阶段前统一重编。
- **W-10 rpm 系切换确认不显示新旧关系**：PRD FR-11 ⑤ 与 BA ⚠️A22 要求确认弹层写明目标版本比当前新还是旧；PageSpec 4.2.7 按列表行位置推导，rpm 系（列表不保证有序）与当前版本被置顶补入时不显示。降级对数据库类环境有数据格式风险。建议 api 的 versions[] 按版本比较给出每项相对当前的关系，前端据此出文案。
- **W-11 保存 daemon.json 后自动重启 Docker 守护进程**：D-25 ③「其余有单元且运行中 → RestartUnit」包含 Docker，未开启 live-restore 时会中断全部运行中的容器（v0.6.0 起既有行为，本轮写入设计）。建议让用户知情；可选做法是对 Docker 保存后不自动生效、提示手动重启。
- **W-12 就绪度消费表两侧不全等**：api-env-mgmt 5.1 登记向 app-mgmt 提供 PythonReadiness 与 NodeReadiness；api-app-mgmt 主文 1.5 / 3.2 / 4.4 / 5.1 只列 PythonReadiness，NodeReadiness 只出现在增量 v1.2 B 表，且 env 侧把消费方定义标成「D-16」（该编号实为 PM2 托管）。不影响实现，建议补齐。

**INFO（11 条）**

- **I-01** 主会话任务消息把二次确认写成「停止 / 重启 / 升级到最新为点击直接执行，切换版本二次确认」，这是 v0.6.0 实况；设计目标（PRD FR-06 / FR-11 ⑤、PageSpec 4.2.2、BA、FL、聚合文档、INDEX）是四类操作均须二次确认并登记为代码阶段补齐，与 D0 §8.1 一致，不是矛盾。
- **I-02** 历史行的旧措辞不影响实现：prd-env-mgmt N1 / T5 / FR-01「八环境」（现九环境）；api-env-mgmt NODE_LTS_TRACK 行「多版本切换 OUT」、5.1 的 install 重复两行且消费方仍写「环境管理页」；api-app-mgmt「APP_ 前缀 12 个」「入池 3 项」（现 17 个 / 4 项）。
- **I-03** 行尾：app-mgmt 六份工作区为 CRLF（`git ls-files --eol` 显示 i/lf w/crlf，core.autocrlf = true 的检出态，无混合行尾），readonly PageSpec 与 env-mgmt 七份为 LF；索引内均为 LF。
- **I-04** hasSite 按上游端口推导：存量导入站点被移出管理后显示「仅本机可访问」但 nginx 仍在反代（PageSpec 4.1.1 已登记为既有局限）。
- **I-05** `health.url`（可含查询串）随 app/list 对只读角色下发，api 已声明为有意设计；若担心查询串带令牌，可只对 admin 下发。
- **I-06** 文案小项：PageSpec env 4.2.5 / 4.2.6 的 applied 文案未按 reload / restart 区分，failed 标题对 restart 失败也用「未能重新加载」（4.2.9 已区分）；app 4.3.1 灰字说明用了「探活地址」，与本节「不出现探活」的约束相左；env 4.2.6「filePath」应为 path。
- **I-07** D-26 ⑤ 请求体上限只写「常量 + JSON 开销」未给数值，AUTH_012 field=body 无前端文案映射（正常界面不可达）。
- **I-08** api-app-mgmt 6.1 的 v1.3 行变更类型写「增量」，未按 6.2 词汇（interface_added / field_added / enum_added / table_changed）。
- **I-09** domain-model.md 的指针「升级测试三情形见 api-app-mgmt.md 5.3」，实际内容在增量 v1.3 E 节（5.3 只有指引）。
- **I-10** env-mgmt 的 tasks.md 补登归 B 阶段（批次报告注明）；api-env-mgmt 缺第 2 章为既有「不适用」。
- **I-11** service-mgmt 文档未提及 env-mgmt 共享 SysdGateway（不构成矛盾）；api-app-mgmt 增量 v1.5「C. 跨模块待同步」是长期约定而非未决项，标题可改为「跨模块同步约定」。

## 6. 判定

**WARN**——FAIL 0 / WARN 12 / INFO 11。归属两个模块的需求点均有落点，接口、枚举、错误码、迁移号、子模块编码与六项跨模块契约全部一致，无与 D0 裁决矛盾；需用户知情或择机修的是：rpm 系只读命令缺 `--cacheonly`（W-04）、服务操作结果检查的目标行为与 app-mgmt 同源缺陷（W-05）、保存 Docker 配置自动重启守护进程（W-11）、版本号升幅（W-09）；其余为过时指针、状态词、计数与文档表述。

## 7. 未覆盖与限制

- FX-001~141 全文不可得，以 PageSpec 第 8 节抽查替代（抽查行见第 2 节），未逐条核。
- monitoring、service-mgmt 两模块不在本报告范围；对侧文档只读了相关章节（api-site-mgmt D-24~D-26 / 1.5 / 5.1、api-service-mgmt D-01 / D-12 / 1.5 / 3.4、api-docker-mgmt 相关行）。service-mgmt 文档头引用 api-app-mgmt v1.5（现 v1.6）属对侧指针，未计入 W-01。
- 聚合文档只看了两模块的 diff 段落与 INDEX 两个块；聚合文档其余模块段未看。
- W-04 基于 dnf 的通用行为判断，本机为 Windows，未在 RHEL 实机验证；apt 列表「新 → 旧」的顺序假设同样未实机验证。
- 代码只做了只读取证（sysd 网关、两处 ServiceOp、envmgmt/config.go、envpack/versions.go、迁移 018），未运行编译与测试。
- 按任务书约束未改动任何设计文档、聚合文档、INDEX 与代码；本报告与 `E:\Temp\dg-v07\gate1\` 下的脚本是仅有的写入。
