# PageSpec · 防火墙（firewall） · 管理员（admin）

| 属性 | 值 |
|------|-----|
| 版本 | v1.2 |
| 状态 | 稳定（v1.2 增量口径原为**设计默认、待用户复核**〔v0.8.1 B4〕——**用户 2026-12-21 已确认**〔ADR-043，原条目文字保留〕） |
| 最后更新 | 2026-12-21（**Gate 1 订正，不升版本**：W-07 5.8 / 5.11 / 5.13 统一为服务端权威确认顺序——首次提交不带 confirmDanger，由服务端按序校验：命中面板端口保护返回 FW_005（弹 5.3，确认后携 confirmDanger=true 重提），否则高风险返回 FW_016（弹 5.13，确认后携 confirmDanger=true 重提）；同一 confirmDanger 同时满足两层；删除 5.11「前端先弹高风险确认 5.13 再提交」矛盾句，4.9 / 5.3 / 第 2 节纪律 / 增量节入口表同步；W-08 第 2 节 :60 改 31 接口口径（GET 12 + POST 19）、第 8 节第 1 项改 31/31、第 3/7/9/15 项同步；I-05 4.12 删除说明草稿自问改陈述句；I-08 5.13 data.action 中文映射按 API 取值域（forward_add / forward_delete / masquerade_enable / masquerade_disable / geo_add / geo_delete）对齐；设计默认确认——用户 2026-12-21 已确认（ADR-043，原条目文字保留）；9 节变更记录 +Gate 1 订正行）；2026-12-21（v1.2 v0.8.1 B4 防火墙增强增量轮（数据源升 api v1.2 / prd v1.2 FR-17~FR-23；设计默认待用户复核）：①**Action 14→31**（+17：forwardRuleList/Create/Delete、masqueradeStatus/Set、icmpRuleList/Create/Delete、outboundRuleList/Create/Delete、geoRuleList/Create/Delete、appRuleList/Create/Delete；6 读两角色 + 11 写 admin+CSRF）；②页签按能力面扩至最多 10 个（firewalld：+端口转发/地址伪装/ICMP 阻断/出站规则/地区封禁；ufw：+应用配置/出站规则；见表 4.7a）；③新增 4.8~4.13 页签区块与 5.8~5.13 弹窗/确认（含高风险二次确认 Modal FW_016，与 FW_005 面板端口保护确认共用组件、两类可叠加）；④错误处理 +FW_016~020 与 FW_005 扩展维度（地区封禁来源维度）；⑤第 8 节 +第 23~26 项）；2026-11-30（v1.1 v0.7 迭代 C9 D4：页签 2 → 5——新增「服务规则」「IP 黑白名单」「区域」（按后端能力面渲染）；Action 5 → 14；面板端口保护危险确认扩展为三维度；端口规则动作下拉在 firewalld 下新增丢弃 / 拒绝；**同日收尾（不升版本）**：头部组件体系「无激活栈 profile」订正为 go-vue3；来源维度的来源地址取数口径随 api D-16 更新为引用 api-panel-core.md D-P25——面板经同机 nginx 回源时默认可取到访客地址，取不到则一律二次确认（提示文案与 Action 无变化）；**2026-12-01 Gate 1 订正（不升版本）**：「取不到则一律二次确认」从文档头落入正文——5.3 client_source 行触发条件与 clientIp 为空时的替代文案、5.6 结果反馈、增量节判定说明（W-03）；第 8 节 v1.0 基线行 1/3/7/9 加现值注记、「两 Tab」改「最多五页签（按能力面渲染）」（W-07）） |
| 用户类型 | admin（readonly 视角为本文档子集，差异见 ../readonly/firewall/firewall.md） |
| 唯一数据源 | 02-detailed/api/api-firewall.md v1.2 |
| 组件体系 | Vue 3 + Naive UI（NDataTable/NSelect/NInput/NButton/NTag/NPopconfirm/NModal/NAlert/NEmpty/NTabs/NForm/NFormItem；v1.1 增 NRadioGroup / NDescriptions / NTooltip / NRadio；栈 profile 为 go-vue3〔**2026-11-30 订正**：原写「无激活栈 profile」，与 profile 已激活 go-vue3 的现状不符〕，该栈规范未定义 Scm* 组件体系，组件选型为 Naive UI） |
| 确认方式 | headless run：7 项交互确认依据 D3 契约（api-firewall.md v1.2：D-01~D-30 + I-01~I-26）+ ADR-018 + FL v1.2 推导，标注于各节 |

## 第 1 节 模块元信息

| 项 | 值 | 确认依据 |
|----|-----|---------|
| 模块编码 | firewall（域前缀 /firewall） | api 3.1 |
| 业务类型 | **工具类**（分册 2.1 三型之外的诚实标注：无聚合根、无 MQ——D2/D3 判定；十类投影清单〔端口规则 / 服务规则 / 名单 / 区域 / 端口转发 / 地址伪装 / ICMP 阻断 / 出站规则 / 地区封禁 / 应用配置〕+ 19 写接口，无状态机无审批） | api 1.4/4.1.2；domain-model.md firewall 域 |
| 页面类型 | **hybrid**（列表页 Tab 切换：端口规则 / 服务规则 / IP 黑白名单 / 区域 / 监听端口对照——页签按后端能力面 capabilities 渲染〔ufw 三页签：端口规则 / IP 黑白名单 / 监听端口对照；firewalld 五页签〕→ 分册 2.2「列表页有 Tab 切换」触发 hybrid，layout: 'tab'；无左树右表/图表/拖拽，不触发 code） | 分册 2.2；FL 2.1.1.2~2.1.1.6 五模块菜单同页承载（idea.md §5.2 单一 views/firewall 目录）；api D-19 |
| UI 框架 | Naive UI（NTabs/NDataTable/NSelect/NInput/NForm/NRadioGroup/NTag/NPopconfirm/NModal/NTooltip/NDescriptions） | 栈版本表 |
| 状态管理 | Pinia：firewallStore（backend/status/ruleItems/portItems/generatedAt/listParams/inFlight/addDialog 态；**v1.1 增** serviceRuleItems / availableServices / addressRuleItems / addressListTypeFilter / zoneItems / zoneInterfaces / defaultZone / 各清单 loading·loaded·stale 标记 / addServiceDialog·addAddressDialog·bindInterfaceModal 态 / 当前默认区域 zone）；枚举常量 store（与 account-auth/service-mgmt 共用 enums.ts） | 栈版本表 |
| 错误处理 | 统一拦截器按 api 3.4 code 分流：AUTH_001/002→跳登录（全局拦截器）、AUTH_003→CSRF 失败提示（全局）、AUTH_008→「权限不足：只读角色禁止防火墙规则变更」（全局边界拒绝，正常 UI 无入口不触发）、FW_001/FW_002→添加 Dialog 内对应字段错误提示（正常 UI 由控件与校验约束不可达，api D-05/R-14）、FW_003→warning「该规则已不存在（可能已在面板外删除）」+ 自动重拉规则清单（api D-07）、FW_004→正常 UI 不可达（动作下拉仅列 supportedActions 权威面，api D-01/I-04）兜底「参数非法」提示、FW_005→危险确认 Modal（第 5 节两段式，api D-06/I-05）、FW_006→warning「等价规则已存在，未重复添加」（api D-07）、FW_007→NModal 部分生效说明（api D-08）、FW_008→error「后端命令执行失败」+ data.reason、FW_009→正常流程不可达（status 先行判定引导态，第 4.0 节）兜底跳引导态、FW_010→页面级 NAlert error「防火墙后端不可用（如 firewalld 服务停止）」+「重试」按钮，数据区不渲染（api I-01 不显示过期数据）；**v1.1**：FW_005 三维度（hit=panel_port 端口维度 / client_source 来源维度 / zone_switch 区域维度，第 5.3 节）、FW_011→添加名单条目 Dialog 地址字段错误「请输入单个 IP 或网段」（正常 UI 预校验不可达）、FW_012→添加服务规则 Dialog 服务字段错误「请从列表中选择一个服务」、FW_013→不渲染对应页签并 info「该功能仅适用于 firewalld」（能力面前置，正常 UI 不可达——页签按 capabilities 渲染）、FW_014→error「区域不存在（可能已在面板外变更）」+ 重拉区域清单、FW_015→调整所属区域 Modal 内字段错误「网卡不存在，请刷新后重试」+ 重拉区域清单 | api 3.4 + D-01/D-05~D-08/I-01；v1.1：D-11~D-20 / I-09~I-21 |

## 第 2 节 Action 定义（与 API 一一对应）

| Action | 方法 | 路径 | 页面 | 权限 | CSRF |
|--------|------|------|------|------|------|
| backendStatus | GET | /firewall/backend/status | firewall·页头状态 Card（含引导态判定） | admin+readonly | —（GET） |
| ruleList | GET | /firewall/rule/list | firewall·Tab 端口规则 | admin+readonly | —（GET） |
| portList | GET | /firewall/port/list | firewall·Tab 端口对照 | admin+readonly | —（GET） |
| ruleCreate | POST | /firewall/rule/create | firewall·添加规则 Dialog | admin | ✓ |
| ruleDelete | POST | /firewall/rule/delete | firewall·规则表操作列 | admin | ✓ |
| serviceRuleList（v1.1） | GET | /firewall/service-rule/list | firewall·Tab 服务规则 | admin+readonly | —（GET） |
| serviceRuleCreate（v1.1） | POST | /firewall/service-rule/create | firewall·添加服务规则 Dialog | admin | ✓ |
| serviceRuleDelete（v1.1） | POST | /firewall/service-rule/delete | firewall·服务规则表操作列 | admin | ✓ |
| addressRuleList（v1.1） | GET | /firewall/address-rule/list | firewall·Tab IP 黑白名单 | admin+readonly | —（GET） |
| addressRuleCreate（v1.1） | POST | /firewall/address-rule/create | firewall·添加名单条目 Dialog | admin | ✓ |
| addressRuleDelete（v1.1） | POST | /firewall/address-rule/delete | firewall·名单表操作列 | admin | ✓ |
| zoneList（v1.1） | GET | /firewall/zone/list | firewall·Tab 区域 | admin+readonly | —（GET） |
| zoneSetDefault（v1.1） | POST | /firewall/zone/set-default | firewall·区域表操作列 | admin | ✓ |
| zoneBindInterface（v1.1） | POST | /firewall/zone/bind-interface | firewall·调整网卡所属区域 Modal | admin | ✓ |
| forwardRuleList（v1.2） | GET | /firewall/forward-rule/list | firewall·Tab 端口转发（仅 firewalld） | admin+readonly | — |
| forwardRuleCreate（v1.2） | POST | /firewall/forward-rule/create | firewall·添加端口转发规则 Dialog | admin | ✓ |
| forwardRuleDelete（v1.2） | POST | /firewall/forward-rule/delete | firewall·端口转发表操作列 | admin | ✓ |
| masqueradeStatus（v1.2） | GET | /firewall/masquerade/status | firewall·Tab 地址伪装（仅 firewalld） | admin+readonly | — |
| masqueradeSet（v1.2） | POST | /firewall/masquerade/set | firewall·地址伪装页签开关 | admin | ✓ |
| icmpRuleList（v1.2） | GET | /firewall/icmp-rule/list | firewall·Tab ICMP 阻断（仅 firewalld） | admin+readonly | — |
| icmpRuleCreate（v1.2） | POST | /firewall/icmp-rule/create | firewall·添加 ICMP 阻断 Dialog | admin | ✓ |
| icmpRuleDelete（v1.2） | POST | /firewall/icmp-rule/delete | firewall·ICMP 阻断表操作列 | admin | ✓ |
| outboundRuleList（v1.2） | GET | /firewall/outbound-rule/list | firewall·Tab 出站规则（ufw / firewalld） | admin+readonly | — |
| outboundRuleCreate（v1.2） | POST | /firewall/outbound-rule/create | firewall·添加出站规则 Dialog | admin | ✓ |
| outboundRuleDelete（v1.2） | POST | /firewall/outbound-rule/delete | firewall·出站规则表操作列 | admin | ✓ |
| geoRuleList（v1.2） | GET | /firewall/geo-rule/list | firewall·Tab 地区封禁（仅 firewalld） | admin+readonly | — |
| geoRuleCreate（v1.2） | POST | /firewall/geo-rule/create | firewall·添加地区封禁确认/Modal | admin | ✓ |
| geoRuleDelete（v1.2） | POST | /firewall/geo-rule/delete | firewall·地区封禁表操作列 | admin | ✓ |
| appRuleList（v1.2） | GET | /firewall/app-rule/list | firewall·Tab 应用配置（仅 ufw） | admin+readonly | — |
| appRuleCreate（v1.2） | POST | /firewall/app-rule/create | firewall·添加应用配置规则 Dialog | admin | ✓ |
| appRuleDelete（v1.2） | POST | /firewall/app-rule/delete | firewall·应用配置规则表操作列 | admin | ✓ |

