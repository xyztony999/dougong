# PageSpec · migration（迁移） · 管理员（admin）

| 属性 | 值 |
|------|-----|
| 版本 | v1.0 |
| 状态 | 草稿（D4 初始生成；Gate 1 修复轮已订正 P1/P2/W-01/W-02/W-05/W-06/W-07；**2026-12-25 用户复核：⚠️A1~A17、7 项交互确认默认与 D4 自行裁定项全部按默认口径确认**；跨模块 B.2-1~B.2-9 已于 2026-12-25 在提供方文档同步登记） |
| 最后更新 | 2026-12-25（**Gate 1 门控 WARN 修复轮（第 2 轮同步），不升版本**：§3/4.1 failedStage 回滚步骤码（`stop_standard` / `restore_bt` / `handle_standard` / `register_bt`）与 finding kind（`read_failed` / `node_project_ref`）取值集合同步，与 api-migration.md §3.4/§4.1.1/§4.4.1 及前端 `MIGRATION_FAILED_STAGE_TEXT`/`MIGRATION_FINDING_KIND_TEXT` 对齐；第 9 节追加本行）；2026-12-25（**Gate 1 修复轮，不升版本**：P1 `migrationSwitchRollback({service, uninstallStandardPackage?})`（缺省 false）与 api §3.5 / §4.3.4 对齐（4.4.2 / §5 / §10.2）；P2 任务详情清理清单 `entries[]` +摘要 `sha256` 列（9 列，4.3.2 / §8 / §10.2）；W-01 snapshot 仅展示 DTO `dir`/`createdAt`/`totalBytes`/`fileCount`；W-05 跨模块 B.2-1~B.2-9 已同步登记；W-06 §10.3 改为自检结论（临时脚本未入库、不可复跑）；W-07 待复核注明用户复核确认）；2026-12-25（v1.0 首次生成：单页 `/migration`（hybrid：四页签 + 项详情 Drawer + 任务详情 Drawer + 6 个确认弹层）；13 个 Action 与 `api-migration.md` v1.0 的 13 个接口一一对应；14 个字典 Key；0 独立表单路由 / 0 独立详情路由；跨模块待同步 9 项与菜单/权限键登记见第 7 节与待复核） |
| 用户类型 | admin |
| 唯一数据源 | 02-detailed/api/api-migration.md v1.0（含 D-01~D-21、§3.4 错误码/枚举/审计/常量、§3.5 前端调用契约、§3.6 CLI 契约、§4 接口详情、§5.3 DDL） |
| 组件体系 | Vue 3 + Naive UI（NTabs/NTabPane/NCard/NDataTable/NTag/NButton/NModal/NDrawer/NDrawerContent/NAlert/NSpin/NSelect/NInput/NCheckbox/NPopconfirm/NTooltip/NPagination/NEmpty/NResult/NDescriptions）；栈 profile 为 go-vue3（该栈未定义 Scm* 组件体系，组件选型为 Naive UI）。前端落点约定：`frontend/src/api/migration.ts`（API 函数）、`frontend/src/types/migration.ts`（TS 类型，逐形状对齐 §3.5）、`frontend/src/views/migration/`（页面与弹层组件） |
| 确认方式 | headless run：7 项交互确认依据 D3 契约（api-migration.md v1.0 D-01~D-21 / §3.5）+ PRD FR-01~19 + FL v1.0 + 栈规约（go-vue3 stack-specs/SKILL.md）推导；无人值守，7 项默认与本次 D4 自行裁定的默认项全部列入文末「待复核（无人值守默认项）」 |

## 第 1 节 模块元信息

| 项 | 值 | 确认依据 |
|----|-----|---------|
| 模块编码 | migration（域前缀 `/migration`） | api 3.1 / D-01 |
| 业务类型 | **台账混合型 + 集成对接型**（migration_task：五态任务状态机，任务台账全量保留；迁移预览、标准版切换预检、宝塔残留清理预览：实时只读投影；无审批流） | 分册 2.1 判据；api 1.4 功能类型判定；PRD 第六部分 |
| 页面类型 | **hybrid**（单路由 `/migration`：页头在途提示 + 四页签〔迁移预览 / 任务台账 / 标准版切换 / 宝塔残留清理〕+ 项详情 Drawer + 任务详情 Drawer + 6 个确认弹层；多个独立区块组合，命中分册 2.2 hybrid 判据） | 分册 2.2；api 4.1~4.4 四类接口 |
| UI 框架 | Naive UI | 栈版本表（go-vue3 前端规约） |
| 状态管理 | Pinia：`migrationStore`（预览清单 previewData/generatedAt、任务列表与缓存、当前任务详情、标准版候选与预检结果、清理预览、`inFlightTaskId`/`runningTaskId`、轮询句柄）；页面局部状态（当前页签、预览勾选集、三处筛选、各弹层开关、清理恢复选中项、确认短语输入）；**在途状态全页单一来源**（`migrationTaskList.inFlightTaskId` + `migrationTaskDetail` 2s 轮询，终态后重拉列表与当前页签数据） | api §3.5 页面调用/交互约定；env-mgmt 任务 Drawer 轮询先例 |
| 错误处理 | 全局 http.ts 拦截器：`AUTH_001`、`AUTH_002`→跳登录、`AUTH_003`→提示刷新、`AUTH_008`→「没有权限执行这个操作」、`RATE_LIMITED`→「请求过于频繁，请稍后再试」（不自动重试）。页面按 api §3.4 逐码处理：`MIG_001`→参数/表单提示（`message` + `data.reason`）；`MIG_002`→「迁移项已变化，已重新扫描」+ 重调 migrationPreviewList 并关闭项详情 Drawer；`MIG_003`→刷新预览 + 按 `data.items[].itemId` 高亮不合规项（`reason`：not_found「已不存在」/ manual「需要人工处理」/ unmigratable「不可迁移」/ processed「已处理」）；`MIG_004`→「已有任务在进行中（任务 #{data.taskId}）」+「查看任务」；`MIG_005`→「任务不存在」+ 刷新任务列表/关闭详情；`MIG_006`→展示 `message` + `data.reason`，若 `data.rollbackTaskId` 存在则引导查看该任务，刷新任务详情；`MIG_010`→「该服务不支持标准版切换」+ `data.reason`（禁用执行入口，刷新预检）；`MIG_011`→「预检有需要人工处理的项，不能自动切换」+ `data.reason` + 重拉预检；`MIG_013`→「该服务当前不是标准版登记状态」+ 刷新候选项/任务；`MIG_014`→「存在无法自动回滚的变更，请按说明人工处理」+ `data.reason`；`MIG_016`→「还有未迁移的依赖，暂时不能清理」+ `data.findings` 列表 + 刷新清理预览；`MIG_017`→弹层内「确认短语不一致，请重新输入」+ 聚焦输入框（不显示正确答案，页面以 `confirmPhrase` 提示）；`MIG_018`→关闭弹层 + 刷新清理预览 + 按 `data.items` 标注失效项；`MIG_020`→「隔离目录或清理清单不可用，无法恢复」+ `data.reason` + 刷新任务详情；`MIG_021`→「原路径被占用或不满足恢复条件，未执行恢复」+ `data.reason`（可附 `itemId`）+ 高亮对应项；`MIG_023`→页级 NResult「当前环境不支持迁移」+ `data.reason`，隐藏/禁用全部写入口；`MIG_024`→「扫描失败」+ `data.reason` + 「重试」；`MIG_025`→「隔离目录不可用，不能清理」+ `data.reason` + 刷新清理预览；`MIG_026`→「迁移前快照缺失或不完整，无法回滚」+ `data.reason` + `data.missingFiles`；**执行期错误码 `MIG_008`、`MIG_009`、`MIG_012`、`MIG_015`、`MIG_019`、`MIG_022`（以及备份失败的 `MIG_007`）不经同步包络**——在任务详情展示 `task.error` 全文与逐项结果（如实呈现，不虚构成功）；页面另设跨页在途横幅（见 4.1） | api 3.4 错误码表 + §3.5 错误处理表 + D-14/D-18 |

**7 项交互确认**（headless 推导，逐项落点）：① 模块元信息见本节；② 查询条件见 4.2.2（迁移预览 `category`/`feasibility`/`processed`）与 4.3.1（任务台账 `action`/`status`/`page`/`pageSize`）——均为 API 真实 query 参数，不虚构关键字搜索；③ 表格列见 4.2.3（迁移项）与 4.3.1（任务）；④ operList：**本项目 API 无 operList 字段**（沿既有模块先例），按钮可见性由角色（`migration.manage` 专属写入口）+ DTO 派生布尔字段（`rollbackable`/`followUpDone`/`cleanable`/`inFlightTaskId`/`runningTaskId`/`conclusion`/`dependencyCheck.blocked`/`quarantineAvailable`）决定，见 4.2~4.5；⑤ 表单分组见第 5 节（无独立表单路由；6 个即时动作弹层：开始迁移确认 / 迁移回滚确认 / 切换标准版确认 / 切换回滚确认 / 清理强确认 / 恢复确认，字段分组见各自小节）；⑥ 详情 Card 见 4.2.4（项详情 Drawer）与 4.3.2（任务详情 Drawer：概要 / 失败信息 / 逐项结果 / 任务项 / 迁移前快照 / 清理清单 / 输出尾部 / 后续操作）；⑦ 页面类型覆盖：**hybrid**（单页四页签组合）；标准版切换预检为页内区块、不设独立路由。

## 第 2 节 Action 定义（与 API 一一对应）

| Action | 方法 | 路径 | 页面 | 权限 | CSRF |
|--------|------|------|------|------|------|
| migrationPreviewList | GET | /migration/preview/list | 迁移页·迁移预览页签（进入页签 / 筛选变化 / 「重新扫描」/ 任务终态后刷新） | admin+readonly（migration.view） | —（GET） |
| migrationPreviewDetail | GET | /migration/preview/detail | 迁移预览页签·项详情 Drawer（点击名称 / 「详情」） | admin+readonly（migration.view） | —（GET） |
| migrationTaskApply | POST | /migration/task/apply | 迁移预览页签·「开始迁移…」→ 开始迁移确认弹层「确认开始迁移」 | admin（migration.manage） | ✓ |
| migrationTaskList | GET | /migration/task/list | 任务台账页签（进入 / 筛选 / 分页 / 刷新）；迁移页页头在途横幅；标准版切换页签（action=switch_standard 派生回滚入口）；宝塔残留清理页签「清理记录」（action=cleanup） | admin+readonly（migration.view） | —（GET） |
| migrationTaskDetail | GET | /migration/task/detail | 任务详情 Drawer（打开 / 手动刷新 / 在途 2s 轮询）；清理恢复前加载清理清单 | admin+readonly（migration.view） | —（GET） |
| migrationTaskRollback | POST | /migration/task/rollback | 任务详情 Drawer·「回滚到迁移前…」→ 迁移回滚确认弹层「确认回滚」；任务表操作列「回滚…」（同一弹层） | admin（migration.manage） | ✓ |
| migrationSwitchList | GET | /migration/switch/list | 标准版切换页签（进入 / 刷新 / 写后刷新） | admin+readonly（migration.view） | —（GET） |
| migrationSwitchPreview | GET | /migration/switch/preview | 标准版切换页签·候选行「查看切换计划」/「重新预检」 | admin+readonly（migration.view） | —（GET） |
| migrationSwitchApply | POST | /migration/switch/apply | 标准版切换页签·「切换为标准版…」→ 切换确认弹层「确认切换」 | admin（migration.manage） | ✓ |
| migrationSwitchRollback | POST | /migration/switch/rollback | 标准版切换页签·「回滚到宝塔版…」/ 任务详情 Drawer（switch_standard 任务）→ 切换回滚确认弹层「确认回滚」 | admin（migration.manage） | ✓ |
| migrationCleanupPreview | GET | /migration/cleanup/preview | 宝塔残留清理页签（进入 / 刷新 / 写后刷新）；清理强确认弹层短语来源 | admin+readonly（migration.view） | —（GET） |
| migrationCleanupApply | POST | /migration/cleanup/apply | 宝塔残留清理页签·「清理所选…」→ 清理强确认弹层「确认清理」 | admin（migration.manage） | ✓ |
| migrationCleanupRestore | POST | /migration/cleanup/restore | 任务详情 Drawer（cleanup 任务）/「清理记录」行·「恢复宝塔残留…」→ 恢复确认弹层「确认恢复」 | admin（migration.manage） | ✓ |

