# Gate 1 报告 — v0.7 迭代 · docker-mgmt（C7 容器内终端）+ firewall（C9 富规则/名单/区域）

- **日期**：2026-11-30（复核执行跨 11-30 夜 ~ 12-01 凌晨）
- **增量**：v0.7.0 跨模块迭代 · 设计批5（重型服务类）。依据 `00-architecture/d0-clarification-v0.7-iteration-2026-11-30.md` §1.3 C7/C9、§3 主会话裁定、§4 跨模块约束、§8.1 用户接受的默认值、§8.4 收尾订正；设计者自述见 `E:\Temp\dg-v07\design-batch5-report.md`
- **复核人**：Gate 1 只读子代理（R8）。范围＝docker-mgmt + firewall 各 7 份文档、两模块在聚合文档/INDEX 的对应段、枚举池 container_exec·target_gone、domain-model firewall 三投影实体，以及分派的 5 项跨模块契约（本侧）。对侧文档只读相关章节，未改任何文件；脚本落 `E:\Temp\dg-v07\gate1\dkfw_*.py`（6 个，均只读）
- **文档基线**（脚本实测，版本头 = 更新记录最新版本 14/14）：
  - docker-mgmt：BA v1.3 / AA v1.3 / FL v1.3 / PRD v1.3 / API v1.3 / PageSpec admin v1.3 / readonly v1.3
  - firewall：BA v1.1 / AA v1.1 / FL v1.1 / PRD v1.1 / API v1.1 / PageSpec admin v1.1 / readonly v1.1
  - 对侧：api-terminal.md **v1.5**、api-panel-core.md **v3.2**、prd-terminal.md v1.4、domain-model.md v1.30、function-list.md v2.11、business-arch.md v2.10、枚举池 65 标识

## 1. 机械核验（实跑，脚本名见方法列）

| # | 检查 | 方法 | 结果 |
|---|------|------|------|
| M1 | 版本头 / 最后更新 / 跨文档指针 | `dkfw_mech.py` + `dkfw_ptrs.py` | 14/14 版本头 = 更新记录最新版本；「最后更新」均有内容说明（121~1471 字）；**过时指针 5 处**（docker 四文档指 api-terminal v1.3〔现 v1.5〕、prd-docker 指 prd-terminal v1.0〔现 v1.4〕、docker api/PageSpec 指 api-panel-core v3.0〔现 v3.2〕）→ W-04 |
| M2 | 接口表 / 3.3 矩阵 / 5.1 清单 / PageSpec Action 四处端点集合 | `dkfw_endpoints.py`（合并书写与 `{a,b}` 展开后比对） | **docker 37 = 37 = 37 = 37**（12 GET + 22 POST + 3 WS；admin+readonly 13＝11 GET+2 WS，admin 24＝22 POST+预检 GET+终端 WS；37＝v1.0 24+v1.1 4+v1.2 7+v1.3 2）；**firewall 14 = 14 = 14 = 14**（6 GET + 8 POST）；方法与权限四处零不一致；三段式 51/51 |
| M3 | 枚举引用 ↔ 枚举池 | `dkfw_enum_codes.py` | 池 65 标识、重复 0、同标识异值 0；docker api 3.4 的 6 标识（+audit_action/audit_result）逐值一致，增补值 `container_exec`/`target_gone` **已入池**；firewall api 5 标识逐值一致、本批零新增取值（`firewall_rule_action` 仅备注修订）；非池标识（hit/listType/family/target/cause/frame reason）均有「业务常量非枚举池条目」声明 |
| M4 | 占位与过时状态词（仅扫本迭代新增行） | `dkfw_mech.py`（git diff -U0 新增行 × 关键词） | 13 命中：12 处为更新记录/增量节内「跨模块待同步——同日已登记」式带后续说明的历史行（可接受）；**1 处正文状态词过时**——api-docker-mgmt 增量 v1.3 F.6「待 terminal 文档同步——本批次不修改该文档」所列三项已由 api-terminal v1.4 同步 → W-04 |
| M5 | 形态（CR / 围栏 / 表格列数 / 编号连续） | `dkfw_mech.py` | 14 文档 CR=0、BOM=0；代码围栏成对（docker api 8、firewall api 4、PageSpec 0）；表格列数不一致 **0**（docker api 41 表 / firewall api 34 表 / docker admin 33 表 / firewall admin 33 表 / FL 合计 73 表）；编号标题连续（api 1.1~6.3、PageSpec 第 1~9 节含 2a/2b/2c；docker admin 5.3 以粗体行并入 5.1 为 v1.0 既有形态） |
| S7 | Action ↔ 接口双向 + readonly 负空间 | `dkfw_endpoints.py` | docker：admin 37↔37 双向无遗漏无虚构（§2 24 + §2a 4 + §2b 7 + §2c 2），readonly 可达 13 = 矩阵 readonly✓ 全集、负空间 24 = admin 专属全集；firewall：admin 14↔14，readonly 可达 6 + 负空间 8；无需「进程内/无界面入口」声明的遗漏端点（进程内契约不占端点，5.1 已标注出站调用） |
| S8 | PageSpec 第 3 节字典 Key ↔ 池 | `dkfw_enum_codes.py` | docker admin 6 Key、firewall admin 5 Key 取值逐值一致；两份 readonly 第 3 节为「与 admin 一致 + 同源 enums.ts」引用式，节内标识与池一致（颜色方案同源） |
| — | 错误码 | `dkfw_enum_codes.py` | DK_033/034、FW_011~015 均在 3.4 表定义且四列齐备（码/标识/HTTP 语义/说明）；号段接力无跳号（DK_032→033、FW_010→011）；**跨模块撞码 0**（DK_033/034 仅现于 api-docker-mgmt，FW_011~015 仅现于 api-firewall）；复用码在提供方有定义（TERM_001 `data={limit:5,current}`、TERM_006 见 api-terminal 3.4；RATE_LIMITED HTTP 429+Retry-After+`data={retryAfterSeconds,scope}` 见 api-panel-core 3.4）；`backend/internal/errcode` 均未落码（符合设计阶段不改代码） |
| — | 迁移号 | `dkfw_enum_codes.py` | docker 零迁移（api 5.3/增量 G）；firewall **024 未使用**（api 5.3 四条理由 + 增量 G，与 D0 §4 终表一致）；`backend/internal/store/migrations` 实存 20 文件、最高 `020_account_auth_webauthn_flags.sql`、**无 021~026** → 无撞号 |
| — | 子模块编码唯一性 | `dkfw_enum_codes.py`（全工作区 application-arch 扫描） | S-63-01/02 在 AA docker + FL docker 同现；S-64-01~03 / S-65-01~03 / S-66-01~03 在 AA firewall + FL firewall 同现；模块号 S-63 仅 docker-mgmt（terminal 侧为消费引用）、S-64~S-66 仅 firewall；S-67~S-69 属 site-mgmt、S-70 属 panel-core/account-auth，S-71~S-81 未用 → 与 D0 §3/§4 号段一致、无重号 |
| — | 契约代码块字节级比对 | `dkfw_contract.py` | docker §4.4.5 契约段（L580~596，17 行 **1241 B**，sha256 `3d438faf4fbcf183`）与 terminal §4.1.4 整块（L243~259，17 行 **1241 B**，同 sha256）**逐字节一致（含首行注释）**；docker 整块（L552~597）另含 dockerx/ExecHandle/ExecPty 定义，为消费方单侧内容，terminal 未复制 → 正确 |
| — | 计数独立复核（不沿用设计报告数字） | `dkfw_counts.py` | FL docker admin 菜单行 **29**（17+4+7+1）、readonly 表行 **14**；FL firewall admin **14**、readonly **6**；AA docker 子模块标题 **30** = BA L4 30；AA firewall **16** = BA L4 16；BA docker L3 = 9、firewall L3 = 6（与聚合 business-arch.md v2.10「7→9」「3→6」一致）→ INDEX 与 AA 头部计数过时（W-05/W-08） |
| — | FX 清单替代做法（任务书 §2.7） | 人工逐行抽查 PageSpec 第 8 节涉及本迭代新增内容的行 | docker admin 行 15~25（11 行）、docker readonly 行 9~12、firewall admin 行 14~22（9 行）、firewall readonly 行 8~11 —— 逐行回到被引节确认，**声明均属实**（如 docker 行 22→5.9 末段访问频次分流在位、行 25→第 3 节 5 Key 逐值一致；firewall 行 17→5.3 pendingDanger 八类在位、行 21→4.5/4.7 null 从严呈现在位）；唯 v1.0 基线行未随本轮订正 → W-07 |
| — | 入口可达性（D0 §4） | 人工走查「触发→弹窗→Action→端点」 | docker：容器 Tab 操作列「终端」（仅 admin∧running）→ 5.9 NModal → containerTerminalCheck → containerTerminalConnect，四环齐备，按钮明示「只负责打开窗口、不绑定任何执行动作」；firewall 六个新入口（4.5 添加服务规则→5.5→serviceRuleCreate；4.5 操作列删除→Popconfirm→serviceRuleDelete；4.6 添加名单条目→5.6→addressRuleCreate；4.6 删除→Popconfirm→addressRuleDelete；4.7 表A 设为默认区域→Popconfirm→zoneSetDefault；4.7 表B 调整所属区域→5.7 Modal→zoneBindInterface）四环齐备；**确认类按钮均只弹确认、执行绑在确认回调**（firewall 增量节 L446 明示、docker 4.2/5.9 明示）；一次点击一个写请求（FW_005 为「首次提交被拒→确认后重提交」）；共用组件带区分（FW_005 Modal 以 `data.hit` + pendingDanger 八类区分；容器终端窗口同页仅一个） |

