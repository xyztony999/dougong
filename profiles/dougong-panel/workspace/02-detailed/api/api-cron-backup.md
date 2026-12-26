# 斗拱面板 计划任务与备份（cron-backup）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v2.6 |
| 状态 | 稳定 |
| 最后更新 | 2026-12-25（**v2.6 migration 跨模块契约登记（B.2-5，Gate 1 W-05 用户拍板 2026-12-25）**：计划任务接管登记/导入 OHS（`BtCronImporter`；`cron_source` 不扩值）；零新 HTTP 接口 / 零 DDL / 零迁移 / 零错误码 / 零枚举变更；6.1 +v2.6 行；详见文末增量 v2.6）；2026-12-21（**v2.5 B5 文档同步**：S3 兼容目标字段级契约补登（create/update 请求 `targetConfig{endpoint,bucket,region,accessKey,secret}`、detail 回显 `{endpoint,bucket,region,accessKey,secretSet?}`——纠正 v2.4 回填中误列的 `prefix`、`region?`：代码 region 必填、prefix 为每次执行前缀不存 target_config；校验规则与错误字段 targetConfig.* 逐项登记；3.3 补登权限键映射 backup.view / backup.manage / backup.restore）；6.1 +v2.5 行）；2026-12-21（**Gate 1 订正，不升版本**：W-02 RestoreStream 已在 api-database-mgmt.md v2.10 §4.10 / §5.1 做提供方最小登记（1.5 / 3.2 / 4.4.5 / 5.1 / D-25 措辞由「待登记」改为已登记）、W-03 审计动作码已登记 api-account-auth.md v2.9 §3.4 字典、新增 4.2.6「S3 目标代际轮转修复（v0.8.1）」（用户裁定 2026-12-21：归 B1 代码阶段顺带修复，D-27 缺陷登记同步）、W-08① 3.2 存储行三表 / 4.1.1 I-12 括注 +postgres / 1.4·2.1 db_instance 引用范围 +PostgreSQL / 2.3 执行编排补 pg_dump 与 S3 分支、I-08 CB_013 两种 data 形状并存注明；ADR-035 设计默认经用户 2026-12-21 确认）；2026-12-20（v2.4 interface_added / table_added / state_added / rule_added / enum_added：备份自动还原（v0.8.1 B1，ADR-035 设计默认待复核）——新增资源 backup-restore 六接口（GET preview〔admin〕、GET list / detail〔两角色〕、POST execute / rollback / snapshot-delete〔admin+CSRF〕，接口 18→24）；新增聚合根 restore_run（迁移 036，部分唯一索引承载全机单还原）与状态机 running → success / partial / failure；错误码 +CB_010~015；枚举 +restore_run_status / +restore_item_status，backup_target_type +s3 回填（v0.8.0 落码）；配置键 +cron.mongorestore_bin / +cron.psql_bin；审计动作码 +5；backup-run/detail +restorable / restoreCount；S3 目标在依赖处最小回填、完整对齐归 B5；输入 d0-clarification-v081-2026-12-20.md §1.1 第 1 项 / §3 / §4、prd-cron-backup.md v1.3）；2026-12-19（v2.3 rule_added / enum_value_added：PostgreSQL 备份源——database 源引擎门槛扩 postgres（仅 TCP 连接方式；socket 保存即拒）；新增 PgDumpTarget 消费契约（临时密码文件 + PGPASSFILE）与 pg_dump 执行分支（D-20）；配置键 +cron.pg_dump_bin；db_engine 枚举 +postgres；DatabaseNames 扩 postgres）；2026-12-15（v2.2 field_added：计划任务列表与表达式校验增加 description 人话，与既有五段解析同一套语义）；2026-11-30（v2.1 跨模块登记：cron.journalctl_bin 亦供 service-mgmt 服务日志读取通道使用——3.2 依赖行 + 3.4 配置项补登既有键；接口 / 表 / 迁移 / 配置键数量均不变）；2026-12-21（**Gate 1 订正，不升版本，B5 文档同步**：W-08 现况描述旧守卫名 RoleRequired → RequirePerm（权限键见 3.3）（1.4 / 5.1）；6.1 +Gate 1 订正行） |
| 输入 | **prd-cron-backup.md v1.3（v0.8.1 B1 增量：完备性复检通过 G 5/5·T 适用 6/6·N 4/4；备份自动还原 ADR-035）、domain-model.md v1.33（+restore_run 聚合根与恢复前快照值对象）、d0-clarification-v081-2026-12-20.md §1.1 第 1 项 / §3 / §4**；prd-cron-backup.md v1.1（完备性复检通过 G 5/5·T 适用 6/6·N 4/4）、domain-model.md v1.14（backup_job 行原「无启停开关 OUT」备注**已同步**——聚合文档已含启用标记 enabled 列〔迁移 021〕；domain-model 版本指针由主会话全局订正）、d0-clarification-cron-backup.md、d0-clarification-v0.7-iteration-2026-11-30.md（v0.7 迭代 D0 报告，批4 条目 B2/C1/C2）、D1 三文档 v1.1；**v2.1 跨模块输入**：api-service-mgmt.md v1.1（D-10 服务日志读取通道复用配置键 cron.journalctl_bin） |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3；**2026-11-30 订正**——本格原写「无激活技术栈（ACTIVE_STACKS 为空）——按通用 REST/JSON 契约设计」，与 profile 已激活 go-vue3 的现状不符）；认证=HttpOnly Cookie 会话 + CSRF token（R-02，复用 account-auth）；鉴权=RBAC 两角色边界矩阵（ADR-018）；路径沿项目三段式 `/cron/{resource}/{action}`（G1-08）、读 GET / 写 POST；与 api-account-auth.md 同一响应/错误码契约 |

## 1. 模块设计概述

### 1.1 业务背景及目标

计划任务与备份是斗拱面板 M8 里程碑模块：解决「自托管运维者如何接管既有 cron 定时任务并以面板统一治理备份」的问题——计划任务线接管 root crontab（读写唯一域+系统预置位只读，D1 口径-1），提供任务 CRUD、表达式校验预览、cron 执行日志尾部、面板代执行的手动触发；备份线提供 backup_job 定义（源=站点目录+数据库实例/库、目标=本地/rsync、保留份数、调度）、面板内置调度器定时执行与立即执行（与系统 cron 解耦不写 crontab，D1 口径-2）、backup_run 执行历史（running→success/failure，ADR-016）与产物下载、按保留份数轮转清理（R-11）。服务对象：管理员（admin，全部变更/触发/下载）、只读用户（readonly，全部查看，ADR-018）。**v2.0 增量（2026-11-30，v0.7 迭代 D0 报告批4）**：①备份任务增启用/停用（停用不参与调度、仍可立即执行；backup_job 加列，迁移 021）；②新增备份任务详情读接口（两角色，编辑回填的唯一来源）；③备份源扩展至 MongoDB 实例——本模块以 mongodump 归档，连接信息与登录信息由 database-mgmt 进程内读契约提供（还原不在本轮；Redis 实例不作备份源）。**v2.4 增量（2026-12-20，v0.8.1 B1，ADR-035）**：备份自动还原——管理员从一条成功执行记录发起，经预检、手工输入该执行记录编号强确认后，把站点目录与 MySQL/MariaDB/MongoDB/PostgreSQL 产物还原到原位置；还原前对将被覆盖的每个源自动创建恢复前快照，快照保留期（7 天）内可回退；全机同一时刻仅一个还原任务；不做跨服务器还原、定时自动还原、rsync 目标回读、还原到其他路径或实例。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | 计划任务 CRUD/校验预览/日志尾部/手动触发、备份任务 CRUD/**详情/启停（v2.0）**/立即执行/定时调度（仅启用中任务，v2.0）、备份历史/详情/产物下载、保留轮转（R-11）；**数据库源执行按引擎分流（v2.0）：MySQL/MariaDB 取 database-mgmt 导出流；MongoDB 由本模块运行 mongodump 归档**；**备份自动还原（v2.4）：还原预检 / 执行还原 / 回退到还原前 / 删除恢复前快照 / 还原记录查看；数据库源还原按引擎分流（MySQL/MariaDB 取 database-mgmt 导入流，MongoDB / PostgreSQL 由本模块运行 mongorestore / psql）** |
| 本模块不做（接口边界） | ① ~~备份自动还原流程（不做，产物手动下载后自行恢复）~~ → **v2.4 纳入**（ADR-035；**仍不做**：跨服务器还原、定时自动还原、rsync 目标回读、还原到其他路径或实例、整任务一键无确认还原）；② ~~云存储目标 S3/OSS（二期）~~ → **S3 兼容目标已随 v0.8.0 落码（迁移 032；v2.4 依赖处最小回填，v2.5 B5 文档同步完成字段级契约）**；增量/去重备份仍二期（S3 站点目录的代际增量上传除外，v0.8.0 落码）；mongorestore / psql 的安装与版本管理（部署侧，v2.4）；③ 跨服务器 rsync 管理界面（MVP 仅目标地址配置，D-06）；④ ~~备份任务启停开关（二期 OUT-5）~~ → v2.0 纳入（C1）；⑤ cron 服务自身启停（service-mgmt）；⑥ 备份产物日常浏览通道（file-manager，本模块仅按 run 记录下载）；⑦ 站点/数据库实例/库的候选清单接口——复用 site-mgmt `/sites/site/list` 与 database-mgmt `/db/instance/list`、`/db/database/list`（MySQL 族库清单）、`/db/mdb/list`（MongoDB 库清单，v2.0）既有接口（前端表单联动直接消费，本模块不建代理接口）；⑧ cronx/backupx 适配器实现（后端工程，本模块经网关契约消费，3.2）；⑨ v2.0 新增 OUT：Redis 实例备份（RDB/AOF 备份材料未列，不可被选为备份源）、MongoDB 实例登录信息保管与库清单维护（database-mgmt）、mongodump 的安装与版本管理（部署侧） |
| 与存储的关系 | SQLite 单文件（ADR-011）；持久化=backup_job + backup_run + **restore_run（v2.4，迁移 036）** 三表（D0 拍板，DDL 见 5.3；v2.0：backup_job +enabled 列，迁移 021）；cron_job 零任务台账不落库（D2 口径-1，crontab 实况投影） |

### 1.3 设计决策

