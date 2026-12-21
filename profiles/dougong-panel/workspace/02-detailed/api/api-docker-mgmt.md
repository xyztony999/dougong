# 斗拱面板 容器管理（docker-mgmt）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v1.4 |
| 状态 | 稳定 |
| 最后更新 | 2026-12-21（**Gate 2 订正，不升版本**：W-09——6.1 v1.4 行第⑤项标题「⑤待复核」按正文订正为「⑤已登记」（`image_built` 审计码已登记 api-account-auth.md §3.4 字典，前端 AUDIT_ACTION_TEXT 已同步）；接口 / 错误码 / 枚举 / DDL 零变更；6.1 +Gate 2 订正行）；2026-12-21（**v1.4 B5 文档同步**：补登 v0.8.0 已发布能力 POST /docker/image/build（本机按目录 Dockerfile 构建镜像、返回构建日志、不推送仓库；上限 600s / 日志尾部 20 万字符；审计 image_built）；文档口径端点 37→38（GET 12 / POST 23 / WS 3）；+D-24；3.3 补登权限键映射 docker.view / docker.manage / terminal.use；4.2.4/5.1/6.1 同步；B5 裁定确认 compose pull 不新增对外 HTTP 动作）；2026-12-21（**Gate 1 订正注记，不升版本（B3 I-05）**：消费方注记——site-mgmt `sitesvc.CreateSite` 新增可选 `webServer` 字段（缺省 nginx），本模块应用建站未传该字段、消费方零改动（增量 v1.2 B 请求与响应 +接口说明注记；6.1 +订正行））；2026-11-30（v1.3 v0.7 迭代 C7 D3：+2 端点（GET /docker/container/terminal-check 预检、WS /docker/container/terminal-connect 容器内终端通道，均 admin）；DK_033~034；跨模块消费终端模块会话治理（被调用契约登记为跨模块待同步——**同日已登记于 api-terminal.md v1.3**）；零 DDL / 零迁移 / 零新配置键；**同日收尾订正（不升版本）**：文档头「接口规约」改为 go-vue3 现状口径、设计决策表重复编号 D-09/D-10/D-11 加区分说明（不重排）、v1.1 游离记录并回 6.1 表并订正端点计数 24→28、v1.2 端点计数订正 28→35；增量 v1.3 E 节「设计决策（增补）」标注为摘录〔权威定义见 1.3 表；v1.2 E 节 D-13~D-17 不在 1.3 表中，仍为唯一权威定义〕；**同日二次收尾（不升版本；批4 在 api-terminal.md v1.3 登记托管会话后的同步）**：①ready 帧样例补全 limits 的 idleWarnSeconds / pasteConfirm 与服务端 idle_warning 帧（终端模块 v1.2 帧协议对托管会话逐项适用，api-terminal.md v1.3 I-09）；②容器内交互通道按主会话裁定改写为「ExecHandle → 终端模块 PtyHandle 形态」的适配语义（4.4.5：ExecPty 适配器、Kill / Wait 语义、容器停止 / 删除 / 暂停时 Wait 的返回、Kill 幂等），删除「ExecHandle 满足 PtyHandle 形态」的不实表述；③被调用契约登记状态改为「已登记（api-terminal.md v1.3 §4.1.4 / D-12）」；④预检请求与终端通道握手请求计入 panel-core 全局访问频次（api-panel-core.md v3.2 D-P24），握手超限被拒 HTTP 429；⑤容器暂停口径按主会话裁定定为「暂停期间终端暂时无响应、恢复后可继续使用，空闲时限与硬时限照常计算」，不作为断开情形，target_gone 触发情形收窄为容器被停止或删除（文末增量 v1.3 节 F 第 7 条）；**同日三次收尾（不升版本）**：D-22 / 3.4 / 4.4.4 的临时注记改为上述正式口径，4.4.5 Wait 语义补注暂停与会话清理的关系；**同日四次收尾（不升版本；批4 复核后）**：D-22 补重启区分——容器仍在运行时比对启动时间（StartedAt）与会话建立时间，启动时间晚于会话建立即判为承载对象被重启 → target_gone，相等或取不到时从严 target_gone；target_gone 不细分取值，细分文案由前端按清单实况给出（3.4 / 4.4.4 / 4.4.5 / 文末增量 v1.3 节 E·F）；**同日五次收尾（不升版本；聚合同步后一致性扫描）**：3.3 接口权限矩阵与 5.1 对外服务清单补齐 v1.1 的 4 个创建类端点与 v1.2 的 7 个端点（矩阵 26 → 37，与接口表、PageSpec 管理员 37 Action 一致）；3.1 路径格式 / HTTP 方法两行的资源集与计数同步订正；枚举增补值已入池，「待入池」表述更新；M1~M5 复跑全部通过；**2026-12-01 Gate 1 订正（不升版本）**：版本指针 api-terminal v1.3→v1.5、api-panel-core v3.0→v3.2（W-04）；增量 F.6 三项改「已由 api-terminal.md v1.4 同步」（W-04）；1.4 补「面板应用」行与 v1.1~v1.3 端点、无聚合根判定句注记「容器创建不在面板动作集」已失效（W-06）；compose/create 详情的归属标签注入改为 D-15 口径（W-06）；握手状态映射点名 TERM_001 / TERM_006 / DK_033 / DK_034（I-03）；meta.Target 措辞以代码块外注记澄清、代码块保持与 api-terminal.md 逐字一致（I-04）；**2026-12-21 Gate 1 订正（不升版本，B5 文档同步）**：W-08 现况描述旧守卫名 RoleRequired → RequirePerm（权限键见 3.3）；W-06 3.3 权限键映射读组路径段笔误订正为 `GET /docker/*`；W-02 `image_built` 已登记 api-account-auth.md §3.4 字典（前端 AUDIT_ACTION_TEXT 已同步）；W-07 输入指针补 prd-docker-mgmt.md v1.4） |
| 输入 | prd-docker-mgmt.md v1.0（完备性检查通过：G 5/5、T 适用 6/6、N 4/4）、domain-model.md v1.13（docker-mgmt 域：5 实体 container/image/volume/network/compose_project，无聚合根）、d0-clarification-docker-mgmt.md、D1 三文档（BA/AA/FL v1.0，BA 附录B 状态映射与动作矩阵）；**v1.3 追加**：prd-docker-mgmt.md v1.3（FR-25/FR-26；待对齐-9）、BA/AA/FL v1.3（S-63 容器内终端；BA 附录B.2 终端行）、d0-clarification-v0.7-iteration-2026-11-30.md（C7）、api-terminal.md v1.1 → v1.3 → **v1.5**（v1.3 登记：托管会话 D-12、被调用契约 TerminalSessionHost §4.1.4、不变量 I-09、枚举增补值 container_exec / target_gone；v1.4 起同步：ExecPty 适配口径与「被调用方约定」七条；**2026-12-01 Gate 1 订正**：指针由 v1.3 升至现版 v1.5——只读取证，本批次不修改该文档）、api-panel-core.md v3.0 → **v3.2**（D-P24 访问频次管控——引用，本模块不定义限流码；D-P24 内容在 v3.2 未变，D-P25 可信代理键已迁出 ratelimit 命名空间，与本模块无涉）；**v1.4 追加**：prd-docker-mgmt.md v1.4（FR-27 镜像本机构建） |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3；**2026-11-30 订正**——本格原写「无激活技术栈（ACTIVE_STACKS 为空）——按通用 REST/JSON 契约设计」，与 profile 已激活 go-vue3 的现状不符）；认证=HttpOnly Cookie 会话 + CSRF token（R-02，复用 account-auth）；鉴权=RBAC 两角色边界矩阵（ADR-018）；外部命令一律字面量参数数组（R-08）；**包络字段沿全项目既有契约 `message`（栈规约 §1 `msg` 的项目级统一偏差，沿 api-env-mgmt.md 等模块先例）；路径沿项目三段式 `/domain/resource/action`（G1-08，栈规约 §3 REST 形态的项目级裁剪）；清单响应沿项目 `{items, total}` 先例（栈规约 `records` 的项目级统一偏差；本模块清单不分页，D-02）**；**零持久化**（kb 拍板：无表、无 DDL、无 SQL；容器/镜像/卷/网络经官方 Go SDK、Compose 经 `docker compose` CLI 参数数组，R-08/ADR-013）；**v1.3**：容器内终端复用终端模块 WS 帧协议（JSON 文本帧 + data Base64）与会话治理（ADR-023 标准档），容器内执行一律经 Docker exec API 且命令为编译期字面量参数数组（R-08，无任意命令执行面） |

## 1. 模块设计概述

### 1.1 业务背景及目标

容器管理是斗拱面板 M9 里程碑（idea.md §4.1；§6 验收章节标 M6）的容器运维模块，也是「接管存量环境」哲学（R-12/R-15）在容器维度的承载：连接本机既有 Docker daemon（`/var/run/docker.sock`，官方 Go SDK），已有容器、镜像、卷、网络与 Compose 项目自动纳入管理——接管而非重装，未安装 Docker 时以安装引导页呈现而非报错；容器生命周期操作受 ADR-025 状态映射与动作矩阵约束（BA 附录B 唯一口径），Compose 经容器 label 自动识别项目并以 `docker compose` CLI 参数数组方式操作（R-13/ADR-013，定位失败时容器级操作兜底）；与应用商店路线明确切割（R-12 不做一键部署）。只读用户同等查看全部清单与日志（ADR-018「全可看」，日志属查看类）。服务对象：单机自托管的管理员（admin）与只读用户（readonly）。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | daemon 接管结论查询（状态/版本/不可用细节）、容器清单（含 Compose 归属与权威动作面）/日志（尾部+跟随）/资源占用快照、容器六动作（启停/重启/暂停恢复/删除）、镜像清单/拉取/删除、**v1.4 补登：镜像本机构建（POST /docker/image/build）**、卷与网络的清单/删除、Compose 项目清单（label 聚合）/up/down/restart/项目日志（尾部+跟随）；**v1.3：容器内终端的打开前预检（运行态 / 并发 / shell 探测）与交互式终端通道（仅管理员）** |
| 本模块不做（接口边界） | ① 应用商店/一键部署——不做（R-12；**2026-12-19 修订：一键部署应用目录归 app-mgmt（/deploy），本模块仍不做**）；② ~~容器内终端——二期（terminal 域被依赖预期，PRD OUT-2）~~ **v1.3 已纳入**（S-63）——仍不做：非运行态容器的终端、容器内切换用户、独立的任意命令执行接口（请求参数仅 containerId）、终端内容留存与回放、同一容器多标签与上传下载；③ ~~镜像构建/Dockerfile/Registry 私仓管理——不做（OUT-3/4）~~ **v1.4 部分翻转（v0.8.0 已发布）**：本机按目录 Dockerfile 构建镜像已纳入（POST /docker/image/build，D-24，不推送到仓库）；仍不做——Registry/私有仓库管理（OUT-4）、推送、BuildKit 多阶段可视化与构建缓存管理、构建任务队列/历史留存；④ Swarm/K8s、跨主机、远程 daemon 接入——不做（OUT-5/6）；⑤ 容器/镜像/卷/网络创建类动作——不做（OUT-7，经 Compose up 或面板外 docker CLI 达成，清单如实呈现）；⑥ 容器级历史指标——归 monitoring（OUT-8）；⑦ Docker 安装执行——不做（引导页仅检测与指引，OUT-9）；⑧ 日志持久化/轮转/历史检索——不做（daemon 实况流，OUT-10）；⑨ 认证/鉴权/审计本体——复用 account-auth 中间件与 AuditService.Record（仅声明依赖）；⑩ 模块页面外壳——归 panel-core；⑪ 会话治理本体（会话注册表 / 时限判定 / 统一清理 / 帧泵）——归 terminal 域（本模块经 OHS 消费，v1.3） |
| 与存储的关系 | **零持久化**：无表、无 DDL、无 SQL（kb 拍板；domain-model.md 存储映射说明「docker-mgmt→无表」）；五类对象均为 daemon/label 实况投影 |

### 1.3 设计决策

> **编号重复说明（2026-11-30 补注）**：下表 D-09 / D-10 / D-11 各有两行——先出现的一组为 **v1.1 创建类增量新增**（容器创建 / 卷·网络创建 / Compose 项目创建），后出现的一组为 **v1.0 初始生成**（操作与审计非同事务 / 零持久化与混合模式 / 资源寻址标识）。经检索，两组编号在本文档之外均有引用（前者：INDEX、api-app-mgmt.md、宝塔重组设计、gate1/gate2-docker-create 报告、本模块 PageSpec；后者：INDEX、domain-model.md、宝塔重组设计、gate1-docker-mgmt 报告、backend/tasks.md），**故不重排编号**，引用时以决策名称限定（如「D-10〔零持久化〕」「D-09〔容器创建〕」）。v1.2 增量决策 D-13~D-17 见文末「增量 v1.2」节 E；v1.3 增量决策自 D-18 起编号。

