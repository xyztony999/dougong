# 斗拱面板 Web 终端（terminal）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v1.5 |
| 状态 | 稳定 |
| 最后更新 | 2026-11-30（v1.5 断开归因口径统一〔主会话裁定，以 api-docker-mgmt.md D-22 为准〕：target_gone 触发情形为「承载对象被停止、重启或删除」——本模块只定义归因框架〔已不在运行 → target_gone；仍在运行时由承载方判定会话期间是否被重启：是 → target_gone，否 → self_close；复核失败 → network_error〕，判定由承载方经 HostedMeta.ClassifyEnd 提供，契约代码块不变；D-12 / 1.5 / 4.1.1 中 4 处被调用契约交叉引用由 §4.1.5 订正为 §4.1.4。v1.4 定稿同步〔api-docker-mgmt.md v1.3 定稿，主会话裁定〕：①被调用方约定改为「以本模块 PtyHandle 形态为准、docker 侧经 ExecPty 适配器提供句柄」——Kill 幂等 / Wait 语义 / 清理先 Kill 后 Wait / Wait 返回值不参与归因与审计；②target_gone 口径收窄为「承载对象被停止或删除」（v1.5 已统一为「被停止、重启或删除」）——容器暂停不结束交互通道、不算断开触发，暂停期间终端无响应、恢复后可继续，空闲与硬时限照常计算；③握手请求计入 panel-core 全局访问频次（D-P24；主机终端与容器内终端通道同口径）；④代码块首行注释改为已相互登记；⑤文档头「接口规约」按 go-vue3 现状订正。端点数不变、零 DDL、零配置键变更、零新增枚举标识与错误码。v1.3 跨模块同步：登记 docker-mgmt 容器内终端对本模块会话治理的消费——托管会话 D-12、被调用契约 TerminalSessionHost、枚举增补值 container_exec / target_gone、ready 帧可选 target） |
| 输入 | prd-terminal.md v1.4（完备性复检通过：G 5/5、T 适用 4/4、N 4/4；v1.1 增量输入 d0-clarification-v0.7-iteration-2026-11-30.md 批4 B3/E2；v1.2 增量输入：同报告 C7 容器内终端——会话治理由本模块承载；v1.3 增量输入：主会话裁定——容器暂停不算承载对象消失；v1.4 增量输入：api-docker-mgmt.md v1.3 定稿〔ExecPty 适配语义、F 节 6/7 条〕；v1.5 增量输入：主会话裁定——断开归因以 api-docker-mgmt.md D-22 为准〔承载对象被停止、重启或删除 → target_gone〕）、**api-docker-mgmt.md v1.3（定稿：§4.4 / §4.4.5 容器内终端、TerminalSessionHost 消费方契约与 ExecPty 适配语义、文末增量 v1.3 节 F——v1.3 登记、v1.4 按定稿同步）**、**api-panel-core.md v3.2（D-P24 访问频次管控——引用，本模块不定义限流码；terminal.paste_confirm_lines / _chars 两配置键登记于其 §3.4）**、domain-model.md v1.11（terminal 域：1 聚合根 terminal_session 内存态 + 2 内嵌值对象）、d0-clarification-terminal.md、D1 三文档（BA v1.4 / AA v1.2 / FL v1.2） |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3；**2026-11-30 订正**——本格原写「无激活技术栈（ACTIVE_STACKS 为空）——按通用 REST/JSON 契约设计」，与 profile 已激活 go-vue3 的现状不符）；认证=HttpOnly Cookie 会话（R-02，WS 握手级鉴权复用 R-18）；鉴权=RBAC 两角色边界矩阵（ADR-018，本模块 admin 专属）；路径沿项目三段式 `/terminal/{resource}/{action}`（G1-08）、读 GET、写经握手后的 WebSocket 帧（D-01，无 POST 接口）；**零持久化**（D0 拍板：无表、无 DDL、无 SQL；会话内存态断开即释放） |

## 1. 模块设计概述

### 1.1 业务背景及目标

Web 终端是斗拱面板 M6 里程碑模块、全面板安全暴露面最大的能力：为管理员提供浏览器内服务器 shell（xterm.js ↔ WebSocket ↔ 服务端 PTY），免去 SSH 客户端；以「复用安全基座 + 严格限流」为中心——握手复用面板会话与角色判定（R-18，readonly 整域拒绝 ADR-018）、每用户并发 5 / 空闲 30 分钟 / 单连接硬上限 8 小时（ADR-023 标准档）、面板会话失效联动断开（R-18 反向联动）；会话零持久化，断开即无痕，开合两端留安全审计（R-03 精神，D1 解释性决策）。服务对象：单机自托管的管理员（admin）——本模块无 readonly 可达面。**v1.3 增量（跨模块同步，2026-11-30）**：docker-mgmt 的容器内终端（v0.7 迭代 C7，api-docker-mgmt.md v1.3 §4.4）不另建一套会话逻辑，而是把「容器内交互通道」作为外部句柄登记为本模块的**托管会话**——与主机终端共用会话注册表（并发合并计数，同一管理员主机终端 + 容器终端合计不超过 5）、同一套空闲 / 硬时限 / 面板会话失效联动 / 统一清理 / 两段审计 / WS 帧协议（含 v1.2 的 idle_warning 与 ready 帧 limits 新字段）；容器内终端的入口、运行态校验、shell 探测与容器内交互通道归 docker-mgmt，本模块只提供会话治理（被调用契约 TerminalSessionHost，D-12）。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | 终端 WS 通道（握手准入 + 双向帧流 + 断开通知）、系统用户候选清单查询（指定身份）、会话生命周期自动管控（空闲/硬上限/面板会话失效联动/统一清理）；**v1.2：空闲临期预告（服务端 → 客户端 idle_warning 帧，D-10）、粘贴大文本确认的阈值下发与分片下发规则（D-11，确认动作为前端行为）**；**v1.3：托管会话治理——外部交互句柄（如 docker-mgmt 的容器内交互通道）经被调用契约 TerminalSessionHost 登记为受治理会话，与主机终端同一注册表、同一协议、同一时限（D-12）** |
| 本模块不做（接口边界） | ① ~~容器内终端——docker-mgmt 二期~~ **v1.3 修订：容器内终端的入口与容器侧校验归 docker-mgmt**（运行态校验、shell 探测、容器内交互通道、容器侧断开归因——api-docker-mgmt.md §4.4）；**本模块提供会话治理**（注册 / 时限 / 清理 / 审计 / 帧协议，D-12）；本模块不感知容器、不校验容器状态、不探测 shell；② 会话录制/回放——非目标；③ SFTP——file-manager；④ 多机终端——非目标（§4.2 单机）；⑤ 会话清单页面——非目标（PRD OUT-5）；⑥ 会话限流阈值配置——固定标准档非配置项（PRD OUT-6；v1.2 说明：粘贴确认阈值为配置文件键且非限流档位，与本条不冲突）；⑦ 认证/鉴权/审计本体——复用 account-auth（SessionAuthService.VerifyWs / AuditService.Record，本模块仅声明依赖）；⑧ 终端页面外壳与导航——panel-core；⑨ v1.2 新增 OUT：硬上限临期预告（维持不做，D-05）、粘贴确认的服务端强制（服务器不区分粘贴与键入，确认仅前端——D-11） |
| 与存储的关系 | **零持久化**：无表、无 DDL、无 SQL（D0 拍板；domain-model.md 存储映射说明「terminal→无表」）；terminal_session 为进程内对象，面板重启即全部消亡（I-04） |

### 1.3 设计决策