> S7 一致性：31 Action 与 api-firewall.md 31 接口一一对应（v1.2 终态：GET 12 + POST 19，一接口一 Action，无未覆盖接口、无虚构接口；v1.0 5 个 → v1.1 +9 = 14 个（v1.1 基线口径）→ v1.2 +17 = 31 个〔6 读两角色 + 11 写 admin+CSRF〕）。CSRF Token 由全局拦截器统一注入 `X-CSRF-Token`（account-auth R-02 机制）；19 个 POST 全部带 CSRF。

**刷新纪律**（确认项 2/7 交叉，api D-01「按需拉取」契约的前端落法）：

| 触发 | 行为 |
|------|------|
| 进入页面 | backendStatus 先行 → backend≠none 时激活 Tab 懒加载对应清单（首次切 Tab 亦然） |
| 点击「刷新」按钮（页头/Tab 内） | 重拉 backendStatus / 当前 Tab 清单（loading 态） |
| ruleCreate/ruleDelete 成功 | 重拉 ruleList（规则集合已变）；portList 标记**过期**——Tab 切回端口对照时重拉（openState 为规则×监听读取时派生，api D-04）；backendStatus 不重拉（规则操作不改变后端识别结论） |
| 无自动轮询 | 不设定时轮询（monitoring D-01 / service-mgmt D-03 同口径；页面刷新节奏=手动+操作驱动，PRD 无自动刷新需求不虚构） |
| `document.hidden` | 无定时器需要暂停；恢复可见不自动重拉（保持按需纪律） |
| 页面卸载 | 清理 Dialog/inFlight/Tab 过期标记 |

**v1.1 增补**：

| 触发 | 行为 |
|------|------|
| 进入页面（status 先行） | 页签按 backendStatus.capabilities 渲染（api D-19）：含 service_rule 才有「服务规则」页签、含 zone 才有「区域」页签、含 address_rule 才有「IP 黑白名单」页签；刷新页头时重新判定 |
| 切入服务规则 / IP 黑白名单 / 区域页签 | 懒加载对应清单（首次切入拉取；已标记过期则重拉） |
| serviceRuleCreate / serviceRuleDelete 成功 | 重拉 serviceRuleList；portList 标记过期（放行判定含服务规则，api D-20） |
| addressRuleCreate / addressRuleDelete 成功 | 重拉 addressRuleList（名单不影响端口对照，不标记 portList） |
| zoneSetDefault / zoneBindInterface 成功 | 重拉 zoneList；**ruleList / serviceRuleList / addressRuleList 标记过期**（默认区域可能已变，清单所呈现的区域随之变化，api D-12）；portList 标记过期 |
| 端口规则动作下拉 | 取 backendStatus.supportedActions（firewalld 下为 放行 / 丢弃 / 拒绝，ufw 为四值）；页头刷新后更新 |

**v1.2 增补**：

| 触发 | 行为 |
|------|------|
| 页签渲染 | 按 backendStatus.capabilities 渲染全部页签（表 4.7a）：ufw 五页签（端口规则 / 应用配置 / IP 黑白名单 / 出站规则 / 监听端口对照）；firewalld 十页签（端口规则 / 服务规则 / IP 黑白名单 / 区域 / 端口转发 / 地址伪装 / ICMP 阻断 / 出站规则 / 地区封禁 / 监听端口对照） |
| 切入新页签（端口转发 / 地址伪装 / ICMP 阻断 / 出站规则 / 地区封禁 / 应用配置） | 懒加载对应清单（每次切回若标记过期则重拉）；地址伪装状态同口径 |
| forwardRuleCreate/Delete 成功 | 重拉 forwardRuleList（portList 不标记过期——端口转发改写入站流量存在不确定性，不做对照推导，表头上方灰字说明「端口转发在流量到达时生效，不列入监听端口对照」） |
| masqueradeSet 成功（changed=true） | 重拉 masqueradeStatus；changed=false 仅提示不重拉 |
| icmpRuleCreate/Delete / outboundRuleCreate/Delete / geoRuleCreate/Delete / appRuleCreate/Delete 成功 | 重拉对应清单；appRule 增删标记 portList 过期（应用配置端口定义影响对照放行判定，与服务规则同口径） |
| 高风险确认（FW_016）与面板端口保护（FW_005） | 共用 pendingDanger 机制（v1.2 涉险/高风险写请求：forwardRuleCreate / forwardRuleDelete / masqueradeSet / geoRuleCreate / geoRuleDelete / appRuleCreate / appRuleDelete）；**服务端权威顺序**——首次提交不带 confirmDanger，由服务端按序校验：命中面板端口保护返回 FW_005 → 弹 5.3 确认后携 confirmDanger=true 重提；否则高风险返回 FW_016 → 弹 5.13 确认后携 confirmDanger=true 重提；同一 confirmDanger 同时满足两层（服务端顺序 FW_005 → FW_016，重提不再返回 FW_005）；每次按服务端返回的 code 弹出对应确认，确认后原请求带 confirmDanger:true 重提交 |

## 第 3 节 字典 Key 清单

| Key | 取值（=01-solution/04-business-enum.md 定稿） | 用途 |
|-----|--------------------------------------------|------|
| firewall_backend | ufw / firewalld / none | 页头后端类型 Tag + 引导态判定（none） |
| firewall_rule_action | allow / deny / reject / limit | 动作筛选下拉（多选）+ 动作列 dict + colorTag + 添加 Dialog 动作下拉（options=响应 supportedActions 权威面，api D-01/I-04）；**v1.1**：服务规则表 / 名单表动作列 + 添加服务规则 / 添加名单条目 Dialog 的「处理方式」下拉（固定三值 放行 / 丢弃 / 拒绝，api D-15） |
| firewall_rule_protocol | tcp / udp | 协议筛选下拉 + 协议列 dict + 添加 Dialog 协议下拉 |
| listen_port_state | allowed_by_rule / no_allow_rule | 对照表开放状态列 dict + colorTag |
| panel_role | admin / readonly | 菜单可见性判定（authStore 复用；本模块 readonly 为子集视角，差异见 readonly 文档） |

**数据源规范偏差声明**（同 account-auth/panel-core/monitoring/service-mgmt 先例）：不实现 `POST /{domain}/dict/batch`（分册 3.6）——枚举全部固定值，字典由前端 TS 常量提供（enums.ts 单一事实源，共用同一文件）。此偏差为设计决策，待 Gate 1 复核。

**状态颜色方案**（分册状态颜色语义映射）：

| 值 | 颜色 | 语义依据 |
|----|------|---------|
| backend=ufw / firewalld | blue | 后端识别为中性信息（分册「进行中」蓝=激活态）；与 active Tag 并列呈现 |
| action=allow | green | 放行（分册「已通过/成功」语义） |
| action=deny | red | 阻断丢弃（分册「已拒绝」语义） |
| action=reject | orange | 明确拒绝（分册「异常」语义，与 deny 区分为可感知拒绝） |
| action=limit | blue | 限速放行（分册「进行中」蓝） |
| openState=allowed_by_rule | green | 已被规则放行 |
| openState=no_allow_rule | orange | 无放行规则（分册「异常」橙——风险提示态；external=true 行加浅橙底高亮，第 4.4 节） |
| active=true/false（后端运行状态） | green / gray | 运行中 / 未启用（透传属性，api 1.2 OUT-⑤ 无开关） |
| 名单类型 listType（v1.1） | whitelist=green / blacklist=red | 白名单 / 黑名单（由动作派生的展示值，api D-15） |
| 是否包含你的访问地址 isClientSource（v1.1） | true=orange / false=空白 | 「包含你当前的访问地址」标注（预警线索，权威判定在增删时，api I-15） |
| 区域是否放行面板端口 allowsPanelPort（v1.1） | true=green / false=red / null=orange | 已放行 / 未放行 / 无法判定（api D-17；null=区域内有服务的端口定义解析失败，从严按未放行提示） |
| 服务规则是否命中面板端口 isPanelPort（v1.1） | true=orange「命中面板端口」/ null=orange「可能命中面板端口」/ false=空白 | null=该服务的端口定义解析失败（api I-11，从严） |
| 区域使用状态 active（v1.1） | true=green / false=gray | 使用中（已绑定网卡或来源）/ 未使用（透传属性） |
| 地址伪装状态 enabled（v1.2） | true=green「已开启」/ false=gray「未开启」 | 后端实况透传属性 |
| 地区封禁国家标签（v1.2） | 国家代码 + 中文名（如 `CN · 中国`）；无颜色语义 | 国家清单来自 availableCountries（服务端下发） |
| 转发目标地址 / 出站目标地址为空（v1.2） | null 显示「本机」（端口转发）/「任意」（出站）灰字 | 可空字段呈现口径 |

## 第 4 节 列表页（核心页，/firewall，hybrid · Tab 布局）

**权限**：admin 全功能；readonly 为子集（无添加按钮、无操作列，见 readonly 文档）。

### 4.0 页头：后端状态 Card 与引导态（backendStatus，确认项 1）

页头 Card 恒为页面第一区块（各页签之上——v1.1 起最多五页签，按后端能力面渲染；2026-12-01 Gate 1 订正：原写「两 Tab」）：

