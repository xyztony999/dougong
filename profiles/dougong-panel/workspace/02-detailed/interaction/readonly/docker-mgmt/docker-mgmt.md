# PageSpec · 容器管理（docker-mgmt） · 只读用户（readonly）

| 属性 | 值 |
|------|-----|
| 版本 | v1.4 |
| 状态 | 稳定 |
| 最后更新 | 2026-12-21（**v1.4 B5 文档同步注记**：镜像本机构建对本角色不可达——负空间 24→25（+imageBuild：镜像 Tab 工具栏「构建镜像」按钮与 Dialog 不渲染）；Action 13 不变；数据源 api v1.4）；2026-12-21（**Gate 1 订正，不升版本，B5 文档同步**：W-06 第 8 节行 1/2/6/12 与边界依据刷新为 v1.4 现值 25/25 负空间（+v1.4 image/build 1；写接口 23 + 终端 2 = 25）；W-08 第 2 节越界兜底旧守卫名 RoleRequired → RequirePerm（权限键见 3.3）；唯一数据源指针 v1.3→v1.4；9 节变更记录 +Gate 1 订正行）；2026-11-30（v1.3 v0.7 迭代 C7 D4：容器内终端对本角色不可达——负空间 +2（预检与终端通道两端点、容器行「终端」入口不渲染）；无新增可看内容；**同日收尾补登**：v1.2 的 2 读 Action（appList / appLogs）与 5 项负空间补入第 2 节表〔第 2b 节〕，v1.3 小节改号为第 2c 节，S7 复跑与 api 双向一致；**同日二次收尾（不升版本）**：第 8 节检查 6 的「容器内终端二期 OUT」与 v1.3 矛盾，订正为「v1.3 已纳入、对本角色不可达」；负空间基数 13 → 24〔头部公共页定义、边界依据与检查 2 / 6 的 v1.0 基数标注订正〕；**同日三次收尾（不升版本）**：与 admin 文档同步容器暂停口径（暂停期间终端暂时无响应、恢复后可继续使用，不作为断开情形）——对本角色无新增可看内容与 Action，仅在第 2c 节登记该能力不可达；**2026-12-01 Gate 1 订正（不升版本）**：头部与 §1 的「五 Tab」「五类清单」改六页签 / 含应用清单（W-07）；第 4 节差异表补「应用」页签行（I-05）） |
| 用户类型 | readonly |
| 唯一数据源 | 02-detailed/api/api-docker-mgmt.md v1.4（v1.2 及以前依据 v1.1） |
| 公共页定义 | **以 admin 文档（../admin/docker-mgmt/docker-mgmt.md）为单一事实源**——页头 daemon 状态 Card/引导态/六页签（v1.2 起含「应用」；2026-12-01 Gate 1 订正：原写五 Tab）/表格列/Drawer/错误处理/刷新纪律逐字复用；本文档仅声明子集差异与负空间（本模块存在 **23 个写接口（v1.4 +image/build）**与 2 个容器内终端端点，readonly 为子集视角，对照 firewall/service-mgmt 模式而非 monitoring 全等模式；2026-11-30 订正：原写「13 个写接口」为 v1.0 基数） |
| 边界依据 | ADR-018：全模块可查看 + 禁一切变更/终端/上传下载——容器启停/重启/暂停恢复/删除、镜像拉取/删除、卷删除、网络删除、Compose up/down/restart 均为变更类动作，readonly 界面无入口、越界请求被全局边界管控拒绝（api 3.3 权限矩阵 25 个 ✗ 项〔v1.0 13 + v1.1 4 + v1.2 5 + v1.3 2 + v1.4 1〕+ AUTH_008；2026-11-30 订正：原写「13 个 ✗ 项」为 v1.0 基数）；容器与 Compose 日志（含 WS 跟随）、资源占用为查看类，readonly 全保留；**v1.3：容器内终端属 Web 终端类能力，readonly 无入口**（ADR-018 禁 Web 终端在容器侧的同判；api 3.3 新增 2 个 ✗ 项 + AUTH_008） |
| 组件体系 | Vue 3 + Naive UI（同 admin 文档） |

