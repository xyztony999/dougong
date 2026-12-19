# 斗拱面板 面板基座（panel-core）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v3.7 |
| 状态 | 稳定 |
| 最后更新 | 2026-12-19（v3.7 interface_added / rule_added / enum_value_added：界面语言按账号偏好——新增 GET /panel/language/get 与 POST /panel/language/update（user_pref 键 panel.lang；zh-CN / en-US；两角色改自己的）；**外观接口补登与路径统一（W-01/W-02）**——GET /panel/appearance 改为三段式 GET /panel/appearance/get、POST /panel/appearance/update 接收 theme（明暗模式）与 palette（配色主题 wood/indigo/bright，默认 indigo）两项独立偏好（D-P28）；lang.supported 扩为 zh-CN / en-US，面板全局 lang 改为未登录页与无账号偏好账号的默认语言；PANEL_006 说明更新；D-P27）；2026-12-15（v3.6 rule_added：SyncIfFingerprint——网站证书续期/替换后，仅当面板当前指纹仍等于变更前指纹时覆盖 panel_cert，审计 panel_cert_updated）；2026-12-10（v3.5 fix 轮：版本接口 +运行环境四字段（关于页三卡，additive）；2026-12-01（v3.4 面板证书生命周期补发增量，输入 d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md F1~F9：**新增接口 2 个**——POST /panel/cert/deploy〔证书表证书安装到面板，D-P26〕、POST /panel/cert/detach〔解除面板证书，D-P26〕；GET /panel/cert/status +bindDomain 与 cert.{domainMismatch, certDomains}；GET /panel/config/detail https 组 +bootMode/restartPending；cert/request 防重修订〔按域名判定，域名不符放行替换式重签，D0 P2/R2〕；自动续期跳过域名不符证书（F7）；**CLI +2 紧急救援命令** https-off / cert-detach（--yes / --no-restart，systemd 下默认询问后重启）、info +「实际监听」现场探测（D0 P6/R7）、交互式救援菜单 +2 项；**D-P02/I-P04 措辞订正**：httpsMode 切换=配置即时保存、监听随重启生效（A-P3，原「to off 直接生效」表述作废）；错误码 +PANEL_015（CERT_NOT_INSTALLABLE）与 CERT_001（site-mgmt 码族复用登记）；审计动作码 +panel_cert_deployed / panel_cert_detached / panel_https_forced_off；零 DDL 零迁移零枚举取值变更；v3.3 前史见 6.1） |
| 输入 | **d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md（v0.7.0 补发增量：面板证书生命周期 F1~F9、主会话裁定与跨模块约束）**、prd-panel-core.md v1.11（v1.10 可信代理口径：顶层键、回环默认、手工登记不内置；v1.9 订正与登记：HTTP-01 候选限定锁定项、N1 实况订正；v0.7 迭代增量 A3/B6/E1 + 文档同步，取证见 00-architecture/d0-clarification-v0.7-iteration-2026-11-30.md；v1.7 安全入口路径缺陷修复增量，取证见 00-architecture/d0-clarification-panel-core-entry-path-2026-11-24.md；v1.6 侧栏点击反馈增量 FR-08/N2；v1.3 CLI 增量完备性复核通过，ADR-028/029/030）、domain-model.md v1.30、d0-clarification-panel-core.md、D1 三文档（BA/AA/FL v1.7，含 v0.7 迭代增量 D1、CLI 增量 D1、v3.1 跨模块登记 D1；v1.7 面板证书生命周期聚合同步，Gate 1 W-04 指针刷新）、**api-site-mgmt.md v3.2（D-22 配置加载目录识别——HTTP-01 挑战注入候选限定依据；v3.2 面板证书生命周期互消费登记：本模块向其供给当前证书指纹、消费其证书行与材料读取）**、api-cron-backup.md / api-terminal.md（本轮新增配置键汇总登记，v3.1） |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3；**2026-11-30 订正**——本格原写「无激活技术栈（ACTIVE_STACKS 为空）——按通用 REST/JSON 契约设计」，与 profile 已激活 go-vue3 的现状不符）；认证/鉴权/CSRF 复用 account-auth 中间件契约（R-02/ADR-018，api-account-auth.md 3.1）；全局入口前置=安全入口路径网关（R-10） |

## 1. 模块设计概述

### 1.1 业务背景及目标

面板基座是斗拱面板的全模块宿主基座，API 层解决七个问题：① **面板自身配置的唯一读写入口**——panel_config 单例（监听/安全入口/域名绑定/HTTPS/更新检查/语言）的查看与变更，含即时生效与需重启生效的分类提示（R-10、D1 AA 附录C、ADR-028）；② **全模块统一外壳的数据供给**——按角色过滤的菜单树下发（ADR-018）与版本信息可观测；③ **克制的更新检查**——默认关闭、显式开启后单次手动触发的外呼比对（R-09 零外呼承诺）；④ **面板自身证书 ACME 签发与续期**——HTTP-01 挑战经服务器已有 nginx，复用 site-mgmt AcmeGateway 与 nginx 安全写回通道，同步终态（ADR-029）；**v3.4 起并承载面板证书生命周期闭环（D-P26）**：证书与绑定域名的相符性识别（换域名后不自动申请、如实呈现）、证书表已有证书安装到面板（deploy）与面板证书解除（detach）；⑤ **CLI 管理通道**——`dougong` 子命令族（status/info/visit-urls/version/reset-password/rename-user/unbind-domain/disable-2fa/set-port/entrypath/service）与交互式管理菜单（ADR-030），服务器终端直读本机数据目录/SQLite、复用进程内 service 层（无 HTTP 绕行），读命令运行时可直读、写命令提示 `systemctl restart dougong` 生效（契约见 4.1.4 CLI 入口）；⑥ **会话时长设置**（v3.0，B6）——设置页以易读单位修改会话时长，写入面板配置文件、重启生效，运行中生效值与待生效值并呈；⑦ **接口访问频次管控**（v3.0，E1）——全局按来源地址限流中间件（全部接口较宽上限 + 认证入口更严上限）与全站唯一的来源地址解析口径（可信代理方可信转发头）。另对外提供两项机制契约：**配置变更通知钩子**（绑定域名/安全入口路径变更后进程内告知依赖方，v2.0 起域名、v3.0 增入口路径）与**内部端点豁免**（入口网关/域名网关对内部回环通道的最小化豁免，v3.0 登记提供方）。服务对象：面板管理员（admin）、只读观察者（readonly）；全部 `/panel/*` 接口无公开端点（未认证访客仅触达 account-auth 认证接口与本模块入口网关；CLI 为非 HTTP 终端通道，不在此列）。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | panel_config 配置读写与生效分类（含绑定域名 bind_domain）、安全入口路径网关与域名绑定 Host 强校验网关（全局中间件）、**接口访问频次管控中间件与来源地址解析（v3.0，D-P24/D-P25）**、**内部端点豁免（v3.0 登记提供方，D-P22）**、**配置变更通知钩子（v3.0 扩入口路径变更，D-P21）**、**会话时长设置（v3.0：写配置文件、重启生效，D-P23）**、面板自身 HTTPS 证书管理（自签/导入/ACME 签发与续期经 site-mgmt 通道；v3.4 +证书与绑定域名相符性识别、证书表证书安装与面板证书解除，D-P26）、菜单树按角色下发、版本信息、更新检查开关与手动触发、构建期菜单挂载登记约定、CLI 管理通道命令族与交互式管理菜单契约（非 HTTP，ADR-030，4.1.4 CLI 入口）、内嵌前端页面文件的传输（SPA 静态服务：压缩、缓存头、已不存在的文件回 404，D-P19） |
| 本模块不做（接口边界） | ① 登录/会话/RBAC/审计接口——归 account-auth（本模块仅消费其中间件与 AuditService.Record）；② 站点 SSL 证书（站点侧 ACME/续期）——归 site-mgmt，本模块仅管面板自身证书（其 ACME 签发/挑战写回复用 site-mgmt 通道，ADR-029，见 1.5/3.2）；③ 面板服务重启/自升级——重启经 systemctl（FR-02，OS 层），无面板自重启/自升级接口（idea.md §4.2）；④ 监控/业务页面数据接口——归各业务模块（本模块仅供给菜单树骨架）；⑤ DNS-01 通配符证书与独立 80 端口监听——二期/非目标（ADR-029）；⑥ 会话有效期策略的业务规则（过期判定、滑动续期）——归 account-auth（v3.0：本模块仅提供设置页修改入口与配置文件写入，策略载体仍为配置文件 D-10）；⑦ 访问频次上限的页面修改——不做（配置文件项，设置页只读展示生效值，prd OUT-9）；⑧ Web 终端连接数/空闲时限限流——归 terminal（本模块访问频次管控仅对其握手请求计一次） |
| 与存储的关系 | SQLite 单文件（ADR-011），panel_config/panel_cert 两表，DDL 见 5.3；会话有效期参数不在库——载体为配置文件（account-auth D-10，见 3.4 配置项），本模块经 update-session 写该文件（v3.0）；访问频次上限与可信代理同为配置文件项，访问频次计数为进程内存态不落库（v3.0）；**v3.0 零 DDL 零迁移** |

### 1.3 设计决策