| 元素 | 呈现 |
|------|------|
| 后端类型 | NTag（firewall_backend dict 颜色） |
| 运行状态 | NTag（active=true→green「运行中」/ false→gray「未启用」，透传属性） |
| 版本 | text（version=null →「—」，不虚构） |
| 动作支持面 | 灰字说明「当前后端支持动作：{supportedActions 中文逗号串}」（api D-01 权威面；v1.1 起 firewalld 为 放行 / 丢弃 / 拒绝，ufw 为四值） |
| 规则所在区域（v1.1） | firewalld 时灰字「规则所在区域：{zone}」（取自最近一次清单响应的 backend.zone，api D-12）；ufw 不呈现 |
| 刷新 | NButton（loading 防抖，重拉 backendStatus + 当前 Tab 清单） |
| 数据生成于 | 灰字 {generatedAt 本地时区}（api generatedAt 契约） |

**引导态**（backend=none，api FW_009/I-01「无后端≠无规则」契约的前端落法）：页头下方整页降级为 NEmpty 引导视图——「未检测到受支持的防火墙后端（ufw / firewalld）。请在服务器上安装并启用其一后刷新重试。」**不渲染任何页签与规则/对照内容、不呈现空规则列表**（FL S-42-02；提示页不提供代为安装入口，PRD FR-02）；保留页头刷新按钮（安装后重试入口）。FW_010（后端已识别但不可用）→ 页面级 NAlert error + 重试（4.2 同款落法），同样不渲染过期数据。

### 4.1 Tab 1 工具条（查询条件，确认项 2；参数变更即触发 ruleList）

| 控件 | 组件 | 取值与校验 | 查询方式 |
|------|------|-----------|---------|
| 动作筛选 | NSelect multiple（clearable） | firewall_rule_action 四值，空=全部 | 多选值逗号拼接 query `action`（api：逗号分隔多值；任一值非法→FW_001，正常 UI 下拉不可达） |
| 协议筛选 | NSelect（clearable，单选） | firewall_rule_protocol 两值，空=全部 | query `protocol` |
| 添加规则 | NButton（primary） | 打开添加 Dialog（第 5 节） | — |
| 刷新 | NButton（loading 防抖） | 以当前参数重拉 | — |
| 规则所在区域（v1.1） | 灰字说明 | firewalld 时呈现「规则所在区域：{zone}」（ruleList 响应 backend.zone，api D-12）；ufw 不呈现 | — |

表格上方灰字「数据生成于 {generatedAt}」+「共 N 条规则」。

### 4.2 Tab 1 表格列（端口规则，NDataTable，确认项 3）

| 列 | 类型 | 宽度 | 说明 |
|----|------|------|------|
| 序号 | index | 60 | — |
| 端口 | text | 140 | items[].port（"80" 或 "8080-8090" 显示形，api D-05） |
| 协议 | dict(firewall_rule_protocol) | 90 | items[].protocol |
| 方向 | text | 90 | items[].direction（恒 "ingress" 常量列，api 4.1.1 单值维度呈现） |
| 来源限制 | text | 170 | items[].source（null → 「任意」灰字；CIDR 原值） |
| 动作 | dict(firewall_rule_action) + colorTag | 110 | items[].action（第 3 节颜色方案） |
| 面板端口 | Tag | 100 | items[].isPanelPort=true → NTag orange「面板端口」；false → 空白（api D-06/I-05 标注，删除涉险预警线索） |
| 后端原始语义 | text | 260 | items[].rawSpec 原值透传（与后端自身工具输出互认，api 4.1.1；等宽字体呈现） |
| 操作 | action | 120 fixed:right | 见 4.3（readonly 视角整列不渲染） |

无分页（全量返回 api D-02）、无排序控件（服务端端口数值升序）；空结果 → NEmpty「后端无端口规则」（后端可用且无规则为常态，与引导态语义区分，api N2）；加载中 → 表格骨架。

### 4.3 Tab 1 操作列（operList，确认项 4）

| 按钮 | 可见性条件 | 二次确认 | 依据 |
|------|-----------|---------|------|
| 删除 | 恒显（全部规则行） | NPopconfirm「确认删除该规则？删除后即时生效。」；**若 isPanelPort=true，Popconfirm 文案加强**「该规则直接命中面板自身端口（{port}），删除后可能导致面板失去访问。」（预警线索前置）；提交后服务端 FW_005 权威兜底（第 5.3 节两段式） | api D-06/I-05；FL S-44-02 |

> 添加入口在工具栏（4.1）不在操作列（逐行添加无意义）。删除为唯一行级操作。

**在途互斥与结果反馈**（确认项 5 交叉，api I-05/I-07 前端落法）：

| 环节 | 行为 |
|------|------|
| 点击删除 | 行级 inFlight 登记——该行按钮置 loading/禁用 + 添加按钮禁用（防重复提交） |
| 成功（code=0） | message.success「规则已删除」+ 重拉 ruleList + portList 标记过期（第 2 节纪律） |
| FW_003 | warning「该规则已不存在（可能已在面板外删除）」+ 自动重拉 ruleList（实况同步，api D-07） |
| FW_005 | 危险确认 Modal（第 5.3 节两段式——服务端权威判定触发） |
| FW_007/FW_008 | 第 5.4 节结果反馈（同 create） |

### 4.4 Tab 2 表格列（监听端口对照，NDataTable）

工具条仅「刷新」按钮（无筛选参数，api port/list 无 query；对照为全量视图）。表格上方灰字「数据生成于 {generatedAt}」+「共 N 个监听端口」。

| 列 | 类型 | 宽度 | 说明 |
|----|------|------|------|
| 序号 | index | 60 | — |
| 协议 | text | 100 | items[].proto 原值透传（tcp/tcp6/udp/udp6，开放集合不枚举化——api D-04 同族匹配口径，不翻译） |
| 监听地址 | text | 170 | items[].addr 原样 |
| 端口 | text | 100 | items[].port |
| 监听进程 | text | 200 | process=null → 「—」；否则 `{name} ({pid})`（取不到不虚构，api 4.1.1） |
| 对外 | Tag | 90 | external=true → NTag blue「对外」；false → NTag gray「仅本机」（loopback 维度，api D-04） |
| 开放状态 | dict(listen_port_state) + colorTag | 140 | items[].openState（第 3 节颜色方案）；**openState=no_allow_rule ∧ external=true 的行加浅橙底高亮**——风险敞口重点提示对象（api D-04/PRD FR-04），表头上方灰字图例「橙底行=对外监听且无放行规则」（v1.1：放行判定含端口规则与 firewalld 服务规则，api D-20） |

无分页、无排序控件；空结果 → NEmpty「当前无监听端口」（罕见态，如实呈现）；加载中 → 骨架；监听读取部分失败条目 process=null 呈现「—」（不虚构，api 4.1.1）。

### 4.5 Tab 3 服务规则（v1.1 新增；仅 capabilities 含 service_rule 时渲染——即 firewalld）

**工具条**：「添加服务规则」NButton（primary，admin 专属，readonly 不渲染）→ 打开添加服务规则 Dialog（第 5.5 节）+「刷新」。表格上方灰字「数据生成于 {generatedAt} · 共 N 条服务规则 · 规则所在区域：{zone}」。

**表格列**（NDataTable）：

| 列 | 类型 | 宽度 | 说明 |
|----|------|------|------|
| 序号 | index | 60 | — |
| 服务 | text（等宽） | 160 | items[].service（服务名，如 ssh / http） |
| 来源限制 | text | 180 | items[].source（null → 「任意」灰字；CIDR 原值） |
| 动作 | dict(firewall_rule_action) + colorTag | 100 | items[].action（放行 / 丢弃 / 拒绝；第 3 节颜色方案） |
| 面板端口 | Tag | 150 | isPanelPort=true → orange「命中面板端口」；null → orange「可能命中面板端口」+ Tooltip「该服务的端口定义无法解析，删除前请确认是否涉及面板端口」；false → 空白 |
| 后端原始语义 | text（等宽） | 300 | items[].rawSpec 原值透传（与后端自身工具输出互认） |
| 操作 | action | 100 fixed:right | 见下（readonly 视角整列不渲染） |

无分页、无筛选、无排序控件（服务端按服务名字典序）；空结果 → NEmpty「当前区域没有服务规则」；加载中 → 表格骨架。随行字段 availableServices 为「添加服务规则」Dialog 的服务下拉数据源（不直接呈现于表格）。

**操作列**：

| 按钮 | 可见性条件 | 二次确认 | 依据 |
|------|-----------|---------|------|
| 删除 | 恒显（全部服务规则行） | NPopconfirm「确认删除服务规则 {service}？」；若 isPanelPort 为 true 或 null → **加强文案**「服务 {service} 覆盖面板自身端口，删除后可能导致面板失去访问。」；提交后服务端 FW_005 权威兜底（第 5.3 节） | api 4.2.4 / I-11；FL S-64-03 |

**在途互斥与结果反馈**：点击删除 → 行级 inFlight + 「添加服务规则」按钮禁用；成功（code=0）→ message.success「服务规则已删除」+ 重拉 serviceRuleList + portList 标记过期；FW_003 → warning「该规则已不存在（可能已在面板外删除）」+ 重拉；FW_005 → 危险确认 Modal（第 5.3 节）；FW_007 / FW_008 → 第 5.4 节结果反馈。

### 4.6 Tab 4 IP 黑白名单（v1.1 新增；capabilities 含 address_rule 时渲染——ufw 与 firewalld 均有）

**工具条**（名单类型筛选变更即触发 addressRuleList）：

| 控件 | 组件 | 取值与校验 | 查询方式 |
|------|------|-----------|---------|
| 名单类型筛选 | NSelect（clearable，单选） | 两值：白名单 / 黑名单；空=全部 | 映射为 query `action`（白名单=`allow`；黑名单=`deny,reject`；空=不传，api 4.3.4） |
| 添加名单条目 | NButton（primary） | 打开添加名单条目 Dialog（第 5.6 节） | — |
| 刷新 | NButton（loading 防抖） | 以当前参数重拉 | — |

表格上方灰字「数据生成于 {generatedAt} · 共 N 条」+ 说明「名单作用于全部端口。只对特定端口放行或拒绝某个来源，请在端口规则中填写来源限制。」

**表格列**：

| 列 | 类型 | 宽度 | 说明 |
|----|------|------|------|
| 序号 | index | 60 | — |
| 来源地址 | text（等宽） | 220 | items[].address（单个 IP 或网段） |
| 地址族 | text | 90 | items[].family（ipv4 → 「IPv4」/ ipv6 → 「IPv6」） |
| 名单类型 | Tag | 100 | items[].listType（whitelist → green「白名单」/ blacklist → red「黑名单」） |
| 动作 | dict(firewall_rule_action) + colorTag | 100 | items[].action |
| 备注 | Tag | 220 | isClientSource=true → orange「包含你当前的访问地址」+ Tooltip「修改这条规则可能让你立即失去面板访问」；false → 空白 |
| 后端原始语义 | text（等宽） | 300 | items[].rawSpec 原值透传 |
| 操作 | action | 100 fixed:right | 见下（readonly 视角整列不渲染） |

无分页、无排序控件；空结果 → NEmpty（无筛选时「名单为空」；有筛选时「没有符合条件的项目」）；加载中 → 骨架。

**操作列**：

