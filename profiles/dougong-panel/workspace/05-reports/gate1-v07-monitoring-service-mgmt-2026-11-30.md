# Gate 1 报告 — v0.7 迭代 · monitoring + service-mgmt（设计批3）

- **日期**：2026-11-30
- **增量**：monitoring——C4 多网卡明细 + Q14 网络合计口径（d0-clarification-v0.7-iteration-2026-11-30.md §1.3 C4、§3 Q14、§8.1）；service-mgmt——C3 服务日志 + Q9 只读可见范围（§1.3 C3、§3 Q9）
- **复核人**：Gate 1 只读子代理。范围：两模块各 7 份文档的改动段落及其直接上下文；聚合 function-list.md / business-arch.md 两模块段、domain-model 与枚举池相关行、INDEX 两模块块；跨模块契约 1~4 的本侧
- **文档基线**：monitoring BA / AA / FL v1.1、PRD v1.2、API v1.2、PageSpec admin / readonly v1.1 / v1.1；service-mgmt BA / AA / FL / PRD / API / PageSpec admin / readonly 全 v1.2。聚合：function-list.md v2.11、business-arch.md v2.10、domain-model.md v1.30、04-business-enum.md（无版本头，65 标识）。git：HEAD 9ce95e3（v0.6.11）+ 工作区未提交改动

## 1. 机械核验（实跑）

脚本 `E:\Temp\dg-v07\gate1\ms_mech.py`、`ms_index_dump.py`；git 仅用 diff / show / ls-tree / grep。

| # | 检查 | 方法 | 结果 |
|---|------|------|------|
| M1 | 版本头 = 更新记录首行；「最后更新」有说明；指针指向对方当前版本 | ms_mech m1 | ✅ 14/14 版本一致、14/14 有说明；聚合 3/3 版本头 = 更新记录最大行。⚠️ 过时指针 7 处（W-02） |
| M2 | 接口表 / 3.3 矩阵 / 5.1 清单端点集合；三段式；方法与权限 | ms_mech m2 | ✅ MON 4/4/4、SVC 8/8/8（合并书写条目展开后）三处一致；12/12 三段式；方法 / 权限 / CSRF 0 不一致 |
| M3 | api 引用枚举在池有定义且逐值一致；池无重号 | ms_mech m3 | ✅ 池 65 行 / 65 标识，重号 0、同标识异值 0；MON 4 个、SVC 4 个逐值一致（audit_action / audit_result 合并行人工核）；两模块本迭代枚举零新增 |
| M4 | 改动行无未闭合占位 / 过时状态词 | ms_mech m4（git diff -U0 取改动行） | ✅ 命中 13 处全部是「待裁决 → 已裁决 / 已关闭」的闭合表述，未闭合 0。待对齐-6 的状态词另记 W-03 |
| M5 | 表格列数、代码围栏、CR、章节编号 | ms_mech m5 / bytes | ✅ 14 份列数不齐 0（聚合 3 份亦 0）；围栏 14/14 成对；CR 0；INDEX CRLF 193/193。章节编号仅两份 api 跳过第 2 章（文档已声明不适用） |
| S7 | admin Action ↔ 接口；readonly 可达 = 矩阵 ✓、负空间 = 矩阵 ✗ | ms_mech s7 | ✅ MON admin 4 = API 4，readonly 4 = ✓ 4、负空间 0；SVC admin 8 = API 8，readonly 3 = ✓ 3，负空间 5 = ✗ 5 |
| S8 | PageSpec 字典取值 = 枚举池 | ms_mech s8 | ✅ MON 4 键、SVC 4 键逐值一致 |
| 错误码 | 新增码有定义、号段归属、撞码、跨模块码在提供方有定义 | ms_mech err | ✅ SVC_009 行 4 列齐全（码 / 标识 / HTTP 语义 / 说明 + data.reason）；HEAD errcode 现有 SVC_001~008，009 为接力；SVC_009 仅见于本模块文档；AUTH_008 / AUTH_012 在 api-account-auth.md L173 / L177 有定义 |
| 迁移 | 与 D0 §4 终表一致、不撞号 | ms_mech mig | ✅ 14 份文档迁移号引用 0（两模块零迁移）；HEAD migrations 20 个、最高 020、工作区无新增 |
| 子模块编码 | AA 与 FL 同现且一致；全工作区无重号 | ms_mech pat | ✅ S-14-03（AA 6 / FL 7）、S-18-04（AA 9 / FL 7）名称一致；仅见于本模块文档与聚合文档；function-list.md 两章（L145 / L167 / L704 / L726，带编码）与两树（L978 / L989 / L1253 / L1264，按名称）均收录 |
| 契约代码块 | 「逐字一致」声明做字节比对 | ms_mech code | ✅ unitNamePattern（api-service-mgmt.md L147，表格转义还原后）与 HEAD consts.go 常量逐字节一致。JournalGateway 为消费方自持契约，无对侧代码块 |
| INDEX | 版本 / 状态与文档一致；可解析 | ms_index_dump + PyYAML | ✅ YAML 可解析；两模块块版本与文档头一致；backend / frontend 为 partial「待代码阶段落码」。INFO：L75 指针 I-08 |
| E1 | 入口可达性（触发 → 弹窗 → Action → 端点） | 人工走查 | ✅ 见 §2 G1-04。无确认类按钮自带执行，无一次点击两个请求 |
| X1 | FX-001~141 替代抽查（第 8 节自查表） | 逐行回查 | ✅ 抽查 SVC admin 第 1 / 2 / 4 / 6 / 7 / 9 / 13 / 14 项、SVC readonly 第 1 / 2 / 7 / 8 项、MON admin 第 13 项、MON readonly 第 7 项，声明均属实。脚注「12 项」计数过时（W-03） |

