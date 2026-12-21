# PageSpec · 系统监控（monitoring） · 只读用户（readonly）

| 属性 | 值 |
|------|-----|
| 版本 | v1.3 |
| 状态 | 稳定 |
| 最后更新 | 2026-12-21（**B5 文档同步注记，不升版本**：既有 6 条非三段式/两段式路径保留不改名——api v1.5 3.1；权限键 monitoring.view / monitoring.manage 内置角色等价；无 Action/界面变化）；2026-12-21（**Gate 1 订正，不升版本，B5 文档同步**：W-08 边界依据与第 2 节越界兜底现况描述旧守卫名 RoleRequired → RequirePerm（权限键见 3.3）；9 节变更记录 +Gate 1 订正行）；2026-12-21（**Gate 1 订正，不升版本**：W-01 历史页「设备」下拉数据源=history/retention 响应 devices:{disk,net}（随 admin v1.5 口径逐字一致，api v1.5 additive）；I-05 头部括号嵌套笔误订正）；2026-12-20（v1.3 v0.8.1 B1 增量：观测面与 admin 仍一致，**变更面出现负空间 10 项**——告警规则增删改、进程结束与优先级、历史保留天数、通知渠道增删改与测试；Action 4→12（+layoutGet / layoutSave / alertRuleList / alertList / historyRetention / notifyChannelList / notifyChannelDetail / notifyLogList）；随 admin 文档 v1.5 / api v1.5 联动，ADR-034 / ADR-036 设计默认待复核）；2026-12-10（v1.2 三栏拆卡+概览自定义——与本视角完全一致；布局偏好按用户存取，readonly 同权）；2026-11-30（v1.1 v0.7 迭代增量：C4 多网卡明细——网卡明细为查看类，只读视角与 admin 完全一致） |
| 用户类型 | readonly |
| 唯一数据源 | 02-detailed/api/api-monitoring.md v1.5 |
| 公共页定义 | **以 admin 文档（../admin/monitoring/monitoring.md v1.5）为单一事实源**——观测面（快照 / TOP 清单 / 系统信息 / 趋势 / 概览自定义 / 告警横幅 / 规则·渠道·发送记录清单查看）逐字复用；**v1.3 起本模块有变更类操作**，readonly 由「全等视角」改为**子集视角**（api 3.3 矩阵 10 个 ✗ 项），差异与负空间见下文 |
| 边界依据 | ADR-018：全模块可查看 + 禁一切变更/终端/上传下载——**v1.3 起**告警规则 / 通知渠道 / 进程结束与优先级 / 历史保留天数为变更类动作（会改变系统行为或配置），readonly 界面无入口、越权请求经 RequirePerm（权限键见 3.3）拒绝（AUTH_008）；观测与清单查看两角色一致（全可看） |
| 组件体系 | Vue 3 + Naive UI + echarts（同 admin 文档） |

## 第 1 节 模块元信息

| 项 | 值 |
|----|-----|
| 模块编码 | monitoring |
| 业务类型 | 工具类 + 配置类并存（同 admin v1.5 判定；本视角只含观测与清单查看面） |
| 页面类型 | hybrid ×2（监控概览 / 历史趋势）+ 只读 Drawer / Modal（规则 / 渠道 / 发送记录 / 保留设置只读视图） |
| 可见页面 | /monitoring、/monitoring/history——与 admin 同路由（观测面与清单查看面一致；api 3.3 矩阵 v1.5 起 10 个 ✗ 项均为变更面，见第 2 节） |
| 错误处理 | 与 admin 一致（AUTH_001/002 跳登录、MON_001~004 与清单查看相关文案同源 api 3.4）；AUTH_008 全局边界拒绝提示「权限不足：只读角色禁止监控配置与进程操作」（正常 UI 无入口不触发——api 3.3 变更类接口 readonly 全 ✗ + 全局中间件拦截） |

## 第 2 节 Action 定义

