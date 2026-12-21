# PageSpec · 系统监控（monitoring） · 管理员（admin）

| 属性 | 值 |
|------|-----|
| 版本 | v1.5 |
| 状态 | 稳定 |
| 最后更新 | 2026-12-21（**B5 文档同步注记，不升版本**：既有 6 条非三段式/两段式路径保留不改名——api v1.5 3.1；权限键 monitoring.view / monitoring.manage 内置角色等价；无 Action/界面变化）；2026-12-21（**Gate 1 订正，不升版本**：W-01 6.2「设备」下拉数据源=GET /monitoring/history/retention 响应 devices:{disk,net}（api v1.5 additive）、进入历史页拉取一次 historyRetention（I-02 轮询纪律补充）；I-01 Card C-1 成功提示 niceBefore 取数说明（api process/priority 响应 additive +niceBefore）；W-08③ 第 3 节 panel_role 行「本模块两角色无视图差异」旧口径修订（v1.5 起变更面有差异，与第 8 节检查 4 及 readonly v1.3 对齐））；2026-12-20（v1.5 v0.8.1 B1 增量——监控历史落库、告警通知渠道、进程优先级：Action 4→22（+layout 两接口补登、告警规则 / 告警查看五接口补登、通知渠道六接口、发送记录、历史保留两接口、进程结束补登与优先级）；概览页 +告警横幅、页头「告警规则 / 通知渠道 / 发送记录」三入口（Drawer）、TOP 进程卡 +nice 列与行内「调整优先级 / 结束进程」；趋势页 +长窗口（近 7 天 / 近 30 天 / 自定义）、分设备查看、数据起点文案改为落库起点、「历史保留设置」入口；字典 +alert_metric / alert_event_kind / notify_channel_type / notify_send_status / notify_event_kind / process_signal，metric_window +三值；数据源 api-monitoring.md v1.5，ADR-034 / ADR-036 设计默认待复核；补登项的界面以 v0.8.0 实现为准、完整对齐归 B5）；2026-12-15（v1.4 概览可添加说明卡和快捷入口；v1.3 对话框改为固定宽度并去掉底部说明）；2026-12-10（v1.2 三栏拆卡+概览自定义〔api v1.3，布局按用户存库迁移 028〕）；2026-11-30（v1.1 v0.7 迭代增量：C4 多网卡明细——实时快照 Card B 网络区块增加「网卡明细」表；零新 Action、零新字典） |
| 用户类型 | admin（readonly 视角为本视角的子集：观测面两角色一致；**v1.5 起本模块有变更类操作**〔告警规则 / 通知渠道 / 进程结束与优先级 / 历史保留天数〕，readonly 无这些入口，差异见 readonly 文档） |
| 唯一数据源 | 02-detailed/api/api-monitoring.md v1.5 |
| 组件体系 | Vue 3 + Naive UI + **echarts**（趋势折线图；栈 profile 为 go-vue3〔**2026-11-30 订正**：原写「无激活栈 profile」，与 profile 已激活 go-vue3 的现状不符〕，该栈规范未定义 Scm* 组件体系，组件选型为 Naive UI + echarts；echarts 为 idea.md §5.3 前端关键组件材料给定选型；**v1.5** 弹窗表单加 NDrawer / NModal / NForm / NFormItem / NInput / NInputNumber / NSwitch / NRadioGroup / NDatePicker / NPopconfirm / NTabs） |
| 确认方式 | headless run：7 项交互确认依据 D3 契约（api-monitoring.md D-01/D-03/D-04/D-08/D-09 + v1.5 D-10~D-19、I-10~I-19）+ ADR-034/ADR-036/ADR-018 + ⚠️A12/A13 + FL v1.2 推导，标注于各节 |

## 第 1 节 模块元信息

| 项 | 值 | 确认依据 |
|----|-----|---------|
| 模块编码 | monitoring（域前缀 /monitoring） | api 文档 3.1 |
| 业务类型 | **工具类 + 配置类并存（诚实标注，v1.5 修订）**：metric / system_info 为只读观测投影（工具类——环形缓冲 + v1.5 落库历史，ADR-034 取代 ADR-014）；**v1.5 起有变更类对象与操作**：告警规则（配置单据，启用为布尔标记）、通知渠道（配置单据，内嵌机密值对象，ADR-036）、发送记录（只追加台账，结果标注非状态机）、历史保留设置（单行配置）、进程结束 / 优先级调整（动作语义，作用对象为系统进程实况，无聚合根）；无审批状态机、无 MQ | api 1.4/4.x；domain-model.md monitoring 域 |
| 页面类型 | **hybrid + 弹窗形态**（监控概览 = 快照/TOP/系统信息多独立区块组合；趋势页 = 参数交互 + echarts 图表集成；**v1.5**：告警规则 / 通知渠道 / 发送记录为页头入口打开的 Drawer，优先级调整 / 结束进程 / 历史保留设置为 Modal——不建独立路由列表页或表单页） | 分册 2.2「详情页多个独立区块组合→hybrid」+「第三方组件深度集成」 |
| UI 框架 | Naive UI（NSelect/NButton/NDataTable/NAlert/NTag/NEmpty/NProgress/NDescriptions；v1.5 +NDrawer/NModal/NForm/NInput/NInputNumber/NSwitch/NRadioGroup/NDatePicker/NPopconfirm）+ echarts（折线图，connectNulls=false） | 栈版本表 + idea.md §5.3 |
| 状态管理 | Pinia：monitorStore（latestSnapshot/trendData/trendParams/systemInfo/pollTimers；**v1.5** +alertRules/activeAlerts/alertEvents/notifyChannels/notifyLogItems/notifyLogTotal/retention/ruleDrawer/channelDrawer/logDrawer/priorityModal/signalModal/retentionModal 态与 inFlight）；枚举常量 store（与 account-auth 共用 enums.ts） | 栈版本表 |
| 错误处理 | 统一拦截器按 api 3.4 code 分流：AUTH_001/002→跳登录（复用全局拦截器）、MON_001/002/003→「查询参数非法」兜底提示（正常 UI 由枚举选择器约束不会触发）、MON_004→空态「监控数据初始化中」内联提示（轮询不停止）；网络失败→保留上次数据 + 「连接中断」角标，恢复后自动续更；**v1.5**：MON_005→warning「告警规则不存在」+ 关闭规则表单 + 重拉 alertRuleList、MON_006→warning「不能对该进程执行此操作」、MON_007→warning「结束进程失败：{原因}」、MON_008→warning「告警规则最多 20 条，请先删除不再需要的规则」、MON_009→warning「通知渠道不存在」+ 关闭渠道表单 + 重拉 notifyChannelList、MON_010→warning「通知渠道最多 10 条」、MON_011→渠道名称字段错误「名称已存在」、MON_012→warning「不能调整该进程的优先级」、MON_013→warning「优先级调整失败：{原因}」；AUTH_012 逐字段错误呈现在对应 NFormItem 下（如 config.url「地址必须以 https 开头」） | api 3.4 + D-08；v1.5 MON_005~013 |

## 第 2 节 Action 定义（与 API 一一对应）

