# PageSpec · 计划任务与备份（cron-backup） · 管理员（admin）

| 属性 | 值 |
|------|-----|
| 版本 | v1.5 |
| 状态 | 稳定 |
| 最后更新 | 2026-12-21（**v1.5 B5 文档同步**：S3 兼容目标表单补登——目标类型三值（local/rsync/s3）、S3 字段组（endpoint/bucket/region/accessKey/secret）、编辑回填与留空不改密钥语义、详情只读回显格式；数据源 api v2.5）；2026-12-21（**Gate 1 订正，不升版本**：W-08④ 第 8 节检查 9「CB_001~009」订正为 CB_001~015（v1.4 已含还原族六码）；ADR-035 设计默认经用户 2026-12-21 确认，S3 代际轮转缺陷修复归 B1 代码阶段〔契约不变、界面无变化，见 api-cron-backup.md 4.2.6〕）；2026-12-20（v1.4 v0.8.1 B1 增量——备份自动还原：执行详情 Drawer〔success 且可还原〕新增「还原此备份」入口 → 还原向导（预览 → 选源 → 输入执行记录编号确认 → 异步受理）；备份页新增「还原记录」Tab（筛选 / 列表 / 还原详情 Drawer：逐源结果、恢复前快照、回退与删除快照）；Action +6（restorePreview / restoreExecute / restoreList / restoreDetail / restoreRollback / restoreSnapshotDelete）；字典 +restore_run_status / restore_item_status；数据源 api-cron-backup.md v2.4，ADR-035 设计默认待复核）；2026-12-19（v1.3 v0.8.0 重发增量——PostgreSQL 备份源：数据库行实例下拉可备份引擎 +postgres（限 TCP 方式；socket 禁用并说明）；库 NSelect PostgreSQL 走 /db/database/list；未选库=整实例逐库备份；db_engine 字典引用 +postgres；第 9 节 +v1.3；数据源 api-cron-backup.md v2.3）；2026-12-15（v1.2：计划任务表达式下列出人话；新建/编辑可按时间选择生成五段式。备份任务调度框不变）；2026-12-21（**Gate 1 订正，不升版本，B5 文档同步**：I-07 第 2 节 S7 句接口表指针 api v2.4→v2.5（接口数不变）；9 节变更记录 +Gate 1 订正行） |
| 用户类型 | admin（readonly 视角为本文档子集，差异见 ../readonly/cron-backup/cron-backup.md） |
| 唯一数据源 | 02-detailed/api/api-cron-backup.md v2.5 |
| 组件体系 | Vue 3 + Naive UI（NTabs/NDataTable/NSelect/NInput/NButton/NTag/NPopconfirm/NModal/NAlert/NEmpty/NDrawer/NForm/NFormItem/NInputNumber/NCollapse/NSwitch/NCheckbox/NDescriptions/NSteps；栈 profile 为 go-vue3〔**2026-11-30 订正**：原写「无激活栈 profile，不使用 vue3-engine 栈 Scm\* 组件」，与 profile 已激活 go-vue3 的现状不符〕，该栈规范未定义 Scm\* 组件体系，组件选型为 Naive UI） |
| 确认方式 | headless run：7 项交互确认依据 D3 契约（api-cron-backup.md D-01~D-27 + I-01~I-16）+ ADR-018 + ADR-035 + FL v1.1 推导，标注于各节 |

## 第 1 节 模块元信息

| 项 | 值 | 确认依据 |
|----|-----|---------|
| 模块编码 | cron-backup（域前缀 /cron） | api 3.1 |
| 业务类型 | **混合型（诚实标注）**：备份=业务单据（backup_run 状态机 running→success/failure，ADR-016）+ 备份任务=主数据（配置单据；启用/停用为布尔标记非状态机）+ 计划任务=工具类通道（crontab 投影无聚合根）+ **还原记录=业务流程类（v1.4：restore_run 状态机 running→success/partial/failure，回退为新记录而非状态回退，ADR-035）——四线并存一模块** | api 1.4/4.1~4.4；domain-model.md cron-backup 域 |
| 页面类型 | **hybrid ×2**（两页均有 Tab 切换 → 分册 2.2 触发 hybrid，layout: 'tab'；**v1.4**：备份页由双 Tab 扩为三 Tab〔+还原记录〕，页面类型判定不变；还原向导与还原详情为 Drawer 形态，不建独立路由；无左树右表/拖拽/实时试算，不触发 code） | 分册 2.2；FL 2.1（cron 线）与 2.1（备份线）两菜单组各自同页承载 |
| UI 框架 | Naive UI（NTabs/NDataTable/NDrawer/NModal/NForm/NInputNumber/NCollapse/NSwitch 等） | 栈版本表 |
| 状态管理 | Pinia：cronStore（jobItems/systemEntries/logTailText/backupJobItems/backupJobDetail/backupJobDetailLoading/runItems/runTotal/listParams/inFlight×12/triggerModal/runDrawer/backupFormDrawer 态；**v1.4 还原态**：restoreItems / restoreTotal / restoreListParams / restoreDetail / restoreDetailLoading / restoreWizard{open, step, preview, selectedSourceIds, confirmInput} / restoreRollbackModal{open, confirmInput} / inFlight +6）；枚举常量 store（与 account-auth/firewall 等共用 enums.ts） | 栈版本表 |
| 错误处理 | 统一拦截器按 api 3.4 code 分流：AUTH_001/002→跳登录（全局拦截器）、AUTH_003→CSRF 失败提示（全局）、AUTH_008→「权限不足：只读角色禁止计划任务与备份变更操作」（全局边界拒绝，正常 UI 无入口不触发）、CB_001→当前 Dialog/Drawer 内对应字段错误提示（R-14；含本地目录路径非法/host 非法/库名非法；**v1.1：含备份源含不可备份实例——message.error 逐项呈现服务端 message，如「Redis 实例不支持作为备份源」**）、CB_002→表达式字段错误（data.errors[] 段位级，第 5.1 节校验预览承载）、CB_003→warning「该任务已不存在（可能已在面板外修改）」+ 自动重拉 jobList（api D-01 实况投影）、CB_004→warning「备份任务不存在」+ 重拉 backupJobList（**v1.1：编辑抽屉读取详情遇 CB_004 时同时关闭抽屉**）、CB_005→Drawer 任务名字段错误「名称已存在」（I-06）、CB_006→warning「该任务已有备份正在执行，请稍后再试」（I-01 手动侧；执行互斥）、CB_007→warning「执行记录不存在」+ 重拉 backupRunList（轮转清理后记录消失的自然结果，api D-09）、CB_008→warning「仅成功的执行记录可下载产物」（I-04）、CB_009→warning「产物文件已缺失（可能在目标位置被删除），执行记录保留为历史事实」（**v1.4**：还原预览中作为阻断项 blockers 呈现，不另弹）、**v1.4 还原**：CB_010→warning「还原记录不存在」+ 关闭还原详情 Drawer + 重拉 restoreList、CB_011→warning「仅成功的执行记录可还原，且备份产物须在本机目录或对象存储（rsync 远程目标不回读）」（入口不渲染时的兜底）、CB_012→确认输入框字段错误「输入的编号与要还原的执行记录编号不一致」（回退场景为「与要回退的还原记录编号不一致」）、CB_013→warning「已有还原正在进行，请等待其结束后再试」、CB_014→warning「恢复前快照已不可用，无法回退」（回退入口不渲染时的兜底）、CB_015→预览阻断项逐条呈现 +「开始还原」禁用；提交时实况变化返回的 CB_015 → message.warning + 重拉预览 | api 3.4 + D-01/D-09/I-01~I-06；v1.4 D-21~D-27 / I-13~I-16 |

## 第 2 节 Action 定义（与 API 一一对应）

