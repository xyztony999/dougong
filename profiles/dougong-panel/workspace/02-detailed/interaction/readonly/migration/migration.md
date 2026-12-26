# PageSpec · migration（迁移） · 只读用户（readonly）

| 属性 | 值 |
|------|-----|
| 版本 | v1.0 |
| 状态 | 草稿（D4 初始生成；Gate 1 修复轮已订正 P1/P2/W-01/W-02/W-05/W-06/W-07；**2026-12-25 用户复核：⚠️A1~A17、7 项交互确认默认与 D4 自行裁定项全部按默认口径确认**；跨模块 B.2-1~B.2-9 已于 2026-12-25 在提供方文档同步登记） |
| 最后更新 | 2026-12-25（**Gate 1 修复轮，不升版本**：P1 写侧负空间对应 `switch/rollback` 请求 `{service, uninstallStandardPackage?}` 与 api §3.5 / §4.3.4 / admin 4.4.2 一致；P2 任务详情清理清单条目含摘要 `sha256` 列（9 列）；W-01 snapshot 仅展示 DTO `dir`/`createdAt`/`totalBytes`/`fileCount`；W-05 跨模块 B.2-1~B.2-9 已同步登记；W-06 §10.3 改为自检结论（临时脚本未入库、不可复跑）；W-07 待复核注明用户复核确认）；2026-12-25（v1.0 首次生成：只读视角 `/migration`（hybrid：四页签 + 项详情 Drawer + 任务详情 Drawer）；7 个只读 Action + 6 个负空间 = 13 接口全集；14 个字典 Key（引 admin 第 3 节）；0 独立表单路由 / 0 独立详情路由） |
| 用户类型 | readonly |
| 唯一数据源 | 02-detailed/api/api-migration.md v1.0（本文件为 admin 视角 v1.0 的只读负空间标注文档；admin 文档：`../admin/migration/migration.md`） |
| 组件体系 | Vue 3 + Naive UI（同 admin；只读视角不出现写入口与确认弹层） |
| 确认方式 | headless run：7 项交互确认依据 D3 契约（api-migration.md v1.0 D-01~D-21 / §3.3 权限矩阵 / §3.5）+ PRD FR-01~19 + FL v1.0（readonly 4 菜单 / 4 功能点）+ admin PageSpec v1.0 推导；无人值守，默认项见文末「待复核（无人值守默认项）」 |

## 第 1 节 模块元信息

| 项 | 值 | 确认依据 |
|----|-----|---------|
| 模块编码 | migration（域前缀 `/migration`） | api 3.1 / D-01 |
| 业务类型 | 同 admin：台账混合型 + 集成对接型（只读视角：迁移预览/切换预检/清理预览只读投影 + 任务台账只读） | api 1.4；分册 2.1 |
| 页面类型 | **hybrid**（单路由 `/migration`：四页签〔迁移预览 / 任务台账 / 标准版切换 / 宝塔残留清理〕+ 项详情 Drawer + 任务详情 Drawer；无写入口、无确认弹层） | 分册 2.2；admin 4.1~4.5 |
| UI 框架 | Naive UI | 栈版本表 |
| 状态管理 | Pinia：`migrationStore`（预览清单、任务列表与详情、标准版候选与预检、清理预览、清理记录、`inFlightTaskId`/`runningTaskId`、轮询句柄）；页面局部状态（当前页签、只读筛选、`selectedService`）；**只读视角无勾选集、无确认输入、无弹层状态**；在途轮询与 admin 同构（2s 终态即停） | api §3.5；admin 第 2 节刷新纪律 |
| 错误处理 | 全局 http.ts 拦截器：`AUTH_001`、`AUTH_002`→跳登录、`AUTH_008`→「没有权限执行这个操作」（越界兜底，正常只读界面无入口）、`RATE_LIMITED`→「请求过于频繁，请稍后再试」。页面**可达**：`MIG_001`（仅直改 URL 的非法 query 可达 → 参数提示 `message`）、`MIG_002`（项已变化 → 「迁移项已变化，已重新扫描」+ 重拉预览并关闭项详情 Drawer）、`MIG_005`（任务不存在 → 「任务不存在」+ 刷新任务列表/关闭详情）、`MIG_010`（直改 URL 的非候选/不支持目标 → 「该服务不支持标准版切换」+ `data.reason`）、`MIG_023`（页级「当前环境不支持迁移」+ `data.reason`，隐藏/禁用全部操作入口）、`MIG_024`（「扫描失败」+ `data.reason` + 「重试」）。页面**不可达**（随写入口，readonly 无触发路径）：`MIG_003`、`MIG_004`、`MIG_006`、`MIG_007`、`MIG_008`、`MIG_009`、`MIG_011`、`MIG_012`、`MIG_013`、`MIG_014`、`MIG_015`、`MIG_016`、`MIG_017`、`MIG_018`、`MIG_019`、`MIG_020`、`MIG_021`、`MIG_022`、`MIG_025`、`MIG_026`；`AUTH_003`（CSRF）因无 POST 不可达 | api 3.4 / §3.3 权限矩阵 / §3.5 错误处理表 |

