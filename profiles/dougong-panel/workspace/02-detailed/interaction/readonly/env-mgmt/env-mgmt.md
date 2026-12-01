# PageSpec · env-mgmt · 只读用户（readonly）

| 属性 | 值 |
|------|-----|
| 版本 | v1.7 |
| 状态 | 稳定 |
| 最后更新 | 2026-11-30（v1.7 用户裁决落实（d）：「常用配置」页签的输入框与开关对只读角色一律置为 disabled（不可编辑），不只是没有保存按钮——v0.6.0 实况为可输入、仅隐藏保存按钮，代码阶段落；配置文件超过读取上限（1 MB）时与 admin 同样提示且不可查看；只读 Action 7、负空间 9 不变。v1.6 v0.7 迭代增量轮：C5 新版本提示只读可见 + v0.6.0 环境设置页文档补登——只读角色可进入设置页查看服务状态、常用项当前值、配置文件内容与版本列表；负空间由 7 个扩为 9 个写 Action） |
| 用户类型 | readonly |
| 唯一数据源 | 02-detailed/api/api-env-mgmt.md v1.8（本文件为 admin 视角 v1.7 的只读负空间标注文档） |

## 第 1 节 模块元信息

同 admin 视角元信息（页面/路由/数据源一致；admin 文档第 1 节）：env-list（环境列表页）与 env-detail（环境设置页）两角色均可进入；错误处理同 admin（ENV_001 通道横幅同等呈现——观测不受通道限制；**ENV_007 对只读角色可达——查看配置文件时的「文件不存在」与「文件大小超过读取上限 1 MB」（v1.7），均以只读提示呈现；ENV_008 与 AUTH_012 对只读角色不可达，因只读无保存入口**；upgrade-check 失败静默同等）。

## 第 2 节 Action 定义

| Action | 方法 | 路径 | 页面 | 说明 |
|--------|------|------|------|------|
| envList | GET | /env/env/list | env-list；env-detail 进入时同步刷新 | 环境全景只读（目录+实况+通道） |
| envUpgradeCheck | GET | /env/env/upgrade-check | env-list（卡片「有新版本可升」标记） | 新版本结论只读（v1.6 C5；查看类，ADR-018 全可看） |
| envProfile | GET | /env/env/profile | env-detail | 环境设置页概要只读（服务状态/配置文件清单/常用项当前值；v1.6 补登） |
| envConfigFile | GET | /env/env/config-file | env-detail·「配置文件」页签 | 主配置文件内容只读（v1.6 补登） |
| envVersions | GET | /env/env/versions | env-detail·「版本」页签 | 仓库版本列表 + 新版本结论只读（v1.6 补登） |
| envTaskList | GET | /env/task/list | 任务 Drawer | 任务台账只读 |
| envTaskDetail | GET | /env/task/detail | 任务 Drawer | 任务详情与输出尾部只读 |

**负空间（readonly 不可见 Action，9 个，ADR-018 矩阵逐项对应）**：

| admin Action（readonly 不注册） | api 权限矩阵 ✗ 项 | 负空间落法 |
|--------------------------------|------------------|-----------|
| envInstall | POST /env/env/install = ✗ | 卡片不渲染「安装」；设置页头部不渲染「安装」「升级到最新」；版本列表行不渲染「切换」（变更类，含指定版本切换） |
| envUninstall | POST /env/env/uninstall = ✗ | 设置页头部不渲染「卸载」 |
| envServiceStart / envServiceStop / envServiceRestart | POST /env/service/start·stop·restart = ✗ | 设置页头部操作区（启动/停止/重启按钮组）整区不渲染；v1.7：配置生效失败警示条及其「重启服务」入口对只读角色不可达（只读无保存入口，不会产生生效失败） |
| envServiceEnable / envServiceDisable | POST /env/service/enable·disable = ✗ | 头部「自启」NSwitch 不渲染（自启状态以只读 chip 呈现） |
| envSaveConfigFile | POST /env/env/save-config-file = ✗ | 「配置文件」页签不渲染「保存文件」；正文编辑框只读（v1.6 补登）；文件超过读取上限（1 MB）时与 admin 同样提示且不可查看（v1.7） |
| envSaveSettings | POST /env/env/save-settings = ✗ | 「常用配置」页签 NInput / NSwitch **一律 disabled（置为不可编辑，v1.7——不只是没有保存按钮；v0.6.0 实况为可输入、仅隐藏保存按钮，代码阶段落）**、不渲染「保存配置」（v1.6 补登） |

> 越界兜底：即使伪造请求，全局中间件 RoleRequired 拦截返回 AUTH_008；本 PageSpec 层面以不渲染保证无入口。7 只读 Action + 9 负空间 = 16 接口全集（机械核验）。