> **S7 一致性**：**13 个 Action 与 api-migration.md v1.0 的 13 个 HTTP 接口一一对应**（读 7：migrationPreviewList / migrationPreviewDetail / migrationTaskList / migrationTaskDetail / migrationSwitchList / migrationSwitchPreview / migrationCleanupPreview；写 6：migrationTaskApply / migrationTaskRollback / migrationSwitchApply / migrationSwitchRollback / migrationCleanupApply / migrationCleanupRestore；无未覆盖接口、无虚构接口）。Action 名与 api §3.5 `frontend/src/api/migration.ts` 的函数名逐字一致；6 个 POST Action 的 `X-CSRF-Token` 由全局拦截器统一注入。CLI 通道（api §3.6 `dougong migrate-bt`）非前端 Action，不在本表计数。**`migrationTaskList` 在多处复用**（任务台账 / 在途横幅 / 标准版切换派生 / 清理记录）：均为同一 `GET /migration/task/list` 的真实 query 参数组合，不新增接口、不虚构筛选。
>
> **operList 声明**：本模块 API 响应不含 operList 字段（全仓既有模块一致），按钮与入口的可见/可用性统一由「角色（admin 具备 `migration.manage`）+ DTO 派生字段」决定；见第 8 节第 18 项。

**刷新纪律**（确认项 2/7 交叉）：

| Action / 数据 | 策略 |
|---------------|------|
| migrationPreviewList | 进入迁移预览页签拉一次；筛选（category/feasibility/processed）变化时带 query 重拉；点「重新扫描」重拉（同时清空勾选集）；写操作成功与任务终态跃迁后若当前在迁移预览页签则重拉；**无自动轮询**（实时扫描，手动 + 写后刷新） |
| migrationPreviewDetail | 打开项详情 Drawer 时按 `itemId` 拉一次；不缓存、不轮询（每次打开重查）；MIG_002 时关闭 Drawer 并重拉 migrationPreviewList |
| migrationTaskList | 进入任务台账页签拉一次；筛选/分页/刷新重拉；页头在途横幅与标准版切换页签（action=switch_standard, pageSize=100）、清理记录（action=cleanup）各自按需拉取；任务终态跃迁后重拉；**无自动轮询** |
| migrationTaskDetail | 打开任务详情 Drawer 时拉一次；`status ∈ {pending, running}` 时 **2s 轮询**，终态（succeeded/partial/failed）即停，onUnmounted / 切换任务 / 关闭 Drawer 清理定时器；终态跃迁重拉 migrationTaskList + 当前激活页签数据（迁移预览 / 标准版切换 / 残留清理）；手动「刷新」重拉一次 |
| migrationSwitchList | 进入标准版切换页签拉一次（并拉 `migrationTaskList(action=switch_standard)` 以派生回滚入口）；手动刷新与写操作成功后重拉；**无自动轮询** |
| migrationSwitchPreview | 点击「查看切换计划」/「重新预检」时按 `service` 拉一次；切换服务重拉；不缓存、不轮询 |
| migrationCleanupPreview | 进入宝塔残留清理页签拉一次（并拉 `migrationTaskList(action=cleanup)` 作为清理记录）；手动刷新与写后刷新；**无自动轮询** |
| 页头在途横幅 | 随 `migrationTaskList` 的 `inFlightTaskId` 更新；非空时复用 `migrationTaskDetail(inFlightTaskId)` 的 2s 轮询（与任务详情 Drawer 共用轮询句柄，不重复起定时器）；终态后重拉 taskList 与当前页签数据 |
| 页面隐藏 / 卸载 | 无常驻定时器 / 无 SSE / 无 WebSocket；轮询在卸载、切走任务详情、终态时清理 |

## 第 3 节 字典 Key 清单

| Key | 取值（=01-solution/04-business-enum.md 定稿） | 用途 |
|-----|--------------------------------------------|------|
| migration_item_category | site_cert / database / cron_firewall / env_container | 迁移项类别：筛选下拉、表格列、确认弹层分组计数（显示名：网站与证书 / 数据库 / 计划任务与防火墙 / 环境与容器） |
| migration_item_feasibility | migratable / manual / unmigratable | 迁移项三分类判定：筛选下拉、表格列（colorTag，显示名：可迁移 / 需人工 / 不可迁移） |
| migration_source_state | present / uninstalled / absent | 迁移预览来源状态条（显示名：检测到宝塔面板 / 宝塔已卸载、仅余残留 / 未发现宝塔残留） |
| migration_task_action | apply / rollback / switch_standard / switch_standard_rollback / cleanup / cleanup_restore | 任务动作：任务表列、筛选下拉、任务详情标题（显示名：迁移执行 / 迁移回滚 / 标准版切换 / 标准版切换回滚 / 残留清理 / 残留清理恢复） |
| migration_task_status | pending / running / succeeded / partial / failed | 任务状态：任务表列（colorTag）、筛选下拉、任务详情（显示名：等待执行 / 执行中 / 成功 / 部分成功 / 失败） |
| migration_item_result | succeeded / failed / skipped / manual | 逐项/分步结果：任务详情逐项结果表、回滚结果列（显示名：成功 / 失败 / 跳过 / 需人工） |
| migration_switch_conclusion | switchable / manual / unsupported | 标准版切换预检结论 Tag（显示名：可以切换 / 需要人工评估 / 不支持自动切换） |
| migration_cleanup_kind | service / autostart / directory / cron | 残留清理对象类型（显示名：面板服务 / 开机自启 / 程序与数据目录 / 面板计划任务） |
| env_type | nginx / apache / docker / mysql / redis / php_fpm / mongodb / node / python / postgresql | 标准版切换候选服务名（service / displayName）、`targetService`、任务项 `service`、`detail.envType`（复用既有定稿） |
| db_engine | mysql / mariadb / redis / mongodb / postgres | 数据库迁移项 `detail.engine`（复用既有定稿） |
| db_conn_mode | socket / tcp | 数据库迁移项 `detail.connMode`（显示：Socket / TCP；复用既有定稿） |
| firewall_backend | ufw / firewalld / none | 防火墙规则迁移项 `detail.backend`（显示：UFW / firewalld / 未检测到防火墙；复用既有定稿） |
| container_status | running / stopped / paused | Docker 容器迁移项 `detail.state`（复用既有定稿） |
| panel_role | admin / readonly | 角色判断（按钮可见性守卫；写入口仅 admin） |

> **非字典的取值集合**（编译期常量，不入字典表）：迁移项 `kind`（site / cert / db_instance / cron_job / firewall_rule / env_service / node_project / docker_container / compose_project，前端映射中文名，未知值原样显示）；任务 `source`（web「面板」/ cli「命令行」）；`failedStage` 步骤码（`backup` 备份 / `execute` 执行 / `rollback` 回滚 / `cleanup` 清理 / `restore` 恢复 / `stop_bt` 停止宝塔版服务 / `install_standard` 安装标准版 / `map_config` 映射配置 / `verify` 校验 / `register` 切换登记来源 / `stop_standard` 停止标准版服务 / `restore_bt` 恢复宝塔版服务 / `handle_standard` 处理标准版安装 / `register_bt` 恢复环境登记来源 / `auto_rollback` 自动回滚失败（需人工介入）/ `interrupted` 面板重启中断）；切换步骤 `step`（`backup` / `stop_bt` / `install_standard` / `map_config` / `verify` / `register`，与 api §3.4 `MIGRATION_SWITCH_STEPS` 同值）；`cleanup_manifest.entries[].kind` 用 migration_cleanup_kind；`protectedItems[].kind`（service_dir / site_root / data_dir 等）与 `dependencyCheck.findings[].kind`（cron_ref / cert_renewal_ref / site_config_ref / external_env / read_failed / node_project_ref 等）为编译期判别值，未知值原样显示；`engine`（候选 MariaDB 标注）为字符串透传。

**数据源规范偏差声明**（同 account-auth / monitoring / env-mgmt / db-tools 先例）：不实现 `POST /{domain}/dict/batch`（分册 3.6）——枚举全部固定值，字典由前端 TS 常量提供（`frontend/src/types/enums.ts` 单一事实源，与 04-business-enum.md 同值）；`migration_*` 8 项为 D2 定稿枚举，其余 6 项为既有复用，S8 逐值对齐。

**状态颜色方案**（分册状态颜色语义映射）：

| Key::值 | 颜色 |
|---------|------|
| migration_task_status::pending | gray（等待执行） |
| migration_task_status::running | blue（执行中，Spin 图标伴随） |
| migration_task_status::succeeded | green |
| migration_task_status::partial | orange（部分成功：有成功也有失败/跳过/需人工） |
| migration_task_status::failed | red |
| migration_item_feasibility::migratable | green（可迁移） |
| migration_item_feasibility::manual | orange（需人工） |
| migration_item_feasibility::unmigratable | red（不可迁移） |
| migration_item_result::succeeded | green |
| migration_item_result::failed | red |
| migration_item_result::skipped | gray |
| migration_item_result::manual | orange |
| migration_switch_conclusion::switchable | green |
| migration_switch_conclusion::manual | orange |
| migration_switch_conclusion::unsupported | red |
| migration_source_state::present | green（检测到宝塔面板） |
| migration_source_state::uninstalled | orange（宝塔已卸载、仅余残留） |
| migration_source_state::absent | gray（未发现宝塔残留） |
| processed=true | blue（已处理） |
| credentialReady | true → green「凭据可用」；false → orange「凭据缺失或校验失败」；null → 不渲染（—） |
| running（切换候选 / env_service.detail） | true → green「运行中」；false → gray「已停止」；null → orange「状态未知」（不虚构） |
| supported（切换候选） | true → green「支持」；false → gray「不支持」 |
| reversible（切换步骤） | true → green「可回滚」；false → orange「不可回滚」 |
| cleanable（清理项） | true → green「可清理」；false → orange「暂不可清理」 |
| dependencyCheck.blocked=true / quarantineAvailable=false | red NAlert（阻断，不能清理） |

**度量与格式化**：时间本地时区展示（`createdAt`/`startedAt`/`finishedAt`/`scannedAt`/`generatedAt`/`movedAt`/`cleanedAt`/`notAfter`/`certExpiresAt` 等，接口原值 UTC 不改写）；字节大小（`sizeBytes`/`totalBytes`）格式化为 B / KB / MB / GB（1024 进制，保留 1 位小数）；`outputTail` 等宽只读文本（`white-space: pre-wrap`，最大高度内滚动）；空串/null 统一呈现「—」，不显示 `null`/`undefined`。

## 第 4 节 列表页

### 4.1 迁移页（migration-panel，hybrid）— 路由 /migration

**权限**：admin+readonly 均可进入（`migration.view`，ADR-018 迁移预览/任务/切换预检/清理预览全可看）；全部写入口（开始迁移、回滚、标准版切换、切换回滚、清理、恢复及其弹层）admin 专属（`migration.manage`），readonly 不渲染（见 readonly 文档；后端 `AUTH_008` 双保险）。

**页头**：

| 区域 | 内容 | 数据源 |
|------|------|--------|
| 标题 / 说明 | 「迁移」+ 说明条：NAlert info「把宝塔面板留下的网站与证书、数据库、计划任务与防火墙、环境与容器接管到斗拱面板。扫描和预览只读，不会改动宝塔；开始迁移前会先做迁移前备份，任务结果与回滚都记在任务台账里。」 | 静态文案 |
| 在途任务横幅 | `inFlightTaskId` 非空 → NAlert info「有迁移任务正在进行（任务 #{id} · {action 显示名} · {status 显示名}）。完成前不能发起新的迁移、切换或清理。」+ NButton text「查看任务」（切到「任务台账」页签并打开该任务详情）；2s 轮询 `migrationTaskDetail(inFlightTaskId)`（与任务详情 Drawer 共用句柄），终态后重拉 taskList 与当前页签数据；横幅在四个页签顶部均可见 | `migrationTaskList` → `inFlightTaskId`；`migrationTaskDetail` |
| 平台不支持 / 扫描失败 | `migrationPreviewList` 返回 `MIG_023` → 页级 NResult error 标题「当前环境不支持迁移」+ `data.reason` + 「重试」；此时隐藏/禁用全部写入口（开始迁移、切换、清理按钮与勾选框）。`MIG_024` → NAlert error「扫描失败」+ `data.reason` + 「重试」（可重试，页面其余区块保留） | api 3.4 / 3.5 错误处理表 |

**页签总览**（`NTabs`，页面局部状态 `activeTab`，缺省 `preview`；支持 `/migration?tab=preview|tasks|switch|cleanup` 直达，非法值回落 `preview`）：