CH 条目取舍：引擎 CH-4xx / 5xx 的表结构、审计字段、乐观锁、软删除、DDL、SQL、MQ、TransactionTemplate、VARCHAR(32) 主键等为演示栈条目，go-vue3 且两模块零持久化（无聚合根、无表），按「不适用」处理；适用的 CH3-001~007 / 011 / 013~016、GL-009~012 / 021~022、CT-001~004 已由 M2 / M3 / S7 / S8 覆盖。

## 2. 设计一致性（G1-01 ~ G1-11）

- **G1-01 架构 ↔ 模块设计** ✅：monitoring BA L4 2.2.1.3（L103）↔ AA S-14-03（L143-153）↔ FL「网卡明细」行（L72-79 / L148-155，admin 7 / readonly 7）↔ PRD FR-10 / IN-5 ↔ API D-09；service-mgmt BA L4 2.2.1.4（L104）↔ AA S-18-04（L203-215）↔ FL「服务日志」行（admin 8 / readonly 4 = 12）↔ PRD FR-10 / IN-9。⚠️ PRD L58「FL 11 个菜单行」、AA L13 指针过时（W-02 / W-03）。聚合同步一致：business-arch.md L538-539、domain-model.md L252-253 / L284 / L339-340 / L423-424 / L486。
- **G1-02 PRD 覆盖** ✅：monitoring——IN-5、FR-10 ①~⑩、FR-01 / FR-04 同步、OUT-8 / OUT-9（不做：分网卡历史趋势、网卡管理动作）、G3 两角色同等、N2 +2、⚠️A13 与 FR-07 的口径裁决；service-mgmt——IN-9、FR-10 ①~⑩、OUT-2（不做：清理 / 导出 / 检索）、G3 两角色 + 应用单元例外、N2 +6、规则 +4、第七部分查询形态、过程数据 P4。PRD 完备性自报 monitoring G 5/5、T 3/3、N 4/4，service-mgmt G 5/5、T 4/4、N 4/4；本次复核 N2 行数 11 / 17、规则条数 12 / 18 与自报一致。
- **G1-03 API 完整** ✅：`GET /services/unit/logs`（api-service-mgmt.md L230）请求 name 必填、lines 可选缺省 200、afterCursor 可选；响应 `{name, lines, entries[{ts, message, cursor}], nextCursor, truncated, generatedAt}`；错误码 SVC_001 / 003 / 009、AUTH_008 / 012；权限 admin+readonly；CSRF「—（GET）」；校验顺序明确。list / detail +`canViewLogs`（L228-229）、snapshot +`net.interfaces[]`（api-monitoring.md L189，null 与 [] 语义分明）齐全；变更类型如实（interface_added / field_added / rule_changed）。实现层细节提示见 I-01、I-05。
- **G1-04 交互覆盖** ✅：service-mgmt 详情型 Drawer 两页签（PS admin 6.0 ~ 6.2）、控件条、跟随纪律、错误分流、条件负空间（readonly 第 2 / 4 / 6 节）；monitoring Card B-1 明细表（PS admin L106-117，readonly 第 6 节逐字一致声明）。入口走查：名称列 link / 「属性」按钮 → Drawer → 「日志」页签（首次进入才请求）→ unitLogs → `GET /services/unit/logs`（首次 lines=200 不带 afterCursor，跟随带 nextCursor）；行数档位、实时跟随开关、「重新加载」、「回到底部」均为查看类，各自至多 1 个 GET；只读角色 + canViewLogs=false：名称列 link → Drawer（仅属性）→ unitDetail → 不发起 unitLogs。
- **G1-05 api ↔ PageSpec 字段** ✅：logs 请求 / 响应字段、list items 与 detail 的 `canViewLogs`（PS admin L90 / L196-212、PS-R L46-49）、snapshot `net.interfaces[{name, upBps, downBps}]`（可空 →「—」；[] → 不渲染明细表；null → 合计「—」）逐字对齐。
- **G1-06 状态定义** ✅ / 不适用：两模块本轮无新状态机（api-service-mgmt.md L198-207、api-monitoring.md L171-173 均无变化）；`canViewLogs` 为按会话角色派生的布尔（L180），跟随为 UI 态；新旧口径刻意不建模（D-09 ⑤「不加口径字段」）。
- **G1-07 枚举** ✅：见 M3。
- **G1-08 路径规范** ✅：见 M2。
- **G1-09 changelog** ✅：14/14 有本轮更新行；过时指针见 W-02。
- **G1-10 INDEX** ✅：L71-82（monitoring）与 L83-94（service-mgmt）版本、状态与文档头一致；本轮 Gate 1 结果待主会话写回。
- **G1-11 跨阶段一致** ✅：api 领域对象 ↔ domain-model（metric 实时层 +interfaces[]、服务日志为 P4 过程数据、第六部分约定同步与共享配置键两行）；PageSpec Action ↔ api（S7）。