| Action | 方法 | 路径 | 页面 | 权限 | CSRF |
|--------|------|------|------|------|------|
| jobList | GET | /cron/job/list | cron·Tab 计划任务（含系统预置位分区） | admin+readonly | —（GET） |
| jobCreate | POST | /cron/job/create | cron·新建/编辑任务 Dialog | admin | ✓ |
| jobUpdate | POST | /cron/job/update | cron·新建/编辑任务 Dialog（编辑态） | admin | ✓ |
| jobDelete | POST | /cron/job/delete | cron·Tab 计划任务·操作列 | admin | ✓ |
| jobValidate | POST | /cron/job/validate | cron·任务 Dialog 表达式字段 + backup·任务 Drawer 调度字段（两处内嵌消费，机制型） | admin | ✓ |
| jobTrigger | POST | /cron/job/trigger | cron·Tab 计划任务·操作列（手动触发） | admin | ✓ |
| logTail | GET | /cron/log/tail | cron·Tab 执行日志 | admin+readonly | —（GET） |
| backupJobList | GET | /cron/backup-job/list | backup·Tab 备份任务 | admin+readonly | —（GET） |
| backupJobDetail | GET | /cron/backup-job/detail | backup·新建/编辑任务 Drawer（编辑态打开时回填） | admin+readonly | —（GET；v1.1） |
| backupJobCreate | POST | /cron/backup-job/create | backup·新建/编辑任务 Drawer | admin | ✓ |
| backupJobUpdate | POST | /cron/backup-job/update | backup·新建/编辑任务 Drawer（编辑态） | admin | ✓ |
| backupJobDelete | POST | /cron/backup-job/delete | backup·Tab 备份任务·操作列 | admin | ✓ |
| backupJobEnable | POST | /cron/backup-job/enable | backup·Tab 备份任务·状态列开关（开启） | admin | ✓（v1.1） |
| backupJobDisable | POST | /cron/backup-job/disable | backup·Tab 备份任务·状态列开关（关闭，经 NPopconfirm 确认） | admin | ✓（v1.1） |
| backupJobRun | POST | /cron/backup-job/run | backup·Tab 备份任务·操作列（立即备份，异步返回 runId） | admin | ✓ |
| backupRunList | GET | /cron/backup-run/list | backup·Tab 备份历史 | admin+readonly | —（GET） |
| backupRunDetail | GET | /cron/backup-run/detail | backup·执行详情 Drawer | admin+readonly | —（GET） |
| backupRunDownload | GET | /cron/backup-run/download | backup·执行详情 Drawer·files 行（admin） | admin | —（GET 流式） |
| restorePreview（v1.4） | GET | /cron/backup-restore/preview | backup·执行详情 Drawer「还原此备份」→ 还原向导 step 1（打开即拉取） | admin | —（GET） |
| restoreExecute（v1.4） | POST | /cron/backup-restore/execute | backup·还原向导 step 2「开始还原」 | admin | ✓ |
| restoreList（v1.4） | GET | /cron/backup-restore/list | backup·Tab 还原记录 | admin+readonly | —（GET） |
| restoreDetail（v1.4） | GET | /cron/backup-restore/detail | backup·还原详情 Drawer | admin+readonly | —（GET） |
| restoreRollback（v1.4） | POST | /cron/backup-restore/rollback | backup·还原详情 Drawer·恢复前快照 Card「回退到还原前」 | admin | ✓ |
| restoreSnapshotDelete（v1.4） | POST | /cron/backup-restore/snapshot-delete | backup·还原详情 Drawer·恢复前快照 Card「删除快照」 | admin | ✓ |

> S7 一致性：24 Action 与 api-cron-backup.md v2.5 的 24 接口一一对应（一接口一 Action，无未覆盖接口、无虚构接口；v1.0 15 个 + v1.1 3 个：backupJobDetail / backupJobEnable / backupJobDisable；**v1.4 6 个**：restore 六接口）。CSRF Token 由全局拦截器统一注入 `X-CSRF-Token`（account-auth R-02 机制）；download 为 GET 流式（浏览器原生下载，无 CSRF 面，api 3.1）。

**刷新纪律**（确认项 2/7 交叉；api D-11 读时派生与 D-13/D-16 调度语义的前端落法）：

| 触发 | 行为 |
|------|------|
| 进入页面 | 当前 Tab 清单按需拉取（首次切 Tab 亦然，Tab 懒加载）；无 status 先行接口（两页均无引导态判定，与 firewall daemon 探测不同构）；**Gate 1 W-05 订正：原「cron 与备份服务必然可用」的假设不成立——主机未安装 crontab 时 GET /cron/job/list 返回空列表（HTTP 200 / code 0），页面按空态呈现「root crontab 无任务」，不设引导态、不报错（api-cron-backup.md 4.3.4 / 3.4）** |
| 点击「刷新」 | 重拉当前 Tab 数据（loading 防抖） |
| jobCreate/jobUpdate/jobDelete 成功 | 重拉 jobList（crontab 实况已变） |
| jobTrigger 完成 | 不重拉 jobList（代执行不改 crontab）；结果经触发 Modal 呈现（第 5.2 节） |
| backupJobCreate/Update/Delete 成功 | 重拉 backupJobList（含 nextFireAt/lastRun 派生刷新） |
| **编辑抽屉打开（v1.1）** | 先拉 backupJobDetail（抽屉骨架/表单 loading，防止用清单概要回填）；CB_004 → warning + 关闭抽屉 + 重拉 backupJobList（任务已被删除，如实反馈） |
| **backupJobEnable/Disable 成功（v1.1）** | message「已启用」/「已停用」+ 重拉 backupJobList（启用状态列、下次执行时间随之刷新；开关按钮在请求期间 loading、禁用重复点击） |
| backupJobRun 成功 | message「已开始备份（执行记录 #runId）」+ 自动切换到备份历史 Tab 重拉 backupRunList + 新记录行浅蓝高亮 10s |
| backupRunDelete 类操作 | 无（历史记录仅由轮转清理，无用户删除动作，api FR-15 机制型） |
| **还原向导打开与提交（v1.4）** | 打开即 restorePreview `{runId}`（向导骨架 loading，无副作用）；restorable=false → 阻断项全量列出（一次看全）+「开始还原」禁用；提醒项以 NAlert warning 呈现、可继续；step 2 提交 restoreExecute 成功 → message「已开始还原（还原记录 #restoreRunId）」+ 关闭向导 + 自动切到「还原记录」Tab 重拉 restoreList + 新行浅蓝高亮 10s；CB_012 → 确认输入框字段错误（向导不关闭）；CB_013 / CB_015 → message.warning + 重拉 restorePreview（实况可能已变，api 预检结论不缓存） |
| **还原详情 Drawer 轮询（v1.4）** | Drawer 打开且 status=running → 每 5s 轮询 restoreDetail，转终态即停并刷新一次 restoreList；`document.hidden` 暂停、关闭即停（与执行详情 Drawer 同纪律）；running 时逐源行按 status 呈现 pending / running（loading）/ 终态 |
| **restoreRollback 成功（v1.4）** | message「已开始回退（还原记录 #restoreRunId）」+ 关闭回退确认框 + 重拉 restoreList 与当前 restoreDetail（新记录 rollbackOf 指向本记录，以原记录全部可用快照为来源一次执行——无逐源选择） |
| **restoreSnapshotDelete 成功（v1.4）** | message「已删除恢复前快照（{removed} 个）」+ 重拉 restoreDetail（快照状态转 deleted、回退入口随之消失）；removed=0 → message「没有可删除的快照」 |
| **执行详情 Drawer 轮询**（api D-07 留 D4 定的节奏） | Drawer 打开且当前 run status=running → **每 5s 轮询 backupRunDetail**，转终态即停并刷新一次 backupRunList；Drawer 关闭立即停（无残留定时器） |
| 备份历史列表 running 态 | 不自动轮询（列表刷新=手动+操作驱动；进行中结论经 Drawer 轮询承载，克制原则与 firewall「无自动轮询」同口径） |
| `document.hidden` | 页面隐藏暂停 Drawer 轮询定时器，恢复可见且条件仍满足则恢复 |
| 页面卸载 | 清理 Dialog/Drawer/inFlight/轮询定时器 |

## 第 3 节 字典 Key 清单

| Key | 取值（=01-solution/04-business-enum.md 定稿） | 用途 |
|-----|--------------------------------------------|------|
| cron_source | panel / existing | 计划任务来源列 dict + colorTag（任务 Dialog 不入表单——来源由标记注释判定，api D-02） |
| backup_source_type | site_dir / database | 备份任务源构成列 Tag + Drawer 源清单动态行类型选择 |
| backup_target_type | local / rsync / s3（枚举池 v1.33 回填 s3） | 目标类型列 Tag + Drawer 目标类型单选（**v1.5：三值 local / rsync / s3**，条件显隐目标字段组——S3 字段组见 5.3）；**v1.4**：还原来源限 local / s3（rsync 目标不回读，api I-15） |
| backup_trigger | cron / manual | 历史列表触发方式列 dict（筛选下拉同源） |
| backup_run_status | running / success / failure | 历史/详情状态列 dict + colorTag（筛选下拉同源）；详情 Drawer 轮询判定依据；**v1.4**：success 且 detail.restorable=true 时执行详情出现「还原此备份」入口 |
| restore_run_status（v1.4） | running / success / partial / failure | 还原记录列表 / 详情状态列 dict + colorTag（筛选下拉同源）；还原详情 Drawer 轮询判定依据；partial=部分源成功 |
| restore_item_status（v1.4） | pending / running / success / failure / skipped | 还原详情逐源结果 Tag（pending=未开始 / running=进行中 / skipped=受理后因阻断未执行 / failure 含「恢复前快照创建失败」情形） |
| db_engine（v1.1 引用，database-mgmt 定稿；**v1.3 +postgres**） | mysql / mariadb / redis / mongodb / postgres | 备份源 Tag 引擎前缀（MySQL/MariaDB/MongoDB/PostgreSQL 显示名取 db_engine 字典 label；redis 值仅用于存量/悬空场景如实呈现，新选不可选——api D-18；postgres 可选〔限 TCP 连接方式〕——api D-18/D-20）；详情 sources 同源 |
| panel_role | admin / readonly | 菜单可见性判定（authStore 复用） |

