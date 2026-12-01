# Gate 1 报告 — v0.7 迭代 · panel-core + db-tools（设计批2 前两模块）

- **日期**：2026-12-01（复核执行；设计批基线 2026-11-30）
- **增量**：v0.7.0 跨模块迭代（d0-clarification-v0.7-iteration-2026-11-30.md）。panel-core：A3 钩子侧（D-P21）/B6 会话超时/E1 限流中间件（D-P24）/可信代理（D-P25）/他模块配置键汇总/文档同步（版本源、CLI、提供方登记）；db-tools：A3 烘焙侧（D-27 收窄）/A4 文档补登（D-24/25/26）/B7 凭据变更传播（D-28，迁移 025）
- **复核人**：Gate 1 只读子代理（范围=panel-core、db-tools 各 7 份文档 + 分派的 6 项跨模块契约 + 聚合文档对应段；对侧文档只读相关章节）
- **文档基线**：panel-core BA v1.6 / AA v1.6 / FL v1.6 / PRD v1.10 / API v3.2 / PageSpec admin v1.7 / readonly v1.7；db-tools BA v1.4 / AA v1.5 / FL v1.4 / PRD v1.5 / API v1.9 / PageSpec admin v1.5 / readonly v1.5（m1_headers.py：14/14 表头版本=更新记录最新行，单调无重复）

## 1. 机械核验（脚本实跑，脚本在 E:\Temp\dg-v07\gate1\）

| # | 检查 | 方法 | 结果 |
|---|------|------|------|
| M1 | 版本头/更新记录/指针 | m1_headers.py + vermap.py | ✅ 14/14 版本头=最新记录行；「最后更新」均有内容说明；指针问题见 W-02/W-03 |
| M2 | 端点三处一致 + 三段式 + 方法/权限/CSRF | m2_endpoints.py | ✅ panel-core 接口表 11 = 3.3 矩阵 11（5.1 为进程内契约清单不列 HTTP，v1.0 既有结构，见 I-08）；db-tools 接口表 9+4.4 标题 2 = 矩阵 11 = 5.1 清单 11；三段式 22/22；方法/权限/CSRF 全一致（signon/verify POST 无 CSRF 为内部端点，3.1 已声明） |
| M3 | 枚举 | m3_enums.py | ✅ 池 65 标识无重复无冲突；api-panel-core 5 枚举、api-db-tools 6 枚举（含引用行 4）取值与池逐值一致；DDL CHECK 7 处同值；本迭代零新增零扩值；env_type 九值已含 python 订正 |
| M4 | 占位/过时状态词（改动行） | m4_placeholders.py + 人工判读 | ⚠️ 改动行命中 17 处：11 处为产品术语「待同步」标记、2 处历史更新记录行（允许）；真残留 4 处 → W-02 |
| M5 | 形态 | m5_shape.py | ✅ 14/14：表格列数一致（含转义 \│ 处理）、代码围栏成对、CR=0（模块文档 LF；INDEX CRLF 193/193）、章节编号连续（api 1~6、PageSpec 第 1~9 节、PRD 第一~九部分）、无 BOM |
| S7 | Action↔接口 | s7_actions.py | ✅ panel-core admin 11↔11；readonly 可达 4=矩阵✓4、负空间 7=矩阵✗7。db-tools admin 9↔面板面 9（gate/signon 2 内部端点有「非前端 Action」声明）；readonly 3+6=9 全集 |
| S8 | 字典 Key | m3_enums.py | ✅ panel-core admin 6 Key（cert_status 为声明的 4 值子集）；db-tools admin 5 Key；readonly 同源声明 |
| 错误码 | errcodes_migrations.py | ✅ 全仓 api 215 码 0 跨模块撞码；新增 PANEL_013/014、公共码 RATE_LIMITED 均在提供方 3.4 定义（码/HTTP/文案/data 齐）；DBT_012 reason 扩展；两模块引用码全部有定义；与 backend/internal/errcode 现有 PANEL_001~012、DBT_001~012 无撞号 |
| 迁移 | errcodes_migrations.py | ✅ 025_dbtool_cred_synced_at.sql 与 D0 §4 终表一致；现有迁移最高 020 无撞号；ADD COLUMN 型升级测试要求（删列+删账本行重放）已写入 api-db-tools 5.3；panel-core 零迁移与声明一致 |
| 子模块编码 | codes.py | ✅ S-70 在 AA(17 处)/FL(11 处) 同现同名「访问频次管控」，全工作区无他模块占用（account-auth 仅引用）；S-71~S-73 未用；AA↔FL 编码集合一致、无同码不同名 |
| 契约代码块 | contract_blocks.py | ✅ db-tools 4.1.5 两处「逐字一致」声明块与 api-database-mgmt §4.9（L658/L697）字节级相等；8 条关键签名行双侧全真 |

