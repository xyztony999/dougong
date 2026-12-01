# PageSpec · Web 终端（terminal） · 管理员（admin）

| 属性 | 值 |
|------|-----|
| 版本 | v1.4 |
| 状态 | 稳定 |
| 最后更新 | 2026-11-30（v1.4 断开归因口径统一：target_gone 文案改为「容器已停止、重启或已删除，终端已断开」） |
| 用户类型 | admin（本模块 readonly 为**零可达整域禁用**，差异见 ../readonly/terminal/terminal.md——全项目唯一 readonly 无任何功能模块） |
| 唯一数据源 | 02-detailed/api/api-terminal.md v1.5（本页 2 Action 的唯一数据源）；**跨模块输入（v1.2）**：02-detailed/api/api-docker-mgmt.md v1.3 §4.4——容器内终端复用本页会话逻辑层（其入口 Action 归 docker-mgmt PageSpec 登记，不在本页 Action 表，见 4.5） |
| 组件体系 | Vue 3 + Naive UI（NTabs/NModal/NRadioGroup/NSelect/NButton/NTag/NAlert/NCheckbox）+ xterm.js 终端组件（含尺寸自适应 addon，idea.md §5.3 前端关键组件）；栈 profile 为 go-vue3〔**2026-11-30 订正**：原写「无激活栈 profile，不使用 vue3-engine 栈 Scm\* 组件」，与 profile 已激活 go-vue3 的现状不符〕，该栈规范未定义 Scm\* 组件体系，组件选型为 Naive UI（xterm.js 为 idea.md §5.3 前端关键组件给定选型） |
| 确认方式 | headless run：7 项交互确认依据 D3 契约（api-terminal.md D-01~D-12 + I-01~I-09）+ ADR-018 + ADR-023 + D1 落定口径（多标签上限=并发阈值）+ FL v1.2 推导，标注于各节 |

## 第 1 节 模块元信息