局部常量（非枚举池条目，前端 TS 常量；v1.1）：任务启用状态取值 `enabled: true\|false`（api 布尔字段，非枚举）——文案 已启用 / 已停用；MongoDB 整实例项 ref 约定「{实例名}·*」。**v1.4 局部常量**：还原记录「方式」由 rollbackOf 派生（null=手动还原 / 非空=快照回退，非枚举）；恢复前快照状态 snapshot.state 取值 available / deleted / expired（api 字段取值约定，非枚举池条目）——文案 可用 / 已删除 / 已过期；预览阻断项 blockers[].code ∈ {CB_009, CB_013, CB_015}、提醒项 warnings[].code ∈ {backup_running, db_connections_active, long_running}（api 4.4.4）。

**数据源规范偏差声明**（同 account-auth/firewall/docker-mgmt 先例）：不实现 `POST /{domain}/dict/batch`（分册 3.6）——枚举全部固定值，字典由前端 TS 常量提供（enums.ts 单一事实源，共用同一文件）。此偏差为设计决策，待 Gate 1 复核。

**状态颜色方案**（分册状态颜色语义映射）：

| 值 | 颜色 | 语义依据 |
|----|------|---------|
| run status=running | blue | 进行中（分册「进行中/审批中」蓝；附 loading 图标） |
| run status=success | green | 已完成/成功 |
| run status=failure | red | 已驳回/拒绝语义映射为执行失败 |
| cron_source=panel | blue | 面板创建（活跃管理态） |
| cron_source=existing | gray | 系统既有（接管存量，中性） |
| backup_target_type=local | green | 本地目标（就近稳定） |
| backup_target_type=rsync | blue | 远程目标（传输态语义，中性蓝） |
| backup_target_type=s3（v1.4 回填） | info | 对象存储目标（远端，中性） |
| restore_run_status=running（v1.4） | blue | 还原进行中（附 loading 图标） |
| restore_run_status=success（v1.4） | green | 全部源还原成功 |
| restore_run_status=partial（v1.4） | warning（橙） | 部分源成功——警示但不等同失败（已还原的源不回滚，原因逐源可查） |
| restore_run_status=failure（v1.4） | red | 无一源成功 / 面板重启中断 |
| restore_item_status=pending / skipped（v1.4） | gray | 未开始 / 未执行（中性，非异常） |
| restore_item_status=running（v1.4） | blue | 该源还原进行中（附 loading） |
| restore_item_status=success / failure（v1.4） | green / red | 逐源结果 |
| trigger=cron | gray | 定时触发（系统常态） |
| trigger=manual | blue | 手动触发（即时动作态） |
| enabled=true（v1.1） | green（已启用） | 参与定时调度 |
| enabled=false（v1.1） | gray（已停用） | 不参与调度、仍可立即备份（非异常态，不用红色） |

## 第 4 节 列表页

### 4.1 计划任务页（/cron，hybrid · Tab：计划任务 / 执行日志）

**权限**：admin 全功能；readonly 为子集（无新建/编辑/删除/触发入口，见 readonly 文档）。

#### 4.1.1 Tab 1 工具条（确认项 2）

| 控件 | 组件 | 说明 |
|------|------|------|
| 新建任务 | NButton（primary） | 打开新建任务 Dialog（第 5.1 节） |
| 刷新 | NButton（loading 防抖） | 重拉 jobList |

无筛选参数（api job/list 无 query，crontab 行序如实呈现，api D-02）；表格上方灰字「共 N 条任务 · 面板外修改自动反映」。

#### 4.1.2 Tab 1 表格列（root crontab 任务，NDataTable，确认项 3）

| 列 | 类型 | 宽度 | 说明 |
|----|------|------|------|
| 序号 | index | 60 | — |
| 表达式 | text（等宽）+ 人话 | 220 | items[].expr 原值等宽；其下灰字 items[].description（api D-19）。空串不占行。只读视角同样显示 |
| 命令 | text（等宽，ellipsis+tooltip） | 320 | items[].command 原值（完整内容悬停可见） |
| 备注 | text | 160 | items[].remark；null → 「—」灰字（无备注注释行，api D-02） |
| 来源 | dict(cron_source) + colorTag | 100 | 第 3 节颜色方案 |
| 操作 | action | 200 fixed:right | 见 4.1.3（readonly 整列不渲染） |

无分页（全量返回）、无排序控件（文件行序即序，api D-02）；空结果 → NEmpty「root crontab 无任务」（**主机未安装 crontab 时同走本空态**——服务端返回空列表而非错误，api 4.3.4 Gate 1 W-05）；加载中 → 骨架。

#### 4.1.3 Tab 1 操作列（operList，确认项 4）

| 按钮 | 可见性条件 | 二次确认 | 依据 |
|------|-----------|---------|------|
| 编辑 | 恒显（全部任务行，含 existing——面板可编辑系统既有任务，保留来源） | —（Dialog 内校验预览即防误） | FL S-51-02；api D-02 |
| 手动触发 | 恒显 | NPopconfirm「由面板立即代为执行一次？最长等待 120 秒。」→ 触发 Modal（5.2） | FL S-51-06；api D-05 |
| 删除 | 恒显 | NPopconfirm「确认从 root crontab 删除该任务？同步移除面板标记注释。」 | FL S-51-03 |

**在途互斥**（确认项 5 交叉）：行级 inFlight——手动触发期间该行三按钮禁用+触发按钮 loading（代执行最长 120s 同步等待，api D-05）；编辑/删除提交期间按钮 loading 防重复。

#### 4.1.4 Tab 1 系统预置位分区（只读，api 4.3.1 systemEntries）

表格下方 NCollapse「系统预置任务（只读）」默认折叠，展开后两组只读呈现（**不提供任何写操作**，D1 口径-1）：

| 组 | 呈现 |
|----|------|
| /etc/cron.d/ 文件 | 每文件一子块：文件名（等宽标题）+ 条目表（表达式/命令 两列，api D-02 文件粒度）。表达式列同样在原值下显示 entries[].description（空串不显示） |
| cron.hourly/daily/weekly/monthly 目录 | 每目录一行：目录名 + 脚本文件名清单（等宽灰字串） |

分区标题右侧灰字「系统预置位仅展示，不提供写操作」。

#### 4.1.5 Tab 2 执行日志（logTail）

工具条：行数 NSelect（档位 [50,100,200,500,1000]，默认 200，api D-04）+ 刷新按钮。主体：等宽字体滚动文本区（text/plain 原文呈现，api 4.3.4）；上方灰字「来源：系统 cron 服务日志（按发行版自动适配）」；空结果 → NEmpty「暂无 cron 执行日志」。加载中 → NSpin。

### 4.2 备份页（/cron/backup，hybrid · Tab：备份任务 / 备份历史 / 还原记录〔v1.4〕）

**权限**：admin 全功能；readonly 为子集（无新建/编辑/删除/启停/立即执行入口、详情 Drawer 无下载按钮与「还原此备份」入口；可查看「还原记录」Tab 与还原详情 Drawer，但无回退 / 删除快照入口；只读用户另有「详情」只读抽屉入口，见 readonly 文档）。

#### 4.2.1 Tab 1 工具条

| 控件 | 组件 | 说明 |
|------|------|------|
| 新建备份任务 | NButton（primary） | 打开任务 Drawer（第 5.3 节；新建态不调用 backupJobDetail） |
| 刷新 | NButton | 重拉 backupJobList |

#### 4.2.2 Tab 1 表格列（备份任务，NDataTable）