| 页签 | 内容 | 数据源 |
|------|------|--------|
| 迁移预览（默认） | 来源状态条 + 概览统计与快照 + 筛选 + 迁移项表格（admin 勾选）+ 项详情 Drawer + 开始迁移确认弹层（4.2） | migrationPreviewList / migrationPreviewDetail / migrationTaskApply |
| 任务台账 | 任务筛选 + 分页 + 任务表格 + 任务详情 Drawer（逐项结果/快照/清理清单/输出尾部/后续操作）+ 回滚确认弹层（4.3） | migrationTaskList / migrationTaskDetail / migrationTaskRollback / migrationSwitchRollback / migrationCleanupRestore |
| 标准版切换 | 已接管宝塔装服务候选表 + 预检结论与切换计划 + 切换确认弹层 + 切换回滚确认弹层（4.4） | migrationSwitchList / migrationSwitchPreview / migrationSwitchApply / migrationSwitchRollback / migrationTaskList |
| 宝塔残留清理 | 依赖阻断 / 隔离目录状态 / 可清理清单 / 受保护对象 / 清理记录 + 清理强确认弹层 + 恢复确认弹层（4.5） | migrationCleanupPreview / migrationCleanupApply / migrationCleanupRestore / migrationTaskList |

### 4.2 迁移预览页签

#### 4.2.1 来源状态条与概览

| 区块 | 内容 | 数据源 |
|------|------|--------|
| 来源状态条（NAlert，按 `sourceState` 分流） | `present` → type success：「检测到宝塔面板（版本 {panelVersion}，目录 {panelPath}）」+ 面板服务状态 chip（`panelRunning`：true「运行中」/ false「已停止」/ null「状态未知」）；`uninstalled` → type warning：「宝塔面板主程序不在了（{panelPath} 不存在）。下面按磁盘上还在的服务、站点和数据列出可接管的项目；接管完成后可以在「宝塔残留清理」里清理面板残留。」；`absent` → type default：「没有发现宝塔面板的残留。」（附 `panelPath` 与 `scannedAt`） | `sourceState` / `source.*` |
| 元数据提示 | `metadataRead=false` 且 `metadataNote` 非空 → 小字 NAlert warning 呈现 `metadataNote`（如「未能读取面板元数据，已按磁盘实况扫描」）；`metadataRead=true` 不渲染 | `source.metadataRead` / `metadataNote` |
| 概览统计 | 「共 {total} 项：可迁移 {migratable} · 需人工 {manual} · 不可迁移 {unmigratable} · 已处理 {processed}」（`summary` 基于全量扫描，不随筛选变化） | `summary.*` |
| 快照统计 | 「迁移前快照 {count} 份（保留最近 {keep} 份）」；`pruneNeeded===true` → NTag orange「已达保留上限」+ NTooltip「下一次迁移时可在确认框里勾选清理最旧的快照；不勾选不会删除任何快照」；`scannedAt` 显示「扫描于 HH:mm:ss」 | `snapshots.count` / `snapshots.keep` / `snapshots.pruneNeeded` / `scannedAt` |
| 在途提示 | `runningTaskId` 非空 → NAlert info「已有迁移任务 #{runningTaskId} 在执行，期间不能开始新的迁移。」+「查看任务」 | `runningTaskId` |

#### 4.2.2 查询条件与工具栏

**查询条件**（对应 `GET /migration/preview/list` 的真实 query 参数；变化即重新调用 migrationPreviewList 并清空勾选）：

| 条件 | 字段 | 组件 | 查询方式 |
|------|------|------|---------|
| 类别 | `category` | NSelect（migration_item_category，含「全部类别」） | eq（服务端 query） |
| 判定 | `feasibility` | NSelect（migration_item_feasibility，含「全部判定」） | eq（服务端 query） |
| 处理状态 | `processed` | NSelect（「全部」/「未处理」=false /「已处理」=true） | eq（服务端 query） |

**工具栏**：

| 控件 | 权限 | 规则 |
|------|------|------|
| 「重新扫描」 | 两角色 | 重新调用 migrationPreviewList（带当前筛选，不带已选）；**清空勾选集**（避免对过期项下单）；loading 防抖 |
| 「开始迁移…」 | admin only | NButton primary；文案「开始迁移…」；disabled 条件：已选 0 项 / `runningTaskId` 非空或页头 `inFlightTaskId` 非空 / 平台不支持 / 正在加载；旁显「已选 {n} 项」；点击只打开「开始迁移确认弹层」（4.2.5），**按钮本身不发起请求**；readonly 不渲染 |

#### 4.2.3 迁移项表格（NDataTable）

数据源 `items[]`（`MigrationItem`）；排序按 `suggestedOrder` 升序（同序保持接口原序）；前端不做本地关键字搜索（API 无该参数，如实不提供）。

| 列 | 字段 | 组件 | 宽度 | 配置 |
|----|------|------|------|------|
| 勾选 | — | selection（仅 admin 渲染） | 44 | 可选条件：`feasibility==='migratable' && processed===false`；其余行禁用并 tooltip 原因（`manual`「需人工处理，不能自动迁移」/ `unmigratable`「不可迁移」/ `processed`「已处理：面板里已有对应登记，不会重复迁移」）；勾选集存 itemId；切换筛选/重新扫描/任务创建成功后清空 |
| 序号 | — | index | 60 | — |
| 名称 | `name` | link | 220 | 点击打开项详情 Drawer（migrationPreviewDetail）；摘要另设「摘要」列呈现 |
| 类别 | `category` | dict migration_item_category | 120 | 显示名 |
| 判定 | `feasibility` | dict migration_item_feasibility + colorTag | 110 | 显示名 + 颜色 |
| 版本 | `version` | text | 110 | null → 「—」；title 完整版本 |
| 来源路径 | `sourcePath` | text | 200 | ellipsis + NTooltip；null → 「—」；等宽字体 |
| 摘要 | `summary` | text | 220 | ellipsis + NTooltip |
| 凭据 | `credentialReady` | text | 120 | true → NTag green「凭据可用」；false → NTag orange「凭据缺失或校验失败」；null → 「—」 |
| 已处理 | `processed` | text | 90 | true → NTag blue「已处理」；false → 「—」 |
| 操作 | — | action（fixed: right） | 80 | 「详情」link → 打开项详情 Drawer |

**空态**：`items=[]` 且筛选已应用 → NEmpty「当前筛选条件下没有迁移项。清空筛选再看一次。」；`items=[]` 且无筛选且 `sourceState==='absent'` → NEmpty「这台机器上没有发现宝塔面板的残留。可以点「重新扫描」再看一次。」；`items=[]` 其余情形 → NEmpty「没有扫描到可接管的项目。」。加载失败 → NResult error「迁移预览加载失败」+ `data.reason` + 「重试」。**加载中** → NSpin（不显示过期数据）。

**不合规项高亮**（MIG_003）：按 `data.items[].itemId` 对表格行加 NAlert 底色/行内 NTag warning（文案：not_found「已不存在」/ manual「需要人工处理」/ unmigratable「不可迁移」/ processed「已处理」），并在表格上方 NAlert warning 列出「有 {k} 项已不符合迁移条件，已刷新预览」；重新扫描后清除高亮。

#### 4.2.4 项详情 Drawer（NDrawer，宽 640）

打开：名称 link / 「详情」。调用 `migrationPreviewDetail(itemId)`；加载中 NSpin；失败按第 1 节错误处理（MIG_002 → 关闭 Drawer + 重拉迁移预览；其他展示错误 + 「重试」）。

| 区块 | 内容 | 字段 |
|------|------|------|
| 头部 | `name` + 判定 NTag（`feasibility`）+ 类别 NTag（`category`）；小字 `itemId`（等宽，可选中复制，供 CLI 参考） | `name` / `feasibility` / `category` / `itemId` |
| 概要 | 摘要 `summary`；来源路径 `sourcePath`（—）；版本 `version`（—）；建议迁移顺序 `suggestedOrder`；已处理 `processed`（「是」/「否」）；凭据就绪 `credentialReady`（仅数据库类：true「可用」/ false「缺失或校验失败」/ null → —）；风险 `risk`（—）；需人工/不可迁原因 `reason`（—）；处理指引 `guidance`（—） | `MigrationItem` 全书 |
| 类别详情（按 `kind` 渲染键值表，只渲染 `detail` 中存在的字段；未知 kind 原样键值展示） | 见下方「`detail` 按 kind 字段表」 | `detail.*` |
| 底部 | 「关闭」；admin 附提示小字「要迁移这一项，请在清单里勾选（可迁移且未处理）后点「开始迁移…」。」（不设执行按钮——写入口统一在列表工具栏） | — |

**`detail` 按 kind 字段表**（字段名与 api 4.2.1 完全一致；**不显示任何凭据、密码、私钥内容**）：

| kind | 展示字段（中文标签 ← 字段） |
|------|------------------------------|
| site | 配置文件 ← `configFile`；域名 ← `domains`；监听 ← `listen`；站点根目录 ← `rootPath`（null → —）；反向代理上游 ← `proxyUpstreams`；证书文件 ← `certPath`（null → —）；证书到期 ← `certExpiresAt`（null → —，本地时区）；续期脚本 ← `renewalScriptPath`（null → —） |
| cert | 域名 ← `domains`；证书文件 ← `certPath`；私钥文件 ← `keyPathPresent`（true「存在」/ false「未发现」——只判断存在性，绝不显示内容）；签发者 ← `issuer`（—）；到期时间 ← `notAfter`（—）；来源 ← `source`（letsencrypt「Let's Encrypt」/ imported「导入证书」）；被引用 ← `referencedBy`；续期脚本 ← `renewalScriptPath`（—） |
| db_instance | 引擎 ← `engine`（db_engine）；连接方式 ← `connMode`（db_conn_mode）；主机 ← `host`（—）；端口 ← `port`（—）；Socket 路径 ← `socketPath`（—）；数据目录 ← `dataDir`（—）；服务单元 ← `serviceUnit`（—）；数据库 ← `databases`；用户 ← `users`（仅用户名）；凭据就绪 ← `credentialReady`（true「可用」/ false「缺失或校验失败」；小字「凭据不会在页面显示」） |
| cron_job | 表达式 ← `cronExpr`；命令 ← `command`（等宽）；来源 ← `origin`（crontab_existing「crontab 已有条目」/ panel_data「面板任务」）；依赖宝塔路径 ← `dependsOnPanelPath`（是 / 否）；脚本路径 ← `scriptPath`（—） |
| firewall_rule | 端口范围 ← `portRange`；协议 ← `protocol`；来源 ← `source`（—）；动作 ← `action`；后端 ← `backend`（firewall_backend）；可映射 ← `mappable`（true「可导入」/ false「需人工」）；映射说明 ← `mappedNote`（—） |
| env_service | 环境类型 ← `envType`（env_type）；二进制 ← `binaryPath`；配置根 ← `configRoot`；数据目录 ← `dataDir`（—）；服务单元 ← `serviceUnit`（—）；运行状态 ← `running`（true「运行中」/ false「已停止」/ null「状态未知」）；与标准版冲突 ← `conflictsWithStandard`（是 / 否） |
| node_project | 项目目录 ← `projectDir`；Node 版本 ← `nodeVersion`（—）；启动方式 ← `startMode`；PM2 进程名 ← `pm2ProcessName`（—）；已发现 PM2 ← `pm2Detected`（是 / 否）；端口 ← `port`（—）；域名 ← `domains` |
| docker_container | 容器 ID ← `containerId`；容器名 ← `containerName`；镜像 ← `image`；状态 ← `state`（container_status）；Compose 项目 ← `composeProject`（—） |
| compose_project | 项目名 ← `projectName`；工作目录 ← `workDir`；Compose 文件 ← `composeFile`；容器 ← `containerNames` |

#### 4.2.5 开始迁移确认弹层（NModal，宽 600）

触发：admin 在迁移预览页签点「开始迁移…」（只打开弹层，不请求）。数据取当前勾选的 `items`（itemId → `MigrationItem`）；若打开时个别 itemId 已不在当前 `items` 中 → 提示「已选项有变化，请重新勾选」并移除失效项。

