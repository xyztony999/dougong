# 斗拱面板 防火墙（firewall）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v1.1 |
| 状态 | 稳定 |
| 最后更新 | 2026-11-30（v1.1 v0.7 迭代 C9 D3：+9 接口（3 读 + 6 写）——服务规则 ×3、IP 黑白名单 ×3、区域 ×3；FW_011~015；firewalld 端口规则动作面扩 deny/reject；FW_005 触发面扩至端口 / 来源 / 区域三维度；backend/status 增 capabilities；零 DDL，迁移 024 未使用；**同日收尾订正（不升版本）**：文档头「接口规约」改为 go-vue3 现状口径〔原写「无激活技术栈」〕；增量 F 节「设计决策（增补）」标注为摘录〔权威定义见 1.3 表〕；**同日二次收尾（不升版本）**：来源维度的来源地址取数口径引用 api-panel-core.md D-P25——面板经同机 nginx 回源时默认可取到访客地址；取不到则从严、一律二次确认（D-16 / 3.2 / 6.1 / 增量 F）；**聚合同步后（2026-11-30）**：domain-model.md v1.30 已登记 firewall 域三个投影实体，输入行同步；M1~M5 复跑全部通过；**2026-12-01 Gate 1 订正（不升版本）**：FW_004 说明列改为「firewalld×limit；none 后端全部动作」并订正错误码计数 10→15（对齐 D-01/D-13 与 D0 §8.1 裁决 deny→drop、reject→reject）；「来源地址取不到」改为「无法归因到具体访客地址」并给出判定口径（D-16 / 3.2 / I-15 / isClientSource / 4.3.4 两接口，Gate 1 W-02 裁定）；DeleteRule 契约注释补富规则分派（I-01）；6.1 v1.1 变更类型去除 enum_value_changed（I-02）） |
| 输入 | prd-firewall.md v1.1（v1.0 基线完备性检查通过：G 5/5、T 适用 4/4、N 4/4；v1.1 增量复核通过——FR-08~16、FR-04/05/07 修订、待对齐-10~13 本文档落定）、domain-model.md v1.12 → **v1.30（2026-11-30 聚合同步：firewall 域已登记 firewall_service_rule / firewall_address_rule / firewall_zone 三个后端实况投影实体——零新聚合根、零持久化、迁移 024 留空；v1.12 时仅 1 实体 firewall_rule）**、d0-clarification-firewall.md、d0-clarification-v0.7-iteration-2026-11-30.md（C9）、D1 三文档（BA/AA/FL v1.1，FL 附录B 口径-2 修订、口径-6~9） |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3；**2026-11-30 订正**——本格原写「无激活技术栈（ACTIVE_STACKS 为空）——按通用 REST/JSON 契约设计」，与 profile 已激活 go-vue3 的现状不符）；认证=HttpOnly Cookie 会话 + CSRF token（R-02，复用 account-auth）；鉴权=RBAC 两角色边界矩阵（ADR-018）；外部命令一律字面量参数数组（R-08）；**包络字段沿全项目既有契约 `message`（栈规约 §1 `msg` 的项目级统一偏差，沿 api-env-mgmt.md 等模块先例）；路径沿项目三段式 `/domain/resource/action`（G1-08，栈规约 §3 REST 形态的项目级裁剪）；清单响应沿项目 `{items, total}` 先例（栈规约 `records` 的项目级统一偏差；本模块清单不分页，D-02）**；**零持久化**（kb 拍板：无表、无 DDL、无 SQL；ufw/firewalld 交互经 firewallx 适配器命令通道，R-08 参数数组） |

## 1. 模块设计概述

### 1.1 业务背景及目标

防火墙是斗拱面板 M7 里程碑的主机网络入口安全模块，也是「识别即接管」哲学（R-15）在防火墙维度的承载：服务器上既有的 ufw / firewalld 后端不安装、不切换、不替换——进入防火墙业务时自动探测（ufw 优先），均无时以引导提示呈现（不将「无后端」误呈现为「无规则」）；识别后提供端口级规则的查看、添加、删除（命令一律参数数组 R-08，操作即时生效并审计 R-03）与监听端口开放状态对照。本模块误操作风险为全面板最高（错误删除可封锁面板自身访问入口），面板端口保护为服务端强制的两段式确认（M7 明示硬项）。只读用户同等查看规则与对照视图（ADR-018「全可看」）。服务对象：单机自托管的管理员（admin）与只读用户（readonly）。**v1.1（v0.7 迭代 C9）**：治理对象由端口规则一类扩为四类——端口规则（firewalld 下新增丢弃 / 拒绝动作）、服务规则（firewalld）、IP 黑白名单（ufw / firewalld）与区域（firewalld 的查看与切换）；三类新对象同为后端实况投影、零持久化，面板端口保护同步扩展到全部新规则路径。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | 后端识别结论查询（类型/运行状态/动作支持面，v1.1 增能力面 capabilities）、端口规则清单（含面板端口标注）、监听端口对照清单（含开放状态；v1.1 起放行判定并入服务规则）、规则添加/删除（面板端口保护两段式确认）；**v1.1：服务规则清单 / 添加 / 删除（firewalld）、IP 黑白名单清单 / 添加 / 删除（ufw / firewalld）、区域配置查看 / 默认区域切换 / 网卡所属区域切换（firewalld）** |
| 本模块不做（接口边界） | ① ~~firewalld zone/富规则管理——二期（PRD OUT-1）~~ **v1.1 部分纳入**（区域查看与切换、端口规则丢弃 / 拒绝、服务规则增删、来源地址规则）；仍不做：直接编辑区域内的服务 / 端口清单、来源地址绑定区域、富规则高级形态（日志 / 优先级 / 时间段 / 端口转发 / 标记 / 地址反转）的增删——只在区域配置中只读呈现原文、临时规则（仅运行态）、面板内触发 firewalld 重载；② ~~IP 黑白名单——二期（OUT-2）~~ **v1.1 已纳入**（条目按来源地址、作用于全部端口）；仍不做：「仅允许名单内访问」一键收紧、按地区封禁、按端口限定的名单条目；③ 出站规则/端口扫描/入侵检测——不做（OUT-3/4）；④ 防火墙后端安装与启停开关——不做（OUT-5；firewalld 服务启停经 service-mgmt）；⑤ 面板监听配置管理——归 panel-core（本模块进程内只读消费其配置值，D-06）；⑥ 认证/鉴权/审计本体——复用 account-auth 中间件与 AuditService.Record（本模块仅声明依赖）；⑦ 模块页面外壳——归 panel-core；⑧ ufw 应用程序配置文件（app profile）规则——不做（D0 C9：ufw 侧只同步 IP 黑白名单）；⑨ 端口转发 / 地址伪装 / ICMP 阻断——不做（材料未列） |
| 与存储的关系 | **零持久化**：无表、无 DDL、无 SQL（kb 拍板；domain-model.md 存储映射说明「firewall→无表」）；firewall_rule 为后端实况投影 |

### 1.3 设计决策