| 列 | 类型 | 宽度 | 说明 |
|----|------|------|------|
| 序号 | index | 60 | — |
| 名称 | text | 160 | items[].name |
| 状态（v1.1） | NSwitch（admin）+ 文案 Tag | 110 | items[].enabled；开启=已启用（绿），关闭=已停用（灰）。**开关受控**（`:value="row.enabled"`，不使用 v-model 直改）：点击开启 → 直接 backupJobEnable；点击关闭 → NPopconfirm「停用后该任务不再按时自动备份（手动立即备份不受影响），直到重新启用。确认停用？」→「确认」才调用 backupJobDisable；请求期间开关 loading + 行内其余操作按钮禁用；失败则开关回到原值并提示 |
| 备份源 | Tag 组 | 220 | sourceSummary 逐项 Tag：site_dir→「目录 {path 截断 tooltip}」（green）/ database→「{引擎显示名} {实例名·库}」（blue；引擎显示名取 engine 字段经 db_engine 字典映射——MySQL / MariaDB / MongoDB；engine 为 null〔实例已被移除〕→「实例已移除 #id」灰色；MongoDB 整实例项 ref 以「·*」结尾呈现为「全部库」）；tooltip 全量 |
| 目标 | Tag + text | 180 | targetType Tag（第 3 节颜色）+ targetBrief 灰字 |
| 保留份数 | text | 90 | retentionCount（「N 份」） |
| 调度 | text（等宽） | 140 | scheduleCron 原值；启用中：tooltip「下次执行：{nextFireAt 本地时区}」（读时派生，api D-11）；**停用中：nextFireAt 为 null → 列内灰字「已停用，不调度」**（api D-16） |
| 最近执行 | dict(backup_run_status)+colorTag + 灰字 | 170 | lastRun.status（颜色第 3 节）+「{finishedAt 相对时间}」；null → 「从未执行」灰字（停用任务的既有历史照常显示） |
| 操作 | action | 220 fixed:right | 见 4.2.3 |

无分页（任务个位数~十余，api D-11）；空结果 → NEmpty「暂无备份任务」+ 引导新建。

#### 4.2.3 Tab 1 操作列（确认项 4）

| 按钮 | 可见性条件 | 二次确认 | 依据 |
|------|-----------|---------|------|
| 立即备份 | 恒显（**启用与停用任务均可用**，v1.1）；该任务 lastRun.status=running 时禁用+tooltip「执行中」（前端预警，服务端 I-01/CB_006 权威兜底） | —（异步即时返回 runId，无破坏性） | FL C-13-02；api D-07 / I-11 |
| 编辑 | 恒显 | —（Drawer 编辑态；打开时经 backupJobDetail 回填，第 5.3 节） | FL S-52-03；api D-15 |
| 删除 | 恒显 | NPopconfirm「确认删除该备份任务？既有执行历史与产物将保留（按保留份数自然轮转）。」（api FR-09 不级联语义的用户可知会项） | FL S-52-03 |

在途互斥：立即备份/启停提交期间对应按钮 loading；CB_006 → warning（第 1 节）。启停入口在「状态」列（4.2.2），不重复放入操作列。

#### 4.2.4 Tab 2 备份历史（backupRunList）

**筛选条件**（确认项 2；api list query 一一对应）：

| 控件 | 组件 | 查询方式 |
|------|------|---------|
| 任务 | NSelect（clearable，options=backupJobList items 动态装配 {label:name, value:id}；含已删任务不可得——已删任务仅以其 id 数值呈现，label=「#{id}」灰字，api D-12 弱引用如实） | query `jobId` eq |
| 状态 | NSelect（clearable，backup_run_status 三值） | query `status` eq |
| 触发方式 | NSelect（clearable，backup_trigger 两值） | query `trigger` eq |
| 时间范围 | NDatePicker range | query `from`/`to` between |
| 刷新 | NButton | 以当前参数重拉 |

分页：公共分页控件（page/pageSize，响应 total，api D-11）。

**表格列**（确认项 3）：

| 列 | 类型 | 宽度 | 说明 |
|----|------|------|------|
| 序号 | index | 60 | — |
| 任务 | text | 150 | jobName（快照，api D-12；任务已删时同列灰字小标「任务已删」） |
| 触发方式 | dict(backup_trigger) | 100 | 第 3 节颜色 |
| 状态 | dict(backup_run_status) + colorTag | 110 | running 行附 loading 图标 |
| 开始时间 | text | 170 | startedAt 本地时区 |
| 耗时 | text | 100 | durationMs 派生人性化（1m23s）；running → 「—」 |
| 产物大小 | text（右对齐） | 110 | artifactSize 人性化（MB/GB）；null → 「—」 |
| 操作 | action | 100 fixed:right | 「详情」→ 打开执行详情 Drawer（第 6 节）；success 行经详情 Drawer 的 restorable 判定后出现「还原此备份」（v1.4，不在列表直接放还原按钮——可还原性须读详情） |

#### 4.2.5 Tab 3 还原记录（v1.4，restoreList）

**筛选条件**（api list query 一一对应）：

| 控件 | 组件 | 查询方式 |
|------|------|---------|
| 任务 | NSelect（clearable，options=backupJobList items 动态装配；已删任务 label=「#{id}」灰字，同 4.2.4） | query `jobId` eq |
| 状态 | NSelect（clearable，restore_run_status 四值） | query `status` eq |
| 来源执行记录 | NInputNumber（clearable，输入执行记录编号） | query `runId` eq |
| 仅看回退 | NCheckbox | query `rollbackOnly` true |
| 时间范围 | NDatePicker range | query `from`/`to` between |
| 刷新 | NButton | 以当前参数重拉 |

分页：公共分页控件（page/pageSize，响应 total）。空结果 → NEmpty「暂无还原记录」。无自动轮询（进行中结论经还原详情 Drawer 轮询承载，同 4.2.4 纪律）。

**表格列**：

| 列 | 类型 | 宽度 | 说明 |
|----|------|------|------|
| 序号 | index | 60 | — |
| 编号 | text（等宽） | 90 | id（即 restoreRunId） |
| 任务 | text | 150 | jobName 快照；任务已删时灰字小标「任务已删」 |
| 来源执行 | text（等宽） | 110 | 「#{runId}」 |
| 方式 | Tag（局部常量，第 3 节） | 110 | rollbackOf=null →「手动还原」（gray）；非空 →「回退自 #{rollbackOf}」（blue） |
| 发起人 | text | 100 | requestedBy |
| 状态 | dict(restore_run_status) + colorTag | 110 | 第 3 节颜色；running 行附 loading 图标 |
| 开始时间 | text | 170 | startedAt 本地时区 |
| 耗时 | text | 100 | durationMs 人性化；running →「—」 |
| 源结果 | text | 150 | 全成功：「{n} 个源全部成功」；否则「{success} 成功 · {failure} 失败 · {skipped} 跳过」（失败数非零时红色） |
| 快照 | Tag | 90 | snapshotAvailable →「可用」（green）；否则「无」（gray） |
| 操作 | action | 100 fixed:right | 「详情」→ 打开还原详情 Drawer（第 6 节）；回退 / 删除快照入口在 Drawer 内（须读 canRollback），不进列表 |

## 第 5 节 表单页（弹窗形态，确认项 5）

**形态依据**（site-mgmt 第 5 节同判）：全部表单为动作接口即时生效（无草稿态无保存/提交两步，api 4.x），按项目先例取 Dialog/Drawer 弹窗形态，不建独立路由表单页——任务 Dialog 3 字段（<5）；备份任务 Drawer 字段虽多但单一动作提交（create/update 全量提交），取宽 Drawer 承载源清单动态行（site-mgmt 4.4 Drawer 编辑态同构）。

### 5.1 新建/编辑任务 Dialog（cron 页，jobCreate/jobUpdate）

NModal（宽 560px，标题「新建任务」/「编辑任务」），字段（api create req 推断）：

| 字段 | 组件 | 取值与校验（前端预校验 + 服务端 CB_001/002/003 兜底） |
|------|------|------------------------------------------------------|
| 表达式 expr | 分段「填写表达式 / 按时间选择」+ NInput（等宽，仅填写表达式时显示）或选择器（仅按时间选择时显示） | 两种方式写入同一个 expr。填写表达式：失焦/防抖 500ms 触发 jobValidate。按时间选择：重复方式为每天 / 每小时 / 每周 / 每月 / 每隔 N 分钟。每天=时+分 → `分 时 * * *`；每小时=分 → `分 * * * *`；每周=星期多选（周日到周六）+时+分 → `分 时 * * 周`；每月=日（1–31）+时+分 → `分 时 日 * *`；每隔 N 分钟，N 取 1、2、3、4、5、6、10、15、20、30，N=1 写成 `* * * * *`，其余 `*/N * * * *`。用户改动选择器才覆盖 expr。打开编辑时，能还原成上述形状的进入「按时间选择」并填好；还原不了的留在「填写表达式」。保存仍只提交 expr，不新增接口字段 |
| 命令 command | NInput（textarea 2 行，等宽） | 非空（R-14）；原样写入 crontab |
| 备注 remark | NInput（可空） | 空=不写备注注释行（api D-02） |

