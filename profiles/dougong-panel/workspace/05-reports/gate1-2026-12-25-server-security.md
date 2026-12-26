# Gate 1 验证报告 — 设计→代码门控（server-security · 第 3 轮复验）

**模块**：server-security（服务器安全，新增第 18 个业务模块）
**检查时间**：2026-12-26（第 3 轮复验：第 2 轮修复后；报告文件名沿用批次日期 2026-12-25）
**API 文档版本**：server-security-api.md v1.0（Gate 1 WARN 自动修复轮订正，不升版本）+ server-security-frontend-contract.md v1.0（D4 同步订正 + Gate 1 WARN 自动修复轮，不升版本）
**检查员**：设计门控检查员（工作流子代理；只查不改，仅写本报告并更新 INDEX.gates.gate1 / pipeline 条目）
**判定**：**WARN**（无阻断：第 1 轮 W-01~W-10 保持闭环；第 2 轮残余建议 W-11~W-13 在现产物中仍存在（非阻塞）；G1-01~G1-11 11/11、S1~S8 8/8、PRD G 5/5 · T 适用 8/8（T3/T5 N/A 有据）· N 4/4、契约 CT-001~007 PASS + CT-008 N/A；无占位符、无契约断裂、无实质缺失；⚠️A1~A18、7 项交互确认默认与 D4 自行裁定默认按各文档记录「2026-12-26 用户睡前授权自动确认（临时规则）」已确认；B.1~B.5 已于 2026-12-26 在提供方 API 文档同步登记；doc-center 已刷新 generatedAt 2026-12-25T20:21:25.785Z）
**编号源**：engine-rules.md G1-01~G1-11（唯一编号源）；validation SKILL Gate 1 三块清单为执行展开；design SKILL S1~S8 为阶段完成度预检（不混用编号）

**本轮（第 2 轮修复后）产物变化核对**：

| 变化项 | 现场核对结果 |
|--------|-------------|
| 文件更新时间线（`find profiles/dougong-panel -type f -newermt "2026-12-26 04:19"`） | 仅 `05-reports/gate1-2026-12-25-server-security.md`（04:20:01，本报告上一版）、`00-architecture/function-list-server-security.md`（04:21:00）、`INDEX.md`（04:21:20）、`doc-center.json`（04:21:25）有更新；BA/AA/PRD/domain-model/API/前端契约/两份 PageSpec/枚举池/聚合视图/CHANGELOG/提供方文档均保持第 2 轮复验时点状态（mtime 03:54–04:10） |
| FL:15 页签/菜单表述清理 | function-list-server-security.md:15 删除旧「D1 建议 Order 710」与旧页签名「SSH 安全 / 登录防护…」，改为「Permission `security.view`、Order 710、图标 `shield`、页面布局（7 页签：SSH 防护 / 登录防护 / 系统用户 / 用户组与 sudo / 安全巡检 / 安全更新 / 任务记录）已定稿）；页面为单页 7 页签」；与 admin/readonly PageSpec 及 contract §2.2:51-59 一致（`SSH 安全 / 登录防护` 0 命中、`单页多页签` 0 命中、`单页 7 页签` 3 命中） |
| INDEX stages 注记 | INDEX.md:247-249 server-security stages（requirement 注记补「枚举 7 项定稿」、api 注记「W-06~W-08」、interaction 注记「W-01~W-10 闭环」）已由修复轮更新；本轮按 ask 更新 `gates.gate1`（:250-251）与 pipeline `server-security-d1` note（:5-9） |
| doc-center 刷新 | doc-center.json `_generated.generatedAt` 由 2026-12-25T18:58:01.312Z → **2026-12-25T20:21:25.785Z**，18 个 domains 含 `服务器安全（server-security）（v1.40 追加）`（json 实跑核对：`domains 18 ss True`） |
| W-11~W-13 对应位置 | **未检出修改**：prd-server-security.md `AUTH_012` 仍为 20 行 26 处（`SEC_001` 9 处）；api:385/:386 仍含「供提供方同步轮确认」「由提供方同步轮确认」各 1 处；api:620 与 api:650 仍为原表述；AA:478 表头仍为「状态 / 待同步落点」（1 处）→ 三项建议继续保留，详见「建议项」与「第 2 轮残余建议复核」 |

**基线文档（本轮实读，2026-12-26 第 2 轮修复后）**：

| 产物 | 版本 / 位置 |
|------|-------------|
| D0 澄清（输入） | d0-clarification-server-security-2026-12-26.md（Q1~Q8 用户结论；未改动） |
| D1 三文档 + 聚合视图 | business-arch-server-security.md v1.0（状态 已定稿 :6-7；3 L2 / 7 L3 / 18 L4 :114-224、树 :230-260；附录C :313-336；更新记录 :338-343）；application-arch-server-security.md v1.0（:6-7；18 子模块 :69-110、树 :412-449；附录B 跨模块 :461-538（B.2 :476-484）；附录C :540-557；附录D :559-677；更新记录 :679-684）；function-list-server-security.md v1.0（:6-7；:15 已清理；admin 18 / readonly 11 菜单行 :45-349；用户组页签 :172、fail2ban 进度 :108、审计必写 :212、7 枚举 :504；更新记录 :507-512）；聚合视图 business-arch.md v2.17（:9-11、:634-635、:758-766）、function-list.md v2.18（:9-11、:1938-1939、:2052、:2045-2051）；00-architecture/CHANGELOG.md v1.4 + v1.5（:11-12） |
| D2 PRD / 领域模型 | prd-server-security.md v1.0（状态 已定稿 :6-7；下游路径 :9；交付边界 :30；G1 :11-30；IN/OUT :34-82；G3 :84-92；FR-01~18 :98-149；规则 :162-200；安全模型→FR :202-212；T2 :214-245；T4/T5/T1a :255-274；N1~N4 :278-351；跨业务域集成 :355-368；待对齐 :385-397 已回填 :389-393；完备性检查 :399-459；更新记录 :461-466）；domain-model.md v1.40（:10-12；本域判定 :319-366；对象行 :475-485；存储映射 :720；集成 :691-699；v1.40 修复轮行 :772-773；增量 :903-920） |
| D3 API / 前端契约 | server-security-api.md v1.0（1393 行；:6-7；D-01~D-27 :25-55（D-16 :44、D-17 :45、D-19 :47、D-23 :51、D-27 :55）；领域对象 :57-65；上下文 :67-78；§3.1~§3.6 :99-387（枚举 :236-253、审计码 :255-283、常量 :285-319 含 SECURITY_SSH_DEFAULTS :298、B.1~B.5 :382-386、§3.6 标题 :376）；§4.1 :392-539（字段表 :400-416、结果 JSON :417-435、不变量 :437-447、状态模型 :453-466、接口 :472-518、仓储契约 :524-535、关联域 :538）；§4.2 :542-716（受管项 :548、默认回显 :565、跨接口复用 :618-621、ssh/update :648-669）；§4.3 :718-862；§4.4 :865-1057（I-21 :912、sudo/save :1037-1047）；§4.5 :1060-1131；§4.6 :1133-1203；§5.1~§5.3 :1208-1298（DDL :1275-1296）；§6.1 :1302-1338（v1.0 :1306 + 修复轮 :1307）；§6.4 :1341-1350；§6.5 :1351-1389；待复核 :1391-1393）；server-security-frontend-contract.md v1.0（1087 行；:6-7；§1 :12-34 含 http.ts:87 引用 :24；§2 :36-62（图标 :46、页签 :49-59）；§3 :64-150；§4 :152-806；§5 :808-878；§6 :880-1000（分页 10/20/50/100 :940）；§7 :1002-1054（SEC_001 :1008）；§8 :1056-1075；§9 :1077-1083（D4 同步行 :1082 + 修复轮行 :1083）） |
| D4 交互 | interaction/admin/server-security/server-security.md v1.0（969 行；:6-7；§1 :13-97；§2 41 Action :99-149；§3 9 字典 Key :151-205；§4.1~4.9 :207-793（用户组页签 :516-518、菜单 :838、行内错误页签列 :438）；§5 :795-818；§6 :820-828；§7 :830-840；§8 :842-867；§9 :869-874；§10 :876-915；待复核 :917-966（用户确认注记 :919、D4-6 :942、D4-19 :955、B.1~B.5 已同步表 :961-964））；interaction/readonly/server-security/server-security.md v1.0（296 行；:6-7；§1 :13-26；§2 15 读 + 26 负空间 :28-83；§3 :85-87；§4.1~4.9 :89-166；§5~§9 :168-210；§10 :212-251；待复核 :253-295（用户确认注记 :255、D4-R11 :283、同步状态 :296）） |
| 枚举池 | 01-solution/04-business-enum.md:106-112（7 项定稿：ssh_permit_root_login / ssh_key_type / security_check_status / security_task_action / security_task_status / security_check_fix_result / security_task_package_result）；既有复用 :18 panel_role、:22 audit_action、:23 audit_source、:29 audit_result、:63 package_manager_family（来源指针已改为 `server-security-api.md`） |
| 领域视图 | doc-center.json（`_generated.generatedAt=2026-12-25T20:21:25.785Z`，18 个 domains，含 `服务器安全（server-security）（v1.40 追加）` 与 `domainDetails`；本轮 json 实跑核对 `domains 18 ss True`） |
| 提供方同步登记（B.1~B.5，本轮复核） | api-account-auth.md v2.14（:7、:43/:45、:1026 v2.14 行、§C :1161、:1205 security.view / :1206 security.manage、计数 :1208 42 键/view 17/manage 16/sensitive 9、审计字典 :1248 与增量 :1324-1344（23 码 259→282））；api-panel-core.md v3.10（:7、:562、:601 菜单 `Icon:'shield'`/Order:710）；api-firewall.md v1.4（:7、:648、:672、增量 :925-939 `PortAllowStatus`/`ListenPortComparison`）；api-service-mgmt.md v1.3（:7、:259 `ReloadUnit(name) (JobResult, error)`、:268、:320、增量 :344-360）；api-env-mgmt.md v1.15（:7、:864、增量 :1124-1143 `SystemPackageGateway` 5 方法）；提供方 BA/AA/FL 同步注记 7 文件均含「跨模块同步注记」+「server-security」（business-arch-account-auth.md:380、application-arch-account-auth.md:650、function-list-account-auth.md:470、application-arch-panel-core.md:558、application-arch-firewall.md:565、application-arch-service-mgmt.md:287、application-arch-env-mgmt.md:458） |
| 既有契约 / 代码资产核对（本轮重跑） | `backend/internal/store/migrations/` 最大编号 049（050 空闲）；`backend/internal/service/auth/permissions.go:195/198`（40 键 / readonly 16 键，代码阶段同步 42/17）；`backend/cmd/dougong/main.go:503` firewall Order 700（`Order: 710` 0 命中）；`frontend/src/layouts/MainLayout.vue:94`（`shield: ShieldCheckmarkOutline`）、`:160`（`return MENU_ICONS[name] ?? AppsOutline`）；`frontend/src/types/enums.ts:1081`；`frontend/src/api/http.ts:22`（ApiError）、`:87`（handleGlobalError）、`:138`（request）；`frontend/src/i18n/locales/en-US/core.ts:638`；`backend/internal/errcode/` 无 SEC 命中；`backend/internal/adapter/sysd/gateway.go:146` `GetUnit(ctx context.Context, name string)`、`:159` `StartUnit(ctx context.Context, name string)` |