| 按钮 | 可见性条件 | 二次确认 | 依据 |
|------|-----------|---------|------|
| 删除 | 恒显 | NPopconfirm「确认删除名单条目 {address}？」；若 isClientSource 且动作为放行 → **加强文案**「该条目放行了包含你当前访问地址的范围（{address}），删除后可能导致面板失去访问。」；提交后服务端 FW_005 权威兜底（来源维度） | api 4.3.4 / I-15；FL S-65-03 |

**在途互斥与结果反馈**：点击删除 → 行级 inFlight + 「添加名单条目」按钮禁用；成功 → message.success「名单条目已删除」+ 重拉 addressRuleList；FW_003 → warning「该条目已不存在（可能已在面板外删除）」+ 重拉；FW_005 → 危险确认 Modal（第 5.3 节，来源维度文案）；FW_007 / FW_008 → 第 5.4 节。

### 4.7 Tab 5 区域（v1.1 新增；仅 capabilities 含 zone 时渲染——即 firewalld）

**工具条**：「刷新」+ 表格上方灰字「数据生成于 {generatedAt} · 共 N 个区域 · 当前默认区域：{defaultZone}」+ 说明「面板的规则清单针对默认区域。切换默认区域后，端口规则、服务规则与名单显示新默认区域的内容。」

**表 A：区域表**（NDataTable，`scroll-x` 约 1500）：

| 列 | 类型 | 宽度 | 说明 |
|----|------|------|------|
| 序号 | index | 60 | — |
| 区域 | text | 160 | items[].name；isDefault=true 时追加 NTag blue「默认」 |
| 状态 | Tag | 90 | active → green「使用中」/ gray「未使用」 |
| 目标 | text | 130 | items[].target 原值透传（不翻译） |
| 网卡 | text | 160 | interfaces 逗号串；空 → 「—」 |
| 来源 | text | 160 | sources 逗号串；空 → 「—」 |
| 服务 | text（省略 + Tooltip 全量） | 200 | services 逗号串；空 → 「—」 |
| 端口 | text（省略 + Tooltip 全量） | 200 | ports 逗号串；空 → 「—」 |
| 富规则 | text | 100 | `{n} 条` + Tooltip 逐行列出原文（含面板不解析的高级形态——只读呈现，不提供增删） |
| 面板端口 | Tag | 110 | allowsPanelPort：true → green「已放行」/ false → red「未放行」/ null → orange「无法判定」 |
| 操作 | action | 150 fixed:right | 「设为默认区域」（isDefault=true 的行不显示；readonly 整列不渲染） |

**表 A 操作列**：

| 按钮 | 可见性条件 | 二次确认 | 依据 |
|------|-----------|---------|------|
| 设为默认区域 | isDefault=false 的区域行 | NPopconfirm「将默认区域切换为 {zone}？之后新连接和未指定区域的网卡都按该区域处理。」；allowsPanelPort 为 false 或 null → **加强文案**「区域 {zone} 未放行面板自身端口，切换后可能导致面板失去访问。」；按钮只负责弹出确认，执行绑定在 Popconfirm 的确认回调；提交后服务端 FW_005 权威兜底（区域维度） | api 4.4.4 / I-19；FL S-66-02 |

**表 B：网卡归属表**（标题「网卡所属区域」；NDataTable）：

| 列 | 类型 | 宽度 | 说明 |
|----|------|------|------|
| 序号 | index | 60 | — |
| 网卡 | text（等宽） | 220 | interfaces[].name |
| 当前区域 | text / Tag | 220 | interfaces[].zone（null → gray Tag「跟随默认区域」） |
| 操作 | action | 150 fixed:right | 「调整所属区域」→ 打开调整网卡所属区域 Modal（第 5.7 节）；readonly 整列不渲染 |

无分页、无排序控件；区域表空结果 → NEmpty「未读取到区域信息」；网卡表空结果 → NEmpty「未读取到网卡信息」（均如实呈现）；加载中 → 骨架。

**在途互斥与结果反馈**（两表共用区域级 inFlight，切换进行中时「设为默认区域」与「调整所属区域」全部禁用）：成功 → message.success「默认区域已切换为 {zone}」/「网卡 {interface} 已调整到区域 {zone}」（changed=false → info「{zone} 已经是默认区域」/「网卡 {interface} 已在该区域」，未执行、不重拉规则清单）+ 重拉 zoneList（changed=true 时另将 ruleList / serviceRuleList / addressRuleList / portList 标记过期，第 2 节纪律）；FW_014 → error「区域不存在（可能已在面板外变更）」+ 重拉 zoneList；FW_015 → error「网卡不存在，请刷新后重试」+ 重拉 zoneList；FW_005 → 危险确认 Modal（第 5.3 节，区域维度文案）；FW_007 / FW_008 → 第 5.4 节。

### 4.7a 页签矩阵（v1.2，按 capabilities 渲染）

| 后端 | 页签（顺序） |
|------|-------------|
| ufw（capabilities 含 port_rule/address_rule/app_rule/outbound_rule） | 端口规则 / 应用配置 / IP 黑白名单 / 出站规则 / 监听端口对照 |
| firewalld（capabilities 含 port_rule/service_rule/address_rule/zone/forward_port/masquerade/icmp_block/outbound_rule/geo_block） | 端口规则 / 服务规则 / IP 黑白名单 / 区域 / 端口转发 / 地址伪装 / ICMP 阻断 / 出站规则 / 地区封禁 / 监听端口对照 |
| none | 无页签（引导态 4.0） |

### 4.8 Tab 端口转发（v1.2；仅 capabilities 含 forward_port——firewalld）

**工具条**：「添加端口转发」NButton（primary，admin 专属）→ 打开 5.8 Dialog +「刷新」。表格上方灰字「数据生成于 {generatedAt} · 共 N 条规则 · 规则所在区域：{zone}」+ 说明「端口转发在流量到达时生效，不列入监听端口对照；转发到其他主机通常还需要开启地址伪装。」。

| 列 | 类型 | 宽度 | 说明 |
|----|------|------|------|
| 序号 | index | 60 | — |
| 来源端口 | text | 120 | items[].sourcePort（"8080" 或 "8080-8090"） |
| 协议 | dict(firewall_rule_protocol) | 90 | items[].protocol |
| 目标端口 | text | 110 | items[].toPort |
| 目标地址 | text（等宽） | 170 | items[].toAddr（null → 「本机」灰字） |
| 面板端口 | Tag | 110 | isPanelPort=true → orange「命中面板端口」（预警线索） |
| 后端原始语义 | text（等宽） | 280 | items[].rawSpec 原值透传 |
| 操作 | action | 100 fixed:right | 「删除」NPopconfirm（isPanelPort=true 加加强文案；提交后 FW_005/FW_016 服务端权威兜底）；readonly 整列不渲染 |

操作结果：成功 → toast「端口转发规则已删除」+ 重拉 forwardRuleList；FW_003 → warning + 重拉；FW_005 → 面板端口保护危险确认（5.3）；FW_016 → 高风险确认（5.13）；FW_007/FW_008 → 5.4。

### 4.9 Tab 地址伪装（v1.2；仅 capabilities 含 masquerade——firewalld）

**内容**：NCard 状态区——「当前状态：已开启（green）/ 未开启（gray）」+ 说明「把转发到其他主机的流量伪装成本机地址；开启/关闭会立即生效并写入永久配置。」+ 开关（NSwitch，admin 专属；readonly 以只读 NTag 呈现，不可操作）+「刷新」。切换开关 → 调 masqueradeSet（首次提交不带 confirmDanger；服务端返回 FW_016 → 弹 5.13 高风险确认（写明将开启/关闭地址伪装）→ 携 confirmDanger=true 重提）；成功 changed=true → toast「地址伪装已开启/已关闭」+ 重拉 status；changed=false → info「地址伪装已处于该状态」（不重拉）；FW_007/FW_008 → 5.4。页头/页签内灰字说明需同时有转发到其他主机的端口转发规则才有意义。

### 4.10 Tab ICMP 阻断（v1.2；仅 capabilities 含 icmp_block——firewalld）

**工具条**：「添加 ICMP 阻断」NButton（primary，admin 专属）→ 打开 5.9 Dialog +「刷新」；表格上方灰字「数据生成于 {generatedAt} · 共 N 条 · 已阻断的 ICMP 类型将被丢弃（默认区域生效）」。

| 列 | 类型 | 宽度 | 说明 |
|----|------|------|------|
| 序号 | index | 60 | — |
| ICMP 类型 | text（等宽）+ 中文释义 | 220 | items[].icmpType（如 echo-request →「回显请求（ping）」——常见类型附中文说明，其余原样显示） |
| 后端原始语义 | text（等宽） | 280 | items[].rawSpec |
| 操作 | action | 100 fixed:right | 「删除」NPopconfirm「确认取消对 {icmpType} 的阻断？」→ icmpRuleDelete；readonly 整列不渲染 |

成功 → toast「已取消该 ICMP 阻断」+ 重拉；FW_003 → warning + 重拉；FW_007/FW_008 → 5.4。

### 4.11 Tab 出站规则（v1.2；capabilities 含 outbound_rule——ufw / firewalld）

**工具条**：「添加出站规则」NButton（primary，admin 专属）→ 5.10 Dialog +「刷新」；表格上方灰字「数据生成于 {generatedAt} · 共 N 条 · 出站规则只约束从本机发出的连接，不影响面板访问。」

| 列 | 类型 | 宽度 | 说明 |
|----|------|------|------|
| 序号 | index | 60 | — |
| 目标端口 | text | 120 | items[].port（"53" 或 "8000-8100"） |
| 协议 | dict(firewall_rule_protocol) | 90 | items[].protocol |
| 目标地址 | text（等宽） | 170 | items[].destination（null → 「任意」灰字） |
| 动作 | dict(firewall_rule_action) + colorTag | 100 | items[].action（allow/deny/reject；第 3 节配色） |
| 后端原始语义 | text（等宽） | 280 | items[].rawSpec |
| 操作 | action | 100 fixed:right | 「删除」NPopconfirm「确认删除该出站规则？」；readonly 整列不渲染 |

成功 → toast + 重拉；FW_003/FW_006/FW_007/FW_008 按 5.4 / 4.3 口径。

### 4.12 Tab 地区封禁（v1.2；仅 capabilities 含 geo_block——firewalld）

**工具条**：「添加地区封禁」NButton（primary，admin 专属）→ 打开 5.11 Modal（选择国家后确认）+「刷新」；表格上方灰字「数据生成于 {generatedAt} · 共 N 个国家/地区已封禁 · 封禁基于公开国家地址段，添加时需要联网获取地址段」。

| 列 | 类型 | 宽度 | 说明 |
|----|------|------|------|
| 序号 | index | 60 | — |
| 国家/地区 | text | 200 | `{countryName}（{countryCode}）`（countryName 取 availableCountries 中文名） |
| IPv4 地址段 | text | 110 | v4EntryCount（null → 「—」不虚构） |
| IPv6 地址段 | text | 110 | v6EntryCount（null → 「—」） |
| 后端原始语义 | text（等宽） | 280 | items[].rawSpec |
| 操作 | action | 100 fixed:right | 「删除」NPopconfirm「确认取消对 {countryName} 的封禁？」（删除封禁属恢复访问、风险较低，不加强警示文案；若用户仍被其他规则阻挡则由后端守卫如实反馈）→ geoRuleDelete；readonly 整列不渲染 |

