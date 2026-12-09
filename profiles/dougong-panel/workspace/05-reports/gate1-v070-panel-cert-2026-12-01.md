# Gate 1 复核报告 — v0.7.0 补发增量「面板访问证书生命周期」（panel-core + site-mgmt）

| 属性 | 值 |
|------|-----|
| 日期 | 2026-12-01 |
| 复核人 | Gate 1 只读子代理（范围：panel-core 与 site-mgmt 两模块设计增量） |
| 需求输入 | 00-architecture/d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md（F1~F9 + §3 裁定 + §4 跨模块约束，用户已确认默认口径） |
| 文档基线 | api-panel-core **v3.4**；prd-panel-core **v1.11**；application-arch-panel-core **v1.7**；PageSpec panel-core admin/readonly **v1.8/v1.8**；api-site-mgmt **v3.2**；PageSpec site-mgmt admin/readonly **v1.6/v1.5**；api-account-auth **v2.5**（§3.4 字典 170→173） |
| 关联未改动 | BA/FL panel-core v1.6、prd-site-mgmt v1.4、domain-model.md v1.30、04-business-enum.md、INDEX.md（见发现） |
| 判定 | **WARN**（FAIL 0 / WARN 8 / INFO 5）——无阻断项；WARN 多为指针 / 聚合文档滞后与两处前端预判边界，实现者按 api+PageSpec 主文不会被误导 |

## 1. 机械核验（脚本：E:\Temp\dg-v07\gate1\pc_mech.py / pc_mech2.py，只读）

| # | 检查 | 方法 | 结果 |
|---|------|------|------|
| M1a | 9 份文档「版本」=更新记录最新行 | pc_mech.py 头部解析 | 9/9 OK（v3.4/v1.11/v1.7/v1.8/v1.8/v3.2/v1.6/v1.5/v2.5，均 2026-12-01）；「最后更新」均有内容说明 |
| M1b | 指针引用对方当前版本 | 版本头对读 | prd v1.11 / api-site-mgmt v3.2 / api-account-auth v2.5 / api v3.4 指针全部一致；**3 处滞后**→W-04（api-panel-core 与 prd-panel-core 输入行 D1 三文档 v1.6 vs AA 实际 v1.7；api-panel-core 输入行 domain-model.md v1.17 vs 实际 v1.30） |
| M2 | panel-core 端点三处一致 | 3.3 矩阵 / 4.1.4 表脚本提取 | **13=13**（含新增 deploy/detach；5.1 为进程内契约清单非端点表——panel-core 既有形态，前轮 Gate 同口径）；全部 `/panel/{resource}/{action}` 三段式 |
| M2' | site-mgmt 端点集合 | 脚本（花括号合并行展开） | 并集 **28**，零新增零变更（本轮仅注记），全部三段式；cert/list 条目 +installedOnPanel 为 field_added |
| M3 | 枚举取值三方同值 | 枚举池行提取（转义竖线解析） | https_mode(off/self_signed/imported/acme)、cert_status(5 值)、panel_cert_source(3 值)、config_effect_mode(2 值)、cert_source(acme/imported) 与 api/PageSpec 引用逐值一致；零新增取值；池内无重号 |
| M4 | 占位/过时状态词 | 全文扫描+改动段人工过滤 | 改动段落 0 处未闭合占位；全文 4 处命中均为历史 changelog 或 TOTP「待确认态」业务语义，非本增量遗留 |
| M5 | 形态 | CR 字节 / 围栏配对 / 表列数 | 9 份文档 CR=0、围栏全部成对、表格列数 0 不齐 |
| S7 | Action↔接口 | 脚本集合比对 | panel-core admin **13/13 严格相等**；site-mgmt admin **28 自有 + 5 跨模块**（5 项 ⊆ panel-core 13）；readonly panel-core 负空间 9 = 矩阵 ✗ 全集；readonly site-mgmt 6 正 Action + 27 负空间 = 28+5 全覆盖 |
| S8 | 字典 Key↔池 | 同 M3 | 两模块字典 Key 集合零变化，取值同池 |
| 错误码 | PANEL_015 / CERT_001 复用 | 3.4 表提取 | PANEL_015 定义齐全（状态冲突，沿 PANEL_010 先例；data={certDomains,bindDomain}）；CERT_001 复用登记行注明语义权威 api-site-mgmt 3.4；无撞码 |
| 迁移 | 零迁移声明 | migrations 目录对照 | 本轮零 DDL 零迁移，无撞号 |
| 编码 | 子模块编码 | grep | 无新增 S-xx-yy/C-xx-yy（AA v1.7 明示「功能子模块仍 20 个」），无重号风险 |
| 审计字典 | 173 码 | 逐行计数 | **173 行、无重复**；panel_cert_deployed / panel_cert_detached / panel_https_forced_off 三码在表且释义为界面用语 |
| 契约块 | PanelCertRecordReader 签名 | 两侧逐字 | 签名 `GetForPanelInstall(ctx, certId) (record, error)` 两侧一致；record 字段描述差一处→W-03；PanelCertFingerprinter 两侧名称与口径（叶证书 DER SHA-256、无行返回空/不可读如实 false）一致 |