**本轮实跑方法与命令**（只读核对；Gate 1 为设计门控，未跑 Go/前端构建与测试）：

1. 核对第 2 轮修复后文件更新时间线与全部改动文件；重读 server-security 全部 D1~D4 产物、聚合视图、domain-model、枚举池、CHANGELOG、INDEX、doc-center 与提供方同步登记。
2. Python 3.12 内联脚本（`python -I - <<'PY'`，stdout UTF-8）实跑输出（本轮复跑）：
   - **接口 / 函数 / Action**：API §3.3 权限矩阵 41 行（`GET 15 / POST 26`）、§5.1 41 行；三段式正则 `bad []`；API §3.5 41 函数 ↔ 契约 §5 41 函数 `equal True`；admin §2 41 Action `equal True`；readonly 15 只读 == GET 集 `True`（差集 `[]`）、负空间 26 == POST 集 `True`。
   - **错误码 / 枚举 / 审计 / 不变量**：`SEC defs 44 44 complete True`；契约 §7 44 行同集 `True`；`api enum rows 12`；`audit 23 23`；`invariants 28 I-01 I-28 True`；`pool ids 103 dups {}`。
   - **DDL 实跑**（sqlite3 内存库执行 api:1275-1296 DDL）：`DDL OK, reject: UNIQUE constraint failed: index 'idx_security_task_inflight'`（12 列 / 3 索引 / CHECK 约束生效）。
   - **字段回溯**：admin/readonly 反引号 camelCase 词元 114 个，未匹配 5 个均为非 DTO 局部标识：`activeTab`、`handleSecurityError`、`operList`、`securityStore`、`sessionCurrent`。
   - **占位符扫描**（9 产物，模式 `TODO/TBD/FIXME/XXX/待填/待补/待定/按需填写/{按需`）：正文 0 处真实占位；仅命中 M4/10.2 自检说明行（api:1348、admin:909、readonly:245）。
   - **计数复核**：PRD `FR 18`、`IN 19`、`OUT 21`、`N2 50`；BA L4 18；AA 子模块 18；FL admin 18 / readonly 11。
   - **残留扫描**：workspace 全量（排除 05-reports）`shield-checkmark` -> `[]`、`api-server-security.md` -> `[]`、`interaction/admin/security` -> `[]`、`interaction/readonly/security` -> `[]`、`IV-21` -> `[]`；`PRD AUTH_012 26 lines 20`（`SEC_001 9`）；API `供提供方同步轮确认` 1 / `由提供方同步轮确认` 1；AA `状态 / 待同步落点` 1；doc-center `generatedAt 2026-12-25T20:21:25.785Z domains 18 ss True`。
3. **提供方同步复核**（本轮重跑）：account-auth v2.14（`| 41 | security.view |`、`| 42 | security.manage |`、`259→282`、23 码 `missing_audit=[]`）；panel-core v3.10（`Icon:'shield'`、`Order:710`）；firewall v1.4（`PortAllowStatus` / `ListenPortComparison`）；service-mgmt v1.3（`ReloadUnit(name) (JobResult, error)`）；env-mgmt v1.15（`SystemPackageGateway` / `InstallSystemPackages`）；7 个提供方 BA/AA/FL 文件 `sync-note: True`（含「跨模块同步注记」+「server-security」）。
4. **代码资产复核**（本轮重跑）：`grep -n "func (g \*Gateway) GetUnit\|func (g \*Gateway) StartUnit" backend/internal/adapter/sysd/gateway.go` → :146/:159（均带 `ctx context.Context`）；`http.ts:22/:87/:138`；`MainLayout.vue:94/:160`；`enums.ts:1081`；`core.ts:638`；`grep -rn "SEC" backend/internal/errcode/` 无输出；`ls backend/internal/store/migrations/ | tail -3` → 至 `049_migration_task.sql`；`main.go:503` Order 700、Order 710 0 命中。
5. **状态索引校验**：更新 INDEX 后运行 `node C:/Users/zhang/.zcode/cli/plugins/cache/ai-project-engine-market/ai-project-engine/1.2612.2/payload/engine/cli/bin/engine-cli.js check dougong-panel --root D:/Project/dougong-panel` → `汇总: 11 pass / 0 warn / 0 fail → 判定: PASS`（`C-10 INDEX.md schema：19 个 module 条目结构有效`）。

---

## 第 1 轮建议项闭环回归（W-01~W-10，保持关闭）