成功 → toast「已取消对 {countryName} 的封禁」+ 重拉；FW_003 → warning + 重拉；FW_005 → 5.3（来源维度，data.countryCode 标注）；FW_016 → 5.13；FW_007/FW_008 → 5.4（FW_008 若含永久回滚说明，文案展示 data.reason）。**列表可用国家下拉数据源 = items + availableCountries（服务端下发）**。

### 4.13 Tab 应用配置（v1.2；仅 capabilities 含 app_rule——ufw）

**工具条**：「添加应用配置规则」NButton（primary，admin 专属）→ 5.12 Dialog +「刷新」；表格上方灰字「数据生成于 {generatedAt} · 共 N 条 · 按 ufw 应用配置（application profile）放行或拦截」。

| 列 | 类型 | 宽度 | 说明 |
|----|------|------|------|
| 序号 | index | 60 | — |
| 应用配置 | text | 160 | items[].app（如 OpenSSH / Nginx Full） |
| 来源限制 | text | 170 | items[].source（null → 「任意」灰字） |
| 动作 | dict(firewall_rule_action) + colorTag | 100 | items[].action（allow/deny/reject） |
| 面板端口 | Tag | 140 | isPanelPort=true → orange「命中面板端口」；null → orange「可能命中面板端口」+ Tooltip；false → 空白 |
| 后端原始语义 | text（等宽） | 280 | items[].rawSpec |
| 操作 | action | 100 fixed:right | 「删除」NPopconfirm（isPanelPort 为 true/null 且放行类 → 加强文案）；readonly 整列不渲染 |

成功 → toast + 重拉 appRuleList + portList 标记过期；FW_005/FW_003/FW_006/FW_007/FW_008 按口径。

## 第 5 节 表单页（添加规则 Dialog，确认项 5）

**形态依据**：添加规则 4 字段（port/protocol/source/action，< 5 字段 → Dialog，分册 3.2 表单类型判定）；无独立表单路由页。入口：Tab 1 工具栏「添加规则」按钮 → NModal Dialog（宽 520px，标题「添加端口规则」）。

### 5.1 表单字段（NForm，api create req 推断）

| 字段 | 组件 | 取值与校验（前端预校验 + 服务端 R-14 兜底 FW_001/002） |
|------|------|------------------------------------------------------|
| 端口 port | NInput | 占位「80 或 8080-8090」；正则 `^([1-9]\d{0,4})(-([1-9]\d{0,4}))?$` + 1-65535 + N≤M（api D-05/FW_001） |
| 协议 protocol | NSelect | firewall_rule_protocol 两值（tcp 默认） |
| 来源限制 source | NInput（可空） | 空=任意来源（占位「留空=任意来源」）；非空须为合法 IPv4/IPv6 CIDR（api D-05/FW_002） |
| 动作 action | NSelect | options=backendStatus.supportedActions 权威面（api D-01/I-04：firewalld 环境列 放行 / 丢弃 / 拒绝〔v1.1，经富规则〕，ufw 列四值——正常 UI 不可达 FW_004）；下拉项附中文释义（allow 放行 / deny 丢弃 / reject 拒绝 / limit 限速放行） |

direction 不入表单（固定入站单值维度，api D-05）；表单底部灰字说明「规则经当前后端即时生效（firewalld 环境同时写入永久配置与运行态）」（api D-08 双写口径的用户可知会项）。按钮：**添加 / 取消**（工具类无审批语义，分册按钮组合参照 master_data 的 保存/取消 形态）。

### 5.2 提交行为

校验通过 → ruleCreate（POST，CSRF）→ 成功 message.success「规则已添加」+ 关闭 Dialog + 重拉 ruleList + portList 标记过期（第 2 节纪律）。

### 5.3 FW_005 两段式危险确认（api D-06 / D-16 / I-05 的前端落法，面板端口保护硬项；v1.1 扩展为三维度）

无论前端是否预判（isPanelPort / isClientSource / allowsPanelPort 标注均为预警线索，4.2 / 4.3 / 4.5 ~ 4.7），**权威判定以服务端为准**：任一写接口未携 confirmDanger 而命中涉险条件 → 服务端返回 FW_005 → 前端弹出危险确认 Modal，按 data.hit 选择文案与详情：

| hit（维度） | 触发的操作 | 警示文案 | 命中详情 |
|------------|-----------|---------|---------|
| panel_port（端口维度，v1.0 既有 + v1.1 扩至服务规则） | 端口规则：添加丢弃 / 拒绝且命中面板端口、删除命中面板端口的放行规则；服务规则：添加丢弃 / 拒绝且服务端口覆盖面板端口（或无法判定）、删除覆盖面板端口的放行类服务规则 | 「此操作可能导致面板失去访问，确认执行前请确保保有服务器本地 / SSH 救援通道。」 | 面板端口 / 规则端口或服务名 / 动作 |
| client_source（来源维度，v1.1） | 名单：添加黑名单条目、删除白名单条目，且条目地址范围包含你当前访问面板所用的地址，**或服务端无法确定你的访问地址**（取不到则一律二次确认，api D-16） | 常规：「这条名单规则的地址范围包含你当前访问面板所用的地址，执行后你可能会立即失去面板访问。确认执行前请确保保有服务器本地 / SSH 救援通道。」；**`clientIp` 为空（服务端无法确定访问地址）时改为**：「无法确定你当前的访问地址，这条名单规则可能把你挡在面板之外。确认执行前请确保保有服务器本地 / SSH 救援通道。」 | 面板端口 / 条目地址 / 你的访问地址（为空时不显示该行，改用上列文案）/ 动作 |
| zone_switch（区域维度，v1.1） | 区域：设为默认区域、调整网卡所属区域，且目标区域未放行面板端口（或无法判定） | 「目标区域未放行面板自身端口，切换后可能导致面板失去访问。确认执行前请确保保有服务器本地 / SSH 救援通道。」 | 面板端口 / 目标区域 / 操作名（设为默认区域 / 调整网卡所属区域）/ 网卡（调整时） |

| 元素 | 呈现 |
|------|------|
| 标题 | 「危险操作：面板端口保护」（NModal 警示态；三维度共用，宽 480px，`:mask-closable="false"`） |
| 警示文案 | 按上表（服务端 data.hint 若提供则优先——实现提示：hint 文案须为用户能懂的自然语言，不出现字段名） |
| 命中详情 | NDescriptions（单列）按维度列出上表字段；空值不显示 |
| 按钮 | 「确认执行」（error 态，点击 → 原请求追加 confirmDanger:true 重新提交）/「取消」（左侧） |

待确认请求 pendingDanger 扩展为八类：ruleCreate（原请求）/ ruleDelete（ruleKey）/ serviceRuleCreate（原请求）/ serviceRuleDelete（ruleKey）/ addressRuleCreate（原请求）/ addressRuleDelete（ruleKey）/ zoneSetDefault（zone）/ zoneBindInterface（zone、interface）；**v1.2 扩展涉险请求：forwardRuleCreate（原请求）/ forwardRuleDelete（ruleKey）/ geoRuleCreate（原请求）/ geoRuleDelete（ruleKey）/ appRuleCreate（原请求）/ appRuleDelete（ruleKey）**（首次提交不带 confirmDanger，服务端返回 FW_005 → 本 Modal；确认后携 confirmDanger=true 重提，同一标记同时满足 FW_005 与 FW_016 两层）；确认后按类型回到对应写 Action 重提交。confirmDanger 每次涉险操作独立要求（不记忆，api 幂等语义）；确认后执行结果按 5.4 反馈。FW_005 拒绝未发生变更不记审计（api I-07），前端停留 Modal 等待用户决策。

### 5.4 结果反馈（FW_006/007/008，api D-07/D-08）

| code | 反馈 |
|------|------|
| FW_006 | warning「等价规则已存在，未重复添加」+ 关闭 Dialog（api D-07 不静默） |
| FW_007 | NModal 说明框：「永久配置已写入，运行态应用失败——规则将在防火墙服务重启后生效。」+ data 两层状态（api D-08：不回滚不虚构）；关闭后重拉 ruleList |
| FW_008 | error「后端命令执行失败：{data.reason}」（Dialog 保持打开供修正重试） |

### 5.5 添加服务规则 Dialog（serviceRuleCreate，v1.1；仅 firewalld）

**形态依据**：3 字段 < 5 → NModal Dialog（分册 3.2 表单类型判定）；无独立表单路由页。入口：服务规则 Tab 工具栏「添加服务规则」按钮 → NModal（宽 520px，标题「添加服务规则」，`:mask-closable="false"`）。按钮只负责打开弹窗。

| 字段 | 组件 | 取值与校验（前端预校验 + 服务端 R-14 兜底 FW_012 / FW_002 / FW_001） |
|------|------|------------------------------------------------------|
| 服务 service | NSelect（filterable；必选） | 选项=serviceRuleList 响应 availableServices（按字典序）；未选择时「添加」禁用；服务不在候选内 → FW_012 字段错误「请从列表中选择一个服务」 |
| 来源限制 source | NInput（可空） | 空=任意来源（占位「留空=任意来源」）；非空须为合法 IPv4/IPv6 网段（FW_002） |
| 处理方式 action | NSelect（默认放行） | 固定三值：放行（allow）/ 丢弃（deny）/ 拒绝（reject）（api D-15；不提供限速放行） |

表单底部灰字说明「规则写入默认区域 {zone}，同时写入永久配置并立即生效。」（api D-14 双写口径的用户可知会项）。按钮：**添加 / 取消**。

**提交行为**：校验通过 → serviceRuleCreate（POST，CSRF）→ 成功 message.success「服务规则已添加」+ 关闭 Dialog + 重拉 serviceRuleList + portList 标记过期（第 2 节纪律）。

**结果反馈**：FW_005 → 危险确认 Modal（第 5.3 节，端口维度）；FW_006 → warning「等价规则已存在，未重复添加」+ 关闭 Dialog；FW_007 / FW_008 → 第 5.4 节（FW_008 Dialog 保持打开）；FW_012 / FW_002 → Dialog 内对应字段错误（保持打开）；FW_009 → 兜底跳引导态；FW_010 → 页面级不可用横幅 + 关闭 Dialog。

### 5.6 添加名单条目 Dialog（addressRuleCreate，v1.1；ufw / firewalld）

**形态依据**：3 字段 < 5 → NModal Dialog；无独立表单路由页。入口：IP 黑白名单 Tab 工具栏「添加名单条目」按钮 → NModal（宽 520px，标题「添加名单条目」，`:mask-closable="false"`）。按钮只负责打开弹窗。

| 字段 | 组件 | 取值与校验（前端预校验 + 服务端 R-14 兜底 FW_011 / FW_001） |
|------|------|------------------------------------------------------|
| 名单类型 listType | NRadioGroup（默认白名单） | 两值：白名单（放行来源）/ 黑名单（拦截来源）——决定「处理方式」的可选项与提交的 action |
| 来源地址 address | NInput（必填） | 占位「单个 IP 或网段，如 203.0.113.5 或 203.0.113.0/24，支持 IPv6」；须为单个 IP 或 CIDR（FW_011 字段错误「请输入单个 IP 或网段」） |
| 处理方式 action | NSelect | 名单类型=白名单 → 固定「放行」（allow，只读呈现）；名单类型=黑名单 → 两值：拒绝（reject，默认）/ 丢弃（deny）——api D-15 固定三值；切换名单类型时重置为对应默认值 |