## 第 1 节 模块元信息

| 项 | 值 |
|----|-----|
| 模块编码 | docker-mgmt |
| 业务类型 | 工具类（同 admin 判定） |
| 页面类型 | hybrid ×1（容器管理页：页头状态 Card + 引导态 + 六页签〔容器 / 应用 / Compose / 镜像 / 卷 / 网络〕，同 admin） |
| 可见页面 | /docker——与 admin 同路由（readonly 可进入查看五类投影清单与面板应用清单、容器与 Compose 日志、资源占用、接管结论全集，FL 2.2「全可看」；2026-12-01 Gate 1 订正：原写「五类清单」未计 v1.2 应用清单） |
| 错误处理 | 与 admin 一致，另含 AUTH_008 全局边界拒绝提示「权限不足：只读角色禁止容器管理变更操作」（正常 UI 无入口不触发——api 3.3 readonly 写全 ✗ + 全局中间件拦截）；DK_003~018 中写侧错误码（DK_004~006/008/010~013/016/018）正常流程对 readonly 不可达（无写入口）；**v1.3：容器内终端两端点对本角色不可达**（DK_033/034、TERM_001/006 与 closed 帧在正常流程不可达；越界的预检或连接请求被拒绝） |

## 第 2a 节 v1.1 新增负空间（创建类，2026-11-22）

containerCreate / volumeCreate / networkCreate / composeCreate 四 Action readonly 全部负空间不渲染（ADR-018：创建类为变更操作 admin 专属）；四 Tab 工具栏无「创建」入口。

## 第 2b 节 v1.2 新增可看 Action 与负空间（面板应用与 Compose 删除，2026-11-30 补登）

- **可看（2 读 Action，登记于第 2 节表）**：appList（GET /docker/app/list，应用清单与状态）、appLogs（GET /docker/app/logs，应用日志 Drawer）——观测类，ADR-018 全可看。
- **负空间（5 个写端点，登记于第 2 节负空间表）**：appCreate（POST /docker/app/create）、appService（POST /docker/app/service）、appDelete（POST /docker/app/delete）、appSite（POST /docker/app/site）、composeDelete（POST /docker/compose/delete）——「应用」页签工具栏无「创建应用」按钮、应用列表操作列整列不渲染；Compose 页签无「删除项目」入口。页面级的七个变更入口（创建应用、启动 / 停止 / 重启、建站、删除、删除项目）对应上述五个端点。

> 本节随 v1.2（ADR-033）上线，当时只在文末「增量 v1.2」小节以文字登记、未入 Action 表；2026-11-30 补登第 2 节两张表，使只读侧 Action 与 api-docker-mgmt.md 的 admin+readonly 端点逐项对应。

## 第 2c 节 v1.3 新增负空间（容器内终端，2026-11-30）

containerTerminalCheck（GET /docker/container/terminal-check）/ containerTerminalConnect（WS /docker/container/terminal-connect）两 Action readonly 全部负空间不渲染（ADR-018 禁 Web 终端——容器内终端同判）：容器行不出现「终端」按钮（运行中容器亦然），容器终端窗口不可达，页面不发起任何容器内终端预检或连接。对应 api 3.3 权限矩阵 v1.3 新增的 2 个 ✗ 项。

> 负空间落法：容器 Tab 操作列本就整列不渲染（第 2 节），「终端」入口位于该列内，随列一并不存在；不另设禁用置灰的占位按钮。

容器在终端窗口打开期间被暂停时的呈现（终端暂时无响应、窗口保持打开、界面不额外提示——2026-11-30 主会话裁定，admin 文档 5.9）同属本角色不可达的能力：只读页面没有容器终端窗口，不出现任何相关提示；本项对本角色无新增可看内容、无新增 Action。

## 第 2 节 Action 定义

