# Gate 1 验证报告 — 设计→代码门控（migration · 第 2 轮修复后复验）

**模块**：migration（宝塔面板 → 斗拱面板迁移，新模块）
**检查时间**：2026-12-25（第 2 轮修复后复验）
**API 文档版本**：api-migration.md v1.0（Gate 1 WARN 修复轮，不升版本）
**检查员**：设计门控检查员（工作流子代理；只查不改，仅写本报告并更新 INDEX.gates.gate1 / pipeline 条目）
**判定**：**WARN**（无阻断；原 FAIL P1/P2 与 W-01~W-07、W-R1~W-R4 均已闭环；4 项非阻塞建议 W-R5~W-R8 见「建议项」）
**编号源**：engine-rules.md G1-01~G1-11（唯一编号源）；validation SKILL Gate 1 三块清单为执行展开；design SKILL S1~S8 为阶段完成度预检（不混用编号）

**基线文档（本轮实读，2026-12-25 第 2 轮修复后）**：

| 产物 | 版本 / 位置 |
|------|-------------|
| D0 澄清 | d0-clarification-migration-2026-12-25.md（Q1~Q6）；d0-clarification-help-2026-12-25.md 为 help 模块 D0，不属 migration 范围，本 Gate 不评价 |
| D1 三文档 | business-arch-migration.md v1.0、application-arch-migration.md v1.0、function-list-migration.md v1.0；00-architecture/CHANGELOG.md（v1.0 + v1.1 修复轮）；聚合视图 business-arch.md v2.15 / function-list.md v2.16（均含 Gate 1 订正注记） |
| D2 PRD / 领域模型 | prd-migration.md v1.0（Gate 1 WARN 修复轮行 :445）；domain-model.md v1.38（Gate 1 修复轮 :680）；01-solution/04-business-enum.md（8 项 migration 枚举定稿；来源指针已更新） |
| D3 API | api-migration.md v1.0（Gate 1 WARN 修复轮，不升版本；:7/:998） |
| D4 交互 | interaction/admin/migration/migration.md、readonly/migration/migration.md v1.0（第 1 轮修复版，本轮未改动） |
| 提供方 API（B.2-1~9） | api-env-mgmt v1.14 / api-site-mgmt v3.7 / api-database-mgmt v2.11 / api-cron-backup v2.6 / api-firewall v1.3 / api-app-mgmt v1.10 / api-account-auth v2.13 / api-panel-core v3.9 |
| 领域视图 | doc-center.json（`_generated.generatedAt=2026-12-25T12:52:32.649Z`；16 domains；含「迁移（migration）（v1.38 追加）」） |

**本轮实跑方法与命令**（只读核对；Gate 1 为设计门控，未跑构建/测试）：

1. 通读第 2 轮改动文件：api-migration.md 全文关键段（表头/1.3/1.5/3.2/3.3/4.4.1/4.4.4/4.5/6.1/6.5）、PRD 变更行、function-list-migration.md、聚合视图 business-arch.md / function-list.md、CHANGELOG、domain-model 迁移段、枚举池、PageSpec、8 个提供方 API、INDEX、doc-center.json。
2. Python 内联交叉脚本（本轮 stdin 执行，UTF-8）实跑输出：
   - `paths 13`；`detail 13 actions 13 path/method eq True`；`funcs 13 names eq True`；`readonly read 7 neg 6`。
   - `MIG 26 MIG_001 MIG_026 API missing [] PS missing []`。
   - `API enums 18 bad 0`（池逐值）；`PS dict 14 bad 0`（池逐值）。
   - `PRD FR rows 19 IN 19 OUT 22`。
   - 占位符扫描 8 份 migration 文档：suspicious 0（仅自检表「空模板待填项」与 PageSpec 输入框 placeholder 属性命中，已排除）；`api-migration.md` 中「待权限目录同步 / 本轮不代改 / 契约草案」等旧措辞 0 命中。
   - 8 个提供方 API 文档：版本头 v1.14/v3.7/v2.11/v2.6/v1.3/v1.10/v2.13/v3.9 全部匹配、对应 2026-12-25 changelog 行存在、增量节存在（8/8 True）。
3. `node C:/Users/zhang/.zcode/cli/plugins/cache/ai-project-engine-market/ai-project-engine/1.2612.2/payload/engine/cli/bin/engine-cli.js check dougong-panel --root D:/Project/dougong-panel` → **11 pass / 0 warn / 0 fail**（C-10：17 个 module 条目结构有效）。
4. `git status --short` + `ls -la --time-style=long-iso` 核对第 2 轮实际改动集：api-migration.md / prd-migration.md / function-list-migration.md / business-arch.md / function-list.md / INDEX.md / doc-center.json（20:51-20:52），提供方 API 与 PageSpec / domain-model / 枚举池沿用上一轮已核验版本。

---

## 第 2 轮修复项闭环核验（W-R1~W-R4）

