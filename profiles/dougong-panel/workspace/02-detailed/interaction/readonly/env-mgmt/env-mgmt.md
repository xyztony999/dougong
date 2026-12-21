# PageSpec · env-mgmt · 只读用户（readonly）

| 属性 | 值 |
|------|-----|
| 版本 | v1.11 |
| 状态 | 稳定（v1.10 增量 ⚠️A25 原为设计默认、待用户复核〔v0.8.1 B4〕——用户 2026-12-21 已确认（ADR-042，原条目文字保留）；v1.9 增量 ⚠️A24 为用户 2026-12-21 已确认——ADR-038；v1.8 增量 ⚠️A23 口径已于 2026-12-09 经 Gate 1 用户逐项拍板；含用户裁决增补） |
| 最后更新 | 2026-12-21（**v1.11 B5 文档同步**：env_type 十值 +postgresql（卡片十条目）；负空间 15→17（+envMajorUpgrade / envUninstallPurge——跨大版本升级与卸载并删除数据入口 admin 专属不渲染）；接口全集 33 = 15 只读 + 17 负空间 + 1；数据源 api v1.13）；2026-12-21（**Gate 1 订正，不升版本，B5 文档同步**：W-08 第 2 节越界兜底现况描述旧守卫名 RoleRequired → RequirePerm（权限键见 3.3）；W-04 同类残留核查（只读侧环境数表述十环境 / 十条目已一致）；9 节变更记录 +Gate 1 订正行）；2026-12-21（**Gate 1 订正，不升版本**：W-08 第 3 节 package_manager 改六值、第 8 节检查 1 改 15 只读 + 15 负空间 + 1 = 31、检查 2 负空间改 15、检查 3 六值；W-05 ENV_016 文案对齐；设计默认确认——用户 2026-12-21 已确认（ADR-042，原条目文字保留）；9 节变更记录 +Gate 1 订正行）；2026-12-21（v1.10 v0.8.1 B4 环境管理增强增量轮（admin v1.10 同步；数据源升 api v1.12 / prd v1.11 ⚠️A25）：只读 Action 11→15（+envPackageUpgradeCheck / envPackageTree / envConfigHistoryList / envConfigHistoryContent——检查更新/依赖树/配置历史只读可看）；负空间 14→15（+envPackageExport——导出清单不渲染）；接口全集 26→31 = 15 只读 + 15 负空间 + 1 项接口开放无入口；4.2 差异表 +配置文件历史 / 包与扩展 v1.10 只读说明）；2026-12-21（v1.9 v0.8.1 B2 PHP 多版本并存增量轮（admin v1.9 同步；数据源升 api v1.11 / prd v1.10 FR-15 ⚠️A24；ADR-038 设计默认待复核→用户 2026-12-21 已确认）：php_fpm 环境设置页新增第六页签「PHP 版本」（只读视图：版本清单 / 已装态 / 服务态 / 默认与在用标记，无安装 / 卸载入口）；只读 Action 10→11（+envPhpVersions）、负空间 12→14（+envPhpInstall / envPhpUninstall）、接口全集 23→26 = 11 + 14 + 1；已装 ≥2 时多版本切换器只读可用（切换仅改查询参数 phpVersion））；2026-12-09（v1.8 v0.7.1 环境包管理增量轮（admin v1.8 同步）：只读角色可查看「包与扩展」页签——包清单、可用管理器集、php -m 参考区、包任务台账与输出尾部（ADR-018 全可看）；只读 Action 7→10（+envPackageList / envPackageTaskList / envPackageTaskDetail）、负空间 9→12（+包安装/升级/卸载三个写 Action）；10 + 12 = 22 接口全集；**用户裁决增补（2026-12-09，不升版本）：GET /env/package/versions 对只读角色开放但只读界面无入口（随安装弹窗，负空间）——接口全集 23 = 10 只读 + 12 负空间 + 1；非 Linux 不渲染页签；代装「安装」与「其他版本」入口为负空间**。v1.7 用户裁决落实（d）：「常用配置」页签的输入框与开关对只读角色一律置为 disabled（不可编辑），不只是没有保存按钮——v0.6.0 实况为可输入、仅隐藏保存按钮，代码阶段落；配置文件超过读取上限（1 MB）时与 admin 同样提示且不可查看） |
| 用户类型 | readonly |
| 唯一数据源 | 02-detailed/api/api-env-mgmt.md v1.13（本文件为 admin 视角 v1.11 的只读负空间标注文档；含 2026-12-09 用户裁决增补） |

