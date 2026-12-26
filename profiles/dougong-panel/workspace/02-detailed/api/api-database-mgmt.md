# 斗拱面板 数据库管理（database-mgmt）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v2.11 |
| 状态 | 稳定 |
| 最后更新 | 2026-12-25（**v2.11 migration 跨模块契约登记（B.2-4，Gate 1 W-05 用户拍板 2026-12-25）**：外部实例登记与凭据接管 OHS（`ExternalInstanceRegistry`）；零新 HTTP 接口 / 零 DDL / 零迁移 / 零错误码 / 零枚举变更；6.1 +v2.11 行；详见文末增量 v2.11）；2026-12-21（**Gate 2 订正，不升版本**：W-04——§3.4 错误码表补登 DBM_031~034 四码（TABLE_EXISTS / SQL_REJECTED / SQL_FAILED / KEY_WRITE_FAILED，以 backend/internal/errcode/dbmgmt.go:89-96 定义与中英双语文案为准）；错误码计数 30→34；零 HTTP 接口 / DTO / DDL / 枚举变更；6.1 +Gate 2 订正行）；2026-12-21（v2.10 rule_added / event_added（OHS）：**RestoreStream 提供方最小登记（Gate 1 订正 W-02，用户裁定归 B1）**——§4.10 BackupInstanceGateway +第⑤方法 RestoreStream（MySQL/MariaDB 覆盖导入：以备份产物 SQL 流为输入、用已存凭据建连导入、库不存在先建库、字符集沿转储文件；**实例忙锁〔D-12〕同样覆盖还原任务**）；签名与语义以消费方 api-cron-backup.md v2.4 D-25 / 3.2 / 5.1 为准；§5.1 / 1.5 同步；零新 HTTP/DDL/错误码/枚举变更；详见增量 v2.10）；2026-12-19（v2.9 rule_added：一键部署应用数据库配套消费登记——app-mgmt quickdeploy 复用既有服务方法完成实例校验/建库建用户授权/清理，零新 HTTP/DDL/错误码/枚举；详见增量 v2.9）；2026-12-19（v2.8 rule_added / event_added：§4.10 BackupInstanceGateway 增补 PostgreSQL 分支——新增 PgDumpTarget（连接信息 + 0600 临时密码文件，PGPASSFILE 形态，D-31）、DatabaseNames 扩 postgres（滤系统库）；v0.8.0 重发增量，输入 d0-clarification-v080-r2-2026-12-19.md §2）；2026-11-30（v2.7 消费侧定稿同步〔api-db-tools.md v1.9 D-28〕：§4.9 落定提供方两条依赖——①每次成功写入登录信息都推进 cred_updated_at〔CredentialsUpdatedAt 来源；四个写点与不推进情形写明〕、②读取顺序先取 CredentialsUpdatedAt 再取凭据〔反序会在并发改密窗口把旧串标成已同步〕；5.1 消费登记写全（db_tool.cred_synced_at〔迁移 025，已批准〕的比对点与写入点）；文档头「接口规约」按 go-vue3 现状订正；零 HTTP/零 DDL/零错误码变更。v2.6 契约对齐〔主会话裁定〕：「实例登录信息变更」进程内契约与消费方 db-tools 统一为一个口径——订阅方回调 `OnInstanceCredentialsChanged(ctx, instanceID)`〔载荷只含实例标识〕、登记方法 `RegisterCredentialChangeSubscriber` 不变、`ReadyInfo.CredentialsUpdatedAt` 保留；新增 D-30 调用语义〔落库事务提交后、响应写出前、同步、不重试、等待上限 30s〕；零 HTTP/零 DDL/零错误码变更。v2.5 v0.7 迭代增量：备份实例信息 OHS 补登 + MongoDB 连接信息分支〔§4.10 新增〕、工具登录信息变更通知提供方关系〔§4.9 扩展〕、+DBM_030；零 HTTP/零 DDL/零迁移变更；v2.4 db-tools ToolCredentialGateway OHS 提供方登记、v2.3.1 §3.4 补记 DBM_029 沿存） |
| 输入 | prd-database-mgmt.md v1.4（v1.3：FR-40 实例连接信息供给 / FR-41 登录信息变更通知，待对齐-12；v1.4：通知契约口径与消费方统一）、domain-model.md v1.23、d0-clarification-database-mgmt.md、D1 三文档 v1.3；**v2.5 增量**：d0-clarification-v0.7-iteration-2026-11-30.md（v0.7 迭代 D0 报告批4：C2 为备份提供实例信息 / B7 实例密码修改后数据库工具换用新登录信息）+ api-cron-backup.md v2.0（消费方契约登记 D-15~D-18）；**v2.6 增量**：主会话裁定（提供方 database-mgmt 与消费方 db-tools 的「实例登录信息变更」契约统一口径）+ api-db-tools.md v1.9 D-28（消费方侧登记）；**v2.3 增量**：d0-clarification-database-mgmt-ux-2026-11-18.md（用户实机反馈 5 项拍板 Q1~Q6）、ADR-031（D-18 修订）、prd-database-mgmt.md v1.2 FR-24~39 与待对齐-11；v2.2 安装后配置就绪联动输入沿旧（d0-clarification-2026-11-17-bootstrap.md、api-env-mgmt.md v1.2、prd-env-mgmt.md v1.2 FR-07）；**v2.7 增量**：api-db-tools.md v1.9 D-28 定稿（消费侧持久化 db_tool.cred_synced_at〔迁移 025，已批准〕；比对点 GET /dbtool/tool/list、POST /dbtool/access/open、/access/reopen；写入点 install 终态 / upgrade 终态 / 通知触发的刷新成功 / access/rotate 成功） |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3；**2026-11-30 订正**——本格原写「无激活技术栈（ACTIVE_STACKS 为空）——按通用 REST/JSON 契约设计」，与 profile 已激活 go-vue3 的现状不符）；认证=HttpOnly Cookie 会话 + CSRF token（R-02，复用 account-auth）；鉴权=RBAC 两角色边界矩阵（ADR-018）；路径沿项目三段式 `/db/{resource}/{action}`（G1-08）、读 GET / 写 POST；与 api-account-auth.md 同一响应/错误码契约 |

## 1. 模块设计概述

### 1.1 业务背景及目标

数据库管理是斗拱面板 M4 里程碑模块：解决「自托管运维者如何用面板接管并治理服务器上已装的 MySQL/MariaDB 与 Redis 实例」的问题——本机探测发现即纳管（R-15，不要求重装）、凭据密文接管（⚠️A18 只进不出）、MySQL 库/用户/库级授权/root 密码治理、双引擎实况观测（状态概览/进程列表/info/慢日志）、mysqldump 备份导出导入（R-08 参数数组）、Redis key 只读浏览（MVP 严格只读）。M4 验收硬项：发现存量 MySQL → 建库/建用户/授权/改密码/备份导出再导入成功；Redis 状态与慢日志展示正确；所有操作可审计（idea.md §6 M4）。服务对象：管理员（admin，全部治理与数据动作）、只读用户（readonly，元数据查看接口）。**v2.3 增量（2026-11-18 用户实机反馈轮 Q1~Q6）**：治理深度下探——MySQL/MariaDB 表级治理（表清单/结构/分页行数据/单列主键行写/删表，D-22）与 MongoDB 库/集合/文档治理（删库/建集合/删集合/文档 CRUD，D-23/D-25 修订 D-18）；探测登记改 TCP 优先两阶段+socket 兜底+rescan 保守清理（D-21）；角色口径细化 Q6（D-24：元数据两角色/数据内容+写操作 admin 专属）；呈现层 F2/F5 归前端与 panel-core（本 API 文档零接口承载，面包屑动态段取 instance/list 既有 DTO）。**v2.5 增量（2026-11-30，v0.7 迭代 D0 报告批4 C2/B7）**：本模块作为实例档案与登录信息的唯一持有者，补齐「实例信息」的对外供给关系——①为定时备份（cron-backup）供给实例信息：实例档案读取（可备份性判定）、MySQL/MariaDB 导出流（已落码，本版补登）、MongoDB 连接信息与登录信息（新增，临时密码文件形态，§4.10）；②为数据库工具（db-tools）承担登录信息变更的提供方义务：读取恒为最新 + 变更提交后主动通知 + 最近更新时间可见（§4.9 扩展）。两项均为进程内契约，HTTP 接口/DTO/DDL 零变更，用户可感知面仅限三处登录信息写点成功后的提示文案（D4）。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | 实例探测纳管/凭据配置/移除（⚠️A20）、库与用户 CRUD 与库级授权、root/Redis 密码修改、状态概览/进程列表/info/慢日志观测、库级备份导出导入、key 只读浏览；**v2.3 +MySQL 表级治理（表清单/结构/行数据分页/单列主键行写/删表）与 MongoDB 库/集合/文档治理（删库/建集合/删集合/文档分页/插入/编辑/删除）**；**v2.5 +两项进程内协作（无 HTTP、无用户入口）：备份实例信息供给（§4.10——实例档案读取 / MySQL·MariaDB 导出流与库清单 / MongoDB 连接信息与登录信息）与工具登录信息变更通知（§4.9 扩展）** |
| 本模块不做（接口边界） | ① PostgreSQL（二期，ADR-007）与 SQL 查询工作台/在线执行 SQL（不做，D0 OUT）；② Redis 数据编辑/删除 key/发布订阅（MVP 只读）；③ 实例进程启停/自启（service-mgmt，systemd 层）；④ 定时备份任务与轮转（cron-backup M8——**v2.5 修订**：备份所需的实例档案、导出流与 MongoDB 连接信息/登录信息由本模块进程内提供〔§4.10〕，调度、mongodump 执行与产物管理归 cron-backup〔api-cron-backup.md D-17〕）；⑤ 凭据任何形式的回显/导出（⚠️A18：无任何读取出口——**进程内 OHS 向 db-tools 返回明文、向 cron-backup 提供临时密码文件为服务端内部通道，不构成 HTTP 出口**）；⑥ dbmysql/dbredis 适配器实现（后端工程，本模块经 DbGateway 网关契约消费，4.1.5）；**⑦ v2.3 新增 OUT：MySQL 插入行/建表/多列主键行写（后续迭代）、MongoDB 聚合管道/索引管理/分片管理（后续迭代）、凭据自动迁移 socket→TCP（不做，D-21 保守口径）、远程实例新增探测目标（探测集仍编译期常量）；v2.5 修订：mongodump/mongorestore 的执行不在本模块（定时备份归 cron-backup；面板内手动 MongoDB 导出/导入不做；归档还原不在本轮）**；**⑧ v2.5 新增 OUT：Redis 实例备份（RDB/AOF 持久化文件备份材料未列——本模块在实例档案读取中如实返回引擎，由消费方拒绝）、socket 连接方式 MongoDB 实例的备份（MongoDumpTarget 拒绝 DBM_030；**已裁决不支持**——D0 §8.1，2026-11-30 用户接受，不放宽）、mongodump 二进制的安装与版本管理（部署侧）** |
| 与存储的关系 | SQLite 单文件（ADR-011）；唯一持久化=实例档案合一表 db_instance（D-01，含凭据密文列 D-02）；database/db_user/key 等引擎内对象零台账不落库（domain-model v1.9 D2 判定）；**v2.3：data_table/table_row/mongo_collection/mongo_document 同为零台账投影实体（domain-model v1.23），DDL 零变更无新表无迁移**；**v2.5：DDL 零变更、零迁移、零新领域对象**（临时密码文件/通知载荷为过程数据，登录信息最近更新时间复用既有 cred_updated_at 列） |

### 1.3 设计决策

