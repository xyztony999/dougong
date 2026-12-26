# 斗拱面板 迁移（migration）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v1.0 |
| 状态 | 草稿（D3 初始生成；Gate 1 修复轮已订正 P1/P2/W-01~W-07；**2026-12-25 用户复核：⚠️A1~A17 全部按默认口径确认**；跨模块 9 项 B.2-1~B.2-9 已于 2026-12-25 在 8 个提供方模块 API 文档同步登记） |
| 最后更新 | 2026-12-25（**Gate 1 门控 WARN 修复轮（第 2 轮同步），不升版本**：D-03/D-04/§4.1.5/§5.2 启动恢复含遗留 pending（`RecoverInFlight` 一并终态化）；§3.4 审计注记 `migration_snapshots_pruned` 于清理成功后写入；§3.4 常量 +`MIGRATION_FAILED_STAGE_SWITCH_ROLLBACK_STEPS` 与 §4.1.1 `failed_stage` 回滚步骤码（`stop_standard` / `restore_bt` / `handle_standard` / `register_bt`）；§4.4.1 依赖检测 kind +`read_failed` / `node_project_ref`；§4.5 B.2-2 补登 `CandidateVersion` / `UninstallStandardEnv` 与语义；6.1 追加本行）；2026-12-25（**Gate 1 WARN 修复轮，不升版本**：W-R1 §4.4.1 清理清单 JSON 示例补 `sha256`、§4.4.4 恢复校验补按清单重算 `sha256`（MIG_020）；W-R2 回填已同步登记/已登记口径（D-16 / 1.5 / 3.2 / 3.3 / 4.2.1 / 4.5 表头）；W-R3/W-R4 同步 PRD / FL / 聚合视图措辞）；2026-12-25（**Gate 1 修复轮，不升版本**：P1 统一 `switch/rollback` 请求契约 `{service: EnvType, uninstallStandardPackage?: boolean}`（缺省 false）——D-10 / §3.5 / §3.6 / §4.3.4 一致；P2 `cleanup_manifest` 条目 +`sha256` 摘要（D-11 / D-12 / §3.5 / §4.4.1 / I-26，不新增错误码）；W-01 `snapshot` DB JSON 形状与 task/detail DTO 只回 `fileCount`；W-02 `failed_stage` +`interrupted`（D-04 / §3.4 常量 / §4.1.1）；W-04 与 domain-model 口径对齐；W-05 B.2-1~B.2-9 提供方已同步登记；W-06 §6.5 GL-CHK2/CHK3 自评口径；W-07 用户复核确认）；2026-12-25（v1.0 首次生成：基于 prd-migration.md v1.0（FR-01~19，完备性 G 5/5·T 8/8·N 4/4）、domain-model.md v1.38（migration 支撑域 + 聚合根 migration_task，迁移 049 预留）、D1 三文档 v1.0（BA/AA/FL；⚠️A1~A17）与既有模块 API 契约；13 个 HTTP 接口（读 7：preview/list·detail、task/list·detail、switch/list·preview、cleanup/preview；写 6：task/apply·rollback、switch/apply·rollback、cleanup/apply·restore）；1 表 DDL `migration_task`（迁移 049）；26 错误码 MIG_001~026；13 审计动作码；8 项 migration 枚举定稿入池 + 既有枚举引用；前端调用契约 §3.5 与 CLI 契约 §3.6；M1~M5 机械自检与 GL 逐条核查见 §6.4/§6.5） |
| 输入 | prd-migration.md v1.0（FR-01~19；⚠️A1~A17 已于 2026-12-25 用户复核按默认口径确认）、domain-model.md v1.38（聚合根 migration_task、域内对象-实体 迁移项结果/迁移项、值对象 迁移前快照/清理清单；无子流程；无关联领域对象）、D1 三文档 v1.0（business-arch-migration.md / application-arch-migration.md / function-list-migration.md；AA 附录B.2 跨模块契约 B.2-1~B.2-9（已同步登记））、workspace/01-solution/04-business-enum.md（migration_item_category / migration_item_feasibility / migration_source_state / migration_task_action / migration_task_status / migration_item_result / migration_switch_conclusion / migration_cleanup_kind 定稿 + env_type / db_engine / db_conn_mode / firewall_backend / container_status / cron_source / audit_action / audit_result / audit_source 既有引用）、backend-02-api-conventions.md（go-vue3 栈规约）、既有模块 API 契约（api-account-auth.md v2.12 §C/§D、api-env-mgmt.md、api-site-mgmt.md、api-database-mgmt.md、api-cron-backup.md、api-firewall.md、api-app-mgmt.md、api-docker-mgmt.md、api-service-mgmt.md、api-panel-core.md） |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3）；**项目级统一偏差（沿既有 15 模块先例）**：响应包络字段为 `message`（栈规约 §1 `msg` 的项目级偏差）、路径为三段式 `/migration/{resource}/{action}`（无 `/api/v1` 前缀，栈规约 §3 REST 形态的项目级裁剪，G1-08）、分页为 `page`（1 起）/`pageSize`（默认 20 上限 100）+ `{items,total}`（栈规约 §4 `pageNum`/`records` 的项目级偏差）；认证=HttpOnly Cookie 会话 `dg_session` + `X-CSRF-Token`（复用 account-auth）；鉴权=权限键 `migration.view` / `migration.manage`（B.2-8 已同步登记 api-account-auth.md v2.13）；持久化=单表 `migration_task`（迁移 049）+ 面板数据目录 `migration-snapshots/` / `migration-quarantine/`；外部命令参数数组（R-08）；零外部网络（R-09） |

## 1. 模块设计概述

### 1.1 业务背景及目标

迁移（migration）是斗拱面板的同机「宝塔 Linux 面板 → 斗拱面板」迁移模块（D0 澄清 2026-12-25 Q1~Q6；prd-migration.md v1.0）：只读扫描宝塔面板遗留（网站与证书、数据库、计划任务与防火墙、环境与容器）→ 三分类可行性判定与 dry-run 预览清单 → 勾选 + 强确认 → 迁移前备份 → 经各提供方模块进程内 OHS 完成接管登记/导入 → 任务台账与可回滚；并可选提供「标准版切换」（把已接管的宝塔装服务显式切换到发行版标准版，预检计划 → 分步执行 → 校验 → 失败自动回滚）与「宝塔残留清理」（默认保留、强确认、移动而非删除到隔离目录、可恢复），以及 `dougong migrate-bt` CLI 本地通道。服务对象：管理员（admin）执行全部迁移/回滚/切换/清理操作；只读用户（readonly）查看迁移预览、任务与结果、切换计划、清理预览（ADR-018）；服务器终端操作者经 CLI 本地执行（无面板会话，审计 source=cli）。安全底线：默认只读、不改写宝塔原文件、凭据/私钥零回显、备份失败阻断、全机单任务互斥、零外部网络。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | 宝塔环境识别与四类对象只读扫描（S-92-01~05，FR-01~05）；三分类可行性判定与迁移预览清单/详情（S-93-01~02，FR-06~07）；迁移选择与强确认、迁移前备份、迁移执行、任务跟踪、迁移回滚（C-17-01~05，FR-08~12）；CLI 命令行通道（C-17-06，FR-13）；标准版切换候选/预检计划/执行/回滚（S-94-01~03，FR-14~16）；宝塔残留清理预览/执行/恢复（S-95-01~03，FR-17~19） |
| 本模块不做（接口边界） | ① 跨服务器迁移、其他面板迁移；② 自动卸载宝塔（仅可选清理，移动而非删除可恢复）；③ 迁移宝塔面板账号体系/面板设置/应用商店软件；④ 默认重装/替换/升级宝塔装服务、批量自动标准版切换；⑤ 删除宝塔数据目录、搬库/复制数据库数据；⑥ 宝塔 Apache/Caddy 站点配置解析；⑦ 自动重新签发/替换/续期证书；⑧ 迁移宝塔监控历史/日志/旧备份；⑨ 任务取消；⑩ 迁移预览清单落库/离线导入导出；⑪ 迁移前自动数据库逻辑备份；⑫ 标准版切换中的跨大版本数据迁移/格式升级；⑬ 用户自定义判定规则；⑭ 各提供方对象后续治理（站点编辑/数据库治理/环境安装/计划任务编辑/防火墙规则管理/Node 项目运维——归各提供方模块）；⑮ 容器/Compose 重登记与启停（docker-mgmt 既有识别）；⑯ 凭据/私钥明文回显或导出；⑰ 自动清理旧快照或隔离目录；⑱ 菜单/路由/CLI 入口实现本体（panel-core，B.2-9）；⑲ 迁移权限键入权限目录本体（account-auth，B.2-8） |
| 与存储的关系 | SQLite 单表 `migration_task`（迁移 049，纯建表；逐项结果 / 迁移前快照 / 清理清单为聚合内嵌 JSON 列）；迁移前快照文件落 `{面板数据目录}/migration-snapshots/{taskId}/`、残留隔离目录为 `{面板数据目录}/migration-quarantine/{taskId}/`（含 `manifest.json`，与 `cleanup_manifest` JSON 同内容）；预览/判定/扫描/切换预检/清理预览为零台账实时投影；无领域事件/MQ；审计经 account-auth `AuditService.Record`（出站 OHS） |

### 1.3 设计决策

| # | 决策 | 理由 |
|---|------|------|
| D-01 | **资源段与路径**：域前缀 `/migration`；接口统一三段式 `/migration/{resource}/{action}`——资源段 `preview`（预览投影）、`task`（任务台账与执行）、`switch`（标准版切换）、`cleanup`（残留清理）；读=GET、写=POST；不引入 `/api/v1` 前缀 | 三段式硬约束（G1-08/backend-02 §3 项目级裁剪）；资源单词与既有模块同构（/env、/dbtool、/k8s）；与模块名 migration 对应 |
| D-02 | **项目级响应/分页口径**：成功 `{"code":0,"message":"ok","data":{...}}`（HTTP 200）；失败 `code` 为错误符号串（`MIG_xxx` / 复用的 `AUTH_xxx`），`message` 人读可操作提示，`data` 可带 `reason` 等载荷；分页参数 `page`（1 起，默认 1）/`pageSize`（默认 20，上限 100，越界 MIG_001），响应 `{items,total,page,pageSize}`；时间一律 RFC3339 UTC 字符串；字段 camelCase；可空字段显式 `\|null`（无 omitempty，JSON null ≠ TS undefined） | 全项目同一契约（backend-02 §1/§4 项目级偏差登记，沿既有 15 模块先例）；前端 http.ts 按 `String(env.code)` 比对符号串 |
| D-03 | **任务台账单表与全机互斥**：`migration_task` 单表（迁移 049，5.3 DDL）；任务动作 `migration_task_action` 六值、状态 `migration_task_status` 五值（CHECK）；`items` / `item_results` / `snapshot` / `cleanup_manifest` 为 TEXT JSON 列（无子表、无 FK；`related_task_id` 为同域弱引用）；**全机同一时刻至多一个迁移任务**（跨 action、跨 web/cli）——部分唯一表达式索引 `idx_migration_task_inflight ON migration_task(status IN ('pending','running')) WHERE status IN ('pending','running')` + 创建事务内判定双保险；任务创建（pending）即落库并同步返回 taskId；worker 异步执行；面板启动扫描 `running` 孤儿任务与遗留 `pending` 任务置 `failed`（failed_stage=interrupted、error=「面板重启中断」；I-01）；任务台账全量保留、不建清理任务 | PRD FR-08~19 / ⚠️A7；domain-model v1.38 migration_task 聚合根；沿 env_install_task / tool_deploy_task / deploy_app_task 台账先例；全机单任务避免多类动作并发改写宝塔/系统状态与端口/数据竞争 |
| D-04 | **任务状态机**：`pending → running → succeeded / partial / failed`；终态不可逆、重新发起=新任务；`partial` 仅用于多项目/多步骤任务（apply / rollback / cleanup / cleanup_restore）部分成功部分失败/跳过/需人工；标准版切换类（switch_standard / switch_standard_rollback）失败时先自动回滚并定格 `failed`（不记 partial）；`running` 与遗留 `pending` 重启恢复 `failed`（`failed_stage=interrupted`、error=「面板重启中断」，SQL#8 写入；I-01）；失败阶段记 `failed_stage`（空串=无；`interrupted`=面板重启中断，W-02） | PRD FR-11 第六部分 / ⚠️A7；与 env/app/dbtools 任务状态机同构 |
| D-05 | **迁移前快照（apply 前置）**：apply 任务创建后 worker 首步生成迁移前快照——目录 `{面板数据目录}/migration-snapshots/{taskId}/`（常量 `MIGRATION_SNAPSHOT_ROOT="migration-snapshots"`），`snapshot` JSON=`{dir, createdAt, totalBytes, files:[{originalPath, backupPath, sizeBytes, sha256}]}`（默认无外部文件被改写时 `files=[]`，仅落斗拱侧登记状态快照与元数据）；**快照失败 → 任务 failed（MIG_007）且不执行任何登记/导入**；数据库数据目录不复制不转储；默认保留最近 3 个批次（`MIGRATION_SNAPSHOT_KEEP_BATCHES=3`），**不自动删除**——`preview/list` 返回 `snapshots:{count, keep, pruneNeeded}`，`task/apply` 可选 `pruneOldSnapshots:true`（经确认后在新快照创建成功后裁剪最旧批次至保留最近 3 批，写审计 `migration_snapshots_pruned`；未确认不删）；被裁剪快照的旧任务回滚若需还原已缺失文件 → MIG_026 拒绝 | PRD FR-09 / ⚠️A6；domain-model 迁移前快照值对象；快照保留与回滚依据；不复制数据库数据目录（数据原地保留） |
| D-06 | **迁移预览实时投影（零清单台账）**：`preview/list` 与 `preview/detail` 每次请求实时只读扫描 + 判定（无缓存、不落库；⚠️A2/A4）；`itemId` 为后端生成的不透明稳定字符串（`<category>:<kind>:<canonicalKey>`，同一实况重复扫描保持稳定；前端不解析、原样回传）；重新扫描=再次调用 `preview/list`；筛选 `category` / `feasibility` / `processed`（query）；单类扫描失败降级为该项「需人工」/ `note`，不整体失败；非 Linux / 无 systemd → MIG_023；扫描致命失败 → MIG_024；仅当存在在途任务时返回 `runningTaskId`（不阻断预览） | PRD FR-01~07 / ⚠️A1~A4 / ⚠️A17；domain-model 迁移项投影实体（零台账）；与 site-mgmt / env-mgmt 实时投影同哲学 |
| D-07 | **迁移执行编排（apply）**：worker 按固定阶段顺序逐项调用提供方进程内 OHS：① 环境与容器（env-mgmt 外部环境登记 OHS 注册宝塔装外部环境 → app-mgmt Node 项目接管登记 OHS → docker-mgmt 既有识别确认已纳管不重复登记）→ ② 网站与证书（site-mgmt nginx 纳管来源登记 OHS 登记宝塔 nginx 二进制与配置根，触发存量站点导入与证书识别）→ ③ 数据库（database-mgmt 外部实例登记与凭据接管 OHS）→ ④ 计划任务与防火墙（cron-backup 计划任务接管登记/导入 OHS → firewall 规则导入 OHS）；逐项结果写 `item_results`（`migration_item_result`：succeeded / failed / skipped / manual）与 `providerRef`（提供方登记标识快照，用于回滚/展示，不构成跨域聚合 ID 引用）；**部分项失败不撤销已成功项**（整体终态 succeeded/partial/failed）；单次提供方 OHS 调用超时 `MIGRATION_PROVIDER_CALL_TIMEOUT=60s`、任务总超时 `MIGRATION_TASK_TIMEOUT=1800s`；输出尾部脱敏并截断至 `MIGRATION_OUTPUT_TAIL_LINES=200` 行 | PRD FR-10 / ⚠️A8~A11 / ⚠️A16；AA 附录B.2 跨模块契约 B.2-1~B.2-7（已同步登记）；与 env-mgmt / site-mgmt 既有写回纪律一致（若触发配置写回继承 R-06） |
| D-08 | **迁移回滚（rollback）**：`POST /migration/task/rollback` 仅接受 `action=apply` 且终态为 `succeeded` / `partial` 的任务、且不存在已成功的回滚任务（已成功回滚 → MIG_006；前次回滚 failed/partial 允许重新发起新回滚任务）；请求时校验快照完整性（有文件清单但快照文件缺失 → MIG_026）；创建回滚任务（`action=rollback`，`related_task_id` 指向原任务，pending）；worker 按原任务 `item_results` 的**逆序**调用提供方撤销/恢复通道（外部环境登记、nginx 纳管来源登记、实例登记与凭据密文、导入的计划任务、导入的防火墙规则、Node 项目接管登记等；不删除宝塔原始文件与数据）→ 还原 `snapshot.files` 中被改写的宝塔文件（若有）→ 逐项回滚结果写 `item_results.rollbackResult`（用 `migration_item_result`；`providerRef` 保留）；不可逆/已产生外部影响的项如实标 `manual`/`failed` 并给人工指引，不强行撤销 | PRD FR-12 / ⚠️A6；domain-model 整批回滚；回滚失败不掩盖（partial/failed） |
| D-09 | **标准版切换预检与执行（switch）**：`GET /migration/switch/list` 返回已接管的宝塔装外部服务候选（经 env-mgmt 外部环境登记 + 当前实况；含 `supported` 与 `unsupportedReason`）；`GET /migration/switch/preview?service=<env_type>` 实时生成切换计划（不落库，执行时重新预检）与 `migration_switch_conclusion`（switchable / manual / unsupported）；首批支持 Debian/Ubuntu 的 apt 六类服务 `nginx / mysql（含 MariaDB，engine 标注）/ redis / php_fpm / mongodb / node`（常量 `MIGRATION_SWITCH_SUPPORTED_SERVICES`；RHEL 系按 env-mgmt 支持矩阵评估，不具备 → unsupported）；`POST /migration/switch/apply` 创建 `action=switch_standard` 任务（`target_service`=env_type，`items` 存目标服务与计划步骤快照，`item_results` 存分步结果）；worker 步骤固定：`backup`（备份宝塔装服务配置与数据，失败阻断）→ `stop_bt`（停止宝塔版服务并禁用自启，保留二进制与配置不删除）→ `install_standard`（经 env-mgmt 包管理器通道安装标准版，**不触发 env-mgmt「安装后配置就绪」引导**）→ `map_config`（配置/数据目录映射并保留宝塔原配置备份）→ `verify`（配置校验、服务运行、端口监听、已纳管对象可用性）→ `register`（切换环境登记来源为标准版）；任一步失败按逆序自动回滚到宝塔版（重启原服务、解除标准版登记、清理未完成安装/配置），任务终态 `failed` 且 `failed_stage` 记失败步骤（自动回滚失败时 `failed_stage="auto_rollback"` 标注需人工介入）；分步超时 `MIGRATION_SWITCH_INSTALL_TIMEOUT=600s`；不批量自动切换 | PRD FR-14~15 / ⚠️A12；AA 附录B.2-1/B.2-2；环境登记来源切换经 env-mgmt OHS；与普通安装相对独立（不触发 bootstrap） |
| D-10 | **标准版切换回滚（switch/rollback）**：`POST /migration/switch/rollback` req `{service: EnvType, uninstallStandardPackage?: boolean}`（`uninstallStandardPackage` 缺省 false=停用并解除标准版登记、保留包与配置；true=按确认卸载标准版包且不删业务数据；P1）；前置：该服务当前为「标准版」登记状态（否则 MIG_013）、存在成功的最近一次 `switch_standard` 任务且可自动回滚（数据格式/目录已不可逆变更 → MIG_014）；创建 `action=switch_standard_rollback` 任务（`related_task_id`=原切换任务，`target_service`=env_type）；worker 执行：停止标准版服务 → 恢复宝塔版服务与登记（原二进制/配置根/启停方式/自启）→ 按保守策略处理标准版安装（停用并解除标准版登记；包与配置保留，不删除业务数据；是否卸载包由确认选项 `uninstallStandardPackage:boolean` 决定，缺省 false）→ `verify`（宝塔版服务与已纳管对象可用性）→ 成功后环境登记来源恢复「外部（宝塔装）」；逐项结果写 `item_results`；失败终态 `failed`（MIG_015） | PRD FR-16 / ⚠️A12；domain-model 无独立子流程（同一 migration_task 聚合动作） |
| D-11 | **宝塔残留清理（cleanup）**：`GET /migration/cleanup/preview` 返回可清理对象（`migration_cleanup_kind`：service / autostart / directory / cron）、受保护对象清单、未迁移依赖检测（`dependencyCheck.blocked` + `findings`）、`defaultKeep=true`、`confirmPhrase="清理宝塔残留"`（常量 `MIGRATION_CLEANUP_CONFIRM_PHRASE`，服务端权威下发）、隔离目录可用性；`POST /migration/cleanup/apply` req `{itemIds, confirmText}`：服务端校验 `confirmText` 等于 `confirmPhrase`（否则 MIG_017）、`itemIds` 均为预览中 `cleanable=true` 的项（否则 MIG_018）、`dependencyCheck.blocked=false`（否则 MIG_016 带 findings）、隔离目录可写且空间足够（否则 MIG_025）；创建 `action=cleanup` 任务（`items` 存清理目标快照）；worker：停用宝塔面板服务并移除开机自启（service-mgmt SysdGateway 共享通道）→ **移动而非删除**面板程序与残留到隔离目录 `{面板数据目录}/migration-quarantine/{taskId}/`（常量 `MIGRATION_QUARANTINE_ROOT="migration-quarantine"`；保留原路径映射与 `manifest.json`，`cleanup_manifest` JSON 与 `manifest.json` 同内容）→ 逐项结果；**受保护路径常量 `MIGRATION_PROTECTED_CLEANUP_PATHS`（`/www/server/nginx`、`/www/server/mysql`、`/www/server/php`、`/www/server/data`、`/www/server/mongodb` 等在用服务与数据目录 + 站点根目录动态保护）永不触碰**；隔离目录不自动删除；单批上限 `MIGRATION_MAX_CLEANUP_ITEMS=200`；部分移动失败 → partial 如实；**每项清理移动前记录 `sha256`（文件=内容 SHA-256 小写 hex；目录=按相对路径 UTF-8 字节序排序的文件树摘要，规范化算法与空目录规则见 §4.4.1），跨文件系统复制后校验目标摘要一致（P2）** | PRD FR-17~18 / ⚠️A13；domain-model 清理清单值对象；「移动而非删除、可恢复」安全底线 |
| D-12 | **残留清理恢复（cleanup/restore）**：`POST /migration/cleanup/restore` req `{taskId, itemIds?}`（`taskId` 为 cleanup 任务 id；`itemIds` 缺省=全部清理项）；前置：cleanup 任务存在（MIG_005）且 `action=cleanup`（MIG_006）、`cleanup_manifest` 与隔离目录 `manifest.json` 存在且一致（否则 MIG_020）、目标原路径不冲突（原路径已存在/不可写/空间不足 → MIG_021 拒绝或需人工，缺省拒绝不覆盖）；创建 `action=cleanup_restore` 任务（`related_task_id`=cleanup 任务 id）；worker：按清单将文件/目录从隔离目录还原到原路径（同文件系统 rename 优先，跨文件系统复制+校验摘要+删除源，D-03 同构）；**恢复前按清单校验隔离目录条目 `sha256`，不符 → 拒绝恢复（MIG_020）；执行中校验不一致 → 该项 failed（MIG_022）；不新增错误码（P2）** → 恢复面板服务自启（是否启动服务尊重 `serviceActiveBefore` 并如实说明）→ 逐项结果；隔离目录与清单在管理员确认不再需要前保留（不自动删除）；失败终态 partial/failed（MIG_022） | PRD FR-19 / ⚠️A13；domain-model 清理清单值对象 |
| D-13 | **错误码 MIG_ 族**：本模块新增 26 个错误码 `MIG_001~026`（§3.4 表；全局唯一，已核对仓内无 MIG_ 前缀占用）；鉴权/CSRF/越界复用 `AUTH_001/002/003/008`；访问频次超限复用 `RATE_LIMITED`（panel-core，HTTP 429）；任务执行阶段错误码写入 `task.error` 文本（`MIG_xxx: 固定消息[: reason]`），不改变接口错误语义 | G1-03/backend-02 §2 项目符号码先例（ENV_/APP_/DBT_/K8S_）；D2 预分配 MIG_ 族 |
| D-14 | **DTO 与输出纪律**：全部响应字段 camelCase；可空字段显式 `\|null`；时间 RFC3339 UTC（`createdAt/startedAt/finishedAt/scannedAt/generatedAt`）；`outputTail` 为 `\n` 连接字符串（≤200 行，脱敏）；`error` 为人类可读失败文本（含错误码 symbol 与原因，脱敏，不含凭据/私钥/密码/宝塔敏感字段）；`item_results.providerRef` 为提供方登记标识快照（值字符串，不含凭据）；**任何响应/日志/审计 detail 不含数据库密码、证书私钥、宝塔面板凭据或敏感元数据** | R-03 / I-02 / ⚠️A15；domain-model 不变量 I-06；前端可空类型逐形状对齐（JSON null ≠ TS undefined） |
| D-15 | **权限键与菜单登记**：新增权限键 `migration.view`（view，查看类）与 `migration.manage`（manage，蕴含 `migration.view`；全部写接口 + CSRF）；内置 admin 全权、内置 readonly 持 `migration.view`；菜单项 `{Key:"migration", Permission:"migration.view", Title:"迁移", Path:"/migration", Icon:"swap", Order:860, Visibility:[admin,readonly]}`（菜单图标/排序 D4 可微调，路径与权限键为契约）；**权限目录 38→40 键、readonly 15→16 查看键与菜单登记已于 2026-12-25 同步登记（B.2-8 / B.2-9：api-account-auth.md v2.13 增量 v2.13 / api-panel-core.md v3.9 增量 v3.9）** | PRD 第三部分 / 权限键命名沿 k8s.view / k8s.manage 先例；D1 AA 附录B.2 |
| D-16 | **审计动作码（13 码，非枚举池条目，category=change）**：`migration_apply_started` / `migration_apply_finished`、`migration_rollback_started` / `migration_rollback_finished`、`migration_switch_started` / `migration_switch_finished`、`migration_switch_rollback_started` / `migration_switch_rollback_finished`、`migration_cleanup_started` / `migration_cleanup_finished`、`migration_cleanup_restore_started` / `migration_cleanup_restore_finished`、`migration_snapshots_pruned`；`object_type=migration_task`（pruned 为 `migration_snapshot`），`object_id`=任务 id（pruned 为固定 `snapshots`）；started 与任务创建同事务；finished 与终态定格同事务（succeeded / partial / failed 均记，detail 含任务动作、状态、逐项结果计数、错误码 symbol；不含 reason 明细与凭据）；`source` = 任务创建来源（`web` / `cli`，与既有任务台账审计同口径）；查看类与只读预检不写审计；越界拒绝不记审计 | R-03 / PRD 第五部分；审计动作码已同步登记（api-account-auth.md v2.13 增量 v2.13 §3.4 审计动作码字典 246→259；B.2-8） |
| D-17 | **混合模式声明（MIXED）**：统一支持自管+托管、由权限管控区分、不在表结构体现 `manage_mode`；**本模块全部对象为自管**（迁移任务与结果由面板动作独占写入，无外部数据同步源；宝塔磁盘/系统实况为只读探测源不构成托管数据），不设 `manage_mode` 字段；`migration.view` / `migration.manage` 权限键区分查看与变更 | 分册 Step 2；domain-model v1.38；权限模型见 3.3 |
| D-18 | **前端调用契约**：前端统一经 `frontend/src/api/migration.ts`（`request` 唯一 fetch 出口）调用本模块 13 接口；页面 `views/migration/` 不直接 fetch；全部 DTO 类型在 `frontend/src/types/migration.ts`（或 view check.ts）逐字段对齐本契约、可空显式 `\| null`；错误处理=全局 http.ts 处理 `AUTH_001/002/003/008` 与 `RATE_LIMITED`，页面按 3.5 错误处理表处理 MIG_ 码；在途任务期间禁用写操作并可按 `inFlightTaskId`/任务详情轮询（轮询间隔与呈现 D4 定，建议 2s、终态停止）；只读视角不渲染写入口（负空间） | PRD FR-07/08/11/13；沿用 frontend/src/api/http.ts 统一请求出口与 ApiError 机制 |
| D-19 | **CLI 契约（`dougong migrate-bt`）**：8 个顶层子动作 `scan / preview / apply / rollback / status / standard-switch / cleanup / cleanup-restore`（标准版切换含子动作 `list/preview/apply/rollback`，其中 `standard-switch rollback` 支持可选 `-uninstall-standard-package`（缺省 false）；写入命令须显式确认：`-yes` 或清理 `-confirm <确认短语>`；支持 `-json` 输出 JSON）；直读数据目录/SQLite 复用进程内 service 层（无 HTTP）；写命令在当前 CLI 进程同步执行 worker 至终态（共用任务台账/状态机/全机互斥/审计 source=cli）；读命令面板服务运行时可直接读取；退出码 0=成功 / 1=执行或业务失败 / 2=用法/参数校验失败（含缺确认参数、确认短语不符、枚举非法）；人类可读输出中文并打印错误码；`-config <path>` 通用标志沿既有 CLI | PRD FR-13 / ⚠️A14；ADR-030 本地执行模型；api-panel-core.md D-P17 退出码约定（0/1/2）；实现须同时改 main.go 子命令白名单与 cli.go 分发（既有 I-07 教训） |
| D-20 | **编译期常量与零配置项**：本模块不新增配置键（不改 panel_config 与配置文件）；全部阈值/路径/短语为编译期常量（§3.4 业务常量表）：`MIGRATION_SNAPSHOT_ROOT` / `MIGRATION_QUARANTINE_ROOT` / `MIGRATION_SNAPSHOT_KEEP_BATCHES=3` / `MIGRATION_OUTPUT_TAIL_LINES=200` / `MIGRATION_MAX_ITEMS_PER_TASK=500` / `MIGRATION_MAX_CLEANUP_ITEMS=200` / `MIGRATION_CLEANUP_CONFIRM_PHRASE` / `MIGRATION_PROVIDER_CALL_TIMEOUT=60s` / `MIGRATION_TASK_TIMEOUT=1800s` / `MIGRATION_SWITCH_INSTALL_TIMEOUT=600s` / `MIGRATION_SWITCH_SUPPORTED_SERVICES` / `MIGRATION_PROTECTED_CLEANUP_PATHS` / `MIGRATION_PANEL_ROOT=/www/server` 等 | PRD FR-09/13/14/17 / ⚠️A3/A13/A14；常量随面板版本分发，非用户可配 |
| D-21 | **跨模块契约已同步登记（B.2-1~B.2-9）**：本模块消费的 9 项进程内 OHS/权限/菜单/CLI 契约（§4.5 表）**已于 2026-12-25 在 8 个提供方模块 API 文档同步登记**（Gate 1 W-05 用户拍板）：env-mgmt v1.14（B.2-1/B.2-2）/ site-mgmt v3.7（B.2-3）/ database-mgmt v2.11（B.2-4）/ cron-backup v2.6（B.2-5）/ firewall v1.3（B.2-6）/ app-mgmt v1.10（B.2-7）/ account-auth v2.13（B.2-8：权限目录 38→40、readonly 15→16、审计字典 246→259）/ panel-core v3.9（B.2-9：菜单登记 + CLI 8 子命令）；以提供方文档条款为准；既有复用契约（审计、会话/只读边界、env-mgmt 环境实况读、docker-mgmt 识别、service-mgmt SysdGateway、panel-core 菜单与 CLI 承载）零新增 | D1 AA 附录B.2 / D2 PRD 4.6；W-05 |

