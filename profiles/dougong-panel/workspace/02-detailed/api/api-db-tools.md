# 斗拱面板 数据库工具集成（db-tools）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v1.9 |
| 状态 | 稳定 |
| 最后更新 | 2026-11-30（v1.9 用户裁决落实：**D-27 收窄**——访问校验回环地址与 signon 回调改用不带入口前缀的规范路径〔入口开关均可达，不再随入口变化〕，随入口重写的只剩浏览器可见的 SignonURL；既有装机由惰性校正一次性迁到规范路径〔v0.6.11 收口后恢复工具可用的必要步骤〕；**迁移 025 批准**（db_tool.cred_synced_at，5.3 含升级测试要求）；**tool/list +landingLoaded**〔自动落地块所在目录是否被 nginx 加载——沿用 site-mgmt 加载结论，只提示不搬移〕；零新 HTTP 接口/零新错误码/零枚举变更；v1.8 见更新记录）。**跨模块登记（不升版本，2026-12-09）**：+进程内读契约 ToolDeployed（供 env-mgmt 卸载警示在用判定消费——api-env-mgmt.md v1.9 D-30 PanelUsageGateway；v0.7.1 用户裁决）；零 HTTP 接口变更、零逻辑变更（新增一个只读方法） |
| 输入 | prd-db-tools.md v1.5（完备性检查通过：G 5/5、T 适用 8/8、N 4/4；FR-01~16，v1.3 补登 v1.4~v1.6 已落码项 +FR-15 入口路径变更跟随 +FR-16 凭据变更传播；v1.4 FR-16 兜底口径改登录信息更新时间比对、FR-11 落地目录口径；v1.5 FR-15 收窄〔回环地址改规范路径，仅 SignonURL 随入口〕、FR-11 +落地块未加载提示）、domain-model.md v1.26（db_tool + tool_deploy_task 双聚合根、工具凭据值对象〔v1.7 曾记连接串指纹，v1.8 废止〕、**db_tool +cred_synced_at 列〔v1.8，迁移 025 已批准；domain-model.md v1.30 已登记，2026-12-01 Gate 1 W-02 确认〕**、工具条目投影、目录映射值对象、**落地引用 siteRef 值对象 +Port/AutoCreated**、关联领域对象 db_instance）、D1 三文档（BA v1.4/AA v1.5/FL v1.4，⚠️A1~A20 + 安全架构 BA 2.4 五道防线/AA 附录C）、d0-clarification-db-tools-integration-2026-11-19.md（拍板 Q1~Q3 + 安全底线）、**d0-clarification-dbtools-auto-landing-2026-11-19.md（拍板 Q1 自动落地+域名联动/Q1b HostGuard 内部端点豁免/Q2 reason 可见/Q3 安全不变）**、**d0-clarification-v0.7-iteration-2026-11-30.md（A3 烘焙侧——用户裁定备选落法：回环地址改规范路径/B7/文档同步 A4）**、**api-site-mgmt.md v3.1（D-22 配置加载目录识别与写入目录选择供给 / D-23 非站点配置文件排除——v1.8 消费登记）**、**api-database-mgmt.md v2.7（D-29/§4.9 登录信息变更通知提供方、ReadyInfo +CredentialsUpdatedAt——契约经主会话裁定统一）**、prd-env-mgmt.md v1.8（FR-08 Node 环境供给） |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3）；认证=HttpOnly Cookie 会话 + CSRF token（R-02，复用 account-auth）；鉴权=RBAC 两角色边界矩阵（ADR-018）+ 工具访问 admin 专属 gating（⚠️A10）；外部命令一律字面量参数数组（R-08）；**包络字段沿全项目既有契约 `message`（栈规约 §1 `msg` 的项目级统一偏差，沿 api-env-mgmt.md 等十二模块先例）；路径沿项目三段式 `/domain/resource/action`（G1-08，栈规约 §3 REST 形态的项目级裁剪）；分页沿项目 `page/pageSize + items/total` 先例** |

## 1. 模块设计概述

### 1.1 业务背景及目标

数据库工具集成是面板的数据库高级管理能力补位模块（用户 2026-11-19 拍板「宝塔式集成现成 Web 工具」，ADR-032）：集成 phpMyAdmin（PHP，管 MySQL/MariaDB）与 mongo-express（Node，管 MongoDB）两个现成工具，复用 env-mgmt 已管理环境（PHP-FPM 已就绪 + 本轮 +Node）与 site-mgmt 站点通道。**访问安全为不可妥协底线（Q2）**：工具仅绑 localhost（mongo-express 127.0.0.1:8081；phpMyAdmin 无独立端口），唯一访问路径=面板域下工具路径 nginx 反代，经 auth_request 校验面板会话 + admin 角色；phpMyAdmin signon 桥接（HMAC 令牌防伪 + 短时效 + 一次性 + vault 凭据 loopback 注入永不进浏览器）；mongo-express basic auth 面板生成经 nginx 服务端注入。凭据 AES-256-GCM 密文零回显（I-02）；卸载不删数据库数据；下载钉版本 + sha256；零遥测（R-09 下载用户主动例外）。面板内轻量浏览保留并存（Q3），治理台账仍归 database-mgmt。服务对象：admin 执行全部变更与工具访问；readonly 查看工具目录与任务（ADR-018），工具本体 gating 不可达（⚠️A10）。

**v1.3 增量（自动 nginx 落地轮，d0-clarification-dbtools-auto-landing-2026-11-19.md）**：实机 v0.1.15 根因——IP+端口直连面板未绑域名（install.sh Go 直连形态），nginx 无面板域 server 块，selectLanding 0 匹配→DBT_012 两工具均装不上；worker finish 吞 data.reason 任务详情看不到具体原因。本轮：**Q1 自动落地**（0 匹配自动建专用 nginx 块 dougong-tools.conf listen 18090，D-19）+**域名联动**（server_name 跟随绑定状态，未绑 _ /已绑 BindDomain+非匹配 Host 404 镜像 HostGuard，钩子主通道+惰性兜底，D-20）；**Q1b HostGuard/EntryPathGuard 内部端点豁免**（必修 bug：全局包装器误拦 gate/verify·signon/verify 致绑域名后 gating 失效，最小化豁免，D-21）；**Q2 reason 可见**（worker 错误文本含 data.reason，D-22）；**Q3 安全不变**（工具本体仅 localhost、自动块每请求 gating、signon/vault/ConfigApply R-06 全量适用）。**零新 HTTP 接口**（自动落地/域名联动/reason 均为 worker/钩子/错误文本内部机制）；tool/list DTO +landingPort/autoCreated（additive 可空）；Open URL 含端口口径（D-23）。

**v1.4 增量（落地块 HTTPS 轮，2026-11-28 实机取证）**：实机根因（v0.6.7 实测）——面板域名经 **Cloudflare 橙云代理**时浏览器与源站之间只经 CF 固定端口集（HTTPS: 443/2053/2083/2087/2096/8443）转发，**18090 永不可达**（ERR_CONNECTION_REFUSED）；**灰云（仅 DNS）直连**形态下面板 TLS 若为 Cloudflare Origin CA 证书（仅 CF 边缘信任，浏览器/Windows 按 `ERR_CERT_AUTHORITY_INVALID` 拒绝，设计使然非缺陷）且 HTTPS 部署会话 cookie 带 Secure 位时，http://域名:18090 工具落地 gating 收不到会话 cookie——两种主流形态下 http-only 落地块均不可用。本轮：**D-24 落地块 HTTPS 监听**（HTTPS 面板且 panel_cert 可用→自动块追加 `listen 2087 ssl`+ssl_certificate/key 行〔面板证书物化落盘 toolDir/landing-cert.pem·landing-key.pem 0600，nginx master root 读取〕+块外证书指纹注释〔证书轮换→conf 变更→reload 装载新证书〕；TOOL_LANDING_TLS_PORT=2087 编译期常量——2083 已被面板监听占用，2087 在 CF 代理端口集内，灰云直连同端口可达）+**toolBaseHost https 分支**（自动块+落盘实况具 2087 监听→URL `https://{域名}:2087/...` 覆盖，刷新失败窗口以磁盘实况为准不虚设 https）+**升级自愈**（旧版本 http-only 块经复用刷新/钩子/惰性校正补齐 TLS 行，证书轮换指纹行强制 conf 重写）+**tool/list +landingTlsPort**（additive 可空）。**零新 HTTP 接口/零 DDL/零新错误码/零枚举变更**；安全边界不变（gating/signon/R-06 全量适用；私钥仅 toolDir 0600 落盘，不经任何接口下发 I-P06/I-02 不变）。

**v1.7 增量（v0.7 迭代，d0-clarification-v0.7-iteration-2026-11-30.md A3/B7/A4）**：①**入口路径变更重烘焙（A3 烘焙侧，D-27）**——工具访问配置有三处写有安装时的安全入口路径（nginx gate location 的回环 proxy_pass、phpMyAdmin SignonURL、signon.php 回调地址），安全入口重新生成/开启/关闭后此前只能卸载重装；本版定稿「panel-core 配置变更通知钩子（主通道）+ 启动自愈 + 打开/安装时惰性校正（兜底）」三通道重烘焙（**v1.9 收窄**：回环地址改规范路径，见 v1.9 增量），与 panel-core 侧钩子扩展（api-panel-core.md v3.0 D-P21）为同一决策的两面；滞后窗口内带旧入口前缀的回环请求由提供方收口规则拒绝（api-panel-core.md D-P22：标准 404，不落入页面兜底——**封堵「入口路径关闭后 gate 子请求落到页面兜底得 200、访问校验被绕过」的缺口**），不放开访问。②**mongo-express 凭据变更传播（B7，D-28）**——mongo-express 的 Mongo 连接串安装时烘焙进 systemd 单元，database-mgmt 实例密码修改后须升级/重装才生效（原 prd 待对齐-5 保守口径）；本版定稿「消费 database-mgmt 登录信息变更通知 + 惰性校正」：改密后工具重开即可用新凭据连接（**v1.8 契约对齐**：惰性校正由连接串指纹比对改为登录信息更新时间比对，通知契约签名已与提供方对齐，契约以 api-database-mgmt.md §4.9/D-29 为权威——见 v1.8 增量与 D-28）。③**文档同步（A4）**——v1.4 D-24 / v1.5 D-25 / v1.6 D-26 已落码发布，本版起 PRD、D1 三文档、PageSpec 同步补登；本文档 1.2 边界⑬「HTTPS 工具落地 OUT」表述订正。**零新 HTTP 接口/零 DDL/零新错误码/零枚举变更**；安全边界不变（gating/signon/R-06 全量适用，I-02 凭据零回显不变）。

**v1.8 增量（契约对齐与跨模块登记，主会话裁定）**：①**D-28 口径统一**——推送：database-mgmt 提供 `RegisterCredentialChangeSubscriber(sub CredentialChangeSubscriber)`，订阅方接口 `CredentialChangeSubscriber { OnInstanceCredentialsChanged(ctx, instanceID int64) error }`，在实例登录信息提交成功后进程内调用，返回错误只记日志、不阻断凭据变更（main 装配期由 db-tools 注册）；惰性校正：`InstanceReadyForTool` 在 `ReadyInfo` 里返回 `CredentialsUpdatedAt`（RFC3339 UTC 字符串，从未配置为 null），本模块把「最近一次注入时的 CredentialsUpdatedAt」持久化在工具档案（db_tool 新列 cred_synced_at，明文列、不含凭据），在 tool/list、access/open、access/reopen 比对，不一致则先刷新；tool/list 的 `credentialStale` 语义=「档案时间戳 ≠ 当前 CredentialsUpdatedAt」。连接串指纹（mongoCredDigest 及 cred_cipher JSON 内指纹字段）废止，list 路径不再解密凭据。②**自动落地块目录选择（D-19① 修订）**——`landingConfPath` 由直接调用 nginxx.FirstWritableDir 改为调用 site-mgmt 的 `ManagedWriteDir`（api-site-mgmt.md v3.1 D-22：取「已被 nginx 加载且可写」的惯例目录；结论 partial/unknown 且无候选时回退首个实存可写目录并置 fallback=true），无可用目录映射 DBT_012 并呈现原因；dougong-tools.conf 已被 site-mgmt 排除出站点列表（面板自有配置名集合 NON_SITE_CONF_NAMES），落码时以测试锁定该集合包含 ToolLandingConfName。③**DDL**：db_tool +cred_synced_at（ADD COLUMN 迁移 025——v1.9 已批准）。**零新 HTTP 接口/零新错误码/零枚举变更**；安全边界不变（gating/signon/R-06 全量适用，I-02 凭据零回显不变——新列不是凭据）。

**v1.9 增量（用户裁决落实）**：①**入口路径变更的自动跟随收窄（A3，D-27 修订）**——访问校验子请求的回环地址（gate location 的 proxy_pass）与 signon.php 的回调地址改用**不带入口前缀的规范路径**（`{scheme}://127.0.0.1:{ListenPort}/dbtool/gate/verify`、`{scheme}://127.0.0.1:{ListenPort}/dbtool/signon/verify`）：两路径本就在内部端点豁免集合里，入口开启或关闭都可达，不再随入口路径变化；仍带入口前缀、需要随入口变更重写的只剩浏览器可见的 SignonURL（reopen 地址）及与之相关的路径项。既有装机（回环地址带旧前缀）由惰性校正一次性迁到规范路径——**与 v0.6.11 收口规则的关系**：升级到 v0.6.11（提交 d6bd7f0）后，入口关闭或重新生成时带旧前缀的回环地址已是 404（工具 500），这次迁移是让工具恢复可用的必要步骤，不能只靠重装。②**迁移 025 批准**：`025_dbtool_cred_synced_at.sql`（5.3，含升级测试要求）。③**tool/list +landingLoaded**：既有落地块所在目录未被 nginx 加载时只提示、不搬移、不新增迁移动作（与站点一致），提示口径沿用 site-mgmt 的加载检测结论。**零新 HTTP 接口/零新错误码/零枚举变更**；安全边界不变。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | 工具全景（目录+实况+依赖就绪度）、安装/升级/卸载（异步任务+sha256 校验+站点/服务落位+凭据生成）、任务台账观测、会话 gating 反代（内部鉴权端点）、signon 桥接（令牌签发/校验/凭据注入）、basic auth 注入与轮换、统一打开入口；**v1.3：落地自动供给（0 匹配自动建块/端口占用如实/幂等复用/两工具卸载清块，D-19）、域名联动（server_name 跟随绑定+钩子/惰性双通道刷新，D-20）、打开 URL 端口分支（D-23）、任务失败原因含 data.reason（D-22）**；**v1.4：落地块 HTTPS 监听 2087（复用面板证书物化，D-24）；v1.5：内部回环跟随面板 TLS（D-25）；v1.6：phpMyAdmin 程序目录迁出数据目录（D-26）**；**v1.7：入口路径变更重烘焙（gate 回环地址/SignonURL/signon 回调三处，钩子+启动自愈+惰性校正，D-27；v1.9 收窄：回环地址改规范路径，随入口重写的只剩 SignonURL）、mongo-express 连接凭据随实例登录信息变更自动刷新（通知+更新时间比对惰性校正，D-28）、tool/list 同步状态投影（entryPathStale/credentialStale）**；**v1.8：自动落地块目录经 site-mgmt 写入目录选择供给取「已被 nginx 加载且可写」的目录、落地块文件列入站点管理排除名单（D-19① 修订）**；**v1.9：tool/list 对「落地块所在目录未被 nginx 加载」如实提示（只提示不搬移，D-19⑨）** |
| 本模块不做（接口边界） | ① Python/其他工具/Redis 工具——OUT（⚠️A1）；② 工具内 readonly 细粒度映射——OUT（⚠️A10 整体 admin 专属）；③ 上游新版本检测/降级/自选版本——OUT（⚠️A4）；④ 任务取消——OUT（⚠️A3）；⑤ 运行环境代装——归 env-mgmt（依赖缺失软引导）；⑥ 实例/凭据/库/用户治理台账——归 database-mgmt（本模块消费凭据 OHS）；⑦ 认证/鉴权/审计本体——复用 account-auth；⑧ 页面外壳与导航——归 panel-core；⑨ 高级管理入口按钮渲染——归 database-mgmt PageSpec（v1.5 已兑现；本模块提供状态读契约与打开能力）；⑩ 面板内轻量浏览——归 database-mgmt S-56/S-57（保留并存 Q3）；**⑪ 自动配置防火墙放行——OUT（仅安装成功提示放行 ToolLandingPort〔TLS 态含 2087〕，firewall 联动归后续）；⑫ 工具端口用户可配——OUT（ToolLandingPort=18090 / TLS 端口 2087 均为编译期常量）；⑬ 工具落地块使用自有证书或自定义 HTTPS 端口——OUT（落地块 HTTPS 监听 2087 复用面板证书已随 v1.4 D-24 落地，v1.7 订正本行原「HTTPS 工具落地 OUT」表述；自有证书/端口可配仍 OUT）；⑭ 面板自身经 nginx 承载改造——OUT（不动面板 Go 直连形态）；⑮ 配置变更钩子与内部端点豁免的**提供**——归 panel-core（**v1.7：提供方已登记 api-panel-core.md v3.0——ConfigChangeHook +OnEntryPathChanged〔D-P21〕、内部端点豁免与收口〔D-P22〕；本模块为消费方/需求提出方**）；⑯ database-mgmt 凭据变更通知的**提供**——归 database-mgmt（v1.7：本模块登记消费契约 D-28；**v1.8：提供方已登记 api-database-mgmt.md §4.9/D-29（v2.5 新增、v2.6 签名对齐），契约以提供方为权威**）** |
| 与存储的关系 | SQLite 单文件（与全模块同库）；db_tool + tool_deploy_task 两表（5.3，迁移 013）；工具运行态/依赖就绪度零台账（systemd/站点/env-mgmt 实况实时探测投影）；signon 令牌消费台账内存态（P7 敏感，面板重启全部失效）；**v1.3：siteRef +Port/AutoCreated 为 db_tool.site_ref JSON 载荷扩字段（TEXT 列不变，零 DDL 零迁移，旧档案缺省 port=0/autoCreated=false 向后兼容）；自动落地块本体零台账（nginx 配置文件 dougong-tools.conf 为事实源）**；**v1.7：入口路径烘焙状态零台账（以磁盘实况判定，D-27）；v1.8：db_tool +cred_synced_at 列（迁移 025 ADD COLUMN，编号已批准；NULL=从未登记，旧档案首次打开补登记）——登录信息同步时间独立成列、不进 cred_cipher（list 比对不解密凭据），v1.7 曾设计的连接串指纹方案废止** |

### 1.3 设计决策

