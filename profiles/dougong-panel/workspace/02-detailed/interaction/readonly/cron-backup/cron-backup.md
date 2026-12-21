# PageSpec · 计划任务与备份（cron-backup） · 只读用户（readonly）

| 属性 | 值 |
|------|-----|
| 版本 | v1.3 |
| 状态 | 稳定 |
| 最后更新 | 2026-12-21（**v1.3 B5 文档同步注记**：数据源 api v2.5——S3 目标字段级契约补登仅 admin 表单与只读回显细节；readonly 可看数据同 admin（目标类型列 / 任务详情 s3 摘要），无新增入口；Action 8 与负空间 16 不变）；2026-12-21（**Gate 1 订正，不升版本，B5 文档同步**：W-08 第 2 节越界兜底现况描述旧守卫名 RoleRequired → RequirePerm（权限键见 3.3）；9 节变更记录 +Gate 1 订正行）；2026-12-20（v1.2 v0.8.1 B1 增量：Action 6→8（+restoreList / restoreDetail——「还原记录」Tab 与还原详情 Drawer 只读），负空间 12→16（+restorePreview / restoreExecute / restoreRollback / restoreSnapshotDelete——还原向导、回退确认、删除快照入口均不渲染）；数据源 api-cron-backup.md v2.4，ADR-035 设计默认待复核）；2026-11-30（v1.1 v0.7 迭代增量：Action 5→6（+备份任务详情只读抽屉），「状态」列只读展示，负空间 10→12） |
| 用户类型 | readonly |
| 唯一数据源 | 02-detailed/api/api-cron-backup.md v2.5 |
| 公共页定义 | **以 admin 文档（../admin/cron-backup/cron-backup.md）为单一事实源**——两页 Tab/表格列/筛选/错误处理/刷新与轮询纪律逐字复用；本文档仅声明子集差异与负空间（本模块存在 16 个 admin 专属接口〔v1.1 +2：启用/停用；v1.2 +4：还原预览 / 执行 / 回退 / 删除快照〕，readonly 为子集视角，对照 firewall/docker-mgmt 模式而非 monitoring 全等模式） |
| 边界依据 | ADR-018：全模块可查看 + 禁一切变更/终端/上传下载——计划任务增删改/手动触发/表达式校验、备份任务增删改/启停/立即执行、**备份还原/回退/删除恢复前快照（会覆盖原位置数据，v1.2）**为变更类动作；产物下载为数据取出动作，readonly 界面无入口、越界请求被全局边界管控拒绝（api 3.3 权限矩阵 16 个 ✗ 项 + AUTH_008） |
| 组件体系 | Vue 3 + Naive UI（同 admin 文档） |

## 第 1 节 模块元信息

