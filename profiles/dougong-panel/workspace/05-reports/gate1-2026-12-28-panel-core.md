# Gate 1 验证报告 — 设计→代码门控（panel-core · 侧栏菜单显示偏好增量 · 第 1 轮修复后复验）

**模块**：panel-core（面板基座 · 侧栏菜单显示偏好 v0.8.2 增量，D0→D4 变更管理路径）
**检查时间**：2026-12-28（第 1 轮修复后复验）
**API 文档版本**：api-panel-core.md v3.11 + panel-core-frontend-contract.md v1.0
**检查员**：设计门控检查员（只查不改；仅重写本报告并更新 INDEX.md 的 gates.gate1 / pipeline 条目）
**判定**：**PASS**（无阻断、无遗留建议项；第 1 轮 W-01~W-07 全部闭环；G1-01~G1-11 11/11、S1~S8 8/8；6 类设计默认待用户确认）
**编号源**：engine-rules.md G1-01~G1-11（唯一编号源）；validation SKILL Gate 1 三块清单（PRD 就绪 G/T/N、API 文档完整性 CH/GL、前后端契约 CT）为执行展开；design SKILL S1~S8 为阶段完成度预检（不混用编号）

**基线文档（本轮实读，2026-12-28 第 1 轮修复后）**：

| 产物 | 版本 / 位置（行号为当前修复后文件） |
|------|-------------|
| D0 澄清 | `00-architecture/d0-clarification-menu-visibility-2026-12-28.md`（§2 用户拍板 / §3 行为与设计约束 / §4 交付与验收） |
| D1 三文档 | `business-arch-panel-core.md` v1.9（:5、:7、2.3.1.3:141-143、树:223、附录A:265、附录B:297-298、附录C:300-307、更新记录:322；:13「建议但不强制 HTTPS」）；`application-arch-panel-core.md` v1.10（:5、:7、:13 引 BA v1.9、:22、S-09-03:275-287、树:444-445、附录A:479、附录B:518、附录D:565、附录E:567-578、更新记录:594）；`function-list-panel-core.md` v1.10（:5、:7、:13 引 AA **v1.10** 且「建议但不强制 HTTPS」、管理员行:122-128、只读行:273-279、树:362-364/407-409、附录A:446、附录B:468-473、附录C:476-487、更新记录:503）；`00-architecture/CHANGELOG.md` v1.6（:13；doccenter generatedAt 2026-12-28T14:35:08.384Z） |
| D1 聚合视图 | `business-arch.md` v2.18（:9-11、:634、增量 v2.18:772-776）；`function-list.md` v2.19（:9-11、S-09-03:171/934、树:1379-1380/1757-1758、:1950、增量 v2.19:2067-2072） |
| D2 PRD / 领域模型 | `prd-panel-core.md` v1.14（:5、:7-8、FR-25:102、FR-09:101、IN:38、OUT:56、角色:62-69、规则:153-156、辨析:178、N1:206、N2:260-270、**T9:330「受限适用 ✅」**、**基础结论:347「T 适用项 6/6 通过（4 项 N/A 有据）」**、待复核-6~11:296-301、v1.14 复核:412-425、更新记录:446；:130「建议但不强制 HTTPS」）；`domain-model.md` v1.41（:10-12、注记:44、业务域行:352、user_pref 行:579、存储映射说明:706、更新记录:777、增量 v1.41:925-935） |
| D3 API | `api-panel-core.md` v3.11（:5、:7-8、1.1 ⑨:15、1.2:21-23、D-P35/D-P36:63-64、1.4:70-74（**72 过程数据仅保留派生侧栏可见项；74 新增「账号持久化偏好配置值（v3.11，入库但不建接口对象）」**）、1.5:76-85（面板前端行:84）、2.2:100、3.1:110-124（路径:114、HTTP 方法:116、响应包络:117、链:121、用户类型:123）、3.2:126-141（user_pref 表复用行:132）、3.3:143-175（权限矩阵:149-173，menu-prefs:165-166；数据权限:175）、3.4:177-291（v3.11 错误码注:214、枚举头:222、枚举表:226-233（**panel_lang:232 / panel_palette:233 已补列**）、v3.11 枚举注:235、**布尔约定:237 已改写为 panel_lang 枚举口径**、常量:264-266）、4.1.1:301-353（MenuPrefsService:353）、4.1.2:355-357、4.1.4:381-437（接口清单:383-407，menu-prefs:400-401；机制型能力:409；接口详情:411-435，menu-prefs:427-428；跨接口复用:437）、4.1.5:465-467、5.1:471-488（偏好行:488）、5.2:500-513（user_pref SQL #9/#10:512-513）、5.3:515-561（v3.11 零 DDL 零迁移:561）、6.1 v3.11 行:589、6.3:607、增量 v3.11:639-715、M1~M5:696-700）；`panel-core-frontend-contract.md` v1.0（:5-11、总则:22-27、§2:29-63、§3:67-87（MenuPrefsData:71）、§4:91-106（menuPrefsGet:95）、§5:108-126、§6:128-170、§7:172-199、§8:201-213、§9:215-228、§10:230-239、§11:245） |
| D4 交互 | `interaction/admin/panel-core/panel-core.md` v1.15（:5、:7、错误处理:22、Action:43-44/52、Card 10:288-311、**字典表:56-66（panel_lang:65 / panel_palette:66）**、§7:346-347、§8 检查 1/2/27~30:366-367/392-395、§9:399/401、待复核:418-434）；`interaction/readonly/panel-core/panel-core.md` v1.13（:5、:7、Action:36-37/40、**字典:44（补列 panel_lang / panel_palette）**、差异表:56-70（菜单显示行:69）、§7:85-86、**§8 检查 3「10 Card」:95**、检查 7/9~10:99/101-102、§9:108、待复核:123-139） |
| 枚举池 | `01-solution/04-business-enum.md`（https_mode:31、listen_scope:32、panel_cert_source:33、config_effect_mode:34、panel_lang:79、panel_palette:80、panel_update_state:87、panel_role:18；本轮零新增枚举）；`01-solution/03-common-enums.md` |
| 领域视图 | `profiles/dougong-panel/doc-center.json`（`_generated.generatedAt=2026-12-28T14:35:08.384Z`，18 域，panel-core 描述含 v1.41 侧栏菜单显示偏好；与 CHANGELOG:13 一致） |
| 既有代码/结构锚点核对 | `backend/cmd/dougong/main.go:275`（`panel-settings` Key 与 `Permission:"panel.view"`）；`backend/internal/store/migrations/028_user_pref.sql`（user_pref 表与主键/外键）；`backend/internal/store/monitoring/pref.go:18-48`（PrefRepo.GetPref/PutPref）；`backend/internal/service/panel/menu.go:56-120`（TreeFor/filterMenu 分组两级、分组子项全被过滤时隐藏）；`frontend/src/api/panel.ts`（request 封装体例）、`frontend/src/types/panel.ts`、`frontend/src/stores/panel.ts:57/93/154`（menuItems/loadMenu）、`frontend/src/layouts/MainLayout.vue:171/190/197`（toMenuOptions/menuOptions/headerTitle）、`frontend/src/views/panel-core/settings/index.vue:96-97`（appearance-card/language-card 挂载位） |
| 知识/索引 | `knowledge/business-concepts/index.md:57-58`（panel-core 账号偏好补充注记）；`workspace/INDEX.md`（pipeline:5-9 与 module panel-core:79-90；stages requirement/api/interaction=complete；gates.gate1 本轮更新为 pass） |

**本轮实跑方法与命令**（第 1 轮修复后重新执行；Python 内联脚本 stdin，UTF-8；Gate 1 为设计门控，未跑构建/测试）：