| Action | 方法 | 路径 | 页面 | 说明 |
|--------|------|------|------|------|
| metricsSnapshot | GET | /monitoring/metrics/snapshot | monitoring | 3s 轮询，与 admin 一致 |
| metricsHistory | GET | /monitoring/metrics/history | history | 按需拉取（窗口/维度/口径切换 + 刷新按钮），与 admin 一致 |
| processesTop | GET | /monitoring/processes/top | （独立契约，默认不轮询） | 与 admin 一致 |
| systemInfo | GET | /monitoring/system/info | monitoring·系统信息 Card | 60s 慢轮询，与 admin 一致 |
| layoutGet（v1.3 补登） | GET | /monitoring/layout | monitoring | 读取自己的概览布局，与 admin 同权 |
| layoutSave（v1.3 补登） | POST | /monitoring/layout | monitoring·概览自定义对话框 | 保存自己的视图偏好（非变更类业务操作，两角色同权，api 3.3） |
| alertRuleList（v1.3 补登） | GET | /monitoring/alert/rules | monitoring·告警规则 Drawer | 只读清单 |
| alertList（v1.3 补登） | GET | /monitoring/alerts | monitoring·告警横幅 + 规则 Drawer「最近告警」 | 10s 轮询，与 admin 一致 |
| historyRetention（v1.3） | GET | /monitoring/history/retention | history·历史保留设置 Modal + **进入 history 页拉取一次**（retentionDays 与 devices 设备清单取数，随 admin 轮询纪律——Gate 1 订正 W-01/I-02） | 只读查看当前状态 |
| notifyChannelList（v1.3） | GET | /monitoring/notify-channel/list | monitoring·通知渠道 Drawer | 只读清单（机密对两角色均不可见） |
| notifyChannelDetail（v1.3） | GET | /monitoring/notify-channel/detail | monitoring·通知渠道 Drawer | 清单项下钻查看（非表单回填用途） |
| notifyLogList（v1.3） | GET | /monitoring/notify-log/list | monitoring·发送记录 Drawer | 只读台账 |

**负空间声明**（v1.3 修订：api-monitoring.md 3.3 矩阵 10 个 ✗ 项逐项对应；v1.2 及之前「无负空间 / 全等视角」口径随本模块出现变更类操作而作废）：

| admin Action（readonly 不注册） | api 权限矩阵 ✗ 项 | 负空间落法 |
|--------------------------------|------------------|-----------|
| alertRuleCreate / alertRuleUpdate / alertRuleDelete | POST /monitoring/alert/rule/{create,update,delete} = ✗（3 项） | 告警规则 Drawer：**「新建规则」按钮不渲染**、规则表**操作列整列不渲染**、状态列**仅 Tag**（已启用 / 已停用）无开关；规则清单与「最近告警」照常可见 |
| processSignal | POST /monitoring/process/signal = ✗ | TOP 进程表**操作列整列不渲染**（结束进程 Modal 不存在）；优先级列照常显示 |
| processPriority | POST /monitoring/process/priority = ✗ | 同上（调整优先级 Modal 不存在）；快照下发的 canSetPriority / canKill 标记只读角色不消费（无入口可驱动） |
| historyRetentionUpdate | POST /monitoring/history/retention-update = ✗ | 历史保留设置 Modal **无保存按钮**（仅展示当前状态与保留天数），输入框不渲染 |
| notifyChannelCreate / notifyChannelUpdate / notifyChannelDelete / notifyChannelTest | POST /monitoring/notify-channel/{create,update,delete,test} = ✗（4 项） | 通知渠道 Drawer：**「新建渠道」按钮不渲染**、渠道表**操作列整列不渲染**（无发送测试消息 / 编辑 / 删除）、状态列**仅 Tag**；「已设置」密钥标签照常可见（不泄露内容） |

> 观测面（Card A / B / B-1 / C 数据列、趋势页控件条与图表、告警横幅、概览自定义）与 admin 逐字一致；变更面入口全部不渲染而非禁用——只读角色不存在「看得见点不了」的灰色按钮（与 panel-core disabled 分支不同判，沿 cron-backup readonly 先例）。越界兜底：伪造请求经全局中间件 RequirePerm（权限键见 3.3）拦截返回 AUTH_008。

## 第 3 节 字典 Key 清单