## 2. G1-01~G1-11 逐项结论

- **G1-01 架构↔模块设计一致**：**PASS（带 WARN）**。docker：BA 9 L3/30 L4 ↔ AA 9 模块/30 子模块标题（脚本实测）↔ FL admin 29 菜单行（28 交互子模块，S-62-03 拆两行；S-45-01/S-63-01 机制型经附录A 映射）↔ api 37 端点；S-63-01 机制型、S-63-02 交互型划分与 terminal S-45-01 先例一致。firewall：BA 6 L3/16 L4 ↔ AA 6 模块/16 子模块 ↔ FL admin 14 行 + 2 机制型（S-42-01/S-44-03）↔ api 14 端点。扣分项＝AA docker 头部 L3/模块计数过时（W-05）。
- **G1-02 PRD 覆盖需求点与两角色**：**PASS**。docker：FR-25（探测，机制型）/FR-26（会话）覆盖 C7 四项用户口径 + 暂停/重启/删除归因；第三部分两角色（admin 可开终端、readonly 不可达且越界被拒）；OUT-2 翻转为 IN 并登记翻转后仍不做六项（非运行态/装替换 shell/切换用户/任意命令接口/内容留存回放/多标签与上传下载）。firewall：FR-08~16 覆盖 C9 三类新对象 + FR-04/05/07 修订；OUT-1 部分翻转、OUT-2 翻转、新增 OUT-10~12（ufw app profile / 端口转发·伪装·ICMP / 面板内 reload）；两角色（三类清单同等可看、增删切换 admin 专属）。
- **G1-03 API 完整**：**PASS（带 WARN）**。docker 4.4.1（预检 7 字段、ready 增补 3 字段、limits 5 字段逐项含取值与来源）+ 4.4.4（两端点请求/校验顺序/响应/帧交互/断开/幂等）+ 增量 B/C；firewall 4.2~4.4（三对象字段表 + 不变量 I-09~I-21 + 三组接口详情）+ 增量 A/B/C/D（含既有 4 接口的 additive 变更如实列出）；变更类型标注基本如实（例外 I-02）；CSRF 口径齐（POST ✓、GET/WS 豁免有据）。扣分项＝FW_004 说明列残留（W-01）、握手状态码未点名 TERM_001/006（I-04）。
- **G1-04 交互覆盖页面类型**：**PASS**。docker 新增容器终端窗口（Modal + xterm 局部 code 登记、状态条/断开反馈/暂停被动表现/预检失败分流/数据来源判定表）；firewall 新增 3 页签（按 capabilities 渲染）、2 Dialog、1 Modal、区域双表，FW_005 扩为三维度共用 Modal。
- **G1-05 api 字段 ↔ PageSpec 字段逐字对齐**：**PASS**。逐字段核对：docker terminal-check 响应 7 字段 ↔ 5.9 标题/状态条（name/shell/runUser/sessionId/concurrent.current/limits）；ready 帧 `limits` 5 字段与 `target{kind,id,name,shell}` ↔ 5.9 与第 3 节；closed `reason` 七值 ↔ 5.9 文案表七行（含 target_gone 三细分）；firewall service-rule/list（ruleKey/service/source/action/rawSpec/isPanelPort + availableServices）↔ 4.5 列 + 5.5 下拉数据源；address-rule/list（address/family/action/listType/rawSpec/isClientSource）↔ 4.6 列；zone/list（defaultZone/items 10 字段/interfaces[{name,zone}]/backend）↔ 4.7 双表；FW_005 `data{hit,panelPort,rulePort,action,hint,address?,zone?,service?,interface?,clientIp?}` ↔ 5.3 三维度命中详情；create 请求字段 ↔ 5.5/5.6 表单（PageSpec 明示提交 `{address, action, confirmDanger?}`，listType 为 UI 派生不入请求，与 api 一致）。
- **G1-06 状态/取值定义完整**：**PASS**。docker：托管会话生命周期（活跃→断开）+ 7 断开原因 + 触发条件 + D-22 三步归因顺序 + ClassifyEnd cause 六取值（container_not_found/container_not_running/container_restarted/started_at_unavailable→target_gone；shell_exit→self_close；daemon_unavailable→network_error）+「暂停不是断开情形」+ shell 探测结论（bash/sh、每次重探、不缓存）；firewall：派生值三态定义完整（isPanelPort true/false/null、allowsPanelPort true/false/null、isClientSource true/false，null/不可得一律从严）+ capabilities/listType/family/target 取值与来源 + FW_005 三维度触发条件 + changed:false 幂等语义。
- **G1-07 枚举统一无冲突**：**PASS**（见 M3）。两模块均无新增枚举标识；docker 消费的 terminal 两枚举增补值已入池且池行备注与 D-22 归因口径一致（含「暂停不触发本值」「经启动时间比对归入 target_gone」）。
- **G1-08 路径规范**：**PASS**。51/51 三段式；多词资源/动作连字符（service-rule/address-rule/set-default/bind-interface/terminal-check/terminal-connect）；3.1 资源集与计数已随本轮订正（docker「12 GET + 22 POST + 3 WS」与脚本一致）。
- **G1-09 changelog**：**PASS**。14/14 版本头与更新记录最新版本一致、变更类型与目标节号齐备；同日多次「收尾（不升版本）」均如实记录（docker api 五次收尾、docker PageSpec 五次、readonly 三次、firewall api 二次），符合「改动须同步版本头与更新记录」的 D0 §4 要求。
- **G1-10 INDEX 状态**：**PASS（带 WARN）**。firewall 块 requirement/api/interaction 与文档逐项一致（七文档 v1.1、5→14 接口、FW_011~015、迁移 024 未使用、名单默认白名单、页签 2→5、Action 5→14、readonly 3→6、来源地址口径引用 D-P25、L3 3→6/L4 7→16）；docker 块主体一致（七文档 v1.3、35→37、DK_033/034、RATE_LIMITED 引用登记、D-22 归因含重启区分、暂停不断开、v1.2 回填、3.3/5.1 补齐 26→37、L3 7→9/L4 28→30）；扣分项＝菜单行计数与 v1.2 端点计数过时（W-08）。backend/frontend 行均为「v0.7 增量设计已定稿，待代码阶段落码」，状态 partial 如实。
- **G1-11 跨阶段模型一致**：**PASS（带 INFO）**。firewall 三投影实体在 domain-model v1.30 第一部分判定节 + 第三部分对象清单（311~313 行）逐字段对位 api 4.2.1/4.3.1/4.4.1（含派生字段 null 语义、能力面 FW_013、迁移 024 留空、来源地址口径引用 D-P25）；docker 零新领域对象 + terminal_session 托管会话变体在 domain-model L169/L160/L449/L460 与 api 1.4/4.4.2 一致；PageSpec Action ↔ api 接口双向一致（见 S7）。扣分项＝api docker 1.4 领域对象总览未回填 v1.1~v1.3 端点、无「面板应用」行（W-06）；domain-model 第三部分无 panel_app 行（I-07，v1.29 残留）。

