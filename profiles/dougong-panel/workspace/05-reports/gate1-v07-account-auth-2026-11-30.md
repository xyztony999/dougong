# Gate 1 报告 — account-auth v0.7 增量（B5 账户页小修 / E1 访问频次认证侧）

- **日期**：2026-11-30
- **增量**：v0.7 迭代（d0-clarification-v0.7-iteration-2026-11-30.md）归属 account-auth 的需求点：B5①用户名失焦查重 ②会话来源 UA 悬浮 ③TOTP 绑定时间；E1 认证侧访问频次；恢复码计数路径订正为 `GET /auth/recovery-codes/count`；审计动作码中文释义字典；3.3 矩阵与 4.x 清单补列 §4.6 的 10 个接口；FL 只读章补「用户管理（只读）」。分派的跨模块项：RATE_LIMITED 消费侧、审计字典覆盖面（全模块专项）、B6 会话时长口径
- **复核人**：Gate 1 只读子代理（范围 = account-auth 一个模块 + 上述跨模块项；全程只读，未改任何文档与代码；脚本在 `E:\Temp\dg-v07\gate1\`）
- **文档基线**：BA v1.2 / AA v1.2 / FL v1.3 / prd v1.3 / api v2.2 / PageSpec admin v1.9 / readonly v1.7。参照：api-panel-core v3.2、prd-panel-core v1.10、domain-model v1.30、function-list v2.11、business-arch v2.10、枚举池（65 个标识）、INDEX（CRLF）
- **代码参照**：git HEAD 9ce95e3（只读取证三项：审计动作码常量、§4.6 登记的调用点行号、会话清单 DTO 字段名）。工作区另有大量未提交代码改动（其他模块），不在本 Gate 评估范围；account-auth 代码路径下无内容性改动

## 1. 机械核验（脚本 `aa_checks.py`，实跑）

| # | 检查 | 方法 | 结果 |
|---|------|------|------|
| M1 | 版本头 = 更新记录末行；「最后更新」非空；输入指针 = 对方当前版本 | 解析首表与更新记录表，按文件名回查当前版本 | 7/7 一致、7/7 非空。头部指针 3 处与当前版本不符（PRD→FL v1.2、API→domain-model v1.0、admin「确认方式」→FL v1.0 属历史描述），正文另有 9 处 → W-04 |
| M2 | 接口表 / 3.3 矩阵 / 5.1 三处端点集合；三段式；方法与权限 | 4.1.4/4.2.4/4.3.4/4.4.4 + §4.6 表去重 29 = 矩阵展开 29 = 详情条目 19（子集）；5.1 为进程内 OHS 清单、无 HTTP 端点（N/A）；三段式 29/29；接口表权限与矩阵 39 行一致 | 通过 |
| M3 | api 3.4 枚举 ↔ 枚举池；池无重复标识 / 同标识异值 | 8 个枚举逐值一致；池 65 个标识，重复 0、分歧 0；本轮零新增零扩值 | 通过 |
| M4 | 本轮新增行里的占位 / 过时状态词 | `git diff HEAD -U0` 取新增行 339 行（20/25/54/41/142/44/13），排除更新记录行 | 命中 1 处：api L201「其他模块存量码由所属批次续登」→ W-01 |
| M5 | 表格列数、围栏成对、CR、标题编号 | 8 份文件列数不一致 0 行；围栏 22 行成对；7 份模块文档 CR 0；INDEX CRLF 193 / 裸 LF 0；api 的 §4.6 位于 §5.3 之后（v1.3 起既有结构） | 通过（既有结构见 I-02） |
| S7 | admin Action ↔ api；CSRF、权限；readonly 负空间 | admin 29↔29 双向零差；CSRF/权限不一致 0；readonly 负空间声明 6 = 列出 6 = 矩阵 readonly✗ 6；会话面可达 15/15；公开端点列出 6/8（initCheck/initWizard 由公共页引用覆盖） | 通过 |
| S8 | PageSpec 第 3 节字典取值 = 枚举池 | admin 8/8、readonly 8/8 同值；auditActionLabel 为声明的非枚举映射行 | 通过 |
| ERR | 错误码定义 / 引用 / 跨模块撞码 | AUTH_001~018 连续；7 份文档引用 18 个，未定义 0；14 份 api 文档「定义行」两模块撞码 0（引用行已排除）；RATE_LIMITED 仅 panel-core 定义（api-panel-core L175，含 HTTP 429 + Retry-After + data 结构） | 通过 |
| MIG | 迁移号 ↔ D0 §4 终表 ↔ 现有文件 | account-auth 正文只提 019/020（历史）；现有迁移 20 个、最高 020；本轮无迁移 | 通过 |
| SUB | 本轮新增 S-/C- 编码在 AA 与 FL 同现且全工作区唯一 | 改动行出现 12 个编码均为既有，本轮新增 0（AA：「模块编码 C-01~C-03、S-01~S-05 不变」） | 通过 |
| CB | 「与另一文档逐字一致」的代码块字节级比对 | account-auth 7 份文档无此类声明 | N/A |
| IDX | INDEX account-auth 块 ↔ 文档实际 | requirement/api/interaction 行版本全部一致（BA/AA v1.2、FL v1.3、prd v1.3、api v2.2、PageSpec v1.9/v1.7）；backend/frontend 为 partial +「待代码阶段落码」；表述 2 处不符 → W-02、W-03 | WARN |

CH 条目取舍：验证技能的 CH 清单为引擎演示栈所写（MQ / TransactionTemplate / VARCHAR(32) 主键 / manage_mode / 审批驳回等），对 go-vue3 与本模块（SQLite INTEGER 主键、无 MQ、无审批）不适用；其适用项（三级路径、写接口权限、枚举入池、错误码表、更新记录）已由上表 M2 / M3 / ERR / G1-09 覆盖。

## 2. G1-01 ~ G1-11

- **G1-01 PASS**：BA v1.2 / AA v1.2 / FL v1.3 与 api、PRD、PageSpec 口径一致——查重 admin 专属且不落审计（BA 2.2.1.1、AA 2.2.1.1 及调用关系表、FL 2.2.2.1 与附录A、api D-11、prd FR-09、PageSpec 4.1）；UA 悬浮（BA 2.4.1.3、AA 2.1.3.3、FL 2.2.1.1 与只读章、api D-12、prd FR-07）；绑定时间（BA 2.2.2.2、AA 2.2.2.2、FL、prd FR-13）；访问频次认证侧（BA 2.3.1 / 2.3.1.3 / 附录A、AA 2.1.2 与附录B、FL 全局行为与附录B、prd FR-26、api D-13）。聚合 function-list（访客/管理员/只读三处的 passkey、恢复码子模块与只读「用户列表查看」）与 business-arch（增量表 5 / 8 / 25→29）已同步。
- **G1-02 PASS**：B5①②③与 E1 在 PRD 均有落点并区分角色——FR-09（admin 专属，readonly 不开放）、FR-07（两角色可看）、FR-13（两角色自助）、FR-26（登录页）；「不做」边界 OUT-2（中间件归 panel-core）；IN 7 项 / OUT 6 项，N2 异常分支 14 条（+4）。
- **G1-03 PASS**：`GET /auth/user/check` 的请求（username 必填）、响应 `{available:boolean}`、错误码（AUTH_012 fields.username、readonly → AUTH_008、未认证 → AUTH_001）、权限、CSRF（GET 免）、审计（无）齐全（api D-11、3.3 L141、4.1.4 L321/L346、4.7 L657）；两个 additive 字段带可空性与格式（L345、L405）；路径订正为 interface_changed 且 4 处调用点行号在 HEAD 上逐一核对无误（routes.go:57、webauthn_handler.go:144、auth.ts:214-215、RecoveryCard.vue:8/:20）；RATE_LIMITED 以引用行登记并写明 HTTP 状态、响应头、包络、scope（L184、L667）。
- **G1-04 PASS**：本轮新增交互均有规格——新增用户弹窗查重链路（admin 4.1 L129-141）、来源悬浮（4.2 L158）、登录页超限呈现（5.2 L234/L236）、绑定时间（5.3 L255）；readonly 以公共页引用承接（L50、L60、L95）。
- **G1-05 PASS（带 W-07）**：`userCheck({username})` / `available` / `userAgent: string\|null` / `totpConfirmedAt: string\|null`（RFC3339）在 api 与两份 PageSpec 逐字一致（api L345/L405 ↔ admin L158/L255 ↔ readonly L50/L95）。遗留：admin 4.2 的 `sessionId` / `isCurrent` 与 api 4.2.4 的 `id` / `current` 不同名。
- **G1-06 PASS**：本轮零新状态、零新流转（PRD 附录「T2 维持」、domain-model L24）；R-01 锁定状态机原文未动（api 4.1.2、prd 第六部分）；限流为中间件的瞬时拒绝，不是聚合状态。
- **G1-07 PASS**：零新增、零扩值；8 个引用逐值一致；池无重复。
- **G1-08 PASS**：29/29 三段式（v2.2 把两段式 `/auth/recovery-codes` 订正为 `/auth/recovery-codes/count`，旧路径不留、前后端同版本发布）。
- **G1-09 PASS**：7 份文档版本头与更新记录末行一致，v0.7 行齐备。
- **G1-10 WARN**：版本与状态一致；两处表述与文档不符（INDEX L51「字典 48 码」实为 50；INDEX L52「负空间不变」而 readonly PageSpec 为 5→6）。
- **G1-11 PASS**：api §4.7 的变更在 domain-model v1.30 有对应说明（L24「零新领域对象」、L405 被保护关系、L412 panel-core 提供 OHS）；PageSpec Action ↔ api 29↔29。

**入口可达性（D0 §4）**：本轮无新增按钮 / 菜单 / 路由。查重由输入框失焦触发、无弹窗；「确定」为提交按钮，`available=false` 时禁用且禁用期间点击无动作，一次点击只发一个写请求（见 I-07）；删除 / 重置密码仍为 NPopconfirm 确认后执行；无同一组件挂多分栏的情形。

**FX 清单的替代做法**：引擎未随插件发布 FX-001~141 全文，改为逐行验证 PageSpec 第 8 节自查表中与本轮相关的行——admin 第 1 行（29/29，脚本复核）、第 2 行（字典 8/8）、第 11 行（查重链路：4.1 六个环节俱在）、第 12 行（userAgent / totpConfirmedAt 数据源：4.2、5.3 俱在）、第 13 行（登录页限流：5.2 两处俱在）、第 14 行（释义数据源：4.3 与第 3 节俱在）；readonly 第 1 行（Action 与 admin / api 一致）、第 2 行（负空间 6 个逐项对应）。抽查 8 行，声明均属实。

## 3. 裁决符合性（D0 §1 / §3 / §4 / §8）

| 裁决 | 落点 | 结论 |
|------|------|------|
| §1.2 B5① 用户名失焦查重（新增只读 check 接口） | api D-11、§4.7；prd FR-09；admin 4.1；AA 2.2.1.1；FL 2.2.2.1 | 一致 |
| §1.2 B5② 会话 UA 悬浮（接口下发 user_agent） | api D-12、4.2.4 L405；prd FR-07；admin 4.2；readonly 4.2 | 一致（接口字段名 `userAgent`，D0 写的是列名） |
| §1.2 B5③ TOTP 绑定时间（接口下发 confirmedAt） | api D-12、4.1.4 L345；prd FR-13；admin 5.3 | 一致（接口字段名 `totpConfirmedAt`） |
| §1.2 B5 验收要点「readonly 负空间不变」 | api 3.3 L141（readonly ✗）；readonly PageSpec L35「负空间 6 个」及 v1.5 行「5→6」；FL 附录A | **不一致 → W-02（需主会话裁定）** |
| §1.4 E1 / Q5：全局限流 + 认证接口更严，阈值在配置文件，内部回环豁免 | api D-13、§4.7；prd FR-26、IN-7、OUT-2 | 一致（认证侧） |
| §8.1：默认 600 / 20，超限 HTTP 429 + Retry-After | api D-13（20 次/分）、§4.7 表（600 / 20、429 + Retry-After + 包络）、3.1 响应格式 | 一致 |
| §8.1：接口文档版本号按自身规则升主版本 | api v1.4 → v2.0（6.1 v2.0 行；6.3「接口增删改升 MAJOR」） | 一致 |
| Q11 / §8.1：默认信任本机回环地址、手工登记、不内置 CDN 地址段 | api D-14（v2.2：配置文件顶层 `trusted_proxies`，默认 `["127.0.0.1","::1"]`）；prd N1 | 一致 |
| §4：account-auth 无迁移（confirmed_at 列已存在，仅接口下发） | api 头与 §4.7「零 DDL 零迁移」；prd v1.3 行；domain-model L24 | 一致 |
| §4：跨模块公共错误码（限流）由批2 定义并在报告声明 | panel-core D-P24 与 3.4 L175 定义；account-auth 3.4 L184 引用 | 一致 |
| §4：S-70~S-73 预分配给批2 | account-auth 零新增编码，仅引用「panel-core S-70」 | 一致 |
| §4：新增入口逐个核验，确认类按钮不自带执行 | 无新增入口；「确定」占用时禁用 | 一致 |
| §4：面向用户文案为自然语言 | 「用户名已被使用」「尝试次数过多，请在 N 秒后重试」「账户已锁定，剩余 mm:ss」 | 一致 |
| §4：改动同步版本头与更新记录；§8.4「待入池」类表述清理 | 7/7 版本头齐备；新增行占位词除 L201「续登」外为 0 | 一致 |
| 批2 报告终态：路径订正、字典、矩阵补列、FL 只读章、最终版本 | api §4.6 L636/L639、§3.4、3.3 L147-153；FL v1.3 2.3.2.1 | 已闭合（字典实为 50 码，报告写 48） |

## 4. 跨模块契约与专项

### 4.1 消费方：panel-core 访问频次更严阈值（D-P24 / D-P25）

| 项 | 提供方（api-panel-core v3.2） | 消费方（api-account-auth v2.2） | 结论 |
|----|------------------------------|-------------------------------|------|
| 认证入口集合 | AUTH_RATE_LIMIT_PATHS 6 个（L200） | D-13 / 4.7 六接口 | 一致（脚本比对 6 = 6） |
| 阈值 | ratelimit.auth_per_minute 默认 20 / 分 / 来源地址（L211） | 20 次 / 分 / 来源地址（D-13、4.7） | 一致 |
| 拒绝位置 | EntryPathGuard → HostGuard → RateLimit → 引擎中间件链（D-P24） | 同序，位于 InitGuard 与全部 handler 之前（3.1 L110、D-13） | 一致 |
| 超限响应 | HTTP 429 + `Retry-After` + `{code:"RATE_LIMITED", message:"请求过于频繁，请稍后再试", data:{retryAfterSeconds, scope}}`（L175） | 同（L184、L667） | 一致 |
| 不落审计 | 拒绝事件 slog.Warn，不落 audit_log（D-P24 ⑦） | 不写 login_failed（D-13 ②、4.7） | 一致 |
| 是否计入登录锁定 | 提供方未写（中间件在业务之前拒绝） | 不计 fail_count、不消耗恢复码与 login_ticket、无副作用（D-13 ②、4.7） | 一致，R-01 未被削弱：5 次 / 15 分钟规则原文未动，限流为叠加 |
| 可信代理 | 配置文件顶层 `trusted_proxies`，默认信任本机回环，环境变量可覆盖，仅认 X-Forwarded-For（D-P25） | D-14 同口径（v2.2 已随提供方更新键名与默认值） | 一致 |
| 登记义务 | 「路径以 account-auth 文档为准，其新增认证入口须同步本常量」（L200、L365） | 「新增认证入口须同步 AUTH_RATE_LIMIT_PATHS 并在 5.1 登记」（D-13、5.1 L538） | 双向登记，一致 |

提供方措辞上的两处小出入不影响实现，记为 I-05、I-06。

### 4.2 B6 会话时长设置 ↔ 会话签发 / 续期（只核相互引用处）

一致：键名 `session.absolute_timeout` / `session.idle_timeout`（api-panel-core D-P23、L321 ↔ account-auth D-10、3.4 配置项）；载体为配置文件、仅启动时读取、重启生效；运行值与待生效值并呈；过期判定与滑动续期规则归 account-auth（prd 第九部分、AA 边界表、BA 附录A L302）；范围 60 秒~30 天与「空闲 ≤ 绝对」仅由提供方校验，消费方默认 12h / 2h 满足。未说明的一角见 W-08。

### 4.3 专项：审计动作码释义字典的覆盖面

**提取方法**（脚本 `audit_dict.py`）：范围取代码围栏与更新记录小节之外；候选行 = 含「动作码」或「审计动作」的行 + 标题含「审计动作」的小节；取反引号内以「 / 」分隔的码表项，否则取全部 snake_case 词，并展开「a_created/deleted/granted」式简写；另设两层兜底（「审计」后紧邻的 snake_case 词；文档任意位置与后端审计常量同名者）。排除规则显式列出（object_type / 表名 / 枚举标识与取值 / 少量手工标注），每份文档的自有码归属表由人工逐行点出，脚本断言「归属表 ⊆ 自动采集结果」——断言通过，自动采集多出的仅是跨文档引用与 3 个非码词。

| 文档 | 自有码 | 字典已覆盖 | 缺 | 文档 | 自有码 | 已覆盖 | 缺 |
|------|-------|-----------|----|------|-------|--------|----|
| account-auth | 20 | 20 | 0 | cron-backup | 12 | 2 | 10 |
| panel-core | 7 | 7 | 0 | database-mgmt | 28 | 0 | 28 |
| db-tools | 7 | 7 | 0 | file-manager | 14 | 0 | 14 |
| site-mgmt | 21 | 4 | 17 | terminal | 2 | 0 | 2 |
| monitoring | 0 | 0 | 0 | docker-mgmt | 24 | 2 | 22 |
| service-mgmt | 5 | 0 | 5 | firewall | 8 | 6 | 2 |
| env-mgmt | 12 | 1 | 11 | app-mgmt | 10 | 1 | 9 |

各文档自有码合计 170，去重后 **169**（`app_site_linked` 由 app-mgmt 与 docker-mgmt 同时声明）；字典 **50** 码，覆盖 50（29.6%），**缺 119**（70.4%）。字典 50 码全部能在某份文档的自有声明里找到（无凭空登记）。按模块的缺口：database-mgmt 28、docker-mgmt 21、site-mgmt 17、file-manager 14、env-mgmt 11、cron-backup 10、app-mgmt 9、service-mgmt 5、terminal 2、firewall 2（`firewall_rule_created` / `firewall_rule_deleted`）。

代码侧旁证（HEAD）：后端审计常量里有一个码任何 API 文档都未声明——`backup_run_interrupted`（cronback 启动恢复写的 system 审计）；`recovery_codes_generated` 落码已久而 HEAD 的 API 文档均未列，本轮 v2.1 已补记。

## 5. 发现清单

**FAIL：无。**

**WARN（8 条）**

- **W-01（需主会话裁定）审计动作码字典覆盖面不足** — `02-detailed/api/api-account-auth.md` §3.4 L201-254；连带 `admin/account-auth/account-auth.md` 4.3 L175/L187/L195。问题：字典只有 50 码，14 份 API 文档声明的 169 个动作码里 119 个没有释义；admin 4.3 把「动作」筛选项定为「字典全部已登记码」，这 119 个码在审计日志页既无中文释义也无法从筛选项选中。L201「其他模块存量码由所属批次续登」是新增行里唯一未闭合的待办措辞。判法理由：按 FAIL 读——任务期望「应覆盖全部模块动作码」，缺口 70%；按 WARN 读——文档写明了安全缺省（表外码原样显示、不虚构释义），实现不会做错，D0 也没有对此的裁决，且筛选项从 v1.8 之前的 15 个扩到 50 个是改善而非回退。取 WARN；若主会话把「全量覆盖」定为本需求点的验收线，则应升 FAIL。建议：①各模块批次把自有码登记齐（三列：所属模块、动作码、中文释义），并把 L201 改为完成态；②无论①是否本轮做，都把 admin 4.3 的筛选项改为可自由输入（字典作建议项），避免表外码不可选；③顺带登记 `backup_run_interrupted`（归 cron-backup）。
- **W-02（需主会话裁定）「readonly 负空间」三处口径不一** — D0 §1.2 B5 验收要点与 `INDEX.md` L52 写「readonly 负空间不变」；`readonly/account-auth/account-auth.md` L35 写「负空间 6 个」、v1.5 行写「5→6（+userCheck）」；api 3.3 L141、FL 附录A 同为 readonly ✗。判法理由：按 FAIL 读——D0 §1 是约束力文本，字面上设计改变了负空间；按 WARN 读——既有 5 项负空间原样保留，新增的查重接口只服务于「新增用户」这个管理员专属操作，readonly 没有使用它的界面入口，admin 专属是最小权限的自然结果，要让负空间保持 5 项反而得把一个无界面用途的探测接口对 readonly 开放。设计侧五份文档自洽、实现无歧义，取 WARN。建议：修订 D0 与 INDEX 的措辞为「既有负空间 5 项不变；新增 userCheck 为第 6 项（admin 专属只读探测）」。若主会话坚持字面口径，则需改 api 3.3、FL、两份 PageSpec。
- **W-03 INDEX 计数过时** — `INDEX.md` L51「审计动作码中文释义字典 48 码」，文档自 v2.2 起为 50 码。建议改为 50。
- **W-04 过时的版本指针** — `api-account-auth.md` 头 L8「domain-model.md v1.0」（现 v1.30）；`prd-account-auth.md` 头 L8「BA/AA/FL v1.2」（FL 现 v1.3）、L166 与 L196「prd-panel-core v1.8」（现 v1.10）、L196「api-panel-core v3.0」（现 v3.2）；api 正文 L22 / L38 / L41 / L110 / L184 / L260 与 admin PageSpec L22 写「api-panel-core.md v3.0」（当前 v3.2；D-P24 内容在 v3.0 → v3.2 间未变）。建议统一改为当前版本号。
- **W-05 过时的计数与状态词** — `prd-account-auth.md` L56「与 FL 19 菜单一一对应」（FL 现为 23 个交互菜单）；L233「15 条规则汇总」（第五部分现 16 行）；`admin/account-auth/account-auth.md` 第 8 节第 8 项 L306 仍写「无 vue3-engine 栈 profile」，而头部 L10 本轮已订正为 go-vue3。建议分别改为 23、16，并把第 8 项理由改为「go-vue3 栈未定义 Scm* 组件体系，选型为 Naive UI」。
- **W-06 BA 附录A 行标签写错** — `business-arch-account-auth.md` L302 上游 L3 写「用户管理」，其说明是会话时长的设置页入口，应为「会话治理」。
- **W-07 会话清单字段名与 api 不同名** — `admin/account-auth/account-auth.md` 4.2 L155「sessionId」、L159「isCurrent」；api 4.2.4 L405 为 `id`、`current`，前端类型（types/auth.ts `SessionListItem`）与实现亦为 `id` / `current`。v1.0 起遗留，本轮该表有改动行，故一并提出。建议把这两格改为 `id`、`current`。
- **W-08 B6 对既有会话的影响没有说明** — `api-account-auth.md` 4.2.1 L367 与 I-11 L373：绝对到期时间在签发时算定；4.2.4 L409：空闲时限每次请求重算。管理员缩短绝对时长并重启后，已登录会话仍按签发时的到期时间有效，缩短空闲时限则从重启后的首次请求起生效。api-panel-core D-P23 与两侧 PageSpec 均未提及，容易被读成「重启后全部会话按新时长」。建议在 I-11 或 3.4 配置项补一句，并在设置页说明文案里点明「已登录会话不受影响，需提前失效请用强制下线」。

**INFO（13 条，无需修复）**

- I-01 D0 与 INDEX 写 `confirmedAt` / `user_agent`，api 与 PageSpec 为 `totpConfirmedAt` / `userAgent`——前者是列名简写，语义一致。
- I-02 api 的 §4.6 位于 §5.3 之后，且 §4.6 表与 4.x 清单并列声明同 10 个接口（v2.1 补列所致），端点去重后 29 = 29。
- I-03 既有格式小疵：`prd-account-auth.md` 更新记录表被 L268 空行拆成两张表；readonly PageSpec 头 L21「可见页面」未列 user-list（正文 4.1 与第 7 节有）；readonly Action 表未列 initCheck / initWizard（公共页引用覆盖）。
- I-04 admin PageSpec 的历史表述：L11「FL v1.0 推导」是 v1.0 时点的确认依据；L329「第 8 节 10 项自查」现为 14 项；L74「待 Gate 1 复核」的字典偏差声明自 v1.0 悬挂至今。
- I-05 提供方 D-P25 把「登录锁定计数」列为来源地址的消费面；account-auth 的锁定按账户计数（R-01），只有登录审计的 sourceIp 用到地址。消费侧无矛盾。
- I-06 提供方 3.4 L175 写「前端统一拦截器按 code 全局提示」；消费侧 admin PageSpec 第 1 节 L22 为 scope=auth 时拦截器不提示、交登录页处理。提供方已把登录页让渡给 PageSpec account-auth，以消费侧为准。
- I-07 点击「确定」时输入框失焦，会同时发出一次 userCheck（GET，只读、不落审计）和 userCreate（POST）——不是两个写请求，不违反 D0 §4；如想省掉这次请求，可在提交期间跳过失焦查重。
- I-08 D-11 对 readonly 不开放的理由「用户名枚举探测面」对 readonly 并不成立（readonly 本就能经 user/list 看到全部用户名）；实际理由是新增用户为管理员专属、无界面入口。结论不变。
- I-09 `application-arch-account-auth.md` 第三部分功能树有 9 行本轮改动行带 4 个前导空格，与其余行不对齐（纯排版）。
- I-10 domain-model v1.30 的 `totp_enabled{on,off}`、`lock_status{none,locked}` 是 D2 记法、不在枚举池；v1.3 登录安全的三张表（webauthn / 恢复码 / 设备）在 domain-model 无对象行。均为 v1.0 / v1.3 遗留。
- I-11 INDEX 项目级 `gates.gate1` 仍为 pending，account-auth 的 gate1 行尚无 v0.7 条目——待本次 Gate 后由主会话写回。
- I-12 认证入口同时消耗 global 与 auth 两桶（任一耗尽即拒）只写在提供方；消费侧未明说，但响应行已含 `scope:"auth"|"global"`，无矛盾。
- I-13 `api-account-auth.md` 字典的「所属模块」列在 L239-242、L243-244、L245-246、L247-252 带着过程性批注（「批1 登记」「批5 登记，容器内终端」等），而 app-mgmt / env-mgmt 行没有；`app_site_linked` 被 app-mgmt 与 docker-mgmt 两个模块的代码同时写出。纯编辑性问题；登记补齐时建议统一为纯模块名。

## 6. 判定

**WARN** — 无 FAIL：接口、字段、枚举、错误码、路径在 api 与两份 PageSpec 之间机械核对全部对齐，与 panel-core 的三项契约逐项一致，D0 的裁决除「readonly 负空间不变」一句的措辞外全部落实。两条 WARN 需主会话裁定（字典覆盖面、负空间口径），其余为指针、计数与标签的小修。

## 7. 未覆盖与限制

- FX-001~141 全文不可用，以 PageSpec 第 8 节 8 行抽查替代（见第 2 节）。
- BA / AA / FL 三份文档以 diff 定位增量，只读了改动段及其所在小节；api / prd / 两份 PageSpec 通读全文。
- 聚合文档只看了 account-auth 段；INDEX 只看 account-auth 块。聚合 function-list 与 business-arch 为骨架式（标题 / 三秩），未发现与本模块不一致处，但未逐项比对描述文字。
- 审计字典的「自有码归属表」是人工逐行点出、再由脚本断言的；被排除的非码词（约 40 个，如表名、object_type、枚举值）经人工确认，仍有误判可能的边界词已在脚本输出里逐个列出可复核。代码侧旁证只取了 HEAD 上「Audit* 命名」与 `Action:` 用法能静态解析的常量，经变量间接传入的动作码无法静态穷举，故 `backup_run_interrupted` 是「至少一个」而非全部。
- 未评估代码：工作区的未提交改动、RATE_LIMITED 与限流中间件的实现（HEAD 尚无该实现）均不在本次范围。§4.6 调用点行号与会话 DTO 字段名是对 HEAD 的只读取证。
- 提供方 api-panel-core 只读了 D-P23 / D-P24 / D-P25、3.4 相关行、4.1.4 的 detail 与 update-session、5.1 相关行；其 PageSpec 未读。