| 原编号 | 复验结果与证据（本轮复核仍成立） |
|--------|----------------------------------|
| W-01 | **闭环**：prd:9 下游改 `server-security-api.md` 与 PageSpec 实际路径；prd:389-393 待对齐-1~5 已落定/已同步/已确认/保留；prd:465 修复轮行 |
| W-02 | **闭环**：FL:108 页签内进度 + 2s 轮询（仅 SEC_041 跳任务记录）；FL:172「用户组与 sudo」独立页签；FL:212 审计必写 `security_update_index_refreshed`；FL:504 7 项定稿；FL:512 修复轮行 |
| W-03 | **闭环**：AA:537/:568/:589/:676-677/:684、BA:343、PRD:7/:465、domain-model:697/:772/:915、API:45/:324/:383/:565/:1307、契约 :6-7/:1083、两 PageSpec :6-7/:210/:874 均已回填定稿措辞（残余 PRD AUTH_012 见 W-11） |
| W-04 | **闭环**：workspace 扫描（排除 05-reports）`shield-checkmark` 0 命中；admin:6/:838/:942、readonly:184/:283、contract:46、API:45/:383、AA:469/:481、PRD:156、domain-model:917、provider api-panel-core:601 均为 `shield` |
| W-05 | **闭环**：workspace 扫描 `api-server-security.md` / `interaction/{admin,readonly}/security` 均 `[]`；contract:9 改 server-security 路径；contract:69 与池 :111-112 来源改 `server-security-api.md` |
| W-06 | **主体闭环**：API:620 已改为幂等检查先于风险确认（不要求 confirmDanger 直接 changed=false），与 API:650 及 D-07:35 一致；残余顺序表述见 W-12 |
| W-07 | **闭环**：API:298 新增 `SECURITY_SSH_DEFAULTS` 常量行；API:1039「写回链（I-21）」；`IV-21` 扫描 0 命中 |
| W-08 | **闭环**：API:398 明确「本聚合根**无标签池、无独立操作日志表**…」；GL-002:1357 证据一致 |
| W-09 | **闭环**：contract:1082 D4 同步订正行 + :1083 修复轮行；contract:24 `http.ts:87` 与实测 `frontend/src/api/http.ts:87` 一致 |
| W-10 | **闭环**：contract:940、admin:438、readonly:121 `pageSize` 均为 10/20/50/100（API 允许 1~100） |

---

## 第 2 轮残余建议复核（W-11~W-13，现产物仍存在）

| 编号 | 现产物核对结果 |
|------|----------------|
| W-11 | **仍存在（非阻塞）**：PRD `AUTH_012` 20 行 26 处（prd:102/:103/:110/:118/:120/:126/:127/:128/:135/:142/:148/:149/:320/:325/:326/:330/:332/:334/:338/:345），`SEC_001` 仅 9 处；D3 已统一 SEC_001（api:44/:187/:650），API/契约(:1008)/admin(:42)/readonly 全文 AUTH_012 为 0 |
| W-12 | **仍存在（非阻塞）**：api:620 与 api:650 对比，通用顺序仍为「写互斥（SEC_003）→ 对象存在/范围（含 SEC_013）」，明细为「sshd 已安装（SEC_013）→ 写互斥（SEC_003）→ 读取当前生效值合并（SEC_006）」；通用顺序未列 SEC_006 读取步骤 |
| W-13 | **仍存在（非阻塞）**：api:385（B.4）含「签名与实现 D3 建议供提供方同步轮确认」1 处、api:386（B.5）含「由提供方同步轮确认」1 处，而同行为「已同步」；AA:478 B.2 表头仍为「状态 / 待同步落点」1 处；B.4 消费者记 `ReloadUnit(ctx, name)` vs 提供方 api-service-mgmt:259 简写 `ReloadUnit(name)`（实测后端真实签名带 `ctx context.Context`，消费者记法符合真实签名） |

---

## PRD就绪检查

| 层级 | 通过/总数 | 状态 |
|------|----------|------|
| 第一层（G1-G5） | 5/5 | PASS |
| 第二层（T1-T9） | 适用 8/8（T3/T5 N/A 有据）；合计 10 项 = 8 通过 + 2 N/A | PASS |
| 第三层（N1-N4） | 4/4 | INFO / PASS |

### 第一层：通用必检项（G1-G5）

| # | 检查项 | 结果 | 证据位置 |
|---|--------|------|---------|
| G1 | 业务目标 | PASS | prd-server-security.md:11-30（D0 用户原话与 Q1~Q8 结论、解决的问题、服务对象 admin/readonly、安全底线、模块分界；:30 已回填 D3/D4 落定结果） |
| G2 | 功能范围 | PASS | prd-server-security.md:34-82（IN 19 行 / OUT 21 行，脚本计数 19 / 21） |
| G3 | 角色定义 | PASS | prd-server-security.md:84-92（管理员 / 只读用户 / 自定义角色按权限键；无访客面；敏感数据两角色均不返回；权限键 40→42） |
| G4 | 领域对象 | PASS | domain-model.md:319-366、:475-485（1 聚合根 security_task + 1 域内对象-实体 安全任务包结果 + 9 投影实体；无值对象新增）；prd:249-253；api:57-65 |
| G5 | 对象关系 | PASS | domain-model.md:475-485（「与上级关系」列）；prd:250-253；api:84-95（聚合内对象关系图 + 全机单在途约束） |

### 第二层：按类型必检项（T1-T9）

| # | 检查项 | 适用性 | 结果 | 证据位置 |
|---|--------|--------|------|---------|
| T1 | 业务字段 | 适用（台账/配置投影型） | PASS | domain-model.md:475-485；prd:100-149（FR-01~18 输入/输出）；api:400-416 / :548-562 / :726-732 / :871-892 / :1067-1081 / :1139-1147 |
| T1a | 被引用关系 | 适用 | PASS | prd:274（被引用零项 + 消费方视角 6 条 + 本机组件）；api:1210（无对外 OHS 服务契约、被引用零项） |
| T2 | 状态流转 | 适用（1 状态机） | PASS | prd:214-245（四态 + 重启恢复 + 13 项辨析）；domain-model:914；api:453-466；枚举池 :110 |
| T3 | 审批规则 | 不适用（无审批语义） | N/A（有据） | prd:245（写操作为管理员强确认即时动作，属访问控制/操作防护，非审批流） |
| T4 | 查询筛选条件 | 适用 | PASS | prd:257-270（10 类查询与筛选/排序/分页维度）；api:487-494、:944-947、:997-1000、:1025-1028、:1174-1177 等 |
| T5 | 导出需求 | 不适用（无导出） | N/A（有据） | prd:272、OUT #17（:78）；api D-24（:52：无文件导出/下载接口） |
| T6 | 对接系统 | 适用（集成对接型） | PASS | prd:151-160（B.1~B.5 已同步 :155-159 + help 备注 :160）、:355-368（跨业务域集成）；api:67-78、:376-387（B.1~B.5 已同步）；domain-model:691-699 |
| T7 | 数据映射 | 适用（映射与投影） | PASS | prd:100-149、:349；api:542-1203（逐对象事实源/映射/校验）；domain-model:477-485 |
| T8 | 幂等策略 | 适用 | PASS | prd:196、:349 ⑮；api 不变量 I-12、I-17、I-22(:912)、I-25、I-27 与各写接口幂等分支（:650、:705、:743、:838、:903、:1039、:1120、:1193） |
| T9 | 输入输出规格 | 适用（工具/操作/页面） | PASS | prd:100-149（每 FR 输入/处理/输出/异常路径）、:294-347（N2 50 异常场景，脚本计数 50）、:349；api 各接口请求/响应/错误码/JSON 示例（:623-1203） |

### 第三层：加分项（N1-N4）

| # | 检查项 | 结果 | 说明 |
|---|--------|------|------|
| N1 | 非功能性要求 | PASS | prd:278-292（运行形态/零遥测 R-09/性能与超时/并发与互斥/数据量级/安全/降级/兼容性/可观测性/i18n/权限与界面） |
| N2 | 异常场景 | PASS | prd:294-347（50 行，脚本计数 50；注：部分字段级错误仍写 AUTH_012 → W-11） |
| N3 | 业务规则细节 | PASS | prd:162-200（规则汇总 35 行）、:349（18 条补充）、:202-212（七道防线→FR 映射） |
| N4 | 历史需求 | PASS | prd:351（审计由 account-auth 保留 90 天；security_task 全量保留；写前备份 20 份；巡检不保留历史；历史由审计追溯） |

---

## API文档完整性

> **异栈说明（go-vue3）**：validation 模板中假定 Java 业务系统的条目（统一 POST、`Result<T>`、`{module}_id` VARCHAR(32)、MySQL 审计/乐观锁/软删除/编码字段、冗余成组、部门字段、标签池、审批/驳回、TransactionTemplate、MQ/领域事件、`{BIZ}_{OBJECT}_{ERROR}`、withXxx/options、dict/batch、DDL COMMENT/字符集/InnoDB/金额数量类型等）按「异栈激活时以该栈规则替换」判 **N/A**，不计失败；等价检查按 go-vue3 栈规约（backend-02-api-conventions.md）与项目既有先例执行：三段式 `/security/{resource}/{action}`、读 GET / 写 POST、包络 `{code,message,data}`（`msg→message` 项目偏差已登记 api:9/30）、符号错误码 `SEC_001~044`（沿 `MIG_`/`ENV_`/`APP_` 先例，D-16:44）、分页 `page/pageSize` + `{items,total,page,pageSize}`（D-02:30）、SQLite 单表 + JSON 内嵌列 + 部分唯一表达式索引（049 `idx_migration_task_inflight` 先例）、无 dict/batch HTTP 端点（前端 TS 常量字典）。