| # | 决策 | 理由 |
|---|------|------|
| D-P01 | panel_config 为**结构化单例表**（id=1 CHECK，强类型列 + CHECK 约束），非 KV 键值表 | 关闭 prd 待对齐-3：字段可约束（枚举 CHECK/端口范围）、可演进；单例语义与 init_state 同法（api-account-auth.md 4.4） |
| D-P02 | 监听配置**重启生效**：进程启动时从 panel_config 读绑定参数；运行期修改仅落库并置「待重启」派生标识，不热重绑 | 绑定套接字热迁移复杂度不值当（MVP 单实例）；重启动作归 systemctl，无自重启接口 |
| D-P03 | 安全入口校验为全局前置中间件 **EntryPathGuard**，置于 account-auth 中间件链（InitGuard 等）之前，作用于全部路由（含 /auth/* 与未认证访问）；未携带/错携带一律返回**标准 404**（无业务错误码包裹） | AA S-07-02 前置网关语义；404 不泄露「这是一个面板」的存在性（防探测，PRD N2） |
| D-P04 | HTTPS 证书独立 **panel_cert 单行表**（id=1）；key_pem 永不经任何接口下发，接口仅返回摘要（source/issuer/notAfter） | 关闭 prd 待对齐-4（独立表定稿）；私钥材料零下发对齐 I-09 先例（TOTP secret） |
| D-P05 | 证书上传以 **PEM 文本 JSON 字段**（certPem/keyPem）传输，不用 multipart | PEM 即文本，避免 multipart 边界与二进制编码分歧；服务端解析、配对校验并提取 issuer/有效期（R-14） |
| D-P06 | 切换 https_mode=self_signed 时**即时**生成自签证书落 panel_cert（source=self_signed）；TLS 证书经 GetCertificate 回调按连接热读取（除监听外全部配置项即时生效）。**v3.4 订正（A-P3）**：热读取指 TLS 监听已在跑时的「换证即时性」；监听本身的 TLS/明文形态只在进程启动时决定（bootCfg.HTTPSMode），https_mode 任何切换（含 to off）均为「**配置即时保存、监听随重启生效**」——原「除监听外全部配置项即时生效」对 https_mode 的表述据此收窄，待重启态经 detail.https.restartPending 呈现（D-P26） | R-10 三态中仅监听需重启（D1 AA 附录C 生效分类）；热回调免重启；A-P3 裁定：协议模式切换随重启生效 |
| D-P07 | **菜单树服务端下发**（GET /panel/menu/list）：构建期 ModuleMenuRegistry 登记为挂载点单一数据源，运行期按操作者角色过滤；前端不硬编码菜单 | FR-09/FR-10 的接口化；readonly 客户端不接触 admin 菜单定义（可见性即服务端判定，ADR-018） |
| D-P08 | 会话参数**载体为配置文件**：GET /panel/config/detail 下发运行中生效值（及 v3.0 起的配置文件待生效值）；POST /panel/config/update **拒绝 session 字段**（会话时长不进 panel_config 单事务——库事务与文件写入的原子性不同，不混为一体）。**v3.0 修订（B6）**：会话时长由只读透传扩为可修改，独立写入口 POST /panel/config/update-session（D-P23）：写配置文件、重启生效 | account-auth D-10：会话策略载体=配置文件（panel-core 自有 internal/config 包），设置页为唯一写入口；D2 关闭的跨域对齐落地；v0.7 D0 B6 扩为可修改（原「无 API、改文件+重启」口径由 update-session 取代） |
| D-P09 | 更新检查外呼**双重门控**：update_check=1 且 admin 显式触发才发生一次外呼；版本源经 ACL 适配器隔离；**v0.6.2 源定稿落地**：默认适配器 GitHubReleaseSource 读开源发布仓 `xyztony999/dougong` 的 Releases latest `tag_name`（此前未装配恒 PANEL_005，prd 待对齐-1 关闭）；失败不自动重试 | R-09 零外呼承诺的接口化表达；I-P05 不变量 |
| D-P10 | 混合模式（MIXED）声明：全部对象实际为自管（无外部数据源，R-09），不设 manage_mode 字段，权限管控按角色区分 | 分册 Step 2 默认混合模式；本模块无托管侧 |
| D-P11 | `/panel/*` **无公开接口**：全部要求有效会话（版本信息亦然） | 未登录界面无版本/菜单诉求；最小暴露（idea.md §7） |
| D-P12 | **域名绑定并入 config/update**（bindDomain 字段）：携带 null/空串=解绑、非空合法域名=绑定、未携带=不变；即时生效（HostGuard 下一请求即用）。区别于 entry_path（随机生成值仅经 regenerate）——bind_domain 为用户输入值，update 即其唯一写入口；解绑不设独立接口（置空语义即解绑，避免双入口）。校验走 AUTH_012 fields（域名格式 RFC 1123 主机名、长度 ≤253、不含 scheme/path/端口，与端口范围/地址格式同通道）——不设专用错误码（site-mgmt SITE_007 为业务对象字段先例，配置字段沿用本模块 AUTH_012 惯例）；匹配口径（关闭 prd 待对齐-7）=请求 Host 头去除可选 `:port` 后与 bind_domain **全等比较（大小写不敏感）**，www 变体不自动匹配（从紧防误绑，需 www 需显式绑定该值）；绑定值对 readonly 可见（ADR-018 全可看，与 entry_path 同口径，FL 附录B） | ADR-028 强校验语义的最小接口面；宝塔同款「绑定即锁 Host」交互由 D4 承担确认警示 |
| D-P13 | **面板证书 ACME 复用 site-mgmt 通道（OHS 消费）**：签发/续期经 AcmeGateway（lego ACL），HTTP-01 挑战 location 临时注入/撤除经 nginx 安全写回（WritePipeline R-06 四步）；ACME 账户密钥（acme-account.key 0600）与 CA 目录（acme.directory_url 配置键）复用 site-mgmt 既有载体（D-09 同源），panel_cert 不另存账户引用；不新增独立 80 端口监听；**同步终态**（ACME_TIMEOUT=120s 上限，同值先例，超时即失败）。状态**读时惰性推算**（沿 site-mgmt D-08 同构）：valid/expiring_soon/expired 由 not_after 推算（CERT_EXPIRING_DAYS=30，ADR-024 阈值同值）、renew_failed 为落库态（last_error 非空呈现）；**首次申请失败不落库**（无证书行即「未配置」，失败原因仅本次响应与面板运行日志；续期失败落 last_error 于既有行）——关闭 prd 待对齐-6 状态字段形态部分。**v3.4 修订（D-P26）**：防重与续期调度均按域名判定——「已有可用证书」= valid/expiring_soon **且 SAN 覆盖当前 bind_domain**；域名不符时不防重（申请放行替换式）、不进入临期续期（F2/F7） | ADR-029 跨模块消费契约的落法；不落 pending 态（同步终态无停留）；单例行无需多实例状态机 |
| D-P14 | **https_mode 扩展 acme 四态**：ACME 申请成功联动切 https_mode='acme'（唯一自动切换路径，R-10 三态基础上的来源态）；update httpsMode=acme 前置 panel_cert.source=acme 且推算未过期（PANEL_003 扩展语义）；手动切至其他态后 acme 证书行保留（可再切回）——关闭 prd 待对齐-6 模式联动部分 | ADR-029「https_mode 联动」的定稿形态：模式=当前 HTTPS 以何种来源证书运行 |
| D-P15 | **挑战 location 注入落点**（关闭 prd 待对齐-6 nginx 侧部分；**v3.1 候选限定**）：优先 server_name 匹配 bind_domain 的 80 端口 server 块，无则回退默认 server（listen 80 default_server，再无则首个 listen 80 块）；**候选 server 块只取自「已被 nginx 加载的配置文件」**（v3.1，D0 A1）——经 site-mgmt 配置加载结论（IncludeDetector：自 nginx.conf 逐层展开 include 关系得到的已加载文件集合，纯文件解析、不调用 nginx 二进制、不写主配置）过滤：加载结论 ok 时，不在已加载文件集合内的 server 块不作为候选；ok 且无已加载候选 → PANEL_008 前置拒绝，data.reason「未找到已被 nginx 加载的 80 端口站点配置，请检查 nginx 主配置的 include 设置」（写入未被加载的文件挑战必不通，不白写）；结论 partial/unknown（主配置不可读或部分 include 目标不可读）→ 不做限定、沿既有择一规则（不因检测受限而拒绝服务）。注入临时 location `/.well-known/acme-challenge/`（alias 指向面板临时挑战目录）；签发结束（成败皆然）撤除并 `nginx -t` 校验、失败回滚保障——全部写回经 site-mgmt WritePipeline（R-06/R-16，隔离写回其余站点零影响） | nginx 侧落点唯一未定项的从简落法：域名精确匹配优先、默认兜底；挑战文件由 AcmeGateway 写入临时目录；v3.1：实机事故——面板写入的配置因 nginx.conf 未 include 而从未被加载（reload 成功≠文件被加载），故只向已加载文件注入 |
| D-P16 | **HostGuard 全局前置**：与 EntryPathGuard 同层 net/http 包装、紧随其后（Entry → Host → 引擎中间件链）；绑定后 Host 不匹配（含 IP 直连）一律**标准 404 无业务码**（与 D-P03 同防探测语义）；读态失败 fail-closed 404（沿 A-P7 先例）；作用于全部路由含未认证访问；绑定/解绑即时生效 | ADR-028 强校验语义；两网关失败响应同为标准 404，先后顺序不泄露信息 |
| D-P17 | **CLI 管理通道=进程内 service 复用、无 HTTP 绕行**（ADR-030）：命令族直接操作本机数据目录/SQLite（v2.1 首发六命令族；v2.2/v2.5 与 v3.0 对齐实况后扩至十命令族 + 交互式管理菜单，以 4.1.4 CLI 入口为准），复用 4.1.1 领域服务与 4.1.5 仓储契约，不经 HTTP/中间件链（服务器终端本地通道，权限=终端系统权限而非面板会话/角色）；退出码约定 **0=成功 / 2=参数校验失败（AUTH_012/PANEL_012 语义）/ 1=执行失败（对应错误码语义，stdout 同步打印 code 与人类可读原因**，沿 init CLI「非 0 退出+stdout 提示」先例，api-account-auth.md 4.4.4）；**读命令服务运行时可直读**（SQL #2 通道）；**写命令完成后统一输出 `systemctl restart dougong` 提示**（ADR-030 口径；实际生效分类仍按 config_effect_mode——即时项即刻生效、重启项待重启，与 prd FR-19/N2 衔接）；**变更审计 source=cli**（枚举池既有 audit_source，动作码全量复用既有常量，见 3.4）；reset-password 新密码仅经环境变量 DOUGONG_INIT_PASSWORD 注入、**不经 argv**（防 ps 泄密，同 init 口径；缺失=PANEL_012）；裸 `dougong`（无子命令）=启动面板服务（既有行为不变） | ADR-030 宝塔同款定位；单二进制优势（进程内复用免 HTTP 绕行）；退出码沿通用终端惯例（0 成功/2 用法错误/1 失败） |
| D-P18 | **菜单 IA 增量（v2.2，v0.1.2 用户反馈第 5/6 项）**：①**分组结构启用**——MenuItem.children 父子两级（menu/list 响应结构 v1.0 起预留，本轮侧栏分组渲染落地）：分组节点 path 为空（分组非路由）、visibility 取子项并集、children 非空的叶节点不合法（两级封顶）；②**account-auth 域菜单登记补全**——「用户与安全」分组（组内：用户管理 /users、在线会话 /sessions、审计日志 /audit-logs、个人资料 /profile，两角色可达；页面内操作差异按既有页面级负空间 ADR-018）——设计侧 PageSpec account-auth 第 7 节本有侧栏菜单四项，实现侧 ModuleMenuRegistry 未登记致 /users 不可达，本增量**实现回归设计**并升格为分组；③**env-mgmt 菜单登记**——「环境管理」/env（两角色，随 env-mgmt 新模块 v1.0）；④**顶栏标题=当前页面标题**（前端框架职责：路由 meta.title 优先、菜单 title 兜底——替换 MainLayout 硬编码业务域显示名「账户与安全基座」，内部设计术语不泄漏用户 UI；呈现细节归 PageSpec panel-core v1.2 第 7 节，无接口变更）；⑤设置页重排（第 7 项）纯 PageSpec 层零接口变更 | v0.1.2 用户实测反馈：顶栏「账户与安全基座」内部术语泄漏（第 5 项）+设置里找不到用户管理（第 6 项，根因=菜单登记缺失）；菜单内容为构建期数据非接口契约，本决策登记登记表变更口径供 Gate 对齐基线 |
| D-P19 | **内嵌前端页面文件的传输规则（v2.3，缺陷反馈「侧栏有时点不动」）**：①缓存头——`assets/*`（文件名带内容哈希）`Cache-Control: public, max-age=31536000, immutable`，其余（index.html 等）`no-cache`（既有行为不变；index.html 永不长缓存）；②压缩——请求 `Accept-Encoding` 含 gzip（q 不为 0）且文件为可压缩类型（按扩展名 js/mjs/css/svg/json/html/txt/map/ttf，不依赖平台相关的 MIME 表）且不小于 1KB 时 gzip 压缩并带 `Content-Encoding: gzip`；压缩结果进程内缓存——**每个文件只压缩一次**（首次被请求时），之后直接发缓存，不是每个请求现压；不压缩小于 1KB 的文件与浏览器不支持 gzip 的请求；③全部 `assets/*` 响应带 `Vary: Accept-Encoding`（有无压缩都带，中间缓存不会把未压缩版本回给支持 gzip 的客户端）；④不加 ETag / Last-Modified（与现状一致）：文件名带内容哈希、内容不变，校验器没有意义，也避免「同一 ETag 对应两种编码」的不一致；index.html 走 `no-cache` 每次整份重新下发（注入 `<base>` 后约 460~480 字节，见 D-P20）；⑤`Content-Length` 显式给出，不支持 Range（沿用现状：忽略 Range 回 200 全量），HEAD 与 GET 同样的头、不回响应体；⑥**`/assets/` 下不存在的文件回标准 404**（纯文本，不走 SPA 兜底、无业务码）——中间缓存不会把 index.html 当脚本缓存，前端也能据此识别「面板已升级」；其它路径不存在仍回 index.html（深链 `/sites` 等直接访问与刷新照常可用，既有行为不变）；⑦反向代理已开压缩时见到上游带 `Content-Encoding` 即不再二次压缩，未开压缩时由面板自己压缩 | 根因取证（D0 第 7 节）：页面分包按需下载而后端从不压缩，慢链路首次打开页面空等 0.5~11 秒（50KB/s 实测「历史趋势」10.9 秒，gzip 后 4.4 秒）；面板升级后旧页面请求已不存在的哈希文件，原 SPA 兜底回 200 + index.html，浏览器按 MIME 拒绝而前端无从分辨「已升级」与「网络失败」——改回标准 404 后，前端探测入口脚本是否还在即可判定并自动重新加载（PageSpec panel-core v1.3 第 7 节）；标准 404 与 D-P03/D-P16 同口径。压缩一次并缓存而非初始化时全量压缩：实测全量压缩耗时 0.12~0.31 秒、常驻多占 4.3~5.1MB，而多数会话只用到其中一小部分文件；按文件惰性压缩的最坏一次性代价是最大文件（7MB 的 Monaco 语言 worker）约 0.09 秒，且只占实际用到的文件的内存 |
| D-P20 | **入口文档基址注入与前端相对寻址（v2.4，缺陷「安全入口开启后面板在浏览器里打不开」）**：开启安全入口后页面、脚本、图标、接口、WebSocket 全部位于 `/{entryPath}/` 之下，靠三件事配合——①**构建相对地址**：前端构建 `base: './'`，入口 HTML 引用 `./assets/…`、`./favicon.svg`，按需加载的分包与样式表相对入口脚本自身（`import.meta.url`）解析；②**服务端注入 `<base>`**：下发 `index.html` 时在 `<head>` 开标签后插入 `<base href="/{entryPath}/">`（入口未开启或路径为空时为 `/`），使深链接 `/{entryPath}/sites/12` 下的相对地址也解析到入口路径下；基址来源与 EntryPathGuard 同一状态契约（`EntryPathState` 每请求读取，修改即时生效），**读态失败 fail-closed 标准 404**（与 D-P03 同口径，不带错误基址下发）；`<base>` 值 HTML 转义、`Content-Length` 用注入后长度、HEAD 与 GET 同头（沿 D-P19）；入口 HTML 本就 `no-cache`，基址随配置即时生效；③**前端统一应用基址**：一个辅助函数读页面 `<base href>`（只认以单个 `/` 开头的路径；开发服务器无 `<base>` 时为 `/`），供路由历史基址（`createWebHistory`）、集中请求出口与审计导出的 fetch、终端与日志跟随的 WebSocket 地址、图标、第一轮的面板升级自动重新加载（`location.assign`）统一加前缀；完整地址（`http://…`）与协议相对地址（`//host/…`）不加前缀。**设置页开启 / 重新生成 / 关闭成功后整页跳转到新地址下的设置页**（不在旧基址页面上重读配置——那次请求带旧前缀会被拦），跳转前会话存储记一笔（60s 时效）供新页面补提示与路径展示（PageSpec panel-core v1.4 Card 2）。网关「不带前缀一律 404」语义不变（D-P03），不依赖浏览器 Cookie | 根因取证（d0-clarification-panel-core-entry-path-2026-11-24.md）：入口网关要求一切请求带前缀，而入口 HTML 与前端 210 处接口地址全是根路径写法、构建未配 base、路由基址为 `/`——除入口 HTML 外没有一个请求能通过，开启即白屏；PageSpec 早已声明「一切在入口路径之下、前端相对地址」，实现从未做到。用户拍板方案 A「完整前缀」（安全口径不变、不依赖 Cookie），而非「入口当门 + 签名 Cookie」（会改安全口径且依赖 Cookie）。验收：HTTP 层入口关闭 24/24、开启 32/32；无头 Edge 设置页三动作 16/16、完整走一遍 23/23、升级自动重载 5/5；服务端注入变异 15/15、前端变异 17/17 全被抓到 |
| D-P21 | **配置变更通知钩子扩「安全入口路径变更」（v3.0，A3）**：既有 ConfigChangeHook 契约（v2.0 起承载域名联动，消费方 db-tools）新增 `OnEntryPathChanged(ctx, enabled bool, entryPath string)`——enabled=false 表示入口路径已关闭（entryPath 为库中保留值，消费方以 enabled 为准）。**触发点三处，均在配置事务提交之后**：① config/update 携带 entryPathEnabled 且发生 0→1 / 1→0 翻转（含开启时自动生成路径）；② config/regenerate-entry-path；③ CLI entrypath regen/off（同一 service 层，但 CLI 为独立进程、进程内无观察者注册，实际不触发——依赖消费方惰性校正与启动自愈，见 api-db-tools.md D-27）。调用语义沿 D-20：进程内同步、逐观察者 recover 隔离 + slog、**钩子失败不阻断配置变更**（配置权威已提交）；载荷为通知信息，消费方以 PanelAccess 实时读为准。通知本身不落审计（随入口路径变更既有动作码）；无持久化、面板重启不重放 | v0.7 D0 A3：工具访问配置中写有入口路径（gating 回环 URL / SignonURL / signon 回调），变更后须自动重烘焙而非卸载重装；与域名联动为同一决策的两面（消费方契约见 api-db-tools.md D-27）。取证：confighook.go:19 此前仅 OnBindDomainChanged；**v3.2 现状注记**：钩子本体（OnEntryPathChanged 的提供与触发）为 v0.7 待实现项；消费面已随 api-db-tools.md v1.9 D-27 收窄（用户裁定：回环地址改用不带入口前缀的规范路径、不再随入口变化——入口变更时钩子只需驱动 phpMyAdmin SignonURL 重写与旧装机回环地址迁移） |
| D-P22 | **内部端点豁免——提供方登记与收口（v3.0，兑现 api-db-tools.md D-21 需求，S-07）**：EntryPathHandler 与 HostGuard 对内部回环通道前缀 `INTERNAL_EXEMPT_PREFIXES = {"/dbtool/gate/", "/dbtool/signon/"}`（编译期常量最小化集合，落点 middleware/hostguard.go:26）前置直通：① HostGuard——规范路径命中前缀即不做 Host 校验；② EntryPathHandler——未携前缀但路径直接命中前缀者直通（防御性兜底），携当前生效入口前缀者沿既有剥前缀语义放行；③ **收口（v3.0 新增）**：形如 `/{任意首段}/dbtool/gate/…`、`/{任意首段}/dbtool/signon/…` 的嵌套路径，当该首段 ≠ 当前生效的入口路径（含入口路径已关闭的情形）一律**标准 404**，不得落入 SPA 页面兜底。豁免的是入口路径/Host 校验而非鉴权：内部端点自身防护链（回环源校验 + 内部秘密头 + 会话/令牌校验）全量不变；非内部路径强校验与读态失败 fail-closed 不变 | 取证（设计复核）：EntryPathHandler 在入口路径关闭时对一切路径直通且不改写（entrypath.go:47），带旧入口前缀的 gate 子请求（依赖方配置滞后窗口，如 `dougong entrypath off` 之后）会落到 NoRoute 的 SPA 兜底得到 200（server.go serveSPA 非模块前缀回 index.html）——nginx auth_request 视 2xx 为放行，访问校验被绕过；收口后该窗口内为 404 → 工具 500（拒绝而非放开），依赖方同步机制见 D-P21 与 api-db-tools.md D-27。既有回归 internal_exempt_test.go 已锚定「入口开启 + 错携前缀 → 404」，收口补齐「入口关闭 + 携带前缀」一态；**v3.2 现状注记**：③ 收口规则已随安全补丁 **v0.6.11 落码（提交 d6bd7f0）**，①② 豁免集合为既有实现；v0.7 本轮待实现仅剩 D-P21 钩子与本节的提供方登记。db-tools 自 v1.9 起回环地址改用不带入口前缀的规范路径（走本豁免，入口开启/关闭均可达）；带旧入口前缀的回环形态仅见于未迁移装机，迁移完成前按 ③ 拒绝 |
| D-P23 | **会话时长设置（v3.0，B6）**：新接口 `POST /panel/config/update-session`（admin+CSRF），req=`{absoluteTimeout:int64 秒, idleTimeout:int64 秒}`，两项必填、整体替换（跨字段校验须成对）。校验：`60s ≤ idleTimeout ≤ absoluteTimeout ≤ 30d`（越界或倒置 → AUTH_012 fields 逐项提示）。**环境变量锁定态**：服务启动时若 DOUGONG_SESSION_ABSOLUTE_TIMEOUT / DOUGONG_SESSION_IDLE_TIMEOUT 任一被设置（env 覆盖配置文件，config.go overrideByEnv），写入口拒绝（PANEL_013，data.lockedBy 列出被环境变量接管的项），detail 下发 `session.lockedByEnv=true` 供页面禁用输入并说明原因。**写配置文件**：只改写 session.absolute_timeout / session.idle_timeout 两键（time.Duration 字符串形态，如 `"12h0m0s"`），其余键原样保留；文件不存在则创建仅含 session 节的最小 JSON；**原子写**（同目录临时文件 → rename），任一步失败整体失败（PANEL_014，data.reason；配置文件保持原值，不留半写）。**生效口径**：配置文件仅在服务启动时读取，故**需重启生效**——detail.session 同时下发运行中生效值（absoluteTimeout/idleTimeout，语义不变）与 `pending`（配置文件值；与运行值一致或文件不存在时为 null）与 `effectMode:"restart_required"`；运行值取自进程启动时的会话策略，文件值每次请求实时读配置文件（小文件单次解析）。**对已签发会话的影响（v3.3，Gate 1 W-08；业务规则权威见 api-account-auth.md v2.3 I-11/3.4）**：会话绝对时长按「当前配置」对已签发会话做上限约束——生效到期 = min(签发时算定的到期时间, 签发时间 + 当前配置的绝对时长)；调小时长后，重启面板时已超出新时长的会话即失效（配置随启动读入）；调大时长不延长已签发的会话；空闲时限每次请求按当前配置重算（滑动语义不变）。**装配**：main 在 config.Load 后经新增选项把配置文件路径与「环境变量是否接管会话键」标记注入 panel-core Service（既有 WithSessionPolicy 只传时长，不含路径），测试注入替身文件。审计 `panel_session_timeout_changed`（change，object_type=panel_config，detail={field,before,after}[]）。**保存顺序与补偿**：①读原文件内容留存 → ②原子写新内容 → ③追加审计；③失败则用①的原内容原子回写（恢复原状）并返回错误——保持「改了必有记录」（I-05 精神；文件与库无法同事务，以补偿代替回滚），回写亦败时记错误日志并如实返回；库内仅追加审计行，不触碰 panel_config/panel_cert。**不并入 config/update**：库事务与文件写入原子性不同、且 update 响应为库视图——独立接口使两类载体边界清晰 | v0.7 D0 B6：设置页会话时长可编辑、按人类可读单位换算展示，重启生效如实标注；载体=配置文件（D-10，ADR-019）。范围上下限防误填（过短致频繁掉线、过长致会话近乎永久）；环境变量锁定态必须如实呈现（否则保存后重启仍不生效而用户无从得知）；秒为单位与既有 detail.session int64 秒口径一致，易读单位换算归前端 |
| D-P24 | **接口访问频次管控中间件（v3.0，E1，S-70）**：net/http 包装器 RateLimitHandler，与 Entry/Host 同层、位于二者之后（EntryPathGuard → HostGuard → **RateLimit** → 引擎中间件链），只看到已通过入口/域名校验的规范路径。①**分桶**：`global` 桶——全部计入的请求；`auth` 桶——认证入口集合（编译期常量 AUTH_RATE_LIMIT_PATHS：POST /auth/session/login、/auth/session/totp-verify、/auth/session/passkey-verify、/auth/webauthn/login-begin、/auth/webauthn/login-finish、/auth/session/recovery-login），访问认证入口**同时消耗 global 与 auth 两桶**，任一耗尽即拒绝；②**算法**：按（桶, 来源地址）的令牌桶，容量=每分钟阈值，匀速回填（阈值/60 每秒），首次访问桶满（容纳一次页面加载突发）；阈值不允许为 0（不提供关闭）；③**不计入**：内部回环通道（INTERNAL_EXEMPT_PREFIXES，同 D-P22）；页面与静态文件——规范路径以 `/assets/` 开头的哈希资源，及非模块前缀的 GET/HEAD 页面导航（SPA 入口文档）；被入口/域名网关以 404 拒绝的请求（未到达本中间件）。模块前缀下的一切请求（含未命中路由的 404 包络）计入 global；④**WebSocket**：仅握手 HTTP 请求计一次（terminal 路径计入 global），升级后的帧不经 HTTP 不计；连接数与空闲时限归 terminal（ADR-023）；⑤**超限响应**：**HTTP 429** + 头 `Retry-After: <秒>`（向上取整，≥1）+ 包络 `{code:"RATE_LIMITED", message:"请求过于频繁，请稍后再试", data:{retryAfterSeconds:int, scope:"global"\|"auth"}}`——429 为面板业务响应中唯一的非 200 状态（前端拦截器按包络 code 分流不受影响；状态码与 Retry-After 供 curl/网关等非前端客户端）；⑥**内存**：桶表项按（桶, 来源地址）存储，空闲 10 分钟回收，跟踪来源地址上限 10000/桶（超限淘汰最久未活跃项），进程重启清零，估算 ≤ 约 2MB（计入 N1 <60MB 预算）；⑦**留痕**：拒绝事件 slog.Warn（来源地址、桶、路径前缀，不含请求体），不落 audit_log（沿 gating 拒绝口径，防写放大）；⑧**配置**：`ratelimit.global_per_minute`（默认 600）/ `ratelimit.auth_per_minute`（默认 20），启动期读取一次、重启生效，取值范围 1..1,000,000，非法即启动失败；页面不可修改（prd OUT-9），detail.rateLimit 只读透传 | v0.7 D0 E1：全局较宽阈值 + 认证接口更严阈值，阈值在配置文件，内部回环端点豁免（取证：全仓无限流实现，D0 §0）。认证入口单列更严桶：登录的慢哈希比对与 passkey 断言验证单次成本高，且口令猜测不以「全部接口」频次为限；静态文件不计入：单次页面加载可突发数十个哈希资源请求，内嵌文件服务零库访问，计入只会制造误拒；网关已 404 的请求不计入：已在业务前被拒、零业务开销 |
| D-P25 | **来源地址解析与可信代理（v3.0，E1；v3.2 按用户裁决修订键名与默认值）**：全站唯一的来源地址解析口径 = gin `Context.ClientIP()`，可信代理由**配置文件顶层键 `trusted_proxies`**（CIDR/IP 列表；**v3.2 起不再位于 ratelimit 命名空间下**——该值同时决定限流分桶、登录锁定计数、审计来源、终端来源记录的取值，属全站口径而非仅限流）配置，环境变量 `DOUGONG_TRUSTED_PROXIES`（逗号分隔）可覆盖；**默认 ["127.0.0.1", "::1"]（默认信任本机回环地址）**——服务启动时 `engine.SetTrustedProxies(列表)`（空列表=不信任任何转发头，ClientIP 退回 TCP 对端地址），且 RemoteIPHeaders 仅保留 `X-Forwarded-For`（移除 gin 默认一并采信的 X-Real-IP）。规则：①对端地址不在可信代理列表 → 直接取对端地址，忽略一切转发头（来访方自填的 X-Forwarded-For 无效）；②对端在列表内 → 解析 X-Forwarded-For（**代码对齐订正（2026-12-01，A-P29）**：判定逐字语义以 gin validateHeader 为口径——XFF 缺失**或链上任一项非法**〔一项非法=整头无效退对端，原写「全部非法」才回退与 gin 语义不符〕→ 取对端地址；有效时全部条目均为可信代理则取最左一项），**自右向左**跳过仍属可信代理的地址，取首个非可信的地址为来源；③X-Real-IP / CF-Connecting-IP / Forwarded / True-Client-IP 等其它头**一律不采信**（CDN 回源时其追加的 XFF 同样覆盖）；④**信任只来自配置、无隐式可信**——回环地址的信任以默认值表达（同机反向代理形态开箱即用：其透传的 X-Forwarded-For 被采信），清空列表即回到不信任任何转发头；**不内置任何 CDN 回源地址段**（用户裁定：手工登记——面板域名经 CDN 代理回源时，由操作者按服务商公布信息在配置文件登记其回源地址范围并随其调整；安装脚本不预置，配置文件默认即可）。面板经其他代理访问而未登记时，所有访问者合并计为代理地址（如实呈现，detail.rateLimit.clientIp 展示本次访问识别结果供管理员核对）。**消费面同采**：限流分桶键（D-P24）、account-auth 会话来源记录与登录审计 sourceIp、terminal 连接来源、firewall 名单规则的来源地址判定（批5 登记，其 D-16 经本口径取数）、请求访问日志。配置仅在配置文件修改（或环境变量覆盖）、重启生效 | v0.7 D0 E1：面板可能经 nginx / Cloudflare 回源，不能盲信可伪造的 X-Forwarded-For，给出保守规则并可配置可信代理；右起跳过可信代理为通用算法（防最左伪造）；取证：engine 沿 gin v1.10 默认 trustedProxies 0.0.0.0/0 与 ::/0（信任全部对端）且 c.ClientIP() 为 account-auth/terminal/请求日志共用（auth/handler.go:403、terminal/handler.go:56、middleware/requestlog.go:22），来源地址此前可被来访方伪造；**v3.2 用户裁决**：默认信任本机回环地址、其余手工登记、不内置 CDN 地址范围（prd 待对齐-9 关闭）；键名迁出 ratelimit 命名空间——该值的作用面是全站来源地址口径 |
| D-P26 | **面板证书与绑定域名的一致性治理（v3.4，F1~F5/F7；输入 d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md）**：①**识别不自动申请**——bindDomain 变更不触碰 panel_cert 与 https_mode（既有语义，UpdateConfig 不联动），一致性问题以读时派生呈现：cert/status 与证书摘要下发 `domainMismatch`（判定=证书 SAN 不包含当前 bind_domain；**无绑定域名视为相符**）与证书实际覆盖域名 `certDomains`（解析自证书 SAN），不自动为新域名申请证书（新域名解析/nginx 未就绪时必败且消耗 CA 配额），由「为当前域名申请」显式触发；②**申请防重按域名**——cert/request 的 PANEL_011 防重条件由「存在 valid/expiring_soon 的 ACME 证书」修订为「存在 valid/expiring_soon **且 SAN 覆盖当前 bind_domain** 的 ACME 证书」；域名不符时放行（替换式重新签发，沿 I-P10 单行替换语义）——修复换域名后申请被「已有有效的 ACME 证书」误拒（D0 P2/R2）；③**安装/解除**——`POST /panel/cert/deploy {certId}`：site-mgmt 证书表中 valid/expiring_soon 且域名覆盖当前绑定域名的证书可安装到面板（经 site-mgmt OHS 读取证书行与材料〔只读不改写，imported 源站文件不动同其 I-04〕，panel_cert **整行替换**、source 随证书行 acme→acme / imported→imported、https_mode 联动，同事务审计 panel_cert_deployed；证书不存在复用 site-mgmt CERT_001，不可用/域名不覆盖 → 新增 PANEL_015，data={certDomains, bindDomain}）；`POST /panel/cert/detach`：删除 panel_cert 行并置 https_mode=off（**一律 off 不自动降自签**——自签仍令浏览器告警，用户更难判断状态；证书表行不动，两张表无外键关系；同事务审计 panel_cert_detached；响应 {httpsMode:"off", restartRequired}）；两者均 admin+CSRF；④**续期跳过**——自动续期调度（4.1.3）对域名不符的 acme 证书不发起（避免继续给旧域名续期），不符态由 domainMismatch 呈现并引导显式申请；⑤**生效口径与提示**——https_mode 切换=配置即时保存、监听随重启生效（A-P3）：detail.https +bootMode/restartPending（启动时模式与「当前配置 ≠ 启动时模式」），detach 响应 restartRequired 如实下发；⑥**指纹供给**——panel_cert 当前证书对外提供指纹（证书 DER 的 SHA-256，进程内 OHS PanelCertFingerprinter 供 site-mgmt cert/list 逐行比对得「已安装到面板」，不新增持久化列）。**零迁移**（panel_cert/panel_config 结构不变、不新增列） | 换域名后面板继续用旧域名证书且无自救通道的缺陷修复（D0 P1~P5，根因 R1~R5）：识别与显式申请分离（不自动外呼，R-09 例外语义与 cert/request 既有判定一致）；替换式申请沿 panel_cert 单行替换不变量（I-P10）；解除置 off 为用户裁定（自签降级会让浏览器继续告警）；监听随重启生效为 A-P3 既有裁定，本轮补齐如实告知的三处呈现（detail 字段/设置页常驻提示/CLI info 实际监听） |
| D-P27 | **界面语言按账号偏好（v3.7；输入 d0-clarification-v080-r2-2026-12-19.md §1）**：①**支持语言** zh-CN（默认）/ en-US；②**账号偏好**存 user_pref（user_id + pref_key=`panel.lang`，value=zh-CN\|en-US）——与外观 `panel.theme` 同一张表、同一读写契约（store/monitoring.PrefRepo）；无记录/值损坏=未选（explicit=false）；③**有效语言** = 账号偏好（合法）→ 面板全局 `panel_config.lang` → zh-CN；④新增两接口（两角色，沿 appearance 先例）：GET /panel/language/get → `{lang, explicit, default}`；POST /panel/language/update `{lang}`（CSRF；非法值 AUTH_012 fields〔field=lang〕；写成功即返回同形视图；不写审计）；⑤**panel_config.lang** 语义为面板级默认：未登录页面（登录、初始化向导）与尚无账号偏好的账号取它；supported 扩为 [zh-CN, en-US]（PANEL_006 拒绝其余取值）；⑥**后端错误文案语言**：已登录请求按账号偏好（解析规则见 api-account-auth.md v2.7 §3.4「错误消息语言」），未登录请求按 panel_config.lang；⑦前端 i18n 与入口归 PageSpec panel-core v1.11。**零 DDL 零迁移**（user_pref 表迁移 028 既建，复用） | 用户 2026-12-19 拍板：按账号偏好（与明暗切换同机制）；v0.8 D0 原「全局面板配置」方案作废；全局面板语言保留为未登录页与默认值 |
| D-P28 | **外观偏好（明暗模式 + 配色主题）与路径统一（v3.7 补登；输入 d0-clarification-v080-r2-2026-12-19.md §3、visual-theme-reskin-2026-12-19.md v2.0；W-01/W-02）**：v0.8 引入的 `GET /panel/appearance` 与 `POST /panel/appearance/update` 此前只在 PageSpec 记录、api 文档缺失且 GET 为两段式——本轮补登并把 GET 统一为三段式 `GET /panel/appearance/get`（POST 路径不变）。两接口两角色可调（改自己的偏好，沿 v1.10 外观先例；不写审计）。`GET /panel/appearance/get` → `{theme:"system"\|"light"\|"dark", explicit:boolean, palette:"wood"\|"indigo"\|"bright", paletteExplicit:boolean}`：theme=明暗模式（user_pref `panel.theme`，无记录/损坏→system 且 explicit=false）；palette=配色主题（user_pref `panel.palette`，无记录/损坏→**indigo（预装默认）**且 paletteExplicit=false）。`POST /panel/appearance/update` req=`{theme?, palette?}`（至少一项；theme ∈ system/light/dark、palette ∈ wood/indigo/bright，非法 → AUTH_012 fields〔field=theme/palette〕；未提供项不变；成功返回与 GET 同形、被改项 explicit/paletteExplicit=true）。三主题令牌与切换口径见 visual-theme-reskin-2026-12-19.md v2.0（3 主题 × 暗/亮 6 套令牌；默认 indigo）；前端入口归 PageSpec panel-core v1.11 | 用户 2026-12-19：三套主题全部开放切换、预装 B（indigo）；W-01/W-02 用户确认本轮一起修（路径统一三段式 + 补 api 文档） |

### 1.4 领域对象总览

| 聚合根 | 域内对象/值对象 | 子流程 | 关联领域对象 |
|--------|---------------|--------|-------------|
| panel_config（主数据类，配置单例） | HTTPS 证书（1:1 实体，来源 self_signed/imported/acme）、配置生效分类（域级策略值对象） | 面板证书自动续期任务（1，ADR-029，4.1.3） | 无（跨域协作均为 OHS 消费：审计写入；配置文件读取：会话策略载体（v3.0 起兼写会话时长两键）；site-mgmt ACME 签发通道与 nginx 安全写回：面板证书，不持有 certificate 聚合根 ID） |

过程数据（不入库、不建接口对象）：版本比对结果（P2/P7，触发时计算即返回）、菜单树（P2，构建期登记派生）、「待重启」标识（P2，由生效分类与落库值对比派生）、**会话时长待生效值（P2，v3.0：配置文件值 ≠ 运行值时派生）、配置变更通知载荷（P5，v3.0：进程内事件载荷，不持久化）、访问频次计数（P7，v3.0：按来源地址的内存态令牌桶，重启清零）**。

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| account-auth | 消费 + 被依赖 | 遵奉者：Cookie+CSRF/RBAC 中间件链（InitGuard→AuthRequired→CsrfGuard→RoleRequired，本模块 EntryPathGuard/HostGuard/RateLimit 置于其前）；OHS：`AuditService.Record`（配置/证书变更审计，R-03）；internal/config 会话键为其会话策略载体（D-10）——本域下发运行值与待生效值、并经 update-session 写配置文件（v3.0，D-P23；策略业务规则仍归其会话服务）；CLI reset-password/rename-user/disable-2fa 复用其账户与第二因子业务（HTTP 同源逻辑与审计常量，进程内调用——OHS 方法签名待其文档登记，5.1 消费预告，v2.1/ADR-030）。**v3.0 被依赖**：①认证入口受本模块访问频次更严桶保护（D-P24，超限拒绝在其登录业务之前发生）；②其会话来源记录与登录审计的 sourceIp 同采本模块来源地址解析口径（D-P25） |
| site-mgmt | 消费（OHS） | **跨模块消费契约（ADR-029，与 D1 被依赖登记对应 api-site-mgmt.md 1.5/5.1 v1.1）**：面板证书 ACME 签发/续期复用其 AcmeGateway（4.1.5 ACL）与 nginx 安全写回 WritePipeline/NginxGateway（4.2.5）——HTTP-01 挑战 location 临时注入/撤除走 R-06 四步；不新增独立 80 端口监听；ACME 账户密钥与 CA 目录复用其载体（D-P13）；契约要点见 5.1 消费表；**v3.1：+消费配置加载结论（IncludeDetector——已加载文件集合与 FileLoaded 判定，api-site-mgmt.md v3.1 D-22/5.1「ManagedWriteDir / IncludeDetector 结论」行的 panel-core 侧登记）：HTTP-01 验证入口注入候选限定为已被 nginx 加载的文件（D-P15）** |
| ACME CA（经 site-mgmt ACL 间接） | 间接外呼（受限） | 面板不直连 CA、不自建 ACL；R-09 例外语义同 site-mgmt ACME 判定（用户主动申请/续期调度，D-P13）；外部 ACME 概念经 AcmeGateway 翻译为止于证书产物（防腐层归 site-mgmt） |
| 全部业务模块 | 被依赖 | 构建期：ModuleMenuRegistry 挂载登记（菜单树单一数据源，D-P07）；运行期：EntryPathGuard 全局入口拦截 + HostGuard 域名绑定强校验（AA 附录B 契约，D-P16）+ **访问频次管控（全局限流，v3.0，D-P24）与来源地址解析口径（D-P25）** |
| **db-tools（v3.0 登记）** | 被依赖 | ①**配置变更通知钩子**（D-P21 + 既有域名联动 D-20）：bindDomain / 安全入口路径变更成功后进程内告知，db-tools 刷新自动落地块与工具访问配置中烘焙的入口路径（契约见 5.1，消费方期望见 api-db-tools.md 4.1.5/D-27）；②**内部端点豁免**（D-P22）：/dbtool/gate/、/dbtool/signon/ 两前缀不受入口路径/Host 校验与访问频次管控限制（鉴权防护链不变）；③PanelAccess 进程内读契约（既有，toolaccess.go） |
| 版本源（外部） | 消费（受限） | 仅 update_check=1 且显式触发时单次外呼（I-P05）；ACL 适配器隔离源格式——**默认适配器 GitHubReleaseSource 读开源发布仓 Releases 最新版本标签（D-P09，v0.6.2 落地）** |
| install.sh / systemd | 部署契约（非接口） | 脚本每行可读（ADR-009）；unit 生成与开机自启（FR-01/02）；启动绑定参数读 panel_config（D-P02）；CLI service 子命令经 systemctl 参数数组治理 dougong.service（R-08，v2.1/ADR-030）；CLI visit-urls 供安装脚本收尾打印访问话术（v2.5） |

## 2. 跨聚合根设计（单聚合根声明）

### 2.1 聚合根关系图

```
panel_config (panel_config, 单行 id=1)
    │ 1:1
    └─ HTTPS 证书 (panel_cert, 单行 id=1；自签/导入/acme 共用一行，替换式更新)
配置生效分类（值对象，域级策略：需重启项={listen.*}，即时项=其余）
```

### 2.2 跨聚合根不变量

单聚合根模块，无跨聚合根不变量；聚合内不变量见 4.1.1（I-P01~I-P08）。跨域约束：未初始化前 `/panel/*` 不可达——由 account-auth InitGuard（I-01）在 EntryPathGuard 之后拦截，本模块不重复实现。v3.0：会话时长为配置文件项（非聚合内对象），其原子性为「单文件原子写 + 审计追加失败补偿回写」（D-P23）。

### 2.3 跨聚合根编排

无跨聚合根编排。配置保存为 panel_config 单聚合原子事务 + 同事务审计写入（AuditService.Record，I-05 同事务语义）；证书切换与配置更新为两个接口协作的顺序操作（先 upload-certificate 后 update httpsMode），无独立流程聚合；面板证书 ACME 申请/续期为单动作同步接口（cert/request、cert/retry-renewal），挑战注入→签发→撤除的编排（D-P15）在服务层 PanelCertAcmeService 内完成，亦无独立流程聚合（子流程形态见 4.1.3）。**v3.0 两点**：①配置变更通知（D-P21）在配置事务提交**之后**同步触发，不在事务内、不参与回滚；②会话时长保存（D-P23）为「配置文件原子写 → 审计追加（失败补偿回写）」，无库内业务变更。

## 3. 应用/基础设施层设计

### 3.1 接口规范

| 项 | 规范 |
|----|------|
| 路径格式 | `/panel/{resource}/{action}` 三段式；资源=config/menu/system/cert（v3.0 config 资源 +update-session 动作） |
| 入口前缀 | 开启安全入口后，实际访问路径 = `/{entryPath}` + 本文档路径（前缀由 EntryPathGuard 校验，接口文档一律省略前缀描述）；绑定域名后 Host 头须匹配 bind_domain（HostGuard 校验，D-P16） |
| HTTP 方法 | 读=GET，写=POST（面板内部契约，同 api-account-auth.md D-07） |
| 响应格式 | `{"code": 0, "message": "ok", "data": {...}}`；code=0 成功，非 0 见 3.4 错误码；**例外（v3.0）**：访问频次超限为 HTTP 429 + 包络 `RATE_LIMITED` + `Retry-After` 头（D-P24，面板业务响应中唯一的非 200 状态） |
| 时间格式 | ISO-8601 UTC（公共约定） |
| 认证 | HttpOnly Cookie `dg_session`（account-auth 签发，本模块只消费校验结果）；全部接口要求会话（D-P11） |
| CSRF | 变更类（POST）须带 `X-CSRF-Token` 头（R-02）；GET 豁免 |
| 中间件链 | **EntryPathGuard（本模块，全局第一环，D-P03）** → **HostGuard（本模块，域名绑定强校验，D-P16）** → **RateLimit（本模块，访问频次管控，v3.0 D-P24；内部回环通道与页面静态文件豁免）** → InitGuard → AuthRequired → CsrfGuard（POST）→ RoleRequired（按接口）——后四者归 account-auth（api-account-auth.md 3.1），顺序固定；三网关均为包裹在 gin 引擎之外的 net/http 包装器 |
| 来源地址 | 全站唯一解析口径 gin `Context.ClientIP()`，可信代理=配置文件顶层 `trusted_proxies`（v3.2 修订键名；默认 ["127.0.0.1", "::1"]——信任本机回环地址；v3.0 D-P25） |
| 用户类型标注 | 每接口标注：admin / admin+readonly（全可看，ADR-018）；无公开接口 |
| CLI 通道（非 HTTP） | `dougong` 子命令族与交互式管理菜单契约见 4.1.4「CLI 入口」（ADR-030，D-P17）；**不经上表中间件链**——服务器终端本地通道，权限=终端系统权限而非面板会话/角色；交互终端裸 `dougong`=管理菜单，非交互裸 `dougong`=启动服务 |

### 3.2 依赖与约束

| 依赖 | 类型 | 约束 |
|------|------|------|
| account-auth 中间件链 | 框架契约 | EntryPathGuard/HostGuard/RateLimit 置于其前；本模块不自行解析会话/角色，消费中间件注入的 operator 上下文 |
| SQLite (modernc.org/sqlite) | 存储 | panel_config/panel_cert 单行表；配置保存与审计写入同事务（I-05 语义）；v3.0 会话时长保存仅追加审计行（文件写入补偿回写，D-P23） |
| internal/config（配置文件） | 配置载体 | 会话键 session.absolute_timeout/idle_timeout：启动时读入运行策略（account-auth D-10）；v3.0 起本模块经 update-session 写该两键（只改两键、原子写、重启生效，D-P23）；环境变量 DOUGONG_SESSION_* 覆盖时为锁定态（PANEL_013）。访问频次上限 ratelimit.* 与可信代理（顶层键 trusted_proxies，v3.2 起；环境变量 DOUGONG_TRUSTED_PROXIES 可覆盖）：启动期读取校验一次、重启生效，无写接口（D-P24/D-P25）。监听启动值不走此文件——从 panel_config 表读（D-P02） |
| gin 引擎可信代理配置 | 框架契约（v3.0） | 启动装配时 `engine.SetTrustedProxies(trusted_proxies)`（顶层配置键，v3.2 键名）、RemoteIPHeaders 仅留 X-Forwarded-For（D-P25）；account-auth/terminal/请求日志经 `c.ClientIP()` 同采 |
| site-mgmt AcmeGateway + nginx 安全写回（WritePipeline/NginxGateway） | 进程内 OHS 消费 | 面板证书 ACME 签发/续期唯一通道（D-P13）：AcmeGateway.Issue/Renew（lego ACL，≤ACME_TIMEOUT=120s 同步）+ 挑战 location 注入/撤除经 WritePipeline R-06 四步（D-P15 落点）；契约见 api-site-mgmt.md 4.1.5/4.2.5、被依赖登记 1.5/5.1（v1.1）；具体装配（接口注入 vs 适配器直连）归 B 阶段；**v3.1：+配置加载结论消费（IncludeDetector，api-site-mgmt.md v3.1 D-22/5.1）——挑战注入候选限定于已被 nginx 加载的文件（D-P15）；只读结论、不写主配置** |
| crypto/x509 + crypto/tls | 证书 | PEM 解析、配对校验、自签生成（标准库）；TLS GetCertificate 回调热读取（D-P06） |
| 版本源 HTTP 客户端 | 外呼（受限） | 双重门控（I-P05）；单次触发单次请求，无自动重试（R-09）；默认适配器 GitHubReleaseSource（GET api.github.com/repos/{repo}/releases/latest 取 tag_name，v0.6.2 落地，D-P09）；超时上限 UpdateCheckTimeout=10s（编译期常量） |

### 3.3 权限模型

角色：admin / readonly（panel_role 固定枚举，消费 account-auth RoleRequired 判定）。

**接口权限矩阵**：

| 接口 | admin | readonly | CSRF |
|------|-------|----------|------|
| GET /panel/config/detail | ✓ | ✓（全可看，含安全入口路径值——FL 附录B 决策） | — |
| POST /panel/config/update | ✓ | ✗（AUTH_008） | ✓ |
| POST /panel/config/update-session（v3.0） | ✓ | ✗（AUTH_008） | ✓ |
| POST /panel/config/regenerate-entry-path | ✓ | ✗（AUTH_008） | ✓ |
| POST /panel/config/upload-certificate | ✓ | ✗（AUTH_008） | ✓ |
| GET /panel/cert/status | ✓ | ✓（证书状态与 ACME 概要可看，ADR-018） | — |
| POST /panel/cert/request | ✓ | ✗（AUTH_008） | ✓ |
| POST /panel/cert/retry-renewal | ✓ | ✗（AUTH_008，外呼动作从紧，同 update-check 先例） | ✓ |
| POST /panel/cert/deploy（v3.4） | ✓ | ✗（AUTH_008） | ✓ |
| POST /panel/cert/detach（v3.4） | ✓ | ✗（AUTH_008） | ✓ |
| GET /panel/language/get（v3.7） | ✓ | ✓（改自己的语言偏好） | — |
| POST /panel/language/update（v3.7） | ✓ | ✓（两角色改自己的语言偏好，沿外观先例） | ✓ |
| GET /panel/appearance/get（v0.8 引入；v3.7 路径统一与补登） | ✓ | ✓（改自己的外观偏好） | — |
| POST /panel/appearance/update（v0.8 引入；v3.7 补登） | ✓ | ✓（两角色改自己的外观偏好） | ✓ |
| GET /panel/menu/list | ✓（全量） | ✓（服务端过滤为查看类） | — |
| GET /panel/system/version | ✓ | ✓ | — |
| POST /panel/system/update-check | ✓ | ✗（AUTH_008，从紧：外呼动作 PRD 推导） | ✓ |

数据权限规则：无行级隔离（配置单例）；敏感字段脱敏——panel_cert.key_pem 永不下发（I-P06），配置响应仅含证书摘要；bind_domain 值对 readonly 可见（ADR-018 全可看，与 entry_path 同口径）。v3.0：detail 新增的 session 组（含 pending 与 lockedByEnv）与 rateLimit 组（阈值、可信代理名单 trustedProxies、其是否来自环境变量 trustedProxiesFromEnv〔v3.2〕、clientIp）对 readonly 全可看（ADR-018；均为非机密的部署参数与本次请求自身的来源地址）；两写入口 update / update-session 均 admin 专属。

### 3.4 公共规范

**错误码**（PANEL_ 前缀为本模块新增；鉴权/CSRF/参数校验复用 account-auth 码族；v3.4 起证书不存在复用 site-mgmt CERT_001——跨模块码族复用沿本表「（复用）」行先例）：

| code | 标识 | HTTP 语义 | 说明 |
|------|------|----------|------|
| 0 | OK | 成功 | — |
| AUTH_001/002/003 | （复用） | 401/403 | 未登录/会话过期/CSRF 失败——中间件归 account-auth |
| AUTH_008 | （复用）FORBIDDEN | 拒绝 | readonly 越界，附边界原因（ADR-018） |
| AUTH_012 | （复用）VALIDATION_FAILED | 参数错误 | data.fields[] 逐字段错误（R-14：端口范围/地址格式/取值枚举；v3.0 起亦承载会话时长范围与倒置校验） |
| PANEL_001 | CUSTOM_ADDRESS_REQUIRED | 参数冲突 | 监听范围为 custom 时必须提供合法监听地址——listen_scope=custom 但 listen_address 缺失或非法（I-P02） |
| PANEL_002 | CERT_INVALID | 参数错误 | 证书解析失败或与私钥不配对，请检查 PEM 内容——证书 PEM 解析失败或证书/私钥不配对（I-P04，R-14） |
| PANEL_003 | CERT_REQUIRED | 状态冲突 | 尚无对应来源的可用证书，请先上传/申请证书——https_mode 切至 imported/acme 但 panel_cert 无对应来源的可用证书行（I-P04；v2.0 扩展 acme 分支，D-P14） |
| PANEL_004 | UPDATE_CHECK_DISABLED | 状态冲突 | 更新检查未开启——update_check=0（默认）时触发检查被拒（I-P05，R-09） |
| PANEL_005 | UPDATE_CHECK_FAILED | 上游失败 | 版本源不可达或清单格式不符；不自动重试（D-P09） |
| PANEL_006 | LANG_NOT_SUPPORTED | 参数错误 | 界面语言取值不受支持（v3.7 起取值域 zh-CN / en-US，I-P08；账号语言偏好接口的非法值走 AUTH_012 fields，本码仅用于 config/update.lang） |
| PANEL_007 | BIND_DOMAIN_REQUIRED | 状态冲突 | 尚未绑定域名，请先在面板设置中绑定域名——cert/request·retry-renewal 前置 bind_domain 未绑定（ACME 域名=bind_domain，D-P12/D-P13，ADR-028） |
| PANEL_008 | NGINX_UNAVAILABLE | 拒绝 | nginx 未检出或 80 端口未监听（data.reason；语义沿 site-mgmt SITE_012 空态先例，D-P15）；**v3.1：+「未被 nginx 加载的 80 端口站点配置」分支**——配置加载结论 ok 且已加载文件内无 80 端口 server 块，reason「未找到已被 nginx 加载的 80 端口站点配置，请检查 nginx 主配置的 include 设置」（D-P15 候选限定；码不变，仅说明扩展） |
| PANEL_009 | ACME_FAILED | 操作失败 | ACME 签发或续期失败（挑战不通/CA 拒绝/超时 ≤ACME_TIMEOUT），data.reason（沿 site-mgmt CERT_004/D-09 口径，不自动无限重试）；续期失败落 panel_cert.last_error（renew_failed 呈现，D-P13） |
| PANEL_010 | ACME_STATE_INVALID | 状态冲突 | 证书当前状态不允许该操作（retry 要求 renew_failed；request 在非 acme 来源行上为替换语义不触发本码），data.currentStatus |
| PANEL_011 | ACME_CERT_EXISTS | 参数冲突 | 已有有效的 ACME 证书，请使用续期功能——已有 source=acme 且推算 valid/expiring_soon 的证书再次申请（沿 site-mgmt D-10 同域名防重先例，防 CA 配额浪费），data.notAfter——续期走 retry-renewal/自动调度 |
| PANEL_012 | INIT_PASSWORD_MISSING | 参数错误 | 未设置 DOUGONG_INIT_PASSWORD 环境变量（新密码仅经环境变量注入，不经命令行参数）——v2.1 新增，ADR-030/D-P17（新密码仅经环境变量注入、不经 argv，同 init 口径；CLI 退出码 2） |
| PANEL_013 | SESSION_ENV_LOCKED | 拒绝 | 会话时长已由服务启动环境变量指定，请在服务环境中修改后重启——update-session 在会话时长被服务启动环境变量接管时拒绝写入（v3.0 新增，D-P23）；data.lockedBy=["absoluteTimeout"\|"idleTimeout"]，提示须在服务环境中修改 |
| PANEL_014 | CONFIG_FILE_WRITE_FAILED | 操作失败 | 会话时长保存失败，配置文件保持原值——update-session 写配置文件失败（读原文件/原子写/审计失败后回写，v3.0 新增，D-P23）；data.reason（如文件不可写、JSON 无法解析），配置文件保持原值 |
| PANEL_015 | CERT_NOT_INSTALLABLE | 状态冲突 | 所选证书无法安装到面板：证书当前不可用（状态非 valid/expiring_soon、证书或私钥材料不可读、配对校验失败），或其覆盖的域名不包含面板当前绑定的域名——cert/deploy 前置校验（v3.4 新增，D-P26/F3）；data={certDomains:string[], bindDomain:string\|null}（**bindDomain 可为 null**——未绑定域名时不产生域名不符态，服务端视为相符）；**前端文案固定两态、单句不依赖 data 两值非空（Gate 1 W-07 订正）**：域名不符（certDomains 不含 bindDomain，仅 bindDomain 非空时出现）→「证书不适用于当前绑定的域名」（bindDomain 非空时可在 tooltip 补充「证书覆盖 {certDomains}；当前绑定 {bindDomain}」），证书不可用→「证书尚未签发成功或已失效」——用户可见文案说人话，不出现码名与内部术语 |
| CERT_001 | （复用 site-mgmt）CERT_NOT_FOUND | 拒绝 | 证书不存在——cert/deploy 前置：site-mgmt 证书表中无该 certId（v3.4 起跨模块复用其码与语义，沿本表复用 account-auth 码族先例；读取通道为 site-mgmt OHS PanelCertRecordReader，5.1；语义权威 api-site-mgmt.md 3.4 CERT_001） |

> **跨模块公共错误码（v3.0 由本模块定义并声明，供全模块引用；与既有 NOT_FOUND / INTERNAL 同族，定义于 errcode 公共块、不带模块前缀）**：

| code | 标识 | HTTP 语义 | 说明 |
|------|------|----------|------|
| RATE_LIMITED | RATE_LIMITED | **HTTP 429** + `Retry-After` 头 | 访问频次超限（D-P24，v3.0 新增）：由全局中间件直接输出，任何模块的接口均可能返回；包络 `{code:"RATE_LIMITED", message:"请求过于频繁，请稍后再试", data:{retryAfterSeconds:int, scope:"global"\|"auth"}}`；前端统一拦截器按 code 全局提示（登录页对 scope=auth 另作倒计时处理，PageSpec account-auth），各模块页面不单独处理 |

**枚举**（均在 workspace/01-solution/04-business-enum.md 定义；v2.0 增量：https_mode/panel_cert_source 取值扩展、新增 cert_status 引用）：

| 枚举标识 | 取值 | 用途 |
|---------|------|------|
| https_mode | off \| self_signed \| imported \| acme | HTTPS 模式四态（R-10 三态 + v2.0 扩展 acme：ACME 申请成功联动切换，D-P14，ADR-029） |
| listen_scope | all \| localhost \| custom | 监听范围（默认 all=0.0.0.0） |
| panel_cert_source | self_signed \| imported \| acme | 面板证书来源（acme 为 D2 增量扩展，ADR-029） |
| cert_status | pending \| valid \| expiring_soon \| expired \| renew_failed | 面板证书状态**引用**（site-mgmt D2 定稿，ADR-024 六状态语义）：本模块呈现 4 值子集 valid/expiring_soon/renew_failed/expired（同步终态无 pending 停留，D-P13 读时推算；cert/status 响应与 detail 摘要共用） |
| config_effect_mode | immediate \| restart_required | 配置生效方式（D1 AA 附录C：监听 listen.* 为 restart_required；bind_domain 为 immediate；**v3.0：detail.session 组恒为 restart_required**〔配置文件项，D-P23〕；**v3.3 订正（Gate 1 W-01，以 4.1.4 响应结构为准）：detail.rateLimit 组同样含 effectMode 且恒为 restart_required**〔访问频次上限与可信代理均为配置文件项，只读展示、页面无修改入口；原「rateLimit 组无 effectMode 字段」注记与 4.1.4/PageSpec Card 9 矛盾，作废〕；**v3.4 注（A-P3，D-P26）**：HTTPS 模式切换的落库仍为 immediate，但监听的 TLS/明文形态只在启动时决定——「配置已改、监听未变」的待重启态不改用本枚举表达，经 detail.https.bootMode/restartPending 两个新增字段如实呈现） |

布尔约定：entry_path_enabled / update_check 以 INTEGER 0/1 存储（公共布尔约定，同 api-account-auth.md panel_user_totp.enabled）；lang 为字符串，MVP 固定 zh-CN（多语言二期再登记 panel_lang 枚举，prd 待对齐项已注明）。

**业务常量**（审计细粒度动作码，非枚举池条目；category=audit_action.change）：`panel_config_changed`（detail 携带 {field, before, after}[]——v2.0 起 field 可为 bindDomain，值为公开访问名明文记录）/ `panel_cert_updated` / `panel_entry_path_regenerated` / `panel_cert_requested` / `panel_cert_renewed`（source=system 后台动作）/ `panel_cert_renewal_retried`（object_type ∈ panel_config / panel_cert）。域名绑定/解绑经 config/update 落 panel_config_changed（不另设动作码，D-P12）。手动更新检查触发不落审计（PRD FR-16 审计口径：仅开关变更；外呼受开关+显式触发双重约束）。**CLI 写命令动作码全量复用、不新增（v2.1，source=cli，ADR-030/D-P17）**：set-port / entrypath off → panel_config_changed（field=listenPort / entryPathEnabled）；entrypath regen → panel_entry_path_regenerated（脱敏口径同接口）；reset-password → account-auth 常量族 `password_reset`（security，归其契约）；**v2.2 救援扩展：rename-user → `username_changed`（security，source=cli，新增动作码）；unbind-domain → panel_config_changed（field=bindDomain）**；CLI 读命令与服务启停不落审计（prd FR-19 审计列）。**v2.5：disable-2fa → `second_factor_disabled`**。**v3.0 新增动作码 `panel_session_timeout_changed`**（change，source=web，object_type=panel_config，detail={field,before,after}[]，field ∈ absoluteTimeout/idleTimeout，值为秒数整数——update-session 专用，D-P23）。配置变更通知（D-P21）不另设动作码。**v3.4 新增动作码（D-P26，中文释义已同步 api-account-auth.md §3.4 字典，170→173）**：`panel_cert_deployed`（change，object_type=panel_cert，source=web，detail={certId, source, httpsModeBefore, httpsModeAfter}——cert/deploy 安装面板证书）、`panel_cert_detached`（change，object_type=panel_cert，**web/cli 双源共用码**，detail={httpsModeBefore}——HTTP cert/detach 与 CLI cert-detach 解除面板证书）、`panel_https_forced_off`（change，object_type=panel_config，source=cli，detail={httpsModeBefore}——CLI https-off 强制关闭面板 HTTPS，与面板内 https_mode 手动切换落 panel_config_changed 区分）。

**业务常量**（操作参数与阈值，非枚举池条目）：

| 常量 | 值 | 说明 |
|------|-----|------|
| ACME_TIMEOUT | 120s | 面板证书 ACME 签发/续期同步等待上限，超时即失败（D-P13；值沿 site-mgmt D-09 同值先例） |
| CERT_EXPIRING_DAYS | 30 | expiring_soon 推算阈值（D-P13；ADR-024 阈值同值，不可配） |
| ACME_CHALLENGE（面板侧） | http_01（固定） | 面板证书挑战方式固定 HTTP-01（TLS-ALPN/DNS-01 不适用面板场景，ADR-029）；非 acme_challenge 枚举请求参数 |
| UPDATE_CHECK_TIMEOUT（v3.0 登记） | 10s | 更新检查单次外呼超时（编译期常量 UpdateCheckTimeout，consts.go；v0.6.2 随版本源落地） |
| SESSION_TIMEOUT_MIN / SESSION_TIMEOUT_MAX（v3.0） | 60s / 30d（2592000s） | update-session 两项时长的允许范围上下限（D-P23）；另约束 idleTimeout ≤ absoluteTimeout |
| AUTH_RATE_LIMIT_PATHS（v3.0） | /auth/session/login、/auth/session/totp-verify、/auth/session/passkey-verify、/auth/webauthn/login-begin、/auth/webauthn/login-finish、/auth/session/recovery-login（均 POST） | 访问频次更严桶的认证入口集合（D-P24；编译期常量，路径以 account-auth 文档为准——其新增认证入口时须同步本常量） |
| INTERNAL_EXEMPT_PREFIXES（v3.0 登记） | /dbtool/gate/、/dbtool/signon/ | 内部回环通道前缀（D-P22）：入口网关/域名网关/访问频次管控三处豁免共用同一常量 |
| RATE_LIMIT_IDLE_EVICTION / RATE_LIMIT_TRACKED_IPS_MAX（v3.0） | 10min / 10000（每桶） | 访问频次桶表项空闲回收时长与跟踪来源地址上限（D-P24；内存态，重启清零） |

**配置项**：

| 配置 | 载体 | 默认 | 可改 | 说明 |
|------|------|------|------|------|
| session.absolute_timeout / session.idle_timeout | 配置文件 internal/config（D-10） | 12h / 2h | ✓（**v3.0：POST /panel/config/update-session**，D-P23；亦可在配置文件手工修改） | 改后**重启生效**；启动时读入 account-auth 会话策略；环境变量 DOUGONG_SESSION_ABSOLUTE_TIMEOUT / DOUGONG_SESSION_IDLE_TIMEOUT 覆盖时页面锁定（PANEL_013）；写值形态为 time.Duration 字符串（读兼容整数秒） |
| update-check 版本源 | 编译期常量 | GitHubReleaseSource（开源发布仓 `xyztony999/dougong` 的 Releases latest tag_name） | ✗ | **v3.0 订正**：版本源已装配（v0.6.2 落地，main.go `WithVersionSource(&GitHubReleaseSource{})`）；超时 10s 编译期常量；此前「待对齐-1 未锁定」表述作废（prd 待对齐-1 已关闭） |
| ratelimit.global_per_minute（v3.0） | 配置文件 internal/config | 600 | ✓（仅配置文件，重启生效；无接口） | 全部面板接口的每来源地址每分钟上限（D-P24）；取值 1..1,000,000；页面只读展示 |
| ratelimit.auth_per_minute（v3.0） | 配置文件 internal/config | 20 | ✓（仅配置文件，重启生效；无接口） | 认证入口（AUTH_RATE_LIMIT_PATHS）的每来源地址每分钟上限（D-P24）；取值 1..1,000,000 |
| trusted_proxies（v3.0 引入时为 ratelimit.trusted_proxies，**v3.2 改为配置文件顶层键**） | 配置文件 internal/config（JSON 字符串数组）；环境变量 DOUGONG_TRUSTED_PROXIES（逗号分隔）可覆盖 | ["127.0.0.1", "::1"]（默认信任本机回环地址） | ✓（仅配置文件或环境变量，重启生效；无接口） | 可信代理 CIDR/IP 列表（D-P25）：仅当连接对端属列表时采信其 X-Forwarded-For；同机反向代理默认即可信，面板经 CDN 或其他代理回源访问时手工登记其地址范围；**不内置 CDN 地址段、安装脚本不预置**；非法 CIDR/IP 启动失败；清空=不信任任何转发头；页面只读展示生效值（含环境变量覆盖态） |
| listen.*（监听地址/端口） | panel_config 表 | all + 安装时生成随机高位端口 | ✓（POST /panel/config/update，重启生效） | 启动时从表读绑定（D-P02） |
| acme.directory_url | site-mgmt 配置文件（D-09，**复用不另设**） | Let's Encrypt 生产 | ✗（归 site-mgmt 治理） | 面板证书与站点证书经同一 CA 目录签发（D-P13；staging 切换随其配置） |

**他模块配置键汇总登记（v3.1 起；仅登记，权威定义在所属模块文档）**：

| 配置 | 所属模块 | 载体 | 默认 | 可改 | 说明 |
|------|---------|------|------|------|------|
| cron.mongodump_bin | cron-backup | 配置文件 internal/config | "mongodump" | ✓（仅配置文件，重启生效；无接口） | MongoDB 源备份所用 mongodump 二进制（exec.LookPath 解析，可绝对路径）；环境变量 DOUGONG_MONGODUMP_BIN；空值启动校验失败；不自动安装（R-09）；权威定义 api-cron-backup.md 3.4 |
| cron.journalctl_bin | cron-backup | 配置文件 internal/config | "journalctl" | ✓（仅配置文件，重启生效；无接口） | journalctl 二进制（exec.LookPath 解析，可绝对路径）；环境变量 DOUGONG_JOURNALCTL_BIN；空值启动校验失败；**跨模块共用**（cron-backup v2.1 登记：cron 日志尾部读取首选源〔D-04，缺失降级文件源〕，亦供 service-mgmt 服务日志读取通道〔adapter/journalx，api-service-mgmt.md v1.1 D-10〕——同一键同一默认值，改配须两模块一并回归）；权威定义 api-cron-backup.md 3.4（v3.3 补登，Gate 1 W-04） |
| terminal.paste_confirm_lines | terminal | 配置文件 internal/config | 30 | ✓（仅配置文件，重启生效；无接口） | 终端粘贴确认的行数阈值（严格大于触发前端确认框）；须为非负整数，非法启动失败；0=该维度不设限；经终端 ready 帧 limits.pasteConfirm 下发；权威定义 api-terminal.md 3.4 |
| terminal.paste_confirm_chars | terminal | 配置文件 internal/config | 4096 | ✓（仅配置文件，重启生效；无接口） | 终端粘贴确认的字符数阈值（Unicode 码点数，严格大于触发）；校验与下发同上；两键均 0 即关闭确认；权威定义 api-terminal.md 3.4 |

> 汇总登记只记录键名、载体、默认值、生效方式与权威定义出处，不改变各键所属模块的定义与校验；其他模块既有配置键不回溯补登（以各自文档为准）；例外：跨模块共用键随登记方迭代补入（v3.3：+cron.journalctl_bin，cron-backup 与 service-mgmt 共用）。

## 4. 聚合根详细设计

### 4.1 panel_config（主数据类）

#### 4.1.1 领域模型

**表结构组合**：panel_config（主表，单行 id=1）+ panel_cert（1:1 子表，单行 id=1，D-P04）。

**字段清单**：

panel_config：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK CHECK(id=1) | 单例保证（I-P01） |
| listen_scope | TEXT | NOT NULL DEFAULT 'all' CHECK(in all,localhost,custom) | listen_scope |
| listen_address | TEXT | NULL | listen_scope=custom 时的监听地址（I-P02 必填） |
| listen_port | INTEGER | NOT NULL | 监听端口；安装时生成随机高位端口，运行期校验 1024..65535（I-P02）；修改重启生效 |
| entry_path_enabled | INTEGER | NOT NULL DEFAULT 0 | 0/1（R-10 可选开关） |
| entry_path | TEXT | NULL | 安全入口路径值；enabled=1 时必填，随机生成（I-P03），仅经 regenerate 接口变更 |
| bind_domain | TEXT | NULL | 绑定域名（v2.0 新增，ADR-028）：NULL=未绑定（放行全部 Host）；非空时 HostGuard 强校验（I-P09），修改即时生效；唯一写入口=config/update.bindDomain（D-P12） |
| https_mode | TEXT | NOT NULL DEFAULT 'off' CHECK(in off,self_signed,imported,acme) | https_mode 四态（R-10 三态 + v2.0 扩展 acme，D-P14） |
| update_check | INTEGER | NOT NULL DEFAULT 0 | 0/1，默认关（R-09/I-P05） |
| lang | TEXT | NOT NULL DEFAULT 'zh-CN' | 界面语言（v3.7：zh-CN / en-US；面板级默认，I-P08） |
| updated_at | DATETIME | NOT NULL | 最近保存时间 |

panel_cert：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK CHECK(id=1) | 单行；导入/自签/acme 共用一行替换式更新（D-P04） |
| cert_pem | TEXT | NOT NULL | 证书 PEM |
| key_pem | TEXT | NOT NULL | 私钥 PEM；永不下发（I-P06） |
| source | TEXT | NOT NULL CHECK(in self_signed,imported,acme) | panel_cert_source（v2.0 扩展 acme，ADR-029） |
| issuer | TEXT | NULL | 颁发者摘要（自签=面板自身） |
| not_before / not_after | DATETIME | NULL | 有效期摘要（设置页只读展示；acme 态为推算输入，D-P13） |
| last_error | TEXT | NULL | ACME 签发/续期失败原因（v2.0 新增；acme 来源排障，renew_failed 落库态呈现；首次申请失败无行不落库，D-P13） |
| updated_at | DATETIME | NOT NULL | — |

**不变量**（聚合内）：

| 编号 | 不变量 |
|------|--------|
| I-P01 | panel_config 全局单行（id=1，启动时 INSERT OR IGNORE 确保存在，同 init_state 先例） |
| I-P02 | listen_scope=custom ⇔ listen_address 为合法 IP/主机名；listen_port ∈ 1024..65535 |
| I-P03 | entry_path_enabled=1 ⇔ entry_path 匹配 `^[A-Za-z0-9_-]{8,32}$`（生成器输出空间）；修改即时生效 |
| I-P04 | https_mode=imported ⇔ panel_cert 存在且 cert/key 配对（切换时校验，失败 PANEL_002/003 拒绝）；https_mode=acme ⇔ panel_cert.source=acme 且推算未过期（切换/联动时校验，PANEL_003，v2.0 扩展） |
| I-P05 | update_check=0 时一切外呼禁止（R-09）；=1 时仅显式触发产生单次外呼 |
| I-P06 | key_pem 及一切私钥材料永不经任何接口下发；证书仅摘要可见（3.3 脱敏） |
| I-P07 | 配置保存原子（单事务写 panel_config），失败保持原值，不允许半写（PRD N2） |
| I-P08 | lang ∈ {zh-CN, en-US}（v3.7 扩值）；其余取值 PANEL_006 拒绝。panel_config.lang 为面板级默认语言（未登录页面与尚无账号偏好的账号取它）；账号自己的语言偏好存 user_pref 键 panel.lang（zh-CN / en-US；无记录=未选），读时回落 panel_config.lang，两者互不影响 |
| I-P09 | bind_domain 为空 ⇔ 未绑定（放行全部 Host）；非空时请求 Host 头去除可选 `:port` 后与 bind_domain 全等（大小写不敏感）方放行，不匹配（含 IP 直连）一律标准 404 无业务码；校验态读取失败按 fail-closed 拒绝（404）——HostGuard 强校验（D-P12/D-P16，ADR-028） |
| I-P10 | panel_cert 单一行替换式更新（D-P04）：acme 申请成功即 UPSERT（source=acme）并联动 https_mode=acme（D-P14）；acme 状态读时推算（valid/expiring_soon/expired 由 not_after、renew_failed=last_error 非空，D-P13），无独立状态列；ACME 编排（挑战注入→签发→撤除）成败均恢复 nginx 配置原状（R-06 回滚保障） |

**领域服务**：EntryPathGenerator（随机路径，I-P03 字符集）、SelfSignedCertIssuer（自签生成并落库，D-P06）、CertPairValidator（PEM 解析/配对/摘要提取，R-14）、RestartClassifier（生效分类判定，驱动响应内 effectMode 与 pendingRestart）、UpdateCheckService（门控+单次外呼+比对，ACL 适配版本源，D-P09）、HostGuard（Host 强校验判定：I-P09 匹配口径与 fail-closed，D-P16）、PanelCertAcmeService（面板证书 ACME 申请/续期编排：前置校验→挑战 location 注入（D-P15 落点）→AcmeGateway 签发（经 site-mgmt OHS）→撤除→落库/last_error，D-P13）、PanelCertStatusCalculator（acme 状态读时推算，D-P13）、RenewalScheduler（每日后台调度，4.1.3）。**v3.0 新增**：ConfigChangeNotifier（配置变更通知：bindDomain / entryPath 两类事件，配置事务提交后逐观察者同步调用、recover 隔离，D-P21）、SessionConfigWriter（配置文件会话两键读取与原子写、运行值与文件值比对派生 pending，D-P23）、RateLimiter（按（桶, 来源地址）令牌桶、认证入口集合与豁免判定、超限响应，D-P24）、ClientIPResolver 装配（engine 可信代理与 XFF 单头配置，D-P25）。**v3.4 新增**：PanelCertDeployer（证书安装/解除编排：经 site-mgmt OHS 读取证书行与材料 → CertPairValidator 配对校验与域名覆盖判定 → panel_cert 整行替换与 https_mode 联动 / panel_cert 删除与 https_mode 置 off，同事务审计，D-P26）、PanelCertFingerprinter（当前 panel_cert 证书 DER 的 SHA-256 指纹计算，5.1 对 site-mgmt 供给，「已安装到面板」比对数据源，D-P26）。

#### 4.1.2 状态模型

无生命周期状态机（D0 拍板：配置为单例资源）。辨析（prd 第六部分）：https_mode 为模式枚举可任意切换（v2.0 含 acme 四态，ACME 申请成功为唯一自动切换路径，D-P14）、entry_path_enabled/update_check 为布尔开关、bind_domain 为可空配置字段（I-P09 门槛语义，非状态）、「待重启」为派生展示态（落库值 ≠ 进程启动绑定值时成立，重启后消失，不落库）、面板证书 acme 状态为读时推算的简化标注（valid/expiring_soon/expired/renew_failed，沿 ADR-024 语义简化引用，非多实例生命周期状态机，D-P13）——均非状态流转。**v3.0 辨析补充**：会话时长「待重启生效值」为派生展示态（配置文件值 ≠ 运行值时成立，重启后消失，不落库）；访问频次计数为内存态过程数据（按来源地址令牌桶，重启清零，无业务生命周期）；配置变更通知为一次性进程内事件（无中间态、不持久化）——均非状态流转。历史追溯：全部变更经 audit_log（R-03），无配置历史表（PRD N4）。

#### 4.1.3 子流程设计

**面板证书自动续期任务**（v2.0 新增，ADR-029；与 site-mgmt 自动续期任务同构、经跨模块通道执行，I/O 契约对齐 domain-model.md v1.16 第四部分）：

| 项 | 契约 |
|----|------|
| 触发 | 每日后台调度（进程内 cron）；panel_cert.source=acme 且读时推算为 expiring_soon 时发起单次尝试。**v3.4 域名相符前置（D-P26，F7）**：证书 SAN 须包含当前 bind_domain——域名不符（换绑定域名后的旧证书）**不进入临期续期**（避免继续给旧域名续期数月）；不符态不落 last_error（非续期失败），由 cert/status 的 domainMismatch=true 呈现「需处理」并引导「为当前域名申请」（替换式） |
| 输入 | panel_cert（not_after 推算输入）+ panel_config.bind_domain（续期域名——域名变更后续期即按新域名签发，替换式更新 D-P04） |
| 处理 | PanelCertAcmeService 同一通道（cert/retry-renewal 共用）：挑战 location 注入（D-P15）→ AcmeGateway 签发（≤ACME_TIMEOUT=120s，经 site-mgmt OHS）→ 撤除+`nginx -t`（WritePipeline R-06）；成功：not_before/not_after/issuer 回写 + last_error=NULL（推算回 valid）；失败：last_error 落库（renew_failed 呈现） |
| 输出 | panel_cert 证书字段与 last_error；成功/失败均写审计 panel_cert_renewed（change，source=system，R-03） |
| 失败处理 | 不自动重试（等待次日调度或管理员手动 cert/retry-renewal，D-P13 沿 site-mgmt D-09 每日单次口径）；nginx 不可用（PANEL_008 语义）时本次跳过并记 last_error |

#### 4.1.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /panel/config/detail | GET | admin+readonly | 配置单例全量读取（含生效状态与会话透传） |
| /panel/config/update | POST | admin | 配置项部分更新（生效分类判定；含绑定域名 bindDomain，D-P12；入口路径开关/绑定域名变更成功后触发配置变更通知，D-P21） |
| /panel/config/update-session | POST | admin | **v3.0 新增**：会话时长设置（写配置文件、重启生效，D-P23） |
| /panel/config/regenerate-entry-path | POST | admin | 重新生成随机安全入口路径（成功后触发配置变更通知，D-P21） |
| /panel/config/upload-certificate | POST | admin | 导入证书与私钥（PEM） |
| /panel/cert/status | GET | admin+readonly | 面板证书状态视图（来源/推算状态/失败原因/ACME 概要，D-P13） |
| /panel/cert/request | POST | admin | 面板证书 ACME 申请（HTTP-01 经已有 nginx，同步终态，D-P13/D-P15） |
| /panel/cert/retry-renewal | POST | admin | renew_failed 手动重试（进入 4.1.3 同一通道，同步终态） |
| /panel/cert/deploy | POST | admin | **v3.4 新增**：证书表已有证书安装到面板（panel_cert 整行替换 + https_mode 联动，D-P26） |
| /panel/cert/detach | POST | admin | **v3.4 新增**：解除面板证书（删 panel_cert 行 + https_mode=off，D-P26） |
| /panel/menu/list | GET | admin+readonly | 菜单树（按角色过滤） |
| /panel/language/get | GET | admin+readonly | **v3.7 新增**：该账号的界面语言偏好（有效值/是否显式选择/面板默认） |
| /panel/language/update | POST | admin+readonly | **v3.7 新增**：保存该账号的界面语言偏好（zh-CN / en-US；两角色 + CSRF） |
| /panel/appearance/get | GET | admin+readonly | **v0.8 引入、v3.7 补登（路径统一三段式）**：该账号的明暗模式与配色主题（theme/explicit/palette/paletteExplicit） |
| /panel/appearance/update | POST | admin+readonly | **v0.8 引入、v3.7 补登**：保存该账号的明暗模式与配色主题（theme?/palette?；两角色 + CSRF） |
| /panel/system/version | GET | admin+readonly | 版本与构建信息 |
| /panel/system/update-check | POST | admin | 手动触发一次版本检查 |

**机制型能力（无独立接口）**：FR-07 首访 HTTPS 建议——前端以请求 scheme 对比 detail.https.mode 派生提示，无接口；FR-08 布局与路由骨架——构建期路由，无接口；FR-11 认证页面承载——路由容器复用 account-auth 的 /auth/init/*、/auth/session/* 接口；监听重启动作——systemctl（FR-02），无接口；**FR-20 访问频次管控（v3.0）——全局中间件，无独立接口（超限直接输出 RATE_LIMITED，D-P24），设置页经 detail.rateLimit 只读透传生效数值**；配置变更通知（v3.0 D-P21）为进程内钩子，无接口。

**接口详情**（请求/响应/校验）：

- **GET /panel/config/detail**：无参；data=`{listen:{scope, address|null, port, effectMode:"restart_required"}, entryPath:{enabled, path, effectMode:"immediate"}, bindDomain:{value:string|null, effectMode:"immediate"}, https:{mode, bootMode, restartPending, cert:{source, issuer, notBefore, notAfter}|null, effectMode:"immediate"}, updateCheck:{enabled, effectMode:"immediate"}, lang:{value, supported:["zh-CN","en-US"], effectMode:"immediate"}（v3.7：supported 扩两值；value 为面板级默认语言，账号偏好见 /panel/language/get）, session:{absoluteTimeout:int64, idleTimeout:int64, effectMode:"restart_required", pending:{absoluteTimeout:int64, idleTimeout:int64}|null, lockedByEnv:boolean}, rateLimit:{globalPerMinute:int, authPerMinute:int, trustedProxies:string[], trustedProxiesFromEnv:boolean, clientIp:string, effectMode:"restart_required"}, pendingRestart:boolean}`；rateLimit.trustedProxies（v3.2）：生效的可信代理列表（默认 ["127.0.0.1", "::1"]；来源为配置文件顶层键 trusted_proxies）；trustedProxiesFromEnv=true 表示该列表来自环境变量 DOUGONG_TRUSTED_PROXIES 覆盖（此时改配置文件不生效，页面据此刻意标注）；bindDomain.value=panel_config.bind_domain 当前值（null=未绑定，readonly 可见，I-P09）；pendingRestart=listen 组落库值 ≠ 进程启动绑定值（D-P02 派生标识，readonly 可见）。session 键（v3.0 扩展，D-P23）：absoluteTimeout/idleTimeout 为**运行中生效值**（进程启动时读入的会话策略，**秒数整数 int64**——tasks A-P2 裁定；2026-11-16 WARN 修复轮 W1 钉死，与后端 SessionView 一致；前端展示格式化为人类可读时长）；pending=配置文件中的待生效值（与运行值一致或文件不存在时 null）；lockedByEnv=会话时长被服务启动环境变量接管（页面禁用修改）；rateLimit 组（v3.0 新增，D-P24/D-P25）：两阈值为启动时读入的生效值、trustedProxies 为生效的可信代理列表、clientIp=本次请求识别出的来源地址（供管理员核对反向代理/CDN 部署下的来源识别是否正确）。**https 组扩展（v3.4，D-P26/F6，additive）**：bootMode=进程启动时读取的 https_mode（TLS/明文监听形态据此决定，A-P3 随重启生效）；restartPending=「当前配置 mode ≠ 启动时 bootMode」派生标识（改模式后未重启期间为 true——设置页常驻提示「HTTPS 模式的修改在重启面板服务后生效，当前仍在按旧模式提供服务」，重启后自动消失；派生展示态不落库，两角色可见；监听项既有顶层 pendingRestart 语义不变，两组横幅各自独立判定）。审计无。
- **POST /panel/config/update**：req 为部分字段集 `{listenScope?, listenAddress?, listenPort?, entryPathEnabled?, bindDomain?, httpsMode?, updateCheck?, lang?}`——entry_path 值不可经此接口设置（仅 regenerate）；bindDomain：携带 null/空串=解绑、非空=绑定（域名格式 RFC 1123 主机名、≤253、不含 scheme/path/port，AUTH_012 fields 错误，D-P12）、未携带=不变；含 session 字段 → AUTH_012（field 错误，D-P08；**v3.0：会话时长经 update-session 修改，本接口仍拒 session 字段**）。校验顺序：字段合法性（AUTH_012 fields：端口范围/地址格式/域名格式/枚举取值，R-14）→ I-P02 custom 跨字段（PANEL_001）→ I-P08（PANEL_006）→ httpsMode 切换前置：to imported 校验证书行存在且配对（PANEL_002/003）、to acme 校验 panel_cert.source=acme 且推算未过期（PANEL_003，D-P14）、to self_signed 即时生成自签证书（D-P06）、to off 直接落库（**v3.4 措辞订正（A-P3）**：原「to off 直接生效」作废——httpsMode 任何切换均为「**配置即时保存、监听随重启生效**」，监听的 TLS/明文形态只在启动时决定，待重启态经 https.restartPending 呈现）；entryPathEnabled 0→1 且无路径值时自动生成（等价 regenerate 语义，落 audit detail）。处理：单事务原子保存（I-P07）+ 同事务审计 panel_config_changed（detail={field,before,after}[]，object_type=panel_config；bindDomain 明文——公开访问名非机密）；监听项修改不热生效（D-P02），bindDomain 即时生效（HostGuard 下一请求即用，D-P16），其余即时落库（HTTPS 模式的监听形态随重启生效，v3.4 订正 A-P3；**bindDomain 变更不触碰 panel_cert 与 https_mode**——证书一致性经 cert/status 的 domainMismatch 读时派生呈现，不自动申请，D-P26/F1）。**事务提交后（v3.0 D-P21）**：bindDomain 变更 → 通知 OnBindDomainChanged（既有 D-20）；entryPathEnabled 翻转 → 通知 OnEntryPathChanged(enabled=新值, entryPath=当前路径值)——两类通知均在配置权威落库之后同步触发，失败不阻断。响应 data=更新后配置视图（结构同 detail）。
- **POST /panel/config/regenerate-entry-path**：无 req；EntryPathGenerator 生成新值替换 entry_path（保持 enabled 状态不变），即时生效（EntryPathGuard 下一请求即用新值）；审计 panel_entry_path_regenerated（object_type=panel_config，detail 不含明文路径值——审计页面对 readonly 可见，路径值脱敏为长度+前 2 字符掩码）；**事务提交后触发配置变更通知 OnEntryPathChanged(enabled=当前开关值, entryPath=新值)（v3.0，D-P21；失败不阻断）**；响应 data=`{entryPath}`。
- **POST /panel/config/update-session**（v3.0 新增，D-P23）：req=`{absoluteTimeout:int64, idleTimeout:int64}`（单位秒；两项必填，整体替换）。校验顺序：①字段类型与存在性（缺失/非整数 → AUTH_012 fields）→ ②锁定态：会话时长被服务启动环境变量接管 → PANEL_013（data.lockedBy）→ ③范围与倒置（60s ≤ idleTimeout ≤ absoluteTimeout ≤ 30d；越界/倒置 → AUTH_012 fields 逐项）。处理：读配置文件原内容留存 → 只改写 session.absolute_timeout / session.idle_timeout 两键（time.Duration 字符串形态）→ 原子写 → 追加审计 `panel_session_timeout_changed`（detail={field,before,after}[]，值为秒数）；审计失败以留存原内容原子回写并返回 PANEL_014；文件读/写失败 → PANEL_014（data.reason）。**幂等**：两项与配置文件当前值相同 → 零写入零审计，直接返回 session 视图。**生效**：需重启（配置文件仅启动时读取），响应不下发新运行值。响应 data=`{session:{absoluteTimeout, idleTimeout, effectMode:"restart_required", pending:{absoluteTimeout, idleTimeout}|null, lockedByEnv:false}}`——absoluteTimeout/idleTimeout 仍为运行中生效值，pending 为刚写入的待生效值（与运行值一致时为 null；前端据此显示「已保存，重启服务后生效」与两组值）。readonly 调用 → AUTH_008。
- **POST /panel/config/upload-certificate**：req=`{certPem, keyPem}`（PEM 文本，D-P05）；校验 CertPairValidator：解析失败/不配对 → PANEL_002（R-14），解析前对空白坏格式 PEM 容错重排（v0.5.1）；处理：UPSERT panel_cert（source=imported，提取 issuer/notBefore/notAfter，last_error 置 NULL）；**导入即启用**（v0.5.2 拍板）：同事务把 https_mode 切到 imported（TLS 按连接热读取库里证书，导入后实际 serve 即这张，模式标签须与之一致；此前导入不改模式致自签标签谎报），模式变更同事务审计 panel_config_changed；审计 panel_cert_updated（object_type=panel_cert）；响应 data=`{cert:{source:"imported", issuer, notBefore, notAfter}}`。
- **GET /panel/cert/status**：无参；data=`{cert:{source(panel_cert_source), status:cert_status|null, issuer, notBefore, notAfter, lastError:string|null, domainMismatch:boolean, certDomains:string[]}|null, acme:{domain:string|null（=bind_domain 当前值）, challenge:"http_01", autoRenew:true（内置每日调度，固定开启，4.1.3）}, bindDomain:string|null}`；cert=null 即未配置证书；status 由 PanelCertStatusCalculator 读时推算（D-P13：valid/expiring_soon/expired 由 notAfter、renew_failed=lastError 非空；source≠acme 时 status=null——自签/导入无续期语义）。**v3.4 扩展（D-P26/F1，additive）**：bindDomain=panel_config.bind_domain 当前值（与 acme.domain 同值，恒下发便于消费方单次取全）；certDomains=证书 SAN 全集（解析自 cert_pem；cert=null 时为空数组）；domainMismatch 判定=**证书 SAN 不包含当前 bind_domain（无绑定域名视为相符）**——cert=null 时恒 false；true 表示「证书属于旧域名，需要为新域名单独申请」，设置页与证书页据此显著警示并启用「为当前域名申请」，自动续期对不符证书跳过（4.1.3，F7）。审计无（查看类）。
- **POST /panel/cert/request**：无 req（域名=bind_domain、挑战=http_01 固定，D-P13）。校验链：bind_domain 非空（PANEL_007）→ nginx 可用（PANEL_008，data.reason）→ 防重（**v3.4 修订，D-P26/F2**）：仅当 panel_cert.source=acme 且推算 ∈ {valid, expiring_soon} **且证书 SAN 覆盖当前 bind_domain** 时 → PANEL_011（data.notAfter，提示走续期通道）；**证书域名不符（SAN 不含 bind_domain）时放行**（替换式重新签发并替换旧证书——原防重只看状态不比对域名，换域名后申请被「已有有效的 ACME 证书」误拒，D0 P2/R2）；source=self_signed/imported 或无行 → 放行（替换式更新语义）。执行（PanelCertAcmeService，同步 ≤ACME_TIMEOUT=120s）：WritePipeline 注入挑战 location（D-P15 落点，R-06 备份→注入）→ AcmeGateway.Issue(domains=[bind_domain], http_01，经 site-mgmt OHS）→ 撤除+`nginx -t`（失败回滚保障）→ 成功：UPSERT panel_cert（source=acme、issuer/notBefore/notAfter、last_error=NULL）+ https_mode='acme' 联动（D-P14）；失败：挑战注入已撤除/回滚，返回 PANEL_008/009（data.reason），首次申请失败无证书行不落库（D-P13）。审计 panel_cert_requested（change，detail={domain, result}，object_type=panel_cert）。响应 data=`{cert:{source:"acme", status, issuer, notBefore, notAfter}, httpsMode:"acme"}`。
- **POST /panel/cert/retry-renewal**：无 req。校验链：panel_cert 行存在且 source=acme（否则 PANEL_010，data.currentSource）→ 推算/落库态=renew_failed（valid/expiring_soon 走自动调度无需重试、expired 重新 request，PANEL_010 data.currentStatus）→ bind_domain 非空（PANEL_007）。执行：进入 4.1.3 同一通道（PanelCertAcmeService，同步终态；续期域名=当前 bind_domain，域名变更后续期即换域名证书）；成功：UPDATE not_before/not_after/issuer + last_error=NULL（推算回 valid）+（域名变更场景）domains 随证书产物更新；失败：UPDATE last_error（保持 renew_failed 呈现）+ PANEL_009（data.reason）。审计 panel_cert_renewal_retried（change，结果一并 detail）。响应 data 同 request 形态。
- **POST /panel/cert/deploy**（**v3.4 新增**，D-P26/F3）：req=`{certId:int64}`（site-mgmt 证书表 certificate 行 id，经网站管理证书页「安装到面板」或设置页「安装已有证书」触发）。校验链（PanelCertDeployer 编排）：①证书行存在——经 site-mgmt OHS PanelCertRecordReader.GetForPanelInstall 读取（5.1 消费契约），行不存在 → **CERT_001**（site-mgmt 码族复用登记，见 3.4）→ ②证书可用：状态推算 ∈ {valid, expiring_soon} 且证书/私钥材料可读取、CertPairValidator 配对有效 → 否则 PANEL_015（data={certDomains, bindDomain}）→ ③域名覆盖：证书 SAN 包含当前 bind_domain（**bind_domain 未绑定时视为通过、不产生本拒绝态**，同「无绑定域名视为相符」口径；前端预判规则见 PageSpec——未绑定时不得按域名预禁）；不覆盖 → PANEL_015（data={certDomains, bindDomain}）。执行（单事务，I-P05 同事务审计语义）：材料**只读取不改写**（acme=证书行托管文件、imported=源站原文件——site-mgmt I-04「imported 永不改动源站原文件」同口径）→ panel_cert 整行替换（UPSERT：cert_pem/key_pem、source 随证书行 acme→acme / imported→imported、issuer/notBefore/notAfter 摘要、last_error=NULL）→ https_mode 联动（acme→'acme'、imported→'imported'，D-P14 联动语义的安装路径）→ 同事务审计 panel_cert_deployed（change，object_type=panel_cert，detail={certId, source, httpsModeBefore, httpsModeAfter}）。响应 data=`{cert:{source, issuer, notBefore, notAfter}, httpsMode, restartRequired}`——restartRequired=联动后 https_mode ≠ 启动时模式（bootMode）派生（A-P3：HTTPS 关闭状态下安装证书不会立即开启 TLS 监听，需重启生效；前端据此提示）。readonly → AUTH_008。零迁移。
- **POST /panel/cert/detach**（**v3.4 新增**，D-P26/F4）：无 req。无前置域名/状态条件（任何 https_mode 均可解除）。执行（单事务）：panel_cert 有行 → DELETE panel_cert（CertRepository.Delete 既有仓储契约首次落接口；**证书表行不动**——面板证书与 site-mgmt 证书表为两张表、无外键关系，来自证书表的证书在证书页仍完整可见）+ https_mode='off'（**一律 off，不自动降自签**——用户裁定：自签仍令浏览器告警，用户更难判断状态）+ 同事务审计 panel_cert_detached（change，object_type=panel_cert，detail={httpsModeBefore}）；panel_cert 无行且 https_mode 已为 off → 幂等零写入零审计；无行但 https_mode ≠ off（残留态）→ 仅置 off 并审计。响应 data=`{httpsMode:"off", restartRequired:boolean}`——restartRequired=off ≠ 启动时模式派生（A-P3：重启前 TLS 监听若在跑则继续按启动时方式提供服务，浏览器证书告警持续至重启；前端提示「HTTPS 已关闭，重启面板服务后生效」）。readonly → AUTH_008。零迁移。
- **GET /panel/language/get**（**v3.7 新增**，D-P27）：无参；data=`{lang:"zh-CN"|"en-US", explicit:boolean, default:"zh-CN"|"en-US"}`——lang=该账号的有效界面语言（有合法账号偏好→取偏好；否则取面板全局 panel_config.lang；再否则 zh-CN）；explicit=是否存在合法账号偏好（false=跟随面板默认）；default=面板全局语言当前值。审计无（查看类）。
- **POST /panel/language/update**（**v3.7 新增**，D-P27）：req=`{lang:"zh-CN"|"en-US"}`；两角色 + CSRF（改自己的偏好，沿 appearance/update 先例）；校验：lang ∈ {zh-CN, en-US}，否则 AUTH_012 fields（field=lang）；处理：UPSERT user_pref（user_id=当前账号, pref_key=panel.lang, value=lang）；成功返回与 GET 同形 `{lang, explicit:true, default}`；不写审计（个人界面偏好，沿外观先例）；写失败 INTERNAL。**生效**：前端收到成功后立即切换全部界面文案；后端响应错误文案按账号偏好语言输出，下一次请求即按新语言（api-account-auth.md v2.7 §3.4「错误消息语言」）。
- **GET /panel/appearance/get**（v0.8 引入；**v3.7 补登与路径统一**，D-P28）：无参；data=`{theme:"system"|"light"|"dark", explicit:boolean, palette:"wood"|"indigo"|"bright", paletteExplicit:boolean}`——theme=明暗模式（user_pref panel.theme；无记录/损坏→system 且 explicit=false）；palette=配色主题（user_pref panel.palette；无记录/损坏→**indigo（预装默认）**且 paletteExplicit=false）。审计无（查看类）。
- **POST /panel/appearance/update**（v0.8 引入；**v3.7 补登**，D-P28）：req=`{theme?:"system"|"light"|"dark", palette?:"wood"|"indigo"|"bright"}`（至少一项）；两角色 + CSRF（改自己的偏好；不写审计）；逐项校验，非法 → AUTH_012 fields（field=theme / palette）；未提供项不变；处理：UPSERT user_pref（panel.theme / panel.palette）；成功返回与 GET 同形（被改项 explicit/paletteExplicit=true）；写失败 INTERNAL。**生效**：前端收到成功后立即切换（明暗模式按 theme，配色主题按 palette；三套主题令牌见 visual-theme-reskin-2026-12-19.md v2.0）。
- **GET /panel/menu/list**：无参；ModuleMenuRegistry（构建期登记）为数据源，按操作者角色过滤：admin=全量、readonly=仅 visibility 含 readonly 的查看类节点（D-P07）；data=`{items:[{key, title, path, icon, order, children:[...]}]}`（v2.2：children 分组结构启用——分组节点 path 为空、两级封顶，D-P18；登记实例变更：+「用户与安全」分组四子项〔两角色〕与「环境管理」〔两角色〕，响应结构零变化）；审计无。**v3.7 注**：菜单 title 仍为中文键面（不随语言变化）——前端按菜单 key/路径映射英文标题，不改接口。
- **GET /panel/system/version**：无参；数据源=构建 ldflags 注入（FR-03）；data=`{version, gitCommit, buildTime}` + v3.5 additive 运行环境四项 `{goVersion, os, arch, startedAt}`（runtime.Version/GOOS/GOARCH；startedAt=进程启动时刻 RFC3339，关于页「已运行」由前端起算）；审计无。
- **POST /panel/system/update-check**：无 req；前置 I-P05：update_check=0 → PANEL_004；UpdateCheckService 单次外呼（v0.6.2 默认 GitHubReleaseSource：GET 开源发布仓 Releases latest 取 tag_name，D-P09）比对语义化版本；成功 data=`{currentVersion, latestVersion|null, updateAvailable, checkedAt}`；失败 PANEL_005（不自动重试，D-P09）；结果不落库（过程数据）；审计无（PRD FR-16 口径，见 3.4 常量注）。

**跨接口复用规则**：审计写入统一走 `AuditService.Record`（account-auth OHS，同事务 I-05；update-session 为文件写入 + 审计追加失败补偿回写，D-P23）；生效分类判定统一走 RestartClassifier（响应 effectMode/pendingRestart 单一来源；session 组 effectMode 恒为 restart_required）；证书摘要提取统一走 CertPairValidator（upload 与 detail 共用）；ACME 通道统一 PanelCertAcmeService（request / retry-renewal / 4.1.3 调度三者共用，经 site-mgmt AcmeGateway 与 nginx 安全写回 OHS，D-P13/D-P15）；acme 状态推算统一 PanelCertStatusCalculator（cert/status 与 detail 摘要共用，D-P13）；HostGuard 与 EntryPathGuard 同层装配（顺序固定，D-P16）；**内部回环通道前缀常量 INTERNAL_EXEMPT_PREFIXES 为入口网关/域名网关/访问频次管控三处豁免的唯一来源（D-P22/D-P24）；来源地址统一取 gin Context.ClientIP()（D-P25）**；CLI 写命令复用上述同一服务层与审计通道（source=cli，D-P17；CLI 进程内无配置变更通知观察者）。**v3.4**：cert/deploy 与 cert/detach 统一走 PanelCertDeployer（与 CLI cert-detach 同一 service 层）；域名相符判定（SAN 覆盖 bind_domain、无绑定域名视为相符）统一一处实现，cert/status 推算、cert/request 防重、cert/deploy 覆盖校验与 4.1.3 续期调度四处共用（D-P26）；证书行与材料读取统一经 site-mgmt OHS PanelCertRecordReader（5.1），本模块不直读 certificate 表。

**CLI 入口（非 HTTP）——命令族契约（v2.1 新增，ADR-030，D-P17；结构沿 api-account-auth.md 4.4.4 init CLI「服务方法规格」先例；v3.0 对齐实况）**：

通用约定：直接操作本机数据目录/SQLite，复用 4.1.1 领域服务与 4.1.5 仓储契约，**无 HTTP 绕行、不经 3.1 中间件链**（服务器终端本地通道，权限=终端系统权限）；执行结果人类可读输出至 stdout；**退出码 0=成功 / 2=参数校验失败（AUTH_012/PANEL_012 语义）/ 1=执行失败**（对应错误码语义，stdout 同步打印 code 与原因）；**写命令完成后统一追加输出提示「请执行 `systemctl restart dougong` 使变更生效」**（ADR-030 口径；实际生效分类仍按 config_effect_mode——entry_path 即时生效、listen_port 待重启，prd FR-19/N2；例外见 disable-2fa 行）；`-config <path>` 为各子命令通用前置标志（剥离后再解析命令自身参数；缺省取已安装服务数据目录下 dougong.json，未安装布局回退当前目录 dougong.json，configpath.go）；未知子命令 → 退出码 2 并列出可用命令。变更动作写审计 **source=cli**（动作码复用，见 3.4；v2.2 救援扩展新增 `username_changed`；v2.5 新增 `second_factor_disabled`；v3.4 新增 `panel_https_forced_off` / `panel_cert_detached`，后者与 HTTP cert/detach 共用码、来源区分）。**v3.4 救援命令重启交互（例外口径）**：`https-off` / `cert-detach` 两救援命令在 systemd 环境（`systemctl` 可用且 dougong.service 单元存在）默认询问「是否立即重启面板服务？」确认后执行 `systemctl restart dougong`——`-yes` 跳过询问直接重启、`-no-restart` 只改配置不重启；非 systemd 环境只改配置并打印手工重启提示（覆盖「写命令仅打印 restart 提示」默认行为的场景：这两条命令的修复对象恰是「改了配置但没重启」的卡死态，D0 P6/P7/F8）。**裸 `dougong`（无子命令）行为（v2.2 修订，2026-11-20 用户反馈）**：交互终端（stdin/stdout 均 TTY）→ **交互式管理菜单**（宝塔 bt 风格编号菜单）；非交互（systemd ExecStart、管道、CI——stdin 非 TTY）→ 启动面板服务（保既有部署兼容）。**`dougong start|serve [-config <path>]`** 为显式启动别名（systemd ExecStart 推荐 `dougong start`；install.sh 新装已改用，旧装裸 dougong 非 TTY 仍启动无需迁移）。`dougong init`（account-auth 初始化）与 `dougong version` 为入口层自有子命令（init 契约见 api-account-auth.md 4.4.4；version 见下表）。

| 命令 | 参数 | 语义与处理（输出要点） | 退出码 | 审计 |
|------|------|----------------------|--------|------|
| `dougong version`（读，v3.0 补登） | 无 | 打印「dougong {版本} (commit {提交}, built {构建时间})」——同 /panel/system/version 数据源（构建 ldflags） | 0 | 无（读命令） |
| `dougong status`（读） | 无（多余参数不校验） | systemd 单元状态（active/…）+ 初始化态（init_state）+ 访问地址（scheme 按 https_mode 推导 + 监听地址:端口 + 开启时的安全入口路径前缀；经 accessURLs 纯函数）；已绑定域名时附注「已绑定域名 {域名}：仅此地址可访问，IP 直连已被拦截」；服务运行时可直读（SQL #2 通道，D-P17） | 0；1=systemd 状态查询失败或读取面板数据失败（stdout 呈现原因） | 无（读命令） |
| `dougong info`（读） | 无 | 版本（构建 ldflags，同 /panel/system/version 数据源）+ 监听地址:端口（含范围与端口）+ 安全入口路径（开关+值；开启未生成时如实标注）+ HTTPS 模式（https_mode 四态）+ 数据目录路径 + **实际监听（v3.4，D-P26/F6③）**：对本机监听端口做一次现场探测（TLS 握手尝试，失败再以明文 HTTP 探测；本机回环单次连接）——TLS 握手成功 →「实际监听：HTTPS（TLS）」并附当前证书覆盖域名（SAN）与有效期；明文响应 →「实际监听：HTTP（明文）」；端口不通/服务未运行 →「未能探测实际监听（服务未运行或端口不通）」。**订正动因（D0 P6/R7）**：CLI 只读数据库，此前 info 显示「HTTPS 模式: off」而进程仍按启动时 TLS 监听（A-P3），配置态与进程实况混为一谈；本行区分「配置态」（HTTPS 模式行）与「进程实况」（实际监听行） | 0；1=读取失败 | 无 |
| `dougong visit-urls`（读，v2.5） | 无（多余参数不校验） | 打印访问话术与地址，供安装脚本收尾与用户查询：话术按初始化态——已初始化「面板已就绪，浏览器访问以下地址：」、未初始化「浏览器访问以下地址完成初始化向导：」；地址按配置——**绑定域名仅列域名地址**（scheme 按 https_mode 推导、非默认端口显式携带、开启安全入口时带前缀，D-P03）并附注「已绑定域名，仅此地址可访问，IP 直连已被拦截」（HostGuard D-P16 绑定后拦截 IP，列出 IP 反而误导）；未绑定列本机非环回 IPv4（visitURLs 纯函数，至多 4 个）；status/info 与服务启动日志共用同一 accessURLs 结论；输出不带「>> 完成。」类前缀（调用方自行包装） | 0 / 1 | 无（读命令） |
| `dougong reset-password -username <name>`（写） | -username 必填（缺失 → AUTH_012 语义，退出码 2）；新密码**仅经环境变量 DOUGONG_INIT_PASSWORD 注入**（缺失 → PANEL_012，退出码 2；不经 argv，同 init 口径） | 复用 account-auth 用户密码重置业务（与 HTTP /auth/user/reset-password 同源：A10 长度校验、成功吊销目标用户全部会话、审计 password_reset（security，source=cli）；进程内调用——OHS 方法签名待其文档登记，5.1 消费预告）；输出「已重置用户 {名} 的密码（其全部面板会话已吊销）」；**目标用户处于锁定态时如实追加提示「重置密码不会解锁，锁定期满自动恢复」（v3.0 对齐实况）**；目标用户不存在 → 退出码 1；完成后输出 restart 提示（会话吊销即时不依赖重启，提示为统一口径） | 0 / 2（参数或密码长度校验失败）/ 1 | `password_reset`（account-auth 常量族，security，source=cli） |
| `dougong rename-user -username <old> -new <new>`（写，紧急救援，v2.2） | -username/-new 必填（缺失 → AUTH_012，退出码 2）；新用户名 A10 校验 | 复用 account-auth 改名业务（RenameUserViaCLI：校验新名、原用户不存在 → 退出码 1、新名占用 → AUTH_012 语义；单事务更新用户名 + 级联吊销目标用户全部会话 + 审计 username_changed（security，source=cli））；新旧同名 → 零写入并输出「用户名已是 {名}，无需变更」；完成后输出 restart 提示 | 0 / 2 / 1 | `username_changed`（security，source=cli，detail={oldUsername,newUsername}，v2.2 新增） |
| `dougong unbind-domain`（写，紧急救援，v2.2） | 无（多余参数 → 退出码 2） | 解除面板域名绑定（bind_domain 置 NULL，ConfigChanges.BindDomain 空串=解绑 D-P12）——绑域名后 DNS 未生效/域名失联被锁在外时恢复 IP 直连；**即时生效**（HostGuard 下一请求放行全部 Host）；输出「已解除域名绑定（原域名 {域名}）——现在可用 IP 直接访问面板」；未绑定零写入并输出「面板未绑定域名，无需解除」；完成后输出 restart 提示（统一口径）。CLI 为独立进程，不触发运行中面板的配置变更通知（D-P21）——db-tools 自动落地块的域名约束由其惰性校正兜底 | 0 / 2 / 1 | `panel_config_changed`（field=bindDomain，before=原域名明文 after=""，source=cli） |
| `dougong disable-2fa -username <name> -yes`（写，紧急救援，v2.5） | -username 必填（缺失 → AUTH_012，退出码 2）；**-yes 确认门**（缺省仅打印将执行的内容并提示追加 -yes，退出码 2 防误触） | 紧急清除目标用户全部第二登录因子——TOTP 绑定、全部 passkey、全部恢复码（含已用行），登录恢复为仅用户名+密码（2026-11-28 用户拍板语义=全部清除；两步验证丢失/换机无法出断言/恢复码用尽时的最后通道，与救援菜单第 11 项同通道，菜单交互 y 确认后复用 -yes）；单事务（解绑 TOTP → 删全部 passkey → 删全部恢复码 → 审计）；会话不吊销（清因子不改变既有会话有效性）；输出「已清除用户 {名} 的两步验证因子：动态码 {已清除/无}、passkey {n} 个、恢复码（未用）{n} 个」+「登录已恢复为仅用户名+密码」；目标用户不存在 → 退出码 1；本无任何因子零写入零审计如实提示。**v3.0 对齐实况：本命令成功后不输出 restart 提示**（清除即时生效、无重启项；原「完成后输出 restart 提示」表述订正） | 0 / 2 / 1 | `second_factor_disabled`（security，source=cli，detail={username, totp, passkeys, recoveryUnused}，v2.5 新增动作码，枚举池已同步 04-business-enum） |
| `dougong https-off -yes\|-no-restart`（写，紧急救援，v3.4） | `-yes`（跳过询问确认）/ `-no-restart`（只改配置不重启）；两标志互斥（同给 → 退出码 2）；多余位置参数 → 退出码 2 | 强制关闭面板 HTTPS：https_mode 置 off（与 config/update 的 httpsMode=off 同一配置权威与事务语义，**证书材料保留**——panel_cert 行不动；D0 P7/R8：此前无自救通道）；**systemd 环境**默认询问「是否立即重启面板服务？〔y/N〕」确认后执行 `systemctl restart dougong`（`-yes` 跳过询问；重启失败 → 退出码 1 并如实说明「配置已保存，但重启失败：{原因}」）；**非 systemd 环境与显式 `-no-restart`** 只改配置并打印「请手动重启面板服务，HTTPS 关闭才会生效」；已是 off → 零写入并如实提示（不询问重启）；输出「已关闭面板 HTTPS（证书保留）」 | 0 / 2（参数）/ 1（落库失败或重启失败） | `panel_https_forced_off`（change，source=cli，detail={httpsModeBefore}，v3.4 新增动作码） |
| `dougong cert-detach -yes\|-no-restart`（写，紧急救援，v3.4） | 同 https-off 两标志（互斥，多余参数 → 退出码 2） | 解除面板证书：与 HTTP POST /panel/cert/detach **同一 service 层**（D-P26：删 panel_cert 行 + https_mode=off，证书表行不动）；重启交互与 https-off 同规则（systemd 询问后 `systemctl restart dougong`，`-yes` 跳过、`-no-restart` 与非 systemd 只改配置并提示）；输出「已解除面板证书，HTTPS 已关闭」；无证书行且已为 off → 幂等如实提示（不询问重启） | 0 / 2 / 1（落库失败或重启失败） | `panel_cert_detached`（change，source=cli，detail={httpsModeBefore}，v3.4 新增动作码，与 HTTP cert/detach 共用码） |
| `dougong set-port <port>`（写） | port ∈ 1024..65535（I-P02/R-14；非法 → AUTH_012 语义，退出码 2） | 更新 panel_config.listen_port（SQL #3 单事务，I-P07，进程内 ConfigRepository——与 config/update 同一配置权威）；**需重启生效**（config_effect_mode=restart_required，D-P02）→ 完成后输出 restart 提示（本命令即该提示的目标场景）；同值零写入输出「监听端口已是 {n}，无需变更」 | 0 / 2 / 1（落库失败） | `panel_config_changed`（detail={field:"listenPort", before, after}，source=cli） |
| `dougong entrypath show\|regen\|off` | 子命令三选一（未知子命令 → 退出码 2） | **show**（读）：输出开关状态与当前路径值；**regen**（写）：EntryPathGenerator 生成新值替换 entry_path（保持 enabled 不变，同 regenerate-entry-path 接口语义，I-P03；审计脱敏口径同接口）；**off**（写）：entry_path_enabled=0（SQL #3；已是关闭态零写入并提示）；即时生效（EntryPathGuard 下一请求即用）；写分支完成后输出 restart 提示（即时项即刻生效，提示为 ADR-030 统一口径不阻塞）。**CLI 为独立进程，regen/off 不触发运行中面板的配置变更通知（D-P21）**——依赖入口路径的功能（db-tools 工具访问配置）由其惰性校正与启动自愈兜底；滞后窗口内带旧入口前缀的内部回环请求按 D-P22 收口规则被拒（不放开访问） | 0 / 2 / 1 | regen=`panel_entry_path_regenerated`；off=`panel_config_changed`（field=entryPathEnabled）；show 无 |
| `dougong service start\|stop\|restart\|status` | 子命令四选一（未知子命令 → 退出码 2） | 经 systemctl 对 dougong.service 的**参数数组调用**（R-08；FR-02 OS 层治理口径）；status 输出 systemd 状态摘要（`systemctl status dougong.service --no-pager`）；不产生面板数据变更；不输出 restart 提示（本命令族即启停治理本身） | 0；2=用法错误；非 0 透传 systemctl 失败（stdout/stderr 呈现原因） | 无（OS 层治理，同 FR-02） |
| `dougong`（裸命令，交互终端）→ 交互式管理菜单（v3.0 补登） | 无（stdin/stdout 须均为 TTY） | 宝塔 bt 风格编号菜单（cli_menu.go），每项复用上表命令函数（进程内 service 通道，source=cli 审计），操作后回到菜单；0/q/quit/exit 或 EOF 退出。菜单项：**1 查看面板状态**（status）/ **2 查看版本与访问信息**（info）/ **3 重置面板密码（紧急救援）**（交互问用户名与新密码，密码经派生环境注入、不经 argv）/ **4 修改面板用户名（紧急救援）**（问原用户名与新用户名）/ **5 解除域名绑定（紧急，恢复 IP 访问）**（unbind-domain）/ **6 关闭安全入口（紧急救援）**（entrypath off）/ **7 修改监听端口**（问新端口）/ **8 重启面板服务** / **9 启动面板服务** / **10 停止面板服务**（service 子命令）/ **11 紧急关闭两步验证（清除动态码/passkey/恢复码）**（问目标用户名并须输入 y 确认 → disable-2fa -yes）/ **12 关闭面板 HTTPS（紧急救援）**（v3.4：https-off，交互确认后默认询问并重启面板服务）/ **13 解除面板证书（紧急救援）**（v3.4：cert-detach，交互确认后默认询问并重启面板服务）/ **0 退出**。空输入重印菜单，无效编号提示重选。菜单不含 entrypath regen 与 visit-urls（经直接命令调用）。菜单项 v3.4 起 12→14 项（+第 12/13 项，编号顺延不重排既有项）。菜单进程退出码恒 0（各操作结果已各自呈现） | 0 | 随所复用命令 |

命令族与 HTTP 接口的关系：set-port/entrypath 为 config 域既有写入口的**终端等价通道**（同一 service 层与 SQL，source=cli 区分来源；但为独立进程——其所改的绑定域名/安全入口路径不经运行中面板的配置变更通知，D-P21）；status/info/visit-urls/version 为只读观测（不新增 HTTP 等价接口；v3.4：info 的「实际监听」行为进程实况探测，HTTP 接口无对应——cert/status 与 detail 均为配置态视角）；reset-password/rename-user/disable-2fa/unbind-domain/service 为终端专属（reset-password 与 HTTP /auth/user/reset-password 同源业务；unbind-domain 与 config/update.bindDomain 解绑同源；服务启停无面板自重启接口，1.2 边界③）；**v3.4：https-off 为 config 域写通道的救援形态**（与 config/update.httpsMode=off 同一配置权威，专用审计码区分救援场景）；**cert-detach 与 HTTP cert/detach 同源 service**（PanelCertDeployer，审计码共用、来源区分）。

#### 4.1.5 领域事件与集成

无 MQ/事件总线（单机单进程，同 api-account-auth.md D-05）。仓储契约：`ConfigRepository { Get, Update(tx), EnsureSingleton }`；`CertRepository { Get, Upsert, UpdateAcmeResult(tx)（续期回写 not_before/not_after/issuer/last_error）, Delete }`——Delete 于 v3.4 起由 cert/detach 与 CLI cert-detach 使用（既有契约无新增仓储）；cert/deploy 所需的证书行与材料**不经本模块仓储**，统一经 site-mgmt OHS PanelCertRecordReader（5.1 消费契约，D-P26）。**v3.0 新增仓储/网关契约**：`SessionConfigStore { ReadSessionKeys(ctx) (absolute, idle time.Duration, found bool, err error); WriteSessionKeys(ctx, absolute, idle time.Duration) error }`（配置文件会话两键读取与原子写，D-P23；实现于 internal/config 适配器，测试注入替身）；`RateLimiter { Allow(ctx, clientIP, bucket) (ok bool, retryAfter time.Duration) }`（按桶令牌判定，D-P24；内存实现）。关联域调用：出站 AuditService.Record（account-auth OHS，配置/证书/会话时长变更审计）；面板证书 ACME 经 **site-mgmt OHS 消费**（5.1 消费表）；版本源外呼经 UpdateCheckService ACL 适配（双重门控 I-P05）；配置变更通知经 ConfigChangeHook 进程内调用观察者（5.1）。被依赖契约：EntryPathGuard、HostGuard、RateLimit（全局中间件，5.1）、ModuleMenuRegistry（构建期登记）、ConfigChangeHook（配置变更通知）、内部端点豁免（INTERNAL_EXEMPT_PREFIXES）、来源地址解析口径（D-P25）。

## 5. 模块清单汇总

### 5.1 对外服务清单（进程内契约/中间件）

| 服务/契约 | 消费方 | 契约要点 |
|----------|--------|---------|
| EntryPathGuard（中间件） | api 路由层全局第一环（含 /auth/* 与全部业务路由） | 未携带/错携带安全入口 → 标准 404 无业务码（D-P03）；开关关闭直通；作用于未认证访问；**v3.0：内部回环通道豁免与收口**（D-P22）——未携前缀直接命中 INTERNAL_EXEMPT_PREFIXES 者直通；携当前生效入口前缀者剥前缀放行；嵌套在任意其它首段之下者（含入口路径已关闭时）标准 404，不落入页面兜底 |
| HostGuard（中间件，v2.0 新增） | api 路由层全局第二环（EntryPathGuard 之后，D-P16） | bind_domain 非空时 Host 不匹配（含 IP 直连）→ 标准 404 无业务码（I-P09/ADR-028）；未绑定直通；读态失败 fail-closed 404；作用于全部路由含未认证访问；**v3.0：内部回环通道豁免**（规范路径命中 INTERNAL_EXEMPT_PREFIXES → 不做 Host 校验，D-P22） |
| RateLimit（中间件，v3.0 新增） | api 路由层全局第三环（HostGuard 之后、gin 引擎之前，D-P24） | 按（桶, 来源地址）令牌桶：global 桶=全部计入的请求、auth 桶=AUTH_RATE_LIMIT_PATHS 认证入口（同时消耗两桶）；内部回环通道（INTERNAL_EXEMPT_PREFIXES）与页面静态文件不计入；超限 → HTTP 429 + `Retry-After` + 包络 RATE_LIMITED（data.retryAfterSeconds/scope）；内存态、重启清零；阈值 ratelimit.* 配置文件项、重启生效；认证入口集合以 account-auth 文档为准，其新增认证入口须同步 AUTH_RATE_LIMIT_PATHS |
| 来源地址解析口径（v3.0 新增，D-P25） | 全部经 gin `Context.ClientIP()` 取来源地址的消费方：account-auth（会话来源记录/登录审计）、terminal（连接来源）、firewall（名单规则来源地址判定，批5 登记）、请求访问日志；本模块 RateLimit 分桶键 | 可信代理=配置文件顶层 `trusted_proxies`（v3.2 键名；engine.SetTrustedProxies，默认 ["127.0.0.1", "::1"]——信任本机回环地址，清空=不信任任何转发头；环境变量 DOUGONG_TRUSTED_PROXIES 可覆盖）；仅认 X-Forwarded-For（自右向左跳过可信代理取首个非可信地址）；X-Real-IP 等其它头一律不采信；信任只来自配置（无隐式可信）；不内置 CDN 地址段（手工登记）；启动装配时生效、重启后变更 |
| 配置变更通知钩子 ConfigChangeHook（v2.0 域名联动 / v3.0 扩入口路径，D-P21；S-11-01） | db-tools（LandingService 等观察者，main 装配阶段 `panelSvc.RegisterConfigChangeHook(h)` 注册，运行期只读） | 契约：`OnBindDomainChanged(ctx, bindDomain string)`（bindDomain=""=解绑）+ **`OnEntryPathChanged(ctx, enabled bool, entryPath string)`**（v3.0；enabled=false=已关闭，entryPath 为库中保留值）；触发点：config/update 的 bindDomain 变更 / entryPathEnabled 翻转、config/regenerate-entry-path（均在配置事务提交之后）；进程内同步调用，逐观察者 recover 隔离 + slog，**失败不阻断配置变更**；消费方以 PanelAccess 实时读为准，失败自行在下次使用时补齐；CLI 写命令为独立进程不触发（消费方惰性校正/启动自愈兜底）。**契约签名以消费方期望为准（api-db-tools.md 4.1.5 消费契约），提供方以本行为登记**；**v3.2 注**：消费面已随 api-db-tools.md v1.9 D-27 收窄——回环地址改规范路径后，入口变更只需驱动 phpMyAdmin SignonURL 重写与旧装机迁移；钩子本体为 v0.7 待实现项 |
| ModuleMenuRegistry（构建期登记约定） | 全部业务模块 | 模块以 {key,title,path,icon,order,visibility,children?} 登记（v2.2：children 分组启用，D-P18）；GET /panel/menu/list 单一数据源（D-P07）；登记实例增量（v2.2）：account-auth 域「用户与安全」分组（用户管理/在线会话/审计日志/个人资料，两角色）+ env-mgmt「环境管理」（两角色） |
| 设置页透传区（detail.session / detail.rateLimit 键） | account-auth 会话策略展示；设置页 | session 组（v3.0 修订，D-P23）：下发运行中生效值、配置文件待生效值 pending、锁定态 lockedByEnv、effectMode=restart_required；修改经 POST /panel/config/update-session（写配置文件、重启生效）；rateLimit 组（v3.0 新增；v3.2 +trustedProxiesFromEnv）：访问频次上限、可信代理（顶层键 trusted_proxies 的生效值及其是否来自环境变量）与本次来源地址只读透传（无修改接口） |
| 中间件链顺序约束 | api 路由层 | EntryPathGuard → HostGuard → RateLimit → InitGuard → AuthRequired → CsrfGuard → RoleRequired（3.1，顺序固定；v3.0 +RateLimit） |
| 跨模块公共错误码 RATE_LIMITED（v3.0 声明） | 全部模块（任何接口均可能返回）；前端统一拦截器 | 由 RateLimit 中间件直接输出：HTTP 429 + Retry-After + 包络（3.4 公共错误码表）；各模块 API 文档以引用方式登记、不各自定义限流码 |
| 内嵌前端页面文件传输（SPA 静态服务，NoRoute） | 浏览器（面板前端自身；直连或经反向代理） | 哈希资源 immutable 长缓存、index.html no-cache；gzip 压缩（每文件一次、缓存）并带 `Vary: Accept-Encoding`，显式 Content-Length，HEAD 同头（D-P19）；`/assets/` 下已不存在的文件回标准 404（不走 SPA 兜底）；其它路径不存在仍回 index.html（深链）；API 模块前缀下未知路径维持 404 包络（既有行为不变） |
| 面板证书指纹供给 PanelCertFingerprinter（进程内 OHS，**v3.4 新增**） | site-mgmt（cert/list 逐行「已安装到面板」比对，api-site-mgmt.md v3.2） | 当前 panel_cert 证书（叶证书 DER）的 SHA-256 十六进制指纹；无证书行返回空；指纹口径=证书 DER 的 SHA-256（D-P26 用户裁定），site-mgmt 侧对证书表各行同法计算比对；接口定义在本模块（提供方）、经 main 装配注入消费方（与 file-manager TrashIntake 同型，不引入包级循环）；只读、每次调用实时计算（panel_cert 单行读 + PEM 解析，成本可忽略） |

**跨模块消费契约（本模块引入，v2.0；v2.1 追加 CLI 消费预告一行；与 D1 被依赖登记对应 api-site-mgmt.md 1.5/5.1 v1.1）**：

| 消费契约 | 提供方 | 契约要点 |
|---------|--------|---------|
| AcmeGateway（lego ACL） | site-mgmt（api-site-mgmt.md 4.1.5，D-09） | `Issue(domains, challenge=http_01, timeout≤120s)` / `Renew(...)`——面板证书签发/续期的 ACME 协议交互；外部 CA 概念止步于其防腐层；ACME 账户密钥（acme-account.key 0600）与 CA 目录（acme.directory_url）复用其载体（D-P13）；R-09 例外语义（用户主动申请/续期调度） |
| nginx 安全写回（WritePipeline/NginxGateway） | site-mgmt（api-site-mgmt.md 4.2.5，R-06/R-16） | HTTP-01 挑战 location 的临时注入与撤除：备份→注入 `/.well-known/acme-challenge/`（D-P15 落点）→签发→撤除→`nginx -t`→失败回滚；隔离写回其余站点零影响；不新增独立 80 端口监听（ADR-029） |
| 配置加载结论（IncludeDetector，**v3.1 消费登记**） | site-mgmt（api-site-mgmt.md v3.1 D-22/5.1「ManagedWriteDir / IncludeDetector 结论」行） | `IncludeDetector.ResolveIncludes(fs, mainConf, opts) (IncludeReport, error)` + `FileLoaded(report, file) bool`——自 nginx.conf 逐层展开 include 关系得到已加载文件集合（纯文件解析、不调用 nginx 二进制、不写主配置；Status ok/partial/unknown）；panel-core 用其限定 HTTP-01 挑战 location 注入候选：ok 时仅已加载文件内的 server 块可作候选，无已加载候选 → PANEL_008 + reason；partial/unknown 不限定（D-P15）；只读结论，每次签发/续期前实时取、不缓存 |
| 用户密码重置业务（进程内，**v2.1 消费预告**） | account-auth（HTTP /auth/user/reset-password 同源逻辑，api-account-auth.md 4.4） | CLI reset-password 子命令（4.1.4 CLI 入口，S-06-04）复用其校验（A10）/目标用户会话级联吊销/审计常量 `password_reset`（security，source=cli）；OHS 方法签名（进程内服务方法，形态待其文档登记）后续回填本表（ADR-030/D-P17；本版以消费预告登记，不改动 api-account-auth.md） |
| 证书行与材料读取 PanelCertRecordReader（进程内 OHS，**v3.4 消费登记**） | site-mgmt（api-site-mgmt.md v3.2 5.1「PanelCertRecordReader」行） | `GetForPanelInstall(ctx, certId) (record, error)`——cert/deploy 消费：证书行实况（source / domains / 状态推算）与 cert/key PEM 材料（acme=托管文件、imported=源站文件，**只读不改写**；材料路径属内部实现不下发，与 cert/list 不下发 storage_path 同口径）；行不存在 → site-mgmt CERT_001 语义（本模块 3.4 复用登记）；每次 deploy 前实时读取、不缓存；接口定义在提供方、经 main 装配注入（与 AcmeGateway/IncludeDetector 同型） |

### 5.2 SQL 清单

| # | SQL | 场景 |
|---|-----|------|
| 1 | INSERT INTO panel_config(id,...) VALUES(1,...) OR IGNORE | 启动自检确保单例（I-P01） |
| 2 | SELECT * FROM panel_config WHERE id=1 | 启动绑定读取（D-P02）+ GET detail + HostGuard 读态（I-P09 fail-closed 输入）；v2.1 起 CLI status/info 直读（D-P17） |
| 3 | UPDATE panel_config SET {变更列}, updated_at=? WHERE id=1 | 配置保存（单事务，I-P07，同事务审计；v2.0 起变更列可含 bind_domain）；v2.1 起承载 CLI set-port（listen_port）与 entrypath off（entry_path_enabled），审计 source=cli（D-P17） |
| 4 | INSERT OR REPLACE INTO panel_cert(id, cert_pem, key_pem, source, issuer, not_before, not_after, last_error, updated_at) VALUES(1,...) | 证书导入/自签生成/ACME 申请成功落库（acme 时 last_error=NULL，D-P13） |
| 5 | SELECT cert_pem, key_pem, source, issuer, not_before, not_after, last_error FROM panel_cert WHERE id=1 | TLS 启动/回调读取 + detail/cert-status 摘要与推算输入 |
| 6 | UPDATE panel_cert SET not_before=?, not_after=?, issuer=?, last_error=NULL, updated_at=? WHERE id=1 | ACME 续期成功回写（4.1.3 / retry-renewal，推算回 valid） |
| 7 | UPDATE panel_cert SET last_error=?, updated_at=? WHERE id=1 | ACME 续期失败落库（renew_failed 呈现，D-P13） |
| 8 | DELETE FROM panel_cert WHERE id=1 | cert/detach 与 CLI cert-detach（v3.4，D-P26；同事务置 https_mode=off 与审计） |

### 5.3 DDL

```sql
CREATE TABLE IF NOT EXISTS panel_config (
  id                 INTEGER PRIMARY KEY CHECK (id = 1),
  listen_scope       TEXT    NOT NULL DEFAULT 'all' CHECK (listen_scope IN ('all','localhost','custom')),
  listen_address     TEXT,
  listen_port        INTEGER NOT NULL CHECK (listen_port BETWEEN 1024 AND 65535),
  entry_path_enabled INTEGER NOT NULL DEFAULT 0,
  entry_path         TEXT,
  bind_domain        TEXT,
  https_mode         TEXT    NOT NULL DEFAULT 'off' CHECK (https_mode IN ('off','self_signed','imported','acme')),
  update_check       INTEGER NOT NULL DEFAULT 0,
  lang               TEXT    NOT NULL DEFAULT 'zh-CN',
  updated_at         DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS panel_cert (
  id         INTEGER PRIMARY KEY CHECK (id = 1),
  cert_pem   TEXT    NOT NULL,
  key_pem    TEXT    NOT NULL,
  source     TEXT    NOT NULL CHECK (source IN ('self_signed','imported','acme')),
  issuer     TEXT,
  not_before DATETIME,
  not_after  DATETIME,
  last_error TEXT,
  updated_at DATETIME NOT NULL
);
```

**增量迁移（v2.0，编号接力既有 001~006 → 007_panel_core_acme.sql；SQLite ALTER 限制说明）**：

1. `ALTER TABLE panel_config ADD COLUMN bind_domain TEXT;`（新增无约束列，直接加列）；
2. panel_config（https_mode CHECK 扩展 +acme）与 panel_cert（source CHECK 扩展 +acme、新增 last_error 列）涉及 CHECK 约束变更，SQLite 不支持 ALTER 修改约束——需事务内表重建流程承载（CREATE 新表（本节 DDL 形态）→ INSERT SELECT 迁移既有单行 → DROP 旧表 → RENAME；实现归 B 阶段迁移脚本，语义以本节 DDL 为唯一事实源，禁止自行增删列）。

> **v3.0 零 DDL 零迁移**：会话时长（配置文件项）、访问频次上限与可信代理（配置文件项）、访问频次计数（内存态）均不入库；panel_config/panel_cert 两表结构不变；迁移账本不新增编号。

## 6. 更新记录

### 6.1 变更记录

| 版本 | 日期 | 变更类型 | 变更摘要 | 目标节号 |
|------|------|---------|---------|---------|
| v3.7 | 2026-12-19 | interface_added / rule_added / enum_value_added | v0.8.0 重发增量——界面语言按账号偏好（输入 d0-clarification-v080-r2-2026-12-19.md §1）：**新增接口 2 个**——GET /panel/language/get（两角色：返回该账号有效界面语言 {lang, explicit, default}）与 POST /panel/language/update（两角色 + CSRF：保存 user_pref 键 panel.lang，zh-CN / en-US，非法值 AUTH_012 fields）；**规则新增 D-P27**（有效语言=账号偏好→面板全局 lang→zh-CN；panel_config.lang 改为面板级默认语言：未登录页与无偏好账号取它）；**取值域扩展**——lang 取值 zh-CN / en-US（I-P08 修订；detail.lang.supported 扩两值；PANEL_006 说明更新，取值域仍仅 config/update.lang 使用）；**机制**——错误消息语言解析与本地化范围见 api-account-auth.md v2.7 §3.4；menu/list title 仍中文，前端按 key 映射；前端 i18n 与入口归 PageSpec panel-core v1.11；**外观接口补登 + 路径统一（W-01/W-02，用户确认本轮一起修）**——api 3.3/4.1.4 补登 GET /panel/appearance/get（原两段式 /panel/appearance 改三段式）与 POST /panel/appearance/update；响应/请求加 palette 配色主题（wood/indigo/bright，默认 indigo，user_pref panel.palette，与 theme 明暗模式独立），规则见 D-P28；**零 DDL 零迁移**（复用 user_pref 表）；M1~M5 增量重跑通过 | 3.3/3.4/4.1.1/4.1.4/6.1 |
| v1.0 | 2026-11-12 | initial | 首次生成：7 个 HTTP 接口（/panel/{config,menu,system}/*，全部需会话、无公开端点）+ 全局中间件 EntryPathGuard + 构建期 ModuleMenuRegistry 登记契约 + 2 表 DDL（panel_config/panel_cert 单行表）+ 4 枚举（D2 已定稿，无新增）+ 6 新增错误码（PANEL_001~006，复用 AUTH_001/002/003/008/012）；关闭 prd 待对齐-3（结构化单例表）/待对齐-4（独立证书表）；无旧版对比 | — |
| v2.0 | 2026-11-16 | interface_added / field_added / enum_value_added / rule_changed / table_changed | 增量 D3（ADR-028/029，输入 prd v1.1/domain-model v1.16/D1 三文档 v1.1）：**新增接口 3 个**——GET /panel/cert/status（两角色）、POST /panel/cert/request（ACME 申请，HTTP-01 经已有 nginx、同步终态 ≤120s）、POST /panel/cert/retry-renewal（手动重试，4.1.3 同通道），域名绑定/解绑**并入** config/update（bindDomain 字段，D-P12 设计判断：用户输入值走 update 唯一写入口，解绑=置空，不设独立接口）；**字段新增**——panel_config.bind_domain（HostGuard 强校验 I-P09/D-P16）、panel_cert.last_error（acme 排障）；**枚举扩展**——https_mode +acme（D-P14 联动，池行同步）、panel_cert_source +acme（D2 已扩，本文对齐）、新增 cert_status 引用（4 值子集呈现）；**规则**——设计决策 D-P12~D-P16、不变量 I-P04 扩展 + I-P09/I-P10、子流程 4.1.3 面板证书自动续期任务、中间件链 +HostGuard、跨模块消费契约（site-mgmt AcmeGateway + nginx 安全写回，5.1 消费表，与 D1 登记对应）；**DDL**——两表 CHECK 扩展与新列 + 增量迁移 007（表重建流程，5.3）；**错误码** PANEL_007~011 接力（PANEL_003 语义扩展 acme 分支）；关闭 prd 待对齐-6/-7；M1~M5 增量重跑通过 | 1.2/1.3/1.4/1.5/2.1/2.3/3.1/3.2/3.3/3.4/4.1.1/4.1.2/4.1.3/4.1.4/4.1.5/5.1/5.2/5.3 |
| v2.1 | 2026-11-16 | interface_added / rule_added | CLI 增量 D3（ADR-030，输入 prd v1.3/domain-model v1.17/D1 三文档 v1.2）：**新增 CLI 入口命令族契约（非 HTTP）6 项**（4.1.4「CLI 入口」，结构沿 api-account-auth.md 4.4.4 init 先例）——`status`（systemd 状态+初始化态+访问 URL）/`info`（版本/端口/入口路径/HTTPS/数据目录）/`reset-password -username`（DOUGONG_INIT_PASSWORD 环境变量注入、复用 account-auth 密码重置业务）/`set-port`（写 listen_port，需重启）/`entrypath show\|regen\|off`（即时生效）/`service start\|stop\|restart\|status`（systemctl 参数数组 R-08），逐项参数/退出码/输出要点/生效语义（写命令统一 `systemctl restart dougong` 提示，实际按 config_effect_mode）/审计；**规则**——设计决策 D-P17（进程内复用无 HTTP 绕行、退出码 0/2/1 约定、source=cli）、3.1 增 CLI 通道规范行（不经中间件链）、3.4 审计动作码全量复用注（panel_config_changed/panel_entry_path_regenerated/account-auth password_reset）与 1.5 account-auth 消费方向 + systemd 治理注；**错误码** PANEL_012 接力（INIT_PASSWORD_MISSING）；**5.1 增 account-auth 用户密码重置业务消费预告**（OHS 方法签名待其文档登记，本版不改 api-account-auth.md）；**DDL/表结构零变更**（复用 SQL #2/#3 通道，5.2 场景注）；HTTP 接口清单与权限矩阵零变化；M1~M5 增量重跑通过 | 1.1/1.2/1.3/1.5/3.1/3.4/4.1.4/5.1/5.2 |
| v2.2 | 2026-11-16 | rule_added | 菜单 IA 增量（v0.1.2 用户反馈第 5/6/7 项，输入 PageSpec panel-core v1.2/PageSpec account-auth v1.3 增量方向）：**规则新增 D-P18**——①MenuItem.children 分组结构启用（响应结构 v1.0 预留、本轮落地侧栏分组渲染：分组 path 空、两级封顶、visibility 并集）；②account-auth 域菜单登记补全（「用户与安全」分组四子项两角色——实现回归 PageSpec account-auth 第 7 节既有设计，修复 /users 不可达）；③env-mgmt「环境管理」菜单登记（两角色）；④顶栏标题=当前页面标题（路由 meta.title 优先、菜单 title 兜底，替换 MainLayout 硬编码业务域显示名——内部术语不泄漏用户 UI，前端框架职责归 PageSpec）；⑤设置页重排纯 PageSpec 层零接口变更；**HTTP 接口清单/权限矩阵/DDL/错误码/枚举零变化**（menu/list 响应结构不变，内容为构建期登记数据）；M1~M5 增量重跑通过 | 1.3、4.1.4、5.1 |
| v2.3 | 2026-11-24 | rule_added / rule_changed | 侧栏点击反馈增量 D3（输入 prd v1.6、D1 三文档 v1.3，缺陷反馈「左侧侧栏有时点不动」）：**规则新增 D-P19**（内嵌前端页面文件传输规则：gzip 压缩并带 Vary、每文件压缩一次并缓存、显式 Content-Length、HEAD 同头；**规则变更**：`/assets/` 下已不存在的文件由「回 index.html + 200」改为「标准 404」，深链兜底不变）；1.2 边界与 5.1 服务清单同步登记 SPA 静态服务；**HTTP 接口清单/权限矩阵/DDL/SQL/枚举/错误码零变化**（页面切换的加载反馈与失败恢复是前端框架职责，归 PageSpec panel-core v1.3 第 7 节） | 1.2 / 1.3 / 5.1 |
| v2.4 | 2026-11-24 | rule_added / rule_changed | 安全入口路径缺陷修复增量 D3（输入 prd v1.7、d0-clarification-panel-core-entry-path-2026-11-24.md，用户拍板方案 A「完整前缀」，缺陷「安全入口开启后面板在浏览器里打不开」）：**规则新增 D-P20**（入口文档基址注入与前端相对寻址：构建 `base: './'` + 服务端下发 index.html 注入 `<base href="/{entryPath}/">`〔未开启 `/`，读态失败 fail-closed 404 同 D-P03〕+ 前端统一应用基址辅助函数供路由/请求/WebSocket/图标/自动重新加载加前缀；设置页开启/重新生成/关闭成功后整页跳转到新地址）；**规则变更 D-P19④**（index.html 字节数表述随 `<base>` 注入更新为约 460~480 字节）；**HTTP 接口清单/权限矩阵/DDL/SQL/枚举/错误码零变化**（EntryPathGuard「不带前缀一律 404」语义不变，不依赖 Cookie；呈现与交互归 PageSpec panel-core v1.4 Card 2 与第 7 节） | 1.3 / 6.1 |
| v2.5 | 2026-11-28 | interface_added | CLI 管理通道扩展（用户实测反馈两项，/pipeline 增量）：①**+`disable-2fa`** 紧急关闭两步验证（清除目标用户 TOTP/passkey/恢复码，-yes 确认门，单事务+审计 second_factor_disabled〔新动作码，枚举池同步〕，救援菜单 +第 11 项交互确认入口）——两步验证丢失时免重装救回；②**+`visit-urls`** 访问话术命令（安装脚本收尾消费，install.sh 同步改造）：话术按初始化态自适应（已初始化不再说「完成初始化向导」）、地址绑定域名仅列域名并附注（HostGuard 语义对齐）、status/启动日志共用同一 accessURLs 结论；HTTP 接口/DDL/错误码零变化 | 4.1.4 / 3.4 |
| v3.0 | 2026-11-30 | interface_added / rule_added / rule_changed | v0.7 迭代增量 D3（输入 prd-panel-core.md v1.8、D1 三文档 v1.4，d0-clarification-v0.7-iteration-2026-11-30.md A3/B6/E1 + 文档同步包）：**新增接口 1 个——POST /panel/config/update-session**（B6 会话时长设置：admin+CSRF，req 两项秒数整体替换，范围 60s..30d 且空闲 ≤ 绝对；写配置文件 session.* 两键、原子写、审计追加失败补偿回写；**需重启生效**，detail.session 扩为 {运行值, effectMode, pending, lockedByEnv}——D-P23；关闭 D-P08「只读透传」口径）；**配置变更通知钩子扩入口路径变更**（A3：ConfigChangeHook +OnEntryPathChanged，触发点 config/update 的 entryPathEnabled 翻转与 regenerate-entry-path，事务提交后同步调用、失败不阻断；CLI 独立进程不触发——D-P21）；**内部端点豁免提供方登记与收口**（S-07：INTERNAL_EXEMPT_PREFIXES 入口/域名网关豁免登记；收口=嵌套于非当前入口前缀之下的内部端点路径一律标准 404，不落入 SPA 兜底——封堵依赖方配置滞后窗口的访问校验绕过——D-P22）；**接口访问频次管控中间件**（E1：global/auth 双令牌桶、认证入口集合 AUTH_RATE_LIMIT_PATHS、内部回环通道与页面静态文件不计入、WebSocket 仅计握手、超限 HTTP 429 + Retry-After + 包络、内存态——D-P24；链序 Entry → Host → RateLimit → 引擎）；**来源地址解析与可信代理**（E1：engine.SetTrustedProxies(ratelimit.trusted_proxies)、仅认 X-Forwarded-For 自右向左取首个非可信地址、其它转发头不采信、回环不隐式可信，account-auth/terminal/请求日志同采——D-P25）；**GET detail 响应 additive 扩展**：session 组 +effectMode/pending/lockedByEnv、+rateLimit 组（阈值/可信代理/clientIp 只读透传）；**错误码**：PANEL_013 SESSION_ENV_LOCKED、PANEL_014 CONFIG_FILE_WRITE_FAILED 接力；**跨模块公共错误码 RATE_LIMITED** 由本模块定义并声明（HTTP 429，供全模块引用）；**审计动作码** +panel_session_timeout_changed；**配置键** +ratelimit.global_per_minute（默认 600）/ratelimit.auth_per_minute（默认 20）/ratelimit.trusted_proxies（默认空）；常量 +UPDATE_CHECK_TIMEOUT=10s/SESSION_TIMEOUT_MIN·MAX/AUTH_RATE_LIMIT_PATHS/RATE_LIMIT_*；**文档同步（对齐实况）**：更新检查版本源已装配（GitHubReleaseSource，v0.6.2 落地；订正 1.5/3.2/3.4「待对齐-1 未锁定」表述）与 CLI 命令族（+version 行、+交互式管理菜单行、reset-password 锁定态提示、disable-2fa 成功后不输出 restart 提示、visit-urls 多余参数不校验、-config 通用标志、CLI 独立进程不经配置变更通知）；领域服务 +4（ConfigChangeNotifier/SessionConfigWriter/RateLimiter/ClientIPResolver 装配）；仓储契约 +SessionConfigStore、RateLimiter；5.1 +RateLimit/来源地址解析/配置变更通知钩子/RATE_LIMITED 四行并修订 Entry/Host/透传区/链序四行；**零 DDL 零迁移零枚举变更**（config_effect_mode 取值不变，仅说明扩展）；M1~M5 增量重跑通过 | 1.1/1.2/1.3（D-P08 修订、D-P21~D-P25）/1.4/1.5/2.2/2.3/3.1/3.2/3.3/3.4/4.1.1/4.1.2/4.1.4/4.1.5/5.1/5.3 |
| v3.1 | 2026-11-30 | rule_changed / rule_added | 跨模块登记轮（主会话安排；输入 api-site-mgmt.md v3.0 D-22/5.1、api-cron-backup.md、api-terminal.md，prd-panel-core.md v1.9）：**rule_changed：D-P15 挑战注入候选限定**——HTTP-01 验证入口注入的候选 server 块只取自「已被 nginx 加载的配置文件」（消费 site-mgmt 配置加载结论 IncludeDetector：自 nginx.conf 逐层展开 include 关系得到已加载文件集合，纯文件解析不调用 nginx 二进制）；结论 ok 且无已加载候选 → PANEL_008 data.reason「未找到已被 nginx 加载的 80 端口站点配置，请检查 nginx 主配置的 include 设置」（不写入未被加载的文件）；结论 partial/unknown 不限定、沿既有择一规则；1.5/3.2 site-mgmt 行 +配置加载结论消费、5.1 +「配置加载结论（IncludeDetector）」行、PANEL_008 说明 +新分支（码不变）；**rule_added：3.4 配置项 +「他模块配置键汇总登记」表**（v3.1 起：cron.mongodump_bin〔cron-backup〕、terminal.paste_confirm_lines / terminal.paste_confirm_chars〔terminal〕——均配置文件载体、重启生效；仅登记，权威定义在所属模块文档）；批3 监控快照 net 组新增逐网卡 interfaces[]（纯增量）——panel-core 仪表盘仅提供页面框架挂载、不逐字段消费快照结构，零影响不另登记；**HTTP 接口/权限矩阵/DDL/SQL/枚举/错误码零变化**；M1~M5 增量重跑通过；依据指针同步 D1 三文档 v1.5 | 1.3（D-P15）/1.5/3.2/3.4/5.1/6.1 |
| v3.2 | 2026-11-30 | rule_changed / rule_added / field_added | 用户裁决落实轮（输入 prd-panel-core.md v1.10；裁决：可信代理默认信任本机回环地址、其余手工登记、不内置 CDN 地址段）：**rule_changed：D-P25 键名与默认值**——配置键由 `ratelimit.trusted_proxies` 改为配置文件顶层 `trusted_proxies`（环境变量 DOUGONG_TRUSTED_PROXIES 逗号分隔可覆盖；该值同时决定限流分桶、登录锁定计数、审计来源、终端来源记录的取值，不归属访问频次节），默认值由 [] 改为 ["127.0.0.1", "::1"]；解析语义不变（仅当直连对端属列表才读 X-Forwarded-For，自右向左取首个非可信地址）；「回环不隐式可信」改述为「信任只来自配置，回环信任以默认值表达」；3.4 配置项表该行改写；3.1 中间件链行/3.2 依赖行/5.1 来源地址解析行/4.1.4 说明同步；**field_added：GET /panel/config/detail 响应 rateLimit 组 +trustedProxiesFromEnv:boolean**（additive：true=列表来自环境变量覆盖，页面据此刻意标注）；D-P21/D-P22 +现状注记（D-P22③ 已随 v0.6.11 落码〔提交 d6bd7f0〕；v0.7 待实现=D-P21 钩子与 D-P22 提供方登记；消费面随 api-db-tools.md v1.9 D-27 收窄）；**零新接口/零 DDL/零新错误码/零枚举变更**（旧键名不留兼容分支——配置文件为安装期生成，代码阶段一次性迁移）；M1~M5 增量重跑通过；2026-11-30 订正（不升版）：文档头「接口规约」由「无激活技术栈」改为 go-vue3 现状口径（沿 api-docker-mgmt.md / api-terminal.md 写法） | 1.3（D-P21/D-P22/D-P25）/3.1/3.2/3.4/4.1.4/5.1/6.1 |
| v3.3 | 2026-12-01 | rule_added | Gate 1 订正轮（05-reports/gate1-v07-panel-core-db-tools-2026-11-30.md，主会话裁定）：**W-08（rule_added，按 6.3「规则微调升 MINOR」升 v3.3）D-P23 补会话时长对已签发会话的生效语义**——绝对时长按「当前配置」对已签发会话做上限约束：生效到期 = min(签发时算定的到期时间, 签发时间 + 当前配置时长)；调小时长后重启面板时已超出新时长的会话即失效，调大不延长已签发会话；空闲时限每次请求按当前配置重算（业务规则权威归 api-account-auth.md v2.3 I-11/3.4，本模块为设置页写入口与 detail 下发侧；设置页文案同轮落 PageSpec panel-core Card 7）。**Gate 1 订正（不升版本）**：W-01 3.4 config_effect_mode 行「rateLimit 组无 effectMode 字段」注记订正为「detail.rateLimit 组同样含 effectMode 恒为 restart_required」（以 4.1.4 响应结构为准；枚举池行注记归主会话）；W-04 3.4「他模块配置键汇总登记」+cron.journalctl_bin（cron-backup v2.1 登记跨模块共用，亦供 service-mgmt journalx；权威定义 api-cron-backup.md 3.4）并补汇总注记例外句；W-03 输入行 D1 三文档指针 v1.5→v1.6、正文 api-site-mgmt.md v3.0→v3.1（更新记录行历史指针不动）；零新接口/零 DDL/零新错误码/零枚举变更；M1~M5 增量重跑通过；2026-12-01 登记（不升版本）：D-P25「消费面同采」与 5.1「来源地址解析口径」消费方清单 +firewall（批5 已确认其 D-16 名单规则来源地址经本口径取数）；**代码对齐订正（不升版本，2026-12-01）**：D-P25② XFF 判定逐字语义订正为 gin validateHeader 口径——链上任一项非法即整头无效退对端（原「全部非法才回退」与 gin 实现不符），全部条目均为可信代理时取最左一项（backend/tasks.md R4 报告 A-P29）；规则实质（保守、防伪造）零变化；错误码表 PANEL_001~014 行说明列文案逐字对齐 errcode 现行消息（c9312a3 口径） | 1.3（D-P23/D-P25）/3.4/5.1/6.1 |
| v3.4 | 2026-12-01 | interface_added / field_added / rule_added / rule_changed | 面板证书生命周期补发增量（输入 d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md F1~F9、prd-panel-core.md v1.11）：**新增接口 2 个（HTTP 11→13）**——POST /panel/cert/deploy〔admin+CSRF：证书表 valid/expiring_soon 且域名覆盖当前绑定域名的证书安装到面板，panel_cert 整行替换、source 随证书行、https_mode 联动 acme/imported，材料只读不改写，同事务审计 panel_cert_deployed；证书不存在复用 site-mgmt CERT_001、不可用/域名不覆盖 → PANEL_015 data={certDomains, bindDomain}〕、POST /panel/cert/detach〔admin+CSRF：删 panel_cert 行 + https_mode=off（一律 off 不降自签，裁定）+ 同事务审计 panel_cert_detached，响应 {httpsMode:"off", restartRequired}；证书表行不动〕——**规则新增 D-P26**（域名一致性治理：识别不自动申请 / 防重按域名 / 安装解除 / 续期跳过 / 生效提示 / 指纹供给，零迁移）；**field_added**：GET /panel/cert/status +bindDomain 与 cert.{domainMismatch, certDomains}〔SAN 不含 bind_domain=不符、无绑定域名视为相符〕、GET /panel/config/detail https 组 +bootMode/restartPending〔F6①，设置页常驻提示与 cert 页卡数据源〕；**rule_changed**：cert/request 防重按域名（域名不符放行替换式，修 D0 P2/R2）、4.1.3 自动续期跳过域名不符证书（F7）、D-P02/D-P06/I-P04 措辞订正（「to off 直接生效」「除关闭外即时生效」作废 → 配置即时保存、监听随重启生效，A-P3）；**CLI**：+https-off / cert-detach 两救援命令（--yes/--no-restart、systemd 询问后重启、非 systemd 只改配置并提示）、info +实际监听现场探测（修 D0 P6/R7）、救援菜单 12→14 项；**错误码** +PANEL_015（CERT_NOT_INSTALLABLE）+ CERT_001 复用登记行；**审计动作码** +panel_cert_deployed / panel_cert_detached（web/cli 双源）/ panel_https_forced_off（cli）——释义同步 api-account-auth.md v2.5 §3.4 字典（170→173）；**跨模块**：5.1 对外供给 +PanelCertFingerprinter 指纹 OHS（site-mgmt cert/list「已安装到面板」比对数据源）、消费 +PanelCertRecordReader（证书行与材料读取）；**零 DDL 零迁移零枚举取值变更**；M1~M5 增量重跑通过；**Gate 1 订正（不升版本，2026-12-01，05-reports/gate1-v070-panel-cert-2026-12-01.md）**：W-01 6.3 版本号规则改写为 env-mgmt/app-mgmt 同口径（additive 接口/字段新增升 MINOR、删除或改语义升 MAJOR、已发布版本不追溯重编——本轮 v3.4 升 MINOR 符合修订后规则）；W-03 5.1 PanelCertRecordReader 消费行删「材料路径」表述（与 site-mgmt 4.1.5 record 结构一致，路径属内部实现不下发）；W-04 输入行指针刷新（domain-model v1.17→v1.30、D1 三文档 v1.6→v1.7）；W-07 cert/deploy 校验说明与 PANEL_015 文案模板订正——bindDomain=null 时不产生域名不符态、前端文案固定两态单句不依赖两值非空（「证书不适用于当前绑定的域名」/「证书尚未签发成功或已失效」），data 仍带 certDomains/bindDomain（可 null） | 1.3（D-P06 订正、D-P13 修订、D-P26 新增）/3.3/3.4/4.1.1/4.1.3/4.1.4/4.1.5/5.1/5.2/6.1/6.3 |
| v3.6 | 2026-12-15 | rule_added | fix 轮（与 api-site-mgmt.md v3.3 互消费）：**OHS SyncIfFingerprint(certID, beforeFingerprint, actor, trigger)**——site-mgmt 在续期/替换成功后调用。beforeFingerprint 为空，或当前面板指纹已不等于它（已解除或已换成别的证书）则零写入。否则经既有 PanelCertRecordReader 再读现行材料，配对有效则 panel_cert 整行替换，https_mode 随来源联动（acme/imported），审计 panel_cert_updated（detail={certId, trigger, source}；操作者是系统时 source=system，否则 web）。新证书不再覆盖绑定域名时仍回写，并记警告，域名不符仍由 cert/status.domainMismatch 呈现。TLS GetCertificate 热读 CertMaterial，新连接用新材料。回写失败返回错误，由 site-mgmt 记日志，不回滚网站证书操作。零新 HTTP 接口、零 DDL、零错误码。 | 4.1.4、5.1、6.1 |
| v3.5 | 2026-12-10 | field_added | fix 轮（用户实测反馈，无 D0；报告 05-reports/fix-env-mgmt-panel-core-2026-12-10.md）：**field_added——GET /panel/system/version data +goVersion/os/arch/startedAt 四项只读运行环境字段**（additive；runtime.Version/GOOS/GOARCH + 包初始化时刻 RFC3339）——关于页改三卡布局（版本信息/运行环境/项目，PageSpec admin panel-core v1.9 5.2），已运行时长由前端自 startedAt 起算并 30s 自刷；零新接口零 DDL 零错误码零枚举；受影响包测试与改动面规则重跑通过 | 4.1.4/5.2/6.1 |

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

语义化版本：vMAJOR.MINOR——**修订（Gate 1 W-01，2026-12-01，与 env-mgmt/app-mgmt 同口径）**：接口新增（additive，不破坏既有调用）升 MINOR；删除接口或改变既有语义（不兼容）升 MAJOR；字段/枚举/规则微调升 MINOR；已发布版本不追溯重编；本文档随模块迭代在 6.1 追加行。本轮 v3.3→v3.4 为 additive 接口/字段新增（cert/deploy、cert/detach、cert/status 与 detail 扩展字段），按修订后规则升 MINOR。