## 3. 裁决符合性（D0 §3 / §4 / §8）

| 裁决 | 落点 | 结论 |
|------|------|------|
| §1.3 C3 服务日志：最近 N 行 + 实时跟随，两角色可看 | prd-service-mgmt FR-10 / IN-9；api D-10 / D-11、L219 / L230；BA 2.2.1.4；AA S-18-04；FL 两章；PS admin 6.1、readonly 第 6 节 | 一致 |
| §3 Q9 只读请求 `dougong-app-*` 被拒，不绕过「应用日志 admin 专属」 | api D-12 / I-09 / 3.3 / 3.4（AUTH_008、APP_UNIT_PREFIX、canViewLogs）；prd FR-10 ⑥ / G3 / 规则 / N2 / 待对齐-5 关闭；BA / AA / FL；PS admin 6.2 + readonly 条件负空间；api-app-mgmt.md D-11 / L67 / 增量 v1.5 同步 | 一致 |
| §3 Q14 前半：合计 = 所列物理网卡之和 | api-monitoring D-09 ②③ / I-09 / 常量 L125；prd IN-5 / FR-10 / ⚠️A13；BA ⚠️A13 v1.1；AA / FL；PS Card B / B-1 | 一致 |
| §3 Q14 后半：升级后 24 小时趋势台阶须写进更新说明 | api-monitoring D-09 ⑤（L37）、history network（L194）、6.1 v1.2（L283）；prd FR-07（L77）/ ⚠️A13（L92）/ 规则（L93）/ N2（L148）/ 更新记录；business-arch.md L538；INDEX L74-76；domain-model L339 | 落点齐全、与裁决一致；但台阶前提与 ADR-014 / I-04 矛盾（W-01，需主会话裁定） |
| §8.1 物理网卡按系统设备信息判定，无物理网卡时回退名称规则 | api-monitoring D-09 ② / L125 | 一致 |
| §3 主会话裁定：批3 在既有模块内递增编码 | S-14-03、S-18-04；S-74~S-77 未用 | 一致 |
| §4 迁移号终表 | 两模块零迁移（文档 0 引用；HEAD 最高 020） | 一致 |
| §4 错误码只在所辖号段接力，跨模块公共码由提供方定义 | SVC_009（SVC_ 段）；复用 AUTH_008 / 012 不新增 | 一致 |
| §4 新增入口逐个核验，确认类按钮不得自带执行 | PS admin 6.1 / 6.2、readonly 第 2 / 6 节入口链路；新增控件均为查看类 | 一致 |
| §4 用户文案用自然语言 | 新增文案无内部术语；PS admin 6.1 / 6.2 有文案约束 | 一致（I-06 措辞小建议） |
| §4 改动同步版本头与更新记录，INDEX 脚本写回 | 14/14；INDEX CRLF、YAML 可解析 | 一致 |
| §8.4「需入池 / 待入池」统一为已入池 | 14 份改动行命中 0 | 一致 |
| §2 明确不做：监控告警、进程操作 | prd-monitoring OUT-2 / OUT-3 | 一致 |
| §4 设计执行记录：监控首轮写入 5 份 | monitoring BA / AA / FL / PageSpec×2 + 第四轮 PRD / API = 7 | 一致 |