| 章节 | 通过/总数 | 状态 |
|------|----------|------|
| 第1章 模块设计概述 | 12/12 | PASS |
| 第2章 跨聚合根设计 | 4/4 N/A（单聚合根，已声明） | N/A（PASS） |
| 第3章 应用/基础设施层 | 16 项：13 适用通过 + 3 N/A（异栈） | PASS |
| 第4章 聚合根详细设计 | 87 项：适用/异栈替换通过 41 + N/A 46（Java 模板/无对应语义） | PASS |
| 第5章 模块清单汇总 | 23 项：适用/异栈适配通过 5 + N/A 18 | PASS |
| 全局一致性检查 | 22 项：18 适用/替换通过 + 4 N/A（项目裁剪） | PASS |

### 第1章 模块设计概述（CH1-001~012，12 项）

| 编号 | 结果 | 证据 |
|------|------|------|
| CH1-001 | PASS | api:13-15（业务问题、服务角色、业务价值三要素） |
| CH1-002 / 003 | PASS | api:17-23（做 / 不做两行非空；不做 19 条边界） |
| CH1-004 | PASS | api:25-55（D-01~D-27 决策 + 理由；D-17/D-23/D-27 已回填已同步状态） |
| CH1-005 | PASS（有据） | api:47（D-19 MIXED 全自管、不设 manage_mode）+ :396（§4.1.1 混合模式声明） |
| CH1-006 | PASS | api:57-65（聚合根 + 域内对象-实体 + 9 投影实体逐项标注角色） |
| CH1-007 | PASS（无子流程有据） | api:61、:468-470（4.1.3 无子流程）；domain-model:533 |
| CH1-008 / 009 | PASS | api:61（关联领域对象「无」）+ :520-538（4.1.5 关联域调用为 OHS 消费） |
| CH1-010 | PASS | api:67-78（上下文映射 8 行）+ :116-126（依赖方表） |
| CH1-011 | PASS（异栈适配） | api:67-78（上下文/关系与机制分列） |
| CH1-012 | PASS（无数据同步） | api:67-78、:522（无 MQ/领域事件；消费方；无同步源） |

### 第2章 跨聚合根设计（CH2-001~004，4 项）

| 编号 | 结果 | 证据 |
|------|------|------|
| CH2-001~004 | N/A（单聚合根） | api:80-95（仅 1 个聚合根 security_task；聚合内关系图 + 全机单在途约束；无跨聚合不变量/编排、无 MQ）；domain-model:475 |

### 第3章 应用/基础设施层设计（CH3-001~016，16 项）

| 编号 | 结果 | 证据 |
|------|------|------|
| CH3-001 | PASS | api:29（D-01 域前缀 `/security`）、:103 |
| CH3-002 | N/A（异栈） | 项目读 GET / 写 POST（api:9、:104；§3.3 矩阵 :132-176） |
| CH3-003 | N/A（异栈） | 包络 `{code,message,data}`（api:9、:105；D-02:30） |
| CH3-004 | PASS | api:103（三段式；脚本 41/41 无坏路径） |
| CH3-005 | N/A（异栈/项目裁剪） | 项目无 operList 约定；admin:147、readonly:26 已声明 |
| CH3-006 | PASS | api:109（中间件链）、:130-132（权限键 + AUTH_008 兜底） |
| CH3-007 | PASS | api:111（读 admin+readonly `security.view`；写 admin `security.manage`；无访客面） |
| CH3-008 | PASS | api:116-126（依赖表：account-auth / panel-core / firewall B.3 / service-mgmt B.4 / env-mgmt B.5 / SQLite / 本机系统组件；B.1~B.5 已同步） |
| CH3-009 | PASS（无对外提供，已声明） | api:1210（无对外 OHS 服务契约、被引用零项）、:1256；§4.1.5:538「被调用契约：无」 |
| CH3-010 | PASS | api:130（角色定义：admin / readonly + 自定义角色 + 访客不可达） |
| CH3-011 | PASS | api:132-176（41 接口权限矩阵，脚本 41 行 = 15 GET + 26 POST） |
| CH3-012 | PASS | api:178（无行级隔离；两角色可见集一致且敏感字段均脱敏；差异仅 26 写） |
| CH3-013 | PASS | api:236-253（枚举引用清单 12 行 = 7 项本域定稿 + 5 项既有复用；编译期常量另列） |
| CH3-014 | PASS | api:238-251（来源池列均标 `04-business-enum.md`，与池 :18/:22/:23/:29/:63/:106-112 一致） |
| CH3-015 | PASS | api:182-232（SEC_001~044 定义 + AUTH_001/002/003/008 与 RATE_LIMITED 复用；脚本 44/44） |
| CH3-016 | PASS（按需无） | api:50、:320（无新增配置键，全部编译期常量并给理由） |

### 第4章 聚合根详细设计（CH4-001~073，87 项）

- **适用/异栈替换通过 41 项**：混合模式声明（D-19 :47、§4.1.1 :396）、表结构组合（:398 单表 + JSON 列 + 无标签池/无独立操作日志表说明）、领域对象角色与关系（:57-65、:84-95）、业务字段表（:400-416 12 列 + 结果 JSON 形状 :417-435 + 投影对象字段表）、枚举字段与池对照（:236-253；脚本逐值一致）、新增枚举入池（池 :111-112 两项 D3 新增定稿）、池无重复（103 标识 `dups {}`）、数据溯源/事实源（:546/:722/:869/:1064/:1137 各对象「表结构组合/事实源」+ §1.5 + §3.6）、领域不变量 I-01~I-28（:437-447、:591-600、:749-756、:905-913、:1087-1093、:1154-1160；脚本 28 连续）、领域服务（:449、:602、:758、:915、:1095、:1162）、状态定义与流转（:453-466）、状态历史确认（:466）、接口清单与管理接口表（§4.1.4:472-518、§4.2.2、§4.3.2、§4.4.2、§4.5.2、§4.6.2）、写接口权限范围（§3.3 矩阵 + 各对象权限键列；26/26）、服务依赖清单与签名引用（与 §3.6:376-387 一致；B.4 签名记法小项见 W-13）、请求参数与响应表、分页参数（D-02 偏差已登记）、枚举引用不内联（:236-253 + :253）、业务规则/校验规则清单、跨接口复用规则（:481-485、:618-621、:779-783、:939-942；校验顺序表述残余见 W-12）、枚举定义表只引用不重定义、事务边界（I-02/I-03 同事务 + §5.2:1271 事务边界注）、操作日志经 account-auth 审计追溯（:255-283、:538）、仓储契约（:524-535 SecurityTaskRepo）、关联域调用表（:538：AuditService.Record / SystemPackageGateway.InstallSystemPackages）、关联对象与调用一一对应（无关联领域对象）。
- **N/A 组（Java 模板/无对应语义，按异栈替换，共 46 项）**：CH4-005a~g（7 项：审计字段/乐观锁/软删除/编码/编号/来源/manage_mode——SQLite 任务台账先例 049 + D-19 无 manage_mode）；CH4-007/008（2 项：`{module}_id`/VARCHAR(32)——SQLite `id INTEGER PRIMARY KEY AUTOINCREMENT`，049 先例）；CH4-014/015/016a~f（8 项：冗余字段检查/部门字段/冗余成组——台账 12 列无冗余组字段、无部门概念）；CH4-021/022（2 项：标签池定义表/无标签池标注——无标签模型，API:398 已显式声明「无标签池」）；CH4-025/026（2 项：混合模式审批状态/驳回撤回——无审批，api:466）；CH4-029~032（4 项：子流程 I/O/内部状态/内部接口/内部领域模型——无子流程，api:470/domain-model:533）；CH4-033（1 项：接口清单按三层模型分组——无内部服务/动作接口模型，接口按对象分组）；CH4-035/036（2 项：服务接口表/workflow-callback——无对外 OHS 提供、无自管审批，api:1210/§4.1.5:538）；CH4-038/039/040（3 项：动作接口清单/一一对应/无独立 HTTP 端点——项目无动作接口层，写操作均为 HTTP POST，D-01）；CH4-046/047/048（3 项：字典 key+value/operList/主数据 options——项目枚举传输 code、无 operList、非主数据类，admin:147）；CH4-055（1 项：`{BIZ}_{OBJECT}_{ERROR}`——项目符号码 `SEC_001~044`，D-16:44）；CH4-057（1 项：触发来源仅用于审计日志——无触发来源字段，审计 source 复用）；CH4-059a/059b（2 项：MQ——无 MQ，api:522）；CH4-060~062（3 项：标签重建/增量 diff/零写入——无标签池）；CH4-066~070（5 项：领域事件表/MQ 结构/businessType/写操作 MQ——无 MQ/领域事件，api:522）。