**7 项交互确认**（headless 推导，逐项落点）：① 模块元信息见本节；② 查询条件见 4.2（迁移预览 `category`/`feasibility`/`processed`）与 4.3（任务台账 `action`/`status`/`page`/`pageSize`）——只读查询，API 真实参数；③ 表格列见 4.2.2 / 4.3.1（与 admin 同列，去掉勾选与写操作列）；④ operList：**不适用**（本项目 API 无 operList 字段，沿既有模块先例）；readonly 无任何写操作按钮——6 个写 Action 全部为负空间；⑤ 表单分组：无（readonly 无任何表单提交入口与弹层，第 5 节）；⑥ 详情 Card 见 4.2.3 项详情 Drawer 与 4.3.2 任务详情 Drawer（与 admin 同结构，无「后续操作区」）；⑦ 页面类型覆盖：hybrid（与 admin 同页，按角色渲染只读子集）。

## 第 2 节 Action 定义

**只读 Action（7 个，GET，均 `migration.view`）**：

| Action | 方法 | 路径 | 页面 | 说明 |
|--------|------|------|------|------|
| migrationPreviewList | GET | /migration/preview/list | 迁移预览页签（进入 / 筛选变化 / 「重新扫描」/ 任务终态后重拉） | 迁移预览清单只读（来源状态、汇总、快照统计、迁移项、在途 taskId） |
| migrationPreviewDetail | GET | /migration/preview/detail | 迁移预览页签·项详情 Drawer | 单项只读详情（`item` + `detail` 按 kind 键值表） |
| migrationTaskList | GET | /migration/task/list | 任务台账页签（进入 / 筛选 / 分页 / 刷新）；页头在途横幅；标准版切换页签（action=switch_standard 派生回滚入口，只读不渲染按钮）；清理记录（action=cleanup） | 任务台账只读 |
| migrationTaskDetail | GET | /migration/task/detail | 任务详情 Drawer（打开 / 刷新 / 2s 轮询） | 任务详情、逐项结果、快照、清理清单、输出尾部只读 |
| migrationSwitchList | GET | /migration/switch/list | 标准版切换页签（进入 / 刷新） | 已接管宝塔装服务候选只读 |
| migrationSwitchPreview | GET | /migration/switch/preview | 标准版切换页签·「查看切换计划」/「重新预检」 | 预检结论、原因、版本与切换计划只读（不落库） |
| migrationCleanupPreview | GET | /migration/cleanup/preview | 宝塔残留清理页签（进入 / 刷新） | 可清理清单、受保护对象、依赖检测、隔离目录状态、`confirmPhrase` 只读 |

**负空间（readonly 不可见 Action，6 个，均为 POST 写接口；ADR-018 矩阵逐项对应）**：

| admin Action（readonly 不注册） | api 权限矩阵 ✗ 项 | 负空间落法 |
|--------------------------------|------------------|-----------|
| migrationTaskApply | POST /migration/task/apply = ✗ | 迁移预览表格不渲染勾选列与「开始迁移…」按钮；不渲染「开始迁移确认弹层」（4.2.5）与其中 `pruneOldSnapshots` 选项；无「已选 {n} 项」计数 |
| migrationTaskRollback | POST /migration/task/rollback = ✗ | 任务表操作列不渲染「回滚…」；任务详情 Drawer 不渲染「后续操作区」中的「回滚到迁移前…」及迁移回滚确认弹层（4.3.3） |
| migrationSwitchApply | POST /migration/switch/apply = ✗ | 标准版切换预检计划区不渲染「切换为标准版…」按钮与切换确认弹层（4.4.1） |
| migrationSwitchRollback | POST /migration/switch/rollback = ✗ | 标准版切换候选表与预检计划区不渲染「回滚到宝塔版…」按钮；任务详情（switch_standard）不渲染该按钮、切换回滚确认弹层（4.4.2）及其中 `uninstallStandardPackage` 选项 |
| migrationCleanupApply | POST /migration/cleanup/apply = ✗ | 宝塔残留清理可清理清单不渲染勾选列与「清理所选…」按钮；不渲染清理强确认弹层（4.5.1）与确认短语输入 |
| migrationCleanupRestore | POST /migration/cleanup/restore = ✗ | 任务详情（cleanup）与清理记录不渲染「恢复宝塔残留…」按钮；不渲染恢复确认弹层（4.5.2） |

> **越界兜底**：即使伪造请求，后端 `RequirePerm(migration.manage)` + CSRF 拦截返回 `AUTH_008`（只读未持 `migration.manage`）/ `AUTH_003`；本 PageSpec 以不渲染保证无入口。**计数：7 只读 Action + 6 负空间 = 13 接口全集**（读 7 + 写 6；与 admin 13 Action 机械对齐，写 6 项逐一对应 admin 的 6 个 POST Action）。

**刷新纪律**：与 admin 文档第 2 节完全一致（只读查询部分）：migrationPreviewList 进入/筛选/重新扫描/终态重拉（无自动轮询）；migrationPreviewDetail 打开时按需一次（不缓存不轮询）；migrationTaskList 进入/筛选/分页/刷新/终态重拉；migrationTaskDetail 打开拉一次，`pending`/`running` 2s 轮询、终态即停、卸载/切走清理定时器、终态跃迁重拉 taskList 与当前页签数据；migrationSwitchList 进入/刷新；migrationSwitchPreview 点击时按 `service` 拉一次；migrationCleanupPreview 进入/刷新；页头在途横幅复用 `migrationTaskDetail(inFlightTaskId)` 轮询（与任务详情 Drawer 共用句柄）。无 SSE/WS/常驻定时器。

