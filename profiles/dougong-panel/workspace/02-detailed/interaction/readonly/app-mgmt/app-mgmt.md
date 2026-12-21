# PageSpec · app-mgmt · 只读用户（readonly）

| 属性 | 值 |
|------|-----|
| 版本 | v1.7 |
| 状态 | 稳定（**v1.6 增量 ⚠️A15〔一键部署增强〕设计默认已由用户 2026-12-21 已确认——ADR-039（Gate 1 报告 05-reports/gate1-v081-B2-2026-12-20.md 第七节第 1 项）**） |
| 最后更新 | 2026-12-21（**v1.7 B5 文档同步注记**：权限键 app.view / app.manage 注记（内置角色等价）；compose pull 不新增对外动作裁定；无 Action/界面变化）；2026-12-21（**Gate 1 订正，不升版本**：W-07 第 2 节只读 Action 表补全 9 个（含 6 个 v1.5/v1.6 deploy 只读 Action：deployTemplateList / deployAppList / deployAppLogs / deployAppBackups / deployAppTaskList / deployAppTaskDetail），与标题「9 + 负空间 27」一致；负空间段标题改 27 项全集；第 7 节路由表补 /deploy）；2026-12-21（v1.6 v0.8.1 B2 一键部署增强只读增量随 admin v1.6（数据源升 api-app-mgmt.md v1.8 / prd-app-mgmt.md v1.7 ⚠️A15〔ADR-039 设计默认，用户 2026-12-21 已确认〕）：可看 16 个内置模板 + 自定义模板卡片（来源 Tag，无部署 / 新建 / 编辑 / 删除按钮）、已部署应用表「镜像 / 有新版本」标记、备份记录抽屉只读、任务记录抽屉只读；**可读 Action 6→9**（+deployAppBackups / deployAppTaskList / deployAppTaskDetail）、**负空间 19→27**（+deployTemplateCreate / Update / Delete、deployAppUpdate / Upgrade / Backup / BackupDelete、deployAppBackupDownload〔下载仅管理员〕）——9 读 + 27 负空间 = 36 接口全集；字典 6→9（+deploy_app_status〔v1.5 补登〕/ deploy_template_source / deploy_app_task_action）；详见增量 v1.6）；2026-12-19（v1.5 一键部署应用目录增量——/deploy 页面只读视角：可看模板目录/已部署应用/日志；可读 Action 3→6、负空间 14→19；详见增量 v1.5）；2026-11-30（v1.4 接口路径订正同步（M2 三段式）：负空间项 appLogGet 的路径标注为 /app/log/tail（原 /app/log），与 api v1.6 / admin v1.4 同步；可读 Action 3、负空间 14 均不变，界面零变更。v1.3 site-mgmt v3.0 跨模块登记：站点列补呈现口径——站点被管理员在网站管理页删除后同样回到「仅本机可访问」；可读 Action 与负空间不变。v1.2 v0.7 迭代增量 D4：C6 应用健康检查——「健康」列只读可见；「健康检查」配置页签负空间；可读 Action 3 不变、负空间 13→14） |
| 用户类型 | readonly |
| 唯一数据源 | 02-detailed/api/api-app-mgmt.md v1.9（本文件为 admin 视角 v1.6 的只读负空间标注文档） |
| 组件体系 | Vue 3 + Naive UI（NGrid/NTag/NDataTable/NDrawer/NAlert/NEmpty） |
| 确认方式 | headless run：7 项交互确认依据 D3 契约推导（api-app-mgmt.md 权限矩阵 3.3 + ⚠️A8 日志 admin 专属 + ADR-018 负空间口径），标注于各节 |

## 第 1 节 模块元信息

| 项 | 值 | 确认依据 |
|----|-----|---------|
| 模块编码 | app-mgmt（域前缀 /app） | api 3.1 |
| 业务类型 | master_data 子形态（同 admin 视角） | 分册 2.1 |
| 页面类型 | app-list = **hybrid**（应用列表只读 + 任务 Drawer 只读；运维/创建/日志面整体负空间） | 分册 2.2 |
| 错误处理 | AUTH_001/002→跳登录；AUTH_008→边界原因提示（全部写接口 + env/log 读取越界——**应用日志 admin 专属 ⚠️A8**，沿数据库数据内容先例） | api 3.4 |