### 第5章 模块清单汇总（CH5-001~018，23 项）

| 编号 | 结果 | 证据 |
|------|------|------|
| CH5-001 | PASS | api:1208-1256（41 个 HTTP 接口清单 + 无对外 OHS；消费方=前端 `/security` admin/readonly） |
| CH5-002 / 003 | N/A（非主数据/业务单据，无审批回调） | api:65（混合型）；§4.1.4:472-478（task 列表/详情）；§4.1.5:538（无被调用契约） |
| CH5-004 | PASS | api:1258-1271（SQL#1~#8，全参数绑定 + 事务边界） |
| CH5-005 | PASS | api:1273-1298（DDL `security_task` 12 列 + 3 索引 + CHECK；sqlite3 实跑通过，见实跑方法 2） |
| CH5-006 | PASS（异栈适配） | api:400-416 字段表 12 列 ↔ :1279-1292 DDL 12 列逐列一致；SQLite 无列 COMMENT 语法，以 DDL 头注释（:1276-1278）+ 字段表说明 |
| CH5-007 | N/A（异栈） | Java 标准审计/乐观锁/软删除列不适用；SQLite 时间列 + requested_by 快照（api:410-414） |
| CH5-008a/b/c | N/A（异栈） | `id INTEGER PRIMARY KEY AUTOINCREMENT`（api:1280，沿 049 先例）；单表无外键（api:1277） |
| CH5-009 | N/A（异栈） | SQLite 自增主键；无 VARCHAR(32) |
| CH5-010 | N/A（异栈） | SQLite；不涉 utf8mb4/InnoDB |
| CH5-011 | PASS（异栈适配） | api:1293-1295（3 索引 ≤5：`idx_security_task_status` / `idx_security_task_created` / `idx_security_task_inflight` 部分唯一表达式索引承载 I-01） |
| CH5-012 | N/A（异栈） | 无 VARCHAR(255) 索引；索引仅 status/created_at/表达式 |
| CH5-013a~d | N/A（异栈） | SQLite；无金额/数量 DECIMAL、无 INT(1) 布尔列；状态/动作用 TEXT + CHECK 枚举（api:1281-1282） |
| CH5-014~018 | N/A（无扩展/标签/附件/操作日志/审批表） | 单表 security_task；操作日志经 account-auth 审计（api:255-283）；巡检/投影零台账不落库 |

### 全局一致性检查（GL 22 项）

| 编号 | 结果 | 证据 |
|------|------|------|
| GL-001a | PASS | 文档头日期与更新记录最新条目一致（均 2026-12-26）：api:7 vs :1306-1307；prd:7 vs :465-466；contract:7 vs :1081-1083；admin:7 vs :873-874；readonly:7 vs :209-210；BA:7 vs :342-343；AA:7 vs :683-684；FL:7 vs :511-512；domain-model:12 vs :772-773 |
| GL-001b | PASS | api 1.1~6.5 全部章节存在且非空 |
| GL-002 | PASS | 单聚合根（:80-95）、无子流程（:470）、无 MQ/领域事件（:522）、无关联领域对象（:61）、无标签池/无独立操作日志表（:398）均注明，与 GL-002 自评 :1357 一致 |
| GL-003 | PASS | D-19 MIXED（:47）↔ §4.1.1（:396）↔ §3.3（:130）一致；DDL 无 manage_mode 列 |
| GL-004 | PASS | §1.4:57-65 ↔ §4.1~§4.6 一一对应（4.2 含 2 投影 / 4.3 含 2 / 4.4 含 3 / 4.5 含 1 / 4.6 含 1，共 9） |
| GL-005 | PASS | 无子流程；§4.1.3:468-470 与 domain-model:533 一致 |
| GL-006 | PASS | 无关联领域对象（:61、:1360）；§4.1.5:538 关联域调用与 §3.6:376-387 一致 |
| GL-007 | PASS | §3.3 矩阵（:132-176）↔ §4.1.2 状态触发角色（:466）一致 |
| GL-008 | PASS | 无 MQ/领域事件；§3.2:116-126 ↔ §1.5:67-78 ↔ §3.6:376-387（B.1~B.5 已同步）三处一致 |
| GL-009 | PASS | 41/41 三段式（脚本 `bad []`） |
| GL-010 | PASS（项目裁剪） | 读 15 GET + 写 26 POST（api:104、:132-176）；偏差已登记（api:9、D-01:29） |
| GL-011 | PASS（项目裁剪） | 包络 `{code,message,data}`（api:105、D-02:30）；`msg→message` 偏差已登记（api:9） |
| GL-012 | PASS | 26 个 POST 均 `security.manage` + CSRF（§3.3:151-176）；写接口含字段/权限/确认校验规则（§3.1:109-111、D-17、D-26） |
| GL-013（补充） | PASS | 状态定义与流转表完整（:453-466） |
| GL-014~GL-020（补充自评复核） | PASS | I-01~I-28 与接口前置校验/错误码对应；SEC_001~044 全表唯一（脚本）；AUTH/RATE_LIMITED 复用（:231-232）；DDL 12 列/3 索引/CHECK 与 §4.1.1 字段表一致（SQLite 实跑）；常量表含 `SECURITY_SSH_DEFAULTS`（:298）；23 审计码与写接口一致（脚本 23 唯一，已入 api-account-auth v2.14 字典 259→282）；B.1~B.5 已同步登记（§3.6:376-387、§1.5、§3.2 一致） |
| GL-021 | PASS | 枚举表 12 行全部对应 `04-business-enum.md`（:106-112、:18/:22/:23/:29/:63） |
| GL-022 | PASS | 池 103 标识无重复（脚本 `dups {}`）；7 项各 1 行 |
| GL-026 | PASS | §4.1~§4.6 枚举字段均来自 §3.4 池枚举；无未入池业务枚举 |
| GL-027 | PASS | 来源池列均指 `04-business-enum.md`（单表无章节，沿先例） |
| GL-028 | PASS | 业务枚举均指 `04-business-enum.md`；公共约定未误并入 |
| GL-029 | N/A（项目裁剪） | 项目无 withXxx 开关；task/detail 与 user/detail 返回完整 DTO |
| GL-030 | N/A（项目裁剪） | 唯一表无子表（JSON 列内嵌） |
| GL-031 | N/A（项目裁剪） | 非主数据类；候选经专用只读接口提供 |
| GL-032 | N/A（项目裁剪） | 项目无 dict/batch HTTP 端点；前端 TS 常量字典（admin:167、readonly:87）；7 枚举入池 |

### 模板机械自检（M1~M5）复核

| # | 自检项 | 自评（api:1341-1350） | 本轮复核 |
|---|--------|------------------------|----------|
| M1 | 章节结构完整 | ✅ | PASS（1.1~1.5 / 2 / 3.1~3.6 / 4.1~4.6 / 5.1~5.3 / 6.1~6.5 齐备；第 2 章按单聚合裁剪；§4.1.3 无子流程注明） |
| M2 | 接口路径格式 | ✅ 41/41 | PASS（脚本 41/41 三段式） |
| M3 | 枚举引用有定义且无重复 | ✅ | PASS（7 项本域 + 5 项既有复用逐值一致；池 103 标识无重复） |
| M4 | 未完成标记残留 | ✅ | PASS（9 产物占位符扫描 0 真实占位；残余措辞见 W-11~W-13） |
| M5 | 变更记录（6.1 含本次更新行） | ✅ | PASS（api:1306 v1.0 行 + :1307 修复轮行 + :1308-1320 影响范围表；6.2/6.3 在位） |

---

## 前后端契约一致性

