# 斗拱面板 系统监控（monitoring）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v1.4 |
| 状态 | 稳定 |
| 最后更新 | 2026-12-15（v1.4 布局 cards 可附加说明卡与快捷入口，体积上限 16KB）；2026-12-10（v1.3 概览布局偏好：三栏拆卡+卡片/模块入口自定义〔D0：d0-clarification-monitoring-layout-2026-12-10.md，存库按用户迁移 028〕+ TopN 10→50；2026-11-30（v1.2 用户裁决落实：网络合计口径（合计=所列物理网卡之和）获确认；D-09 ⑤ 与 history network 条目登记口径变更的影响——趋势缓冲随面板重启清零，升级后不出现新旧口径混合；版本更新说明只写口径变更本身（Gate 1 订正后措辞）；零接口变更、零错误码、零枚举变更。v1.1 v0.7 迭代增量：C4 多网卡明细——快照响应 net 组 +interfaces[] 逐网卡速率，合计口径改为所列网卡之和；零新接口、零错误码、零枚举变更） |
| 输入 | prd-monitoring.md v1.2（完备性检查通过：G 5/5、T 适用 3/3、N 4/4；FR-10 网卡收发速率分设备查看；v1.2 用户裁决：网络合计口径确认与版本更新说明要求）、**用户裁决（2026-11-30，监控的网络合计口径）**、domain-model.md v1.2（monitoring 域：2 值对象，无聚合根）、d0-clarification-monitoring.md、d0-clarification-v0.7-iteration-2026-11-30.md（C4）、D1 三文档（BA/AA/FL v1.1） |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3；**2026-11-30 订正**——本格原写「无激活技术栈（ACTIVE_STACKS 为空）——按通用 REST/JSON 契约设计」，与 profile 已激活 go-vue3 的现状不符）；认证=HttpOnly Cookie 会话（R-02）；鉴权=RBAC 两角色边界矩阵（ADR-018）；包络字段沿全项目既有契约 `message`（栈规约 §1 `msg` 的项目级统一偏差）；路径沿项目三段式 `/domain/resource/action`（G1-08，栈规约 §3 REST 形态的项目级裁剪）；**零持久化**（ADR-014：无表、无 DDL、无 SQL） |

## 1. 模块设计概述

### 1.1 业务背景及目标

系统监控是斗拱面板的只读观测服务：为登录运维者提供所在服务器的实时快照（CPU 总/分核、内存、磁盘容量与 IO、网络上下行、负载）、TOP 进程清单、近 1h/24h 历史趋势与系统信息。数据由后台采集链路持续生产（3 秒采样 → 1 分钟聚合 → 进程内环形缓冲 1440 条 ≈ 24h，ADR-014 不落库），接口侧全部为只读查询（admin/readonly 同等可用，ADR-018）。它是登录后首页可见性的直接来源（idea.md §6 M1 验收），并被 panel-core 仪表盘页消费（D0 模块定位）。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | 周期采样与环形缓冲维护（后台机制）、实时快照/历史趋势/TOP 进程/系统信息四类只读查询接口 |
| 本模块不做（接口边界） | ① systemd 服务管理——归 service-mgmt；② 告警/通知——非目标；③ 进程操作（kill/优先级）——不做；④ 监控页面外壳与导航——归 panel-core；⑤ 历史数据落库与 >24h 回看——ADR-014 拍板不落库；⑥ 认证/鉴权本体——复用 account-auth 中间件（本模块仅声明依赖） |
| 与存储的关系 | **零持久化**：无表、无 DDL、无 SQL（ADR-014；domain-model.md 存储映射说明「monitoring→无表」）；metric 为进程内环形缓冲，system_info 为实时投影 |

### 1.3 设计决策