## 第 1a 节 v1.1 增量（容器化应用双形态，2026-11-22）

创建向导双形态（venv/容器化）对 readonly 整体负空间不变——容器化形态的镜像/端口/环境变量等表单与创建按钮均 admin 专属；readonly 视角零变化。

## 第 2 节 Action 定义（只读子集 9 + 负空间 27；v1.5 +3 读 / +5 负空间；v1.6 +3 读 / +8 负空间）

| Action | 方法 | 路径 | 页面 | 权限 |
|--------|------|------|------|------|
| appList | GET | /app/app/list | app-list | admin+readonly |
| appTaskList | GET | /app/task/list | 任务 Drawer 历史 Tab | admin+readonly |
| appTaskDetail | GET | /app/task/detail | 任务 Drawer 详情区 | admin+readonly |
| deployTemplateList | GET | /app/deploy/templates | /deploy 应用目录（v1.5） | admin+readonly |
| deployAppList | GET | /app/deploy/apps | /deploy 已部署应用（v1.5） | admin+readonly |
| deployAppLogs | GET | /app/deploy/logs | /deploy 已部署应用行「日志」抽屉（v1.5） | admin+readonly |
| deployAppBackups | GET | /app/deploy/backups | /deploy 备份记录抽屉（v1.6） | admin+readonly |
| deployAppTaskList | GET | /app/deploy/task-list | /deploy 任务记录抽屉（v1.6） | admin+readonly |
| deployAppTaskDetail | GET | /app/deploy/task-detail | /deploy 任务记录抽屉详情区（v1.6） | admin+readonly |

**负空间 27 项（v1.6 全集）**（ADR-018：写类操作全部不渲染；admin 专属读取面不渲染）：appCreate（无创建按钮/向导）、appDelete（无操作列删除）、appEnvGet/appParamsSave（参数 Tab 整体不渲染）、appDepsReinstall（无重装依赖）、appTaskRetry（详情无重试按钮）、appServiceStart/Stop/Restart（无服务操作组）、appServiceEnable/Disable（无自启开关）、appLogGet（GET /app/log/tail，v1.4 路径订正；**日志 Tab 整体不渲染**——日志内容 admin 专属 ⚠️A8）、appSiteLink（无建站入口）、**appHealthSave（「健康检查」配置 Tab 整体不渲染——配置 / 关闭为变更类，v1.2；健康结论本身随列表只读可见）**。**v1.2 基线**：3 读+14 负空间=17 全集（机械核验）。**v1.5 增量**：+3 可读（deployTemplateList / deployAppList / deployAppLogs 两角色）、+5 负空间（deployAppCreate / deployAppStart / deployAppStop / deployAppRestart / deployAppRemove）→ 6 + 19 = 25。**v1.6 增量**：+3 可读（deployAppBackups / deployAppTaskList / deployAppTaskDetail）、+8 负空间（deployTemplateCreate / deployTemplateUpdate / deployTemplateDelete / deployAppUpdate / deployAppUpgrade / deployAppBackup / deployAppBackupDelete / **deployAppBackupDownload**〔GET 但仅管理员——归档内编排含库密码〕）→ **9 + 27 = 36 接口全集**（机械核验）。

## 第 3 节 字典 Key 清单

| Key | 取值 | 用途 |
|-----|------|------|
| app_task_action | create / deps_install / delete | 任务动作 Tag |
| app_task_status | pending / running / succeeded / failed | 任务状态 Tag（colorTag 同 admin 配色） |
| app_start_mode | preset_fastapi / custom（Node 分栏 node_file / npm_script） | 启动方式呈现 |
| app_health_status | healthy / unhealthy / unknown（v1.2） | 「健康」列只读 Tag（配色同 admin） |
| env_type | （引用） | 就绪度缺失提示上下文 |
| panel_role | admin / readonly | 角色判断 |
| deploy_app_status | running / partial / stopped / missing / unavailable（v1.5，v1.6 补登本表） | 已部署应用状态 Tag |
| deploy_template_source | builtin / custom（v1.6） | 模板「来源」Tag（内置 / 自定义） |
| deploy_app_task_action | upgrade / backup（v1.6） | 任务记录抽屉「动作」列 |