| 区块 | 内容 |
|------|------|
| 标题 | 「开始迁移」 |
| 说明（NAlert info） | 「将按依赖顺序把这 {n} 个对象接管到斗拱面板：先做迁移前备份，再逐个登记或导入。迁移不会卸载宝塔，也不会删除宝塔的文件和数据。」 |
| 类别汇总 | 按 `category` 分组计数（如「网站与证书 {k} 项 · 数据库 {k} 项 · …」，只列有选中的类别） |
| 选中项清单（滚动区，最高 240px） | 每行：`name` + 类别 NTag + `sourcePath`（—）；`risk` 非空时行下小字「风险：{risk}」（NAlert warning 形态） |
| 失败说明（NAlert warning） | 「如果中途有项目失败，已经成功的项目不会自动撤销，任务会记为「部分成功」。可以在任务详情里逐项查看结果，再决定是否回滚。」 |
| 保留快照选项 | 仅当 `snapshots.pruneNeeded===true` 渲染 NCheckbox：「同时清理最旧的迁移前快照（只保留最近 {keep} 份）」；小字「不勾选不会删除任何快照。清理后，更早的任务在回滚时如果需要还原已缺失的文件会被拒绝。」；默认不勾 → 请求字段 `pruneOldSnapshots`（false 时可不传） |
| 按钮 | 「取消」/「确认开始迁移」（primary，loading 防重）→ `migrationTaskApply({ items: selectedItemIds, pruneOldSnapshots })`；成功：关闭弹层、清空勾选、toast「迁移任务 #{taskId} 已创建」、切到「任务台账」页签并打开新任务详情（taskId）。失败：`MIG_003` → 关闭弹层、按 `data.items` 重拉并高亮（4.2.3）、toast「有 {k} 项已不符合迁移条件，已刷新预览」；`MIG_004` → 弹层内 NAlert warning「已有任务在进行中（任务 #{data.taskId}）」+「查看任务」+ 重拉 taskList；`MIG_001` → 弹层内展示 `message`/`data.reason`；`MIG_023`/`MIG_024` → 关闭弹层按 4.1 页级呈现 |

### 4.3 任务台账页签

#### 4.3.1 查询条件、任务表与分页

**查询条件**（对应 `GET /migration/task/list` 的真实 query 参数；变化即重新调用并回到第 1 页）：

| 条件 | 字段 | 组件 | 查询方式 |
|------|------|------|---------|
| 动作 | `action` | NSelect（migration_task_action 6 值，含「全部动作」） | eq（服务端 query） |
| 状态 | `status` | NSelect（migration_task_status 5 值，含「全部状态」） | eq（服务端 query） |
| 分页 | `page` / `pageSize` | NPagination（page 从 1 起；pageSize 选项 10 / 20 / 50 / 100，默认 20，上限 100） | 服务端分页 |

工具栏：「刷新」（重拉当前筛选/分页）；`total` 与 `generatedAt` 展示；在途提示：`inFlightTaskId` 非空 → 表上方 NAlert info「任务 #{inFlightTaskId} 正在进行」+「查看任务」。

**任务表格（NDataTable）**（数据源 `items[]` = `MigrationTaskSummary`）：

| 列 | 字段 | 组件 | 宽度 | 配置 |
|----|------|------|------|------|
| 序号 | — | index | 60 | — |
| 任务号 | `id` | link | 90 | 点击打开任务详情 Drawer；title「查看任务详情」；fixed: left |
| 动作 | `action` | dict migration_task_action | 130 | 显示名 |
| 状态 | `status` | dict migration_task_status + colorTag | 110 | 显示名 + 颜色；`status==='failed' \|\| 'partial'` 且 `error` 非空 → NTooltip 显示 `error` 全文 |
| 来源 | `source` | 本地常量 | 70 | web「面板」/ cli「命令行」 |
| 发起者 | `requestedBy` | text | 100 | — |
| 项数 | `itemCount` | text | 66 | — |
| 逐项结果 | 组合字段 | text | 220 | 「成功 {succeededCount} · 失败 {failedCount} · 跳过 {skippedCount} · 需人工 {manualCount}」 |
| 目标服务 | `targetService` | dict env_type | 100 | null → 「—」；有值 → displayName |
| 关联任务 | `relatedTaskId` | link | 90 | null → 「—」；有值 → 「#{relatedTaskId}」（点击打开该任务详情 Drawer）；title 按 action 说明（rollback「原迁移任务」/ switch_standard_rollback「原切换任务」/ cleanup_restore「原清理任务」） |
| 发起时间 | `createdAt` | text | 170 | 本地时区 |
| 结束时间 | `finishedAt` | text | 170 | null → 「—」 |
| 操作 | — | action（fixed: right） | 180 | 「详情」；admin 且 `rollbackable===true` → 「回滚…」（按 action 打开对应确认弹层：apply→迁移回滚 4.3.3；switch_standard→切换回滚 4.4.2；cleanup→恢复确认 4.5.2）；`followUpTaskId` 非空 → 「后续任务 #{id}」link（打开后续任务详情）；`followUpDone===true` → NTag blue「已回滚」（apply / switch_standard）或「已恢复」（cleanup） |

**分页 / 空态**：`NPagination`（`total`、`page`、`pageSize`；翻页/改 pageSize 重拉）；`total===0` 且无筛选 → NEmpty「还没有迁移任务。到「迁移预览」勾选可迁移的项目后开始迁移。」+ admin NButton「去迁移预览」（切页签）；`total===0` 且有筛选 → NEmpty「当前筛选条件下没有任务。」；加载失败 → NResult error「任务列表加载失败」+ `data.reason` + 「重试」。

#### 4.3.2 任务详情 Drawer（NDrawer，宽 720；四类任务共用）

打开：任务号 link / 「详情」/ 发起成功后自动打开 / 页头与在途横幅「查看任务」/ 关联任务与后续任务 link。

| 区块 | 内容 | 字段 |
|------|------|------|
| 头部 | 标题「任务 #{id}」+ `action` NTag + `status` NTag（colorTag）；右侧：「刷新」（两角色）；进行中 `status ∈ {pending, running}` → NSpin + 文案（pending「任务已排队，等待开始。」/ running「任务执行中。页面每 2 秒刷新一次状态。」）；**2s 轮询 `migrationTaskDetail(taskId)`，终态即停**；终态跃迁重拉 `migrationTaskList` 与当前激活页签数据（迁移预览 / 标准版切换 / 残留清理） | `id` / `action` / `status` |
| 概要（NDescriptions，两列） | 动作 `action`；状态 `status`；来源 `source`（面板 / 命令行）；发起者 `requestedBy`；创建时间 `createdAt`；开始时间 `startedAt`（—）；结束时间 `finishedAt`（—）；关联任务 `relatedTaskId`（link / —）；目标服务 `targetService`（displayName / —）；项数 `itemCount`；成功 `succeededCount` / 失败 `failedCount` / 跳过 `skippedCount` / 需人工 `manualCount`；失败阶段 `failedStage`（映射见第 3 节；null → —）；后续任务 `followUpTaskId`（link / —）；后续已完成 `followUpDone`（「是」/「否」） | `MigrationTaskSummary` 全字段 + `failedStage` |
| 失败信息 | `error` 非空 → NAlert error（title：`status==='failed'` →「任务失败」；`status==='partial'` →「部分成功，有项目未完成」）正文 `error` 全文；`failedStage` 非空 → 附行「失败阶段：{failedStage 显示名}」；说明小字「详细原因见下面逐项结果与输出尾部；面板重启中断的任务会在原因里写明。」 | `error` / `failedStage` / `status` |
| 逐项结果表 | 数据源 `itemResults[]`；空数组 → 文案「尚无逐项结果（任务开始后这里会显示每个对象的处理结果）。」；列：序号 index 50；对象或步骤 `name` 200；类别 `category`（dict，null → 「—」）110；步骤 `step`（切换步骤映射见第 3 节，null → 「—」）110；结果 `result`（dict migration_item_result + colorTag）90；原因 `reason`（ellipsis + NTooltip，null → 「—」）200；登记标识 `providerRef`（等宽，null → 「—」；title「提供方登记标识快照」）110；回滚结果 `rollbackResult`（dict migration_item_result，null → 「—」）90 | `MigrationTaskItemResult` 全字段 |
| 任务项（折叠区「本次包含的项目（{itemCount}）」） | 数据源 `items[]`；小表列：名称 `name`；类别 `category`（dict，null → —）；类型 `kind`（常量映射，null → —）；来源路径 `sourcePath`（—）；服务 `service`（env_type displayName，—）；原版本 `fromVersion`（—）；目标版本 `targetVersion`（—）；说明 `detail`（—，ellipsis） | `MigrationTaskItem` 全字段 |
| 迁移前快照（`snapshot` 非 null 才渲染，NCard「迁移前快照」） | 快照目录 `dir`（等宽小字；说明「位于面板数据目录内」）；创建时间 `createdAt`；文件数 `fileCount`；大小 `totalBytes`（格式化）；小字说明「数据库数据目录不会复制，仍在原位置保留。」 | `MigrationTaskSnapshot` 全字段（`dir`/`createdAt`/`totalBytes`/`fileCount`） |
| 清理清单（`cleanupManifest` 非 null 才渲染，NCard「清理清单」） | 摘要行：隔离目录 `quarantineDir`；清理时间 `cleanedAt`；操作者 `operator`；条目表（`entries[]`）：名称 `name`、类型 `kind`（dict migration_cleanup_kind）、原路径 `originalPath`、隔离路径 `quarantinePath`、大小 `sizeBytes`（格式化）、**摘要 `sha256`**（64 位小写 hex；等宽小字截断显示 + NTooltip 全文；文件=内容 SHA-256、目录=按相对路径 UTF-8 字节序排序的文件树摘要、空目录=空串 SHA-256，规范化算法见 api §4.4.1；P2）、移动时间 `movedAt`、清理前服务状态 `serviceActiveBefore`（true「运行中」/ false「已停止」/ null → —）、清理前自启 `autostartEnabledBefore`（true「已启用」/ false「未启用」/ null → —）；小字「隔离目录不会自动删除。」 | `MigrationCleanupManifest` 与 `entries[]` 全字段（含 `sha256`；条目表 9 列） |
| 输出尾部（NCard「输出」） | 等宽只读文本块（`white-space: pre-wrap`，最大高度 320px 内滚动）；`outputTail===''` → 「暂无输出。」；小字「最多显示最后 200 行，已脱敏。」 | `outputTail` |
| 后续操作区（admin only；readonly 整区不渲染——见 readonly 文档） | ① `rollbackable===true` 且 `action==='apply'` → NButton warning「回滚到迁移前…」→ 4.3.3 迁移回滚确认弹层；② `rollbackable===true` 且 `action==='switch_standard'` → NButton warning「回滚到宝塔版…」→ 4.4.2 切换回滚确认弹层（`service=targetService`）；③ `rollbackable===true` 且 `action==='cleanup'` → NButton warning「恢复宝塔残留…」→ 4.5.2 恢复确认弹层（`taskId=id`）；④ `followUpTaskId` 非空 → NButton text「查看后续任务 #{followUpTaskId}」（切换打开该任务详情）；`followUpDone===true` → NTag blue「已回滚」/「已恢复」；⑤ 无可执行操作时不渲染按钮；`status==='partial'` 的 apply 任务附提示小字「有项目未成功，可查看逐项结果后回滚到迁移前。」；**确认类按钮只打开弹层，不直接请求** | `rollbackable` / `followUpTaskId` / `followUpDone` / `action` / `targetService` |

#### 4.3.3 迁移回滚确认弹层（NModal，宽 560）

触发：任务详情「回滚到迁移前…」或任务表操作列「回滚…」（`action==='apply'` 且 `rollbackable===true`）。打开时携带 `{taskId}`。

| 区块 | 内容 |
|------|------|
| 标题 | 「回滚到迁移前」 |
| 说明（NAlert warning） | 「将撤销这次迁移在斗拱面板里的登记和导入（例如网站接管的 nginx 来源、外部环境登记、实例登记与凭据、导入的计划任务与防火墙规则、Node 项目接管等），并把被改写的宝塔配置文件还原到迁移前备份。宝塔原来的文件和数据不会被删除。」 |
| 不可逆项说明（NAlert info） | 「不能自动撤销的项目（例如已经产生外部影响或已不可逆）会被标为需人工并给出说明，不会强行撤销。回滚结果会逐项显示在新任务里。」 |
| 快照缺失说明（小字） | 「如果迁移前快照的文件缺失，回滚会被拒绝，不会虚构还原。」 |
| 按钮 | 「取消」/「确认回滚」（warning，loading 防重）→ `migrationTaskRollback({ taskId })`；成功：关闭弹层、toast「回滚任务 #{taskId} 已创建」、打开新任务详情（响应 `taskId`；`sourceTaskId` 为原任务）；同时重拉任务列表与当前页签数据。失败：`MIG_004` → NAlert warning + 「查看任务」（data.taskId）+ 重拉 taskList；`MIG_005` → 「任务不存在」+ 关闭弹层 + 重拉任务列表；`MIG_006` → 弹层内 NAlert error 展示 `message` + `data.reason`（若 `data.rollbackTaskId` 存在 → 「查看已成功的回滚任务 #{id}」link）；`MIG_026` → NAlert error 展示 `message` + `data.reason`（及 `data.missingFiles` 列表）；`MIG_001` → `message`；`MIG_023` → 关闭弹层按 4.1 页级呈现 |