| # | 决策 | 理由 |
|---|------|------|
| D-01 | WS 消息协议=**JSON 文本帧 + data Base64**：客户端→服务端 `input`（键入字节）/`resize`（cols/rows）；服务端→客户端 `ready`（会话元信息，连接后首帧）/`output`（输出字节）/`closed`（断开通知：reason/closedAt/durationSeconds）。单帧 data 解码后 ≤16KB，超限或未知帧类型=协议违规断开（I-06） | JSON 帧可扩展且前端零二进制协议负担；Base64 承载 PTY 任意原始字节（控制字符/非 UTF-8 序列）不破坏 JSON 结构；ready 帧使前端获得 sessionId/身份/限额的权威值。**关闭 prd-terminal.md 待对齐-1** |
| D-02 | system_user 候选清单=**本模块直读系统实况**（SysUserDirectory 网关，/etc/passwd 语义经适配器，服务端过滤非交互 shell），不复用 file-manager /files/system-accounts 接口 | 跨模块 HTTP 自调用违背单体进程内协作惯例；两模块各自直读本机资源（与 monitoring gopsutil / service-mgmt dbus 同口径），零耦合；shell 过滤口径（排除 nologin/false/halt/shutdown 等）为本模块 D1 落定边界。**关闭 prd-terminal.md 待对齐-2** |
| D-03 | 断连检测=**WS 标准心跳**：服务端每 30s 发 ping，连续 2 次未收 pong 判 network_error 断开并走统一清理；孤儿进程回收随清理即时（进程组 Kill + Wait 收割） | WS 标准协议层探活，无需应用层心跳帧；30s×2 粒度覆盖浏览器崩溃/断网/休眠场景。**关闭 prd-terminal.md 待对齐-3** |
| D-04 | 输出通道=**每会话 256KB 环形缓冲**：高速输出（如 cat 大文件）超出消费速率时丢弃最旧数据并在恢复时发 `{type:"output", truncated:true}` 标记；不因输出洪峰断开连接、不重置空闲计时 | 背压策略保连接可用性优先（终端滚屏本就是丢弃式消费）；丢弃标记保呈现诚实。**关闭 prd-terminal.md 待对齐-4** |
| D-05 | 断开前预告：~~MVP 不做~~ → **v1.2 修订（D0 报告 B3，rule_changed）**：**空闲**临期预告纳入（D-10）；**硬上限**临期预告维持不做（到时直接断开，closed 帧如实反馈原因与时长） | v1.0 裁定「不做」的理由（D0/D1 未承诺、通道复杂度）在 B3 纳入后对空闲侧不再适用；硬上限为与活跃无关的绝对时限，操作者无法通过操作续期、只能重连，预告价值低于空闲侧，维持不做。**prd-terminal.md 待对齐-5 状态回填（v1.1）：空闲=已纳入（本修订），硬上限=不做** |
| D-06 | 审计口径分建立/断开两段：**建立审计失败→拒绝建立会话**（TERM_006，回收已 spawn 的 PTY，root shell 不容无痕开）；**断开审计失败→运行日志兜底**（断开既成事实不可回滚，继续完成清理），成功路径两段各恰好一条（I-07） | 建立是可前置拒绝的守卫点（PRD N2 从严）；断开与 service-mgmt D-06 同降级口径（不可回滚动作如实降级并日志兜底）。**关闭 prd-terminal.md 待对齐-6** |
| D-07 | 面板会话失效联动=**握手 VerifyWs + 存续期定时复核**（每 30s 对每条会话经 SessionAuthService.VerifyWs 只读复核，失效即联动断开 reason=panel_session_invalid）；已登记对 account-auth 的后续协作项：提供失效通知契约（订阅式）可消除复核延迟 | 单体进程内零新增契约即可满足 M5 验收（「面板会话过期后终端连接断开」，最大延迟 30s）；通知式联动为优化项非依赖项（account-auth api v1.1 无该契约，不越权变更他模块文档） |
| D-08 | 混合模式（MIXED）声明：terminal_session 为自管运行时对象（无外部同步源，R-09），不设 manage_mode 字段；无数据 CRUD 侧（建立/断开为生命周期动作非数据变更） | 分册 Step 2 默认混合模式；本模块无托管侧、无持久化数据写入侧 |
| D-09 | WS 握手安全=**Cookie 会话鉴权 + Origin 同源校验**：握手请求带 dg_session（浏览器 WS 自动携带同源 Cookie，SameSite=Strict 不阻同站升级请求）→ VerifyWs 鉴权 → 角色判定；帧层不设 CSRF（R-02 CSRF 面在 HTTP POST 表单，WS 连接自身已绑定会话且不可被跨站表单触发）；Origin 失败复用 AUTH_003 | R-18 逐字复用面板会话；浏览器 WebSocket API 不支持自定义头，Cookie 为唯一原生通道（account-auth D-01 契约兼容）；PRD 第五部分 R-02 行「D3 复核」落定 |
| D-10 | **空闲临期预告=服务端→客户端 `idle_warning` 帧（v1.2 新增，D0 报告 B3）**：生命周期扫描（10s tick，与空闲/硬上限判定同轮）对每条会话判定 `now ≥ lastActiveAt + IdleTimeout − IdleWarnThreshold`（剩余 ≤ **5 分钟**，IdleWarnThreshold 编译期常量=IdleTimeout/6）且本空闲周期未预告 → 发送一帧 `{type:"idle_warning", data:{remainingSeconds, thresholdSeconds, idleTimeoutSeconds}}`（服务端→客户端单向；不写 PTY、不混入 output 流、不重置空闲计时）；「本空闲周期未预告」由会话内瞬时标记 `idleWarned` 承载——**任意 input/resize 帧（TouchActivity）即将其清零**，故每个空闲周期至多一帧、续期后再次临近时重新预告；帧内 remainingSeconds 取发送时刻的整数秒（含 ≤10s 扫描误差）；预告**不改变** I-03 判定（到期仍 idle_timeout 断开）、不新增会话状态（idleWarned 为随活跃清零的通知去重标记，非状态机状态——PRD 第六部分辨析）；硬上限不预告（D-05）；预告丢失不影响断开语义（无重发）；审计：无（提示非事件）。ready 帧 limits 同步 +`idleWarnSeconds`（additive）供前端展示一致 | 实机痛点：空闲 30 分钟断开是「突然掉线」；在服务端判定（权威时间源）保证预告与断开判定同源同口径（前端自算倒计时会与会话真实剩余时间漂移）；至多一次用瞬时标记而非状态实现，满足 D0「不新增会话状态」；5 分钟取空闲上限六分之一——太早成噪音、太晚来不及操作（解释性决策）；与 output 流分离下发以免污染终端内容与 shell 语义 |
| D-11 | **粘贴大文本确认=前端拦截 + 阈值经 ready 帧下发 + 分片下发（v1.2 新增，D0 报告 E2）**：①阈值=`terminal.paste_confirm_lines`（默认 30）与 `terminal.paste_confirm_chars`（默认 4096），配置文件键、重启生效、0 表示该维度不设限（两键均 0 即关闭确认）；会话建立时随 ready 帧 `limits.pasteConfirm{maxLines, maxChars}` 下发（additive）。②**确认在浏览器端完成**：拦截终端组件的粘贴事件 → 统计行数（换行符数，CRLF 归一为 LF，非空内容行数=换行符数+1）与字符数（Unicode 码点数）→ 行数或字符数**任一大于**阈值（严格大于）且本会话未勾选「不再提示」→ 确认框 →「继续粘贴」后经终端组件的粘贴接口原样送入（保持 bracketed paste 等终端语义，内容不改写）；「本次会话不再提示」为浏览器端按终端会话（标签页）保存的开关，新建会话复位（作用域为解释性决策，prd 待对齐-7）。③**服务端零改动**：不新增客户端帧类型（仍仅 input/resize，I-06）、不区分粘贴与键入、不设服务端阈值（服务器无法可靠区分粘贴与快速键入；强制会破坏合法的大段输入）。④**分片下发规则（前端 sendInput）**：任意一次 onData 产出超过 `FrameDataLimit`（16KB，解码后）的输入，按 UTF-8 字节分片（每片 ≤16KB、不在多字节字符中间截断、保持顺序）逐片作为独立 input 帧连续发送——修复 v1.0 前端单帧直发致超 16KB 粘贴触发 protocol_error 断开的既有缺陷（frontend/src/stores/terminal.ts sendInput 注释「≤16KB 天然细粒度」与实况不符） | root shell 粘贴大段脚本贴错后果严重（D0 Q6 拍板「超阈值弹确认」）；阈值放配置文件（D0「配置文件可调」）且经 ready 帧下发——前端不读配置文件、以服务端下发值为唯一事实源（R-14 精神）；「任一维度」覆盖「一行超长」与「多行短命令」两类风险；前端强制即可（风险在浏览器侧误操作，不存在绕过收益——操作者本就拥有该 shell 的全部权限）；分片是确认功能的必要配套（否则确认后的大粘贴仍会被断开，交互自相矛盾） |
| D-12 | **托管会话=外部交互句柄登记为受治理会话（v1.3 新增，跨模块同步——api-docker-mgmt.md v1.3 §4.4 / D-18〔容器内终端〕）**：本模块对 docker-mgmt 提供进程内被调用契约 `TerminalSessionHost { CountByUser / AdmitExternal / Attach / Abort }`（完整签名见 4.1.4，与 api-docker-mgmt.md §4.4.5 逐字一致）：①**同一注册表、合并计数**——托管会话与主机终端登记于同一 TerminalSessionRegistry，并发上限 5 按 userId 对「主机终端 + 容器终端」合计生效（I-05 扩展；CountByUser 供消费方做并发预检，AdmitExternal 内的原子配额 CAS 为权威判定）；②**交互载体可替换**——会话的读写 / 尺寸 / 关闭经 PtyHandle 形态承载：主机终端=creack/pty，托管会话=消费方注入的外部句柄（docker exec 通道；**v1.4：docker 侧以服务层适配器 ExecPty 提供，形态以本模块 PtyHandle 为准，被调用方约定见 4.1.4**），本模块不关心句柄来源；③**同一协议、同一时限**——帧协议（D-01，**含 v1.2 的 idle_warning 帧与 ready 帧 limits 的 idleWarnSeconds / pasteConfirm**）、空闲 30min / 硬上限 8h / 面板会话失效联动 / 心跳 / 背压 / 协议违规断开对托管会话**逐项同样适用，无任何分支差异**（避免落码时两边分叉）；④**身份与断开原因增补**——identity.source 取 terminal_identity_source 增补值 `container_exec`（由消费方在 HostedMeta 中给定；本模块自己握手端点的 identitySource 参数不接受该值），断开原因增 terminal_end_reason 增补值 `target_gone`（触发情形=**承载对象被停止、重启或删除**——**v1.5 口径统一，主会话裁定以 api-docker-mgmt.md D-22 为准**；容器暂停只冻结进程、不结束交互通道，不算——v1.4 裁定：暂停期间终端无响应、恢复后可继续，空闲与硬时限照常计算。本模块只定义归因框架：承载对象已不在运行 → target_gone；仍在运行时由承载方按其规则判定会话期间是否被重启，判定为重启 → target_gone，否则 → self_close；复核失败 → network_error——判定由承载方经 HostedMeta.ClassifyEnd 提供，本模块只接收归因结果，见 4.1.4「归因框架与承载方义务」）；⑤**审计动作码可指定**——托管会话的开合审计经 HostedMeta.AuditProfile 指定动作码与对象类型（docker-mgmt：container_terminal_opened / container_terminal_closed），缺省为本模块码；两段审计口径（D-06）不变——建立审计失败即拒绝建立并回收句柄（TERM_006）；⑥**ready 帧可选 target**——托管会话的 ready 帧 data 增 `target:{kind, id, name, shell}`（承载对象，供标题呈现），主机终端无此字段；⑦**对称回收**——升级或 Attach 失败路径由 Abort 回收（关闭外部句柄、注销会话、释放配额、断开审计；幂等） | D0 C7「会话治理沿用终端模块」；一套注册表与协议保证「同一管理员同时打开的终端不超过 5 个」对主机与容器终端**总计**成立，并避免两套帧泵 / 时限逻辑随迭代漂移（v1.2 新增的空闲预告与粘贴确认若不随同源逻辑生效，容器终端会成为行为不一致的例外）；交互载体抽象为 PtyHandle 形态使本模块对句柄来源零感知（不引入 docker 依赖，单向依赖 docker-mgmt → terminal 不变）；审计动作码由消费方指定而非本模块硬编码容器语义（本模块不持有容器领域概念） |

### 1.4 领域对象总览

