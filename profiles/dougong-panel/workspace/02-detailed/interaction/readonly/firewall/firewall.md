# PageSpec · 防火墙（firewall） · 只读用户（readonly）

| 属性 | 值 |
|------|-----|
| 版本 | v1.2 |
| 状态 | 稳定（v1.2 增量口径原为**设计默认、待用户复核**〔v0.8.1 B4〕——**用户 2026-12-21 已确认**〔ADR-043，原条目文字保留〕） |
| 最后更新 | 2026-12-21（**Gate 1 订正，不升版本**：W-08 页面类型改 ufw 五 / firewalld 十页签、第 8 节检查 1 改 12 Action、检查 2 改 19/19（负空间 19）、检查 8 页签口径同步；设计默认确认——用户 2026-12-21 已确认（ADR-043，原条目文字保留）；9 节变更记录 +Gate 1 订正行）；2026-12-21（v1.2 v0.8.1 B4 防火墙增强增量轮（admin v1.2 同步；数据源升 api v1.2 / prd v1.2；设计默认待用户复核）：新增可看「端口转发规则列表」「地址伪装状态」「ICMP 阻断列表」「出站规则列表」「地区封禁列表」「应用配置规则列表」（6 读 Action，页签按能力面渲染）；负空间 +11（端口转发增删、地址伪装开关、ICMP 阻断增删、出站规则增删、地区封禁增删、应用配置规则增删）；Action 6→12、负空间 8→19、接口 14→31） |
| 用户类型 | readonly |
| 唯一数据源 | 02-detailed/api/api-firewall.md v1.2 |
| 公共页定义 | **以 admin 文档（../admin/firewall/firewall.md）为单一事实源**——页头状态 Card/引导态/页签〔按后端能力面渲染〕/表格列/错误处理/刷新纪律逐字复用；本文档仅声明子集差异与负空间（v1.2 终态：本模块存在 19 个写接口，readonly 为子集视角，对照 panel-core/service-mgmt 模式而非 monitoring 全等模式） |
| 边界依据 | ADR-018：全模块可查看 + 禁一切变更/终端/上传下载——防火墙规则添加/删除（v1.1 起另含服务规则增删、名单条目增删、区域切换；v1.2 起另含端口转发增删、地址伪装开关、ICMP 阻断增删、出站规则增删、地区封禁增删、应用配置规则增删）为变更类动作，readonly 界面无入口、越界请求被全局边界管控拒绝（api 3.3 权限矩阵 19 个 ✗ 项 + AUTH_008） |
| 组件体系 | Vue 3 + Naive UI（同 admin 文档） |

## 第 1 节 模块元信息

| 项 | 值 |
|----|-----|
| 模块编码 | firewall |
| 业务类型 | 工具类（同 admin 判定） |
| 页面类型 | hybrid ×1（防火墙页：页头状态 Card + 引导态 + 页签〔端口规则 / 服务规则 / IP 黑白名单 / 区域 / 监听端口对照 / 端口转发 / 地址伪装 / ICMP 阻断 / 出站规则 / 地区封禁 / 应用配置，按后端能力面渲染：**ufw 五页签**（端口规则 / 应用配置 / IP 黑白名单 / 出站规则 / 监听端口对照）、**firewalld 十页签**（端口规则 / 服务规则 / IP 黑白名单 / 区域 / 端口转发 / 地址伪装 / ICMP 阻断 / 出站规则 / 地区封禁 / 监听端口对照）〕，同 admin 4.7a） |
| 可见页面 | /firewall——与 admin 同路由（readonly 可进入查看十类清单/状态与对照全集 + 无后端引导视角，FL 2.2「全可看」） |
| 错误处理 | 与 admin 一致，另含 AUTH_008 全局边界拒绝提示「权限不足：只读角色禁止防火墙规则变更」（正常 UI 无入口不触发——api 3.3 readonly 写全 ✗ + 全局中间件拦截）；FW_013（后端不具备能力面）在 readonly 同口径——对应页签不渲染，正常 UI 不可达 |

## 第 2 节 Action 定义