**状态颜色方案**：与 admin PageSpec 第 3 节逐字同源（两角色同数据同配色）。

## 第 4 节 列表页

### 4.1 应用管理（app-list，hybrid）— 路由 /app

**页头**：Python 就绪度状态条（两角色同等呈现——只读观测语义）+ 刷新按钮 + generatedAt（无创建按钮——负空间）。

**应用表格**（NDataTable；列同 admin 视角数据，但无操作列）：

| 列 | 字段 | 组件 | 配置 |
|----|------|------|------|
| 序号 | — | index | — |
| 应用名 | name | link | 打开运维 Drawer 概要 Tab（**参数/日志 Tab 不渲染**——参数 admin 专属操作面、日志内容 admin 专属 ⚠️A8；概要 Tab 呈现实况观测，无操作按钮） |
| 启动方式 | startMode | dict app_start_mode | — |
| 端口 | listenPort | text | — |
| 服务状态 | serviceRunning | 状态组 | 三态如实（同 admin 配色；服务异常 orange，无「查看日志」引导——日志负空间，tooltip 呈现「服务异常，请联系管理员」） |
| 自启 | serviceEnabled | NTag | 只读呈现 |
| 健康（v1.2） | health.status | dict app_health_status + colorTag | 只读呈现（健康 green / 异常 red / 未知 gray，同 admin 配色）；tooltip：最近检查时间、耗时、异常原因、检查间隔；未配置时「未配置健康检查，如需配置请联系管理员」；无任何由健康结论触发的操作入口 |
| 依赖 | depsInstalled | NTag | 只读呈现 |
| 在途标记 | runningTaskId | NTag+链接 | 「查看」跳任务 Drawer（只读） |
| 站点 | hasSite | text | 已建站链接保留（站点管理只读视图可达）；未建站 gray「仅本机可访问」。**v1.3：站点列是站点清单的实况——经「建站」生成的站点被管理员在网站管理页删除后，下次刷新同样显示「仅本机可访问」（与 admin 同呈现口径，admin 文档 4.1.1）；只读用户无建站与删除入口，如需重新建站请联系管理员** |

**负空间声明**：无创建按钮/操作列整列不渲染/运维 Drawer 参数与日志 Tab 不渲染（ADR-018；⚠️A8 日志 admin 专属——readonly 概要 Tab 亦不含日志入口）。

### 4.2 任务列表（任务 Drawer「历史」Tab，只读）

查询条件（appId/action/status）与表格列同 admin 视角（purgeDir 范围角标同等呈现）；无重试按钮列语义（retryable 字段两角色同数据，按钮仅 admin 渲染——负空间）。

### 4.3 任务详情（任务 Drawer「详情」区，只读）

概要/失败原因/输出尾部/刷新轮询（running 5s 终态即停）与 admin 同等（ADR-018）；**重试按钮不渲染**（负空间）。

## 第 5 节 表单页

无（全部表单/操作 Dialog 为 admin 专属，readonly 无入口）。

## 第 6 节 详情页

无独立详情路由页（同 admin，Drawer 承载；运维 Drawer 仅概要 Tab 可达）。

## 第 7 节 路由定义

| 路由 | 页面 | meta |
|------|------|------|
| /app | app-list | `{requiresAuth:true, title:'应用管理'}`（readonly 只读视图） |
| /deploy | deploy（一键部署只读视图；v1.5 起） | `{requiresAuth:true, title:'一键部署'}`（菜单 key quick-deploy，两角色可见；readonly 只读视图） |