## 第 1 节 模块元信息

同 admin 视角元信息（页面/路由/数据源一致；admin 文档第 1 节）：env-list（环境列表页）与 env-detail（环境设置页）两角色均可进入；错误处理同 admin（ENV_001 通道横幅同等呈现——观测不受通道限制；**ENV_007 对只读角色可达——查看配置文件时的「文件不存在」与「文件大小超过读取上限 1 MB」（v1.7），均以只读提示呈现；ENV_008 与 AUTH_012 对只读角色不可达，因只读无保存入口**；**v1.8：ENV_009（包管理器不可用）与 ENV_010（包清单查询失败）对只读角色可达——「包与扩展」页签内只读提示呈现（警示条/重试，无变更入口）；ENV_011 / ENV_012 与 AUTH_012 field=packageName 对只读角色不可达，因只读无包安装/升级/卸载入口；ENV_013 与 AUTH_012 field=version 同理不可达（随安装弹窗，用户裁决增补）**；**v1.9：ENV_014（PHP 版本不受支持）与 ENV_015（版本不可卸载）对只读角色不可达——随安装 / 卸载入口（负空间）；按 phpVersion 寻址的 ENV_004 在只读界面只列已装版本（切换器选项=已装版本），正常不可达**；upgrade-check 失败静默同等）。

## 第 2 节 Action 定义

| Action | 方法 | 路径 | 页面 | 说明 |
|--------|------|------|------|------|
| envList | GET | /env/env/list | env-list；env-detail 进入时同步刷新 | 环境全景只读（目录+实况+通道） |
| envUpgradeCheck | GET | /env/env/upgrade-check | env-list（卡片「有新版本可升」标记） | 新版本结论只读（v1.6 C5；查看类，ADR-018 全可看） |
| envProfile | GET | /env/env/profile | env-detail | 环境设置页概要只读（服务状态/配置文件清单/常用项当前值；v1.6 补登） |
| envConfigFile | GET | /env/env/config-file | env-detail·「配置文件」页签 | 主配置文件内容只读（v1.6 补登） |
| envVersions | GET | /env/env/versions | env-detail·「版本」页签 | 仓库版本列表 + 新版本结论只读（v1.6 补登） |
| envTaskList | GET | /env/task/list | 任务 Drawer「环境任务」 | 任务台账只读 |
| envTaskDetail | GET | /env/task/detail | 任务 Drawer「环境任务」详情区 | 任务详情与输出尾部只读 |
| envPackageList | GET | /env/package/list | env-detail·「包与扩展」页签（v1.8） | 包/扩展清单、可用管理器集与 php -m 参考区只读（ADR-018 全可看） |
| envPackageTaskList | GET | /env/package-task/list | 任务 Drawer「包任务」（v1.8） | 包任务台账只读 |
| envPackageTaskDetail | GET | /env/package-task/detail | 任务 Drawer「包任务」详情区（v1.8） | 包任务详情与输出尾部只读（含 running 态 5s 轮询——观测轮询非变更操作） |
| envPhpVersions | GET | /env/php/versions | env-detail·「PHP 版本」页签（v1.9，仅 php_fpm） | PHP 版本清单只读（面板轨道 ∪ 发行版自带 ∪ 实况检出；已装 / 服务态 / 默认 / 在用标记；ADR-018 全可看） |
| envPackageUpgradeCheck | GET | /env/package/upgrade-check | env-detail·「包与扩展」页签工具栏「检查更新」（v1.10，只读可点——联网查询属用户主动例外） | 包更新检测结果只读（逐包可升级/无法判断/已是最新 + 最新版本 + 检查时刻；不缓存） |
| envPackageTree | GET | /env/package/tree | env-detail·「包与扩展」页签行内「依赖树」（v1.10） | 依赖树只读（truncated / note 如实降级） |
| envConfigHistoryList | GET | /env/config-history/list | env-detail·「配置文件」页签「历史版本」抽屉（v1.10） | 配置历史版本清单只读 |
| envConfigHistoryContent | GET | /env/config-history/content | env-detail·「历史版本」抽屉内容查看（v1.10） | 配置历史单版本内容只读（≤1 MB；可对照当前） |

**负空间（readonly 不可见 Action，17 个，ADR-018 矩阵逐项对应；v1.11 +2）**：

