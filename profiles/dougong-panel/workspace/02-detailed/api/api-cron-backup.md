# 斗拱面板 计划任务与备份（cron-backup）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v2.3 |
| 状态 | 稳定 |
| 最后更新 | 2026-12-19（v2.3 rule_added / enum_value_added：PostgreSQL 备份源——database 源引擎门槛扩 postgres（仅 TCP 连接方式；socket 保存即拒）；新增 PgDumpTarget 消费契约（临时密码文件 + PGPASSFILE）与 pg_dump 执行分支（D-20）；配置键 +cron.pg_dump_bin；db_engine 枚举 +postgres；DatabaseNames 扩 postgres）；2026-12-15（v2.2 field_added：计划任务列表与表达式校验增加 description 人话，与既有五段解析同一套语义）；2026-11-30（v2.1 跨模块登记：cron.journalctl_bin 亦供 service-mgmt 服务日志读取通道使用——3.2 依赖行 + 3.4 配置项补登既有键；接口 / 表 / 迁移 / 配置键数量均不变） |
| 输入 | prd-cron-backup.md v1.1（完备性复检通过 G 5/5·T 适用 6/6·N 4/4）、domain-model.md v1.14（backup_job 行原「无启停开关 OUT」备注**已同步**——聚合文档已含启用标记 enabled 列〔迁移 021〕；domain-model 版本指针由主会话全局订正）、d0-clarification-cron-backup.md、d0-clarification-v0.7-iteration-2026-11-30.md（v0.7 迭代 D0 报告，批4 条目 B2/C1/C2）、D1 三文档 v1.1；**v2.1 跨模块输入**：api-service-mgmt.md v1.1（D-10 服务日志读取通道复用配置键 cron.journalctl_bin） |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3；**2026-11-30 订正**——本格原写「无激活技术栈（ACTIVE_STACKS 为空）——按通用 REST/JSON 契约设计」，与 profile 已激活 go-vue3 的现状不符）；认证=HttpOnly Cookie 会话 + CSRF token（R-02，复用 account-auth）；鉴权=RBAC 两角色边界矩阵（ADR-018）；路径沿项目三段式 `/cron/{resource}/{action}`（G1-08）、读 GET / 写 POST；与 api-account-auth.md 同一响应/错误码契约 |

## 1. 模块设计概述

### 1.1 业务背景及目标