| 原编号 | 修复内容 | 复验结果与证据 |
|--------|---------|----------------|
| W-R1 | API §4.4.1 清理清单 JSON 示例补 `sha256`；§4.4.4 恢复校验补按清单重算 | ✅ 已闭环：§4.4.1 示例条目含 `"sha256": "e3b0c44…"`（api-migration.md:825-834，sha256 在 :830）；§4.4.4 恢复前置校验写明「按清单重算条目 `sha256` 校验通过（不符 → MIG_020）」（:884）；表头 :7、changelog :998 记录；与 §3.5 TS（:306）、§4.1.1 示例（:444）、I-26（:840）、PRD:131-132、domain-model:291/418、PageSpec admin:276 / readonly:98 一致 |
| W-R2 | API 回填已同步登记/已登记口径（D-16 / 1.5 / 3.2 / 3.3 / 4.2.1 / 4.5 表头） | ✅ 已闭环：D-16 尾改为「审计动作码已同步登记（api-account-auth.md v2.13 增量 v2.13 §3.4 审计动作码字典 246→259；B.2-8）」（:44）；1.5（:65）、3.2（:122）、3.3（:137）、审计标题（:220）、4.5 表头（:900「契约登记（Go 风格；以提供方文档条款为准）」）均已回填；全文旧措辞扫描 0 命中 |
| W-R3 | PRD / FL 回填旧措辞 | ✅ 已闭环：PRD 第三部分权限键（prd-migration.md:84 改为 `migration.view`/`migration.manage` 类别与已同步登记 B.2-8）、4.6 B.2-8 行（:145 改为实际权限键与已同步登记）、⚠️A5（:164 改为已同步登记）；PRD 更新记录新增 WARN 修复轮行（:7、:445）。FL 1.1（function-list-migration.md:13 改为用户复核确认）、附录B 标题（:298 改为已确认）、解释性决策第 6 行（:317 改为「已同步登记 api-env-mgmt.md v1.14 增量 v1.14 §B，见 AA 附录B.2-2」） |
| W-R4 | 聚合视图 business-arch.md / function-list.md 补订正注记 | ✅ 已闭环：business-arch.md 状态/最后更新（:10-11）、增量 v2.15（:663、:669 已改为用户复核确认 + B.2-1~9 已于 8 提供方 API 文档同步登记）；function-list.md 状态/最后更新（:10-11）、增量 v2.16（:1819 同口径）；版号与三秩/菜单行计数零变更；doc-center.json 已于 12:52:32 再生成 |

**第 1 轮闭环项回归确认**（本轮复查仍成立）：
- P1（G1-05）：`uninstallStandardPackage` 在 API D-10（:38）、TS/函数表（:321-322、:338）、CLI（:379）、§4.3.4（:797）与 PageSpec admin（:336、:342-343、:439）/readonly（:47、190-191）一致（脚本抽取 request 行亦核对）。
- P2（G1-11）：清理清单 `sha256` 在 PRD:131-132、domain-model:418、API TS:306 / §4.1.1 示例:444 / §4.4.1 口径:836 / I-26:840 / MIG_020:185 / MIG_022:187、PageSpec admin:276 / readonly:98 全链路一致。
- W-01（快照 DTO 口径）：API:408、:434 与 domain-model:290/417、PRD:112、PageSpec:275 一致。
- W-02（`interrupted`）：API:252、:410、:482 与 PageSpec:81 一致。
- W-03（枚举池来源指针）：04-business-enum.md:95/:100/:101/:102 均为 `api-migration.md v1.0 §3.4`。
- W-05（提供方 API 登记）：8 个提供方文档版本/增量/changelog 本轮复跑 8/8 通过；签名与 API §4.5（:896-912）一致（B.2-8 权限目录 38→40、readonly 15→16、审计字典 246→259；B.2-9 菜单 + CLI 8 子命令）。
- W-06（临时脚本口径）：PageSpec admin:529 / readonly:202 维持「临时脚本未入库、不可复跑」声明；W-07（用户复核）：BA:307、AA:538、PRD:6、domain-model:11-12、API:6、PageSpec admin:533/547/565、readonly 待复核节均在案；FL:6 确认。

---

## PRD 就绪检查

| 层级 | 通过/总数 | 状态 |
|------|----------|------|
| 第一层（G1-G5） | 5/5 | PASS |
| 第二层（T1-T9） | 适用 8/8（T3/T5 N/A 有据）；合计 10/10 | PASS |
| 第三层（N1-N4） | 4/4 | INFO/PASS |

### 第一层：通用必检项

| # | 检查项 | 结果 | 证据位置 |
|---|--------|------|---------|
| G1 | 业务目标 | ✅ | prd-migration.md:11-19（问题、Q1~Q6 拍板、安全底线、服务对象、模块分界） |
| G2 | 功能范围 | ✅ | prd-migration.md:23-74（IN 19 行 / OUT 22 行，本轮计数一致） |
| G3 | 角色定义 | ✅ | prd-migration.md:76-84（admin / readonly / 访客仅终端 CLI；权限键已同步登记 B.2-8） |
| G4 | 领域对象 | ✅ | domain-model.md:276-295、415-419（1 聚合根 + 2 域内对象-实体 + 2 值对象；无子流程/无关联领域对象） |
| G5 | 对象关系 | ✅ | domain-model.md:415-419；prd-migration.md:229-234；AA 附录B 跨模块消费（application-arch-migration.md:443-480） |

### 第二层：按类型必检项