## 3. 裁决符合性（D0 §3/§4/§8 与本组相关条目）

| 裁决 | 落点（文件 · 节） | 结论 |
|------|------------------|------|
| C7 仅运行中容器 | api D-21/I-10/4.4.4；BA 附录B.2 终端行；FL 口径-5；PRD FR-25/26；admin PageSpec 4.2；readonly 2c | 一致 |
| C7 自动探测 sh/bash（bash 优先、每次重探、不缓存） | api D-19 + 3.4 常量表（候选顺序/探测命令/10s 上限）；BA 2.2.3.1；AA S-63-01；FL 2.1.2.8；PRD FR-25 | 一致 |
| C7 仅管理员 | api 3.3 两行 + D-21；AA 2.2.8 用户类型；PRD 第三部分；admin 4.2/5.9/§7；readonly 2c/§8 行 6 | 一致 |
| C7 沿用终端模块空闲/硬时限/并发上限 5 **合并计数** | api D-18/I-12 + 3.4「会话限额」常量；api-terminal D-12①/I-05/I-09/4.1.4；PRD FR-26 + 规则表 ADR-023 行；FL 口径-5；PageSpec 5.9 状态条 | 一致（批5 待裁决 1 已按合并计数落定） |
| 同页只开一个终端窗口（§8.1） | admin PageSpec 5.9 形态依据「同一页面同一时间最多一个容器终端窗口（打开新的即关闭旧的）」 | 一致（UI 层口径，API 无需落点） |
| terminal-check 预检 + terminal-connect 通道分设 | api D-20/4.4.4/增量 A；PageSpec 2c/5.9 入口链路 | 一致 |
| DK_033 / DK_034 | api 3.4 + 增量 C；PageSpec §1/5.9 预检失败分流 | 一致 |
| §3 裁定：以 terminal PtyHandle 形态为准、docker 侧 ExecPty 适配 | api 4.4.5（ExecPty 五方法 + ExitStatus + Kill/Wait 语义表）；api-terminal 4.1.4「被调用方约定」七条 + 4.1.5 PtyHandle | 一致（逐条核对见 §5.1） |
| §8.4 D-22 断开归因（停止/重启/删除→target_gone；StartedAt vs 会话建立时间；相等或取不到从严；暂停不断通道；ClassifyEnd 域外按 network_error 兜底并记日志；清理路径不调用 ClassifyEnd） | api D-22/3.4「断开归因」常量/4.4.4 断开段/4.4.5 归因输入；api-terminal 4.1.2 表 target_gone 行 + 4.1.4「归因框架与承载方义务」1~4；PRD FR-26 + N2；BA 2.2.3.2 + 附录B.2 补充口径；AA 2.2.8.2；FL 口径-5；PageSpec 5.9 | 一致（三方口径逐条对齐，无残留旧口径「仍在运行→self_close」于正文） |
| target_gone 不细分取值、细分文案在 PageSpec 5.9 | api D-22/增量 F.8；PageSpec 5.9 文案表 + 三细分判定说明（按重拉清单实况：不在清单→已删除、非 running→已停止、running→已重启） | 一致 |
| C9 S-64/S-65/S-66 三子模块 | AA 2.1.4~2.1.6 + 树；FL 2.1.1.4~6/2.2.1.3~5 + 两树；api 4.2~4.4 | 一致（编码唯一，见 M 表） |
| C9 zone 查看与切换、富规则增删（端口/服务/来源）、ufw 侧 IP 黑白名单 | api D-11~D-15 + 4.2~4.4 + 增量 A；BA 2.3.2~2.3.4；PRD FR-08~16；PageSpec 4.5~4.7 | 一致 |
| deny→drop、reject→reject、limit 不支持（§8.1；批5 待裁决 3） | api D-13 + 3.4「富规则动词映射」常量 + I-04；BA 2.3.1.1；FL 口径-2；枚举池 firewall_rule_action 备注 | 一致（但 FW_004 说明列与 PRD N2 残留旧口径 → W-01） |
| 区域切换从严判定（§8.1；批5 待裁决 4） | api D-17/I-19（运行态 + 永久配置双层评估、任一 false 或 null 即涉险）；PRD FR-07③；FL 口径-8；PageSpec 4.7/5.3 zone_switch | 一致 |
| 来源地址取不到时一律二次确认（§8.1；批5 待裁决 2） | api D-16②/3.2 依赖行/I-15/4.3.4 两接口/增量 F；PRD 待对齐-13（D3 已定）+ 第九部分「请求上下文」行 + N2「请求来源地址不可得」行；domain-model L312；PageSpec **仅头部「最后更新」行** | **部分落地** → W-02（判定条件口径）+ W-03（PageSpec 正文落点） |
| 名单默认白名单（§8.1；批5 待裁决 5） | PageSpec 5.6「名单类型 NRadioGroup（默认白名单）」+ 处理方式联动；INDEX requirement 行 | 一致（api 无 listType 请求字段、由 action 派生，两侧一致） |
| 迁移 024 留空不复用（§4 终表；批5 待裁决 7） | api-firewall 5.3（四条理由）+ 增量 G；domain-model v1.30/L311；migrations 目录无 024 | 一致 |
| 子模块编码批5 = S-63~S-66（§4） | AA docker S-63；AA firewall S-64~S-66；全工作区无重号 | 一致 |
| 错误码按模块号段接力、跨模块公共码由批2 定义（§4） | DK_033/034 接 DK_032；FW_011~015 接 FW_010；RATE_LIMITED 以引用方式登记（api-docker 3.4 + 增量 C） | 一致 |
| 访问频次 600/分全局、超限 429 + Retry-After（§8.1，D-P24） | api-docker 3.1 中间件链/3.4 RATE_LIMITED 行 + 「握手访问频次」常量/4.4.4/5.1；PageSpec 5.9 末段；api-terminal 3.1「访问频次」行 | 一致（预检与握手各计一次、WS 仅握手计一次） |
| 可信代理默认信任本机回环、其余配置文件登记（Q11/§8.1，D-P25） | api-firewall D-16②/3.2；PRD 第九部分 + 待对齐-13 | 一致 |
| 面板端口保护在新规则路径保持（C9 硬约束） | api D-16/I-11/I-15/I-19 三维度；BA 2.3.1.3 v1.1 段；AA S-44-03；PRD FR-07 v1.1；FL 口径-8；PageSpec 5.3 | 一致（无绕过路径） |
| 面向用户文案自然语言、不出现内部术语（§4） | docker 5.9 新文案、firewall 4.5~5.7/5.3 新文案抽查 | 一致（无 emoji/感叹号堆叠/「纳管·凭据·落点·回显·幂等」；「并发上限」沿 terminal PageSpec §1 既有文案先例；firewall 4.3 既有感叹号文案批5 已登记归代码阶段） |
| Compose 消费关系「已下线」两侧一致 | docker：api 1.5「无其他业务模块依赖本模块」/5.1「无对外 OHS 服务契约」/AA 附录B「对外提供：无」/D-15 + AA 2.2.6.4「本通道不注入 dougong.app」；app-mgmt：AA 2.2.2.4「v2.0 起已下线」 | 一致（残留旧表述见 W-06） |