| Action | 方法 | 路径 | 页面 | 权限 | CSRF |
|--------|------|------|------|------|------|
| metricsSnapshot | GET | /monitoring/metrics/snapshot | monitoring（快照 Card + TOP 进程 Card，processes 同源同响应） | admin+readonly | —（GET） |
| metricsHistory | GET | /monitoring/metrics/history | history（趋势 Card） | admin+readonly | —（GET） |
| processesTop | GET | /monitoring/processes/top | （独立契约保留，监控概览页默认用快照内 processes；panel-core 仪表盘单取时经此 Action） | admin+readonly | —（GET） |
| systemInfo | GET | /monitoring/system/info | monitoring·系统信息 Card | admin+readonly | —（GET） |
| layoutGet（v1.5 补登） | GET | /monitoring/layout | monitoring·进入页面拉取自己的概览布局（v1.2 功能的接口登记） | admin+readonly | —（GET） |
| layoutSave（v1.5 补登） | POST | /monitoring/layout | monitoring·概览自定义对话框（防抖 500ms 写入） | admin+readonly | ✓ |
| alertRuleList（v1.5 补登） | GET | /monitoring/alert/rules | monitoring·告警规则 Drawer | admin+readonly（readonly 只看清单） | —（GET） |
| alertList（v1.5 补登） | GET | /monitoring/alerts | monitoring·页面级告警横幅 + 告警规则 Drawer「最近告警」区 | admin+readonly | —（GET） |
| alertRuleCreate（v1.5 补登） | POST | /monitoring/alert/rule/create | monitoring·告警规则 Drawer·表单（新建） | admin | ✓ |
| alertRuleUpdate（v1.5 补登） | POST | /monitoring/alert/rule/update | monitoring·告警规则 Drawer·表单（编辑） | admin | ✓ |
| alertRuleDelete（v1.5 补登） | POST | /monitoring/alert/rule/delete | monitoring·告警规则 Drawer·操作列 | admin | ✓ |
| processSignal（v1.5 补登） | POST | /monitoring/process/signal | monitoring·TOP 进程卡·行内「结束进程」Modal | admin | ✓ |
| processPriority（v1.5） | POST | /monitoring/process/priority | monitoring·TOP 进程卡·行内「调整优先级」Modal | admin | ✓ |
| historyRetention（v1.5） | GET | /monitoring/history/retention | history·**进入页面拉取一次**（retentionDays 与 devices 设备清单的数据源——Gate 1 订正 W-01/I-02）+「历史保留设置」Modal（打开即拉取） | admin+readonly | —（GET） |
| historyRetentionUpdate（v1.5） | POST | /monitoring/history/retention-update | history·「历史保留设置」Modal·保存 | admin | ✓ |
| notifyChannelList（v1.5） | GET | /monitoring/notify-channel/list | monitoring·通知渠道 Drawer | admin+readonly | —（GET） |
| notifyChannelDetail（v1.5） | GET | /monitoring/notify-channel/detail | monitoring·通知渠道 Drawer·表单（编辑态打开时回填） | admin+readonly | —（GET） |
| notifyChannelCreate（v1.5） | POST | /monitoring/notify-channel/create | monitoring·通知渠道 Drawer·表单（新建） | admin | ✓ |
| notifyChannelUpdate（v1.5） | POST | /monitoring/notify-channel/update | monitoring·通知渠道 Drawer·表单（编辑） | admin | ✓ |
| notifyChannelDelete（v1.5） | POST | /monitoring/notify-channel/delete | monitoring·通知渠道 Drawer·操作列 | admin | ✓ |
| notifyChannelTest（v1.5） | POST | /monitoring/notify-channel/test | monitoring·通知渠道 Drawer·操作列「发送测试消息」 | admin | ✓ |
| notifyLogList（v1.5） | GET | /monitoring/notify-log/list | monitoring·发送记录 Drawer | admin+readonly | —（GET） |

> S7 一致性：22 Action 与 api-monitoring.md v1.5 的 22 接口一一对应（一接口一 Action，无未覆盖接口、无虚构接口）。计数：api 矩阵 22 = v1.4 止 6（snapshot / history / processes-top / system-info / layout GET / layout POST）+ 补登 6（alert/rules、alerts、alert/rule 三写、process/signal）+ v1.5 新增 10（process/priority、history/retention 2、notify-channel 6、notify-log/list）；本文档 v1.4 只登记 4 个 Action，layout 两接口随 v1.2 功能落地未入表——本轮补登，故本表新增 18 行（补登 8 + 新增 10）。写接口 11 个（layoutSave 两角色保存自己的视图偏好；其余 admin 专属）均带 CSRF。`processesTop` 在监控概览页默认不单独调用（api 4.1.4：快照响应已含 processes，一次轮询取全避免错拍），该 Action 作为独立契约保留——前端 Action 注册表登记但不入默认轮询序列，供仪表盘/后续页面单取。

**轮询纪律**（确认项 2/7 交叉，api D-01 契约的前端落法）：

| Action | 轮询策略 |
|--------|---------|
| metricsSnapshot | 3s 固定间隔（=采样周期 ⚠️A12，D-01）；`document.hidden` 时暂停、恢复可见立即拉取一次；页面卸载清理定时器 |
| metricsHistory | **无自动轮询**——仅在进入页面/切换窗口/维度/口径/点击「刷新」时拉取（D-01 原文「趋势仅在切换窗口/维度时拉取一次」）；手动刷新按钮为唯一主动重拉入口 |
| systemInfo | 进入页面拉取一次 + 60s 慢轮询（运行时长与准静态信息的合理刷新粒度；前端节流决策，不违反 D-01——D-01 仅约束快照/趋势） |
| processesTop | 不轮询（同源快照；见上） |
| alertList（v1.5 补登） | 概览页可见时 10s 轮询（页面级告警横幅；前端节流决策——D-01 仅约束快照/趋势，告警判定随采样周期进行，10s 足以及时呈现）；`document.hidden` 暂停；页面卸载清理 |
| alertRuleList / notifyChannelList / historyRetention（v1.5） | 无自动轮询——Drawer / Modal 打开、写操作成功后重拉；通知渠道表单「绑定规则」下拉复用 alertRuleList 结果；**historyRetention 另在进入 history 页时拉取一次（Gate 1 订正 I-02）——取 retentionDays 供自定义范围上限（跨度 ≤ min(保留天数, 365 天)）与 dataStart「保留 {retentionDays} 天」文案使用；该响应同时下发 devices:{disk,net} 设备清单，作 6.2「设备」下拉的数据源（Gate 1 订正 W-01，api v1.5 additive）** |
| notifyLogList（v1.5） | 无自动轮询——Drawer 打开 / 筛选变更 / 手动刷新时拉取；「发送测试消息」返回后重拉一次（测试消息必写一条记录） |

## 第 3 节 字典 Key 清单