| # | 决策 | 理由 |
|---|------|------|
| D-01 | **资源段裁定 `dbtool`**：路径 `/dbtool/{tool,task,access,gate,signon}/{action}` 三段式（G1-08）；tool=部署档案与变更、task=任务台账、access=打开/重开与轮换（open=面板主动打开、reopen=SignonURL 重认证 GET 落地，v1.2）、gate/signon=内部安全端点。不用 `tool` 裸段（语义泛化与他模块潜在冲突），不用 `db-tool` 连字符（项目资源段先例均单词：env/task/service/db/sites） | 三段式硬约束；域前缀 dbtool 与模块名 db-tools 对应（db→dbtool 沿 database-mgmt→db 先例） |
| D-02 | **实时探测投影**：tool/list 每请求即时探测两工具实况（部署状态/版本/运行态/依赖就绪度），无缓存层、无陈旧回退，响应带 generatedAt；部署状态=db_tool 档案存在性+已装版本（面板自持）叠加运行态实况投影；探测失败字段为 null（不虚构运行态）；依赖就绪度消费 env-mgmt 环境实况（进程内读契约，PHP-FPM/Node/nginx 已装态）+ PHP 扩展检测（php -m 参数数组 R-08） | site-mgmt D-01/env-mgmt D-01 投影真实性同口径；domain-model v1.24 db_tool 运行态不持久化判定 |
| D-03 | **工具路径形态=面板域 server 块持久 location 注入**（关闭 prd 待对齐-3）：工具路径不落独立站点（site-mgmt site/create 为 server 块模型，不匹配路径反代形态），改为向**面板域对应 nginx server 块**持久注入工具 location（机制沿 panel-core injectChallengeLocation 先例〔acme.go:360-437，span 插入+备份回滚〕的持久化 variant，经 site-mgmt R-06 安全写入管线 OHS）。**落点选择**：panel_config.bind_domain 非空→server_name 匹配块（优先）；未绑定→面板反代站点块（site-mgmt 投影中 proxy_pass 指向面板监听地址者，nginxx ServerBlock.Proxy() extract.go:42-50 识别）；多候选→任务 failed 如实（DBT_012 data.reason 列出候选，操作者经站点管理明确后面板重试）；**无候选→自动创建专用工具落地块（v1.3 修订，D-19——不再直接 failed 拒绝，IP 直连未绑域名形态安装即可用；自动建块失败〔端口占用/目录不可用/写入失败〕仍任务 failed DBT_012 data.reason 如实）**。**落点引用 siteRef（v1.3 扩展）**：{file, index, serverName, scheme, **port, autoCreated**}——port=落地监听端口（既有 80/443 块 port=0 表默认），autoCreated=是否面板自动创建（清块判定用）；JSON 序列化落 db_tool.site_ref（TEXT 列不变零 DDL，旧档案缺省 port=0/autoCreated=false）。**注入内容**：工具 location（phpMyAdmin FastCGI/mongo-express proxy_pass）+ auth_request 指向内部 gate location + 内部 gate location（internal; proxy_pass 面板后端 /dbtool/gate/verify + X-Dbtool-Internal 秘密头）+ mongo-express Authorization 注入（include 秘密文件）；**卸载=撤除注入恢复原字节**（R-06 备份回滚同构）；**两工具均卸载后移除自动落地块（v1.3，D-19：autoCreated 判定，非自动块不动）** | D0 Q2「经面板 nginx 路径反代」拍板；panel-core ACME location 注入为已验证机制先例；独立站点形态与面板域 cookie scope 覆盖冲突（⚠️A7）；v1.3 自动落地 D0 Q1 拍板（cookie host-only 端口无关，IP:18090 同样携带 dg_session 供 gating 校验——自动块可行性关键） |
| D-04 | **异步任务与同工具互斥**：install/upgrade/uninstall 同步校验（toolType/依赖前置/已装态/在途互斥 DBT_003）→ INSERT tool_deploy_task（status=pending）与发起审计同事务 → 立即返回 taskId；worker goroutine（wg 编排，创建即触发）消费：running 落库 → 执行命令链 → 终态落库 + 终态审计 + **部署档案登记/更新/删除同事务**（I-C01）；互斥=创建事务内判定同 tool_type 存在 pending/running 即拒（SQLite 单连接写串行）；**重启恢复**：启动扫描 running 任务标 failed（error=「面板重启中断」），worker 不续跑（下载/npm 中断态不安全） | prd FR-03~06；与 env-mgmt D-04 同构（互斥粒度 tool_type） |
| D-05 | **下载分发钉版本 + sha256 强制**（⚠️A12）：phpMyAdmin 官方 tarball URL 编译期钉死（版本+sha256 常量表 D-13）；下载经 Go net/http（DOUGONG_MIRROR 同构拼接式镜像前缀，install.sh:38-45 先例）→ sha256 逐字节校验（失败=任务 failed error=sha256_mismatch，**不降级不跳过不安装**，已下载文件清理）→ 解压到面板管理目录（tar 解压经参数数组 R-08，防 zip slip 路径校验沿 file-manager FILE_009 先例）；mongo-express 经 npm install 精确版本（`npm install --global mongo-express@{version}` 参数数组；registry 镜像选项 `--registry` 同构）；下载/npm 为用户主动发起 R-09 例外（与 ACME 同判） | install.sh:122-129 sha256 校验先例；D0 安全底线 |
| D-06 | **phpMyAdmin 部署形态**：解压目录={TOOL_WEB_DIR}/phpmyadmin（v1.6 D-26 迁出数据目录；编译期常量）；config.inc.php 经模板生成（auth_type=signon + **SignonURL 指向面板重开落地端点 GET /dbtool/access/reopen?instanceId={instanceId}**〔v1.2 W3——SignonURL 为 phpMyAdmin 未登录/会话过期时 302 GET 重定向目标，须为 GET 可达载体，access/open 为 POST+CSRF 不可作 SignonURL；instanceId 经面板打开时 Set-Cookie 下发的非敏感实例标识 cookie `dg_tool_instance`〔HttpOnly，Path=/dbtool/phpmyadmin/，SameSite=Lax，仅 db_instance.id 非凭据〕承载，config.inc.php 模板经 PHP 动态拼接 `$_COOKIE['dg_tool_instance']`——工具路径在面板域下 cookie scope 覆盖〕 + SignonScript 服务端回调脚本 + blowfish_secret 随机生成密文存储）；**PHP-FPM pool 复用 env-mgmt 已装 PHP-FPM 默认 pool**（不新建 pool——site-mgmt php_fpm 站点模板对接已有 pool 先例 S-27-02；pool 实况经 PhpFpmGateway 读取）；工具 location 经 D-03 注入（FastCGI pass 至 PHP-FPM pool 监听地址 + SCRIPT_FILENAME 映射 + auth_request）；**PHP 扩展依赖检测**：php -m 输出比对必需清单（PHPMYADMIN_REQUIRED_EXTS=mysqli,mbstring,zip,gd,json,curl,openssl，D-13），缺失=DBT_001 拒绝并列出缺失项引导补装 | D0 复用积木取证（PHP-FPM 已就绪 service.go:94 版本化 unit 扫描）；扩展清单 D0 列举定稿 |
| D-07 | **mongo-express 部署形态**：npm 全局安装精确版本；systemd 服务单元 dougong-mongo-express.service（单元文件经秘密文件通道 0600 写入 + SysdGateway DaemonReload/启停，单元文件编译期模板：ExecStart=node {globalRoot}/mongo-express/app.js，Environment 注入 ME_CONFIG_MONGODB_URL/ME_CONFIG_BASICAUTH_USERNAME/ME_CONFIG_BASICAUTH_PASSWORD/ME_CONFIG_SITE_BASEURL=/dbtool/mongo-express/ + **bind 127.0.0.1:8081**〔ME_CONFIG_SITE_PORT=8081，**bind host 无 env 支持（v1.5 实机取证：mongo-express 1.0.0 config.default.js 仅 BASEURL/COOKIESECRET/SESSIONSECRET/SSL/GRIDFS 有 env，默认 localhost 被 Node 17+ 解析 ::1 单栈 IPv6 回环→nginx 127.0.0.1 proxy 502）——由包根 config.js 覆盖文件钉死 127.0.0.1（mongoExpressConfigJS，install/upgrade 在 npm install 后重写 0644；unit 无 bind env 行）**〕）；Mongo 连接凭据取自 vault（database-mgmt 实例凭据 OHS，D-10）构造 ME_CONFIG_MONGODB_URL（mongodb://user:pass@host:port/?authSource=admin，凭据 URL 编码）；**凭据仅经 systemd Environment 注入不进 argv/日志**（单元文件 0600 经 WriteSecretFileAtomic nginxx gateway.go:183 同构机制）；工具 location proxy_pass http://127.0.0.1:8081 + auth_request + Authorization 注入（D-08） | D0 Q2 拍板（bind 127.0.0.1:8081 + baseUrl 路径前缀 + env 注入）；R-08 参数数组 |
| D-08 | **basic auth 服务端注入与轮换**（⚠️A9）：面板生成随机强口令（crypto/rand 24B→base64url 32 字符，BOOTSTRAP_PASSWORD_BYTES 同值）；用户名固定 `dougong`；口令 AES-256-GCM 密文落 db_tool.cred_cipher（I-02 零回显）；nginx 注入经秘密文件 {dataDir}/tools/mongo-express-auth.conf（0600，内容=`proxy_set_header Authorization "Basic {base64(dougong:口令)}";`，工具 location include）——**口令明文仅生成与写秘密文件内存态，浏览器全程无感知**；轮换（access/rotate）=重新生成→更新密文+秘密文件+systemd env（ME_CONFIG_BASICAUTH_*）→重启服务→旧口令即时失效（同事务审计 dbt_credential_rotated，detail 不含口令）；**phpMyAdmin 无 basic auth**（signon 桥接，D-09），rotate 对 phpmyadmin 拒绝 DBT_009 | D0 Q2「mongo-express 面板设 basic auth」；nginx proxy_set_header 注入为服务端行为（浏览器不见凭据） |
| D-09 | **signon 桥接与令牌规约**（⚠️A8，安全核心）：phpMyAdmin auth_type=signon——浏览器访问工具路径未登录时 phpMyAdmin 重定向 SignonURL（**面板重开落地端点 GET /dbtool/access/reopen?instanceId={id}**，D-06，v1.2 W3）；**打开流程**：admin 经 access/open（toolType=phpmyadmin, instanceId）→ 面板签发令牌 → 返回工具 URL（附令牌片段）→ 浏览器经 gating 进入 phpMyAdmin → phpMyAdmin signon 流程执行 SignonScript（PHP 服务端脚本）→ **SignonScript 经 loopback HTTP POST 面板后端 /dbtool/signon/verify**（携令牌，D-11）→ 面板四重校验通过 → 消费 db-mgmt 凭据 OHS 取出 MySQL 凭据 → 响应 {user, password}（**仅 loopback 服务端通道，永不进浏览器**）→ SignonScript 设 $_SESSION['PMA_single_signon_user']/['password'] → phpMyAdmin 登录完成。**重认证流程（v1.2 W3，工具内 PMA 会话过期二次流程）**：phpMyAdmin 自身会话过期→302 GET SignonURL（reopen?instanceId={id}，浏览器顶层导航携面板会话 cookie dg_session 与 dg_tool_instance）→ reopen 经 admin 会话 gating（AuthRequired+RoleRequired admin，GET 无 CSRF）→ 校验实例就绪后 SignonService **重签新令牌**（sessionDigest=当前 gating 会话、instanceId 绑定、jti 新入台账）→ **302 回工具 URL（附新令牌片段）**→ 浏览器经 gating 再入 phpMyAdmin→SignonScript 再注入凭据（同打开流程后半段）——主打开流程（access/open）不变，reopen 为其 GET 重认证等价载体（4.1.4）。**令牌规约**：payload={jti(随机 16B hex), toolType, instanceId, sessionDigest(签发时会话标识), iat, exp}；签名=HMAC-SHA256(payload JSON, signon 密钥)；令牌=base64url(payload).base64url(sig)；**时效 SIGNON_TOKEN_TTL=60s**；**一次性**：消费台账内存 map[jti]consumed（TTL 清扫 goroutine 入 wg，面板重启全部失效=安全保守）；**四重校验**：①HMAC 签名（防篡改）②exp 时效（防过期）③jti 未消费（防重放，消费即标记）④instanceId 绑定+sessionDigest 匹配当前 gating 会话（防跨实例/跨会话重用）；signon 密钥=crypto/rand 32B，AES-256-GCM 密文落 db_tool.cred_cipher（phpmyadmin 项），密钥文件 dbtool-cred.key 0600（沿 db-cred.key 先例 vault.go:14-24） | D0 Q2 signon 桥接拍板；SignonScript 服务端回调为 phpMyAdmin 官方 signon 机制（凭据不经浏览器）；令牌四重校验对应 prd N2 四路拒绝 |
| D-10 | **实例凭据 OHS 消费**（进程内单向 db-tools→db-mgmt）：`ToolCredentialGateway { InstanceCredentialsForTool(ctx, instanceID int64) (ToolCreds, error); InstanceReadyForTool(ctx, instanceID int64) (ReadyInfo, error) }`——db-mgmt Service 实现（vault 解密仅服务端），main 装配注入；ToolCreds{Username, Password, Host, Port, Engine}（**明文仅服务端内存态，调用方用毕即弃，不落库不入日志不入审计**）；InstanceReadyForTool 校验实例存在+凭据已配置（credentialsSet）+引擎匹配（phpmyadmin→mysql/mariadb；mongo_express→mongodb）；未就绪→DBT_006 引导到 database-mgmt 配置凭据；**本模块不复制不持久化对方凭据**（domain-model v1.24 关联领域对象判定）；契约权威定义见 api-database-mgmt.md §4.9/§5.1（v2.4 同轮提供方登记） | 与 env-mgmt 消费 BootstrapAfterInstall 同构（api-database-mgmt.md §4.6 先例）；I-02 凭据零回显 |
| D-11 | **内部端点安全形态**（关闭 prd 待对齐-2，防 CSRF/越权）：**gate/verify**（nginx auth_request 子请求专用）与 **signon/verify**（PHP-FPM SignonScript 回调专用）均为内部端点，三重防护：①**loopback 源校验**（RemoteAddr 必须 127.0.0.1/::1，非 loopback 直接 HTTP 404 无包络——防探测，沿 HostGuard 标准 404 语义）；②**内部秘密头**（X-Dbtool-Internal: {随机秘密}，nginx/SignonScript 注入，面板比对；秘密=crypto/rand 32B hex 落 {dataDir}/tools/internal-secret 0600，安装时生成）；③**不挂会话/CSRF 中间件**（gate 消费只读会话校验 OHS 自行判定；signon 以令牌为凭据）——gating 为纯读校验无状态变更（CSRF 无攻击面：不产生副作用），角色判定服务端权威（不信任客户端声明）；**gate/verify 响应为裸 HTTP 状态**（200 放行/401 拒绝，auth_request 语义，无包络——nginx 仅认状态码）；signon/verify 响应为包络（成功 data={user,password}，失败 code=DBT_007/008/010）；**account-auth 无需新增 HTTP 接口**——gating 消费既有只读会话校验 OHS（VerifyWs 语义，session.go:59，同 I-11 判定只读不续期），account-auth OHS 消费已登记 api-account-auth.md v1.2（无新增 HTTP 接口） | auth_request 语义要求裸状态码；内部端点不对外暴露（loopback+秘密头双保险）；VerifyWs 只读不续期避免工具静态资源逐请求滑动续期写放大（会话续期经面板 API 正常发生；工具内停留超 idle 超时→gating 拒绝=安全预期，prd FR-07） |
| D-12 | **错误码族裁定：新 DBT 码族**（DBT_001~012）：工具域语义（依赖缺失/sha256/令牌三路/凭据未就绪等）与 DBM（引擎治理）/ENV（环境包操作）不同构，复用会语义混淆；鉴权/CSRF/越界复用 AUTH 族（AUTH_001/002/003/008）；内部端点拒绝用裸 HTTP 状态（gate）或 DBT 码（signon） | D0「新 DBT 码或复用，D3 裁定」；沿 ENV/DBM/SITE 各域独立码族先例 |
| D-13 | **编译期常量表**（⚠️A1/A12，关闭 prd 待对齐-4 部分；**v1.3 +TOOL_LANDING_PORT/TOOL_LANDING_CONF_NAME/TOOL_LANDING_BIND/INTERNAL_EXEMPT_PREFIXES，见 3.4，D-19/D-21；v1.6 +TOOL_WEB_DIR，见 3.4，D-26**）：PHPMYADMIN_VERSION=5.2.2（官方 tarball，sha256 编译期钉死——**具体 sha256 值后端落码时经官方发布页取证填入，设计侧钉版本不钉哈希文本**⚠️）；MONGO_EXPRESS_VERSION=1.0.0（npm 精确版本⚠️同上落码取证）；NODE_LTS_TRACK=22（NodeSource 22.x LTS 轨道，env-mgmt D3 定稿同步⚠️）；MONGO_EXPRESS_PORT=8081/MONGO_EXPRESS_BIND=127.0.0.1；TOOL_DIR={dataDir}/tools；TOOL_PATH_PREFIX_PHPMYADMIN=/dbtool/phpmyadmin/；TOOL_PATH_PREFIX_MONGO_EXPRESS=/dbtool/mongo-express/；PHPMYADMIN_REQUIRED_EXTS=mysqli,mbstring,zip,gd,json,curl,openssl；SIGNON_TOKEN_TTL=60s；TASK_OUTPUT_TAIL_LINES=200；DEPLOY_OP_TIMEOUT=600s；DOWNLOAD_TIMEOUT=300s；TASK_LIST_PAGE_SIZE=50 | D0 钉版本拍板；版本/sha256 具体值落码取证（设计不虚构哈希）；端口/前缀 D0 列举定稿 |
| D-14 | **升级=部署目录钉死新版本**（⚠️A4）：upgrade 前置已装（DBT_004）；目录版本=已装版本→DBT_011 如实拒绝（不虚构升级）；phpMyAdmin 下载新 tarball（sha256）→替换程序目录**保留 config.inc.php 与 signon 密钥**（conffile 保守先例 env-mgmt D-05）；mongo-express npm 重装新版本→重启服务（凭据注入形态不变）；升级不改变凭据与站点路径；档案版本随终态更新（I-C01） | ⚠️A4 拍板；配置不覆盖 |
| D-15 | **卸载保守与数据保全**（⚠️A5）：uninstall 前置已装（DBT_004）；执行链=停止并移除 systemd 服务（mongo-express）→撤除 nginx location 注入（恢复原字节，R-06）→删除程序目录/npm 包→删除 db_tool 档案与凭据密文（同事务+审计）；**绝不触及引擎数据目录与 db_instance 档案**（工具仅为访问通道）；强确认归前端（NModal 知情提示「高级入口不可用，轻量浏览与数据库数据不受影响」），服务端不硬阻断 | D0 安全底线「卸载不删数据」；instanceRemove 哲学 |
| D-16 | **审计动作码**（R-03 同事务脱敏）：`dbt_install_started / dbt_upgrade_started / dbt_uninstall_started / dbt_task_finished（终态，detail 含 action/status/error 摘要）/ dbt_tool_accessed（打开/访问开启，detail 含 toolType/instanceId，**不含凭据与令牌明文**）/ dbt_credential_rotated（轮换，detail 含 toolType，**不含口令**）`（category 均 change；object_type=db_tool/tool_deploy_task）；**gating 逐请求校验不落审计**（⚠️A11 防写放大）；signon 校验失败不落业务审计（安全日志通道 slog.Warn，拒绝事件归 D3 安全日志口径）；任务创建/终态与审计同事务（I-03 同构） | prd 第五部分 R-03/⚠️A11；ask 审计码要求（tool_installed/upgraded/removed/accessed 语义以 dbt_* 前缀承载，沿 env_* 命名先例） |
| D-17 | **混合模式（MIXED）声明**：全部对象实际为自管（无外部数据同步源；工具为本机部署通道非数据源），不设 manage_mode 字段，权限管控按角色区分（ADR-018 + ⚠️A10 工具访问 admin 专属） | 分册 Step 2 默认混合模式；本模块无托管侧 |
| D-18 | **Node 环境复用 env-mgmt 接口**（ask 明示）：本模块**不定义 Node 安装/管理接口**——Node 环境供给归 env-mgmt（POST /env/env/install envType=node，prd-env-mgmt.md FR-08）；本模块仅消费 env-mgmt 环境实况读契约（依赖就绪度）+ 依赖缺失软引导（PageSpec 指引链接）；**env-mgmt api 已登记 env_type 九值（api-env-mgmt.md v1.8，含 node/python；DDL CHECK 迁移与常量随其增量轮落定）——v1.0 所记「Node 增量待同步项」已闭环（2026-12-01 Gate 1 I-03）**；本模块 DBT_001 依赖判定以 env-mgmt 实况读契约返回为准，不硬编码枚举值数量 | 模块边界（D1 落定）；避免跨模块重复定义 |
| D-19 | **自动落地块（v1.3，⚠️A14，关闭 prd 待对齐-7 部分）**：selectLanding 0 匹配时自动创建专用 nginx 工具 server 块——①**文件**：{nginx 惯例目录}/dougong-tools.conf（文件名编译期常量 TOOL_LANDING_CONF_NAME；目录（**v1.8 修订**）=调用 site-mgmt 写入目录选择供给 `ManagedWriteDir(ctx) (dir, fallback, err)`（api-site-mgmt.md v3.1 D-22/5.1）取「已被 nginx 加载且可写」的惯例目录〔sites-enabled > conf.d > vhost.d 择首个〕，替换对 nginxx.FirstWritableDir 的直接调用；加载结论 partial/unknown 且无候选时供给方回退首个实存可写目录并置 fallback=true（沿 v1.3 行为，任务摘要如实注明「写入目录未被 nginx 确认加载」）；结论 ok 且无候选（ErrNoWritableLoadedDir）或目录探测失败→DBT_012 data.reason「nginx 配置目录不可用: {原因}」；已存在的落地块文件仍按幂等复用寻址，不因目录结论搬移文件；**落地块文件属面板自有配置**：dougong-tools.conf 列入 site-mgmt 的面板自有配置名集合 NON_SITE_CONF_NAMES（api-site-mgmt.md v3.1 D-23：不进站点列表、不参与存量证书识别），落码时以测试锁定该集合包含 ToolLandingConfName（db-tools 依赖 site-mgmt、无反向 import））；②**块模板**：`server { listen 18090; server_name {跟随绑定状态，D-20}; {内部 gate location + 两工具 location，4.4.4 同模板} }`——listen TOOL_LANDING_PORT=18090 绑定 0.0.0.0（编译期常量，避开常用端口，不可用户配 OUT）；③**端口占用探测**：建块前 net.Listen("tcp", ":18090") 探针（即探即放，参数化非常量拼接）——占用→DBT_012 data.reason「工具端口 18090 被占用，请释放后重试」（不静默换端口）；探针通过不保证 nginx 绑定成功，nginx -t/reload 失败仍沿 R-06 回滚+DBT_012 reason 兜底；④**幂等复用**：dougong-tools.conf 已存在（文件存在+块标记判定）则复用不重复建块，两工具共用一块（gate location 去重——已含则不重复注入）；⑤**写入**：经 ConfigWritePipeline.Apply(ctx, file, content, **allowNew=true**)（R-06 四步：备份→写入→nginx -t→失败字节复原+reload）；⑥**清块**：卸载撤除工具 location 后判定——db_tool 档案全空（两工具均卸载）且 siteRef.autoCreated=true → ConfigWritePipeline.Remove(ctx, file) 移除整块（恢复原字节=文件不存在态）；**非自动块（autoCreated=false）绝不动**（不误删用户站点）；块已不存在视为清块成功（幂等）；⑦**端口放行提示**：安装成功输出尾部含「请放行 TCP 18090 端口（防火墙/云安全组）」提示文本（仅提示不自动放行，OUT）；⑧**安全边界**：自动块公网可达但每请求 auth_request gating（D-11 不变），工具本体仍仅 localhost（⚠️A6）；⑨**未加载提示（v1.9，用户裁定：只提示、不搬移、不新增迁移动作，与站点一致）**：tool/list 对自动落地块给出 `landingLoaded`（4.1.4），结论**沿用 site-mgmt 配置加载检测**（IncludeDetector 已加载文件集合 / FileLoaded，与其站点列表 coverage 同源，不另设检测）——false 时提示「工具配置所在目录未被 nginx 加载，工具当前不可达」并引导检查 nginx 主配置的 include 设置或手工移动文件；面板不自动搬移、不提供迁移按钮；加载结论 partial/unknown 不下结论（null）；升级前已落在未加载目录的既有装机同此口径 | D0 Q1 拍板；v1.9 未加载提示为用户裁定（与站点 OUT-14「一键迁移不做」一致）；cookie host-only 端口无关（IP:18090 携 dg_session）为可行性关键；ConfigApply allowNew 既有 OHS 复用零新增契约 |
| D-20 | **域名联动（v1.3，⚠️A15，D1 裁定双通道）**：自动块 server_name 跟随 panel_config.bind_domain——①**未绑域名**：`server_name _;`（IP/任意 Host 可达）；②**已绑域名**：`server_name {BindDomain};` + 块内首行 `if ($host !~* "^{BindDomain}$") { return 404; }`（大小写不敏感全等镜像 HostGuard stripPort+EqualFold 语义〔hostguard.go〕——$host 不含端口，非匹配 Host 含 IP 直连一律 404，绑域名后工具也只认域名，对齐宝塔）；③**同步主通道=panel-core 配置变更钩子**：config/update bindDomain 变更成功（D-P12）→ panel-core 进程内通知已注册观察者 → db-tools LandingService 判定自动块存在则重渲染 server_name（含 if 行）经 ConfigApply 刷新；**钩子失败不阻断配置变更**（panel_config 权威已成功；panel-core 侧 recover+slog，db-tools 侧失败记日志）；④**兜底=惰性校正**：工具 install/open 时按当前 BindDomain（PanelAccess 实时读）比对自动块 server_name，不一致则 ConfigApply 刷新（自愈钩子失败/面板重启窗口）；server_name 已一致零写入（幂等）；⑤**钩子契约（消费方；提供方已登记 api-panel-core.md v3.0 D-P21）**：`ConfigChangeHook { OnBindDomainChanged(ctx context.Context, bindDomain string); OnEntryPathChanged(ctx, enabled bool, entryPath string)〔v1.7，D-27〕 }`——db-tools LandingService 实现，main 装配注册（沿 BootstrapAfterInstall OHS 先例）；bindDomain=""=解绑；调用为进程内同步（失败语义见③）；**panel-core 侧钩子提供归 api-panel-core.md 待同步登记（S-11-01），本轮不代改（v1.7：提供方已登记 api-panel-core.md v3.0 5.1/D-P21——闭环）**；⑥既有面板域落地块形态不受本决策影响（其域名约束经 HostGuard 同链） | D0 Q1 二次拍板（对齐宝塔「绑域名后仅域名访问」）；D1 裁定钩子主+惰性兜底（AA 附录B）；惰性校正失败不阻断打开（URL 仍按当前 BindDomain 生成，失败原因如实——降级口径：slog+任务输出/打开响应 reason 呈现） |
| D-21 | **HostGuard/EntryPathGuard 内部端点豁免（v1.3，⚠️A16，必修 bug，panel-core 机制侧变更；v1.7 提供方已登记 api-panel-core.md v3.0 D-P22）**：取证 cmd/dougong/main.go:487-488——EntryPathHandler→HostGuard 全局 net/http 包装器包裹整个 gin 引擎作用于全部路由；绑域名后 nginx auth_request 子请求/SignonScript 回调 Host≠域名→HostGuard 标准 404→gating/signon 失效工具全挂。**修复规约**：①豁免路径=内部 2 端点规范路径前缀 **/dbtool/gate/、/dbtool/signon/**（最小化，仅两前缀，编译期常量 INTERNAL_EXEMPT_PREFIXES）；②**HostGuard**：请求路径（EntryPath 剥前缀后的规范路径）命中豁免前缀→直通放行不做 Host 校验；非内部路径强校验不变（bind_domain 非空时 Host 不匹配含 IP 直连仍标准 404，fail-closed 不变）；③**EntryPathHandler**：内部端点不受入口路径限制——携入口前缀者剥前缀后放行（既有语义），**未携前缀但路径直接命中豁免前缀者亦直通**（**v1.9 起为内部调用方的主通道**——回环地址改用不带入口前缀的规范路径，入口开启/关闭均可达，不再依赖烘焙时效；v1.8 及之前内部调用方 URL 构造含 entryPath 烘焙〔A-DBT6〕，仅见于未迁移的旧装机）；④**豁免的是 Host/入口路径校验而非鉴权**——内部端点 LoopbackGuard+InternalSecretGuard+会话/令牌防护链全量不变（D-11，4.4.1/4.4.2）；非 loopback/无秘密头仍裸 404；⑤**落点归 panel-core**（middleware/hostguard.go+entrypath.go 机制侧变更，S-07-02/S-07-03）——**api-panel-core.md 待同步登记，本轮不代改**（v1.7：提供方已登记 api-panel-core.md v3.0 D-P22，含收口——闭环）；本模块登记需求与安全规约（4.4.5） | D0 Q1b 取证拍板；豁免范围最小化防探测面扩大（内部端点本就 loopback+秘密头双防护，Host 校验对其为误伤非安全增益） |
| D-22 | **reason 可见（v1.3，⚠️A17）**：worker finish 错误文本构造修复——取证 deploy.go:200-204 `msg := opErr.Error()` 仅「DBT_012: 部署操作失败」（errcode.Error()=symbol+message，errcode.go:28）吞 data.reason。**规约**：任务 failed 终态 error 文本 = `opErr.Error()`；若 errors.As 取 *errcode.Error 且 Data() 为 map 含非空 "reason" string → 追加 `": " + reason`（最终形态如「DBT_012: 部署操作失败: 工具端口 18090 被占用，请释放后重试」）；无 reason 载荷沿既有 symbol+message（不虚构原因）；**DBT_012 reason 细分文案**：端口占用/多候选清单/扫描目录失败/自动建块写入失败/注入失败/服务创建失败/文件回滚等（各执行步骤 WithData reason 如实携带）；task/list·detail 响应 error 字段即此文本（**DTO 形状不变，文本内容扩展**）；沿 env-mgmt worker 错误形态先例（worker.go:88/117/128 错误文本含具体原因） | D0 Q2 拍板（用户截图实证任务详情看不到原因）；输出尾部/终态定格/审计语义不变（D-04/D-16） |
| D-23 | **toolBaseHost 端口分支与 Open URL 口径（v1.3，⚠️A15）**：取证 deploy.go:689-701 既有 toolBaseHost 无端口分支（假定面板域经 nginx 80/443 承载）。**规约**：siteRef.**port≠0** → base = `{scheme}://{hostname}:{port}`——hostname 取 **BindDomain 优先**（PanelAccess 实时读），否则 **requestHost 去端口**（open/reopen 浏览器语境 Host 头 stripPort；安装期无请求语境且未绑域名→hostname 空时 base 动态回退沿 A-DBT6 既有语义，open 时必有请求语境故可定值）；scheme=siteRef.scheme（自动块=http，HTTPS 工具落地 OUT）；**port=0** 沿旧形态 base=scheme://host（既有面板域块 80/443）。**Open URL 形态**：自动块+未绑域名 → `http://{IP}:18090/dbtool/phpmyadmin/?dg_signon={token}`（IP 取请求 Host 去端口）；自动块+已绑域名 → `http://{域名}:18090/...`；既有块 → 旧形态不变；access/open 响应 url 与 access/reopen 302 Location 同口径；**dg_tool_instance cookie Path 不变**（/dbtool/phpmyadmin/ 路径级，端口无关 host-only 同域覆盖）；SignonURL（config.inc.php）烘焙基址同口径（安装期按当时绑定状态烘焙，域名变更后 reopen 重签时按当前 BindDomain 构造——烘焙时效沿 A-DBT6，惰性校正兜底块 server_name） | D0 Q1 拍板（Open URL 据此生成 IP:18090/域名:18090）；cookie host-only 端口无关保障跨端口会话与实例 cookie 可达 |
| D-24 | **落地块 HTTPS 监听与 toolBaseHost https 分支（v1.4）**：实机取证（2026-11-28，v0.6.7）——①Cloudflare 橙云代理仅转发固定端口集（HTTPS 443/2053/2083/2087/2096/8443），18090 经域名访问恒 ERR_CONNECTION_REFUSED；②灰云直连+面板 HTTPS（含 Origin CA/ACME）会话 cookie Secure 位→http://域名:18090 gating 收不到 cookie；③面板证书存 panel_cert 单行（GetCertificate 热读，磁盘无稳定文件路径）。**规约**：HTTPS 面板（PanelAccess.HTTPSEnabled）且 panel_cert 可用（CertMaterial 非 ErrNoRows/非空）→ **自动块追加 `listen 2087 ssl;`+`ssl_certificate "{toolDir}/landing-cert.pem";`+`ssl_certificate_key "{toolDir}/landing-key.pem";`**（面板证书每次刷新物化落盘 0600，nginx master root 读取；块外 `# Landing cert fingerprint: {sha256 前 16 hex}` 注释随证书内容变更→ConfigApply 触发 reload 装载新证书）；**toolBaseHost +tlsPort 参数**：自动块（autoCreated=true）且落盘实况具 2087 监听（lazyRefreshLanding 返回，刷新失败窗口以磁盘为准不虚设 https）→ URL `https://{hostname}:2087/...` 覆盖 http 口径；未绑域名+TLS→`https://{requestHost去端口}:2087`；**TOOL_LANDING_TLS_PORT=2087 编译期常量不可用户配 OUT**（2083 面板已占用；2087 在 CF 代理端口集内，灰云直连同端口可达）；建块探针 TLS 态加探 2087（占用→DBT_012 reason 如实）；**刷新对账扩展**（refreshLandingServerName→refreshLandingBlock）：server_name/if+TLS 行组+指纹注释按 desired 对账，全一致零写入（幂等），工具 location 注入字节不动；旧版本 http-only 块升级后经复用刷新/钩子/惰性校正补齐（升级自愈主通道）；TLS 材料供给失败（非「未配置证书」）→钩子跳过刷新保住既有 TLS 行（降级删行=HTTPS 落地悄然失联，OUT）；**install 输出尾部提示** TLS 态追加「、2087」（放行提示 D-19⑦ 同口径） | CF Fixed ports 文档（HTTP 80/8080/8880/2052/2082/2086/2095，HTTPS 443/2053/2083/2087/2096/8443）；Origin CA 证书仅 CF 边缘信任为设计使然（浏览器直连源站必 ERR_CERT_AUTHORITY_INVALID——灰云形态须 ACME 公信证书或橙云）；cert 指纹注释为「证书轮换→conf 变更→reload」的管线内机制（绕过 R-06 直 reload OUT） |
| D-25 | **内部回环调用跟随面板 TLS（v1.5）**：实机取证（2026-11-29，v0.6.8 用户服务器）——面板 HTTPS（Go TLS 监听 0.0.0.0:2083 tls=true）+自动块落地后工具一律 500：nginx error log `auth request unexpected status: 400`。根因=panelLoopbackBase/gate 子请求/signon.php 回调硬编码 `http://127.0.0.1:{ListenPort}`，而 TLS 面板的 Go 监听只讲 TLS——**Go TLS server 对明文 HTTP 请求回 400**（"Client sent an HTTP request to an HTTPS server"），auth_request 收到非 401/403 状态即给浏览器 500。v0.1.16 设计仅覆盖 IP 明文形态（tls=false），HTTPS 面板+自动块组合此前从未实机跑过。**规约**：①panelLoopbackBase scheme 跟随 PanelAccess.HTTPSEnabled（https→`https://127.0.0.1:{port}`）——gate 子请求与 signon.php 回调同一出处（**v1.9：base 不再拼接入口路径，固定为 `scheme://127.0.0.1:{ListenPort}`，D-27**）；②gate location HTTPS 态追加 `proxy_ssl_verify off;`——面板证书为托管形态（Origin CA/自签/ACME）无系统 CA 链，安全由回环地址+内部秘密头承载（D-11 三重防护不变，仅关公网语义的证书校验）；③signon.php HTTPS 态 curl 追加 `CURLOPT_SSL_VERIFYPEER=>false/CURLOPT_SSL_VERIFYHOST=>0`（同口径）。**部署事实补记（同机发现）**：用户机 nginx.conf 缺失 sites-enabled include 行（Ubuntu 定制）——面板 PriorityDirs 首选目录写入的配置从未被加载，18090 自 v0.1.16 起从未监听过（reload 成功≠文件被 nginx 加载）；应急=手工补 include 行；产品侧修复已定稿并于 v1.8 登记本模块消费——写入目录改经 site-mgmt 配置加载结论择定（api-site-mgmt.md v3.1 D-22 → 本文档 D-19① 修订），落地块被当站点导入（影子行）由其 D-23 非站点配置文件排除解决 | Go net/http TLS 端口对明文请求的标准 400 应答；auth_request 非 401/403 状态→500 语义；回环+秘密头为 D-11 安全边界（证书校验豁免仅回环目标，不涉公网） |
| D-26 | **phpMyAdmin 程序目录迁出数据目录（v1.6）**：实机取证（2026-11-30，v0.6.9 升级后 phpMyAdmin 403 复发）——程序树落 {dataDir}/tools/phpmyadmin，而 install.sh 每次运行（含升级）执行 `chmod 0700 "$DATA_DIR"`，nginx/PHP-FPM worker（www-data）穿不进数据目录；nginx index 模块对 index.php 遇 EACCES 即回 403（auth_request 的 401/403 不写 error log，仅此 403 会）。此前靠手工 chmod 0711 数据目录解套，但每次升级被重置，且会让数据目录下 0644 的库文件可被本机其他用户按路径读取。**规约**：①网页可见的程序树落 **TOOL_WEB_DIR=/var/www/dougong-tools**（/phpmyadmin 子目录）——与 ACME webroot（/var/www/dougong-acme，v0.1.7 同因迁移）同族：目录 0755/文件 0644 且与进程 umask 解耦（toolx ExtractTar 逐条目 Chmod 落定，含 os.MkdirAll 隐式创建的中间目录——自目标目录逐级向上到 root；{TOOL_WEB_DIR} 自身由 ensureWebDir 落定）；②秘密文件仍留 {dataDir}/tools（internal-secret/mongo-express-auth.conf 0600、phpmyadmin-fastcgi.conf〔nginx master 配置加载期读取，非 worker〕、落地证书物化文件）；config.inc.php/signon.php 随程序树 0644（PHP-FPM worker 须读；内含 blowfish 密钥与内部秘密头——后者在 nginx 注入配置里本为 0644 可读，D-11 三重防护〔回环+秘密头+会话〕不依赖其保密）；③TempDir（{程序目录}/tmp）粘滞位 1777 且经 Chmod 落定（os.MkdirAll 的 mode 受 root umask 022 削减为 0755——v0.6.9 实机「TempDir is not accessible」根因；fs.FileMode 的粘滞位是 os.ModeSticky 标志位而非 0o1000）；④档案 deploy_path 记录程序目录：卸载按档案白名单寻址（仅当前落位与旧落位 {TOOL_DIR}/phpmyadmin 可删，空值回退旧落位，其余拒绝——RemoveAll 由档案值驱动须 fail-closed）；升级遇旧落位档案→任务 failed、reason 引导「卸载后重新安装」（迁移=重解压+重烘焙配置+重注入 location，与重装同构，不做半迁移）；⑤数据目录保持 0700（手工放宽不再需要，升级不再复发）。**OUT**：SELinux 下 php-fpm 对 {TOOL_WEB_DIR}/tmp 的写权限标签（httpd_sys_rw_content_t——至多致 TempDir 警告不致不可用）归 RHEL 实机轮。 | 用户实机 403 复发取证 + install.sh:145-146；ACME webroot 迁移先例（worker 不可穿越 0700 数据目录）；ExtractTar umask 解耦经 Linux 实跑（umask 0077 下 0755/0644 + 变异检验）；卸载白名单与旧落位升级拒绝各有表驱动回归 |
| D-27 | **入口路径变更的自动跟随（v1.7，A3 烘焙侧；v1.9 收窄——用户裁定备选落法：回环地址改用不带入口前缀的规范路径）**：实况取证——v1.8 及之前的装机有三处写有**安装时**的安全入口路径（PanelAccess.EntryPath）：① nginx 内部 gate location 的 `proxy_pass`（`panelLoopbackBase(pa)+"/dbtool/gate/verify"`，templates.go:105）；② phpMyAdmin `config.inc.php` 的 SignonURL（signonURLExpr 的前缀，templates.go:147/166）；③ phpMyAdmin `signon.php` 的回调地址（`panelLoopbackBase(pa)+"/dbtool/signon/verify"`，deploy.go:367）。安全入口**重新生成**后：①的子请求带旧前缀被入口网关 404 → auth_request 得非 2xx → 工具 500；②③指向已失效的旧前缀地址 → 404。**关闭**后（v0.6.11 之前）：①落入 NoRoute 的 SPA 页面兜底得 200 → 访问校验被绕过——已由 v0.6.11 收口（提交 d6bd7f0，api-panel-core.md D-P22③）。**规约（v1.9）**：①**回环地址改规范路径**——gate location 的 `proxy_pass` 写 `{scheme}://127.0.0.1:{ListenPort}/dbtool/gate/verify`、signon.php 的回调写 `{scheme}://127.0.0.1:{ListenPort}/dbtool/signon/verify`（**不带入口前缀**；`panelLoopbackBase` 不再拼接 EntryPath，仅保留 scheme 跟随面板 TLS 态——D-25）。两路径位于内部端点豁免集合 INTERNAL_EXEMPT_PREFIXES（api-panel-core.md D-P22②：入口开启时未携前缀直通、关闭时本就直通），入口开启/关闭/重新生成均可达——**回环地址不再随入口路径变化**。②**仍随入口变更重写的只剩 SignonURL**（浏览器可见的 reopen 地址 `{EntryPath}/dbtool/access/reopen?instanceId=`——reopen 为面板后端接口、受入口网关约束，须携带入口前缀）；open/reopen 响应中运行时构造的工具 URL 不含入口前缀（工具路径由 nginx 直接承载），无需处理。③**三通道（消费面收窄）**——(a) **钩子主通道**：实现 panel-core `ConfigChangeHook.OnEntryPathChanged(ctx, enabled, entryPath)`（api-panel-core.md D-P21；钩子本体为 v0.7 待实现项），收到通知对已装工具执行 staleCheck→不一致项重写（入口变更时实际只需重写 phpMyAdmin 的 SignonURL）；(b) **启动自愈**：面板启动恢复（RecoverInFlight 同处）对已装工具执行一次 staleCheck——覆盖经服务器终端命令修改入口路径后重启面板的主路径，以及**既有装机回环地址的一次性迁移**；(c) **惰性校正**：access/open、access/reopen 与 install/upgrade 执行链在构造 URL 前执行 staleCheck，不一致项即重写。④**staleCheck（以磁盘实况为准，零台账）**——逐项判定：gate 标记 span 内须含 `proxy_pass {scheme}://127.0.0.1:{ListenPort}/dbtool/gate/verify;`（规范路径；**带入口前缀的旧形态判不一致 → 重写为规范路径**；scheme 须等于当前面板 TLS 态——D-25 自愈比对保留）；signon.php 须含 `{scheme}://127.0.0.1:{ListenPort}/dbtool/signon/verify`（同上）；config.inc.php 须含 `{EntryPath}/dbtool/access/reopen?instanceId=`（**唯一随入口路径比对项**）。文件读失败即判不一致；「不含」的比对对象为已存在的标记 span 内容——**标记 span 整体缺失不判不一致**（**代码对齐订正（2026-12-01，A-DBT29）**：原「任一不含即判不一致」按反义推演会把「文件被外部清空/标记被摘除」误判为待同步并重写注入，反而掩盖更大破坏；标记缺失由运行态探测与安装链负责——fail-closed 口径订正为「读失败判不一致、标记缺失不判」）。⑤**rebakeEntryPath（按项执行、一致项零写入，同文件串行化）**：(1) **gate location**（仅当回环地址非规范或 scheme 过期）——对已装工具 siteRef.File 去重后的每个文件：`stripMarker(content, markerKeyGate)` 移除旧 gate span → 按规范回环地址重新 `gateLocationInsert` → `ConfigApply`（R-06：备份→写入→`nginx -t`→失败字节复原+reload）；自动落地块与既有面板域块两形态均适用，gate 为两工具共享同文件只重写一次，**工具 location 注入字节与其余字节不动**；(2) **config.inc.php**（仅 phpmyadmin 已装且 SignonURL 前缀 ≠ 当前入口路径）——以当前 PanelAccess 重渲染 SignonURL 并整文件重写 0644（blowfish_secret 自档案密文解密取回不变、TempDir 取当前程序目录，D-26）；(3) **signon.php**（仅当回调非规范或 scheme 过期）——重渲染 verifyURL 并整文件重写 0644（https 态 curl 校验豁免同 D-25；内部秘密头取 ensureInternalSecret 既有值）。⑥**既有装机迁移与 v0.6.11 收口规则的关系（必要步骤）**：v0.6.11 落码 D-P22③ 后，入口路径关闭或重新生成时带旧前缀的回环请求被入口网关标准 404 → gate 子请求非 2xx → 工具 500；升级前已装机（回环地址带入口前缀）在入口变更后即不可用，**只有把回环地址迁到规范路径才能恢复**——卸载重装虽也能写入规范路径，但不应作为要求。因此升级到本版后：面板启动自愈与首次打开/安装的惰性校正**必须**执行 ④ 判定与 ⑤(1)(3) 重写——对所有旧装机统一迁移（消除回环地址对入口路径的依赖，而非仅对「入口已变更」的装机）；迁移完成前工具保持 500（拒绝而非放开，访问校验未被绕过）；迁移经 ConfigApply 走 R-06（`nginx -t` 失败字节复原）。⑦**失败语义**：钩子失败不阻断配置变更（panel-core 侧 recover+slog）；本模块任一步失败记日志、**已成功步骤不回滚**，惰性校正失败不阻断打开；**并行保护**：模块级互斥使 gate/域名/TLS 对各 nginx 文件的刷新串行执行（钩子、惰性、启动自愈、域名联动共用）。⑧**滞后窗口**：迁移完成前或 SignonURL 待同步期间，带旧入口前缀的回环请求由提供方收口为标准 404（api-panel-core.md D-P22③，不落入页面兜底）——**拒绝而非放开**；SignonURL 过期窗口内 phpMyAdmin 会话过期后的重认证 302 落到面板 404 页，打开工具时自动补齐。⑨**投影**：tool/list 每条目 `entryPathStale: boolean\|null`（staleCheck 结论；未装=null）——true 表示访问配置待同步（回环地址待迁到规范路径 / scheme 过期 / SignonURL 入口前缀过期），页面提示「访问配置待同步，打开工具时自动同步」。⑩审计：不新增审计码（入口路径变更本身已由 panel-core 审计） | v0.7 D0 A3（验收：重生成/关闭安全入口后工具「打开」可直接进入，钩子失败不阻断配置变更）；**v1.9 用户裁定备选落法**：回环地址走内部端点豁免集合即可达，无需随入口重写——把「随入口变更」的面收窄到浏览器可见的 SignonURL 一项，并消除「入口变更 → 工具 500」的窗口；既有装机迁移是 v0.6.11 收口后的必要步骤。gate 重写只动 gate 标记 span（R-06 其余字节恒不变）；config.inc.php/signon.php 整文件重渲染而非局部替换（D-25 v0.6.9 教训），走既有模板与 phpSingleQuoteBalance 回归锁 |
| D-28 | **mongo-express 登录信息变更传播（v1.7，B7；v1.8 契约对齐——契约以提供方 api-database-mgmt.md §4.9 为权威）**：实况——mongo-express 的 Mongo 连接串安装时烘焙进 systemd 单元（`Environment=ME_CONFIG_MONGODB_URL`，buildMongoURL(creds)，installMongoExpress），database-mgmt 实例登录信息修改（POST /db/instance/credentials，SetCredentials；及 root 密码修改等登录信息写点）后工具仍以旧串连接，须升级/重装才生效；phpMyAdmin signon 每次打开实时取 vault，无此问题。**规约**：①**推送（主通道）**——database-mgmt 提供进程内通知契约 `CredentialChangeNotifier { RegisterCredentialChangeSubscriber(sub CredentialChangeSubscriber) }`，订阅方接口 `CredentialChangeSubscriber { OnInstanceCredentialsChanged(ctx context.Context, instanceID int64) error }`：db-mgmt 在实例登录信息提交成功后同步调用已登记订阅方；订阅方返回错误**只记运行日志、不阻断凭据变更**（凭据已落库，失败由惰性校正兜底）；注册在 main 装配期完成（`dbSvc.RegisterCredentialChangeSubscriber(dbtoolsSvc)`，沿 ConfigChangeHook 先例）；调用参数只含 instanceID、不含登录信息——本模块经 InstanceCredentialsForTool 自行取新值。本模块实现：mongo_express 已装且档案 instance_id == instanceID → refreshMongoCredentials(trigger="hook")，失败返回错误；否则返回 nil；实现须幂等并尊重 ctx（提供方 D-30：单订阅方等待上限 30s，本模块刷新链路就绪等待 ≤5s）。**提供方已登记 api-database-mgmt.md §4.9/D-29（v2.5 新增、v2.6 签名对齐、v2.7 提供方义务定稿）——契约代码块以提供方为权威逐字引用，见 4.1.5**。②**refreshMongoCredentials**：取登录信息（未就绪→不刷新，记日志）→ 重渲染单元（mongoExpressUnit：MongoURL=新串；**basic auth 口令保持不变**——自 cred_cipher 解密取当前口令，nginx 注入配置不动；cookie/session 密钥重新生成——与轮换 D-08 同口径，仅使 mongo-express 自身登录态失效）→ `WriteSecretFile` 0600 → `DaemonReload` → `RestartUnit` → **就绪等待**：轮询本机 127.0.0.1:8081 TCP 可连（CREDENTIAL_REFRESH_READY_TIMEOUT=5s，超时不阻断、记日志）；**失败回滚**沿 D-08 四步链路口径（恢复旧单元文件 + daemon-reload + 重启，旧串继续生效直至下次尝试）。③**惰性校正（兜底）**——database-mgmt 的 `InstanceReadyForTool` 在 `ReadyInfo` 里返回 `CredentialsUpdatedAt`（RFC3339 UTC 字符串；从未配置过为 null，即 db_instance.cred_updated_at）。本模块在工具档案持久化「最近一次注入时的 CredentialsUpdatedAt」（db_tool.cred_synced_at，v1.8 新列，明文、不含凭据），在 **tool/list、access/open、access/reopen** 比对：不一致（含档案为 NULL 的旧档案）则先刷新——open/reopen 刷新成功后同事务回写 cred_synced_at；tool/list 只比对并投影 `credentialStale`（只读：不刷新、不解密凭据）。reopen 为 phpmyadmin 专属（credentialStale 恒 null），比对为空操作，契约点保持一致。**读取顺序固定**：先调 InstanceReadyForTool 取 CredentialsUpdatedAt、再调 InstanceCredentialsForTool 取凭据（顺序不可反——反序会在并发改密窗口把旧串标成已同步），登记值即该次读到的更新时间。**写入点**（每次以当前登录信息成功重渲染并重启单元之后，同事务回写）：install 终态落档、upgrade 终态（升级链同样重渲染单元）、refreshMongoCredentials 成功、access/rotate 成功。连接串指纹（v1.7 曾设计的 mongoCredDigest 及 cred_cipher JSON 内指纹字段）**废止**——未落码、无需回收；不再单设启动凭据扫描（面板重启后的首次 tool/list/open 比对即覆盖重启窗口）。D-27 的 staleCheck 比对回环 scheme 以自愈旧装机的机制不受影响。④**不变量 I-16**：mongo_express 档案 cred_synced_at = 最近一次成功写入单元时的实例登录信息更新时间——刷新成功后与审计同事务更新（I-03）。⑤**打开失败**：惰性刷新失败（回滚后）→ open 返回 DBT_012，data.reason「数据库连接信息同步失败: {原因}，工具暂不可用」（不虚构可连接）；实例未配置登录信息（Ready=false）仍走 DBT_006 既有口径。⑥**审计**：动作码 `dbt_credential_refreshed`（change，object_type=db_tool，detail={toolType:"mongo_express", instanceId, trigger:"hook"\|"lazy"}，**不含凭据**；通知触发 source=system，惰性触发 source=web、actor=打开者）。⑦**投影**：tool/list（mongo_express 条目）`credentialStale: boolean\|null`（语义=「档案 cred_synced_at ≠ 当前 CredentialsUpdatedAt」；未装=null；phpmyadmin 恒 null）供页面提示「连接信息待同步，打开工具时自动同步」（W-05 文案订正）；重复提交相同登录信息也会使更新时间前进并触发一次幂等刷新（无害重启） | v0.7 D0 B7（验收：改密后工具重开即可用新凭据连接，不再依赖升级/重装）；通知+时间戳比对双通道沿 D-20「钩子主 + 惰性兜底」先例——通知使改密后即时生效，比对覆盖通知丢失与重启窗口；以时间戳比对替代指纹（主会话裁定）：list 路径不解密凭据、密文 JSON 内不再维护派生字段；口令不变只换连接串：basic auth 为面板自身访问控制、与数据库密码无关，无需轮换；新列独立成列（不进 cred_cipher）正是为了比对不解密；关闭 prd 待对齐-5 |

### 1.4 领域对象总览

| 聚合根 | 域内对象/值对象 | 子流程 | 关联领域对象 |
|--------|---------------|--------|-------------|
| db_tool（主数据类子形态：部署档案+凭据密文，无状态机） | 工具凭据（值对象，basic auth 口令/signon 密钥密文内嵌；**v1.8：连接串指纹不入密文，另以档案列 cred_synced_at 记录登录信息同步时间，D-28**）、工具条目（实体，目录常量+实况投影不落库）、目录映射（值对象，编译期）、**落地引用 siteRef（值对象，v1.3 显式：{file,index,serverName,scheme,port,autoCreated} JSON 内嵌 site_ref 列，+port/autoCreated 零 DDL，domain-model v1.26）** | 无（signon 桥接为同步机制链路，令牌消费台账 P7 内存态；**v1.3：自动建块/域名联动/清块为任务链与钩子/惰性同步机制步骤，非子流程；v1.7/v1.8：入口路径重烘焙（D-27）与凭据刷新（D-28）同为通知/惰性校正的同步机制步骤，非子流程**） | **db_instance（database-mgmt）**：mongo-express 项目标实例持久引用 + 凭据 OHS 消费（D-10；**v1.7/v1.8：+登录信息变更通知消费与更新时间比对，D-28**）；phpMyAdmin signon 打开时实例绑定（令牌过程数据） |
| tool_deploy_task（主数据类子形态：四态任务状态机，非流程流转） | —（输出尾部/失败原因为聚合字段） | 无（任务状态机为聚合根本体，与 env_install_task/backup_run 同构） | 无（终态驱动 db_tool 档案登记为同域跨聚合协作，第 2 章） |

无领域事件与 MQ（单机单体；审计为进程内 OHS 出站调用）。

**功能类型判定**（分册 Step 1）：聚合根 db_tool/tool_deploy_task 存在、由本模块管理且有写操作、状态为**数据生命周期**（档案存在性+四态任务状态机，非审批流转）→ **主数据类子形态**；模块整体为「档案聚合根（db_tool）+ 单据聚合根（tool_deploy_task）+ 投影实体（工具条目）+ 安全机制服务集合（gating/signon/注入）」混合形态。据此裁剪：第 2 章启用（双聚合根跨聚合编排 I-C01）、4.2 按 db_tool_task_status 状态机填写、第 5 章必填（有 DDL）。

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| account-auth | 遵奉者 + OHS 消费 | 面板接口位于 Cookie 会话后（R-02，AuthRequired）；工具列表/任务两角色同等（ADR-018）、变更与打开/轮换 admin 专属（RoleRequired + AUTH_008）；写接口 CSRF（CsrfGuard）；审计写入 AuditService.Record（R-03 同事务脱敏）；**gating 消费只读会话校验 OHS（VerifyWs 语义 session.go:59，D-11）——account-auth 无需新增 HTTP 接口，OHS 消费已登记 api-account-auth.md v1.2** |
| panel-core | 消费其 HTTP 骨架 + 配置 + **钩子/豁免（v1.3）** | `/dbtool` 路由组挂载；外壳与菜单归 panel-core（B 批增量登记菜单「数据库工具」）；panel_config.bind_domain/监听地址/入口路径为 D-03 落点选择与内部端点 URL 构造输入（进程内读，PanelAccess=ToolAccessInfo{BindDomain,ListenHost,ListenPort,EntryPath,HTTPSEnabled}，toolaccess.go:17-23）；**v1.3：消费配置变更通知钩子（D-20，bindDomain 变更→自动块 server_name 刷新，ConfigChangeHook 进程内注册）+依赖 HostGuard/EntryPathGuard 内部端点豁免（D-21）——两者均为 panel-core 机制侧变更（v1.3 所记跨模块待同步项，v1.7 已闭环——见下）**；**v1.7：①钩子契约扩 OnEntryPathChanged——入口路径开启/重新生成/关闭后重烘焙 gate 回环地址/SignonURL/signon 回调（D-27；v1.9 收窄：回环地址改规范路径，入口变更只需驱动 SignonURL 重写与旧装机迁移）；②提供方已登记 api-panel-core.md v3.0（ConfigChangeHook D-P21、内部端点豁免与收口 D-P22）——v1.3 所记「跨模块待同步项」就此闭环；滞后窗口内带旧前缀的回环请求由提供方收口规则拒绝（404，不落入页面兜底；已随 v0.6.11 落码，提交 d6bd7f0）；③全部面板接口受 panel-core 访问频次管控（api-panel-core.md D-P24），本模块内部回环通道豁免限流** |
| env-mgmt | OHS 消费（进程内读契约） | 环境实况读契约（PHP-FPM/Node/nginx 已装态与版本，依赖就绪度数据源）；Node 环境供给归 env-mgmt（D-18，POST /env/env/install envType=node）；依赖缺失软引导回 env-mgmt 安装页（PageSpec 层）；**env-mgmt api 已登记 env_type 九值（api-env-mgmt.md v1.8，含 node/python）——原「Node 增量待同步项」已闭环（2026-12-01 Gate 1 I-03）** |
| site-mgmt | OHS 消费（进程内） | **ConfigWritePipeline OHS（R-06 四步安全写入管线泛化提供：Apply(ctx,file,newContent,allowNew)/Remove(ctx,file)，pipeline.go:21 applyPipeline 先例）**——D-03 location 注入/撤除经此通道；**v1.3：自动落地块创建（allowNew=true）/域名联动刷新/清块（Remove）同经此管线（D-19/D-20，configpipeline.go:18/:29 既有 OHS 零新增契约）**；nginxx 适配层共享（ExtractServers/ServerBlock.Proxy() 落点识别；**nginxx.PriorityDirs() 为惯例目录来源〔自动块目录选择自 v1.8 起改经 ManagedWriteDir，D-19① 修订〕**）；PhpFpmGateway pool 实况读取（D-06）；**已登记 api-site-mgmt.md v2.8（D-21/§5.1 同轮提供方登记）**；**v1.8：+消费写入目录选择供给 ManagedWriteDir（D-19① 修订：自动落地块新建目录取「已被 nginx 加载且可写」的惯例目录，替换对 nginxx.FirstWritableDir 的直接调用；无可用目录→DBT_012 并呈现原因）；dougong-tools.conf 列入其面板自有配置名集合 NON_SITE_CONF_NAMES（不进站点列表/证书识别），db-tools 侧测试锁定 ToolLandingConfName 在集合内——已登记 api-site-mgmt.md v3.1 D-22/D-23/5.1** |
| service-mgmt | 共享适配层 | SysdGateway systemd 网关共享（mongo-express 单元创建/启停/重启/移除/状态查询，进程内适配器非模块调用）；单元文件写入经秘密文件机制（0600） |
| database-mgmt | **OHS 消费（进程内，单向硬依赖）+ 被消费（读契约）** | 消费 ToolCredentialGateway（D-10：InstanceCredentialsForTool/InstanceReadyForTool，vault 凭据取出仅服务端）——契约已登记 api-database-mgmt.md §4.9/§5.1（v2.4）；**v1.7/v1.8：+消费登录信息变更通知（D-28：CredentialChangeNotifier.RegisterCredentialChangeSubscriber / CredentialChangeSubscriber.OnInstanceCredentialsChanged(instanceID) error——实例登录信息提交成功后进程内调用，订阅方错误只记日志不阻断；main 装配期由 db-tools 注册）+ InstanceReadyForTool 的 ReadyInfo +CredentialsUpdatedAt（additive，惰性校正比对依据）；提供方已登记 api-database-mgmt.md §4.9/D-29，契约以提供方为权威**；**被消费：ToolStatusForEngine 读契约（高级管理入口状态源，5.1）+ 打开能力共用（access/open）**——database-mgmt PageSpec 入口渲染已兑现（v1.5，D4 轮） |
| phpMyAdmin / mongo-express（外部现成工具） | ACL（适配器封装） | 工具协议（signon 回调/basic auth/env 注入/baseUrl）经适配器封装，工具内部模型不渗透面板领域模型；工具仅绑 localhost 经 gating 访问（⚠️A6/A7）；下载为用户主动 R-09 例外；工具本体遥测经配置关闭（phpMyAdmin $cfg['VersionCheck']=false） |
| nginx/PHP-FPM/systemd/npm（本机系统组件） | 数据源与动作通道 | nginxx/phpfpm/sysd 适配器 + npm runner（R-08 参数数组）；本机资源非外部业务系统对接 |

## 2. 跨聚合根设计

### 2.1 聚合根关系图

```
db_tool（部署档案+凭据密文）
   ▲ 终态驱动登记/更新/删除（同事务，I-C01）
   │
tool_deploy_task（部署任务四态机）── 同工具互斥（I-01，tool_type 粒度）

db_tool ── 目标实例引用（mongo-express 项）──▶ db_instance（database-mgmt，关联领域对象，凭据 OHS 消费 D-10）
db_tool ── 工具凭据值对象（密文内嵌）
工具条目（投影实体）── 部署状态 = db_tool 档案存在性 + 实况探测（无守门，经读取契约访问）
```

### 2.2 跨聚合根不变量

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-C01 | **任务终态与档案一致**：install succeeded → db_tool 档案登记（版本/路径/站点引用/服务单元引用/凭据密文）同事务；upgrade succeeded → 档案版本更新同事务；uninstall succeeded → 档案+凭据密文删除同事务；任务 failed → 档案不变（安装失败不留半档案） | worker 终态回写事务内编排（D-04）；违反=事务回滚任务终态与档案同失败 |
| I-C02 | **凭据密文与部署落位一致**：basic auth 轮换 → db_tool.cred_cipher 替换 + nginx 秘密文件更新 + systemd env 更新 + 服务重启，四步链路失败回滚（密文不更新，旧口令保持有效）；signon 密钥随档案创建/删除 | 轮换编排事务+文件回滚（D-08）；失败=DBT_012 如实呈现 |
| I-C03 | **卸载数据保全**：uninstall 执行链不触及引擎数据目录与 db_instance 档案（跨域硬约束） | 执行链白名单（仅工具目录/单元/注入配置/本域档案，D-15） |
| I-C04 | **自动落地块与档案一致（v1.3）**：自动块存在 → 至少一个 db_tool 档案引用之（siteRef.autoCreated=true）；两工具均卸载 → 自动块移除（ConfigRemove）；非自动块（autoCreated=false）任何动作不触及；域名联动刷新不改块存在性仅改 server_name 值 | 清块为卸载执行链步骤（终态事务前，D-15/D-19⑥）：失败=任务 failed DBT_012 reason、档案不变（I-C01）；块已不存在视为成功（幂等）；残留块下次安装幂等复用自愈 |
| I-C05 | **mongo-express 单元连接串与实例当前登录信息一致（v1.7，D-28；v1.8 改登录信息更新时间比对口径）**：mongo_express 档案 cred_synced_at（最近一次成功写入 systemd 单元时实例的登录信息更新时间）= database-mgmt 当前 InstanceReadyForTool.ReadyInfo.CredentialsUpdatedAt；不等（含档案为 NULL 的旧档案）即判「待同步」，在收到登录信息变更通知、打开工具时刷新 | 刷新编排（单元写入 + 失败回滚 + cred_synced_at 与审计同事务更新，D-28）；违反=下次 tool/list 如实标记待同步、打开前惰性刷新兜底 |

> I-C04 补注（v1.7，D-27）：入口路径重烘焙仅重写自动块/既有块中的 **gate 标记 span**（proxy_pass 回环地址），不改块存在性、不动工具 location 注入字节与 server_name/TLS 行组——与 I-C04「自动块与档案一致」不冲突。

### 2.3 跨聚合根编排

| 编排 | 触发 | 步骤 | 一致性 |
|------|------|------|--------|
| 安装落档 | install 任务 succeeded | worker 终态事务：INSERT db_tool（凭据密文+部署引用）+ UPDATE task 终态 + 终态审计 | 同事务原子（I-C01） |
| 升级换版 | upgrade 任务 succeeded | worker 终态事务：UPDATE db_tool.version + UPDATE task 终态 + 审计（凭据/路径不变） | 同事务原子 |
| 卸载除档 | uninstall 任务 succeeded | worker 终态事务：DELETE db_tool + UPDATE task 终态 + 审计（部署解除在执行链先行完成） | 同事务原子 |
| 凭据轮换 | access/rotate（同步） | 生成新口令→更新秘密文件+systemd env→重启服务→成功后 UPDATE cred_cipher+审计（同事务）；失败回滚文件 | I-C02 |
| 自动建块（v1.3） | install 任务执行链 selectLanding 0 匹配 | 端口探针→渲染块模板（server_name 按当前 BindDomain）→ConfigApply(allowNew=true)→siteRef{port=18090,autoCreated=true}→工具 location 注入 | 执行链步骤（失败=任务 failed DBT_012 reason，I-C01 档案不变） |
| 域名联动刷新（v1.3） | panel-core bindDomain 变更钩子（主）/ install·open 惰性校正（兜底） | 自动块存在判定→server_name 比对（一致零写入）→重渲染块（server_name+if 行）→ConfigApply | 幂等同步（钩子失败不阻断配置变更，记日志+惰性自愈，D-20） |
| 卸载清块（v1.3） | uninstall 执行链（另一工具档案已不存在时） | 工具 location 撤除→两工具均卸载判定+autoCreated=true→ConfigRemove 整块 | 执行链步骤（I-C04；非自动块不动） |
| 访问配置自动跟随（v1.7 入口路径重烘焙；v1.9 收窄） | panel-core 配置变更通知 OnEntryPathChanged（主）/ 面板启动自愈 / open·reopen·install·upgrade 惰性校正（兜底） | staleCheck（gate 回环地址与 signon 回调是否为规范路径且 scheme 为当前值 / config.inc.php SignonURL 前缀是否为当前入口路径）→ 不一致项重写：gate 标记 span 重写（ConfigApply R-06）→ config.inc.php 重渲染（仅入口前缀过期）→ signon.php 重渲染（仅回调非规范或 scheme 过期）（D-27）；旧装机回环地址带入口前缀者经此一次性迁到规范路径 | 尽力同步：失败记日志、成功步骤不回滚；迁移完成前带旧前缀的回环请求由提供方收口规则拒绝而非放开（api-panel-core.md D-P22③，v0.6.11 已落码） |
| mongo-express 登录信息刷新（v1.7；v1.8 契约对齐） | database-mgmt 登录信息变更通知 OnInstanceCredentialsChanged（主）/ tool/list·access/open·access/reopen 的登录信息更新时间比对（兜底；list 只标记不刷新） | 取新凭据→重渲染单元（basic auth 口令不变）→daemon-reload→重启→就绪等待（≤5s）；失败回滚旧单元（D-28） | 单元文件回滚语义（D-08 同构）；成功后 cred_synced_at 与审计同事务更新（I-16）；订阅方错误只记日志不阻断凭据变更 |

## 3. 应用/基础设施层设计

### 3.1 接口规范

| 项 | 规范 |
|----|------|
| 路径格式 | `/dbtool/{resource}/{action}` 三段式（D-01）；资源单数（tool/task/access/gate/signon） |
| HTTP 方法 | 读=GET，写=POST（面板内部契约） |
| 响应格式 | `{"code": 0, "message": "ok", "data": {...}}`（全项目同一契约）；**例外：gate/verify 为裸 HTTP 状态（200/401，auth_request 语义，D-11）**；访问频次超限为 HTTP 429 + 包络 `RATE_LIMITED`（panel-core 全局中间件输出，v1.7 登记，api-panel-core.md D-P24） |
| 时间格式 | ISO-8601 UTC（公共约定） |
| 认证 | 面板接口复用 account-auth：HttpOnly Cookie `dg_session`（AuthRequired）；内部端点（gate/signon）不挂会话中间件（loopback+秘密头+自行校验，D-11） |
| CSRF | 全部面板 POST 动作须带 `X-CSRF-Token` 头（R-02）；GET 豁免（**含 access/reopen——SignonURL 302 GET 重定向载体须 GET 可达，无 CSRF 头可携；其安全性由 admin 会话 gating + 令牌 sessionDigest/instanceId 双绑定 + 一次性短时效承载，CSRF 诱导的 GET 仅能为已认证 admin 自身会话重开工具，无跨会话/越权面，v1.2**）；内部端点豁免（纯读校验/令牌凭据，无 CSRF 攻击面，D-11） |
| 中间件链 | 面板接口：AuthRequired → CsrfGuard（POST）→ RoleRequired（3.3 矩阵）；内部端点：LoopbackGuard → InternalSecretGuard → 服务层自行校验（gate 会话+角色/signon 令牌四重）；**v1.7：全部面板接口位于 panel-core 全局链之后（EntryPathGuard → HostGuard → RateLimit → 引擎中间件，api-panel-core.md 3.1）——超限响应为 HTTP 429 + 包络 RATE_LIMITED；内部端点豁免访问频次管控** |
| 用户类型标注 | 查看接口（tool/list、task/list、task/detail）：admin+readonly；面板写接口与工具访问接口（install/upgrade/uninstall/open/**reopen**/rotate）：admin（reopen 为 GET 重定向落地但 admin 专属，⚠️A10）；内部端点：非用户面（nginx/PHP-FPM 服务端调用） |
| DTO 可空纪律 | **JSON null ≠ TS undefined**：可空字段一律显式 `\|null` 下发（后端 *T 无 omitempty），前端类型逐形状对齐；未携带=null 语义的字段不出现（沿 database-mgmt v2.3 AL-003 先例）；**v1.3：tool/list +landingPort: number\|null / autoCreated: boolean\|null（additive 可空）——null 语义=未装（无档案）；已装=siteRef.port/autoCreated 投影（旧格式档案缺省映射 port=0/autoCreated=false，不虚构非零端口）**；**v1.4：tool/list +landingTlsPort: number\|null（additive 可空，D-24）——HTTPS 面板且面板证书可用=2087；未装/既有块/面板非 HTTPS 或证书未配置=null（不虚构）**；**v1.7：tool/list +entryPathStale: boolean\|null（D-27）/+credentialStale: boolean\|null（D-28）——未装=null；已装=staleCheck 结论 / 登录信息更新时间比对结论（v1.8：档案 cred_synced_at ≠ 当前 CredentialsUpdatedAt 即 true，比对不解密凭据；phpmyadmin 的 credentialStale 恒 null——signon 实时取 vault 无同步语义）**；**v1.9：tool/list +landingLoaded: boolean\|null（D-19⑨）——未装、落点为既有面板域块〔autoCreated=false〕或加载结论 partial/unknown=null（不下结论）；自动落地块且结论 ok=其文件是否在 nginx 已加载文件集合内；entryPathStale 语义随 D-27 收窄=「回环地址待迁到规范路径 / scheme 过期 / SignonURL 入口前缀过期」** |
| 接口面变更纪律（v1.3；v1.7/v1.8 重申） | **零新 HTTP 接口**——自动落地/域名联动/reason 可见/入口路径重烘焙/凭据刷新均为 worker 执行链/钩子/错误文本内部机制（selectLanding/toolBaseHost/staleCheck/rebakeEntryPath/refreshMongoCredentials 为进程内函数非接口）；既有 11 端点路径/方法/权限矩阵零变化；变更面=tool/list 响应 additive 字段（v1.3 landingPort/autoCreated、v1.4 landingTlsPort、v1.7 entryPathStale/credentialStale）+open/reopen URL 构造口径+task error 文本内容+内部端点网关豁免（panel-core 侧）；**v1.8 零新增**（契约对齐与目录选择供给均为进程内机制，DDL +1 列不改变接口面）；**v1.9 零新增**（变更面=tool/list additive 字段 landingLoaded 与内部机制收窄） |

