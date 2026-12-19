# 斗拱面板 网站管理（site-mgmt）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v3.4 |
| 状态 | 稳定 |
| 最后更新 | 2026-12-19（v3.4 rule_added：一键部署自动建站与 HTTPS 配套消费登记——app-mgmt quickdeploy 复用既有 CreateSite/UpdateSite/CertList/CertDeploy/DeleteSite，零新 HTTP/字段/DDL/错误码/枚举；详见增量 v3.4）；2026-12-15（v3.3 rule_added：已安装到面板的网站证书在续期或替换成功后，按变更前指纹回写 panel_cert，失败不回滚网站证书操作）；2026-12-01（v3.2 面板证书生命周期增量，输入 d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md F3~F5：field_added——GET /sites/cert/list 响应条目 +`installedOnPanel:boolean`（按证书指纹〔DER SHA-256〕与 panel-core 当前证书指纹比对，消费 panel-core 进程内 OHS PanelCertFingerprinter，不新增持久化列）；**OHS 登记**：本模块向 panel-core 提供 PanelCertRecordReader（证书行与材料只读读取，cert/deploy 消费，1.5/5.1）；**消费登记**：证书页「面板访问证书」卡与行内「安装到面板 / 从面板解除」消费 panel-core cert/status·config/detail·cert/deploy·cert/detach（1.5/5.1）；CERT_006 面板场景订正注（面板安装关系的解除不经按站点寻址的 cert/undeploy）；v3.1 及此前见更新记录） |
| 输入 | prd-site-mgmt.md v1.4（v0.7 迭代增量 FR-31~34 与 FR-06/07/08/09/13/14~17/20/25/26 增项 ⚠️A21~A24；v1.2 Gate 1 改判 DNS-01 纳入 ⚠️A20；v1.1 ⚠️A18/A19）、domain-model.md v1.30（site 投影字段 origin / legacy / siteType / loaded / securityHeaders 与登记表 site_exclusion〔迁移 023〕已登记）、d0-clarification-site-mgmt.md、d0-clarification-v0.7-iteration-2026-11-30.md（A1/A2/B1/C8）、**d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md（v0.7.0 补发增量 F3~F5：证书安装到面板 / 从面板解除 / 证书页「面板访问证书」卡与 installedOnPanel）**、api-panel-core.md v3.4（D-P26：cert/status 扩展字段 / cert/deploy / cert/detach / 指纹供给 PanelCertFingerprinter / config/detail https 组）、D1 三文档（BA/AA v1.4、FL v1.5）；v1.0 基线输入见变更记录 |
| 接口规约 | 技术栈 go-vue3（backend-02-api-conventions）；**项目既有契约优先**——本模块自 v1.0 起沿用 `/sites/{resource}/{action}` 三段式（无 `/api/v1` 前缀）、读 GET / 写 POST、包络字段 `message`（与栈规约 `msg` 的差异为项目级既定偏差，全模块一致，不在本轮变更）；认证=HttpOnly Cookie 会话 + CSRF token（R-02，复用 account-auth）；鉴权=RBAC 两角色边界矩阵（ADR-018）；安全写入=R-06 四步强制前置（本模块核心约束） |

## 1. 模块设计概述

### 1.1 业务背景及目标