设计批3 报告遗留项核对：待裁决 1 / 2 / 3 均已闭合（裁决 1 → Q9；2 → Q14；3 → D-09 ②）；「跨模块待同步 2」（api-cron-backup.md 登记共用键）已在 v2.1 L134 / L191 落地；「跨模块待同步 4」（仪表盘纯增量）已在 api-panel-core.md L446 登记；范围外发现 3（readonly monitoring PageSpec 第 4 / 5 节合并标题）按声明未动。

## 4. 跨模块契约（本侧）

| 契约 | 对侧（提供方） | 本侧 | 结论 |
|------|------|------|------|
| 1 `cron.journalctl_bin` 键名 / 默认值 | api-cron-backup.md v2.1 L134、L186-191：`cron.journalctl_bin`，默认 "journalctl"，配置文件载体、重启生效，环境变量 DOUGONG_JOURNALCTL_BIN，空值启动校验失败 | api-service-mgmt D-10（L38）、3.2（L85）、常量（L153）、配置项（L155）、L271：同一键名、默认 journalctl、main 装配注入、无新增键 | ✅ 一致（装配期注入即重启生效）。代码佐证 HEAD config.go:81-82 / 112 / 187-188 / 257、main.go:436 |
| 2 应用单元前缀来源 | api-app-mgmt.md v1.6 D-06（L34）、常量 APP_UNIT_PREFIX（L193）、I-01（L237）；代码 appmgmt.UnitPrefix（dto.go:26） | D-12：单元全名以 APP_UNIT_PREFIX=`dougong-app-` 开头；常量 L152（代码常量 AppUnitPrefix，待落码） | ✅ 一致 |
| 2 匹配规则 | 提供：unit_name 恒等于前缀 + name + .service | 消费：按单元全名做区分大小写的前缀匹配、不限类型后缀 | ✅ 一致 |
| 2 拒绝码与 data | D-11（L39）、L67、增量 v1.5（L699-702）：复用 AUTH_008、不新增码、先于存在性校验、同值由跨包测试锁定 | D-12 ③④：AUTH_008、message「权限不足」、`data={reason:"app_log_admin_only"}`、先于存在性校验 | ✅ 一致（data.reason 值由消费方自持，提供方未写，无冲突） |
| 2 Node / PM2 | D-16、L701：Node 经 PM2，日志走 PM2 日志文件 | D-12 末句：Node 应用日志不经本接口可读 | ✅ 一致（HEAD node.go:340 Tail 日志文件） |
| 2 版本指针 | 提供方引用 api-service-mgmt.md v1.2（当前） | 消费方 L8 引用 api-app-mgmt.md v1.5（当前 v1.6） | ⚠️ W-02 |
| 3 WebSocket 跟随通道 | api-docker-mgmt.md D-03 / L295：WS logs-follow，握手 Cookie 鉴权 + Origin 同源，admin+readonly | **不涉及**：service-mgmt D-11 明确不建 WS / 长连接，跟随为 2 秒轮询，3.3 矩阵 / 5.1 / 两份 PageSpec 均为 GET 且 CSRF「—」 | ✅ 无新增 WS，口径不适用 |
| 4 可信代理 D-P25 | api-panel-core.md L108 | **不涉及**：14 份文档无取访客地址的接口，grep「D-P25 / 访客地址 / X-Forwarded / 来源地址」0 命中 | ✅ 不涉及 |