表单底部灰字说明「名单作用于全部端口。只对特定端口放行或拒绝某个来源，请在端口规则中填写来源限制。」。按钮：**添加 / 取消**。

**提交行为**：校验通过 → addressRuleCreate（POST，CSRF；req `{address, action, confirmDanger?}`）→ 成功 message.success「名单条目已添加」+ 关闭 Dialog + 重拉 addressRuleList（名单类型筛选保持）。

**结果反馈**：FW_005 → 危险确认 Modal（第 5.3 节，来源维度——添加黑名单且地址范围包含你当前的访问地址，或服务端无法确定你的访问地址〔取不到则一律二次确认，api D-16〕）；FW_006 → warning「等价条目已存在，未重复添加」+ 关闭 Dialog；FW_007 / FW_008 → 第 5.4 节；FW_011 → 地址字段错误（保持打开）；FW_009 / FW_010 同 5.5。

### 5.7 调整网卡所属区域 Modal（zoneBindInterface，v1.1；仅 firewalld）

**形态依据**：2 字段（1 只读 + 1 选择）< 5 → NModal；无独立表单路由页。入口：区域 Tab 网卡归属表操作列「调整所属区域」按钮 → NModal（宽 480px，标题「调整网卡所属区域」，`:mask-closable="false"`）。按钮只负责打开弹窗。

| 字段 | 组件 | 取值与校验 |
|------|------|-----------|
| 网卡 interface | 只读文本 | 发起调整的网卡名（来自 zoneList 响应 interfaces[].name） |
| 目标区域 zone | NSelect（filterable；必选） | 选项=区域表全部区域名（zoneList 响应 items[].name）；默认值=该网卡当前所属区域，未指定时为默认区域；未选择时「调整」禁用 |

表单底部灰字说明「调整后该网卡的连接按目标区域的规则处理，同时写入永久配置并立即生效。」。按钮：**调整 / 取消**（「调整」为表单提交按钮，提交中 loading）。

**提交行为**：zoneBindInterface（POST，CSRF；req `{zone, interface, confirmDanger?}`）→ 成功（changed=true）message.success「网卡 {interface} 已调整到区域 {zone}」+ 关闭 Modal + 重拉 zoneList + 三份规则清单与端口对照标记过期；changed=false → info「网卡 {interface} 已在该区域」+ 关闭 Modal（不重拉规则清单）。

**结果反馈**：FW_005 → 危险确认 Modal（第 5.3 节，区域维度；目标区域的「面板端口」列为 red / orange 时为预警线索）；FW_014 → Modal 内 error「区域不存在，请刷新后重试」+ 重拉 zoneList；FW_015 → Modal 内 error「网卡不存在，请刷新后重试」+ 重拉 zoneList；FW_007 / FW_008 → 第 5.4 节（FW_007 关闭后另重拉 zoneList）。

### 5.8 添加端口转发规则 Dialog（forwardRuleCreate，v1.2；仅 firewalld）

入口：端口转发页签工具栏「添加端口转发」→ NModal（宽 520px，标题「添加端口转发规则」，`:mask-closable="false"`）。

| 字段 | 组件 | 取值与校验（前端预校验 + 服务端兜底 FW_001 / FW_011 / FW_005 / FW_016） |
|------|------|------|
| 来源端口 port | NInput | 占位「80 或 8080-8090」；端口形态正则 + 1-65535 + N≤M |
| 协议 protocol | NSelect | tcp / udp（默认 tcp） |
| 目标端口 toPort | NInput | 1-65535 单端口 |
| 目标地址 toAddr | NInput（可空） | 占位「留空=转发到本机；填写单个 IP 可转发到其他主机」；非空须为单个 IPv4/IPv6 地址 |
| 说明 | 灰字 | 「提交前需要二次确认；来源端口命中面板端口时会先提示面板端口保护。firewalld 环境同时写入永久配置并立即生效。」 |
| 按钮 | — | 「取消」/「下一步」（primary——首次提交不带 confirmDanger，由服务端按序校验：命中面板端口保护返回 FW_005 → 弹 5.3 确认后携 confirmDanger=true 重提；否则高风险返回 FW_016 → 弹 5.13 确认后携 confirmDanger=true 重提；同一 confirmDanger 同时满足两层） |

结果：成功 toast「端口转发规则已添加」→ 关闭 + 重拉；首次提交不带 confirmDanger——服务端先判 FW_005 → 弹 5.3（端口维度，确认后携 confirmDanger=true 重提）或直接 FW_016 → 弹 5.13（确认后携 confirmDanger=true 重提）；FW_006 → warning 等价已存在（关闭）；FW_007/FW_008 → 5.4。

### 5.9 添加 ICMP 阻断 Dialog（icmpRuleCreate，v1.2；仅 firewalld）

入口：ICMP 阻断页签工具栏「添加 ICMP 阻断」→ NModal（标题「添加 ICMP 阻断」）。字段：ICMP 类型 icmpType（NSelect filterable，选项=icmpRuleList 响应 availableTypes；常见类型中文说明）；按钮「取消」/「添加」；成功 toast「已阻断 {icmpType}」+ 重拉；FW_006 / FW_019 / FW_007 / FW_008 按口径（FW_019 字段错误保持打开）。

### 5.10 添加出站规则 Dialog（outboundRuleCreate，v1.2；ufw / firewalld）

入口：出站规则页签工具栏「添加出站规则」→ NModal（标题「添加出站规则」）。字段：目标端口 port（NInput，端口/端口段）；协议 protocol（NSelect tcp/udp）；目标地址 destination（NInput 可空，CIDR，占位「留空=任意目标地址」）；动作 action（NSelect：放行 allow / 丢弃 deny / 拒绝 reject）；说明灰字「出站规则只约束从本机发出的连接。」；按钮「取消」/「添加」。结果：成功 toast + 重拉；FW_006 / FW_001 / FW_002 / FW_007 / FW_008 按口径。

### 5.11 添加地区封禁 Modal（geoRuleCreate，v1.2；仅 firewalld）

入口：地区封禁页签工具栏「添加地区封禁」→ NModal（宽 480px，标题「添加地区封禁」，`:mask-closable="false"`）。

| 字段 | 组件 | 取值与校验 |
|------|------|-----------|
| 国家/地区 countryCode | NSelect（filterable，单选） | 选项=geoRuleList 响应 availableCountries（code + 中文名）；未选择时「下一步」禁用 |
| 说明 | NAlert info | 「封禁后将丢弃来自该国家/地区公开地址段的访问。面板会在联网获取该国地址段后写入规则，同时写入永久配置并立即生效；如果该地址段包含你当前的访问地址，会先给出面板端口保护提示。」 |
| 按钮 | — | 「取消」/「下一步」（首次提交不带 confirmDanger，由服务端按序校验：命中面板端口保护返回 FW_005 → 弹 5.3 确认后携 confirmDanger=true 重提；否则高风险返回 FW_016 → 弹 5.13 确认后携 confirmDanger=true 重提；同一 confirmDanger 同时满足两层） |

结果：成功 toast「已封禁 {countryName}」+ 关闭 + 重拉 geoRuleList；首次提交不带 confirmDanger——服务端先判 FW_005 → 弹 5.3（来源维度，data.countryCode 说明，确认后携 confirmDanger=true 重提）或直接 FW_016 → 弹 5.13（确认后携 confirmDanger=true 重提）；FW_017 → 字段错误（国家不合法，保持打开）；FW_018 → 弹窗内 NAlert error「获取 {countryName} 地址段失败：{data.reason}」+「重试」（保持打开，不写后端）；FW_006 → warning 已封禁；FW_007/FW_008 → 5.4。

### 5.12 添加应用配置规则 Dialog（appRuleCreate，v1.2；仅 ufw）

入口：应用配置页签工具栏「添加应用配置规则」→ NModal（标题「添加应用配置规则」）。字段：应用配置 app（NSelect filterable，选项=availableApps；必选）；来源限制 source（NInput 可空，CIDR）；处理方式 action（NSelect：放行 / 丢弃 / 拒绝）；说明灰字「规则作用于全部端口；应用配置定义覆盖面板端口且为阻断类时会触发面板端口保护。」；按钮「取消」/「添加」。结果：FW_005 → 5.3（端口维度）；FW_020 → 字段错误；FW_006 / FW_002 / FW_001 / FW_007 / FW_008 按口径；成功 toast「应用配置规则已添加」+ 重拉 + portList 标记过期。

### 5.13 高风险操作二次确认 Modal（FW_016，v1.2）

权威判定在服务端：高风险写请求（端口转发增删、地址伪装开关、地区封禁增删）首次提交不带 confirmDanger，由服务端按序校验——未命中面板端口保护（FW_005）且未携 confirmDanger 时返回 FW_016 → 前端弹 NModal（标题「高风险操作确认」，宽 480px，`:mask-closable="false"`）：

| 元素 | 呈现 |
|------|------|
| 警示区 | NAlert warning「该操作会直接影响主机网络转发/封禁行为，请确认后执行。」+ data.hint（若服务端提供，用户可读自然语言） |
| 操作详情 | NDescriptions：操作（data.action 映射中文，按 API 取值域：`forward_add`=添加端口转发 / `forward_delete`=删除端口转发 / `masquerade_enable`=开启地址伪装 / `masquerade_disable`=关闭地址伪装 / `geo_add`=添加地区封禁 / `geo_delete`=删除地区封禁）+ 关键参数（来自当前请求） |
| 按钮 | 「确认执行」（error 态；原请求追加 confirmDanger:true 重新提交）/「取消」 |
| 与面板端口保护（5.3）关系 | 前端不预弹本 Modal，由服务端权威判定：首次提交不带 confirmDanger——若服务端返回 FW_005（命中面板端口保护，更具体）→ 先弹 5.3，确认后携 confirmDanger=true 重提（同一 confirmDanger 同时满足两层，重提不再返回 FW_016）；服务端直接返回 FW_016 → 弹本 Modal，确认后携 confirmDanger=true 重提（服务端顺序：FW_005 → FW_016） |
| 结果 | 确认后按 5.4 / 各接口结果反馈；FW_005/FW_016 拒绝未发生变更不记审计 |

## 第 6 节 详情页

**无详情页**（确认项 6 判定 N/A）：api-firewall.md 无 detail 类接口（v1.0 全册 3 GET + 2 POST；**v1.1 全册 6 GET + 8 POST，四类清单〔端口规则 / 服务规则 / 名单 / 区域〕的全部字段均在列表行内呈现**——含 rawSpec 原始语义列即「与后端互认」的详情承载，api 4.1.1 / 4.2.1 / 4.3.1 / 4.4.1）；无 Drawer/独立详情路由、无子表 Card、无审批记录 Card、无操作日志 Card（操作历史经 account-auth 审计日志查询，PRD N4）。

## 第 7 节 路由定义与框架行为