| Key | 取值（=01-solution/04-business-enum.md 定稿） | 用途 |
|-----|--------------------------------------------|------|
| metric_window | last_1h / last_24h / last_7d / last_30d / last_custom（v1.5 扩三值） | 趋势窗口下拉（默认 last_1h；last_custom 时显示日期范围选择） |
| metric_dimension | cpu / memory / disk / network / load | 趋势维度下拉（默认 cpu） |
| metric_scope | total / per_core | CPU 口径下拉（默认 total；仅 dimension=cpu 时渲染，D-04 条件显隐） |
| alert_metric（v1.5 补登） | cpu / mem / disk / load | 告警规则表单「指标」下拉与规则清单 Tag（显示名：CPU 使用率 / 内存使用率 / 磁盘使用率 / 1 分钟负载） |
| alert_event_kind（v1.5 补登） | open / close | 「最近告警」事件列表类型 Tag（触发 / 解除） |
| notify_channel_type（v1.5） | smtp / webhook / wecom / dingtalk / feishu / telegram | 通知渠道表单「类型」下拉与渠道清单 Tag（显示名：邮件 / Webhook / 企业微信 / 钉钉 / 飞书 / Telegram）；决定表单字段显隐（按类型字段矩阵，6.1.2） |
| notify_send_status（v1.5） | success / failure | 发送记录状态列 dict + colorTag（筛选下拉同源） |
| notify_event_kind（v1.5） | alert / recover / test | 发送记录「事件」列 dict（筛选下拉同源；显示名：告警 / 恢复 / 测试） |
| process_signal（v1.5 补登） | term / kill | 结束进程 Modal 方式单选（显示名：温和结束 / 强制结束） |
| panel_role | admin / readonly | 菜单可见性判定（authStore 复用；~~本模块两角色无视图差异~~ **Gate 1 订正 W-08③**：v1.5 起观测面两角色一致、**变更面有视图差异**——告警规则增删改 / 通知渠道增删改与测试 / 进程结束与优先级 / 保留天数修改为 admin 专属，readonly 子集视角见第 8 节检查 4 与 readonly 文档 v1.3 负空间 10 项） |

**数据源规范偏差声明**（同 account-auth/panel-core 先例）：不实现 `POST /{domain}/dict/batch`（分册 3.6）——枚举全部固定值，字典由前端 TS 常量提供（enums.ts 单一事实源，共用同一文件）。此偏差为设计决策，待 Gate 1 复核。

**状态颜色方案**：metric/system_info 均为数值/文本投影，无状态机无生命周期（api 4.1.2/4.2.2）。partial=true（趋势窗口存在缺失）用 NTag orange「窗口内存在缺失时段」表达（数据完整性提示而非业务状态）。**v1.5 结果标注颜色**（一次性结果标注，非状态机）：notify_send_status=success → green、failure → red；notify_event_kind=alert → red、recover → green、test → gray；alert_event_kind=open → red、close → green；告警规则与通知渠道 enabled → green / gray。数值严重程度着色（如 CPU 高占用红色）仍**不做**——是否告警以规则为准，由告警横幅与规则清单表达，不给数值自行着色（原「告警为非目标」〔PRD OUT-2〕口径随 prd-monitoring.md v1.3 翻转——告警规则与通知渠道移入范围，ADR-036）。

**度量单位格式化**（api D-02 的前端落法）：bps→自适应 B/s、KB/s、MB/s（1024 进制，1 位小数）；bytes→自适应 B/MB/GB/TiB 同法；percent→原值 +「%」；uptimeSeconds→「N 天 N 小时 N 分钟」（≥2 级粒度）；时间戳 ts→本地时区展示（接口原值 ISO-8601 UTC 不改写）。

## 第 4 节 列表页

本模块**无独立路由台账列表页**：metric 为时序观测数据（环形缓冲 + v1.5 落库历史，ADR-034），无 CRUD 台账场景——不虚构列表页。**v1.5 修订**：模块内出现三类台账与一类行内操作，均以弹窗形态承载、不建独立路由——①告警规则清单（Drawer 内表格 + 操作列：编辑 / 删除）；②通知渠道清单（Drawer 内表格 + 操作列：发送测试消息 / 编辑 / 删除，状态列启停开关）；③发送记录（Drawer 内分页筛选表，只读）；④TOP 进程表 v1.5 起有行内操作列（调整优先级 / 结束进程，admin；PRD OUT-3 翻转——进程结束与 nice 值调整移入）。交互确认第 4 项 operList 判定由 N/A 改为 **弹窗内 operList + TOP 进程行内 operList**；网卡明细表仍无操作列（网络配置不在范围，PRD OUT-9）。

## 第 5 节 表单页

本模块**无独立路由表单页**（v1.5 修订）：写接口均为动作接口即时生效，表单取弹窗形态——告警规则表单（Drawer 内嵌 NForm，4 字段）、通知渠道表单（Drawer 内嵌 NForm，字段按类型动态显隐）、优先级调整 Modal、历史保留设置 Modal；交互确认第 5 项判定为 **弹窗表单**。趋势查询参数（window/dimension/scope/device/from/to）为**查询条件**而非表单字段（无提交、无持久化、切换即查），定义见第 6 节 6.2 控件条。

## 第 6 节 详情页（展示页，hybrid）

### 6.1 监控概览（monitoring）— 路由 /monitoring

**三栏布局与概览自定义（v1.2，api v1.3）**：四张信息卡（算力/存储与网络/系统信息/TOP 进程）三栏等宽排布（≤1100px 两栏、≤720px 单列）；页头「自定义」开固定宽度对话框（约 480px，内容超出时在框内滚动，不铺满屏幕）——卡片拖拽排序（HTML5 原生 DnD，上移/下移按钮为键盘/触屏兜底）与显隐开关、统计条模块入口（网站/数据库/容器/项目/环境）显隐开关；布局按用户存库（GET/POST /monitoring/layout，迁移 028 user_pref），改完即写入（防抖 500ms），对话框内不展示这句说明。同一列表可添加说明卡（标题必填、正文可空）和快捷入口（从约定页面里选一个），与系统卡一起排序、隐藏或删除；TOP 进程卡条数选择 10/25/50（快照同源切片，TopN 10→50）。入口隐藏≠权限变更（仅视图层）。

**页头工具条（v1.5）**：「告警规则」「通知渠道」「发送记录」三个文字按钮（两角色可见，readonly 打开为只读视角），与既有「自定义」入口同排；告警横幅位于工具条之下、卡片之上。

**权限**：观测面 admin+readonly 完全一致（ADR-018 全可看）；**v1.5 变更面 admin 专属**（告警规则增删改、通知渠道增删改与发送测试、进程结束与优先级调整、历史保留天数；readonly 可看规则 / 渠道 / 发送记录清单与保留天数——api 3.3 矩阵 10 个 ✗ 项，负空间见 readonly 文档）。

**页面级横幅**（每次 metricsSnapshot 刷新后计算；告警横幅随 alertList 轮询）：

| 条件 | 展示 |
|------|------|
| activeAlerts.length>0（v1.5，alertList 10s 轮询） | 顶部 NAlert error「当前有 {n} 项告警」+ 逐条「{message}（自 {since 相对时间} 起）」；可展开「最近告警」事件列表（≤200 条，触发 / 解除成对；面板重启后清空属如实状态）；无告警不渲染 |
| snapshot.degraded=true | NAlert type=info「本轮部分指标采集失败，缺失项暂不显示，不影响其他指标」（api D-08：不虚构数据） |
| snapshot.ts 滞后 > 6s（2×采样周期）或网络失败 | 顶角 NTag「数据滞后/连接中断」(orange)，恢复后自动消失（轮询不停，api D-01） |
| AUTH_002 | 全局拦截器跳登录（非本页处理） |