| # | 检查项 | 适用性 | 结果 | 证据位置 |
|---|--------|--------|------|---------|
| T1 | 业务字段 | 适用（台账+流程） | ✅ | domain-model.md:415-419；prd-migration.md:90-132（FR-01~19） |
| T1a | 被引用关系 | 适用 | ✅ | prd-migration.md:252-267（被引用零项 + 消费方 12 类） |
| T2 | 状态流转 | 适用（业务流程） | ✅ | prd-migration.md:198-227（五态机 + 12 项辨析 + 无审批依据）；API 4.1.2（api-migration.md:473-493）一致 |
| T3 | 审批规则 | 不适用（无审批流） | ➖ N/A | prd-migration.md:227、398（即时强确认，无提交/审批角色） |
| T4 | 查询筛选条件 | 适用（台账） | ✅ | prd-migration.md:236-250（7 种查询形态与筛选维度） |
| T5 | 导出需求 | 不适用（无集合导出） | ➖ N/A | prd-migration.md:250、400（审计导出归 account-auth） |
| T6 | 对接系统 | 适用（集成对接） | ✅ | prd-migration.md:326-344（B.2-1~9 已同步登记 + 既有复用 + 本机资源） |
| T7 | 数据映射 | 适用（集成对接） | ✅ | prd-migration.md:134-148（4.6 协作清单与提供方落点） |
| T8 | 幂等策略 | 适用（集成对接） | ✅ | prd-migration.md:160-180（扫描/预览/OHS/计划任务/防火墙/回滚/清理/恢复幂等与互斥事务） |
| T9 | 输入输出规格 | 适用 | ✅ | prd-migration.md:90-132（每 FR 输入/处理/输出/异常路径；CLI 口径） |

### 第三层：加分项

| # | 检查项 | 结果 | 说明 |
|---|--------|------|------|
| N1 | 非功能性要求 | ✅ | prd-migration.md:271（单机 Linux+systemd、全机单任务互斥、任务台账全量、快照 3 批、隔离目录不自动删、零外呼、注入化；未锁定项已由 API 落定） |
| N2 | 异常场景 | ✅ | prd-migration.md:273-319（43 行异常分支；含 FR-19 摘要校验失败分支） |
| N3 | 业务规则细节 | ✅ | prd-migration.md:150-196 + :321（事务/一致性 12 条） |
| N4 | 历史需求 | ✅ | prd-migration.md:322（任务台账即历史 + 审计追溯）；API 4.1.1 操作日志行（api-migration.md:466） |

---

## API 文档完整性

> **异栈说明（go-vue3）**：Java 业务系统模板条目（统一 POST、`Result<T>`、`{module}_id` VARCHAR(32)、MySQL 审计/乐观锁/软删除/编码字段、冗余成组、标签池、审批/驳回、TransactionTemplate、MQ/领域事件、dict/batch、withXxx/options 等）按「异栈激活时以该栈规则替换」判 **N/A**，不计失败；等价检查按 go-vue3 栈规约（backend-02-api-conventions.md）与项目既有先例执行：三段式 `/migration/{resource}/{action}`、读 GET / 写 POST、包络 `{code,message,data}`（`msg→message` 项目偏差已登记 api-migration.md:9/30）、符号错误码 `MIG_xxx`（沿 `ENV_xxx` 先例）、分页 `page/pageSize` + `{items,total}`（已登记）、SQLite 单表 + JSON 内嵌列 + 部分唯一表达式索引（048/任务台账先例）。

| 章节 | 通过/总数 | 状态 |
|------|----------|------|
| 第1章 模块设计概述 | 12/12 | PASS |
| 第2章 跨聚合根设计 | 4/4 N/A（单聚合根，已声明） | N/A（PASS） |
| 第3章 应用/基础设施层 | 13/13 适用 + 3 N/A（异栈） | PASS |
| 第4章 聚合根详细设计 | 84 项：适用/异栈替换项全通过；42 项 N/A（Java 模板/无对应语义，组列见下） | PASS |
| 第5章 模块清单汇总 | 5/5 适用 + 13 N/A（异栈） | PASS |
| 全局一致性检查 | 22 项：18 适用/替换通过 + 4 N/A（项目裁剪） | PASS |

### 第1章 模块设计概述（CH1-001~012）

| 编号 | 结果 | 证据 |
|------|------|------|
| CH1-001 | ✅ | api-migration.md:13-15（问题/角色/价值三要素） |
| CH1-002 / 003 | ✅ | api-migration.md:17-23（做/不做两行非空，19 条边界） |
| CH1-004 | ✅ | api-migration.md:25-49（D-01~D-21 决策+理由） |
| CH1-005 | ✅ | api-migration.md:45（D-17 MIXED 全自管）+ 388（4.1.1 声明） |
| CH1-006 | ✅ | api-migration.md:51-59（聚合根/域内对象-实体/值对象/投影实体均标角色） |
| CH1-007 | ✅（N/A 有据） | api-migration.md:55、497-499（无子流程，四处注明） |
| CH1-008 / 009 | ✅ | api-migration.md:55（无关联领域对象）+ 61-75 + 887-904（4.5 消费契约） |
| CH1-010 | ✅ | api-migration.md:61-75（上下文映射）+ 118-133（3.2 依赖） |
| CH1-011 | ✅（异栈适配） | api-migration.md:61-75（领域关系与机制/技术分列） |
| CH1-012 | ✅（无数据同步） | api-migration.md:61-75、887-889（本模块消费方、无同步源、R-09 零外呼） |

### 第2章 跨聚合根设计（CH2-001~004）

| 编号 | 结果 | 证据 |
|------|------|------|
| CH2-001~004 | N/A（单聚合根） | api-migration.md:77-99（声明仅 1 聚合根 migration_task；聚合内关系图与跨任务协作 3 行；无跨聚合不变量/编排、无 MQ） |

### 第3章 应用/基础设施层设计（CH3-001~016）