| # | 决策 | 理由 |
|---|------|------|
| D-01 | 后端探测=**每次 GET /firewall/backend/status 即时探测**（无缓存层、按需拉取，monitoring D-01 / service-mgmt D-03 同口径）；响应含 `active/version/supportedActions`（**v1.1 增 `capabilities`**），其中 **supportedActions 为服务端权威计算的端口规则动作支持面**（ufw→全四值 / firewalld→[allow, deny, reject]〔**v1.1 修订**：经富规则表达；limit 不支持〕/ none→[]，FL 口径-2），前端添加入口照此渲染、不自行推断（service-mgmt D-05 canToggleAutostart 同构）；**capabilities 为服务端权威计算的后端能力面**（firewalld→[port_rule, address_rule, service_rule, zone] / ufw→[port_rule, address_rule] / none→[]），前端页签照此渲染（D-19） | 探测为轻量本机判定，按需拉取即最新结论；动作面与能力面判定属后端能力事实，收归服务端权威（R-14 精神）。**关闭 prd-firewall.md 待对齐-1/-9** |
| D-02 | 规则清单**全量返回不分页**：服务端筛选（action?/protocol? 多值逗号分隔）+ 排序（端口数值升序、同端口按 ruleKey 字典序）；响应含 `isPanelPort` 服务端标注（直接命中面板监听端口的规则，D1 口径-5）；**v1.1：随行 backend 摘要增 `zone`**（firewalld 默认区域名；ufw 为 null——规则读取恒针对默认区域，D-12） | 单机规则数量级为数十~百条（PRD N1 量级锁定），全量返回免分页往返；标注判定由服务端统一计算。**关闭 prd 待对齐-5（含分页复核）** |
| D-03 | 规则删除寻址=**ruleKey（后端原生命令定位串）**：ufw 为其 `delete` 子命令接受的 spec 形态（如 `allow 22/tcp`、`deny 8080-8090/udp from 10.0.0.0/8`），firewalld 为端口串（如 `8080/tcp`）；ruleKey 由服务端在 rule/list 组装、前端作**不透明引用**透传回 delete；不使用 ufw 数字序号（其随删除重排、跨请求不稳定） | 规避 ufw numbered 序号不稳定问题；spec 形态即后端删除命令原生入参，无二次翻译失真。**关闭 prd 待对齐-2** |
| D-04 | 监听端口对照口径：**allow 族（allow/limit）规则命中（端口+协议；tcp 族匹配 tcp/tcp6、udp 族匹配 udp/udp6）→ allowed_by_rule，否则 no_allow_rule**；deny/reject 族与来源限制维度不参与两态判定（对照为一阶提示非精确仿真，细粒度研判见规则清单）；`external`=监听地址非 loopback（服务端计算，127.0.0.1/::1 为 loopback）；**v1.1 修订（D-20）：firewalld 下放行类服务规则按其服务的端口集并入 allow 索引**（服务端口集解析失败的服务不计入） | 两态对照忠实回答「有无放行规则」（PRD FR-04），不虚构精确防火墙仿真；loopback 维度支撑「对外监听且无放行规则」的风险敞口提示。**关闭 prd 待对齐-3** |
| D-05 | 校验规则集（R-14 全部服务端执行）：port=`"N"` 或 `"N-M"`（1-65535 且 N≤M）；source 缺省=任意来源、非缺省时为合法 IPv4/IPv6 CIDR；protocol/action ∈ 枚举值域；方向固定入站（MVP 单值维度），**不作为请求参数**（firewall_rule_protocol 单值维度说明见枚举池行） | PRD N1 校验缺口一次落定；方向单值不开放参数避免伪维度。**关闭 prd 待对齐-4** |
| D-06 | 面板端口保护=**服务端强制两段式**：涉险判定=规则端口数值**直接命中**面板监听端口（不分协议、从严口径，MVP 无 HTTPS 协议维度推导）；触发面=create 提交 deny/reject 命中面板端口 + delete 目标为命中面板端口的 allow 族规则（D1 口径-4）；命中且请求未携带 `confirmDanger:true` → FW_005（data 携带命中详情，驱动前端警示与二次确认），确认后重提交放行——保护不阻止操作本身；判定基准=panel-core 监听配置**进程内直读**（internal/config，单体非 HTTP 自调用）；**v1.1 触发面扩展（D-16）**：服务规则（端口维度——按服务的端口集是否覆盖面板端口）、名单条目（来源维度——按条目地址范围是否覆盖当前请求者的来源地址）、区域切换（区域维度——按目标区域是否放行面板端口）；三个维度共用同一 FW_005 两段式语义，data.hit 标识维度 | M7 明示硬项落为服务端守卫（前端警示可绕过、服务端不可）；「端口数值命中」从严禁漏判（协议维度推导留二期同 OUT-7）；进程内直读为零外呼最短路径。**关闭 prd 待对齐-6** |
| D-07 | 等价规则语义**如实透传不静默**：ufw「Skipping adding existing rule」/ firewalld「ALREADY_ENABLED」→ FW_006；删除目标不存在（面板外已删）→ FW_003 | 实况是唯一事实源（零规则台账），后端原生语义如实反馈，与「删不存在不静默成功」幂等口径一致。**关闭 prd 待对齐-7** |
| D-08 | firewalld 写入=**permanent 先写、runtime 后应用两次独立命令**（`--permanent --add-port` 成功后再 `--add-port` 应用运行态；不用 `--reload`——其将全量 permanent 回灌 runtime，可能冲掉面板外 runtime-only 变更）；permanent 成功 + runtime 失败 → FW_007（data 明示两层状态；不回滚 permanent——写入是用户意图，重启后仍生效，PRD N2） | 双写两步非原子（D1 口径-1）的实现落定；--reload 的旁路风险显式规避。**关闭 prd 待对齐-8** |
| D-09 | **操作与审计非同事务**：业务动作在防火墙后端侧（非 SQLite 事务域），动作完成后经 AuditService.Record 独立写入；写入失败重试一次，仍失败记面板运行日志兜底、不影响操作结果返回 | account-auth I-05「同事务」前提是变更落 SQLite；本模块动作不可回滚，强一致不可达成——如实降级并显式声明（service-mgmt D-06 同判） |
| D-10 | 零持久化与混合模式（MIXED）声明：firewall_rule 实际为自管投影（数据源=本机防火墙后端，无外部同步源，R-09），不设 manage_mode 字段；写侧为命令转发（create/delete）非数据 CRUD | kb 拍板不落库；分册 Step 2 默认混合模式，本模块无托管侧（service-mgmt D-07/D-08 同构） |
| D-11 | 三类新对象**各设独立资源**，不改动既有 `rule` 资源：`/firewall/service-rule/*`（仅 firewalld）、`/firewall/address-rule/*`（ufw / firewalld）、`/firewall/zone/*`（仅 firewalld）；既有 `/firewall/rule/*` 仍指端口规则 | 端口规则、服务规则、名单条目、区域的字段集不同——独立资源使各清单同构、表格列明确、ruleKey 语义单一；v1.0 的 5 个接口契约零破坏（仅 supportedActions 取值扩展与响应增字段，向后兼容） |
| D-12 | **firewalld 下规则读取与增删恒作用于默认区域**（与 v1.0 既有命令未带 `--zone` 的实际行为一致，显式落定）；rule / service-rule / address-rule 三份清单响应随行携带 `backend.zone`（默认区域名，ufw 为 null）；区域切换改变默认区域后清单所呈现的区域随之变化 | 默认区域是 firewalld 对「未指定区域的网卡与新连接」的处理单位，面板清单若不标明所属区域会误导；显式呈现零成本 |
| D-13 | firewalld 端口规则动作面扩展的实现：**allow ∧ 无来源 → `--add-port`（原生，不变）；其余（allow ∧ 有来源〔v1.0 既有〕、deny、reject，含带来源）→ 富规则** `rule [family="ipv4 \| ipv6" ] [source address="S" ] port port="P" protocol="tcp \| udp" accept \| drop \| reject`；动作映射 allow→accept、deny→drop、reject→reject；limit 仍不支持（FW_004） | `--add-port` 只能表达放行；富规则可表达来源与丢弃 / 拒绝；沿既有清单解析口径（accept→allow / drop→deny / reject→reject，firewallx 既有 parseRichRule），新增条目在清单中天然可见可删。**关闭 PRD FR-05 修订项** |
| D-14 | 服务规则形态：**无来源 ∧ allow → 原生 `--add-service=<name>`**（清单条目 ruleKey=`service:<name>`）；其余（带来源 / deny / reject）→ 富规则 `rule [family="ipv4 \| ipv6" ] [source address="S" ] service name="<name>" accept \| drop \| reject`（ruleKey=富规则原文）。清单=默认区域 `--list-services`（原生条目）+ `--list-rich-rules` 中的服务类富规则；可添加的服务名候选=`--get-services`，随清单响应下发 `availableServices`；服务名校验=形态白名单 + 存在于候选清单（FW_012） | 原生服务条目是 firewalld 的惯用形态（与 `--list-services` 输出一致、面板外工具可读）；删除按 ruleKey 前缀分派（`service:` → `--remove-service`，否则 `--remove-rich-rule`）——ruleKey 对前端仍为不透明引用（D-03 同口径） |
| D-15 | 名单条目形态（双后端）：**ufw `ufw <action> from <addr>`**（清单来源=`ufw status` 中 To 为 Anywhere 的来源规则行；ruleKey=`<action> from <addr>`）；**firewalld 富规则** `rule family="ipv4 \| ipv6" source address="<addr>" accept \| drop \| reject`（清单来源=`--list-rich-rules` 中仅含 source、不含 port / service / forward 等其他元素的行；ruleKey=富规则原文）。动作面固定 allow / deny / reject（不提供 limit）；条目作用于全部端口；`listType` 由 action 派生（allow 族→whitelist，deny / reject→blacklist）；地址校验=单个 IP 或 CIDR（FW_011） | 两种后端对「按来源放行 / 拒绝」各有惯用表达，面板以统一投影呈现；来源维度的规则在 v1.0 清单解析中被归为「非端口级」跳过，v1.1 单独成表使存量条目可见可删；不做速率限制避免与黑名单语义混淆。**关闭 PRD FR-11~13** |
| D-16 | 面板端口保护**三维度**（扩展 I-05 / D-06）：① 端口维度（v1.0 既有，服务规则同判——按服务端口集覆盖面板端口；解析失败按「无法判定」从严处理）；② **来源维度**：名单条目作用于全部端口、必然覆盖面板端口，以条目地址范围是否覆盖**当前请求者来源地址**为涉险依据（取数统一走 panel-core 的来源地址解析口径——api 层 `c.ClientIP()` 传入，可信代理规则见 api-panel-core.md D-P25：默认信任本机回环地址，其余可信代理在配置文件登记，键名与默认值以该文档配置项表为准；**面板经同机 nginx 回源时默认可取到访客地址；来源地址无法归因到具体访客 → 从严视为命中，一律二次确认**——2026-11-30 用户裁决；**「无法归因到具体访客地址」的判定（2026-12-01 Gate 1 裁定 W-02）**：X-Forwarded-For 缺失或其中除可信代理外无有效地址，**且**直连对端地址为回环地址 / 面板自身 / 不可路由地址（即 D-P25 的回退分支取到的是非访客地址）；判定与 D-P25 的可信代理列表及 XFF 解析规则同源，在本模块服务端完成、不新增 panel-core 契约；原「解析为空串」表述作废——D-P25 下 XFF 缺失 / 非法即回退对端地址，空串分支几乎不可达，同机 nginx 未透传 XFF 恰是取不到访客地址的主场景）；③ **区域维度**：目标区域在运行态或永久配置下任一未放行面板端口（D-17）。FW_005 data 增 `hit`（panel_port / client_source / zone_switch）与 `address` / `zone` / `clientIp` 可空字段；保护语义不变（警示 + 二次确认，不阻止操作） | 任务硬约束「面板端口保护在新规则路径上保持」；来源维度针对「管理员把自己挡在面板之外」这一与端口自锁同源的风险；区域维度针对「切到不放行面板端口的区域」；从严口径与 D-06 一致。来源取数不另建口径：复用 panel-core 全站唯一的来源地址解析（D-P25），与访问频次分桶、会话来源记录同源。**关闭 PRD FR-07 修订项 / prd 待对齐-13**（取数口径 2026-11-30 按 D-P25 与用户裁决更新） |
| D-17 | 区域「是否放行面板端口」判定（`allowsPanelPort`，读取时派生）：目标动作为 ACCEPT → true；目标动作为 DROP 或 %%DROP%% → false；其余（default / %%REJECT%% / REJECT 及未显式设置）→ 面板端口 ∈ 区域端口 ∪ 区域各服务的端口集 ∪ 放行类端口富规则 → true，否则 false；任一服务端口集解析失败 → null（无法判定）。清单标注取运行态；切换保护对**运行态与永久配置各评估一次**，任一为 false 或 null 即涉险 | 从严禁漏判（D-06 同哲学）：面板写侧恒双写，运行态决定即时可达性、永久配置决定重载后的可达性，两层都放行才能排除自锁；逐服务端口集按请求缓存控制命令数。**关闭 prd 待对齐-11** |
| D-18 | 区域切换双写：默认区域 `--permanent --set-default-zone=Z` 成功后再 `--set-default-zone=Z`；网卡改绑 `--permanent --zone=Z --change-interface=I` 成功后再 `--zone=Z --change-interface=I`；两步非原子——permanent 成功 + runtime 失败 → FW_007（不回滚 permanent，D-08 同语义）；不使用 `--reload`（同 D-08 风险口径）；目标状态已达成（已是默认区域 / 网卡已属目标区域）→ 不执行、返回 `changed:false`、不记审计 | 与端口规则双写同一契约，前端复用 FW_007 部分生效说明；幂等侧的「未发生变更」如实反馈。**关闭 prd 待对齐-12** |
| D-19 | 后端能力面 `capabilities`（backend/status 增字段，服务端权威）：firewalld→[port_rule, address_rule, service_rule, zone]；ufw→[port_rule, address_rule]；none→[]。访问当前后端不具备的能力面接口 → FW_013（**不返回空清单**——「后端不支持 ≠ 无规则」，与 FW_009 同判） | 与 supportedActions 同构：能力面属后端事实，前端页签照此渲染、不自行推断；空清单会误导「没有规则」。**关闭 PRD FR-08/FR-14 / FL 口径-9** |
| D-20 | 监听端口对照基准扩展：firewalld 下**放行类服务规则按服务端口集并入 allow 索引**（端口 + 协议族匹配同既有口径；解析失败的服务不计入）；ufw 下不变（应用程序配置文件规则 OUT-8）。读取成本：服务端口集（`--info-service`）按请求内缓存，同一服务只解析一次 | 不并入会出现「放行了 http 服务却提示 80 端口无放行规则」的误导；仍为一阶提示非精确仿真（D-04 口径不变）。**关闭 PRD FR-04 修订项 / prd 待对齐-10 清单部分** |

### 1.4 领域对象总览

| 领域对象 | 分类 | 承载 | 服务接口 |
|---------|------|------|---------|
| firewall_rule（防火墙端口规则投影，ruleKey 标识） | 实体 | 后端实况投影集合（进程内，读取时整集合刷新，D-10 无表） | /firewall/{backend/status, rule/list, rule/create, rule/delete, port/list} |
| firewall_service_rule（服务规则投影，v1.1，仅 firewalld） | 实体 | 默认区域服务规则的后端实况投影集合（原生服务条目 + 服务类富规则；读取时刷新，无表） | /firewall/service-rule/{list,create,delete} |
| firewall_address_rule（来源地址规则 / IP 黑白名单条目投影，v1.1，ufw / firewalld） | 实体 | 来源地址规则的后端实况投影集合（读取时刷新，无表） | /firewall/address-rule/{list,create,delete} |
| firewall_zone（区域配置投影，v1.1，仅 firewalld） | 实体 | 全部区域运行态配置的后端实况投影集合（读取时刷新，无表） | /firewall/zone/{list,set-default,bind-interface} |