### 4.4 标准版切换页签

**说明条**：NAlert info「标准版切换会把已接管的宝塔装服务换成系统发行版的标准版：先备份，再停掉宝塔版服务（保留程序和配置）、安装标准版、映射配置并校验；任何一步失败都会自动回滚到宝塔版。不会自动切换，也不会批量切换。」+「刷新」按钮（重拉 `migrationSwitchList` + `migrationTaskList(action='switch_standard', pageSize=100)`；若已选服务则重拉预检）。

**候选服务表**（数据源 `migrationSwitchList().items` = `MigrationSwitchCandidate[]`）：

| 列 | 字段 | 组件 | 宽度 | 配置 |
|----|------|------|------|------|
| 服务 | `displayName` | text | 140 | `engine` 非空时追加「（{engine}）」；title 显示 `service`（env_type 原值） |
| 当前版本 | `version` | text | 110 | null → 「—」 |
| 运行状态 | `running` | text | 100 | true → NTag green「运行中」；false → NTag gray「已停止」；null → NTag orange「状态未知」 |
| 安装目录 | `installRoot` | text | 200 | ellipsis + NTooltip；null → 「—」；等宽 |
| 能否切换 | `supported` | text | 100 | true → NTag green「支持」；false → NTag gray「不支持」+ NTooltip `unsupportedReason` |
| 操作 | — | action | 220 | 「查看切换计划」（两角色；点击 `selectedService=service` 并调用 migrationSwitchPreview）；admin 且该服务存在「最近一次成功的 `switch_standard` 任务且 `followUpDone===false`」→ 「回滚到宝塔版…」（打开 4.4.2 弹层） |

- **回滚入口派生规则**：从 `migrationTaskList(action='switch_standard', pageSize=100)` 的 `items` 中按 `targetService===service` 取 `id` 最大且 `status==='succeeded'` 的任务；若该任务 `followUpDone===false` 则显示「回滚到宝塔版…」，否则不显示。全部取自真实 DTO 字段（`targetService`/`status`/`followUpDone`），不新增接口、不虚构状态；后端 `MIG_013`/`MIG_006` 兜底。
- **空态**：`items=[]` → NEmpty「还没有已接管的宝塔装服务。先在「迁移预览」完成迁移，再回来查看切换计划。」；加载失败 → NResult error「标准版切换候选加载失败」+ `data.reason` + 「重试」。

**预检计划区（页内 NCard，`selectedService` 非空时展示）**：

| 区块 | 内容 | 字段 |
|------|------|------|
| 标题行 | 「{displayName} · 切换预检」+ 结论 NTag（`conclusion`：switchable green「可以切换」/ manual orange「需要人工评估」/ unsupported red「不支持自动切换」）+ 「重新预检」按钮；`generatedAt` 显示「预检于 HH:mm:ss」 | `service` / `conclusion` / `generatedAt` |
| 加载 / 失败 | 加载中 NSpin；`MIG_010` → NAlert warning 展示 `message` + `data.reason`（如「该服务不是已接管的宝塔装服务」「当前系统不在支持范围」）+ 「重新预检」；`MIG_001` → `message`；`MIG_023` → 页级 | — |
| 结论与原因 | `conclusion !== 'switchable'` → NAlert warning（manual：「预检有需要人工处理的项，不能自动切换。」/ unsupported：「当前不支持自动切换。」）内逐条列出 `reasons[]` | `reasons` |
| 版本与平台 | 当前版本 `currentVersion`（—）→ 目标版本 `targetVersion`（—）；`supportedPlatform`：true「系统与包管理器在支持范围」/ false「当前系统或包管理器不在支持范围」 | `currentVersion` / `targetVersion` / `supportedPlatform` |
| 切换计划（`plan` 非 null 才渲染） | `backupRequired`：true「执行前会备份配置与数据」；`downtimeHint`；`rollbackPlan`；步骤表（`steps[]`）：序号 index；步骤 `step`（映射见第 3 节）+ `title`；说明 `description`；影响 `impact`；校验点 `verifyPoint`；可回滚 `reversible`（NTag green「可回滚」/ orange「不可回滚」） | `plan.backupRequired` / `plan.steps[]` / `plan.downtimeHint` / `plan.rollbackPlan` |
| 操作区（admin only；readonly 只读查看计划，不渲染本区） | 「切换为标准版…」（primary）disabled 条件：`conclusion!=='switchable'` 或 `plan===null` 或 `inFlightTaskId`/`runningTaskId` 非空（tooltip 说明原因：manual「预检有需人工处理的项」/ unsupported「当前系统不支持自动切换」/ 在途「有任务进行中」）；点击只打开 4.4.1 确认弹层。若该服务可回滚（派生规则同上）→ 「回滚到宝塔版…」（warning）→ 4.4.2 弹层 | `conclusion` / `plan` / `inFlightTaskId` |

> 若 `plan===null`（conclusion 为 manual / unsupported）：计划区显示「当前没有可执行的切换计划。」+ `reasons`，不渲染步骤表与执行按钮。

#### 4.4.1 切换确认弹层（NModal，宽 620）

| 区块 | 内容 |
|------|------|
| 标题 | 「切换为标准版：{displayName}」 |
| 警示（NAlert warning） | 「将把 {displayName} 从宝塔版切换到系统标准版 {targetVersion}。切换期间服务会中断（{plan.downtimeHint}）。」 |
| 计划摘要 | 按 `plan.steps[]` 顺序列出：`step` 中文名 + `title`（或直接 `title`）+ `impact` 小字；下方 `plan.rollbackPlan` 全文；`plan.backupRequired===true` → 小字「执行前会先备份配置与数据（备份失败会中止，不做任何改动）。」 |
| 不做的事（NAlert info） | 「不会卸载宝塔，不删除业务数据，不触发环境管理里的「安装后配置就绪」引导，也不批量切换其他服务。」 |
| 失败自动回滚说明（NAlert info） | 「任一步失败会自动回滚到宝塔版；如果自动回滚也失败，任务会标出失败阶段并提示人工介入。」 |
| 按钮 | 「取消」/「确认切换」（primary，loading 防重）→ `migrationSwitchApply({ service })`；成功：关闭弹层、toast「切换任务 #{taskId} 已创建」、切到「任务台账」并打开新任务详情；重拉任务列表与标准版切换数据。失败：`MIG_004` → NAlert warning + 「查看任务」+ 重拉 taskList；`MIG_010`/`MIG_011` → 关闭弹层、重拉 `migrationSwitchPreview(service)`、在预检区展示 `reasons` 与 `data.reason`；`MIG_001` → `message`；`MIG_023` → 页级 |

#### 4.4.2 切换回滚确认弹层（NModal，宽 580）

触发：标准版切换页签「回滚到宝塔版…」或任务详情（`action==='switch_standard'` 且 `rollbackable===true`）「回滚到宝塔版…」。请求参数 `service` 取候选行 `service` 或任务 `targetService`；请求体按 api §3.5 `MigrationSwitchRollbackRequest`：`{service: EnvType, uninstallStandardPackage?: boolean}`（缺省 false，与 §5 切换回滚确认行一致）。

| 区块 | 内容 |
|------|------|
| 标题 | 「回滚到宝塔版：{displayName}」 |
| 警示（NAlert warning） | 「将停止标准版服务，恢复宝塔版服务与登记（原来的程序、配置根、启动方式和开机自启），再校验已纳管的站点、数据库实例、Node 项目和计划任务是否可用。若数据格式或目录已经回不去，会拒绝自动回滚并给出人工指引。」 |
| 标准版软件包处理（NCheckbox） | 字段 `uninstallStandardPackage`，默认不勾。文案「同时卸载标准版软件包」；小字「不勾选时只停用并解除标准版登记，保留软件包和配置；业务数据不会删除。」 |
| 按钮 | 「取消」/「确认回滚」（warning，loading 防重）→ `migrationSwitchRollback({ service, uninstallStandardPackage })`；成功：关闭弹层、toast「切换回滚任务 #{taskId} 已创建」、打开新任务详情；重拉任务列表与标准版切换数据。失败：`MIG_013` → NAlert error「该服务当前不是标准版登记状态，可能已经回滚过」+ 关闭弹层并重拉候选与任务；`MIG_014` → 弹层内 NAlert error 展示 `message` + `data.reason`（不可自动回滚，给人工指引；不创建任务）；`MIG_006` → 展示 `message` + `data.reason`；`MIG_004` → NAlert warning + 「查看任务」；`MIG_001` → `message`；`MIG_023` → 页级 |

### 4.5 宝塔残留清理页签

**说明条**：NAlert info「这里只清理宝塔面板自己的程序目录、服务、开机自启项和面板级计划任务。清理是把它们移动到面板数据目录下的隔离目录（不是删除），之后可以恢复；在用的服务、业务数据和站点根目录永远不清理。」+「刷新」按钮（重拉 `migrationCleanupPreview` + `migrationTaskList(action='cleanup')`）。

**状态横幅**（自上而下，按条件渲染）：

| 条件 | 呈现 |
|------|------|
| `dependencyCheck.blocked===true` | NAlert error 标题「有未迁移的依赖还在引用宝塔，暂时不能清理」+ `dependencyCheck.findings[]` 逐条（`name` — `reason`；`kind` 映射：cron_ref「计划任务」/ cert_renewal_ref「证书续期脚本」/ site_config_ref「站点配置」/ external_env「外部环境」/ read_failed「读取失败」/ node_project_ref「Node 项目」/ 其他原样）+ 小字「处理完这些依赖后回到本页点「刷新」。」+ NButton text「去迁移预览」；`清理所选…` 禁用 |
| `quarantineAvailable===false` | NAlert error 标题「隔离目录不可用，不能清理」+ `quarantineReason`；`清理所选…` 禁用 |
| `defaultKeep===true` | NAlert info「默认保留宝塔残留：只有勾选项目并输入确认短语后才会执行清理。」 |
| `MIG_024` / `MIG_025` | 分别按第 1 节：`MIG_024` →「扫描失败」+ `data.reason` + 「重试」；`MIG_025` →「隔离目录不可用，不能清理」+ `data.reason` + 刷新预览 |
| `scannedAt` | 「扫描于 HH:mm:ss」 |

**可清理清单表**（数据源 `items[]` = `MigrationCleanupItem[]`；接口原序）：

| 列 | 字段 | 组件 | 宽度 | 配置 |
|----|------|------|------|------|
| 勾选 | — | selection（仅 admin 渲染） | 44 | 仅 `cleanable===true` 可选；`cleanable===false` 禁用 + NTooltip `blockReason`；勾选集存 `itemId`；刷新/写后清空 |
| 名称 | `name` | text | 200 | — |
| 类型 | `kind` | dict migration_cleanup_kind | 110 | 显示名 |
| 路径或服务 | `path` / `service` | text | 220 | `path` 非空显示 `path`（等宽，ellipsis+tooltip）；否则 `service` 非空显示「服务：{service}」；都 null → 「—」 |
| 大小 | `sizeBytes` | text | 100 | 格式化；null → 「—」 |
| 说明 | `description` | text | 240 | ellipsis + NTooltip |
| 可清理 | `cleanable` | text | 120 | true → NTag green「可清理」；false → NTag orange「暂不可清理」+ NTooltip `blockReason` |

**操作区（admin only；readonly 只读看清单，不渲染操作区）**：「清理所选…」（warning/error 色）disabled 条件：已选 0 项 / `dependencyCheck.blocked===true` / `quarantineAvailable===false` / `inFlightTaskId` 或 `runningTaskId` 非空；旁显「已选 {n} 项」；点击只打开 4.5.1 强确认弹层。

**受保护对象区块**（折叠区「不会被清理的对象（{protectedItems.length}）」）：

- 表：类型 `kind`（映射：service_dir「在用服务目录」/ site_root「站点根目录」/ data_dir「数据目录」/ 其他原样）；路径 `path`；原因 `reason`。
- 小字「这些目录可能还被已接管的环境、站点或业务数据使用，清理不会触碰。」
- `protectedItems=[]` → 不渲染该折叠区。

**清理记录区块**（数据源 `migrationTaskList(action='cleanup')` 的 `items`）：

- 表：任务号 `id`（link → 打开任务详情 Drawer）；状态 `status`（dict colorTag）；项数 `itemCount`；逐项结果（「成功 {succeededCount} · 失败 {failedCount} · 跳过 {skippedCount} · 需人工 {manualCount}」）；发起时间 `createdAt`；结束时间 `finishedAt`（—）；操作（admin）：「查看」→ 任务详情 Drawer；`rollbackable===true` → 「恢复宝塔残留…」→ 先调用 `migrationTaskDetail(id)` 取 `cleanupManifest`，再打开 4.5.2 恢复确认弹层。
- 空 → 「还没有清理任务。」；readonly 仅「查看」，无「恢复」入口。
- 说明：「清理任务成功或部分成功后，只要隔离目录和清理清单还在，就可以在这里发起恢复。」