## 5. 发现清单

**FAIL：0**

**WARN：4**

- **W-01（需主会话裁定）「升级后 24 小时趋势台阶」的前提不成立** — api-monitoring.md D-09 ⑤（L37）、L194、L283；prd-monitoring.md L77 / L92 / L93 / L148 / L224；business-arch.md L538；INDEX L74-76；domain-model L339。证据：分钟缓冲是进程内环形缓冲、不落盘，同文档 4.1.1（L137「面板重启即清空」）与 I-04 均如此声明；升级必然重启面板进程，升级后不存在旧口径分钟点，台阶不会出现。代码侧：HEAD sampler.go:157-171 为旧口径（全接口合计），buffer / collector / aggregator / sampler 无任何落盘代码。影响：不涉及实现（无补正、无字段），但更新说明会描述一个不会发生的现象，且 D0 Q14 后半是在该前提下请用户裁决的。两种判法：读作「同一文档内 D-09 ⑤ 与 I-04 互相矛盾」可判 FAIL；读作「与裁决一致、不影响实现、应让用户知情」判 WARN——本报告取 WARN。建议：主会话向用户说明后改写为「趋势缓冲随面板重启清零，升级后不出现新旧口径混合；更新说明只写口径变更本身（现象 = 升级后网络速率合计通常低于旧版；原因 = 只统计物理网卡，不再计入回环与虚拟接口；无持续时间）」，并同步上述七处措辞。
- **W-02 过时指针 7 处（M1）** — monitoring：PageSpec admin L9 与 readonly L9「api-monitoring.md v1.1」应为 v1.2；PageSpec admin L11「FL v1.0」应为 v1.1；api L8「domain-model.md v1.2」现为 v1.30。service-mgmt：AA L13「business-arch-service-mgmt.md v1.1」应为 v1.2；api L8「api-app-mgmt.md v1.5」现为 v1.6、「domain-model.md v1.3」现为 v1.30。前五处为第四轮升版后未回写；两处 domain-model 指针是全工作区同惯例（各 api 文档都写自身 D2 当时的版本），影响最低。建议逐一改数，domain-model 指针由主会话统一约定。
- **W-03 过时计数 / 状态词 6 处** — api-service-mgmt.md §3.1 L69「动作段含 2 查询 + 5 动作」应为 3 查询、L70「读=GET（list/detail）」应为 list / detail / logs；prd-service-mgmt.md L58「FL 11 个菜单行」应为 12（admin 8 + readonly 4）；prd-service-mgmt.md L226 待对齐-6 状态仍为「D3 定稿」，api v1.1 已声明关闭（2 秒 / 4096 / 游标正则 / 配置键）；PageSpec admin service-mgmt L132「unit 属性共 9 字段」应为 10（+canViewLogs）；PageSpec admin monitoring L191 与 service-mgmt L255 脚注「第 8 节 12 项」实为 13 与 14。
- **W-04（需主会话裁定）只读角色「操作列」口径自相矛盾** — service-mgmt PageSpec admin 6.1 L154「操作列「属性」按钮（两角色均有）」、6.2 L209 与 readonly L89 的入口链路都把「操作列「属性」按钮」列为只读角色的触发点；但 admin 第 4 节 L73 与 readonly 第 2 节 L36、第 4 节 L63 写明 readonly「操作列整列不渲染」（现行实现与 INDEX L90 亦如此）。影响：只读侧文档明确且有安全缺省，但按 admin 6.1 字面实现会给只读角色多出一个行内入口。两种判法：按「D0 未裁决而两份文档互相矛盾」可判 FAIL；按「不影响实现的文档间不一致」判 WARN——本报告取 WARN。建议：L154 改为「② 操作列「属性」按钮（仅 admin；readonly 无操作列，经名称列 link 进入）」，L209 与 readonly L89 删去「操作列「属性」按钮」。

**INFO：12**