### 3.2 依赖与约束

| 依赖 | 类型 | 约束 |
|------|------|------|
| account-auth 中间件 + VerifyWs OHS | 框架 + OHS | AuthRequired/CsrfGuard/RoleRequired；gating 消费只读会话校验（session.go:59，不得自建会话解析） |
| account-auth AuditService.Record | OHS | 操作审计（R-03）；任务创建/终态/打开/轮换与审计同事务；detail 脱敏（不含凭据/口令/令牌明文） |
| env-mgmt 环境实况读契约 | OHS（进程内读） | 依赖就绪度（PHP-FPM/Node/nginx 已装态）；Node 安装归 env-mgmt（D-18） |
| site-mgmt ConfigWritePipeline + nginxx + PhpFpmGateway | OHS + 共享适配层 | R-06 四步管线（location 注入/撤除/秘密文件）；落点识别（ExtractServers/Proxy()）；pool 实况；**v1.8：+写入目录选择供给 ManagedWriteDir（自动落地块目录，D-19① 修订；提供方已登记 api-site-mgmt.md v3.1 D-22/5.1）与面板自有配置名集合 NON_SITE_CONF_NAMES 排除登记（D-23，db-tools 测试锁定）；v1.9：+加载结论消费（IncludeDetector/FileLoaded）——tool/list landingLoaded 投影依据（D-19⑨）** |
| service-mgmt SysdGateway | 共享适配层 | mongo-express 单元生命周期与状态查询；不复制 systemd 通道实现 |
| database-mgmt ToolCredentialGateway | OHS（进程内单向） | vault 凭据取出（D-10）；凭据明文仅服务端内存态，本域不持久化；**v1.7/v1.8：+登录信息变更通知消费（CredentialChangeNotifier → CredentialChangeSubscriber，D-28；提供方已登记 api-database-mgmt.md §4.9/D-29，契约以提供方为权威）+ ReadyInfo +CredentialsUpdatedAt（additive）** |
| SQLite | 存储 | db_tool + tool_deploy_task 两表（5.3）；单连接写串行承载互斥与跨聚合同事务原子性 |
| panel-core | 框架 + **钩子/豁免依赖（v1.3；v1.7 提供方闭环）** | 路由组挂载 `/dbtool`；菜单登记；panel_config 读（bind_domain/监听/入口路径，PanelAccess）；**配置变更通知钩子（D-20/D-27：ConfigChangeHook.OnBindDomainChanged + OnEntryPathChanged——提供方已登记 api-panel-core.md v3.0 D-P21）；HostGuard/EntryPathGuard 内部端点豁免与收口（D-21——提供方已登记 api-panel-core.md v3.0 D-P22）**；panel-core 全局访问频次管控（api-panel-core.md D-P24）对内部回环通道豁免 |
| npm/PHP-FPM/nginx/systemd 本机二进制 | 动作通道 | R-08 参数数组；DEPLOY_OP_TIMEOUT/DOWNLOAD_TIMEOUT；全注入化（CI 预防） |