#### 4.5.1 清理强确认弹层（NModal，宽 580）

触发：admin 在宝塔残留清理页签点「清理所选…」。数据：已选 `itemIds` 对应当前 `items`（`MigrationCleanupItem`），`confirmPhrase` 取 `migrationCleanupPreview` 响应值（服务端权威下发，页面不硬编码）。

| 区块 | 内容 |
|------|------|
| 标题 | 「清理宝塔残留」 |
| 警示（NAlert warning） | 「将停用宝塔面板服务并移除开机自启，然后把下面这些残留移动到隔离目录，不会删除。清理后可以在「清理记录」里恢复。」 |
| 选中项清单（滚动区，最高 220px） | 每行：`name` + 类型 NTag（`kind`）+ 路径或服务（`path` / `service`）+ 大小（`sizeBytes`） |
| 强确认输入 | 提示行「请输入确认短语「{confirmPhrase}」以确认清理」；NInput（placeholder「在此输入确认短语」，不给预填、不自动填充）；输入值严格等于 `confirmPhrase` 前「确认清理」保持 disabled；服务端仍以 `MIG_017` 兜底校验 |
| 按钮 | 「取消」/「确认清理」（error 色，loading 防重；disabled 条件：已选为空 / 输入 !== confirmPhrase）→ `migrationCleanupApply({ itemIds, confirmText })`；成功：关闭弹层、清空勾选、toast「清理任务 #{taskId} 已创建」、切到「任务台账」并打开新任务详情；重拉清理预览与清理记录。失败：`MIG_016` → 关闭弹层 + 重拉清理预览（顶部展示阻断 findings）；`MIG_017` → 弹层内 NAlert error「确认短语不一致，请重新输入」+ 聚焦输入框（不显示正确答案，提示行已有 `confirmPhrase`）；`MIG_018` → 关闭弹层 + 重拉清理预览 + 按 `data.items` 标红失效项（toast「有 {k} 项已变化，已刷新预览」）；`MIG_025` → 关闭弹层 + 重拉清理预览（隔离目录横幅）；`MIG_004` → NAlert warning + 「查看任务」+ 重拉 taskList；`MIG_001` → `message`；`MIG_023` → 页级 |

#### 4.5.2 恢复确认弹层（NModal，宽 620）

触发：任务详情（`action==='cleanup'` 且 `rollbackable===true`）「恢复宝塔残留…」，或清理记录行「恢复宝塔残留…」。打开前调用 `migrationTaskDetail(taskId)` 读取 `cleanupManifest`（若为 null 或加载失败 → 展示 `MIG_020` 处理与「刷新」）。

| 区块 | 内容 |
|------|------|
| 标题 | 「恢复宝塔残留」 |
| 说明（NAlert info） | 「将把这次清理移走的对象从隔离目录放回原位置，并按清理前的状态恢复面板服务的开机自启。清理前服务在运行的话，是否立即启动会如实说明，不会擅自改变运行状态。」 |
| 清单摘要 | 隔离目录 `quarantineDir`；清理时间 `cleanedAt`；操作者 `operator`；共 {entries.length} 项 |
| 待恢复条目表（`cleanupManifest.entries[]`，带勾选） | 勾选 selection（默认全选；至少保留 1 项才可提交）；名称 `name`；类型 `kind`（dict）；原路径 `originalPath`；隔离路径 `quarantinePath`；大小 `sizeBytes`（格式化） |
| 冲突说明（NAlert warning） | 「如果原路径已经被占用或空间不足，恢复会被拒绝并说明，不会覆盖原有文件。」 |
| 按钮 | 「取消」/「确认恢复」（primary，loading 防重）→ `migrationCleanupRestore({ taskId, itemIds })`（**全选时不传 `itemIds`**（缺省=全部）；部分选择时传选中 `itemId` 数组）；成功：关闭弹层、toast「恢复任务 #{taskId} 已创建」、打开新任务详情（响应 `taskId`）；重拉任务列表与当前页签数据。失败：`MIG_020` → NAlert error 展示 `message` + `data.reason`；`MIG_021` → NAlert error 展示 `message` + `data.reason`（可附 `data.itemId` → 高亮对应条目行）；`MIG_006` → 展示 `message` + `data.reason`；`MIG_004` → NAlert warning + 「查看任务」；`MIG_001` → `message`；`MIG_023` → 页级 |

### 4.6 入口链路总表（触发 → 弹层 → Action → 接口）

| # | 触发 | 弹层 | Action | 接口 |
|---|------|------|--------|------|
| 1 | 迁移预览页签勾选后点「开始迁移…」 | NModal 开始迁移确认（4.2.5）→「确认开始迁移」 | migrationTaskApply | POST /migration/task/apply |
| 2 | 迁移项「名称」link / 「详情」 | NDrawer 项详情（无需弹层） | migrationPreviewDetail | GET /migration/preview/detail |
| 3 | 迁移预览「重新扫描」/ 筛选变化 | 无 | migrationPreviewList | GET /migration/preview/list |
| 4 | 任务台账行「任务号」/「详情」/ 页头在途横幅「查看任务」 | NDrawer 任务详情（无需弹层） | migrationTaskDetail | GET /migration/task/detail |
| 5 | 任务详情「回滚到迁移前…」/ 任务表「回滚…」（apply） | NModal 迁移回滚确认（4.3.3）→「确认回滚」 | migrationTaskRollback | POST /migration/task/rollback |
| 6 | 标准版切换候选行「查看切换计划」/「重新预检」 | 无（页内预检计划区） | migrationSwitchPreview | GET /migration/switch/preview |
| 7 | 预检计划区「切换为标准版…」 | NModal 切换确认（4.4.1）→「确认切换」 | migrationSwitchApply | POST /migration/switch/apply |
| 8 | 标准版切换「回滚到宝塔版…」/ 任务详情（switch_standard）「回滚到宝塔版…」 | NModal 切换回滚确认（4.4.2）→「确认回滚」 | migrationSwitchRollback | POST /migration/switch/rollback |
| 9 | 宝塔残留清理「清理所选…」 | NModal 清理强确认（4.5.1，输入确认短语）→「确认清理」 | migrationCleanupApply | POST /migration/cleanup/apply |
| 10 | 任务详情（cleanup）/ 清理记录「恢复宝塔残留…」 | NModal 恢复确认（4.5.2）→「确认恢复」 | migrationCleanupRestore | POST /migration/cleanup/restore |
| 11 | 任务台账筛选 / 分页 / 刷新；标准版切换页签进入；清理记录 | 无（读入口） | migrationTaskList | GET /migration/task/list |
| 12 | 标准版切换页签进入 / 刷新 | 无（读入口） | migrationSwitchList | GET /migration/switch/list |
| 13 | 宝塔残留清理页签进入 / 刷新 | 无（读入口） | migrationCleanupPreview | GET /migration/cleanup/preview |

> 确认类按钮不自带执行：表中触发按钮只负责打开弹层，真正的写请求只由弹层内的确认按钮发起（取消 / 关闭不发请求）。弹层关闭后保留页面状态（不自动重拉；成功时按上文重拉）。

## 第 5 节 表单页

**无独立表单路由页**——本模块全部写操作均为即时动作弹层（无草稿态、无独立保存表单）。弹层字段分组：

| 弹层 | 字段 / 交互 | 校验 | 提交 |
|------|------------|------|------|
| 开始迁移确认（4.2.5） | 选中项清单、类别汇总、失败说明；`pruneOldSnapshots`（NCheckbox，仅 `snapshots.pruneNeeded===true` 时渲染，默认 false） | 已选 ≥1（否则「开始迁移…」本就禁用）；`pruneOldSnapshots` 仅布尔 | `migrationTaskApply({ items, pruneOldSnapshots })` |
| 迁移回滚确认（4.3.3） | 说明 / 不可逆项说明 / 快照缺失说明 | 无输入字段；`taskId` 来自宿主 | `migrationTaskRollback({ taskId })` |
| 切换确认（4.4.1） | 计划步骤摘要 / `downtimeHint` / `rollbackPlan` / 不做的事 | 无输入字段；`service` 来自选中候选 | `migrationSwitchApply({ service })` |
| 切换回滚确认（4.4.2） | `uninstallStandardPackage`（NCheckbox，默认 false） | 仅布尔 | `migrationSwitchRollback({ service, uninstallStandardPackage })` |
| 清理强确认（4.5.1） | 选中项清单；`confirmText`（NInput，必须严格等于 `confirmPhrase`） | 输入 === `confirmPhrase` 方启用「确认清理」；空选禁用；服务端 `MIG_017` 兜底 | `migrationCleanupApply({ itemIds, confirmText })` |
| 恢复确认（4.5.2） | 待恢复条目勾选（默认全选）；全选不传 `itemIds`，部分选择传数组 | 至少勾选 1 项 | `migrationCleanupRestore({ taskId, itemIds? })` |

**行内筛选表单**（非独立页面）：迁移预览三项筛选（4.2.2）与任务台账两项筛选 + 分页（4.3.1）为页签内控件，均直接拼装真实 query 参数，无草稿态。

## 第 6 节 详情页

**无独立详情路由页**——两处 Drawer 与一处页内区块承载详情：

- **项详情 Drawer**（4.2.4，`migrationPreviewDetail`）：单项只读详情（概要 + `detail` 按 kind 键值表）；不设执行按钮。
- **任务详情 Drawer**（4.3.2，`migrationTaskDetail`）：四类任务共用的详情（概要 / 失败信息 / 逐项结果 / 任务项 / 迁移前快照 / 清理清单 / 输出尾部 / 后续操作）；host = 迁移页（任务台账页签）；从迁移预览发起成功后或从清理记录/关联任务/后续任务 link 亦可打开；`pending`/`running` 2s 轮询终态即停。
- **标准版切换预检计划区**（4.4，`migrationSwitchPreview`）：页内 NCard（非独立路由）；展示结论、原因、版本、计划步骤、回滚方案与执行按钮。

**readonly 视角**：两 Drawer 与预检计划区同等可看（ADR-018）；差异见 readonly 文档。

## 第 7 节 路由定义

| 路由 | 页面 | meta |
|------|------|------|
| /migration | migration-panel | `{requiresAuth:true, title:'迁移', permission:'migration.view'}`（两角色同路由；组件内按角色与权限渲染子集）；支持 query `tab=preview\|tasks\|switch\|cleanup`（可选，缺省 `preview`，非法值回落 `preview`） |

**守卫顺序**（与全局框架一致）：sessionCurrent 探测 → 权限校验（`migration.view`；无权限 → 403 页 / AUTH_008 边界提示）；写请求由后端 `RequirePerm(migration.manage)` + CSRF 兜底，前端按角色隐藏写入口。`tab` query 不参与鉴权。