1. 重跑接口/Action 机械核对：
   - `api-panel-core.md` §4.1.4 解析 **23** 条 HTTP 接口（无重复路径）；§3.3 权限矩阵解析 **23** 行，与 4.1.4 集合差 `set()`；全部路径满足 `^/panel/[a-z0-9-]+/[a-z0-9-]+$`（**0** 条例外）；
   - 管理员 PageSpec Action 表 **23** 条，与 API 路径差 `set()`、方法逐行一致；只读 PageSpec **11** 条 Action 均为 API 子集，管理员 Action 减只读 Action 得负空间 **12** 条（configUpdate/sessionUpdate/entryPathRegenerate/certUpload/certRequest/certRetryRenewal/certDeployToPanel/certDetach/updateCheckRun/updateDownload/updateInstall/updateRollback），11+12=23；
   - 章节完整性：1.1~1.5 / 2.1~2.3 / 3.1~3.4 / 4.1.1~4.1.5 / 5.1~5.3 / 6.1~6.3 全部存在；管理员 §8 自查 **30** 行、只读 §8 自查 **10** 行。
2. 重跑占位符 / 草稿残留扫描（`TODO/TBD/FIXME/XXX/待填/待补/待定/待确认/占位/待补充/暂缺/待完善`）：BA 0、AA 0、FL 0、PRD 0、contract 0、readonly 0；domain-model 12（均为其他模块历史「占位」词，如 :26/:101/:275/:365/:376/:462/:704/:720）；api-panel-core 1（:699 M4 自检句「占位符残留」）；admin 1（:156 输入框占位文案）；**无真实草稿占位符**。
3. 重跑枚举池：脚本解析 `04-business-enum.md` **103** 个枚举标识、重复 `{}`；API / PageSpec 引用的 https_mode、listen_scope、panel_cert_source、cert_status、config_effect_mode、panel_update_state、panel_role、panel_lang、panel_palette 均在池（逐项 `True`）；本轮零新增 / 零扩值（api:235/666；admin:68、367 为 8/8 既有补列；readonly:44）。
4. 重跑计数：PRD IN **12** / OUT **13** / N2 **59** 行 / 第五部分规则 **28** 行 / FR-01~FR-25 **25** 条；BA L3 **7** / L4 **23**；AA 子模块 **23**（S-06-01~S-12-04，含 S-70 与 S-09-03）；FL 管理员菜单行 **18** / 只读 **14**。
5. 重跑日期：BA/AA/FL/PRD/domain-model/API/contract/双 PageSpec/聚合视图头部「最后更新」均为 **2026-12-28**，且与各文档内最新版本记录日期一致（脚本 max 日期核对）。
6. 重跑残留词扫描：`MVP 固定` 在 panel-core API / PageSpec 中 0 命中（仅 domain-model 其他模块历史行）；`建议但强制` 在三份文档 0 命中；`9 Card` 仅存于 readonly:115 历史 v1.5 更新记录行（非当前口径）；`v1.9）` 在 FL:13 已消除。
7. `node C:/Users/zhang/.zcode/cli/plugins/cache/ai-project-engine-market/ai-project-engine/1.2612.3.2/payload/engine/cli/bin/engine-cli.js check dougong-panel --root D:/Project/dougong-panel`：编辑 INDEX 前 **11 pass / 0 warn / 0 fail**；编辑 INDEX 后复跑仍 **11 pass / 0 warn / 0 fail**（C-10：19 个 module 条目结构有效）。
8. 既有代码锚点核对（复用上轮实读结果并本轮复核存在）：`main.go:275` 的 `panel-settings` Key、`028_user_pref.sql` 表结构、`pref.go` PrefRepo、`menu.go` TreeFor、前端 `api/panel.ts` / `types/panel.ts` / `stores/panel.ts` / `MainLayout.vue` / `settings/index.vue` 均存在且与契约所指位置一致。

---

## 第 1 轮修复项闭环核验（W-01~W-07）

| 原编号 | 修复内容 | 复验结果与当前证据 |
|--------|---------|-------------------|
| W-01 | FL:13 的 AA 版本指针滞后 | **已闭环**：`function-list-panel-core.md:13` 现写 `application-arch-panel-core.md v1.10`，与 AA v1.10（`application-arch-panel-core.md:5`）及 FL 更新记录:503 一致 |
| W-02 | PRD T9 行与结论计数不一致 | **已闭环**：`prd-panel-core.md:330` 已改为 `| T9 | 输入输出规格 | 受限适用 | ✅ | ...`；`:347` 已改为「T 适用项 6/6 通过（4 项 N/A 有据）」，与 :416「T9 维持受限适用」、:422「T 适用项 6/6 通过（T1/T1a/T6/T7/T8/T9；4 项 N/A 有据）」一致 |
| W-03 | API 1.4 将持久化偏好列在过程数据行 | **已闭环**：`api-panel-core.md:72` 过程数据行仅保留「菜单显示偏好派生的侧栏可见项与分组显示态（v3.11…读时展示态 P2，D-P36）」；新增 `:74`「**账号持久化偏好配置值（v3.11，入库但不建接口对象）**：账号菜单显示偏好（user_pref 表键 panel.hiddenMenus…非过程数据…与 domain-model v1.41 口径一致）」，与 `domain-model.md:931` 一致 |
| W-04 | 语言/外观残留旧句与枚举表/字典漏列 | **已闭环**：`api-panel-core.md:237` 改为 `lang 为 panel_lang 枚举字符串（zh-CN / en-US…）`；枚举表新增 `panel_lang`（:232）与 `panel_palette`（:233），表头 :222 注「v3.11 补列既有引用」；`admin/panel-core.md:65-66` 字典表补两行、:68 改写旧句、§8 检查 2 改为 `8/8`（:367）；`readonly/panel-core.md:44` 字典与 :99 检查 7 补列两枚举；`MVP 固定` 在 panel-core API / PageSpec 中 0 命中 |
| W-05 | 「建议但强制 HTTPS」笔误 | **已闭环**：`business-arch-panel-core.md:13`、`function-list-panel-core.md:13`、`prd-panel-core.md:130` 均已改为「建议但不强制 HTTPS」；全局扫描 `建议但强制` 0 命中 |
| W-06 | CHANGELOG 记录的 doccenter generatedAt 滞后 | **已闭环**：`00-architecture/CHANGELOG.md:13` 现记 `generatedAt 2026-12-28T14:35:08.384Z（D1 归档后首次生成 14:30:19Z，D2 领域模型更新后再次刷新）`，与 `doc-center.json` 实际 `_generated.generatedAt=2026-12-28T14:35:08.384Z` 一致（脚本核对 18 域） |
| W-07 | readonly 第 8 节「9 Card」计数残留 | **已闭环**：`readonly/panel-core.md:95` 第 8 节检查 3 已改为「10 Card，v1.13：+菜单显示个人偏好行…」，与 :56/:108 一致；`9 Card` 仅余 :115 历史 v1.5 更新记录（历史事实，不改） |

---

## PRD就绪检查

| 层级 | 通过/总数 | 状态 |
|------|----------|------|
| 第一层（G1-G5） | 5/5 | PASS |
| 第二层（T1-T9） | 适用 6/6（T2/T3/T4/T5 N/A 有据）；合计 10 项 = 6 通过 + 4 N/A | PASS |
| 第三层（N1-N4） | 4/4 | INFO / PASS |

### 第一层：通用必检项（G1-G5）