## 2. G1-01~G1-11 逐项结论

| 项 | 结论 | 证据 |
|----|------|------|
| G1-01 | WARN | AA v1.7 与 api/prd/PageSpec 一致（D-P26 三处落点：2.1.3/2.1.3.3/附录A/B/C）；但 BA/FL v1.6 未随订正，仍留已作废表述→W-05 |
| G1-02 | WARN（轻） | prd-panel-core v1.11 FR-06/13/18/19 + N2 +3 + 第六/七部分完整覆盖 F1~F4/F6~F9；site-mgmt 侧 prd 未动（D0 §5 阶段计划明确 site-mgmt 只做 PageSpec+API 消费登记）→I-01 |
| G1-03 | PASS | deploy/detach 请求/响应/校验链/错误码/权限/CSRF/幂等齐全（4.1.4）；变更类型如实（interface_added/field_added/rule_changed）；certId 缺参拒绝未逐字写明→I-05 |
| G1-04 | PASS | 页面类型无新增（既有 settings/cert-list 内扩展）；弹窗/NPopconfirm/横幅形态齐备 |
| G1-05 | PASS | cert/status 扩展字段（bindDomain/domainMismatch/certDomains）与 Card 4/5、site-mgmt 卡逐字对齐；detail.https.{bootMode,restartPending} 与横幅/角标对齐；PANEL_015 data 结构与前端分流文案对齐 |
| G1-06 | PASS | 新派生态均有取值与触发条件定义：domainMismatch（SAN 不含 bind_domain、无绑定域名视为相符、cert=null 恒 false，prd 第六部分+行）；installedOnPanel（指纹一致/文件不可读如实 false）；restartPending（bootMode 派生、不落库、重启后消失） |
| G1-07 | PASS | 零新枚举取值；池行说明滞后是文案问题非取值问题→W-02 |
| G1-08 | PASS | 13+28 端点全部三段式（脚本实证） |
| G1-09 | PASS | 9 份文档 changelog 最新行=头部版本，本增量行内容完整（M1a） |
| G1-10 | INFO | INDEX 模块 stage 行保持首达快照（项目惯例：增量折叠进 gates note，主会话 Gate 后统一处理）→I-04 |
| G1-11 | PASS | 零新领域对象（domain-model 不动正确）；PageSpec Action↔api 全覆盖（S7 行）；仅跨模块消费在 panel-core PageSpec 的 Action 表未登记→并入 W-07 附注 |

## 3. 裁决符合性（D0 v070）