#### Card A 系统信息（systemInfo）

| 元素 | 组件 | 说明 |
|------|------|------|
| 发行版 | NDescriptions 只读项 | data.distro（本地原样展示） |
| 内核版本 | NDescriptions 只读项 | data.kernel |
| 主机名 | NDescriptions 只读项 | data.hostname |
| 运行时长 | NDescriptions 只读项 | data.uptimeSeconds 按 D-02 格式化（「N 天 N 小时」） |
| 部分失败提示 | 逐项「暂不可用」灰字 | data.errors[] 存在时：对应字段显示「暂不可用」，NDescriptions 下方内联列出失败原因（api D-08：errors 置空标注，不虚构默认值） |

60s 慢轮询（第 2 节纪律）；无操作按钮。

#### Card B 实时快照（metricsSnapshot，3s 轮询）

| 区块 | 组件 | 数据映射（api snapshot 响应） |
|------|------|--------------------------|
| CPU | 大数字（totalPercent +「%」）+ 分核横向迷你条组（NProgress perCore[]，每核一条） | cpu.totalPercent / cpu.perCore[] |
| 内存 | NProgress 环形（usedPercent）+ 已用/总量文本（bytes 格式化） | memory.usedPercent / usedBytes / totalBytes |
| 磁盘容量 | 每挂载点一行：mount 名 + NProgress（used/total）+ 用量文本 | disk.capacity[]{mount,totalBytes,usedBytes} |
| 磁盘 IO | 读/写速率数字（bps 格式化，↑read ↓write 双色） | disk.ioReadBps / ioWriteBps |
| 网络 | 上行/下行速率数字（↑up ↓down 双色，bps 格式化）；其下为「网卡明细」表（v1.1，见 Card B-1） | net.upBps / downBps（合计 = 网卡明细各行有值项之和，api I-09） |
| 负载 | 三个数字（1m/5m/15m） | load.l1 / l5 / l15 |

每次刷新整卡替换数据（无增量动画——3s 节拍下数字直更即为「实时感」，echarts 不用于快照区避免重绘开销）。

#### Card B-1 网卡明细（v1.1，C4 多网卡明细；数据随 Card B 同一 metricsSnapshot 响应）

| 元素 | 组件 | 数据映射（api snapshot 响应 net.interfaces[]） |
|------|------|----------------------------------------------|
| 明细表 | 紧凑表格（NDataTable size=small；列：网卡 / 上行 / 下行） | 每行一块网卡：name（等宽字体）、↑upBps（bps 格式化）、↓downBps（bps 格式化）；rowKey=name——接口已按名称稳定排序，前端按 key 原位更新，3s 刷新不跳行 |
| 单格空值 | 该格显示「—」 | 该网卡 upBps / downBps 为 null（新加入网卡首轮无基线、计数回绕、单块网卡回采失败——api D-09，不虚构 0） |
| 空清单 | 只显示合计行，不渲染明细表 | interfaces=[]（没有可列示的网卡） |
| 整轮失败 | 合计与明细均显示「—」 | interfaces=null 且 upBps/downBps=null（采集失败横幅由页面级 degraded 横幅承载，api D-08） |
| 说明 tooltip | 明细表标题旁 info 图标，文案「默认只列物理网卡；回环、容器与网桥等虚拟接口不计入」（「默认」对应 api D-09 回退规则：物理判定一块网卡都没有时按名称规则列示） | 常量文案（api D-09 所列网卡口径；PRD OUT-9） |

呈现约束：明细表**无操作列、无排序控件、无分页**（网卡启停与地址配置不在产品范围，PRD OUT-9——负空间声明）；行数以实际网卡数为准（通常 1~4 块），超过 8 行时限高滚动，不把概览页撑高；网卡热插拔后行随下一轮响应自动增减，不做动画提示。

#### Card C TOP 进程（快照同源 processes[]）

| 列 | 类型 | 说明 |
|----|------|------|
| PID | text | processes[].pid |
| 进程名 | text | processes[].name（超长截断 + tooltip，截断长度前端样式决策） |
| CPU % | amount 样式（右对齐，无 currency） | cpuPercent（降序展示，api I-06 已排序） |
| 内存 | 右对齐 | memBytes（bytes 格式化） |
| 优先级（v1.5） | text（右对齐） | processes[].nice（原值，如「0」「10」「-5」；null →「—」） |
| 操作（v1.5，admin） | action | 行内「调整优先级」「结束进程」两个文字按钮，仅 canSetPriority / canKill 为 true 的行渲染（pid ≤ 1 与面板自身不渲染，api 4.7）；readonly 整列不渲染 |

NDataTable ≤10 行（v1.2 起条数可选 10/25/50）、无分页、无排序控件（服务端已排序）；**v1.5：admin 有操作列（第 4 节），readonly 无操作列**；数据随 Card B 同一 metricsSnapshot 响应刷新（不同步二次请求）。

#### Card C-1 调整优先级 Modal（v1.5，processPriority；api D-14）

NModal（宽 480px，标题「调整优先级 — {进程名}（PID {pid}）」），入口=TOP 进程行「调整优先级」：

| 元素 | 呈现 |
|------|------|
| 当前值 | 灰字「当前 nice 值：{nice}」（null →「—」） |
| 说明 | 灰字「nice 值范围 -20 到 19：数值越小越优先获得 CPU，越大越会让出 CPU。调整只对本次进程运行有效，进程重启后恢复默认。」 |
| 输入 | NInputNumber（-20..19，整数，步长 1）+ NSlider（同范围，与输入框联动）；默认填当前 nice |
| 按钮 | 取消 / **保存**（值未变或超出范围时禁用；提交期间 loading） |

提交 processPriority `{pid, nice}` → 成功 message「已把 {进程名} 的 nice 值从 {niceBefore} 调整为 {niceAfter}」+ 关闭 Modal（下一轮快照的优先级列反映新值）。**取数说明（Gate 1 订正 I-01）**：niceBefore 取 processPriority 响应新增的 `niceBefore` 字段（api v1.5 additive，服务端取自最新一轮 TOP 清单）、niceAfter 即提交的 nice 值；响应 niceBefore=null（清单取不到）时回退用打开 Modal 时该行的优先级列原值，仍无则文案退化为「已把 {进程名} 的 nice 值调整为 {niceAfter}」；MON_012 → warning 并关闭 Modal、重拉快照（进程可能已退出或不可操作）；MON_013 → warning「优先级调整失败：{原因}」，Modal 保留供重试。审计 process_priority_changed（成功与拒绝均记，api 4.7）。

#### Card C-2 结束进程 Modal（v1.5 补登，processSignal）

NModal（宽 480px，标题「结束进程 — {进程名}（PID {pid}）」），入口=TOP 进程行「结束进程」：