| admin Action（readonly 不注册） | api 权限矩阵 ✗ 项 | 负空间落法 |
|--------------------------------|------------------|-----------|
| envInstall | POST /env/env/install = ✗ | 卡片不渲染「安装」；设置页头部不渲染「安装」「升级到最新」；版本列表行不渲染「切换」（变更类，含指定版本切换） |
| envUninstall | POST /env/env/uninstall = ✗ | 设置页头部不渲染「卸载」 |
| envMajorUpgrade（v1.11） | POST /env/env/major-upgrade = ✗ | 「版本」页签不渲染「跨大版本升级」区块与弹窗（仅 mysql 已装环境在 admin 侧出现） |
| envUninstallPurge（v1.11） | POST /env/env/uninstall-purge = ✗ | 设置页头部不渲染「卸载并删除数据」入口与强确认弹层 |
| envServiceStart / envServiceStop / envServiceRestart | POST /env/service/start·stop·restart = ✗ | 设置页头部操作区（启动/停止/重启按钮组）整区不渲染；v1.7：配置生效失败警示条及其「重启服务」入口对只读角色不可达（只读无保存入口，不会产生生效失败） |
| envServiceEnable / envServiceDisable | POST /env/service/enable·disable = ✗ | 头部「自启」NSwitch 不渲染（自启状态以只读 chip 呈现） |
| envSaveConfigFile | POST /env/env/save-config-file = ✗ | 「配置文件」页签不渲染「保存文件」；正文编辑框只读（v1.6 补登）；文件超过读取上限（1 MB）时与 admin 同样提示且不可查看（v1.7） |
| envSaveSettings | POST /env/env/save-settings = ✗ | 「常用配置」页签 NInput / NSwitch **一律 disabled（置为不可编辑，v1.7——不只是没有保存按钮；v0.6.0 实况为可输入、仅隐藏保存按钮，代码阶段落）**、不渲染「保存配置」（v1.6 补登） |
| envPackageInstall | POST /env/package/install = ✗ | 「包与扩展」页签不渲染「安装包」按钮与安装弹窗（含弹窗内的「查看可用版本」查询）、已装包行「其他版本」、未检出 bun/pnpm 的「安装」按钮（用户裁决增补）；包清单无多选勾选框（勾选仅服务批量卸载，v1.8） |
| envPackageUpgrade | POST /env/package/upgrade = ✗ | 「包与扩展」页签包行不渲染「升级」，操作列整列不渲染（v1.8） |
| envPackageUninstall | POST /env/package/uninstall = ✗ | 「包与扩展」页签包行不渲染「卸载」、无批量操作条（v1.8） |
| envPhpInstall | POST /env/php/install = ✗ | 「PHP 版本」页签行内不渲染「安装」与「升级」（v1.9） |
| envPhpUninstall | POST /env/php/uninstall = ✗ | 「PHP 版本」页签行内不渲染「卸载」与强确认弹层（v1.9） |
| envPackageExport（v1.10） | GET /env/package/export = ✗（下载类，ADR-018 禁只读下载） | 「包与扩展」页签工具栏不渲染「导出清单」按钮（v1.10；接口越界 AUTH_008 兜底） |

> 越界兜底：即使伪造请求，全局中间件 RequirePerm（权限键见 3.3）/ 权限守卫拦截返回 AUTH_008；本 PageSpec 层面以不渲染保证无入口。**v1.11：15 只读 Action + 17 负空间 + 1 项「接口开放、只读界面无入口」（GET /env/package/versions）= 33 接口全集**（v1.10：15 + 15 + 1 = 31；v1.11 +2 负空间 与接口 31→33 机械对齐）（v1.9：11 只读 + 14 负空间 + 1 = 26；v1.8：10 只读 + 12 负空间 + 1 = 23）。

## 第 3 节 字典 Key 清单