| # | 检查项 | 结果 | 证据位置 |
|---|--------|------|---------|
| G1 | 业务目标 | PASS | `prd-panel-core.md:13-19`（宿主基座目标；v1.14 增量目标：按账号隐藏/显示侧栏菜单项、默认全部显示、隐藏 ≠ 禁用、除面板设置外可隐藏、一键显示全部、不写审计/不新增权限键） |
| G2 | 功能范围 | PASS | `prd-panel-core.md:23-56`（IN 12 行含 IN-12 侧栏菜单显示偏好:38；OUT 13 行含 OUT-13 菜单隐藏范围扩展不做项:56；脚本计数 12/13） |
| G3 | 角色定义 | PASS | `prd-panel-core.md:60-69`（管理员 / 只读 / 自定义角色 custom-<id> / 访客；v1.14 全员可维护本人偏好、无代改、只读写偏好不违反 ADR-018；与 AA S-09-03:279、API 3.3:165-166、双 PageSpec 一致） |
| G4 | 领域对象 | PASS | `domain-model.md:44`（零新领域对象、A1-A4 0-1 通过、非聚合根不单列）、`:386-388`（1 聚合根 panel_config + 1 实体 HTTPS 证书 + 1 值对象配置生效分类）；`prd-panel-core.md:314`（G4 行）；`prd:38/102`（user_pref 键 `panel.hiddenMenus`） |
| G5 | 对象关系 | PASS | `domain-model.md:386-388`（1:1 隶属 panel_config）+ `:579`（user_pref 偏好存储载体，非 OHS 业务契约）；`prd-panel-core.md:315`（G5 行：无子流程、无关联领域对象）；API 1.4:70-74 |

### 第二层：按类型必检项（T1-T9）

| # | 检查项 | 适用性 | 结果 | 证据位置 |
|---|--------|--------|------|---------|
| T1 | 业务字段 | 适用 | PASS | `prd-panel-core.md:102`（FR-25 输入/处理/输出/异常路径：隐藏 Key 列表、explicit、`panel.hiddenMenus`、`panel-settings`）；`api-panel-core.md:427-428`（GET/POST 字段与校验）；`panel-core-frontend-contract.md:67-85`（MenuPrefsData/MenuPrefsUpdateReq） |
| T1a | 被引用关系 | 适用 | PASS | `prd-panel-core.md:188-202`（:202 新增「侧栏菜单显示偏好（FR-25，v1.14）」被引用行：仅本模块 S-09-02/S-09-03 消费、不供其他业务模块、不新增跨模块 OHS）；`application-arch-panel-core.md:518/520`（无新增跨模块契约） |
| T2 | 状态流转 | 业务流程适用，本域无状态机 | N/A（有据） | `prd-panel-core.md:158-180`（第六部分声明 + 辨析表；:178 侧栏菜单显示偏好=配置值/读时派生展示态，非状态机）；`:323`（T2 行） |
| T3 | 审批规则 | 无审批语义 | N/A（有据） | `prd-panel-core.md:180`（全部配置操作管理员即时生效，无他人授权环节）；`:324`（T3 行） |
| T4 | 查询筛选条件 | 台账适用，本域无台账 | N/A（有据） | `prd-panel-core.md:184`（单例读；v1.14 按当前会话账号单值读取，无列表/筛选/分页；菜单树来自既有 `/panel/menu/list`）；`:325`（T4 行） |
| T5 | 导出需求 | 台账适用，无导出 | N/A（有据） | `prd-panel-core.md:186`（无导出需求）；`:326`（T5 行） |
| T6 | 对接系统 | 受限适用 | PASS | `prd-panel-core.md:327`（零遥测；三例外 ACME/更新检查/在线更新；v1.14 无新增外部系统）；`:200-201`（被引用外部源行） |
| T7 | 数据映射 | v1.13 起适用 | PASS | `prd-panel-core.md:328`（release 元数据→版本比较；在线更新资产映射；v1.14 无新增映射）；`:200` |
| T8 | 幂等策略 | v1.13 起适用 | PASS | `prd-panel-core.md:329`（v1.14：菜单显示偏好单键覆盖保存幂等收敛、读取容错按空数组回落、保存失败原值保持；API D-P35:63） |
| T9 | 输入输出规格 | 受限适用 | PASS | `prd-panel-core.md:330`（**已修复**：受限适用 ✅；更新检查单动作 I/O + FR-25 输入/输出/异常路径）；`:102`、`:206`、`:416`；`:347` 结论计数 6/6 一致 |

### 第三层：加分项（N1-N4）

| # | 检查项 | 结果 | 说明 |
|---|--------|------|------|
| N1 | 非功能性要求 | PASS | `prd-panel-core.md:206`（v1.14 锁定项：单键存储与去重、读取容错、单键覆盖写原子性、隐藏不改变鉴权/`menu/list`/路由可达、不写审计不新增权限键不新增迁移；未锁定项仅卡片 UI 细节归 D4） |
| N2 | 异常场景 | PASS | `prd-panel-core.md:208-270`（脚本实计 59 行；v1.14 新增 :260-270 共 11 行覆盖 panel-settings/未知/无权 Key 拒绝、重复去重、记录损坏回落、保存失败回滚、隐藏后直接 URL 可访问、权限变化保留、分组/子项隐藏、只读/自定义角色越权拒绝、切换账号不串用、升级新增菜单默认显示） |
| N3 | 业务规则细节 | PASS | `prd-panel-core.md:125-156`（脚本实计 28 行；v1.14 +4 条 :153-156：本域推导 + D2 口径-1~-3）；`:272`（N3 行） |
| N4 | 历史需求 | PASS | `prd-panel-core.md:273`（配置变更经 audit_log；v1.14 侧栏菜单显示偏好不写审计、无历史表，沿 appearance/language 先例）；`api-panel-core.md:652`（不写审计） |

---

## API文档完整性

> **异栈说明（go-vue3）**：validation 模板假定 Java 业务系统的条目（HTTP 业务接口统一 POST、统一 `Result<T>` 包装、`{module}_id` VARCHAR(32) 主键、MySQL 审计/乐观锁/软删除/编码/冗余成组、标签池、审批/驳回、TransactionTemplate、MQ/领域事件、dict/batch、withXxx/options、DDL COMMENT/字符集/引擎/金额数量类型等）按「异栈激活时以该栈规则替换」判 N/A；等价检查改用 go-vue3 栈规约与本仓既有约定：读 GET / 写 POST（api 3.1:116）、统一包络 `{code,message,data}`（3.1:117）、`/panel/{resource}/{action}` 三段式（3.1:114）、Cookie+CSRF（3.1:119-121）、错误码集中在 errcode（PANEL_* + 复用 AUTH_*/CERT_001/INTERNAL/RATE_LIMITED，3.4:177-291）、SQLite 单文件与单例表（api 5.3:515-561）、前端 TS 常量 enums.ts（PageSpec admin §3:70）与前端调用契约（panel-core-frontend-contract.md v1.0）。本增量**新增 HTTP 接口 2 个**（HTTP 21→23）、**零新表/零新列/零迁移/零新错误码/零新枚举/零新权限键/零新审计码**（api 6.1:589；增量 v3.11:639-715）。

| 章节 | 通过/总数 | 状态 |
|------|----------|------|
| 第1章 模块设计概述（CH1-001~012） | 12/12 | PASS |
| 第2章 跨聚合根设计（CH2-001~004） | 4/4 N/A（单聚合根已声明） | N/A（PASS） |
| 第3章 应用/基础设施层（CH3-001~016） | 13/16 适用通过 + 3 N/A（异栈） | PASS |
| 第4章 聚合根详细设计（CH4-001~073，87 项） | 39/87 适用通过 + 48 N/A（异栈/无对应语义） | PASS |
| 第5章 模块清单汇总（CH5-001~018，23 项） | 3/23 适用通过 + 20 N/A（异栈/无对应表/本轮零 DDL） | PASS |
| 全局一致性检查（GL 22 项） | 16/22 适用通过 + 6 N/A（异栈/项目裁剪） | PASS |

### 第1章 模块设计概述（CH1-001~012，12 项）