## 第 3 节 字典 Key 清单

同 admin 文档第 3 节 **14 个 Key**（8 项 migration 定稿枚举：migration_item_category / migration_item_feasibility / migration_source_state / migration_task_action / migration_task_status / migration_item_result / migration_switch_conclusion / migration_cleanup_kind + 6 项既有复用：env_type / db_engine / db_conn_mode / firewall_backend / container_status / panel_role）；取值、显示名、状态颜色方案、非字典取值集合、格式化规则（时间本地时区、字节 1024 进制、空值「—」）与 admin 完全一致（两角色同数据同呈现）。数据源偏差同 admin：不实现 `POST /{domain}/dict/batch`，字典由前端 TS 常量提供（`frontend/src/types/enums.ts`）。

## 第 4 节 列表页

### 4.1 迁移页（migration-panel，只读视图）— 路由 /migration

- 页头、标题说明条、四页签结构（迁移预览 / 任务台账 / 标准版切换 / 宝塔残留清理）与 admin 一致；`?tab=` 直达同 admin（缺省 preview，非法回落 preview）。
- **页头在途横幅**：与 admin 同等可见（`inFlightTaskId` 非空 → NAlert info + 「查看任务」按钮 → 切到任务台账并打开该任务详情；2s 轮询同 admin）。
- **平台不支持 / 扫描失败**：`MIG_023` → 页级 NResult error「当前环境不支持迁移」+ `data.reason` + 「重试」；`MIG_024` → NAlert error「扫描失败」+ `data.reason` + 「重试」；同等呈现（观测能力）。
- **无任何写入口**：页头与四个页签均不渲染开始迁移、回滚、切换、切换回滚、清理、恢复按钮与对应弹层（负空间 6 项，第 2 节）。

### 4.2 迁移预览页签（只读视图）

**来源状态条与概览**（与 admin 4.2.1 完全一致）：`sourceState` 三态分流 NAlert、`metadataRead=false` 时 `metadataNote`、概览统计（`summary`）、快照统计（`snapshots.count`/`keep`/`pruneNeeded` + 「已达保留上限」NTag 与 tooltip）、`scannedAt`、`runningTaskId` 在途提示（「已有迁移任务 #{runningTaskId} 在执行」+「查看任务」）。

**筛选与工具栏**：`category` / `feasibility` / `processed` 三个 NSelect 与「重新扫描」按钮**两角色同样可用**（只读查询）；无「开始迁移…」按钮、无「已选」计数、无勾选列。

**迁移项表格（NDataTable）**：列与 admin 4.2.3 一致但**去掉勾选列**（列：序号 / 名称 / 类别 / 判定 / 版本 / 来源路径 / 摘要 / 凭据 / 已处理 / 操作）；「名称」link 与操作列「详情」可点（打开项详情 Drawer）；排序按 `suggestedOrder` 升序（同序保持接口原序）；空态/加载/错误/不合规项高亮（`MIG_003` 对只读不可达，不出现）与 admin 一致。

#### 4.2.1 项详情 Drawer（只读）

与 admin 4.2.4 完全一致：头部（`name` + `feasibility` + `category` + `itemId`）、概要字段（`summary` / `sourcePath` / `version` / `suggestedOrder` / `processed` / `credentialReady` / `risk` / `reason` / `guidance`）、`detail` 按 kind 字段表（site / cert / db_instance / cron_job / firewall_rule / env_service / node_project / docker_container / compose_project）；**不显示凭据/密码/私钥内容**（`cert` 仅 `keyPathPresent` 存在性；`db_instance` 仅 `users` 用户名与 `credentialReady`）；底部仅「关闭」，无执行按钮。`MIG_002` → 关闭 Drawer + 重拉 migrationPreviewList；其他错误 + 「重试」。

### 4.3 任务台账页签（只读视图）

**筛选、分页、刷新**：与 admin 4.3.1 一致（`action` / `status` / `page` / `pageSize`，默认 20，上限 100）；`inFlightTaskId` 在途提示同等可见。

**任务表格**：列与 admin 4.3.1 一致（序号 / 任务号 / 动作 / 状态 / 来源 / 发起者 / 项数 / 逐项结果 / 目标服务 / 关联任务 / 发起时间 / 结束时间 / 操作）；**操作列仅「详情」与「后续任务 #{followUpTaskId}」link**（可打开后续任务详情）；`followUpDone===true` → NTag blue「已回滚」/「已恢复」同等可见；**不渲染「回滚…」按钮**（负空间）。空态与 admin 相同但无「去迁移预览」按钮（只读无操作需求；空态文案「还没有迁移任务。」+ 说明「管理员在「迁移预览」勾选可迁移的项目并开始迁移后，任务会显示在这里。」）。

#### 4.3.1 任务详情 Drawer（只读视图）

与 admin 4.3.2 同结构，差异仅在「后续操作区」：