| D0 条目 | 落点 | 判 |
|---------|------|----|
| F1 识别不自动申请 + domainMismatch/certDomains | D-P26①、cert/status、Card 4/5、site-mgmt 卡 | 一致；「配置详情也返回」与 D0 §4「配置详情两个新字段」冲突→W-08（需裁定） |
| F2 防重按域名、替换式放行 | cert/request 校验链修订、PANEL_011 仅相符场景（PageSpec 两处注） | 一致 |
| F3 deploy {certId}：valid/expiring_soon+域名覆盖、来源随行、https_mode 联动 | POST /panel/cert/deploy、PanelCertDeployer、audit panel_cert_deployed | 一致 |
| F4 detach：删行+置 off、证书表行保留、「从面板解除」不走 cert/undeploy | POST /panel/cert/detach、CERT_006 订正注（api-site-mgmt 3.4/4.1.4）、PageSpec 行/卡双入口 | 一致 |
| F5 证书页「面板访问证书」卡 + installedOnPanel 指纹 | PageSpec site-mgmt v1.6 4.2 卡 + cert/list field_added | 一致 |
| F6 三处生效告知（detail 字段/设置页常驻提示/CLI info 实际监听） | detail.https.{bootMode,restartPending}、横幅表/角标、dougong info 探测行 | 一致 |
| F7 域名不符不入自动续期 | 4.1.3 域名相符前置（不符不落 last_error，domainMismatch 呈现） | 一致 |
| F8 https-off / cert-detach（--yes/--no-restart、systemd 询问后重启、审计、菜单 +2） | 4.1.4 两命令行 + 菜单 12/13 项（14 项） | 一致（按 §3 裁定取代 F8 行内「或 --restart」措辞） |
| F9 设置页证书卡 | PageSpec panel-core v1.8 Card 4/5 | 一致 |
| §2.2 不做四项（热切换/自动申请/影子行自动清理/ACME 通道合并） | 全部未做且如实声明 | 一致 |
| §3 裁定 8 条（SAN 判定/detach 一律 off/deploy 不改 bind_domain 不覆盖拒/PANEL_015 data/救援重启交互/DER SHA-256 指纹/审计三码 170→173/零迁移） | 逐条有落点 | 一致 |
| §4 跨模块约束 4 条（三接口+两字段/指纹比对不落列/CLI 形态沿用/文案说人话） | 5.1 供需两行、CLI 复用同层、三句原文入文案 | 一致 |

## 4. 跨模块契约核对

| 契约 | 侧 | 结果 |
|------|----|------|
| PanelCertRecordReader.GetForPanelInstall | panel-core 5.1 消费行 ↔ site-mgmt 4.1.5/5.1/1.5 提供方 | 签名、只读语义、CERT_001、main 装配逐字一致；**record 字段描述差一处**（消费侧含「材料路径」、提供方 struct 无）→W-03 |
| PanelCertFingerprinter | panel-core 5.1 供给行 + AA 附录B ↔ site-mgmt 1.5/4.1.1/4.1.4/5.1（CertPanelInstalledResolver） | 名称、口径（叶证书 DER SHA-256）、空值语义、装配方式一致；性能可接受→I-02 |
| CERT_001 复用 | api-panel-core 3.4 复用行 ↔ api-site-mgmt 3.4 权威 | 一致 |
| 前端 HTTP 消费（cert 页卡+行操作 5 接口） | api-site-mgmt 1.5/5.1 ↔ api-panel-core 3.3/4.1.4 | 一致；证书页解除与 cert/undeploy 分流两侧同口径（CERT_006 订正注） |
| 审计动作码三码 | api-panel-core 3.4 权威 ↔ api-account-auth §3.4 字典 | 三码双登记一致；前端常量交接缺一句→W-06 |

## 5. 发现清单

### FAIL：无

### WARN