| 编号 | 结果 | 证据 |
|------|------|------|
| CH1-001 | PASS | `api-panel-core.md:13-15`（业务背景含问题、角色、价值；v3.11 第 ⑨ 项侧栏菜单显示偏好） |
| CH1-002 / 003 | PASS | `api-panel-core.md:21-23`（「本模块做」含 v3.11 菜单显示偏好；「本模块不做⑩」明确菜单显示偏好不做项） |
| CH1-004 | PASS | `api-panel-core.md:25-64`（D-P01~D-P36 决策与理由；v3.11 新增 D-P35:63 / D-P36:64） |
| CH1-005 | PASS | `api-panel-core.md:38`（D-P10 混合模式声明：全部对象自管、无 manage_mode、权限按角色区分；与 D-P35 账号级偏好不冲突） |
| CH1-006 | PASS | `api-panel-core.md:66-74`（1.4 领域对象总览：聚合根 panel_config、实体 HTTPS 证书、值对象配置生效分类、子流程 2、关联领域对象 无；过程数据行:72 仅派生侧栏可见项；:74 单列账号持久化偏好配置值——修复后一致） |
| CH1-007 | PASS | `api-panel-core.md:70`（子流程 2 项：面板证书自动续期任务、在线更新安装守护任务）；`:359-377`（4.1.3 I/O 契约表）；v3.11 零新增子流程（§D:674） |
| CH1-008 / 009 | PASS | `api-panel-core.md:70`（关联领域对象：无）；`:72-74`、`:100`（跨域均为 OHS 消费，无「服务集成关系」对象）；`:76-85`（1.5 上下文映射） |
| CH1-010 | PASS | `api-panel-core.md:76-85`（上游/下游上下文映射完整；v3.11 新增面板前端消费行:84） |
| CH1-011 | PASS（异栈适配） | `api-panel-core.md:76-85`（上下文、关系、机制分列；上下文列为 account-auth/site-mgmt/db-tools 等上下文名） |
| CH1-012 | PASS | `api-panel-core.md:76-85`（消费/被消费/间接外呼归属明确；无外部数据同步方向问题；偏好仅本模块读写） |

### 第2章 跨聚合根设计（CH2-001~004，4 项）

| 编号 | 结果 | 证据 |
|------|------|------|
| CH2-001~004 | N/A（单聚合根，有据） | `api-panel-core.md:87-104`（§2 单聚合根声明：2.1 关系图仅 panel_config 1:1 HTTPS 证书；2.2 无跨聚合不变量，v3.11 偏好单键 UPSERT 不参与聚合事务；2.3 无跨聚合编排；4.1.5 无 MQ/事件总线:467；v3.11 零新增:488） |

### 第3章 应用/基础设施层设计（CH3-001~016，16 项）

| 编号 | 结果 | 证据 |
|------|------|------|
| CH3-001 | PASS | `api-panel-core.md:114`（路径格式 `/panel/{resource}/{action}`；v3.11 新增资源 menu-prefs） |
| CH3-002 | N/A（异栈） | 项目读=GET、写=POST（`api-panel-core.md:116`）；v3.11 menu-prefs get=GET / update=POST（:400-401） |
| CH3-003 | N/A（异栈） | 项目统一包络 `{code,message,data}`（`api-panel-core.md:117`）；v3.11 沿用（:647-648） |
| CH3-004 | PASS | `api-panel-core.md:114`；脚本核对 23/23 接口均 `/panel/{resource}/{action}` 三段式（无例外） |
| CH3-005 | N/A（异栈） | 项目无 operList 约定；PageSpec admin §4/§6 声明无列表/详情页（`:94-96`、`:327-329`） |
| CH3-006 | PASS | `api-panel-core.md:121`（中间件链 EntryPathGuard→HostGuard→RateLimit→InitGuard→AuthRequired→CsrfGuard→RoleRequired）、`:123`（用户类型标注：menu-prefs 登录会话即可、不挂 RequirePerm）、`:165-166`（权限矩阵） |
| CH3-007 | PASS | `api-panel-core.md:123`、`:165-166`；PageSpec admin Action:43-44；readonly Action:36-37（两角色与自定义角色可调，仅本人） |
| CH3-008 | PASS | `api-panel-core.md:126-141`（3.2 依赖与约束，v3.11 新增 user_pref 表复用行:132、`MENU_PREFS_VALUE_MAX_BYTES`） |
| CH3-009 | PASS | `api-panel-core.md:471-488`（5.1 对外服务清单；:488 v3.11 侧栏菜单显示偏好行）；`:76-85`（上下文映射） |
| CH3-010 | PASS | `api-panel-core.md:145`（角色：admin/readonly；:165-166 含自定义角色说明）；`prd-panel-core.md:60-65`（4 类角色） |
| CH3-011 | PASS | `api-panel-core.md:149-173`（权限矩阵 23 行；v3.11 +menu-prefs 两行）；脚本核对与 4.1.4 23 行一一对应 |
| CH3-012 | PASS | `api-panel-core.md:175`（数据权限规则：无行级隔离；user_pref 按 user_id 隔离并随用户删除级联；v3.11 偏好无跨账号参数） |
| CH3-013 | PASS | `api-panel-core.md:222-235`（枚举引用清单 8 项：6 既有 + panel_lang:232 / panel_palette:233 补列 + v3.11 零新增注:235）；PageSpec admin §3:56-68（8 字典 Key + panel_role） |
| CH3-014 | PASS | `api-panel-core.md:222`（均在 `04-business-enum.md` 定义）；PageSpec admin §3:56（取值=04-business-enum 定稿） |
| CH3-015 | PASS | `api-panel-core.md:177-218`（PANEL_001~025 + 复用 AUTH_001/002/003/008/012、CERT_001、INTERNAL、RATE_LIMITED；v3.11 注:214 新增 0 个，复用 AUTH_012 field=hidden/clearAll/body）；增量 §B:654-662（全局唯一性核验） |
| CH3-016 | PASS（按需） | `api-panel-core.md:268-291`（配置项表；v3.11 无新增配置键，账号偏好为 user_pref 键 `panel.hiddenMenus`，3.4 常量:264-266、D-P35:63） |

### 第4章 聚合根详细设计（CH4-001~073，87 项）

> panel-core 为单聚合根 `panel_config`（+1:1 实体 `panel_cert`）；本轮 v3.11 零新领域对象、零 DDL、零新子流程、零新错误码、零新枚举；侧栏菜单显示偏好为账号级单值偏好（user_pref 键 `panel.hiddenMenus`），不参与聚合事务。