| 区块 | admin | readonly |
|------|-------|----------|
| 头部（任务号/动作/状态 Tag/刷新）、进行中 NAlert 与 2s 轮询、终态即停与重拉 | 有 | **完全一致**（观测轮询非变更操作） |
| 概要 NDescriptions（全字段，含 `failedStage` / `targetService` / `followUpTaskId` / `followUpDone` / `rollbackable` 等） | 有 | **完全一致** |
| 失败信息（`error` 全文 + `failedStage` 显示名） | 有 | **完全一致** |
| 逐项结果表（`itemResults[]` 8 列：序号 / 对象或步骤 / 类别 / 步骤 / 结果 / 原因 / 登记标识 `providerRef` / 回滚结果 `rollbackResult`） | 有 | **完全一致**（只读） |
| 任务项折叠区（`items[]`） | 有 | **完全一致** |
| 迁移前快照（`snapshot`：`dir` / `createdAt` / `fileCount` / `totalBytes`） | 有 | **完全一致** |
| 清理清单（`cleanupManifest`：`quarantineDir` / `cleanedAt` / `operator` / `entries[]` 9 列，条目含 `sizeBytes` / `sha256`（摘要列：64 位小写 hex，文件=内容 SHA-256、目录=按相对路径排序的文件树摘要，口径见 api §4.4.1；P2）/ `serviceActiveBefore` / `autostartEnabledBefore`） | 有 | **完全一致** |
| 输出尾部（`outputTail`，等宽只读，≤200 行） | 有 | **完全一致** |
| 后续操作区（回滚到迁移前 / 回滚到宝塔版 / 恢复宝塔残留 / 查看后续任务 / `rollbackable` 按钮） | 有（admin） | **整区不渲染**（6 个写 Action 负空间；`followUpTaskId` link 已在概要中出现，只读可用；`followUpDone` Tag 在概要/任务表已呈现） |

### 4.4 标准版切换页签（只读视图）

- **说明条、刷新、候选服务表**：与 admin 4.4 一致（服务 / 当前版本 / 运行状态 / 安装目录 / 能否切换 列）；操作列仅「查看切换计划」（两角色可用）；**不渲染「回滚到宝塔版…」按钮**（负空间）；`supported=false` 与 `unsupportedReason` tooltip 同等呈现；空态/加载失败同 admin（空态「还没有已接管的宝塔装服务。管理员在「迁移预览」完成迁移后，切换计划会显示在这里。」；失败 + 「重试」）。
- **预检计划区**（页内 NCard，`selectedService` 非空）：标题行（结论 NTag、`reasons[]`、`generatedAt`、`currentVersion` / `targetVersion`、`supportedPlatform`）与切换计划表（`plan.steps[]`：序号 / 步骤 / 说明 / 影响 / 校验点 / 可回滚 + `plan.backupRequired` / `downtimeHint` / `rollbackPlan`）**与 admin 完全一致可见**；`plan===null` 时显示「当前没有可执行的切换计划。」+ `reasons`；「重新预检」可用；**不渲染「切换为标准版…」按钮与 admin 操作区**（负空间）。`MIG_010`（直改 URL 的无效目标）与 `MIG_023` 同 admin 错误处理；`MIG_011` 对只读不可达（随切换执行入口）。
- 注：readonly 不展示回滚入口——无需 `migrationTaskList(action='switch_standard')` 派生；该页签只调 `migrationSwitchList` 与 `migrationSwitchPreview`。

### 4.5 宝塔残留清理页签（只读视图）

- **状态横幅**：与 admin 4.5 完全一致——`dependencyCheck.blocked=true` → NAlert error「有未迁移的依赖还在引用宝塔，暂时不能清理」+ `findings[]` 列表；`quarantineAvailable=false` → NAlert error + `quarantineReason`；`defaultKeep=true` → NAlert info「默认保留宝塔残留：只有勾选项目并输入确认短语后才会执行清理。」；`scannedAt`；`MIG_024` / `MIG_025` 同等呈现。
- **可清理清单表**：列与 admin 一致但**去掉勾选列**（名称 / 类型 / 路径或服务 / 大小 / 说明 / 可清理）；`cleanable=false` 的 NTag「暂不可清理」+ `blockReason` tooltip 同等可见；**无「清理所选…」按钮、无「已选」计数**（负空间）。
- **受保护对象区块**：折叠区「不会被清理的对象（{n}）」与 3 列表（类型 / 路径 / 原因，`protectedItems[]`）同等可见。
- **清理记录区块**（`migrationTaskList(action='cleanup')`）：任务号 link（打开任务详情 Drawer）、状态、项数、逐项结果、发起时间、结束时间同等可见；操作列仅「查看」；**不渲染「恢复宝塔残留…」按钮与恢复确认弹层**（负空间）。
- 清理强确认弹层（4.5.1）与恢复确认弹层（4.5.2）对 readonly 不可达（无触发按钮）。

### 4.6 入口链路（只读视图）