> CH 条目取舍（一句话）：CH4/CH5/GL 大量条目为演示栈（Java+MySQL：MQ/TransactionTemplate/VARCHAR(32) 主键/utf8mb4/operList/dict-batch/8 组审计字段）而设，本栈 go-vue3（Go+gin+SQLite）判不适用；适用面（CH1 系列、CH3-001/004/006/010~016、CH4-009/010、GL-009、CT-001~007）已由上表 M2/M3/S7/S8 与第 4 节契约核对覆盖；GL-010（统一 POST）与 GL-032（dict/batch）为两份 api 3.1 / PageSpec 第 3 节已声明的项目级偏差，有全仓先例。

## 2. G1-01~G1-11 逐项结论

- **G1-01 架构↔模块设计一致** ✅：panel-core BA 2.2.1.4 访问频次管控/2.4.1.3 会话时长设置、AA 2.1.2.4（S-70）/2.1.6.3（S-11-03 更名）/附录B 三契约行/附录C 三配置行、FL 两章 S-70 行+树，与 api D-P21/23/24/25 及 PRD FR-14/20 同口径（计数 19→20 一致）。db-tools BA ⚠️A18/19/20、AA C-15-05/S-59-03 扩展与附录B 四契约行、FL 零新增菜单行，与 api D-27/D-28/D-19① 修订一致（子模块 11、机制型 4 不变）。
- **G1-02 PRD 覆盖** ✅：panel-core FR-05（A3 通知+失败语义+CLI 不经通知）/FR-14（B6 五要素：展示/修改/生效/锁定/只读）/FR-20（E1 六要素）+ OUT-9/10/11 边界；db-tools FR-15（A3 收窄四通道）/FR-16（B7 通知+时间戳兜底+失败语义）+ A4 补登落 FR-03/04/05/07/08/09/10/11/12 与 OUT-16 订正；两角色均覆盖（PRD 第三部分 + readonly 视角行）。
- **G1-03 API 完整** ✅：update-session 请求字段（int64 秒、必填、整体替换）、校验顺序（类型→锁定 PANEL_013→范围 AUTH_012）、原子写+补偿回写 PANEL_014、幂等、审计、重启生效、装配要求（D-P23）齐全；detail additive 字段含可空语义；tool/list 6 个 additive 字段逐一给 null 语义（3.1 DTO 可空纪律）；DBT_012 reason 细分到文案；变更类型标注如实（interface_added/field_added/rule_changed/table_changed）。
- **G1-04 交互覆盖** ✅：panel-core 全 config 页（列表/详情 N/A 有声明）；db-tools hybrid（卡片+Drawer 双区）；新增 Card 7/9 与同步状态区块两角色齐备。
- **G1-05 api↔PageSpec 字段** ✅（1 处矛盾见 W-01）：session 组 5 字段、rateLimit 组 6 字段（含 trustedProxiesFromEnv）、tool/list entryPathStale/credentialStale/landingLoaded/landingTlsPort 逐字对齐，可空性一致（null 不渲染声明）。
- **G1-06 状态定义** ✅：无新状态机；「待重启生效值」（P2 派生）、「访问频次计数」（P7 内存态）、「配置变更通知」（一次性事件）三辨析行（prd-panel-core 第六部分、api 4.1.2）；db-tools「访问配置同步状态/落地块加载状态/登录信息同步时间」三辨析行 + entryPathStale/credentialStale/landingLoaded 的取值与触发条件在 api 3.1/4.1.4 完整。
- **G1-07 枚举** ✅：见 M3；零新增，config_effect_mode 池行说明已按 v0.7 口径更新。
- **G1-08 路径规范** ✅：22/22 三段式（/panel/{config,cert,menu,system}/*、/dbtool/{tool,task,access,gate,signon}/*）。
- **G1-09 changelog** ✅：14/14 本轮更新行齐备且与表头一致（M1）。
- **G1-10 INDEX** ✅：模块 15 条无重复，**db-tools 仅 1 条**（重复条目已并入，备注留合并记录）；panel-core requirement「BA/AA/FL v1.6、prd v1.10」/api「v3.2」/interaction「v1.7/v1.7」，db-tools「BA/FL v1.4、AA v1.5、prd v1.5」/「v1.9」/「v1.5/v1.5」与文档实况一致；gates 行待主会话本轮写回。
- **G1-11 跨阶段模型** ✅：api 领域对象↔domain-model v1.30（db_tool +cred_synced_at L327/L502；panel 过程数据 P2/P5/P7 L384；mongoCredDigest 废止口径一致）；PageSpec Action↔api 接口见 S7。

## 3. 裁决符合性（D0 §3/§4/§8 → 落点）

| 裁决 | 落点 | 结论 |
|------|------|------|
| Q5 限流：全局较宽+认证更严、阈值配置文件 | api-panel-core D-P24/3.4（600/20，ratelimit.*，重启生效）；PRD FR-20 | ✅ 一致 |
| Q8/§8.2 D-P22③ 已随 v0.6.11 落码，只应有现状注记 | api-panel-core D-P22 v3.2 注记（提交 d6bd7f0）；db-tools D-27⑥/4.4.5 提供方行 | ✅ 一致（未把已落码项写成本轮待实现） |
| Q11 可信代理：默认信任回环/配置文件登记/不内置 CDN | D-P25 v3.2（顶层键 trusted_proxies、DOUGONG_TRUSTED_PROXIES、默认 ["127.0.0.1","::1"]）；PRD 待对齐-9 关闭；AA 附录C/BA 术语/FL/Card 9 同步 | ✅ 一致 |
| Q12 入口跟随备选落法：回环改规范路径、只重写 SignonURL | db-tools D-27 v1.9（规范路径+豁免集合可达+staleCheck 三项调整+旧装机统一迁移）；panel-core D-P21 v3.2 消费面收窄注记 | ✅ 一致 |
| 主会话裁定：凭据变更契约统一（RegisterCredentialChangeSubscriber/OnInstanceCredentialsChanged(ctx,instanceID) error/ReadyInfo.CredentialsUpdatedAt/废指纹） | db-tools D-28+4.1.5 代码块（与提供方字节级相等）；指纹在全部活文本中废止 | ✅ 一致 |
| §4 迁移号终表 025=db-tools db_tool.cred_synced_at | api-db-tools 5.3（文件名/DDL/账本语句/升级测试） | ✅ 一致 |
| §4 错误码：跨模块公共码由批2 定义 | RATE_LIMITED 定义于 api-panel-core 3.4 公共块，消费方引用不自定义 | ✅ 一致 |
| §4 确认类按钮不自带执行、一次点击一写请求 | Card 7 NPopconfirm「确认前不发起任何请求」；db-tools「卸载工具」引导按钮→强确认弹窗「不自带执行」 | ✅ 一致 |
| §4 面向用户文案不出现内部术语（凭据等） | PageSpec db-tools 新文案「连接凭据待同步」等 | ⚠️ W-05（需主会话裁定） |
| §8.1 默认值包（600/20、429+Retry-After、60s~30d、lockedByEnv、两个待同步字段、不内置 CDN） | D-P23/D-P24/D-P25、PRD FR-14/20、tool/list 字段 | ✅ 一致 |
| §8.4③ 「待入池/待同步」类过时表述统一更新 | prd/api-db-tools 头部及复核段仍写「domain-model v1.27 待同步」（v1.30 已落） | ⚠️ W-02 |
| S 码号段：批2 S-70~S-73 | S-70 已用（panel-core），S-71~73 未占用 | ✅ 一致 |

## 4. 跨模块契约核对（分派 6 项）

1. **配置变更钩子（提供方 panel-core D-P21/5.1 ↔ 消费方 db-tools D-20⑤/D-27③/4.1.5）** ✅：签名 OnEntryPathChanged(ctx, enabled bool, entryPath string) 两侧一致；触发点（update 翻转/regenerate，事务提交后）一致；载荷语义（enabled=false 为关闭、entryPath 为保留值）一致；失败语义（recover+slog、不阻断配置变更、消费方惰性校正兜底）一致；CLI 独立进程不触发两侧均声明；既有装机统一迁移（启动自愈+首次打开/安装）两侧一致；注册方式 panelSvc.RegisterConfigChangeHook 与现码 confighook.go:24 相符（OnEntryPathChanged 为 v0.7 待实现，两侧均如实标注）。
2. **全局访问频次（提供方 D-P24 ↔ account-auth/terminal/docker-mgmt）** ✅：提供方定义完整——维度（桶×来源地址令牌桶）、键（ratelimit.global/auth_per_minute，1..1,000,000，非法启动失败）、阈值来源（配置文件、重启生效、页面无修改入口）、豁免清单（INTERNAL_EXEMPT_PREFIXES、/assets/ 哈希资源、非模块前缀 GET/HEAD 页面导航、网关已 404 请求）、响应（HTTP 429+Retry-After 向上取整≥1+包络 {retryAfterSeconds,scope}）、与登录锁定关系（拒绝在登录业务前，不计 fail_count——PRD FR-20⑥/account-auth D-13② 明确）。抽查消费方：account-auth D-13/§4.7 六接口清单与 AUTH_RATE_LIMIT_PATHS 逐一相等且均为实存 POST 端点（api-account-auth 3.3 L134-153）、20 次/分、scope=auth、不计锁定/不写审计/不消耗恢复码 ✅；terminal §3.1「访问频次」行（握手计一次、429+RATE_LIMITED、阈值归 panel-core、不定义限流码）✅；docker-mgmt 3.2/3.4/4.4（预检+握手各计 global 一次、RATE_LIMITED 引用行、链序 Entry→Host→RateLimit→引擎）✅。
3. **可信代理（提供方 D-P25 ↔ firewall 等）** ✅：firewall D-16/3.2 引用 D-P25 取数（c.ClientIP() 同源、默认信任回环、键名与默认值「以该文档配置项表为准」不硬编码、取不到从严二次确认）；account-auth D-14 已随 v3.2 更新为顶层键名与回环默认值。
4. **site-mgmt 写入目录选择与加载结论（消费方 db-tools D-19①⑨/4.1.5 ↔ 提供方 api-site-mgmt D-22/D-23/5.1）** ✅：ManagedWriteDir(ctx)(dir,fallback,err) 签名一致；ok 且无候选=ErrNoWritableLoadedDir→DBT_012（提供方自身 SITE_020，映射关系两侧对得上）；partial/unknown→回退+fallback=true 一致；NON_SITE_CONF_NAMES 含 dougong-tools.conf+测试锁定 ToolLandingConfName 两侧登记；IncludeDetector.ResolveIncludes/FileLoaded 消费（landingLoaded 投影、panel-core PANEL_008 新分支）与提供方 5.1 行一致。
5. **database-mgmt 登录信息变更通知（消费方 db-tools D-28/4.1.5 ↔ 提供方 §4.9/D-29/D-30）** ✅：两处契约代码块字节级相等（contract_blocks.py）；30s 单订阅方上限/幂等/尊重 ctx/错误只记日志不阻断不重试、读取顺序（先 CredentialsUpdatedAt 后凭据）、四个 cred_synced_at 写入点、DBM_019 不推进、秒级精度由通知主通道兜底——两侧自洽；凭据过期判定（cred_synced_at 字符串等值比对、NULL 旧档案计 stale、list 不解密凭据不刷新）自洽；迁移 025 两侧均记已批准。
6. **A4（INDEX/tasks.md）** ✅/⚠️：INDEX db-tools 仅一条、各阶段行版本号与文档一致（见 G1-10）；tasks.md 滞后表述未在任何设计文档登记为代码阶段待订正项 → W-06。

## 5. 入口可达性 + FX 替代做法

- 入口可达性 ✅：本迭代新增交互仅 panel-core Card 7「保存」（触发→NPopconfirm 仅确认→sessionUpdate 单 POST→反馈/横幅/待生效值，重启后消失，链路闭合）与 Card 9（纯只读无按钮）；db-tools 零新增按钮（「卸载工具」引导→强确认弹窗→单写请求）。无确认按钮自带执行、无一次点击双写请求；无同一组件挂多分栏场景（key 检查 N/A）。
- FX 替代做法（如实声明）：FX-001~141 全文未随 payload 发布，按任务书以 PageSpec 第 8 节自查表抽查替代。抽查行：panel-core admin 第 11/16/17/18/19 项（→5.1 Card 7/9、第 7 节超限提示行、Card 2 依赖方同步句，声明属实）、readonly 第 1/2/3 项（4 Action+7 负空间+9 Card，属实）；db-tools admin 第 11/16/17/18 项（→4.1 同步状态区块含 landingLoaded、4.4 打开前自动同步、第 1 节 RATE_LIMITED 行，属实；第 1 项引用版本号笔误见 I-06）、readonly 第 4/5 项（属实）。

## 6. 发现清单

**FAIL：0 条。**

| 编号 | 级别 | 位置 | 问题与证据 | 建议修法 |
|------|------|------|-----------|---------|
| W-01 | WARN | api-panel-core.md 3.4 枚举行 L185 + 枚举池 config_effect_mode 行 ↔ 同文档 4.1.4 L318 + PageSpec admin Card 9 | rateLimit 组 effectMode 字段自相矛盾：3.4 与池行写「访问频次上限…无 effectMode 字段」，4.1.4 响应结构含 `effectMode:"restart_required"`，PageSpec Card 9 角标按该字段渲染 | 以 4.1.4 为准（实现按响应结构编码）：3.4 枚举行说明改为「detail.session 与 detail.rateLimit 组均恒为 restart_required（rateLimit 只读展示）」，池行同步 |
| W-02 | WARN | api-db-tools.md L8；prd-db-tools.md L8/L407/L424；prd-panel-core.md L309 | 过时状态词「domain-model.md v1.27 待同步」「聚合文档待同步/需同步枚举池行」——domain-model v1.30 已登记 cred_synced_at（L223/L327/L502）、枚举池 config_effect_mode 行已更新；违反 D0 §8.4③ 收尾订正要求 | 各处改为「domain-model.md v1.30 已登记」「枚举池已同步」；头部输入行指针随改 v1.30 |
| W-03 | WARN | api-panel-core.md L8（domain-model v1.17→现 v1.30；D1 三文档 v1.5→现 v1.6）；prd-panel-core.md L8（D1 v1.5→v1.6）、L59（FL v1.5→v1.6）；FL-panel-core L13（AA v1.5→v1.6）；PS-admin panel-core L11（FL v1.5→v1.6）；api-db-tools.md L8（api-database-mgmt v2.5→v2.7、prd-env-mgmt v1.3→v1.8）；prd-db-tools.md L85（FL v1.2→v1.4）、L8（api-database-mgmt v2.5→v2.7） | 「输入/依据」指针非对方当前版本（M1 指针项）；均为聚合/对侧文档在本组文档定稿后又升版所致，无契约影响 | 一次性把上述指针刷到当前版本（或在指针后注「定稿时版本」口径） |
| W-04 | WARN | api-panel-core.md 3.4「他模块配置键汇总登记」L218-224；AA-panel-core 附录C L483 | 汇总表缺 `cron.journalctl_bin`——任务书将其列为本迭代 panel-core 归属点之一；该键本轮已由 cron-backup v2.1 登记为跨模块共用（亦供 service-mgmt adapter/journalx），api-cron-backup 3.4 L191 为权威定义 | 汇总表补一行：cron.journalctl_bin｜cron-backup｜配置文件｜"journalctl"｜环境变量 DOUGONG_JOURNALCTL_BIN｜重启生效｜权威定义 api-cron-backup.md 3.4；AA 附录C 行同步 |
| W-05 | WARN（需主会话裁定） | PageSpec db-tools admin L90/L96/L113/L169、readonly L13/L34；api-db-tools DBT_012 reason L66/L206 | 新增用户可见文案用内部术语「凭据」：「连接凭据待同步」「连接凭据同步失败: {原因}，工具暂不可用」「连接凭据会自动同步」——D0 §4 明令面向用户文案不出现「凭据」等内部术语；且聚合侧（domain-model v1.30 L223、function-list.md L1399、INDEX db-tools interaction 行）同一标记用「连接登录信息待同步」，两套术语并存。严判=与 §4 裁决冲突（FAIL）；宽判=存量产品文案已广泛用「凭据」（database-mgmt/env-mgmt PageSpec 先例）、实现无歧义（WARN）——判 WARN 并提请裁定 | 若裁定从严：PageSpec 标记改「连接信息待同步」、DBT_012 reason 改「数据库连接信息同步失败: {原因}，工具暂不可用」，与聚合文档术语统一；若维持存量口径：聚合侧三处反向统一为「凭据」 |
| W-06 | WARN | frontend/tasks.md:569/619（「后端 db-tools 模块尚未落仓（backend=todo）」）；backend/tasks.md:153（「版本源适配器未装配」） | A4 验收点「订正 tasks.md 滞后表述」未闭环：两处与实况不符（db-tools 后端 T-DBT1~14 已落仓；版本源 v0.6.2 已装配），且 14 份设计文档均未将其登记为代码阶段待订正项（backend:153 仅见于批2 报告范围外发现，frontend 两处无任何登记） | 主会话把两处写入 v0.7 代码阶段待订正清单（B 批 db-tools/panel-core 收尾时改 tasks.md，本次不改） |
| W-07 | WARN | PageSpec db-tools admin L90（credentialStale tooltip） | 文案过窄：「数据库实例密码已修改，打开工具时自动同步」——credentialStale=true 还含「旧档案 cred_synced_at=NULL 升级后首次补登记」「实例未配置登录信息（当前值 null）」两种情形（api D-28⑦），该两类下文案失实 | tooltip 改「连接信息需要更新（实例密码已修改，或升级后尚未同步），打开工具时自动同步」 |

| 编号 | 级别 | 位置 | 说明 |
|------|------|------|------|
| I-01 | INFO | api-terminal.md 3.4；api-firewall.md 全文 | RATE_LIMITED 未在 3.4 错误码表加引用行（terminal 仅 §3.1 提及、firewall 零提及）——批2 报告已声明为低优先待同步项，拦截器全局处理归前端框架层，不影响实现 |
| I-02 | INFO | PS-readonly panel-core §3 L37 | 字典列表漏 cert_status（§8 第 7 项自称含之；admin §3 为 5+1 Key）——v1.1 起历史遗留，非本轮引入 |
| I-03 | INFO | api-db-tools.md D-18 L56/L85/L671 | 「env-mgmt api Node 增量待同步项（api-env-mgmt.md v1.2 尚为七值）」历史残留：api-env-mgmt 已 v1.7、env_type 九值，且同文档 3.4 L218 本轮已订正为九值——未改动行，择机清理 |
| I-04 | INFO | BA-db-tools L47/L177 | 「豁免落点归 panel-core（跨模块待同步项，本轮不代改）」历史残留（未改动行）；同文档 L178 已记提供方登记闭环 |
| I-05 | INFO | AA-panel-core 附录D L489-501 | 挂载点清单 9 模块仍写「待该模块 D1 产出后联动」且缺 env-mgmt/db-tools/app-mgmt 行——历史节未随迭代更新 |
| I-06 | INFO | PS-admin db-tools §8 项1 L197；PS-readonly db-tools §8 项1 L73 | 自查行引用「api-db-tools.md v1.3」（数据源已 v1.9）；声明内容 9/9 属实，仅版本号笔误 |
| I-07 | INFO | api-database-mgmt.md §4.9（提供方侧） | ReadyInfo 两种形态并存（OHS 签名块无 CredentialsUpdatedAt、通知契约块有扩字段）——db-tools 两块逐字引用无过错，歧义源在提供方；建议转 database-mgmt 复核者在 OHS 签名块加「以通知契约块为准」注 |
| I-08 | INFO | api-panel-core.md 5.1 | 5.1 标题即「对外服务清单（进程内契约/中间件）」，不列 HTTP 端点（v1.0 既有结构）——M2 对 panel-core 为接口表↔矩阵两方比对，db-tools 为三方 |
| I-09 | INFO | PS-admin db-tools L7/L90/L225 | 版本标注笔误：v1.5 更新说明写「4.2 打开前自动同步」（实际在 §4.4）；§4.1 同步状态块内两处「v1.4」标注按更新记录应属 v1.5 |

## 7. 判定

**WARN**（FAIL 0 / WARN 7 / INFO 9）——两模块全部跨模块契约（钩子/限流/可信代理/ManagedWriteDir/凭据变更通知）逐项一致、契约代码块字节级相等、端点/枚举/错误码/迁移/编码零冲突、D0 各裁决落点齐全；7 条 WARN 均为文档层（字段矛盾注记、过时指针/状态词、汇总登记缺项、术语文案、tasks.md 登记缺口、tooltip 失实），不会使实现者做错方向，建议用户确认后就地小修或转代码阶段清单。

## 8. 未覆盖与限制

- FX-001~141 逐条清单未随引擎 payload 发布，以第 8 节自查表抽查替代（抽查行见第 5 节）；全量 FX 归 Gate 2。
- account-auth 模块本体不归本复核（其 api/PageSpec 只读契约 2/3 相关章节）；site-mgmt/database-mgmt/terminal/docker-mgmt/firewall/env-mgmt/cron-backup/service-mgmt 文档只读被分派契约相关章节，未做全量重审。
- 两模块历史章节（本轮未改动部分）未通读，I-02~I-06 为改动上下文顺带发现，不代表历史章节全量核验结论。
- 聚合文档只核 function-list.md/business-arch.md 两模块段、domain-model.md panel/db_tool 条目、INDEX.md 两模块块与枚举池相关行（均 ✅ 已同步）；README/doc-center.json 不在范围。
- engine-cli check、编译与测试归 Gate 2/主会话；backend 代码仅只读取证（errcode/migrations/confighook.go/tasks.md），未验证实现与 v0.7 设计的一致性（设计本轮均为待实现项）。