| 结果 | 条目（共 87 项） | 证据 / 说明 |
|------|-----------------|-------------|
| PASS（39 项） | CH4-001~004、006、009~013、018~020、028~031、034~035、037、041~043、045、049~054、056~057、063~065、070~073 | 001 混合模式声明（D-P10:38）；002 表结构组合 panel_config + panel_cert（4.1.1:301）；003 对象角色（1.4:70、4.1.1）；004 对象关系（2.1:91-98）；006 业务字段（4.1.1:305-335）；009~013 枚举定义/对照池/来源/零新增/池无重复（3.4:222-235，脚本 103 个枚举 0 重复）；018 不变量 I-P01~I-P11（4.1.1:337-351）；019 领域服务含 MenuPrefsService（:353）；020 业务常量含 MENU_PREFS_*（3.4:241-266）；028~031 子流程契约（4.1.3:359-377，v3.11 零新增）；034~035 管理接口/服务接口（4.1.4:383-407、5.1:471-488）；037 写接口权限标注（3.3:149-173、4.1.4 权限列、4.1.4:652）；041~042 服务依赖与引用一致（3.2:126-141、5.1、4.1.5:467）；043 请求参数（4.1.4:411-435、:427-428）；045 响应（4.1.4:411-435、:427-428）；049~054 枚举注释/不内联/业务规则/跨接口复用/校验规则/写接口权限（3.4:222-235、4.1.4:437/427-428/650-652、D-P35/D-P36:63-64）；056 服务方法规格（4.1.5:467 PrefStore、4.1.4 CLI 表:443-461）；057 触发来源仅审计（3.4 审计动作码:239、audit_source 枚举池:23；v3.11 不写审计）；063 操作日志需求（PRD N4:273；API:652 不写审计）；064 跨接口复用规则（4.1.4:437，MenuPrefsService 统一）；065 枚举表只引用不重定义（3.4:222/235）；070 主数据默认不发 MQ（4.1.5:467 无 MQ/事件总线）；071 仓储契约（4.1.5:467 ConfigRepository/CertRepository/PrefStore）；072~073 关联域调用与对象一一对应（1.5:76-85、4.1.5:467，关联领域对象 0、v3.11 零新增） |
| N/A（48 项） | CH4-005a~005g、007~008、014~015、016a~016f、017、021~022、023~027、032~033、036、038~040、044、046~048、055、058a~058c、059a~059b、060~062、066~069 | 异栈/项目无对应语义：005a~g 审计字段/乐观锁/软删除/业务编码/编号/来源标识/manage_mode（异栈：panel_config 仅 updated_at，单例表 id=1，变更审计经 account-auth audit_log，D-P10 自管）：4.1.1:309-322、5.3:517-544；007~008 主键命名与类型（异栈：SQLite INTEGER PK CHECK(id=1)，非 VARCHAR(32)，无 AUTO_INCREMENT）：5.3:517-544；014~015/016a~016f 冗余成组与部门字段（本模块无页面冗余字段/无部门维度）：4.1.1:307-335；017 数据溯源（无外部数据溯源对象）：1.4:70-74、domain-model:490；021~022 标签池（无标签体系，已声明无对应章节）：4.1.4 无标签池、PageSpec §3:68；023~027 状态机/审批/驳回/状态历史（无生命周期状态机与审批）：4.1.2:355-357、PRD:158-180、domain-model:44；032 子流程内部领域模型（过程数据/文件事实）：domain-model v1.33 增量、:931；033 接口清单按三层模型分组（异栈：按 HTTP 路径 + CLI 入口组织）：4.1.4:383-407/439-461；036 workflow-callback（无工作流/审批引擎）：D-P10:38、4.1.5:467；038~040 动作接口模型（异栈：无独立动作接口概念，PageSpec Action 直接映射 HTTP）：PageSpec §2:26-52；044 分页 AO（无分页/列表）：PRD:184、PageSpec §4:94-96；046 字典 key/value（异栈：TS 常量 enums.ts，无 dict/batch）：PageSpec §3:70；047 operList（无业务流程/无 operList）：PRD:184、PageSpec §4/6:94-96/327-329；048 options 接口（异栈：无 options 约定，菜单树走 /panel/menu/list）：API 4.1.4:395/429；055 错误码格式（异栈：项目 PANEL_*/AUTH_*/CERT_001/RATE_LIMITED 体系，本轮新增 0）：API 3.4:177-218/662；058a~c 事务边界模板（异栈：单事务 SQLite 写 + 同事务审计；偏好单键 UPSERT）：4.1.4、:652；059a~b/066~069 MQ/领域事件/businessType（无 MQ/事件总线）：4.1.5:467、:652；060~062 标签重建/diff（无标签）：API 无标签池、PageSpec §3:68 |

### 第5章 模块清单汇总（CH5-001~018，23 项）

| 编号 | 结果 | 证据 |
|------|------|------|
| CH5-001 | PASS | `api-panel-core.md:471-488`（5.1 对外服务清单 8 行，含 v3.11 侧栏菜单显示偏好行） |
| CH5-004 | PASS | `api-panel-core.md:500-513`（5.2 SQL 清单 #1~#10；v3.11 +#9 读 user_pref、#10 UPSERT user_pref，复用 PrefRepo） |
| CH5-005 | PASS | `api-panel-core.md:515-561`（5.3 DDL：panel_config / panel_cert 两表；v3.11 零 DDL 零迁移说明:561；与 domain-model v1.41 一致） |
| CH5-002 / 003 | N/A（异栈/非业务单据） | 项目无 options/detail/list 命名约定与审批回调；本模块非主数据业务单据（API 1.4:70-74、4.1.4:395/429） |
| CH5-006、007、008a~c、009~012、013a~d、014~018 | N/A（异栈/无表或本轮零 DDL） | 006 字段 COMMENT（SQLite DDL 无 COMMENT，字段说明见 4.1.1:307-335）；007 标准字段（异栈：仅 updated_at；4.1.1:322/335）；008a~c 主键/外键（单例表 id CHECK(id=1)、panel_cert 无外键，5.3:517-544）；009 主键类型（SQLite INTEGER，非 VARCHAR(32)/无 AUTO_INCREMENT）；010 字符集/引擎（SQLite 无 utf8mb4/InnoDB 选项）；011~012 索引命名/长字段索引（本轮零 DDL、单例表无额外索引；5.3:561）；013a~b 金额/数量（无此类字段）；013c 整数状态码（异栈：枚举以 TEXT CHECK 存储，5.3:520-542）；013d 布尔（SQLite INTEGER 0/1，3.4:237/5.3:523-528）；014~018 扩展/标签/附件/操作日志/审批表（无此类表：4.1.5:467、5.3:517-544、domain-model:386-388/929-934） |

### 全局一致性检查（GL 22 项）

| 编号 | 结果 | 证据 |
|------|------|------|
| GL-001a | PASS | 各文档头部「最后更新」= 最新记录日期 2026-12-28（脚本核对：BA/AA/FL/PRD/DM/API/contract/双 PageSpec/聚合视图；如 API:5/7 与 :589、PRD:5/7 与 :446、admin:5/7 与 :401、readonly:5/7 与 :108） |
| GL-001b | PASS | 必填章节存在且非空（API 1.1~6.3 全存在，脚本 `missing []`；PageSpec 1~9 节完整；M1:696） |
| GL-002 | PASS | 跳过项均注明原因（2 单聚合根声明:87-104；4.1.2 无状态机:355-357；4.1.5 无 MQ:467；PageSpec §4 无列表:94-96、§6 无详情:327-329；无标签池/无审批已声明） |
| GL-003 | PASS | D-P10 混合模式声明（:38）与全对象自管口径一致；v3.11 偏好不设 manage_mode、无非自管对象（D-P35:63） |
| GL-004 | PASS | 1.4 对象总览（:70-74）：聚合根 panel_config、实体 HTTPS 证书、值对象配置生效分类、2 子流程 ↔ 4.1.1/4.1.3 一一对应；v3.11 账号偏好为独立「账号持久化偏好配置值」行:74（非过程数据、非独立接口对象/领域对象），过程数据行:72 仅派生侧栏可见项，与 domain-model:931 一致 |
| GL-005 | PASS | 1.4 子流程 2 项 ↔ 4.1.3 两个子流程表（:359-377）一一对应；v3.11 零新增子流程（§D:674） |
| GL-006 | PASS | 1.4 关联领域对象=无（:70）；1.5（:76-85）/4.1.5（:467）/5.1（:490-498）均为 OHS 消费/被依赖说明，无关联领域对象；v3.11 无新增 OHS（:652/672） |
| GL-007 | PASS | 3.3 角色矩阵（:149-173）与 4.1.4 权限列、PageSpec 各角色一致（admin 写 / readonly 只读 / menu-prefs 两角色与自定义角色本人）；无状态流转角色 |
| GL-008 | PASS（无 MQ） | 3.2 依赖方与 4.1.5/1.5 领域事件消费方一致：无 MQ/事件总线（:467）；v3.11 不写审计、不触发配置变更通知（:652） |
| GL-009 | PASS | 脚本核对 4.1.4 23 条接口全部 `/panel/{resource}/{action}` 三段式（0 例外）；v3.11 新增 2 接口均三段式（:400-401、:114、:697） |
| GL-010 | N/A（异栈） | 项目读 GET / 写 POST（api 3.1:116）；v3.11 get=GET、update=POST（:400-401） |
| GL-011 | N/A（异栈） | 项目统一包络 `{code,message,data}`（api 3.1:117）；v3.11 沿用（:647-648） |
| GL-012 | PASS | 写操作权限校验齐全：3.3 权限矩阵（:165-166）与 4.1.4 权限列/CSRF（:401、:652）；menu-prefs POST 登录会话 + CSRF（:428、:648） |
| GL-021 | PASS | API 引用枚举均在枚举池（脚本核对 9 项 `True`；3.4:222-235；v3.11 零新增:235/666）；修复后 panel_lang / panel_palette 已补列 API 枚举表:232-233 与 PageSpec 字典:65-66/44 |
| GL-022 | PASS | 枚举池脚本：`enum ids 103 dups {}`；4.1.4 增量 §C:666 声明零新增、零扩值 |
| GL-026 | PASS | 枚举字段来源枚举池（3.4:222-235；PageSpec §3:56-68；`hidden` 元素为菜单 Key 非枚举:235/666） |
| GL-027 | PASS | 枚举引用注明来源池文件（3.4:222「均在 04-business-enum.md 定义」；池为单表无章节号，沿既有先例；PageSpec §3:56；补列行:232-233/65-66 均注明来源 04-business-enum.md） |
| GL-028 | PASS | 业务枚举指向 04-business-enum.md；公共约定（布尔等）见 03-common-enums.md/3.4:237；无错池引用 |
| GL-029 | N/A（异栈） | 无 detail AO / withXxx 开关；单例配置 `GET /panel/config/detail` 全量返回（4.1.4:413） |
| GL-030 | N/A（异栈） | 无主/子表查询开关；SQL #2/#5 固定查询（5.2:504-510） |
| GL-031 | N/A（异栈/项目裁剪） | 无 options 接口；菜单树经 GET /panel/menu/list（4.1.4:395）；PageSpec §3:70 已声明无 dict/batch 偏差 |
| GL-032 | N/A（异栈/项目裁剪） | 项目无 dict/batch HTTP 端点，字典由前端 TS 常量 enums.ts 提供（PageSpec §3:70；api 3.4 无 dict 端点） |