| # | 触发 | 弹层 | Action | 接口 |
|---|------|------|--------|------|
| 1 | 进入迁移预览页签 / 筛选变化 / 「重新扫描」 | 无 | migrationPreviewList | GET /migration/preview/list |
| 2 | 迁移项「名称」link / 「详情」 | NDrawer 项详情 | migrationPreviewDetail | GET /migration/preview/detail |
| 3 | 进入任务台账页签 / 筛选 / 分页 / 刷新 / 在途横幅「查看任务」/ 清理记录 | NDrawer 任务详情 | migrationTaskList、migrationTaskDetail | GET /migration/task/list、GET /migration/task/detail |
| 4 | 进入标准版切换页签 / 刷新 / 候选行「查看切换计划」/「重新预检」 | 无（页内预检计划区） | migrationSwitchList、migrationSwitchPreview | GET /migration/switch/list、GET /migration/switch/preview |
| 5 | 进入宝塔残留清理页签 / 刷新 / 清理记录「查看」 | 无 | migrationCleanupPreview、migrationTaskList、migrationTaskDetail | GET /migration/cleanup/preview、GET /migration/task/list、GET /migration/task/detail |

> 只读视图无任何弹层提交（确认类按钮不存在）。

## 第 5 节 表单页

**无**——readonly 无任何表单提交入口：6 个确认弹层（开始迁移确认 4.2.5 / 迁移回滚确认 4.3.3 / 切换确认 4.4.1 / 切换回滚确认 4.4.2 / 清理强确认 4.5.1 / 恢复确认 4.5.2）对只读角色不可达（无触发按钮）；行内筛选（迁移预览三项筛选、任务台账两项筛选 + 分页）为只读查询控件，只拼装真实 query 参数（无草稿态）。

## 第 6 节 详情页

同 admin：无独立详情路由页——项详情 Drawer（4.2.1）、任务详情 Drawer（4.3.1，只读视图无后续操作区）、标准版切换预检计划区（4.4 页内 NCard）均可查看；任务详情 `pending`/`running` 2s 观测轮询终态即停、终态重拉列表与当前页签数据同 admin。

## 第 7 节 路由定义

| 路由 | 页面 | meta |
|------|------|------|
| /migration | migration-panel | `{requiresAuth:true, title:'迁移', permission:'migration.view'}`（两角色同路由，组件内按角色渲染子集）；支持 query `tab=preview\|tasks\|switch\|cleanup`（可选，缺省 `preview`，非法值回落 `preview`） |

**守卫顺序**（与全局框架一致）：sessionCurrent 探测 → 权限校验（`migration.view`；无权限 → 403 页 / AUTH_008）；readonly 无 `migration.manage`，不渲染写入口；后端 `RequirePerm(migration.manage)` + CSRF 兜底（伪造 POST 返回 `AUTH_008` / `AUTH_003`）。

**侧边菜单**：与 admin 同项（`{Key:'migration', Permission:'migration.view', Title:'迁移', Path:'/migration', Icon:'swap', Order:860, Visibility:[admin, readonly]}`；B.2-9 `panel-core` 菜单登记（api-panel-core.md v3.9 增量 v3.9）与 B.2-8 `account-auth` 权限键目录 `migration.view` / `migration.manage`（api-account-auth.md v2.13 增量 v2.13：38→40 键、readonly 15→16 查看键）已于 2026-12-25 同步登记）。

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | 只读 Action ↔ api-migration.md v1.0 接口：**7 只读 Action 全映射 + 6 负空间逐项对应 = 13 接口全集**（读 7 + 写 6） | ✅ 第 2 节 |
| 2 | 负空间 6 个与 api §3.3 权限矩阵 POST ✗ 项逐项对应（migrationTaskApply / migrationTaskRollback / migrationSwitchApply / migrationSwitchRollback / migrationCleanupApply / migrationCleanupRestore） | ✅ 第 2 节 |
| 3 | 字典 Key 14/14 与枚举池定稿同值（引 admin 第 3 节；含 8 项 migration 定稿 + 6 项既有复用） | ✅ 第 3 节 |
| 4 | 观测能力与 admin 同等（ADR-018 全可看）：迁移预览、项详情、任务台账、任务详情（含逐项结果/快照/清理清单/输出尾部）、切换候选与预检计划、清理预览与受保护对象、清理记录；两 Drawer 与预检计划区同等可看；2s 观测轮询同等可用 | ✅ 4.1~4.6 |
| 5 | 只读页面无任何写入口：无勾选列、无「开始迁移…」、无「回滚…」、无「切换为标准版…」/「回滚到宝塔版…」、无「清理所选…」、无「恢复宝塔残留…」；6 个确认弹层不可达；任务详情无「后续操作区」 | ✅ 4.1~4.5 / 第 5 节 |
| 6 | 错误码：可达 `MIG_001`、`MIG_002`、`MIG_005`、`MIG_010`、`MIG_023`、`MIG_024` + `AUTH_001`、`AUTH_002`、`AUTH_008` + `RATE_LIMITED`；写侧码（`MIG_003`、`MIG_004`、`MIG_007`、`MIG_008`、`MIG_009`、`MIG_012`、`MIG_015`、`MIG_019`、`MIG_022`、`MIG_025`、`MIG_026` 等 20 个）对只读不可达（随写入口）；`AUTH_003` 不可达（无 POST） | ✅ 第 1 节 |
| 7 | 查询条件仅含 API 真实参数（与 admin 相同：preview `category`/`feasibility`/`processed`；preview/detail `itemId`；task `action`/`status`/`page`/`pageSize`；task/detail `taskId`；switch/preview `service`）——不虚构 | ✅ 4.2 / 4.3 / 4.4 / 4.5 |
| 8 | 凭据零回显同等：页面不显示密码/私钥/宝塔凭据；`cert` 仅 `keyPathPresent`；`db_instance` 仅 `users` 与 `credentialReady`；`providerRef` 为登记标识快照 | ✅ 4.2.1 / 4.3.1 |
| 9 | 实况如实呈现同 admin：`sourceState` 三态 / `feasibility` 三态 / `credentialReady` 可空 / `running` 三态 / `processed` / `snapshots` / `conclusion` 三态 / `dependencyCheck.blocked` / `quarantineAvailable`；空值「—」 | ✅ 4.2~4.5 |
| 10 | 跨模块契约已同步登记：`migration.view` / `migration.manage` 权限目录（B.2-8）与菜单登记（B.2-9）已于 2026-12-25 同步登记（api-account-auth v2.13 / api-panel-core v3.9）；页面不虚构未提供的能力 | ✅ 第 7 节 / 待复核跨模块项 |
| 11 | 字典数据源偏差声明（无 dict/batch，前端 TS 常量）同 admin | ✅ 第 3 节 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.0 | 2026-12-25 | initial | 首次生成（只读视角；数据源 api-migration.md v1.0 / admin PageSpec v1.0）：`/migration`（hybrid：四页签 + 两 Drawer 只读视图）；**7 只读 Action + 6 负空间 = 13 接口全集**（读 7 + 写 6 机械对齐 admin 与 api §3.3）；14 字典 Key 引 admin 第 3 节；0 独立表单路由 / 0 独立详情路由；清理强确认与恢复弹层不可达；任务详情无后续操作区；在途 2s 观测轮询终态即停同 admin；错误码可达 6 个 MIG 码、写侧 20 个不可达；⚠️A1~A17 与 7 项交互确认默认列于「待复核」；FX 质量清单与输出校验见第 10 节 |