| Action | 方法 | 路径 | 页面 | 说明 |
|--------|------|------|------|------|
| backendStatus | GET | /firewall/backend/status | firewall·页头状态 Card | 与 admin 一致（同刷新纪律；readonly 亦见引导态与 FW_010 横幅） |
| ruleList | GET | /firewall/rule/list | firewall·Tab 端口规则 | 与 admin 一致（同筛选参数） |
| portList | GET | /firewall/port/list | firewall·Tab 端口对照 | 与 admin 一致 |
| serviceRuleList（v1.1） | GET | /firewall/service-rule/list | firewall·Tab 服务规则（仅 firewalld 渲染） | 与 admin 一致（含可添加服务名候选字段的下发，但本角色无添加入口、不使用） |
| addressRuleList（v1.1） | GET | /firewall/address-rule/list | firewall·Tab IP 黑白名单 | 与 admin 一致（同名单类型筛选——筛选为查看能力） |
| zoneList（v1.1） | GET | /firewall/zone/list | firewall·Tab 区域（仅 firewalld 渲染） | 与 admin 一致（含区域表与网卡归属表的查看） |
| forwardRuleList（v1.2） | GET | /firewall/forward-rule/list | firewall·Tab 端口转发（仅 firewalld 渲染） | 与 admin 一致（含「命中面板端口」标注的只读呈现） |
| masqueradeStatus（v1.2） | GET | /firewall/masquerade/status | firewall·Tab 地址伪装（仅 firewalld 渲染） | 状态只读呈现（只读 NTag，无开关） |
| icmpRuleList（v1.2） | GET | /firewall/icmp-rule/list | firewall·Tab ICMP 阻断（仅 firewalld 渲染） | 与 admin 一致（含可用类型候选字段下发，本角色无添加入口） |
| outboundRuleList（v1.2） | GET | /firewall/outbound-rule/list | firewall·Tab 出站规则（ufw / firewalld 均渲染） | 与 admin 一致 |
| geoRuleList（v1.2） | GET | /firewall/geo-rule/list | firewall·Tab 地区封禁（仅 firewalld 渲染） | 与 admin 一致（含国家候选清单下发，本角色无添加入口） |
| appRuleList（v1.2） | GET | /firewall/app-rule/list | firewall·Tab 应用配置（仅 ufw 渲染） | 与 admin 一致（含应用配置候选清单下发，本角色无添加入口） |

**负空间声明**（api 3.3 权限矩阵 ✗ 项逐项对应）：