计划任务与备份是斗拱面板 M8 里程碑模块：解决「自托管运维者如何接管既有 cron 定时任务并以面板统一治理备份」的问题——计划任务线接管 root crontab（读写唯一域+系统预置位只读，D1 口径-1），提供任务 CRUD、表达式校验预览、cron 执行日志尾部、面板代执行的手动触发；备份线提供 backup_job 定义（源=站点目录+数据库实例/库、目标=本地/rsync、保留份数、调度）、面板内置调度器定时执行与立即执行（与系统 cron 解耦不写 crontab，D1 口径-2）、backup_run 执行历史（running→success/failure，ADR-016）与产物下载、按保留份数轮转清理（R-11）。服务对象：管理员（admin，全部变更/触发/下载）、只读用户（readonly，全部查看，ADR-018）。**v2.0 增量（2026-11-30，v0.7 迭代 D0 报告批4）**：①备份任务增启用/停用（停用不参与调度、仍可立即执行；backup_job 加列，迁移 021）；②新增备份任务详情读接口（两角色，编辑回填的唯一来源）；③备份源扩展至 MongoDB 实例——本模块以 mongodump 归档，连接信息与登录信息由 database-mgmt 进程内读契约提供（还原不在本轮；Redis 实例不作备份源）。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | 计划任务 CRUD/校验预览/日志尾部/手动触发、备份任务 CRUD/**详情/启停（v2.0）**/立即执行/定时调度（仅启用中任务，v2.0）、备份历史/详情/产物下载、保留轮转（R-11）；**数据库源执行按引擎分流（v2.0）：MySQL/MariaDB 取 database-mgmt 导出流；MongoDB 由本模块运行 mongodump 归档** |
| 本模块不做（接口边界） | ① 备份自动还原流程（不做，产物手动下载后自行恢复；v2.0：含 MongoDB 归档还原 mongorestore）；② 云存储目标 S3/OSS、增量/去重备份（二期）；③ 跨服务器 rsync 管理界面（MVP 仅目标地址配置，D-06）；④ ~~备份任务启停开关（二期 OUT-5）~~ → v2.0 纳入（C1）；⑤ cron 服务自身启停（service-mgmt）；⑥ 备份产物日常浏览通道（file-manager，本模块仅按 run 记录下载）；⑦ 站点/数据库实例/库的候选清单接口——复用 site-mgmt `/sites/site/list` 与 database-mgmt `/db/instance/list`、`/db/database/list`（MySQL 族库清单）、`/db/mdb/list`（MongoDB 库清单，v2.0）既有接口（前端表单联动直接消费，本模块不建代理接口）；⑧ cronx/backupx 适配器实现（后端工程，本模块经网关契约消费，3.2）；⑨ v2.0 新增 OUT：Redis 实例备份（RDB/AOF 备份材料未列，不可被选为备份源）、MongoDB 实例登录信息保管与库清单维护（database-mgmt）、mongodump 的安装与版本管理（部署侧） |
| 与存储的关系 | SQLite 单文件（ADR-011）；持久化=backup_job + backup_run 两表（D0 拍板，DDL 见 5.3；v2.0：backup_job +enabled 列，迁移 021）；cron_job 零任务台账不落库（D2 口径-1，crontab 实况投影） |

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
| D-20 | **PostgreSQL 备份执行边界（v2.3；输入 d0-clarification-v080-r2-2026-12-19.md §2）**：database-mgmt 的 BackupInstanceGateway 扩 PostgreSQL 分支——InstanceArchive 已能返回 engine=postgres（v0.8 实例档案）；**DatabaseNames** 扩 postgres 也可用（过滤系统库 postgres / template0 / template1，按名字典序）；**新增 PgDumpTarget(instanceID)** → `{Engine:"postgres", Host, Port, Username, InstanceName, PasswordFile, Release}`（沿 MongoDumpTarget 形态：登录信息由 database-mgmt 解密后写 0600 临时密码文件，pg_dump 经环境变量 `PGPASSFILE` 读取，明文不出其域；文件内容按 libpq 格式 `host:port:*:user:password`）；本模块 backupx 以参数数组运行 `pg_dump --no-password --host=127.0.0.1 --port=P --username=U --dbname=D --no-owner --no-privileges`（-Fp 纯 SQL），stdout 压缩落 `db-{实例名}-{库名}.sql.gz`（与 MySQL 族产物命名同构；整实例项按 DatabaseNames 逐库展开，同 MySQL 族）；进程退出（含失败）后调用 Release；失败原因可辨：未找到 pg_dump / 版本过旧（如需 pg_dump 14 及以上）/ 实例未就绪（database-mgmt 返回原因）/ pg_dump stderr 首行；pg_dump 二进制经配置键 `cron.pg_dump_bin` 解析（默认 "pg_dump"，exec.LookPath） | pg_dump 为外部命令须在调用侧运行；PGPASSFILE 使密码不进 argv 与命令行可见处（临时文件 0600）；与 mongodump 临时密码文件同一「路径跨边界、内容不跨边界」口径（I-15）；纯 SQL 与 mysqldump 产物同类、人工可读；还原不在本轮（prd OUT-1） |

### 1.4 领域对象总览

| 聚合根 | 域内对象/值对象 | 子流程 | 关联领域对象 |
|--------|---------------|--------|-------------|
| backup_job（主数据类） | 备份源清单（1:N 值集合）、备份目标（1:1 值对象）、启用标记（布尔属性，v2.0） | — | db_instance（database-mgmt，源清单 database 项 ID 引用——**全项目首个**，domain-model v1.14 第五部分；v2.0 引用范围限 MySQL/MariaDB 与 MongoDB 实例） |
| backup_run（业务流程类） | — | — | 经 job 间接引用（job_id 弱引用+job_name 快照，D-12） |
| cron_job（通道投影型，无聚合根） | — | — | 无（站点目录项为路径值快照，site 无聚合根 ID） |

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| account-auth | 消费 | OHS：AuditService.Record（R-03，任务 CRUD/启停/触发/下载同事务或紧随写入）；遵奉者：Cookie+CSRF 协议（R-02）+ 只读边界（ADR-018） |
| database-mgmt | 消费（**首个关联领域对象**） | OHS（进程内）**BackupInstanceGateway**（v2.0 正式登记，api-database-mgmt.md §4.10/§5.1）：InstanceArchive（任务保存时实例可备份性校验与显示名解析——v2.0 扩返回连接方式）、DumpStream·DatabaseNames（MySQL 族数据库源导出流与整实例库清单展开——原「DbGateway.DumpDatabase 消费登记」的落地形态，v2.0 补登；**v2.3：DatabaseNames 扩 postgres**）、MongoDumpTarget（MongoDB 连接信息与登录信息——临时密码文件形态，v2.0 新增）、**PgDumpTarget（v2.3 新增：PostgreSQL 连接信息与登录信息——临时密码文件 + PGPASSFILE 形态，D-20）**；实例/库清单经其既有 HTTP 接口由前端联动消费（1.2⑦，v2.0 +`/db/mdb/list`；v2.3 PostgreSQL 库清单走既有 `/db/database/list`）；凭据明文不离开其域（⚠️A18 精神） |
| site-mgmt | 消费 | 站点目录候选经其 `/sites/site/list` 前端联动消费（docRoot 字段）；保存后为路径值快照、不持续引用 |
| rsync 远程目标（用户基础设施） | ACL | backupx 适配器推送（R-08 参数数组；用户主动配置，R-09 例外语义，与 ACME 同判） |
| cron 本机组件 | 数据源与动作通道 | cronx 适配器承载 crontab 读写/日志读取/代执行，经 3.2 网关契约收敛（非外部业务系统，无 ACL 必要） |
| panel-core | 消费其 HTTP 骨架 | 路由挂载 `/cron` |