无聚合根（D2 判定：A1-A4 全不通过——规则事实源在 ufw/firewalld 侧、终模块无跨域引用、面板增删仅为通道之一、无状态机；v1.1 三个新实体同构判定）；无子流程（增删与区域切换为单动作即时执行，domain-model.md 第四部分声明）；无关联领域对象（panel-core 监听配置为实况值消费非聚合 ID 引用，D-06；主机网卡清单与当前请求者来源地址同为实况值消费，D-16）；无领域事件与 MQ（单机单体，R-09；审计为进程内 OHS 出站调用，D-09）。监听端口清单条目与对照结论为过程数据（读取响应即消亡，domain-model.md 第三部分注），经 /firewall/port/list 呈现、不入领域对象；**v1.1 的派生值同为过程数据**——服务端口集解析结果、条目「是否覆盖当前请求者」标注、区域「是否放行面板端口」判定、服务名候选清单（均读取时派生 / 投影，不缓存）。

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| account-auth | 遵奉者 + OHS 消费 | 全部接口位于 Cookie 会话后（R-02，AuthRequired）；readonly 同等查看、写操作 admin 专属（ADR-018，RoleRequired + AUTH_008 边界拒绝）；写接口 CSRF（R-02，CsrfGuard）；审计写入 AuditService.Record（R-03，D-09 降级语义） |
| panel-core | 消费（配置值读取） | 面板监听端口经 internal/config 进程内直读（D-06），作 isPanelPort 标注与涉险判定基准（v1.1 起同为服务规则标注与区域放行判定的基准，D-16 / D-17）；外壳挂载归 panel-core |
| 本机 ufw / firewalld | 投影与动作源 | firewallx 适配器命令通道（R-08 参数数组禁 shell）；本机系统组件非外部业务系统，无 ACL 必要（R-09 零外呼）；非外部系统对接（与 monitoring/service-mgmt/database-mgmt 本机资源口径一致）；**v1.1：富规则串由服务端模板拼装（字段经校验后作为独立参数元素 `--add-rich-rule=<rule>` 传入），不拼接任何未经校验的用户输入** |
| 主机网卡清单（系统实况，v1.1） | 只读数据源 | 与监听端口取数同源的 netlisten 通道（gopsutil 纯库直读，D1 口径-3）；zone/list 呈现各网卡所属区域、zone/bind-interface 校验网卡存在 |
| 前端防火墙页 | 唯一消费方 | 仅经 5 个 HTTP 接口消费（5.1）；**v1.1 起共 14 个接口**（+9：服务规则 ×3、名单 ×3、区域 ×3）；无其他业务模块依赖本模块 |

> 跨聚合根设计（第 2 章）：不适用——本模块无聚合根（工具类裁剪矩阵第 2 章「—」），对象级约束以不变量形式列于 4.1.1。

## 3. 应用/基础设施层设计

### 3.1 接口规范

| 项 | 规范 |
|----|------|
| 路径格式 | `/firewall/{resource}/{action}` 三段式（域=firewall；资源=backend / rule / port；**v1.1 增 service-rule / address-rule / zone**；动作段 v1.0 含 3 查询 + 2 写，**v1.1 增 3 查询 + 6 写**：list×3、create×2、delete×2、set-default、bind-interface）；资源单数（与 account-auth/service-mgmt 资源单数风格一致；多词资源用连字符） |
| HTTP 方法 | 读=GET（status；rule / port / service-rule / address-rule / zone 的 list），写=POST（create / delete / set-default / bind-interface，面板内部契约，account-auth D-07 同一约定） |
| 响应格式 | `{"code": 0, "message": "ok", "data": {...}}`；code=0 成功，非 0 见 3.4 错误码（与 account-auth D-07 同一契约） |
| 时间格式 | ISO-8601 UTC（公共约定）；generatedAt 为投影生成时刻 |
| 认证 | 复用 account-auth：HttpOnly Cookie `dg_session`（AuthRequired） |
| CSRF | 全部 POST 须带 `X-CSRF-Token` 头（R-02，CsrfGuard）；GET 豁免 |
| 中间件链 | AuthRequired → CsrfGuard（POST）→ RoleRequired（读=admin+readonly，写=admin） |
| 用户类型标注 | 读接口：admin+readonly（ADR-018 全可看）；写接口：admin（readonly 无界面入口 + 越界 AUTH_008 全局边界拒绝） |

### 3.2 依赖与约束

| 依赖 | 类型 | 约束 |
|------|------|------|
| account-auth 中间件 | 框架 | AuthRequired/CsrfGuard/RoleRequired 注册顺序见 3.1；不得自建会话解析与角色判定 |
| account-auth AuditService.Record | OHS | 操作审计经其写入（R-03）；失败重试一次后日志兜底（D-09），不得自建审计表 |
| 本机 ufw/firewalld（firewallx 适配器） | 数据源与动作通道 | 全部交互参数数组执行（R-08，禁 shell 拼接）；命令超时 30s（编译期常量）；通道失败归一 FW_008/FW_010 语义 |
| panel-core internal/config | 配置值读取 | 面板监听端口进程内只读直读（D-06）；不反向写、不持有其聚合引用 |
| 监听端口取数通道 | 系统实况读取 | 与系统监控采集统一取数来源（D1 口径-3），单一只读通道；部分失败条目置空标注不虚构 |
| panel-core | 框架 | 路由组挂载 `/firewall`；不得越界承载业务逻辑 |
| HostInterfaceSource（主机网卡清单，v1.1） | 系统实况读取 | 实现为 adapter/netlisten 同源通道（gopsutil）；zone/list 与 zone/bind-interface 的唯一网卡清单来源；取数失败如实报错、不返回虚构清单 |
| 当前请求者来源地址（api 层 `c.ClientIP()`，v1.1） | 请求上下文（取数口径=panel-core 来源地址解析，api-panel-core.md D-P25） | 由 handler 传入 service，作为来源维度涉险判定与 isClientSource 标注的依据；可信代理规则沿 D-P25（默认信任本机回环地址，其余可信代理在配置文件登记）——面板经同机 nginx 回源时默认可取到访客地址；**无法归因到具体访客地址**（XFF 缺失或其中除可信代理外无有效地址，且直连对端为回环 / 面板自身 / 不可路由地址——D-16，2026-12-01 Gate 1 裁定）时从严视为命中、一律二次确认；经未登记的远端代理 / CDN 回源时来源为代理地址，管理员可在面板设置页核对本次识别结果（api-panel-core.md D-P25）；日志与审计 detail 可记录该地址 |
| firewallx 扩展（v1.1） | 数据源与动作通道 | 新增命令全部参数数组执行（R-08）；单命令 30s 上限不变；富规则串为服务端模板拼装的独立参数元素；zone 类命令按需带 `--permanent` |

### 3.3 权限模型

角色：admin / readonly（panel_role 固定枚举）；本模块无访客可达面（全部位于登录会话后）。

**接口权限矩阵**：

| 接口 | admin | readonly | CSRF |
|------|-------|----------|------|
| GET /firewall/backend/status | ✓ | ✓（ADR-018 全可看，含无后端结论） | —（GET） |
| GET /firewall/rule/list | ✓ | ✓（ADR-018 全可看） | —（GET） |
| GET /firewall/port/list | ✓ | ✓（ADR-018 全可看） | —（GET） |
| POST /firewall/rule/create | ✓ | ✗（无界面入口 + AUTH_008 边界拒绝，ADR-018） | ✓ |
| POST /firewall/rule/delete | ✓ | ✗（同上） | ✓ |
| GET /firewall/service-rule/list（v1.1） | ✓ | ✓（ADR-018 全可看） | —（GET） |
| POST /firewall/service-rule/create（v1.1） | ✓ | ✗（无界面入口 + AUTH_008 边界拒绝，ADR-018） | ✓ |
| POST /firewall/service-rule/delete（v1.1） | ✓ | ✗（同上） | ✓ |
| GET /firewall/address-rule/list（v1.1） | ✓ | ✓（ADR-018 全可看） | —（GET） |
| POST /firewall/address-rule/create（v1.1） | ✓ | ✗（同上） | ✓ |
| POST /firewall/address-rule/delete（v1.1） | ✓ | ✗（同上） | ✓ |
| GET /firewall/zone/list（v1.1） | ✓ | ✓（ADR-018 全可看） | —（GET） |
| POST /firewall/zone/set-default（v1.1） | ✓ | ✗（同上） | ✓ |
| POST /firewall/zone/bind-interface（v1.1） | ✓ | ✗（同上） | ✓ |

数据权限规则：无行级隔离——规则与对照视图两角色可见集完全一致；角色差异仅体现在写接口（admin 专属）。readonly 越界由全局中间件 RoleRequired 拦截返回 AUTH_008（附边界原因），接口层不自建权限分支。**v1.1**：服务规则 / 名单 / 区域三类清单同为两角色可见集一致（「是否覆盖当前请求者」标注按各请求者自身来源计算，属预警线索非数据隔离）；六类写接口 admin 专属。

### 3.4 公共规范

**错误码**（FW_ 前缀为本模块新增 15 个——v1.0 10 + v1.1 5〔FW_011~015〕；鉴权/CSRF/越界复用 account-auth 码族；**2026-12-01 Gate 1 订正**：原写「新增 10 个」未计入 v1.1 五码）：

| code | 标识 | HTTP 语义 | 说明 |
|------|------|----------|------|
| 0 | OK | 成功 | — |
| FW_001 | INVALID_RULE_PARAM | 参数错误 | 端口/端口段/协议/动作取值非法（1-65535、N≤M、枚举值域；R-14/D-05） |
| FW_002 | INVALID_SOURCE | 参数错误 | 来源限制 CIDR 非法（须为 IPv4/IPv6 网段格式）——IPv4/IPv6 网段格式校验（D-05） |
| FW_003 | RULE_NOT_FOUND | 拒绝 | 删除目标规则不存在（可能已在面板外被删除）——删除目标不存在（面板外已删，D-07；不静默成功） |
| FW_004 | ACTION_NOT_SUPPORTED | 拒绝 | 该动作不在当前防火墙后端支持面内（**firewalld×limit**；none 后端全部动作；I-04/D-01/D-13——**2026-12-01 Gate 1 订正**：原写「firewalld×deny/reject/limit」，与 D-01 v1.1 修订〔firewalld 动作面 allow/deny/reject，limit 不支持〕、D-13 动词映射〔deny→drop、reject→reject 经富规则〕及 D0 §8.1 裁决相反） |
| FW_005 | PANEL_PORT_AT_RISK | 需二次确认 | 操作可能使面板失去访问入口，需二次确认——面板端口涉险且未确认（data 携带命中详情；req.confirmDanger=true 后放行，I-05/D-06）；**v1.1：三维度共用**——data.hit 标识 panel_port（端口维度：端口规则 / 服务规则）/ client_source（来源维度：名单条目）/ zone_switch（区域维度），见 D-16 |
| FW_006 | RULE_ALREADY_EXISTS | 参数冲突 | 等价规则已存在（ufw skipping/firewalld already enabled 语义透传，D-07） |
| FW_007 | RUNTIME_APPLY_FAILED | 部分生效 | 规则已写入永久配置，但运行态应用失败（重启后生效）——firewalld permanent 已写入、runtime 应用失败（data 两层状态；不回滚，D-08） |
| FW_008 | BACKEND_EXEC_FAILED | 操作失败 | 防火墙后端命令执行失败（权限不足/后端内部错误；data.reason 如实携带） |
| FW_009 | NO_BACKEND_DETECTED | 拒绝 | 未检测到防火墙后端（ufw/firewalld）——backend=none 时访问规则面（前端应据 status 呈现引导页；**不返回空规则列表**，I-01） |
| FW_010 | BACKEND_NOT_ACTIVE | 通道不可用 | 防火墙后端已识别但当前不可用（未运行）——如 firewalld 服务停止时；不返回过期数据（I-01） |
| FW_011 | INVALID_ADDRESS | 参数错误 | 来源地址非法（须为单个 IP 地址或 IP 网段）——名单条目的来源地址非法（须为单个 IPv4 / IPv6 地址或 CIDR 网段；D-15） |
| FW_012 | INVALID_SERVICE | 参数错误 | 服务名非法或当前系统中不存在该服务（形态白名单 + `--get-services` 存在性；D-14） |
| FW_013 | FEATURE_NOT_SUPPORTED | 拒绝 | 当前防火墙后端不支持此能力（如 ufw 后端访问服务规则 / 区域接口；**不返回空清单**——后端不支持 ≠ 无规则，D-19） |
| FW_014 | ZONE_NOT_FOUND | 不存在 | 区域名非法或不存在（区域清单实况复核；D-18） |
| FW_015 | INTERFACE_NOT_FOUND | 不存在 | 网卡名非法或主机上不存在该网卡（D-18） |
| AUTH_001/002 | （复用） | 401 | 未登录/会话过期——中间件归 account-auth |
| AUTH_003 | （复用） | 403 | CSRF 校验失败（POST） |
| AUTH_008 | （复用）FORBIDDEN | 拒绝 | readonly 越界写操作，附边界原因（ADR-018） |