| Action | 方法 | 路径 | 页面 | 说明 |
|--------|------|------|------|------|
| daemonStatus | GET | /docker/daemon/status | docker·页头状态 Card | 与 admin 一致（同刷新纪律；readonly 亦见引导态与不可用 detail） |
| containerList | GET | /docker/container/list | docker·Tab 容器 | 与 admin 一致（同筛选参数——筛选为查看能力，ADR-018 全可看） |
| containerLogs | GET | /docker/container/logs | docker·容器详情 Drawer·日志 Card | 与 admin 一致（日志属查看类） |
| containerLogsFollow | WS | /docker/container/logs-follow | docker·容器详情 Drawer·跟随开关 | 与 admin 一致（Cookie 握手 + Origin；查看类流，ADR-018 可看） |
| containerStats | GET | /docker/container/stats | docker·容器详情 Drawer·资源占用 Card | 与 admin 一致 |
| imageList | GET | /docker/image/list | docker·Tab 镜像 | 与 admin 一致 |
| volumeList | GET | /docker/volume/list | docker·Tab 卷 | 与 admin 一致 |
| networkList | GET | /docker/network/list | docker·Tab 网络 | 与 admin 一致 |
| composeList | GET | /docker/compose/list | docker·Tab Compose | 与 admin 一致（含 locatable 预警呈现——查看内容） |
| composeLogs | GET | /docker/compose/logs | docker·Compose 日志 Drawer | 与 admin 一致（含 locatable=false 的 DK_015 降级提示视角） |
| composeLogsFollow | WS | /docker/compose/logs-follow | docker·Compose 日志 Drawer·跟随开关 | 与 admin 一致 |
| appList（v1.2 补登） | GET | /docker/app/list | docker·「应用」页签 | 与 admin 一致（应用清单与状态可看，ADR-018 全可看） |
| appLogs（v1.2 补登） | GET | /docker/app/logs | docker·「应用」页签·日志 Drawer | 与 admin 一致（日志属查看类，ADR-018 可看） |

**负空间声明**（api 3.3 权限矩阵 ✗ 项逐项对应：v1.0 13 项 + v1.1 4 项 + v1.2 5 项 + v1.3 2 项 + **v1.4 1 项（imageBuild）** = **25 项**，即 api-docker-mgmt.md v1.4 的全部 admin 专属端点；逐行列于下表，其中 v1.1 / v1.2 / v1.3 各行为 2026-11-30 补登入表，文字说明见第 2a / 2b / 2c 节）：