| 元素 | 呈现 |
|------|------|
| 说明 | NAlert warning「结束后该进程本次运行立即停止，未保存的数据会丢失。面板不会自动重新启动它（让进程保持运行的功能不在监控范围内）。」 |
| 方式 | NRadioGroup（process_signal）：温和结束（term，默认——允许进程自行清理后退出）/ 强制结束（kill——立即终止，仅在温和结束无效时使用） |
| 确认 | 按钮「结束进程」→ NPopconfirm 二次确认，文案含进程名与进程号：「确认结束进程 {进程名}（PID {pid}）？」——确认后才调用 processSignal（api 4.7「前端须二次确认并写明进程名与进程号」） |

提交 processSignal `{pid, signal}` → 成功 message「已发送{温和 / 强制}结束信号（是否退出以下一轮列表为准）」+ 关闭 Modal；MON_006 → warning 并关闭 Modal；MON_007 → warning「结束进程失败：{原因}」。审计 process_signal（成功与拒绝均记）。

#### 6.1.1 告警规则 Drawer（v1.5 补登，alertRuleList / alertList / alertRuleCreate / alertRuleUpdate / alertRuleDelete）

NDrawer（右侧，宽 720px，标题「告警规则」），入口=页头「告警规则」。顶部灰字「指标持续超阈值达到设定时长即触发告警；通知经「通知渠道」发送，未绑定规则的渠道接收全部告警。最多 20 条。」

**规则清单**（alertRuleList，NDataTable 无分页）：

| 列 | 类型 | 说明 |
|----|------|------|
| 指标 | Tag(alert_metric) | metric（显示名见第 3 节） |
| 阈值 | text（右对齐） | threshold；cpu / mem / disk 带「%」，load 为负载原值 |
| 持续 | text | durationMinutes（≥60 时附灰字换算「N 小时 M 分钟」） |
| 状态（admin） | NSwitch（受控）+ 文案 Tag | enabled；开启直接 alertRuleUpdate（以行内全字段提交），关闭经 NPopconfirm「停用后该规则不再触发告警，未解除的告警会立即关闭。确认停用？」；readonly 仅 Tag |
| 更新时间 | text | updatedAt 本地时区 |
| 操作（admin） | action | 编辑 / 删除（NPopconfirm「删除后该规则未解除的告警会立即关闭，已绑定它的通知渠道不再收到它的告警。确认删除？」→ alertRuleDelete `{id}`） |

空态 NEmpty「暂无告警规则」+「新建规则」按钮（admin）。MON_005 → warning + 回到清单 + 重拉。

**规则表单**（Drawer 内清单 ↔ 表单切换；新建 / 编辑共用）：

| 字段 | 组件 | 取值与校验 |
|------|------|-----------|
| 指标 metric | NSelect（alert_metric） | 必填；切换指标时阈值范围提示随之变化 |
| 阈值 threshold | NInputNumber | cpu / mem / disk：(0, 100]，单位 %；load：(0, 10000]（api I-15；越界 AUTH_012 字段错误） |
| 持续时长 durationMinutes | NInputNumber（1..1440，单位分钟） | 旁灰字实时换算「= N 小时 M 分钟」 |
| 启用 enabled | NSwitch（默认开） | — |

按钮：取消 / **保存** → alertRuleCreate `{metric, threshold, durationMinutes, enabled}` 或 alertRuleUpdate `{id, …}` → message「告警规则已创建 / 已保存」+ 回到清单 + 重拉 alertRuleList 与 alertList（规则更新会关闭未解除告警，api 4.4.4）；MON_008 → warning「告警规则最多 20 条，请先删除不再需要的规则」。

**最近告警**（Drawer 底部 NCollapse 默认展开；alertList 随 Drawer 打开按 10s 轮询）：当前告警（active[]）逐条 red Tag + message +「自 {since 相对时间} 起」；最近事件（events[]，最新在前）表：时间 / 类型 Tag（open 触发 red、close 解除 green）/ 内容 message；底部灰字「事件只保留最近 200 条，面板重启后清空」。

#### 6.1.2 通知渠道 Drawer（v1.5，notifyChannelList / notifyChannelDetail / notifyChannelCreate / notifyChannelUpdate / notifyChannelDelete / notifyChannelTest）

NDrawer（右侧，宽 720px，标题「通知渠道」），入口=页头「通知渠道」。顶部灰字「告警触发与解除时向这些渠道发送通知。密钥内容加密保存，保存后不再显示。最多 10 条。」+「新建渠道」按钮（admin）。

**渠道清单**（notifyChannelList，NDataTable 无分页）：

| 列 | 类型 | 说明 |
|----|------|------|
| 名称 | text | name |
| 类型 | Tag(notify_channel_type) | type（显示名见第 3 节） |
| 状态（admin） | NSwitch（受控）+ 文案 Tag | enabled；开启直接 notifyChannelUpdate（以行内全字段提交、不带 secret），关闭经 NPopconfirm「停用后该渠道不再接收告警通知。确认停用？」；readonly 仅 Tag |
| 绑定规则 | text / Tag 组 | ruleIds 为空 → 灰字「全部规则」；否则逐条 Tag 显示规则显示名（由 alertRuleList 映射） |
| 恢复通知 | text | notifyRecover →「是」/「否」 |
| 密钥 | Tag | secretSet →「已设置」（green）；否则「未设置」（gray） |
| 操作（admin） | action | 发送测试消息（NPopconfirm「向该渠道发送一条测试消息？」→ notifyChannelTest `{channelId}`，按钮 loading 最长约 10 秒；返回 success=true → message「测试消息已发送（{durationMs} ms）」，false → warning「测试消息发送失败：{error}」；随后重拉发送记录）/ 编辑 / 删除（NPopconfirm「删除后该渠道不再接收通知，已有发送记录保留。确认删除？」→ notifyChannelDelete `{channelId}`） |

空态 NEmpty「暂无通知渠道」+ 引导新建。MON_009 → warning + 回到清单 + 重拉；MON_010 → warning「通知渠道最多 10 条」。

**渠道表单**（清单 ↔ 表单切换；编辑态打开先 notifyChannelDetail `{channelId}` 回填）：

| 字段 | 组件 | 取值与校验 |
|------|------|-----------|
| 名称 name | NInput | 非空且 ≤64 字符；重名 MON_011 字段错误「名称已存在」 |
| 类型 type | NSelect（notify_channel_type） | 新建可选；**编辑态只读**（创建后不可改——改类型须删除重建，api 4.5.1）；切换类型时按类型字段组随之显隐 |
| 启用 enabled | NSwitch（默认开） | — |
| 绑定规则 ruleIds | NSelect（multiple，options=alertRuleList） | 不选=全部规则（tooltip 说明） |
| 告警解除时发送恢复通知 notifyRecover | NSwitch（默认开） | — |
| 按类型字段 | 见下表 | 服务端 AUTH_012 逐字段（如 config.url「地址必须以 https 开头」）呈现在对应 NFormItem 下 |