| 聚合根 | 域内对象/值对象 | 子流程 | 关联领域对象 |
|--------|---------------|--------|-------------|
| terminal_session（主数据类·内存态会话变体：无 CRUD 列表，建立/交互/断开三动作；**v1.3：含托管会话变体——外部交互句柄经 TerminalSessionHost.AdmitExternal 寄入，同一聚合同一注册表**） | 运行身份（内嵌值对象；v1.3 增 container_exec 取值——仅托管会话使用）、限流策略（域级固定值对象，ADR-023）、托管对象元数据（v1.3，仅托管会话携带：承载对象 / 审计动作码档位 / 断开归因函数——运行时字段，非持久化值对象） | —（空闲/硬上限判定为聚合内定时机制，domain-model.md 第四部分声明） | —（鉴权会话引用为运行时校验凭据非聚合 ID；system_user 为系统实况只读引用，见 domain-model.md 第五部分；**v1.3：托管会话的承载对象（如容器）为消费方传入的运行时元数据，本模块不持有其聚合 ID、不构成关联领域对象**） |

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| account-auth | 遵奉者 + OHS 消费 | WS 握手与存续期复核经 SessionAuthService.VerifyWs（R-18，只读验证）；审计经 AuditService.Record（security 类，D-06 两段口径）；readonly 拒绝复用 AUTH_008 边界语义（ADR-018） |
| system_user（本机系统实况） | 只读引用源 | SysUserDirectory 网关直读（D-02），非面板域对象、无 ACL 必要（R-09 零外呼） |
| PTY（本机，creack/pty） | 运行时载体 | PtyGateway 参数数组 spawn（R-08 禁 shell 拼接）；su 语义代启指定用户登录 shell、不代输密码（D1 落定） |
| panel-core | 消费其 HTTP 骨架 | `/terminal` 路由组挂载；入口面/外壳归 panel-core（R-10） |
| 前端终端页 + **docker-mgmt 容器内终端（v1.3）** | 消费方 | **前端终端页**：1 HTTP + 1 WS 端点（5.1）；**docker-mgmt 容器内终端**：经进程内被调用契约 TerminalSessionHost 消费会话治理（托管会话——D-12，契约签名 4.1.4），并复用本模块握手守卫与 WS 连接适配（实现约定见 4.1.5）；容器侧入口、校验与交互通道归 docker-mgmt（api-docker-mgmt.md §4.4），本模块零 HTTP 端点新增 |
| **docker-mgmt（v1.3）** | **被消费（进程内 OHS 提供）** | **本模块提供 TerminalSessionHost（§4.1.4/§5.1/D-12）**：CountByUser（并发预检，与主机终端合并计数）/ AdmitExternal（托管会话登记：原子配额 CAS + 建立审计，动作码由 HostedMeta.AuditProfile 指定）/ Attach（ready 首帧含 target + 帧泵 + 读循环）/ Abort（升级失败对称回收）；单向依赖 docker-mgmt → terminal；本模块不感知容器——断开归因（含「承载对象仍在运行时是否在会话期间被重启」的判定）由承载方经 HostedMeta.ClassifyEnd 提供（v1.5） |

> 跨聚合根设计（第 2 章）：不适用——本模块单聚合根（裁剪矩阵第 2 章「仅多聚合根模块」），对象级约束以不变量形式列于 4.1.1。

## 3. 应用/基础设施层设计

### 3.1 接口规范

| 项 | 规范 |
|----|------|
| 路径格式 | `/terminal/{resource}/{action}` 三段式；资源单数（user/session）；本模块含 1 个 HTTP 接口与 1 个 WebSocket 升级端点（connect 动作） |
| HTTP 方法 | 读=GET（options）；WS 端点=GET + `Upgrade: websocket`（握手即准入，见 D-09） |
| 响应格式 | HTTP 同全局 `{"code": 0, "message": "ok", "data": {...}}`；WS 握手拒绝=HTTP 4xx/5xx + 错误码 JSON（升级前仍是 HTTP 语义）；升级成功后按 D-01 帧协议 |
| 时间格式 | ISO-8601 UTC（公共约定）；closedAt 为断开时刻 |
| 认证 | 复用 account-auth：HttpOnly Cookie `dg_session`（握手级，R-18/R-02）；浏览器 WS 自动携带同源 Cookie |
| CSRF | HTTP GET 豁免；WS 端点豁免（D-09：握手会话鉴权 + Origin 同源校验替代，帧层无 CSRF 面） |
| 中间件链 | HTTP：AuthRequired → RequirePerm(terminal.use)（保留，仅内置 admin）；WS：TerminalHandshakeGuard（Origin 同源 → VerifyWs → 按保留权限 terminal.use 判定 → 准入编排，4.1.4）。**v1.3：docker-mgmt 容器内终端通道复用同一握手守卫（Origin 同源 → VerifyWs → terminal.use）**（api-docker-mgmt.md D-23；用户 2026-12-21 裁定 W-10：主机终端与容器内终端统一按保留权限 terminal.use，仅内置 admin） |
| 访问频次（v1.4） | 终端 WebSocket **握手请求**计入 panel-core 全局访问频次（api-panel-core.md v3.2 D-P24：WebSocket 仅握手 HTTP 请求计一次，升级后的帧不计；阈值 `ratelimit.global_per_minute`，默认每来源地址 600 次 / 分钟）——**主机终端的 /terminal/session/connect 握手与 docker-mgmt 容器内终端通道的握手（WS /docker/container/terminal-connect）及其预检（GET /docker/container/terminal-check）同口径**；握手超限时握手被拒（HTTP 429 + Retry-After + 包络 RATE_LIMITED），不产生会话、不占并发配额；浏览器读不到握手失败的错误体，前端按既有握手失败分流提示稍后重试；限流码与阈值归 panel-core，本模块不定义 |
| 用户类型标注 | 全部端点：admin（readonly 无界面入口 + 越界 AUTH_008 边界拒绝，ADR-018——本模块为全项目唯一 readonly 完全无功能模块） |

### 3.2 依赖与约束

| 依赖 | 类型 | 约束 |
|------|------|------|
| account-auth SessionAuthService.VerifyWs | OHS | 握手与 30s 存续期复核共用（R-18，只读不续期）；不得自建会话解析与角色判定 |
| account-auth AuditService.Record | OHS | 会话开合两段审计（D-06；建立失败拒建 TERM_006 / 断开失败日志兜底）；不得自建审计表 |
| 本机 PTY（creack/pty，PtyGateway） | 运行时载体 | spawn 一律参数数组（R-08 禁 shell 拼接）；指定用户=su 语义代启登录 shell、不代输密码；进程组 Kill+Wait 收割（D-03） |
| 系统用户实况（SysUserDirectory） | 只读数据源 | /etc/passwd 语义直读（D-02）；服务端过滤非交互 shell；不可用返回 TERM_007 |
| 配置 Terminal（terminal.paste_confirm_lines / terminal.paste_confirm_chars，v1.2） | 配置（配置文件载体，重启生效） | 粘贴确认阈值（D-11）：启动期一次性校验——须为非负整数（非法 fail-fast，与 config 包既有校验口径一致）；会话建立时经 ready 帧 limits.pasteConfirm 下发；0=该维度不设限；非限流档位（ADR-023 不受影响） |
| 外部交互句柄（PtyHandle 形态，v1.3） | 运行时载体（由消费方注入） | 托管会话的读写 / 尺寸 / 关闭载体——docker-mgmt 注入容器内交互通道（api-docker-mgmt.md §4.4.5：dockerx 原生 ExecHandle **经服务层 ExecPty 适配后满足** PtyHandle 形态——v1.4，主会话裁定以本模块 PtyHandle 形态为准；适配语义与本模块的被调用方约定见 4.1.4）；本模块只依赖 PtyHandle 形态、不依赖句柄来源（不引入 docker 依赖）；句柄不满足形态 → AdmitExternal 拒绝登记（TERM_004 语义，回收句柄） |
| docker-mgmt 容器实况（v1.3，仅经消费方归因间接使用） | 外部事实源（本模块不直接访问） | 托管会话断开归因（target_gone / self_close / network_error）由消费方 HostedMeta.ClassifyEnd 复核容器实况后给出，本模块不访问 docker daemon |
| panel-core | 框架 | 路由组挂载 `/terminal`；WS 升级透传；不得越界承载业务逻辑 |

### 3.3 权限模型

角色：admin / readonly（panel_role 固定枚举）；本模块无访客与 readonly 可达面（R-18 握手即拒）。

**端点权限矩阵**：

| 端点 | admin | readonly | CSRF |
|------|-------|----------|------|
| GET /terminal/user/options | ✓ | ✗（无界面入口 + AUTH_008 边界拒绝，ADR-018） | —（GET） |
| WS /terminal/session/connect | ✓ | ✗（握手角色判定拒绝，AUTH_008 附边界原因） | 豁免（D-09） |

数据权限规则：无行级隔离亦无集合共享——readonly 对本模块零可达；admin 仅能操作自己建立的会话（会话归操作者私有，无跨用户会话操作面，I-05 并发计数同口径）。**v1.3：并发计数按 userId 对主机终端与托管会话（容器内终端）合并统计**——上限 5 对两类终端合计生效；托管会话同样按保留权限 `terminal.use` 判定、仅内置 admin 可用（docker-mgmt 容器内终端与主机终端统一按 `terminal.use`，握手守卫同链——用户 2026-12-21 裁定 W-10）。

### 3.4 公共规范

**错误码**（TERM_ 前缀为本模块新增 7 个；鉴权/CSRF/越界复用 account-auth 码族）：

| code | 标识 | HTTP 语义 | 说明 |
|------|------|----------|------|
| 0 | OK | 成功 | — |
| TERM_001 | CONCURRENT_LIMIT | 拒绝 | 终端连接数已达上限，请先关闭既有会话——同操作者存续终端连接已达上限 5（ADR-023）；data=`{limit:5, current:5}`，提示先关闭既有会话 |
| TERM_002 | SYSTEM_USER_NOT_FOUND | 拒绝 | 指定的系统用户不存在（R-14 兜底校验） |
| TERM_003 | NO_LOGIN_SHELL | 拒绝 | 指定用户的 shell 不允许登录（nologin/false 等，D1 落定边界） |
| TERM_004 | PTY_SPAWN_FAILED | 失败 | 终端进程创建失败（系统资源不足等）；不产生会话对象、不占并发配额 |
| TERM_005 | VALIDATION_FAILED | 参数错误 | data.fields[] 逐字段错误（R-14：identitySource 枚举值/username 形态） |
| TERM_006 | AUDIT_UNAVAILABLE | 拒绝 | 审计服务不可用，已拒绝建立终端会话——建立审计写入失败→从严拒建（D-06，回收已 spawn 的 PTY） |
| TERM_007 | SYSTEM_USER_DIR_UNAVAILABLE | 失败 | 系统用户列表读取失败（候选清单接口，不返回虚构数据） |
| AUTH_001/002 | （复用） | 401 | 握手未登录/面板会话过期（VerifyWs 判定） |
| AUTH_003 | （复用） | 403 | 握手 Origin 非同源（D-09） |
| AUTH_008 | （复用）FORBIDDEN | 拒绝 | readonly 越界（ADR-018 整域禁用，附边界原因） |