### 模板机械自检（M1~M5）复核

| # | 自检项 | api-panel-core.md 自评（:694-700） | 本轮复核 |
|---|--------|-----------------------------------|----------|
| M1 | 章节结构完整 | ✅ | PASS（脚本核对 1.1~6.3 全部存在；增量已同步 1.1~1.5、2.2、3.1~3.4、4.1.1/4.1.2/4.1.4/4.1.5、5.1~5.3、6.1/6.3） |
| M2 | 接口路径格式 | ✅ | PASS（4.1.4 23 行全部三段式；3.3 权限矩阵 23 行一致；增量 §A 2 行与 21 既有合计 23） |
| M3 | 枚举引用有定义 | ✅ | PASS（枚举池 103 个标识无重复；9 个引用枚举均在池；修复后含 panel_lang / panel_palette；v3.11 零新增） |
| M4 | 未完成标记残留 | ✅ | PASS（占位符扫描 0 命中；§3.4/§6 无待填草稿；仅设计默认待复核项为确定默认值） |
| M5 | 变更记录（6.1 含本次更新行） | ✅ | PASS（6.1 v3.11 行:589，变更类型 interface_added/rule_added + 目标节号；6.3 升 MINOR 说明:607；增量 v3.11:639-715） |

---

## 前后端契约一致性

| 编号 | 检查项 | 状态 | 证据 |
|------|--------|------|------|
| CT-001 | API路径与PageSpec中的Action路径对齐 | PASS | API 4.1.4 23 接口 ↔ admin PageSpec Action 23 条（脚本 diff `set()`）；只读 Action 11 条 + 负空间 12 条 = 23；新增 `menuPrefsGet ↔ GET /panel/menu-prefs/get`、`menuPrefsUpdate ↔ POST /panel/menu-prefs/update` 在 api:400-401、admin:43-44/52、readonly:36-37/40、contract §2:31-34 一致 |
| CT-002 | 请求/响应字段与页面字段对应 | PASS | 字段矩阵：`hidden`/`explicit`/`clearAll`（api 4.1.4:427-428、增量 §A:647-648；contract §2:31-43、§3:71-84；admin Card 10:290-307；readonly:69）；store/接口命名 `menuPrefsGet`/`menuPrefsUpdate`、`MenuPrefsData`/`MenuPrefsUpdateReq`（contract §4:95-102、§5:112-120；admin:21、43-44）；无自造字段；保存返回同形 `{hidden, explicit:true}`（api:648；contract:34/41） |
| CT-003 | 枚举值在前后端一致 | PASS | 本轮零新增枚举/零扩值（api:235/666；admin §3:68）；字典 8 项值 ↔ 枚举池逐值一致（枚举池:31-34/79-80/87；admin §3:58-66；readonly:44；脚本 9 项均在池）；`hidden` 为菜单 Key 非枚举 |
| CT-004 | Action表中所有Action在API文档中有对应接口 | PASS | admin 23/23（无虚构/无未覆盖，admin §2:52、§8 检查 1:366）；readonly 11 可调 + 12 负空间（readonly §2:40、§8 检查 2:94）；机制型能力无接口即无 Action 已在 admin:52 逐项声明；contract §4 两函数一一对应 v3.11 新增两接口 |
| CT-005 | 列表页列字段来源于API的ListVO | PASS（异栈等价） | 无列表页/无 ListVO（admin §4:94-96；readonly:48）；菜单树数据源为既有 `GET /panel/menu/list`（api:395，响应结构不变），Card 10 两级菜单树来自 `panelStore.menuItems`（contract §7:178-182；admin:290-294） |
| CT-006 | 表单页字段来源于API的SaveAO | PASS（异栈等价） | 无 SaveAO 概念；Card 10 开关表单字段取自 `MenuPrefsUpdateReq {hidden?, clearAll?}` 与 `MenuPrefsData {hidden, explicit}`（contract §3:71-84；api:427-428；admin Card 10:292-311；切换即保存，无独立保存按钮:126/303） |
| CT-007 | 字典Key与后端枚举类对应 | PASS | 无新增字典 Key；8 个字典 Key 同源 enums.ts ↔ 枚举池（admin §3:56-66；readonly §3:44）；`panel-settings` 为菜单 Key 常量 `MENU_PREFS_PROTECTED_KEY`（api:265、admin §3:68），与 main.go:275 登记 Key 一致 |
| CT-008 | 分步表单时API含generate-id和save-{business}接口 | N/A | 无分步表单、无 generate-id/save-{business} 接口；Card 10 单卡逐项开关保存（admin:288-311、readonly:69、待复核项 5:426） |

---

## G1-01~G1-11 逐项结论