## 4. 发现清单

### WARN（不阻断实现，建议本轮或代码阶段前择机修）

- **W-01｜api-firewall.md 3.4 FW_004 说明列 + prd-firewall.md N2 表残留「firewalld 不支持 deny/reject」旧口径**
  证据：`api-firewall.md:137`「FW_004 …（firewalld×deny/reject/limit，I-04/D-01）」；`prd-firewall.md:206`「动作面按当前后端约束（**firewalld 提交 deny 类直接拒绝**）」。与同文档 `api-firewall.md:29`（D-01 v1.1 修订：firewalld→[allow, deny, reject]，limit 不支持）、`:41`（D-13 动作映射）、`:233`（I-04）、`:557`（6.1「FW_004 对 firewalld 收窄至 limit」）、`prd-firewall.md:90`（FR-05 v1.1 修订）及 D0 §8.1「deny→drop、reject→reject」直接冲突；同节表头 `api-firewall.md:129`「FW_ 前缀为本模块新增 10 个」亦未随 FW_011~015 更新为 15。
  判级理由：权威决策行（D-01/D-13/I-04/FL 口径-2/枚举池备注）多处明确且互相一致，实现者按 supportedActions 权威面落码不会做错，故不判 FAIL；但两处残留指向相反方向，属「过时状态词」且与用户裁决字面相反，应在代码阶段前修。
  建议修法：FW_004 说明改为「动作不在当前后端支持面（**firewalld×limit**；none 后端全部动作，I-04/D-01/D-13）」；prd N2 该行改为「动作面按当前后端约束（firewalld 提交 limit 直接拒绝；deny/reject 经富规则支持）」；表头「新增 10 个」→「15 个（v1.0 10 + v1.1 5）」。