**枚举**（均在 workspace/01-solution/04-business-enum.md 定义；本模块 2 枚举 D2 已定稿，D3 对 terminal_end_reason 增补 1 取值（protocol_error），**v1.3 再对两枚举各增补 1 取值（container_exec / target_gone——托管会话专用，已入池 04-business-enum.md〔2026-11-30 聚合同步〕，见本表备注）**，无新增枚举标识）：

| 枚举标识 | 取值 | 用途 |
|---------|------|------|
| terminal_end_reason | self_close \| idle_timeout \| hard_limit \| panel_session_invalid \| network_error \| protocol_error \| target_gone（v1.3 增补） | closed 帧 reason + 断开审计 detail.reason；protocol_error 为 D3 增补（协议违规断开：未知帧类型/超限帧，I-06——接口层防御路径，非 PRD 第六部分 5 类业务触发）；**target_gone 为 v1.3 增补（已入池 04-business-enum.md〔2026-11-30 聚合同步〕）：承载对象被停止、重启或删除（v1.5 口径统一，主会话裁定以 api-docker-mgmt.md D-22 为准：承载对象已不在运行 → target_gone；仍在运行时由承载方判定会话期间是否被重启，是 → target_gone、否 → self_close；容器暂停不结束交互通道，不算——v1.4 裁定），归因由消费方 ClassifyEnd 给出（D-12；docker-mgmt D-22）；主机终端不产生该值** |
| terminal_identity_source | panel_run_user \| specified_system_user \| container_exec（v1.3 增补） | 握手 identitySource 参数 + 会话运行身份载体（R-18 两分支）；**container_exec 为 v1.3 增补（已入池 04-business-enum.md〔2026-11-30 聚合同步〕）：托管会话（容器内终端）的运行身份来源，由消费方在 HostedMeta 中给定、会话 ready 帧 identity.source 回显（D-12）；本模块 /terminal/session/connect 握手端点不接受该值（TERM_005）** |
| panel_role | admin \| readonly | 权限模型角色（引用，account-auth 定稿） |
| audit_action / audit_result / audit_source | change \| security / success \| failure / web \| cli \| system | 会话开合审计类别/结果/来源（引用，account-auth 定稿；closed 事件 source 按 D-06 映射） |

**接口协议常量**（WS 帧类型与协议参数，非枚举池条目——纯传输协议无业务取值语义，与 account-auth「审计动作码非枚举池」同口径）：

| 常量 | 值 | 说明 |
|------|-----|------|
| frame_type | ready \| input \| resize \| output \| closed \| idle_warning（v1.2） | D-01 帧协议；ready=服务端首帧（会话元信息），input/resize=客户端帧，output/closed/idle_warning=服务端帧（idle_warning=D-10 空闲临期预告，服务端单向推送，无需客户端回执）；**客户端→服务端仍仅 input/resize 两类（I-06）**；**v1.3：帧类型集合对主机终端与托管会话（容器内终端）完全相同——docker-mgmt 容器内终端通道零新增帧类型（D-12）** |
| 单帧 data 解码后上限 | 16KB | 超限=协议违规断开（I-06） |
| 输出环形缓冲 | 256KB/会话 | D-04 背压；溢出丢弃最旧 + truncated 标记 |

**业务常量**（限流与调度参数，非枚举池条目）：

| 常量 | 值 | 说明 |
|------|-----|------|
| 每用户并发上限 | 5 | ADR-023 编译期常量（TERM_001） |
| 空闲超时 | 30min | ADR-023；以无操作者输入为准（input/resize 帧更新 lastActiveAt，服务端持续输出不重置——D1 从严口径） |
| 单连接硬上限 | 8h | ADR-023；=createdAt+8h，与活跃无关 |
| 生命周期扫描 tick | 10s | 空闲/硬上限判定精度 |
| 面板会话复核间隔 | 30s | D-07 联动断开最大延迟 |
| WS 心跳 | ping 每 30s，连续 2 次未答判 network_error | D-03 |
| 空闲预告阈值（v1.2） | 5min（= IdleTimeout / 6） | D-10：剩余时间 ≤ 该值时发 idle_warning 帧；每个空闲周期至多一次（idleWarned 标记随活跃清零）；编译期常量，不入配置；**v1.3：对托管会话同样适用（同一生命周期扫描，不区分会话来源）** |
| 粘贴确认阈值默认值（v1.2） | 行数 30 / 字符数 4096 | D-11：配置键 terminal.paste_confirm_lines / terminal.paste_confirm_chars 的默认值；行数或字符数任一**严格大于**阈值触发确认；经 ready 帧 limits.pasteConfirm 下发；判定在前端；**v1.3：托管会话的 ready 帧 limits 携带同一组值——容器内终端窗口复用同源前端逻辑，粘贴确认随之生效** |
| ready 帧 data.target（v1.3） | `{kind:"container", id, name, shell}` \| 缺省 | 托管会话的承载对象（D-12）：**仅托管会话携带**（由 Attach 按 HostedMeta 组装），主机终端 ready 帧无该字段；kind 为业务常量（当前仅 "container"）；供前端呈现标题（容器名）——本模块不解释其语义 |
| 非交互 shell 排除集 | nologin、false、halt、shutdown 及空 shell | D1 落定边界（候选清单服务端过滤 + TERM_003 判定共用） |
| 审计动作码 | terminal_session_opened / terminal_session_closed | action 列存此码，category=audit_action.security，object_type=`terminal_session`，object_id=sessionId；**v1.3：为缺省档位——托管会话的动作码与对象类型由消费方经 HostedMeta.AuditProfile 指定（docker-mgmt：container_terminal_opened / container_terminal_closed），未指定时取本组缺省码** |

**配置项（v1.2 新增；配置文件载体、重启生效——与 panel-core「配置文件类设置重启生效」口径一致，非面板化配置）**：

| 配置键 | 默认值 | 环境变量 | 说明 |
|--------|--------|---------|------|
| terminal.paste_confirm_lines | 30 | DOUGONG_TERMINAL_PASTE_CONFIRM_LINES | 粘贴内容行数阈值：行数严格大于该值触发确认；0=行数维度不设限；须为非负整数（启动校验，非法 fail-fast）；环境变量存在但不可解析或为负数时同样启动失败（错误信息含变量名、原始值与非负整数要求，A-T16 收紧——不再静默回退默认值；空串视为未设置） |
| terminal.paste_confirm_chars | 4096 | DOUGONG_TERMINAL_PASTE_CONFIRM_CHARS | 粘贴内容字符数阈值（Unicode 码点数）：严格大于该值触发确认；0=字符数维度不设限；须为非负整数；两键均为 0 即完全关闭粘贴确认；环境变量存在但不可解析或为负数时启动失败（口径同上行） |

v1.0 既有参数（并发 5 / 空闲 30min / 硬上限 8h / 心跳 / 帧上限 / 预告阈值）仍全部为编译期常量（ADR-023 固定标准档，PRD OUT-6 明示不做面板化配置）。

## 4. 聚合根详细设计

### 4.1 terminal_session（主数据类·内存态会话变体）

> Step 1 判定：有聚合根、有写操作（建立/断开）、状态=生命周期（活跃→断开·销毁）→ 主数据类；变体说明——无 CRUD 列表（PRD OUT-5）、无 options 集合管理、对象不持久化（I-04），接口形态=WS 通道三动作（connect 建立 / 帧交互 / 断开）。

#### 4.1.1 领域模型

**表结构组合**：无表（I-04 零持久化）。terminal_session 驻留进程内 TerminalSessionRegistry（并发安全 map + 定时扫描）；「仓储契约」为零持久化替代（4.1.5）。

**运行时字段清单**（进程内对象，非 DDL）：