- **I-01** 日志跟随为 2 秒轮询（单页签 30 次 / 分），请求计入全局访问频次（D-P24，默认 600 次 / 分），api-service-mgmt.md 与 PageSpec 均未登记；余量充足，建议 §3.1 补一句。
- **I-02** 只读角色经本接口可读全部非 `dougong-app-*` 单元的 journal，含面板自身单元与数据库、SSH 等系统服务；属 Q9「两角色可看」的范围，提请用户知情。
- **I-03** PS admin 6.1「续取被拒」路径在现行产品不可达（角色无界面变更入口，CLI 改名会级联吊销会话，HEAD cli.go:130-134）；「逐请求读取当前角色」属实（session.go:34-49）。全局拦截器文案实为「权限不足：只读角色禁止变更操作」（types/auth.ts:36），与 PS admin L22 的转述不同；防御性处理保留无害。
- **I-04** AUTH_008 提供方只写「附边界原因」而无字段定义；全局中间件路径不带 data（role.go:24），`data.reason` 仅出现在服务层守卫路径；前端不消费，无影响。
- **I-05** 服务日志实现细节建议在代码阶段定稿：SVC_009 的 data.reason 五类原因只定稿「日志读取位置已失效，请重新加载」，其余四类无固定文案；journalctl `-o json` 对非 UTF-8 消息输出数字数组，降级规则未写；nextCursor 为 null 时续取应省略 afterCursor（API 已定义，PageSpec 6.1 未明写）；1000 行档位跟随单次响应上限约 4 MiB；日志行渲染 key 建议用 cursor。
- **I-06** monitoring PageSpec admin L114 tooltip「只列物理网卡」在回退环境（WSL / LXC 名称规则）下不准确，建议「默认只列物理网卡」。
- **I-07** 概览句漏同步：function-list-monitoring.md L54 / L130（S-14 功能说明未列网卡明细）、function-list-service-mgmt.md L85（2.1.2 概述未列服务日志）、application-arch-service-mgmt.md L39 / L131。菜单行与子模块正文已同步，无影响。
- **I-08** INDEX L75「合计口径…（D-09 ⑤）」应为 ③。
- **I-09** 时序观察：工作区另有未提交的代码改动（两模块 8 文件 11 行，均为文案替换：SVC_006 / SVC_008 / MON_003 等；同批还有 app-mgmt 2 文件），不含 v0.7 功能代码（HEAD 与工作区均无 SVC_009、AppUnitPrefix、logs 路由、逐网卡采样）；文档中对应历史文案滞后，建议代码阶段回写。无功能代码先于 Gate 1。
- **I-10** PageSpec「不实现 dict/batch、字典用前端 TS 常量」的偏差声明（monitoring L53、service-mgmt L58）沿既有已接受先例，复核维持。
- **I-11** api 文档跳过第 2 章为模板裁剪（已声明不适用）；BA 以 L4 编号承载、不使用 S-xx-yy 为既有文体。
- **I-12** monitoring 模块 BA 未提「台阶 / 更新说明」（聚合同步只到 business-arch.md L538）；随 W-01 改写时一并处理。

## 6. 判定

**WARN**（FAIL 0 / WARN 4 / INFO 12）——契约、接口、字段、枚举、错误码、迁移、编码、裁决落点全部对得上，无阻断项；4 条 WARN 中 2 条需主会话裁定（W-01 台阶前提、W-04 只读操作列口径），2 条为过时指针与计数。

## 7. 未覆盖与限制

- FX-001~141 全文不可用，以第 8 节自查表抽查替代（抽查行见 X1），未逐条核 141 项。
- 14 份文档均通读全文，但语义结论只针对改动段落及其直接引用；历史章节（如 prd 待对齐-1~-4 仍标「D3 拍板」、SVC_006 等旧文案）未重审。
- 对侧文档只读了相关章节：api-cron-backup.md 3.2 / 3.4、api-app-mgmt.md 头部 / D-06 / D-11 / 1.5 / 常量 / 增量 v1.2 / v1.5 / 更新记录、prd-app-mgmt.md 更新记录与增量 v1.2、api-docker-mgmt.md D-03 与日志接口、api-panel-core.md 3.1 与更新记录 v3.1、api-account-auth.md 3.3 / 3.4。app-mgmt、env-mgmt、cron-backup 的整体复核归其他复核者。
- 代码侧仅做只读取证（git show / grep），未编译、未跑测试；设计是否符合实际运行环境（journalctl 权限、物理网卡判定在各发行版的表现）留待代码阶段实测。
- INDEX 本轮 Gate 1 结果尚未写回（模块级 gate1 行仍是 2026-11-12 的 PASS），由主会话汇总后处理。
