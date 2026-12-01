# Gate 1 报告 — v0.7 迭代设计→代码门控（cron-backup + database-mgmt）

- **日期**：2026-11-30
- **增量**：d0-clarification-v0.7-iteration-2026-11-30.md（D0）批4 前两个模块——cron-backup：B2 备份任务 detail 读接口/编辑回填、C1 启停开关（迁移 021）、C2 MongoDB 备份（mongodump 归档、0600 临时密码文件、配置键 cron.mongodump_bin、跨模块共用 cron.journalctl_bin 登记）；database-mgmt：C2 备份实例信息 OHS 提供侧（BackupInstanceGateway + MongoDumpTarget + DBM_030）、B7 登录信息变更通知提供侧（CredentialChangeNotifier / D-29 四写点推进 cred_updated_at / 读取顺序）
- **复核人**：Gate 1 只读子代理（范围：两模块各 7 份文档 + 聚合文档对应段 + 分派的 5 项跨模块契约本侧核对；只读，未改任何设计文档/聚合文档/INDEX/代码；脚本在 `E:\Temp\dg-v07\gate1\`）
- **文档基线**（文档头实测）：cron-backup——BA v1.1 / AA v1.1 / FL v1.1 / prd v1.1 / api v2.1 / PageSpec admin v1.1 / readonly v1.1；database-mgmt——BA v1.3 / AA v1.3 / FL v1.3 / prd v1.4 / api v2.7 / PageSpec admin v1.7 / readonly v1.7。对侧与聚合：api-db-tools v1.9、domain-model v1.30、function-list v2.11、business-arch v2.10、枚举池 65 标识、api-panel-core v3.2、api-service-mgmt v1.2

## 1. 机械核验（实跑；脚本 `cbd_mech.py` / `cbd_mech2.py` / `cbd_diffhunks.py` / `cbd_index.py`）

| # | 检查 | 方法 | 结果 |
|---|------|------|------|
| M1a | 版本头 = 更新记录最新行；「最后更新」有说明 | cbd_mech.py（解析表头与变更行） | 14/14 一致；14/14「最后更新」带说明 |
| M1b | 「唯一数据源 / 输入」指针 = 对方当前版本 | cbd_mech.py | **8 处过时**（4 处唯一数据源 + 4 处输入行，见 W-01）；其余指针当前 |
| M2 | 接口表 / 3.3 矩阵 / 接口详情端点集合；三段式；方法 | cbd_mech2.py（展开合并书写、剥离 `（vX）` 注记） | cron-backup 矩阵=接口表=详情=**18**（GET7/POST11）三集合相等；database-mgmt 矩阵=详情=**44**（GET18/POST26）相等；62 条路径全三段式、0 四段式 |
| M3 | api 枚举引用 = 枚举池逐值；池无重号 | cbd_mech2.py（按非转义 `\|` 切分） | 10 个引用枚举逐值一致（db_engine 四值/db_conn_mode/instance_conn_state/grant_level/mongo_role/cron_source/backup_source_type/backup_target_type/backup_trigger/backup_run_status）；池 65 标识、0 重号、0 同标识异值；本迭代零新增枚举 |
| M4 | 改动段落无未闭合过时状态词 | cbd_mech.py（git diff HEAD 的 + 行扫描，排除更新记录行） | 「待 Gate 1」（FX/dict-batch 声明）为合法引用非缺陷；真实过时词 3 类（W-02 聚合待同步 / W-03 socket 待裁决 / W-04 db-tools 跨模块待同步） |
| M5 | 表格列数、代码围栏、CR、章节编号 | cbd_mech.py / cbd_index.py | 14 份 CR=0；围栏全成对（cron api 8、db api 20）；表格 0 行列数不齐；INDEX CRLF 一致（CR=LF=193） |
| S7 | admin Action ↔ api 接口；readonly 可达 = 矩阵 ✓ | cbd_mech2.py | cron-backup admin 18 Action == 矩阵 18；readonly 6 可见 + 12 负空间 = 18。database-mgmt admin 44 == 矩阵 44；readonly 13 可见 + 31 负空间 = 44（「13+31=44」文内自证） |
| S8 | PageSpec §3 字典 Key 取值 = 枚举池 | cbd_mech2.py + 人工核对 | cron-backup 6 Key（含 db_engine 引用）、database-mgmt 5 Key，取值逐值与池一致 |
| 错误码 | 新增码有定义/前缀属本模块/无撞码 | cbd_mech.py（api + backend/internal/errcode） | cron-backup CB_001~009（**零新增**，api==code）；database-mgmt DBM_001~030（api 30），code 现有 DBM_001~029，**DBM_030 为本轮新增**（3.4 有码/HTTP语义/文案/data.reason="socket_mode"，续接 029 不撞号，仅进程内 OHS 返回） |
| 迁移 | 迁移号 = D0 §4 终表；不撞现有文件 | cbd_mech.py（列 migrations 目录） | 现有最高 020；**021 空闲**；api-cron-backup 5.3 `021_cron_backup_job_enabled.sql`（ADD COLUMN enabled）+ U1~U5 升级测试，与 D0 §4「021 cron-backup」一致 |
| 子模块编码 | 新增编码 AA/FL 同现；全工作区无跨模块重号 | cbd_mech.py（grep 全 WS） | S-52-04/S-52-05 仅在 cron-backup（AA10/FL9/PRD3 + INDEX + 聚合 FL）；S-31-05/S-31-06 仅在 database-mgmt（AA9·12/FL3·5/PRD5 + INDEX + 聚合 FL）；无跨模块重号 |
| 契约代码块 | 通知契约块字节级比对 | cbd_mech.py（截两块比 bytes/sha256） | api-database-mgmt §4.9（:697-716）与 api-db-tools（:403-422）**完全一致**：983 字节 / 18 行 / sha256 前缀 0727f12d24be7c8d，CR 均 0 |
| 专项 | db-mgmt BA「四个/五个」业务阶段 | cbd_mech.py | 正文 2.1~2.5 概览=**五个**（:54）；唯二「四个」均在 v1.3 更新记录/最后更新引述订正语（:7、:406），**正文无「四个」残留** |

## 2. G1-01~G1-11 逐项结论

| 项 | 结论 | 证据 |
|----|------|------|
| G1-01 架构一致 | 通过 | cron-backup L4 15→17（BA 2.2.1.4/.5、AA S-52-04/05、FL 2.1.2.2 同口径）；database-mgmt L4 37→39（BA 2.1.1.5/.6、AA S-31-05/06、FL 全局行为）；BA/AA/FL 与 PRD/API 边界修订（MongoDB 备份归 cron-backup、Redis/socket 不可备份、还原不做）三文档同改 |
| G1-02 PRD 覆盖 | 通过 | cron-backup：B2(FR-16 两角色)/C1(FR-17 admin)/C2(FR-08/10/13/14 + OUT-12/13/14)；database-mgmt：C2(FR-40 机制型)/B7(FR-41)，两项无角色差异（触发源为 admin 三写点）；「不做」边界齐备 |
| G1-03 API 完整 | 通过 | cron-backup detail/enable/disable 的 req/resp/错误码(CB_001/004)/权限/CSRF 齐；database-mgmt §4.9/§4.10 OHS 签名+编排+失败语义齐、DBM_030 定义完整；变更类型如实标 interface_added/table_changed(field_added)/rule_changed/rule_added（list/run/detail 响应字段增以 rule_changed 承载，additive 说明在案） |
| G1-04 交互覆盖 | 通过 | cron-backup 列表/编辑抽屉(detail 回填)/详情只读抽屉/状态列开关+停用 NPopconfirm；database-mgmt 凭据弹窗成功提示/高级入口 credentialStale 短暂提示；两份 readonly 负空间显式 |
| G1-05 api↔PageSpec 字段 | 通过 | cron-backup detail 响应 sourceItems/targetConfig/enabled/nextFireAt/lastRun ↔ 编辑回填规则(admin 5.3)与只读抽屉(ro 第6节)；list +enabled/sourceSummary[].engine ↔ 状态列/源 Tag；database-mgmt credentialStale ↔ admin 6.8 步骤7 |
| G1-06 状态定义 | 通过 | backup_run 状态机不变；enabled 明确辨析为「调度参与标记非状态机」(prd 第六部分/api 4.1.2)；database-mgmt 通知/临时密码文件/cred_updated_at 三项辨析为非状态机(prd 第六部分 +3 行) |
| G1-07 枚举统一 | 通过 | 见 M3/S8；零新增枚举，cron-backup 新引用 db_engine（database-mgmt 定稿） |
| G1-08 路径规范 | 通过 | 见 M2（62 路径全三段式） |
| G1-09 changelog | 通过 | 14/14 有本轮变更行；database-mgmt api 6.1 v2.5/v2.6/v2.7 三行齐 |
| G1-10 INDEX | 通过 | INDEX 两模块 requirement/api/interaction 三行版本号与文档头逐一相同（cron-backup BA/AA/FL/prd v1.1·api v2.1·PageSpec v1.1/v1.1；database-mgmt BA/AA/FL v1.3·prd v1.4·api v2.7·PageSpec v1.7/v1.7）；gate1 行仍为历轮记录、backend/frontend 为 partial（待本次写回/代码阶段，符合 Gate 1 时序） |
| G1-11 跨阶段一致 | 通过 | domain-model v1.30：backup_job +启用标记(迁移021)、db_instance 备份源引用行 +BackupInstanceGateway 四方法、db_instance 工具凭据行 +CredentialsUpdatedAt/OnInstanceCredentialsChanged/cred_synced_at 比对，与 api 一致；PageSpec Action↔api 见 S7 |

CH 条目取舍：引擎 CH 系列为演示栈（MQ/TransactionTemplate/VARCHAR(32) 主键/标签池/审批回调/operList/dict-batch 等）编写，与 go-vue3 及本两模块（无 MQ、无审批、SQLite 自增主键沿既有、字典走前端常量已声明偏差）不适用，未逐条列；适用的 GL-009/010/011、GL-021/022、CT-001~005/007 已由 M2/M3/S7/S8 覆盖。

## 3. 裁决符合性（D0 §1.2/§1.3/§3/§4/§8）

| 裁决 | 落点 | 结论 |
|------|------|------|
| B2 detail 读接口两角色、沿 list 权限、编辑抽屉按 detail 回填 | api D-15/4.1.4 detail；prd FR-16；admin PageSpec 5.3 回填规则、ro 第6节只读抽屉 | 一致 |
| C1 启停：停用不参与调度、手动运行仍可用 | api D-13/D-16/I-11；prd FR-17/D2 口径-6；BA 2.2.1.5；AA S-52-05；PageSpec 4.2.2/4.2.3 | 一致 |
| C1 迁移 021 backup_job.enabled（ADD COLUMN，存量启用） | api 5.3 + U1~U5；domain-model:319；INDEX api 行 | 一致（§4 终表 021 cron-backup） |
| C2 mongodump 归档到面板备份目录、单归档、纳入历史与下载、还原不做 | api D-10/D-17、prd FR-10/OUT-1、PageSpec 第6节产物清单+还原提示 | 一致 |
| §8.1 socket 方式 MongoDB 不支持备份 | api D-18/DBM_030、prd 待对齐-10 | 设计方向一致；**仍标「待裁决」为过时词（W-03）** |
| §8.1 mongodump 临时密码文件、需 database tools ≥100.3 | api D-17、database-mgmt §4.10/D-28、prd FR-10/N2 | 一致 |
| §8.1 Redis 密码变更也发通知 | database-mgmt D-29/4.1.4 redis-password、prd FR-19 | 一致 |
| C2 配置键 cron.mongodump_bin（默认 mongodump）+ cron.journalctl_bin 跨模块共用登记 | api-cron-backup 3.4 + v2.1 3.2；api-panel-core 3.4 登记表(mongodump_bin)；api-service-mgmt D-10(journalctl_bin 复用不另设键) | 一致（code 取证 cron.journalctl_bin 为既有键 config.go:82/默认 journalctl/env DOUGONG_JOURNALCTL_BIN） |
| B7/D-29③ 每次成功写入推进 cred_updated_at；四写点=三 HTTP+bootstrap 首次；DBM_019/探测/rescan/remove 不推进 | database-mgmt §4.9「对提供方的依赖」(a) | 一致（code 取证 HEAD：UpdateCredentials/UpdateTargetAndCredentials 每次写 now；调用点 instance.go:190/194、mysql.go:94〔root+redis 共用 changePassword〕、bootstrap.go:332 共四处） |
| B7 读取顺序先 CredentialsUpdatedAt 再凭据 | database-mgmt §4.9(b)/D-29；db-tools D-28③ | 一致 |
| §3 主会话裁定：通知契约统一（RegisterCredentialChangeSubscriber / OnInstanceCredentialsChanged(ctx,instanceID int64) error / ReadyInfo.CredentialsUpdatedAt / 废弃 mongoCredDigest） | database-mgmt §4.9 块 == db-tools 块（字节一致）；domain-model 已去 mongoCredDigest | 一致 |
| §4 错误码只在所辖号段接力；DBM_030 本模块定义 | database-mgmt 3.4；cron-backup 零新增（消费侧以 CB_001 保存期拒绝、执行期透传 DBM 原因） | 一致 |
| §4 子模块编码批4 既有模块内递增、S-78~S-81 未用 | AA 编码衔接说明 | 一致 |
| §8.3 已知缺陷：无 crontab 时 /cron/job/list 返回内部错误，设计应写明目标响应 | api 4.3.4 / PageSpec admin 第2节 | **设计未写明（W-05）** |

## 4. 跨模块契约核对（本侧）

| # | 契约 | 本侧 ↔ 对侧 | 结论 |
|---|------|-------------|------|
| 1 | database-mgmt 提供 CredentialChangeNotifier → db-tools 订阅 | api-database-mgmt §4.9/§5.1/D-29/D-30 ↔ api-db-tools D-28/4.1.5：通知契约代码块**字节级完全一致**（983B/sha 0727f12d）；接口名、`OnInstanceCredentialsChanged(ctx,instanceID int64) error` 签名、ReadyInfo.CredentialsUpdatedAt、调用时序（提交后/响应前/同步/不重试/30s 上限）、失败语义逐项一致 | 一致（db-tools 侧由另一复核者主查） |
| 2 | database-mgmt 提供 BackupInstanceGateway → cron-backup 消费 | api-database-mgmt §4.10/D-28 ↔ api-cron-backup D-17/3.2/5.1：方法名(InstanceArchive/DumpStream/DatabaseNames/MongoDumpTarget)、MongoDumpTarget 字段{Engine,Host,Port,Username,AuthDatabase:"admin",InstanceName,PasswordFile,Release}、InstanceArchiveInfo{Found,Engine,ConnMode,InstanceName}、mongodump 命令行(--host/--port/--username/--authenticationDatabase/--config/[--db]/--archive/--gzip)、socket→DBM_030、保存期 CB_001 预拒 逐项一致 | 一致 |
| 3 | cron-backup 消费 env-mgmt mongodb-database-tools 边界 | prd-env-mgmt OUT-14(:258/:338「安装与版本管理不做、缺失则失败提示」) ↔ cron-backup prd OUT-14/api 1.2⑨/D-17/N2「部署侧、缺失/过旧如实失败并提示」：失败语义一致 | 一致（cron-backup AA附录B 误写「环境管理/部署侧」，见 I-01） |
| 4 | database-mgmt PageSpec 消费 db-tools tool/list credentialStale | admin PageSpec 6.8 步骤7 ↔ api-db-tools tool/list DTO(:329)/D-28⑦：数据来源(GET /dbtool/tool/list 条目 credentialStale)、触发条件(===true；未装=null、phpmyadmin 恒 null、mongo_express 比对不一致=true)、字段(boolean\|null)一致；entryPathStale 明示不在本模块呈现 | 一致 |
| 5 | cron-backup ↔ service-mgmt 共用 cron.journalctl_bin | api-cron-backup v2.1 3.2/3.4 ↔ api-service-mgmt D-10(:85/:155「复用 cron.journalctl_bin，不另设键」) | 一致（api-panel-core 3.4 登记表列 mongodump_bin 未列 journalctl_bin——后者为既有键、权威定义在 cron-backup，见 I-05） |

**入口可达性**（新增按钮/弹窗逐个走「触发→弹窗→Action→端点」）：
- cron-backup 状态列开关（受控 `:value=row.enabled`）：开→直接 backupJobEnable（1 写）；关→NPopconfirm 确认→backupJobDisable（1 写），确认按钮只触发该 1 个写请求、不自带其他执行；取消不发请求。
- cron-backup 编辑抽屉：编辑→backupJobDetail(GET 读)→保存→backupJobUpdate(1 写，不含 enabled)；readonly 详情抽屉→backupJobDetail(GET 读)，无任何写按钮。
- database-mgmt 高级入口 credentialStale 提示：点击→dbtoolList(GET 懒加载)→若 true 出 message.info(无请求)→dbtoolOpen(POST，1 写)；提示非阻断、不自带执行；无独立「同步」按钮（同步在打开时后端完成）。
- 一次点击均只触发一个写请求；无确认按钮自带执行；多 Tab 页（/cron、/cron/backup）状态列开关按行 keyed，无共用组件缺区分问题。

**PageSpec 第 8 节抽查**（FX-001~141 全文未随 payload 发布，替代做法）：cron-backup admin 行 14/15/16/17/18、readonly 行 8；database-mgmt admin 行 14/15、readonly 行 9/10。逐行到所引章节核对：S7 18/18 与 44/44、启停链路、编辑回填链路、可备份引擎门槛+MongoDB、登录信息变更联动、credentialStale 提示、readonly 负空间——声明均属实。

## 5. 发现清单

| 编号 | 级别 | 文件 + 位置 | 问题 | 证据 | 建议修法 |
|------|------|-------------|------|------|----------|
| W-01 | WARN | cron-backup admin/readonly PageSpec:9；database-mgmt admin:9/readonly:9；cron-backup api:8；database-mgmt api:8/prd:8 | M1b 指针过时：唯一数据源仍指 api-cron-backup v2.0（现 v2.1）、api-database-mgmt v2.6（现 v2.7）、api-db-tools v1.8（现 v1.9）；输入行 domain-model v1.14/v1.23（现 v1.30）、prd-database-mgmt v1.3（现 v1.4） | cbd_mech.py M1b；api v2.1/v2.7 为收尾跨模块登记/义务定稿增量，PageSpec 未跟随升版 | 4 处唯一数据源改 v2.1/v2.7；输入行历史锚点可保留但宜注「现 v1.30」 |
| W-02 | WARN | cron-backup api:8、aa:22、prd:263 | 过时状态词「(domain-model backup_job 行『无启停开关 OUT』)聚合文档待同步项」 | domain-model v1.30:319 已含「启用标记(enabled，迁移021)」，同步已完成 | 删「聚合文档待同步项」字样，改「已同步 domain-model v1.30」 |
| W-03 | WARN | cron-backup prd:248(待对齐-10)、api:46(D-18)；database-mgmt prd:386(待对齐-12)、api:22(1.2⑧)/:56(D-28)/:241(DBM_030) | socket 方式 MongoDB 备份标「待裁决/待主会话裁决」 | D0 §8.1 已记用户接受「socket 方式的 MongoDB 实例不支持备份」（§3 Q15 全部接受）；设计方向与裁决一致，仅状态词过时 | 状态列改「已裁决（D0 §8.1：不支持）」 |
| W-04 | WARN | database-mgmt aa:666(附录B db-tools 行)、api:57(D-29)/82(1.5)/680(义务表头) | 「db-tools 侧订阅/重写/惰性校正归其自身设计，跨模块待同步项，本轮不代改」 | api-db-tools v1.8/v1.9 D-28 已登记消费侧（订阅实现、cred_synced_at、惰性校正）；HEAD 无该行=本轮新增 | 改「db-tools 消费侧已在 api-db-tools v1.9 D-28 登记」 |
| W-05 | WARN（需主会话裁定） | cron-backup api 4.3.4(:357)、admin PageSpec 第2节(:53)/4.1.2(:125) | 已知缺陷（D0 §8.3，归 v0.7 代码阶段）：主机无 crontab 时 /cron/job/list 返回 INTERNAL；设计未写明目标响应，PageSpec 反假设「cron/备份服务恒在」、无引导态，仅有「root crontab 无任务」空态 | code 取证 cronx/gateway.go:33 Available()→lookupErr 未映射业务码；api 无 CB_ 通道不可用码；任务消息明示目标=空列表 | 在 api 4.3.4 + 3.4 写明 crontab 不可用时的目标响应（空列表，或新增 CB_0xx 通道码 + PageSpec 引导态），并订正 PageSpec「服务恒在」表述；判 WARN 因属代码阶段缺陷修复且预期行为已知，若主会话认为设计须先落目标则升 FAIL |
| I-01 | INFO | cron-backup aa:361(附录B OUT 表) | 「mongodump 安装与版本管理｜环境管理/部署侧」——env-mgmt OUT-14 明确不管 | prd-env-mgmt:258/:338；cron-backup prd OUT-14/api 1.2⑨ 均写「部署侧」 | AA 行删「环境管理/」，与 prd/api 统一为「部署侧」 |
| I-02 | INFO | database-mgmt admin PageSpec:454(6.8 步骤7) | credentialStale=true 提示「登录信息已修改」，但该值在「实例未配置登录信息」时也为 true（api-db-tools D-28⑦） | api-db-tools:329 | 文案改中性「工具保存的登录信息与实例当前不一致，打开时自动同步」 |
| I-03 | INFO | database-mgmt api §4.9(:664 vs :715) | 同节两个 ReadyInfo 定义：v2.4 OHS 签名块 3 字段、通知契约块 4 字段(+CredentialsUpdatedAt) | 字节比对块用 4 字段版（与 db-tools 一致）；3 字段版为旧签名遗留 | OHS 签名块就地补 CredentialsUpdatedAt 或标「以 §4.9 通知契约块为准」 |
| I-04 | INFO | database-mgmt prd:432 | 检查结论代码块标题「v1.3 复检」而文档为 v1.4（功能类型段已写 v1.4 复检） | prd 头 v1.4 | 标题改「v1.4 复检」 |
| I-05 | INFO | api-panel-core 3.4(:220) | 他模块配置键登记表列 cron.mongodump_bin，未列 cron.journalctl_bin | journalctl_bin 为既有键、权威定义在 api-cron-backup 3.4，service-mgmt 复用 | 可择机补登记，本轮无碍 |
| I-06 | INFO | database-mgmt api 6.1(:873)；admin PageSpec §8 行8(:507) | 6.1 变更表有一空行致表分裂、v1.2 行排在 v2.0 后（HEAD 既有）；§8 行8「无 vue3-engine 栈 profile」与头部已订正 go-vue3 不一致 | git show HEAD 比对=历史遗留 | 择机订正，非本轮引入 |
| I-07 | INFO | database-mgmt aa 附录B panel-core 面包屑行 | 「跨模块待同步项」（F5/S-09-01） | HEAD 已存在（v1.2 历史项，非本轮 db-tools 通知契约） | 归 panel-core 同步轮，非本组本轮范围 |
| I-08 | INFO | cron-backup readonly 第6节 vs admin 4.2.3 | readonly 有「备份任务详情只读抽屉」入口，admin 无独立详情入口（仅编辑抽屉回填） | admin PageSpec:154 已声明「只读用户另有详情只读抽屉」 | 角色差异为有意设计，无需改 |

## 6. 判定

**WARN**——FAIL 0 / WARN 5 / INFO 8。两模块本迭代需求点（B2/C1/C2、B7/D-29③）均有落点；接口集合（18/44）、枚举、迁移号 021、错误码 DBM_030、子模块编码 S-52-04/05·S-31-05/06 全部机械一致；CredentialChangeNotifier 通知契约块与 db-tools **字节级相同**，BackupInstanceGateway 方法/字段/命令行/socket→DBM_030 与 cron-backup 逐项吻合，credentialStale 与 env-mgmt mongodump 边界一致，D0 §3/§4/§8 裁决全部落地，入口可达性无「确认按钮自带执行」「一击两写」。5 项 WARN 均为过时指针/状态词（W-01~W-04）与一处已知缺陷的设计目标缺失（W-05，需主会话裁定是否须先补设计），不阻塞进入代码阶段。

## 7. 未覆盖与限制

- FX-001~141 清单全文未随引擎发布，按任务书以 PageSpec 第 8 节抽查替代（抽查行见第 4 节末）。
- BA/AA/FL/PRD 八份以 `git diff HEAD` 改动段落及其直接上下文为主，未通读的历史章节未重审；api 与四份 PageSpec 通读全文。
- 引擎 CH 条目按「适用/不适用」处理，未逐条列示（取舍见第 2 节末）。
- 对侧文档只读相关章节（api-db-tools D-28/4.1.5/tool/list DTO；prd-env-mgmt OUT-14；api-service-mgmt D-10；api-panel-core 3.4），其自身完整性归对应复核者；db-tools 侧契约由另一复核者主查。
- backend 仅只读取证（cronx/gateway.go、dbmgmt/ohs.go·instance_repo.go·mysql.go·redis.go·bootstrap.go、config.go、errcode、migrations 目录）；工作区 backend/frontend 这两模块代码与 HEAD 无内容差异（`git diff --quiet` 确认，M 标记为换行符伪差异），代码阶段尚未落码，符合 Gate 1 时序。
- 未运行 engine-cli check、未跑编译或测试（设计门控，只读）；INDEX.md 仅核 cron-backup、database-mgmt 两块，未核全文件。