| admin Action（readonly 不注册） | api 权限矩阵 ✗ 项 | 负空间落法 |
|--------------------------------|------------------|-----------|
| ruleCreate | POST /firewall/rule/create = ✗ | 工具栏**「添加规则」按钮不渲染**（非禁用置灰——不渲染使无入口可探）；添加 Dialog/FW_005 危险确认 Modal 相应不可达 |
| ruleDelete | POST /firewall/rule/delete = ✗ | 操作列**整列不渲染**（fixed:right 列消失，其余列定义不变）；FW_005 两段式流程整体不存在 |
| serviceRuleCreate（v1.1） | POST /firewall/service-rule/create = ✗ | 服务规则页签工具栏**「添加服务规则」按钮不渲染**；添加服务规则 Dialog 不可达 |
| serviceRuleDelete（v1.1） | POST /firewall/service-rule/delete = ✗ | 服务规则表操作列**整列不渲染** |
| addressRuleCreate（v1.1） | POST /firewall/address-rule/create = ✗ | IP 黑白名单页签工具栏**「添加名单条目」按钮不渲染**；添加名单条目 Dialog 不可达 |
| addressRuleDelete（v1.1） | POST /firewall/address-rule/delete = ✗ | 名单表操作列**整列不渲染** |
| zoneSetDefault（v1.1） | POST /firewall/zone/set-default = ✗ | 区域表操作列**整列不渲染**（「设为默认区域」入口不存在） |
| zoneBindInterface（v1.1） | POST /firewall/zone/bind-interface = ✗ | 网卡归属表操作列**整列不渲染**（「调整所属区域」入口不存在）；调整网卡所属区域 Modal 不可达 |
| forwardRuleCreate / forwardRuleDelete（v1.2） | POST /firewall/forward-rule/create·delete = ✗ | 端口转发页签工具栏无「添加端口转发」按钮、表操作列整列不渲染（负空间 2 项）；5.8 Dialog 与 5.13 高风险确认不可达 |
| masqueradeSet（v1.2） | POST /firewall/masquerade/set = ✗ | 地址伪装页签开关不渲染（只读 NTag 呈现状态）；5.13 高风险确认不可达 |
| icmpRuleCreate / icmpRuleDelete（v1.2） | POST /firewall/icmp-rule/create·delete = ✗ | ICMP 阻断页签工具栏无「添加 ICMP 阻断」、表操作列整列不渲染（负空间 2 项）；5.9 Dialog 不可达 |
| outboundRuleCreate / outboundRuleDelete（v1.2） | POST /firewall/outbound-rule/create·delete = ✗ | 出站规则页签工具栏无「添加出站规则」、表操作列整列不渲染（负空间 2 项）；5.10 Dialog 不可达 |
| geoRuleCreate / geoRuleDelete（v1.2） | POST /firewall/geo-rule/create·delete = ✗ | 地区封禁页签工具栏无「添加地区封禁」、表操作列整列不渲染（负空间 2 项）；5.11 Modal 与 5.13 高风险确认不可达 |
| appRuleCreate / appRuleDelete（v1.2） | POST /firewall/app-rule/create·delete = ✗ | 应用配置页签工具栏无「添加应用配置规则」、表操作列整列不渲染（负空间 2 项）；5.12 Dialog 不可达 |

> 越界兜底：即使伪造请求，全局中间件 RoleRequired 拦截返回 AUTH_008（api 3.3「接口层不自建权限分支」）；本 PageSpec 层面以不渲染保证无入口。页头状态/筛选/刷新/Tab 懒加载/风险敞口高亮（4.4）等 readonly 全部保留（只读能力对齐 ADR-018「全可看」——规则标注 isPanelPort 与对照视图为查看内容，保留呈现）；**v1.1 新增三份清单的查看内容（含「命中面板端口」「包含你当前的访问地址」「未放行 / 无法判定」标注）对 readonly 同样保留**——标注是实况信息，处置线索为「联系管理员或经服务器本地操作」文案，不虚构 readonly 操作路径。

## 第 3 节 字典 Key 清单

与 admin 文档第 3 节完全一致（同一 enums.ts 常量源）：firewall_backend / firewall_rule_action / firewall_rule_protocol / listen_port_state（+panel_role 复用）；颜色方案同源（allow=green/deny=red/reject=orange/limit=blue；allowed_by_rule=green/no_allow_rule=orange；backend/active 同 admin）；**v1.1 新增的展示常量同源**（名单类型：白名单=green / 黑名单=red；区域是否放行面板端口：已放行=green / 未放行=red / 无法判定=orange；标注「命中面板端口」「包含你当前的访问地址」=orange）——无新增枚举。

## 第 4 节 列表页（/firewall，只读视角）

与 admin 文档第 4 节逐字一致，仅以下差异：