| # | 决策 | 理由 |
|---|------|------|
| D-01 | daemon 探测=**每次 GET /docker/daemon/status 即时探测**（无缓存层、按需拉取，monitoring D-01 / service-mgmt D-03 / firewall D-01 同口径）；响应 `{state: docker_daemon_state, version, detail?}`——available 时 version 伴随呈现、无 detail；unavailable 时 detail 为探测结论细节透传（`not_installed` / `socket_unreachable`，透传属性非枚举），支撑「未装引导」与「运行中不可达」的呈现区分；业务面（清单/操作）调用时服务端前置复核，unavailable → DK_002（**不返回空清单**——未装≠无容器，I-01） | 探测为轻量本机判定，按需拉取即最新结论；细节透传避免为二值区分扩枚举（docker_daemon_state 保持 D2 定稿二值）。**关闭 prd 待对齐-8** |
| D-02 | 容器清单**全量返回不分页** + 服务端筛选（`state?` 多值逗号分隔 container_status、`composeProject?` 等值）+ 排序（名称字典序）；每容器携带 **supportedActions 服务端权威动作面**（按当前映射态 × BA 附录B.2 矩阵计算：start/stop/restart/pause/unpause/delete 六动作子集，过渡态为空数组），前端操作入口照此渲染、不自行推断（firewall D-01 supportedActions 同构）；composeProject 字段=容器 label 透传（无项目为 null） | 单机容器数量级为数十~百条（PRD N1 量级锁定），全量返回免分页往返；动作面判定属状态映射事实，收归服务端权威（R-14 精神）。**关闭 prd 待对齐-1（含字段集与分页复核）** |
| D-03 | 日志双通道：**尾部读取=GET /docker/{container,compose}/logs**（JSON 行数组，`tail` 参数缺省 500、取值域 1-2000，D1 口径-3 参数化）；**实时跟随=WS /docker/{container,compose}/logs-follow**（`?containerId`/`?project`+`tail` 握手参数；terminal WS 先例：Cookie 会话握手鉴权 + Origin 同源校验；服务端帧两类 `{"type":"log","line"}` 与 `{"type":"end","reason"}`，end 后服务端关闭；reason ∈ container_removed / container_stopped / project_gone / locate_failed / daemon_lost——业务常量非枚举池条目，不入审计）；客户端无上行帧，断开即取消订阅 | 尾部为一次性低量读取走 REST；跟随为长连接流走 WS（terminal D-09 同判：WS 握手复用面板会话、Origin 防跨站）；两通道同源 daemon 日志流。**关闭 prd 待对齐-2** |
| D-04 | 动作-状态校验=**服务端矩阵守卫**：六个生命周期端点按 BA 附录B.2 唯一口径校验（start←stopped；stop/restart←running\|paused；pause←running；unpause←paused；delete←stopped），不匹配 → DK_004，data=`{currentState, action, allowedActions}`（allowedActions 即该容器权威动作面，与 D-02 同源计算）；**delete 请求无 force 类参数**（MVP 无强制删除，I-04/I-05） | 前端入口禁用可绕过、服务端不可（防直调）；矩阵为 ADR-025/BA 附录B 拍板口径，服务端唯一实现点。**关闭 prd 待对齐-3** |
| D-05 | 镜像拉取=**同步 POST**：daemon pull 阻塞至完成/失败（超时 600s 编译期常量），成功返回 `{imageId, ref}`，失败 DK_013（data.reason 透传 daemon 错误：tag 不存在/网络不通/仓库限流等）；MVP 不做进度流（D4 以前端 pending 态呈现；进度流二期） | 单机面板拉取为低频操作，同步终态最简可靠；进度流引入长连接复杂度不值当（PRD N1 未锁定项落定）。**关闭 prd 待对齐-4** |
| D-06 | Compose 操作=**动词端点** POST /docker/compose/{up,down,restart}（service-mgmt 动作段风格）+ GET /docker/compose/logs；CLI 组装=`docker compose --project-name <p> --project-directory <dir> -f <file> <verb>`（label 取 `com.docker.compose.project` / `.working_dir` / `.config_files` 三键，R-13；全部参数数组执行，R-08/ADR-013）；超时 300s；**同项目并发互斥**=进程内 per-project 串行执行，进行中再提交 → DK_018（data.busy=true）；compose/list 响应每项目携带 `locatable: bool`（服务端定位判定：工作目录存在且配置文件可读），false 时操作/日志端点 → DK_015 | 动词端点与生命周期六动作风格一致；compose_action 枚举为操作集权威口径（审计 detail 与 D4 动作渲染），承载形态为路径动作段与 logs 端点（枚举池行依据已补注）；locatable 前置判定避免操作时才发现定位失败。**关闭 prd 待对齐-5** |
| D-07 | 资源占用快照=**单次 stats 读取**：CPU%（daemon stats 计算值）+ 内存 usage/limit/percent 一次快照返回（无短窗 stream、无历史）；快照为读取时派生值（响应即消亡，domain-model 过程数据 P2） | 排障场景单次快照足够（PRD FR-05）；历史趋势归 monitoring（OUT-8）。**关闭 prd 待对齐-6** |
| D-08 | daemon 拒绝原因映射（R-14 之外的错误归一）：SDK/daemon 错误按语义归类——`not found` → 各资源 DK_00x_NOT_FOUND；`conflict/in use`（镜像被引用/卷被挂载/网络被接入）→ DK_006/008/010；预定义网络删除 → DK_011；其余 → DK_017（data.reason 原 stderr 透传，不虚构）；Compose CLI 失败 → DK_016（data.reason 透传） | daemon 拒绝为删除约束最终权威（D1 口径-4）；语义归类支撑前端精准提示，原文透传保真。**关闭 prd 待对齐-7** |
| D-09 | 〔**v1.1 增量行·容器创建**——与下方 v1.0 原始行 D-09「操作与审计非同事务」编号重复，不重排，引用时以名称限定〕容器创建=**同步 POST /docker/container/create**：服务端逐项校验（容器名白名单 ^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,127}$ /端口映射 host:container 格式与范围/环境变量 KEY=VALUE/挂载 source:target[:mode]/重启策略四值/网络名存在于清单）→ 镜像本地缺失自动先拉取（复用 pull 通道 600s）→ SDK ContainerCreate+Start → 创建后即读实况返回 `{containerId, name, state}`；端口冲突/名称冲突/网络不存在等 daemon 拒绝如实透传（DK_019~023 语义归类） | docker run 语义一步到位（D0 Q2）；校验服务端权威 R-14；零台账投影不变——创建后经 list 即时可见 |
| D-10 | 〔**v1.1 增量行·卷创建 / 网络创建**——与下方 v1.0 原始行 D-10「零持久化与混合模式」编号重复，不重排，引用时以名称限定〕卷创建/网络创建=**同步 POST**（S-48-03/S-49-03）：卷 `{name, driver?=local}`、网络 `{name, driver?=bridge, subnet?, gateway?}`；重名/非法名称/子网冲突 daemon 拒绝如实透传（DK_024/DK_025 data.reason）；创建后即时进入清单实况并可选为容器创建数据源（表单联动，D0 Q4） | daemon 为最终权威（I-05 同构）；创建后投影刷新 |
| D-11 | 〔**v1.1 增量行·Compose 项目创建**——与下方 v1.0 原始行 D-11「资源寻址标识」编号重复，不重排，引用时以名称限定；归属标签口径自 v1.2 起修订为仅「应用」创建通道注入，见文末「增量 v1.2」节 E D-15〕Compose 项目创建=**同步 POST /docker/compose/create**：req `{projectName, composeYaml, autoUp?=true}`；服务端 YAML 语法校验（失败 DK_026 data.reason 带行号）→ 项目名白名单 ^[a-z0-9][a-z0-9-]{0,63}$（防逃逸+根前缀约束）→ 落盘根 `/opt/dougong-compose/{projectName}/docker-compose.yml`（编译期常量；目录已存在 → DK_027 重名拒绝）→ 原子写 0644 → autoUp 时经 ComposeRunner up -d（复用项目级互斥 DK_018/D-06）→ 响应 `{projectName, workingDir, configFile, started}`；**归属标签预埋（⚠️A22）**：服务端在写入前向 YAML labels 段注入 `dougong.app={projectName}`（app-mgmt 容器化应用消费，全网视图经标签区分归属）；compose 全文不落审计 detail（脱敏 ⚠️A9 同构） | 落盘根常量+白名单双防逃逸；YAML 校验库选型（go-yaml）与互斥复用沿既有；**关闭 prd v1.1 待对齐（校验器/常量）** |
| D-12 | 错误码接力 DK_019~027（容器创建语义 5 + 卷/网络创建 2 + Compose 创建 2），零台账哲学不变（创建对象即时进入实况投影，无新域对象无新状态机）；审计动作常量 +4：container_created/volume_created/network_created/compose_project_created | 编号全序唯一沿既有 DK 段；A-APP 段无交叉 |
| D-09 | 〔**v1.0 原始行·操作与审计非同事务**——与上方 v1.1 增量行 D-09「容器创建」编号重复，不重排，引用时以名称限定〕**操作与审计非同事务**：业务动作在 daemon/CLI 侧（非 SQLite 事务域），动作完成后经 AuditService.Record 独立写入；写入失败重试一次，仍失败记面板运行日志兜底、不影响操作结果返回 | account-auth I-05「同事务」前提是变更落 SQLite；本模块动作不可回滚，强一致不可达成——如实降级并显式声明（firewall D-09 / service-mgmt D-06 同判） |
| D-10 | 〔**v1.0 原始行·零持久化与混合模式**——与上方 v1.1 增量行 D-10「卷创建 / 网络创建」编号重复，不重排，引用时以名称限定；全文「D-10 无表」「沿 D-10」均指本行〕零持久化与混合模式（MIXED）声明：五类对象实际为自管投影（数据源=本机 Docker daemon，无外部同步源，R-09），不设 manage_mode 字段；写侧为 SDK 调用/命令转发非数据 CRUD | kb 拍板不落库；分册 Step 2 默认混合模式，本模块无托管侧（firewall D-10 / service-mgmt D-07 同构） |
| D-11 | 〔**v1.0 原始行·资源寻址标识**——与上方 v1.1 增量行 D-11「Compose 项目创建」编号重复，不重排，引用时以名称限定〕资源寻址标识：`containerId`（daemon 64-hex ID）、`imageId`（daemon ID）、`volumeName`（卷名原生即稳定标识）、`networkId`（daemon ID）、`project`（label 项目名）——均为前端**不透明引用**（来自各 list 响应，原样透传回操作端点，不解析内容仅校验非空） | 与 domain-model 判定一致（标识跨读取稳定可寻址）；不透明引用避免前端拼装/猜测标识形态 |
| D-18 | 容器内终端=**消费终端模块会话治理（跨模块 OHS）**：会话对象、会话注册表（每管理员并发 5——与主机终端**共用同一注册表、合并计数**）、空闲 / 硬时限判定、面板会话失效联动、WS 帧协议（ready / input / resize / output / closed / idle_warning——帧类型集合与主机终端完全相同）、统一断开清理与开合两段审计均由 terminal 域承载；本模块只负责握手前校验（运行态 / 并发预检 / shell 探测）、在容器内建立交互通道、把通道经本模块适配器（ExecPty，4.4.5）适配为终端模块句柄形态（Read / Write / Resize / Kill / Wait）后登记为受治理会话；审计动作码为本模块自有（container_terminal_opened / closed），经终端模块两段审计口径写入 | D0 C7「会话治理沿用终端模块」；避免两套会话治理随迭代漂移；合并计数保证「同一管理员同时打开的终端不超过 5 个」对主机与容器终端**总计**成立。**关闭 prd-docker-mgmt.md 待对齐-9④**；被调用契约 TerminalSessionHost 已登记于 api-terminal.md v1.3（§4.1.4 / D-12 托管会话；与本模块 4.4.5 代码块签名一致） |
| D-19 | shell 探测=**固定顺序 bash → sh，服务端权威，每次打开重新探测**：在容器内以容器默认用户执行一次固定短命令（编译期字面量参数数组，不含任何用户输入——R-08）；首个能被 daemon 创建并启动的候选即所选 shell；两者均启动失败且 daemon 报「可执行文件不存在」类错误 → DK_033；其他通道失败 → DK_034 如实透传。结论不缓存（容器重建 / 更换镜像后可能变化）。**请求参数仅 containerId，不接受用户指定 shell 或命令——无任意命令执行面** | 探测即所求：探测命令本身就是「该 shell 能否在容器内启动」的直接验证，无需解析镜像配置或文件系统；合并计数与无缓存保证结论与实况一致。**关闭 prd 待对齐-9①** |
| D-20 | 预检与连接**分设两个端点**：`GET /docker/container/terminal-check`（普通 HTTP 包络：运行态复核 → 并发预检 → shell 探测，失败原因对用户可见）与 `WS /docker/container/terminal-connect`（握手再做一遍同样的校验后建立会话）。握手侧保留服务端权威再校验，预检与握手之间的竞态由握手兜底 | 浏览器 WebSocket API 读不到握手失败的 HTTP 错误体——现有终端页的握手失败只能得到关闭码 1006，无法呈现「容器内没有可用的命令行程序」「已达并发上限」等原因；预检走 HTTP 包络把这些原因带给前端，握手失败只剩竞态与网络类偶发。**关闭 prd 待对齐-9②** |
| D-21 | 终端入口可用性=**state=running ∧ admin，不入 supportedActions**：supportedActions 保持六动作子集不变（只读用户的清单同样携带该字段，角色相关的能力不在其中表达）；前端「终端」按钮渲染条件=admin ∧ state=running；服务端在预检与握手两处校验运行态，不匹配 → DK_004（data.action=terminal，D-04 同一矩阵守卫口径；BA 附录B.2 终端行） | 保持 list 契约对只读用户不泄露角色相关动作面；复用既有 DK_004 守卫与前端「按权威面提示」的既有反馈路径 |
| D-22 | 断开原因归类（closed 帧 reason）：容器内交互通道**自行结束**时复核容器实况，按顺序判定——① 容器不存在 / 未运行（已停止、重启中）→ `target_gone`；② 容器仍在运行：比对**容器启动时间**（InspectContainer 的 StartedAt）与**会话建立时间**（交互通道建立时刻，AttachShell 成功时由本模块记录，同主机时钟）——启动时间**晚于**会话建立时间 = 容器在会话期间被重启过、原交互通道所在的容器实例已被替换 → `target_gone`（承载对象被重启）；早于 → `self_close`（命令行退出）；**相等或启动时间取不到（空值 / 零值 / 无法解析）→ 从严归入 `target_gone`**；③ 复核本身失败（daemon 不可达）→ `network_error`。`target_gone`（terminal_end_reason **增补值**——api-terminal.md v1.3 已登记，枚举池已增补）不细分取值：停止 / 重启 / 删除同一 reason，closed 帧不变、不新增枚举值，细分文案由前端按重拉后的容器清单实况给出（PageSpec 5.9）；其余原因（idle_timeout / hard_limit / panel_session_invalid / protocol_error）沿终端模块口径，由终端模块按时限 / 面板会话失效 / 协议违规清理时或操作者关闭时给定。**容器被暂停不作为断开情形（2026-11-30 主会话裁定）**：暂停只冻结容器内进程，通道不结束、不触发归因，终端暂时无响应，恢复后可继续使用；会话的空闲时限与硬时限在暂停期间照常计算，到时限或操作者关闭即按对应原因结束（idle_timeout / hard_limit / self_close）；不引入新协议帧、不新增断开原因，界面不额外提示「已暂停」（已知局限，PageSpec 5.9） | 「容器被停掉 / 重启」与「用户敲了 exit」对用户是不同的事实，归为同一原因会误导排障；复核实况是唯一可靠依据。重启后的容器在复核时已在运行，只看运行态会把它误归为「命令行退出」（2026-11-30 批4 复核发现），比对启动时间才能区分——两个时间同出一台主机的时钟，无跨机偏差。启动时间取不到时从严归入 target_gone：把一次普通退出误报为承载对象变化，代价只是多刷新一次清单；把重启误报为普通退出，则排障方向会错。暂停不另立断开原因：通道未结束即无可归因的事实，强制断开需新增跨模块契约（已裁定不做）。**关闭 prd 待对齐-9③** |
| D-23 | WS 传输与帧协议**零新增**：握手守卫（Origin 同源 → Cookie 会话 VerifyWs → 角色 admin）、gorilla↔WSConn 适配、升级与 Attach / Abort 编排均复用终端模块导出的传输层能力，本模块 handler 只做握手前校验与句柄适配（dockerx 的 ExecHandle 经本模块 ExecPty 适配器补齐 Kill / Wait 后才交给终端模块，4.4.5）；客户端帧 input / resize 与服务端帧 output / closed / idle_warning 不变（含终端模块 v1.2 的空闲临期预告帧；ready 帧 limits 的 idleWarnSeconds / pasteConfirm 等字段对托管会话逐项下发——api-terminal.md v1.3 I-09），ready 帧 data 增**可选** target 对象（仅托管会话携带），identity.source 取增补值 container_exec | 复用保证心跳、背压、协议违规断开等防御路径与主机终端完全一致，避免复制一份帧泵带来的分叉。**关闭 prd 待对齐-9⑤** |
| D-24 | **镜像本机构建（v1.4 补登，v0.8.0 已发布）**：`POST /docker/image/build`（req `{dir, tag?}`，admin+CSRF，docker.manage）：①校验顺序：`dir` 非空且不含 NUL → 必须为绝对路径 → 不可为文件系统根（`/` 或盘符根）→ EvalSymlinks 后须存在且为目录 → 目录内须有 Dockerfile（符号链接形式的 Dockerfile 解析后须仍在目录内）——任一不满足 DK_001 data={field:"dir", reason}；`tag` 可选，非空时须满足既有镜像引用格式（ValidateImageRef，否则 DK_012）；②构建：经 Docker Engine API 在本机构建（`ImageBuild`，构建上下文=目录 tar 包（不跟随符号链接、临时文件用后即删），Dockerfile 固定为 `Dockerfile`，Remove=true），超时 `IMAGE_BUILD_TIMEOUT=600s`；不推送到任何仓库、不提供进度流（同步等待终态）；③响应 data=`{imageId, tag, log}`——`tag` 为请求标签（未传为空串），`log` 为构建日志文本（尾部截断至 200000 字符）；构建失败 DK_017 data=`{reason, log}`（daemon 错误原文 + 日志尾部）；④审计 `image_built`（change，成功 object_type=image、object_id=imageID、detail={dir(真实路径), tag, imageId}；失败 object_id=dir、detail.error；越界/参数校验失败亦记 failure）；⑤不落库、无新表（沿 D-10 零持久化）；未变化镜像清单由前端重拉 imageList 得到 | ①-v0.8.0 已发布（CHANGELOG v0.8.0「容器与部署」节），本版按「以现有代码和已发布版本为准」补登；②构建只读本机目录、不推送仓库，无新增联网面；③构建上下文打包与日志截断沿用 daemon 侧与既有常量；④`image_built` 动作码已登记 api-account-auth.md §3.4 字典（前端 AUDIT_ACTION_TEXT 已同步） |

### 1.4 领域对象总览

| 领域对象 | 分类 | 承载 | 服务接口 |
|---------|------|------|---------|
| container（容器投影，containerId 标识） | 实体 | daemon 实况投影集合（进程内，读取时整集合刷新，D-10 无表） | /docker/container/{list,logs,logs-follow,stats,start,stop,restart,pause,unpause,delete,create〔v1.1〕,terminal-check,terminal-connect〔v1.3〕} |
| image / volume / network（资源投影，imageId/volumeName/networkId 标识） | 实体 | daemon 实况投影集合（同上） | /docker/{image/{list,pull,build〔v1.4〕,delete}, volume/{list,delete,create〔v1.1〕}, network/{list,delete,create〔v1.1〕}} |
| compose_project（label 聚合投影，project 标识） | 实体 | 容器 label 聚合派生投影（读取时聚合刷新，D-10 无表） | /docker/compose/{list,up,down,restart,logs,logs-follow,create〔v1.1〕,delete〔v1.2〕} |
| 面板应用（panel_app，v1.2；**2026-12-01 Gate 1 订正补行**——domain-model.md v1.29 已登记投影实体，AA S-62） | 实体（投影） | 面板落盘根扫描（单服务编排文件解析）与容器实况合并的派生投影，零持久化（D-10 无表、D-13） | /docker/app/{list,create,service,logs,delete,site} |
| 容器内终端（v1.3；**非领域对象**——会话归 terminal 域 terminal_session 的托管会话变体） | 过程数据 + 运行时载体 | 预检结论 / shell 探测结论 / 并发计数快照（读取即消亡）；容器内交互通道为运行时载体（D-18） | /docker/container/{terminal-check, terminal-connect} |

无聚合根（D2 判定：A1-A4 均不通过——事实源在 daemon 侧、终模块无跨域引用、无面板侧状态驱动；原第四条「容器创建不在面板动作集」自 v1.1 起已失效——创建类端点已纳入，但零台账投影哲学不变〔新建对象即时进入实况清单、无新状态机〕，无聚合根结论不受影响，2026-12-01 Gate 1 订正注）；无子流程（生命周期/拉取/Compose 操作为单动作即时执行，domain-model.md 第四部分声明）；无关联领域对象（**v1.3 修订**：容器内终端会话经 OHS 登记为 terminal 域 terminal_session 的托管会话——运行时协作，非聚合 ID 引用；原「terminal 容器内终端为二期被依赖预期不预先建模」不再成立）；无领域事件与 MQ（单机单体，R-09；审计为进程内 OHS 出站调用，D-09）。daemon 接管结论（docker_daemon_state）为域级判定值非对象状态字段（D2 注记）；资源占用快照、日志流内容、拉取/操作在途为过程数据（读取响应即消亡/一次性执行，domain-model.md 第三部分注），不入领域对象。

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| account-auth | 遵奉者 + OHS 消费 | 全部接口位于 Cookie 会话后（R-02，AuthRequired）；readonly 同等查看（含日志与 WS 跟随）、写操作 admin 专属（ADR-018，RequirePerm（权限键见 3.3）+ AUTH_008 边界拒绝）；写接口 CSRF（R-02，CsrfGuard）；WS 握手 Cookie 鉴权 + Origin 同源（terminal D-09 同判）；审计写入 AuditService.Record（R-03，D-09 降级语义）；**v1.3：容器内终端的握手守卫同终端模块握手链（Origin 同源 → Cookie 会话 VerifyWs → 角色 admin）** |
| 本机 Docker daemon | 投影与动作源 | dockerx 适配器：容器/镜像/卷/网络经官方 Go SDK（idea.md §5.3），Compose 经 `docker compose` CLI 参数数组（R-08/ADR-013）；本机系统组件非外部业务系统，无 ACL 必要（R-09 零外呼——拉取外呼在 daemon 侧且为用户主动发起，面板不直接对接 registry）；**v1.3：容器内终端经 Docker exec API（TTY）在容器内建立交互通道与探测通道，exec 命令为编译期字面量** |
| **terminal（v1.3 新增）** | **OHS 消费（被调用契约已登记——api-terminal.md v1.3 §4.1.4 / D-12）** | 容器内终端会话登记为终端模块的受治理会话：并发准入（共用注册表、合并计数）/ 空闲与硬时限 / 帧协议（含 idle_warning 与 ready 帧 limits 全量字段）/ 统一断开清理 / 开合两段审计；被调用契约 TerminalSessionHost 已登记于 api-terminal.md v1.3（本模块只读取证，不修改该文档）；本模块传入的句柄为 ExecPty 适配器（4.4.5） |
| panel-core（v1.3 引用） | 框架（被依赖：全局访问频次管控） | 终端通道的握手请求与预检请求各计入 global 桶一次（WebSocket 仅握手计一次；api-panel-core.md v3.2 D-P24），超限由其中间件在握手守卫之前直接输出 HTTP 429 + Retry-After + 包络 RATE_LIMITED；本模块以引用方式登记该跨模块公共错误码，不单独处理 |
| 前端容器页 | 唯一消费方 | 经本模块全部端点消费（5.1；**v1.4 共 38 个**——v1.0 24 + v1.1 创建类 4 + v1.2 面板应用与 Compose 删除 7 + v1.3 容器内终端 2 + **v1.4 镜像构建 1**）；无其他业务模块依赖本模块（terminal 二期为预期方向——**v1.3 修订**：该方向已落地为「本模块消费 terminal」，见上） |

> 跨聚合根设计（第 2 章）：不适用——本模块无聚合根（工具类裁剪矩阵第 2 章「—」），对象级约束以不变量形式列于 4.1.1/4.2.1/4.3.1。

## 3. 应用/基础设施层设计

### 3.1 接口规范