**枚举**（均在 workspace/01-solution/04-business-enum.md 定义；四个防火墙枚举 D2 已定稿；**v1.1 为引用、无新增枚举**——三类新对象的动作字段复用 firewall_rule_action，区域目标动作 / 地址族 / 能力面等为业务常量或透传属性，不入枚举池）：

| 枚举标识 | 取值 | 用途 |
|---------|------|------|
| firewall_backend | ufw \| firewalld \| none | 识别结论（status 响应 backend 字段；none=无后端引导态） |
| firewall_rule_action | allow \| deny \| reject \| limit | 规则动作（rule / service-rule / address-rule 三类清单的 action 字段 + create 请求参数 + supportedActions 权威面〔端口规则〕）；服务规则与名单条目取值限 allow / deny / reject |
| firewall_rule_protocol | tcp \| udp | 规则协议（rule 响应 protocol 字段 + create 请求参数 + list 筛选参数） |
| listen_port_state | allowed_by_rule \| no_allow_rule | 监听端口开放状态（port/list 响应 openState 字段，读取时派生，D-04） |
| panel_role | admin \| readonly | 权限模型角色（引用，account-auth 定稿） |
| audit_action / audit_result | change \| security / success \| failure | 操作审计类别与结果（引用，account-auth 定稿） |

**业务常量**（操作审计细粒度动作码，非枚举池条目）：`firewall_rule_created / firewall_rule_deleted`（action 列存此码，category=audit_action.change，object_type=`firewall_rule`，object_id=ruleKey）；**v1.1 增**：`firewall_service_rule_created / firewall_service_rule_deleted`（object_type=`firewall_service_rule`）、`firewall_address_rule_created / firewall_address_rule_deleted`（object_type=`firewall_address_rule`）、`firewall_zone_default_changed / firewall_zone_interface_changed`（object_type=`firewall_zone`，object_id=区域名）。

**业务常量**（操作参数，非枚举池条目）：

| 常量 | 值 | 说明 |
|------|-----|------|
| 后端命令超时上限 | 30s | firewallx 适配器单命令等待上限（编译期常量；超时归一 FW_008） |
| 端口形态 | `^([1-9]\d{0,4})(-([1-9]\d{0,4}))?$` + 1-65535 + N≤M | FW_001 校验依据（D-05） |
| confirmDanger 字段 | boolean，缺省 false | FW_005 两段式确认载体（I-05/D-06）；**v1.1 起服务规则 / 名单条目 / 区域切换的写接口同带此字段**；每次涉险操作独立要求、不记忆 |

**业务常量**（v1.1 新增，非枚举池条目）：

| 常量 | 值 | 说明 |
|------|-----|------|
| capabilities 取值 | port_rule / address_rule / service_rule / zone | backend/status 响应 capabilities 字段（服务端权威能力面，D-19） |
| 服务规则与名单条目动作面 | allow / deny / reject（固定三值，两后端一致） | 不随后端变化，故不设动态字段；不提供 limit（D-15） |
| firewalld 富规则动词映射 | allow→accept / deny→drop / reject→reject | 服务端模板拼装富规则串（D-13 / D-14 / D-15） |
| 名单类型 listType | whitelist（allow 族）/ blacklist（deny / reject） | 由 action 派生的展示值（address-rule/list 响应字段） |
| 地址族 family | ipv4 / ipv6 | 由地址解析派生（address-rule/list 响应字段） |
| FW_005 data.hit | panel_port / client_source / zone_switch | 涉险维度标识（D-16） |
| 地址形态 | 单个 IP 或 CIDR（IPv4 / IPv6） | FW_011 校验依据（net.ParseIP / net.ParseCIDR） |
| 服务名形态 | `^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$` 且存在于 `--get-services` | FW_012 校验依据 |
| 区域名形态 | `^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$` 且存在于区域清单 | FW_014 校验依据 |
| 网卡名形态 | Linux 网卡名（字母数字及 `_ . : -`，≤15 字符）且存在于主机网卡清单 | FW_015 校验依据 |
| ruleKey 形态（v1.1） | 服务规则：`service:<name>`（原生服务条目）或富规则原文；名单条目：ufw `<action> from <addr>`、firewalld 富规则原文 | 前端不透明引用（D-03 同口径）；服务规则删除按是否以 `service:` 开头分派 |
| 区域目标动作 target | firewalld 原值透传：default / ACCEPT / REJECT / DROP / %%REJECT%% / %%DROP%% 等 | 透传属性不枚举化（前端原值呈现）；放行判定口径见 D-17 |
| 面板端口放行判定 | ACCEPT→true；DROP / %%DROP%%→false；其余按端口 ∪ 服务端口集 ∪ 放行类端口富规则覆盖；解析失败→null | D-17；清单标注取运行态，切换保护运行态 + 永久配置双层评估 |

**配置项**：无——命令超时/对照口径为编译期常量与代码逻辑（无用户可配置面）；无新增配置键。

## 4. 领域对象与服务详细设计

> 本模块无聚合根（工具类），本章按领域对象组织；各节保持与先例一致的子节结构（领域模型→状态模型→子流程→接口设计→事件与集成）。

### 4.1 firewall_rule（防火墙端口规则投影，实体 + 识别/对照链路）

#### 4.1.1 领域模型

**表结构组合**：无表（D-10 零持久化）。firewall_rule 驻留进程内，为每次后端读取时重建的投影集合（读取即刷新，无驻留缓存层）；写操作直达后端（命令契约），不经投影对象中转持久化。

**投影条目字段清单**（status/rule/port 响应的共同数据源）：

| 字段 | 类型 | 说明 |
|------|------|------|
| ruleKey | string | 后端原生命令定位串（D-03），投影标识与删除寻址（不透明引用） |
| port | string | 端口显示形（"80" 或 "8080-8090"，D-05 形态） |
| protocol | enum(firewall_rule_protocol) | tcp / udp |
| direction | "ingress"（常量） | 方向固定入站（MVP 单值维度，非枚举池条目；响应呈现用） |
| source | string \| null | 来源限制（CIDR 网段；null=任意来源） |
| action | enum(firewall_rule_action) | allow / deny / reject / limit |
| rawSpec | string | 后端原始语义标识（ufw 规则原文 / firewalld 端口串），与后端自身工具输出互认 |
| isPanelPort | bool | 服务端计算：规则端口数值直接命中面板监听端口（D-06 从严口径，D1 口径-5） |

**监听端口对照条目**（port/list 载荷，过程数据——读取响应即消亡，不入领域对象）：

| 字段 | 类型 | 说明 |
|------|------|------|
| proto / addr / port | string / string / number | 监听套接字三元组（proto 透传 tcp/tcp6/udp/udp6；addr 原样监听地址） |
| process | {pid:number\|null, name:string\|null} \| null | 监听进程（取不到时 null，不虚构——monitoring system_info 同口径） |
| external | bool | 服务端计算：监听地址非 loopback（D-04） |
| openState | enum(listen_port_state) | 对照派生值（allow 族命中端口+协议→allowed_by_rule，D-04） |

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-01 | 投影真实性：rule/port 响应恒为当次后端/系统实况读取快照；无缓存层、无陈旧数据回退；backend=none 访问规则面返回 FW_009（**不返回空规则列表**——无后端≠无规则）；后端已识别但不可用返回 FW_010 | 读取侧保证（每次请求即时读取，D-01） |
| I-02 | 零持久化：firewall_rule 不落库，面板重启无本地规则状态；面板外增删经下次读取如实反映；规则历史不在本模块留存（审计归 account-auth） | 结构保证（无表） |
| I-03 | 命令纪律：全部后端交互经 FirewallGateway 参数数组执行（R-08 禁 shell 拼接），单命令 ≤30s；Gateway 为唯一后端交互出口 | 结构保证（适配层唯一出口） |
| I-04 | 动作面边界：端口规则动作支持面由后端能力决定（ufw 全四值 / firewalld 为 allow、deny、reject〔**v1.1 修订**：经富规则〕/ none 空，FL 口径-2）；越面提交 FW_004；supportedActions 恒为服务端权威计算；服务规则与名单条目的动作面固定为 allow / deny / reject | RuleMutationService 校验（D-01 / D-13） |
| I-05 | 面板端口保护强制：涉险操作未携 confirmDanger=true 必拒（FW_005）；确认后放行——保护为警示语义不阻止操作本身。触发面：**端口维度**（create deny/reject 命中面板端口、delete allow 族规则命中面板端口——端口规则与服务规则同判，v1.0 既有 + v1.1 扩展）；**来源维度**（名单条目：添加黑名单 / 删除白名单且地址范围覆盖当前请求者来源地址，v1.1）；**区域维度**（区域切换后目标区域运行态或永久配置任一未放行面板端口，v1.1） | PanelPortGuard 扩展 + 各写服务编排（D-06 / D-16） |
| I-06 | 双写如实反馈：firewalld 两步命令结果如实呈现（全成=ok / runtime 失败=FW_007 携两层状态 / permanent 失败=FW_008）；任何情况不虚构全成功 | FirewallGateway 结果归一（D-08） |
| I-07 | 可审计：每个 create/delete 调用恰好产生一条审计记录（success/failure 如实；FW_005 拒绝未发生变更不记，R-03 字面口径）；审计写入失败按 D-09 降级并日志兜底 | RuleMutationService 编排 |
| I-08 | 等价规则不静默：已存在 → FW_006；删除不存在 → FW_003（不静默成功，幂等口径） | RuleMutationService 校验（D-07） |

**领域服务**：BackendDetector（探测编排：ufw 优先→firewalld，结论+运行状态+动作面组装）、RuleProjector（规则投影组装+筛选排序+isPanelPort 标注）、PortComparisonService（监听端口×规则投影对照+external 计算）、RuleMutationService（写编排：校验→涉险保护→命令执行→审计）。

#### 4.1.2 状态模型

面板侧无自有状态机写入（I-02 零持久化）；「规则有无即状态」为 D0 拍板口径，规则存在性=后端侧记录的存在与删除，无状态字段流转。

辨析：① backend=ufw/firewalld/none 为每次探测整值刷新的**判定值**（firewall_backend），非状态机；② 后端运行状态（active）为后端自身实况透传属性（面板不提供启停，PRD OUT-5）；③ openState 为规则投影与监听实况的**读取时派生值**（与 instance_conn_state 探测态同构，PRD 第六部分辨析）；④ create/delete 在途为一次性执行过程（P7）；⑤ 无后端引导呈现为 status 结论 none 的降级视图。无审批/驳回环节（面板端口保护二次确认为交互层危险操作防护，非审批流——PRD 第六部分末注）；无状态历史表（操作追溯经 account-auth audit_log）。

#### 4.1.3 子流程设计

无（后端识别为进入模块的只读判定链路、规则增删为单动作即时执行、面板端口保护为提交动作的同步前置守卫、firewalld 双写为命令执行口径——均无独立生命周期状态，domain-model.md 第四部分已声明）。

#### 4.1.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /firewall/backend/status | GET | admin+readonly | 后端识别结论（类型/运行状态/动作支持面） |
| /firewall/rule/list | GET | admin+readonly | 规则投影清单（筛选+面板端口标注） |
| /firewall/port/list | GET | admin+readonly | 监听端口对照清单（开放状态） |
| /firewall/rule/create | POST | admin | 添加规则（面板端口保护两段式） |
| /firewall/rule/delete | POST | admin | 删除规则（面板端口保护两段式） |

**接口详情**（请求/响应/校验）：