| 字段 | 类型 | 说明 |
|------|------|------|
| sessionId | string | 会话标识（8 字节随机 hex）；审计弱引用 object_id 与日志定位 |
| userId | int | 操作者 panel_user.id（并发计数与私有归属口径，I-05） |
| panelSessionRef | 运行时凭据 | 面板会话引用（握手 Cookie 会话的复核凭据，D-07 30s 复核与失效联动触发源；非聚合 ID，见 domain-model 第五部分；Gate 1 W1 补列） |
| identity | 值对象 | `{source: terminal_identity_source, runUser: string}`；会话期内不可变（换身份=新建会话，D1 落定）；**v1.3：托管会话 source=container_exec（由消费方 HostedMeta 给定）** |
| createdAt | time | 建立时刻；hardDeadlineAt=createdAt+8h |
| lastActiveAt | time | 最近一次 input/resize 帧时刻（空闲判定锚点，D1 从严口径：输出不更新） |
| idleWarned | bool（v1.2） | 本空闲周期是否已发 idle_warning 的去重标记：发预告时置 true；任意 input/resize 帧（TouchActivity）清零。**瞬时通知标记，非会话状态**（不入状态机、不入审计、不持久化；D-10） |
| sourceIp / userAgent | string | 连接来源（审计 detail 载荷） |
| pty | PtyHandle | 运行时载体（进程组，R-08）；**v1.3：托管会话为消费方注入的外部句柄（同一 PtyHandle 形态——主机终端 creack/pty，容器内终端 docker exec 通道，D-12）** |
| wsConn | WSConn | 帧通道（心跳与背压绑定，D-03/D-04） |
| outBuf | ring 256KB | 输出环形缓冲（D-04） |
| hosted | *HostedMeta（v1.3） | **托管对象元数据**（仅托管会话非 nil；主机终端为 nil）：承载对象（Kind / TargetID / TargetName / Shell）、运行身份 RunUser、审计动作码档位 AuditProfile、断开归因函数 ClassifyEnd——形态见 4.1.4；**v1.5：ClassifyEnd 须由承载方实现完整的归因判定（承载对象已不在运行 → target_gone；仍在运行时按承载方规则判定会话期间是否被重启，是 → target_gone、否 → self_close；复核失败 → network_error），本模块不复核承载对象实况**；运行时字段，不持久化、不入审计明文（TargetID 随审计 object 定位可选携带，归消费方 AuditProfile 约定） |
| auditProfile | AuditProfile（v1.3） | 本会话开合审计使用的动作码与对象类型 `{ActionOpened, ActionClosed, ObjectType}`：**缺省为本模块码**（terminal_session_opened / terminal_session_closed / object_type=terminal_session，3.4 业务常量）；托管会话取 hosted.AuditProfile（docker-mgmt：container_terminal_opened / container_terminal_closed） |

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-01 | 三重准入：未经「鉴权（VerifyWs）→ 角色（admin）→ 并发（<5）→ 身份（合法且可登录）」全部通过的连接不存在 | TerminalHandshakeGuard 握手编排（AUTH_001/002 → AUTH_008 → TERM_001 → TERM_002/003/005） |
| I-02 | 同生共死：会话记录、PTY 进程、并发配额三者同时创建/同时销毁；清理幂等（重复清理无害）；PTY 不遗留孤儿（进程组 Kill+Wait 收割） | TerminalCleanupService 统一清理（TERM_004/006 时对称回收） |
| I-03 | 双阈值独立生效：idle=lastActiveAt+30min（仅输入刷新）与 hard=createdAt+8h（与活跃无关）任一先到即断；扫描 tick 10s 为判定精度 | TerminalLifecycleService 定时扫描 |
| I-04 | 零持久化：会话对象仅存进程内；面板重启即全部消亡（连接断开）；断开即无痕（无任何落库残留，开合事实由审计承载） | 结构保证（无表） |
| I-05 | 限额与归属：并发计数按 userId 全局累计（跨标签页/跨浏览器）；会话归建立者私有，无跨用户操作面。**v1.3 扩展：主机终端与托管会话（容器内终端）登记于同一注册表、合并计数——同一管理员两类终端合计 <5**（CountByUser 供预检、Admit/AdmitExternal 内原子 CAS 为权威判定） | Registry.CountByUser 计数（TERM_001；托管会话预检与登记同码） |
| I-06 | 帧协议完整性：仅接受 input/resize 客户端帧；未知类型或单帧解码后 >16KB=协议违规，立即断开（reason=protocol_error）。**v1.2：客户端帧类型不增（粘贴确认为前端行为）；前端对超 16KB 的单次输入按 UTF-8 字节分片为多帧连续发送（D-11）** | 帧解码层守卫 |
| I-07 | 可审计：每会话恰好 1 条 terminal_session_opened + 1 条 terminal_session_closed 审计记录；closed 由统一清理点唯一写入（含 reason/durationSeconds）；source 映射：opened=web，closed 的 self_close=web、其余（idle/hard/panel_session_invalid/network_error/protocol_error）=system。**v1.3 扩展：托管会话同样恰好 1 开 + 1 关，动作码与对象类型取会话 auditProfile（缺省为本模块码；docker-mgmt 为 container_terminal_opened / container_terminal_closed）；closed 的 target_gone 映射为 system** | TerminalAdmission/CleanupService 编排（D-06；v1.3 托管会话经 AdmitExternal / Abort 同链） |
| I-08（v1.2） | 空闲预告不改判定且至多一次：idle_warning 帧不更新 lastActiveAt、不延长/缩短任何时限；每个空闲周期（两次输入之间）至多一帧 idle_warning；到期判定仍严格按 I-03 执行 | TerminalLifecycleService 同轮扫描（idleWarned 标记随 TouchActivity 清零，D-10） |
| I-09（v1.3） | 托管会话与主机终端同治理、同协议：同一注册表（I-05 合并计数）、同一生命周期扫描（I-03/I-08）、同一清理点（I-02/I-07）、同一帧协议（D-01 全部帧类型含 idle_warning、ready 帧 limits 全部字段含 idleWarnSeconds/pasteConfirm）——会话治理逻辑不按「主机 / 托管」分支；本模块不感知承载对象（容器）语义，只消费 HostedMeta 的元数据与归因结果 | 结构保证（Attach / 生命周期扫描 / 清理对会话来源零判断）；差异只允许出现在 hosted 元数据（target、auditProfile、classifyEnd） |

**领域服务**：TerminalAdmissionService（握手准入编排 I-01 + 建立审计；**v1.3：+AdmitExternal——托管会话登记（原子配额 CAS + 以 auditProfile 动作码写建立审计），不 spawn、不校验容器侧**）、TerminalLifecycleService（10s tick：空闲/硬上限判定 + **空闲临期预告（v1.2：同轮扫描内先判到期断开、再对未到期且剩余 ≤ 阈值且未预告的会话发 idle_warning 并置 idleWarned）** + 30s 面板会话复核 + 30s 心跳，D-03/D-07/D-10；**v1.3：扫描对注册表内全部会话一视同仁，含托管会话**）、TerminalCleanupService（统一断开清理：closed 帧 → Kill PTY → 注销会话 → 释放配额 → closed 审计，I-02/I-07；**v1.3：托管会话的「Kill PTY」为关闭外部句柄（Kill/Wait 经 PtyHandle 形态调用），断开原因取消费方 ClassifyEnd 归因；+Abort——升级 / Attach 失败路径的对称回收**；**v1.4：句柄回收统一为先 Kill 后 Wait，Kill / Wait 返回非 nil 只记运行日志、不中断清理（被调用方约定见 4.1.4）**）、PtyGateway / SysUserDirectory（4.1.5 网关契约；仅主机终端使用）。

#### 4.1.2 状态模型

`活跃（内存态唯一存在态）→ 断开（终态=对象销毁，closed 无持久观察窗）`——7 类触发（terminal_end_reason；v1.3 +target_gone）：

| 触发 | reason | 判定方 |
|------|--------|--------|
| 客户端 close 帧 / 标签页关闭 | self_close | WS 标准关闭事件 |
| 空闲 30min 无输入 | idle_timeout | Lifecycle 扫描（I-03） |
| createdAt+8h 到期 | hard_limit | Lifecycle 扫描（I-03） |
| 面板会话失效（过期/登出/强制下线） | panel_session_invalid | 30s 复核（D-07） |
| 心跳 2×30s 未答（崩溃/断网） | network_error | 心跳探活（D-03） |
| 协议违规（未知帧/超限帧） | protocol_error | 帧解码守卫（I-06） |
| **承载对象消失（v1.3，仅托管会话；v1.5 口径统一）**：外部句柄**自行结束**时，承载对象已被停止、重启或删除；容器暂停只冻结进程、不结束交互通道，**不算**——暂停期间终端无响应、恢复后可继续，空闲与硬时限照常计算（v1.4 裁定） | **target_gone** | 承载方 HostedMeta.ClassifyEnd 归因（本模块只定义框架，主会话裁定以 api-docker-mgmt.md D-22 为准）：①承载对象已不在运行 → target_gone；②仍在运行 → 由承载方判定会话期间是否被重启，是 → target_gone，否 → self_close（docker 侧：比对容器启动时间与会话建立时间，相等或取不到时从严 target_gone）；③复核失败 → network_error；暂停不触发归因。本模块只接收归因结果（D-12）；归因只在通道自行结束时调用，清理路径（含 Kill）不触发 |

辨析：① 断开即销毁，无 closed 持久态——终态事实经 closed 帧（前端提示）+ terminal_session_closed 审计（account-auth 落库）留痕，与 account-auth session_status{expired,revoked} 落库语义的差异已在 PRD 第六部分辨析；② 并发配额占用/释放为计数语义非状态机；③ 「重连」恒为新建会话（重走 I-01 准入），无断点续接（无录制回放 OUT-2 推论）；④ 身份为建立时参数，会话期内无「切换身份」动作。**⑤ v1.2：空闲临期预告不构成状态**——会话仍只有「活跃」一个存在态，预告与否不影响断开触发；idleWarned 为通知去重标记（I-08）。**⑥ v1.3：托管会话不构成新状态机**——容器内终端会话是 terminal_session 的托管会话变体（外部句柄 + 同一套注册 / 时限 / 清理 / 审计），状态仍只有「活跃 → 断开」；target_gone 只是多一种断开原因，不产生「承载对象失效」之类的中间态（承载对象实况由消费方在通道结束时复核，本模块不跟踪）。无审批/驳回环节（PRD 第六部分末注）；无状态历史表（开合追溯经 audit_log）。

#### 4.1.3 子流程设计

无（空闲/硬上限/联动断开为聚合内定时机制与事件消费，无独立生命周期状态——domain-model.md 第四部分已声明）。

#### 4.1.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /terminal/user/options | GET | admin | 可指定系统用户候选清单（具备登录 shell） |
| /terminal/session/connect | WS（GET+Upgrade） | admin | 终端通道：握手准入 → 帧交互 → 断开（I-01/D-01） |

**接口详情**（请求/响应/校验）：