## 第 10 节 FX 质量清单与输出校验

### 10.1 FX 质量清单（分册 9 节结构逐节落实）

> FX-001~FX-141 逐条清单文件未随引擎 payload 发布（全仓既有先例）。本节按分册 9 节结构逐节自查（只读视角适用项），并配合第 8 节全局一致性自查与 10.2 输出校验；全量 141 项留待 Gate 1 validation 执行。

| 章节 | 编号范围 | 项数 | 落实与结果 |
|------|---------|------|-----------|
| 第 1 节 模块元信息 | FX-001~005 | 5 | ✅ 5/5——模块编码/用户类型 readonly/数据源版本/业务与页面类型/组件体系齐备；错误处理列明可达与不可达码 |
| 第 2 节 Action 定义 | FX-006~016 | 11 | ✅ 11/11——7 只读 Action 表 + 6 负空间表 + 越界兜底 `AUTH_008` + 计数 7+6=13 + 刷新纪律同 admin + operList 不适用声明 |
| 第 3 节 字典 Key 清单 | FX-017~020 | 4 | ✅ 4/4——14 Key 引 admin 第 3 节同值、颜色方案同 admin、非字典取值同 admin、dict/batch 偏差同 admin |
| 第 4 节 列表页 | FX-021~051 | 31 | ✅ 只读适用项全过——4.1~4.6：页头、四页签只读视图、筛选/分页/刷新、表格列（去勾选/去写操作列）、空态/加载/错误态、Drawer 只读、清理记录、只读入口链路；写入口与弹层按负空间不渲染 |
| 第 5 节 表单页 | FX-052~112 | 61 | ✅ N/A 声明（readonly 无表单提交入口，第 5 节）；行内只读查询控件已核对 |
| 第 6 节 详情页 | FX-113~121 | 9 | ✅ 9/9——项详情 Drawer（4.2.1）、任务详情 Drawer 只读差异表（4.3.1 九区块对位）、预检计划区（4.4）；无独立详情路由声明 |
| 第 7 节 路由定义 | FX-122~125 | 4 | ✅ 4/4——路由表、meta（permission `migration.view`）、守卫顺序、侧边菜单（两角色同项，已同步登记 B.2-8/B.2-9 标注） |
| 第 8 节 全局一致性 | FX-126~137 | 12 | ✅ 11/11 适用项全过（第 8 节）——S7 7+6=13、S8 14、S4 观测同等、负空间完整、可达/不可达错误码、查询参数、凭据零回显、实况如实、跨模块已同步登记 |
| 第 9 节 文档版本与变更记录 | FX-138~141 | 4 | ✅ 4/4——v1.0 / 2026-12-25 / initial / 变更说明与数据源；头部最后更新一致 |

### 10.2 输出校验（本稿机械自查）