编辑态：按 jobKey 预填（expr/command/remark）；来源不展示为可编辑项（panel/existing 由标记注释判定，api D-02）。按钮：**保存 / 取消**；保存 → jobCreate（新建）或 jobUpdate（编辑，req 含原 jobKey）→ 成功 message + 关闭 + 重拉 jobList。

**校验预览区**（jobValidate 内嵌，api D-03/FR-04 机制型落法）：表达式字段下方恒占位区——合法 → 灰字 description（非空才显示）+「未来 5 次：{nextFires 本地时区串}」；非法 → 字段 error 态 + 段位级错误文案（CB_002 data.errors[]）。预览为提交前置（未通过校验禁止保存按钮）。备份任务抽屉的调度框仍只有表达式输入和未来 5 次，不加人话选择器（本轮只改计划任务）。

### 5.2 手动触发结果 Modal（jobTrigger，api D-05 同步语义落法）

触发确认后：行级 loading（4.1.3）→ 完成弹出 NModal（宽 640px，标题「手动触发结果 — {expr 截断}」）：

| 元素 | 呈现 |
|------|------|
| 结果 Tag | timedOut=true → red「超时终止」；exitCode=0 → green「成功（退出码 0）」；exitCode≠0 → red「失败（退出码 {n}）」；exitCode=null（未正常退出）→ red「异常终止」 |
| 耗时 | 灰字 durationMs 人性化 |
| 输出 | 等宽滚动文本区（output 尾部 64KB，api D-05 截断口径头部省略时标注「…（输出过长，已截断保留尾部）」） |
| 按钮 | 关闭（超时/失败不提供重试按钮——重试=再次手动触发，明确操作路径文案「如需重试请再次手动触发」） |

长等待提示：触发中行按钮 tooltip「执行中，最长等待 120 秒」（同步语义用户可知会，api D-05）。

### 5.3 新建/编辑备份任务 Drawer（backup 页，backupJobCreate/backupJobUpdate；编辑态回填=backupJobDetail）

NDrawer（右侧，宽 720px，标题「新建备份任务」/「编辑备份任务」），字段（api create req 推断；联动数据源=site-mgmt `/sites/site/list` 与 database-mgmt `/db/instance/list`、`/db/database/list`〔MySQL 族〕、`/db/mdb/list`〔MongoDB，v1.1〕既有接口，api 1.2⑦）：

| 字段 | 组件 | 取值与校验 |
|------|------|-----------|
| 名称 name | NInput | ≤64 字符；唯一性服务端 CB_005（编辑态排除自身） |
| 备份源 sourceItems | 动态行组（4.3.1） | 至少 1 行（I-09）；两类行混合 |
| ├ 站点目录行 | NSelect（multiple，options=站点清单 docRoot 路径 {label:站点名·路径}) | 选取即值快照（api 值快照语义——tooltip「保存后为路径快照，站点变更不自动跟随」） |
| └ 数据库行 | 实例 NSelect（options=/db/instance/list **经可备份引擎过滤：仅列 engine ∈ mysql/mariadb/mongodb/postgres 的实例**；mongodb 且 connMode=socket 的实例选项禁用并 tooltip「该实例为本机套接字连接方式，暂不支持备份，请改用 TCP 连接方式的实例」；**v1.3：postgres 且 connMode=socket 的实例同样禁用并 tooltip「该实例为本机套接字连接方式，暂不支持备份，请改用 TCP 连接方式的实例」**；redis 实例不出现——v1.1，api D-18）+ 库 NSelect（multiple，options=实例选定后拉取：mysql/mariadb 与 **postgres（v1.3）** 走 `/db/database/list?instanceId=`，mongodb 走 `/db/mdb/list?instanceId=`；未选库=整实例：MySQL 族与 PostgreSQL=全部库逐库备份，MongoDB=整实例单归档） | instanceId 引用（I-09 InstanceRefChecker 服务端兜底 CB_001）；服务端 CB_001 field=sourceItems 的 message 以 message.error 逐条呈现（如「Redis 实例不支持作为备份源」「socket 连接方式的 PostgreSQL 实例暂不支持备份，请改用 TCP 连接方式的实例档案」） |
| 目标类型 targetType | NRadioGroup（backup_target_type **三值：local / rsync / s3（v1.5 补登）**，local 默认） | 条件显隐目标字段组 |
| ├ 本地目录（local） | NInput（绝对路径） | 非面板数据目录（服务端校验 CB_001，api D-06 防递归覆盖） |
| └ rsync 远程 | host NInput + user NInput + port NInputNumber（可空默认 22）+ path NInput | MVP ssh 免密（表单底部灰字「远程目标经 ssh 免密连接，面板不存储任何凭据」，api D-06） |
| └ 对象存储（s3，v1.5 补登） | endpoint NInput（placeholder「https://s3.oss-cn-hangzhou.aliyuncs.com」）+ bucket NInput（placeholder「例如 demo-bucket」）+ region NInput（placeholder「例如 oss-cn-hangzhou」）+ accessKey NInput + secret NInput（type=password，placeholder 依密钥状态：「已保存，留空则不修改」/「只在保存时提交，之后不再显示」） | 五项必填（编辑态已保存密钥时 secret 可留空=沿用原密文）；校验（服务端 CB_001 data.fields[{field:"targetConfig.*"}] 内联呈现）：endpoint 须为 http/https 主机（不带账号密码、不带路径，只填到主机）、bucket 3~63 位小写字母/数字/点/短横线、region 1~64 位、accessKey 非空无空白 ≤128、secret ≤256；表单底部灰字说明「目录按路径、大小和修改时间增量上传到新的一代；数据库每次全量导出。密钥加密保存，不会回显。兼容阿里云 OSS 的 S3 接口。」（v0.8.0 已落码，api D-27） |
| 保留份数 retentionCount | NInputNumber（1-100） | I-05 水位 |
| 调度 scheduleCron | NInput（等宽）+ 校验预览区（同 5.1，复用 jobValidate，api D2 口径-2 单一表达式语义） | 合法五段（I-07/CB_002）；预览未通过禁止保存 |
| 启用状态（v1.1，编辑态只读展示） | NTag（已启用=绿 / 已停用=灰）+ 灰字说明 | **不可在抽屉内修改**（api update 不含 enabled，D-16）；停用态说明文案「该任务已停用，不会按时自动备份；保存不会改变启停状态。可在任务列表的状态开关重新启用」 |

**编辑态回填规则（v1.1，api D-15——触发 → 抽屉 → backupJobDetail → 回填 → 保存 → backupJobUpdate）**：

| 环节 | 行为 |
|------|------|
| 触发 | 任务清单操作列「编辑」→ 打开抽屉（标题「编辑备份任务」），抽屉内表单进入 loading 态并调用 backupJobDetail `{jobId}` |
| 回填 | name / retentionCount / scheduleCron 直填；sourceItems 逐项还原为动态行——site_dir 项按 path 归并为站点目录行的多选值（同一路径集合并为一行）、database 项按 instanceId 归并为一行且 database 值并入「库」多选（无 database 键=该实例整实例，库选择留空）；targetType 直填，targetConfig 按 targetType 还原——local→本地目录=path；rsync→host/user/path 直填、port 直填（服务端已把缺省归一为 22）；**s3（v1.5）→endpoint/bucket/region/accessKey 直填，secret 留空，以 detail.secretSet 标记「已保存，留空则不修改」（不发送 secret 即沿用原密文；secretSet 为空/false 时留空会被服务端 CB_001 field=targetConfig.secret 拒绝）** |
| 联动数据 | 回填完成后拉取站点与实例清单装配下拉 options（编辑态下已不存在的站点目录值 / 已被移除的实例值：选项以「{原值}（已不存在）」灰色项保留可见，保存前须由操作者移除或替换——服务端 CB_001 兜底） |
| 取消原「整体替换提示」 | v1.0 的「列表接口不回传结构化定义，请重新选择备份源与目标」NAlert **删除**（偏差已由 detail 接口消除，api D-15） |
| 保存 | 可保存条件与新建一致（表单校验 + 表达式预览通过）→ backupJobUpdate `{jobId, name, sourceItems, targetType, targetConfig, retentionCount, scheduleCron}`（**不含 enabled**）→ 成功 message「备份任务已保存」+ 关闭 + 重拉 backupJobList |
| CB_004 | 读取详情或保存时任务已不存在 → warning「备份任务不存在」+ 关闭抽屉 + 重拉清单（第 2 节纪律） |