- **W-01** 版本号规则文本与裁定矛盾（api-panel-core.md 6.3 L481、api-site-mgmt.md 6.3 L718）：两份 6.3 仍写「接口增删改升 MAJOR」，而 D0 v0.7 §8.4（d0-clarification-v0.7-iteration-2026-11-30.md L197）已裁定「additive 的接口/字段新增按 MINOR 升」，且 env-mgmt/app-mgmt 两份 6.3 已据此改写；本轮 panel-core interface_added 升 MINOR（v3.4）符合裁定但违反自身 6.3 字面。修法：两份（连带 api-account-auth.md 同款文本）6.3 改写为 env-mgmt/app-mgmt 同款：「接口新增（additive，不破坏既有调用）升 MINOR；删除接口或改变既有语义（不兼容）升 MAJOR；字段/枚举/规则微调升 MINOR」；已发布版本不追溯重编。
- **W-02** 枚举池两行说明列与已订正口径矛盾（01-solution/04-business-enum.md L31 https_mode 行「除关闭外即时生效」、L34 config_effect_mode 行「…HTTPS 模式…即时生效」）：该表述已被 api-panel-core v3.4 D-P02/D-P06 订正、prd FR-06、AA v1.7 显式作废（A-P3：配置即时落库、监听随重启生效）。设计报告声称待订正、确实尚未改，矛盾属实。修法：两行说明改为「HTTPS 模式切换=配置保存即时落库、监听的 TLS/明文形态随重启生效（A-P3）；待重启态经 detail.https.bootMode/restartPending 呈现，不改用本枚举表达」。
- **W-03** PanelCertRecordReader record 字段描述不一致：api-panel-core.md 5.1 消费行（L395）写 record 含「材料路径」；api-site-mgmt.md 4.1.5 提供方契约（L379）record={source, domains, status, certPem, keyPem}，无路径字段。修法：删去 panel-core 5.1 行「/ 材料路径」四字（材料本身已含在返回中，路径属内部实现，与 cert/list 不下发 storage_path 的口径一致）。
- **W-04** 输入行指针滞后：api-panel-core.md L8 与 prd-panel-core.md L15 的「D1 三文档（BA/AA/FL v1.6…）」——AA 本轮已升至 v1.7；api-panel-core.md L8「domain-model.md v1.17」——实际 v1.30（v3.3 W-03 只刷了 D1/api-site-mgmt 指针）。修法：输入行改「BA/FL v1.6、AA v1.7」（若 W-05 落实则随新版本号）与「domain-model.md v1.30」。
- **W-05** BA/FL panel-core（v1.6，本轮未动）留有已作废表述与未扩条目：function-list-panel-core.md L98「除关闭外即时生效」、L382 D1 判定行「其余（安全入口/HTTPS/更新检查/语言）即时生效」、L13 头部指针「AA v1.6」、L114/L234 S-08-03 行未提安装/解除/域名一致性；business-arch-panel-core.md L115「切换除关闭外即时生效」。修法：三处生效表述按 A-P3 口径订正，FL S-08-03 两行（admin/readonly）与附录A 机制行各补一句「域名不符识别与替换式申请、证书表证书安装/面板证书解除（v1.11）」，FL 头部指针随 AA v1.7；BA L115 同句订正。可与 W-02 同一订正轮落盘。
- **W-06** 审计字典交接缺前端常量同步句：api-account-auth v2.5 已把字典 170→173，但「前端常量 AUDIT_ACTION_TEXT（PageSpec 术语 auditActionLabel）与字典逐字一致」的要求未见写进本轮交接——admin/interaction/account-auth/account-auth.md L9/71/176/196/313 仍指「api v2.4…全量 170 码」。降级路径已定义（表外码原样显示、筛选可自由输入）且 Gate 2 有同值钉死测试（会抓到漂移），但钉死基线本身已过时。修法：PageSpec account-auth 五处指针 v2.4→v2.5、计数 170→173，4.3 节补三码（安装证书到面板/解除面板证书/强制关闭面板 HTTPS）；或在 api-account-auth v2.5 行补一句「前端 auditActionLabel 随本表增至 173」。
- **W-07** deploy 的前端预判与空绑定域名边界：①api PANEL_015 说明与 site-mgmt PageSpec 行级预禁规则（「行 domains 不含 certStatus.bindDomain 时按钮禁用 + tooltip 同文案」）均未处理 bindDomain=null——服务端把未绑定视为通过，前端该规则会把全部行禁用、PANEL_015 文案模板「与当前绑定的 {bindDomain} 不符」在 null 时出病句；②panel-core 设置页「安装已有证书」弹窗与 site-mgmt 卡内弹窗均「仅列 valid/expiring_soon 行」，不预禁域名不符行与 installedOnPanel=true 行（后者与 site-mgmt 行按钮「installedOnPanel 时不渲染」不一致），用户提交后才见 PANEL_015。修法：预禁规则补「bindDomain 为空时不禁用、tooltip 按『未绑定域名，任何有效证书均可安装』处理」、PANEL_015 文案补 null 分支（「面板未绑定域名」）；两个弹窗行补与行按钮同款的禁用条件（域名不覆盖或已安装→禁用+tooltip），服务端校验仍为权威。
- **W-08（需主会话裁定）** D0 自身两处口径冲突的取舍未记录：D0 F1（L33）写「cert/status **与配置详情**返回 domainMismatch 与证书实际覆盖的域名」，而 D0 §4（L70）写「panel-core 提供…与**配置详情两个新字段**」。设计按 §4 落地（detail.https 只加 bootMode/restartPending，domainMismatch/certDomains 仅在 cert/status），两页面均从 cert/status 取数，功能零损失。两种判法：按 F1 字面=detail 缺两字段（判 FAIL 过重，属 D0 内部矛盾）；按 §4=设计正确但偏离 F1 字面未留痕。判 WARN：建议在 api-panel-core 4.1.4 detail 说明补一句「domainMismatch/certDomains 刻意仅由 cert/status 下发（单次取全见 bindDomain 注），D0 F1 的『配置详情』表述以 §4 两个字段为准」，或直接给 detail.cert 补两字段（additive，成本极低）。