- **GET /terminal/user/options**：无参数。处理：SysUserDirectory 直读实况（D-02）→ 服务端过滤非交互 shell（排除集见 3.4 常量）。响应 data=`{items:[{name, uid, shell}], generatedAt}`（按 name 字典序升序；单机数十至数百条量级，全量不分页——service-mgmt D-02 同口径）；实况读取失败 → TERM_007（不返回虚构数据）。审计：无（只读候选）。
- **WS /terminal/session/connect**：query `{identitySource, username?}`。握手校验顺序（I-01）：① Origin 同源（失败 AUTH_003，D-09）→ ② VerifyWs 面板会话鉴权（AUTH_001/002）→ ③ 角色=admin（AUTH_008 附边界原因）→ ④ 参数校验：identitySource∈terminal_identity_source、specified_system_user 时 username 必填且形态合法（TERM_005；**v1.3：本模块握手端点只接受 panel_run_user / specified_system_user 两值——container_exec 仅由托管会话经 HostedMeta 给定，本端点传入按 TERM_005 拒绝**）→ ⑤ 并发判定 CountByUser(userId)<5（TERM_001，data={limit, current}；**v1.3：计数含托管会话**）→ ⑥ 指定身份：用户存在（TERM_002）+ shell 交互（TERM_003）→ ⑦ PtyGateway spawn（参数数组，R-08；失败 TERM_004，对称回收）→ ⑧ 建立审计 terminal_session_opened（security/web；detail={identitySource, runUser, sourceIp}；失败→Kill PTY→TERM_006，D-06）→ ⑨ 登记会话 + 101 升级成功。升级后服务端首帧：`ready`，data=`{sessionId, identity:{source, runUser}, limits:{maxConcurrent:5, idleTimeoutSeconds:1800, hardLimitSeconds:28800}}`（前端权威值）。**v1.2 additive**：limits +`idleWarnSeconds:300`（D-10）与 `pasteConfirm:{maxLines, maxChars}`（D-11，取自配置键 terminal.paste_confirm_lines / chars；前端以此为唯一事实源、不自行推断阈值）。路由注册顺序不变（端点零新增）。**v1.4：握手请求计入 panel-core 全局访问频次（D-P24，见 3.1「访问频次」行）——超限时握手被拒（HTTP 429），不产生会话、不占并发配额；docker-mgmt 容器内终端通道的握手与预检同口径。**
- **帧交互**：客户端 `input`（data=Base64 键入字节 → 写 PTY + 更新 lastActiveAt + 清零 idleWarned）/ `resize`（cols/rows → PTY 尺寸同步 + 更新 lastActiveAt + 清零 idleWarned）；服务端 `output`（PTY 输出 → Base64，缓冲背压 D-04）。校验：帧类型白名单 + 16KB 上限（I-06，违规即 protocol_error 断开）。**v1.2：服务端新增 `idle_warning` 帧**——生命周期扫描对「未到期、剩余 ≤300s、本空闲周期未预告」的会话发送一次，`{type:"idle_warning", data:{remainingSeconds:number, thresholdSeconds:300, idleTimeoutSeconds:1800}}`；该帧不写 PTY、不更新 lastActiveAt、不记审计；前端收到后呈现不抢占焦点的提示条，发送任意 input/resize 帧即续期并撤销提示（D-10）。**前端分片下发（D-11）**：单次输入超 16KB 时按 UTF-8 字节分片为多帧连续发送（每片 ≤16KB、不在字符中间截断），服务端逐帧照常处理。
- **断开**：任一触发（4.1.2）→ 服务端发 `closed` 帧 data=`{reason, closedAt, durationSeconds}` → WS 关闭 → TerminalCleanupService 统一清理（Kill PTY 进程组 → 注销会话 → 释放配额 → closed 审计 terminal_session_closed，detail={reason, durationSeconds}；source 按 I-07 映射；审计失败日志兜底不阻断清理，D-06）。客户端主动关闭（close 帧）走同一清理路径（reason=self_close）。**v1.3：托管会话走同一清理路径**——「Kill PTY」为关闭外部句柄（经 PtyHandle 形态，先 Kill 后 Wait；Kill / Wait 返回非 nil 只记运行日志、不中断清理，v1.4），断开原因可为由消费方 ClassifyEnd 归因的 target_gone（4.1.2；承载对象被停止、重启或删除，暂停不算——归因框架与承载方义务见本节末，v1.5），closed 审计动作码取会话 auditProfile。
- **被调用契约 TerminalSessionHost（v1.3 新增，docker-mgmt 容器内终端消费——非 HTTP 端点，进程内单向 docker-mgmt → terminal；完整签名以 api-docker-mgmt.md §4.4.5 为准，两边逐字一致）**：

```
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

  > 读法说明（不改变签名）：代码块与 api-docker-mgmt.md §4.4.5 逐字一致（含首行注释——两边已相互登记：提供方本节 §4.1.4、消费方 api-docker-mgmt.md §4.4.5，v1.4），其中注释里的「I-13」「D-22」指 **api-docker-mgmt.md** 的不变量（对称回收）与决策（断开原因归类）；「本模块审计动作码」站在消费方 docker-mgmt 的视角（即 container_terminal_opened / closed）。**签名中类型的本模块定义**：`WsActor { UserID int64; Role string; RawToken string }`（握手后身份——面板会话复核凭据，D-07）；`Session` = 4.1.1 运行时字段清单的 terminal_session 对象；`WSConn` = 4.1.5 帧通道契约；`PtyHandle` = 4.1.5 运行时载体契约（Read / Write / Resize / Kill / Wait）。**方法语义**：CountByUser 返回该 userId 当前存续会话数与上限（合并计数，供消费方在握手前预检并以 TERM_001 呈现）；AdmitExternal 不 spawn、不做任何容器侧校验，只做「原子配额 CAS → 以 meta 组装会话（identity.source=container_exec、runUser=meta.RunUser、hosted=meta、auditProfile=meta.AuditProfile）→ 建立审计（失败 → 关闭句柄 → TERM_006）」，配额已满 → TERM_001（句柄由调用方回收）；Attach 发送 ready 首帧并启动帧泵与读循环，直至会话终结；Abort 幂等回收已登记会话（关闭句柄 → 注销 → 释放配额 → 断开审计）。
- **被调用方约定——句柄形态与 Kill / Wait 语义（v1.4，主会话裁定；以本模块 PtyHandle 形态 Read / Write / Resize / Kill / Wait 为准）**：dockerx 的 ExecHandle（Read / Write / Resize / Inspect / Close）与本模块形态不同，由 docker-mgmt 在服务层以适配器 **ExecPty** 补齐 Kill / Wait（ExecHandle.Close 并入二者的收尾）后再交给 AdmitExternal（api-docker-mgmt.md §4.4.5）；本模块只看到 PtyHandle 形态、不感知 exec 语义——原「Kill→Close、Wait→Close 后返回 nil」过渡建议作废。本模块作为被调用方须知道的约定：
  1. **Kill 幂等**：首次调用终止 exec 会话并关闭流，其后为空操作返回 nil；exec 已结束（命令行退出、容器已被停止 / 重启 / 删除）同样返回 nil；无法确认已终止时返回非 nil（如容器处于暂停态——进程被冻结、挂断信号要到恢复后才生效）。
  2. **Wait**：等待容器内进程退出并取得退出状态——命令行正常退出、容器被停止或重启时返回 nil；容器被删除或 exec 实例已不可查询时返回 `ErrExitStatusUnavailable`（不伪造退出状态 0）；**容器暂停期间 Wait 持续阻塞、不返回、不报错**，直至恢复后进程退出、容器被停止 / 删除或 Kill 被调用。
  3. **Wait 的返回值不参与断开原因判定、不写入审计**：断开原因由清理触发方给定（idle_timeout / hard_limit / panel_session_invalid / protocol_error / self_close），或由 ClassifyEnd 在通道自行结束时给出；Wait 非 nil 仅记运行日志。
  4. **清理路径须先 Kill 后 Wait**：命令行仍在运行或容器处于暂停态时直接 Wait 会阻塞到其自行退出；先 Kill 则 Wait 立即返回（Kill 之后的 Wait：状态可取则返回 nil，不可取则关闭流并返回 ErrExitStatusUnavailable）。Abort 与统一清理可能先后各调一次 Kill——依赖其幂等。
  5. **Kill / Wait 返回非 nil 不中断后续清理**：注销会话 → 释放配额 → 断开审计照常进行（I-02 清理幂等），与主机终端 PTY 回收失败只记日志的口径一致。
  6. **通道结束的识别**：Read 返回 io.EOF（命令行退出、容器被停止 / 删除、Kill 关闭了流）即通道结束，帧泵据此结束读循环；Resize 失败只记运行日志、不断开会话（既有口径）。**落码注意**：现行实现对 PTY Write 错误直接按 self_close 关闭（service/terminal/session.go）——托管会话的通道自行结束（Read 得 io.EOF，或其后 Write 报错）必须改经 ClassifyEnd 归因，不得沿用该短路，否则容器被停止会被误记为「用户自己退出」。
  7. 适配器自有方法（如 ExitStatus）不属于 PtyHandle 形态，本模块不得调用；本模块对句柄只调用 PtyHandle 的五个方法。
- **归因框架与承载方义务（v1.5，主会话裁定——口径以 api-docker-mgmt.md D-22 为准）**：`target_gone` 的触发情形统一为**承载对象被停止、重启或删除**（容器暂停不算，v1.4 裁定）。本模块只定义归因**框架**，不定义承载方的具体判定规则：
  1. **框架**（托管会话的外部句柄自行结束时，按序判定）：① 承载对象已不在运行（不存在、已停止、重启中）→ `target_gone`；② 承载对象仍在运行 → **由承载方按其规则判定会话期间是否被重启**：判定为重启 → `target_gone`，否则 → `self_close`（命令行退出）；③ 复核本身失败 → `network_error`。重启后的承载对象在复核时已在运行，只看运行态会把它误归为「命令行退出」——这正是必须由承载方区分的一步（docker 侧规则：比对容器启动时间与会话建立时间，启动时间晚于会话建立即判为重启，相等或取不到时从严归 target_gone，见 api-docker-mgmt.md D-22）。
  2. **「承载方须提供该判定」的落点 = `HostedMeta.ClassifyEnd`**：承载方在 `AdmitExternal` 时随 meta 传入，本模块存入会话 `hosted.classifyEnd`；仅当通道**自行结束**（Read 得 io.EOF，或其后 Write 报错）时由本模块调用一次，入参只有读错误 `readErr`，返回 `(reason, cause)`；清理路径（时限到期 / 面板会话失效 / 协议违规 / Kill）不调用，原因由清理触发方给定。承载方须在 ClassifyEnd 内完成上面 ①②③ 的全部判定，并自行持有判定所需的输入（如会话建立时间——docker 侧由闭包持有，不新增 HostedMeta 字段）；本模块不复核承载对象实况、不持有其状态。
  3. **返回值处理**：`reason` 须为 `target_gone` / `self_close` / `network_error` 之一——取值域外的返回值按 `network_error` 兜底并记运行日志；不得返回由本模块给定的原因（idle_timeout / hard_limit / panel_session_invalid / protocol_error）；`cause` 只记运行日志，不进 closed 帧、不入审计 detail（cause 取值见 api-docker-mgmt.md D-22）。
  4. **契约不变**：上述判定全部落在承载方提供的函数内，`TerminalSessionHost` / `HostedMeta` 的签名与字段不变——本节代码块与 api-docker-mgmt.md §4.4.5 保持逐字一致。
- **协议适用声明（v1.3，防落码分叉）**：上文的帧协议与 ready 帧 limits **对主机终端与托管会话逐项相同**——docker-mgmt 容器内终端通道的 ready 帧 data=`{sessionId, identity:{source:"container_exec", runUser}, limits:{maxConcurrent:5, idleTimeoutSeconds:1800, hardLimitSeconds:28800, idleWarnSeconds:300, pasteConfirm:{maxLines, maxChars}}, target:{kind:"container", id, name, shell}}`（target 仅托管会话携带）；服务端帧 `output` / `closed` / `idle_warning` 与客户端帧 `input` / `resize` 的类型、形状、校验（16KB 上限、协议违规断开）完全一致；空闲预告、粘贴确认（前端同源逻辑）、分片下发、心跳、背压在容器内终端窗口**一并生效**（I-09）。

**跨接口复用规则**：握手准入链统一走 TerminalHandshakeGuard（I-01 顺序与错误码映射固定）；全部断开路径收敛 TerminalCleanupService 单点（I-02/I-07 保证幂等与恰好一条 closed 审计）；审计统一 `AuditService.Record`（account-auth OHS）。

**幂等语义**：无重复消息处理面（帧流无业务幂等需求）；清理幂等（重复触发无害，I-02）；重连=新会话（无幂等风险）。

#### 4.1.5 领域事件与集成

无 MQ、无领域事件（单机单体，R-09）。「仓储契约」为零持久化替代——**进程内网关与注册表契约（非 SQL）**：

```
TerminalSessionRegistry {
  Create(s TerminalSession) error            // 同写并发配额（原子 CAS，I-05）
  Get(sessionId) (TerminalSession, bool)
  CountByUser(userId int) int                // TERM_001 判定
  ListByUser(userId int) []TerminalSession   // 联动断开全量寻址
  TouchActivity(sessionId)                   // input/resize 更新 lastActiveAt（I-03）；v1.2：同时清零 idleWarned（预告随续期失效）
  Remove(sessionId)                          // 清理终点（幂等）
  Scan(tick)                                 // Lifecycle 扫描遍历（空闲/硬上限/复核/心跳）
}