| 编号 | 检查项 | 结果 | 证据位置 / 说明 |
|------|--------|------|-----------------|
| G1-01 | 架构文档是否与模块设计一致 | PASS | BA v1.9（4 阶段 / 7 L3 / 23 L4:141-143、树:223）↔ AA v1.10（23 子模块，S-09-03:275-287、树:444-445）↔ FL v1.10（管理员 18 / 只读 14 菜单行:122-128/273-279，脚本计数；:13 引 AA v1.10）↔ PRD v1.14 FR-25:102 ↔ API v3.11 menu-prefs:400-401/427-428 ↔ PageSpec Card 10:288-311；聚合视图 business-arch.md v2.18（:9-11、:634、:772-776）与 function-list.md v2.19（:171/934、:1379-1380/1757-1758、:1950、:2067-2072）已同步；CHANGELOG:13 v1.6；doc-center 已刷新（generatedAt 2026-12-28T14:35:08.384Z，18 域含 panel-core v1.41）；「建议但强制」笔误已清零（W-05 闭环） |
| G1-02 | PRD 是否覆盖所有业务场景和角色 | PASS | 见「PRD就绪检查」：G 5/5、T 适用 6/6（T2/T3/T4/T5 N/A 有据）、N 4/4；FR-25 输入/处理/输出/异常路径覆盖（:102）；IN 12 / OUT 13（脚本计数）；管理员/只读/自定义角色（:60-69）；N2 59 行（:260-270 新 11 项）；规则 28 条（:153-156 新 4 条）；T9 行:330 与结论:347 已按最新口径统一（W-02 闭环） |
| G1-03 | API 设计是否完整（路径/请求/响应/错误码） | PASS | 新增 menu-prefs 2 接口（HTTP 21→23，api:589/639-715）：GET 无参 → `{hidden,explicit}`（:427/647）；POST `{hidden, clearAll?}` → 同形（:428/648）；校验顺序/合并语义/`panel-settings` 保护/4096 字节上限完整（:428/650）；错误码新增 0、复用 AUTH_001/002/003/012、INTERNAL（:214/654-662，全局唯一性核验）；枚举零新增（:235/666）；零 DDL 零迁移（:561/672）；SQL #9/#10（:512-513）；M1~M5 全过（脚本核对章节、23 路径三段式、占位符 0）；CH1 12/12、CH3 13/13 适用、CH4 39/39 适用、CH5 3/3 适用、GL 16/16 适用（异栈 N/A 见上） |
| G1-04 | 交互设计是否覆盖所有页面类型（列表/表单/详情/审批） | PASS | PageSpec admin v1.15 / readonly v1.13：设置页属于表单配置页（Card 10 菜单显示:288-311；只读差异表:56-70 含 Card 10 行:69）；列表页 N/A 声明（admin §4:94-96、readonly:48）；详情页 N/A 声明（admin §6:327-329、readonly:76-78）；审批 N/A（无审批流）；框架行为覆盖侧栏过滤与偏好加载（admin §7:346-347；readonly §7:85-86）；两文档第 8 节自检 30/10 项通过（脚本计数；含 readonly:95 已改为 10 Card，W-07 闭环）；待复核 7 项交互确认默认与 D4 剩余默认齐备（admin:418-432、readonly:123-137） |
| G1-05 | API 字段与交互规格字段是否对齐 | PASS | `MenuPrefsData {hidden:string[], explicit:boolean}` / `MenuPrefsUpdateReq {hidden?:string[], clearAll?:boolean}`（contract:71-84）↔ api 4.1.4:427-428 / 增量 §A:647-648 / §E:678-680 ↔ admin Card 10:290-307 / readonly:69；`menuPrefsGet/menuPrefsUpdate`、`loadMenuPrefs/saveMenuPrefs/clearHiddenMenus/resetMenuPrefs`、`hiddenMenus/menuPrefsLoaded/menuPrefsError` 在 contract §4/§5 与 PageSpec §1/§7 一致；失败提示、回滚、显示全部 clearAll 语义一致；无字段缺失/臆造；W-03/W-04 闭环 |
| G1-06 | 状态机定义是否完整（状态/流转/触发条件） | PASS（N/A 有据） | 0 状态机：PRD 第六部分:158-180（辨析表含 v1.14 行:178：隐藏集合为单值配置、分组/菜单可见性为读时派生展示态）；domain-model:44/931-932；API 4.1.2:355-357（v3.11 辨析补充）；PageSpec 业务类型:18（master_data + 动作型；v1.15 无状态机） |
| G1-07 | 枚举定义是否统一且无冲突（code+label 格式；API 引用的枚举均在枚举池有定义、无重复） | PASS | 枚举池脚本 `enum ids 103 dups {}`；API 3.4 引用的 https_mode/listen_scope/panel_cert_source/cert_status/config_effect_mode/panel_update_state/panel_lang/panel_palette 均在池（:31-34/79-80/87；API 枚举表:222-235、补列行:232-233）；PageSpec 8 字典 Key 同值（admin:58-66；readonly:44）；v3.11 零新增枚举/零扩值（api:235/666；admin:68；readonly:44）；`hidden` 元素为菜单 Key 非枚举；W-04 闭环 |
| G1-08 | 接口路径是否符合规范（/domain/resource/action） | PASS | 脚本解析 API 4.1.4 23 条接口：全部 `^/panel/[a-z0-9-]+/[a-z0-9-]+$` 三段式、无重复、无非三段路径；v3.11 新增 `/panel/menu-prefs/get`、`/panel/menu-prefs/update`（api:114/400-401/697）；3.3 权限矩阵 23 行与 4.1.4 一致 |
| G1-09 | 设计文档 changelog 是否已填写 | PASS | CHANGELOG.md:13（v1.6 panel-core 增量；doccenter generatedAt 已与文件一致，W-06 闭环）；BA:322（v1.9）；AA:594（v1.10）；FL:503（v1.10）；PRD:446（v1.14）；domain-model:777（v1.41）；API:589（6.1 v3.11）+607（6.3）+ 增量 v3.11:639-715（变更摘要:715）；contract:245（v1.0）；admin:401（v1.15）；readonly:108（v1.13）；聚合视图 business-arch.md:634 / function-list.md:1950 + 增量节；头部日期均 2026-12-28 与最新记录一致（脚本）；W-01 闭环 |
| G1-10 | 状态索引（{ws.index}）模块状态是否已更新 | PASS | INDEX.md:79-90：panel-core stages requirement/api/interaction=complete（:82-84，2026-12-28 注记含 BA v1.9/AA·FL v1.10、prd v1.14、domain-model v1.41、api v3.11 + contract v1.0、admin v1.15/readonly v1.13）；本轮按 ask 更新 `gates.gate1` 为 `{status: pass, note: 2026-12-28 Gate 1 第 1 轮修复后复验 PASS…}`（:89）并同步 pipeline `panel-core-menu-visibility-d1` note（:5-9，status 保持 partial）；编辑后 `engine-cli check` 实跑 **11 pass / 0 warn / 0 fail**（C-10 通过，19 个 module 条目结构有效） |
| G1-11 | 跨阶段模型一致性（API 领域对象 ↔ D2 领域模型；PageSpec Action ↔ API 接口） | PASS | API 领域对象：1.4:70-74 / 4.1.1:307-353 / 4.1.5:467 ↔ domain-model v1.41（:44 零新领域对象、`:386-388` 1 聚合根+1 实体+1 值对象、`:579` user_pref 偏好载体、`:925-935` 增量 v1.41 零新表迁移/零枚举/零状态机）；API:72 过程数据仅派生侧栏可见项、:74 单列账号持久化偏好配置值，与 domain-model:931 一致（W-03 闭环）；Action↔API：admin 23 ↔ API 23（脚本 diff `set()`）、readonly 11 + 负空间 12 = 23（CT-001/CT-004）；PageSpec 字段与 contract 一致（CT-002/CT-006）；`/panel/menu/list` 响应结构不变（api:429/652、PageSpec/contract 一致） |

---

## 阶段汇总预检（S1~S8）