| 项 | admin | readonly |
|----|-------|----------|
| Tab 1 工具条（4.1） | 动作/协议筛选 + 添加规则 + 刷新 | **无「添加规则」按钮**（负空间，第 2 节）；筛选与刷新完全一致（筛选为查看能力，ADR-018 全可看） |
| 操作列（4.3） | 删除按钮 + 在途互斥 + FW_005/结果反馈 | **整列不渲染**（负空间）；表格列定义其余不变 |
| 页头（4.0） | 状态 Card + 刷新 | **完全一致**（含引导态与 FW_010 横幅——readonly 亦需知道「无后端/后端不可用」实况） |
| Tab 2 对照表（4.4） | 全量对照 + 风险敞口高亮 | **完全一致**（对照为查看能力；高亮提示仅呈现无处置入口，处置线索为「联系管理员或经服务器本地操作」文案，不虚构 readonly 操作路径） |
| Tab 服务规则（4.5，v1.1；仅 firewalld 渲染） | 清单 + 「添加服务规则」按钮 + 操作列（删除） | **清单完全一致可看**（含「命中面板端口 / 可能命中面板端口」标注）；工具栏无「添加服务规则」按钮，操作列整列不渲染（负空间） |
| Tab IP 黑白名单（4.6，v1.1） | 名单类型筛选 + 清单 + 「添加名单条目」按钮 + 操作列（删除） | **清单与筛选完全一致**（筛选为查看能力；含「包含你当前的访问地址」标注）；工具栏无「添加名单条目」按钮，操作列整列不渲染（负空间） |
| Tab 区域（4.7，v1.1；仅 firewalld 渲染） | 区域表 + 网卡归属表 + 两张表的操作列 | **两张表完全一致可看**（含「规则所在区域」说明与「已放行 / 未放行 / 无法判定」标注）；区域表「设为默认区域」、网卡归属表「调整所属区域」两列整列不渲染（负空间）；处置线索为「联系管理员或经服务器本地操作」文案 |
| Tab 端口转发（4.8，v1.2；仅 firewalld 渲染） | 清单 + 添加按钮 + 删除操作列 | **清单与列完全一致可看**（含「命中面板端口」标注）；工具栏无「添加端口转发」、操作列整列不渲染（负空间） |
| Tab 地址伪装（4.9，v1.2；仅 firewalld 渲染） | 状态 + 开关 | **状态只读呈现（NTag）完全一致**；不渲染开关（负空间） |
| Tab ICMP 阻断（4.10，v1.2；仅 firewalld 渲染） | 清单 + 添加按钮 + 删除操作列 | **清单完全一致可看**；工具栏无「添加 ICMP 阻断」、操作列整列不渲染（负空间） |
| Tab 出站规则（4.11，v1.2；ufw / firewalld 均渲染） | 清单 + 添加按钮 + 删除操作列 | **清单完全一致可看**；工具栏无「添加出站规则」、操作列整列不渲染（负空间） |
| Tab 地区封禁（4.12，v1.2；仅 firewalld 渲染） | 清单 + 添加按钮 + 删除操作列 | **清单完全一致可看**（含国家候选字段下发但本角色无入口）；工具栏无「添加地区封禁」、操作列整列不渲染（负空间） |
| Tab 应用配置（4.13，v1.2；仅 ufw 渲染） | 清单 + 添加按钮 + 删除操作列 | **清单与标注完全一致可看**；工具栏无「添加应用配置规则」、操作列整列不渲染（负空间） |

空态/加载态/骨架/引导态与 admin 一致。

## 第 5 节 表单页

无表单页（同 admin 第 5 节：添加规则 Dialog 为 admin 专属——readonly 无添加入口即无表单形态；筛选为查询条件非表单）。**v1.1**：添加服务规则 Dialog（admin 5.5）、添加名单条目 Dialog（admin 5.6）、调整网卡所属区域 Modal（admin 5.7）同为 admin 专属——readonly 无入口即不可达。

## 第 6 节 详情页

无详情页（同 admin 第 6 节：无 detail 接口；rawSpec 列内呈现对 readonly 同样可见——后端互认语义为查看内容；v1.1 起四类清单同理，全部字段在列表行内呈现）。

## 第 7 节 路由定义