网站管理是斗拱面板的核心卖点模块（M3，材料明示工作量最大）：存量 nginx 站点不重装、不重建——扫描惯例配置目录解析为结构化站点对象（R-15），面板内结构化与源码双模式编辑后经固定安全流程写回原文件（R-06 备份→修改→`nginx -t`→失败自动回滚；R-07 Raw 原文保留；R-16 其余站点零影响），并提供三模板建站、站点启停/日志/重载与证书全生命周期治理（ACME HTTP-01/TLS-ALPN 经 ACL 申请、部署、自动续期、存量识别导入，ADR-024 六状态机）。round-trip 保真是全部写回能力的共同前提（样本集 ≥ 20 为验收硬项，idea.md §6 M3）。服务对象：管理员（admin）与只读用户（readonly）——readonly 查看站点列表/详情、证书清单与日志尾部（D0 口径 + ADR-018）。v3.0（v0.7 迭代）补齐四块：**配置加载目录识别**（面板写入的配置必须被 nginx 实际加载——识别主配置 include 链、只写被加载且可写的目录、未加载即提示）、**站点生命周期终点动作**（面板创建站点删除 / 存量导入站点移出管理与重新纳入，以配置文件首部面板标记区分来源）、**站点安全加固**（按 server 块开关预设安全响应头）、**存量证书识别只认站点**（面板自有配置块不进站点列表、不参与证书识别）。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | 存量扫描导入（扫描→指令树解析→server 块提取→写回落点登记）、配置加载目录识别（主配置 include 链逐层展开，写入目录择定与未加载提示）、安全写入管线（R-06 四步+R-16 隔离，含删除形态）、站点列表/详情/结构化编辑/源码编辑、三模板建站（带面板标记、写入被加载目录）、站点删除（面板创建）/ 移出管理与重新纳入（存量导入）、安全响应头开关、站点启停/日志尾部/重载、证书签发（ACME HTTP-01/TLS-ALPN/DNS-01）/部署/解除/自动续期/手动重试/清单/删除、DNS 凭证管理 |
| 本模块不做（接口边界） | ① Apache/Caddy 等 web server、多 nginx 实例——D0 OUT；② 全局主配置（nginx.conf）编辑——⚠️A17 不提供入口；**面板不自动修改主配置、不代为补写 include**（未加载时只提示，OUT-12）；③ 已落在未加载目录的站点/面板自有配置块「一键迁移」——本轮不做（OUT-14，迁移归操作者 / db-tools 后续）；④ 安全响应头逐项自定义、TLS 版本与加密套件、OCSP 装订——不做（OUT-13）；⑤ 存量导入站点的删除、面板创建站点的移出管理、删除的异步任务化、网站根目录不经回收站的直接彻底删除——不做（OUT-15；来源决定唯一动作；根目录只经 file-manager TrashIntake 移入回收站）；⑥ PHP 安装/pool 创建——OUT-7（仅对接已有 pool，只读实况）；⑦ 认证/鉴权/审计本体——复用 account-auth 中间件与 AuditService.Record（仅声明依赖）；⑧ 站点页面外壳与导航——归 panel-core。（~~DNS-01 通配符证书、HSTS/安全头面板——二期~~：DNS-01 自 v2.0 已做〔D-20，路由 /sites/dns-credential/*，迁移 009〕；HSTS/安全头自 v3.0 纳入〔D-27〕；~~站点删除——OUT-6~~：自 v3.0 纳入〔D-25〕） |
| 与存储的关系 | SQLite 单文件（与 account-auth 同库）；certificate 单表（5.3，本模块唯一持久化聚合对象）+ dns_credential（v2.0）+ **site_exclusion 移出管理登记表（v3.0，迁移 023；仅登记「不管理」的例外，无状态机）**；site 为配置文件实时投影不落库（D2 判定零站点台账不变；站点来源/加载标记/安全响应头状态均读时推导） |

### 1.3 设计决策

| # | 决策 | 理由 |
|---|------|------|
| D-01 | **实时扫描投影**：site/list、site/detail 每次请求即时扫描解析配置目录，无缓存层、无陈旧回退，响应带 generatedAt；扫描触发时机=请求时实时（无后台常驻扫描、无文件监听） | file-manager I-06「投影真实性/无缓存」同口径（file-manager D-03）；配置文件是唯一事实源，面板外修改自动反映（PRD N2）；单机站点数十量级、单文件 KB 级，实时扫描成本可接受。**关闭 prd-site-mgmt.md 待对齐-2 的触发时机部分**（列表刷新=按需拉取，呈现节奏 D4 定） |
| D-02 | **站点标识 siteId=`{来源文件绝对路径}#{server 块序号}`**（序号 0 起，按文件内出现顺序；如 `/etc/nginx/sites-enabled/app.conf#0`）：跨扫描稳定寻址、写回落点与证书部署引用的键基础；外部重排文件导致标识变化的边界由投影真实性兜底（列表如实反映实况，PRD N2 已声明） | 确定性可推导（无需持久化身份映射，零站点台账自洽）；同文件多 server 块用序号区分。**关闭 prd-site-mgmt.md 待对齐-1** |
| D-03 | **多配置目录消重与新建落点**：同一 server 块多目录并存时按优先级 sites-enabled > conf.d > vhost.d 登记唯一写回落点（原文件）；重复定义在 list 响应 duplicates[] 如实呈现（不静默丢弃）；**新建站点文件落点（v3.0 修订）**：先经 D-22 配置加载目录识别在「被 nginx 加载且可写」的目录中择定，多个可用时沿本优先级（sites-enabled > conf.d > vhost.d）取首个——既有择一结果不回退；识别结论为「部分/未知」时退回 v2.8 行为（首个存在的可写目录）并随 coverage.fallback=true 呈现；已确认无可用目录时拒绝 SITE_020；文件名 `dougong-{主域名规范化}.conf`，首行写入面板标记（D-24） | ⚠️A13 消重口径的落法（Debian 惯例 sites-enabled 为启用态权威）；接管不破坏=不删不改存量重复定义，只消重写回落点。**关闭 prd-site-mgmt.md 待对齐-2 的重复定义呈现部分** |
| D-04 | **安全写入管线 WritePipeline 为全部配置写接口的强制前置**（site/update、proxy/update、source-save、create、enable、disable、cert/deploy、cert/undeploy、cert/delete 的引用解除）：备份（conf.backup/时间戳/）→ 修改 → `nginx -t` → 失败自动恢复写前备份并报错 diff（SITE_003，data.errors[]+data.diff）；快照每来源文件保留最近 20 份（CONF_BACKUP_KEEP，写入流程尾部清理最旧；**v3.0 回填：prd 待对齐-10 定稿——sitemgmt/pipeline.go pruneBackups 已实现，PRD OUT-10 同步定稿**） | R-06 四步 + R-16 隔离写回的唯一放行口径（无管线旁路，I-11）；「改不坏」机制承诺。**关闭 prd-site-mgmt.md 待对齐-10** |
| D-05 | **`nginx -t` 通过但 reload 失败=保留配置+报错**（SITE_004，data.output），不自动回滚 | reload 失败多为环境性原因（端口占用/权限/二进制异常），配置本身已通过语法校验；自动回滚会放大不确定性且与 R-06「校验失败回滚」语义冲突（校验失败=配置问题必须回滚，reload 失败=环境问题保留+如实呈现）。**关闭 prd-site-mgmt.md 待对齐-8** |
| D-06 | **源码编辑乐观锁**：site/source 响应带 baseMtime（来源文件 mtime），source-save 请求必须回传 baseMtime，服务端与当前文件 mtime 比对——不一致返回 SITE_010（data.currentMtime），操作者重新加载后编辑；基线一致时保存为最后写者胜 | 打开→保存窗口内面板外修改（shell/file-manager 通道）的冲突保护（PRD N2/待对齐-6）；结构化编辑（site/update/proxy/update）为字段级语义写回（重新序列化），无窗口漂移问题不需此锁。**关闭 prd-site-mgmt.md 待对齐-6 的接口部分**（交互呈现 D4 定） |
| D-07 | **日志尾部读取**：GET /sites/log/tail 参数 lines 默认 100、上限 1000（LOG_TAIL_MAX 编译期常量）；只读当前主日志文件（轮转归档不跟踪）；路径解析链=server 块 access_log/error_log 指令 → nginx 默认路径回退（⚠️A15）→ 仍缺失返回 SITE_011（如实提示，不虚构内容） | PRD FR-18/待对齐-7；日志尾部为排障入口非全文检索（PRD T4）。**关闭 prd-site-mgmt.md 待对齐-7** |
| D-08 | **证书状态读时惰性推算**：valid/expiring_soon/expired 由 not_after 与当前时间即时推算（CERT_EXPIRING_DAYS=30 编译期常量，ADR-024 阈值固定不可配）；pending/renew_failed 为落库态；**imported 证书元数据（issuer/not_before/not_after）读时重读源站证书文件刷新**（不落库过期值，防面板外替换漂移）；acme 证书元数据在签发/续期成功时落库更新 | account-auth D-03「计算态」同构先例（session 过期惰性判定）；证书数量少读时解析成本可忽略。**关闭 prd-site-mgmt.md 待对齐-3** |
| D-09 | **ACME 经 lego ACL**：ACME 协议交互（account/challenge/order）止步于 AcmeGateway（lego 封装，idea.md §5.3 选型），证书产物翻译为 certificate 对象字段；账户密钥存储=面板数据目录独立文件（`acme-account.key`，权限 0600，不入 SQLite、不经任何接口下发）；CA 目录 URL 为配置文件键 `acme.directory_url`（默认 Let's Encrypt 生产，可指向 staging，重启生效——account-auth D-10 配置文件先例）；**自动续期=每日调度对 expiring_soon 证书单次尝试**，失败转 renew_failed 等待手动重试（不自动无限重试）；签发/续期为同步阻塞调用（ACME_TIMEOUT=120s 上限，超时转 renew_failed） | R-09 除外条款的唯一外呼路径，防腐层防外部模型渗透（PRD 第九部分，本项目首个外部系统 ACL）；核心域不被外部概念污染。**关闭 prd-site-mgmt.md 待对齐-4** |
| D-10 | **同域名重复申请防重**（v2.1 接管语义修正）：cert/request 前置校验同域名集合（SAN 全集）已有 **acme 源** active（valid/expiring_soon——有「更新证书」续签通道，重复申请无意义）或 **pending**（防并发双击）证书 → CERT_003 拒绝（data.existingCertId 提示复用部署）；**imported 源 active 同集合放行——ACME 重新签发即接管续期入口**（用户实测死路反馈：导入证书不能续签、CERT_003 又拦签发、被引用删不掉；接管后两证共存，用户部署新证后退役旧导入）；renew_failed/expired 不阻塞重新申请（新证书行） | PRD FR-23/待对齐-5；防重复签发浪费 CA 速率配额。**关闭 prd-site-mgmt.md 待对齐-5** |
| D-11 | **部署引用关系实时推导、不落冗余列**：引用=扫描站点 ssl_cert 值与证书 storage_path（acme）/origin_path（imported）匹配；cert/delete 守卫与 cert/list 的 referencedSites 均按实时推导；部署时将站点原 ssl_cert 值快照入 certificate.deploy_prev_refs（JSON map siteId→原引用值），**cert/undeploy 恢复部署前原引用值**（接管不破坏：解除部署=回到面板接入前状态），多站点部署各自记录 | 引用关系从站点配置实况推导零漂移（D-01 同哲学）；恢复原值语义沿 PRD 待对齐-9 推导方向。**关闭 prd-site-mgmt.md 待对齐-9 的接口部分**（交互呈现 D4 定） |
| D-12 | **操作与审计事务边界**：配置文件写入类动作在文件系统侧（非 SQLite 事务域），完成后经 AuditService.Record 独立写入，失败重试一次、仍失败记面板运行日志兜底（file-manager D-09 同口径）；**例外**：certificate 表写（签发落库/续期更新/删除）与审计**同事务**（均在 SQLite，account-auth I-05 口径） | account-auth I-05「同事务」前提是变更落 SQLite；文件系统动作不可回滚，如实降级并显式声明 |
| D-13 | 混合模式（MIXED）声明：全部对象实际为自管（无外部数据同步源；ACME 为用户主动动作的外呼通道非数据源，R-09），不设 manage_mode 字段，权限管控按角色区分（ADR-018） | 分册 Step 2 默认混合模式；本模块无托管侧 |
| D-14 | **PHP-FPM pool 候选清单每次请求实时读取**（解析本机 php-fpm 配置的 pool 名与 socket），无缓存、不落库；不做 pool 管理（OUT-7） | 候选清单为下拉选项过程数据（P4，PRD 第九部分）；file-manager D-14 同口径。 |
| D-15 | **新建站点防重**：create 前置校验同「主域名+监听端口」的 server 块已存在（扫描实况）→ SITE_005 拒绝（data.existingSiteId；**v3.1**：data 增 `unmanaged`——命中站点处于「已移出管理」时为 true，此时 existingSiteId 为 null，因其不在在管视图、不可寻址）；nginx 未检出/不可用时全部接口前置拒绝 SITE_012（空态引导，PRD FR-04 本域推导） | 防同端口冲突导致 nginx -t 失败循环；nginx 未检出时无任何可操作对象（R-15 发现哲学的自然边界） |
| D-16 | **站点启停实现=来源文件内该 server 块整体注释/还原**（WritePipeline 原子替换，序列化保真由 round-trip 样本集约束）：enabled 状态即「server 块是否生效」的配置侧投影，无独立状态存储；停用保留全部配置与证书引用（停用≠删除；**站点删除自 v3.0 纳入，见 D-25，仅面板创建站点可用**） | kb 状态机「enabled ⇄ disabled 经 R-06→reload」的落法；不引入 include 治理（PRD OUT-9 接管不改造） |
| D-17 | **站点列表聚合投影**（v1.2，⚠️A18）：site/list 的 items 为**聚合条目**——聚合键=sourceFile 相同且 serverNames 全集相同（排序比较）；条目字段=组内合并投影（listen 合并去重、enabled=任一块生效、证书状态=组内最优〔优先 443/ssl 块，valid>expiring_soon>renew_failed>expired>无〕、root=首个非空、proxy=组内首个反代段），并携带 blocks[] 子清单（每块 siteId/listen/enabled/certRef 级明细）；**全部写接口与 detail 仍单 siteId 寻址不变**（仅展示层聚合，数据模型零变化）；组级启停=前端对 blocks 顺序逐块调用（块数个位数，无需批量接口）；跨文件或域名集不同不聚合 | v0.1.2 用户反馈第 1 项：同源文件同域名 80/443 两行合并为一行（监听列 80/443）；单块寻址语义保留防止编辑/启停歧义 |
| D-18 | **证书手动更新双通道**（v1.2，C-09-03）：①`cert/renew`（acme 来源手动立即续期）——状态守卫 valid/expiring_soon/renew_failed（pending 在途/expired 过期拒绝 CERT_002），进入 4.1.3 同一续期通道同步终态（ACME_TIMEOUT）；**失败状态迁移分流**：当前 valid → 保持 valid + last_error 落库（旧证书仍在用，renew_failed 语义=应续而未续的风险态，不误标）；当前 expiring_soon/renew_failed → 转 renew_failed。②`cert/replace`（imported 来源文件替换）——certPem 服务端 x509 解析校验（CERT_008）；写前备份原文件至面板数据目录 cert-backup/{certId}/（保留 5 份，CERT_BACKUP_KEEP）→ 原子写回 origin_path → **自动 reload 生效**（nginx 证书更换需 reload；ssl_cert 路径未变无需改配置）；替换后元数据读时刷新（D-08 通道）；私钥不在替换范围（续期同 key 场景，换 key 归 shell/file-manager 通道，如实声明）；acme 来源调用 replace 拒绝 CERT_002（data.reason=source） | v0.1.2 用户反馈第 2 项；域名集合差异不硬阻断（证书可能扩域名，响应返回新 domains/notAfter 供前端呈现差异） |
| D-19 | **HTTP-01 挑战落点策略**（v1.2 ⚠️A19 显性化；v2.2 多块注入；**v2.3 跨文件+默认兜底**）：cert/request（http_01）验证文件放置三级策略——①目标域名 80 端口 server 块存在且有 root → 直写 `{root}/.well-known/acme-challenge/{token}`（签发后删除）；②既有配置已含 acme-challenge location（alias/proxy 指向）→ 复用其指向目录写文件（v2.2 起复用判定扩至**全扫描相关块**）；③兜底 → 经 WritePipeline 向**全扫描跨文件的全部相关 server 块**（server_name 与申请域名精确/泛域名匹配，含 80 与 443 块；**v2.3：匹配块中无 80 端口块时追加注入 80 默认兜底块**——default_server 优先、否则扫描序首个 80 块，即 LE 首跳 http 请求的实际落点，常见为全局 `server_name _` catch-all 重定向块）临时注入挑战 location（root 指向 **/var/www/dougong-acme/**——v2.4 迁出 0700 数据目录：nginx worker 须可读挑战文件，数据目录不可穿越否则 403；Debian/RHEL 标准 httpd 内容目录兼 SELinux httpd_sys_content_t，^~ 前缀），**并对注入块内 server 级 301/302 跳转（return 301/302、rewrite … permanent\|redirect）临时包裹为 `location / { 原跳转 }`**——nginx 的 server 级 return 先于 location 匹配执行，不包裹则挑战请求被整块重定向到无挑战入口的块（实机两次 404：v2.2 前=单文件单块；v2.3 前=跨文件/全局 catch-all 漏注入）；包裹后挑战路径走 ^~ location、其余路径保持原跳转语义；cleanup 逐文件逆序字节级复原（R-06 管线，panel-core 面板证书同族策略）。TLS-ALPN 无文件落点（443 TLS 握手内挑战）；**存量 HTTPS 在跑的域名优先建议 dns_01（D-20）**；**v3.0 候选限定（D-22）**：三级策略中凡需选择 server 块的步骤（②复用判定、③注入目标与 80 兜底块）与①的站点根目录直写，**仅当加载结论 Status=ok 时**把候选限定为被 nginx 实际加载的站点配置文件（D-22 IncludedFiles）；结论为 partial / unknown 时不限定、沿 v2.8 既有择一规则（unknown 时 IncludedFiles 为空，若限定则全部签发被拒且失败原因失真）——与 api-panel-core.md D-P15 同口径；Status=ok 且目标域名相关 server 块全部未被加载 → 不注入、签发失败，data.reason=「相关站点配置文件所在目录未被 nginx 加载（{文件}），无法完成文件验证；请在网站管理页查看提示或改用 DNS-01」 | v0.1.2 用户反馈第 3 项；v2.2/v2.3 修正=2026-11-17 两次实机 HTTP-01 404 |
| D-20 | **DNS-01 DNS API 自动化**（v2.0，⚠️A20/Gate 1 改判）：①**dns_credential 聚合根**（新增，双聚合根之一）——凭据材料按 provider 形态校验（cloudflare=APIToken 单值 / aliyun=AccessKeyId+AccessKeySecret / dnspod=SecretId+SecretKey），AES-256-GCM 密文单列+独立密钥文件 dns-cred.key 0600（沿 database-mgmt CredentialVault 先例），明文永不回显（list 仅 id/name/provider/时间）、审计 detail 零凭据材料；轮换=删除重建（MVP 无 update）；admin 专属（readonly 全负空间——解释性决策：敏感配置最小暴露）。②**签发通道**：cert/request 扩展——challenge=dns_01 时 dnsCredentialId 必填；域名来源 siteId 与 domains 二选一（domains 支持泛域名 `*.domain` 形态校验，适用无站点/泛域名场景）；AcmeGateway 经 lego DNS provider 自动 TXT 添加→ACME 验证→签发→TXT 清理（清理失败不阻断签发、运行日志警示）；证书行落 dns_credential_id 引用。③**续期**：4.1.3 对 dns_01 证书复用凭证自动续期；凭证已删=失败转 renew_failed（last_error=「DNS 凭证已删除」）。④R-09 例外语义与 ACME CA 同判（用户主动/续期调度）；服务商初始清单 Cloudflare/阿里云 DNS/腾讯云 DNSPod（lego v4 官方内置 provider，适配器注册表可扩展） | Gate 1 用户改判（2026-11-16，反馈第 3 项 P2）；手动 TXT OUT（每次续期需人工介入，与自动续期承诺互斥） |
| D-21 | **ConfigWritePipeline 泛化 OHS**（v2.8，db-tools 集成联动）：本模块 R-06 四步安全写入管线（pipeline.go:21 applyPipeline 先例：备份→写入→nginx -t→失败回滚）向 db-tools 开放泛化进程内 OHS `ConfigWritePipeline { Apply(ctx, file, newContent string, allowNew bool) error; Remove(ctx, file string) error }`——db-tools 工具路径 location 注入/撤除（面板域 server 块持久注入，api-db-tools.md D-03）经此通道，**注入内容由 db-tools 组合（工具 location 模板），本模块仅提供管线语义不承载工具业务**；nginxx 适配层（ExtractServers/ServerBlock.Proxy() 落点识别）与 PhpFpmGateway（ListPools）共享复用（进程内适配器非模块调用）；本模块 HTTP 接口/DDL/错误码零变更 | db-tools D3 消费契约（api-db-tools.md v1.0 D-03/4.1.5，同轮提供方登记沿 v1.1 panel-core 先例）；管线泛化不改变 R-06 四步语义 |
| D-22 | **配置加载目录识别**（v3.0，D0 A1，⚠️A21）：新增 nginxx 适配层能力 `IncludeDetector`——从主配置 `{conf_root}/nginx.conf` 出发逐层展开 include 关系（nginxx 词法解析，include 指令按「所在文件 + 上下文块名链 + 模式」记边；**相对路径按「所在 include 文件的目录」解析——代码对齐订正（2026-12-01，A-SM21）：原文「按主配置所在目录解析」与 nginx 实际语义不符〔nginx 相对 include 的基准=所在文件的目录；include 写在 nginx.conf http 段内时二者同值，嵌套 include 时以 nginx 语义为准〕；**上下文链随 include 展开继承——被 http{} 上下文内 include 的文件，其顶层视为 http 上下文（Debian 惯例 conf.d/\*.conf 顶层 include sites-enabled/\* 必须识别为「http 段内可放新文件」，A-SM20）**；无通配符 Stat 精确文件、含通配符 Glob；递归深度 ≤16、文件数 ≤512、**include 边数软上限 2048（A-SM26，防重复 include 无限记账，超限按 partial）**、单文件 ≤1MiB、visited 去重防环），产出 `IncludeReport{Status: ok\|partial\|unknown, Edges[], IncludedFiles{}}`。**结论**：目录 loaded=∃ 边目录部分等于该目录；目录 acceptsNew=∃ 边满足「目录部分等于该目录 ∧ 基名含通配符 ∧ 基名能匹配 `dougong-probe.conf` ∧ include 的直接上下文为 http 段」（server 块只有写在 http 段内才被 nginx 接受）；站点配置文件 loaded=文件 ∈ IncludedFiles；otherLoadedDirs=IncludedFiles 中不在惯例目录内、扩展名 .conf 且含顶层 server 块的文件所在目录。**写入目录选择** `ManagedWriteDir`：Status=ok → 候选=acceptsNew∧exists∧writable 的惯例目录按既有优先级取首个，为空 → SITE_020；Status∈{partial,unknown} → 同式取候选，为空 → 回退 FirstWritableDir（v2.8 行为）并置 fallback=true。**保守行为**：主配置不存在/不可读 → unknown（不标记任何站点为未加载，item.loaded=null）；部分 include 目标不可读 → partial（按已解析部分给结论）；检测不依赖 nginx 二进制（二进制不可用时检测照常，写操作仍 SITE_012）；纯文件解析、文件系统经 `ConfFS` 接口注入（生产=OS，测试=内存假 FS，无 nginx 实机可测）；随 site/list 每次请求实时计算、不缓存；不修改主配置 | 实机事故：操作者 nginx.conf 只 include conf.d/*.conf，面板按固定优先级把站点与工具落地块写进 sites-enabled，nginx 从未加载。D0 验收：定制 nginx.conf 时写入的配置无需手工改 include 即可生效；站点管理页可见检测结论；既有择一结果不回退。**三方共用**：本模块建站 / db-tools 落地块目录选择 / panel-core 挑战注入候选均消费同一结论源（**批2 已登记消费**：api-db-tools.md——landingConfPath 改调 ManagedWriteDir、结论 ok 且无候选映射 DBT_012；api-panel-core.md——挑战注入候选限定已加载文件） |
| D-23 | **非站点配置文件排除**（v3.0，D0 A2，⚠️A23）：`NON_SITE_CONF_NAMES={dougong-tools.conf}`（面板自有配置块名单，site-mgmt consts 单点定义；db-tools 依赖 site-mgmt，无反向 import；**批2 已登记**：db-tools 侧用测试锁定该名单包含 ToolLandingConfName〔api-db-tools.md〕，且其 landingConfPath 已改为经 ManagedWriteDir 选择目录）。名单内文件在扫描投影层整体排除：不提取 server 块、不进 site/list 与 site/detail、不参与 importExistingCerts 与 CertReferencedResolver（cert/list 的 referencedSites / cert/delete 守卫同源）；nginxx.ScanConfDirs 与 db-tools 自身的落地块寻址（landingConfPath / findAutoLanding）不受影响（仍可读到该文件）。**存量影子行处理**：修复后 `…dougong-tools.conf#0` 不再参与引用推导，历史误导入的 imported 行 referencedSites 变为空，操作者可直接在证书页删除（imported 删除语义不变=仅删行，不动任何文件）；面板不自动删除这些行（证书表行只经显式操作变更）。附带效果：落地块不再作为「站点」出现在列表，避免被当站点编辑/停用（停用会使整块被注释，db-tools 的 isLandingBlock 判定随之失败） | 实机事故：落地块的证书是面板证书的物化副本（landing-cert.pem），被存量证书识别导入为「存量导入」行，证书列表出现引用站点为 `…dougong-tools.conf#0` 的影子行。D0 验收：影子行不再出现、已产生的影子行不再复发（可删） |
| D-24 | **站点来源判定与面板标记**（v3.0，D0 B1，⚠️A22）：读时推导、零存储。`SiteOriginResolver` 判定顺序——①文件内存在面板标记行（去首尾空白后以 `# dougong: site` 开头、其后为行尾或空格的顶层注释行；整块被注释的停用态同样成立）→ origin=panel、legacy=false、siteType=标记内 `type=` 值（缺省或非法 → null）；②否则文件名以 `dougong-` 开头且 ∉ NON_SITE_CONF_NAMES → origin=panel、legacy=true（旧版建站）、siteType=null；③否则 → origin=existing、legacy=false、siteType=null。新建站点模板首两行固定为 `# dougong: site type=<模板>` + **一个空行**——nginxx 停用块识别按「连续注释行」分组剥离判定，标记行若与被注释的 server 块相邻会被并入同一注释组导致停用块无法识别；实现须同步加固：注释分组遇到面板标记行（`# dougong:` 前缀）即断组（防御操作者手工删掉空行）。建站联动产物（app-mgmt 站点暴露联动 / docker-mgmt 应用建站，均经 sitesvc.CreateSite 生成）走同一模板，自动带面板标记、归面板创建——批3 已在 app-mgmt 文档登记「建站联动产物带面板创建标记、可在站点页删除」，本模块零额外改动。来源决定可用动作：panel → site/delete；existing → site/unmanage（错配 → SITE_016） | 不建站点登记表（D0 默认：以配置文件内的标记实现）。本版本之前的面板建站不带标记，如实归类：按面板建站命名规则（D-03 `dougong-{域名}.conf`）归为面板创建并标注「旧版建站」——可删除；局限：存量文件若恰好按该规则命名会被误归为面板创建，由强确认（输入主域名）与删除前配置快照兜底；不依赖审计日志（审计保留期 90 天，ADR-020，不可作长期依据） |
| D-25 | **站点删除管线**（v3.0，D0 B1，⚠️A23；**2026-11-30 用户裁决修订**：网站根目录由「直接删除」改为「移入文件管理的回收站」）：`removePipeline(file)`=WritePipeline 的删除形态（R-06 四步不变）——①写前快照 CopyFile 至 conf.backup/{基名}/{unixnano}.conf（失败 → SITE_013，配置未动）→ ②RemoveFile → ③TestConfig（通道不可用 → 恢复快照 + SITE_012；ok=false → 恢复快照 + SITE_003，data.diff=被删内容的全量 `-` 行）→ ④成功后 pruneBackups（保留 20 份）并清除该文件备份桶内的 `.origin-absent` 标记。**DeleteSite 编排（次序定稿）**：(0) 校验链 requireNginx → I-08 寻址 → 聚合组 → 来源守卫（origin≠panel → SITE_016）→ 文件独占守卫（SITE_017）→ [trashRoot=true] 根目录处理预检（本模块业务守卫 + `TrashIntake.CheckTrashable`，不通过 → SITE_018，整体不执行）→ (1) removePipeline → (2) 清除 certificate.deploy_prev_refs 中属于本站点各块 siteId 的键（证书与证书文件保留；失败记 warnings）→ (3) reload（失败 → **跳过根目录处理**，返回 SITE_004 + data 含删除结果与 rootTrashed=false）→ (4) [trashRoot=true 且 reload 成功] `TrashIntake.TrashDirectory`（DirPath=站点 root；Source=`site_mgmt`；SourceRef=站点主域名 ≤255；Actor=发起删除的管理员）→ 成功 rootTrashed=true；失败 → 站点删除成立、warnings += root_trash_failed（目录留在原位，file-manager 保证零变更）→ (5) 审计 site_deleted（配置删除事实成立即记，detail 含 reload / 根目录处理结果 / trashId）→ (6) 响应。**次序理由**：根目录必须在 nginx 不再向该站点转发之后才移走——先移走根目录而配置删除或重载失败，会使仍在运行的站点立即丢失文件；故「删配置 → 重载 → 移入回收站」，重载失败时不冒然移走（nginx 可能仍在服务该站点，留待操作者手动重载后到文件管理处理）。**根目录处理的职责划分**（TrashIntake 契约：调用方负责权限校验与路径范围的业务判断，提供方负责结构性校验）：本模块业务守卫（预检与执行同口径）——路径只取自站点配置 root 指令；聚合组内各块 root 去重后唯一（multiple_roots）；未被其他站点的 root 引用（以全量扫描为准，含已移出管理的站点）——相同、位于其内或包含它均视为共用（shared_root，避免把公共父目录当站点根移走）；不是面板自身目录（PANEL_OWNED_DIRS：nginx 配置根 / 面板数据目录 / 证书验证目录 / 数据库工具程序目录）本身或其上级/下级（protected，cause=site_mgmt）；站点无 root → no_root。结构性校验由 file-manager 负责（绝对路径 / 存在 / 是目录且自身非符号链接 / 非系统关键目录·面板数据目录·回收站目录 / 非挂载点 / 与回收站同一文件系统——不在同一磁盘则拒绝、不复制）。**错误映射**（上游 → SITE_018 data{reason, cause, message}）：FILE_001→invalid_path；FILE_003→not_exists（预检：禁用勾选项；执行：跳过并告警 root_not_exists，不报错）；FILE_012→not_directory；FILE_016 symlink/mount_point/cross_device/protected→同名 reason（cause=FILE_016）；FILE_013 仅执行期出现→不映射为错误码，入 warnings.root_trash_failed（cause=FILE_013，message 带 data.reason）。message 为面向用户的自然语言（如 cross_device=「网站目录与回收站不在同一块磁盘上，无法移入回收站」）。强确认的输入解锁为前端契约（沿先例，服务端不接收确认词）；服务端守卫=来源 + 文件独占 + 根目录处理预检三重校验，不信任预检 | 用户选定口径：面板创建的站点可删——删配置文件并重载、证书部署一并解除；网站根目录默认保留，可勾选一并**移入文件管理的回收站**（可在文件管理的回收站中还原；2026-11-30 用户裁决，与 ADR-021「文件删除进回收站」一致；不做直接删除）。强确认沿 app-mgmt D-07 先例（两段警示 + 输入应用名解锁）。存量导入站点只移出管理（D-26）。移入回收站失败不包装成整体失败、不静默：站点删除成立 + 响应告警 |
| D-26 | **移出管理登记**（v3.0，D0 B1，⚠️A23）：登记表 `site_exclusion(id, source_file, server_names, created_at)`，UNIQUE(source_file, server_names)；server_names=归一化域名集合键（小写、排序、`\x00` 连接，与 D-17 列表聚合键同构）——操作者改域名后视为新站点重新出现。**UnmanageSite**：寻址（**全量视图**——仅排除名单内非站点文件、不经 site_exclusion 过滤。**代码对齐订正（2026-12-01，A-SM19）**：下文「managedView 单一入口」与本动作「重复提交幂等成功」的字面冲突取「幂等语义为准、越过滤仅限该动作」——已登记站点若经 managedView 寻址将视同不存在，重复提交无法幂等成功；列表/详情/删除/预检/证书识别的寻址仍消费 managedView，被移出站点视同不存在 → SITE_002）→ 聚合组 → 来源守卫（origin≠existing → SITE_016）→ 证书守卫（统一判据，与 remove-preview 的 deployedCerts 同一函数：任一块 ssl_cert 命中 acme 证书 storage_path，**或**任一 acme 证书的 deploy_prev_refs 含本站点块的键 → SITE_019 data.certs[]，引导先 cert/undeploy——防移出后证书失去引用保护被误删）→ INSERT OR IGNORE（幂等）→ 清除该站点各块的 deploy_prev_refs 键 → 审计 site_unmanaged。不触达 nginx、不改文件、不 reload（nginx 不可用亦可执行）。**ManageSite**：DELETE WHERE id=?；影响 0 行 → 幂等成功 data.restored=false；审计 site_managed（仅实际删除时记）。**过滤视图单一入口**：scanSites 产出全量 Entries；managedView = Entries − 名单内非站点文件 − 命中 site_exclusion 的条目；ListSites / SiteDetail / resolveSite（I-08 寻址，命中的 siteId 视为不存在 → SITE_002）/ importExistingCerts / referencedSites 一律消费 managedView；findDuplicateSite（D-15 建站防重）消费全量（移出不会使重复建站可行）。已移出清单随 site/list 返回（unmanagedItems[]，两角色可看） | 移出管理必须跨重启记忆「不管理」——配置文件不可改（存量文件保持原样）、且不应依赖 nginx 可用，故以登记表承载（迁移 023，D0 预分配「仅当确需登记表」的正当使用）；零站点台账口径不变（本表只记例外，不是站点台账）。重新纳入入口为可逆性所需 |
| D-27 | **安全响应头**（v3.0，D0 C8，⚠️A24）：按 server 块（siteId）开关固定预设四项，预设 `SECURITY_HEADERS`（顺序固定、均带 `always`）——`add_header Strict-Transport-Security "max-age=31536000" always;` / `add_header X-Content-Type-Options "nosniff" always;` / `add_header X-Frame-Options "SAMEORIGIN" always;` / `add_header Referrer-Policy "strict-origin-when-cross-origin" always;`（编译期常量，不开放自定义）。**读**（零存储，读时推导）：enabled=块内存在 add_header 且首参 EqualFold `Strict-Transport-Security`（锚点头）；panelManaged=该指令参数归一后恰为预设。**写**：复用 editTarget（active/dormant 双形态，停用站点同样可开关）+ span 定点原语（首条原位/无则块体首部插入/整行移除，edit.go setDirectives 同族）→ WritePipeline（R-06）→ reload；未编辑字节恒不变（I-09/I-10）。开启=enabled 前置：块内任一 listen 声明含 `ssl` 词元或存在 ssl_certificate 指令，否则 SITE_015；对四项中「块内无同名」的项各插入预设，已有同名项不动（kept，不覆盖操作者原值）；重复开启只补齐缺失项。关闭=仅移除「同名且取值==预设」的项，取值不同者保留（kept）；零插入且零移除 → 不经管线、不 reload、不记审计。`add_header` 不在 nginxx 建模指令清单，在 detail 的 rawBlocks 原样呈现（现状不变）；源码保存为原样落盘，状态读时重推 → 与源码编辑天然一致。nginx 继承规则（location 内自声明 add_header 则该 location 响应不继承 server 级响应头）由界面固定提示，不代为改写 location | D0 口径：按站点开关、一组预设、默认关、仅对启用 HTTPS 的站点有意义；HSTS 不带 includeSubDomains/preload（影响子域且预加载近乎不可逆，固定预设不冒进） |

### 1.4 领域对象总览

| 聚合根 | 域内对象/值对象 | 子流程 | 关联领域对象 |
|--------|---------------|--------|-------------|
| certificate（主数据类子形态：数据生命周期状态机，非流程流转） | site（实体，配置文件实时投影不落库；v3.0 投影字段增 origin / legacy / siteType / loaded / securityHeaders——均读时推导）、反代上游 upstream（值对象，site 内嵌）、Raw 未识别指令块（值对象，site 内嵌）、写回落点映射（值对象，随 site 派生） | 自动续期任务（每日调度，4.1.3） | 无（ACME CA / DNS 服务商 API 为外部系统经 ACL 对接非业务域聚合引用；证书⇄站点为域内引用实时推导，D-11；证书⇄DNS 凭证为**域内跨聚合引用**，第 2 章） |
| dns_credential（主数据类，v2.0 新增：无状态机，存在即有效） | DNS 凭据材料（值对象，密文列整体加密，provider 三形态） | 无 | 无（DNS 服务商 API 经 ACL；被 certificate 域内引用——第 2 章不变量） |
| —（无聚合根守门的登记表，v3.0 新增） | site_exclusion（移出管理例外登记：值记录集合，无状态机，迁移 023；D-26）——零站点台账口径不变，本表只记「不管理」的例外 | 无 | 无 |

无领域事件与 MQ（单机单体 R-09；审计为进程内 OHS 出站调用，D-12）。

**功能类型判定**（分册 Step 1）：聚合根 certificate 存在、由本模块管理且有写操作（签发/部署/解除/续期/删除）、状态为**数据生命周期**（cert_status 六状态机 ADR-024，非流程流转、无审批）→ **主数据类子形态**；模块整体为「主数据型聚合根（certificate）+ 配置投影实体（site）+ 工具类运维动作集合」的混合形态——无 CRUD+options 对外服务（消费终模块，1.5）、无审批子流程（pending 为外部 CA 异步签发非审批）。据此裁剪：第 2 章 v2.0 起适用（新增 dns_credential 聚合根，存在跨聚合引用与删除守卫不变量，2.x）、4.1.2 按 cert_status 状态机填写、4.2 按领域对象组织（site 无面板侧状态机，enabled 为配置侧投影，service-mgmt/file-manager 同构处理）、第 5 章必填（有 DDL）。

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| account-auth | 遵奉者 + OHS 消费 | 全部接口位于 Cookie 会话后（R-02，AuthRequired）；站点列表/详情/证书清单/日志尾部两角色同等（D0 口径）、全部变更 admin 专属（ADR-018，RoleRequired + AUTH_008 边界拒绝）；写接口 CSRF（R-02，CsrfGuard）；审计写入 AuditService.Record（R-03，D-12 事务边界） |
| panel-core | 消费其 HTTP 骨架 | `/sites` 路由组挂载；入口面/外壳归 panel-core（R-10） |
| panel-core（面板证书 ACME，v1.1 增量） | **被依赖 + OHS 提供方** | 面板自身证书 ACME 签发/续期复用本模块 AcmeGateway（4.1.5 ACL，D-09）与 nginx 安全写回通道（WritePipeline/NginxGateway，4.2.5）：HTTP-01 挑战 location 的临时注入/撤除经 R-06 安全流程，不新增独立 80 端口监听；申请/续期编排与契约细节归 panel-core 设计文档（ADR-029；OHS 行见 5.1）。**v3.0（D-22，批2 已登记消费）**：挑战 location 注入的候选 server 块须经同一 IncludeDetector 结论限定为被 nginx 加载的站点配置文件；全部未加载 → 注入失败并在 reason 中说明（api-panel-core.md）。**v3.2（面板证书生命周期，F3/F4）**：+提供 PanelCertRecordReader OHS（4.1.5/5.1）——panel-core cert/deploy 经其只读读取证书行实况与证书 / 私钥材料（acme=托管文件、imported=源站文件，只读不改写，I-04 不变）；行不存在 → 本模块 CERT_001 语义（panel-core 侧复用登记，api-panel-core.md 3.4） |
| **panel-core（面板证书状态与指纹，v3.2 新增消费）** | **消费（后端进程内 OHS + 前端 HTTP 接口）** | ①**后端**：cert/list 逐行 `installedOnPanel` 比对消费其 PanelCertFingerprinter OHS（当前 panel_cert 证书 DER 的 SHA-256 指纹，接口定义在提供方、main 装配注入，api-panel-core.md v3.4 5.1；本模块对各行同法计算指纹〔acme=托管文件、imported=源站文件，读时解析，D-08 同源〕，文件不可读时如实 installedOnPanel=false）；单向依赖 site-mgmt → panel-core（与既有 panel-core → site-mgmt ACME 消费并存，两接口均经 main 装配注入，不构成包级循环）。②**前端证书页**：「面板访问证书」卡消费 GET /panel/cert/status（来源 / 覆盖域名 / 有效期 / 域名是否相符 / bindDomain）与 GET /panel/config/detail（https 组：当前模式 / 启动时模式 / 待重启）；行操作「安装到面板」调 POST /panel/cert/deploy、「从面板解除」调 POST /panel/cert/detach——**面板安装关系的解除不再走按站点寻址的 cert/undeploy**（CERT_006 在面板场景的误用订正，见 3.4/4.1.4）；页面只消费、不复制实现（D0 §4 跨模块约束） |
| **db-tools（数据库工具集成，v2.8 登记；v3.0 扩契约）** | **被依赖 + OHS 提供方** | **本模块提供 ConfigWritePipeline 泛化 OHS（D-21/5.1）：db-tools 工具路径 location 持久注入/撤除经 R-06 四步管线（面板域 server 块，api-db-tools.md D-03）；nginxx 落点识别（ExtractServers/Proxy()）与 PhpFpmGateway pool 实况共享复用；注入内容归 db-tools 组合，本模块不承载工具业务；单向依赖 db-tools→site-mgmt。v3.0（D-22，批2 已登记消费）：新增「写入目录选择」OHS（ManagedWriteDir）——db-tools 的 landingConfPath 改调本方法为自动落地块 dougong-tools.conf 选择目录（替换其对 nginxx.FirstWritableDir 的直接调用），结论 ok 且无候选时映射 DBT_012；加载结论可用于提示落地块所在目录未被加载 |
| **app-mgmt / docker-mgmt（建站联动，v1.1 起既有事实，v3.0 登记）** | **被依赖** | Python / Node 项目「站点暴露联动」（app-mgmt S-61-04）与「应用建站」（docker-mgmt S-62-05）经进程内直调 sitesvc.CreateSite 创建反向代理站点（R-06 落盘，错误语义透传）；两模块不持久化站点引用（「已建站」按 site/list 实况推导）。v3.0 起产物带面板标记、写入被加载目录，归为面板创建站点（可在本模块删除；删除后两模块「已建站」随之变为未建站，两模块零改动） |
| **file-manager（文件管理，v3.0 新增消费；2026-11-30 用户裁决）** | **消费其进程内 OHS** | 删除站点时可选把网站根目录移入回收站：经 main 装配注入的 `TrashIntake`（接口定义在提供方，api-file-manager.md v1.2 §4.3，D-18~D-20）——`CheckTrashable` 预检（remove-preview）+ `TrashDirectory` 执行（site/delete，reload 成功后）；本模块负责权限校验与「该目录确属该站点且允许处理」的业务判断，结构性校验、入站登记（trash_entry，source=site_mgmt）与入站审计归 file-manager；单向依赖 site-mgmt → file-manager |
| ACME CA（Let's Encrypt 等） | 外部系统，**ACL（防腐层）** | 本项目首个真实外部系统 ACL：ACME 协议交互经 AcmeGateway（lego 封装）翻译为 certificate 对象，外部概念不渗透领域模型；R-09 除外条款的唯一外呼路径（用户主动申请/既有证书续期调度）；D-09 账户密钥与 CA 配置 |
| nginx / php-fpm（本机系统组件） | 数据源与动作通道 | nginxx 适配器（ADR-010 自研核心资产）承载指令树解析/序列化与 `nginx -t`/reload 通道（NginxGateway，4.2.5）；php-fpm pool 实况读取（PhpFpmGateway，D-14）；本机资源非外部业务系统对接，无 ACL 必要 |
| 前端网站管理页 | 唯一消费方 | 仅经 28 个 HTTP 接口消费（5.1；v3.0 +5）；cron-backup 等后续模块如引用站点对象另行在对应模块 D2 定义（PRD T1a） |

> v2.0：本模块由单聚合根变为双聚合根（certificate + dns_credential，⚠️A20）——第 2 章启用如下；site/upstream/Raw 块/写回落点映射为无守门域内对象（domain-model.md 第一部分判定），证书⇄站点域内引用关系以不变量 I-05（部署引用一致性）与实时推导（D-11）表达，对象级约束列于 4.1/4.2/4.3。
>
> v3.0：新增登记表 site_exclusion（无聚合根守门，D-26）与读时推导的投影属性（站点来源 / 加载标记 / 安全响应头状态）；两者均不引入新聚合根、不改变第 2 章跨聚合根设计。聚合文档 domain-model.md v1.30 已登记（site 投影字段与 site_exclusion）。

## 2. 跨聚合根设计（v2.0 新增）

### 2.1 聚合根关系图

```
certificate (证书聚合)                dns_credential (凭证聚合)
    │ dns_credential_id（dns_01 证书）──同域聚合引用──▶ │
    │  续期时按引用解密取凭据（仅 dns_01 来源行非空）
```

### 2.2 跨聚合根不变量

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-C01 | 引用完整性：certificate.dns_credential_id 仅 dns_01 证书可非空；指向的凭证被删除后**引用悬空不级联清理**（证书行保留，续期时如实失败） | 删除编排：dns-credential/delete 返回 data.referencedCerts 警示（不硬阻断，D-20）；续期侧 last_error=「DNS 凭证已删除」 |
| I-C02 | 凭据使用单向：dns_credential 不感知引用它的证书集合（反向引用实时推导，cert/list 与凭证 delete 守卫共用 CertReferencedResolver 同族推导） | 读取侧推导 |

### 2.3 跨聚合根编排

签发（cert/request dns_01）：certificate 创建（pending）→ 读 dns_credential 解密（仅内存态）→ AcmeGateway DNS 签发 → 终态回写 certificate（含引用落库）。无事件/MQ（单机进程内直调）。

## 3. 应用/基础设施层设计

### 3.1 接口规范

| 项 | 规范 |
|----|------|
| 路径格式 | `/sites/{resource}/{action}` 三段式；资源单数（site/proxy/log/nginx/cert/php-pools/dns-credential）；读=GET、写=POST |
| HTTP 方法 | 读=GET，写=POST（面板内部契约，account-auth D-07 同一约定） |
| 响应格式 | `{"code": 0, "message": "ok", "data": {...}}`；code=0 成功，非 0 见 3.4 错误码（与 account-auth/file-manager 同一契约） |
| 时间格式 | ISO-8601 UTC（公共约定） |
| 认证 | 复用 account-auth：HttpOnly Cookie `dg_session`（AuthRequired） |
| CSRF | 全部 POST 动作须带 `X-CSRF-Token` 头（R-02，CsrfGuard）；GET 豁免 |
| 中间件链 | AuthRequired → CsrfGuard（POST）→ RoleRequired（按接口，3.3 矩阵）；安全写入管线（WritePipeline）与 nginx 可用性预检为服务层编排（4.2），非中间件 |
| 用户类型标注 | 查看接口（site/list、site/detail、cert/list、log/tail）：admin+readonly（D0 口径 + ADR-018 全可看；v3.0：list 响应新增的站点来源/加载标记/加载结论/已移出清单与 detail 新增的安全响应头状态同为两角色可看）；编辑前置读取（site/source）、建站候选（php-pools/list）、移除预检（site/remove-preview，v3.0）：admin（readonly 无界面入口 + 越界 AUTH_008 全局边界拒绝） |

### 3.2 依赖与约束

| 依赖 | 类型 | 约束 |
|------|------|------|
| account-auth 中间件 | 框架 | AuthRequired/CsrfGuard/RoleRequired 注册顺序见 3.1；不得自建会话解析与角色判定 |
| account-auth AuditService.Record | OHS | 操作审计经其写入（R-03）；文件系统侧动作失败重试一次后日志兜底（D-12），不得自建审计表 |
| nginxx 适配器 + nginx 二进制 | 数据源与动作通道 | 指令树解析/序列化（R-07 round-trip，样本集 ≥ 20 验收）、`nginx -t` 校验与 reload 执行；全部配置写入（含 v3.0 站点删除的删除形态）经 WritePipeline（D-04，无旁路）；通道错误归一 SITE_003/SITE_004/SITE_012 语义。**v3.0**：IncludeDetector（D-22）为 nginxx 纯文件解析能力——文件系统经 ConfFS 接口注入、不调用 nginx 二进制；停用块注释分组须对面板标记行断组（D-24） |
| lego ACME 客户端（ACL） | 外部系统通道 | 仅 AcmeGateway 可触网（R-09 唯一例外）；账户密钥文件权限 0600（D-09）；超时 ACME_TIMEOUT=120s |
| SQLite | 存储 | certificate 单表（5.3）+ dns_credential（v2.0）+ site_exclusion（v3.0，迁移 023）；单连接写串行；certificate 表写与审计同事务（D-12 例外）；site_exclusion 写为单语句（移出=INSERT OR IGNORE，重新纳入=DELETE），不与 nginx 操作同事务 |
| file-manager TrashIntake（进程内 OHS，消费） | 动作通道 | 仅 site/delete 且 trashRoot=true 时调用：预检阶段 `CheckTrashable`（remove-preview 亦调用，只读），reload 成功后 `TrashDirectory`；DirPath 取自站点配置的 root 指令而非请求参数，Source=site_mgmt、SourceRef=站点主域名（≤255）、Actor=发起删除的管理员；本模块不直接删除网站根目录（不出现 os.RemoveAll，I-18）；失败语义按 D-25（移入失败=站点删除成立 + 告警） |
| panel-core | 框架 | 路由组挂载 `/sites`；不得越界承载业务逻辑 |

### 3.3 权限模型

角色：admin / readonly（panel_role 固定枚举）；本模块无访客可达面（全部位于登录会话后）。

**接口权限矩阵**：

| 接口 | admin | readonly | CSRF |
|------|-------|----------|------|
| GET /sites/site/list | ✓ | ✓（D0 口径 + ADR-018 全可看） | —（GET） |
| GET /sites/site/detail | ✓ | ✓（同上） | —（GET） |
| POST /sites/site/create | ✓ | ✗（ADR-018 禁变更） | ✓ |
| POST /sites/site/update | ✓ | ✗（同上） | ✓ |
| POST /sites/proxy/update | ✓ | ✗（同上） | ✓ |
| GET /sites/site/source | ✓ | ✗（编辑前置读取，ADR-018 禁变更，file-manager content 同口径） | —（GET 只读） |
| POST /sites/site/source-save | ✓ | ✗（ADR-018 禁变更） | ✓ |
| POST /sites/site/enable / disable | ✓ | ✗（同上） | ✓ |
| GET /sites/site/remove-preview | ✓ | ✗（删除/移出管理前置读取，随写接口 admin，v3.0 D-24/D-25） | —（GET） |
| POST /sites/site/delete | ✓ | ✗（ADR-018 禁变更；v3.0 D-25） | ✓ |
| POST /sites/site/unmanage | ✓ | ✗（同上；v3.0 D-26） | ✓ |
| POST /sites/site/manage | ✓ | ✗（同上；v3.0 D-26） | ✓ |
| POST /sites/site/security-headers | ✓ | ✗（同上；v3.0 D-27） | ✓ |
| GET /sites/log/tail | ✓ | ✓（D0 口径：readonly 查看日志尾部） | —（GET） |
| POST /sites/nginx/reload | ✓ | ✗（ADR-018 禁变更） | ✓ |
| GET /sites/php-pools/list | ✓ | ✗（建站候选数据源，随写接口 admin，D-14） | —（GET） |
| GET /sites/cert/list | ✓ | ✓（ADR-018 全可看） | —（GET） |
| POST /sites/cert/request | ✓ | ✗（ADR-018 禁变更） | ✓ |
| POST /sites/cert/deploy / undeploy | ✓ | ✗（同上） | ✓ |
| POST /sites/cert/retry-renewal | ✓ | ✗（同上） | ✓ |
| POST /sites/cert/renew | ✓ | ✗（同上） | ✓ |
| POST /sites/cert/replace | ✓ | ✗（同上） | ✓ |
| GET /sites/dns-credential/list | ✓ | ✗（敏感配置最小暴露，D-20 解释性决策） | —（GET） |
| POST /sites/dns-credential/create | ✓ | ✗（同上） | ✓ |
| POST /sites/dns-credential/delete | ✓ | ✗（同上） | ✓ |
| POST /sites/cert/delete | ✓ | ✗（同上） | ✓ |

数据权限规则：无行级隔离——站点列表/详情/证书清单/日志尾部两角色可见集完全一致（含 Raw 块与来源文件路径呈现；v3.0 增：站点来源与旧版建站标注、加载标记、配置加载目录检测结论、已移出站点清单、安全响应头状态同为两角色可见）；角色差异仅体现在写接口与编辑前置读取（含移除预检）。readonly 越界由全局中间件 RoleRequired 拦截返回 AUTH_008（附边界原因），接口层不自建权限分支。

### 3.4 公共规范

**错误码**（SITE_/CERT_ 前缀为本模块新增 **30 个**：SITE_001~020 + CERT_001~010——v1.0 21 个、v1.2 +CERT_008、v2.0 +CERT_009/010、**v3.0 +SITE_015~020**；鉴权/CSRF/越界复用 account-auth 码族；消息文案遵循 ER-04：说清原因与出路、无内部术语）：

| code | 标识 | HTTP 语义 | 说明 |
|------|------|----------|------|
| 0 | OK | 成功 | — |
| SITE_001 | INVALID_SITE_ID | 参数错误 | siteId 形态非法（须为 文件路径#序号）——非「文件路径#序号」结构拒绝（R-14） |
| SITE_002 | SITE_NOT_FOUND | 拒绝 | 站点不存在（扫描实况校验：文件已删/server 块已移除/序号越界，D-01） |
| SITE_003 | NGINX_TEST_FAILED | 操作失败 | nginx -t 校验失败，写回已自动回滚（R-06，配置回到写前原样）；data.errors[]（nginx 错误行）+ data.diff（本次写回内容与原文件的差异，供排障） |
| SITE_004 | RELOAD_FAILED | 操作失败 | reload 失败（配置已保留，请检查环境后手动重试）——reload 失败：**配置保留**（D-05，nginx -t 已通过）；data.output（nginx 输出），提示检查环境后手动重试 |
| SITE_005 | SITE_ALREADY_EXISTS | 参数冲突 | 同主域名与监听端口的站点已存在（D-15）；data.existingSiteId（命中站点在管时的 siteId；已移出管理时为 null）与 data.unmanaged（boolean，**v3.1 新增 field_added**：该域名+端口对应的站点是否处于「已移出管理」——为 true 时界面提示「这个站点之前被移出管理」并提供「查看已移出的站点」入口，不做自动重新纳入） |
| SITE_006 | INVALID_LISTEN | 参数错误 | 监听声明非法（端口须为 1~65535）——监听端口非法（非 1~65535 / 与地址组合形态非法，R-14） |
| SITE_007 | INVALID_DOMAIN | 参数错误 | 域名形态非法——server_name 形态非法（空/含空格/通配符越界，R-14） |
| SITE_008 | INVALID_UPSTREAM | 参数错误 | 反向代理上游地址非法（须为 http(s)://host[:port]）——非该形态拒绝（R-14） |
| SITE_009 | POOL_NOT_FOUND | 参数错误 | 指定的 php-fpm pool 不存在（实况校验，D-14） |
| SITE_010 | SOURCE_STALE | 待决策 | 文件已被外部修改，请重新加载后再编辑——源码编辑基线过期：文件在打开后被外部修改（D-06）；data.currentMtime，重新加载后编辑 |
| SITE_011 | LOG_NOT_FOUND | 拒绝 | 日志文件不存在或不可读（⚠️A15 回退链穷尽，D-07） |
| SITE_012 | NGINX_UNAVAILABLE | 拒绝 | nginx 未检出或无法执行 nginx -t（D-15 空态；data.reason） |
| SITE_013 | WRITE_BACKUP_FAILED | 操作失败 | 写前备份失败，本次写入未执行——写前快照失败：本次写入整体不执行（FR-01，配置未动），data.reason |
| SITE_014 | INVALID_SOURCE | 参数错误 | 源码内容非法（超 1MiB 或非 UTF-8）——R-14，沿 file-manager D-05 上限先例 |
| SITE_015 | SITE_NOT_HTTPS | 拒绝 | 站点未启用 HTTPS，不能开启安全响应头（v3.0 新增，D-27/FR-34）；data.reason 取值：`no_https`（该 server 块既无含 ssl 词元的 listen 声明、也无 ssl_certificate 指令——唯一取值；Gate 1 订正补全）；消息「该站点未启用 HTTPS，无法开启安全响应头」 |
| SITE_016 | SITE_ORIGIN_MISMATCH | 拒绝 | 站点来源与动作不符（v3.0 新增，D-24/FR-32·33）：对存量导入站点调用 delete、或对面板创建站点调用 unmanage；data.origin / data.expected（panel\|existing）/ data.action（delete\|unmanage）；消息「面板创建的站点请使用删除，手动导入的站点请使用移出管理」 |
| SITE_017 | SITE_FILE_SHARED | 拒绝 | 站点配置文件内还含其他站点的 server 块，不能整文件删除（v3.0 新增，D-25/FR-32）；data.otherSites[{siteId, serverNames[]}]；消息「该配置文件内还包含其他站点，不能整文件删除；请先在源码编辑中拆分」 |
| SITE_018 | SITE_ROOT_NOT_TRASHABLE | 拒绝 | 网站根目录不满足移入回收站的条件（v3.0 新增，D-25/FR-32；**2026-11-30 用户裁决修订**：原「不可删除」语义改为「不可移入回收站」）；`data.reason` ∈ no_root（站点未声明根目录）/ multiple_roots（各块根目录不一致）/ shared_root（该目录被其他站点的根目录引用——相同、位于其内或包含它）/ protected（系统关键目录、面板数据目录或回收站目录〔file-manager 判定，cause=FILE_016〕；或面板自身目录〔nginx 配置根 / 面板数据目录 / 证书验证目录 / 数据库工具程序目录及其上下级，cause=site_mgmt〕）/ symlink（目录自身是符号链接）/ mount_point（挂载点）/ cross_device（与回收站不在同一文件系统）/ invalid_path / not_directory / not_exists（根目录已不存在——预检禁用勾选项；提交时遇此情形不报错，跳过并告知）；`data.cause`=上游错误码（FILE_001/003/012/016）或 site_mgmt；`data.message`=面向用户的自然语言说明；消息「网站根目录不满足移入回收站的条件，已保留在原位置」 |
| SITE_019 | SITE_CERT_DEPLOYED | 拒绝 | 站点仍部署着面板证书，移出管理前须先解除部署（v3.0 新增，D-26/FR-33）；data.certs[{certId, primaryDomain}]；消息「该站点仍部署着面板证书，请先解除部署再移出管理」 |
| SITE_020 | NGINX_NO_WRITABLE_LOADED_DIR | 拒绝 | nginx 主配置已确认未加载任何可写的面板站点目录，无法新建站点或面板自有配置块（v3.0 新增，D-22/FR-31）；data.mainConf / data.dirs[{dir, loaded, acceptsNew, exists, writable}]；消息「nginx 没有加载任何可用于写入站点配置的目录，请在 nginx 主配置的 http 段加入对应目录的 include 后刷新」 |
| CERT_001 | CERT_NOT_FOUND | 拒绝 | 证书不存在（certificate 表实况） |
| CERT_002 | INVALID_CERT_STATE | 拒绝 | 证书当前状态不允许该操作（部署要求 valid/expiring_soon；renew 要求 acme 来源且 valid/expiring_soon/renew_failed；replace 要求 imported 来源——acme 调用 data.reason=source；retry-renewal 仅 renew_failed；data.currentStatus） |
| CERT_003 | CERT_DUPLICATE_DOMAIN | 参数冲突 | 同域名集合已有生效中的 ACME 证书或进行中申请——同域名集合已有 **acme 源** valid/expiring_soon 或任意来源 **pending** 证书（D-10 v2.1 接管语义；imported 源 active 同集合放行=ACME 接管入口，data.existingCertId） |
| CERT_004 | ACME_FAILED | 操作失败 | ACME 签发/续期失败（挑战不通/CA 拒绝/超时）；证书落 renew_failed，data.reason（ADR-024 状态机） |
| CERT_005 | CERT_REFERENCED | 拒绝 | 证书仍被站点引用，请先解除部署（D-11 实时推导守卫）；data.sites[]（引用站点清单含 siteId/serverNames） |
| CERT_006 | UNDEPLOY_NOT_DEPLOYED | 参数冲突 | 该站点未部署此证书（I-05 引用一致性校验）。**v3.2 面板场景订正注**：本接口按「证书 × 站点」寻址，只承载站点部署关系的解除——**面板访问证书的解除不经本接口**（面板不是站点，误用即报本码；D0 P4/R4 实录），改走 panel-core POST /panel/cert/detach（api-panel-core.md v3.4 D-P26；证书页已由「从面板解除」行操作承接，见 1.5/5.1） |
| CERT_007 | INVALID_CHALLENGE | 参数错误 | challenge 取值非法（http_01\|tls_alpn\|dns_01）——challenge 不在 acme_challenge 取值内（R-14） |
| CERT_008 | INVALID_CERT_PEM | 参数错误 | 证书 PEM 非法（解析失败或超 1MiB）——certPem 非法：x509 PEM 解析失败 / 超大小上限 1MiB（R-14，v1.2 新增，cert/replace） |
| CERT_009 | DNS_CREDENTIAL_NOT_FOUND | 拒绝 | DNS 凭证不存在或已删除（v2.0 新增；cert/request dns_01 前置与凭证接口实况校验） |
| CERT_010 | INVALID_DOMAIN_INPUT | 参数错误 | 域名输入非法（siteId 与 domains 二选一；泛域名须为 *.domain 形态）——域名输入非法（v2.0 新增）：siteId 与 domains 均缺/均提供；domains 形态非法（非合法域名/泛域名仅 `*.domain` 前缀形态） |
| AUTH_001/002 | （复用） | 401 | 未登录/会话过期——中间件归 account-auth |
| AUTH_003 | （复用） | 403 | CSRF 校验失败（POST 动作） |
| AUTH_008 | （复用）FORBIDDEN | 拒绝 | readonly 越界，附边界原因（ADR-018） |

**枚举**（均在 workspace/01-solution/04-business-enum.md 定义；site_type/site_enabled/cert_source/acme_challenge/cert_status/site_log_type 为本模块 D2 定稿；v2.0 新增 dns_provider；**v3.0 新增 site_origin 与 include_coverage_status，已入池（04-business-enum.md）**）：

| 枚举标识 | 取值 | 用途 |
|---------|------|------|
| site_type | static \| php_fpm \| reverse_proxy | 新建站点模板类型（site/create 请求 type，FR-14~16） |
| site_enabled | enabled \| disabled | 站点启停状态（site/list 响应 enabled；投影自配置侧状态机，FR-17） |
| cert_source | acme \| imported | 证书来源（cert/list 筛选与响应；FR-20~22/25） |
| acme_challenge | http_01 \| tls_alpn \| dns_01 | ACME 挑战方式（cert/request 请求 challenge；续期复用原值，FR-20~21/23/29；dns_01 为 v2.0 扩值 ⚠️A20/Gate 1 改判，池行同步） |
| dns_provider | cloudflare \| aliyun \| dnspod | DNS 服务商（dns_credential 判别字段与凭证创建参数，v2.0 新增入池；凭据材料形态按 provider 区分，D-20） |
| cert_status | pending \| valid \| expiring_soon \| expired \| renew_failed | 证书状态（读时惰性推算，D-08；六状态机 ADR-024，4.1.2） |
| site_log_type | access \| error | 站点日志类型（log/tail 请求 type，FR-18/D-07） |
| site_origin | panel \| existing | 站点来源（**v3.0 新增入池**）：panel=面板创建（配置文件带面板标记，或合旧版建站命名规则）/ existing=存量导入；site/list·detail 响应与 remove-preview 的 origin 字段，决定行内可用动作（D-24，⚠️A22）；来源标记非状态机 |
| include_coverage_status | ok \| partial \| unknown | 配置加载目录检测结论（**v3.0 新增入池**）：ok=主配置可读且 include 链全部解析；partial=部分 include 目标不可读/超限；unknown=主配置不存在或不可读；site/list 的 coverage.status（D-22，⚠️A21）；检测态非状态机（与 instance_conn_state 同构） |
| panel_role | admin \| readonly | 权限模型角色（引用，account-auth 定稿） |
| audit_action / audit_result | change \| security / success \| failure | 操作审计类别与结果（引用） |

**业务常量**（审计细粒度动作码，非枚举池条目）：`site_created / site_updated / proxy_updated / site_source_saved / site_enabled / site_disabled / nginx_reloaded / site_deleted（v3.0）/ site_unmanaged（v3.0）/ site_managed（v3.0）/ site_security_headers_updated（v3.0）/ cert_requested / cert_deployed / cert_undeployed / cert_renewal_retried / cert_deleted / cert_renewed / cert_manual_renewed（v1.2）/ cert_replaced（v1.2）/ dns_credential_created / dns_credential_deleted（v2.0，detail 零凭据材料）`（action 列存此码；category：变更类=change，cert_renewed 为 system 来源后台动作=change；object_type=`site`/`certificate`/`dns_credential`，object_id=siteId 或 certId / 凭证 id）。

**业务常量**（操作参数与阈值，非枚举池条目）：

| 常量 | 值 | 说明 |
|------|-----|------|
| CERT_EXPIRING_DAYS | 30 | expiring_soon 推算阈值（ADR-024 拍板固定，不可配；D-08） |
| LOG_TAIL_DEFAULT / LOG_TAIL_MAX | 100 / 1000 | 日志尾部默认行数/上限（D-07） |
| ACME_TIMEOUT | 120s | 签发/续期同步等待上限，超时转 renew_failed（D-09） |
| CONF_BACKUP_KEEP | 20 | 每来源文件 conf.backup 快照保留份数（D-04；PRD 待对齐-10 定稿） |
| CERT_BACKUP_KEEP | 5 | 每证书 cert-backup/{certId}/ 替换前原文件保留份数（v1.2，D-18） |
| CERT_PEM_SIZE_LIMIT | 1MiB | cert/replace 证书 PEM 大小上限（v1.2，CERT_008，沿 SOURCE_SIZE_LIMIT 同值先例） |
| SCAN_DIR_PRIORITY | sites-enabled > conf.d > vhost.d | 多目录消重登记优先级（不变）；v3.0 起新建落点先按加载结论筛选、再按本优先级择一（D-03/D-22） |
| SOURCE_SIZE_LIMIT | 1MiB | 源码编辑大小上限（SITE_014，file-manager D-05 同值先例） |
| NEW_SITE_FILE_PREFIX | `dougong-` | 新建站点配置文件名前缀（D-03）；同时是旧版建站识别依据之一（D-24） |
| SITE_MARKER_PREFIX | `# dougong: site` | 面板创建站点的配置文件首行标记前缀（v3.0，D-24）；模板形态 `# dougong: site type=<site_type>` + 空行 |
| NON_SITE_CONF_NAMES | {`dougong-tools.conf`} | 面板自有配置块（非站点配置文件）名单，投影层整体排除（v3.0，D-23）；与 db-tools ToolLandingConfName 一致性由测试锁定 |
| SECURITY_HEADERS | 四项固定预设（D-27 列） | 安全响应头预设（v3.0，D-27）：HSTS `max-age=31536000` / `nosniff` / `SAMEORIGIN` / `strict-origin-when-cross-origin`，均 `always`；不开放自定义 |
| WRITE_DIR_PROBE_NAME | `dougong-probe.conf` | 「目录可放入新站点配置」判定的假想文件名（模式基名匹配，不落盘；v3.0，D-22） |
| INCLUDE_MAX_DEPTH / INCLUDE_MAX_FILES / INCLUDE_FILE_SIZE_LIMIT | 16 / 512 / 1MiB | include 链展开的深度、文件数与单文件大小上限，超限按 partial 处理（v3.0，D-22） |
| INCLUDE_MAX_EDGES（代码对齐订正补登，2026-12-01） | 2048 | include 边数软上限（D-22；A-SM26——防重复 include 无限记账，超限按 partial 处理） |
| PANEL_OWNED_DIRS | 装配期注入：nginx 配置根 `{conf_root}` / 面板数据目录及其 conf.backup·certs 子目录 / 证书验证目录 `/var/www/dougong-acme` / 数据库工具程序目录 `/var/www/dougong-tools` | 网站根目录移入回收站时禁止命中的面板自身目录（等值、为其上级或下级均拒绝；D-25，reason=protected / cause=site_mgmt）。系统关键目录清单归 file-manager（TRASH_PROTECTED_DIRS，api-file-manager.md 3.4），本模块不重复维护（2026-11-30 用户裁决修订：原 PROTECTED_ROOT_PATHS 移除） |

**配置项**（载体=配置文件，重启生效——account-auth D-10 先例；无表载体）：

| 配置 | 默认 | 可配置 | 说明 |
|------|------|--------|------|
| sites.nginx_bin / sites.conf_root | `nginx` / `/etc/nginx` | ✓ | 既有键（config.go Sites）：nginx 二进制与配置根目录；v3.0 主配置路径由 `{conf_root}/nginx.conf` 派生，不单设键 |
| acme.directory_url | Let's Encrypt 生产 | ✓ | CA 目录 URL（D-09）；可指向 staging 测试环境；重启生效 |

> v3.0 无新增配置键（安全响应头预设、include 展开上限、根目录保护清单均为编译期常量，不开放配置）。

## 4. 聚合根与领域对象详细设计

### 4.1 certificate（聚合根，主数据类子形态）

#### 4.1.1 领域模型

**表结构组合**：certificate 单表（本模块唯一持久化对象；部署引用关系不落冗余列，实时推导，D-11）。

**字段清单**：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 聚合根标识（certId） |
| primary_domain | TEXT | NOT NULL | 主域名（SAN 全集首个） |
| domains | TEXT | NOT NULL | SAN 域名列表（JSON 数组） |
| issuer | TEXT | NOT NULL DEFAULT '' | 签发者（imported 读时刷新呈现，D-08） |
| source | TEXT | NOT NULL CHECK(in acme,imported) | cert_source |
| status | TEXT | NOT NULL CHECK(in pending,valid,expiring_soon,expired,renew_failed) | cert_status（pending/renew_failed 为落库态，其余读时推算，D-08） |
| challenge | TEXT | NULL CHECK(in http_01,tls_alpn) | acme_challenge（acme 来源必填；续期复用） |
| storage_path | TEXT | NULL | 面板托管路径（acme 来源；⚠️A16 建议值 /etc/dougong/certs/ 下，路径常量归后端工程） |
| origin_path | TEXT | NULL | 源站原路径（imported 来源；⚠️A16 不迁移） |
| not_before / not_after | DATETIME | NULL | 有效期（acme 落库；imported 读时从文件解析即时呈现不落库，D-08） |
| deploy_prev_refs | TEXT | NULL | 部署前引用快照 JSON map（siteId→原 ssl_cert 值；undeploy 恢复用，D-11） |
| last_error | TEXT | NULL | renew_failed 失败原因（排障呈现，FR-24） |
| acme_account_ref | TEXT | NULL | ACME 账户标识（D-09；密钥本体在文件，不入库） |
| dns_credential_id | INTEGER | NULL | DNS 凭证引用（v2.0；仅 challenge=dns_01 的行非空；同域聚合引用，I-C01；DDL 迁移 009 加列） |
| created_at / updated_at | DATETIME | NOT NULL | ISO-8601 UTC |

**不变量**（聚合内）：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-01 | source/challenge 组装约束：acme → challenge 必填 + storage_path 必填 + origin_path 禁填；imported → origin_path 必填 + challenge/storage_path 禁填；v2.0：challenge=dns_01 → dns_credential_id 必填（I-C01 同步）；http_01/tls_alpn → dns_credential_id 禁填 | 写入侧校验，CERT_002 语义 |
| I-02 | 删除守卫：引用站点集（实时推导）非空时禁止删除 | CERT_005（data.sites[]，D-11） |
| I-03 | 同域名集合唯一性（v2.1 接管语义）：SAN 全集相同的 **acme 源** active 证书至多一张、**pending**（任意来源）至多一张；imported 源可与 acme 源同集合**共存**（ACME 接管过渡期，用户部署新证后退役旧导入） | CERT_003（D-10） |
| I-04 | 托管文件归属：acme 证书文件由面板全权管理（签发/续期原路径替换、删除时移除）；imported 证书永不改动源站原文件（⚠️A16） | 写侧编排 |
| I-05 | 部署引用一致性：deploy 后目标站点 ssl_cert=storage_path 且 deploy_prev_refs 记录原值；undeploy 恢复原值并清除该站点键；实时推导引用与站点配置实况恒一致；**v3.0**：站点删除（D-25）与移出管理（D-26）一并清除该站点各 server 块对应的键（配置删除/移出后引用自然消失，键同步清除防悬空；证书与证书文件保留） | 部署/解除编排（CERT_006）；删除/移出编排（D-25/D-26） |

**领域服务**：CertStatusCalculator（D-08 读时推算 + imported 元数据刷新）、CertReferencedResolver（D-11 引用实时推导）、**CertPanelInstalledResolver（v3.2：cert/list 逐行指纹计算〔证书 DER SHA-256，acme=托管文件、imported=源站文件读时解析〕并与 panel-core 当前证书指纹〔PanelCertFingerprinter OHS，main 装配注入〕比对得 installedOnPanel；文件不可读时如实 false；不新增持久化列，D0 §4）**、AcmeGateway（ACL，lego 封装，4.1.5）、RenewalScheduler（子流程，4.1.3）。

#### 4.1.2 状态模型

cert_status 六状态机（ADR-024；**枚举命名 5 个状态即 ADR-024 全部命名状态，ADR-024 文本「6 状态」计数差异已在 prd-site-mgmt.md 第六部分登记**）：

| 当前状态 | 目标状态 | 触发 | 接口 |
|---------|---------|------|------|
| pending | valid | ACME 签发成功 | cert/request（同步返回终态，D-09） |
| pending | renew_failed | 签发失败（挑战不通/CA 拒绝/超时） | cert/request；data.reason=CERT_004 |
| valid | expiring_soon | 到期前 30 天（读时推算，非落库迁移） | 自动（CERT_EXPIRING_DAYS） |
| expiring_soon | valid | 续期成功（原路径替换+重部署引用站点） | 自动续期任务（4.1.3）/ cert/retry-renewal |
| expiring_soon | renew_failed | 续期失败 | 自动续期任务；last_error 落库 |
| expiring_soon | expired | 到期仍未续期成功 | 读时推算 |
| renew_failed | valid | 手动重试成功 | cert/retry-renewal |
| renew_failed | expired | 到期仍未成功 | 读时推算 |

imported 证书以 valid 态入册（存量识别导入机制，4.2 存量导入链路），无续期通道，沿 valid → expiring_soon → expired 自然流转。无审批/驳回环节（pending 为外部 CA 异步签发非审批）；状态变迁历史经 audit_log（cert_requested/cert_renewed 等动作码）。

#### 4.1.3 子流程设计——自动续期任务

| 项 | 契约 |
|----|------|
| 触发 | 每日后台调度（进程内 cron）；对读时推算为 expiring_soon 的 acme 来源证书逐张发起；v1.2：手动立即续期（cert/renew，valid/expiring_soon/renew_failed）进入同一通道 |
| 输入 | certificate 行（domains、challenge、storage_path、acme_account_ref、dns_credential_id〔dns_01，v2.0——凭证缺失=失败 last_error=「DNS 凭证已删除」〕） |
| 处理 | AcmeGateway 续期（同步，ACME_TIMEOUT）→ 成功：托管文件原路径替换（I-04）→ 对 deploy_prev_refs 中全部站点重执行部署写回（WritePipeline）→ status=valid 落库；失败：status=renew_failed + last_error 落库 |
| 输出 | 写入 certificate 聚合根（status/last_error/有效期字段）；成功/失败均写审计 cert_renewed（change，source=system，D-12 同事务） |
| 失败处理 | 单证书失败不影响其余证书；不自动重试（等待次日调度或手动 cert/retry-renewal，D-09） |

#### 4.1.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /sites/cert/list | GET | admin+readonly | 证书清单（来源/状态筛选；读时推算状态，D-08；v3.2：条目 +installedOnPanel「已安装到面板」指纹比对） |
| /sites/cert/request | POST | admin | ACME 申请（challenge 参数覆盖 HTTP-01/TLS-ALPN 两菜单；同步终态，D-09/D-10） |
| /sites/cert/deploy | POST | admin | 部署到站点（写回 ssl_cert 引用，经 WritePipeline + reload） |
| /sites/cert/undeploy | POST | admin | 解除部署（恢复部署前原引用值，D-11） |
| /sites/cert/retry-renewal | POST | admin | renew_failed 手动重试（进入 4.1.3 同一通道） |
| /sites/cert/renew | POST | admin | 手动立即续期/更新（v1.2，acme 来源；valid/expiring_soon/renew_failed；D-18） |
| /sites/cert/replace | POST | admin | imported 证书文件替换（v1.2，粘贴 PEM 备份原子写回 origin_path + reload；D-18） |
| /sites/cert/delete | POST | admin | 删除（引用守卫 CERT_005；acme 连带托管文件，imported 仅删行，I-04） |
| /sites/dns-credential/list | GET | admin | DNS 凭证清单（v2.0，凭据材料零回显；D-20） |
| /sites/dns-credential/create | POST | admin | 新建凭证（provider+凭据材料形态校验；AES 密文落库，D-20） |
| /sites/dns-credential/delete | POST | admin | 删除凭证（dns_01 证书引用警示不硬阻断，I-C01；D-20） |

**接口详情**（全部写接口隐含 CSRF 与 AUTH_008 角色边界；涉及站点配置写回的 deploy/undeploy 隐含 WritePipeline → SITE_003/SITE_004 与 nginx 可用性 SITE_012 前置，不再逐条重复）：

- **GET /sites/cert/list**：query `{source?(cert_source), status?(cert_status)}`。处理：读全表 → CertStatusCalculator 逐行推算（D-08；imported 元数据重读文件刷新）→ CertReferencedResolver 推导 referencedSites（**v3.0**：引用推导只计「在管的站点」——面板自有配置块〔D-23〕与已移出管理的站点〔D-26〕不计入引用；历史由落地块误导入的 imported 行因此 referencedSites 为空，可直接 cert/delete）→ **CertPanelInstalledResolver 逐行判定 installedOnPanel（v3.2）**：行证书（叶证书 DER）SHA-256 指纹与 panel-core 当前证书指纹一致 → true（「已安装到面板」；证书行材料与 panel_cert 为两张表、无外键，比对是唯一关联口径；文件不可读时如实 false）→ 筛选排序（not_after 升序，临期在前）。响应 data=`{items:[{id, primaryDomain, domains[], issuer, source, status, challenge?, notBefore?, notAfter?, originPath?, lastError?, referencedSites:[{siteId, serverNames[]}], installedOnPanel:boolean, createdAt}], generatedAt}`（storage_path/acme_account_ref 不下发——内部实现细节，载荷与安全考虑；installedOnPanel 为行内详情 Modal 与「安装到面板 / 从面板解除」行操作的数据源，两角色可见〔查看类〕）。审计：—（查看类）。
- **POST /sites/cert/request**：req `{siteId?, domains?[], challenge, dnsCredentialId?}`（v2.0 扩展：域名来源 siteId 与 domains **二选一**——domains 支持手动指定含泛域名 `*.domain`〔CERT_010 形态校验〕，适用无站点/泛域名场景；challenge=dns_01 时 dnsCredentialId 必填且凭证存在（CERT_009）、dns_01 无需 nginx 80/443 通路前置）。校验：siteId/domains 二选一（CERT_010）；siteId 路径解析+实况存在（SITE_001/002）或 domains 逐项形态校验（CERT_010）；challenge ∈ acme_challenge（CERT_007）；dnsCredentialId 实况（CERT_009，dns_01 时）；I-03 同域名防重（CERT_003，data.existingCertId；v2.1 接管语义——imported 源 active 同集合**放行**，见 D-10）；http_01/tls_alpn 需 nginx 可用（SITE_012），dns_01 免前置（TXT 在 DNS 服务商侧）。执行：INSERT certificate（status=pending，challenge，domains=站点 serverNames 或手动指定，dns_01 落 dns_credential_id）→ AcmeGateway 签发（同步 ≤120s；http_01 走 D-19 落点，dns_01 经 lego DNS provider 自动 TXT 添加/验证/清理，D-20——TXT 清理失败不阻断签发，运行日志警示）→ 成功：写托管文件 + status=valid + not_before/not_after/issuer 落库；失败：status=renew_failed + last_error。响应：成功 data=`{certId, status:"valid", notAfter}`；失败 CERT_004（data.reason）。审计：cert_requested（change，detail={challenge, result}；同事务，D-12 例外）。
- **POST /sites/cert/deploy**：req `{certId, siteId}`。校验：证书存在（CERT_001）且状态推算 ∈ {valid, expiring_soon}（CERT_002，data.currentStatus）；站点存在（SITE_002）。执行：写前快照原 ssl_cert 值入 deploy_prev_refs[siteId] → WritePipeline 将站点 ssl_cert 改写为 storage_path（R-06 四步）→ reload（D-05）。响应 data=`{certId, siteId, certRef}`（新引用值）。审计：cert_deployed（change）。
- **POST /sites/cert/undeploy**：req `{certId, siteId}`。校验：证书/站点存在；I-05 该站点在 deploy_prev_refs 中（否则 CERT_006）。执行：WritePipeline 将站点 ssl_cert 恢复为 deploy_prev_refs[siteId] 原值 → 清除该键 → reload。响应 data=`{certId, siteId, certRef}`（恢复后的原引用值）。审计：cert_undeployed（change）。**v3.2 注**：本接口只承载「证书 × 站点」部署关系的解除；面板访问证书的解除走 panel-core POST /panel/cert/detach（CERT_006 面板场景订正，见 3.4）。
- **POST /sites/cert/retry-renewal**：req `{certId}`。校验：证书存在（CERT_001）且 status=renew_failed（CERT_002，valid/expiring_soon 无需重试、pending 在途、expired 需重新 request）。执行：进入 4.1.3 同一续期通道（同步返回终态）。响应：成功 data=`{certId, status:"valid", notAfter}`；失败 CERT_004。审计：cert_renewal_retried（change；结果一并 detail）。
- **POST /sites/cert/renew**（v1.2，D-18）：req `{certId}`。校验：证书存在（CERT_001）；source=acme 且 status ∈ {valid, expiring_soon, renew_failed}（CERT_002，data.currentStatus；pending 在途拒绝、expired 拒绝引导重新 request、imported 来源 data.reason=source）。执行：进入 4.1.3 同一续期通道（同步终态，ACME_TIMEOUT）；失败落库分流——当前 valid 保持 valid+last_error、其余转 renew_failed（D-18）。响应：成功 data=`{certId, status:"valid", notAfter}`；失败 CERT_004（data.reason + data.status=迁移后状态）。审计：cert_manual_renewed（change；结果一并 detail）。**v3.3**：本通道（手动续期、手动重试、自动续期）在材料替换前记下「当时已安装到面板」的指纹；成功后经 PanelCertMaterialSync.SyncIfFingerprint 回写 panel_cert（trigger=renew）。面板证书中途已换或已解除则跳过。回写失败只记日志，不把这次续期判失败。
- **POST /sites/cert/replace**（v1.2，D-18）：req `{certId, certPem}`。校验：证书存在（CERT_001）；source=imported（CERT_002 data.reason=source——acme 证书走 renew）；certPem x509 PEM 可解析且 ≤1MiB（CERT_008）。执行：备份原文件（cert-backup/{certId}/{timestamp}.pem，保留 5 份）→ 原子写回 origin_path → reload 生效（SITE_004 语义保留）。响应 data=`{certId, notBefore, notAfter, issuer, domains[]}`（新证书读时解析元数据；domains 与原条目差异由前端呈现，不硬阻断）。审计：cert_replaced（change，detail={size, notAfter}；文件系统侧 D-12 口径）。**幂等**：重复提交=重复一次替换（终态一致）。**v3.3**：写回 origin_path 成功后，若替换前该行指纹与面板证书一致，同样回写 panel_cert（trigger=replace）；规则与续期相同。
- **POST /sites/cert/delete**：req `{certId}`。校验：证书存在（CERT_001）；I-02 引用守卫——CertReferencedResolver 非空 → CERT_005（data.sites[]，先 undeploy）。执行：acme → 删行 + 删托管文件（I-04，同一事务语义为「删行成功后删文件，文件删除失败记面板日志兜底」）；imported → 仅删行（源站原文件不动，⚠️A16）。响应 data=`{certId}`。审计：cert_deleted（change，detail={source}；同事务，D-12 例外）。
- **GET /sites/dns-credential/list**（v2.0，D-20）：无参。响应 data=`{items:[{id, name, provider(dns_provider), createdAt, referencedCertCount}]}`（凭据材料**零回显**；referencedCertCount=引用证书数实时推导 I-C02）；按 created_at 倒序。审计：—（查看类）。
- **POST /sites/dns-credential/create**（v2.0，D-20）：req `{name, provider(dns_provider), credential: {…按 provider 形态：cloudflare={apiToken}；aliyun={accessKeyId, accessKeySecret}；dnspod={secretId, secretKey}}}`。校验：name 非空 ≤64（AUTH_012 fields 通道）；provider ∈ dns_provider（CERT_010 语义）；credential 按 provider 形态逐字段非空（R-14；校验形态不校验有效性——有效性在签发时经服务商 API 验证，不缓存校验态）。执行：AES-256-GCM 加密（dns-cred.key）→ INSERT dns_credential → 同事务审计（凭据材料零入 detail）。响应 data=`{id, name, provider}`。审计：dns_credential_created（change，detail={provider}）。
- **POST /sites/dns-credential/delete**（v2.0，D-20）：req `{id}`。校验：凭证存在（CERT_009）。执行：引用证书集合实时推导（I-C02）→ 非空时响应仍成功但 data.referencedCerts=[{certId, primaryDomain}] 警示（不硬阻断——删除后引用证书自动续期将失败，知情决策；证书行不级联清理，I-C01）→ DELETE 行（密文随行删除）。响应 data=`{id, referencedCerts:[…]}`。审计：dns_credential_deleted（change，detail={provider, referencedCertCount}）。幂等：重复删除报 CERT_009（如实）。

**跨接口复用规则**：状态推算统一 CertStatusCalculator（D-08）；引用推导统一 CertReferencedResolver（D-11，deploy/undeploy/delete/list 共用）；签发/续期统一 AcmeGateway 通道（D-09，request 与 4.1.3/retry 共用；dns_01 经 DNS provider 分支，D-20）；站点配置写回统一 WritePipeline（D-04，4.2）；审计统一 AuditService.Record（D-12）；凭据加解密统一 CredentialVault 通道（dns-cred.key，D-20——仅签发/续期内存态解密）。

**幂等语义**：deploy 重复提交=幂等（引用已为目标值时直接成功）；undeploy 第二次提交报 CERT_006（如实）；delete 重复提交报 CERT_001（如实）；request 重复提交经 I-03 防重返回 CERT_003（如实，指向已有证书；v2.1：imported 源 active 在场时放行=接管签发，非重复）；retry-renewal 在非 renew_failed 态报 CERT_002（如实）；renew 在 pending/expired/imported 报 CERT_002（如实，D-18）；replace 重复提交=重复一次替换（终态一致，幂等）；dns-credential/delete 重复提交报 CERT_009（如实）、create 重复提交=新凭证行（名称不唯一约束，如实呈现）。防重复提交为前端在途态（P3 过程数据），非服务端一致性手段。

#### 4.1.5 领域事件与集成

无 MQ、无领域事件。仓储契约：`CertificateRepository { Create, GetByID, List, UpdateStatus, UpdateRenewalMeta, SetDeployPrevRef, ClearDeployPrevRef, Delete }`。关联域调用（出站）：AuditService.Record（account-auth OHS，R-03，D-12）；**AcmeGateway（ACL 出站，唯一触网通道）**：

```
AcmeGateway（lego 封装，外部 ACME CA 概念止步于此——ACL，D-09）{
  Issue(domains, challenge, accountRef, timeout) (certPEM, keyPEM, notBefore, notAfter, issuer, error)
  Renew(certMeta, accountRef, timeout) (certPEM, keyPEM, notBefore, notAfter, error)  // 复用原 challenge
  IssueDNS(domains, provider, credential, accountRef, timeout) (certPEM, keyPEM, notBefore, notAfter, issuer, error)
      // v2.0（D-20）：challenge=dns_01——经 lego DNS provider（cloudflare/alidns/dnspod）自动 TXT 添加→验证→签发→清理；
      // credential 为内存态解密后的凭据材料（dns_credential 聚合供给），TXT 清理失败不阻断签发（运行日志警示）
}
约束：唯一网络出站口（R-09 除外条款）；账户密钥文件读写收敛于此（0600）；CA 目录取配置键 acme.directory_url；
     ACME order/challenge/authorization 概念不进入面板领域模型——出参仅证书产物与有效期元数据
```

**被调用契约（进程内 OHS 提供，v3.2 新增）**：`PanelCertRecordReader.GetForPanelInstall(ctx, certId) (record, error)`——panel-core cert/deploy 的只读读取通道（api-panel-core.md v3.4 5.1 消费登记）：record={source(cert_source), domains[], status(cert_status 读时推算，D-08), certPem, keyPem}——acme=storage_path 托管文件、imported=origin_path 源站文件读取（**只读不改写**，I-04 不变）；证书行不存在 → CERT_001（消费方复用登记其 3.4）；接口定义在本模块（提供方）、经 main 装配注入消费方；每次调用实时读表与文件、不缓存；只此一个方法、不暴露列表/写语义（最小暴露）。

### 4.2 site（域内对象-实体，配置文件投影链路）

#### 4.2.1 领域模型

**表结构组合**：site 本体无表（D2 判定零站点台账，配置文件是唯一事实源）。site 驻留进程内，为每次请求即时扫描解析的投影条目（D-01）；全部写动作经 WritePipeline 直达来源文件，不经投影对象中转持久化。**v3.0 伴随登记表 site_exclusion**（迁移 023，D-26）——仅登记「移出管理」的存量站点例外，不是站点台账；字段清单见本节末。

**投影条目字段清单**（site/list 与 site/detail 响应的共同数据源）：

| 字段 | 类型 | 说明 |
|------|------|------|
| siteId | string | `{来源文件绝对路径}#{server 块序号}`（寻址标识，D-02） |
| serverNames | string[] | server_name 列表（首个为主域名） |
| listen | string[] | 监听声明列表（如 `80`、`443 ssl`） |
| root | string | 根目录 |
| enabled | enum(site_enabled) | 启停投影（server 块生效态，D-16） |
| certRef | string \| null | ssl_cert 引用值（无证书引用为 null） |
| certId / certStatus | integer / enum(cert_status) \| null | 匹配到的纳管证书及其推算状态（实时推导，D-11；未纳管引用为 null） |
| proxy | {upstream, hostHeader, websocket} \| null | 主反代段参数（upstream 值对象；非反代站点为 null；多反代 location 仅呈现首个，全量经源码编辑，1.3 D-03 优先级口径） |
| locations | {path, proxyPass?, fastcgiPass?}[] | location 清单（解析投影） |
| rawBlocks | {line, text}[] | Raw 未识别指令块原文（R-07） |
| sourceFile | string | 来源文件路径（写回落点映射呈现，⚠️A13） |
| origin | enum(site_origin) | 站点来源（v3.0，读时推导，D-24）：panel=面板创建 / existing=存量导入；聚合条目内各块同文件故取值一致 |
| legacy | boolean | 旧版建站标注（v3.0）：true=面板创建但配置文件未带面板标记（按建站命名规则归入，⚠️A22）；仅 origin=panel 时可能为 true |
| siteType | enum(site_type) \| null | 站点类型（v3.0）：面板创建时取面板标记内 `type=` 值；存量导入与旧版建站不推断，为 null |
| loaded | boolean \| null | 站点配置文件是否被 nginx 实际加载（v3.0，D-22）：文件 ∈ 主配置 include 链；检测结论 unknown（主配置不可读）时为 null（不虚构） |
| securityHeaders | {enabled, panelManaged} | 安全响应头当前状态（v3.0，D-27，仅 detail）：enabled=块内存在 HSTS 响应头；panelManaged=该头取值为面板预设；读时推导零存储 |

**列表级附带结构**（site/list 响应顶层，v3.0）：

| 字段 | 类型 | 说明 |
|------|------|------|
| coverage | object | 配置加载目录检测结论（D-22）：`{status: enum(include_coverage_status), mainConf: string, reason: string\|null, writableDir: string\|null, fallback: boolean, dirs: [{dir, loaded, acceptsNew, exists, writable}], otherLoadedDirs: string[]}`；reason=服务端给出的自然语言原因（面向用户、不带内部编号，可直接呈现；status=ok 时为 null；Gate 1 订正补全）；writableDir=新建站点将写入的目录（无则 null）；fallback=true 表示未能按加载结论择定、沿用既有固定优先级；dirs 按 SCAN_DIR_PRIORITY 序；恒为对象（nginx 二进制不可用时亦计算） |
| unmanagedItems | [{id, sourceFile, serverNames[], movedAt}] | 已移出管理的站点清单（D-26，两角色可看）；按 movedAt 倒序；无则空数组 |

**site_exclusion 字段清单**（登记表，v3.0，迁移 023）：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 记录标识（site/manage 入参） |
| source_file | TEXT | NOT NULL | 被移出站点的配置文件绝对路径 |
| server_names | TEXT | NOT NULL | 归一化域名集合键：小写、排序、`\x00` 连接（与 D-17 聚合键同构） |
| created_at | DATETIME | NOT NULL | 移出时间（ISO-8601 UTC） |
| — | — | UNIQUE(source_file, server_names) | 同一站点只登记一条（移出幂等的结构保证） |

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-06 | 投影真实性：list/detail 恒为当次扫描解析快照，无缓存层、无陈旧回退（D-01）；generatedAt 标注投影时刻；nginx 未检出返回空列表 + nginxAvailable:false（SITE_012 语义空态，非错误） | 读取侧保证（每请求即时扫描） |
| I-07 | 零持久化：site 不落库，面板重启无站点台账；操作历史经 audit_log（site_* 动作码） | 结构保证（无表） |
| I-08 | 寻址前置：任何携带 siteId 的接口先解析（SITE_001）→ 扫描实况存在性校验（SITE_002）→ 执行（D-02） | 统一前置链 |
| I-09 | Raw 保全：全部结构化写回重新序列化时，Raw 未识别指令块按原文本输出、零丢失（R-07）；完整性由 round-trip 样本集 ≥ 20 验收兜底 | 写侧编排（NginxGateway 序列化） |
| I-10 | 隔离写回：写回仅作用目标站点来源文件，其余站点 byte-level 或语义级零变化（R-16，round-trip 保真前提） | WritePipeline 保证 |
| I-11 | 管线强制：全部配置写入（含 cert/deploy、cert/undeploy 的引用写回）经 WritePipeline 四步（备份→修改→`nginx -t`→失败回滚+diff），无旁路（R-06）；快照失败 SITE_013 写入整体不执行 | WritePipeline 统一编排（D-04） |
| I-12 | nginx 可用性：写接口与 reload 前置 `nginx -t` 通道可用性校验，nginx 未检出/不可用拒绝 SITE_012（D-15；GET 类接口不前置——list 空态即可用性信号）。v3.0 例外：site/unmanage 与 site/manage 只读写登记表，不前置 nginx 可用性（移出管理不应依赖 nginx） | 接口前置校验 |
| I-13 | 站点来源判定单一口径：origin 恒由 SiteOriginResolver 按「面板标记 → 旧版建站命名规则 → 存量导入」顺序读时推导（D-24），任何接口不接受客户端传入的来源；来源与动作错配一律 SITE_016 | 读取侧保证 + 写侧守卫 |
| I-14 | 非站点配置文件不进投影：NON_SITE_CONF_NAMES 内文件不提取站点、不进列表/详情、不参与证书识别与引用推导（D-23）；nginxx.ScanConfDirs 与 db-tools 落地块寻址不受影响 | 投影层过滤（managedView） |
| I-15 | 在管视图单一入口：移出管理登记命中的站点在投影层过滤（列表/详情/寻址/证书识别/引用推导）；建站防重（D-15）仍以全量为准；**唯一例外（代码对齐订正 2026-12-01，A-SM19）**：unmanage 的寻址走全量视图（仅排除名单内非站点文件）——以兑现其重复提交幂等成功（D-26） | managedView 统一供给 |
| I-16 | 写入目录只取已加载：新建站点与经 OHS 写入的面板自有配置块，目录必须 acceptsNew∧exists∧writable（D-22）；仅检测结论 partial/unknown 时允许回退既有优先级并以 fallback=true 如实标注；结论 ok 且无候选 → SITE_020 | ManagedWriteDir 统一择定 |
| I-17 | 面板标记不得破坏停用识别：新建站点模板的标记行后必留空行；nginxx 注释分组遇 `# dougong:` 标记行断组（D-24） | 模板约束 + 解析器加固（回归测试锁定：带标记的站点停用后仍可识别并还原） |
| I-18 | 网站根目录只经回收站：站点删除时对网站根目录的唯一处理是经 file-manager TrashIntake 移入回收站（可还原，ADR-021），本模块不直接删除网站根目录（代码中不得出现针对站点根目录的 os.RemoveAll）；根目录路径只取自站点配置 root 指令，且须过 D-25 业务守卫 + 提供方结构性校验；移入动作只在 reload 成功后执行 | SiteRemoveService 编排（D-25） |

**领域服务**：SiteScanner（D-01 实时扫描 + D-03 消重/落点 + CertReferencedResolver 数据源；v3.0 产出全量/在管双视图）、SiteProjector（投影组装 + 筛选排序；v3.0 增 origin/legacy/siteType/loaded 装配）、SiteOriginResolver（v3.0，站点来源读时判定，D-24）、IncludeDetector（v3.0，主配置 include 链解析，D-22；适配层能力，经 ConfFS 注入）、ManagedWriteDir（v3.0，写入目录择定 + OHS 对外，D-22）、SiteEditService（结构化字段/反代参数语义写回编排）、SourceEditService（源码读取 + baseMtime 乐观锁保存，D-06）、SiteCreateService（三模板生成 + 面板标记 + D-15 防重）、SiteToggleService（启停注释/还原编排，D-16）、SiteRemoveService（v3.0：移除预检 / 删除编排〔含网站根目录移入回收站的业务守卫与 TrashIntake 调用〕/ 移出管理与重新纳入，D-25/D-26）、SecurityHeadersService（v3.0，安全响应头读写，D-27）、LogTailService（⚠️A15 路径解析链 + 尾部读取，D-07）、WritePipeline（R-06 四步 + R-16 隔离 + 快照保留清理，D-04；v3.0 增删除形态 removePipeline）、NginxReloader（reload 通道 + D-05 语义）、PhpFpmGateway（pool 实况读取，D-14）。

#### 4.2.2 状态模型

面板侧无自有状态机（I-07 零持久化投影，PRD 第六部分辨析）；site_enabled 为**配置侧状态投影**（server 块生效态，kb 拍板 enabled ⇄ disabled 经 R-06 → reload；D-16 注释/还原实现）——切换动作经 site/enable、site/disable 即时落盘生效，无面板侧独立状态存储。无审批/驳回环节；无状态历史表（操作追溯经 audit_log；配置原样历史=conf.backup 快照目录，D-04）。

#### 4.2.3 子流程设计

无（安全写入四步为同步机制链路，无独立生命周期状态——domain-model.md 第四部分声明；自动续期任务挂 certificate 聚合根，见 4.1.3）。

#### 4.2.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /sites/site/list | GET | admin+readonly | 站点列表（enabled 筛选；实时投影 D-01；duplicates[] 重复定义呈现 D-03；v3.0：条目 +origin/legacy/siteType/loaded，顶层 +coverage〔配置加载目录检测结论，D-22〕与 unmanagedItems〔已移出清单，D-26〕） |
| /sites/site/detail | GET | admin+readonly | 站点详情（locations/Raw 块/来源文件；v3.0：+origin/legacy/siteType/loaded/securityHeaders） |
| /sites/site/create | POST | admin | 三模板建站（type 参数覆盖 static/php_fpm/reverse_proxy 三菜单；D-15 防重；v3.0：写入目录按加载结论择定〔D-22，无可用目录 SITE_020〕、文件首行写入面板标记〔D-24〕） |
| /sites/site/update | POST | admin | 站点基本信息结构化编辑（serverNames/listen/root；I-09 Raw 保全） |
| /sites/proxy/update | POST | admin | 反代参数管理（主反代段上游/Host 头/WS 透传；M3 验收主场景） |
| /sites/site/source | GET | admin | 读取配置原文（Monaco 编辑打开；baseMtime 基线，D-06） |
| /sites/site/source-save | POST | admin | 源码保存（baseMtime 校验 + 保存前自动 `nginx -t`，⚠️A17 对象限定站点配置文件） |
| /sites/site/enable | POST | admin | 启用站点（D-16 注释还原 + reload） |
| /sites/site/disable | POST | admin | 停用站点（D-16 整块注释 + reload；停用≠删除） |
| /sites/site/remove-preview | GET | admin | 移除预检（v3.0，D-24/D-25/D-26）：删除与移出管理共用的只读预检——站点来源与可用动作、文件是否含其他站点、根目录可否移入回收站（业务守卫 + file-manager CheckTrashable）、将解除的证书部署 |
| /sites/site/delete | POST | admin | 删除站点（v3.0，D-25）：仅面板创建站点；删除管线 + 解除证书部署 + reload + 可选把根目录移入文件管理的回收站 |
| /sites/site/unmanage | POST | admin | 移出管理（v3.0，D-26）：仅存量导入站点；登记例外、不改文件、不 reload |
| /sites/site/manage | POST | admin | 重新纳入（v3.0，D-26）：删除例外记录，站点回到列表；幂等 |
| /sites/site/security-headers | POST | admin | 安全响应头开关（v3.0，D-27）：按 server 块开启/关闭固定预设四项 |
| /sites/log/tail | GET | admin+readonly | 访问/错误日志尾部（site_log_type；⚠️A15 路径解析链，D-07） |
| /sites/nginx/reload | POST | admin | 用户主动平滑 reload（D-05 失败语义） |
| /sites/php-pools/list | GET | admin | php-fpm pool 候选清单（实时读取，D-14） |

**接口详情**（请求/响应/校验；全部写接口隐含 CSRF 与 AUTH_008 角色边界；携带 siteId 接口隐含 I-08 前置链（SITE_001/002）与写接口的 I-12/SITE_012、I-11 管线前置（SITE_003/SITE_004/SITE_013），不再逐条重复；**v3.0**：非站点配置文件内的 siteId 与被移出管理的站点视同不存在（I-14/I-15 → SITE_002）；可空字段显式 null）：

- **GET /sites/site/list**：query `{enabled?(site_enabled)}`。处理：SiteScanner 即时扫描（D-01/D-03；v3.0 经 managedView 过滤，I-14/I-15）→ SiteProjector 组装（v3.0：SiteOriginResolver 判定 origin/legacy/siteType，IncludeDetector 判定 loaded）+ enabled 筛选 + certRef 匹配纳管证书（D-11）→ **聚合投影（v1.2 D-17）**：按「sourceFile 相同且 serverNames 全集相同」聚合为条目 → v3.0 附带 IncludeDetector 目录级结论（coverage）与 site_exclusion 清单（unmanagedItems）。响应 data=`{nginxAvailable:boolean, items:[{serverNames, listen(组内合并去重), root(首个非空), enabled(任一块生效), certRef, certId?, certStatus?(组内最优), proxy?, sourceFile, origin(site_origin), legacy(boolean), siteType(site_type|null), loaded(boolean|null), blocks:[{siteId, listen, enabled, certRef, certId?, certStatus?}]}], duplicates:[{serverNames, listen, files[]}], coverage:{status(include_coverage_status), mainConf, reason(string|null), writableDir(string|null), fallback(boolean), dirs:[{dir, loaded, acceptsNew, exists, writable}], otherLoadedDirs:string[]}, unmanagedItems:[{id, sourceFile, serverNames[], movedAt}], generatedAt}`（单块条目 blocks 为 1 元素数组，结构统一；blocks[].siteId 为全部写接口寻址键——**列表项不再有顶层 siteId**；nginx 二进制不可用时 items/duplicates 为空、coverage 与 unmanagedItems 照常返回）。审计：—（查看类）。
- **GET /sites/site/detail**：query `{siteId}`。响应 data=`{...list 项全字段（含 origin/legacy/siteType/loaded）, securityHeaders:{enabled:boolean, panelManaged:boolean}, locations[], rawBlocks[], listen 全量声明}`（块级粒度：securityHeaders 为当前 siteId 所指 server 块的状态）。审计：—（查看类）。
- **POST /sites/site/create**：req `{type(site_type), serverNames[], listen, root?(type=static 必填), poolName?(type=php_fpm 必填), upstream?(type=reverse_proxy 必填), hostHeader?, websocket?}`。校验：type ∈ site_type；域名形态（SITE_007）/端口（SITE_006）/根目录存在性/上游形态（SITE_008）/pool 实况存在（SITE_009，D-14）；D-15 同主域名+端口防重（SITE_005，data.existingSiteId / data.unmanaged；防重以全量扫描为准，含已移出管理的站点——命中已移出管理的站点时 existingSiteId=null、unmanaged=true，否则 unmanaged=false；v3.1）。执行（v3.0 修订）：ManagedWriteDir 择定写入目录（D-22：结论 ok 且无候选 → SITE_020；partial/unknown 回退既有优先级）→ 按模板生成 server 块（首行面板标记 `# dougong: site type=<type>` + 空行，I-17；php_fpm 含 FastCGI 参数模板内置 ⚠️A14；reverse_proxy 含 Host 头与 WS 透传默认值）→ 写入 `{写入目录}/dougong-{主域名}.conf` → WritePipeline + reload。响应 data=`{siteId, type, serverNames, listen, sourceFile, sourceDir}`（sourceDir=实际写入目录，v3.0）。审计：site_created（change，detail={type, sourceDir}）。
- **POST /sites/site/update**：req `{siteId, serverNames[], listen[], root}`。校验：域名/端口/根目录（SITE_006/007，R-14）。执行：SiteEditService 字段级语义写回——重新序列化指令树（I-09 Raw 保全）→ WritePipeline（R-06 四步，I-10 隔离）→ reload。响应 data=`{siteId, serverNames, listen, root}`（新值）。审计：site_updated（change，detail={fields:[...]}）。
- **POST /sites/proxy/update**：req `{siteId, upstream, hostHeader?, websocket?}`。校验：站点存在反代段（无 proxy → SITE_002 语义拒绝）；upstream 形态（SITE_008）。执行：主反代段参数语义写回（I-09/I-10/I-11）→ reload。响应 data=`{siteId, proxy:{upstream, hostHeader, websocket}}`。审计：proxy_updated（change）。**M3 验收主场景**：本接口改写反代地址 → `nginx -t` 通过且站点生效、其余站点 byte/语义级无变化（R-16/D-04）。
- **GET /sites/site/source**：query `{siteId}`。校验：来源文件可读。响应 data=`{siteId, sourceFile, content, baseMtime, size}`（超 SOURCE_SIZE_LIMIT 拒绝 SITE_014，D-06）。审计：—（打开未变更）。
- **POST /sites/site/source-save**：req `{siteId, content, baseMtime}`。校验：content UTF-8 且 ≤1MiB（SITE_014）；baseMtime 与当前文件 mtime 一致（SITE_010，data.currentMtime——外部修改检测，D-06）。执行：解析校验（`nginx -t` 语义前置——直接写临时副本执行校验，不合法拒收 SITE_003 语义但不落盘）→ WritePipeline 落盘 → reload。响应 data=`{siteId, baseMtime}`（新基线）。审计：site_source_saved（change，detail={size}）。
- **POST /sites/site/enable** / **POST /sites/site/disable**：req `{siteId}`。执行：D-16 序列化注释/还原该 server 块 → WritePipeline → reload；重复启用（已 enabled）幂等成功（D-16/I-06 实况语义）。响应 data=`{siteId, enabled}`（新投影值）。审计：site_enabled / site_disabled（change）。
- **GET /sites/site/remove-preview**（v3.0，D-24/D-25/D-26；admin）：query `{siteId}`。处理：I-08 寻址 → 聚合组（同文件同 server_name 全集的全部 server 块，含停用块）→ SiteOriginResolver → 按来源评估对应动作的全部前置（只读，不产生任何副作用；真正执行时服务端按同一函数重新校验，不信任预检）；根目录处理预检=本模块业务守卫（no_root / multiple_roots / shared_root / protected〔面板自身目录〕）→ 通过后调用 `TrashIntake.CheckTrashable`（file-manager 结构性校验，只读）。响应 data=`{siteId, origin(site_origin), legacy(boolean), siteType(site_type|null), sourceFile, serverNames[], action("delete"|"unmanage"——由 origin 决定), fileShared(boolean——配置文件内存在不属于本聚合组的 server 块), otherSites:[{siteId, serverNames[]}], root(string|null——聚合组内首个非空 root), rootTrashable(boolean——「同时把网站根目录移入回收站」能否勾选), rootTrashableReason(string|null——SITE_018 的 reason 码), rootTrashableCause(string|null——上游错误码 FILE_001/003/012/016 或 site_mgmt), rootTrashableMessage(string|null——面向用户的自然语言原因，可直接呈现), deployedCerts:[{certId, primaryDomain}]——满足统一判据任一条的 acme 证书：本站点任一 server 块的 ssl_cert 命中证书 storage_path，或证书 deploy_prev_refs 含本站点任一块 siteId 的键（与 site/unmanage 执行守卫同一判据、同一函数）, unmanageBlocked(boolean——deployedCerts 非空)}`。审计：—（查看类，未变更）。nginx 不可用不影响预检（纯读；CheckTrashable 亦只读）。
- **POST /sites/site/delete**（v3.0，D-25）：req `{siteId, trashRoot?: boolean（默认 false——true=同时把网站根目录移入文件管理的回收站）}`。校验（顺序即 D-25 编排第 (0) 步）：requireNginx（SITE_012）→ I-08 寻址（SITE_001/002）→ 聚合组 → origin=panel（否则 SITE_016 data{origin, expected:"panel", action:"delete"}）→ 文件独占（SITE_017 data.otherSites[]）→ trashRoot=true 时根目录处理预检（业务守卫 + CheckTrashable，不通过 → SITE_018 data{reason, cause, message}，整体不执行；**例外**：reason=not_exists〔根目录已不存在〕不作为拒绝——跳过根目录处理，data.rootTrashed=false 并在 warnings 以 kind=root_not_exists 告知）。执行（次序定稿，理由见 D-25）：removePipeline（SITE_013/SITE_003〔已自动恢复〕/SITE_012）→ 清除 deploy_prev_refs 键 → reload → （trashRoot=true 且 reload 成功）`TrashIntake.TrashDirectory` → 审计。响应 data=`{siteId, sourceFile, deletedBlockIds:string[], backupFile:string——删除前配置快照路径, releasedCerts:[{certId, primaryDomain}], reloaded:boolean, rootTrashed:boolean——网站根目录是否已移入回收站, trashId:int64|null——回收站条目标识（可在文件管理的回收站中按它找到）, trashOriginalPath:string|null, trashSize:int64|null, warnings:[{kind, message}]}`；warnings.kind ∈ root_trash_failed（移入回收站失败：目录仍在原位置 + 原因 + 可到文件管理手动处理）/ root_not_exists / root_trash_skipped（重载失败故未处理根目录）/ cert_ref_clear_failed。失败语义：SITE_003=配置已恢复、站点仍在、根目录与证书关系均未触动；SITE_004=配置已删除且不回滚、根目录未处理（仍在原位置），data=`{output, sourceFile, deletedBlockIds, backupFile, releasedCerts, rootTrashed:false, warnings}`（界面据此提示手动重载后再处理目录）；移入回收站失败不是错误码——站点删除成立，结果经 warnings 如实带出（不包装成整体失败，也不静默）。审计：site_deleted（change，detail={origin, legacy, sourceFile, blocks, trashRoot, rootTrashed, trashId, trashOriginalPath, reload:"ok"|"failed", releasedCerts, warnings}（trashOriginalPath 为固定字段：已移入时为入站真实路径，未移入时为 null）；配置删除事实成立即记，含重载失败路径）。file-manager 另记一条入站审计（source=site_mgmt），两条互为补充。**强确认为前端契约**（NModal 两段警示 + 输入主域名解锁，D4 定），服务端守卫=来源/文件独占/根目录处理预检三重校验。
- **POST /sites/site/unmanage**（v3.0，D-26）：req `{siteId}`。校验：I-08 寻址（SITE_001/002）→ 聚合组 → origin=existing（否则 SITE_016 data{origin, expected:"existing", action:"unmanage"}）→ 证书守卫（统一判据，与 remove-preview 的 deployedCerts 同一函数：任一块 ssl_cert 命中 acme 证书 storage_path，或任一 acme 证书的 deploy_prev_refs 含本站点块的键 → SITE_019 data.certs[]）。执行：INSERT OR IGNORE site_exclusion → 清除该站点各块的 deploy_prev_refs 键（统一判据下守卫通过即无键可清，此步为防御性操作；失败记日志不影响结果）。响应 data=`{siteId, sourceFile, serverNames[], exclusionId}`。不触达 nginx（nginx 不可用亦可执行）、不改文件、不 reload。审计：site_unmanaged（change，detail={sourceFile, serverNames}）。幂等：重复移出成功（同一 exclusionId）。
- **POST /sites/site/manage**（v3.0，D-26）：req `{id: integer}`（int64，site_exclusion.id，自 unmanagedItems[].id 取得）。执行：DELETE WHERE id=?。响应 data=`{id, restored:boolean}`（影响 0 行 → restored=false，幂等成功——记录已不存在即已是管理状态）。不触达 nginx。审计：site_managed（change，detail={id}；仅 restored=true 时记）。
- **POST /sites/site/security-headers**（v3.0，D-27）：req `{siteId, enabled:boolean}`。校验：I-08 寻址；enabled=true 时该 server 块须已启用 HTTPS（任一 listen 声明含 `ssl` 词元或存在 ssl_certificate 指令，否则 SITE_015 data.reason=no_https）；I-12/SITE_012、I-11 管线前置。执行（SecurityHeadersService）：读当前块内 add_header 状态 → enabled=true：对四项预设中「块内无同名」的项各插入预设（已有同名项记入 kept，不覆盖）；enabled=false：对「同名且取值==预设」的项整行移除（取值不同的记入 kept 保留）；零插入且零移除 → 不经管线、不 reload、不记审计，直接返回当前状态。有写回 → 序列化（I-09/I-10）→ WritePipeline（SITE_003/SITE_013）→ 审计 → reload（SITE_004 配置保留）。响应 data=`{siteId, enabled(写后状态——关闭后若 HSTS 为手工编写值被保留则仍为 true), applied:string[]——本次插入的头名, removed:string[]——本次移除的头名, kept:string[]——保留的头名}`。审计：site_security_headers_updated（change，detail={enabled, applied, removed, kept}）。停用中的站点（dormant 块）同样可开关；聚合条目的 80 与 443 块各自独立（按 siteId 作用一个 server 块）。
- **GET /sites/log/tail**：query `{siteId, type(site_log_type), lines?(默认 100，上限 1000)}`。处理：⚠️A15 路径解析链（server 块指令 → 默认路径回退）→ 仍缺失 SITE_011（D-07）；读取尾部 lines 行。响应 data=`{siteId, type, logPath, lines:[{ts?, text}], truncated}`（无时间戳行原样呈现）。审计：—（查看类）。
- **POST /sites/nginx/reload**：无 req。执行：nginx reload；成功 data=`{reloaded:true}`；失败 SITE_004（配置保留语义 D-05，data.output）。审计：nginx_reloaded（change；失败亦记，result=failure）。
- **GET /sites/php-pools/list**：实时解析本机 php-fpm pool（D-14）。响应 data=`{pools:[{name, socket}]}`；无 pool 返回空数组（FR-15 如实提示口径）。审计：—（查看类）。

**跨接口复用规则**：扫描与投影统一 SiteScanner/SiteProjector（D-01/D-03，list/detail/create 防重/引用推导共用同一扫描结果——单请求内一次扫描多次消费；v3.0：managedView 单一入口，I-15）；站点来源统一 SiteOriginResolver（D-24，list/detail/remove-preview/delete/unmanage 共用）；配置加载结论统一 IncludeDetector（D-22，list 的 coverage、item.loaded、create 与 OHS 写入目录择定、HTTP-01 候选限定共用同一请求内结论）；配置写回统一 WritePipeline（D-04/I-11，全部写接口与 cert/deploy/undeploy 共用；删除走 removePipeline）；移除前置校验统一 SiteRemoveService.assess（remove-preview 与 delete/unmanage 共用同一函数，预检只读、执行重校）；网站根目录移入回收站统一经 file-manager TrashIntake（CheckTrashable 预检 / TrashDirectory 执行，main 装配注入）；日志路径解析统一 LogTailService（⚠️A15/D-07）；审计统一 AuditService.Record（D-12）。

**幂等语义**：enable/disable 对已处目标态的站点幂等成功（实况即真，I-06）；update/proxy/source-save 重复提交=重复一次语义写回（终态一致，幂等）；create 重复提交报 SITE_005（如实，D-15）；reload 幂等（重复重载无副作用）；nginx -t 失败的写回已自动回滚（SITE_003），重试前需修正内容（回滚语义非幂等重放，操作者知情后重发）。**v3.0**：delete 重复提交报 SITE_002（站点已不存在，如实）；unmanage 重复提交幂等成功（INSERT OR IGNORE，同一 exclusionId）；manage 重复提交幂等成功（restored=false）；security-headers 开启/关闭均幂等（终态一致；零写回调用不记审计）；remove-preview 纯读幂等。防重复提交为前端在途态（P3 过程数据），非服务端一致性手段。

#### 4.2.5 领域事件与集成

无 MQ、无领域事件。「仓储契约」两分：**SQLite 侧**——site 本体无（零持久化，I-07；certificate 仓储见 4.1.5）；**v3.0 登记表仓储** `SiteExclusionRepository { InsertIgnore(ctx, e SiteExclusion) (id int64, existed bool, err error); Delete(ctx, id int64) (affected int64, err error); List(ctx) ([]SiteExclusion, err error); IsExcluded(ctx, sourceFile, serverNamesKey string) (bool) }`（store/sitemgmt，SQL 仅在该层）；**本机资源侧网关契约**（进程内适配层，非 SQL；nginxx 适配器承载，ADR-010）：

```
NginxGateway {
  ScanDirs(dirs) ([]ConfigFileSnapshot, error)        // 配置目录读取（D-01；文件清单+原文）
  Parse(source) (DirectiveTree, error)                // 词法解析 → 指令树（Raw 节点保留，R-07）
  ExtractSites(tree) ([]SiteSnapshot, error)          // server 块提取（D-02 定位；v3.0：注释分组遇面板标记行断组，I-17）
  Serialize(tree) (source, error)                     // 序列化写回源码（I-09 Raw 保全）
  TestConfig() (ok bool, errors []string, error)      // nginx -t（R-06 第三步）
  Reload() (output string, error)                     // 平滑重载（D-05）
}
SiteScanner 组合 ScanDirs+Parse+ExtractSites 完成导入管线（FR-04~06；v3.0 产出全量/在管双视图，I-14/I-15）；
WritePipeline 组合 快照 Copy→Serialize 定点替换→TestConfig→失败 Restore（R-06 四步 + CONF_BACKUP_KEEP 清理，D-04）
removePipeline(file) 组合 快照 Copy→RemoveFile→TestConfig→失败 Restore 快照（v3.0 删除形态，D-25；成功后清理最旧快照与 .origin-absent 标记）
PhpFpmGateway { ListPools() ([]{name, socket}, error) }   // pool 实况读取（D-14）

// v3.0 配置加载目录识别（adapter/nginxx；纯文件解析，不调用 nginx 二进制；文件系统可注入）
ConfFS {                                                 // 生产=OS 实现；测试=内存假 FS（无 nginx 实机可测）
  ReadFile(path) (string, error)
  Glob(pattern) ([]string, error)
  Stat(path) (FileInfo, error)
}
IncludeDetector {
  ResolveIncludes(fs ConfFS, mainConf string, opts ResolveOptions) (IncludeReport, error)
      // mainConf={conf_root}/nginx.conf；opts={MaxDepth:16, MaxFiles:512, FileSizeLimit:1MiB}
      // IncludeReport{Status: ok|partial|unknown, MainConf, Reason, Edges[]{Pattern, File, Line, Context[], Dir, Base, ResolvedFiles[], Err}, IncludedFiles{}}
  DirLoaded(report, dir) bool                            // ∃ 边 Dir==dir
  DirAcceptsNew(report, dir) bool                        // ∃ 边 Dir==dir ∧ Base 含通配符 ∧ Match(Base, WRITE_DIR_PROBE_NAME) ∧ Context 末位=="http"
  FileLoaded(report, file) bool                          // file ∈ IncludedFiles
  OtherLoadedDirs(report, conventionDirs) []string       // 非惯例目录、.conf、含顶层 server 块
}
ManagedWriteDir(ctx) (dir string, fallback bool, err error)
      // D-22 择定：Status=ok → 候选中按 SCAN_DIR_PRIORITY 取首个，空 → ErrNoWritableLoadedDir（SITE_020）；
      //            Status∈{partial,unknown} → 同式取候选，空 → FirstWritableDir()（回退，fallback=true）
      // OHS 对外：db-tools 落地块目录选择经此（db-tools landingConfPath 改调，替换其对 nginxx.FirstWritableDir 的直接调用；批2 已登记消费，无可用目录时由其映射 DBT_012）
```

约束：WritePipeline 为全部配置写入唯一放行口径（I-11；删除走 removePipeline，无旁路）；`nginx -t`/reload 经 nginx 二进制参数数组执行（R-08 全项目命令纪律）；round-trip 保真由样本集验收兜底（idea.md §6 M3）；IncludeDetector 只读、永不写主配置；网站根目录只经 file-manager TrashIntake 移入回收站（本模块不直接删除，I-18）且过 D-25 业务守卫。关联域调用（出站）：AuditService.Record（account-auth OHS，R-03，D-12）；无其他出站。**被调用契约（进程内 OHS，消费方经 main 装配注入）**：①sitesvc.CreateSite ← app-mgmt（S-61-04）/ docker-mgmt（S-62-05）建站联动；②ConfigWritePipeline.Apply/Remove ← db-tools（D-21）；③**ManagedWriteDir 与 IncludeDetector 结论 ← db-tools（落地块目录选择）/ panel-core（挑战注入候选限定）——v3.0 新增，批2 已登记消费**；④AcmeGateway ← panel-core（ADR-029）。**出站消费（v3.0，2026-11-30 用户裁决）**：file-manager TrashIntake（main 装配注入，接口定义在提供方 api-file-manager.md §4.3）。

### 4.3 dns_credential（聚合根，v2.0 新增，⚠️A20）

#### 4.3.1 领域模型

**表结构组合**：dns_credential 单表（凭据材料密文单列）。

**字段清单**：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 聚合根标识 |
| name | TEXT | NOT NULL | 显示名（≤64，AUTH_012 校验；不唯一——同名允许，id 寻址） |
| provider | TEXT | NOT NULL CHECK(in cloudflare,aliyun,dnspod) | dns_provider |
| credential_enc | BLOB | NOT NULL | 凭据材料密文（JSON 序列化后 AES-256-GCM；密钥 dns-cred.key 0600 独立文件，D-20——沿 database-mgmt CredentialVault 先例） |
| created_at / updated_at | DATETIME | NOT NULL | — |

**不变量**：I-D01 凭据材料明文仅内存态签发/续期解密，任何接口零回显（list/create 响应无 credential 字段；审计 detail 零材料）；I-D02 无状态机（存在即有效；校验态不缓存——有效性每次签发时经服务商 API 验证）；I-D03 删除引用警示不硬阻断（I-C01/C02 联动）。无子流程、无状态模型（4.3.2/4.3.3 N/A）；接口设计见 4.1.4 末三条（凭证接口归证书域呈现）。

#### 4.3.2/4.3.3 状态模型 / 子流程

无状态机（I-D02）、无子流程（domain-model.md 第四部分注）。

#### 4.3.4 领域事件与集成

无 MQ、无领域事件。仓储契约：`DnsCredentialRepository { Create, GetByID, List, Delete }`。关联域调用：CertAcmeService 签发/续期时 GetByID+解密（进程内直调，跨聚合编排见第 2 章）；外部 DNS 服务商 API 经 AcmeGateway DNS provider 分支（4.1.5）。

## 5. 模块清单汇总

### 5.1 对外服务清单（HTTP 接口）

| 服务（接口） | 消费方 | 契约要点 |
|-------------|--------|---------|
| GET /sites/site/list · GET /sites/site/detail | 前端网站管理页（两角色） | 实时扫描投影（D-01/I-06）；duplicates[] 呈现（D-03）；证书状态列实时推导（D-11）；v3.0：条目 +origin/legacy/siteType/loaded，list +coverage（配置加载目录检测结论，D-22）+unmanagedItems（已移出清单，D-26），detail +securityHeaders（D-27） |
| POST /sites/site/create | 前端网站管理页（admin） | 三模板（site_type）；D-15 防重；v3.0：写入目录按加载结论择定（D-22，SITE_020）+ 面板标记（D-24）；消重登记优先级不变（D-03）；v3.1：SITE_005 data.unmanaged 标识命中已移出管理的站点 |
| POST /sites/site/update · POST /sites/proxy/update | 前端网站管理页（admin） | 结构化/反代参数语义写回（I-09 Raw 保全）；经 WritePipeline（D-04）；M3 验收主场景 |
| GET /sites/site/source · POST /sites/site/source-save | 前端网站管理页（admin） | Monaco 源码编辑；baseMtime 乐观锁（D-06）；保存前自动 `nginx -t` |
| POST /sites/site/{enable,disable} | 前端网站管理页（admin） | 启停投影状态机（D-16；停用≠删除）；幂等 |
| GET /sites/site/remove-preview（v3.0） | 前端网站管理页（admin） | 移除预检：来源与可用动作 / 文件是否含其他站点 / 根目录可否移入回收站（业务守卫 + file-manager CheckTrashable）/ 将解除的证书部署（D-24~D-26）；只读，执行时重校 |
| POST /sites/site/delete（v3.0） | 前端网站管理页（admin） | 删除面板创建站点：removePipeline（快照→删→校验→失败恢复）+ 解除证书部署 + reload + 可选把根目录移入文件管理回收站（D-25；移入失败=删除成立 + 告警）；SITE_016/017/018 守卫 |
| POST /sites/site/unmanage · POST /sites/site/manage（v3.0） | 前端网站管理页（admin） | 移出管理（存量导入站点；登记 site_exclusion，不改文件不 reload；SITE_019 证书守卫）/ 重新纳入（幂等）（D-26） |
| POST /sites/site/security-headers（v3.0） | 前端网站管理页（admin） | 安全响应头开关：固定预设四项、仅 HTTPS 块可开启（SITE_015）、同名头不覆盖、关闭只移除面板预设项（D-27） |
| GET /sites/log/tail | 前端网站管理页（两角色） | site_log_type；⚠️A15 路径解析链（D-07）；100/1000 行 |
| POST /sites/nginx/reload | 前端网站管理页（admin） | 平滑 reload；失败保留配置+报错（D-05） |
| GET /sites/php-pools/list | 前端网站管理页（admin） | pool 候选实时读取（D-14） |
| GET /sites/cert/list | 前端网站管理页（两角色） | 状态读时推算（D-08）；引用站点推导（D-11）；v3.2：条目 +installedOnPanel（CertPanelInstalledResolver 指纹比对，消费 panel-core PanelCertFingerprinter） |
| POST /sites/cert/request | 前端网站管理页（admin） | ACME 签发（acme_challenge）；同步终态；D-10 防重；ACL 出站（D-09） |
| POST /sites/cert/{deploy,undeploy} | 前端网站管理页（admin） | 部署/恢复原引用（I-05/D-11）；经 WritePipeline |
| POST /sites/cert/retry-renewal | 前端网站管理页（admin） | renew_failed 手动重试（进入 4.1.3 通道） |
| POST /sites/cert/renew | 前端网站管理页（admin） | 手动立即续期/更新（v1.2，D-18：acme 来源 valid/expiring_soon/renew_failed；失败迁移分流；同步终态） |
| POST /sites/cert/replace | 前端网站管理页（admin） | imported 证书文件替换（v1.2，D-18：PEM 校验 CERT_008+备份原子写回+reload；读时刷新元数据） |
| POST /sites/cert/request（dns_01 分支，v2.0） | 前端网站管理页（admin） | DNS API 自动化签发（D-20：domains 手动/泛域名、凭证选择、自动 TXT、免 nginx 通路前置） |
| GET /sites/dns-credential/list · POST /sites/dns-credential/{create,delete} | 前端网站管理页（admin） | DNS 凭证管理（D-20：密文存储零回显、删除引用警示、readonly 全负空间） |
| POST /sites/cert/delete | 前端网站管理页（admin） | 引用守卫 CERT_005；acme 连带托管文件、imported 仅删行（I-04） |
| 自动续期任务（后台，非 HTTP） | —（系统调度） | 4.1.3 契约；结果写审计 cert_renewed（source=system） |
| 中间件 AuthRequired / CsrfGuard / RoleRequired | （复用） | account-auth 提供（3.1） |
| AuditService.Record | （出站调用） | 操作审计写入（R-03，D-12；certificate 侧同事务例外） |
| TrashIntake.CheckTrashable / TrashDirectory（进程内 OHS，v3.0 增量） | （出站调用；file-manager 提供，api-file-manager.md v1.2 §4.3） | 删除站点时把网站根目录移入回收站：预检（remove-preview）与执行（site/delete，reload 成功后）；DirPath=站点 root、Source=site_mgmt、SourceRef=站点主域名、Actor=发起者；trashId 记入 site_deleted 审计 detail |
| AcmeGateway + nginx 安全写回（进程内 OHS，非 HTTP，v1.1 增量） | panel-core（面板证书 ACME 签发/续期编排，ADR-029） | AcmeGateway Issue/Renew 通道复用（4.1.5，R-09 唯一外呼路径不旁路）；HTTP-01 挑战 location 临时注入/撤除经 WritePipeline 四步（R-06，4.2.5）；不新增独立 80 端口监听（存量服务器 80 已归 nginx） |
| **ConfigWritePipeline.Apply/Remove（进程内 OHS，非 HTTP，v2.8 增量）** | **db-tools（工具路径 location 注入/撤除，api-db-tools.md D-03）** | **R-06 四步管线泛化（D-21）：Apply(ctx,file,newContent,allowNew)/Remove(ctx,file)；db-tools 组合注入内容（工具 location+gate internal location+秘密文件 include），本模块提供管线语义；nginxx/PhpFpmGateway 共享适配层复用** |
| sitesvc.CreateSite（进程内 OHS，非 HTTP；v1.1 起既有，v3.0 登记） | app-mgmt（站点暴露联动 S-61-04）、docker-mgmt（应用建站 S-62-05） | 三模板反向代理建站（R-06 落盘，错误语义透传）；v3.0 起产物带面板标记、写入被 nginx 加载的目录，归面板创建站点；两模块不持久化站点引用 |
| **ManagedWriteDir / IncludeDetector 结论（进程内 OHS，非 HTTP，v3.0 增量）** | **db-tools（自动落地块 dougong-tools.conf 的目录选择）、panel-core（HTTP-01 验证入口注入候选限定）** | **同一加载结论源（D-22）**：写入目录=被 nginx 加载且可写的惯例目录（替换 db-tools 对 nginxx.FirstWritableDir 的直接调用；无可用目录时由消费方映射各自错误码并呈现原因）；文件是否被加载=IncludeDetector.IncludedFiles 判定（panel-core 候选 server 块须位于已加载文件）。**批2 已登记消费**（api-db-tools.md / api-panel-core.md） |
| **PanelCertRecordReader.GetForPanelInstall（进程内 OHS，非 HTTP，v3.2 增量）** | **panel-core（cert/deploy 证书行与材料只读读取，api-panel-core.md v3.4 5.1）** | **证书行实况（source/domains/状态推算）与 cert/key PEM 材料（acme=托管文件、imported=源站文件，只读不改写，I-04）；行不存在 → CERT_001（其 3.4 复用登记）；接口定义在本模块、main 装配注入；每调用实时读取** |
| **panel-core 面板证书接口（HTTP，前端证书页消费，v3.2 增量）** | **前端证书页「面板访问证书」卡与行操作（admin+readonly 可看；行操作 admin）** | 卡数据源=GET /panel/cert/status（来源 / 覆盖域名 certDomains / 有效期 / 域名是否相符 domainMismatch / bindDomain）+ GET /panel/config/detail（https 组：当前模式 / 启动时模式 bootMode / 待重启 restartPending）；行操作=POST /panel/cert/deploy（「安装到面板」）/ POST /panel/cert/detach（「从面板解除」）；**面板安装关系的解除不经 cert/undeploy**（CERT_006 面板场景订正，3.4）；页面只消费、不复制实现（D0 §4） |
本模块对外 OHS 服务契约：v1.1 AcmeGateway + nginx 安全写回向 panel-core（ADR-029）；v2.8 ConfigWritePipeline 泛化管线向 db-tools；**v3.0 建站能力登记（app-mgmt/docker-mgmt）+ 写入目录选择与加载结论供给（db-tools/panel-core）；v3.2 +PanelCertRecordReader（证书行与材料只读读取，panel-core cert/deploy 消费）**；被依赖登记见 1.5；其余潜在消费方（cron-backup 等）仍另行定义。

### 5.2 SQL 清单

| # | SQL | 场景 |
|---|-----|------|
| 1 | INSERT INTO certificate(...) | 签发落库（pending，同事务审计，D-12） |
| 2 | SELECT * FROM certificate WHERE id=? / 全表 | 详情/清单（D-08 推算输入） |
| 3 | SELECT * FROM certificate ORDER BY not_after ASC | 清单临期排序（cert/list） |
| 4 | UPDATE certificate SET status=?, last_error=?, not_before=?, not_after=?, issuer=?, updated_at=? WHERE id=? | 签发/续期终态落库（4.1.3/cert/request/retry-renewal） |
| 5 | UPDATE certificate SET deploy_prev_refs=? WHERE id=? | 部署原值快照 / undeploy 清键（D-11/I-05） |
| 6 | DELETE FROM certificate WHERE id=? | 删除（I-02 守卫后；同事务审计，D-12） |
| 7 | INSERT INTO dns_credential(name, provider, credential_enc, created_at, updated_at) VALUES(...) | 凭证创建（密文落库，同事务审计，v2.0/I-D01） |
| 8 | SELECT id, name, provider, created_at FROM dns_credential ORDER BY created_at DESC | 凭证清单（零回显形态，v2.0） |
| 9 | DELETE FROM dns_credential WHERE id=? | 凭证删除（引用警示后；密文随行删除，v2.0/I-C01） |
| 10 | INSERT OR IGNORE INTO site_exclusion(source_file, server_names, created_at) VALUES(?, ?, ?) | 移出管理（v3.0/D-26；UNIQUE 冲突即幂等成功） |
| 11 | DELETE FROM site_exclusion WHERE id=? | 重新纳入（v3.0/D-26；影响 0 行=幂等成功） |
| 12 | SELECT id, source_file, server_names, created_at FROM site_exclusion ORDER BY created_at DESC | 已移出清单（随 site/list 返回；同一次读取用于在管视图过滤，v3.0） |
| 13 | UPDATE certificate SET deploy_prev_refs=? WHERE id=? | 站点删除/移出管理时清除对应键（v3.0；复用既有 SetDeployPrevRef/ClearDeployPrevRef 通道，按站点各块 siteId 逐键清除） |

> v1.2 注：cert/replace（imported 文件替换）无 SQLite 写入——元数据按 D-08 读时从源站文件解析刷新不落库；审计按 D-12 文件系统侧口径（失败重试一次后日志兜底）。cert/renew 终态落库复用 SQL #4。
> v2.0 注（DNS-01，D-20）：SQL #7~9 为 dns_credential 聚合 CRUD；cert/request dns_01 分支 INSERT 复用 SQL #1（含 dns_credential_id 列）；续期复用 SQL #4。

### 5.3 DDL

```sql
CREATE TABLE IF NOT EXISTS certificate (
  id               INTEGER PRIMARY KEY AUTOINCREMENT,
  primary_domain   TEXT    NOT NULL,
  domains          TEXT    NOT NULL,            -- SAN 域名列表 JSON 数组
  issuer           TEXT    NOT NULL DEFAULT '',
  source           TEXT    NOT NULL CHECK (source IN ('acme','imported')),
  status           TEXT    NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','valid','expiring_soon','expired','renew_failed')),
  challenge        TEXT    CHECK (challenge IN ('http_01','tls_alpn')),          -- acme 来源必填（I-01，应用层校验）
  storage_path     TEXT,                                          -- acme 托管路径（⚠️A16）
  origin_path      TEXT,                                          -- imported 源站原路径（⚠️A16 不迁移）
  not_before       DATETIME,                                      -- acme 落库；imported 读时解析呈现（D-08）
  not_after        DATETIME,
  deploy_prev_refs TEXT,                                          -- 部署前引用快照 JSON map siteId→原 ssl_cert 值（D-11）
  dns_credential_id INTEGER,                                      -- v2.0：DNS 凭证引用（仅 challenge=dns_01 行非空，I-01/I-C01；迁移 009 加列）
  last_error       TEXT,                                          -- renew_failed 失败原因（FR-24）
  acme_account_ref TEXT,                                          -- ACME 账户标识（D-09；密钥在文件不入库）
  created_at       DATETIME NOT NULL,
  updated_at       DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_cert_not_after ON certificate(not_after);
CREATE INDEX IF NOT EXISTS idx_cert_source_status ON certificate(source, status);

-- v2.0 新增（⚠️A20/Gate 1 改判；迁移 009_site_mgmt_dns01.sql：certificate ALTER TABLE ADD COLUMN dns_credential_id + 本表 CREATE）
CREATE TABLE IF NOT EXISTS dns_credential (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  name           TEXT    NOT NULL,                 -- 显示名（≤64，不唯一，id 寻址）
  provider       TEXT    NOT NULL CHECK (provider IN ('cloudflare','aliyun','dnspod')),
  credential_enc BLOB    NOT NULL,                 -- 凭据材料密文（JSON→AES-256-GCM；密钥 dns-cred.key 0600，D-20）
  created_at     DATETIME NOT NULL,
  updated_at     DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_dns_cred_provider ON dns_credential(provider);

-- v3.0 新增（D-26；迁移 023_site_mgmt_site_exclusion.sql：CREATE TABLE IF NOT EXISTS，幂等、无数据迁移、无表重建）
CREATE TABLE IF NOT EXISTS site_exclusion (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  source_file   TEXT    NOT NULL,                 -- 被移出管理的站点配置文件绝对路径
  server_names  TEXT    NOT NULL,                 -- 归一化域名集合键（小写、排序、\x00 连接；与列表聚合键同构）
  created_at    DATETIME NOT NULL,                -- 移出时间（ISO-8601 UTC）
  UNIQUE(source_file, server_names)               -- 同一站点只登记一条（移出幂等的结构保证）
);
```

**迁移与升级测试要求（v3.0）**：

| 项 | 要求 |
|----|------|
| 迁移文件 | `backend/internal/store/migrations/023_site_mgmt_site_exclusion.sql`（编号取自 d0-clarification-v0.7-iteration-2026-11-30.md §4 对批1 的预分配；内容=上表 site_exclusion 的 CREATE TABLE IF NOT EXISTS，带文件头注释） |
| 迁移类型 | 纯建表（ADD/CREATE 型），无数据迁移、无表重建（自增序号不涉及） |
| 带数据升级测试 | 预置已迁移至 020 的库并写入 certificate（acme/imported 各一行，含 deploy_prev_refs）与 dns_credential 行 → 执行 Migrate → 断言：site_exclusion 表存在且列/UNIQUE 约束如 DDL；certificate / dns_credential 行数与逐字段内容不变；schema_migrations 含 `023_site_mgmt_site_exclusion`；重复执行 Migrate 幂等（不报错、版本行不重复） |
| 约束测试 | 同 (source_file, server_names) 二次 INSERT OR IGNORE 不报错且仍一行；INSERT（非 OR IGNORE）重复键报 UNIQUE 违例 |
| 迁移账本 | 未使用编号留空不复用（D0 §4）；本批次仅占用 023 |

## 6. 更新记录

### 6.1 变更记录

| 版本 | 日期 | 变更类型 | 变更摘要 | 目标节号 |
|------|------|---------|---------|---------|
| v1.0 | 2026-11-12 | initial | 首次生成：18 个 HTTP 接口（/sites/{site,proxy,log,nginx,cert,php-pools}/*，读=GET/写=POST；查看类 site/list·site/detail·cert/list·log/tail 两角色（D0 口径），全部写与编辑前置读取/建站候选 admin+CSRF）+ 1 表 DDL（certificate 本模块唯一持久化对象，deploy_prev_refs JSON 列承载部署原值快照）+ 4 个网关/服务契约（NginxGateway+WritePipeline 安全写入管线、AcmeGateway ACL（本项目首个外部系统防腐层，R-09 唯一外呼）、SiteScanner 实时扫描、PhpFpmGateway）+ 1 个后台子流程（自动续期任务，ADR-024 六状态机）+ 21 错误码（SITE_001~014 + CERT_001~007）+ 复用 account-auth 码族（AUTH_001/002/003/008）+ 8 枚举引用（本域 6 项 D2 已定稿 + panel_role/audit_action/audit_result 引用，无新增）+ 13 审计动作常量 + 16 项设计决策（D-01 实时扫描投影、D-02 siteId 路径#序号、D-03 消重/落点优先级、D-04 WritePipeline 强制管线+快照保留 20 份、D-05 reload 失败保留配置、D-06 baseMtime 乐观锁、D-07 日志尾部 100/1000、D-08 状态读时推算+imported 刷新、D-09 ACME 账户文件/CA 配置键/每日单次调度、D-10 同域名防重、D-11 引用实时推导+undeploy 恢复原值、D-12 审计事务边界、D-13 混合模式声明、D-14 pool 实时读、D-15 建站防重+nginx 空态、D-16 启停注释/还原实现）；关闭 prd-site-mgmt.md 待对齐-1~-10；无旧版对比 | — |
| v1.1 | 2026-11-16 | rule_added | 登记被依赖（ADR-029，panel-core 增量 D1 消费契约）：1.5 上下文映射新增 panel-core 被依赖行（AcmeGateway 4.1.5 + nginx 安全写回 4.2.5 复用，挑战 location 注入/撤除走 R-06）；5.1 新增「AcmeGateway + nginx 安全写回」进程内 OHS 服务行并订正尾注「无对外 OHS」声明；本模块 HTTP 接口/表/枚举/网关契约本体零变更 | 1.5、5.1 |
| v1.2 | 2026-11-16 | interface_added / interface_changed / rule_added | 增量（v0.1.2 用户反馈三项，输入 prd-site-mgmt.md v1.1/domain-model v1.18/D1 三文档 v1.1 ⚠️A18/A19）：**新增接口 2 个**（18→20）——POST /sites/cert/renew（手动立即续期，D-18：acme 来源 valid/expiring_soon/renew_failed，失败迁移分流 valid 保持 valid+last_error）与 POST /sites/cert/replace（imported 文件替换，D-18：CERT_008 PEM 校验+cert-backup 备份 5 份+原子写回 origin_path+reload，读时刷新无 SQL）；**接口变更 1 个**——site/list 响应 items 改聚合条目（D-17：同源文件同 server_name 全集聚合，listen 合并/enabled 任一/证书状态组内最优+blocks[] 子清单，顶层 siteId 移除、寻址经 blocks[].siteId，全部写接口与 detail 单块寻址不变）；**规则新增**——D-17 聚合投影、D-18 手动更新双通道、D-19 HTTP-01 挑战落点策略三级（root 直写→复用 location→临时注入兜底字节级复原）；4.1.3 子流程触发扩展手动入口；**错误码** CERT_002 说明扩展（来源守卫）+ CERT_008 新增（INVALID_CERT_PEM）；**常量** +CERT_BACKUP_KEEP=5/CERT_PEM_SIZE_LIMIT=1MiB；**审计动作码** +cert_manual_renewed/cert_replaced；枚举/DDL/网关契约零变更 | 1.3、3.3、3.4、4.1.3、4.1.4、4.2.4、5.1、5.2 |
| v2.0 | 2026-11-16 | interface_added / table_added / table_changed / enum_value_added / enum_added / rule_added / structural | DNS-01 增量（Gate 1 改判 P2，输入 prd v1.2/domain-model v1.20/D1 三文档 v1.2 ⚠️A20）：**新增接口 3 个**（20→23）——GET /sites/dns-credential/list、POST /sites/dns-credential/{create,delete}（admin 专属、密文存储零回显、删除引用警示）；**接口变更 1 个**——cert/request 扩展（siteId/domains 二选一+泛域名校验 CERT_010、dns_01 分支 dnsCredentialId 必填 CERT_009、免 nginx 通路前置）；**结构变更**——第 2 章跨聚合根设计启用（双聚合根：certificate+dns_credential；I-C01/C02 引用完整性）+ 4.3 dns_credential 聚合根节；**表变更**——certificate +dns_credential_id 列（迁移 009）+ dns_credential 表新增（credential_enc 密文列+dns-cred.key 独立密钥文件沿 CredentialVault 先例）；**枚举**——acme_challenge +dns_01（池同步）+ dns_provider 新增（cloudflare/aliyun/dnspod，池同步）；**规则**——D-20 DNS API 自动化（TXT 自动操作时序/清理失败不阻断/续期凭证复用/凭证缺失 last_error）；AcmeGateway +IssueDNS 契约；错误码 +CERT_009/010；动作码 +dns_credential_created/deleted；M1~M5 增量重跑通过（23 路径三段式） | 1.3、1.4、第 2 章、3.3、3.4、4.1.1、4.1.3、4.1.4、4.1.5、4.3、5.1、5.2、5.3 |
| v2.1 | 2026-11-17 | rule_changed | **CERT_003 接管语义修正**（服务器实测死路反馈：导入证书不能续签〔面板不持有签发账户〕→ 申请同域名 ACME 被 CERT_003 拦死 → 被站点引用又删不掉）：D-10/I-03 防重范围收窄为「**acme 源** active（有「更新证书」续签通道）+ 任意来源 **pending**（防双击）」；**imported 源 active 同域名集合放行=ACME 接管续期入口**，接管后两证共存（用户部署新证→解除部署→退役旧导入）；CERT_003 文案、cert/request 校验序、幂等语义同步；接口路径/表/枚举零变更（实现：certsvc 防重条件+findActiveByDomains 拦截优先，回归测试 TestCertRequestTakeoverImported） | 3.4（CERT_003）、D-10、I-03、4.1.4（request 校验）、6.3 |
| v2.7 | 2026-11-17 | rule_changed | **reload 坏 pid 文件回退**（实机：/run/nginx.pid 空 → `nginx -s reload` 与 systemd ExecReload 同败、master 存活 → 部署/续期新配置不生效）：nginxx.Reload 失败且输出为 pid 文件类错误时，经 systemctl MainPID → /proc cmdline 扫描解析 master PID 并 SIGHUP（Go 信号无 shell，R-08）；回退成功输出注明 pid，失败保留原错误（D-05 语义不变）；回归锁 TestIsPidFileErr/TestMasterPidFromProc | D-05、4.2.5 |
| v2.6 | 2026-11-17 | rule_changed | **存量纳管判重补全**（实机影子行 bug：部署 ACME 证书后站点 ssl_certificate 指向面板托管路径，importExistingCerts 判重集仅含 imported 行 OriginPath、不含各行 StoragePath → 托管证书被再导入为同到期日「存量导入」影子行）：判重集并入全部证书行 StoragePath（托管路径一律不纳管）；回归锁 TestImportSkipsManagedStoragePath；接口/错误码/枚举零变更 | 4.1.3、6.3 |
| v2.5 | 2026-11-17 | rule_changed | **挑战注入/复原后 reload nginx**（v0.1.4~v0.1.7 实机 404 最终根因：applyPipeline 按 D-05 不含 reload、挑战路径从不调用——运行中 nginx 永远看不到挑战 location）：注入写回成功后 reload（失败=复原+报错，不留半注入态）；cleanup 复原后 reload（best-effort 日志呈现）；单文件/dormant 与 v2.3 多文件路径均覆盖；E2E 断言 reload≥2。面板证书通道本就带 reload，仅 site-mgmt 挑战路径缺失。HTTP-01 五层至此全通 | D-19、4.1.4 |
| v2.4 | 2026-11-17 | rule_changed | **HTTP-01 webroot 迁出 0700 数据目录**（第二层根因：v2.3 注入修好后挑战文件仍不可达——webroot={dataDir}/acme-webroot 位于 0700 root 数据目录内，nginx worker（www-data/nginx）不可穿越→必然 403；RHEL SELinux 下 var_t 亦拒 httpd 读）：默认 webroot 迁至 **/var/www/dougong-acme**（Debian/RHEL 标准 httpd 内容目录、httpd_sys_content_t、certbot webroot 同族；MkdirAll 0755、挑战文件 0644）；三处派生同源收敛（acme.Gateway.WebrootDir / panel WithAcmeChannel / sitemgmt Options 默认）；sitemgmt Options.WebrootDir 保留测试注入；账户密钥/备份/证书仍留 0700 数据目录（安全面不变）。接口/错误码/枚举零变更 | D-19、4.1.5 |
| v2.3 | 2026-11-17 | rule_changed | **HTTP-01 跨文件+默认兜底注入修正**（二次实机 404：v2.2 仅覆盖 entry 单文件——①80/443 块分属不同 conf；②域名仅 443 在服、http 首跳落全局 `server_name _` catch-all 重定向块〔server_name 不匹配被 v2.2 跳过〕）：D-19 ③注入范围扩至全扫描跨文件全部匹配块；匹配块无 80 端口时追加注入 80 默认兜底块（default_server 优先/否则扫描序首个 80 块）并包裹其跳转；逐文件 R-06 写回、cleanup 逆序逐文件字节复原；复用判定同步全扫描。接口/错误码/枚举零变更（回归锁 TestCertRequestHTTP01CrossFile / TestCertRequestHTTP01DefaultCatchAll，onIssue 钩子快照注入态） | D-19、4.1.4 |
| v2.2 | 2026-11-17 | rule_changed | **HTTP-01 多块注入修正**（实机 LE 404：`Invalid response from https://…/.well-known/acme-challenge/…: 404`——存量站点常见 server 级 `return 301 https://…` 先于 location 匹配执行，挑战请求被整块重定向到 443 块、443 块无挑战入口）：D-19 三级策略③升级——注入目标从单块改为**同文件全部相关 server 块**（server_name 精确/泛域名匹配，80+443），并对相关块内 server 级跳转（return 301/302、rewrite … permanent\|redirect）临时包裹 `location / { 原跳转 }`（^~ 挑战 location 优先命中，其余路径语义不变）；②复用判定同步扩至全部相关块（acmeWebroot 一致）；cleanup 整文件字节级复原不变；接口/错误码/枚举零变更（实现：prepareChallengeBlocks 树变换 + wrapServerRedirect，回归测试 TestPrepareChallengeBlocks〔含幂等与无关块原样〕+ TestCertRequestHTTP01ServerLevelRedirect E2E；存量 HTTPS 在跑域名建议 dns_01） | D-19、4.1.4 |
| v2.8 | 2026-11-19 | rule_added（OHS 提供方登记） | db-tools 集成联动登记（api-db-tools.md v1.0 D-03/4.1.5 消费方，同轮提供方登记沿 v1.1 panel-core 先例）：D-21 ConfigWritePipeline 泛化 OHS（Apply/Remove，R-06 四步管线向 db-tools 工具路径 location 注入/撤除开放，注入内容归 db-tools 组合）；1.5 +db-tools 被依赖行；5.1 +ConfigWritePipeline OHS 行+尾注订正（末二行）；nginxx/PhpFpmGateway 共享适配层复用登记；**本模块 HTTP 接口/DDL/错误码/枚举零变更**（23 接口不变） | 1.3（D-21）、1.5、5.1 |
| v3.0 | 2026-11-30 | interface_added / interface_changed / table_added / enum_added / rule_added / structural | v0.7 迭代 D3（输入 prd-site-mgmt.md v1.4 FR-31~34 与增项 ⚠️A21~A24，D0 A1/A2/B1/C8，D1 三文档 v1.4）：**新增接口 5 个**（23→28）——GET /sites/site/remove-preview（移除预检，admin）、POST /sites/site/delete（删除面板创建站点）、POST /sites/site/unmanage（存量导入站点移出管理）、POST /sites/site/manage（重新纳入，幂等）、POST /sites/site/security-headers（安全响应头开关），均 admin 专属（remove-preview 入 readAdmin 组，其余入 write 组）；**接口变更 3 个**——site/list 响应条目 +origin/legacy/siteType/loaded、顶层 +coverage（include_coverage_status 等目录级检测结论）+unmanagedItems，nginx 不可用时 coverage 仍返回；site/detail +origin/legacy/siteType/loaded/securityHeaders；site/create 写入目录改由 D-22 择定（SITE_020）、模板首行面板标记、响应 +sourceDir。行为变更（路径/字段零变更）：cert/list·cert/delete 的引用推导只计在管站点（D-23/D-26，历史落地块影子行 referencedSites 变空）；cert/request http_01 候选限定已加载文件（D-19 修订）。**表新增**——site_exclusion（移出管理登记，迁移 023_site_mgmt_site_exclusion.sql，纯建表）；**枚举新增入池**——site_origin（panel/existing）、include_coverage_status（ok/partial/unknown）；**错误码** +SITE_015~020（SITE_NOT_HTTPS / SITE_ORIGIN_MISMATCH / SITE_FILE_SHARED / SITE_ROOT_NOT_REMOVABLE / SITE_CERT_DEPLOYED / NGINX_NO_WRITABLE_LOADED_DIR，模块累计 30 个）；**审计动作码** +site_deleted/site_unmanaged/site_managed/site_security_headers_updated；**常量** +SITE_MARKER_PREFIX / NON_SITE_CONF_NAMES / SECURITY_HEADERS / WRITE_DIR_PROBE_NAME / INCLUDE_MAX_DEPTH·MAX_FILES·FILE_SIZE_LIMIT / PROTECTED_ROOT_PATHS；**规则**——D-22 配置加载目录识别（IncludeDetector、ManagedWriteDir、保守行为、可注入可测试）、D-23 非站点配置文件排除、D-24 站点来源判定与面板标记（含旧版建站归类与 nginxx 注释分组加固 I-17）、D-25 站点删除管线（removePipeline + 三重守卫 + 根目录安全约束）、D-26 移出管理登记（全量/在管双视图 I-15）、D-27 安全响应头；D-03/D-04/D-16/D-19 修订；不变量 +I-13~I-17；领域服务 +SiteOriginResolver/IncludeDetector/ManagedWriteDir/SiteRemoveService/SecurityHeadersService；仓储 +SiteExclusionRepository；1.5 +app-mgmt/docker-mgmt 建站联动登记行、db-tools 与 panel-core 行扩 v3.0 契约；5.1 +5 HTTP 行与 2 OHS 行；5.2 +SQL #10~13；5.3 +site_exclusion DDL 与迁移升级测试要求；配置键零新增；接口规约行订正（go-vue3 已激活、项目既有契约优先）；1.2 边界翻转（DNS-01 已做、HSTS 与站点删除纳入）并登记 OUT-12~15；机械自检 M1/M2/M4/M5 通过（28 路径均为 `/sites/{resource}/{action}` 三段式，权限矩阵全覆盖，无占位符残留），**M3 条件通过**——既有枚举均在池，新增 site_origin / include_coverage_status 尚待主会话写入 04-business-enum.md（聚合文档）〔后续说明（Gate 1 订正，v3.1）：两项已入池（04-business-enum.md）；domain-model.md v1.30 已登记 site_exclusion 与 site 投影字段；输入行指针同步〕。**2026-11-30 用户裁决修订（不另升版本）**：site/delete 的网站根目录处理由直接删除改为移入文件管理回收站——消费 file-manager TrashIntake（1.5 +file-manager 消费行、3.2 依赖行、4.2.5 出站消费、5.1 +TrashIntake 行），remove-preview 接入 CheckTrashable（响应字段 rootRemovable/rootRemovableReason → rootTrashable/rootTrashableReason/rootTrashableCause/rootTrashableMessage），请求字段 deleteRoot → trashRoot，编排次序定稿（删配置 → 重载 → 移入回收站）与失败语义（移入失败=删除成立+告警；重载失败不移走根目录），SITE_018 改名 SITE_ROOT_NOT_TRASHABLE 并增加上游错误映射（shared_root / invalid_path / not_directory / cross_device），常量 PROTECTED_ROOT_PATHS → PANEL_OWNED_DIRS，不变量 +I-18；批2（D-22 写入目录选择 / D-23 名单测试锁定）与批3（建站联动产物带面板标记）跨模块登记回填为已登记 | 1.1、1.2、1.3、1.4、1.5、3.1、3.2、3.3、3.4、4.2.1、4.2.4、4.2.5、5.1 |
| v3.1 | 2026-11-30 | field_added / rule_changed | Gate 1 订正（05-reports/gate1-v07-site-mgmt-2026-11-30.md，主会话裁定）。**field_added**：SITE_005 响应 data 增 `unmanaged:boolean`（命中「已移出管理」站点时 true、此时 existingSiteId 为 null；D-15 同步）。**契约语义订正**：W-01——D-19 HTTP-01 候选仅加载结论 Status=ok 时限定为已加载文件，partial / unknown 不限定、沿既有择一规则（与 api-panel-core.md D-P15 同口径）；W-02——D-26 / remove-preview / unmanage：移出管理的预检（deployedCerts）与执行守卫（SITE_019）统一为同一判据「ssl_cert 命中 acme 证书 storage_path，或 deploy_prev_refs 含本站点键」；W-05——4.2.1 coverage.reason 补内容定义（服务端给出的自然语言原因，可直接呈现）。**补全**：I-04——SITE_015 data.reason 取值（no_https）、site/manage 入参 id 类型（integer/int64）、site_deleted 审计 detail 增 trashOriginalPath 固定字段。**订正**：W-03/W-04——过时状态词改为已入池 / 已同步（domain-model.md v1.30），输入行指针 v1.18 → v1.30。HTTP 接口路径集合零变更（28）；**代码对齐订正（不升版本，2026-12-01）**：①D-22 include 相对路径解析基准由「主配置所在目录」订正为「所在 include 文件的目录」（nginx 实际语义，A-SM21）、补嵌套 include 上下文继承规则（被 http{} include 的文件顶层视为 http 上下文，A-SM20）与 include 边数软上限 2048（A-SM26，3.4 +INCLUDE_MAX_EDGES 行）；②D-26/I-15 unmanage 寻址订正为全量视图（仅排除名单内非站点文件）——与「重复提交幂等成功」的字面冲突取幂等语义为准，越过滤仅限该动作（A-SM19）；接口/枚举/错误码零变更；错误码表 SITE_008/010/012、CERT_002~010 行说明列文案逐字对齐 errcode 现行消息（c9312a3 口径） | 1.3（D-15/D-19/D-26）、1.4 注、3.4、4.2.1、4.2.4、5.1、6.1 |
| v3.3 | 2026-12-15 | rule_added | fix 轮（用户确认：网站证书续期/替换后回写面板证书）：已安装到面板的证书（变更前指纹一致）在 cert/renew、cert/retry-renewal、自动续期、cert/replace 成功后，经 PanelCertMaterialSync 把新材料写入 panel_cert（https_mode 随来源联动，审计 panel_cert_updated，TLS 按连接热读）。指纹已变则跳过。回写失败不回滚网站证书操作。零新 HTTP 接口、零 DDL、零错误码。 | 4.1.3、4.1.4、1.5、6.1 |
| v3.2 | 2026-12-01 | field_added / rule_added | 面板证书生命周期增量（输入 d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md F3~F5、api-panel-core.md v3.4 D-P26）：**field_added**——GET /sites/cert/list 响应条目 +`installedOnPanel:boolean`（CertPanelInstalledResolver 逐行指纹〔证书 DER SHA-256〕与 panel-core 当前证书指纹比对；消费其 PanelCertFingerprinter OHS〔main 装配注入，单向依赖 site-mgmt→panel-core、与既有反向消费并存不构成包级循环〕；文件不可读如实 false；不新增持久化列、零 DDL 零迁移）；**OHS 提供方登记**——PanelCertRecordReader.GetForPanelInstall（panel-core cert/deploy 的证书行实况与 cert/key 材料只读读取，acme=托管文件 / imported=源站文件不动〔I-04〕；行不存在 → CERT_001，panel-core 3.4 复用登记；4.1.5/5.1/1.5）；**消费登记**——证书页「面板访问证书」卡（GET /panel/cert/status 扩展字段 + GET /panel/config/detail https 组）与行操作「安装到面板」（POST /panel/cert/deploy）「从面板解除」（POST /panel/cert/detach），1.5/5.1；**rule_changed**——CERT_006 面板场景订正注 + cert/undeploy v3.2 注（面板安装关系的解除不经按站点寻址的 cert/undeploy，修 D0 P4/R4 误用）；领域服务 +CertPanelInstalledResolver；HTTP 接口集合零变更（28）、错误码/枚举/DDL 零新增；**Gate 1 订正（不升版本，2026-12-01，05-reports/gate1-v070-panel-cert-2026-12-01.md）**：W-01 6.3 版本号规则改写为 env-mgmt/app-mgmt 同口径（additive 接口/字段新增升 MINOR、删除或改语义升 MAJOR、已发布版本不追溯重编——本轮 v3.2 升 MINOR 符合修订后规则） | 1.5、3.4（CERT_006）、4.1.1、4.1.4、4.1.5、5.1、6.1、6.3 |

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