守卫顺序同全局框架；侧边菜单：应用管理（两角色同项）；v1.5 起沿用既有「一键部署」菜单行（/deploy，两角色同项）。

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | 只读 Action ↔ api 权限矩阵 readonly 列（S7 只读子集） | ✅ **9/9**（appList/appTaskList/appTaskDetail + v1.5 deployTemplateList/deployAppList/deployAppLogs + **v1.6 deployAppBackups/deployAppTaskList/deployAppTaskDetail**），与 admin 36 Action 的 readonly 列逐行一致（v1.2：appHealthSave 对 readonly 为 ✗；**v1.6：deployAppBackupDownload 为 admin 专属**） |
| 2 | 字典 Key 同源（S8） | ✅ **9/9** 与 admin/池同值（v1.2 +app_health_status；v1.5 deploy_app_status v1.6 补登本表；**v1.6 +deploy_template_source / deploy_app_task_action**） |
| 3 | 负空间机械核验 | ✅ **9 读+27 负空间=36 全集**（含 log/env admin 专属读取面 ⚠️A8、health 配置保存 v1.2、v1.5 一键部署 5 写、v1.6 模板 / 配置修改 / 升级 / 备份 7 写 + 备份下载 1 个 admin 专属读） |
| 4 | 只读越界双保险（前端不渲染 + 后端 AUTH_008） | ✅ |
| 5 | 查询条件仅含 API 真实参数 | ✅ 4.2 |
| 6 | 实况如实三态（null 不虚构） | ✅ 4.1 |
| 7 | 时间本地时区/generatedAt | ✅ |
| 8 | 数据与 admin 视角一致（ADR-018 全可看语义：清单/任务同数据；仅操作面与日志负空间） | ✅ |
| 9 | v1.3 站点列呈现口径与 admin 4.1.1 同源；站点删除与建站入口均为负空间（不变） | ✅ 4.1 |
| 10 | **v1.6 一键部署增强负空间完整（ADR-039 待复核）**：模板卡片 / 已部署应用表 / 备份记录抽屉 / 任务记录抽屉只读可见（同数据同配色）；不渲染「新建自定义模板」「编辑」「删除」「修改配置」「升级」「备份」「删除备份」「下载」入口及全部表单 / 强确认弹层；备份下载（deployAppBackupDownload）为 GET 但 admin 专属——负空间；任务记录抽屉只读轮询（5s 终态即停）与 admin 同；无还原 / 回滚 / 取消入口 | ✅ 第 2 节 / 增量 v1.6 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.7（B5 文档同步，不升版本） | 2026-12-21 | 文档同步 | 随 api-app-mgmt.md v1.9：权限键 app.view / app.manage 注记（内置角色等价）；docker-mgmt ComposeRunner.Pull 为进程内能力不新增对外动作；Action/负空间/字典/路由零变化 |
| v1.6（Gate 1 订正，不升版本） | 2026-12-21 | content_changed | Gate 1 订正落实（05-reports/gate1-v081-B2-2026-12-20.md，用户裁定 2026-12-21）：**W-07** 第 2 节只读 Action 表补全 9 个（appList / appTaskList / appTaskDetail + v1.5 deployTemplateList / deployAppList / deployAppLogs + v1.6 deployAppBackups / deployAppTaskList / deployAppTaskDetail），与标题「9 + 负空间 27」一致；负空间段标题改「负空间 27 项（v1.6 全集）」（v1.2 基线 14 + v1.5 +5 + v1.6 +8）；第 7 节路由表补 /deploy 与菜单注记 |
| v1.5（补登） | 2026-12-19 | action_added + content_changed | 一键部署应用目录只读视角（正文见文末「增量 v1.5」节；补登 第 9 节 行）：可读 Action 3→6（+deployTemplateList / deployAppList / deployAppLogs）、负空间 14→19（+deploy* 5 写）；6 + 19 = 25 接口全集 |
| v1.6 | 2026-12-21 | action_added + dict_changed + content_changed | v0.8.1 B2 一键部署增强只读增量随 admin v1.6（数据源升 api-app-mgmt.md v1.8 / prd-app-mgmt.md v1.7 ⚠️A15〔ADR-039 设计默认，用户 2026-12-21 已确认〕）：①**可读 Action 6→9**（+deployAppBackups / deployAppTaskList / deployAppTaskDetail）；②**负空间 19→27**（+deployTemplateCreate / deployTemplateUpdate / deployTemplateDelete / deployAppUpdate / deployAppUpgrade / deployAppBackup / deployAppBackupDelete / deployAppBackupDownload〔下载仅管理员〕）；**9 + 27 = 36 接口全集**；③**字典 6→9**（+deploy_app_status〔v1.5 补登〕/ deploy_template_source / deploy_app_task_action）；④文末「增量 v1.6」：可看项与负空间逐项。路由不变 |
| v1.0 | 2026-11-20 | initial | 首次生成：readonly 只读视角（1 hybrid 页面 + 任务 Drawer 只读）——3 读 Action（appList/appTaskList/appTaskDetail）+ 13 负空间（写操作全部 + 参数/日志 admin 专属 Tab ⚠️A8）；应用表格无操作列；任务 retry 不渲染；数据与 admin 同源同配色（ADR-018 全可看） |
| v1.1 | 2026-11-23 | 增量 | 宝塔式重组 D4（ADR-033）：应用管理面板嵌入网站管理页「Python 项目」「Node 项目」分栏，按运行时过滤；只读可看项（3 读）与负空间（13 项）不变 |
| v1.2 | 2026-11-30 | 增量 | v0.7 迭代增量 D4（C6 应用健康检查；数据源升 api v1.3）：应用表格新增「健康」列只读呈现（健康 / 异常 / 未知 + tooltip）；运维抽屉不渲染「健康检查」页签；负空间 13→14（+appHealthSave）；可读 Action 3 不变；两运行时分栏同等适用 |
| v1.3 | 2026-11-30 | 增量（跨模块登记） | site-mgmt v3.0 跨模块登记（数据源升 api v1.4；admin v1.3 同步）：站点列补呈现口径——经「建站」生成的站点被管理员在网站管理页删除后，下次刷新显示「仅本机可访问」；只读用户无建站与删除入口。**可读 Action 3、负空间 14 均不变** |
| v1.4 | 2026-11-30 | 路径订正同步（M2 口径） | 应用日志接口路径订正同步（数据源升 api v1.6；admin v1.4 同步）：负空间项 appLogGet 的路径标注为 `/app/log/tail`（原两段式 `/app/log`，旧路径不留）；只读角色本就不渲染日志 Tab，**界面零变更；可读 Action 3、负空间 14 均不变**；**Gate 1 订正（不升版本）**：第 2 节标题「负空间 13」→「负空间 14」（W-08，与 v1.2 +appHealthSave 后的实际计数一致） |