| 编号 | 结果 | 证据 |
|------|------|------|
| CH3-001 | ✅ | api-migration.md:29（D-01 域前缀 `/migration`）、106 |
| CH3-002 | N/A（异栈） | 项目读 GET / 写 POST（api-migration.md:9、107；矩阵 143-155） |
| CH3-003 | N/A（异栈） | 包络 `{code,message,data}`（api-migration.md:9、108；D-02:30） |
| CH3-004 | ✅ | api-migration.md:106（13/13 三段式，本轮脚本） |
| CH3-005 | N/A（异栈） | 项目无 operList 约定；PageSpec admin:24/46 已声明 |
| CH3-006 | ✅ | api-migration.md:112、135-157（AuthRequired → CsrfGuard(POST) → RequirePerm；越界 AUTH_008） |
| CH3-007 | ✅ | api-migration.md:113、137（读 admin+readonly、写 admin、CLI 终端操作者） |
| CH3-008 | ✅ | api-migration.md:118-133（依赖方表；B.2-1~7 标已同步登记） |
| CH3-009 | ✅（已声明无被依赖方） | api-migration.md:596（被调用契约：无）、919（无对外 OHS 服务契约） |
| CH3-010 | ✅ | api-migration.md:137（admin / readonly / 访客 CLI） |
| CH3-011 | ✅ | api-migration.md:139-155（13 接口权限矩阵读 7 写 6） |
| CH3-012 | ✅ | api-migration.md:157（无行级隔离；两角色可见集一致；差异仅 6 写；CLI 不经面板权限模型） |
| CH3-013 / 014 | ✅ | api-migration.md:197-218（18 行枚举，均标 `04-business-enum.md` 来源池） |
| CH3-015 | ✅ | api-migration.md:161-195（MIG_001~026 + AUTH_001/002/003/008 + RATE_LIMITED） |
| CH3-016 | ✅（按需无） | api-migration.md:260-261（无新增配置键，全部编译期常量并给理由） |

### 第4章 聚合根详细设计（CH4-001~073，84 项）

- 适用/异栈替换项全部通过：混合模式（4.1.1:392）、表结构组合、领域对象角色与关系、业务字段（字段表/内嵌 JSON 形状/派生字段，含快照 DB JSON vs DTO 口径 :408/:434）、枚举引用与池对照（3.4:197-218，本轮脚本 0 失配）、数据溯源/领域事件（4.1.5 声明无 MQ/事件 + 4.5 OHS 消费表）、领域不变量（I-01~I-29，含 I-26 sha256 校验 :840）、领域服务、状态定义与流转（4.1.2:473-493）、请求/响应/错误码/校验（4.1.4/4.2.4/4.3.4/4.4.4，含 4.4.4 恢复 sha256 校验 :884）、分页（D-02 项目偏差已登记）、权限（3.3 矩阵）、常量表（3.4:240-259，含 `MIGRATION_FAILED_STAGE_INTERRUPTED`:252）、仓储契约（MigrationTaskRepo）、跨接口复用规则、事务边界（SQLite 单连接写串行替代 Java TransactionTemplate）、DDL 18 列/4 索引/CHECK（5.3:953-984，字段表逐列一致，id 自增主键 :962-963）。
- **N/A 组（Java 模板/无对应语义，按异栈替换）**：CH4-005a~g（审计字段/乐观锁/软删除/业务编码/编号/来源标识/manage_mode——SQLite 任务台账先例 + D-17 无 manage_mode）；CH4-007/008（`{module}_id`/VARCHAR(32)——SQLite `id INTEGER PRIMARY KEY AUTOINCREMENT`，048 先例）；CH4-014/015/016a~f（冗余字段/部门/冗余成组）；CH4-021/022（标签池——4.1.1:466 声明无）；CH4-025/026（审批状态/驳回撤回——无审批，OUT-13 无取消）；CH4-029~031（子流程 I/O/内部状态/接口——无子流程）；CH4-036（workflow-callback——无自管审批）；CH4-038/039（动作接口清单/一一对应——无三层模型，4.1.4:512 明示）；CH4-046/047/048（dict key+value / operList / options——项目既有约定，非主数据）；CH4-055（`{BIZ}_{OBJECT}_{ERROR}`——符号 `MIG_001~026` 沿 ENV_001/K8S_001 先例）；CH4-058b/058c（主数据写事务/撤回事务——无主数据/撤回）；CH4-059a/b（MQ——无 MQ）；CH4-060~062（标签 diff——无标签池）；CH4-066~070（领域事件/MQ 结构/businessType/写操作 MQ——无 MQ/领域事件）。

### 第5章 模块清单汇总（CH5-001~018）

| 编号 | 结果 | 证据 |
|------|------|------|
| CH5-001 | ✅ | api-migration.md:917-936（13 HTTP + 无对外 OHS；行号以当前文档为准） |
| CH5-002 / 003 | N/A（非主数据/业务单据） | 台账混合型 + 集成对接型（1.4:59）；无审批回调；无对外 OHS（4.1.5:601） |
| CH5-004 | ✅ | api-migration.md:937-951（5.2 SQL 9 条，参数绑定 + 事务边界） |
| CH5-005 | ✅ | api-migration.md:953-984（5.3 DDL migration_task 基于 domain-model:415） |
| CH5-006 | ✅（异栈适配） | 4.1.1 字段表 18 列 ↔ 5.3 DDL 18 列逐列一致；SQLite 以 SQL 注释 + 字段表说明 |
| CH5-007 | N/A（异栈） | Java 标准字段不适用；SQLite 任务台账时间列 + requested_by |
| CH5-008a/b/c | N/A（异栈） | `id INTEGER PRIMARY KEY AUTOINCREMENT`（048 先例）；单表无子表外键（related_task_id 弱引用无 FK，5.3:960） |
| CH5-009 | N/A（异栈） | SQLite 自增主键；无 VARCHAR(32) |
| CH5-010 | N/A（异栈） | SQLite；不涉 utf8mb4/InnoDB |
| CH5-011 | ✅（异栈适配） | api-migration.md:982-985（4 索引 ≤5：status/created/related/inflight；inflight 部分唯一表达式索引承载 I-01） |
| CH5-012 | N/A（异栈） | 无 VARCHAR(255) 索引 |
| CH5-013a~d | N/A（异栈） | SQLite；无金额/数量 DECIMAL / 布尔 INT(1)；状态用 TEXT symbol + CHECK |
| CH5-014~018 | N/A（无扩展/标签/附件/日志/审批表） | 单表 migration_task；任务历史即台账 + 审计（466） |