| 编号 | 检查项 | 状态 |
|------|--------|------|
| CT-001 | API路径与PageSpec中的Action路径对齐 | PASS |
| CT-002 | 请求/响应字段与页面字段对应 | PASS |
| CT-003 | 枚举值在前后端一致 | PASS |
| CT-004 | Action表中所有Action在API文档中有对应接口 | PASS |
| CT-005 | 列表页列字段来源于API的ListVO | PASS |
| CT-006 | 表单页字段来源于API的SaveAO | PASS |
| CT-007 | 字典Key与后端枚举类对应 | PASS |
| CT-008 | 分步表单时API含generate-id和save-{business}接口 | N/A |

| 编号 | 检查项 | 状态 | 证据 |
|------|--------|------|------|
| CT-001 | API 路径与 PageSpec Action 路径对齐 | PASS | 本轮脚本：API §3.3 矩阵 41 行（15 GET + 26 POST）↔ API §5.1 41 行；API §3.5 41 函数 ↔ 契约 §5 41 函数 `equal True`；admin §2:103-143 41 Action `equal True`；readonly §2:30-48 15 只读 == 15 GET（差集 `[]`）、:50-79 负空间 26 == 26 POST `True` |
| CT-002 | 请求/响应字段与页面字段对应 | PASS | 契约 §4 DTO（:152-806）与 API §4 逐字段一致；admin/readonly 反引号 camelCase 词元 114 个，未匹配 5 个均为非 DTO 局部标识（`activeTab` / `handleSecurityError` / `operList` / `securityStore` / `sessionCurrent`）；无 `rebootNote` 等未暴露字段（contract:1082 已移除，admin:857、readonly:201 声明）；契约 §7:1002-1054 错误表与 admin §1.1:40-82 / readonly §1:23 一致 |
| CT-003 | 枚举值在前后端一致 | PASS | 池 :106-112 七项定稿 ↔ API §3.4:238-251 ↔ 契约 §3:68-142 ↔ admin §3:155-163 ↔ readonly:87 逐值一致（4/7/4/4/2/4/3 值；脚本 0 失配）；既有复用 `package_manager_family` / `panel_role` 同池 :18/:63；无内联重定义 |
| CT-004 | Action 表中所有 Action 在 API 文档中有对应接口 | PASS | 41/41（脚本）；admin §2:103-143 与 API §3.5 函数名/方法/路径全等；readonly 15 读 + 26 写负空间（readonly:50-81）；admin §4.9:748-793 入口链路一致 |
| CT-005 | 列表页列字段来源于 API 的 ListVO | PASS（异栈等价） | 任务列表（admin:703-717）来自 `SecurityTaskSummary`（api:487-494 / 契约:197-211）；用户列表（admin:446-455）来自 `SecurityUserItem`；用户组（admin:526-533）来自 `SecurityGroupItem`；sudo 文件（admin:568-575）来自 `SudoFileItem`；巡检（admin:609-618）来自 `SecurityCheckItem`；安全更新（admin:661-668）来自 `SecurityUpdatePackage`；SSH 生效值/公钥（admin:267-284、:318-326）来自 `SshManagedItem` / `SshKeyUser`；jail/封禁（admin:380-382、:404-409）来自 `Fail2banStatusData` / `Fail2banBanListData` |
| CT-006 | 表单页字段来源于 API 的 SaveAO | PASS | admin §5:799-814 表单/弹层字段与 API 请求体逐一对应：`SshUpdateRequest`（api:649）、`SshKeyAddRequest`（:684）、`JailUpdateRequest`（:837）、`UserCreateRequest`（:970）、`UserResetPasswordRequest`（:991）、`UserDeleteRequest`（:977）、`GroupCreateRequest`（:1005）、`GroupMemberRequest`（:1019）、`SudoSaveRequest`（:1038）、`CheckFixRequest`（:1119）、`UpdateInstallRequest`（:1192）、`SshKeyFixRequest`（:704）、`BanUnbanRequest`（:857）；无独立表单路由（admin:797） |
| CT-007 | 字典 Key 与后端枚举类对应 | PASS | 9 个字典 Key（admin:155-163：7 本域 + `package_manager_family` + `panel_role`）↔ 契约 §3:68-142 ↔ API §3.4:238-251 ↔ 池 :106-112、:18、:63；readonly:87 同 9 Key |
| CT-008 | 分步表单时 API 含 generate-id 和 save-{business} 接口 | N/A | 无分步表单（admin:797、:818；readonly:170；41 接口无 generate-id/save） |

---

## G1-01~G1-11 逐项结论

| 编号 | 检查项 | 结果 | 证据位置 / 说明 |
|------|--------|------|-----------------|
| G1-01 | 架构文档是否与模块设计一致 | PASS | BA 3 L2 / 7 L3 / 18 L4（BA:114-224、树 :230-260）↔ AA 18 子模块（AA:69-110、树 :412-449、附录A :453-459）↔ FL admin 18 / readonly 11（脚本计数；FL:45-349、视图 :354-439；:15 页签/菜单表述已清理）；PRD FR-01~18 一一对应（prd:96、:98-149）；聚合视图 business-arch.md v2.17（:9-11、:634-635）/function-list.md v2.18（:9-11、:1938-1939、:2052）；CHANGELOG v1.4 + v1.5（:11-12）；doc-center 18 域含 server-security v1.40（generatedAt 2026-12-25T20:21:25.785Z）；跨模块 B.1~B.5 在 AA 附录B.2:476-484、PRD 4.8:153-159、API §3.6:376-387、5 个提供方 API 文档一致。残余 W-11~W-13 非阻塞 |
| G1-02 | PRD 是否覆盖所有业务场景和角色 | PASS | 见「PRD 就绪检查」：G 5/5、T 适用 8/8（T3/T5 N/A 有据）、N 4/4；FR-01~18；IN 19 / OUT 21（脚本）；三角色定义、无访客面（prd:84-92）；N2 50 场景；七道防线→FR 映射（prd:202-212）；待对齐 1~5 已回填（prd:389-393）。字段级错误码旧措辞见 W-11（非阻塞） |
| G1-03 | API 设计是否完整（路径/请求/响应/错误码） | PASS | 41 接口（15 GET + 26 POST）路径/方法/权限/CSRF/请求/响应/校验顺序/审计/错误码/JSON 示例（api:487-1203）；44 错误码 SEC_001~044 连续唯一（脚本；§3.4:184-232）；23 审计码（:255-283，脚本 23 唯一）；1 表 DDL 12 列 + 3 索引（:1275-1296，sqlite3 实跑通过）；8 条 SQL（:1258-1271）；12 项枚举引用（:236-253）；27 决策（:25-55）；M1~M5 + GL 逐条通过（:1341-1389）；残余 W-12/W-13 非阻塞 |
| G1-04 | 交互设计是否覆盖所有页面类型（列表/表单/详情/审批） | PASS | admin 单页 `/security` 7 页签 + 用户详情/任务详情两 Drawer + 强确认弹层 + 表单弹窗（admin:207-828、§5:795-818、§6:820-828）；readonly 同页只读视图 + 两 Drawer、无写入口（readonly:89-174）；列表 7 页签、表单/弹窗 14 行、详情 2 Drawer、审批 N/A（PRD T3:245；admin:18）；41 Action 全入口链路（admin:748-793；readonly:154-166）；FX 9 节自查与 10.2 输出校验（admin:876-915 / readonly:212-251），临时脚本未入库不可复跑已声明（admin:913-915 / readonly:249-251） |
| G1-05 | API 字段与交互规格字段是否对齐 | PASS | 契约 §4 DTO 与 API §4 逐字段对齐；PageSpec 114 个 camelCase 字段词元全部可回溯（5 个未匹配为非 DTO 局部标识）；请求 DTO 与 admin §5 表单逐字段一致；44 错误码全覆盖（admin §1.1:40-82、契约 §7:1002-1054、readonly:23）；幂等/`needNoKeysAck`/`needRemoveHomeConfirm`/`inFlightTaskId` 跨层一致（契约 §1.5-1.6:26-31、admin:30-36、API D-07/D-10/D-12/D-14/D-15/D-21） |
| G1-06 | 状态机定义是否完整（状态/流转/触发条件） | PASS | 1 个状态机 `security_task_status`（四态）：流转表 api:453-466（∅→pending / pending→running / running→succeeded|failed / running 与 pending→failed 重启恢复；触发条件、条件更新 WHERE、终态不可逆、无取消/无驳回、触发角色）；PRD 第六部分 :214-245 + 13 项辨析；domain-model:914；枚举池 :110；不变量 I-01~I-05 |
| G1-07 | 枚举定义是否统一且无冲突（code+label 格式；API 引用的枚举均在枚举池有定义、无重复） | PASS | 池 :106-112 七项定稿（ssh_permit_root_login 4 值 / ssh_key_type 7 值 / security_check_status 4 值 / security_check_fix_result 4 值 / security_task_action 2 值 / security_task_status 4 值 / security_task_package_result 3 值）；全池 103 标识 0 重复（脚本 `dups {}`）；API §3.4:238-251、契约 §3:68-142、admin §3:155-163、readonly:87 逐值一致（0 失配）；5 项既有复用入池；编译期常量不入池（:253）；无内联重定义 |
| G1-08 | 接口路径是否符合规范（/domain/resource/action） | PASS | D-01:29 域前缀 `/security` + 41 接口三段式 `/security/{resource}/{action}`（资源段 task/ssh/ssh-key/fail2ban/jail/ban/user/group/sudo/check/update）；脚本 `bad []`；无四段/动词混排 CRUD；无 `/api/v1` 前缀的项目级偏差已登记（api:9、D-01:29） |
| G1-09 | 设计文档 changelog 是否已填写 | PASS | CHANGELOG.md:11（v1.4）+ :12（v1.5 修复轮）；BA:343 / AA:684 / FL:512；PRD:465-466；domain-model:772-773；API §6.1:1306-1307（+ 影响范围 :1308-1320）；契约 :1081-1083；admin:873-874；readonly:209-210；聚合视图 business-arch.md:635 / function-list.md:1939、:2052；头部日期均 2026-12-26 与最新记录一致 |
| G1-10 | 状态索引（{ws.index}）模块状态是否已更新 | PASS | INDEX.md:244-249 server-security 模块 stages requirement/api/interaction=complete（修复轮已回填）；本轮按 ask 将 `gates.gate1`（:250-251）更新为第 3 轮复验 `status: warn` + 闭环/残余说明，pipeline `server-security-d1`（:5-9）note 同步为第 3 轮复验 WARN、status 保持 partial；更新后 `engine-cli check` 实跑 `11 pass / 0 warn / 0 fail`（C-10：19 个 module 条目结构有效） |
| G1-11 | 跨阶段模型一致性（API 领域对象 ↔ D2 领域模型；PageSpec Action ↔ API 接口） | PASS | 领域对象：API §1.4:57-65 + §4.1.1:400-451 + §4.2.1~§4.6.1 的 1 聚合根 + 1 域内对象-实体 + 9 投影实体 ↔ domain-model v1.40 :319-366、:475-485、:505、:533、:560、:903-920；Action↔API 41/41 双向全等（CT-001/CT-004）；readonly 15 读 + 26 负空间 = 41；PRD/domain-model/API 三处状态机、枚举、迁移 050 一致；B.1~B.5 已同步且提供方文档核对一致（签名记法小项 W-13） |