| # | 决策 | 理由 |
|---|------|------|
| D-01 | **实例档案合一表 db_instance**（engine 列区分 mysql/mariadb/redis），不按聚合根分两表：identity_key 唯一标识（socket 模式 `engine\|socket:{path}`、tcp 模式 `engine\|tcp:{host}:{port}`，UNIQUE 列承载 D1 多实例消重口径） | 两引擎档案字段完全同构（标识/连接方式/版本/状态/凭据），分表无独立一致性需求；统一清单查询免 UNION；聚合边界在领域层（domain-model 两聚合根判定不变），不由表数决定——与 ADR-011 单文件轻量哲学一致。**落定 domain-model 存储映射「分表 vs 合一」待定项** |
| D-02 | **凭据密文=AES-256-GCM**（base64(nonce+ciphertext) 内嵌 cred_cipher 列）；**密钥=首次初始化时随机生成 32 字节，存面板数据目录独立文件 `db-cred.key`（权限 0600，不入 SQLite、不经任何接口下发）**；密钥轮换 MVP 不做（密钥文件随数据目录整体备份/迁移） | ⚠️A18 承接：密文落库、明文仅内存态建连（DbGateway 内解密）、不回显；密钥与密文分离存储（拖走 SQLite 文件不等于拿到凭据）；密钥文件先例=site-mgmt acme-account.key（D-09）。**关闭 prd 待对齐-1** |
| D-03 | **凭据配置=先验证后落库**：credentials 接口组装连接目标 → DbGateway 连接验证 → 认证失败 DBM_005 / 网络层失败 DBM_006（均不落库、不覆盖既有有效凭据）→ 成功才 UPSERT 密文并刷新 version 与 conn_state；连接目标纠正字段（connMode/socketPath/host/port 可选变更）触发 identity_key 重算，冲突返回 DBM_020 | PRD FR-02/D2 判定「验证失败不生效」（防坏凭据致实例失管）；凭据永不以未验证形态落库 |
| D-04 | **库/用户清单=每请求实时查询，无缓存无推送**：单机量级小（数十），DbGateway 实时读取，响应带 generatedAt；操作后由前端刷新 | PRD 待对齐-2 关闭；与 site-mgmt 投影真实性（I-06 每请求即时扫描）同构；GET 类观测接口对档案表零写副作用（readonly 调用不产生变更语义） |
| D-05 | **改密两步同步=同请求编排**：root-password/redis/password 先引擎侧改密 → 成功后同一请求 UPSERT 面板凭据密文；同步失败返回 DBM_019（引擎侧已改、不回滚，data.recoverHint 指向 credentials 重新配置恢复） | PRD FR-12/FR-19 与 N2「两步非原子」的接口落法：不虚构原子性，失败路径显式可恢复；Redis 修改密码时面板建连即旧密码验证（requirepass 语义天然满足「验证旧密码」） |
| D-06 | **备份导出=HTTP 响应文件流（不留存服务器目录）；导入=multipart 上传临时文件（执行后即删）**；mysqldump 参数模板=`--single-transaction --routines --triggers --hex-blob`（+ 按库字符集组装 --default-character-set），导入经 mysql 客户端参数数组执行；产物/文件大小上限 DUMP_SIZE_LIMIT=512MiB（DBM_014）；全部命令一律参数数组（R-08） | PRD 待对齐-5/-8 关闭：零台账哲学（无产物目录治理负担与落位权限面）；--single-transaction 取 InnoDB 一致性快照避免锁表；导出为变更类（数据取出）动作故 POST+CSRF+审计；成功=application/octet-stream 流（Content-Disposition: attachment），失败=JSON 错误体（双形态约定，前端按 Content-Type 分流） |
| D-07 | **探测时机=面板进程内首次进入实例页（任一角色首次 list 触发，进程级一次）+ 手动 rescan（admin）**；默认探测集 DISCOVERY_PROBE_SET=socket 路径 {/tmp/mysql.sock、/var/run/mysqld/mysqld.sock、/run/mysqld/mysqld.sock、/var/lib/mysql/mysql.sock} + TCP localhost:3306（MySQL/MariaDB）/ localhost:6379（Redis），编译期常量 | PRD 待对齐-6 关闭、⚠️A19 承接；自动探测为系统机制（R-15 发现即接管）不写审计、可被 readonly 触发（系统行为非用户变更，ADR-018 不受影响）；手动 rescan 为 admin 显式动作写审计；移除纳管后重新发现（面板重启后的自动探测或手动 rescan）=再纳管，符合 ⚠️A20 语义（永久移除应先停实例，启停归 service-mgmt，PRD N2） |
| D-08 | **状态概览白名单常量**：MySQL status=version + variables 白名单 ≤10 项（version_comment、max_connections、character_set_server、collation_server、innodb_buffer_pool_size、max_allowed_packet、wait_timeout、connect_timeout、slow_query_log、general_log）；Redis info=server/version、clients/connected_clients、memory/used_memory_human、memory/maxmemory_human、stats/total_connections_received、stats/keyspace_hits、stats/keyspace_misses（REDIS_INFO_FIELDS 常量）；不透传全量 variables/info | PRD 待对齐-4 关闭：载荷克制与呈现口径统一；观测 GET 对档案表零写副作用（version 仅在 credentials/rescan 落库刷新，D-04） |
| D-09 | **key 浏览=SCAN 游标分页**：cursor 默认 0、MATCH pattern 默认 `*`、COUNT 200（KEY_SCAN_COUNT 常量），返回 nextCursor+items[{key,type}]，nextCursor=0 即遍历完；TTL 单 key 查询（-1=无过期如实返回）；禁 KEYS 全量命令（pattern 服务端校验 DBM_017）；慢日志条数默认 50 上限 200（SLOWLOG_LIMIT）；processlist 全量返回（连接数量级小） | PRD 待对齐-7 关闭：万级 key 量级经游标承载（PRD N1）；只读浏览无任何写出口（MVP 边界 OUT-3） |
| D-10 | **库级授权=预设三档 grant_level ∈ {readonly, write, all}**（映射 SELECT / SELECT,INSERT,UPDATE,DELETE / ALL PRIVILEGES，库级 `db.*`）；revoke 按库回收全部三档权限；授权概况=实况读取映射回档位呈现（未识别的库外权限不呈现、不回收） | PRD 待对齐-3 关闭：MVP 不做精细 GRANT 子集编辑（攻击面与复杂度）；三档覆盖自托管场景（应用账号/运维账号）；grant_level 新增枚举入池（3.4） |
| D-11 | **建库字符集候选=实例实况读取**（SHOW CHARACTER SET，charsets 接口开放集合返回），默认 utf8mb4（charset 请求参数可空时取默认） | PRD 待对齐-10 关闭：实况候选（与 PHP-FPM pool 候选同为实况读取先例），非固定清单虚构 |
| D-12 | **在途互斥（内存任务表）**：导出/导入执行期间实例标记 busy（进程内 map，P7 过程数据）；busy 时 remove/再次 export/import 返回 DBM_016；任务结束（成功/失败）即解除 | PRD 待对齐-9 关闭；防「导出进行中移除档案致连接悬空」与并发 dump 竞争；单机单进程内存态足够（无集群） |
| D-13 | **审计动作码 13 个**（instance_rescanned/instance_credentials_set/instance_removed/database_created/database_dropped/dbuser_created/dbuser_deleted/dbuser_granted/dbuser_revoked/instance_root_password_changed/database_exported/database_imported/redis_password_set，category 全部=change）；**detail 一律不含密码/密文/密钥**；SQLite 侧全部 SQL 参数绑定（与 R-08 引擎侧命令纪律并行） | R-03/PRD 第五部分；凭据脱敏（⚠️A18）；Mimosa 约束：外部输入禁止拼接 SQL |
| D-14 | 混合模式（MIXED）声明：全部对象实际为自管（本机实况接管，无外部数据源，R-09），不设 manage_mode 字段，权限管控按角色区分 | 分册 Step 2 默认混合模式；与 account-auth D-08 同口径 |
| D-15 | **MongoDB 通道=进程内官方 mongo-driver Go 库**（go.mongodb.org/mongo-driver/v2，go.mod 新直接依赖；dbmongo 适配器承载 MongoGateway 网关契约）：连接超时 5s/命令超时 30s 通道级防御；每操作独立建连即断（不驻留连接池长连——与 CLI 通道每次 exec 的生命期语义对齐） | v0.1.4 用户拍板 Q2=A：纯 Go 无外部二进制依赖——根除「宿主机客户端缺席致通道不可用」缺陷类（同日 DBM_021 修复的实发根因）；凭据经 options.Credential 结构化传递，无 URI 转义面（mongosh 连接串需 URL 编码——@ 类字符真实风险点）；R-09 零外呼维持（仅连本机实例）；审计面=go.sum 锁定+依赖最小（driver v2 纯 Go） |
| D-16 | **MongoDB 凭据验证=SCRAM、authSource=admin 固定**（credentials 接口对 mongodb 实例以 admin 库验证；不暴露 authSource 配置面）；验证失败映射复用 DBM_005/006/021（translatePingErr 同链） | 面板纳管的 mongod 语义=管理员用户建在 admin 库（官方运维惯例）；配置面克制（MVP 不做多 authSource）；通道不可用类（DNS/超时/协议错误）经 translatePingErr 归 DBM_006（连接类）——无 CLI 二进制依赖故 ErrUnavailable 哨兵不适用于 dbmongo |
| D-17 | **探测集扩展 +2 目标**：{engine=mongodb, socket, /tmp/mongodb-27017.sock} 与 {engine=mongodb, tcp, localhost:27017}（mongod 默认 socket 路径与端口；D-07 探测时机/审计口径不变） | R-15 发现哲学同构：env-mgmt 已可装 mongodb-org（mongod.service），端口/socket 探测即纳管；socket 路径=官方默认 unixSocketPath（可配置面不追——探测不到即未按默认装，如实） |
| D-18 | **MongoDB 库清单=只读投影（名称/大小/集合数，ListDatabases 实况）**：不提供建库/删库接口（无 mysql 族 database/create、delete 对应物） | MongoDB 隐式建库语义（库随首集合/首文档写入产生，显式 DDL 无对应物）；与 MySQL 面的差异如实裁剪不虚构等价动作；零库台账 D-04 口径同构。**⚠️v2.3 修订（ADR-031，D-25）：「只读/无删库」口径废止——库清单可管理（浏览集合入口+删库 mdb/dropdb），仍无独立建库接口（隐式建库经显式建集合 mcoll/create 达成）；ListDatabases 投影形态与 mdb/list DTO 不变** |
| D-19 | **MongoDB 用户治理=admin 库 users + 三档库级角色 mongo_role ∈ {read, readWrite, dbAdmin}**（原生角色名直用）：创建=db.createUser（用户名/密码/首库+首角色）；删除=db.dropUser（连带回收全部角色，引擎语义）；授予/回收=grantRolesToUser/revokeRolesFromUser；用户清单=users 实况投影（用户名/mechanisms/角色概况 {db, role}）；重名冲突 DBM_010/不存在 DBM_009/授权关系不存在 DBM_011 语义复用 | v0.1.4 用户拍板 Q1=A：对齐 MySQL 用户管理面（创建/删除/授权/回收三档）；mongo_role 与 grant_level 平行不合并（角色 vs 权限集合语义不同构）；密码只写不读（⚠️A18 同构）；mongod 未开鉴权时面板建连即 localhost exception 语境——操作成败如实返回 |
| D-20 | **安装后配置就绪 OHS（v2.2，BootstrapAfterInstall）**：本模块提供进程内 OHS `BootstrapAfterInstall(ctx, engine, actorName) → BootstrapOutcome{Status(succeeded\|failed\|skipped), Note, InstanceID}` 供 env-mgmt worker 消费（数据库类环境安装成功后，装完即可管）。编排：①幂等前置——本机默认 identity（mysql tcp localhost:3306 / redis tcp localhost:6379 / mongodb tcp localhost:27017）已 credentialsSet → skipped；②引导通道建账户/设密码（**MySQL** dbmysql 经 unix socket root auth_socket 免密〔DISCOVERY_PROBE_SET socket 候选逐一尝试〕CREATE USER dougong@localhost + GRANT ALL ON *.* WITH GRANT OPTION，账户已存在→skipped；**Redis** dbredis CONFIG GET requirepass 判未设→CONFIG SET 随机密码 + CONFIG REWRITE + bind 本机校验，已设→skipped；**MongoDB** dbmongo 免认证 localhost exception 建 admin 库 dougong root 角色，已有用户/已开鉴权→skipped）；③治理通道 TCP Ping 验证新凭据（失败→failed，不写未验证凭据，沿 D-03 哲学）；④CredentialVault 加密 UPSERT db_instance + conn_state=reachable + version 刷新 + 审计 instance_bootstrapped（同事务，脱敏）。随机强密码 crypto/rand（24B→base64url 32 字符）；**密码明文仅引导建连与加密内存态，零回显**（BootstrapOutcome.Note/审计/日志均不含密码）；引擎侧引导方法经窄接口注入（测试替身，零 runner 实况依赖）；服务就绪（start/等待）归 env-mgmt，本模块不操作进程 | env-mgmt 安装后配置就绪增量联动（d0-clarification-2026-11-17-bootstrap.md 拍板 Q1~Q4）；实例与凭据生命周期归本模块（四层分界），故引导建账户/注册归本模块 OHS 而非 env-mgmt 自持；与 D-03 先验证后落库/D-02 密文零出口同哲学 |
| D-21 | **探测登记策略=TCP 优先两阶段 + socket 兜底 + rescan 保守清理（v2.3，Q1 二次拍板取代展示层归并）**：ProbeAll 改两阶段——阶段 1 探 DISCOVERY_PROBE_SET 全部 TCP 目标并记录各 engine 本机 TCP 可达性（map[engine]bool）；阶段 2 探 socket 目标：该 engine 本机 TCP 可达 → socket 即使可达也**跳过登记**（视为同一服务的冗余通道，不 INSERT 新档案；既有 socket 档案的 conn_state 仍整值刷新如实），仅该 engine 无任何本机 TCP 可达时 socket 兜底登记（覆盖 skip-networking）。**rescan 保守清理**：探测完成后，对「conn_mode=socket 且同 engine 本机 TCP 本轮可达 且 !CredentialsSet()」的既有档案行执行 DELETE（解除纳管，审计 instance_merged 同事务 R-03）；「已配凭据」的 socket 行**保留**（避免凭据丢失），instance/list 响应项 +redundantSocket:boolean 标注（同 engine 本机 TCP 档案存在且可达时派生 true），引导用户改配 TCP 行后手动 remove；**不做凭据自动迁移**。identity_key 语义不变（D-01）、instance/list 与 rescan 接口形态不变（rescan 响应 +merged:n 统计字段， additive）；远程 TCP 实例不受影响；D-07 探测时机/审计口径不变 | 用户 2026-11-18 二次拍板：宝塔等面板均走 TCP，socket 平行铺行冗余困惑；完全砍 socket 漏 skip-networking 违背 R-15 发现哲学，故 TCP 优先+兜底而非删除；保守清理防误删已配凭据档案（凭据无法从实况推导，D-02 哲学）；代码锚点 prober.go:42 ProbeAll/:66 probeOnce/:95 CredentialsSet()、instance.go:60 Rescan |
| D-22 | **MySQL 表级治理通道与行写约束（v2.3，Q3）**：表清单/结构走 information_schema（TABLES/COLUMNS 实况投影，零台账 D-04 同构）；行数据分页=CLI query() 通道 **JSON_OBJECT 逐行聚合**——先取列名（结构查询）再构造 `SELECT JSON_OBJECT('col1',col1,...) FROM ... LIMIT ?,?`，batch 转义还原后 JSON.parse（避免 TSV 对含换行/制表符值的解析脆弱）；分页 page/pageSize 默认 20 上限 100（TABLE_PAGE_LIMIT 常量）；**行写仅限单列主键表**（结构键信息判定：恰好 1 列 PRIMARY KEY）——WHERE 主键=旧值参数化定位（quoteString A-DB3 标识符白名单、引擎侧 SQL 裁定 A-DB10 沿既有口径），无单列主键 → DBM_023 禁用并如实提示；行编辑按列文本输入（MySQL 隐式类型转换；null 值→NULL 语义，列值 JSON null≠TS undefined 逐形状标注）；主键列不可编辑（定位键）；删表=DROP TABLE 不可逆强确认；**本轮不做插入行/建表/多列主键行写**（OUT） | PRD FR-24~29/待对齐-11 关闭：JSON_OBJECT 构造细节（列名转义/键序）归实现，契约锁定逐行 JSON 形态；单列主键约束=稳定行标识的最小充分条件（多列主键/无主键表行定位歧义，从紧）；数据内容 admin 专属（D-24） |
| D-23 | **MongoDB 集合与文档治理（v2.3，Q4）**：集合清单=ListCollections 实况投影（集合名/文档数/大小，estimatedDocumentCount+collStats 口径）；建集合=createCollection 显式（隐式建库语义——库随首集合写入产生，UI 如实说明，无独立建库接口 D-25）；删集合=dropCollection；文档分页=find skip/limit（默认 20 上限 100，DOC_PAGE_LIMIT 常量），JSON 呈现 _id 置顶；文档插入=InsertOne、编辑=ReplaceOne（按 _id 定位，_id 不可变更）、删除=DeleteOne（按 _id）；**JSON 校验双层**——前端拦截+服务端校验（非法 JSON → DBM_026，R-14）；通道沿用 dbmongo 进程内 mongo-driver（D-15，既有 dial/withClient）；本轮不做聚合管道/索引/分片（OUT） | PRD FR-31~37/待对齐-11 关闭；ReplaceOne 整体替换语义（非字段级 patch，MVP 克制）；_id 为文档稳定标识（domain-model v1.23 mongo_document 实体判定） |
| D-24 | **角色口径 Q6（v2.3）：元数据两角色 / 数据内容+写操作 admin 专属**——元数据 GET（table/list、table/structure、mcoll/list、mdb/list 既有）admin+readonly；数据内容 GET（row/list、mdoc/list）admin 专属（沿 key/list D0 先例「key 值属数据内容取出」）；全部新增 POST admin+CSRF；readonly 进入浏览页可见元数据，数据区负空间「数据内容仅管理员可见」（前端不请求数据内容接口；越界请求 AUTH_008 全局边界拒绝） | D0 Q6 拍板；ADR-018 全可看口径在数据内容维度的从紧细化，与既有 key 浏览判例一致；权限矩阵见 3.3 |
| D-25 | **D-18 修订（ADR-031）+ Mongo 系统库删除保护（v2.3）**：库清单由只读投影改为可管理——mdb/list DTO 不变（前端操作列承载），+mdb/dropdb（dropDatabase 不可逆强确认）；**系统库 admin/config/local 拒绝删除**（DBM_028，服务端硬校验——删除 admin 库将摧毁面板纳管凭据语境，config/local 为引擎内部库）；无独立建库接口（隐式建库经 mcoll/create 达成，D-23）；集合/文档治理见 D-23 | ADR-031（kb design-decisions）：D-18 把「隐式建库语义」过度解读为「不可管理」，用户要管理（F4）；系统库保护为本域推导（防自毁纳管根基，R-14 服务端校验不信任前端） |
| D-26 | **资源段命名与编号裁定（v2.3，关闭待对齐-11）**：新增资源段 table（MySQL 表元数据+删表）/row（MySQL 行数据+行写）/mcoll（Mongo 集合，mc 前缀沿 mdb/muser 先例）/mdoc（Mongo 文档）；删库复用既有资源段 mdb（mdb/dropdb，与 mdb/list 同资源）；全三段式 /db/{resource}/{action}（G1-08/M2）；错误码续编 DBM_022~028（7 个）；审计动作码 +10（table_dropped/row_updated/row_deleted/mongo_database_dropped/mongo_collection_created/mongo_collection_dropped/mongo_document_inserted/mongo_document_updated/mongo_document_deleted/instance_merged）；总接口 30→44（GET 18/POST 26） | 资源段语义自洽（table=元数据面、row=数据内容面，权限分裂自然映射 D-24）；mcoll/mdoc 与 mdb/muser 复合缩写同构保三段式；编号接续既有最大值（DBM_021/动作码 18 个）不复用 |
| D-27 | **工具凭据 OHS（v2.4，ToolCredentialGateway）**：本模块提供进程内 OHS `ToolCredentialGateway { InstanceCredentialsForTool(ctx, instanceID) → ToolCreds{Username,Password,Host,Port,Engine}; InstanceReadyForTool(ctx, instanceID) → ReadyInfo{Ready,Reason,Engine,CredentialsUpdatedAt}（**v2.5 扩字段；ReadyInfo 权威定义见 §4.9 OHS 签名块**） }` 供 db-tools 消费（signon 桥接取 MySQL 凭据 / mongo-express 部署取 Mongo 凭据，api-db-tools.md D-10）。编排：InstanceReadyForTool=实例存在+credentialsSet+引擎匹配校验（phpmyadmin→mysql/mariadb；mongo_express→mongodb）；InstanceCredentialsForTool=CredentialVault.Decrypt 仅服务端内存态（**明文用毕即弃，不落库不入日志不入审计，调用方 db-tools 不复制不持久化**）；实例不存在/凭据未配置→错误（db-tools 映射 DBT_006 引导配置）。**无新领域对象/无新表/无 HTTP 接口**——复用 db_instance 聚合与 cred_cipher 密文列、CredentialVault、InstanceRepository（与 D-20 BootstrapAfterInstall 同构） | db-tools D3 消费契约（api-db-tools.md v1.0 D-10/4.1.5，同轮提供方登记沿 v2.2 先例）；I-02 凭据零回显（密文不出本模块，明文仅服务端通道） |
| D-28 | **备份实例信息 OHS（v2.5，BackupInstanceGateway）**：本模块提供进程内 OHS `BackupInstanceGateway` 供 cron-backup 消费（api-cron-backup.md D-17/D-18），四个方法分两类——**补登既有**：`InstanceArchive(ctx, instanceID) → InstanceArchiveInfo{Found, Engine, ConnMode, InstanceName}`（任务保存时读取实例档案——可备份性判定的数据源；现行实现 service/dbmgmt/ohs.go:71 返回 found/engine/instanceName，v2.5 扩返回 ConnMode）、`DumpStream(ctx, instanceID, database) → io.ReadCloser`（MySQL/MariaDB 单库导出流，ohs.go:27）与 `DatabaseNames(ctx, instanceID) → []string`（整实例库清单展开、已滤系统库，ohs.go:46）——即 §4.1.5/§5.1 v1.0 所称「DbGateway.DumpDatabase（预期暴露）」的落地形态，凭据在本域解密、明文不出域；**新增**：`MongoDumpTarget(ctx, instanceID) → MongoDumpTarget`——I-05 前置链（档案/引擎=mongodb/可达/已配置登录信息）通过后解密登录信息，**写入 0600 临时密码文件**（内容为 mongodump `--config` 可读的 `password:` 项；目录 0700、位于面板数据目录下专用临时子目录），返回 `{Engine, Host, Port, Username, AuthDatabase:"admin", InstanceName, PasswordFile, Release}`；调用方把 PasswordFile 传给 mongodump 的 `--config`，进程退出后调用 `Release()` 删除文件；conn_mode=socket → DBM_030（备份目标不支持）。可备份判定不写死在本方法内——`InstanceArchive` 只如实返回引擎与连接方式，规则（mysql/mariadb 与 mongodb+tcp 可备份、redis 不可）由消费方按其 D-18 实现，本域仅提供事实 | mongodump 为外部命令须在调用侧进程运行（与 DumpStream「本域出导出流」不同），登录信息必须跨到调用侧——临时密码文件形态使「谁能看到明文」收敛为本域+该文件（0600），调用方仅持有路径、不读取内容；`--config` 使密码不进 argv（G-03 同纪律，MYSQL_PWD env 先例的 Mongo 等价物）；补登三方法消除文档滞后（代码已落、§5.1 仍写「预期暴露」）；socket 方式拒绝与 db-tools mongo-express「须 TCP 模式实例」同口径，**已裁决不放开**（D0 §8.1，2026-11-30 用户接受） |
| D-29 | **工具登录信息变更的提供方关系（v2.5，D0 报告 B7）**：实机缺陷——实例改密后 mongo-express 仍用部署时注入的旧登录信息，须卸载重装或升级面板才恢复。本模块作为登录信息权威侧承担三项义务：①**读取恒为最新**——`InstanceCredentialsForTool` / `InstanceReadyForTool` 每次调用读 db_instance 现值并即时解密，无进程内缓存（现行实现即如此：service/dbmgmt/toolgateway.go:38/:48 → GetByID → decryptCreds；v2.5 明确为契约 I-14）；②**变更提交后主动通知**——新增进程内通知契约 `CredentialChangeNotifier`：`RegisterCredentialChangeSubscriber(sub CredentialChangeSubscriber)`（main 装配时 db-tools 注册）+ 三处登录信息写点（POST /db/instance/credentials、POST /db/mysql/root-password、POST /db/redis/password）在**变更事务提交之后**同步调用 `sub.OnInstanceCredentialsChanged(ctx, instanceID)`（**v2.6 对齐主会话裁定**：载荷只含实例标识，v2.5 的 `CredentialChange{InstanceID, Engine, ChangedAt}` 载荷废止——引擎与更新时间由订阅方经 `InstanceReadyForTool` 的 `ReadyInfo.Engine / CredentialsUpdatedAt` 取得）；语义=尽力而为（订阅方返回错误仅记运行日志，不回滚、不影响已提交的变更与 HTTP 响应——沿 panel-core 配置变更钩子「失败不阻断+惰性校正兜底」语义）；通知在提交后发出，订阅方随即读取必得新值；**调用次序、同步执行、不重试、等待上限等语义见 D-30（v2.6）**——每个写点成功提交后对每个订阅方恰好调用一次，订阅方处理须幂等；③**最近更新时间可见**——`InstanceReadyForTool` 的 `ReadyInfo` 扩字段 `CredentialsUpdatedAt *string`（= cred_updated_at，RFC3339；未配置为 nil），供工具侧比对「已注入版本」并在打开时惰性校正（兜底：通知丢失或工具进程当时未运行）。**v2.7：消费侧定稿（api-db-tools.md v1.9 D-28）后落定的两条提供方义务**——(a) **每次成功写入登录信息都推进 cred_updated_at**：凡使 cred_username / cred_cipher 落库成功的写点都以该次写入时刻覆盖 cred_updated_at（四个写点与不推进情形见 §4.9「对提供方的依赖」；与变更同一 SQL 语句，不存在「已落库但时间未推进」的窗口）；(b) **读取顺序须先取 CredentialsUpdatedAt、再取凭据**（反序会在并发改密窗口把旧串标成已同步）——两方法各自独立读取现值，顺序由调用方保证，提供方不另设合并读取方法。引擎分工：mongodb（mongo-express 需重写连接设置并重启）为主要受益方；mysql/mariadb（phpMyAdmin signon 每次打开取用）天然为最新，通知到达为无操作；redis 无对应工具。**db-tools 侧的订阅实现、连接设置重写与打开时校正已在消费方文档登记（api-db-tools.md v1.9 D-28：refreshMongoCredentials 单元重写 + cred_synced_at 时间比对惰性校正；本模块不代改其文档）** | 改密两步同步（D-05）只保证「面板侧密文=引擎侧新密码」，未覆盖「工具侧已注入的旧登录信息」——提供方义务须显式建模才能让验收「改密后工具重开即可用新登录信息连接」成立；通知为主通道、时间比对为兜底的双通道设计覆盖通知丢失/进程未运行两类失效；cred_updated_at 为秒级（同一秒两次变更取值相同）故不以时间比对为主通道；不触发通知的写点：实例移除（工具侧打开时经就绪校验如实拒绝并引导，既有语义）、安装后配置就绪（新实例尚无工具绑定） |
| D-30 | **登录信息变更通知的调用语义（v2.6，主会话裁定对齐 + 提供方裁定）**：**①统一契约**——提供方接口 `CredentialChangeNotifier { RegisterCredentialChangeSubscriber(sub CredentialChangeSubscriber) }`（本模块 Service 实现；main 装配期 db-tools 注册，登记表运行期只读）+ 订阅方接口 `CredentialChangeSubscriber { OnInstanceCredentialsChanged(ctx context.Context, instanceID int64) error }`——载荷只含实例标识（v2.5 的 `CredentialChange{InstanceID, Engine, ChangedAt}` 载荷废止；引擎与更新时间由订阅方经 `InstanceReadyForTool` 的 `ReadyInfo` 取得）；`ReadyInfo.CredentialsUpdatedAt`（RFC3339 UTC 字符串，从未配置过为 null）保留为惰性校正依据。**②调用次序（硬性）**——登录信息落库事务（含该写点自身的审计）**提交成功之后**才调用，提交失败不调用；并在该写点 HTTP 响应写出**之前**执行完全部订阅方调用。**③同步执行**——在写点请求内按登记顺序逐个调用并等待返回，不投递队列、不异步；单个订阅方等待上限 `CREDENTIAL_NOTIFY_TIMEOUT=30s`（编译期常量；提供方须保证订阅方不响应 ctx 时不无限阻塞写点），超时按失败处理。**④不重试**——订阅方返回错误 / panic / 超时仅记运行日志并继续下一个，本模块不重试、不延迟重投；每个写点成功提交后对每个订阅方恰好调用一次。**⑤上下文**——传入的 ctx 不随浏览器断开而取消（由请求上下文派生的独立上下文 + 上述上限）。**⑥幂等要求**——订阅方实现须幂等：同一登录信息重复提交、客户端重试提交、以及 db-tools 惰性校正都会使同一实例被重复处理。**⑦响应**——HTTP 响应体不携带通知结果 | 同步的理由：订阅方处理为有限步骤（重写单元文件 → daemon-reload → 重启 → 有界就绪等待），同步使「响应到达即工具已换用新值或已明确失败」，操作者看到成功提示后立刻打开工具不会遇到半完成状态；无队列即无「队列丢失 / 进程重启丢消息」这类需另加兜底的失效面；与 panel-core 配置变更钩子先例一致。不重试的理由：失败多为环境类（单元文件写入 / daemon-reload / 重启失败），立即重试成功率低且拉长写点请求；惰性校正（db-tools 在 tool/list、access/open、access/reopen 比对 CredentialsUpdatedAt，api-db-tools.md v1.9 D-28）等价于「下次使用时重试」，且彼时有完整回滚与用户可见反馈；通知语义是「告知有变化」而非「保证送达」。上下文独立的理由：登录信息已提交，通知能否完成不应取决于浏览器连接状态（操作者提交后关闭页面不应使工具刷新半途而废）；上限防止个别订阅方长时间阻塞写点响应 |
| D-31 | **PostgreSQL 备份连接信息供给（v2.8；输入 d0-clarification-v080-r2-2026-12-19.md §2）**：沿 D-28 边界为 PostgreSQL 实例补进程内 OHS 分支——`PgDumpTarget(instanceID)` 返回 `{Engine:"postgres", Host, Port, Username, InstanceName, PasswordFile, Release}`：登录信息解密后写入 `{数据目录}/tmp-pg-dump`（0700）下随机名 0600 临时密码文件，内容为 libpq 密码文件行 `127.0.0.1:port:*:user:password`（供 pg_dump 经 PGPASSFILE 读取）；socket 连接方式实例 → DBM_030（pg_dump 无法用已存凭据走 peer 认证，与 MongoDB socket 同口径）；`DatabaseNames` 扩 postgres（dbpostgres 库清单，滤 postgres / template0 / template1，按引擎分流、签名不变）；本模块不持有 pg_dump 二进制（归 cron-backup `cron.pg_dump_bin`）、不执行备份、不做还原 | 与 MongoDumpTarget 同一「路径跨边界、内容不跨边界」口径（I-15/⚠️A18）；已有 familyPostgres/DBM_030 语义零件（v0.8 PG 实例档案与凭据复用，零新表零 DDL） |

### 1.4 领域对象总览

| 聚合根 | 域内对象/值对象 | 子流程 | 关联领域对象 |
|--------|---------------|--------|-------------|
| db_instance（主数据类子形态） | 凭据（内嵌值对象：cred_username/cred_cipher）、连接状态（探测态字段组） | — | 无 |
| redis_instance（主数据类子形态） | 凭据（内嵌值对象，同上） | — | 无 |
| database（域内对象-实体，引擎实况投影，无表） | — | — | — |
| db_user（域内对象-实体，引擎实况投影，无表） | 授权关系（值对象投影：{database, level}[]） | — | — |
| key 条目/慢日志条目/进程列表条目/概览摘要 | 过程数据（引擎实况只读投影，不入领域模型，PRD 第九部分） | — | — |
| data_table（域内对象-实体，引擎实况投影，无表，v2.3） | 列结构（元数据字段组：列名/类型/可空/键/默认/额外/注释） | — | — |
| table_row（域内对象-实体，引擎实况投影，无表，v2.3） | 列值（JSON 内容；标识=单列主键值，D-22） | — | — |
| mongo_collection（域内对象-实体，引擎实况投影，无表，v2.3） | — | — | — |
| mongo_document（域内对象-实体，引擎实况投影，无表，v2.3） | JSON 内容（标识=_id，D-23） | — | — |

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| account-auth | 消费方 | 遵奉者：Cookie+CSRF 协议（R-02）、只读边界（ADR-018）；OHS 消费：AuditService.Record（R-03，同事务，凭据脱敏 D-13） |
| MySQL/MariaDB/Redis 引擎（本机系统组件） | 数据源与动作通道 | dbmysql/dbredis 适配器（idea.md §5.3）承载连接/查询/命令，经 **DbGateway 网关契约**（4.1.5）收敛——引擎协议概念止步于此（非外部业务系统，无 ACL 必要，domain-model v1.9 第六部分） |
| cron-backup（定时备份） | **被依赖（已兑现，v2.5 扩展）** | **本模块提供进程内 OHS BackupInstanceGateway（§4.10/D-28）**：InstanceArchive（任务保存时读取实例档案——可备份性判定的数据源）、DumpStream·DatabaseNames（MySQL/MariaDB 导出流与整实例库清单——v1.0「拟复用 DbGateway.DumpDatabase」的落地形态，本版补登）、**MongoDumpTarget（MongoDB 连接信息 + 临时密码文件，v2.5 新增）**；调度、mongodump 执行与产物管理在 cron-backup（api-cron-backup.md D-17）；定时调度不在本模块内；**v2.10（Gate 1 订正 W-02）：+RestoreStream（MySQL/MariaDB 覆盖导入，cron-backup v2.4 备份还原消费；实例忙锁覆盖还原任务，§4.10/§5.1）** |
| **env-mgmt（v2.2 安装后配置就绪）** | **被消费（进程内 OHS 提供）** | **本模块提供 BootstrapAfterInstall OHS（§5.1/§4.6）：env-mgmt worker 数据库类环境安装成功后消费——建管理账户/设随机强密码 + 注册 db_instance 与凭据密文（装完即可管）；单向依赖 env-mgmt→db-mgmt（与 cron-backup 消费 DumpStream 同构）；引导通道（MySQL socket root auth_socket / Redis 免认证 / MongoDB localhost exception）区别于 TCP+密码治理通道；幂等保守不覆盖用户已有配置；引导结果 BootstrapOutcome 回传（不含密码）** |
| **db-tools（v2.4 工具凭据 OHS）** | **被消费（进程内 OHS 提供）+ 被依赖（读契约）** | **本模块提供 ToolCredentialGateway OHS（§5.1/§4.9/D-27）：db-tools signon 桥接/mongo-express 注入消费 vault 凭据取出（InstanceCredentialsForTool/InstanceReadyForTool，明文仅服务端通道，db-tools 不复制不持久化）；单向依赖 db-tools→db-mgmt（与 env-mgmt 消费 BootstrapAfterInstall 同构）；另 db-tools 提供 ToolStatusForEngine 读契约与打开能力供本模块高级管理入口消费（**渲染已落地：本模块 admin PageSpec 6.8，v1.5 起**；api-db-tools.md 5.1）；**v2.5：本模块另为登录信息变更的提供方——登录信息读取恒为最新（I-14）+ 三处登录信息写点提交后经 CredentialChangeNotifier 主动通知 db-tools（D-29/D-30，§4.9 扩展；回调 OnInstanceCredentialsChanged(instanceID)，v2.6 与 api-db-tools.md v1.9 D-28 统一口径）+ 就绪结论附 CredentialsUpdatedAt；db-tools 侧的订阅实现 / 重写连接设置 / 惰性校正已在其 api v1.9 D-28 登记（消费方文档已定稿，非待同步项）** |
| service-mgmt | 边界互斥 | 实例进程启停/自启经 systemd 归 service-mgmt；本模块对 unreachable 实例只如实呈现与报错（DBM_003），不操作进程（**安装后配置就绪的服务启动归 env-mgmt 经 SysdGateway，本模块不操作进程**） |
| **panel-core（v2.3 呈现层消费）** | **消费方（呈现能力，非领域集成）** | **顶栏面包屑返回导航（F5）：本模块多级页面（数据库→治理·identity→库→表/集合）消费 panel-core S-09-01 通用面包屑能力——动态段 identity 取 instance/list 既有 DTO（dbStore 档案缓存）、database/table/collection 取路由 params；本 API 文档零新增接口承载（呈现层变更归 D4 PageSpec 与 panel-core）；能力本体增量归 panel-core（跨模块待同步项，D1 AA 附录B 登记）** |