## 增量 v1.1（2026-11-23）：宝塔式重组 D4

- 面板嵌入网站管理页的「Python 项目」「Node 项目」分栏，按运行时过滤呈现；只读用户可进入两个分栏。
- 可看项（项目列表与任务状态，3 读 Action）与负空间（13 项变更入口与日志内容）不变。
- 「容器运行」选项随形态下线而不再出现，负空间计数不变。

## 增量 v1.2（2026-11-30）：应用健康检查（C6）

> 依据 d0-clarification-v0.7-iteration-2026-11-30.md §1.3 C6；数据源 api-app-mgmt.md v1.3。本节是权威增量。

- 可看：应用列表新增「健康」列，只读用户与管理员同数据同配色（健康 / 异常 / 未知），悬浮可见最近检查时间、耗时、异常原因与检查间隔；未配置时提示「如需配置请联系管理员」。
- 负空间：运维抽屉不渲染「健康检查」页签（配置 / 关闭为管理员专属变更）；负空间 13→14（+appHealthSave）。
- 页面没有任何由健康结论触发的操作入口；面板自身也不会自动重启应用（只检查不处置，对两角色一致）。

## 增量 v1.3（2026-11-30）：站点删除关系登记（site-mgmt v3.0 跨模块同步）

> 依据 api-app-mgmt.md v1.4 §1.5；admin v1.3 同步。**可读 Action 与负空间均不变**。

- 可看：应用列表「站点」列与 admin 同数据——经「建站」生成的站点被管理员在网站管理页删除后，下次刷新显示「仅本机可访问」。
- 负空间不变：只读用户没有「建站」入口，也没有站点删除入口（站点删除在网站管理页，同为管理员专属）；如需重新建站请联系管理员。

## 增量 v1.5（2026-12-19）：一键部署应用目录（/deploy 页面只读视角）

> 依据 api-app-mgmt.md v1.7 增量 v1.7 与 admin v1.5；**可读 Action 3→6（+deployTemplateList / deployAppList / deployAppLogs）；负空间 14→19（+deployAppCreate / deployAppStart / deployAppStop / deployAppRestart / deployAppRemove）**；与 admin 共用同一 /deploy 页面组件，按角色裁剪写入口。