同 admin 文档第 3 节 7 Key（**v1.11：env_type 十值 +postgresql**/env_task_action/env_task_status/package_manager_family/bootstrap_status/panel_role/**package_manager 六值〔v1.8 五值，v1.10 +pecl；包与扩展页签 manager 呈现与包任务列表管理器列〕**）；状态颜色方案同（含「有新版本可升」orange——提示可行动，非告警；两角色同数据同配色；包任务状态同 env_task_status 配色；**v1.9：PHP 版本行配色（已装 green / 未装 gray / 非面板轨道 gray Tag / 默认 blue Tag / 在用 orange Tag、null=「使用情况未知」gray）同 admin 第 3 节**；**v1.9 字典零新增**）。

## 第 4 节 列表页

### 4.1 环境列表页（env-list，只读视图）— 路由 /env

- 页头通道状态条与刷新同等可用（观测能力）；「任务记录」按钮同等可用；generatedAt 呈现。
- 环境卡片（**十条目，v1.11 +PostgreSQL**）：版本 Tag、服务状态行（Node/Python 不渲染）、在途任务标记与「查看任务」全部只读呈现，三态语义同 admin（null=条目级探测失败角标 / false=未安装 / true=已装版本，⚠️A9）。
- **「有新版本可升」标记（v1.6 C5）**：与 admin 同等可见（同数据、同位置、同配色、同 title 文案）；点击卡片进入设置页后，版本页签只显示版本列表，无升级入口。
- 已装卡片可点击进入环境设置页查看（观测能力）；**「设置」按钮与「安装」按钮不渲染**（admin 专属变更入口——ADR-018 负空间）。

### 4.2 环境设置页（env-detail，只读视图）— 路由 /env/:envType（v1.6 补登）

与 admin 文档 4.2 结构一致，差异如下：

| 区块 | admin | readonly |
|------|-------|----------|
| 头部状态 chips | 版本 / 运行状态 / 自启 | **完全一致**（自启以只读 chip 呈现） |
| 头部操作区 | 启动/停止/重启 + 自启开关 + 卸载（或安装）+ **「卸载并删除数据」（v1.11，仅 mysql）** | **整区不渲染**（11 个写 Action 负空间，含 v1.11 +envUninstallPurge） |
| 「服务」页签 | 单元 / 运行 / 开机自启 | **完全一致**（只读统计） |
| 「常用配置」页签 | 可编辑行式表单 + 「保存配置」 | **NInput 与 NSwitch 一律 disabled**（v1.7：置为不可编辑，不是「能输入但不能保存」；v0.6.0 实况为可输入、仅隐藏保存按钮，代码阶段落）、**不渲染「保存配置」**；当前值与提示同等可见（含 Redis 内存上限的提示「如 256mb；填 0 表示不限制」） |
| 「配置文件」页签 | 文件下拉 + 等宽编辑框 + 「保存文件」+「历史版本」（v1.10） | 文件下拉与正文只读可见（disabled）、**不渲染「保存文件」**；**「历史版本」按钮只读可用（v1.10）——打开历史版本抽屉，版本清单、只读内容与「与当前对比」同等可见（无恢复/导出入口——本就不提供）**；文件不存在时同样提示不可用；**文件超过读取上限（1 MB）时与 admin 同样提示「文件大小超过读取上限 1 MB，无法在面板中打开」且不显示内容（v1.7）** |
| 「版本」页签 | 当前版本 + 新版本横幅 + 列表 + 升级/切换 + **「跨大版本升级」区块（v1.11，仅 mysql 已装）** | 当前版本、**新版本提示横幅**、版本列表与「当前」标记同等可见；**不渲染「升级到最新」「切换」与「跨大版本升级」区块/弹窗**（v1.11） |
| 「包与扩展」页签（v1.8；v1.10 扩充） | manager 二级页签 + 包清单（多选/操作列）+ 安装弹窗 + 升级/卸载 + 批量操作条 + 在途任务横幅 | 包清单（包名/版本，接口原序）、**manager 二级页签与灰字说明（v1.10：php_fpm 含系统包管理器 / PECL 扩展两通道）**、php -m 参考折叠区、前端本地包名筛选、「刷新」、「包任务历史」链接与在途任务横幅（观测轮询）**同等可见**；**v1.10：「检查更新」按钮与可升级标注列只读可点、行内「依赖树」只读可用**；**不渲染「安装包」「批量安装」、多选勾选框、「升级」「升级所选」「其他版本」「卸载」「卸载所选」、「导出清单」批量操作条与未检出 bun/pnpm 的「安装」按钮**（写/下载 Action 负空间）；非 Linux 不渲染本页签（packageSupported=false，用户裁决增补）；ENV_009/ENV_010 提示同等呈现（无变更入口）；**v1.10：ENV_017（依赖树失败）/ ENV_018（检查更新失败）只读可达（只读查询提示），ENV_016（pecl 不可用/前置不足）与 AUTH_012（批量/pecl 字段）对只读不可达（随变更入口）** |
| 「PHP 版本」页签（v1.9，仅 php_fpm） | 版本清单表（版本 / 状态 / 服务 / 使用情况 / 操作列）+ 顶部提示 + 卸载强确认 NModal | 清单与列（版本、已装态、服务态、默认与非面板轨道 Tag、在用标记）与顶部提示（supported=false 提示 / 通道不可用）**同等可见**；在途任务横幅与「查看任务」同等可用；**不渲染操作列的「安装 / 升级 / 卸载」按钮与卸载强确认弹层**（负空间）；多版本切换器（已装 ≥2）只读可用——切换只改查询参数 phpVersion（当前查看的版本），不发起任何写请求 |

### 4.3 任务 Drawer（只读视图）

- 历史/筛选/列表列/详情区块与 admin 一致，**含「引导」列与引导结果横幅（v1.3）**；
- 「前往数据库管理」链接 readonly 可达（数据库清单两角色可看）；「重新安装/升级」恢复指引文案呈现但按钮不渲染（变更类负空间）；
- 详情刷新按钮可用（含 running 态 5s 轮询——观测轮询非变更操作；终态跃迁触发全景/清单重拉与 upgrade-check 重拉，v1.2 / v1.6）；
- **「包任务」类型（v1.8，admin 4.3.3）同等可见**：类型切换 NTabs、包任务筛选（环境/管理器/状态）、列表（含管理器与包名列、无「引导」列）与详情输出尾部（[pkg]/[note]/[upgrade] 注记行）全部只读呈现；running 态 5s 观测轮询同等；终态跃迁触发包清单重拉（若停留在「包与扩展」页签）；包任务详情内无任何重试/变更入口。

## 第 5 节 表单页

无（readonly 无任何表单提交入口；admin 版「常用配置」行式表单与「配置文件」编辑框对 readonly 呈现为 disabled 控件——v1.7 明确为 disabled 而非 readonly；**v1.8：admin 版包安装弹窗与卸载确认弹层对 readonly 无触发入口（「安装包」「其他版本」「安装 bun/pnpm」「卸载」按钮不渲染），弹窗本体与其中的版本查询不可达**）。

## 第 6 节 详情页

环境设置页（/env/:envType）只读可进入（v1.6 补登）；任务详情=Drawer，同 admin。

## 第 7 节 路由定义

| 路由 | 页面 | meta |
|------|------|------|
| /env | env-list | `{requiresAuth:true, title:'环境管理'}` |
| /env/:envType | env-detail | `{requiresAuth:true}`（v1.6 补登；两角色同路由，组件内按角色渲染子集） |

**侧边菜单**：环境管理（/env）同 admin（两角色同项，D-P18）；设置页不单列菜单。

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | Action ↔ api 接口：**v1.11：15 只读 Action 全映射 + 17 负空间（v1.11 +envMajorUpgrade / envUninstallPurge）逐项对应 + 1 项接口开放但只读界面无入口（GET /env/package/versions）= 33 接口全集**（v1.10：15 + 15 + 1 = 31；v1.9：11 + 14 + 1 = 26） | ✅ 第 2 节 |
| 2 | 负空间 17 个 Action 与 ADR-018 边界矩阵逐项对应（v1.6 +2；install 的 version 切换同属 envInstall 负空间；v1.8 +3：package/install·upgrade·uninstall；v1.9 +2：php/install·uninstall；v1.10 +1：package/export；**v1.11 +2：major-upgrade / uninstall-purge**） | ✅ 第 2 节 |
| 3 | 字典 Key 与池定稿同值（7 项；v1.8 +package_manager 五值；v1.9 零新增；v1.10 package_manager 六值 +pecl；**v1.11 env_type 十值 +postgresql**） | ✅ 第 3 节 |
| 4 | 实况、任务、配置内容、版本与新版本提示、**包/扩展清单与包任务（v1.8）**、**PHP 版本清单与在途任务（v1.9）**的观测能力与 admin 同等（ADR-018 全可看） | ✅ 4.1 / 4.2 / 4.3 |
| 5 | 只读设置页无任何写入口：头部操作区整区不渲染、常用项控件 disabled（v1.7：输入框与开关均不可编辑）、配置文件只读、版本列表无升级/切换、**「包与扩展」页签无安装/升级/卸载/多选（v1.8）** | ✅ 4.2 |
| 6 | v1.7 配置生效失败警示条与「重启服务」入口对只读角色不可达（无保存入口）；配置文件超过读取上限的提示两角色一致 | ✅ 第 2 节 / 4.2 |
| 7 | **v1.8 包管理负空间完整**：安装弹窗（含「查看可用版本」与「其他版本」入口）/代装「安装」按钮/卸载确认弹层（含面板依赖包加重警示弹层）对只读不可达（无触发入口）；ENV_011/ENV_012/ENV_013/AUTH_012 packageName·version 对只读不可达；ENV_009/ENV_010 只读提示与 admin 同文案；PHP 扩展「重启服务」生效提示按钮不渲染（提示文案呈现——观测信息如实） | ✅ 第 1 / 2 / 4.2 节 |
| 8 | **v1.9 PHP 版本负空间完整**：「PHP 版本」页签不渲染安装 / 升级 / 卸载按钮与卸载强确认弹层；ENV_014 / ENV_015 / AUTH_012 field=phpVersion 对只读不可达；清单、在用标记与 supported=false 提示只读呈现与 admin 同文案；多版本切换器只读可用（不发起写请求） | ✅ 第 1 / 2 / 4.2 节 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.11 | 2026-12-21 | dict_changed + content_changed | v0.8.0 已发布能力文档同步补登（admin v1.11 / api v1.13 同步；保留 v1.10 设计）：①字典 env_type 九→十值（+postgresql），环境卡片十条目；②**负空间 15→17**（+envMajorUpgrade〔「版本」页签跨大版本升级区块与弹窗不渲染〕/ envUninstallPurge〔头部「卸载并删除数据」入口与弹层不渲染〕）；15 只读 + 17 负空间 + 1 = 33 接口全集；③4.2 差异表「版本」行与「头部操作区」行同步；④第 8 节检查 1/2/3 更新；**无新增只读 Action、无路由变化** |
| v1.11（Gate 1 订正，不升版本；B5 文档同步） | 2026-12-21 | content_changed | **Gate 1 订正（05-reports/gate1-v081-B5-2026-12-20.md，用户裁定 2026-12-21）**：①**W-08**——第 2 节越界兜底现况描述旧守卫名 RoleRequired → RequirePerm（权限键见 3.3）；②**W-04**——只读侧同类九值/九环境残留核查（现为十环境 / 十条目口径，一致）；③头部最后更新同步；Action / 字段 / 负空间零变更 | 第 2 节 / 9 节 |
| v1.10（Gate 1 订正，不升版本） | 2026-12-21 | content_changed | Gate 1 订正落实（05-reports/gate1-v081-B4-2026-12-20.md，用户裁定 2026-12-21）：**W-08**——第 3 节 package_manager 改六值（+pecl）、第 8 节检查 1 改 15 只读 + 15 负空间 + 1 = 31 接口全集、检查 2 负空间改 15、检查 3 六值；**W-05**——ENV_016 build_tools_missing 文案对齐；**设计默认确认**——状态行 / 最后更新 / 增量节注 / 变更记录同步为「用户 2026-12-21 已确认」（ADR-042）；Action / 字段零变更 |
| v1.10 | 2026-12-21 | action_added + content_changed | v0.8.1 B4 环境管理增强增量轮（admin v1.10 同步；数据源升 api v1.12 / prd v1.11 / ⚠️A25 原设计默认待用户复核——用户 2026-12-21 已确认〔ADR-042，原条目文字保留〕 / FL v1.9）：①**只读 Action 11→15**（+envPackageUpgradeCheck / envPackageTree / envConfigHistoryList / envConfigHistoryContent）；②**负空间 14→15**（+envPackageExport——导出清单不渲染）；15 只读 + 15 负空间 + 1 项接口开放无入口 = 31 接口全集；③字典 package_manager 五→六值（+pecl；第 3 节引 admin 第 3 节同步）；④4.2 差异表「配置文件」行 +历史版本抽屉只读可用、「包与扩展」行 +检查更新/依赖树/pecl 通道/导出负空间；⑤第 1 节/第 8 节错误与负空间注记补充 |
| v1.9 | 2026-12-21 | action_added + content_changed | v0.8.1 B2 PHP 多版本并存增量轮（admin v1.9 同步；数据源升 api v1.11 D-33~D-36 / prd v1.10 FR-15 ⚠️A24〔ADR-038 设计默认，用户 2026-12-21 已确认〕 / FL v1.8）：①**只读 Action 10→11**（+envPhpVersions——「PHP 版本」页签清单只读）；②**负空间 12→14**（+envPhpInstall / envPhpUninstall——「PHP 版本」页签不渲染安装 / 升级 / 卸载按钮与卸载强确认弹层）；11 只读 + 14 负空间 + 1 项接口开放无入口 = 26 接口全集；③字典零新增（第 3 节配色注 +PHP 版本行）；④第 1 节错误处理：ENV_014 / ENV_015 只读不可达、按 phpVersion 寻址的 ENV_004 正常不可达；⑤4.2 差异表 +「PHP 版本」页签行（含多版本切换器只读可用）；第 8 节检查 1/2/3/4 修订 +第 8 项（PHP 版本负空间完整）。**路由不变**；越界兜底 AUTH_008 同口径 |
| v1.8 | 2026-12-09 | action_added + dict_changed + content_changed | v0.7.1 环境包管理增量轮（数据源升 api v1.9；admin v1.8 同步；d0-clarification-v071-env-packages-2026-12-09.md ⚠️ 待 Gate 1 拍板）：①**只读 Action 7→10**（+envPackageList〔「包与扩展」页签包清单/可用管理器集/php -m 参考区只读〕/+envPackageTaskList / envPackageTaskDetail〔任务 Drawer「包任务」类型只读，含 running 态 5s 观测轮询〕）；②**负空间 9→12**（+envPackageInstall / envPackageUpgrade / envPackageUninstall——「安装包」按钮与安装弹窗、包行操作列（升级/卸载）、多选勾选框与批量操作条全部不渲染）；10 + 12 = 22 接口全集；③字典 6→7（+package_manager 五值）；④第 1 节错误处理：ENV_009/ENV_010 只读可达、ENV_011/ENV_012/AUTH_012 packageName 不可达；⑤4.2 差异表 +「包与扩展」页签行、4.3 +「包任务」类型只读呈现、第 5 节弹窗不可达注记、第 8 节计数修订 +第 7 项（包管理负空间完整）。**路由不变**；越界兜底 AUTH_008 同口径；**Gate 1 订正（不升版本，2026-12-09）**：包任务只读 Action 路径改 /env/package-task/*（三段式，随 api v1.9） |；**用户裁决增补（不升版本，2026-12-09）**：GET /env/package/versions 对只读角色开放但只读界面无入口（随安装弹窗，负空间）——接口全集 23 = 10 只读 + 12 负空间 + 1；未检出 bun/pnpm 的「安装」与已装包「其他版本」入口为负空间；非 Linux 不渲染页签
| v1.0 | 2026-11-16 | initial | 首次生成：只读视角 1 页面（环境卡片只读 + 任务 Drawer）+ 3 只读 Action + 7 负空间标注 |
| v1.1 | 2026-11-17 | content_changed | 数据源升 api v1.1（admin v1.1 同步）：卡片七条目（+MongoDB）+ 实况三态只读语义同 admin（⚠️A9）；字典 env_type 七值（第 3 节引用 admin 第 3 节自动同步） |
| v1.2 | 2026-11-17 | content_changed | v0.1.4 反馈第 1 项同步：任务详情终态跃迁触发环境全景与任务清单重拉（readonly 观测语义同 admin v1.2 4.3，无新增 Action/路由） |
| v1.3 | 2026-11-17 | dict_changed + content_changed | 安装后配置就绪增量同步（数据源升 api v1.2，admin v1.3）：字典 +bootstrap_status（6 Key）；任务列表「引导」列与详情引导结果横幅只读呈现（ADR-018 全可看）；「前往数据库管理」链接可达；「重新安装/升级」恢复按钮负空间不渲染；3 只读 Action + 7 负空间不变 |
| v1.4 | 2026-11-19 | dict_changed + content_changed | Node 环境增量同步（数据源升 api v1.3，admin v1.4）：字典 env_type 七值→八值（+node）；卡片八条目（+Node.js）；Node 服务状态/自启 null 不渲染（运行时型 ⚠️A17）；Node 安装/升级/卸载入口 readonly 负空间不渲染；3 只读 Action + 7 负空间不变 |
| v1.5 | 2026-11-20 | dict_changed + content_changed | Python 环境增量同步（数据源升 api v1.4，admin v1.5）：字典 env_type 八值→九值（+python）；卡片九条目（+Python）；Python 服务状态/自启 null 不渲染；venv/pip 能力位只读呈现；Python 安装/升级/卸载入口负空间不渲染；3 只读 Action + 7 负空间不变 |
| v1.5a | 2026-11-23 | content_changed | 宝塔式重组登记（ADR-033，api v1.5 D-20 ⚠️A19）：**界面零变更**——安装或升级 Node 时面板会连带安装 PM2 并注册其开机自启（尽力而为），结果只出现在任务详情的输出区；Action、字典、负空间均不变 |
| v1.6 | 2026-11-30 | action_added + content_changed + 路由新增 | v0.7 迭代增量轮（数据源升 api v1.6；admin v1.6 同步）：①只读 Action 3→7（+envProfile / envConfigFile / envVersions〔v0.6.0 环境设置页补登〕/+envUpgradeCheck〔C5〕）；②新路由 /env/:envType 只读可进入——设置页只读视图：头部状态 chips、「服务」统计、常用项当前值（控件只读）、配置文件内容（只读）、版本列表与新版本提示横幅；③负空间 7→9（+envSaveConfigFile / envSaveSettings）；envInstall 负空间覆盖「升级到最新」「切换」；④「有新版本可升」卡片标记同等可见、无升级入口 |
| v1.7 | 2026-11-30 | content_changed（用户裁决落实 d，代码阶段落；admin v1.7 同步） | 对 v0.6.0 已发布环境设置页的设计补全（数据源升 api v1.7 / prd v1.8；用户裁决 2026-11-30）。**只读 Action 7、负空间 9 均不变**：①「常用配置」页签的 NInput / NSwitch 对只读角色一律 disabled（置为不可编辑，不只是没有保存按钮——v0.6.0 实况为可输入、仅隐藏保存按钮），第 2 节负空间行与第 4.2 节差异表同步；②配置文件超过读取上限（1 MB）时与 admin 同样提示且不显示内容（ENV_007 对只读角色可达，第 1 节同步）；③第 8 节 +第 6 项（生效失败警示条与「重启服务」入口对只读不可达）；**Gate 1 订正（不升版本）**：唯一数据源指针 api v1.7→v1.8（W-01/W-10） |

> FX 质量清单说明：FX-001~FX-141 逐条清单文件未随引擎 payload 发布（全仓先例），本节按分册 9 节结构逐节落实，并以第 8 节全局一致性自查替代可机械执行部分；全量 141 项留待 Gate 1 validation 执行。

## 增量 v1.10（2026-12-21）：v0.8.1 B4 环境管理增强（只读视角）

> 依据 prd-env-mgmt.md v1.11、api-env-mgmt.md v1.12 与 admin PageSpec v1.10。本节是权威增量；第 2 / 3 / 4.2 / 8 / 9 节已同步（标 v1.10）。⚠️A25 **原为设计默认、待用户复核**——**用户 2026-12-21 已确认**（ADR-042，原条目文字保留）。

- **新增只读（4 个 GET Action）**：envPackageUpgradeCheck（包与扩展页签「检查更新」——两角色可点，用户主动；逐包可升级/无法判断/已是最新 + 最新版 + checkedAt；不缓存）；envPackageTree（行内「依赖树」——只读树，truncated/note 如实降级）；envConfigHistoryList / envConfigHistoryContent（配置文件页签「历史版本」抽屉——清单与单版本只读内容，可「与当前对比」，≤1 MB）。
- **负空间（+1）**：envPackageExport——「导出清单」按钮不渲染（get /env/package/export 为下载类，只读用户无权限，服务端 AUTH_008 兜底）；既有包变更入口负空间不变（另见「安装包」「批量安装」「升级」「升级所选」「其他版本」「卸载」「卸载所选」与多选勾选框均不渲染）。
- **只读可见性补充**：php_fpm「包与扩展」页签显示两个二级通道（系统包管理器 / PECL 扩展）清单；只读用户可触发「检查更新」（联网查询属用户主动例外语义，与只读角色既有只读查询口径一致）；ENV_017 / ENV_018 只读可达（只读提示 + 重试/原因）；ENV_016 / AUTH_012（packageNames / pecl 字段）随写入口不可达；保存响应 historyRecorded=false 提示对只读不可达（无保存入口）。