| 项 | 规范 |
|----|------|
| 路径格式 | `/docker/{resource}/{action}` 三段式（域=docker；资源=daemon/container/image/volume/network/compose/app〔app 为 v1.2 新增〕；**v1.4：12 GET + 23 POST + 3 WS = 38 端点**——v1.3 为 12 GET + 22 POST + 3 WS = 37）；资源单数（与 account-auth/service-mgmt/firewall 资源单数风格一致）；**v1.3 增** container 资源的两个动作段：`terminal-check`（GET 预检）与 `terminal-connect`（WS 通道） |
| HTTP 方法 | 读=GET（status / list×6 / logs×3 / stats / 预检 1，另 WS×3 升级），写=POST（生命周期×6 + 创建类×4〔container / volume / network / compose〕+ pull·delete×4〔image×2、volume、network〕+ compose×4〔up / down / restart / delete〕+ app×4〔create / service / delete / site〕+ **v1.4 image/build 1**，面板内部契约，account-auth D-07 同一约定；**2026-11-30 订正**：原仅列 v1.0 计数——list×5 / logs×2 / WS×2 / pull·delete×4 / compose×3）；**v1.3**：预检=GET（只读，不建立会话），通道=WS（GET + Upgrade，握手即准入） |
| 响应格式 | `{"code": 0, "message": "ok", "data": {...}}`；code=0 成功，非 0 见 3.4 错误码（与 account-auth D-07 同一契约）；清单 data=`{items, total}`（公共约定） |
| 时间格式 | ISO-8601 UTC（公共约定）；generatedAt 为投影生成时刻 |
| 认证 | 复用 account-auth：HttpOnly Cookie `dg_session`（AuthRequired）；WS 端点握手同 Cookie 鉴权 + Origin 同源校验（terminal D-09 同判）；**v1.3**：容器内终端 WS 握手复用终端模块握手守卫（Origin 同源 → VerifyWs → 按保留权限 **terminal.use** 判定，仅内置 admin，与主机终端统一——用户 2026-12-21 裁定 W-10） |
| CSRF | 全部 POST 须带 `X-CSRF-Token` 头（R-02，CsrfGuard）；GET 与 WS 豁免（WS 无变更语义；**v1.3 容器内终端 WS 同豁免**——握手会话鉴权 + Origin 同源替代，帧层无 CSRF 面） |
| 中间件链 | AuthRequired → CsrfGuard（POST）→ RequirePerm（权限键见 3.3；读=admin+readonly，写=admin；WS=admin+readonly）→ DaemonGuard（业务面前置复核 daemon 可用性，D-01，unavailable → DK_002）；**v1.3 容器内终端两端点**：预检=AuthRequired → RequirePerm(terminal.use)（保留，仅内置 admin，与主机终端统一）→ DaemonGuard；通道=终端握手守卫（Origin → VerifyWs → terminal.use）→ 握手内依次复核 daemon 可用、运行态、并发、shell 探测；**两端点请求均先经 panel-core 全局访问频次管控**（EntryPathGuard → HostGuard → RateLimit → 引擎中间件链，api-panel-core.md v3.2 D-P24；WebSocket 仅握手请求计一次，升级后的帧不计） |
| 用户类型标注 | 读与 WS 接口：admin+readonly（ADR-018 全可看，日志属查看类）；写接口：admin（readonly 无界面入口 + 越界 AUTH_008 全局边界拒绝）；**v1.3：容器内终端两端点按保留权限 `terminal.use` 判定（仅内置 admin；与主机终端统一——用户 2026-12-21 裁定 W-10）**（readonly 无界面入口，越界被拒绝——ADR-018 禁 Web 终端在容器侧的同判） |

### 3.2 依赖与约束

| 依赖 | 类型 | 约束 |
|--------|------|------|
| account-auth 中间件 | 框架 | AuthRequired/CsrfGuard/RequirePerm 注册顺序见 3.1；不得自建会话解析与角色判定 |
| account-auth AuditService.Record | OHS | 操作审计经其写入（R-03）；失败重试一次后日志兜底（D-09），不得自建审计表 |
| 本机 Docker daemon（dockerx 适配器） | 数据源与动作通道 | SDK 交互经 DockerGateway、CLI 经 ComposeRunner（R-08 参数数组禁 shell 拼接）；SDK 操作超时 60s、pull 600s、Compose CLI 300s（编译期常量）；通道失败归一 DK_016/DK_017 语义 |
| panel-core | 框架 | 路由组挂载 `/docker`（HTTP + WS 升级）；全局访问频次管控对 `/docker` 全部请求生效——终端通道握手请求计一次（**v1.3**，api-panel-core.md v3.2 D-P24）；不得越界承载业务逻辑 |
| terminal 会话治理（**v1.3，跨模块 OHS**） | OHS 消费 | 会话登记 / 并发配额（与主机终端共用注册表）/ 空闲与硬时限 / 帧协议 / 统一断开清理 / 开合两段审计由 terminal 域承载；本模块不得自建第二套会话注册表、时限逻辑或帧泵；被调用契约 TerminalSessionHost 已登记于 api-terminal.md v1.3 §4.1.4（D-12） |
| WS 传输层（terminal 导出，**v1.3**） | 框架 | gorilla↔WSConn 适配、升级与 Attach / Abort 编排复用终端模块导出能力；本模块 handler 仅做握手前校验与句柄适配（ExecPty，4.4.5）；该传输适配现为 terminal 包内未导出，落码时须可被复用（api-terminal.md v1.3 §4.1.5 实现约定） |
| Docker exec API（dockerx，**v1.3**） | 运行时载体 | 探测与交互通道均经 DockerGateway（SDK ContainerExecCreate / ExecAttach / ExecResize / ExecInspect——ExecInspect 供 Kill 复核与 Wait 取退出状态）；exec 的 Cmd 为编译期字面量（候选 shell 与固定探测命令），**不含任何用户输入**（R-08）；单个候选探测等待上限 10s（编译期常量）；exec 原生句柄（ExecHandle）须在本模块服务层适配为终端模块 PtyHandle 形态后再登记会话（4.4.5） |

### 3.3 权限模型

角色：admin / readonly（panel_role 固定枚举）；本模块无访客可达面（全部位于登录会话后）。

**接口权限矩阵**：

| 接口 | admin | readonly | CSRF |
|------|-------|----------|------|
| GET /docker/daemon/status | ✓ | ✓（ADR-018 全可看，含未装结论） | —（GET） |
| GET /docker/container/list / image/list / volume/list / network/list / compose/list | ✓ | ✓（ADR-018 全可看） | —（GET） |
| GET /docker/app/list（v1.2） | ✓ | ✓（ADR-018 全可看；「应用」页签清单） | —（GET） |
| GET /docker/container/logs / compose/logs | ✓ | ✓（日志属查看类，ADR-018） | —（GET） |
| GET /docker/app/logs（v1.2） | ✓ | ✓（日志属查看类，ADR-018） | —（GET） |
| GET /docker/container/stats | ✓ | ✓ | —（GET） |
| WS /docker/container/logs-follow / compose/logs-follow | ✓ | ✓（查看类流；Cookie 握手 + Origin） | —（WS） |
| POST /docker/container/{start,stop,restart,pause,unpause,delete} | ✓ | ✗（无界面入口 + AUTH_008 边界拒绝，ADR-018） | ✓ |
| POST /docker/container/create（v1.1） | ✓ | ✗（同上） | ✓ |
| POST /docker/image/{pull,delete} | ✓ | ✗（同上） | ✓ |
| POST /docker/image/build（v1.4 补登） | ✓ | ✗（同上） | ✓ |
| POST /docker/volume/delete / network/delete | ✓ | ✗（同上） | ✓ |
| POST /docker/volume/create / network/create（v1.1） | ✓ | ✗（同上） | ✓ |
| POST /docker/compose/{up,down,restart} | ✓ | ✗（同上） | ✓ |
| POST /docker/compose/create / delete（v1.1 / v1.2） | ✓ | ✗（同上） | ✓ |
| POST /docker/app/{create,service,delete,site}（v1.2） | ✓ | ✗（同上） | ✓ |
| GET /docker/container/terminal-check（v1.3） | ✓ | ✗（仅管理员；无界面入口 + AUTH_008 边界拒绝，ADR-018 禁 Web 终端容器侧同判） | —（GET） |
| WS /docker/container/terminal-connect（v1.3） | ✓ | ✗（握手角色判定拒绝，AUTH_008 附边界原因） | 豁免（握手 Cookie 鉴权 + Origin 同源，帧层无 CSRF 面） |

> 矩阵共 **38 个端点**（**v1.4：37→38，+POST /docker/image/build**；与 4.1.4 / 4.2.4 / 4.3.4 / 4.4.4 接口表、5.1 清单及 PageSpec 管理员 38 Action 一致）：admin+readonly 可用 13（11 GET + 2 WS）；admin 专属 25（**23 POST** + 预检 GET + 终端 WS）。**2026-11-30 订正**：本表此前只有 26 个端点，漏登 v1.1 的 4 个创建类（container / volume / network / compose 的 create）与 v1.2 的 7 个（app 的 list / create / service / logs / delete / site、compose/delete），现按各接口表的实际定义补齐。