### 3.3 权限模型

角色：admin / readonly（panel_role）；无访客可达面；**工具本体访问整体 admin 专属（⚠️A10，gating 角色校验）**。

**接口权限矩阵**：

| 接口 | admin | readonly | CSRF | 备注 |
|------|-------|----------|------|------|
| GET /dbtool/tool/list | ✓ | ✓（ADR-018 全可看） | —（GET） | 目录+实况+依赖就绪度 |
| POST /dbtool/tool/install | ✓ | ✗（ADR-018 禁变更） | ✓ | 异步任务 |
| POST /dbtool/tool/upgrade | ✓ | ✗（同上） | ✓ | 异步任务 |
| POST /dbtool/tool/uninstall | ✓ | ✗（同上） | ✓ | 异步任务 |
| GET /dbtool/task/list | ✓ | ✓（ADR-018） | —（GET） | |
| GET /dbtool/task/detail | ✓ | ✓（ADR-018） | —（GET） | |
| POST /dbtool/access/open | ✓ | ✗（⚠️A10 工具访问 admin 专属） | ✓ | 访问开启审计 |
| GET /dbtool/access/reopen | ✓ | ✗（⚠️A10 工具访问 admin 专属） | —（GET 重定向） | SignonURL 重认证落地载体（v1.2 W3）；admin 会话 gating，重签令牌 302 回工具 URL；访问开启审计 |
| POST /dbtool/access/rotate | ✓ | ✗（ADR-018 禁变更） | ✓ | 仅 mongo_express |
| GET /dbtool/gate/verify | —（内部） | —（内部） | —（纯读） | nginx auth_request 子请求；loopback+秘密头；会话+admin 校验（readonly/无会话→401）；**HostGuard/EntryPathGuard 豁免（v1.3 D-21，绑域名后子请求可达）** |
| POST /dbtool/signon/verify | —（内部） | —（内部） | —（令牌凭据） | PHP-FPM SignonScript 回调；loopback+秘密头；令牌四重校验；**HostGuard/EntryPathGuard 豁免（v1.3 D-21，绑域名后回调可达）** |

数据权限规则：无行级隔离——工具全景与任务台账两角色可见集完全一致；角色差异体现在写接口与工具访问面（readonly 工具路径经 gating 401/403 不可达，界面打开/轮换入口不渲染）。readonly 越界由 RoleRequired 拦截返回 AUTH_008（附边界原因）。

> **v1.7 全局限流登记**：全部面板接口（上表面板面 9 端点）位于 panel-core 访问频次管控之后（api-panel-core.md v3.0 D-P24：全部接口较宽上限 + 认证入口更严上限；超限响应 HTTP 429 + 包络 `RATE_LIMITED`〔跨模块公共码，data.retryAfterSeconds/scope〕，前端统一拦截器提示）；内部端点 2（gate/signon）豁免限流（同为入口/域名校验的豁免集合，鉴权防护链不变）。本模块不定义限流错误码。

### 3.4 公共规范

**错误码**（DBT_ 前缀本模块新增 12 个，D-12；鉴权/CSRF/越界复用 account-auth 码族）：

| code | 标识 | HTTP 语义 | 说明 |
|------|------|----------|------|
| 0 | OK | 成功 | — |
| DBT_001 | DEPENDENCY_MISSING | 拒绝 | 依赖前置未满足（PHP-FPM/Node/nginx 未装或 PHP 扩展缺失，D-06）；data.missing=[{kind: env\|extension, name}]；引导到环境管理 |
| DBT_002 | INVALID_TOOL_TYPE | 参数错误 | 工具类型非法——toolType 不在 db_tool_type 两值内（R-14） |
| DBT_003 | TASK_IN_FLIGHT | 参数冲突 | 该工具已有任务进行中——同工具在途任务互斥（D-04，data.taskId 指向在途任务） |
| DBT_004 | NOT_INSTALLED | 拒绝 | 工具未安装（upgrade/uninstall/open/rotate 前置；data.installed=false） |
| DBT_005 | TASK_NOT_FOUND | 拒绝 | 任务不存在（台账实况） |
| DBT_006 | INSTANCE_NOT_READY | 拒绝 | 目标实例未就绪——目标实例未纳管/凭据未配置/引擎不匹配（D-10 InstanceReadyForTool）；data.instanceId?；引导到 database-mgmt |
| DBT_007 | TOKEN_INVALID | 拒绝 | 登录凭证校验失败——signon 令牌签名篡改/实例绑定不符/会话绑定不符（D-09 校验①④） |
| DBT_008 | TOKEN_EXPIRED | 拒绝 | 登录凭证已过期——signon 令牌过期（D-09 校验②，exp 超 60s） |
| DBT_009 | ROTATE_NOT_SUPPORTED | 拒绝 | 只有 mongo-express 支持重置密码（phpmyadmin signon 密钥无轮换入口，D-08） |
| DBT_010 | TOKEN_REPLAYED | 拒绝 | 登录凭证已使用，请重新打开——signon 令牌已消费（D-09 校验③，一次性防重放） |
| DBT_011 | ALREADY_CURRENT_VERSION | 拒绝 | 已是最新版本，无需升级——升级时目录版本=已装版本（D-14，不虚构升级） |
| DBT_012 | DEPLOY_OP_FAILED | 操作失败 | 部署/轮换操作失败（落点冲突/注入失败/服务创建失败/文件回滚等）；data.reason；**v1.3 reason 细分（D-19/D-22）：+「工具端口 18090 被占用，请释放后重试」（端口探针占用）/「nginx 配置目录不可用: {原因}」（v1.8：site-mgmt 写入目录选择供给返回无可用目录——nginx 实际加载的配置目录中无可写惯例目录，或目录探测失败；reason 含加载结论给出的原因）/「自动落地块写入失败: {nginx -t/reload 原因}」（ConfigApply 失败）/「域名联动刷新失败: {原因}」（钩子/惰性，不阻断配置变更/打开）/「清块失败: {原因}」；**v1.7 +「数据库连接信息同步失败: {原因}，工具暂不可用」（D-28，access/open mongo_express 惰性刷新失败并回滚后；2026-12-01 Gate 1 W-05 文案订正：原「连接凭据同步失败」——「凭据」为内部术语不入用户文案，D0 §4 文案纪律，与聚合侧「连接登录信息」用词统一）**；reason 经 worker 错误文本承载至 task.error（D-22）或接口 data.reason（open），接口侧 data.reason 形状不变** |
| AUTH_001/002/003/008 | （复用） | — | 未登录/过期/CSRF 失败/readonly 越界（account-auth 归口） |

> 内部端点拒绝语义：gate/verify 失败=裸 HTTP 401（无包络，D-11）；signon/verify 失败=包络 DBT_007/008/010（HTTP 200）；loopback/秘密头校验失败=裸 HTTP 404（防探测，D-11）。任务执行链失败（sha256_mismatch/下载超时/npm 失败等）落 task.error 文本分类（非接口错误码，worker 终态语义沿 env-mgmt 先例）。**v1.3 task.error 文本构造规约（D-22，⚠️A17）**：`error = opErr.Error()`（symbol: message）；opErr 为 *errcode.Error 且 Data()["reason"] 非空 string 时追加 `": " + reason`——最终形态「DBT_012: 部署操作失败: {具体原因}」；无 reason 沿 symbol+message 不虚构；task/list·detail 的 error 字段即此文本（DTO 形状不变，内容扩展）；重启恢复 error=「面板重启中断」不变（I-09）。

**枚举**（本域 D2 定稿入池 3 项 + 引用，M3 核对）：

| 枚举标识 | 取值 | 用途 |
|---------|------|------|
| db_tool_type | phpmyadmin \| mongo_express | 工具标识（全部接口 toolType 参数/响应；目录键；D2 定稿） |
| db_tool_task_action | install \| upgrade \| uninstall | 任务动作（task/list·detail 响应；D2 定稿） |
| db_tool_task_status | pending \| running \| succeeded \| failed | 任务状态（task/list·detail 响应与筛选；D-04 四态机；D2 定稿） |
| env_type | nginx \| apache \| docker \| mysql \| redis \| php_fpm \| mongodb \| node \| python | 依赖就绪度 items.envType（env-mgmt 实况读契约返回；**九值（含 node、python），与枚举池一致——2026-11-30 订正：原漏列 python；本模块透传不硬编码**，D-18） |
| db_engine | mysql \| mariadb \| redis \| mongodb | 工具目标引擎（tool/list targetEngines；phpmyadmin→mysql/mariadb，mongo_express→mongodb；D-10 引擎匹配） |
| panel_role / audit_action / audit_result / audit_source | （引用） | 权限与审计（account-auth 定稿） |

> db_tool_state 不采用（D2 裁定：部署状态=档案存在性+实况投影非状态机，池行注明）。

**业务常量**（审计细粒度动作码，D-16，非枚举池条目）：`dbt_install_started / dbt_upgrade_started / dbt_uninstall_started / dbt_task_finished / dbt_tool_accessed / dbt_credential_rotated`（category 均 change；object_type=`db_tool`/`tool_deploy_task`，object_id=toolType 或 taskId；detail 脱敏不含凭据/口令/令牌明文）。**v1.7 新增 `dbt_credential_refreshed`**（change，object_type=db_tool，object_id=toolType；detail={toolType:"mongo_express", instanceId, trigger:"hook"|"lazy"}，不含凭据；通知触发 source=system，惰性触发 source=web、actor=打开者，D-28）。入口路径重烘焙（D-27）不新增审计码。

**业务常量**（操作参数与阈值，D-13/D-19/D-21，非枚举池条目）：