- **GET /firewall/backend/status**：无参数。处理：即时探测（D-01，I-01 无缓存）。响应 data=`{backend: firewall_backend, active: bool, version: string|null, supportedActions: [firewall_rule_action], capabilities: [string], generatedAt}`——**v1.1 增 capabilities**（服务端权威能力面，取值 port_rule / address_rule / service_rule / zone，D-19；supportedActions 为端口规则动作面，firewalld→allow/deny/reject）——backend=none 时 active=false、version=null、supportedActions=[]、capabilities=[]（前端据此渲染引导提示页，不调用规则面）；backend=ufw/firewalld 但通道不可用时探测结论仍返回（backend/active 如实），后续规则面调用返回 FW_010。审计：无（查看类）。
- **GET /firewall/rule/list**：query `{action?, protocol?}`——多值逗号分隔（如 `action=allow,limit`），任一值非法 → FW_001（R-14）。处理：后端可用性前置（backend=none → FW_009；不活跃 → FW_010）→ 即时读取全量投影（I-01/I-02）→ 服务端筛选+排序（D-02）→ isPanelPort 标注（D-06）。响应 data=`{items:[{ruleKey, port, protocol, direction, source, action, rawSpec, isPanelPort}], total, backend:{backend, active, zone}, generatedAt}`——backend 摘要随行携带（页头呈现，宿主 S-42-01 结论）；**v1.1：zone=firewalld 默认区域名，ufw 为 null**（D-12）。审计：无（查看类）。
- **GET /firewall/port/list**：无参数。处理：后端可用性前置（同上）→ 监听端口实况读取（统一取数通道）+ 规则投影对照（D-04）。响应 data=`{items:[{proto, addr, port, process, external, openState}], total, generatedAt}`——process 取不到为 null（不虚构）；对照仅入站方向（出站 OUT-3）；风险敞口提示由前端按 `openState=no_allow_rule ∧ external=true` 渲染（D4）。审计：无（查看类）。
- **POST /firewall/rule/create**：req `{port, protocol, source?, action, confirmDanger?}`。校验顺序（R-14/I-04/I-05）：参数值域（port/protocol/action → FW_001；source → FW_002）→ 后端可用（FW_009/FW_010）→ 动作支持面（FW_004，对 supportedActions）→ 面板端口涉险（action∈{deny,reject} 且命中面板端口且 confirmDanger≠true → FW_005，data=`{panelPort, rulePort, action, hint}`）→ 后端执行（等价规则 FW_006；firewalld runtime 失败 FW_007；其他失败 FW_008）。**v1.1：firewalld 下 allow ∧ 无来源走原生 `--add-port`（不变），其余动作或带来源走富规则（D-13）；FW_005 data 增 `hit:"panel_port"`**。成功 data=`{ruleKey, port, protocol, action}`（写入后定位引用）。审计：firewall_rule_created（change；detail={port, protocol, source, action, confirmDanger}；结果按执行实况——FW_006/007/008 为 failure，I-07）。
- **POST /firewall/rule/delete**：req `{ruleKey, confirmDanger?}`。校验顺序：ruleKey 非空（FW_001）→ 后端可用（FW_009/FW_010）→ 存在性（FW_003，实况复核）→ 面板端口涉险（目标为 allow 族且命中面板端口且 confirmDanger≠true → FW_005，data 同上）→ 后端执行（firewalld runtime 失败 FW_007；其他失败 FW_008）。成功 data=`{deleted: true, ruleKey}`。审计：firewall_rule_deleted（change；detail={ruleKey}；结果如实，I-07）。

**跨接口复用规则**：后端可用性前置（FW_009/FW_010 判定）统一由 BackendDetector 结论+通道探测组合承载；涉险判定统一走 PanelPortGuard（读 panel-core 监听配置 + 端口数值直接命中，I-05/D-06）；写操作审计统一走 `AuditService.Record`（D-09）；命令执行统一经 FirewallGateway（I-03）。

**幂等语义**：create 非幂等（等价规则重复提交 FW_006 报错，不静默合并）；delete 非幂等（不存在 FW_003，不静默成功）；status/rule/port 读取无副作用（纯投影）；confirmDanger 每次涉险操作独立要求（不记忆确认，PRD N3）。

#### 4.1.5 领域事件与集成

无 MQ、无领域事件（单机单体，R-09）。「仓储契约」为零持久化替代——**进程内网关/取数契约（非 SQL；R-08 唯一后端交互出口）**：

```
FirewallGateway {
  Detect() (BackendInfo, error)                    // ufw 优先→firewalld 探测（只读；BackendInfo={Type, Active, Version})
  ListRules() ([]BackendRule, error)               // 端口级规则实况投影（I-01/I-02；含原文语义）
  AddRule(spec RuleSpec) (AddResult, error)        // ufw: allow/deny/reject/limit（参数数组）；firewalld: permanent+runtime 双写（D-08，AddResult 含两层状态）
  DeleteRule(ruleKey string) (DelResult, error)    // ufw: delete <spec>；firewalld: 端口条目 --remove-port、富规则条目（ruleKey 含空白即富规则原文——来源类 / 服务类富规则）--remove-rich-rule，均双写（D-08；v1.1 起按 ruleKey 形态分派，D-03/D-13）
}
ListenPortSource { List() ([]ListenPort, error) }  // 监听端口实况（与系统监控采集统一来源，D1 口径-3；单一只读通道）
PanelListenConfig { GetListenPort() (uint16, error) } // panel-core internal/config 进程内只读直读（D-06）
约束：全部命令参数数组执行（R-08 禁 shell 拼接）；单命令 ≤30s；通道错误归一 FW_008/FW_010 语义；
      等价规则/双层结果等后端原生语义如实上抛（D-07/D-08），由 RuleMutationService 映射错误码
```

关联域调用（出站）：`AuditService.Record`（account-auth OHS，操作审计 R-03；D-09 降级语义）；`PanelListenConfig.GetListenPort`（panel-core 配置值读取，D-06）；无其他出站。被调用契约：无（本模块为消费终模块，1.5）。

### 4.2 firewall_service_rule（服务规则投影，v1.1 新增，仅 firewalld）

> 对应 BA 2.3.2 / AA S-64 / PRD FR-08~10。与 4.1 firewall_rule 同构：无聚合根、零持久化、后端实况投影。

#### 4.2.1 领域模型

**表结构组合**：无表（D-10 零持久化不变）。firewall_service_rule 驻留进程内，为每次读取时重建的投影集合（默认区域 `--list-services` 的原生服务条目 + `--list-rich-rules` 中的服务类富规则）；写操作直达 firewalld（命令契约，D-14）。

**服务规则投影条目字段清单**：

| 字段 | 类型 | 说明 |
|------|------|------|
| ruleKey | string | 后端原生命令定位串：原生服务条目为 `service:<name>`；富规则为原文（前端不透明引用，D-14） |
| service | string | 服务名（firewalld 服务目录内的名称，如 ssh / http） |
| source | string \| null | 来源限制（CIDR 网段；null=任意来源） |
| action | enum(firewall_rule_action) | allow / deny / reject（不出现 limit） |
| rawSpec | string | 后端原始语义标识（原生条目为服务名；富规则为原文），与后端自身工具输出互认 |
| isPanelPort | bool \| null | 服务端计算：该服务的端口集覆盖面板端口；**服务端口集解析失败为 null（无法判定，从严按可能命中处理）**，D-16 / D-17 |

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-09 | 能力面边界：本对象仅 firewalld 后端提供；ufw / none 后端访问返回 FW_013，**不返回空清单**（后端不支持 ≠ 无规则） | ServiceRuleService 前置校验（D-19） |
| I-10 | 默认区域作用域：服务规则的读取与增删恒作用于默认区域（命令不显式带 `--zone`，与 v1.0 端口规则的实际行为一致）；默认区域切换后清单呈现新默认区域的服务规则 | 命令组装（D-12） |
| I-11 | 面板端口保护（端口维度）：create 的 action ∈ {deny, reject} 且服务端口集覆盖面板端口或无法判定、delete 的目标为 allow 族且同条件——未携 confirmDanger=true 必拒（FW_005，data.hit=panel_port）；确认后放行 | PanelPortGuard 扩展（按服务端口集判定，D-16） |
| I-12 | 可审计：每个 create / delete 调用恰好产生一条审计（FW_005 拒绝未发生变更不记）；审计写入失败按 D-09 降级并日志兜底 | ServiceRuleService 编排 |

**领域服务**：ServiceRuleProjector（清单组装 + 服务端口集解析〔按请求缓存〕+ isPanelPort 标注）、ServiceRuleService（写编排：校验 → 能力面 → 涉险保护 → 命令执行 → 审计）、PanelPortGuard（扩展：按服务端口集判定，复用既有端口命中判定）。

#### 4.2.2 状态模型

面板侧无自有状态机（有无即状态，与 firewall_rule 同判）。辨析：服务规则存在性=后端侧记录的存在与删除；增删在途为一次性执行过程（P7）；isPanelPort 为读取时派生的标注（服务定义 × 面板监听配置）；无审批 / 驳回环节；无状态历史表（追溯经 account-auth audit_log）。

#### 4.2.3 子流程设计

无（服务规则增删为单动作即时执行，无独立生命周期状态）。

#### 4.2.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /firewall/service-rule/list | GET | admin+readonly | 服务规则清单（默认区域；含服务名候选与面板端口标注） |
| /firewall/service-rule/create | POST | admin | 添加服务规则（原生服务或富规则；面板端口保护两段式） |
| /firewall/service-rule/delete | POST | admin | 删除服务规则（面板端口保护两段式） |

**接口详情**（请求/响应/校验）：

- **GET /firewall/service-rule/list**：无参数。处理：后端可用性前置（backend=none → FW_009；不活跃 → FW_010）→ 能力面（backend≠firewalld → FW_013）→ 读取默认区域原生服务条目与服务类富规则（I-10）→ isPanelPort 标注（服务端口集按请求缓存解析；失败置 null）→ 读取服务名候选。响应 data=`{items:[{ruleKey, service, source, action, rawSpec, isPanelPort}], total, backend:{backend, active, zone}, availableServices:[string], generatedAt}`——availableServices 为可添加的服务名（字典序升序，表单下拉数据源，D-14）。审计：无（查看类）。
- **POST /firewall/service-rule/create**：req `{service, source?, action, confirmDanger?}`。校验顺序（R-14/I-09/I-11）：参数值域（service 形态 → FW_012；source → FW_002；action ∈ {allow, deny, reject} → FW_001）→ 后端可用（FW_009/FW_010）→ 能力面（FW_013）→ 服务存在于候选清单（FW_012）→ 面板端口涉险（action ∈ {deny, reject} 且服务端口集覆盖面板端口或无法判定且 confirmDanger≠true → FW_005，data=`{hit:"panel_port", panelPort, service, action, hint}`）→ 后端执行（等价规则 FW_006；firewalld runtime 失败 FW_007；其他失败 FW_008）。执行形态：无来源 ∧ allow → `--add-service`；其余 → 富规则（D-14）。成功 data=`{ruleKey, service, source, action}`。审计：firewall_service_rule_created（change；detail={service, source, action, confirmDanger}；结果按执行实况）。
- **POST /firewall/service-rule/delete**：req `{ruleKey, confirmDanger?}`。校验顺序：ruleKey 非空（FW_001）→ 后端可用 → 能力面（FW_013）→ 存在性实况复核（FW_003）→ 面板端口涉险（目标为 allow 族且服务端口集覆盖面板端口或无法判定且 confirmDanger≠true → FW_005，data 同上）→ 后端执行（runtime 失败 FW_007；其他失败 FW_008）。成功 data=`{deleted: true, ruleKey}`。审计：firewall_service_rule_deleted（change；detail={ruleKey, service}）。

**跨接口复用规则**：后端可用性与能力面前置统一由 BackendDetector 结论 + capabilities 承载（FW_009 / FW_010 / FW_013 判定）；服务端口集解析在单次请求内按服务名缓存（清单标注、对照索引与涉险判定共用）；涉险判定统一走 PanelPortGuard（I-11）；写操作审计统一走 `AuditService.Record`（D-09）；命令执行统一经 FirewallGateway（I-03）。

**幂等语义**：create 非幂等（等价规则重复提交 FW_006 报错，不静默合并）；delete 非幂等（不存在 FW_003）；list 读取无副作用；confirmDanger 每次涉险操作独立要求。

#### 4.2.5 领域事件与集成