| 类型 | 非机密字段（config） | 机密字段（secret，NInput type=password） |
|------|---------------------|------------------------------------------|
| 邮件（smtp） | 服务器 / 端口（1..65535）/ 加密方式（starttls 默认 / ssl / none / auto）/ 账号 / 发件人 / 收件人（标签输入，邮箱列表 ≤20） | 密码 |
| Webhook（webhook） | 地址（须 https）/ 请求方法（POST 默认 / GET） | 自定义请求头（键值对动态行，可空） |
| 企业微信（wecom） | — | 机器人 Webhook 地址（须 https） |
| 钉钉（dingtalk） | — | 机器人 Webhook 地址（须 https）/ 签名密钥（可选） |
| 飞书（feishu） | — | 机器人 Webhook 地址（须 https）/ 签名密钥（可选） |
| Telegram（telegram） | 聊天 ID | 机器人令牌 |

机密字段编辑态：secretSet=true 时各机密输入框占位「已设置，留空则不修改」；全部留空提交=不带 secret（保持原密文）；**只要填写了任一机密字段，须把该类型的必填机密字段填全**（服务端按类型整体替换机密对象，api I-19——只填签名密钥会丢失原 Webhook 地址）。

按钮：取消 / **保存** → notifyChannelCreate `{name, type, enabled, ruleIds, notifyRecover, config, secret}` 或 notifyChannelUpdate `{channelId, name, enabled, ruleIds, notifyRecover, config, secret?}`（不含 type）→ message「通知渠道已创建 / 已保存」+ 回到清单 + 重拉 notifyChannelList。

#### 6.1.3 发送记录 Drawer（v1.5，notifyLogList）

NDrawer（右侧，宽 800px，标题「发送记录」），入口=页头「发送记录」；只读台账。

**筛选条件**（api list query 一一对应）：

| 控件 | 组件 | 查询方式 |
|------|------|---------|
| 渠道 | NSelect（clearable，options=notifyChannelList；已删渠道不在选项） | query `channelId` eq |
| 状态 | NSelect（clearable，notify_send_status） | query `status` eq |
| 事件 | NSelect（clearable，notify_event_kind） | query `kind` eq |
| 时间范围 | NDatePicker range | query `from`/`to` between |
| 刷新 | NButton | 以当前参数重拉 |

分页：公共分页控件（page/pageSize，默认 20）。**表格列**：

| 列 | 类型 | 说明 |
|----|------|------|
| 时间 | text | createdAt 本地时区 |
| 事件 | Tag(notify_event_kind) | 告警 / 恢复 / 测试 |
| 渠道 | text + Tag | channelName 快照 + channelType Tag；channelDeleted → 灰字小标「渠道已删」 |
| 规则 | text | ruleLabel 快照（规则显示名）；kind=test →「—」 |
| 状态 | dict(notify_send_status) + colorTag | 第 3 节颜色 |
| 尝试 | text | attempts |
| HTTP 状态 | text | httpStatus；null（如邮件）→「—」 |
| 原因 | text（ellipsis+tooltip） | errorSummary；无 →「—」 |
| 耗时 | text（右对齐） | durationMs 人性化 |

无操作列；空态 NEmpty「暂无发送记录」；表尾灰字「记录保留 30 天，到期自动清理」。

### 6.2 历史趋势（history）— 路由 /monitoring/history

**权限**：admin+readonly 完全一致（同上）。

**控件条**（查询条件，确认项 2 的落位；参数变更即触发 metricsHistory 拉取）：

| 控件 | 组件 | 取值与校验 | 显隐规则 |
|------|------|-----------|---------|
| 时间窗口 | NSelect | metric_window：近 1 小时（last_1h）/ 近 24 小时（last_24h）/ 近 7 天（last_7d）/ 近 30 天（last_30d）/ 自定义（last_custom）——后三者为 v1.5；默认 last_1h | 常显 |
| 自定义范围（v1.5） | NDatePicker（daterange，含时间） | window=last_custom 时显示；from / to（from < to，跨度 ≤ min(保留天数, 365 天)）；未选全或非法时不发请求（服务端 MON_001 兜底） | 仅 window=last_custom |
| 设备（v1.5） | NSelect（clearable） | 磁盘名 / 网卡名（取值=该维度落库明细中出现过的设备）；**数据源（Gate 1 订正 W-01）=GET /monitoring/history/retention 响应的 `devices:{disk:[],net:[]}`（api v1.5 additive）——dimension=disk 用 devices.disk、dimension=network 用 devices.net；进入 history 页拉取一次（轮询纪律），清单为空时下拉禁用并提示「暂无可选设备」；提交非法设备名由服务端 AUTH_012 兜底（R-14）**；清空=合计口径；切换维度时重置为空 | 仅 dimension=disk / network |
| 指标维度 | NSelect | metric_dimension：CPU（cpu）/ 内存（memory）/ 磁盘（disk）/ 网络（network）/ 负载（load）；默认 cpu | 常显 |
| 统计口径 | NSelect | metric_scope：总体（total，默认）/ 分核（per_core） | **仅 dimension=cpu 时渲染**（D-04 条件显隐；切换维度离开 cpu 时 scope 重置为 total） |
| 刷新 | NButton | 以当前参数重拉一次（loading 防抖） | 常显 |

**趋势图**（echarts 折线）：

| 项 | 说明 |
|----|------|
| 数据源 | metricsHistory data.series[]——每条 series 一个折线（legend 多序列：cpu+per_core 为每核一条、disk 为每挂载点容量 + IO 读写、network 上下行、load 三线，api D-03 统一形状）；**v1.5**：带 device 时 disk 返回该磁盘读 / 写 2 条、network 返回该网卡上行 / 下行 2 条；长窗口按 step 降采样（图下方灰字「每点间隔 {step 人性化}」，api D-11） |
| y 轴单位 | 按 series.unit 自适应标签（percent=%、bytes=字节自适应、bps=速率自适应、value=原值）；多序列单位同源一致（同一 dimension 内 unit 一致，api series 契约） |
| 缺失表达 | v=null 点 → 线条断开（connectNulls=false）——「断开=数据缺失」的诚实呈现（D-03/ADR-014；不做插值补线） |
| 完整性提示 | partial=true → 图右上 NTag「窗口内存在缺失时段」(orange)；startTime 非空 → 图下方灰字「数据自 {startTime 本地时区} 起」；**v1.5**：dataStart 非空且早于窗口起点时另起一行「更早的历史没有记录（记录自 {dataStart 本地时区} 起，保留 {retentionDays} 天）」（D-12：近 24 小时优先读缓冲、缓冲未覆盖时段回落读落库，重启不再清零；FL S-15-01 边界明示） |
| 空态 | series=[] 或 startTime=null → echarts 空图 + NEmpty 居中「所选时间范围内没有监控数据」（v1.5 文案——近 24 小时趋势不再因重启清零，空态只意味着该范围确无数据或早于记录起点；MON_004 语义同空态处理，轮询语义不适用——趋势按需拉取） |
| 加载态 | 拉取中图表骨架/loading 遮罩；错误 → MON_001/002/003 兜底提示（正常 UI 不可达：选择器约束取值，R-14 服务端兜底） |

确认项 7（页面类型覆盖）：本页为 hybrid 的图表集成形态（echarts），无需 code 型覆盖（无拖拽/画布/实时试算）。