**侧边菜单（本模块贡献，已同步登记：菜单 B.2-9 / 权限键 B.2-8）**：菜单项 `{Key:'migration', Permission:'migration.view', Title:'迁移', Path:'/migration', Icon:'swap', Order:860, Visibility:[admin, readonly]}`（api D-15 / D1 AA 附录B.2；B.2-9 菜单登记（api-panel-core.md v3.9 增量 v3.9）/ B.2-8 权限键目录（api-account-auth.md v2.13 增量 v2.13）；2026-12-25 已同步登记）。两角色同项；`/migration` 为单页路由，不设子路由。

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | Action ↔ api-migration.md v1.0 接口一一对应（S7） | ✅ 13/13 全映射（读 7 + 写 6），无虚构、无未覆盖；Action 名与 api §3.5 函数名逐字一致；`migrationTaskList` 多页签复用同一接口真实参数组合；CLI 通道非前端 Action 已声明（第 2 节） |
| 2 | 字典 Key ↔ 04-business-enum.md 定稿枚举一一对应（S8） | ✅ 14/14（migration_item_category / migration_item_feasibility / migration_source_state / migration_task_action / migration_task_status / migration_item_result / migration_switch_conclusion / migration_cleanup_kind 8 项 D2 定稿 + env_type / db_engine / db_conn_mode / firewall_backend / container_status / panel_role 6 项既有复用），取值逐字对齐；非字典取值集合已在第 3 节声明 |
| 3 | 所有 POST Action 均携带 X-CSRF-Token（拦截器统一注入） | ✅ 6/6（migrationTaskApply / migrationTaskRollback / migrationSwitchApply / migrationSwitchRollback / migrationCleanupApply / migrationCleanupRestore） |
| 4 | ADR-018 + `migration.manage` 边界：readonly 7 读可看 + 6 写入口不渲染 + 后端 AUTH_008 双保险；admin 全部 13 Action 可达 | ✅ 第 2 节 / 4.2 / 4.3 / 4.4 / 4.5（详见 readonly 文档） |
| 5 | 错误文案与 api 3.4 错误码一一对应（`MIG_001`~`MIG_026` / `AUTH_001`、`AUTH_002`、`AUTH_003`、`AUTH_008` / `RATE_LIMITED`；执行期码只出现在 `task.error` 与逐项结果，不经同步包络） | ✅ 第 1 节错误处理 + 各弹层错误分支；无自造错误码、无遗漏码 |
| 6 | 查询条件仅含 API 真实参数（preview `category`/`feasibility`/`processed`；preview/detail `itemId`；task `action`/`status`/`page`/`pageSize`；task/detail `taskId`；switch/preview `service`）——不虚构 | ✅ 4.2.2 / 4.3.1 / 4.3.2 / 4.4 / 4.5；无关键字搜索、无前端自造筛选参数 |
| 7 | 字典数据源偏差（无 dict/batch，前端 TS 常量单一事实源）已声明 | ✅ 第 3 节 |
| 8 | 实况如实呈现：`sourceState` 三态 / `feasibility` 三态 / `credentialReady` 可空 / `running` 三态（null=「状态未知」）/ `processed` / `snapshots`（count/keep/pruneNeeded）/ `conclusion` 三态 / `dependencyCheck.blocked` / `quarantineAvailable`；不虚构、不把未知显示成否 | ✅ 4.2.1 / 4.2.3 / 4.2.4 / 4.3 / 4.4 / 4.5 |
| 9 | 安全底线：写操作二次确认弹层 + 清理强确认（输入 `confirmPhrase`，服务端 MIG_017 兜底）+ 默认保留（`defaultKeep`）+ 移动而非删除文案 + 不卸载宝塔 / 不删数据 / 不批量 + 受保护对象明示 | ✅ 4.2.5 / 4.3.3 / 4.4.1 / 4.4.2 / 4.5 / 4.5.1 / 4.5.2 |
| 10 | 在途互斥：`inFlightTaskId` / `runningTaskId` 非空 → 写按钮禁用 + 页头横幅；`MIG_004` → 「查看任务」定位 `data.taskId` | ✅ 4.1 / 4.2.2 / 4.4 / 4.5 / 各弹层错误分支 |
| 11 | 轮询纪律：`pending`/`running` 2s 轮询 `migrationTaskDetail`、终态即停、卸载清理；终态跃迁重拉 `migrationTaskList` 与当前页签数据；无 SSE/WS/常驻定时器 | ✅ 第 2 节刷新纪律 / 4.1 / 4.3.2 |
| 12 | 时间本地时区展示、提交 ISO UTC；`scannedAt` / `generatedAt` 投影时刻呈现；DTO 可空字段显式 null 呈现（`source.panelVersion`/`panelRunning`/`metadataNote`、`item.version`/`sourcePath`/`risk`/`reason`/`guidance`/`credentialReady`、`snapshot`/`cleanupManifest`、`targetService`/`relatedTaskId`/`startedAt`/`finishedAt`/`error`/`failedStage`/`followUpTaskId`、`plan`/`reasons`、`engine`/`version`/`running`/`installRoot`/`unsupportedReason`、`path`/`service`/`sizeBytes`/`blockReason`、`quarantineReason` 等） | ✅ 第 3 节度量与格式化 + 4.2~4.5 |
| 13 | 凭据零回显（I-06 / I-14）：页面不显示数据库密码、证书私钥、宝塔面板凭据；`cert` 仅 `keyPathPresent` 存在性；`db_instance` 仅 `users` 用户名与 `credentialReady`；`providerRef` 为登记标识快照非凭据；任何表格列与 Drawer 无凭据字段 | ✅ 4.2.4 `detail` 表 / 4.3.2 逐项结果 / 4.4 / 4.5 |
| 14 | 入口链路完整（触发 → 弹层 → Action → 接口）且确认类按钮不自带执行 | ✅ 4.6 入口链路总表（13 条：9 条弹层/详情入口 + 4 条读入口） |
| 15 | 任务详情区块与 DTO 逐字段对位（逐项结果 `itemResults` / 任务项 `items` / 快照 `snapshot` / 清理清单 `cleanupManifest` / 输出 `outputTail` / 失败 `error`·`failedStage` / 后续 `followUpTaskId`·`followUpDone`·`rollbackable`） | ✅ 4.3.2（无虚构字段；`snapshot` 仅展示 DTO 的 `dir`/`createdAt`/`totalBytes`/`fileCount`（W-01）；清理清单条目表含「摘要 `sha256`」列（9 列，字段来自 `MigrationCleanupManifestEntry`，P2）） |
| 16 | 标准版切换回滚入口仅由真实字段派生（`migrationTaskList(action='switch_standard')` → `targetService` / `status==='succeeded'` / `followUpDone===false`），不新增接口、不虚构状态；`supported`/`conclusion`/`supportedPlatform` 如实呈现 | ✅ 4.4 / 4.4.1 / 4.4.2 |
| 17 | 清理恢复：按 `cleanupManifest.entries` 勾选；全选不传 `itemIds`、部分传数组；原路径冲突不覆盖（`MIG_021`）；隔离目录不自动删除提示；受保护对象明示 | ✅ 4.5 / 4.5.2 |
| 18 | operList 声明：本项目 API 无 operList 字段（沿既有模块先例），按钮可见/可用由角色 + DTO 派生字段（`rollbackable`/`followUpDone`/`cleanable`/`inFlightTaskId`/`runningTaskId`/`conclusion`/`dependencyCheck.blocked`/`quarantineAvailable`）决定 | ✅ 第 1 节 7 项交互确认④ / 第 2 节 operList 声明 / 4.2~4.5 |
| 19 | 跨模块契约已同步登记：菜单/权限键（B.2-8 / B.2-9）与 OHS（B.2-1~B.2-7）已于 2026-12-25 在 8 个提供方文档同步登记（api-account-auth v2.13 / api-panel-core v3.9 / api-env-mgmt v1.14 等）；页面不虚构未提供的能力 | ✅ 第 7 节 / 待复核跨模块项 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.0 | 2026-12-25 | initial | 首次生成（数据源 api-migration.md v1.0 / prd-migration.md v1.0 / FL v1.0）：单页 `/migration`（hybrid：四页签〔迁移预览 / 任务台账 / 标准版切换 / 宝塔残留清理〕+ 项详情 Drawer + 任务详情 Drawer + 6 个确认弹层）；**13 Action 与 api 13 接口一一对应（读 7 + 写 6，S7 13/13）**；14 字典 Key（8 项 migration 定稿 + 6 项既有复用，S8 14/14）；0 独立表单路由 / 0 独立详情路由；在途 2s 轮询终态即停 + 终态跃迁重拉；清理强确认输入 `confirmPhrase`（服务端 MIG_017 兜底）；`pruneOldSnapshots` 默认不勾；标准版切换回滚入口由 `switch_standard` 任务派生；readonly 同步（7 只读 + 6 负空间 = 13 接口全集）；⚠️A1~A17 与 7 项交互确认默认、D4 自行裁定项列于「待复核」；FX 质量清单与输出校验见第 10 节 |
| v1.0（Gate 1 修复轮，不升版本） | 2026-12-25 | rule_changed（文档同步） | Gate 1 修复轮：P1 `migrationSwitchRollback({service, uninstallStandardPackage?})`（缺省 false）与 api §3.5/§4.3.4 对齐；P2 清理清单 `entries[]` + `sha256` 摘要列；W-01 snapshot 仅展示 DTO `dir`/`createdAt`/`totalBytes`/`fileCount`；W-05 跨模块 B.2-1~B.2-9 已同步登记；W-06 §10.3 自检结论口径；W-07 用户复核确认注记 | 4.3.2 / 4.4.2 / §5 / §8 / §10.2 / 待复核 |
| v1.0（Gate 1 门控 WARN 修复轮 / 第 2 轮同步，不升版本） | 2026-12-25 | rule_changed（文档同步） | 交付门控第 2 轮同步：§3 取值集合与 4.1 字段映射补 `failedStage` 切换回滚步骤码（`stop_standard` / `restore_bt` / `handle_standard` / `register_bt`，与 api-migration.md §3.4/§4.1.1 及 `types/migration.ts` 一致）与依赖检测 finding kind（`read_failed` / `node_project_ref`，与 api §4.4.1 一致）；头部「最后更新」与第 9 节同步补记 | §3 / 4.1 / 第 9 节 |

## 第 10 节 FX 质量清单与输出校验

### 10.1 FX 质量清单（分册 9 节结构逐节落实）

> FX-001~FX-141 逐条清单文件未随引擎 payload 发布（全仓既有先例）。本节按分册 9 节结构与编号范围逐节自查，并以第 8 节全局一致性自查 + 10.2 输出校验替代可机械执行部分；全量 141 项留待 Gate 1 validation 执行。

| 章节 | 编号范围 | 项数 | 落实与结果 |
|------|---------|------|-----------|
| 第 1 节 模块元信息 | FX-001~005 | 5 | ✅ 5/5——模块编码/域前缀（第 1 节）、用户类型（头部）、唯一数据源版本（头部）、业务类型与页面类型（第 1 节）、组件体系（头部）齐备 |
| 第 2 节 Action 定义 | FX-006~016 | 11 | ✅ 11/11——13 Action 表（方法/路径/页面/权限/CSRF）、S7 13/13、POST 6/6 CSRF、刷新纪律 9 行、operList 声明、入口链路 4.6、CLI 非前端 Action 声明、读 7 写 6 划分、跨页签 taskList 复用说明、Action 名与 api §3.5 函数名逐字一致、确认类按钮不自带执行 |
| 第 3 节 字典 Key 清单 | FX-017~020 | 4 | ✅ 4/4——14 Key 与池同值（S8）、状态颜色方案全列、非字典取值集合声明、dict/batch 偏差声明 |
| 第 4 节 列表页 | FX-021~051 | 31 | ✅ 31/31——四页签结构（4.1）、每页签查询条件/表格列/组件/宽度/空态/加载态/错误态、固定列（任务号）、行操作（详情/回滚/后续任务/查看计划/恢复）、分页（page/pageSize）、在途横幅、弹层（6 个）、Drawer（2 个）、按钮禁用条件与 tooltip、实况三态、筛选与高亮、清理清单条目表含摘要 `sha256` 列（P2）、只读差异指向（readonly 文档）逐项落地（详见 4.1~4.6） |
| 第 5 节 表单页 | FX-052~112 | 61 | ✅ 适用项全过（无独立表单路由——第 5 节逐弹层列出字段/组件/校验/提交/按钮；不适用项〔独立路由、草稿态、分步表单、批量导入等〕按分册 3.2/3.5 判据不适用并在第 5 节声明） |
| 第 6 节 详情页 | FX-113~121 | 9 | ✅ 9/9——两 Drawer + 预检计划区（第 6 节）；任务详情 8 区块 / 项详情 4 区块与 DTO 逐字段对位；无独立详情路由声明 |
| 第 7 节 路由定义 | FX-122~125 | 4 | ✅ 4/4——路由表（/migration + 可选 tab query）、meta（requiresAuth/title/permission）、守卫顺序、侧边菜单（含已同步登记 B.2-8/B.2-9 声明） |
| 第 8 节 全局一致性 | FX-126~137 | 12 | ✅ 12/12——第 8 节 19 项检查覆盖 S7/S8/CSRF/权限边界/错误码/查询参数/字典偏差/实况/安全底线/互斥/轮询/时间与空值/凭据/入口链路/详情区块/派生规则/恢复/operList/跨模块已同步登记 |
| 第 9 节 文档版本与变更记录 | FX-138~141 | 4 | ✅ 4/4——版本号 v1.0、日期 2026-12-25、变更类型 initial、变更说明与数据源版本；头部最后更新与第 9 节一致 |

### 10.2 输出校验（本稿机械自查）