无 MQ、无领域事件。网关契约扩展见 4.4.5（FirewallGateway 统一列出）。关联域调用（出站）：`AuditService.Record`（R-03，D-09）；`PanelListenConfig.GetListenPort`（D-06）；无其他出站。

### 4.3 firewall_address_rule（来源地址规则 / IP 黑白名单条目投影，v1.1 新增，ufw / firewalld）

> 对应 BA 2.3.3 / AA S-65 / PRD FR-11~13。

#### 4.3.1 领域模型

**表结构组合**：无表（D-10 零持久化不变）。firewall_address_rule 为每次读取时重建的投影集合——ufw：`ufw status` 中 To 为 Anywhere 的来源规则行；firewalld：默认区域 `--list-rich-rules` 中仅含 source、不含 port / service / forward 等其他元素的富规则（D-15）。条目作用于全部端口。

**名单条目投影字段清单**：

| 字段 | 类型 | 说明 |
|------|------|------|
| ruleKey | string | 后端原生命令定位串：ufw 为 `<action> from <addr>`；firewalld 为富规则原文（不透明引用，D-15） |
| address | string | 来源地址或网段（IPv4 / IPv6；原文） |
| family | "ipv4" \| "ipv6" | 地址族（服务端由地址解析派生） |
| action | enum(firewall_rule_action) | allow / deny / reject（面板外创建的 limit 条目如实呈现） |
| listType | "whitelist" \| "blacklist" | 名单类型（allow 族→白名单；deny / reject→黑名单；服务端派生） |
| rawSpec | string | 后端原始语义标识（ufw 规则原文 / firewalld 富规则原文） |
| isClientSource | bool | 服务端计算：条目地址范围覆盖**当前请求者**的来源地址（预警线索；无法归因到具体访客地址时从严为 true，D-16） |

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-13 | 双后端一致投影：ufw 与 firewalld 的来源规则统一投影为上述字段，呈现口径一致；两后端均提供本能力（ufw 仅在 backend=none 时不可用） | AddressRuleProjector（D-15） |
| I-14 | 全端口语义：条目恒作用于全部端口——create 请求**无端口参数**；按端口限定的来源放行 / 拒绝经端口规则的来源限制达成 | 结构保证（请求字段集封闭） |
| I-15 | 面板端口保护（来源维度）：create 的 action ∈ {deny, reject}、delete 的目标为 allow 族——且条目地址范围覆盖当前请求者来源地址（**或来源无法归因到具体访客地址**，判定见 D-16）——未携 confirmDanger=true 必拒（FW_005，data.hit=client_source） | PanelPortGuard 扩展（按来源地址范围判定，D-16） |
| I-16 | 可审计：每个 create / delete 调用恰好产生一条审计（FW_005 拒绝未发生变更不记）；detail 不含请求者来源地址以外的个人信息 | AddressRuleService 编排 |

**领域服务**：AddressRuleProjector（清单组装 + 筛选 + family / listType 派生 + isClientSource 标注）、AddressRuleService（写编排：校验 → 后端可用 → 涉险保护 → 命令执行 → 审计）、PanelPortGuard（扩展：按来源地址范围判定）。

#### 4.3.2 状态模型

面板侧无自有状态机。辨析：条目存在性=后端侧记录的存在与删除；family / listType 为由 action 与地址派生的展示值；isClientSource 为读取时派生标注（随请求者来源变化）；增删在途为一次性执行过程（P7）。

#### 4.3.3 子流程设计

无（名单条目增删为单动作即时执行）。

#### 4.3.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /firewall/address-rule/list | GET | admin+readonly | 名单清单（来源地址规则；含名单类型与「覆盖当前请求者」标注） |
| /firewall/address-rule/create | POST | admin | 添加名单条目（面板端口保护两段式，来源维度） |
| /firewall/address-rule/delete | POST | admin | 删除名单条目（面板端口保护两段式，来源维度） |

**接口详情**（请求/响应/校验）：

- **GET /firewall/address-rule/list**：query `{action?}`——多值逗号分隔（如 `action=allow`，即只看白名单），任一值非法 → FW_001。处理：后端可用性前置（FW_009/FW_010）→ 读取来源规则投影（I-13）→ 服务端筛选 + 排序（family 升序、同族按地址字典序）→ isClientSource 标注。响应 data=`{items:[{ruleKey, address, family, action, listType, rawSpec, isClientSource}], total, backend:{backend, active, zone}, generatedAt}`。审计：无（查看类）。
- **POST /firewall/address-rule/create**：req `{address, action, confirmDanger?}`。校验顺序（R-14/I-14/I-15）：address 为单个 IP 或 CIDR（FW_011）→ action ∈ {allow, deny, reject}（FW_001）→ 后端可用（FW_009/FW_010）→ 面板端口涉险（action ∈ {deny, reject} 且条目地址范围覆盖当前请求者来源地址或无法归因到具体访客地址〔D-16〕且 confirmDanger≠true → FW_005，data=`{hit:"client_source", panelPort, rulePort:null, address, action, clientIp, hint}`）→ 后端执行（等价条目 FW_006；firewalld runtime 失败 FW_007；其他失败 FW_008）。执行形态见 D-15。成功 data=`{ruleKey, address, action}`。审计：firewall_address_rule_created（change；detail={address, action, confirmDanger}）。
- **POST /firewall/address-rule/delete**：req `{ruleKey, confirmDanger?}`。校验顺序：ruleKey 非空（FW_001）→ 后端可用 → 存在性实况复核（FW_003）→ 面板端口涉险（目标为 allow 族且其地址范围覆盖当前请求者来源地址或无法归因到具体访客地址〔D-16〕且 confirmDanger≠true → FW_005，data 同上）→ 后端执行（runtime 失败 FW_007；其他失败 FW_008）。成功 data=`{deleted: true, ruleKey}`。审计：firewall_address_rule_deleted（change；detail={ruleKey, address}）。

**跨接口复用规则**：后端可用性前置统一由 BackendDetector 承载；涉险判定统一走 PanelPortGuard（来源维度）；「地址范围覆盖」判定统一实现（isClientSource 标注与涉险判定共用同一函数）；写操作审计统一走 `AuditService.Record`（D-09）；命令执行统一经 FirewallGateway（I-03）。

**幂等语义**：create 非幂等（等价条目 FW_006）；delete 非幂等（不存在 FW_003）；list 读取无副作用；confirmDanger 每次涉险操作独立要求。

#### 4.3.5 领域事件与集成

无 MQ、无领域事件。关联域调用（出站）：`AuditService.Record`（R-03，D-09）；`PanelListenConfig.GetListenPort`（D-06）；无其他出站。

### 4.4 firewall_zone（区域配置投影，v1.1 新增，仅 firewalld）

> 对应 BA 2.3.4 / AA S-66 / PRD FR-14~16。面板只读取区域配置与切换区域归属，不提供区域内服务 / 端口清单的增删接口（I-18）。

#### 4.4.1 领域模型

**表结构组合**：无表（D-10 零持久化不变）。firewall_zone 为每次读取时重建的投影集合（`--list-all-zones` 运行态 + `--get-default-zone`）；切换操作直达 firewalld（双写命令契约，D-18）。

**区域投影条目字段清单**：

| 字段 | 类型 | 说明 |
|------|------|------|
| name | string | 区域名（firewalld 原值；区域寻址标识） |
| isDefault | bool | 是否当前默认区域 |
| active | bool | 是否活动（已绑定网卡或来源） |
| target | string | 区域目标动作原值透传（default / ACCEPT / %%REJECT%% / %%DROP%% / REJECT / DROP 等，不枚举化） |
| interfaces | [string] | 绑定到该区域的网卡 |
| sources | [string] | 绑定到该区域的来源 |
| services | [string] | 区域内服务 |
| ports | [string] | 区域内端口（原值，如 `8080/tcp`） |
| richRules | [string] | 区域内富规则原文（含面板不解析的高级形态——只读呈现） |
| allowsPanelPort | bool \| null | 服务端计算：该区域是否放行面板端口（D-17；服务端口集解析失败为 null=无法判定） |

**网卡归属条目**（zone/list 随行载荷，过程数据）：`{name: string, zone: string|null}`——zone 为该网卡当前绑定的区域，null=未绑定（跟随默认区域）。

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-17 | 能力面边界：本对象仅 firewalld 后端提供；ufw / none 访问返回 FW_013，不返回空清单 | ZoneService 前置校验（D-19） |
| I-18 | 区域内清单只读：接口集不提供区域内服务 / 端口 / 富规则的增删；默认区域内的增删经端口规则（rule）与服务规则（service-rule）接口达成；非默认区域的内容面板不改 | 结构保证（接口集封闭） |
| I-19 | 面板端口保护（区域维度）：set-default / bind-interface 的目标区域在运行态或永久配置下任一 allowsPanelPort 为 false 或 null，且请求未携 confirmDanger=true → 必拒（FW_005，data.hit=zone_switch）；确认后放行 | ZoneService 编排（D-16 / D-17） |
| I-20 | 双写与不重载：切换恒为「permanent 先写、runtime 后应用」两条独立命令；不使用 `--reload`；目标状态已达成时不执行、不记审计 | FirewallGateway（D-18） |
| I-21 | 可审计：每个实际执行的切换恰好产生一条审计（changed=false 不记；FW_005 拒绝不记）；审计写入失败按 D-09 降级 | ZoneService 编排 |

**领域服务**：ZoneProjector（区域清单组装 + 默认区域与网卡归属合并 + allowsPanelPort 判定〔服务端口集按请求缓存〕）、ZoneService（切换编排：校验 → 能力面 → 区域 / 网卡存在性 → 目标状态判定 → 涉险保护〔运行态 + 永久配置双层评估〕→ 双写 → 审计）、PanelPortGuard（扩展：按目标区域放行判定）。

#### 4.4.2 状态模型

面板侧无自有状态机。辨析：默认区域与网卡归属为后端配置实况的只读透传属性（随切换整值刷新）；allowsPanelPort 为读取时对照派生值（区域配置 × 面板监听配置）；切换在途为一次性执行过程（P7）；无审批 / 驳回环节。

#### 4.4.3 子流程设计

无（区域切换为单动作即时执行）。

#### 4.4.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /firewall/zone/list | GET | admin+readonly | 区域配置清单（全部区域运行态 + 默认区域 + 网卡归属 + 是否放行面板端口） |
| /firewall/zone/set-default | POST | admin | 切换默认区域（双写；面板端口保护两段式，区域维度） |
| /firewall/zone/bind-interface | POST | admin | 调整网卡所属区域（双写；同款保护） |

**接口详情**（请求/响应/校验）：

- **GET /firewall/zone/list**：无参数。处理：后端可用性前置（FW_009/FW_010）→ 能力面（backend≠firewalld → FW_013）→ 读取全部区域运行态配置 + 默认区域 → 读取主机网卡清单并合并各网卡所属区域 → allowsPanelPort 判定（运行态；服务端口集按请求缓存）。响应 data=`{defaultZone: string, items:[{name, isDefault, active, target, interfaces, sources, services, ports, richRules, allowsPanelPort}], total, interfaces:[{name, zone}], backend:{backend, active}, generatedAt}`——items 按区域名字典序，默认区域排首；allowsPanelPort 为预警线索（切换时的权威判定在写接口）。审计：无（查看类）。
- **POST /firewall/zone/set-default**：req `{zone, confirmDanger?}`。校验顺序（R-14/I-17/I-19/I-20）：zone 形态与非空（FW_014）→ 后端可用 → 能力面（FW_013）→ 区域存在（区域清单实况复核，FW_014）→ 目标状态判定（已是默认区域 → 返回 changed:false，不执行不记审计）→ 面板端口涉险（目标区域在运行态或永久配置下任一 allowsPanelPort 为 false 或 null 且 confirmDanger≠true → FW_005，data=`{hit:"zone_switch", panelPort, rulePort:null, action:"set-default", zone, hint}`）→ 双写执行（runtime 失败 FW_007；permanent 失败 FW_008）。成功 data=`{zone, changed: true}`（或 `{zone, changed:false}`）。审计：firewall_zone_default_changed（change；detail={from, to, confirmDanger}）。
- **POST /firewall/zone/bind-interface**：req `{zone, interface, confirmDanger?}`。校验顺序：zone 形态（FW_014）→ interface 形态与存在于主机网卡清单（FW_015）→ 后端可用 → 能力面 → 区域存在（FW_014）→ 目标状态判定（网卡已属目标区域 → changed:false）→ 面板端口涉险（同上，data.action="bind-interface" 且附 interface）→ 双写执行（同上）。成功 data=`{zone, interface, changed}`。审计：firewall_zone_interface_changed（change；detail={interface, from, to, confirmDanger}）。