| 常量 | 值 | 说明 |
|------|-----|------|
| PHPMYADMIN_VERSION | 5.2.2 ⚠️ | phpMyAdmin 钉死版本（官方 tarball；sha256 落码取证填入，设计不虚构哈希） |
| MONGO_EXPRESS_VERSION | 1.0.0 ⚠️ | mongo-express npm 精确版本（落码取证确认） |
| NODE_LTS_TRACK | 22 ⚠️ | NodeSource LTS 轨道（env-mgmt D3 定稿同步） |
| MONGO_EXPRESS_PORT | 8081 | mongo-express 监听端口（编译期定死，⚠️A6） |
| MONGO_EXPRESS_BIND | 127.0.0.1 | mongo-express 绑定地址（**无 env 支持，经包根 config.js 覆盖文件钉死**——env 写任何变量名都回落 localhost，v1.5 实机裁定，⚠️A6） |
| TOOL_DIR | {dataDir}/tools | 工具管理目录根——秘密文件与非网页文件（mongo-express 秘密文件/internal-secret 0600、phpmyadmin-fastcgi.conf〔nginx master 配置加载期读取〕、落地证书物化文件）；**v1.6 D-26：phpMyAdmin 程序树迁出至 TOOL_WEB_DIR**（网页服务器 worker 读不到 0700 数据目录） |
| TOOL_WEB_DIR | /var/www/dougong-tools | **网页可见的工具程序目录根（v1.6，D-26）：phpMyAdmin 程序树落 {TOOL_WEB_DIR}/phpmyadmin——nginx/PHP-FPM worker 须读取，不能留在 0700 数据目录（install.sh 每次运行强制 0700）；目录 0755/文件 0644 精确落定（与进程 umask 解耦）；TempDir 粘滞位 1777；与 ACME webroot /var/www/dougong-acme 同族；不开放为用户配置（⚠️A1），测试经 Options.WebDir 注入** |
| TOOL_PATH_PREFIX_PHPMYADMIN | /dbtool/phpmyadmin/ | 面板域工具路径前缀（baseUrl） |
| TOOL_PATH_PREFIX_MONGO_EXPRESS | /dbtool/mongo-express/ | 同上（ME_CONFIG_SITE_BASEURL） |
| PHPMYADMIN_REQUIRED_EXTS | mysqli,mbstring,zip,gd,json,curl,openssl | PHP 扩展必需清单（D-06，php -m 比对） |
| SIGNON_TOKEN_TTL | 60s | signon 令牌时效（D-09） |
| SIGNON_REOPEN_PATH | /dbtool/access/reopen | phpMyAdmin SignonURL 重认证落地路径（D-06/D-09，v1.2 W3；GET admin 会话 gating，重签令牌 302 回工具 URL） |
| TOOL_INSTANCE_COOKIE | dg_tool_instance | 打开时 Set-Cookie 下发的非敏感实例标识 cookie（值=db_instance.id，HttpOnly，Path=/dbtool/phpmyadmin/，SameSite=Lax；config.inc.php SignonURL 经 PHP 动态拼接 $_COOKIE 取 instanceId，D-06，v1.2；非凭据，I-02 不受影响） |
| SIGNON_KEY_BYTES | 32 | signon 密钥随机字节数（crypto/rand） |
| BASIC_AUTH_PASSWORD_BYTES | 24 | basic auth 口令随机字节数（crypto/rand→base64url 32 字符） |
| BASIC_AUTH_USERNAME | dougong | basic auth 固定用户名（D-08） |
| TASK_OUTPUT_TAIL_LINES | 200 | 任务输出尾部采集行数（终态定格） |
| DEPLOY_OP_TIMEOUT | 600s | 单部署命令超时（npm/解压/服务操作） |
| DOWNLOAD_TIMEOUT | 300s | tarball 下载超时 |
| TASK_LIST_PAGE_SIZE | 50 | 任务列表默认分页 |
| TOKEN_SWEEP_INTERVAL | 30s | 令牌消费台账 TTL 清扫间隔（goroutine 入 wg） |
| TOOL_LANDING_PORT | 18090 | **自动落地块监听端口（v1.3，D-19，编译期常量不可用户配 OUT；绑定 0.0.0.0；占用→DBT_012 reason；安装成功提示放行）** |
| TOOL_LANDING_CONF_NAME | dougong-tools.conf | **自动落地块文件名（v1.3，D-19，编译期常量；目录（v1.8 修订）=site-mgmt 写入目录选择供给 ManagedWriteDir 择定的「已被 nginx 加载且可写」的惯例目录〔D-19①〕；文件列入 site-mgmt 面板自有配置名集合 NON_SITE_CONF_NAMES〔D-23，测试锁定含 ToolLandingConfName〕；块标记=文件名+server 块 listen 18090 判定，幂等复用）** |
| TOOL_LANDING_BIND | 0.0.0.0 | **自动落地块绑定地址（v1.3，D-19，IP 直连可达；安全边界=每请求 gating）** |
| TOOL_LANDING_TLS_PORT | 2087 | **自动落地块 HTTPS 监听端口（v1.4，D-24，编译期常量不可用户配 OUT；HTTPS 面板且面板证书可用时追加 `listen 2087 ssl`——2083 已被面板监听占用，2087 在 Cloudflare 代理端口集内（443/2053/2083/2087/2096/8443），灰云直连同端口可达；占用→DBT_012 reason；安装成功提示放行）** |
| TOOL_LANDING_CERT_FILE | landing-cert.pem | **面板证书落盘文件名（v1.4，D-24，{dataDir}/tools 下 0600——panel_cert 单行 CertPEM 经 WriteSecretFile 物化，nginx ssl_certificate 引用，master root 读取；每次刷新重写）** |
| TOOL_LANDING_KEY_FILE | landing-key.pem | **面板私钥落盘文件名（v1.4，D-24，同上 0600；私钥仅磁盘落盘不经任何接口下发，I-P06/I-02 不变）** |
| INTERNAL_EXEMPT_PREFIXES | /dbtool/gate/,/dbtool/signon/ | **HostGuard/EntryPathGuard 内部端点豁免路径前缀（v1.3，D-21，编译期常量最小化集合；落点归 panel-core middleware，v1.7：提供方已登记 api-panel-core.md v3.0 D-P22——同为访问频次豁免集合〔D-P24〕）** |
| CREDENTIAL_REFRESH_READY_TIMEOUT | 5s | **mongo-express 凭据刷新后的就绪等待上限（v1.7，D-28）：重启单元后轮询本机 127.0.0.1:8081 TCP 可连；超时不阻断打开、记日志（单元已 active，仅应用层尚未监听）** |

**配置项**（config 扩展，沿 sites.*/cron.* 先例）：`tools.mirror`（下载镜像前缀，DOUGONG_MIRROR 同构，默认空=官方源）；`tools.npm_registry`（npm registry 镜像，默认空=官方 registry）；其余编译期常量不入配置（⚠️A1 非用户可配）。

## 4. 聚合根与领域对象详细设计

### 4.1 db_tool（聚合根，主数据类子形态）

#### 4.1.1 领域模型

**表结构组合**：db_tool 单表（部署档案+凭据密文；工具运行态/依赖就绪度零台账投影不落库，D-02）。

**字段清单**：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 聚合根标识 |
| tool_type | TEXT | NOT NULL UNIQUE CHECK(in phpmyadmin,mongo_express) | 工具类型（一工具一档案，UNIQUE 承载） |
| installed_version | TEXT | NOT NULL | 已装版本（安装/升级终态更新，I-C01） |
| deploy_path | TEXT | NOT NULL | 程序目录（phpmyadmin={TOOL_WEB_DIR}/phpmyadmin〔v1.6 D-26；v0.6.9 及之前为 {TOOL_DIR}/phpmyadmin，卸载按档案白名单兼容两落位〕；mongo_express=npm 全局根） |
| site_ref | TEXT | NOT NULL | 注入落点标识（来源文件路径+server 块定位，D-03；撤除寻址用）；**v1.3 JSON 载荷扩展（D-19，零 DDL）**：`{file: string, index: number, serverName: string, scheme: "http"\|"https", port: number, autoCreated: boolean}`——port=落地监听端口（既有 80/443 块=0 表默认；自动块=18090），autoCreated=是否面板自动创建（清块判定 I-C04）；**旧档案缺省语义 port=0/autoCreated=false（parseSiteRef 缺字段零值向后兼容，沿旧形态）** |
| unit_name | TEXT | NULL | systemd 单元名（mongo_express=dougong-mongo-express.service；phpmyadmin=NULL 无独立单元） |
| instance_id | INTEGER | NULL | 目标实例引用（mongo_express 项→db_instance.id；phpmyadmin=NULL 打开时绑定，D-10） |
| cred_cipher | TEXT | NOT NULL | 工具凭据密文（AES-256-GCM 整体加密 JSON：mongo_express={basicAuthPassword}；phpmyadmin={signonKey,blowfishSecret}；I-02 零回显）。**v1.8：密文内不存放任何派生比对字段**——v1.7 曾设计的连接串指纹 mongoCredDigest 废止，登录信息同步时间另立明文列 cred_synced_at，使 tool/list 比对不解密凭据 |
| cred_synced_at | TEXT | NULL | **v1.8 新列（D-28，迁移 025 ADD COLUMN）**：最近一次成功向 mongo-express 服务单元写入连接串时，目标实例的登录信息更新时间——原样保存当时 InstanceReadyForTool.ReadyInfo.CredentialsUpdatedAt（RFC3339 UTC 字符串）。NULL=从未登记（phpmyadmin 恒 NULL；v1.8 之前安装的 mongo_express 旧档案升级后为 NULL，首次打开执行一次刷新后补登记）。明文、非凭据（I-02 不适用）；比较口径=与当前 CredentialsUpdatedAt 字符串逐一相等 |
| created_at / updated_at | DATETIME | NOT NULL | 安装时间 / 更新时间（轮换/升级） |

**不变量**（聚合内）：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-01 | 一工具一档案：tool_type UNIQUE | 创建事务内判定（已装再安装=DBT_004 语义分流升级，D-14） |
| I-02 | 凭据零回显：cred_cipher 任何接口响应/日志/审计 detail 不含明文/密文/密钥；明文仅生成与注入内存态 | 读取侧保证（DTO 无凭据字段）；dbtool-cred.key 0600 不经接口下发 |
| I-03 | 档案变更与审计同事务（安装落档/升级换版/卸载除档/轮换） | D-04/D-08 同事务编排 |
| I-04 | 凭据密文与部署落位一致（I-C02 聚合内投影）：轮换四步链路失败回滚 | D-08 编排 |
| I-05 | 卸载数据保全（I-C03）：执行链白名单不触及引擎数据 | D-15 结构保证 |
| I-14 | **落地引用与块一致（v1.3，I-C04 聚合内投影；v1.4 +TLS 监听一致）**：siteRef.autoCreated=true → dougong-tools.conf 存在且 server_name 与当前 BindDomain 联动一致（钩子/惰性校正收敛）；port≠0 时打开 URL 必含端口（D-23）；**HTTPS 面板且证书可用→块具 listen 2087 ssl 行且打开 URL 为 https://域名:2087（D-24，URL 与落盘实况一致——刷新失败窗口以磁盘为准不虚设）；旧格式档案缺省 port=0/autoCreated=false 沿旧形态不触发清块** | LandingService 刷新编排（D-19/D-20/D-24）；清块判定 autoCreated+两工具均卸载（I-C04） |
| I-15 | **工具访问配置与规范回环地址、当前入口路径一致（v1.7，D-27；v1.9 收窄；I-C04 聚合内投影）**：gate 标记 span 的 proxy_pass 与 signon.php 回调地址须为**不带入口前缀的规范回环地址**（scheme 为当前面板 TLS 态）；config.inc.php SignonURL 前缀须与当前 PanelAccess.EntryPath 一致（唯一随入口路径的项）；判定以磁盘实况为准（staleCheck），不一致即「待同步」并在钩子/启动自愈/惰性校正时重写。**滞后窗口内不保证一致**（终端命令改动后至下次打开或面板重启；旧装机迁移完成前），该窗口的访问安全由提供方收口规则保障（api-panel-core.md D-P22③：带旧前缀的回环请求标准 404，不落入页面兜底——已随 v0.6.11 落码） | staleCheck 读取侧判定 + rebakeEntryPath 尽力同步（失败记日志、成功步骤不回滚）；tool/list entryPathStale 如实投影 |
| I-16 | **mongo_express 档案登录信息同步时间与单元一致（v1.8，D-28；I-C05 聚合内投影）**：cred_synced_at = 最近一次成功写入 systemd 单元时实例的登录信息更新时间（CredentialsUpdatedAt）；刷新成功后与审计同事务更新；登记值须取与写入单元同一次流程内、且先于取凭据读到的 CredentialsUpdatedAt；**滞后窗口内不保证一致**（通知处理失败，至下次打开） | refreshMongoCredentials 编排（单元写入 + 失败回滚 + 同事务更新）；违反=tool/list credentialStale 如实标记、打开前惰性刷新兜底 |

**领域服务**：ToolCatalog（编译期目录+映射，D-13）、ToolProber（实况探测编排：部署状态/版本+运行态+依赖就绪度，D-02）、DeployWorker（D-04 执行链：依赖检测→下载校验→部署落位→凭据生成→档案登记）、AccessService（打开分发+令牌签发 D-09+轮换 D-08；**v1.7/v1.8：+refreshMongoCredentials〔CredentialChangeSubscriber.OnInstanceCredentialsChanged 实现 + 登录信息更新时间比对惰性校正 + 就绪等待，D-28〕**）、GateService（D-11 会话+角色校验）、SignonService（D-09 令牌四重校验+凭据注入）、ToolCredentialVault（AES-256-GCM，dbtool-cred.key 0600，沿 CredentialVault 先例）、**LandingService（v1.3：selectLanding 落点选择〔既有块优先/0 匹配自动建块 D-19〕+自动块渲染/端口探针/幂等复用/清块判定+域名联动刷新〔ConfigChangeHook 实现+惰性校正 D-20〕+toolBaseHost 端口分支〔D-23〕；v1.7/v1.9：+staleCheck/rebakeEntryPath〔ConfigChangeHook.OnEntryPathChanged 实现 + 启动自愈 + 惰性校正；v1.9：回环规范路径迁移，D-27〕+nginx 文件刷新互斥〔gate/域名/TLS 对账共用〕）**。

#### 4.1.2 状态模型

db_tool **无自有状态机**（部署状态=档案存在性+实况投影，domain-model v1.24 辨析；db_tool_state 不采用入池）：

| 易混淆项 | 辨析 | 结论 |
|---------|------|------|
| 部署状态（未装/已装） | 档案存在性（面板自持）+已装版本，非状态迁移 | 档案存在性，非状态机 |
| 运行态 | mongo-express systemd 实况/phpMyAdmin 站点+pool 可用性投影 | 实况投影，非状态机 |
| 依赖就绪度 | env-mgmt 环境实况消费结论，整值刷新 | 域级判定值，非状态机 |
| 凭据轮换 | 值对象替换式更新（旧口令即时失效），无中间态 | 值对象替换，非状态机 |

#### 4.1.3 子流程设计

无（signon 桥接为「打开→签发→回调校验→注入」同步机制链路，令牌消费台账 P7 内存态非独立聚合；部署 worker 为后台机制链路创建即触发）。

#### 4.1.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /dbtool/tool/list | GET | admin+readonly | 工具全景（目录+实况+依赖就绪度；实时探测 D-02） |
| /dbtool/tool/install | POST | admin | 安装（依赖前置+sha256+站点/服务落位+凭据生成；异步任务 D-04） |
| /dbtool/tool/upgrade | POST | admin | 升级（目录钉死新版本 D-14；异步任务） |
| /dbtool/tool/uninstall | POST | admin | 卸载（解除部署不删数据 D-15；异步任务） |
| /dbtool/access/open | POST | admin | 打开工具（signon 签发/gating 直达分发；访问开启审计） |
| /dbtool/access/reopen | GET | admin | SignonURL 重认证落地载体（v1.2 W3；phpMyAdmin 会话过期 302 GET 重签令牌回工具 URL；访问开启审计） |
| /dbtool/access/rotate | POST | admin | basic auth 轮换（仅 mongo_express，D-08） |

**接口详情**（全部面板写接口隐含 CSRF 与 AUTH_008 角色边界；install/upgrade/uninstall 隐含互斥 DBT_003，不再逐条重复）：

- **GET /dbtool/tool/list**：无参。处理：ToolCatalog 两条目 × ToolProber 逐工具探测（部署状态/版本经 db_tool 档案+程序目录/npm 包查询；运行态 mongo_express 经 SysdGateway 单元状态、phpmyadmin 经注入 location 存在+PhpFpmGateway pool 可用性；依赖就绪度经 env-mgmt 环境实况读契约〔PHP-FPM/Node/nginx〕+php -m 扩展比对〔D-06〕）→ 在途任务标记（pending/running 归组）。响应 data=`{items:[{toolType: db_tool_type, displayName, description, targetEngines: db_engine[], catalogVersion, installed: boolean, installedVersion: string|null, boundInstanceId: number|null, running: boolean|null, depsReady: boolean, depsMissing: [{kind: "env"|"extension", name: string}], runningTaskId: number|null, landingPort: number|null, autoCreated: boolean|null, landingTlsPort: number|null, entryPathStale: boolean|null, credentialStale: boolean|null, landingLoaded: boolean|null}], generatedAt}`（installed=档案存在性；installedVersion 未装=null；**boundInstanceId=部署绑定实例（mongo_express 项→db_tool.instance_id；phpmyadmin=null 打开时绑定，v1.1 新增——database-mgmt 高级入口绑定校验数据源，PageSpec 6.8**）；running 探测失败=null 不虚构；depsMissing 空数组=就绪；**landingPort/autoCreated=siteRef.port/autoCreated 投影（v1.3 additive 可空，D-19/I-14）：未装（无档案）=null/null；已装=落点端口（自动块=18090，既有 80/443 块=0）与是否自动创建（旧格式档案缺省 0/false）——前端据此呈现访问形态提示（自动块形态提示放行 18090/域名联动语义），不虚构非零端口**；**landingTlsPort=落地 HTTPS 端口投影（v1.4 additive 可空，D-24）：HTTPS 面板且 panel_cert 可用=2087；未装/既有块/面板非 HTTPS 或证书未配置=null——前端地址行/放行提示据此切 https://域名:2087 形态，打开 URL 仍以后端权威下发为准）；**entryPathStale=访问配置同步状态投影（v1.7 additive 可空，D-27；v1.9 语义收窄）：未装=null；已装=staleCheck 结论——gate 回环地址或 signon 回调非规范路径（旧装机带入口前缀，待迁移）/scheme 过期/config.inc.php SignonURL 入口前缀过期=true；true 表示工具访问配置待同步，打开工具时自动同步（旧装机首次打开即完成迁移）；**landingLoaded=落地块加载状态投影（v1.9 additive 可空，D-19⑨）：未装、落点为既有面板域块（autoCreated=false）、或加载结论 partial/unknown=null；自动落地块且结论 ok=其所在文件是否在 nginx 已加载文件集合内（沿用 site-mgmt 加载检测结论——IncludeDetector/FileLoaded，与其站点列表 coverage 同源，不另设检测）；false 时页面提示「工具配置所在目录未被 nginx 加载，工具当前不可达」并引导检查 nginx 主配置的 include 设置（只提示、不搬移、无迁移动作，与站点一致）**；credentialStale=连接凭据同步状态投影（v1.7 additive 可空，D-28）：未装=null；phpmyadmin 恒 null（signon 实时取 vault）；mongo_express=档案 cred_synced_at 与当前 InstanceReadyForTool 返回的 CredentialsUpdatedAt 不一致=true（**v1.8 语义：取代连接串指纹**；档案为 NULL 的旧档案、或实例未配置登录信息〔当前值为 null〕均计 true）——比对只读档案明文列与就绪结论、不解密凭据、不触发刷新；打开工具时自动同步**）。审计：—（查看类）。
- **POST /dbtool/tool/install**：req `{toolType: db_tool_type, instanceId?: number}`（mongo_express 必填 instanceId——部署时绑定目标实例 D-07；phpmyadmin 忽略 instanceId——打开时绑定 D-09）。校验：toolType（DBT_002）；依赖前置（DBT_001，data.missing）；mongo_express 实例就绪（DBT_006，InstanceReadyForTool）；未装（已装→DBT_004 语义提示走升级）；I-01 互斥（DBT_003）。执行：INSERT 任务（pending）+发起审计同事务 → worker 异步（D-05 下载 sha256→D-06/D-07 部署落位→**D-03 落点选择（v1.3：既有匹配块优先；0 匹配→D-19 自动建块〔**目录经 site-mgmt ManagedWriteDir 择定（v1.8）**→端口探针→块模板渲染 server_name 按当前 BindDomain→ConfigApply allowNew=true〕，端口占用/目录不可用（含无「已被 nginx 加载且可写」目录）/写入失败→任务 failed DBT_012 data.reason；多匹配仍 failed 列候选）+D-20 惰性校正（自动块 server_name 与当前 BindDomain 比对，不一致刷新）+**D-27 staleCheck（gate 回环地址与 signon 回调是否为规范路径且 scheme 为当前值、SignonURL 前缀是否为当前入口路径，不一致项重写——同块 gate 已存在时 install 不重复注入 gate，须经此校正把旧装机的带前缀回环地址迁到规范路径，v1.7/v1.9）**→D-03 location 注入→凭据生成密文→终态+档案登记同事务 I-C01〔siteRef 含 port/autoCreated；mongo_express 同时登记 cred_synced_at=安装时就绪结论里的 CredentialsUpdatedAt（D-28）〕；**自动块形态安装成功输出尾部含放行 TCP 18090 提示（D-19⑦）**）。响应 data=`{taskId, action: "install"}`。审计：dbt_install_started + dbt_task_finished。
- **POST /dbtool/tool/upgrade**：req `{toolType}`。校验：toolType（DBT_002）；已装（DBT_004）；目录版本≠已装版本（DBT_011）；互斥（DBT_003）。执行：INSERT 任务（action=upgrade）+审计 → worker（D-14 替换程序目录保留配置/凭据→mongo_express 重启服务→终态+档案版本更新同事务；**v1.8：升级链重渲染 mongo-express 单元，成功后同事务回写 cred_synced_at〔D-28〕**）。响应 data=`{taskId, action: "upgrade"}`。审计：dbt_upgrade_started + dbt_task_finished。
- **POST /dbtool/tool/uninstall**：req `{toolType}`。校验：toolType（DBT_002）；已装（DBT_004）；互斥（DBT_003）。执行：INSERT 任务（action=uninstall）+审计 → worker（D-15 停止移除服务→撤除注入恢复原字节→**v1.3 清块判定（D-19⑥/I-C04）：另一工具档案已不存在（两工具均卸载）且 siteRef.autoCreated=true → ConfigRemove 移除 dougong-tools.conf 整块；非自动块不动；块已不存在视为成功（幂等）；清块失败=任务 failed DBT_012 reason 档案不变**→删除程序目录/npm 包→终态+档案删除同事务；**不触及引擎数据**）。响应 data=`{taskId, action: "uninstall"}`。审计：dbt_uninstall_started + dbt_task_finished。
- **POST /dbtool/access/open**：req `{toolType, instanceId?: number}`（phpmyadmin 必填 instanceId——令牌绑定实例 D-09；mongo_express 忽略——部署时已绑定）。校验：toolType（DBT_002）；已装（DBT_004）；运行态就绪（running=false/null→DBT_012 data.reason 服务未运行）；phpmyadmin 实例就绪（DBT_006）。执行：**v1.7/v1.9 前置惰性同步（D-27/D-28）**——①staleCheck→不一致项 rebakeEntryPath（含旧装机回环地址迁到规范路径；失败不阻断打开、记日志）；②mongo_express 另比对档案 cred_synced_at 与 InstanceReadyForTool 返回的 CredentialsUpdatedAt（v1.8：取代连接串指纹；比对不解密凭据）→不一致则 refreshMongoCredentials（失败回滚→DBT_012，data.reason「数据库连接信息同步失败: {原因}，工具暂不可用」；成功后同事务更新 cred_synced_at 与审计 dbt_credential_refreshed〔trigger=lazy〕）；**phpmyadmin**——SignonService 签发令牌（D-09 payload+HMAC，jti 入消费台账未消费态）→ **D-20 惰性校正（自动块形态：server_name 与当前 BindDomain 比对不一致则 ConfigApply 刷新，失败不阻断打开记日志）→** 构造工具 URL（**D-23 端口分支：siteRef.port≠0 → {scheme}://{hostname}:{port}{TOOL_PATH_PREFIX_PHPMYADMIN}?dg_signon={token}，hostname=BindDomain 优先否则请求 Host 去端口——自动块未绑域名 http://{IP}:18090/...，已绑 http://{域名}:18090/...；port=0 沿旧形态 {面板域}{前缀}?dg_signon={token}；v1.4 D-24 https 覆盖：自动块且落盘实况具 listen 2087 ssl（lazyRefreshLanding 返回，刷新失败窗口以磁盘为准）→ https://{hostname}:2087{前缀}?dg_signon={token}**）→ 响应 Set-Cookie `dg_tool_instance={instanceId}`（HttpOnly，Path=/dbtool/phpmyadmin/，SameSite=Lax，非敏感实例标识——供 config.inc.php SignonURL 动态拼接 instanceId 承载重认证落地，D-06/TOOL_INSTANCE_COOKIE，v1.2；**Path 路径级端口无关，跨端口覆盖不变 D-23**）；**mongo_express**——构造工具 URL（**D-23 同口径端口分支**{TOOL_PATH_PREFIX_MONGO_EXPRESS}，gating+basic auth 注入服务端处理）→ 访问开启审计（同事务）。响应 data=`{toolType, url: string, tokenExpiresAt: string|null}`（phpmyadmin tokenExpiresAt=iat+60s ISO-8601；mongo_express=null——**令牌明文仅此次响应下发给 admin 浏览器用于 signon 重定向，凭据永不下发**；url 为落点工具路径〔含端口分支 D-23〕，浏览器经 gating 进入）。审计：dbt_tool_accessed（detail={toolType, instanceId?}，不含令牌/凭据）。
- **GET /dbtool/access/reopen**（v1.2 W3，phpMyAdmin SignonURL 重认证落地载体，phpmyadmin 专属——mongo_express 无 signon 不经此端点）：query `{instanceId: number}`（必填；instanceId 来源=D-06 `dg_tool_instance` cookie 经 config.inc.php SignonURL 动态拼接）。**权限**：AuthRequired（面板会话 cookie `dg_session`）+ RoleRequired admin（⚠️A10 工具访问 admin 专属）；**GET 重定向流程无 CSRF**（3.1——SignonURL 302 GET 须可达，安全性由会话 gating+令牌双绑定承载）。校验：instanceId 实例就绪（DBT_006，InstanceReadyForTool）；phpmyadmin 已装（DBT_004）；运行态就绪（running=false/null→DBT_012 data.reason 服务未运行）。执行：**v1.7/v1.9：staleCheck→不一致项 rebakeEntryPath（D-27：SignonURL 前缀跟随当前入口路径，及回环规范路径迁移；失败不阻断）**；SignonService **重签新令牌**（D-09 payload+HMAC，sessionDigest=当前 gating 会话 Identity.SessionDigest、instanceId 绑定、jti 新入消费台账未消费态）→ **D-20 惰性校正（同 access/open）→** 构造工具 URL（**D-23 端口分支同 access/open 口径：port≠0 → {scheme}://{hostname}:{port}{TOOL_PATH_PREFIX_PHPMYADMIN}?dg_signon={newtoken}，hostname=BindDomain 优先否则请求 Host 去端口；port=0 沿旧形态；v1.4 D-24 https 覆盖同 access/open（落盘实况具 2087 监听→https://{hostname}:2087）**）→ 访问开启审计（同事务）。响应：**HTTP 302**，`Location=`工具 URL（附新令牌片段）——**非包络 JSON**（浏览器顶层导航形态，phpMyAdmin 未登录/会话过期 302 GET 可达）；令牌明文仅附于 302 Location 工具 URL 片段下发 admin 浏览器用于 signon 重定向（同 access/open 口径，**凭据永不下发**）。**失败呈现（浏览器导航形态，不返回 JSON）**：无会话/过期/吊销→302 回面板登录入口（重认证后可重新打开）；readonly 越界（AUTH_008 语义）/未装（DBT_004）/实例未就绪（DBT_006）/运行态未就绪（DBT_012）→302 回面板 /db-tools 工具管理页（呈现对应引导/边界，不虚构可登录）。审计：dbt_tool_accessed（detail={toolType:'phpmyadmin', instanceId}，不含令牌/凭据）。**安全口径**：与 access/open 同一令牌规约（HMAC+60s+一次性+instanceId/sessionDigest 双绑定），reopen 仅换取新令牌**不放宽任何校验**；重签前实时会话校验（吊销/改密级联即时切断）；凭据零回显（I-02）。
- **POST /dbtool/access/rotate**：req `{toolType}`。校验：toolType（DBT_002）；toolType=mongo_express（phpmyadmin→DBT_009）；已装（DBT_004）。执行：D-08 四步链路（生成新口令→秘密文件+systemd env 更新→重启服务→成功后 cred_cipher 替换+审计同事务；失败回滚 DBT_012；**v1.8：轮换会以当前登录信息重渲染单元，成功后同事务回写 cred_synced_at〔D-28〕**）。响应 data=`{toolType, rotatedAt: string}`（**无口令字段**，零回显）。审计：dbt_credential_rotated（detail={toolType}，不含口令）。