| 项 | 值 |
|----|-----|
| 模块编码 | cron-backup |
| 业务类型 | 混合型（同 admin 判定） |
| 页面类型 | hybrid ×2（计划任务页 / 备份页，同 admin；v1.2：备份页三 Tab〔任务 / 历史 / 还原记录〕） |
| 可见页面 | /cron 与 /cron/backup——与 admin 同路由（readonly 可进入查看任务清单/执行日志/备份任务清单与任务详情/历史/详情/**还原记录与还原详情（v1.2）**全集，FL 2.2「全可看」） |
| 错误处理 | 与 admin 一致，另含 AUTH_008 全局边界拒绝提示「权限不足：只读角色禁止计划任务与备份变更操作」（正常 UI 无入口不触发——api 3.3 readonly 写全 ✗ + 全局中间件拦截） |

## 第 2 节 Action 定义

| Action | 方法 | 路径 | 页面 | 说明 |
|--------|------|------|------|------|
| jobList | GET | /cron/job/list | cron·Tab 计划任务（含系统预置位只读分区） | 与 admin 一致 |
| logTail | GET | /cron/log/tail | cron·Tab 执行日志 | 与 admin 一致（行数档位同） |
| backupJobList | GET | /cron/backup-job/list | backup·Tab 备份任务 | 与 admin 一致（含 enabled/nextFireAt/lastRun 派生列） |
| backupJobDetail | GET | /cron/backup-job/detail | backup·任务详情只读抽屉 | 与 admin 同接口（api D-15，沿 list 权限）；本角色用于「详情」只读呈现，不用于表单回填（v1.1） |
| backupRunList | GET | /cron/backup-run/list | backup·Tab 备份历史 | 与 admin 一致（同筛选与分页） |
| backupRunDetail | GET | /cron/backup-run/detail | backup·执行详情 Drawer | 与 admin 一致（含轮询纪律；**产物清单无下载按钮、无「还原此备份」按钮**，见负空间） |
| restoreList（v1.2） | GET | /cron/backup-restore/list | backup·Tab 还原记录 | 与 admin 一致（同筛选与分页；api 4.4.4，两角色） |
| restoreDetail（v1.2） | GET | /cron/backup-restore/detail | backup·还原详情 Drawer | 与 admin 一致（含轮询纪律；**无回退 / 删除快照按钮**，见负空间） |

**负空间声明**（api 3.3 权限矩阵 16 个 ✗ 项逐项对应）：

| admin Action（readonly 不注册） | api 权限矩阵 ✗ 项 | 负空间落法 |
|--------------------------------|------------------|-----------|
| jobCreate | POST /cron/job/create = ✗ | 工具栏**「新建任务」按钮不渲染**；任务 Dialog 不存在 |
| jobUpdate | POST /cron/job/update = ✗ | 操作列无「编辑」按钮 |
| jobDelete | POST /cron/job/delete = ✗ | 操作列无「删除」按钮 |
| jobValidate | POST /cron/job/validate = ✗ | 无表单即无校验预览区（机制型随宿主表单不可达；只读查看不触发校验） |
| jobTrigger | POST /cron/job/trigger = ✗ | 操作列无「手动触发」按钮；触发结果 Modal 整体不存在 |
| backupJobCreate | POST /cron/backup-job/create = ✗ | 工具栏**「新建备份任务」按钮不渲染**；任务编辑 Drawer 不存在 |
| backupJobUpdate | POST /cron/backup-job/update = ✗ | 操作列无「编辑」按钮（「详情」只读抽屉不渲染保存按钮） |
| backupJobDelete | POST /cron/backup-job/delete = ✗ | 操作列无「删除」按钮 |
| backupJobRun | POST /cron/backup-job/run = ✗ | 操作列无「立即备份」按钮 |
| backupJobEnable（v1.1） | POST /cron/backup-job/enable = ✗ | 「状态」列**不渲染开关**，仅 NTag 呈现 已启用 / 已停用（只读展示，api D-16 启停为变更类操作） |
| backupJobDisable（v1.1） | POST /cron/backup-job/disable = ✗ | 同上（无开关即无停用确认弹窗） |
| backupRunDownload | GET /cron/backup-run/download = ✗（admin 专属 GET，ADR-018 禁上传下载） | 详情 Drawer 产物清单表**「下载」按钮不渲染**（文件名/大小清单保留可见——产物台账为查看内容；表尾灰字「产物下载需管理员权限」指引文案，不虚构 readonly 操作路径） |
| restorePreview（v1.2） | GET /cron/backup-restore/preview = ✗（admin 专属 GET——预览为还原前置动作，与下载同为 admin 专属 GET 先例） | 执行详情 Drawer **「还原此备份」按钮不渲染**，还原向导整体不存在；restorable / restoreCount 字段照常下发，restoreCount>0 的「已还原 n 次 · 查看记录」链接保留（查看类，跳还原记录 Tab） |
| restoreExecute（v1.2） | POST /cron/backup-restore/execute = ✗ | 无向导即无「开始还原」与确认输入框（随宿主不可达） |
| restoreRollback（v1.2） | POST /cron/backup-restore/rollback = ✗ | 还原详情 Drawer 恢复前快照 Card **无「回退到还原前」按钮**，回退确认 Modal 不存在；canRollback=true 时 Card 内灰字「回退需管理员权限」指引文案，不虚构操作路径 |
| restoreSnapshotDelete（v1.2） | POST /cron/backup-restore/snapshot-delete = ✗ | 恢复前快照 Card **无「删除快照」按钮**；快照大小与状态（可用 / 已删除 / 已过期）只读可见 |

> 计划任务表操作列在 readonly 视角**整列不渲染**（全部行级按钮均为写动作，列消失、其余列定义不变，firewall 同判）；备份任务表操作列**仅渲染「详情」**（只读抽屉入口，见第 6 节）。越界兜底：伪造请求经全局中间件 RequirePerm（权限键见 3.3）拦截返回 AUTH_008。

## 第 3 节 字典 Key 清单

与 admin 文档第 3 节完全一致（同一 enums.ts 常量源）：cron_source / backup_source_type / backup_target_type / backup_trigger / backup_run_status / db_engine（v1.1，备份源 Tag 引擎显示名）/ restore_run_status / restore_item_status（v1.2，还原记录与逐源结果）（+panel_role 复用）；颜色方案同源（running=blue/success=green/failure=red；panel=blue/existing=gray；local=green/rsync=blue；cron=gray/manual=blue；已启用=green/已停用=gray；v1.2：还原 partial=warning 橙、skipped/pending=gray）。

## 第 4 节 列表页（只读视角）

与 admin 文档第 4 节逐字一致，仅以下差异：

| 项 | admin | readonly |
|----|-------|----------|
| cron·Tab 1 工具条（4.1.1） | 新建任务 + 刷新 | **仅刷新**（新建按钮不渲染，负空间） |
| cron·操作列（4.1.3） | 编辑/手动触发/删除 | **整列不渲染** |
| 系统预置位分区（4.1.4） | 只读折叠呈现 | **完全一致**（本就只读，无角色差异，D1 口径-1） |
| cron·Tab 2 执行日志（4.1.5） | 行数档位 + 刷新 | **完全一致**（查看类） |
| backup·Tab 1 工具条（4.2.1） | 新建备份任务 + 刷新 | **仅刷新** |
| backup·表格列（4.2.2） | 含「状态」列 NSSwitch（受控） | **「状态」列仅 NTag**（已启用=绿 / 已停用=灰，只读展示，无开关无停用确认弹窗）；调度列停用态同样呈现「已停用，不调度」；备份源 Tag 引擎显示名与 admin 一致（v1.1） |
| backup·操作列（4.2.3） | 立即备份/编辑/删除 | **仅「详情」**（只读抽屉入口，第 6 节）；立即备份/编辑/删除不渲染（v1.1 起该列不再整列消失） |
| backup·Tab 2 历史筛选（4.2.4） | 筛选+分页 | **完全一致**（筛选为查看能力） |
| 历史·操作列「详情」 | 行内打开执行详情 Drawer | **保留**（详情为查看入口，api detail=✓；Drawer 内下载按钮不渲染；**v1.2**：「还原此备份」按钮不渲染，「已还原 n 次 · 查看记录」链接保留） |
| backup·Tab 3 还原记录（4.2.5，v1.2） | 筛选 + 分页 +「详情」 | **完全一致**（查看类；操作列「详情」保留，还原详情 Drawer 内无回退 / 删除快照按钮） |

空态/加载态/骨架与 admin 一致；lastRun=running 行 readonly 亦见 loading 图标（进行中实况）。

## 第 5 节 表单页

无表单页（同 admin 第 5 节形态判定：任务 Dialog/任务编辑 Drawer/触发 Modal 均为 admin 专属——readonly 无新建/编辑/触发入口即无表单形态；历史筛选为查询条件非表单；「备份任务详情」为只读抽屉，归第 6 节；**v1.2**：还原向导与回退确认 Modal 同为 admin 专属，readonly 不存在）。

## 第 6 节 详情页

**备份执行详情 Drawer** 与 admin 第 6 节一致（执行信息/备份源明细〔含引擎显示名〕/产物清单三 Card 均可见，轮询纪律同），仅产物清单行**无「下载」按钮**（负空间第 12 项），**v1.2：亦无「还原此备份」按钮**（负空间第 13 项），restorable / restoreCount 字段照常用于只读呈现；

**还原详情 Drawer（v1.2，restoreDetail）**——与 admin 第 6 节一致（还原信息 / 逐源结果 / 恢复前快照三 Card 均可见，running 态 5s 轮询纪律同），仅恢复前快照 Card **无「回退到还原前」与「删除快照」按钮**（负空间第 15 / 16 项）：canRollback=true 时 Card 内灰字「回退需管理员权限」；逐源快照大小与状态只读可见；

**备份任务详情只读抽屉（v1.1 新增，backupJobDetail）**——完整链路「触发 → 抽屉 → backupJobDetail → 只读呈现」：备份任务表操作列「详情」→ 右侧 NDrawer（宽 640px，标题「备份任务详情」）→ 抽屉内 loading 态调用 backupJobDetail `{jobId}` → NDescriptions/NTag 只读呈现：

| 区块 | 内容（取自 detail 响应） |
|------|------------------------|
| 基本信息 | 名称、启用状态 NTag（已启用=绿 / 已停用=灰）、保留份数（「N 份」）、调度表达式（等宽）+ 下次执行时间（启用中：nextFireAt 本地时区；停用中：「已停用，不调度」）、最近一次执行（状态 Tag + 完成相对时间 / 「从未执行」） |
| 备份源明细 | sourceItems 逐行：类型 Tag + 引擎显示名（database 项；engine 为 null→「实例已移除」）+ 引用（站点目录路径 / 实例·库名，MongoDB 整实例项「实例名·全部库」） |
| 目标 | 目标类型 Tag + 配置（local：目录路径；rsync：user@host:port/path——不涉及任何登录信息，api D-06） |
| 其他 | 创建时间 / 更新时间（本地时区） |

抽屉**不渲染任何操作按钮**（无保存、无启用开关、无立即备份/编辑/删除）——仅右上角「关闭」；CB_004（任务已被删除）→ warning「备份任务不存在」+ 关闭抽屉 + 重拉清单。cron 任务无详情形态（同 admin 判定）。

## 第 7 节 路由定义

| 路由 | meta | 与 admin 差异 |
|------|------|--------------|
| /cron、/cron/backup | `{requiresAuth:true}` | 同路由同页面组件（组件内部按角色渲染子集视图）；无独立 readonly 路由 |
| 框架菜单 | — | 计划任务/备份两菜单项对 admin/readonly 均可见（服务端按 ADR-018「全可看」下发） |

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | readonly Action 与 api 只读接口一致、无虚构接口 | ✅ 8 Action（jobList/logTail/backupJobList/backupJobDetail/backupRunList/backupRunDetail/restoreList/restoreDetail）= api 3.3 readonly ✓ 项全集（v1.1 +backupJobDetail；v1.2 +restoreList / restoreDetail） |
| 2 | 负空间检查：api 3.3 权限矩阵 16 个 ✗ 项逐项对应 | ✅ 16/16（9 写 Action 按钮/表单不渲染 + enable/disable 状态开关不渲染 + download 按钮不渲染 + v1.2 还原预览 / 执行 / 回退 / 删除快照 4 项入口不渲染，第 2 节表） |
| 3 | 子集视角与 admin 公共定义单一事实源（列定义/筛选/预置位/日志档期全等） | ✅ 第 4 节引用声明 |
| 4 | S8 字典同源 enums.ts（八枚举取值逐字一致，含 v1.1 db_engine 引用与 v1.2 restore_run_status / restore_item_status；零新增只读面枚举） | ✅ 第 3 节 |
| 5 | AUTH_008 边界拒绝文案与全局拦截器一致（正常 UI 不可达） | ✅ 第 1 节 |
| 6 | ADR-018 三禁落法：禁变更=16 项负空间；禁终端=本模块无终端对象；禁上传下载=download 按钮不渲染（产物清单可见、下载指引文案不虚构路径） | ✅ 第 2 节 |
| 7 | 详情 Drawer 轮询纪律对 readonly 同样生效（running 态 5s 轮询只读刷新） | ✅ 第 2/6 节（api D-07） |
| 8（v1.1） | 备份任务详情只读抽屉完整链路（触发 → 抽屉 → backupJobDetail → 只读呈现）且无任何写入口；启用状态仅展示不可切换 | ✅ 第 2/4/6 节（api D-15/D-16） |
| 9（v1.2） | 还原面只读：还原记录 Tab 与还原详情 Drawer 全可看（含逐源结果与快照状态），还原 / 回退 / 删除快照四个 admin 入口不渲染且指引文案不虚构操作路径（ADR-018） | ✅ 第 2/4/6 节（api 4.4.4） |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.3 | 2026-12-21 | 文档同步（无交互变更） | B5 文档同步随 api-cron-backup.md v2.5（S3 目标字段级契约补登）与 admin v1.5：readonly 可见数据与 admin 同源（任务详情 s3 摘要只读呈现），无新增可看 Action 与负空间；Action 8/负空间 16 不变 |
| v1.3（Gate 1 订正，不升版本；B5 文档同步） | 2026-12-21 | rule_changed（文档口径订正） | **Gate 1 订正（05-reports/gate1-v081-B5-2026-12-20.md，用户裁定 2026-12-21）**：**W-08**——第 2 节越界兜底现况描述旧守卫名 RoleRequired → RequirePerm（权限键见 3.3）；头部最后更新同步；零 Action / 零负空间 / 零字典变更 | 第 2 节 / 9 节 / 头部 |
| v1.2 | 2026-12-20 | interface_added（只读面）+ 负空间扩展 | v0.8.1 B1 增量随 api-cron-backup.md v2.4 / admin v1.4 联动（ADR-035 设计默认待复核）：①Action 6→8（+restoreList / restoreDetail——还原记录 Tab 与还原详情 Drawer 只读）；②负空间 12→16（+restorePreview〔admin 专属 GET，还原入口按钮不渲染〕/ restoreExecute〔向导不存在〕/ restoreRollback〔无回退按钮，canRollback 时指引文案〕/ restoreSnapshotDelete〔无删除快照按钮〕）；③备份页只读差异表 +Tab 3 还原记录行、执行详情「已还原 n 次」链接保留；④字典 +restore_run_status / restore_item_status（S8 零新增只读面枚举）；⑤第 6 节 +还原详情 Drawer 只读说明；⑥第 8 节检查 1 / 2 / 4 / 6 计数同步、+检查 9（涉及节：1/2/3/4/5/6/8/9） |
| v1.0 | 2026-11-14 | initial | 首次生成：只读视角为 admin 子集（5 Action、同 2 页面、任务两表操作列整列不渲染、无全部新建/编辑/删除/触发/立即执行入口、详情 Drawer 无下载按钮）；api 3.3 权限矩阵 10 个 ✗ 项逐项负空间对应；预置位分区/执行日志/历史筛选/详情轮询与 admin 全等；公共页定义单一事实源 = admin 文档 |
| v1.1 | 2026-11-30 | interface_added（只读面）+ 负空间扩展 | v0.7 迭代增量随 api v2.0 / admin v1.1 联动：①Action 5→6（+backupJobDetail——备份任务详情只读抽屉）；②新增「备份任务详情只读抽屉」（第 6 节：备份任务表操作列对 readonly 渲染「详情」，原「整列不渲染」修订为仅渲染详情）；③负空间 10→12（+backupJobEnable/backupJobDisable：「状态」列不渲染开关，仅 NTag 只读展示）；④备份任务表只读差异表 +状态列/调度停用态/引擎显示名；⑤字典 +db_engine 引用（S8 零新增）；执行详情源明细含引擎显示名随 admin 同步（涉及节：2/3/4/6/8）；**同日收尾订正（不升版本）**：文档头「最后更新」补更新说明（原只有日期）；**Gate 1 订正（不升版本，2026-11-30，W-01）**：唯一数据源 api v2.0 → v2.1（主机未安装 crontab 时清单返回空列表的目标行为见 api 4.3.4 与 admin 文档第 2 节，本角色同视角、无引导态） |

> FX 清单执行方式同 admin 文档第 9 节注记（清单文件未随 payload 发布，按 9 节结构落实 + 第 8 节自查；全量留待 Gate 1）。