语义化版本：vMAJOR.MINOR——**修订（Gate 1 W-01，2026-12-01，与 env-mgmt/app-mgmt 同口径）**：接口新增（additive，不破坏既有调用）升 MINOR；删除接口或改变既有语义（不兼容）升 MAJOR；字段/枚举/规则微调升 MINOR；已发布版本不追溯重编；本文档随模块迭代在 6.1 追加行。本轮 v3.1→v3.2 为 additive 字段（cert/list 条目 +installedOnPanel）与 OHS 登记，按修订后规则升 MINOR。

## 增量 v3.4（2026-12-19）：一键部署自动建站与 HTTPS 配套消费登记

> 依据 api-app-mgmt.md v1.7 增量 v1.7 与 d0-clarification-oneclick-2026-12-19.md。本节是权威增量；**零新 HTTP 接口 / 零字段 / 零 DDL / 零错误码 / 零枚举**。

- **消费方登记（§5.1）**：app-mgmt 一键部署（quickdeploy）调用本模块既有公开服务方法完成自动建站、HTTPS 复用与清理（adapter 位于 app-mgmt，不新增 site-mgmt HTTP/提供方法）：
  - 建站：CreateSite（type=reverse_proxy，serverNames=[domain]，listen=`80`，upstream=`127.0.0.1:<宿主机端口>`，websocket=true）——生成「面板创建」站点（origin=panel，可被既有删除守卫管理），失败错误透传后由 app-mgmt 映射 QD_010；
  - HTTPS（可选）：CertList 查找覆盖该域名且状态 valid / expiring_soon 的证书；找到→UpdateSite 补齐 `443 ssl` 监听 + CertDeploy 部署该证书；无可用证书→不报错（app-mgmt 返回 warning https_no_certificate 保持 HTTP）；证书申请不在部署流程内（仍由 SSL 证书页发起）；
  - 清理：DeleteSite（移除已部署应用时删除自动创建站点；站点已不存在由调用方视为已清理）；站点根目录为空（reverse_proxy 无 root）不涉回收站。
- **不变**：建站/证书全部既有校验与审计（site_created / cert_deployed / site_deleted）沿用；本模块不感知模板与具体应用；不新增证书自动签发调用。