| 路由 | meta | 与 admin 差异 |
|------|------|--------------|
| /firewall | `{requiresAuth:true}` | 同路由同页面组件（组件内部按角色渲染子集视图）；无独立 readonly 路由 |
| 框架菜单 | — | menuList 下发的防火墙菜单项对 admin/readonly 均可见（服务端按 ADR-018「全可看」下发） |

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | readonly Action 与 api 只读接口一致、无虚构接口 | ✅ 12 Action（backendStatus / ruleList / portList / serviceRuleList / addressRuleList / zoneList / forwardRuleList / masqueradeStatus / icmpRuleList / outboundRuleList / geoRuleList / appRuleList）= api 3.3 readonly ✓ 项全集 |
| 2 | 负空间检查：api 3.3 权限矩阵 ✗ 项逐项对应 | ✅ 19/19（v1.0 2 项 + v1.1 6 项 + v1.2 11 项：create → 工具栏无添加按钮；delete → 操作列整列不渲染；v1.1 六项与 v1.2 十一项同口径，第 2 节负空间表逐项列明） |
| 3 | 子集视角与 admin 公共定义单一事实源（无字段差异、无查询差异、对照视图全等） | ✅ 第 4 节引用声明 |
| 4 | S8 字典同源 enums.ts（四枚举取值逐字一致） | ✅ 第 3 节 |
| 5 | AUTH_008 边界拒绝文案与全局拦截器一致（正常 UI 不可达） | ✅ 第 1 节 |
| 6 | ADR-018 三禁落法：禁变更=添加/删除负空间；禁终端/禁上传下载=本模块无可作用对象 | ✅ 第 2 节 |
| 7 | 引导态对 readonly 同呈现（无后端≠无规则，无角色差异） | ✅ 第 4 节（api FW_009/I-01） |
| 8 | 页签按后端能力面渲染对两角色一致（v1.2 终态：ufw 五页签 / firewalld 十页签）；FW_013 对应页签不渲染，正常 UI 不可达 | ✅ 第 1 节（api D-19 / D-27） |
| 9 | v1.1：三份新清单的查看内容与 admin 逐字一致（含各类标注与「规则所在区域」说明），无字段差异、无查询差异；名单类型筛选为查看能力保留 | ✅ 第 4 节 |
| 10 | v1.1：ADR-018「禁变更」在新规则路径的落法——服务规则增删、名单条目增删、区域切换共 6 个入口均为负空间；FW_005 危险确认流程整体不存在（无写入口） | ✅ 第 2 节 / 第 5 节 |
| 11 | v1.1：字典无新增枚举，新增展示常量与 admin 同源 | ✅ 第 3 节 |
| 12 | v1.2：readonly Action 6→12、负空间 8→19（6 读两角色 + 11 写 admin 逐项对应）= 31 接口全集（12 + 19）；页签按能力面渲染对两角色一致（ufw 五 / firewalld 十）；六类新清单/状态只读内容与 admin 逐字一致；全部新增写入口（含高风险确认 5.13 与表单弹窗）对只读不可达；FW_016~020 正常 UI 不可达（FW_013 对应页签不渲染） | ✅ 第 2 / 4 节 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.2（Gate 1 订正，不升版本） | 2026-12-21 | content_changed | Gate 1 订正落实（05-reports/gate1-v081-B4-2026-12-20.md，用户裁定 2026-12-21）：**W-08**——页面类型改 ufw 五页签 / firewalld 十页签（与 admin 4.7a 一致）、第 8 节检查 1 改 12 Action（api 3.3 readonly ✓ 项全集）、检查 2 改 19/19（负空间 19 逐项对应）、检查 8 页签口径同步；**设计默认确认**——状态行 / 最后更新 / 变更记录同步为「用户 2026-12-21 已确认」（ADR-043）；Action / 字段零变更 |
| v1.2 | 2026-12-21 | action_added + content_changed | v0.8.1 B4 防火墙增强增量轮（admin v1.2 同步；数据源升 api v1.2 / prd v1.2；原设计默认待用户复核——用户 2026-12-21 已确认〔ADR-043〕）：①新增可看「端口转发规则列表」「地址伪装状态」「ICMP 阻断列表」「出站规则列表」「地区封禁列表」「应用配置规则列表」（6 读 Action，页签按能力面渲染）；②负空间 +11（端口转发增删 / 地址伪装开关 / ICMP 阻断增删 / 出站规则增删 / 地区封禁增删 / 应用配置规则增删）；③Action 6→12、负空间 8→19 = 31 接口全集；4 差异表 +6 行；第 8 节 +第 12 项 |
| v1.0 | 2026-11-14 | initial | 首次生成：只读视角为 admin 子集（3 Action、同页面、无添加按钮、操作列整列不渲染）；api 3.3 权限矩阵 2 个 ✗ 项逐项负空间对应；引导态/对照高亮同 admin 全等；公共页定义单一事实源 = admin 文档 |
| v1.1 | 2026-11-30 | 增量 | v0.7 迭代 C9 D4（PRD v1.1 / api v1.1 / D1 三文档 v1.1 级联）：新增可看「服务规则列表」「IP 黑白名单列表」「区域列表」（3 读 Action，页签按后端能力面渲染）；负空间 +6（服务规则添加 / 删除、名单条目添加 / 删除、设为默认区域、调整网卡所属区域）；三个表单弹窗为 admin 专属不可达；全局一致性自查 +4 |