| # | 决策 | 理由 |
|---|------|------|
| D-01 | cron_job 寻址=**jobKey（crontab 行内容规范串）**：表达式 + `\t` + 命令原文（首行规范化：多空段压缩）；update/delete/trigger 均按 jobKey 寻址，服务端在 job/list 组装、前端作**不透明引用**透传回——不使用行号（crontab 行号随面板外编辑漂移、跨请求不稳定） | 内容寻址跨读取稳定（同一任务面板外未动即同 key）；编辑语义=删旧行+写新行（jobKey 随内容变更，如实）。**关闭 prd-cron-backup.md 待对齐-1（标识形态部分）** |
| D-02 | 面板标记注释语法=任务行**紧邻上一行**两条注释：`# dugong: managed`（来源标注载体，存在⇔cron_source=panel）+ `# dugong: remark: <备注文本>`（备注载体，无则仅 managed 行）；面板创建/编辑时自动维护两条注释与任务行的邻接；标记缺失（面板外被删）⇔cron_source=existing（如实呈现，任务仍可管理）；列表排序=crontab 文件行序如实呈现（不重排） | 零任务台账下标注与备注的唯一自持载体=crontab 自身（D2 口径-1 落地形态）；面板外删除标记即自然降级为 existing（实况是唯一事实源）。**关闭 prd 待对齐-1（注释语法+排序部分）** |
| D-03 | 表达式语法=**标准五段（分 时 日 月 周）**，支持 `*` `,` `-` `/步进`；`@yearly/@monthly/@weekly/@daily/@hourly` 标准宏**仅在输入侧接受、写入时归一化为等价五段**（crontab 存五段，与系统语义一致）；校验接口 **POST**（表达式串常含特殊字符且预览为计算服务，不以查询串承载）；预览未来 **5** 次执行时间（编译期常量） | 取值域收敛到系统 cron 原生子集（R-14）；宏归一化避免双写方言。**关闭 prd 待对齐-3** |
| D-04 | cron 执行日志尾部=**GET /cron/log/tail?lines=**：lines 档位 `[50,100,200,500,1000]`、默认 200；来源按可用性适配（journalctl -u cron → /var/log/syslog → /var/log/cron，cronx 适配器内部判定）；响应为纯文本片段（非 JSON 数组——日志本质为行流） | 档位防失控拉取；发行版差异收归适配器。**关闭 prd 待对齐-4** |
| D-05 | 手动触发=**同步等待语义**：请求仅携带 jobKey（I-08，命令原文取自 crontab 不经请求）、以面板运行用户身份 shell 语义代执行、**超时 120s**（编译期常量）进程组终止；stdout+stderr 合并回传、**尾部截断 64KB**（超限保留尾部+头部省略标记）；响应 data=`{exitCode, output, timedOut, durationMs}`——命令执行失败/超时为**业务结果非请求错误**（200+code=0，审计记 failure 结果）；同任务并发代执行不互斥（与系统 cron 并发语义一致，D2 口径-4 仅约束备份执行） | cron 任务通常短时（分钟级调度任务），同步反馈最直接；R-08 边界口径落为接口形态。**关闭 prd 待对齐-5** |
| D-06 | rsync 目标=**MVP 仅 ssh 免密**（密钥/agent 由运行环境提供）：target_config 只含 `host/user/port/path`，面板**不存储任何 rsync 凭据**（密码/密钥模式二期随 rsync 管理界面）；本地目标=面板数据目录外任意绝对路径（服务端校验非面板自身数据目录——防备份递归覆盖自身 SQLite，R-14） | 材料未定义 rsync 认证形态，MVP 收敛为零凭据通道（最简且零泄露面）；数据库建连凭据复用 database-mgmt 已存密文（经其网关，不入本域）。**关闭 prd 待对齐-6** |
| D-07 | 立即执行=**异步提交语义**：POST /cron/backup-job/run 校验（存在+执行互斥）→ 创建 backup_run(running) → **立即返回 runId**；执行由 BackupExecutor 后台进行（备份 GB 级产物分钟级时长，不受 HTTP 超时约束）；进度经 GET /cron/backup-run/detail 轮询（D4 定轮询节奏） | 同步等待 GB 级备份必然超时；run 即进度载体（running 态+detail）。**关闭 prd 待对齐-5（备份侧语义）** |
| D-08 | 执行互斥=**DB 级保证**：`CREATE UNIQUE INDEX idx_run_running ON backup_run(job_id) WHERE status='running'`（SQLite 部分索引）——并发提交时后到者违反唯一约束→手动侧 CB_006、调度侧跳过该周期（D2 口径-4）；面板重启遗留孤儿 running=启动恢复编排置 failure（error=面板重启中断，2.3） | 互斥从应用检查升级为存储约束（竞态不可能）；孤儿 run 不清理将永久堵塞该任务 |
| D-09 | 轮转清理=**与终态回写同一 SQLite 事务**：执行成功→（UPDATE run 终态 + DELETE 轮转记录集 + audit backup_rotated）原子提交；轮转 SQL 语义=按 job_id 取最近 N 条 success（N=retention_count）为保留集，**删除 id < 保留集最小 id 的全部记录**（含更早 success 与更早 failure，D2 口径-5）；产物文件删除在事务提交后执行——删除失败则记录保留（下次轮转重试收敛）、记面板运行日志，不阻塞新执行；清理动作记 **system 审计 backup_rotated**（{deletedRuns}，对齐 account-auth audit_purged 先例：删除真实数据须留痕） | 记录↔产物一致性以记录侧事务为准（产物侧最终一致）；R-11 轮转语义一次落定。**关闭 prd 待对齐-7** |
| D-10 | 产物目录=**`{目标根}/{job 名}/{yyyyMMdd-HHmmss}/`**，内含 `manifest.json`（{jobId, jobName, sources[], startedAt, finishedAt, files:[{name,size}]}）+ 每源一份产物文件（站点目录项→`site-{序号}.tar.gz`；数据库项→`db-{实例名}-{库名}.sql.gz`；**v2.0：MongoDB 实例项→`mongo-{实例名}-{库名}.archive.gz`〔指定库〕/ `mongo-{实例名}.archive.gz`〔整实例单归档〕**）；artifact_path 记录目录定位（local=绝对路径 / rsync=远端路径）；download 按 `{runId, file}` 下载 manifest 内单文件（流式，file-manager D-16 流式响应账同判：校验全过才开流）；下载文件名=manifest 内原名；**v2.0：manifest sources[] 每项 +engine 字段（mysql/mariadb/mongodb；存量 manifest 无此字段时读为 null）** | 多源任务产物为文件集非单文件，manifest 为自描述清单（恢复时的核对依据）；D0 建议方向落地。**关闭 prd 待对齐-8（命名/清单/文件名部分）** |
| D-11 | 历史查询=**筛选 `{jobId?, status?, trigger?, from?, to?}` + 公共分页 `{page, pageSize}`**，按 id 倒序；job/list 的「最近执行结论」=**读时子查询派生**（每 job 取最新 run 摘要，不落 last_run 冗余列——account-auth D-03 计算态同构，避免双写漂移）；run 不存耗时列（finished_at-started_at 派生） | 任务量级个位数、run 总量有界（Σ保留份数），子查询零成本。**关闭 prd 待对齐-8（筛选/分页部分）** |
| D-12 | run 对 job=**弱引用+快照**：job_id 不设 FK（任务删除后历史留存，FR-09/D2 判定）+ `job_name` 冗余快照列（任务删除/改名后历史仍可读——account-auth D-06 actor_name 同构）；历史列表的 jobId 筛选对已删任务仍有效（按快照归组呈现） | 独立执行事实（ADR-016）不以任务存亡为转移 |
| D-13 | 调度器=**进程内分钟级 tick**：每分钟检查全部**启用中** job 的 schedule_cron 到期（判定误差 <1min，编译期常量；**v2.0：enabled=false 的 job 不解析、不推算下次触发点**；重新启用时自当时刻重算下次触发——沿「错过不补跑」）；面板重启后重算各任务下次触发点，**错过的调度点跳过不补跑、不落任何跳过记录**（D2 口径-3；面板运行日志可见）；到期触发与立即执行共用同一 BackupExecutor 通道 | 分钟级即 cron 语义精度上限；跳过不留痕=run 只记实际发生的执行（无事实不虚构）。**关闭 prd 待对齐-9** |
| D-14 | 混合模式（MIXED）声明：全部对象实际为自管（数据源=本机 crontab 实况与面板自有任务/记录，无外部同步源，R-09），不设 manage_mode 字段，权限管控按角色区分 | 分册 Step 2 默认混合模式；本模块无托管侧（service-mgmt D-07/firewall D-10 同构） |
| D-15 | **备份任务详情读接口=编辑回填的唯一来源（v2.0，D0 报告 B2）**：`GET /cron/backup-job/detail?jobId=` 返回任务完整定义（sourceItems/targetConfig 结构化值 + enabled + 读时派生 nextFireAt/lastRun + createdAt/updatedAt）；list 仍只回概要（sourceSummary[{type, ref, engine}]/targetBrief），**list 响应中实现曾超集透传的 path/instanceId/database 不入契约**——前端回填一律走 detail，D4 编辑抽屉改为按 detail 回填并移除「整体替换」提示；两角色可读（沿 list 权限，ADR-018）；update 请求体不变（不含 enabled，启停经独立动作 D-16） | 现状只有 list（backend/internal/api/cronback/routes.go:41-62），编辑须整体重选源与目标（frontend BackupJobDrawer.vue 已声明偏差）；详情为只读派生接口、零写副作用；结构化定义仅在 detail 下发，清单载荷不膨胀 |
| D-16 | **启用/停用=调度参与标记（v2.0，D0 报告 C1）**：backup_job.enabled 布尔列（SQLite 0/1；迁移 **021_cron_backup_job_enabled.sql**：`ALTER TABLE backup_job ADD COLUMN enabled INTEGER NOT NULL DEFAULT 1`——存量任务一律启用，升级前后调度行为一致）；两个独立动作 `POST /cron/backup-job/enable`、`/disable`（沿 site-mgmt `/sites/site/enable\|disable`、service-mgmt `/services/unit/enable\|disable` 两动作先例；幂等——标记已一致=无操作成功、不写库不写审计）；调度 tick 仅对 enabled=true 的 job 判定到期；停用 job 的 nextFireAt=null；立即执行（run）对停用 job 同样可用；update 不触碰 enabled；在途执行不受影响；**非状态机**（无终态、可逆、不驱动其他对象——prd 第六部分辨析） | 布尔而非枚举：沿公共枚举池「布尔表示 API true/false、存储 0/1」约定，零新增枚举；DEFAULT 1 保证带数据升级零行为变化（ADD COLUMN 型，无表重建，自增序号不受影响） |
| D-17 | **MongoDB 备份执行边界（v2.0，D0 报告 C2）**：database-mgmt 提供进程内读契约 **BackupInstanceGateway**（api-database-mgmt.md §4.10）：InstanceArchive（实例档案：存在性/引擎/连接方式/显示名）、DumpStream·DatabaseNames（MySQL 族导出流与库清单）、**MongoDumpTarget（MongoDB 连接信息 + 登录信息）**；本模块 backupx 负责 mongodump 执行与产物管理。MongoDumpTarget 返回 `{Engine, Host, Port, Username, AuthDatabase:"admin", InstanceName, PasswordFile, Release}`——**登录密码由 database-mgmt 写入 0600 临时密码文件（mongodump `--config` 可读的 password 项）并以文件路径提供，明文不出 database-mgmt 进程内边界**（与 DumpStream「凭据不出域」同精神；区别于 db-tools ToolCredentialGateway 返回明文——工具侧须把凭据拼进 URL/env）；本模块以参数数组运行 `mongodump --host H --port P --username U --authenticationDatabase admin --config <PasswordFile> [--db D] --archive <产物路径> --gzip`，进程退出（含失败）后调用 Release 删除临时文件。产物：指定库项→`mongo-{实例名}-{库名}.archive.gz`，整实例项→单归档 `mongo-{实例名}.archive.gz`（不逐库展开）；任一源失败→整体 failure（I-04 不变）；失败原因可辨：未找到 mongodump / 版本过旧（不支持 --config，需 database tools 100.3 及以上）/ 实例未就绪（database-mgmt 返回原因）/ mongodump stderr 首行；mongodump 二进制经配置键 `cron.mongodump_bin` 解析（默认 "mongodump"，exec.LookPath） | mongodump 为外部命令，须在调用侧进程运行；`--config` 使密码不进 argv（ps 不可见——G-03「密码不进 argv」同纪律，MYSQL_PWD env 先例的 Mongo 等价物）；临时文件形态把「谁能看到明文」收敛到 database-mgmt 一处；mongodb-org 元包通常随带 database-tools，缺失如实失败、不自动安装（R-09 零外呼） |
| D-18 | **可备份引擎门槛（v2.0，D0 报告 C2；v2.3 扩 PostgreSQL）**：create/update 的 database 项保存时经 InstanceArchive 校验——实例不存在→CB_001（既有）；engine=redis→CB_001「Redis 实例不支持作为备份源」；engine=mongodb 且 connMode=socket→CB_001「socket 连接方式的 MongoDB 实例暂不支持备份，请改用 TCP 连接方式的实例档案」；**v2.3：engine=postgres 且 connMode=tcp→放行；connMode=socket→CB_001「socket 连接方式的 PostgreSQL 实例暂不支持备份，请改用 TCP 连接方式的实例档案」**；mysql/mariadb、mongodb（TCP）与 postgres（TCP）放行。**现状差异如实登记**：此前抽屉实例下拉不区分引擎（BackupJobDrawer.vue loadLinkage 列出全部实例），Redis/MongoDB 实例可保存但执行必败（DumpStream/DatabaseNames 经 governTargetByID(familyMySQL) 前置拒绝）；本决策把失败前移到保存时并放开 MongoDB。**socket 方式 MongoDB 备份已裁决不支持**（D0 §8.1，2026-11-30 用户接受；prd 待对齐-10 已回填）；**v2.3：PostgreSQL 仅支持 TCP 连接方式实例**（socket+peer 认证无法经 pg_dump 用已存凭据连接，沿 MongoDB socket 同口径） | 「不信任前端」+ 失败尽早暴露（R-14）；整实例 Mongo 项不逐库展开：mongodump 原生整库归档语义，免一次库清单往返 |
| D-19 | **表达式人话（v2.2）**：合法五段（含已归一化的标准宏）由与校验、预览同一套 ParseCronExpr 生成一句中文 `description`。全集段（分钟 0–59、小时 0–23、日 1–31、月 1–12、周 0–6）视同 `*`。句式：五段皆不限制→「每分钟」；仅 `*/n` 分钟且其余不限制→「每 n 分钟」；单个分钟 + 小时不限制→「每小时的第 m 分」；单个分钟 + 若干整点→「每天 H1、H2 点 m 分」，周受限且日不限制时「每天」换成「每周一、周四」，日受限且周不限制时换成「每月 D1、D2 日」，日与周同时受限时写成「每月 D 日，或周 X（命中任一天即执行）」；月受限时句首加月份。其余步进/区间回退为「分钟 …；小时 …」省略不限制的段。解析失败时 description 为空串，不另造错误码。周名 0 与 7 都是周日，列出时 7 归入周日且不重复。六段及以上不在本语法内，description 为空，原表达式照常展示 | 列表与预览共用一句人话，避免前后端各写一套 crontab 翻译；选择器只生成五段，仍走既有校验 |
| D-20 | **PostgreSQL 备份执行边界（v2.3；输入 d0-clarification-v080-r2-2026-12-19.md §2）**：database-mgmt 的 BackupInstanceGateway 扩 PostgreSQL 分支——InstanceArchive 已能返回 engine=postgres（v0.8 实例档案）；**DatabaseNames** 扩 postgres 也可用（过滤系统库 postgres / template0 / template1，按名字典序）；**新增 PgDumpTarget(instanceID)** → `{Engine:"postgres", Host, Port, Username, InstanceName, PasswordFile, Release}`（沿 MongoDumpTarget 形态：登录信息由 database-mgmt 解密后写 0600 临时密码文件，pg_dump 经环境变量 `PGPASSFILE` 读取，明文不出其域；文件内容按 libpq 格式 `host:port:*:user:password`）；本模块 backupx 以参数数组运行 `pg_dump --no-password --host=127.0.0.1 --port=P --username=U --dbname=D --no-owner --no-privileges`（-Fp 纯 SQL），stdout 压缩落 `db-{实例名}-{库名}.sql.gz`（与 MySQL 族产物命名同构；整实例项按 DatabaseNames 逐库展开，同 MySQL 族）；进程退出（含失败）后调用 Release；失败原因可辨：未找到 pg_dump / 版本过旧（如需 pg_dump 14 及以上）/ 实例未就绪（database-mgmt 返回原因）/ pg_dump stderr 首行；pg_dump 二进制经配置键 `cron.pg_dump_bin` 解析（默认 "pg_dump"，exec.LookPath） | pg_dump 为外部命令须在调用侧运行；PGPASSFILE 使密码不进 argv 与命令行可见处（临时文件 0600）；与 mongodump 临时密码文件同一「路径跨边界、内容不跨边界」口径（I-15）；纯 SQL 与 mysqldump 产物同类、人工可读；~~还原不在本轮（prd OUT-1）~~（v2.4 起见 D-25） |
| D-21 | **还原入口与来源限定（v2.4，ADR-035）**：还原从**一条成功执行记录**发起——`GET /cron/backup-restore/preview?runId=` 预检 → `POST /cron/backup-restore/execute {runId, confirmRunId, sources?}` 执行；来源限定 status=success 且 target_type ∈ {local, s3}（rsync 目标不回读——面板不持有 rsync 凭据，D-06），其余→CB_011；**强确认=手工输入该执行记录编号**，与所选记录不一致→CB_012（防误点相邻行；不提供「不再询问」）；可选只还原部分源（sources=源序号数组，缺省全部）；一律还原到原源位置（站点目录原路径、原实例原库——任务定义自备份后被改路径 / 改实例的，以执行记录 sources 快照为准） | 备份产物是「某次执行」的事实，以执行记录为入口最直接；逐源位置取执行时快照，保证还原到备份时的位置；强确认挡误操作（覆盖生产数据的代价高，而快照只保留 7 天） |
| D-22 | **恢复前快照（v2.4）**：执行还原时对将被覆盖的每个源先创建快照，落 `{面板数据目录}/restore-snapshots/{restoreRunId}/{源序号}/`——站点目录=tar.gz 打包当前目录；数据库源=经 database-mgmt 导出流转储（MySQL/MariaDB=DumpStream、PostgreSQL=PgDumpTarget+pg_dump、MongoDB=MongoDumpTarget+mongodump，与备份执行同一通道）；**任一源快照创建失败→该源 status=failure（error 注明阶段 snapshot），目标未被改动**；快照清单与状态（available / deleted / expired）内嵌于 restore_run.sources；自还原记录终结起保留 **7 天**（每日清理，可提前手动删除），期间可回退——回退=以该记录的快照为来源再执行一次还原（新 restore_run，rollback_of 指向原记录；回退不再创建新快照；回退终态为 success 时删除原快照并置 deleted，partial / failure 时保留以便重试）；快照不可用→CB_014 | 覆盖前留退路；快照可用性是无法从外部推导的面板自持事实（restore_run 聚合根判定依据，domain-model v1.33）；保留 7 天为设计默认（待复核） |
| D-23 | **全机单还原=DB 级保证**：`CREATE UNIQUE INDEX idx_restore_running ON restore_run(status) WHERE status='running'`（status='running' 的行至多一条）——并发提交时后到者→CB_013；还原与备份执行**不**互斥（备份只读、还原写），但预检把「同任务有备份进行中」列为提醒项；面板重启遗留的孤儿 running=启动恢复置 failure（2.3） | 多个还原同时写同一站点目录 / 实例会交叉覆盖；互斥从应用检查升级为存储约束（D-08 同构） |
| D-24 | **站点目录还原=同盘暂存 + 改名换入**：产物 tar.gz 解压到目标路径父目录下的暂存目录 `{父目录}/.dougong-restore-{restoreRunId}/`（与目标同一文件系统，保证 rename 原子）→ 校验解压完整性（条目数与归档清单一致）→ 该源快照成功后连续执行 `目标 → {父目录}/.dougong-restore-old-{restoreRunId}` 与 `暂存 → 目标` 两次改名 → 成功后删除旧目录；两次改名之间进程中断由启动恢复善后（旧目录仍在而目标缺失→改回）；**拒绝归档内的绝对路径、上跳路径与符号链接条目**（防逃逸，R-04 精神）；目标路径不存在（站点已删）或不是目录→CB_015；暂存与旧目录在终态后清理 | rename 原子性依赖同一文件系统；先快照再换入保证任一步失败原目录可恢复；拒绝越界条目沿 file-manager 路径白名单纪律 |
| D-25 | **数据库还原分工（v2.4）**：MySQL/MariaDB=经 database-mgmt **RestoreStream** 覆盖导入（新消费契约，**提供方已登记 api-database-mgmt.md v2.10 §4.10 / §5.1——Gate 1 订正 W-02**：以产物 SQL 流为输入、用其已存凭据建连导入，库不存在先建库，字符集沿转储文件；实例忙锁同样覆盖还原任务）；PostgreSQL=**删库重建后导入**（pg_dump 纯 SQL 转储不含清理语句——先终止目标库活动连接、DROP DATABASE、按原属主 CREATE DATABASE，再以 psql 导入，`ON_ERROR_STOP=1`，密码经 PGPASSFILE 临时文件沿 PgDumpTarget）；MongoDB=`mongorestore --archive=<产物> --gzip --drop`（归档内命名空间即原库；连接信息沿 MongoDumpTarget、密码经 --config 临时文件）；逐库产物逐个导入，任一库失败→该源 failure 并写明库名；**只还原到原实例原库**（实例已移除纳管 / 引擎不符→CB_015） | 导入需要已存凭据与建连能力——MySQL 族复用 database-mgmt 域内通道（凭据不出域，D-17 同精神）；pg_dump 纯 SQL 须先清库（转储不含 DROP）；mongorestore --drop 是 MongoDB 官方的覆盖语义；删库重建为设计默认（待复核） |
| D-26 | **还原执行=异步提交**：execute 校验（强确认 / 互斥 / 落点）→ INSERT restore_run(running) → **立即返回 restoreRunId**；RestoreExecutor 后台逐源执行，进度经 `GET /cron/backup-restore/detail` 轮询（逐源 status）；单源执行超时 **6 小时**（编译期常量，超时该源 failure 并中止其子进程）；终态判定（prd FR-20）：全部源 success→success；无一源成功（全部 failure / skipped，含创建后未执行任何源即失败）→failure；其余→partial；**面板重启时在途记录置 failure，已换入的源不自动撤回**（如实呈现；其快照可用时可对该记录发起回退） | GB 级还原为分钟到小时级，不受 HTTP 超时约束（D-07 同构）；重启后无法确认换入是否完成，盲目撤回风险更高 |
| D-27 | **S3 目标回填与产物取回（v0.8.0 落码，v2.4 最小回填，v2.5 B5 字段级对齐）**：backup_target_type 已含 `s3`（迁移 032 表重建扩 CHECK）；**target_config 存储形态 `{endpoint, bucket, region, accessKey, secretEnc}`**（region 必填；不含 prefix——每次执行的 `prefix` 在运行记录 s3 字段中登记）；访问密钥密文 secretEnc（AES-256-GCM，密钥文件 backup-s3.key，面板数据目录 0600）不回显；**写入请求 targetConfig 为 `{endpoint, bucket, region, accessKey, secret}`（secret 明文仅出现在请求体，新建必填、≤256 字符；编辑留空=沿用原密文、无原密文则 CB_001 field=targetConfig.secret）；detail 回显 `{endpoint, bucket, region, accessKey, secretSet?}`（secretSet 仅在已保存密钥时出现为 true；明文与密文均不回显）；list 的 targetBrief = `{bucket} @ {endpoint}`**；校验（CB_001 data.fields，逐项）：endpoint 须为 http/https 且带主机、不带账号密码、不带路径（只到主机）；bucket 3~63 位小写字母/数字/点/短横线且不含 `..`；region 1~64 位 `[A-Za-z0-9_-]`（必填）；accessKey 非空、不含空白、≤128 字符；secret ≤256 字符（v1.3）；用户主动配置传输（R-09 例外语义）。对象布局：每次执行记录一个前缀，数据库产物 `…/db/{文件}`、站点目录仅上传有变化的文件 `…/dir/{源序号}/{相对路径}`、有变化或首代时写完整文件清单 `…/index.json`（s3exec.go:163-239），运行记录登记本次上传的对象键集合。还原取回：目标类型 s3 的执行记录，产物对象由 backupx S3 分支拉回到数据目录 `restore-staging/{restoreRunId}/` 再进入 D-24 / D-25 流程；数据库源产物为单对象直接取回；**站点目录须重建完整清单**——自同任务最早代际起按时间升序应用各代际 index.json 得到目标代际的完整清单，逐文件取回「不晚于目标代际的最近一次上传该文件」的对象；任一对象缺失→预检阻断项（CB_009 语义：产物缺失）。**已知缺陷登记（用户裁定 2026-12-21：归 B1 代码阶段顺带修复，需补回归测试——修复小节见 4.2.6，prd-cron-backup.md OUT-2 / 待复核-3 状态已同步）**：按保留份数轮转时整代删除（store/cronback/run_repo.go:77-85 Rotate 选出 victim → service/cronback/run.go:496-507 cleanupArtifacts → s3exec.go:389-418 deleteS3Run 删除该代全部对象键）会删掉后代际仍在引用的未变化文件，轮转之后 S3 站点目录还原可能因对象缺失而失败——修复方向为轮转前计算保留记录的可达对象集合、只删不可达对象（4.2.6） | S3 为用户自建对象存储、密钥必须密文；代际增量使还原必须重建清单；缺陷如实登记，不在设计里假设数据完整 |