**跨接口复用规则**：区域存在性与目标状态判定均以当次实况读取为准（不缓存）；allowsPanelPort 的双层评估（运行态 + 永久配置）统一走 ZoneProjector；涉险判定统一走 PanelPortGuard（区域维度）；写操作审计统一走 `AuditService.Record`（D-09）；命令执行统一经 FirewallGateway（I-03）。

**幂等语义**：set-default / bind-interface 对「目标状态已达成」幂等（changed:false、不执行、不记审计）；实际执行按后端结果如实反馈；list 读取无副作用；confirmDanger 每次涉险操作独立要求。

#### 4.4.5 领域事件与集成

无 MQ、无领域事件（单机单体，R-09）。无仓储契约（零持久化）。**进程内网关 / 取数契约（非 SQL；R-08 唯一后端交互出口）——FirewallGateway 在 4.1.5 基础上扩展**：

```
FirewallGateway {
  // —— v1.0 既有（端口规则）——
  Detect() (BackendInfo, error)
  ListRules() ([]BackendRule, error)
  AddRule(spec RuleSpec) (AddResult, error)                 // v1.1：firewalld 下 allow∧无来源→--add-port；其余→富规则（D-13）
  DeleteRule(ruleKey string) (DelResult, error)             // v1.1：firewalld 按 ruleKey 形态分派——端口条目 --remove-port、富规则条目（含空白的富规则原文）--remove-rich-rule（D-03/D-13；现有代码同口径分派，2026-12-01 Gate 1 订正 I-01 补注）
  // —— v1.1 扩展：服务规则（firewalld）——
  ListServices() ([]BackendServiceRule, error)              // --list-services（原生条目，ruleKey="service:<name>"）+ --list-rich-rules（服务类富规则）
  AvailableServices() ([]string, error)                     // --get-services
  ServicePorts(name string) ([]PortSpec, error)             // --info-service=<name> 的 ports 行 → 端口/协议集（解析失败→error，调用方按「无法判定」处理）
  AddService(spec ServiceSpec) (AddResult, error)           // 无来源∧allow→--add-service；其余→--add-rich-rule（permanent 先写、runtime 后应用，D-08/D-14）
  DeleteService(ruleKey string) (DelResult, error)          // ruleKey 以 "service:" 开头→--remove-service；否则→--remove-rich-rule（双写）
  // —— v1.1 扩展：名单条目（ufw / firewalld）——
  ListAddresses() ([]BackendAddressRule, error)             // ufw：status 中 To=Anywhere 的来源行；firewalld：--list-rich-rules 中仅含 source 的行
  AddAddress(spec AddressSpec) (AddResult, error)           // ufw：<action> from <addr>；firewalld：富规则（双写）
  DeleteAddress(ruleKey string) (DelResult, error)          // ufw：delete <action> from <addr>；firewalld：--remove-rich-rule（双写）
  // —— v1.1 扩展：区域（firewalld）——
  ListZones(permanent bool) ([]BackendZone, error)          // [--permanent] --list-all-zones；permanent=false 为运行态
  DefaultZone() (string, error)                             // --get-default-zone
  SetDefaultZone(zone string) (DualResult, error)           // --permanent --set-default-zone → --set-default-zone（D-18）
  BindInterface(zone, iface string) (DualResult, error)     // --permanent --zone=Z --change-interface=I → 运行态同参数（D-18）
}
DualResult { PermanentOK, RuntimeOK bool; Reason string }   // 与 AddResult / DelResult 同构（FW_007 语义）
BackendServiceRule  { RuleKey, Service string; Source *string; Action, RawSpec string }
BackendAddressRule  { RuleKey, Address, Action, RawSpec string }
BackendZone         { Name, Target string; Interfaces, Sources, Services, Ports, RichRules []string }
HostInterfaceSource { List(ctx) ([]HostInterface{Name string}, error) }   // netlisten 同源通道（非 SQL）
约束：全部命令参数数组执行（R-08 禁 shell 拼接）；单命令 ≤30s；富规则串由服务端模板拼装并作为单个参数元素传入；
      ALREADY_ENABLED / NOT_ENABLED / Skipping / non-existent 等后端原生语义如实上抛（D-07），双层结果如实上抛（D-08），由服务层映射错误码
```

关联域调用（出站）：`AuditService.Record`（R-03，D-09）；`PanelListenConfig.GetListenPort`（D-06）；`HostInterfaceSource.List`（系统实况，D-16 的网卡清单来源）；无其他出站。

## 5. 模块清单汇总

### 5.1 对外服务清单（HTTP 接口）

| 服务（接口） | 消费方 | 契约要点 |
|-------------|--------|---------|
| GET /firewall/backend/status | 前端防火墙页（唯一消费方） | 即时探测结论 + 服务端权威动作面（D-01）；v1.1 增权威能力面 capabilities（D-19） |
| GET /firewall/rule/list | 前端防火墙页 | 全量投影 + 筛选（D-02）+ isPanelPort 标注；v1.1 增 backend.zone（默认区域，D-12） |
| GET /firewall/port/list | 前端防火墙页 | 监听×规则对照（D-04）+ external 维度；v1.1 放行判定并入服务规则（D-20） |
| POST /firewall/rule/create | 前端防火墙页（admin） | 动作面/涉险两段守卫（FW_004/FW_005）；firewalld 双写（D-08）；v1.1 firewalld 动作面扩 deny/reject（富规则，D-13） |
| POST /firewall/rule/delete | 前端防火墙页（admin） | ruleKey 寻址（D-03）+ 涉险两段守卫 |
| GET /firewall/service-rule/list（v1.1） | 前端防火墙页 | 默认区域服务规则投影 + isPanelPort 标注 + 服务名候选（D-14）；仅 firewalld（FW_013） |
| POST /firewall/service-rule/create（v1.1） | 前端防火墙页（admin） | 原生服务或富规则双写；端口维度涉险守卫（D-14 / D-16） |
| POST /firewall/service-rule/delete（v1.1） | 前端防火墙页（admin） | ruleKey 分派（service: 前缀→原生，否则富规则）+ 涉险守卫 |
| GET /firewall/address-rule/list（v1.1） | 前端防火墙页 | 来源地址规则投影（白名单 / 黑名单，全端口）+ isClientSource 标注（D-15）；双后端 |
| POST /firewall/address-rule/create（v1.1） | 前端防火墙页（admin） | 双后端写入；来源维度涉险守卫（D-16） |
| POST /firewall/address-rule/delete（v1.1） | 前端防火墙页（admin） | ruleKey 寻址 + 来源维度涉险守卫 |
| GET /firewall/zone/list（v1.1） | 前端防火墙页 | 全部区域运行态配置 + 默认区域 + 网卡归属 + allowsPanelPort（D-17）；仅 firewalld |
| POST /firewall/zone/set-default（v1.1） | 前端防火墙页（admin） | 双写（D-18）+ 区域维度涉险守卫（运行态 + 永久配置双层评估） |
| POST /firewall/zone/bind-interface（v1.1） | 前端防火墙页（admin） | 网卡存在性校验（FW_015）+ 双写 + 区域维度涉险守卫 |
| 中间件 AuthRequired / CsrfGuard / RoleRequired | （复用） | account-auth 提供，顺序见 3.1 |
| AuditService.Record | （出站调用） | 操作审计写入（R-03，D-09）；v1.1 审计动作 +6 |
| HostInterfaceSource.List（出站调用，v1.1） | netlisten 同源通道 | 主机网卡清单（zone/list 与 zone/bind-interface 消费） |

本模块无对外 OHS 服务契约——服务消费终模块（1.5：无其他业务模块依赖）。

### 5.2 SQL 清单

**无**——本模块零持久化（D-10）：firewall_rule 为后端实况投影，无任何 SQLite 表读写（domain-model.md 存储映射说明「firewall→无表」）；操作审计落库由 account-auth 的 AuditRepository 承载（非本模块 SQL）。**v1.1 无变更**：firewall_service_rule / firewall_address_rule / firewall_zone 同为后端实况投影，无任何 SQL。

### 5.3 DDL

**无**——零持久化（同 5.2；本模块不新增任何表，面板库 schema 无变更）。

**v1.1 迁移 024 结论：未使用，无需规则持久化台账。** 理由：① 事实源在后端——ufw / firewalld 自身持久化其规则与区域配置，面板每次读取即时投影，引入台账只会产生「面板台账 ↔ 后端实况」的双写一致性问题（面板外增删需对账），与 D2 判定「零规则台账」相悖；② 删除寻址用后端原生定位串 ruleKey（D-03 / D-14 / D-15），跨读取稳定可寻址，不需要面板侧生成稳定 ID；③ 操作追溯由 account-auth 审计日志承载（R-03），不需要独立规则历史表；④ 派生值（isPanelPort / isClientSource / allowsPanelPort）均为读取时计算，无留存价值。**按 D0 报告 §4「迁移编号按批次预分配、未使用的编号留空不复用」：024 留空，本批次不产生迁移文件。**

## 6. 更新记录

### 6.1 变更记录

| 版本 | 日期 | 变更类型 | 变更摘要 | 目标节号 |
|------|------|---------|---------|---------|
| v1.0 | 2026-11-14 | initial | 首次生成：5 个 HTTP 接口（GET /firewall/{backend/status, rule/list, port/list} + POST /firewall/rule/{create,delete}，读=admin+readonly / 写=admin+CSRF）+ 3 个进程内网关/取数契约（FirewallGateway / ListenPortSource / PanelListenConfig；零持久化：无表/无 DDL/无 SQL）+ 10 错误码（FW_001~010）+ 复用 account-auth 码族（AUTH_001/002/003/008）+ 6 枚举引用（四个防火墙枚举 D2 已定稿，无新增）+ 2 个审计动作常量 + 10 项设计决策（D-01 即时探测+权威动作面、D-02 全量筛选、D-03 ruleKey 寻址、D-04 对照口径、D-05 校验集、D-06 面板端口保护服务端两段式、D-07 等价规则如实、D-08 双写两步、D-09 审计非同事务、D-10 零持久化）；关闭 prd-firewall.md 待对齐-1~-9 全部九项；无旧版对比 | — **代码对齐订正（不升版本，2026-12-01）**：错误码表「说明」列的用户可见文案逐字对齐 backend/internal/errcode 现行消息（提交 c9312a3 文案净化 + v0.7 新增码；语义注记、data 字段与行为约定全部保留）；契约与行为零变化|
| v1.1 | 2026-11-30 | 增量（interface_added / field_added / rule_changed；**2026-12-01 Gate 1 订正**：原变更类型含 enum_value_changed，与增量 G / H「无新增枚举、无新增取值」及枚举池实况〔firewall_rule_action 四值未变、仅备注修订〕矛盾，已去除） | v0.7 迭代 C9 D3（PRD v1.1 / D1 三文档 v1.1 级联）：新增 9 接口（5 → 14）——GET /firewall/{service-rule, address-rule, zone}/list、POST /firewall/{service-rule, address-rule}/{create, delete}、POST /firewall/zone/{set-default, bind-interface}（读=admin+readonly / 写=admin+CSRF）；FW_011~015 五码；firewalld 端口规则动作面 [allow] → [allow, deny, reject]（富规则，D-13；FW_004 对 firewalld 收窄至 limit）；FW_005 触发面扩至端口 / 来源 / 区域三维度（data 增 hit / address / zone / clientIp，D-16）；backend/status 增 capabilities（D-19）；三类清单 backend 摘要增 zone（D-12）；监听对照并入服务规则（D-20）；审计动作 +6；设计决策 D-11~D-20；不变量 I-09~I-21；零 DDL、迁移 024 未使用（5.3 结论）、零新配置键；关闭 prd-firewall.md 待对齐-10~-13；**2026-11-30 二次收尾（不升版本）**：D-16 ② 与 3.2 的来源地址取数口径引用 api-panel-core.md D-P25——面板经同机 nginx 回源时默认可取到访客地址，取不到则从严、一律二次确认（用户裁决）；**2026-11-30 聚合同步后**：domain-model.md v1.30 已登记三个投影实体（输入行同步）；M1~M5 复跑全部通过；**2026-12-01 Gate 1 订正（不升版本）**：FW_004 说明列与错误码计数订正（10→15）、「来源地址取不到」改为「无法归因到具体访客地址」判定口径（3.4 / 3.2 / I-15 / 4.3.4）、DeleteRule 注释补富规则分派、本行变更类型去除 enum_value_changed | 1.2~1.5 / 3.1~3.4 / 4.1（I-04、I-05、接口详情）/ 4.2~4.4 / 5.1~5.3 / 文末「增量 v1.1」节；Gate 1 订正：1.3（D-16）/ 3.2 / 3.4 / 4.1.5 / 4.3.1 / 4.3.4 / 6.1 |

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