### 1.4 领域对象总览

| 聚合根 | 域内对象/值对象 | 子流程 | 关联领域对象 |
|--------|----------------|--------|-------------|
| **migration_task**（迁移任务，聚合根；表 `migration_task`，迁移 049；状态机 `migration_task_status` 五态） | 迁移项结果（域内对象-实体，内嵌 `item_results` JSON 列）；迁移前快照（值对象，内嵌 `snapshot` JSON 列）；清理清单（值对象，内嵌 `cleanup_manifest` JSON 列）；任务项选集 `items`（内嵌 JSON 数组） | 无（任务五态机为聚合根本体；标准版切换/残留清理/回滚为同一聚合上的动作〔不同 action〕，共用状态机与全机互斥） | 无（不持他域聚合根 ID；提供方 OHS 消费，逐项结果仅存 `providerRef` 登记标识快照） |

**投影实体（不落库）**：迁移项（migration item，域内对象-实体，扫描 + 判定实时投影集合条目，零清单台账）；切换候选/预检计划、残留清理预览为读时投影/计算（过程数据，不落库）。

**功能类型判定（分册 Step 1）**：有聚合根 `migration_task`、由本模块管理且有写操作、状态为**流程流转**（迁移任务四/五态执行流程，非数据生命周期）→ **台账混合型 + 集成对接型**（任务台账 + 迁移预览只读投影 + 多提供方 OHS 集成）。据此裁剪：单聚合根 → 第 2 章仅作单聚合说明（无跨聚合设计）；混合模式按 D-17 全自管声明；第 4 章按聚合根 + 3 个领域对象/服务链路展开；第 5 章必填（有 DDL）。

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| account-auth | 遵奉者 + OHS 消费 | 全部面板接口位于 Cookie 会话后（AuthRequired）；写接口 CSRF（CsrfGuard）；权限键 `migration.view` / `migration.manage`（RequirePerm；已同步登记 B.2-8：api-account-auth.md v2.13 增量 v2.13）；审计写入 `AuditService.Record`（R-03，同事务脱敏） |
| panel-core | 框架 + 菜单/路由/CLI 入口承载 | 路由组挂载 `/migration`；菜单登记（Key `migration`、Permission `migration.view`、Title `迁移`、Path `/migration`、Order 860；B.2-9）；`dougong migrate-bt` 子命令挂既有 `dougong` 二进制（ADR-030）；全部面板接口位于 panel-core 全局链（Entry → Host → RateLimit）之后，超限 `RATE_LIMITED`；本模块不定义限流码 |
| env-mgmt | OHS 消费（B.2-1 / B.2-2 已同步登记 + 既有只读） | 外部环境登记 OHS（登记宝塔装外部环境 → 环境页呈现「外部（宝塔装）」；不重装不替换）；包管理器通道复用与标准版切换协作（安装发行版标准版，不触发安装后配置就绪引导；成功后切换环境登记来源）；环境实况读契约（只读：标准版冲突/切换前置） |
| site-mgmt | OHS 消费（B.2-3 已同步登记 + 既有复用） | nginx 纳管来源登记 OHS（宝塔 nginx 二进制与配置根 → 存量导入/加载识别/多 Web 服务器适配消费该配置根）；复用存量证书识别导入（imported 保留原路径）；不改写不复制配置 |
| database-mgmt | OHS 消费（B.2-4 已同步登记） | 外部实例登记与凭据接管 OHS（引擎 mysql/mariadb/redis/mongodb、连接方式、地址/端口或 socket、版本、数据目录、显示名、来源=宝塔装 + 凭据 → 验证连通、密文落库、登记纳管清单；幂等；结果 registered / credential_missing / unreachable） |
| cron-backup | OHS 消费（B.2-5 已同步登记） | 计划任务接管登记/导入 OHS（root crontab 既有宝塔条目补全来源/元数据不重复写入；面板内未落 crontab 任务按等价命令导入；幂等按任务签名；`cron_source` 不扩值） |
| firewall | OHS 消费（B.2-6 已同步登记） | 防火墙规则导入 OHS（放行规则在当前后端 ufw / firewalld 能力内幂等导入；不可映射标需人工不删除原规则；命中面板端口沿用 S-44-03 保护） |
| app-mgmt | OHS 消费（B.2-7 已同步登记） | Node 项目接管登记 OHS（宝塔 Node 项目管理器项目登记为 Node 项目档案，接管既有 PM2 进程，不重复启动/不重装依赖） |
| docker-mgmt | 既有识别复用（无新增契约） | 容器与 Compose 沿用既有发现与识别（S-45 / S-46 / S-50）；迁移只扫描呈现与确认已纳管，不重复登记、不启停容器 |
| service-mgmt | 共享适配层 | SysdGateway（宝塔服务启停/状态、标准版切换停止/启动服务、残留清理停用面板服务与移除自启/恢复）；进程内适配器共享，非模块调用 |
| 本机文件系统 / 包管理器 / crontab / 防火墙 / systemd | 本机数据源与动作通道 | 宝塔路径与配置只读扫描（隔离/只读副本）；本机命令参数数组（R-08）；零外部网络（R-09）；全部经注入面可测试（D-03） |

## 2. 跨聚合根设计

本模块仅 **1 个聚合根** `migration_task`，无跨聚合根不变量与跨聚合根编排（第 2 章按裁剪说明）。

聚合内对象关系：

```
migration_task（聚合根，表 migration_task，迁移 049）
  ├── items（内嵌 JSON）：选中迁移项快照 / 标准版切换目标与计划步骤快照 / 清理目标快照
  ├── item_results（内嵌 JSON，域内对象-实体）：逐项/分步执行结果（migration_item_result）+ providerRef 登记标识快照
  ├── snapshot（内嵌 JSON，值对象）：迁移前快照（apply 任务；文件落 migration-snapshots/{taskId}/）
  └── cleanup_manifest（内嵌 JSON，值对象）：清理清单（cleanup 任务；与 migration-quarantine/{taskId}/manifest.json 同内容）
related_task_id（同域弱引用，无 FK）：rollback → apply；switch_standard_rollback → switch_standard；cleanup_restore → cleanup
```

跨任务协作（同一聚合根内，非跨聚合）：

| 协作 | 触发 | 步骤 | 一致性 |
|------|------|------|--------|
| apply → rollback | rollback 请求通过前置 | 创建 rollback 任务（related_task_id=apply id）→ worker 逆序撤销 + 还原快照文件 → 逐项结果 | 新任务独立事务；原 apply 任务记录不变；全机互斥保证同一时刻仅一个任务 |
| switch_standard → switch_standard_rollback | switch rollback 请求通过前置 | 创建 switch_standard_rollback 任务（related_task_id=switch task id）→ 恢复宝塔版与登记 → 分步结果 | 同上 |
| cleanup → cleanup_restore | cleanup restore 请求通过前置 | 创建 cleanup_restore 任务（related_task_id=cleanup task id）→ 按清单还原 → 逐项结果 | 同上 |

## 3. 应用/基础设施层设计

### 3.1 接口规范

| 项 | 规范 |
|----|------|
| 路径格式 | `/migration/{resource}/{action}` 三段式（D-01）；资源段：`preview` / `task` / `switch` / `cleanup`；动作段：`list` / `detail` / `apply` / `rollback` / `preview` / `restore` |
| HTTP 方法 | 读=GET（preview/list、preview/detail、task/list、task/detail、switch/list、switch/preview、cleanup/preview）；写=POST（task/apply、task/rollback、switch/apply、switch/rollback、cleanup/apply、cleanup/restore） |
| 响应格式 | `{"code": 0, "message": "ok", "data": {...}}`（全项目同一契约，D-02）；HTTP 状态恒 200（成功与业务失败均如此）；失败 `code` 为符号串（`MIG_xxx` / `AUTH_xxx`），`message` 可操作提示，`data` 可带 `reason`、`items` 等载荷 |
| 时间格式 | RFC3339 UTC（`2026-12-25T08:00:00Z`） |
| 认证 | 复用 account-auth HttpOnly Cookie `dg_session`（AuthRequired） |
| CSRF | 全部 POST 须带 `X-CSRF-Token`（CsrfGuard）；GET 豁免 |
| 中间件链 | panel-core 全局链（EntryPathGuard → HostGuard → RateLimit）→ AuthRequired → CsrfGuard（POST）→ RequirePerm（读 `migration.view`；写 `migration.manage`，3.3 矩阵）；请求体绑定失败 → MIG_001（含 data.reason） |
| 用户类型标注 | 读接口：admin + readonly（权限键 `migration.view`，ADR-018 全可看）；写接口：admin（权限键 `migration.manage`；readonly 无界面入口 + 越界 AUTH_008）；CLI：服务器终端操作者（无面板会话，终端系统权限，审计 source=cli） |
| 分页/筛选 | 分页请求 `page`（1 起，默认 1）/`pageSize`（默认 20，上限 100）；分页响应 `{items, total, page, pageSize}`；筛选 query 参数 camelCase 且可选 |
| DTO 可空纪律 | `JSON null ≠ TS undefined`：可空字段一律显式 `\|null` 下发（后端 `*T` 无 omitempty），前端类型逐形状对齐；未携带=null 语义的字段不出现（D-14） |
| 超时/限制 | 单次提供方 OHS 调用 `MIGRATION_PROVIDER_CALL_TIMEOUT=60s`；任务总超时 `MIGRATION_TASK_TIMEOUT=1800s`；标准版安装步骤 `MIGRATION_SWITCH_INSTALL_TIMEOUT=600s`；列表分页上限 100；单次 apply `MIGRATION_MAX_ITEMS_PER_TASK=500`；单次 cleanup `MIGRATION_MAX_CLEANUP_ITEMS=200`；输出尾部 `MIGRATION_OUTPUT_TAIL_LINES=200` 行 |

### 3.2 依赖与约束

| 依赖 | 类型 | 约束 |
|------|------|------|
| account-auth 中间件 + AuditService.Record | 框架 + OHS | AuthRequired / CsrfGuard / RequirePerm（`migration.view` / `migration.manage`，已同步登记 B.2-8）；不得自建会话解析；审计 R-03 同事务脱敏（detail 不含凭据/私钥/密码） |
| panel-core | 框架 | 路由组挂载 `/migration`；菜单登记（`migration` / `/migration` / Permission `migration.view` / Order 860；B.2-9）；全局访问频次管控（超限 HTTP 429 + `RATE_LIMITED`，本模块不定义限流码）；CLI 挂载于既有 `dougong` 二进制 |
| env-mgmt（B.2-1 / B.2-2 + 既有读） | OHS（进程内，已同步登记） | 外部环境登记 OHS（登记宝塔装外部环境与来源）；包管理器通道复用（标准版切换不触发安装后配置就绪引导；成功后切换环境登记来源）；环境实况读契约（只读）；签名以提供方文档条款为权威 |
| site-mgmt（B.2-3 + 既有复用） | OHS（进程内，已同步登记） | nginx 纳管来源登记 OHS（宝塔 nginx 二进制与配置根）；复用存量导入（S-26）/加载识别（S-68）/多 Web 服务器适配（S-85）与存量证书识别（C-10-01）；不改写不复制配置 |
| database-mgmt（B.2-4） | OHS（进程内，已同步登记） | 外部实例登记与凭据接管 OHS：凭据明文仅内存态传入提供方加密落库，不回显；结果为 registered / credential_missing / unreachable |
| cron-backup（B.2-5） | OHS（进程内，已同步登记） | 计划任务接管登记/导入 OHS（既有 root crontab 宝塔条目补来源/元数据；面板内任务等价导入）；`cron_source` 不扩值 |
| firewall（B.2-6） | OHS（进程内，已同步登记） | 防火墙规则导入 OHS（后端能力内幂等导入；不可映射标需人工不删除原规则；命中面板端口沿用 S-44-03 保护） |
| app-mgmt（B.2-7） | OHS（进程内，已同步登记） | Node 项目接管登记 OHS（登记既有 PM2 进程为 Node 项目档案；不重复启动/不重装依赖） |
| docker-mgmt | 既有读契约复用 | 容器/Compose 既有识别（S-45 / S-46 / S-50）；只读，不重复登记、不启停容器 |
| service-mgmt SysdGateway | 共享适配层 | 宝塔服务启停/状态查询、标准版切换停止/启动服务、残留清理停用面板服务与移除自启/恢复；不复制 systemd 通道实现；命令参数数组 R-08 |
| SQLite | 存储 | 单表 `migration_task`（迁移 049，5.3）；单连接写串行 + 部分唯一索引承载全机单任务互斥；事务边界见 4.1.1 |
| 本机文件系统 / 包管理器 / crontab / ufw·firewalld / systemd | 数据源 + 动作通道 | 宝塔路径/配置/SQLite 只读读取（只读副本/只读连接；不写不锁）；文件移动/快照/隔离目录经注入面（测试可伪化）；外部命令参数数组（R-08）；零外部网络（R-09）；全部注入面可测试（D-03） |

### 3.3 权限模型

角色：admin / readonly（`panel_role` 固定枚举）；自定义角色按权限键判定；访客无面板可达面（仅服务器终端 CLI 本地通道，无面板会话）。新增权限键：`migration.view`（view）、`migration.manage`（manage，蕴含 `migration.view`；类别 view / manage，非保留权限）；**权限目录 38→40 键、readonly 查看键 15→16 已同步登记（B.2-8；api-account-auth.md v2.13 增量 v2.13）**。

**接口权限矩阵（13 接口：读 7 + 写 6）**：