## 2. 跨聚合根设计

### 2.1 聚合根关系图

```
db_instance（档案，engine ∈ mysql|mariadb|mongodb）   redis_instance（档案，engine=redis）
    │ 1:N 经实例连接寻址（无 FK，投影链路）                │ 1:N 只读寻址（SCAN 游标）
    ├── database（实况投影，零台账）                       └── key 条目（实况投影，过程数据）
    │     ├── data_table（MySQL 族，实况投影，零台账，v2.3）
    │     │     └── table_row（实况投影，标识=单列主键值，v2.3）
    │     └── mongo_collection（mongodb，实况投影，零台账，v2.3）
    │           └── mongo_document（实况投影，标识=_id，v2.3）
    └── db_user（实况投影，零台账）
              └── 授权关系 {database, level}（值对象投影）
两聚合根共驻合一档案表 db_instance（D-01，engine 列区分，identity_key 唯一）；
database/db_user/data_table/table_row/mongo_collection/mongo_document 不落库：
事实源在引擎实况，恒经 DbGateway/MongoGateway 实时读取（I-04）
```

### 2.2 跨聚合根不变量

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-01 | identity_key 全表唯一（探测消重锚点，D-01）；探测/纠正连接目标均按 identity_key 归并 | UNIQUE 约束 + DBM_020（纠正冲突） |
| I-02 | 凭据只进不出：cred_cipher 任何接口不回显、审计 detail 不含密码/密文、密钥不经接口下发（⚠️A18，D-02/D-13） | 接口层保证（响应字段白名单） |
| I-03 | conn_state 为探测态：仅探测动作（自动探测/rescan）整值覆盖，无流转语义；观测/治理接口不修改它 | 读取侧保证（D-07/D-08） |
| I-04 | 零台账一致性：database/db_user/key/慢日志/进程列表恒为当次 DbGateway 实况读取，无缓存陈旧回退；GET 观测接口对 db_instance 表零写副作用（version 仅 credentials/rescan 刷新，D-04）；**v2.3 扩展：data_table/table_row/mongo_collection/mongo_document 同构（DbGateway/MongoGateway 实况读取，零台账无缓存）** | 读取侧保证（每请求实时） |
| I-05 | 治理操作统一前置链：instanceId 形态（DBM_001）→ 档案存在（DBM_002）→ 引擎匹配（DBM_018：mysql/database/dbuser/backup 接口要求 engine∈mysql/mariadb，redis/key 接口要求 engine=redis；**v2.3：table/row 接口要求 engine∈mysql/mariadb，mcoll/mdoc/mdb/dropdb 接口要求 engine=mongodb**）→ reachable（DBM_003）→ 凭据已配置（DBM_004）→ 执行 | 统一前置校验链 |
| I-06 | 改密同步：引擎侧改密成功与面板密文 UPSERT 于同一请求编排（D-05）；同步失败不回滚引擎侧（改密是用户意图），返回 DBM_19 显式恢复路径 | 接口编排保证 |
| I-10（v2.3） | 单列主键行写约束：row/update、row/delete 仅对「恰好 1 列 PRIMARY KEY」的表开放（结构键信息服务端判定）；无单列主键 → DBM_023 拒绝（不进入引擎执行）；行定位 WHERE 主键=旧值（参数化，quoteString A-DB3）；主键列值不可编辑 | 服务端校验（D-22，R-14 不信任前端禁用态） |
| I-11（v2.3） | 数据内容 admin 专属（Q6）：row/list、mdoc/list 与全部新增 POST 仅 admin（readonly AUTH_008）；元数据 GET（table/list、table/structure、mcoll/list）两角色；readonly 负空间由前端呈现（不请求数据内容接口），服务端边界为最终守卫 | 角色中间件 + 前端负空间（D-24） |
| I-12（v2.3） | Mongo 系统库删除保护：mdb/dropdb 对 admin/config/local 一律 DBM_028 拒绝（服务端硬校验，防自毁纳管凭据语境） | 服务端校验（D-25） |
| I-13（v2.5） | 登录信息变更通知必发且后置：三处登录信息写点（instance/credentials、mysql/root-password、redis/password）在变更事务提交之后、HTTP 响应写出之前，对全部已登记订阅方各调用一次 OnInstanceCredentialsChanged(instanceID)（同步执行、不重试，D-30）；通知处理失败不回滚、不改变已提交的变更（尽力而为） | 写点编排保证（2.3 登录信息变更通知编排）；失败仅记运行日志 |
| I-14（v2.5） | 工具凭据读取恒为现值：InstanceCredentialsForTool / InstanceReadyForTool / MongoDumpTarget 每次调用读取 db_instance 现值并即时解密，无进程内缓存——任何登录信息写点提交后，下一次调用必得新值 | 结构保证（无缓存层）；单测锁定「改密后立即读取得新值」 |
| I-15（v2.5） | 登录信息明文不出服务端进程边界：对 db-tools 经进程内返回值（既有 D-27）、对 cron-backup 经 0600 临时密码文件（仅路径跨边界）；任何形态不进 HTTP 响应、日志与审计（I-02 在进程内协作场景的延伸） | 接口层无对应出口；临时文件 0600 + 启动清扫 |

### 2.3 跨聚合根编排

| 编排 | 触发 | 步骤 |
|------|------|------|
| 探测纳管编排 | 进程内首次 list / 手动 rescan（D-07） | **v2.3 两阶段（D-21）**：阶段 1 DISCOVERY_PROBE_SET TCP 目标探测 → 记录各 engine 本机 TCP 可达性 → 新 identity INSERT 档案（engine/conn_mode/identity_key，无凭据）→ 既有档案 conn_state 整值更新 → version 随可达连接实况刷新；阶段 2 socket 目标探测 → 该 engine 本机 TCP 可达则跳过登记（既有 socket 档案 conn_state 仍整值刷新）→ 否则兜底登记；**（仅 rescan）保守清理**：同 engine 本机 TCP 可达且 !CredentialsSet() 的 socket 档案 DELETE + 审计 instance_merged（同事务）→ 审计 instance_rescanned（detail +merged 统计） |
| 凭据接管编排 | POST /db/instance/credentials（D-03） | 组装连接目标 → DbGateway 连接验证（DBM_005/006 不落库）→ 成功：加密凭据（AES-GCM，D-02）UPSERT + conn_state=reachable + version 刷新 → 审计（脱敏） |
| 改密同步编排 | root-password / redis/password（D-05） | I-05 前置链 → 引擎侧改密 → 面板凭据密文 UPSERT（同请求）→ 失败返回 DBM_019（不回滚引擎侧）→ 审计（脱敏） |
| 备份导出编排 | POST /db/backup/export（D-06/D-12） | I-05 前置链 + 库实况存在（DBM_007）+ 在途检查（DBM_016）→ 标记 busy → mysqldump 参数数组执行 → 流式响应（成功流/失败 JSON 双形态）→ 解除 busy → 审计（detail 含 sizeBytes） |
| 备份导入编排 | POST /db/backup/import（D-06/D-12） | I-05 前置链 + 库存在 + 文件大小校验（DBM_014）→ 标记 busy → 落临时文件（用后即删）→ mysql 客户端参数数组执行 → 解除 busy → 审计；**导入非幂等**（SQL 重放语义，交互层二次确认前置，PRD FR-16） |
| 表行写编排（v2.3） | POST /db/row/update、/db/row/delete（D-22） | I-05 前置链（mysql/mariadb）+ 库存在（DBM_007）+ 表存在（DBM_022）+ 单列主键判定（I-10，无则 DBM_023）→ WHERE 主键=旧值参数化执行（quoteString A-DB3）→ 匹配 0 行如实反馈（DBM_024，不静默成功）→ 审计 row_updated/row_deleted（同事务脱敏，detail 不含行数据明文） |
| Mongo 文档写编排（v2.3） | POST /db/mdoc/insert、/db/mdoc/update、/db/mdoc/delete（D-23） | I-05 前置链（mongodb）+ 库/集合存在（DBM_007/025）+ JSON 服务端校验（DBM_026，insert/update）→ InsertOne/ReplaceOne(by _id)/DeleteOne(by _id) → _id 不存在/匹配 0 如实反馈（DBM_027，update/delete）→ 审计 mongo_document_inserted/updated/deleted（同事务脱敏，detail 不含文档内容明文） |
| 登录信息变更通知编排（v2.5） | POST instance/credentials、mysql/root-password、redis/password 的变更事务提交之后（三写点共用） | 变更事务已提交（新登录信息已落库，I-14 保证后续读取即新值）→ 以不随浏览器断开取消、上限 30s 的上下文按登记顺序遍历订阅方，同步调用 OnInstanceCredentialsChanged(ctx, instanceID)（v2.6：载荷只含实例标识）→ 单个订阅方返回错误/panic/超时仅记运行日志并继续下一个（不回滚、不重试、不影响已提交的变更；HTTP 响应在全部订阅方处理完毕或超时后才写出，I-13/D-30）→ 审计写入不变（变更本身的审计随原事务，通知不单独审计） |
| MongoDB 备份连接信息供给编排（v2.5） | cron-backup 执行备份调用 MongoDumpTarget（§4.10） | I-05 前置链（familyMongo：档案 DBM_002 → 引擎 DBM_018 → 可达 DBM_003 → 已配置登录信息 DBM_004）→ conn_mode=socket 则 DBM_030（零文件生成）→ 解密登录信息 → 在专用临时子目录创建 0600 密码文件（YAML `password:` 项）→ 返回连接参数与文件路径 → 调用方运行 mongodump 并在退出后调用 Release 删除（Release 幂等；删除失败记运行日志，启动清扫兜底） |

## 3. 应用/基础设施层设计

### 3.1 接口规范

| 项 | 规范 |
|----|------|
| 路径格式 | `/db/{resource}/{action}` 三段式（G1-08/M2，无双级资源例外）；资源单数（instance/database/dbuser/backup/mysql/redis/key + v2.0 新增 mongo/mdb/muser——mdb=MongoDB 库、muser=MongoDB 用户；复合缩写与 dbuser 先例同构，保三段式 G1-08）；**v2.3 新增 table/row/mcoll/mdoc（D-26：table=MySQL 表元数据面、row=MySQL 行数据面、mcoll=Mongo 集合、mdoc=Mongo 文档；删库复用 mdb 资源段 mdb/dropdb）** |
| HTTP 方法 | 读=GET，写=POST（面板内部契约，account-auth D-07 同款）；backup/export 为 POST（数据取出动作+审计，D-06） |
| 响应格式 | `{"code": 0, "message": "ok", "data": {...}}`；code=0 成功，非 0 见 3.4；**例外**：backup/export 成功=application/octet-stream 文件流（Content-Disposition: attachment; filename=`{engine-host-port}_{db}_{yyyyMMddHHmmss}.sql`），失败=JSON 错误体（双形态，D-06）；backup/import=multipart/form-data 请求 |
| 时间格式 | ISO-8601 UTC；TTL 为整数秒（-1=无过期，Redis 语义如实透传） |
| 认证/CSRF | 复用 account-auth 中间件链（AuthRequired → CsrfGuard(POST) → RoleRequired）：全部接口需会话；POST 需 X-CSRF-Token（R-02） |
| 用户类型标注 | 每接口标注 admin / admin+readonly（ADR-018；本模块无公开接口——全部位于登录会话之后） |
| 审计 | 全部 POST 接口（除 rescan 见 D-07 注）写审计（R-03，经 AuditService.Record 同事务）；GET 观测接口不写审计（查看类） |

### 3.2 依赖与约束

| 依赖 | 类型 | 约束 |
|------|------|------|
| dbmysql / dbredis 适配器（idea.md §5.3） | 数据源与动作通道 | 全部引擎交互收敛于 DbGateway（4.1.5）；mysqldump/mysql 客户端命令一律参数数组（R-08，D-06）；连接凭据仅在网关内解密使用（⚠️A18，D-02） |
| SQLite (modernc.org/sqlite) | 存储 | 档案表 db_instance（D-01）；全部 SQL 参数绑定（D-13，外部输入禁拼接）；审计与档案变更同事务 |
| AES-256-GCM + 密钥文件 | 凭据保护 | db-cred.key（0600，数据目录，D-02）；首次初始化生成、随数据目录迁移；轮换 MVP 不做 |
| account-auth | 横切 | 会话/CSRF/角色边界中间件；AuditService.Record（OHS） |
| 进程内任务表 | 在途互斥 | 导出/导入 busy 标记（内存 map，D-12，P7 过程数据；单机单进程足够） |
| CredentialChangeNotifier（v2.5；v2.6 对齐裁定） | 进程内通知契约（提供方接口与登记表由本模块 Service 实现，订阅方接口由 db-tools 实现） | 订阅方登记表（切片+互斥锁，main 装配阶段注册完毕、运行期只读；db-tools 经 `dbSvc.RegisterCredentialChangeSubscriber(dbtoolsSvc)` 注册）；三处登录信息写点提交后按登记顺序同步遍历调用 `OnInstanceCredentialsChanged(ctx, instanceID)`；订阅方错误隔离（不影响其它订阅方与主流程，I-13）；不重试、单订阅方等待上限 CREDENTIAL_NOTIFY_TIMEOUT=30s（D-30）；订阅方处理须幂等 |
| 临时密码文件目录（v2.5） | 敏感临时载体 | 面板数据目录下专用子目录（0700）；MongoDumpTarget 每次生成一个 0600 文件，Release 删除；进程启动清扫遗留文件（PRD N2）；不落库、不入日志 |
| dbmongo 适配器（mongo-driver v2，v2.0 新增） | MongoDB 数据源与动作通道 | 进程内官方 Go 库 go.mongodb.org/mongo-driver/v2（新直接依赖，D-15：拍板 Q2=A——纯 Go 无外部二进制依赖，无「宿主机客户端缺席」缺陷类；凭据经 options.Credential 结构化传递，无 URI 转义面；R-09 零外呼维持——仅连本机实例；连接超时 5s/命令超时 30s 通道级防御；SCRAM 认证 authSource=admin 固定 D-16） |

### 3.3 权限模型

角色：admin / readonly（panel_role 固定枚举）；无公开接口。

**接口权限矩阵**（44 接口，v2.3 +table/row 6 +mcoll/mdoc/mdb-dropped 8；v2.0 +mongo 7）：

| 接口 | admin | readonly | CSRF |
|------|-------|----------|------|
| GET /db/instance/list | ✓ | ✓（ADR-018 全可看） | — |
| POST /db/instance/rescan | ✓ | ✗（AUTH_008） | ✓ |
| POST /db/instance/credentials | ✓ | ✗（AUTH_008） | ✓ |
| POST /db/instance/remove | ✓ | ✗（AUTH_008） | ✓ |
| GET /db/mysql/status | ✓ | ✓（D0 含状态概览） | — |
| GET /db/mysql/processlist | ✓ | ✓（解释性决策：与慢日志同敏感级） | — |
| POST /db/mysql/root-password | ✓ | ✗（AUTH_008） | ✓ |
| GET /db/database/list | ✓ | ✓（ADR-018） | — |
| GET /db/database/charsets | ✓ | ✗（建库辅助数据，无建库入口） | — |
| POST /db/database/create / delete | ✓ | ✗（AUTH_008） | ✓ |
| GET /db/dbuser/list | ✓ | ✓（解释性决策，凭据不回显） | — |
| POST /db/dbuser/create / delete / grant / revoke | ✓ | ✗（AUTH_008） | ✓ |
| POST /db/backup/export / import | ✓ | ✗（AUTH_008：导出=数据取出+ADR-018 禁上传下载；导入=变更） | ✓ |
| GET /db/redis/info | ✓ | ✓（D0 含状态概览） | — |
| GET /db/redis/slowlog | ✓ | ✓（D0 含慢日志） | — |
| POST /db/redis/password | ✓ | ✗（AUTH_008） | ✓ |
| GET /db/key/list / ttl | ✓ | ✗（AUTH_008：key 值属数据内容取出，D0 readonly 清单未含） | —（GET 只读） |
| GET /db/mongo/status | ✓ | ✓（D0 含状态概览，同 mysql/redis 观测口径） | — |
| GET /db/mdb/list | ✓ | ✓（ADR-018 全可看） | — |
| GET /db/muser/list | ✓ | ✓（解释性决策：与 dbuser/list 同判，凭据不回显） | — |
| POST /db/muser/create / delete | ✓ | ✗（AUTH_008） | ✓ |
| POST /db/muser/grant / revoke | ✓ | ✗（AUTH_008） | ✓ |
| GET /db/table/list（v2.3） | ✓ | ✓（元数据 Q6，D-24） | — |
| GET /db/table/structure（v2.3） | ✓ | ✓（元数据 Q6，D-24） | — |
| POST /db/table/drop（v2.3） | ✓ | ✗（AUTH_008） | ✓ |
| GET /db/row/list（v2.3） | ✓ | ✗（AUTH_008：行数据属数据内容取出，Q6 沿 key/list 先例，I-11） | —（GET 只读） |
| POST /db/row/update / delete（v2.3） | ✓ | ✗（AUTH_008） | ✓ |
| GET /db/mcoll/list（v2.3） | ✓ | ✓（元数据 Q6，D-24） | — |
| POST /db/mcoll/create / drop（v2.3） | ✓ | ✗（AUTH_008） | ✓ |
| POST /db/mdb/dropdb（v2.3） | ✓ | ✗（AUTH_008） | ✓ |
| GET /db/mdoc/list（v2.3） | ✓ | ✗（AUTH_008：文档属数据内容取出，Q6 沿 key/list 先例，I-11） | —（GET 只读） |
| POST /db/mdoc/insert / update / delete（v2.3） | ✓ | ✗（AUTH_008） | ✓ |

数据权限规则：无行级隔离——readonly「全可看」含全部实例/库/用户行；变更与数据取出能力即角色边界本身（ADR-018）。**v2.3 Q6 细化（D-24/I-11）：readonly「全可看」扩展至表清单/表结构/集合清单（元数据），数据内容（行/文档）与全部写操作 admin 专属——readonly 浏览页数据区负空间「数据内容仅管理员可见」（前端不请求 row/list、mdoc/list），越界请求 AUTH_008 全局边界拒绝。**敏感字段脱敏：任何响应不含 cred_cipher/cred_username 之外的凭据形态（cred_username 可见——连接账户名非秘密；密码/密文/密钥零出口，I-02）。

### 3.4 公共规范

**错误码**（DBM_ 前缀本模块共 34 个：v2.3 +DBM_022~028，v2.3.1 补记 DBM_029〔A-DB13 编号裁定，后端 errcode 已实现、前端映射已同步〕；**v2.5 +DBM_030**〔仅进程内 OHS MongoDumpTarget 返回，无 HTTP 接口直接产生〕；**DBM_031~034（v0.8.0 基线已实发，Gate 2 W-04 补登）**〔建表重名 / SQL 工作台语句校验与执行 / Redis 键写入；后端 errcode 已实现、前端 DBM_ERROR_TEXT 已同步〕；鉴权/CSRF/越界/参数校验复用 account-auth 码族 AUTH_001/002/003/008/012）：