## 增量 v1.1（2026-11-30）：v0.7 迭代 C9 D3——服务规则、IP 黑白名单与区域管理

> 依据 d0-clarification-v0.7-iteration-2026-11-30.md §1.3 C9、prd-firewall.md v1.1（FR-08~16；FR-04/05/07 修订）与 D1 三文档 v1.1（S-64~S-66；FL 附录B 口径-2 修订、口径-6~9）。本节是权威增量；正文 1.2 ~ 1.5 / 3.1 ~ 3.4 / 4.1（I-04、I-05 与接口详情）/ 4.2 ~ 4.4 / 5.1 ~ 5.3 / 6.1 已同步。实现形态取证：backend/internal/adapter/firewallx（ufw.go / firewalld.go——firewalld 清单已读 `--list-ports` + `--list-rich-rules`，带来源的端口规则已走富规则，**来源类富规则与 To=Anywhere 的 ufw 来源行当前被解析器跳过**，无 zone 类命令）、backend/internal/service/firewall（PanelPortGuard 语义在 guardCreateDanger / guardDeleteDanger，端口维度）、backend/internal/api/firewall（5 路由）。

### A. 新增接口（9 个；模块接口 5 → 14）

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /firewall/service-rule/list | GET | admin+readonly | 默认区域服务规则清单 + isPanelPort 标注 + 服务名候选（仅 firewalld，否则 FW_013） |
| /firewall/service-rule/create | POST | admin | 添加服务规则：服务 + 可选来源限制 + 放行 / 丢弃 / 拒绝（原生服务或富规则，永久 + 运行态双写） |
| /firewall/service-rule/delete | POST | admin | 删除服务规则（ruleKey 分派：`service:` 前缀→`--remove-service`，否则 `--remove-rich-rule`） |
| /firewall/address-rule/list | GET | admin+readonly | IP 黑白名单清单（来源地址规则；白名单=放行 / 黑名单=丢弃·拒绝；全端口）+ isClientSource 标注 |
| /firewall/address-rule/create | POST | admin | 添加名单条目：来源地址 + 动作（ufw：`<action> from <addr>`；firewalld：富规则） |
| /firewall/address-rule/delete | POST | admin | 删除名单条目（ruleKey 寻址） |
| /firewall/zone/list | GET | admin+readonly | 全部区域运行态配置 + 默认区域 + 网卡归属 + allowsPanelPort（仅 firewalld，否则 FW_013） |
| /firewall/zone/set-default | POST | admin | 切换默认区域（双写；目标状态已达成返回 changed:false） |
| /firewall/zone/bind-interface | POST | admin | 调整网卡所属区域（双写；网卡须存在于主机网卡清单） |

### B. 请求与响应

| 接口 | 请求 | 响应 data |
|------|------|-----------|
| service-rule/list | 无 | `{items:[{ruleKey, service, source, action, rawSpec, isPanelPort}], total, backend:{backend, active, zone}, availableServices:[string], generatedAt}`；isPanelPort 为 boolean 或 null（服务端口集解析失败=无法判定） |
| service-rule/create | service（必填）、source?（CIDR，可空）、action（allow / deny / reject）、confirmDanger? | `{ruleKey, service, source, action}` |
| service-rule/delete | ruleKey（必填）、confirmDanger? | `{deleted: true, ruleKey}` |
| address-rule/list | query action?（多值逗号分隔筛选） | `{items:[{ruleKey, address, family, action, listType, rawSpec, isClientSource}], total, backend:{backend, active, zone}, generatedAt}` |
| address-rule/create | address（必填，IP 或 CIDR）、action（allow / deny / reject）、confirmDanger? | `{ruleKey, address, action}` |
| address-rule/delete | ruleKey（必填）、confirmDanger? | `{deleted: true, ruleKey}` |
| zone/list | 无 | `{defaultZone, items:[{name, isDefault, active, target, interfaces, sources, services, ports, richRules, allowsPanelPort}], total, interfaces:[{name, zone}], backend:{backend, active}, generatedAt}`；allowsPanelPort 为 boolean 或 null |
| zone/set-default | zone（必填）、confirmDanger? | `{zone, changed}` |
| zone/bind-interface | zone、interface（均必填）、confirmDanger? | `{zone, interface, changed}` |

可空字段显式 `null`（source / zone〔ufw 后端〕/ isPanelPort / isClientSource 不可空 / allowsPanelPort / interfaces[].zone）。

### C. 既有接口变更（向后兼容）

| 接口 | 变更 |
|------|------|
| GET /firewall/backend/status | 响应增 `capabilities`（port_rule / address_rule / service_rule / zone 的子集，服务端权威能力面，D-19）；`supportedActions` 在 firewalld 下由 `[allow]` 变为 `[allow, deny, reject]`（D-13） |
| GET /firewall/rule/list | 随行 `backend` 摘要增 `zone`（firewalld 默认区域名；ufw 为 null，D-12） |
| POST /firewall/rule/create | firewalld 下 action 为 deny / reject（或带来源）时经富规则写入（D-13）；FW_005 data 增 `hit:"panel_port"` |
| GET /firewall/port/list | 放行判定并入 firewalld 服务规则中的放行类条目（D-20） |

### D. 新增错误码

| code | 标识 | HTTP 语义 | 说明 |
|------|------|---------|------|
| FW_011 | INVALID_ADDRESS | 参数错误 | 来源地址非法（须为单个 IPv4 / IPv6 地址或 CIDR 网段） |
| FW_012 | INVALID_SERVICE | 参数错误 | 服务名非法或不存在于候选清单 |
| FW_013 | FEATURE_NOT_SUPPORTED | 拒绝 | 当前后端不具备该能力面（如 ufw 访问服务规则 / 区域接口）；不返回空清单 |
| FW_014 | ZONE_NOT_FOUND | 不存在 | 区域名非法或不存在 |
| FW_015 | INTERFACE_NOT_FOUND | 不存在 | 网卡名非法或不存在于主机网卡清单 |

FW_005（面板端口保护）扩展为三维度共用：data=`{hit, panelPort, rulePort, action, hint, address?, zone?, service?, interface?, clientIp?}`——hit ∈ panel_port / client_source / zone_switch。FW_001（动作 / ruleKey 值域）、FW_002（来源 CIDR）、FW_003 / FW_006 / FW_007 / FW_008（不存在 / 等价已存在 / 双写部分失败 / 执行失败）在新增接口中同口径复用。

### E. 审计动作（+6）

firewall_service_rule_created / firewall_service_rule_deleted（object_type=firewall_service_rule）、firewall_address_rule_created / firewall_address_rule_deleted（object_type=firewall_address_rule）、firewall_zone_default_changed / firewall_zone_interface_changed（object_type=firewall_zone）；category=change；changed:false 的未执行调用不记。

### F. 设计决策（增补 D-11~D-20；本表为摘录，权威定义见 1.3 设计决策表）

| 编号 | 决策 | 理由 |
|------|------|------|
| D-11 | 三类新对象各设独立资源（service-rule / address-rule / zone），不改既有 rule 资源 | 字段集不同；v1.0 契约零破坏 |
| D-12 | firewalld 规则读写恒作用于默认区域，清单随行携带 backend.zone | 与既有命令实际行为一致；避免误读清单所属区域 |
| D-13 | firewalld 端口规则：allow ∧ 无来源→`--add-port`；其余→富规则 | `--add-port` 只能表达放行 |
| D-14 | 服务规则：无来源 ∧ allow→原生 `--add-service`；其余→富规则；候选=`--get-services` | 原生服务条目是 firewalld 惯用形态 |
| D-15 | 名单条目：ufw `<action> from <addr>` / firewalld 富规则；动作面固定三值；全端口 | 双后端各有惯用表达；避免与速率限制混淆 |
| D-16 | 面板端口保护三维度（端口 / 来源 / 区域）；来源地址取数口径沿 api-panel-core.md D-P25——面板经同机 nginx 回源时默认可取到访客地址，取不到则从严、一律二次确认（2026-11-30 用户裁决） | 任务硬约束；来源维度防自锁、区域维度防切到不放行面板端口的区域 |
| D-17 | allowsPanelPort 判定；切换保护运行态 + 永久配置双层评估 | 从严禁漏判 |
| D-18 | 区域切换双写、不重载、目标状态已达成不执行 | 与端口规则双写同一契约 |
| D-19 | capabilities 服务端权威能力面；越面访问 FW_013 不返回空清单 | 「后端不支持 ≠ 无规则」 |
| D-20 | 监听对照并入放行类服务规则 | 避免「放行了服务却提示端口无放行规则」的误导 |

### G. 迁移 / DDL / 配置 / 枚举结论

**迁移**：024 未使用（无需规则持久化台账——理由见 5.3）。**DDL**：无。**配置键**：无新增（命令超时等沿既有编译期常量）。**枚举**：无新增（动作字段复用 firewall_rule_action；capabilities / listType / family / hit / target 为业务常量或透传属性）。

### H. 机械自检记录（M1~M5，2026-11-30 实跑）

| # | 自检项 | 结果 | 说明 |
|---|--------|------|------|
| M1 | 章节结构完整 | 通过 | 1.1~1.5 / 3.1~3.4 / 4.1~4.4 / 5.1~5.3 / 6.1~6.3 齐全；第 2 章（跨聚合根设计）不适用——本模块无聚合根，1.5 已注明 |
| M2 | 接口路径三段式 | 通过 | 接口表 14 条路径全部为 `/firewall/{resource}/{action}`；新增 9 条符合（多词资源用连字符：service-rule / address-rule；多词动作用连字符：set-default / bind-interface）。文中 `/firewall/{service-rule, address-rule, zone}/list` 为缩略书写，非接口 |
| M3 | 枚举引用有定义 | 通过 | 引用的 7 个枚举标识（firewall_backend / firewall_rule_action / firewall_rule_protocol / listen_port_state / panel_role / audit_action / audit_result）全部在 04-business-enum.md 有定义；**本批次无新增枚举、无新增取值**；池内无重复标识 |
| M4 | 占位符残留 | 通过 | 按 d3 分册 M4 的关键词清单逐词检索（「按需填写」占位、待办类英文标记等），0 命中 |
| M5 | 变更记录 | 通过 | 6.1 含 v1.1 行（2026-11-30） |

> **2026-11-30 复跑（聚合同步后）**：M1~M5 全部通过——3.3 权限矩阵与 5.1 对外服务清单展开后均为 14 条，与接口表逐项一致；引用的 7 个枚举标识取值与 04-business-enum.md 逐值一致；firewall 域三个后端实况投影实体已登记于 domain-model.md v1.30。

> GL 逐条人工核查（CH / GL 清单）按 d3 分册归 Gate 1 由 validation 执行，本节只记录机械自检。
