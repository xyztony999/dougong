# 斗拱面板 系统监控（monitoring）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v1.5 |
| 状态 | 稳定 |
| 最后更新 | 2026-12-21（**B5 文档同步订正，不升版本**：PRD 待复核-4 裁定落定——既有 6 条非标准路径（GET/POST /monitoring/layout、GET /monitoring/alerts、POST /monitoring/alert/rule/{create,update,delete}）**全部保留不改名**（已发布接口，改名属破坏性变更），作为永久例外登记；3.1/3.3 补登 account-auth v2.12 权限键映射 monitoring.view / monitoring.manage（对齐 B4 落码现况；内置角色行为不变）；6.1 +B5 行）；2026-12-21（**Gate 1 订正，不升版本**：W-01 history/retention 响应 +devices:{disk,net} 设备清单（设备下拉数据源，additive）、W-04 5.1 通知渠道 / 发送记录消费方措辞改页头独立入口 Drawer、W-05 迁移 037 去种子行改启动 EnsureSingleton、W-08② D-06 / D-07 / 4.1.4 / 3.2 旧口径划改、I-01 process/priority 响应 +niceBefore；ADR-034 / ADR-036 设计默认经用户 2026-12-21 确认）；2026-12-20（v1.5 interface_added / table_added / rule_added / enum_added（v0.8.1 B1，ADR-034 / ADR-036 设计默认待复核）：监控历史落库——新增迁移 037（monitoring_history_setting + monitoring_minute + 三张明细子表）、/metrics/history 扩长窗口与分设备参数、新增 GET /monitoring/history/retention 与 POST /monitoring/history/retention-update；告警通知渠道——新增迁移 038（monitoring_notify_channel + monitoring_notify_log）与资源 notify-channel〔list / detail / create / update / delete / test〕、notify-log〔list〕；进程优先级——新增 POST /monitoring/process/priority；错误码 +MON_009~013；枚举 +notify_channel_type / notify_send_status / notify_event_kind，metric_window 扩三值，补登 alert_metric / alert_event_kind / process_signal；**补登 v0.8.0 已落码的告警规则 / 告警事件 / 进程结束契约**（迁移 030 与 5 个接口，D-18）；接口 6→22；新增第 2 章跨聚合根设计；输入 d0-clarification-v081-2026-12-20.md §1.1 第 2 / 6 项 / §3 / §4、prd-monitoring.md v1.3）；2026-12-15（v1.4 布局 cards 可附加说明卡与快捷入口，体积上限 16KB）；2026-12-10（v1.3 概览布局偏好：三栏拆卡+卡片/模块入口自定义〔D0：d0-clarification-monitoring-layout-2026-12-10.md，存库按用户迁移 028〕+ TopN 10→50；2026-11-30（v1.2 用户裁决落实：网络合计口径（合计=所列物理网卡之和）获确认；D-09 ⑤ 与 history network 条目登记口径变更的影响——趋势缓冲随面板重启清零，升级后不出现新旧口径混合；版本更新说明只写口径变更本身（Gate 1 订正后措辞）；零接口变更、零错误码、零枚举变更。v1.1 v0.7 迭代增量：C4 多网卡明细——快照响应 net 组 +interfaces[] 逐网卡速率，合计口径改为所列网卡之和；零新接口、零错误码、零枚举变更）；2026-12-21（**Gate 1 订正，不升版本，B5 文档同步**：W-08 现况描述旧守卫名 RoleRequired → RequirePerm（权限键见 3.3）（1.5 / 3.2 / 5.1）；6.1 +Gate 1 订正行） |
| 输入 | **prd-monitoring.md v1.3（v0.8.1 B1 增量：完备性复检通过 G 5/5·T 适用 6/6·N 4/4；监控历史落库 / 告警通知渠道 / 进程优先级 ADR-034 / ADR-036）、domain-model.md v1.33（monitoring 域：+3 聚合根、+1 配置实体、metric 落库）、d0-clarification-v081-2026-12-20.md §1.1 第 2 / 6 项 / §3 / §4**；prd-monitoring.md v1.2（完备性检查通过：G 5/5、T 适用 3/3、N 4/4；FR-10 网卡收发速率分设备查看；v1.2 用户裁决：网络合计口径确认与版本更新说明要求）、**用户裁决（2026-11-30，监控的网络合计口径）**、domain-model.md v1.2（monitoring 域：2 值对象，无聚合根）、d0-clarification-monitoring.md、d0-clarification-v0.7-iteration-2026-11-30.md（C4）、D1 三文档（BA/AA/FL v1.1） |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3；**2026-11-30 订正**——本格原写「无激活技术栈（ACTIVE_STACKS 为空）——按通用 REST/JSON 契约设计」，与 profile 已激活 go-vue3 的现状不符）；认证=HttpOnly Cookie 会话（R-02）；鉴权=RBAC 两角色边界矩阵（ADR-018）；包络字段沿全项目既有契约 `message`（栈规约 §1 `msg` 的项目级统一偏差）；路径沿项目三段式 `/domain/resource/action`（G1-08，栈规约 §3 REST 形态的项目级裁剪）；~~**零持久化**（ADR-014：无表、无 DDL、无 SQL）~~ → **v1.5 起有持久化**（ADR-034 取代 ADR-014：分钟历史落库〔迁移 037〕+ 通知渠道与发送记录〔迁移 038〕；告警规则表〔迁移 030〕为 v0.8.0 落码补登；实时层与环形缓冲仍在内存） |

## 1. 模块设计概述

### 1.1 业务背景及目标

系统监控是斗拱面板的只读观测服务：为登录运维者提供所在服务器的实时快照（CPU 总/分核、内存、磁盘容量与 IO、网络上下行、负载）、TOP 进程清单、近 1h/24h 历史趋势与系统信息。数据由后台采集链路持续生产（3 秒采样 → 1 分钟聚合 → 进程内环形缓冲 1440 条 ≈ 24h，ADR-014 不落库），接口侧全部为只读查询（admin/readonly 同等可用，ADR-018）。它是登录后首页可见性的直接来源（idea.md §6 M1 验收），并被 panel-core 仪表盘页消费（D0 模块定位）。**v1.5 增量（2026-12-20，v0.8.1 B1）**：①分钟条目落面板数据库（ADR-034）——重启不丢、默认保留 30 天可配 7~365 天，支持近 7 天 / 30 天 / 自定义窗口与按单块磁盘 / 单块网卡回看，长窗口自动降采样；②告警通知渠道（ADR-036）——SMTP、通用 Webhook 与企微 / 钉钉 / 飞书 / Telegram 预设，机密加密不回显，告警触发 / 解除时后台发送并留存发送记录，失败不影响告警；③进程优先级调整（仅 nice 值）。模块由「纯只读」变为「查看两角色 + 变更类仅管理员」；告警规则 / 事件与进程结束为 v0.8.0 已落码能力的契约补登（D-18）。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | 周期采样与环形缓冲维护（后台机制）、实时快照/历史趋势/TOP 进程/系统信息四类只读查询接口；**v1.5：分钟历史落库与保留清理、长窗口 / 分设备趋势查询、历史保留天数设置、告警通知渠道管理与发送记录、进程优先级调整；补登 v0.8.0 已落码的告警规则管理、告警事件与当前告警查看、进程结束** |
| 本模块不做（接口边界） | ① systemd 服务管理——归 service-mgmt；② ~~告警/通知——非目标~~ → **v1.5 翻转**（告警规则 / 事件为 v0.8.0 落码补登，通知渠道为 v1.5；**仍不做**：告警自动处置、短信 / 电话等付费通道、通知模板自定义与多级升级策略）；③ ~~进程操作（kill/优先级）——不做~~ → **v1.5 翻转**（进程结束为 v0.8.0 落码补登，nice 值调整为 v1.5；**仍不做**：实时优先级 / 调度策略、进程守护与自动拉起）；④ 监控页面外壳与导航——归 panel-core；⑤ ~~历史数据落库与 >24h 回看——ADR-014 拍板不落库~~ → **v1.5 翻转**（ADR-034：分钟条目落库；秒级原始采样与 TOP 进程历史仍不留存，面板内不提供 CSV 导出）；⑥ 认证/鉴权本体——复用 account-auth 中间件（本模块仅声明依赖）；⑦ 通知服务的接口地址与签名算法以各平台官方文档为准，实现期核对（D-17） |
| 与存储的关系 | ~~零持久化~~ → **v1.5 起有持久化**：monitoring_history_setting（单行配置）+ monitoring_minute（分钟主表）+ monitoring_minute_mount / monitoring_minute_disk / monitoring_minute_net（三张明细子表），迁移 037；monitoring_notify_channel + monitoring_notify_log，迁移 038；monitoring_alert_rule，迁移 030（v0.8.0 落码补登）。实时层条目与环形缓冲仍在进程内存（近 24 小时窗口的首要读取源，D-12）；告警事件为进程内环形记录（200 条，重启清零，不建表） |

### 1.3 设计决策