| 路由 | 页面 | meta |
|------|------|------|
| /firewall | firewall（防火墙页：页头状态 Card + 引导态 + 页签〔端口规则 / 服务规则 / IP 黑白名单 / 区域 / 监听端口对照，按后端能力面渲染〕+ 添加规则 Dialog + 添加服务规则 Dialog + 添加名单条目 Dialog + 调整网卡所属区域 Modal + 危险确认 Modal + 部分生效说明） | `{requiresAuth:true}` |

**守卫**：复用全局守卫（initCheck → sessionCurrent → roles）；本模块无新增守卫。

**框架级边界**（复用 panel-core 框架行为，见 ../admin/panel-core/panel-core.md 第 7 节）：菜单渲染/安全入口前缀透明/顶栏均为 panel-core 宿主职责；本模块 1 个路由经模块页面挂载点接入（panel-core S-10），菜单项由 ModuleMenuRegistry 登记、服务端按角色下发（防火墙菜单对 admin/readonly 均可见——readonly 可进入查看，操作面为其不可见，FL/ADR-018）。

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | Action ↔ api-firewall.md 接口一一对应（S7） | ✅ 31/31 接口全映射，无虚构、无遗漏（v1.2 终态：GET 12 + POST 19；v1.0 5/5 → v1.1 14/14 → v1.2 +17，见第 23 项） |
| 2 | 字典 Key ↔ 04-business-enum.md 定稿枚举一一对应（S8） | ✅ 4/4（firewall_backend/firewall_rule_action/firewall_rule_protocol/listen_port_state）+ panel_role 复用；取值逐字一致 |
| 3 | 写 Action CSRF 注入完整 | ✅ 第 2 节 + 全局拦截器（v1.2 终态：19 个 POST 全部 ✓；v1.0 2 / v1.1 8 / v1.2 +11） |
| 4 | 动作支持面权威来源=服务端 supportedActions（动作下拉照此渲染），前端不自行推断 | ✅ 5.1 节（api D-01/I-04；FW_004 正常 UI 不可达已声明） |
| 5 | 面板端口保护两段式：服务端 FW_005 权威兜底 + 前端危险 Modal（confirmDanger 重提交）；前端 isPanelPort 标注仅为预警线索 | ✅ 4.2/4.3/5.3 节（api D-06/I-05，M7 硬项） |
| 6 | 刷新纪律符合 D-01 按需拉取：status 先行/Tab 懒加载/写后重拉规则+对照标记过期/无轮询 | ✅ 第 2 节纪律表 |
| 7 | FW_001~020 + AUTH_001/002/003/008 错误文案与 api 3.4 一一对应 | ✅ 第 1 节错误处理 + 4.0/4.3/5.4 节（v1.2 终态含 FW_011~015、FW_016~020 全部落位；FW_005 扩展维度见 5.3 / 5.8 / 5.11） |
| 8 | 引导态落法：backend=none 整页降级引导、不呈现空规则列表（无后端≠无规则）；FW_009 正常流程不可达兜底 | ✅ 4.0 节（api FW_009/I-01，PRD FR-02） |
| 9 | ADR-018：readonly 为子集视角（无添加按钮、操作列整列不渲染），权限矩阵 ✗ 项逐项负空间 | ✅ readonly 文档对应（v1.2 终态：19 个 ✗ 项逐项负空间，见 readonly 文档负空间表） |
| 10 | 无 📎 Scm* 组件；Naive UI 为栈版本表选型 | ✅ 头部组件体系 |
| 11 | 无详情页诚实性声明（无 detail 接口，rawSpec 列内承载后端互认语义） | ✅ 第 6 节 |
| 12 | 时间本地时区展示（generatedAt）、原值透传不翻译（rawSpec/proto/addr；version=null 呈「—」） | ✅ 4.0/4.2/4.4 节 |
| 13 | FW_007 部分生效如实反馈（不虚构全成功、不隐藏 Dialog 错误） | ✅ 5.4 节（api D-08/I-06） |
| 14 | v1.1：Action ↔ api 14 接口一一对应（S7）——新增 9 Action（3 读 + 6 写），一接口一 Action；8 个 POST 全部带 CSRF | ✅ 第 2 节 |
| 15 | 页签按 backendStatus.capabilities 渲染（v1.2 终态：ufw 五页签 / firewalld 十页签，表 4.7a），前端不自行推断后端能力 | ✅ 第 1 节 / 第 2 节纪律 / 4.7a（api D-19 / D-27） |
| 16 | v1.1：新增入口链路四环（触发 → 弹窗 → Action → 接口）逐环可达——添加服务规则 / 添加名单条目 / 调整网卡所属区域 / 设为默认区域；确认类按钮只弹确认、不自带执行 | ✅ 4.5 / 4.6 / 4.7 / 5.5 / 5.6 / 5.7 |
| 17 | v1.1：面板端口保护三维度（端口 / 来源 / 区域）共用 FW_005 两段式；前端标注仅为预警线索，权威判定在服务端；pendingDanger 八类回提 | ✅ 4.5 / 4.6 / 4.7 / 5.3（api D-16 / I-11 / I-15 / I-19） |
| 18 | v1.1：动作下拉权威来源不变（supportedActions）——firewalld 下新增 丢弃 / 拒绝，FW_004 正常 UI 不可达 | ✅ 5.1 节（api D-13） |
| 19 | v1.1：错误处理 FW_011~015 逐码落位 + FW_013 不渲染页签（后端不支持 ≠ 无规则） | ✅ 第 1 节 / 5.5 / 5.6 / 5.7 |
| 20 | v1.1：写后刷新纪律——服务规则增删标记端口对照过期；区域切换后三份规则清单标记过期（默认区域可能已变） | ✅ 第 2 节纪律（api D-12 / D-20） |
| 21 | v1.1：可空字段呈现——isPanelPort / allowsPanelPort 为 null 时按「可能命中 / 无法判定」从严提示，不虚构为未命中；interfaces[].zone 为 null 显示「跟随默认区域」 | ✅ 4.5 / 4.7 |
| 22 | v1.1：用户可见文案为自然语言——无内部术语、无感叹号堆叠；「面板端口」「默认区域」均为用户能懂的说法 | ✅ 4.5 ~ 4.7 / 5.3 / 5.5 ~ 5.7 |
| 23 | v1.2：Action ↔ api 31 接口一一对应（S7）——新增 17 Action（6 读两角色 + 11 写 admin），一接口一 Action；19 个 POST 全部带 CSRF | ✅ 第 2 节 |
| 24 | v1.2：页签按 backendStatus.capabilities 渲染（表 4.7a：ufw 五页签 / firewalld 十页签）；FW_013 对应页签不渲染、正常 UI 不可达 | ✅ 第 1 节 / 第 2 节纪律 / 4.7a |
| 25 | v1.2：高风险二次确认（FW_016）与面板端口保护（FW_005 扩展维度）共用 confirmDanger 与危险确认体系；每次独立要求、不记忆；被拒未变更不记审计；确认类按钮只弹确认不自带执行 | ✅ 4.3~4.7a / 5.3 / 5.8~5.13 |
| 26 | v1.2：错误处理 FW_011~020 逐码落位 + 新增 API 字段可空呈现（toAddr / destination / v4EntryCount / v6EntryCount / isPanelPort 的 null 从严提示）；字典无新增枚举，新展示常量与 admin 同源 | ✅ 第 1 / 3 / 4.8~4.13 节 |
| 27 | v1.2：高风险确认与面板端口保护统一为服务端权威顺序（首次提交不带 confirmDanger；命中面板端口保护先返回 FW_005→弹 5.3，否则高风险返回 FW_016→弹 5.13；同一 confirmDanger 同时满足两层；data.action 中文映射按 API 取值域） | ✅ 5.3 / 5.8 / 5.11 / 5.13（api D-21 / 增量 v1.2 §C） |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.2（Gate 1 订正，不升版本） | 2026-12-21 | content_changed | Gate 1 订正落实（05-reports/gate1-v081-B4-2026-12-20.md，用户裁定 2026-12-21）：**W-07**——5.8 / 5.11 / 5.13 统一为服务端权威确认顺序（首次提交不带 confirmDanger，服务端按序校验：FW_005 弹 5.3 / FW_016 弹 5.13，确认后携 confirmDanger=true 重提；同一 confirmDanger 同时满足两层），删除 5.11「前端先弹高风险确认 5.13 再提交」矛盾句，4.9 地址伪装开关 / 5.3 pendingDanger / 第 2 节纪律 / 增量节入口表与高风险确认段同步；**W-08**——第 2 节 S7 句改 31 接口终态（GET 12 + POST 19，删除旧 14 基线混写）、第 8 节第 1 项改 31/31、第 3/7/9/15 项同步、第 8 节 +第 27 项；**I-05**——4.12 删除说明草稿自问改陈述句；**I-08**——5.13 data.action 中文映射按 API 取值域（forward_add / forward_delete / masquerade_enable / masquerade_disable / geo_add / geo_delete）对齐；**设计默认确认**——状态行 / 最后更新 / 变更记录同步为「用户 2026-12-21 已确认」（ADR-043）；Action / 字段零变更 |
| v1.2 | 2026-12-21 | action_added + content_changed | v0.8.1 B4 防火墙增强增量轮（数据源升 api v1.2 / prd v1.2 / 原设计默认待用户复核——用户 2026-12-21 已确认〔ADR-043〕）：①**Action 14→31**（+17：forwardRuleList/Create/Delete、masqueradeStatus/Set、icmpRuleList/Create/Delete、outboundRuleList/Create/Delete、geoRuleList/Create/Delete、appRuleList/Create/Delete；S7 31/31）；②页签 4.7a 矩阵（ufw 五 / firewalld 十）+ 4.8~4.13 六个页签区块；③5.8~5.12 四个新 Dialog 与一个地区封禁 Modal + 5.13 高风险操作二次确认 Modal（FW_016）；④刷新纪律 +v1.2 增补表；⑤第 1 节错误处理 +FW_016~020 与 FW_005 扩展维度；第 3 节展示常量 +4 行；第 8 节 +第 23~26 项；**路由不变**；readonly 同步 |
| v1.0 | 2026-11-14 | initial | 首次生成：1 hybrid 页面（页头后端状态 Card + 引导态 + 端口规则/端口对照双 Tab + 添加规则 Dialog）、5 Action（3 读 + 2 写）、4 字典 Key + panel_role 复用、0 独立表单页（4 字段 Dialog）/0 详情页；面板端口保护两段式（FW_005 服务端权威 + 危险 Modal）、动作支持面权威渲染（supportedActions）、刷新纪律（status 先行/Tab 懒加载/写后对照标记过期）为本阶段核心交互定义 **代码对齐订正（不升版本，2026-12-01）**：4.2 端口规则删除加强文案句末「！」净化为「。」（frontend/tasks.md R8 报告 A-F51，与 FW_005 三维度文案净化同轮）；Action/流程零变化|
| v1.1 | 2026-11-30 | 增量 | v0.7 迭代 C9 D4（PRD v1.1 / api v1.1 / D1 三文档 v1.1 级联）：页签 2 → 5（新增 服务规则 / IP 黑白名单 / 区域，按后端能力面 capabilities 渲染）；新增 9 Action（admin 5 → 14）；新增 2 个表单 Dialog（添加服务规则 / 添加名单条目）与 1 个表单 Modal（调整网卡所属区域）；区域页签含区域表（「设为默认区域」）与网卡归属表；FW_005 危险确认扩展为三维度（端口 / 来源 / 区域）；端口规则动作下拉在 firewalld 下新增 丢弃 / 拒绝；页头与工具条增「规则所在区域」；错误处理新增 FW_011~015；全局一致性自查 +9；**同日收尾（不升版本）**：头部组件体系「无激活栈 profile」订正为 go-vue3；来源维度取数口径随 api D-16 引用 api-panel-core.md D-P25（面板经同机 nginx 回源时默认可取到访客地址，取不到则一律二次确认；提示文案与 Action 无变化）；**2026-12-01 Gate 1 订正（不升版本）**：5.3 / 5.6 / 增量节落入「或服务端无法确定你的访问地址」触发条件与 clientIp 为空时的替代文案（W-03）；第 8 节行 1/3/7/9 加 v1.0 基线注记（现值 14/14、8 POST、FW_011~015、8 个 ✗ 项）；页头与引导态的「两 Tab」改「最多五页签」（W-07） |