| 接口 | 方法 | admin | readonly | CSRF | 权限键 | 对应 FR |
|------|------|-------|----------|------|--------|---------|
| /migration/preview/list | GET | ✓ | ✓（ADR-018 全可看） | — | migration.view | FR-01~07 |
| /migration/preview/detail | GET | ✓ | ✓（同上） | — | migration.view | FR-01~07 |
| /migration/task/apply | POST | ✓ | ✗（AUTH_008） | ✓ | migration.manage | FR-08~10 |
| /migration/task/list | GET | ✓ | ✓（ADR-018） | — | migration.view | FR-11 |
| /migration/task/detail | GET | ✓ | ✓（同上） | — | migration.view | FR-11 |
| /migration/task/rollback | POST | ✓ | ✗（AUTH_008） | ✓ | migration.manage | FR-12 |
| /migration/switch/list | GET | ✓ | ✓（ADR-018） | — | migration.view | FR-14 |
| /migration/switch/preview | GET | ✓ | ✓（同上） | — | migration.view | FR-14 |
| /migration/switch/apply | POST | ✓ | ✗（AUTH_008） | ✓ | migration.manage | FR-15 |
| /migration/switch/rollback | POST | ✓ | ✗（AUTH_008） | ✓ | migration.manage | FR-16 |
| /migration/cleanup/preview | GET | ✓ | ✓（ADR-018） | — | migration.view | FR-17 |
| /migration/cleanup/apply | POST | ✓ | ✗（AUTH_008） | ✓ | migration.manage | FR-18 |
| /migration/cleanup/restore | POST | ✓ | ✗（AUTH_008） | ✓ | migration.manage | FR-19 |

数据权限规则：无行级隔离——迁移预览清单、迁移任务列表与详情、标准版切换计划、宝塔残留清理预览两角色可见集完全一致；角色差异仅体现在 6 个写接口（admin 专属，`migration.manage`）。readonly 越界由 RequirePerm 拦截返回 `AUTH_008`（附 `data.missingPermission`）；前端只读视角不渲染写入口。CLI 通道不经过面板权限模型（终端系统权限；审计 source=cli）。

### 3.4 公共规范

**错误码**（MIG_ 前缀本模块新增 26 个：MIG_001~026；鉴权/CSRF/越界复用 account-auth 码族；限流复用 panel-core `RATE_LIMITED`；已核对全局唯一——仓内 errcode 与既有 API 文档无 MIG_ 前缀占用）：