### 6.3 历史保留设置 Modal（v1.5，historyRetention / historyRetentionUpdate；api D-13）

入口=history 页控件条右侧「历史保留设置」文字按钮（两角色可见；readonly 打开为只读）。NModal（宽 480px，标题「历史保留设置」），打开即 historyRetention：

| 项 | 呈现 |
|----|------|
| 当前状态 | NDescriptions：保留天数（retentionDays）/ 最早记录（earliestTs 本地时区；null →「暂无记录」）/ 占用空间（dataBytes 人性化，灰字「估算值」）/ 上次清理（lastCleanupAt；null →「尚未清理」；lastCleanupInfo.error 非空 → 红字「上次清理失败：{error}」） |
| 保留天数（admin） | NInputNumber（7~365，整数，步长 1）+ NSlider（同范围联动）；默认填当前值；AUTH_012 越界字段错误 |
| 调小提示 | 输入值 < 当前值时 Modal 内 NAlert warning 预告：「保存后，{今天 − 新天数 的日期} 之前的历史数据会在下一次每日清理时删除，删除后无法恢复。」（api 4.1.4：确认框须写明将删除的最早日期）；调大不恢复已删除数据（灰字说明） |
| 按钮 | 关闭 / **保存**（admin；值未变时禁用；readonly 无保存按钮） |

提交 historyRetentionUpdate `{retentionDays}` → message「历史保留天数已设为 {n} 天」+ 关闭 + 重拉 historyRetention 与当前趋势图（可回看上限与 dataStart 可能变化）。审计 monitoring_retention_changed（api 4.1.4）。

## 第 7 节 路由定义与框架行为

| 路由 | 页面 | meta |
|------|------|------|
| /monitoring | monitoring（监控概览：三栏卡片 + 告警横幅 + 页头三入口 Drawer〔告警规则 / 通知渠道 / 发送记录〕+ 进程操作 Modal；v1.5） | `{requiresAuth:true}` |
| /monitoring/history | history（历史趋势：控件条 + 图表 + 历史保留设置 Modal；v1.5） | `{requiresAuth:true}` |

**守卫**：复用全局守卫（initCheck → sessionCurrent → roles）；本模块无新增守卫（全部接口要求会话，未登录由全局守卫拦截）。