> FX 质量清单说明：FX-001~FX-141 逐条清单文件未随引擎 0.5.2 payload 发布（monitoring/panel-core/account-auth/service-mgmt 先例同口径复核），本节按分册 9 节结构逐节落实，并以第 8 节 22 项全局一致性自查替代可机械执行部分；全量 141 项留待 Gate 1 validation 执行。

## 增量 v1.1（2026-11-30）：v0.7 迭代 C9 D4——服务规则、IP 黑白名单与区域管理

> 依据 d0-clarification-v0.7-iteration-2026-11-30.md §1.3 C9、api-firewall.md v1.1 与 PRD v1.1。本节是权威增量；第 1 ~ 9 节已同步。

### 页签（按后端能力面渲染）

| 后端 | 页签 |
|------|------|
| ufw | 端口规则 / IP 黑白名单 / 监听端口对照 |
| firewalld | 端口规则 / 服务规则 / IP 黑白名单 / 区域 / 监听端口对照 |

页签是否出现取自页头状态接口的能力字段（capabilities），前端不自行推断。

### 新增入口（触发 → 弹窗 → Action → 接口）

| 入口 | 触发 | 弹窗 | Action | 接口 |
|------|------|------|--------|------|
| 添加服务规则（仅 firewalld） | 服务规则页签工具栏「添加服务规则」 | Dialog：服务（下拉，必选）/ 来源限制（可空）/ 处理方式（放行 / 丢弃 / 拒绝） | serviceRuleCreate | POST /firewall/service-rule/create |
| 删除服务规则 | 服务规则表操作列「删除」 | NPopconfirm（命中面板端口时加强文案） | serviceRuleDelete | POST /firewall/service-rule/delete |
| 添加名单条目 | IP 黑白名单页签工具栏「添加名单条目」 | Dialog：名单类型（白名单 / 黑名单）/ 来源地址 / 处理方式（白名单固定放行；黑名单选拒绝或丢弃） | addressRuleCreate | POST /firewall/address-rule/create |
| 删除名单条目 | 名单表操作列「删除」 | NPopconfirm（包含你当前访问地址的白名单条目加强文案） | addressRuleDelete | POST /firewall/address-rule/delete |
| 设为默认区域（仅 firewalld） | 区域表操作列「设为默认区域」（当前默认区域行不显示） | NPopconfirm（目标区域未放行面板端口时加强文案） | zoneSetDefault | POST /firewall/zone/set-default |
| 调整网卡所属区域（仅 firewalld） | 网卡归属表操作列「调整所属区域」 | Modal：网卡（只读）/ 目标区域（下拉，必选） | zoneBindInterface | POST /firewall/zone/bind-interface |

所有确认类按钮（各 NPopconfirm 的触发按钮、「危险操作」弹窗的打开）只负责弹出确认，执行一律绑定在确认回调；表单弹窗的提交按钮为表单提交。

### 面板端口保护（三维度）

端口规则与服务规则按「是否命中面板端口」、名单条目按「地址范围是否包含你当前访问面板所用的地址，或服务端无法确定你的访问地址（取不到则一律二次确认，api D-16；2026-12-01 Gate 1 订正补入正文）」、区域切换按「目标区域是否放行面板端口」判定；服务端判定为权威，命中时弹出「危险操作：面板端口保护」确认，确认后原请求携带确认标记重提。列表中的「命中面板端口」「包含你当前的访问地址」「未放行 / 无法判定」标注只是预警线索。

### 既有行为变化

- 端口规则「添加规则」弹窗的处理方式下拉：firewalld 下新增「丢弃」「拒绝」两个选项（ufw 仍为四项）。
- 页头与端口规则工具条在 firewalld 下显示「规则所在区域：{默认区域}」；切换默认区域后，端口规则 / 服务规则 / 名单显示新默认区域的内容。
- 监听端口对照的放行判定在 firewalld 下同时计入服务规则。
- 切换默认区域或调整网卡所属区域成功后，端口规则 / 服务规则 / 名单 / 端口对照四份清单标记过期，切回时重拉。

### Action 与字典

- 新增 9 个 Action：serviceRuleList / serviceRuleCreate / serviceRuleDelete、addressRuleList / addressRuleCreate / addressRuleDelete、zoneList / zoneSetDefault / zoneBindInterface；管理员 Action 总数 5 → 14。
- 字典无新增枚举：动作列复用 firewall_rule_action；名单类型（白名单 / 黑名单）、地址族、区域目标、是否放行面板端口为展示常量或原值透传。

## 增量 v1.2（2026-12-21）：v0.8.1 B4 防火墙增强（admin 视角，原设计默认、待用户复核——用户 2026-12-21 已确认〔ADR-043，原条目文字保留〕）

> 依据 prd-firewall.md v1.2 与 api-firewall.md v1.2。本节是权威增量；第 1 / 2 / 3 / 4.7a~4.13 / 5.8~5.13 / 8 / 9 节已同步（标 v1.2）。

### 页签（按后端能力面渲染，表 4.7a）

| 后端 | 页签 |
|------|------|
| ufw | 端口规则 / 应用配置 / IP 黑白名单 / 出站规则 / 监听端口对照 |
| firewalld | 端口规则 / 服务规则 / IP 黑白名单 / 区域 / 端口转发 / 地址伪装 / ICMP 阻断 / 出站规则 / 地区封禁 / 监听端口对照 |

页签出现取自 backendStatus.capabilities（v1.2 新增六项：forward_port / masquerade / icmp_block / geo_block / outbound_rule / app_rule）；FW_013 对应页签不渲染；页头刷新重新判定。

### 新增入口（触发 → 弹窗 → Action → 接口）

| 入口 | 触发 | 弹窗 | Action | 接口 |
|------|------|------|--------|------|
| 添加端口转发 | 端口转发页签工具栏「添加端口转发」 | 5.8 Dialog（来源端口/协议/目标端口/目标地址）→ 服务端按序校验：FW_005 弹 5.3 或 FW_016 弹 5.13（确认后携 confirmDanger=true 重提） | forwardRuleCreate | POST /firewall/forward-rule/create |
| 删除端口转发 | 端口转发表操作列「删除」 | NPopconfirm（命中面板端口加加强文案）→ FW_005 / FW_016 权威兜底 | forwardRuleDelete | POST /firewall/forward-rule/delete |
| 地址伪装开关 | 地址伪装页签 NSwitch | 服务端返回 FW_016 → 5.13 高风险确认（写明开启/关闭；确认后携 confirmDanger=true 重提；changed:false 不要求确认） | masqueradeSet | POST /firewall/masquerade/set |
| 添加 ICMP 阻断 | ICMP 阻断页签工具栏 | 5.9 Dialog（ICMP 类型下拉） | icmpRuleCreate | POST /firewall/icmp-rule/create |
| 删除 ICMP 阻断 | ICMP 阻断表操作列 | NPopconfirm | icmpRuleDelete | POST /firewall/icmp-rule/delete |
| 添加出站规则 | 出站规则页签工具栏 | 5.10 Dialog（端口/协议/目标地址/动作） | outboundRuleCreate | POST /firewall/outbound-rule/create |
| 删除出站规则 | 出站规则表操作列 | NPopconfirm | outboundRuleDelete | POST /firewall/outbound-rule/delete |
| 添加地区封禁 | 地区封禁页签工具栏「添加地区封禁」 | 5.11 Modal（国家下拉）→ 服务端按序校验：FW_005 弹 5.3（命中当前来源国家）或 FW_016 弹 5.13（确认后携 confirmDanger=true 重提） | geoRuleCreate | POST /firewall/geo-rule/create |
| 删除地区封禁 | 地区封禁表操作列 | NPopconfirm → FW_005 / FW_016 兜底 | geoRuleDelete | POST /firewall/geo-rule/delete |
| 添加应用配置规则 | 应用配置页签工具栏 | 5.12 Dialog（应用配置下拉/来源/处理方式） | appRuleCreate | POST /firewall/app-rule/create |
| 删除应用配置规则 | 应用配置表操作列 | NPopconfirm（命中面板端口加加强文案） | appRuleDelete | POST /firewall/app-rule/delete |

### 高风险二次确认（FW_016，5.13）

端口转发新增/删除、地址伪装开启/关闭、地区封禁新增/删除共 5 组写操作一律经「高风险操作确认」Modal（服务端 FW_016 权威触发，前端不预弹、不自行决定是否弹）；统一为服务端权威顺序：首次提交不带 confirmDanger，命中面板端口保护先返回 FW_005（弹 5.3，确认后携 confirmDanger=true 重提），否则返回 FW_016（弹 5.13，确认后携 confirmDanger=true 重提）；同一 confirmDanger 同时满足两层、每次独立要求、不记忆；确认类按钮只负责弹确认、执行绑定在确认回调；被拒未发生变更不记审计、前端不刷新清单。

### 字典与错误

- 字典零新增枚举：动作列复用 firewall_rule_action；协议复用 firewall_rule_protocol；地址伪装状态、国家名称（availableCountries 下发）、ICMP 类型（availableTypes 下发）、应用配置名（availableApps 下发）为读时下发展示数据；新增配色行见第 3 节（enabled / 国家标签 / 空目标地址）。
- 错误处理追加（第 1 节口径）：FW_016 → 5.13 高风险确认 Modal；FW_017 → 地区封禁国家字段错误「请选择一个有效的国家/地区」；FW_018 → 5.11 弹窗内 NAlert error + 原因 +「重试」（不写后端）；FW_019 → 5.9 字段错误「请从列表中选择一个 ICMP 类型」；FW_020 → 5.12 字段错误「请从列表中选择一个应用配置」；FW_005（v1.2 扩展）→ 5.3（端口转发端口维度 / 地区封禁来源维度 data.countryCode / 应用配置端口维度）；FW_013 → 不渲染对应页签、info 提示适用后端。
- Action 总数 14→31（+17：6 读两角色 + 11 写 admin+CSRF）；全部 POST 19 个带 CSRF。