**跨接口复用规则**：实况探测统一 ToolProber（list/open/reopen 前置/安装 action 判定共用）；部署执行统一 DeployWorker；令牌签发/校验统一 SignonService（open/reopen 签发共用同一规约 D-09）；审计统一 AuditService.Record（I-03 同事务）；**v1.3：落点选择/自动建块/域名联动刷新/清块/toolBaseHost 端口分支统一 LandingService（install/uninstall 执行链+open/reopen 惰性校正+钩子回调共用，D-19/D-20/D-23）**。

**幂等语义**：install 已装报 DBT_004（引导升级，非静默成功）；upgrade 同版本报 DBT_011；uninstall 未装报 DBT_004；在途互斥 DBT_003；rotate 重复提交=新口令替换（幂等终态=最新口令生效）；open/reopen 重复提交=新令牌签发（旧令牌未消费仍有效至 exp，一次性消费互不干扰；reopen 为 GET 重认证天然可重复触发）；task/detail 重复读无副作用。**v1.3：自动块幂等（已存在复用不重复建块，D-19④）；域名联动刷新幂等（server_name 一致零写入，钩子/惰性重复触发终态一致，D-20）；清块幂等（块已不存在视为成功，D-19⑥）**。防重复提交为前端在途态（P3）。

#### 4.1.5 领域事件与集成

无 MQ、无领域事件。仓储契约：`ToolRepository { Create(tx), GetByType, UpdateVersion(tx), UpdateCredCipher(tx), Delete(tx), List }`。**跨模块 OHS 消费契约（进程内单向 db-tools→db-mgmt，D-10）**：

```
ToolCredentialGateway {
  InstanceCredentialsForTool(ctx context.Context, instanceID int64) (ToolCreds, error)
  InstanceReadyForTool(ctx context.Context, instanceID int64) (ReadyInfo, error)
}
ToolCreds { Username, Password, Host string; Port int; Engine string }
ReadyInfo { Ready bool; Reason string; Engine string; CredentialsUpdatedAt *string }   // ← ReadyInfo 权威定义（4 字段；CredentialsUpdatedAt=cred_updated_at，RFC3339 UTC，从未配置过为 null）
```

> 代码块与提供方 api-database-mgmt.md §4.9「OHS 签名」**逐字一致**（以提供方为权威；2026-11-30 订正，消费侧备注移出代码块）：db-mgmt Service 实现、main 装配注入；vault 解密仅服务端，明文用毕即弃，不落库不入日志不入审计（I-02）；InstanceReadyForTool=存在性+credentialsSet+引擎匹配校验（phpmyadmin→mysql/mariadb；mongo_express→mongodb）；ReadyInfo 为 4 字段权威定义（第 4 字段 CredentialsUpdatedAt *string——RFC3339 UTC、从未配置为 null，= db_instance.cred_updated_at），即 D-28 惰性校正的比对依据（2026-12-01 随提供方 §4.9 权威定义对齐补齐，Gate 1 I-07 闭环）。

**site-mgmt ConfigWritePipeline OHS 消费（D-03，已登记 api-site-mgmt.md v2.8）**：

```
ConfigWritePipeline {
  Apply(ctx, file, newContent string, allowNew bool) error   // R-06 四步：备份→写入→nginx -t→失败回滚（pipeline.go:21 先例）
  Remove(ctx, file string) error                             // 撤除恢复原字节
}
// site-mgmt Service 提供（泛化管线 OHS），main 装配注入；本模块组合注入内容（location 模板）
// v1.3：自动落地块创建经 Apply(allowNew=true)、域名联动刷新经 Apply、清块经 Remove（D-19/D-20，既有 OHS 零新增契约）
```

**site-mgmt 写入目录选择供给消费（v1.8 D-19① 修订；提供方已登记 api-site-mgmt.md v3.1 D-22/5.1）**：

```
ManagedWriteDir(ctx) (dir string, fallback bool, err error)
// dir=「已被 nginx 加载且可写」的惯例目录（sites-enabled > conf.d > vhost.d 择首个）——
//   landingConfPath 新建落地块时取此目录，替换对 nginxx.FirstWritableDir 的直接调用；
// fallback=true：加载结论 partial/unknown 且无候选时回退首个实存可写目录（沿 v1.3 行为，任务摘要如实注明）；
// err=ErrNoWritableLoadedDir（结论 ok 且无候选）或目录探测失败 → 映射 DBT_012，data.reason 含原因。
// 既有落地块文件仍按幂等复用寻址（不因目录结论搬移文件）。
// 配套：dougong-tools.conf ∈ site-mgmt NON_SITE_CONF_NAMES（D-23）——db-tools 测试锁定 ToolLandingConfName 在集合内。
// 加载状态投影（D-19⑨，v1.9）：IncludeDetector.ResolveIncludes + FileLoaded(report, file)——
//   tool/list 对自动落地块判断其文件是否在 nginx 已加载文件集合内；Status=ok → true/false，partial/unknown → null。
//   只提示、不搬移（与 site-mgmt 站点一致，其「一键迁移」不做）。
```

**panel-core 配置变更钩子消费契约（v1.3 D-20 / v1.7 D-27；提供方已登记 api-panel-core.md v3.0 5.1）**：

```
// db-tools LandingService 实现并注册（main 装配，沿 BootstrapAfterInstall OHS 先例）
ConfigChangeHook {
  OnBindDomainChanged(ctx context.Context, bindDomain string)                 // bindDomain=""=解绑（v1.3 D-20）
  OnEntryPathChanged(ctx context.Context, enabled bool, entryPath string)     // v1.7 D-27：enabled=false=入口路径已关闭
}
// panel-core config/update bindDomain 变更成功（D-P12）/ 入口路径开启·重新生成·关闭成功（D-P21）
// 后进程内同步调用已注册观察者；
// 调用失败（error/panic）不阻断配置变更——panel-core 侧 recover+slog（panel_config 权威已成功）；
// db-tools 侧：OnBindDomainChanged → 自动块存在则重渲染 server_name（含 if 404 行）经 ConfigApply 刷新；
//              OnEntryPathChanged → staleCheck→rebakeEntryPath（v1.9：入口变更实际只需重写 config.inc.php SignonURL；
//                gate 标记 span / signon.php 仅在回环地址非规范或 scheme 过期时重写——旧装机迁移）；
// 一致零写入（幂等）；刷新失败记日志，启动自愈与 install/open 惰性校正兜底自愈。
// v1.7：提供方已登记 api-panel-core.md v3.0（D-P21，5.1 ConfigChangeHook 行）——契约闭环。
// CLI entrypath regen|off / unbind-domain 为独立进程不触发本钩子，由启动自愈与惰性校正覆盖。
```

**database-mgmt 登录信息变更通知消费契约（v1.7 D-28；提供方已登记 api-database-mgmt.md §4.9/D-29——v2.5 新增、v2.6 签名对齐、v2.7 提供方义务定稿）**：

```
// CredentialChangeSubscriber 由订阅方实现（当前为 db-tools；进程内单向依赖 db-tools→db-mgmt 不变）。
type CredentialChangeSubscriber interface {
    // OnInstanceCredentialsChanged 在实例登录信息落库事务提交成功之后被同步调用（D-30）。
    // instanceID=db_instance.id；载荷不含登录信息——订阅方经 InstanceCredentialsForTool 自行取新值（I-14）。
    // 返回错误只被记入运行日志：不回滚、不阻断已提交的登录信息变更，提供方不重试；
    // 单个订阅方的等待上限 CREDENTIAL_NOTIFY_TIMEOUT=30s（订阅方须尊重 ctx，超时前自行回滚并返回错误）。
    // 同一实例可能被重复调用（重复提交同一登录信息、客户端重试、db-tools 惰性校正路径），实现须幂等。
    OnInstanceCredentialsChanged(ctx context.Context, instanceID int64) error
}

// CredentialChangeNotifier 由本模块 Service 实现；main 装配期由 db-tools 注册
// （dbSvc.RegisterCredentialChangeSubscriber(dbtoolsSvc)）。
type CredentialChangeNotifier interface {
    // RegisterCredentialChangeSubscriber 装配阶段调用（启动前登记完毕，运行期只读）。
    RegisterCredentialChangeSubscriber(sub CredentialChangeSubscriber)
}

ReadyInfo struct { Ready bool; Reason string; Engine string; CredentialsUpdatedAt *string /* v2.5 新增，additive：RFC3339 UTC；从未配置过为 null */ }
```

> 代码块与提供方 api-database-mgmt.md §4.9「通知契约签名」**逐字一致**（以提供方为权威；其中「本模块」指 database-mgmt）。消费侧备注（不入代码块）：db-tools AccessService 实现订阅方——mongo_express 已装且档案 instance_id 匹配 → refreshMongoCredentials(trigger="hook")，失败返回错误（回滚后旧串继续生效）；不匹配/未装 → 返回 nil；实现幂等（重复提交同一登录信息、惰性校正路径都会重复触发）；刷新链路就绪等待 ≤5s（CREDENTIAL_REFRESH_READY_TIMEOUT），远低于提供方单订阅方 30s 等待上限（D-30）；读取顺序先取 CredentialsUpdatedAt、再取凭据（D-28③）。

本机资源侧网关契约（进程内适配层，非 SQL）：

```
ToolDeployGateway {
  DownloadTarball(ctx, url, mirror string, timeout) (localPath string, err error)   // Go net/http，D-05
  VerifySha256(localPath, expected string) (ok bool, err error)                     // 逐字节校验，失败=任务 failed
  ExtractTar(localPath, destDir string) (err error)                                 // 参数数组 R-08，防 zip slip
  NpmInstall(ctx, pkg, version, registry string, timeout) (outputTail string, err error)  // npm install --global pkg@version
  NpmRemove(ctx, pkg string, timeout) (outputTail string, err error)
  PhpExtensions(ctx) (exts []string, err error)                                     // php -m（D-06）
  WriteSecretFile(path string, content []byte) error                                // 0600 原子写（nginxx gateway.go:183 同构）
  ProbePortAvailable(port int) (ok bool, err error)                                 // v1.3：net.Listen("tcp", :port) 即探即放（D-19③ 端口占用探针；占用→DBT_012 reason；探针通过不保证 nginx 绑定成功，nginx -t/reload 兜底）
}
SysdGateway（复用 service-mgmt 适配器）{ UnitState / Start / Stop / Restart / Enable / Disable / ListUnits / DaemonReload }
// DaemonReload 为新增扩展（dbus Manager.Reload / systemctl daemon-reload 参数数组）；单元文件写入/移除经文件通道（WriteSecretFile 0600 / RemoveFile），非 dbus 方法（systemd 无创建单元文件 dbus 契约）；既有方法零改动
PhpFpmGateway（复用 site-mgmt 适配器）{ ListPools() }   // pool 实况（D-06 默认 pool 复用，phpfpm gateway.go:54 先例）
约束：全部命令字面量参数数组（R-08）；超时 DEPLOY_OP_TIMEOUT/DOWNLOAD_TIMEOUT；全注入化（CI 预防）
```

### 4.2 tool_deploy_task（聚合根，主数据类子形态）

#### 4.2.1 领域模型

**表结构组合**：tool_deploy_task 单表（任务台账；与 db_tool 同域双聚合，第 2 章）。

**字段清单**：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 聚合根标识（taskId） |
| tool_type | TEXT | NOT NULL CHECK(in phpmyadmin,mongo_express) | 目标工具 |
| action | TEXT | NOT NULL CHECK(in install,upgrade,uninstall) | db_tool_task_action |
| status | TEXT | NOT NULL DEFAULT 'pending' CHECK(in pending,running,succeeded,failed) | db_tool_task_status（四态机 D-04） |
| instance_id | INTEGER | NULL | 安装时目标实例（mongo_express install；审计/排障溯源） |
| output_tail | TEXT | NOT NULL DEFAULT '' | 命令输出尾部（ring 采集 ≤200 行，running 追加/终态定格） |
| error | TEXT | NULL | 失败原因（failed；sha256_mismatch/下载超时/npm 失败/落点冲突/面板重启中断等分类）；**v1.3 文本构造含 errcode data.reason（D-22，⚠️A17）：「DBT_012: 部署操作失败: {具体原因}」——端口占用/多候选/扫描失败/自动建块失败等任务详情可见；列语义不变零 DDL** |
| requested_by | TEXT | NOT NULL | 发起者用户名（admin） |
| created_at / updated_at | DATETIME | NOT NULL | 发起 / 状态更新时间 |
| started_at / finished_at | DATETIME | NULL | 执行开始 / 终态时间 |

**不变量**（聚合内）：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-06 | 同工具在途唯一：同 tool_type 至多一个 pending/running 任务 | 创建事务内判定（DBT_003，data.taskId） |
| I-07 | 终态不可逆：succeeded/failed 不再迁移；重新发起=新任务行 | 写侧编排（D-04） |
| I-08 | 任务创建与发起审计同事务；终态落库与终态审计+档案登记同事务（I-C01） | D-04 同事务 |
| I-09 | 重启恢复：启动扫描 running 任务标 failed（error=面板重启中断），不续跑 | main 装配启动环节 |
| I-10 | 输出尾部上限 ≤TASK_OUTPUT_TAIL_LINES 行 | 采集侧保证 |

**领域服务**：DeployWorker（D-04 执行链，与 db_tool 共用）、TaskRecovery（I-09 启动扫描）。

#### 4.2.2 状态模型

db_tool_task_status 四态状态机（⚠️A3）：

| 当前状态 | 目标状态 | 触发 | 接口 |
|---------|---------|------|------|
| pending | running | worker 取出任务开始执行 | install/upgrade/uninstall 创建后异步 |
| running | succeeded | 部署命令链全部成功 | worker 终态回写（+档案登记 I-C01） |
| running | failed | 任一步骤失败（sha256/下载/npm/注入/服务/超时；**v1.3 +自动建块失败：端口占用/配置目录不可用/块写入 nginx -t 不通过/清块失败，D-19**） | worker 终态回写（error+输出定格；**error 文本含 data.reason，D-22**） |
| running | failed | 面板重启恢复 | 启动扫描（I-09） |

无审批/驳回环节；状态变迁历史经任务台账本体+审计（started/finished 两段）。

#### 4.2.3 子流程设计

无（任务状态机为聚合根本体，与 env_install_task/backup_run 同构）。

#### 4.2.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /dbtool/task/list | GET | admin+readonly | 任务台账（toolType/status 筛选，分页） |
| /dbtool/task/detail | GET | admin+readonly | 单任务详情（输出尾部排障） |

**接口详情**：

- **GET /dbtool/task/list**：query `{toolType?(db_tool_type), status?(db_tool_task_status), page?, pageSize?(默认 50)}`。响应 data=`{items:[{id, toolType, action, status, instanceId: number|null, requestedBy, createdAt, startedAt: string|null, finishedAt: string|null, error: string|null}], total}`（created_at 倒序；可空字段显式 null）。审计：—（查看类）。
- **GET /dbtool/task/detail**：query `{taskId}`。校验：任务存在（DBT_005）。响应 data=`{...list 项全字段, outputTail: string}`（**v1.3：error 字段文本含 data.reason 具体原因——D-22 构造规约见 3.4，DTO 形状不变内容扩展；自动块形态安装成功时 outputTail 含放行 TCP 18090 提示，D-19⑦**）。审计：—（查看类）。

#### 4.2.5 领域事件与集成

无 MQ。仓储契约：`ToolTaskRepository { Create(tx), GetByID, List(筛选+分页), UpdateStatus(tx), AppendOutputTail, Finish(tx)(status/error 同事务+档案编排), FailRunningAll(tx) }`。

### 4.3 工具条目（域内对象-实体，目录+实况投影链路）

#### 4.3.1 领域模型

**表结构组合**：无表（零工具台账 D2 判定——目录为编译期常量 D-13，运行态/依赖就绪度实时探测 D-02；部署状态=db_tool 档案存在性投影）。

**投影条目字段清单**：见 4.1.4 tool/list 响应结构。

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-11 | 投影真实性：tool/list 恒为当次探测快照，无缓存层；generatedAt 标注；探测失败字段 null | 读取侧保证 |
| I-12 | 零持久化：工具条目不落库；变更历史经任务台账+审计 | 结构保证（无表） |
| I-13 | 目录常量：两条目与映射编译期内置，运行期只读（⚠️A1）；无用户配置入口 | 编译期保证 |

#### 4.3.2 状态模型

面板侧无自有状态机（I-12 零持久化投影）；运行态为 systemd/站点实况投影；部署状态为档案存在性（prd-db-tools.md 第六部分辨析）。

#### 4.3.3 子流程设计

无。

#### 4.3.4 接口设计

工具条目无独立写接口（写动作作用于 db_tool/tool_deploy_task 聚合）；读取经 tool/list（4.1.4）。**跨模块读契约（5.1）**：ToolStatusForEngine(engine) 供 database-mgmt 高级管理入口消费。

#### 4.3.5 领域事件与集成

无。仓储契约 SQLite 侧无（零台账）；本机资源侧网关见 4.1.5。

### 4.4 工具安全访问内部端点（db_tool 聚合领域服务机制，D-09/D-11）

> 本节为安全架构核心（BA 2.4 防线二/三/五的应用层落点）：gating 与 signon 内部端点 + 令牌规约 + nginx 配置规约 + **内部端点网关豁免安全规约（v1.3，D-21，4.4.5）**。内部端点非用户面（无权限矩阵行，3.3 已标注），不挂会话/CSRF 中间件。**v1.3：自动落地块（D-19）形态下内部端点防护链全量不变；HostGuard/EntryPathGuard 对内部 2 端点路径最小化豁免（D-21，panel-core 机制侧变更；v1.7：提供方已登记 api-panel-core.md v3.0 D-P22，含收口）——豁免 Host/入口路径校验而非鉴权。**

#### 4.4.1 GET /dbtool/gate/verify（nginx auth_request 子请求专用）

**调用方**：nginx 工具 location 的 auth_request 子请求（internal location proxy_pass，携面板会话 cookie 原样透传 + X-Dbtool-Internal 秘密头）。**v1.3：既有面板域块与自动落地块（18090）的 gate location 同形态；子请求 Host 可能≠绑定域名（自动块 server_name=域名时子请求经 127.0.0.1 proxy_pass，Host 头为面板监听地址）——HostGuard 豁免保障可达（D-21/4.4.5）。**

**防护链**：LoopbackGuard（RemoteAddr ∈ 127.0.0.1/::1，否则裸 404）→ InternalSecretGuard（X-Dbtool-Internal 比对 {dataDir}/tools/internal-secret，否则裸 404）→ GateService。**全局网关层（v1.3）：HostGuard/EntryPathGuard 对 /dbtool/gate/ 前缀直通豁免（D-21），豁免后仍经本防护链——非 loopback/无秘密头仍裸 404，鉴权不放宽。**

**处理**：从 Cookie 提取 dg_session → 消费 account-auth 只读会话校验 OHS（VerifyWs 语义 session.go:59：I-11 判定 revoked/expired，**只读不续期**——避免工具静态资源逐请求滑动续期写放大，D-11）→ 角色判定 role==admin（服务端权威，不信任客户端声明）。

**响应**：**裸 HTTP 状态**（auth_request 语义，无包络）——会话有效+admin → **200**（放行反代）；无会话/过期/吊销/readonly → **401**（拒绝；nginx 返回 401 给浏览器）。

**安全口径**：纯读校验无状态变更（CSRF 无攻击面）；会话吊销/改密级联即时切断（逐请求实时校验，无独立长时会话）；逐请求不落业务审计（⚠️A11）；拒绝事件 slog.Debug 安全日志（不落 audit_log）。

#### 4.4.2 POST /dbtool/signon/verify（PHP-FPM SignonScript 服务端回调专用）

**调用方**：phpMyAdmin SignonScript（PHP 服务端脚本，经 loopback HTTP 直连面板后端，**不经浏览器/nginx 工具路径**）。

**防护链**：LoopbackGuard → InternalSecretGuard（SignonScript 携 X-Dbtool-Internal，安装时写入 config.inc.php 模板）→ SignonService。**全局网关层（v1.3）：HostGuard/EntryPathGuard 对 /dbtool/signon/ 前缀直通豁免（D-21/4.4.5）——绑域名后 loopback 回调 Host≠域名不被误拦 404；豁免后仍经本防护链，令牌四重校验不放宽。**

**req**：`{token: string}`（access/open 签发的令牌，phpMyAdmin 经 SignonURL 重定向携带→SignonScript 提取）。

**处理（四重校验，D-09）**：①解析 payload+HMAC-SHA256 签名比对（signon 密钥从 db_tool.cred_cipher 解密，仅服务端内存态）→ 失败 DBT_007；②exp 时效（iat+SIGNON_TOKEN_TTL）→ 过期 DBT_008；③jti 消费台账判定（已消费→DBT_010；未消费→标记 consumed，**校验通过即消费，一次性**）；④instanceId 绑定+sessionDigest 匹配（令牌 payload.sessionDigest 与当前请求会话标识比对——**SignonScript 从浏览器工具路径请求读 `$_COOKIE['dg_session']` 并随 loopback 回调转发给面板后端供绑定校验**〔v1.2 W4 显式化：工具路径在面板域下 cookie scope 覆盖，SignonScript 运行于浏览器请求上下文（PHP-FPM 经 nginx 工具 location 接收浏览器请求），故能读到面板会话 cookie；转发的是会话标识校验通道，与「凭据响应不经浏览器」不矛盾——后者指 {user,password} 凭据响应仅走 loopback 服务端通道，浏览器全程只见令牌与会话 cookie、不见凭据〕；跨实例/跨会话→DBT_007）→ 消费 ToolCredentialGateway.InstanceCredentialsForTool(instanceId)（D-10，vault 取出 MySQL 凭据）。

**响应**（包络，**仅 loopback 服务端通道**）：成功 data=`{user: string, password: string}`（SignonScript 设 $_SESSION['PMA_single_signon_user']/['password']，**凭据永不进浏览器**——浏览器全程只见令牌不见凭据，I-02）；失败 code=DBT_007/008/010，data=null。

**安全口径**：凭据明文仅此次 loopback 响应（服务端→服务端），不落库不入日志不入审计；令牌明文不入审计（dbt_tool_accessed 在 access/open 侧已记）；校验失败 slog.Warn 安全日志（含 jti 摘要，不含令牌/凭据）；面板重启令牌台账清空=全部令牌失效（安全保守）。

#### 4.4.3 signon 令牌规约（D-09 汇总）

| 项 | 规约 |
|----|------|
| payload | `{jti: 随机16B hex, toolType: "phpmyadmin", instanceId: number, sessionDigest: string(签发时 Identity.SessionDigest), iat: unix秒, exp: iat+60}` |
| 签名 | HMAC-SHA256(payload JSON 规范化序列化, signonKey)；signonKey=crypto/rand 32B，密文落 db_tool.cred_cipher |
| 令牌形态 | base64url(payload JSON) + "." + base64url(sig)（URL 安全，附于工具 URL ?dg_signon= 片段） |
| 时效 | SIGNON_TOKEN_TTL=60s（exp 校验，服务端时钟权威） |
| 一次性 | 内存 map[jti]consumed + TTL 清扫（TOKEN_SWEEP_INTERVAL=30s，goroutine 入 wg）；消费即标记，重放 DBT_010 |
| 绑定 | instanceId（跨实例拒绝）+ sessionDigest（跨会话拒绝，防令牌窃取重用） |
| 防伪 | HMAC 签名（篡改 DBT_007）；密钥 vault 密文存储（dbtool-cred.key 0600） |
| 失效 | 面板重启全部失效（内存态，安全保守）；工具卸载密钥删除（令牌永久不可校验） |

#### 4.4.4 nginx 配置规约（D-03 注入模板）

**工具 location（phpMyAdmin）**：`location ^~ /dbtool/phpmyadmin/ { auth_request /dbtool-gate-internal; include {TOOL_DIR}/phpmyadmin-fastcgi.conf; fastcgi_pass {pool监听}; alias {TOOL_WEB_DIR}/phpmyadmin/; fastcgi_param SCRIPT_FILENAME {TOOL_WEB_DIR}/phpmyadmin/$1; fastcgi_param DOCUMENT_ROOT {TOOL_WEB_DIR}/phpmyadmin; ... }`（FastCGI 参数模板内置，site-mgmt php_fpm 站点模板先例）。

**工具 location（mongo-express）**：`location ^~ /dbtool/mongo-express/ { auth_request /dbtool-gate-internal; include {TOOL_DIR}/mongo-express-auth.conf; proxy_pass http://127.0.0.1:8081/dbtool/mongo-express/; proxy_set_header Host $host; ... }`（auth.conf=basic auth Authorization 注入秘密文件 0600，D-08）。

**内部 gate location**：`location = /dbtool-gate-internal { internal; proxy_pass http://127.0.0.1:{panelPort}/dbtool/gate/verify; proxy_set_header X-Dbtool-Internal {secret}; proxy_pass_request_body off; proxy_set_header Content-Length ""; }`（internal 指令外部请求 404；cookie 原样透传供会话校验）。**v1.9（D-27 收窄）**：proxy_pass 目标为**不带入口前缀的规范回环地址**（`{scheme}://127.0.0.1:{panelPort}/dbtool/gate/verify`；HTTPS 态为 https 且 proxy_ssl_verify off，D-25）——该路径在内部端点豁免集合内，入口开启/关闭均可达，不再随安全入口变化；v1.8 及之前带 `{entryPath}` 的旧形态由惰性校正重写 gate 标记 span 迁移（工具 location 字节不动）；迁移完成前带旧前缀的子请求由入口网关收口为标准 404（api-panel-core.md D-P22③，已随 v0.6.11 落码），不落入页面兜底。

**注入/撤除**：经 ConfigWritePipeline OHS（R-06 四步，D-03）；落点=面板域 server 块（bind_domain 匹配优先/面板反代站点块）；卸载撤除恢复原字节；秘密文件（internal-secret/mongo-express-auth.conf/phpmyadmin config.inc.php）经 WriteSecretFile 0600。

**自动落地块模板（v1.3，D-19/D-20，0 匹配时创建）**：