### INFO

- **I-01** prd-site-mgmt v1.4 未提「已安装到面板/面板证书卡」：D0 §5 阶段计划对 site-mgmt 只派「证书页 PageSpec / API 消费登记」，能力叙述在 prd-panel-core FR-18 v1.11——符合分工，无需补；下次触碰 prd-site-mgmt 时可顺手一句。
- **I-02** 指纹比对性能：cert/list 每行读文件+PEM 解析+SHA-256（行数个位数~几十、文件数 KB；既有 D-08 对 imported 行本就逐行重读文件），提供方指纹为 panel_cert 单行实时计算——成本可忽略，设计声称与实况相符。
- **I-03** CLI status/visit-urls 的 scheme 仍按配置态 https_mode 推导（仅 info 增实际监听探测）：待重启窗口内 status 打印的地址协议可能与进程实况相反；D0 F6 只要求 info，不算缺陷，后续轮可给 status 同款探测。
- **I-04** INDEX.md 模块 stage 行未含本增量版本（panel-core api 行仍记 v2.1 首达快照）：项目惯例为增量折叠进 gates note、主会话 Gate 后统一更新，非本轮缺陷。
- **I-05** deploy 请求缺 certId 字段时的拒绝口径未逐字写明（项目惯例 AUTH_012 fields 适用，单必填字段歧义低）。

## 6. FX 清单替代做法（任务书 §2.7）

FX-001~141 逐条清单仍不随 payload 发布（沿用各 PageSpec 第 9 节注记声明）。替代抽查：admin panel-core 第 8 节第 1/6/20 项、admin site-mgmt 第 8 节第 1/18 项、readonly 两文档第 8 节第 1/2 项——逐项到对应节验证属实（13/13 Action、PANEL_001~015+CERT_001 文案、卡与行操作齐备、负空间计数、跨模块登记）。其余历史行按「本轮只复核改动部分」原则未重审。

## 7. 未覆盖与限制

- 只对本轮 9 份文档做 diff 级语义复核 + 3 份关联聚合文档（04-business-enum、INDEX、BA/FL panel-core 的相关行）；各文档未改动的历史章节未通读。
- 代码事实沿用主会话给定清单（UpdateConfig/acme.go/main.go L804/cli.go/certsvc.go/scanner.go/两表结构），未重复做代码取证；server 配置信息按 D0 约束不出现在本报告。
- 设计阶段本增量的产出报告未在 E:\Temp\dg-v07\ 找到独立文件（历史批次报告为 v0.7 主迭代），「设计报告称枚举池待订正」一项按任务消息转述采信并已实证（W-02 属实）。