| admin Action（readonly 不注册） | api 权限矩阵 ✗ 项 | 负空间落法 |
|--------------------------------|------------------|-----------|
| containerStart | POST /docker/container/start = ✗ | 容器表操作列**整列不渲染**（六按钮与 supportedActions 渲染逻辑整体不存在；fixed:right 列消失，其余列定义不变） |
| containerStop | POST /docker/container/stop = ✗ | 同上（整列不渲染） |
| containerRestart | POST /docker/container/restart = ✗ | 同上 |
| containerPause | POST /docker/container/pause = ✗ | 同上 |
| containerUnpause | POST /docker/container/unpause = ✗ | 同上 |
| containerDelete | POST /docker/container/delete = ✗ | 同上（删除 Popconfirm 加强文案相应不可达） |
| imagePull | POST /docker/image/pull = ✗ | Tab 镜像工具栏**「拉取镜像」按钮不渲染**（非禁用置灰——不渲染使无入口可探）；拉取 Dialog 相应不可达 |
| imageBuild（v1.4） | POST /docker/image/build = ✗ | Tab 镜像工具栏**「构建镜像」按钮不渲染**；5.10 构建镜像 Dialog 不可达（v0.8.0 已发布能力，仅 admin） |
| imageDelete | POST /docker/image/delete = ✗ | 镜像表操作列**整列不渲染** |
| volumeDelete | POST /docker/volume/delete = ✗ | 卷表操作列**整列不渲染**（数据销毁确认相应不存在） |
| networkDelete | POST /docker/network/delete = ✗ | 网络表操作列**整列不渲染** |
| composeUp | POST /docker/compose/up = ✗ | Compose 表操作列**整列不渲染**（up/down/restart 与其 Popconfirm 整体不存在；「日志」入口保留——经项目名 link 打开 Drawer 承载，link 列非操作列） |
| composeDown | POST /docker/compose/down = ✗ | 同上 |
| composeRestart | POST /docker/compose/restart = ✗ | 同上 |
| containerCreate（v1.1，2026-11-30 补登入表） | POST /docker/container/create = ✗ | 容器 Tab 工具栏**无「创建容器」按钮**；创建容器弹窗不可达（文字说明见第 2a 节） |
| volumeCreate（v1.1，同上） | POST /docker/volume/create = ✗ | 卷 Tab 工具栏**无「创建卷」按钮** |
| networkCreate（v1.1，同上） | POST /docker/network/create = ✗ | 网络 Tab 工具栏**无「创建网络」按钮** |
| composeCreate（v1.1，同上） | POST /docker/compose/create = ✗ | Compose Tab 工具栏**无「新建项目」按钮** |
| appCreate（v1.2 补登） | POST /docker/app/create = ✗ | 「应用」页签工具栏**「创建应用」按钮不渲染**；创建应用弹窗不可达 |
| appService（v1.2 补登） | POST /docker/app/service = ✗ | 应用列表操作列**整列不渲染**（启动 / 停止 / 重启入口不存在；「日志」入口保留——经应用名 link 打开 Drawer，link 列非操作列） |
| appDelete（v1.2 补登） | POST /docker/app/delete = ✗ | 同上（删除入口不存在，强确认弹窗不可达） |
| appSite（v1.2 补登） | POST /docker/app/site = ✗ | 同上（建站入口不存在） |
| composeDelete（v1.2 补登） | POST /docker/compose/delete = ✗ | Compose 页签无「删除项目」入口（其余 Compose 行为同上三行） |
| containerTerminalCheck（v1.3，2026-11-30 补登入表） | GET /docker/container/terminal-check = ✗ | 容器行无「终端」按钮（随操作列整列不渲染）；页面不发起容器内终端预检（文字说明见第 2c 节） |
| containerTerminalConnect（v1.3，同上） | WS /docker/container/terminal-connect = ✗ | 容器终端窗口不可达；页面不发起容器内终端连接 |

> 越界兜底：即使伪造请求，全局中间件 RequirePerm（权限键见 3.3）拦截返回 AUTH_008（api 3.3「接口层不自建权限分支」）；本 PageSpec 层面以不渲染保证无入口。页头状态/筛选/刷新/Tab 懒加载/Drawer 观测（stats+日志+跟随）/locatable 预警等 readonly 全部保留（只读能力对齐 ADR-018「全可看」——状态列、Compose 归属列、日志与快照为查看内容，保留呈现）。

## 第 3 节 字典 Key 清单

与 admin 文档第 3 节完全一致（同一 enums.ts 常量源）：container_status / docker_daemon_state / compose_action（+panel_role 复用）；颜色方案同源（running=green/paused=orange/stopped=gray；过渡态透传 blue；available=green/unavailable=orange；locatable 失败=red）。

## 第 4 节 列表页（/docker，只读视角）

与 admin 文档第 4 节逐字一致，仅以下差异：