按钮：**保存 / 取消**；保存 → backupJobCreate（新建）或 backupJobUpdate（编辑）→ 成功 message「备份任务已创建」/「备份任务已保存」+ 关闭 + 重拉 backupJobList。

### 5.4 还原向导（v1.4，restorePreview → restoreExecute；api D-21）

NDrawer（右侧，宽 640px，标题「还原备份 — {任务名} · 执行记录 #{runId}」）。入口=执行详情 Drawer（status=success 且 detail.restorable=true）底部主按钮「还原此备份」——点击关闭执行详情 Drawer、打开本向导。两步（NSteps：预览与选择 → 确认并开始），不建独立路由。

**step 1 预览与选择**（打开即 restorePreview `{runId}`，向导骨架 loading）：

| 区域 | 呈现 |
|------|------|
| 阻断项 | restorable=false → NAlert error 逐条列出 blockers[].message（产物缺失 / 原位置不可用 / 快照空间不足〔附「需要 X，可用 Y」〕/ 已有还原进行中）；「下一步」禁用；「重新检查」按钮重拉 restorePreview（一次看全，不逐项试探） |
| 提醒项 | warnings[] 以 NAlert warning 逐条呈现（同任务有备份进行中 / 目标库当前有活动连接 / 预计耗时超过 10 分钟）；可继续 |
| 源清单 | NDataTable + 勾选列（默认全选，至少保留 1 项）：类型 Tag（backup_source_type）+ 引擎显示名（db_engine 字典）+ 引用（目录路径 / 实例·库）+ 产物可用 ✓/✗ + 原位置可用 ✓/✗；artifactAvailable 或 targetAvailable 为否的行勾选禁用并 tooltip 说明原因 |
| 还原说明 | 灰字常驻：「将把所选源恢复到备份时的原位置（站点目录原路径、数据库原库）。还原前面板会先为每个源创建恢复前快照，保留 7 天，期间可回退；数据库还原会中断该库的当前连接；单个源最长执行 6 小时。」 |
| 空间与耗时 | 灰字「预计快照占用 {snapshotSpaceBytes 人性化} · 数据目录可用 {freeSpaceBytes 人性化} · 预计耗时约 {estimatedDurationSec 人性化}」 |
| 按钮 | 取消 / **下一步**（restorable=false 或未选任何源时禁用） |

**step 2 确认并开始**：

| 元素 | 呈现 |
|------|------|
| 汇总 | NDescriptions：任务名 / 执行记录编号 / 备份开始时间 / 已选源（n 项，逐项一行） |
| 强确认 | NAlert warning「还原将覆盖所选源当前位置的数据。请核对后输入执行记录编号继续。」+ NInput（等宽，placeholder「输入执行记录编号 #{runId}」）；输入值（去首尾空白、可带前导 #）≠ runId →「开始还原」禁用；服务端 CB_012 → 字段错误（第 1 节）；**不提供「不再询问」**（api D-21） |
| 按钮 | 上一步 / 取消 / **开始还原**（输入匹配才可点；提交期间 loading 防重复） |

提交：restoreExecute `{runId, confirmRunId: runId, sources?: 已选源序号数组（全选时省略）}` → 成功 message「已开始还原（还原记录 #restoreRunId）」+ 关闭向导 + 切到「还原记录」Tab（第 2 节纪律）。在途互斥：提交期间向导内全部按钮禁用；向导关闭即丢弃预览，下次打开重拉（预检结论不缓存，api 4.4.4）。

## 第 6 节 详情页（执行详情 Drawer，确认项 6）

**备份执行详情 Drawer**（backupRunDetail，NDrawer 右侧宽 640px；入口=历史表「详情」行内打开——详情不占独立路由，分册 operList 详情跳转规则的 Drawer 形态变体，docker-mgmt 容器详情 Drawer 同构）：

| Card | 内容与数据源 |
|------|-------------|
| 执行信息 Card | 状态 Tag（颜色第 3 节，running 附 loading+轮询中提示）· 任务名（jobName 快照）· 触发方式 · 开始/结束时间（本地时区）· 耗时（派生人性化） |
| 备份源明细 Card | sources[] 逐行：类型 Tag（backup_source_type）+ 引擎显示名（v1.1：database 项前置 db_engine 字典 label——MySQL / MariaDB / MongoDB；engine 为 null 时不显示前缀）+ 引用（目录路径 / 实例·库名；MongoDB 整实例项「实例名·*」呈现为「实例名·全部库」）；失败时 error_message 中对应源 red 标注 |
| 产物清单 Card（files） | success：表（文件名等宽 / 大小右对齐）+ 每行「下载」按钮（admin）→ backupRunDownload `{runId, file}`（浏览器原生流式下载，api D-10/D-16）；文件名按来源命名——`site-{n}.tar.gz` / `db-{实例}-{库}.sql.gz` / `mongo-{实例}[-{库}].archive.gz`（v1.1，MongoDB 归档；**v1.4**：原「恢复需在服务器上使用 mongorestore，面板暂不提供还原」提示删除——面板已支持还原〔ADR-035〕，表尾灰字改为「可经「还原此备份」恢复到备份时的原位置；MongoDB 归档为 mongorestore 格式」）；**v1.4 还原入口**：restorable=true（status=success 且目标为本机目录或对象存储）时 Card 底部主按钮「还原此备份」（admin）→ 打开还原向导（第 5.4 节）；restorable=false 且 status=success 时不渲染按钮，灰字「远程 rsync 目标的备份不支持在面板内还原」；restoreCount>0 时灰字链接「已还原 {n} 次 · 查看记录」→ 切到「还原记录」Tab 并以来源执行记录编号预填筛选；产物总大小与 artifactPath 灰字呈现（local 路径 / rsync 远端路径）。failure：NAlert error「执行失败：{errorMessage}」+ 无产物清单（I-04 不可下载）。running：NSpin「备份执行中，每 5 秒自动刷新」（第 2 节轮询纪律） |

**cron 任务无详情形态**：无 detail 接口，任务全字段（expr/command/remark/source）已在列表行内呈现（第 4.1.2 节）——与 firewall「rawSpec 列内承载」同判，不虚构详情页。

**还原详情 Drawer**（v1.4，restoreDetail `{restoreRunId}`，NDrawer 右侧宽 640px；入口=还原记录表「详情」行内打开）：

| Card | 内容与数据源 |
|------|-------------|
| 还原信息 Card | 状态 Tag（颜色第 3 节，running 附 loading +「每 5 秒自动刷新」提示）· 方式 Tag（手动还原 / 回退自 #{rollbackOf}）· 任务名（jobName 快照）· 来源执行记录「#{runId}」· 发起人 · 开始 / 结束时间（本地时区）· 耗时（派生人性化）；failure → NAlert error「还原失败：{errorMessage}」；partial → NAlert warning「部分源未能还原。已还原的源不会自动撤回，请逐源查看原因」；面板重启中断的记录同样为 failure（error_message 如实写明，api D-26） |
| 逐源结果 Card（sources[]） | 表：序号 / 源（类型 Tag + 引擎显示名 + 引用） / 产物（name 等宽 + size 人性化） / 状态 Tag（restore_item_status，第 3 节颜色；running 附 loading） / 原因（error；无则「—」）；行内可展开快照信息：snapshot.size 人性化 + 状态文案（可用 / 已删除 / 已过期）；site_dir 项展示「恢复到原路径 {path}」，database 项展示「导入到原实例原库 {instanceName}·{database}」（MongoDB 整实例为「{instanceName}·全部库」） |
| 恢复前快照 Card | 说明灰字「还原前为每个源创建的快照，保留 7 天，到期自动清理；回退=以快照为来源再还原一次（生成一条新的还原记录）」；canRollback=true（终态且存在可用快照）时主按钮「回退到还原前」（admin）→ 回退确认 Modal（下表）；可用快照存在时次按钮「删除快照」（admin，NPopconfirm「删除后该记录将无法回退。确认删除？」→ restoreSnapshotDelete `{restoreRunId}`）；running 时两按钮均不渲染；无可用快照时灰字「没有可用的恢复前快照」（readonly 不渲染任何按钮，只读用户另有详情入口见 readonly 文档） |