- **W-02｜firewall「来源地址取不到」的判定条件写作「解析为空串」，在 D-P25 口径下几乎不可达（需主会话裁定）**
  证据：`api-firewall.md:44`（D-16②「取不到〔解析为空串〕→ 从严视为命中，一律二次确认」）、`:99`（3.2「解析不可得（空串）时从严视为命中」）、`:378`（I-15「或来源不可得」）；对侧 `api-panel-core.md:53`（D-P25②：对端在可信代理列表内 → 解析 XFF，**「XFF 缺失或全部非法 → 取对端地址」**；①对端不在列表 → 直接取对端地址）。即 gin `c.ClientIP()` 在这两类情形都返回非空地址，「空串」分支实际不可达。
  两种判法：①按字面（WARN）——D0 §8.1 的裁决文字已在 API 四处落地，且「未登记远端代理/CDN 回源时来源为代理地址」已由 `api-firewall.md:99` 登记为已知局限并给出处置线索（设置页核对 detail.rateLimit.clientIp），实现不会含糊；②按裁决原意（FAIL）——批5 待裁决 2 的原话是「面板经 nginx 反向代理时依赖转发头取真实来源；**取不到则从严处理**」，而「同机 nginx 未透传 X-Forwarded-For」正是取不到访客地址的主场景，此时 ClientIP=127.0.0.1 非空 → 不触发从严 → 管理员拉黑自己公网地址时得不到二次确认，保护在该场景失效。
  建议修法（供裁定）：把「来源不可得」定义为「解析结果为空串 **或** 对端属可信代理列表且 X-Forwarded-For 缺失/全部非法（D-P25② 的回退分支）」；该判定需要 panel-core 侧多给一个信号（如解析结果附 `viaTrustedProxyFallback bool`，或 firewall 侧自行比对 `c.RemoteIP()` ∈ trusted_proxies ∧ XFF 为空），属提供方契约微调 → 归主会话与批2 复核者确认。
- **W-03｜「来源地址取不到时一律二次确认」在 firewall admin PageSpec 只落在文档头，正文触发条件与文案未覆盖**
  证据：`admin/firewall/firewall.md:7`（头部「取不到则一律二次确认（提示文案与 Action 无变化）」）；但 `:305`（5.3 client_source 行触发条件「…且条目地址范围包含你当前访问面板所用的地址」）、`:355`（5.6 结果反馈「添加黑名单且地址范围包含你当前的访问地址」）、`:450`（增量节「名单条目按『地址范围是否包含你当前访问面板所用的地址』判定」）均未写「无法识别你的访问地址时同样要求确认」；且该维度警示文案（`:305`）在 clientIp 为空时按 `:312`「空值不显示」只剩「这条名单规则的地址范围包含你当前访问面板所用的地址」，与实况不符。
  建议修法：5.3 client_source 行触发条件补「或服务端无法确定你的访问地址」，并在命中详情/文案下加一句「`clientIp` 为空时文案改为『无法确定你当前的访问地址，这条名单规则可能把你挡在面板之外』」。
- **W-04｜docker 侧对 api-terminal.md / prd-terminal.md / api-panel-core.md 的版本指针与「待同步」状态词过时**
  证据：`api-docker-mgmt.md:8`（输入「api-terminal.md v1.1 → **v1.3**」，现 v1.5）、`:829`（增量 F.6「句柄形态（二次收尾新增，**待 terminal 文档同步**——本批次不修改该文档）：…api-terminal.md v1.3 中以下三处须由 terminal 文档同步：①§4.1.4 形态对齐提醒…②§3.2 依赖表…③代码块首行注释」——三项已由 api-terminal **v1.4** 同步，见 `api-terminal.md:86`「经服务层 ExecPty 适配后满足」、`:263`「原『Kill→Close、Wait→Close 后返回 nil』过渡建议作废」、`:243` 首行注释「已登记」）；`prd-docker-mgmt.md:8`（「prd-terminal.md v1.0 与 api-terminal.md v1.1 → v1.3」，现 v1.4/v1.5）；`api-docker-mgmt.md:8` 与 `admin/docker-mgmt/docker-mgmt.md:7`（api-panel-core.md v3.0，现 v3.2——D-P24 未变，但 D-P25 的可信代理键已在 v3.2 迁出 ratelimit 命名空间）。
  建议修法：输入行指针升到 api-terminal v1.5 / prd-terminal v1.4 / api-panel-core v3.2；F.6 标题改为「句柄形态（已由 api-terminal.md v1.4 同步，三项均已落地）」并逐项标注 ✅。
- **W-05｜application-arch-docker-mgmt.md 头部 L3/模块计数未随 v1.3 更新**
  证据：`:13`「8 个 L3 关键业务（v1.0 为 7 个；v1.2 新增面板应用）」、`:18`「支撑业务域：其余 **7** 个 L3 归入此层」（列举含面板应用与容器内终端＝8）、`:51`「组织 **8** 个功能模块（v1.0 为 7 个；v1.2 新增面板应用 S-62；**v1.3 新增容器内终端 S-63**）」（7+1+1=9，自相矛盾）。实数：BA L3 = 9、AA 功能模块 = 9、支撑域 L3 = 8（脚本 + 聚合 business-arch.md:546「7→9」互证）。
  建议修法：三处分别改为 9 / 8 / 9，并在 `:13` 括注补「v1.3 新增容器内终端」。