### 全局一致性检查（GL 22 项）

| 编号 | 结果 | 证据 |
|------|------|------|
| GL-001a | ✅ | 文档头日期 2026-12-25 = 更新记录最新行 2026-12-25（api:7 vs :996-998；PRD:7 vs :443-445；PageSpec admin:7 vs :493 / readonly:7 vs :166） |
| GL-001b | ✅ | 1~6 章全非空（6.4 M1，本轮实读） |
| GL-002 | ✅ | 单聚合根（77-79）、无子流程（497/675/752/839）、无标签池/操作日志表（466）、无 MQ/事件（579/718/803/885）均注明 |
| GL-003 | ✅ | D-17 MIXED（45）↔ 4.1.1（388）↔ 3.3（137）一致 |
| GL-004 | ✅ | 1.4（51-59）↔ 4.1~4.4 一一对应 |
| GL-005 | ✅ | 无子流程，四处声明一致 |
| GL-006 | ✅ | 无关联领域对象；4.5 全为 OHS 消费/共享适配层 |
| GL-007 | ✅ | 3.3 权限 ↔ 4.1.2 触发者一致 |
| GL-008 | ✅ | 无 MQ/事件；3.2 ↔ 1.5 ↔ 4.5 三处一致（B.2-1~9 + 既有复用） |
| GL-009 | ✅ | 13/13 三段式（本轮脚本） |
| GL-010 | ✅（项目裁剪） | 读 7 GET + 写 6 POST（107、139-155）；偏差已登记（9、D-01） |
| GL-011 | ✅（项目裁剪） | 包络 `{code,message,data}`（108、D-02:30）；`msg→message` 偏差已登记（9） |
| GL-012 | ✅ | 6 POST 均 `migration.manage` + CSRF（139-155、112） |
| GL-013 | ✅ | 4.1.2:473-493 五态流转含触发者与终态；D-04:32 |
| GL-014 | ✅ | I-01~I-29 与接口前置校验/错误码对应（含 sha256 → MIG_020/022） |
| GL-015 | ✅ | MIG_001~026 连续唯一（本轮脚本）；`backend/internal/errcode` 中 `MIG_` 0 命中（前轮实跑，permission 未变） |
| GL-016 | ✅ | 3.4:192-194 复用 AUTH/RATE_LIMITED；3.3 每接口权限守卫 |
| GL-017 | ✅ | 5.3 DDL 18 列/4 索引/CHECK ↔ 4.1.1 字段表逐列一致 |
| GL-018 | ✅ | 3.4:242-259 常量表（含 interrupted 常量）与 D-05/D-09/D-11/D-20 一致 |
| GL-019 | ✅ | 3.4:220-237 13 审计码 ↔ 4.1.4/4.3.4/4.4.4 与终态/裁剪一致（D-16:44） |
| GL-020 | ✅ | 4.5 B.2-1~9（:896-912）↔ 1.5 ↔ 3.2 一致；D-21:49；8 提供方版本/增量/changelog 本轮核对 8/8 |
| GL-021 | ✅ | 3.4 枚举表 18 行全部对应 04-business-enum.md；非池常量已标注 |
| GL-022 | ✅ | 池标识重复 0；migration 8 行 + 全池无重复 |
| GL-026 | ✅ | 4.1~4.4 枚举字段全部来自池（本轮脚本 0 失配） |
| GL-027 / 028 | ✅ | 来源池列均指 `04-business-enum.md`；公共约定不误并入业务枚举池 |
| GL-029 / 030 | N/A（项目裁剪） | 无 withXxx 开关；task/detail 返回完整 MigrationTaskDetail |
| GL-031 | N/A（项目裁剪） | 非主数据类；候选经 switch/list 与 preview/list 提供 |
| GL-032 | N/A（项目裁剪） | 项目无 dict/batch HTTP 端点；前端 TS 常量承载（PageSpec admin:83）；8 枚举入池 |

---

## 前后端契约一致性

