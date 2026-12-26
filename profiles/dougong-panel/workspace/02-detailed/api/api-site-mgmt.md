# 斗拱面板 网站管理（site-mgmt）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v3.7 |
| 状态 | 稳定（v3.6 增量中 ⚠️A26~A29 ~~设计默认、待用户复核~~ **用户 2026-12-21 已确认**〔ADR-041〕；v3.5 ⚠️A25 用户 2026-12-21 已确认） |
| 最后更新 | 2026-12-25（**v3.7 migration 跨模块契约登记（B.2-3，Gate 1 W-05 用户拍板 2026-12-25）**：nginx 纳管来源登记 OHS（`NginxAdoptionSourceRegistry`）；零新 HTTP 接口 / 零 DDL / 零迁移 / 零错误码 / 零枚举变更；6.1 +v3.7 行；详见文末增量 v3.7）；2026-12-21（**Gate 1 订正，不升版本（B4 W-10 权限口径）**：证书导出（含私钥）由「仅管理员」明确为**仅内置 admin** 专属——归保留权限 `site.cert_export`（权限目录 38 键 / 7 保留权限，自定义角色不可获授、不受 site.manage 影响；用户 2026-12-21 裁定）；D-32 / D-37 / 3.3 权限矩阵 / 4.1.4 接口表与详情 / 5.1 服务表 / 增量 v3.6 §A·B·C 同步；6.1 +Gate 1 订正行）；2026-12-21（**Gate 1 订正，不升版本**：W-03 capability 键统一 tls/ocsp；W-05 Apache/Caddy 生效改为经既有 SysdGateway.RestartUnit 重启（WebServerAdapter.Reload→Restart，连接短暂中断；graceful reload 列二期），3.2 补 SysdGateway.RestartUnit 依赖行；I-02 4.2.1 补 v3.6 领域服务；I-04 `site/detail.tls` 非 nginx 或非 HTTPS 恒为 null；I-09 AUTH_012 补 v3.6 字段示例；设计默认确认（用户 2026-12-21 已确认）；6.1 更新记录 +Gate 1 订正行）；2026-12-21（v3.6 v0.8.1 B3 增量：证书导出 / 安全响应头逐项自定义（修订）/ TLS 版本与加密套件 / OCSP 装订 / 多 Web 服务器适配（Apache/Caddy）/ 未加载配置块迁移——新增 3 个 HTTP 接口（GET /sites/cert/export、POST /sites/site/tls、POST /sites/site/migrate-config），接口 33→36；site/list·detail·create·security-headers·cert/deploy·cert/undeploy 等 additive 扩展；错误码 +SITE_027~032、+CERT_011（模块 36→43）；枚举 +web_server / tls_protocol / tls_cipher_preset；审计 +4 码；D-32~D-37；零 DDL / 零迁移；详见文末增量 v3.6）；2026-12-21（**Gate 1 订正，不升版本**：v0.8.1 B2 PHP-FPM pool 管理与站点 PHP 版本切换（prd-site-mgmt.md v1.5 4.11 节 FR-35~39 / ⚠️A25，d0-clarification-v081-2026-12-20.md §1.1 第 4 项 / §3「PHP 多版本」；设计默认待用户复核）——①interface_added×5：GET /sites/php-pools/detail、POST /sites/php-pools/{create,update,delete}、POST /sites/site/php-switch（接口 28→33）；②interface_changed：php-pools/list 由 admin 放开为两角色并扩为按版本分组的完整清单（条目 +phpVersion / managed / file / user / group / pm / 引用站点，query +phpVersion?）；site/create +phpVersion?；site/list·detail 条目 +phpVersion / phpPool（读时推导自 fastcgi_pass，detail 另 +phpCustom / phpInconsistent）；③错误码 +SITE_021~026（PHP_POOL_NOT_MANAGED / PHP_POOL_IN_USE / PHP_POOL_CONFIG_INVALID / PHP_POOL_RELOAD_FAILED / PHP_VERSION_UNAVAILABLE / SITE_NOT_PHP；pool 不存在复用既有 SITE_009；模块 30→36）；审计 +php_pool_created / php_pool_updated / php_pool_deleted / site_php_switched；④rule_added D-28~D-31（pool 配置文件即事实源 / 站点 PHP 版本切换 / PhpVersionUsage 读契约 / 权限审计边界），D-14 修订（rule_changed：pool 管理纳入，OUT-7 翻转）；⑤PhpFpmGateway 契约扩展（按版本列池 / 读写 pool 文件 / 配置检测 / 服务重启经 SysdGateway）+ 消费 env-mgmt PHP 版本清单读契约 + 提供 PhpVersionUsage 读契约（env-mgmt 卸载守卫消费）；零 DDL、零迁移、零枚举。权威增量见文末「增量 v3.5」。）；2026-12-19（v3.4 rule_added：一键部署自动建站与 HTTPS 配套消费登记——app-mgmt quickdeploy 复用既有 CreateSite/UpdateSite/CertList/CertDeploy/DeleteSite，零新 HTTP/字段/DDL/错误码/枚举；详见增量 v3.4）；2026-12-15（v3.3 rule_added：已安装到面板的网站证书在续期或替换成功后，按变更前指纹回写 panel_cert，失败不回滚网站证书操作）；2026-12-01（v3.2 面板证书生命周期增量，输入 d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md F3~F5：field_added——GET /sites/cert/list 响应条目 +`installedOnPanel:boolean`（按证书指纹〔DER SHA-256〕与 panel-core 当前证书指纹比对，消费 panel-core 进程内 OHS PanelCertFingerprinter，不新增持久化列）；**OHS 登记**：本模块向 panel-core 提供 PanelCertRecordReader（证书行与材料只读读取，cert/deploy 消费，1.5/5.1）；**消费登记**：证书页「面板访问证书」卡与行内「安装到面板 / 从面板解除」消费 panel-core cert/status·config/detail·cert/deploy·cert/detach（1.5/5.1）；CERT_006 面板场景订正注（面板安装关系的解除不经按站点寻址的 cert/undeploy）；v3.1 及此前见更新记录） |
| 输入 | **prd-site-mgmt.md v1.6（v3.6 增量输入：4.12 节 FR-40~46 证书导出 / 安全头逐项自定义（FR-34 修订）/ TLS 与 OCSP / 多 Web 服务器适配 / 未加载配置块迁移、⚠️A26~A29 设计默认、待对齐-12〔D3 关闭〕；完备性 G 5/5、T 适用 8/8、N 4/4）、domain-model.md v1.35、d0-clarification-v081-2026-12-20.md §1.1 第 8 项 / §3「Apache/Caddy」、D1 三文档（BA/AA v1.6、FL v1.7，⚠️A26~A29）、ADR-041（原设计默认，用户 2026-12-21 已确认）、代码实况（internal/service/sitemgmt/{sechdrs,include,projector,remove}.go、internal/adapter/nginxx/include.go）**；prd-site-mgmt.md v1.5（v3.5 增量输入：prd-site-mgmt.md v1.4（v0.7 迭代增量 FR-31~34 与 FR-06/07/08/09/13/14~17/20/25/26 增项 ⚠️A21~A24；v1.2 Gate 1 改判 DNS-01 纳入 ⚠️A20；v1.1 ⚠️A18/A19）、domain-model.md v1.30（site 投影字段 origin / legacy / siteType / loaded / securityHeaders 与登记表 site_exclusion〔迁移 023〕已登记）、d0-clarification-site-mgmt.md、d0-clarification-v0.7-iteration-2026-11-30.md（A1/A2/B1/C8）、**d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md（v0.7.0 补发增量 F3~F5：证书安装到面板 / 从面板解除 / 证书页「面板访问证书」卡与 installedOnPanel）**、api-panel-core.md v3.4（D-P26：cert/status 扩展字段 / cert/deploy / cert/detach / 指纹供给 PanelCertFingerprinter / config/detail https 组）、D1 三文档（BA/AA v1.4、FL v1.5）；v1.0 基线输入见变更记录 |
| 接口规约 | 技术栈 go-vue3（backend-02-api-conventions）；**项目既有契约优先**——本模块自 v1.0 起沿用 `/sites/{resource}/{action}` 三段式（无 `/api/v1` 前缀）、读 GET / 写 POST、包络字段 `message`（与栈规约 `msg` 的差异为项目级既定偏差，全模块一致，不在本轮变更）；认证=HttpOnly Cookie 会话 + CSRF token（R-02，复用 account-auth）；鉴权=RBAC 两角色边界矩阵（ADR-018）；安全写入=R-06 四步强制前置（本模块核心约束） |

## 1. 模块设计概述

### 1.1 业务背景及目标