| # | 检查项 | 结果 | 说明 |
|---|--------|------|------|
| S1 | 三文档全局检查 | PASS | BA 4 阶段/7 L3/23 L4（脚本 7/23；:141-143）；AA 23 子模块（脚本 S-06-01~S-12-04 含 S-70、S-09-03）；FL 管理员 18 / 只读 14 菜单行（脚本）；BA/AA/FL 头部与更新记录均记 2026-12-28（:7/:322、:7/:594、:7/:503）；FL:13 引 AA v1.10（W-01 闭环）；聚合视图 business-arch.md v2.18 / function-list.md v2.19 结构计数一致且增量节已登记；CHANGELOG v1.6（:13）；doc-center 18 域含 panel-core v1.41（generatedAt 2026-12-28T14:35:08.384Z） |
| S2 | PRD 完备性检查 | PASS | G 5/5、T 适用 6/6（T2/T3/T4/T5 N/A 有据）、N 4/4；FR-01~25 全（脚本 25）；IN 12 / OUT 13；N2 59 行；规则 28 条；FR-25:102 完整；T9:330「受限适用 ✅」与 :347「6/6（4 项 N/A 有据）」一致（W-02 闭环）；N1:206、待复核-6~11:296-301；「建议但不强制」已统一（W-05 闭环） |
| S3 | 领域模型分离完成 | PASS | domain-model v1.41：1 聚合根 panel_config + 1 域内对象-实体 HTTPS 证书 + 1 值对象配置生效分类；v1.41 零新领域对象/值对象/子流程/关联领域对象/状态机/表迁移/枚举；A1-A4 判定落盘（:44）；user_pref 键 panel.hiddenMenus 同表同口径（:579/:925-935）；业务域清单 panel-core 行已补（:352） |
| S4 | API 文档全局模板合规性检查 | PASS | M1~M5 全过（API:696-700；脚本核对章节存在、23 路径三段式、枚举 103 个无重复、占位符 0、6.1 v3.11 行）；GL 22 项 16 适用通过 + 6 N/A（异栈/项目裁剪）；4.1.4 23 接口与 3.3 权限矩阵 23 行一致；M3 自检与枚举表已包含 panel_lang/panel_palette（:232-233/698）；W-03/W-04 闭环 |
| S5 | API 文档变更摘要已生成 | PASS | API 6.1:589 v3.11 行（变更类型 interface_added/rule_added + 目标节号）；6.3:607 升 MINOR 说明；增量 v3.11:639-715（§A 接口契约:643、§B 错误码:654、§C 枚举/常量:664、§D 数据与迁移:670、§E 前端调用契约:676、§F 测试要点:684、§G 自检:690）；PRD 更新记录:446；domain-model:777；contract:245；双 PageSpec §9（admin:401、readonly:108）；BA/AA/FL 更新记录；聚合视图 v2.18/v2.19；CHANGELOG:13 |
| S6 | PageSpec 输出校验通过 | PASS | admin §8 30 项自检（:366-395，含 v1.15 检查 27~30:392-395、检查 2 字典 8/8:367）；readonly §8 10 项自检（:93-102，含检查 3「10 Card」:95、检查 7 字典补列:99、v1.13 检查 9~10:101-102）；Action 表 23/11+12 与 API 一致（脚本）；Card 10 字段/交互/失败态/加载态/无审计/按账号隔离/隐藏≠禁用/三主题与可访问性齐备（admin:288-311、readonly:69）；待复核小节 7 项 + D4 剩余默认（admin:418-434、readonly:123-139）；W-07 闭环 |
| S7 | 跨阶段一致性 | PASS | API 领域对象 ↔ domain-model v1.41 一致（零新对象；user_pref 键同口径；:44/:579/:925-935）；API 1.4:72-74 拆分过程数据与持久化偏好配置值（W-03 闭环）；PageSpec Action ↔ API 接口 23/23（脚本 diff `set()`）；字段 `hidden/explicit/clearAll` 在 API/contract/Card 10 一致；FR-09/FR-25 ↔ API D-P35/D-P36 ↔ PageSpec 框架行一致 |
| S8 | 枚举池无冲突 | PASS | `04-business-enum.md` 103 枚举标识无重复；9 个引用枚举（含 panel_lang / panel_palette）均在池（脚本 `True`）；v3.11 零新增/零扩值（api:235/666；PageSpec:44/68）；`hidden` 为菜单 Key 非枚举；W-04 闭环 |

---

## 建议项（WARN）

无。第 1 轮 W-01~W-07 已全部闭环（见上「第 1 轮修复项闭环核验」）；本轮占位符扫描、Action/API/枚举/日期/残留词重跑未发现新的非阻塞建议项。

---

## 待用户确认 / 未执行说明

- **设计默认待用户确认**（均为确定默认值而非空缺；D0 §2 选定 WARN 暂停确认策略，评审在 Gate 1 判定后由用户确认）：D1 AA 附录E R-01~R-06（`application-arch-panel-core.md:567-578`；FL 附录C:476-487 同）；D2 PRD 待复核-6~11（`prd-panel-core.md:296-301`）；D3 前端契约待复核 F-01~F-06（`panel-core-frontend-contract.md:230-239`）；D4 待复核 7 项交互确认默认与剩余默认（admin:418-434、readonly:123-139）。覆盖：偏好读取/保存接口与字段（独立于 appearance 的三段式 menu-prefs、explicit）、保存校验与拒绝/规范化（AUTH_012、重复去重、panel-settings 永不可隐藏）、权限变化保留与显示全部（clearAll）、生效路径（/panel/menu/list 不变 + 前端侧栏渲染层过滤）、卡片形态与每次切换即保存、加载时机与 localStorage 非最终依据、文案/组件名/三主题与移动端细节。
- **未执行**：Gate 1 为设计门控，未运行 Go `build/vet/test`、前端 `vue-tsc/vitest/build`、浏览器/实机渲染、Playwright 或服务启动验证（归 Gate 2 / 代码阶段）；D4 页尾提及的 FX-001~FX-141 清单文件不在当前 payload（本报告按 PageSpec §8 30/10 项自检与独立脚本复核，未声称全量 FX 已跑）；未复跑页面实机效果（暗/亮 × 三主题、键盘/屏幕阅读器）——设计文档已列为前端验收/Gate 2 事项。
- **范围说明**：本轮 Gate 1 评价对象为 panel-core 的 2026-12-28 侧栏菜单显示偏好增量（D1~D4 全部相关产物与聚合视图/领域模型/枚举/索引）及第 1 轮修复后的订正；既有 panel-core 历史增量的已归档结论除与本次一致性相关处外不重复复核；未修改任何设计文档。
- **本轮修改**：仅重写本报告 `05-reports/gate1-2026-12-28-panel-core.md`，并更新 `workspace/INDEX.md` 的 `modules[name=panel-core].gates.gate1`（status warn→pass，note 记为 2026-12-28 Gate 1 第 1 轮修复后复验 PASS）与 `pipeline[panel-core-menu-visibility-d1]` note（status 保持 partial）；更新前后 `engine-cli check` 实跑 **11 pass / 0 warn / 0 fail**。

---

## 总结

**判定：PASS**（无阻断、无遗留建议项；第 1 轮 W-01~W-07 全部闭环；G1-01~G1-11 11/11、S1~S8 8/8；6 类设计默认待用户确认）

- 第 1 轮闭环：W-01（FL:13 → AA v1.10）、W-02（PRD:330 T9 受限适用 ✅ + :347 6/6 计数一致）、W-03（API:72/74 偏好配置值与过程数据拆分，与 domain-model:931 一致）、W-04（API:232-233/237、admin:65-68/367、readonly:44/99 补列 panel_lang/panel_palette 并清理旧句）、W-05（BA:13 / FL:13 / PRD:130「建议但不强制」）、W-06（CHANGELOG:13 generatedAt 2026-12-28T14:35:08.384Z 与 doc-center.json 一致）、W-07（readonly:95 10 Card）**全部关闭**。
- 通过：`G1-01`~`G1-11` 全过（11/11），`S1`~`S8` 全过（8/8）；PRD 就绪 G 5/5、T 适用 6/6（4 项 N/A 有据）、N 4/4；API 文档完整性 CH1 12/12、CH2 4 N/A（单聚合根已声明）、CH3 13 适用 + 3 N/A、CH4 39 适用 + 48 N/A、CH5 3 适用 + 20 N/A、GL 16 适用 + 6 N/A（异栈替换均写明原因）；前后端契约 CT-001/002/003/004/005/006/007 PASS、CT-008 N/A；23 接口 ↔ Admin 23 Action 双向零差、Readonly 11 + 负空间 12 = 23；枚举池 103 个标识 0 重复、9 个引用枚举全在池、本轮零新增；零新领域对象/零新表迁移/零新错误码/零新权限键/零新审计码。
- 索引与校验：`INDEX.md` 的 `panel-core` module `gates.gate1` 已更新为 `pass`（含第 1 轮修复闭环与报告路径），pipeline `panel-core-menu-visibility-d1` note 已同步第 1 轮修复后复验 PASS；编辑后 `engine-cli check` 实跑 **11 pass / 0 warn / 0 fail**（19 个 module 条目结构有效）。
- 未执行项：构建/测试/实机页面渲染（Gate 1 不涉及）；FX 全量清单文件不在 payload，未按 141 项复跑（以 PageSpec §8 自检 + 独立脚本复核代替并已注明）。

**报告路径**：05-reports/gate1-2026-12-28-panel-core.md