| code | 标识 | HTTP 语义 | 说明 |
|------|------|----------|------|
| DBM_001 | INVALID_INSTANCE_ID | 参数错误 | instanceId 非法（R-14） |
| DBM_002 | INSTANCE_NOT_FOUND | 拒绝 | 实例档案不存在（已移除/从未纳管） |
| DBM_003 | INSTANCE_UNREACHABLE | 拒绝 | 实例连接不可达——连接状态 unreachable，治理/观测前置拒绝（data.reason；启停实例归 service-mgmt） |
| DBM_004 | CREDENTIALS_NOT_SET | 拒绝 | 实例未配置账号密码（仅探测到，不可治理；data.hint=credentials） |
| DBM_005 | CREDENTIALS_INVALID | 拒绝 | 账号密码验证失败：认证被拒（账户不存在/host 匹配落空/密码不符等——MySQL 1045 不区分诸因统一拒绝；data.reason=服务器原文；不落库，D-03。v2.1：前端凭据弹窗内联呈现 reason+按引擎族可操作排查指引，文案不再断言「用户名或密码错误」） |
| DBM_006 | CONN_TEST_FAILED | 操作失败 | 账号密码验证失败：连接失败——凭据验证失败=网络/socket 层（连不上，区别于 DBM_005；data.reason=服务器原文，v2.1 前端内联呈现；不落库） |
| DBM_007 | DATABASE_NOT_FOUND | 拒绝 | 目标数据库不存在（实况校验） |
| DBM_008 | DATABASE_EXISTS | 参数冲突 | 同名数据库已存在（实况，PRD N2） |
| DBM_009 | DBUSER_NOT_FOUND | 拒绝 | 目标数据库用户不存在（实况） |
| DBM_010 | DBUSER_EXISTS | 参数冲突 | 同名同 host 用户已存在（实况） |
| DBM_011 | GRANT_NOT_FOUND | 参数冲突 | revoke 目标授权关系不存在（实况，D-10） |
| DBM_012 | DUMP_FAILED | 操作失败 | 数据库导出失败——mysqldump 执行失败（磁盘/权限/锁，data.reason；不虚构成功，PRD N2） |
| DBM_013 | IMPORT_FAILED | 操作失败 | 数据库导入失败（非法 SQL/中断，data.reason；不自动回滚，PRD N2） |
| DBM_014 | DUMP_SIZE_EXCEEDED | 拒绝 | 导入文件超过大小上限（512MiB）——导入文件超过 DUMP_SIZE_LIMIT=512MiB（D-06） |
| DBM_015 | KEY_NOT_FOUND | 拒绝 | TTL 查询的 key 不存在（实况；过期即消失） |
| DBM_016 | INSTANCE_BUSY | 操作拒绝 | 实例有导出/导入任务正在进行，请稍后重试（D-12 内存任务表） |
| DBM_017 | INVALID_PATTERN | 参数错误 | key 匹配模式非法（R-14；禁 KEYS 全量语义） |
| DBM_018 | ENGINE_MISMATCH | 参数错误 | 接口与实例引擎不符（I-05 前置链：mysql 族接口对 redis 实例或反之） |
| DBM_019 | CRED_SYNC_FAILED | 部分失败 | 密码已修改，但面板保存的账号密码同步失败——引擎侧改密成功、面板密文同步失败（D-05；data.recoverHint=credentials；不回滚引擎侧） |
| DBM_020 | IDENTITY_CONFLICT | 参数冲突 | 连接目标与既有实例档案冲突——连接目标纠正后 identity_key 与既有档案冲突（I-01，D-03） |
| DBM_021 | CHANNEL_UNAVAILABLE | 操作失败 | 数据库命令行工具不可用（宿主机未安装 mysql/redis-cli）——引擎客户端通道不可用（宿主机未检出 mysql/redis-cli 二进制；data.reason；区别于 DBM_006——实例可能正常，缺的是客户端；v1.2 补齐——此前该哨兵无映射裸落 INTERNAL） |
| DBM_022（v2.3） | TABLE_NOT_FOUND | 拒绝 | 目标表不存在（实况校验；table/structure、table/drop、row/* 前置） |
| DBM_023（v2.3） | NO_SINGLE_PK | 拒绝 | 该表无单列主键，不支持行级编辑/删除——表无单列主键，行写禁用（I-10/D-22；data.reason 如实提示原因——无主键/复合主键；前端入口禁用态同源判定，服务端为最终守卫） |
| DBM_024（v2.3） | ROW_NOT_FOUND | 拒绝 | 行已不存在或主键值已被修改——行定位失败（WHERE 主键=旧值匹配 0 行——行已删除或主键值已被面板外修改；不静默成功，PRD N2 v1.2） |
| DBM_025（v2.3） | COLLECTION_NOT_FOUND | 拒绝 | 目标集合不存在（实况校验；mcoll/drop、mdoc/* 前置） |
| DBM_026（v2.3） | INVALID_DOCUMENT_JSON | 参数错误 | 文档 JSON 非法（服务端校验 R-14；前端拦截为先，服务端为最终守卫；mdoc/insert、mdoc/update） |
| DBM_027（v2.3） | DOCUMENT_NOT_FOUND | 拒绝 | 文档已不存在（_id 定位匹配 0——已删除/从未存在；mdoc/update、mdoc/delete；不静默成功） |
| DBM_028（v2.3） | SYSTEM_DATABASE_PROTECTED | 拒绝 | 系统库（admin/config/local）不可删除——Mongo 系统库（admin/config/local）删除保护（I-12/D-25；mdb/dropdb 服务端硬校验） |
| DBM_029（v2.3.1 补记） | ENGINE_UNAUTHORIZED | 拒绝 | 引擎操作被拒（当前账号权限不足）——引擎操作被拒——凭据账户权限不足（身份对但无权执行该命令，区别于 DBM_005 认证被拒〔身份错〕；data.reason=引擎原文，如 MongoDB Unauthorized code 13；触达 mongo/status、muser/*、v2.3 全部 mongo 治理接口〔translateGatewayErr 对 dbmongo.ErrUnauthorized 统一翻译〕。编号沿革 A-DB13：v0.1.4 修复轮原占 DBM_022，v2.3 定稿 DBM_022=TABLE_NOT_FOUND 后续接空号改 DBM_029，符号 ErrDBMEngineUnauthorized/语义不变；本行为设计侧补记——后端已实发、前端 DBM_ERROR_TEXT/两 Mongo 弹窗判定已同步〔Gate 2 E1/AL-005 闭环〕） |
| DBM_030（v2.5） | BACKUP_TARGET_UNSUPPORTED | 拒绝 | 备份目标不支持（D-28）：进程内 OHS MongoDumpTarget 对 socket 连接方式的 mongodb 实例拒绝提供连接信息与登录信息（data.reason="socket_mode"，零文件生成）——mongodump 经 unix socket 建连的参数形态未经实机验证，且与 mongo-express「须 TCP 模式实例」（D-07/api-db-tools）同口径；**仅由进程内 OHS 返回、无 HTTP 接口直接产生**——消费方 cron-backup 在执行期收到后按执行失败如实记录原因（任务保存阶段已按 InstanceArchive 提前以 CB_001 拒绝，本码为执行期防御路径）；本模块前端映射无需新增（DBM_ERROR_TEXT 不消费本码）；**socket 方式备份已裁决不支持**（D0 §8.1，2026-11-30 用户接受；prd-database-mgmt.md 待对齐-12 已回填） |
| DBM_031（Gate 2 补登） | TABLE_EXISTS | 参数冲突 | 同名表已存在（建表实况前置；ErrDBMTableExists；固定文案「同名表已存在」/「A table with the same name already exists」；POST /db/table/create 重名拒绝，区别于 DBM_008 同名库已存在） |
| DBM_032（Gate 2 补登） | SQL_REJECTED | 参数错误 | 语句为空，或一次写了多条语句（SQL 工作台 POST /db/sql/exec 语句被拒——空语句，或除末尾分号外还有分号〔一次只执行一条〕；ErrDBMSQLRejected；固定文案「语句为空，或一次写了多条语句」/「Statement is empty or contains multiple statements」） |
| DBM_033（Gate 2 补登） | SQL_FAILED | 操作失败 | 语句执行失败（SQL 工作台 POST /db/sql/exec 执行失败；data.reason=引擎原文或超时说明〔执行超过 30 秒〕；ErrDBMSQLFailed；固定文案「语句执行失败」/「Statement execution failed」） |
| DBM_034（Gate 2 补登） | KEY_WRITE_FAILED | 操作失败 | 键操作失败（Redis 键写入失败——POST /db/key/set、/db/key/append、/db/key/delete、/db/key/expire 写入通道错误；data.reason，不含完整大值；ErrDBMKeyWriteFailed；固定文案「键操作失败」/「Key operation failed」） |

**枚举**（引用均在 workspace/01-solution/04-business-enum.md 定稿；本模块 D2 定稿 3 项 + D3 新增 grant_level/mongo_role 2 项；**v2.3 零新增枚举**——表存储引擎/排序规则为实例实况开放集合沿字符集先例不入池，审计动作码为常量非池枚举；v2.0 遗漏本表补正：db_engine +mongodb、mongo_role 行补列）：

| 枚举标识 | 取值 | 用途 |
|---------|------|------|
| db_engine | mysql \| mariadb \| redis \| mongodb | 档案引擎列/清单筛选/接口路由（I-05；mongodb v2.0 扩值，迁移 011） |
| db_conn_mode | socket \| tcp | 连接方式（identity_key 组装，D-01） |
| instance_conn_state | reachable \| unreachable | 探测态（I-03；无流转语义） |
| grant_level | readonly \| write \| all | 库级授权三档（D-10；v1.0 入池） |
| mongo_role | read \| readWrite \| dbAdmin | MongoDB 库级角色三档（D-19；v2.0 入池，本表 v2.3 补列） |
| audit_result（复用） | success \| failure | 审计结果（OHS 契约） |

**业务常量**：审计动作码（D-13 基础 13 个 + v2.0 mongo_user_created/deleted/granted/revoked 4 个 + v2.2 instance_bootstrapped + **v2.3 新增 10 个：table_dropped/row_updated/row_deleted/mongo_database_dropped/mongo_collection_created/mongo_collection_dropped/mongo_document_inserted/mongo_document_updated/mongo_document_deleted/instance_merged**，共 28 个，action 列存码、category=change；instance_bootstrapped detail={engine, connMode, status}，**不含密码**，安装后配置就绪注册审计 §4.6；**v2.3 detail 脱敏口径：行写/文档写 detail 仅含对象定位（instanceId/database/table/主键值或 _id）与动作结果，不含行数据/文档内容明文**；instance_merged detail={engine, identityKey, reason:"redundant_socket_tcp_reachable"}，rescan 保守清理专用 D-21）；**v2.3 分页常量：TABLE_PAGE_LIMIT/DOC_PAGE_LIMIT 默认 20 上限 100（D-22/D-23）**；DISCOVERY_PROBE_SET（D-07 探测集）；MYSQL_STATUS_FIELDS / REDIS_INFO_FIELDS（D-08 白名单）；KEY_SCAN_COUNT=200、SLOWLOG_LIMIT 默认 50 上限 200（D-09）；DUMP_SIZE_LIMIT=512MiB、mysqldump 参数模板 `--single-transaction --routines --triggers --hex-blob`（D-06）；grant_level→权限映射表（D-10：readonly→SELECT、write→SELECT,INSERT,UPDATE,DELETE、all→ALL PRIVILEGES，库级 `db.*`）；建库默认 charset=utf8mb4（D-11）；**v2.6：CREDENTIAL_NOTIFY_TIMEOUT=30s**（登录信息变更通知对单个订阅方的等待上限，D-30）。

## 4. 聚合根与领域对象详细设计

### 4.1 db_instance / redis_instance（聚合根，合一档案表）

#### 4.1.1 领域模型

**表结构组合**：db_instance 单表（合一档案，D-01；凭据为内嵌值对象列组，domain-model v1.9）。

**字段清单**：

db_instance：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 聚合根标识（instanceId） |
| identity_key | TEXT | NOT NULL UNIQUE | 消重锚点（I-01）：socket=`engine\|socket:{path}`、tcp=`engine\|tcp:{host}:{port}` |
| engine | TEXT | NOT NULL CHECK(in mysql,mariadb,redis) | db_engine；mysql/mariadb→db_instance 聚合、redis→redis_instance 聚合 |
| conn_mode | TEXT | NOT NULL CHECK(in socket,tcp) | db_conn_mode |
| socket_path | TEXT | NULL | socket 模式必填/唯一来源；tcp 模式 NULL |
| host | TEXT | NULL | tcp 模式必填（默认 localhost）；socket 模式 NULL |
| port | INTEGER | NULL | tcp 模式必填（1~65535）；socket 模式 NULL |
| version | TEXT | NULL | 连接建立后实况刷新（D-04：仅 credentials/rescan 写）；探测初期可空，如实呈现 |
| conn_state | TEXT | NOT NULL DEFAULT 'unreachable' CHECK(in reachable,unreachable) | instance_conn_state 探测态（I-03） |
| cred_username | TEXT | NULL | 凭据值对象-账户名（可见，3.3 脱敏声明）；NULL=未配置凭据（DBM_004 判据） |
| cred_cipher | TEXT | NULL | 凭据值对象-密码密文（AES-256-GCM，D-02）；**零出口**（I-02） |
| cred_updated_at | DATETIME | NULL | 凭据最近更新（呈现用） |
| discovered_at | DATETIME | NOT NULL | 首次发现时间 |
| updated_at | DATETIME | NOT NULL | — |

**不变量**（聚合内）：

| 编号 | 不变量 |
|------|--------|
| I-07 | conn_mode=socket ⇔ socket_path 非空且 host/port 为空；conn_mode=tcp ⇔ host/port 非空且 socket_path 为空（服务端校验 R-14，AUTH_012） |
| I-08 | port ∈ 1~65535；socket_path 为绝对路径形态 |
| I-09 | cred_cipher 与 cred_username 同进同空（凭据值对象整体替换，D-05「同步」语义）；密文可解性由写入路径保证（加密失败=接口失败不落库） |

**领域服务**：InstanceProber（DISCOVERY_PROBE_SET 探测 + identity 归并登记，D-07）、CredentialVault（AES-256-GCM 加解密 + db-cred.key 管理，D-02）、ConnTargetResolver（identity_key 组装/校验，D-01/D-03）、CredentialService（先验证后落库编排，D-03）、PasswordSyncService（改密两步编排，D-05）、BackupService（导出/导入 + busy 任务表，D-06/D-12）、ObservationService（概览/进程/慢日志/key 白名单读取，D-08/D-09）。

#### 4.1.2 状态模型

无状态机（domain-model v1.9 D2 判定 + PRD 第六部分辨析）：conn_state 为探测态（I-03，每次探测整值覆盖）；纳管/移除=记录存在/删除（⚠️A20）；凭据已配置/未配置=派生属性（cred_username 非空）。无审批环节；无状态历史表（操作追溯经 audit_log，动作码 D-13）。

#### 4.1.3 子流程设计

无（导出/导入为单动作过程（D-12 在途互斥），探测为后台机制链路——domain-model v1.9 第四部分声明）。

#### 4.1.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /db/instance/list | GET | admin+readonly | 双引擎统一实例清单（触发进程内首次探测，D-07） |
| /db/instance/rescan | POST | admin | 手动重新探测（写审计；自动探测不写，D-07） |
| /db/instance/credentials | POST | admin | 凭据配置与连接验证（先验证后落库，D-03） |
| /db/instance/remove | POST | admin | 移除纳管（在途守卫 DBM_016；不卸载不删数据，⚠️A20） |
| /db/mysql/status | GET | admin+readonly | MySQL 状态概览（白名单 D-08） |
| /db/mysql/processlist | GET | admin+readonly | 进程列表实时快照 |
| /db/mysql/root-password | POST | admin | root 密码修改（两步同步，D-05） |
| /db/redis/info | GET | admin+readonly | Redis info 概览（白名单 D-08） |
| /db/redis/slowlog | GET | admin+readonly | 慢日志清单（条数上限 D-09） |
| /db/redis/password | POST | admin | Redis 密码设置（两步同步，D-05） |
| /db/backup/export | POST | admin | mysqldump 导出=文件流（D-06；双形态响应） |
| /db/backup/import | POST | admin | SQL 文件导入（multipart；非幂等，二次确认前置） |

**接口详情**（全部 POST 隐含 CSRF 与 AUTH_008 角色边界；mysql 族接口隐含 I-05 引擎匹配 DBM_018、redis 族同理；观测/治理接口隐含 reachable/凭据前置 DBM_003/004，不再逐条重复）：

- **GET /db/instance/list**：query `{engine?(db_engine)}`。处理：进程内未探测过则先触发自动探测（系统机制不写审计，D-07；**v2.3 两阶段 TCP 优先登记 D-21**）→ 读表按 discovered_at 排序 → engine 筛选。响应 data=`{items:[{id, engine, connMode, socketPath?:string|null, host?:string|null, port?:number|null, version?:string|null, connState, credentialsSet:boolean, credUsername?:string|null, credUpdatedAt?:string|null, discoveredAt, redundantSocket:boolean（v2.3 新增，D-21：conn_mode=socket 且同 engine 本机 TCP 档案存在且可达时派生 true，其余 false——已配凭据冗余 socket 行保留+标注口径）}], generatedAt}`（cred_cipher/密钥零下发，I-02；**可空字段 JSON null≠TS undefined，前端类型须显式 | null——children:null 先例同口径**）。审计：—（查看类）。**v2.3 呈现注（F1/F2，D4 承载）**：TCP 优先登记下常见情况天然一行 TCP；清单说明文案与状态/凭据 Tag 语义 tooltip+图例归前端（绿=可达/橙=不可达，仅连通性不代表凭据正确），本接口 DTO 除 redundantSocket 外零变更。
- **POST /db/instance/rescan**：无 req。处理：探测编排（2.3，**v2.3 两阶段 D-21**）：TCP 目标探测登记/更新 → socket 目标按引擎 TCP 可达性跳过登记或兜底 → **保守清理：同 engine 本机 TCP 可达且 !credentialsSet 的 socket 档案 DELETE（审计 instance_merged 同事务）；已配凭据 socket 行保留（redundantSocket 标注经 list 呈现）**。响应 data=`{discovered:n, updated:n, merged:n（v2.3 新增：本轮保守清理的冗余 socket 行数，additive 字段）}`。审计：instance_rescanned（change，detail={discovered,updated,merged}）+ 每清理行 instance_merged（change，同事务）。
- **POST /db/instance/credentials**：req `{instanceId, connMode?, socketPath?, host?, port?, username, password}`（连接目标纠正字段可选，D-03）。校验：instanceId（DBM_001/002）；纠正字段 I-07/I-08（AUTH_012）；identity 重算冲突 DBM_020。执行：凭据接管编排（2.3）——DbGateway 连接验证：认证失败 DBM_005（不落库）、网络层失败 DBM_006（不落库，含未分类引擎失败归并）、客户端通道不可用 DBM_021（不落库）；成功：CredentialVault 加密 UPSERT + conn_state=reachable + version 实况刷新。响应 data=`{instanceId, connState:"reachable", version}`。审计：instance_credentials_set（change，detail={engine, connMode}，**不含密码**）。**v2.5：变更事务提交后触发登录信息变更通知（§4.9/D-29，D0 报告 B7）**。
- **POST /db/instance/remove**：req `{instanceId}`。校验：DBM_001/002；在途检查 DBM_016（D-12）。执行：DELETE 档案行（连带凭据密文；不卸载实例/不停进程/不删数据，⚠️A20；交互层二次确认文案明示「不删除数据」）。响应 data=`{instanceId}`。审计：instance_removed（change，detail={engine, identityKey}）。
- **GET /db/mysql/status**：query `{instanceId}`。I-05 前置（engine∈mysql/mariadb）。响应 data=`{version, variables:{...MYSQL_STATUS_FIELDS 白名单 ≤10 项}}`（实时读取，不落库不缓存，D-04/D-08）。审计：—。
- **GET /db/mysql/processlist**：query `{instanceId}`。I-05 前置。响应 data=`{items:[{id, user, host, db, command, timeSec, state, info}], generatedAt}`。审计：—。
- **POST /db/mysql/root-password**：req `{instanceId, newPassword}`。I-05 前置。执行：改密同步编排（2.3，D-05）。响应：成功 data=`{instanceId, synced:true}`；同步失败 DBM_019（data.recoverHint="credentials"）。审计：instance_root_password_changed（change，detail 不含新旧密码）。**v2.5：面板侧登录信息同步提交后触发登录信息变更通知（§4.9/D-29）；DBM_019 分支不通知**。
- **GET /db/redis/info**：query `{instanceId}`。I-05 前置（engine=redis）。响应 data=`{sections:{server:{version,...}, clients:{connectedClients,...}, memory:{usedMemoryHuman, maxMemoryHuman}, stats:{totalConnectionsReceived, keyspaceHits, keyspaceMisses}}}`（REDIS_INFO_FIELDS 白名单，D-08）。审计：—。
- **GET /db/redis/slowlog**：query `{instanceId, limit?(默认 50，上限 200)}`。I-05 前置。响应 data=`{items:[{id, timestamp, durationUs, command}], generatedAt}`。审计：—。
- **POST /db/redis/password**：req `{instanceId, newPassword}`。I-05 前置。执行：SetRequirepass（面板建连即旧密码验证——修改场景天然满足验证语义，D-05）→ 同请求同步密文。响应/DBM_019 同 root-password。审计：redis_password_set（change，脱敏）。**v2.5：面板侧登录信息同步提交后同样触发登录信息变更通知（§4.9/D-29；Redis 无对应集成工具，订阅方收到后无动作）**。
- **POST /db/backup/export**：req `{instanceId, database}`（JSON）。I-05 前置（mysql/mariadb）+ 库实况存在（DBM_007）+ 在途 DBM_016。执行：备份导出编排（2.3，D-06）——mysqldump 参数数组执行（--single-transaction --routines --triggers --hex-blob + charset 按库实况组装）。响应：成功=SQL 文件流（octet-stream + Content-Disposition，D-06 命名规则）；失败=DBM_012（data.reason）JSON 体。审计：database_exported（change，detail={database, sizeBytes}）。
- **POST /db/backup/import**：multipart `{instanceId, database, file}`。校验：I-05 前置 + 库存在（DBM_007）+ 文件非空且 ≤512MiB（DBM_014）+ 在途 DBM_016；**非幂等**（SQL 重放，交互层二次确认前置，PRD FR-16）。执行：临时文件落盘（执行后即删，D-06）→ mysql 客户端参数数组导入。响应 data=`{instanceId, database, sizeBytes}`；失败 DBM_013（data.reason，不自动回滚）。审计：database_imported（change）。

**跨接口复用规则**：连接目标解析统一 ConnTargetResolver（I-01/I-07）；验证与建连统一 DbGateway.Ping（credentials 与全部治理接口共用）；凭据加解密统一 CredentialVault（零出口）；改密同步统一 PasswordSyncService；导出/导入统一 BackupService（busy 任务表互斥）；审计统一 AuditService.Record（D-13 脱敏）；观测白名单统一 ObservationService（D-08/D-09）。

**幂等语义**：credentials 可重入（重复验证通过即覆盖生效）；remove 重复提交报 DBM_002（如实）；grant 幂等（重复授权结果一致）；revoke 第二次报 DBM_011（如实）；export 重复提交经在途 DBM_016 拒绝（执行完成后可再次导出新产物）；import **非幂等**（二次确认前置）；create 类非幂等（DBM_008/010 如实报错）；delete 类非幂等（DBM_007/009 如实报错，不静默成功）。防重复提交为前端在途态（P3），非服务端一致性手段。

#### 4.1.5 领域事件与集成

无 MQ、无领域事件（R-09 单机零外呼）。仓储契约：`InstanceRepository { List, GetById, GetByIdentity, Create, UpdateConnState, UpdateCredentials, Delete }`（全部参数绑定，D-13）。关联域调用（出站）：AuditService.Record（account-auth OHS，R-03）。**本机资源侧网关契约**（进程内适配层，非 SQL；dbmysql/dbredis 适配器承载，idea.md §5.3；引擎协议概念止步于此）：

```
DbGateway（MySQL/MariaDB 由 dbmysql 承载、Redis 由 dbredis 承载）{
  // MySQL/MariaDB
  Ping(inst, target) error                            // 连接验证（认证/网络错误归一为 DBM_005/006 语义）
  ListDatabases(inst) ([]{name, charset}, error)      // 实况库清单（I-04 实时）
  CreateDatabase(inst, name, charset) error           // 建库（重名→DBM_008）
  DropDatabase(inst, name) error                      // 删库（不存在→DBM_007）
  ShowCharsets(inst) ([]string, error)                // 字符集实况（D-11）
  ListUsers(inst) ([]{username, host, grants:[{db, raw}]}, error)
  CreateUser(inst, username, host, password) error    // 密码止步于网关内（I-02）
  DropUser(inst, username, host) error
  Grant(inst, username, host, db, level) error        // grant_level→权限映射（D-10 常量表）
  Revoke(inst, username, host, db) error              // 按库回收三档权限
  AlterRootPassword(inst, newPassword) error
  StatusVariables(inst) (version string, vars map, error)   // MYSQL_STATUS_FIELDS 白名单（D-08）
  ProcessList(inst) ([]ProcessRow, error)
  DumpDatabase(inst, db) (io.ReadCloser, error)       // mysqldump 参数数组（D-06 模板；R-08）
  ImportDatabase(inst, db, r io.Reader) error         // mysql 客户端参数数组（临时文件由调用方治理）
  // Redis
  Ping(inst, target) error
  InfoFields(inst) (sections map, error)              // REDIS_INFO_FIELDS 白名单（D-08）
  Slowlog(inst, n) ([]SlowlogEntry, error)
  SetRequirepass(inst, newPassword) error
  ScanKeys(inst, cursor, pattern, count) (nextCursor, []{key, type}, error)  // D-09；禁 KEYS
  KeyTTL(inst, key) (ttlSec int64, error)             // -1=无过期；不存在→DBM_015
  // MySQL 表级治理（v2.3，D-22；dbmysql 承载，CLI query() 通道 R-08 参数数组）
  ListTables(inst, db) ([]{name, engine, rowEstimate, dataSizeBytes, collation, comment}, error)
      // information_schema.TABLES 实况投影；行数估算（TABLE_ROWS，InnoDB 统计值如实标注估算语义）
  TableStructure(inst, db, table) ([]{column, type, nullable, key, default, extra, comment}, error)
      // information_schema.COLUMNS 实况投影；key 含 PRI 判定单列主键（I-10）
  TableRows(inst, db, table, offset, limit) (rows []map[string]any, total int64, error)
      // JSON_OBJECT 逐行聚合（先取列名再构造 SELECT JSON_OBJECT(...) LIMIT ?,?，batch 转义还原后解析）
      // 列值 JSON null=NULL 语义（≠TS undefined）；total=COUNT(*) 实况
  DropTable(inst, db, table) error                    // DROP TABLE（不存在→DBM_022；不可逆）
  UpdateRow(inst, db, table, pkColumn, pkValue, values map[string]any) (affected int64, error)
      // WHERE pkColumn=pkValue 参数化（quoteString A-DB3）；values 含 null→SET col=NULL；affected=0→DBM_024
  DeleteRow(inst, db, table, pkColumn, pkValue) (affected int64, error)
      // WHERE pkColumn=pkValue 参数化；affected=0→DBM_024
}
InstanceProber 组合 DISCOVERY_PROBE_SET 两阶段探测（TCP 优先/socket 兜底，D-21）+ InstanceRepository 归并登记（D-07）+ rescan 保守清理（D-21）
```

约束：全部引擎命令/查询经 dbmysql/dbredis 适配器执行，外部命令一律参数数组（R-08，D-06）；凭据明文仅在网关内解密后建连使用，不外泄任何调用方（⚠️A18，D-02）；引擎方言（SQL 转义/协议错误）翻译为 DBM_ 错误语义，不渗透接口层。**v2.5 补记**：DumpDatabase 的进程外消费方为 cron-backup（经 BackupInstanceGateway.DumpStream 转调，§4.10——导出接口 backup/export 与定时备份共用同一网关方法与 D-06 参数模板，v1.0 §5.1「预期暴露」至此兑现）。

### 4.2 database（域内对象-实体，引擎实况投影）

#### 4.2.1 领域模型

**表结构组合**：无表（domain-model v1.9 D2 判定零库台账——库的事实源在 MySQL 实况，面板外建库自动反映，与 site 零站点台账同哲学）。投影条目字段：`{name, charset}`（经 DbGateway.ListDatabases 每请求实时读取，D-04）。

**不变量**：I-04（零台账一致性，恒实况读取）；库名标识=所属实例+库名（建删/授权/备份按此寻址，实况校验 DBM_007/008）。

**领域服务**：复用 DbGateway（ListDatabases/CreateDatabase/DropDatabase/ShowCharsets）。

#### 4.2.2 状态模型 / 4.2.3 子流程设计

无状态机（PRD 第六部分辨析）；无子流程。

#### 4.2.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /db/database/list | GET | admin+readonly | 库清单（实时投影） |
| /db/database/charsets | GET | admin | 建库字符集实况候选（D-11） |
| /db/database/create | POST | admin | 建库（name+charset） |
| /db/database/delete | POST | admin | 删库（不可逆；二次确认前置） |

**接口详情**：

- **GET /db/database/list**：query `{instanceId}`。I-05 前置（mysql/mariadb）。响应 data=`{items:[{name, charset}], generatedAt}`。审计：—。
- **GET /db/database/charsets**：query `{instanceId}`。I-05 前置。响应 data=`{items:["utf8mb4", ...]}`（实况开放集合，非固定枚举，D-11）。审计：—。
- **POST /db/database/create**：req `{instanceId, name, charset?}`（charset 空取默认 utf8mb4，D-11）。校验：I-05 前置；name 库名形态白名单（R-14，AUTH_012）；charset ∈ 实况候选（AUTH_012）；同名库实况校验 DBM_008。响应 data=`{instanceId, name, charset}`。审计：database_created（change）。
- **POST /db/database/delete**：req `{instanceId, name}`。校验：I-05 前置；库存在 DBM_007（不静默成功）。响应 data=`{instanceId, name}`。审计：database_dropped（change；不可逆操作，交互层强制二次确认）。

### 4.3 db_user（域内对象-实体，引擎实况投影）

#### 4.3.1 领域模型

**表结构组合**：无表（零台账同 4.2.1）。投影条目字段：`{username, host, grants:[{database, level}]}`（授权关系为值对象投影：实况 raw 权限经 D-10 映射表归并三档呈现；库外/未识别权限不呈现不回收，如实口径）。

**不变量**：I-04（零台账）；用户标识=所属实例+用户名+host；密码只写不读（任何响应不含密码形态字段，I-02 同源纪律）。

**领域服务**：复用 DbGateway（ListUsers/CreateUser/DropUser/Grant/Revoke）+ GrantLevelMapper（D-10 映射）。

#### 4.3.2 状态模型 / 4.3.3 子流程设计

无状态机；无子流程。

#### 4.3.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /db/dbuser/list | GET | admin+readonly | 用户清单（凭据不回显） |
| /db/dbuser/create | POST | admin | 建用户（username+host+password） |
| /db/dbuser/delete | POST | admin | 删用户（连带回收既有授权，引擎语义） |
| /db/dbuser/grant | POST | admin | 库级授权（三档 grant_level，D-10） |
| /db/dbuser/revoke | POST | admin | 按库回收授权 |

**接口详情**：

- **GET /db/dbuser/list**：query `{instanceId}`。I-05 前置。响应 data=`{items:[{username, host, grants:[{database, level}]}], generatedAt}`（无任何密码字段；readonly 同等可用，D1 解释性决策）。审计：—。
- **POST /db/dbuser/create**：req `{instanceId, username, host, password}`。校验：I-05 前置；username/host 形态（R-14，host 支持 `%` 通配惯例）；同名同 host 实况校验 DBM_010。响应 data=`{instanceId, username, host}`。审计：dbuser_created（change，detail 不含密码）。
- **POST /db/dbuser/delete**：req `{instanceId, username, host}`。校验：用户存在 DBM_009。执行：DropUser（引擎语义连带回收授权）。响应 data=`{instanceId, username, host}`。审计：dbuser_deleted（change）。
- **POST /db/dbuser/grant**：req `{instanceId, username, host, database, level(grant_level)}`。校验：I-05 前置；用户存在 DBM_009、库存在 DBM_007；level ∈ grant_level（AUTH_012）。响应 data=`{instanceId, username, host, database, level}`。审计：dbuser_granted（change）。
- **POST /db/dbuser/revoke**：req `{instanceId, username, host, database}`。校验：授权关系存在 DBM_011（实况，如实报错）。响应 data=`{instanceId, username, host, database}`。审计：dbuser_revoked（change）。

### 4.4 key 浏览（Redis 实况只读投影，过程数据链路）

#### 4.4.1 领域模型

**表结构组合**：无表、无领域对象（key 条目/类型/TTL 为引擎实况只读投影，PRD 第九部分过程数据 P2/P4——事实源在 Redis 侧，面板无留存语义；区别于 monitoring metric 的面板侧缓冲）。链路恒经 DbGateway.ScanKeys/KeyTTL（D-09），**严格只读无任何写出口**（MVP 边界 OUT-3：不做编辑/删除/发布订阅）。

#### 4.4.2 状态模型 / 4.4.3 子流程设计

无状态机（TTL 为倒计时属性）；无子流程。

#### 4.4.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /db/key/list | GET | admin | key 清单（SCAN 游标分页，admin 专属——key 值属数据内容取出） |
| /db/key/ttl | GET | admin | 单 key TTL 查看 |

**接口详情**：

- **GET /db/key/list**：query `{instanceId, cursor?(默认 "0"), pattern?(默认 "*")}`。I-05 前置（engine=redis）；pattern 形态校验（DBM_017，禁 KEYS 全量语义，R-14）。执行：SCAN cursor MATCH pattern COUNT 200（D-09）。响应 data=`{nextCursor, complete:boolean(nextCursor="0"), items:[{key, type}], generatedAt}`。审计：—（查看类；admin 专属查看）。
- **GET /db/key/ttl**：query `{instanceId, key}`。I-05 前置；key 存在校验 DBM_015（实况——过期即消失，如实）。响应 data=`{key, ttlSec}`（-1=无过期，Redis 语义如实透传）。审计：—。

#### 4.4.5 领域事件与集成

无（只读链路；网关契约见 4.1.5 DbGateway Redis 节）。

### 4.5 MongoDB 治理（mongo 实况投影，v2.0 新增）

#### 4.5.1 领域对象与网关

- 领域对象：mongodb 实例=db_instance 聚合根 engine 扩值（D-01 合一表迁移 011）；mongo 库/用户=实况实时投影零落库（I-04 同构，D-18/D-19）。
- 网关契约：**MongoGateway**（进程内 mongo-driver 通道，D-15）——Available（恒 nil，无二进制依赖）/Ping/ServerVersion/ListDatabases/StatusSummary/ListUsers/CreateUser/DropUser/GrantRole/RevokeRole；哨兵复用 dbmysql 族（ErrAuthRejected/ErrConnFailed/ErrQueryFailed 归一）由 translateGatewayErr/translatePingErr 翻译（D-16）。**v2.3 扩展（D-23/D-25，dbmongo 承载，既有 dial/withClient）**：

```
MongoGateway 扩展方法（v2.3）{
  DropDatabase(inst, db) error                        // dropDatabase（系统库保护 I-12 由服务层前置，DBM_028）
  ListCollections(inst, db) ([]{name, docCount, sizeBytes}, error)
      // ListCollections 实况 + estimatedDocumentCount/collStats（文档数估算语义如实）
  CreateCollection(inst, db, name) error              // createCollection（重名→DBM_008 语义复用）
  DropCollection(inst, db, name) error                // dropCollection（不存在→DBM_025）
  ListDocuments(inst, db, coll, skip, limit) (docs []map[string]any, total int64, error)
      // find skip/limit + CountDocuments；_id 置顶呈现由前端排序（响应保引擎自然序）
  InsertDocument(inst, db, coll, doc map[string]any) (insertedId any, error)
      // InsertOne；_id 冲突→引擎错误如实（DBM_008 语义复用，data.reason）
  ReplaceDocument(inst, db, coll, id any, doc map[string]any) (matched int64, error)
      // ReplaceOne by _id（_id 不可变更，服务层剥离/校验）；matched=0→DBM_027
  DeleteDocument(inst, db, coll, id any) (deleted int64, error)
      // DeleteOne by _id；deleted=0→DBM_027
}
```

- 前置链：I-05 同构——mongo 族接口要求 engine=mongodb（DBM_018）；reachable/凭据前置（DBM_003/004）。**v2.3：mcoll/mdoc/mdb/dropdb 同链（I-05 扩展）+ 集合存在 DBM_025（mdoc/* 与 mcoll/drop）+ JSON 校验 DBM_026（mdoc/insert/update）+ 系统库保护 DBM_028（mdb/dropdb）**。

#### 4.5.2 接口详情（7 接口；POST 隐含 CSRF+admin，D-19 角色矩阵见 3.3）

- **GET /db/mongo/status**：query `{instanceId}`。响应 data=`{version, uptimeSec, connections:{current,available}, memResidentMb, opcounters:{insert,query,update,delete}}`（serverStatus 白名单 D-08 同构 ≤10 项：version/uptime/connections.current/connections.available/mem.resident/opcounters.insert/query/update/delete）。审计：—。
- **GET /db/mdb/list**：query `{instanceId}`。响应 data=`{items:[{name, sizeBytes, collections}], generatedAt}`（ListDatabases 实况投影；系统库 admin/config/local 如实返回）。审计：—。**v2.3 修订（rule_changed，ADR-031/D-25）**：D-18「只读投影」口径废止——本清单为可管理清单（前端行操作「浏览集合」→mcoll/list、「删除库」→mdb/dropdb，admin 专属）；**DTO 零变更**（操作入口归前端呈现，系统库删除保护 DBM_028 服务端承载）。
- **GET /db/muser/list**：query `{instanceId}`。响应 data=`{items:[{username, mechanisms:[...], roles:[{db, role}]}], generatedAt}`（admin 库 users 实况投影；密码/凭证零下发 I-02）。审计：—。
- **POST /db/muser/create**：req `{instanceId, username, password, db, role}`。校验：username/db 标识符白名单（R-14，AUTH_012）；role∈mongo_role（AUTH_012）；重名 DBM_010（实况）。执行：db.createUser（首库首角色 D-19）；密码止步网关（I-02）。响应 data=`{instanceId, username}`。审计：mongo_user_created（change，detail={username, db, role}，不含密码）。
- **POST /db/muser/delete**：req `{instanceId, username}`。校验：DBM_009（不存在，实况）。执行：db.dropUser（连带回收全部角色）。响应 data=`{instanceId, username}`。审计：mongo_user_deleted。
- **POST /db/muser/grant**：req `{instanceId, username, db, role}`。校验：用户 DBM_009；目标库建议取自 database/list 实况（不存在库授权 MongoDB 允许——库不存在时如实放行并提示，不虚构 DBM_007 阻断）。执行：grantRolesToUser（幂等）。响应 data=`{instanceId, username, db, role}`。审计：mongo_user_granted。
- **POST /db/muser/revoke**：req `{instanceId, username, db, role}`。校验：用户 DBM_009；授权关系不存在 DBM_011（实况）。执行：revokeRolesFromUser。响应 data=`{instanceId, username, db, role}`。审计：mongo_user_revoked。

#### 4.5.3 领域事件与集成

无（实况投影链路；mongo-driver 为进程内库非外部集成——R-09 口径，ACL 不适用）。

### 4.6 安装后配置就绪 OHS（v2.2 新增，BootstrapAfterInstall）

**定位**：本模块对 env-mgmt 提供的进程内 OHS（非 HTTP 接口，无权限矩阵/CSRF——调用方 env-mgmt worker 已在 admin 发起的安装任务上下文内）。数据库类环境安装成功后，env-mgmt 消费本 OHS 完成「建管理账户/设随机强密码 + 注册实例与凭据」，使面板装完即可治理（D-20）。**无新领域对象/无新表**——复用 db_instance 聚合与 cred_cipher 密文列、CredentialVault、InstanceRepository；引导结果为 env-mgmt 任务台账字段（bootstrap_status/note），本模块仅回传 BootstrapOutcome。

**OHS 签名**：

```
BootstrapAfterInstall(ctx context.Context, engine string, actorName string) (BootstrapOutcome, error)
  engine ∈ {mysql, redis, mongodb}（其余值返回错误，调用方 env-mgmt 仅对 BOOTSTRAP_ENV_TYPES 触发）
  actorName = 安装任务发起者用户名（审计 actor；env_install_task.requested_by）
BootstrapOutcome {
  Status     string   // succeeded | failed | skipped（与 env-mgmt bootstrap_status 同值域）
  Note       string   // 人类可读摘要/原因（**不含密码/密文/密钥**）
  InstanceID *int64   // 注册成功时指向 db_instance.id（succeeded）；skipped 已有档案时亦返回；failed 为 nil
}
```

**编排（每引擎，幂等保守）**：

| 步 | 动作 | 失败/跳过语义 |
|----|------|--------------|
| 1 | 本机默认 identity 归并：GetByIdentity（mysql tcp localhost:3306 / redis tcp localhost:6379 / mongodb tcp localhost:27017）；已 credentialsSet → **skipped**（Note=已配置凭据，不覆盖） | 保护用户已有凭据（D-03 哲学） |
| 2 | 引导通道建账户/设密码（引擎窄接口，见下）：MySQL socket root auth_socket 免密建 dougong@localhost（ALL WITH GRANT OPTION）/ Redis CONFIG SET requirepass+REWRITE / MongoDB localhost exception 建 admin root；随机强密码 crypto/rand | 账户已存在/requirepass 已设/已有用户 → **skipped**（不覆盖）；建连失败/CREATE 被拒/超时 → **failed**（Note 如实原因） |
| 3 | 治理通道 TCP Ping 验证新凭据（mysql/redis/mongo.Ping，复用既有网关） | 验证失败 → **failed**（不写未验证凭据，Note 含排查指引） |
| 4 | CredentialVault.Encrypt → 同事务 UPSERT db_instance（identity 不存在则创建）+ cred_username/cred_cipher + conn_state=reachable + version 刷新 + 审计 instance_bootstrapped（脱敏） | 加密/落库失败 → **failed**；成功 → **succeeded**（InstanceID 返回） |

**引擎引导窄接口**（适配器实现，main 注入；与治理接口分离——既有治理测试不受影响，引导测试用替身，零 runner 实况依赖）：

```
MySQLBootstrap {
  // 经 unix socket 以 root auth_socket 免密建连（socketPath 候选由调用方逐一尝试）；
  // 账户已存在返回 exists=true（不创建）；否则 CREATE USER + GRANT ALL WITH GRANT OPTION
  BootstrapAdminUser(ctx, socketPath, username, password string) (exists bool, err error)
}
RedisBootstrap {
  // 免认证连 localhost:port；CONFIG GET requirepass 已设返回 alreadySet=true；
  // 否则 CONFIG SET requirepass newPassword + CONFIG REWRITE（新密码认证）；bind 经 CONFIG GET 校验本机
  BootstrapRequirepass(ctx, host string, port int, newPassword string) (alreadySet bool, bindLoopback bool, err error)
}
MongoBootstrap {
  // 免认证连 localhost:port（localhost exception）；已有用户/已开鉴权返回 exists=true；
  // 否则 admin 库 createUser username root 角色
  BootstrapAdminUser(ctx, host string, port int, username, password string) (exists bool, err error)
}
```

**约束**：引导通道命令一律参数数组（R-08，MySQL/Redis CLI）/ mongo-driver 结构化凭据（D-15）；密码经 MYSQL_PWD/REDISCLI_AUTH env 注入不进 argv（G-03）；密码明文仅引导建连与加密内存态使用，**BootstrapOutcome.Note/审计 detail/运行日志均不含密码**（I-02 零出口）；服务就绪（start/等待引擎）归 env-mgmt（SysdGateway），本 OHS 不操作进程（service-mgmt 边界）；本 OHS 不占 busy 互斥（D-12 为交互导出/导入 UX 互斥，引导为安装后置机制）。

#### 4.6.1 领域事件与集成

无 MQ、无领域事件。出站：AuditService.Record（instance_bootstrapped，同事务脱敏）。消费方：env-mgmt BootstrapTrigger（进程内 OHS，单向）。仓储复用 InstanceRepository（UpsertDiscovered/UpdateCredentials/GetByIdentity）+ CredentialVault。

### 4.7 MySQL 表级治理（data_table/table_row 实况投影，v2.3 新增）

#### 4.7.1 领域模型

**表结构组合**：无表（domain-model v1.23 D2 判定零表/行台账——事实源在 MySQL/MariaDB 实况，information_schema 与行数据恒经 DbGateway 实时读取，I-04 扩展）。投影对象：data_table（标识=所属实例+库名+表名；字段=表名/引擎/行数估/大小/排序规则/注释/列结构）、table_row（标识=所属实例+库+表+单列主键值；字段=各列值 JSON）。

**不变量**：I-04（零台账）；I-10（单列主键行写约束，D-22）；I-11（行数据 admin 专属，D-24）；表名/库名标识符白名单 quoteString（A-DB3）、引擎侧 SQL 裁定（A-DB10）沿既有口径。

**领域服务**：TableGovernanceService（表清单/结构/行分页/行写/删表编排，复用 DbGateway v2.3 扩展方法 4.1.5 + 单列主键判定 + 审计同事务）。

#### 4.7.2 状态模型 / 4.7.3 子流程设计

无状态机（表/行为无状态实况对象，PRD v1.2 第六部分辨析）；无子流程（行写为单动作过程）。

#### 4.7.4 接口设计（6 接口；POST 隐含 CSRF+admin；mysql 族隐含 I-05 引擎匹配 DBM_018 与 reachable/凭据前置 DBM_003/004）

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /db/table/list | GET | admin+readonly | 表清单（元数据 Q6，实时投影） |
| /db/table/structure | GET | admin+readonly | 表结构（元数据 Q6，含单列主键判定） |
| /db/table/drop | POST | admin | 删表（DROP TABLE 不可逆，强确认前置） |
| /db/row/list | GET | admin | 行数据分页（数据内容 Q6 专属，I-11） |
| /db/row/update | POST | admin | 行编辑（单列主键约束 I-10） |
| /db/row/delete | POST | admin | 行删除（单列主键约束 I-10） |

**接口详情**（DTO 逐形状；**可空字段显式 string|null/number|null 标注——JSON null≠TS undefined，前端类型须 | null，children:null 先例同口径**）：

- **GET /db/table/list**：query `{instanceId, database}`。校验：I-05 前置；库存在 DBM_007（实况）。执行：DbGateway.ListTables（information_schema.TABLES）。响应 data=`{items:[{name:string, engine:string, rowEstimate:number|null, dataSizeBytes:number|null, collation:string|null, comment:string|null}], generatedAt:string}`（rowEstimate=TABLE_ROWS 统计估算——InnoDB 非精确值如实标注估算语义，视图/特殊引擎可空；comment 无注释时 null）。审计：—（查看类，元数据两角色）。
- **GET /db/table/structure**：query `{instanceId, database, table}`。校验：I-05 前置；库 DBM_007/表 DBM_022（实况）。执行：DbGateway.TableStructure（information_schema.COLUMNS）。响应 data=`{table:string, columns:[{column:string, type:string, nullable:boolean, key:string, default:string|null, extra:string, comment:string|null}], singlePk:boolean, pkColumn:string|null, generatedAt:string}`（key=引擎 COLUMN_KEY 原值 ""/PRI/UNI/MUL 开放字符串非枚举；default=COLUMN_DEFAULT 无默认 null；singlePk=恰好 1 列 key=PRI 派生，pkColumn 无单列主键时 null——前端行写入口禁用判定同源，服务端 I-10 为最终守卫）。审计：—。
- **GET /db/row/list**：query `{instanceId, database, table, page?(默认 1), pageSize?(默认 20，上限 100，TABLE_PAGE_LIMIT)}`。校验：I-05 前置；库 DBM_007/表 DBM_022；page/pageSize 形态（AUTH_012，超限截断至上限）。执行：DbGateway.TableRows（JSON_OBJECT 逐行聚合，D-22；offset=(page-1)*pageSize）。响应 data=`{columns:[string], rows:[{[column:string]: string|number|boolean|null}], total:number, page:number, pageSize:number, generatedAt:string}`（columns 来自结构列序；**行值 JSON null=NULL 语义（≠TS undefined）**，类型随列类型 JSON_OBJECT 原生映射；total=COUNT(*) 实况；长文本截断归前端呈现）。审计：—（查看类；**admin 专属——行数据属数据内容取出，I-11/D-24，readonly AUTH_008**）。
- **POST /db/table/drop**：req `{instanceId, database, table}`。校验：I-05 前置；库 DBM_007/表 DBM_022（不静默成功）。执行：DbGateway.DropTable（DROP TABLE，标识符 quoteString A-DB3）。响应 data=`{instanceId, database, table}`。审计：table_dropped（change，detail={instanceId, database, table}；不可逆操作，交互层强制二次确认）。
- **POST /db/row/update**：req `{instanceId, database, table, pkValue:string, values:{[column:string]: string|null}}`。校验：I-05 前置；库 DBM_007/表 DBM_022；**单列主键判定 I-10（无则 DBM_023，data.reason 如实提示）**；values 非空且不含主键列（主键为定位键不可编辑，AUTH_012）；列名 ∈ 结构列集（AUTH_012）；pkValue 非空（AUTH_012）。执行：DbGateway.UpdateRow（WHERE 主键=旧值参数化；values 文本值经 MySQL 隐式类型转换，**null→SET col=NULL**）；affected=0 → DBM_024（行已删除/主键值已变更，不静默成功）。响应 data=`{instanceId, database, table, pkValue, affected:1}`。审计：row_updated（change，detail={instanceId, database, table, pkValue, columns:[列名]}，**不含行值明文**，同事务脱敏）。
- **POST /db/row/delete**：req `{instanceId, database, table, pkValue:string}`。校验：同 row/update（I-10/DBM_023；pkValue 非空）。执行：DbGateway.DeleteRow（WHERE 主键=旧值参数化）；affected=0 → DBM_024。响应 data=`{instanceId, database, table, pkValue, affected:1}`。审计：row_deleted（change，detail={instanceId, database, table, pkValue}，同事务脱敏；交互层确认前置）。

**幂等语义**：table/drop 非幂等（不存在 DBM_022）；row/update、row/delete 按主键旧值定位（匹配 0 行 DBM_024 如实，不静默）；重复提交同一行编辑（值未变）affected=1 成功（引擎语义如实）。防重复提交为前端在途态（P3）。

#### 4.7.5 领域事件与集成

无 MQ、无领域事件（R-09）。出站：AuditService.Record（table_dropped/row_updated/row_deleted，同事务脱敏）。网关：DbGateway v2.3 扩展（4.1.5，dbmysql CLI query() 通道 R-08 参数数组；JSON_OBJECT 构造与 batch 转义还原细节归实现，D-22）。

### 4.8 MongoDB 集合与文档治理（mongo_collection/mongo_document 实况投影 + mdb/dropdb，v2.3 新增）

#### 4.8.1 领域模型

**表结构组合**：无表（domain-model v1.23 零集合/文档台账——事实源在 MongoDB 实况，恒经 MongoGateway 实时读取，I-04 扩展）。投影对象：mongo_collection（标识=所属实例+库名+集合名；字段=集合名/文档数/大小）、mongo_document（标识=所属实例+库+集合+_id；字段=JSON 内容）。

**不变量**：I-04（零台账）；I-11（文档内容 admin 专属，D-24）；I-12（系统库删除保护，D-25）；_id 为文档定位键不可变更（D-23）；JSON 双层校验（前端拦截+服务端 DBM_026，R-14）。

**领域服务**：MongoGovernanceService（集合清单/建删集合/删库/文档分页/CRUD 编排，复用 MongoGateway v2.3 扩展方法 4.5.1 + 审计同事务）。

#### 4.8.2 状态模型 / 4.8.3 子流程设计

无状态机（集合/文档为无状态实况对象）；无子流程（文档 CRUD 为单动作过程）。

#### 4.8.4 接口设计（8 接口；POST 隐含 CSRF+admin；mongo 族隐含 I-05 引擎匹配 DBM_018 与 reachable/凭据前置 DBM_003/004）

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /db/mcoll/list | GET | admin+readonly | 集合清单（元数据 Q6，实时投影） |
| /db/mcoll/create | POST | admin | 建集合（createCollection；隐式建库经此达成，D-25） |
| /db/mcoll/drop | POST | admin | 删集合（dropCollection 不可逆，强确认前置） |
| /db/mdb/dropdb | POST | admin | 删库（dropDatabase 不可逆；系统库保护 DBM_028） |
| /db/mdoc/list | GET | admin | 文档分页（数据内容 Q6 专属，I-11） |
| /db/mdoc/insert | POST | admin | 文档插入（InsertOne，JSON 校验） |
| /db/mdoc/update | POST | admin | 文档编辑（ReplaceOne by _id，JSON 校验） |
| /db/mdoc/delete | POST | admin | 文档删除（DeleteOne by _id，强确认前置） |

**接口详情**（DTO 逐形状；可空字段显式标注，JSON null≠TS undefined）：

- **GET /db/mcoll/list**：query `{instanceId, database}`。校验：I-05 前置（engine=mongodb）；库存在 DBM_007（实况）。执行：MongoGateway.ListCollections。响应 data=`{items:[{name:string, docCount:number, sizeBytes:number}], generatedAt:string}`（docCount=estimatedDocumentCount 估算语义如实；空库返回空列表非错误）。审计：—（查看类，元数据两角色）。
- **POST /db/mcoll/create**：req `{instanceId, database, name}`。校验：I-05 前置；name 集合名形态白名单（R-14，AUTH_012——非空/禁 $ 前缀/禁空字符等引擎规则服务端校验）；同名集合实况校验 DBM_008（语义复用，data.reason）。执行：MongoGateway.CreateCollection（**隐式建库语义：库随首集合写入产生，无独立建库接口，D-25；UI 如实说明归 D4**）。响应 data=`{instanceId, database, name}`。审计：mongo_collection_created（change，detail={instanceId, database, name}）。
- **POST /db/mcoll/drop**：req `{instanceId, database, name}`。校验：I-05 前置；集合存在 DBM_025（不静默成功）。执行：MongoGateway.DropCollection。响应 data=`{instanceId, database, name}`。审计：mongo_collection_dropped（change；不可逆，交互层强制二次确认）。
- **POST /db/mdb/dropdb**：req `{instanceId, database}`。校验：I-05 前置；**系统库 admin/config/local → DBM_028（I-12 服务端硬校验）**；库存在 DBM_007（实况，不静默成功）。执行：MongoGateway.DropDatabase（dropDatabase，连同全部集合与文档移除）。响应 data=`{instanceId, database}`。审计：mongo_database_dropped（change，detail={instanceId, database}；不可逆，交互层强制二次确认）。
- **GET /db/mdoc/list**：query `{instanceId, database, collection, page?(默认 1), pageSize?(默认 20，上限 100，DOC_PAGE_LIMIT)}`。校验：I-05 前置；库 DBM_007/集合 DBM_025；page/pageSize 形态（AUTH_012，超限截断至上限）。执行：MongoGateway.ListDocuments（find skip/limit，skip=(page-1)*pageSize；total=CountDocuments）。响应 data=`{documents:[{[field:string]: any}], total:number, page:number, pageSize:number, generatedAt:string}`（documents 保引擎自然序，**_id 置顶呈现归前端排序**；文档值为 BSON→JSON 映射——ObjectId 呈 `{"$oid":"hex"}` 扩展 JSON 形态透传，日期 `{"$date":...}`，**JSON null≠TS undefined**；嵌套对象/数组如实）。审计：—（查看类；**admin 专属——文档属数据内容取出，I-11/D-24，readonly AUTH_008**）。
- **POST /db/mdoc/insert**：req `{instanceId, database, collection, document:object}`。校验：I-05 前置；库 DBM_007/集合 DBM_025；**document 为合法 JSON 对象（服务端解析校验，非法 DBM_026；前端拦截为先）**；document._id 可选（缺省引擎自动生成 ObjectId）；_id 冲突 → DBM_008 语义复用（data.reason 引擎原文）。执行：MongoGateway.InsertDocument。响应 data=`{instanceId, database, collection, insertedId:any}`（insertedId=插入文档 _id 的 JSON 形态，ObjectId 为 `{"$oid":"hex"}`）。审计：mongo_document_inserted（change，detail={instanceId, database, collection, insertedId}，**不含文档内容明文**，同事务脱敏）。
- **POST /db/mdoc/update**：req `{instanceId, database, collection, id:any, document:object}`。校验：I-05 前置；库 DBM_007/集合 DBM_025；document 合法 JSON（DBM_026）；**id=mdoc/list 响应中 _id 原值透传（ObjectId `{"$oid":"hex"}`/字符串/数值等，网关内还原 BSON）**；document._id 若存在必须与 id 一致（_id 不可变更，不一致 AUTH_012；缺省由服务端以 id 补入）。执行：MongoGateway.ReplaceDocument（ReplaceOne by _id 整体替换，非字段级 patch）；matched=0 → DBM_027（文档已删除/从未存在，不静默成功）。响应 data=`{instanceId, database, collection, id, matched:1}`。审计：mongo_document_updated（change，detail={instanceId, database, collection, id}，不含文档内容明文）。
- **POST /db/mdoc/delete**：req `{instanceId, database, collection, id:any}`。校验：I-05 前置；库 DBM_007/集合 DBM_025；id 形态同 update。执行：MongoGateway.DeleteDocument（DeleteOne by _id）；deleted=0 → DBM_027。响应 data=`{instanceId, database, collection, id, deleted:1}`。审计：mongo_document_deleted（change，detail={instanceId, database, collection, id}；交互层强确认前置）。

**幂等语义**：mcoll/create 非幂等（同名 DBM_008）；mcoll/drop、mdb/dropdb 非幂等（不存在 DBM_025/007）；mdoc/insert _id 冲突报错（缺省 _id 时每次插入为新文档，非幂等语义如实）；mdoc/update、mdoc/delete 按 _id 定位（不存在 DBM_027 如实，不静默）。防重复提交为前端在途态（P3）。

#### 4.8.5 领域事件与集成

无 MQ、无领域事件（R-09，mongo-driver 进程内库非外部集成）。出站：AuditService.Record（mongo_database_dropped/mongo_collection_created/mongo_collection_dropped/mongo_document_inserted/mongo_document_updated/mongo_document_deleted，同事务脱敏）。网关：MongoGateway v2.3 扩展（4.5.1，dbmongo 既有 dial/withClient，D-15）。

### 4.9 工具凭据 OHS（v2.4 新增，ToolCredentialGateway）

**定位**：本模块对 db-tools 提供的进程内 OHS（非 HTTP 接口，无权限矩阵/CSRF——调用方 db-tools 已在 admin 发起的打开/部署上下文内）。db-tools 集成 phpMyAdmin（signon 桥接注入 MySQL 凭据）与 mongo-express（systemd env 注入 Mongo 凭据）消费本 OHS 取出 vault 凭据（D-27）。**无新领域对象/无新表**——复用 db_instance 聚合与 cred_cipher 密文列、CredentialVault、InstanceRepository。

**OHS 签名**：

```
ToolCredentialGateway {
  InstanceCredentialsForTool(ctx context.Context, instanceID int64) (ToolCreds, error)
  InstanceReadyForTool(ctx context.Context, instanceID int64) (ReadyInfo, error)
}
ToolCreds { Username, Password, Host string; Port int; Engine string }
ReadyInfo { Ready bool; Reason string; Engine string; CredentialsUpdatedAt *string }   // ← ReadyInfo 权威定义（4 字段；CredentialsUpdatedAt=cred_updated_at，RFC3339 UTC，从未配置过为 null）
```

> **ReadyInfo 单一权威定义（Gate 1 I-03 订正，2026-11-30）**：以本节 OHS 签名块为准——4 字段 `{ Ready, Reason, Engine, CredentialsUpdatedAt *string }`（CredentialsUpdatedAt 为 v2.5 additive 扩字段，= cred_updated_at，RFC3339 UTC，从未配置过为 null）。本节原 3 字段写法为 v2.4 遗留、已订正；下文「通知契约签名」块末的 ReadyInfo 行随该块**与 api-db-tools.md 逐字一致**（不得单方面改写），字段与本权威定义相同，仅作契约块自足展示、不构成第二个定义。消费方（db-tools）按本权威定义实现。

**编排**：

| 方法 | 步骤 | 失败语义 |
|------|------|---------|
| InstanceReadyForTool | GetByID(instanceID) → 存在性 + credentialsSet（cred_cipher 非空）+ 引擎匹配（调用方工具类型→引擎族：phpmyadmin→mysql/mariadb；mongo_express→mongodb）→ **v2.5：结论附带 CredentialsUpdatedAt（= cred_updated_at，未配置为 nil）** | 不存在/未配凭据/引擎不匹配 → Ready=false + Reason（db-tools 映射 DBT_006 引导到本模块配置凭据） |
| InstanceCredentialsForTool | GetByID → CredentialVault.Decrypt(cred_cipher)（仅服务端内存态）→ 组装 ToolCreds（host/port 取档案 identity） | 解密失败/不存在 → error（db-tools 映射 DBT_006/DBT_012）；**明文用毕即弃，不落库不入日志不入审计** |

**安全口径（I-02）**：凭据明文仅经进程内 OHS 返回给 db-tools 服务端（db-tools 经 loopback/systemd env 通道注入工具，永不进浏览器）；本模块侧无审计动作（凭据取出为读操作，R-03 语义为变更留痕；db-tools 侧打开动作审计 dbt_tool_accessed 脱敏）；密钥 db-cred.key 0600 不经任何接口下发（既有口径不变）。

**v2.5 扩展：登录信息变更的提供方关系（D-29，D0 报告 B7）**

实机缺陷：实例改密后，部署时已注入工具的旧登录信息不会被更新（mongo-express 须卸载重装或升级面板才恢复）。本模块作为登录信息权威侧承担三项义务（详见 D-29）：

| 义务 | 契约落法 | 消费方配合（db-tools 侧已登记：api-db-tools.md v1.9 D-28） |
|------|---------|--------------------------------------------|
| ①读取恒为最新（I-14） | 上表两方法每次调用读 db_instance 现值并即时解密，无缓存——契约化（现行实现 toolgateway.go:38/:48 即如此） | phpMyAdmin signon 每次打开取用 → 天然最新；mongo-express 仅在部署时注入一次 → 需②③ |
| ②变更提交后主动通知（I-13） | 进程内通知契约（签名见下；v2.6 按主会话裁定对齐）：三处登录信息写点在变更事务提交之后、HTTP 响应写出之前，按登记顺序同步调用全部已登记订阅方 `OnInstanceCredentialsChanged(ctx, instanceID)`；尽力而为（订阅方错误仅记运行日志，不回滚不阻断不重试；单订阅方等待上限 30s——D-30） | db-tools 注册订阅（api-db-tools.md v1.9 D-28）：mongodb 实例 → 重写 mongo-express 连接设置（ME_CONFIG_MONGODB_URL）并重启服务；mysql/mariadb → 无操作；处理须幂等（同一登录信息重复提交与惰性校正都会重复触发） |
| ③最近更新时间可见 | ReadyInfo 扩字段 `CredentialsUpdatedAt *string`（additive；来源=cred_updated_at，提供方义务见下表） | db-tools（api-db-tools.md v1.9 D-28）把「最近一次注入时的 CredentialsUpdatedAt」持久化为 db_tool.cred_synced_at（迁移 025），在三处比对——GET /dbtool/tool/list 只读投影 `credentialStale`（不刷新、不解密凭据）、POST /dbtool/access/open 与 /access/reopen 不一致则先刷新连接设置再返回地址并回写 cred_synced_at（惰性校正，兜底通知丢失/工具进程当时未运行）；读取顺序固定为先取 CredentialsUpdatedAt、再取凭据；秒级精度仅作兜底，不作主通道 |

**对提供方的依赖（v2.7；消费侧定稿 api-db-tools.md v1.9 D-28，提供方义务在此落定）**：

| # | 提供方义务 | 写点 / 口径 | 与消费侧的对齐 |
|---|-----------|------------|---------------|
| (a) | 每次成功写入登录信息都推进 `cred_updated_at`（= `CredentialsUpdatedAt` 的来源） | **推进的写点（四个）**：①POST /db/instance/credentials（含连接目标纠正分支——同一 SQL 语句写 cred_updated_at）；②POST /db/mysql/root-password；③POST /db/redis/password；④安装后配置就绪 BootstrapAfterInstall 的首次写入（仅新实例——已配置凭据的实例按 D-20 幂等前置跳过，不覆盖）。**重复提交相同登录信息同样推进**（现行实现 `InstanceRepo.UpdateCredentials` / `UpdateTargetAndCredentials` 每次执行都写 now，无「值未变则不写」分支）。**不推进**：DBM_019 分支（引擎侧改密成功、面板落库失败——面板侧登录信息未变）、探测 / rescan / remove（不改登录信息） | 消费方 cred_synced_at 的四个写入点（install 终态、upgrade 终态、通知触发的刷新成功、access/rotate 成功）每处登记「同一次流程内、先于取凭据读到的 CredentialsUpdatedAt」，其值恒来自上述推进后的现值。重复提交使更新时间前进并触发一次幂等刷新（消费方 D-28 已记，无害重启）；DBM_019 不推进 ⇒ 时间戳不变 ⇒ 消费方不刷新，与「工具继续使用面板侧仍记录的旧值」一致（引擎侧真实口令已变，由 credentials 接口的 recoverHint 引导重新配置后再推进） |
| (b) | 读取顺序：先取 `CredentialsUpdatedAt`，再取凭据 | 消费方每次登记「已注入版本」须先调 `InstanceReadyForTool` 取 CredentialsUpdatedAt、后调 `InstanceCredentialsForTool` 取凭据，登记值即该次读到的更新时间；**反序会在并发改密窗口把旧串标成已同步**（先取到旧凭据、随后取到新时间戳）。提供方两方法各自独立读取现值（I-14 无缓存），**顺序只能由调用方保证**，提供方不另设合并读取方法（不扩接口面；如后续出现第二个消费方再评估） | 消费方 D-28 已写明「读取顺序固定」；本表把它登记为提供方契约的一部分——提供方的保证是「任一写点提交后下一次读取必得新值」（I-14），消费方的保证是「按固定顺序读」 |

> 精度说明：cred_updated_at 为秒级（应用服务器时钟、RFC3339 UTC）——同一秒内两次推进取值相同，惰性比对无法区分，由通知主通道覆盖该窗口（D-29 理由段）。旧工具档案 cred_synced_at 为 NULL 时消费方视为未同步，首次打开补登记。

**通知契约签名（v2.5 新增；v2.6 按主会话裁定对齐——提供方 database-mgmt 与消费方 db-tools 用同一口径〔api-db-tools.md v1.9 D-28〕；提供方接口定义在本模块，订阅方实现由 db-tools 注入——main 装配时注册）**：

```
// CredentialChangeSubscriber 由订阅方实现（当前为 db-tools；进程内单向依赖 db-tools→db-mgmt 不变）。
type CredentialChangeSubscriber interface {
    // OnInstanceCredentialsChanged 在实例登录信息落库事务提交成功之后被同步调用（D-30）。
    // instanceID=db_instance.id；载荷不含登录信息——订阅方经 InstanceCredentialsForTool 自行取新值（I-14）。
    // 返回错误只被记入运行日志：不回滚、不阻断已提交的登录信息变更，提供方不重试；
    // 单个订阅方的等待上限 CREDENTIAL_NOTIFY_TIMEOUT=30s（订阅方须尊重 ctx，超时前自行回滚并返回错误）。
    // 同一实例可能被重复调用（重复提交同一登录信息、客户端重试、db-tools 惰性校正路径），实现须幂等。
    OnInstanceCredentialsChanged(ctx context.Context, instanceID int64) error
}

// CredentialChangeNotifier 由本模块 Service 实现；main 装配期由 db-tools 注册
// （dbSvc.RegisterCredentialChangeSubscriber(dbtoolsSvc)）。
type CredentialChangeNotifier interface {
    // RegisterCredentialChangeSubscriber 装配阶段调用（启动前登记完毕，运行期只读）。
    RegisterCredentialChangeSubscriber(sub CredentialChangeSubscriber)
}

ReadyInfo struct { Ready bool; Reason string; Engine string; CredentialsUpdatedAt *string /* v2.5 新增，additive：RFC3339 UTC；从未配置过为 null */ }
```

**触发写点与不触发写点**：触发=POST /db/instance/credentials（FR-02）、POST /db/mysql/root-password（FR-12）、POST /db/redis/password（FR-19）——含 DBM_019 分支（引擎侧改密成功、面板密文同步失败时**不**通知：面板侧登录信息未变，不产生「已变更」事实）；不触发=POST /db/instance/remove（工具侧打开时经就绪校验如实拒绝并引导，既有语义）、BootstrapAfterInstall（新实例尚无工具绑定）、rescan（不改登录信息）。

**安全口径补充**：通知载荷只含实例标识（v2.6；引擎与更新时间不随通知下发，订阅方按需经 InstanceReadyForTool 读取），**不含登录信息明文或密文**——订阅方收到后经 InstanceCredentialsForTool 自行取新值（读取恒为最新），明文仍只经既有进程内通道流转。

**调用语义（D-30，v2.6）**：落库事务提交成功之后才调用、HTTP 响应写出之前执行完；同步执行（按登记顺序等待返回，不投递队列）；不重试（错误 / panic / 超时仅记运行日志）；传入 ctx 不随浏览器断开取消、单订阅方等待上限 CREDENTIAL_NOTIFY_TIMEOUT=30s；响应体不携带通知结果。

### 4.10 备份实例信息 OHS（v2.5 新增登记；v2.8 扩 PostgreSQL 分支；v2.10 增 RestoreStream 提供方登记，BackupInstanceGateway）

**定位**：本模块对 cron-backup（计划任务与备份）提供的进程内 OHS（非 HTTP 接口，无权限矩阵/CSRF——调用方 cron-backup 已在 admin 发起的保存任务/调度执行上下文内）。本模块是实例档案与登录信息的唯一持有者；定时备份的数据库源所需信息一律经本 OHS 取得。**无新领域对象/无新表/无 DDL 变更**——复用 db_instance 聚合与 cred_cipher 密文列、CredentialVault、InstanceRepository。

**沿革**：v1.0 §4.1.5/§5.1 以「DbGateway.DumpDatabase（预期暴露）——待 cron-backup D2/D3 定义」登记方向；cron-backup D3（api-cron-backup.md v1.0 §3.2）以「DbGateway.DumpDatabase 消费登记」对接，落码形态为 service/dbmgmt/ohs.go 的 DumpStream / DatabaseNames / InstanceArchive 三方法（文档滞后未登记）。**v2.5 补登三方法并扩展 MongoDB 分支**（D0 报告 C2），同时把 §5.1 的「预期暴露」行更正为已兑现。

**OHS 签名**：

```
BackupInstanceGateway {
  // ①实例档案读取（补登；v2.5 扩返回 ConnMode）——任务保存时「可备份性判定」的数据源。
  //   只读档案校验，不要求可达；本方法只如实返回事实，可备份规则由消费方实现（api-cron-backup.md D-18）。
  InstanceArchive(ctx context.Context, instanceID int64) (InstanceArchiveInfo, error)

  // ②MySQL/MariaDB 导出（补登）——I-05 前置链（familyMySQL）→ mysqldump 流 / 实况库清单（已滤系统库、按名字典序）。
  DumpStream(ctx context.Context, instanceID int64, database string) (io.ReadCloser, error)
  DatabaseNames(ctx context.Context, instanceID int64) ([]string, error)

  // ③MongoDB 连接信息与登录信息（v2.5 新增）——I-05 前置链（familyMongo）→ 解密 → 0600 临时密码文件 → 返回连接参数与文件路径。
  MongoDumpTarget(ctx context.Context, instanceID int64) (MongoDumpTarget, error)

  // ④PostgreSQL 连接信息与登录信息（v2.8 新增）——I-05 前置链（familyPostgres）→ 解密 → 0600 临时密码文件（libpq PGPASSFILE 格式）→ 返回连接参数与文件路径。
  PgDumpTarget(ctx context.Context, instanceID int64) (PgDumpTarget, error)

  // ⑤MySQL/MariaDB 覆盖导入（v2.10 提供方最小登记，Gate 1 订正 W-02；消费方=cron-backup 备份还原，
  //   契约权威定义见 api-cron-backup.md v2.4 D-25 / 3.2 / 5.1）——I-05 前置链（familyMySQL）→  busy 检查（D-12）→
  //   以备份产物 SQL 流为输入、用本域已存凭据建连导入；库不存在先建库；字符集沿转储文件；
  //   凭据解密在本域内完成、明文不出域（⚠️A18/I-15）；实例忙锁同样覆盖还原任务（导入期间标记 busy）。
  RestoreStream(ctx context.Context, instanceID int64, database string, sqlStream io.Reader) error
}