数据权限规则：无行级隔离——五类清单、「应用」页签清单与日志两角色可见集完全一致；角色差异仅体现在写接口（admin 专属）。**权限键映射（v1.4 补登，对齐 account-auth v2.12 §D 与 B4 落码现况）**：读组 GET /docker/* 与日志 WS → `docker.view`；写组全部 POST → `docker.manage`；容器内终端预检与通道 → `terminal.use`（保留，仅内置 admin，与主机终端统一）；内置 admin/readonly 判定与上表逐项一致。readonly 越界由全局中间件 RequirePerm（权限键见 3.3）拦截返回 AUTH_008（附边界原因），接口层不自建权限分支。**v1.3**：容器内终端两端点按保留权限 `terminal.use` 判定（仅内置 admin，与主机终端统一——用户 2026-12-21 裁定 W-10；预检与通道均不可达只读用户）；会话归建立者私有，并发配额按操作者与主机终端合并计数。

### 3.4 公共规范

**错误码**（DK_ 前缀为本模块新增 18 个；鉴权/CSRF/越界复用 account-auth 码族）：

| code | 标识 | HTTP 语义 | 说明 |
|------|------|----------|------|
| 0 | OK | 成功 | — |
| DK_001 | INVALID_PARAM | 参数错误 | containerId/imageId/volumeName/networkId/project/tail 非空与取值校验（不透明引用非空 + tail 1-2000；R-14/D-11）；**v1.4：image/build 的 dir 校验（空/相对路径/根目录/不存在/非目录/无 Dockerfile/Dockerfile 指向目录外）复用本码 data={field:"dir", reason}** |
| DK_002 | DAEMON_UNAVAILABLE | 拒绝 | Docker 未就绪（未安装或不可达）——接管判定 unavailable 时访问业务面（前端应据 status 呈现引导页；**不返回空清单**——未装≠无容器，I-01/D-01） |
| DK_003 | CONTAINER_NOT_FOUND | 拒绝 | 容器不存在（可能已在面板外被删除）——面板外已删即报错，不静默成功 |
| DK_004 | ACTION_STATE_MISMATCH | 拒绝 | 操作与容器当前状态不匹配（BA 附录B.2 矩阵；data={currentState, action, allowedActions}，I-04/D-04） |
| DK_005 | IMAGE_NOT_FOUND | 拒绝 | 镜像不存在（删除目标） |
| DK_006 | IMAGE_IN_USE | 拒绝 | 镜像正被容器引用，无法删除（daemon 拒绝透传，D-08） |
| DK_007 | VOLUME_NOT_FOUND | 拒绝 | 卷不存在 |
| DK_008 | VOLUME_IN_USE | 拒绝 | 卷正被容器挂载，无法删除（daemon 拒绝透传） |
| DK_009 | NETWORK_NOT_FOUND | 拒绝 | 网络不存在 |
| DK_010 | NETWORK_IN_USE | 拒绝 | 网络正被容器接入，无法删除（daemon 拒绝透传） |
| DK_011 | NETWORK_PREDEFINED | 拒绝 | 预定义网络不可删除（bridge/host/none 等，daemon 拒绝语义归类，D-08） |
| DK_012 | IMAGE_REF_INVALID | 参数错误 | 镜像引用格式非法（应为 名称[:tag]）——`名称[:tag]` 服务端格式校验（R-14）；**v1.4：image/build 的可选 tag 非空时同样复用本码** |
| DK_013 | PULL_FAILED | 操作失败 | 拉取失败（data.reason 透传 daemon 错误：tag 不存在/网络不通/限流等，D-05/D-08） |
| DK_014 | COMPOSE_PROJECT_NOT_FOUND | 拒绝 | Compose 项目不存在（label 聚合无此项目名） |
| DK_015 | COMPOSE_LOCATE_FAILED | 拒绝 | Compose 项目定位失败（工作目录或配置文件缺失）——定位失败（工作目录已移除/配置文件缺失；data={workingDir, configFile, missing}，呈现 label 记录路径，D1 口径-2/D-06） |
| DK_016 | COMPOSE_EXEC_FAILED | 操作失败 | Compose 命令执行失败（data.reason 透传 stderr；含超时，I-03） |
| DK_017 | DAEMON_EXEC_FAILED | 操作失败 | Docker 操作失败（daemon 内部错误，data.reason 原文透传不虚构，D-08）；**v1.4：image/build 构建失败 data={reason, log（构建日志尾部，≤200000 字符）}** |
| DK_018 | COMPOSE_OPERATION_BUSY | 拒绝 | 该项目已有 Compose 操作进行中——同项目 up/down/restart 进行中（进程内 per-project 串行互斥，data.busy=true，D-06/I-08） |
| DK_019 | CONTAINER_NAME_INVALID | 参数错误 | 容器名格式非法（D-09 白名单，R-14） |
| DK_020 | PORT_MAPPING_INVALID | 参数错误 | 端口映射格式非法（host:container 范围/格式，R-14） |
| DK_021 | ENV_FORMAT_INVALID | 参数错误 | 环境变量格式非法（须 KEY=VALUE，R-14） |
| DK_022 | MOUNT_FORMAT_INVALID | 参数错误 | 挂载格式非法（source:target[:mode]，R-14） |
| DK_023 | CONTAINER_CREATE_FAILED | 操作失败 | 容器创建失败（名称冲突/端口占用/网络不存在等 daemon 拒绝透传 data.reason；镜像拉取失败 DK_013 透传） |
| DK_024 | VOLUME_CREATE_FAILED | 操作失败 | 卷创建失败（重名/非法名称 daemon 拒绝透传 data.reason，D-10） |
| DK_025 | NETWORK_CREATE_FAILED | 操作失败 | 网络创建失败（重名/子网冲突等透传 data.reason，D-10） |
| DK_026 | COMPOSE_YAML_INVALID | 参数错误 | compose.yml 校验失败（data.reason 带行号，D-11） |
| DK_027 | COMPOSE_PROJECT_EXISTS | 拒绝 | Compose 项目已存在（落盘目录已存在，data.projectName，D-11）；DK_028~032 见文末「增量 v1.2」节 C |
| DK_033 | CONTAINER_NO_SHELL | 拒绝 | 容器内未找到可用的命令行程序（bash 与 sh 均不存在）——容器内未找到可用的 shell（bash / sh 均不存在，如精简镜像）；不建立会话、不打开空终端（data={containerId, candidates:["bash","sh"]}，D-19） |
| DK_034 | CONTAINER_EXEC_FAILED | 操作失败 | 容器内执行通道建立失败（探测或交互通道的 exec 创建 / 启动被 daemon 拒绝或超时；data.reason 透传 daemon 原文；半成品会话已对称回收、不占并发名额，D-19 / I-13） |
| TERM_001 / TERM_006 | （复用，terminal 码族） | 拒绝 | TERM_001：该操作者存续终端数（主机终端 + 容器终端）已达上限 5（data={limit:5, current}）；TERM_006：会话建立审计写入失败 → 从严拒绝建立（回收已创建的交互通道）——与主机终端同口径（D-18） |
| RATE_LIMITED | （复用，panel-core 跨模块公共错误码） | 429 | 访问频次超限（api-panel-core.md v3.2 D-P24，**v1.3 引用登记**）：全部接口均可能返回，由全局中间件在握手守卫之前直接输出（HTTP 429 + `Retry-After` 头 + 包络 data={retryAfterSeconds, scope}）；本模块预检 GET 与终端通道握手请求各计入 global 桶一次（WebSocket 仅握手计一次）；预检侧由前端统一拦截器全局提示，握手侧浏览器读不到错误体、按既有握手失败分流呈现（4.4.4） |
| AUTH_001/002 | （复用） | 401 | 未登录/会话过期——中间件归 account-auth |
| AUTH_003 | （复用） | 403 | CSRF 校验失败（POST） |
| AUTH_008 | （复用）FORBIDDEN | 拒绝 | readonly 越界写操作，附边界原因（ADR-018） |

**枚举**（均在 workspace/01-solution/04-business-enum.md 定义；三个容器枚举 D2 已定稿，本次为引用无新增）：

| 枚举标识 | 取值 | 用途 |
|---------|------|------|
| docker_daemon_state | available \| unavailable | 接管判定值（status 响应 state 字段；unavailable→未装引导降级，D-01） |
| container_status | running \| stopped \| paused | 容器映射态（container/list 响应 state 字段 + list 筛选参数多值域；created/exited/dead→stopped 归并、restarting/removing 过渡态透传原始值，BA 附录B.1/D-02） |
| compose_action | up \| down \| restart \| logs | Compose 操作集权威口径（up/down/restart 经路径动作段承载、logs 经 GET 端点承载，D-06；审计 detail 与 D4 动作渲染引用） |
| terminal_identity_source（terminal 域定稿；**v1.3 增补值 container_exec——api-terminal.md v1.3 已登记，枚举池已增补（2026-11-30 聚合同步）**） | panel_run_user \| specified_system_user \| container_exec | 容器内终端会话首帧 identity.source=container_exec（运行身份=容器默认用户，托管会话）；前两值为主机终端既有口径（api-terminal.md 3.4） |
| terminal_end_reason（terminal 域定稿；**v1.3 增补值 target_gone——api-terminal.md v1.3 已登记，枚举池已增补（2026-11-30 聚合同步）**） | self_close \| idle_timeout \| hard_limit \| panel_session_invalid \| network_error \| protocol_error \| target_gone | 容器内终端 closed 帧 reason；target_gone=承载对象消失或被重启（容器在会话期间被停止、重启或删除，D-22；暂停不是断开情形）；其余六值沿终端模块口径 |
| panel_role | admin \| readonly | 权限模型角色（引用，account-auth 定稿） |
| audit_action / audit_result | change \| security / success \| failure | 操作审计类别与结果（引用，account-auth 定稿） |

**业务常量**（操作审计细粒度动作码，非枚举池条目）：`container_started / container_stopped / container_restarted / container_paused / container_unpaused / container_deleted / image_pulled / image_deleted / **image_built（v1.4 补登；已登记 api-account-auth.md §3.4 字典（前端 AUDIT_ACTION_TEXT 已同步））** / volume_deleted / network_deleted / compose_up / compose_down / compose_restarted`（action 列存此码，category=audit_action.change，object_type=container/image/volume/network/compose_project，object_id=containerId/imageId/volumeName/networkId/project）。

**业务常量**（操作参数与帧协议，非枚举池条目）：

| 常量 | 值 | 说明 |
|------|-----|------|
| SDK 操作超时 | 60s | DockerGateway 单操作等待上限（编译期常量；超时归一 DK_017） |
| 拉取超时 | 600s | daemon pull 同步等待上限（D-05；超时归一 DK_013） |
| 镜像构建超时 / 日志上限（v1.4 补登） | 600s / 200000 字符 | IMAGE_BUILD_TIMEOUT / 构建日志尾部截断上限（D-24；超时/失败归一 DK_017；日志随响应与失败 data.log 返回） |
| Compose CLI 超时 | 300s | ComposeRunner 单命令等待上限（D-06；超时归一 DK_016） |
| tail 参数 | 缺省 500，取值域 1-2000 | 日志尾部行数（D1 口径-3 参数化；非法 → DK_001） |
| WS end 帧 reason | container_removed / container_stopped / project_gone / locate_failed / daemon_lost | 日志跟随终止原因（帧载荷常量，不入审计非池条目，D-03） |
| Compose label 键 | com.docker.compose.project / com.docker.compose.project.working_dir / com.docker.compose.project.config_files | 项目识别与定位依据（官方 label，R-13/D-06） |
| 容器内 shell 候选顺序（v1.3） | bash → sh | 服务端固定白名单与顺序（D-19）；请求不可指定 |
| shell 探测命令（v1.3） | `[shell, --version]`（编译期字面量参数数组） | 「可用」=该 exec 能被 daemon 创建并启动（不看退出码——dash 等对 --version 可能非 0 退出）；不含用户输入（R-08） |
| 探测等待上限（v1.3） | 10s / 候选 | 编译期常量；超时归一 DK_034 |
| 交互通道环境（v1.3） | `TERM=xterm-256color` | 容器未定义终端类型时保证按键与颜色正常；以容器默认用户身份运行，工作目录=容器默认工作目录 |
| 会话限额（v1.3，引用 ADR-023） | 并发 5 / 空闲 30min / 硬上限 8h / 空闲预告阈值 5min | 与主机终端共用同一注册表合并计数；编译期常量，非配置项；空闲剩余 ≤ 5min 时服务端发 idle_warning 帧（终端模块 D-10 / I-08，对托管会话同样适用——api-terminal.md v1.3 I-09） |
| 粘贴确认阈值（v1.3，引用终端模块配置键） | pasteConfirm={maxLines:30, maxChars:4096}（默认值） | 随 ready 帧 limits 下发（终端模块 terminal.paste_confirm_lines / _chars 的会话建立时取值）；粘贴确认与超 16KB 输入分片下发为前端行为（终端模块 D-11）；本模块无对应配置键 |
| 握手访问频次（v1.3，引用 panel-core） | 预检请求与终端通道握手请求各计 global 桶一次 | api-panel-core.md v3.2 D-P24（ratelimit.global_per_minute 默认 600/分钟/来源地址，配置文件项）；超限 → HTTP 429 + Retry-After + RATE_LIMITED |
| 审计动作码（v1.3） | container_terminal_opened / container_terminal_closed | category=security，object_type=container_terminal_session，object_id=sessionId；detail：opened={containerId, containerName, shell, runUser, sourceIp}，closed={reason, durationSeconds}；**不含终端内输入输出** |
| 断开归因（v1.3） | 通道自行结束时复核容器实况：不存在 / 未运行（已停止、重启中）→ target_gone；running 时比对容器启动时间（StartedAt）与会话建立时间——启动时间晚于会话建立（会话期间被重启）→ target_gone，早于 → self_close，相等或取不到 → 从严 target_gone；复核失败 → network_error；容器暂停不是断开情形（通道不结束、不触发归因，终端暂时无响应、恢复后可继续） | D-22（2026-11-30 主会话裁定：暂停期间空闲时限与硬时限照常计算，到时限或操作者关闭即结束；重启区分为同日批4 复核后补） |

**配置项**：无——超时/tail 缺省/矩阵口径为编译期常量与代码逻辑（无用户可配置面）；无新增配置键。**v1.3 同样无新增配置键**（会话限额沿 ADR-023 编译期常量，探测超时为编译期常量）。

## 4. 领域对象与服务详细设计

> 本模块无聚合根（工具类），本章按领域对象组织；各节保持与先例一致的子节结构（领域模型→状态模型→子流程→接口设计→事件与集成）。

### 4.1 daemon 接管与 container（容器投影与生命周期）

#### 4.1.1 领域模型

**表结构组合**：无表（D-10 零持久化）。container 驻留进程内，为每次 daemon 读取时重建的投影集合（读取即刷新，无驻留缓存层）；生命周期操作直达 daemon（SDK 契约），不经投影对象中转持久化。

**接管结论条目**（status 响应载荷，域级判定值非对象状态字段）：

| 字段 | 类型 | 说明 |
|------|------|------|
| state | enum(docker_daemon_state) | available / unavailable（D-01 即时探测） |
| version | string \| null | daemon 版本（available 时伴随呈现，能力代际识别用；unavailable 为 null） |
| detail | string \| null | unavailable 时的探测结论细节（not_installed / socket_unreachable，透传属性；available 为 null） |

**容器投影条目字段清单**（list/stats 响应共同数据源）：

| 字段 | 类型 | 说明 |
|------|------|------|
| containerId | string | daemon 64-hex ID（D-11 不透明引用，操作/日志/快照寻址） |
| name | string | 容器名 |
| image | string | 镜像引用（名称:tag） |
| state | enum(container_status) \| string | 核心三态（映射归并，BA 附录B.1）；过渡态时透传原始值（restarting/removing） |
| composeProject | string \| null | 所属 Compose 项目（label 透传；无项目为 null） |
| supportedActions | [string] | 服务端权威动作面：按当前态 × BA 附录B.2 矩阵计算的六动作子集（过渡态为 []，D-02/D-04） |

**资源占用快照条目**（stats 载荷，过程数据——读取响应即消亡，不入领域对象）：

| 字段 | 类型 | 说明 |
|------|------|------|
| cpuPercent | number | CPU 占用率（daemon stats 计算值，D-07） |
| memUsageBytes / memLimitBytes / memPercent | number | 内存用量/上限/百分比（单次快照） |

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-01 | 投影真实性：全部清单/状态响应恒为当次 daemon 实况读取快照；无缓存层、无陈旧数据回退；daemon unavailable 访问业务面返回 DK_002（**不返回空清单**——未装≠无容器）；空清单仅出现于 daemon 可用且确无对象时 | 读取侧保证（每次请求即时读取，D-01） |
| I-02 | 零持久化：五类对象不落库，面板重启无本地状态；面板外 docker CLI 变更经下次读取如实反映；容器状态历史不在本模块留存（审计归 account-auth） | 结构保证（无表） |
| I-03 | 通道纪律：SDK 交互经 DockerGateway、Compose 经 ComposeRunner 参数数组执行（R-08 禁 shell 拼接），超时见常量表；Gateway/Runner 为唯一 daemon 交互出口 | 结构保证（适配层唯一出口） |
| I-04 | 动作矩阵强制：六个生命周期端点按 BA 附录B.2 唯一口径服务端校验，不匹配 → DK_004（data 携权威动作面）；delete 仅 stopped 态开放、请求无 force 类参数（MVP 无强制删除）；supportedActions 恒为服务端权威计算 | ContainerActionService 校验（D-02/D-04） |
| I-05 | 删除约束权威：镜像/卷/网络删除可达性以 daemon 拒绝为最终权威（无前置引用推导、不透传 force 参数绕过）；预定义网络不可删如实呈现（DK_011） | 删除端点校验 + 错误归一（D-08） |
| I-06 | 可审计：每个变更端点调用恰好产生一条审计记录（success/failure 如实；DK_001/002/004 拒绝未发生变更不记，R-03 字面口径）；审计写入失败按 D-09 降级并日志兜底 | 变更服务编排（I-07 同构 firewall） |

**领域服务**：DaemonProbeService（sock 探测编排 + 结论组装，D-01）、ContainerProjector（容器投影组装 + 筛选排序 + composeProject 标注 + supportedActions 计算）、ContainerActionService（写编排：矩阵校验→SDK 执行→审计）、LogStreamService（尾部读取与 WS 跟随订阅管理：tail 回放 + 流式推送 + 终止判定）、StatsService（单次快照读取）。

#### 4.1.2 状态模型

面板侧无自有状态机写入（I-02 零持久化）；容器状态机（ADR-025）为 daemon 实况的面板动作映射——state 为映射呈现值（读取时整值刷新），动作下发为状态迁移请求，状态事实源在 daemon。

辨析：① state 三态为映射归并值（created/exited/dead→stopped）、restarting/removing 为透传过渡值（PRD 第六部分辨析）；② supportedActions 为按当前态派生的可用性矩阵面（非状态字段）；③ docker_daemon_state 为每次探测整值刷新的判定值（D2 注记同构 firewall_backend）；④ 生命周期动作在途为一次性执行过程（P7）；⑤ 未装引导呈现为 state=unavailable 的降级视图。无审批/驳回环节（删除确认为交互层危险操作防护，非审批流——PRD 第六部分末注）；无状态历史表（操作追溯经 account-auth audit_log）。

#### 4.1.3 子流程设计

无（daemon 探测为进入模块的只读判定链路、生命周期动作为单动作即时执行、日志跟随为流式读取订阅——均无独立生命周期状态，domain-model.md 第四部分已声明）。

#### 4.1.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /docker/daemon/status | GET | admin+readonly | 接管结论（状态/版本/不可用细节） |
| /docker/container/list | GET | admin+readonly | 容器投影清单（筛选 + Compose 归属 + 权威动作面） |
| /docker/container/logs | GET | admin+readonly | 容器日志尾部读取 |
| /docker/container/logs-follow | WS | admin+readonly | 容器日志实时跟随（流） |
| /docker/container/stats | GET | admin+readonly | 容器资源占用快照 |
| /docker/container/start | POST | admin | 启动（矩阵守卫） |
| /docker/container/stop | POST | admin | 停止（矩阵守卫） |
| /docker/container/restart | POST | admin | 重启（矩阵守卫） |
| /docker/container/pause | POST | admin | 暂停（矩阵守卫） |
| /docker/container/unpause | POST | admin | 恢复（矩阵守卫） |
| /docker/container/delete | POST | admin | 删除（确认制 + 仅 stopped 态） |
| /docker/container/create | POST | admin | 创建并启动容器（镜像缺失自动拉取；D-09） |
| /docker/volume/create | POST | admin | 创建命名卷（D-10） |
| /docker/network/create | POST | admin | 创建自定义网络（D-10） |
| /docker/compose/create | POST | admin | 新建 Compose 项目（YAML 校验+落盘+自动 up -d；D-11） |

**接口详情**（请求/响应/校验）：

- **GET /docker/daemon/status**：无参数。处理：即时探测（D-01，I-01 无缓存）。响应 data=`{state: docker_daemon_state, version: string|null, detail: string|null, generatedAt}`——unavailable 时前端据此渲染安装引导页（detail 区分未装/不可达），不调用业务面。审计：无（查看类）。
- **GET /docker/container/list**：query `{state?, composeProject?}`——state 多值逗号分隔（container_status 值域 + 过渡态原始值，任一非法 → DK_001），composeProject 等值匹配。处理：daemon 可用性前置（DK_002）→ 即时读取全量投影（I-01/I-02）→ 服务端筛选+排序（名称字典序，D-02）→ composeProject 标注 + supportedActions 计算。响应 data=`{items:[{containerId, name, image, state, composeProject, supportedActions}], total, daemon:{state, version}, generatedAt}`——daemon 摘要随行携带（页头呈现，宿主 S-45-01 结论）；空清单仅当 daemon 可用且无容器。审计：无（查看类）。
- **GET /docker/container/logs**：query `{containerId, tail?}`。校验：containerId 非空（DK_001）→ daemon 可用（DK_002）→ 存在性（DK_003，实况复核）→ tail 取值域（DK_001，缺省 500）。响应 data=`{lines: [string], generatedAt}`。审计：无（查看类）。
- **WS /docker/container/logs-follow**：握手 query `{containerId, tail?}`；握手校验：Cookie 会话（admin+readonly）+ Origin 同源（terminal D-09 同判）→ 存在性（不存在拒绝握手）。流协议：握手成功先回放尾部 tail 行（`{"type":"log","line"}` 逐帧）→ 随后流式推送新日志行 → 终止时发 `{"type":"end","reason"}` 并关闭（reason ∈ 常量表五值：容器删除 container_removed / 容器停止 container_stopped / daemon 失联 daemon_lost）；客户端无上行帧，断开即取消订阅。审计：无（查看类）。
- **GET /docker/container/stats**：query `{containerId}`。校验：DK_001/DK_002/DK_003。响应 data=`{cpuPercent, memUsageBytes, memLimitBytes, memPercent, generatedAt}`（单次快照，D-07）。审计：无（查看类）。
- **POST /docker/container/{start|stop|restart|pause|unpause}**：req `{containerId}`。校验顺序（R-14/I-04）：containerId 非空（DK_001）→ daemon 可用（DK_002）→ 存在性（DK_003，实况复核）→ **矩阵校验**（当前态不允许该动作 → DK_004，data=`{currentState, action, allowedActions}`；过渡态 allowedActions=[] 恒拒）→ SDK 执行（失败 DK_017，data.reason 透传）。成功 data=`{containerId, currentState}`（操作后即读实况）。审计：container_started/stopped/restarted/paused/unpaused（change；detail={containerId, name, action}；结果按执行实况——DK_004/017 为 failure，I-06）。
- **POST /docker/container/delete**：req `{containerId}`（**无 force 字段**，I-04/I-05）。校验顺序：DK_001 → DK_002 → DK_003 → 矩阵校验（仅 stopped 态开放；running/paused/过渡态 → DK_004，提示先停止）→ SDK 执行（失败 DK_017）。成功 data=`{deleted: true, containerId}`。删除确认交互在前端（危险操作防护，非服务端两段式——无面板自锁风险场景，区别于 firewall FW_005）。审计：container_deleted（change；detail={containerId, name, image}）。

- **POST /docker/container/create**：req `{name, image, ports?: [{hostPort, containerPort, protocol?}], env?: [{key, value}], mounts?: [{source, target, mode?}], restartPolicy?: "no"|"always"|"unless-stopped"|"on-failure", network?: string}`。校验顺序：daemon 可用（DK_002）→ 逐项格式校验（DK_019/020/021/022，R-14）→ 网络名存在于清单（不存在 DK_009）→ 容器名/端口占用 daemon 拒绝在创建时透传（DK_023）。执行：镜像本地缺失 → 自动拉取（600s，失败 DK_013 透传不创建）→ SDK ContainerCreate+Start（失败 DK_023，data.reason 透传）。成功 data=`{containerId, name, state}`（即读实况）。审计：container_created（change；detail={name, image}；不含环境变量值）。
- **POST /docker/volume/create**：req `{name, driver?: "local"}`。校验：daemon 可用（DK_002）→ 名称格式（DK_001）。执行 SDK VolumeCreate（重名/非法名称 daemon 拒绝 → DK_024，data.reason 透传）。成功 data=`{name, driver}`。审计：volume_created（change）。
- **POST /docker/network/create**：req `{name, driver?: "bridge", subnet?, gateway?}`。校验：daemon 可用（DK_002）→ 名称格式（DK_001）→ 子网/网关格式可选校验（DK_001）。执行 SDK NetworkCreate（重名/子网冲突 → DK_025，data.reason 透传）。成功 data=`{name, driver, subnet?}`。审计：network_created（change）。
- **POST /docker/compose/create**：req `{projectName, composeYaml, autoUp?: true}`。校验：daemon 可用（DK_002）→ 项目名白名单（DK_001）→ YAML 语法校验（失败 DK_026，data.reason 带行号）→ 落盘目录已存在（DK_027，data.projectName）。执行：~~归属标签注入（⚠️A22，labels 段 `dougong.app={projectName}`，写入前处理）~~ **v1.2 起本通道不注入归属标签**（D-15 修订：`dougong.app` 标签仅由「应用」创建通道 /docker/app/create 注入；2026-12-01 Gate 1 订正——原文为 v1.1 口径）→ 目录创建+原子写 0644 → autoUp 时 ComposeRunner up -d（项目级互斥 DK_018；up 失败 DK_016 透传，**已落盘的 compose.yml 保留**——项目可在列表重试 up，不回滚删除）。成功 data=`{projectName, workingDir, configFile, started}`。审计：compose_project_created（change；detail={projectName}；不含 compose 全文）。

**跨接口复用规则**：daemon 可用性前置统一由 DaemonGuard 中间件 + DaemonProbeService 承载（DK_002）；权威动作面计算统一走 ContainerProjector.supportedActions（list 响应与 DK_004 data 同源）；写操作审计统一走 `AuditService.Record`（D-09）；SDK 执行统一经 DockerGateway（I-03）；日志尾部/跟随统一走 LogStreamService（D-03）。

**幂等语义**：生命周期动作非幂等（矩阵不匹配 DK_004 拒绝，不静默成功）；delete 非幂等（不存在 DK_003，不静默成功）；全部读取与 WS 订阅无副作用（纯投影/流）；删除确认不记忆（每次独立确认，PRD N3）。

#### 4.1.5 领域事件与集成

无 MQ、无领域事件（单机单体，R-09）。「仓储契约」为零持久化替代——**进程内网关契约（非 SQL；SDK 唯一 daemon 交互出口）**：

```
DockerGateway {
  Ping() (DaemonInfo, error)                       // sock 探测+版本（DaemonInfo={State(docker_daemon_state), Version, Detail}，D-01）
  ListContainers() ([]ContainerFact, error)         // 容器实况（含 compose label 透传；I-01/I-02）
  GetContainerLogs(id string, tail int) ([]string, error)
  FollowContainerLogs(id string, tail int) (LogStream, error)  // 流订阅（LogStream=行 channel + 终止原因）
  GetContainerStats(id string) (StatsFact, error)   // 单次快照（D-07）
  ContainerAction(id string, action string) error   // start/stop/restart/pause/unpause（SDK 直达；矩阵校验在服务层）
  DeleteContainer(id string) error
}
约束：SDK 单操作 ≤60s；通道错误归一 DK_017（原文透传）；等价/不存在等 daemon 原生语义如实上抛（D-08）
```

关联域调用（出站）：`AuditService.Record`（account-auth OHS，操作审计 R-03；D-09 降级语义）；无其他出站。

### 4.2 image / volume / network（资源投影与删除）

#### 4.2.1 领域模型

**表结构组合**：无表（D-10 零持久化）。三类资源驻留进程内为读取时重建的投影集合；删除直达 daemon。

**资源投影条目字段清单**：

| 资源 | 字段 | 说明 |
|------|------|------|
| image | imageId / ref（名称:tag）/ sizeBytes | 镜像投影（imageId 不透明引用；引用情况不做前置推导标注，I-05） |
| volume | volumeName / mountpoint / sizeBytes | 卷投影（volumeName 原生即稳定标识） |
| network | networkId / name / driver / subnet | 网络投影（预定义网络如实呈现，删除时 DK_011）；subnet 恒 string，无 IPAM 子网时为空串 ""（非 null，gate2 I1 修复轮钉死），前端判空渲染占位「—」 |

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-05 | （沿用 4.1.1）删除约束权威：被引用（镜像）/被挂载（卷）/被接入（网络）时 daemon 拒绝并如实呈现（DK_006/008/010），无前置推导、无 force 参数；预定义网络 DK_011 | 删除端点校验 + 错误归一（D-08） |
| I-07 | 拉取外呼口径：pull 经 daemon 执行（面板自身零外呼不变，R-09——registry 外呼在 daemon 侧且为用户主动发起）；拉取为 admin 专属变更动作记审计 | PullService 编排（D-05） |
| I-08 | （Compose 并发互斥见 4.3.1）资源删除幂等口径：不存在 → DK_005/007/009（不静默成功）；读取无副作用 | 删除端点校验 |

**领域服务**：ResourceProjector（三类资源投影组装）、PullService（拉取编排：ref 校验→daemon 同步拉取→审计，D-05）、ResourceDeleteService（删除编排：存在性→daemon 删除→错误归一→审计）。

#### 4.2.2 状态模型

面板侧无自有状态机（有无即状态，PRD 第六部分辨析；与 firewall「规则有无即状态」同判）：对象存在性=daemon 侧记录的存在与删除；拉取在途为一次性执行过程（P7）。

#### 4.2.3 子流程设计

无（拉取为「提交→同步执行→终态反馈」单动作过程、删除为单动作即时执行——均无独立生命周期状态，domain-model.md 第四部分已声明）。

#### 4.2.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /docker/image/list | GET | admin+readonly | 镜像投影清单 |
| /docker/image/pull | POST | admin | 拉取镜像（同步终态，D-05） |
| /docker/image/build（v1.4 补登） | POST | admin | 本机按目录 Dockerfile 构建镜像（同步终态≤600s，返回构建日志；不推送仓库；D-24） |
| /docker/image/delete | POST | admin | 删除镜像（引用约束） |
| /docker/volume/list | GET | admin+readonly | 卷投影清单 |
| /docker/volume/delete | POST | admin | 删除卷（数据销毁确认） |
| /docker/network/list | GET | admin+readonly | 网络投影清单 |
| /docker/network/delete | POST | admin | 删除网络（预定义不可删） |

**接口详情**：

- **GET /docker/image/list**：无参数。处理：daemon 可用性前置（DK_002）→ 即时读取全量投影。响应 data=`{items:[{imageId, ref, sizeBytes}], total, generatedAt}`。审计：无。
- **POST /docker/image/pull**：req `{ref}`。校验顺序（R-14/I-07）：ref 镜像引用格式（`名称[:tag]`，DK_012）→ daemon 可用（DK_002）→ daemon 同步拉取（≤600s；失败 DK_013，data.reason 透传——tag 不存在/网络不通/限流）。成功 data=`{imageId, ref}`。审计：image_pulled（change；detail={ref}；DK_012/013 按结果如实）。
- **POST /docker/image/build**（v1.4 补登，D-24）：req `{dir, tag?}`。校验顺序：dir 非空且无 NUL → 绝对路径 → 非文件系统根 → 解析符号链接后存在且为目录 → 目录内含 Dockerfile（符号链接目标须仍在目录内）（DK_001 data={field:"dir", reason}）；tag 非空时校验镜像引用格式（DK_012）→ daemon 可用（DK_002 / DaemonGuard）。执行：打包构建上下文为临时 tar（不跟随符号链接，构建后删除）→ Docker Engine API `ImageBuild`（Dockerfile 固定 Dockerfile，Remove=true，超时 600s）→ 读取构建日志（尾部截断 200000 字符）。成功 data=`{imageId, tag, log}`。失败：DK_017 data=`{reason, log}`。审计：image_built（change，成功 object_type=image、object_id=imageId、detail={dir, tag, imageId}；失败 object_id=dir、detail={dir, tag, reason}）。
- **POST /docker/image/delete**：req `{imageId}`（无 force 字段，I-05）。校验顺序：DK_001 → DK_002 → 存在性（DK_005）→ daemon 删除（被引用 → DK_006；失败 DK_017）。成功 data=`{deleted: true, imageId}`。审计：image_deleted（change；detail={imageId, ref}）。
- **GET /docker/volume/list**：无参数。响应 data=`{items:[{volumeName, mountpoint, sizeBytes}], total, generatedAt}`。审计：无。
- **POST /docker/volume/delete**：req `{volumeName}`。校验顺序：DK_001 → DK_002 → 存在性（DK_007）→ daemon 删除（被挂载 → DK_008；失败 DK_017）。成功 data=`{deleted: true, volumeName}`。删除确认在前端（确认文案明示数据销毁不可恢复，PRD FR-13）。审计：volume_deleted（change；detail={volumeName}）。
- **GET /docker/network/list**：无参数。响应 data=`{items:[{networkId, name, driver, subnet}], total, generatedAt}`。审计：无。
- **POST /docker/network/delete**：req `{networkId}`。校验顺序：DK_001 → DK_002 → 存在性（DK_009）→ daemon 删除（被接入 → DK_010；预定义网络 → DK_011；失败 DK_017）。成功 data=`{deleted: true, networkId}`。审计：network_deleted（change；detail={networkId, name}）。

**幂等语义**：pull 幂等（同 ref 重复拉取按 daemon 层叠/覆盖语义如实反馈成功，PRD N3）；三类 delete 非幂等（不存在 DK_005/007/009 报错，不静默成功）；读取无副作用。

#### 4.2.5 领域事件与集成

无 MQ、无领域事件。网关契约（DockerGateway 扩展，R-08 唯一出口）：

```
DockerGateway {
  ListImages() ([]ImageFact, error) / PullImage(ref string) (ImageFact, error) / DeleteImage(id string) error
  BuildImage(ctx, dir string, tags []string) (imageID, logText string, err error)   // v1.4 补登（D-24；本机构建，≤600s）
  ListVolumes() ([]VolumeFact, error) / DeleteVolume(name string) error
  ListNetworks() ([]NetworkFact, error) / DeleteNetwork(id string) error
}
约束：pull ≤600s、其余 ≤60s；in-use/预定义/不存在等 daemon 语义归类上抛（D-08：DK_006/008/010/011 与 NOT_FOUND 族）
```

关联域调用（出站）：`AuditService.Record`（R-03，D-09）；无其他出站。

### 4.3 compose_project（label 聚合识别与 CLI 编排）

#### 4.3.1 领域模型

**表结构组合**：无表（D-10 零持久化）。compose_project 为每次读取时按容器 label 重新聚合的派生投影（项目名聚合键）；操作直达 `docker compose` CLI。

**项目投影条目字段清单**：

| 字段 | 类型 | 说明 |
|------|------|------|
| project | string | 项目名（label `com.docker.compose.project` 聚合键，D-11 不透明引用） |
| workingDir | string | 工作目录（label `.working_dir` 透传，R-13） |
| configFile | string | 配置文件（label `.config_files` 透传） |
| containers | [{containerId, name, state}] | 项目容器清单及实况（对 container 的同域引用集合） |
| locatable | bool | 服务端定位判定（工作目录存在且配置文件可读；false → 操作/日志端点 DK_015，D-06） |

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-06 | 定位失败兜底：项目级操作（up/down/restart/logs/logs-follow）定位失败 → DK_015（data 携 label 记录路径）；**容器级操作不受影响**（项目内容器仍经 4.1 端点逐个操作，D1 口径-2 兜底通道） | 操作端点前置校验（D-06） |
| I-08 | Compose 并发互斥：同项目 up/down/restart 进行中再提交 → DK_018（进程内 per-project 串行队列）；不同项目并行不受影响 | ComposeRunner 互斥（D-06） |
| I-09 | CLI 纪律：全部 compose 调用经 ComposeRunner 参数数组执行（R-08/ADR-013 不走 SDK 编排），单命令 ≤300s；label 定位失败不执行 CLI | 结构保证（I-03 同源） |

**领域服务**：ComposeProjector（label 扫描聚合 + locatable 判定）、ComposeRunner（CLI 编排：定位→组装参数→串行执行→结果归一）、ComposeLogStreamService（项目聚合日志尾部/跟随，复用 LogStreamService 通道形态）。

#### 4.3.2 状态模型

面板侧无自有状态机（项目运行态=其容器组实况的读取时汇总呈现，PRD 第六部分辨析）；locatable 为识别时判定值（整值刷新，非状态机）；up/down/restart 在途为一次性执行过程（P7）；CLI 失败无回滚语义（Compose 原子性由其自身保证，PRD N2）。

#### 4.3.3 子流程设计

无（label 识别为读取时聚合的机制链路、Compose 操作为单动作 CLI 执行——均无独立生命周期状态，domain-model.md 第四部分已声明）。

#### 4.3.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /docker/compose/list | GET | admin+readonly | 项目清单（label 聚合 + locatable 判定） |
| /docker/compose/up | POST | admin | 项目 up（CLI 参数数组） |
| /docker/compose/down | POST | admin | 项目 down |
| /docker/compose/restart | POST | admin | 项目 restart |
| /docker/compose/logs | GET | admin+readonly | 项目聚合日志尾部读取 |
| /docker/compose/logs-follow | WS | admin+readonly | 项目聚合日志实时跟随（流） |

**接口详情**：

- **GET /docker/compose/list**：无参数。处理：daemon 可用性前置（DK_002）→ 容器清单 label 扫描聚合（无 label 容器不归属任何项目，R-13）→ locatable 判定（D-06）。响应 data=`{items:[{project, workingDir, configFile, containers:[{containerId, name, state}], locatable}], total, generatedAt}`。审计：无。
- **POST /docker/compose/{up|down|restart}**：req `{project}`。校验顺序（R-14/I-06/I-08）：project 非空（DK_001）→ daemon 可用（DK_002）→ 项目存在（DK_014，实况复核）→ 定位（locatable=false → DK_015，data=`{workingDir, configFile, missing}`）→ 并发互斥（进行中 → DK_018）→ CLI 执行（`docker compose --project-name <p> --project-directory <dir> -f <file> <verb>` 参数数组，≤300s；失败 DK_016，data.reason 透传 stderr）。成功 data=`{project, verb, done: true}`。审计：compose_up/compose_down/compose_restarted（change；detail={project, workingDir, verb}；DK_014/015/016/018 按结果如实，I-06 同口径）。**定位失败时兜底通道不变**：项目内容器仍可经 /docker/container/* 逐个操作（I-06）。
- **GET /docker/compose/logs**：query `{project, tail?}`。校验顺序：DK_001 → DK_002 → DK_014 → DK_015 → tail 取值域（DK_001，缺省 500）。响应 data=`{lines: [string], generatedAt}`（项目全部容器聚合日志）。审计：无（查看类）。
- **WS /docker/compose/logs-follow**：握手 query `{project, tail?}`；握手校验同 container/logs-follow（Cookie 会话 admin+readonly + Origin 同源 + 项目存在/可定位，失败拒绝握手）。流协议同 D-03（回放 tail → 流式推送 → end 帧关闭；reason ∈ project_gone / locate_failed / daemon_lost）。审计：无（查看类）。

**幂等语义**：up/down/restart 非幂等（重复提交按 CLI 执行结果如实反馈；同项目进行中 → DK_018）；logs/logs-follow 读取无副作用。

#### 4.3.5 领域事件与集成

无 MQ、无领域事件。网关契约（CLI 唯一出口，R-08/ADR-013）：

```
ComposeRunner {
  ListProjectFacts() ([]ComposeProjectFact, error)   // 经 DockerGateway.ListContainers 的 label 聚合（R-13）
  Run(project ComposeProjectFact, verb string) error // docker compose --project-name/--project-directory/-f/<verb>（参数数组；per-project 串行互斥 I-08；≤300s）
  Logs(project ComposeProjectFact, tail int) ([]string, error)
  FollowLogs(project ComposeProjectFact, tail int) (LogStream, error)
}
约束：verb ∈ {up, down, restart}（logs 走 Logs/FollowLogs 只读通道）；定位失败不执行 CLI（I-06）；
      stderr 如实上抛由服务层归一 DK_016；不使用 --reload 类全局副作用参数（firewall D-08 同哲学）
```

> **v0.8.1 B2 登记（不升版本）**：app-mgmt 一键部署线（api-app-mgmt.md v1.7 / v1.8）进程内复用本适配器（进程内适配器共享，非模块间调用）：v1.7 既有 Run（up / stop / restart / down）、ListProjectFacts、Logs；v1.8 扩展 `Pull(ctx, project)`（`docker compose pull`，升级前）与 `ConfigCheck(ctx, composeYAML)`（`docker compose -f - config -q`，标准输入零落盘，自定义模板语法校验）。**compose 动词 pull 不入 compose_action 枚举池**（沿 v1.7 stop 先例——池仅覆盖本模块 HTTP 动作的路径动作段，04-business-enum.md 池行不变），本模块 HTTP 接口 / DDL / 错误码 / 枚举零变更。**B5 裁定（2026-12-21，app-mgmt 待复核-7 联动）**：确认**不新增对外 HTTP compose pull 动作**——`docker compose pull` 仅作为进程内 ComposeRunner 能力（`Pull(ctx, project)`）供 app-mgmt 已部署应用升级调用；本模块对外操作集仍为 compose_action 五值 up/down/restart/logs（不含 pull）。

关联域调用（出站）：`AuditService.Record`（R-03，D-09）；`DockerGateway.ListContainers`（同进程内组合，label 数据源）；无其他出站。

### 4.4 容器内终端（S-63，v1.3 新增：预检、shell 探测与会话通道）

> 对应 BA 2.2.3 / AA S-63 / PRD FR-25（探测，机制型）与 FR-26（会话）。本节无领域对象（D-18：会话归 terminal 域），按「领域模型 → 状态模型 → 子流程 → 接口设计 → 事件与集成」保持与先例一致的子节结构。

#### 4.4.1 领域模型

**表结构组合**：无表（D-10 零持久化不变）。容器内终端不产生任何面板侧留存：会话为进程内内存态（归终端模块会话注册表），断开即销毁；终端内容不留存、不入审计。

**预检结论条目**（terminal-check 响应载荷，过程数据——读取即消亡）：

| 字段 | 类型 | 说明 |
|------|------|------|
| containerId | string | 容器 ID（D-11 不透明引用，回传给通道握手） |
| name | string | 容器名（服务端实况，供终端窗口标题使用） |
| state | "running"（常量） | 预检通过时恒为 running（其他态在预检阶段被拒） |
| shell | "bash" \| "sh" | 本次探测选定的 shell（D-19；仅两值，业务常量非枚举池条目） |
| runUser | string | 容器默认用户（容器配置的 User 原文；未配置时为 `root`——Docker 语义 uid 0） |
| concurrent | {limit: 5, current: number} | 该操作者存续终端数（主机终端 + 容器终端合并计数）与上限（ADR-023） |
| generatedAt | string | 预检时刻（ISO-8601 UTC） |

**ready 首帧增补字段**（仅托管会话携带；主机终端的 ready 帧不变）：

| 字段 | 类型 | 说明 |
|------|------|------|
| identity.source | "container_exec" | terminal_identity_source 增补值（api-terminal.md v1.3 已登记；枚举池已增补） |
| identity.runUser | string | 容器默认用户（同预检 runUser） |
| target | {kind: "container", id, name, shell} \| 缺省 | 承载对象（kind 为业务常量；主机终端无此字段） |

**ready 帧 limits 全量字段**（沿终端模块，非托管会话专属；对托管会话逐项下发，不因托管而裁剪——api-terminal.md v1.3 I-09 / §4.1.4「协议适用声明」）：

| 字段 | 取值 | 说明 |
|------|------|------|
| maxConcurrent | 5 | 该操作者并发上限（主机终端 + 容器终端合计，ADR-023） |
| idleTimeoutSeconds | 1800 | 空闲上限（仅 input / resize 帧续期，服务端输出不续期） |
| hardLimitSeconds | 28800 | 单连接硬上限（自建立起算，与活跃无关） |
| idleWarnSeconds | 300 | 空闲临期预告阈值：剩余 ≤ 该值时服务端发一帧 idle_warning（终端模块 D-10 / I-08；2026-11-30 二次收尾补入——原样例漏列） |
| pasteConfirm | {maxLines, maxChars} | 粘贴确认阈值（终端模块配置键 terminal.paste_confirm_lines / _chars 的会话建立时取值，默认 30 / 4096；确认在前端完成，终端模块 D-11；2026-11-30 二次收尾补入——原样例漏列） |

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-10 | 仅运行中可进入：预检与握手两处均校验 state=running（paused / stopped / 过渡态 → DK_004，data.action=terminal）；不匹配时**不向容器内下发任何执行** | 预检与握手的同一段校验链（D-20） |
| I-11 | 无任意命令执行面：两个端点的请求参数仅 containerId；在容器内执行的命令仅限服务端白名单 shell（bash / sh）与固定探测命令（`[shell, --version]`）；不接受、不拼接任何用户提供的命令串 | 结构保证（参数集封闭，编译期字面量，R-08） |
| I-12 | 会话治理合并计数：容器内终端会话与主机终端登记于终端模块的**同一会话注册表**；并发上限、空闲 / 硬时限、面板会话失效联动、统一清理均由终端模块承载，本模块不设第二套阈值或时限逻辑 | terminal OHS 承载（D-18） |
| I-13 | 对称回收：预检通过后握手失败、交互通道建立失败、会话建立审计失败——任一环节失败均回收已创建的容器内交互通道并释放并发名额，不遗留容器内进程、不占配额 | 握手编排（TerminalSessionHost.Abort，D-23）；回收经适配句柄 Kill 幂等终止 exec 会话并关闭流（4.4.5） |
| I-14 | 可审计：每个成功建立的会话恰好 1 条 container_terminal_opened + 1 条 container_terminal_closed（security 类）；审计不含终端内容；建立审计写入失败 → 拒绝建立并回收通道（TERM_006） | terminal OHS 两段审计口径（D-18） |

**领域服务**：ContainerTerminalService（握手前校验链编排：实况复核 → 并发预检 → shell 探测；预检与握手共用同一实现）；shell 探测与交互通道由 dockerx 承载（4.4.5）；会话生命周期归终端模块。

#### 4.4.2 状态模型

面板侧无自有状态机（I-02 零持久化不变）。容器内终端会话的生命周期为终端模块 terminal_session 聚合的生命周期（活跃 → 断开，断开即销毁），容器内终端是其**托管会话变体**（外部交互通道 + 同一套注册 / 时限 / 清理 / 审计），非本模块自持状态机。

辨析：① shell 探测结论为每次打开时重新判定、读取即消亡的判定值（过程数据，不缓存）；② 并发计数快照为读取时派生值；③ 预检通过不等于会话建立（预检与握手之间的竞态由握手再校验兜底）；④ 断开原因七值（terminal_end_reason，含增补值 target_gone）为断开通知与审计的事件载荷，非持久状态；⑤ 无审批 / 驳回环节；无状态历史表（开合追溯经 account-auth audit_log）。

#### 4.4.3 子流程设计

无（shell 探测为握手前的一次性判定链路、会话交互经终端模块帧通道承载——均无独立生命周期状态）。

#### 4.4.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /docker/container/terminal-check | GET | admin | 容器内终端预检：运行态复核 → 并发预检 → shell 探测（不建立会话） |
| /docker/container/terminal-connect | WS | admin | 容器内终端通道：握手准入 → 容器内交互通道 → 受治理会话（D-18 / D-23） |

**接口详情**（请求/响应/校验）：

- **GET /docker/container/terminal-check**：query `{containerId}`。校验顺序（与握手共用同一校验链）：containerId 非空（DK_001）→ daemon 可用（DK_002）→ 存在性（DK_003，实况复核）→ 运行态（state=running，否则 DK_004，data=`{currentState, action:"terminal", allowedActions}`，D-21）→ 并发预检（该操作者存续终端数〔主机 + 容器〕≥ 5 → TERM_001，data=`{limit:5, current}`）→ shell 探测（bash → sh；均不可用 → DK_033；通道失败 → DK_034）。成功 data=`{containerId, name, state, shell, runUser, concurrent:{limit, current}, generatedAt}`。审计：无（预检不建立会话；探测在容器内执行一次固定短命令、不改变容器内内容）。**访问频次（2026-11-30 二次收尾补入）**：预检请求与终端通道的握手请求均计入 panel-core 全局访问频次（api-panel-core.md v3.2 D-P24——WebSocket 仅握手请求计一次，升级后的帧不计；阈值为配置文件项 ratelimit.global_per_minute，默认每来源地址 600 次 / 分钟）。预检超限时返回普通 HTTP 响应（HTTP 429 + `Retry-After` 头 + 包络 RATE_LIMITED），由前端统一拦截器全局提示；**终端通道握手超限时握手被拒（HTTP 429），按既有的握手失败分流呈现**——浏览器读不到握手失败的错误体（D-20），落「终端连接失败」提示与「重新连接」按钮，稍后重试即可。
- **WS /docker/container/terminal-connect**：query `{containerId}`。握手守卫（终端模块握手链，D-23）：① Origin 同源（失败 AUTH_003）→ ② Cookie 会话 VerifyWs（AUTH_001/002）→ ③ 角色 admin（AUTH_008）。握手校验顺序：containerId 非空（DK_001）→ daemon 可用（DK_002）→ 存在性（DK_003）→ 运行态（DK_004）→ 并发预检（TERM_001）→ shell 探测（DK_033 / DK_034）→ 建立容器内交互通道（exec，TTY；失败 DK_034，data.reason 透传）→ 适配为终端模块句柄形态（ExecPty：Read / Write / Resize / Kill / Wait，4.4.5）→ 登记受治理会话（TerminalSessionHost.AdmitExternal：原子配额登记 + 建立审计 container_terminal_opened；任一失败 → 回收通道〔Kill〕→ TERM_001 / TERM_006）→ 升级（失败 → Abort 对称回收）→ Attach。升级后服务端首帧 `ready`：data=`{sessionId, identity:{source:"container_exec", runUser}, limits:{maxConcurrent:5, idleTimeoutSeconds:1800, hardLimitSeconds:28800, idleWarnSeconds:300, pasteConfirm:{maxLines, maxChars}}, target:{kind:"container", id, name, shell}}`（limits 五字段为全量、与主机终端一致——2026-11-30 二次收尾补入 idleWarnSeconds 与 pasteConfirm，原样例漏列；字段说明见 4.4.1）。
- **帧交互**：同终端模块协议（D-23，零新增；帧类型集合与主机终端完全相同）——客户端 `input`（data=Base64 键入字节）/ `resize`（cols/rows，服务端经 exec resize 同步到容器内终端）；服务端 `output`（容器内输出字节，Base64）/ `closed`（断开通知，reason ∈ terminal_end_reason 七值）/ `idle_warning`（空闲临期预告；2026-11-30 二次收尾补入样例）：`{"type":"idle_warning","data":{"remainingSeconds":257,"thresholdSeconds":300,"idleTimeoutSeconds":1800}}`——空闲剩余 ≤ 300s 时发一次（每个空闲周期至多一帧），任意 input / resize 帧续期并撤销提示；该帧不写入容器、不改变空闲计时、不记审计（终端模块 D-10 / I-08）。大段粘贴确认与超 16KB 输入的分片下发为前端行为，阈值取 ready 帧 limits.pasteConfirm（终端模块 D-11）。校验：帧类型白名单 + 16KB 上限（协议违规即 protocol_error 断开，与主机终端一致）。
- **断开**：任一触发（终端模块六类 + 容器承载对象消失）→ 服务端发 `closed` 帧 data=`{reason, closedAt, durationSeconds}` → 统一清理（经适配句柄 Kill 终止容器内交互通道并关闭流〔幂等，4.4.5〕→ 注销会话 → 释放配额 → 断开审计 container_terminal_closed）。容器承载对象消失的归因：通道**自行结束**时复核容器实况（D-22，按顺序判定）——不存在 / 未运行（已停止、重启中）→ `target_gone`；仍在运行则比对容器启动时间（InspectContainer 的 StartedAt）与会话建立时间（交互通道建立时刻）：启动时间晚于会话建立（会话期间被重启）→ `target_gone`，早于 → `self_close`，相等或启动时间取不到 → 从严 `target_gone`；复核失败 → `network_error`。**容器被暂停不作为断开情形**：暂停只冻结容器内进程，通道不结束、不触发归因，终端暂时无响应，恢复后可继续使用；会话的空闲时限与硬时限在暂停期间照常计算，到时限或操作者关闭即按对应原因结束（idle_timeout / hard_limit / self_close）；不引入新协议帧、不新增断开原因（2026-11-30 主会话裁定）。

**跨接口复用规则**：握手前校验链（DK_001 → DK_002 → DK_003 → DK_004 → TERM_001 → shell 探测）在预检与握手中为同一实现，顺序与错误码映射固定；会话登记、帧泵、统一清理统一经 TerminalSessionHost（I-12 / I-13 / I-14）；容器内交互通道一律经 ExecPty 适配为终端模块句柄形态后才登记会话，不得把 dockerx 的 ExecHandle 直接交给终端模块（4.4.5）；握手守卫与 WS 传输适配复用终端模块导出能力（D-23）；shell 探测结论每次重新计算、不缓存（D-19）。

**幂等语义**：预检无副作用（只读复核 + 一次固定短命令探测，不改变容器内内容，可重复调用）；连接=新会话（重开终端即重新预检 + 新会话，无断点续接）；清理幂等（重复回收无害——终端模块统一清理 + 适配句柄 Kill 幂等，4.4.5）。

#### 4.4.5 领域事件与集成

无 MQ、无领域事件（单机单体，R-09）。无仓储契约（零持久化）。**进程内契约（非 SQL）**：

```
// dockerx：DockerGateway 扩展（SDK 唯一 daemon 交互出口；R-08——exec 命令为编译期字面量）
DockerGateway {
  InspectContainer(id string) (ContainerDetail, error)   // 实况复核：ID / 名称 / 映射态 / 默认用户 / 启动时间（State.StartedAt——断开归因区分重启用，D-22）
  ProbeShell(ctx, id string) (shell string, err error)    // bash → sh；均不可用→ErrNoShell；通道失败→ExecError（.Reason 原文）
  AttachShell(ctx, id, shell string) (ExecHandle, error)  // 建立交互通道（exec + TTY + TERM=xterm-256color）
}
ExecHandle {                                             // 容器内交互通道（dockerx 原生形态——非终端模块句柄形态，须经 ExecPty 适配）
  Read(p []byte) (n int, err error)                      // 容器内输出（TTY 原始字节，无多路复用头）；通道结束 → io.EOF
  Write(p []byte) error                                  // 键入字节
  Resize(cols, rows uint16) error                        // exec resize
  Inspect() (running bool, exitCode int, err error)      // exec 实况（SDK ContainerExecInspect）：是否仍在运行 / 退出状态——Kill 复核与 Wait 取状态用
  Close() error                                          // 关闭读写流（仅作收尾；终止 exec 会话须经 ExecPty.Kill，不得以 Close 代替）
}
ErrNoShell    // 哨兵 → DK_033
ExecError     // 原文载体 → DK_034（data.reason）

// 本模块服务层：句柄适配——把 ExecHandle 适配为终端模块 PtyHandle 形态（Read / Write / Resize / Kill / Wait；2026-11-30 主会话裁定以该形态为准）
ExecPty {
  Read(p []byte) (n int, err error)      // 直通 ExecHandle.Read
  Write(p []byte) error                  // 直通 ExecHandle.Write
  Resize(cols, rows uint16) error        // 直通 ExecHandle.Resize
  Kill() error                           // 终止该 exec 会话并关闭流（ExecHandle.Close 并入收尾）；幂等
  Wait() error                           // 等待容器内进程退出、取得退出状态并关闭流（ExecHandle.Close 并入收尾）
  ExitStatus() (code int, ok bool)       // 适配器自有方法（非 PtyHandle 形态）：Wait 取得的退出状态，供本模块归因说明与运行日志读取
}
ErrExitStatusUnavailable   // Wait 哨兵：退出状态无法取得（cause = container_not_found / exec_gone / daemon_unavailable）

// 跨模块 OHS：终端会话治理（terminal 域提供；已登记，见 api-terminal.md v1.3 §4.1.4）
TerminalSessionHost {
  CountByUser(ctx, userID int64) (current, limit int)                    // 并发预检（与主机终端合并计数）
  AdmitExternal(ctx, actor WsActor, meta HostedMeta, handle PtyHandle) (*Session, error)
                                                                         // 登记受治理会话：原子配额 CAS + 建立审计（meta.AuditProfile 指定动作码）
  Attach(ctx, sess *Session, conn WSConn) error                           // ready 首帧（含 meta.Target）+ 帧泵 + 读循环
  Abort(ctx, sess *Session, reason string)                                 // 升级失败路径的对称回收（I-13）
}
HostedMeta {
  Kind        string    // "container"
  TargetID    string    // containerId
  TargetName  string    // 容器名
  Shell       string    // bash | sh
  RunUser     string    // 容器默认用户
  AuditProfile         // {ActionOpened, ActionClosed, ObjectType}——本模块审计动作码与对象类型
  ClassifyEnd func(readErr error) (reason, cause string)                  // 通道结束归因（D-22：target_gone / self_close / network_error）
}
```

> 代码块措辞注（2026-12-01 Gate 1 I-04）：上方 `Attach` 行注释中的「meta.Target」指 ready 帧的 `target` 对象——由 HostedMeta 的 Kind / TargetID / TargetName / Shell 四字段经终端模块 Attach **组装**而成，HostedMeta 并无名为 Target 的独立字段（组装关系见 api-terminal.md 3.4「ready 帧 data.target」行）。本代码块与 api-terminal.md §4.1.4 逐字一致（Gate 1 字节级核验），故不在单侧改动措辞；如需订正由两文档同步进行。

**句柄适配语义（ExecHandle → 终端模块 PtyHandle；2026-11-30 主会话裁定后补全）**

> 终端模块 PtyHandle 形态为 `Read / Write / Resize / Kill / Wait`（api-terminal.md v1.3 §4.1.5；Kill=终止，Wait=收割防孤儿，I-02）。dockerx 的 ExecHandle 为 `Read / Write / Resize / Inspect / Close`——**两者形态不同**（本节原文「ExecHandle 满足终端模块 PtyHandle 形态」不成立，已订正）。裁定：以终端模块 PtyHandle 形态为准，本模块提供服务层适配器 ExecPty 补齐 Kill / Wait、并把 ExecHandle.Close 并入二者的收尾，再把适配器交给 `TerminalSessionHost.AdmitExternal`；终端模块只看到 PtyHandle 形态，不感知 exec 语义（api-terminal.md D-12 ②）。

| PtyHandle 方法 | 适配落法 | 语义 |
|----------------|----------|------|
| Read(p) | 直通 ExecHandle.Read | 容器内 TTY 原始输出；通道结束返回 io.EOF（命令行退出 / 容器被停止·重启·删除 / Kill 关闭了流）；输出不更新空闲计时（终端模块口径） |
| Write(p) | 直通 ExecHandle.Write | 键入字节；空闲续期由终端模块在 input 帧层完成，适配器不参与 |
| Resize(cols, rows) | 直通 ExecHandle.Resize | 经 exec resize 同步容器内终端尺寸；exec 已结束时 daemon 拒绝，错误由终端模块忽略 |
| Kill() | 终止 exec 会话 → 关闭流 → ExecHandle.Close 收尾 | 见下「Kill 语义」 |
| Wait() | 等待进程退出 → 取退出状态 → 关闭流 → ExecHandle.Close 收尾 | 见下「Wait 语义」 |
| （ExecHandle.Close） | 并入 Kill / Wait 的收尾，不对外暴露 | 适配器不得被绕过直接 Close——只关流不保证容器内进程退出，残留进程违反 I-13 |

**Kill 语义**（终止该 exec 会话并关闭流；幂等）：

- **幂等**：同一会话上重复调用结果一致——首次调用执行「终止 + 关闭流」，其后一律为空操作并返回 nil。覆盖：Abort 与统一清理先后各调一次；通道结束路径与清理路径并发调用（适配器内部串行化）；Wait 已返回后再调。
- **exec 已结束**（命令行已退出，或容器已停止 / 重启 / 删除——exec 实例随容器消亡）：无可终止对象，视为已终止，空操作返回 nil。
- **终止手段**：关闭劫持连接（daemon 随之收回该 exec 的终端会话，容器内 shell 及其子进程随之退出）→ 经 ExecHandle.Inspect 复核已不在运行。
- **无法确认已终止**时返回非 nil 并如实记录，不虚构「已终止」。两种情形：①复核发现仍在运行（进程忽略挂断信号的极端情形）——落码时须以实机验证「关闭劫持连接后容器内 shell 确实退出」，并约定复核仍在运行时的补终止手段（实现约定，设计阶段不改代码）；②容器处于暂停态——进程被冻结、挂断信号要到恢复后才生效，流已关闭但 Inspect 仍报运行中，该进程随容器恢复或停止时结束。
- **返回值**只供调用方（终端模块统一清理 / Abort）记运行日志：非 nil 不中断后续清理（注销会话 → 释放配额 → 断开审计；与终端模块 I-02 清理幂等同口径）。
- Kill 不触发断开归因：原因由清理触发方给定（idle_timeout / hard_limit / panel_session_invalid / protocol_error / self_close），D-22 的 ClassifyEnd 只在通道自行结束时调用。

**Wait 语义**（等待容器内进程退出并取得退出状态）：

| 情形 | Wait 的行为与返回 | 退出状态（ExitStatus） |
|------|------------------|------------------------|
| 命令行正常退出（exit / 进程自行结束） | 流结束（Read 得 io.EOF）→ Inspect 取 Running=false 与 ExitCode → 关闭流 → 返回 nil | ok=true，如实记录（含非 0） |
| 容器被停止 / 重启（容器仍存在，进程被 daemon 终止） | 流先结束。exec 实例尚可查询 → 记录状态 → 返回 nil；exec 实例已不可查询 → 关闭流 → 返回 ErrExitStatusUnavailable（cause=exec_gone） | 前者 ok=true（通常非 0，如 137）；后者 ok=false |
| 容器被删除 | exec 实例随容器消亡，无状态可取 → 关闭流 → 返回 ErrExitStatusUnavailable（cause=container_not_found）；**不伪造退出状态 0** | ok=false |
| 容器被暂停 | 进程冻结而未退出，流不结束——Wait **持续阻塞、不返回、不报错**，直至恢复后进程退出、容器被停止 / 删除、或 Kill 被调用（暂停不是断开情形——D-22；时限到期或操作者关闭时的清理先经 Kill 结束会话，Wait 随之立即返回） | — |
| daemon 不可达（流已结束但 Inspect 失败） | 返回 ErrExitStatusUnavailable（cause=daemon_unavailable） | ok=false |
| Kill 之后调用 | 立即返回（进程已被终止）：状态可取则记录并返回 nil，不可取则关闭流并返回 ErrExitStatusUnavailable（cause 按实况取 container_not_found / exec_gone / daemon_unavailable） | 视能否取得 |
| 重复调用 | 返回与首次一致的结果（结果缓存，不重复查询）；并发调用串行化 | 同首次 |

- Wait 的返回值**不参与断开原因判定**（原因由 ClassifyEnd 复核容器实况给出，D-22）、不写入审计（审计 detail 口径不变）；非 nil 仅记运行日志。
- 调用顺序约定：清理路径须**先 Kill 后 Wait**——命令行仍在运行时直接 Wait 会阻塞至其自行退出（终端模块落码提醒，F 节第 6 条）。

**断开归因的输入（ClassifyEnd，D-22；2026-11-30 批4 复核后补）**：

- **会话建立时间**=AttachShell 成功返回时本模块记录的时刻（与 daemon 同主机时钟，无跨机偏差），由 ClassifyEnd 闭包持有——不新增 HostedMeta 字段，上方代码块与 api-terminal.md §4.1.4 保持逐字一致。
- **容器实况与启动时间**取自 `InspectContainer`（State 与 State.StartedAt）；只在通道自行结束时复核一次（D-22 的①②③按顺序判定）。
- **ClassifyEnd 返回的 cause 取值**（运行日志与排障用；不入 closed 帧、不入审计 detail）：`container_not_found` / `container_not_running` / `container_restarted` / `started_at_unavailable`（→ 均归 target_gone）、`shell_exit`（→ self_close）、`daemon_unavailable`（→ network_error）。

关联域调用（出站）：`TerminalSessionHost.*`（terminal OHS，进程内单向——被调用契约已登记于 api-terminal.md v1.3 §4.1.4；本模块传入的句柄为上述 ExecPty 适配器）；`AuditService.Record`（经终端模块两段审计口径间接写入，R-03）；无其他出站。被调用契约：无（本模块仍为消费终模块，1.5）。

## 5. 模块清单汇总

### 5.1 对外服务清单（HTTP/WS 接口）

| 服务（接口） | 消费方 | 契约要点 |
|-------------|--------|---------|
| GET /docker/daemon/status | 前端容器页（唯一消费方） | 即时探测结论 + 未装/不可达区分（D-01） |
| GET /docker/container/list | 前端容器页 | 全量投影 + 筛选 + Compose 归属 + 权威动作面（D-02） |
| GET /docker/container/logs + WS /docker/container/logs-follow | 前端容器页 | 尾部 500 行 + 实时跟随（D-03 双通道） |
| GET /docker/container/stats | 前端容器页 | CPU/内存单次快照（D-07） |
| POST /docker/container/{start,stop,restart,pause,unpause,delete} | 前端容器页（admin） | 矩阵守卫 DK_004 + 权威动作面（D-04）；delete 无 force（I-04/I-05） |
| POST /docker/container/create（v1.1） | 前端容器页（admin，创建容器 Dialog） | 逐项校验 DK_019~022 + 镜像缺失自动拉取（复用 pull 通道）+ 创建后即读实况（D-09〔容器创建〕） |
| GET /docker/image/list + POST /docker/image/{pull,delete} | 前端镜像页 | 拉取同步终态（D-05）；引用约束 DK_006（D-08） |
| POST /docker/image/build（v1.4 补登） | 前端镜像页（admin，构建镜像 Dialog） | 本机按目录 Dockerfile 构建（D-24）：DK_001 dir 校验 / DK_012 tag 校验 / DK_017 失败含日志尾部 / 成功返回 imageId+tag+log；审计 image_built；不推送仓库 |
| GET /docker/volume/list + POST /docker/volume/delete | 前端卷页 | 数据销毁确认；被挂载 DK_008 |
| GET /docker/network/list + POST /docker/network/delete | 前端网络页 | 预定义网络 DK_011；被接入 DK_010 |
| POST /docker/volume/create / network/create（v1.1） | 前端卷页 / 网络页（admin，创建 Dialog） | 名称 / 驱动等参数校验，daemon 拒绝透传 DK_024 / DK_025（D-10〔卷·网络创建〕） |
| GET /docker/compose/list + POST /docker/compose/{up,down,restart} | 前端 Compose 页 | label 聚合 + locatable 判定 + 并发互斥（D-06）；定位失败兜底（I-06） |
| POST /docker/compose/create / delete（v1.1 / v1.2） | 前端 Compose 页（admin） | 创建=YAML 校验 DK_026 + 项目名白名单 + 落盘根 + autoUp（D-11〔Compose 项目创建〕）；删除=compose down + 仅删面板落盘根下的项目目录（D-16） |
| GET /docker/compose/logs + WS /docker/compose/logs-follow | 前端 Compose 页 | 项目聚合日志双通道（D-03 同口径） |
| GET /docker/app/list / logs（v1.2） | 前端「应用」页签（admin+readonly） | 落盘根扫描与容器实况合并，零持久化（D-13）；应用日志经 compose logs 通道 |
| POST /docker/app/{create,service,delete,site}（v1.2） | 前端「应用」页签（admin） | 创建=渲染单服务编排 → 落盘 → up（D-13 / D-14）；启停重启（D-17）；删除=compose down + 删目录（D-17）；建站=site-mgmt 反向代理（D-14） |
| GET /docker/container/terminal-check（v1.3） | 前端容器页（admin，容器终端窗口打开前） | 预检：运行态复核 → 并发预检 → shell 探测；失败原因走 HTTP 包络对用户可见（D-20）；预检与终端通道握手请求均计入 panel-core 全局访问频次（api-panel-core.md v3.2 D-P24，超限 HTTP 429） |
| WS /docker/container/terminal-connect（v1.3） | 前端容器页（admin，容器终端窗口） | 容器内终端通道：终端握手守卫 → 握手校验 → 容器内交互通道 → 受治理会话（D-18 / D-23；帧协议零新增） |
| 中间件 AuthRequired / CsrfGuard / RequirePerm（权限键见 3.3） / DaemonGuard | （复用+本模块） | account-auth 提供（DaemonGuard 为本模块业务前置，顺序见 3.1） |
| AuditService.Record | （出站调用） | 操作审计写入（R-03，D-09） |
| TerminalSessionHost（CountByUser / AdmitExternal / Attach / Abort） | （出站调用，v1.3） | terminal 域会话治理 OHS：会话登记、合并计数、帧泵、统一清理、开合两段审计（被调用契约已登记——api-terminal.md v1.3 §4.1.4 / D-12；本模块传入句柄为 ExecPty 适配器，4.4.5） |

本模块无对外 OHS 服务契约——服务消费终模块（1.5：无其他业务模块依赖；**v1.3 修订**：原「terminal 二期为预期方向」已落地为「本模块消费 terminal 会话治理」，方向相反）。

### 5.2 SQL 清单

**无**——本模块零持久化（D-10）：五类对象均为 daemon/label 实况投影，无任何 SQLite 表读写（domain-model.md 存储映射说明「docker-mgmt→无表」）；操作审计落库由 account-auth 的 AuditRepository 承载（非本模块 SQL）。**v1.3 无变更**：容器内终端同为零持久化（会话为终端模块内存态，终端内容不留存）。

### 5.3 DDL

**无**——零持久化（同 5.2；本模块不新增任何表，面板库 schema 无变更）。**v1.3 无变更**：本轮未使用任何迁移编号。

## 6. 更新记录

### 6.1 变更记录

| 版本 | 日期 | 变更类型 | 变更摘要 | 目标节号 |
|------|------|---------|---------|---------|
| v1.3 | 2026-11-30 | 增量（interface_added / enum_value_added / rule_added） | v0.7 迭代 C7 D3（PRD v1.3 / D1 三文档 v1.3 级联）：新增 2 端点（GET /docker/container/terminal-check 预检 + WS /docker/container/terminal-connect 容器内终端通道，均 admin；模块端点 35 → 37——按接口表实数：v1.0 24 + v1.1 创建类 4 + v1.2 面板应用与 Compose 删除 7；v1.2 记录原写「24→31」漏算 v1.1 的 4 个，已订正为「28→35」）；DK_033~034 + 复用 TERM_001/TERM_006；跨模块消费终端会话治理 OHS（TerminalSessionHost——被调用契约须在 api-terminal.md 登记，跨模块待同步；**同日已登记**：api-terminal.md v1.3 §4.1.4 / D-12）；terminal 域枚举增补值（terminal_identity_source +container_exec、terminal_end_reason +target_gone，枚举池与 api-terminal.md 待同步；**同日**：api-terminal.md v1.3 已登记；**聚合同步后**：枚举池 04-business-enum.md 已增补）；审计动作 +2（container_terminal_opened / container_terminal_closed）；设计决策 D-18~D-23；不变量 I-10~I-14；零 DDL / 零迁移 / 零新配置键；关闭 prd-docker-mgmt.md 待对齐-9①~⑤。**2026-11-30 二次收尾（不升版本；批4 在 api-terminal.md v1.3 登记托管会话后的同步）**：①4.4.1 / 4.4.4 的 ready 帧样例补全 limits 的 idleWarnSeconds / pasteConfirm，4.4.4 补 idle_warning 帧样例；②4.4.5 句柄改为 ExecPty 适配语义（Kill / Wait 语义与幂等、容器停止 / 删除 / 暂停时 Wait 的返回），删除「ExecHandle 满足 PtyHandle 形态」的不实表述；③被调用契约登记状态全文改为已登记；④预检与握手请求计入 panel-core 全局访问频次（api-panel-core.md v3.2 D-P24，RATE_LIMITED 以引用方式登记）；⑤D-22 / 3.4 / 4.4.4 注明归因只在通道自行结束时触发，新增待裁决 1 项（容器暂停不自行结束通道，文末增量 v1.3 节 F 第 7 条）。**2026-11-30 三次收尾（不升版本）**：主会话裁定该待裁决取「暂停不断开」——D-22 / 3.4 / 4.4.4 改为正式口径（暂停期间终端暂时无响应、恢复后可继续使用，空闲时限与硬时限照常计算；target_gone 触发情形收窄为容器被停止或删除），文末增量 v1.3 节 F 第 7 条由待裁决改为口径记录；**2026-11-30 四次收尾（不升版本）**：D-22 补重启区分规则——容器仍在运行时比对启动时间与会话建立时间，晚于即判为承载对象被重启 → target_gone（相等或取不到从严）；target_gone 不细分取值，细分文案由前端按清单实况给出（3.4 / 4.4.4 / 4.4.5 / 文末增量 v1.3 节 E·F）；**2026-11-30 五次收尾（不升版本）**：聚合同步后一致性扫描发现 3.3 权限矩阵与 5.1 对外服务清单缺 v1.1 的 4 条与 v1.2 的 7 条（仅 26 条），已补齐为 37 条并与接口表、PageSpec 逐项一致；3.1 路径格式 / HTTP 方法两行的资源集与计数订正（原仅列 v1.0）；枚举增补值已入池，相关「待入池」表述更新；M1~M5 复跑全部通过 | 4.4 / 3.3 / 3.4 / 文末「增量 v1.3」节；二次收尾：1.5 / 3.1 / 3.2 / 3.4 / 4.4 / 5.1 / 6.1 / 文末增量 v1.3 节；三次收尾：1.3（D-22）/ 3.4 / 4.4.4 / 4.4.5 / 文末增量 v1.3 节；四次收尾：1.3（D-22）/ 3.4 / 4.4.4 / 4.4.5 / 文末增量 v1.3 节；五次收尾：3.1 / 3.3 / 3.4 / 5.1 / 6.1 / 文末增量 v1.2 节 A / 增量 v1.3 节 F·H；**2026-12-01 Gate 1 订正（不升版本）**：文档头输入行（指针）/ 1.4 / 4.3.4 / 4.4.5 注记 / 文末增量 v1.3 节 B·F **代码对齐订正（不升版本，2026-12-01）**：错误码表「说明」列的用户可见文案逐字对齐 backend/internal/errcode 现行消息（提交 c9312a3 文案净化 + v0.7 新增码；语义注记、data 字段与行为约定全部保留）；契约与行为零变化|
| v1.4 | 2026-12-21 | interface_added（文档口径补登）+ rule_added | **B5 文档同步（D0 §1.2）：v0.8.0 已发布能力补登（镜像本机构建）**（保留既有设计）：①**interface_added +1**——POST /docker/image/build（文档口径端点 37→38：GET 12 / POST 23 / WS 3）；②D-24（dir/tag 校验、600s 超时、20 万字符日志截断、响应 `{imageId, tag, log}`、失败 DK_017 `{reason, log}`、审计 image_built、不推送仓库）；③DK_001 / DK_012 / DK_017 适用范围补注；常量 +镜像构建超时/日志上限；4.2.4 详情、5.1、3.3 权限键映射（docker.view / docker.manage / terminal.use）；④**B5 裁定（app-mgmt 待复核-7 联动）**：确认不新增对外 HTTP compose pull 动作——`docker compose pull` 仅作为进程内 ComposeRunner 能力供 app-mgmt 升级调用（4.3.5 已登记），compose_action 枚举池不含 pull；⑤**已登记**：`image_built` 审计码已登记 api-account-auth.md §3.4 字典（前端 AUDIT_ACTION_TEXT 已同步）；D1 三文档未单列镜像构建子模块 | 1.2 / 1.3（D-24）/ 1.4 / 1.5 / 3.1 / 3.3 / 3.4 / 4.2.4 / 4.2.5 / 5.1 / 6.1 |
| v1.4（Gate 1 订正，不升版本；B5 文档同步） | 2026-12-21 | rule_added（文档口径订正） | **Gate 1 订正（05-reports/gate1-v081-B5-2026-12-20.md，用户裁定 2026-12-21）**：W-08 现况描述旧守卫名 RoleRequired → RequirePerm（权限键见 3.3）（1.5 / 3.1 / 3.2 / 5.1）；W-06 3.3 权限键映射读组路径段笔误订正为 `GET /docker/*`；W-02 `image_built` 已登记 api-account-auth.md §3.4 字典（前端 AUDIT_ACTION_TEXT 已同步）（D-24 / 3.4 / 6.1 原待复核注记更新）；W-07 输入指针补 prd-docker-mgmt.md v1.4；零接口 / 零错误码 / 零 DDL / 零枚举变更 | 1.5 / 3.1 / 3.2 / 3.3 / 3.4 / 5.1 |
| v1.4（Gate 2 订正，不升版本） | 2026-12-21 | rule_added（文档措辞订正） | **Gate 2 订正（05-reports/gate2-v081-2026-12-20.md，用户裁定 2026-12-21）**：W-09——6.1 v1.4 行第⑤项标题「⑤待复核」按正文订正为「⑤已登记」（`image_built` 审计码已登记 api-account-auth.md §3.4 字典，前端 AUDIT_ACTION_TEXT 已同步；D1 三文档未单列镜像构建子模块）；接口 / 错误码 / 枚举 / DDL 零变更 | 6.1 |
| v1.3（Gate 1 订正注记，不升版本；B3 I-05 消费方注记） | 2026-12-21 | rule_added（消费方注记） | Gate 1 订正落实（05-reports/gate1-v081-B3-2026-12-20.md，用户裁定 2026-12-21）：**I-05**——增量 v1.2 B 请求与响应 /docker/app/site 说明行补消费方注记：site-mgmt `sitesvc.CreateSite` 新增可选 `webServer` 字段（缺省 nginx），本模块建站联动未传该字段，行为不变、消费方零改动（提供方 api-site-mgmt.md v3.6 §F）；接口 / 字段 / 错误码 / 枚举零变更 | 增量 v1.2 B |
| v1.2 | 2026-11-23 | 增量 | 宝塔式重组 D3（ADR-033）：新增 /docker/app/{list,create,service,logs,delete,site} 与 /docker/compose/delete 共 7 个接口（28→35 端点；**2026-11-30 订正**：原写「24→31」，漏算 v1.1 新增的 4 个创建类端点）；DK_028~032；compose/list 条目增 panelManaged 并纳入零容器项目；dougong.app 标签仅「应用」创建通道注入（修订 D-11〔Compose 项目创建〕）；D-13~D-17；审计动作 +5；**2026-11-30 订正**：本版 7 个端点此前未登记进 3.3 权限矩阵与 5.1 对外服务清单，已补齐 | 文末「增量 v1.2」节 A~E；订正：3.3 / 5.1 |
| v1.1 | 2026-11-22 | 增量（interface_added / rule_added） | 创建类能力增量 D1（BA/AA/FL v1.1 级联，d0-clarification-docker-mgmt-create-2026-11-21.md 五项拍板）：①interface_added ×4：POST /docker/container/create（D-09〔容器创建〕：逐项校验 DK_019~022+镜像缺失自动拉取复用 pull 通道+SDK Create+Start+创建后即读实况）、POST /docker/volume/create（D-10〔卷·网络创建〕：名称/驱动，daemon 拒绝透传 DK_024）、POST /docker/network/create（D-10〔卷·网络创建〕：名称/驱动/子网网关可选，透传 DK_025）、POST /docker/compose/create（D-11〔Compose 项目创建〕：YAML 校验 DK_026 带行号+项目名白名单+落盘根 /opt/dougong-compose/ 防逃逸+目录已存在 DK_027+autoUp 复用项目级互斥+up 失败不回滚落盘+⚠️A22 归属标签注入）；端点 24→28（GET 9 / POST 17 / WS 2；**2026-11-30 订正**：原游离记录写「22→26（POST 15）」，与 v1.0 的 24 端点基数不符）；②enum_value_added/rule_added：DK_019~027 九码接力（D-12）；D-09~D-12 四项设计决策（其中 D-09~D-11 与 v1.0 原始行编号重复，见 1.3 编号重复说明）；审计动作常量 +4（container_created/volume_created/network_created/compose_project_created）；③零台账投影哲学不变（新建对象即时进实况清单）；⚠️A22 归属标签预埋供 app-mgmt 容器化应用（跨模块消费方登记见 api-app-mgmt.md v1.1）；④关闭 prd v1.1 待对齐（校验器选型 go-yaml/落盘根常量/容器创建校验细则均 D-09~D-11 落定）；无旧版 DDL 变更（零持久化不变） | 1.3（D-09~D-12）/ 3.4 / 4.1.4 / 4.2.4 / 4.3.4；本行原游离于 6.3 之后，2026-11-30 并回本表；**2026-11-30 订正**：本版 4 个创建类端点此前未登记进 3.3 权限矩阵与 5.1 对外服务清单，已补齐（3.3 / 5.1） |
| v1.0 | 2026-11-14 | initial | 首次生成：24 个端点（22 HTTP：GET /docker/{daemon/status, container/{list,logs,stats}, image/list, volume/list, network/list, compose/{list,logs}} 9 查询 + POST /docker/{container/{start,stop,restart,pause,unpause,delete}, image/{pull,delete}, volume/delete, network/delete, compose/{up,down,restart}} 13 写；2 WS：/docker/{container,compose}/logs-follow——读=admin+readonly / 写=admin+CSRF）+ 2 个进程内网关契约（DockerGateway SDK 通道 / ComposeRunner CLI 参数数组通道；零持久化：无表/无 DDL/无 SQL）+ 18 错误码（DK_001~018）+ 复用 account-auth 码族（AUTH_001/002/003/008）+ 6 枚举引用（三个容器枚举 D2 已定稿，无新增；compose_action 池行依据补注承载形态）+ 13 个审计动作常量 + 11 项设计决策（D-01 即时探测+细节透传、D-02 全量筛选+权威动作面、D-03 日志双通道+WS 帧协议、D-04 矩阵服务端守卫、D-05 拉取同步终态、D-06 Compose 动词端点+locatable+并发互斥、D-07 单次快照、D-08 daemon 拒绝归一、D-09 审计非同事务、D-10 零持久化、D-11 不透明引用寻址）；关闭 prd-docker-mgmt.md 待对齐-1~-8 全部八项；无旧版对比 | — |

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

> 表格排列说明（2026-11-30）：6.1 变更记录表按版本新 → 旧排列（v1.3 / v1.2 / v1.1 / v1.0）；v1.1 行原游离于本节之后、未入表，已并回。

## 增量 v1.2（2026-11-23）：宝塔式重组 D3——面板应用与 Compose 生命周期

> 依据 baota-restructure-design-2026-11-23.md 第五、六、八章。本节是权威增量。

### A. 新增接口（7 个；模块端点 28 → 35）

> 计数订正（2026-11-30）：本标题与 6.1 的 v1.2 记录行原写「24 → 31」，未计入 v1.1 新增的 4 个创建类端点（container / volume / network / compose 的 create）；按接口表实数订正为 28 → 35。
>
> 回填说明（2026-11-30）：本节 7 个端点已补入 3.3 权限矩阵与 5.1 对外服务清单（此前仅见于本节与 PageSpec）——app/list、app/logs 为 admin+readonly（GET，CSRF 不适用），其余 5 个 POST 为 admin + CSRF。

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /docker/app/list | GET | admin+readonly | 面板应用清单：落盘根扫描（编排文件解析）与容器实况合并；零持久化 |
| /docker/app/create | POST | admin | 创建应用：名称 / 端口前置校验 → 渲染单服务编排 → 落盘 /opt/dougong-compose/{名称}/docker-compose.yml → compose up -d |
| /docker/app/service | POST | admin | 应用启停重启：start=compose up -d、stop=compose stop、restart=compose restart |
| /docker/app/logs | GET | admin+readonly | 应用日志（compose logs 通道）；query name、tail（缺省 500，取值域 1~2000） |
| /docker/app/delete | POST | admin | 删除应用：compose down + 删除项目目录 |
| /docker/app/site | POST | admin | 应用建站：为应用创建反向代理站点，上游 127.0.0.1:{主机端口}（消费 site-mgmt 建站能力；**消费方注记（2026-12-21，v0.8.1 B3 Gate 1 订正 I-05）：site-mgmt `sitesvc.CreateSite` 新增可选 `webServer` 字段（缺省 nginx），本模块建站联动未传该字段，行为不变、消费方零改动（api-site-mgmt.md v3.6 §F）**） |
| /docker/compose/delete | POST | admin | 删除 Compose 项目：compose down + 删除面板落盘根下的项目目录 |

### B. 请求与响应

| 接口 | 请求 | 响应 data |
|------|------|-----------|
| app/create | name（必填，匹配 ^[a-z0-9][a-z0-9-]{0,63}$）、image（必填）、hostPort（必填，1~65535）、containerPort（必填，1~65535）、env?（[{key, value}]）、mounts?（[{source, target}]）、restartPolicy?（no / always / unless-stopped / on-failure，缺省 unless-stopped） | { name, workingDir, configFile, hostPort, state } |
| app/list | 无 | { items: [{ name, state, containers: [{containerId, name, state}], image, hostPort, containerPort, workingDir, configFile, siteLinked }], total, generatedAt }；state 取 docker_app_state（running / stopped / partial） |
| app/service | name（必填）、op（必填，start / stop / restart） | { name, op } |
| app/logs | query name（必填）、tail? | { project, lines }（沿 compose/logs 形状，project=应用名） |
| app/delete | name（必填） | { name, deletedDir: true } |
| app/site | name（必填）、domains（必填，非空数组） | 沿 app-mgmt 建站联动的响应形状（siteId 等） |
| compose/delete | project（必填） | { project, deletedDir: boolean }——目录位于面板落盘根下为 true；面板外项目只停止、不删目录，为 false |

**compose/list（修订，响应形状向后兼容）**：条目增 panelManaged: boolean（项目目录位于面板落盘根下）；落盘存在但无容器的项目并入清单——containers 为空数组、workingDir 与 configFile 非空、locatable 为 true（可直接启动）。

**应用编排模板（面板生成，单服务）**：服务名 app；ports 绑定 127.0.0.1:{主机端口}:{容器端口}；environment / volumes 按请求；restart 按请求；labels 含 dougong.app={名称}。

### C. 新增错误码

| code | 标识 | HTTP 语义 | 说明 |
|------|------|---------|------|
| DK_028 | APP_NOT_FOUND | 不存在 | 应用不存在（可能已在面板外删除） |
| DK_029 | APP_NAME_INVALID | 参数错误 | 应用名格式非法（小写字母、数字、连字符，以字母或数字开头） |
| DK_030 | APP_OP_FAILED | 操作失败 | 应用操作失败（创建 / 启停 / 删除；data.reason 透传） |
| DK_031 | APP_PORT_IN_USE | 前置条件不满足 | 主机端口已被占用 |
| DK_032 | COMPOSE_DELETE_FAILED | 操作失败 | Compose 项目删除失败（data.reason 透传） |

应用重名复用 DK_027（项目已存在）。

### D. 审计动作（+5）

app_created / app_service_op / app_deleted / app_site_linked / compose_project_deleted（detail 不含环境变量值，脱敏口径沿 app-mgmt ⚠️A9）。

### E. 设计决策（增补）

| 编号 | 决策 | 理由 |
|------|------|------|
| D-13 | 面板应用零持久化：清单由落盘根扫描与容器实况合并而成，不建表 | 沿 D-10〔零持久化，v1.0 原始行〕；事实源在文件系统与 daemon |
| D-14 | 应用的主机端口只绑 127.0.0.1，经建站对外暴露 | 与 Python / Node 项目「只监听本机、经建站对外」口径一致；直接对外暴露走创建容器或手写 Compose |
| D-15 | dougong.app 归属标签仅由「应用」创建通道注入；「新建 Compose 项目」不再注入（修订 D-11） | 标签语义收窄为「面板应用」，与手写 Compose 项目可区分 |
| D-16 | compose/list 并入落盘根目录扫描；compose/delete 仅删除落盘根下的项目目录 | 修复零容器项目不可见；不触碰面板管理范围外的目录 |
| D-17 | 应用「停止」用 compose stop（保留容器），「删除」用 compose down 并删目录 | 停止后可快速再启动；删除才做清理。ComposeRunner 动词白名单相应新增 stop |

## 增量 v1.3（2026-11-30）：v0.7 迭代 C7 D3——容器内终端

> 依据 d0-clarification-v0.7-iteration-2026-11-30.md §1.3 C7、prd-docker-mgmt.md v1.3（FR-25 / FR-26）与 D1 三文档 v1.3（S-63 容器内终端；BA 附录B.2 终端行）。本节是权威增量；正文 1.2 ~ 1.5 / 3.1 ~ 3.4 / 4.4 / 5.1 ~ 5.3 / 6.1 已同步。实现形态取证：backend/internal/adapter/dockerx（SDK 网关，无 exec 能力——需扩展）、backend/internal/service/terminal（会话注册表 Registry、RunLifecycle 统一清理 Session.close、帧协议）、backend/internal/api/terminal（TerminalHandshakeGuard、gorilla↔WSConn 适配 wrapConn 为包内未导出）、backend/internal/api/dockermgmt（dockerWsGuard 仅放行 admin+readonly 的日志跟随）。**2026-11-30 二次收尾（不升版本）**：批4 已在 api-terminal.md v1.3 登记托管会话（D-12、§4.1.4、I-09）；本节 A / B / C / E / F / G / H 与正文 1.5 / 3.1 / 3.2 / 3.4 / 4.4 / 5.1 / 6.1 同步——ready 帧样例补全、idle_warning 帧样例、ExecPty 适配语义、握手访问频次、登记状态。

### A. 新增接口（2 个；模块端点 35 → 37）

> 计数口径订正（2026-11-30）：v1.2 的变更记录行与增量小节标题原写「24 → 31」，未计入 v1.1 新增的 4 个创建类端点（container/volume/network/compose 的 create），已订正为 28 → 35；v1.1 游离记录行的端点数同批订正为 24 → 28。按接口表实数：v1.2 后为 35，本次新增 2 个后为 37。

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /docker/container/terminal-check | GET | admin | 容器内终端预检：运行态复核 → 并发预检 → shell 探测（bash → sh），不建立会话；失败原因走 HTTP 包络对用户可见；预检与终端通道握手请求均计入 panel-core 全局访问频次（api-panel-core.md v3.2 D-P24，超限 HTTP 429） |
| /docker/container/terminal-connect | WS | admin | 容器内终端通道：终端握手守卫（Origin → Cookie 会话 → admin）→ 握手校验 → 容器内交互通道（docker exec + TTY，经 ExecPty 适配为终端模块 PtyHandle 形态）→ 登记为终端模块受治理会话 |

### B. 请求与响应

| 接口 | 请求 | 响应 data |
|------|------|-----------|
| terminal-check | query `containerId`（必填，不透明引用） | `{containerId, name, state:"running", shell:"bash"｜"sh", runUser, concurrent:{limit:5, current}, generatedAt}` |
| terminal-connect | 握手 query `containerId`（必填） | 升级后首帧 `ready`：`{sessionId, identity:{source:"container_exec", runUser}, limits:{maxConcurrent:5, idleTimeoutSeconds:1800, hardLimitSeconds:28800, idleWarnSeconds:300, pasteConfirm:{maxLines, maxChars}}, target:{kind:"container", id, name, shell}}`；其后 `output`（data=Base64）、`idle_warning`（`{remainingSeconds, thresholdSeconds:300, idleTimeoutSeconds:1800}`——空闲剩余 ≤ 300s 时每个空闲周期至多一帧）与 `closed`（`{reason, closedAt, durationSeconds}`）帧。**2026-11-30 二次收尾**：limits 补入 idleWarnSeconds 与 pasteConfirm（终端模块 v1.2 字段，对托管会话逐项下发——api-terminal.md v1.3 I-09；原样例漏列），补 idle_warning 帧样例 |

**握手与预检的失败码**（两端点共用同一校验链，顺序固定）：DK_001（containerId 为空）→ DK_002（daemon 不可用）→ DK_003（容器不存在）→ DK_004（非 running 态；data=`{currentState, action:"terminal", allowedActions}`）→ TERM_001（并发上限；data=`{limit:5, current}`）→ DK_033（无可用 shell）/ DK_034（执行通道失败；data.reason）。握手另含 AUTH_001/002/003/008（守卫层）与 TERM_006（建立审计失败）。握手拒绝以 HTTP 状态 + 包络上线（升级前仍是 HTTP 语义，状态映射沿既有 wsStatus：DK_002→503、AUTH→401/403、TERM_001 / TERM_006 / DK_033 / DK_034 及其余 DK_→400（2026-12-01 Gate 1 补点名复用码）。两端点请求另可能被 panel-core 全局访问频次管控拒绝：HTTP 429 + `Retry-After` + 包络 RATE_LIMITED（api-panel-core.md v3.2 D-P24，在校验链之前发生；预检侧由全局拦截器提示，握手侧按既有握手失败分流呈现——4.4.4，2026-11-30 二次收尾补入）。

### C. 新增错误码

| code | 标识 | HTTP 语义 | 说明 |
|------|------|---------|------|
| DK_033 | CONTAINER_NO_SHELL | 拒绝 | 容器内未找到可用的 shell（bash / sh 均不存在，如精简镜像）；不建立会话 |
| DK_034 | CONTAINER_EXEC_FAILED | 操作失败 | 容器内执行通道建立失败（exec 创建 / 启动被拒或超时；data.reason 透传；半成品会话已回收） |

复用 terminal 码族：TERM_001（并发上限，与主机终端合并计数）、TERM_006（建立审计写入失败 → 拒绝建立）；复用 panel-core 跨模块公共错误码 RATE_LIMITED（HTTP 429，访问频次超限——以引用方式登记，api-panel-core.md v3.2 D-P24）。

### D. 审计动作（+2）

container_terminal_opened / container_terminal_closed（category=security，object_type=container_terminal_session，object_id=sessionId；detail 不含终端内输入输出）。

### E. 设计决策（增补 D-18~D-23；本表为摘录，权威定义见 1.3 设计决策表）

| 编号 | 决策 | 理由 |
|------|------|------|
| D-18 | 容器内终端消费终端模块会话治理（跨模块 OHS）：会话 / 注册表 / 时限 / 帧协议 / 清理 / 审计归 terminal；与主机终端共用注册表合并计数；交互通道经 ExecPty 适配为终端模块句柄形态后登记（被调用契约已登记于 api-terminal.md v1.3 §4.1.4） | D0 C7「沿用终端模块」；避免两套治理漂移 |
| D-19 | shell 探测 bash → sh，服务端权威、每次重新探测；请求参数仅 containerId，无任意命令执行面 | 探测命令本身即可用性验证；无缓存保证与实况一致 |
| D-20 | 预检与连接分设两端点 | 浏览器读不到 WS 握手失败的错误体，预检走 HTTP 包络使失败原因可见 |
| D-21 | 终端入口可用性=running ∧ admin，不入 supportedActions | list 契约对只读用户不泄露角色相关动作面 |
| D-22 | 断开归因（通道自行结束时触发）：复核容器实况 → target_gone / self_close / network_error；容器仍在运行时比对容器启动时间与会话建立时间，启动时间晚于会话建立即判为「承载对象被重启」→ target_gone（相等或取不到 → 从严 target_gone）；容器被暂停不作为断开情形——暂停期间终端暂时无响应、恢复后可继续使用，空闲时限与硬时限照常计算 | 「容器被停掉 / 重启」与「命令行退出」对用户是不同事实（重启后的容器复核时已在运行，须比对启动时间才能区分）；暂停不另立断开原因 |
| D-23 | WS 传输与帧协议零新增（帧类型集合与主机终端完全相同，含 idle_warning 与 ready 帧 limits 全量字段）；ready 帧增可选 target；交互通道经 ExecPty 适配 | 防御路径与主机终端完全一致 |

### F. 跨模块同步（api-terminal.md v1.3 已登记；枚举池已增补——2026-11-30 聚合同步后更新状态）

> 批4 已于 2026-11-30 在 api-terminal.md v1.3 登记本模块提出的消费关系（托管会话 D-12、被调用契约 TerminalSessionHost §4.1.4、不变量 I-09、枚举增补值 container_exec / target_gone、ready 帧可选 target、传输层复用实现约定、上下文映射修订）。下列第 1~5 条保留为登记记录并标注状态；第 6 条为二次收尾新增；第 7 条为同日裁定后的正式口径记录（原待裁决已关闭）；第 8 条为批4 复核后的补正。本批次不修改 api-terminal.md。

1. **被调用契约**——✅ 已登记（api-terminal.md v1.3 §4.1.4 / D-12）：terminal 域对外 OHS「终端会话治理」`TerminalSessionHost { CountByUser / AdmitExternal / Attach / Abort }`，把外部交互句柄（PtyHandle 形态）登记为受治理会话，并接受托管方指定的审计动作码与断开归因函数；注册表与主机终端共用（合并计数）。代码块签名与本模块 4.4.5 一致（仅 4.4.5 的首行注释由「须登记」改为「已登记」）。
2. **枚举增补值**——✅ 已登记并已入池（api-terminal.md v1.3 登记取值；枚举池 04-business-enum.md 于 2026-11-30 聚合同步时增补）：`terminal_identity_source` += `container_exec`；`terminal_end_reason` += `target_gone`。
3. **帧协议**——✅ 已登记（api-terminal.md v1.3 D-12 ⑥ / 3.4 业务常量「ready 帧 data.target」）：ready 帧 data 增可选 `target` 对象（仅托管会话携带）；其余帧不变，且终端模块 v1.2 的 idle_warning 帧与 ready 帧 limits 的 idleWarnSeconds / pasteConfirm 对托管会话逐项适用（I-09）。
4. **传输层导出**——✅ 已登记为实现约定（api-terminal.md v1.3 §4.1.5「实现约定」：WS 连接适配与升级器构造须可被 docker 模块复用、docker 侧不得复制帧泵、TerminalSessionHost 由 terminal 的 Service 实现并经 main 装配注入；设计阶段不改代码）。
5. **上下文映射修订**——✅ 已修订（api-terminal.md v1.3 1.5 / 5.1）。
6. **句柄形态（二次收尾新增；✅ 已由 api-terminal.md v1.4 同步，三项均落地——2026-12-01 Gate 1 订正状态）**：按主会话裁定，以终端模块 PtyHandle 形态（Read / Write / Resize / Kill / Wait）为准，本模块以 ExecPty 适配器提供句柄（4.4.5）。原「待 terminal 文档同步」的三处已在 api-terminal.md v1.4 落地：①§4.1.4「形态对齐提醒」的过渡建议「Kill→Close、Wait→Close 后返回 nil」已作废，改为 ExecPty 适配语义（Kill=终止 exec 会话并关闭流；Wait=等待容器内进程退出并取得退出状态、无法取得时返回非 nil）；②§3.2 依赖表已改为「经服务层 ExecPty 适配后满足」；③§4.1.4 代码块首行注释已改为「已登记」。两点落码注意（清理路径先 Kill 后 Wait；Wait 返回非 nil 只记日志、不中断清理）亦已由 api-terminal.md §4.1.4「被调用方约定」承载。两文档契约代码块保持逐字一致（Gate 1 已核），本条无遗留。
7. **容器暂停与终端断开（正式口径；2026-11-30 主会话裁定，原待裁决已关闭）**：口径为「容器暂停期间终端暂时无响应，恢复后可继续使用」；会话的空闲时限与硬时限在暂停期间照常计算，到时限或操作者关闭即结束；**容器被暂停不作为断开情形**，`target_gone` 的触发情形收窄为「容器被停止或删除」——暂停不归入 target_gone（容器被重启的区分见第 8 条）。依据：暂停只冻结容器内进程，交互通道不会自行结束（4.4.5 Wait 语义「容器被暂停」行），强制「暂停即断开」需 terminal 新增按承载对象终结会话的跨模块契约——裁定不新增。本条不引入新协议帧、不新增断开原因；暂停期间界面不额外提示「已暂停」（现有机制在终端窗口打开期间取不到该状态，PageSpec 5.9 登记为已知局限）。已同步：D-22 / 3.4 / 4.4.4、BA 2.2.3.2 与附录 B.2、AA 2.2.8 / 2.2.8.2、PRD FR-26 与异常场景、FL 2.1.2.8 与口径-5、admin / readonly PageSpec。
8. **断开归因的重启区分（2026-11-30 批4 复核后补，同日四次收尾）**：D-22 原写「容器仍在运行 → self_close」；容器被重启后交互通道结束、复核时容器已在运行，会被误归为「命令行退出」。补区分规则：仍在运行时比对容器启动时间（InspectContainer 的 State.StartedAt）与会话建立时间（AttachShell 成功时刻，ClassifyEnd 闭包持有），启动时间晚于会话建立即判为「承载对象被重启」→ target_gone；相等或启动时间取不到 → 从严归入 target_gone。target_gone 不细分取值——closed 帧不变、不新增枚举值，细分文案（已停止 / 已重启 / 已删除）由前端按重拉后的容器清单实况给出（admin PageSpec 5.9）；HostedMeta / TerminalSessionHost 代码块未变，terminal 文档无需同步。已同步：D-22 / 3.4 / 4.4.4 / 4.4.5、文末本节 E。

### G. 迁移 / 配置 / DDL 结论

**无迁移**：容器内终端为内存态会话（归终端模块会话注册表），面板侧不留存任何状态，终端内容不入库——本轮 docker-mgmt 未使用迁移编号。**无新配置键**（会话限额沿 ADR-023 编译期常量；探测超时 10s 为编译期常量；粘贴确认阈值与访问频次阈值为终端模块 / panel-core 的配置键，本模块仅引用）。**无 DDL**。

### H. 机械自检记录（M1~M5，2026-11-30 实跑）

| # | 自检项 | 结果 | 说明 |
|---|--------|------|------|
| M1 | 章节结构完整 | 通过 | 1.1~1.5 / 3.1~3.4 / 4.1~4.4 / 5.1~5.3 / 6.1~6.3 齐全；第 2 章（跨聚合根设计）不适用——本模块无聚合根，1.5 已注明 |
| M2 | 接口路径三段式 | 通过 | 接口表 37 条路径全部为 `/docker/{resource}/{action}`；v1.3 新增 2 条（terminal-check / terminal-connect）符合。**2026-11-30 复跑**：3.3 权限矩阵与 5.1 对外服务清单展开后均为 37 条，与接口表逐项一致（矩阵此前仅 26 条，已补齐 v1.1 的 4 条与 v1.2 的 7 条）。文中 `/docker/app/*`、`/docker/{container,compose}/logs` 为书写缩略，非接口 |
| M3 | 枚举引用有定义 | 通过 | 引用的 8 个枚举标识全部在 04-business-enum.md 有定义、池内无重复标识、取值逐值一致。**2026-11-30 复跑（聚合同步后）**：v1.3 增补值 `terminal_identity_source += container_exec`、`terminal_end_reason += target_gone` 已入池，原「值级 2 处待入池」已关闭 |
| M4 | 占位符残留 | 通过 | 按 d3 分册 M4 的关键词清单逐词检索（「按需填写」占位、待办类英文标记等），0 命中 |
| M5 | 变更记录 | 通过 | 6.1 含 v1.3 行（2026-11-30，含同日多次收尾说明） |

> GL 逐条人工核查（CH / GL 清单）按 d3 分册归 Gate 1 由 validation 执行，本节只记录机械自检。