| 编号 | 检查项 | 状态 | 证据 |
|------|--------|------|------|
| CT-001 | API 路径与 PageSpec Action 路径对齐 | PASS | 本轮脚本：API 4 接口详情 13 个 ↔ PageSpec admin 13 Action（名称/方法/路径全等）；readonly 7 读 + 6 负空间 = 13 |
| CT-002 | 请求/响应字段与页面字段对应 | PASS | `uninstallStandardPackage` 与 `sha256` 全链路一致：API D-10:38 / TS:321-322 / 函数表:338 / §4.3.4:797 / CLI:379 ↔ PageSpec admin:336、342-343、439 / readonly:47、190-191；`sha256` API TS:306、§4.1.1 示例:444、§4.4.1 示例:830、口径:836、I-26:840、§4.4.4:884 ↔ PRD:131-132 / domain-model:418 ↔ PageSpec admin:276 / readonly:98。其余 12 接口字段逐项对齐；26 错误码引用无越界 |
| CT-003 | 枚举值在前后端一致 | PASS | 本轮脚本：PageSpec admin 14 字典 Key ↔ 池逐值 0 失配（8 migration + 6 既有复用） |
| CT-004 | Action 表中所有 Action 在 API 有对应接口 | PASS | 13/13（脚本）；CLI 通道非前端 Action 已声明（PageSpec admin:44） |
| CT-005 | 列表页列字段来源于 API ListVO | PASS | 迁移项列来自 `MigrationItem`（API 4.2.1:609-627）；任务列来自 `MigrationTaskSummary`（3.5:296-302 / 4.1.1 字段表）；切换候选 `MigrationSwitchCandidate`（3.5:313）；清理项 `MigrationCleanupItem`（3.5:316）；受保护/依赖检测 `MigrationCleanupPreviewData`（3.5:318 / 4.4.1:816-821）；逐项结果 `MigrationTaskItemResult`（3.5:304） |
| CT-006 | 表单页字段来源于 API SaveAO | PASS | 6 个即时动作弹层字段（PageSpec admin 第 5 节:434-441）：`task/apply {items, pruneOldSnapshots?}` ↔ API:522；`task/rollback {taskId}` ↔ :560；`switch/apply {service}` ↔ :788；`switch/rollback {service, uninstallStandardPackage?}` ↔ :797；`cleanup/apply {itemIds, confirmText}` ↔ :874；`cleanup/restore {taskId, itemIds?}` ↔ :883 |
| CT-007 | 字典 Key 与后端枚举类对应 | PASS | 14 字典 Key ↔ 04-business-enum.md；API 3.4 18 行枚举逐值一致（脚本）；`cron_source` 不扩值 |
| CT-008 | 分步表单时 API 含 generate-id 和 save-{business} 接口 | N/A | 无分步表单（单页 hybrid + 6 即时动作弹层；PageSpec admin 第 5 节:430-443 声明无独立表单路由/无草稿态） |

---

## G1-01~G1-11 逐项结论

| 编号 | 检查项 | 结果 | 证据位置 / 说明 |
|------|--------|------|-----------------|
| G1-01 | 架构文档与模块设计一致 | PASS | BA 3 L2 / 5 L3 / 19 L4（business-arch-migration.md:118-259）↔ AA 19 子模块（application-arch-migration.md:71-387）↔ FL admin 12 / readonly 4（function-list-migration.md:39-214）↔ PRD FR-01~19（脚本 19 行）；聚合视图 business-arch.md v2.15 / function-list.md v2.16 含 Gate 1 订正注记（:10-11、:663、:669 / :10-11、:1819）；CHANGELOG v1.0 + v1.1；AA 附录B.2 已同步登记（:466-480）；doc-center.json 含 migration v1.38（16 domains，generatedAt 2026-12-25T12:52:32.649Z）。残余措辞见 W-R5~W-R7 |
| G1-02 | PRD 覆盖所有业务场景和角色 | PASS | 见「PRD 就绪检查」：G 5/5、T 适用 8/8（T3/T5 N/A）、N 4/4；FR-01~19；IN 19 / OUT 22；admin/readonly/访客（仅 CLI）；43 异常分支；安全模型七道防线→FR 映射（prd-migration.md:186-196） |
| G1-03 | API 设计完整（路径/请求/响应/错误码） | PASS | 13 接口方法/路径/权限/CSRF/请求/响应/校验/错误码/示例齐备（api-migration.md:506-885）；MIG_001~026 连续（脚本）；DDL + 4 索引（5.3:953-984）；D-01~D-21；常量表（:242-259）；枚举 18 行；审计 13 码（:220-237）；CLI §3.6（:365-383）；M1~M5 + GL 逐条通过（:1018-1068）；W-R1（4.4.1 示例 :830、4.4.4 校验 :884）与 W-R2 已闭环；Java 模板项按 go-vue3 异栈 N/A 替换。残余小项 W-R8（GL-CHK2 行号 :792） |
| G1-04 | 交互设计覆盖所有页面类型（列表/表单/详情/审批） | PASS | PageSpec admin v1.0：列表=/migration 四页签表格；表单=6 即时动作弹层（第 5 节:430-443，无独立表单路由）；详情=项详情/任务详情 Drawer + 页内预检计划区（第 6 节:445-453）；审批 N/A（PRD T3）；readonly 7 读 + 6 负空间；清理清单 `sha256` 列（admin:276 / readonly:98） |
| G1-05 | API 字段与交互规格字段是否对齐 | PASS | P1 与 W-R1 闭环后逐项一致：`uninstallStandardPackage`（API:38/321-322/338/379/797 ↔ PageSpec admin:336、342-343、439 / readonly:47、190-191）；`sha256`（API:306/444/830/836/840/884 ↔ PRD:131-132 / domain-model:418 ↔ PageSpec:276/98）；其余字段见 CT-002 |
| G1-06 | 状态机定义是否完整（状态/流转/触发条件） | PASS | 五态 pending→running→succeeded/partial/failed + running→failed（重启中断）；触发者/条件/终态不可逆齐备（prd-migration.md:200-208；api-migration.md:473-493，含 `failed_stage=interrupted`）；状态语义在 04-business-enum.md:99；12 项辨析；无审批；OUT-13 无取消 |
| G1-07 | 枚举定义是否统一且无冲突 | PASS | 8 项 migration 枚举定稿入池（04-business-enum.md:95-102）；池标识 0 重复；API 3.4 18 行 ↔ 池逐值 0 失配、PageSpec 14 字典 Key ↔ 池逐值 0 失配（本轮脚本）；4 行来源指针已为 `api-migration.md v1.0 §3.4`；非池常量已声明；`cron_source` 不扩值 |
| G1-08 | 接口路径是否符合规范（/domain/resource/action） | PASS | 本轮脚本提取 13 路径全部三段式（api-migration.md:106、143-155、506-885）；无四段/动词混排；无 `/api/v1` 前缀的项目级偏差已登记（9、D-01） |
| G1-09 | 设计文档 changelog 是否已填写 | PASS | CHANGELOG.md:7（v1.0）+ :8（v1.1）；PRD:7/:443-445（含 WARN 修复轮行）；API:7/:996-998（含 WARN 修复轮行）；domain-model:11-12/:680；PageSpec admin:7/:493 / readonly:7/:166；聚合视图 headers/注记已补；枚举池来源指针更新；文档头日期均 2026-12-25；占位符扫描 0。注：FL 更新记录/CHANGELOG 未追加第 2 轮订正行 → W-R8（非阻塞） |
| G1-10 | 状态索引（{ws.index}）模块状态是否已更新 | PASS | INDEX.md:210-221 migration 模块 stages requirement/api/interaction=complete、backend/frontend/validation=todo；本轮按 ask 将 gates.gate1 更新为 `warn`（复验无阻断、建议 W-R5~W-R8、报告路径），pipeline migration-d1（:5-9）note 同步为复验 WARN、status 保持 partial；更新后 `engine-cli check` 实跑 11 pass / 0 warn / 0 fail（C-10 通过） |
| G1-11 | 跨阶段模型一致性（API 领域对象 ↔ D2 领域模型；PageSpec Action ↔ API 接口） | PASS | Action↔API 13/13（脚本；CT-001/CT-004）；领域对象：API 1.4/4.1~4.4 ↔ domain-model:415-419 一致（聚合根、迁移项结果、迁移前快照、清理清单、迁移项投影；无子流程/无关联领域对象）；P2 `sha256` 与 W-01/W-04 字段已全链路对齐（见第 1、2 轮闭环表）。残余小项：domain-model:316「迁移权限键待同步 B.2-8」与 :631「task_id 主键」（DDL 实际列 `id`，api-migration.md:962-963）为 D2 旧措辞 → W-R6（非阻塞） |