**回退确认 Modal**（v1.4，restoreRollback；NModal 宽 520px，标题「回退到还原前 — 还原记录 #{restoreRunId}」）：

| 元素 | 呈现 |
|------|------|
| 说明 | NAlert warning「将以恢复前快照覆盖各源当前位置的数据，并生成一条新的还原记录。可用快照的源都会回退，不可逐源选择。」 |
| 可回退源 | 灰字清单：逐源一行（仅 snapshot.state=available 的源） |
| 强确认 | NInput（等宽，placeholder「输入要回退的还原记录编号 #{restoreRunId}」）；输入值 ≠ restoreRunId →「确认回退」禁用；服务端 CB_012 → 字段错误；CB_014 → warning 并关闭 Modal、重拉详情（快照已不可用）；CB_013 → warning（已有还原进行中，Modal 保留） |
| 按钮 | 取消 / **确认回退**（提交期间 loading） |

## 第 7 节 路由定义与框架行为

| 路由 | 页面 | meta |
|------|------|------|
| /cron | cron（计划任务页：双 Tab + 预置位分区 + 任务 Dialog + 触发 Modal） | `{requiresAuth:true}` |
| /cron/backup | backup（备份页：三 Tab〔任务 / 历史 / 还原记录，v1.4〕+ 任务 Drawer + 执行详情 Drawer + 还原向导 + 还原详情 Drawer） | `{requiresAuth:true}` |

**守卫**：复用全局守卫（initCheck → sessionCurrent → roles）；本模块无新增守卫。