**框架级边界**（复用 panel-core 框架行为，见 ../admin/panel-core/panel-core.md 第 7 节）：菜单渲染/安全入口前缀透明/顶栏均为 panel-core 宿主职责；本模块 2 个路由经模块页面挂载点接入（panel-core S-10），菜单项由 ModuleMenuRegistry 登记、服务端按角色下发（monitoring 菜单对 admin/readonly 同样可见——ADR-018 全可看）。页面挂载与导航位置不在本 PageSpec 展开。

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | Action ↔ api-monitoring.md 接口一一对应（S7） | ✅ 22/22 接口全映射，无虚构（v1.5 +18：补登 8 + 新增 10）；processesTop 默认不轮询的契约依据已注记（api 4.1.4） |
| 2 | 字典 Key ↔ 04-business-enum.md 定稿枚举一一对应（S8） | ✅ 9/9（metric_window〔+三值〕/metric_dimension/metric_scope/alert_metric/alert_event_kind/notify_channel_type/notify_send_status/notify_event_kind/process_signal）+ panel_role 复用；取值逐字一致 |
| 3 | 写 Action CSRF 注入完整（11 POST 全 ✓；layoutSave 两角色、其余 admin 专属） | ✅ 第 2 节 + 全局拦截器（v1.5 起本模块有写接口） |
| 4 | ADR-018：观测面 readonly 与本视角一致；变更面（api 3.3 矩阵 10 个 ✗ 项）负空间逐项对应 readonly 文档（v1.5 修订——原「完全一致」口径随写接口出现而收窄） | ✅ readonly 文档 |
| 5 | MON_001~013 + AUTH_001/002/012 错误文案与 api 3.4 一一对应（v1.5 +MON_005~013） | ✅ 第 1 节错误处理行 + 6.2 空态 |
| 6 | 轮询纪律符合 D-01：仅快照 3s 轮询、趋势按需拉取、隐藏页暂停、卸载清理；v1.5 告警横幅 10s 轮询为前端节流决策（D-01 不约束） | ✅ 第 2 节纪律表 |
| 7 | 数据边界呈现完整：startTime 起点文案 + dataStart 记录起点文案 + 空态 NEmpty（v1.5：近 24 小时趋势重启不再清零，api D-12；FL S-15-01） | ✅ 6.2 |
| 8 | 不虚构数据与阈值：degraded/errors 诚实呈现、null 断线不插值、无高占用着色（告警以规则为准，v1.5 起经横幅与规则清单表达） | ✅ 横幅/6.2/第 3 节 |
| 9 | 字典数据源偏差（无 dict/batch，前端常量 enums.ts）已声明 | ✅ 第 3 节 |
| 10 | 无 📎 Scm* 组件；echarts 为 idea.md §5.3 材料给定选型 | ✅ 头部组件体系 + 6.2 |
| 11 | 无独立路由列表页 / 表单页的判定（台账与表单均为弹窗形态，v1.5 修订）；TOP 进程行内 operList 的 admin/readonly 差异已声明 | ✅ 第 4/5 节 |
| 12 | 时间本地时区展示、ISO UTC 原值不改写；度量单位按 D-02 前端格式化 | ✅ 第 3 节格式化行 + 6.2 |
| 13 | v1.1 网卡明细：合计与明细同源同轮（合计 = 各行有值项之和，api I-09）；空值显示「—」不虚构；明细表无操作列（网卡管理不在范围，PRD OUT-9）；所列网卡口径 tooltip 已声明 | ✅ Card B / Card B-1 |
| 14（v1.5） | 进程操作完整链路「行内入口（canSetPriority / canKill 驱动）→ Modal → 二次确认 → Action → 结果反馈」：结束进程须二次确认且文案含进程名与进程号；优先级范围 -20..19、说明不跨重启；MON_006/007/012/013 处置 | ✅ Card C / C-1 / C-2（api 4.7） |
| 15（v1.5） | 告警规则：清单 / 表单 / 启停 / 删除编排一致（更新与删除关闭未解除告警并重拉 alertList）、上限 20（MON_008）、MON_005 处置；readonly 只看清单与最近告警 | ✅ 6.1.1（api 4.4.4） |
| 16（v1.5） | 通知渠道：按类型字段矩阵与服务端一致（必填、仅 https）、机密只写不回显（编辑态留空=不修改、填写须填全必填机密）、类型不可改、上限 10（MON_010）、重名 MON_011、测试消息结果如实呈现并写记录 | ✅ 6.1.2（api 4.5.4、I-16~I-19） |
| 17（v1.5） | 发送记录只读台账：筛选与 api query 一一对应、渠道已删如实标注、保留 30 天说明；无操作列 | ✅ 6.1.3（api 4.6.4） |
| 18（v1.5） | 历史保留设置：当前状态如实（估算值标注、上次清理失败可见）、调小提示写明将删除的最早日期（api 4.1.4 对 D4 的要求）、readonly 无保存入口 | ✅ 6.3（api D-13） |
| 19（v1.5） | 长窗口与分设备：metric_window 五值、last_custom 须给 from / to 且跨度受限、device 仅 disk / network；降采样步长如实展示；**设备下拉数据源=history/retention 响应 devices:{disk,net}（Gate 1 订正 W-01，进入 history 页拉取一次——I-02）** | ✅ 6.2（api D-11/D-12/D-13） |
| 20（v1.5） | 用户可见文案（ER-04）：Modal / Drawer 文案直白说明后果（结束进程会丢数据且不自动重启、nice 值含义、调小保留天数后删除不可恢复、机密保存后不再显示），不含内部术语（幂等 / 聚合 / 回显 / 落库），无感叹号堆叠与夸赞 | ✅ 第 1 节 / 6.1 / 6.3 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.5（B5 文档同步，不升版本） | 2026-12-21 | 文档同步 | 路径裁定登记（既有非三段式路径保留）；权限键 monitoring.view / monitoring.manage 注记（内置角色等价）；无界面/Action 变更 |
| v1.5（Gate 1 订正，不升版本） | 2026-12-21 | rule_changed | Gate 1 订正落实（05-reports/gate1-v081-B1-2026-12-20.md，用户裁定 2026-12-21；数据源 api-monitoring.md v1.5 Gate 1 订正）：**W-01**——6.2「设备」下拉补数据源说明：选项=GET /monitoring/history/retention 响应 `devices:{disk:[],net:[]}`（api v1.5 additive，该维度落库明细中出现过的设备清单）；第 2 节 historyRetention Action 行与轮询纪律补「进入 history 页拉取一次」；第 8 节检查 19 同步；**I-02**——轮询纪律补一句：进入历史页时拉取一次 history/retention 取 retentionDays（自定义范围上限与 dataStart「保留 {retentionDays} 天」文案的取数时机）；**I-01**——Card C-1 成功提示补取数说明：niceBefore 取 process/priority 响应新增字段（api additive），null 时回退行内原值；**W-08③**——第 3 节 panel_role 行「本模块两角色无视图差异」旧口径修订为「观测面一致、变更面有差异」，与第 8 节检查 4 及 readonly v1.3 子集视角对齐。零 Action / 零字典 / 零路由变更（涉及节：2/3/6.1〔Card C-1〕/6.2/8/9） |
| v1.5 | 2026-12-20 | interface_added / rule_changed | v0.8.1 B1 增量（数据源 api-monitoring.md v1.5 D-10~D-19 / I-10~I-19，ADR-034 / ADR-036 设计默认待复核；补登项界面以 v0.8.0 实现为准，完整对齐归 B5）：①Action 4→22（+18：补登 layout 两接口、告警规则 / 告警查看五接口、进程结束；新增进程优先级、历史保留 2、通知渠道 6、发送记录；S7 22/22）；②概览页：+页头「告警规则 / 通知渠道 / 发送记录」三入口、+页面级告警横幅（alertList 10s 轮询）、TOP 进程卡 +优先级列与行内操作列（调整优先级 Modal / 结束进程 Modal 二次确认）；③+6.1.1 告警规则 Drawer（清单 / 表单 / 启停 / 删除 / 最近告警）、+6.1.2 通知渠道 Drawer（清单 / 按类型字段矩阵表单 / 机密只写不回显 / 发送测试消息）、+6.1.3 发送记录 Drawer；④趋势页：时间窗口 +近 7 天 / 近 30 天 / 自定义（日期范围）、+设备下拉、完整性提示改 dataStart 记录起点文案（重启不再清零）、空态文案修订、+6.3 历史保留设置 Modal（调小提示写明将删除的最早日期）；⑤字典 +alert_metric / alert_event_kind / notify_channel_type / notify_send_status / notify_event_kind / process_signal，metric_window +三值，结果标注颜色；⑥第 1 节业务类型 / 页面类型 / 状态管理 / 错误处理（+MON_005~013）同步；第 4 / 5 节「无写接口 / 无表单」口径修订为弹窗形态；⑦第 8 节检查 1~8 / 11 计数与口径同步、+检查 14~20；涉及节：1/2/3/4/5/6/7/8/9 |
| v1.4 | 2026-12-15 | rule_changed | 概览自定义可添加说明卡（标题 1～32 字，正文最多 500 字，最多 8 张）和快捷入口（从约定页面选择，同一页面只钉一次）。与四张系统卡混排，可隐藏、排序、删除。只影响自己的布局。 |
| v1.3 | 2026-12-15 | copy_revision | 概览自定义弹层改为约 480px 宽的对话框（超出在框内滚动）。去掉底部「变更即时生效并自动保存（按账号记忆，仅影响自己的视图）」。保存行为不变：仍按用户防抖写入。 |
| v1.2 | 2026-12-10 | 增量 | 三栏拆卡（实时快照 Card B 拆为算力/存储与网络两卡，原卡移除）+ 概览自定义弹层（卡片显隐与拖拽排序、统计条模块入口显隐；布局按用户存库 api v1.3 GET/POST /monitoring/layout，迁移 028 user_pref）+ TOP 进程条数选择 10/25/50（TopN 10→50）；readonly 视角与 admin 完全一致（各自保存自己的视图） |
| v1.1 | 2026-11-30 | 增量 | v0.7 迭代增量（C4 多网卡明细，数据源升 api v1.1 / prd v1.1 FR-10 / FL v1.1 S-14-03）：实时快照 Card B 网络区块在合计之下新增「网卡明细」紧凑表（网卡 / 上行 / 下行；rowKey=name 原位刷新；空值「—」；空清单与整轮失败的降级呈现；所列网卡口径 tooltip）。**Action、字典、路由、轮询纪律零变更**（明细随既有 metricsSnapshot 响应下发，不新增请求）；readonly 同步。涉及节：Card B / Card B-1 / 第 8 节；2026-11-30 一致性订正：头部「组件体系」原写「无激活栈 profile」，改为 go-vue3 现状口径；**Gate 1 订正（不升版本）**：头部「唯一数据源」指针 api-monitoring.md v1.1 → v1.2、「确认方式」FL v1.0 → v1.1（并补 D-09 为推导依据）；Card B-1 tooltip 文案「只列物理网卡」改为「默认只列物理网卡」（对应 api D-09 回退规则）；第 9 节脚注「第 8 节 12 项」按实数改为 13 项 |
| v1.0 | 2026-11-12 | initial | 首次生成：2 页面（监控概览 3 Card + 历史趋势 1 Card 控件条）、4 Action、3 字典 Key + panel_role 复用、0 列表页/0 表单页/2 hybrid 展示页；轮询纪律（快照 3s/趋势按需/系统信息 60s）与清零边界呈现（startTime+空态）为本阶段核心交互定义 |

> FX 质量清单说明：FX-001~FX-141 逐条清单文件未随引擎 0.5.2 payload 发布（panel-core 先例同口径复核），本节按分册 9 节结构逐节落实，并以第 8 节 20 项全局一致性自查替代可机械执行部分；全量 141 项留待 Gate 1 validation 执行。