---

## 阶段汇总预检（S1~S8）

| # | 检查项 | 结果 | 说明 |
|---|--------|------|------|
| S1 | 三文档全局检查 | PASS | BA 3 L2 / 7 L3 / 18 L4；AA 18 子模块（17 UI + 1 机制型 C-18-01）；FL admin 18 / readonly 11（脚本）；FL:15 表述已清理并与 7 页签定稿一致；聚合视图 v2.17/v2.18 含 server-security 子树与修复轮注记（:635 / :1939、:2052）；CHANGELOG v1.4 + v1.5（:11-12）；doc-center 18 域含 server-security v1.40（generatedAt 2026-12-25T20:21:25.785Z）；BA/AA/FL 附录 C/B 已注明用户睡前授权自动确认（BA:315、AA:542、FL:475） |
| S2 | PRD 完备性检查 | PASS | G 5/5、T 适用 8/8（T3/T5 N/A 有据）、N 4/4；FR 18 / IN 19 / OUT 21 / N2 50（脚本）；待对齐 1~5 已回填（prd:389-393）；残余 AUTH_012 字段错误措辞见 W-11（非阻塞） |
| S3 | 领域模型分离完成 | PASS | domain-model v1.40：1 聚合根 security_task（A1-A4 4/4，:331）+ 1 域内对象-实体 + 9 投影实体 + 无值对象新增 + 无子流程 + 无关联领域对象 + 1 状态机；对象表 :475-485、存储映射 :720、共享内核 7 枚举 :697、B.1~B.5 已同步 :691-699/:918、增量 :903-920；修复轮更新行 :772 |
| S4 | API 文档全局模板合规性检查 | PASS | M1/M2/M3/M4/M5 全过（api:1341-1350；M2 41/41 脚本、M3 逐值一致、M4 占位 0、M5 v1.0 + 修复轮行）；GL 22 项 18 适用通过 + 4 N/A（项目裁剪）（api:1351-1389）；残余 W-12/W-13 非阻塞 |
| S5 | API 文档变更摘要已生成 | PASS | api:1302-1307（6.1 v1.0 行 + Gate 1 WARN 自动修复轮行 + 目标/说明）+ :1308-1320 影响范围表；PRD 更新记录 :465-466；契约 :1081-1083（D4 同步行 + 修复轮行）；PageSpec 第 9 节 admin:873-874 / readonly:209-210 |
| S6 | PageSpec 输出校验通过 | PASS | admin / readonly 第 10 节 FX 9 节自查与 10.2 输出校验（admin:876-915 / readonly:212-251）；本轮独立复核：Action↔API 41/41、字典 9/9、负空间 26/26、错误码 9/33/2、路由/7 页签/菜单 `shield`、字段不臆造（114 词元扫描）；`validate_server_security_d4.py` 未入库不可复跑已如实声明（admin:913-915 / readonly:249-251），本轮未采信其输出、改用独立脚本复核；d4-interaction.md 仅发布 FX 9 节计数表 |
| S7 | 跨阶段一致性 | PASS | API 领域对象 ↔ domain-model v1.40 一致；BA/AA/FL/PRD/API 的任务状态机、枚举、迁移 050、跨模块 B.1~B.5 与提供方 API 文档一致；PageSpec Action ↔ API 41/41（CT-001/CT-004）；字段/枚举对齐（CT-002/CT-003/CT-007）；残余 W-11~W-13 非阻塞 |
| S8 | 枚举池无冲突 | PASS | 池 :106-112 七项定稿 + 既有复用五项；全池 103 标识无重复（脚本 `dups {}`）；API/契约/PageSpec/池逐值一致（0 失配）；无内联重定义 |

---

## 建议项（WARN，非阻塞；建议下一轮文档订正或经用户确认接受）