InstanceArchiveInfo struct {
    Found        bool   // 实例档案是否存在（false 时其余字段为零值）
    Engine       string // db_engine：mysql / mariadb / redis / mongodb
    ConnMode     string // db_conn_mode：socket / tcp（v2.5 扩返回）
    InstanceName string // 显示名（socket→"local"；tcp→"host-port"，hostPortLabel 既有口径）
}

MongoDumpTarget struct {
    Engine         string        // 恒 "mongodb"
    Host           string        // TCP 主机（档案 host）
    Port           int           // TCP 端口（档案 port）
    Username       string        // 登录账户名
    AuthDatabase   string        // 恒 "admin"（D-16：authSource=admin 固定）
    InstanceName   string        // 显示名（产物命名标签）
    PasswordFile   string        // 0600 临时密码文件绝对路径（内容为 mongodump --config 可读的 YAML `password:` 项）；
                                 //   路径跨边界、内容不跨边界——调用方不得读取、复制或记录其内容
    Release        func()        // 删除临时密码文件（幂等；mongodump 退出后必须调用，失败路径同样调用）
}

PgDumpTarget struct {
    Engine       string // 恒 "postgres"
    Host         string // TCP 主机（档案 host）
    Port         int    // TCP 端口（档案 port）
    Username     string // 登录账户名
    InstanceName string // 显示名（产物命名标签）
    PasswordFile string // 0600 临时密码文件绝对路径，内容为 libpq 密码文件行 `127.0.0.1:port:*:user:password`
                        //   ——调用方以环境变量 PGPASSFILE 传给 pg_dump；路径跨边界、内容不跨边界，调用方不得读取/复制/记录
    Release      func() // 删除临时密码文件（幂等；pg_dump 退出后必须调用，失败路径同样调用）
}
```

**编排**：

| 方法 | 步骤 | 失败语义 |
|------|------|---------|
| InstanceArchive | GetByID(instanceID) → Found=inst!=nil → 映射 Engine / ConnMode / InstanceName | 存储异常 → error；实例不存在 → Found=false（非错误，由消费方按 CB_001 字段错误呈现） |
| DumpStream | governTargetByID(familyMySQL)（档案 DBM_002 → 引擎 DBM_018 → 可达 DBM_003 → 已配置登录信息 DBM_004 → 解密）→ charset 按库实况尽力解析 → dbmysql.DumpDatabase（mysqldump 参数数组，D-06 模板） | 前置链任一失败返回对应 DBM 码；调用方按执行失败如实记录 |
| DatabaseNames | 同前置链 → dbmysql.ListDatabases → 滤 information_schema/performance_schema/sys → 字典序；**v2.8**：instanceID 为 postgres 实例时走 dbpostgres 库清单 → 滤 postgres / template0 / template1 → 字典序（同一方法按引擎分流，签名不变） | 同上 |
| MongoDumpTarget | governTargetByID(familyMongo)（同前置链，引擎须 mongodb）→ **conn_mode=socket → DBM_030**（零文件生成）→ 解密登录信息 → 在专用临时子目录（面板数据目录下，0700）创建随机名 0600 文件并写入 YAML `password: "<已 YAML 转义的密码>"` → 组装 MongoDumpTarget 返回 | 前置链失败返回对应 DBM 码（不生成文件）；文件创建/写入失败 → error（已创建即清理）；Release 删除失败仅记运行日志（启动清扫兜底） |
| PgDumpTarget（v2.8） | governTargetByID(familyPostgres)（同前置链，引擎须 postgres）→ **conn_mode=socket → DBM_030**（零文件生成；socket+peer 认证无法经 pg_dump 用已存凭据连接）→ 解密登录信息 → 在专用临时子目录（面板数据目录下，`tmp-pg-dump`，0700）创建随机名 0600 文件并写入 libpq 密码行 `127.0.0.1:port:*:user:password` → 组装 PgDumpTarget 返回 | 前置链失败返回对应 DBM 码（不生成文件）；文件创建/写入失败 → error（已创建即清理）；Release 删除失败仅记运行日志（启动清扫兜底） |
| RestoreStream（v2.10，Gate 1 订正 W-02） | governTargetByID(familyMySQL)（档案 DBM_002 → 引擎 DBM_018 → 可达 DBM_003 → 已配置登录信息 DBM_004 → 解密）→ busy 检查（D-12 在途互斥：**实例忙锁同样覆盖还原任务**——该实例已有导出 / 导入 / 还原任务在途即拒绝，DBM_016 语义）→ 标记 busy → 库不存在先建库 → 以已存凭据建连、将 sqlStream 流式覆盖导入（字符集沿转储文件，与备份导入编排 D-06 同一 mysql 客户端通道）→ 解除 busy | 前置链任一失败返回对应 DBM 码；导入失败返回 error 并解除 busy（调用方 cron-backup 按该源 failure、阶段 import 如实记录，api-cron-backup.md D-25 / FR-20 口径）；本模块不判定还原业务规则（来源可还原性 / 强确认 / 快照归 cron-backup） |

**调用方使用约定（登记于 api-cron-backup.md D-17，此处仅列边界义务）**：`mongodump --host --port --username --authenticationDatabase --config <PasswordFile> [--db] --archive --gzip` 全部参数数组（R-08）；**密码不进 argv、不进环境变量、不进日志**；mongodump 进程退出（含失败）后调用 Release；不得缓存或复用 PasswordFile；不得把 PasswordFile 内容复制到别处。**v2.8 PostgreSQL 同口径（登记于 api-cron-backup.md D-20）**：`pg_dump --no-password --host=127.0.0.1 --port --username --dbname --no-owner --no-privileges`（参数数组，R-08），环境变量 `PGPASSFILE=<PasswordFile>`（只传文件路径，密码不进 argv/环境变量值/日志）；pg_dump 进程退出（含失败）后调用 Release；同样不得缓存、复用或复制 PasswordFile。

**安全口径（I-02 / I-15）**：登录信息明文在本场景唯一的存在形态是本模块生成的 0600 临时文件（目录 0700、随机文件名、用毕删除、启动清扫）；消费方仅持有路径。与 §4.9 ToolCredentialGateway 返回明文的差异：db-tools 须把登录信息拼进连接串/环境变量，故只能取值；cron-backup 的 mongodump 原生支持 `--config` 文件，故可做到「取路径不取值」。两者共同点：明文均不出服务端进程边界，均不进 HTTP 响应/日志/审计。

**不触发审计**：前四个方法（InstanceArchive / DumpStream·DatabaseNames / MongoDumpTarget / PgDumpTarget）均为读操作（R-03 语义为变更留痕），本模块侧无审计动作；备份执行与产物下载的审计由 cron-backup 承载（backup_run_triggered / backup_artifact_downloaded）。**v2.10 注（RestoreStream）**：覆盖导入为数据写通道，但其审计事实是「备份还原」而非本域数据库治理——还原发起 / 终态 / 回退的审计全部由 cron-backup 承载（backup_restore_started / backup_restore_finished 等，api-cron-backup.md v2.4 3.4），本模块侧不另写审计动作（与 DumpStream 供备份执行时的口径一致）。**v0.8.1 B2 追加消费方（登记，不升版本）**：app-mgmt 一键部署应用备份消费 `DumpStream`（api-app-mgmt.md v1.8 D-27 / D-30——`database.sql` 边读边写入归档）——同一前置链（familyMySQL）与只读口径，本模块不另写审计（备份发起 / 删除审计由 app-mgmt 承载 quick_deploy_app_backed_up / quick_deploy_app_backup_deleted）；调用方读毕即 Close、实例忙锁口径沿既有导出先例。

**不提供**：mongodump 二进制的查找、安装与版本管理（消费方经其配置键 cron.mongodump_bin 解析；缺失/版本过旧由消费方按执行失败如实记录）；~~MongoDB 归档的还原（不在本轮）~~ **v2.10 按 v0.8.1 B1 现状登记**：MongoDB / PostgreSQL 的还原**导入通道不在本模块**——mongorestore / psql 由 cron-backup 运行（连接信息与登录信息经 MongoDumpTarget / PgDumpTarget 提供，api-cron-backup.md v2.4 D-25），本模块仅为 MySQL/MariaDB 提供 RestoreStream 覆盖导入；Redis 实例的备份信息（引擎为 redis 的实例在 InstanceArchive 中如实返回，由消费方拒绝）；**v2.8**：pg_dump 二进制的查找、安装与版本管理归 cron-backup（配置键 cron.pg_dump_bin）；PostgreSQL 复制/集群与远程 PostgreSQL 实例不做。

## 5. 模块清单汇总

### 5.1 对外服务清单（进程内 OHS/内部服务）

| 服务方法 | 消费方 | 契约要点 |
|---------|--------|---------|
| AuditService.Record(entry)（account-auth OHS，消费） | 本模块 → account-auth | R-03 四要素；同事务；凭据脱敏（D-13）；见 api-account-auth.md 4.3.4 |
| ~~DbGateway.DumpDatabase（预期暴露）~~ → **BackupInstanceGateway（v2.5 补登+扩展，已兑现）** | cron-backup（定时备份；消费方登记见 api-cron-backup.md §3.2/§5.1 v2.0） | **进程内 OHS（§4.10/D-28）**：InstanceArchive（实例档案读取——可备份性判定数据源，v2.5 扩返回 ConnMode）/ DumpStream·DatabaseNames（MySQL/MariaDB 导出流与整实例库清单，即原「预期暴露」的落地形态）/ **MongoDumpTarget（MongoDB 连接信息 + 0600 临时密码文件，v2.5 新增；socket 方式 → DBM_030）**；登录信息明文不出本模块（I-15）；调度/mongodump 执行/产物管理归 cron-backup；**v2.8：+PgDumpTarget（PostgreSQL 连接信息 + 0600 临时密码文件，PGPASSFILE 形态；socket 方式 → DBM_030）与 DatabaseNames 扩 postgres**；**v2.10（Gate 1 订正 W-02）：+RestoreStream（MySQL/MariaDB 覆盖导入——cron-backup v2.4 备份还原消费：以产物 SQL 流为输入、已存凭据建连导入、库不存在先建库、字符集沿转储文件；实例忙锁〔D-12〕同样覆盖还原任务；契约权威定义 api-cron-backup.md v2.4 D-25 / 3.2 / 5.1，§4.10 为提供方最小登记）**；**v0.8.1 B2 追加消费方（登记，不升版本）：app-mgmt 一键部署应用备份（已部署应用需数据库时经 DumpStream 取该应用库的转储流写入归档 `database.sql`；api-app-mgmt.md v1.8 D-27 / D-30）** |
| InstanceProber / CredentialVault / BackupService | 本模块内部 | 4.1.1 领域服务；busy 任务表 D-12；**v2.3 InstanceProber 两阶段 TCP 优先探测 + rescan 保守清理（D-21）** |
| **TableGovernanceService / MongoGovernanceService（v2.3 新增）** | **本模块内部** | **4.7.1/4.8.1 领域服务：表级治理（单列主键判定 I-10 + JSON_OBJECT 行分页 D-22）与集合文档治理（_id 定位 + JSON 校验 D-23 + 系统库保护 I-12）；审计同事务脱敏（行/文档内容不入 detail）** |
| **BootstrapAfterInstall(ctx, engine, actorName) → BootstrapOutcome（v2.2 提供）** | **env-mgmt（安装后配置就绪 worker 消费）** | **进程内 OHS（§4.6/D-20）：建管理账户/设随机强密码 + 注册 db_instance 与凭据密文（装完即可管）；幂等保守（已配置/已存在跳过不覆盖）；治理通道 TCP 验证后落库（D-03 哲学）；BootstrapOutcome{Status,Note,InstanceID} 回传（Note 不含密码）；审计 instance_bootstrapped 同事务脱敏；引擎引导窄接口注入（零 runner 实况依赖）** |
| **ToolCredentialGateway.InstanceCredentialsForTool/InstanceReadyForTool（v2.4 提供；v2.5 扩展）** | **db-tools（signon 桥接/mongo-express 注入消费）** | **进程内 OHS（§4.9/D-27）：vault 凭据取出仅服务端内存态（ToolCreds{Username,Password,Host,Port,Engine}，明文用毕即弃不落库不入日志不入审计）；InstanceReadyForTool 存在性+credentialsSet+引擎匹配校验；复用 db_instance/CredentialVault/InstanceRepository（无新表无 HTTP）；db-tools 侧映射 DBT_006 引导配置。v2.5：ReadyInfo +CredentialsUpdatedAt（additive）；读取恒为现值契约化（I-14）；**v2.7 消费登记（消费侧定稿 api-db-tools.md v1.9 D-28）**：db-tools 把比对基准持久化为 **db_tool 新列 `cred_synced_at`**（迁移 025，已批准；明文、不含凭据——不进 cred_cipher，正为比对时不解密）；**比对点三处**——GET /dbtool/tool/list（只读投影 `credentialStale`：档案 cred_synced_at ≠ 当前 CredentialsUpdatedAt；不刷新、不解密）、POST /dbtool/access/open 与 /access/reopen（不一致则先刷新连接设置再返回地址，成功后同事务回写 cred_synced_at；reopen 为 phpmyadmin 专属、比对为空操作）；**cred_synced_at 写入点四处**——install 终态落档、upgrade 终态、通知触发的刷新成功（trigger=hook）、access/rotate 成功，每处取「同一次流程内先于凭据读到的 CredentialsUpdatedAt」；**读取顺序固定**为先 InstanceReadyForTool 取 CredentialsUpdatedAt、再 InstanceCredentialsForTool 取凭据；提供方两条义务（每次成功写入推进 cred_updated_at / 读取顺序由调用方保证）见 §4.9「对提供方的依赖」** |
| **CredentialChangeNotifier.RegisterCredentialChangeSubscriber（v2.5 提供；v2.6 对齐裁定）** | **db-tools（订阅方，main 装配注册：dbSvc.RegisterCredentialChangeSubscriber(dbtoolsSvc)）** | **进程内通知契约（§4.9/D-29/D-30，D0 报告 B7）**：三处登录信息写点（instance/credentials、mysql/root-password、redis/password）变更事务提交之后、HTTP 响应写出之前，按登记顺序同步调用全部订阅方 `OnInstanceCredentialsChanged(ctx, instanceID)`（载荷只含实例标识，v2.6 与 api-db-tools.md v1.9 D-28 统一）；尽力而为（订阅方错误/panic/超时仅记运行日志，不回滚不阻断不重试，单订阅方等待上限 30s，I-13/D-30）；订阅方处理须幂等；载荷不含登录信息——订阅方经 InstanceCredentialsForTool 自行取新值；DBM_019 分支不通知；db-tools 侧订阅实现与惰性校正见其 api v1.9 D-28（已登记） |
| 中间件 AuthRequired / CsrfGuard / RoleRequired | 复用 account-auth | 顺序见 3.1 |

### 5.2 SQL 清单（SQLite 侧，全部参数绑定，D-13）

| # | SQL | 场景 |
|---|-----|------|
| 1 | SELECT * FROM db_instance ORDER BY discovered_at（engine=? 可选筛选） | 实例清单 |
| 2 | INSERT INTO db_instance(identity_key, engine, conn_mode, ...) / ON CONFLICT(identity_key) DO UPDATE conn_state/version | 探测登记与状态整值更新（I-01/I-03，D-07） |
| 3 | UPDATE db_instance SET cred_username=?, cred_cipher=?, cred_updated_at=?, conn_state='reachable', version=? WHERE id=? | 凭据验证通过后落库（D-03；先验证后写） |
| 4 | UPDATE db_instance SET conn_state=?, version=? WHERE id=? | 探测状态刷新 |
| 5 | DELETE FROM db_instance WHERE id=? | 移除纳管（⚠️A20，连带凭据密文） |
| 6 | SELECT * FROM db_instance WHERE identity_key=? | 连接目标纠正冲突校验（DBM_020） |

（库/用户/key/慢日志/进程列表零 SQL——引擎实况经 DbGateway 读取，I-04。**v2.3：表/行/集合/文档同为零 SQL——引擎实况经 DbGateway/MongoGateway 读取；rescan 保守清理复用 SQL #5 DELETE（D-21，按 id 参数绑定，同事务审计 instance_merged）；本轮零新增 SQL 语句、零 DDL 变更、零迁移**。）

### 5.3 DDL

**v2.3 声明：DDL 零变更**——表/行/集合/文档为零台账投影（domain-model v1.23），无新表、无列变更、无迁移；db_instance 合一档案表与迁移 011 维持 v2.0 定稿如下。**v2.5 声明：DDL 零变更、零迁移**——v2.5 增量（§4.9 扩展/§4.10）均为进程内 OHS，无新表、无列变更；cred_updated_at 复用既有列作为登录信息最近更新时间；临时密码文件为文件系统载体非数据库对象。

```sql
CREATE TABLE IF NOT EXISTS db_instance (
  id              INTEGER PRIMARY KEY AUTOINCREMENT,
  identity_key    TEXT    NOT NULL UNIQUE,
  engine          TEXT    NOT NULL CHECK (engine IN ('mysql','mariadb','redis')),
  conn_mode       TEXT    NOT NULL CHECK (conn_mode IN ('socket','tcp')),
  socket_path     TEXT,
  host            TEXT,
  port            INTEGER CHECK (port IS NULL OR (port BETWEEN 1 AND 65535)),
  version         TEXT,
  conn_state      TEXT    NOT NULL DEFAULT 'unreachable' CHECK (conn_state IN ('reachable','unreachable')),
  cred_username   TEXT,
  cred_cipher     TEXT,
  cred_updated_at DATETIME,
  discovered_at   DATETIME NOT NULL,
  updated_at      DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_dbinst_engine ON db_instance(engine);
```

**迁移 011_database_mongo.sql（v2.0，engine CHECK 扩值——SQLite 表重建法，010 先例）**：

```sql
-- db_instance.engine CHECK 扩值 +mongodb（enum_value_added db_engine）。
-- SQLite 无 ALTER CHECK：临时表→拷贝→重建→改名（事务内；identity_key 唯一性保持）。
CREATE TABLE db_instance_new (
  id              INTEGER PRIMARY KEY AUTOINCREMENT,
  identity_key    TEXT    NOT NULL UNIQUE,
  engine          TEXT    NOT NULL CHECK (engine IN ('mysql','mariadb','redis','mongodb')),
  conn_mode       TEXT    NOT NULL CHECK (conn_mode IN ('socket','tcp')),
  socket_path     TEXT,
  host            TEXT,
  port            INTEGER CHECK (port IS NULL OR (port BETWEEN 1 AND 65535)),
  version         TEXT,
  conn_state      TEXT    NOT NULL DEFAULT 'unreachable' CHECK (conn_state IN ('reachable','unreachable')),
  cred_username   TEXT,
  cred_cipher     TEXT,
  cred_updated_at DATETIME,
  discovered_at   DATETIME NOT NULL,
  updated_at      DATETIME NOT NULL
);
INSERT INTO db_instance_new SELECT id, identity_key, engine, conn_mode, socket_path, host,
  port, version, conn_state, cred_username, cred_cipher, cred_updated_at, discovered_at, updated_at
  FROM db_instance;
DROP TABLE db_instance;
ALTER TABLE db_instance_new RENAME TO db_instance;
CREATE INDEX IF NOT EXISTS idx_dbinst_engine ON db_instance(engine);
-- I-07 由服务端校验承载（SQLite CHECK 无法跨列表达互斥空语义）
```

## 6. 更新记录

### 6.1 变更记录

| 版本 | 日期 | 变更类型 | 变更摘要 | 目标节号 |
|------|------|---------|---------|---------|
| v1.0 | 2026-11-12 | initial | 首次生成：23 个 HTTP 接口（/db/{instance,mysql,database,dbuser,backup,redis,key}/*：GET 10——其中 readonly 可用 7、admin 专属 GET 3（charsets/key×2）；POST 13=admin+CSRF）+ 1 个进程内 DbGateway 网关契约（dbmysql/dbredis 承载，R-08 参数数组）+ 1 表 DDL（db_instance 合一档案表，D-01）+ 20 错误码（DBM_001~020，复用 AUTH_001/002/003/008/012）+ 4 枚举引用（db_engine/db_conn_mode/instance_conn_state 池中已定稿 + grant_level 本次入池）+ 13 审计动作码；D-01~D-14 设计决策逐项关闭 prd-database-mgmt.md 待对齐-1~-10；无旧版对比 | — **代码对齐订正（不升版本，2026-12-01）**：错误码表「说明」列的用户可见文案逐字对齐 backend/internal/errcode 现行消息（提交 c9312a3 文案净化 + v0.7 新增码；语义注记、data 字段与行为约定全部保留）；契约与行为零变化|
| v1.1 | 2026-11-12 | interface_changed | Gate 1 F-1 修正（G1-08/M2/GL-009）：key 浏览 2 接口由四段式 `/db/redis/key/{list,ttl}` 改名为三段式 `/db/key/{list,ttl}`，并删除 3.1 中失实的「双级资源/site-mgmt 先例」例外声明（实跑 site-mgmt 20 路径全三段）；接口数 23 不变、方法/权限/语义均不变；同步 admin PageSpec 与 INDEX api note | 3.1 / 3.3 / 4.4.4 / 6.1 |
| v1.2 | 2026-11-17 | rule_added | v0.1.4 用户反馈 bug 修复轮（凭据验证返回裸 INTERNAL）：①错误映射补齐——ErrUnavailable（客户端二进制未检出）新增 DBM_021 承载；credentials Ping 语境未分类引擎失败（ErrQueryFailed/ErrCommandFailed）归 DBM_006（D-03 契约「连接类失败一律业务码」落实）；②tcp 模式连接参数显式 --protocol=TCP（mysql 客户端对 -h localhost 特例走 Unix socket 忽略 -P，tcp 语义被静默改道）；接口无增删改 | 3.4 / 4.1 / 6.1 |
| v2.0 | 2026-11-17 | interface_added / enum_value_added / table_changed | v0.1.4 用户反馈第 3 项 MongoDB 管理增量（拍板 Q1=A 范围/Q2=A 通道）：+7 接口（mongo/status、mdb/list、muser/{list,create,delete,grant,revoke}——三段式 G1-08；GET 3 两角色+POST 4 admin+CSRF，总 30）；db_engine +mongodb（迁移 011 表重建）；新枚举 mongo_role{read,readWrite,dbAdmin} 入池；D-15~D-19（driver 通道/authSource=admin/探测集 +2/库清单只读/用户三档角色）；复用 DBM_001~021 错误族与既有审计结构（+mongo_user_* 4 动作码）；+dbmongo 适配器（mongo-driver v2 新直接依赖，3.2 登记） | 1.3 / 3.1 / 3.2 / 3.3 / 4.5 / 5.3 / 6.1 |
| v2.1 | 2026-11-17 | rule_changed | v0.1.6 后实测反馈 DBM_005 诊断轮（d0-clarification-2026-11-17-dbm005.md）：读码复核确认面板验证链路无缺陷（传参/MYSQL_PWD env 注入/错误映射逐环核验），DBM_005 为服务器真实 1045 拒绝的如实呈现；UX 规则增强——①DBM_005/006 凭据弹窗内联追加 data.reason 服务器原文（此前固定文案丢弃 reason）；②DBM_005 按引擎族呈现可操作排查指引（MySQL 族：账户存在性/host 形态覆盖连接来源/密码一致三则；redis：requirepass/ACL；mongodb：admin 库 authSource）；③DBM_005 文案订正——不再断言「用户名或密码错误」（1045 不区分账户不存在/host 落空/密码不符）；④dbmErrorText toast 路径 DBM_005/006 追加 reason。接口/DTO/错误码语义零变更（D-03 先验证后落库不动）；根因归属待服务器取证裁决 | 3.4 / 6.1 |
| v2.2 | 2026-11-17 | rule_added + event_added（OHS） | 安装后配置就绪联动增量（env-mgmt 主导轮，d0-clarification-2026-11-17-bootstrap.md 拍板 Q1~Q4，api-env-mgmt.md v1.2 消费方）：**新增进程内 OHS BootstrapAfterInstall（§4.6/D-20）供 env-mgmt worker 消费**——建管理账户/设随机强密码 + 注册 db_instance 与凭据密文（装完即可管）；①D-20 引导编排（幂等前置 credentialsSet→skipped / 引导通道建账户〔MySQL socket root auth_socket→dougong@localhost ALL WITH GRANT OPTION、Redis CONFIG SET requirepass+REWRITE、MongoDB localhost exception admin root〕/ 治理通道 TCP 验证 / 加密 UPSERT+审计）；②引擎引导窄接口 MySQLBootstrap/RedisBootstrap/MongoBootstrap（与治理接口分离，注入替身零 runner 实况依赖）；③审计动作码 +instance_bootstrapped（脱敏）；④1.5 上下文映射 +env-mgmt 被消费行；⑤5.1 OHS 清单 +BootstrapAfterInstall。**HTTP 接口/DTO/错误码/DDL 零变更**（复用 db_instance 聚合与 cred_cipher 密文列、CredentialVault、InstanceRepository；无新表无新聚合根）；服务就绪归 env-mgmt（本模块不操作进程）；密码零回显（I-02） | 1.3（D-20）/ 1.5 / 3.4（审计动作码）/ 4.6（新增）/ 5.1 / 6.1 |
| v2.3 | 2026-11-18 | interface_added / rule_changed / rule_added | database-mgmt v1.4 用户实机反馈轮（d0-clarification-database-mgmt-ux-2026-11-18.md 拍板 Q1~Q6，prd v1.2 FR-24~39/domain-model v1.23，关闭待对齐-11）：**①interface_added +14 接口（总 30→44，GET 18/POST 26）**——MySQL 6：table/{list,structure,drop} + row/{list,update,delete}（4.7 新增；行写单列主键约束 I-10，JSON_OBJECT 逐行聚合 D-22，分页默认 20 上限 100）；Mongo 8：mcoll/{list,create,drop} + mdb/dropdb + mdoc/{list,insert,update,delete}（4.8 新增；ReplaceOne/DeleteOne by _id，JSON 双层校验，系统库保护 I-12）；资源段 table/row/mcoll/mdoc 裁定 D-26 全三段式；GET 元数据两角色/数据内容 GET admin 专属/POST admin+CSRF（D-24/I-11，Q6 沿 redis key 先例）；**②rule_changed**——D-18 修订（ADR-031/D-25：mdb/list 只读投影→可管理清单，DTO 零变更）、探测登记策略 TCP 优先两阶段+socket 兜底+rescan 保守清理无凭据冗余 socket 行（D-21：instance/list +redundantSocket:boolean、rescan +merged:n 均 additive，identity_key 语义不变，已配凭据 socket 行保留+标注不做凭据自动迁移）；**③rule_added**——错误码 +DBM_022~028（TABLE_NOT_FOUND/NO_SINGLE_PK/ROW_NOT_FOUND/COLLECTION_NOT_FOUND/INVALID_DOCUMENT_JSON/DOCUMENT_NOT_FOUND/SYSTEM_DATABASE_PROTECTED）、审计动作码 +10（table_dropped/row_updated/row_deleted/mongo_database_dropped/mongo_collection_created/mongo_collection_dropped/mongo_document_inserted/mongo_document_updated/mongo_document_deleted/instance_merged，共 28；行/文档内容不入 detail）、不变量 +I-10~I-12、DbGateway/MongoGateway 扩展方法（4.1.5/4.5.1）、分页常量 TABLE_PAGE_LIMIT/DOC_PAGE_LIMIT；**④DDL 零变更/零迁移/零新表**（4 投影实体零台账）；**⑤零新增枚举**（存储引擎/排序规则实况开放集合沿字符集先例）；3.4 枚举表补正 v2.0 遗漏（db_engine +mongodb/mongo_role 行）；1.5 +panel-core 面包屑呈现层消费（F5 零接口承载，归 D4/panel-core）；F2 tooltip/图例归前端呈现（D4） | 1.1 / 1.2 / 1.3（D-18 修订+D-21~D-26）/ 1.4 / 1.5 / 2.1 / 2.2 / 2.3 / 3.1 / 3.3 / 3.4 / 4.1.4 / 4.1.5 / 4.5.1 / 4.5.2 / 4.7（新增）/ 4.8（新增）/ 5.1 / 5.2 / 5.3 / 6.1 |
| v2.3.1 | 2026-11-18 | rule_added（补记） | Gate 2 E1/AL-005 闭环（A-DB13「统一门控前须同步」项）：§3.4 错误码表补记 DBM_029 ENGINE_UNAUTHORIZED 行——引擎操作被拒（凭据账户权限不足，身份对但无权执行；data.reason=引擎原文；区别 DBM_005 认证被拒）。编号沿革：v0.1.4 修复轮 ErrDBMEngineUnauthorized 原占 DBM_022，与 v2.3 定稿 DBM_022=TABLE_NOT_FOUND 冲突，后端增量轮按 A-DB13 裁定改编号 DBM_029（续接空号不复用，符号/语义不变，errcode/dbmgmt.go + service.go translateGatewayErr 对 dbmongo.ErrUnauthorized code 13 翻译上线，触达 mongo/status、muser/*、v2.3 全部 mongo 治理接口）；本行为设计侧补记（此前 §3.4 缺行致机械 diff BE=29/FE=28）。跨层同步已闭环：前端 types/database.ts DBM_ERROR_TEXT +DBM_029（dbmErrorText 不再 null 静默吞错，reason 追加分支 +029）、MongoCreateUserModal/MongoRoleManageModal 旧 DBM_022 判定/语义映射改判 DBM_029、vitest +4 用例（含 DBM_001~029 全覆盖锚点）。**HTTP 接口/DTO/DDL/枚举零变更**（错误码补记非新码——后端已实发） | 3.4 / 6.1 |
| v2.4 | 2026-11-19 | rule_added + event_added（OHS） | db-tools 集成联动登记（api-db-tools.md v1.0 D-10 消费方，同轮提供方登记沿 v2.2 先例）：**新增进程内 OHS ToolCredentialGateway（§4.9/D-27）供 db-tools signon 桥接/mongo-express 注入消费**——InstanceCredentialsForTool（vault 解密仅服务端内存态，ToolCreds 明文用毕即弃不落库不入日志不入审计）+ InstanceReadyForTool（存在性+credentialsSet+引擎匹配校验）；①D-27 决策行；②§4.9 OHS 签名+编排+安全口径（I-02）；③1.5 +db-tools 被消费行（含 ToolStatusForEngine 读契约被依赖登记）；④5.1 OHS 清单 +ToolCredentialGateway 行。**HTTP 接口/DTO/错误码/DDL/枚举零变更**（复用 db_instance 聚合与 cred_cipher 密文列、CredentialVault、InstanceRepository；无新表无新聚合根）；db-tools 高级管理入口 PageSpec 渲染为跨模块待同步项 | 1.3（D-27）/ 1.5 / 4.9（新增）/ 5.1 / 6.1 |
| v2.5 | 2026-11-30 | rule_added + event_added（OHS）/ rule_changed | v0.7 迭代增量（d0-clarification-v0.7-iteration-2026-11-30.md 批4：C2 为备份提供实例信息 / B7 实例密码修改后数据库工具换用新登录信息；prd-database-mgmt.md v1.3 FR-40/FR-41；消费方契约 api-cron-backup.md v2.0 D-15~D-18）：**①新增进程内 OHS BackupInstanceGateway（§4.10/D-28）**——补登既有 InstanceArchive（v2.5 扩返回 ConnMode）/ DumpStream·DatabaseNames（service/dbmgmt/ohs.go 已落码，消除「预期暴露」文档滞后）+ 新增 MongoDumpTarget（MongoDB 连接信息 + 0600 临时密码文件 + Release；socket 方式 → DBM_030；明文不出本模块 I-15）；**②§4.9 扩展登录信息变更的提供方关系（D-29，D0 报告 B7）**——读取恒为现值契约化（I-14）、新增进程内通知契约 CredentialChangeNotifier（三处登录信息写点事务提交后同步通知订阅方，尽力而为 I-13；签名与触发/不触发写点登记）、ReadyInfo +CredentialsUpdatedAt（additive）；**③rule_changed**——1.2 边界④⑦修订（定时备份所需实例信息由本模块提供、mongodump 执行归 cron-backup）+ 新增 OUT⑧（Redis 实例备份/socket 方式 MongoDB 备份/mongodump 安装与版本管理）、1.5 cron-backup 行由「被依赖（预期）」改为已兑现并扩展、db-tools 行 +提供方关系、4.1.4 三处登录信息写点补「提交后触发通知」、4.1.5 补记 DumpDatabase 消费方、5.1「预期暴露」行更正为已兑现；**④错误码** +DBM_030 BACKUP_TARGET_UNSUPPORTED（仅进程内 OHS 返回，总 29→30；前端映射无需新增）；**⑤不变量** +I-13/I-14/I-15；编排 +登录信息变更通知编排/+MongoDB 备份连接信息供给编排；依赖 +CredentialChangeNotifier/临时密码文件目录。**HTTP 接口（44 个）/DTO（仅 ReadyInfo additive）/DDL/枚举/审计动作码/迁移零变更**；设计决策 +D-28/D-29。db-tools 侧订阅实现与惰性校正为跨模块待同步项（本批不代改 api-db-tools.md） | 1.1 / 1.2 / 1.3（D-28/D-29）/ 1.5 / 2.2 / 2.3 / 3.2 / 3.4 / 4.1.4 / 4.1.5 / 4.9（扩展）/ 4.10（新增）/ 5.1 / 5.3 / 6.1 |
| v2.6 | 2026-11-30 | rule_changed（契约对齐）/ rule_added | 主会话裁定：「实例登录信息变更」进程内契约此前由提供方（本模块 v2.5）与消费方（db-tools）各设计一版，统一为一个口径——**①rule_changed（§4.9 通知契约签名）**——订阅方回调由 `OnCredentialsChanged(ctx, CredentialChange{InstanceID, Engine, ChangedAt})` 改为 `OnInstanceCredentialsChanged(ctx context.Context, instanceID int64) error`（载荷只含实例标识，CredentialChange 载荷结构废止）；提供方接口 `CredentialChangeNotifier.RegisterCredentialChangeSubscriber(sub)` 名称不变（本模块 Service 实现，db-tools 于 main 装配期注册）；`ReadyInfo.CredentialsUpdatedAt`（RFC3339 UTC，从未配置过为 null）保留为惰性校正依据；D-29 ②、1.5 db-tools 行、I-13、2.3 通知编排、3.2 依赖行、5.1 清单行同步；**②rule_added**——D-30 调用语义（落库事务提交后才调用、响应写出前执行完；同步执行；不重试；ctx 不随浏览器断开取消、单订阅方等待上限 CREDENTIAL_NOTIFY_TIMEOUT=30s；订阅方幂等要求；响应体不携带通知结果），3.4 业务常量 +1。**HTTP 接口（44 个）/ DTO / 错误码 / 枚举 / DDL / 配置键零变更** | 1.3（D-29 修订、D-30 新增）/ 1.5 / 2.2（I-13）/ 2.3 / 3.2 / 3.4 / 4.9 / 5.1 / 6.1 |
| v2.7 | 2026-11-30 | rule_added（提供方义务登记）/ rule_changed（消费登记写全、文档头订正） | 消费侧定稿同步（api-db-tools.md v1.8 D-28：惰性校正经主会话裁定改为「登录信息更新时间比对」，消费侧持久化 db_tool 新列 cred_synced_at〔迁移 025，已批准〕）：**①rule_added**——§4.9 +「对提供方的依赖」表：(a) 每次成功写入登录信息都推进 cred_updated_at（CredentialsUpdatedAt 来源；四个写点 instance/credentials〔含连接目标纠正〕/ mysql/root-password / redis/password / 安装后配置就绪首次写入，重复提交同样推进；DBM_019 与探测/rescan/remove 不推进）；(b) 读取顺序先取 CredentialsUpdatedAt 再取凭据（反序会在并发改密窗口把旧串标成已同步；顺序由调用方保证，提供方不设合并读取方法）；D-29 ③ 同步；**②rule_changed**——5.1 ToolCredentialGateway 行消费登记写全（比对点 tool/list / access/open / access/reopen；cred_synced_at 写入点 install / upgrade / 通知刷新成功 / rotate 成功；读取顺序）；§4.9 义务表第 ③ 行同步；**③文档头订正**——「接口规约」由「无激活技术栈」改为 go-vue3 栈规约现状口径（沿 api-docker-mgmt.md / api-firewall.md 先例）。**HTTP 接口 / DTO / 错误码 / 枚举 / DDL / 配置键零变更**；**Gate 1 订正（不升版本，2026-11-30）**：W-01——「输入」行 prd 指针 v1.3→v1.4、api-db-tools 指针 v1.8→v1.9（活文本全量，更新记录行保留历史锚点）；W-03——1.2 边界⑧ / D-28 理由 / DBM_030 说明中「socket 方式 MongoDB 备份是否放开待裁决」改为**已裁决不支持**（D0 §8.1）；W-04——D-29 末句、1.5 db-tools 行、§4.9 义务表表头由「db-tools 侧归其自身设计 / 跨模块待同步 / 本轮不代改」改为**已在 api-db-tools.md v1.9 D-28 登记**（并把 1.5 中「PageSpec 渲染待同步项」订正为已落地于本模块 admin PageSpec 6.8）；I-03——§4.9 OHS 签名块的 ReadyInfo 补 CredentialsUpdatedAt 成为**单一权威定义**（原 3 字段为 v2.4 遗留），D-27 摘要同步，并加注：通知契约块末的 ReadyInfo 行随该块与 api-db-tools.md 逐字一致、不构成第二个定义；I-06——6.1 变更记录表内的空行去除（恢复为单表）并把误排在 v2.0 之后的 v1.2 行按版本升序理顺（历史遗留，非本轮引入；12 行内容未改） | 1.3（D-29 ③）/ 4.9 / 5.1 / 6.1 |
| v2.8 | 2026-12-19 | rule_added / event_added（OHS） | v0.8.0 重发增量——PostgreSQL 备份分支（输入 d0-clarification-v080-r2-2026-12-19.md §2，消费方 api-cron-backup.md v2.3 D-20）：**§4.10 BackupInstanceGateway 增补**——新增 `PgDumpTarget(instanceID)`（沿 MongoDumpTarget 形态：I-05 前置链〔familyPostgres〕→ 解密 → 面板数据目录下 `tmp-pg-dump` 0700 子目录内 0600 临时密码文件〔libpq 行 `127.0.0.1:port:*:user:password`〕→ 返回 `{Engine:"postgres", Host, Port, Username, InstanceName, PasswordFile, Release}`；socket 方式 → DBM_030）；**DatabaseNames 扩 postgres**（dbpostgres 库清单，滤 postgres / template0 / template1，按引擎分流、签名不变）；调用方使用约定与「不提供」清单同步补 PostgreSQL；**规则新增 D-31**（同 D-28 边界：实例与登录信息唯一持有者、明文不出域）；零新 HTTP 接口/零 DDL/零新错误码；M1~M5 增量重跑通过 | 1.3（D-31）/4.10/5.1/6.1 |
| v2.10（Gate 2 订正，不升版本） | 2026-12-21 | rule_added（错误码补登） | **Gate 2 订正（05-reports/gate2-v081-2026-12-20.md，用户裁定 2026-12-21）**：W-04——§3.4 错误码表补登 DBM_031~034 四码（以 backend/internal/errcode/dbmgmt.go:89-96 定义与中英双语固定文案为准）：①DBM_031 TABLE_EXISTS 同名表已存在（建表实况前置，参数冲突）；②DBM_032 SQL_REJECTED 语句为空，或一次写了多条语句（SQL 工作台语句被拒，参数错误）；③DBM_033 SQL_FAILED 语句执行失败（data.reason=引擎原文或超时说明，操作失败）；④DBM_034 KEY_WRITE_FAILED 键操作失败（Redis 键写入失败 data.reason，操作失败）；错误码计数 30→34；四码为 v0.8.0 基线已实发、本次补登（后端 errcode 与前端 DBM_ERROR_TEXT 均已同步）；零 HTTP 接口 / DTO / DDL / 枚举变更 | 3.4 / 6.1 |
| v2.11 | 2026-12-25 | rule_added / event_added（OHS 提供方登记） | migration 跨模块契约登记（B.2-4，Gate 1 W-05 用户拍板，api-migration.md v1.0 §4.5）：`ExternalInstanceRegistry { RegisterExternalInstance(ctx, ExternalInstanceRegistration) (InstanceRegistrationResult, error); RemoveExternalInstanceRegistration(ctx, engine, identityKey string) error }`（结果 registered / already_exists / credential_missing / unreachable；凭据仅内存态传入、密文落库、零回显；幂等；回滚仅移除本次登记与凭据）；零 HTTP / DDL / 错误码 / 枚举变更；详见增量 v2.11 | 1.5 / 3.2 / 5.1 / 6.1 |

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

## 增量 v2.9（2026-12-19）：一键部署应用数据库配套消费登记

> 依据 api-app-mgmt.md v1.7 增量 v1.7 与 d0-clarification-oneclick-2026-12-19.md。本节是权威增量；**零新 HTTP 接口 / 零 DDL / 零迁移 / 零错误码 / 零枚举**。

- **消费方登记（§5.1）**：app-mgmt 一键部署（quickdeploy）通过本模块既有公开服务方法完成应用数据库自动配套（adapter 位于 app-mgmt，不新增 dbmgmt HTTP/提供方法）：
  - 实例校验：ListInstances / InstanceArchive 读取实例，仅接受 engine ∈ {mysql, mariadb}、TCP 可达且已配置登录信息的实例（失败由 app-mgmt 映射 QD_008）；
  - 建库建用户授权：CreateDatabase（charset=utf8mb4，库名 `qd_<slug>`）/ CreateDBUser（user `qd_<slug>`、host `%`、随机密码由调用方生成）/ GrantDBUser（level=all，库级 `db.*`）——审计沿用既有 database_created / dbuser_created / dbuser_granted；
  - 清理：DeleteDBUser + DeleteDatabase（移除应用且 deleteData=true 时；不存在由调用方视为已清理）——审计沿用 dbuser_deleted / database_dropped；
  - 不自动安装或升级数据库；不触碰 PostgreSQL / MongoDB / Redis 引擎；不新增密码存储（应用随机密码仅在 app-mgmt 创建响应返回一次并从 compose env 使用）。
- **调用边界**：建库名/用户名/密码由 app-mgmt 生成并经参数传入；本模块不感知模板；错误码透传上游 DBM_* 由 app-mgmt 包装 QD_009。

## 增量 v2.10（2026-12-21）：RestoreStream 提供方最小登记（Gate 1 订正 W-02）

> 依据 05-reports/gate1-v081-B1-2026-12-20.md W-02 与用户裁定（2026-12-21：文档登记在本轮订正完成，实现归 B1 代码阶段）；消费方契约为 api-cron-backup.md v2.4 D-25 / 3.2 / 5.1（备份自动还原，ADR-035）。本节是权威增量；**零新 HTTP 接口 / 零 DDL / 零迁移 / 零错误码 / 零枚举 / 零审计动作码变更**。

- **提供方登记（§4.10/§5.1）**：BackupInstanceGateway 增第⑤方法 `RestoreStream(ctx, instanceID, database, sqlStream) error`——MySQL/MariaDB 覆盖导入通道，供 cron-backup 备份还原（restore_run）消费：
  - 语义（以消费方定义为准，本处为最小登记）：以备份产物 SQL 流为输入、用本域已存凭据建连导入；库不存在先建库；字符集沿转储文件；凭据解密在本域内完成、明文不出域（⚠️A18/I-15，与 DumpStream 同精神）；
  - **实例忙锁覆盖还原任务**：D-12 在途互斥对 RestoreStream 同样生效——该实例已有导出 / 导入 / 还原任务在途即拒绝（DBM_016 语义），导入期间标记 busy、结束（成败皆然）解除；
  - 失败语义：前置链失败返回对应 DBM 码；导入失败返回 error——调用方按该源 failure（阶段 import）如实记录（api-cron-backup.md D-25 / prd-cron-backup.md FR-20），本模块不判定还原业务规则（来源可还原性 / 强确认 / 恢复前快照归 cron-backup）；
  - 审计：本模块侧不写审计动作（还原发起 / 终态 / 回退的审计由 cron-backup 承载，§4.10「不触发审计」段 v2.10 注）。
- **边界说明**：MongoDB / PostgreSQL 的还原导入不经本模块——mongorestore / psql 由 cron-backup 运行，连接信息与登录信息经既有 MongoDumpTarget / PgDumpTarget 提供（「不提供」清单已按 v0.8.1 B1 现状登记）；本增量不改变 §4.10 其余四方法与安全口径。

## 增量 v2.11（2026-12-25）：migration 跨模块契约登记（B.2-4）

> 依据 api-migration.md v1.0（D-07 / §4.5 B.2-4）与 D1 AA 附录B.2；2026-12-25 用户拍板（Gate 1 W-05）同步登记。本节为权威增量（1.5 / 3.2 / 5.1 的 migration 提供登记以本节为准）；**零新 HTTP 接口 / 零 DDL / 零迁移 / 零错误码 / 零枚举**。

### A. 外部实例登记与凭据接管 OHS（B.2-4）

- **契约（提供方登记，迁移侧消费）**：`ExternalInstanceRegistry { RegisterExternalInstance(ctx, ExternalInstanceRegistration) (InstanceRegistrationResult, error); RemoveExternalInstanceRegistration(ctx, engine, identityKey string) error }`
- `ExternalInstanceRegistration`：引擎（mysql / mariadb / redis / mongodb）、连接方式（socket / tcp）、地址/端口或 socket 路径、版本、数据目录、显示名、来源=宝塔装 + 凭据（若可得且验证通过；凭据仅内存态传入、本域加密落库、零回显）。
- `InstanceRegistrationResult{Status string /* registered / already_exists / credential_missing / unreachable */, InstanceID int64, Reason string}`。
- 语义：验证连通后登记纳管清单；幂等（同 identity 已存在则跳过或按规则更新）；凭据缺失或连通失败 → `credential_missing` / `unreachable`（迁移侧记为需人工）；`RemoveExternalInstanceRegistration` 仅移除本次迁移登记与凭据（**不删除数据、不动既有纳管**）；沿用既有凭据密文存储与零回显口径（I-15）。
- 调用点：迁移 apply 阶段③ 登记 MySQL/MariaDB、MongoDB、Redis 实例与凭据；迁移回滚仅移除本次登记与凭据。