| # | 检查 | 结果 |
|---|------|------|
| 1 | 7 只读 Action 与 api-migration.md v1.0 的 7 个 GET 接口（方法+路径）双向全等，Action 名与 §3.5 函数名一致；写侧负空间 `migrationSwitchRollback` 对应 api §3.5 `MigrationSwitchRollbackRequest` `{service: EnvType, uninstallStandardPackage?: boolean}`（缺省 false，与 api §4.3.4 :792 / admin 4.4.2 / §5 :342-343、:439 一致，P1） | ✅ 7/7 |
| 2 | 6 负空间 Action 与 api 6 个 POST 接口逐项对应（admin 6 写 Action 全含）；`migrationSwitchRollback` 负空间覆盖 `uninstallStandardPackage` 选项不渲染（P1） | ✅ 6/6 |
| 3 | 14 字典 Key 与枚举池逐值一致（引 admin 第 3 节，脚本直接解析两份文档） | ✅ 14/14 |
| 4 | 只读 Action 全部为 GET（无 POST/CSRF）；文档中无只读可触发的写入口描述 | ✅ |
| 5 | 错误码：可达 6 个 MIG 码 + AUTH/RATE_LIMITED；不可达 20 个 MIG 码（写侧）列明；无自造错误码 | ✅ |
| 6 | 9 个一级章节 + 第 10 节 + 待复核 齐全；第 9 节含 v1.0 initial 行；头部最后更新 2026-12-25 | ✅ |
| 7 | 路由 `/migration` 与菜单/权限键（`migration.view`，两角色同项）在位 | ✅ |
| 8 | 空模板待填项 / 待办标记 0；无真实服务器地址/凭据/私钥（ER-05）；用户可见文案为中文人话（ER-04） | ✅ |
| 9 | Gate 1 修复轮回归：P1 写侧负空间请求体一致、P2 清理清单摘要 `sha256` 列（9 列）、W-01 snapshot DTO 口径、W-05 跨模块已同步、W-06 自检口径、W-07 用户复核确认注记 | ✅ 已订正（4.3.1 / §7 / §8 / §10 / 待复核） |

### 10.3 自检结论（临时脚本未入库、不可复跑）

本稿自检未向仓库提交核验脚本——当次以系统临时目录下的临时脚本执行核对并记录输出 `ALL PASS`；该临时脚本未入库、不可复跑（W-06）。10.2 第 1~9 项为当次核对记录：可机械复核部分按本节列出的判据人工重跑；最终以 Gate 1 validation 复核为准。Gate 1 修复轮（P1/P2/W-01/W-06）已同步订正 10.2 第 1、2、9 项。

## 待复核（无人值守默认项）

> 本节为 D4 在无人值守下按 api-migration.md v1.0 契约、PRD 与 go-vue3 栈规约取的全部默认。**2026-12-25 用户复核：全部按默认口径确认（⚠️A1~A17、7 项交互确认默认与 D4-R1~R10 均不改判）。**

### 7 项交互确认默认（分册 Step 4；readonly 视角）

| # | 确认项 | 取值（默认） | 依据 |
|---|--------|-------------|------|
| 1 | 模块元信息 | 模块编码 migration（域前缀 `/migration`）；业务类型=台账混合型 + 集成对接型；页面类型=hybrid（单路由四页签只读视图）；用户类型 readonly | api 1.4 / D-01 / admin 第 1 节 |
| 2 | 查询条件 | 迁移预览 `category`/`feasibility`/`processed`；任务台账 `action`/`status`/`page`/`pageSize`；不设关键字搜索（API 无该参数）；均为只读 GET 查询 | api §4 / §3.5 |
| 3 | 表格列 | 与 admin 同列但去勾选列与写操作列：迁移项 10 列（序号/名称/类别/判定/版本/来源路径/摘要/凭据/已处理/操作）、任务 13 列（序号/任务号/动作/状态/来源/发起者/项数/逐项结果/目标服务/关联任务/发起时间/结束时间/操作）、切换候选 6 列、清理项 7 列（去勾选列则为 6 列）、受保护对象 3 列、逐项结果 8 列 | api §4；admin 4.2.3 / 4.3.1 |
| 4 | operList | **不适用**（本项目 API 无 operList 字段）；readonly 无任何写操作按钮，6 个写 Action 全部负空间不渲染 | api §3.3；第 2 节 |
| 5 | 表单分组 | 无（readonly 无任何表单提交入口与弹层） | 第 5 节 |
| 6 | 详情 Card | 项详情 Drawer（概要 + `detail` 按 kind 键值表）；任务详情 Drawer 只读（概要 / 失败信息 / 逐项结果 / 任务项 / 迁移前快照 / 清理清单 / 输出尾部；无后续操作区）；预检计划区 | admin 4.2.4 / 4.3.2 / 4.4 |
| 7 | 页面类型覆盖 | hybrid（单页四页签，只读子集）；不设独立表单路由、独立详情路由；不采用 code 型 | 分册 2.2 |

### D4 自行裁定的默认（2026-12-25 用户复核：全部按默认口径确认）