| 编号 | 建议项 | 说明 / 证据 |
|------|--------|-------------|
| W-11 | PRD 字段级校验错误码仍写 `AUTH_012`（20 行 26 处），与 D3 统一 `SEC_001` 不一致 | prd-server-security.md:102/:103/:110/:118/:120/:126/:127/:128/:135/:142/:148/:149 及 N2 表 :320/:325/:326/:330/:332/:334/:338/:345 共 20 行 26 处仍写 `AUTH_012 fields`（本轮脚本 `PRD AUTH_012 26 lines 20`）；而 D3 已定「字段级校验统一 SEC_001（`data.fields`）」（api:44 D-16、api:187 SEC_001 说明「全部接口」、api:650 校验顺序「字段校验（SEC_001）」），API / 契约（:1008）/ admin（:42）/ readonly 全文 `AUTH_012` 均 0 命中。PRD 头部 :30 与待对齐-1 :389 已回填 `SEC_001~044`（复用 AUTH_001/002/003/008、RATE_LIMITED），仅 FR/N2 明细行未同步。因 D3 为契约权威且 PRD 多处注明「D3 已定稿」，判非阻塞；建议将 PRD 字段级错误口径统一回填为 `SEC_001` |
| W-12 | API §4.2.2 校验顺序「复用规则」与 `ssh/update` 明细仍有残余差异 | api:620 通用顺序为「字段 → 平台 → 写互斥（SEC_003）→ 对象存在/范围（含 SEC_013）→ 硬拒绝 → 幂等 → 风险计算 → 风险确认（SEC_004）→ 备份…」；api:650 `ssh/update` 明细为「字段 → 平台 → sshd 已安装（SEC_013）→ 写互斥（SEC_003）→ 读取当前生效值合并（SEC_006）→ 硬拒绝 → 幂等 → …」。幂等先于确认已统一（初轮 W-06 主体闭环），但 SEC_013 与 SEC_003 先后、以及通用顺序未列「读取当前生效值合并（SEC_006）」仍存在差异；D-07:35/I-10 与明细一致。建议复用规则改为「对象前置检查（如 sshd 安装 SEC_013 / 用户存在）/读取当前值按接口在写互斥前后按明细执行」或直接指向各接口明细 |
| W-13 | 跨模块已同步后的残余措辞与签名记法（非阻塞） | ① api:385（§3.6 B.4）仍写「签名与实现 D3 建议供提供方同步轮确认」（1 处），api:386（B.5）仍写「`IsSecurity` 或原始 `Source`/`Origin` 字段语义由提供方同步轮确认」（1 处），而同一行状态已为「已同步（api-service-mgmt v1.3 / api-env-mgmt v1.15）」且提供方 :350 / :1132 已定稿，建议清掉「供提供方同步轮确认」措辞；② aa:478 B.2 表头仍为「状态 / 待同步落点」（1 处），各行状态均为已同步，建议改为「同步状态 / 登记落点」；③ B.4 签名：消费者文档（api:385、aa:471、prd:158、domain-model:695）记 `ReloadUnit(ctx, name)`、提供方 api-service-mgmt:259 简写为 `ReloadUnit(name) (JobResult, error)`——实测后端 `backend/internal/adapter/sysd/gateway.go:146/159` 的 `GetUnit` / `StartUnit` 真实签名均带 `ctx context.Context`，消费者记法符合真实签名，建议在 B.4 注明提供方简写省略 ctx（或提供方补 ctx）以消除歧义 |

---

## 待用户确认 / 未执行说明

- **用户确认记录（采信）**：各文档记录「2026-12-26 用户睡前授权自动确认（临时规则）：⚠️A1~A18、7 项交互确认默认与 D4 自行裁定默认全部按默认口径确认（原默认文字保留）」（BA:6/:315/:343、AA:6/:542/:684、FL:6/:475/:512、PRD:7/:392/:466、API:6/:1306/:1393、契约 :6/:1083/:1087、admin:6/:919/:955、readonly:6/:255/:284、domain-model:11/:773、business-arch.md:10/:635、function-list.md:10/:1939/:2052）；本轮按记录采信。
- **本轮残余建议项（需用户确认接受或修复后重跑）**：W-11、W-12、W-13（现产物中均仍存在，见「第 2 轮残余建议复核」）；三项均为文字/措辞级、非阻塞；按门控规则 WARN → 列出建议项，用户确认后继续。若用户接受，可在交付记录写明确认；若要求修复，按上述定位回填后可重跑本 Gate。
- **跨模块同步已核对（本轮复跑）**：B.1~B.5 均已在提供方 API 文档登记并记入更新记录（api-account-auth v2.14 :1026、api-panel-core v3.10 :562、api-firewall v1.4 :672、api-service-mgmt v1.3 :320、api-env-mgmt v1.15 :864），并在 7 个提供方 BA/AA/FL 补同步注记；本轮核对版本号、权限键 42/17、审计字典 259→282 与 23 码（`missing_audit=[]`）、菜单 `shield`/Order 710、`FirewallAllowanceGateway`、`ReloadUnit`、`SystemPackageGateway` 五方法与调用点一致；代码阶段仍需同步 `permissions.go`（40→42 / readonly 16→17）、`main.go` 菜单装配、`internal/adapter/sysd` 实现 `ReloadUnit` 等（B/F 阶段落实）。
- **变更记录小瑕（非阻塞，仅记录）**：function-list-server-security.md:15 本轮清理未追加更新记录行（:512 仍为第 1 轮修复轮行）；admin:874 修复轮行含重复「（W-09）（W-09）」。不影响内容与契约正确性。
- **未执行**：Gate 1 为设计门控，未运行 Go 构建/测试、前端 vue-tsc/vitest/build、页面渲染或 Linux 实机核对（归 Gate 2 / B/F 代码阶段；PRD 待对齐-5 保留实现期实机核对清单）。D4 临时自检脚本 `validate_server_security_d4.py` 位于系统临时目录、未入库、不可复跑（admin:913-915 / readonly:249-251 已声明），本轮未采信其输出，改以独立 Python 内联脚本复核核心机械断言（见「本轮实跑方法与命令」）。
- **范围外**：提供方模块文档仅核对 B.1~B.5 同步登记相关条款（版本/更新行/关键契约/同步注记），未逐章评审其全文；help 后续增补为备注项；代码实现（含 `permissions.go` 等）不在设计门控范围；D0 澄清报告作为输入仅核对 Q1~Q8 结论。
- **本轮修改**：仅重写本报告 `05-reports/gate1-2026-12-25-server-security.md` 并更新 `INDEX.md` 的 `modules[name=server-security].gates.gate1`（第 2 轮复验 WARN → 第 3 轮复验 WARN）与 `pipeline[server-security-d1]` note；未修改任何设计文档。更新后 `engine-cli check dougong-panel --root D:/Project/dougong-panel` 实跑 `11 pass / 0 warn / 0 fail → 判定: PASS`（C-10：19 个 module 条目结构有效）。

---

## 总结

**判定：WARN**（无阻断；第 1 轮 W-01~W-10 保持闭环；第 2 轮残余建议 W-11~W-13 仍存在（非阻塞）；⚠️A1~A18 与交互确认默认按文档记录已确认；B.1~B.5 已同步）

- **第 2 轮修复轮变化**：function-list-server-security.md:15 页签/菜单表述清理（与 7 页签定稿一致）；INDEX.md:247-249 stages 注记回填；doc-center.json 已刷新（generatedAt 2026-12-25T20:21:25.785Z）；W-11~W-13 对应位置未见修改（prd AUTH_012 20 行 26 处；api:385/:386/:620/:650；AA:478）。
- **第 1 轮闭环（W-01~W-10 保持关闭）**：PRD 待对齐与路径（W-01）、FL 页签/流程/审计/枚举（W-02）、D1/D2 旧措辞回填（W-03）、图标 `shield`（W-04）、文档路径/文件名（W-05）、校验顺序幂等先于确认（W-06 主体）、`SECURITY_SSH_DEFAULTS` 入常量表与 `I-21`（W-07）、§4.1.1 无标签池/无操作日志表声明（W-08）、契约 §9 D4 同步行与 `http.ts:87`（W-09）、`pageSize` 10/20/50/100（W-10）。
- **残余建议（非阻塞）**：W-11 PRD 20 行 26 处字段级错误仍写 `AUTH_012`（D3 统一 `SEC_001`）；W-12 API:620 与 :650 校验顺序残余（SEC_013/SEC_003 先后、SEC_006 读取步骤）；W-13 §3.6 B.4/B.5 与 AA:478 残余「同步轮确认/待同步」措辞及 B.4 ctx 记法说明。
- PRD 就绪：G 5/5、T 适用 8/8（T3/T5 N/A 有据）、N 4/4 → PASS；FR 18、IN 19 / OUT 21 / N2 50（脚本计数）。
- API 文档完整性：第 1 章 12/12、第 2 章 4 N/A、第 3 章 13 适用 + 3 N/A、第 4 章 41 适用/替换 + 46 N/A = 87、第 5 章 5 适用/适配 + 18 N/A = 23、GL 22 项 18 适用 + 4 N/A；M1~M5 全过；DDL 在 sqlite3 实跑通过 → PASS。
- 前后端契约：CT-001~007 PASS，CT-008 N/A；41 Action ↔ 41 接口双向全等、9 字典 Key 同值、114 个 PageSpec 字段词元全部可回溯 → PASS。
- G1-01~G1-11：**11/11 PASS**（带 W-11~W-13 非阻塞建议注记）。
- S1~S8：**8/8 PASS**（S7 带建议注记）。
- 索引与校验：`INDEX.md` gates.gate1 → `warn`（第 3 轮复验说明）、pipeline `server-security-d1` note 同步；`engine-cli check` 更新后实跑 `11 pass / 0 warn / 0 fail`。
- 未执行项：构建/测试/实机（设计门控不涉及）；D4 临时自检脚本不可复跑（独立脚本已复核核心断言）。

**报告路径**：05-reports/gate1-2026-12-25-server-security.md