### 1.4 领域对象总览

| 聚合根 | 域内对象/值对象 | 子流程 | 关联领域对象 |
|--------|---------------|--------|-------------|
| backup_job（主数据类） | 备份源清单（1:N 值集合）、备份目标（1:1 值对象）、启用标记（布尔属性，v2.0） | — | db_instance（database-mgmt，源清单 database 项 ID 引用——**全项目首个**，domain-model v1.14 第五部分；v2.0 引用范围限 MySQL/MariaDB 与 MongoDB 实例，**v2.3 扩 PostgreSQL 实例**——Gate 1 订正 W-08 补登） |
| backup_run（业务流程类） | — | — | 经 job 间接引用（job_id 弱引用+job_name 快照，D-12） |
| restore_run（业务流程类，v2.4 新增） | 逐源还原结果（1:N 值集合）、恢复前快照（内嵌值对象，逐源一项；物理载体=面板数据目录 restore-snapshots/） | 恢复前快照过期清理任务（每日调度，domain-model v1.33 第四部分） | 经来源 backup_run 与其 job 间接引用 db_instance（还原导入经 database-mgmt RestoreStream，不新增引用关系） |
| cron_job（通道投影型，无聚合根） | — | — | 无（站点目录项为路径值快照，site 无聚合根 ID） |

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| account-auth | 消费 | OHS：AuditService.Record（R-03，任务 CRUD/启停/触发/下载同事务或紧随写入）；遵奉者：Cookie+CSRF 协议（R-02）+ 只读边界（ADR-018） |
| database-mgmt | 消费（**首个关联领域对象**） | OHS（进程内）**BackupInstanceGateway**（v2.0 正式登记，api-database-mgmt.md §4.10/§5.1）：InstanceArchive（任务保存时实例可备份性校验与显示名解析——v2.0 扩返回连接方式）、DumpStream·DatabaseNames（MySQL 族数据库源导出流与整实例库清单展开——原「DbGateway.DumpDatabase 消费登记」的落地形态，v2.0 补登；**v2.3：DatabaseNames 扩 postgres**）、MongoDumpTarget（MongoDB 连接信息与登录信息——临时密码文件形态，v2.0 新增）、**PgDumpTarget（v2.3 新增：PostgreSQL 连接信息与登录信息——临时密码文件 + PGPASSFILE 形态，D-20）**；实例/库清单经其既有 HTTP 接口由前端联动消费（1.2⑦，v2.0 +`/db/mdb/list`；v2.3 PostgreSQL 库清单走既有 `/db/database/list`）；凭据明文不离开其域（⚠️A18 精神）；**v2.4：+RestoreStream（MySQL/MariaDB 覆盖导入通道——提供方已登记 api-database-mgmt.md v2.10 §4.10 / §5.1，Gate 1 订正 W-02，D-25）；还原侧连接信息复用 PgDumpTarget / MongoDumpTarget / DumpStream（快照转储与 PostgreSQL、MongoDB 导入）** |
| site-mgmt | 消费 | 站点目录候选经其 `/sites/site/list` 前端联动消费（docRoot 字段）；保存后为路径值快照、不持续引用 |
| rsync 远程目标（用户基础设施） | ACL | backupx 适配器推送（R-08 参数数组；用户主动配置，R-09 例外语义，与 ACME 同判）；**不回读**（v2.4：rsync 目标的执行记录不可作为还原来源，D-21） |
| S3 兼容对象存储（用户基础设施；v0.8.0 落码，v2.4 回填） | ACL | backupx 适配器 S3 分支（端点 / 存储桶 / 前缀 / 区域 / 访问密钥，密文 secretEnc、密钥文件 backup-s3.key）；站点目录按代际增量上传；还原时按运行记录与各代际 index.json 取回（D-27）；用户主动配置传输（R-09 例外语义） |
| cron 本机组件 | 数据源与动作通道 | cronx 适配器承载 crontab 读写/日志读取/代执行，经 3.2 网关契约收敛（非外部业务系统，无 ACL 必要） |
| panel-core | 消费其 HTTP 骨架 | 路由挂载 `/cron` |

## 2. 跨聚合根设计

### 2.1 聚合根关系图

```
backup_job 1 ───── * backup_run   （弱引用 job_id + 冗余快照 job_name，D-12；无 FK）
    │ 1:N 备份源清单（值集合）        （任务删除不级联——run 为独立执行事实，ADR-016）
    │ 1:1 备份目标（值对象）
    │ 启用标记 enabled（布尔属性，v2.0——决定是否参与定时调度）
    │ * 消费 db_instance（database-mgmt 聚合根，跨域 ID 引用；限 MySQL/MariaDB、MongoDB 与 PostgreSQL 实例，v2.0/v2.3）
    └─ 定义保留份数 N ──驱动──> run 集合的轮转水位（R-11，跨聚合治理规则）
backup_run 1 ───── 0..* restore_run   （弱引用 run_id + 冗余快照 job_name；来源记录被轮转删除后还原记录保留，D-21）
                     │ 1:N 逐源还原结果（值集合）
                     │ 1:N 恢复前快照（内嵌值对象；物理载体=面板数据目录 restore-snapshots/{restoreRunId}/，D-22）
                     │ 全机至多一条 status=running（部分唯一索引 idx_restore_running，D-23）
                     └─ 回退 = 以快照为来源再执行一次还原（新 restore_run，rollback_of 指向原记录，D-22）
cron_job（无聚合根：crontab 实况投影，零任务台账）
```

### 2.2 跨聚合根不变量

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-01 | 同一 backup_job 至多一条 status=running（执行互斥，D2 口径-4） | 部分唯一索引 idx_run_running（D-08）：手动侧 CB_006、调度侧跳过周期 |
| I-02 | run 终态不可逆：success/failure 一经写入不回改；重新执行=新 run | 存储层无 UPDATE 终态路径（仅 running→终态一次转移） |
| I-03 | job_name 为创建时快照；任务改名/删除不回写历史 | D-12；历史呈现以快照为准 |
| I-04 | status=success ⇔ 该 run 产物清单非空（manifest 落盘完成才转 success；任一源失败→整体 failure，error_message 列明失败源） | 执行编排保证（2.3）；failure 不可下载（CB_008） |
| I-05 | 每 job 的 success 记录数 ≤ retention_count（轮转收敛） | D-09 轮转事务；删除任务后存量记录自然冻结（无新成功即不再轮转） |
| I-06 | backup_job.name 全局唯一 | CB_005 |
| I-07 | schedule_cron 为合法五段表达式（宏已归一化，D-03） | CB_002 |
| I-08 | 手动触发的命令文本取自 crontab 记录、不经请求参数传入（R-08 边界口径） | 接口契约（trigger 仅收 jobKey） |
| I-09 | source_items 非空且每项类型合法（site_dir 项 path 为绝对路径；database 项 instanceId 为正整数、database 为合法库名或缺省） | CB_001 |
| I-10 | target_config 与 target_type 匹配（local 必 path、rsync 必 host+user+path；s3 必 endpoint+bucket+region+accessKey（保存时校验格式）+secretEnc（新建必填／编辑沿用原密文）——v2.5 订正） | CB_001 |
| I-11（v2.0） | enabled=false 的任务不产生 trigger=cron 的 run（调度器不对其判定到期）；trigger=manual 的 run 不受 enabled 约束；启停不改变在途 run | 调度器 tick 过滤（D-13/D-16）；结构保证（run 接口不读 enabled） |
| I-12（v2.0） | source_items 的 database 项仅引用可备份实例：engine ∈ {mysql, mariadb}，或 engine=mongodb 且 conn_mode=tcp，或 engine=postgres 且 conn_mode=tcp（v2.3） | 保存时 InstanceRefChecker 校验（CB_001，D-18）；执行期实例变为不可备份（如引擎/连接方式纠正）→ run.failure 如实记录 |
| I-13（v2.4） | 全机至多一条 status=running 的 restore_run（全机单还原） | 部分唯一索引 idx_restore_running（D-23）：后到者 CB_013；启动恢复解除孤儿占用 |
| I-14（v2.4） | restore_run 终态不可逆：success / partial / failure 一经写入不回改；回退=新记录（rollback_of 指向原记录） | 存储层无 UPDATE 终态路径（仅 running→终态一次转移） |
| I-15（v2.4） | 还原来源限 status=success 且 target_type ∈ {local, s3} 的 backup_run；逐源只能还原到原源位置（路径 / 实例 / 库以执行记录 sources 快照为准） | 预检阻断项；execute 阶段 CB_011（来源不可还原）/ CB_015（落点不可用） |
| I-16（v2.4） | 任一源恢复前快照创建失败⇒该源 status=failure（阶段 snapshot）且目标未被改动；回退仅对快照状态为 available 的源执行 | 还原编排保证（2.3，先快照后覆盖）；rollback 前校验 CB_014 |

### 2.3 跨聚合根编排

| 编排 | 触发 | 步骤 |
|------|------|------|
| 执行编排（定时/立即共用） | 调度 tick 到期（D-13，仅启用中任务）/ POST run（D-07，启用与停用任务均可） | 互斥检查（I-01）→ INSERT run(running, trigger) → BackupExecutor 逐源执行（site_dir=tar 打包 / database 项按引擎分流：mysql·mariadb=DbGateway 导出流逐库 gzip、mongodb=取 MongoDumpTarget → mongodump 参数数组归档 → Release 删除临时密码文件、**postgres=取 PgDumpTarget → pg_dump 逐库导出 → stdout 压缩落产物 → Release（v2.3，D-20）——Gate 1 订正 W-08 补登**，R-08）→ 产物写目标（本地 / rsync / **S3——站点目录按代际增量上传、数据库产物整对象上传（v0.8.0 落码，D-27）——Gate 1 订正 W-08 补登**）+ manifest（sources[] 含 engine）→ 同事务（终态回写 + 轮转 DELETE + audit backup_rotated〔成功时〕+ audit backup_run_triggered〔手动时〕）→ 产物清理（事务后，失败重试收敛，D-09；**S3 目标的代际轮转修复见 4.2.6**） |
| 启停编排（v2.0） | POST enable / disable | 读 job（CB_004）→ 标记已一致则无操作返回 → UPDATE backup_job SET enabled=?, updated_at=? → 审计 backup_job_enabled/backup_job_disabled（与写库同事务，R-03）→ 调度器下一 tick 自然按新标记判定（启用任务自当时刻重算下次触发、停用任务不再触发）；在途 run 不受影响 |
| 启动恢复编排 | 面板进程启动 | 扫描 status=running 的孤儿记录（进程已死）→ 置 failure（error=面板重启中断）+ 审计 `backup_run_interrupted`（source=system，detail={count, message}；Gate 1 补登动作码）——否则 I-01 互斥永久堵塞该任务（D-08）；**v2.4：同样扫描 status=running 的孤儿 restore_run → 置 failure（error=面板重启中断；已换入的源不自动撤回，D-26）+ 审计 backup_restore_finished（failure）——否则 I-13 全机互斥永久堵塞；并善后残留的 `.dougong-restore-old-*` / `.dougong-restore-*` 目录（旧目录在而目标缺失→改回；其余残留清理）** |
| 还原编排（v2.4） | POST execute（强确认通过后，D-21） | 互斥检查（I-13）→ INSERT restore_run(running) 并立即返回 restoreRunId（D-26）→ RestoreExecutor 逐源：取回产物（local 直读 / S3 拉回到数据目录 restore-staging/，D-27）→ 创建恢复前快照（D-22；失败→该源 failure，阶段 snapshot）→ 还原（站点目录=同盘暂存解压 + 改名换入，D-24；MySQL/MariaDB=RestoreStream 覆盖导入；PostgreSQL=删库重建后 psql 导入；MongoDB=mongorestore --drop，D-25）→ 逐源结果写入 sources JSON → 全部源完成：全部 success→success / 无一源成功→failure / 其余→partial → 审计 backup_restore_finished（与终态回写同事务，detail 含逐源结果计数） |
| 回退编排（v2.4） | POST rollback（强确认通过后） | 校验原记录存在（CB_010）与快照可用（CB_014）→ 互斥（I-13）→ INSERT 新 restore_run(running, rollback_of=原记录) → 以原记录快照为来源走还原编排同一通道（不创建新快照）→ 终态 success 时删除原快照并置 deleted；审计 backup_restore_rolled_back（发起时）+ backup_restore_finished（终态） |
| 快照清理编排（v2.4） | 每日调度（面板启动时距上次清理超过 24 小时补跑） | 对 finished_at 距今 ≥ 7 天且仍有 available 快照的还原记录：删除快照目录 → sources 内该源快照状态置 expired（SQL #16）→ 审计 backup_snapshots_expired（source=system，detail={count}）；文件删除失败则状态不变、下次重试 |
| 任务删除编排 | POST delete | 删除 backup_job 行（run/产物不级联，FR-09）→ 审计；调度器下一 tick 自然不再触发 |
| 手动触发编排（cron 侧） | POST trigger | jobKey 寻址读 crontab 原文 → JobRunner 代执行（120s 超时，D-05）→ 审计（结果=exitCode/timedOut） |

## 3. 应用/基础设施层设计

### 3.1 接口规范

| 项 | 规范 |
|----|------|
| 路径格式 | `/cron/{resource}/{action}` 三段式；资源：job / log / backup-job / backup-run / backup-restore（v2.4 新增资源） |
| HTTP 方法 | 读=GET，写=POST；validate 为计算服务用 POST（表达式串不以查询串承载，D-03）；download 为 GET 流式（file-manager D-16 流式响应账同判） |
| 响应格式 | `{"code": 0, "message": "ok", "data": {...}}`；分页 data=`{items, total}`（公共约定）；log/tail 为 200+纯文本；download 为 200+文件流（Content-Disposition: attachment） |
| 时间格式 | ISO-8601 UTC（公共约定） |
| 认证/CSRF | HttpOnly Cookie 会话 + `X-CSRF-Token`（POST 必须；GET 豁免）——复用 account-auth 中间件链（AuthRequired → CsrfGuard → RequirePerm（权限键见 3.3）） |
| 用户类型标注 | 每接口标注：admin / admin+readonly（全可看，ADR-018） |

### 3.2 依赖与约束