## 2. 跨聚合根设计

### 2.1 聚合根关系图

```
backup_job 1 ───── * backup_run   （弱引用 job_id + 冗余快照 job_name，D-12；无 FK）
    │ 1:N 备份源清单（值集合）        （任务删除不级联——run 为独立执行事实，ADR-016）
    │ 1:1 备份目标（值对象）
    │ 启用标记 enabled（布尔属性，v2.0——决定是否参与定时调度）
    │ * 消费 db_instance（database-mgmt 聚合根，跨域 ID 引用；限 MySQL/MariaDB 与 MongoDB 实例，v2.0）
    └─ 定义保留份数 N ──驱动──> run 集合的轮转水位（R-11，跨聚合治理规则）
cron_job（无聚合根：crontab 实况投影，零台账）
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
| I-10 | target_config 与 target_type 匹配（local 必 path、rsync 必 host+user+path） | CB_001 |
| I-11（v2.0） | enabled=false 的任务不产生 trigger=cron 的 run（调度器不对其判定到期）；trigger=manual 的 run 不受 enabled 约束；启停不改变在途 run | 调度器 tick 过滤（D-13/D-16）；结构保证（run 接口不读 enabled） |
| I-12（v2.0） | source_items 的 database 项仅引用可备份实例：engine ∈ {mysql, mariadb}，或 engine=mongodb 且 conn_mode=tcp，或 engine=postgres 且 conn_mode=tcp（v2.3） | 保存时 InstanceRefChecker 校验（CB_001，D-18）；执行期实例变为不可备份（如引擎/连接方式纠正）→ run.failure 如实记录 |

### 2.3 跨聚合根编排

| 编排 | 触发 | 步骤 |
|------|------|------|
| 执行编排（定时/立即共用） | 调度 tick 到期（D-13，仅启用中任务）/ POST run（D-07，启用与停用任务均可） | 互斥检查（I-01）→ INSERT run(running, trigger) → BackupExecutor 逐源执行（site_dir=tar 打包 / database 项按引擎分流：mysql·mariadb=DbGateway 导出流逐库 gzip、mongodb=取 MongoDumpTarget → mongodump 参数数组归档 → Release 删除临时密码文件，R-08）→ 产物写目标（本地/rsync）+ manifest（sources[] 含 engine）→ 同事务（终态回写 + 轮转 DELETE + audit backup_rotated〔成功时〕+ audit backup_run_triggered〔手动时〕）→ 产物清理（事务后，失败重试收敛，D-09） |
| 启停编排（v2.0） | POST enable / disable | 读 job（CB_004）→ 标记已一致则无操作返回 → UPDATE backup_job SET enabled=?, updated_at=? → 审计 backup_job_enabled/backup_job_disabled（与写库同事务，R-03）→ 调度器下一 tick 自然按新标记判定（启用任务自当时刻重算下次触发、停用任务不再触发）；在途 run 不受影响 |
| 启动恢复编排 | 面板进程启动 | 扫描 status=running 的孤儿记录（进程已死）→ 置 failure（error=面板重启中断）+ 审计 `backup_run_interrupted`（source=system，detail={count, message}；Gate 1 补登动作码）——否则 I-01 互斥永久堵塞该任务（D-08） |
| 任务删除编排 | POST delete | 删除 backup_job 行（run/产物不级联，FR-09）→ 审计；调度器下一 tick 自然不再触发 |
| 手动触发编排（cron 侧） | POST trigger | jobKey 寻址读 crontab 原文 → JobRunner 代执行（120s 超时，D-05）→ 审计（结果=exitCode/timedOut） |

## 3. 应用/基础设施层设计

### 3.1 接口规范

| 项 | 规范 |
|----|------|
| 路径格式 | `/cron/{resource}/{action}` 三段式；资源：job / log / backup-job / backup-run |
| HTTP 方法 | 读=GET，写=POST；validate 为计算服务用 POST（表达式串不以查询串承载，D-03）；download 为 GET 流式（file-manager D-16 流式响应账同判） |
| 响应格式 | `{"code": 0, "message": "ok", "data": {...}}`；分页 data=`{items, total}`（公共约定）；log/tail 为 200+纯文本；download 为 200+文件流（Content-Disposition: attachment） |
| 时间格式 | ISO-8601 UTC（公共约定） |
| 认证/CSRF | HttpOnly Cookie 会话 + `X-CSRF-Token`（POST 必须；GET 豁免）——复用 account-auth 中间件链（AuthRequired → CsrfGuard → RoleRequired） |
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
| SQLite (modernc.org/sqlite) | 存储 | backup_job/backup_run 两表（5.3；v2.0：backup_job +enabled 列，迁移 021）；轮转与终态回写同事务（D-09） |
| mongodump 二进制（配置键 cron.mongodump_bin） | 外部命令通道 | exec.LookPath 解析（默认 "mongodump"，可绝对路径）；仅 MongoDB 源执行时调用；缺失/版本过旧按执行失败如实记录（D-17）；本模块不安装、不升级该二进制 |
| pg_dump 二进制（配置键 cron.pg_dump_bin，v2.3） | 外部命令通道 | exec.LookPath 解析（默认 "pg_dump"，可绝对路径）；仅 PostgreSQL 源执行时调用；缺失/版本不适按执行失败如实记录（D-20）；本模块不安装、不升级该二进制 |
| journalctl 二进制（配置键 cron.journalctl_bin，既有键） | 外部命令通道（**跨模块共用，v2.1 登记**） | exec.LookPath 解析（默认 "journalctl"，可绝对路径）；本模块 cron 日志尾部读取时调用，缺失或查询失败按 D-04 降级到文件源；**cron.journalctl_bin 亦供 service-mgmt 的服务日志读取通道（adapter/journalx）使用**（api-service-mgmt.md v1.1 D-10：GET /services/unit/logs，main 装配期注入）——同一键、同一默认值与环境变量 DOUGONG_JOURNALCTL_BIN，service-mgmt 不另设键；改配须两个模块一并回归 |

### 3.3 权限模型

角色：admin / readonly（panel_role 固定枚举，池中定稿）；访客不涉及（全接口位于会话后）。

**接口权限矩阵**（18 接口；v2.0 +3）：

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

数据权限规则：无行级隔离——readonly 全可看含失败原因与产物路径、任务完整定义（detail）；变更/启停/触发/下载能力即角色边界（ADR-018）。敏感面：rsync target_config 无凭据字段（D-06）；MongoDB 登录信息不出现在任何接口响应（临时密码文件路径亦不外发，D-17）；cron 命令原文对两角色可见（crontab 本身可读，非面板敏感面）。

### 3.4 公共规范

**错误码**（复用 AUTH_001/002/003/008/012 会话与边界码族；本模块业务码 CB_001~009；**v2.0 零新增错误码**——detail 的 jobId 形态错误复用 CB_001、任务不存在复用 CB_004；可备份引擎门槛走 CB_001 data.fields[]〔field=sourceItems，message 说明具体实例不可备份的原因〕；启停的任务不存在复用 CB_004；mongodump 缺失/版本过旧/实例未就绪为执行期失败，落 run.error_message 非接口错误）：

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
| CB_009 | ARTIFACT_MISSING | 拒绝 | 产物文件缺失（面板外被删——记录为历史事实不回改，PRD N2） |

**通道不可用不设业务码（Gate 1 W-05 裁定，2026-11-30）**：crontab 缺失 / 不可读时 GET /cron/job/list 返回空列表（HTTP 200、code 0），**不返回 INTERNAL、不新增 CB_ 通道码**（详见 4.3.4）；前端无需引导态，空列表按既有空态呈现（计划任务页「root crontab 无任务」，admin PageSpec 4.1.2）。现行实现上抛 INTERNAL 为代码缺陷，归 v0.7 代码阶段修复（D0 §8.3）。

**枚举**（均在 workspace/01-solution/04-business-enum.md 定义，D2 已定稿）：

| 枚举标识 | 取值 | 用途 |
|---------|------|------|
| cron_source | panel \| existing | 计划任务来源标注（D-02 判定） |
| backup_source_type | site_dir \| database | 源清单项判别 |
| backup_target_type | local \| rsync | 目标类型 |
| backup_trigger | cron \| manual | run 触发方式 |
| backup_run_status | running \| success \| failure | run 状态机（ADR-016） |
| db_engine（v2.0 引用，database-mgmt 定稿） | mysql \| mariadb \| redis \| mongodb \| postgres（v2.3 扩值，database-mgmt v0.8 定稿） | 源明细 engine 标注字段的取值域（list sourceSummary / detail sourceItems / run detail sources）；redis 值不可被选为备份源（D-18），仅用于存量/悬空场景如实呈现；postgres 可被选为备份源（限 TCP 连接方式，D-18/D-20） |
| audit_action / audit_result / audit_source | （复用 account-auth） | 审计写入 |

**业务常量**（审计动作码与档位，非枚举池条目）：动作码 `cron_job_created / cron_job_updated / cron_job_deleted / cron_job_triggered / backup_job_created / backup_job_updated / backup_job_deleted / backup_job_enabled（v2.0）/ backup_job_disabled（v2.0）/ backup_run_triggered / backup_artifact_downloaded / backup_rotated / backup_run_interrupted（Gate 1 补登，共 13 个）`（object_type=cron_job/backup_job/backup_run）；**`backup_run_interrupted`＝标记中断的备份任务**：面板启动时把上次未跑完（status=running 的孤儿）备份置为失败并留痕（category=change、source=system、actor=system、object_type=backup_run、object_id="all"、detail={count, message:"面板重启中断"}；2.3 启动恢复编排 / D-08）；档位常量 `TRIGGER_TIMEOUT=120s`、`OUTPUT_MAX=64KB（尾部截断）`、`PREVIEW_COUNT=5`、`LOG_LINES 默认 200 档位 [50,100,200,500,1000]`、`SCHEDULER_TICK=1min`（均编译期常量，不入库不配置）；v2.0 审计 detail 增量：backup_job_created/updated 不变；backup_job_enabled/disabled detail={name, enabled:true\|false}。

**配置项（v2.0 新增 + v2.1 补登既有键，配置文件载体、重启生效——与既有 cron.* 二进制键同组）**：

| 配置键 | 默认值 | 环境变量 | 说明 |
|--------|--------|---------|------|
| cron.mongodump_bin | "mongodump" | DOUGONG_MONGODUMP_BIN | mongodump 二进制（经 exec.LookPath 解析，可绝对路径）；仅 MongoDB 源备份执行时调用；空值启动校验失败（与 cron.* 其余二进制键同口径）；不自动安装（R-09） |
| cron.journalctl_bin（既有键，v2.1 补登） | "journalctl" | DOUGONG_JOURNALCTL_BIN | journalctl 二进制（经 exec.LookPath 解析，可绝对路径）；本模块 cron 日志尾部读取首选源（D-04，缺失或查询失败降级文件源）；**亦供 service-mgmt 的服务日志读取通道（adapter/journalx）使用**（api-service-mgmt.md v1.1）——键归属本模块（cron.* 组），无新增配置键；空值启动校验失败 |
| cron.pg_dump_bin（v2.3） | "pg_dump" | DOUGONG_PG_DUMP_BIN | pg_dump 二进制（经 exec.LookPath 解析，可绝对路径）；仅 PostgreSQL 源备份执行时调用；空值启动校验失败（与 cron.* 其余二进制键同口径）；不自动安装（R-09） |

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
| target_type | TEXT | NOT NULL CHECK(in local,rsync) | backup_target_type |
| target_config | TEXT | NOT NULL | JSON：local→`{path}`（绝对路径，≠面板数据目录，D-06）；rsync→`{host, user, port?, path}`（无凭据字段，D-06） |
| retention_count | INTEGER | NOT NULL CHECK(1..100) | 保留份数（I-05 水位） |
| schedule_cron | TEXT | NOT NULL | 五段表达式（宏已归一化，I-07/D-03） |
| enabled | INTEGER | NOT NULL DEFAULT 1（取值 0/1；v2.0，迁移 021） | 启用标记：1=参与定时调度，0=停用（I-11/D-16）；API 传输为 boolean；update 不触碰 |
| created_at / updated_at | DATETIME | NOT NULL | ISO-8601 UTC |

**不变量**（聚合内）：I-06 名称唯一；I-07 表达式合法；I-09 source_items 非空且每项类型合法（site_dir 项 path 为绝对路径 / database 项 instanceId 为正整数、database 为合法库名或缺省）；I-10 target_config 与 target_type 匹配（local 必 path、rsync 必 host+user+path）；**I-12（v2.0）database 项仅引用可备份实例（engine ∈ mysql/mariadb，或 mongodb 且 TCP 连接方式）**。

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
- **GET /cron/backup-job/detail**（v2.0）：query `{jobId}`（正整数；形态错误 CB_001 data.fields[{field:"jobId"}]）；校验 CB_004；data=`{id, name, sourceItems[{type, path?}|{type, instanceId, database?, engine:string|null}], targetType, targetConfig{path}|{host, user, port, path}, retentionCount, scheduleCron, enabled:boolean, nextFireAt:string|null, lastRun{id, status, trigger, startedAt, finishedAt}|null, createdAt, updatedAt}`——sourceItems 为结构化值（编辑回填用），targetConfig 按 targetType 取对应形态（rsync 形态恒含 port——存储值 0〔缺省〕回填为 22；database 项的 database 仅在指定库时下发，整实例项无该键——与 create 请求形态一致；其余可空字段显式 null）。读时派生零写副作用；审计：—（查看类）。**关闭 D0 报告 B2「备份任务无 detail 接口」缺口。**
- **POST /cron/backup-job/create**：req `{name, sourceItems[], targetType, targetConfig, retentionCount, scheduleCron}`；校验：I-06（CB_005）/I-07（CB_002）/I-09/I-10（CB_001）/database 项实例存在且可备份（InstanceRefChecker，I-12：CB_001 data.fields[{field:"sourceItems", message}]，v2.0）；成功 data=`{id}`（enabled 落库恒为 1）；审计 backup_job_created（change）。
- **POST /cron/backup-job/update**：req `{jobId, name, sourceItems[], targetType, targetConfig, retentionCount, scheduleCron}`；校验同 create（名称唯一排除自身）+ CB_004；编辑=整体替换（调度器下一 tick 按新定义；**enabled 不在请求体内、保持原值**，v2.0 明确）；审计 backup_job_updated（change）。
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
- **GET /cron/backup-run/detail**：query `{runId}`；校验 CB_007；data=`{id, jobId, jobName, trigger, status, startedAt, finishedAt, durationMs, artifactPath, artifactSize, files[{name,size}], errorMessage, sources[]}`（sources=执行时源清单快照，形态 `{type, ref, engine:string|null, path?}|{type, ref, engine:string|null, instanceId?, instanceName?, database?}`——来自 manifest 语义；**engine 为 v2.0 新增**，存量 manifest 无此字段时 null；MongoDB 项 ref=`{实例名}·{库名}` 或整实例 `{实例名}·*`）；running 态 finishedAt 及以下产物字段为 null。v2.0 产物清单 files 含 MongoDB 归档 `mongo-*.archive.gz`（D-10/D-17），下载通道不变。
- **GET /cron/backup-run/download**：query `{runId, file}`；校验：CB_007 → status=success（CB_008）→ file ∈ run.files 清单（CB_009 语义之外的非法名按 CB_001）→ 文件存在（CB_009：面板外被删，如实报错）。响应：校验全过才开流（D-16 流式响应账）——200 + 文件流（Content-Disposition: attachment; filename=原名，D-10）；rsync 目标经 backupx 拉回流。审计 backup_artifact_downloaded（**security**，数据取出口径对齐 file-manager file_downloaded 先例）。

#### 4.2.5 领域事件与集成

无 MQ。仓储契约：`BackupRunRepository { Create, Finish(tx: id→终态+产物字段), ListByJob, Search(cond,page), ListRunning, MarkOrphanFailed(启动恢复) }`。关联域调用：经 job 间接（BackupInstanceGateway.DumpStream·DatabaseNames〔MySQL 族〕与 MongoDumpTarget〔MongoDB〕于执行编排内调用，2.3——v2.0）。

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

## 5. 模块清单汇总

### 5.1 对外服务清单（HTTP 接口 + 进程内契约）

| 服务（接口/契约） | 消费方 | 契约要点 |
|----------------|--------|---------|
| GET /cron/job/list · POST /cron/job/{create,update,delete,validate,trigger} | 前端计划任务页 | jobKey 寻址（D-01）；手动触发同步语义（D-05） |
| GET /cron/log/tail | 前端计划任务页 | 纯文本尾部（D-04） |
| GET /cron/backup-job/list · GET /cron/backup-job/detail（v2.0）· POST /cron/backup-job/{create,update,delete,run} | 前端备份任务页 | 立即执行异步返回 runId（D-07）；detail=编辑回填唯一来源（D-15）；启用/停用任务均可立即执行（I-11） |
| POST /cron/backup-job/{enable,disable}（v2.0） | 前端备份任务页 | 幂等启停（D-16）；停用不参与调度、在途执行不受影响 |
| GET /cron/backup-run/{list,detail,download} | 前端备份历史页 | download 流式+两段校验（D-10/D-16）；产物含 MongoDB 归档（D-17） |
| 中间件 AuthRequired / CsrfGuard / RoleRequired | （复用） | account-auth 提供 |
| **BackupInstanceGateway（消费登记，v2.0 按落地形态补登+扩展）** | database-mgmt 提供（api-database-mgmt.md §4.10/§5.1） | InstanceArchive（任务保存时可备份性校验——v2.0 扩返回连接方式）/ DumpStream·DatabaseNames（MySQL 族导出流，即 v1.0 所称「DbGateway.DumpDatabase 消费登记」的落地形态）/ **MongoDumpTarget（MongoDB 连接信息 + 临时密码文件，v2.0 新增，D-17）**；凭据明文不出其域 |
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

## 6. 更新记录

### 6.1 变更记录

| 版本 | 日期 | 变更类型 | 变更摘要 | 目标节号 |
|------|------|---------|---------|---------|
| v1.0 | 2026-11-14 | initial | 首次生成：15 个 HTTP 接口（/cron/{job,log,backup-job,backup-run}/*：GET 6——readonly 可用 4[list×2/run×2/tail]、admin 专属 GET 1[download]；POST 9=admin+CSRF）+ 2 表 DDL（backup_job/backup_run，含 I-01 部分唯一索引）+ 5 进程内契约（CronTabGateway/CronLogSource/JobRunner/BackupScheduler/BackupExecutor）+ 1 消费契约正式登记（DbGateway.DumpDatabase，database-mgmt 预告兑现）+ 9 错误码（CB_001~009，复用 AUTH 码族）+ 5 枚举引用（池中 D2 定稿）+ 10 审计动作码；D-01~D-14 设计决策逐项关闭 prd-cron-backup.md 待对齐-1~-9；无旧版对比 | — **代码对齐订正（不升版本，2026-12-01）**：错误码表「说明」列的用户可见文案逐字对齐 backend/internal/errcode 现行消息（提交 c9312a3 文案净化 + v0.7 新增码；语义注记、data 字段与行为约定全部保留）；契约与行为零变化|
| v2.0 | 2026-11-30 | interface_added / table_changed（field_added）/ rule_changed | v0.7 版本迭代增量（d0-clarification-v0.7-iteration-2026-11-30.md 批4：B2/C1/C2，prd-cron-backup.md v1.1，D1 三文档 v1.1）：**①interface_added +3 接口（总 15→18：GET 7/POST 11）**——GET /cron/backup-job/detail（admin+readonly，任务完整定义=编辑回填唯一来源，D-15）、POST /cron/backup-job/enable 与 /disable（admin+CSRF，幂等启停，D-16）；**②table_changed/field_added**——backup_job +enabled 列（INTEGER NOT NULL DEFAULT 1，迁移 021_cron_backup_job_enabled.sql，ADD COLUMN 型；带数据升级/幂等重放/全新安装/自增序号/行为回归五项升级测试要求见 5.3）；**③rule_changed**——list 响应项 +enabled 与 sourceSummary[].engine、nextFireAt 停用恒 null；create/update 校验 +可备份引擎门槛 I-12（Redis 实例与 socket 方式 MongoDB 实例保存即拒，D-18）；update 不含 enabled；run 对停用任务可用（I-11）；调度器仅对启用中任务判定到期（D-13 修订）；run detail sources[] +engine、files 含 mongo-*.archive.gz（D-10/D-17）；**④消费契约补登+扩展**——BackupInstanceGateway（InstanceArchive 扩返回连接方式 / DumpStream·DatabaseNames 补登 / MongoDumpTarget 新增：MongoDB 连接信息 + 0600 临时密码文件，明文不出 database-mgmt），1.5/3.2/4.1.5/4.2.5/5.1 同步（database-mgmt 侧登记见 api-database-mgmt.md v2.5 §4.10）；**⑤新增设计决策 D-15~D-18**、不变量 I-11/I-12、编排 +启停编排、领域服务 +BackupEligibilityRule/MongoDumper、仓储契约 +SetEnabled、SQL +2（#10 启停/#11 调度取数）；审计动作码 +2（backup_job_enabled/backup_job_disabled，共 12）；**⑥枚举**——零新增，+1 引用（db_engine，database-mgmt 定稿）；**⑦错误码**——零新增（复用 CB_001/CB_004）；**⑧配置键**——+cron.mongodump_bin（默认 "mongodump"，环境变量 DOUGONG_MONGODUMP_BIN，重启生效）；route 注册顺序：detail 归入读组 A（两角色），enable/disable 归入写组（admin+CSRF） | 1.1 / 1.2 / 1.3（D-10·D-13 修订，D-15~D-18 新增）/ 1.4 / 1.5 / 2.1 / 2.2 / 2.3 / 3.2 / 3.3 / 3.4 / 4.1.1 / 4.1.2 / 4.1.4 / 4.1.5 / 4.2.1 / 4.2.2 / 4.2.4 / 4.2.5 / 5.1 / 5.2 / 5.3 / 6.1 |
| v2.1 | 2026-11-30 | rule_added（跨模块登记） | 跨模块同步（来自批3 service-mgmt v1.1：api-service-mgmt.md D-10 服务日志读取通道 adapter/journalx）：**①rule_added**——既有配置键 cron.journalctl_bin（默认 "journalctl"，环境变量 DOUGONG_JOURNALCTL_BIN，重启生效）登记为跨模块共用：亦供 service-mgmt 的服务日志读取通道（adapter/journalx）使用，同键同默认值、service-mgmt 不另设键，改配须两模块一并回归；3.2 CronLogSource 行补键名、+「journalctl 二进制」依赖行，3.4 配置项表补登该既有键（标题改「v2.0 新增 + v2.1 补登既有键」）；**②接口 / 错误码 / 枚举 / 表 / 迁移 / 配置键数量均不变**（无新增配置键——该键为既有键补登）；M1~M5 结论不变；**同日收尾订正（不升版本）**：文档头「接口规约」由「无激活技术栈」改为 go-vue3 栈规约现状口径（沿 api-docker-mgmt.md / api-firewall.md 先例；接口 / DTO / 错误码零变更）；**Gate 1 订正（不升版本，2026-11-30）**：W-02——「输入」行 domain-model 的「聚合文档待同步项」改为已同步（聚合文档已含 backup_job.enabled，迁移 021；版本指针归主会话全局订正）；W-03——D-18 中 socket 方式 MongoDB 备份由「待裁决」改为**已裁决不支持**（D0 §8.1）；W-05——4.3.4 GET /cron/job/list 与 3.4 错误码段写明**主机无 crontab 时返回空列表（HTTP 200 / code 0），不返回 INTERNAL、不新增通道类错误码**（现行实现上抛 INTERNAL 为代码缺陷，归 v0.7 代码阶段修复，D0 §8.3），写接口失败语义不变；**审计动作码补登（Gate 1 收尾）**——3.4 业务常量补 `backup_run_interrupted`（**标记中断的备份任务**：面板启动时把上次未跑完的备份置为失败并留痕；category=change、source=system、actor=system、object_type=backup_run、object_id="all"、detail={count, message:"面板重启中断"}），动作码 12→13；2.3 启动恢复编排补该动作码（此前仅代码声明 service/cronback/consts.go、文档未登记） | 2.3 / 3.2 / 3.4 / 6.1 |

| v2.2 | 2026-12-15 | field_added | 计划任务表达式人话（D-19）：GET /cron/job/list 的 items 与 systemEntries.cronDFiles[].entries 增加 description；POST /cron/job/validate 成功 data 增加 description。与 ParseCronExpr 同一套语义，解析失败为空串。零新接口、零 DDL、零错误码。备份任务接口不变。 | 1.3、4.3.4、6.1 |
| v2.3 | 2026-12-19 | rule_added / enum_value_added / field_added | v0.8.0 重发增量——PostgreSQL 备份源（输入 d0-clarification-v080-r2-2026-12-19.md §2；用户拍板：与 MySQL 同口径，选库或留空=整实例）：**可备份引擎门槛扩 postgres**（D-18 修订 + I-12：engine=postgres 且 connMode=tcp 放行，socket 方式 CB_001 保存即拒）；**新增 D-20**（执行边界：PgDumpTarget 消费契约〔临时密码文件 + PGPASSFILE〕、pg_dump 参数数组执行、产物 `db-{实例名}-{库名}.sql.gz`、缺失/过旧/未就绪失败原因可辨）；**消费契约扩展**——BackupInstanceGateway.DatabaseNames 扩 postgres（滤系统库）；**配置键 +cron.pg_dump_bin**（默认 "pg_dump"，DOUGONG_PG_DUMP_BIN）；**枚举 db_engine +postgres**（enum_value_added，database-mgmt v0.8 定稿）；零新 HTTP 接口/零 DDL/零新错误码；M1~M5 增量重跑通过 | 1.3（D-18 修订、D-20 新增）/1.5/3.2/3.4/4.1.1/6.1 |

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