| # | 默认项 | 取值 | 理由 |
|---|--------|------|------|
| D4-R1 | 只读负空间 6 项 | 对应 6 个 POST 写接口：migrationTaskApply / migrationTaskRollback / migrationSwitchApply / migrationSwitchRollback / migrationCleanupApply / migrationCleanupRestore；前端不渲染入口 + 后端 `RequirePerm(migration.manage)` + CSRF 兜底（`AUTH_008`/`AUTH_003`） | api §3.3 权限矩阵（readonly 对 7 个 GET 均 ✓、对 6 个 POST 均 ✗）；ADR-018 边界 |
| D4-R2 | 只读查询同等可用 | 三个筛选、重新扫描、查看项详情、查看任务详情（含 2s 观测轮询）、查看切换计划、查看清理预览与受保护对象、查看清理记录均对 readonly 开放 | ADR-018「迁移预览/任务/切换预检/清理预览全可看」；api §3.3 读接口 admin+readonly |
| D4-R3 | 只读错误码可达面 | 可达：`MIG_001`、`MIG_002`、`MIG_005`、`MIG_010`、`MIG_023`、`MIG_024` + `AUTH_001`、`AUTH_002`、`AUTH_008` + `RATE_LIMITED`；不可达（写侧随入口）：`MIG_003`、`MIG_004`、`MIG_006`~`MIG_009`、`MIG_011`~`MIG_022`、`MIG_025`、`MIG_026`、`AUTH_003` | api §3.4 / §3.5；第 1 节 |
| D4-R4 | 任务表只读操作列 | 仅「详情」与「后续任务 #{followUpTaskId}」link；`followUpDone` Tag（已回滚/已恢复）同等可见；不渲染「回滚…」 | admin D4-7 的反向；api `MigrationTaskSummary` 字段 |
| D4-R5 | 标准版切换只读 | 不展示「回滚到宝塔版…」/「切换为标准版…」；不调用 `migrationTaskList(action='switch_standard')` 派生回滚入口；候选、预检计划、reasons、`supportedPlatform`、计划步骤表与 admin 同等可见 | admin 4.4；负空间 |
| D4-R6 | 清理记录只读 | 仅「查看」；不渲染「恢复宝塔残留…」；清理预览中的 `confirmPhrase` 字段随预览响应返回但页面不展示（仅强确认弹层用；只读弹层不可达） | admin 4.5；负空间 |
| D4-R7 | 空态文案 | 任务台账空态提示「管理员在「迁移预览」勾选可迁移的项目并开始迁移后，任务会显示在这里。」；标准版切换空态提示「管理员在「迁移预览」完成迁移后，切换计划会显示在这里。」；不渲染任何行动按钮 | ER-04 人话；admin 空态文案只读化 |
| D4-R8 | 清理强确认 / 恢复弹层 | 对 readonly 不可达（无触发按钮）；输入 `confirmPhrase` 与 `itemIds` 选择不渲染 | 第 2 节负空间、第 5 节 |
| D4-R9 | 设计默认承接 | api-migration.md v1.0 D-03~D-21 与 PRD/BA/AA 的 **⚠️A1~A17 设计默认：2026-12-25 用户复核全部按默认口径确认（不改判）**；本稿按默认口径生效 | prd-migration.md 第九部分；admin 待复核 D4-15；W-07 |
| D4-R10 | 菜单/权限键已同步登记 | `migration.view` / `migration.manage`（B.2-8）与菜单登记（B.2-9）已于 2026-12-25 在 api-account-auth.md v2.13 增量 v2.13（38→40 键、readonly 15→16）与 api-panel-core.md v3.9 增量 v3.9 同步登记；只读角色持 `migration.view`、菜单两角色同项 | admin 待复核 D4-13；api D-15；W-05 |

### 跨模块项（B.2-1~B.2-9 已于 2026-12-25 同步登记；承接 D1 AA 附录B.2 / D3 §4.5；W-05）

| 编号 | 提供方 | 同步登记内容（提供方文档条款） | 对 PageSpec 的影响 |
|------|--------|-------------------------------|--------------------|
| B.2-8 | account-auth | **已同步登记**：api-account-auth.md v2.13 增量 v2.13——权限目录 +`migration.view` / `migration.manage`（38→40 键；view 15→16、manage 14→15；readonly 15→16 查看键）；审计动作码字典 246→259（migration 13 码） | 只读角色持 `migration.view`（16 查看键之一），可见 `/migration` 全部读接口；联调以 account-auth v2.13 条款为准 |
| B.2-9 | panel-core | **已同步登记**：api-panel-core.md v3.9 增量 v3.9——菜单 `{Key:'migration', Permission:'migration.view', Title:'迁移', Path:'/migration', Icon:'swap', Order:860, Visibility:[admin,readonly]}`；`dougong migrate-bt` 8 子命令登记（main.go 白名单 + cli.go 分发） | 侧边菜单入口与路由挂载以 panel-core v3.9 登记为准；两角色同项（readonly 菜单可见、只读视图） |
| B.2-1~B.2-7 | env-mgmt / site-mgmt / database-mgmt / cron-backup / firewall / app-mgmt | **已同步登记**：api-env-mgmt v1.14（B.2-1/B.2-2）、api-site-mgmt v3.7（B.2-3）、api-database-mgmt v2.11（B.2-4）、api-cron-backup v2.6（B.2-5）、api-firewall v1.3（B.2-6）、api-app-mgmt v1.10（B.2-7）——迁移执行所消费的进程内 OHS（api D-07 / §4.5 表） | 只读页面不直接依赖；任务逐项结果由后端如实产出后呈现 |