| code | 标识 | HTTP 语义 | 说明（使用接口/场景） |
|------|------|----------|----------------------|
| 0 | OK | 成功 | — |
| MIG_001 | INVALID_PARAM | 参数错误 | body/query 绑定失败、必填缺失、枚举值非法、分页越界、items 为空或超上限、taskId 非正整数、confirmText 缺失等；`data.reason`（可含 `fields`）；全部接口 |
| MIG_002 | ITEM_NOT_FOUND | 拒绝 | `preview/detail` 的 itemId 不在当前扫描结果（实况已变化）；`data.itemId` |
| MIG_003 | INVALID_SELECTION | 参数错误 | `task/apply` 勾选项含不合规项（不存在 / 需人工 / 不可迁 / 已处理）——整体拒绝；`data.items:[{itemId, reason:"not_found"\|"manual"\|"unmigratable"\|"processed", feasibility?}]` |
| MIG_004 | TASK_IN_FLIGHT | 参数冲突 | 全机已有在途迁移任务（pending/running，任意 action/来源）——重复发起拒绝；`data.taskId` 指向在途任务；全部写接口 |
| MIG_005 | TASK_NOT_FOUND | 拒绝 | taskId 不存在（task/detail、task/rollback、cleanup/restore 前置）；`data.taskId` |
| MIG_006 | TASK_STATE_CONFLICT | 参数冲突 | 任务动作/状态不允许该操作（如对非 apply 任务回滚、对非终态任务回滚、已成功回滚后重复回滚、cleanup/restore 引用非 cleanup 任务）；`data.reason`（可附 `data.rollbackTaskId`） |
| MIG_007 | BACKUP_FAILED | 操作失败 | 迁移前快照生成失败（目录/IO/空间/权限）——`apply` 任务 failed 且不执行；写入 `task.error` 文本（`MIG_007: 迁移前备份失败[: reason]`） |
| MIG_008 | APPLY_FAILED | 操作失败 | 迁移执行失败（提供方 OHS 调用失败/逐项执行失败/前置依赖失败）——`task.error` 文本（`MIG_008: 迁移执行失败[: reason]`） |
| MIG_009 | ROLLBACK_FAILED | 操作失败 | 迁移回滚执行失败（逐项撤销/还原失败）——`task.error` 文本（`MIG_009: 迁移回滚失败[: reason]`） |
| MIG_010 | SWITCH_UNSUPPORTED | 拒绝 | 标准版切换不支持：目标非已接管外部宝塔装服务 / 发行版或包管理器不在支持矩阵 / 服务类型不在首批六类；`data.reason`；`switch/preview` 对无效目标返回本码（候选存在但环境不支持时以 code=0 + conclusion=unsupported 返回）；`switch/apply` 前置拒绝 |
| MIG_011 | SWITCH_NOT_EXECUTABLE | 拒绝 | 标准版切换预检结论为 `manual`（存在兼容性/端口占用/空间不足/版本不兼容等需人工项），不可执行；`data.reason` + `data.conclusion:"manual"`；`switch/apply` 前置拒绝 |
| MIG_012 | SWITCH_FAILED | 操作失败 | 标准版切换执行失败（任一步失败自动回滚；自动回滚失败时 `failed_stage="auto_rollback"` 并标注需人工介入）——`task.error` 文本（`MIG_012: 标准版切换失败[: reason]`） |
| MIG_013 | SERVICE_NOT_STANDARD | 拒绝 | 目标服务当前不是「标准版」登记状态（`switch/rollback` 前置）；`data.service` |
| MIG_014 | SWITCH_ROLLBACK_UNSUPPORTED | 拒绝 | 切换回滚存在不可自动回滚的数据格式/目录变更，拒绝并给人工指引；`data.reason`（`switch/rollback` 前置） |
| MIG_015 | SWITCH_ROLLBACK_FAILED | 操作失败 | 标准版切换回滚执行失败（停止标准版/恢复宝塔版/校验失败）——`task.error` 文本（`MIG_015: 标准版切换回滚失败[: reason]`） |
| MIG_016 | CLEANUP_BLOCKED | 拒绝 | 残留清理存在未迁移依赖阻断（计划任务/证书续期脚本引用宝塔路径、站点配置引用、仍未切换的外部环境等）；`data.findings:[{kind, name, reason}]`；`cleanup/apply` 前置拒绝 |
| MIG_017 | CLEANUP_CONFIRM_MISMATCH | 参数错误 | 清理确认文本 `confirmText` 不等于服务端确认短语 `confirmPhrase`（「清理宝塔残留」）——不执行任何动作；`data.reason`（不返回正确短语，前端以 cleanup/preview 的 confirmPhrase 为准） |
| MIG_018 | CLEANUP_ITEM_INVALID | 参数错误 | 清理项不合法/不可清理/不在当前预览结果（apply 勾选 itemId 非 cleanable 或不存在）；`data.items:[{itemId, reason}]` |
| MIG_019 | CLEANUP_FAILED | 操作失败 | 残留清理执行失败（停用面板服务/移除自启/移动失败/空间或权限不足）——`task.error` 文本（`MIG_019: 清理宝塔残留失败[: reason]`；部分成功任务为 partial） |
| MIG_020 | RESTORE_UNAVAILABLE | 拒绝 | 清理恢复前置不可用：隔离目录或清理清单缺失/不可读/与任务不符，或隔离目录条目 `sha256` 与清单不符（P2，data.reason 说明条目摘要不符）；`data.reason`；`cleanup/restore` 前置拒绝 |
| MIG_021 | RESTORE_CONFLICT | 参数冲突 | 清理恢复冲突：原路径已存在/不可写/空间不足；`data.reason`（可附 `data.itemId`）；`cleanup/restore` 前置拒绝（缺省不覆盖） |
| MIG_022 | RESTORE_FAILED | 操作失败 | 残留清理恢复执行失败（逐项还原/自启恢复失败，或恢复执行中摘要校验失败，P2）——`task.error` 文本（`MIG_022: 清理恢复失败[: reason]`） |
| MIG_023 | UNSUPPORTED_PLATFORM | 拒绝 | 非 Linux / 无 systemd 环境不支持迁移（preview/list、apply、switch/*、cleanup/* 前置如实拒绝）；`data.reason` |
| MIG_024 | SCAN_FAILED | 操作失败 | 迁移源扫描不可用（读取宝塔配置/系统状态失败且无法降级：权限不足/IO 异常）；`data.reason`；`preview/*` 返回 |
| MIG_025 | QUARANTINE_UNAVAILABLE | 拒绝 | 隔离目录不可用（不可写/磁盘空间不足/路径非法/位于受保护路径）；`data.reason`；`cleanup/apply` 前置拒绝 |
| MIG_026 | SNAPSHOT_MISSING | 拒绝 | 迁移回滚前置快照缺失/不完整（`snapshot.files` 非空但备份文件缺失或摘要不符）——无法还原被改写文件，拒绝回滚；`data.reason` + `data.missingFiles?`；`task/rollback` 前置拒绝 |
| AUTH_001/002/003/008 | （复用） | 401/403 | 未登录 / 会话过期 / CSRF 失败 / 权限不足（account-auth 归口；AUTH_008 附 missingPermission） |
| RATE_LIMITED | （复用） | 429 | 访问频次超限（panel-core 全局中间件；HTTP 429 + 包络；本模块不定义限流码） |

> **任务错误文本规约（D-14）**：`task.error` = `MIG_xxx: <中文固定消息>`，若有原因载荷追加 `: <reason>`（如「MIG_007: 迁移前备份失败: 磁盘空间不足」）；无原因时沿 `symbol: message` 不虚构；面板重启恢复 `error=「面板重启中断」`（无 MIG_ 前缀）。**执行期错误码（MIG_007/008/009/012/015/019/022）主要经 `task.error` 与 `item_results.reason` 呈现**；同步前置拒绝码（MIG_001~006、010、011、013、014、016~018、020、021、023~026）以失败包络返回。

**枚举**（全部引用枚举池 `04-business-enum.md`，M3 核对；本域 8 项为 D1 草稿 + D2 定稿，无内联重定义）：

| 枚举标识 | 取值 | 来源池 | 用途 |
|---------|------|--------|------|
| migration_item_category | site_cert \| database \| cron_firewall \| env_container | 04-business-enum.md（D2 定稿） | 迁移项类别：预览分组/筛选、item.category、items 快照 |
| migration_item_feasibility | migratable \| manual \| unmigratable | 04-business-enum.md（D2 定稿） | 迁移项三分类判定（可迁/需人工/不可迁）；预览筛选、item.feasibility、apply 校验 |
| migration_source_state | present \| uninstalled \| absent | 04-business-enum.md（D2 定稿） | 宝塔存在形态三态（在场/已卸载仅余服务与站点/未发现）；preview/list 顶层 sourceState |
| migration_task_action | apply \| rollback \| switch_standard \| switch_standard_rollback \| cleanup \| cleanup_restore | 04-business-enum.md（D2 定稿） | 任务动作维度（task.action、list 筛选、审计 detail） |
| migration_task_status | pending \| running \| succeeded \| partial \| failed | 04-business-enum.md（D2 定稿） | 任务五态状态机（task.status、list 筛选、互斥索引） |
| migration_item_result | succeeded \| failed \| skipped \| manual | 04-business-enum.md（D2 定稿） | 任务内逐项/分步结果（item_results[].result、回滚结果） |
| migration_switch_conclusion | switchable \| manual \| unsupported | 04-business-enum.md（D2 定稿） | 标准版切换预检结论（switch/preview.conclusion；不落库） |
| migration_cleanup_kind | service \| autostart \| directory \| cron | 04-business-enum.md（D2 定稿） | 残留清理对象类型（cleanup/preview.items[].kind、清理清单 entries[].kind） |
| env_type | nginx \| apache \| docker \| mysql \| redis \| php_fpm \| mongodb \| node \| python \| postgresql | 04-business-enum.md（既有定稿） | 标准版切换目标服务 service / 候选列表 / target_service（首批切换支持六类：nginx / mysql / redis / php_fpm / mongodb / node） |
| db_engine | mysql \| mariadb \| redis \| mongodb \| postgres | 04-business-enum.md（既有定稿） | 数据库迁移项 detail.engine（PostgreSQL 默认需人工） |
| db_conn_mode | socket \| tcp | 04-business-enum.md（既有定稿） | 数据库迁移项连接方式 |
| firewall_backend | ufw \| firewalld \| none | 04-business-enum.md（既有定稿） | 防火墙规则迁移项 detail.backend 与可映射性预判 |
| container_status | running \| stopped \| paused | 04-business-enum.md（既有定稿） | Docker 容器迁移项 detail.state |
| cron_source | panel \| existing | 04-business-enum.md（既有定稿） | 不扩值（迁移导入计划任务按既有语义呈现；迁移来源标注经备注/来源注释承载，B.2-5） |
| audit_action | change \| security | 04-business-enum.md（既有定稿） | 审计类别（本模块动作均 category=change） |
| audit_result | success \| failure | 04-business-enum.md（既有定稿） | 审计结果（succeeded→success；partial/failed→failure） |
| audit_source | web \| cli \| system | 04-business-enum.md（既有定稿） | 审计来源（本模块任务审计 source=web\|cli 取任务创建来源；重启恢复写 finished 审计沿用任务 source） |
| panel_role | admin \| readonly | 04-business-enum.md（既有定稿） | 角色定义（权限模型 3.3） |

**审计动作码**（13 码，非枚举池条目，category=change；`object_type` 见下；detail 脱敏不含凭据/私钥/密码；**已同步登记（api-account-auth.md v2.13 增量 v2.13；§3.4 审计动作码字典 246→259）**）：

| 动作码 | 触发 | object_type / object_id | detail（脱敏） |
|--------|------|------------------------|----------------|
| migration_apply_started | `POST /migration/task/apply` 创建任务同事务（及 CLI apply） | migration_task / taskId | `{taskId, action:"apply", itemCount, pruneOldSnapshots}` |
| migration_apply_finished | apply 任务终态定格同事务 | migration_task / taskId | `{taskId, action:"apply", status, itemCount, succeededCount, failedCount, skippedCount, manualCount, errorCode?}` |
| migration_rollback_started | `POST /migration/task/rollback` 创建任务同事务（及 CLI rollback） | migration_task / taskId | `{taskId, action:"rollback", sourceTaskId, itemCount}` |
| migration_rollback_finished | rollback 任务终态定格同事务 | migration_task / taskId | `{taskId, action:"rollback", status, itemCount, succeededCount, failedCount, skippedCount, manualCount, errorCode?}` |
| migration_switch_started | `POST /migration/switch/apply` 创建任务同事务（及 CLI standard-switch apply） | migration_task / taskId | `{taskId, action:"switch_standard", service, fromVersion, targetVersion}` |
| migration_switch_finished | switch_standard 任务终态定格同事务 | migration_task / taskId | `{taskId, action:"switch_standard", service, status, failedStage, autoRolledBack:boolean, errorCode?}` |
| migration_switch_rollback_started | `POST /migration/switch/rollback` 创建任务同事务（及 CLI standard-switch rollback） | migration_task / taskId | `{taskId, action:"switch_standard_rollback", service, sourceTaskId}` |
| migration_switch_rollback_finished | switch_standard_rollback 任务终态定格同事务 | migration_task / taskId | `{taskId, action:"switch_standard_rollback", service, status, failedStage, errorCode?}` |
| migration_cleanup_started | `POST /migration/cleanup/apply` 创建任务同事务（及 CLI cleanup） | migration_task / taskId | `{taskId, action:"cleanup", itemCount}` |
| migration_cleanup_finished | cleanup 任务终态定格同事务 | migration_task / taskId | `{taskId, action:"cleanup", status, itemCount, succeededCount, failedCount, skippedCount, errorCode?}` |
| migration_cleanup_restore_started | `POST /migration/cleanup/restore` 创建任务同事务（及 CLI cleanup-restore） | migration_task / taskId | `{taskId, action:"cleanup_restore", sourceTaskId, itemCount}` |
| migration_cleanup_restore_finished | cleanup_restore 任务终态定格同事务 | migration_task / taskId | `{taskId, action:"cleanup_restore", status, itemCount, succeededCount, failedCount, skippedCount, errorCode?}` |
| migration_snapshots_pruned | `task/apply` 且 `pruneOldSnapshots=true` 裁剪旧快照成功后写入（文件系统删除无事务：裁剪成功后独立写审计；审计写入失败仅记日志不阻断迁移） | migration_snapshot / `snapshots` | `{removedTaskIds:[...], keptTaskIds:[...]}`（任务 id，不含快照内容） |

> 失败语义：任务终态 failed / partial 同样写 `*_finished` 审计（`audit_result` = `success` / `failure`：succeeded→success；partial/failed→failure）；同步前置拒绝（校验/互斥/状态冲突）不写审计；查看类与只读预检不写审计。审计 `source` 取任务创建来源（web / cli）；任务终态审计由 worker 以任务 `source` 写入（沿 app-mgmt/dbtools 任务台账审计先例）。

**业务常量**（编译期常量，非枚举池条目；D-20）：

| 常量 | 值 | 说明 |
|------|-----|------|
| MIGRATION_PANEL_ROOT / MIGRATION_PANEL_DIR | `/www/server` / `/www/server/panel` | 宝塔默认安装路径基准（aaPanel 等路径一致衍生版尽力兼容；⚠️A1） |
| MIGRATION_SNAPSHOT_ROOT | `migration-snapshots` | 迁移前快照根目录（`{面板数据目录}/migration-snapshots/{taskId}/`，D-05） |
| MIGRATION_SNAPSHOT_KEEP_BATCHES | 3 | 快照默认保留最近批次（不自动删除；超出经确认后由 pruneOldSnapshots 裁剪，D-05） |
| MIGRATION_QUARANTINE_ROOT | `migration-quarantine` | 残留隔离目录根（`{面板数据目录}/migration-quarantine/{taskId}/`，含 `manifest.json`，D-11） |
| MIGRATION_CLEANUP_CONFIRM_PHRASE | `清理宝塔残留` | 清理执行服务端确认短语（cleanup/preview 下发 confirmPhrase；apply 校验 confirmText，D-11） |
| MIGRATION_PROTECTED_CLEANUP_PATHS | `/www/server/nginx`,`/www/server/mysql`,`/www/server/php`,`/www/server/data`,`/www/server/mongodb`（+ 站点根目录动态保护） | 永不清理的在用服务/数据目录（D-11；站点根目录取自站点实况） |
| MIGRATION_SWITCH_SUPPORTED_SERVICES | `nginx`,`mysql`,`redis`,`php_fpm`,`mongodb`,`node` | 标准版切换首批六类（Debian/Ubuntu apt；RHEL 按 env-mgmt 支持矩阵评估；MariaDB 归 mysql 条目并标注 engine） |
| MIGRATION_SWITCH_STEPS | `backup`,`stop_bt`,`install_standard`,`map_config`,`verify`,`register` | 标准版切换固定步骤序列（item_results[].step；失败自动回滚逆序执行） |
| MIGRATION_FAILED_STAGE_INTERRUPTED | `interrupted` | 面板重启中断（启动恢复 SQL#8 写入 `failed_stage=interrupted`、`error=「面板重启中断」`；D-04 / W-02） |
| MIGRATION_FAILED_STAGE_SWITCH_ROLLBACK_STEPS | `stop_standard`,`restore_bt`,`handle_standard`,`register_bt` | switch_standard_rollback 固定步骤序列失败阶段码（失败时写入 `failed_stage`；中文名见前端 `MIGRATION_FAILED_STAGE_TEXT`；D-10 / W-03） |
| MIGRATION_OUTPUT_TAIL_LINES | 200 | 任务输出尾部行数上限（终态定格，脱敏，D-14） |
| MIGRATION_MAX_ITEMS_PER_TASK | 500 | 单次 apply 勾选项上限（超限 MIG_001） |
| MIGRATION_MAX_CLEANUP_ITEMS | 200 | 单次 cleanup 勾选清理项上限（超限 MIG_018/MIG_001） |
| MIGRATION_PROVIDER_CALL_TIMEOUT | 60s | 单次提供方 OHS 调用超时（超时该项 failed/skipped 如实） |
| MIGRATION_TASK_TIMEOUT | 1800s | 单个迁移任务总执行超时（超时任务 failed，reason=timeout） |
| MIGRATION_SWITCH_INSTALL_TIMEOUT | 600s | 标准版安装步骤（`install_standard`）超时（超时进入自动回滚） |
| MIGRATION_LIST_PAGE_SIZE_DEFAULT / MAX | 20 / 100 | 任务列表分页默认 / 上限（越界 MIG_001） |

**配置项**：无新增配置键（全部阈值/路径/短语为编译期常量；不改 panel_config 与配置文件）。

### 3.5 前端调用契约（frontend 页面所需）

**调用层**：唯一 fetch 出口 `frontend/src/api/http.ts` 的 `request`；新增 `frontend/src/api/migration.ts` 封装 13 个接口函数（页面 `views/migration/` 与组件不直接 fetch）；类型定义 `frontend/src/types/migration.ts`（或 `views/migration/check.ts`）逐字段对齐本契约，可空字段显式 `| null`（JSON null ≠ TS undefined）。全局 `http.ts` 拦截器负责 `AUTH_001/002/003/008` 与 `RATE_LIMITED`；页面按错误处理表处理 MIG_ 码。

**TS 类型（与 DTO 逐字段对齐；关键类型）**：

```ts
export type MigrationItemCategory = 'site_cert' | 'database' | 'cron_firewall' | 'env_container'
export type MigrationItemFeasibility = 'migratable' | 'manual' | 'unmigratable'
export type MigrationSourceState = 'present' | 'uninstalled' | 'absent'
export type MigrationTaskAction = 'apply' | 'rollback' | 'switch_standard' | 'switch_standard_rollback' | 'cleanup' | 'cleanup_restore'
export type MigrationTaskStatus = 'pending' | 'running' | 'succeeded' | 'partial' | 'failed'
export type MigrationItemResult = 'succeeded' | 'failed' | 'skipped' | 'manual'
export type MigrationSwitchConclusion = 'switchable' | 'manual' | 'unsupported'
export type MigrationCleanupKind = 'service' | 'autostart' | 'directory' | 'cron'
export type EnvType = 'nginx' | 'apache' | 'docker' | 'mysql' | 'redis' | 'php_fpm' | 'mongodb' | 'node' | 'python' | 'postgresql'
export type MigrationTaskSource = 'web' | 'cli'

export interface MigrationItem {
  itemId: string; category: MigrationItemCategory; kind: string; name: string
  sourcePath: string | null; version: string | null; summary: string
  feasibility: MigrationItemFeasibility; risk: string | null; reason: string | null; guidance: string | null
  processed: boolean; suggestedOrder: number; credentialReady: boolean | null
  detail: Record<string, unknown> // 按 kind 的类别详情（见 4.2.1；不含凭据/私钥）
}
export interface MigrationPreviewListQuery { category?: MigrationItemCategory; feasibility?: MigrationItemFeasibility; processed?: boolean }
export interface MigrationSnapshotInfo { count: number; keep: number; pruneNeeded: boolean }
export interface MigrationPreviewListData {
  sourceState: MigrationSourceState
  source: { panelPath: string; panelVersion: string | null; panelRunning: boolean | null; metadataRead: boolean; metadataNote: string | null }
  summary: { total: number; migratable: number; manual: number; unmigratable: number; processed: number }
  items: MigrationItem[]; snapshots: MigrationSnapshotInfo; runningTaskId: number | null; scannedAt: string
}
export interface MigrationTaskSummary {
  id: number; action: MigrationTaskAction; status: MigrationTaskStatus; source: MigrationTaskSource
  requestedBy: string; createdAt: string; startedAt: string | null; finishedAt: string | null
  itemCount: number; succeededCount: number; failedCount: number; skippedCount: number; manualCount: number
  relatedTaskId: number | null; targetService: EnvType | null; error: string | null
  followUpTaskId: number | null; followUpDone: boolean; rollbackable: boolean
}
export interface MigrationTaskItem { itemId: string | null; category: MigrationItemCategory | null; kind: string | null; name: string; sourcePath: string | null; service: EnvType | null; fromVersion: string | null; targetVersion: string | null; detail: string | null }
export interface MigrationTaskItemResult { itemId: string | null; step: string | null; category: MigrationItemCategory | null; kind: string | null; name: string; result: MigrationItemResult; reason: string | null; providerRef: string | null; rollbackResult: MigrationItemResult | null }
export interface MigrationTaskSnapshot { dir: string; createdAt: string; totalBytes: number; fileCount: number }
export interface MigrationCleanupManifestEntry { itemId: string; kind: MigrationCleanupKind; name: string; originalPath: string; quarantinePath: string; sizeBytes: number; sha256: string; movedAt: string; serviceActiveBefore: boolean | null; autostartEnabledBefore: boolean | null }
export interface MigrationCleanupManifest { quarantineDir: string; entries: MigrationCleanupManifestEntry[]; cleanedAt: string; operator: string }
export interface MigrationTaskDetail extends MigrationTaskSummary {
  failedStage: string | null; outputTail: string; items: MigrationTaskItem[]; itemResults: MigrationTaskItemResult[]
  snapshot: MigrationTaskSnapshot | null; cleanupManifest: MigrationCleanupManifest | null
}
export interface MigrationTaskListData { items: MigrationTaskSummary[]; total: number; page: number; pageSize: number; inFlightTaskId: number | null; generatedAt: string }
export interface MigrationSwitchCandidate { service: EnvType; displayName: string; engine: string | null; version: string | null; running: boolean | null; installRoot: string | null; supported: boolean; unsupportedReason: string | null }
export interface MigrationSwitchStep { step: string; title: string; description: string; impact: string; verifyPoint: string; reversible: boolean }
export interface MigrationSwitchPreviewData { service: EnvType; conclusion: MigrationSwitchConclusion; reasons: string[]; currentVersion: string | null; targetVersion: string | null; supportedPlatform: boolean; plan: { steps: MigrationSwitchStep[]; backupRequired: boolean; downtimeHint: string; rollbackPlan: string } | null; generatedAt: string }
export interface MigrationCleanupItem { itemId: string; kind: MigrationCleanupKind; name: string; path: string | null; service: string | null; sizeBytes: number | null; description: string; cleanable: boolean; blockReason: string | null }
export interface MigrationCleanupFinding { kind: string; name: string; reason: string }
export interface MigrationCleanupPreviewData { items: MigrationCleanupItem[]; protectedItems: { kind: string; path: string; reason: string }[]; dependencyCheck: { blocked: boolean; findings: MigrationCleanupFinding[] }; defaultKeep: true; confirmPhrase: string; quarantineAvailable: boolean; quarantineReason: string | null; scannedAt: string }
export interface MigrationTaskCreated { taskId: number; status: 'pending' }
export interface MigrationFollowUpCreated { taskId: number; sourceTaskId: number; status: 'pending' }
export interface MigrationSwitchApplyRequest { service: EnvType }
export interface MigrationSwitchRollbackRequest { service: EnvType; uninstallStandardPackage?: boolean }
```

**API 函数清单（`frontend/src/api/migration.ts`，全部经 `request`；写函数仅 admin 调用）**：

| 函数 | 方法与路径 | 请求 | 响应 data | 页面用途 |
|------|-----------|------|-----------|---------|
| migrationPreviewList(q?) | GET /migration/preview/list | query `{category?, feasibility?, processed?}` | MigrationPreviewListData | 迁移页预览清单（进入/重新扫描） |
| migrationPreviewDetail(itemId) | GET /migration/preview/detail | query `{itemId}` | `{item: MigrationItem; runningTaskId: number\|null; scannedAt: string}` | 项详情抽屉/弹层 |
| migrationTaskApply(body) | POST /migration/task/apply | `{items: string[]; pruneOldSnapshots?: boolean}` | MigrationTaskCreated | 勾选 + 二次确认后发起迁移 |
| migrationTaskList(q?) | GET /migration/task/list | query `{action?, status?, page?, pageSize?}` | MigrationTaskListData | 任务列表/在途提示 |
| migrationTaskDetail(taskId) | GET /migration/task/detail | query `{taskId}` | MigrationTaskDetail | 任务详情（逐项结果/输出/快照/后续入口） |
| migrationTaskRollback(taskId) | POST /migration/task/rollback | `{taskId}` | MigrationFollowUpCreated | 任务详情「回滚到迁移前」 |
| migrationSwitchList() | GET /migration/switch/list | 无 | `{items: MigrationSwitchCandidate[]; generatedAt: string}` | 标准版切换服务选择 |
| migrationSwitchPreview(service) | GET /migration/switch/preview | query `{service}` | MigrationSwitchPreviewData | 预检与计划展示 |
| migrationSwitchApply(body) | POST /migration/switch/apply | `{service: EnvType}`（body：MigrationSwitchApplyRequest） | MigrationTaskCreated | 「切换标准版」 |
| migrationSwitchRollback(body) | POST /migration/switch/rollback | `{service: EnvType; uninstallStandardPackage?: boolean}`（body：MigrationSwitchRollbackRequest；缺省 false） | MigrationFollowUpCreated | 「标准版切换回滚」 |
| migrationCleanupPreview() | GET /migration/cleanup/preview | 无 | MigrationCleanupPreviewData | 残留清理预览 |
| migrationCleanupApply(body) | POST /migration/cleanup/apply | `{itemIds: string[]; confirmText: string}` | MigrationTaskCreated | 输入确认后「清理宝塔残留」 |
| migrationCleanupRestore(body) | POST /migration/cleanup/restore | `{taskId: number; itemIds?: string[]}` | MigrationFollowUpCreated | 清理任务详情「恢复宝塔残留」 |

**页面调用/交互约定（供 D4 PageSpec）**：
- 页面路由 `/migration`（菜单「迁移」）；四块内容（迁移预览/任务台账/标准版切换/宝塔残留清理）调用上表函数；**只读用户**可调 7 个读函数，6 个写函数不渲染入口（后端 `migration.manage` 双保险）。
- 勾选与确认：前端二次确认弹层（apply/rollback/switch apply/switch rollback/cleanup restore）；cleanup apply 额外输入框（提示文案取 `cleanup/preview.confirmPhrase`，输入一致才允许提交；服务端仍以 MIG_017 兜底）。
- 在途状态：进入迁移页后调 `preview/list` 取 `runningTaskId`/`snapshots`；任务列表 `inFlightTaskId` 非空或任务状态 `pending`/`running` 时禁用写按钮；对 `pending`/`running` 任务轮询 `task/detail`（间隔 D4 定，建议 2s，终态 `succeeded/partial/failed` 后停止并刷新列表/预览）；页面切走停止轮询。
- 错误处理：全局拦截器负责 AUTH_001/002/003/008、RATE_LIMITED；页面按下表处理 MIG_ 码：

| MIG 码 | 前端提示/处理（建议；文案与布局 D4 定） |
|--------|----------------------------------------|
| MIG_001 | 表单/参数错误提示（`message` 可操作提示；必要时展示 `data.reason`） |
| MIG_002 | 「迁移项已变化，请刷新预览」并重新调 preview/list |
| MIG_003 | 刷新预览并高亮不合规项（`data.items` 列出原因） |
| MIG_004 | 提示已有在途任务并提供「查看任务」定位（`data.taskId`） |
| MIG_005 | 提示任务不存在并刷新任务列表 |
| MIG_006 / MIG_013 / MIG_014 / MIG_026 | 展示 `message`（如已回滚/不可回滚/快照缺失）+ `data.reason`；同步刷新任务详情 |
| MIG_010 / MIG_011 | 预检结论/不支持原因展示（`data.reason`）；禁用执行入口 |
| MIG_016 / MIG_018 / MIG_021 / MIG_025 | 展示阻断项清单或原因（`data.findings`/`data.items`/`data.reason`）；刷新清理预览 |
| MIG_017 | 提示「确认文本不一致」并聚焦输入框（不暴露正确短语，页面已有 `confirmPhrase`） |
| MIG_020 | 提示隔离目录或清理清单不可用（`data.reason`）；刷新任务详情 |
| MIG_023 / MIG_024 | 展示「当前环境不支持迁移/扫描失败」及原因，隐藏/禁用操作 |
| MIG_007 / MIG_008 / MIG_009 / MIG_012 / MIG_015 / MIG_019 / MIG_022 | 执行期失败：任务详情直接展示 `task.error`（含错误码与原因）+ 逐项结果（`itemResults`）；任务列表显示失败/部分失败徽标并提示查看详情 |
| 其他 MIG_ 码 | 沿 http.ts 错误提示统一展示 `message`；终态 `task.error` 直接展示于任务详情 |

### 3.6 CLI 契约（`dougong migrate-bt`，FR-13）

**通用约定**：子命令挂于既有 `dougong` 二进制（`dougong migrate-bt <子命令> [flags]`；实现须同时更新 `cmd/dougong/main.go` 子命令白名单与 `cli.go` 分发，沿既有 I-07 教训）；直读数据目录/SQLite、复用进程内 service 层（无 HTTP、不经中间件链）；权限=终端系统权限（无面板会话）；**读命令**（scan / preview / status / switch list / switch preview / cleanup 预览）在面板服务运行时可直接读取；**写命令**（apply / rollback / switch apply / switch rollback / cleanup 执行 / cleanup-restore）在当前 CLI 进程同步执行 worker 至终态（同一任务台账、五态状态机、全机互斥与审计；审计 source=cli）；写命令必须显式确认（`-yes` 或 cleanup 的 `-confirm <确认短语>`），缺少确认参数时**不执行任何动作**并退出码 2；`-json` 输出机器可读 JSON（形状与本契约响应 data 一致）；人类可读输出中文并打印错误码 `MIG_xxx: message[: reason]`；支持既有通用前置标志 `-config <path>`（数据目录/配置路径解析，缺省取已安装服务数据目录）。**退出码（沿 api-panel-core.md D-P17：0 / 1 / 2）**：`0`=成功（任务终态 succeeded 或读命令成功）；`1`=业务失败/执行失败（任务终态 partial/failed、业务拒绝码如 MIG_002~006/010~016/018~026、IO/通道失败）；`2`=用法/参数校验失败（未知子命令、缺少必填参数、缺少确认参数 `-yes`/`-confirm`、确认短语不符 MIG_017、枚举/ID 格式非法 MIG_001）。

| 子命令 | 参数（flags） | 行为与输出 | 对应 FR |
|--------|--------------|-----------|---------|
| `scan` | `[-json]` | 只读扫描摘要（存在形态、四类计数与需人工/不可迁概要；不落库）；JSON=`{sourceState, source, summary, scannedAt}`（同 preview 顶层子集） | FR-01~05 |
| `preview` | `[-category <site_cert\|database\|cron_firewall\|env_container>] [-feasibility <migratable\|manual\|unmigratable>] [-processed] [-dry-run] [-json]` | 只读迁移预览清单（`-dry-run` 显式 dry-run；本命令恒只读、不产生任何变更）；JSON=同 `GET /migration/preview/list` data | FR-06~07 |
| `apply` | `-items <itemId[,itemId...]\|all> -yes [-prune-snapshots] [-json]` | 执行迁移（创建 task → 备份 → 按序执行 → 终态）；`-items all`=全部「可迁且未处理」项（无则退出 1）；`-prune-snapshots` 对应 `pruneOldSnapshots:true`；`-json` 输出最终 `MigrationTaskDetail`（task/detail data）；缺 `-items` 或 `-yes` → 退出 2 且不执行 | FR-08~10 |
| `rollback` | `-task <taskId> -yes [-json]` | 迁移回滚（创建 rollback task → 执行 → 终态）；`-json` 输出最终回滚任务详情 | FR-12 |
| `status` | `[-task <taskId>] [-json]` | 无 `-task`：任务列表（JSON=同 `GET /migration/task/list` data，含 `inFlightTaskId`）；有 `-task`：任务详情（JSON=同 `GET /migration/task/detail` data）；taskId 不存在退出 1（MIG_005） | FR-11 |
| `standard-switch list` | `[-json]` | 标准版切换候选服务列表（同 `GET /migration/switch/list` data）；只读 | FR-14 |
| `standard-switch preview` | `-service <env_type> [-json]` | 预检与计划（同 `GET /migration/switch/preview` data）；只读 | FR-14 |
| `standard-switch apply` | `-service <env_type> -yes [-json]` | 执行标准版切换（创建 switch_standard task → 同步执行至终态；`-json` 输出最终任务详情）；缺 `-service`/`-yes` → 退出 2 | FR-15 |
| `standard-switch rollback` | `-service <env_type> [-uninstall-standard-package] -yes [-json]` | 标准版切换回滚（创建 switch_standard_rollback task → 同步执行至终态；`-uninstall-standard-package` 对应 `uninstallStandardPackage:true`，缺省不传=false 仅停用并解除标准版登记、保留包与配置）；`-json` 输出最终任务详情；缺 `-service`/`-yes` → 退出 2 | FR-16 |
| `cleanup` | 无参数（或 `[-json]`）：清理预览；`-items <itemId[,itemId...]\|all> -confirm <确认短语> [-json]`：清理执行 | 无 `-items`/`-confirm`：只读清理预览（同 `GET /migration/cleanup/preview` data，含 `confirmPhrase`）；给出 `-items` 与 `-confirm` 时校验确认短语（须等于当前 `confirmPhrase`，否则退出 2 MIG_017）→ 创建 cleanup task → 同步执行至终态；`-json` 输出最终任务详情（预览输出 preview data） | FR-17~18 |
| `cleanup-restore` | `-task <cleanupTaskId> [-items <itemId[,itemId...]>] -yes [-json]` | 残留清理恢复（创建 cleanup_restore task → 同步执行至终态）；缺 `-task` 或 `-yes` → 退出 2；`-json` 输出最终任务详情 | FR-19 |

> CLI 与 Web 共用互斥：任一方存在在途任务（pending/running）时，另一方写命令返回 MIG_004（CLI 退出码 1，stdout 打印 `MIG_004: ...` 与在途 taskId）；CLI 写命令同步执行期间，Web 发起写请求同样被互斥拒绝。CLI 读命令与审计：只读命令不写审计；写命令 started/finished 审计 `source=cli`。CLI 不提供任务取消、确认交互式问答（除 `-yes`/`-confirm` 外无交互；非 TTY 亦可运行）。

## 4. 聚合根与领域对象详细设计

### 4.1 migration_task（聚合根，台账混合型 + 集成对接型）

#### 4.1.1 领域模型

**混合模式声明**：MIXED（全自管；无托管数据源；不设 `manage_mode` 字段；D-17）。

**表结构组合**：单表 `migration_task`（迁移 049，5.3 DDL）；逐项结果 / 迁移前快照 / 清理清单 / 选中项选集为 TEXT JSON 列内嵌（无子表、无 FK；`related_task_id` 同域弱引用）。

**字段清单（DB 列 → API camelCase）**：

| DB 字段 | API 字段 | 类型 | 约束 | 说明 |
|--------|---------|------|------|------|
| id | id | INTEGER | PK AUTOINCREMENT | 聚合根标识（任务号；迁移 049 起） |
| action | action | TEXT | NOT NULL CHECK in (migration_task_action 六值) | 任务动作：apply / rollback / switch_standard / switch_standard_rollback / cleanup / cleanup_restore |
| status | status | TEXT | NOT NULL DEFAULT 'pending' CHECK in (migration_task_status 五值) | 任务状态（五态机；D-04） |
| source | source | TEXT | NOT NULL DEFAULT 'web' CHECK in ('web','cli') | 任务发起来源（审计 source；非枚举池枚举，编译期常量；沿既有 task 台账 source 字段） |
| requested_by | requestedBy | TEXT | NOT NULL | 发起者用户名快照（Web 会话用户名 / CLI 本地用户名；字符串快照非 panel_user ID 引用） |
| target_service | targetService | TEXT | NULL | 标准版切换类任务目标服务（env_type 六类支持值）；其他 NULL |
| related_task_id | relatedTaskId | INTEGER | NULL | 同域弱引用（无 FK）：rollback→apply；switch_standard_rollback→switch_standard；cleanup_restore→cleanup；其他 NULL |
| items | items | TEXT | NOT NULL DEFAULT '[]' | 任务项/目标快照 JSON 数组（`MigrationTaskItem[]`，见下） |
| item_results | itemResults | TEXT | NOT NULL DEFAULT '[]' | 逐项/分步结果 JSON 数组（`MigrationTaskItemResult[]`，见下；终态定格） |
| snapshot | snapshot | TEXT | NOT NULL DEFAULT '' | 迁移前快照 DB JSON（`snapshot` 列）形状 `{dir, createdAt, totalBytes, files:[{originalPath, backupPath, sizeBytes, sha256}]}`（见下；仅 apply，其余空串）；**task/detail DTO 的 `snapshot`（`MigrationTaskSnapshot`）只回 `{dir, createdAt, totalBytes, fileCount}`（`fileCount = files.length`；不回 `files[]` 明细）**；`files[]` 明细仅落库供回滚校验（MIG_026）使用、不向页面暴露（W-01） |
| cleanup_manifest | cleanupManifest | TEXT | NOT NULL DEFAULT '' | 清理清单 JSON（`MigrationCleanupManifest`，见下；仅 cleanup，其余空串；与隔离目录 manifest.json 同内容） |
| failed_stage | failedStage | TEXT | NOT NULL DEFAULT '' | 失败阶段（空串=无；switch_standard 步骤码 backup/stop_bt/install_standard/map_config/verify/register/auto_rollback；switch_standard_rollback 步骤码 stop_standard/restore_bt/handle_standard/register_bt；apply 为 backup/execute；rollback 为 rollback；cleanup 为 cleanup；cleanup_restore 为 restore；**interrupted=面板重启中断，启动恢复 SQL#8 写入**） |
| error | error | TEXT | NOT NULL DEFAULT '' | 失败原因文本（终态定格；脱敏；`MIG_xxx: 固定消息[: reason]` 或「面板重启中断」） |
| output_tail | outputTail | TEXT | NOT NULL DEFAULT '' | 输出尾部（终态定格；脱敏；≤200 行；`\n` 连接） |
| created_at | createdAt | DATETIME | NOT NULL | 创建时间（RFC3339 UTC） |
| updated_at | updatedAt | DATETIME | NOT NULL | 更新时间 |
| started_at | startedAt | DATETIME | NULL | 开始执行时间 |
| finished_at | finishedAt | DATETIME | NULL | 终态时间 |

**读取派生字段（不落列；list/detail 响应）**：`itemCount` / `succeededCount` / `failedCount` / `skippedCount` / `manualCount`（由 `item_results` 汇总；规则：apply/rollback/cleanup/cleanup_restore 按 `result` 计数；switch 类按分步 `result` 计数）；`followUpTaskId` / `followUpDone`（后续任务：apply→rollback、switch_standard→switch_standard_rollback、cleanup→cleanup_restore；取最新一条 `related_task_id=id AND action=对应后续动作`；`followUpDone = followUpTaskId != null && 该任务 status == 'succeeded'`；其他动作均为 null/false）；`rollbackable`（apply 任务：status ∈ {succeeded, partial} 且 !followUpDone 且快照文件完整；switch_standard 任务：status=succeeded 且 !followUpDone 且可回滚；cleanup 任务：status ∈ {succeeded, partial} 且 !followUpDone；其余 false）。

**内嵌 JSON 形状**：

```jsonc
// items[]（MigrationTaskItem）：apply 选中项快照 / rollback 原任务项快照 / switch 目标 / cleanup 清理目标 / cleanup_restore 恢复目标
{ "itemId": "site_cert:site:/www/server/panel/vhost/nginx/example.com.conf#0",
  "category": "site_cert", "kind": "site", "name": "example.com",
  "sourcePath": "/www/server/panel/vhost/nginx/example.com.conf",
  "service": null, "fromVersion": null, "targetVersion": null, "detail": null }

// item_results[]（MigrationTaskItemResult）
{ "itemId": "database:db_instance:mysql:127.0.0.1:3306", "step": null, "category": "database",
  "kind": "db_instance", "name": "MySQL 127.0.0.1:3306", "result": "succeeded",
  "reason": null, "providerRef": "instance:12", "rollbackResult": null }

// snapshot（DB snapshot JSON 列形状 {dir, createdAt, totalBytes, files[]}；task/detail DTO MigrationTaskSnapshot 只回 {dir, createdAt, totalBytes, fileCount}，不回 files[] 明细——W-01）
{ "dir": "{面板数据目录}/migration-snapshots/12", "createdAt": "2026-12-25T08:00:01Z", "totalBytes": 2048,
  "files": [ { "originalPath": "/www/server/nginx/conf/nginx.conf", "backupPath": "files/0-nginx.conf",
               "sizeBytes": 2048, "sha256": "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08" } ] }

// cleanup_manifest（MigrationCleanupManifest，与 {隔离目录}/manifest.json 同内容）
{ "quarantineDir": "{面板数据目录}/migration-quarantine/15",
  "entries": [ { "itemId": "cleanup:directory:/www/server/panel", "kind": "directory",
                 "name": "宝塔面板程序目录", "originalPath": "/www/server/panel",
                 "quarantinePath": "panel", "sizeBytes": 123456,
                 "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
                 "movedAt": "2026-12-25T08:10:00Z",
                 "serviceActiveBefore": null, "autostartEnabledBefore": null } ],
  "cleanedAt": "2026-12-25T08:10:00Z", "operator": "admin" }
```

**迁移项投影（不落库，`preview/list` / `preview/detail` 响应；4.2.1 详列）**：`MigrationItem` 字段（itemId / category / kind / name / sourcePath / version / summary / feasibility / risk / reason / guidance / processed / suggestedOrder / credentialReady / detail）。

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-01 | **全机单任务互斥**：任意时刻 `status IN ('pending','running')` 的 `migration_task` 至多 1 行（跨 action / source） | 部分唯一索引 `idx_migration_task_inflight` + 创建事务内判定；冲突 → MIG_004（data.taskId 指向在途任务） |
| I-02 | **任务创建原子**：任务创建（pending）与选中项快照 `items`、互斥占用、started 审计同事务原子；创建即落库并返回 taskId | 事务（单连接写串行）；失败整体回滚（不占互斥） |
| I-03 | **终态定格**：`succeeded`/`partial`/`failed` 为终态不可逆；终态写入与 `item_results` / `snapshot` / `cleanup_manifest` / `error` / `output_tail` / finished 审计同事务定格，同时释放互斥 | worker 终态事务（D-04）；重复终态回写幂等拒绝 |
| I-04 | **备份先于变更**：apply 任务在产生任何面板侧登记/导入前必须完成迁移前快照（失败 → MIG_007，任务 failed，零登记变更）；switch_standard 在停止/安装前必须完成 `backup` 步骤（失败 → 任务 failed，无变更） | worker 步骤顺序（D-05/D-09）；违反=步骤中止不继续 |
| I-05 | **回滚/恢复不虚构**：不可逆或已缺失资源的项如实标 `manual` / `failed`；不强行撤销/覆盖；不把部分成功报告为全部成功 | worker 逐项结果 + 终态 partial/failed（D-08/D-12） |
| I-06 | **敏感信息零回显**：`items` / `item_results` / `snapshot` / `cleanup_manifest` / `error` / `output_tail` / 审计 detail / 任何响应均不含数据库密码、证书私钥、宝塔面板凭据或敏感元数据（`providerRef` 仅登记标识快照） | DTO 无凭据字段；输出尾部在写入前脱敏；审计 detail 字段白名单 |
| I-07 | **状态机合法**：仅允许 pending→running→succeeded/partial/failed 及 running→failed（重启恢复）；终态不再变化 | 状态更新带 `WHERE status='pending'/'running'` 条件；非法变更拒绝 |
| I-08 | **清理清单一致**：cleanup 任务的 `cleanup_manifest` 与隔离目录 `manifest.json` 同内容（以文件系统事实为准、恢复前校验）；`cleanup_restore` 的 `related_task_id` 必须指向 `action=cleanup` 任务且清单可读 | 恢复前置校验（MIG_020）；清单不一致拒绝恢复 |
| I-09 | **快照保留与引用**：默认保留最近 `MIGRATION_SNAPSHOT_KEEP_BATCHES=3` 批次（含新任务）；仅 `pruneOldSnapshots=true` 时裁剪最旧批次并写审计；被裁剪快照的旧任务回滚若需还原已缺失文件 → MIG_026（有文件清单时） | BackupService 裁剪（D-05）；回滚前置校验（D-08） |
| I-10 | **关联任务一致性**：`rollback` 仅指向 `apply` 且源任务 succeeded/partial 且无已成功回滚；`switch_standard_rollback` 仅指向 `switch_standard` 成功任务且服务为「标准版」；`cleanup_restore` 仅指向 `cleanup` 任务且清单可读不可 conflict | 发起点前置校验（MIG_005/006/013/014/020/021/026）；违反不创建任务 |
| I-11 | **只读探测纪律**：preview/switch preview/cleanup preview 不写任何宝塔文件/系统配置/数据库状态；扫描不启停服务 | 扫描仅只读打开（含面板 SQLite 只读连接/副本）；无写路径 |
| I-12 | **切换失败自动回滚**：switch_standard 任一步失败必须按逆序执行自动回滚（重启宝塔版服务/解除标准版登记/清理未完成安装），失败阶段与回滚结果如实记录；自动回滚失败标 `failed_stage=auto_rollback` 并提示人工介入 | worker 异常处理链（D-09）；审计 finished detail `autoRolledBack` |

**领域服务**：MigrationScanner（S-92 四类只读扫描 + 宝塔面板元数据只读解析 + `preview` 投影编排；D-06）、FeasibilityEvaluator（S-93-01 三分类判定 + 已处理推导 + 建议顺序；⚠️A3/A4）、PreviewService（`preview/list` / `preview/detail` 过滤与快照统计）、TaskService（任务创建 / 互斥 / 列表 / 详情 / 状态回写 / 重启恢复；D-03/D-04）、ApplyWorker（apply 执行链：快照 → 阶段顺序 OHS 登记 → 逐项结果；D-05/D-07）、RollbackWorker（逆序撤销 + 快照还原；D-08）、SwitchService（候选 / 预检计划 / 切换执行 / 切换回滚；D-09/D-10）、CleanupService（清理预览 / 执行 / 恢复；D-11/D-12）、ProviderGateway（提供方 OHS 聚合接口，§4.5）、BackupService（快照创建 / 裁剪 / 校验）、CliRunner（`dougong migrate-bt` 8 子动作复用 service 层；D-19）。

**业务常量**：见 §3.4 业务常量表（D-20）；**标签池**：本聚合根无标签池；**操作日志**：任务状态变更不单独建状态历史表——任务台账（`started_at`/`finished_at`/`output_tail`/`error`）+ 审计（started/finished）+ 逐项结果即完整执行历史（N4）。

#### 4.1.2 状态模型

状态机：`migration_task_status`（五态；持久化 `migration_task.status`；⚠️A7）。

| 当前状态 | 目标状态 | 触发 | 触发者 | 备注 |
|---------|---------|------|--------|------|
| pending | running | worker 取出任务开始执行（apply / rollback / switch_standard / switch_standard_rollback / cleanup / cleanup_restore 各自执行链） | 系统（worker；由 admin web 或终端操作者 cli 发起） | 创建即 pending；写入 `started_at` |
| running | succeeded | 任务全部项/步骤成功（apply：全部项 succeeded；rollback：撤销与还原全部成功；switch_standard：六步全部成功并校验通过；switch_standard_rollback：恢复成功并校验；cleanup / cleanup_restore：全部项 succeeded） | 系统（worker） | 终态；`finished_at` + `item_results`/快照/清单/`output_tail` 同事务定格；写 finished 审计（success） |
| running | partial | 多项目/多步骤任务（apply / rollback / cleanup / cleanup_restore）部分项 succeeded、部分项 failed/skipped/manual；switch 类不记 partial | 系统（worker） | 终态；逐项结果如实（成功项不回滚、失败项不掩盖）；写 finished 审计（failure）；`error` 可写概要原因 |
| running | failed | 前置/执行失败（apply 快照失败 MIG_007 或执行失败 MIG_008；rollback 失败 MIG_009；switch_standard 任一步失败并自动回滚 MIG_012；switch_standard_rollback 失败 MIG_015；cleanup 失败 MIG_019；cleanup_restore 失败 MIG_022；任务超时/IO/通道异常）；或面板重启恢复（running→failed，`failed_stage=interrupted`，error=「面板重启中断」） | 系统（worker）/ 面板启动扫描 | 终态；`failed_stage`/`error`/`output_tail` 定格；写 finished 审计（failure，errorCode） |
| 终态（succeeded / partial / failed） | — | 不可逆；重新执行=新任务（新行） | — | 不提供驳回/撤回/取消（无审批；OUT 任务取消） |

**辨析表**（易混淆项澄清，防伪状态机；与 PRD 第六部分一致）：

| 易混淆项 | 辨析 | 结论 |
|---------|------|------|
| 迁移项可行性（migration_item_feasibility） | 扫描 + 既有登记实况的实时判定结论（三分类），随实况重算、不落库 | 域级判定结论，非状态机 |
| 迁移源存在状态（migration_source_state） | 宝塔存在形态整值刷新结论（present/uninstalled/absent） | 域级判定值，非状态机 |
| 「已处理」标注 | 按面板既有登记/纳管实况读取时推导 | 读时派生结论，非状态机 |
| 迁移项结果（migration_item_result） | 聚合内逐项结果值，随执行更新、终态定格 | 聚合内实体字段值，非独立状态机 |
| 标准版切换预检结论（migration_switch_conclusion） | 按当前版本/支持矩阵/影响面实时计算（不落库） | 读时派生结论，非状态机 |
| 标准版切换步骤进度 | 任务执行中 `item_results` 分步结果与 `output_tail` 呈现，终态定格 | 任务执行过程数据，非独立状态机 |
| 残留清理预览阻断结论 | 依赖检测实时读取结论 | 读时派生结论，非状态机 |
| 清理清单 / 隔离目录条目状态 | 清理清单为执行一刻定格值对象；文件位置由文件系统实况呈现；恢复任务记录结果 | 值对象 + 文件系统事实，非状态机 |
| 回滚状态（followUpTaskId / followUpDone / rollbackable） | 由后续任务（rollback / switch_standard_rollback / cleanup_restore）存在性与状态读时派生 | 读时派生结论，非新状态机 |
| 宝塔面板服务运行态 | 外部 systemd 实况投影 | 实况投影，非本模块状态机 |

**状态历史/角色**：无审批流转（T3 N/A：强确认非审批）；状态变更历史不单独建表（任务台账 + 审计 started/finished + 逐项结果即历史，N4）；触发角色：admin（web）或终端操作者（cli），readonly 不可触发任何状态变更（3.3）。

#### 4.1.3 子流程设计

无子流程（本模块无子流程聚合）：任务执行过程（pending→running→终态）为 `migration_task` 聚合根自身状态机；标准版切换 / 标准版切换回滚 / 残留清理 / 残留清理恢复 / 回滚均为同一聚合根上的动作（不同 `action`），共用同一状态机与全机互斥；迁移前快照裁剪为 `pruneOldSnapshots` 触发的任务创建/备份同步步骤（非后台定时任务）；隔离目录不自动删除（无清理调度子流程）。

#### 4.1.4 接口设计

**接口清单（task 资源 4 个接口）**：

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /migration/task/apply | POST | admin（migration.manage）+CSRF | 迁移选择与强确认：校验选中项并创建迁移任务（FR-08；触发 FR-09/10 执行链） |
| /migration/task/list | GET | admin+readonly（migration.view） | 迁移任务列表（含在途 taskId、逐项计数、后续任务状态；FR-11） |
| /migration/task/detail | GET | admin+readonly（migration.view） | 迁移任务详情（逐项结果/分步结果、快照/清理清单、输出尾部；FR-11） |
| /migration/task/rollback | POST | admin（migration.manage）+CSRF | 迁移回滚：对 apply 任务创建整批回滚任务（FR-12） |

> 标准版切换与残留清理相关任务写入（switch/apply、switch/rollback、cleanup/apply、cleanup/restore）也产生 `migration_task` 记录，接口详情见 4.3.4 / 4.4.4；其任务读取复用 task/list、task/detail。三层接口判定：全部为**管理接口（HTTP）** + `dougong migrate-bt` CLI 本地通道；无对外 OHS 服务接口、无工作流回调、无 MQ。

**接口详情**（写接口隐含 CSRF 与 `migration.manage`；错误码按 3.4；响应成功包络 code=0）：

1. **POST /migration/task/apply**
   - 请求体：`{items: string[], pruneOldSnapshots?: boolean}`（`items` 必填非空，长度 1~500；元素为 `preview/list` 返回的 `itemId` 原样；`pruneOldSnapshots` 可选，缺省 false）。
   - 校验（R-14 不信任前端）：参数绑定/枚举/长度（MIG_001）→ 平台支持（MIG_023）→ 全机无在途任务（MIG_004，data.taskId）→ 实时扫描并校验每个 itemId 存在且 `feasibility=migratable` 且 `processed=false`（任一不合规 → MIG_003，整体拒绝，data.items 列出不合规项；itemId 不存在归因 `reason:"not_found"`）。
   - 处理（同事务）：INSERT `migration_task`（action=apply，status=pending，source=web，requestedBy=会话用户名，items=选中项快照 JSON，created_at/updated_at）→ 写 `migration_apply_started` 审计 → 事务提交后启动 worker（异步，立即返回）。
   - 响应 data：`{taskId: number, status: "pending"}`。
   - 审计：`migration_apply_started`（与创建同事务，detail 见 3.4）。
   - 错误：MIG_001 / MIG_003 / MIG_004 / MIG_023 / MIG_024 / AUTH_001/002/003/008 / RATE_LIMITED。
   - JSON 示例：
     ```jsonc
     // request
     { "items": ["site_cert:site:/www/server/panel/vhost/nginx/example.com.conf#0", "database:db_instance:mysql:127.0.0.1:3306"], "pruneOldSnapshots": false }
     // response
     { "code": 0, "message": "ok", "data": { "taskId": 12, "status": "pending" } }
     ```

2. **GET /migration/task/list**
   - query：`{action?: migration_task_action, status?: migration_task_status, page?: number (默认 1，≥1), pageSize?: number (默认 20，1~100)}`；非法枚举/分页越界 → MIG_001。
   - 处理：按 created_at 倒序分页查询 `migration_task`；逐项计数由 `item_results` 汇总；`inFlightTaskId` = 当前 status ∈ {pending, running} 的任务 id（至多一个，I-01）或 null；`followUpTaskId/followUpDone/rollbackable` 读时派生。
   - 响应 data：`{items: MigrationTaskSummary[], total, page, pageSize, inFlightTaskId: number|null, generatedAt}`。
   - 审计：—（查看类）。
   - 错误：MIG_001 / AUTH_001/002/008 / RATE_LIMITED。
   - JSON 示例：
     ```json
     { "code": 0, "message": "ok", "data": { "items": [ { "id": 12, "action": "apply", "status": "running", "source": "web",
       "requestedBy": "admin", "createdAt": "2026-12-25T08:00:00Z", "startedAt": "2026-12-25T08:00:01Z", "finishedAt": null,
       "itemCount": 2, "succeededCount": 1, "failedCount": 0, "skippedCount": 0, "manualCount": 0,
       "relatedTaskId": null, "targetService": null, "error": null, "followUpTaskId": null, "followUpDone": false, "rollbackable": false } ],
       "total": 1, "page": 1, "pageSize": 20, "inFlightTaskId": 12, "generatedAt": "2026-12-25T08:00:05Z" } }
     ```

3. **GET /migration/task/detail**
   - query：`{taskId: number}`（必填正整数；缺失/非法 → MIG_001）。
   - 处理：查 `migration_task WHERE id=?`（不存在 → MIG_005）；解析内嵌 JSON；汇总计数与派生字段；`outputTail` 原样（已截断脱敏）；`snapshot` 空串 → null；`cleanupManifest` 空串 → null。
   - 响应 data：`MigrationTaskDetail`（`id, action, status, source, requestedBy, createdAt, startedAt, finishedAt, itemCount, succeededCount, failedCount, skippedCount, manualCount, relatedTaskId, targetService, error, followUpTaskId, followUpDone, rollbackable, failedStage, outputTail, items, itemResults, snapshot, cleanupManifest`；`failedStage` 空串 → null；`error` 空串 → null）。
   - 审计：—（查看类）。
   - 错误：MIG_001 / MIG_005 / AUTH_001/002/008 / RATE_LIMITED。
   - 说明：两角色可看（ADR-018）；`providerRef` 为提供方登记标识快照；不返回任何凭据/私钥/密码；`rollbackable` 已综合状态/后续任务/快照校验（前端按钮可直接依据；服务端仍二次校验）；**`snapshot` 为 `MigrationTaskSnapshot`（`dir`/`createdAt`/`totalBytes`/`fileCount`；`fileCount = files.length`），不回 `files[]` 明细（W-01）**。

4. **POST /migration/task/rollback**
   - 请求体：`{taskId: number}`（apply 任务 id，必填正整数）。
   - 校验：参数（MIG_001）→ 平台（MIG_023）→ 全机无在途任务（MIG_004）→ 源任务存在（MIG_005）→ 源任务 `action=apply`、`status ∈ {succeeded, partial}`、无已成功回滚任务（MIG_006；前次回滚 failed/partial 允许重试）→ 快照完整（若 `snapshot.files` 非空且文件缺失/摘要不符 → MIG_026）。
   - 处理（同事务）：INSERT `migration_task`（action=rollback，status=pending，source=web，related_task_id=源任务 id，items=源任务 items 快照，created_at/updated_at）→ 写 `migration_rollback_started` 审计 → 提交后启动 worker（异步逆序撤销 + 还原文件）。
   - 响应 data：`{taskId: number（回滚任务 id）, sourceTaskId: number, status: "pending"}`。
   - 审计：`migration_rollback_started`。
   - 错误：MIG_001 / MIG_004 / MIG_005 / MIG_006 / MIG_023 / MIG_026 / AUTH_001/002/003/008 / RATE_LIMITED。
   - JSON 示例：
     ```jsonc
     // request
     { "taskId": 12 }
     // response
     { "code": 0, "message": "ok", "data": { "taskId": 13, "sourceTaskId": 12, "status": "pending" } }
     ```

**跨接口复用规则**：
- **任务读取统一**：`task/list` 与 `task/detail` 共用 DTO 构造器（`MigrationTaskSummary` + 派生字段）；switch/cleanup/rollback 任务均经同一任务接口读取。
- **在途互斥统一前置**：全部写接口（task/apply、task/rollback、switch/apply、switch/rollback、cleanup/apply、cleanup/restore）在服务层统一执行「平台校验 → 在途互斥校验（MIG_004）→ 动作前置校验 → 创建任务（同事务 + started 审计）」编排。
- **任务 ID 校验统一**：`taskId` 缺失/非正整数 → MIG_001；不存在 → MIG_005；动作/状态不允许 → MIG_006。
- **DTO 可空统一**：空串 DB 字段在 DTO 输出 `null`（`error`/`failedStage`/`targetService`/`relatedTaskId`/`snapshot`/`cleanupManifest`）；`outputTail` 保持字符串（空串=无输出）；列表计数始终数字。
- **错误文本统一**：worker 终态 `error` 由错误码 symbol + 固定消息 + reason 构造（D-14）；`item_results.reason` / `item_results.providerRef` 为脱敏字符串或 null。
- **事务边界统一**：任务创建与 started 审计同事务；终态与 item_results/快照/清单/输出尾部/finished 审计同事务（I-02/I-03）；单连接写串行。

#### 4.1.5 领域事件与集成

无 MQ、无领域事件（单机面板；审计为进程内 OHS 出站调用）。

**仓储契约（MigrationTaskRepo）**：

```go
type MigrationTaskRepo interface {
    Create(tx *sql.Tx, task *MigrationTask) (int64, error)          // INSERT（pending）；同事务占互斥（I-01/I-02）
    GetByID(ctx context.Context, id int64) (*MigrationTask, error)   // SELECT 单行（不存在返回 ErrNotFound → MIG_005）
    List(ctx context.Context, f TaskFilter) ([]*MigrationTask, int64, error) // action/status 筛选 + 分页（created_at DESC, id DESC）
    InFlight(ctx context.Context) (*MigrationTask, error)            // SELECT WHERE status IN ('pending','running') LIMIT 1
    MarkRunning(tx *sql.Tx, id int64, at time.Time) error            // pending→running（WHERE status='pending'）
    Finish(tx *sql.Tx, id int64, p FinishPayload) error              // running→终态 + item_results/快照/清单/error/output_tail/finished_at
    FindFollowUp(ctx context.Context, sourceTaskID int64, action string) (*MigrationTask, error) // 最新后续任务（rollback/switch_rollback/cleanup_restore）
    RecoverInFlightOnStart(ctx context.Context) (int, error)         // 启动扫描：running 与遗留 pending → failed（failed_stage=interrupted，error=面板重启中断；遗留 pending 一并终态化防全机互斥死锁），返回条数（写审计）
}
```

> **启动恢复范围（I-01）**：`RecoverInFlight` 除 `running` 外，同时把遗留 `pending` 任务终态化（`failed`、`failed_stage=interrupted`、`error=「面板重启中断」`）并写 `*_finished` 审计——避免孤儿 pending 永久占用全机互斥索引 `idx_migration_task_inflight`（沿 env-mgmt A-P45 先例；SQL#8 同时覆盖两种状态）。

**关联域调用（出站，进程内 OHS）**：`AuditService.Record`（account-auth，R-03 同事务脱敏）；`ProviderGateway` 提供方 OHS 集合（§4.5：env-mgmt / site-mgmt / database-mgmt / cron-backup / firewall / app-mgmt / docker-mgmt / service-mgmt）；本机文件系统（快照/隔离目录/只读扫描）；本机命令（包管理器/服务/crontab/防火墙，参数数组 R-08）。**被调用契约**：无（本模块不对外提供 OHS；页面经 HTTP 接口，CLI 复用进程内 service 层）。

### 4.2 迁移预览投影（域内对象-实体，扫描 + 判定链路；不落库）

#### 4.2.1 领域模型

**表结构组合**：无表（实时只读投影，零清单台账，D-06）；不写入 SQLite / 宝塔文件 / 系统配置。

**投影字段（`MigrationItem`）**：

| 字段 | 类型 | 可空 | 说明 |
|------|------|------|------|
| itemId | string | 否 | 不透明稳定标识（`<category>:<kind>:<canonicalKey>` 由后端生成；前端不解析、原样回传；同一实况重复扫描稳定） |
| category | migration_item_category | 否 | 四类：site_cert / database / cron_firewall / env_container |
| kind | string | 否 | 细类（编译期常量，非枚举池）：site / cert / db_instance / cron_job / firewall_rule / env_service / node_project / docker_container / compose_project |
| name | string | 否 | 展示名（域名 / 实例 / 任务 / 服务 / 项目等） |
| sourcePath | string | 是 | 宝塔来源路径（配置文件 / 数据目录 / 项目目录 / 服务路径）；无=null |
| version | string | 是 | 版本（服务 / 实例 / node / nginx）；无=null |
| summary | string | 否 | 一句话摘要（供列表行展示；不含凭据） |
| feasibility | migration_item_feasibility | 否 | migratable / manual / unmigratable |
| risk | string | 是 | 风险说明（可迁/需人工/不可迁皆可带）；无=null |
| reason | string | 是 | 需人工/不可迁原因；可迁=null |
| guidance | string | 是 | 人工处理指引；无=null |
| processed | boolean | 否 | 已处理（按面板既有登记/纳管实况推导；幂等，不重复执行） |
| suggestedOrder | number | 否 | 建议迁移顺序（升序整数；按类别与依赖分配，如环境 10…、站点/证书 20…、数据库 30…、计划任务/防火墙 40…） |
| credentialReady | boolean | 是 | 仅 `database` 类：true=凭据可得且校验通过 / false=缺失或校验失败 / 非数据库=null（⚠️A15/A10） |
| detail | object | 否 | 类别相关只读详情（见下表；不含凭据/私钥/明文） |

**`detail` 按 kind**（只列关键字段；未列字段不增加语义）：

| kind | detail 字段 |
|------|------------|
| site | `{configFile: string, domains: string[], listen: string[], rootPath: string|null, proxyUpstreams: string[], certPath: string|null, certExpiresAt: string|null, renewalScriptPath: string|null}` |
| cert | `{domains: string[], certPath: string, keyPathPresent: boolean, issuer: string|null, notAfter: string|null, source: "letsencrypt"|"imported", referencedBy: string[], renewalScriptPath: string|null}`（不返回私钥内容；`keyPathPresent` 仅存在性） |
| db_instance | `{engine: db_engine, connMode: db_conn_mode, host: string|null, port: number|null, socketPath: string|null, dataDir: string|null, serviceUnit: string|null, databases: string[], users: string[], credentialReady: boolean}`（PostgreSQL 实例 feasibility 默认 manual，reason 注明；凭据值不返回） |
| cron_job | `{cronExpr: string, command: string, origin: "crontab_existing"|"panel_data", dependsOnPanelPath: boolean, scriptPath: string|null}` |
| firewall_rule | `{portRange: string, protocol: "tcp"|"udp", source: string|null, action: string, backend: firewall_backend, mappable: boolean, mappedNote: string|null}` |
| env_service | `{envType: env_type, binaryPath: string, configRoot: string, dataDir: string|null, serviceUnit: string|null, running: boolean|null, conflictsWithStandard: boolean}` |
| node_project | `{projectDir: string, nodeVersion: string|null, startMode: string, pm2ProcessName: string|null, pm2Detected: boolean, port: number|null, domains: string[]}` |
| docker_container | `{containerId: string, containerName: string, image: string, state: container_status, composeProject: string|null}` |
| compose_project | `{projectName: string, workDir: string, composeFile: string, containerNames: string[]}` |

**`preview/list` 顶层**：

```json
{
  "sourceState": "present",
  "source": { "panelPath": "/www/server/panel", "panelVersion": "8.x", "panelRunning": true, "metadataRead": true, "metadataNote": null },
  "summary": { "total": 12, "migratable": 9, "manual": 2, "unmigratable": 1, "processed": 0 },
  "items": [],
  "snapshots": { "count": 1, "keep": 3, "pruneNeeded": false },
  "runningTaskId": null,
  "scannedAt": "2026-12-25T08:00:00Z"
}
```
（示例中 `items` 省略为 `[]`，元素形状见 4.2.1 `MigrationItem` 字段表与 `detail` 按 kind 表）

- `sourceState=absent` 时：`source.panelVersion=null`、`panelRunning=null`、`metadataRead=false`、`items=[]`、`summary` 全 0，`code=0`（非错误）。
- `snapshots`：扫描 `{面板数据目录}/migration-snapshots/` 下批次数（count）、常量 keep=3、`pruneNeeded = count >= keep`（本次 apply 将产生第 count+1 批；不自动删）。
- `preview/detail` 响应：`{item: MigrationItem, runningTaskId: number|null, scannedAt: string}`；itemId 不存在 → MIG_002。

**扫描口径（S-92-01~05；只读）**：
- S-92-01 宝塔环境识别与元数据读取：`/www/server` 目录布局、`/www/server/panel` 在场/运行态、面板配置/数据库只读容错解析（只读连接/副本、表/列存在性、字段缺失降级、不依赖版本号；⚠️A17）。
- S-92-02 网站与证书扫描：宝塔 nginx 二进制/主配置/配置根/include（含相对路径/通配符/嵌套/环防御）、站点 server 块、证书引用/文件/有效期、自动续期脚本；不改写不复制（⚠️A2/A9）。
- S-92-03 数据库扫描：MySQL/MariaDB/MongoDB/Redis 实例（类型/版本/数据目录/连接方式/库用户清单只读/凭据可得性）；PostgreSQL 识别并默认 manual；凭据不返回（⚠️A10/A15）。
- S-92-04 计划任务与防火墙扫描：宝塔面板任务 + root crontab 宝塔条目 + 宝塔防火墙规则 + 系统防火墙后端识别；只读（⚠️A11）。
- S-92-05 环境与容器扫描：宝塔 Nginx/MySQL/MariaDB/Redis/PHP-FPM（多版本）/MongoDB/Node（含 Node 项目管理器项目/PM2）/Docker 容器与 Compose；与 env-mgmt 标准版冲突标记；不启停（⚠️A8/A16）。
- 可行性判定（S-93-01）：编译期内置规则（不依赖宝塔版本号，⚠️A3）→ migratable / manual / unmigratable + risk/reason/guidance + processed + suggestedOrder；读取提供方实况失败保守判 manual（不虚构可迁）。

**不变量**：I-13 只读纪律（扫描/预览无写路径）；I-14 凭据/私钥零回显（投影 detail 不含凭据值与私钥内容）；I-15 itemId 稳定（同实况重复扫描一致）；I-16 已处理读时推导（不落清单台账）；I-17 扫描降级：单项失败不导致整单失败（标 manual/note）；致命平台/IO 失败 → MIG_023/MIG_024。

**领域服务**：MigrationScanner（四类扫描 + 元数据解析）、FeasibilityEvaluator（规则判定 + 已处理推导 + 顺序）、PreviewService（过滤/汇总/快照统计/详情定位）。

#### 4.2.2 状态模型

无状态机（预览投影为实时只读结果）；`migration_source_state` 为域级判定值（整值刷新，非对象状态字段）；`processed` 为读时派生；`migration_item_feasibility` / `migration_switch_conclusion` 为读时判定/预检结论（见 4.1.2 辨析表）。

#### 4.2.3 子流程设计

无（扫描与判定为请求时同步只读机制链路，不落库、无独立生命周期）。

#### 4.2.4 接口设计

**接口清单（preview 资源 2 个接口）**：

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /migration/preview/list | GET | admin+readonly（migration.view） | 迁移预览清单（实时扫描 + 判定 + 过滤 + 快照统计；两角色；FR-01~07） |
| /migration/preview/detail | GET | admin+readonly（migration.view） | 单项详情（实时扫描定位 itemId；FR-07） |

**接口详情**：

1. **GET /migration/preview/list**
   - query：`{category?: migration_item_category, feasibility?: migration_item_feasibility, processed?: boolean}`（均可选；非法枚举/布尔 → MIG_001；`processed` 接受 `true`/`false`）。
   - 处理：平台校验（非 Linux/无 systemd → MIG_023）→ 实时执行四类只读扫描 + 面板元数据读取 + 可行性判定 → 应用筛选 → 统计 `summary`（基于筛选前全量还是筛选后？**定义：summary 基于全量扫描结果**；`items` 为筛选后结果）→ 快照统计与在途任务读取 → 返回。
   - 响应 data：`MigrationPreviewListData`（见 4.2.1）。
   - 审计：—（查看类）。
   - 错误：MIG_001 / MIG_023 / MIG_024 / AUTH_001/002/008 / RATE_LIMITED。
   - JSON 示例（`data`）：
     ```json
     { "sourceState": "uninstalled",
       "source": { "panelPath": "/www/server/panel", "panelVersion": null, "panelRunning": false, "metadataRead": false, "metadataNote": "面板目录不存在，按磁盘实况扫描" },
       "summary": { "total": 3, "migratable": 2, "manual": 1, "unmigratable": 0, "processed": 0 },
       "items": [ { "itemId": "env_container:env_service:/www/server/nginx", "category": "env_container", "kind": "env_service",
         "name": "nginx", "sourcePath": "/www/server/nginx/sbin/nginx", "version": "1.24.0", "summary": "宝塔安装的 nginx（/www/server/nginx）",
         "feasibility": "migratable", "risk": null, "reason": null, "guidance": null, "processed": false, "suggestedOrder": 10,
         "credentialReady": null, "detail": { "envType": "nginx", "binaryPath": "/www/server/nginx/sbin/nginx", "configRoot": "/www/server/nginx/conf", "dataDir": null, "serviceUnit": "nginx", "running": true, "conflictsWithStandard": false } } ],
       "snapshots": { "count": 0, "keep": 3, "pruneNeeded": false }, "runningTaskId": null, "scannedAt": "2026-12-25T08:00:00Z" }
     ```

2. **GET /migration/preview/detail**
   - query：`{itemId: string}`（必填；空/超长 → MIG_001）。
   - 处理：平台校验 → 实时扫描 + 判定 → 按 itemId 定位（不存在 → MIG_002，提示实况已变化请刷新清单）；返回单项与 `runningTaskId`。
   - 响应 data：`{item: MigrationItem, runningTaskId: number|null, scannedAt: string}`。
   - 审计：—（查看类）。
   - 错误：MIG_001 / MIG_002 / MIG_023 / MIG_024 / AUTH_001/002/008 / RATE_LIMITED。
   - 说明：重新扫描即再次调用 `preview/list`（无独立 rescan 端点）；详情与列表项同源同形。

**跨接口复用规则**：两接口共用扫描/判定编排与 DTO 构造；`summary` 基于全量、`items` 为筛选后；`runningTaskId` 同一读取（`InFlight`）；`snapshots` 统计共用 BackupService。

#### 4.2.5 领域事件与集成

无 MQ、无领域事件。读取依赖（只读，不写）：宝塔磁盘配置/面板配置/SQLite（只读）；本机服务/进程/监听实况；提供方既有登记/纳管实况（site-mgmt 站点/证书、database-mgmt 实例、env-mgmt 环境、cron-backup 计划任务、firewall 规则、docker-mgmt 容器/Compose、app-mgmt Node 项目——经既有读契约/服务方法，无写入）；`MigrationTaskRepo.InFlight`；文件系统快照目录统计。出站写：无（审计不写）。

### 4.3 标准版切换（migration_task 聚合上的动作 + 预检投影）

#### 4.3.1 领域模型

**表结构组合**：无新表——复用 `migration_task`（`action=switch_standard` / `switch_standard_rollback`，`target_service`=env_type，`items`=目标服务与计划步骤快照，`item_results`=分步结果，`failed_stage`/`error`/`output_tail`）；切换候选列表与预检计划为实时投影/计算结果（不落库，D-09）。

**切换目标与支持矩阵**（编译期常量 `MIGRATION_SWITCH_SUPPORTED_SERVICES`）：

| service（env_type） | 说明 | 首批平台 |
|-------------------|------|---------|
| nginx | 宝塔装 nginx → 发行版 nginx | Debian/Ubuntu（apt）；RHEL 系按 env-mgmt 支持矩阵评估（不具备 → unsupported） |
| mysql | MySQL 或 MariaDB（`candidate.engine` 标注 mariadb） | 同上 |
| redis | Redis | 同上 |
| php_fpm | PHP-FPM（多版本可由计划步骤择一/逐版本处理，D-03 规则） | 同上 |
| mongodb | MongoDB | 同上 |
| node | Node.js（含 PM2 随装；Node 项目归 app-mgmt） | 同上 |

**预检计划（`switch/preview` 响应；过程数据，不落库）**：`conclusion=migration_switch_conclusion`；`plan.steps[]` 每步 `{step, title, description, impact, verifyPoint, reversible}`——固定步骤码 `MIGRATION_SWITCH_STEPS`：`backup`（备份配置与数据）→ `stop_bt`（停止宝塔版服务并禁用自启，保留二进制与配置）→ `install_standard`（经 env-mgmt 包管理器通道安装标准版；不触发 bootstrap）→ `map_config`（配置/数据目录映射，保留宝塔原配置备份）→ `verify`（配置校验/服务运行/端口监听/已纳管对象可用性）→ `register`（切换环境登记来源为标准版）；缺省 `downtimeHint`/`rollbackPlan` 为可读说明；`reversible` 标注该步骤在失败/回滚时是否可逆（`map_config` 若涉及不可逆数据目录转换 → `reversible=false` 且 `conclusion=manual`/`unsupported`，D-10 拒绝自动回滚）。

**任务内嵌 JSON 约定**：
- `items`（switch_standard）：`[{itemId:null, category:null, kind:"env_service", name:"nginx", sourcePath:"/www/server/nginx/sbin/nginx", service:"nginx", fromVersion:"1.24.x", targetVersion:"1.24.x", detail:"steps=backup,stop_bt,install_standard,map_config,verify,register; dataDirMode=reuse"}]`（单条）。
- `items`（switch_standard_rollback）：同上（目标服务快照）。
- `item_results`：按步骤逐条 `{itemId:null, step:"backup", category:null, kind:"step", name:"备份配置与数据", result:"succeeded"|"failed"|"skipped"|"manual", reason:null, providerRef:null, rollbackResult:null}`（按固定步骤顺序）。

**不变量**：I-18 **备份先于变更**（switch_standard 的 `backup` 先于 `stop_bt`/`install_standard`，失败即中止且无变更，与 I-04 同语义）；I-19 **失败自动回滚**（任一步失败按逆序自动回滚 + `failed_stage`/`autoRolledBack` 如实记录）；I-20 **不触发 env-mgmt 安装后配置就绪引导**（经 env-mgmt OHS 显式声明标准版切换场景，B.2-2）；I-21 **登记来源切换/恢复**（切换成功后环境登记来源为标准版；切换回滚成功后恢复「外部（宝塔装）」）；I-22 **停用不删除、不批量**（停用宝塔版服务不删除其二进制与配置目录；单服务单任务逐服务确认，不批量自动切换）。

**领域服务**：SwitchService（候选列表：env-mgmt 外部环境登记 + 实况；预检：支持矩阵/版本差异/配置与数据兼容/影响面/端口/空间/停机窗口/回滚点；结论）；SwitchWorker（六步执行 + 自动回滚）；复用 TaskService/BackupService/ProviderGateway。

#### 4.3.2 状态模型

**复用 `migration_task_status` 五态机**（无独立状态机）：switch_standard 与 switch_standard_rollback 任务 `pending → running → succeeded / failed`（不产生 `partial`；多步失败先自动回滚再定格 `failed`，`failed_stage` 记失败步骤或 `auto_rollback`）。`migration_switch_conclusion` 为读时预检结论（非状态机，见 4.1.2 辨析）。

#### 4.3.3 子流程设计

无子流程（分步执行为同一任务执行链；失败自动回滚为任务失败处理步骤，非独立聚合/子流程）。

#### 4.3.4 接口设计

**接口清单（switch 资源 4 个接口）**：

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /migration/switch/list | GET | admin+readonly（migration.view） | 已接管外部宝塔装服务候选（FR-14） |
| /migration/switch/preview | GET | admin+readonly（migration.view） | 标准版切换预检与计划（FR-14；只读） |
| /migration/switch/apply | POST | admin（migration.manage）+CSRF | 标准版切换执行（FR-15；异步任务） |
| /migration/switch/rollback | POST | admin（migration.manage）+CSRF | 标准版切换回滚（FR-16；异步任务） |

**接口详情**：

1. **GET /migration/switch/list**
   - 无参。处理：平台校验（MIG_023）→ 读取已接管外部宝塔装环境（env-mgmt 外部环境登记 OHS + 环境实况；仅 source=external_bt）→ 逐服务计算 `supported`（在 `MIGRATION_SWITCH_SUPPORTED_SERVICES` 且平台支持）与 `unsupportedReason`。
   - 响应 data：`{items: [{service: env_type, displayName: string, engine: string|null, version: string|null, running: boolean|null, installRoot: string|null, supported: boolean, unsupportedReason: string|null}], generatedAt}`；无候选 → `items: []`（code=0）。
   - 审计：—。错误：MIG_023 / AUTH_001/002/008 / RATE_LIMITED。
   - 示例：`{ "code": 0, "message": "ok", "data": { "items": [ { "service": "nginx", "displayName": "Nginx", "engine": null, "version": "1.24.0", "running": true, "installRoot": "/www/server/nginx", "supported": true, "unsupportedReason": null } ], "generatedAt": "2026-12-25T08:00:00Z" } }`

2. **GET /migration/switch/preview**
   - query：`{service: env_type}`（必填；非法枚举 → MIG_001）。
   - 处理：平台校验（MIG_023）→ 校验目标为已接管外部宝塔装服务（不满足 → MIG_010，data.reason）→ 实时预检（支持矩阵/版本差异/配置与数据映射/影响面/端口/空间/停机窗口/回滚点）→ 生成结论与计划（仅 conclusion=switchable 时 `plan` 非空；manual/unsupported 时 `plan=null` + `reasons` 列明）。
   - 响应 data：`{service, conclusion: migration_switch_conclusion, reasons: string[], currentVersion: string|null, targetVersion: string|null, supportedPlatform: boolean, plan: {steps: MigrationSwitchStep[], backupRequired: boolean, downtimeHint: string, rollbackPlan: string}|null, generatedAt}`。
   - 审计：—。错误：MIG_001 / MIG_010 / MIG_023 / AUTH_001/002/008 / RATE_LIMITED。
   - 示例（conclusion=switchable）：`{ "code":0,"message":"ok","data":{ "service":"nginx","conclusion":"switchable","reasons":[],"currentVersion":"1.24.0","targetVersion":"1.24.0","supportedPlatform":true,"plan":{ "steps":[{"step":"backup","title":"备份配置与数据","description":"备份宝塔 nginx 配置与站点配置","impact":"无（只读备份）","verifyPoint":"快照文件完整","reversible":true},{"step":"stop_bt","title":"停止宝塔版 nginx","description":"停止 /www/server/nginx 服务并禁用自启，保留二进制与配置","impact":"站点短暂中断","verifyPoint":"原服务已停止且二进制/配置保留","reversible":true},{"step":"install_standard","title":"安装发行版 nginx","description":"经环境管理包管理器通道安装标准版","impact":"磁盘写入；不触发安装后配置就绪","verifyPoint":"标准版已安装","reversible":true},{"step":"map_config","title":"映射配置与数据","description":"按计划映射配置根与站点配置","impact":"写入标准版配置根（保留宝塔原配置备份）","verifyPoint":"配置校验通过","reversible":true},{"step":"verify","title":"启动并校验","description":"启动标准版并校验端口/站点/已纳管对象","impact":"服务切换为标准版运行","verifyPoint":"服务 active、端口监听、站点可用","reversible":true},{"step":"register","title":"切换环境登记来源","description":"环境登记由外部（宝塔装）切换为标准版","impact":"环境页来源变更","verifyPoint":"环境实况显示标准版","reversible":true} ], "backupRequired":true,"downtimeHint":"预计中断 30~120 秒（以实际安装耗时为定）","rollbackPlan":"任一步失败自动回滚到宝塔版；成功后可在任务详情发起人工回滚" },"generatedAt":"2026-12-25T08:00:00Z" } }`（JSON 示例为单行压缩形式，实际下发布局不限）。

3. **POST /migration/switch/apply**
   - 请求体：`{service: env_type}`（必填；非法 → MIG_001）。
   - 校验：参数 → 平台（MIG_023）→ 在途互斥（MIG_004）→ 目标为已接管外部宝塔装服务且平台/服务支持（MIG_010）→ 实时预检结论必须 `switchable`（manual → MIG_011，unsupported → MIG_010）。
   - 处理（同事务）：INSERT `migration_task`（action=switch_standard，status=pending，source=web，target_service=service，items=目标与计划步骤快照）→ 写 `migration_switch_started` 审计 → 提交后启动 worker（D-09 六步 + 失败自动回滚）。
   - 响应 data：`{taskId: number, status: "pending"}`。
   - 审计：`migration_switch_started`；终态 `migration_switch_finished`。
   - 错误：MIG_001 / MIG_004 / MIG_010 / MIG_011 / MIG_023 / AUTH_001/002/003/008 / RATE_LIMITED。
   - 示例：`{ "code":0,"message":"ok","data":{ "taskId":20,"status":"pending" } }`

4. **POST /migration/switch/rollback**
   - 请求体：`{service: env_type, uninstallStandardPackage?: boolean}`（`uninstallStandardPackage` 可选，缺省 false=停用并解除标准版登记、保留包与配置；true=按确认卸载标准版包但不删业务数据）。
   - 校验：参数 → 平台（MIG_023）→ 在途互斥（MIG_004）→ 该服务当前为「标准版」登记状态（否则 MIG_013）→ 存在成功的最近一次 `switch_standard` 任务（否则 MIG_006）且切换步骤全部可逆/未发生不可自动回滚变更（否则 MIG_014）。
   - 处理（同事务）：INSERT `migration_task`（action=switch_standard_rollback，status=pending，source=web，target_service=service，related_task_id=原 switch 任务 id，items=目标服务快照）→ 写 `migration_switch_rollback_started` 审计 → 提交后启动 worker（D-10）。
   - 响应 data：`{taskId: number, sourceTaskId: number, status: "pending"}`。
   - 审计：`migration_switch_rollback_started`；终态 `migration_switch_rollback_finished`。
   - 错误：MIG_001 / MIG_004 / MIG_006 / MIG_013 / MIG_014 / MIG_023 / AUTH_001/002/003/008 / RATE_LIMITED。

**跨接口复用规则**：候选列表与预检共用 SwitchService 支持矩阵；apply/rollback 复用任务创建/互斥/审计/worker 框架；switch 任务通过 `task/list` / `task/detail` 观测（`targetService`、`itemResults[].step`、`failedStage`、`outputTail`）；失败阶段与错误文本按 D-14。

#### 4.3.5 领域事件与集成

无 MQ/领域事件。出站集成：env-mgmt 外部环境登记/来源查询（B.2-1）、包管理器通道复用（B.2-2，且不触发 bootstrap）、环境实况读（既有）；service-mgmt SysdGateway（停止/启动/自启服务）；site-mgmt / database-mgmt / app-mgmt / cron-backup 只读影响面与校验；account-auth 审计；文件系统配置/数据映射与备份；本机命令参数数组（R-08）。提供方契约见 §4.5。

### 4.4 宝塔残留清理（migration_task 聚合上的动作 + 清理预览投影）

#### 4.4.1 领域模型

**表结构组合**：无新表——复用 `migration_task`（`action=cleanup` / `cleanup_restore`，`items`=清理目标快照，`cleanup_manifest`=清理清单 JSON，`item_results`=逐项结果，`failed_stage`/`error`/`output_tail`）；清理预览为实时投影（不落库，D-11）。

**清理预览（`cleanup/preview` 响应；不落库）**：

- `items[]`：`{itemId, kind: migration_cleanup_kind, name, path: string|null, service: string|null, sizeBytes: number|null, description, cleanable: boolean, blockReason: string|null}`——可清理对象：宝塔面板服务（`service`：停用与自启移除）、开机自启项（`autostart`）、面板程序与配置/日志目录（`directory`：如 `/www/server/panel` 及面板自身数据）、面板级计划任务（`cron`）等；`cleanable=false` 时 `blockReason` 说明（如被依赖阻断/受保护）。
- `protectedItems[]`：`{kind: string, path: string, reason: string}`——不清理对象：`MIGRATION_PROTECTED_CLEANUP_PATHS`（`/www/server/nginx`、`/www/server/mysql`、`/www/server/php`、`/www/server/data`、`/www/server/mongodb` 等在用服务与数据目录）+ 站点根目录动态保护（取自站点实况）；`kind` 为编译期常量（`service_dir` / `site_root` / `data_dir` 等，非枚举池）。
- `dependencyCheck`：`{blocked: boolean, findings: [{kind: string, name: string, reason: string}]}`——未迁移依赖检测（计划任务/证书续期脚本引用宝塔路径、站点配置引用、仍未切换的外部环境、仍未迁移项等）；`kind` 编译期常量（`cron_ref` / `cert_renewal_ref` / `site_config_ref` / `external_env` / `read_failed`（读取面板既有登记实况失败，保守阻断）/ `node_project_ref`（Node 项目尚未接管）等）；读取失败保守 `blocked=true` 并标注原因。
- 其他：`defaultKeep: true`；`confirmPhrase: "清理宝塔残留"`（服务端权威常量）；`quarantineAvailable: boolean` + `quarantineReason: string|null`（隔离目录可写/空间/路径校验）；`scannedAt`。

**清理清单（`cleanup_manifest` 值对象，与 `{隔离目录}/manifest.json` 同内容）**：

```json
{ "quarantineDir": "{面板数据目录}/migration-quarantine/23",
  "entries": [ { "itemId": "cleanup:service:bt-panel", "kind": "service", "name": "宝塔面板服务",
                 "originalPath": "/etc/init.d/bt", "quarantinePath": "bt-init",
                 "sizeBytes": 1024,
                 "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
                 "movedAt": "2026-12-25T08:20:00Z",
                 "serviceActiveBefore": true, "autostartEnabledBefore": true } ],
  "cleanedAt": "2026-12-25T08:20:00Z", "operator": "admin" }
```

**`sha256` 摘要口径（P2，`cleanup_manifest` 条目与 `manifest.json` 同内容）**：①**文件**（`service` / `autostart` / `cron` 等单文件条目）= 文件内容 SHA-256 小写 hex（64 位）；②**目录**（`directory` 条目）= 文件树摘要：递归列出目录下全部普通文件（不跟随符号链接），按相对路径 UTF-8 字节序升序排序，逐行拼接 `<相对路径>\t<文件内容 SHA-256 小写 hex>\n`（相对路径以 `/` 分隔、无前导 `./`，UTF-8 无 BOM），对该串计算 SHA-256 小写 hex；③**空目录**（无普通文件）= 空串的 SHA-256（`e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`）；④清理移动前计算并记录、跨文件系统复制后校验目标摘要一致；恢复前置按清单对隔离目录条目重算并比对，不符 → 拒绝恢复（`MIG_020`）；执行中不一致 → 该项 failed（`MIG_022`）；不新增错误码。

**执行与恢复语义（D-11/D-12）**：cleanup worker = 停用宝塔面板服务并移除开机自启（SysdGateway，R-08 参数数组）→ 将面板程序与残留**移动**（非删除；同文件系统 rename 优先，跨文件系统复制+校验摘要+删除源）到 `{面板数据目录}/migration-quarantine/{taskId}/`，写入 `manifest.json`；逐项结果 `migration_item_result`；`cleanup_manifest` 与 manifest 同内容定格（含每项 `sha256`）；**受保护路径永不触碰**；部分移动失败 → partial 如实；失败/中止保留已移动项可恢复。cleanup_restore worker = 按清理清单（`itemIds` 子集或全部）从隔离目录还原到原路径（**恢复前按清单逐项重算 `sha256` 校验，不符 → 拒绝恢复 MIG_020；执行中校验不一致 → 该项 failed（MIG_022 文本）**）→ 恢复面板服务自启（是否启动服务尊重 `serviceActiveBefore` 并如实说明）→ 逐项结果；隔离目录不自动删除。

**不变量**：I-23 **移动而非删除**（禁止对残留执行删除语义；仅移动/还原）；I-24 **受保护路径不可触碰**（`MIGRATION_PROTECTED_CLEANUP_PATHS` + 站点根目录 + 在用服务目录/业务数据，任何清理/恢复不写入）；I-25 **依赖阻断**（`dependencyCheck.blocked=true` 时 cleanup/apply 拒绝 MIG_016）；I-26 **清单一致与 sha256 校验**（`cleanup_manifest` 与 `manifest.json` 同内容；每项含 `sha256`——文件=内容 SHA-256 hex、目录=按相对路径 UTF-8 字节序排序的文件树摘要、空目录=空串 SHA-256（规范化算法见 §4.4.1）；移动前计算记录、跨文件系统复制后校验目标摘要；恢复前置按清单重算校验不符 → MIG_020、执行中不符 → MIG_022；不新增错误码）；I-27 **隔离目录不自动删除**；I-28 **确认短语服务端校验**（`confirmText == confirmPhrase`，服务端权威，前端输入框只是 UX）；I-29 **原路径冲突不覆盖**（`cleanup_restore` 原路径已存在 → MIG_021 拒绝或需人工，缺省不覆盖）。

**领域服务**：CleanupService（预览：可清理/受保护/依赖检测/隔离目录校验/确认短语下发）、CleanupWorker（执行：停用服务+移除自启+移动到隔离目录+清单）、CleanupRestoreWorker（恢复：清单校验+冲突预检+回迁+自启恢复）；复用 TaskService/ProviderGateway/文件系统注入面。

#### 4.4.2 状态模型

**复用 `migration_task_status` 五态机**（无独立状态机）：cleanup / cleanup_restore 任务 `pending → running → succeeded / partial / failed`；清理项/恢复项结果用 `migration_item_result`；清理预览阻断结论/可清理结论为读时派生；无独立清理条目状态机。

#### 4.4.3 子流程设计

无子流程（清理与恢复均为同一任务执行链；隔离目录不自动删除、无定时清理调度）。

#### 4.4.4 接口设计

**接口清单（cleanup 资源 3 个接口）**：

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /migration/cleanup/preview | GET | admin+readonly（migration.view） | 宝塔残留清理预览（可清理/受保护/依赖检测/确认短语/隔离目录可用性；FR-17） |
| /migration/cleanup/apply | POST | admin（migration.manage）+CSRF | 残留清理执行（确认短语 + 勾选项 → 异步任务；FR-18） |
| /migration/cleanup/restore | POST | admin（migration.manage）+CSRF | 残留清理恢复（按清理清单迁移回原路径并恢复自启；FR-19） |

**接口详情**：

1. **GET /migration/cleanup/preview**
   - 无参。处理：平台校验（MIG_023）→ 读取宝塔残留对象（S-92 扫描）、已接管环境/站点/计划任务/Node 项目实况 → 计算可清理对象（`cleanable`/`blockReason`）、受保护对象、依赖检测、隔离目录可用性（`MIGRATION_QUARANTINE_ROOT` 可写/空间/路径合法）→ 回填 `confirmPhrase`、`defaultKeep=true`。
   - 响应 data：`MigrationCleanupPreviewData`（4.4.1 / 3.5）。
   - 审计：—。错误：MIG_023 / MIG_024 / AUTH_001/002/008 / RATE_LIMITED。
   - JSON 示例：
     ```json
     { "code":0,"message":"ok","data":{ "items":[ { "itemId":"cleanup:directory:/www/server/panel","kind":"directory","name":"宝塔面板程序目录","path":"/www/server/panel","service":null,"sizeBytes":123456,"description":"宝塔面板程序、配置与日志目录","cleanable":true,"blockReason":null } ], "protectedItems":[ { "kind":"service_dir","path":"/www/server/nginx","reason":"已被接管在用的服务目录，不清理" } ], "dependencyCheck":{ "blocked":false,"findings":[] }, "defaultKeep":true, "confirmPhrase":"清理宝塔残留", "quarantineAvailable":true, "quarantineReason":null, "scannedAt":"2026-12-25T08:10:00Z" } }
     ```

2. **POST /migration/cleanup/apply**
   - 请求体：`{itemIds: string[], confirmText: string}`（`itemIds` 非空 1~200；`confirmText` 必填字符串）。
   - 校验：参数（MIG_001）→ 平台（MIG_023）→ 在途互斥（MIG_004）→ 确认短语 `confirmText == confirmPhrase`（否则 MIG_017，不执行）→ 实时清理预览复算：依赖检测 `blocked=true` → MIG_016（data.findings）；`itemIds` 含不可清理/不存在项 → MIG_018（data.items）；隔离目录不可用 → MIG_025。
   - 处理（同事务）：INSERT `migration_task`（action=cleanup，status=pending，source=web，items=勾选清理目标快照）→ 写 `migration_cleanup_started` 审计 → 提交后启动 worker（D-11）。
   - 响应 data：`{taskId: number, status: "pending"}`。
   - 审计：`migration_cleanup_started`；终态 `migration_cleanup_finished`。
   - 错误：MIG_001 / MIG_004 / MIG_016 / MIG_017 / MIG_018 / MIG_023 / MIG_025 / AUTH_001/002/003/008 / RATE_LIMITED。
   - 示例：`{ "code":0,"message":"ok","data":{ "taskId":23,"status":"pending" } }`

3. **POST /migration/cleanup/restore**
   - 请求体：`{taskId: number, itemIds?: string[]}`（`taskId` 为 cleanup 任务 id；`itemIds` 可选，缺省=全部清理项）。
   - 校验：参数（MIG_001）→ 平台（MIG_023）→ 在途互斥（MIG_004）→ 源任务存在（MIG_005）→ `action=cleanup` 且终态 succeeded/partial（MIG_006）→ 隔离目录与 `manifest.json` 存在/可读、与任务 `cleanup_manifest` 一致且按清单重算条目 `sha256` 校验通过（不符 → MIG_020）→ 选定项原路径无冲突且可写/空间足够（MIG_021，缺省拒绝不覆盖）。
   - 处理（同事务）：INSERT `migration_task`（action=cleanup_restore，status=pending，source=web，related_task_id=cleanup 任务 id，items=选定恢复项快照）→ 写 `migration_cleanup_restore_started` 审计 → 提交后启动 worker（D-12）。
   - 响应 data：`{taskId: number, sourceTaskId: number, status: "pending"}`。
   - 审计：`migration_cleanup_restore_started`；终态 `migration_cleanup_restore_finished`。
   - 错误：MIG_001 / MIG_004 / MIG_005 / MIG_006 / MIG_020 / MIG_021 / MIG_023 / AUTH_001/002/003/008 / RATE_LIMITED。

**跨接口复用规则**：cleanup/preview 与 cleanup/apply 共用同一预览计算（apply 实时复算校验，避免过期预览）；cleanup/restore 复用清单一致性与冲突预检；任务读取/互斥/审计/错误文本复用 4.1 框架；受保护路径与依赖检测逻辑复用 CleanupService。

#### 4.4.5 领域事件与集成

无 MQ/领域事件。出站集成：service-mgmt SysdGateway（停用/启动宝塔面板服务与自启移除/恢复）；本机文件系统（迁移/回迁、manifest 读写、受保护路径校验；全部经注入面）；依赖检测只读：cron-backup（计划任务引用宝塔路径）、site-mgmt（站点配置引用/证书续期脚本）、env-mgmt（外部宝塔装环境在用）、app-mgmt（Node 项目）、预览扫描（未迁移项）；account-auth 审计。无外部网络（R-09）。

### 4.5 跨模块消费契约（进程内 OHS，B.2-1~B.2-9 已同步登记）

> 以下为**迁移侧（消费方）契约登记**；**B.2-1~B.2-9 已于 2026-12-25 在 8 个提供方模块 API 文档同步登记（Gate 1 W-05 用户拍板）**：env-mgmt v1.14（B.2-1/B.2-2）、site-mgmt v3.7（B.2-3）、database-mgmt v2.11（B.2-4）、cron-backup v2.6（B.2-5）、firewall v1.3（B.2-6）、app-mgmt v1.10（B.2-7）、account-auth v2.13（B.2-8）、panel-core v3.9（B.2-9）；以提供方文档条款为准。全部为进程内调用（非 HTTP、非 MQ），main 装配注入；Go 包依赖方向为单向 migration → 提供方（提供方不 import migration）；调用失败按项如实记录（不虚构成功）。

| 编号 | 提供方 | 契约登记（Go 风格；以提供方文档条款为准） | 迁移侧调用点 | 回滚/失败语义 |
|------|--------|-------------------------------------|-------------|--------------|
| B.2-1 | env-mgmt | `ExternalEnvRegistry { RegisterExternalEnv(ctx, ExternalEnv) error; RemoveExternalEnvRegistration(ctx, envType, installRoot string) error; ListExternalEnvs(ctx) ([]ExternalEnv, error) }`；`ExternalEnv{EnvType env_type, Engine string, BinaryPath, ConfigRoot, DataDir, ServiceUnit, Version, InitMode string, Source string /* external_bt / standard */}` | apply 阶段① 外部环境登记；switch/list 候选；switch/apply 成功切换来源；switch/rollback 恢复来源 | 幂等（同 envType+installRoot 已登记跳过/按规则更新）；回滚调 RemoveExternalEnvRegistration（仅撤销本次迁移登记，不删文件/服务）；已同步登记（api-env-mgmt.md v1.14 增量 v1.14 §A） |
| B.2-2 | env-mgmt | `StandardPackageGateway { InstallStandardEnv(ctx, envType env_type, opts StandardInstallOptions) error; CandidateVersion(ctx, envType env_type) (string, error); UninstallStandardEnv(ctx, envType env_type) error }`（`StandardInstallOptions{SkipPostInstallBootstrap: true}` 或等价语义；经 apt/dnf 与仓库代配；安装/卸载步骤独立超时 600s） | switch/preview 预检读取标准版候选版本（`CandidateVersion`，失败/空 → conclusion=manual）；switch/apply 步骤 `install_standard`；switch/rollback 且 `uninstallStandardPackage=true` 步骤 `handle_standard`（及 switch/apply 失败回滚 `install_standard` 失败步骤清理）调用 `UninstallStandardEnv` | **不触发 C-14-04 安装后配置就绪引导**；`CandidateVersion` 只读（失败按预检如实记 manual 原因，不虚构版本）；`UninstallStandardEnv` 仅在请求显式 `uninstallStandardPackage=true` 或回滚未完成的 `install_standard` 时调用（不删业务数据/配置）；失败由 SwitchWorker 自动回滚；包与配置保留不删业务数据；已同步登记（api-env-mgmt.md v1.14 增量 v1.14 §B） |
| 既有 | env-mgmt | 环境实况读契约（`EnvStatus`/环境清单，既有签名以 api-env-mgmt 为准） | 扫描冲突检测、switch 候选与前置读取 | 只读；读取失败 conservative |
| B.2-3 | site-mgmt | `NginxAdoptionSourceRegistry { RegisterNginxAdoptionSource(ctx, NginxAdoptionSource) error; RemoveNginxAdoptionSource(ctx, confRoot string) error }`；`NginxAdoptionSource{BinaryPath, ConfRoot, VhostDir, CertDir, Source string}` | apply 阶段② 登记宝塔 nginx 二进制与配置根（触发存量导入与证书识别） | 不改写/不复制配置；回滚撤销登记（不删文件）；存量导入/加载识别/证书识别（既有 S-26/S-68/C-10-01）由提供方消费；已同步登记（api-site-mgmt.md v3.7 增量 v3.7） |
| B.2-4 | database-mgmt | `ExternalInstanceRegistry { RegisterExternalInstance(ctx, ExternalInstanceRegistration) (InstanceRegistrationResult, error); RemoveExternalInstanceRegistration(ctx, engine, identityKey string) error }`；`InstanceRegistrationResult{Status string /* registered / already_exists / credential_missing / unreachable */, InstanceID int64, Reason string}`；凭据字段仅内存态传入、提供方加密落库 | apply 阶段③ 登记 MySQL/MariaDB/MongoDB/Redis 实例与凭据 | 幂等（同 identity 已存在跳过/按规则更新）；凭据缺失/验证失败 → manual；回滚仅移除本次迁移登记与凭据（不删数据/不动既有纳管）；已同步登记（api-database-mgmt.md v2.11 增量 v2.11） |
| B.2-5 | cron-backup | `BtCronImporter { ImportBtCronJobs(ctx, []BtCronImport) ([]CronImportResult, error); RemoveImportedCronJob(ctx, signature string) error }`；`BtCronImport{Mode string /* adopt_existing / import_panel_task */, Name, Expr, Command, Remark, Signature string, DependsOnPanelPath bool}`；`CronImportResult{ItemID, Result, TaskSignature, Reason}` | apply 阶段④ 计划任务接管/导入 | 幂等按签名；既有 root crontab 宝塔条目只补来源/元数据不重复写入；回滚只移除本次导入创建的条目（既有条目仅撤销标注）；`cron_source` 不扩值；已同步登记（api-cron-backup.md v2.6 增量 v2.6） |
| B.2-6 | firewall | `BtFirewallRuleImporter { ImportBtFirewallRules(ctx, []BtFirewallRule) ([]FirewallRuleImportResult, error); RemoveImportedFirewallRules(ctx, []FirewallRuleRef) error }`；`BtFirewallRule{PortRange, Protocol, Source, Action string}` | apply 阶段④ 防火墙规则导入 | 后端能力内幂等；不可映射 → manual 不删除原规则；命中面板端口沿用 S-44-03 保护；回滚移除本次导入规则（不删既有等价规则）；已同步登记（api-firewall.md v1.3 增量 v1.3） |
| B.2-7 | app-mgmt | `NodeProjectAdopter { AdoptNodeProject(ctx, BtNodeProject) (NodeProjectAdoptionResult, error); ReleaseNodeProjectAdoption(ctx, name string) error }`；`BtNodeProject{Name, ProjectDir, NodeVersion, StartCommand string, Port int, Domains []string, PM2ProcessName string}` | apply 阶段① Node 项目接管登记 | 接管既有 PM2 进程（不重复启动/不重装依赖）；PM2 不可识别 → manual；回滚撤销本次登记（保守不删项目目录/不停已确认既有进程）；已同步登记（api-app-mgmt.md v1.10 增量 v1.10） |
| 既有 | docker-mgmt | 容器/Compose 既有读契约（容器列表/Compose 项目识别，S-45/S-46/S-50） | 扫描呈现、执行确认已纳管 | 只读；不重复登记、不启停容器 |
| 既有共享 | service-mgmt | `SysdGateway`（状态查询/Start/Stop/Restart/Enable/Disable，既有资产） | 宝塔服务状态/启停；标准版切换停止/启动；清理停用面板服务/移除自启/恢复 | 进程内适配器共享（非模块调用）；参数数组 R-08；失败如实 |
| B.2-8 | account-auth | 权限目录新增 `migration.view`（view）/ `migration.manage`（manage，蕴含 `migration.view`；非保留）与审计动作码字典 13 码登记 | 全部面板接口权限守卫与审计 | **已同步登记**（api-account-auth.md v2.13 增量 v2.13：权限目录 38→40、readonly 15→16 查看键、审计字典 246→259） |
| B.2-9 | panel-core | 菜单登记（Key `migration`、Permission `migration.view`、Title `迁移`、Path `/migration`、Icon `swap`、Order 860、Visibility [admin,readonly]）；`dougong migrate-bt` CLI 子命令挂载（main.go 白名单 + cli.go 分发） | 全部面板页面与 CLI | **已同步登记**（api-panel-core.md v3.9 增量 v3.9：菜单登记 + `dougong migrate-bt` 8 子命令挂载）；路由与菜单挂载与前端路由 `/migration` 一致 |

## 5. 模块清单汇总

### 5.1 对外服务清单（HTTP 接口）

本模块无对外 OHS 服务契约；对外仅 13 个 HTTP 接口（消费方=前端迁移页 admin/readonly 与 CLI 复用 service 层）：

| # | 接口 | 方法 | 消费方 | 契约要点 |
|---|------|------|--------|---------|
| 1 | GET /migration/preview/list | GET | 前端迁移页（两角色） | 实时只读扫描 + 三分类判定 + 过滤 + 快照统计 + 在途 taskId；不落库 |
| 2 | GET /migration/preview/detail | GET | 前端迁移页（两角色） | 按 itemId 实时定位单项详情；MIG_002 提示刷新 |
| 3 | POST /migration/task/apply | POST | 前端迁移页（admin） | 勾选校验（MIG_003）+ 互斥（MIG_004）+ 创建 apply 任务（pending）+ 审计；异步执行 |
| 4 | GET /migration/task/list | GET | 前端迁移页（两角色）/ CLI status | 任务列表（action/status 筛选 + 分页 + inFlightTaskId + 派生 followUp/rollbackable） |
| 5 | GET /migration/task/detail | GET | 前端迁移页（两角色）/ CLI status | 任务详情（逐项结果/分步结果/快照/清理清单/输出尾部/失败阶段；脱敏） |
| 6 | POST /migration/task/rollback | POST | 前端迁移页（admin）/ CLI rollback | apply 任务整批回滚（前置校验 + 回滚任务 + 审计） |
| 7 | GET /migration/switch/list | GET | 前端迁移页（两角色）/ CLI standard-switch list | 已接管外部宝塔装服务候选（supported/unsupportedReason） |
| 8 | GET /migration/switch/preview | GET | 前端迁移页（两角色）/ CLI standard-switch preview | 预检结论 + 切换计划（只读、不落库） |
| 9 | POST /migration/switch/apply | POST | 前端迁移页（admin）/ CLI standard-switch apply | 切换执行（预检必须 switchable；异步六步 + 失败自动回滚） |
| 10 | POST /migration/switch/rollback | POST | 前端迁移页（admin）/ CLI standard-switch rollback | 切换回滚（服务须为标准版；不可自动回滚拒绝） |
| 11 | GET /migration/cleanup/preview | GET | 前端迁移页（两角色）/ CLI cleanup 预览 | 可清理/受保护对象、依赖检测、确认短语、隔离目录可用性 |
| 12 | POST /migration/cleanup/apply | POST | 前端迁移页（admin）/ CLI cleanup 执行 | 确认短语服务端校验 + 清理项校验 + 依赖阻断 + 移动而非删除 |
| 13 | POST /migration/cleanup/restore | POST | 前端迁移页（admin）/ CLI cleanup-restore | 按清理清单还原原路径 + 恢复自启；冲突预检 |

**跨模块消费（出站 OHS）**：见 §4.5（B.2-1~B.2-9 已同步登记 + 既有复用）；**CLI 通道**：`dougong migrate-bt` 8 子命令复用 13 接口同一进程内 service（无 HTTP；详见 §3.6）。

### 5.2 SQL 清单（SQLite 侧，全部参数绑定）

| # | SQL | 场景 |
|---|-----|------|
| 1 | INSERT INTO migration_task (action,status,source,requested_by,target_service,related_task_id,items,created_at,updated_at) VALUES (?, 'pending', ?, ?, ?, ?, ?, ?, ?) | 创建任务（apply / rollback / switch_standard / switch_standard_rollback / cleanup / cleanup_restore；与互斥判定同事务，I-01/I-02） |
| 2 | SELECT id, action, status, source, requested_by, target_service, related_task_id, items, item_results, snapshot, cleanup_manifest, failed_stage, error, output_tail, created_at, updated_at, started_at, finished_at FROM migration_task WHERE id = ? | 任务详情（不存在 → MIG_005） |
| 3 | SELECT ... FROM migration_task WHERE (? = '' OR action = ?) AND (? = '' OR status = ?) ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ? | 任务列表（action/status 可选筛选 + 分页） |
| 4 | SELECT COUNT(*) FROM migration_task WHERE (? = '' OR action = ?) AND (? = '' OR status = ?) | 任务列表 total |
| 5 | SELECT ... FROM migration_task WHERE status IN ('pending','running') ORDER BY id DESC LIMIT 1 | 在途任务（互斥校验 / inFlightTaskId；I-01） |
| 6 | UPDATE migration_task SET status = 'running', started_at = ?, updated_at = ? WHERE id = ? AND status = 'pending' | worker 取出任务置 running（条件更新防重复执行） |
| 7 | UPDATE migration_task SET status = ?, item_results = ?, snapshot = ?, cleanup_manifest = ?, failed_stage = ?, error = ?, output_tail = ?, finished_at = ?, updated_at = ? WHERE id = ? AND status = 'running' | 终态定格（succeeded/partial/failed；与 finished 审计同事务，I-03/I-07） |
| 8 | UPDATE migration_task SET status = 'failed', failed_stage = 'interrupted', error = '面板重启中断', finished_at = ?, updated_at = ? WHERE status IN ('running','pending') | 启动恢复孤儿 running 任务与遗留 pending 任务（一并终态化防互斥死锁，I-01；D-03/D-04） |
| 9 | SELECT ... FROM migration_task WHERE related_task_id = ? AND action = ? ORDER BY id DESC LIMIT 1 | 后续任务查询（followUpTaskId / followUpDone / rollbackable 派生；I-10） |

> 事务边界：SQL#1 与 started 审计同事务；SQL#7 与 finished 审计同事务；SQL#8 与恢复审计（`migration_*_finished` failure，error=「面板重启中断」）同事务（SQL#8 覆盖 running 与遗留 pending 两种状态）；SQL#6 为单语句条件更新；列表/详情为只读查询。完整列清单以 4.1.1 与 5.3 为准（SQL#3/#4/#9 的 `...` 即表 4.1.1 全列）。

### 5.3 DDL

```sql
-- 049_migration_task.sql（迁移 049，migration D3 定稿）——迁移任务台账（migration_task 聚合根，单表）。
-- 纯建表，无外键；related_task_id 为同域弱引用（无 FK）。
-- 全机单迁移任务互斥由部分唯一表达式索引承载（D-03 / I-01）：status IN ('pending','running') 的行至多一条。
-- items / item_results / snapshot / cleanup_manifest 为 JSON 文本列（空数组 '[]' / 空串 ''）；凭据/私钥不入本表。
CREATE TABLE migration_task (
  id               INTEGER PRIMARY KEY AUTOINCREMENT,
  action           TEXT    NOT NULL CHECK (action IN ('apply','rollback','switch_standard','switch_standard_rollback','cleanup','cleanup_restore')),
  status           TEXT    NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','running','succeeded','partial','failed')),
  source           TEXT    NOT NULL DEFAULT 'web' CHECK (source IN ('web','cli')),
  requested_by     TEXT    NOT NULL,
  target_service   TEXT,
  related_task_id  INTEGER,
  items            TEXT    NOT NULL DEFAULT '[]',
  item_results     TEXT    NOT NULL DEFAULT '[]',
  snapshot         TEXT    NOT NULL DEFAULT '',
  cleanup_manifest TEXT    NOT NULL DEFAULT '',
  failed_stage     TEXT    NOT NULL DEFAULT '',
  error            TEXT    NOT NULL DEFAULT '',
  output_tail      TEXT    NOT NULL DEFAULT '',
  created_at       DATETIME NOT NULL,
  updated_at       DATETIME NOT NULL,
  started_at       DATETIME,
  finished_at      DATETIME
);
CREATE INDEX idx_migration_task_status ON migration_task(status);
CREATE INDEX idx_migration_task_created ON migration_task(created_at);
CREATE INDEX idx_migration_task_related ON migration_task(related_task_id);
CREATE UNIQUE INDEX idx_migration_task_inflight ON migration_task(status IN ('pending','running')) WHERE status IN ('pending','running');
```

**升级测试要求**：全新安装后表存在且为空；首次创建 pending 任务成功、第二条 pending/running 插入被 `idx_migration_task_inflight` 拒绝（互斥）；任务终态后新任务可创建；`status`/`action`/`source` CHECK 越界被拒；`related_task_id` 无 FK（源任务存在性由服务层校验）；既有库升级（048→049）不破坏其他表（纯建表）；重启恢复（running→failed）测试可执行。**迁移号占用**：049 由 migration 占用（迁移 049）；后续批次自 050 起；本模块零其他 DDL/迁移。

## 6. 更新记录

### 6.1 变更记录

| 版本 | 日期 | 变更类型 | 变更摘要 | 目标节号 |
|------|------|---------|---------|---------|
| v1.0 | 2026-12-25 | `initial` + `table_added` + `interface_added` + `state_added` + `enum_added` + `rule_added` | 首次生成（基于 prd-migration.md v1.0 / domain-model.md v1.38 / D1 三文档 v1.0；⚠️A1~A17 设计默认待用户复核）：13 个 HTTP 接口（读 7：preview/list·detail、task/list·detail、switch/list·preview、cleanup/preview；写 6：task/apply·rollback、switch/apply·rollback、cleanup/apply·restore）；1 表 DDL `migration_task`（迁移 049，纯建表 + 4 索引含全机单任务互斥部分唯一表达式索引）；26 错误码 MIG_001~026（全局唯一）；13 审计动作码；8 项 migration 枚举定稿引用（+ 既有枚举引用）；1 个状态机 migration_task_status 五态；21 项设计决策 D-01~D-21；前端调用契约 §3.5（13 API 函数 + TS 类型 + 错误处理/轮询）与 CLI 契约 §3.6（`dougong migrate-bt` 8 子命令 + 退出码）；跨模块 9 项待同步消费契约 §4.5；M1~M5 机械自检与 GL 逐条核查通过 | 1.3 / 3.1~3.6 / 4.1~4.5 / 5.1~5.3 / 6.4 / 6.5 |
| v1.0（Gate 1 修复轮，不升版本） | 2026-12-25 | `table_changed` + `interface_changed` + `rule_added` + `rule_changed` | Gate 1 FAIL 修复：P1 统一 `switch/rollback` 请求 `{service: EnvType, uninstallStandardPackage?: boolean}`（D-10 / §3.5 / §3.6 / §4.3.4 一致；+TS 请求类型 `MigrationSwitchApplyRequest` / `MigrationSwitchRollbackRequest`；CLI +`-uninstall-standard-package`）；P2 `cleanup_manifest` 条目 +`sha256`（D-11 / D-12 / §3.5 / §4.4.1 / I-26；文件/目录规范化算法与空目录规则；复用 MIG_020/MIG_022，不新增错误码）；W-01 snapshot DB JSON 形状与 task/detail DTO 只回 `fileCount`（§4.1.1 / §4.1.4）；W-02 `failed_stage` +`interrupted`（D-04 / §3.4 常量 `MIGRATION_FAILED_STAGE_INTERRUPTED` / §4.1.1）；W-04 与 domain-model 口径对齐；W-05 B.2-1~B.2-9 提供方已同步登记（§4.5 / D-21 / GL-020）；W-06 §6.5 GL-CHK2/CHK3 自评口径；W-07 用户复核确认 | 1.3 / 3.4 / 3.5 / 3.6 / 4.1.1 / 4.1.4 / 4.4.1 / 4.5 / 6.5 |
| v1.0（Gate 1 WARN 修复轮，不升版本） | 2026-12-25 | `rule_changed` | Gate 1 WARN 建议项修复：W-R1 §4.4.1 清理清单 JSON 示例条目补 `sha256`、§4.4.4 恢复前置校验补「按清单重算条目 `sha256` 校验（不符 → MIG_020）」；W-R2 回填已同步登记口径（D-16 审计码 / 1.5 权限键 / 3.2 / 3.3 / 4.2.1 审计标题 / 4.5 表头「契约登记」）；W-R3/W-R4 同步 PRD / FL / 聚合视图措辞（另见各文档） | 1.3 / 1.5 / 3.2 / 3.3 / 4.2.1 / 4.4.1 / 4.4.4 / 4.5 |
| v1.0（Gate 1 门控 WARN 修复轮 / 第 2 轮同步，不升版本） | 2026-12-25 | `rule_changed` + `interface_changed`（仅文档/语义同步，零新 HTTP/DDL/错误码/枚举） | 交付门控第 2 轮 WARN 修复与文档对齐：D-03/D-04/§4.1.5/§5.2 启动恢复含遗留 pending（`RecoverInFlight` 将 running 与遗留 pending 一并终态化）；§3.4 审计注记 `migration_snapshots_pruned` 仅在实际裁剪成功后写入；§3.4 常量 +`MIGRATION_FAILED_STAGE_SWITCH_ROLLBACK_STEPS` 与 §4.1.1 `failed_stage` 回滚步骤码（`stop_standard` / `restore_bt` / `handle_standard` / `register_bt`，与 `consts.go` 一致）；§4.4.1 依赖检测 kind +`read_failed` / `node_project_ref`；§4.5 B.2-2 补登 `CandidateVersion(ctx, envType) (string, error)` 与 `UninstallStandardEnv(ctx, envType) error` 及调用点/失败语义（与 `ports.go` 一致）；同步 §4.4.1 清理清单示例/恢复校验措辞、§4.1.5/§5.2 SQL#8 口径 | 1.3 / 3.4 / 4.1.1 / 4.1.5 / 4.4.1 / 4.4.4 / 4.5 / 5.2 |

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

### 6.4 机械自检表（M1~M5，Step 6 全文档核对）

| # | 机械自检项 | 结果 | 说明 |
|---|-----------|------|------|
| M1 | 章节结构完整（🔒 1.x / 2.x / 3.x / 4.x / 5.x / 6.x 齐备） | ✅ | 1.1~1.5 / 2（单聚合说明）/ 3.1~3.6 / 4.1~4.5 / 5.1~5.3 / 6.1~6.5 齐备；第 2 章为单聚合根说明（无跨聚合）；无子流程（4.1.3 / 4.2.3 / 4.3.3 / 4.4.3 注明） |
| M2 | 接口路径格式（`/domain/resource/action` 三段式） | ✅ 13/13 | 全部 `/migration/{preview\|task\|switch\|cleanup}/{action}`；无四段路径、无动词混排；示例 `GET /migration/preview/list`、`POST /migration/task/apply`、`POST /migration/cleanup/restore` |
| M3 | 枚举引用有定义且无重复 | ✅ | 8 项 migration 枚举（migration_item_category / migration_item_feasibility / migration_source_state / migration_task_action / migration_task_status / migration_item_result / migration_switch_conclusion / migration_cleanup_kind）均在 `04-business-enum.md` 定稿；env_type / db_engine / db_conn_mode / firewall_backend / container_status / cron_source / audit_action / audit_result / audit_source / panel_role 均引用既有定稿；3.4 表逐项列来源池；无内联重定义 |
| M4 | 未完成标记残留（🔒 章节无空模板待填项） | ✅ | 全文无空模板待填项、待办标记或未定标记；示例 JSON 中的 `…` 仅为省略示意（非契约字段） |
| M5 | 变更记录（6.1 含本次更新行） | ✅ | 6.1 含 v1.0 行（initial + table_added + interface_added + state_added + enum_added + rule_added，含目标节号）；6.2/6.3 在位 |

### 6.5 逐条核查（Step 6 全局模板合规 GL 逐条；结合 validation API 完整性清单与项目级裁剪）

| 编号 | 核查项 | 结果 | 证据 |
|------|--------|------|------|
| GL-001a | 文档头日期 ≥ 更新记录最新条目日期 | ✅ | 头部最后更新 2026-12-25 = 6.1 v1.0 日期 2026-12-25 |
| GL-001b | 必填章节存在且内容非空 | ✅ | 1~6 章全部非空（M1） |
| GL-002 | 选填/不填章节已注明跳过原因 | ✅ | 第 2 章单聚合根说明；无子流程在 4.1.3/4.2.3/4.3.3/4.4.3 注明；无标签池/无操作日志表在 4.1.1 注明；无 MQ/领域事件在 4.1.5/4.2.5/4.3.5/4.4.5 注明 |
| GL-003 | 混合模式声明与确认结果一致 | ✅ | D-17 MIXED 全自管声明；3.3 权限模型与 1.4 对象总览一致；无 manage_mode 字段 |
| GL-004 | 领域对象总览与第 4 章一一对应 | ✅ | 1.4 聚合根 migration_task + 迁移项结果 + 迁移前快照 + 清理清单 + 迁移项投影 ↔ 4.1/4.2/4.3/4.4（4.3/4.4 为同一聚合动作与对应投影） |
| GL-005 | 子流程与第 4 章一一对应 | ✅ | 无子流程（domain-model v1.38 第四部分；4.1.3/4.2.3/4.3.3/4.4.3 一致） |
| GL-006 | 关联领域对象与关联域调用一一对应 | ✅ | 无关联领域对象（domain-model v1.38 第五部分）；4.5 跨模块消费均为 OHS 消费/共享适配层（不持 ID）；4.1.5 关联域调用列明 |
| GL-007 | 第 3 章角色与第 4 章状态流转允许角色一致 | ✅ | 3.3 写接口 admin、读 admin+readonly、CLI 终端操作者；4.1.2 状态触发者 admin(web)/终端操作者(cli)；readonly 无状态变更 |
| GL-008 | 第 3 章依赖方与第 4 章领域事件消费方一致 | ✅ | 无 MQ/领域事件；3.2 依赖表与 1.5 上下文映射、4.5 跨模块消费一致（B.2-1~B.2-9 + 既有复用） |
| GL-009 | 接口路径全部为三级路径格式 | ✅ | 13/13 三段式（M2；D-01） |
| GL-010 | HTTP 方法统一 POST（通用模板）/ 项目级裁剪 | ✅（项目裁剪） | 项目既有约定读=GET 写=POST（backend-02 §3；3.1）；本模块读 7 GET + 写 6 POST；已在 3.1 与 D-01 登记项目偏差 |
| GL-011 | 响应格式统一 Result<T>（通用模板）/ 项目包络 | ✅（项目裁剪） | 项目统一包络 `{code,message,data}`（3.1/D-02；backend-02 §1 `msg` 偏差已在接口规约登记） |
| GL-012 | 写操作接口全部包含权限校验规则 | ✅ | 6 个 POST 均 `migration.manage` + CSRF（3.3 矩阵）；D-15；3.1 中间件链 |
| GL-013 | 状态定义与流转表完整（含触发与终态） | ✅ | 4.1.2 五态流转表（pending→running→succeeded/partial/failed；running→failed 重启恢复；终态不可逆）；D-04 |
| GL-014 | 不变量与接口校验一致 | ✅ | 4.1.1 I-01~I-12 + 4.2.1 I-13~I-17 + 4.3.1 I-18~I-22 + 4.4.1 I-23~I-29（共 29 项，编号唯一）与各接口前置校验/错误码对应（MIG_003/004/006/013/014/016/017/018/020/021/025/026 等） |
| GL-015 | 错误码全局唯一且与接口对应 | ✅ | MIG_001~026 全表 3.4；仓内 errcode 无 MIG_ 前缀占用（已核对 backend/internal/errcode 与既有 api 文档）；每接口错误列表指向 3.4；复用 AUTH_*/RATE_LIMITED |
| GL-016 | 错误码含权限拒绝/鉴权复用 | ✅ | 3.4 表尾 AUTH_001/002/003/008 + RATE_LIMITED 复用说明；3.3 矩阵每接口权限守卫 |
| GL-017 | DDL 与字段表/索引/约束一致 | ✅ | 5.3 DDL 与 4.1.1 字段表逐列一致（18 列）；4 索引（status/created/related/inflight 部分唯一表达式索引）；CHECK（action/status/source）与枚举池值一致 |
| GL-018 | 业务常量与接口/校验一致 | ✅ | 3.4 常量表（快照/隔离/确认短语/超时/上限/路径/步骤/支持服务）与 4.1~4.4 及 D-05/D-09/D-11/D-20 一致 |
| GL-019 | 审计动作码与接口/场景一致 | ✅ | 3.4 13 码表与 4.1.4/4.3.4/4.4.4 各写接口及终态/裁剪一致；D-16 |
| GL-020 | 跨模块契约与同步登记 | ✅ | 4.5 B.2-1~B.2-9 表 + 1.5 上下文映射 + 3.2 依赖表三处一致；D-21；**B.2-1~B.2-9 已于 2026-12-25 在 8 个提供方模块 API 文档同步登记（W-05，指向 api-env-mgmt v1.14 / api-site-mgmt v3.7 / api-database-mgmt v2.11 / api-cron-backup v2.6 / api-firewall v1.3 / api-app-mgmt v1.10 / api-account-auth v2.13 / api-panel-core v3.9）** |
| GL-021 | API 文档引用的所有枚举在枚举池有定义 | ✅ | 3.4 枚举表 18 行全部对应 `04-business-enum.md` 既有/定稿枚举；无未入池枚举（`kind`/`origin`/`source`/`step`/`failed_stage`/细化 `kind` 等为编译期常量，已在字段说明标注非枚举池） |
| GL-022 | 枚举池无重复定义 | ✅ | 8 项 migration 枚举在池中各一行；无重复标识；既有枚举仅引用不重定义 |
| GL-023 | 枚举字段取值与枚举池一致 | ✅ | 3.4 表列取值与池行逐值一致（MIG_* 八枚举；env_type 十值；db_engine 五值；db_conn_mode 两值；firewall_backend 三值；container_status 三值；cron_source 两值；audit_*；panel_role） |
| GL-024 | 枚举字段不内联定义新枚举 | ✅ | 所有枚举字段在 4.1~4.4 DTO/JSON 中仅引用 3.4 已列枚举；`kind`/`origin`/`detailed kind` 等标注为编译期常量（非业务枚举） |
| GL-026 | 所有枚举字段均来源于枚举池 | ✅ | 4.1.1 / 4.2.1 / 4.3.1 / 4.4.1 全部枚举字段均指向 3.4 表列出的池枚举 |
| GL-027 | 每个枚举引用标注来源池文件名+章节号 | ✅ | 3.4 枚举表含「来源池」列（`04-business-enum.md`；8 项 D2 定稿 + 既有定稿） |
| GL-028 | 系统/业务枚举引用指向正确池文件 | ✅ | 业务枚举均指 04-business-enum.md；公共枚举（HTTP/时间/分页约定）见 3.1/D-02，未误并入业务枚举池 |
| GL-029 | detail 接口 AO 含 withXxx 布尔开关（通用模板）/ 项目级裁剪 | ✅（N/A 项目裁剪） | 项目既有模块 detail 返回完整聚合 DTO（无 withXxx 开关约定，沿 api-env-mgmt/api-app-mgmt/api-k8s-mgmt）；本模块 task/detail 返回完整 `MigrationTaskDetail` |
| GL-030 | 主表查询不受开关影响 / 子表查询包裹（通用模板） | ✅（N/A 项目裁剪） | 本模块无子表（JSON 列内嵌），无 withXxx 开关；DTO 一次返回 |
| GL-031 | 主数据类含 options 接口（通用模板） | ✅（N/A 项目裁剪） | 本模块非主数据类；候选数据经 `switch/list` 与 `preview/list` 专用接口提供（3.3/4.2.4/4.3.4） |
| GL-032 | 枚举字典统一走 dict/batch（通用模板） | ✅（N/A 项目裁剪） | 项目枚举由编译期常量经前端 enums/类型共享与权限目录接口承载（无 dict/batch HTTP 端点约定，沿既有 15 模块）；本模块 8 枚举写入 `04-business-enum.md` 与前端类型 |
| GL-CHK | 接口/字段/错误码/枚举/常量交叉引用无悬空 | ✅ | 13 接口 ↔ 19 FR ↔ 8 枚举 ↔ 26 错误码 ↔ 13 审计码 ↔ 1 表/4 索引 ↔ 21 决策 ↔ 29 不变量 全部可互查；无空模板待填项；JSON 示例字段与 DTO 表一致 |
| GL-CHK2 | 前端调用契约与后端接口一致 | ✅ | §3.5 函数清单 13 项与 §4 接口一一对应（路径/方法/请求/响应 data 形状）；`migrationSwitchApply(body)` 请求 `{service: EnvType}`、`migrationSwitchRollback(body)` 请求 `{service: EnvType; uninstallStandardPackage?: boolean}`（缺省 false）与 §4.3.4（:792）及 PageSpec admin §4.4.2 / §5（:342-343、:439）完全一致（P1）；TS 请求类型 `MigrationSwitchApplyRequest` / `MigrationSwitchRollbackRequest` 与 DTO 一致；`MigrationCleanupManifestEntry.sha256: string` 与 §4.4.1 一致（P2）；只读=7 读函数、admin=13 函数；错误处理表覆盖全部同步拒绝码与执行期码 |
| GL-CHK3 | CLI 契约与 HTTP/service 行为一致 | ✅ | §3.6 8 顶层子动作覆盖 scan/preview/apply/rollback/status/standard-switch/cleanup/cleanup-restore；`standard-switch rollback` 的 `-uninstall-standard-package`（缺省 false）与 `uninstallStandardPackage` 字段一致（P1）；确认参数与退出口径与 D-19 / 3.3 / 4.x 一致；复用同一任务台账与互斥 |

> 本章 Step 5（逐章模板检查）已随撰写逐章执行：每章完成后核对 M1~M5 与 GL 项；Step 6 汇总结果全部 ✅；不合规项 0（无需返工）。Step 7 变更摘要=6.1 v1.0 行（首次生成，无旧版对比）。