| 项 | admin | readonly |
|----|-------|----------|
| Tab 1 容器工具条（4.1） | 状态/Compose 筛选 + 刷新 | **完全一致**（筛选为查看能力，ADR-018 全可看；本 Tab 无 admin 写入口） |
| Tab 1 操作列（4.2） | supportedActions 渲染六按钮 + 在途互斥；运行中容器另有「终端」入口（v1.3） | **整列不渲染**（负空间，第 2 节——含「终端」入口）；过渡态行「执行中」灰字提示保留（查看内容） |
| Tab 2 Compose（4.3） | up/down/restart/日志操作列 + locatable 驱动 | **操作列整列不渲染**（负空间）；项目名 link→日志 Drawer 保留（查看类）；locatable 红色预警 Tag 保留（readonly 亦需知悉定位失败实况，处置线索为「联系管理员或经服务器本地操作」文案，不虚构 readonly 操作路径） |
| Tab 3 镜像（4.4） | 拉取按钮 + **构建镜像按钮（v1.4）** + 删除操作列 | 工具栏**无「拉取镜像」「构建镜像」按钮** + 操作列**整列不渲染**（负空间） |
| Tab 4 卷（4.5）/ Tab 5 网络（4.6） | 创建按钮 + 删除操作列 | 工具栏**无「创建卷」「创建网络」按钮**（v1.1）+ 操作列**整列不渲染**（负空间） |
| Tab 1 容器（4.1）/ Tab 2 Compose（4.3） | 创建按钮（v1.1） | 工具栏**无「创建容器」「新建项目」按钮**（负空间，第 2a 节） |
| 页头（4.0） | 状态 Card + 刷新 | **完全一致**（含引导态与不可用 detail——readonly 亦需知道「未装/不可达」实况） |
| 容器详情 Drawer（5.1）/ Compose 日志 Drawer（5.2） | stats + 日志 + 跟随 | **完全一致**（全部为查看类；WS 跟随对 readonly 开放，ADR-018 日志可看） |
| 「应用」页签（v1.2 起，位于「容器」之后；2026-12-01 Gate 1 订正补行 I-05） | 应用清单 + 创建应用 / 启停重启 / 日志 / 建站 / 删除操作列 | 应用清单与应用日志**可看**（appList / appLogs 两读 Action，第 2b 节）；工具栏无「创建应用」按钮、操作列**整列不渲染**（负空间，第 2b 节） |

空态/加载态/骨架/引导态与 admin 一致。

## 第 5 节 表单页

无表单页（同 admin 第 5 节：拉取镜像 Dialog、**v1.4 构建镜像 Dialog** 均为 admin 专属——readonly 无入口即无表单形态；筛选为查询条件非表单；各删除确认随操作列负空间不存在）。**v1.3：容器终端窗口（admin 第 5.9 节）为 admin 专属——readonly 无「终端」入口，窗口不可达。**

## 第 6 节 详情页

无独立详情路由页（同 admin 第 6 节：观测 Drawer 对 readonly 同样可见——stats/logs/logs-follow 均为查看类接口）。

## 第 7 节 路由定义