- **可看**：应用目录 8 个模板卡片（名称/分类/简介/默认端口/镜像/是否需数据库，无「部署」按钮）；已部署应用列表（应用/状态 Tag/访问入口链接/目录/端口/创建时间）与状态实时刷新；行操作仅「日志」（日志抽屉 200/500/1000 行，与 admin 同数据）；访问入口链接可点开。
- **负空间（5 项）**：不渲染「部署」按钮与部署表单/结果弹窗（deployAppCreate）；不渲染启动/停止/重启按钮（deployAppStart/Stop/Restart）；不渲染移除按钮与确认弹窗（deployAppRemove）；没有任何凭证展示入口（凭证仅创建时返回一次，只读无法创建）；只读请求上述写接口被服务端 AUTH_008 拒绝。
- **口径**：清单与日志属查看类（ADR-018）；无部署、启停、重启、移除入口；不新增菜单行（沿用既有「一键部署」行，两角色可见）。

## 增量 v1.6（2026-12-21）：一键部署增强（/deploy 页面只读视角）

> 依据 api-app-mgmt.md v1.8 增量 v1.8 与 admin v1.6；**可读 Action 6→9（+deployAppBackups / deployAppTaskList / deployAppTaskDetail）；负空间 19→27（+deployTemplateCreate / deployTemplateUpdate / deployTemplateDelete / deployAppUpdate / deployAppUpgrade / deployAppBackup / deployAppBackupDelete / deployAppBackupDownload）**；与 admin 共用同一 /deploy 页面组件，按角色裁剪写入口。ADR-039 设计默认，~~待用户复核~~ **用户 2026-12-21 已确认**（Gate 1 报告 05-reports/gate1-v081-B2-2026-12-20.md 第七节第 1 项）。

- **可看（与 admin 同数据同配色）**：①应用目录 16 个内置模板卡片（新增 8 个：Uptime Kuma / Vaultwarden / n8n / Ghost / Memos / Syncthing / NocoDB / FreshRSS；分类 Tag）+ 自定义模板卡片（「自定义」来源 Tag、名称 / 分类 / 简介 / 端口 / 镜像），分类筛选 NSelect 只读可用；**不渲染「新建自定义模板」「编辑」「删除」与部署按钮 / 表单弹窗**。②已部署应用表新增「镜像」列与「有新版本」orange Tag（仅 upgradeAvailable===true）；状态、访问入口、目录、端口、创建时间、日志与 admin 同。③**备份记录抽屉**（deployAppBackups，按应用 / 全部）：文件名 / 大小 / 含数据 / 含数据库 / 状态 Tag / 创建时间 / 创建人只读可见；running 5s 轮询终态即停；**不渲染「下载」「删除」按钮**。④**任务记录抽屉**（deployAppTaskList / deployAppTaskDetail）：列表列、筛选、分页与详情（概要 / 输出尾部 / 失败原因分类文案 / 关联备份）只读呈现；running 5s 轮询终态即停；无「取消」按钮。
- **负空间（新增 8 项）**：deployTemplateCreate / deployTemplateUpdate / deployTemplateDelete（自定义模板新建 / 编辑 / 删除入口与表单、强确认弹窗不渲染）；deployAppUpdate（不渲染「修改配置」按钮与 NModal）；deployAppUpgrade（不渲染「升级」按钮与强确认弹窗，「先去备份」入口随之不渲染）；deployAppBackup（不渲染「备份」按钮与 NModal）；deployAppBackupDelete（备份记录行不渲染「删除」）；**deployAppBackupDownload（备份记录行不渲染「下载」——下载仅管理员，归档内编排可能含库密码）**。只读请求上述写接口被服务端 AUTH_008 拒绝。
- **错误与空态**：只读可达的查看类错误 QD_007 / QD_017（记录或文件缺失提示并刷新）与只读提示同 admin 文案；QD_013 / QD_014 / QD_015 / QD_016 / QD_018 / QD_010 / QD_019 / QD_020 随写入口对只读不可达（负空间）。空态：暂无备份 / 暂无任务 NEmpty；无「还原」「回滚」入口（不虚构）。
- **接口覆盖自检**：9 只读 Action + 27 负空间 = 36 接口全集（v1.6 起：6 + 19 = 25 → +3 只读 +8 负空间 = 36）；路由与菜单零变化（沿用既有「一键部署」行，两角色可见）。