与 admin 文档第 3 节完全一致（同一 enums.ts 常量源）：metric_window / metric_dimension / metric_scope / alert_metric / alert_event_kind / notify_channel_type / notify_send_status / notify_event_kind / process_signal（v1.3，清单查看所需；process_signal 仅供理解事件文案，无入口使用）（+panel_role 复用）；单位格式化与颜色方案同源（partial orange 提示；v1.3 结果标注颜色 success=green / failure=red、alert=red / recover=green / test=gray、open=red / close=green）。

## 第 4 节 列表页 / 第 5 节 表单页

无独立路由列表页与表单页（同 admin 第 4/5 节判定）。**v1.3**：admin 的弹窗台账（告警规则 / 通知渠道 / 发送记录）对只读角色为**只读查看面**——清单与记录可见、无操作列与新建入口；表单（规则表单 / 渠道表单 / 优先级与结束进程 Modal / 保留天数输入）对只读角色不存在；TOP 进程表无操作列、优先级列照常显示。

## 第 6 节 详情页

监控概览（/monitoring）与历史趋势（/monitoring/history）的 Card 划分、控件条、轮询纪律、echarts 渲染、数据边界呈现——**与 admin 文档第 6 节逐字一致**，此处不复写（单一事实源 = admin 文档）。**v1.1**：实时快照 Card B 网络区块下的「网卡明细」表（admin 文档 Card B-1）同为查看类，只读视角逐字一致——同数据、同格式化、同空值「—」降级、同所列网卡口径 tooltip；明细表本就无操作列（网卡管理不在产品范围，PRD OUT-9），对只读角色不存在需隐藏或禁用的入口。**v1.3**：告警横幅（active / events）、告警规则 Drawer 的清单与「最近告警」、通知渠道 Drawer 的清单（含「已设置」标签）、发送记录 Drawer、历史保留设置 Modal 的当前状态、趋势页长窗口 / 自定义范围 / 设备下拉与 dataStart 文案——均为查看类，只读视角与 admin 逐字一致；差异仅为第 2 节负空间所列入口不渲染。**Gate 1 订正（W-01，2026-12-21）**：趋势页「设备」下拉的选项数据源=GET /monitoring/history/retention 响应的 `devices:{disk:[],net:[]}`（api v1.5 additive；进入 history 页拉取一次），随 admin 文档 6.2 口径逐字一致。

## 第 7 节 路由定义