> FX 清单执行方式同 admin 文档第 9 节注记（清单文件未随 payload 发布，按 9 节结构落实 + 第 8 节自查；全量留待 Gate 1）。

## 增量 v1.1（2026-11-30）：v0.7 迭代 C9 D4——服务规则、IP 黑白名单与区域（只读视角）

> 依据 d0-clarification-v0.7-iteration-2026-11-30.md §1.3 C9 与 api-firewall.md v1.1。本节是权威增量；第 1 / 2 / 3 / 4 / 5 / 6 / 8 / 9 节已同步。

- **新增可看（3 读 Action）**：
  - `serviceRuleList`（GET /firewall/service-rule/list）——「服务规则」页签的清单（仅 firewalld 渲染该页签）；
  - `addressRuleList`（GET /firewall/address-rule/list）——「IP 黑白名单」页签的清单与名单类型筛选（ufw / firewalld 均渲染）；
  - `zoneList`（GET /firewall/zone/list）——「区域」页签的区域表与网卡归属表（仅 firewalld 渲染该页签）。
- **负空间（+6）**：服务规则页签工具栏无「添加服务规则」按钮、服务规则表无操作列；IP 黑白名单页签工具栏无「添加名单条目」按钮、名单表无操作列；区域表无「设为默认区域」、网卡归属表无「调整所属区域」（两列整列不渲染）。三个表单弹窗与「危险操作」确认对本角色不可达。
- **页签**：是否出现取自页头状态接口的能力字段——ufw 下只读用户看到 端口规则 / IP 黑白名单 / 监听端口对照 三页签；firewalld 下看到五页签。
- **查看内容**：三份新清单的全部字段与标注（命中面板端口 / 包含你当前的访问地址 / 已放行·未放行·无法判定）与 admin 逐字一致；页面不出现任何针对只读用户的占位按钮或禁用入口。

## 增量 v1.2（2026-12-21）：v0.8.1 B4 防火墙增强（只读视角，原设计默认、待用户复核——用户 2026-12-21 已确认〔ADR-043，原条目文字保留〕）

> 依据 prd-firewall.md v1.2 与 api-firewall.md v1.2，admin PageSpec v1.2 同步。本节是权威增量；第 1 / 2 / 4 / 8 / 9 节已同步（标 v1.2）。

- **新增可看（6 读 Action）**：forwardRuleList（端口转发规则清单，仅 firewalld）、masqueradeStatus（地址伪装状态，仅 firewalld）、icmpRuleList（ICMP 阻断清单，仅 firewalld）、outboundRuleList（出站规则清单，ufw / firewalld）、geoRuleList（地区封禁清单，仅 firewalld）、appRuleList（应用配置规则清单，仅 ufw）——全部内容与标注（命中面板端口 / 警告约束）与 admin 逐字一致；只读角色可在 firewalld 下看到十页签、ufw 下五页签（表 4.7a）。
- **负空间（+11）**：端口转发添加/删除、地址伪装开关、ICMP 阻断添加/删除、出站规则添加/删除、地区封禁添加/删除、应用配置规则添加/删除——上述入口按钮与操作列整列不渲染；5.8~5.13 弹窗与高风险确认不可达；地址伪装仅以只读 NTag 呈现状态。
- **说明**：地区封禁列表的「添加」需要联网获取国家地址段、属管理员主动操作；只读用户仅查看已封禁国家清单与国家候选（表单候选随列表下发但不渲染入口）。