**框架级边界**（复用 panel-core 框架行为）：菜单渲染/安全入口前缀/顶栏为 panel-core 宿主职责；2 个路由经模块页面挂载点接入（panel-core S-10），菜单项由 ModuleMenuRegistry 登记、服务端按角色下发（计划任务/备份两菜单对 admin/readonly 均可见——readonly 可进入查看，操作面为其不可见，FL/ADR-018）。

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | Action ↔ api-cron-backup.md 接口一一对应（S7） | ✅ 24/24 接口全映射，无虚构、无遗漏（v1.0 15 + v1.1 3 + v1.4 6） |
| 2 | 字典 Key ↔ 04-business-enum.md 定稿枚举一一对应（S8） | ✅ 8/8（cron_source/backup_source_type/backup_target_type/backup_trigger/backup_run_status/db_engine〔v1.1 引用，database-mgmt 定稿〕/restore_run_status/restore_item_status〔v1.4〕）+ panel_role 复用；取值逐字一致；v1.1 零新增枚举（启用/停用为布尔字段） |
| 3 | 写 Action CSRF 注入完整（14 POST 全 ✓〔v1.4 +3〕；download 为 GET 流式无 CSRF 面） | ✅ 第 2 节 + 全局拦截器 |
| 4 | 立即备份异步语义：返回 runId 即反馈 + 历史 Tab 高亮 + 详情 Drawer 轮询承接进度（5s/终态即停/关闭即停）——api D-07 留 D4 的轮询节奏已定义 | ✅ 第 2 节纪律表 + 4.2.3 + 第 6 节 |
| 5 | 手动触发同步语义：行级 loading 最长 120s + 结果 Modal（退出码/超时/输出尾部 64KB）——api D-05 | ✅ 4.1.3 + 5.2 |
| 6 | 表达式校验预览双消费：任务 Dialog + 备份 Drawer 调度字段复用同一 jobValidate Action（api D2 口径-2 单一表达式语义） | ✅ 5.1 + 5.3 |
| 7 | jobKey 不透明引用：列表透传回 update/delete/trigger，前端不解析不展示 | ✅ 4.1.2/4.1.3/5.1（api D-01） |
| 8 | 系统预置位只读分区：折叠呈现、无任何写操作入口（D1 口径-1） | ✅ 4.1.4 |
| 9 | CB_001~015 + AUTH_001/002/003/008 错误文案与 api 3.4 一一对应（v1.4 +CB_010~015 还原族；**Gate 1 订正 W-08④——原仍写「CB_001~009」**；CB_013 两种 data 形状按场景并存见 api 3.4 I-08 注） | ✅ 第 1 节错误处理 |
| 10 | 实况投影如实性：CB_003/CB_004（面板外已删）warning+自动重拉、备注 null 呈「—」、已删任务历史灰字标「任务已删」（D-12 快照语义） | ✅ 第 1 节 + 4.1.2 + 4.2.4 |
| 11 | ADR-018：readonly 子集视角（无新建/编辑/删除/启停/触发/立即执行入口、无下载按钮、无状态开关；另有「详情」只读抽屉），负空间逐项对应 readonly 文档 | ✅ readonly 文档 |
| 12 | 无 📎 Scm\* 组件；Naive UI 为栈版本表选型；无独立路由表单页（弹窗形态判定已注明依据） | ✅ 头部 + 第 5 节 |
| 13 | 时间本地时区展示。expr / command / scheduleCron 等宽原值保留；计划任务另显示 description 人话（api D-19），不替代原表达式。输出/日志尾部截断如实标注 | ✅ 4.1.2/4.1.4/5.1/4.1.5/5.2 |
| 14（v1.1） | Action ↔ api 接口（S7）：+backupJobDetail / backupJobEnable / backupJobDisable，18/18 | ✅ 第 2 节（api v2.0） |
| 15（v1.1） | 启停完整链路「触发 → 确认 → Action → 接口」：状态列开关（受控）→ 停用经 NPopconfirm 确认后才调用 backupJobDisable；启用直接 backupJobEnable；确认框不自带执行以外的副作用；停用任务：调度列「已停用，不调度」、立即备份可用、编辑不改启停 | ✅ 4.2.2 / 4.2.3 / 5.3（api D-16 / I-11） |
| 16（v1.1） | 编辑回填完整链路「触发 → 抽屉 → backupJobDetail → 回填 → 保存」：回填规则逐字段定义、原「整体替换提示」NAlert 删除、update 请求不含 enabled、CB_004 处置 | ✅ 5.3（api D-15） |
| 17（v1.1） | 可备份引擎门槛与 MongoDB：实例下拉仅列可备份实例、socket 方式 MongoDB 选项禁用并说明、MongoDB 库清单走 /db/mdb/list、源 Tag/详情带引擎显示名、产物清单含 mongo-*.archive.gz 还原提示；字典 +db_engine 引用（S8：database-mgmt 定稿，取值逐字一致，零新增枚举） | ✅ 第 3 节 / 4.2.2 / 5.3 / 第 6 节（api D-17 / D-18） |
| 19（v1.5） | S3 兼容目标完整链路（数据源 api v2.5 D-27）：目标类型三选一 → s3 字段组五字段（endpoint/bucket/region/accessKey/secret）→ 表单说明条 → 编辑回填 secretSet 语义（留空不改密钥）→ 详情只读回显（bucket@endpoint、region、密钥已保存/未保存占位）→ CB_001 targetConfig.* 字段内联错误 | ✅ 5.3 / 第 3 节 / 5.3 回填表 |
| 18（v1.1） | 用户可见文案不含内部术语（纳管/凭据/治理/落点/回显/幂等等）：新增文案「已启用」「已停用，不调度」「该任务已停用，不会按时自动备份…」「恢复需在服务器上使用 mongorestore，面板暂不提供还原」逐条自查 | ✅ 4.2.2 / 5.3 / 第 6 节 |
| 19（v1.4） | Action ↔ api 接口（S7）：+restorePreview / restoreExecute / restoreList / restoreDetail / restoreRollback / restoreSnapshotDelete，24/24；写 Action CSRF 完整（3 POST 全 ✓） | ✅ 第 2 节（api v2.4） |
| 20（v1.4） | 字典（S8）：+restore_run_status / restore_item_status，取值与枚举池逐字一致（8/8）；方式（手动还原 / 回退）与快照状态为局部常量非枚举；backup_target_type 三值 local/rsync/s3（v1.5 已补登 S3 表单与回填） | ✅ 第 3 节 |
| 21（v1.4） | 还原完整链路「执行详情（restorable）→ 还原向导（阻断项 / 提醒项 / 选源）→ 输入执行记录编号强确认 → restoreExecute → 切 Tab 高亮 → 详情轮询」：强确认无「不再询问」；预检结论不缓存、失败重拉；CB_012 字段错误 | ✅ 5.4 / 第 2 节 / 第 6 节（api D-21 / D-26） |
| 22（v1.4） | 回退与快照：canRollback 驱动入口、回退确认须输入还原记录编号、删除快照经 NPopconfirm 且说明「删除后无法回退」；running 不渲染写入口；readonly 无回退 / 删除快照入口（ADR-018） | ✅ 第 6 节 / readonly 文档（api D-22） |
| 23（v1.4） | 用户可见文案（ER-04）：还原向导 / 详情 / 错误文案直白说明后果（覆盖原位置数据、中断数据库连接、快照保留 7 天、已还原的源不自动撤回），不含内部术语（预检 / 幂等 / 聚合 / 落点 / 回显），无感叹号堆叠与夸赞 | ✅ 第 1 节 / 5.4 / 第 6 节 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.5（Gate 1 订正，不升版本；B5 文档同步） | 2026-12-21 | content_changed | **Gate 1 订正（05-reports/gate1-v081-B5-2026-12-20.md，用户裁定 2026-12-21，I-07）**：第 2 节 S7 一致性句「api-cron-backup.md v2.4 的 24 接口」改为「v2.5 的 24 接口」（v2.5 接口数不变，仅 S3 字段契约）；头部最后更新同步；Action / 字典零变更 | 第 2 节 / 9 节 / 头部 |
| v1.5 | 2026-12-21 | interface_added（表单/展示补登） | B5 文档同步（api-cron-backup.md v2.5 同步，v0.8.0 已落码能力补齐；保留 v1.4 设计）：①第 3 节 backup_target_type 行去「归 B5」注明，三值 local/rsync/s3；②5.3 目标类型行改三值，新增「对象存储（s3）」字段组行（endpoint/bucket/region/accessKey/secret + 校验与说明条文案），回填规则行补 s3（secret 留空沿用原密文，secretSet 标记）；③第 8 节 +检查 19；**Action 24/24 不变（S7）、CSRF 14 POST 不变、枚举零新增**；readonly 界面无变化（目标列照常只读呈现；见 readonly v1.3 注记） |
| v1.4（Gate 1 订正，不升版本） | 2026-12-21 | rule_changed | Gate 1 订正落实（05-reports/gate1-v081-B1-2026-12-20.md，用户裁定 2026-12-21）：**W-08④**——第 8 节检查 9「CB_001~009」订正为「CB_001~015」（第 1 节错误处理 v1.4 已含 CB_010~015 逐码文案，检查行计数未随增量刷新）；联动登记：S3 目标代际轮转缺陷经用户裁定归 B1 代码阶段顺带修复（后端轮转行为修复+回归测试，接口 / 错误码 / 界面零变化，契约见 api-cron-backup.md 4.2.6）；ADR-035 设计默认（快照保留 7 天、PostgreSQL 删库重建等）经用户 2026-12-21 确认。零 Action / 零字典 / 零交互变更（涉及节：8/9） |
| v1.4 | 2026-12-20 | interface_added / rule_changed | v0.8.1 B1 增量——备份自动还原（d0-clarification-v081-2026-12-20.md §1.1 第 1 项 / §3，数据源 api-cron-backup.md v2.4 D-21~D-27 / I-13~I-16，ADR-035 设计默认待复核）：①Action 18→24（+restorePreview GET / restoreExecute POST / restoreList GET / restoreDetail GET / restoreRollback POST / restoreSnapshotDelete POST；S7 24/24）；②备份页 +「还原记录」Tab（4.2.5：筛选〔任务 / 状态 / 来源执行记录 / 仅看回退 / 时间〕、列表〔方式 / 源结果 / 快照可用〕、无自动轮询）；③执行详情 Drawer：success 且 restorable 时 +「还原此备份」入口、restoreCount「已还原 n 次」链接，原「面板暂不提供还原」提示删除；④+5.4 还原向导（两步：预览阻断项 / 提醒项 / 选源 → 输入执行记录编号强确认 → 异步受理切 Tab）；⑤+还原详情 Drawer（还原信息 / 逐源结果 / 恢复前快照）与回退确认 Modal（输入还原记录编号）；⑥字典 +restore_run_status / restore_item_status、颜色方案 +7 行、backup_target_type 回填 s3；⑦第 1 节错误处理 +CB_010~015、状态管理 +还原态；⑧刷新纪律 +4 行；⑨第 8 节 +检查 19~23，检查 1~3 计数同步（24/24、8/8、14 POST）；涉及节：1/2/3/4.2/5.4/6/7/8/9 |
| v1.0 | 2026-11-14 | initial | 首次生成：2 hybrid 页面（/cron 计划任务页双 Tab+预置位分区+任务 Dialog+触发 Modal；/cron/backup 备份页双 Tab+任务 Drawer+执行详情 Drawer）、15 Action（GET 6 + POST 9）、5 字典 Key + panel_role 复用、0 独立路由表单页/0 独立详情页；立即备份异步 runId+Drawer 5s 轮询（api D-07 留 D4 节奏落定）、手动触发同步 120s 结果 Modal（api D-05）、表达式校验双消费预览（D2 口径-2）、系统预置位只读分区（D1 口径-1）为本阶段核心交互定义 |
| v1.2 | 2026-12-15 | rule_changed | 计划任务表达式人话与按时间选择（api v2.2 D-19）：列表与系统预置条目在原表达式下显示 description；新建/编辑增加「填写表达式 / 按时间选择」，选择器生成五段式后仍走 jobValidate。备份任务调度框不改。只读视角看到同一列人话，无新 Action。涉及 4.1.2、4.1.4、5.1、第 8 节 |
| v1.3 | 2026-12-19 | rule_changed | v0.8.0 重发增量——PostgreSQL 备份源（d0-clarification-v080-r2-2026-12-19.md §2，数据源 api-cron-backup.md v2.3 D-18/D-20）：数据库行实例下拉可备份引擎 +postgres（限 TCP 连接方式；socket 方式选项禁用并 tooltip 说明）；PostgreSQL 库清单走既有 `/db/database/list?instanceId=`；未选库=整实例（逐库备份，同 MySQL 族）；db_engine 字典引用 +postgres（取值显示 PostgreSQL）；服务端 CB_001 提示同步；零新 Action/零新字典 Key（S7 18/18 不变）；数据源指针 v2.2→v2.3 |
| v1.1 | 2026-11-30 | interface_added / rule_changed | v0.7 迭代增量（api v2.0 同步，D0 报告批4 B2/C1/C2）：①Action 15→18（+backupJobDetail GET / backupJobEnable POST / backupJobDisable POST；S7 18/18）；②备份任务表 +「状态」列（受控 NSwitch：开启直接启用、关闭经 NPopconfirm 确认后停用）、调度列停用态「已停用，不调度」、备份源 Tag 前置引擎显示名（engine 字段）、立即备份对停用任务可用；③5.3 Drawer 重写编辑态——按 backupJobDetail 回填（回填规则表：源行归并/目标还原/已不存在值保留可见）、删除原「整体替换提示」NAlert、启用状态只读展示、实例下拉仅列可备份实例（socket 方式 MongoDB 选项禁用并说明）、MongoDB 库清单走 /db/mdb/list；④执行详情 Drawer 源明细带引擎、产物清单含 mongo-*.archive.gz 与还原提示；⑤字典 +db_engine 引用（S8 零新增枚举）+ 局部常量（启用状态文案、整实例 ref「·*」）；⑥刷新纪律 +2 行（编辑打开拉详情、启停成功重拉）；⑦第 8 节 +检查 14~18（涉及节：2/3/4.2/5.3/6/8）；**同日收尾订正（不升版本）**：头部组件体系「无激活栈 profile」订正为 go-vue3 现状口径（沿 api-firewall.md / docker-mgmt PageSpec 先例），文档头「最后更新」补更新说明（原只有日期）；**Gate 1 订正（不升版本，2026-11-30）**：W-01——唯一数据源 api v2.0 → v2.1；W-05——第 2 节刷新纪律「进入页面」行删去「cron/备份服务恒在」的假设，并注明主机未安装 crontab 时清单接口返回空列表（HTTP 200 / code 0）、页面按空态呈现、不设引导态不报错；4.1.2 空态行同步（api-cron-backup.md 4.3.4 / 3.4） |

> FX 质量清单说明：FX-001~FX-141 逐条清单文件未随引擎 0.5.2 payload 发布（firewall/docker-mgmt 等先例同口径复核），本节按分册 9 节结构逐节落实，并以第 8 节 13 项全局一致性自查替代可机械执行部分；全量 141 项留待 Gate 1 validation 执行。