## 第 3 节 字典 Key 清单

同 admin 文档第 3 节 6 Key（env_type 九值/env_task_action/env_task_status/package_manager_family/bootstrap_status/panel_role）；状态颜色方案同（含「有新版本可升」orange——提示可行动，非告警；两角色同数据同配色）。

## 第 4 节 列表页

### 4.1 环境列表页（env-list，只读视图）— 路由 /env

- 页头通道状态条与刷新同等可用（观测能力）；「任务记录」按钮同等可用；generatedAt 呈现。
- 环境卡片（九条目）：版本 Tag、服务状态行（Node/Python 不渲染）、在途任务标记与「查看任务」全部只读呈现，三态语义同 admin（null=条目级探测失败角标 / false=未安装 / true=已装版本，⚠️A9）。
- **「有新版本可升」标记（v1.6 C5）**：与 admin 同等可见（同数据、同位置、同配色、同 title 文案）；点击卡片进入设置页后，版本页签只显示版本列表，无升级入口。
- 已装卡片可点击进入环境设置页查看（观测能力）；**「设置」按钮与「安装」按钮不渲染**（admin 专属变更入口——ADR-018 负空间）。

### 4.2 环境设置页（env-detail，只读视图）— 路由 /env/:envType（v1.6 补登）

与 admin 文档 4.2 结构一致，差异如下：

| 区块 | admin | readonly |
|------|-------|----------|
| 头部状态 chips | 版本 / 运行状态 / 自启 | **完全一致**（自启以只读 chip 呈现） |
| 头部操作区 | 启动/停止/重启 + 自启开关 + 卸载（或安装） | **整区不渲染**（9 个写 Action 负空间） |
| 「服务」页签 | 单元 / 运行 / 开机自启 | **完全一致**（只读统计） |
| 「常用配置」页签 | 可编辑行式表单 + 「保存配置」 | **NInput 与 NSwitch 一律 disabled**（v1.7：置为不可编辑，不是「能输入但不能保存」；v0.6.0 实况为可输入、仅隐藏保存按钮，代码阶段落）、**不渲染「保存配置」**；当前值与提示同等可见（含 Redis 内存上限的提示「如 256mb；填 0 表示不限制」） |
| 「配置文件」页签 | 文件下拉 + 等宽编辑框 + 「保存文件」 | 文件下拉与正文只读可见（disabled）、**不渲染「保存文件」**；文件不存在时同样提示不可用；**文件超过读取上限（1 MB）时与 admin 同样提示「文件大小超过读取上限 1 MB，无法在面板中打开」且不显示内容（v1.7）** |
| 「版本」页签 | 当前版本 + 新版本横幅 + 列表 + 升级/切换 | 当前版本、**新版本提示横幅**（upgradeAvailable=true 时）、版本列表与「当前」标记同等可见；**不渲染「升级到最新」与「切换」** |

### 4.3 任务 Drawer（只读视图）

- 历史/筛选/列表列/详情区块与 admin 一致，**含「引导」列与引导结果横幅（v1.3）**；
- 「前往数据库管理」链接 readonly 可达（数据库清单两角色可看）；「重新安装/升级」恢复指引文案呈现但按钮不渲染（变更类负空间）；
- 详情刷新按钮可用（含 running 态 5s 轮询——观测轮询非变更操作；终态跃迁触发全景/清单重拉与 upgrade-check 重拉，v1.2 / v1.6）。

## 第 5 节 表单页

无（readonly 无任何表单提交入口；admin 版「常用配置」行式表单与「配置文件」编辑框对 readonly 呈现为 disabled 控件——v1.7 明确为 disabled 而非 readonly）。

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
| 1 | Action ↔ api 接口：7 只读 Action 全映射 + 9 负空间逐项对应（16 接口全集） | ✅ 第 2 节 |
| 2 | 负空间 9 个 Action 与 ADR-018 边界矩阵逐项对应（v1.6 +2：save-config-file / save-settings；install 的 version 切换同属 envInstall 负空间） | ✅ 第 2 节 |
| 3 | 字典 Key 与池定稿同值（6 项；v1.6 零新增） | ✅ 第 3 节 |
| 4 | 实况、任务、配置内容、版本与新版本提示的观测能力与 admin 同等（ADR-018 全可看） | ✅ 4.1 / 4.2 / 4.3 |
| 5 | 只读设置页无任何写入口：头部操作区整区不渲染、常用项控件 disabled（v1.7：输入框与开关均不可编辑）、配置文件只读、版本列表无升级/切换 | ✅ 4.2 |
| 6 | v1.7 配置生效失败警示条与「重启服务」入口对只读角色不可达（无保存入口）；配置文件超过读取上限的提示两角色一致 | ✅ 第 2 节 / 4.2 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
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