| 依赖 | 类型 | 约束 |
|------|------|------|
| CronTabGateway | 进程内网关契约（cronx 适配器承载） | crontab 读写投影：List()/Upsert(job)/Delete(jobKey)/ReadRaw()；标记注释维护（D-02）；R-08 参数数组 |
| CronLogSource | 进程内契约（cronx） | Tail(lines)：journalctl → /var/log/syslog → /var/log/cron 适配（D-04）；journalctl 二进制路径取配置键 `cron.journalctl_bin`（默认 "journalctl"）——该键亦供 service-mgmt 的服务日志读取通道（adapter/journalx）使用，见下行 |
| JobRunner | 进程内契约（cronx） | Run(jobKey, timeout)→(exitCode, output, timedOut)：shell 语义代执行、进程组终止（D-05） |
| BackupScheduler | 进程内契约 | 分钟级 tick（D-13）；仅对启用中任务判定到期（v2.0，D-16）；重启重算触发点、跳过不留痕 |
| BackupExecutor | 进程内网关契约（backupx 适配器承载） | tar / mysqldump 流导出 / **MongoDB mongodump 归档（v2.0：参数数组，密码仅经 --config 临时文件，产物 mongo-*.archive.gz）** / rsync 推送全部参数数组（R-08）；manifest 写入（D-10，sources[] 含 engine） |
| BackupInstanceGateway（database-mgmt 提供，api-database-mgmt.md §4.10） | 进程内 OHS | InstanceArchive（实例档案：存在性/引擎/连接方式/显示名——任务保存时可备份性校验 D-18 与源明细显示名/引擎解析；v2.0 扩返回连接方式）；DumpStream·DatabaseNames（MySQL 族数据库源导出流与整实例库清单展开；凭据解密在其域内完成 ⚠️A18）；MongoDumpTarget（MongoDB 连接信息 + 临时密码文件 + Release，v2.0）。原「DbGateway.DumpDatabase（消费登记）」为同一依赖的 v1.0 表述，v2.0 按落地形态补登 |
| AuditService.Record | 进程内 OHS（account-auth） | R-03；SQLite 域内变更同事务、命令/传输类动作紧随写入（D-09 口径）；v2.0：启用/停用与写库同事务 |
| SQLite (modernc.org/sqlite) | 存储 | backup_job / backup_run / **restore_run（v2.4，迁移 036）** 三表（5.3；v2.0：backup_job +enabled 列，迁移 021；**Gate 1 订正 W-08：原「两表」措辞随 v2.4 划改**）；轮转与终态回写同事务（D-09） |
| mongodump 二进制（配置键 cron.mongodump_bin） | 外部命令通道 | exec.LookPath 解析（默认 "mongodump"，可绝对路径）；仅 MongoDB 源执行时调用；缺失/版本过旧按执行失败如实记录（D-17）；本模块不安装、不升级该二进制 |
| pg_dump 二进制（配置键 cron.pg_dump_bin，v2.3） | 外部命令通道 | exec.LookPath 解析（默认 "pg_dump"，可绝对路径）；仅 PostgreSQL 源执行时调用；缺失/版本不适按执行失败如实记录（D-20）；本模块不安装、不升级该二进制 |
| RestoreExecutor（v2.4） | 进程内网关契约（backupx 适配器承载） | 备份还原编排：产物取回（local 直读 / S3 拉回）、恢复前快照创建、站点目录同盘暂存解压与改名换入（D-24）、mongorestore / psql 参数数组执行（R-08）、逐源结果归一；单源超时 6h（D-26） |
| RestoreStream（database-mgmt 提供，v2.4 新增消费契约） | 进程内 OHS | MySQL/MariaDB 覆盖导入：以备份产物 SQL 流为输入、用其已存凭据建连导入，库不存在先建库；凭据解密在其域内完成（⚠️A18 精神）；实例忙锁覆盖还原任务；**已登记 api-database-mgmt.md v2.10 §4.10 / §5.1**（Gate 1 订正 W-02；D-25） |
| mongorestore 二进制（配置键 cron.mongorestore_bin，v2.4） | 外部命令通道 | exec.LookPath 解析（默认 "mongorestore"，可绝对路径）；仅 MongoDB 源还原与快照转储（沿 mongodump）执行时调用；缺失 / 版本不适按该源执行失败如实记录；本模块不安装、不升级该二进制 |
| psql 二进制（配置键 cron.psql_bin，v2.4） | 外部命令通道 | exec.LookPath 解析（默认 "psql"，可绝对路径）；仅 PostgreSQL 源还原时调用；缺失 / 版本不适按该源执行失败如实记录；本模块不安装、不升级该二进制 |
| S3 客户端（backupx S3 分支；v0.8.0 落码，v2.4 回填） | 外部系统通道（ACL） | 对象上传与取回（GET）；连接参数与 secretEnc 解密在 backupx 内完成，密钥文件 backup-s3.key；用户主动配置传输（R-09 例外语义）；还原取回按 D-27 重建清单 |
| journalctl 二进制（配置键 cron.journalctl_bin，既有键） | 外部命令通道（**跨模块共用，v2.1 登记**） | exec.LookPath 解析（默认 "journalctl"，可绝对路径）；本模块 cron 日志尾部读取时调用，缺失或查询失败按 D-04 降级到文件源；**cron.journalctl_bin 亦供 service-mgmt 的服务日志读取通道（adapter/journalx）使用**（api-service-mgmt.md v1.1 D-10：GET /services/unit/logs，main 装配期注入）——同一键、同一默认值与环境变量 DOUGONG_JOURNALCTL_BIN，service-mgmt 不另设键；改配须两个模块一并回归 |

### 3.3 权限模型

角色：admin / readonly（panel_role 固定枚举，池中定稿）；访客不涉及（全接口位于会话后）。

**接口权限矩阵**（24 接口；v2.0 +3；v2.4 +6）：

| 接口 | admin | readonly | CSRF |
|------|-------|----------|------|
| GET /cron/job/list | ✓ | ✓（全可看，含系统预置位分区） | — |
| POST /cron/job/create / update / delete / validate / trigger | ✓ | ✗（AUTH_008） | ✓ |
| GET /cron/log/tail | ✓ | ✓（查看类） | — |
| GET /cron/backup-job/list | ✓ | ✓ | — |
| GET /cron/backup-job/detail（v2.0） | ✓ | ✓（沿 list 权限，ADR-018 全可看） | — |
| POST /cron/backup-job/create / update / delete / run | ✓ | ✗（AUTH_008） | ✓ |
| POST /cron/backup-job/enable / disable（v2.0） | ✓ | ✗（AUTH_008） | ✓ |
| GET /cron/backup-run/list / detail | ✓ | ✓ | — |
| GET /cron/backup-run/download | ✓ | ✗（AUTH_008，ADR-018 禁上传下载） | —（GET 只读） |
| GET /cron/backup-restore/preview（v2.4） | ✓ | ✗（AUTH_008——预检是还原流程的入口，仅管理员） | —（GET 只读，无副作用） |
| POST /cron/backup-restore/execute / rollback / snapshot-delete（v2.4） | ✓ | ✗（AUTH_008） | ✓ |
| GET /cron/backup-restore/list / detail（v2.4） | ✓ | ✓（还原记录为查看类，ADR-018 全可看） | — |

数据权限规则：无行级隔离——readonly 全可看含失败原因与产物路径、任务完整定义（detail）；变更/启停/触发/下载能力即角色边界（ADR-018）；**v2.4：还原记录、逐源结果与快照状态两角色可看；还原预检 / 执行 / 回退 / 快照删除仅管理员**。