---

## 阶段汇总预检（S1~S8）

| # | 检查项 | 结果 | 说明 |
|---|--------|------|------|
| S1 | 三文档全局检查 | ✅ | BA/AA/FL v1.0 层级与计数一致（3 L2 / 5 L3 / 19 L4；19 子模块；admin 12 / readonly 4）；聚合视图结构与计数一致且已补 Gate 1 订正注记；CHANGELOG v1.0 + v1.1；用户复核确认在案（BA:307 / AA:538 / FL:6）。残余 BA/AA 旧措辞见 W-R7；临时脚本未复跑已声明 |
| S2 | PRD 完备性检查 | ✅ | G 5/5、T 适用 8/8（T3/T5 N/A 有据）、N 4/4；19 FR / 19 IN / 22 OUT / 43 N2 / 5 流转行（本轮计数）；W-R3 已回填 |
| S3 | 领域模型分离完成 | ✅ | domain-model v1.38：1 聚合根 + 2 域内对象-实体 + 2 值对象 + 域级判定值；5 类分类与聚合根 A1-A4 4/4（:276-295、:415-419、:781-794）；字段与 API 对齐（残余 W-R6 措辞非阻塞） |
| S4 | API 文档全局模板合规性检查 | ✅ | M1 1.1~6.5 齐备；M2 13/13 三段式；M3 枚举 18 行在池且无重复；M4 无未替换占位；M5 6.1 含 v1.0 + FAIL 修复轮 + WARN 修复轮行；GL 22 项 18 通过 + 4 N/A（项目裁剪），记录 api-migration.md:1018-1068；W-R1/W-R2 已闭环（残余 GL-CHK2 行号 W-R8） |
| S5 | API 文档变更摘要已生成 | ✅ | api-migration.md:996-998（v1.0 / FAIL 修复轮 / WARN 修复轮行，含变更类型与目标节号）；PRD:445 同步 |
| S6 | PageSpec 输出校验通过 | ✅ | PageSpec admin/readonly v1.0：13 Action 与 API 13 接口一一对应；14 字典 Key 同值；readonly 7 读 + 6 负空间=13；0 独立表单/详情路由；FX 9 节自查与 10.2 输出校验（admin:495-528 / readonly:168-201）；临时脚本未入库声明在位（admin:529 / readonly:202） |
| S7 | 跨阶段一致性 | ✅（带建议） | Action↔API 13/13、枚举↔池 14/14、领域对象与字段一致；原 P1/P2、W-01/W-04、W-R1~W-R4 均已闭环；残余 domain-model:316/631、BA/AA 旧措辞与 FL/CHANGELOG 补记属非阻塞建议（W-R6~W-R8） |
| S8 | 枚举池无冲突 | ✅ | 04-business-enum.md:95-102 8 项定稿；标识 0 重复；API/PageSpec/池三方取值一致（脚本 0 失配）；来源指针已更新 |

---