| 路由 | meta | 与 admin 差异 |
|------|------|--------------|
| /monitoring、/monitoring/history | `{requiresAuth:true}` | 同路由同组件树；**v1.3**：组件内按角色渲染子集视图（变更面入口不渲染，观测面无差异——原「无 role 分支」表述随变更类操作出现而修订） |
| 框架菜单 | — | menuList 下发的 monitoring 菜单项对 admin/readonly 同样可见（服务端按 ADR-018 全可看下发） |

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | Action 与 admin 文档/API 文档一致，无 readonly 专属虚构接口 | ✅ 12 Action（metricsSnapshot/metricsHistory/processesTop/systemInfo/layoutGet/layoutSave/alertRuleList/alertList/historyRetention/notifyChannelList/notifyChannelDetail/notifyLogList）= api 3.3 readonly ✓ 项全集（v1.3 +8） |
| 2 | 负空间检查：api 3.3 权限矩阵 ✗ 项逐项对应 | ✅ 10/10（告警规则 3 + 进程结束 1 + 进程优先级 1 + 保留天数 1 + 通知渠道 4，第 2 节表；v1.3 起由「全等视角」改为子集视角） |
| 3 | 只读视图与 admin 视图共用页面/字段/控件定义（观测面无字段差异；变更面入口不渲染） | ✅ 第 6 节引用声明 |
| 4 | S8 字典同源 enums.ts（九枚举取值逐字一致，v1.3 +alert_metric / alert_event_kind / notify_channel_type / notify_send_status / notify_event_kind / process_signal） | ✅ 第 3 节 |
| 5 | 轮询纪律/数据边界呈现/不虚构数据纪律同 admin 第 8 节 6/7/8 项 | ✅（复用同一组件实现） |
| 6 | ADR-018 边界落法说明：禁变更=10 项负空间入口不渲染；禁终端=本模块无终端对象；禁上传下载=本模块无上传下载入口 | ✅ 第 2 节负空间声明 |
| 7 | v1.1 网卡明细为查看类：只读视角与 admin 逐字一致，无新增负空间（明细表无操作列） | ✅ 第 6 节 |
| 8（v1.3） | 机密不可见对两角色一致：通知渠道清单仅「已设置」标签，任何角色无回显入口；canSetPriority / canKill 标记只读角色无入口消费 | ✅ 第 2 节 / 第 6 节（api I-19） |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.3（B5 文档同步，不升版本） | 2026-12-21 | 文档同步 | 随 admin v1.5 同步：路径裁定与权限键注记；readonly 负空间/Action 零变化 |
| v1.3（Gate 1 订正，不升版本；B5 文档同步） | 2026-12-21 | rule_changed | **Gate 1 订正（05-reports/gate1-v081-B5-2026-12-20.md，用户裁定 2026-12-21）**：**W-08**——边界依据与第 2 节越界兜底现况描述旧守卫名 RoleRequired → RequirePerm（权限键见 3.3）；头部最后更新同步；零 Action / 零负空间 / 零字典变更 | 边界依据 / 第 2 节 / 头部 |
| v1.3（Gate 1 订正，不升版本） | 2026-12-21 | rule_changed | Gate 1 订正落实（05-reports/gate1-v081-B1-2026-12-20.md，用户裁定 2026-12-21）：**W-01**——第 2 节 historyRetention Action 行与第 6 节补「设备」下拉数据源说明（GET /monitoring/history/retention 响应 devices:{disk,net}，api v1.5 additive；进入 history 页拉取一次，随 admin 轮询纪律 I-02），只读视角与 admin 逐字一致；**I-05**——头部「最后更新」括号嵌套笔误订正（v1.2 与 v1.1 条目括号闭合，内容不变；缺 v1.2 独立变更行为既有现象、行序不动）。零 Action / 零负空间 / 零字典变更（涉及节：头部/2/6/9） |
| v1.3 | 2026-12-20 | 增量 + 负空间扩展 | v0.8.1 B1 增量随 api-monitoring.md v1.5 / admin v1.5 联动（ADR-034 / ADR-036 设计默认待复核）：①Action 4→12（+layoutGet / layoutSave 补登、alertRuleList / alertList 补登、historyRetention、notifyChannelList / notifyChannelDetail、notifyLogList）；②「全等视角 / 无负空间」口径作废——负空间 0→10（告警规则 3、进程结束与优先级 2、保留天数 1、通知渠道 4：入口不渲染而非禁用）；③第 1 / 3 / 4 / 5 / 6 / 7 节同步（业务类型、字典、只读查看面、路由子集视图）；④第 8 节检查 1 / 2 / 4 / 6 计数与口径同步、+检查 8（涉及节：1/2/3/4/5/6/7/8/9） |
| v1.1 | 2026-11-30 | 增量 | v0.7 迭代增量（C4 多网卡明细，数据源升 api v1.1）：只读视角与 admin 视角仍**完全一致**——实时快照网络区块下的「网卡明细」表（admin 文档 Card B-1）对只读用户同等可见（ADR-018 全可看）；Action（4 个 GET 全等）、页面、字典、负空间（无）均不变；**Gate 1 订正（不升版本）**：头部「唯一数据源」指针 api-monitoring.md v1.1 → v1.2；界面零变更（admin 文档 Card B-1 tooltip 改为「默认只列物理网卡」随公共页定义逐字复用） |
| v1.0 | 2026-11-12 | initial | 首次生成：只读视角与 admin 视角**完全一致**（4 Action 全等、2 页面全等、无负空间、无禁用分支）——本模块零写接口使 ADR-018 差异面为空，公共页定义单一事实源 = admin 文档 |

> FX 清单执行方式同 admin 文档第 9 节注记（清单文件未随 payload 发布，按 9 节结构落实 + 第 8 节自查；全量留待 Gate 1）。