```nginx
# {nginx 惯例目录}/dougong-tools.conf —— 面板自动创建标记：文件名+listen 18090（幂等复用判定）
# Landing cert fingerprint: {sha256 前 16 hex}   # v1.4 D-24：HTTPS 面板形态才有（证书轮换→指纹变更→conf 重写→reload 装载新证书）
server {
    listen 18090;                      # TOOL_LANDING_PORT 编译期常量，绑定 0.0.0.0（IP 直连可达）
    # v1.4 D-24：HTTPS 面板且面板证书可用时追加三行（灰云直连/Cloudflare 橙云均经域名 HTTPS 访问）：
    listen 2087 ssl;                   # TOOL_LANDING_TLS_PORT 编译期常量
    ssl_certificate "{dataDir}/tools/landing-cert.pem";      # 面板证书物化落盘 0600（D-24）
    ssl_certificate_key "{dataDir}/tools/landing-key.pem";   # 面板私钥落盘 0600（I-P06 不经接口下发）
    server_name _;                     # 未绑域名形态；已绑域名→ server_name {BindDomain};（D-20 联动）
    # 已绑域名时块内首行追加（镜像 HostGuard stripPort+EqualFold 语义，$host 不含端口）：
    # if ($host !~* "^{BindDomain}$") { return 404; }
    {内部 gate location（4.4.4 同模板，auth_request 专用）}
    {工具 location（phpMyAdmin FastCGI / mongo-express proxy_pass，按已装工具注入，两工具共用 gate 去重）}
}
```

**域名联动 server_name 规约（D-20）**：未绑域名 `server_name _;`（IP/任意 Host 可达）；已绑域名 `server_name {BindDomain};` + `if ($host !~* "^{BindDomain}$") { return 404; }`（大小写不敏感全等，非匹配 Host 含 IP 直连一律 404——绑域名后工具也只认域名，对齐宝塔/镜像面板 HostGuard）；BindDomain 经 RFC 1123 校验（panel-core D-P12 上游权威），模板拼接前转义正则元字符（防注入，域名合法字符集外不出现）；刷新通道=panel-core 配置变更钩子（主）+install/open 惰性校正（兜底），经 ConfigApply（nginx -t+reload+失败字节复原 R-06）；server_name 一致零写入（幂等）。

**TLS 监听对账规约（v1.4，D-24）**：刷新与 server_name/if 同通道（refreshLandingBlock 单次 ConfigApply）——TLS 行组（listen 2087 ssl+证书两行）+块外指纹注释按 desired 对账：在场且内容一致→零写入；不在场/内容漂移（证书轮换重写文件、HTTPS 开关、端口行被外力改动）→移除旧行按 listen 18090 行重插收敛；HTTPS 关闭/证书未配置→TLS 行+指纹注释移除。工具 location 注入字节不动（R-06 其余字节恒不变）；URL 分支以落盘实况为准（刷新失败窗口不虚设 https）；TLS 材料供给失败（非「未配置证书」）→刷新跳过保住既有 TLS 行（避免降级删行致 HTTPS 落地悄然失联），惰性校正兜底自愈。

**自动块注入/撤除/清块（D-19）**：创建经 ConfigApply(allowNew=true)；工具 location 注入/撤除沿既有标记 span 机制（byte 级还原）；**两工具均卸载且 autoCreated=true → ConfigRemove 整块**（非自动块不动，I-C04）；端口占用探针先行（ProbePortAvailable，占用→DBT_012 reason 不建块）；安装成功输出含放行 TCP 18090 提示（仅提示不自动放行）。

#### 4.4.5 HostGuard/EntryPathGuard 内部端点豁免安全规约（v1.3，D-21，⚠️A16）

> **必修 bug 修复规约**（D0 Q1b 取证 cmd/dougong/main.go:487-488）：HostGuard/EntryPathHandler 为全局 net/http 包装器（Entry→Host→gin 链，作用于全部路由）；绑域名后 auth_request 子请求/SignonScript 回调 Host≠域名→HostGuard 标准 404→gating/signon 失效工具全挂。**落点归 panel-core（middleware/hostguard.go + entrypath.go，S-07-02/S-07-03 机制侧变更）——api-panel-core.md 跨模块待同步登记，本轮不代改；本节为 db-tools 侧需求与安全规约权威。**（**v1.7 更新：提供方已登记 api-panel-core.md v3.0 D-P22〔含收口〕——闭环**）