| # | 决策 | 理由 |
|---|------|------|
| D-01 | 数据供给形态=**REST 拉取（轮询）**，不建 WS 推送通道：快照/TOP 前端轮询间隔建议 3s（与采样周期一致），趋势仅在切换窗口/维度时拉取一次 | 数据源 3s 采样，轮询已达更新上限；避免常驻长连接内存/连接开销（<60MB 轻量哲学）；终端 WS 场景归 terminal，监控无此必要。**关闭 prd-monitoring.md 待对齐-1** |
| D-02 | 度量单位与精度口径：速率一律 bytes/s（B/s）整数、百分比 1 位小数、容量 bytes 整数、负载原值（2 位小数）、uptime 秒整数；人类可读格式化归前端（D4/呈现层） | 接口层统一 SI 基本单位，消除单位歧义；前端按需格式化 |
| D-03 | 历史趋势响应统一形状 `series[]`：`{key, label, unit, points:[{ts, v}]}`，`v=null` 表达该分钟缺失（采样失败/未覆盖）；响应级 `startTime`（数据起点，表达重启清零边界）+ `partial`（窗口内存在缺失） | 单一形状承载全部维度（磁盘分设备/多序列），gap 与清零边界显式表达；**关闭 prd-monitoring.md 待对齐-3 字段形态部分**（呈现归 D4） |
| D-04 | CPU 趋势子口径走查询参数 `scope`（metric_scope{total, per_core}，默认 total，仅 dimension=cpu 时合法）；实时快照单响应两层（totalPercent + perCore[]）无需参数 | 快照一次拿全（页首渲染），趋势按需选择口径避免默认下发分核矩阵（核数×1440 点）；**关闭 prd-monitoring.md 待对齐-4 接口部分** |
| D-05 | 缓冲内存估算与护栏：单条目≈2KB（16 核/≤8 磁盘/≤8 网卡 + TOP 50 进程口径〔v1.3：10→50，单条目 +≈4KB、总量 ≈ ≤7MB〕），1440 条 ≈ ≤3MB；不设设备数截断（如实记录），超大规格主机（>64 核或 >16 盘）由 B 阶段实测复核 | 远低于面板 <60MB 预算（idea.md §6）；不虚构截断规则，估算口径显式记录待实测 |
| D-06 | 混合模式（MIXED）声明：全部对象实际为自管（无外部数据源；~~只读、R-09 零外呼~~ **v1.5 修订，Gate 1 订正 W-08**：告警通知的外呼仅向管理员主动配置的地址发送，属 R-09「用户主动」例外语义，ADR-036），不设 manage_mode 字段，权限管控按角色区分 | 分册 Step 2 默认混合模式；本模块无托管侧；~~无写侧~~ **v1.5 起有变更类接口（进程优先级 / 保留天数 / 通知渠道与补登的告警规则 / 进程结束）与持久化（1.2 / 3.3，Gate 1 订正 W-08）** |
| D-07 | 查询**以非分页单范围读为主**（**v1.5 修订，Gate 1 订正 W-08**：发送记录 notify-log/list 为公共分页查询〔4.6.4〕；历史趋势扩为长窗口降采样读〔D-11 / D-12〕、仍为单范围）：快照/TOP/系统信息为单点读；历史趋势以窗口为范围一次返回，窗口内无数据返回空 series + startTime=null（code=0，非错误流） | 监控查询天然幂等且量级有界（1440 点上限）；空数据为常态（重启初期），以正常响应表达 |
| D-08 | 采集失败不虚构数据：单指标失败该值缺失（趋势 v=null/快照字段置空并标注），系统信息部分失败失败字段 null + errors[] | R-14 精神延伸至数据侧：不伪造默认值；快照携带采集时间戳可辨识数据新旧 |
| D-09 | **分网卡速率与所列网卡口径（v1.1，C4）**：①采样改逐接口读取计数器（gopsutil `net.IOCounters(pernic=true)`），每块网卡独立维护差分基线，速率 = 计数差 / 实际流逝时间（与既有合计同式，D-02 bytes/s 整数；新出现或计数回绕的网卡当轮速率为 null，下一轮起有值）；②**所列网卡 = 物理网卡**——判定依据为存在 `/sys/class/net/{name}/device`（PCI/USB/平台设备入口），由此一并排除回环（lo）、容器与网桥虚拟接口（docker0 / veth* / br-* / virbr*）、bond / VLAN 子接口 / tun·tap·wg 等全部虚拟接口；**回退规则**：按物理判定一块网卡都没有时（WSL、LXC 等虚拟化环境里接口没有 device 入口），改用名称规则「非回环且名称不以 docker / veth / br- / virbr 开头」；③**合计 `net.upBps / net.downBps = 所列网卡速率之和**（替代 v1.0 的「系统全部接口求和」——旧口径把回环流量〔应用连本机数据库等〕算进网络速率，且在有 bond/桥接/VLAN 的机器上父子接口重复计数）；合计只累加本轮有值的网卡，全部网卡都无值时合计为 null；④逐网卡速率**仅驻留实时层**（最新采样单槽位），不写入分钟聚合条目、不进环形缓冲——分网卡历史趋势不做，缓冲内存估算 D-05 不变；⑤口径变更的影响如实登记：趋势缓冲为进程内环形缓冲、随面板重启清零（I-04），升级必然重启面板进程，因此**升级后不出现新旧口径混合**，趋势图网络维度无口径台阶，无需补正、不为此给缓冲条目增加口径字段；**版本更新说明只写口径变更本身（v1.2，用户裁决 2026-11-30 接受新口径；Gate 1 订正措辞）——现象：升级后网络速率合计通常低于旧版；原因：只统计物理网卡，不再计入回环与虚拟接口；无持续时间**；⑥判定规则为编译期常量，非用户可配、无写面 | D0 v0.7 C4「监控页按网卡分别展示收发速率（现状只有汇总）」；取「物理网卡」而非名称黑名单为主判据的理由：bond/桥接/VLAN/隧道等父子接口会使合计重复计算，物理判定一次覆盖，名称规则只作虚拟化环境回退；合计取所列网卡之和使「合计 = 各行相加」恒成立（界面上可直接核对） |
| D-10 | **落库形态与写入纪律（v1.5，ADR-034）**：分钟聚合条目在写入环形缓冲的同时写入 SQLite——主表 monitoring_minute 一行一分钟（时间戳、CPU 总使用率、分核使用率 JSON、内存、负载、磁盘 IO 与网络合计），明细子表逐挂载点容量（monitoring_minute_mount）、逐磁盘读写速率（monitoring_minute_disk）、逐网卡收发速率（monitoring_minute_net）；写入由后台串行写入器执行（每分钟一次批量事务，单分钟写入目标 <100ms，不占用采样协程）；**写入失败只记面板运行日志、不重试该分钟**（该分钟在历史视图中为缺口），下一分钟照常；分钟聚合条目 MinuteEntry 相应扩逐磁盘 / 逐网卡的分钟级速率（原「逐网卡仅实时层」限制解除：实时层单槽位照旧，分钟条目新增逐设备结构供落库；环形缓冲条目的既有字段不变） | 重启不丢历史要求有持久化；只存分钟条目使量级可控（常规服务器约 1MB / 天，30 天约 30~40MB）；失败不重试——监控数据缺失可接受，不能拖慢采样 |
| D-11 | **降采样规则（v1.5，prd D2 口径-1）**：窗口跨度 ≤24h 不降采样（1 分钟步长）；≤7 天步长 5 分钟；≤30 天步长 30 分钟；≤90 天步长 6 小时；更长步长 1 天——保证点数 ≤ 约 1440；聚合口径：速率与使用率类取时段**均值**、容量类取时段**末值**、分核使用率同样取均值；聚合在 SQL 侧按时间桶完成（GROUP BY 桶起点）；数据缺口（面板停机、写入失败、设备当时不存在）在序列中为 v=null（断线呈现），不补零不插值；响应新增 `step`（步长秒）供前端定位点间隔 | 长窗口一次返回上百万个原始点不可行；均值保留趋势、末值保留容量快照语义；缺口显式表达沿 D-03 |
| D-12 | **近 24 小时窗口的读取源与回落（v1.5）**：last_1h / last_24h **优先读环形缓冲**（零数据库读取，D-01 / D-05 性能口径不变）；缓冲尚未覆盖的时段（面板重启后 24 小时内）**回落读落库数据补齐**（同为 1 分钟步长，无口径差）——重启不再导致近 24 小时趋势清零；落库功能上线之前的时段仍无数据；`startTime` 语义扩展为「窗口内最早有效点」，`dataStart` 为落库最早可回看时间。长窗口（last_7d / last_30d / last_custom）只读落库 | 「重启不丢历史」应对全部窗口成立；稳态下缓冲命中、不增加数据库读取；原 I-04「startTime ≥ 进程启动时刻」约束相应改写（见 4.1.1 I-04 v1.5） |
| D-13 | **历史保留设置（v1.5）**：单行表 monitoring_history_setting（保留天数，默认 30，可设 7~365；沿 file-manager trash_cleanup 单行配置先例）；**单例行不由迁移种子行写入——面板启动时经 EnsureSingleton 写入（幂等 INSERT OR IGNORE，每次启动执行；Gate 1 订正 W-05：迁移 037 只含结构变更、不含数据写入，沿 panel_config I-P01 先例）**；修改即时生效——调小在下一次每日清理删除超期数据（确认框写明将删除的最早日期），调大不恢复已删除数据；每日清理一次，面板启动时距上次清理超过 24 小时补跑一次；GET /monitoring/history/retention 回显当前值、落库最早可回看时间、数据占用估算（按表页数估算）与最近清理结果，**并回显 devices:{disk:[],net:[]}——该维度落库明细中出现过的设备清单（Gate 1 订正 W-01 additive：历史页「设备」下拉选项与 history 的 device 参数校验的数据源）**；修改写审计 monitoring_retention_changed（detail={from, to}） | 保留期是磁盘占用与回看需求的权衡，交由管理员决定；单行表而非配置文件——可在页面修改且即时生效 |
| D-14 | **进程优先级调整=只调 nice 值（v1.5，prd D2 口径-3）**：POST /monitoring/process/priority {pid, nice}，nice ∈ [-20, 19] 整数（值越小越优先）；拒绝对象——pid ≤ 1 与面板自身进程（MON_012）；设置经 setpriority(PRIO_PROCESS) 系统调用，系统拒绝或进程已退出如实返回 MON_013（非 root 运行时调小 nice 会被内核拒绝——不虚报成功）；TOP 进程条目 +`nice`（当前值，经 gopsutil 读取）与派生标记 `canSetPriority` / `canKill`（pid > 1 且非面板自身，供前端决定是否渲染入口）；调整立即生效、不跨进程重启保留；审计 process_priority_changed（detail={pid, name, niceBefore, niceAfter}）；不提供实时优先级 / 调度策略 | d0 §3「只允许调整 nice 值」——实时优先级可让失控进程饿死系统服务；系统拒绝如实返回沿 MON_007 先例 |
| D-15 | **通知渠道数据模型与机密处理（v1.5，ADR-036）**：monitoring_notify_channel——name（唯一，≤64）、type（notify_channel_type）、enabled、rule_ids（JSON 数组，空=全部规则）、notify_recover（默认 true）、config（JSON 非机密：smtp=host / port / encryption∈{none,starttls,ssl,auto} / username / from / recipients[]；webhook=url / method∈{GET,POST}；telegram=chatId；企微 / 钉钉 / 飞书无）、secret_cipher（机密密文：按类型一个 JSON 对象整体加密——smtp=password；webhook=headers〔自定义请求头，常含鉴权值〕；wecom / dingtalk / feishu=webhookUrl〔地址内含机器人密钥〕+ 钉钉 / 飞书可选 signSecret；telegram=botToken）；**AES-256-GCM**（密钥文件 monitoring-notify.key，面板数据目录 0600，沿 db-cred.key / backup-s3.key 先例）；保存后只回显 `secretSet:boolean`，编辑时机密留空=不修改、填写=整体替换；任何接口不回显明文与密文，审计 detail 不含 config / secret；渠道上限 10 条（MON_010），名称重复 MON_011 | 机器人 Webhook 地址与自定义请求头本身即凭据（拿到地址即可向群发消息），与密码同等对待；整体加密避免逐字段判定的遗漏；只写不回显沿全项目凭据先例 |
| D-16 | **通知发送链路（v1.5，prd D2 口径-2）**：告警引擎产生 open / close 事件后入进程内队列，发送协程串行消费（不阻塞采样与告警判定）；路由——对每个「启用」渠道：其 rule_ids 为空或包含该规则标识即投递；close 事件仅当渠道 notify_recover=true 才投递，且**规则被修改 / 停用 / 删除导致的 close 不投递**；每个「事件 × 渠道」最多尝试 3 次（间隔 5 秒 / 30 秒），每次超时 10 秒；结果写 monitoring_notify_log（一条记录，attempts 记实际次数，成功即停止）；失败只进记录、不影响告警、不自动补发；面板重启时队列中未发送的事件丢弃（不写记录）；测试消息（POST …/notify-channel/test）同步发送（超时 10 秒、只尝试 1 次）并写一条 kind=test 的记录；发送记录保留 30 天，每日与历史清理同一调度删除；消息正文为内置文本模板（告警=规则名 / 指标当前值与阈值 / 已持续时长 / 主机名 / 时间；恢复=规则名 / 恢复时间 / 持续了多久；测试=固定文本），不做模板自定义 | 失败的告警仍可在概览横幅看到，通知只是补充通道；重试 3 次覆盖瞬时网络抖动，更多重试会放大故障；规则变更导致的关闭若也发通知，改一次规则会收到一批「恢复」 |
| D-17 | **通知适配器契约（v1.5，ACL——notifyx）**：`Notifier { Send(ctx, ch Channel, msg Message) error }`，按 type 路由；外部协议模型不渗透领域模型。**各预设的接口地址、请求体与签名算法按模型既有知识书写，本设计会话未联网核实，实现期必须以各平台官方文档逐项核对并把结论回写本决策**：①smtp——标准 SMTP 会话（STARTTLS / SSL 按配置），LOGIN / PLAIN 认证，发件人=from、收件人=recipients；②webhook——按 method 发 JSON 载荷 `{event, rule, metric, value, threshold, hostname, time, message}`，附带自定义请求头，2xx 即成功；③wecom——群机器人 webhook 地址 POST 文本消息，返回体 errcode=0 即成功；④dingtalk——群机器人 webhook 地址 POST 文本消息（开启加签时在地址附 timestamp 与 sign，sign=以签名密钥为密钥对「timestamp\n签名密钥」做 HmacSHA256 后 Base64 再 URL 编码），返回体 errcode=0 即成功；⑤feishu——群机器人 webhook 地址 POST 文本消息（开启签名校验时在请求体附 timestamp 与 sign，sign=以签名密钥为密钥、以「timestamp\n签名密钥」为消息做 HmacSHA256 后 Base64），返回体 code=0 即成功；⑥telegram——Bot API sendMessage（地址含机器人令牌），请求体 chat_id 与 text，返回体 ok=true 即成功。地址须为 https（http 拒绝，R-14） | 预设把常用渠道的接入成本降到「填一个地址」；接口细节属于外部系统、会变，故显式标注核对义务而不当作既定事实 |
| D-18 | **v0.8.0 已落码契约补登（告警规则 / 告警事件 / 进程结束）**：告警规则表 monitoring_alert_rule（迁移 030：metric∈{cpu,mem,disk,load}、threshold、duration_minutes 1..1440、enabled，上限 20 条〔MON_008〕），接口 `GET /monitoring/alert/rules`（两角色）、`POST /monitoring/alert/rule/create / update / delete`（admin+CSRF；规则不存在 MON_005；审计 alert_rule_create / update / delete）；告警判定在每轮采样后进行——持续超阈值达 duration_minutes 触发（open）、回落或规则变更关闭（close），事件与当前告警为进程内环形记录（200 条，重启清零，不建表），接口 `GET /monitoring/alerts`（两角色）→ `{active[], events[]}`；进程结束 `POST /monitoring/process/signal {pid, signal∈{term,kill}}`（admin+CSRF；pid ≤ 1 或面板自身拒绝 MON_006；发送失败 MON_007；审计 process_signal——成功与拒绝均记）。**既有路径偏差登记**：`GET /monitoring/alerts`（两段式）、`/monitoring/alert/rule/*`（四段式）与 v1.3 的 `/monitoring/layout`（两段式、写操作为 POST）偏离本项目「三段式 + 资源 / 动作命名」惯例——本轮不改动已落码路径（避免破坏性变更），是否改名并保留旧路径过渡归 B5 文档同步批次裁定；**B5 裁定（2026-12-21）：既有路径全部保留不改名（已在 3.1 登记为永久例外，PRD 待复核-4 关闭）**；本轮新增接口一律三段式 | 这些能力已在代码中（backend/internal/api/monitoring/routes.go:40-52、service/monitoring/alert.go:22-31、signal.go:17-24），文档此前未同步；通知渠道绑定规则、进程优先级与进程结束并列，都必须有契约可引用，故在依赖处补登 |
| D-19 | **枚举补登与扩值（v1.5）**：alert_metric{cpu,mem,disk,load}（告警规则指标）、alert_event_kind{open,close}（告警事件类型，内存事件字段）、process_signal{term,kill}（进程结束信号）——三者为 v0.8.0 已落码取值域，本轮 D3 补登入池；新增 notify_channel_type / notify_send_status / notify_event_kind（D2 已入池）；metric_window 扩 last_7d / last_30d / last_custom（D2 已入池） | 枚举引用必须有定义（G1-07）；补登使 M3 对补登接口同样成立 |

### 1.4 领域对象总览

| 领域对象 | 分类 | 承载 | 服务接口 |
|---------|------|------|---------|
| metric（监控指标条目） | 值对象 | 进程内环形缓冲（1min × 1440，滚动淘汰——近 24 小时窗口首要读取源）；**v1.5：分钟条目落库 monitoring_minute + 三张明细子表（迁移 037）** | /monitoring/metrics/snapshot、/monitoring/metrics/history、/monitoring/processes/top |
| system_info（系统信息投影） | 值对象 | 实时获取不持久化；无表 | /monitoring/system/info |
| 历史保留设置（v1.5） | 域内对象-配置实体 | 单行表 monitoring_history_setting | /monitoring/history/retention、/monitoring/history/retention-update |
| monitoring_alert_rule（告警规则，v1.5 补登） | 聚合根 | 表 monitoring_alert_rule（迁移 030，v0.8.0 落码） | /monitoring/alert/rules、/monitoring/alert/rule/{create,update,delete} |
| monitoring_notify_channel（通知渠道，v1.5） | 聚合根 | 表 monitoring_notify_channel（迁移 038；内嵌值对象「通知机密」） | /monitoring/notify-channel/{list,detail,create,update,delete,test} |
| monitoring_notify_log（通知发送记录，v1.5） | 聚合根 | 表 monitoring_notify_log（迁移 038） | /monitoring/notify-log/list |

v1.4 及之前：无聚合根（D2 判定：A1-A4 全不通过，只读观测流）、无子流程。**v1.5**：+3 聚合根（monitoring_alert_rule 补登、monitoring_notify_channel、monitoring_notify_log——判定见 domain-model.md v1.33 第一部分 monitoring 小节）+ 1 配置实体 + 1 子流程（监控历史保留清理任务）；告警事件、通知发送队列、进程操作（结束 / 优先级，作用对象为系统进程实况）不建模；仍无关联领域对象（不持有任何外部域 ID）、无领域事件与 MQ（单机单体，R-09）。

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| panel-core（仪表盘页） | 被依赖 | OHS：监控数据读取契约（本模块 GET 接口，见 5.1）；供给形态 REST 拉取（D-01） |
| account-auth | 遵奉者 + 消费 | 全部接口位于 Cookie 会话后（R-02，AuthRequired）；查看两角色、变更仅 admin（ADR-018，RequirePerm（权限键见 3.3））；**v1.5：变更类操作写审计（OHS：AuditService.Record，同事务）** |
| 操作系统（本机） | 数据源 + 动作通道 | 进程内采集（gopsutil 选型，idea.md §5.3）；**v1.5：进程优先级经 setpriority 系统调用（D-14）**；非外部系统对接，无 ACL 必要（R-09 零外呼） |
| 通知服务（SMTP 服务器 / Webhook 端点 / 企业微信 / 钉钉 / 飞书 / Telegram 接口，v1.5） | ACL（外部系统） | notifyx 通知适配器封装（D-17）；仅向管理员主动配置的地址发送（R-09 用户主动例外语义，ADR-036）；未配置渠道时本模块无任何外呼 |
| SQLite（面板数据库，v1.5） | 存储 | 分钟历史、保留设置、通知渠道与发送记录落库（迁移 037 / 038）；告警规则表为 v0.8.0 落码补登（迁移 030） |

> 跨聚合根设计（第 2 章）：**v1.5 起适用**——本模块有 3 个聚合根且存在引用关系（渠道绑定规则、发送记录引用渠道与规则），见第 2 章。

## 2. 跨聚合根设计（v1.5 新增——3 聚合根）

### 2.1 聚合根关系图

```
monitoring_alert_rule（告警规则，聚合根；迁移 030）
    ▲
    │ rule_ids[] 引用（同域聚合引用，非父子隶属；空数组=全部规则）
monitoring_notify_channel（通知渠道，聚合根；迁移 038）
    │ 1:1 通知机密（内嵌值对象，密文列）
    │
    │ 写入时快照引用 channel_id + rule_id（规则名冗余快照）
    └────> monitoring_notify_log（发送记录，聚合根；迁移 038；只追加，30 天清理）

monitoring_minute / monitoring_minute_mount / monitoring_minute_disk / monitoring_minute_net
    —— metric 值对象的落库载体（非聚合根）；历史保留设置为域级配置实体（单行表）
告警事件（open / close）——进程内环形记录（200 条，重启清零，不建表），由告警引擎产生并驱动通知发送编排
```

### 2.2 跨聚合根不变量

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-10（v1.5） | 通知渠道 rule_ids 中的每个标识都对应一条现存告警规则（或数组为空） | 创建 / 编辑渠道时校验，引用不存在的规则→AUTH_012 data.fields[{field:"ruleIds"}]；删除规则时在同一事务内从所有渠道的 rule_ids 中移除该标识（不阻断删除） |
| I-11（v1.5） | 发送记录对渠道与规则的引用为写入时快照（channel_id / rule_id + 规则名快照）；删除渠道或规则不级联删除历史记录 | 存储层无级联路径；列表对已删除对象按快照名呈现并标注「已删除」 |
| I-12（v1.5） | 每个「事件 × 渠道」至多一条发送记录（一次事件处理内只追加一次，重试在记录落库前完成） | 发送协程串行处理（单写者），结构保证 |
| I-13（v1.5） | 落库分钟表按分钟时间戳唯一（主表 ts 为唯一键）；明细子表按（ts, 设备名）唯一 | 唯一索引；写入冲突即跳过该分钟（幂等重放保护） |

### 2.3 跨聚合根编排

| 编排 | 触发 | 步骤 |
|------|------|------|
| 告警通知发送编排（v1.5） | 告警引擎产生 open 事件，或指标回落产生 close 事件（规则变更导致的 close 不触发，D-16） | 事件入进程内队列 → 发送协程取出 → 选出投递渠道（启用 且〔rule_ids 为空 或 含该规则〕；close 另需 notify_recover=true）→ 逐渠道调用通知适配器（最多 3 次尝试，5s / 30s 间隔，单次超时 10s）→ 追加 monitoring_notify_log（status / attempts / httpStatus 或 errorSummary / durationMs）→ 失败不影响告警、不补发 |
| 规则删除编排（v1.5 补登） | POST /monitoring/alert/rule/delete | 关闭该规则未解除告警（close 事件，不发通知）→ 删除规则行 → 同事务从所有渠道 rule_ids 移除该标识（I-10）→ 审计 alert_rule_delete |
| 监控历史保留清理编排（v1.5，子流程） | 每日调度（启动时距上次超过 24 小时补跑） | 读保留天数 → 删除主表与三张明细子表中早于「当前时间 − 保留天数」的行（同事务）→ 写回最近清理时间 / 删除行数 / 失败原因 → 同一调度删除 30 天前的发送记录 → 均不写审计（治理动作） |

## 3. 应用/基础设施层设计

### 3.1 接口规范

| 项 | 规范 |
|----|------|
| 路径格式 | `/monitoring/{resource}/{action}` 三段式；资源复数（metrics/processes）或单数（system）按语义；**v1.5 新增资源**：notify-channel、notify-log、history（动作 retention / retention-update）、process（动作 priority）；**既有偏差登记（不改）**：`GET /monitoring/alerts`（两段式）、`/monitoring/alert/rule/{create,update,delete}`（四段式）、`/monitoring/layout`（两段式，**GET 读取 + POST 保存**——PRD 原文误写 PUT，以本文与代码为准）为 v0.8.0 / v1.3 已落码路径，本轮新增接口一律三段式；**B5 裁定（2026-12-21）：既有路径全部保留、不改名**（已发布接口改名属破坏性变更且无收益），作为永久例外登记（D-18），PRD 待复核-4 关闭 |
| HTTP 方法 | 读=GET；写=POST（v1.3 布局保存；**v1.5：进程优先级、保留天数修改、通知渠道增删改与测试**；补登：告警规则增删改、进程结束） |
| 响应格式 | `{"code": 0, "message": "ok", "data": {...}}`；code=0 成功，非 0 见 3.4 错误码（与 account-auth D-07 同一契约）；分页 data=`{items, total}`（发送记录，公共约定） |
| 时间格式 | ISO-8601 UTC（公共约定）；秒级采样时间戳、分钟级序列点时间戳；自定义窗口 from / to 为 ISO-8601 |
| 认证 | 复用 account-auth：HttpOnly Cookie `dg_session`（AuthRequired） |
| CSRF | 写接口（POST）必带 `X-CSRF-Token`（CsrfGuard，R-02）；GET 豁免 |
| 中间件链 | InitGuard → AuthRequired → CsrfGuard（写）→ RequirePerm（**B5 补登：查看类 `monitoring.view`；变更类 `monitoring.manage`**——account-auth v2.12 §D；内置 admin/readonly 判定与 RoleRequired 等价，自定义角色按权限键判定） |
| 用户类型标注 | 查看类：admin+readonly（ADR-018 全可看；访客不可达）；变更类：admin |

### 3.2 依赖与约束

| 依赖 | 类型 | 约束 |
|------|------|------|
| account-auth 中间件 | 框架 | AuthRequired/RequirePerm 注册顺序见 3.1；不得自建会话解析 |
| 本机系统读取（gopsutil 类） | 数据源 | 采集协程容错：单轮单指标失败不中断采集进程（PRD N2）；采集周期 3s（⚠️A12）；**v1.5：TOP 进程条目经 gopsutil 读取 nice 值** |
| setpriority 系统调用（v1.5） | 动作通道 | 仅对 pid > 1 且非面板自身的进程设置 nice ∈ [-20,19]；系统拒绝如实返回（MON_013）；参数数组 / 系统调用直连，不经 shell（R-08） |
| panel-core | 下游消费方 | 仅经 GET 接口消费（OHS 契约，5.1）；不得直读进程内缓冲结构；**v1.5：通知正文的主机名取自本模块 system_info 读取**（Gate 1 订正 W-08：原「通知正文所需版本号」在 D-16 消息模板中不存在，删除） |
| SQLite（面板数据库，v1.5） | 存储 | monitoring_history_setting / monitoring_minute + 三张明细子表（迁移 037）、monitoring_notify_channel / monitoring_notify_log（迁移 038）、monitoring_alert_rule（迁移 030）；落库写入器单写者（I-03 扩展） |
| Notifier（notifyx 通知适配器，v1.5） | ACL | 按 notify_channel_type 路由到 SMTP / HTTP 实现（D-17）；地址仅 https（SMTP 除外，按 host / port）；单次超时 10s；不跟随重定向；外部协议模型不渗透领域模型 |
| CredentialVault（机密加密，v1.5） | 进程内服务 | AES-256-GCM；密钥文件 monitoring-notify.key（面板数据目录，0600，首次使用时生成）；只写不回显；密钥文件缺失或损坏时机密无法解密→发送如实记 failure（PRD N2） |
| AuditService.Record（v1.5） | 进程内 OHS（account-auth） | 变更类操作写审计（进程优先级 / 保留天数 / 通知渠道增删改与测试；补登：告警规则增删改 / 进程结束），与写库同事务 |

### 3.3 权限模型

角色：admin / readonly（panel_role 固定枚举）；本模块无访客可达面。

**接口权限矩阵**（22 接口：v1.4 止 6 + v1.5 补登 6 + 新增 10）：

| 接口 | admin | readonly | CSRF |
|------|-------|----------|------|
| GET /monitoring/metrics/snapshot | ✓ | ✓（ADR-018 全可看） | —（GET） |
| GET /monitoring/metrics/history | ✓ | ✓（ADR-018 全可看） | —（GET） |
| GET /monitoring/processes/top | ✓ | ✓（ADR-018 全可看） | —（GET） |
| GET /monitoring/system/info | ✓ | ✓（ADR-018 全可看） | —（GET） |
| GET /monitoring/layout | ✓ | ✓（ADR-018 全可看；按用户读写自身视图） | —（GET） |
| POST /monitoring/layout | ✓ | ✓（各自保存自己的视图偏好） | ✓（CsrfGuard POST，R-02） |
| GET /monitoring/alert/rules（补登） | ✓ | ✓（查看类） | —（GET） |
| GET /monitoring/alerts（补登） | ✓ | ✓（查看类） | —（GET） |
| POST /monitoring/alert/rule/create / update / delete（补登） | ✓ | ✗（AUTH_008） | ✓ |
| POST /monitoring/process/signal（补登） | ✓ | ✗（AUTH_008） | ✓ |
| POST /monitoring/process/priority（v1.5） | ✓ | ✗（AUTH_008） | ✓ |
| GET /monitoring/history/retention（v1.5） | ✓ | ✓（当前值查看类） | —（GET） |
| POST /monitoring/history/retention-update（v1.5） | ✓ | ✗（AUTH_008） | ✓ |
| GET /monitoring/notify-channel/list / detail（v1.5） | ✓ | ✓（密钥不可见——任何角色均不回显） | —（GET） |
| POST /monitoring/notify-channel/create / update / delete / test（v1.5） | ✓ | ✗（AUTH_008） | ✓ |
| GET /monitoring/notify-log/list（v1.5） | ✓ | ✓（查看类） | —（GET） |

数据权限规则：无行级隔离——监控数据不含任何操作者维度，两角色可见集完全一致（通知渠道的机密对两角色均不可见）；**v1.5 起本模块有变更类接口（进程优先级 / 保留天数 / 通知渠道 / 补登的告警规则与进程结束），只读角色越权经权限守卫拒绝（AUTH_008）**。

**权限键映射（B5 补登，对齐 account-auth v2.12 §D 与 B4 落码现况）**：查看组（全部 GET + POST /monitoring/layout 个人视图偏好）→ `monitoring.view`；变更组（告警规则增删改、进程 signal / priority、历史保留天数修改、通知渠道 create / update / delete / test）→ `monitoring.manage`。内置 admin 全通、readonly 持 `monitoring.view`（与上表内置角色列逐项一致）；自定义角色持 `monitoring.view` 可看全部观测面并保存自己的布局，另授 `monitoring.manage` 可执行变更。

### 3.4 公共规范

**错误码**（monitoring 前缀，v1.0 新增 4 个；认证类复用 account-auth 错误码 AUTH_001/002；v1.5 补登 MON_005~008、新增 MON_009~013）：

| code | 标识 | HTTP 语义 | 说明 |
|------|------|----------|------|
| 0 | OK | 成功 | — |
| MON_001 | INVALID_WINDOW | 参数错误 | window 取值非法（metric_window：last_1h\|last_24h\|last_7d\|last_30d\|last_custom——v1.5 扩为五值）；last_custom 缺 from / to 或 from ≥ to 同拒（data.fields 指明） |
| MON_002 | INVALID_DIMENSION | 参数错误 | dimension 取值非法（metric_dimension：cpu\|memory\|disk\|network\|load） |
| MON_003 | INVALID_SCOPE | 参数错误 | scope 取值非法，或仅 dimension=cpu 时允许携带——dimension≠cpu 时携带 scope 同拒（D-04）；**v1.5：device 仅 dimension=disk / network 时允许携带，否则同拒** |
| MON_004 | NO_DATA_YET | 数据未就绪 | 监控数据尚未就绪（启动后首轮采样未完成）——启动后尚无成功采样（快照/TOP/趋势均可能；code=0 空序列优先，见 D-07） |
| MON_005（补登） | RULE_NOT_FOUND | 拒绝 | 告警规则不存在（更新 / 删除） |
| MON_006（补登） | SIGNAL_REJECTED | 拒绝 | 不能向该进程发信号（pid ≤ 1 或面板自身） |
| MON_007（补登） | SIGNAL_FAILED | 拒绝 | 结束进程失败——进程可能已退出或系统拒绝 |
| MON_008（补登） | RULE_LIMIT | 拒绝 | 告警规则已达上限（20 条） |
| MON_009（v1.5） | NOTIFY_CHANNEL_NOT_FOUND | 拒绝 | 通知渠道不存在（编辑 / 删除 / 测试） |
| MON_010（v1.5） | NOTIFY_CHANNEL_LIMIT | 拒绝 | 通知渠道已达上限（10 条） |
| MON_011（v1.5） | NOTIFY_CHANNEL_NAME_TAKEN | 参数冲突 | 渠道名称已存在 |
| MON_012（v1.5） | PROCESS_PRIORITY_REJECTED | 拒绝 | 不能调整该进程的优先级（pid ≤ 1 或面板自身），data.reason ∈ {pid_too_small, panel_self} |
| MON_013（v1.5） | PROCESS_PRIORITY_FAILED | 拒绝 | 调整优先级失败——进程已退出或系统拒绝（非 root 运行时调小 nice 会被系统拒绝），data.reason 为错误摘要 |

nice 越界、保留天数越界、渠道字段缺失 / 地址非 https、from / to 格式与跨度非法、ruleIds 引用不存在，统一走公共参数校验码 AUTH_012（data.fields[] 逐字段，R-14）。

**枚举**（均在 workspace/01-solution/04-business-enum.md 定义）：

| 枚举标识 | 取值 | 用途 |
|---------|------|------|
| metric_window | last_1h \| last_24h \| last_7d \| last_30d \| last_custom | 趋势时间窗口（v1.5 扩三值；last_custom 须带 from / to） |
| metric_dimension | cpu \| memory \| disk \| network \| load | 趋势指标维度 |
| metric_scope | total \| per_core | cpu 维度统计口径（D-04） |
| alert_metric（v1.5 补登） | cpu \| mem \| disk \| load | 告警规则指标（迁移 030 CHECK 同值） |
| alert_event_kind（v1.5 补登） | open \| close | 告警事件类型（内存事件字段，不落库） |
| process_signal（v1.5 补登） | term \| kill | 进程结束信号（term=请求自行退出，kill=强制结束） |
| notify_channel_type（v1.5） | smtp \| webhook \| wecom \| dingtalk \| feishu \| telegram | 通知渠道类型（判别字段，决定表单字段集与适配器路由） |
| notify_send_status（v1.5） | success \| failure | 发送记录结果（结果标注非状态机） |
| notify_event_kind（v1.5） | alert \| recover \| test | 发送记录事件类型（规则变更导致的关闭不产生 recover 记录） |
| panel_role | admin \| readonly | 权限模型角色（引用，account-auth 定稿） |

**业务常量**（非枚举池条目）：

| 常量 | 值 | 说明 |
|------|-----|------|
| 采样周期 | 3s | ⚠️A12；采集协程节拍 |
| 缓冲容量 | 1440 条（1min 粒度 ≈ 24h） | ⚠️A12；滚动淘汰 |
| TOP 进程数 | 10（前端默认） / 上限 50（v1.3 起） | ⚠️A12；按 CPU 占用降序 |
| series 命名前缀 | cpu_total / cpu_core_{n} / memory_used / disk_capacity:{mount} / disk_io_read / disk_io_write / network_up / network_down / load_1m / load_5m / load_15m；**v1.5 分设备：disk_io_read:{device} / disk_io_write:{device} / network_up:{interface} / network_down:{interface}** | D-03 统一形状的 key 规范 |
| 所列网卡判定（v1.1） | 主判据：存在 `/sys/class/net/{name}/device`；回退判据（主判据一块都没有时）：非回环且名称不以 docker / veth / br- / virbr 开头 | D-09；编译期常量，非用户可配 |
| 降采样步长（v1.5） | 跨度 ≤24h：60s；≤7 天：300s；≤30 天：1800s；≤90 天：21600s；更长：86400s | D-11；响应 `step` 字段回显 |
| 历史保留（v1.5） | 默认 30 天，范围 7~365；每日清理（启动时距上次超过 24h 补跑） | D-13；落库量级估算见 prd-monitoring.md N1 |
| 告警规则与事件（补登） | 规则上限 20 条；事件进程内保留 200 条、重启清零 | 迁移 030；service/monitoring/alert.go:22-23 |
| 通知渠道与发送（v1.5） | 渠道上限 10 条；单事件单渠道最多 3 次尝试（间隔 5s / 30s）、单次超时 10s；发送记录保留 30 天；测试消息只尝试 1 次 | ADR-036；D-16 |
| 进程优先级（v1.5） | nice ∈ [-20, 19]；拒绝 pid ≤ 1 与面板自身 | D-14 |
| 审计动作码 | 补登：`process_signal`、`alert_rule_create` / `alert_rule_update` / `alert_rule_delete`；v1.5：`process_priority_changed`（detail={pid, name, niceBefore, niceAfter}）、`monitoring_retention_changed`（detail={from, to}）、`notify_channel_create` / `notify_channel_update` / `notify_channel_delete`（detail={id, name, type}——不含 config / secret）、`notify_channel_test`（detail={id, name, result}） | 字典已登记 api-account-auth.md v2.9 §3.4（Gate 1 订正 W-03；前端 AUDIT_ACTION_TEXT 映射同步归 B1 前端代码阶段） |

**配置项**：采样周期 / 缓冲容量 / TOP N / 所列网卡判定规则为编译期常量（⚠️A12 定值，PRD OUT-6：无用户可配置面），非配置键、不入库。**v1.5**：监控历史保留天数不是配置文件键——存于面板数据库单行表、经接口修改即时生效（D-13）；通知机密密钥文件名 `monitoring-notify.key`（面板数据目录，0600）为编译期常量；本轮无新增配置文件键。

## 4. 领域对象与服务详细设计

> v1.4 及之前本模块无聚合根（工具类）；**v1.5 起有 3 个聚合根**（4.4~4.6），本章按领域对象组织；各节保持与先例一致的子节结构（领域模型→状态模型→子流程→接口设计→事件与集成）。

### 4.1 metric（监控指标条目，值对象 + 环形缓冲链路）

#### 4.1.1 领域模型

**表结构组合**：~~无表（ADR-014 零持久化）~~ **v1.5：分钟条目落库（ADR-034，迁移 037_monitoring_metric_history.sql）**——实时层与环形缓冲仍在内存：metric 条目驻留进程内环形缓冲，1 分钟聚合粒度 × 1440 条（⚠️A12），满后滚动淘汰最旧；面板重启缓冲即清空、从零积累，但落库历史不丢（D-12）。

```sql
-- 037 · monitoring v0.8.1 增量（监控历史落库，ADR-034）：纯建新表，无表重建。设计预分配，尚未落码。
-- Gate 1 订正（W-05，2026-12-21）：迁移只含结构变更、不含数据写入（含种子行，约定见 api-panel-core.md D-P31）；
-- 单例配置行由面板启动时 EnsureSingleton 写入（幂等 INSERT OR IGNORE，每次启动执行，沿 panel_config I-P01 先例；D-13、5.2 SQL #6）。
CREATE TABLE IF NOT EXISTS monitoring_history_setting (      -- 单行配置（沿 trash_cleanup 先例）
  id               INTEGER PRIMARY KEY CHECK (id = 1),
  retention_days   INTEGER NOT NULL CHECK (retention_days BETWEEN 7 AND 365),
  last_cleanup_at  DATETIME,
  last_cleanup_info TEXT,                                    -- JSON：{deletedRows, error?}
  updated_at       DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS monitoring_minute (               -- 分钟主表：一行一分钟
  ts                TEXT PRIMARY KEY,                        -- 分钟锚点（ISO-8601 UTC）
  cpu_total         REAL,                                    -- CPU 总使用率 %
  cpu_per_core      TEXT,                                    -- JSON：[float]（按核心序）
  mem_used_bytes    INTEGER, mem_total_bytes INTEGER, mem_used_percent REAL,
  load_1m REAL, load_5m REAL, load_15m REAL,
  disk_io_read_bps  INTEGER, disk_io_write_bps  INTEGER,     -- 磁盘 IO 合计
  net_up_bps        INTEGER, net_down_bps        INTEGER     -- 所列网卡合计
);

CREATE TABLE IF NOT EXISTS monitoring_minute_mount (          -- 逐挂载点容量
  ts TEXT NOT NULL, mount TEXT NOT NULL,
  total_bytes INTEGER, used_bytes INTEGER,
  PRIMARY KEY (ts, mount)
);

CREATE TABLE IF NOT EXISTS monitoring_minute_disk (           -- 逐磁盘读写速率
  ts TEXT NOT NULL, device TEXT NOT NULL, read_bps INTEGER, write_bps INTEGER,
  PRIMARY KEY (ts, device)
);

CREATE TABLE IF NOT EXISTS monitoring_minute_net (            -- 逐网卡收发速率
  ts TEXT NOT NULL, interface TEXT NOT NULL, up_bps INTEGER, down_bps INTEGER,
  PRIMARY KEY (ts, interface)
);
CREATE INDEX IF NOT EXISTS idx_minute_disk_ts ON monitoring_minute_disk(ts);
CREATE INDEX IF NOT EXISTS idx_minute_net_ts   ON monitoring_minute_net(ts);
```

量级：主表 1,440 行 / 天（30 天约 4.3 万行、365 天约 52.6 万行）；明细子表按挂载点 / 磁盘 / 网卡数逐行，常规服务器（8 挂载点 / 2 磁盘 / 2 网卡）估算约 1 MB / 天。逐磁盘 / 逐网卡行只列当分钟存在的设备（热插拔前后行数变化，查询按设备名过滤、缺失分钟 v=null）。

**条目字段清单**（缓冲条目 = 快照/趋势/TOP 的共同数据源；单位口径 D-02）：

| 字段 | 类型 | 说明 |
|------|------|------|
| ts | datetime | 分钟聚合锚点时间戳（ISO-8601 UTC） |
| cpu_total | float(1 位小数) | CPU 总使用率 % |
| cpu_per_core | float[]（1 位小数） | 分核使用率 %，按核心序 |
| mem_used_bytes / mem_total_bytes / mem_used_percent | int / int / float | 内存占用 |
| disk_capacity | {mount, totalBytes, usedBytes}[] | 按挂载点分设备（⚠️A13） |
| disk_io_read_bps / disk_io_write_bps | int | 全设备合计 IO 速率（⚠️A13） |
| net_up_bps / net_down_bps | int | 所列网卡合计上下行速率（⚠️A13 v1.1；= net_interfaces 各行之和，D-09） |
| net_interfaces | {name, upBps, downBps}[] | 逐网卡上下行速率（v1.1 C4，D-09；仅实时层条目携带，分钟聚合条目不含——~~分网卡历史不做~~ **v1.5：分钟条目另以 disk_io_per_device / net_rates 结构承载逐磁盘 / 逐网卡分钟级速率并落库（D-10），分设备历史序列读落库明细**；name=系统接口名，upBps/downBps 可空） |
| disk_io_per_device（v1.5） | {name, readBps, writeBps}[] | 逐磁盘读写速率（分钟聚合条目；回环 / 内存盘等虚拟设备不计入，⚠️A13 v1.3 修订）——供落库明细子表与单磁盘历史 |
| load_1m / load_5m / load_15m | float(2 位小数) | 系统负载 |
| top_processes | {pid, name, cpuPercent, memBytes, nice}[]（≤50，v1.3 起 TopN 10→50；v1.5 +nice） | TOP 进程清单（⚠️A12，按 cpuPercent 降序）；nice=当前 nice 值（v1.5，D-14） |
| degraded | bool | 本轮存在采集失败指标（部分字段缺省） |

实时层：最新 3s 采样条目（同结构、未聚合）仅驻留内存单槽位，供快照/TOP 直读；分钟聚合异步落入环形缓冲。双层组织（实时最新 + 历史缓冲）见 D1 BA 术语表。**v1.1**：net_interfaces 只在实时层条目上承载（单槽位内 ≤ 数十项，每项 名称 + 两个整数），分钟条目 MinuteEntry 不扩字段。

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-01 | 缓冲条目不可变：写入后不更新（淘汰即丢弃，无修改语义） | 结构保证（只追加式写入） |
| I-02 | 缓冲容量恒 ≤1440 条：满后写入必伴随最旧条目淘汰 | 环形结构保证 |
| I-03 | 单写者：分钟聚合写入仅来自采集链路聚合步骤；读取并发不限，互斥策略为 B 阶段实现细节（PRD N2）。**v1.5：落库写入器同为单写者（每分钟一次批量事务，D-10）；写入失败不重试该分钟** | 架构约束 |
| I-04 | ~~重启即空：缓冲不落库，进程生命周期 = 数据生命周期（ADR-014）；history 的 startTime 恒 ≥ 本进程启动时刻~~ **v1.5 改写**：缓冲重启即空、落库历史不丢（ADR-034）——last_1h / last_24h 优先读缓冲，缓冲未覆盖的时段回落读落库数据（D-12）；history 的 startTime=窗口内最早有效点，落库功能上线之前的时段无数据 | 结构保证（缓冲）+ 存储保证（落库） |
| I-05 | 条目字段不伪造：采集失败指标置缺省并置 degraded=true（D-08）；聚合条目含 null 值时趋势对应点 v=null | 写入侧校验 |
| I-06 | TOP 进程 ≤50（v1.3 起 TopN 10→50；前端默认展示 10）、按 cpuPercent 降序（⚠️A12） | 采样侧保证 |
| I-09 | 合计与明细同源同轮（v1.1，D-09）：快照响应 `net.upBps / net.downBps` 恒等于 `net.interfaces[]` 中本轮有值网卡的 upBps / downBps 之和；逐网卡速率不进入分钟缓冲 | 采样侧同一轮计算（合计由明细求和得出，不另行读取全设备合计） |

**领域服务**：MetricsSampler（3s 周期采集 + 容错）、MinuteAggregator（3s→1min 聚合入缓冲）、RingBuffer（I-01~04 承载）；**v1.5：HistoryWriter（分钟条目落库写入器——每分钟一次批量事务、失败只记日志）、HistoryQuery（长窗口与分设备查询——缓冲优先 + 落库回落、SQL 时间桶降采样 D-11）、RetentionCleaner（每日清理与保留设置读写，D-13）、RetentionSetting（配置实体：保留天数与最近清理记录）**。

历史保留设置（域内对象-配置实体，v1.5）：单行表 monitoring_history_setting；字段 retention_days（默认 30，7~365）、last_cleanup_at、last_cleanup_info、updated_at；修改记审计 monitoring_retention_changed；读时派生 earliest_ts（落库最早分钟）、data_bytes（估算：各表 page_count × page_size 之和）。

#### 4.1.2 状态模型

无状态机（PRD 第六部分辨析：时间窗口/维度/口径为查询参数枚举，缓冲滚动覆盖为内存结构行为，均非领域状态；**v1.5：历史保留天数为配置数值、分钟表为时序台账，均非状态机**）。

#### 4.1.3 子流程设计

v1.4 及之前无。**v1.5：+1 子流程——监控历史保留清理任务**（第 2 章 2.3 编排；输入=当前时间 + 历史保留设置的保留天数，输出=超期分钟数据批次删除并把删除行数 / 最近清理时间 / 失败原因写入历史保留设置；每日调度，启动时距上次超过 24 小时补跑）。分钟落库写入与通知发送队列为后台机制链路，无独立聚合生命周期状态，不构成子流程。

#### 4.1.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /monitoring/metrics/snapshot | GET | admin+readonly | 实时快照（最新采样条目） |
| /monitoring/metrics/history | GET | admin+readonly | 历史趋势序列（窗口 × 维度 × 口径） |
| /monitoring/processes/top | GET | admin+readonly | TOP 进程清单（最新轮） |
| /monitoring/history/retention（v1.5） | GET | admin+readonly | 历史保留设置当前值与落库概览（D-13） |
| /monitoring/history/retention-update（v1.5） | POST | admin | 修改历史保留天数（D-13） |

**接口详情**：

- **GET /monitoring/metrics/snapshot**：无 query。校验：无参数；数据就绪性见下。响应 data=`{ts, degraded, cpu:{totalPercent, perCore:[float]}, memory:{usedBytes, totalBytes, usedPercent}, disk:{capacity:[{mount, totalBytes, usedBytes}], ioReadBps, ioWriteBps}, net:{upBps, downBps, interfaces:[{name, upBps, downBps}]}, load:{l1, l5, l15}, processes:[{pid, name, cpuPercent, memBytes}]}`——processes 为最新 TOP 清单（快照页一次取全，避免快照与 TOP 两次轮询错拍；/processes/top 保留为独立契约供仪表盘单取）。**v1.1 net 组扩展（C4）**：`interfaces[]` 为逐网卡收发速率清单（所列网卡口径见 D-09；按接口名稳定排序，便于前端按行原位刷新；每项 name 非空、upBps/downBps 可空——新加入或计数回绕的网卡当轮为 null；空数组 []=没有可列示的网卡；整轮网络采集失败时 interfaces=null 且 upBps/downBps=null）；`upBps/downBps` = 清单各行有值项之和（I-09）。启动后首轮采样未完成返回 MON_004；单指标失败对应字段 null + degraded=true（D-08）；单块网卡速率为空不置 degraded（整轮网络采集失败才置位）。**v1.5 processes 条目扩展（additive）**：每项 +`nice`（当前 nice 值，读取失败为 null）、+`canSetPriority` / `canKill`（布尔派生：pid > 1 且非面板自身——供前端决定是否渲染「调整优先级」「结束进程」入口；只读角色虽可见标记但无入口，D4 负空间）。
- **GET /monitoring/metrics/history**：query `{window, dimension, scope?, device?, from?, to?}`（后三者为 v1.5 新增）。校验（R-14）：window ∈ metric_window 否则 MON_001；dimension ∈ metric_dimension 否则 MON_002；scope 省略时默认 total，非空时须 ∈ metric_scope 且仅 dimension=cpu 合法，否则 MON_003；**v1.5**：window=last_custom 须同时给 from / to（ISO-8601；from < to；跨度 ≤ min(保留天数, 365 天)），缺失 / 格式非法 / from ≥ to / 跨度超限 → MON_001 data.fields[{field:"from"|"to"}]；device 仅 dimension=disk / network 可带（否则 MON_003），取值为设备名（磁盘名 / 网卡名，须为落库明细中出现过的设备，否则 AUTH_012 data.fields[{field:"device"}]；该设备清单经 GET /monitoring/history/retention 响应的 devices 字段下发——Gate 1 订正 W-01）。读取源（D-12）：last_1h / last_24h 优先读缓冲、缓冲未覆盖时段回落读落库；last_7d / last_30d / last_custom 只读落库并按跨度降采样（D-11）。响应 data=`{window, dimension, scope, device, from, to, step, startTime, dataStart, partial, series:[{key, label, unit, points:[{ts, v}]}]}`（step / dataStart / device / from / to 为 v1.5 新增，additive）：
  - cpu + total → 1 条 series（key=cpu_total, unit=percent）；cpu + per_core → 每核 1 条（key=cpu_core_{n}）；
  - memory → 1 条（key=memory_used, unit=percent，v=usedPercent）；
  - disk → 每挂载点 1 条（key=disk_capacity:{mount}, unit=bytes, v=usedBytes）+ 2 条合计 IO（key=disk_io_read / disk_io_write, unit=bps）；
  - network → 2 条（key=network_up / network_down, unit=bps；v1.1 起为所列网卡合计，与快照同口径 D-09；~~分网卡历史序列不做~~ **v1.5：带 device 时返回该网卡的 2 条序列（key=network_up:{interface} / network_down:{interface}，读 monitoring_minute_net）**；v1.2 口径变更说明保留：趋势缓冲随面板重启清零，升级后序列不出现新旧口径混合、无口径台阶——**v1.5 起缓冲未覆盖时段回落落库数据，重启不再使近 24 小时趋势清零**，D-12）；
  - disk 带 device（v1.5）→ 该磁盘的 2 条 IO 序列（key=disk_io_read:{device} / disk_io_write:{device}，读 monitoring_minute_disk）；不带 device 仍为每挂载点容量 + 合计 IO。
  - load → 3 条（key=load_1m / load_5m / load_15m, unit=value）。
  - `startTime` = 窗口内最早有效点时间（~~受 I-04 约束 ≥ 进程启动时刻~~ **v1.5：受落库起点约束，I-04 改写**；无数据时 null）；`dataStart`（v1.5）= 落库最早可回看时间（缓冲可覆盖的更早时段不适用——仅表达落库层起点，前端据此刻意「更早的历史没有记录」）；`step`（v1.5）= 序列点间隔秒（60 / 300 / 1800 / 21600 / 86400，D-11）；`partial` = 窗口内存在 v=null 点或窗口未被数据完整覆盖；点数上限 = 窗口分钟数 / 降采样倍数（last_1h→≤60、last_24h→≤1440、长窗口 ≤ 约 1440）；窗口内无任何数据 → series=[] + startTime=null + code=0（D-07）。
- **GET /monitoring/processes/top**：无 query。响应 data=`{ts, processes:[{pid, name, cpuPercent, memBytes}]}`（≤50，降序，I-06；v1.3 起 TopN 10→50）；本轮 TOP 采集失败返回 MON_004（区别于指标降级——进程维度无部分成功语义）。**v1.5（additive）**：processes 每项 +`nice` / `canSetPriority` / `canKill`（语义同 snapshot）。
- **GET /monitoring/history/retention**（v1.5）：无 query。响应 data=`{retentionDays, earliestTs, dataBytes, devices:{disk:[string], net:[string]}, lastCleanupAt, lastCleanupInfo:{deletedRows, error?}|null, updatedAt}`（**devices 为 Gate 1 订正 W-01 additive 新增**）——retentionDays 为当前生效值（默认 30；单例行由启动 EnsureSingleton 写入，W-05）；earliestTs 为落库最早一分钟（无数据时 null）；dataBytes 为监控历史各表占用估算（页数 × 页大小之和，估算值）；**devices = 该维度落库明细中出现过的设备清单**（disk 取自 monitoring_minute_disk 的 DISTINCT device、net 取自 monitoring_minute_net 的 DISTINCT interface，SQL #4；去重、按名称排序；尚无落库明细时为空数组）——历史页「设备」下拉的选项数据源与 history 的 device 参数校验同源（admin PageSpec monitoring 6.2 / readonly 同口径）；查看类不写审计。
- **POST /monitoring/history/retention-update**（v1.5）：req `{retentionDays}`；校验：整数 7~365，越界或非整数 → AUTH_012 data.fields[{field:"retentionDays"}]；与当前值相同→无操作成功（不写库不写审计）；否则 UPDATE 单行表（updated_at 同写）+ 审计 monitoring_retention_changed（change，同事务，detail={from, to}）；成功 data=`{retentionDays}`。调小时超期数据在下一次每日清理时删除（前端确认框须写明将删除的最早日期——D4）；调大不恢复已删除数据。

**跨接口复用规则**：快照与 TOP 同源于最新采样槽位（一次内存读）；history 读环形缓冲与落库历史（**v1.5：last_1h / last_24h 缓冲优先、未覆盖时段回落读落库，D-12——Gate 1 订正 W-08，原「只读环形缓冲」口径作废**；SnapshotReader 不得穿透到缓冲内部结构，3.2 约束）；参数枚举校验统一走 ParamsGuard（MON_001~003 映射）。

#### 4.1.5 领域事件与集成

无 MQ、无领域事件（单机单体，R-09；D-05 先例同理）。「仓储契约」为零持久化替代——**缓冲访问契约（进程内，非 SQL）**：

```
MetricsBuffer {
  Latest() (Snapshot, bool)                        // 实时层最新条目（快照/TOP 共源）
  Series(window metric_window, dim metric_dimension,
         scope metric_scope) ([]Series, startTime, partial)  // 只读缓冲窗口投影（I-04）
  AppendMinute(entry MinuteEntry)                  // 单写者入口（I-03）
}
约束：Series 为只读投影，调用方不得持有内部切片引用；AppendMinute 淘汰语义由 RingBuffer 保证（I-02）

HistoryStore {                                        // v1.5：落库仓储契约（SQLite，迁移 037）
  WriteMinute(batch MinuteBatch) error                // 每分钟一次批量事务（主表 + 三张明细）；失败不重试
  Query(cond HistoryQuery) ([]Series, meta, error)     // 时间桶降采样查询（D-11）；缓冲未覆盖时段的回落读取
  Earliest() (ts, bool)                                // 落库最早一分钟
  Devices(kind) ([]string)                             // 已出现过的磁盘 / 网卡名（device 参数校验与
                                                        //   history/retention 响应 devices 字段的数据源，Gate 1 订正 W-01）
  GetSetting() / SetSetting(days)                      // 历史保留设置单行表
  PurgeBefore(cutoff) (deletedRows)                    // 保留清理（主表 + 三张明细同事务）
}
```

关联域调用：无出站（~~v1.4 及之前~~；**v1.5：变更类接口经 account-auth AuditService.Record 写审计，见 4.4~4.7**）；被调用契约 = 监控数据读取契约（GET 接口，5.1）。

### 4.2 system_info（系统信息投影，值对象）

#### 4.2.1 领域模型

**表结构**：无表——实时获取不持久化（kb system_info 只读投影），每次请求即时读取本机并组装响应。

| 字段 | 类型 | 说明 |
|------|------|------|
| distro | string \| null | 发行版（含版本）；识别失败 null |
| kernel | string \| null | 内核版本 |
| hostname | string \| null | 主机名 |
| uptimeSeconds | int \| null | 自上次启动累计秒数 |
| errors | {field, reason}[] \| null | 部分获取失败清单（D-08：不虚构默认值） |

**不变量**：I-07 每次请求实时读取，响应不含缓存态字段标识（准静态数据无需缓存语义，读取开销可忽略）；I-08 失败字段 null 并入 errors，不返回占位文本。

**领域服务**：SystemInfoReader（本机读取 + 容错组装）。

#### 4.2.2 状态模型

无状态机（静态标识 + 单调递增运行时长，无流转语义）。

#### 4.2.3 子流程设计

无。

#### 4.2.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /monitoring/system/info | GET | admin+readonly | 系统信息（静态 + 运行时长） |

**接口详情**：

- **GET /monitoring/system/info**：无 query。响应 data=`{distro, kernel, hostname, uptimeSeconds, errors}`——静态与运行信息单响应返回（FL：同一「系统信息」入口承载 S-16-01/02）；全部字段失败仍返回 code=0 + errors 全量清单（读取行为本身不视为服务错误）。

#### 4.2.5 领域事件与集成

无 MQ、无仓储（零持久化）。关联域调用：无。

### 4.3 layout（概览布局偏好，视图偏好不入领域对象）

**v1.3 新增**：`GET /monitoring/layout`（无偏好 → 全显默认序）与 `POST /monitoring/layout`（CsrfGuard）——按用户读写概览布局（D0：d0-clarification-monitoring-layout-2026-12-10.md；迁移 028 user_pref 表，值=JSON ≤16KB（v1.4 起，原 4KB），服务层校验：v=1、四张系统卡各恰好一次，可另附说明卡（kind=note，标题 1～32 字，正文最多 500 字，最多 8 张）与快捷入口（kind=shortcut，target 为约定页面路径，同一页面只钉一次），模块入口仍五个各一次，非法 → AUTH_012 字段级。可自定义对象：四张系统卡（compute/storage/system/processes）与用户添加的说明卡、快捷入口一起排序显隐，以及统计条模块入口（sites/databases/containers/apps/envs）显隐；**入口隐藏≠权限变更**（仅视图层）。视图偏好**不写审计**、不入 metric 领域对象（ADR-014 指标零持久化语义不变）。admin 与 readonly 同权读写各自的布局。

### 4.4 monitoring_alert_rule（告警规则，聚合根——v0.8.0 落码，v1.5 补登）

#### 4.4.1 领域模型

**表结构**：monitoring_alert_rule 单表（迁移 030_monitoring_alert_rule.sql，已落码；DDL 见 5.3 补登块）。

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 聚合根标识 |
| metric | TEXT | NOT NULL CHECK(in cpu,mem,disk,load) | alert_metric |
| threshold | REAL | NOT NULL | 阈值：cpu / mem / disk 为百分比 (0,100]；load 为 1 分钟负载原值 (0,10000] |
| duration_minutes | INTEGER | NOT NULL CHECK(1..1440) | 持续分钟数——持续超阈值达到该时长才触发 |
| enabled | INTEGER | NOT NULL CHECK(0,1) | 启用开关（布尔标记，非状态机） |
| created_at / updated_at | DATETIME | NOT NULL | — |

**不变量**：I-14（v1.5 补登）规则数 ≤ 20（MON_008）；I-15 阈值随指标取值范围（AUTH_012 data.fields[{field:"threshold"}]）；I-10（渠道引用完整性，第 2 章）。

**领域服务**：AlertEngine（每轮采样后判定——持续超阈值达 duration_minutes 产生 open 事件；回落或规则被修改 / 停用 / 删除产生 close 事件；事件与当前告警为进程内环形记录，200 条、重启清零）。

#### 4.4.2 状态模型

无状态机（启用为布尔标记；告警的触发 / 解除为事件记录——PRD 第六部分辨析）。

#### 4.4.3 子流程设计

无。

#### 4.4.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /monitoring/alert/rules | GET | admin+readonly | 规则清单（两角色可看） |
| /monitoring/alert/rule/create | POST | admin | 新增规则 |
| /monitoring/alert/rule/update | POST | admin | 覆盖更新规则 |
| /monitoring/alert/rule/delete | POST | admin | 删除规则（2.3 规则删除编排） |
| /monitoring/alerts | GET | admin+readonly | 当前告警与最近告警事件 |

**接口详情**：

- **GET /monitoring/alert/rules**：无 query。响应 data=`{rules:[{id, metric, threshold, durationMinutes, enabled:boolean, updatedAt}]}`，按 id 升序。查看类不写审计。
- **POST /monitoring/alert/rule/create**：req `{metric, threshold, durationMinutes, enabled?}`；校验：metric ∈ alert_metric、threshold 在该指标范围内、durationMinutes 为 1..1440 的数（均 AUTH_012 逐字段）；enabled 缺省 true；规则数已达 20 → MON_008；成功 data=新建规则项；审计 alert_rule_create（change，detail 不含敏感值）。
- **POST /monitoring/alert/rule/update**：req `{id, metric, threshold, durationMinutes, enabled?}`；校验同 create + 规则不存在 MON_005；覆盖更新（整体替换）；该规则未解除的告警随即关闭（close 事件，不发通知，D-16）；data=更新后的规则项；审计 alert_rule_update。
- **POST /monitoring/alert/rule/delete**：req `{id}`；校验 MON_005；按 2.3 规则删除编排执行（关闭未解除告警、删除规则、同事务从渠道 rule_ids 移除该标识）；data=`{id}`；审计 alert_rule_delete。
- **GET /monitoring/alerts**：无 query。响应 data=`{active:[{ruleId, metric, threshold, durationMinutes, value, mount?, since, message}], events:[{id, ruleId, metric, kind, value, threshold, at, message}]}`——active 为当前未解除告警，events 为最近事件（最新在前，≤200，kind ∈ alert_event_kind）；面板重启后清空（两数组为空）属如实状态。

#### 4.4.5 领域事件与集成

无 MQ。仓储契约：`AlertRuleRepository { List, Insert, Update, Delete }`（backend/internal/store/monitoring/alert_repo.go）。关联域调用：AuditService.Record（同库事务）。

### 4.5 monitoring_notify_channel（通知渠道，聚合根——v1.5 新增）

#### 4.5.1 领域模型

**表结构**：monitoring_notify_channel 单表（迁移 038_monitoring_notify.sql；内嵌值对象「通知机密」为密文列）。

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 聚合根标识 |
| name | TEXT | NOT NULL UNIQUE（≤64 字符） | 渠道名称（I-17，MON_011） |
| type | TEXT | NOT NULL CHECK(in smtp,webhook,wecom,dingtalk,feishu,telegram) | notify_channel_type；创建后不可改（改类型=删除重建） |
| enabled | INTEGER | NOT NULL DEFAULT 1 | 启用开关（布尔标记；停用渠道不参与发送路由） |
| rule_ids | TEXT | NOT NULL DEFAULT '[]' | JSON 数组：绑定的告警规则标识；空数组=全部规则（I-10） |
| notify_recover | INTEGER | NOT NULL DEFAULT 1 | 告警解除时是否发送恢复通知 |
| config | TEXT | NOT NULL | JSON 非机密配置（字段随 type，见下表） |
| secret_cipher | BLOB | NULL | 机密密文：按类型一个 JSON 对象整体 AES-256-GCM 加密（D-15）；NULL=未设置机密 |
| created_at / updated_at | DATETIME | NOT NULL | — |

**按类型的字段矩阵**（R-14 服务端校验；机密列为整体加密的 JSON 对象键）：

| type | config（非机密） | 机密 JSON | 必填项 |
|------|-----------------|-----------|--------|
| smtp | host、port（1..65535）、encryption（none / starttls / ssl / auto，缺省 starttls）、username、from、recipients[]（邮箱列表，≤20） | `{password}` | host、port、username、from、recipients、password |
| webhook | url（须 https）、method（GET / POST，缺省 POST） | `{headers:{名:值}}`（可空） | url |
| wecom | —（空对象） | `{webhookUrl}` | webhookUrl（须 https） |
| dingtalk | — | `{webhookUrl, signSecret?}` | webhookUrl（须 https） |
| feishu | — | `{webhookUrl, signSecret?}` | webhookUrl（须 https） |
| telegram | chatId | `{botToken}` | chatId、botToken |

**不变量**：I-10（rule_ids 引用现存规则）；I-16（v1.5）渠道数 ≤ 10（MON_010）；I-17（v1.5）name 全局唯一（MON_011）；I-18（v1.5）config / 机密与 type 匹配且必填齐全、地址仅 https（AUTH_012 逐字段）；I-19（v1.5）机密只写不回显——任何接口不返回明文或密文，只返回 secretSet 布尔。

**领域服务**：ChannelValidator（按类型字段矩阵校验，R-14）；NotifyDispatcher（发送编排，2.3）；Notifier 适配器族（D-17，notifyx ACL）；MessageRenderer（内置文本模板——告警 / 恢复 / 测试三种）；CredentialVault.Seal / Open（AES-256-GCM，密钥文件 monitoring-notify.key）。

#### 4.5.2 状态模型

无状态机（启用 / 停用为布尔标记，可随时双向切换；发送结果为一次性结果标注——PRD 第六部分辨析）。

#### 4.5.3 子流程设计

无（通知发送为进程内队列的后台机制链路；发送记录 30 天清理为治理环节，与历史清理同一调度）。

#### 4.5.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /monitoring/notify-channel/list | GET | admin+readonly | 渠道清单（机密不可见） |
| /monitoring/notify-channel/detail | GET | admin+readonly | 单条渠道（编辑回填；机密不可见） |
| /monitoring/notify-channel/create | POST | admin | 新增渠道 |
| /monitoring/notify-channel/update | POST | admin | 编辑渠道（机密留空=不修改） |
| /monitoring/notify-channel/delete | POST | admin | 删除渠道 |
| /monitoring/notify-channel/test | POST | admin | 发送测试消息（同步） |

**接口详情**：

- **GET /monitoring/notify-channel/list**：无 query（上限 10 条，不分页）。响应 data=`{items:[{id, name, type, enabled:boolean, ruleIds:[number], notifyRecover:boolean, config:{…}, secretSet:boolean, createdAt, updatedAt}]}`，按 id 升序；config 只含非机密字段；secretSet=secret_cipher 非空。查看类不写审计。
- **GET /monitoring/notify-channel/detail**：query `{channelId}`（形态错误 AUTH_012 data.fields[{field:"channelId"}]）；校验 MON_009；data=清单项同构（单条）；编辑回填用——机密字段不回填，表单显示「已设置，留空则不修改」。
- **POST /monitoring/notify-channel/create**：req `{name, type, enabled?, ruleIds?, notifyRecover?, config:{…}, secret:{…}}`；校验顺序：name 非空且 ≤64 → type ∈ notify_channel_type → 渠道数 < 10（MON_010）→ name 唯一（MON_011）→ ruleIds 每项为现存规则（I-10，AUTH_012 data.fields[{field:"ruleIds"}]）→ config / secret 按字段矩阵（I-18，AUTH_012 逐字段，如 `{field:"config.url", message:"地址必须以 https 开头"}`）；成功 data=`{id}`；审计 notify_channel_create（change，同事务，detail={id, name, type}）。
- **POST /monitoring/notify-channel/update**：req `{channelId, name, enabled?, ruleIds?, notifyRecover?, config:{…}, secret?}`；校验：MON_009 → name 唯一（排除自身）→ ruleIds → config；**type 不在请求体（不可改）**；secret 省略或为空对象=保持原密文，非空=整体替换（I-19）；成功 data=`{channelId}`；审计 notify_channel_update（同事务）。
- **POST /monitoring/notify-channel/delete**：req `{channelId}`；校验 MON_009；删除渠道行（发送记录不级联，I-11）；在途发送尝试跳过该渠道；data=`{channelId}`；审计 notify_channel_delete。
- **POST /monitoring/notify-channel/test**：req `{channelId}`；校验 MON_009；同步发送一条固定文本的测试消息（1 次尝试、超时 10s；被停用的渠道同样可测）；data=`{success:boolean, durationMs, httpStatus:number|null, error:string|null}`；无论成败均追加一条 kind=test 的发送记录；审计 notify_channel_test（change，result=success / failure）。机密无法解密时 success=false、error=「机密无法读取，请重新填写」，同样写记录。

**跨接口复用规则**：create / update 共用 ChannelValidator；test 与告警发送共用 NotifyDispatcher 的适配器调用（测试不走队列、不重试）。

#### 4.5.5 领域事件与集成

无 MQ。仓储契约：`NotifyChannelRepository { List, GetByID, GetByName, Count, Create, Update, Delete }`、`NotifyLogRepository { Append, Search(cond,page), PurgeBefore }`。适配器契约（ACL，notifyx）：

```
Notifier {
  Send(ctx, ch ResolvedChannel, msg Message) (httpStatus int, err error)   // 按 type 路由；单次超时 10s；不跟随重定向
}
Message { Kind notify_event_kind; RuleLabel, Metric, Hostname, At string; Value, Threshold float64; Text string }
ResolvedChannel = 渠道非机密配置 + 解密后的机密（仅在发送协程内存态存在，用毕即弃）
```

关联域调用：AuditService.Record（account-auth OHS，同库事务）；外部系统经 Notifier ACL（1.5）；无对其他业务域的出站调用。

### 4.6 monitoring_notify_log（通知发送记录，聚合根——v1.5 新增）

#### 4.6.1 领域模型

**表结构**：monitoring_notify_log 单表（迁移 038；只追加，无 UPDATE 路径；保留 30 天每日清理）。

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 聚合根标识 |
| kind | TEXT | NOT NULL CHECK(in alert,recover,test) | notify_event_kind |
| channel_id / channel_name / channel_type | INTEGER / TEXT / TEXT | NOT NULL | 渠道写入时快照引用（渠道删除不级联，I-11） |
| rule_id | INTEGER | NULL | 规则引用（kind=test 为 NULL） |
| rule_label | TEXT | NULL | 规则显示名快照（如「CPU 使用率超过 90%，持续 5 分钟」） |
| status | TEXT | NOT NULL CHECK(in success,failure) | notify_send_status（结果标注非状态机） |
| attempts | INTEGER | NOT NULL | 实际尝试次数（1~3；测试消息恒为 1） |
| http_status | INTEGER | NULL | HTTP 类渠道的响应状态码；SMTP 为 NULL |
| error_summary | TEXT | NULL | 失败原因摘要（≤200 字符） |
| duration_ms | INTEGER | NOT NULL | 自首次尝试起的总耗时 |
| created_at | DATETIME | NOT NULL | 记录落库时间（≈事件处理完成时间） |

索引：idx_notify_log_created(created_at)、idx_notify_log_channel(channel_id, id DESC)。

**不变量**：I-11（快照引用、不级联）；I-12（事件 × 渠道至多一条）。**领域服务**：NotifyDispatcher（写入方，唯一追加入口）。

#### 4.6.2 状态模型

无状态机（success / failure 为一次性结果标注，写入后不可变）。

#### 4.6.3 子流程设计

无（30 天清理为治理环节：与历史保留清理同一调度执行 `DELETE … WHERE created_at < now-30d`，不写审计）。

#### 4.6.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /monitoring/notify-log/list | GET | admin+readonly | 发送记录分页检索 |

- **GET /monitoring/notify-log/list**：query `{channelId?, status?(notify_send_status), kind?(notify_event_kind), from?, to?, page, pageSize}`（公共分页：page 默认 1、pageSize 默认 20 上限 100；枚举取值非法 → AUTH_012 data.fields）；响应 data=`{items:[{id, kind, channelId, channelName, channelType, channelDeleted:boolean, ruleId, ruleLabel, status, attempts, httpStatus, errorSummary, durationMs, createdAt}], total}`，按 id 倒序；channelDeleted 读时派生（渠道已删除）。查看类不写审计。

#### 4.6.5 领域事件与集成

无 MQ。仓储契约：见 4.5.5（NotifyLogRepository）。关联域调用：无出站。

### 4.7 进程操作（动作语义，无聚合根——进程结束补登 + 优先级 v1.5）

作用对象为本机系统进程（实况，非面板域对象），不建表；动作为「提交 → 系统调用 → 结果反馈」。

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /monitoring/process/signal（补登） | POST | admin | 结束进程（term / kill） |
| /monitoring/process/priority（v1.5） | POST | admin | 调整 nice 值（D-14） |

- **POST /monitoring/process/signal**：req `{pid, signal}`；校验：pid 必填（AUTH_012 data.fields[{field:"pid"}]）、signal ∈ process_signal（AUTH_012 data.fields[{field:"signal"}]）；pid ≤ 1 或面板自身 → MON_006；发送失败（进程已退出 / 系统拒绝）→ MON_007；成功 data=`{pid, signal}`——只表示信号已发出，进程是否退出在下一轮 TOP 清单体现；审计 process_signal（**成功与拒绝均记**，object_type=process，detail={pid, signal, reason?}）。前端须二次确认并写明进程名与进程号（PRD FR-20）。
- **POST /monitoring/process/priority**：req `{pid, nice}`；校验：pid 必填、nice 为 -20~19 的整数（AUTH_012 逐字段）；pid ≤ 1 或面板自身 → MON_012（data.reason ∈ {pid_too_small, panel_self}，并记审计 process_priority_changed result=failure）；setpriority 失败 → MON_013（data.reason 为错误摘要，同样记审计 failure）；成功 data=`{pid, nice, niceBefore}`（**Gate 1 订正 I-01 additive**：niceBefore=调整前 nice 值，取自最新一轮 TOP 清单、取不到为 null——前端成功提示「已从 X 调整为 Y」的取数来源；niceAfter 即提交的 nice 值，不重复下发）；审计 process_priority_changed（change，detail={pid, name, niceBefore, niceAfter}——name 与 niceBefore 取自最新一轮 TOP 清单，取不到为 null）。调整不跨进程重启保留。

## 5. 模块清单汇总

### 5.1 对外服务清单（HTTP OHS 读取契约）

| 服务（接口） | 消费方 | 契约要点 |
|-------------|--------|---------|
| GET /monitoring/metrics/snapshot | 前端监控页；panel-core 仪表盘 | 最新采样全量（v1.1 含逐网卡 interfaces[]，D-09）；轮询 3s（D-01） |
| GET /monitoring/metrics/history | 前端监控页；panel-core 仪表盘 | 窗口×维度×口径序列；清零边界经 startTime/partial（D-03） |
| GET /monitoring/processes/top | 前端监控页；panel-core 仪表盘 | TOP 进程 ≤50（v1.3 起 TopN 10→50；前端默认展示 10，⚠️A12） |
| GET /monitoring/system/info | 前端监控页；panel-core 仪表盘 | 静态+运行信息单响应 |
| GET /monitoring/layout | 前端监控页（按用户） | 概览布局偏好；无偏好=全显默认序 |
| POST /monitoring/layout | 前端监控页（按用户） | 保存概览布局偏好（归一化后回显；AUTH_012 校验） |
| GET /monitoring/alert/rules · GET /monitoring/alerts（补登） | 前端监控页（告警规则弹窗 / 告警横幅） | 规则清单；当前告警与最近事件（内存 200 条，重启清零） |
| POST /monitoring/alert/rule/{create,update,delete}（补登） | 前端监控页（告警规则弹窗） | admin+CSRF；上限 20 条（MON_008）；删除时同事务从渠道 rule_ids 移除（I-10） |
| POST /monitoring/process/signal（补登）· POST /monitoring/process/priority（v1.5） | 前端监控页（TOP 进程表行内操作） | admin+CSRF；拒绝 pid ≤ 1 与面板自身（MON_006 / MON_012）；失败如实返回（MON_007 / MON_013）；成功与拒绝均记审计 |
| GET /monitoring/history/retention · POST /monitoring/history/retention-update（v1.5） | 前端监控页（历史趋势区 / 历史保留设置） | 保留天数 7~365，默认 30；调小下次清理删除、调大不追溯；修改写审计；GET 响应含 devices:{disk,net} 设备清单（历史页「设备」下拉的数据源——Gate 1 订正 W-01） |
| GET /monitoring/metrics/history（v1.5 扩参） | 前端监控页；panel-core 仪表盘 | +window 长窗口三值、+device、+from / to；响应 +step / dataStart；缓冲优先 + 落库回落（D-12）、SQL 时间桶降采样（D-11） |
| GET /monitoring/notify-channel/{list,detail} · POST /monitoring/notify-channel/{create,update,delete,test}（v1.5） | 前端监控页（**页头独立「通知渠道」入口 → 打开 Drawer**——Gate 1 订正 W-04，对齐 admin PageSpec monitoring v1.5 6.1.2；非告警规则弹窗内页签） | 上限 10 条；机密 AES-256-GCM 只写不回显（secretSet）；测试消息同步返回并写记录 |
| GET /monitoring/notify-log/list（v1.5） | 前端监控页（**页头独立「发送记录」入口 → 打开 Drawer**——Gate 1 订正 W-04，对齐 admin PageSpec monitoring v1.5 6.1.3） | 分页筛选；渠道 / 规则为写入时快照引用 |
| 中间件 AuthRequired / RequirePerm（权限键见 3.3） | （复用） | account-auth 提供，顺序见 3.1 |

### 5.2 SQL 清单

v1.4 及之前无（零持久化）。**v1.5**：

| # | SQL | 场景 |
|---|-----|------|
| 1 | INSERT INTO monitoring_minute(…) VALUES (…)；INSERT INTO monitoring_minute_mount / _disk / _net(…) VALUES 多行 | 分钟条目落库（每分钟一次批量事务，单写者；主键冲突即跳过该表行） |
| 2 | SELECT ts, AVG(cpu_total), … FROM monitoring_minute WHERE ts BETWEEN ? AND ? GROUP BY (julianday(ts) * 86400 / :step) | 长窗口降采样查询（主表：速率 / 使用率均值；容量取末值用子查询） |
| 3 | SELECT ts, total_bytes, used_bytes FROM monitoring_minute_mount WHERE ts BETWEEN ? AND ?；SELECT ts, device, AVG(read_bps), AVG(write_bps) FROM monitoring_minute_disk WHERE ts BETWEEN ? AND ? [AND device=?] GROUP BY ts 桶, device；monitoring_minute_net 同构 | 明细查询（逐挂载点 / 逐磁盘 / 逐网卡；带 device 时按设备名过滤） |
| 4 | SELECT MIN(ts) FROM monitoring_minute；SELECT DISTINCT device FROM monitoring_minute_disk（net 同构：SELECT DISTINCT interface FROM monitoring_minute_net） | earliest_ts 派生；device 参数校验与 GET /monitoring/history/retention 响应 devices:{disk,net} 设备清单的同一数据源（Gate 1 订正 W-01） |
| 5 | DELETE FROM monitoring_minute WHERE ts < ?；三张明细同条件 | 保留清理（同事务；cutoff=当前时间 − 保留天数） |
| 6 | SELECT / UPDATE monitoring_history_setting；INSERT OR IGNORE INTO monitoring_history_setting(id, retention_days, updated_at) VALUES (1, 30, …)（启动时 EnsureSingleton——Gate 1 订正 W-05，非迁移语句） | 保留设置读取与修改（单行表 id=1）；单例行的写入时机=面板启动（幂等，每次启动执行，沿 panel_config I-P01 先例） |
| 7 | SELECT COUNT(*), SUM(pgsize) 分表估算（或 PRAGMA page_count × page_size） | dataBytes 估算 |
| 8 | INSERT INTO monitoring_notify_channel(…) / SELECT by id / by name / LIST / COUNT / UPDATE / DELETE | 渠道 CRUD（name 唯一索引；创建前 COUNT 判上限） |
| 9 | UPDATE monitoring_notify_channel SET rule_ids=? WHERE id IN (…) | 删除规则时同事务从渠道绑定集合移除该标识（I-10） |
| 10 | INSERT INTO monitoring_notify_log(…) | 发送记录追加（每次「事件 × 渠道」处理完成一条） |
| 11 | SELECT 带筛选分页（channel_id? / status? / kind? / 时间窗）ORDER BY id DESC LIMIT ? OFFSET ?；SELECT COUNT(*) | 发送记录检索 |
| 12 | DELETE FROM monitoring_notify_log WHERE created_at < ? | 发送记录 30 天清理 |
| 13（补登） | SELECT / INSERT / UPDATE / DELETE monitoring_alert_rule | 告警规则 CRUD（迁移 030） |

### 5.3 DDL

v1.4 及之前无（零持久化）。**v1.5**：

**迁移 037_monitoring_metric_history.sql（设计预分配，尚未落码；纯建新表：单行配置表 + 分钟主表 + 三张明细子表 + 两索引）**——完整 DDL 见 4.1.1。

**迁移 038_monitoring_notify.sql（设计预分配，尚未落码；纯建新表）**：

```sql
-- 038 · monitoring v0.8.1 增量（告警通知渠道，ADR-036）：通知渠道与发送记录。
CREATE TABLE IF NOT EXISTS monitoring_notify_channel (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  name           TEXT    NOT NULL UNIQUE,                       -- ≤64 字符
  type           TEXT    NOT NULL CHECK (type IN ('smtp','webhook','wecom','dingtalk','feishu','telegram')),
  enabled        INTEGER NOT NULL DEFAULT 1 CHECK (enabled IN (0, 1)),
  rule_ids       TEXT    NOT NULL DEFAULT '[]',                 -- JSON 数组；空=全部规则
  notify_recover INTEGER NOT NULL DEFAULT 1 CHECK (notify_recover IN (0, 1)),
  config         TEXT    NOT NULL,                              -- JSON 非机密配置
  secret_cipher  BLOB,                                          -- 机密密文（AES-256-GCM，JSON 对象整体加密）；NULL=未设置
  created_at     DATETIME NOT NULL,
  updated_at     DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS monitoring_notify_log (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  kind          TEXT    NOT NULL CHECK (kind IN ('alert','recover','test')),
  channel_id    INTEGER NOT NULL,                               -- 写入时快照引用（无 FK，渠道删除不级联）
  channel_name  TEXT    NOT NULL,
  channel_type  TEXT    NOT NULL,
  rule_id       INTEGER,                                        -- kind=test 为 NULL
  rule_label    TEXT,                                            -- 规则显示名快照
  status        TEXT    NOT NULL CHECK (status IN ('success','failure')),
  attempts      INTEGER NOT NULL,
  http_status   INTEGER,
  error_summary TEXT,
  duration_ms   INTEGER NOT NULL,
  created_at    DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_notify_log_created ON monitoring_notify_log(created_at);
CREATE INDEX IF NOT EXISTS idx_notify_log_channel ON monitoring_notify_log(channel_id, id DESC);
```

**迁移 030_monitoring_alert_rule.sql（v0.8.0 已落码，v1.5 补登）**：

```sql
CREATE TABLE IF NOT EXISTS monitoring_alert_rule (
  id               INTEGER PRIMARY KEY AUTOINCREMENT,
  metric           TEXT    NOT NULL CHECK (metric IN ('cpu', 'mem', 'disk', 'load')),
  threshold        REAL    NOT NULL,
  duration_minutes INTEGER NOT NULL CHECK (duration_minutes >= 1 AND duration_minutes <= 1440),
  enabled          INTEGER NOT NULL CHECK (enabled IN (0, 1)),
  created_at       DATETIME NOT NULL,
  updated_at       DATETIME NOT NULL,
  CHECK (
    (metric IN ('cpu', 'mem', 'disk') AND threshold > 0 AND threshold <= 100)
    OR (metric = 'load' AND threshold > 0 AND threshold <= 10000)
  )
);
```

**升级测试要求（迁移 037 / 038，B 阶段须落实，沿 store/migrate_test.go 先例）**：

| # | 用例 | 通过标准 |
|---|------|---------|
| U1 | 带数据升级：以现行迁移（至 035）建库并写入各业务表若干行 → 执行 Migrate（跑至 038） | 五张新表建成；monitoring_history_setting 迁移后为空表（**Gate 1 订正 W-05：迁移不含种子行**），面板启动 EnsureSingleton 后含 id=1 且 retention_days=30；既有各表行数与内容逐值不变 |
| U2 | 幂等重放：U1 之后再次执行 Migrate；再次执行启动 EnsureSingleton | 037 / 038 不再执行（schema_migrations 已登记）；EnsureSingleton 幂等（`INSERT OR IGNORE`）不重复插入单例行；无错误 |
| U3 | 全新安装：空库一次 Migrate 至最新 | 建表成功；与带数据升级后的表结构一致 |
| U4 | 唯一性：monitoring_minute 同 ts 两次 INSERT；明细子表同 (ts, 设备) 两次 INSERT | 第二次因主键冲突失败或被 INSERT OR IGNORE 跳过，不产生重复行 |
| U5 | 行为回归（service 层） | 落库写入器失败不中断采样；保留天数调小后下次清理删除超期行；渠道机密落库为密文且任何读接口不回显；**GET /monitoring/history/retention 响应 devices:{disk,net} 与明细子表 DISTINCT 设备名一致、热插拔设备写入后清单随之增减（Gate 1 订正 W-01）** |

## 6. 更新记录

### 6.1 变更记录

| 版本 | 日期 | 变更类型 | 变更摘要 | 目标节号 |
|------|------|---------|---------|---------|
| v1.5（B5 文档同步，不升版本） | 2026-12-21 | rule_changed（文档口径订正） | B5 文档同步（D0 §1.2）：①PRD 待复核-4 裁定落定——既有 6 条非标准路径全部保留不改名（3.1 登记为永久例外；PRD「PUT /monitoring/layout」订正为实际 `POST /monitoring/layout`）；②3.1/3.3 补登权限键映射 `monitoring.view` / `monitoring.manage`（对齐 account-auth v2.12 §D 与 B4 代码 RequirePerm 现况；内置角色行为不变）；零接口 / 零错误码 / 零 DDL / 零枚举变更 | 3.1 / 3.3 / 6.1 |
| v1.5（Gate 1 订正，不升版本；B5 文档同步） | 2026-12-21 | rule_changed（文档口径订正） | **Gate 1 订正（05-reports/gate1-v081-B5-2026-12-20.md，用户裁定 2026-12-21）**：**W-08**——现况描述旧守卫名 RoleRequired → RequirePerm（权限键见 3.3）（1.5 / 3.2 / 5.1）；头部最后更新同步；零接口 / 零错误码 / 零 DDL / 零枚举变更 | 1.5 / 3.2 / 5.1 |
| v1.5（Gate 1 订正，不升版本） | 2026-12-21 | interface_changed（additive）/ rule_changed | Gate 1 WARN/INFO 订正落实（05-reports/gate1-v081-B1-2026-12-20.md，用户裁定 2026-12-21）：**W-01（建议①，D3 additive）**——GET /monitoring/history/retention 响应 +`devices:{disk:[],net:[]}`（该维度落库明细中出现过的设备清单；历史页「设备」下拉选项与 history 的 device 参数校验的同一数据源）：D-13、4.1.4 响应与 device 校验、4.1.5 HistoryStore.Devices 注、5.1、5.2 SQL #4、5.3 U5 测试要求同步；**W-04**——5.1 通知渠道与发送记录消费方措辞改为「页头独立入口 → 各自打开 Drawer」（对齐 admin PageSpec monitoring v1.5，非告警规则弹窗内页签）；**W-05（建议②）**——迁移 037 去掉 INSERT OR IGNORE 种子行，单例配置行改面板启动时 EnsureSingleton 写入（幂等，沿 panel_config I-P01 先例；「迁移只许结构变更、不得含数据写入」的约定登记于 api-panel-core.md D-P31）：4.1.1 DDL、D-13、5.2 SQL #6、5.3 U1/U2 同步；**W-08②**——D-06「无写侧 / 零外呼」、D-07「查询均为非分页单范围读」、4.1.4「history 只读环形缓冲」三处旧口径随 v1.5 增量划改；3.2 panel-core 行「通知正文所需版本号」删除（D-16 消息模板中不存在，主机名取 system_info）；**I-01**——POST /monitoring/process/priority 成功响应 +niceBefore（additive，前端成功提示取数）；**W-03 联动**——3.4 审计动作码行注明已登记 api-account-auth.md v2.9 §3.4 字典（前端 AUDIT_ACTION_TEXT 同步归 B1 前端代码阶段）。零新接口 / 零新错误码 / 零枚举 / 零 DDL 结构变更（迁移 037 尚未落码，去种子行为设计订正）；更新记录行序不动（I-05） | 1.3（D-06/D-07/D-13）/3.2/3.4/4.1.1/4.1.4/4.1.5/4.7/5.1/5.2/5.3/6.1 |
| v1.5 | 2026-12-20 | interface_added / table_added / rule_added / enum_added / enum_value_added / structural | v0.8.1 B1 增量（输入 d0-clarification-v081-2026-12-20.md §1.1 第 2 / 6 项 / §3 / §4、prd-monitoring.md v1.3、ADR-034 / ADR-036 设计默认**待用户复核**）：**①interface_added +10（总 6→22；另补登 6）**——POST /monitoring/process/priority、GET /monitoring/history/retention、POST /monitoring/history/retention-update、GET /monitoring/notify-channel/list / detail、POST /monitoring/notify-channel/create / update / delete / test、GET /monitoring/notify-log/list；**补登 v0.8.0 已落码**：GET /monitoring/alert/rules、GET /monitoring/alerts、POST /monitoring/alert/rule/create / update / delete、POST /monitoring/process/signal（D-18；既有两段式 / 四段式路径偏差登记，归 B5 裁定）；**②table_added**——迁移 037（monitoring_history_setting + monitoring_minute + monitoring_minute_mount / _disk / _net）、迁移 038（monitoring_notify_channel + monitoring_notify_log）；补登迁移 030（monitoring_alert_rule）；本模块由零持久化转为有持久化；**③rule_added**——D-10 落库形态与写入纪律 / D-11 降采样 / D-12 近 24 小时窗口缓冲优先 + 落库回落（I-04 改写）/ D-13 保留设置 / D-14 进程优先级 / D-15 通知渠道与机密 / D-16 发送链路 / D-17 通知适配器契约（接口细节待官方文档核对）/ D-18 补登 / D-19 枚举补登；新增第 2 章（聚合根关系、不变量 I-10~I-13、通知发送 / 规则删除 / 历史清理编排）；不变量 +I-14~I-19；**④interface_changed（additive）**——GET /monitoring/metrics/history 请求 +device / from / to、window 扩三值，响应 +step / dataStart / device / from / to；snapshot 与 top 的 processes 条目 +nice / canSetPriority / canKill；**⑤enum_added**——notify_channel_type / notify_send_status / notify_event_kind（D2 入池）、补登 alert_metric / alert_event_kind / process_signal；metric_window +last_7d / last_30d / last_custom；**⑥错误码**——补登 MON_005~008、新增 MON_009~013；**⑦审计动作码**——补登 process_signal / alert_rule_create / update / delete；+process_priority_changed / monitoring_retention_changed / notify_channel_create / update / delete / test（字典登记归 api-account-auth.md §3.4）；**⑧配置项**——零新增配置文件键（保留天数为库内单行表；密钥文件名 monitoring-notify.key 为编译期常量）；SQL 清单 13 条、升级测试 U1~U5；零配置键、零外部新依赖（通知适配器仅标准库 net/smtp、crypto/tls 与 net/http） | 1.1 / 1.2 / 1.3（D-10~D-19）/ 1.4 / 1.5 / 2（新增）/ 3.1 / 3.2 / 3.3 / 3.4 / 4.1.1 / 4.1.2 / 4.1.3 / 4.1.4 / 4.1.5 / 4.4~4.7（新增）/ 5.1 / 5.2 / 5.3 / 6.1 |
| v1.2 | 2026-11-30 | rule_changed（口径确认登记，零接口变更） | 用户裁决落实（网络合计口径；prd-monitoring.md v1.2）：用户接受新口径「合计 = 所列物理网卡之和」；D-09 ⑤ 登记口径变更的影响——趋势缓冲随面板重启清零，升级后不出现新旧口径混合；**版本更新说明只写口径变更本身**（现象 / 原因，无持续时间），4.1.4 history network 条目同步；不补正、不新增口径字段；零接口变更、零错误码、零枚举变更、零 DDL；**2026-11-30 一致性订正**：文档头「接口规约」原写「无激活技术栈（ACTIVE_STACKS 为空）」，改为 go-vue3 现状口径（沿 api-terminal / api-docker-mgmt 已订正写法）；**Gate 1 订正（不升版本）**：原记「升级后 24 小时内趋势图出现一次口径台阶，必须写进版本更新说明」前提不成立——分钟缓冲为进程内环形缓冲、不落盘，升级重启后清零（I-04）；D-09 ⑤（编号不变）、4.1.4 history network 条目、文档头与本行改写为「升级后不出现新旧口径混合；更新说明只写口径变更本身——现象：升级后网络速率合计通常低于旧版；原因：只统计物理网卡，不再计入回环与虚拟接口；无持续时间」 | 1.3（D-09 ⑤）、4.1.4（history network）、文档头 **代码对齐订正（不升版本，2026-12-01）**：错误码表「说明」列的用户可见文案逐字对齐 backend/internal/errcode 现行消息（提交 c9312a3 文案净化 + v0.7 新增码；语义注记、data 字段与行为约定全部保留）；契约与行为零变化|
| v1.4 | 2026-12-15 | field_added | 概览布局 cards 在四张系统卡之外可附加说明卡（kind=note，id=n+16 位十六进制，标题 1～32 字，正文最多 500 字，最多 8 张）和快捷入口（kind=shortcut，target 为约定页面，同一页面只出现一次）。顺序与系统卡混排。体积上限 4KB→16KB。无新接口。 | 4.3 / 6.1 |
| v1.3 | 2026-12-10 | interface_added×2 + field_changed（top 上限 10→50） + rule_added（布局偏好） | fix/设计小轮（用户实测排版反馈 + 「开放自定义模块」诉求；D0：d0-clarification-monitoring-layout-2026-12-10.md，报告 05-reports/fix-monitoring-layout-2026-12-10.md）：①interface_added×2——GET/POST /monitoring/layout （概览布局偏好按用户读写；迁移 028 user_pref 通用键值表，值 ≤4KB；POST 走 CsrfGuard；不写审计——视图偏好非安全相关）；②top 上限 TopN 10→50（概览条数选择 10/25/50 的服务端候选；快照响应 additive——数组元素变多）；③rule_added——布局校验（v=1、卡片/模块 id 白名单全量各一次、≤4KB，非法 AUTH_012 字段级）与「入口隐藏≠权限变更」口径；三栏拆卡为纯前端（实时快照 Card B 拆为算力/存储与网络两卡）。零 DDL 之外的领域变化；两角色同权读写各自视图 | 3.3/3.4/4.3/5.1/6.1 |
| v1.1 | 2026-11-30 | field_added + rule_added + rule_changed | v0.7 迭代增量（d0-clarification-v0.7-iteration-2026-11-30.md §1.3 C4 多网卡明细；prd-monitoring.md v1.1 FR-10）：①field_added：GET /monitoring/metrics/snapshot 响应 net 组 +interfaces:[{name, upBps, downBps}]（逐网卡收发速率，additive；接口数不变 4，S7 Action 数不变）；②rule_added D-09 分网卡速率与所列网卡口径（逐接口计数差分；所列网卡=物理网卡〔/sys/class/net/{name}/device 判定 + 虚拟化环境名称规则回退〕；合计=所列网卡之和；逐网卡仅实时层不进分钟缓冲；口径台阶如实登记）；③rule_changed：⚠️A13 网络口径 v1.1 修订（条目字段 net_up_bps/net_down_bps 语义、history network 序列、新增不变量 I-09 合计与明细同源同轮）；无新接口、无新错误码、无新枚举、零 DDL | 1.3（D-09）、4.1.1（字段清单/I-09）、4.1.4（snapshot/history network）、5.1 |
| v1.0 | 2026-11-12 | initial | 首次生成：4 个只读 HTTP 接口（/monitoring/{metrics/{snapshot,history},processes/top,system/info}，全部 GET、admin+readonly）+ 1 个进程内缓冲访问契约 MetricsBuffer + 零持久化（无表/无 DDL/无 SQL）+ 4 错误码（MON_001~004）+ 3 枚举引用（metric_window/metric_dimension D2 已定稿、metric_scope 本次定稿入池）+ 8 项设计决策（D-01 REST 轮询、D-03 series 统一形状、D-04 scope 参数、D-05 缓冲内存估算等）；关闭 prd-monitoring.md 待对齐-1/-3/-4；无旧版对比 | — |

### 6.2 变更类型词汇表

| 变更类型 | 含义 | 需要目标节号 |
|---------|------|------------|
| `initial` | 首次生成 | 否 |
| `structural` | 章节增删/重组 | 否 |
| `table_added` / `table_changed` | 新增/变更数据表 | 是 |
| `field_added` / `field_changed` / `field_removed` | 字段增删改 | 是 |
| `enum_added` / `enum_value_added` / `enum_value_changed` | 枚举增删改 | 是 |
| `interface_added` / `interface_changed` / `interface_removed` | 接口增删改 | 是 |
| `state_added` / `state_changed` / `flow_added` / `flow_changed` | 状态/流转增删改 | 是 |
| `rule_added` / `rule_changed` | 规则增删改 | 是 |
| `event_added` / `event_changed` | 领域事件增删改 | 是 |

### 6.3 版本号规则

语义化版本：vMAJOR.MINOR——结构/接口增删改升 MAJOR；字段/枚举/规则微调升 MINOR；本文档随模块迭代在 6.1 追加行。