- **W-06｜docker v1.1/v1.2 残留过时表述（本迭代「v1.1/v1.2 补登」范围内可见）**
  证据：① `prd-docker-mgmt.md:62`（OUT-7「剩余创建类 OUT：…**Compose 项目删除（目录清理）**」）与同文档 `:377`（FR-24 Compose 项目删除已 IN）、`business-arch-docker-mgmt.md:51`（v1.2 已翻转）矛盾；② `prd-docker-mgmt.md:46`（IN-22）与 `:137`（FR-22）仍写「归属标签预埋（⚠️A22：labels 段追加 **dougong-app** 归属标签，供 **app-mgmt 容器化应用**标记）」，与 `api-docker-mgmt.md:770`（D-15「仅由『应用』创建通道注入」）、`application-arch-docker-mgmt.md:410`（S-50-04「本通道不注入 dougong.app」）、`function-list-docker-mgmt.md:220` 及代码 `backend/internal/service/dockermgmt/create.go:341`（「归属标签 dougong.app 不再由本通道注入」）冲突，标签键亦应为 `dougong.app`；③ `api-docker-mgmt.md:303`（/docker/compose/create 接口详情仍写「执行：归属标签注入（⚠️A22，labels 段 dougong.app={projectName}）」）；④ `api-docker-mgmt.md:55-62`（1.4 领域对象总览：container/image/volume/network/compose_project 四行的「服务接口」未含 v1.1 创建类、v1.2 app/*、v1.3 terminal-* 端点，且**无「面板应用」行**，而 domain-model v1.29 已登记 panel_app 投影实体、AA 已有 S-62）；⑤ `prd-docker-mgmt.md:80`（第四部分引言「AA 18 个功能子模块…FL admin 17 个菜单行（readonly 10 个只读行）」，实为 AA 30 子模块 / FL admin 29 行 / readonly 14 行）。
  建议修法：OUT-7 划删「Compose 项目删除」并加「（v1.2 翻转为 IN，见 FR-24）」；IN-22/FR-22/api 4.1.4 三处标签句改为「归属标签口径自 v1.2 起收窄：本通道不注入（D-15）」；1.4 表补「面板应用（v1.2；投影实体，零持久化）」行并把四行服务接口补全（或统一加一句「端点全集以 3.3/5.1 为准」）；PRD 第四部分引言计数改 30/29/14。
- **W-07｜PageSpec 第 8 节 v1.0 基线自查行与正文计数未随本轮订正**
  证据：docker admin `:439`（行 1「24/24 端点全映射（22 HTTP + 2 WS）」，现 37）、`:441`（行 3「13 POST 全部 ✓；2 WS 豁免」，现 22 POST + 3 WS）、`:445`（行 7「DK_001~018 + AUTH…」，v1.1/v1.2/v1.3 另有 DK_019~034 与 TERM_001/006）、`:450`（行 12「五 Tab 操作列整列不渲染，**13 个 ✗ 项**逐项负空间」，现 24 项且行 21 未订正此数）、`:461`（行 23「target_gone 文案收窄为『容器已停止或已删除』」已被行 24 的三细分取代）；`:18`（§1「13 写接口」）、`:134`/`:429`（§4 标题与 §7「五 Tab」，现六页签）；docker readonly `:10`/`:20`/`:21`（「五 Tab」「五类清单」）；firewall admin `:390`（行 1「5/5 接口」）、`:392`（行 3「2 POST」）、`:396`（行 7「FW_001~010」）、`:398`（行 9「**2 个 ✗ 项**逐项负空间」，现 8 项，无对应订正行）、`:103`/`:115`（「两 Tab 之上」「不渲染两 Tab」，现最多五页签）。
  说明：docker admin 行 21/25 与 firewall admin 行 14/19 已订正 Action 数、CSRF 数、错误码范围，故实现者不致误判；但「✗ 项/负空间」计数两侧都无订正行，且行 1/3/7/9 的 ✅ 声明字面已不成立（FX 替代抽查中属「声明与实况不符」）。
  建议修法：给两份 admin PageSpec 的 v1.0 基线行加「（v1.0 基线；现值见行 N）」注记，或直接改数；「五 Tab/两 Tab」改「六页签/最多五页签（按 capabilities 渲染）」；docker admin 行 12 与 firewall admin 行 9 的 ✗ 项数改 24 / 8。
- **W-08｜INDEX.md docker-mgmt 块计数过时**
  证据：`INDEX.md:160`（requirement 行末「菜单行 admin **27→28**（+「容器终端」）/readonly **13**（负空间 +1）」——FL 实数 admin **29**（17+4+7+1）、readonly 表行 **14**）；`INDEX.md:161`（api 行 v1.2 段仍写「+7 接口（…；端点 **24→31**）」，api 文档已订正为 28→35，同行 v0.7 段则正确写「35→37」「26→37」）。firewall 块（`:146`~`:148`）逐项核对无此类问题。
  建议修法：requirement 行改「菜单行 admin 28→29 / readonly 12→14（含负空间行）」；api 行 v1.2 段改「28→35」并加「（2026-11-30 订正，原写 24→31）」。INDEX 由主会话脚本写回（CRLF/引号纪律），本子代理未改。

### INFO（观察项，无需修复）

- **I-01**｜`api-firewall.md:282`/`:486` FirewallGateway.DeleteRule 注释仍为 v1.0「firewalld: --remove-port 双写」，未写明 v1.1 起 rule/list 含富规则端口条目（deny/reject/带来源）须按 ruleKey 形态分派 `--remove-rich-rule`（D-03「不透明引用」+ D-13「天然可见可删」可推出；现有代码 `backend/internal/adapter/firewallx/firewalld.go:194` 已按「ruleKey 含空白即 rich rule」分派）。建议契约注释补一句，避免落码者只看 4.1.5。
- **I-02**｜`api-firewall.md:557`（6.1 v1.1 变更类型含 `enum_value_changed`）与同文档 `:653`（增量 G「枚举：无新增」）、`:661`（H「本批次无新增枚举、无新增取值」）及枚举池实况（firewall_rule_action 四值未变、仅备注修订）不一致；宜改 `rule_changed / field_added`。
- **I-03**｜`api-docker-mgmt.md:539`/`:794` 握手拒绝的 HTTP 状态映射写「DK_002→503、AUTH→401/403、其余 DK_→400」，未点名 TERM_001/TERM_006/DK_033/DK_034（按「其余→400」可推，且沿既有 wsStatus）。
- **I-04**｜契约代码块注释「Attach … ready 首帧（含 **meta.Target**）」——HostedMeta 无 `Target` 字段（由 Kind/TargetID/TargetName/Shell 组装，terminal 3.4「ready 帧 data.target」行已说明组装关系）；两侧逐字一致，仅措辞。
- **I-05**｜docker readonly PageSpec §4 差异表缺「应用」页签一行（v1.2 可看/负空间已在 2b 节与 §8 行 12 文字覆盖）。
- **I-06**｜聚合侧 v1.28/v1.29 残留（非本迭代改动）：`domain-model.md` 第三部分领域对象清单无 `panel_app` 行（仅 v1.29 增量节 L548 登记），`:160`/`:164` docker 域 A3 判定仍写「容器创建不在面板动作集」（v1.1 起已含创建端点）；`function-list.md` docker admin 子树未列 v1.1 的 C-12-04/S-48-03/S-49-03/S-50-04。
- **I-07**｜`business-arch-docker-mgmt.md:385` 注记称「v1.0 行沿存于下表」，但其后为增量节、更新记录表实为 v1.1/v1.2/v1.3 三行（无 v1.0 行）；另 firewall 区域放行判定在 api D-17 为「target=ACCEPT→true」，PRD FR-07③/AA/BA 表述为「目标动作非『丢弃』且端口∪服务∪放行类富规则覆盖面板端口」（对 ACCEPT 区域更严）——api 为权威且更精确，PRD 已声明「判定口径 D3 定」，不构成冲突。

## 5. 跨模块契约核对（本侧）

1. **docker-mgmt ← terminal（TerminalSessionHost / ExecPty / D-22 归因）**：**一致**。①契约代码块字节级一致（`dkfw_contract.py`：17 行 1241 B、sha256 相同，含首行注释；docker 整块另含 dockerx/ExecHandle/ExecPty 为单侧内容）。②ExecPty 满足 api-terminal §4.1.4「被调用方约定」七条，逐条对位：Kill 幂等（首次终止+关流、其后空操作返回 nil；exec 已结束返回 nil；无法确认终止返回非 nil，含暂停态）＝约定 1；Wait 语义表六情形（命令行退出→nil；停止/重启→nil 或 exec 不可查询→ErrExitStatusUnavailable；删除→ErrExitStatusUnavailable 且不伪造 0；**暂停→持续阻塞不返回不报错**；daemon 不可达→ErrExitStatusUnavailable；Kill 后→立即返回；重复调用→结果缓存串行化）＝约定 2；「Wait 返回值不参与断开原因判定、不写入审计」＝约定 3；「清理路径须先 Kill 后 Wait」＝约定 4；「非 nil 只记运行日志、不中断注销→释放配额→断开审计」＝约定 5；Read 返回 io.EOF 即通道结束、Resize 失败由终端模块忽略＝约定 6；ExitStatus 为适配器自有、不属 PtyHandle 形态＝约定 7。③归因三方一致（api-docker D-22 ↔ api-terminal 4.1.2 表 + 4.1.4 归因框架 1~4 ↔ D0 §8.4）：不在运行→target_gone；仍在运行比对 StartedAt 与会话建立时间（晚于→target_gone、早于→self_close、**相等或取不到→从严 target_gone**）；复核失败→network_error；ClassifyEnd 仅在通道自行结束时调用一次、清理路径不调用；返回值域外按 network_error 兜底并记日志（terminal 侧规定，docker 侧 cause 六取值与之相容）；会话建立时间由 ClassifyEnd 闭包持有、**不新增 HostedMeta 字段**（两侧明示，故代码块无需变更）。④暂停口径一致（docker D-22/4.4.4/4.4.5 Wait 行 ↔ terminal D-12④/4.1.2 表 ↔ PRD FR-26/N2 ↔ BA 2.2.3.2/附录B.2 ↔ AA 2.2.8.2 ↔ FL 口径-5 ↔ PageSpec 5.9）。遗留仅版本指针与状态词（W-04）。
2. **docker-mgmt ← panel-core 全局访问频次（D-P24，RATE_LIMITED 引用登记）**：**一致**。docker `api:88`（中间件链 EntryPathGuard→HostGuard→RateLimit→引擎链）、`:170`（RATE_LIMITED 行：HTTP 429 + Retry-After + `data={retryAfterSeconds, scope}`、全部接口均可能返回、由全局中间件在握手守卫之前输出、本模块以引用方式登记不单独处理）、`:205`（`ratelimit.global_per_minute` 默认 600/分/来源地址）、`:539`/`:665`/`:784`（预检与握手各计 global 桶一次、WebSocket 仅握手计一次、升级后帧不计）、PageSpec `:419`（握手超限落既有握手失败分流、预检超限由前端统一拦截器提示、页面不单独处理）——与 `api-panel-core.md:52`（D-P24 ④⑤⑧）、`:175`（RATE_LIMITED 定义与「各模块页面不单独处理」）、`:365` 逐项吻合；`api-terminal.md:74` 同口径（主机终端握手与容器终端握手+预检一致），三方无冲突。
3. **firewall ← panel-core 可信代理（D-P25）**：**引用一致**，落地有一处口径待裁定。firewall `api:44`（D-16②：统一走 panel-core 来源地址解析口径、api 层 `c.ClientIP()` 传入、可信代理规则见 D-P25、默认信任本机回环、其余配置文件登记、**键名与默认值以该文档配置项表为准**〔规避了 v3.2 键名迁移〕、同机 nginx 回源默认可取到访客地址、经未登记远端代理/CDN 时来源为代理地址且可在设置页核对）、`:99`（3.2 依赖行同口径 + 日志与审计 detail 可记录该地址）↔ `api-panel-core.md:53`（D-P25：gin `Context.ClientIP()`、顶层键 `trusted_proxies`、默认 `["127.0.0.1","::1"]`、仅认 X-Forwarded-For 自右向左取首个非可信地址、其它头一律不采信、不内置 CDN 段、`detail.rateLimit.clientIp` 供核对）**逐项一致**；PRD `:234`/`:272`、domain-model `:312`、INDEX `:146` 同口径。「来源地址取不到时一律二次确认」的落点：API 四处（D-16②/3.2/I-15/4.3.4 create+delete）✓、PageSpec 仅头部（W-03）、判定条件与 D-P25 回退语义的衔接存疑（W-02）。附注：`api-panel-core.md:366`「来源地址解析口径」的消费方清单列了 account-auth/terminal/请求日志/RateLimit，未列 firewall（提供方侧登记，归批2 复核者）。
4. **docker-mgmt ↔ app-mgmt（Compose 消费「已下线」）**：**两侧一致**。docker 侧无任何「app-mgmt 在消费」的现行表述（api 1.5「无其他业务模块依赖本模块」、5.1「本模块无对外 OHS 服务契约——服务消费终模块」、AA 附录B「对外提供：无」、D-15/AA 2.2.6.4「本通道不注入 dougong.app」）；app-mgmt 侧 `application-arch-app-mgmt.md:226` 明标「v2.0 起已下线：容器运行形态下线，对 docker-mgmt 的消费（ComposeProjectCreator / ComposeOps）随之下线」、`api-app-mgmt.md:22`（容器路线归 docker-mgmt）、`:546`（APP_014 引导到「容器管理 › 应用」）。残留旧表述仅在 docker PRD FR-22/IN-22 与 api 4.1.4 详情（W-06②③，标签键 `dougong-app` 亦为旧写法）。
5. **docker-mgmt 端点集合四处一致（独立重数）**：**通过**。接口表 37（4.1.4 15 + 4.2.4 7 + 4.3.4 6 + 4.4.4 2 + 增量 v1.2 A 7；v1.3 两端点在 4.4.4 与增量 A 重复登记，去重后 37）＝3.3 矩阵 37＝5.1 清单 37＝admin PageSpec Action 37（§2 24 + §2a 4 + §2b 7 + §2c 2）；权限拆分 admin+readonly 13（11 GET + 2 WS）/ admin 24（22 POST + 预检 GET + 终端 WS）四处相同；方法分布 12 GET + 22 POST + 3 WS 与 3.1 订正后的计数相同；37 = v1.0 24 + v1.1 4 + v1.2 7 + v1.3 2 ✓（与设计报告数字一致，但本报告为独立重算）。readonly PageSpec 可达 13 = 矩阵 readonly ✓ 全集、负空间 24 行 = admin 专属全集，双向零差集。firewall 同法：14 = 14 = 14 = 14（6 GET admin+readonly + 8 POST admin），readonly 可达 6 + 负空间 8，零差集。

## 6. 判定

**WARN**（FAIL 0 / WARN 8 / INFO 7）——两模块的本迭代增量（docker C7 容器内终端、firewall C9 三类新对象）在 D1~D4 四层齐备、四处端点集合与两角色负空间机械一致、跨模块契约（TerminalSessionHost 逐字节、D-P24、D-P25）与 D0 全部相关裁决对得上，无阻断实现的缺口；8 项 WARN 全部为「过时表述/计数/指针」与「一处安全缺省的口径衔接」，其中 W-02 需主会话裁定（按字面判 WARN、按裁决原意可判 FAIL），W-01/W-06 建议在 firewall / docker 代码批次开工前顺手修掉。

## 7. 未覆盖与限制

- **FX-001~141 全文不可用**（未随引擎 payload 发布）：按任务书 §2.7 以两份 admin / 两份 readonly PageSpec 第 8 节自查表替代，抽查范围＝涉及本迭代新增内容的全部行（docker admin 15~25、docker readonly 9~12、firewall admin 14~22、firewall readonly 8~11），逐行回被引节验证；四份 PageSpec 第 9 节均已如实登记该替代口径。
- **CH/GL 清单取舍**：面向演示栈的条目判**不适用**——MQ/领域事件（两模块均「无 MQ、无领域事件，单机单体 R-09」）、TransactionTemplate/事务边界（零持久化、无 SQLite 写入域）、VARCHAR(32) 主键/AUTO_INCREMENT/utf8mb4+InnoDB/DECIMAL(20,6)/`_ext`·`_tag`·`_attach`·`_log`·`_approval` 表（docker 与 firewall 均无表无 DDL 无 SQL，api 5.2/5.3 已声明）、operList/审批状态机/驳回撤回/状态历史（无审批流，PRD 第六部分末注）、部门字段与八组冗余字段（无组织维度、无冗余台账）、CH3-002「业务接口统一 POST」（项目级裁剪为读 GET / 写 POST，两模块 3.1 已声明）、GL-032 dict/batch（两模块 PageSpec 第 3 节均声明「不实现 dict/batch、字典走前端 enums.ts」的项目级偏差，沿五模块先例）。**适用并已核**：CH3-001/004（基础路径与三段式）、CH3-006/007（权限守卫与用户类型标注）、CH3-011（权限矩阵）、CH3-013/014（枚举引用清单与来源池）、CH3-015（错误码含权限拒绝）、CH4-043/045（请求/响应表）、CH4-049/050（枚举字段不内联取值表——以「引用池 + 取值列出」方式满足）、CH4-051/053/054（业务规则/校验规则/写操作权限校验）、CH5-001（对外服务清单）、GL-001a（文档头日期 ≥ 更新记录最新日期）、GL-009/010/011（路径/方法/响应包络）、GL-021/022/026/027/028（枚举池）、CT-001~007（前后端契约，见 G1-05/S7/S8）。
- **通读 vs 只看 diff**：两模块 14 份文档**全文通读**（非只读 diff）；另用 `git diff HEAD -U0` 定位本迭代改动行（docker 7 份 +98/+197/+183/+76/+337/+155/+56 行，firewall 7 份 +116/+217/+196/+124/+411/+258/+44 行），M4 只扫新增行。对侧文档只读相关章节：api-terminal（1.3 D-12、1.5、3.1~3.4、4.1.1/4.1.2/4.1.4/4.1.5、5.1、6.1）、api-panel-core（D-P23/D-P24/D-P25、3.4 RATE_LIMITED、3.4 配置项表、5.1 两行）、api-account-auth（审计动作码释义表 8 行）、application-arch-app-mgmt 2.2.2.4 与 api-app-mgmt 边界/错误码行、application-arch-terminal（模块号 S-38-02/S-40/S-41/C-11）、枚举池全文、domain-model firewall 与 docker 段 + 对象清单行 + v1.29/v1.30 增量节、聚合 function-list.md 与 business-arch.md 两模块段、INDEX firewall（143~156）与 docker-mgmt（157~168）块。
- **未做实现核对**（Gate 2 范围）：仅为判定「设计是否足以指导实现」与「文档与既有代码是否冲突」只读取证两处——`backend/internal/adapter/firewallx/firewalld.go:188-196`（rich rule 删除分派，见 I-01）、`backend/internal/service/dockermgmt/create.go:31/341`（`AppOwnershipLabel = "dougong.app"` 与「不再由本通道注入」注释，见 W-06）。未跑编译/测试/前端构建。
- **未复核范围**：v1.0/v1.1 历史章节的全量重审（任务书 §2.1）；W-06/I-06 中的 v1.1/v1.2 残留是在核对本迭代改动段的直接依赖上下文时顺带发现，其修复不影响本轮 C7/C9 增量的实现；聚合文档与 INDEX 的写回由主会话负责，本报告只记录差异不改文件。