网站管理是斗拱面板的核心卖点模块（M3，材料明示工作量最大）：存量 nginx 站点不重装、不重建——扫描惯例配置目录解析为结构化站点对象（R-15），面板内结构化与源码双模式编辑后经固定安全流程写回原文件（R-06 备份→修改→`nginx -t`→失败自动回滚；R-07 Raw 原文保留；R-16 其余站点零影响），并提供三模板建站、站点启停/日志/重载与证书全生命周期治理（ACME HTTP-01/TLS-ALPN 经 ACL 申请、部署、自动续期、存量识别导入，ADR-024 六状态机）。round-trip 保真是全部写回能力的共同前提（样本集 ≥ 20 为验收硬项，idea.md §6 M3）。服务对象：管理员（admin）与只读用户（readonly）——readonly 查看站点列表/详情、证书清单与日志尾部（D0 口径 + ADR-018）。v3.0（v0.7 迭代）补齐四块：**配置加载目录识别**（面板写入的配置必须被 nginx 实际加载——识别主配置 include 链、只写被加载且可写的目录、未加载即提示）、**站点生命周期终点动作**（面板创建站点删除 / 存量导入站点移出管理与重新纳入，以配置文件首部面板标记区分来源）、**站点安全加固**（按 server 块开关预设安全响应头）、**存量证书识别只认站点**（面板自有配置块不进站点列表、不参与证书识别）。**v3.5（v0.8.1 B2，⚠️A25）**：PHP-FPM pool 纳入管理（pool 配置文件即事实源：按版本查看 / 新建 / 编辑 / 删除，经安全写入与该版本服务重启生效）与站点 PHP 版本切换（改写 fastcgi_pass，站点 PHP 版本 / pool 读时推导）；PHP 版本本体的安装 / 卸载归 env-mgmt（api-env-mgmt.md v1.11），两域经进程内读契约协作。**v3.6（v0.8.1 B3，ADR-041 设计默认）**：证书导出（ZIP：fullchain/privkey/meta，security 审计）；安全响应头由固定预设整组开关升级为四项逐项开关 + 自定义取值；TLS 传输安全（TLS 协议版本/加密套件 + OCSP 装订，仅 nginx HTTPS 站点）；抽象 Web 服务器适配层支持 Apache/Caddy（首批仅面板创建站点：静态/反向代理创建、启停、反代参数、证书部署/解除、删除、校验重启（服务重启经既有 SysdGateway.RestartUnit，连接短暂中断；graceful reload 列二期）；存量 nginx 不迁移）；未加载 nginx 配置块一键迁移到已加载目录（单站点独占文件、失败移回、站点标识与证书部署前引用键重映射）。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | 存量扫描导入（扫描→指令树解析→server 块提取→写回落点登记）、配置加载目录识别（主配置 include 链逐层展开，写入目录择定与未加载提示）、安全写入管线（R-06 四步+R-16 隔离，含删除形态）、site 列表/详情/结构化编辑/源码编辑、三模板建站（带面板标记、写入被加载目录）、站点删除（面板创建）/ 移出管理与重新纳入（存量导入）、安全响应头开关、站点启停/日志尾部/重载、证书签发（ACME HTTP-01/TLS-ALPN/DNS-01）/部署/解除/自动续期/手动重试/清单/删除、DNS 凭证管理；v3.5：PHP-FPM pool 管理（清单 / 新建 / 编辑 / 删除——pool 配置文件即事实源，经安全写入与该版本服务重启生效）与站点 PHP 版本切换（改写 fastcgi_pass；站点 PHP 版本 / pool 读时推导）；**v3.6：证书导出（§4.1.4）、安全响应头逐项自定义（§4.2.4 security-headers 扩展）、TLS 版本与加密套件 / OCSP 装订（§4.2.4 site/tls）、多 Web 服务器适配（Apache/Caddy 首批，§4.2.4/4.2.5）、未加载配置块迁移（§4.2.4 site/migrate-config）** |
| 本模块不做（接口边界） | ① ~~Apache/Caddy 等 web server、多 nginx 实例——D0 OUT~~ **v3.6 部分翻转**：Apache/Caddy 首批支持面板创建站点（静态/反向代理创建、启停、反代参数、证书部署/解除、删除、校验重启，D-35）；仍不做——存量 Apache/Caddy 站点解析导入、Apache/Caddy 的 PHP-FPM 模板/源码编辑/基本信息编辑/日志尾部/安全头·TLS·OCSP 自定义/配置迁移、跨后端迁移与后端切换（存量 nginx 不迁移）；多 nginx 实例仍不做；② 全局主配置（nginx.conf 等）编辑——⚠️A17 不提供入口；面板不自动修改主配置、不代为补写 include（未加载时只提示，OUT-12）；**v3.6：Apache/Caddy 主配置同样不改写**；③ ~~已落在未加载目录的站点/面板自有配置块「一键迁移」——本轮不做~~ **v3.6 部分翻转**：nginx 站点配置（单站点独占文件）未加载配置块迁移纳入（§4.2.4 site/migrate-config，D-36）；面板自有配置块迁移仍不做（归 db-tools 后续）；④ ~~安全响应头逐项自定义、TLS 版本与加密套件、OCSP 装订——不做~~ **v3.6 移入**（D-33/D-34；仍不做任意自定义响应头、TLSv1.0/1.1 旧协议、TLS1.3 套件自定义）；⑤ 存量导入站点的删除、面板创建站点的移出管理、删除的异步任务化、网站根目录不经回收站的直接彻底删除——不做（OUT-15；来源决定唯一动作；根目录只经 file-manager TrashIntake 移入回收站）；⑥ PHP 安装 / 多版本供给、pool 对应版本的 php.ini 编辑——归 env-mgmt（OUT-7 翻转 pool 管理自 v3.5 纳入；PHP 版本安装 / 卸载与各版本 php.ini 仍归 env-mgmt）；⑨（v3.5）pool 级任意 INI 键编辑、存量 pool 导入、TCP 监听 pool、graceful reload（二期）、PHP 版本安装与卸载——不做；**⑩（v3.6）证书导出不含面板访问证书（归 panel-core 另行评估）、导出模板不可定制**；⑦ 认证/鉴权/审计本体——复用 account-auth 中间件与 AuditService.Record（仅声明依赖）；⑧ 站点页面外壳与导航——归 panel-core。（~~DNS-01 通配符证书、HSTS/安全头面板——二期~~：DNS-01 自 v2.0 已做〔D-20，路由 /sites/dns-credential/*，迁移 009〕；HSTS/安全头自 v3.0 纳入〔D-27〕；站点删除自 v3.0 纳入〔D-25〕） |
| 与存储的关系 | SQLite 单文件（与 account-auth 同库）；certificate 单表（5.3，本模块唯一持久化聚合对象）+ dns_credential（v2.0）+ **site_exclusion 移出管理登记表（v3.0，迁移 023；仅登记「不管理」的例外，无状态机）**；site 为配置文件实时投影不落库（D2 判定零站点台账不变；站点来源/加载标记/安全响应头/TLS/OCSP/webServer 状态均读时推导）；v3.5：PHP-FPM pool 为配置文件实时投影不落库（`/etc/php/{X.Y}/fpm/pool.d/*.conf` 即事实源，零 pool 台账）；pool 配置快照目录 `{面板数据目录}/pool.backup/` 为机制存储载体；**v3.6：零 DDL 零迁移**（site 投影新增字段与 webServers[] 均读时推导；证书导出只读；未加载迁移仅移动配置文件并更新 certificate.deploy_prev_refs 既有 JSON 列）** |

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
| D-14 | **PHP-FPM pool 候选清单每次请求实时读取**（解析本机 php-fpm 配置的 pool 名与 socket），无缓存、不落库；~~不做 pool 管理（OUT-7）~~ **v3.5 修订（⚠️A25，rule_changed）**：pool 清单由「建站候选的只读过程数据」升级为按 PHP 版本分组的完整投影（条目 +phpVersion / managed / file / user / group / pm / listen / 引用站点；按版本目录 `/etc/php/{X.Y}/fpm/pool.d/` 分组，同名 pool 跨版本不再去重——各版本独立），查看面放开两角色；**pool 的创建 / 编辑 / 删除纳入本模块（OUT-7 翻转，D-28）**——「不做 pool 管理」自 v3.5 失效 | 候选清单为下拉选项过程数据（P4，PRD 第九部分）；file-manager D-14 同口径。**v3.5**：pool 管理是「配置文件即事实源」哲学的自然延伸——与 site 同为可读写投影（存量只读、面板创建的经安全写入管线管理），零台账口径不变 |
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
| D-28 | **PHP-FPM pool 管理：配置文件即事实源（v3.5，⚠️A25，ADR-038 设计默认）**：①**对象与标识**：投影实体 php_fpm_pool，标识 = (phpVersion, pool 名)；pool 名取 `[pool]` 段名（约定与文件名去 `.conf` 一致；不一致时以段名为准并如实标注）；读取范围 = 已装 PHP 版本（经 env-mgmt PHP 版本清单读契约）的 `/etc/php/{X.Y}/fpm/pool.d/*.conf` + 既有解析根（RHEL 单版本布局 `/etc/php-fpm.d` 只读呈现、phpVersion=null、managed=false）；**零 pool 台账**（面板外增删 pool 自动反映）。②**面板标记与来源**：面板创建的 pool 文件首行固定 `; dougong: pool php=<X.Y>`（PHP 配置以 `;` 为注释符，区别于 nginx 的 `#`）；managed ⇔ 首行标记存在且版本一致；**存量 pool（无标记）只读呈现，不提供编辑 / 删除，不做导入**；pool 名 `www` 为保留名（各版本自带默认 pool，归 env-mgmt 常用设置页编辑）。③**表单管理的键集（编译期常量 POOL_MANAGED_KEYS，编辑只替换这些键，文件内其余行原样保留）**：`user` / `group` / `pm` / `pm.max_children` / `pm.start_servers` / `pm.min_spare_servers` / `pm.max_spare_servers` / `pm.max_requests` / `pm.process_idle_timeout` / `listen`（固定 socket 路径）/ `listen.owner` / `listen.group` / `listen.mode`（固定 0660）/ `php_admin_value[upload_max_filesize]` / `php_admin_value[post_max_size]` / `php_admin_value[memory_limit]` / `php_admin_value[max_execution_time]`。④**校验（R-14）**：pool 名匹配 `POOL_NAME_PATTERN`（`^[a-z0-9][a-z0-9_-]{0,31}$`）且 ≠ `www`；所属 PHP 版本已装（未装 → SITE_023 data.reason=pool_dir_missing 或 SITE_025，不代为创建）；运行用户 / 组默认 `www-data`，须为系统已存在用户 / 组（os/user、os/group 查询；缺失 → AUTH_012 field=user / group）；pm ∈ {static, dynamic, ondemand}；进程数为 1~10000 整数，dynamic 须 `pm.min_spare_servers ≤ pm.start_servers ≤ pm.max_spare_servers ≤ pm.max_children`（不满足 → AUTH_012 field 指明越界项），ondemand 须 `pm.process_idle_timeout`（≥1s，不写进程数键）；限额：upload_max_filesize / post_max_size / memory_limit 为 `<整数>K\|M\|G`（memory_limit 另接受 -1），且 post_max_size ≥ upload_max_filesize（否则 AUTH_012 field=postMaxSize）；max_execution_time 为 0~86400 整数。⑤**新建**：`{pool.d}/{name}.conf` 不存在（同名文件已存在 → AUTH_012 field=name）；按模板写入（键序固定：`; dougong: pool php=<X.Y>` → `[name]` → user/group → listen/listen.owner/listen.group/listen.mode → pm 组 → php_admin_value 限额组）→ 检测 → 重启该版本服务。⑥**编辑**：仅 managed（存量 → SITE_021 PHP_POOL_NOT_MANAGED）；只替换表单管理的键（已有键原位改值、缺键按模板键序补入、pm 模式切换时移除不适用键）。⑦**删除**：仅 managed（存量 → SITE_021）；**引用守卫**——全量扫描任一 fastcgi_pass 指向该 pool 的 listen 值（含已移出管理站点与面板自有配置块）→ SITE_022 data.sites[]；删文件 → 检测 → 重启。⑧**安全写入 poolPipeline（R-06 四步同构）**：快照 `{面板数据目录}/pool.backup/{phpVersion}/{pool}.{unixnano}.conf`（POOL_BACKUP_KEEP=20，写前快照失败 → SITE_023 data.reason=backup_failed，未写入）→ 原子写（同目录临时文件 + rename，文件 0644）→ `php-fpm{X.Y} -t`（二进制定位 `/usr/sbin/php-fpm{X.Y}`，缺席 → SITE_023 data.reason=test_binary_missing，恢复快照）→ 失败恢复写前快照并报 **SITE_023**（data.errors[] 检测输出尾部 + data.diff）→ `RestartUnit(php{X.Y}-fpm.service)`（SysdGateway 复用；**服务未运行不启动**——配置在下次启动生效，响应 serviceRestarted=false；重启失败 **SITE_024** 配置保留，与 SITE_004 nginx reload 失败同语义）；**graceful reload 列为二期**（SysdGateway 现无 ReloadUnit）→ 审计。⑨**服务重启影响面**：重启该版本 php-fpm 会中断该版本全部 pool 在途请求（保存前明示，属前端确认契约） | PRD FR-36~39、⚠️A25；与 site「配置文件唯一事实源、零台账、R-06 安全写入」同一哲学；表单键集只开放常用参数（其余键留给环境管理的配置文件编辑或服务器手动处理）；存量 pool 只读——面板不接管来源不明的配置（与存量站点「移出管理」保守取向同源）；不 autoremove / 不自动装版本：写操作只动 pool 文件与被选版本的服务 |
| D-29 | **站点 PHP 版本切换与读时推导（v3.5，⚠️A25）**：①**读时推导（单一事实源 fastcgi_pass，面板不另存一份）**：SiteProjector 对每个 server 块收集全部 `fastcgi_pass` 值（去 `unix:` 前缀）→ 与实况 pool 清单按 listen 值精确匹配 → `phpVersion` / `phpPool`；未匹配但符合约定形态 `FASTCGI_SOCKET_PATTERN`（`/run/php/php{X.Y}-fpm.sock` 或 `/run/php/php{X.Y}-fpm-{pool}.sock`）→ 按形态推导得 phpVersion / phpPool 且 `poolMissing=true`（pool 已不存在，如实标注）；其余 → 三字段 null、`phpCustom=true`（「自定义」，界面不提供一键切换）；块内多个 PHP 处理 location 推导结论不一致 → `phpInconsistent=true`（呈现「自定义」，不提供一键切换）；无 fastcgi_pass → 非 PHP 站点。list 聚合条目取组内首个 PHP 处理块的推导值；detail 为 siteId 所指块。②**切换接口 `POST /sites/site/php-switch`**（admin+CSRF）：req `{siteId, pool, phpVersion?}`——phpVersion 缺省时按 pool 名在实况清单中唯一确定（跨多版本同名且未指定 → AUTH_012 field=phpVersion）；校验：I-08 寻址（SITE_001/002）→ nginx 可用（SITE_012）→ 该块存在 PHP 处理 location（否则 **SITE_026 SITE_NOT_PHP**）→ 目标 pool 存在（**SITE_009**，pool 不存在语义复用既有码）→ 目标 PHP 版本已装（经 env-mgmt 版本清单读契约；未装 → **SITE_025 PHP_VERSION_UNAVAILABLE**，不自动安装，提示到环境管理安装）→ WritePipeline 前置（SITE_013）；执行：改写该 server 块内**全部** fastcgi_pass 指令值为目标 pool 的 listen 值（原值为 `unix:` 前缀形态则写 `unix:<listen>`，否则写裸 `<listen>`——保留原写法）→ WritePipeline（R-06 四步）→ reload（D-05）→ 审计；响应 data=`{siteId, phpVersion, pool, fastcgiPass, changedLocations:int, serviceRunning:boolean\|null, warnings:[]}`；**目标版本服务未运行带提示放行**（warnings 含 `service_not_running`，不自动启动）。③**作用范围**：按 siteId 作用一个 server 块——聚合条目的 80 / 443 块各自独立（与 security-headers 同口径，前端逐块调用）；停用站点（dormant 块）同样可切换（editTarget 双形态）。④**site/create（type=php_fpm）**：req +`phpVersion?`——poolName 在清单中唯一确定版本时缺省可省；跨多版本同名且未指定 → AUTH_012 field=phpVersion；fastcgi_pass 绑定目标 pool 的 listen 值（既有 D-14 绑定口径） | PRD FR-35、FR-08/FR-09 增项、FR-15 增项、⚠️A25；版本 / pool 以 fastcgi_pass 为唯一事实源——面板不存站点-版本关系表（零 DDL、零漂移）；切换改全部 PHP location（同一站点不允许半新半旧）；目标版本未装 / 服务未运行不自动处置——面板不替用户安装或启动服务（与环境保存「不因保存而启动服务」D-25 同口径） |
| D-30 | **两条进程内读契约（v3.5，⚠️A25）**：①**PhpVersionUsage（提供，env-mgmt 消费）**——`VersionInUse(ctx, phpVersion string) (inUse bool, sites []string, err error)`（接口定义在消费方 env-mgmt，api-env-mgmt.md 4.1.5 / v1.11；本模块 Service 以编译期断言满足，main 装配注入）：事实源 = **全量扫描** nginx 配置（含已移出管理的站点与面板自有配置块，不含非站点配置文件的站点提取但含其 fastcgi_pass 读取）的 fastcgi_pass 推导结论；inUse ⇔ 存在任一 server 块推导 phpVersion == 入参（含约定形态推导的 poolMissing 情形——socket 指向即视为在用）；sites = 命中站点的主域名清单（去重，面板自有配置块记其文件名）；扫描失败 → err（调用方保守按在用拒绝）；不缓存、每调用实时扫描；Go 包依赖方向为单向 site-mgmt → env-mgmt（本轮新增，两域此前互不 import，无环）。②**PHP 版本清单（消费，env-mgmt 提供）**——`PhpVersionSource.InstalledPhpVersions(ctx) → {versions []string（升序）, default string, multiVersionSupported bool}`（提供方登记 api-env-mgmt.md v1.11 5.1；读取失败 → 版本相关接口如实失败 SITE_025 语义，不虚构已装版本）：站点 PHP 版本切换的目标版本下拉 / pool 归属版本校验 / site/create 的 phpVersion 校验数据源；不持对方聚合根 ID（env 域无被本域引用的聚合根 ID） | 与 PanelUsageGateway（env-mgmt 消费 app-mgmt/db-tools）同构的「消费方定义接口、main 装配注入」纪律；包依赖方向单向 site-mgmt → env-mgmt，两个方向都落在同一条包依赖上（env 定义接口、site 实现其一并消费其环境实况读契约），不构成包级循环；全量扫描（含已移出管理站点）——卸载版本后已移出站点同样会断，保守计入 |
| D-32 | **证书导出（v3.6，⚠️A29）**：`GET /sites/cert/export?certId=`（**仅内置 admin**——保留权限 `site.cert_export`，自定义角色不可获授、不受 site.manage 影响，用户 2026-12-21 裁定 W-10；GET 流式）；前置：证书存在（CERT_001）；材料定位沿用 `panelInstallMaterialPaths` 口径——acme=storage_path + 配对 `certKeyPathOf(storage_path)`；imported=origin_path 证书 + 扫描引用该证书的站点配置 `ssl_certificate_key`（与面板「已安装到面板」材料读取同源）；**写流前**读取证书与私钥全文（各 ≤ `CERT_MATERIAL_SIZE_LIMIT=1MiB`，含私钥）；任一不可定位/不可读 → **CERT_011 CERT_EXPORT_UNAVAILABLE**（data.reason ∈ acme_material_missing / imported_key_missing / read_failed；不输出半套材料、不写响应头）；ZIP（archive/zip，存储方式 Deflate，无加密）成员固定：`fullchain.pem`（原样证书链）、`privkey.pem`（原样私钥）、`meta.json`（`{id, primaryDomain, domains, issuer, source, challenge, notBefore, notAfter, exportedAt}`——不含证书/私钥正文）；响应头 `Content-Type: application/zip`、`Content-Disposition: attachment; filename="<规范化主域名>-cert-bundle.zip"`；校验通过后先记 security 审计再写流（开流后写入错误记运行日志，不改状态）；不改变证书状态/引用关系；面板访问证书不走本接口（OUT-25） | ⚠️A29 设计默认（用户 2026-12-21 已确认）；数据取出（security 审计）；**权限边界：导出含私钥，仅内置 admin（保留权限 site.cert_export），不随 site.manage 授予自定义角色**；材料缺失明确拒绝（不输出半套）；材料上限防滥用；不新增持久化列/表 |
| D-33 | **安全响应头逐项自定义（v3.6，⚠️A27，修订 D-27）**：①请求扩展 `POST /sites/site/security-headers`：`{siteId, enabled?, items?}`——`items` 与 `enabled` 互斥（同时提供或均不提供 → AUTH_012 field=items/exceptions）；**legacy 模式**（仅 `enabled:boolean`）保持 v3.0 行为（固定四项预设整组开启：补齐缺失、已有同名不覆盖；关闭：移除取值等于预设的项）；**items 模式**（全量期望集）`items:[{name, value, enabled}]`：name 必须 ∈ `SECURITY_HEADER_NAMES`〔Strict-Transport-Security / X-Content-Type-Options / X-Frame-Options / Referrer-Policy，不区分大小写归一为规范名，重复 name 拒绝〕；value 非空 ≤ `SECURITY_HEADER_VALUE_MAX=256` 且不含控制字符/CR/LF；按头名白名单校验：HSTS `^max-age=[0-9]+(\s*;\s*includeSubDomains)?(\s*;\s*preload)?$`、X-Content-Type-Options ∈ {nosniff}、X-Frame-Options ∈ {DENY, SAMEORIGIN}、Referrer-Policy ∈ 8 值白名单；非法 → AUTH_012 field=items[i].value/name；②**写入形态**：面板形态行固定 `add_header <name> "<value>" always`（3 参数：名、带引号值、always）；逐项处理：enabled=true 且块内有面板形态行 → 值不同则原位改（记 updated）/相同不动；无面板形态行但有非面板形态同名行（任意其他 args 形态）→ 不覆盖、计入 kept、不另插入；全无 → 在块体首部插入（记 applied）；enabled=false 且有面板形态行 → 整行移除（记 removed）；仅有非面板形态同名行 → 保留计入 kept；③**HTTPS 前置**：仅 `enabled=true` 的 HSTS 项要求 server 块已启用 HTTPS（listen 含 ssl 或存在 ssl_certificate），否则 SITE_015 data.reason=no_https（其余三项不要求 HTTPS）；④零变更（applied/updated/removed 均为空）→ 不经管线、不 reload、不记审计，直接返回；有变更 → WritePipeline（R-06）+ reload（SITE_003/SITE_004/SITE_013）+ 审计 `site_security_headers_updated`（detail={mode, enabled[], applied[], updated[], removed[], kept[]}）；⑤响应 data=`{siteId, enabled(写后 HSTS 状态，兼容), items:[{name, value, enabled, managed}], applied[], updated[], removed[], kept[]}`；`site/detail.securityHeaders` 扩 `items[]`（每项 enabled=块内存在同名 add_header；managed=该行是面板形态〔3 参数且第三参为 always〕；value=该行取值〔去引号〕或 null）；状态读时推导零存储；停用块（dormant）同样可配置；**仅 nginx**（其他后端 SITE_029 capability=security_headers） | ⚠️A27 设计默认；legacy 请求兼容；手工同名行不覆盖（接管不破坏）；零变更幂等不审计；仅四项安全响应头不开放任意头 |
| D-34 | **TLS 传输安全：TLS 版本/加密套件 + OCSP 装订（v3.6，⚠️A27）**：①`POST /sites/site/tls`（admin+CSRF）req `{siteId, protocols?, cipherPreset?, cipherString?, ocspStapling?}`（至少一项，否则 AUTH_012）；统一校验：I-08 寻址（SITE_001/002）→ 站点后端为 nginx（否则 SITE_029 capability=tls 或 ocsp）→ nginx 可用（SITE_012）→ server 块已启用 HTTPS（否则 SITE_027 data.reason=no_https）；②**protocols**：数组 ⊆ `TLS_PROTOCOL_VALUES={tls12,tls13}`、非空、无重复（AUTH_012 field=protocols）；映射 `TLS_PROTOCOL_TOKENS`：tls12→`TLSv1.2`、tls13→`TLSv1.3`，按 tls12 在前固定序写 `ssl_protocols TLSv1.2 TLSv1.3;`（单指令，span 定点替换/插入）；③**cipherPreset** ∈ `TLS_CIPHER_PRESETS` = default \| modern \| intermediate \| custom；`custom` 时 `cipherString` 必填且匹配 `TLS_CIPHER_STRING_PATTERN ^[A-Za-z0-9:_\-!+.,= ]{1,512}$`（不含 `;`/引号/换行）；非 custom 时不得传非空 cipherString（AUTH_012 field=cipherString）；预设字符串常量：modern=`ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-ECDSA-CHACHA20-POLY1305:ECDHE-RSA-CHACHA20-POLY1305`；intermediate=`ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-ECDSA-CHACHA20-POLY1305:ECDHE-RSA-CHACHA20-POLY1305:DHE-RSA-AES128-GCM-SHA256:DHE-RSA-AES256-GCM-SHA384`；default=移除既有 `ssl_ciphers` 指令（跟随 nginx 默认）；其余写 `ssl_ciphers "<字符串>";`；TLS1.3 套件跟随 OpenSSL 默认不单独配置；④**ocspStapling:boolean**：开启前置（SITE_028 data.reason）：块存在 `ssl_certificate`（否则 no_certificate）→ 该路径文件可读且 PEM 可解析出 ≥2 张证书（缺/不可读/不可解析 cert_unreadable；链不足 2 certificate → chain_incomplete）→ 块内已有 `resolver` 指令，或读取 `/etc/resolv.conf` 的 `nameserver` 行得到 ≥1 个合法 IPv4/IPv6（否则 no_resolver）；开启写入/确保（span 定点）：`ssl_stapling on;`、`ssl_stapling_verify on;`、`ssl_trusted_certificate <ssl_certificate 值>;`，块内无 resolver 时补 `resolver <nameservers 空格分隔> valid=300s;`（`OCSP_RESOLVER_VALID=300s`）；关闭仅移除 `ssl_stapling` 与 `ssl_stapling_verify` 两行（保留 trusted_certificate 与 resolver）；⑤零变更不写回（幂等）；有变更经 span 序列化（Raw 保全）→ WritePipeline（R-06）→ reload（D-05）；⑥响应 data=`{siteId, tls:TlsState}`；**TlsState**（`site/detail.tls` 同形状）`{supported:boolean(仅 nginx), https:boolean, protocols:[tls_protocol], protocolsSource:"panel"\|"config"\|"default", cipherPreset:"default"\|"modern"\|"intermediate"\|"custom"\|"config", cipherString:string\|null, ocspStapling:{enabled:boolean, verify:boolean, trustedCertificate:string\|null, resolverConfigured:boolean}}`（`site/detail.tls` 仅 nginx 且已启用 HTTPS 时返回该对象，非 nginx 或非 HTTPS 站点恒为 null；`POST /sites/site/tls` 仅 nginx HTTPS 可调用，响应恒为该对象）；状态全部读时自 server 块指令推导（无存储）；dormant 块同样可配置；审计 `site_tls_updated`（detail={siteId, protocols?, cipherPreset?, changed}) / `site_ocsp_updated`（detail={siteId, enabled, changed}）；仅 nginx | ⚠️A27 设计默认；仅 TLSv1.2/1.3；套件白名单；OCSP 前置与 resolver 来源明确；关闭保留手工 trust/resolver 行；状态读时推导 |
| D-35 | **多 Web 服务器适配：抽象 `WebServerAdapter` + 能力矩阵（v3.6，⚠️A26）**：①**后端列表** `WEB_SERVER_TYPES={nginx,apache,caddy}`（枚举 web_server）；每后端能力布尔集 `WEB_SERVER_CAPABILITIES = {create, static, reverse_proxy, php_fpm, enable_disable, proxy_update, cert_deploy, delete, source_edit, basic_edit, log_tail, security_headers, tls, ocsp, migrate, reload}`：nginx 全 true；apache/caddy：create/static/reverse_proxy/enable_disable/proxy_update/cert_deploy/delete/reload=true，其余（php_fpm/source_edit/basic_edit/log_tail/security_headers/tls/ocsp/migrate）=false（能力键 `reload` 语义为经既有 SysdGateway.RestartUnit 重启后端服务，连接会短暂中断；graceful reload 列二期——SysdGateway 无 ReloadUnit）；②**探测**：每请求随 `site/list` 实时探测（不缓存）：可执行文件存在/可执行（`sites.nginx_bin` 默认 `nginx`；`sites.apache_bin` 默认自动探测 `apache2ctl`/`apachectl`/`httpd`；`sites.caddy_bin` 默认 `caddy`）与配置根目录存在/可写/是否被其主配置加载面板片段目录（`sites.nginx` 用既有 `sites.conf_root` 默认 `/etc/nginx`；`sites.apache_conf_root` 默认自动探测 `/etc/apache2`（Debian）或 `/etc/httpd`（RHEL）；`sites.caddy_conf_root` 默认 `/etc/caddy`）；产出 `webServers:[{type, available:boolean, reason:string\|null, version:string\|null, configRoot:string\|null, capabilities:{...}}]`（nginx 不可用时 `nginxAvailable=false` 与既有语义一致；`available=false` 时 reason 说明：binary_missing / config_root_missing / fragment_dir_not_included / etc.）；③**站点后端归属**：`SiteItem.webServer`（nginx/apache/caddy）与 `SiteDetail` 同；由适配器扫描/创建得出，**不可修改**（无切换接口）；Apache/Caddy 适配器仅扫描/管理其面板片段目录内带面板标记 `# dougong: site ...` 的站点文件（单站点独占；不解析存量配置）；④**操作分派与守卫**：所有站点写/读操作先解析站点后端（I-08 后）：nginx 走既有 NginxGateway/WritePipeline 行为零变化；Apache/Caddy 走各自适配器（配置模板写回、`apachectl configtest` / `httpd -t`、`caddy validate --config <Caddyfile> --adapter caddyfile`，失败自动恢复写前快照；重启经既有 SysdGateway.RestartUnit（参数数组，R-08）重启 `apache2` / `httpd` / `caddy` 服务，连接会短暂中断；graceful reload 列二期——SysdGateway 无 ReloadUnit）；后端不支持的能力 → **SITE_029 WEB_SERVER_CAPABILITY_UNSUPPORTED**（data={backend, capability, message}）；请求/使用不可用后端建站 → **SITE_030 WEB_SERVER_UNAVAILABLE**（data={backend, reason}）；⑤**建站** `POST /sites/site/create` req +`webServer?`（默认 nginx；unknown → AUTH_012 field=webServer；不可用 → SITE_030；模板不支持 → SITE_029 capability=php_fpm 等）；Apache/Caddy 站点文件写入其适配器面板片段目录（Apache Debian `sites-enabled/dougong-{domain}.conf` / RHEL `conf.d/dougong-{domain}.conf`；Caddy `conf.d/dougong-{domain}.caddy`——布局常量 `APACHE_SITE_FILE_TEMPLATE` / `CADDY_SITE_FILE_TEMPLATE`，发行版差异为实现期联网核对项）；响应 +`webServer`；⑥**建站防重** SITE_005 跨全部在管后端全量扫描统一判定（命中已移出管理：`unmanaged=true`；data +`webServer` 命中站点所属后端）；⑦**不改写任何主配置**；主配置未包含面板片段目录的 Apache/Caddy 视为 `available=false`（reason=fragment_dir_not_included）或 create=false；⑧**证书部署/解除** `cert/deploy` / `cert/undeploy` 按站点后端分派（Apache/Caddy 适配器写证书路径引用并校验后重启（RestartUnit）；`deploy_prev_refs` 语义与恢复一致；cert/list `referencedSites` 条目 +`webServer`）；⑨**删除**：Apache/Caddy 面板创建站点可删（适配器删除其站点文件 + 校验后重启 + 解除证书部署；根目录可选移入回收站沿用 D-25 业务守卫，root 由适配器投影提供）；⑩**适配器端口**（§4.2.5）`WebServerAdapter` + `WebServerRegistry`；nginx 适配器封装既有 NginxGateway；Apache/Caddy 适配器新增；⑪**不迁移存量 nginx**：无跨后端搬运/改写接口；旧 nginx 站点 `webServer=nginx` 恒不变 | ⚠️A26 设计默认；适配层隔离格式/命令差异；能力位守卫统一错误码；Apache/Caddy 首批范围最小可用；布局/命令实现期联网核对 |
| D-36 | **未加载配置块迁移（v3.6，⚠️A28）**：`POST /sites/site/migrate-config`（admin+CSRF）req `{siteId}`：①校验顺序：I-08 寻址（SITE_001/002）→ 站点后端 nginx（否则 SITE_031 reason=unsupported_backend data.otherBackend）→ nginx 可用（SITE_012）→ 加载结论 `coverage.status=ok`（否则 SITE_031 reason=coverage_not_ok data.coverageStatus）→ 站点当前 `loaded=false`（否则 reason=already_loaded）→ 源文件非面板自有配置块（否则 reason=panel_owned）→ 文件独占（该来源文件内全部 server 块均属本站点聚合组，否则 SITE_031 reason=file_shared data.otherSites[]）→ 目标目录：`ManagedWriteDir` 在 status=ok 下返回候选目录（无候选 → reason=no_writable_dir data.mainConf/dirs）；targetDir ≠ sourceDir（否则 reason=same_dir）；目标文件名：优先原文件名，若 `nginxx.DirAcceptsFile(report, targetDir, baseName)` 为否则改用 `dougong-{规范化主域名}.conf`（若该名仍不被接受 → reason=no_writable_dir）；目标文件已存在 → reason=target_exists data.toFile；②执行：写前快照源文件至 `conf.backup/{原基名}/{unixnano}.conf`（失败 SITE_013）→ 移动文件（rename；跨设备 EXDEV 回退「临时文件复制到目标目录 + 原子改名 + 删除源」；失败恢复快照并 SITE_032 reason=move_failed）→ `nginx -t`（失败：把文件移回原路径；移回成功 → 恢复原位置 + SITE_003 data.errors/diff；移回失败 → SITE_032 reason=rollback_failed data{fromFile,toFile}）→ **重映射证书 `deploy_prev_refs`**：对 certificate 全表逐行，将 map 中键 `oldFile#i` 改为 `newFile#i`（i 为同序号，文件内容未变故序号一致；逐行 UPDATE deploy_prev_refs；失败不阻断，warnings += `cert_ref_remap_failed`）→ pruneBackups（沿用 D-04）→ reload（失败保留新位置 + SITE_004 语义 data{output, oldSiteId, newSiteId, fromFile, toFile, targetDir, backupFile, reloaded:false}）→ 审计 `site_config_migrated`；③响应（成功）data=`{oldSiteId, newSiteId, mappings:[{oldSiteId, newSiteId}], fromFile, toFile, targetDir, backupFile, reloaded:boolean, warnings:[{kind, message}]}`（mappings 为聚合组内全部块旧→新标识，按序号升序）；④迁移后站点 `loaded=true`（新文件在被加载集合内）；origin/legacy/siteType 由文件内容与文件名不变而保持（若改名仍符合面板命名不影响 panel 来源判定；存量导入文件改名后仍存量导入）；源文件内容字节不变（R-16）；⑤并发：迁移操作对源/目标文件加进程内路径锁；迁移后旧 siteId 不再可用（列表刷新后按新 siteId 寻址）；第二次迁移 → SITE_031 reason=already_loaded | ⚠️A28 设计默认；仅单站点独占文件；失败移回不丢配置；siteId 变化须同步证书部署前引用键；面板不改主配置 |
| D-37 | **权限、审计与边界（v3.6）**：①**权限**：`GET /sites/cert/export` 为**仅内置 admin** 专属（保留权限 `site.cert_export`——含私钥数据取出，自定义角色不可获授、不受 site.manage 影响，用户 2026-12-21 裁定 W-10；readonly ✗ AUTH_008）；`POST /sites/site/tls`、`POST /sites/site/migrate-config` 均 admin 专属（readonly ✗ AUTH_008）；`site/list`、`site/detail`、`cert/list` 新增字段与 `webServers[]` 两角色可看；`security-headers` 维持 admin；②**审计动作码 +4**（登记 api-account-auth.md §3.4 字典 v2.11）：`cert_exported`（**category=security**，object_type=certificate，object_id=certId，detail={primaryDomain, source, format:"zip", includesKey:true}）、`site_tls_updated`（change，object_type=site，detail={siteId, protocols?, cipherPreset?, changed:boolean}）、`site_ocsp_updated`（change，detail={siteId, enabled, changed:boolean}）、`site_config_migrated`（change，detail={oldSiteId, newSiteId, fromFile, toFile, reloaded}）；`site_security_headers_updated` detail 扩 `{mode, enabled[], applied[], updated[], removed[], kept[]}`；`site_created` / `site_deleted` / `cert_deployed` / `cert_undeployed` detail 增 `webServer`（非 nginx 时）；③**零 DDL / 零迁移 / 零新聚合根**；④**边界**：不修改任何主配置；存量 nginx 站点不迁移、后端不可切换；Apache/Caddy 不解析存量配置；面板访问证书导出不在本模块 | 与既有 D-12 审计事务边界一致（文件系统侧降级）；数据取出记 security；能力位守卫统一；无跨模块 OHS 新增 |
| D-31 | **权限、审计与边界（v3.5）**：①**权限**：php-pools/list 与 php-pools/detail 两角色可看（pool 清单由「建站候选」升为查看面——v1.0 起「随写接口 admin」的限定随 v3.5 放开，ADR-018 全可看；readonly 只读呈现 pool 清单与配置文件内容）；php-pools/create·update·delete 与 site/php-switch 为写接口 admin+CSRF（readonly 越界 AUTH_008）；②**审计动作码 +4**（category=change）：`php_pool_created` / `php_pool_updated`（detail={phpVersion, pool, changed[]}）/ `php_pool_deleted`（detail={phpVersion, pool}）/ `site_php_switched`（detail={siteId, from:{phpVersion, pool}, to:{phpVersion, pool}}）——object_type=php_fpm_pool / site；detail 不含配置文件全文；登记 api-account-auth.md §3.4 字典（v2.10）；③**零 DDL 零迁移零枚举**：pool 快照目录 `{面板数据目录}/pool.backup/` 为机制存储载体（沿 conf.backup 先例），pool 进程管理模式与 managed 为编译期取值 / 布尔不入池；④**边界**：版本未装不自动安装（SITE_025）、服务未运行不自动启动（warnings 放行）、存量 pool 只读、不做 TCP 监听 / 进程级主配置编辑 | PRD FR-35~39、T1a、N2；与 D-04（R-06 无旁路）/ D-12（文件系统侧审计降级口径）/ D-16（dormant 双形态）同族纪律 |

### 1.4 领域对象总览

| 聚合根 | 域内对象/值对象 | 子流程 | 关联领域对象 |
|--------|---------------|--------|-------------|
| certificate（主数据类子形态：数据生命周期状态机，非流程流转） | site（实体，配置文件实时投影不落库；v3.0 投影字段增 origin / legacy / siteType / loaded / securityHeaders——均读时推导）、反代上游 upstream（值对象，site 内嵌）、Raw 未识别指令块（值对象，site 内嵌）、写回落点映射（值对象，随 site 派生） | 自动续期任务（每日调度，4.1.3） | 无（ACME CA / DNS 服务商 API 为外部系统经 ACL 对接非业务域聚合引用；证书⇄站点为域内引用实时推导，D-11；证书⇄DNS 凭证为**域内跨聚合引用**，第 2 章） |
| dns_credential（主数据类，v2.0 新增：无状态机，存在即有效） | DNS 凭据材料（值对象，密文列整体加密，provider 三形态） | 无 | 无（DNS 服务商 API 经 ACL；被 certificate 域内引用——第 2 章不变量） |
| —（无聚合根守门的登记表，v3.0 新增） | site_exclusion（移出管理例外登记：值记录集合，无状态机，迁移 023；D-26）——零站点台账口径不变，本表只记「不管理」的例外 | 无 | 无 |
| —（v3.5：+投影实体 php_fpm_pool，零聚合根零表） | **php_fpm_pool（v3.5，pool 配置文件实时投影：标识 = (phpVersion, pool 名)，managed=面板首行标记；存量只读；D-28）**——与 site 同构的「配置文件即事实源」投影实体，零 pool 台账 | 无（pool 写入为同步机制链路 poolPipeline，无独立生命周期状态；D-28 ⑧） | 无（消费 env-mgmt PHP 版本清单读契约、向 env-mgmt 提供 PhpVersionUsage 读契约——均进程内，不持对方聚合根 ID） |

无领域事件与 MQ（单机单体 R-09；审计为进程内 OHS 出站调用，D-12）。**v3.5**：零新聚合根 / 零 DDL / 零枚举——新增投影实体 php_fpm_pool（A1-A4 全不通过，与 site 同构判定，domain-model.md v1.34）；site +phpVersion / phpPool 读时推导字段（单一事实源 fastcgi_pass，面板不另存）；提供 PhpVersionUsage、消费 env-mgmt PHP 版本清单两条进程内读契约（D-30）；无关联领域对象。**v3.6**：零新聚合根 / 零 DDL / 零迁移——site 投影 +webServer / +tls / securityHeaders.items[]（均读时推导）、列表级 +webServers[]（检测态）；证书导出为 certificate 聚合数据取出动作；未加载迁移为 site 投影动作语义扩展（siteId 随文件路径变化 + certificate.deploy_prev_refs 键重映射）；Web 服务器适配层为 adapter 层技术资产（D-35）；无新增关联领域对象。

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
| nginx / php-fpm（本机系统组件） | 数据源与动作通道 | nginxx 适配器（ADR-010 自研核心资产）承载指令树解析/序列化与 `nginx -t`/reload 通道（NginxGateway，4.2.5）；php-fpm pool 实况读取（PhpFpmGateway，D-14）；**v3.5：phpfpm 适配器扩展承载 pool 配置文件读写（按版本目录 /etc/php/{X.Y}/fpm/pool.d/、首行面板标记、表单管理键替换）与 `php-fpm{X.Y} -t` 配置检测（R-08 字面量参数数组）；pool 变更后的服务重启经 service-mgmt SysdGateway 共享适配层（RestartUnit php{X.Y}-fpm.service，进程内适配器共享非模块调用）**；本机资源非外部业务系统对接，无 ACL 必要 |
| **env-mgmt（v3.5，⚠️A25）** | **消费（环境实况读契约：PHP 版本清单）+ 被消费（OHS 提供 PhpVersionUsage 进程内读契约）** | 消费：`PhpVersionSource.InstalledPhpVersions(ctx)` → `{versions[], default, multiVersionSupported}`（已装 PHP 版本集合 / 默认版本 / 是否支持并存——站点 PHP 版本切换与 pool 归属版本校验的数据源；contract 归 env-mgmt，api-env-mgmt.md v1.11 5.1）；提供：`PhpVersionUsage.VersionInUse(ctx, phpVersion)` → `{inUse, sites, err}`（env-mgmt 卸载 PHP 版本的在用守卫消费，接口定义在 env-mgmt 4.1.5、本模块 Service 以编译期断言满足、main 装配注入）；Go 包依赖方向为单向 site-mgmt → env-mgmt（本轮新增，两域此前互不 import，无环）；不持对方聚合根 ID（D-30） |
| 前端网站管理页 | 唯一消费方 | **v3.6 经 36 个 HTTP 接口消费（5.1；v3.0 +5；v3.5 +5〔php-pools/detail、php-pools/create·update·delete、site/php-switch〕；v3.6 +3〔cert/export、site/tls、site/migrate-config〕）**；cron-backup 等后续模块如引用站点对象另行在对应模块 D2 定义（PRD T1a） |
| **service-mgmt SysdGateway（v3.6，共享适配层）** | 本模块消费（进程内适配器共享） | Apache/Caddy 配置校验通过后经既有 `SysdGateway.RestartUnit` 重启 `apache2` / `httpd` / `caddy` 服务（复用同一 systemd 网关/参数数组通道，连接会短暂中断；方法集不变、无 ReloadUnit——graceful reload 列二期）；PHP-FPM pool 重启（v3.5）同通道；非跨模块业务调用 |
| **Apache / Caddy 后端（v3.6，本机 Web 服务器组件）** | 数据源与动作通道 | 抽象 `WebServerAdapter`（nginx 承接既有 NginxGateway；Apache/Caddy 适配器新增：探测、面板站点片段读写、`apachectl configtest`/`httpd -t`/`caddy validate`、重启（经既有 SysdGateway.RestartUnit，连接会短暂中断））；非外部业务系统对接（无外呼）；仅管理面板创建站点，不解析存量配置 |

> v2.0：本模块由单聚合根变为双聚合根（certificate + dns_credential，⚠️A20）——第 2 章启用如下；site/upstream/Raw 块/写回落点映射为无守门域内对象（domain-model.md 第一部分判定），证书⇄站点域内引用关系以不变量 I-05（部署引用一致性）与实时推导（D-11）表达，对象级约束列于 4.1/4.2/4.3。
>
> v3.0：新增登记表 site_exclusion（无聚合根守门，D-26）与读时推导的投影属性（站点来源 / 加载标记 / 安全响应头状态）；两者均不引入新聚合根、不改变第 2 章跨聚合根设计。聚合文档 domain-model.md v1.30 已登记（site 投影字段与 site_exclusion）。
>
> v3.5：新增投影实体 php_fpm_pool（零聚合根、零台账，D-28）与 site 读时推导字段 phpVersion / phpPool（D-29）；新增两条进程内读契约（D-30）；不引入新聚合根、不改变第 2 章跨聚合根设计。聚合文档 domain-model.md v1.34 已登记。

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
| 用户类型标注 | 查看接口（site/list、site/detail、cert/list、log/tail）：admin+readonly（D0 口径 + ADR-018 全可看；v3.0：list 响应新增的站点来源/加载标记/加载结论/已移出清单与 detail 新增的安全响应头状态同为两角色可看；**v3.6：site/list 顶层 webServers[] 与条目 webServer、site/detail 的 webServer/tls/securityHeaders.items[] 同为两角色可看**）；编辑前置读取（site/source）、建站候选（php-pools/list）：admin（readonly 无界面入口 + 越界 AUTH_008 全局边界拒绝）；v3.5：php-pools/list 与 php-pools/detail 放开为两角色；php-pools/create·update·delete 与 site/php-switch 为写接口 admin+CSRF；**v3.6：cert/export、site/tls、site/migrate-config 为 admin（cert/export 为 GET 数据取出无 CSRF，另两者 POST+CSRF）；site/security-headers 维持 admin** |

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
| **env-mgmt PHP 版本清单读契约（PhpVersionSource，v3.5，消费）** | **OHS（进程内读）** | 站点 PHP 版本切换的目标版本下拉、pool 归属版本校验、site/create 的 phpVersion 校验数据源（D-30）：`InstalledPhpVersions(ctx)` → `{versions[], default, multiVersionSupported}`；读取失败版本相关接口如实失败（SITE_025 语义）；契约见 api-env-mgmt.md v1.11 5.1 |
| **PhpVersionUsage（v3.5，提供，被 env-mgmt 消费）** | **OHS（进程内读）** | env-mgmt 卸载 PHP 版本的在用守卫（D-30）：`VersionInUse(ctx, phpVersion)` → `{inUse, sites, err}`，事实源 = 全量扫描 nginx 配置 fastcgi_pass 推导（含已移出管理站点与面板自有配置块）；不缓存、每次实时扫描；扫描失败返回 err（调用方保守拒绝）；接口定义在 env-mgmt 4.1.5，本模块 Service 以编译期断言满足、main 装配注入 |
| **phpfpm 适配器扩展 + SysdGateway（v3.5）** | **数据源与动作通道** | phpfpm 适配器扩展：按版本列池 / 读 pool 文件 / 写 pool 文件（原子写、0644）/ `php-fpm{X.Y} -t` 检测（R-08 参数数组；二进制 `/usr/sbin/php-fpm{X.Y}` 缺席 → SITE_023 reason=test_binary_missing）；`php-fpm -t` 输出与文件 IO 经注入面（测试零实况依赖）；pool 变更后的 RestartUnit 经 service-mgmt SysdGateway（进程内适配器共享，非模块调用） |
| **service-mgmt SysdGateway.RestartUnit（v3.6）** | **共享适配层（进程内适配器共享；service-mgmt 提供）** | Apache/Caddy 适配器配置校验通过后经既有 `SysdGateway.RestartUnit` 重启 `apache2` / `httpd` / `caddy` 服务（参数数组 R-08；复用 v3.5 pool 重启同一网关；方法集不变、无 ReloadUnit——graceful reload 列二期；重启会短暂中断连接；失败保留配置或按适配器语义如实报错；提供方契约 api-service-mgmt.md SysdGateway，D-35） |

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
| GET /sites/php-pools/list | ✓ | ✓（v3.5 放开：pool 清单成为查看面，ADR-018 全可看） | —（GET） |
| GET /sites/php-pools/detail | ✓ | ✓（v3.5：pool 配置文件内容与解析值只读查看） | —（GET） |
| POST /sites/php-pools/create | ✓ | ✗（ADR-018 禁变更；v3.5） | ✓ |
| POST /sites/php-pools/update | ✓ | ✗（同上；v3.5） | ✓ |
| POST /sites/php-pools/delete | ✓ | ✗（同上；v3.5） | ✓ |
| POST /sites/site/php-switch | ✓ | ✗（同上；v3.5） | ✓ |
| POST /sites/site/tls（v3.6） | ✓ | ✗（ADR-018 禁变更） | ✓ |
| POST /sites/site/migrate-config（v3.6） | ✓ | ✗（同上） | ✓ |
| GET /sites/cert/list | ✓ | ✓（ADR-018 全可看） | —（GET） |
| GET /sites/cert/export（v3.6） | ✓ | ✗（数据取出：含私钥，仅内置 admin——保留权限 site.cert_export，自定义角色不可获授、不受 site.manage 影响） | —（GET） |
| POST /sites/cert/request | ✓ | ✗（ADR-018 禁变更） | ✓ |
| POST /sites/cert/deploy / undeploy | ✓ | ✗（同上） | ✓ |
| POST /sites/cert/retry-renewal | ✓ | ✗（同上） | ✓ |
| POST /sites/cert/renew | ✓ | ✗（同上） | ✓ |
| POST /sites/cert/replace | ✓ | ✗（同上） | ✓ |
| GET /sites/dns-credential/list | ✓ | ✗（敏感配置最小暴露，D-20 解释性决策） | —（GET） |
| POST /sites/dns-credential/create | ✓ | ✗（同上） | ✓ |
| POST /sites/dns-credential/delete | ✓ | ✗（同上） | ✓ |
| POST /sites/cert/delete | ✓ | ✗（同上） | ✓ |

数据权限规则：无行级隔离——站点列表/详情/证书清单/日志尾部两角色可见集完全一致（含 Raw 块与来源文件路径呈现；v3.0 增：站点来源与旧版建站标注、加载标记、配置加载目录检测结论、已移出站点清单、安全响应头状态同为两角色可见；**v3.5 增：PHP-FPM pool 清单 / 配置文件内容 / 引用站点、站点 phpVersion / phpPool 同为两角色可见**）；角色差异仅体现在写接口与编辑前置读取（含移除预检与 pool 写接口、站点 PHP 版本切换）。readonly 越界由全局中间件 RoleRequired 拦截返回 AUTH_008（附边界原因），接口层不自建权限分支。

### 3.4 公共规范

**错误码**（SITE_/CERT_ 前缀为本模块新增 **43 个**：SITE_001~032 + CERT_001~011——v1.0 21 个、v1.2 +CERT_008、v2.0 +CERT_009/010、v3.0 +SITE_015~020；v3.5 +SITE_021~026〔模块 30→36〕；**v3.6 +SITE_027~032、+CERT_011〔模块 36→43〕**；鉴权/CSRF/越界/字段级复用 account-auth 码族；消息文案遵循 ER-04：说清原因与出路、无内部术语）：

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
| SITE_009 | POOL_NOT_FOUND | 参数错误 | 指定的 php-fpm pool 不存在（实况校验，D-14）；**v3.5 语义扩展（D-28/D-29）**：pool 寻址扩为 (phpVersion, pool)——site/create 指定的 pool 不存在、site/php-switch 的目标 pool 不存在、php-pools/update·delete 的目标 pool 不存在同用本码；data +phpVersion / pool（additive） |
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
| SITE_021 | PHP_POOL_NOT_MANAGED | 拒绝 | 该 pool 不是「面板创建」的 pool，不能编辑 / 删除（v3.5 新增，D-28，⚠️A25）；data={phpVersion, pool}；消息「该 pool 不是面板创建的，请在服务器上的配置文件中手动处理」 |
| SITE_022 | PHP_POOL_IN_USE | 拒绝 | 该 pool 仍被站点使用，不能删除（v3.5 新增，D-28 ⑦）；data.sites[]（站点主域名，去重）+ data.references[{siteId, serverNames[], sourceFile, nonSite}]（含已移出管理站点与面板自有配置块，nonSite=true）；消息「该 pool 仍被以下站点使用，请先在站点详情切换 PHP 版本 / pool」 |
| SITE_023 | PHP_POOL_CONFIG_INVALID | 操作失败 | pool 配置未能保存（v3.5 新增，D-28 ⑧）：写入后 `php-fpm{X.Y} -t` 检测失败——已恢复写前内容，data.errors[]（检测输出尾部）+ data.diff；或未写入即拒绝——data.reason ∈ `pool_dir_missing`（该版本 pool.d 目录不存在，不代为创建）/ `test_binary_missing`（`/usr/sbin/php-fpm{X.Y}` 缺席，无法检测）/ `backup_failed`（写前快照失败，本次写入未执行）；data.reason 可读 |
| SITE_024 | PHP_POOL_RELOAD_FAILED | 操作失败 | pool 配置已写入且检测通过，但重启该版本 PHP-FPM 服务失败（v3.5 新增，D-28 ⑧）——**配置保留**（与 SITE_004 nginx reload 失败同语义，不回滚）；data={unit, reason}；界面提示「配置已保存，但 PHP-FPM 服务未能重启」并给「到环境管理重启 PHP-FPM」入口 |
| SITE_025 | PHP_VERSION_UNAVAILABLE | 拒绝 | 目标 PHP 版本未安装或不可用（v3.5 新增，D-29；不自动安装）；data={phpVersion, hint, reason?}（reason 为可选字段：读取 env-mgmt 版本清单失败时为 `version_source_unavailable`）；消息「该 PHP 版本未安装，请先到环境管理安装该版本」（读取 env-mgmt 版本清单失败同用本码，data.reason=version_source_unavailable） |
| SITE_026 | SITE_NOT_PHP | 拒绝 | 该站点不是 PHP-FPM 站点（server 块内无 fastcgi_pass 指令），无法切换 PHP 版本（v3.5 新增，D-29）；data={siteId}；消息「该站点没有使用 PHP-FPM，无需切换 PHP 版本」 |
| SITE_027 | TLS_REQUIRES_HTTPS | 拒绝 | 该站点未启用 HTTPS，无法配置 TLS 或开启 OCSP 装订（v3.6 新增，D-34；⚠️A27）；data={reason:"no_https"}；消息「该站点未启用 HTTPS，无法配置 TLS 或开启 OCSP 装订」 |
| SITE_028 | OCSP_PREREQUISITE_FAILED | 拒绝 | 开启 OCSP 装订的前置条件不满足（v3.6 新增，D-34）；data={reason: "no_certificate" \| "cert_unreadable" \| "chain_incomplete" \| "no_resolver", hint}；消息分别对应「该站点未配置证书」「证书文件不可读或无法解析」「证书文件未包含完整证书链（至少需要证书与签发者两张）」「未找到可用的 DNS 服务器，无法开启 OCSP 装订」 |
| SITE_029 | WEB_SERVER_CAPABILITY_UNSUPPORTED | 拒绝 | 当前 Web 服务器后端不支持该操作（v3.6 新增，D-35）；data={backend:"apache"\|"caddy"\|"nginx", capability, message}（capability ∈ create/php_fpm/source_edit/basic_edit/log_tail/security_headers/tls/ocsp/migrate 等）；消息「当前 Web 服务器（{backend}）不支持该功能」 |
| SITE_030 | WEB_SERVER_UNAVAILABLE | 拒绝 | 所选 Web 服务器后端不可用（v3.6 新增，D-35）；data={backend, reason}（reason ∈ binary_missing / config_root_missing / fragment_dir_not_included / other）；消息「所选 Web 服务器不可用：{reason}」 |
| SITE_031 | CONFIG_MIGRATION_REJECTED | 拒绝 | 未加载配置块迁移的前置条件不满足（v3.6 新增，D-36）；data={reason: "unsupported_backend" \| "coverage_not_ok" \| "already_loaded" \| "file_shared" \| "panel_owned" \| "no_writable_dir" \| "same_dir" \| "target_exists", ...}（file_shared 附 otherSites[]；no_writable_dir 附 mainConf/dirs；target_exists 附 toFile；coverage_not_ok 附 coverageStatus）；拒绝时零变更、文件留在原位 |
| SITE_032 | CONFIG_MIGRATION_FAILED | 操作失败 | 未加载配置块迁移执行失败（v3.6 新增，D-36）；data={reason: "move_failed" \| "rollback_failed" \| "backup_failed", fromFile?, toFile?, message}；move_failed 时文件留在原位（已恢复快照）；rollback_failed 时如实报告当前文件位置（需人工处理）；消息说明原因与当前状态 |
| CERT_011 | CERT_EXPORT_UNAVAILABLE | 拒绝 | 证书导出材料不可用（v3.6 新增，D-32）；data={reason: "acme_material_missing" \| "imported_key_missing" \| "read_failed", hint}；不输出半套材料、不写响应流；消息「证书或私钥文件不可用，无法导出」 |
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
| AUTH_012 | （复用）VALIDATION | 参数错误 | 请求参数字段级校验失败（v3.5 登记：php-pools/create·update 的 pool 名（格式 / 保留名 www / 同名文件已存在 → field=name）、phpVersion 格式（field=phpVersion）、运行用户 / 组不存在（field=user / group）、进程数组合越界（field=pm.max_children 等）、限额取值格式或 post_max_size < upload_max_filesize（field=postMaxSize 等）、site/php-switch 与 site/create 的 phpVersion 缺省且 pool 跨版本同名（field=phpVersion）——data.fields[].field 指明字段；**v3.6 登记：site/tls 的 protocols（非空无重复子集）、cipherPreset（枚举）、cipherString（custom 必填且匹配白名单、非 custom 不得传非空）、security-headers 的 items[].name（头名白名单归一、重复拒绝）/ items[].value（非空 ≤256、无控制字符、按头名白名单正则）、site/create 的 webServer（枚举）及告警 limit 等——data.fields[].field 指明字段；account-auth 码族**） |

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
| **web_server（v3.6）** | nginx \| apache \| caddy | 站点所属 Web 服务器后端：site/list·detail 条目 `webServer`、site/create 请求可选 `webServer`（默认 nginx）、list 顶层 `webServers[]` type 与能力矩阵键（D-35，⚠️A26）；来源属性非状态机；存量 nginx 站点不迁移、不切换后端 |
| **tls_protocol（v3.6）** | tls12 \| tls13 | TLS 协议版本：site/detail `tls.protocols` 与 POST /sites/site/tls 请求 `protocols`（tls12→nginx TLSv1.2 / tls13→TLSv1.3，非空子集无重复，默认两项；D-34，⚠️A27）；仅 nginx HTTPS 站点 |
| **tls_cipher_preset（v3.6）** | default \| modern \| intermediate \| custom | TLS 加密套件预设：site/detail `tls.cipherPreset` 与 POST /sites/site/tls 请求 `cipherPreset`（default=不写 ssl_ciphers 跟随 nginx 默认 / modern / intermediate=内置套件字符串 / custom=cipherString 必填；D-34，⚠️A27） |
| panel_role | admin \| readonly | 权限模型角色（引用，account-auth 定稿） |
| audit_action / audit_result | change \| security / success \| failure | 操作审计类别与结果（引用） |

> **v3.5 说明**：枚举零新增——pool 进程管理模式 `pm ∈ {static, dynamic, ondemand}`、`managed` 布尔、`poolMissing` / `phpCustom` / `phpInconsistent` 标记、`nonSite` 布尔均为编译期取值 / 读时推导标记（不入池，与透传开关 / AutoCreated 同口径）；引用的 `site_type` 等既有枚举不变。
>
> **v3.6 说明**：枚举 +3（web_server / tls_protocol / tls_cipher_preset，均本模块 D2 定稿入池）；`securityHeaders.items[].managed`、`tls.supported`、`tls.https`、`ocspStapling.*` 布尔、`capabilities` 键集与套件预设字符串为编译期常量 / 读时推导布尔，不入池。

**业务常量**（审计细粒度动作码，非枚举池条目）：`site_created / site_updated / proxy_updated / site_source_saved / site_enabled / site_disabled / nginx_reloaded / site_deleted（v3.0）/ site_unmanaged（v3.0）/ site_managed（v3.0）/ site_security_headers_updated（v3.0）/ cert_requested / cert_deployed / cert_undeployed / cert_renewal_retried / cert_deleted / cert_renewed / cert_manual_renewed（v1.2）/ cert_replaced（v1.2）/ dns_credential_created / dns_credential_deleted（v2.0，detail 零凭据材料）/ php_pool_created / php_pool_updated / php_pool_deleted / site_php_switched（v3.5，D-31）/ cert_exported（v3.6，category=security）/ site_tls_updated（v3.6）/ site_ocsp_updated（v3.6）/ site_config_migrated（v3.6）`（action 列存此码；category：变更类=change，cert_exported=security，cert_renewed 为 system 来源后台动作=change；object_type=`site`/`certificate`/`dns_credential`/`php_fpm_pool`〔v3.5〕，object_id=siteId 或 certId / 凭证 id / `{phpVersion}:{pool}`〔v3.5〕）。**v3.5 新增 4 码 detail**：php_pool_created={phpVersion, pool, pm}、php_pool_updated={phpVersion, pool, changed:[键名]}、php_pool_deleted={phpVersion, pool}、site_php_switched={siteId, from:{phpVersion, pool}, to:{phpVersion, pool}}——均不含配置文件全文；四码登记 api-account-auth.md §3.4 字典（v2.10）。**v3.6 新增 4 码 detail**（登记 api-account-auth.md §3.4 字典 v2.11）：`cert_exported`={primaryDomain, source, format:"zip", includesKey:true}（category=security，object_type=certificate，object_id=certId）；`site_tls_updated`={siteId, protocols?, cipherPreset?, changed:boolean}；`site_ocsp_updated`={siteId, enabled, changed:boolean}；`site_config_migrated`={oldSiteId, newSiteId, fromFile, toFile, reloaded}；`site_security_headers_updated` detail 扩 `{mode, enabled[], applied[], updated[], removed[], kept[]}`；`site_created`/`site_deleted`/`cert_deployed`/`cert_undeployed` detail 增 `webServer`（非 nginx 时）。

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
| POOL_DIR_TEMPLATE / POOL_LISTEN_TEMPLATE（v3.5） | `/etc/php/{X.Y}/fpm/pool.d` / `/run/php/php{X.Y}-fpm-{pool}.sock` | pool 目录与面板创建 pool 的 socket 路径模板（D-28；{X.Y} 已过 `^[0-9]+\.[0-9]+$`、{pool} 已过 POOL_NAME_PATTERN，R-08）；各版本自带默认 pool（www）listen 以实况文件为准（Debian 默认 `/run/php/php{X.Y}-fpm.sock`） |
| POOL_MARKER_PREFIX（v3.5） | `; dougong: pool php=` | 面板创建 pool 文件首行标记前缀（D-28 ②；`;` 为 PHP 配置注释符；后接版本号；managed 判定依据） |
| POOL_NAME_PATTERN / POOL_RESERVED_NAMES（v3.5） | `^[a-z0-9][a-z0-9_-]{0,31}$` / {www} | pool 名白名单与保留名（D-28 ④；www 归 env-mgmt 常用设置页编辑；不合 → AUTH_012 field=name） |
| POOL_MANAGED_KEYS（v3.5） | user / group / pm / pm.max_children / pm.start_servers / pm.min_spare_servers / pm.max_spare_servers / pm.max_requests / pm.process_idle_timeout / listen / listen.owner / listen.group / listen.mode / php_admin_value[upload_max_filesize] / php_admin_value[post_max_size] / php_admin_value[memory_limit] / php_admin_value[max_execution_time] | 表单管理键集（D-28 ③；编辑只替换这些键、其余行原样保留；键序=模板序） |
| POOL_FILE_MODE / POOL_LISTEN_MODE（v3.5） | 0644 / 0660 | pool 配置文件权限与 listen.mode（D-28 ③⑤；listen.owner / listen.group 默认取运行用户 / 组〔默认 www-data〕） |
| POOL_PM_MODES / POOL_PM_COUNT_RANGE（v3.5） | static \| dynamic \| ondemand / 1~10000 | 进程管理模式与进程数取值域（D-28 ④；dynamic 约束 min_spare ≤ start ≤ max_spare ≤ max_children；ondemand 须 process_idle_timeout ≥1s） |
| POOL_SIZE_VALUE_PATTERN（v3.5） | `^[0-9]+[KMG]?$`（memory_limit 另接受 `-1`） | 三限额取值白名单（D-28 ④；不合 → AUTH_012；post_max_size ≥ upload_max_filesize） |
| POOL_BACKUP_DIR / POOL_BACKUP_KEEP（v3.5） | `{面板数据目录}/pool.backup/{phpVersion}/` / 20 | pool 写前快照目录与保留份数（D-28 ⑧，沿 conf.backup 先例）；快照文件 `{pool}.{unixnano}.conf` |
| PHP_FPM_TEST_BIN_TEMPLATE / PHP_FPM_UNIT_TEMPLATE（v3.5） | `/usr/sbin/php-fpm{X.Y}` / `php{X.Y}-fpm.service` | 配置检测二进制与版本服务单元模板（D-28 ⑧；检测 `php-fpm{X.Y} -t` 参数数组，缺席 → SITE_023 reason=test_binary_missing；重启经 SysdGateway RestartUnit——服务未运行不启动） |
| POOL_CONTENT_MAX_BYTES（v3.5） | 65536（64 KiB） | php-pools/detail 读取 pool 配置文件内容上限（超出 → content=null + tooLarge=true，不截断不报错） |
| FASTCGI_SOCKET_PATTERN（v3.5） | `^/run/php/php([0-9]+\.[0-9]+)-fpm(-([a-z0-9][a-z0-9_-]{0,31}))?\.sock$` | fastcgi_pass 约定形态（读时推导回退用；正常路径按实况 pool 清单 listen 值精确匹配——D-29 ①） |
| SECURITY_HEADER_NAMES / VALUES（v3.6） | Strict-Transport-Security（`^max-age=[0-9]+(\s*;\s*includeSubDomains)?(\s*;\s*preload)?$`，默认 `max-age=31536000`）/ X-Content-Type-Options（{nosniff}）/ X-Frame-Options（{DENY, SAMEORIGIN}）/ Referrer-Policy（{no-referrer, no-referrer-when-downgrade, origin, origin-when-cross-origin, same-origin, strict-origin, strict-origin-when-cross-origin, unsafe-url}）；均 `always` | 安全响应头逐项自定义取值白名单与默认推荐值（D-33，⚠️A27）；面板形态 `add_header <名> "<值>" always` |
| SECURITY_HEADER_VALUE_MAX（v3.6） | 256 | 安全响应头取值最大长度（AUTH_012 field=items[i].value；禁控制字符/CR/LF，D-33） |
| TLS_PROTOCOL_VALUES / TLS_PROTOCOL_TOKENS（v3.6） | {tls12,tls13} / {tls12:"TLSv1.2", tls13:"TLSv1.3"} | TLS 协议版本取值域与 nginx `ssl_protocols` 记号映射（固定序 TLSv1.2 在前，D-34） |
| TLS_CIPHER_PRESETS / TLS_CIPHER_STRING_PATTERN（v3.6） | default \| modern \| intermediate \| custom；`^[A-Za-z0-9:_\-!+.,= ]{1,512}$` | 套件预设取值域与自定义字符串白名单（含 modern/intermediate 内置字符串，D-34） |
| OCSP_RESOLV_CONF / OCSP_RESOLVER_VALID / OCSP_MIN_CERT_CHAIN（v3.6） | `/etc/resolv.conf` / 300s / 2 | OCSP 装订 resolver 来源、补写 resolver 的有效期与证书链最少证书数（D-34） |
| WEB_SERVER_TYPES / WEB_SERVER_CAPS（v3.6） | {nginx,apache,caddy}；能力键 {create,static,reverse_proxy,php_fpm,enable_disable,proxy_update,cert_deploy,delete,source_edit,basic_edit,log_tail,security_headers,tls,ocsp,migrate,reload} | Web 服务器后端取值域与能力矩阵（nginx 全 true；apache/caddy 仅 create/static/reverse_proxy/enable_disable/proxy_update/cert_deploy/delete/reload=true，D-35） |
| APACHE_SITE_LAYOUT / CADDY_SITE_LAYOUT（v3.6） | Apache：`{conf_root}/sites-enabled/dougong-{domain}.conf`（Debian）/ `{conf_root}/conf.d/dougong-{domain}.conf`（RHEL）；Caddy：`{conf_root}/conf.d/dougong-{domain}.caddy`（主 Caddyfile 须含 `import conf.d/*.caddy`） | Apache/Caddy 面板站点片段路径模板（布局常量；发行版差异与校验/重启命令实现期联网核对，D-35） |
| CERT_MATERIAL_SIZE_LIMIT / CERT_EXPORT_ZIP_MEMBERS（v3.6） | 1048576（1 MiB）/ {`fullchain.pem`, `privkey.pem`, `meta.json`} | 证书导出材料单文件读取上限与 ZIP 固定成员（D-32，⚠️A29） |

**配置项**（载体=配置文件，重启生效——account-auth D-10 先例；无表载体）：

| 配置 | 默认 | 可配置 | 说明 |
|------|------|--------|------|
| sites.nginx_bin / sites.conf_root | `nginx` / `/etc/nginx` | ✓ | 既有键（config.go Sites）：nginx 二进制与配置根目录；v3.0 主配置路径由 `{conf_root}/nginx.conf` 派生，不单设键 |
| sites.apache_bin / sites.apache_conf_root（v3.6） | 空=自动探测（`apache2ctl`/`apachectl`/`httpd`）/ 空=自动探测（`/etc/apache2` 或 `/etc/httpd`） | ✓ | Apache 可执行文件与配置根目录（config.go Sites；空值按发行版探测；重启生效；D-35） |
| sites.caddy_bin / sites.caddy_conf_root（v3.6） | `caddy` / `/etc/caddy` | ✓ | Caddy 可执行文件与配置根目录（config.go Sites；主 Caddyfile 须已包含面板片段目录 import；重启生效；D-35） |
| acme.directory_url | Let's Encrypt 生产 | ✓ | CA 目录 URL（D-09）；可指向 staging 测试环境；重启生效 |

> v3.0 无新增配置键（安全响应头预设、include 展开上限、根目录保护清单均为编译期常量，不开放配置）。
> **v3.5 无新增配置键**（pool 目录 / socket 模板、表单管理键集、快照保留份数、检测与单元模板均为编译期常量，不开放配置）。
> **v3.6 新增配置键**：sites.apache_bin / sites.apache_conf_root / sites.caddy_bin / sites.caddy_conf_root（配置文件载体、重启生效，account-auth D-10 先例；其余能力矩阵/模板/白名单均为编译期常量不开放配置）。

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
| /sites/cert/export（v3.6） | GET | admin（**仅内置 admin**——保留权限 site.cert_export，自定义角色不可获授） | 证书导出（ZIP：fullchain/privkey/meta；仅内置 admin；security 审计；D-32） |
| /sites/dns-credential/list | GET | admin | DNS 凭证清单（v2.0，凭据材料零回显；D-20） |
| /sites/dns-credential/create | POST | admin | 新建凭证（provider+凭据材料形态校验；AES 密文落库，D-20） |
| /sites/dns-credential/delete | POST | admin | 删除凭证（dns_01 证书引用警示不硬阻断，I-C01；D-20） |

**接口详情**（全部写接口隐含 CSRF 与 AUTH_008 角色边界；涉及站点配置写回的 deploy/undeploy 隐含 WritePipeline → SITE_003/SITE_004 与 nginx 可用性 SITE_012 前置，不再逐条重复）：

- **GET /sites/cert/list**：query `{source?(cert_source), status?(cert_status)}`。处理：读全表 → CertStatusCalculator 逐行推算（D-08；imported 元数据重读文件刷新）→ CertReferencedResolver 推导 referencedSites（**v3.0**：引用推导只计「在管的站点」——面板自有配置块〔D-23〕与已移出管理的站点〔D-26〕不计入引用；历史由落地块误导入的 imported 行因此 referencedSites 为空，可直接 cert/delete）→ **CertPanelInstalledResolver 逐行判定 installedOnPanel（v3.2）**：行证书（叶证书 DER）SHA-256 指纹与 panel-core 当前证书指纹一致 → true（「已安装到面板」；证书行材料与 panel_cert 为两张表、无外键，比对是唯一关联口径；文件不可读时如实 false）→ 筛选排序（not_after 升序，临期在前）。响应 data=`{items:[{id, primaryDomain, domains[], issuer, source, status, challenge?, notBefore?, notAfter?, originPath?, lastError?, referencedSites:[{siteId, serverNames[]}], installedOnPanel:boolean, createdAt}], generatedAt}`（storage_path/acme_account_ref 不下发——内部实现细节，载荷与安全考虑；installedOnPanel 为行内详情 Modal 与「安装到面板 / 从面板解除」行操作的数据源，两角色可见〔查看类〕）。审计：—（查看类）。
- **POST /sites/cert/request**：req `{siteId?, domains?[], challenge, dnsCredentialId?}`（v2.0 扩展：域名来源 siteId 与 domains **二选一**——domains 支持手动指定含泛域名 `*.domain`〔CERT_010 形态校验〕，适用无站点/泛域名场景；challenge=dns_01 时 dnsCredentialId 必填且凭证存在（CERT_009）、dns_01 无需 nginx 80/443 通路前置）。校验：siteId/domains 二选一（CERT_010）；siteId 路径解析+实况存在（SITE_001/002）或 domains 逐项形态校验（CERT_010）；challenge ∈ acme_challenge（CERT_007）；dnsCredentialId 实况（CERT_009，dns_01 时）；I-03 同域名防重（CERT_003，data.existingCertId；v2.1 接管语义——imported 源 active 同集合**放行**，见 D-10）；http_01/tls_alpn 需 nginx 可用（SITE_012），dns_01 免前置（TXT 在 DNS 服务商侧）。执行：INSERT certificate（status=pending，challenge，domains=站点 serverNames 或手动指定，dns_01 落 dns_credential_id）→ AcmeGateway 签发（同步 ≤120s；http_01 走 D-19 落点，dns_01 经 lego DNS provider 自动 TXT 添加/验证/清理，D-20——TXT 清理失败不阻断签发，运行日志警示）→ 成功：写托管文件 + status=valid + not_before/not_after/issuer 落库；失败：status=renew_failed + last_error。响应：成功 data=`{certId, status:"valid", notAfter}`；失败 CERT_004（data.reason）。审计：cert_requested（change，detail={challenge, result}；同事务，D-12 例外）。
- **POST /sites/cert/deploy**：req `{certId, siteId}`。校验：证书存在（CERT_001）且状态推算 ∈ {valid, expiring_soon}（CERT_002，data.currentStatus）；站点存在（SITE_002）；**v3.6：站点后端 nginx 走既有链路；Apache/Caddy 走适配器（能力位 cert_deploy；写入证书路径引用并校验后重启（RestartUnit），校验失败恢复写前快照）**。执行：写前快照原 ssl_cert 值入 deploy_prev_refs[siteId] → WritePipeline 将站点 ssl_cert 改写为 storage_path（R-06 四步）→ reload（D-05）。响应 data=`{certId, siteId, certRef}`（新引用值）。审计：cert_deployed（change；**v3.6 detail +webServer（非 nginx 时）**）。
- **POST /sites/cert/undeploy**：req `{certId, siteId}`。校验：证书/站点存在；I-05 该站点在 deploy_prev_refs 中（否则 CERT_006）；**v3.6：按站点后端分派（nginx 既有链路 / Apache/Caddy 适配器恢复原引用并校验后重启（RestartUnit））**。执行：WritePipeline 将站点 ssl_cert 恢复为 deploy_prev_refs[siteId] 原值 → 清除该键 → reload。响应 data=`{certId, siteId, certRef}`（恢复后的原引用值）。审计：cert_undeployed（change；**v3.6 detail +webServer（非 nginx 时）**）。**v3.2 注**：本接口只承载「证书 × 站点」部署关系的解除；面板访问证书的解除走 panel-core POST /panel/cert/detach（CERT_006 面板场景订正，见 3.4）。**v3.6 注**：`cert/list` 的 `referencedSites[]` 条目 +`webServer`；站点迁移（site/migrate-config）时 deploy_prev_refs 的键按新 siteId 重映射（D-36）。
- **POST /sites/cert/retry-renewal**：req `{certId}`。校验：证书存在（CERT_001）且 status=renew_failed（CERT_002，valid/expiring_soon 无需重试、pending 在途、expired 需重新 request）。执行：进入 4.1.3 同一续期通道（同步返回终态）。响应：成功 data=`{certId, status:"valid", notAfter}`；失败 CERT_004。审计：cert_renewal_retried（change；结果一并 detail）。
- **POST /sites/cert/renew**（v1.2，D-18）：req `{certId}`。校验：证书存在（CERT_001）；source=acme 且 status ∈ {valid, expiring_soon, renew_failed}（CERT_002，data.currentStatus；pending 在途拒绝、expired 拒绝引导重新 request、imported 来源 data.reason=source）。执行：进入 4.1.3 同一续期通道（同步终态，ACME_TIMEOUT）；失败落库分流——当前 valid 保持 valid+last_error、其余转 renew_failed（D-18）。响应：成功 data=`{certId, status:"valid", notAfter}`；失败 CERT_004（data.reason + data.status=迁移后状态）。审计：cert_manual_renewed（change；结果一并 detail）。**v3.3**：本通道（手动续期、手动重试、自动续期）在材料替换前记下「当时已安装到面板」的指纹；成功后经 PanelCertMaterialSync.SyncIfFingerprint 回写 panel_cert（trigger=renew）。面板证书中途已换或已解除则跳过。回写失败只记日志，不把这次续期判失败。
- **POST /sites/cert/replace**（v1.2，D-18）：req `{certId, certPem}`。校验：证书存在（CERT_001）；source=imported（CERT_002 data.reason=source——acme 证书走 renew）；certPem x509 PEM 可解析且 ≤1MiB（CERT_008）。执行：备份原文件（cert-backup/{certId}/{timestamp}.pem，保留 5 份）→ 原子写回 origin_path → reload 生效（SITE_004 语义保留）。响应 data=`{certId, notBefore, notAfter, issuer, domains[]}`（新证书读时解析元数据；domains 与原条目差异由前端呈现，不硬阻断）。审计：cert_replaced（change，detail={size, notAfter}；文件系统侧 D-12 口径）。**幂等**：重复提交=重复一次替换（终态一致）。**v3.3**：写回 origin_path 成功后，若替换前该行指纹与面板证书一致，同样回写 panel_cert（trigger=replace）；规则与续期相同。
- **POST /sites/cert/delete**：req `{certId}`。校验：证书存在（CERT_001）；I-02 引用守卫——CertReferencedResolver 非空 → CERT_005（data.sites[]，先 undeploy）。执行：acme → 删行 + 删托管文件（I-04，同一事务语义为「删行成功后删文件，文件删除失败记面板日志兜底」）；imported → 仅删行（源站原文件不动，⚠️A16）。响应 data=`{certId}`。审计：cert_deleted（change，detail={source}；同事务，D-12 例外）。
- **GET /sites/dns-credential/list**（v2.0，D-20）：无参。响应 data=`{items:[{id, name, provider(dns_provider), createdAt, referencedCertCount}]}`（凭据材料**零回显**；referencedCertCount=引用证书数实时推导 I-C02）；按 created_at 倒序。审计：—（查看类）。
- **POST /sites/dns-credential/create**（v2.0，D-20）：req `{name, provider(dns_provider), credential: {…按 provider 形态：cloudflare={apiToken}；aliyun={accessKeyId, accessKeySecret}；dnspod={secretId, secretKey}}}`。校验：name 非空 ≤64（AUTH_012 fields 通道）；provider ∈ dns_provider（CERT_010 语义）；credential 按 provider 形态逐字段非空（R-14；校验形态不校验有效性——有效性在签发时经服务商 API 验证，不缓存校验态）。执行：AES-256-GCM 加密（dns-cred.key）→ INSERT dns_credential → 同事务审计（凭据材料零入 detail）。响应 data=`{id, name, provider}`。审计：dns_credential_created（change，detail={provider}）。
- **POST /sites/dns-credential/delete**（v2.0，D-20）：req `{id}`。校验：凭证存在（CERT_009）。执行：引用证书集合实时推导（I-C02）→ 非空时响应仍成功但 data.referencedCerts=[{certId, primaryDomain}] 警示（不硬阻断——删除后引用证书自动续期将失败，知情决策；证书行不级联清理，I-C01）→ DELETE 行（密文随行删除）。响应 data=`{id, referencedCerts:[…]}`。审计：dns_credential_deleted（change，detail={provider, referencedCertCount}）。幂等：重复删除报 CERT_009（如实）。
- **GET /sites/cert/export**（v3.6，**仅内置 admin**——保留权限 `site.cert_export`，自定义角色不可获授、不受 site.manage 影响，用户 2026-12-21 裁定 W-10；D-32，⚠️A29）：query `{certId}`。校验：certId 形态（AUTH_012）/ 证书存在（CERT_001）；材料定位（acme：storage_path 与其配对 `-key.pem`；imported：origin_path + 引用该证书的站点配置 ssl_certificate_key）→ 不可定位/不可读 → CERT_011（data.reason ∈ acme_material_missing / imported_key_missing / read_failed；不写响应头）；读取两文件（各 ≤ CERT_MATERIAL_SIZE_LIMIT=1MiB，超限按 read_failed 拒绝）。执行：组装 ZIP（成员 fullchain.pem / privkey.pem / meta.json，meta={id, primaryDomain, domains, issuer, source, challenge, notBefore, notAfter, exportedAt}）→ **写响应头前记 security 审计** → 200 `Content-Type: application/zip`、`Content-Disposition: attachment; filename="<规范化主域名>-cert-bundle.zip"` 输出字节。不改变证书状态/引用。审计：cert_exported（**security**，object_type=certificate，object_id=certId，detail={primaryDomain, source, format:"zip", includesKey:true}）。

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
| loaded | boolean \| null | 站点配置文件是否被 nginx 实际加载（v3.0，D-22）：文件 ∈ 主配置 include 链；检测结论 unknown（主配置不可读）时为 null（不虚构）；**v3.6：非 nginx 后端（apache/caddy 面板片段）恒为 true（仅扫描/管理已加载片段目录内的面板文件）** |
| webServer | enum(web_server) | **v3.6（D-35）**：站点所属 Web 服务器后端（nginx/apache/caddy）；由适配器扫描/创建得出，不可修改；list 与 detail 均返回 |
| securityHeaders | {enabled, panelManaged, items[]} | 安全响应头当前状态（v3.0，D-27；**v3.6 扩 items[]**）：enabled=块内存在 HSTS 响应头；panelManaged=该头为面板形态；**items[] = [{name, value(string\|null), enabled, managed}]（四项规范顺序；enabled=块内存在同名 add_header；managed=该行为面板形态 `add_header <名> "<值>" always`；value=该行取值去引号，无则为 null）**；读时推导零存储 |
| tls | object \| null | **v3.6（D-34）**：TLS 与 OCSP 状态（仅 detail；nginx 且已启用 HTTPS 时为对象，非 nginx 或非 HTTPS 恒为 null）：`{supported:boolean, https:boolean, protocols:[tls_protocol], protocolsSource:"panel"\|"config"\|"default", cipherPreset:"default"\|"modern"\|"intermediate"\|"custom"\|"config", cipherString:string\|null, ocspStapling:{enabled:boolean, verify:boolean, trustedCertificate:string\|null, resolverConfigured:boolean}}`；读时自 server 块指令推导零存储 |
| phpVersion | string \| null | **v3.5 读时推导（D-29）**：该 server 块 PHP 处理 location 的 fastcgi_pass 所指 PHP 版本（与实况 pool 清单 listen 值匹配，或按约定形态推导）；非 PHP 站点 / 无法推导为 null；列表聚合条目取组内首个 PHP 处理块的推导值 |
| phpPool | string \| null | **v3.5 读时推导（D-29）**：所指 pool 名（同上）；无法推导为 null |
| phpCustom | boolean | **v3.5（仅 detail）**：phpVersion / phpPool 无法按实况或约定形态推导（「自定义」fastcgi_pass 形态）时为 true——界面不提供一键切换 |
| phpInconsistent | boolean | **v3.5（仅 detail）**：块内多个 PHP 处理 location 的 fastcgi_pass 推导结论不一致时为 true——呈现「自定义」，不提供一键切换（切换接口仍可显式调用：改写全部 fastcgi_pass 为目标 pool） |

**列表级附带结构**（site/list 响应顶层，v3.0）：

| 字段 | 类型 | 说明 |
|------|------|------|
| coverage | object | 配置加载目录检测结论（D-22）：`{status: enum(include_coverage_status), mainConf: string, reason: string\|null, writableDir: string\|null, fallback: boolean, dirs: [{dir, loaded, acceptsNew, exists, writable}], otherLoadedDirs: string[]}`；reason=服务端给出的自然语言原因（面向用户、不带内部编号，可直接呈现；status=ok 时为 null；Gate 1 订正补全）；writableDir=新建站点将写入的目录（无则 null）；fallback=true 表示未能按加载结论择定、沿用既有固定优先级；dirs 按 SCAN_DIR_PRIORITY 序；恒为对象（nginx 二进制不可用时亦计算） |
| unmanagedItems | [{id, sourceFile, serverNames[], movedAt}] | 已移出管理的站点清单（D-26，两角色可看）；按 movedAt 倒序；无则空数组 |
| webServers（v3.6） | [{type, available, reason, version, configRoot, capabilities}] | Web 服务器后端探测结果与能力矩阵（D-35，两角色可看；每次请求实时探测不缓存）：type ∈ web_server；available=可执行文件与配置根可用且（Apache/Caddy）主配置已包含面板片段目录；reason=不可用原因（binary_missing / config_root_missing / fragment_dir_not_included 等，可用时 null）；version=探测到的版本（不可得为 null）；configRoot=配置根或 null；capabilities=能力键布尔对象；固定按 nginx/apache/caddy 顺序返回 3 项 |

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
| I-19 | **pool 配置文件即事实源（v3.5，D-28）**：php_fpm_pool 不落库、无 pool 台账；面板创建的 pool 文件首行恒有标记 `; dougong: pool php=<X.Y>`；存量 pool 只读（编辑 / 删除 → SITE_021）；pool 名 www 保留不可经 pool 接口写入 | 投影层 + 写入编排 + 校验（AUTH_012 field=name） |
| I-20 | **pool 写入安全管线不可绕过（v3.5，D-28 ⑧）**：pool 文件的新建 / 编辑 / 删除恒经 poolPipeline（快照 → 原子写 → `php-fpm{X.Y} -t` → 失败恢复 → 重启该版本服务；无旁路）；检测失败恒恢复写前内容（SITE_023）；重启失败配置保留（SITE_024，与 SITE_004 同语义） | PhpPoolService 统一编排 |
| I-21 | **站点 PHP 版本 / pool 读时推导（v3.5，D-29）**：phpVersion / phpPool 恒由 fastcgi_pass 实况推导得出，面板不持久化站点-版本关系；切换只改写目标 server 块内全部 fastcgi_pass 指令（经 WritePipeline + reload），不改其他内容（I-09/I-10） | SiteProjector 推导 + SitePhpSwitchService 编排 |

**领域服务**：SiteScanner（D-01 实时扫描 + D-03 消重/落点 + CertReferencedResolver 数据源；v3.0 产出全量/在管双视图）、SiteProjector（投影组装 + 筛选排序；v3.0 增 origin/legacy/siteType/loaded 装配）、SiteOriginResolver（v3.0，站点来源读时判定，D-24）、IncludeDetector（v3.0，主配置 include 链解析，D-22；适配层能力，经 ConfFS 注入）、ManagedWriteDir（v3.0，写入目录择定 + OHS 对外，D-22）、SiteEditService（结构化字段/反代参数语义写回编排）、SourceEditService（源码读取 + baseMtime 乐观锁保存，D-06）、SiteCreateService（三模板生成 + 面板标记 + D-15 防重）、SiteToggleService（启停注释/还原编排，D-16）、SiteRemoveService（v3.0：移除预检 / 删除编排〔含网站根目录移入回收站的业务守卫与 TrashIntake 调用〕/ 移出管理与重新纳入，D-25/D-26）、SecurityHeadersService（v3.0，安全响应头读写，D-27）、LogTailService（⚠️A15 路径解析链 + 尾部读取，D-07）、WritePipeline（R-06 四步 + R-16 隔离 + 快照保留清理，D-04；v3.0 增删除形态 removePipeline）、NginxReloader（reload 通道 + D-05 语义）、PhpFpmGateway（pool 实况读取，D-14；**v3.5 扩展：按版本列池 / 读 pool 文件 / 写 pool 文件 / `php-fpm{X.Y} -t` 检测**）、**PhpPoolService（v3.5，pool 清单投影 / 新建 / 编辑 / 删除编排 + poolPipeline + 引用守卫，D-28）**、**SitePhpSwitchService（v3.5，站点 PHP 版本切换：fastcgi_pass 改写编排 + 目标版本 / pool 校验，D-29）**、**PhpVersionUsageResolver（v3.5，全量扫描 fastcgi_pass 推导 → PhpVersionUsage 提供方实现与引用守卫共用同一推导，D-30）**、**WebServerRegistry（v3.6，多 Web 服务器适配注册表：后端探测 / 能力矩阵 / 按站点后端分派，封装各 WebServerAdapter，D-35）**、**TLS 配置服务（v3.6，TLS 版本 / 加密套件与 OCSP 装订写回编排，D-34）**、**SiteMigrationService（v3.6，未加载配置块迁移编排：前置校验 / 移动 / 回滚 / deploy_prev_refs 键重映射，D-36）**、**CertExportService（v3.6，证书导出材料定位校验与 ZIP 打包，D-32）**。

#### 4.2.2 状态模型

面板侧无自有状态机（I-07 零持久化投影，PRD 第六部分辨析）；site_enabled 为**配置侧状态投影**（server 块生效态，kb 拍板 enabled ⇄ disabled 经 R-06 → reload；D-16 注释/还原实现）——切换动作经 site/enable、site/disable 即时落盘生效，无面板侧独立状态存储。无审批/驳回环节；无状态历史表（操作追溯经 audit_log；配置原样历史=conf.backup 快照目录，D-04）。

#### 4.2.3 子流程设计

无（安全写入四步为同步机制链路，无独立生命周期状态——domain-model.md 第四部分声明；自动续期任务挂 certificate 聚合根，见 4.1.3）。

#### 4.2.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /sites/site/list | GET | admin+readonly | 站点列表（enabled 筛选；实时投影 D-01；duplicates[] 重复定义呈现 D-03；v3.0：条目 +origin/legacy/siteType/loaded，顶层 +coverage〔配置加载目录检测结论，D-22〕与 unmanagedItems〔已移出清单，D-26〕；**v3.6：条目 +webServer、顶层 +webServers[]〔后端探测与能力，D-35〕**） |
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
| /sites/site/security-headers | POST | admin | 安全响应头管理（v3.0，D-27；**v3.6 扩为逐项自定义**：`items[]` 或兼容整组 `enabled`，D-33） |
| /sites/site/tls（v3.6） | POST | admin | TLS 版本与加密套件 + OCSP 装订（仅 nginx HTTPS server 块；D-34；⚠️A27） |
| /sites/site/migrate-config（v3.6） | POST | admin | 未加载配置块迁移（仅 nginx 单站点独占文件；D-36；⚠️A28） |
| /sites/log/tail | GET | admin+readonly | 访问/错误日志尾部（site_log_type；⚠️A15 路径解析链，D-07） |
| /sites/nginx/reload | POST | admin | 用户主动平滑 reload（D-05 失败语义） |
| /sites/php-pools/list | GET | admin+readonly（v3.5） | php-fpm pool 清单（实时读取，D-14；**v3.5：按 PHP 版本分组的完整投影 +phpVersion / managed / file / pm / 引用站点，query +phpVersion?，D-28**） |
| /sites/php-pools/detail | GET | admin+readonly（v3.5） | 单个 pool 详情（配置文件内容 + 表单管理键解析值 + 引用站点；D-28） |
| /sites/php-pools/create | POST | admin（v3.5） | 新建 pool（仅面板创建可管；poolPipeline 四步 + 重启该版本服务；D-28） |
| /sites/php-pools/update | POST | admin（v3.5） | 编辑 pool（仅 managed；只替换表单管理的键；D-28） |
| /sites/php-pools/delete | POST | admin（v3.5） | 删除 pool（仅 managed；引用守卫 SITE_022；D-28） |
| /sites/site/php-switch | POST | admin（v3.5） | 站点 PHP 版本切换（改写该 server 块全部 fastcgi_pass → WritePipeline → reload；D-29） |

**接口详情**（请求/响应/校验；全部写接口隐含 CSRF 与 AUTH_008 角色边界；携带 siteId 接口隐含 I-08 前置链（SITE_001/002）与写接口的 I-12/SITE_012、I-11 管线前置（SITE_003/SITE_004/SITE_013），不再逐条重复；**v3.0**：非站点配置文件内的 siteId 与被移出管理的站点视同不存在（I-14/I-15 → SITE_002）；可空字段显式 null；**v3.6**：站点后端按 `webServer` 分派——nginx 走既有 NginxGateway/WritePipeline 行为零变化；Apache/Caddy 走对应适配器（D-35，仅面板创建站点，能力矩阵外的操作 → SITE_029 WEB_SERVER_CAPABILITY_UNSUPPORTED data{backend, capability, message}；后端不可用 → SITE_030）；以下未标 v3.6 的接口对 nginx 语义不变，Apache/Caddy 不支持的项不逐条重复，统一按能力矩阵拒绝）：

- **GET /sites/site/list**：query `{enabled?(site_enabled)}`。处理：SiteScanner 即时扫描（D-01/D-03；v3.0 经 managedView 过滤；**v3.6 覆盖 nginx + Apache/Caddy 面板片段适配器扫描**）+ WebServerRegistry 探测各后端（D-35，不缓存）→ SiteProjector 组装 + enabled 筛选 + certRef 匹配纳管证书 → 聚合投影（同来源文件同 serverNames 全集聚合，按后端分别聚合不混组）→ 附带 nginx coverage、site_exclusion 清单、webServers[]。响应 data=`{nginxAvailable:boolean, items:[{serverNames, listen, root, enabled, certRef, certId?, certStatus?, proxy?, sourceFile, origin(site_origin), legacy(boolean), siteType(site_type|null), loaded(boolean|null), **webServer(web_server——v3.6)**, phpVersion(string|null), phpPool(string|null), blocks:[{siteId, listen, enabled, certRef, certId?, certStatus?, webServer(web_server——v3.6), phpVersion, phpPool}]}], duplicates:[{serverNames, listen, files[], **webServer(web_server)——v3.6**}], coverage:{...既有不变，nginx 加载结论}, unmanagedItems:[{id, sourceFile, serverNames[], movedAt}], **webServers:[{type(web_server), available(boolean), reason(string|null), version(string|null), configRoot(string|null), capabilities:object}], generatedAt}`（v3.6 additive 字段标粗；单块条目 blocks 1 元素；nginx 二进制不可用时 nginx items 为空但 Apache/Caddy 可用后端站点仍可列出、coverage 与 unmanagedItems 照常返回；`nginxAvailable` 保留兼容=`webServers[nginx].available`）。审计：—（查看类）。
- **GET /sites/site/detail**：query `{siteId}`。响应 data=`{...list 项全字段（含 origin/legacy/siteType/loaded/phpVersion/phpPool、**v3.6 webServer**）, securityHeaders:{enabled:boolean, panelManaged:boolean, **items:[{name, value(string|null), enabled, managed}]——v3.6**}, **tls:{...TlsState 或 null——v3.6（仅 nginx 且已启用 HTTPS 的块返回对象；见 4.2.1 字段清单与 D-34）}**, phpVersion, phpPool, phpCustom, phpInconsistent, locations[]（每项含 fastcgiPass 时为该 location 的 PHP 处理标记；证书引用仍在 certRef，不新增字段）, rawBlocks[], listen 全量声明}`（块级粒度：securityHeaders/tls 为当前 siteId 所指 server 块的状态；Apache/Caddy 站点或非 HTTPS 站点 `tls` 恒为 null、`securityHeaders` 为全空/enabled=false 的占位对象且 `items` 空数组（能力不支持，读取如实空态，写操作 SITE_029））。审计：—（查看类）。
- **POST /sites/site/create**：req `{type(site_type), serverNames[], listen, root?(type=static 必填), poolName?(type=php_fpm 必填), phpVersion?(v3.5，type=php_fpm 可选——缺省按 poolName 在清单中唯一确定，跨多版本同名且未指定 → AUTH_012 field=phpVersion), upstream?(type=reverse_proxy 必填), hostHeader?, websocket?, **webServer?(web_server，v3.6，默认 nginx)**}`。校验：type ∈ site_type；webServer 值域（AUTH_012 field=webServer）→ 后端可用（不可用 → **SITE_030** data{backend, reason}）→ 模板被后端支持（Apache/Caddy 仅 static/reverse_proxy；php_fpm → **SITE_029** capability=php_fpm）；域名形态（SITE_007）/端口（SITE_006）/根目录存在性/上游形态（SITE_008）/pool 实况存在（SITE_009）；D-15 同主域名+端口防重（SITE_005，data.existingSiteId / data.unmanaged / **webServer〔v3.6，命中站点所属后端〕**；跨全部在管后端全量扫描统一判定）。执行：nginx 走 v3.0 修订流程（ManagedWriteDir 择定写入目录 → 面板标记模板 `# dougong: site type=<type>` + 空行 → 写入 `{写入目录}/dougong-{主域名}.conf` → WritePipeline + reload）；**Apache/Caddy 走对应适配器（D-35：按 `APACHE_SITE_LAYOUT` / `CADDY_SITE_LAYOUT` 生成带 `# dougong: site type=<type>` 面板标记的站点文件 → 适配器校验（失败恢复快照）→ 重启服务（RestartUnit，连接短暂中断））**。响应 data=`{siteId, type, serverNames, listen, sourceFile, sourceDir, **webServer**}`。审计：site_created（change，detail={type, sourceDir, **webServer**（非 nginx 时）}）。**v3.5 就地新建 pool 调用次序**：同前（先 phpPoolCreate 再 siteCreate；失败不回滚 pool；SITE_009）。
- **POST /sites/site/update**：req `{siteId, serverNames[], listen[], root}`。校验：域名/端口/根目录（SITE_006/007，R-14）。执行：SiteEditService 字段级语义写回——重新序列化指令树（I-09 Raw 保全）→ WritePipeline（R-06 四步，I-10 隔离）→ reload。响应 data=`{siteId, serverNames, listen, root}`（新值）。审计：site_updated（change，detail={fields:[...]}）。
- **POST /sites/proxy/update**：req `{siteId, upstream, hostHeader?, websocket?}`。校验：站点存在反代段（无 proxy → SITE_002 语义拒绝）；upstream 形态（SITE_008）。执行：主反代段参数语义写回（I-09/I-10/I-11）→ reload。响应 data=`{siteId, proxy:{upstream, hostHeader, websocket}}`。审计：proxy_updated（change）。**M3 验收主场景**：本接口改写反代地址 → `nginx -t` 通过且站点生效、其余站点 byte/语义级无变化（R-16/D-04）。
- **GET /sites/site/source**：query `{siteId}`。校验：来源文件可读。响应 data=`{siteId, sourceFile, content, baseMtime, size}`（超 SOURCE_SIZE_LIMIT 拒绝 SITE_014，D-06）。审计：—（打开未变更）。
- **POST /sites/site/source-save**：req `{siteId, content, baseMtime}`。校验：content UTF-8 且 ≤1MiB（SITE_014）；baseMtime 与当前文件 mtime 一致（SITE_010，data.currentMtime——外部修改检测，D-06）。执行：解析校验（`nginx -t` 语义前置——直接写临时副本执行校验，不合法拒收 SITE_003 语义但不落盘）→ WritePipeline 落盘 → reload。响应 data=`{siteId, baseMtime}`（新基线）。审计：site_source_saved（change，detail={size}）。
- **POST /sites/site/enable** / **POST /sites/site/disable**：req `{siteId}`。执行：D-16 序列化注释/还原该 server 块 → WritePipeline → reload；重复启用（已 enabled）幂等成功（D-16/I-06 实况语义）。响应 data=`{siteId, enabled}`（新投影值）。审计：site_enabled / site_disabled（change）。**v3.6**：Apache/Caddy 站点经适配器启停其面板片段（启用/禁用文件后缀或标记等价形式由适配器内部决定，能力位 enable_disable=true；校验失败恢复写前快照）。
- **GET /sites/site/remove-preview**（v3.0，D-24/D-25/D-26；admin）：query `{siteId}`。处理：I-08 寻址 → 聚合组（同文件同 server_name 全集的全部 server 块，含停用块）→ SiteOriginResolver → 按来源评估对应动作的全部前置（只读，不产生任何副作用；真正执行时服务端按同一函数重新校验，不信任预检）；根目录处理预检=本模块业务守卫（no_root / multiple_roots / shared_root / protected〔面板自身目录〕）→ 通过后调用 `TrashIntake.CheckTrashable`（file-manager 结构性校验，只读）。响应 data=`{siteId, origin(site_origin), legacy(boolean), siteType(site_type|null), sourceFile, serverNames[], action("delete"|"unmanage"——由 origin 决定), fileShared(boolean——配置文件内存在不属于本聚合组的 server 块), otherSites:[{siteId, serverNames[]}], root(string|null——聚合组内首个非空 root), rootTrashable(boolean——「同时把网站根目录移入回收站」能否勾选), rootTrashableReason(string|null——SITE_018 的 reason 码), rootTrashableCause(string|null——上游错误码 FILE_001/003/012/016 或 site_mgmt), rootTrashableMessage(string|null——面向用户的自然语言原因，可直接呈现), deployedCerts:[{certId, primaryDomain}]——满足统一判据任一条的 acme 证书：本站点任一 server 块的 ssl_cert 命中证书 storage_path，或证书 deploy_prev_refs 含本站点任一块 siteId 的键（与 site/unmanage 执行守卫同一判据、同一函数）, unmanageBlocked(boolean——deployedCerts 非空)}`。审计：—（查看类，未变更）。nginx 不可用不影响预检（纯读；CheckTrashable 亦只读）。
- **POST /sites/site/delete**（v3.0，D-25）：req `{siteId, trashRoot?: boolean（默认 false——true=同时把网站根目录移入文件管理的回收站）}`。校验（顺序即 D-25 编排第 (0) 步）：requireNginx（SITE_012）→ I-08 寻址（SITE_001/002）→ 聚合组 → origin=panel（否则 SITE_016 data{origin, expected:"panel", action:"delete"}）→ 文件独占（SITE_017 data.otherSites[]）→ trashRoot=true 时根目录处理预检（业务守卫 + CheckTrashable，不通过 → SITE_018 data{reason, cause, message}，整体不执行；**例外**：reason=not_exists〔根目录已不存在〕不作为拒绝——跳过根目录处理，data.rootTrashed=false 并在 warnings 以 kind=root_not_exists 告知）。执行（次序定稿，理由见 D-25）：removePipeline（SITE_013/SITE_003〔已自动恢复〕/SITE_012）→ 清除 deploy_prev_refs 键 → reload → （trashRoot=true 且 reload 成功）`TrashIntake.TrashDirectory` → 审计。响应 data=`{siteId, sourceFile, deletedBlockIds:string[], backupFile:string——删除前配置快照路径, releasedCerts:[{certId, primaryDomain}], reloaded:boolean, rootTrashed:boolean——网站根目录是否已移入回收站, trashId:int64|null——回收站条目标识（可在文件管理的回收站中按它找到）, trashOriginalPath:string|null, trashSize:int64|null, warnings:[{kind, message}]}`；warnings.kind ∈ root_trash_failed（移入回收站失败：目录仍在原位置 + 原因 + 可到文件管理手动处理）/ root_not_exists / root_trash_skipped（重载失败故未处理根目录）/ cert_ref_clear_failed。失败语义：SITE_003=配置已恢复、站点仍在、根目录与证书关系均未触动；SITE_004=配置已删除且不回滚、根目录未处理（仍在原位置），data=`{output, sourceFile, deletedBlockIds, backupFile, releasedCerts, rootTrashed:false, warnings}`（界面据此提示手动重载后再处理目录）；移入回收站失败不是错误码——站点删除成立，结果经 warnings 如实带出（不包装成整体失败，也不静默）。审计：site_deleted（change，detail={origin, legacy, sourceFile, blocks, trashRoot, rootTrashed, trashId, trashOriginalPath, reload:"ok"|"failed", releasedCerts, warnings}（trashOriginalPath 为固定字段：已移入时为入站真实路径，未移入时为 null）；配置删除事实成立即记，含重载失败路径）。file-manager 另记一条入站审计（source=site_mgmt），两条互为补充。**强确认为前端契约**（NModal 两段警示 + 输入主域名解锁，D4 定），服务端守卫=来源/文件独占/根目录处理预检三重校验。
- **POST /sites/site/unmanage**（v3.0，D-26）：req `{siteId}`。校验：I-08 寻址（SITE_001/002）→ 聚合组 → origin=existing（否则 SITE_016 data{origin, expected:"existing", action:"unmanage"}）→ 证书守卫（统一判据，与 remove-preview 的 deployedCerts 同一函数：任一块 ssl_cert 命中 acme 证书 storage_path，或任一 acme 证书的 deploy_prev_refs 含本站点块的键 → SITE_019 data.certs[]）。执行：INSERT OR IGNORE site_exclusion → 清除该站点各块的 deploy_prev_refs 键（统一判据下守卫通过即无键可清，此步为防御性操作；失败记日志不影响结果）。响应 data=`{siteId, sourceFile, serverNames[], exclusionId}`。不触达 nginx（nginx 不可用亦可执行）、不改文件、不 reload。审计：site_unmanaged（change，detail={sourceFile, serverNames}）。幂等：重复移出成功（同一 exclusionId）。
- **POST /sites/site/manage**（v3.0，D-26）：req `{id: integer}`（int64，site_exclusion.id，自 unmanagedItems[].id 取得）。执行：DELETE WHERE id=?。响应 data=`{id, restored:boolean}`（影响 0 行 → restored=false，幂等成功——记录已不存在即已是管理状态）。不触达 nginx。审计：site_managed（change，detail={id}；仅 restored=true 时记）。
- **POST /sites/site/security-headers**（v3.0，D-27；**v3.6 扩为逐项自定义，D-33，⚠️A27**）：req `{siteId, enabled?:boolean, items?:[{name, value, enabled}]}`。校验：I-08 寻址；站点后端 nginx（否则 SITE_029 capability=security_headers）；`enabled` 与 `items` 互斥且必居其一（同时提供或均不提供 → AUTH_012 field=items/exceptions）；**legacy 模式**（仅 enabled）：enabled=true 时该 server 块须已启用 HTTPS（任一 listen 声明含 `ssl` 词元或存在 ssl_certificate 指令，否则 SITE_015 data.reason=no_https）；**items 模式**（全量期望集）：items 每项 name ∈ `SECURITY_HEADER_NAMES`（不区分大小写归一为规范名，重复 name → AUTH_012 field=items[i].name）；value 非空 ≤ `SECURITY_HEADER_VALUE_MAX`=256、不含控制字符/CR/LF（AUTH_012 field=items[i].value）；按头名白名单校验——HSTS `^max-age=[0-9]+(\s*;\s*includeSubDomains)?(\s*;\s*preload)?$`、X-Content-Type-Options ∈ {nosniff}、X-Frame-Options ∈ {DENY, SAMEORIGIN}、Referrer-Policy ∈ 8 值白名单（不合法 → AUTH_012 field=items[i].value）；仅 `enabled=true` 的 HSTS 项要求块已启用 HTTPS（否则 SITE_015 data.reason=no_https；其余三项不要求）；I-12/SITE_012、I-11 管线前置。执行（SecurityHeadersService）：读当前块内 add_header 状态 → **legacy**：同 v3.0（开启：四项预设中块内无同名的各插入预设、已有同名记入 kept；关闭：取值==预设的整行移除、不同者记入 kept）；**items 模式**：逐项处理——enabled=true 且块内有面板形态行（`add_header <名> "<值>" always`）→ 值不同则原位改（记 updated）/相同不动；无面板形态行但有非面板形态同名行 → 不覆盖、计入 kept、不另插入；全无 → 在块体首部插入（记 applied）；enabled=false 且有面板形态行 → 整行移除（记 removed）；仅有非面板形态同名行 → 保留计入 kept；零变更（applied/updated/removed 均空）→ 不经管线、不 reload、不记审计，直接返回。有写回 → 序列化（I-09/I-10）→ WritePipeline（SITE_003/SITE_013）→ 审计 → reload（SITE_004 配置保留）。响应 data=`{siteId, enabled(写后 HSTS 状态，兼容), items:[{name, value, enabled, managed}], applied:string[], updated:string[], removed:string[], kept:string[]}`（applied=插入 / updated=原位改值 / removed=移除 / kept=保留的头名）。审计：site_security_headers_updated（change，detail={mode:"legacy"|"items", enabled[], applied[], updated[], removed[], kept[]}）。停用中的站点（dormant 块）同样可配置；聚合条目的 80 与 443 块各自独立（按 siteId 作用一个 server 块）。
- **POST /sites/site/tls**（v3.6，admin+CSRF；D-34，⚠️A27）：req `{siteId, protocols?, cipherPreset?, cipherString?, ocspStapling?}`（至少提供一项，否则 AUTH_012）。校验：I-08 寻址（SITE_001/002）→ 站点后端 nginx（否则 SITE_029 capability=tls〔仅 OCSP 时取 ocsp〕）→ nginx 可用（SITE_012）→ server 块已启用 HTTPS（否则 **SITE_027** data.reason=no_https）→ 字段校验：`protocols` 为非空无重复数组 ⊆ `TLS_PROTOCOL_VALUES`={tls12,tls13}（AUTH_012 field=protocols）；`cipherPreset` ∈ `TLS_CIPHER_PRESETS`={default, modern, intermediate, custom}（AUTH_012 field=cipherPreset）；custom 时 cipherString 必填且匹配 `TLS_CIPHER_STRING_PATTERN`（`^[A-Za-z0-9:_\-!+.,= ]{1,512}$`，不含 `;`、引号、换行），非 custom 时不得传非空 cipherString（AUTH_012 field=cipherString）；`ocspStapling=true` 时依次校验前置（**SITE_028** data.reason）：块存在 ssl_certificate（否则 no_certificate）→ 该路径文件可读且 PEM 可解析出 ≥2 张证书（缺/不可读/不可解析 cert_unreadable；链不足 2 certificate → chain_incomplete）→ 块内已有 resolver 指令或 `/etc/resolv.conf` 的 nameserver 行得到 ≥1 个合法 IP（否则 no_resolver）。执行（TLS 服务，span 定点替换/插入，Raw 保全，I-09/I-10）：protocols → 按 tls12 在前固定序写 `ssl_protocols TLSv1.2 TLSv1.3;`（`TLS_PROTOCOL_TOKENS` 映射）；cipherPreset=default → 移除既有 `ssl_ciphers` 指令；其余 → 写 `ssl_ciphers "<字符串>";`（modern/intermediate 用 `TLS_CIPHER_PRESETS` 预设常量；custom 用入参；TLS1.3 套件跟随 OpenSSL 默认不单独配置）；ocspStapling=true → 确保 `ssl_stapling on;`、`ssl_stapling_verify on;`、`ssl_trusted_certificate <ssl_certificate 值>;`，块内无 resolver 时补 `resolver <nameservers 空格分隔> valid=300s;`（`OCSP_RESOLVER_VALID`）；ocspStapling=false → 仅移除 `ssl_stapling` 与 `ssl_stapling_verify` 两行（保留 trusted_certificate 与 resolver）；零变更不写回（幂等）；有变更 → WritePipeline（SITE_003/SITE_013）→ reload（SITE_004 配置保留）→ 审计。响应 data=`{siteId, tls:TlsState}`；**TlsState**=`{supported:boolean, https:boolean, protocols:[tls_protocol], protocolsSource:"panel"|"config"|"default", cipherPreset:"default"|"modern"|"intermediate"|"custom"|"config", cipherString:string|null, ocspStapling:{enabled, verify, trustedCertificate:string|null, resolverConfigured:boolean}}`（全读时推导零存储；`site/detail.tls` 同形状；config=非面板预设手工配置，default=无 ssl_protocols 或已移除 ssl_ciphers）。审计：site_tls_updated（change，detail={siteId, protocols?, cipherPreset?, changed:boolean}）与 site_ocsp_updated（change，detail={siteId, enabled, changed:boolean}——仅当本次请求提供 ocspStapling 时记；两码同一请求有变更时各记一条）。dormant 块同样可配置；仅 nginx HTTPS server 块。
- **POST /sites/site/migrate-config**（v3.6，admin+CSRF；D-36，⚠️A28）：req `{siteId}`。校验顺序：I-08 寻址（SITE_001/002）→ 站点后端 nginx（否则 **SITE_031** reason=unsupported_backend data.otherBackend）→ nginx 可用（SITE_012）→ 加载结论 `coverage.status=ok`（否则 SITE_031 reason=coverage_not_ok data.coverageStatus）→ 站点当前 `loaded=false`（否则 SITE_031 reason=already_loaded）→ 源文件非面板自有配置块（否则 SITE_031 reason=panel_owned）→ 文件独占：该来源文件内全部 server 块均属本站点聚合组（否则 SITE_031 reason=file_shared data.otherSites[]）→ 目标目录：`ManagedWriteDir` 在 status=ok 下返回候选目录（无候选 → SITE_031 reason=no_writable_dir data{mainConf, dirs}）；targetDir ≠ sourceDir（否则 SITE_031 reason=same_dir）；目标文件名：优先原文件名，若 `nginxx.DirAcceptsFile(report, targetDir, baseName)` 为否则改用 `dougong-{规范化主域名}.conf`（仍不被接受 → SITE_031 reason=no_writable_dir）；目标文件已存在 → SITE_031 reason=target_exists data.toFile。执行：写前快照源文件至 `conf.backup/{原基名}/{unixnano}.conf`（失败 SITE_013）→ 移动文件（rename；跨设备 EXDEV 回退「临时文件复制到目标目录 + 原子改名 + 删除源」；失败恢复快照并 **SITE_032** reason=move_failed）→ `nginx -t`（失败：把文件移回原路径 + 恢复原位置并报 **SITE_003** data.errors/diff；移回失败 → SITE_032 reason=rollback_failed data{fromFile, toFile}）→ **重映射证书 `deploy_prev_refs`**：对 certificate 全表逐行把 map 中键 `oldFile#i` 改为 `newFile#i`（同序号；逐行 UPDATE；失败不阻断，warnings += `cert_ref_remap_failed`，见 5.2 SQL #14）→ pruneBackups（D-04）→ reload（失败保留新位置 + SITE_004 语义，data 含 oldSiteId/newSiteId/fromFile/toFile/targetDir/backupFile/reloaded:false）→ 审计。响应 data=`{oldSiteId, newSiteId, mappings:[{oldSiteId, newSiteId}], fromFile, toFile, targetDir, backupFile, reloaded:boolean, warnings:[{kind, message}]}`（mappings 为聚合组内全部块旧→新标识，按序号升序；迁移后 `loaded=true`，源文件内容字节不变 R-16；origin/legacy/siteType 由文件内容与文件名保持；旧 siteId 不再可用，列表刷新后按新 siteId 寻址；第二次迁移 → SITE_031 reason=already_loaded）。并发：迁移对源/目标文件加进程内路径锁。审计：site_config_migrated（change，detail={oldSiteId, newSiteId, fromFile, toFile, reloaded}）。
- **GET /sites/log/tail**：query `{siteId, type(site_log_type), lines?(默认 100，上限 1000)}`。处理：⚠️A15 路径解析链（server 块指令 → 默认路径回退）→ 仍缺失 SITE_011（D-07）；读取尾部 lines 行。响应 data=`{siteId, type, logPath, lines:[{ts?, text}], truncated}`（无时间戳行原样呈现）。审计：—（查看类）。
- **POST /sites/nginx/reload**：无 req。执行：nginx reload；成功 data=`{reloaded:true}`；失败 SITE_004（配置保留语义 D-05，data.output）。审计：nginx_reloaded（change；失败亦记，result=failure）。
- **GET /sites/php-pools/list**（v3.5：admin+readonly；D-28）：query `{phpVersion?}`（按版本过滤）。**v3.5 补充**：`versionSourceAvailable:boolean` 为 list 统一响应字段（env-mgmt PHP 版本清单读取成功 true / 读取失败 false；失败时 phpVersions 为空数组，不虚构已装版本，pool 清单照常返回）。处理：PhpFpmGateway 按版本目录读取 pool 文件（`/etc/php/{X.Y}/fpm/pool.d/*.conf` + 既有解析根）→ 解析 `[pool]` 段名、listen、user / group、pm 与进程数、限额、首行面板标记 → managed 判定（标记存在且版本一致）→ 引用站点（PhpVersionUsageResolver 全量扫描 fastcgi_pass 按 listen 值匹配，含已移出管理站点与面板自有配置块，`nonSite=true`）→ 按 (phpVersion, pool 名) 排序（版本升序、保留名 www 在前）。响应 data=`{pools:[{name, socket, phpVersion, managed, file, user, group, pm, pmMaxChildren, pmStartServers, pmMinSpare, pmMaxSpare, pmMaxRequests, pmProcessIdleTimeout, limits:{uploadMaxFilesize, postMaxSize, memoryLimit, maxExecutionTime}, reserved:boolean, references:[{siteId, serverNames[], sourceFile, nonSite}], siteCount:int}], phpVersions:[{version, default}], defaultPhpVersion: string|null, multiVersionSupported: boolean, versionSourceAvailable: boolean, generatedAt}`（name / socket 为 v1.0 既有字段保留；其余为 v3.5 additive；无 pool 返回空数组；phpVersions 来自 env-mgmt 读契约——读取成功时 `versionSourceAvailable=true`，读取失败时 `versionSourceAvailable=false` 且 phpVersions 为空数组，pool 清单照常返回）。审计：—（查看类）。
- **GET /sites/php-pools/detail**（v3.5，admin+readonly；D-28）：query `{phpVersion, pool}`（phpVersion 可省——pool 名在清单中唯一时自动确定，跨版本同名且未指定 → AUTH_012 field=phpVersion）。校验：pool 存在（SITE_009，data +phpVersion / pool）。处理：读 pool 文件（≤ POOL_CONTENT_MAX_BYTES；超出 → content=null、tooLarge=true）→ 解析表单管理键当前值 + managed 判定 + 引用站点（同 list）。响应 data=`{phpVersion, pool, file, managed, reserved:boolean, content: string|null, tooLarge:boolean, settings:{user, group, pm, pmMaxChildren, pmStartServers, pmMinSpare, pmMaxSpare, pmMaxRequests, pmProcessIdleTimeout, uploadMaxFilesize, postMaxSize, memoryLimit, maxExecutionTime}, references:[{siteId, serverNames[], sourceFile, nonSite}], generatedAt}`（原文件内非管理键不在 settings 呈现，仅在 content 原文中可见）。审计：—（查看类）。
- **POST /sites/php-pools/create**（v3.5，admin+CSRF；D-28）：req `{phpVersion, name, user?, group?, pm, pmMaxChildren?, pmStartServers?, pmMinSpare?, pmMaxSpare?, pmMaxRequests?, pmProcessIdleTimeout?, uploadMaxFilesize?, postMaxSize?, memoryLimit?, maxExecutionTime?}`（user / group 缺省 www-data；dynamic 须给四进程数；static 须 pmMaxChildren；ondemand 须 pmProcessIdleTimeout；限额缺省取编译期模板默认值 64M / 64M / 256M / 30）。校验：phpVersion 格式（AUTH_012）→ 该版本已装（env-mgmt 读契约；未装 → SITE_025）→ pool 目录存在（否则 SITE_023 data.reason=pool_dir_missing）→ pool 名（POOL_NAME_PATTERN、≠ www、同名文件不存在——不合 → AUTH_012 field=name）→ 用户 / 组存在（AUTH_012 field=user / group）→ 进程数组合 / 限额格式（AUTH_012 字段级）→ nginx 可用（SITE_012，I-12 全写接口前置；pool 写入本身经 poolPipeline 执行 `php-fpm{X.Y} -t` + RestartUnit，不 reload nginx，D-28 ⑧）。执行：poolPipeline（D-28 ⑧：快照 → 原子写 `{pool.d}/{name}.conf` → `php-fpm{X.Y} -t` → 失败恢复 SITE_023 → RestartUnit）→ 审计。响应 data=`{phpVersion, pool, file, serviceRestarted:boolean, warnings:[]}`（服务未运行 → serviceRestarted=false、warnings 含 `service_not_running`）。审计：php_pool_created（change，detail={phpVersion, pool, pm}）。**调用次序与不回滚（v3.5 补充）**：建站弹窗内就地新建 pool 时，前端先调用本接口（phpPoolCreate）完成 pool 创建，再由管理员提交 siteCreate（POST /sites/site/create）；本接口失败时建站表单保持打开、已填内容不丢、建站不自动提交（PageSpec admin 4.5.2）；建站提交失败不回滚已建成的 pool（pool 已独立落盘，保留可选）。
- **POST /sites/php-pools/update**（v3.5，admin+CSRF；D-28 ⑥）：req 同 create（无需改 name / phpVersion，作为寻址键）。校验：pool 存在（SITE_009）→ managed（否则 SITE_021）→ 字段校验同 create → 至少一项有变化（否则 AUTH_012 field=values）。执行：读原文件 → 仅替换表单管理的键（已有键原位改值、缺键按模板键序补入、pm 模式切换移除不适用键；文件内其余行原样保留）→ poolPipeline → 审计。响应 data=`{phpVersion, pool, file, changed:[键名], serviceRestarted:boolean, warnings:[]}`。审计：php_pool_updated（change，detail={phpVersion, pool, changed}）。
- **POST /sites/php-pools/delete**（v3.5，admin+CSRF；D-28 ⑦）：req `{phpVersion, pool}`。校验：pool 存在（SITE_009）→ managed（否则 SITE_021）→ **引用守卫**：references 非空 → SITE_022 data.sites[] + data.references[]（含已移出管理站点与面板自有配置块）→ nginx 可用（SITE_012，I-12 全写接口前置；pool 删除本身经 poolPipeline，不 reload nginx，D-28 ⑧）。执行：poolPipeline 删除形态（快照 → 删文件 → `php-fpm{X.Y} -t` → 失败恢复 SITE_023 → RestartUnit）。响应 data=`{phpVersion, pool, serviceRestarted:boolean, warnings:[]}`。审计：php_pool_deleted（change，detail={phpVersion, pool}）。
- **POST /sites/site/php-switch**（v3.5，admin+CSRF；D-29 ②）：req `{siteId, pool, phpVersion?}`。校验：I-08 寻址（SITE_001/002）→ nginx 可用（SITE_012）→ 该 server 块存在 PHP 处理 location（无 fastcgi_pass → SITE_026）→ 目标 pool 存在（SITE_009，含 phpVersion 缺省解析——跨多版本同名且未指定 → AUTH_012 field=phpVersion）→ 目标 PHP 版本已装（env-mgmt 读契约；未装 → SITE_025；读契约失败 → SITE_025 data.reason=version_source_unavailable）。执行：改写该 server 块内**全部** fastcgi_pass 指令值为目标 pool 的 listen 值（保留原写法：原值 `unix:` 前缀 → `unix:<listen>`，否则裸 `<listen>`）→ WritePipeline（R-06 四步，I-11）→ reload（D-05：SITE_004 配置保留）→ 审计。响应 data=`{siteId, phpVersion, pool, fastcgiPass, changedLocations:int, serviceRunning:boolean|null, warnings:[]}`（目标版本服务未运行 → warnings 含 `service_not_running`，不自动启动，放行）。审计：site_php_switched（change，detail={siteId, from:{phpVersion, pool}, to:{phpVersion, pool}}）。

**跨接口复用规则**：扫描与投影统一 SiteScanner/SiteProjector（D-01/D-03，list/detail/create 防重/引用推导共用同一扫描结果——单请求内一次扫描多次消费；v3.0：managedView 单一入口，I-15；**v3.6：扫描与投影经 WebServerRegistry 聚合各后端适配器，按后端分别聚合不混组**）；站点来源统一 SiteOriginResolver（D-24，list/detail/remove-preview/delete/unmanage 共用）；配置加载结论统一 IncludeDetector（D-22，list 的 coverage、item.loaded、create 与 OHS 写入目录择定、HTTP-01 候选限定共用同一请求内结论；v3.6 迁移 site/migrate-config 与 `nginxx.DirAcceptsFile` 同源）；配置写回统一 WritePipeline（D-04/I-11，全部 nginx 写接口与 cert/deploy/undeploy 共用；删除走 removePipeline）；**v3.6：后端分派统一 WebServerRegistry（D-35，能力位守卫 SITE_029/030、探测 webServers[]、各适配器校验失败恢复写前快照）；站点 PHP 版本推导在 Apache/Caddy 站点恒为 null（能力不支持）**；移除前置校验统一 SiteRemoveService.assess（remove-preview 与 delete/unmanage 共用同一函数，预检只读、执行重校；Apache/Caddy 面板创建站点按 D-35 ⑨ 可删，root 由适配器投影提供）；网站根目录移入回收站统一经 file-manager TrashIntake（CheckTrashable 预检 / TrashDirectory 执行，main 装配注入）；日志路径解析统一 LogTailService（⚠️A15/D-07）；审计统一 AuditService.Record（D-12）。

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
PhpFpmGateway { ListPools() ([]{name, socket}, error) }   // pool 实况读取（D-14；v3.5 起 legacy 视图形状保留）
// v3.5 PHP-FPM pool 管理（D-28；adapter/phpfpm 扩展；文件 IO / 命令 / os/user 查询均经注入面；R-08 参数数组）
PhpFpmGateway {
  ListPoolsByVersion(ctx) ([]PoolDetail, error)   // 按版本目录读取：/etc/php/{X.Y}/fpm/pool.d/*.conf（版本由路径段得出）+ 既有解析根（RHEL 只读，phpVersion=""）；
                                                   // PoolDetail{PhpVersion, Name, Socket, File, Managed, Reserved, User, Group, PM, PMValues{}, Limits{}, ParseError string}
  ReadPoolFile(ctx, file) (content string, size int64, err error)   // 读取 pool 文件原文（detail；上限 POOL_CONTENT_MAX_BYTES 由 service 层判定）
  WritePoolFile(ctx, file, content string) error   // 原子写（同目录临时文件 + rename，0644）；新建 / 编辑 / 删除（删除 = RemovePoolFile）均经此族
  RemovePoolFile(ctx, file) error
  TestPoolConfig(ctx, phpVersion) (ok bool, output string, err error)  // php-fpm{X.Y} -t 参数数组（/usr/sbin/php-fpm{X.Y} 缺席 → 错误如实，调用方映射 SITE_023 reason=test_binary_missing）
  PoolDir(phpVersion) (dir string, exists bool)   // /etc/php/{X.Y}/fpm/pool.d（不存在 → exists=false，调用方映射 SITE_023 reason=pool_dir_missing）
}
// v3.5 进程内读契约（D-30）
PhpVersionSource { InstalledPhpVersions(ctx) (PhpVersionFacts, error) }   // 消费（env-mgmt 提供；Facts{versions[] 升序, default, multiVersionSupported}）
PhpVersionUsage  { VersionInUse(ctx, phpVersion string) (inUse bool, sites []string, err error) }  // 提供（接口定义在 env-mgmt 4.1.5；本模块 Service 以编译期断言满足；事实源=全量扫描 fastcgi_pass 推导）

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
nginxx.DirAcceptsFile(report, dir, baseName) bool   // v3.6（D-36）：∃ 边 Dir==dir ∧ Base 含通配符 ∧ Match(Base, baseName) ∧ Context 末位=="http"

// v3.6 多 Web 服务器适配（D-35；进程内适配层，非 SQL；nginx 适配器封装既有 NginxGateway，行为零变化）
WebServerAdapter {
  Type() web_server                                         // nginx | apache | caddy
  Probe(ctx) (BackendStatus, error)                         // BackendStatus{Type, Available, Reason, Version, ConfigRoot}
  Capabilities() map[string]bool                            // WEB_SERVER_CAPABILITIES 对应后端子集（能力键见 D-35 ①）
  Scan(ctx) ([]SiteSnapshot, []DuplicateDef, error)         // 扫描在管站点（nginx 既有 ScanDirs+Parse+ExtractSites；Apache/Caddy 仅扫描其面板片段目录内带 `# dougong: site` 标记的站点文件）
  FindDuplicate(ctx, serverNames, listen) (existing *SiteRef, unmanaged bool, err error)  // D-15 防重：跨全部在管后端统一判定
  Create(ctx, spec SiteCreateSpec) (CreateResult, error)    // 按模板生成带面板标记的站点文件 → 校验 → 失败恢复写前快照 → 重启服务（RestartUnit）
  Toggle(ctx, siteId, enable bool) error                    // 启停（Apache/Caddy 适配器内部实现其禁用形态）
  UpdateProxy(ctx, siteId, proxy ProxySpec) error
  UpdateBasic(ctx, siteId, spec BasicSpec) error            // 能力位 basic_edit（Apache/Caddy false）
  ReadSource / SaveSource(ctx, siteId, ...)                 // 能力位 source_edit（Apache/Caddy false）
  DeployCert(ctx, siteId, certPath string) error            // 写入证书路径引用 → 校验 → 重启服务（RestartUnit）（deploy_prev_refs 语义由 service 层统一）
  UndeployCert(ctx, siteId, prevRef string) error
  Delete(ctx, siteId) (DeleteResult, error)                 // 删除站点文件 → 校验 → 重启服务（RestartUnit）；root 投影供 D-25 根目录处理使用
  Validate(ctx) (ok bool, output string, err error)         // nginx -t / apachectl configtest|httpd -t / caddy validate --config <Caddyfile> --adapter caddyfile
  Restart(ctx) (output string, err error)                   // nginx reload / Apache、Caddy 经既有 service-mgmt SysdGateway.RestartUnit 重启 apache2 / httpd / caddy 服务（参数数组，R-08；连接会短暂中断；graceful reload 列二期——SysdGateway 无 ReloadUnit）
  ReadSecurityHeaders / ApplySecurityHeaders / ReadTls / ApplyTls / MigrateConfig   // 仅 nginx 适配器实现；其余后端 Capabilities 为 false → SITE_029
}
WebServerRegistry {
  Adapters() []WebServerAdapter                              // 固定 nginx/apache/caddy 顺序
  ByType(t web_server) (WebServerAdapter, bool)
  ProbeAll(ctx) []BackendStatus                              // site/list 的 webServers[] 数据源（每请求实时探测，不缓存）
  Resolve(siteId) (WebServerAdapter, error)                  // 写/读接口 I-08 后按站点后端分派
}
// 适配器配置键（3.4 常量/配置键表 v3.6 行）：sites.nginx_bin（默认 nginx，既有）、sites.apache_bin（默认自动探测 apache2ctl/apachectl/httpd）、sites.caddy_bin（默认 caddy）、
//   sites.apache_conf_root（默认自动探测 /etc/apache2 或 /etc/httpd）、sites.caddy_conf_root（默认 /etc/caddy）、sites.conf_root（既有，nginx）；
//   布局常量：APACHE_SITE_FILE_TEMPLATE（Debian sites-enabled/dougong-{domain}.conf / RHEL conf.d/dougong-{domain}.conf）、CADDY_SITE_FILE_TEMPLATE（conf.d/dougong-{domain}.caddy）——发行版差异为实现期联网核对项
```

约束：WritePipeline 为全部配置写入唯一放行口径（I-11；删除走 removePipeline，无旁路）；`nginx -t`/reload 经 nginx 二进制参数数组执行（R-08 全项目命令纪律）；round-trip 保真由样本集验收兜底（idea.md §6 M3）；IncludeDetector 只读、永不写主配置；网站根目录只经 file-manager TrashIntake 移入回收站（本模块不直接删除，I-18）且过 D-25 业务守卫。关联域调用（出站）：AuditService.Record（account-auth OHS，R-03，D-12）；无其他出站。**被调用契约（进程内 OHS，消费方经 main 装配注入）**：①sitesvc.CreateSite ← app-mgmt（S-61-04）/ docker-mgmt（S-62-05）建站联动；②ConfigWritePipeline.Apply/Remove ← db-tools（D-21）；③**ManagedWriteDir 与 IncludeDetector 结论 ← db-tools（落地块目录选择）/ panel-core（挑战注入候选限定）——v3.0 新增，批2 已登记消费**；④AcmeGateway ← panel-core（ADR-029）。**v3.5**：pool 写入经 poolPipeline（快照 → 原子写 → `php-fpm{X.Y} -t` → 失败恢复 → RestartUnit，D-28 ⑧；与 WritePipeline 同构的独立管线，不混用 nginx -t）；站点 PHP 版本切换仍走 WritePipeline（改写 fastcgi_pass）。**被调用契约（v3.5 新增）**：⑤`PhpVersionUsage.VersionInUse` ← env-mgmt（PHP 版本卸载在用守卫，D-30）。**出站消费（v3.5 新增）**：env-mgmt `PhpVersionSource.InstalledPhpVersions`（D-30）；SysdGateway RestartUnit（service-mgmt 共享适配层，pool 变更后重启该版本服务——服务未运行不启动）；AuditService.Record（四新码）。**出站消费（v3.0，2026-11-30 用户裁决）**：file-manager TrashIntake（main 装配注入，接口定义在提供方 api-file-manager.md §4.3）。**v3.6**：`WebServerAdapter` + `WebServerRegistry` 为适配层技术资产（D-35；nginx 适配器封装既有 NginxGateway 行为零变化，Apache/Caddy 适配器新增；能力矩阵 `WEB_SERVER_CAPABILITIES` 统一守卫 → SITE_029/SITE_030）；Apache/Caddy 服务重启经 service-mgmt `SysdGateway.RestartUnit`（共享适配层、参数数组，连接短暂中断；graceful reload 列二期，非跨模块业务调用）；不新增跨模块 OHS 业务契约（`sitesvc.CreateSite` 被 app-mgmt/docker-mgmt 消费的契约仅增可选 `WebServer` 字段，缺省 nginx——两消费方零改动）；审计 `cert_exported`（security）/ `site_tls_updated` / `site_ocsp_updated` / `site_config_migrated` 入字典（api-account-auth.md v2.11）。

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
| POST /sites/site/create | 前端网站管理页（admin） | 三模板（site_type）；D-15 防重；v3.0：写入目录按加载结论择定（D-22，SITE_020）+ 面板标记（D-24）；消重登记优先级不变（D-03）；v3.1：SITE_005 data.unmanaged 标识命中已移出管理的站点；**v3.6：req +webServer?（默认 nginx；不可用 SITE_030；Apache/Caddy 仅 static/reverse_proxy，php_fpm → SITE_029）；SITE_005 data +webServer；响应 +webServer；非 nginx 经适配器写面板片段（D-35）** |
| POST /sites/site/update · POST /sites/proxy/update | 前端网站管理页（admin） | 结构化/反代参数语义写回（I-09 Raw 保全）；经 WritePipeline（D-04）；M3 验收主场景 |
| GET /sites/site/source · POST /sites/site/source-save | 前端网站管理页（admin） | Monaco 源码编辑；baseMtime 乐观锁（D-06）；保存前自动 `nginx -t` |
| POST /sites/site/{enable,disable} | 前端网站管理页（admin） | 启停投影状态机（D-16；停用≠删除）；幂等 |
| GET /sites/site/remove-preview（v3.0） | 前端网站管理页（admin） | 移除预检：来源与可用动作 / 文件是否含其他站点 / 根目录可否移入回收站（业务守卫 + file-manager CheckTrashable）/ 将解除的证书部署（D-24~D-26）；只读，执行时重校 |
| POST /sites/site/delete（v3.0） | 前端网站管理页（admin） | 删除面板创建站点：removePipeline（快照→删→校验→失败恢复）+ 解除证书部署 + reload + 可选把根目录移入文件管理回收站（D-25；移入失败=删除成立 + 告警）；SITE_016/017/018 守卫 |
| POST /sites/site/unmanage · POST /sites/site/manage（v3.0） | 前端网站管理页（admin） | 移出管理（存量导入站点；登记 site_exclusion，不改文件不 reload；SITE_019 证书守卫）/ 重新纳入（幂等）（D-26） |
| POST /sites/site/security-headers（v3.0） | 前端网站管理页（admin） | 安全响应头开关：固定预设四项、仅 HTTPS 块可开启（SITE_015）、同名头不覆盖、关闭只移除面板预设项（D-27）；**v3.6：扩 `items[]` 逐项自定义（D-33：四项白名单值校验、逐项增改删、非面板同名行保留 kept、HSTS 仍要求 HTTPS、零变更不审计；legacy `enabled` 兼容）；仅 nginx（否则 SITE_029）；响应 +items/updated** |
| POST /sites/site/tls（v3.6） | 前端网站管理页站点详情「TLS 与 OCSP」卡（admin） | TLS 版本（TLS1.2/1.3）+ 加密套件预设（default/modern/intermediate/custom）+ OCSP 装订（前置 SITE_028、resolver 来源、关闭仅移除 stapling 两行）；仅 nginx 且已启用 HTTPS（否则 SITE_027/SITE_029）；零变更幂等；响应 +TlsState；审计 site_tls_updated / site_ocsp_updated（D-34） |
| POST /sites/site/migrate-config（v3.6） | 前端网站管理页站点列表行操作「迁移到已加载目录」（admin） | 未加载配置块迁移：仅 nginx 单站点独占文件、coverage ok、loaded=false（SITE_031 各 reason）；快照 → 移动/复制原子落位 → nginx -t 失败移回恢复 → 重映射 certificate.deploy_prev_refs 键 → reload（SITE_004 保留新位置）；响应 old/new siteId 映射；审计 site_config_migrated（D-36） |
| GET /sites/log/tail | 前端网站管理页（两角色） | site_log_type；⚠️A15 路径解析链（D-07）；100/1000 行 |
| POST /sites/nginx/reload | 前端网站管理页（admin） | 平滑 reload；失败保留配置+报错（D-05） |
| GET /sites/php-pools/list、GET /sites/php-pools/detail（v3.5） | 前端网站管理页「PHP-FPM pool」区 / 站点详情 PHP 版本区（两角色） | pool 清单与详情零台账投影（按 PHP 版本分组；+managed / file / pm / 引用站点；detail 含配置文件原文 ≤64KiB）；ENV 读契约提供 PHP 版本（D-28/D-30）；list 顶层 `versionSourceAvailable:boolean`（phpVersions 读取成功 true / 读取失败 false，失败时 phpVersions 为空数组，pool 清单照常返回） |
| POST /sites/php-pools/create · update · delete（v3.5） | 前端网站管理页（admin） | pool 新建 / 编辑 / 删除：仅 managed（SITE_021）；引用守卫（SITE_022）；poolPipeline 四步 + 重启该版本服务（SITE_023/024；服务未运行不启动）；AUTH_012 字段级；审计 php_pool_created / updated / deleted（D-28） |
| POST /sites/site/php-switch（v3.5） | 前端站点详情 / 站点列表行操作（admin） | 站点 PHP 版本切换：改写该 server 块全部 fastcgi_pass → WritePipeline → reload（SITE_004 语义）；SITE_026 非 PHP 站点 / SITE_009 pool 不存在 / SITE_025 版本未装（不自动安装）；目标版本服务未运行带提示放行；审计 site_php_switched（D-29） |
| **PhpVersionUsage.VersionInUse（进程内 OHS，非 HTTP，v3.5 增量）** | **env-mgmt（PHP 版本卸载在用守卫，api-env-mgmt.md v1.11 4.1.5 / 5.1）** | **该版本是否仍被 nginx 配置引用 + 站点清单（事实源 = 全量扫描 fastcgi_pass 推导，含已移出管理站点与面板自有配置块；不缓存）；接口定义在 env-mgmt、本模块 Service 以编译期断言满足、main 装配注入；Go 包依赖方向为单向 site-mgmt → env-mgmt（D-30）** |
| **env-mgmt PHP 版本清单读契约（进程内，非 HTTP，v3.5 新增消费）** | **本模块（站点 PHP 版本切换 / pool 归属版本校验 / site/create 的 phpVersion）** | **`PhpVersionSource.InstalledPhpVersions(ctx)` → `{versions[], default, multiVersionSupported}`（提供方登记 api-env-mgmt.md v1.11 5.1）；读取失败 → SITE_025 data.reason=version_source_unavailable（D-30）** |
本模块对外 OHS 服务契约：v1.1 AcmeGateway + nginx 安全写回向 panel-core（ADR-029）；v2.8 ConfigWritePipeline 泛化管线向 db-tools；**v3.0 建站能力登记（app-mgmt/docker-mgmt）+ 写入目录选择与加载结论供给（db-tools/panel-core）；v3.2 +PanelCertRecordReader（证书行与材料只读读取，panel-core cert/deploy 消费）；v3.5 +PhpVersionUsage（PHP 版本在用判定，env-mgmt 卸载守卫消费）**；被依赖登记见 1.5；其余潜在消费方（cron-backup 等）仍另行定义。
| GET /sites/cert/list | 前端网站管理页（两角色） | 状态读时推算（D-08）；引用站点推导（D-11）；v3.2：条目 +installedOnPanel（CertPanelInstalledResolver 指纹比对，消费 panel-core PanelCertFingerprinter）；**v3.6：referencedSites[] 条目 +webServer（D-35 ⑧）** |
| POST /sites/cert/request | 前端网站管理页（admin） | ACME 签发（acme_challenge）；同步终态；D-10 防重；ACL 出站（D-09） |
| POST /sites/cert/{deploy,undeploy} | 前端网站管理页（admin） | 部署/恢复原引用（I-05/D-11）；经 WritePipeline；**v3.6：按站点后端分派（nginx / Apache/Caddy 适配器）；审计 detail +webServer（非 nginx 时）** |
| GET /sites/cert/export（v3.6） | 前端网站管理页证书列表行操作「导出证书」（**仅内置 admin**——保留权限 site.cert_export，自定义角色不可获授） | 证书导出 ZIP（fullchain.pem / privkey.pem / meta.json）；材料定位不可用 CERT_011；写响应头前记 security 审计 cert_exported（D-32） |
| POST /sites/cert/retry-renewal | 前端网站管理页（admin） | renew_failed 手动重试（进入 4.1.3 通道） |
| POST /sites/cert/renew | 前端网站管理页（admin） | 手动立即续期/更新（v1.2，D-18：acme 来源 valid/expiring_soon/renew_failed；失败迁移分流；同步终态） |
| POST /sites/cert/replace | 前端网站管理页（admin） | imported 证书文件替换（v1.2，D-18：PEM 校验 CERT_008+备份原子写回+reload；读时刷新元数据） |
| POST /sites/cert/request（dns_01 分支，v2.0） | 前端网站管理页（admin） | DNS API 自动化签发（D-20：domains 手动/泛域名、凭证选择、自动 TXT、免 nginx 通路前置） |
| GET /sites/dns-credential/list · POST /sites/dns-credential/{create,delete} | 前端网站管理页（admin） | DNS 凭证管理（D-20：密文存储零回显、删除引用警示、readonly 全负空间） |
| POST /sites/cert/delete | 前端网站管理页（admin） | 引用守卫 CERT_005；acme 连带托管文件、imported 仅删行（I-04） |
| 自动续期任务（后台，非 HTTP） | —（系统调度） | 4.1.3 契约；结果写审计 cert_renewed（source=system） |
| **WebServerAdapter / WebServerRegistry（进程内适配层，非 HTTP，v3.6 增量）** | **本模块（nginx 适配器封装既有 NginxGateway；Apache/Caddy 适配器新增）；Apache/Caddy 服务重启消费 service-mgmt SysdGateway（RestartUnit）** | **后端探测 webServers[]、能力矩阵守卫（SITE_029/030）、跨后端扫描/建站防重/建站/启停/反代/证书部署/删除分派（D-35）；仅管理面板片段目录内带面板标记站点，不解析存量配置；不改写任何主配置** |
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
| 14 | UPDATE certificate SET deploy_prev_refs=? WHERE id=? | 未加载配置块迁移后重映射键 `oldFile#i` → `newFile#i`（v3.6/D-36；对 certificate 全表逐行，仅含旧键的行执行；失败不阻断，warnings += cert_ref_remap_failed；复用既有 SetDeployPrevRef/ClearDeployPrevRef 通道） |

> v1.2 注：cert/replace（imported 文件替换）无 SQLite 写入——元数据按 D-08 读时从源站文件解析刷新不落库；审计按 D-12 文件系统侧口径（失败重试一次后日志兜底）。cert/renew 终态落库复用 SQL #4。
> v2.0 注（DNS-01，D-20）：SQL #7~9 为 dns_credential 聚合 CRUD；cert/request dns_01 分支 INSERT 复用 SQL #1（含 dns_credential_id 列）；续期复用 SQL #4。
> **v3.5 注（PHP-FPM pool 管理）**：零 SQL 变更——pool 为配置文件投影（`/etc/php/{X.Y}/fpm/pool.d/*.conf` 即事实源），site 的 phpVersion / phpPool 读时推导自 fastcgi_pass，均不落库；pool 快照目录 `{面板数据目录}/pool.backup/` 为文件系统载体（D-28 ⑧）。
> **v3.6 注（多 Web 服务器 / TLS / 配置迁移）**：零 DDL 变更；新增 SQL #14 仅复用既有 `deploy_prev_refs` 列（site/migrate-config 重映射键，D-36）；cert/export 只读取材料不写库；site/tls、security-headers items 均为配置文件投影零存储；Apache/Caddy 站点无表。**v3.6 零迁移**（迁移号 044~045 归 file-manager）。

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

> **v3.5：零 DDL、零迁移**（pool 配置文件为事实源，无新表无新列；site_exclusion / certificate / dns_credential 三表零变更）。
> **v3.6：零 DDL、零迁移**（多 Web 服务器适配 / TLS 与 OCSP / 安全头逐项 / 证书导出 / 未加载配置块迁移均无新表新列；site_exclusion / certificate / dns_credential 三表零变更；D-36 键重映射复用 certificate.deploy_prev_refs 既有列；迁移号 044~045 归 file-manager）。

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

| v3.4（补登） | 2026-12-19 | rule_added | 一键部署自动建站与 HTTPS 配套消费登记（输入 api-app-mgmt.md v1.7 增量 v1.7 与 d0-clarification-oneclick-2026-12-19.md；补登 6.1 行，正文见文末增量 v3.4）：app-mgmt quickdeploy 复用既有公开服务方法 CreateSite / UpdateSite / CertList / CertDeploy / DeleteSite（adapter 在 app-mgmt，不新增 site-mgmt HTTP）；零新 HTTP / 字段 / DDL / 错误码 / 枚举 | 1.5、5.1、增量 v3.4 |
| v3.5 | 2026-12-21 | interface_added / interface_changed / rule_added | v0.8.1 B2 PHP-FPM pool 管理与站点 PHP 版本切换（输入 prd-site-mgmt.md v1.5 4.11 节 FR-35~39 / ⚠️A25、api-env-mgmt.md v1.11、domain-model.md v1.34、d0-clarification-v081-2026-12-20.md §1.1 第 4 项 / §3；**ADR-038 设计默认、待用户复核**）：①**interface_added×5**（28→33）——GET /sites/php-pools/detail、POST /sites/php-pools/{create,update,delete}、POST /sites/site/php-switch；②**interface_changed**——php-pools/list 放开两角色并扩为按版本分组完整清单（+phpVersion / managed / file / user / group / pm / limits / refs；query +phpVersion?）；site/create +phpVersion?；site/list·detail +phpVersion / phpPool（组内 / 块级；detail 另 +phpCustom / phpInconsistent）；③**错误码 +SITE_021~026**（PHP_POOL_NOT_MANAGED / PHP_POOL_IN_USE / PHP_POOL_CONFIG_INVALID / PHP_POOL_RELOAD_FAILED / PHP_VERSION_UNAVAILABLE / SITE_NOT_PHP；**pool 不存在复用既有 SITE_009**〔D3 订正：初稿预分配 SITE_021~027 → 现 SITE_021~026，模块 30→36〕）；SITE_009 data +phpVersion / pool；AUTH_012 登记字段级；④**审计 +4 码** php_pool_created / php_pool_updated / php_pool_deleted / site_php_switched（object_type=php_fpm_pool / site；字典 api-account-auth.md v2.10）；⑤**rule_added D-28~D-31**（pool 配置文件即事实源 / 站点 PHP 版本切换与读时推导 / 两条进程内读契约 PhpVersionUsage〔提供〕+ PhpVersionSource〔消费〕/ 权限审计边界）；D-14 修订（OUT-7 翻转）；⑥不变量 +I-19~I-21；领域服务 +PhpPoolService / SitePhpSwitchService / PhpVersionUsageResolver；PhpFpmGateway 契约扩展（ListPoolsByVersion / ReadPoolFile / WritePoolFile / RemovePoolFile / TestPoolConfig / PoolDir）+ PhpVersionSource / PhpVersionUsage；⑦常量 +POOL_DIR_TEMPLATE 等 12 行；⑧1.2 边界、1.4、1.5、3.1~3.4、4.2.1、4.2.4、4.2.5、5.1 同步；**零 DDL、零迁移、零枚举、零新配置键** | 1.1~1.5、3.1~3.4、4.2.1、4.2.4、4.2.5、5.1、5.2、5.3、6.3、文末增量 v3.5 |

| v3.5（Gate 1 订正，不升版本） | 2026-12-21 | rule_changed / field_added（文档口径订正） | Gate 1 订正落实（05-reports/gate1-v081-B2-2026-12-20.md，用户裁定 2026-12-21）：①**W-03**——POST /sites/php-pools/create 与 POST /sites/site/create 条目注明建站弹窗就地新建 pool 调用次序（先 phpPoolCreate 再 siteCreate）与建站提交失败不回滚已建成 pool；②**W-06**——GET /sites/php-pools/list 响应形状、§A additive 清单、5.1 服务行补 `versionSourceAvailable:boolean`（phpVersions 读取成功 true / 读取失败 false 且 phpVersions 为空数组，pool 清单照常返回）；③**I-02**——1.2 前端接口计数 v3.5 +4 改 +5；增量 A 标题「新增 5 个 + 变更 3 个」改「新增 5 个 + 变更 1 个」；④**I-04**——SITE_025 data 形状补 reason?（version_source_unavailable 等）；⑤**I-05**——php-pools/create 与 delete 校验去「reload 前置」，改「I-12 全写接口前置；poolPipeline 走 php-fpm{X.Y} -t + RestartUnit，不 reload nginx（D-28 ⑧）」 | 1.2 / 3.4 / 4.2.4 / 5.1 / 增量 v3.5 A·C |
| v3.6 | 2026-12-21 | interface_added / interface_changed / enum_added / rule_added | v0.8.1 B3 证书导出 / 安全响应头逐项自定义 / TLS 版本与加密套件 / OCSP 装订 / Apache·Caddy 适配 / 未加载配置块迁移（输入 prd-site-mgmt.md v1.6 4.12 节 FR-40~46、⚠️A26~A29 原设计默认待复核→用户 2026-12-21 已确认、domain-model.md v1.35；**ADR-041**）：①**interface_added×3**（33→36）——GET /sites/cert/export、POST /sites/site/tls、POST /sites/site/migrate-config（均 admin）；②**interface_changed**——site/list +webServer、顶层 +webServers[]，site/detail +webServer/tls、securityHeaders.items[]，site/create +webServer?、响应 +webServer、SITE_005 data +webServer，security-headers 扩 items[] 逐项模式（legacy enabled 兼容），cert/list referencedSites +webServer，cert/deploy·undeploy 按后端分派；③**错误码 +SITE_027~032 +CERT_011**（模块 36→43）；④**枚举 +web_server / tls_protocol / tls_cipher_preset**（入池）；⑤**审计 +4 码**（cert_exported〔security〕/ site_tls_updated / site_ocsp_updated / site_config_migrated；site_security_headers_updated detail 扩展）；⑥**rule_added D-32~D-37**；WebServerAdapter/WebServerRegistry + 常量/配置键；⑦**零 DDL、零迁移**（SQL #14 仅复用既有列）；详见文末增量 v3.6 | 1.1~1.5、3.1~3.4、4.1.4、4.2.1、4.2.4、4.2.5、5.1~5.3、6.3、文末增量 v3.6 |
| v3.6（Gate 1 订正，不升版本） | 2026-12-21 | rule_changed / field_changed（文档口径订正） | Gate 1 订正落实（05-reports/gate1-v081-B3-2026-12-20.md，用户裁定 2026-12-21）：①**W-03**——SITE_029 capability 取值统一为 D-35 能力矩阵键（D-34 与 site/tls 详情改 tls / ocsp）；②**W-05**——Apache/Caddy 生效改为经既有 `SysdGateway.RestartUnit` 重启 `apache2` / `httpd` / `caddy` 服务（连接短暂中断；graceful reload 列二期——SysdGateway 无 ReloadUnit）；WebServerAdapter.Reload→Restart、D-35 相关条目与 1.5/3.4/4.2.5/5.1/增量 §A·C·F 同步，3.2 补 SysdGateway.RestartUnit 依赖行（I-03 同批）；③**I-02**——4.2.1 领域服务补 v3.6（WebServerRegistry / TLS 配置服务 / SiteMigrationService / CertExportService）；④**I-04**——`site/detail.tls` 非 nginx 或非 HTTPS 恒为 null 口径统一（D-34 / 字段清单 / detail 详情 / 增量 §C）；⑤**I-09**——AUTH_012 补 v3.6 新增字段示例；⑥**设计默认确认**——状态行 / 输入 / 增量 v3.6 注记 ⚠️A26~A29 状态改「用户 2026-12-21 已确认」（原条目文字保留） | 1.1 / 1.5 / 3.2 / 3.4 / 4.2.1 / 4.2.4 / 4.2.5 / 5.1 / 6.1 / 增量 v3.6 |

| v3.6（Gate 1 订正，不升版本·B4 W-10 权限口径） | 2026-12-21 | rule_changed（权限口径订正） | 证书导出（含私钥）权限边界明确（用户 2026-12-21 裁定 W-10，api-account-auth.md §D 同步）：`GET /sites/cert/export` **仅内置 admin**（保留权限 `site.cert_export`，权限目录 38 键 / 7 保留权限；自定义角色不可获授、不受 site.manage 影响；readonly ✗ AUTH_008）；D-32 / D-37 / 3.3 / 4.1.4 / 5.1 与增量 v3.6 同步；接口 / 错误码 / 字段 / 迁移零变更 | 1.3（D-32/D-37）/ 3.3 / 4.1.4 / 5.1 / 6.1 / 增量 v3.6 |
| v3.7 | 2026-12-25 | rule_added / event_added（OHS 提供方登记） | migration 跨模块契约登记（B.2-3，Gate 1 W-05 用户拍板，api-migration.md v1.0 §4.5）：`NginxAdoptionSourceRegistry { RegisterNginxAdoptionSource(ctx, NginxAdoptionSource) error; RemoveNginxAdoptionSource(ctx, confRoot string) error }`（`NginxAdoptionSource{BinaryPath, ConfRoot, VhostDir, CertDir, Source string}`）；存量导入 S-26 / 加载识别 S-68 / 多 Web 服务器适配 S-85 / 证书识别 C-10-01 消费该配置根；不改写不复制不迁移配置；回滚仅撤销登记；零 HTTP / DDL / 错误码 / 枚举变更；详见增量 v3.7 | 1.5 / 3.2 / 5.1 / 6.1 |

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

语义化版本：vMAJOR.MINOR——**修订（Gate 1 W-01，2026-12-01，与 env-mgmt/app-mgmt 同口径）**：接口新增（additive，不破坏既有调用）升 MINOR；删除接口或改变既有语义（不兼容）升 MAJOR；字段/枚举/规则微调升 MINOR；已发布版本不追溯重编；本文档随模块迭代在 6.1 追加行。本轮 v3.1→v3.2 为 additive 字段（cert/list 条目 +installedOnPanel）与 OHS 登记，按修订后规则升 MINOR。**v3.4→v3.5 为 additive 接口新增×5 + 既有接口 additive 字段 / 参数（既有 28 接口形状零变化；php-pools/list 权限由 admin 放开为两角色属兼容性放宽），按修订后规则升 MINOR。**

## 增量 v3.4（2026-12-19）：一键部署自动建站与 HTTPS 配套消费登记

> 依据 api-app-mgmt.md v1.7 增量 v1.7 与 d0-clarification-oneclick-2026-12-19.md。本节是权威增量；**零新 HTTP 接口 / 零字段 / 零 DDL / 零错误码 / 零枚举**。

- **消费方登记（§5.1）**：app-mgmt 一键部署（quickdeploy）调用本模块既有公开服务方法完成自动建站、HTTPS 复用与清理（adapter 位于 app-mgmt，不新增 site-mgmt HTTP/提供方法）：
  - 建站：CreateSite（type=reverse_proxy，serverNames=[domain]，listen=`80`，upstream=`127.0.0.1:<宿主机端口>`，websocket=true）——生成「面板创建」站点（origin=panel，可被既有删除守卫管理），失败错误透传后由 app-mgmt 映射 QD_010；
  - HTTPS（可选）：CertList 查找覆盖该域名且状态 valid / expiring_soon 的证书；找到→UpdateSite 补齐 `443 ssl` 监听 + CertDeploy 部署该证书；无可用证书→不报错（app-mgmt 返回 warning https_no_certificate 保持 HTTP）；证书申请不在部署流程内（仍由 SSL 证书页发起）；
  - 清理：DeleteSite（移除已部署应用时删除自动创建站点；站点已不存在由调用方视为已清理）；站点根目录为空（reverse_proxy 无 root）不涉回收站。
- **不变**：建站/证书全部既有校验与审计（site_created / cert_deployed / site_deleted）沿用；本模块不感知模板与具体应用；不新增证书自动签发调用。

## 增量 v3.5（2026-12-21）：v0.8.1 B2 PHP-FPM pool 管理与站点 PHP 版本切换

> 依据 prd-site-mgmt.md v1.5 4.11 节 FR-35~39 / ⚠️A25（设计默认、待用户复核；prd 第九部分待复核清单 6 项）、api-env-mgmt.md v1.11（D-33~D-36 PHP 多版本并存供给）与 d0-clarification-v081-2026-12-20.md §1.1 第 4 项 / §3「PHP 多版本」。本节是权威增量；第 1 / 3 / 4 / 5 / 6 章相关行已同步（标 **v3.5**）。ADR-038 为设计默认，**待用户复核**。本模块只管理 pool 配置文件与站点 fastcgi_pass；PHP 版本本体的安装 / 卸载与各版本 php.ini 编辑归 env-mgmt。

### A. 接口清单与权限矩阵（v3.5 新增 5 个 + 变更 1 个）

| 接口 | 方法 | admin | readonly | CSRF | 说明 |
|------|------|-------|----------|------|------|
| /sites/php-pools/list | GET | ✓ | ✓（v3.5 放开，ADR-018 全可看） | — | pool 清单（按版本分组；query +phpVersion?） |
| /sites/php-pools/detail | GET | ✓ | ✓ | — | pool 详情（配置文件内容 + 表单管理键解析值 + 引用站点） |
| /sites/php-pools/create | POST | ✓ | ✗（AUTH_008） | ✓ | 新建 pool（poolPipeline + 重启该版本服务） |
| /sites/php-pools/update | POST | ✓ | ✗（AUTH_008） | ✓ | 编辑 pool（仅 managed；只替换表单管理的键） |
| /sites/php-pools/delete | POST | ✓ | ✗（AUTH_008） | ✓ | 删除 pool（仅 managed；引用守卫 SITE_022） |
| /sites/site/php-switch | POST | ✓ | ✗（AUTH_008） | ✓ | 站点 PHP 版本切换（改写全部 fastcgi_pass → WritePipeline → reload） |

既有接口 additive 变更（形状不变）：`GET /sites/php-pools/list` 响应 pools[] 条目 +phpVersion / managed / file / user / group / pm / pm* / limits / reserved / references / siteCount，顶层 +phpVersions[] / defaultPhpVersion / multiVersionSupported / versionSourceAvailable（phpVersions 读取成功 true / 读取失败 false 且 phpVersions 为空数组）（query +phpVersion?）；`POST /sites/site/create` req +phpVersion?（type=php_fpm）；`GET /sites/site/list` 条目与 blocks[] +phpVersion / phpPool；`GET /sites/site/detail` +phpVersion / phpPool / phpCustom / phpInconsistent；`SITE_009` data +phpVersion / pool。

接口总数 28→33（GET 8→9 / POST 20→24；v3.5 净增 5 个：php-pools/detail + php-pools/create·update·delete + site/php-switch）。

### B. 接口详情

- 六个接口的请求 / 响应 / 校验 / 审计逐条见 4.2.4 接口详情 v3.5 段（与本文同步写入），此处只列要点：**create / update / delete** 共用 poolPipeline（快照 `{面板数据目录}/pool.backup/{phpVersion}/{pool}.{unixnano}.conf` 保留 20 份 → 原子写 0644 → `php-fpm{X.Y} -t` → 失败恢复 SITE_023 → RestartUnit `php{X.Y}-fpm.service`；服务未运行不启动 → serviceRestarted=false + warnings）；**php-switch** 改写该 server 块内全部 fastcgi_pass（保留原 `unix:` 前缀写法）→ WritePipeline → reload（SITE_004 语义），目标版本服务未运行 → warnings `service_not_running` 放行；**detail** 读取上限 POOL_CONTENT_MAX_BYTES=64 KiB（超出 content=null、tooLarge=true）。
- 新建 pool 文件模板（键序固定）：`; dougong: pool php=<X.Y>` → `[<name>]` → `user = www-data` / `group = www-data` → `listen = /run/php/php<X.Y>-fpm-<name>.sock` / `listen.owner` / `listen.group` / `listen.mode = 0660` → `pm = dynamic|static|ondemand` 与对应进程数键 → `php_admin_value[upload_max_filesize|post_max_size|memory_limit|max_execution_time]`。
- 读时推导（site/list·detail 的 phpVersion / phpPool）：fastcgi_pass 值（去 `unix:` 前缀）与实况 pool 清单 listen 值精确匹配 → 命中 pool 的 (phpVersion, name)；未命中但符合 FASTCGI_SOCKET_PATTERN → 按形态推导且 poolMissing；否则 null + phpCustom=true；块内多个 PHP 处理 location 推导不一致 → phpInconsistent=true；无 fastcgi_pass → 非 PHP 站点（php-switch → SITE_026）。

### C. 字段、不变量与契约

- **不变量 +3**：I-19（pool 配置文件即事实源、零台账、存量只读、www 保留）、I-20（pool 写入恒经 poolPipeline 无旁路；检测失败恢复、重启失败保留）、I-21（站点 PHP 版本 / pool 读时推导、面板不持久化站点-版本关系、切换只改 fastcgi_pass）。
- **PhpFpmGateway 扩展（4.2.5 代码块 v3.5 段）**：ListPoolsByVersion / ReadPoolFile / WritePoolFile / RemovePoolFile / TestPoolConfig / PoolDir；legacy ListPools 视图形状保留。
- **PhpVersionUsage（提供）**：`VersionInUse(ctx, phpVersion) (inUse bool, sites []string, err error)`——接口定义在 env-mgmt 4.1.5，本模块 Service 以编译期断言满足，main 装配注入；事实源 = 全量扫描 fastcgi_pass 推导（含已移出管理站点与面板自有配置块）；不缓存；扫描失败返回 err。
- **PhpVersionSource（消费）**：`InstalledPhpVersions(ctx) → {versions[] 升序, default, multiVersionSupported}`——env-mgmt 提供（api-env-mgmt.md v1.11 5.1），读取失败 → SITE_025 data.reason=version_source_unavailable。
- **常量**：POOL_DIR_TEMPLATE / POOL_LISTEN_TEMPLATE / POOL_MARKER_PREFIX / POOL_NAME_PATTERN / POOL_RESERVED_NAMES / POOL_MANAGED_KEYS / POOL_FILE_MODE / POOL_LISTEN_MODE / POOL_PM_MODES / POOL_PM_COUNT_RANGE / POOL_SIZE_VALUE_PATTERN / POOL_BACKUP_DIR / POOL_BACKUP_KEEP / PHP_FPM_TEST_BIN_TEMPLATE / PHP_FPM_UNIT_TEMPLATE / POOL_CONTENT_MAX_BYTES / FASTCGI_SOCKET_PATTERN（3.4 常量表 v3.5 行）；零新配置键。

### D. 错误码与审计

- 错误码 +6（模块 30→36）：SITE_021 PHP_POOL_NOT_MANAGED、SITE_022 PHP_POOL_IN_USE、SITE_023 PHP_POOL_CONFIG_INVALID、SITE_024 PHP_POOL_RELOAD_FAILED、SITE_025 PHP_VERSION_UNAVAILABLE、SITE_026 SITE_NOT_PHP；**pool 不存在复用既有 SITE_009 POOL_NOT_FOUND**（D3 订正：初稿预分配 SITE_021~027 中「pool 不存在」与 v1.0 既有 SITE_009 语义重复，改复用；其余顺移为 SITE_021~026——prd-site-mgmt.md v1.5 已同步订正）。SITE_009 data +phpVersion / pool；AUTH_012 登记 pool 名 / phpVersion / 用户组 / 进程数组合 / 限额格式字段级。
- 审计动作码 +4：`php_pool_created` / `php_pool_updated` / `php_pool_deleted` / `site_php_switched`（category=change；object_type=php_fpm_pool / site；登记 api-account-auth.md §3.4 字典 v2.10，199→212 的组成部分）。

### E. DDL（零）

零 DDL、零迁移——pool 为配置文件投影（`/etc/php/{X.Y}/fpm/pool.d/*.conf`）、site 的 phpVersion / phpPool 读时推导，均不落库；pool 快照目录为文件系统载体（沿 conf.backup 先例）。迁移号 040~043 全部归 env-mgmt（040）与 app-mgmt（041~043）。

### F. 跨模块 OHS 与装配

| 契约 | 方向 | 方法 / 语义 | 登记位置 |
|------|------|------------|---------|
| PhpVersionUsage（进程内读契约，新） | site-mgmt 提供 → env-mgmt 消费 | VersionInUse(ctx, phpVersion) → {inUse, sites, err}；PHP 版本卸载守卫（ENV_015 硬阻断）；全量扫描 fastcgi_pass（含已移出管理站点与面板自有配置块） | 提供方本文 4.2.5 / 5.1；消费方 api-env-mgmt.md v1.11 4.1.5 / 5.1 |
| env-mgmt 环境实况读契约：PHP 版本清单（进程内，新消费） | env-mgmt 提供 → site-mgmt 消费 | InstalledPhpVersions(ctx) → {versions[], default, multiVersionSupported}；站点 PHP 版本切换目标版本 / pool 归属版本 / site/create 校验 | 提供方 api-env-mgmt.md v1.11 5.1；消费方本文 1.5 / 5.1 |
| SysdGateway RestartUnit（共享适配层，既有） | site-mgmt 消费（service-mgmt 提供） | pool 变更后重启 `php{X.Y}-fpm.service`（服务未运行不启动；JobResult 失败 / 超时 → SITE_024 配置保留） | 本文 3.2 / 4.2.5 |
| AuditService.Record | site-mgmt 消费（account-auth 提供） | +4 动作码入字典 | api-account-auth.md §3.4（v2.10） |

main 装配：`sitemgmt Options` 增 PhpVersionSource（envSvc）与 SysdGateway（既有服务）；env-mgmt Options.PhpVersionUsage = siteSvc（api-env-mgmt.md v1.11 F 节）。Go 包依赖方向为单向 site-mgmt → env-mgmt（本轮新增，两域此前互不 import，无环）。

### G. 机械自检 M1~M5

- M1：章节结构完整（1.x / 2.x / 3.x / 4.x / 5.x / 6.x 全在；增量节 A~G 齐备）。
- M2：接口路径三段式 33/33（`/sites/{resource}/{action}`；新增 5 个均为三段式，零四段）。
- M3：枚举引用有定义——零新枚举入池；pool 进程管理模式 / managed 等为编译期取值不入池（3.4 v3.5 说明）；既有枚举引用同池。
- M4：无占位符残留（🔒 章节与增量节无 TODO / {按需填写}）；错误码 / 字段名 / 常量名以本文为准。
- M5：变更记录 6.1 含 v3.5 行（并补登 v3.4 行）、6.2 / 6.3 在位；版本头 v3.5。

## 增量 v3.6（2026-12-21）：v0.8.1 B3 证书导出 / 安全响应头逐项自定义 / TLS 与 OCSP / 多 Web 服务器适配 / 未加载配置块迁移

> 依据 prd-site-mgmt.md v1.6 4.12 节 FR-40~46、⚠️A26~A29（原设计默认、~~**待用户复核**~~ **用户 2026-12-21 已确认**；prd 第九部分待复核清单 7 项，原条目文字保留）、domain-model.md v1.35、d0-clarification-v081-2026-12-20.md §1.1 第 8 项 / §3；**ADR-041** 原为设计默认、~~待用户复核~~ **用户 2026-12-21 已确认**。本节是权威增量；第 1 / 3 / 4 / 5 / 6 章相关行已同步（标 **v3.6**）。存量 nginx 站点不迁移、后端不可切换；Apache/Caddy 仅管理面板创建站点；不修改任何主配置；面板访问证书导出不在本模块。

### A. 接口清单与权限矩阵（v3.6 新增 3 个 + 变更 8 个）

| 接口 | 方法 | admin | readonly | CSRF | 说明 |
|------|------|-------|----------|------|------|
| /sites/cert/export（v3.6） | GET | ✓（**仅内置 admin**——保留权限 site.cert_export，自定义角色不可获授、不受 site.manage 影响） | ✗（AUTH_008；凭据材料含私钥，仅内置 admin） | —（GET） | 证书导出（ZIP：fullchain.pem / privkey.pem / meta.json；CERT_011；写响应头前记 security 审计 cert_exported；D-32） |
| /sites/site/tls（v3.6） | POST | ✓ | ✗（AUTH_008） | ✓ | TLS 版本 / 加密套件 + OCSP 装订（仅 nginx HTTPS server 块；SITE_027/SITE_028/SITE_029；响应 TlsState；D-34） |
| /sites/site/migrate-config（v3.6） | POST | ✓ | ✗（AUTH_008） | ✓ | 未加载配置块迁移（仅 nginx 单站点独占文件；SITE_031/SITE_032；响应 old/new siteId 映射；D-36） |

既有接口 additive 变更（nginx 语义不变；标 **v3.6**）：`GET /sites/site/list` 条目与 blocks[] +webServer、顶层 +webServers[]（探测结果与能力矩阵，每次请求实时）；`GET /sites/site/detail` +webServer、+tls（TlsState|null）、securityHeaders.items[]（四项 [{name, value, enabled, managed}]）；`POST /sites/site/create` req +webServer?（默认 nginx）、响应 +webServer、SITE_005 data +webServer、Apache/Caddy 仅 static/reverse_proxy（php_fpm → SITE_029）、不可用后端 → SITE_030；`POST /sites/site/security-headers` 扩 `items[]` 逐项模式（与 `enabled` 互斥；legacy 兼容；响应 +items/updated；审计 detail +mode/updated）；`GET /sites/cert/list` referencedSites[] 条目 +webServer；`POST /sites/cert/deploy` / `undeploy` 按站点后端分派（Apache/Caddy 适配器；审计 detail +webServer（非 nginx 时））；`POST /sites/site/{enable,disable}`、`POST /sites/site/update`、`POST /sites/proxy/update`、`POST /sites/site/delete` 对 Apache/Caddy 面板创建站点经适配器执行（能力位 enable_disable / proxy_update / delete=true；basic_edit / source_edit / log_tail / security_headers / tls / ocsp / migrate=false → SITE_029）。

接口总数 33→36（GET 9→10 / POST 24→26；v3.6 净增 3 个：cert/export、site/tls、site/migrate-config）。权限矩阵 3.3 已 +3 行（cert/export 入查看类但仅内置 admin——保留权限 `site.cert_export`，自定义角色不可获授、不受 site.manage 影响，readonly 负空间）。

### B. 接口详情

- 三个新接口的请求 / 响应 / 校验 / 审计逐条见 4.1.4 `GET /sites/cert/export` 与 4.2.4 `POST /sites/site/tls`、`POST /sites/site/migrate-config`（与本文同步写入），此处只列要点：
  - **cert/export**：**仅内置 admin（保留权限 site.cert_export，自定义角色不可获授）**；材料定位 acme=storage_path + 配对 `-key.pem`；imported=origin_path + 引用该证书的站点配置 `ssl_certificate_key`；两文件各 ≤ `CERT_MATERIAL_SIZE_LIMIT`=1MiB；任一不可定位/不可读 → CERT_011（不写响应头、不输出半套）；ZIP 成员 `fullchain.pem` / `privkey.pem` / `meta.json`；`Content-Disposition: attachment; filename="<规范化主域名>-cert-bundle.zip"`；先记 security 审计再写流。
  - **site/tls**：仅 nginx 且已启用 HTTPS（SITE_027）；protocols ⊆ {tls12,tls13} 非空无重复；cipherPreset ∈ {default, modern, intermediate, custom}（custom 须 cipherString 匹配 `TLS_CIPHER_STRING_PATTERN`）；ocspStapling=true 前置（证书存在且链 ≥2 张、resolver 指令或 `/etc/resolv.conf` nameserver）不满足 → SITE_028；default 移除 ssl_ciphers，custom/预设写 `ssl_ciphers "<串>";`；开启写 `ssl_stapling on;`、`ssl_stapling_verify on;`、`ssl_trusted_certificate <ssl_certificate 值>;`（无 resolver 时补 `resolver <nameservers> valid=300s;`），关闭仅移除 stapling 两行；零变更不写回不审计；响应 `{siteId, tls:TlsState}`。
  - **site/migrate-config**：仅 nginx、coverage.status=ok、loaded=false、非面板自有配置块、文件独占（否则 SITE_031 各 reason：unsupported_backend / coverage_not_ok / already_loaded / panel_owned / file_shared / no_writable_dir / same_dir / target_exists）；快照 → rename（EXDEV 回退复制+原子改名+删源）→ nginx -t（失败移回恢复并 SITE_003；移回失败 SITE_032 reason=rollback_failed）→ 重映射 certificate.deploy_prev_refs 键（SQL #14，失败 warnings）→ pruneBackups → reload（SITE_004 保留新位置）→ 审计；响应 `{oldSiteId, newSiteId, mappings[], fromFile, toFile, targetDir, backupFile, reloaded, warnings[]}`。
- 读时推导字段（`site/list`、`site/detail`）：`webServer`（nginx/apache/caddy，由适配器得出不可修改）；`securityHeaders.items[]`（enabled=块内存在同名 add_header；managed=面板形态 `add_header <名> "<值>" always`；value=去引号取值或 null）；`tls`（TlsState：protocols/protocolsSource〔panel|config|default〕/cipherPreset〔default|modern|intermediate|custom|config〕/cipherString/ocspStapling{enabled, verify, trustedCertificate, resolverConfigured}；仅 nginx 且已启用 HTTPS 的块返回对象，否则 null）；列表级 `webServers[]`（[{type, available, reason, version, configRoot, capabilities}]，固定 nginx/apache/caddy 顺序，每次请求实时探测不缓存；`nginxAvailable` 保留兼容）。

### C. 字段、不变量与契约

- **设计决策 D-32~D-37**（1.3）：证书导出 / 安全响应头逐项自定义（修订 D-27）/ TLS 传输安全（版本、套件、OCSP）/ 多 Web 服务器适配（WebServerAdapter + 能力矩阵）/ 未加载配置块迁移 / 权限审计边界。
- **WebServerAdapter + WebServerRegistry**（4.2.5 代码块 v3.6 段）：nginx 适配器封装既有 NginxGateway（行为零变化）；Apache/Caddy 适配器新增，仅扫描/管理其面板片段目录内带 `# dougong: site` 标记的站点文件（不解析存量配置）；能力矩阵 `WEB_SERVER_CAPABILITIES`（create / static / reverse_proxy / php_fpm / enable_disable / proxy_update / cert_deploy / delete / source_edit / basic_edit / log_tail / security_headers / tls / ocsp / migrate / reload）；Apache/Caddy 服务重启经 service-mgmt `SysdGateway.RestartUnit`（参数数组，R-08；连接短暂中断；graceful reload 列二期）；`Validate`：`nginx -t` / `apachectl configtest` / `httpd -t` / `caddy validate --config <Caddyfile> --adapter caddyfile`。
- **常量 / 配置键**（3.4 v3.6 行）：`SECURITY_HEADER_NAMES` / `SECURITY_HEADER_VALUE_MAX`=256 / 四项值白名单正则；`TLS_PROTOCOL_VALUES` / `TLS_PROTOCOL_TOKENS` / `TLS_CIPHER_PRESETS` / `TLS_CIPHER_STRING_PATTERN` / `OCSP_RESOLVER_VALID`=300s；`WEB_SERVER_TYPES` / `WEB_SERVER_CAPABILITIES`；`APACHE_SITE_FILE_TEMPLATE` / `CADDY_SITE_FILE_TEMPLATE`（布局常量，发行版差异为实现期联网核对项）；`CERT_MATERIAL_SIZE_LIMIT`=1MiB / `CERT_EXPORT_ZIP_MEMBERS`；配置键 `sites.apache_bin` / `sites.apache_conf_root` / `sites.caddy_bin` / `sites.caddy_conf_root`（均带默认自动探测），`sites.nginx_bin` / `sites.conf_root` 既有。
- **不变量（v3.6 延伸，沿用既有 I-06/I-09/I-10/I-11/I-12/I-16/I-17）**：能力位守卫统一（不支持 → SITE_029；不可用 → SITE_030）；面板写入 Apache/Caddy 文件恒带面板标记且仅落其面板片段目录；非 nginx 站点 `loaded` 恒 true、`tls=null`、`phpVersion/phpPool=null`；非 HTTPS 站点 `tls` 亦恒为 null；零变更不写回不审计；存量 nginx 站点不迁移、后端不可切换。
- **跨接口复用规则**（4.2.4 末段已同步）：后端分派统一 WebServerRegistry；迁移与建站共用 IncludeDetector 结论（`nginxx.DirAcceptsFile`）；证书部署引用键重映射复用 `CertificateRepository.SetDeployPrevRef/ClearDeployPrevRef` 通道。
- **审计 detail 扩展**：`site_security_headers_updated` detail 扩 `{mode, enabled[], applied[], updated[], removed[], kept[]}`；`site_created` / `site_deleted` / `cert_deployed` / `cert_undeployed` 非 nginx 时 +webServer。

### D. 错误码与审计

- 错误码 +7（模块 36→43）：SITE_027 TLS_REQUIRES_HTTPS、SITE_028 OCSP_PREREQUISITE_FAILED、SITE_029 WEB_SERVER_CAPABILITY_UNSUPPORTED、SITE_030 WEB_SERVER_UNAVAILABLE、SITE_031 CONFIG_MIGRATION_REJECTED、SITE_032 CONFIG_MIGRATION_FAILED、CERT_011 CERT_EXPORT_UNAVAILABLE（3.4 错误码表已登记 delta 说明；SITE_027~032 入 site_mgmt／SITE 族，CERT_011 入 certificate 族）。
- 枚举 +3 入池（4-business-enum.md）：`web_server`（nginx/apache/caddy）、`tls_protocol`（tls12/tls13）、`tls_cipher_preset`（default/modern/intermediate/custom）——3.4 枚举表已同步；`capabilities` 键与 TlsState 推导枚举（panel/config/default 等）为编译期取值不入池。
- 审计动作码 +4：`cert_exported`（**category=security**，object_type=certificate，object_id=certId，detail={primaryDomain, source, format:"zip", includesKey:true}）、`site_tls_updated`（change，object_type=site）、`site_ocsp_updated`（change）、`site_config_migrated`（change）；登记 api-account-auth.md §3.4 字典 v2.11（212→221 的组成部分，与 file-manager 5 码同批）。

### E. DDL（零）

零 DDL、零迁移——site 投影 +webServer/+tls/securityHeaders.items[] 全读时推导零存储；Apache/Caddy 站点为配置文件投影；cert/export 只读材料；site/migrate-config 仅文件移动 + 复用 certificate.deploy_prev_refs 既有列键重映射（SQL #14 新增，无表结构变化）。迁移号 044~045 归 file-manager；本模块零占用。

### F. 跨模块 OHS 与装配

| 契约 | 方向 | 方法 / 语义 | 登记位置 |
|------|------|------------|---------|
| WebServerAdapter / WebServerRegistry（进程内适配层，新） | site-mgmt 内部 + 共享 service-mgmt SysdGateway | 探测 / 能力矩阵 / 跨后端扫描·建站·启停·反代·证书部署·删除分派（D-35）；Apache/Caddy 服务重启经 SysdGateway.RestartUnit 参数数组通道（连接短暂中断） | 本文 3.2 / 4.2.5 / 5.1 |
| SysdGateway RestartUnit（共享适配层，既有） | site-mgmt 消费（service-mgmt 提供） | Apache/Caddy 配置校验通过后经既有 `SysdGateway.RestartUnit` 重启 `apache2` / `httpd` / `caddy` 服务（复用 v3.5 pool 重启同一网关；方法集不变、无 ReloadUnit——graceful reload 列二期；重启会短暂中断连接；失败保留配置或按适配器语义如实报错） | 本文 3.2 / 4.2.5 |
| `sitesvc.CreateSite` 契约扩展（进程内 OHS，既有被调用） | app-mgmt（S-61-04）/ docker-mgmt（S-62-05）→ site-mgmt | 可选 `WebServer` 字段，**缺省 nginx**——两消费方零改动；能力不支持/后端不可用错误语义透传（SITE_029/030） | 本文 5.1；消费方登记沿用既有行（v3.4 增量） |
| AuditService.Record | site-mgmt 消费（account-auth 提供） | +4 动作码入字典（cert_exported 为 security） | api-account-auth.md §3.4（v2.11） |

main 装配：`sitemgmt Options` 增 WebServerRegistry 配置（Apache/Caddy 二进制与配置根、SysdGateway 既有服务）；无新增跨模块业务 OHS；前端网站管理页经 36 个 HTTP 接口消费。

### G. 机械自检 M1~M5

- M1：章节结构完整（1.x / 2.x / 3.x / 4.x / 5.x / 6.x 全在；增量节 A~G 齐备；4.2.5 代码块与 5.1~5.3 已同步）。
- M2：接口路径三段式 36/36（`/sites/{resource}/{action}`；新增 3 个均为三段式：cert/export、site/tls、site/migrate-config，零四段）。
- M3：枚举引用有定义——新增 3 枚举（web_server / tls_protocol / tls_cipher_preset）已同步 04-business-enum.md 与 3.4；其余推导取值 / 能力键为编译期取值不入池。
- M4：无占位符残留（🔒 章节与增量节无 TODO / {按需填写}）；错误码 / 字段名 / 常量名以本文为准；示例主机名 / IP 均为 example.com / 203.0.113.10 语义（本文未出现真实凭据）。
- M5：变更记录 6.1 含 v3.6 行、6.2 / 6.3 在位；版本头 v3.6；版本号规则 6.3 按「additive 接口新增×3 + 既有接口 additive 字段 / 参数」升 MINOR。

## 增量 v3.7（2026-12-25）：migration 跨模块契约登记（B.2-3）

> 依据 api-migration.md v1.0（D-07 / §4.5 B.2-3）与 D1 AA 附录B.2；2026-12-25 用户拍板（Gate 1 W-05）同步登记。本节为权威增量（1.5 / 3.2 / 5.1 的 migration 提供登记以本节为准）；**零新 HTTP 接口 / 零 DDL / 零迁移 / 零错误码 / 零枚举**。

### A. nginx 纳管来源登记 OHS（B.2-3）

- **契约（提供方登记，迁移侧消费）**：`NginxAdoptionSourceRegistry { RegisterNginxAdoptionSource(ctx, NginxAdoptionSource) error; RemoveNginxAdoptionSource(ctx, confRoot string) error }`
- `NginxAdoptionSource{BinaryPath, ConfRoot, VhostDir, CertDir, Source string}`——登记宝塔 nginx 二进制与配置根（主配置、vhost 目录、证书目录）为存量导入扫描来源（`Source` 标注「宝塔装」）。
- 语义：幂等（同 confRoot 已登记则跳过或按规则更新）；**不改写、不复制、不迁移配置、不修改主配置**；存量导入（S-26）、加载识别（S-68）与多 Web 服务器适配（S-85）消费该配置根；加载结论沿用 S-68（未加载如实提示，不代改主配置）；证书识别复用 C-10-01（imported 保留原路径）；`RemoveNginxAdoptionSource` 仅撤销本次登记（不删文件）。
- 调用点：迁移 apply 阶段② 登记宝塔 nginx 配置根（触发存量站点导入与证书识别）；迁移回滚撤销登记。