PtyGateway {
  Spawn(identity RunIdentity) (PtyHandle, error)
    // 参数数组（R-08 禁 shell 拼接）；panel_run_user=以面板运行用户直启默认 shell；
    // specified_system_user=su 语义代启指定用户登录 shell（setuid/setgid/login env），不代输密码
  RunIdentity { Source terminal_identity_source; SystemUsername string }
  PtyHandle { Read(p []byte) (n, err); Write(p []byte) error; Resize(cols, rows uint16) error;
              Kill() error; Wait() error }   // Kill=进程组终止；Wait=收割防孤儿（I-02）；清理路径先 Kill 后 Wait（两类会话同序）
                                              // v1.3：托管会话由消费方注入满足同一形态的外部句柄（D-12）；
                                              // 主机终端=creack/pty 进程组，容器内终端=docker 侧 ExecPty 适配后的 exec 通道（v1.4）——本模块对句柄来源零感知
}

SysUserDirectory {
  ListLoginShellUsers() ([]SystemUser, error)  // /etc/passwd 语义直读（D-02）+ 非交互 shell 过滤
  Get(name string) (SystemUser, bool)          // TERM_002/003 判定共用
  SystemUser { Name string; UID uint32; Shell string }
}
```

关联域调用（出站）：`SessionAuthService.VerifyWs(rawToken)`（account-auth OHS，握手 + 30s 复核共用，只读不续期，R-18）；`AuditService.Record`（account-auth OHS，开合两段审计 D-06）。**被调用契约（v1.3）：有**——`TerminalSessionHost { CountByUser / AdmitExternal / Attach / Abort }`（签名见 4.1.4，与 api-docker-mgmt.md §4.4.5 逐字一致），消费方 **docker-mgmt（容器内终端，api-docker-mgmt.md §4.4：握手前校验与容器内交互通道在其侧，会话登记 / 帧泵 / 时限 / 清理 / 审计经本契约由本模块承载）**；本模块不再是对外零契约的消费终模块（1.5 修订）。托管会话运行时字段 `hosted *HostedMeta` 与 `auditProfile` 见 4.1.1；`HostedMeta` 形态见 4.1.4 代码块。

**实现约定（v1.3 登记，只写约定、设计阶段不改代码）**：docker-mgmt 的容器内终端通道须复用本模块的 WS 传输层，而 `backend/internal/api/terminal` 包内的 WS 连接适配**现为包内未导出**——`gorillaConn` 类型与 `wrapConn(c *websocket.Conn)`（wsconn.go）、写截止常量 `writeWait`、`Handler.upgrader` 的升级器构造与握手拒绝输出 `wsFail`（handler.go）均无法被 docker 模块直接引用；握手守卫 `middleware.TerminalHandshakeGuard` 已导出、可直接复用；会话层的 `WsActor` / `Service.Admit` / `Attach` / `Abort` 已导出，`AdmitExternal` 尚不存在。落码（B/F 阶段）须做到：①WS 连接适配（gorilla↔WSConn 包装、关闭回执抑制、写截止）与升级器构造可被 docker 模块复用——导出为 `api/terminal` 的公开构造，或下沉到可共享位置（如 `api/middleware` / 独立传输包），具体形态归实现；②docker 侧不得复制一份帧泵或 WSConn 实现（D-23 零新增——复制即分叉）；③`TerminalSessionHost` 由 terminal 的 Service 实现并经 main 装配注入 docker 模块（进程内单向依赖 docker-mgmt → terminal，terminal 不 import docker 包）。

## 5. 模块清单汇总

### 5.1 对外服务清单（HTTP/WS 端点）

| 端点 | 消费方 | 契约要点 |
|------|--------|---------|
| GET /terminal/user/options | 前端终端页（admin，唯一消费方） | 指定身份候选（登录 shell 过滤，D-02） |
| WS /terminal/session/connect | 前端终端页（admin） | 三重准入（I-01）+ 帧协议（D-01；v1.2：服务端帧 +idle_warning〔D-10〕，ready 帧 limits +idleWarnSeconds/pasteConfirm）+ 生命周期管控（I-03/D-03/D-07/D-10）+ 统一清理（I-02） |
| 中间件 AuthRequired / RoleRequired / TerminalHandshakeGuard | （复用+本模块） | account-auth 提供 + 本模块 WS 守卫（3.1）；**v1.3：TerminalHandshakeGuard 另被 docker-mgmt 容器内终端通道复用** |
| SessionAuthService.VerifyWs / AuditService.Record | （出站调用） | account-auth OHS（R-18/R-03，D-06/D-07） |
| **TerminalSessionHost.CountByUser / AdmitExternal / Attach / Abort（v1.3 提供）** | **docker-mgmt（容器内终端，api-docker-mgmt.md §4.4）** | **进程内被调用契约（§4.1.4/D-12，签名与 api-docker-mgmt.md §4.4.5 逐字一致）：托管会话登记与主机终端同一注册表（并发合并计数，上限 5 合计）、同一帧协议（含 idle_warning 与 ready 帧 limits 新字段）、同一时限与统一清理、两段审计（动作码由 HostedMeta.AuditProfile 指定，缺省为本模块码）；对称回收 Abort；句柄为 docker 侧 ExecPty 适配器——以本模块 PtyHandle 形态为准，Kill 幂等、Wait 返回值不参与归因与审计、清理先 Kill 后 Wait（v1.4 被调用方约定，§4.1.4）；本模块不感知容器——断开归因（含「承载对象仍在运行时是否在会话期间被重启」的判定）由承载方经 HostedMeta.ClassifyEnd 提供，本模块只定义归因框架（v1.5，§4.1.4）** |

**v1.3 修订**：本模块对外契约由「无（消费终模块）」改为**有**——除 2 个 HTTP/WS 端点（前端终端页消费）外，另提供进程内被调用契约 TerminalSessionHost（docker-mgmt 消费，上表末行）；容器内终端的入口端点（GET /docker/container/terminal-check、WS /docker/container/terminal-connect）归 docker-mgmt 文档，不计入本模块端点数。

### 5.2 SQL 清单

**无**——本模块零持久化（I-04）：terminal_session 为进程内对象，无任何 SQLite 表读写（domain-model.md 存储映射说明「terminal→无表」）；会话开合审计落库由 account-auth 的 AuditRepository 承载（非本模块 SQL）。

### 5.3 DDL

**无**——零持久化（同 5.2；本模块不新增任何表，面板库 schema 无变更）。

## 6. 更新记录

### 6.1 变更记录

| 版本 | 日期 | 变更类型 | 变更摘要 | 目标节号 |
|------|------|---------|---------|---------|
| v1.5 | 2026-11-30 | rule_changed（口径统一）/ rule_added（承载方义务）/ 引用订正 | 断开归因口径统一（主会话裁定：以 api-docker-mgmt.md D-22 为准——该文档已补「容器仍在运行时比对启动时间与会话建立时间」的重启区分，本模块原「被停止或删除；仍在运行 → self_close」与之矛盾）：**①rule_changed**——target_gone 触发情形由「承载对象被停止或删除」改为「承载对象被停止、重启或删除」；本模块只定义归因框架（承载对象已不在运行 → target_gone；仍在运行时由承载方判定会话期间是否被重启：是 → target_gone、否 → self_close；复核失败 → network_error），D-12 ④、3.4 枚举行、4.1.1 hosted 行、4.1.2 断开触发表、4.1.4 断开说明、5.1 清单行同步；**②rule_added**——4.1.4 +「归因框架与承载方义务」（「承载方须提供该判定」的落点=HostedMeta.ClassifyEnd：AdmitExternal 时传入、仅通道自行结束时调用一次、承载方完成①②③全部判定并自行持有判定输入〔如会话建立时间〕；返回值取值域校验与兜底；cause 只记运行日志）；**TerminalSessionHost / HostedMeta 契约签名与字段不变，代码块与 api-docker-mgmt.md §4.4.5 仍逐字一致**；**③引用订正**——D-12 行、1.5 两行、4.1.1 hosted 行共 4 处被调用契约交叉引用由 §4.1.5 订正为 §4.1.4（代码块实际所在）。**端点数 2 不变、零 DDL、零配置键变更、零新增枚举标识与错误码**；**同日收尾订正（不升版本）**：「需入池」表述更新为已入池（枚举池已于聚合同步时增补）；头部「输入」的 prd 版本更新为 v1.4；**Gate 1 订正（不升版本，2026-11-30，W-04）**：过时指针订正——「输入」行与 3.1「访问频次」行的 api-panel-core 版本由 v3.0 改为 v3.2（并补注 terminal.* 两配置键登记于其 §3.4），「输入」行 D1 三文档指针按实数改为 BA v1.4 / AA v1.2 / FL v1.2（domain-model 版本指针由主会话统一处理，本轮不动） | 1.3（D-12 修订）/ 1.5 / 3.4 / 4.1.1 / 4.1.2 / 4.1.4 / 5.1 / 6.1 **代码对齐订正（不升版本，2026-12-01）**：错误码表「说明」列的用户可见文案逐字对齐 backend/internal/errcode 现行消息（提交 c9312a3 文案净化 + v0.7 新增码；语义注记、data 字段与行为约定全部保留）；契约与行为零变化。**代码对齐订正（不升版本，2026-12-01）**：3.4 配置项表 terminal.paste_confirm_lines / _chars 两行订正——环境变量 DOUGONG_TERMINAL_PASTE_CONFIRM_LINES / _CHARS 存在但值不可解析或为负数时启动校验失败（错误信息含变量名、原始值与非负整数要求），与配置文件侧 D-11 fail-fast 口径一致（A-T16，原为静默回退默认值；空串视为未设置）|
| v1.4 | 2026-11-30 | rule_changed / rule_added | 定稿同步增量（api-docker-mgmt.md v1.3 定稿；主会话裁定三项）：**①rule_changed（§4.1.4 被调用方约定）**——句柄形态以本模块 PtyHandle（Read / Write / Resize / Kill / Wait）为准，docker 侧经服务层适配器 ExecPty 提供句柄；原「Kill→Close、Wait→Close 后返回 nil」过渡建议作废；新增被调用方约定七条（Kill 幂等含 exec 已结束返回 nil、无法确认终止返回非 nil；Wait 在命令行退出 / 容器被停止或重启返回 nil、容器被删除或 exec 不可查询返回 ErrExitStatusUnavailable 不伪造退出状态 0、暂停期间持续阻塞；**Wait 返回值不参与断开原因判定、不写入审计**；**清理路径先 Kill 后 Wait**；Kill / Wait 非 nil 不中断清理；通道结束经 ClassifyEnd 归因——现行 Write 错误短路 self_close 须在托管会话分支改为归因；适配器自有方法不得调用）；3.2 依赖行「ExecHandle 满足 PtyHandle 形态」改为「经 ExecPty 适配后满足」；§4.1.4 代码块首行注释改为「已登记」（与 api-docker-mgmt.md §4.4.5 逐字一致，两边已相互登记）；4.1.5 PtyHandle 注释、TerminalCleanupService 描述、断开说明与 5.1 清单行同步；**②rule_changed（target_gone 口径收窄）**——触发情形由「容器被停止 / 暂停 / 删除」改为「承载对象被停止或删除」：容器暂停只冻结进程、不结束交互通道，不算断开触发；暂停期间终端无响应、恢复后可继续，空闲与硬时限照常计算；D-12 ④、3.4 枚举行、4.1.2 断开触发表同步；**③rule_added（访问频次）**——3.1 +「访问频次」行：握手请求计入 panel-core 全局访问频次（D-P24；主机终端握手与容器内终端通道的握手及预检同口径；超限握手被拒 HTTP 429，不产生会话），4.1.4 WS 端点同步一句；**④文档头订正**——「接口规约」由「无激活技术栈」改为 go-vue3 栈规约现状口径（沿 api-docker-mgmt.md / api-firewall.md 先例）。**端点数 2 不变、零 DDL、零配置键变更、零新增枚举标识与错误码** | 1.3（D-12 修订）/ 3.1 / 3.2 / 3.4 / 4.1.2 / 4.1.4 / 4.1.5 / 5.1 / 6.1 |
| v1.3 | 2026-11-30 | enum_value_added ×2 / rule_added + event_added（被调用契约 OHS）/ rule_changed | 跨模块同步增量（api-docker-mgmt.md v1.3 §4.4 / §4.4.5 容器内终端——批5 提出、在本模块登记；prd-terminal.md v1.2 FR-14；D0 报告 C7「会话治理沿用终端模块」）：**①rule_changed**——1.2 边界①由「容器内终端——docker-mgmt 二期」改为「容器内终端的入口与容器侧校验归 docker-mgmt；本模块提供会话治理」、本模块做 +托管会话治理、1.5 消费方行由「前端终端页（唯一）」改为「前端终端页 + docker-mgmt 容器内终端」并新增 docker-mgmt 被消费行、4.1.5 / 5.1「被调用契约：无」改为有并登记 docker-mgmt 为消费方（本模块不再是对外零契约的消费终模块）；**②rule_added**——D-12 托管会话（外部交互句柄登记为受治理会话：同一注册表合并计数〔上限 5 对主机 + 容器终端合计〕、同一协议同一时限、PtyHandle 形态承载外部句柄、审计动作码由 HostedMeta.AuditProfile 指定缺省为本模块码、ready 帧可选 target、Abort 对称回收）、不变量 I-09（托管会话与主机终端同治理同协议——v1.2 的 idle_warning 帧与 ready 帧 limits 新字段对托管会话逐项适用）、I-05 / I-07 扩展（合并计数 / 托管会话审计动作码）；**③enum_value_added ×2（需入池；2026-11-30 聚合同步后已入池 04-business-enum.md）**——terminal_identity_source +`container_exec`（托管会话运行身份来源，本模块握手端点不接受）、terminal_end_reason +`target_gone`（承载对象消失，仅托管会话；归因由消费方 ClassifyEnd 给出）；**④event_added（被调用契约 OHS）**——4.1.4 新增 TerminalSessionHost { CountByUser / AdmitExternal / Attach / Abort } 与 HostedMeta（代码块与 api-docker-mgmt.md §4.4.5 逐字一致；类型读法与 PtyHandle 形态对齐提醒附注）；**⑤rule_added**——4.1.1 运行时字段 +`hosted *HostedMeta` / +`auditProfile AuditProfile`（缺省为本模块码 terminal_session_opened / closed）、pty 行注明托管会话为外部句柄；4.1.2 断开触发表 +target_gone（6→7 类）与辨析⑥；3.4 业务常量 +ready 帧 data.target（仅托管会话携带）、审计动作码行改为缺省档位、空闲预告 / 粘贴确认两常量注明对托管会话同样适用、frame_type 行注明帧类型集合对两类会话相同；3.2 依赖 +外部交互句柄 / +容器实况（间接）；3.3 数据权限补合并计数；4.1.5 实现约定（api/terminal 包内 WS 连接适配现为未导出——gorillaConn / wrapConn / writeWait / upgrader / wsFail——落码时须可被 docker 模块复用，只写约定不改代码）。**端点数 2 不变、零 DDL、零配置键变更、零新增枚举标识、零新增错误码** | 1.1 / 1.2 / 1.3（D-12）/ 1.4 / 1.5 / 3.1 / 3.2 / 3.3 / 3.4 / 4.1.1 / 4.1.2 / 4.1.4 / 4.1.5 / 5.1 / 6.1 |
| v1.2 | 2026-11-30 | interface_changed（additive）/ rule_changed / rule_added | v0.7 迭代增量（d0-clarification-v0.7-iteration-2026-11-30.md 批4：B3 空闲临近到期预告 / E2 粘贴大文本确认；prd-terminal.md v1.1 FR-12/FR-13）：**①interface_changed（additive，端点数 2 不变）**——WS /terminal/session/connect 服务端→客户端新增 `idle_warning` 帧类型（data={remainingSeconds, thresholdSeconds, idleTimeoutSeconds}，D-10）、ready 帧 limits 扩 `idleWarnSeconds` 与 `pasteConfirm{maxLines,maxChars}`（D-11）；客户端帧类型不增（仍 input/resize，I-06）；**②rule_changed**——D-05 由「断开前预告不做」修订为「空闲临期预告纳入、硬上限维持不做」（回填 prd 待对齐-5），1.2 边界 +v1.2 能力与 OUT⑨；**③rule_added**——D-10（空闲临期预告：剩余 ≤5min、每空闲周期至多一次、idleWarned 瞬时标记随 TouchActivity 清零、不改 I-03 判定、不记审计）、D-11（粘贴大文本确认：前端拦截 + 阈值经 ready 帧下发 + 「本次会话不再提示」+ 超 16KB 输入按 UTF-8 分片下发——修复 v1.0 前端超限粘贴被 protocol_error 断开的既有缺陷）、不变量 I-08（+I-06 补充分片）、运行时字段 +idleWarned、TerminalLifecycleService 同轮扫描发预告、Registry.TouchActivity 清零标记；**④配置键 +2**：terminal.paste_confirm_lines（默认 30）/ terminal.paste_confirm_chars（默认 4096），环境变量 DOUGONG_TERMINAL_PASTE_CONFIRM_LINES / _CHARS，重启生效，0=该维度不设限；**⑤业务常量 +2**（空闲预告阈值 5min、粘贴阈值默认值）；frame_type +idle_warning。**错误码/枚举/审计动作码/DDL/端点路径零新增**（S8：terminal_end_reason 不变） | 1.1 / 1.2 / 1.3（D-05 修订、D-10/D-11 新增）/ 3.2 / 3.4 / 4.1.1 / 4.1.2 / 4.1.4 / 4.1.5 / 5.1 / 6.1 |
| v1.1 | 2026-11-14 | field_added | Gate 1 WARN W1 收尾（05-reports/gate1-terminal-2026-11-12.md）：4.1.1 运行时字段清单补「panelSessionRef（运行时凭据）」行——对齐 domain-model.md:168 与 BA 附录B 五要素口径；纯文档盘点补列，端点/帧协议/契约零变更（此前 9 项 → 10 项，D-07 30s 复核的数据承载显式化） | 4.1.1 |
| v1.0 | 2026-11-14 | enum_value_added | terminal_end_reason 增补第 6 取值 protocol_error（协议违规断开：未知帧类型/超限帧，I-06 接口层防御路径）；枚举池 04-business-enum.md 同步行注明 D3 增补理由 | 3.4 / 4.1.2 |
| v1.0 | 2026-11-14 | initial | 首次生成：2 个端点（1 HTTP：GET /terminal/user/options；1 WebSocket：/terminal/session/connect）+ 帧协议 5 类型（ready/input/resize/output/closed，D-01）+ 3 个进程内网关/注册表契约（TerminalSessionRegistry/PtyGateway/SysUserDirectory，零持久化：无表/无 DDL/无 SQL）+ 7 错误码（TERM_001~007）+ 复用 account-auth 码族（AUTH_001/002/003/008）+ 4 枚举引用（无新增枚举）+ 2 审计动作常量 + 9 项设计决策（D-01 JSON+Base64 帧、D-02 实况直读、D-03 心跳 30s×2、D-04 256KB 环形缓冲、D-05 断开预告不做、D-06 审计两段口径、D-07 失效联动=复核 30s+协作项登记、D-08 MIXED、D-09 握手 Cookie+Origin）；关闭 prd-terminal.md 待对齐-1/-2/-3/-4/-5/-6；无旧版对比 | — |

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