| 项 | 规约 |
|----|------|
| 豁免路径集合 | **INTERNAL_EXEMPT_PREFIXES = /dbtool/gate/、/dbtool/signon/**（编译期常量，最小化——仅内部 2 端点路径前缀；前缀匹配含子路径，当前各仅 verify 一动作） |
| HostGuard 豁免 | 请求规范路径（EntryPath 剥前缀后）命中豁免前缀 → 直通放行不做 Host 校验；**非内部路径强校验不变**（bind_domain 非空时 Host 去端口全等比较，不匹配含 IP 直连一律标准 404 无业务码，读态失败 fail-closed 404 沿 A-P7——全部不变） |
| EntryPathHandler 豁免 | 内部端点不受入口路径限制：携入口前缀者剥前缀放行（既有语义不变）；**未携前缀但路径直接命中豁免前缀者亦直通**（**v1.9 起为内部调用方的主通道**——回环地址改用不带入口前缀的规范路径，入口开启/关闭均可达；v1.8 及之前内部调用方 URL 含 entryPath 烘焙〔A-DBT6〕，仅见于未迁移装机）；非内部路径未携/错携前缀仍标准 404（防探测语义不变） |
| 豁免边界（安全不削弱） | **豁免的是 Host/入口路径校验而非鉴权**——内部端点 LoopbackGuard（RemoteAddr ∈ 127.0.0.1/::1）+ InternalSecretGuard（X-Dbtool-Internal 秘密头）+ 会话/令牌校验防护链全量不变（4.4.1/4.4.2，D-11）；非 loopback 源/无秘密头仍裸 404（防探测）；gating 会话+admin 判定/signon 令牌四重校验不放宽 |
| 豁免理由 | 内部端点调用方为 nginx 子请求/PHP-FPM 服务端回调（loopback），其 Host 头由 proxy_pass 目标决定而非用户浏览器——Host 校验对其为误伤非安全增益；安全由 loopback+秘密头+会话/令牌承载（D0 Q1b 拍板） |
| 链序 | Entry → Host → gin 不变；豁免判定在各包装器内部前置（命中即直通 next），不改变包装器层级与既有中间件链（**v1.7：panel-core 增访问频次管控后链序为 Entry → Host → RateLimit → 引擎，内部端点在三处均豁免**） |
| 提供方登记与收口（v1.7） | **提供方已登记 api-panel-core.md v3.0 D-P22**（5.1 EntryPathGuard/HostGuard 行）：上表豁免语义与提供方一致；**v3.0 增收口规则**——内部端点只接受①规范路径（未携前缀；v1.9 起为 db-tools 回环地址的唯一形态）或②当前生效入口前缀 + 规范路径（v1.8 及之前旧装机形态）；嵌套于其它任意首段之下（含入口路径已关闭时仍携带旧前缀）一律**标准 404、不落入 SPA 页面兜底**——封堵依赖方配置滞后窗口内 gate 子请求落到页面兜底得 200、auth_request 视为放行的缺口（本文 D-27 取证）；本模块同步机制（D-27 钩子/启动自愈/惰性校正）负责把窗口压到最短，提供方收口负责窗口内拒绝而非放开 |
| 验收口径（供 Gate 1/Gate 2） | ①绑域名后内部 gate/signon 端点（loopback+秘密头+有效会话/令牌）仍可达不被 404；②非内部路径 HostGuard 强校验不变（绑域名后 IP 直连面板仍 404）；③豁免范围最小化（豁免集合外路径不直通）；④内部端点无 loopback/秘密头仍裸 404；⑤入口路径开启时内部端点携/未携前缀均可达（防御性兜底），非内部路径未携前缀仍 404；**⑥（v1.7）入口路径关闭或重新生成后，携带旧入口前缀的 gate 子请求 → 标准 404（非 200 页面）→ 工具 500 直至 db-tools 重烘焙完成（D-27 回归）**；**⑦（v1.9）旧装机升级后首次打开/安装或面板启动，gate 回环地址与 signon 回调被迁到规范路径——迁移后入口路径关闭或重新生成均不再影响内部回环请求（D-27 迁移回归）** |

## 5. 模块清单汇总

### 5.1 对外服务清单

**HTTP 接口（面板面 9 + 内部 2，v1.2 +access/reopen；v1.3 零新增——11 端点路径/方法/权限矩阵不变，变更面=DTO additive 字段/URL 口径/error 文本/网关豁免；v1.7 零新增——变更面=tool/list additive 字段〔entryPathStale/credentialStale〕与 open 前置惰性同步；v1.8 零新增——契约对齐与目录选择供给均为进程内机制）**：

| 服务（接口） | 消费方 | 契约要点 |
|-------------|--------|---------|
| GET /dbtool/tool/list | 前端工具管理页（两角色） | 目录+实况+依赖就绪度实时投影（D-02/I-11）；在途标记；**v1.3 +landingPort/autoCreated（additive 可空，siteRef 投影，D-19/I-14）；v1.4 +landingTlsPort（additive 可空，D-24）；v1.7 +entryPathStale/credentialStale（additive 可空，同步状态投影，D-27/D-28〔v1.8：credentialStale 语义=登录信息更新时间比对；v1.9 +landingLoaded〕）** |
| POST /dbtool/tool/install · upgrade · uninstall | 前端工具管理页（admin） | 异步任务（D-04）；sha256（D-05）；依赖前置 DBT_001；互斥 DBT_003；卸载数据保全 D-15；**v1.3：install 0 匹配自动建块（D-19）+uninstall 两工具均卸载清块（I-C04）+error 含 reason（D-22）** |
| GET /dbtool/task/list · detail | 前端工具管理页（两角色） | 任务台账与输出尾部；ADR-018 全可看；**v1.3：error 文本含 data.reason 具体原因（D-22，DTO 形状不变）** |
| POST /dbtool/access/open | 前端工具管理页 + database-mgmt 高级入口（admin） | signon 签发/gating 直达分发（D-09）；访问开启审计；凭据永不下发；**v1.3：URL 端口分支（D-23，IP:18090/域名:18090）+惰性校正（D-20）；v1.4：URL https 覆盖（D-24，落盘实况具 2087 监听→https://域名:2087）；v1.7/v1.9：前置惰性同步（staleCheck→不一致项 rebake〔D-27，v1.9 含回环规范路径迁移〕；mongo_express 登录信息更新时间比对→refreshMongoCredentials〔D-28，v1.8 语义〕）** |
| GET /dbtool/access/reopen | phpMyAdmin SignonURL 302 GET 重定向（admin 浏览器顶层导航，v1.2 W3） | SignonURL 重认证落地载体；admin 会话 gating（GET 无 CSRF）；重签令牌 302 回工具 URL（D-06/D-09）；访问开启审计；凭据永不下发；**v1.3：302 Location URL 端口分支同 open 口径（D-23）** |
| POST /dbtool/access/rotate | 前端工具管理页（admin） | basic auth 轮换（D-08，仅 mongo_express）；零回显 |
| GET /dbtool/gate/verify | nginx auth_request（内部） | 裸 200/401；loopback+秘密头；只读会话校验+admin（D-11）；**v1.3 HostGuard/EntryPathGuard 豁免（D-21/4.4.5，panel-core 待同步项）；v1.7：提供方已登记 api-panel-core.md v3.0 D-P22（含收口）** |
| POST /dbtool/signon/verify | phpMyAdmin SignonScript（内部 loopback） | 令牌四重校验；凭据 loopback 注入响应（D-09/D-11）；永不进浏览器；**v1.3 HostGuard/EntryPathGuard 豁免（D-21/4.4.5，panel-core 待同步项）；v1.7：提供方已登记 api-panel-core.md v3.0 D-P22（含收口）** |

**进程内 OHS（提供）**：

| 服务 | 消费方 | 契约要点 |
|------|--------|---------|
| ToolStatusForEngine(ctx, engine string) → ToolStatusInfo{ToolType, Installed, Running, Openable, BoundInstanceId} | database-mgmt 高级管理入口（读契约） | 按引擎映射工具（mysql/mariadb→phpmyadmin；mongodb→mongo_express）；部署状态+运行态+打开可用性+绑定实例（v1.1 +BoundInstanceId，高级入口绑定校验）；**入口渲染归 database-mgmt PageSpec（v1.5 已兑现）** |
| ToolDeployed(ctx, toolType string) → (bool, error)（2026-12-09 跨模块登记，不升版本） | env-mgmt（面板依赖包卸载警示在用判定的读契约消费——api-env-mgmt.md v1.9 D-30 PanelUsageGateway） | 工具档案存在即已部署（phpmyadmin / mongo_express）；**纯读档案、不探测运行态**（区别于上一行 ToolStatusForEngine——后者含运行态与打开可用性探测，供高级入口使用）；main 装配适配器注入 env-mgmt（Go 包依赖方向不变）；v0.7.1 用户裁决 |
| 打开能力共用（access/open） | database-mgmt 高级入口 | 高级入口点击→前端调 access/open（同契约）；无独立 OHS |

**进程内 OHS（消费）**：

| 服务 | 提供方 | 契约要点 |
|------|--------|---------|
| ToolCredentialGateway（InstanceCredentialsForTool/InstanceReadyForTool） | database-mgmt | vault 凭据取出仅服务端（D-10）；**已登记 api-database-mgmt.md §4.9/§5.1（v2.4 同轮联动）**；**v1.8：ReadyInfo +CredentialsUpdatedAt（additive，提供方 v2.5——登录信息更新时间比对依据，D-28）** |
| ConfigWritePipeline（Apply/Remove） | site-mgmt | R-06 四步管线泛化（D-03）；**v1.3：自动落地块创建 Apply(allowNew=true)/域名联动刷新/清块 Remove（D-19/D-20，既有 OHS 零新增契约）**；**已登记 api-site-mgmt.md v2.8（D-21/§5.1）** |
| ManagedWriteDir（v1.8 消费登记） | site-mgmt（**已登记 api-site-mgmt.md v3.1 D-22/§5.1**） | 自动落地块新建时的目录选择（D-19① 修订）：取「已被 nginx 加载且可写」的惯例目录，替换对 nginxx.FirstWritableDir 的直接调用；无可用目录→DBT_012 并呈现原因；fallback=true 时沿旧回退并在任务摘要注明；配套：NON_SITE_CONF_NAMES 含 dougong-tools.conf（D-23，db-tools 测试锁定 ToolLandingConfName 在集合内）；v1.9：+加载结论消费（IncludeDetector/FileLoaded）供 tool/list landingLoaded 投影（D-19⑨，只提示不搬移） |
| ConfigChangeHook（OnBindDomainChanged / OnEntryPathChanged，v1.3 / v1.7） | panel-core（**提供方已登记 api-panel-core.md v3.0 5.1**） | 配置变更通知钩子（D-20/D-27）：bindDomain 变更→自动块 server_name 刷新；安全入口路径开启/重新生成/关闭→不一致项重写（v1.9 收窄：入口变更实际只需重写 SignonURL；回环地址改规范路径不再随入口变化）；db-tools LandingService 实现并注册（main 装配）；钩子失败不阻断配置变更；CLI 终端命令改动不经钩子（启动自愈 + open 惰性校正兜底） |
| HostGuard/EntryPathGuard 内部端点豁免（v1.3，机制侧依赖） | panel-core（**v1.7：提供方已登记 api-panel-core.md v3.0 D-P22，含收口**） | D-21/4.4.5：/dbtool/gate/、/dbtool/signon/ 最小化直通；非内部路径强校验不变；v3.0 收口——嵌套于非当前入口前缀之下的内部端点路径一律标准 404（不落入页面兜底），滞后窗口内拒绝而非放开 |
| CredentialChangeNotifier.RegisterCredentialChangeSubscriber / CredentialChangeSubscriber.OnInstanceCredentialsChanged（v1.7；v1.8 签名对齐） | database-mgmt（**提供方已登记 api-database-mgmt.md §4.9/D-29**；契约以提供方为权威，4.1.5 代码块逐字引用） | 实例登录信息变更通知（D-28）：登录信息提交成功后进程内调用订阅方 OnInstanceCredentialsChanged(ctx, instanceID) error → mongo-express 单元连接串刷新（口令不变）+重启；订阅方错误只记日志、不阻断凭据变更；db-tools 实现并由 main 装配注册；通知未达时 tool/list/open/reopen 按登录信息更新时间比对惰性兜底 |
| 只读会话校验（VerifyWs 语义） | account-auth | gating 消费（D-11，session.go:59）；**OHS 消费已登记 api-account-auth.md v1.2（无新 HTTP 接口）** |
| 环境实况读契约 | env-mgmt | 依赖就绪度（PHP-FPM/Node/nginx）；**env-mgmt api 已登记九值（api-env-mgmt.md v1.8）——原待同步项闭环（D-18；2026-12-01 Gate 1 I-03）** |
| SysdGateway / PhpFpmGateway / nginxx | service-mgmt / site-mgmt | 共享适配层（非业务域集成） |
| AuditService.Record | account-auth | R-03 同事务脱敏（D-16） |

### 5.2 SQL 清单（SQLite 侧，全部参数绑定）

| # | SQL | 场景 |
|---|-----|------|
| 1 | INSERT INTO tool_deploy_task(tool_type, action, status, instance_id, requested_by, created_at, updated_at) VALUES(...) | 任务创建（pending，同事务发起审计） |
| 2 | SELECT * FROM tool_deploy_task WHERE tool_type=? AND status IN ('pending','running') | 互斥判定（I-06，创建事务内） |
| 3 | SELECT * FROM tool_deploy_task WHERE id=? | 任务详情 |
| 4 | SELECT * FROM tool_deploy_task WHERE [tool_type=?] [AND status=?] ORDER BY created_at DESC LIMIT ? OFFSET ? | 任务列表 |
| 5 | UPDATE tool_deploy_task SET status='running', started_at=?, updated_at=? WHERE id=? | 执行开始 |
| 6 | UPDATE tool_deploy_task SET output_tail=?, updated_at=? WHERE id=? | 输出尾部追加/定格 |
| 7 | UPDATE tool_deploy_task SET status=?, error=?, finished_at=?, updated_at=? WHERE id=? | 终态回写（同事务档案编排 I-C01） |
| 8 | UPDATE tool_deploy_task SET status='failed', error='面板重启中断', finished_at=?, updated_at=? WHERE status='running' | 重启恢复（I-09） |
| 9 | SELECT tool_type, id FROM tool_deploy_task WHERE status IN ('pending','running') | 工具列表在途标记 |
| 10 | INSERT INTO db_tool(tool_type, installed_version, deploy_path, site_ref, unit_name, instance_id, cred_cipher, cred_synced_at, created_at, updated_at) VALUES(...) | 安装落档（install succeeded 同事务，I-C01） |
| 11 | SELECT * FROM db_tool WHERE tool_type=? | 档案读取（部署状态/凭据解密/落点撤除寻址） |
| 12 | UPDATE db_tool SET installed_version=?, updated_at=? WHERE tool_type=? | 升级换版（upgrade succeeded 同事务） |
| 13 | UPDATE db_tool SET cred_cipher=?, updated_at=? WHERE tool_type=? | 凭据轮换（rotate 成功后同事务审计） |
| 14 | DELETE FROM db_tool WHERE tool_type=? | 卸载除档（uninstall succeeded 同事务） |
| 15 | SELECT * FROM db_tool | 工具列表档案存在性投影 |
| 16 | UPDATE db_tool SET cred_synced_at=?, updated_at=? WHERE tool_type=? | 登录信息同步时间回写（v1.8：刷新/轮换/升级成功后同事务审计；install 落档随 #10 写入） |

### 5.3 DDL

```sql
CREATE TABLE IF NOT EXISTS db_tool (
  id                INTEGER PRIMARY KEY AUTOINCREMENT,
  tool_type         TEXT    NOT NULL UNIQUE CHECK (tool_type IN ('phpmyadmin','mongo_express')),
  installed_version TEXT    NOT NULL,
  deploy_path       TEXT    NOT NULL,
  site_ref          TEXT    NOT NULL,                  -- 注入落点标识（来源文件+server 块定位，D-03）；v1.3 JSON 载荷 {file,index,serverName,scheme,port,autoCreated}（D-19，列不变零 DDL）
  unit_name         TEXT,                              -- mongo_express=dougong-mongo-express.service；phpmyadmin=NULL
  instance_id       INTEGER,                           -- mongo_express 目标实例引用（db_instance.id）；phpmyadmin=NULL
  cred_cipher       TEXT    NOT NULL,                  -- AES-256-GCM 密文（I-02 零回显；dbtool-cred.key 0600）
  cred_synced_at    TEXT,                              -- v1.8（迁移 025）：最近一次写入 mongo-express 单元时实例登录信息更新时间（RFC3339 UTC）；NULL=从未登记/phpmyadmin
  created_at        DATETIME NOT NULL,
  updated_at        DATETIME NOT NULL
);
CREATE TABLE IF NOT EXISTS tool_deploy_task (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  tool_type    TEXT    NOT NULL CHECK (tool_type IN ('phpmyadmin','mongo_express')),
  action       TEXT    NOT NULL CHECK (action IN ('install','upgrade','uninstall')),
  status       TEXT    NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','running','succeeded','failed')),
  instance_id  INTEGER,                               -- 安装时目标实例（溯源）
  output_tail  TEXT    NOT NULL DEFAULT '',           -- ≤200 行定格
  error        TEXT,
  requested_by TEXT    NOT NULL,
  created_at   DATETIME NOT NULL,
  updated_at   DATETIME NOT NULL,
  started_at   DATETIME,
  finished_at  DATETIME
);
CREATE INDEX IF NOT EXISTS idx_dbtool_task_type_status ON tool_deploy_task(tool_type, status);
CREATE INDEX IF NOT EXISTS idx_dbtool_task_created ON tool_deploy_task(created_at);
```

> 迁移：**013_db_tools.sql**（001~012 已占用，012=env_bootstrap；013 为下一空号，backend/internal/store/migrations/ 实存核验）——两表初建+两索引；db_tool.tool_type UNIQUE 承载一工具一档案（I-01）；tool_deploy_task tool_type+status 组合索引承载互斥查询（I-06）；无既有数据迁移（新模块）。凭据密钥文件 dbtool-cred.key（dataDir，0600，首次初始化 crypto/rand 32B，沿 db-cred.key 先例 vault.go:14-24）；internal-secret/mongo-express-auth.conf 秘密文件安装时生成（0600）。**v1.3 零 DDL 变更零新迁移**：siteRef +port/autoCreated 为 site_ref JSON 载荷扩字段（TEXT 列不变，parseSiteRef 缺字段零值向后兼容）；tool_deploy_task.error 文本构造扩展（列语义不变）；自动落地块为 nginx 配置文件（dougong-tools.conf）非 SQLite 对象（零块台账）；迁移 013 形态不变。**v1.7 零 DDL 零新迁移**：入口路径烘焙状态以磁盘实况判定零台账（D-27）。**v1.8 DDL：+1 列 +1 迁移（v1.9：编号 025 已由主会话批准）**——迁移文件 **`backend/internal/store/migrations/025_dbtool_cred_synced_at.sql`**，内容：`ALTER TABLE db_tool ADD COLUMN cred_synced_at TEXT;`（可空无默认，既有行自动为 NULL=待首次打开补登记）。**升级测试要求（ADD COLUMN 型同样要重放升级，不得以「新装通过」代替）**：在含 v1.8 之前数据的库上模拟升级——先 `ALTER TABLE db_tool DROP COLUMN cred_synced_at;` 再 `DELETE FROM schema_migrations WHERE version = '025_dbtool_cred_synced_at';`（迁移账本 schema_migrations(version TEXT) 以迁移文件名〔不含 .sql〕登记版本，迁移器见 backend/internal/store/migrate.go），然后以新版启动；断言：迁移被重新执行并在 schema_migrations 重新登记、列恢复且为 TEXT 可空、既有 db_tool 行 cred_synced_at 为 NULL、已装 mongo_express 的 tool/list 报 credentialStale=true、首次 access/open 完成刷新并把时间戳回写非空；迁移重复执行安全性以账本登记为准（已登记则跳过）；v1.7 曾设计的 cred_cipher JSON 指纹字段（mongoCredDigest）未落码，随 v1.8 契约对齐废止、无需回收。

## 6. 更新记录

### 6.1 变更记录

| 版本 | 日期 | 变更类型 | 变更摘要 | 目标节号 |
|------|------|---------|---------|---------|
| v1.0 | 2026-11-19 | initial | 首次生成：10 端点（面板面 8：GET 3 两角色〔tool/list、task/list、task/detail〕+ POST 5 admin+CSRF〔install/upgrade/uninstall/access/open/access/rotate〕；内部 2：gate/verify〔裸 200/401，auth_request〕+ signon/verify〔令牌四重校验+凭据 loopback 注入〕）+ 2 表 DDL（db_tool 部署档案+凭据密文 UNIQUE tool_type / tool_deploy_task 四态台账，迁移 013）+ 12 错误码（DBT_001~012 + 复用 AUTH 族）+ 3 枚举引用（D2 定稿入池）+ 6 审计动作码（dbt_*，detail 脱敏）+ 18 设计决策（D-01 资源段 dbtool/D-02 实时投影/D-03 面板域 location 注入〔关闭待对齐-3〕/D-04 异步互斥/D-05 sha256 强制/D-06 phpMyAdmin 形态/D-07 mongo-express 形态/D-08 basic auth 注入轮换/D-09 signon 令牌规约〔HMAC+60s+一次性+绑定〕/D-10 凭据 OHS/D-11 内部端点三重防护〔关闭待对齐-2，account-auth 无新 HTTP 接口〕/D-12 DBT 码族/D-13 编译期常量〔关闭待对齐-4 部分，版本 sha256 落码取证⚠️〕/D-14 升级/D-15 卸载数据保全/D-16 审计码/D-17 混合模式/D-18 Node 复用 env-mgmt）+ 跨聚合根 I-C01~C03 + 聚合内 I-01~I-13 + 网关契约（ToolDeployGateway/ToolCredentialGateway/ConfigWritePipeline/SysdGateway 扩展 DaemonReload〔单元文件经文件通道非 dbus〕）+ 跨模块同轮提供方登记 3 完成（db-mgmt v2.4 凭据 OHS §4.9/site-mgmt v2.8 管线 OHS D-21/account-auth v1.2 会话校验消费，沿 v2.2 先例）+ 待同步项 2（env-mgmt Node api 增量〔env_type 八值/DDL CHECK 迁移，其 D3 轮〕/database-mgmt 高级入口 PageSpec 渲染〔其 D4 轮〕）；关闭 prd-db-tools 待对齐-1（DDL/常量定稿）/-2（内部端点形态）/-3（路径形态）/-4（常量表，版本哈希落码取证）；待对齐-5（凭据刷新时机）保守口径=升级/重装刷新维持待 D3 后续轮裁定、待对齐-6 归 D4；无旧版对比 | — |
| v1.1 | 2026-11-19 | interface_changed | D4 高级入口绑定校验联动（database-mgmt PageSpec v1.5 消费需求）：tool/list 响应 items +boundInstanceId: number\|null（mongo_express=部署绑定实例 db_tool.instance_id；phpmyadmin=null 打开时绑定）——高级入口判定工具绑定实例与当前治理实例一致性（PageSpec 6.8 步骤 4）；5.1 ToolStatusForEngine 读契约 +BoundInstanceId；**零新增接口/零 DDL 变更**（db_tool.instance_id 既有列投影，additive 响应字段）；database-mgmt PageSpec 待同步项就此兑现（v1.5） | 4.1.4（tool/list）/ 5.1 |
| v1.2 | 2026-11-19 | interface_added | Gate 1 WARN 修复轮（W3/W4，gate1-db-tools-2026-11-19.md）：**W3 +GET /dbtool/access/reopen**（phpMyAdmin SignonURL 重认证 GET 落地载体——admin 会话 gating〔AuthRequired+RoleRequired admin〕，GET 重定向流程无 CSRF，query instanceId，重签 signon 令牌后 302 回工具 URL 附新令牌片段；承载工具内 PMA 会话过期后的 302 GET 重认证二次流程，主打开流程 access/open 不变）；面板面 8→9、总端点 10→11（内部 2 不变）；D-01 access 资源段 +reopen / D-06 SignonURL 改指向 reopen（instanceId 经非敏感 dg_tool_instance cookie 承载，config.inc.php 经 PHP 动态拼接 $_COOKIE）/ D-09 +重认证流程；3.3 矩阵 +reopen 行 / 3.1 用户类型标注+CSRF GET 豁免安全口径 / 4.1.4 接口清单+详情 bullet+跨接口复用+幂等 / 常量 +SIGNON_REOPEN_PATH·TOOL_INSTANCE_COOKIE / 5.1 +reopen 行；**零 DDL 变更**（无新表/列，令牌消费台账仍内存态）；admin PageSpec Action +1（dbtoolReopen，S7 9/9）+readonly 负空间 +dbtoolReopen（admin 专属 ⚠️A10）。**W4 4.4.2④ sessionDigest 绑定校验显式化**：SignonScript 从浏览器工具路径请求读 $_COOKIE['dg_session'] 并随 loopback 回调转发（会话标识校验来源；与「凭据响应不经浏览器」不矛盾）——rule_changed，安全约束本身不削弱。 | 3.1/3.3/3.4/4.1.4/4.4.2/5.1（D-01/D-06/D-09） |
| v1.3 | 2026-11-19 | rule_added + field_added + interface_changed | 自动 nginx 落地增量 D3（d0-clarification-dbtools-auto-landing-2026-11-19.md 拍板 Q1/Q1b/Q2/Q3，prd-db-tools.md v1.2 FR-11~14，domain-model.md v1.26，D1 BA v1.1/AA v1.2/FL v1.1 ⚠️A14~A17）：**+D-19 自动落地块**（0 匹配自动建 {惯例目录}/dougong-tools.conf listen 18090 绑定 0.0.0.0/端口探针占用→DBT_012 reason/幂等复用两工具共用/ConfigApply allowNew=true/两工具均卸载清块 autoCreated 判定非自动块不动/安装成功放行提示）+**D-20 域名联动**（server_name 未绑 _ /已绑 BindDomain+if ($host !~* "^域名$") return 404 镜像 HostGuard/钩子主通道 ConfigChangeHook.OnBindDomainChanged+install/open 惰性校正兜底/钩子失败不阻断配置变更/一致零写入幂等）+**D-21 HostGuard/EntryPathGuard 内部端点豁免**（INTERNAL_EXEMPT_PREFIXES=/dbtool/gate/·/dbtool/signon/ 最小化直通，非内部路径强校验不变 fail-closed 不变，豁免 Host/入口路径校验而非鉴权——loopback+秘密头+会话/令牌防护链全量不变；落点归 panel-core middleware 跨模块待同步项）+**D-22 reason 可见**（worker finish error=opErr.Error()+data.reason 追加，DBT_012 reason 细分文案，task.error DTO 形状不变内容扩展）+**D-23 toolBaseHost 端口分支**（port≠0→scheme://hostname:port，hostname=BindDomain 优先否则 requestHost 去端口；port=0 沿旧形态；open URL/reopen 302 Location 同口径 IP:18090/域名:18090）；**D-03 修订**（无候选→自动建块不再直接 failed；siteRef +port/autoCreated JSON 载荷）；**field_added：tool/list items +landingPort: number\|null/autoCreated: boolean\|null**（additive 可空，未装=null，已装=siteRef 投影旧档案缺省 0/false）；**interface_changed：open/reopen URL 构造口径+task error 文本内容+内部端点网关豁免**（路径/方法/权限矩阵零变化）；**零新 HTTP 接口**（11 端点不变，自动落地/域名联动/reason 为 worker/钩子/错误文本内部机制）；**零 DDL 零新迁移**（site_ref JSON 扩字段/error 文本构造，迁移 013 形态不变）；**零新错误码**（DBT_012 reason 细分）/**零枚举变更**（port 数值/autoCreated 布尔非枚举）；+I-C04 自动块与档案一致+I-14 落地引用与块一致+2.3 编排三行（自动建块/域名联动刷新/卸载清块）；+LandingService 领域服务+ConfigChangeHook 消费契约+ProbePortAvailable 网关方法；常量 +TOOL_LANDING_PORT=18090/TOOL_LANDING_CONF_NAME=dougong-tools.conf/TOOL_LANDING_BIND=0.0.0.0/INTERNAL_EXEMPT_PREFIXES；4.4.4 +自动块模板+server_name 规约+清块规约；**+4.4.5 豁免安全规约专节**（豁免集合/HostGuard/EntryPathHandler 语义/安全不削弱边界/链序/验收五条）；3.1 +接口面变更纪律行/DTO 可空纪律扩；3.2/3.3/3.4/5.1/5.3 同步；关闭 prd 待对齐-7 部分（块模板/占用探测/钩子签名/惰性触发点/reason 文案/siteRef 字段名定稿）；**跨模块待同步项 +2（api-panel-core.md：配置变更钩子提供 S-11-01/HostGuard·EntryPathGuard 豁免 S-07，本轮不代改）**；PageSpec 联动归 D4（tool/list 新字段呈现+打开 URL 端口口径，admin/readonly v1.2） | 1.1/1.2/1.3（D-03/D-19~D-23）/1.4/1.5/2.2/2.3/3.1/3.2/3.3/3.4/4.1.1/4.1.4/4.1.5/4.2.1/4.2.2/4.2.4/4.4.1/4.4.2/4.4.4/4.4.5/5.1/5.3 |
| v1.4 | 2026-11-28 | rule_added + field_added + interface_changed | 落地块 HTTPS 增量（2026-11-28 实机取证 v0.6.7：面板域名经 Cloudflare 橙云代理时 18090 不在 CF 转发端口集恒不可达〔ERR_CONNECTION_REFUSED〕；灰云直连+面板 HTTPS 会话 cookie Secure 位致 http 工具落地 gating 失效；Origin CA 证书仅 CF 边缘信任为设计使然）：**+D-24 落地块 HTTPS 监听**（HTTPS 面板且 panel_cert 可用〔CertMaterial 非 ErrNoRows/非空〕→自动块追加 listen 2087 ssl+ssl_certificate/key 两行〔面板证书物化落盘 {dataDir}/tools/landing-cert.pem·landing-key.pem 0600，nginx master root 读取〕+块外 Landing cert fingerprint 指纹注释〔sha256 前 16 hex；证书轮换→文件重写→指纹变更→conf 重写→ConfigApply reload 装载新证书〕；TOOL_LANDING_TLS_PORT=2087 编译期常量——2083 面板已占用，2087 在 CF 代理端口集内、灰云直连同端口可达；建块探针 TLS 态加探 2087 占用→DBT_012 reason）+**D-24 toolBaseHost https 分支**（+tlsPort 参数：自动块且落盘实况具 2087 监听〔lazyRefreshLanding 返回 landingTLSPortFromConf，刷新失败窗口以磁盘为准不虚设 https〕→URL https://{hostname}:2087 覆盖 http 口径，open/reopen 302 同口径）+**刷新对账扩展**（refreshLandingServerName→refreshLandingBlock：server_name/if+TLS 行组+指纹注释按 desired 对账全一致零写入幂等，工具 location 注入字节不动；旧版本 http-only 块升级经复用刷新/钩子/惰性校正补齐=升级自愈主通道；TLS 材料供给失败〔非未配置证书〕→钩子跳过刷新保住既有 TLS 行防降级删行）+**install 输出尾部提示** TLS 态追加「、2087」；**field_added：tool/list items +landingTlsPort: number\|null**（additive 可空：HTTPS 面板且证书可用=2087，未装/既有块/非 HTTPS/证书未配=null 不虚构）；**interface_changed：open/reopen URL 构造口径**（路径/方法/权限矩阵零变化）；**零新 HTTP 接口**（11 端点不变）/ **零 DDL 零新迁移**（证书物化为文件非库对象）/ **零新错误码**（DBT_012 reason 细分「工具 HTTPS 端口 2087 被占用」）/**零枚举变更**；常量 +TOOL_LANDING_TLS_PORT=2087/TOOL_LANDING_CERT_FILE/TOOL_LANDING_KEY_FILE；3.1 DTO 可空纪律/3.4 常量表/4.1.4 tool·list/4.4.4 块模板+TLS 对账规约/5.1/5.3 同步；+I-14 TLS 监听一致；前端联动归 D4（地址行/文案/引导自适应 https:2087 形态） | 1.1/1.2/1.3（D-24）/1.3 增量摘要/3.1/3.4/4.1.4/4.4.4/4.4.5 前置（D-24）/5.1/5.3/6.1 |
| v1.5 | 2026-11-29 | rule_changed | 内部回环 TLS 跟随 D-25（2026-11-29 实机取证 v0.6.8：面板 HTTPS+自动块形态工具一律 500，`auth request unexpected status: 400`——Go TLS 监听对明文回环请求标准 400 应答）：**panelLoopbackBase scheme 跟随 HTTPSEnabled**（gate 子请求+signon.php 回调同出处）+**gate location HTTPS 态 +proxy_ssl_verify off**+**signon.php HTTPS 态 curl +VERIFYPEER false/VERIFYHOST 0**（安全边界不变：回环地址+内部秘密头 D-11 三重防护，证书校验豁免仅回环目标）；**rule_changed：4.4.4 gate location 模板 HTTPS 分支**（既有 HTTPS+自动块装机升级后需重装/重触发注入以重新烘焙——刷新对账不触及 location 字节，手工补丁口径见 D-25）；**零新 HTTP 接口/零 DDL/零新错误码/零枚举变更/零 DTO 变更**；部署事实补记：用户机 nginx.conf 缺 sites-enabled include（面板写入配置从未加载，18090 从未监听）——include 感知目录选择归产品侧另轮；**+D-07 bind 经包根 config.js 覆盖文件钉死 127.0.0.1**（实机裁定：mongo-express 1.0.0 bind host 无 env 支持——env 写任何变量名都回落 localhost→Node 17+ 绑 ::1 单栈 IPv6 回环→nginx 127.0.0.1 proxy 502；install/upgrade 在 npm install 后重写 config.js 0644，unit 移除 bind env 行；MONGO_EXPRESS_BIND 常量行同步）；**+D-06 SignonURL 表达式结构引号修正**（URL 前缀进 phpEscape、闭合引号与 ` . $dgToolInstance` 拼接裸露——原实现把 `?instanceId='` 的收尾引号一并转义，字符串字面量永不闭合吞掉下一行 `$cfg['Servers']` 引号处炸 parse error，phpMyAdmin「Failed to read configuration file!」+php -l `unexpected identifier "Servers"` line 13 实机取证；静态单引号配平回归锁 phpSingleQuoteBalance 进三安装用例——此前测试仅 substring 断言查不出坏 PHP）；**+D-06 signon.php SignonScript 契约修正**（实机取证 AuthenticationSignon.php:131/156：include 回调脚本后调用 get_login_credentials 传**单参**——原「文件作用域 curl+写 $_SESSION」形态缺该函数→PMA include 即 fatal→裸 "Error" 页 200；修=signonPHP 重写为定义 get_login_credentials($dgUser, $dgPass='')〔第二参须默认值否则 ArgumentCountError〕、校验通过返回 array(user, password) 且 $_SESSION['PMA_single_signon_user/password/host/port'] 持久化（A-DBT4 host/port 建连语义恢复）；无 dg_signon 的调用（PMA AJAX）读回会话持久化凭据——否则 PMA 视为未登录 302 到 SignonURL（工具端口→面板端口跨源），fetch 被 CORS 拦→「error (rejected)」（实机取证 2026-11-29）；signon.php 同入配平回归锁）| 1.3（D-25）/4.4.4/6.1 |
| v1.6 | 2026-11-30 | rule_changed | phpMyAdmin 程序目录迁出数据目录 D-26（2026-11-30 实机取证 v0.6.9：升级后 403 复发——install.sh 每次运行强制数据目录 0700，www-data 穿不进 {TOOL_DIR}/phpmyadmin；手工 chmod 0711 每次升级被重置）：**+TOOL_WEB_DIR=/var/www/dougong-tools**（程序树落 {TOOL_WEB_DIR}/phpmyadmin，目录 0755/文件 0644 与 umask 解耦；秘密文件仍留 {TOOL_DIR}）+TempDir 粘滞位 1777 经 Chmod 落定（MkdirAll 的 mode 被 umask 削成 0755 致「TempDir is not accessible」）+档案 deploy_path 驱动卸载白名单（兼容新旧两落位，其余拒绝）+升级遇旧落位档案→任务 failed、reason 引导卸载重装；**rule_changed：D-06 解压目录/3.4 TOOL_DIR 语义与 +TOOL_WEB_DIR/4.4.4 location alias·SCRIPT_FILENAME/5.x deploy_path 语义**；**零新 HTTP 接口/零 DDL/零新错误码/零 DTO 变更**；DeployGateway +Chmod（umask 无关权限落定）；D-25 所记「docroot 迁出 0700 数据目录」待修项就此关闭 | 1.3（D-06/D-13/D-26）/3.4/4.4.4/5.x/6.1 |
| v1.7 | 2026-11-30 | rule_added + field_added + rule_changed | v0.7 迭代增量 D3（d0-clarification-v0.7-iteration-2026-11-30.md A3 烘焙侧/B7/A4 文档同步，prd v1.3、D1 三文档 BA v1.2/AA v1.3/FL v1.2）：**+D-27 入口路径变更重烘焙**（A3：实况取证——gate location proxy_pass 回环地址 / config.inc.php SignonURL / signon.php 回调三处烘焙安装时入口路径，重新生成后工具 500/404、**关闭后 gate 子请求落入 SPA 页面兜底得 200 致访问校验被绕过**；规约=panel-core 配置变更通知钩子 OnEntryPathChanged 主通道 + 面板启动自愈 + open·reopen·install·upgrade 惰性校正兜底；staleCheck 以磁盘实况判定零台账；rebakeEntryPath 三步〔gate 标记 span 经 ConfigApply R-06 重写 / config.inc.php 重渲染 / signon.php 重渲染〕；失败记日志成功步骤不回滚；nginx 文件刷新模块级互斥；滞后窗口由提供方收口规则拒绝而非放开〔api-panel-core.md v3.0 D-P22〕）+**D-28 mongo-express 凭据变更传播**（B7：消费 database-mgmt 凭据变更通知 CredentialChangeHook.OnInstanceCredentialsChanged〔提供方登记为 api-database-mgmt.md 跨模块待同步项〕→ 单元连接串刷新〔basic auth 口令不变〕+ daemon-reload + 重启 + 就绪等待 ≤5s + 失败回滚；cred_cipher JSON +mongoCredDigest 指纹作惰性兜底〔open/启动恢复比对〕；I-15 不变量；审计码 +dbt_credential_refreshed）；**field_added：tool/list items +entryPathStale: boolean\|null / +credentialStale: boolean\|null**（additive 可空，未装=null；phpmyadmin 的 credentialStale 恒 null）；**interface_changed：open/reopen 前置惰性同步 + install 执行链 +staleCheck**（路径/方法/权限矩阵零变化）；DBT_012 reason +「连接凭据同步失败」；常量 +CREDENTIAL_REFRESH_READY_TIMEOUT=5s；**rule_changed**：1.2 边界⑬「HTTPS 工具落地 OUT」订正为已随 v1.4 D-24 落地（自有证书/端口可配仍 OUT）、⑮ panel-core 钩子与豁免「跨模块待同步项」改为「提供方已登记 api-panel-core.md v3.0」（v1.3 所记两项闭环）；1.5/3.2 panel-core 与 database-mgmt 行同步；4.4.4 gate location 模板补烘焙值重写说明；4.4.5 +「提供方登记与收口」行与验收第⑥条；4.1.5 ConfigChangeHook 契约块 +OnEntryPathChanged、+CredentialChangeHook 消费契约块；5.1 消费表两行改「已登记」+CredentialChangeHook 行、tool/list 与 open 行字段同步；**零新 HTTP 接口/零 DDL 零新迁移/零新错误码/零枚举变更**；安全约束零削弱（gating/signon/vault/localhost 全量适用，滞后窗口封堵为净增强）；M1~M5 增量重跑通过 | 1.1/1.2/1.3（D-27/D-28）/1.4/1.5/2.2/2.3/3.1/3.2/3.4/4.1.1/4.1.4/4.1.5/4.4.4/4.4.5/5.1/5.3/6.1 |
| v1.8 | 2026-11-30 | rule_changed / field_added / table_changed | 契约对齐与跨模块登记（主会话裁定；输入 prd-db-tools.md v1.4、api-database-mgmt.md v2.5 §4.9/D-29、api-site-mgmt.md v3.0 D-22/D-23/5.1）：**rule_changed：D-28 改按统一契约**——推送=`RegisterCredentialChangeSubscriber(sub CredentialChangeSubscriber)` + `CredentialChangeSubscriber { OnInstanceCredentialsChanged(ctx, instanceID int64) error }`（实例登录信息提交成功后调用，订阅方错误只记日志不阻断凭据变更；main 装配期注册）；惰性校正=`InstanceReadyForTool` 的 `ReadyInfo.CredentialsUpdatedAt`（RFC3339 UTC，未配置为 null）↔ 档案新列 cred_synced_at，在 tool/list/access/open/access/reopen 比对，不一致先刷新；`credentialStale` 语义=「档案时间戳 ≠ 当前 CredentialsUpdatedAt」；**连接串指纹（mongoCredDigest 与 cred_cipher JSON 指纹字段）废止**，list 路径不解密凭据；不再单设启动凭据扫描（重启后首次 list/open 比对覆盖）；**field_added / table_changed：db_tool +cred_synced_at TEXT NULL**（ADD COLUMN 迁移 025，编号待主会话确认；旧档案 NULL=首次打开补登记）；+不变量 I-16（v1.7 更新记录行所记指纹不变量编号「I-15」为笔误——I-15 自 v1.7 起即入口路径一致性不变量，v1.8 起凭据一致性不变量定为 I-16）；**rule_changed：D-19① 自动落地块目录**改经 site-mgmt 写入目录选择供给 ManagedWriteDir（替换 nginxx.FirstWritableDir 直接调用；partial/unknown 回退并置 fallback；无可用目录→DBT_012 data.reason 含原因）；dougong-tools.conf 列入 site-mgmt NON_SITE_CONF_NAMES（测试锁定 ToolLandingConfName 在集合内）；DBT_012 reason「nginx 配置目录不可用: {原因}」；4.1.5 +ManagedWriteDir 消费块、CredentialChangeHook 块改订阅方契约块、ReadyInfo +CredentialsUpdatedAt；5.1 +ManagedWriteDir 行、通知行改「已登记」；5.2 +SQL #16（#10 INSERT +cred_synced_at）；5.3 +列与迁移说明；1.1/1.2/1.4/1.5/2.2/2.3/3.1/3.2/3.4 同步；D-25 部署事实注「另轮裁定」改「已定稿并登记」；1.2 ⑨ 高级入口待同步项改「已兑现」、D-20⑤/D-21 标题与 1.5 site-mgmt 行的「提供方待同步」陈旧表述改「已登记」（订正，非新变更）；**零新 HTTP 接口/零新错误码/零枚举变更**；M1~M5 增量重跑通过；依据指针同步 D1 三文档 v1.3/v1.4/v1.3 | 1.1/1.2/1.3（D-19①/D-25 注/D-28）/1.4/1.5/2.2/2.3/3.1/3.2/3.4/4.1.1/4.1.4/4.1.5/5.1/5.2/5.3/6.1 |
| v1.9 | 2026-11-30 | rule_changed / field_added | 用户裁决落实轮（输入 prd-db-tools.md v1.5、d0-clarification-v0.7-iteration-2026-11-30.md A3 用户裁定备选落法；提供方现状：api-panel-core.md v3.2 D-P21/D-P22 注记）：**rule_changed：D-27 收窄**——访问校验回环地址（gate location proxy_pass）与 signon.php 回调地址改用不带入口前缀的规范路径 `{scheme}://127.0.0.1:{ListenPort}/dbtool/gate/verify`、`…/dbtool/signon/verify`（INTERNAL_EXEMPT_PREFIXES 豁免集合内，入口开启/关闭均可达，不再随入口变化）；仍随入口重写的只剩浏览器可见的 SignonURL（reopen 地址）；OnEntryPathChanged 消费面相应缩小；staleCheck 比对项调整（回环地址比对「是否规范路径 + scheme 当前值」，入口路径只比对 SignonURL 前缀；回环 scheme 自愈比对保留）；**既有装机一次性迁移**（惰性校正/启动自愈重写 gate 回环地址与 signon.php 回调到规范路径）——与 v0.6.11 收口规则（D-P22③，提交 d6bd7f0）的关系：入口变更后带旧前缀的回环地址已 404，迁移是恢复工具可用的必要步骤，不能只靠重装；D-21③/D-25①/4.4.4 gate 模板/4.4.5 豁免与验收行同步（规范路径成为内部调用方主通道）；I-15、2.3 编排行、tool/list entryPathStale 语义同步；**迁移 025 批准**：5.3 写明文件名 `025_dbtool_cred_synced_at.sql`、DDL 与升级测试要求（ADD COLUMN 型同样要重放升级：删列、删账本行后启动）；**field_added：tool/list items +landingLoaded: boolean\|null**（D-19⑨：自动落地块所在文件是否被 nginx 加载——沿用 site-mgmt 加载检测结论 IncludeDetector/FileLoaded，不另设检测；false 只提示、不搬移、无迁移动作，与站点一致；partial/unknown=null）；3.2/4.1.5/5.1 +加载结论消费；**零新 HTTP 接口/零新错误码/零枚举变更**；M1~M5 增量重跑通过；**2026-11-30 订正（不升版）**：①3.4 枚举表 env_type 补 python（九值，与枚举池一致）；②4.1.5 登录信息变更两处契约代码块改为与提供方 api-database-mgmt.md §4.9 逐字一致（以提供方为权威；消费侧备注移出代码块，删去「以主会话通知批4 对齐后的裁定口径为准」等过程性文字，D-28① 补提供方 D-30 口径：单订阅方等待上限 30s、实现须幂等且尊重 ctx）；M1~M5 复跑通过；**2026-12-01 Gate 1 订正（不升版本）**：W-02 输入行「domain-model.md v1.27 待同步」改「v1.30 已登记」；W-03 正文指针刷新（api-site-mgmt v3.0→v3.1 九处、api-database-mgmt v2.5→v2.7、prd-env-mgmt v1.3→v1.8；更新记录行历史指针不动）；W-05 DBT_012 reason 与 D-28⑤⑦ 用户文案「连接凭据同步失败/连接凭据待同步」改「数据库连接信息同步失败/连接信息待同步」（D0 §4 文案纪律，与聚合侧「连接登录信息待同步」用词统一）；I-03 env-mgmt「Node 增量待同步/七值/八值」历史残留三处清理（api-env-mgmt.md v1.8 已登记九值，含 python）；2026-12-01：4.1.5 ToolCredentialGateway 块 ReadyInfo 随提供方 §4.9 权威定义补齐为 4 字段（+CredentialsUpdatedAt *string 及尾注，逐字一致恢复；Gate 1 I-07 闭环）；**代码对齐订正（不升版本，2026-12-01）**：D-27④ staleCheck 判定订正——文件读失败判不一致；「不含」的比对对象为已存在的标记 span 内容，标记 span 整体缺失不判不一致（原「任一不含即判不一致」会把文件被外部清空误判为待同步并重写注入，掩盖更大破坏；backend/tasks.md R4 报告 A-DBT29）；接口/契约零变化；错误码表 DBT_002/003/006~011 行说明列文案逐字对齐 errcode 现行消息（凭据→账号密码、令牌→登录凭证，c9312a3 口径） | 1.1/1.2/1.3（D-19⑨/D-21③/D-25①/D-27）/1.5/2.3/3.1/3.2/4.1.1/4.1.4/4.1.5/4.4.4/4.4.5/5.1/5.3/6.1 |；**跨模块登记（不升版本，2026-12-09）**：进程内 OHS（提供）表 +ToolDeployed(ctx, toolType) → (bool, error)（纯读档案：工具档案存在即已部署；不探测运行态）——供 env-mgmt 面板依赖包卸载警示的在用判定消费（api-env-mgmt.md v1.9 D-30 PanelUsageGateway，v0.7.1 用户裁决）；零 HTTP 接口变更、零错误码、零枚举、零 DDL

### 6.2 变更类型词汇表

| 变更类型 | 含义 | 需要目标节号 |
|---------|------|------------|
| `initial` | 首次生成 | 否 |
| `structural` | 章节增删/重组 | 否 |
| `table_added` / `table_changed` | 新增/变更数据表 | 是 |
| `field_added` / `field_changed` / `field_removed` | 字段增删改 | 是 |
| `enum_added` / `enum_value_added` / `enum_value_changed` | 枚举增删改 | 是 |
| `interface_added` / `interface_changed` / `interface_removed` | 接口增删改 | 是 |
| `state_added` / `state_changed` / `flow_added` / `flow_changed` | 状态/流转 | 是 |
| `rule_added` / `rule_changed` | 规则增删改 | 是 |
| `event_added` / `event_changed` | 领域事件 | 是 |

### 6.3 版本号规则

语义化版本：vMAJOR.MINOR——结构/接口增删改升 MAJOR；字段/枚举/规则微调升 MINOR；本文档随模块迭代在 6.1 追加行。