| # | 决策 | 理由 |
|---|------|------|
| D-01 | 数据供给形态=**REST 拉取（轮询）**，不建 WS 推送通道：快照/TOP 前端轮询间隔建议 3s（与采样周期一致），趋势仅在切换窗口/维度时拉取一次 | 数据源 3s 采样，轮询已达更新上限；避免常驻长连接内存/连接开销（<60MB 轻量哲学）；终端 WS 场景归 terminal，监控无此必要。**关闭 prd-monitoring.md 待对齐-1** |
| D-02 | 度量单位与精度口径：速率一律 bytes/s（B/s）整数、百分比 1 位小数、容量 bytes 整数、负载原值（2 位小数）、uptime 秒整数；人类可读格式化归前端（D4/呈现层） | 接口层统一 SI 基本单位，消除单位歧义；前端按需格式化 |
| D-03 | 历史趋势响应统一形状 `series[]`：`{key, label, unit, points:[{ts, v}]}`，`v=null` 表达该分钟缺失（采样失败/未覆盖）；响应级 `startTime`（数据起点，表达重启清零边界）+ `partial`（窗口内存在缺失） | 单一形状承载全部维度（磁盘分设备/多序列），gap 与清零边界显式表达；**关闭 prd-monitoring.md 待对齐-3 字段形态部分**（呈现归 D4） |
| D-04 | CPU 趋势子口径走查询参数 `scope`（metric_scope{total, per_core}，默认 total，仅 dimension=cpu 时合法）；实时快照单响应两层（totalPercent + perCore[]）无需参数 | 快照一次拿全（页首渲染），趋势按需选择口径避免默认下发分核矩阵（核数×1440 点）；**关闭 prd-monitoring.md 待对齐-4 接口部分** |
| D-05 | 缓冲内存估算与护栏：单条目≈2KB（16 核/≤8 磁盘/≤8 网卡 + TOP 50 进程口径〔v1.3：10→50，单条目 +≈4KB、总量 ≈ ≤7MB〕），1440 条 ≈ ≤3MB；不设设备数截断（如实记录），超大规格主机（>64 核或 >16 盘）由 B 阶段实测复核 | 远低于面板 <60MB 预算（idea.md §6）；不虚构截断规则，估算口径显式记录待实测 |
| D-06 | 混合模式（MIXED）声明：全部对象实际为自管只读（无外部数据源，R-09 零外呼），不设 manage_mode 字段，权限管控按角色区分 | 分册 Step 2 默认混合模式；本模块无托管侧、无写侧 |
| D-07 | 查询均为非分页单范围读：快照/TOP/系统信息为单点读；历史趋势以窗口为范围一次返回，窗口内无数据返回空 series + startTime=null（code=0，非错误流） | 监控查询天然幂等且量级有界（1440 点上限）；空数据为常态（重启初期），以正常响应表达 |
| D-08 | 采集失败不虚构数据：单指标失败该值缺失（趋势 v=null/快照字段置空并标注），系统信息部分失败失败字段 null + errors[] | R-14 精神延伸至数据侧：不伪造默认值；快照携带采集时间戳可辨识数据新旧 |
| D-09 | **分网卡速率与所列网卡口径（v1.1，C4）**：①采样改逐接口读取计数器（gopsutil `net.IOCounters(pernic=true)`），每块网卡独立维护差分基线，速率 = 计数差 / 实际流逝时间（与既有合计同式，D-02 bytes/s 整数；新出现或计数回绕的网卡当轮速率为 null，下一轮起有值）；②**所列网卡 = 物理网卡**——判定依据为存在 `/sys/class/net/{name}/device`（PCI/USB/平台设备入口），由此一并排除回环（lo）、容器与网桥虚拟接口（docker0 / veth* / br-* / virbr*）、bond / VLAN 子接口 / tun·tap·wg 等全部虚拟接口；**回退规则**：按物理判定一块网卡都没有时（WSL、LXC 等虚拟化环境里接口没有 device 入口），改用名称规则「非回环且名称不以 docker / veth / br- / virbr 开头」；③**合计 `net.upBps / net.downBps = 所列网卡速率之和**（替代 v1.0 的「系统全部接口求和」——旧口径把回环流量〔应用连本机数据库等〕算进网络速率，且在有 bond/桥接/VLAN 的机器上父子接口重复计数）；合计只累加本轮有值的网卡，全部网卡都无值时合计为 null；④逐网卡速率**仅驻留实时层**（最新采样单槽位），不写入分钟聚合条目、不进环形缓冲——分网卡历史趋势不做，缓冲内存估算 D-05 不变；⑤口径变更的影响如实登记：趋势缓冲为进程内环形缓冲、随面板重启清零（I-04），升级必然重启面板进程，因此**升级后不出现新旧口径混合**，趋势图网络维度无口径台阶，无需补正、不为此给缓冲条目增加口径字段；**版本更新说明只写口径变更本身（v1.2，用户裁决 2026-11-30 接受新口径；Gate 1 订正措辞）——现象：升级后网络速率合计通常低于旧版；原因：只统计物理网卡，不再计入回环与虚拟接口；无持续时间**；⑥判定规则为编译期常量，非用户可配、无写面 | D0 v0.7 C4「监控页按网卡分别展示收发速率（现状只有汇总）」；取「物理网卡」而非名称黑名单为主判据的理由：bond/桥接/VLAN/隧道等父子接口会使合计重复计算，物理判定一次覆盖，名称规则只作虚拟化环境回退；合计取所列网卡之和使「合计 = 各行相加」恒成立（界面上可直接核对） |

### 1.4 领域对象总览

| 领域对象 | 分类 | 承载 | 服务接口 |
|---------|------|------|---------|
| metric（监控指标条目） | 值对象 | 进程内环形缓冲（1min × 1440，滚动淘汰，ADR-014）；无表 | /monitoring/metrics/snapshot、/monitoring/metrics/history、/monitoring/processes/top |
| system_info（系统信息投影） | 值对象 | 实时获取不持久化；无表 | /monitoring/system/info |

无聚合根（D2 判定：A1-A4 全不通过，只读观测流）；无子流程；无关联领域对象（不持有任何外部域 ID）；无领域事件与 MQ（D-05 先例同理：单机单体，R-09）。

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| panel-core（仪表盘页） | 被依赖 | OHS：监控数据读取契约（本模块 4 个 GET 接口，见 5.1）；供给形态 REST 拉取（D-01） |
| account-auth | 遵奉者 | 全部接口位于 Cookie 会话后（R-02，AuthRequired）；readonly 全可看（ADR-018，RoleRequired）；复用其中间件链，不自建鉴权 |
| 操作系统（本机） | 数据源 | 进程内采集（gopsutil 选型，idea.md §5.3，材料给定事实）；非外部系统对接，无 ACL 必要（R-09 零外呼） |

> 跨聚合根设计（第 2 章）：不适用——本模块无聚合根（工具类裁剪矩阵第 2 章「—」），跨对象约束以不变量形式列于 4.1.1。

## 3. 应用/基础设施层设计

### 3.1 接口规范

| 项 | 规范 |
|----|------|
| 路径格式 | `/monitoring/{resource}/{action}` 三段式；资源复数（metrics/processes）或单数（system）按语义 |
| HTTP 方法 | 全部 GET（只读模块，无任何写接口） |
| 响应格式 | `{"code": 0, "message": "ok", "data": {...}}`；code=0 成功，非 0 见 3.4 错误码（与 account-auth D-07 同一契约） |
| 时间格式 | ISO-8601 UTC（公共约定）；秒级采样时间戳、分钟级序列点时间戳 |
| 认证 | 复用 account-auth：HttpOnly Cookie `dg_session`（AuthRequired） |
| CSRF | 不适用——本模块全部为 GET 只读（CSRF 校验针对变更类请求，R-02） |
| 中间件链 | AuthRequired → RoleRequired（全部接口 admin+readonly，无差异化角色分支） |
| 用户类型标注 | 全部接口：admin+readonly（ADR-018 全可看；访客不可达） |

### 3.2 依赖与约束

| 依赖 | 类型 | 约束 |
|------|------|------|
| account-auth 中间件 | 框架 | AuthRequired/RoleRequired 注册顺序见 3.1；不得自建会话解析 |
| 本机系统读取（gopsutil 类） | 数据源 | 采集协程容错：单轮单指标失败不中断采集进程（PRD N2）；采集周期 3s（⚠️A12） |
| panel-core | 下游消费方 | 仅经 4 个 GET 接口消费（OHS 契约，5.1）；不得直读进程内缓冲结构 |

### 3.3 权限模型

角色：admin / readonly（panel_role 固定枚举）；本模块无访客可达面。

**接口权限矩阵**：

| 接口 | admin | readonly | CSRF |
|------|-------|----------|------|
| GET /monitoring/metrics/snapshot | ✓ | ✓（ADR-018 全可看） | —（GET） |
| GET /monitoring/metrics/history | ✓ | ✓（ADR-018 全可看） | —（GET） |
| GET /monitoring/processes/top | ✓ | ✓（ADR-018 全可看） | —（GET） |
| GET /monitoring/system/info | ✓ | ✓（ADR-018 全可看） | —（GET） |
| GET /monitoring/layout | ✓ | ✓（ADR-018 全可看；按用户读写自身视图） | —（GET） |
| POST /monitoring/layout | ✓ | ✓（各自保存自己的视图偏好） | ✓（CsrfGuard POST，R-02） |

数据权限规则：无行级隔离——监控数据不含任何操作者维度，两角色可见集完全一致；本模块无变更接口，不存在只读越权拒绝面（越权场景=未登录，由 AUTH_001/002 统一处理）。

### 3.4 公共规范

**错误码**（monitoring 前缀，新增 4 个；认证类复用 account-auth 错误码 AUTH_001/002）：

| code | 标识 | HTTP 语义 | 说明 |
|------|------|----------|------|
| 0 | OK | 成功 | — |
| MON_001 | INVALID_WINDOW | 参数错误 | window 取值非法（metric_window：last_1h\|last_24h） |
| MON_002 | INVALID_DIMENSION | 参数错误 | dimension 取值非法（metric_dimension：cpu\|memory\|disk\|network\|load） |
| MON_003 | INVALID_SCOPE | 参数错误 | scope 取值非法，或仅 dimension=cpu 时允许携带——dimension≠cpu 时携带 scope 同拒（D-04） |
| MON_004 | NO_DATA_YET | 数据未就绪 | 监控数据尚未就绪（启动后首轮采样未完成）——启动后尚无成功采样（快照/TOP/趋势均可能；code=0 空序列优先，见 D-07） |

**枚举**（均在 workspace/01-solution/04-business-enum.md 定义；前两个 D2 定稿、metric_scope 本次 D3 定稿）：

| 枚举标识 | 取值 | 用途 |
|---------|------|------|
| metric_window | last_1h \| last_24h | 趋势时间窗口 |
| metric_dimension | cpu \| memory \| disk \| network \| load | 趋势指标维度 |
| metric_scope | total \| per_core | cpu 维度统计口径（D-04） |
| panel_role | admin \| readonly | 权限模型角色（引用，account-auth 定稿） |

**业务常量**（非枚举池条目）：

| 常量 | 值 | 说明 |
|------|-----|------|
| 采样周期 | 3s | ⚠️A12；采集协程节拍 |
| 缓冲容量 | 1440 条（1min 粒度 ≈ 24h） | ⚠️A12；滚动淘汰 |
| TOP 进程数 | 10 | ⚠️A12；按 CPU 占用降序 |
| series 命名前缀 | cpu_total / cpu_core_{n} / memory_used / disk_capacity:{mount} / disk_io_read / disk_io_write / network_up / network_down / load_1m / load_5m / load_15m | D-03 统一形状的 key 规范 |
| 所列网卡判定（v1.1） | 主判据：存在 `/sys/class/net/{name}/device`；回退判据（主判据一块都没有时）：非回环且名称不以 docker / veth / br- / virbr 开头 | D-09；编译期常量，非用户可配；决定 net.interfaces[] 与网络合计的覆盖范围 |

**配置项**：无——采样周期/缓冲容量/TOP N/所列网卡判定规则为编译期常量（⚠️A12 定值，PRD OUT-6：无用户可配置面），非配置键、不入库。

## 4. 领域对象与服务详细设计

> 本模块无聚合根（工具类），本章按领域对象组织；各节保持与先例一致的子节结构（领域模型→状态模型→子流程→接口设计→事件与集成）。

### 4.1 metric（监控指标条目，值对象 + 环形缓冲链路）

#### 4.1.1 领域模型

**表结构组合**：无表（ADR-014 零持久化）。metric 条目驻留进程内环形缓冲：1 分钟聚合粒度 × 1440 条（⚠️A12），满后滚动淘汰最旧；面板重启即清空、从零积累。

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
| net_interfaces | {name, upBps, downBps}[] | 逐网卡上下行速率（v1.1 C4，D-09；仅实时层条目携带，分钟聚合条目不含——分网卡历史不做；name=系统接口名，upBps/downBps 可空） |
| load_1m / load_5m / load_15m | float(2 位小数) | 系统负载 |
| top_processes | {pid, name, cpuPercent, memBytes}[]（≤50，v1.3 起 TopN 10→50） | TOP 进程清单（⚠️A12，按 cpuPercent 降序） |
| degraded | bool | 本轮存在采集失败指标（部分字段缺省） |

实时层：最新 3s 采样条目（同结构、未聚合）仅驻留内存单槽位，供快照/TOP 直读；分钟聚合异步落入环形缓冲。双层组织（实时最新 + 历史缓冲）见 D1 BA 术语表。**v1.1**：net_interfaces 只在实时层条目上承载（单槽位内 ≤ 数十项，每项 名称 + 两个整数），分钟条目 MinuteEntry 不扩字段。

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-01 | 缓冲条目不可变：写入后不更新（淘汰即丢弃，无修改语义） | 结构保证（只追加式写入） |
| I-02 | 缓冲容量恒 ≤1440 条：满后写入必伴随最旧条目淘汰 | 环形结构保证 |
| I-03 | 单写者：分钟聚合写入仅来自采集链路聚合步骤；读取并发不限，互斥策略为 B 阶段实现细节（PRD N2） | 架构约束 |
| I-04 | 重启即空：缓冲不落库，进程生命周期 = 数据生命周期（ADR-014）；history 的 startTime 恒 ≥ 本进程启动时刻 | 结构保证 |
| I-05 | 条目字段不伪造：采集失败指标置缺省并置 degraded=true（D-08）；聚合条目含 null 值时趋势对应点 v=null | 写入侧校验 |
| I-06 | TOP 进程 ≤50（v1.3 起 TopN 10→50；前端默认展示 10）、按 cpuPercent 降序（⚠️A12） | 采样侧保证 |
| I-09 | 合计与明细同源同轮（v1.1，D-09）：快照响应 `net.upBps / net.downBps` 恒等于 `net.interfaces[]` 中本轮有值网卡的 upBps / downBps 之和；逐网卡速率不进入分钟缓冲 | 采样侧同一轮计算（合计由明细求和得出，不另行读取全设备合计） |

**领域服务**：MetricsSampler（3s 周期采集 + 容错）、MinuteAggregator（3s→1min 聚合入缓冲）、RingBuffer（I-01~04 承载）。

#### 4.1.2 状态模型

无状态机（PRD 第六部分辨析：时间窗口/维度/口径为查询参数枚举，缓冲滚动覆盖为内存结构行为，均非领域状态）。

#### 4.1.3 子流程设计

无（采样与分钟聚合为后台机制链路，无独立生命周期状态；domain-model.md 第四部分已声明）。

#### 4.1.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /monitoring/metrics/snapshot | GET | admin+readonly | 实时快照（最新采样条目） |
| /monitoring/metrics/history | GET | admin+readonly | 历史趋势序列（窗口 × 维度 × 口径） |
| /monitoring/processes/top | GET | admin+readonly | TOP 进程清单（最新轮） |

**接口详情**：

- **GET /monitoring/metrics/snapshot**：无 query。校验：无参数；数据就绪性见下。响应 data=`{ts, degraded, cpu:{totalPercent, perCore:[float]}, memory:{usedBytes, totalBytes, usedPercent}, disk:{capacity:[{mount, totalBytes, usedBytes}], ioReadBps, ioWriteBps}, net:{upBps, downBps, interfaces:[{name, upBps, downBps}]}, load:{l1, l5, l15}, processes:[{pid, name, cpuPercent, memBytes}]}`——processes 为最新 TOP 清单（快照页一次取全，避免快照与 TOP 两次轮询错拍；/processes/top 保留为独立契约供仪表盘单取）。**v1.1 net 组扩展（C4）**：`interfaces[]` 为逐网卡收发速率清单（所列网卡口径见 D-09；按接口名稳定排序，便于前端按行原位刷新；每项 name 非空、upBps/downBps 可空——新加入或计数回绕的网卡当轮为 null；空数组 []=没有可列示的网卡；整轮网络采集失败时 interfaces=null 且 upBps/downBps=null）；`upBps/downBps` = 清单各行有值项之和（I-09）。启动后首轮采样未完成返回 MON_004；单指标失败对应字段 null + degraded=true（D-08）；单块网卡速率为空不置 degraded（整轮网络采集失败才置位）。
- **GET /monitoring/metrics/history**：query `{window, dimension, scope?}`。校验（R-14）：window ∈ metric_window 否则 MON_001；dimension ∈ metric_dimension 否则 MON_002；scope 省略时默认 total，非空时须 ∈ metric_scope 且仅 dimension=cpu 合法，否则 MON_003。响应 data=`{window, dimension, scope, startTime, partial, series:[{key, label, unit, points:[{ts, v}]}]}`：
  - cpu + total → 1 条 series（key=cpu_total, unit=percent）；cpu + per_core → 每核 1 条（key=cpu_core_{n}）；
  - memory → 1 条（key=memory_used, unit=percent，v=usedPercent）；
  - disk → 每挂载点 1 条（key=disk_capacity:{mount}, unit=bytes, v=usedBytes）+ 2 条合计 IO（key=disk_io_read / disk_io_write, unit=bps）；
  - network → 2 条（key=network_up / network_down, unit=bps；v1.1 起为所列网卡合计，与快照同口径 D-09；分网卡历史序列不做；**v1.2：趋势缓冲随面板重启清零，升级后序列不出现新旧口径混合、无口径台阶；版本更新说明只写口径变更本身（升级后合计通常低于旧版——只统计物理网卡），D-09 ⑤**）。
  - load → 3 条（key=load_1m / load_5m / load_15m, unit=value）。
  - `startTime` = 窗口内最早有效点时间（受 I-04 约束 ≥ 进程启动时刻；无数据时 null）；`partial` = 窗口内存在 v=null 点或窗口未被数据完整覆盖；点数上限 = 窗口分钟数（last_1h→≤60、last_24h→≤1440）；窗口内无任何数据 → series=[] + startTime=null + code=0（D-07）。
- **GET /monitoring/processes/top**：无 query。响应 data=`{ts, processes:[{pid, name, cpuPercent, memBytes}]}`（≤50，降序，I-06；v1.3 起 TopN 10→50）；本轮 TOP 采集失败返回 MON_004（区别于指标降级——进程维度无部分成功语义）。

**跨接口复用规则**：快照与 TOP 同源于最新采样槽位（一次内存读）；history 只读环形缓冲（SnapshotReader 不得穿透到缓冲内部结构，3.2 约束）；参数枚举校验统一走 ParamsGuard（MON_001~003 映射）。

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
```

关联域调用：无出站；被调用契约 = 监控数据读取契约（4 个 GET 接口，5.1）。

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
| 中间件 AuthRequired / RoleRequired | （复用） | account-auth 提供，顺序见 3.1 |

### 5.2 SQL 清单

**无**——本模块零持久化（ADR-014）：metric 为进程内环形缓冲、system_info 为实时投影，无任何 SQLite 表读写（domain-model.md 存储映射说明「monitoring→无表」）。

### 5.3 DDL

**无**——零持久化（同 5.2；本模块不新增任何表，面板库 schema 无变更）。

## 6. 更新记录

### 6.1 变更记录

| 版本 | 日期 | 变更类型 | 变更摘要 | 目标节号 |
|------|------|---------|---------|---------|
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