**权限键映射（v2.5 补登，对齐 account-auth v2.12 §D 与 B4 落码现况）**：读组 `backup.view`（job/list、log/tail、backup-job/list·detail、backup-run/list·detail、backup-restore/list·detail）；下载与任务写组 `backup.manage`（GET backup-run/download、POST job/*、backup-job/*）；还原敏感组 `backup.restore`（GET backup-restore/preview、POST backup-restore/execute·rollback·snapshot-delete）。内置 admin 全通、readonly 持 `backup.view`（与上表逐项一致）；自定义角色按权限键判定。敏感面：rsync target_config 无凭据字段（D-06）；MongoDB 登录信息不出现在任何接口响应（临时密码文件路径亦不外发，D-17）；cron 命令原文对两角色可见（crontab 本身可读，非面板敏感面）。

### 3.4 公共规范

**错误码**（复用 AUTH_001/002/003/008/012 会话与边界码族；本模块业务码 CB_001~009；**v2.4：+CB_010~015 备份还原**；**v2.0 零新增错误码**——detail 的 jobId 形态错误复用 CB_001、任务不存在复用 CB_004；可备份引擎门槛走 CB_001 data.fields[]〔field=sourceItems，message 说明具体实例不可备份的原因〕；启停的任务不存在复用 CB_004；mongodump 缺失/版本过旧/实例未就绪为执行期失败，落 run.error_message 非接口错误）：

| code | 标识 | HTTP 语义 | 说明 |
|------|------|----------|------|
| CB_001 | VALIDATION_FAILED | 参数错误 | data.fields[] 逐字段错误（R-14；名称/保留份数/路径/host 等） |
| CB_002 | CRON_EXPR_INVALID | 参数错误 | cron 表达式非法——表达式解析失败，data.errors[]（段位级错误） |
| CB_003 | CRON_JOB_NOT_FOUND | 拒绝 | 计划任务不存在（面板外已删——如实报错不静默） |
| CB_004 | BACKUP_JOB_NOT_FOUND | 拒绝 | 备份任务不存在 |
| CB_005 | BACKUP_JOB_NAME_TAKEN | 参数冲突 | 任务名称已存在（I-06） |
| CB_006 | BACKUP_JOB_RUNNING | 拒绝 | 该任务已有备份执行进行中（I-01 手动侧） |
| CB_007 | BACKUP_RUN_NOT_FOUND | 拒绝 | 执行记录不存在 |
| CB_008 | RUN_NOT_DOWNLOADABLE | 拒绝 | 仅成功的执行可下载产物——非 success 状态（I-04，failure/running 不可下载） |
| CB_009 | ARTIFACT_MISSING | 拒绝 | 产物文件缺失（面板外被删——记录为历史事实不回改，PRD N2；**v2.4：S3 对象缺失同此码**，作为还原预检阻断项） |
| CB_010（v2.4） | RESTORE_RUN_NOT_FOUND | 拒绝 | 还原记录不存在 |
| CB_011（v2.4） | RUN_NOT_RESTORABLE | 拒绝 | 该执行记录不能用于还原——非 success 状态，或目标类型为 rsync（不回读），data.reason ∈ {not_success, target_not_readable} |
| CB_012（v2.4） | RESTORE_CONFIRM_MISMATCH | 参数错误 | 确认输入的编号与所选记录不一致（强确认，D-21），data.fields[{field:"confirmRunId"}] |
| CB_013（v2.4） | RESTORE_BUSY | 拒绝 | 已有还原任务进行中（全机单还原，I-13），data={runningRestoreRunId}；**Gate 1 订正 I-08**：snapshot-delete 场景（4.4.4——还原进行中不可删快照）扩展使用本码时 data 形状为 `{reason:"restore_running"}`——两种 data 形状按场景并存（execute / rollback 冲突=runningRestoreRunId；snapshot-delete 拒绝=reason），前端按调用场景消费 |
| CB_014（v2.4） | RESTORE_SNAPSHOT_MISSING | 拒绝 | 恢复前快照不可用（已删除 / 已到期清理 / 文件缺失），不能回退 |
| CB_015（v2.4） | RESTORE_TARGET_INVALID | 拒绝 | 还原落点不可用——站点目录路径不存在或不是目录、数据库实例已移除纳管或引擎不符（I-15），data={sourceIndex, reason} |

**通道不可用不设业务码（Gate 1 W-05 裁定，2026-11-30）**：crontab 缺失 / 不可读时 GET /cron/job/list 返回空列表（HTTP 200、code 0），**不返回 INTERNAL、不新增 CB_ 通道码**（详见 4.3.4）；前端无需引导态，空列表按既有空态呈现（计划任务页「root crontab 无任务」，admin PageSpec 4.1.2）。现行实现上抛 INTERNAL 为代码缺陷，归 v0.7 代码阶段修复（D0 §8.3）。

**枚举**（均在 workspace/01-solution/04-business-enum.md 定义，D2 已定稿）：

| 枚举标识 | 取值 | 用途 |
|---------|------|------|
| cron_source | panel \| existing | 计划任务来源标注（D-02 判定） |
| backup_source_type | site_dir \| database | 源清单项判别 |
| backup_target_type | local \| rsync \| s3（s3 为 v0.8.0 落码、v2.4 回填，迁移 032） | 目标类型（s3 形态见 D-27） |
| backup_trigger | cron \| manual | run 触发方式 |
| backup_run_status | running \| success \| failure | run 状态机（ADR-016） |
| restore_run_status（v2.4） | running \| success \| partial \| failure | 还原记录状态机（ADR-035；partial=部分源失败，D-26） |
| restore_item_status（v2.4） | pending \| running \| success \| failure \| skipped | 逐源还原结果（restore_run.sources 内嵌值对象）：pending=未开始 / running=进行中（仅 running 记录内出现）/ success=已还原 / failure=还原失败（error 注明阶段：snapshot=恢复前快照创建失败〔目标未被改动〕、fetch=产物取回、extract=解压换入、import=导入）/ skipped=受理后因阻断未执行（如产物取回失败的级联、回退时该源快照不可用）；终态记录内不出现 pending / running |
| db_engine（v2.0 引用，database-mgmt 定稿） | mysql \| mariadb \| redis \| mongodb \| postgres（v2.3 扩值，database-mgmt v0.8 定稿） | 源明细 engine 标注字段的取值域（list sourceSummary / detail sourceItems / run detail sources）；redis 值不可被选为备份源（D-18），仅用于存量/悬空场景如实呈现；postgres 可被选为备份源（限 TCP 连接方式，D-18/D-20） |
| audit_action / audit_result / audit_source | （复用 account-auth） | 审计写入 |

**业务常量**（审计动作码与档位，非枚举池条目）：动作码 `cron_job_created / cron_job_updated / cron_job_deleted / cron_job_triggered / backup_job_created / backup_job_updated / backup_job_deleted / backup_job_enabled（v2.0）/ backup_job_disabled（v2.0）/ backup_run_triggered / backup_artifact_downloaded / backup_rotated / backup_run_interrupted（Gate 1 补登，共 13 个）`（object_type=cron_job/backup_job/backup_run）；**`backup_run_interrupted`＝标记中断的备份任务**：面板启动时把上次未跑完（status=running 的孤儿）备份置为失败并留痕（category=change、source=system、actor=system、object_type=backup_run、object_id="all"、detail={count, message:"面板重启中断"}；2.3 启动恢复编排 / D-08）；档位常量 `TRIGGER_TIMEOUT=120s`、`OUTPUT_MAX=64KB（尾部截断）`、`PREVIEW_COUNT=5`、`LOG_LINES 默认 200 档位 [50,100,200,500,1000]`、`SCHEDULER_TICK=1min`（均编译期常量，不入库不配置）；v2.0 审计 detail 增量：backup_job_created/updated 不变；backup_job_enabled/disabled detail={name, enabled:true\|false}。**v2.4 审计动作码 +5（共 18 个；object_type=restore_run）**：`backup_restore_started`（发起还原或回退，detail={restoreRunId, runId, sources 数, rollbackOf?}）/ `backup_restore_finished`（终态回写同事务，detail={restoreRunId, status, success 数, failure 数, skipped 数}；启动恢复中断亦用此码 result=failure）/ `backup_restore_rolled_back`（发起回退，detail={restoreRunId, rollbackOf}）/ `backup_snapshot_removed`（手动删除恢复前快照，detail={restoreRunId, count}）/ `backup_snapshots_expired`（到期清理，source=system，detail={count}）；还原不含凭据类值，detail 无脱敏面。**上述 5 个动作码已登记 api-account-auth.md v2.9 §3.4 审计动作码中文释义字典（Gate 1 订正 W-03；前端 AUDIT_ACTION_TEXT 映射同步归 B1 前端代码阶段）。** **v2.4 档位常量**：`SNAPSHOT_RETENTION=7d`、`RESTORE_SOURCE_TIMEOUT=6h`、`SNAPSHOT_CLEANUP_TICK=每日（启动时距上次超过 24h 补跑）`。

**配置项（v2.0 新增 + v2.1 补登既有键，配置文件载体、重启生效——与既有 cron.* 二进制键同组）**：

| 配置键 | 默认值 | 环境变量 | 说明 |
|--------|--------|---------|------|
| cron.mongodump_bin | "mongodump" | DOUGONG_MONGODUMP_BIN | mongodump 二进制（经 exec.LookPath 解析，可绝对路径）；仅 MongoDB 源备份执行时调用；空值启动校验失败（与 cron.* 其余二进制键同口径）；不自动安装（R-09） |
| cron.journalctl_bin（既有键，v2.1 补登） | "journalctl" | DOUGONG_JOURNALCTL_BIN | journalctl 二进制（经 exec.LookPath 解析，可绝对路径）；本模块 cron 日志尾部读取首选源（D-04，缺失或查询失败降级文件源）；**亦供 service-mgmt 的服务日志读取通道（adapter/journalx）使用**（api-service-mgmt.md v1.1）——键归属本模块（cron.* 组），无新增配置键；空值启动校验失败 |
| cron.pg_dump_bin（v2.3） | "pg_dump" | DOUGONG_PG_DUMP_BIN | pg_dump 二进制（经 exec.LookPath 解析，可绝对路径）；仅 PostgreSQL 源备份执行时调用；空值启动校验失败（与 cron.* 其余二进制键同口径）；不自动安装（R-09） |
| cron.mongorestore_bin（v2.4） | "mongorestore" | DOUGONG_MONGORESTORE_BIN | mongorestore 二进制（经 exec.LookPath 解析，可绝对路径）；仅 MongoDB 源还原时调用（D-25）；空值启动校验失败（同口径）；不自动安装（R-09）；汇总登记归 api-panel-core.md 3.4「他模块配置键」 |
| cron.psql_bin（v2.4） | "psql" | DOUGONG_PSQL_BIN | psql 二进制（经 exec.LookPath 解析，可绝对路径）；仅 PostgreSQL 源还原时调用（D-25）；空值启动校验失败（同口径）；不自动安装（R-09）；汇总登记同上 |

## 4. 聚合根详细设计

### 4.1 backup_job（主数据类）

#### 4.1.1 领域模型

**表结构组合**：backup_job 单表（源清单/目标为 JSON 值列内嵌，domain-model v1.14 D2 判定）。

**字段清单**：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 聚合根标识 |
| name | TEXT | NOT NULL UNIQUE | 任务名（I-06；≤64 字符，R-14） |
| source_items | TEXT | NOT NULL | JSON 值集合：`[{type, path?}\|{type, instanceId, database?}]`（backup_source_type 判别；database 缺省=整实例——MySQL 族=全部库逐库导出，MongoDB=整实例单归档，D-17；v2.0：database 项所指实例须可备份 I-12，引擎不在源项内冗余存储、读取时经 InstanceArchive 解析） |
| target_type | TEXT | NOT NULL CHECK(in local,rsync,s3)（s3 为 v0.8.0 落码迁移 032 扩值，v2.4 回填） | backup_target_type |
| target_config | TEXT | NOT NULL | JSON：local→`{path}`（绝对路径，≠面板数据目录，D-06）；rsync→`{host, user, port?, path}`（无凭据字段，D-06）；**s3→`{endpoint, bucket, region, accessKey, secretEnc}`（密文字段不回显、detail 回显 secretSet?，D-27——v2.5 订正）** |
| retention_count | INTEGER | NOT NULL CHECK(1..100) | 保留份数（I-05 水位） |
| schedule_cron | TEXT | NOT NULL | 五段表达式（宏已归一化，I-07/D-03） |
| enabled | INTEGER | NOT NULL DEFAULT 1（取值 0/1；v2.0，迁移 021） | 启用标记：1=参与定时调度，0=停用（I-11/D-16）；API 传输为 boolean；update 不触碰 |
| created_at / updated_at | DATETIME | NOT NULL | ISO-8601 UTC |

**不变量**（聚合内）：I-06 名称唯一；I-07 表达式合法；I-09 source_items 非空且每项类型合法（site_dir 项 path 为绝对路径 / database 项 instanceId 为正整数、database 为合法库名或缺省）；I-10 target_config 与 target_type 匹配（local 必 path、rsync 必 host+user+path；**s3 必 endpoint+bucket+region+accessKey，secret 新建必填/编辑留空沿用原密文，v2.5 订正**）；**I-12（v2.0）database 项仅引用可备份实例（engine ∈ mysql/mariadb，或 mongodb 且 TCP 连接方式，**或 postgres 且 TCP 连接方式——v2.3，Gate 1 订正 W-08 补注**）**。

**领域服务**：CronExpr（校验+预览，D-03）；SourceValidator（I-09/I-10，R-14）；InstanceRefChecker（database 项的实例存在性检查——创建/编辑时对 db_instance 档案只读校验，悬空拒绝 CB_001；**v2.0 扩：同一次 InstanceArchive 调用一并校验引擎与连接方式（I-12/D-18）**；执行期悬空或变为不可备份→run.failure 不级联）；BackupEligibilityRule（v2.0：可备份判定纯函数，产出 CB_001 字段错误文案）。

#### 4.1.2 状态模型

无状态机（配置单据；「最近执行结论」为 run 读时派生，D-11——domain-model v1.14 判定；v2.0：启用/停用为调度参与标记，非生命周期状态机——可逆、无终态、不驱动其他对象）。

#### 4.1.3 子流程设计

无（定时调度为进程内机制链路，BackupScheduler tick，D-13——非独立聚合子流程）。

#### 4.1.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /cron/backup-job/list | GET | admin+readonly | 任务清单（含启用状态与最近执行结论派生回显） |
| /cron/backup-job/detail（v2.0） | GET | admin+readonly | 任务完整定义（编辑回填的唯一来源，D-15） |
| /cron/backup-job/create | POST | admin | 创建任务（五要素；缺省启用） |
| /cron/backup-job/update | POST | admin | 整体替换定义（值对象替换语义；不含 enabled） |
| /cron/backup-job/delete | POST | admin | 删除任务（不级联 run/产物） |
| /cron/backup-job/enable（v2.0） | POST | admin | 启用（幂等；D-16） |
| /cron/backup-job/disable（v2.0） | POST | admin | 停用（幂等；D-16） |
| /cron/backup-job/run | POST | admin | 立即执行（异步返回 runId，D-07；启用/停用任务均可） |

**接口详情**：

- **GET /cron/backup-job/list**：无分页（任务个位数~十余）；data=`items[{id, name, sourceSummary[{type, ref, engine:string|null}], targetType, targetBrief, retentionCount, scheduleCron, enabled:boolean, nextFireAt, lastRun{id, status, trigger, startedAt, finishedAt}|null}]`（lastRun 读时派生 D-11；engine=v2.0 新增，实例已移除时 null；nextFireAt 调度器推算，**停用任务恒为 null**）；按 id 升序。
- **GET /cron/backup-job/detail**（v2.0）：query `{jobId}`（正整数；形态错误 CB_001 data.fields[{field:"jobId"}]）；校验 CB_004；data=`{id, name, sourceItems[{type, path?}|{type, instanceId, database?, engine:string|null}], targetType, targetConfig{path}|{host, user, port, path}|{endpoint, bucket, region, accessKey, secretSet?}, retentionCount, scheduleCron, enabled:boolean, nextFireAt:string|null, lastRun{id, status, trigger, startedAt, finishedAt}|null, createdAt, updatedAt}`——sourceItems 为结构化值（编辑回填用），targetConfig 按 targetType 取对应形态（rsync 形态恒含 port——存储值 0〔缺省〕回填为 22；**s3 形态 v2.5 补登**：`{endpoint, bucket, region, accessKey, secretSet?}`——四项恒下发，`secretSet` 仅在已保存密钥时为 true 出现，密钥明文与密文均不下发；database 项的 database 仅在指定库时下发，整实例项无该键——与 create 请求形态一致；其余可空字段显式 null）。读时派生零写副作用；审计：—（查看类）。**关闭 D0 报告 B2「备份任务无 detail 接口」缺口。**
- **POST /cron/backup-job/create**：req `{name, sourceItems[], targetType, targetConfig, retentionCount, scheduleCron}`；校验：I-06（CB_005）/I-07（CB_002）/I-09/I-10（CB_001）/database 项实例存在且可备份（InstanceRefChecker，I-12：CB_001 data.fields[{field:"sourceItems", message}]，v2.0）；**targetConfig 形态（v2.5 补登）**：local `{path}`；rsync `{host, user, port?, path}`；s3 `{endpoint, bucket, region, accessKey, secret}`（校验字段名 targetConfig.endpoint / bucket / region / accessKey / secret，均走 CB_001 data.fields；secret 加密为 secretEnc 落库）；成功 data=`{id}`（enabled 落库恒为 1）；审计 backup_job_created（change）。
- **POST /cron/backup-job/update**：req `{jobId, name, sourceItems[], targetType, targetConfig, retentionCount, scheduleCron}`；校验同 create（名称唯一排除自身）+ CB_004；**s3 目标编辑语义（v2.5 补登）**：secret 留空且原任务同为 s3 且已有密文 → 沿用原 secretEnc；留空且无原密文 → CB_001 field=targetConfig.secret；目标类型由其他类型改为 s3 时必填 secret；编辑=整体替换（调度器下一 tick 按新定义；**enabled 不在请求体内、保持原值**，v2.0 明确）；审计 backup_job_updated（change）。
- **POST /cron/backup-job/delete**：req `{jobId}`；校验 CB_004；成功仅删 job 行（run/产物留存至自身轮转，FR-09）；运行中任务删除→执行继续完成、终态正常回写（run 不级联）；审计 backup_job_deleted（change）。
- **POST /cron/backup-job/enable**（v2.0）：req `{jobId}`；校验 CB_004；已启用→无操作（不写库不写审计）直接返回；否则 UPDATE enabled=1 + 审计 backup_job_enabled（change，同事务）；成功 data=`{jobId, enabled:true}`。
- **POST /cron/backup-job/disable**（v2.0）：req `{jobId}`；校验 CB_004；已停用→无操作直接返回；否则 UPDATE enabled=0 + 审计 backup_job_disabled（change，同事务）；不触碰在途 run；成功 data=`{jobId, enabled:false}`。
- **POST /cron/backup-job/run**：req `{jobId}`；校验 CB_004 → 互斥（I-01：存在该 job 的 running → CB_006）；**不读 enabled（停用任务同样可立即执行，I-11）**；成功创建 run(running, trigger=manual) 并立即返回 data=`{runId}`（异步执行，D-07）；审计 backup_run_triggered（change，手动触发类）。

**跨接口复用规则**：立即执行与调度触发共用 BackupExecutor.Execute（2.3 执行编排）；审计统一经 AuditService.Record。

#### 4.1.5 领域事件与集成

无 MQ（单体进程内）。仓储契约：`BackupJobRepository { List, GetByID, GetByName, Create, Update, Delete, SetEnabled（v2.0：id→enabled，updated_at 同写） }`。关联域调用（出站）：BackupInstanceGateway.InstanceArchive（database-mgmt OHS，3.2——任务保存时校验、源明细引擎/显示名解析）；DumpStream·DatabaseNames 与 MongoDumpTarget 经执行编排间接调用（4.2.5）；SiteDocRoot 无调用（值快照经前端联动获取，1.2⑦）。

### 4.2 backup_run（业务流程类）

#### 4.2.1 领域模型

**表结构**：backup_run 单表（append+终态转移，无 UPDATE 终态路径——I-02）。

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 聚合根标识（前端 runId） |
| job_id | INTEGER | NOT NULL（无 FK，D-12） | 归属任务（弱引用——任务删除后悬空为合法态） |
| job_name | TEXT | NOT NULL | 冗余快照（I-03；任务删除/改名后历史可读） |
| trigger | TEXT | NOT NULL CHECK(in cron,manual) | backup_trigger |
| status | TEXT | NOT NULL DEFAULT 'running' CHECK(in running,success,failure) | backup_run_status（ADR-016） |
| started_at | DATETIME | NOT NULL | — |
| finished_at | DATETIME | NULL | 终态时写；running 时 NULL |
| artifact_path | TEXT | NULL | 产物目录定位（local 绝对路径 / rsync 远端路径；success 必填 I-04） |
| artifact_size | INTEGER | NULL | 目录内文件总字节（success 时写） |
| error_message | TEXT | NULL | 失败原因（failure 时写；含失败源标识与超时/传输/写入错误摘要） |
| files | TEXT | NULL | JSON：manifest files 清单快照 `[{name,size}]`（success 时写——detail/download 的文件枚举依据） |

索引：idx_run_job(job_id, id DESC)、idx_run_status(status)、**idx_run_running 部分唯一**（job_id WHERE status='running'，I-01/D-08）。

**不变量**：I-01（部分唯一索引承载）；I-02（仅 running→success/failure 一次转移，无终态 UPDATE 路径）；I-03（job_name 快照）；I-04（success ⇔ artifact_path/files 非空）；I-05（轮转收敛，D-09）。

**领域服务**：BackupExecutor（执行编排，2.3；v2.0：database 项按引擎分流——MySQL 族经 DumpStream 逐库 gzip、MongoDB 经 MongoDumpTarget + mongodump 归档）；RotationPolicy（保留集计算：最近 N 条 success 为保留集、删除 id<保留集最小 id 的全部记录，D-09）；MongoDumper（v2.0：mongodump 进程编排——参数数组组装、临时密码文件生命周期〔Release〕、退出码/stderr 归一为可读失败原因）。

#### 4.2.2 状态模型

```
running ──执行完成/成功──> success（终态：artifact_path/size/files 写入）
   │
   └─任一源失败/超时/传输失败/mongodump 失败（缺失·版本过旧·实例未就绪·导出出错，v2.0）/面板重启中断──> failure（终态：error_message 写入）
```

- 触发角色：success/failure 由 BackupExecutor（系统）回写；manual 触发的创建由 admin 发起（POST run）、cron 触发由调度器（system）。
- 无驳回/撤回（无审批语义，PRD 第六部分）；终态不可逆（I-02），重新执行=新 run。
- 状态历史：run 表本身即历史（append+轮转，R-11）；无独立状态历史表。

#### 4.2.3 子流程设计

无独立聚合子流程（执行状态机为 run 聚合内本体；轮转为终态回写事务内的治理环节，D-09——domain-model v1.14 第四部分判定）。

#### 4.2.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /cron/backup-run/list | GET | admin+readonly | 历史分页检索 |
| /cron/backup-run/detail | GET | admin+readonly | 单条完整信息 |
| /cron/backup-run/download | GET | admin | 产物单文件流式下载 |

**接口详情**：

- **GET /cron/backup-run/list**：query `{jobId?, status?(backup_run_status), trigger?(backup_trigger), from?, to?, page, pageSize}`（公共分页；jobId 对已删任务仍有效——按弱引用归组，D-12）；data=`{items[{id, jobId, jobName, trigger, status, startedAt, finishedAt, durationMs(派生), artifactSize, errorBrief}], total}`；按 id 倒序。**关闭 prd 待对齐-8**。
- **GET /cron/backup-run/detail**：query `{runId}`；校验 CB_007；data=`{id, jobId, jobName, trigger, status, startedAt, finishedAt, durationMs, artifactPath, artifactSize, files[{name,size}], errorMessage, sources[]}`（sources=执行时源清单快照，形态 `{type, ref, engine:string|null, path?}|{type, ref, engine:string|null, instanceId?, instanceName?, database?}`——来自 manifest 语义；**engine 为 v2.0 新增**，存量 manifest 无此字段时 null；MongoDB 项 ref=`{实例名}·{库名}` 或整实例 `{实例名}·*`）；running 态 finishedAt 及以下产物字段为 null。v2.0 产物清单 files 含 MongoDB 归档 `mongo-*.archive.gz`（D-10/D-17），下载通道不变。**v2.4：data 另含 `restorable:boolean`（status=success 且 target_type ∈ {local, s3}——可发起还原的派生标记，I-15）与 `restoreCount:number`（以该记录为来源的还原记录数，SQL #18）；两者读时派生、零写副作用；为 additive 字段。**
- **GET /cron/backup-run/download**：query `{runId, file}`；校验：CB_007 → status=success（CB_008）→ file ∈ run.files 清单（CB_009 语义之外的非法名按 CB_001）→ 文件存在（CB_009：面板外被删，如实报错）。响应：校验全过才开流（D-16 流式响应账）——200 + 文件流（Content-Disposition: attachment; filename=原名，D-10）；rsync 目标经 backupx 拉回流。审计 backup_artifact_downloaded（**security**，数据取出口径对齐 file-manager file_downloaded 先例）。

#### 4.2.5 领域事件与集成

无 MQ。仓储契约：`BackupRunRepository { Create, Finish(tx: id→终态+产物字段), ListByJob, Search(cond,page), ListRunning, MarkOrphanFailed(启动恢复) }`。关联域调用：经 job 间接（BackupInstanceGateway.DumpStream·DatabaseNames〔MySQL 族〕与 MongoDumpTarget〔MongoDB〕于执行编排内调用，2.3——v2.0）。

#### 4.2.6 S3 目标代际轮转修复（v0.8.1，Gate 1 订正新增——用户裁定 2026-12-21：归 B1 代码阶段顺带修复）

**缺陷对象**（D-27 已知缺陷登记；prd-cron-backup.md OUT-2 / 待复核-3）：S3 兼容目标的站点目录按代际增量上传（每次执行只上传有变化的文件，D-27），而保留份数轮转按**整代删除**对象——store/cronback/run_repo.go:77-85 Rotate 选出 victim → service/cronback/run.go:496-507 cleanupArtifacts → s3exec.go:389-418 deleteS3Run 删除该代全部对象键；被删代际中未变化的文件仍被后代际的文件清单（index.json）引用，保留份数 >1 的任务轮转后较新记录缺文件，还原预检按对象缺失如实阻断（CB_009 语义，FR-19 artifact_missing）。

**修复方向**：轮转删除对象前，先计算**保留记录的可达对象集合**——对每条保留的执行记录按 D-27 的清单重建规则定位（每个文件取「不晚于该记录代际的最近一次上传」所在代际的对象），对全部保留记录取并集；deleteS3Run 只删除**不被任何保留记录引用的对象**（victim 代际中属于可达集合的对象保留）。记录侧轮转语义不变（仍按 D-09 删除 id 小于保留集最小 id 的全部记录），仅产物侧的对象删除范围由「整代」收窄为「不可达对象」。

**涉及的既有函数**：cleanupArtifacts（service/cronback/run.go:496-507）→ deleteS3Run（s3exec.go:389-418）；可达对象集合计算复用 D-27 清单重建逻辑（RestorePlanner / s3exec 的各代际 index.json 读取），不另造第二套清单语义。

**回归测试要求（B1 代码阶段须落实，带数据做回归测试）**：保留份数 >1 的 S3 站点目录任务轮转后，**较新记录的还原预检不缺文件**——构造 ≥3 个代际且含跨代际未变化文件的任务，触发轮转后断言：①保留记录可达集合中的对象全部仍存在；②不可达对象（仅被已删记录引用）已删除；③对保留记录执行 preview 得 restorable=true、无 artifact_missing 阻断项；④local / rsync 目标的轮转行为不变（产物文件删除语义不受影响）。

**不变项**：接口契约（24 接口）、错误码（CB_001~015）、表结构（backup_job / backup_run / restore_run）与迁移账本均不变；本修复为轮转清理（D-09 / C-13-06）产物侧的行为修复，不新增子模块编号、不改还原与预检契约。

### 4.3 cron_job（通道投影型——无聚合根）

#### 4.3.1 领域模型

**表结构**：无表（crontab 实况投影，零任务台账，D2 口径-1——domain-model v1.14 判定；cronx 适配器承载读写）。

**运行时字段清单**（读取时由 CronTabGateway.List 投影组装）：

| 字段 | 来源 | 说明 |
|------|------|------|
| jobKey | 任务行内容规范串（D-01） | 寻址引用（不透明透传） |
| expr / command | crontab 行解析 | 五段表达式+命令原文 |
| remark | `# dugong: remark:` 注释行（D-02） | 无则 null |
| source | cron_source：标记注释存在⇔panel，缺失⇔existing（D-02） | 来源标注 |
| systemEntries | /etc/cron.d/* 文件（任务行粒度）+ hourly/daily/weekly/monthly 目录（脚本文件名清单） | 只读分区，与 root 任务分列（D-02 关闭待对齐-2：文件粒度呈现） |

**不变量**：I-08（手动触发命令原文不经请求）；写操作仅限 root crontab 域（系统预置位只读，D1 口径-1）；标记注释邻接维护（D-02）。

#### 4.3.2 状态模型

无状态机（任务存在即状态；source 为标记判定值——domain-model v1.14 辨析）。

#### 4.3.3 子流程设计

无。

#### 4.3.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /cron/job/list | GET | admin+readonly | root 任务投影 + 系统预置位只读分区 |
| /cron/job/create | POST | admin | 写入 root crontab（含标记注释） |
| /cron/job/update | POST | admin | 删旧行+写新行（jobKey 随内容变更） |
| /cron/job/delete | POST | admin | 删除任务行+其标记注释 |
| /cron/job/validate | POST | admin | 表达式校验+未来 5 次预览（D-03） |
| /cron/job/trigger | POST | admin | 面板代执行（同步 120s，D-05） |
| /cron/log/tail | GET | admin+readonly | cron 执行日志尾部（纯文本，D-04） |

**接口详情**：

- **GET /cron/job/list**：无参数（crontab 行序如实呈现，D-02）；data=`{items[{jobKey, expr, command, remark, source, description}], systemEntries:{cronDFiles[{file, entries[{expr, command, description}]}], cronDirs[{dir, scripts[]}]} }`（**v2.2** description：D-19 人话，解析失败为空串）；readonly 同视角（无操作入口为前端约定，D4）。**通道不可用时的目标行为（Gate 1 W-05 裁定，2026-11-30）**：主机未安装 crontab / crontab 不可读时，本接口返回**空列表**（HTTP 200、code 0，`items=[]`，systemEntries 按实况返回），**不返回 INTERNAL、不新增通道类错误码**——对操作者而言「没有 crontab」等价于「没有计划任务」；现行实现把 cronx gateway 的 `Available()=false / lookupErr` 直接上抛为 INTERNAL 属代码缺陷，归 v0.7 代码阶段修复（D0 §8.3），设计以本条为准。写接口（create/update/delete）在通道不可用时仍按既有失败语义如实报错，不因本裁定改变。
- **POST /cron/job/create**：req `{expr, command, remark?}`；校验：expr 解析（CB_002）/command 非空（CB_001）/宏归一化（D-03）；写入=标记注释两行+任务行（D-02）；data=`{jobKey}`；审计 cron_job_created（change，detail 含 expr+command）。
- **POST /cron/job/update**：req `{jobKey, expr, command, remark?}`；校验同 create + 目标存在（CB_003——面板外已删如实报错）；执行=删旧行（含旧注释）+写新行；data=`{jobKey(新)}`；审计 cron_job_updated。
- **POST /cron/job/delete**：req `{jobKey}`；校验 CB_003；删除任务行+紧邻标记注释行；审计 cron_job_deleted。
- **POST /cron/job/validate**：req `{expr}`；纯计算无副作用；成功 data=`{nextFires[5], description}`（ISO-8601；**v2.2** description 为 D-19 人话）；失败 CB_002（data.errors[] 段位级）。机制型接口：创建/编辑表单内嵌消费（FL 附录A）。
- **POST /cron/job/trigger**：req `{jobKey}`；校验 CB_003 → JobRunner 代执行（120s 超时/64KB 尾部截断，D-05；I-08：命令原文取自 crontab）；data=`{exitCode|null(未正常退出), output, timedOut, durationMs}`——执行失败/超时为业务结果非请求错误；审计 cron_job_triggered（change，result=exitCode==0&&!timedOut ? success : failure，detail 含 timedOut 与输出摘要）。
- **GET /cron/log/tail**：query `{lines?}`（档位 [50,100,200,500,1000]，默认 200，越档归 200）；响应 200+纯文本（text/plain；尾部片段）；来源适配归 cronx（D-04）。

#### 4.3.5 领域事件与集成

仓储契约：无（零台账）；CronTabGateway 即读写通道（3.2）。关联域调用：无出站。

### 4.4 restore_run（业务流程类，v2.4 新增）

#### 4.4.1 领域模型

**表结构**：restore_run 单表（迁移 036_cron_backup_restore_run.sql；append + 终态转移，无 UPDATE 终态路径——I-14；running 期间仅更新 sources 列承载逐源进度）。

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 聚合根标识（前端 restoreRunId） |
| run_id | INTEGER | NOT NULL（无 FK） | 来源 backup_run.id（弱引用——来源记录被轮转删除后还原记录保留，D-21） |
| job_id / job_name | INTEGER / TEXT | NOT NULL | 来源任务标识与名称快照（任务删除 / 改名后历史仍可读，I-03 同构） |
| rollback_of | INTEGER | NULL | 非空=本记录是一次回退，值为被回退的还原记录 id（D-22） |
| status | TEXT | NOT NULL DEFAULT 'running' CHECK(in running,success,partial,failure) | restore_run_status |
| requested_by | TEXT | NOT NULL | 发起者用户名快照（会话上下文留痕口径，同 trash_entry 操作者字段） |
| sources | TEXT | NOT NULL | JSON 逐源还原结果 + 恢复前快照清单：`[{index, type, ref, engine:string|null, path?, instanceId?, instanceName?, database?, artifact:{name,size}, status, error?:string, snapshot?:{size, state}}]`（status=restore_item_status；snapshot.state ∈ available / deleted / expired，为事实标注非状态机；快照物理路径不外发） |
| error_message | TEXT | NULL | 整体失败原因（failure 时写；partial 的逐源原因在 sources[].error） |
| started_at / finished_at | DATETIME | NOT NULL / NULL | 终态时写 finished_at |

索引：idx_restore_run(run_id)、idx_restore_job(job_id, id DESC)、**idx_restore_running 部分唯一**（status WHERE status='running'，I-13/D-23）。

**不变量**：I-13（部分唯一索引承载全机单还原）；I-14（终态一次转移、回退=新记录）；I-15（来源限定与原位置还原）；I-16（快照创建失败即 failure 且不覆盖、回退仅对 available 快照执行）。

**领域服务**：RestoreExecutor（执行编排，2.3——产物取回 / 快照 / 换入 / 导入的逐源编排与结果归一）；RestorePreflight（预检：来源可还原性、产物齐备、落点可用、快照空间——产出阻断项与提醒项，D-21）；SnapshotManager（快照创建、手动删除、到期清理，D-22）；RestorePlanner（S3 代际清单重建，D-27）；数据库导入适配选择（按 engine 选 RestoreStream / psql / mongorestore，D-25）。

#### 4.4.2 状态模型

```
running ──全部源 success──────────────────────────────> success（终态）
   │
   ├─部分源成功（其余 failure 或 skipped）─────────────> partial（终态：逐源结果在 sources 内标明，已还原的源不回滚）
   └─无一源成功（全部 failure / skipped）/ 面板重启中断──> failure（终态：error_message 写入）
```

- 触发角色：创建由 admin 发起（POST execute / rollback）；终态由 RestoreExecutor（系统）回写；启动恢复由系统把孤儿 running 置 failure（2.3）。
- 无驳回 / 撤回（无审批语义）；终态不可逆（I-14）；回退=新记录而非状态回退。「面板重启时已换入的源不自动撤回」（D-26）。
- 状态历史：restore_run 表本身即历史（不轮转——量小且审计价值高；来源记录被轮转删除后仍保留）。

#### 4.4.3 子流程设计

恢复前快照过期清理任务（domain-model v1.33 第四部分）：输入=当前时间 + 记录终态时间 + 保留期（7 天）；输出=到期快照目录删除 + sources 内快照状态置 expired（SQL #16）+ 审计 backup_snapshots_expired；无独立内部状态模型（单次扫描、幂等；文件删除失败则状态不变、下次重试）。

#### 4.4.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /cron/backup-restore/preview | GET | admin | 还原预检（阻断项 / 提醒项 / 逐源落点与空间），无副作用 |
| /cron/backup-restore/execute | POST | admin | 执行还原（强确认；异步返回 restoreRunId，D-26） |
| /cron/backup-restore/rollback | POST | admin | 回退到还原前（以快照为来源再还原一次，D-22） |
| /cron/backup-restore/snapshot-delete | POST | admin | 删除恢复前快照（释放空间；此后不可回退） |
| /cron/backup-restore/list | GET | admin+readonly | 还原记录分页检索 |
| /cron/backup-restore/detail | GET | admin+readonly | 单条完整信息（逐源进度 / 结果 / 快照状态） |

**接口详情**：

- **GET /cron/backup-restore/preview**：query `{runId}`（正整数；形态错误 CB_001 data.fields[{field:"runId"}]）；校验 CB_007 → 来源可还原性（I-15：非 success 或 target_type=rsync → CB_011，data.reason ∈ {not_success, target_not_readable}）；预检逐项：①产物齐备——local 按 manifest files 逐文件检查存在性，缺失→阻断项 CB_009；s3 按 D-27 重建清单并逐对象检查，缺失→阻断项 CB_009；②落点可用——站点目录路径存在且为目录、数据库实例仍在纳管且引擎一致，不满足→逐源阻断项 CB_015（reason ∈ {path_missing, path_not_dir, instance_removed, engine_mismatch}）；③快照空间——面板数据目录可用空间 < 预估快照大小（站点目录当前大小 + 数据库源按上次产物大小估算）→阻断项 CB_015（reason=snapshot_space，附 requiredBytes / freeBytes）；④互斥——已有还原进行中→阻断项 CB_013。有阻断项时 restorable=false、阻断项全量返回（一次看全，不逐项试探）。data=`{runId, jobId, jobName, restorable:boolean, blockers[{code, sourceIndex?, reason?, message}], warnings[{code, message}], sources[{index, type, ref, engine:string|null, path?, instanceId?, instanceName?, database?, artifactAvailable:boolean, targetAvailable:boolean}], snapshotSpaceBytes, freeSpaceBytes, estimatedDurationSec}`；warnings.code ∈ {backup_running（同任务有备份进行中）, db_connections_active（目标库当前有活动连接，还原会中断）, long_running（预计超过 10 分钟）}；站点目录的暂存空间按目标所在文件系统可用空间另列为阻断项（reason=target_space）。无副作用（不写库、不写审计）。
- **POST /cron/backup-restore/execute**：req `{runId, confirmRunId, sources?:number[]}`；校验：CB_007 → I-15（CB_011）→ **confirmRunId 必须等于 runId（CB_012）** → sources 每项须为该记录有效源序号（越界或重复→CB_001 data.fields[{field:"sources"}]；缺省=全部源）→ 互斥（I-13：CB_013）→ 落点与空间按执行时刻实况再校验（不满足 CB_015；预检结论不缓存——不信任前端，R-14）。成功：创建 restore_run(running) 并立即返回 data=`{restoreRunId}`（异步执行，D-26）；审计 backup_restore_started（change，与 INSERT 同事务）。
- **POST /cron/backup-restore/rollback**：req `{restoreRunId, confirmRestoreRunId}`；校验 CB_010 → 原记录须为终态且至少一个源快照 available（否则 CB_014）→ confirmRestoreRunId 必须等于 restoreRunId（CB_012，data.fields[{field:"confirmRestoreRunId"}]）→ 互斥（CB_013）。成功：创建新 restore_run(running, rollback_of=原记录)，对原记录中快照 available 的源执行还原（来源=快照文件：站点目录=快照 tar.gz 换入、数据库=快照转储按 D-25 导入）；返回 data=`{restoreRunId}`；审计 backup_restore_rolled_back（change，与 INSERT 同事务）。
- **POST /cron/backup-restore/snapshot-delete**：req `{restoreRunId}`；校验 CB_010 → 记录须为终态（running 中不可删：CB_013，data.reason=restore_running）→ 无 available 快照时无操作成功（幂等，不写审计）；否则删除快照目录、sources 内状态置 deleted（SQL #16）、审计 backup_snapshot_removed（change，与状态更新同事务）；成功 data=`{restoreRunId, removed:number}`。删除后该记录不可再回退（rollback → CB_014）。
- **GET /cron/backup-restore/list**：query `{jobId?, runId?, status?(restore_run_status), rollbackOnly?:boolean, from?, to?, page, pageSize}`（公共分页）；data=`{items[{id, runId, jobId, jobName, rollbackOf, status, requestedBy, startedAt, finishedAt, durationMs(派生), summary:{success, failure, skipped}, snapshotAvailable:boolean}], total}`；按 id 倒序。
- **GET /cron/backup-restore/detail**：query `{restoreRunId}`；校验 CB_010；data=`{id, runId, jobId, jobName, rollbackOf, status, requestedBy, startedAt, finishedAt, durationMs, errorMessage, sources[{index, type, ref, engine, path?, instanceId?, instanceName?, database?, artifact{name,size}, status(restore_item_status), error, snapshot{size, state}}], snapshotAvailable:boolean, canRollback:boolean}`；running 态 finishedAt 为 null，逐源 status 反映当前进度（pending=未开始、running=进行中，D4 据此呈现）；snapshotAvailable=任一源快照 available；canRollback=终态且 snapshotAvailable。

**跨接口复用规则**：rollback 复用 execute 的还原编排（RestoreExecutor 同一通道，来源换为快照）；预检逻辑 RestorePreflight 同时服务于 preview 与 execute 的执行时刻校验；审计统一经 AuditService.Record。

#### 4.4.5 领域事件与集成

无 MQ（单体进程内）。仓储契约：`RestoreRunRepository { Create, UpdateProgress(tx: id→sources), Finish(tx: id→终态+sources+error), GetByID, Search(cond,page), ListRunning, MarkOrphanFailed(启动恢复), UpdateSnapshots(id→sources) }`。关联域调用（出站）：BackupInstanceGateway.RestoreStream（MySQL/MariaDB 覆盖导入——**已登记 api-database-mgmt.md v2.10 §4.10 / §5.1**，Gate 1 订正 W-02）；DumpStream / PgDumpTarget / MongoDumpTarget（数据库源快照转储，复用备份通道）；InstanceArchive（落点可用性与引擎一致性校验）；S3 产物取回经 backupx S3 分支（ACL，1.5）。

## 5. 模块清单汇总

### 5.1 对外服务清单（HTTP 接口 + 进程内契约）

| 服务（接口/契约） | 消费方 | 契约要点 |
|----------------|--------|---------|
| GET /cron/job/list · POST /cron/job/{create,update,delete,validate,trigger} | 前端计划任务页 | jobKey 寻址（D-01）；手动触发同步语义（D-05） |
| GET /cron/log/tail | 前端计划任务页 | 纯文本尾部（D-04） |
| GET /cron/backup-job/list · GET /cron/backup-job/detail（v2.0）· POST /cron/backup-job/{create,update,delete,run} | 前端备份任务页 | 立即执行异步返回 runId（D-07）；detail=编辑回填唯一来源（D-15）；启用/停用任务均可立即执行（I-11） |
| POST /cron/backup-job/{enable,disable}（v2.0） | 前端备份任务页 | 幂等启停（D-16）；停用不参与调度、在途执行不受影响 |
| GET /cron/backup-run/{list,detail,download} | 前端备份历史页 | download 流式+两段校验（D-10/D-16）；产物含 MongoDB 归档（D-17）；detail +restorable / restoreCount（v2.4） |
| GET /cron/backup-restore/preview · POST /cron/backup-restore/{execute,rollback,snapshot-delete}（v2.4） | 前端备份历史页还原向导 | 从成功执行记录发起（D-21）；强确认=执行记录编号（CB_012）；全机单还原（D-23）；恢复前快照保留 7 天可回退（D-22）；执行异步返回 restoreRunId（D-26） |
| GET /cron/backup-restore/{list,detail}（v2.4） | 前端备份历史页「还原记录」页签 | 两角色；逐源进度 / 结果 / 快照状态；canRollback 派生 |
| 中间件 AuthRequired / CsrfGuard / RequirePerm（权限键见 3.3） | （复用） | account-auth 提供 |
| **BackupInstanceGateway（消费登记，v2.0 按落地形态补登+扩展）** | database-mgmt 提供（api-database-mgmt.md §4.10/§5.1） | InstanceArchive（任务保存时可备份性校验——v2.0 扩返回连接方式）/ DumpStream·DatabaseNames（MySQL 族导出流，即 v1.0 所称「DbGateway.DumpDatabase 消费登记」的落地形态）/ **MongoDumpTarget（MongoDB 连接信息 + 临时密码文件，v2.0 新增，D-17）**；凭据明文不出其域；**v2.4：+RestoreStream（MySQL/MariaDB 覆盖导入通道——提供方已登记 api-database-mgmt.md v2.10 §4.10 / §5.1，Gate 1 订正 W-02，D-25）；PgDumpTarget（v2.3）与 MongoDumpTarget / DumpStream 在还原侧复用（快照转储与 PostgreSQL / MongoDB 导入）** |
| AuditService.Record（消费） | account-auth 提供 | R-03 审计写入（D-09 口径）；v2.0：启用/停用同事务 |
| CronTabGateway / CronLogSource / JobRunner / BackupScheduler / BackupExecutor（+MongoDumper，v2.0） | 本模块内进程内契约 | cronx/backupx 适配器承载（3.2，R-08）；调度器仅对启用中任务判定到期 |

本模块无对外 OHS 服务契约——服务消费终模块+被引用方（db_instance 引用经 database-mgmt 契约解析，1.5）。

### 5.2 SQL 清单

| # | SQL | 场景 |
|---|-----|------|
| 1 | INSERT INTO backup_job(..., enabled) / SELECT by id / by name / LIST | 任务 CRUD（I-06 唯一索引；v2.0：INSERT 恒写 enabled=1，LIST 与 detail 读出 enabled） |
| 2 | UPDATE backup_job SET 全量定义列（不含 enabled）, updated_at=? WHERE id=? | 整体替换（值对象替换语义；v2.0：enabled 保持原值） |
| 3 | DELETE FROM backup_job WHERE id=? | 任务删除（run 不级联，D-12） |
| 4 | INSERT INTO backup_run(job_id, job_name, trigger, status='running', started_at) | 执行创建（I-01 冲突→CB_006/调度跳过） |
| 5 | UPDATE backup_run SET status=?, finished_at=?, artifact_path=?, artifact_size=?, files=?, error_message=? WHERE id=? AND status='running' | 终态一次性转移（I-02：仅 running 可转移） |
| 6 | DELETE FROM backup_run WHERE job_id=? AND id < (SELECT MIN(id) FROM (SELECT id FROM backup_run WHERE job_id=? AND status='success' ORDER BY id DESC LIMIT ?)) | 轮转清理（D-09：保留最近 N 条 success，更早记录全删；与终态回写同事务） |
| 7 | SELECT 带筛选分页（job_id?/status?/trigger?/时间窗）ORDER BY id DESC | 历史检索 |
| 8 | SELECT id, status, trigger, started_at, finished_at FROM backup_run WHERE job_id=? ORDER BY id DESC LIMIT 1 | 最近执行结论读时派生（D-11，job/list 与 job/detail 子查询） |
| 9 | UPDATE backup_run SET status='failure', finished_at=?, error_message='面板重启中断' WHERE status='running' | 启动恢复编排（D-08，进程启动时） |
| 10（v2.0） | UPDATE backup_job SET enabled=?, updated_at=? WHERE id=? | 启用/停用（与审计同事务，R-03；D-16） |
| 11（v2.0） | SELECT ... FROM backup_job WHERE enabled=1 | 调度 tick 取参与调度的任务（亦可全量读取后在内存跳过停用任务——语义以 I-11 为准） |
| 12（v2.4） | INSERT INTO restore_run(run_id, job_id, job_name, rollback_of, status='running', requested_by, sources, started_at) | 还原 / 回退创建（I-13 冲突→CB_013；与审计 backup_restore_started / backup_restore_rolled_back 同事务） |
| 13（v2.4） | UPDATE restore_run SET sources=? WHERE id=? AND status='running' | 逐源进度写入（进行中；仅 running 记录可更新，快照清单随源处理逐项补入） |
| 14（v2.4） | UPDATE restore_run SET status=?, sources=?, error_message=?, finished_at=? WHERE id=? AND status='running' | 终态一次性转移（I-14：仅 running 可转移；与审计 backup_restore_finished 同事务） |
| 15（v2.4） | SELECT 带筛选分页（job_id?/run_id?/status?/rollback_of IS NOT NULL?/时间窗）ORDER BY id DESC；SELECT by id | 还原记录检索与详情 |
| 16（v2.4） | UPDATE restore_run SET sources=? WHERE id=? AND status<>'running' | 快照状态更新：手动删除置 deleted（与审计 backup_snapshot_removed 同事务）/ 到期清理置 expired（与审计 backup_snapshots_expired 同事务） |
| 17（v2.4） | UPDATE restore_run SET status='failure', finished_at=?, error_message='面板重启中断' WHERE status='running' | 启动恢复（解除 I-13 全机互斥；与审计 backup_restore_finished〔failure〕同事务） |
| 18（v2.4） | SELECT COUNT(*) FROM restore_run WHERE run_id=? | backup-run/detail 的 restoreCount 读时派生 |

### 5.3 DDL

**现行结构（v2.0）**=迁移 006 建表 + 迁移 **021_cron_backup_job_enabled.sql** 加列后的终态；006 文件不改（迁移只追加、按文件名登记于 schema_migrations）。

```sql
CREATE TABLE IF NOT EXISTS backup_job (
  id              INTEGER PRIMARY KEY AUTOINCREMENT,
  name            TEXT    NOT NULL UNIQUE,
  source_items    TEXT    NOT NULL,              -- JSON 值集合：[{type:'site_dir',path}|{type:'database',instanceId,database?}]
  target_type     TEXT    NOT NULL CHECK (target_type IN ('local','rsync')),
  target_config   TEXT    NOT NULL,              -- JSON：{path} | {host,user,port,path}（无凭据字段，D-06）
  retention_count INTEGER NOT NULL CHECK (retention_count BETWEEN 1 AND 100),
  schedule_cron   TEXT    NOT NULL,              -- 五段表达式（宏已归一化，D-03）
  enabled         INTEGER NOT NULL DEFAULT 1,    -- v2.0（迁移 021）：1=启用 0=停用；调度参与标记，非状态机（D-16）
  created_at      DATETIME NOT NULL,
  updated_at      DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS backup_run (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  job_id        INTEGER NOT NULL,                -- 弱引用（无 FK，D-12：任务删除后历史留存）
  job_name      TEXT    NOT NULL,                -- 冗余快照（I-03）
  trigger       TEXT    NOT NULL CHECK (trigger IN ('cron','manual')),
  status        TEXT    NOT NULL DEFAULT 'running' CHECK (status IN ('running','success','failure')),
  started_at    DATETIME NOT NULL,
  finished_at   DATETIME,
  artifact_path TEXT,
  artifact_size INTEGER,
  error_message TEXT,
  files         TEXT                             -- JSON：[{name,size}]（success 时写，I-04）
);
CREATE INDEX IF NOT EXISTS idx_run_job    ON backup_run(job_id, id DESC);
CREATE INDEX IF NOT EXISTS idx_run_status ON backup_run(status);
CREATE UNIQUE INDEX IF NOT EXISTS idx_run_running ON backup_run(job_id) WHERE status='running';  -- I-01 执行互斥（D-08）
```

**v0.8.0 回填（v2.4）**：迁移 `032_cron_backup_s3.sql`（v0.8.0 落码）已在事务内重建 backup_job 表并把 target_type 的 CHECK 扩为 `IN ('local','rsync','s3')`（列集与 021 之后一致，只放宽目标类型）；上面 SQL 块为 v2.0 时点快照，现行 target_type CHECK 以 032 为准。S3 目标字段级契约（create / update 请求 `targetConfig{endpoint,bucket,region,accessKey,secret}` 与 detail s3 回显 `{endpoint,bucket,region,accessKey,secretSet?}`）已在 **v2.5（B5 文档同步，2026-12-21）** 完成（D-27 / 4.1.4 / I-10 / 5.3 同步；v2.4 回填中误列的 `prefix` / `region?` 已订正）。

**迁移 021_cron_backup_job_enabled.sql（v2.0 新增，文件 `backend/internal/store/migrations/021_cron_backup_job_enabled.sql`；编号 021 为 D0 报告 §4 预分配给批4 cron-backup 的迁移号）**：

```sql
-- 021 · cron-backup v0.7 增量（C1 备份任务启停）：backup_job 加列 enabled。
-- ADD COLUMN 型（无表重建）：存量任务一律置为启用（DEFAULT 1），升级前后调度行为一致。
-- 重复执行由 schema_migrations 版本登记挡住（SQLite 重复 ADD COLUMN 会报错，Migrate 不会二次进入）。
ALTER TABLE backup_job ADD COLUMN enabled INTEGER NOT NULL DEFAULT 1;
```

**升级测试要求（B/F 阶段须落实，沿 store/migrate_test.go 先例）**：

| # | 用例 | 通过标准 |
|---|------|---------|
| U1 | 带数据升级：以 006 建库 → 插入 ≥2 条 backup_job（含 source_items/target_config JSON、不同 target_type）与 ≥2 条 backup_run（success/running 各一）→ 执行 Migrate（跑至 021） | `PRAGMA table_info(backup_job)` 含 enabled（NOT NULL、dflt_value=1）；存量 job 行 enabled 全为 1，其余列逐值不变；backup_run 行数与内容不变；idx_run_running 部分唯一索引仍在 |
| U2 | 幂等重放：U1 之后再次执行 Migrate | 021 不再执行（schema_migrations 已登记 `021_cron_backup_job_enabled`）；无「duplicate column name」错误 |
| U3 | 全新安装：空库一次 Migrate 至最新 | 建表成功；新建任务 enabled 落库为 1 |
| U4 | 自增序号 | 本迁移为 ADD COLUMN 型、无表重建——sqlite_sequence 不受影响，无需迁移序号（对照 010/011/016~018 表重建型「显式拷贝 id」的要求，本迁移不适用） |
| U5 | 行为回归（service 层） | 升级后调度 tick 对存量任务照常判定到期；disable 后不再触发、enable 后自当时刻重算下次触发；run 接口对停用任务仍可用 |

**迁移 036_cron_backup_restore_run.sql（v2.4 新增，文件 `backend/internal/store/migrations/036_cron_backup_restore_run.sql`；编号 036 为 d0-clarification-v081-2026-12-20.md §4 预分配给 B1 的首个迁移号——纯建新表 + 三索引，无表重建；尚未落码，DDL 为设计预分配）**：

```sql
-- 036 · cron-backup v0.8.1 增量（备份自动还原，ADR-035）：还原记录表。
-- 纯建新表：backup_job / backup_run 不变。全机单还原由部分唯一索引承载（D-23）。
CREATE TABLE IF NOT EXISTS restore_run (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  run_id        INTEGER NOT NULL,                 -- 来源 backup_run.id（弱引用，无 FK：来源被轮转删除后记录保留，D-21）
  job_id        INTEGER NOT NULL,                 -- 来源任务标识快照
  job_name      TEXT    NOT NULL,                 -- 来源任务名快照
  rollback_of   INTEGER,                          -- 非空=回退记录，指向被回退的还原记录（D-22）
  status        TEXT    NOT NULL DEFAULT 'running'
                CHECK (status IN ('running','success','partial','failure')),   -- restore_run_status
  requested_by  TEXT    NOT NULL,                 -- 发起者用户名快照
  sources       TEXT    NOT NULL,                 -- JSON：逐源还原结果 + 恢复前快照清单（4.4.1）
  error_message TEXT,
  started_at    DATETIME NOT NULL,
  finished_at   DATETIME
);
CREATE INDEX IF NOT EXISTS idx_restore_run  ON restore_run(run_id);
CREATE INDEX IF NOT EXISTS idx_restore_job  ON restore_run(job_id, id DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_restore_running
  ON restore_run(status) WHERE status='running';  -- I-13 全机单还原（D-23）：status='running' 的行至多一条
```

**升级测试要求（迁移 036，B 阶段须落实，沿 store/migrate_test.go 先例）**：

| # | 用例 | 通过标准 |
|---|------|---------|
| U6 | 带数据升级：以现行迁移建库 → 插入 backup_job / backup_run 各 ≥2 行 → 执行 Migrate（跑至 036） | restore_run 表与三索引建成；backup_job / backup_run 行数与内容逐值不变；idx_restore_running 部分唯一索引存在 |
| U7 | 互斥约束：并发插入两条 status='running' | 第二条 INSERT 违反唯一约束失败；插入第二条 success 不受影响 |
| U8 | 幂等重放：U6 之后再次执行 Migrate | 036 不再执行（schema_migrations 已登记 `036_cron_backup_restore_run`）；无错误 |
| U9 | 全新安装：空库一次 Migrate 至最新 | 建表成功；与带数据升级后的表结构一致 |
| U10 | 行为回归（service 层） | 启动恢复把孤儿 running 还原记录置 failure 后互斥解除；快照到期清理只改 sources 内状态不改记录 status |

## 6. 更新记录

### 6.1 变更记录

| 版本 | 日期 | 变更类型 | 变更摘要 | 目标节号 |
|------|------|---------|---------|---------|
| v1.0 | 2026-11-14 | initial | 首次生成：15 个 HTTP 接口（/cron/{job,log,backup-job,backup-run}/*：GET 6——readonly 可用 4[list×2/run×2/tail]、admin 专属 GET 1[download]；POST 9=admin+CSRF）+ 2 表 DDL（backup_job/backup_run，含 I-01 部分唯一索引）+ 5 进程内契约（CronTabGateway/CronLogSource/JobRunner/BackupScheduler/BackupExecutor）+ 1 消费契约正式登记（DbGateway.DumpDatabase，database-mgmt 预告兑现）+ 9 错误码（CB_001~009，复用 AUTH 码族）+ 5 枚举引用（池中 D2 定稿）+ 10 审计动作码；D-01~D-14 设计决策逐项关闭 prd-cron-backup.md 待对齐-1~-9；无旧版对比 | — **代码对齐订正（不升版本，2026-12-01）**：错误码表「说明」列的用户可见文案逐字对齐 backend/internal/errcode 现行消息（提交 c9312a3 文案净化 + v0.7 新增码；语义注记、data 字段与行为约定全部保留）；契约与行为零变化|
| v2.0 | 2026-11-30 | interface_added / table_changed（field_added）/ rule_changed | v0.7 版本迭代增量（d0-clarification-v0.7-iteration-2026-11-30.md 批4：B2/C1/C2，prd-cron-backup.md v1.1，D1 三文档 v1.1）：**①interface_added +3 接口（总 15→18：GET 7/POST 11）**——GET /cron/backup-job/detail（admin+readonly，任务完整定义=编辑回填唯一来源，D-15）、POST /cron/backup-job/enable 与 /disable（admin+CSRF，幂等启停，D-16）；**②table_changed/field_added**——backup_job +enabled 列（INTEGER NOT NULL DEFAULT 1，迁移 021_cron_backup_job_enabled.sql，ADD COLUMN 型；带数据升级/幂等重放/全新安装/自增序号/行为回归五项升级测试要求见 5.3）；**③rule_changed**——list 响应项 +enabled 与 sourceSummary[].engine、nextFireAt 停用恒 null；create/update 校验 +可备份引擎门槛 I-12（Redis 实例与 socket 方式 MongoDB 实例保存即拒，D-18）；update 不含 enabled；run 对停用任务可用（I-11）；调度器仅对启用中任务判定到期（D-13 修订）；run detail sources[] +engine、files 含 mongo-*.archive.gz（D-10/D-17）；**④消费契约补登+扩展**——BackupInstanceGateway（InstanceArchive 扩返回连接方式 / DumpStream·DatabaseNames 补登 / MongoDumpTarget 新增：MongoDB 连接信息 + 0600 临时密码文件，明文不出 database-mgmt），1.5/3.2/4.1.5/4.2.5/5.1 同步（database-mgmt 侧登记见 api-database-mgmt.md v2.5 §4.10）；**⑤新增设计决策 D-15~D-18**、不变量 I-11/I-12、编排 +启停编排、领域服务 +BackupEligibilityRule/MongoDumper、仓储契约 +SetEnabled、SQL +2（#10 启停/#11 调度取数）；审计动作码 +2（backup_job_enabled/backup_job_disabled，共 12）；**⑥枚举**——零新增，+1 引用（db_engine，database-mgmt 定稿）；**⑦错误码**——零新增（复用 CB_001/CB_004）；**⑧配置键**——+cron.mongodump_bin（默认 "mongodump"，环境变量 DOUGONG_MONGODUMP_BIN，重启生效）；route 注册顺序：detail 归入读组 A（两角色），enable/disable 归入写组（admin+CSRF） | 1.1 / 1.2 / 1.3（D-10·D-13 修订，D-15~D-18 新增）/ 1.4 / 1.5 / 2.1 / 2.2 / 2.3 / 3.2 / 3.3 / 3.4 / 4.1.1 / 4.1.2 / 4.1.4 / 4.1.5 / 4.2.1 / 4.2.2 / 4.2.4 / 4.2.5 / 5.1 / 5.2 / 5.3 / 6.1 |
| v2.1 | 2026-11-30 | rule_added（跨模块登记） | 跨模块同步（来自批3 service-mgmt v1.1：api-service-mgmt.md D-10 服务日志读取通道 adapter/journalx）：**①rule_added**——既有配置键 cron.journalctl_bin（默认 "journalctl"，环境变量 DOUGONG_JOURNALCTL_BIN，重启生效）登记为跨模块共用：亦供 service-mgmt 的服务日志读取通道（adapter/journalx）使用，同键同默认值、service-mgmt 不另设键，改配须两模块一并回归；3.2 CronLogSource 行补键名、+「journalctl 二进制」依赖行，3.4 配置项表补登该既有键（标题改「v2.0 新增 + v2.1 补登既有键」）；**②接口 / 错误码 / 枚举 / 表 / 迁移 / 配置键数量均不变**（无新增配置键——该键为既有键补登）；M1~M5 结论不变；**同日收尾订正（不升版本）**：文档头「接口规约」由「无激活技术栈」改为 go-vue3 栈规约现状口径（沿 api-docker-mgmt.md / api-firewall.md 先例；接口 / DTO / 错误码零变更）；**Gate 1 订正（不升版本，2026-11-30）**：W-02——「输入」行 domain-model 的「聚合文档待同步项」改为已同步（聚合文档已含 backup_job.enabled，迁移 021；版本指针归主会话全局订正）；W-03——D-18 中 socket 方式 MongoDB 备份由「待裁决」改为**已裁决不支持**（D0 §8.1）；W-05——4.3.4 GET /cron/job/list 与 3.4 错误码段写明**主机无 crontab 时返回空列表（HTTP 200 / code 0），不返回 INTERNAL、不新增通道类错误码**（现行实现上抛 INTERNAL 为代码缺陷，归 v0.7 代码阶段修复，D0 §8.3），写接口失败语义不变；**审计动作码补登（Gate 1 收尾）**——3.4 业务常量补 `backup_run_interrupted`（**标记中断的备份任务**：面板启动时把上次未跑完的备份置为失败并留痕；category=change、source=system、actor=system、object_type=backup_run、object_id="all"、detail={count, message:"面板重启中断"}），动作码 12→13；2.3 启动恢复编排补该动作码（此前仅代码声明 service/cronback/consts.go、文档未登记） | 2.3 / 3.2 / 3.4 / 6.1 |

| v2.2 | 2026-12-15 | field_added | 计划任务表达式人话（D-19）：GET /cron/job/list 的 items 与 systemEntries.cronDFiles[].entries 增加 description；POST /cron/job/validate 成功 data 增加 description。与 ParseCronExpr 同一套语义，解析失败为空串。零新接口、零 DDL、零错误码。备份任务接口不变。 | 1.3、4.3.4、6.1 |
| v2.3 | 2026-12-19 | rule_added / enum_value_added / field_added | v0.8.0 重发增量——PostgreSQL 备份源（输入 d0-clarification-v080-r2-2026-12-19.md §2；用户拍板：与 MySQL 同口径，选库或留空=整实例）：**可备份引擎门槛扩 postgres**（D-18 修订 + I-12：engine=postgres 且 connMode=tcp 放行，socket 方式 CB_001 保存即拒）；**新增 D-20**（执行边界：PgDumpTarget 消费契约〔临时密码文件 + PGPASSFILE〕、pg_dump 参数数组执行、产物 `db-{实例名}-{库名}.sql.gz`、缺失/过旧/未就绪失败原因可辨）；**消费契约扩展**——BackupInstanceGateway.DatabaseNames 扩 postgres（滤系统库）；**配置键 +cron.pg_dump_bin**（默认 "pg_dump"，DOUGONG_PG_DUMP_BIN）；**枚举 db_engine +postgres**（enum_value_added，database-mgmt v0.8 定稿）；零新 HTTP 接口/零 DDL/零新错误码；M1~M5 增量重跑通过 | 1.3（D-18 修订、D-20 新增）/1.5/3.2/3.4/4.1.1/6.1 |
| v2.4 | 2026-12-20 | interface_added / table_added / state_added / rule_added / enum_added / field_added | v0.8.1 B1 增量——备份自动还原（输入 d0-clarification-v081-2026-12-20.md §1.1 第 1 项 / §3 / §4、prd-cron-backup.md v1.3、ADR-035 设计默认**待用户复核**）：**①interface_added +6 接口（总 18→24：GET 10 / POST 14）**——新增资源 backup-restore：GET /cron/backup-restore/preview（admin，预检阻断项 / 提醒项）、POST /cron/backup-restore/execute / rollback / snapshot-delete（admin+CSRF，强确认=执行记录 / 还原记录编号）、GET /cron/backup-restore/list / detail（admin+readonly）；**②table_added + state_added**——restore_run 表（迁移 036 纯建表 + 三索引，idx_restore_running 部分唯一索引承载全机单还原 I-13）与状态机 running → success / partial / failure（4.4.2）；**③rule_added**——D-21 还原入口与来源限定 / D-22 恢复前快照（保留 7 天、可回退）/ D-23 全机单还原 / D-24 站点目录同盘暂存换入 / D-25 数据库还原分工（MySQL·MariaDB 经 RestoreStream、PostgreSQL 删库重建、MongoDB mongorestore --drop）/ D-26 异步执行与终态判定 / D-27 S3 目标回填与产物取回（含 S3 代际轮转缺陷登记）；不变量 I-13~I-16；编排 +还原 / 回退 / 快照清理，启动恢复编排扩 restore_run；**④field_added**——GET /cron/backup-run/detail 响应 +restorable / restoreCount（additive）；**⑤enum_added**——restore_run_status（4 值）、restore_item_status（5 值）；backup_target_type +s3 回填（v0.8.0 落码，迁移 032）；**⑥错误码 +6**（CB_010~015）；**⑦配置键 +2**（cron.mongorestore_bin、cron.psql_bin）；**⑧审计动作码 +5**（backup_restore_started / backup_restore_finished / backup_restore_rolled_back / backup_snapshot_removed / backup_snapshots_expired，共 18）；**⑨消费契约**——database-mgmt RestoreStream（新，待 api-database-mgmt.md 登记），PgDumpTarget / MongoDumpTarget / DumpStream 还原侧复用；SQL +7（#12~#18）；升级测试要求 U6~U10；v0.8.0 已落码的 S3 目标在依赖处最小回填（1.2 / 1.5 / 3.2 / 3.4 / 4.1.1 / 5.3），完整对齐归 B5；M1~M5 增量自查见本文档归档说明 | 1.1 / 1.2 / 1.3（D-20 修订，D-21~D-27 新增）/ 1.4 / 1.5 / 2.1 / 2.2 / 2.3 / 3.1 / 3.2 / 3.3 / 3.4 / 4.1.1 / 4.2.4 / 4.4（新增）/ 5.1 / 5.2 / 5.3 / 6.1 |
| v2.5 | 2026-12-21 | rule_added / field_added（文档口径对齐） | **B5 文档同步（D0 §1.2）：S3 兼容目标字段级契约补登**（v0.8.0 已落码，以代码为准）：①D-27 订正 target_config 形态为 `{endpoint, bucket, region, accessKey, secretEnc}`（去掉误列 `prefix`——前缀为每代际运行时字段；region 必填）+ 请求 `secret` / detail `secretSet?` 语义 + 五项字段校验与错误字段名；②4.1.4 create/update/detail 详情补 S3 形态与编辑留空沿用密文语义；③I-10 / 4.1.1 不变量 / 5.3 DDL 注释同步；④3.3 补登权限键映射 backup.view / backup.manage / backup.restore（对齐 account-auth v2.12 §D 与 B4 代码现况）；⑤1.2 / 5.3 v2.4 回填注记闭环；零新增接口 / 零新错误码 / 零 DDL 变更 | 1.2 / 1.3（D-27）/ 3.3 / 4.1.1 / 4.1.4 / 5.3 / 6.1 |
| v2.5（Gate 1 订正，不升版本；B5 文档同步） | 2026-12-21 | rule_changed（文档口径订正） | **Gate 1 订正（05-reports/gate1-v081-B5-2026-12-20.md，用户裁定 2026-12-21）**：**W-08**——现况描述旧守卫名 RoleRequired → RequirePerm（权限键见 3.3）（1.4 / 5.1）；头部最后更新同步；零接口 / 零错误码 / 零 DDL / 零枚举变更 | 1.4 / 5.1 |
| v2.4（Gate 1 订正，不升版本） | 2026-12-21 | rule_added / rule_changed | Gate 1 WARN/INFO 订正落实（05-reports/gate1-v081-B1-2026-12-20.md，用户裁定 2026-12-21）：**W-02**——RestoreStream 提供方最小登记已落 api-database-mgmt.md v2.10 §4.10 / §5.1，D-25 / 1.5 / 3.2 / 4.4.5 / 5.1 五处「待 api-database-mgmt.md 登记」措辞改为已登记并指向新位置；**W-03**——3.4 业务常量补一句：v2.4 五个审计动作码已登记 api-account-auth.md v2.9 §3.4 字典（前端 AUDIT_ACTION_TEXT 同步归 B1 前端代码阶段）；**S3 站点目录代际轮转缺陷（用户裁定归 B1 代码阶段顺带修复）**——新增 4.2.6「S3 目标代际轮转修复（v0.8.1）」：修复方向（轮转前计算保留记录的可达对象集合——每个文件取最近一次上传所在代际，只删除不被任何保留记录引用的对象）、涉及既有函数（cleanupArtifacts → deleteS3Run，s3exec.go）、带数据回归测试要求（保留份数 >1 轮转后较新记录预检不缺文件）、不变项（接口 / 错误码 / 表结构不变，不新增子模块编号）；D-27 缺陷登记的归属措辞同步；**W-08①**——3.2 存储行「两表」改三表（+restore_run 迁移 036）、4.1.1 I-12 括注补 postgres（v2.3）、1.4 / 2.1 db_instance 引用范围补 PostgreSQL、2.3 执行编排补 pg_dump 分支与 S3 目标产物写入分支；**I-08**——CB_013 定义行注明 snapshot-delete 场景 data.reason=restore_running 与 data.runningRestoreRunId 两种形状按场景并存；ADR-035 设计默认经用户 2026-12-21 确认。零新接口 / 零新错误码 / 零枚举 / 零 DDL 变更 | 1.4 / 1.5 / 2.1 / 2.3 / 3.2 / 3.4 / 4.1.1 / 4.2.6（新增）/ 4.4.5 / 5.1 / 6.1 |
| v2.6 | 2026-12-25 | rule_added / event_added（OHS 提供方登记） | migration 跨模块契约登记（B.2-5，Gate 1 W-05 用户拍板，api-migration.md v1.0 §4.5）：`BtCronImporter { ImportBtCronJobs(ctx, []BtCronImport) ([]CronImportResult, error); RemoveImportedCronJob(ctx, signature string) error }`；`BtCronImport{Mode adopt_existing/import_panel_task, Name, Expr, Command, Remark, Signature, DependsOnPanelPath}`；`CronImportResult{ItemID, Result, TaskSignature, Reason}`；既有 root crontab 宝塔条目补来源/元数据不重复写，面板内任务等价命令导入；幂等按签名；回滚仅移除本次导入条目；`cron_source` 不扩值；零 HTTP / DDL / 错误码 / 枚举变更；详见增量 v2.6 | 1.5 / 3.2 / 5.1 / 6.1 |

### 6.2 变更类型词汇表

| 变更类型 | 含义 | 需要目标节号 |
|---------|------|------------|
| `initial` | 首次生成 | 否 |
| `structural` | 章节增删/重组 | 否 |
| `table_added` / `table_changed` | 新增/变更数据表 | 是 |
| `field_added` / `field_changed` / `field_removed` | 字段增删改 | 是 |
| `enum_added` / `enum_value_added` / `enum_value_changed` | 枚举增删改 | 是 |
| `interface_added` / `interface_changed` / `interface_removed` | 接口增删改 | 是 |
| `state_added` / `state_changed` / `flow_added` / `flow_changed` | 状态/流转增删改 | 是 |
| `rule_added` / `rule_changed` | 规则增删改 | 是 |
| `event_added` / `event_changed` | 领域事件增删改 | 是 |

### 6.3 版本号规则

语义化版本：vMAJOR.MINOR——结构/接口增删改升 MAJOR；字段/枚举/规则微调升 MINOR；本文档随模块迭代在 6.1 追加行。

## 增量 v2.6（2026-12-25）：migration 跨模块契约登记（B.2-5）

> 依据 api-migration.md v1.0（D-07 / §4.5 B.2-5）与 D1 AA 附录B.2；2026-12-25 用户拍板（Gate 1 W-05）同步登记。本节为权威增量（1.5 / 3.2 / 5.1 的 migration 提供登记以本节为准）；**零新 HTTP 接口 / 零 DDL / 零迁移 / 零错误码 / 零枚举**（`cron_source` 不扩值：仍为 panel / existing）。

### A. 计划任务接管登记/导入 OHS（B.2-5）

- **契约（提供方登记，迁移侧消费）**：`BtCronImporter { ImportBtCronJobs(ctx, []BtCronImport) ([]CronImportResult, error); RemoveImportedCronJob(ctx, signature string) error }`
- `BtCronImport{Mode string /* adopt_existing / import_panel_task */, Name, Expr, Command, Remark, Signature string, DependsOnPanelPath bool}`；`CronImportResult{ItemID, Result, TaskSignature, Reason}`。
- 语义：`adopt_existing` = root crontab 既有宝塔条目补全迁移来源/元数据（不重复写入；`cron_source` 不扩值，迁移来源标注经备注/来源注释承载）；`import_panel_task` = 面板内未落 crontab 任务按等价命令导入（保留原命令并标注）；幂等按任务签名；回滚仅移除本次导入创建的条目（既有条目仅撤销标注，不删原条目）；`DependsOnPanelPath=true` 供迁移残留清理的依赖检测只读消费。
- 调用点：迁移 apply 阶段④ 计划任务接管登记/导入；迁移回滚仅移除本次导入条目。