| 路由 | meta | 与 admin 差异 |
|------|------|--------------|
| /docker | `{requiresAuth:true}` | 同路由同页面组件（组件内部按角色渲染子集视图）；无独立 readonly 路由 |
| 框架菜单 | — | menuList 下发的容器管理菜单项对 admin/readonly 均可见（服务端按 ADR-018「全可看」下发） |

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | readonly Action 与 api 只读接口一致、无虚构接口 | ✅ **v1.4：13 读 Action（11 GET + 2 WS）**= api 3.3 readonly ✓ 项全集（**13 ✓ + 25 ✗ = 38 接口全集**；v1.0 基线 11 Action；v1.3 起 13 读 Action，见第 10 / 12 行） |
| 2 | 负空间检查：api 3.3 权限矩阵 ✗ 项逐项对应 | ✅ **v1.4：25/25**（13 ✓ + 25 ✗ = 38；v1.0 基线 13/13；见第 12 行——容器六写→操作列整列不渲染；pull→无拉取按钮；镜像/卷/网络/Compose 删除与 up/down/restart→各操作列整列不渲染，第 2 节表） |
| 3 | 子集视角与 admin 公共定义单一事实源（无字段差异、无查询差异、观测 Drawer 全等） | ✅ 第 4 节引用声明 |
| 4 | S8 字典同源 enums.ts（三枚举取值逐字一致） | ✅ 第 3 节 |
| 5 | AUTH_008 边界拒绝文案与全局拦截器一致（正常 UI 不可达） | ✅ 第 1 节 |
| 6 | ADR-018 三禁落法：禁变更=**25 个管理员专属端点负空间（23 写接口〔v1.4 +image/build〕+ 容器内终端预检与通道 2 个）**；禁终端=本模块无主机终端类功能，容器内终端为 Web 终端类能力、**v1.3 已纳入且对本角色不可达**（无入口、越界被拒绝、无占位——第 2c 节）；禁上传下载=本模块无上传下载接口（拉取为 daemon 侧动作非面板上传）。**2026-11-30 订正**：本行原写「禁变更=13 写接口」「容器内终端二期 OUT」，前者为 v1.0 基数、后者与 v1.3（容器内终端已纳入）矛盾 | ✅ 第 2 / 2c 节 |
| 7 | 引导态与 locatable 预警对 readonly 同呈现（无角色差异；处置线索文案不虚构 readonly 操作路径） | ✅ 第 4 节（api DK_002/D-01/D-06/I-01） |
| 8 | WS 跟随对 readonly 开放（日志属查看类，ADR-018）；end 帧分级提示同 admin | ✅ 第 2/4 节（api 3.3 WS admin+readonly） |
| 9 | v1.3：负空间 +2——容器内终端预检与通道两端点不可达；容器行「终端」入口随操作列整列不渲染 | ✅ 第 2c 节 / 第 4 节（api 3.3 新增 2 个 ✗ 项） |
| 10 | v1.3：readonly Action 清单无变化（11 读 + 2 读〔应用〕= 13 Action），未因新增能力增加任何可调用接口 | ✅ 第 2 节（容器内终端为 admin 专属） |
| 11 | v1.3：ADR-018「禁终端」在容器侧落法——无入口、不可达、越界被拒绝；页面无相关提示或占位 | ✅ 第 2c 节 |
| 12 | v1.3 补登（2026-11-30）：appList / appLogs 补入第 2 节表后，readonly 13 读 Action（11 GET + 2 WS）= api-docker-mgmt.md **v1.4** 的 admin+readonly 端点全集，无写路径、无虚构；**v1.4：负空间 25/25（v1.0 13 + v1.1 4 + v1.2 5 + v1.3 2 + v1.4 1）**= api 的 admin 专属端点（**23 POST** + 预检 GET + 终端 WS）；v1.3 小节由「2b」改号为「2c」 | ✅ 第 2 / 2a / 2b / 2c 节（S7 复跑通过） |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.4 | 2026-12-21 | 文档同步（负空间扩展） | B5 文档同步随 api v1.4 / admin v1.4（镜像本机构建）：①负空间 24→25（+imageBuild：镜像 Tab 工具栏「构建镜像」按钮不渲染、5.10 Dialog 不可达）；②4.2 差异表 Tab 3 镜像行同步；③Action 13 不变、字典/路由零变化 |
| v1.4（Gate 1 订正，不升版本；B5 文档同步） | 2026-12-21 | content_changed | **Gate 1 订正（05-reports/gate1-v081-B5-2026-12-20.md，用户裁定 2026-12-21）**：**W-06**——第 8 节行 1 改「13 读 Action = ✓ 全集（13 ✓ + 25 ✗ = 38）」、行 2 改 25/25、行 6 改 25 个管理员专属端点（23 写接口 + 终端 2）、行 12 改负空间 25/25 与 23 POST；边界依据 24→25 个 ✗ 项（+v1.4 1）；**W-08**——第 2 节越界兜底现况描述旧守卫名 RoleRequired → RequirePerm（权限键见 3.3）；唯一数据源指针 v1.3→v1.4；头部最后更新同步；Action / 字典 / 路由零变更 | 第 2 节 / 第 8 节 / 边界依据 / 9 节 / 头部 |
| v1.0 | 2026-11-14 | initial | 首次生成：只读视角为 admin 子集（11 Action=9 GET+2 WS、同页面、五 Tab 操作列整列不渲染 + 无拉取按钮）；api 3.3 权限矩阵 13 个 ✗ 项逐项负空间对应；引导态/locatable 预警/观测 Drawer（含 WS 跟随）同 admin 全等；公共页定义单一事实源 = admin 文档 |
| v1.1 | 2026-11-23 | increment | 创建类四 Action 负空间补充登记（2a 节既有声明落进 4.x 逐 Tab 表）：Tab 1/2 工具栏无「创建容器」「新建项目」按钮、Tab 4/5 无「创建卷」「创建网络」按钮——与 admin v1.1 四创建入口逐项对应 |
| v1.2 | 2026-11-23 | 增量 | 宝塔式重组 D4（ADR-033）：「应用」页签对只读用户可看（应用清单、应用日志，2 读 Action）；负空间 +7（创建应用、应用操作列五项、Compose 删除项目）；Compose 列表可见「未运行」项目 |
| v1.3 | 2026-11-30 | 增量 | v0.7 迭代 C7 D4（PRD v1.3 / api v1.3 / D1 三文档 v1.3 级联）：容器内终端对本角色不可达——负空间 +2（containerTerminalCheck / containerTerminalConnect 两端点；容器行「终端」入口随操作列整列不渲染、容器终端窗口不可达）；readonly Action 清单无变化（13 读 Action）；全局一致性自查 +3；**同日收尾补登（不升版本）**：v1.2 的 2 读 Action（appList / appLogs）与 5 项负空间补入第 2 节两张表〔第 2b 节〕，v1.3 小节改号为第 2c 节，S7 复跑 13 读 Action / 24 负空间与 api 双向一致；**同日二次收尾（不升版本）**：第 8 节检查 6「容器内终端二期 OUT」与设计矛盾，订正为 v1.3 已纳入、对本角色不可达；头部与检查 2 / 6 的负空间基数由 v1.0 的 13 标注为现值 24；**同日三次收尾（不升版本）**：与 admin 文档同步容器暂停口径（暂停期间终端暂时无响应、恢复后可继续使用，不作为断开情形），本角色不可达、Action 清单无变化（第 2c 节登记）；**2026-12-01 Gate 1 订正（不升版本）**：头部公共页定义与 §1 的「五 Tab」「五类清单」改为六页签 / 含应用清单（W-07）；第 4 节差异表补「应用」页签行——可看 appList / appLogs、无创建按钮、操作列整列不渲染（I-05） |