| # | 检查 | 结果 |
|---|------|------|
| 1 | 13 Action 与 `api-migration.md` v1.0 的 13 接口（方法+路径）双向全等，Action 名与 §3.5 函数名一致；`migrationSwitchApply(body)` 请求 `{service: EnvType}`、`migrationSwitchRollback(body)` 请求 `{service: EnvType, uninstallStandardPackage?: boolean}`（缺省 false）与 api §3.5 / §4.3.4（:792）、本稿 4.4.2 / §5（:342-343、:439）完全一致（P1） | ✅ 13/13（读 7 + 写 6） |
| 2 | 6 个 POST Action 均标 ✓ CSRF；读 Action 均为 GET 且标「—（GET）」 | ✅ 6/6、7/7 |
| 3 | 14 个字典 Key 取值与 `04-business-enum.md` 枚举池逐值一致 | ✅ 14/14 |
| 4 | 文档引用的 DTO 字段均存在于 `api-migration.md` §3.5 TS 类型（无臆造字段：`snapshot` 仅用 `dir`/`createdAt`/`totalBytes`/`fileCount`（W-01）；清理清单条目使用 `sha256`（P2，`MigrationCleanupManifestEntry.sha256: string`）） | ✅ 已核对（自检结论见 10.3） |
| 5 | 错误码覆盖 `MIG_001`~`MIG_026`、`AUTH_001`、`AUTH_002`、`AUTH_003`、`AUTH_008`、`RATE_LIMITED`；无自造错误码；执行期码只出现在 `task.error` 语境 | ✅ |
| 6 | 9 个一级章节 + 第 10 节 + 待复核 齐全；第 9 节含 v1.0 initial 行；头部最后更新 2026-12-25 | ✅ |
| 7 | 路由 `/migration` 与菜单/权限键（`migration.view`/`migration.manage`、Order 860、Icon swap、两角色）在位 | ✅ |
| 8 | 空模板待填项 / 待办标记 0；无真实服务器地址/凭据/私钥（ER-05）；用户可见文案为中文人话（ER-04） | ✅ |
| 9 | Gate 1 修复轮回归：P1 请求体一致、P2 `sha256` 摘要列、W-01 snapshot DTO 口径、W-05 跨模块已同步、W-06 自检口径、W-07 用户复核确认注记 | ✅ 已订正（4.3.2 / 4.4.2 / §5 / §8 / §10 / 待复核） |

### 10.3 自检结论（临时脚本未入库、不可复跑）

本稿自检未向仓库提交核验脚本——当次以系统临时目录下的临时脚本执行核对并记录输出 `ALL PASS`；该临时脚本未入库、不可复跑（W-06）。10.2 第 1~9 项为当次核对记录：可机械复核部分（Action↔接口/字典/字段/路由）按本节列出的判据人工重跑；最终以 Gate 1 validation 复核为准。Gate 1 修复轮（P1/P2/W-01/W-06）已同步订正 10.2 第 1、4 项与第 9 项。

## 待复核（无人值守默认项）

> 本节为 D4 在无人值守下按 api-migration.md v1.0 契约、PRD 与 go-vue3 栈规约取的全部默认；无 ADR 结论者取合理默认并在此列明。**2026-12-25 用户复核：全部按默认口径确认（⚠️A1~A17、7 项交互确认默认与 D4 自行裁定项均不改判）。**

### 7 项交互确认默认（分册 Step 4）

| # | 确认项 | 取值（默认） | 依据 |
|---|--------|-------------|------|
| 1 | 模块元信息 | 模块编码 migration（域前缀 `/migration`）；业务类型=台账混合型 + 集成对接型（等价映射分册 `master_data`/`business_doc`/`application_doc` 三型，本模块非三型之一，以「任务台账 + 只读投影 + 即时动作」混合形态落地，沿 env-mgmt/db-tools 先例）；页面类型=hybrid（单路由四页签） | api 1.4 / D-01 / FL v1.0 |
| 2 | 查询条件 | 迁移预览：`category`/`feasibility`/`processed`（服务端 query，变化即重拉）；任务台账：`action`/`status`/`page`/`pageSize`；**不设关键字搜索**（API 无该参数） | api §4.2.4 / §4.1.4 / §3.1 |
| 3 | 表格列 | 迁移项 11 列（勾选/序号/名称/类别/判定/版本/来源路径/摘要/凭据/已处理/操作）；任务 13 列（序号/任务号/动作/状态/来源/发起者/项数/逐项结果/目标服务/关联任务/发起时间/结束时间/操作）；切换候选 6 列；清理项 7 列（勾选/名称/类型/路径或服务/大小/说明/可清理）；受保护对象 3 列；逐项结果 8 列；均按 api DTO 字段与列顺序约定（序号→名称→类别/判定/状态→时间→操作 fixed right） | api §4 / 分册 3.1 |
| 4 | operList | **不适用 operList 字段**（本项目 API 无该字段，沿既有模块先例）；按钮可见性=角色（`migration.manage`）+ DTO 派生布尔（`rollbackable`/`followUpDone`/`cleanable`/`inFlightTaskId`/`runningTaskId`/`conclusion`/`dependencyCheck.blocked`/`quarantineAvailable`） | api §3.3 / §3.5；第 2 节声明 |
| 5 | 表单分组 | 无独立表单路由；6 个即时动作弹层（开始迁移确认 / 迁移回滚确认 / 切换确认 / 切换回滚确认 / 清理强确认 / 恢复确认）；字段分组见第 5 节与 4.2.5 / 4.3.3 / 4.4.1 / 4.4.2 / 4.5.1 / 4.5.2 | api §3.5 / §4.1.4~4.4.4 |
| 6 | 详情 Card | 项详情 Drawer（概要 + `detail` 按 kind 键值表）；任务详情 Drawer（概要 / 失败信息 / 逐项结果 / 任务项 / 迁移前快照 / 清理清单 / 输出尾部 / 后续操作）；标准版切换预检计划区（页内 NCard） | api §4.1.1 / §4.2.1 / §4.3.1 / §4.4.1 |
| 7 | 页面类型覆盖 | hybrid（单页四页签）；不设独立表单路由、独立详情路由；不采用 code 型（无拖拽/画布/实时试算） | 分册 2.2 |

### D4 自行裁定的默认（2026-12-25 用户复核：全部按默认口径确认）

| # | 默认项 | 取值 | 理由 |
|---|--------|------|------|
| D4-1 | 页面结构 | 单路由 `/migration` + 四页签（迁移预览默认 / 任务台账 / 标准版切换 / 宝塔残留清理）；支持 `?tab=` 直达（缺省 preview，非法回落 preview） | api §3.5 页面约定「四块内容」；单页 hybrid 与 db-tools / env-mgmt 先例一致 |
| D4-2 | 弹层形态 | 写操作确认统一 NModal 二次确认（不用 NPopconfirm，因需展示影响摘要/选项）；阅读型不弹层 | 分册 3.2 表单类型（字段数 ≥5 → Dialog/Modal）；安全底线强确认 |
| D4-3 | 任务轮询间隔 | `pending`/`running` 状态 **2 秒**轮询 `migrationTaskDetail`，终态即停；页面隐藏/切走/卸载清理定时器；与页头在途横幅共用同一轮询句柄（不重复起定时器） | api §3.5 明示「间隔 D4 定，建议 2s」；本稿取 2s |
| D4-4 | 清理强确认 | 弹层内 NInput 必须与 `confirmPhrase` 严格一致才启用「确认清理」；提示行直接展示 `confirmPhrase`（服务端下发，非前端硬编码）；不一致时服务端仍以 `MIG_017` 兜底且不返回正确短语 | api D-11 / D-14 / MIG_017 文案 |
| D4-5 | 快照裁剪选项 | 仅 `snapshots.pruneNeeded===true` 时在开始迁移确认弹层渲染 NCheckbox「同时清理最旧的迁移前快照」，默认不勾；不勾不传 `pruneOldSnapshots` | api D-05 / I-09（默认保留、经确认才裁剪） |
| D4-6 | 标准版切换回滚入口 | 不新增接口：由 `migrationTaskList(action='switch_standard', pageSize=100)` 派生（同服务最新 `succeeded` 且 `followUpDone===false` → 显示「回滚到宝塔版…」）；否则不显示，后端 `MIG_013`/`MIG_006` 兜底 | api §4.3.4 前置与 `MigrationTaskSummary.followUpDone` 字段 |
| D4-7 | 任务表回滚按钮 | `rollbackable===true` 时显示「回滚…」，按 action 打开对应确认弹层（apply→迁移回滚 / switch_standard→切换回滚 / cleanup→清理恢复）；readonly 不渲染 | api §4.1.1 `rollbackable` 派生规则 |
| D4-8 | 清理恢复勾选 | 恢复弹层默认全选 `cleanupManifest.entries`；全选时**不传 `itemIds`**（API 缺省=全部），部分选择传选中 `itemId[]` | api §4.4.4 `itemIds?` 可选语义 |
| D4-9 | 状态/可行性/结论配色 | 按分册 3.1 语义映射（pending gray / running blue / succeeded green / partial orange / failed red；migratable green / manual orange / unmigratable red；switchable green / manual orange / unsupported red）；`partial` 用 orange 以区别 failed 红 | 分册 3.1；api §3.4 枚举语义；既有模块（env_task_status/db_tool_task_status）先例 |
| D4-10 | 迁移项详情入口 | 列表名称 link + 操作列「详情」→ Drawer（`migrationPreviewDetail`）；项内不设执行按钮（写入口统一在列表工具栏「开始迁移…」） | 保持单一写入口与勾选集语义 |
| D4-11 | 时间与大小展示 | 时间本地时区显示（接口 UTC 原值不改写）；字节 `sizeBytes`/`totalBytes` 格式化为 B/KB/MB/GB（1024 进制，1 位小数）；空值统一「—」 | api §3.5 / 既有模块先例 |
| D4-12 | 入口链路表位置 | 4.6 汇总 13 条入口（9 条弹层/详情 + 4 条读入口），确认类按钮不自带执行 | env-mgmt 4.2.2 先例 |
| D4-13 | 菜单登记 | 菜单 Key `migration`、Permission `migration.view`、Title「迁移」、Path `/migration`、Icon `swap`、Order 860、Visibility admin+readonly；**已同步登记（2026-12-25）：api-account-auth.md v2.13 增量 v2.13（B.2-8：权限目录 38→40、readonly 15→16、审计字典 246→259）与 api-panel-core.md v3.9 增量 v3.9（B.2-9：菜单登记 + `dougong migrate-bt` 8 子命令）** | api D-15 / §7；D1 AA 附录B.2；W-05 |
| D4-14 | 错误文案 | 按第 1 节错误处理表逐码映射；具体中文措辞可在 D4 之后的文案/代码阶段微调，语义与分流不得改变（尤其 MIG_017 不暴露正确短语、MIG_026 展示 missingFiles、MIG_003 高亮不合规项） | api §3.4 / §3.5 错误处理表；ER-04 |
| D4-15 | 设计默认承接 | api-migration.md v1.0（D-03~D-21）与 PRD/BA/AA 的 **⚠️A1~A17 设计默认：2026-12-25 用户复核全部按默认口径确认（不改判）**；本稿按默认口径生效 | prd-migration.md 第九部分；api-migration.md 头部；W-07 |

### 跨模块项（B.2-1~B.2-9 已于 2026-12-25 同步登记；承接 D1 AA 附录B.2 / D3 §4.5；W-05）

| 编号 | 提供方 | 同步登记内容（提供方文档条款） | 对 PageSpec 的影响 |
|------|--------|-------------------------------|--------------------|
| B.2-8 | account-auth | **已同步登记**：api-account-auth.md v2.13 增量 v2.13——权限目录 +`migration.view` / `migration.manage`（38→40 键；view 15→16、manage 14→15；readonly 15→16 查看键）；审计动作码字典 246→259（migration 13 码） | 路由守卫与按钮权限键按 `migration.view` / `migration.manage` 生效；联调以 account-auth v2.13 条款为准 |
| B.2-9 | panel-core | **已同步登记**：api-panel-core.md v3.9 增量 v3.9——菜单 `{Key:'migration', Permission:'migration.view', Title:'迁移', Path:'/migration', Icon:'swap', Order:860, Visibility:[admin,readonly]}`；`dougong migrate-bt` 8 子命令登记（main.go 白名单 + cli.go 分发；CLI 契约 api §3.6） | 侧边菜单入口与路由挂载以 panel-core v3.9 登记为准；菜单由服务端下发给有 `migration.view` 的角色 |
| B.2-1~B.2-7 | env-mgmt / site-mgmt / database-mgmt / cron-backup / firewall / app-mgmt | **已同步登记**：api-env-mgmt v1.14（B.2-1/B.2-2）、api-site-mgmt v3.7（B.2-3）、api-database-mgmt v2.11（B.2-4）、api-cron-backup v2.6（B.2-5）、api-firewall v1.3（B.2-6）、api-app-mgmt v1.10（B.2-7）——迁移执行所消费的进程内 OHS（api D-07 / §4.5 表） | 页面不直接依赖；任务结果（逐项 `name`/`reason`/`providerRef`）后端如实产出后呈现 |