| 项 | 值 | 确认依据 |
|----|-----|---------|
| 模块编码 | terminal（域前缀 /terminal） | api 3.1 |
| 业务类型 | **工具类·会话通道**（分册 2.1 三型之外的诚实标注：内存态会话聚合无 CRUD 列表/无 MQ/无审批——D2/D3 判定「主数据类·内存态会话变体」；页面侧为交互通道 + 建立对话框，无单据/无状态机表单） | api 4.1 开注 / domain-model.md terminal 域 |
| 页面类型 | **code**（第三方组件深度集成：xterm.js 终端模拟器承载全部交互，WS 双向帧流——分册 2.2 code 触发条件第三款） | api D-01 帧协议 / idea.md §5.3 |
| UI 框架 | xterm.js（终端渲染 + 尺寸自适应 addon）+ Naive UI 辅助（NTabs/NModal/NRadioGroup/NSelect/NButton/NTag/NAlert/NCheckbox） | 栈版本表 |
| 状态管理 | Pinia：terminalStore（tabs[]（sessionId/runUser/limits/status/**idleWarning: {remainingSeconds, startedAt} \| null（v1.1）**/**pasteConfirmMuted: boolean（v1.1，默认 false）**/**target?: {kind, id, name, shell}（v1.2，仅容器内终端会话携带，ready 帧 data.target）**）/userOptions/connecting 标志）；枚举常量 store（与 account-auth/monitoring 共用 enums.ts）；**v1.2 分层约定**：会话逻辑层（帧解析 + 会话状态机 + 预告条 + 粘贴确认 + 断开反馈）需可注入 WS 地址与标题信息，与纯 xterm 宿主 AppTerminal 一并被 docker-mgmt 容器终端窗口复用（4.5） | 栈版本表 |
| 错误处理 | 统一拦截器按 api 3.4 code 分流：AUTH_001/002→跳登录（全局）、AUTH_003→「终端连接被拒绝：非同源请求」、AUTH_008→「权限不足：只读角色禁止使用 Web 终端」（正常 admin UI 不可达）、TERM_001→warning「已达并发上限（{current}/{limit}），请先关闭其他终端会话」、TERM_002/003→「指定的系统用户不存在 / 无可登录 shell」+ 建议刷新候选、TERM_004→error「终端进程创建失败，请稍后重试」、TERM_005→对话框字段级校验提示、TERM_006→error「审计服务暂不可用，会话未建立」、TERM_007→候选清单加载失败横幅 + 重试（不显示虚构数据） | api 3.4 + I-01 |

## 第 2 节 Action 定义（与 API 一一对应）

| Action | 方法 | 路径 | 页面 | 权限 | CSRF |
|--------|------|------|------|------|------|
| userOptions | GET | /terminal/user/options | terminal·新建会话对话框 | admin | —（GET） |
| sessionConnect | WS（GET+Upgrade） | /terminal/session/connect | terminal·标签页 | admin | 豁免（api D-09：握手 Cookie 会话鉴权 + Origin 同源校验替代，帧层无 CSRF 面） |

> S7 一致性：2 Action 与 api-terminal.md 2 端点一一对应（一端点一 Action，无未覆盖、无虚构）。WS 帧协议（ready/input/resize/output/closed + v1.1 idle_warning，api D-01/D-10）为 sessionConnect Action 的消息层，不单列 Action。**v1.2**：容器内终端的 2 个入口端点（GET /docker/container/terminal-check 预检、WS /docker/container/terminal-connect 通道）归 api-docker-mgmt.md 与 docker-mgmt PageSpec 的 Action 表登记（S7 在该文档核对），本页不重复登记；其会话消息层复用本页同一套帧处理（4.5）。

**刷新纪律**（确认项 2/7 交叉，api D-02/D-07/D-03 契约的前端落法）：

| 触发 | 行为 |
|------|------|
| 打开「新建会话」对话框 | userOptions 重拉（loading 态；实况直读 D-02，不缓存——每次打开均取最新系统用户清单） |
| userOptions 拉取失败（TERM_007） | 对话框内 NAlert error + 「重试」；「指定系统用户」不可用，「默认身份」仍可连接 |
| 会话数据 | **无轮询**——output 帧为服务端实时推送（WS 通道本身即数据流，api D-01）；无任何 HTTP 轮询面 |
| 会话元信息 | ready 帧到达即写入 tab（sessionId/runUser/limits，连接后首帧，api 4.1.4）；**v1.1：limits.pasteConfirm（行数/字符数阈值）与 limits.idleWarnSeconds 同步写入 tab——粘贴确认判定与预告提示以服务端下发值为唯一事实源（D-11/D-10）；每个新标签 pasteConfirmMuted 复位为 false**；**v1.2：ready 帧 data.target（可选，仅容器内终端会话携带）存在时写入 tab.target，作容器终端窗口标题依据（api 4.1.4 协议适用声明）** |
| **idle_warning 帧到达（v1.1）** | 记录 idleWarning={remainingSeconds, 收到时刻} → 终端内显示预告条并本地逐秒倒计时（第 6 节）；**不写 xterm、不抢占焦点、不自动发帧** |
| **续期（v1.1）** | 前端发出任一 input/resize 帧（键入、调整窗口、点击「继续使用」）即：清空 idleWarning、隐藏预告条、停止倒计时（服务端同帧刷新活跃时间并清零预告标记，api I-08） |
| 断开 | closed 帧到达 → tab 状态转 closed + 断开反馈（第 6 节）；不自动重连（重连=用户显式「重新连接」新建会话，api 4.1.2 辨析③）；**v1.1：同时清空 idleWarning 并关闭粘贴确认弹窗（待粘贴内容丢弃，不缓存到新会话）** |
| 页面卸载/路由离开 | 全部活跃 WS 发送 close（尽力而为；孤儿由服务端心跳/空闲兜底回收，api D-03/I-02，前端不承担一致性责任） |

## 第 3 节 字典 Key 清单

| Key | 取值（=01-solution/04-business-enum.md 定稿） | 用途 |
|-----|--------------------------------------------|------|
| terminal_end_reason | self_close / idle_timeout / hard_limit / panel_session_invalid / network_error / protocol_error / target_gone | closed 帧断开反馈文案 + 颜色（第 6 节；protocol_error 为 D3 增补取值；**target_gone 为 v1.2 增补值——承载对象消失，仅容器内终端会话出现，主机终端页不会收到；已入池 04-business-enum.md〔2026-11-30 聚合同步〕**） |
| terminal_identity_source | panel_run_user / specified_system_user / container_exec | 新建会话对话框身份来源 radio（api R-18 两分支；**container_exec 为 v1.2 增补值——仅容器内终端 ready 帧 identity.source 携带，不在本页对话框可选；已入池 04-business-enum.md〔2026-11-30 聚合同步〕**） |
| panel_role | admin / readonly | 菜单可见性判定（authStore 复用；本模块菜单仅 admin 可见——readonly 零可达，见 readonly 文档） |

**数据源规范偏差声明**（同 account-auth/panel-core/monitoring/service-mgmt 先例）：不实现 `POST /{domain}/dict/batch`（分册 3.6）——枚举全部固定值，字典由前端 TS 常量提供（enums.ts 单一事实源，共用同一文件）。此偏差为设计决策，待 Gate 1 复核。

**v1.1 局部常量（非枚举池条目，来源=ready 帧服务端下发值，前端不自设）**：粘贴确认阈值 `limits.pasteConfirm.maxLines / maxChars`（配置文件键 terminal.paste_confirm_lines / chars 的默认值 30 / 4096，api D-11）；空闲预告阈值 `limits.idleWarnSeconds`（300，api D-10）；前端仅固定倒计时步长 1s 与分片上限 16KB（协议常量 FrameDataLimit）。

**v1.1 前端帧解析白名单同步（实现前置，api I-06 前端镜像）**：`types/terminal.ts parseServerFrame` 现仅接受 ready/output/closed，未知类型按协议违规本地断开——须同步新增 `idle_warning` 分支（data 形状校验：remainingSeconds/thresholdSeconds/idleTimeoutSeconds 为 number），否则服务端预告帧会被前端误判为违规帧而断开会话。

**v1.2 前端枚举常量与帧解析同步（实现前置，否则容器内终端首帧即被判为违规帧；api-terminal.md v1.3 D-12 / 协议适用声明）**：`types/enums.ts` 的 `TerminalIdentitySource` / `TerminalEndReason` 联合类型、文案表与 `isTerminalIdentitySource` / `isTerminalEndReason` 校验须同步增补 container_exec / target_gone；`types/terminal.ts parseServerFrame` 对 ready 帧 `identity.source` 与 closed 帧 `reason` 逐字段收窄——未增补时容器内终端的 ready 帧（identity.source=container_exec）会被判为非法帧并按协议违规断开，容器被停止时的 closed 帧（target_gone）同样被拒。同时 `TerminalReadyData` 增可选 `target`（kind/id/name/shell，缺省容忍）、`TerminalLimits` 增 v1.1 的 `idleWarnSeconds` / `pasteConfirm`。

**断开原因颜色与文案方案**（分册状态颜色语义映射）：

| 值 | 颜色 | 文案 |
|----|------|------|
| self_close | gray | 会话已关闭 |
| idle_timeout | orange | 会话因 30 分钟无操作已自动断开（服务端持续输出不重置计时） |
| hard_limit | orange | 会话已达最长 8 小时上限被断开，如需继续请新建会话 |
| panel_session_invalid | blue | 面板登录会话已失效，终端已断开——请重新登录（附跳登录引导） |
| network_error | red | 连接中断（网络异常或浏览器休眠） |
| protocol_error | red | 连接因协议异常被断开 |
| target_gone（v1.2，仅容器内终端会话） | orange | 容器已停止、重启或已删除，终端已断开（v1.4：容器在会话期间被重启同归此原因，本行为通用文案；docker-mgmt PageSpec 5.9 另按重拉后的容器清单实况细化为已停止 / 已重启 / 已删除；v1.3：容器暂停不再导致断开；主机终端页不会收到该原因） |

## 第 4 节 终端页（核心页，/terminal，code 型）

**权限**：admin 专属（readonly 菜单不下发、路由守卫拒绝，见 readonly 文档）。

**确认项 2/3 判定**：本模块**无列表页、无查询条件、无表格列**（api 全册仅 1 HTTP GET（候选清单）+ 1 WS 端点，无集合查询语义——PRD OUT-5 会话清单不做）——交互确认第 2、3 项判定为 **N/A**，本节按 code 型页面布局定义。

### 4.1 页面布局（三区）

| 区 | 组件 | 说明 |
|----|------|------|
| 标签栏 | NTabs（type: card，closable）+ 尾部「+」NButton | 每标签=一条终端会话（tab 标题=ready 帧 runUser，如 `root` / `www-data`；连接中态标题=`连接中…`）；「+」达上限（活跃标签数=limits.maxConcurrent=5）时禁用 + tooltip「已达并发上限 5，请先关闭其他会话」（ADR-023/D1 落定：多标签上限=并发阈值） |
| 终端主体 | xterm.js 容器（每标签一实例，keep-alive 保活，仅激活标签可见） | output 帧 Base64 解码后 write；光标主题/字号随全局设置（不虚构未定义设置面，固定默认值） |
| 状态条（底部） | 灰字文本 + NTag | 当前激活会话：`{runUser} · 会话 {sessionId 前 8 位} · 空闲上限 30min · 最长 8h`（ready 帧 limits 权威值）+ 连接状态 Tag（connected=green / closed=gray） |
| 预告条（v1.1，终端主体上方、仅 idleWarning 非空时渲染） | NAlert（type: warning，closable=false）+ NButton | 每标签独立；呈现与续期见第 6 节；不覆盖 xterm、不抢占键盘焦点（焦点仍在终端） |

### 4.2 交互通道行为（api D-01/I-06/D-11 前端落法）

| 交互 | 行为 |
|------|------|
| 键入 | xterm onData → `input` 帧（data=Base64）；无需回车确认（流式）；**v1.1：onData 单次产出超 16KB 时按 UTF-8 字节分片为多帧连续发送（每片 ≤16KB、不在字符中间截断、保持顺序）——D-11** |
| 窗口尺寸变化 | xterm 尺寸自适应 addon onResize → `resize` 帧（cols/rows）；两帧均更新会话活跃（服务端 lastActiveAt，api I-03 从严口径前端无感知；v1.1：同时撤销空闲预告） |
| 输出渲染 | `output` 帧 → Base64 解码 → xterm write；`truncated:true` 帧 → 终端内黄色提示行「⚠ 输出缓冲溢出，部分历史输出已被丢弃」（api D-04 背压标记） |
| 帧上限 | 单帧解码后 ≤16KB 为服务端校验（I-06）；**v1.1 修正**：v1.0「前端不构造超限帧」对粘贴不成立（一次大段粘贴 onData 产出单串可远超 16KB）——改为 sendInput 分片（上行），确保任何单帧 ≤16KB |
| 粘贴（v1.1） | 在 xterm 粘贴入口（终端容器的 paste 事件，capture 阶段）拦截：`preventDefault` 阻止终端组件默认粘贴 → 取剪贴板文本 → 统计行数（换行符数，CRLF 归一）与字符数（Unicode 码点）→ 与 tab.limits.pasteConfirm 比对：任一**严格大于**阈值且 tab.pasteConfirmMuted=false → 弹粘贴确认框（4.4）；否则直接 `term.paste(text)`（经终端组件粘贴接口原样送入，保持 bracketed paste 语义，内容不改写）→ onData → 分片下发；**v1.2：本行拦截、确认与分片随会话逻辑层在容器内终端窗口同样生效（4.5）** |
| 粘贴确认框打开期间 | 暂不向终端写入待粘贴内容（文本仅保存在确认框的内存态）；终端仍可接收输出；会话断开则确认框自动关闭并丢弃内容 |

### 4.3 标签操作（operList 语义的本模块等价物，确认项 4）

无列表 operList（无表格）；操作集承载于标签：

| 操作 | 可见性 | 确认 | 依据 |
|------|--------|------|------|
| 新建会话（「+」） | 活跃标签数 <5 | —（打开对话框，第 5 节） | ADR-023 |
| 关闭标签（×） | 恒显 | 无（关闭=断开会话；WS close→服务端 self_close 清理，api 4.1.4；closed 标签关闭为纯前端移除） | api 4.1.2 |
| 重新连接（closed 标签内） | 仅 closed 态标签 | —（重走新建流程=新会话，不继承任何状态） | api 4.1.2 辨析③ |

### 4.4 粘贴大文本确认弹窗（v1.1，api D-11；完整链路「触发 → 弹窗 → 确认 → 下发」）

| 要素 | 行为 |
|------|------|
| 触发 | 4.2「粘贴」行：行数或字符数任一严格大于阈值，且本标签未勾选「不再提示」 |
| 弹窗 | NModal（preset: card，标题「确认粘贴」，mask-closable=false）；正文「即将向终端粘贴 {lines} 行、{chars} 个字符的内容。多行文本会被逐行执行，请确认内容无误。」（单行超长时只显示字符数：「即将向终端粘贴 {chars} 个字符的内容。」）；下方 NCheckbox「本次会话不再提示」（默认不勾选）；不展示粘贴内容预览（内容已在剪贴板，避免超长文本渲染卡顿）；**弹窗内写明操作方式（Gate 1 W-07）**：正文下追加一行灰字「只有点击『继续粘贴』才会粘贴；按 Esc 或关闭此窗口都不会粘贴。」 |
| 按钮 | 「取消」：关闭弹窗，丢弃本次粘贴（不写入终端）；「继续粘贴」（**仅鼠标点击生效，回车不触发**——Gate 1 W-07）：关闭弹窗 → 若勾选「本次会话不再提示」则置 tab.pasteConfirmMuted=true（仅当前标签；关闭标签即失效，新标签复位）→ `term.paste(text)` → onData → 分片 `input` 帧下发 |
| 确认类按钮纪律 | 「继续粘贴」是唯一触发下发的按钮，且**只响应鼠标点击**（Gate 1 W-07 裁定，2026-11-30）：**回车不绑定到「继续粘贴」**——粘贴后习惯性回车不得直接确认下发；Esc 与关闭弹窗（右上角 ×）均等同「取消」，不下发任何内容；弹窗打开本身不写入任何内容。原「Enter/Esc 默认映射到『继续粘贴』/『取消』（NModal 默认行为保留）」表述作废——NModal 并无回车默认行为，且回车直确认会削弱「超阈值弹确认」的防误触目的（D0 Q6） |
| 不触发确认 | 阈值任一维度为 0（该维度不设限）且另一维度未超；本标签已勾选「不再提示」；行数与字符数均等于或低于阈值 |
| 会话断开 | closed 帧到达 → 弹窗自动关闭、待粘贴内容丢弃（第 2 节纪律） |

### 4.5 容器内终端窗口复用约定（v1.2，跨模块同步——api-terminal.md v1.3 D-12 / api-docker-mgmt.md v1.3 §4.4）

**复用关系**：docker-mgmt 容器管理页的「容器终端」窗口（入口、预检、窗口外壳与容器清单刷新归 docker-mgmt PageSpec 5.9）复用本页的**会话逻辑层**——服务端把容器内的交互通道登记为终端会话后，走与本页完全相同的会话消息通道（同一帧协议、同一时限、同一善后）；前端两侧共用同一套帧解析、会话状态机、预告条、粘贴确认与断开反馈，**不复制实现**。以下为实现约定（设计阶段不改代码，仅登记落码前置；「现状」列为 frontend 只读取证）：

| 要素 | 现状 | 复用约定（落码时满足） |
|------|------|----------------------|
| 终端宿主 | `components/AppTerminal.vue`：纯 xterm 宿主（实例生命周期 / 尺寸自适应 / write·fit·dims·focus 暴露），不含业务逻辑 | 容器终端窗口直接内嵌（docker-mgmt PageSpec 已登记）；粘贴拦截挂在其粘贴入口上，随宿主一并生效 |
| 会话逻辑层 | `stores/terminal.ts`（标签与会话状态机）+ `views/terminal/components/SessionPane.vue`（单会话面板：输出直写 / 断开反馈）+ `api/terminal.ts`（WS 通道与帧收发）+ `types/terminal.ts`（帧解析守卫）——现与「终端页标签」耦合 | 解耦为可复用单元，**支持传入不同的 WS 地址与标题信息**：① WS 地址——现状 `terminalWsUrl` 固定拼 `/terminal/session/connect?identitySource=…&username=…`；容器内终端为 `/docker/container/terminal-connect?containerId=…`（两者均为同源地址、同样带应用基址与 wss/ws 判定，不得硬编码后端地址）；② 标题信息——主机终端标签标题=ready 帧 runUser；容器内终端窗口标题=「容器终端 · {容器名}」，**容器名取自预检响应**（docker-mgmt PageSpec 5.9 口径；ready 帧 data.target.name 为同值，可作校验与兜底） |
| 帧解析 | `parseServerFrame` 逐字段收窄（未知帧类型 / 非法枚举值 → 判为违规帧并断开） | 枚举常量与校验白名单同步增补 container_exec / target_gone（第 3 节）；ready 帧可选 target 字段缺省容忍 |
| **空闲预告与粘贴确认（v1.1）** | 按会话（标签）独立记录 idleWarning / pasteConfirmMuted | **随会话逻辑层在容器内终端一并生效**：阈值取各自 ready 帧 limits.pasteConfirm / idleWarnSeconds（服务端对托管会话同样下发，api 4.1.4 协议适用声明）；判定、确认框、「本次会话不再提示」、分片下发、预告条与续期语义逐项相同，不因会话来源分叉 |
| 断开反馈 | closed 帧 → 会话面板 NAlert（第 6 节映射） | 七原因全映射；target_gone 仅容器内终端会出现，窗口侧**收到 target_gone 自动重拉容器清单**、按钮仅「关闭」（docker-mgmt PageSpec 5.9）；两侧均不自动重连 |
| 并发与上限 | 「+」按钮按本页活跃标签数与 limits.maxConcurrent 比较禁用 | 并发为主机终端 + 容器内终端**合并计数**：本页「+」禁用态仍只按本页标签数判定（不感知容器终端窗口）；合并后已达上限时由服务端拒绝（TERM_001，文案「已达并发上限（{current}/{limit}）」的 current 为合计数）兜底；容器终端窗口打开前的预检（docker-mgmt）同样先给出该提示 |
| 不复用部分 | — | 新建会话对话框（第 5 节）与身份候选清单（userOptions）仅属主机终端：容器内终端无身份选择（以容器默认用户运行，由服务端给定），不渲染本对话框 |

## 第 5 节 新建会话对话框（表单，确认项 5）

**表单类型判定**：2 字段 <5 → **NModal Dialog**（分册 3.2 表单类型规则）；无独立表单路由页。

| 字段 | 组件 | 取值与校验 | 条件显隐 |
|------|------|-----------|---------|
| 身份来源 | NRadioGroup | terminal_identity_source 两值：默认身份（面板运行用户，通常 root）/ 指定系统用户；默认=panel_run_user；**不含 container_exec（v1.2：该值仅经容器内终端通道进入，本对话框不可选）** | 恒显 |
| 系统用户 | NSelect（filterable，clearable） | 选项=userOptions items（label=name，辅显 uid/shell）；服务端已滤非交互 shell（api D-02） | 仅 specified_system_user 时显示；未选择时「连接」禁用 |

**按钮**：连接（发起 WS sessionConnect，query identitySource+username）/ 取消。无保存/提交语义（无持久化表单——api D-08 无数据 CRUD 侧）。

**连接流程与逐级反馈**（api 4.1.4 握手校验顺序的前端落法）：

| 环节 | 行为 |
|------|------|
| 点击「连接」 | 对话框关闭 → 新建标签（标题「连接中…」，xterm 容器就绪后发起 WS） |
| 升级成功 + ready 帧 | 标题定稿为 runUser、状态条填充 sessionId/limits、开始帧交互 |
| AUTH_001/002 | 全局跳登录（面板会话失效场景与 closed 帧 panel_session_invalid 路径互补） |
| TERM_001 | message.warning（文案见第 1 节）+ 移除「连接中…」标签 + 「+」按钮刷新禁用态 |
| TERM_002/003 | message + 自动重拉 userOptions（实况可能变化）+ 保留对话框上下文重开 |
| TERM_004/006 | message.error + 移除连接中标签（不占并发配额，api I-02 对称回收） |
| TERM_005 | 前端控件已约束（radio 枚举 + select 白名单）；服务端校验为兜底（R-14 职责分离） |

## 第 6 节 会话运行反馈（详情页语义的等价物，确认项 6）

**判定**：无独立详情页/Drawer——会话元信息经 ready 帧展示于标签与状态条（第 4.1 节），断开事实经 closed 帧展示于标签内反馈区（数据源=WS 帧，非 HTTP detail 接口）——交互确认第 6 项判定为 **N/A（以帧反馈等价承载）**。

**断开反馈**（closed 帧 → 标签内 NAlert，标签保留可查看尾部输出）：

| reason | 呈现 |
|--------|------|
| self_close | 灰色 Alert（第 3 节文案）；仅「关闭标签」按钮 |
| idle_timeout / hard_limit | 橙色 Alert + 「重新连接」按钮（新会话，第 4.3） |
| panel_session_invalid | 蓝色 Alert + 「重新登录」按钮（跳登录页；该操作者全部标签同步转此态——api D-07 联动全量） |
| network_error / protocol_error | 红色 Alert + 「重新连接」按钮 |
| target_gone（v1.2，仅容器内终端会话） | 橙色 Alert（第 3 节文案）；仅「关闭」——主机终端页不会收到该原因，本行映射供复用层兜底；容器终端窗口侧**收到 target_gone 自动重拉容器清单**后按实况细化文案、按钮仅「关闭」（docker-mgmt PageSpec 5.9） |

**空闲临期预告条（v1.1，api D-10/I-08；数据源=服务端 idle_warning 帧，非 HTTP）**——渲染于终端主体上方（4.1），每个标签独立：

| 要素 | 行为 |
|------|------|
| 触发 | 该标签收到 idle_warning 帧（剩余 ≤300s，本空闲周期首次） |
| 呈现 | NAlert warning：「因 30 分钟无操作，这个终端将在 {剩余时间} 后断开。按任意键或点击「继续使用」可继续。」剩余时间格式：≥60s 显示「m 分 s 秒」，<60s 显示「s 秒」；初值=帧内 remainingSeconds，之后本地每秒减 1 |
| 按钮 | 「继续使用」（primary，size small）：发送一帧 `resize`（取当前终端 cols/rows，即无尺寸变化也发送——服务端视作活跃并清零预告标记，api I-03/I-08）→ 立即隐藏预告条、停止倒计时、焦点回到终端 |
| 键盘续期 | 操作者在终端按任意键或调整窗口 → 前端发出 input/resize 帧 → 同样隐藏预告条（第 2 节纪律）；焦点始终在终端，无需点击弹窗 |
| 非激活标签 | 标签不在前台时，标签标题追加橙色后缀「{m} 分钟后断开」（逐分钟刷新），点击切换到该标签即见预告条 |
| 倒计时归零 | 停止倒计时，文案变为「即将断开…」；服务端在下一轮扫描（≤10s）按 idle_timeout 断开 → closed 帧 → 既有断开反馈（橙色 Alert +「重新连接」）；预告条随 closed 清除 |
| 预告帧丢失 | 无预告条，到点仍按 idle_timeout 断开（既有反馈覆盖，api N2） |
| 硬上限 | 不预告（到点直接断开，closed 帧 reason=hard_limit，既有反馈文案「会话已达最长 8 小时上限被断开」） |

**v1.2 适用范围声明**：本预告条（含「继续使用」、任意键续期、非激活标签后缀、倒计时归零转断开反馈）随会话逻辑层被容器内终端窗口复用——容器内终端同样在剩余 ≤300s 时收到 idle_warning 帧并显示预告条，续期语义相同（api-terminal.md v1.3 §4.1.4 协议适用声明：idle_warning 帧与 ready 帧 limits 新字段对托管会话同样适用，避免落码分叉；见 4.5）。

无审批记录 Card、无操作日志 Card（会话开合追溯经 account-auth 审计日志查询，PRD N4；终端 I/O 内容不留痕 OUT-2；v1.1：空闲预告与粘贴确认均不产生审计事件）。

## 第 7 节 路由定义与框架行为

| 路由 | 页面 | meta |
|------|------|------|
| /terminal | terminal（终端页，多标签 code 页） | `{requiresAuth:true, requiresAdmin:true}` |

**守卫**：复用全局守卫（initCheck → sessionCurrent → roles）+ 本模块 requiresAdmin（菜单与路由双拦截——terminal 为全项目唯一 admin 专属路由模块）。

**框架级边界**（复用 panel-core 框架行为，见 ../admin/panel-core/panel-core.md 第 7 节）：菜单渲染/安全入口前缀透明/顶栏均为 panel-core 宿主职责；本模块 1 个路由经模块页面挂载点接入（panel-core S-10），菜单项由 ModuleMenuRegistry 登记、服务端按角色下发——**terminal 菜单仅对 admin 下发**（ADR-018 禁 Web 终端 + FL readonly 章零菜单；对照 service-mgmt 菜单两角色可见的差异已声明）。

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | Action ↔ api-terminal.md 端点一一对应（S7） | ✅ 2/2（userOptions/sessionConnect），无虚构、无遗漏；WS 帧协议为消息层不单列 |
| 2 | 字典 Key ↔ 04-business-enum.md 定稿枚举一一对应（S8） | ✅ terminal_end_reason（7 值：6 值含 D3 增补 + v1.2 target_gone）/terminal_identity_source（3 值：2 值 + v1.2 container_exec）+ panel_role 复用；取值逐字一致；**两个增补值已入池（04-business-enum.md，2026-11-30 聚合同步）** |
| 3 | CSRF 落法：GET 豁免 + WS 豁免（api D-09 握手级鉴权替代，非漏注） | ✅ 第 2 节 |
| 4 | 无列表/无查询/无表格/无详情页的诚实性声明（N/A 判定逐项有据） | ✅ 第 4/6 节 |
| 5 | 多标签上限=并发阈值 5（D1 落定）+ 上限禁用反馈（TERM_001 前置） | ✅ 第 4.1/5 节 |
| 6 | 断开反馈闭环：closed 帧 7 原因全映射（颜色/文案/按钮：重连/重登/关闭；v1.2 +target_gone，仅容器内终端会话出现）+ 不自动重连 | ✅ 第 3/6 节 |
| 7 | 错误处理与 api 3.4 一一对应（TERM_001~007 + AUTH_001/002/003/008） | ✅ 第 1 节 + 第 5 节流程表 |
| 8 | 背压标记呈现（output truncated 帧 → 终端内提示行，api D-04） | ✅ 第 4.2 节 |
| 9 | 刷新纪律：userOptions 开框即拉不缓存（D-02）、无轮询（WS 即数据流）、页面卸载尽力 close | ✅ 第 2 节 |
| 10 | ADR-018：菜单仅 admin 下发 + requiresAdmin 守卫（readonly 零可达，负空间见 readonly 文档） | ✅ 第 7 节 |
| 11 | 无 📎 Scm* 组件；xterm.js + Naive UI 为栈版本表选型 | ✅ 头部组件体系 |
| 12 | 权威值来源：limits（ready 帧）/候选清单（userOptions）/上限判定——前端不自行推断（R-14 精神） | ✅ 第 4.1/5 节 |
| 13（v1.1） | 空闲临期预告完整链路「idle_warning 帧 → 预告条（不抢占焦点）→『继续使用』/任意键 → resize/input 帧 → 续期撤销」；预告条不写 xterm；前端帧解析白名单同步新增 idle_warning（否则误判违规断开，第 3 节前置声明）；硬上限不预告 | ✅ 第 2 节 / 4.1 / 第 6 节（api D-10/I-08） |
| 14（v1.1） | 粘贴大文本确认完整链路「粘贴事件拦截 → 行数/字符数任一严格大于阈值 → NModal 确认 →『继续粘贴』→ term.paste → 分片 input 帧」；阈值取 ready 帧 limits.pasteConfirm（不自设）；「本次会话不再提示」仅当前标签；超 16KB 输入分片下发（修复 v1.0 超限粘贴被断开的既有缺陷）；**Gate 1 W-07：「继续粘贴」仅鼠标点击生效、回车不绑定，Esc 与关闭弹窗均等于取消** | ✅ 第 2 节 / 4.2 / 4.4（api D-11） |
| 15（v1.1） | Action 仍 2/2、字典零新增（S7/S8 不变；idle_warning 为服务端帧非 Action 非枚举） | ✅ 第 2/3 节 |
| 16（v1.1） | 新增用户可见文案不含内部术语：「因 30 分钟无操作，这个终端将在 … 后断开」「继续使用」「确认粘贴」「即将向终端粘贴 N 行、M 个字符的内容。多行文本会被逐行执行，请确认内容无误。」「本次会话不再提示」「继续粘贴」 | ✅ 第 6 节 / 4.4 |
| 17（v1.2） | 容器内终端窗口复用约定：会话逻辑层支持传入不同 WS 地址（/terminal/session/connect 与 /docker/container/terminal-connect）与标题信息（主机=ready 帧 runUser；容器=预检响应的容器名，docker-mgmt PageSpec 5.9 口径）；**空闲预告与粘贴确认随同源逻辑在容器终端一并生效**（阈值同样取 ready 帧 limits）；不复用新建会话对话框；并发合并计数由服务端 TERM_001 兜底 | ✅ 4.5 / 第 2 节 / 第 6 节（api D-12 / 协议适用声明） |
| 18（v1.2） | 前端实现前置：enums.ts 常量与 parseServerFrame 校验白名单须增补 container_exec / target_gone（否则容器内终端 ready / closed 帧被判为违规帧而断开）；ready 帧可选 target 字段缺省容忍 | ✅ 第 3 节 |
| 19（v1.2） | Action 仍 2/2（容器内终端 2 端点归 docker-mgmt PageSpec 登记，S7 在该文档核对）；字典 Key 数不变、枚举增补值 2 个待入池（2026-11-30 聚合同步后已入池）；新增用户可见文案「容器已停止或已删除，终端已断开」（v1.3 随裁定收窄，原含「被暂停」）不含内部术语（文案已于 v1.4 更新，见行 21） | ✅ 第 2/3 节 |
| 20（v1.3） | 容器暂停口径（主会话裁定，api v1.4）：容器暂停不结束交互通道、不触发断开——target_gone 文案与映射收窄为「容器已停止或已删除」；暂停期间终端无响应、恢复后可继续，空闲与硬时限照常计算；会话逻辑层不为暂停增加专门提示或状态（容器状态在容器管理页可见）；Action 2/2、字典取值不变（S7/S8 不受影响）（文案已于 v1.4 更新，见行 21） | ✅ 第 3 节 / 第 6 节 / 4.5 |
| 21（v1.4） | 断开归因口径统一（主会话裁定以 api-docker-mgmt.md D-22 为准，api v1.5）：容器在会话期间被重启同归 target_gone——通用文案改为「容器已停止、重启或已删除，终端已断开」（细分文案归 docker-mgmt PageSpec 5.9）；closed 帧 reason 不变、无新增枚举值，前端校验白名单不受影响；Action 2/2、字典取值不变（S7/S8 不受影响） | ✅ 第 3 节 / 第 6 节 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.0 | 2026-11-14 | initial | 首次生成：1 页面（终端页 /terminal，code 型——xterm.js 深度集成）、2 Action（1 GET + 1 WS）、2 字典 Key + panel_role 复用、1 Dialog 表单（新建会话：身份来源 radio + 系统用户 select）、0 列表页/0 详情页（N/A 判定有据：帧反馈等价承载）；多标签上限=并发阈值 5、closed 帧 6 原因断开反馈（重连/重登/关闭分级）、背压丢弃提示、菜单仅 admin 下发为本阶段核心交互定义 |
| v1.1 | 2026-11-30 | interface_changed（消息层 additive）/ rule_added | v0.7 迭代增量（api v1.2 同步，D0 报告 B3 空闲临近到期预告 / E2 粘贴大文本确认）：①**空闲临期预告**——终端主体上方预告条（NAlert warning，不写 xterm、不抢占焦点，逐秒倒计时；「继续使用」按钮发 resize 帧续期，任意键/调整窗口同样续期并撤销；非激活标签标题橙色后缀；倒计时归零转「即将断开…」至 closed 帧），第 6 节新增要素表、4.1 布局 +预告条行、第 2 节纪律 +idle_warning 帧/续期两行；②**粘贴大文本确认**——4.2 +粘贴拦截行（行数/字符数任一严格大于阈值且未勾选不再提示 → 确认框）与分片下发行，新增 4.4 粘贴确认弹窗（标题「确认粘贴」、行数/字符数与逐行执行提示、NCheckbox「本次会话不再提示」仅当前标签、「取消」/「继续粘贴」唯一触发下发、断开自动关闭丢弃）；③修正 4.2「帧上限」行——v1.0「前端不构造超限帧」对粘贴不成立，改为 sendInput 分片；④第 3 节 +局部常量（ready 帧下发的阈值）与**前端帧解析白名单须同步新增 idle_warning 的实现前置声明**；⑤第 8 节 +检查 13~16。**Action 2/2 不变（S7）；字典零新增（S8）**；readonly 零可达不变（见 readonly v1.1） |
| v1.2 | 2026-11-30 | rule_added / enum_value_added（跨模块同步，本页 Action 不变） | 跨模块同步增量（docker-mgmt v1.3 容器内终端——复用本页会话逻辑层；api-terminal.md v1.3、D1 三文档 v1.2、PRD v1.2 同步）：①新增 4.5「容器内终端窗口复用约定」——会话逻辑层与纯宿主 AppTerminal 分层，需支持传入不同 WS 地址（主机 /terminal/session/connect 与容器 /docker/container/terminal-connect）与标题信息（runUser 与 ready 帧 target.name）；**空闲预告与粘贴确认随同源逻辑在容器终端一并生效**；不复用新建会话对话框；并发合并计数由服务端 TERM_001 兜底；②第 3 节字典取值 +container_exec / target_gone（均标注「需入池」）、断开原因文案 +target_gone 行、新增「前端枚举常量与帧解析同步」实现前置声明；③第 1 节 tabs[] +target 可选字段与分层约定；第 2 节 S7 说明补容器内终端端点归属、会话元信息 +target；4.2 粘贴行、第 5 节身份来源 radio（不含 container_exec）、第 6 节断开反馈 +target_gone 行与预告条适用范围声明；④第 8 节检查 2/6 更新为 7 值 / 7 原因，+检查 17~19。**Action 2/2 不变（S7）；字典 Key 数不变、枚举增补值 2 个待入池（S8；2026-11-30 聚合同步后已入池）**；readonly 零可达不变且明示覆盖容器内终端（见 readonly v1.2） |
| v1.3 | 2026-11-30 | rule_changed（文案与映射收窄） | 裁定同步增量（主会话裁定：容器暂停与终端断开；api-terminal.md v1.4、PRD v1.3、BA v1.3 同步）：①第 3 节断开原因文案 target_gone 由「容器已停止、被暂停或已删除，终端已断开」改为「容器已停止或已删除，终端已断开」——容器暂停只冻结进程、不结束交互通道，不再视为断开原因；第 6 节断开反馈映射同步；②会话逻辑层对暂停不增加专门提示或状态（暂停期间终端无响应、恢复后可继续，空闲与硬时限照常计算——容器状态在容器管理页可见）；③第 8 节检查 19 引用文案更新，+检查 20；唯一数据源版本更新（api v1.4）。**Action 2/2 不变（S7）；字典取值不变（S8）**；readonly 无同步项（无相关文案） |
| v1.4 | 2026-11-30 | rule_changed（文案与映射统一） | 裁定同步增量（主会话裁定：断开归因以 api-docker-mgmt.md D-22 为准；api-terminal.md v1.5、PRD v1.4、BA v1.4 同步）：①第 3 节断开原因文案 target_gone 改为「容器已停止、重启或已删除，终端已断开」——容器在会话期间被重启同归此原因（通用文案；细分文案归 docker-mgmt PageSpec 5.9），第 6 节断开反馈映射同步；②第 8 节 +检查 21；唯一数据源版本更新（api v1.5）。**Action 2/2 不变（S7）；字典取值不变（S8）**；readonly 无同步项（无相关文案）；**同日收尾订正（不升版本）**：头部组件体系「无激活栈 profile」订正为 go-vue3 现状口径（沿 api-firewall.md / docker-mgmt PageSpec 先例）；第 3 节与第 8 节的「需入池 / 待入池」表述更新为已入池；**Gate 1 订正（不升版本，2026-11-30）**：①**交互规则变更（W-07，主会话裁定）——粘贴确认弹窗不把回车绑定到「继续粘贴」**：4.4「确认类按钮纪律」行整句改写（原「Enter/Esc 默认映射到『继续粘贴』/『取消』（NModal 默认行为保留）」作废——NModal 并无回车默认行为），改为「继续粘贴」仅鼠标点击生效、Esc 与关闭弹窗均等于取消（不下发任何内容）；4.4「弹窗」行补弹窗内灰字说明「只有点击『继续粘贴』才会粘贴；按 Esc 或关闭此窗口都不会粘贴。」、「按钮」行注明仅鼠标点击；第 8 节行 14 同步。理由：粘贴后习惯性回车会直接确认，削弱 D0 Q6「超阈值弹确认」的防误触目的；②W-06——文末 FX 脚注自查项计数由 19 项订正为 21 项（v1.0 12 + v1.1 4 + v1.2 3 + v1.3 1 + v1.4 1），第 8 节行 19 / 20 末尾加注「文案已于 v1.4 更新，见行 21」；③I-06——4.5「会话逻辑层」行与「断开反馈」行、第 6 节 target_gone 行措辞与 docker-mgmt PageSpec 5.9 对齐（窗口标题容器名取自预检响应；target_gone 为自动重拉容器清单 +「关闭」，非「关闭并刷新」按钮），第 8 节行 17 同步 |

> FX 质量清单说明：FX-001~FX-141 逐条清单文件未随引擎 0.5.2 payload 发布（monitoring/panel-core/account-auth/service-mgmt 先例同口径复核），本节按分册 9 节结构逐节落实，并以第 8 节全局一致性自查（21 项：v1.0 12 项 + v1.1 4 项 + v1.2 3 项 + v1.3 1 项 + v1.4 1 项——Gate 1 W-06 订正，原写 19 项）替代可机械执行部分；全量 141 项留待 Gate 1 validation 执行。