## 建议项（WARN，非阻塞；建议下一轮文档订正或经用户确认接受）

| 编号 | 建议项 | 说明 / 证据 |
|------|--------|-------------|
| W-R5 | 提供方 BA/AA/FL 三文档侧 B.2 登记归同步轮（延续第 1 轮 W-R5） | 8 个提供方 **API 文档**已登记 B.2-1~B.2-9（本轮核对 8/8 版本/增量/changelog 与 API §4.5:896-912 一致）；提供方 BA/AA/FL 三文档未改，AA 附录C:548 明示「提供方模块 BA/AA/FL 侧改动归其同步轮（本轮仅登记 API 文档条款）」。按既有「API 为契约权威」先例不阻塞，建议提供方同步轮补登 |
| W-R6 | domain-model 残余旧措辞并刷新 doc-center | domain-model.md:316 相关上下文列仍写「account-auth（…；+迁移权限键待同步 B.2-8）」，与 B.2-8 已同步登记（api-account-auth v2.13）不一致，且 doc-center.json（generatedAt 12:52:32.649Z）迁移域 `related` 字段随之带出该旧措辞；domain-model.md:631 存储映射写「task_id 主键」，而 API 5.3 DDL 实际列名为 `id INTEGER PRIMARY KEY AUTOINCREMENT`（api-migration.md:962-963）。建议回填措辞后按 DR-04 重跑 `engine-cli doccenter` 刷新 doc-center.json |
| W-R7 | BA / AA 残余旧措辞 | business-arch-migration.md:305（附录C 引导句「待 Gate 1 用户确认」，而 :307 已记用户复核确认）、:315（⚠️A5「权限键归 D3 同步」）；application-arch-migration.md:509（⚠️A5「权限键归 D3/account-auth 同步」）、:536（附录C 引导句「待 Gate 1 用户确认」，而 :538 已记确认）。建议回填为「已确认 / 已同步登记（B.2-8）」口径 |
| W-R8 | FL 更新记录 / 00-architecture CHANGELOG 补记第 2 轮订正；API GL-CHK2 行号更新 | function-list-migration.md 内容已订正（:13、:298、:317），但 :7 最后更新仍为初始生成、:323 更新记录仅 v1.0；00-architecture/CHANGELOG.md 仅 v1.0（:7）/ v1.1（:8），未追加第 2 轮 W-R3/W-R4 订正行（文件 mtime 早于本轮改动）。另 api-migration.md:1065 GL-CHK2 自评仍引「§4.3.4（:792）」，而 4.3.4 请求体当前在 :797（:792 为 switch/apply 审计行），建议更新行号。建议补记「Gate 1 WARN 修复轮（不升版本）」行并更新行号指针 |

---

## 待用户确认 / 未执行说明

- **用户复核确认**：⚠️A1~A17 与全部交互确认默认已于 2026-12-25 用户复核按默认口径确认（记录见 BA:307、AA:538、PRD:6、domain-model:11-12、API:6、PageSpec admin:533/547/565、readonly 待复核节），本轮无需就设计默认再征询。本轮 4 项建议均非阻塞；如用户接受，可记 Gate 1 WARN 通过进入代码阶段。
- **未执行**：Gate 1 为设计门控，未运行 Go/前端构建与测试、未做 Linux 实机迁移验证（归 Gate 2）；D1/D4 临时校验脚本（`D:/tmp/d1_verify_mig.py`、`D:/tmp/d4_verify_mig.py`）不在工作区，无法复跑（PageSpec admin:529 / readonly:202 已如实说明；本轮以独立脚本复核核心断言）。
- **范围外**：`00-architecture/d0-clarification-help-2026-12-25.md` 为 help 模块 D0（其约束注明等 migration 流水线结束后启动），不属 migration 设计产物，本 Gate 不评价；本轮未修改任何设计文档，仅写本报告并更新 INDEX.md（gates.gate1 / pipeline migration-d1 note）。

---

## 总结

**判定：WARN**（无阻断；原 FAIL P1/P2 与 W-01~W-07、W-R1~W-R4 全部闭环；4 项非阻塞建议 W-R5~W-R8）

- 第 2 轮闭环：W-R1（API 4.4.1 示例 sha256 :830 / 4.4.4 校验 :884）、W-R2（API 旧待同步措辞回填）、W-R3（PRD/FL 旧措辞回填）、W-R4（聚合视图订正注记 + doc-center 再生成）**全部关闭**。
- 第 1 轮闭环：P1、P2、W-01、W-02、W-03、W-04、W-05（API 侧 + 8 提供方 API）、W-06、W-07 **回归保持关闭**。
- G1-01~G1-11：**11/11 PASS**（带 W-R5~W-R8 非阻塞建议注记）。
- S1~S8：**8/8 PASS**（S7 带建议注记）。
- PRD 就绪：G 5/5、T 适用 8/8（T3/T5 N/A）、N 4/4 → PASS。
- API 文档完整性：第 1~5 章 + GL 模板/结构项通过（Java 模板项按 go-vue3 异栈 N/A 替换）。
- 前后端契约：CT-001/002/003/004/005/006/007 PASS，CT-008 N/A。
- 索引与校验：INDEX.md gates.gate1 → `warn`（复验无阻断）、pipeline note 同步；`engine-cli check` 实跑 11 pass / 0 warn / 0 fail。
- 未执行项：构建/测试/实机（设计门控不涉及）；临时自检脚本不可复跑（独立脚本已复核核心断言）。

**报告路径**：05-reports/gate1-2026-12-25-migration.md