> FX 清单执行方式同 admin 文档第 9 节注记（清单文件未随 payload 发布，按 9 节结构落实 + 第 8 节自查；全量留待 Gate 1）。

## 增量 v1.2（2026-11-23）：宝塔式重组 D4

- **「应用」页签**：应用清单与状态可看；项目名可打开应用日志 Drawer（观测类，2 读 Action：appList / appLogs）。
- **负空间（+7）**：工具栏无「创建应用」按钮；应用操作列（启动 / 停止 / 重启 / 建站 / 删除）整列不渲染；Compose 页签无「删除项目」。
- **Compose 页签**：列表可见「未运行」项目（落盘存在但无容器）。

## 增量 v1.3（2026-11-30）：v0.7 迭代 C7 D4——容器内终端（负空间）

> 依据 d0-clarification-v0.7-iteration-2026-11-30.md §1.3 C7 与 api-docker-mgmt.md v1.3。本节是权威增量；第 1 / 2 / 2c / 4 / 5 / 8 / 9 节已同步（2026-11-30 收尾：v1.3 小节由「2b」改号为「2c」，v1.2 补登占「2b」，按版本顺序排列；同日二次收尾：第 8 节检查 6「容器内终端二期 OUT」订正为与 v1.3 一致——已纳入、对本角色不可达；同日三次收尾：与 admin 文档同步容器暂停口径，第 2c 节登记该呈现对本角色不可达）。

- **对本角色不可达**：容器内终端是 Web 终端类能力，仅管理员可用（ADR-018「禁 Web 终端」在容器侧的同判）。只读用户打开容器页时：
  - 运行中的容器行**不出现「终端」按钮**（操作列整列不渲染，入口随列一并不存在，不设禁用占位）；
  - 容器终端窗口不可达；页面不发起容器内终端的预检或连接；
  - 页面无任何与容器内终端相关的提示、说明或占位。
- **负空间（+2）**：containerTerminalCheck（GET /docker/container/terminal-check）、containerTerminalConnect（WS /docker/container/terminal-connect）——对应 api 3.3 权限矩阵新增的 2 个 ✗ 项；越界请求由全局边界管控拒绝。
- **可看内容无变化**：容器清单、日志、资源占用等照旧；终端会话的上限提示（并发 5 等）只对管理员呈现，只读页面不出现。
